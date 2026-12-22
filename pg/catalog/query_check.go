package catalog

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// queryClause is the part of a query whose expressions are being analyzed,
// with the calls PostgreSQL refuses there.
//
// pg: src/include/parser/parse_node.h — ParseExprKind
type queryClause struct {
	name                      string
	noAggs, noWindows, noSRFs bool
	always                    bool // checked of a snapshot's definitions too
	// subquery and columnRef name the clause in the refusal of a subquery
	// and of a column reference, "" where it takes them.
	subquery, columnRef string
}

var (
	clauseSelect       = &queryClause{name: "SELECT"}
	clauseWhere        = &queryClause{name: "WHERE", noAggs: true, noWindows: true, noSRFs: true}
	clauseHaving       = &queryClause{name: "HAVING", noWindows: true, noSRFs: true}
	clauseFilter       = &queryClause{name: "FILTER", noAggs: true, noWindows: true, noSRFs: true}
	clauseJoin         = &queryClause{name: "JOIN conditions", noAggs: true, noWindows: true, noSRFs: true}
	clauseGroupBy      = &queryClause{name: "GROUP BY", noAggs: true, noWindows: true}
	clauseOrderBy      = &queryClause{name: "ORDER BY"}
	clauseDistinctOn   = &queryClause{name: "DISTINCT ON"}
	clauseWindow       = &queryClause{name: "window definitions", noWindows: true}
	clauseWindowFrame  = &queryClause{name: "window frames", noAggs: true, noWindows: true, noSRFs: true}
	clauseLimit        = &queryClause{name: "LIMIT", noAggs: true, noWindows: true, noSRFs: true, always: true}
	clauseOffset       = &queryClause{name: "OFFSET", noAggs: true, noWindows: true, noSRFs: true, always: true}
	clauseValues       = &queryClause{name: "VALUES", noAggs: true, noWindows: true, noSRFs: true}
	clauseValuesSingle = &queryClause{name: "VALUES", noAggs: true, noWindows: true}
	clauseUpdate       = &queryClause{name: "UPDATE", noAggs: true, noWindows: true, noSRFs: true}
	clauseMergeWhen    = &queryClause{name: "MERGE WHEN conditions", noAggs: true, noWindows: true, noSRFs: true}
	clauseReturning    = &queryClause{name: "RETURNING", noAggs: true, noWindows: true, noSRFs: true}
	clauseCall         = &queryClause{name: "CALL arguments", noAggs: true, noWindows: true, noSRFs: true}
	clauseIndex        = &queryClause{name: "index expressions", noAggs: true, noWindows: true, noSRFs: true, subquery: "index expression"}
	clauseIndexWhere   = &queryClause{name: "index predicates", noAggs: true, noWindows: true, noSRFs: true, subquery: "index predicate"}
	clauseFromSubquery = &queryClause{name: "FROM clause of their own query level", noAggs: true}
	clauseFromFunction = &queryClause{name: "functions in FROM", noAggs: true, noWindows: true}
	clauseDefault      = &queryClause{name: "DEFAULT expressions", noAggs: true, noWindows: true, noSRFs: true, always: true,
		subquery: "DEFAULT expression", columnRef: "DEFAULT expression"}
	clauseFunctionDefault = &queryClause{name: "DEFAULT expressions", noAggs: true, noWindows: true, noSRFs: true, subquery: "DEFAULT expression"}
	clauseCheck           = &queryClause{name: "check constraints", noAggs: true, noWindows: true, noSRFs: true, subquery: "check constraint"}
	clausePolicy          = &queryClause{name: "policy expressions", noAggs: true, noWindows: true, noSRFs: true}
	clauseTriggerWhen     = &queryClause{name: "trigger WHEN conditions", noAggs: true, noWindows: true, noSRFs: true, subquery: "trigger WHEN condition"}
	clauseStats           = &queryClause{name: "statistics expressions", noAggs: true, noWindows: true, noSRFs: true, subquery: "statistics expression"}
	clauseExecuteParam    = &queryClause{name: "EXECUTE parameters", noAggs: true, noWindows: true, noSRFs: true, subquery: "EXECUTE parameter"}
	clausePartitionKey    = &queryClause{name: "partition key expressions", noAggs: true, noWindows: true, noSRFs: true, subquery: "partition key expression"}
)

// unknownOnSnapshot reports whether err, the refusal of an expression of a
// statement run on a catalog loaded from a snapshot, says only that the
// expression names a function, operator, type or schema the catalog does not
// hold. The database the snapshot was taken of may hold it: a snapshot holds
// no operator, cast or aggregate, no range type nor type of an extension
// whose script the catalog does not bundle, no routine the sync leaves out,
// and no schema the sync skips (snapshot_scope.go). A schema the sync reads
// that the catalog lacks is missing all the same. The statement keeps such
// an expression as written, unanalyzed, as LoadMetadata keeps one of a
// synced definition it cannot analyze, and the checks that read its analysis
// are not made; the columns it reads are checked (writtenColumns).
func (c *Catalog) unknownOnSnapshot(err error) bool {
	if !c.snapshot || c.installingSnapshot {
		return false
	}
	var e *Error
	if !errors.As(err, &e) || e.shell {
		return false
	}
	switch e.Code {
	case CodeUndefinedFunction, CodeUndefinedObject:
		return true
	case CodeUndefinedSchema:
		return c.snapshotMayHoldSchema(e.schema)
	}
	return false
}

// writtenReads analyzes with analyze the parts of n, an expression a
// statement keeps as written (unknownOnSnapshot), that analyze on their own:
// each largest one whose analysis does not fail for naming what a snapshot
// lacks. What a statement refuses of those it refuses whatever else the
// expression names: a column the relation lacks, a parameter, a subquery,
// aggregate, window or set-returning call where the clause takes none. It
// returns them, for the checks of the columns they read and for what the
// object the expression belongs to depends on. A subquery that does not
// analyze is left to its own range table.
//
// A part is checked as the stored expression would be (checkExprReferences):
// a non-NULL regrole constant is refused wherever it stands.
//
// Each part around what the snapshot lacks fails to analyze too, and its
// analysis walks down to it again. Below writtenDepth such parts, one inside
// another, a part is analyzed only when it is small (writtenSmall nodes at
// most) or a column, parameter or subquery, and a larger one is walked into:
// the time is then in proportion to the length of the expression, and every
// call, cast or operator on small operands is still analyzed.
func (c *Catalog) writtenReads(n nodes.Node, analyze func(nodes.Node) (AnalyzedExpr, error)) ([]AnalyzedExpr, error) {
	return c.walkWritten(n, analyze, true)
}

// writtenArgs is writtenReads for an expression the statement evaluates and
// does not store, as an EXECUTE parameter, whose parts are not checked as a
// stored expression's are.
func (c *Catalog) writtenArgs(n nodes.Node, analyze func(nodes.Node) (AnalyzedExpr, error)) error {
	_, err := c.walkWritten(n, analyze, false)
	return err
}

func (c *Catalog) walkWritten(n nodes.Node, analyze func(nodes.Node) (AnalyzedExpr, error), stored bool) ([]AnalyzedExpr, error) {
	w := &writtenWalk{c: c, root: n, analyze: analyze, sizes: make(map[nodes.Node]int), stored: stored}
	var stack []nodes.Node
	nodes.Walk(sizeVisitor{sizes: w.sizes, stack: &stack}, n)
	nodes.Walk(writtenVisitor{w: w}, n)
	return w.read, w.err
}

// writtenDepth is how many parts writtenReads analyzes, one inside another,
// that fail for naming what a snapshot lacks, before it analyzes only the
// small parts inside them; writtenSmall is how many nodes a small part has
// at most.
const (
	writtenDepth = 8
	writtenSmall = 256
)

// writtenWalk is what writtenReads collects as it walks.
type writtenWalk struct {
	c       *Catalog
	root    nodes.Node
	analyze func(nodes.Node) (AnalyzedExpr, error)
	sizes   map[nodes.Node]int // the nodes of each part
	stored  bool               // the expression is stored, and checked as one
	read    []AnalyzedExpr
	err     error
}

// sizeVisitor counts the nodes of each part of an expression.
type sizeVisitor struct {
	sizes map[nodes.Node]int
	stack *[]nodes.Node
}

func (v sizeVisitor) Visit(m nodes.Node) nodes.Visitor {
	st := *v.stack
	if m == nil {
		top := st[len(st)-1]
		*v.stack = st[:len(st)-1]
		if len(st) > 1 {
			v.sizes[st[len(st)-2]] += v.sizes[top]
		}
		return nil
	}
	v.sizes[m] = 1
	*v.stack = append(st, m)
	return v
}

// writtenVisitor walks the parts of an expression inside failed parts that
// failed to analyze for naming what the snapshot lacks.
type writtenVisitor struct {
	w      *writtenWalk
	failed int
}

func (v writtenVisitor) Visit(m nodes.Node) nodes.Visitor {
	w := v.w
	if m == nil || w.err != nil {
		return nil
	}
	if m == w.root {
		// The whole expression named what the snapshot lacks; a subquery
		// is left to its own range table.
		if _, sublink := m.(*nodes.SubLink); sublink {
			return nil
		}
		return writtenVisitor{w: w, failed: 1}
	}
	if !analyzesAlone(m) {
		return v
	}
	switch m.(type) {
	case *nodes.ColumnRef, *nodes.ParamRef, *nodes.SubLink:
	default:
		if v.failed >= writtenDepth && w.sizes[m] > writtenSmall {
			return v
		}
	}
	e, err := w.analyze(m)
	if err == nil && w.stored {
		err = w.c.checkExprReferences(e)
	}
	switch {
	case err == nil:
		w.read = append(w.read, e)
		return nil
	case w.c.unknownOnSnapshot(err):
		if _, sublink := m.(*nodes.SubLink); sublink {
			return nil
		}
		return writtenVisitor{w: w, failed: v.failed + 1}
	}
	w.err = err
	return nil
}

// analyzesAlone reports whether n is an expression that analyzes apart from
// the one it is part of: each that transformExpr takes but a constant, a
// named argument and a JSON value, which mean nothing apart from what holds
// them. A bare * expands a select list, which the clauses a statement keeps
// as written have none of; a qualified one, as OLD.* or t.*, is the row it
// names.
func analyzesAlone(n nodes.Node) bool {
	switch v := n.(type) {
	case *nodes.ColumnRef:
		if items := v.Fields; items != nil && len(items.Items) == 1 {
			if _, star := items.Items[0].(*nodes.A_Star); star {
				return false
			}
		}
		return true
	case *nodes.A_Expr, *nodes.BoolExpr, *nodes.FuncCall, *nodes.ParamRef, *nodes.SubLink,
		*nodes.TypeCast, *nodes.CaseExpr, *nodes.NullTest, *nodes.BooleanTest,
		*nodes.CoalesceExpr, *nodes.MinMaxExpr, *nodes.A_ArrayExpr, *nodes.RowExpr,
		*nodes.A_Indirection, *nodes.CollateClause, *nodes.SQLValueFunction,
		*nodes.GroupingFunc, *nodes.XmlExpr, *nodes.XmlSerialize, *nodes.SetToDefault,
		*nodes.MergeSupportFunc, *nodes.JsonIsPredicate, *nodes.JsonFuncExpr,
		*nodes.JsonObjectConstructor, *nodes.JsonArrayConstructor, *nodes.JsonArrayQueryConstructor,
		*nodes.JsonArrayAgg, *nodes.JsonObjectAgg, *nodes.JsonScalarExpr, *nodes.JsonParseExpr,
		*nodes.JsonSerializeExpr:
		return true
	}
	return false
}

// writtenVars returns the Vars of the current query level the parts read
// holds read.
func writtenVars(read []AnalyzedExpr) []AnalyzedExpr {
	var vars []AnalyzedExpr
	for _, e := range read {
		WalkAnalyzedExpr(e, func(x AnalyzedExpr) bool {
			if v, ok := x.(*VarExpr); ok && v.LevelsUp == 0 {
				vars = append(vars, v)
			}
			return true
		})
	}
	return vars
}

// writtenText returns the text of n in the statement being run, "" when its
// position there is unknown.
func (c *Catalog) writtenText(n nodes.Node) string {
	if loc := nodes.NodeLoc(n); loc.Start >= 0 && loc.Start < loc.End && loc.End <= len(c.source) {
		return c.source[loc.Start:loc.End]
	}
	return ""
}

// defaultText returns the expression of a DEFAULT clause as the statement
// being run writes it: what follows the DEFAULT keyword in the clause, which
// a CONSTRAINT name may come before, as the b_expr a column's or a domain's
// DEFAULT takes carries no position of its own when it is an operator's.
func (c *Catalog) defaultText(con *nodes.Constraint) string {
	text := c.writtenText(con)
	for _, tok := range pgparser.Tokenize(text) {
		if tok.Type == pgparser.DEFAULT {
			return strings.TrimSpace(text[tok.End:])
		}
	}
	return c.writtenText(con.RawExpr)
}

// utilityExprCtx returns the analysis of an expression of a utility
// statement in clause, against rel's columns (none when rel is nil), its
// system columns among them when systemColumns is set. A utility statement
// is analyzed with no parameter hook, so a $n in it is 42P02.
//
// pg: src/backend/parser/parse_expr.c — transformParamRef
func (c *Catalog) utilityExprCtx(clause *queryClause, rel *Relation, systemColumns bool) *analyzeCtx {
	var rtes []*RangeTableEntry
	if rel != nil {
		rtes = []*RangeTableEntry{c.buildRelationRTE(rel)}
	}
	return &analyzeCtx{
		catalog:       c,
		query:         &Query{RangeTable: rtes},
		clause:        clause,
		systemColumns: systemColumns,
		opts:          AnalyzeOptions{DisallowParams: true},
	}
}

// checkSubquery refuses a subquery in a clause that takes none.
//
// pg: src/backend/parser/parse_expr.c — transformSubLink
func (ac *analyzeCtx) checkSubquery() error {
	if ac.clause != nil && ac.clause.subquery != "" {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot use subquery in " + ac.clause.subquery}
	}
	return nil
}

// checkColumnRef refuses a system column of the table a check constraint is
// on, but tableoid.
//
// pg: src/backend/parser/parse_relation.c — scanRTEForColumn
func (ac *analyzeCtx) checkColumnRef(e AnalyzedExpr) error {
	v, ok := e.(*VarExpr)
	if !ok || ac.clause != clauseCheck || v.LevelsUp != 0 || v.AttNum >= 0 {
		return nil
	}
	if name := SystemColumnName(v.AttNum); name != "tableoid" {
		return &Error{Code: CodeInvalidColumnReference, Message: fmt.Sprintf("system column %q reference in check constraint is invalid", name)}
	}
	return nil
}

// strict reports whether the analysis refuses what PostgreSQL's does. The
// definitions of a snapshot have been taken by the server, so the analysis
// does not judge them.
func (ac *analyzeCtx) strict() bool {
	return !ac.catalog.snapshot || ac.clause != nil && ac.clause.always
}

// in runs f, which analyzes an expression of clause.
func (ac *analyzeCtx) in(clause *queryClause, f func() error) error {
	outer := ac.clause
	ac.clause = clause
	defer func() { ac.clause = outer }()
	return f()
}

// transformClause analyzes an expression of clause.
func (ac *analyzeCtx) transformClause(n nodes.Node, clause *queryClause) (expr AnalyzedExpr, err error) {
	err = ac.in(clause, func() error {
		expr, err = ac.transformExpr(n)
		return err
	})
	return expr, err
}

// transformCondition analyzes the boolean expression of clause, nil for none.
//
// pg: src/backend/parser/parse_clause.c — transformWhereClause
func (ac *analyzeCtx) transformCondition(n nodes.Node, clause *queryClause, construct string) (AnalyzedExpr, error) {
	if n == nil {
		return nil, nil
	}
	expr, err := ac.transformClause(n, clause)
	if err != nil {
		return nil, err
	}
	if clause == clauseFilter {
		return ac.catalog.coerceToBoolean(expr, construct)
	}
	return ac.toBoolean(expr, construct)
}

// toBoolean casts a boolean operand, or leaves one that has no cast as it is
// in a definition the server has taken.
func (ac *analyzeCtx) toBoolean(expr AnalyzedExpr, construct string) (AnalyzedExpr, error) {
	cast, err := ac.catalog.coerceToBoolean(expr, construct)
	if err != nil && !ac.strict() {
		return expr, nil
	}
	return cast, err
}

// isAggregate reports whether e is a call to an aggregate, and the query
// level it belongs to.
func isAggregate(e AnalyzedExpr) (levelsUp int, ok bool) {
	switch v := e.(type) {
	case *AggExpr:
		return v.LevelsUp, true
	case *JsonConstructorExprQ:
		return v.LevelsUp, v.isAgg() && !v.HasOver
	}
	return 0, false
}

func isWindowCall(e AnalyzedExpr) bool {
	if v, ok := e.(*JsonConstructorExprQ); ok {
		return v.HasOver
	}
	_, ok := e.(*WindowFuncExpr)
	return ok
}

func (c *Catalog) isSetReturning(e AnalyzedExpr) bool {
	fc, ok := e.(*FuncCallExpr)
	if !ok {
		return false
	}
	proc := c.procByOID[fc.FuncOID]
	return proc != nil && proc.RetSet
}

// isSetReturningOp reports whether e is an operator whose function returns
// a set.
func isSetReturningOp(c *Catalog, e AnalyzedExpr) bool {
	op, ok := e.(*OpExpr)
	return ok && c.operatorReturnsSet(op.OpOID)
}

// operatorReturnsSet reports whether the function of an operator returns a
// set.
//
// pg: src/backend/parser/parse_oper.c — make_op (get_func_retset)
func (c *Catalog) operatorReturnsSet(opOID uint32) bool {
	op := c.operByOID[opOID]
	if op == nil {
		return false
	}
	proc := c.procByOID[op.Code]
	return proc != nil && proc.RetSet
}

// returnsSet reports whether an expression can return a set: whether it
// holds a set-returning call or operator outside an aggregate, a window
// call, GROUPING and a subquery.
//
// pg: src/backend/nodes/nodeFuncs.c — expression_returns_set
func (c *Catalog) returnsSet(expr AnalyzedExpr) bool {
	found := false
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		switch v := e.(type) {
		case *FuncCallExpr:
			found = found || c.isSetReturning(v)
		case *OpExpr:
			found = found || c.operatorReturnsSet(v.OpOID)
		case *AggExpr, *WindowFuncExpr, *GroupingFuncExpr:
			return false
		case *JsonConstructorExprQ:
			if v.isAgg() || v.HasOver {
				return false // its arguments are an aggregate's
			}
		}
		return !found
	})
	return found
}

// walkLevels calls fn for expr and the expressions under it, those of its
// subqueries included, with the number of query levels each is below expr's.
// It leaves out what is under an expression fn returns false for.
func walkLevels(expr AnalyzedExpr, down int, fn func(AnalyzedExpr, int) bool) {
	walkLevelsRTEs(expr, down, fn, nil)
}

// walkLevelsRTEs is walkLevels that also calls rte, when not nil, for each
// range table entry of the subqueries, with how many levels below expr's
// its query is.
func walkLevelsRTEs(expr AnalyzedExpr, down int, fn func(AnalyzedExpr, int) bool, rte func(*RangeTableEntry, int)) {
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		if !fn(e, down) {
			return false
		}
		if v, ok := e.(*SubLinkExpr); ok {
			walkQueryLevelsRTEs(v.SubQuery, down+1, fn, rte)
		}
		return true
	})
}

func walkQueryLevels(q *Query, down int, fn func(AnalyzedExpr, int) bool) {
	walkQueryLevelsRTEs(q, down, fn, nil)
}

func walkQueryLevelsRTEs(q *Query, down int, fn func(AnalyzedExpr, int) bool, rte func(*RangeTableEntry, int)) {
	var visit func(*RangeTableEntry)
	if rte != nil {
		visit = func(r *RangeTableEntry) { rte(r, down) }
	}
	walkQueryParts(q, visit,
		func(e AnalyzedExpr) { walkLevelsRTEs(e, down, fn, rte) },
		func(sub *Query) { walkQueryLevelsRTEs(sub, down+1, fn, rte) })
}

// callLevel returns how many query levels up a call to an aggregate or to
// GROUPING belongs: it is of the innermost query whose columns or aggregates
// its arguments read, and of the query it is written in when they read none.
// It refuses a call that holds another of the same level, or a window or
// set-returning call, and one in a clause of its query that takes none.
// direct are the direct arguments of an ordered-set aggregate, which do not
// settle the level.
//
// pg: src/backend/parser/parse_agg.c — check_agglevels_and_constraints,
// check_agg_arguments
func (ac *analyzeCtx) callLevel(what string, args, direct []AnalyzedExpr) (int, error) {
	var err error
	rel := ac.catalog.release
	levels := func(exprs []AnalyzedExpr) (minVar, minAgg, minCTE int) {
		minVar, minAgg, minCTE = -1, -1, -1
		lower := func(level *int, up int) {
			if up >= 0 && (*level < 0 || up < *level) {
				*level = up
			}
		}
		for _, expr := range exprs {
			walkLevelsRTEs(expr, 0, func(e AnalyzedExpr, down int) bool {
				switch v := e.(type) {
				case *VarExpr:
					lower(&minVar, v.LevelsUp-down)
				case *GroupingFuncExpr:
					lower(&minAgg, v.LevelsUp-down)
				}
				if up, ok := isAggregate(e); ok {
					lower(&minAgg, up-down)
				}
				switch {
				case down > 0 || err != nil:
				case isWindowCall(e):
					err = &Error{Code: CodeGroupingError, Message: "aggregate function calls cannot contain window function calls"}
				case ac.catalog.isSetReturning(e) || isSetReturningOp(ac.catalog, e):
					err = &Error{Code: CodeFeatureNotSupported, Message: "aggregate function calls cannot contain set-returning function calls"}
				}
				return true
			}, func(rte *RangeTableEntry, down int) {
				// A subquery's reference to a CTE of the aggregate's query
				// or one above it.
				if rte.Kind != RTECTE || rte.cteLevelsUp < 0 {
					return
				}
				switch {
				case rel.aggregateNestedCTERefused:
					lower(&minCTE, rte.cteLevelsUp-down)
				case rel.aggregateCTEAsVar:
					lower(&minVar, rte.cteLevelsUp-down)
				}
			})
		}
		return minVar, minAgg, minCTE
	}
	nested := &Error{Code: CodeGroupingError, Message: "aggregate function calls cannot be nested"}
	nestedCTE := &Error{Code: CodeFeatureNotSupported, Message: "outer-level aggregate cannot use a nested CTE"}

	minVar, minAgg, minCTE := levels(args)
	level := max(minVar, 0)
	if minAgg >= 0 && (minVar < 0 || minAgg < minVar) {
		level = minAgg
	}
	if err == nil && minAgg >= 0 && minAgg == level {
		err = nested
	}
	if err == nil && minCTE >= 0 && minCTE < level {
		err = nestedCTE
	}
	if len(direct) > 0 && err == nil {
		minVar, minAgg, minCTE = levels(direct)
		switch {
		case err != nil:
		case minVar >= 0 && minVar < level:
			err = &Error{Code: CodeGroupingError, Message: "outer-level aggregate cannot contain a lower-level variable in its direct arguments"}
		case minAgg >= 0 && minAgg <= level:
			err = nested
		case minCTE >= 0 && minCTE < level:
			err = nestedCTE
		}
	}

	owner := ac
	for range level {
		if owner.parent == nil {
			return level, nil
		}
		owner = owner.parent
	}
	owner.query.HasAggs = true
	if err == nil && owner.clause != nil && owner.clause.noAggs {
		err = &Error{Code: CodeGroupingError, Message: fmt.Sprintf("%s are not allowed in %s", what, owner.clause.name)}
	}
	if err != nil && (ac.strict() || owner.strict()) {
		return 0, err
	}
	return level, nil
}

// checkWindowCall refuses a window call that holds another window call,
// and one where its clause takes none.
//
// pg: src/backend/parser/parse_agg.c — transformWindowFuncCall
func (ac *analyzeCtx) checkWindowCall(args []AnalyzedExpr) error {
	if !ac.strict() {
		return nil
	}
	nested := false
	for _, arg := range args {
		WalkAnalyzedExpr(arg, func(e AnalyzedExpr) bool {
			nested = nested || isWindowCall(e)
			return !nested
		})
	}
	switch {
	case nested:
		return &Error{Code: CodeWindowingError, Message: "window function calls cannot be nested"}
	case ac.clause != nil && ac.clause.noWindows:
		return &Error{Code: CodeWindowingError, Message: "window functions are not allowed in " + ac.clause.name}
	}
	return nil
}

// errWindowHoldsSRF refuses a window call whose arguments hold a
// set-returning call.
//
// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (p_last_srf)
var errWindowHoldsSRF = &Error{Code: CodeFeatureNotSupported, Message: "window function calls cannot contain set-returning function calls"}

// checkSetReturningCall refuses a set-returning call where its clause takes
// none, and in FROM one whose arguments hold another.
//
// pg: src/backend/parser/parse_func.c — check_srf_call_placement
func (ac *analyzeCtx) checkSetReturningCall(srfs int) error {
	nested := ac.clause == clauseFromFunction && ac.srfs != srfs
	ac.srfs++
	switch {
	case !ac.strict():
		return nil
	case ac.clause != nil && ac.clause.noSRFs:
		return errSetReturningNotAllowed(ac.clause.name)
	case nested:
		return errNestedInFrom
	}
	return nil
}

var errNestedInFrom = &Error{Code: CodeFeatureNotSupported, Message: "set-returning functions must appear at top level of FROM"}

func errSetReturningNotAllowed(where string) error {
	return &Error{Code: CodeFeatureNotSupported, Message: "set-returning functions are not allowed in " + where}
}

// checkGrouping refuses a query that groups its rows, by GROUP BY, HAVING or
// an aggregate, and reads a column outside an aggregate that the groups do
// not determine: one it does not group by and that no primary key it groups
// by does. Each argument of GROUPING must be an expression it groups by.
//
// pg: src/backend/parser/parse_agg.c — parseCheckAggregates
func (ac *analyzeCtx) checkGrouping() error {
	q := ac.query
	if !ac.strict() || ac.opts.OpaqueUnknownFunctions {
		return nil
	}
	if !q.HasAggs && len(q.GroupClause) == 0 && len(q.GroupingSets) == 0 && q.HavingQual == nil {
		return nil
	}
	if q.HasAggs && slices.ContainsFunc(q.RangeTable, func(rte *RangeTableEntry) bool { return rte.selfReference }) {
		return &Error{Code: CodeInvalidRecursion, Message: "aggregate functions are not allowed in a recursive query's recursive term"}
	}

	g := groupedQuery{ac: ac, determined: map[int]bool{}}
	every := map[uint32]bool{} // the expressions in every grouping set
	for _, gs := range q.GroupingSets {
		maps.Copy(every, gs.commonRefs())
	}
	byPK := map[int][]int16{}
	for _, sgc := range q.GroupClause {
		for _, te := range q.TargetList {
			if te.ResSortGroupRef != sgc.TLESortGroupRef {
				continue
			}
			exprs := []AnalyzedExpr{te.Expr}
			if row, ok := te.Expr.(*RowExprQ); ok {
				exprs = append(exprs, row.Args...) // GROUP BY (a, b) is GROUP BY a, b
			}
			for _, expr := range exprs {
				expr = g.resolve(expr)
				g.exprs = append(g.exprs, expr)
				if v, ok := expr.(*VarExpr); ok && v.LevelsUp == 0 && (len(q.GroupingSets) == 0 || every[te.ResSortGroupRef]) {
					byPK[v.RangeIdx] = append(byPK[v.RangeIdx], v.AttNum)
				}
			}
		}
	}
	for rtIdx, cols := range byPK {
		if q.RangeTable[rtIdx].Kind != RTERelation {
			continue
		}
		for _, con := range ac.catalog.consByRel[q.RangeTable[rtIdx].RelOID] {
			if con.Type == ConstraintPK && !con.Deferrable && !slices.ContainsFunc(con.Columns, func(col int16) bool { return !slices.Contains(cols, col) }) {
				g.determined[rtIdx] = true
			}
		}
	}

	for _, te := range q.TargetList {
		if err := g.check(te.Expr); err != nil {
			return err
		}
	}
	return g.check(q.HavingQual)
}

// commonRefs returns the grouped expressions that every grouping set gs
// stands for holds.
func (gs *GroupingSetQ) commonRefs() map[uint32]bool {
	refs := map[uint32]bool{}
	switch gs.Kind {
	case GroupingSetSimple:
		for _, sgc := range gs.Content {
			refs[sgc.TLESortGroupRef] = true
		}
	case GroupingSetSets:
		for i, sub := range gs.Sets {
			common := sub.commonRefs()
			if i == 0 {
				refs = common
				continue
			}
			maps.DeleteFunc(refs, func(ref uint32, _ bool) bool { return !common[ref] })
		}
	}
	// ROLLUP and CUBE hold the empty set.
	return refs
}

// groupedQuery checks the expressions of a query that groups its rows.
type groupedQuery struct {
	ac         *analyzeCtx
	exprs      []AnalyzedExpr // what it groups by
	determined map[int]bool   // the tables whose primary key it groups by
}

// resolve follows a column of a join to what the join takes it from.
//
// pg: src/backend/optimizer/util/var.c — flatten_join_alias_vars
func (g *groupedQuery) resolve(e AnalyzedExpr) AnalyzedExpr {
	for {
		v, ok := e.(*VarExpr)
		if !ok || v.LevelsUp != 0 || v.AttNum <= 0 {
			return e
		}
		rte := g.ac.query.RangeTable[v.RangeIdx]
		if rte.Kind != RTEJoin || int(v.AttNum) > len(rte.JoinAliasVars) {
			return e
		}
		e = rte.JoinAliasVars[v.AttNum-1]
	}
}

func (g *groupedQuery) grouped(e AnalyzedExpr) bool {
	return slices.ContainsFunc(g.exprs, func(by AnalyzedExpr) bool { return exprEqual(by, e) })
}

// pg: src/backend/parser/parse_agg.c — check_ungrouped_columns_walker,
// finalize_grouping_exprs_walker
func (g *groupedQuery) check(expr AnalyzedExpr) error {
	var err error
	var visit func(e AnalyzedExpr, down int) bool
	visit = func(e AnalyzedExpr, down int) bool {
		if err != nil {
			return false
		}
		if up, ok := isAggregate(e); ok && up == down {
			if agg, ok := e.(*AggExpr); ok && agg.AggWithinGroup {
				for _, arg := range agg.Args {
					walkLevels(arg, down, visit)
				}
			}
			return false
		}
		if v, ok := e.(*GroupingFuncExpr); ok && v.LevelsUp == down {
			for _, arg := range v.Args {
				if down > 0 {
					arg = outerVarAsLocal(arg, down)
				}
				if !g.grouped(g.resolve(arg)) {
					err = &Error{Code: CodeGroupingError, Message: "arguments to GROUPING must be grouping expressions of the associated query level"}
				}
			}
			return false
		}
		v, isVar := e.(*VarExpr)
		if isVar && v.LevelsUp != down {
			return false
		}
		if isVar {
			local := outerVarAsLocal(v, down)
			if from := g.resolve(local); from != local {
				if !g.grouped(from) {
					walkLevels(from, 0, visit)
				}
				return false
			}
			if !g.grouped(local) && !g.determined[v.RangeIdx] {
				err = g.ungrouped(v, down)
			}
			return false
		}
		return down > 0 || !g.grouped(e)
	}
	walkLevels(expr, 0, visit)
	return err
}

// outerVarAsLocal returns a column reference from down levels below a query
// as the query itself writes it.
func outerVarAsLocal(e AnalyzedExpr, down int) AnalyzedExpr {
	v, ok := e.(*VarExpr)
	if !ok || down == 0 {
		return e
	}
	cp := *v
	cp.LevelsUp -= down
	return &cp
}

func (g *groupedQuery) ungrouped(v *VarExpr, down int) error {
	rte := g.ac.query.RangeTable[v.RangeIdx]
	name := "*"
	if i := int(v.AttNum) - 1; i >= 0 && i < len(rte.ColNames) {
		name = rte.ColNames[i]
	} else if v.AttNum < 0 {
		name = SystemColumnName(v.AttNum)
	}
	name = rte.ERef + "." + name
	if down > 0 {
		return &Error{Code: CodeGroupingError, Message: fmt.Sprintf("subquery uses ungrouped column %q from outer query", name)}
	}
	return &Error{Code: CodeGroupingError, Message: fmt.Sprintf("column %q must appear in the GROUP BY clause or be used in an aggregate function", name)}
}

// checkLocking refuses a row-locking clause on a query whose rows are not
// rows of its tables.
//
// pg: src/backend/parser/analyze.c — CheckSelectLocking
func (c *Catalog) checkLocking(q *Query) error {
	has := func(match func(AnalyzedExpr) bool) bool {
		found := false
		for _, te := range q.TargetList {
			WalkAnalyzedExpr(te.Expr, func(e AnalyzedExpr) bool {
				found = found || match(e)
				return !found
			})
		}
		return found
	}
	var with string
	switch {
	case q.SetOp != SetOpNone:
		with = "UNION/INTERSECT/EXCEPT"
	case q.Distinct:
		with = "DISTINCT clause"
	case len(q.GroupClause) > 0 || len(q.GroupingSets) > 0:
		with = "GROUP BY clause"
	case q.HavingQual != nil:
		with = "HAVING clause"
	case q.HasAggs:
		with = "aggregate functions"
	case has(isWindowCall):
		with = "window functions"
	case has(c.isSetReturning):
		with = "set-returning functions in the target list"
	default:
		return nil
	}
	return &Error{Code: CodeFeatureNotSupported, Message: "FOR UPDATE/SHARE is not allowed with " + with}
}

// transformLocking analyzes the row-locking clauses of a query. One names
// FROM items of the query, or with no name applies to all of them.
//
// pg: src/backend/parser/analyze.c — transformLockingClause
func (ac *analyzeCtx) transformLocking(list *nodes.List) error {
	q := ac.query
	if list == nil || len(list.Items) == 0 {
		return nil
	}
	if err := ac.catalog.checkLocking(q); err != nil && ac.strict() {
		return err
	}
	for _, item := range list.Items {
		lc, ok := item.(*nodes.LockingClause)
		if !ok || lc == nil {
			continue
		}
		// A row is locked once, by the strongest clause that names it.
		lock := func(i int) {
			strength, wait := LockClauseStrength(lc.Strength), LockWaitPolicy(lc.WaitPolicy)
			for _, prev := range q.LockingClauses {
				if prev.RTIndex == i {
					prev.Strength, prev.WaitPolicy = max(prev.Strength, strength), max(prev.WaitPolicy, wait)
					return
				}
			}
			q.LockingClauses = append(q.LockingClauses, &LockingClauseQ{Strength: strength, WaitPolicy: wait, RTIndex: i})
		}
		if lc.LockedRels == nil || len(lc.LockedRels.Items) == 0 {
			for i, rte := range q.RangeTable {
				if rte.Kind == RTESubquery && ac.strict() {
					if err := ac.catalog.checkPushedLocking(rte.Subquery); err != nil {
						return err
					}
				}
				if !rte.qualifiedOnly && (rte.Kind == RTERelation || rte.Kind == RTESubquery) {
					lock(i)
				}
			}
			continue
		}
		for _, rel := range lc.LockedRels.Items {
			rv, ok := rel.(*nodes.RangeVar)
			if !ok || rv == nil {
				continue
			}
			if rv.Schemaname != "" {
				return &Error{Code: CodeSyntaxError, Message: "FOR UPDATE/SHARE must specify unqualified relation names"}
			}
			// A table inside a join with an alias counts too, though the
			// alias hides its name from expressions.
			i := slices.IndexFunc(q.RangeTable, func(rte *RangeTableEntry) bool {
				return rte.ERef == rv.Relname || rte.JoinUsingAlias == rv.Relname
			})
			if i < 0 {
				return &Error{Code: CodeUndefinedTable, Message: fmt.Sprintf("relation %q in FOR UPDATE/SHARE clause not found in FROM clause", rv.Relname)}
			}
			if ac.strict() {
				var refused string
				switch rte := q.RangeTable[i]; rte.Kind {
				case RTESubquery:
					if err := ac.catalog.checkPushedLocking(rte.Subquery); err != nil {
						return err
					}
				case RTEJoin:
					refused = "a join"
				case RTEFunction:
					refused = "a function"
				case RTETableFunc:
					refused = "a table function"
				case RTEValues:
					refused = "VALUES"
				case RTECTE:
					refused = "a WITH query"
				}
				if refused != "" {
					return &Error{Code: CodeFeatureNotSupported, Message: "FOR UPDATE/SHARE cannot be applied to " + refused}
				}
			}
			lock(i)
		}
	}
	return nil
}

// checkPushedLocking checks a subquery in FROM whose rows a query locks,
// which locks the rows of the subquery's own FROM items.
func (c *Catalog) checkPushedLocking(q *Query) error {
	if err := c.checkLocking(q); err != nil {
		return err
	}
	for _, rte := range q.RangeTable {
		if rte.Kind == RTESubquery {
			if err := c.checkPushedLocking(rte.Subquery); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkGroupedCalls refuses an output column that GROUP BY names and that
// calls an aggregate of the query or a window function.
//
// pg: src/backend/parser/parse_clause.c — checkTargetlistEntrySQL92
func (ac *analyzeCtx) checkGroupedCalls(te *TargetEntry, clause *queryClause) error {
	if clause != clauseGroupBy || !ac.strict() {
		return nil
	}
	var err error
	walkLevels(te.Expr, 0, func(e AnalyzedExpr, down int) bool {
		grouping, ok := e.(*GroupingFuncExpr)
		if up, agg := isAggregate(e); agg && up == down || ok && grouping.LevelsUp == down {
			err = &Error{Code: CodeGroupingError, Message: "aggregate functions are not allowed in GROUP BY"}
		} else if down == 0 && isWindowCall(e) {
			err = &Error{Code: CodeWindowingError, Message: "window functions are not allowed in GROUP BY"}
		}
		return err == nil
	})
	return err
}

// withItems returns the items of a WITH clause.
func withItems(w *nodes.WithClause) []*nodes.CommonTableExpr {
	var items []*nodes.CommonTableExpr
	if w.Ctes != nil {
		for _, item := range w.Ctes.Items {
			if cte, ok := item.(*nodes.CommonTableExpr); ok {
				items = append(items, cte)
			}
		}
	}
	return items
}

// orderRecursiveWith returns the items of a WITH RECURSIVE, in which each may
// name any other, with every item after those it names. It refuses a cycle of
// two or more items, and an item that names itself other than once in the
// recursive term of a UNION, where its rows can be added a round at a time.
//
// pg: src/backend/parser/parse_cte.c — transformWithClause, checkWellFormedRecursion
func orderRecursiveWith(items []*nodes.CommonTableExpr) ([]*nodes.CommonTableExpr, error) {
	names := map[*nodes.CommonTableExpr]map[string]bool{}
	for _, cte := range items {
		refs := map[string]bool{}
		nodes.Walk(cteRefFinder{found: func(name, _ string) { refs[name] = true }}, cte.Ctequery)
		names[cte] = refs
	}
	ordered := slices.Clone(items)
	for i := range ordered {
		rest := ordered[i:]
		next := slices.IndexFunc(rest, func(cte *nodes.CommonTableExpr) bool {
			return !slices.ContainsFunc(rest, func(other *nodes.CommonTableExpr) bool { return other != cte && names[cte][other.Ctename] })
		})
		if next < 0 {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: "mutual recursion between WITH items is not implemented"}
		}
		rest[0], rest[next] = rest[next], rest[0]
	}
	for _, cte := range ordered {
		if names[cte][cte.Ctename] {
			if err := checkRecursion(cte); err != nil {
				return nil, err
			}
		}
	}
	return ordered, nil
}

// pg: src/backend/parser/parse_cte.c — checkWellFormedRecursion
func checkRecursion(cte *nodes.CommonTableExpr) error {
	sel, ok := cte.Ctequery.(*nodes.SelectStmt)
	if !ok || sel.Op != nodes.SETOP_UNION {
		return &Error{Code: CodeInvalidRecursion, Message: fmt.Sprintf("recursive query %q does not have the form non-recursive-term UNION [ALL] recursive-term", cte.Ctename)}
	}
	for _, refused := range []struct {
		clause nodes.Node
		name   string
	}{{sel.SortClause, "ORDER BY"}, {sel.LimitOffset, "OFFSET"}, {sel.LimitCount, "LIMIT"}, {sel.LockingClause, "FOR UPDATE/SHARE"}} {
		if list, ok := refused.clause.(*nodes.List); ok && list == nil || refused.clause == nil {
			continue
		}
		return &Error{Code: CodeFeatureNotSupported, Message: refused.name + " in a recursive query is not implemented"}
	}
	var err error
	refs := 0
	finder := cteRefFinder{found: func(name, where string) {
		if name != cte.Ctename || err != nil {
			return
		}
		refs++
		if where != "" {
			err = &Error{Code: CodeInvalidRecursion, Message: fmt.Sprintf("recursive reference to query %q must not appear within %s", name, where)}
		} else if refs > 1 {
			err = &Error{Code: CodeInvalidRecursion, Message: fmt.Sprintf("recursive reference to query %q must not appear more than once", name)}
		}
	}}
	nodes.Walk(finder.within("a subquery"), sel.WithClause)
	finder = finder.under(sel.WithClause)
	nodes.Walk(finder.within("its non-recursive term"), sel.Larg)
	nodes.Walk(finder, sel.Rarg)
	return err
}

func errNonRecursiveTerm(name string) error {
	return &Error{Code: CodeInvalidRecursion, Message: fmt.Sprintf("recursive reference to query %q must not appear within its non-recursive term", name)}
}

// cteRefFinder walks a statement for its references to WITH items around it:
// unqualified relation names that no WITH clause inside it takes.
type cteRefFinder struct {
	found  func(name, where string)
	where  string          // the part of a recursive term, if any, that may not refer to its query
	shadow map[string]bool // the names that WITH clauses inside the statement take
	outer  map[string]bool // shadow without the WITH clause of the statement being walked
}

func (f cteRefFinder) within(where string) cteRefFinder {
	if f.where == "" {
		f.where = where
	}
	return f
}

// under returns f for a statement with WITH clause w, which may be nil.
func (f cteRefFinder) under(w *nodes.WithClause) cteRefFinder {
	if w == nil {
		return f
	}
	f.outer = f.shadow
	f.shadow = maps.Clone(f.shadow)
	if f.shadow == nil {
		f.shadow = map[string]bool{}
	}
	for _, cte := range withItems(w) {
		f.shadow[cte.Ctename] = true
	}
	return f
}

// pg: src/backend/parser/parse_cte.c — checkWellFormedRecursionWalker
func (f cteRefFinder) Visit(n nodes.Node) nodes.Visitor {
	switch v := n.(type) {
	case nil:
		return nil
	case *nodes.RangeVar:
		if v.Schemaname == "" && v.Catalogname == "" && !f.shadow[v.Relname] {
			f.found(v.Relname, f.where)
		}
	case *nodes.WithClause:
		// An item of a WITH RECURSIVE sees every name of its list, another
		// item only the names before it.
		items := withItems(v)
		for i, cte := range items {
			visible := items[:i]
			if v.Recursive {
				visible = items
			}
			item := f
			item.shadow = maps.Clone(f.outer)
			if item.shadow == nil {
				item.shadow = map[string]bool{}
			}
			for _, sees := range visible {
				item.shadow[sees.Ctename] = true
			}
			nodes.Walk(item, cte.Ctequery)
		}
		return nil
	case *nodes.SubLink:
		nodes.Walk(f.within("a subquery"), v.Subselect)
		nodes.Walk(f, v.Testexpr)
		return nil
	case *nodes.JoinExpr:
		left, right := f, f
		if v.Jointype == nodes.JOIN_RIGHT || v.Jointype == nodes.JOIN_FULL {
			left = f.within("an outer join")
		}
		if v.Jointype == nodes.JOIN_LEFT || v.Jointype == nodes.JOIN_FULL {
			right = f.within("an outer join")
		}
		nodes.Walk(left, v.Larg)
		nodes.Walk(right, v.Rarg)
		nodes.Walk(f, v.Quals)
		return nil
	case *nodes.SelectStmt:
		f = f.under(v.WithClause)
		left, right := f, f
		switch {
		case v.Op == nodes.SETOP_INTERSECT && v.All:
			left, right = f.within("INTERSECT"), f.within("INTERSECT")
		case v.Op == nodes.SETOP_EXCEPT && v.All:
			left, right = f.within("EXCEPT"), f.within("EXCEPT")
		case v.Op == nodes.SETOP_EXCEPT:
			right = f.within("EXCEPT")
		default:
			return f
		}
		nodes.Walk(f, v.WithClause)
		nodes.Walk(left, v.Larg)
		nodes.Walk(right, v.Rarg)
		nodes.Walk(f, v.SortClause)
		return nil
	case *nodes.InsertStmt:
		return f.under(v.WithClause)
	case *nodes.UpdateStmt:
		return f.under(v.WithClause)
	case *nodes.DeleteStmt:
		return f.under(v.WithClause)
	case *nodes.MergeStmt:
		return f.under(v.WithClause)
	}
	return f
}
