package health

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func pass(context.Context) error { return nil }

func failWith(msg string) func(context.Context) error {
	return func(context.Context) error { return errors.New(msg) }
}

func TestRunKeepsTheOrderOfTheChecks(t *testing.T) {
	results := Run(context.Background(), []Check{
		{Name: "config", Policy: Fail, Run: pass},
		{Name: "rpc", Target: "https://rpc.example", Policy: Fail, Run: failWith("dial tcp: connection refused")},
		{Name: "proxy", Policy: Warn, Run: pass},
	})

	require.Len(t, results, 3)
	require.Equal(t, "config", results[0].Name)
	require.True(t, results[0].OK())
	require.Equal(t, "rpc", results[1].Name)
	require.Equal(t, "https://rpc.example", results[1].Target)
	require.EqualError(t, results[1].Err, "dial tcp: connection refused")
	require.True(t, results[2].OK())
}

func TestRunBoundsEveryCheckByItsTimeout(t *testing.T) {
	start := time.Now()
	results := Run(context.Background(), []Check{{
		Name:    "hangs",
		Policy:  Fail,
		Timeout: 20 * time.Millisecond,
		Run: func(ctx context.Context) error {
			<-ctx.Done()

			return ctx.Err()
		},
	}})

	require.Less(t, time.Since(start), time.Second)
	require.ErrorIs(t, results[0].Err, context.DeadlineExceeded)
}

func TestRunFailsACheckThatIgnoresItsTimeout(t *testing.T) {
	results := Run(context.Background(), []Check{{
		Name:    "slow",
		Policy:  Warn,
		Timeout: 10 * time.Millisecond,
		Run: func(context.Context) error {
			time.Sleep(30 * time.Millisecond)

			return nil
		},
	}})

	require.ErrorIs(t, results[0].Err, context.DeadlineExceeded, "a pass past the timeout is not a pass")
}

func TestRunFailsACheckWithoutRun(t *testing.T) {
	results := Run(context.Background(), []Check{{Name: "empty", Policy: Warn}})

	require.ErrorIs(t, results[0].Err, errNoRun)
}

func TestFailedCountsOnlyFailChecks(t *testing.T) {
	warnOnly := []Result{{Name: "proxy", Policy: Warn, Err: errors.New("down")}}
	require.False(t, Failed(warnOnly))

	withFail := append(warnOnly, Result{Name: "rpc", Policy: Fail, Err: errors.New("down")})
	require.True(t, Failed(withFail))

	require.True(t, Failed([]Result{{Name: "unset", Err: errors.New("down")}}), "a check without a policy is a Fail check")
}

func TestTableShowsEveryResult(t *testing.T) {
	table := Table([]Result{
		{Name: "config", Target: "env", Policy: Fail, Duration: 2 * time.Millisecond},
		{Name: "rpc", Target: "https://rpc.example", Policy: Warn, Err: errors.New("dial tcp:\nrefused"), Duration: 1500 * time.Microsecond},
	})

	lines := strings.Split(strings.TrimRight(table, "\n"), "\n")
	require.Len(t, lines, 3)
	require.Regexp(t, `^CHECK\s+TARGET\s+POLICY\s+RESULT\s+DURATION$`, lines[0])
	require.Regexp(t, `^config\s+env\s+FAIL\s+ok\s+2ms$`, lines[1])
	require.Regexp(t, `^rpc\s+https://rpc\.example\s+WARN\s+dial tcp: refused\s+2ms$`, lines[2], "a reason stays on one line")
}

func TestFieldsAreKeyValuePairs(t *testing.T) {
	fields := Result{Name: "rpc", Target: "t", Policy: Fail, Err: errors.New("down"), Duration: 3 * time.Millisecond}.Fields()

	require.Equal(t, []any{"check", "rpc", "target", "t", "policy", "FAIL", "result", "down", "duration_ms", int64(3)}, fields)
	require.Equal(t, "ok", Result{}.Fields()[7])
}

func get(t *testing.T, h http.Handler) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	body, err := io.ReadAll(rec.Result().Body)
	require.NoError(t, err)
	require.Equal(t, "text/plain; charset=utf-8", rec.Header().Get("Content-Type"))

	return rec.Code, string(body)
}

func TestMonitorIsUnavailableBeforeItsFirstEvaluation(t *testing.T) {
	code, body := get(t, NewMonitor(Check{Name: "rpc", Policy: Fail, Run: pass}))

	require.Equal(t, http.StatusServiceUnavailable, code)
	require.Equal(t, "starting: no check has run yet\n", body)
}

func TestMonitorAnswersFromItsLatestResults(t *testing.T) {
	var rpcDown, proxyDown atomic.Bool
	m := NewMonitor(
		Check{Name: "rpc", Policy: Fail, Run: func(context.Context) error {
			if rpcDown.Load() {
				return errors.New("dial tcp 10.0.0.5:9650: connection refused")
			}

			return nil
		}},
		Check{Name: "proxy", Policy: Warn, Run: func(context.Context) error {
			if proxyDown.Load() {
				return errors.New("timeout")
			}

			return nil
		}},
	)
	ctx := context.Background()

	m.Evaluate(ctx)
	code, body := get(t, m)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "ok\n", body)

	proxyDown.Store(true)
	m.Evaluate(ctx)
	code, body = get(t, m)
	require.Equal(t, http.StatusOK, code, "a failing Warn check keeps 200")
	require.Equal(t, "ok\nproxy: timeout\n", body)

	rpcDown.Store(true)
	m.Evaluate(ctx)
	code, body = get(t, m)
	require.Equal(t, http.StatusServiceUnavailable, code)
	require.Equal(t, "rpc: dial tcp 10.0.0.5:9650: connection refused\nproxy: timeout\n", body)
}

func TestWatchReevaluatesUntilItsContextEnds(t *testing.T) {
	var runs atomic.Int32
	m := NewMonitor(Check{Name: "count", Policy: Warn, Run: func(context.Context) error {
		runs.Add(1)

		return nil
	}})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		m.Watch(ctx, 5*time.Millisecond)
		close(done)
	}()

	require.Eventually(t, func() bool { return runs.Load() >= 3 }, time.Second, time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Watch did not return after its context ended")
	}

	_, evaluated := m.Results()
	require.True(t, evaluated)
}

func TestPolicyNames(t *testing.T) {
	require.Equal(t, "FAIL", Fail.String())
	require.Equal(t, "WARN", Warn.String())
	require.Equal(t, "Policy(7)", Policy(7).String())
}
