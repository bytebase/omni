package analysis

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/bigquery/ast"
	"github.com/bytebase/omni/bigquery/parser"
)

// querySpan captures the tables and columns a GoogleSQL statement references. It
// is the data structure Bytebase consumes for field-level lineage (masking) and
// for SQL-editor access tracking (read/write permission checks); it is the omni
// counterpart of the legacy plugin/parser/{bigquery,spanner} syntacticQuerySpan result
// (which the bytebase-switch node maps onto base.QuerySpan).
//
// The extraction is best-effort and parser-driven: it walks the fully-connected
// AST the bigquery/parser produces (subqueries are already parsed into real
// QueryStmt nodes by the parser, so the walk reaches them directly — no
// re-parsing of raw text). Known best-effort boundaries (each a deliberate scope
// decision matching the merged trino/doris/snowflake analysis peers — full
// catalog-aware resolution belongs to the bytebase-switch layer):
//   - `SELECT *` is not expanded against catalog metadata; a star item is
//     recorded by name only ("*", or "t.*" for a qualified star).
//   - A column reference is recorded by its written qualifier parts; it is not
//     resolved to which FROM relation actually owns it.
//   - Table-valued-function and UNNEST sources contribute their argument column
//     references (as predicates) but no resolved output columns.
type querySpan struct {
	// Type is the statement classification (Select / SelectInfoSchema / DML / DDL
	// / Explain / Unknown).
	Type analysis.QueryType

	// AccessTables is the set of base tables the statement reads from or writes
	// to: every physical table path in FROM clauses, JOINs, subqueries, and DML/
	// DDL targets. Entries are deduplicated on (catalog, schema, table, alias);
	// CTE references and derived-table aliases are excluded.
	AccessTables []tableAccess

	// Results is the list of output columns produced by the outermost query (for
	// a query statement). For a set operation the left arm wins, matching SQL's
	// "column names come from the first select" rule. Empty for non-query
	// statements.
	Results []columnInfo

	// PredicateColumns is the set of columns referenced in filter/join positions
	// (WHERE, JOIN ON / USING, HAVING, QUALIFY, GROUP BY). Deduplicated.
	PredicateColumns []columnRef

	// CTEs lists the names defined by WITH clauses at any scope, in declaration
	// order.
	CTEs []string

	// CTEReferences lists the FROM-position table references that resolved to an
	// in-scope CTE (e.g. `FROM c`), deduplicated on (catalog, schema, table, alias)
	// like AccessTables. These are kept SEPARATE from AccessTables — a CTE is not a
	// physical table, so it must not be column-expanded or counted in the user/
	// system mix — but the legacy bytebase access-table listener recorded every
	// FROM table path INCLUDING CTE references in its flat source-column set, so the
	// catalog-aware consumer unions CTEReferences into the span's table-level
	// SourceColumns to reproduce that (a CTE reference surfaces as a
	// {default-dataset, cteName} resource).
	CTEReferences []tableAccess

	// filterColumns is the lineage of the columns read by WHERE, JOIN ON and
	// USING, HAVING and QUALIFY conditions, the value of a subquery in one
	// included: analysis.ResolvedSpan.PredicateColumns before metadata matching.
	filterColumns refUnion
}

// tableAccess represents one physical table referenced in a statement. The
// qualifier fields are dialect-bucketed (contract.md §4): for BigQuery a
// 2-part name is dataset.table (Database.Table, no Schema) unless the qualifier
// is INFORMATION_SCHEMA; for Spanner a 2-part name is schema.table. The
// rightmost component is always the table.
type tableAccess struct {
	Catalog  string  // optional catalog/project qualifier (empty when none)
	Database string  // optional database/dataset qualifier (empty when none)
	Schema   string  // optional schema qualifier (empty when none)
	Table    string  // table (or view) name
	Alias    string  // alias at the reference site (empty when none)
	IsSystem bool    // true when the reference is to a system/information schema
	Loc      ast.Loc // source location of the table reference
}

// columnInfo represents one output column of a query result — or, when
// StarSegments is set, one `*`/`rel.*` star item that the catalog-aware consumer
// expands.
type columnInfo struct {
	// Name is the output column name: the explicit alias if present, otherwise a
	// best-effort rendering (the column name for a bare column reference, "*"/
	// "t.*" for a star item, or "" when none can be derived).
	Name string

	// SourceColumns is the best-effort list of column references that directly
	// feed this output column (the column refs in the select-item expression,
	// excluding those inside nested subqueries). For a column omni RESOLVED through
	// a CTE / derived relation, these carry the underlying BASE-table lineage (the
	// relation alias is resolved away); for a reference omni could not resolve to a
	// relation (a bare column over a base table whose columns omni cannot
	// enumerate), they carry the written qualifier parts for the consumer to match
	// against catalog metadata.
	SourceColumns []columnRef

	// IsPlain is true when this output column returns one column's values as
	// stored: a column reference, a star's column, or either passed through a
	// CTE or derived relation, and a set operation's column when every arm's
	// is.
	IsPlain bool

	// BaseFieldName marks Name as a base-table FIELD passthrough rather than a
	// written/derived select-item name (today: the JOIN ... USING coalesced key,
	// which the legacy resolver named after the left PhysicalTable's field). A
	// consumer reproducing legacy naming renders it in the field's metadata case
	// instead of the written or upper-cased form.
	BaseFieldName bool

	// StarSegments, when non-nil, marks this columnInfo as a `*` / `rel.*` star item
	// (a bare star, a qualified star, or a `SELECT *` over a CTE / derived relation)
	// that the catalog-aware consumer expands IN ORDER into one output column per
	// segment-column. A segment is either a base-table star (BaseTable set — expand
	// every column of that physical table via metadata) or an already-resolved
	// concrete projection column (a CTE/derived column with its base lineage). The
	// star's EXCEPT/REPLACE modifiers (StarExcept/StarReplace) apply across the
	// fully expanded column list. When StarSegments is set, Name/SourceColumns are
	// not consumed for output (they remain only for star-shape detection back-compat
	// — Name is "*" or "rel.*").
	StarSegments []starSegment

	// StarExcept holds the column names of a `SELECT * EXCEPT (a, b)` modifier on a
	// star item; nil for a non-star item or a star with no EXCEPT. The catalog-aware
	// consumer (the bytebase extractor) drops these names from the star's expanded
	// column set so an EXCEPT-ed column is not surfaced (and so over-masking does not
	// occur by leaving it in).
	StarExcept []string

	// StarReplace holds the `SELECT * REPLACE (expr AS name)` substitutions on a
	// star item; nil for a non-star item or a star with no REPLACE. The consumer
	// replaces the star-expanded output column named Name with one whose lineage is
	// the replacement expression's Sources.
	StarReplace []starReplaceItem

	// StarMerge, when non-nil, marks this output position as a set-operation merge
	// against a base-table-star arm whose arity only the metadata-aware consumer
	// knows: the consumer expands StarMerge.Table, takes its StarMerge.Index-th
	// column, unions that column into this position's SourceColumns, and (when
	// StarMerge.LeftStar) takes this position's output Name from that column. This
	// reproduces the legacy "expand the star arm against metadata, then position-
	// merge" behaviour for `concrete UNION ALL (SELECT * FROM base)`.
	StarMerge *starMergeInfo

	// SetOpMerge, when non-nil, marks this columnInfo as a WHOLE deferred set-
	// operation merge whose arms could not be position-merged inline because at
	// least one arm carries an un-enumerable star (a base-table star, an
	// EXCEPT/REPLACE star, or a nested merge). The metadata-aware consumer expands
	// each arm's projection fully (recursively, reusing this same per-column
	// expansion) and then position-merges the two expanded lists: output names from
	// the LEFT arm, SourceColumns unioned per position, plain when both arms
	// are. This reproduces the legacy "fully resolve each arm, then zip"
	// (extractTableSourceFromQuerySetOperation) for the star-involving arm
	// combinations a per-position StarMerge cannot express — a base-star UNION
	// base-star (one merged output column per expanded position, not two
	// concatenated stars) and an EXCEPT/REPLACE star arm in a set operation. When
	// set, Name is "*" and Star*/SourceColumns are not consumed for output.
	SetOpMerge *setOpMergeInfo
}

// setOpMergeInfo carries a deferred set-operation merge: the Left and Right arms'
// resolved projections, each a list of columnInfo the consumer expands fully (a
// base-table star against metadata, an EXCEPT/REPLACE star with its modifiers, a
// nested merge recursively) before merging them. See columnInfo.SetOpMerge.
//
// ByName marks a BY NAME / CORRESPONDING set operation (fix F3): after expanding
// both arms the consumer merges them by case-insensitive column NAME — output
// order is the left arm's columns (then any right-only names appended), each
// unioning both arms' same-named lineage — instead of by ordinal. MatchColumns,
// when non-empty, is the `ON (cols)` / `BY (cols)` restriction list: the output
// is exactly those columns, in list order. Both are zero for an ordinal merge.
type setOpMergeInfo struct {
	Left         []columnInfo
	Right        []columnInfo
	ByName       bool
	MatchColumns []string
}

// starMergeInfo carries a set-operation merge against a base-table-star arm: the
// base Table to expand, the output ordinal (Index) whose lineage gains that
// table's Index-th column, and LeftStar (the star arm was the LEFT one, so the
// output name is taken from the expanded base column rather than from a concrete
// arm). See columnInfo.StarMerge.
type starMergeInfo struct {
	Table    columnRef
	Index    int
	LeftStar bool
}

// starSegment is one element of a star item's resolved expansion (see
// columnInfo.StarSegments). Exactly one shape applies:
//   - BaseTable set: a base-table star — the consumer expands EVERY column of the
//     named physical table (via catalog metadata), emitting each with IsPlain
//     (Plain). This is the only piece omni leaves to the metadata-aware consumer,
//     because omni has no catalog to enumerate a physical table's columns.
//     ExceptColumns, when non-empty, lists column names the expansion must SKIP
//     (case-insensitively): a JOIN ... USING key is projected once as a coalesced
//     column, so each side's star excludes it (fix F1) — expanding it again would
//     shift every later position and misalign the positional masker.
//   - BaseTable nil: an already-resolved concrete projection column (a CTE /
//     derived / explicit column reached through a relation), with its base lineage
//     in Sources, output Name, and plainness Plain. The consumer emits it directly.
type starSegment struct {
	BaseTable     *columnRef  // base table to expand; nil for a concrete segment
	ExceptColumns []string    // base-table column names to skip when expanding
	Name          string      // concrete segment output column name
	Sources       []columnRef // concrete segment base lineage
	Plain         bool        // IsPlainField for this segment's column(s)
	BaseFieldName bool        // Name is a base-table field passthrough (see columnInfo.BaseFieldName)
}

// starReplaceItem is one `expr AS name` entry of a star REPLACE modifier: the
// output column Name whose value is overridden, and the source columns the
// replacement expression directly references (Sources).
type starReplaceItem struct {
	Name    string
	Sources []columnRef
}

// columnRef identifies a column by its optional qualifier parts and its name.
// The rightmost component is always the column.
type columnRef struct {
	Catalog  string
	Database string
	Schema   string
	Table    string
	Column   string
}

// syntacticQuerySpan analyzes a single GoogleSQL statement in the given dialect and
// returns its query span: the statement classification, the base tables it
// touches, the CTE names it defines, its output columns with their source
// columns, and the columns used in predicate positions.
//
// syntacticQuerySpan fails closed on parse errors. Masking and access checks consume
// the span, and a partial AST understates what the statement reads, so a
// statement (or any of its embedded subqueries, which the parser re-parses and
// reports through the same error list) that does not fully parse yields an
// error, never a silently smaller span. On empty input it returns a zero-valued
// span with Type=Unknown.
func syntacticQuerySpan(statement string) (*querySpan, error) {
	return getQuerySpan(statement, nil)
}

// getQuerySpan is syntacticQuerySpan with a metadata lookup of base-table columns,
// which a pipe operator that changes the projection needs (see
// spanWalker.columnsOf).
func getQuerySpan(statement string, columnsOf func(columnRef) ([]string, bool)) (*querySpan, error) {
	file, err := parseFile(statement)
	if err != nil {
		return nil, parser.FirstError(err)
	}
	span := &querySpan{Type: classifyFromFile(file)}
	if file == nil || len(file.Stmts) == 0 {
		return span, nil
	}

	w := newSpanWalker(span)
	w.columnsOf = columnsOf
	w.analyzeStmt(file.Stmts[0])
	// Fail closed (structural rule): a shape the walker accepted but could not
	// resolve to CORRECT lineage (NATURAL JOIN, a USING join over a deferred
	// set-op projection) surfaces as an error rather than silently misaligned /
	// empty lineage — the masking consumer must reject the statement, not return
	// a sensitive column unmasked.
	if w.failure != nil {
		return nil, w.failure
	}
	return span, nil
}

// ---------------------------------------------------------------------------
// CTE scope
// ---------------------------------------------------------------------------

// cteScope is a linked stack of CTE definitions. Resolving a bare table
// reference walks outwards; an inner CTE shadows an outer one of the same name.
// GoogleSQL unquoted identifiers are case-insensitive for resolution, so CTE
// names are compared case-folded (matching the legacy findTableSchema's EqualFold
// CTE lookup).
//
// Each in-scope CTE retains its RESOLVED output projection (the masking-grade
// upgrade): a `SELECT *` / `rel.*` / column reference over the CTE reproduces that
// projection with base-column lineage, rather than collapsing to a catalog-blind
// star (the legacy resolver stored each CTE as a base.PseudoTable with its
// resolved columns — recordCTE).
type cteScope struct {
	names   map[string]bool
	columns map[string][]projColumn // CTE name (lower-cased) → resolved projection
	parent  *cteScope
}

func (s *cteScope) isCTE(name string) bool {
	for cur := s; cur != nil; cur = cur.parent {
		if cur.names[strings.ToLower(name)] {
			return true
		}
	}
	return false
}

// cteColumns returns the resolved projection of the nearest in-scope CTE named
// `name`, or nil if no such CTE is in scope (or its projection was not retained,
// e.g. a recursive CTE still being defined).
func (s *cteScope) cteColumns(name string) ([]projColumn, bool) {
	lower := strings.ToLower(name)
	for cur := s; cur != nil; cur = cur.parent {
		if cur.names[lower] {
			cols, ok := cur.columns[lower]
			return cols, ok
		}
	}
	return nil, false
}

// ---------------------------------------------------------------------------
// Walker
// ---------------------------------------------------------------------------

// spanWalker walks the connected googlesql AST to populate a querySpan. It
// maintains a CTE scope stack (so bare references that name a CTE are filtered
// out of AccessTables), dedup maps for AccessTables and PredicateColumns, and
// the current SELECT block's FROM aliases (so a correlated array/field path off
// an earlier FROM source is not mistaken for a base table).
//
// Output columns (Results) are computed bottom-up: every query body — a SELECT,
// a set operation, or a parenthesized QueryStmt — RETURNS its output columnInfo
// list, and the outermost caller assigns it to span.Results. Returning (rather
// than appending the first SELECT's items as a side effect) is what lets a set
// operation MERGE both arms' per-position lineage (the masking-grade union
// semantics): an out-col[i]'s sources are left.results[i].sources ∪
// right.results[i].sources.
type spanWalker struct {
	span        *querySpan
	scope       *cteScope
	fromAliases map[string]bool // alias + bare table name of the current SELECT's FROM sources
	// leaves is the current SELECT's leaf FROM relations (base tables, CTE
	// references, derived subqueries) by reference name, used to resolve a column
	// reference (`rel.col`, a bare `col` over a CTE/derived, `rel.*`) to its
	// relation's projection. A join contributes its two sides as separate leaves
	// here (mirroring the legacy tableSourceFrom, which held each table AND the join
	// anchor), so `x.id` over `t x JOIN t y` resolves against leaf `x`. Saved and
	// restored around each SELECT so nested blocks do not leak relations.
	leaves *leafSet
	// fromUnresolved records whether any FROM operand in the current SELECT
	// resolved to no relation (such as a TVF or GRAPH_TABLE). Saved and restored
	// per SELECT so a FROM-first query with a mix of resolvable and unresolvable
	// operands fails closed instead of returning an incomplete projection.
	fromUnresolved bool
	accessed       map[tableKey]bool
	predSeen       map[columnRef]bool
	// failure, when set, marks the span as fail-closed: the walker met a shape it
	// parses but cannot resolve to correct lineage without catalog metadata
	// (NATURAL JOIN; JOIN USING over a deferred set-op projection). syntacticQuerySpan
	// returns it as an error so the masking consumer rejects the statement instead
	// of consuming silently wrong lineage. The first failure wins. Classification
	// paths (collectAccessTables) deliberately ignore it — classification is
	// best-effort and not masking-grade.
	failure error
	// tablesOnly marks the pass Classify runs (collectAccessTables), which reads
	// only AccessTables. It makes every walk of the full pass that can reach a
	// table, so it records the same tables, but resolves no column lineage and
	// builds no output or join projections: none of that records a table, and
	// for some shapes it is superlinear in the statement's size (a USING chain
	// whose keys change gives every star a growing except list).
	tablesOnly bool
	// columnsOf lists a base table's columns from metadata, so a pipe operator
	// that renames, drops or replaces a column can place it among the input's
	// columns. nil when the span is resolved without metadata; such a pipe
	// operator then fails closed.
	columnsOf func(columnRef) ([]string, bool)
	// outRanges is the range variables of the table the last query body
	// visited returns: a FROM-first query's FROM leaves, kept through a pipe
	// that keeps them and through parentheses. BigQuery lets the next pipe
	// operator, and the FROM clause an unaliased subquery of it sits in, read
	// them. A reader takes it right after visitBody.
	outRanges []*relation
	// pipeColumns holds, folded, the names of the columns a pipe operator's
	// expressions read (see requirePipeColumn); nil outside a pipe operator.
	pipeColumns map[string]bool
	// opaqueSubqueries counts the subqueries met in lineage expressions (a
	// select item, a REPLACE or pipe value) whose output gets no sources: an
	// EXISTS or graph subquery.
	opaqueSubqueries int
	// lineageSubqueries holds the scalar and ARRAY subquery bodies whose
	// output subquerySources resolved, so the table walk does not enter them
	// again (twice per nesting level would be exponential).
	lineageSubqueries map[ast.Node]bool
	// enclosing holds the FROM scopes of the queries a scalar or ARRAY
	// subquery being resolved sits in, innermost last.
	enclosing []*leafSet
	// fixpoints counts the recursive-CTE fixpoints started, so
	// recursiveFixpoint can tell whether a recursive arm holds another one.
	fixpoints int
	// recursiveWiths records, for each node scanned by holdsRecursiveWith,
	// whether its subtree holds a WITH RECURSIVE clause.
	recursiveWiths map[ast.Node]bool
}

// failClosed records a fail-closed condition (first one wins).
func (w *spanWalker) failClosed(err error) {
	if w.failure == nil {
		w.failure = err
	}
}

type tableKey struct {
	Catalog  string
	Database string
	Schema   string
	Table    string
	Alias    string
}

func newSpanWalker(span *querySpan) *spanWalker {
	return &spanWalker{
		span:     span,
		leaves:   &leafSet{},
		accessed: make(map[tableKey]bool),
		predSeen: make(map[columnRef]bool),
	}
}

// analyzeStmt dispatches on the top-level statement node. A query statement
// yields full query-span data (results + predicates + tables); DML/DDL
// statements have their bodies walked for the tables they touch (masking and
// access tracking care about INSERT/UPDATE/DELETE/CTAS targets and sources).
func (w *spanWalker) analyzeStmt(node ast.Node) {
	switch n := node.(type) {
	case *ast.QueryStmt:
		w.span.Results = projColumnsToColumnInfos(w.visitQueryStmt(n))
	case *ast.SelectStmt:
		w.span.Results = projColumnsToColumnInfos(w.visitSelect(n))
	case *ast.SetOperation:
		w.span.Results = projColumnsToColumnInfos(w.visitSetOp(n))
	case *ast.InsertStmt:
		w.visitInsert(n)
	case *ast.UpdateStmt:
		w.visitUpdate(n)
	case *ast.DeleteStmt:
		w.visitDelete(n)
	case *ast.MergeStmt:
		w.visitMerge(n)
	case *ast.TruncateStmt:
		w.recordTable(n.Target, "")
		w.walkPredicate(n.Where)
	case *ast.ExplainStmt:
		// EXPLAIN inspects its inner statement's tables while returning plan
		// text rather than the inner query's rows. Walk the inner statement in
		// tablesOnly mode so AccessTables, CTEReferences, CTEs, and
		// PredicateColumns are recorded while span.Results remains empty.
		prevTablesOnly := w.tablesOnly
		w.tablesOnly = true
		w.analyzeStmt(n.Stmt)
		w.tablesOnly = prevTablesOnly
	case *ast.SubpipelineStmt:
		// A statement that is only a pipe suffix runs against an input table it
		// never names, so its output columns cannot be resolved. The tables its
		// operators do name (a pipe JOIN, a CALL, a set operation's TABLE
		// operand) are still recorded, and the span fails closed.
		w.visitPipe(n.Pipeline)
		w.failClosed(fmt.Errorf("a pipe statement's input table is not named, so its output columns cannot be resolved (fail closed)"))
	case *ast.PipeStatement:
		// Same for a table-returning statement followed by a pipe suffix.
		w.visitPipe(n.Pipeline)
		w.failClosed(fmt.Errorf("a statement followed by a pipe suffix does not expose resolved output columns (fail closed)"))
	case *ast.GQLStmt:
		// A graph query reads the tables behind the graph, which only the
		// graph's definition names. Record what its embedded SQL subqueries
		// read, and fail closed like a GRAPH_TABLE source.
		ew := &exprWalk{w: w, followSub: true}
		ew.walkGraphNodes(n.Blocks)
		w.failClosed(fmt.Errorf("a graph query cannot be resolved to table/column lineage without graph catalog metadata (fail closed)"))
	case *ast.SetStmt:
		for _, target := range n.Targets {
			w.walkSubqueriesOnly(target)
		}
		w.walkSubqueriesOnly(n.Value)
	case *ast.DeclareStmt:
		w.walkSubqueriesOnly(n.Default)
	case *ast.AssertStmt:
		w.walkSubqueriesOnly(n.Expr)
		w.walkSubqueriesOnly(n.Description)
	default:
		// DDL and everything else: walk for table references generically. The
		// generic table-discovery pass records every PathExpr that sits in a
		// table position (CTAS source, VIEW body, the target name).
		w.discoverTables(node)
	}
}

// visitPipe records the tables a pipe suffix names and recurses into the
// operators that hold another subpipeline. A pipe operator's input is the
// pipeline itself, so most operators name no table; the ones that do are a
// JOIN, a CALL, a set operation's query/TABLE operand, a recursive union's
// operand, a CTE list, and the statements a pipe operator can carry (INSERT,
// CREATE TABLE). A pipe operator's expressions (WHERE, EXTEND, AGGREGATE, SET,
// ASSERT, IF conditions, MATCH_RECOGNIZE …) are walked for predicate-column
// references and embedded subqueries.
func (w *spanWalker) visitPipe(p *ast.Subpipeline) {
	w.walkPipeline(p, nil)
}

// walkPipeline walks a pipe suffix's operators in order. With a nil input it
// only records what each operator names (visitPipeOp). With the pipe's input
// table it also resolves each operator's output (pipeOperator) and returns the
// last operator's table, or nil once an operator fails closed.
func (w *spanWalker) walkPipeline(p *ast.Subpipeline, in *pipeTable) *pipeTable {
	if p == nil {
		return in
	}
	// A pipe WITH makes its CTEs visible to the operators after it, so they
	// enter scope progressively as the pipeline is walked.
	var scope *cteScope
	cur := in
	for _, op := range p.Ops {
		if n, ok := op.(*ast.PipeWith); ok {
			if n.With == nil {
				continue
			}
			if scope == nil {
				scope = &cteScope{names: make(map[string]bool), columns: make(map[string][]projColumn), parent: w.scope}
				w.scope = scope
			}
			w.enterPipeWith(scope, n.With)
			continue
		}
		if cur != nil {
			cur = w.pipeOperator(op, cur)
			continue
		}
		w.visitPipeOp(op)
	}
	if scope != nil {
		w.scope = scope.parent
	}
	return cur
}

// enterPipeWith resolves a pipe WITH's CTEs into scope, in declaration order.
func (w *spanWalker) enterPipeWith(scope *cteScope, with *ast.WithClause) {
	recursive := with.Recursive
	for _, cte := range with.CTEs {
		if cte == nil || cte.Name == "" {
			continue
		}
		w.span.CTEs = append(w.span.CTEs, cte.Name)
		lower := strings.ToLower(cte.Name)
		if recursive {
			scope.names[lower] = true
		}
		var cols []projColumn
		if cte.Query != nil {
			cols = w.resolveCTEColumns(cte, recursive, scope, lower)
		}
		cols = applyCTEColumnAliases(cols, cte.Columns)
		scope.names[lower] = true
		scope.columns[lower] = cols
	}
}

// visitPipeOp records the tables one pipe operator names and walks its
// expressions (see visitPipe). It resolves no output columns.
func (w *spanWalker) visitPipeOp(op ast.Node) {
	switch n := op.(type) {
	case *ast.PipeWhere:
		w.walkFilter(n.Expr, nil)
	case *ast.PipeSelect:
		w.walkPipeSelect(n.Select)
	case *ast.PipeExtend:
		w.walkPipeSelect(n.Select)
	case *ast.PipeAggregate:
		w.walkPipeSelect(n.Select)
	case *ast.PipeWindow:
		w.walkPipeItems(n.Items)
	case *ast.PipeOrderBy:
		for _, item := range n.Items {
			if item != nil {
				w.walkPredicate(item.Expr)
			}
		}
	case *ast.PipeLimitOffset:
		w.walkPredicate(n.Limit)
		w.walkPredicate(n.Offset)
	case *ast.PipeAssert:
		for _, cond := range n.Conditions {
			w.walkPredicate(cond)
		}
	case *ast.PipeSet:
		for _, item := range n.Items {
			if item != nil {
				w.walkSubqueriesOnly(item.Value)
			}
		}
	case *ast.PipeTablesample:
		w.walkSampleExpressions(n.Sample)
	case *ast.PipePivot:
		w.walkPivotExpressions(n.Pivot)
	case *ast.PipeUnpivot:
		w.walkUnpivotExpressions(n.Unpivot)
	case *ast.PipeJoin:
		if n.Join != nil {
			w.buildFromItem(n.Join.Right)
			w.recordSourceTVFArgs(n.Join.Right)
			w.walkPredicate(n.Join.On)
		}
	case *ast.PipeCall:
		w.visitPipeCall(n.Call)
	case *ast.PipeSetOperation:
		for _, rhs := range n.Right {
			w.visitPipeOperand(rhs)
		}
	case *ast.PipeRecursiveUnion:
		w.visitPipeOperand(n.RHS)
	case *ast.PipeInsert:
		w.discoverTables(n.Insert)
	case *ast.PipeCreateTable:
		w.discoverTables(n.Create)
	case *ast.PipeLog:
		w.visitPipe(n.Pipeline)
	case *ast.PipeIf:
		for _, c := range n.Cases {
			w.walkPredicate(c.Condition)
			w.visitPipe(c.Then)
		}
		w.visitPipe(n.Else)
	case *ast.PipeFork:
		for _, branch := range n.Pipelines {
			w.visitPipe(branch)
		}
	case *ast.PipeTee:
		for _, branch := range n.Pipelines {
			w.visitPipe(branch)
		}
	case *ast.PipeMatchRecognize:
		w.walkMatchRecognize(n.Clause)
	}
}

// walkPivotExpressions walks a PIVOT clause's expressions for embedded
// subqueries. They are output expressions, so they are not predicate columns.
func (w *spanWalker) walkPivotExpressions(pv *ast.PivotClause) {
	if pv == nil {
		return
	}
	for _, agg := range pv.Aggregates {
		if agg != nil {
			w.walkSubqueriesOnly(agg.Expr)
		}
	}
	w.walkSubqueriesOnly(pv.For)
	for _, v := range pv.Values {
		if v != nil {
			w.walkSubqueriesOnly(v.Expr)
		}
	}
}

// walkUnpivotExpressions walks an UNPIVOT clause's expressions for embedded
// subqueries.
func (w *spanWalker) walkUnpivotExpressions(up *ast.UnpivotClause) {
	if up == nil {
		return
	}
	w.walkSubqueriesOnly(up.NameColumn)
	for _, item := range up.Items {
		if item == nil {
			continue
		}
		for _, col := range item.Columns {
			w.walkSubqueriesOnly(col)
		}
	}
}

// walkSampleExpressions walks a TABLESAMPLE clause's size, PARTITION BY and
// seed expressions for embedded subqueries.
func (w *spanWalker) walkSampleExpressions(sc *ast.SampleClause) {
	if sc == nil {
		return
	}
	w.walkPredicate(sc.Size)
	for _, expr := range sc.PartitionBy {
		w.walkPredicate(expr)
	}
	w.walkPredicate(sc.Repeatable)
}

// walkMatchRecognize walks a MATCH_RECOGNIZE clause's expressions for
// predicate columns and embedded subqueries.
func (w *spanWalker) walkMatchRecognize(mr *ast.MatchRecognizeClause) {
	if mr == nil {
		return
	}
	for _, expr := range mr.PartitionBy {
		w.walkPredicate(expr)
	}
	for _, item := range mr.OrderBy {
		if item != nil {
			w.walkPredicate(item.Expr)
		}
	}
	for _, item := range mr.Measures {
		if item != nil {
			w.walkPredicate(item.Expr)
		}
	}
	for _, def := range mr.Definitions {
		if def != nil {
			w.walkPredicate(def.Expr)
		}
	}
	for _, opt := range mr.Options {
		if opt != nil {
			w.walkSubqueriesOnly(opt.Value)
		}
	}
}

// walkPipeItems walks a pipe selection item list for embedded subqueries: each
// item's expression and its star REPLACE values. The items are output
// expressions, so they are not predicate columns.
func (w *spanWalker) walkPipeItems(items []*ast.SelectItem) {
	for _, item := range items {
		if item == nil {
			continue
		}
		w.walkSubqueriesOnly(item.Expr)
		if item.Modifiers != nil {
			for _, r := range item.Modifiers.Replace {
				if r != nil {
					w.walkSubqueriesOnly(r.Value)
				}
			}
		}
	}
}

// walkPipeSelect walks the item list and GROUP BY of a pipe operator that holds
// a *SelectStmt (SELECT / EXTEND / AGGREGATE).
func (w *spanWalker) walkPipeSelect(sel *ast.SelectStmt) {
	if sel == nil {
		return
	}
	// The items are output expressions, not predicate positions: walk only the
	// subqueries they embed. GROUP BY items are predicate positions.
	w.walkPipeItems(sel.Items)
	if sel.GroupBy != nil {
		for _, gi := range sel.GroupBy.Items {
			if gi == nil {
				continue
			}
			w.walkPredicate(gi.Expr)
			for _, e := range gi.Items {
				w.walkPredicate(e)
			}
		}
	}
	for _, win := range sel.Window {
		if win != nil {
			w.walkWindowSpec(win.Spec)
		}
	}
}

// pipeKeepsProjection reports whether every operator in a pipe suffix leaves
// the input's output columns alone. Filtering and ordering change rows, not
// columns; SELECT, EXTEND, AGGREGATE, RENAME, DROP, SET, JOIN, CALL, PIVOT,
// UNPIVOT and the set operations change them, and a suffix holding one is
// resolved operator by operator (walkPipeline).
func pipeKeepsProjection(p *ast.Subpipeline) bool {
	if p == nil {
		return true
	}
	for _, op := range p.Ops {
		switch n := op.(type) {
		case *ast.PipeWhere, *ast.PipeOrderBy, *ast.PipeLimitOffset, *ast.PipeDistinct,
			*ast.PipeTablesample, *ast.PipeAssert, *ast.PipeWith:
		case *ast.PipeLog:
			if !pipeKeepsProjection(n.Pipeline) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// visitPipeCall walks a pipe CALL's table-valued function. A TABLE argument
// (`CALL f(TABLE t)`) names a table the call reads, so it is recorded as an
// access; the remaining arguments are walked for column references and
// subqueries. A model or connection argument is not a table.
func (w *spanWalker) visitPipeCall(te *ast.TableExpr) {
	if te == nil {
		return
	}
	if te.Func != nil {
		w.recordCallTableArgs(te.Func)
		w.walkPredicate(te.Func)
	}
	w.registerFromAlias(te.Alias)
}

// recordSourceTVFArgs records the table arguments of the TVFs in a joined FROM
// source (a TableExpr, an UNNEST, or a join tree of them), which buildFromItem
// walks for their ordinary expressions only.
func (w *spanWalker) recordSourceTVFArgs(node ast.Node) {
	switch n := node.(type) {
	case *ast.TableExpr:
		if n.Func != nil {
			w.recordCallTableArgs(n.Func)
		}
	case *ast.JoinExpr:
		w.recordSourceTVFArgs(n.Left)
		w.recordSourceTVFArgs(n.Right)
	}
}

// recordCallTableArgs records the table a CALL/TVF argument names
// (`f(TABLE t)`). A model or connection argument is not a table.
func (w *spanWalker) recordCallTableArgs(fc *ast.FuncCall) {
	if fc == nil {
		return
	}
	for _, arg := range fc.Args {
		w.recordTVFArgument(arg)
	}
}

// recordTVFArgument records the table a TVF argument names, in each shape the
// grammar gives it: `TABLE t` as a CallArg, the table_clause form as a
// TableClause, and a named argument whose value is one (`arg => TABLE t`).
func (w *spanWalker) recordTVFArgument(arg ast.Node) {
	switch a := arg.(type) {
	case *ast.CallArg:
		if a.Kind == ast.CallArgTable {
			w.recordTable(a.Path, "")
		}
	case *ast.TableClause:
		w.recordTableClauseTables(a)
	case *ast.NamedArg:
		if tc, ok := a.Value.(*ast.TableClause); ok {
			w.recordTableClauseTables(tc)
		}
	}
}

// recordTableClauseTables records a table_clause's table (or its TVF arguments)
// and its optional WHERE filter.
func (w *spanWalker) recordTableClauseTables(tc *ast.TableClause) {
	if tc == nil {
		return
	}
	if tc.Table != nil {
		if tc.Table.Func != nil {
			w.recordCallTableArgs(tc.Table.Func)
			w.walkPredicate(tc.Table.Func)
		} else {
			w.recordTable(tc.Table.Path, "")
		}
		w.walkPivotExpressions(tc.Table.Pivot)
		w.walkUnpivotExpressions(tc.Table.Unpivot)
		w.walkSampleExpressions(tc.Table.Sample)
	}
	w.walkPredicate(tc.Where)
}

// visitPipeOperand walks one operand of a pipe set operation or recursive
// union: a parenthesized query body, a TABLE clause, or a nested subpipeline.
func (w *spanWalker) visitPipeOperand(node ast.Node) {
	switch n := node.(type) {
	case *ast.QueryStmt:
		w.visitBody(n)
	case *ast.TableClause:
		if n != nil {
			w.recordTableClauseTables(n)
			w.buildTableExpr(n.Table)
		}
	case *ast.Subpipeline:
		w.visitPipe(n)
	}
}

// ---------------------------------------------------------------------------
// Query / SELECT / set-op
// ---------------------------------------------------------------------------

// visitQueryStmt walks a QueryStmt (optional WITH + body + trailing ORDER BY/
// LIMIT/OFFSET). CTE names enter scope PROGRESSIVELY: a non-recursive CTE body
// sees only the siblings declared BEFORE it (GoogleSQL non-recursive WITH
// visibility, matching the legacy extractor's sequential recordCTE — a forward
// reference to a later sibling resolves to a base table, not the CTE). A
// RECURSIVE WITH additionally makes a CTE's OWN name visible inside its body (so
// the recursive self-reference is filtered out, not recorded as a base table).
func (w *spanWalker) visitQueryStmt(q *ast.QueryStmt) []projColumn {
	if q == nil {
		return nil
	}

	scope := &cteScope{names: make(map[string]bool), columns: make(map[string][]projColumn), parent: w.scope}
	w.scope = scope

	if q.With != nil {
		recursive := q.With.Recursive
		// Walk CTE bodies in declaration order, adding each name to scope at the
		// right moment so earlier-sibling (and, when RECURSIVE, self) references are
		// filtered while later-sibling names still resolve to base tables. Each
		// CTE's RESOLVED projection is retained in the scope so a `SELECT *` / column
		// reference over the CTE reproduces it (legacy recordCTE → PseudoTable).
		for _, cte := range q.With.CTEs {
			if cte == nil || cte.Name == "" {
				continue
			}
			w.span.CTEs = append(w.span.CTEs, cte.Name)
			lower := strings.ToLower(cte.Name)
			// RECURSIVE: the name is visible inside its own body.
			if recursive {
				scope.names[lower] = true
			}
			var cols []projColumn
			if cte.Query != nil {
				cols = w.resolveCTEColumns(cte, recursive, scope, lower)
			}
			cols = applyCTEColumnAliases(cols, cte.Columns)
			// Non-recursive: the name becomes visible only AFTER its body (to the
			// following siblings and the main body).
			scope.names[lower] = true
			scope.columns[lower] = cols
		}
	}

	// A pipe suffix that changes the projection reads the head query's output
	// table. After a FROM-first head (`FROM t AS x |> ...`) the FROM's range
	// variables stay visible to the operators; after any other head they do
	// not, as in BigQuery.
	resolvePipe := q.Pipe != nil && !w.tablesOnly && !pipeKeepsProjection(q.Pipe)
	results := w.visitBody(q.Body)
	ranges := w.outRanges
	if resolvePipe && isValueTableQuery(q.Body) {
		w.failClosed(fmt.Errorf("a pipe operator over a SELECT AS STRUCT or AS VALUE query, whose single value column this walker does not represent (fail closed)"))
	}
	if sel, ok := q.Body.(*ast.SelectStmt); ok && resolvePipe {
		for _, src := range sel.From {
			if sourceReshapes(src) {
				w.failClosed(fmt.Errorf("a pipe operator over a PIVOT or UNPIVOT of an UNNEST, whose output columns this walker does not derive (fail closed)"))
			}
		}
	}

	// A pipe suffix transforms the query's output. One that keeps the
	// projection (WHERE, ORDER BY, LIMIT ...) leaves the head's results; one
	// that changes it is resolved operator by operator (see pipeOperator).
	if q.Pipe != nil {
		if resolvePipe {
			var out *pipeTable
			if w.failure == nil {
				out = w.walkPipeline(q.Pipe, &pipeTable{cols: results, ranges: ranges})
			} else {
				w.visitPipe(q.Pipe)
			}
			results, ranges = nil, nil
			if out != nil {
				results, ranges = out.cols, out.ranges
			}
		} else {
			w.visitPipe(q.Pipe)
		}
	}

	// Query-level ORDER BY / LIMIT / OFFSET keys may reference columns.
	for _, item := range q.OrderBy {
		if item != nil {
			w.walkPredicate(item.Expr)
		}
	}
	w.walkPredicate(q.Limit)
	w.walkPredicate(q.Offset)

	w.scope = scope.parent
	w.outRanges = ranges
	return results
}

// resolveCTEColumns resolves a CTE body to its projection. For a non-recursive
// CTE (or a recursive one whose body is not an anchor/recursive set operation) it
// is a plain body resolution. For a recursive CTE shaped `(anchor) UNION [ALL]
// recursive`, it mirrors the legacy recordRecursiveCTE: resolve the anchor arm,
// publish it as the CTE's projection so the recursive arm's self-references
// resolve to the anchor's columns (and thus to the base lineage), then resolve
// the recursive arm and position-merge it into the anchor (the union of both
// arms' per-position lineage). One pass suffices — lineage is monotone, so the
// fixpoint the legacy loop computes is reached after a single recursive-arm merge.
func (w *spanWalker) resolveCTEColumns(cte *ast.CTE, recursive bool, scope *cteScope, lower string) []projColumn {
	setOp := recursiveSetOp(recursive, cte.Query)
	if setOp == nil {
		return w.visitBody(cte.Query)
	}
	// Resolve the anchor arm and publish it so the recursive arm's self-references
	// resolve against it. Then iterate the recursive arm to a fixpoint (lineage is
	// monotone, so it converges): each pass re-resolves the recursive arm against
	// the current projection and position-merges it, until no source set grows. A
	// fixpoint is needed because a self-reference to column j may pull in column k's
	// lineage, which a later column's expression then reads — the legacy
	// recordRecursiveCTE loops for the same reason. The pass count is bounded by the
	// column count (each pass can only add sources; bounded extra guard prevents a
	// pathological loop). When the anchor and the arm are concrete,
	// recursiveFixpoint gives the loop's result and side effects without
	// resolving the arm once per pass; the loop handles every other shape.
	anchor := w.visitBody(setOp.Left)
	scope.columns[lower] = anchor
	w.fixpoints++
	if cols, ok := w.recursiveFixpoint(setOp.Right, anchor, scope, lower); ok {
		return cols
	}
	current := anchor
	for iter := 0; iter <= len(anchor)+1; iter++ {
		recursivePart := w.visitBody(setOp.Right)
		merged := mergeProjections(current, recursivePart)
		if projectionsEqual(current, merged) {
			break
		}
		current = merged
		scope.columns[lower] = current
	}
	return current
}

// projectionsEqual reports whether two projections have identical per-position
// output names, source-column sets (order-insensitive on the sources), AND star
// markers. Used to detect the recursive-CTE lineage fixpoint. The star-marker
// comparison matters: a base-star / starMerge / setOpMerge arm carries no concrete
// sources, so comparing only name+sources would declare a still-changing
// star-shaped projection "equal" and stop the fixpoint before the recursive arm's
// star lineage was published (the masking under-attribution this guards). Equality
// therefore also requires the per-position star shape to match.
func projectionsEqual(a, b []projColumn) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].name != b[i].name || a[i].plain != b[i].plain || len(a[i].sources) != len(b[i].sources) {
			return false
		}
		if !starShapeEqual(a[i], b[i]) {
			return false
		}
		seen := make(map[columnRef]bool, len(a[i].sources))
		for _, r := range a[i].sources {
			seen[r] = true
		}
		for _, r := range b[i].sources {
			if !seen[r] {
				return false
			}
		}
	}
	return true
}

// starShapeEqual reports whether two projection columns carry the same star
// marker shape: both concrete, both a base-table star over the same table, or
// both a starMerge over the same table/index. A starGroup or setOpMerge marker is
// treated as never-equal (its expansion is metadata-dependent and not compared
// here) so the recursive fixpoint keeps iterating until the projection stops
// changing shape. This is only used by the recursive-CTE fixpoint, whose
// iteration count is bounded, so a conservative "not equal" merely costs an extra
// bounded pass rather than risking early termination with unpublished lineage.
func starShapeEqual(a, b projColumn) bool {
	if (a.baseStar == nil) != (b.baseStar == nil) {
		return false
	}
	if a.baseStar != nil && !sameBaseTable(*a.baseStar, *b.baseStar) {
		return false
	}
	if (a.starMerge == nil) != (b.starMerge == nil) {
		return false
	}
	if a.starMerge != nil &&
		(!sameBaseTable(a.starMerge.table, b.starMerge.table) ||
			a.starMerge.index != b.starMerge.index ||
			a.starMerge.leftStar != b.starMerge.leftStar) {
		return false
	}
	if a.starGroup != nil || b.starGroup != nil {
		return false
	}
	if a.setOpMerge != nil || b.setOpMerge != nil {
		return false
	}
	return true
}

// recursiveSetOp returns the CTE body's top-level set operation when the CTE is
// recursive and its body is `(anchor) UNION/INTERSECT/EXCEPT recursive` (directly,
// or wrapped in a QueryStmt with no further WITH), else nil. A recursive CTE
// without a set-operation body has no separate anchor/recursive arms (it then
// resolves like a normal body).
func recursiveSetOp(recursive bool, body ast.Node) *ast.SetOperation {
	if !recursive || body == nil {
		return nil
	}
	switch n := body.(type) {
	case *ast.SetOperation:
		return n
	case *ast.QueryStmt:
		if n.With == nil {
			if so, ok := n.Body.(*ast.SetOperation); ok {
				return so
			}
		}
	}
	return nil
}

// applyCTEColumnAliases renames a CTE body's resolved projection columns to the
// CTE's explicit column-name list (`cte_name (a, b, …) AS (…)`, the Spanner form)
// when one is present, mirroring the legacy behaviour of projecting under the
// declared names. Lineage and plainness are preserved; only the output names
// change. A mismatch in arity (or an un-enumerable base-star body) leaves the
// projection unchanged (best-effort).
func applyCTEColumnAliases(cols []projColumn, names []string) []projColumn {
	if len(names) == 0 || len(names) != len(cols) {
		return cols
	}
	out := make([]projColumn, len(cols))
	for i, c := range cols {
		c.name = names[i]
		out[i] = c
	}
	return out
}

// visitBody dispatches a query body / set-op operand / query primary, returning
// the resolved output projection it produces.
func (w *spanWalker) visitBody(node ast.Node) []projColumn {
	switch n := node.(type) {
	case *ast.QueryStmt:
		// A parenthesized ( query ) query_primary.
		return w.visitQueryStmt(n)
	case *ast.SelectStmt:
		return w.visitSelect(n)
	case *ast.SetOperation:
		cols := w.visitSetOp(n)
		w.outRanges = nil
		return cols
	case *ast.TableClause:
		defer func() { w.outRanges = nil }()
		// The `TABLE t` query primary (table_clause_reserved) is `SELECT * FROM t`:
		// build the clause's source relation (which records the table / TVF
		// arguments and walks pivot/sample expressions) and project it as a bare
		// star, so the clause's output carries the same lineage as the explicit
		// SELECT * would — including a CTE's resolved columns.
		prevFrom, prevLeaves := w.fromAliases, w.leaves
		w.fromAliases = map[string]bool{}
		w.leaves = &leafSet{}
		fromRels := w.buildFromRelations([]ast.Node{n.Table})
		// A TVF's `TABLE u` argument names a table the call reads; buildFromItem
		// walks a TVF's ordinary expressions only.
		w.recordSourceTVFArgs(n.Table)
		w.walkFilter(n.Where, nil)
		w.fromAliases, w.leaves = prevFrom, prevLeaves
		if w.tablesOnly {
			return nil
		}
		if len(fromRels) == 0 {
			// A TVF source's output columns are unknowable (buildTableExpr returns no
			// relation for a function call), so the clause's projection cannot be
			// resolved: fail closed rather than report an empty column list, which a
			// masking consumer would read as "nothing to mask".
			w.failClosed(fmt.Errorf("a TABLE clause over a table-valued function has no resolvable output columns (fail closed)"))
			return nil
		}
		return w.starProjColumns(allColumns(fromRels), nil)
	}
	return nil
}

// visitSetOp walks a UNION/INTERSECT/EXCEPT tree and merges the two arms'
// per-position output projection. For masking the union must be conservative:
// out-col[i]'s sources are the UNION of left[i] AND right[i] (an output column of
// a set operation reads from BOTH arms at that position). The output column NAME
// comes from the LEFT arm (SQL's "column names come from the first SELECT"), so a
// three-arm left-associative tree keeps the leftmost names while accumulating
// every arm's sources. See mergeProjections for the base-table-star arm handling.
//
// A BY NAME / CORRESPONDING operation (fix F3) merges by column NAME instead:
// merging those by ordinal attributed each output to the OTHER arm's
// same-position column (verified mis-attribution — `id` carried a secret's
// policy). See mergeProjectionsByName.
//
// The parser folds `a UNION ALL b UNION ALL c ...` into a left-deep tree, so
// the left spine is unwound iteratively and every arm is merged, in order,
// into one accumulated projection (see setOpMerger).
func (w *spanWalker) visitSetOp(n *ast.SetOperation) []projColumn {
	if n == nil {
		return nil
	}
	var spine []*ast.SetOperation // outermost first
	var leftmost ast.Node = n
	for {
		so, ok := leftmost.(*ast.SetOperation)
		if !ok || so == nil {
			break
		}
		spine = append(spine, so)
		leftmost = so.Left
	}
	m := setOpMerger{cols: w.visitBody(leftmost)}
	for i := len(spine) - 1; i >= 0; i-- {
		so := spine[i]
		right := w.visitBody(so.Right)
		if so.ByName || so.Corresponding {
			m.mergeByName(right, so.MatchColumns)
		} else {
			m.merge(right)
		}
	}
	return m.result()
}

// unionColumnRefs returns the order-preserving, deduplicated union of two
// columnRef slices (left first, then any right ref not already present).
func unionColumnRefs(left, right []columnRef) []columnRef {
	if len(right) == 0 {
		return left
	}
	seen := make(map[columnRef]bool, len(left)+len(right))
	out := make([]columnRef, 0, len(left)+len(right))
	for _, r := range left {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	for _, r := range right {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	return out
}

// refUnion builds the same slice as folding unionColumnRefs over a sequence of
// additions, refs = unionColumnRefs(refs, more), without copying the refs
// gathered so far at every addition. Until the first non-empty addition refs
// is the initial slice, unchanged and unaliased by any write.
type refUnion struct {
	refs []columnRef
	seen map[columnRef]bool // nil until the first non-empty addition
}

// truncate drops the refs after the first n and returns them.
func (u *refUnion) truncate(n int) []columnRef {
	dropped := append([]columnRef(nil), u.refs[n:]...)
	for _, r := range dropped {
		delete(u.seen, r)
	}
	u.refs = u.refs[:n]
	return dropped
}

func (u *refUnion) add(more []columnRef) {
	if len(more) == 0 {
		return
	}
	if u.seen == nil {
		initial := u.refs
		u.refs = make([]columnRef, 0, len(initial)+len(more))
		u.seen = make(map[columnRef]bool, len(initial)+len(more))
		for _, r := range initial {
			if !u.seen[r] {
				u.seen[r] = true
				u.refs = append(u.refs, r)
			}
		}
	}
	for _, r := range more {
		if !u.seen[r] {
			u.seen[r] = true
			u.refs = append(u.refs, r)
		}
	}
}

// visitSelect processes one SelectStmt: its FROM relations, predicate clauses,
// and select list. It returns the resolved output projection (one position per
// select-list output column, with base-column lineage) so a parent set operation
// can merge per-position lineage; the outermost dispatch surfaces it as
// span.Results.
func (w *spanWalker) visitSelect(stmt *ast.SelectStmt) []projColumn {
	if stmt == nil {
		return nil
	}

	// A new FROM-alias scope for this SELECT block. Populated as FROM sources are
	// visited so a later comma-source that is a correlated array/field path off an
	// earlier alias (e.g. `FROM T t, t.arr`) is recognized as a field path, not a
	// base table. Saved/restored so nested SELECTs do not leak aliases.
	prevFrom := w.fromAliases
	w.fromAliases = map[string]bool{}
	prevLeaves := w.leaves
	w.leaves = &leafSet{}
	prevUnresolved := w.fromUnresolved
	w.fromUnresolved = false
	prevCols := w.pipeColumns
	w.pipeColumns = nil
	defer func() {
		w.fromAliases = prevFrom
		w.leaves = prevLeaves
		w.fromUnresolved = prevUnresolved
		w.pipeColumns = prevCols
	}()

	// Resolve the FROM clause into the comma-item relations (a join collapses into
	// one combined relation, used for a bare `*`); building them also populates
	// w.leaves (each base table / CTE / derived leaf, used for `rel.*` and column
	// resolution) and performs the AccessTable / predicate side-effects (a base path
	// is recorded, a subquery body walked, ON/USING predicates collected).
	fromRels := w.buildFromRelations(stmt.From)

	w.walkFilter(stmt.Where, nil)
	if stmt.GroupBy != nil {
		for _, item := range stmt.GroupBy.Items {
			if item == nil {
				continue
			}
			w.walkPredicate(item.Expr)
			for _, e := range item.Items {
				w.walkPredicate(e)
			}
		}
	}
	for _, win := range stmt.Window {
		if win != nil {
			w.walkWindowSpec(win.Spec)
		}
	}

	// Resolve the select list against the FROM relations (relation-aware lineage),
	// then walk each item for nested-subquery tables (the direct refs are resolved
	// by the projection resolver; the subquery walk only discovers tables).
	var results []projColumn
	if !w.tablesOnly {
		results = w.resolveSelectProjection(stmt, fromRels)
	}
	for _, item := range stmt.Items {
		if item == nil {
			continue
		}
		w.walkSubqueriesOnly(item.Expr)
		if item.Modifiers != nil {
			for _, r := range item.Modifiers.Replace {
				if r != nil {
					w.walkSubqueriesOnly(r.Value)
				}
			}
		}
	}
	// HAVING and QUALIFY read a select-list alias, so they follow the select
	// list.
	w.walkFilter(stmt.Having, results)
	w.walkFilter(stmt.Qualify, results)
	var ranges []*relation
	if len(stmt.Items) == 0 && len(stmt.From) > 0 {
		for _, rel := range w.leaves.rels {
			if rel.name != "" {
				ranges = append(ranges, rel)
			}
		}
	}
	w.outRanges = ranges
	return results
}

// ---------------------------------------------------------------------------
// FROM relations
// ---------------------------------------------------------------------------

// buildFromRelations resolves a SELECT's FROM list into the ordered leaf
// relations used for `rel.*` and column resolution. Each comma-separated FROM
// item contributes one relation (a join collapses into one combined relation —
// see buildFromItem), and a bare `*` over the SELECT reproduces the in-order
// concatenation of these relations' projections (allColumns). Building a relation
// performs the same AccessTable / predicate side-effects the prior walk did.
func (w *spanWalker) buildFromRelations(from []ast.Node) []*relation {
	var rels []*relation
	for _, src := range from {
		if rel := w.buildFromItem(src); rel != nil {
			rels = append(rels, rel)
		}
	}
	return rels
}

// buildFromItem resolves one FROM source (TableExpr / JoinExpr / UnnestExpr) into
// a relation with its resolved projection, while performing the AccessTable /
// predicate side-effects. A JoinExpr collapses its two sides into one combined
// relation (the legacy joinTable): both sides' columns keep their plainness,
// and a USING join coalesces the key columns (fix F1 — see joinParts). An
// UNNEST source builds a one-column value relation whose element carries the
// array argument's resolved lineage (fix F2 — the legacy extractor errored on
// array sources; dropping the relation here would shift `SELECT *` positions
// and resolve the element alias to nothing, both fail-open); its argument
// columns remain predicate references too.
func (w *spanWalker) buildFromItem(node ast.Node) *relation {
	switch n := node.(type) {
	case *ast.TableExpr:
		return w.buildTableExpr(n)
	case *ast.JoinExpr:
		if n == nil {
			return nil
		}
		var b joinBuilder
		part := w.buildJoinPart(&b, n)
		if !part.present {
			return nil
		}
		return &relation{columns: b.cols[part.start:len(b.cols):len(b.cols)]}
	case *ast.UnnestExpr:
		// UNNEST(array_expr) [AS alias] [WITH OFFSET [AS o]] — the array argument's
		// columns stay predicate-ish references (and nested subqueries are walked),
		// AND the source resolves to a value relation projecting the element
		// column(s) with the argument's lineage.
		w.walkPredicate(n.Array)
		w.walkPivotExpressions(n.Pivot)
		w.walkUnpivotExpressions(n.Unpivot)
		if n.MatchRecognize != nil {
			w.walkMatchRecognize(n.MatchRecognize)
			w.failClosed(fmt.Errorf("MATCH_RECOGNIZE changes a FROM source's output columns, which this walker does not resolve (fail closed)"))
		}
		w.walkSampleExpressions(n.Sample)
		return w.finishUnnestRelation(w.unnestElementColumns(n.Array), n.Alias, n.WithOffset, n.WithOffsetAlias)
	}
	return nil
}

// joinBuilder holds the projection of one join tree while it is built. The
// columns of every operand form one contiguous range of cols, in FROM order:
// an operand is built after the one to its left, so its columns are appended
// right after them, and a join of the two is the range covering both.
//
// The parser folds `a JOIN b JOIN c ...` (and `(a, b, c, ...)`) into a
// left-deep tree. Combining the two sides into a new slice at every join
// copied the whole accumulated left side again at each level, so a chain of
// n joins cost O(n^2). Here the left spine is walked iteratively and a join
// extends the range in place.
type joinBuilder struct {
	cols []projColumn
}

// joinPart is one built join operand: the columns from cols[start] up to the
// start of the next operand built (or the end of cols). present is false when
// the operand resolved to no relation (a table-valued function, say), whose
// range is then empty. When using is non-nil the operand is a USING coalesce
// on those keys and its first len(using) columns are the coalesced keys. keys,
// when non-nil, holds the sources of those key columns for a further USING
// join on the same keys to extend (see sameKeyColumns).
type joinPart struct {
	start   int
	present bool
	using   []string
	keys    []refUnion
}

// buildJoinPart builds a join tree into b and returns its part. The left spine
// is unwound iteratively; a parenthesized join on the right recurses, which the
// parser's nesting limit bounds. Side effects run in the order of a recursive
// post-order walk: the left operand, then the right one, then the ON predicate
// and USING columns, then the join itself.
func (w *spanWalker) buildJoinPart(b *joinBuilder, top *ast.JoinExpr) joinPart {
	var spine []*ast.JoinExpr // outermost first
	var leftmost ast.Node = top
	for {
		j, ok := leftmost.(*ast.JoinExpr)
		if !ok || j == nil {
			break
		}
		spine = append(spine, j)
		leftmost = j.Left
	}
	acc := w.buildJoinOperand(b, leftmost)
	for i := len(spine) - 1; i >= 0; i-- {
		join := spine[i]
		right := w.buildJoinOperand(b, join.Right)
		w.walkFilter(join.On, nil)
		for _, col := range join.Using {
			if col != "" {
				w.addPredicateColumn(columnRef{Column: col})
			}
		}
		if join.MatchRecognize != nil {
			w.walkMatchRecognize(join.MatchRecognize)
			w.failClosed(fmt.Errorf("MATCH_RECOGNIZE changes a FROM source's output columns, which this walker does not resolve (fail closed)"))
		}
		acc = w.joinParts(b, acc, right, join)
		w.addUsingFilters(join.Using, b.cols[acc.start:], acc.using != nil)
	}
	return acc
}

// addUsingFilters adds a USING join's keys to the filter columns: the lineage
// of the coalesced key columns, which lead cols when coalesced, or else each
// key by name, which the consumer matches in every table the statement reads.
func (w *spanWalker) addUsingFilters(keys []string, cols []projColumn, coalesced bool) {
	for i, key := range keys {
		if coalesced {
			w.span.filterColumns.add(cols[i].sources)
		} else if key != "" && !w.tablesOnly {
			w.span.filterColumns.add([]columnRef{{Column: key}})
		}
	}
}

// buildJoinOperand builds one join operand into b: a nested join through
// buildJoinPart, anything else through buildFromItem with its columns
// appended.
func (w *spanWalker) buildJoinOperand(b *joinBuilder, node ast.Node) joinPart {
	if j, ok := node.(*ast.JoinExpr); ok && j != nil {
		return w.buildJoinPart(b, j)
	}
	start := len(b.cols)
	rel := w.buildFromItem(node)
	if rel == nil {
		return joinPart{start: start}
	}
	if !w.tablesOnly {
		b.cols = append(b.cols, rel.columns...)
	}
	return joinPart{start: start, present: true}
}

// joinParts combines two adjacent join operands into one, mirroring the legacy
// joinTable; each column keeps its plainness. The combined relation is unnamed
// (a `rel.*` / column lookup uses the leaf relations, not the join wrapper).
//
// A `USING (keys)` join coalesces the key columns (fix F1): the real GoogleSQL
// `SELECT *` output is [each key ONCE (its value reads from BOTH sides), then
// the left side's non-key columns, then the right side's]. The legacy resolver
// only achieved this for upper-case-written keys (its key map was keyed on the
// written spelling but probed with the upper-cased field name); omni coalesces
// case-insensitively — the GoogleSQL identifier rule, and strictly safer (the
// legacy lowercase concatenation shifted positions, a masking leak). Keys-first
// ordering matches the engine; legacy emitted the coalesced key at the LEFT
// side's key position, which agrees whenever the key is the left table's first
// column (the corpus shape).
//
// NATURAL joins fail closed: both engines reject them at analysis, and the
// shared-column set is unknowable without a catalog — silently concatenating
// would misalign positions (structural rule: correct lineage or an error).
// A USING side that cannot be name-partitioned without metadata (a deferred
// set-op marker in its projection) likewise fails closed.
func (w *spanWalker) joinParts(b *joinBuilder, left, right joinPart, join *ast.JoinExpr) joinPart {
	if w.tablesOnly {
		return joinPart{start: left.start, present: left.present || right.present}
	}
	if join.Natural {
		w.failClosed(fmt.Errorf("NATURAL JOIN cannot be resolved to column lineage without catalog metadata (fail closed)"))
	} else if len(join.Using) > 0 && left.present && right.present {
		if part, ok := b.coalesceUsing(left, right, join.Using); ok {
			return part
		}
		w.failClosed(fmt.Errorf("JOIN USING (%s) over a deferred set-operation projection cannot be name-partitioned without catalog metadata (fail closed)", strings.Join(join.Using, ", ")))
	}
	if !left.present {
		return right
	}
	if !right.present {
		return left
	}
	return joinPart{start: left.start, present: true}
}

// coalesceUsing replaces two adjacent operands with their USING coalesce (see
// coalesceUsingColumns), or reports false, leaving b unchanged, when a side
// cannot be name-partitioned.
//
// When left is itself a coalesce on the same keys, as in `t JOIN u USING (k)
// JOIN v USING (k) ...`, only its leading key columns and the right side need
// work: that coalesce already stripped these keys from every other left
// column, so stripping them again changes nothing and those columns contribute
// no key lineage. The key columns are overwritten in place.
func (b *joinBuilder) coalesceUsing(left, right joinPart, keys []string) (joinPart, bool) {
	leftCols := b.cols[left.start:right.start]
	rightCols := b.cols[right.start:]
	if left.using != nil && sameNameSetFold(left.using, keys) {
		rightRest, ok := stripUsingKeys(rightCols, keys)
		if !ok {
			return joinPart{}, false
		}
		keyCols, keySources := sameKeyColumns(leftCols[:len(keys)], left, rightCols, keys)
		copy(leftCols, keyCols)
		b.cols = append(b.cols[:right.start], rightRest...)
		return joinPart{start: left.start, present: true, using: keys, keys: keySources}, true
	}
	cols, ok := coalesceUsingColumns(leftCols, rightCols, keys)
	if !ok {
		return joinPart{}, false
	}
	b.cols = append(b.cols[:left.start], cols...)
	return joinPart{start: left.start, present: true, using: keys}, true
}

// buildTableExpr resolves a non-join FROM source into a relation: a base table
// path (a single baseStar projection the consumer expands), a CTE reference (the
// CTE's retained resolved projection), a parenthesized subquery (its resolved
// projection), or a TVF / correlated array-path (no resolvable projection). It
// performs the same AccessTable / predicate side-effects as before: a base path
// is recorded, a subquery/TVF body is walked, a correlated array path contributes
// its root as a predicate, and an alias is registered in the FROM scope. A
// PIVOT or UNPIVOT replaces the source's columns with its own
// (pivotRelation).
func (w *spanWalker) buildTableExpr(n *ast.TableExpr) *relation {
	if n == nil || (n.Pivot == nil && n.Unpivot == nil) {
		return w.buildTableSource(n)
	}
	rel := w.pivotRelation(n)
	if rel == nil {
		w.fromUnresolved = true
		return nil
	}
	w.addLeaf(rel)
	w.registerFromAlias(rel.name)
	return rel
}

// buildTableSource is buildTableExpr without the PIVOT or UNPIVOT that may
// follow the source.
func (w *spanWalker) buildTableSource(n *ast.TableExpr) *relation {
	if n == nil {
		return nil
	}
	var rel *relation
	switch {
	case n.Subquery != nil:
		// A FROM subquery: resolve its projection and expose it under the alias so a
		// `SELECT *` / `alias.col` over it reproduces the subquery's resolved columns.
		// A LATERAL subquery may reference columns from preceding FROM items, which
		// visitSelect's fresh scope does not carry; walk its body for table discovery
		// (Classify) and fail closed for span lineage.
		cols := w.visitBody(n.Subquery)
		ranges := w.outRanges
		w.registerFromAlias(n.Alias)
		if n.Lateral {
			w.fromUnresolved = true
			w.failClosed(fmt.Errorf("LATERAL subquery cannot be resolved to correlated column lineage (fail closed)"))
			rel = nil
		} else {
			rel = &relation{name: strings.ToLower(n.Alias), columns: cols}
			w.addLeaf(rel)
			// An unaliased FROM-first subquery's range variables stay visible
			// (`SELECT t.x FROM (FROM T AS t)`), as BigQuery resolves them.
			if n.Alias == "" {
				for _, r := range ranges {
					w.addLeaf(r)
					w.registerFromAlias(r.name)
				}
			}
		}
	case n.Func != nil:
		// Table-valued function: its arguments may reference columns and
		// subqueries. The argument columns are predicate-position references
		// (they parameterize the TVF), so collect them as predicates AND recurse
		// any subquery tables. The TVF's OUTPUT columns are unknown without a
		// function signature, so it contributes no resolved projection — matching the
		// legacy extractor, which rejected TVFs outright for lack of return-column
		// info.
		w.walkPredicate(n.Func)
		w.registerFromAlias(n.Alias)
		w.fromUnresolved = true
		if n.Lateral {
			w.failClosed(fmt.Errorf("LATERAL table-valued function cannot be resolved to correlated column lineage (fail closed)"))
		}
		rel = nil
	case n.GraphTable != nil:
		// A GRAPH_TABLE(graph MATCH ... [COLUMNS (...)]) source reads from a
		// property graph whose backing tables and output columns are catalog-
		// defined (not resolvable from SQL alone). Walk its operators and
		// COLUMNS expressions through a graph boundary walker so any embedded
		// SQL subqueries / CALL(TABLE ...) still record their AccessTables for
		// Classify, and fail closed so syntacticQuerySpan never returns an empty
		// span to masking or access-check consumers.
		ew := &exprWalk{w: w, followSub: true}
		ew.walkGraphNode(n.GraphTable)
		w.registerFromAlias(n.Alias)
		w.fromUnresolved = true
		w.failClosed(fmt.Errorf("GRAPH_TABLE source cannot be resolved to table/column lineage without graph catalog metadata (fail closed)"))
		rel = nil
	case n.Path != nil:
		// A multi-part path whose ROOT matches an earlier FROM alias/table in this
		// SELECT is a correlated array/field unnest (`FROM T t, t.arr`), NOT a base
		// table — the legacy extractor treats the array-path source as a non-table
		// (it rejected UNNEST/array sources). Record its root as a predicate column
		// (the lineage still reflects the array column it walks) AND build the same
		// value relation an explicit UNNEST source gets (fix F2): the element column
		// carries the array path's resolved lineage, so `SELECT *` keeps its
		// positions and the element alias resolves. finishUnnestRelation registers
		// the source's alias so a chained correlated path off it (`t.arr a,
		// a.child`) is likewise recognized.
		if len(n.Path.Parts) >= 2 && w.fromAliases[strings.ToLower(n.Path.Parts[0])] {
			w.addPredicateColumn(columnRefFromParts(n.Path.Parts))
			_, sources := w.resolvePath(n.Path.Parts)
			elem := projColumn{name: n.Path.Parts[len(n.Path.Parts)-1], sources: sources}
			rel = w.finishUnnestRelation([]projColumn{elem}, n.Alias, n.WithOffset, n.WithOffsetAlias)
		} else {
			rel = w.buildPathRelation(n.Path, n.Alias)
		}
		if rel == nil {
			w.fromUnresolved = true
		}
	default:
		w.fromUnresolved = true
	}
	w.walkPredicate(n.SystemTime)
	w.walkPivotExpressions(n.Pivot)
	w.walkUnpivotExpressions(n.Unpivot)
	if n.MatchRecognize != nil {
		w.walkMatchRecognize(n.MatchRecognize)
		w.failClosed(fmt.Errorf("MATCH_RECOGNIZE changes a FROM source's output columns, which this walker does not resolve (fail closed)"))
	}
	w.walkSampleExpressions(n.Sample)
	return rel
}

// unnestElementColumns resolves an UNNEST(...) call's element column(s): one
// projColumn per array argument, named by the argument path's last component
// when the argument is a plain column path (the GoogleSQL implicit-alias rule;
// "" otherwise), with the argument's resolved column refs as lineage. A literal
// array yields a column with RESOLVED-empty lineage (correct — it reads no
// table). A named zip-mode argument (`mode => …`) is an option, not an array.
func (w *spanWalker) unnestElementColumns(array ast.Node) []projColumn {
	fc, ok := array.(*ast.FuncCall)
	if !ok {
		_, sources := w.resolveExprSources(array)
		return []projColumn{{sources: sources}}
	}
	var cols []projColumn
	for _, arg := range fc.Args {
		if _, named := arg.(*ast.NamedArg); named {
			continue
		}
		name := ""
		if parts := exprToParts(arg); len(parts) > 0 {
			name = parts[len(parts)-1]
		}
		_, sources := w.resolveExprSources(arg)
		cols = append(cols, projColumn{name: name, sources: sources})
	}
	if len(cols) == 0 {
		cols = []projColumn{{}}
	}
	return cols
}

// finishUnnestRelation completes an UNNEST / correlated-array-path value
// relation (fix F2): the explicit alias names a single element column (and the
// relation); `WITH OFFSET [AS o]` appends the positional companion column —
// named o, or GoogleSQL's default name `offset` — with NO lineage (it is a
// position, not data). The relation is registered as a leaf (so `alias.field` /
// the bare element name resolve) and its name enters the FROM scope (so a
// chained correlated path off it is recognized). The element columns are not
// plain fields (an array element is derived data, not a base-column
// passthrough).
func (w *spanWalker) finishUnnestRelation(cols []projColumn, alias string, withOffset bool, offsetAlias string) *relation {
	if alias != "" && len(cols) == 1 {
		cols[0].name = alias
	}
	for i := range cols {
		cols[i].valueElem = true
	}
	if withOffset {
		name := offsetAlias
		if name == "" {
			name = "offset"
		}
		cols = append(cols, projColumn{name: name})
	}
	relName := alias
	if relName == "" && len(cols) > 0 {
		relName = cols[0].name
	}
	rel := &relation{name: strings.ToLower(relName), valueTable: true, columns: cols}
	w.addLeaf(rel)
	w.registerFromAlias(relName)
	return rel
}

// buildPathRelation resolves a base-table FROM path into a relation and records
// the access. A bare path naming an in-scope CTE reproduces that CTE's retained
// resolved projection (renamed to the alias / CTE name); a real physical table
// becomes a relation with a single baseStar projection element the metadata-aware
// consumer expands. recordPath keeps the existing AccessTable + FROM-scope
// side-effects (a CTE reference is excluded from AccessTables there).
func (w *spanWalker) buildPathRelation(path *ast.PathExpr, alias string) *relation {
	w.recordPath(path, alias)
	if path == nil || len(path.Parts) == 0 {
		return nil
	}
	cat, db, schema, table := bucketNameParts(tablePath(path.Parts))
	refName := alias
	if refName == "" {
		refName = table
	}
	// A bare name matching an in-scope CTE reproduces the CTE's resolved projection.
	if cat == "" && db == "" && schema == "" {
		if cols, ok := w.scope.cteColumns(table); ok {
			rel := &relation{name: strings.ToLower(refName), columns: cols}
			w.addLeaf(rel)
			return rel
		}
	}
	// A physical base table: omni cannot enumerate its columns, so its projection is
	// a single baseStar the consumer expands. Plain (a base-table column passthrough
	// is a plain field) until a join-left/set-op/explicit-select rewraps it.
	baseRef := columnRef{Catalog: cat, Database: db, Schema: schema, Table: table}
	rel := &relation{
		name:    strings.ToLower(refName),
		isBase:  true,
		baseRef: baseRef,
		columns: []projColumn{{name: "*", plain: true, baseStar: &baseRef}},
	}
	w.addLeaf(rel)
	return rel
}

// addLeaf registers a leaf FROM relation in the current SELECT's lookup set
// (w.leaves), used to resolve `rel.col` / `rel.*` / bare-column references. An
// unnamed relation (an unaliased subquery or UNNEST) is registered too: no
// qualifier finds it, but a bare column still resolves to its projection.
func (w *spanWalker) addLeaf(rel *relation) {
	if rel == nil {
		return
	}
	w.leaves.add(rel)
}

// registerFromAlias records a derived-relation alias (subquery / TVF / correlated
// array-path source) in the current SELECT's FROM scope, so a later correlated
// path off it is recognized as a field path rather than a base table. A no-op
// when the alias is empty or there is no active FROM scope.
func (w *spanWalker) registerFromAlias(alias string) {
	if w.fromAliases == nil || alias == "" {
		return
	}
	w.fromAliases[strings.ToLower(alias)] = true
}

// ---------------------------------------------------------------------------
// DML
// ---------------------------------------------------------------------------

func (w *spanWalker) visitInsert(n *ast.InsertStmt) {
	if n == nil {
		return
	}
	w.recordTable(n.Target, "")
	for _, row := range n.Rows {
		if row == nil {
			continue
		}
		for _, v := range row.Values {
			w.walkPredicate(v)
		}
	}
	if n.Query != nil {
		w.visitBody(n.Query)
	}
	if n.TableClause != nil {
		if n.TableClause.Path != nil {
			w.recordPath(n.TableClause.Path, "")
		}
		if n.TableClause.Func != nil {
			w.walkPredicate(n.TableClause.Func)
		}
		w.walkPredicate(n.TableClause.Where)
	}
	if n.OnConflict != nil {
		for _, it := range n.OnConflict.SetItems {
			if it != nil {
				w.walkPredicate(it.Value)
			}
		}
		w.walkPredicate(n.OnConflict.Where)
	}
	if n.Returning != nil {
		for _, item := range n.Returning.Items {
			if item != nil {
				w.walkSubqueriesOnly(item.Expr)
			}
		}
	}
}

func (w *spanWalker) visitUpdate(n *ast.UpdateStmt) {
	if n == nil {
		return
	}
	w.recordTable(n.Target, n.Alias)
	for _, it := range n.Items {
		if it == nil {
			continue
		}
		w.walkPredicate(it.Value)
		if it.Nested != nil {
			w.analyzeStmt(it.Nested)
		}
	}
	for _, src := range n.From {
		// UPDATE … FROM sources: walk for AccessTable / predicate side-effects (the
		// resolved relation is not needed — UPDATE has no result projection).
		w.buildFromItem(src)
	}
	w.walkPredicate(n.Where)
	if n.Returning != nil {
		for _, item := range n.Returning.Items {
			if item != nil {
				w.walkSubqueriesOnly(item.Expr)
			}
		}
	}
}

func (w *spanWalker) visitDelete(n *ast.DeleteStmt) {
	if n == nil {
		return
	}
	w.recordTable(n.Target, n.Alias)
	w.walkPredicate(n.Where)
	if n.Returning != nil {
		for _, item := range n.Returning.Items {
			if item != nil {
				w.walkSubqueriesOnly(item.Expr)
			}
		}
	}
}

func (w *spanWalker) visitMerge(n *ast.MergeStmt) {
	if n == nil {
		return
	}
	w.recordTable(n.Target, n.Alias)
	// The USING source is a TableExpr (a table path or a ( query ) subquery). Walk
	// it for AccessTable / predicate side-effects (MERGE has no result projection).
	if src, ok := n.Source.(*ast.TableExpr); ok {
		w.buildTableExpr(src)
	} else {
		w.discoverTables(n.Source)
	}
	w.walkPredicate(n.On)
	for _, when := range n.Whens {
		if when == nil {
			continue
		}
		w.walkPredicate(when.And)
		if when.Action != nil {
			if when.Action.InsertRow != nil {
				for _, v := range when.Action.InsertRow.Values {
					w.walkPredicate(v)
				}
			}
			for _, it := range when.Action.SetItems {
				if it != nil {
					w.walkPredicate(it.Value)
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Generic table discovery (DDL bodies, CTAS, VIEW bodies, merge non-TableExpr)
// ---------------------------------------------------------------------------

// discoverTables records the tables a DDL statement touches: its (table-like)
// target name, any source tables it references (CTAS query, LIKE/CLONE/COPY
// source, INTERLEAVE parent, FOREIGN KEY references), and embedded query bodies.
// A full per-clause walk is unnecessary — the masking/access concern is purely
// which tables the statement reads or writes. Embedded queries are routed through
// the normal CTE-aware path (a raw ast.Inspect would double-count CTE names as
// base tables).
//
// Only TABLE/VIEW objects contribute a target table access; SCHEMA / DATABASE /
// INDEX names are NOT table references (recording them would pollute AccessTables
// with non-table objects — Codex finding #3). An index's ON <table> target IS
// recorded, and its INTERLEAVE parent too.
func (w *spanWalker) discoverTables(node ast.Node) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *ast.CreateTableStmt:
		w.recordTable(n.Name, "")
		w.visitBody(n.AsQuery)
		// Source tables a CREATE TABLE references (Codex finding #4).
		w.recordTable(n.Like, "")
		w.recordTable(n.Clone, "")
		w.walkSubqueriesOnly(n.CloneSystemTime)
		w.walkSubqueriesOnly(n.CloneWhere)
		w.recordTable(n.Copy, "")
		w.walkSubqueriesOnly(n.CopySystemTime)
		w.walkSubqueriesOnly(n.CopyWhere)
		w.walkOptionsSubqueries(n.Options)
		if n.Interleave != nil {
			w.recordTable(n.Interleave.Parent, "")
		}
		w.recordConstraintRefs(n.Constraints)
		for _, col := range n.Columns {
			if col != nil && col.ForeignKey != nil {
				w.recordTable(col.ForeignKey.Table, "")
			}
		}
	case *ast.CreateViewStmt:
		w.recordTable(n.Name, "")
		w.visitBody(n.AsQuery)
	case *ast.CreateIndexStmt:
		// An index references its target table (ON <table>) and, on Spanner, its
		// INTERLEAVE parent. The index NAME itself is not a table.
		w.recordTable(n.Table, "")
		w.recordTable(n.Interleave, "")
	case *ast.AlterStmt:
		// Only ALTER TABLE / ALTER VIEW name a table-like object; ALTER INDEX /
		// SCHEMA / DATABASE do not (their name is not a table). An ADD CONSTRAINT
		// FK references another table, recorded regardless of object kind guard
		// below (the guard only gates the TARGET name).
		if n.Object == ast.AlterTable || n.Object == ast.AlterView {
			w.recordTable(n.Name, "")
		}
		for _, act := range n.Actions {
			if act == nil {
				continue
			}
			if act.Constraint != nil && act.Constraint.ForeignKey != nil {
				w.recordTable(act.Constraint.ForeignKey.Table, "")
			}
			if act.Column != nil && act.Column.ForeignKey != nil {
				w.recordTable(act.Column.ForeignKey.Table, "")
			}
		}
	case *ast.DropStmt:
		// Only DROP TABLE / DROP VIEW name a table-like object (Codex finding #3:
		// DROP SCHEMA/DATABASE/INDEX names are not tables).
		if n.Object == ast.DropTable || n.Object == ast.DropView {
			w.recordTable(n.Name, "")
		}
	case *ast.ExportMetadataStmt:
		// The exported table is the statement's source; its metadata is read.
		w.recordTable(n.Path, "")
		w.walkOptionsSubqueries(n.Options)
	case *ast.ImportStmt:
		// IMPORT reads a module, not a table; an OPTIONS value's subquery is still
		// a read.
		w.walkOptionsSubqueries(n.Options)
	case *ast.ModuleStmt:
		w.walkOptionsSubqueries(n.Options)
	case *ast.CallStmt:
		// A CALL's tvf_argument list may name tables — positionally (`TABLE t`) or
		// as a named argument whose value is a table_clause (`arg => TABLE t`) —
		// and its argument expressions may embed subqueries.
		for _, arg := range n.Args {
			w.recordTVFArgument(arg)
			if na, ok := arg.(*ast.NamedArg); ok {
				w.walkSubqueriesOnly(na.Value)
				continue
			}
			if _, ok := arg.(*ast.CallArg); ok {
				// A clause, not an expression.
				continue
			}
			w.walkSubqueriesOnly(arg)
		}
	case *ast.UndropStmt:
		// UNDROP names a schema, not a table; its AS OF expression and OPTIONS
		// values may embed subqueries.
		w.walkSubqueriesOnly(n.ForSystemTime)
		w.walkOptionsSubqueries(n.Options)
	case *ast.CreateSchemaStmt, *ast.CreateDatabaseStmt:
		// Schema/Database creates have no table reference of lineage interest.
	case *ast.DefineTableStmt:
		w.recordTable(n.Name, "")
		w.walkOptionsSubqueries(n.Options)
	case *ast.CreateModelStmt:
		w.visitBody(n.AsQuery)
		for _, q := range n.AliasedQueries {
			if q != nil {
				w.visitBody(q.Query)
			}
		}
		w.walkPipeItems(n.Transform)
		w.walkOptionsSubqueries(n.Options)
	case *ast.CreateConnectionStmt:
		w.walkOptionsSubqueries(n.Options)
	case *ast.CreateConstantStmt:
		w.walkSubqueriesOnly(n.Value)
	case *ast.PrivilegeRestrictionStmt:
		if strings.EqualFold(n.ObjectType, "TABLE") || strings.EqualFold(n.ObjectType, "VIEW") {
			w.recordTable(n.Path, "")
		}
	case *ast.AlterRowAccessPolicyStmt:
		w.recordTable(n.Table, "")
		for _, act := range n.Actions {
			if act != nil {
				w.walkSubqueriesOnly(act.Filter)
			}
		}
	case *ast.BQAlterStmt:
		if n.OnTable != nil {
			w.recordTable(n.OnTable, "")
		}
		w.walkOptionsSubqueries(n.SetOptions)
		for _, act := range n.IndexActions {
			if act != nil {
				w.walkOptionsSubqueries(act.Options)
			}
		}
	default:
		// Fallback: re-dispatch known query/DML nodes; otherwise nothing.
		w.redispatch(node)
	}
}

// recordConstraintRefs records the referenced table of every FOREIGN KEY
// table-constraint in the list.
func (w *spanWalker) recordConstraintRefs(constraints []*ast.TableConstraint) {
	for _, c := range constraints {
		if c != nil && c.ForeignKey != nil {
			w.recordTable(c.ForeignKey.Table, "")
		}
	}
}

// redispatch routes a node back through analyzeStmt for the node kinds that
// carry query-span data (used when discoverTables encounters an embedded
// statement it does not special-case).
func (w *spanWalker) redispatch(node ast.Node) {
	switch node.(type) {
	case *ast.QueryStmt, *ast.SelectStmt, *ast.SetOperation, *ast.ExplainStmt,
		*ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.MergeStmt:
		w.analyzeStmt(node)
	}
}

// ---------------------------------------------------------------------------
// Table recording
// ---------------------------------------------------------------------------

// recordPath records a base-table reference from a *PathExpr FROM source with an
// optional alias, AND registers the source's alias + bare table name in the
// current SELECT's FROM scope so a later correlated array/field path off this
// source (e.g. `FROM T t, t.arr`) is recognized as a field path rather than a
// base table (see visitTableExpr).
func (w *spanWalker) recordPath(path *ast.PathExpr, alias string) {
	if path == nil {
		return
	}
	w.recordParts(path.Parts, alias, path.Loc)
	if w.fromAliases != nil {
		if alias != "" {
			w.fromAliases[strings.ToLower(alias)] = true
		}
		if parts := tablePath(path.Parts); len(parts) > 0 {
			// The bare (rightmost) table name is also a valid correlation root.
			w.fromAliases[strings.ToLower(parts[len(parts)-1])] = true
		}
	}
}

// recordTable records a base-table reference from a *PathExpr target (DDL/DML
// targets are *PathExpr too).
func (w *spanWalker) recordTable(path *ast.PathExpr, alias string) {
	if path == nil {
		return
	}
	w.recordParts(path.Parts, alias, path.Loc)
}

// recordParts buckets the dotted name components per the dialect's metadata
// model, applies the CTE-shadowing rule for a bare name, dedups, and appends a
// tableAccess. The qualifier bucketing is shared with column references (see
// bucketNameParts) so a column's qualifier fields line up with the table's.
func (w *spanWalker) recordParts(parts []string, alias string, loc ast.Loc) {
	if len(parts) == 0 {
		return
	}

	cat, db, schema, table := bucketNameParts(tablePath(parts))

	ta := tableAccess{
		Catalog:  cat,
		Database: db,
		Schema:   schema,
		Table:    table,
		Alias:    alias,
		Loc:      loc,
	}
	key := tableKey{
		Catalog:  ta.Catalog,
		Database: ta.Database,
		Schema:   ta.Schema,
		Table:    ta.Table,
		Alias:    ta.Alias,
	}

	// Bare name matching an in-scope CTE: a CTE reference, NOT a physical table. It
	// is recorded separately (CTEReferences) — excluded from AccessTables so it is
	// not column-expanded or counted in the user/system mix — but still surfaced so
	// the consumer can union it into the table-level SourceColumns (the legacy
	// access-table listener recorded every FROM table path, CTE references
	// included). Deduplicated against both sets so the same name is not recorded
	// twice (a CTE reference and a same-keyed physical access cannot both exist for
	// one key here — a bare in-scope CTE name always resolves to the CTE).
	if cat == "" && db == "" && schema == "" && w.scope.isCTE(table) {
		if w.accessed[key] {
			return
		}
		w.accessed[key] = true
		w.span.CTEReferences = append(w.span.CTEReferences, ta)
		return
	}

	ta.IsSystem = w.tableIsSystem(ta)
	if w.accessed[key] {
		return
	}
	w.accessed[key] = true
	w.span.AccessTables = append(w.span.AccessTables, ta)
}

// tablePath splits a table path's quoted parts at their dots: BigQuery reads
// `project.dataset.table` and `dataset`.`table` as the same path, and no
// dataset or table name holds a dot.
func tablePath(parts []string) []string {
	if !slices.ContainsFunc(parts, func(p string) bool { return strings.Contains(p, ".") }) {
		return parts
	}
	var out []string
	for _, p := range parts {
		out = append(out, strings.Split(p, ".")...)
	}
	return out
}

// bucketNameParts maps a dotted name's components to (catalog, database, schema,
// table) per the dialect's metadata model. It is the single bucketing rule used
// for BOTH table paths and column references, so a column's qualifier fields are
// directly comparable to the accessed table's (the consistency Codex finding #1
// flagged).
//
// Dialect bucketing (contract.md §4, mirroring the legacy accessTableListener):
//   - 1 part: bare table (no qualifier).
//   - 2 parts (X.table):
//   - BigQuery: X is Schema iff X==INFORMATION_SCHEMA, else X is Database
//     (dataset) — the legacy listener's INFORMATION_SCHEMA-only schema rule.
//   - Spanner: X is always Schema (named schema under one DB).
//   - 3 parts (X.Y.table):
//   - BigQuery: Y is Schema iff Y==INFORMATION_SCHEMA (then X is Database),
//     else Y is Database (dataset) and X is Catalog (project) — the
//     project.dataset.table shape.
//   - Spanner: Y is Schema, X is Database (db.schema.table — Spanner has no
//     catalog/project layer, so X is Database, not Catalog).
//   - >3 parts: the rightmost three follow the 3-part rule; the one extra
//     leading part is captured as Catalog for the BigQuery info-schema shape
//     (project.dataset.INFORMATION_SCHEMA.VIEW), otherwise dropped (no
//     meaningful deeper qualifier exists in either model).
func bucketNameParts(parts []string) (catalog, database, schema, table string) {
	n := len(parts)
	if n == 0 {
		return "", "", "", ""
	}
	table = parts[n-1]
	if n == 1 {
		return "", "", "", table
	}

	mid := parts[n-2] // 2nd-to-last
	if n == 2 {
		if isSystemSchemaName(mid) {
			schema = mid
		} else {
			database = mid
		}
		return catalog, database, schema, table
	}

	// n >= 3.
	outer := parts[n-3] // 3rd-to-last
	if isSystemSchemaName(mid) {
		// [project.](dataset|region.)INFORMATION_SCHEMA.VIEW — INFORMATION_SCHEMA
		// is the Schema, the part before it is the dataset/region (Database), and
		// (when present, n>=4) the part before THAT is the project (Catalog). The
		// project must be captured so two projects' INFORMATION_SCHEMA do not
		// collapse to one access identity (re-review finding #2).
		schema = mid
		database = outer
		if n >= 4 {
			catalog = parts[n-4]
		}
	} else {
		// project.dataset.table: dataset is Database, project is Catalog.
		database = mid
		catalog = outer
	}
	return catalog, database, schema, table
}

// tableIsSystem reports whether a recorded tableAccess is a system/information
// schema reference for the walker's dialect, matching the legacy isSystemResource
// (BigQuery: Schema EqualFold INFORMATION_SCHEMA; Spanner: INFORMATION_SCHEMA OR
// SPANNER_SYS). For Spanner, SPANNER_SYS appears as the table's Schema (e.g.
// SPANNER_SYS.X → Schema=SPANNER_SYS); for both, INFORMATION_SCHEMA does too.
func (w *spanWalker) tableIsSystem(ta tableAccess) bool {
	return isSystemSchemaName(ta.Schema)
}

// ---------------------------------------------------------------------------
// Expression walking
// ---------------------------------------------------------------------------

// addPredicateColumn appends a column reference to PredicateColumns,
// deduplicating against earlier predicate columns.
func (w *spanWalker) addPredicateColumn(ref columnRef) {
	if w.predSeen[ref] {
		return
	}
	w.predSeen[ref] = true
	w.span.PredicateColumns = append(w.span.PredicateColumns, ref)
}

// walkPredicate walks a predicate-position expression (WHERE / ON / HAVING /
// QUALIFY / GROUP BY / ORDER BY / VALUES), collecting its column references into
// PredicateColumns and recursing into nested subqueries (which may reference more
// base tables).
func (w *spanWalker) walkPredicate(expr ast.Node) {
	if expr == nil {
		return
	}
	ew := &exprWalk{w: w, followSub: true, onColumn: w.addPredicateColumn}
	ew.walk(expr)
}

// walkFilter walks a WHERE, JOIN ON, HAVING or QUALIFY condition as
// walkPredicate does, after adding the lineage of what it reads, a scalar,
// ARRAY or IN subquery's value included, to the span's filter columns. Unlike
// resolveExprSources it counts no opaque subquery: a condition's subquery
// feeds no relation's output, which is what rangeVariableSources guards. A
// name of a selectCols column reads that column (selectListColumn).
func (w *spanWalker) walkFilter(expr ast.Node, selectCols []projColumn) {
	if expr != nil && !w.tablesOnly {
		var paths [][]string
		var subqueries []ast.Node
		ew := &exprWalk{
			w:               w,
			onParts:         func(parts []string) { paths = append(paths, parts) },
			onValueSubquery: func(q ast.Node) { subqueries = append(subqueries, q) },
		}
		ew.walk(expr)
		opaque := w.opaqueSubqueries
		for _, parts := range paths {
			refs, ok := selectListColumn(selectCols, parts)
			if !ok {
				_, refs = w.resolvePath(parts)
			}
			w.span.filterColumns.add(refs)
		}
		for _, q := range subqueries {
			// Walking the body here marks it, so walkPredicate does not walk
			// it again.
			w.span.filterColumns.add(w.subquerySources(q))
		}
		w.opaqueSubqueries = opaque
	}
	w.walkPredicate(expr)
}

// walkSubqueriesOnly walks an expression purely to discover the base tables
// inside nested subqueries; column refs are ignored (the direct refs of a select
// item are captured separately by makeColumnInfo).
func (w *spanWalker) walkSubqueriesOnly(expr ast.Node) {
	if expr == nil {
		return
	}
	ew := &exprWalk{w: w, followSub: true}
	ew.walk(expr)
}

// walkOptionsSubqueries records the tables read by subqueries inside an OPTIONS
// list's values, which the parser fills (fillSubqueries). Options are metadata
// rather than lineage, so only their subqueries are followed.
func (w *spanWalker) walkOptionsSubqueries(opts []*ast.OptionsEntry) {
	for _, opt := range opts {
		if opt != nil {
			w.walkSubqueriesOnly(opt.Value)
		}
	}
}

// walkWindowSpec walks a window specification's PARTITION BY / ORDER BY / frame
// bounds as predicate-ish expressions.
func (w *spanWalker) walkWindowSpec(spec *ast.WindowSpec) {
	if spec == nil {
		return
	}
	for _, e := range spec.PartitionBy {
		w.walkPredicate(e)
	}
	for _, item := range spec.OrderBy {
		if item != nil {
			w.walkPredicate(item.Expr)
		}
	}
	if spec.Frame != nil {
		w.walkPredicate(spec.Frame.Start.Offset)
		if spec.Frame.Between {
			w.walkPredicate(spec.Frame.End.Offset)
		}
	}
}

// exprWalk parameterizes one expression traversal. onColumn is invoked for each
// column reference (nil to ignore columns). followSub controls whether subquery
// bodies are recursed into (true for predicate/table discovery; false when
// collecting a select item's DIRECT columns, which must not cross a subquery
// boundary).
type exprWalk struct {
	w         *spanWalker
	onColumn  func(columnRef)
	onParts   func([]string) // raw dotted-name parts of a column reference (for relation-aware resolution); nil to ignore
	followSub bool
	// onSubquery, when set, is called for each subquery or graph subquery the
	// expression holds, followed or not, except a value subquery that
	// onValueSubquery takes.
	onSubquery func()
	// onValueSubquery, when set, takes the body of each scalar or ARRAY
	// subquery in place of the walk, which does not enter it.
	onValueSubquery func(query ast.Node)
}

// walk is the shared expression traversal over the googlesql expression AST. It
// recognizes the two column-reference shapes — a leading Identifier and a
// FieldAccess/PathExpr dotted chain — invoking onColumn for each, and descends
// every expression child. Subquery bodies (already parsed into QueryStmt nodes)
// are recursed when followSub is set.
func (ew *exprWalk) walk(node ast.Node) {
	if node == nil {
		return
	}
	switch e := node.(type) {

	// --- Column references ---
	case *ast.Identifier:
		ew.emit(columnRef{Column: e.Name})
		ew.emitParts([]string{e.Name})
	case *ast.PathExpr:
		ew.emit(columnRefFromParts(e.Parts))
		ew.emitParts(e.Parts)
	case *ast.FieldAccess:
		// A dotted name (t.a / a.b.c) is a FieldAccess chain over a leading
		// Identifier. Flatten it into a single qualified columnRef; if the base is
		// not a plain name chain (field access on a function result, etc.), fall
		// back to walking the base expression.
		if e == nil {
			return
		}
		if parts, _, base := fieldAccessPath(e); parts != nil {
			ew.emit(columnRefFromParts(parts))
			ew.emitParts(parts)
		} else {
			ew.walk(base)
		}

	// --- Subquery bodies (parsed into real QueryStmt by the parser) ---
	case *ast.SubqueryExpr:
		ew.valueSubquery(e.Query)
	case *ast.ExistsExpr:
		ew.followSubquery(e.Query)
	case *ast.ArraySubqueryExpr:
		ew.valueSubquery(e.Query)

	// --- Composite expressions: recurse into children ---
	case *ast.ParenExpr:
		ew.walk(e.Expr)
	case *ast.UnaryExpr:
		ew.walk(e.Expr)
	case *ast.BinaryExpr:
		ew.walk(e.Left)
		ew.walk(e.Right)
	case *ast.CompareExpr:
		ew.walk(e.Left)
		ew.walk(e.Right)
		// Quantified form (`expr op {ANY|SOME|ALL} <rhs>`) carries the RHS in the
		// Quant* fields with Right nil — mirror the LikeExpr/InExpr handling so a
		// subquery (or list/UNNEST) RHS still contributes its tables/columns.
		ew.walkList(e.QuantValues)
		ew.walk(e.QuantUnnest)
		ew.walk(e.QuantSubquery)
	case *ast.IsExpr:
		ew.walk(e.Expr)
		ew.walk(e.DistinctFrom)
	case *ast.InExpr:
		ew.walk(e.Expr)
		ew.walkList(e.Values)
		ew.walk(e.Unnest)
		ew.walk(e.Subquery)
		// The braced graph subquery RHS (graph_expression's `expr IN { … }`): its
		// patterns name labels, but a nested scalar subquery is still an access.
		if e.GraphSubquery != nil {
			ew.walk(e.GraphSubquery)
		}
	case *ast.BetweenExpr:
		ew.walk(e.Expr)
		ew.walk(e.Low)
		ew.walk(e.High)
	case *ast.LikeExpr:
		ew.walk(e.Expr)
		ew.walk(e.Pattern)
		ew.walkList(e.QuantValues)
		ew.walk(e.QuantUnnest)
		ew.walk(e.QuantSubquery)
	case *ast.CaseExpr:
		ew.walk(e.Operand)
		for _, when := range e.Whens {
			if when != nil {
				ew.walk(when.Cond)
				ew.walk(when.Result)
			}
		}
		ew.walk(e.Else)
	case *ast.CastExpr:
		ew.walk(e.Expr)
		ew.walk(e.Format)
		ew.walk(e.TimeZone)
	case *ast.ExtractExpr:
		ew.walk(e.Part)
		ew.walk(e.From)
		ew.walk(e.TimeZone)
	case *ast.IntervalExpr:
		ew.walk(e.Value)
	case *ast.FuncCall:
		ew.walkFuncCall(e)
	case *ast.NamedArg:
		ew.walk(e.Value)
	case *ast.LambdaExpr:
		ew.walkLambda(e)
	case *ast.ArrayExpr:
		ew.walkList(e.Elements)
	case *ast.StructExpr:
		for _, f := range e.Fields {
			if f != nil {
				ew.walk(f.Value)
			}
		}
	case *ast.NewConstructor:
		for _, f := range e.Args {
			if f != nil {
				ew.walk(f.Value)
			}
		}
		if e.Braced != nil {
			ew.walkList(e.Braced.Fields)
		}
	case *ast.BracedConstructor:
		ew.walkList(e.Fields)
	case *ast.ReplaceFieldsExpr:
		ew.walk(e.Expr)
		for _, f := range e.Items {
			if f != nil {
				ew.walk(f.Value)
			}
		}
	case *ast.WithExpr:
		ew.walkWithExpr(e)
	case *ast.IndexAccess:
		ew.walk(e.Expr)
		ew.walk(e.Index)
	case *ast.ExtensionAccess:
		ew.walk(e.Expr)
	case *ast.StarExpr:
		// A bare '*' (COUNT(*)) carries no column reference.

	// --- Graph subqueries and graph expressions (parser-gql) ---
	case *ast.GraphSubqueryExpr, *ast.GraphExistsExpr, *ast.GraphCallOp:
		// A graph subquery is a boundary: the names it invents are not columns.
		if ew.onSubquery != nil {
			ew.onSubquery()
		}
		ew.walkGraph(node)
	case *ast.GraphPredicate:
		// A standalone graph predicate is an ordinary relational comparison —
		// `SELECT a IS SOURCE b FROM t` reads both columns — so its operands are
		// walked with the caller's callbacks. (Inside a graph subquery the boundary
		// walker has none, so a pattern's predicate still invents nothing.)
		ew.walk(e.Left)
		ew.walk(e.Right)

	// --- Leaves: literals, parameters, system vars, typed literals ---
	default:
		// A graph operator or pattern holds expressions but is not itself one, so
		// the parser-gql nodes are routed through walkGraphNode; everything else
		// here (Literal / TypedLiteral / Parameter / SystemVariable / TypeRef) is a
		// leaf that carries no column or subquery.
		ew.walkGraphNode(node)
	}
}

// emit invokes onColumn for a resolved column reference, when collecting columns
// and the reference has a non-empty column name.
func (ew *exprWalk) emit(ref columnRef) {
	if ew.onColumn == nil || ref.Column == "" {
		return
	}
	ew.onColumn(ref)
}

// emitParts invokes onParts with a column reference's raw dotted-name components
// (relation-aware resolution needs the flat parts, not the dialect-bucketed
// columnRef, so a 2-part `rel.col` is resolved as relation.column rather than
// dataset.column). A no-op when onParts is unset or parts is empty.
func (ew *exprWalk) emitParts(parts []string) {
	if ew.onParts == nil || len(parts) == 0 {
		return
	}
	ew.onParts(append([]string{}, parts...))
}

// valueSubquery hands the body of a scalar or ARRAY subquery, whose output is
// the expression's value, to onValueSubquery, or else follows it.
func (ew *exprWalk) valueSubquery(query ast.Node) {
	if ew.onValueSubquery != nil {
		ew.onValueSubquery(query)
		return
	}
	ew.followSubquery(query)
}

// followSubquery recurses into a parsed subquery body when this pass follows
// subqueries. The body is a *QueryStmt (or set-op / select) the parser already
// filled, so the walk reaches it directly.
func (ew *exprWalk) followSubquery(query ast.Node) {
	if ew.onSubquery != nil {
		ew.onSubquery()
	}
	if !ew.followSub || query == nil || ew.w.lineageSubqueries[query] {
		return
	}
	// A subquery in an expression position is walked for its tables and
	// predicates; its output columns are discarded. One whose output is a
	// lineage expression's value was walked already (subquerySources).
	ew.w.visitBody(query)
}

// walkGraph walks a graph subquery's or graph expression's internals as a
// subquery boundary: the graph's own names — element variables, path and LET
// variables, RETURN items — are not relational columns, so a fresh walk with no
// column callbacks is used instead of the caller's. Nested SQL subqueries are
// still followed, so a scalar subquery inside a graph expression records the
// tables it reads.
//
// A graph subquery's ROWS come from graph element patterns over a graph, not
// from table paths, so the patterns and the graph name contribute no access
// table.
func (ew *exprWalk) walkGraph(node ast.Node) {
	inner := &exprWalk{w: ew.w, followSub: true, onSubquery: ew.onSubquery}
	inner.walkGraphNode(node)
}

// walkGraphCallArgs records what a graph CALL's TVF arguments name — a table
// (`CALL f(TABLE t)`, positional or named) and the arguments' nested subqueries
// — and walks their expressions with this boundary walker, so a table argument's
// filter or pivot expression cannot leak a graph-local name into the enclosing
// statement's columns. A pipe CALL has no such boundary and uses
// spanWalker.recordCallTableArgs instead.
func (ew *exprWalk) walkGraphCallArgs(fc *ast.FuncCall) {
	if fc == nil {
		return
	}
	for _, arg := range fc.Args {
		switch a := arg.(type) {
		case *ast.CallArg:
			if a.Kind == ast.CallArgTable {
				ew.w.recordTable(a.Path, "")
			}
			ew.walk(a)
		case *ast.TableClause:
			ew.walkGraphTableClause(a)
		case *ast.NamedArg:
			if tc, ok := a.Value.(*ast.TableClause); ok {
				ew.walkGraphTableClause(tc)
			}
			ew.walk(a)
		default:
			ew.walk(arg)
		}
	}
}

// walkGraphTableClause records a table_clause's table (or its nested TVF's
// arguments) and walks its expressions — the WHERE filter among them — with this
// boundary walker.
func (ew *exprWalk) walkGraphTableClause(tc *ast.TableClause) {
	if tc == nil {
		return
	}
	if tc.Table != nil {
		if tc.Table.Func != nil {
			ew.walkGraphCallArgs(tc.Table.Func)
		} else {
			ew.w.recordTable(tc.Table.Path, "")
		}
		// A PIVOT / UNPIVOT clause is walked for its subqueries only, which is
		// already a boundary; a TABLESAMPLE's expressions are walked here so a
		// PARTITION BY naming a graph-local variable adds no outer column.
		ew.w.walkPivotExpressions(tc.Table.Pivot)
		ew.w.walkUnpivotExpressions(tc.Table.Unpivot)
		if sc := tc.Table.Sample; sc != nil {
			ew.walk(sc.Size)
			ew.walkList(sc.PartitionBy)
			ew.walk(sc.Repeatable)
		}
	}
	ew.walk(tc.Where)
}

// walkGraphNodes is the parser-gql counterpart of the expression walk: it
// reaches every expression a graph operator or pattern holds, so a subquery
// inside one records the tables it reads.
func (ew *exprWalk) walkGraphNodes(nodes []ast.Node) {
	for _, node := range nodes {
		ew.walk(node)
	}
}

// walkGraphNode walks one graph node's expression-bearing fields. The graph
// node types are leaves to the generic expression walk (they are not
// expressions), so each one that holds an expression is listed here.
func (ew *exprWalk) walkGraphNode(node ast.Node) {
	switch n := node.(type) {
	case *ast.GraphTableQuery:
		ew.walkGraphNodes(n.Ops)
		for _, item := range n.Columns {
			if item != nil {
				ew.walk(item.Expr)
				if item.Modifiers != nil {
					for _, r := range item.Modifiers.Replace {
						if r != nil {
							ew.walk(r.Value)
						}
					}
				}
			}
		}
	case *ast.GraphSubqueryExpr:
		ew.walkGraphNodes(n.Blocks)
	case *ast.GraphExistsExpr:
		if n.Pattern != nil {
			ew.walk(n.Pattern)
		}
		ew.walkGraphNodes(n.Ops)
	case *ast.GraphCallOp:
		if n.Call != nil {
			// A TVF argument names a table the call reads (`CALL f(TABLE t)`), which
			// the expression walk cannot see: the argument is a table clause, not an
			// expression. It is recorded here, with this boundary walker, so a filter
			// that names a graph-local variable adds no outer column.
			ew.walkGraphCallArgs(n.Call)
			ew.walk(n.Call)
		}
		if n.Subquery != nil {
			ew.walk(n.Subquery)
		}
	case *ast.GraphPredicate:
		ew.walk(n.Left)
		ew.walk(n.Right)
	case *ast.GraphLinearQuery:
		ew.walkGraphNodes(n.Operators)
		if n.Return != nil {
			ew.walk(n.Return)
		}
	case *ast.GraphSetOp:
		ew.walkGraphNodes(n.Ops)
	case *ast.GraphMatchOp:
		if n.Pattern != nil {
			ew.walk(n.Pattern)
		}
	case *ast.GraphPattern:
		for _, path := range n.Paths {
			ew.walk(path)
		}
		ew.walk(n.Where)
	case *ast.GraphPathPattern:
		ew.walkGraphNodes(n.Factors)
		ew.walk(n.Where)
	case *ast.GraphNodePattern:
		if n.Filler != nil {
			ew.walk(n.Filler)
		}
	case *ast.GraphEdgePattern:
		if n.Filler != nil {
			ew.walk(n.Filler)
		}
	case *ast.GraphPatternFiller:
		if n.Properties != nil {
			ew.walk(n.Properties)
		}
		ew.walk(n.Where)
	case *ast.GraphPropertySpec:
		for _, prop := range n.Properties {
			if prop != nil {
				ew.walk(prop.Expr)
			}
		}
	case *ast.GraphLetOp:
		for _, v := range n.Vars {
			if v != nil {
				ew.walk(v.Expr)
			}
		}
	case *ast.GraphFilterOp:
		ew.walk(n.Expr)
	case *ast.GraphOrderByOp:
		ew.walkOrderItems(n.Items)
	case *ast.GraphWithOp:
		ew.walkGraphReturnItems(n.Items)
		if n.GroupBy != nil {
			ew.walk(n.GroupBy)
		}
	case *ast.GroupByClause:
		// A graph RETURN/WITH `GROUP BY` (and a grouping set's items): the
		// expressions are predicates, so a subquery inside one is a read.
		for _, item := range n.Items {
			if item == nil {
				continue
			}
			ew.walk(item.Expr)
			ew.walkList(item.Items)
		}
	case *ast.GraphForOp:
		ew.walk(n.Expr)
	case *ast.GraphSampleOp:
		ew.walk(n.Size)
		ew.walkList(n.PartitionBy)
		ew.walk(n.Repeatable)
	case *ast.GraphReturnOp:
		ew.walkGraphReturnItems(n.Items)
		if n.GroupBy != nil {
			ew.walk(n.GroupBy)
		}
		ew.walkOrderItems(n.OrderBy)
		if n.Page != nil {
			ew.walk(n.Page)
		}
	case *ast.GraphPageOp:
		ew.walk(n.Skip)
		ew.walk(n.Limit)
	}
}

// walkOrderItems walks a list of ORDER BY items' expressions.
func (ew *exprWalk) walkOrderItems(items []*ast.OrderItem) {
	for _, item := range items {
		if item != nil {
			ew.walk(item.Expr)
			ew.walk(item.Collate)
		}
	}
}

// walkGraphReturnItems walks a graph RETURN/WITH list's expressions.
func (ew *exprWalk) walkGraphReturnItems(items []*ast.GraphReturnItem) {
	for _, item := range items {
		if item != nil {
			ew.walk(item.Expr)
		}
	}
}

// walkFuncCall walks a function call's arguments, ORDER BY, FILTER, and OVER
// window for column/subquery references.
func (ew *exprWalk) walkFuncCall(e *ast.FuncCall) {
	if e == nil {
		return
	}
	ew.walkList(e.Args)
	for _, item := range e.OrderBy {
		if item != nil {
			ew.walk(item.Expr)
		}
	}
	if e.Having != nil {
		ew.walk(e.Having.Expr)
	}
	if e.Clamped != nil {
		ew.walk(e.Clamped.Low)
		ew.walk(e.Clamped.High)
	}
	ew.walk(e.Limit)
	ew.walk(e.LimitOffset)
	if e.Over != nil {
		// Reuse the walker's window-spec pass with this pass's settings.
		ew.walkWindowSpec(e.Over)
	}
}

// walkWindowSpec (on exprWalk) walks an OVER window spec with this pass's
// onColumn/followSub settings (so a window inside a select-item subquery pass
// only discovers subqueries, while a predicate pass also collects columns).
func (ew *exprWalk) walkWindowSpec(spec *ast.WindowSpec) {
	if spec == nil {
		return
	}
	ew.walkList(spec.PartitionBy)
	for _, item := range spec.OrderBy {
		if item != nil {
			ew.walk(item.Expr)
		}
	}
	if spec.Frame != nil {
		ew.walk(spec.Frame.Start.Offset)
		if spec.Frame.Between {
			ew.walk(spec.Frame.End.Offset)
		}
	}
}

// walkLambda walks a lambda body with the bound parameter names excluded from
// column collection: a body reference to a bare parameter name is the bound
// variable, not a table column, so it is dropped — while qualified references
// and free (outer-scope) names still pass through.
func (ew *exprWalk) walkLambda(lambda *ast.LambdaExpr) {
	if lambda == nil {
		return
	}
	ew.walkBoundBody(lambda.Params, lambda.Body)
}

// walkWithExpr walks an inline `WITH(name AS expr, …, body)` expression. A
// WITH-expr binding may reference EARLIER bindings (they are in scope left to
// right), and the body sees all of them — so each binding value is walked with
// the previously-bound names excluded, and the body with every bound name
// excluded. A reference to a bound variable is the local binding, not a table
// column (Codex findings #7 and re-review #1), exactly like a lambda parameter.
func (ew *exprWalk) walkWithExpr(e *ast.WithExpr) {
	if e == nil {
		return
	}
	var bound []string
	for _, v := range e.Vars {
		if v == nil {
			continue
		}
		// The binding value sees the names bound BEFORE it (not its own name).
		ew.walkBoundBody(bound, v.Value)
		if v.Alias != "" {
			bound = append(bound, v.Alias)
		}
	}
	ew.walkBoundBody(bound, e.Body)
}

// walkBoundBody walks body with the given bound names excluded from column
// collection: a column reference whose root name is one of the bound names is a
// local binding (lambda param / WITH-expr var), not a table column, so it is
// dropped; qualified and free names still pass through. Both collection hooks are
// filtered — onColumn (predicate/source ColumnRefs) and onParts (the relation-
// aware resolver's raw dotted paths) — so a bound variable is excluded from BOTH
// the column set and the resolved select-item lineage. When neither hook is set
// (or there are no bound names) the body is walked unchanged.
func (ew *exprWalk) walkBoundBody(bound []string, body ast.Node) {
	if (ew.onColumn == nil && ew.onParts == nil) || len(bound) == 0 {
		ew.walk(body)
		return
	}
	names := make(map[string]bool, len(bound))
	for _, b := range bound {
		if b != "" {
			names[strings.ToLower(b)] = true
		}
	}
	inner := &exprWalk{w: ew.w, followSub: ew.followSub, onSubquery: ew.onSubquery, onValueSubquery: ew.onValueSubquery}
	if ew.onColumn != nil {
		outer := ew.onColumn
		inner.onColumn = func(ref columnRef) {
			if names[strings.ToLower(rootName(ref))] {
				return
			}
			outer(ref)
		}
	}
	if ew.onParts != nil {
		outer := ew.onParts
		inner.onParts = func(parts []string) {
			if len(parts) > 0 && names[strings.ToLower(parts[0])] {
				return
			}
			outer(parts)
		}
	}
	inner.walk(body)
}

// walkList walks each node in a slice.
func (ew *exprWalk) walkList(nodes []ast.Node) {
	for _, n := range nodes {
		ew.walk(n)
	}
}

// ---------------------------------------------------------------------------
// Name helpers
// ---------------------------------------------------------------------------

// flattenFieldAccess returns the dotted-name components of a FieldAccess chain
// rooted at an Identifier (e.g. ["t", "a"] for t.a), or nil when the chain's
// base is not a plain name chain (so the caller can fall back to walking it).
func flattenFieldAccess(f *ast.FieldAccess) []string {
	parts, outer, _ := fieldAccessPath(f)
	if outer != 0 {
		return nil
	}
	return parts
}

// fieldAccessPath unwinds the FieldAccess chain f in one pass. When some level
// of the chain is a plain name chain (an Identifier or PathExpr root and no
// empty field name from that level down), it returns the dotted parts of the
// outermost such level and the number of levels above it. Otherwise parts is
// nil and base is the chain's innermost non-FieldAccess operand, which is what
// a walk reaches after giving up on every level.
//
// The parser builds `f(x).a.b.c` as one FieldAccess per field, nested
// left-deep. Flattening each level on the way down re-flattened the whole
// chain below it, so a chain of n fields over a call cost O(n^2).
func fieldAccessPath(f *ast.FieldAccess) (parts []string, outer int, base ast.Node) {
	var chain []*ast.FieldAccess // outermost first
	base = f
	for {
		fa, ok := base.(*ast.FieldAccess)
		if !ok || fa == nil {
			break
		}
		chain = append(chain, fa)
		base = fa.Expr
	}
	var root []string
	switch b := base.(type) {
	case *ast.Identifier:
		if b.Name != "" {
			root = []string{b.Name}
		}
	case *ast.PathExpr:
		root = b.Parts
	}
	// The outermost flattenable level is the one just inside the innermost
	// empty field name, or the whole chain when no field name is empty.
	top := 0
	for i, fa := range chain {
		if fa.Field == "" {
			top = i + 1
		}
	}
	if len(root) == 0 || top == len(chain) {
		return nil, 0, base
	}
	parts = make([]string, 0, len(root)+len(chain)-top)
	parts = append(parts, root...)
	for i := len(chain) - 1; i >= top; i-- {
		parts = append(parts, chain[i].Field)
	}
	return parts, top, base
}

// columnRefFromParts maps the components of a dotted column reference to a
// columnRef, in the given dialect. The rightmost part is the column; the
// preceding parts name its qualifying table and are bucketed by the SAME
// dialect rule as a table path (bucketNameParts), so a columnRef's
// Catalog/Database/Schema/Table fields line up exactly with the corresponding
// tableAccess (the consistency Codex finding #1 flagged). E.g. BigQuery
// `proj.ds.t.c` → {Catalog:proj, Database:ds, Table:t, Column:c}, matching the
// tableAccess for `proj.ds.t`.
func columnRefFromParts(parts []string) columnRef {
	n := len(parts)
	if n == 0 {
		return columnRef{}
	}
	ref := columnRef{Column: parts[n-1]}
	if n >= 2 {
		ref.Catalog, ref.Database, ref.Schema, ref.Table = bucketNameParts(parts[:n-1])
	}
	return ref
}

// rootName returns the leftmost (most-qualifying) name of a column reference.
func rootName(ref columnRef) string {
	switch {
	case ref.Catalog != "":
		return ref.Catalog
	case ref.Database != "":
		return ref.Database
	case ref.Schema != "":
		return ref.Schema
	case ref.Table != "":
		return ref.Table
	default:
		return ref.Column
	}
}

// collectAccessTables runs a lightweight access-table-only pass over a statement
// node and returns its tableAccess set. Used by Classify's isAllSystemQuery to
// decide SelectInfoSchema without building a full span.
func collectAccessTables(node ast.Node) []tableAccess {
	span := &querySpan{}
	w := newSpanWalker(span)
	w.tablesOnly = true
	w.analyzeStmt(node)
	return span.AccessTables
}
