package pgregress

// A regressGap is a statement of the corpus that Parse and the parser pin's
// PostgreSQL answer differently: both verdicts, in compat.tsv's terms, and
// why they differ.
type regressGap struct {
	omni  string
	pg    string
	cause string
}

// regressGaps lists, by script and statement index (file#index), the
// statements of testdata/sql that Parse and the parser pin's PostgreSQL
// disagree on. A listed statement passes only while both give the recorded
// verdicts, so an entry cannot hide another failure and cannot outlive its
// gap: a fix fails the statement until the entry is removed, and so does an
// entry no statement holds. TestPGRegressMatchesPG prints the entry for a new
// disagreement; its cause is written by hand.
//
// This is the work list. An entry is not a way to make a new failure pass.
//
// An entry's cause is a constant written beside the map: a false refusal (a
// statement PostgreSQL accepts and Parse refuses) or a false accept (one
// Parse accepts and PostgreSQL refuses), with the line of pg/testdata/gram.y
// that decides it. None is open.
var regressGaps = map[string]regressGap{}
