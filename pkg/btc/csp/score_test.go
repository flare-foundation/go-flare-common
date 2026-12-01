package csp

import (
	"encoding/json"
	"math/big"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scoreVector is one entry of testdata/score_vectors.json.
type scoreVector struct {
	Name                 string `json:"name"`
	PaymentsDelivered    uint64 `json:"paymentsDelivered"`
	InputsConsumed       int64  `json:"inputsConsumed"`
	ChangeOutputsCreated int64  `json:"changeOutputsCreated"`
	FeeTerm              uint64 `json:"feeTerm"`
	// ExpectedScore is the score as decimal text, since not every JSON reader parses a uint96
	// number exactly.
	ExpectedScore string `json:"expectedScore"`
}

// loadScoreVectors returns the vectors in testdata/score_vectors.json.
func loadScoreVectors(t *testing.T) []scoreVector {
	t.Helper()
	raw, err := os.ReadFile("testdata/score_vectors.json")
	require.NoError(t, err)
	var vectors []scoreVector
	require.NoError(t, json.Unmarshal(raw, &vectors))
	return vectors
}

// rule1 returns ScoreWith's score of the given terms under p with RuleVersion1, failing the test on
// an error.
func rule1(t *testing.T, p ScoreParams, payments uint64, inputs, change int64, feeTerm uint64) Score {
	t.Helper()
	p.RuleVersion = RuleVersion1
	s, err := ScoreWith(p, payments, inputs, change, feeTerm)
	require.NoError(t, err)
	return s
}

// TestScoreWithRefusesOtherRuleVersions checks that ScoreWith returns ErrRuleVersion for any rule
// version other than RuleVersion1.
func TestScoreWithRefusesOtherRuleVersions(t *testing.T) {
	for _, v := range []uint8{0, 2, 255} {
		_, err := ScoreWith(ScoreParams{RuleVersion: v}, 1, 1, 1, 1)
		assert.ErrorIs(t, err, ErrRuleVersion, "ruleVersion %d", v)
	}
	_, err := ScoreWith(ScoreParams{RuleVersion: RuleVersion1}, 1, 1, 1, 1)
	assert.NoError(t, err)
}

// TestScoreGoldenVectors checks ScoreWith under RuleVersion1 with no free change outputs against
// testdata/score_vectors.json, that bits 32–63 of each expected score are zero, and that
// ScoreFromBig returns the same score.
func TestScoreGoldenVectors(t *testing.T) {
	for _, v := range loadScoreVectors(t) {
		t.Run(v.Name, func(t *testing.T) {
			want, ok := new(big.Int).SetString(v.ExpectedScore, 10)
			require.True(t, ok, "expectedScore %q is not a decimal", v.ExpectedScore)
			got := rule1(t, ScoreParams{}, v.PaymentsDelivered, v.InputsConsumed, v.ChangeOutputsCreated, v.FeeTerm)
			assert.Zero(t, got.Big().Cmp(want), "got %s, want %s", got, want)
			mid := new(big.Int).And(new(big.Int).Rsh(want, 32), big.NewInt(0xFFFFFFFF))
			assert.Zero(t, mid.Sign(), "bits 32–63 carry %s, which rule 1 keeps zero", mid)
			back, err := ScoreFromBig(want)
			require.NoError(t, err)
			assert.Equal(t, got, back)
		})
	}
}

// TestScoreOrdering checks on the ordering vectors that payments dominate pool improvement,
// improvement dominates the fee term, and equal terms give equal scores.
func TestScoreOrdering(t *testing.T) {
	byName := make(map[string]scoreVector)
	for _, v := range loadScoreVectors(t) {
		byName[v.Name] = v
	}
	score := func(name string) Score {
		v, ok := byName[name]
		require.True(t, ok, "vector %q not found", name)
		return rule1(t, ScoreParams{}, v.PaymentsDelivered, v.InputsConsumed, v.ChangeOutputsCreated, v.FeeTerm)
	}
	assert.Positive(t, score("ordering-payments-dominate-a").Cmp(score("ordering-payments-dominate-b")))
	assert.Positive(t, score("ordering-improvement-dominates-fee-a").Cmp(score("ordering-improvement-dominates-fee-b")))
	assert.Equal(t, score("ordering-equal-a"), score("ordering-equal-b"))
}

// verifierScore returns the rule 1 score computed as an FDC2 verifier computes it, over ints and a
// big.Int, with the free change allowance as a uint8:
//
//	poolImprovement = inputsConsumed − max(0, change − scoreFreeChangeOutputs) + 255
//	score           = payments << 80 | poolImprovement << 64 | (2^32 − 1 − feeTerm)
func verifierScore(paymentCount uint32, inputs, change int, feeTerm uint64, free uint8) *big.Int {
	const (
		improvementOffset = 255
		maxFeeTerm        = uint64(1)<<32 - 1
	)
	payments := min(uint64(paymentCount), 0xffff)
	charged := max(change-int(free), 0)
	imp := uint64(inputs - charged + improvementOffset)
	feeTerm = min(feeTerm, maxFeeTerm)
	s := new(big.Int).Lsh(new(big.Int).SetUint64(payments), 80)
	s.Or(s, new(big.Int).Lsh(new(big.Int).SetUint64(imp), 64))
	return s.Or(s, new(big.Int).SetUint64(maxFeeTerm-feeTerm))
}

// TestScoreWithIsTheTranscription checks that ScoreWith equals verifierScore under several free
// change allowances, over vectors covering the allowance, the improvement term's floor, more than
// 255 inputs and both field caps.
func TestScoreWithIsTheTranscription(t *testing.T) {
	vectors := []struct {
		payments       uint32
		inputs, change int
		feeTerm        uint64
	}{
		{0, 0, 0, 0},
		{1, 1, 1, 10_000},
		{2, 4, 1, 12_500},
		{2, 4, 3, 12_500},
		{2, 4, 6, 12_500},    // split past a free allowance of 4
		{7, 3, 8, 40_000},    // fragments: negative before the offset
		{0, 0, 255, 0},       // the widest change a uint8 cap admits, nothing consumed: the floor
		{0, 90, 1, 10_001},   // a consolidation
		{1, 300, 0, 10_000},  // more than 255 inputs
		{200, 20, 6, 15_000}, // a full first attempt
		{65535, 20, 2, 1},    // payments at the field's cap
		{70000, 20, 2, 1},    // payments over it
		{3, 5, 1, 1 << 40},   // a term over 32 bits
		{3, 5, 1, 1<<32 - 1}, // a zero fee's term, the field's cap
	}
	for _, free := range []uint8{0, 1, 4, 255} {
		sp := ScoreParams{FreeChangeOutputs: free}
		for _, v := range vectors {
			got := rule1(t, sp, uint64(v.payments), int64(v.inputs), int64(v.change), v.feeTerm)
			want := verifierScore(v.payments, v.inputs, v.change, v.feeTerm, free)
			assert.Zero(t, got.Big().Cmp(want), "free %d, %+v: got %#x, want %#x", free, v, got.Big(), want)
		}
	}
}

// TestFreeChangeOutputsMakeTheUsualSplitFree checks that with four free change outputs, four change
// outputs score as one and a fifth is charged.
func TestFreeChangeOutputsMakeTheUsualSplitFree(t *testing.T) {
	p := ScoreParams{FreeChangeOutputs: 4}
	one := rule1(t, p, 2, 6, 1, 1000)
	four := rule1(t, p, 2, 6, 4, 1000)
	five := rule1(t, p, 2, 6, 5, 1000)
	assert.Equal(t, one, four)
	assert.Positive(t, four.Cmp(five))
	assert.Equal(t, uint32(6+255), four.hi&0xFFFF, "improvement is inputs − charged + 255")
}

// TestScoreWithOrdersAsTheUnboundedTerm checks that, for equal payments and fee term, ScoreWith
// orders batches as their unbounded inputs − charged change does, for change counts up to 255 and
// input counts up to 250.
func TestScoreWithOrdersAsTheUnboundedTerm(t *testing.T) {
	type batch struct{ inputs, change int64 }
	var batches []batch
	for inputs := int64(0); inputs <= 250; inputs += 25 {
		for _, change := range []int64{0, 1, 2, 8, 64, 200, 255} {
			batches = append(batches, batch{inputs, change})
		}
	}
	for _, free := range []uint8{0, 4} {
		p := ScoreParams{FreeChangeOutputs: free}
		term := func(b batch) int64 { return b.inputs - max(b.change-int64(free), 0) }
		for _, a := range batches {
			for _, b := range batches {
				sa, sb := rule1(t, p, 3, a.inputs, a.change, 700), rule1(t, p, 3, b.inputs, b.change, 700)
				require.Equal(t, term(a) > term(b), sa.Cmp(sb) > 0, "free %d: %+v vs %+v", free, a, b)
				require.Equal(t, term(a) == term(b), sa == sb, "free %d: %+v vs %+v", free, a, b)
			}
		}
	}
}

// TestScoreWithBoundsTheImprovementField checks that an improvement term outside the domain a
// verifier scores saturates at its field's bounds without reaching the adjacent fields.
func TestScoreWithBoundsTheImprovementField(t *testing.T) {
	high := rule1(t, ScoreParams{}, 1, 1<<20, 0, 0)
	assert.Equal(t, uint32(0xFFFF), high.hi&0xFFFF)
	assert.Equal(t, uint32(1), high.hi>>shiftPayments)
	assert.Zero(t, high.lo>>32)

	low := rule1(t, ScoreParams{}, 1, 0, 1000, 0)
	assert.Zero(t, low.hi&0xFFFF)
	assert.Equal(t, uint32(1), low.hi>>shiftPayments)
}

// TestFeeTermRanksTheTargetFirst checks that FeeTerm is 10000 on the target, equal for double and
// half the target, and the field's cap for a zero fee, and that the score ranks the rate nearer the
// target higher on either side of it.
func TestFeeTermRanksTheTargetFirst(t *testing.T) {
	p := ScoreParams{RuleVersion: 1, FeeTargetBIPS: 10_000}
	const r, vsize = 2000, 500 // the target is 2000 sat/kvB: 1000 sat on 500 vB
	for _, c := range []struct{ fee, want uint64 }{
		{1000, 10_000}, // on target
		{2000, 20_000}, // double
		{500, 20_000},  // half
		{1100, 11_000}, // 10% over
		{0, 1<<32 - 1}, // pays nothing
	} {
		assert.Equal(t, c.want, p.FeeTerm(c.fee, vsize, r), "fee %d", c.fee)
	}
	score := func(fee uint64) Score { return rule1(t, p, 2, 4, 1, p.FeeTerm(fee, vsize, r)) }
	assert.Positive(t, score(1000).Cmp(score(1100)))
	assert.Positive(t, score(1100).Cmp(score(2000)))
	assert.Positive(t, score(1000).Cmp(score(900)))
	assert.Positive(t, score(900).Cmp(score(500)))
	assert.Equal(t, score(2000), score(500))
	assert.Equal(t, uint64(10_000), ScoreParams{FeeTargetBIPS: 20_000}.FeeTerm(2000, vsize, r))
}

// TestScoreCarriesNoHeight checks that bits 32–63 of a score are zero whatever the terms.
func TestScoreCarriesNoHeight(t *testing.T) {
	p := ScoreParams{FeeTargetBIPS: 10_000}
	for _, s := range []Score{rule1(t, p, 3, 4, 1, 10_000), rule1(t, p, 65535, 1<<20, 0, 0), rule1(t, p, 0, 0, 255, 1<<40)} {
		assert.Zero(t, s.lo>>32, "score %s", s)
	}
}

// TestScoreOutscores checks Outscores against CspProposals._contest: on the leader's block the
// whole score must be higher, or equal and requested in an earlier Flare block, and against a stale
// leader only the bits above FeeScoreBits count, with a tie going to the newer block whatever the
// request blocks.
func TestScoreOutscores(t *testing.T) {
	p := ScoreParams{FeeTargetBIPS: 10_000}
	leader := rule1(t, p, 3, 4, 1, 10_000)
	const leaderBlock = 10
	nearer := rule1(t, p, 3, 4, 1, 10_000-1)
	farther := rule1(t, p, 3, 4, 1, 40_000)
	morePayments := rule1(t, p, 4, 4, 1, 1<<32-1)
	fewerInputs := rule1(t, p, 3, 3, 1, 10_000)
	for _, tc := range []struct {
		name       string
		s          Score
		supersedes bool
		block      uint64
		want       bool
	}{
		{"an equal score requested in the leader's block", leader, false, leaderBlock, false},
		{"an equal score requested earlier", leader, false, leaderBlock - 1, true},
		{"an equal score requested later", leader, false, leaderBlock + 1, false},
		{"a nearer fee on the leader's block", nearer, false, leaderBlock + 1, true},
		{"a farther fee requested earlier", farther, false, leaderBlock - 1, false},
		{"more payments on the leader's block", morePayments, false, leaderBlock + 1, true},
		{"a copy against a stale leader", leader, true, leaderBlock + 1, true},
		{"a farther fee against a stale leader", farther, true, leaderBlock + 1, true},
		{"fewer inputs against a stale leader", fewerInputs, true, leaderBlock - 1, false},
		{"more payments against a stale leader", morePayments, true, leaderBlock + 1, true},
	} {
		assert.Equal(t, tc.want, tc.s.Outscores(leader, tc.supersedes, tc.block, leaderBlock), tc.name)
	}
	assert.Equal(t, 64, FeeScoreBits, "the contest compares score >> 64 against a stale leader")
}

// TestScoreBigRoundTrip checks that ScoreFromBig inverts Big across the 96 bits and refuses nil and
// values no uint96 holds. It also checks MaxScore's value, Cmp across the two words, ScoreFromUint64
// and MarshalText.
func TestScoreBigRoundTrip(t *testing.T) {
	for _, s := range []Score{{}, {hi: 1}, {lo: 1}, {hi: 0x0003_0105, lo: 0xFFFF_D8EF}, MaxScore} {
		back, err := ScoreFromBig(s.Big())
		require.NoError(t, err)
		assert.Equal(t, s, back)
	}
	assert.Equal(t, "ffffffffffffffffffffffff", MaxScore.Big().Text(16), "MaxScore is 2^96 - 1")
	for _, b := range []*big.Int{nil, big.NewInt(-1), new(big.Int).Lsh(big.NewInt(1), 96)} {
		_, err := ScoreFromBig(b)
		assert.Error(t, err, "%v", b)
	}
	assert.ErrorIs(t, func() error { _, err := ScoreFromBig(big.NewInt(-1)); return err }(), ErrScoreRange)
	assert.Positive(t, Score{hi: 1}.Cmp(Score{lo: ^uint64(0)}), "the top 32 bits outrank the low 64")
	assert.Equal(t, ScoreFromUint64(7), Score{lo: 7})
	text, err := rule1(t, ScoreParams{}, 1, 0, 0, 0).MarshalText()
	require.NoError(t, err)
	assert.Equal(t, rule1(t, ScoreParams{}, 1, 0, 0, 0).String(), string(text))
}
