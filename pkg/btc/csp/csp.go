// Package csp encodes, hashes and checks Bitcoin CSP proposal packages: the envelope
// (TeeStructs.BtcEnvelope), the confirmed-attempt proposal (TeeStructs.BtcConfirmedAttempt), their
// chain commitments, and the settlement instruction that names a package (Instruction). It also
// computes the values derived from an envelope's transaction: input scripts, sighashes, judged
// vsize (JudgedVSize), score (ScoreWith), the fill rule a first attempt's payment batch is judged
// by (CheckFillRule, with SweptInputs and LeanVSize), parent transactions, and the id an attempt is dispatched
// under (InstructionID, OpCommandOf).
//
// Transaction ids and block hashes are in internal byte order, the reverse of what bitcoind and
// block explorers print.
package csp
