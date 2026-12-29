// The analyzed query: what AnalyzeSelectStmt makes of a SELECT once its names
// are resolved. A view keeps its own in View.AnalyzedQuery, and
// database_metadata.go reads that to type the view's columns.
//
// The types mirror PostgreSQL's Query, RangeTblEntry, Var and TargetEntry; a
// `pg:` note names the original. Names end in Q to tell these types from the
// parser's AST and the catalog's own objects.

package catalog

// =============================================================================
// Section 1 — Top-level Query
// =============================================================================

// Query is the analyzed form of a SELECT.
//
// pg: src/include/nodes/parsenodes.h — Query
//
// Field ordering parallels pg/catalog/query.go::Query for ease of review.
type Query struct {
	// CommandType is always CmdSelect: the analyzer handles only SELECT.
	CommandType CmdType

	// TargetList is the analyzed SELECT list, in output order. ResNo on each
	// entry is 1-based. ResJunk entries (helper columns synthesized for
	// GROUP BY and ORDER BY items) appear after non-junk entries.
	TargetList []*TargetEntryQ

	// RangeTable is the flattened set of input relations referenced by this
	// query level: base tables, FROM-clause subqueries, CTE references, and
	// JOIN result rows. Indices into this slice are referenced by VarExprQ
	// (RangeIdx) and JoinTreeQ (RTIndex on RangeTableRefQ / JoinExprNodeQ).
	//
	// Order is the discovery order during FROM-clause walking. Once analyzer
	// is done, the slice is immutable.
	RangeTable []*RangeTableEntryQ

	// JoinTree describes the structure of the FROM clause and the WHERE qual.
	// FromList contains top-level FROM items; nested JOINs become JoinExprNodeQ.
	// JoinTree.Quals is the WHERE expression.
	//
	// For set-operation queries (SetOp != SetOpNone), JoinTree is set to an
	// empty FromList with nil Quals. The "real" inputs are in LArg/RArg.
	JoinTree *JoinTreeQ

	// GroupClause is the GROUP BY list. Each entry references a TargetEntryQ
	// by index (1-based) into TargetList. WITH ROLLUP is not recorded.
	GroupClause []*SortGroupClauseQ

	// HavingQual is the HAVING expression, nil if absent.
	HavingQual AnalyzedExpr

	// SortClause is the ORDER BY list. Same indexing convention as GroupClause.
	SortClause []*SortGroupClauseQ

	// LimitCount and LimitOffset are the LIMIT / OFFSET expressions.
	// MySQL syntax: `LIMIT [offset,] count` or `LIMIT count OFFSET offset`.
	// Both forms are normalized into these two fields.
	LimitCount  AnalyzedExpr
	LimitOffset AnalyzedExpr

	// Distinct is true for SELECT DISTINCT.
	// Note: PG has a DistinctOn slice for `SELECT DISTINCT ON (...)`;
	// MySQL does not have that construct, so it is not modeled here.
	Distinct bool

	// Set operations: when SetOp != SetOpNone, LArg and RArg hold the analyzed
	// arms and TargetList describes the *result* shape of the set op (column
	// names, output types). RangeTable and JoinTree are empty.
	//
	// AllSetOp distinguishes UNION from UNION ALL, etc. It applies to *this*
	// level's SetOp only — nested set ops carry their own AllSetOp on
	// LArg/RArg recursively.
	SetOp    SetOpType
	AllSetOp bool
	LArg     *Query
	RArg     *Query

	// CTEList holds WITH-clause CTEs declared at this query level. Each CTE
	// is referenced from the RangeTable by an RTECTE entry whose CTEIndex
	// indexes into this slice.
	CTEList     []*CommonTableExprQ
	IsRecursive bool // WITH RECURSIVE

	// HasAggs is true if the analyzer found at least one aggregate call in
	// TargetList / HavingQual.
	// (Computed via FuncCallExprQ.IsAggregate, not by string-matching names.)
	HasAggs bool
}

// CmdType discriminates the kind of analyzed statement.
//
// pg: src/include/nodes/nodes.h — CmdType
type CmdType int

const (
	CmdSelect CmdType = iota
	CmdInsert
	CmdUpdate
	CmdDelete
)

// =============================================================================
// Section 2 — Target list
// =============================================================================

// TargetEntryQ represents one column in the SELECT list.
//
// pg: src/include/nodes/primnodes.h — TargetEntry
type TargetEntryQ struct {
	// Expr is the analyzed select-list expression. For `SELECT t.a`, this is
	// a *VarExprQ; for `SELECT a + 1`, this is an *OpExprQ; etc.
	Expr AnalyzedExpr

	// ResNo is the 1-based output position. Helper (junk) columns are
	// numbered after non-junk columns. Kept as a separate field (rather than
	// implied by slice index) because the analyzer may reorder TargetList
	// during set-operation column unification or DISTINCT processing.
	//
	// Note: PG's TargetEntry.resno is int16; we use plain int for simplicity.
	ResNo int

	// ResName is the output column name as it would appear in a result set
	// header. Either the user-provided alias (`SELECT a AS x`), the original
	// column name (`SELECT a`), or the synthesized expression text
	// (`SELECT a+1` → `a+1`).
	ResName string

	// ResJunk marks helper columns synthesized for GROUP BY and ORDER BY
	// items that don't appear in the user-visible select list. They are no
	// part of the output but referenced by GroupClause or SortClause.
	ResJunk bool

	// Provenance — set when Expr is a VarExprQ, from its RangeTable entry's
	// DBName and TableName (empty unless it is an RTERelation) and the column
	// name. database_metadata.go reads it to type view columns.
	//
	// Empty when the column is computed (`a+1`, `COUNT(*)`, `CASE ...`).
	// Multi-source provenance (e.g. COALESCE over two columns) is the
	// lineage walker's responsibility, not this shortcut field's.
	ResOrigDB    string
	ResOrigTable string
	ResOrigCol   string
}

// SortGroupClauseQ references a TargetEntryQ from GROUP BY / ORDER BY / DISTINCT.
//
// pg: src/include/nodes/parsenodes.h — SortGroupClause
//
// MySQL note: PG's SortGroupClause carries equality- and sort-operator OIDs;
// we don't (no operator OID space).
type SortGroupClauseQ struct {
	// TargetIdx is the 1-based index into Query.TargetList.
	// Note: PG's TLESortGroupRef is 0-based; we standardize on 1-based here
	// to match TargetEntryQ.ResNo and avoid arithmetic shifts.
	TargetIdx int

	// Descending controls sort order.
	Descending bool

	// NullsFirst is preserved for symmetry with PG; MySQL has no
	// `NULLS FIRST` / `NULLS LAST` syntax. The analyzer always sets it to
	// MySQL's default behavior:
	//   - ASC  → NULLs sort first
	//   - DESC → NULLs sort last
	NullsFirst bool
}

// =============================================================================
// Section 3 — Range table
// =============================================================================

// RTEKind discriminates the variant of a RangeTableEntryQ.
//
// pg: src/include/nodes/parsenodes.h — RTEKind
type RTEKind int

const (
	// RTERelation is a base table or view referenced from FROM.
	//
	// For views: the analyzer sets IsView=true and ViewAlgorithm. The view's
	// underlying body is NOT substituted into Subquery; View.AnalyzedQuery
	// holds it.
	RTERelation RTEKind = iota

	// RTESubquery is a subquery in FROM (`FROM (SELECT ...) AS x`).
	// Subquery holds the analyzed inner Query. DBName and TableName are
	// empty; the user-visible name is in Alias / ERef.
	RTESubquery

	// RTEJoin is the synthetic RTE created for the result of a JOIN
	// expression. ColNames holds the *coalesced* column list (NATURAL JOIN
	// and USING merge same-named columns); the underlying tables remain in
	// the RangeTable as separate RTEs referenced by JoinExprNodeQ.Left/Right.
	RTEJoin

	// RTECTE is a reference to a CTE declared in WITH. CTEIndex indexes into
	// the enclosing Query.CTEList; the CTE body itself is
	// `Query.CTEList[i].Query`.
	RTECTE
)

// RangeTableEntryQ represents one entry in Query.RangeTable.
//
// pg: src/include/nodes/parsenodes.h — RangeTblEntry
//
// # Identification
//
// MySQL has no schema namespace, so we identify base relations by the
// (DBName, TableName) pair instead of by an OID.
//
// # Per-Kind Field Applicability
//
//	Field           RTERelation  RTESubquery  RTEJoin  RTECTE
//	-------------   -----------  -----------  -------  ------
//	DBName              ✓            -          -         -
//	TableName           ✓            -          -         -
//	Temporary           ✓            -          -         -
//	Alias               ✓            ✓          -         ✓
//	ERef                ✓            ✓          ✓         ✓
//	ColNames            ✓            ✓          ✓         ✓
//	Subquery            -            ✓          -         ✓ (mirror)
//	JoinType            -            -          ✓         -
//	JoinUsing           -            -          ✓         -
//	CTEIndex            -            -          -         ✓
//	CTEName             -            -          -         ✓
//	Lateral             -            ✓          -         -
//	IsView              ✓            -          -         -
//	ViewAlgorithm       ✓            -          -         -
//
// Fields not applicable to a kind are zero-valued. The analyzer must enforce
// this; consumers may assume it.
type RangeTableEntryQ struct {
	Kind RTEKind

	// DBName / TableName — populated for RTERelation only (the underlying
	// base table or view). For other kinds these are empty; the user-visible
	// name is in Alias / ERef.
	DBName    string
	TableName string

	// Temporary — RTERelation only: the name resolved to a temporary table of
	// the session, which shadows the database's table of the name.
	Temporary bool

	// Alias is the user-provided alias (`FROM t AS x` → "x"). Empty if none.
	Alias string

	// ERef is the *effective reference name* used to qualify columns from
	// this RTE. It is Alias if non-empty, else TableName, else a synthesized
	// name for unaliased subqueries. Always populated.
	ERef string

	// Column catalog — present for ALL kinds. The analyzer populates it
	// differently per kind:
	//   - RTERelation: from the catalog (table/view definition)
	//   - RTESubquery: from Subquery.TargetList (non-junk columns)
	//   - RTECTE:      from the CTE body's TargetList
	//   - RTEJoin:     from the join's coalesced column list
	ColNames []string

	// Subquery is populated for RTESubquery, and mirrors the CTE body for
	// RTECTE (for convenience when walking).
	//
	// IMPORTANT: For RTERelation referring to a view, Subquery is NOT
	// populated; see the RTERelation doc.
	Subquery *Query

	// JoinType / JoinUsing — populated for RTEJoin only. Mirrors the
	// corresponding JoinExprNodeQ for convenience during lineage walking.
	//
	// Invariant: JoinType here MUST equal the corresponding
	// JoinExprNodeQ.JoinType, and JoinUsing MUST equal JoinExprNodeQ.UsingClause.
	// The analyzer maintains this; consumers may assume it.
	JoinType  JoinTypeQ
	JoinUsing []string // USING column names, in source order

	// CTEIndex / CTEName — populated for RTECTE.
	// CTEIndex is the index into Query.CTEList of the referenced CTE.
	CTEIndex int
	CTEName  string

	// Lateral marks an RTESubquery as LATERAL, allowing it
	// to reference columns from earlier FROM items in the same FROM clause.
	// MySQL 8.0.14+.
	Lateral bool

	// View metadata — populated when an RTERelation references a view.
	//   IsView=false, ViewAlgorithm=ViewAlgNone   → not a view
	//   IsView=true,  ViewAlgorithm=ViewAlgMerge  → MERGE view
	//   IsView=true,  ViewAlgorithm=ViewAlgTemptable → TEMPTABLE view
	//   IsView=true,  ViewAlgorithm=ViewAlgUndefined → UNDEFINED (MySQL chooses)
	// Consumers MUST check IsView before interpreting ViewAlgorithm — the
	// zero value (ViewAlgNone) means "not a view", not "undefined view".
	IsView        bool
	ViewAlgorithm ViewAlgorithm
}

// ViewAlgorithm mirrors the MySQL `ALGORITHM` clause on CREATE VIEW.
//
// MySQL doc: https://dev.mysql.com/doc/refman/8.0/en/view-algorithms.html
type ViewAlgorithm int

const (
	// ViewAlgNone is the zero value used when the RTE is not a view at all.
	// IsView=false implies ViewAlgorithm == ViewAlgNone.
	ViewAlgNone ViewAlgorithm = iota

	// ViewAlgUndefined — MySQL chooses MERGE if possible, else TEMPTABLE.
	// User wrote no ALGORITHM clause, or wrote ALGORITHM=UNDEFINED explicitly.
	ViewAlgUndefined

	// ViewAlgMerge — view body is rewritten into the referencing query.
	ViewAlgMerge

	// ViewAlgTemptable — view is materialized into a temporary table.
	ViewAlgTemptable
)

// =============================================================================
// Section 4 — Join tree
// =============================================================================

// JoinTreeQ describes the FROM clause and WHERE clause structure.
//
// pg: src/include/nodes/primnodes.h — FromExpr
type JoinTreeQ struct {
	// FromList holds the top-level FROM items, each one a JoinNode.
	// `FROM a, b, c` produces three RangeTableRefQ entries; nested JOINs
	// produce JoinExprNodeQ entries.
	//
	// Empty for set-operation queries (Query.SetOp != SetOpNone).
	FromList []JoinNode

	// Quals is the analyzed WHERE expression, nil if no WHERE clause.
	// Always nil for set-operation queries.
	Quals AnalyzedExpr
}

// JoinNode is the interface for items in a JoinTreeQ's FromList and for the
// children of a JoinExprNodeQ. Implementations: *RangeTableRefQ, *JoinExprNodeQ.
type JoinNode interface {
	joinNodeTag()
}

// RangeTableRefQ is a leaf in the join tree — a reference to a single RTE.
//
// pg: src/include/nodes/primnodes.h — RangeTblRef
type RangeTableRefQ struct {
	// RTIndex is the 0-based index into the enclosing Query.RangeTable.
	RTIndex int
}

func (*RangeTableRefQ) joinNodeTag() {}

// JoinExprNodeQ represents a JOIN expression in the FROM clause.
//
// pg: src/include/nodes/primnodes.h — JoinExpr
//
// The join itself produces an RTEJoin entry in the enclosing Query.RangeTable;
// RTIndex is the index of that synthetic RTE. The join's input rows come from
// Left and Right (each a RangeTableRefQ or another JoinExprNodeQ).
//
// Invariant: this node's JoinType MUST equal the corresponding
// `Query.RangeTable[RTIndex].JoinType`, and UsingClause MUST equal that RTE's
// JoinUsing. The analyzer maintains both copies in sync.
type JoinExprNodeQ struct {
	JoinType    JoinTypeQ
	Left        JoinNode
	Right       JoinNode
	Quals       AnalyzedExpr // ON expression, nil for CROSS / NATURAL / USING-only
	UsingClause []string     // USING (col, col, ...) — empty if not used
	Natural     bool         // NATURAL JOIN flag
	RTIndex     int          // index of this join's synthetic RTE in RangeTable
}

func (*JoinExprNodeQ) joinNodeTag() {}

// JoinTypeQ discriminates the kind of JOIN.
//
// MySQL note: includes STRAIGHT_JOIN (MySQL-only optimizer hint that forces
// left-to-right join order). The hint affects optimizer behavior but not
// lineage.
//
// Naming: this enum is `JoinTypeQ` (with Q) because `mysql/ast.JoinType`
// already exists. The Q suffix is mechanically forced here, not stylistic.
type JoinTypeQ int

const (
	JoinInner JoinTypeQ = iota
	JoinLeft
	JoinRight
	JoinCross
	JoinStraight // STRAIGHT_JOIN — MySQL-only
	// Note: MySQL does NOT support FULL OUTER JOIN.
)

// =============================================================================
// Section 5 — CTE
// =============================================================================

// CommonTableExprQ is an analyzed CTE declared in a WITH clause.
//
// pg: src/include/nodes/parsenodes.h — CommonTableExpr
type CommonTableExprQ struct {
	// Name is the CTE name (`WITH x AS (...)` → "x").
	Name string

	// ColumnNames is the optional explicit column rename list
	// (`WITH x(a, b) AS (...)`). Empty if not specified.
	ColumnNames []string

	// Query is the analyzed body. For recursive CTEs, the analyzer handles
	// the self-reference by giving the CTE its own RTECTE entry visible to
	// its own body during analysis.
	Query *Query

	// Recursive marks WITH RECURSIVE CTEs.
	Recursive bool
}

// =============================================================================
// Section 6 — Set operations
// =============================================================================

// SetOpType discriminates the kind of set operation in a Query.
//
// MySQL gained INTERSECT and EXCEPT in 8.0.31; UNION has been supported
// since the beginning. The All distinction (UNION vs UNION ALL) is carried
// on Query.AllSetOp rather than as separate enum values.
type SetOpType int

const (
	SetOpNone SetOpType = iota
	SetOpUnion
	SetOpIntersect
	SetOpExcept
)

// =============================================================================
// Section 7 — AnalyzedExpr interface and implementations
// =============================================================================

// AnalyzedExpr is the interface implemented by all post-analysis expression
// nodes. It exposes the resolved type of the expression's result, plus an
// unexported tag method to close the interface.
//
// pg: src/include/nodes/primnodes.h — Expr (base node)
//
// Naming: this interface does NOT carry a Q suffix because interfaces are
// category labels rather than IR nodes themselves. PG also uses
// `AnalyzedExpr`.
//
// exprType is nil wherever the analyzer has no type for the expression, so
// consumers must handle nil. BoolExprQ, NullTestExprQ, InListExprQ,
// BetweenExprQ and LikeExprQ always return BoolType.
type AnalyzedExpr interface {
	// exprType returns the resolved result type, or nil when unknown.
	exprType() *ResolvedType

	// analyzedExprTag closes the interface to this package's types.
	analyzedExprTag()
}

// BoolType is the package-level singleton for boolean-result expressions.
// MySQL has no native BOOLEAN type; TINYINT(1) is the conventional encoding.
// Boolean-result nodes return it from exprType, so their type is never nil.
//
// Note that this uses BaseTypeTinyIntBool, not BaseTypeTinyInt — see
// MySQLBaseType § 10 for the rationale.
var BoolType = &ResolvedType{
	BaseType: BaseTypeTinyIntBool,
}

// ----------------------------------------------------------------------------
// VarExprQ — resolved column reference. The single most important node kind.
// ----------------------------------------------------------------------------

// VarExprQ is a resolved column reference: an `(RangeIdx, AttNum)` coordinate
// into the enclosing Query's RangeTable.
//
// pg: src/include/nodes/primnodes.h — Var
//
// Lineage extraction traverses the TargetList collecting VarExprQs and
// resolves each one through the RangeTable:
//
//   - RTERelation: terminal — emit (DBName, TableName, ColNames[AttNum-1])
//   - RTESubquery: recurse into Subquery.TargetList[AttNum-1].Expr
//   - RTECTE:      recurse into the CTE body's TargetList[AttNum-1].Expr
//   - RTEJoin:     dispatch to the underlying Left/Right RTE based on which
//     side the column was coalesced from
type VarExprQ struct {
	// RangeIdx is the 0-based index into Query.RangeTable.
	RangeIdx int

	// AttNum is the 1-based column number within
	// `Query.RangeTable[RangeIdx].ColNames`. Matches PG convention so lineage
	// algorithms port without arithmetic shifts.
	AttNum int

	// LevelsUp distinguishes correlated subquery references:
	//   0 = column from this query level
	//   1 = column from immediate enclosing query
	//   ...
	LevelsUp int
}

func (*VarExprQ) analyzedExprTag()        {}
func (*VarExprQ) exprType() *ResolvedType { return nil }

// ----------------------------------------------------------------------------
// ConstExprQ — typed constant.
// ----------------------------------------------------------------------------

// ConstExprQ is a literal value with a resolved type.
//
// pg: src/include/nodes/primnodes.h — Const
type ConstExprQ struct {
	Type   *ResolvedType
	IsNull bool
	// Value is the textual form as the lexer produced it. Its
	// numeric format is kept.
	Value string
	// Keyword marks a bare keyword argument — the temporal unit of
	// TIMESTAMPDIFF/TIMESTAMPADD, the format type of GET_FORMAT. It carries no
	// lineage, like any constant.
	Keyword bool
	// IsString marks a string literal, which stays one whatever its text looks like: '001' is
	// no number. Introducer is the charset it was written with, as in _latin1'a', "" for none.
	IsString   bool
	Introducer string
	// collation is the collation a string literal without an introducer
	// took from the session it was analyzed in (collation_connection).
	collation viewCollationInfo
}

func (*ConstExprQ) analyzedExprTag()          {}
func (c *ConstExprQ) exprType() *ResolvedType { return c.Type }

// ----------------------------------------------------------------------------
// FuncCallExprQ — scalar / aggregate / window function call.
// ----------------------------------------------------------------------------

// FuncCallExprQ is a resolved function invocation. Aggregates and window
// functions are NOT separated into their own node types (PG has Aggref and
// WindowFunc); instead, IsAggregate distinguishes aggregates and Over
// distinguishes window functions. This matches the MySQL parser's choice and
// keeps the IR smaller.
//
// pg: src/include/nodes/primnodes.h — FuncExpr / Aggref / WindowFunc (merged)
type FuncCallExprQ struct {
	// Schema is the explicit database qualifier for a stored function call
	// (e.g. "db1" in `db1.abs()`). Empty for unqualified calls.
	Schema string

	// Name is the canonical lowercase function name (e.g. "concat", "count").
	Name string

	// Args are the analyzed arguments in source order.
	Args []AnalyzedExpr

	// IsAggregate marks this call as an aggregate function (COUNT, SUM, AVG,
	// MIN, MAX, GROUP_CONCAT, etc.). Set by the analyzer based on a function
	// catalog, NOT by string-matching `Name` at consumer sites. Lineage
	// walkers and HasAggs validation use this field directly.
	IsAggregate bool

	// JSONValueClauses is what follows JSON_VALUE's path, as the engine stores it. It is text
	// because no clause holds anything to resolve: its default is a literal, and the literals
	// it takes (DATE'...', 0x61) keep their spelling here and have no analyzed form.
	JSONValueClauses string

	// Distinct marks aggregates with DISTINCT, e.g. COUNT(DISTINCT x).
	// Always false for non-aggregate functions.
	Distinct bool

	// SpacedParen marks a generic call whose name is an adjacency-gated builtin
	// keyword written with a space before '(' — `count (a)`, `max (1, 2)`. The
	// space is why it is a generic call and not the builtin, so it is never an
	// aggregate here.
	SpacedParen bool

	// ResultType comes from the builtin return-type table, a stored function's
	// RETURNS, or JSON_VALUE's RETURNING clause; nil when none gives a type.
	ResultType *ResolvedType
}

func (*FuncCallExprQ) analyzedExprTag()          {}
func (f *FuncCallExprQ) exprType() *ResolvedType { return f.ResultType }

// ----------------------------------------------------------------------------
// OpExprQ — binary / unary operator expression.
// ----------------------------------------------------------------------------

// OpExprQ is a resolved operator application. Operators are represented by
// their canonical text (`+`, `=`, `LIKE`, `IS DISTINCT FROM`) rather than by
// an OID — MySQL has no operator OID space, and PG-style operator
// overloading is absent.
//
// LIKE is a LikeExprQ, not an OpExprQ. The JSON operators `->` and `->>` are
// OpExprQs with those Op texts.
//
// pg: src/include/nodes/primnodes.h — OpExpr
type OpExprQ struct {
	Op string

	// Left is nil for prefix unary operators (e.g. `-x`).
	// `NOT x` uses BoolExprQ, not OpExprQ.
	Left  AnalyzedExpr
	Right AnalyzedExpr
}

func (*OpExprQ) analyzedExprTag()        {}
func (*OpExprQ) exprType() *ResolvedType { return nil }

// ----------------------------------------------------------------------------
// BoolExprQ — AND / OR / NOT.
// ----------------------------------------------------------------------------

// BoolExprQ is a logical combinator.
//
// pg: src/include/nodes/primnodes.h — BoolExpr
type BoolExprQ struct {
	Op   BoolOpType
	Args []AnalyzedExpr // single arg for NOT
}

// BoolOpType enumerates AND / OR / NOT.
type BoolOpType int

const (
	BoolAnd BoolOpType = iota
	BoolOr
	BoolNot
)

func (*BoolExprQ) analyzedExprTag()        {}
func (*BoolExprQ) exprType() *ResolvedType { return BoolType }

// ----------------------------------------------------------------------------
// CaseExprQ — CASE WHEN.
// ----------------------------------------------------------------------------

// CaseExprQ is both forms of CASE:
//
//	simple:   CASE x WHEN 1 THEN ... WHEN 2 THEN ... ELSE ... END
//	searched: CASE WHEN cond1 THEN ... WHEN cond2 THEN ... ELSE ... END
//
// TestExpr is non-nil for the simple form, nil for the searched form.
//
// pg: src/include/nodes/primnodes.h — CaseExpr
type CaseExprQ struct {
	TestExpr AnalyzedExpr // nil for searched CASE
	Args     []*CaseWhenQ
	Default  AnalyzedExpr // ELSE branch; nil if absent
}

// CaseWhenQ is one WHEN/THEN arm of a CASE expression.
//
// pg: src/include/nodes/primnodes.h — CaseWhen
type CaseWhenQ struct {
	Cond AnalyzedExpr
	Then AnalyzedExpr
}

func (*CaseExprQ) analyzedExprTag()        {}
func (*CaseExprQ) exprType() *ResolvedType { return nil }

// ----------------------------------------------------------------------------
// CoalesceExprQ — COALESCE / IFNULL.
// ----------------------------------------------------------------------------

// CoalesceExprQ is a COALESCE() call. IFNULL is normalized to a 2-arg
// CoalesceExprQ by the analyzer.
//
// pg: src/include/nodes/primnodes.h — CoalesceExpr
type CoalesceExprQ struct {
	Args     []AnalyzedExpr
	IsIfNull bool
}

func (*CoalesceExprQ) analyzedExprTag()        {}
func (*CoalesceExprQ) exprType() *ResolvedType { return nil }

// ----------------------------------------------------------------------------
// NullTestExprQ — IS NULL / IS NOT NULL.
// ----------------------------------------------------------------------------

// NullTestExprQ is the IS [NOT] NULL predicate.
//
// pg: src/include/nodes/primnodes.h — NullTest
type NullTestExprQ struct {
	Arg    AnalyzedExpr
	IsNull bool // true = IS NULL, false = IS NOT NULL
}

func (*NullTestExprQ) analyzedExprTag()        {}
func (*NullTestExprQ) exprType() *ResolvedType { return BoolType }

// ----------------------------------------------------------------------------
// SubLinkExprQ — subquery expression (EXISTS, IN, scalar, ALL/ANY).
// ----------------------------------------------------------------------------

// SubLinkExprQ is a subquery used as an expression: `EXISTS (...)`,
// `x IN (SELECT ...)`, `(SELECT ...)`, `x = ANY (...)`.
//
// Note: `x IN (1, 2, 3)` (non-subquery) is NOT a SubLinkExprQ — it is an
// InListExprQ. The two are kept separate so consumers can distinguish them
// without having to peek at the right-hand side.
//
// pg: src/include/nodes/primnodes.h — SubLink
type SubLinkExprQ struct {
	Kind SubLinkKind

	// TestExpr is the left-hand side for ALL / ANY / IN forms; nil for
	// EXISTS and scalar.
	TestExpr AnalyzedExpr

	// Op is the comparison operator for ALL / ANY / IN forms ("=", "<", ...).
	// For SubLinkIn, the comparison is implicitly "=". Empty for EXISTS /
	// scalar.
	Op string

	// Subquery is the analyzed inner SELECT.
	Subquery *Query
}

// SubLinkKind discriminates the subquery flavor.
type SubLinkKind int

const (
	SubLinkExists SubLinkKind = iota // EXISTS (...)
	SubLinkScalar                    // (SELECT ...) used as scalar
	SubLinkIn                        // x IN (SELECT ...)
	SubLinkAny                       // x op ANY (SELECT ...)
	SubLinkAll                       // x op ALL (SELECT ...)
)

func (*SubLinkExprQ) analyzedExprTag()        {}
func (*SubLinkExprQ) exprType() *ResolvedType { return nil }

// ----------------------------------------------------------------------------
// InListExprQ — x IN (literal_list).
// ----------------------------------------------------------------------------

// InListExprQ is `x IN (1, 2, 3)` — the non-subquery form. Modeled as its
// own node (rather than lowered to a chain of OR/=) so lineage walkers can
// introspect the list.
//
// pg: src/include/nodes/primnodes.h — ScalarArrayOpExpr (different shape)
type InListExprQ struct {
	Arg     AnalyzedExpr
	List    []AnalyzedExpr
	Negated bool // true for NOT IN
}

func (*InListExprQ) analyzedExprTag()        {}
func (*InListExprQ) exprType() *ResolvedType { return BoolType }

// ----------------------------------------------------------------------------
// BetweenExprQ — x BETWEEN a AND b.
// ----------------------------------------------------------------------------

// BetweenExprQ is `x BETWEEN a AND b` (and the negated `NOT BETWEEN` form).
// Modeled as its own node rather than lowered to `BoolAnd(>=, <=)`. The lineage walker
// descends into Arg, Lower, and Upper.
//
// pg: src/parser/parse_expr.c — transformAExprBetween (lowered in PG; we keep)
type BetweenExprQ struct {
	Arg     AnalyzedExpr
	Lower   AnalyzedExpr
	Upper   AnalyzedExpr
	Negated bool // true for NOT BETWEEN
}

func (*BetweenExprQ) analyzedExprTag()        {}
func (*BetweenExprQ) exprType() *ResolvedType { return BoolType }

// LikeExprQ is `x [NOT] LIKE pattern [ESCAPE escape]`.
type LikeExprQ struct {
	Arg     AnalyzedExpr
	Pattern AnalyzedExpr
	Escape  AnalyzedExpr
	Negated bool
}

func (*LikeExprQ) analyzedExprTag()        {}
func (*LikeExprQ) exprType() *ResolvedType { return BoolType }

// CollateExprQ is `x COLLATE collation`: x's value and type under the
// collation named, which is lower-cased.
type CollateExprQ struct {
	Arg       AnalyzedExpr
	Collation string
}

func (*CollateExprQ) analyzedExprTag()          {}
func (e *CollateExprQ) exprType() *ResolvedType { return e.Arg.exprType() }

// ----------------------------------------------------------------------------
// CastExprQ — explicit CAST / CONVERT.
// ----------------------------------------------------------------------------

// CastExprQ is an *explicit* type cast: `CAST(x AS UNSIGNED)`,
// `CONVERT(x, CHAR)`.
//
// Implicit casts inserted by MySQL during expression evaluation are NOT
// materialized as CastExprQ nodes.
//
// pg: src/include/nodes/parsenodes.h — TypeCast (raw form),
//
//	src/include/nodes/primnodes.h — CoerceViaIO / RelabelType (analyzed form)
type CastExprQ struct {
	Arg        AnalyzedExpr
	TargetType *ResolvedType

	// AtTimeZone is the zone of CAST(x AT TIME ZONE [INTERVAL] 'tz' AS DATETIME), ""
	// when there is none; AtTimeZoneInterval records the INTERVAL word.
	AtTimeZone         string
	AtTimeZoneInterval bool
}

func (*CastExprQ) analyzedExprTag()          {}
func (c *CastExprQ) exprType() *ResolvedType { return c.TargetType }

// IntervalExprQ represents an analyzed INTERVAL value unit expression.
type IntervalExprQ struct {
	Value AnalyzedExpr
	Unit  string
}

func (*IntervalExprQ) analyzedExprTag()        {}
func (*IntervalExprQ) exprType() *ResolvedType { return nil }

// ----------------------------------------------------------------------------
// Unmodeled expressions
// ----------------------------------------------------------------------------
//
// An expression with no node here, such as `MATCH (col) AGAINST (...)`, fails
// analysis with an "unsupported expression type in analyzer" error rather
// than being dropped.

// =============================================================================
// Section 8 — ResolvedType + MySQLBaseType
// =============================================================================

// ResolvedType is the analyzed-time MySQL type representation used by
// expression nodes (FuncCallExprQ.ResultType, CastExprQ.TargetType, etc.).
//
// # Naming
//
// Not ColumnType, which would collide with the string field
// Column.ColumnType: this is the resolved type of an expression or column at
// analyzer output.
//
// # Status
//
// The analyzer produces it for constants, function results and cast targets;
// a column reference's type is looked up from the catalog when it is needed.
//
// # Design principle
//
// Track only the modifiers that change one of:
//   - the value range of the type
//   - the storage layout of the type
//   - the comparison/sort behavior
//   - client-visible semantics (e.g. TINYINT(1)-as-bool)
//
// Modifiers that MySQL itself normalizes away (integer display width,
// ZEROFILL on 8.0.17+) are NOT tracked. Column-level properties
// (Nullable, AutoIncrement, Default, Comment) belong on the Column struct,
// not here.
//
// MySQL doc: https://dev.mysql.com/doc/refman/8.0/en/data-types.html
type ResolvedType struct {
	// BaseType is the type's identity. See MySQLBaseType for the value list.
	BaseType MySQLBaseType

	// Unsigned applies to integer and decimal/float families. Doubles the
	// non-negative range for integers and shifts the range for decimal/float.
	Unsigned bool

	// Length is the parameterized length for fixed/variable-length types:
	//   - VARCHAR(N), CHAR(N), VARBINARY(N), BINARY(N), BIT(N)
	//
	// NOT used for integer types (INT(N) is deprecated display width;
	// MySQL 8.0.17+ strips it. Special-cased TINYINT(1) is represented via
	// BaseType=BaseTypeTinyIntBool, not via Length.)
	//
	// NOT used for TEXT/BLOB families (the size variants are different
	// BaseTypes: TINYTEXT/TEXT/MEDIUMTEXT/LONGTEXT).
	//
	// 0 if unset.
	Length int

	// Precision and Scale are for fixed-point types: DECIMAL(P, S), NUMERIC(P, S).
	// Both 0 if unset.
	Precision int
	Scale     int

	// Charset and Collation apply to string-like types and ENUM/SET. Required
	// for SDL diff fidelity (changing a column's collation triggers schema
	// changes in MySQL).
	Charset   string
	Collation string

	// widthUnknown marks a functional key part type the catalog could not
	// infer, held as a placeholder VARCHAR(255): a key-width limit judged on it
	// would refuse an index MySQL takes.
	widthUnknown bool
}

// MySQLBaseType is the typed enumeration of MySQL base type identities.
//
// One value per distinct type as MySQL itself reports them through
// `SHOW COLUMNS` and `information_schema.COLUMNS`. Storage size, value range,
// and client-visible semantics are properties of the BaseType, not of any
// modifier slot in ResolvedType.
//
// # Special case: TINYINT(1)
//
// MySQL 8.0.17 deprecated integer display widths, so `INT(11)` and `INT(5)`
// are normalized to plain `INT`. The single exception is `TINYINT(1)`,
// which MySQL preserves because client libraries (Connector/J, mysqlclient,
// etc.) treat `TINYINT(1)` columns as boolean.
//
// We model this by giving `TINYINT(1)` its own BaseType
// (`BaseTypeTinyIntBool`) rather than carrying a `DisplayWidth` field on
// ResolvedType. This makes the special case explicit at the type level,
// keeps integer handling code free of display-width branches, and lets SDL
// diff distinguish `TINYINT(1)` from `TINYINT` automatically.
//
// MySQL doc: https://dev.mysql.com/doc/refman/8.0/en/data-types.html
type MySQLBaseType int

const (
	BaseTypeUnknown MySQLBaseType = iota

	// Integer family
	BaseTypeTinyInt
	BaseTypeTinyIntBool // TINYINT(1) — client libraries treat as boolean
	BaseTypeSmallInt
	BaseTypeMediumInt
	BaseTypeInt
	BaseTypeBigInt

	// Fixed point
	BaseTypeDecimal // DECIMAL / NUMERIC

	// Floating point
	BaseTypeFloat
	BaseTypeDouble // DOUBLE / REAL

	// Bit
	BaseTypeBit // BIT(N)

	// Date / time
	BaseTypeDate
	BaseTypeDateTime
	BaseTypeTimestamp // distinct from DATETIME (timezone semantics differ)
	BaseTypeTime
	BaseTypeYear

	// Strings
	BaseTypeChar
	BaseTypeVarchar
	BaseTypeBinary
	BaseTypeVarBinary
	BaseTypeTinyText
	BaseTypeText
	BaseTypeMediumText
	BaseTypeLongText
	BaseTypeTinyBlob
	BaseTypeBlob
	BaseTypeMediumBlob
	BaseTypeLongBlob
	BaseTypeEnum
	BaseTypeSet

	// JSON
	BaseTypeJSON

	// Spatial
	BaseTypeGeometry
	BaseTypePoint
	BaseTypeLineString
	BaseTypePolygon
	BaseTypeMultiPoint
	BaseTypeMultiLineString
	BaseTypeMultiPolygon
	BaseTypeGeometryCollection
)
