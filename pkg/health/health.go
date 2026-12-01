// Package health runs a service's named dependency checks and answers its
// /health endpoint from them, as the Flare handbook's Protocol Service
// Standards (sections 3 and 4) define both.
//
// A service runs its startup checks once with [Run] before it starts work,
// logs every result (a [Table], or one line per result with [Result.Fields])
// and exits when [Failed] reports a failed check of policy [Fail]. A [Monitor]
// re-evaluates its checks on an interval and serves /health from the latest
// results: 200 with the body "ok" while no Fail check fails, a failing Warn
// check's line appended; 503 with one line per failing check otherwise, and
// before the first evaluation.
//
// The package does not log: what it finds is returned to the caller.
package health

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"
	"time"
)

// DefaultTimeout bounds a check whose Timeout is zero.
const DefaultTimeout = 10 * time.Second

// Policy says what a failing check means for the service.
type Policy int

const (
	// Fail is a dependency the service is useless without: a failing Fail
	// check stops a start and turns /health to 503.
	Fail Policy = iota + 1
	// Warn is a dependency the service can do partial work without: a failing
	// Warn check is reported and /health stays 200.
	Warn
)

// String returns the policy's name, FAIL or WARN.
func (p Policy) String() string {
	switch p {
	case Fail:
		return "FAIL"
	case Warn:
		return "WARN"
	default:
		return "Policy(" + strconv.Itoa(int(p)) + ")"
	}
}

// Check is one named dependency check.
type Check struct {
	// Name names the check in the table, the log and the /health body.
	Name string
	// Target is what the check reaches, with every secret already redacted.
	Target string
	// Policy is Fail or Warn; any other value is treated as Fail.
	Policy Policy
	// Timeout bounds one run; zero means DefaultTimeout.
	Timeout time.Duration
	// Run performs the check. A nil error is a pass.
	Run func(ctx context.Context) error
}

// Result is the outcome of one run of a Check.
type Result struct {
	Name     string
	Target   string
	Policy   Policy
	Err      error
	Duration time.Duration
}

// OK reports whether the check passed.
func (r Result) OK() bool { return r.Err == nil }

// Fields returns the result as key-value pairs for a structured log line:
// check, target, policy, result ("ok" or the error) and duration_ms.
func (r Result) Fields() []any {
	result := "ok"
	if r.Err != nil {
		result = r.Err.Error()
	}

	return []any{
		"check", r.Name,
		"target", r.Target,
		"policy", r.Policy.String(),
		"result", result,
		"duration_ms", r.Duration.Milliseconds(),
	}
}

// fails reports whether the result stops a start or turns /health to 503.
func (r Result) fails() bool { return r.Err != nil && r.Policy != Warn }

// errNoRun is the result of a check without a Run function.
var errNoRun = errors.New("check has no Run function")

// Run runs every check concurrently, each under its own timeout, and returns
// the results in the order of checks. A check that does not return within its
// timeout fails with [context.DeadlineExceeded] once it does return, so Run
// returns when the slowest check returns or times out.
func Run(ctx context.Context, checks []Check) []Result {
	results := make([]Result, len(checks))

	var wg sync.WaitGroup
	for i, c := range checks {
		wg.Go(func() {
			results[i] = runOne(ctx, c)
		})
	}
	wg.Wait()

	return results
}

func runOne(ctx context.Context, c Check) Result {
	r := Result{Name: c.Name, Target: c.Target, Policy: c.Policy}
	if c.Run == nil {
		r.Err = errNoRun

		return r
	}

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	err := c.Run(cctx)
	r.Duration = time.Since(start)
	if err == nil && cctx.Err() != nil {
		err = fmt.Errorf("no answer within %s: %w", timeout, cctx.Err())
	}
	r.Err = err

	return r
}

// Failed reports whether a check of policy Fail failed.
func Failed(results []Result) bool {
	for _, r := range results {
		if r.fails() {
			return true
		}
	}

	return false
}

// Table returns the results as an aligned text table with the columns CHECK,
// TARGET, POLICY, RESULT and DURATION, one row per result in their order.
func Table(results []Result) string {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "CHECK\tTARGET\tPOLICY\tRESULT\tDURATION")
	for _, r := range results {
		result := "ok"
		if r.Err != nil {
			result = oneLine(r.Err.Error())
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", r.Name, r.Target, r.Policy, result, r.Duration.Round(time.Millisecond))
	}
	_ = tw.Flush()

	return b.String()
}

// Monitor keeps the latest results of its checks and serves /health from
// them. It is safe for concurrent use.
type Monitor struct {
	checks []Check

	mu        sync.RWMutex
	results   []Result
	evaluated bool
}

// NewMonitor returns a Monitor of checks. Until its first evaluation it
// answers /health with 503.
func NewMonitor(checks ...Check) *Monitor {
	return &Monitor{checks: checks}
}

// Evaluate runs the monitor's checks once, keeps the results for /health and
// returns them.
func (m *Monitor) Evaluate(ctx context.Context) []Result {
	results := Run(ctx, m.checks)

	m.mu.Lock()
	m.results, m.evaluated = results, true
	m.mu.Unlock()

	return results
}

// Watch evaluates the checks at once and then every interval until ctx is
// done. A non-positive interval evaluates once.
func (m *Monitor) Watch(ctx context.Context, interval time.Duration) {
	m.Evaluate(ctx)
	if interval <= 0 {
		return
	}

	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.Evaluate(ctx)
		}
	}
}

// Results returns the latest results and whether there has been an
// evaluation.
func (m *Monitor) Results() ([]Result, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return append([]Result(nil), m.results...), m.evaluated
}

// ServeHTTP answers /health from the latest results, as plain text.
func (m *Monitor) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	status, body := m.answer()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func (m *Monitor) answer() (int, string) {
	results, evaluated := m.Results()
	if !evaluated {
		return http.StatusServiceUnavailable, "starting: no check has run yet\n"
	}

	var lines strings.Builder
	for _, r := range results {
		if r.Err != nil {
			lines.WriteString(oneLine(r.Name + ": " + r.Err.Error()))
			lines.WriteByte('\n')
		}
	}

	if Failed(results) {
		return http.StatusServiceUnavailable, lines.String()
	}

	return http.StatusOK, "ok\n" + lines.String()
}

// oneLine keeps a reason on one line of the table or the /health body.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
