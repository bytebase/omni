package pgregress

// A regressGap is a statement of the corpus that Parse and the parser pin's
// PostgreSQL answer differently: both verdicts, in compat.tsv's terms, and
// why they differ.
type regressGap struct {
	omni  string
	pg    string
	cause string
}

// The causes of the gaps. A false refusal is a statement PostgreSQL accepts
// and Parse refuses; a false accept, one Parse accepts and PostgreSQL
// refuses. The gram.y lines are pg/testdata/gram.y's.
const (
	// False refusals.
	gapFieldAfterSubscript = "a field selected after a subscript, c[1].f: Parse ends a column reference's indirection at the subscript (gram.y:16938 indirection_el)"
	gapSubqueryOp          = "an arithmetic operator before ANY or ALL, 33 * any (...): Parse reads only comparison operators there (gram.y:16671 subquery_Op takes all_Op)"
	gapMergeValues         = "an operator in MERGE's INSERT VALUES, ('a' || b): Parse refuses any operator in a value there (gram.y:12737 merge_values_clause takes expr_list)"
	gapWithLA              = "WITH ORDINALITY or WITH TIME starting a statement, a CTE so named: the lexer makes WITH WITH_LA there, and Parse has no WITH_LA cte_list (gram.y:13019 with_clause)"

	// False accepts.
	gapColumnNumber  = "ALTER INDEX ... ALTER COLUMN 0: the grammar action refuses a column number outside 1 to 32767 (22023, gram.y:2493), and Parse does not"
	gapSetWithOids   = "ALTER TABLE ... SET WITH OIDS, gone since PostgreSQL 12: gram.y keeps SET WITHOUT OIDS alone (gram.y:2732), and Parse still reads it"
	gapExistsOnEmpty = "an ON EMPTY clause on a JSON_TABLE EXISTS column: the column takes ON ERROR alone (gram.y:14394), and Parse reads ON EMPTY"
)

// regressGaps lists, by script and statement index (file#index), the
// statements of testdata/sql that Parse and the parser pin's PostgreSQL
// disagree on. A listed statement passes only while both give the recorded
// verdicts, so an entry cannot hide another failure and cannot outlive its
// gap: a fix fails the statement until the entry is removed, and so does an
// entry no statement holds. TestPGRegressMatchesPG prints the entry for a new
// disagreement; its cause is written by hand.
//
// This is the work list. An entry is not a way to make a new failure pass.
var regressGaps = map[string]regressGap{
	"alter_table.sql#60":        {omni: "accept", pg: "reject@35", cause: gapColumnNumber},
	"alter_table.sql#707":       {omni: "accept", pg: "reject@23", cause: gapSetWithOids},
	"arrays.sql#211":            {omni: "reject@12", pg: "accept", cause: gapSubqueryOp},
	"arrays.sql#212":            {omni: "reject@12", pg: "accept", cause: gapSubqueryOp},
	"arrays.sql#318":            {omni: "reject@12", pg: "accept", cause: gapFieldAfterSubscript},
	"domain.sql#132":            {omni: "reject@19", pg: "accept", cause: gapFieldAfterSubscript},
	"domain.sql#133":            {omni: "reject@39", pg: "accept", cause: gapFieldAfterSubscript},
	"domain.sql#135":            {omni: "reject@37", pg: "accept", cause: gapFieldAfterSubscript},
	"domain.sql#137":            {omni: "reject@57", pg: "accept", cause: gapFieldAfterSubscript},
	"domain.sql#138":            {omni: "reject@57", pg: "accept", cause: gapFieldAfterSubscript},
	"domain.sql#145":            {omni: "reject@37", pg: "accept", cause: gapFieldAfterSubscript},
	"domain.sql#146":            {omni: "reject@37", pg: "accept", cause: gapFieldAfterSubscript},
	"domain.sql#148":            {omni: "reject@68", pg: "accept", cause: gapFieldAfterSubscript},
	"domain.sql#149":            {omni: "reject@95", pg: "accept", cause: gapFieldAfterSubscript},
	"merge.sql#490":             {omni: "reject@200", pg: "accept", cause: gapMergeValues},
	"sqljson_jsontable.sql#118": {omni: "accept", pg: "reject@78", cause: gapExistsOnEmpty},
	"with.sql#301":              {omni: "reject@0", pg: "accept", cause: gapWithLA},
}
