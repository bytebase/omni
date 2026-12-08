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
	gapTemporal            = "PostgreSQL 18 temporal keys: WITHOUT OVERLAPS in PRIMARY KEY and UNIQUE (gram.y:4411 opt_without_overlaps) and PERIOD in FOREIGN KEY (gram.y:4426 optionalPeriodName), which the upgrade's temporal family adds"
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
	"without_overlaps.sql#1":    {omni: "reject@101", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#2":    {omni: "reject@97", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#3":    {omni: "reject@116", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#4":    {omni: "reject@275", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#13":   {omni: "reject@84", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#17":   {omni: "reject@85", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#20":   {omni: "reject@147", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#24":   {omni: "reject@124", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#28":   {omni: "reject@132", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#31":   {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#34":   {omni: "reject@98", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#35":   {omni: "reject@94", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#36":   {omni: "reject@113", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#37":   {omni: "reject@118", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#41":   {omni: "reject@142", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#46":   {omni: "reject@119", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#52":   {omni: "reject@125", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#60":   {omni: "reject@120", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#66":   {omni: "reject@86", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#80":   {omni: "reject@113", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#83":   {omni: "reject@108", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#90":   {omni: "reject@82", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#94":   {omni: "reject@82", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#98":   {omni: "reject@82", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#100":  {omni: "reject@82", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#127":  {omni: "reject@79", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#131":  {omni: "reject@79", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#135":  {omni: "reject@79", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#137":  {omni: "reject@79", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#164":  {omni: "reject@88", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#168":  {omni: "reject@88", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#172":  {omni: "reject@88", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#174":  {omni: "reject@88", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#201":  {omni: "reject@85", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#205":  {omni: "reject@85", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#209":  {omni: "reject@85", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#211":  {omni: "reject@85", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#233":  {omni: "reject@145", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#236":  {omni: "reject@115", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#242":  {omni: "reject@149", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#250":  {omni: "reject@144", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#289":  {omni: "reject@110", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#351":  {omni: "reject@129", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#383":  {omni: "reject@115", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#384":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#391":  {omni: "reject@86", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#392":  {omni: "reject@159", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#393":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#395":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#396":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#397":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#398":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#399":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#400":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#401":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#403":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#404":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#406":  {omni: "reject@147", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#407":  {omni: "reject@185", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#409":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#410":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#411":  {omni: "reject@185", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#412":  {omni: "reject@120", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#414":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#416":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#417":  {omni: "reject@106", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#423":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#426":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#428":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#445":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#474":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#476":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#491":  {omni: "reject@105", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#494":  {omni: "reject@107", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#497":  {omni: "reject@107", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#501":  {omni: "reject@155", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#504":  {omni: "reject@92", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#505":  {omni: "reject@176", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#506":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#508":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#509":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#510":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#511":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#512":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#513":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#514":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#516":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#517":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#519":  {omni: "reject@158", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#520":  {omni: "reject@202", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#522":  {omni: "reject@175", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#523":  {omni: "reject@117", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#524":  {omni: "reject@202", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#525":  {omni: "reject@132", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#526":  {omni: "reject@118", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#531":  {omni: "reject@117", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#534":  {omni: "reject@117", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#536":  {omni: "reject@117", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#553":  {omni: "reject@117", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#580":  {omni: "reject@117", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#582":  {omni: "reject@117", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#593":  {omni: "reject@157", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#597":  {omni: "reject@182", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#620":  {omni: "reject@185", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#621":  {omni: "reject@185", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#622":  {omni: "reject@233", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#625":  {omni: "reject@168", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#629":  {omni: "reject@199", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#652":  {omni: "reject@203", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#653":  {omni: "reject@203", pg: "accept", cause: gapTemporal},
	"without_overlaps.sql#654":  {omni: "reject@249", pg: "accept", cause: gapTemporal},
}
