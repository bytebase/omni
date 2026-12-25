package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// analyzeSelectStmt transforms a raw pgparser SelectStmt into an analyzed Query.
//
// pg: src/backend/parser/analyze.c — transformSelectStmt
func (c *Catalog) analyzeSelectStmt(stmt *nodes.SelectStmt) (*Query, error) {
	return c.analyzeSelectStmtWithOptions(stmt, AnalyzeOptions{})
}

func (c *Catalog) analyzeSelectStmtWithOptions(stmt *nodes.SelectStmt, opts AnalyzeOptions) (*Query, error) {
	if stmt == nil {
		return nil, fmt.Errorf("NULL select statement")
	}

	ac := &analyzeCtx{catalog: c, query: &Query{}, opts: opts, systemColumns: true}
	return ac.analyzeSelect(stmt)
}

// analyzeSetOp handles UNION/INTERSECT/EXCEPT.
//
// pg: src/backend/parser/analyze.c — transformSetOperationStmt
func (ac *analyzeCtx) analyzeSetOp(stmt *nodes.SelectStmt) (*Query, error) {
	if ac.query == nil {
		ac.query = &Query{}
	}
	q := ac.query
	ac.setOp = true
	ac.noCTEs = stmt.WithClause == nil && len(q.CTEList) == 0

	// WITH belongs to the set-operation query as a whole and must be visible to
	// each branch while it is analyzed.
	if stmt.WithClause != nil {
		if err := ac.analyzeCTEs(stmt.WithClause); err != nil {
			return nil, err
		}
	}

	lQuery, err := ac.analyzeSubSelectWithOptions(stmt.Larg, false)
	if err != nil {
		return nil, err
	}
	if ac.recursive != nil {
		ac.recursive.Query = lQuery
	}
	rQuery, err := ac.analyzeSubSelectWithOptions(stmt.Rarg, false)
	if err != nil {
		return nil, err
	}

	lOutput := nonJunkTargetEntries(lQuery.TargetList)
	rOutput := nonJunkTargetEntries(rQuery.TargetList)
	if len(lOutput) != len(rOutput) {
		return nil, &Error{
			Code:    CodeSyntaxError,
			Message: fmt.Sprintf("each %s query must have the same number of columns", setOpKeyword(stmt.Op)),
		}
	}

	op := convertSetOpType(stmt.Op)
	keepsAll := op == SetOpUnion && stmt.All

	// Determine common types for each column position.
	// pg: src/backend/parser/analyze.c — transformSetOperationTree
	// For non-UNKNOWN types: verify coercibility but don't modify the branch expr
	// (the deparser shows branches as-is). For UNKNOWN Const: coerce by changing
	// the Const's type, matching PG's coerce_type behavior.
	tlist := make([]*TargetEntry, len(lOutput))
	for i := range lOutput {
		lte := lOutput[i]
		rte := rOutput[i]

		lTypeOID := lte.Expr.exprType()
		rTypeOID := rte.Expr.exprType()

		common, err := ac.catalog.selectCommonType([]AnalyzedExpr{lte.Expr, rte.Expr}, setOpKeyword(stmt.Op))
		if err != nil {
			return nil, err
		}

		if !keepsAll {
			if err := ac.catalog.checkEqualityOp(common); err != nil {
				return nil, err
			}
		}

		// Left branch coercion.
		// pg: src/backend/parser/analyze.c — transformSetOperationTree (coercion loop)
		if lTypeOID != UNKNOWNOID {
			if _, err := ac.catalog.coerceToTargetType(lte.Expr, lTypeOID, common, 'i'); err != nil {
				return nil, err
			}
		} else if _, ok := lte.Expr.(*ConstExpr); ok {
			coerced, err := ac.catalog.coerceToTargetType(lte.Expr, lTypeOID, common, 'i')
			if err != nil {
				return nil, err
			}
			lte.Expr = coerced
		}

		// Right branch coercion.
		if rTypeOID != UNKNOWNOID {
			if _, err := ac.catalog.coerceToTargetType(rte.Expr, rTypeOID, common, 'i'); err != nil {
				return nil, err
			}
		} else if _, ok := rte.Expr.(*ConstExpr); ok {
			coerced, err := ac.catalog.coerceToTargetType(rte.Expr, rTypeOID, common, 'i')
			if err != nil {
				return nil, err
			}
			rte.Expr = coerced
		}

		// Top-level target entry with the common type, standing for column
		// i+1 of both branches. Never shown by the deparser.
		var coll uint32
		if ac.catalog.typeCollation(common) != 0 {
			var conflict bool
			coll, conflict, err = ac.catalog.setOpCollation(lte.Expr, rte.Expr, keepsAll)
			if err != nil {
				return nil, err
			}
			if coll == 0 && !conflict {
				coll = ac.catalog.typeCollation(common)
			}
		}
		tlist[i] = &TargetEntry{
			Expr:    &SetOpColumnExpr{ResNo: int16(i + 1), TypeOID: common, TypeMod: -1, Collation: coll},
			ResNo:   int16(i + 1),
			ResName: lte.ResName,
		}
	}

	q.TargetList = tlist
	q.SetOp = op
	q.AllSetOp = stmt.All
	q.LArg = lQuery
	q.RArg = rQuery
	if err := ac.transformSetOpTail(stmt); err != nil {
		return nil, err
	}
	if stmt.LockingClause != nil && len(stmt.LockingClause.Items) > 0 && ac.strict() {
		return nil, ac.catalog.checkLocking(q)
	}
	return q, nil
}

// setOpCollation merges the collations of a set operation's two input
// columns. An explicit COLLATE wins, and two different explicit ones are an
// error. Of two implicit collations a non-default one beats the default, and
// two different non-default ones conflict: a UNION ALL column then has no
// collation, and the other operations fail. conflict reports that case.
//
// pg: src/backend/parser/analyze.c — transformSetOperationTree (rescolcoll)
// pg: src/backend/parser/parse_collate.c — select_common_collation
func (c *Catalog) setOpCollation(l, r AnalyzedExpr, noneOK bool) (coll uint32, conflict bool, err error) {
	lColl, rColl := l.exprCollation(), r.exprCollation()
	lName, lExplicit := explicitCollation(l)
	rName, rExplicit := explicitCollation(r)
	switch {
	case lExplicit && rExplicit:
		if lName != rName {
			return 0, false, &Error{Code: CodeCollationMismatch, Message: fmt.Sprintf("collation mismatch between explicit collations %q and %q", lName, rName)}
		}
		return lColl, false, nil
	case lExplicit:
		return lColl, false, nil
	case rExplicit:
		return rColl, false, nil
	}
	switch {
	case lColl == rColl || rColl == 0 || rColl == DEFAULT_COLLATION_OID:
		return lColl, false, nil
	case lColl == 0 || lColl == DEFAULT_COLLATION_OID:
		return rColl, false, nil
	case noneOK:
		return 0, true, nil
	}
	return 0, false, &Error{Code: CodeCollationMismatch, Message: fmt.Sprintf("collation mismatch between implicit collations %q and %q", c.collationName(lColl), c.collationName(rColl))}
}

// explicitCollation reports the collation name of an expression whose
// collation comes from a COLLATE clause: the clause itself, or an expression
// whose collation is derived from an input that has it. A column, constant,
// parameter, or subquery result carries no explicit collation.
//
// pg: src/backend/parser/parse_collate.c — assign_collations_walker (COLLATE_EXPLICIT)
func explicitCollation(e AnalyzedExpr) (string, bool) {
	return collationMemo(nil).explicit(e)
}

// collationMemo holds explicitCollation's answer for each expression it has
// visited; a nil one holds none. lacksCollation asks about an expression and
// then about the expressions under it, and without the answers kept it
// walked a chain such as a || b || c ... again at every level.
type collationMemo map[AnalyzedExpr]explicitColl

type explicitColl struct {
	name string
	ok   bool
}

// explicit is explicitCollation, answering from m and keeping its answers
// there when m is not nil.
func (m collationMemo) explicit(e AnalyzedExpr) (string, bool) {
	if r, done := m[e]; done {
		return r.name, r.ok
	}
	name, ok := m.findExplicit(e)
	if m != nil {
		m[e] = explicitColl{name, ok}
	}
	return name, ok
}

func (m collationMemo) findExplicit(e AnalyzedExpr) (string, bool) {
	switch v := e.(type) {
	case *CollateExprQ:
		return v.CollName, true
	case *RelabelExpr:
		return m.explicit(v.Arg)
	case *VarExpr, *ConstExpr, *ParamExpr, *SubLinkExpr, *SetOpColumnExpr:
		return "", false
	}
	coll := e.exprCollation()
	if coll == 0 {
		return "", false
	}
	for _, child := range AnalyzedExprChildren(e) {
		if child.exprCollation() != coll {
			continue
		}
		if name, ok := m.explicit(child); ok {
			return name, true
		}
	}
	return "", false
}

// nonJunkTargetEntry returns output column n of tlist, counting from 1, or
// nil when it has fewer, without listing the others as nonJunkTargetEntries
// does.
func nonJunkTargetEntry(tlist []*TargetEntry, n int) *TargetEntry {
	for _, te := range tlist {
		if te == nil || te.ResJunk {
			continue
		}
		if n--; n == 0 {
			return te
		}
	}
	return nil
}

func nonJunkTargetEntries(tlist []*TargetEntry) []*TargetEntry {
	output := make([]*TargetEntry, 0, len(tlist))
	for _, te := range tlist {
		if te == nil || te.ResJunk {
			continue
		}
		output = append(output, te)
	}
	return output
}

// analyzeSelect analyzes a SELECT in the context made for it.
//
// pg: src/backend/parser/analyze.c — transformSelectStmt, transformValuesClause
func (ac *analyzeCtx) analyzeSelect(stmt *nodes.SelectStmt) (*Query, error) {
	if stmt == nil {
		return nil, fmt.Errorf("NULL select statement")
	}
	if ac.parent != nil && ac.strict() {
		if err := refuseInto(stmt); err != nil {
			return nil, err
		}
	}
	if stmt.Op != nodes.SETOP_NONE {
		return ac.analyzeSetOp(stmt)
	}
	q := ac.query
	if stmt.WithClause != nil {
		if err := ac.analyzeCTEs(stmt.WithClause); err != nil {
			return nil, err
		}
	}
	ac.nameWindows(stmt.WindowClause)
	if stmt.FromClause != nil {
		for _, item := range stmt.FromClause.Items {
			if err := ac.addFromItem(item); err != nil {
				return nil, err
			}
		}
	}
	if stmt.ValuesLists != nil {
		if stmt.LockingClause != nil && len(stmt.LockingClause.Items) > 0 && ac.strict() {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: "FOR UPDATE/SHARE cannot be applied to VALUES"}
		}
		if err := ac.transformValuesClause(stmt.ValuesLists); err != nil {
			return nil, err
		}
	}

	if stmt.TargetList != nil {
		err := ac.in(clauseSelect, func() error {
			for _, item := range stmt.TargetList.Items {
				rt, ok := item.(*nodes.ResTarget)
				if !ok {
					continue
				}
				entries, err := ac.transformTargetEntry(rt, len(q.TargetList))
				if err != nil {
					return err
				}
				q.TargetList = append(q.TargetList, entries...)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	where, err := ac.transformCondition(stmt.WhereClause, clauseWhere, "WHERE")
	if err != nil {
		return nil, err
	}
	if where != nil {
		if q.JoinTree == nil {
			q.JoinTree = &JoinTree{}
		}
		q.JoinTree.Quals = where
	}
	if q.HavingQual, err = ac.transformCondition(stmt.HavingClause, clauseHaving, "HAVING"); err != nil {
		return nil, err
	}
	if q.SortClause, err = ac.transformSortClause(stmt.SortClause, clauseOrderBy); err != nil {
		return nil, err
	}
	if err := ac.transformGroupClause(stmt.GroupClause, stmt.GroupDistinct); err != nil {
		return nil, err
	}
	if err := ac.transformDistinctClause(stmt.DistinctClause); err != nil {
		return nil, err
	}
	if err := ac.transformLimits(stmt); err != nil {
		return nil, err
	}
	if err := ac.defineWindows(); err != nil {
		return nil, err
	}

	// A set operation's other arm, or the column an INSERT sets, may give a
	// column of no type one.
	if !ac.insertSource && (ac.parent == nil || !ac.parent.setOp) {
		resolveUnknownTargets(q.TargetList)
	}
	if err := ac.transformLocking(stmt.LockingClause); err != nil {
		return nil, err
	}
	if err := ac.checkGrouping(); err != nil {
		return nil, err
	}
	orderTargetList(q)
	return q, nil
}

// transformDistinctClause analyzes SELECT DISTINCT, written in the parse tree
// as one nil item, or DISTINCT ON.
//
// pg: src/backend/parser/parse_clause.c — transformDistinctClause, transformDistinctOnClause
func (ac *analyzeCtx) transformDistinctClause(list *nodes.List) error {
	if list == nil {
		return nil
	}
	q := ac.query
	q.Distinct = true
	if !slices.ContainsFunc(list.Items, func(n nodes.Node) bool { return n != nil }) {
		if !ac.strict() {
			return nil
		}
		for _, te := range q.TargetList {
			if te.ResJunk && slices.ContainsFunc(q.SortClause, func(sgc *SortGroupClause) bool { return sgc.TLESortGroupRef == te.ResSortGroupRef }) {
				return &Error{Code: CodeInvalidColumnReference, Message: "for SELECT DISTINCT, ORDER BY expressions must appear in select list"}
			}
			if te.ResJunk {
				continue
			}
			if err := ac.catalog.checkEqualityOp(te.Expr.exprType()); err != nil {
				return err
			}
		}
		return nil
	}

	distinctRefs := make(map[uint32]bool)
	for _, item := range list.Items {
		if item == nil {
			continue
		}
		tle, err := ac.findTargetEntry(item, clauseDistinctOn)
		if err != nil {
			return err
		}
		if err := ac.catalog.checkEqualityOp(tle.Expr.exprType()); err != nil {
			return err
		}
		c := ac.groupRef(tle)
		distinctRefs[c.TLESortGroupRef] = true
		q.DistinctOn = append(q.DistinctOn, c)
	}
	matched := make(map[uint32]bool)
	for _, sc := range q.SortClause {
		if len(matched) == len(distinctRefs) {
			break
		}
		if !distinctRefs[sc.TLESortGroupRef] {
			return &Error{Code: CodeInvalidColumnReference, Message: "SELECT DISTINCT ON expressions must match initial ORDER BY expressions"}
		}
		matched[sc.TLESortGroupRef] = true
	}
	return nil
}

// orderTargetList puts a query's output columns before the junk entries its
// ORDER BY, GROUP BY, and window clauses added, and numbers every entry by
// its position. A window's PARTITION BY and ORDER BY entries are added while
// the target list is being transformed; PostgreSQL adds them only after it,
// so an output column's position, which a Var of the query's output uses
// as AttNum, is its index in TargetList. Clauses refer to entries by
// TLESortGroupRef, which moving an entry keeps.
//
// pg: src/backend/parser/analyze.c — transformSelectStmt
// (transformWindowDefinitions after transformTargetList)
func orderTargetList(q *Query) {
	ordered := make([]*TargetEntry, 0, len(q.TargetList))
	for _, junk := range []bool{false, true} {
		for _, te := range q.TargetList {
			if te.ResJunk == junk {
				ordered = append(ordered, te)
			}
		}
	}
	for i, te := range ordered {
		te.ResNo = int16(i + 1)
	}
	q.TargetList = ordered
}

// analyzeCtx holds state during query analysis.
type analyzeCtx struct {
	catalog             *Catalog
	query               *Query
	parent              *analyzeCtx  // for correlated subqueries
	disallowParentCols  bool         // true for non-LATERAL FROM subqueries that may see CTEs but not outer columns
	clause              *queryClause // the clause being analyzed, or nil for an expression on its own
	srfs                int          // the set-returning calls analyzed so far
	domainConstraint    bool         // true when analyzing a domain CHECK constraint
	domainBaseTypeOID   uint32       // base type OID for domain VALUE keyword
	domainBaseTypMod    int32        // base type modifier for domain VALUE keyword
	domainBaseCollation uint32       // base type collation for domain VALUE keyword
	opts                AnalyzeOptions
	scope               []JoinNode         // when not nil, the only FROM items an expression sees: a join's two inputs in its ON condition, or what see chose
	scopeVisible        map[int]bool       // the range table entries of scope, built by sees when first asked
	windowDefs          []*nodes.WindowDef // the definitions of the query's WindowClause
	recursive           *CommonTableExprQ  // the recursive WITH item whose UNION this context analyzes

	// The analyzer nests each arm of a left-deep UNION one level inside the
	// next, and the level of a set operation has no range table, nor CTEs
	// unless it has a WITH clause. A lookup that went through every level,
	// for a CTE or for an outer column, made a long UNION take quadratic
	// time and memory, so each level keeps where those lookups go on,
	// passing over the levels of set operations that cannot answer them.
	// systemColumns lets a table's system columns (ctid, xmin, ...) resolve:
	// a query's FROM items have them, while an expression analyzed on its
	// own, for an index, a CHECK constraint or a generated column, refuses
	// them as it did before, rather than learn each place PostgreSQL allows
	// one (tableoid in a CHECK).
	systemColumns bool

	setOp        bool        // the level of a set operation
	insertSource bool        // the query an INSERT takes its rows from
	noCTEs       bool        // the level of a set operation with no WITH clause
	cteParent    *analyzeCtx // the level lookupCTE searches after this one
	cteParentUp  int         // how many levels up cteParent is
	outerCols    *analyzeCtx // the level findColumnRef searches for a column this one lacks, or nil
	outerColsUp  int         // how many levels up outerCols is
}

// subContext returns the context of a query nested in ac. A query in FROM
// that is not LATERAL passes ac over in its search for outer columns.
func (ac *analyzeCtx) subContext(disallowParentCols bool) *analyzeCtx {
	sub := &analyzeCtx{
		catalog:            ac.catalog,
		query:              &Query{},
		parent:             ac,
		disallowParentCols: disallowParentCols,
		opts:               ac.opts,
		cteParent:          ac,
		cteParentUp:        1,
		systemColumns:      true,
	}
	if ac.noCTEs {
		sub.cteParent, sub.cteParentUp = ac.cteParent, 1+ac.cteParentUp
	}
	cols, up := ac, 1
	if disallowParentCols {
		cols, up = ac.parent, 2
	}
	if cols != nil && cols.setOp {
		// A column lookup finds nothing at a set operation's level and goes
		// on to the level that one searches next.
		cols, up = cols.outerCols, up+cols.outerColsUp
	}
	sub.outerCols, sub.outerColsUp = cols, up
	return sub
}

// resolveUnknownTargets makes each output column of no type text.
//
// pg: src/backend/parser/parse_target.c — resolveTargetListUnknowns
func resolveUnknownTargets(list []*TargetEntry) {
	for _, te := range list {
		if te.ResJunk || te.Expr.exprType() != UNKNOWNOID {
			continue
		}
		switch v := te.Expr.(type) {
		case *ConstExpr:
			v.TypeOID = TEXTOID
		case *ParamExpr:
			v.ParamType = TEXTOID
		}
	}
}

// addFromItem analyzes an item of the query's FROM clause and adds it.
//
// pg: src/backend/parser/parse_clause.c — transformFromClause
func (ac *analyzeCtx) addFromItem(n nodes.Node) error {
	jn, err := ac.transformFromClauseItem(n)
	if err != nil {
		return err
	}
	if ac.query.JoinTree == nil {
		ac.query.JoinTree = &JoinTree{}
	}
	from := &ac.query.JoinTree.FromList
	if err := ac.checkFromConflicts(append(ac.ruleRows(), *from...), []JoinNode{jn}); err != nil {
		return err
	}
	*from = append(*from, jn)
	return nil
}

// transformFromClauseItem processes a FROM clause item.
//
// pg: src/backend/parser/parse_clause.c — transformFromClauseItem
func (ac *analyzeCtx) transformFromClauseItem(n nodes.Node) (JoinNode, error) {
	switch v := n.(type) {
	case *nodes.RangeVar:
		return ac.transformRangeVar(v)
	case *nodes.JoinExpr:
		return ac.transformJoinExpr(v)
	case *nodes.RangeSubselect:
		return ac.transformRangeSubselect(v)
	case *nodes.RangeFunction:
		return ac.transformRangeFunction(v)
	case *nodes.RangeTableFunc:
		return ac.transformRangeTableFunc(v)
	case *nodes.RangeTableSample:
		return ac.transformRangeTableSampleItem(v)
	case *nodes.JsonTable:
		return ac.transformJsonTable(v)
	default:
		return nil, fmt.Errorf("unsupported FROM clause item: %T", n)
	}
}

// exposedFromEntry tracks one exposed FROM table/alias name together with
// relation identity so distinct unaliased relations from different schemas
// (e.g. s1.t, s2.t) do not trigger a false duplicate-alias error.
type exposedFromEntry struct {
	name         string
	relOID       uint32
	unaliasedRel bool
}

// collectExposedNames appends the exposed FROM table/alias names of jn.
//
// pg: src/backend/parser/parse_relation.c — checkNameSpaceConflicts
func (ac *analyzeCtx) collectExposedNames(jn JoinNode, dst []exposedFromEntry) []exposedFromEntry {
	switch v := jn.(type) {
	case *RangeTableRef:
		if v.RTIndex < 0 || v.RTIndex >= len(ac.query.RangeTable) {
			return dst
		}
		rte := ac.query.RangeTable[v.RTIndex]
		// Unaliased subqueries do not expose a conflicting table name.
		if rte.Kind == RTESubquery && rte.Alias == "" {
			return dst
		}
		if rte.ERef != "" {
			return append(dst, exposedFromEntry{
				name:         rte.ERef,
				relOID:       rte.RelOID,
				unaliasedRel: rte.Kind == RTERelation && rte.Alias == "",
			})
		}
		return dst
	case *JoinExprNode:
		if v.RTIndex >= 0 && v.RTIndex < len(ac.query.RangeTable) {
			rte := ac.query.RangeTable[v.RTIndex]
			if rte.Alias != "" {
				return append(dst, exposedFromEntry{name: rte.Alias})
			}
			if rte.JoinUsingAlias != "" {
				dst = append(dst, exposedFromEntry{name: rte.JoinUsingAlias})
			}
		}
		dst = ac.collectExposedNames(v.Left, dst)
		return ac.collectExposedNames(v.Right, dst)
	}
	return dst
}

// checkFromConflicts verifies that no conflicting exposed table/alias name
// appears in both left and right FROM namespaces. Two unaliased relations with
// the same local name from different schemas (distinct RelOIDs) are permitted.
//
// pg: src/backend/parser/parse_relation.c — checkNameSpaceConflicts
func (ac *analyzeCtx) checkFromConflicts(left, right []JoinNode) error {
	var leftEntries []exposedFromEntry
	for _, jn := range left {
		leftEntries = ac.collectExposedNames(jn, leftEntries)
	}
	if len(leftEntries) == 0 {
		return nil
	}
	var rightEntries []exposedFromEntry
	for _, jn := range right {
		rightEntries = ac.collectExposedNames(jn, rightEntries)
	}
	for _, re := range rightEntries {
		for _, le := range leftEntries {
			if le.name != re.name {
				continue
			}
			if le.unaliasedRel && re.unaliasedRel && le.relOID != 0 && re.relOID != 0 && le.relOID != re.relOID {
				continue
			}
			return &Error{
				Code:    CodeDuplicateAlias,
				Message: fmt.Sprintf("table name %q specified more than once", re.name),
			}
		}
	}
	return nil
}

// transformRangeVar processes a table reference in FROM.
//
// pg: src/backend/parser/parse_clause.c — transformTableEntry
func (ac *analyzeCtx) transformRangeVar(rv *nodes.RangeVar) (JoinNode, error) {
	// Check if this is a CTE reference before looking up tables.
	// pg: src/backend/parser/parse_clause.c — getRTEForSpecialRelationTypes
	if rv.Schemaname == "" {
		if cte, idx, up := ac.lookupCTE(rv.Relname); cte != nil {
			return ac.transformCTERef(cte, idx, up, rv.Alias)
		}
	}

	rel, err := ac.openTable(rv)
	if err != nil {
		return nil, err
	}
	return ac.addTable(rel, rv)
}

// openTable finds the relation a FROM item or a statement's target names, as
// parserOpenTable opens it: a schema that does not exist leaves the relation
// not found (42P01), and a composite type is not a relation to open (42809).
//
// pg: src/backend/parser/parse_relation.c — parserOpenTable
// pg: src/backend/access/table/table.c — table_openrv_extended (validate_relation_kind)
func (ac *analyzeCtx) openTable(rv *nodes.RangeVar) (*Relation, error) {
	rel, err := ac.catalog.readRangeVar(rv)
	if err != nil {
		var e *Error
		if rv.Schemaname != "" && errors.As(err, &e) && e.Code == CodeUndefinedSchema {
			return nil, &Error{Code: CodeUndefinedTable, Message: fmt.Sprintf("relation \"%s.%s\" does not exist", rv.Schemaname, rv.Relname)}
		}
		return nil, err
	}
	if rel.RelKind == 'c' && ac.strict() {
		return nil, &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot open relation %q", rel.Name)}
	}
	return rel, nil
}

// addTable enters the relation rv names in the range table.
//
// pg: src/backend/parser/parse_relation.c — addRangeTableEntry
func (ac *analyzeCtx) addTable(rel *Relation, rv *nodes.RangeVar) (*RangeTableRef, error) {
	alias := ""
	if rv.Alias != nil {
		alias = rv.Alias.Aliasname
	}

	eref := rv.Relname
	if alias != "" {
		eref = alias
	}

	// A hidden column is not among the entry's columns, so * and a join
	// leave it out; systemColumnVar resolves its name.
	columns := rel.Columns[:visibleColumns(rel)]
	colNames := make([]string, len(columns))
	colTypes := make([]uint32, len(columns))
	colTypMods := make([]int32, len(columns))
	colCollations := make([]uint32, len(columns))
	for i, col := range columns {
		colNames[i] = col.Name
		colTypes[i] = col.TypeOID
		colTypMods[i] = col.TypeMod
		colCollations[i] = col.Collation
	}
	aliasColumns, err := applyColumnAliases(rv.Alias, eref, colNames)
	if err != nil {
		return nil, err
	}

	rtIdx := len(ac.query.RangeTable)
	rte := &RangeTableEntry{
		Kind:          RTERelation,
		drops:         len(rel.droppedAttNums),
		RelOID:        rel.OID,
		RelName:       rv.Relname,
		SchemaName:    rv.Schemaname,
		Only:          !rv.Inh,
		Alias:         alias,
		ERef:          eref,
		ColNames:      colNames,
		ColTypes:      colTypes,
		ColTypMods:    colTypMods,
		ColCollations: colCollations,
		aliasColumns:  aliasColumns,
	}
	ac.query.RangeTable = append(ac.query.RangeTable, rte)

	return &RangeTableRef{RTIndex: rtIdx}, nil
}

// lookupCTE returns the WITH item a relation name refers to, with its place
// in the list that holds it, or nil.
func (ac *analyzeCtx) lookupCTE(name string) (cte *CommonTableExprQ, idx, levelsUp int) {
	up := 0
	for ctx := ac; ctx != nil; up, ctx = up+ctx.cteParentUp, ctx.cteParent {
		for i := len(ctx.query.CTEList) - 1; i >= 0; i-- {
			if cte := ctx.query.CTEList[i]; cte.Name == name {
				return cte, i, up
			}
		}
	}
	return nil, 0, 0
}

// transformJoinExpr processes a JOIN expression.
//
// The join's output columns are its USING columns, merged, followed by the
// remaining columns of the left input and then of the right. A natural join
// is a USING join over the column names both inputs have.
//
// pg: src/backend/parser/parse_clause.c — transformFromClauseItem (JoinExpr)
func (ac *analyzeCtx) transformJoinExpr(je *nodes.JoinExpr) (JoinNode, error) {
	left, err := ac.transformFromClauseItem(je.Larg)
	if err != nil {
		return nil, err
	}
	// The right side of a FULL or RIGHT join, LATERAL as it may be, cannot
	// refer to the left side's items.
	// pg: src/backend/parser/parse_clause.c — transformFromClauseItem (lateral_ok)
	var refused []int
	if je.Jointype == nodes.JOIN_FULL || je.Jointype == nodes.JOIN_RIGHT {
		// The left side's own entry comes first; a join's columns hide the
		// columns of the entries below it.
		// pg: src/backend/parser/parse_clause.c — setNamespaceColumnVisibility
		for k, i := range joinNodeRTEs(left) {
			if rte := ac.query.RangeTable[i]; !rte.hidden {
				rte.hidden = true
				rte.underHiddenJoin = k > 0
				refused = append(refused, i)
			}
		}
	}
	right, err := ac.transformFromClauseItem(je.Rarg)
	for _, i := range refused {
		ac.query.RangeTable[i].hidden = false
		ac.query.RangeTable[i].underHiddenJoin = false
	}
	if err != nil {
		return nil, err
	}
	// pg: src/backend/parser/parse_clause.c — transformFromClauseItem (checkNameSpaceConflicts)
	if err := ac.checkFromConflicts([]JoinNode{left}, []JoinNode{right}); err != nil {
		return nil, err
	}
	if je.JoinUsing != nil && je.JoinUsing.Aliasname != "" {
		exposed := ac.collectExposedNames(left, ac.collectExposedNames(right, nil))
		for _, e := range exposed {
			if e.name == je.JoinUsing.Aliasname {
				return nil, &Error{
					Code:    CodeDuplicateAlias,
					Message: fmt.Sprintf("table name %q specified more than once", je.JoinUsing.Aliasname),
				}
			}
		}
	}

	jt := convertJoinType(je.Jointype)
	lRT, rRT := joinNodeRTIndex(left), joinNodeRTIndex(right)
	lNames := ac.query.RangeTable[lRT].ColNames
	rNames := ac.query.RangeTable[rRT].ColNames

	var usingClause []string
	if je.IsNatural {
		for _, idx := range append(joinNodeBaseRTEs(left), joinNodeBaseRTEs(right)...) {
			if rte := ac.query.RangeTable[idx]; rte.UnknownColumns {
				return nil, &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot match the NATURAL JOIN columns of function %q, whose columns are unknown", rte.ERef)}
			}
		}
		for _, name := range lNames {
			if slices.Contains(rNames, name) {
				usingClause = append(usingClause, name)
			}
		}
	} else if je.UsingClause != nil {
		for _, item := range je.UsingClause.Items {
			if s, ok := item.(*nodes.String); ok {
				usingClause = append(usingClause, s.Str)
			}
		}
	}

	// Under OpaqueUnknownFunctions, a USING name that a function with
	// unknown columns could have names one of its columns.
	if ac.opts.OpaqueUnknownFunctions && !je.IsNatural {
		for _, name := range usingClause {
			if !slices.Contains(lNames, name) {
				ac.addUnknownColumnIn(left, name, left, right)
			}
			if !slices.Contains(rNames, name) {
				ac.addUnknownColumnIn(right, name, left, right)
			}
			lNames, rNames = ac.query.RangeTable[lRT].ColNames, ac.query.RangeTable[rRT].ColNames
		}
	}

	// Each USING column compares the two inputs' columns of that name and
	// is output once, merged.
	var quals AnalyzedExpr
	var conds, merged []AnalyzedExpr
	lUsed := make([]bool, len(lNames))
	rUsed := make([]bool, len(rNames))
	for i, name := range usingClause {
		if slices.Contains(usingClause[:i], name) {
			return nil, &Error{Code: CodeDuplicateColumn, Message: fmt.Sprintf("column name %q appears more than once in USING clause", name)}
		}
		lIdx, err := usingColumnIndex(lNames, name, "left")
		if err != nil {
			return nil, err
		}
		rIdx, err := usingColumnIndex(rNames, name, "right")
		if err != nil {
			return nil, err
		}
		lUsed[lIdx], rUsed[rIdx] = true, true
		lVar, rVar := ac.nsColumnVar(lRT, lIdx), ac.nsColumnVar(rRT, rIdx)
		cond, err := ac.usingCondition(lVar, rVar)
		if err != nil {
			return nil, err
		}
		conds = append(conds, cond)
		col, err := ac.mergedJoinColumn(jt, lVar, rVar)
		if err != nil {
			return nil, err
		}
		merged = append(merged, col)
	}
	switch {
	case len(conds) == 1:
		quals = conds[0]
	case len(conds) > 1:
		quals = &BoolExprQ{Op: BoolAnd, Args: conds}
	case je.Quals != nil:
		// The ON condition sees the columns of the join's two inputs.
		// pg: src/backend/parser/parse_clause.c — transformJoinOnClause
		outer, outerVisible := ac.scope, ac.scopeVisible
		ac.scope, ac.scopeVisible = []JoinNode{left, right}, nil
		quals, err = ac.transformCondition(je.Quals, clauseJoin, "JOIN/ON")
		ac.scope, ac.scopeVisible = outer, outerVisible
		if err != nil {
			return nil, err
		}
	}

	rtIdx := len(ac.query.RangeTable)
	joinAlias := ""
	if je.Alias != nil {
		joinAlias = je.Alias.Aliasname
	}
	rte := &RangeTableEntry{Kind: RTEJoin, JoinType: jt, Alias: joinAlias, ERef: joinAlias, joinMergedCols: len(usingClause)}
	if je.JoinUsing != nil {
		rte.JoinUsingAlias = je.JoinUsing.Aliasname
	}
	addColumn := func(name string, alias AnalyzedExpr) {
		rte.ColNames = append(rte.ColNames, name)
		rte.ColTypes = append(rte.ColTypes, alias.exprType())
		rte.ColTypMods = append(rte.ColTypMods, alias.exprTypMod())
		rte.ColCollations = append(rte.ColCollations, alias.exprCollation())
		rte.JoinAliasVars = append(rte.JoinAliasVars, alias)
	}
	for i, name := range usingClause {
		addColumn(name, merged[i])
	}
	// pg: src/backend/parser/parse_clause.c — extractRemainingColumns
	for i, name := range lNames {
		if !lUsed[i] {
			addColumn(name, ac.nsColumnVar(lRT, i))
		}
	}
	for i, name := range rNames {
		if !rUsed[i] {
			addColumn(name, ac.nsColumnVar(rRT, i))
		}
	}
	if je.Alias != nil && je.Alias.Colnames != nil {
		aliasCols, err := applyColumnAliases(je.Alias, joinAlias, rte.ColNames)
		if err != nil {
			return nil, err
		}
		rte.aliasColumns = aliasCols
	}
	ac.query.RangeTable = append(ac.query.RangeTable, rte)
	// pg: src/backend/parser/parse_clause.c — transformFromClauseItem (j->alias hides the contained RTEs)
	if je.Alias != nil {
		for _, i := range appendJoinNodeRTEs(joinNodeRTEs(left), right) {
			ac.query.RangeTable[i].concealed = true
		}
	}

	return &JoinExprNode{
		JoinType:    jt,
		Left:        left,
		Right:       right,
		Quals:       quals,
		UsingClause: usingClause,
		RTIndex:     rtIdx,
	}, nil
}

// usingColumnIndex finds the one column of a join input named in USING.
//
// pg: src/backend/parser/parse_clause.c — transformFromClauseItem (USING)
func usingColumnIndex(names []string, name, side string) (int, error) {
	idx := -1
	for i, n := range names {
		if n != name {
			continue
		}
		if idx >= 0 {
			return -1, &Error{Code: CodeAmbiguousColumn, Message: fmt.Sprintf("common column name %q appears more than once in %s table", name, side)}
		}
		idx = i
	}
	if idx < 0 {
		return -1, &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q specified in USING clause does not exist in %s table", name, side)}
	}
	return idx, nil
}

// usingCondition builds the condition l = r of a USING column, resolving =
// as an operator expression does.
//
// pg: src/backend/parser/parse_clause.c — transformJoinUsingClause
func (ac *analyzeCtx) usingCondition(l, r *VarExpr) (AnalyzedExpr, error) {
	op, lType, rType, err := ac.catalog.resolveOperator(opRef{name: "="}, l.TypeOID, r.TypeOID, false)
	if err != nil {
		return nil, err
	}
	if !ac.catalog.operatorMayReturn(op, BOOLOID) {
		return nil, &Error{Code: CodeDatatypeMismatch, Message: fmt.Sprintf("argument of JOIN/USING must be type boolean, not type %s", ac.catalog.formatType(op.Result, -1))}
	}
	var left, right AnalyzedExpr = l, r
	if lType != l.TypeOID {
		if left, err = ac.coerceToTargetType(l, l.TypeOID, lType, 'i', 'i'); err != nil {
			return nil, err
		}
	}
	if rType != r.TypeOID {
		if right, err = ac.coerceToTargetType(r, r.TypeOID, rType, 'i', 'i'); err != nil {
			return nil, err
		}
	}
	return &OpExpr{OpOID: op.OID, OpName: op.Name, ResultType: op.Result, Left: left, Right: right}, nil
}

// mergedJoinColumn is the value a USING column has in the join's output.
// Both inputs are coerced to their common type; an inner join takes an input
// that needed no coercion, preferring the left, a LEFT or RIGHT JOIN takes
// the left or right input, and a FULL JOIN takes COALESCE of both.
//
// pg: src/backend/parser/parse_clause.c — buildMergedJoinVar
func (ac *analyzeCtx) mergedJoinColumn(jt JoinType, l, r *VarExpr) (AnalyzedExpr, error) {
	common, err := ac.catalog.selectCommonType([]AnalyzedExpr{l, r}, "JOIN/USING")
	if err != nil {
		return nil, err
	}
	// pg: src/backend/parser/parse_coerce.c — select_common_typmod
	typmod := int32(-1)
	if l.TypeOID == common && r.TypeOID == common && l.TypeMod == r.TypeMod {
		typmod = l.TypeMod
	}
	toCommon := func(v *VarExpr) (AnalyzedExpr, error) {
		switch {
		case v.TypeOID != common:
			return ac.coerceToTargetType(v, v.TypeOID, common, 'i', 'i')
		case v.TypeMod != typmod:
			return &RelabelExpr{Arg: v, ResultType: common, TypeMod: typmod, Collation: v.Collation, Format: 'i'}, nil
		}
		return v, nil
	}
	lNode, err := toCommon(l)
	if err != nil {
		return nil, err
	}
	rNode, err := toCommon(r)
	if err != nil {
		return nil, err
	}
	switch jt {
	case JoinLeft:
		return lNode, nil
	case JoinRight:
		return rNode, nil
	case JoinFull:
		return &CoalesceExprQ{Args: []AnalyzedExpr{lNode, rNode}, ResultType: common, Collation: resolveCollation(lNode, rNode)}, nil
	}
	if _, ok := lNode.(*VarExpr); !ok {
		if _, ok := rNode.(*VarExpr); ok {
			return rNode, nil
		}
	}
	return lNode, nil
}

// joinNodeRTIndex returns the range table entry of a FROM item.
func joinNodeRTIndex(jn JoinNode) int {
	switch v := jn.(type) {
	case *RangeTableRef:
		return v.RTIndex
	case *JoinExprNode:
		return v.RTIndex
	}
	return -1
}

// nsColumnVar is the Var a reference to column colIdx of range table entry
// rtIdx analyzes to. A join column equal to a column of one of its inputs is
// that input's Var, so only a column a FULL JOIN USING merges references the
// join's own entry.
//
// pg: src/backend/parser/parse_clause.c — transformFromClauseItem (res_nscolumns)
func (ac *analyzeCtx) nsColumnVar(rtIdx, colIdx int) *VarExpr {
	rte := ac.query.RangeTable[rtIdx]
	if rte.Kind == RTEJoin && rte.Alias == "" && colIdx < len(rte.JoinAliasVars) {
		if v, ok := rte.JoinAliasVars[colIdx].(*VarExpr); ok {
			cp := *v
			return &cp
		}
	}
	return makeRTEColumnVar(rtIdx, rte, colIdx)
}

// transformRangeSubselect processes a subquery in FROM.
//
// pg: src/backend/parser/parse_clause.c — transformRangeSubselect
func (ac *analyzeCtx) transformRangeSubselect(rs *nodes.RangeSubselect) (JoinNode, error) {
	sub, ok := rs.Subquery.(*nodes.SelectStmt)
	if !ok {
		return nil, fmt.Errorf("subquery in FROM is not a SELECT")
	}

	// LATERAL subqueries can reference columns from preceding FROM items.
	// pg: src/backend/parser/parse_clause.c — transformRangeSubselect
	var subQuery *Query
	err := ac.in(clauseFromSubquery, func() (err error) {
		subQuery, err = ac.analyzeSubSelectWithOptions(sub, !rs.Lateral)
		return err
	})
	if err != nil {
		return nil, err
	}

	alias := ""
	if rs.Alias != nil {
		alias = rs.Alias.Aliasname
	}
	// Keep unaliased subqueries out of qualified lookup; ruleutils assigns
	// synthetic "unnamed_subquery" aliases at deparse time.
	eref := alias

	outputTargetList := nonJunkTargetEntries(subQuery.TargetList)
	colNames := make([]string, len(outputTargetList))
	colTypes := make([]uint32, len(outputTargetList))
	colTypMods := make([]int32, len(outputTargetList))
	colCollations := make([]uint32, len(outputTargetList))
	for i, te := range outputTargetList {
		colNames[i] = te.ResName
		colTypes[i] = te.Expr.exprType()
		colTypMods[i] = -1 // typmod lost through subquery
		colCollations[i] = te.Expr.exprCollation()
	}
	aliasColumns, err := applyColumnAliases(rs.Alias, eref, colNames)
	if err != nil {
		return nil, err
	}

	rtIdx := len(ac.query.RangeTable)
	rte := &RangeTableEntry{
		Kind:          RTESubquery,
		Alias:         alias,
		ERef:          eref,
		ColNames:      colNames,
		ColTypes:      colTypes,
		ColTypMods:    colTypMods,
		ColCollations: colCollations,
		Subquery:      subQuery,
		Lateral:       rs.Lateral,
		aliasColumns:  aliasColumns,
	}
	ac.query.RangeTable = append(ac.query.RangeTable, rte)

	return &RangeTableRef{RTIndex: rtIdx}, nil
}

// transformValuesClause analyzes a VALUES list as the query's only FROM item,
// whose columns column1, column2, ... take each column's common type, and
// makes the target list read them.
//
// pg: src/backend/parser/analyze.c — transformValuesClause
func (ac *analyzeCtx) transformValuesClause(lists *nodes.List) error {
	var rows [][]AnalyzedExpr
	for _, item := range lists.Items {
		list, ok := item.(*nodes.List)
		if !ok {
			return fmt.Errorf("VALUES row is not a list")
		}
		var row []AnalyzedExpr
		err := ac.in(clauseValues, func() (err error) {
			row, err = ac.transformExprList(list.Items)
			return err
		})
		if err != nil {
			return err
		}
		if len(rows) > 0 && len(row) != len(rows[0]) {
			return &Error{Code: CodeSyntaxError, Message: "VALUES lists must all be the same length"}
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return fmt.Errorf("VALUES has no rows")
	}

	n := len(rows[0])
	rte := &RangeTableEntry{
		Kind:          RTEValues,
		ERef:          "*VALUES*",
		ColNames:      make([]string, n),
		ColTypes:      make([]uint32, n),
		ColTypMods:    make([]int32, n),
		ColCollations: make([]uint32, n),
		ValuesLists:   rows,
	}
	column := make([]AnalyzedExpr, len(rows))
	for i := range n {
		for r := range rows {
			column[r] = rows[r][i]
		}
		common, err := ac.catalog.selectCommonType(column, "VALUES")
		if err != nil {
			return err
		}
		// As for a set operation, an unknown literal takes the common type
		// and other inputs are left as written, which is how they print.
		typmod := column[0].exprTypMod()
		for r, expr := range column {
			src := expr.exprType()
			if src != common || expr.exprTypMod() != typmod {
				typmod = -1
			}
			coerced, err := ac.coerceToTargetType(expr, src, common, 'i', 'i')
			if err != nil {
				return err
			}
			if src == UNKNOWNOID {
				rows[r][i] = coerced
			}
		}
		var coll uint32
		if ac.catalog.typeCollation(common) != 0 {
			win, conflict := rows[0][i], false
			coll = win.exprCollation()
			for r := 1; r < len(rows) && !conflict; r++ {
				coll, conflict, err = ac.catalog.setOpCollation(win, rows[r][i], true)
				if err != nil {
					return err
				}
				if coll != win.exprCollation() {
					win = rows[r][i]
				}
			}
			if coll == 0 && !conflict {
				coll = ac.catalog.typeCollation(common)
			}
		}
		rte.ColNames[i] = fmt.Sprintf("column%d", i+1)
		rte.ColTypes[i] = common
		rte.ColTypMods[i] = typmod
		rte.ColCollations[i] = coll
	}

	q := ac.query
	rtIdx := len(q.RangeTable)
	q.RangeTable = append(q.RangeTable, rte)
	q.JoinTree = &JoinTree{FromList: []JoinNode{&RangeTableRef{RTIndex: rtIdx}}}
	for i := range n {
		q.TargetList = append(q.TargetList, &TargetEntry{
			Expr:    makeRTEColumnVar(rtIdx, rte, i),
			ResNo:   int16(i + 1),
			ResName: rte.ColNames[i],
		})
	}
	return nil
}

// applyColumnAliases renames the first columns of a FROM item to the names
// its alias lists and returns how many it named. A list longer than the
// item's columns is an error.
//
// pg: src/backend/parser/parse_relation.c — buildRelationAliases
func applyColumnAliases(alias *nodes.Alias, eref string, colNames []string) (int, error) {
	if alias == nil || alias.Colnames == nil {
		return 0, nil
	}
	n := len(alias.Colnames.Items)
	if n > len(colNames) {
		return 0, &Error{Code: CodeInvalidColumnReference, Message: fmt.Sprintf("table %q has %d columns available but %d columns specified", eref, len(colNames), n)}
	}
	for i, item := range alias.Colnames.Items {
		colNames[i] = stringVal(item)
	}
	return n, nil
}

// transformRangeFunction processes a function call in FROM clause.
//
// pg: src/backend/parser/parse_clause.c — transformRangeFunction
func (ac *analyzeCtx) transformRangeFunction(rf *nodes.RangeFunction) (JoinNode, error) {
	if rf.Functions == nil || len(rf.Functions.Items) == 0 {
		return nil, fmt.Errorf("empty function list in RangeFunction")
	}

	// Each item in Functions is a List of {funcexpr, coldeflist}.
	var funcExprs []AnalyzedExpr
	var funcNames []string
	var funcColdefLists []*nodes.List
	for _, item := range rf.Functions.Items {
		funcItem, ok := item.(*nodes.List)
		if !ok || len(funcItem.Items) < 1 {
			return nil, fmt.Errorf("invalid function list item in RangeFunction")
		}

		fexpr := funcItem.Items[0]
		if fc, ok := fexpr.(*nodes.FuncCall); ok && isMultiArgUnnest(fc) {
			for _, arg := range fc.Args.Items {
				unnestCall := *fc
				unnestCall.Args = &nodes.List{Items: []nodes.Node{arg}}
				analyzed, err := ac.transformFromCall(&unnestCall)
				if err != nil {
					return nil, err
				}
				funcExprs = append(funcExprs, analyzed)
				funcNames = append(funcNames, "unnest")
				funcColdefLists = append(funcColdefLists, nil)
			}
			continue
		}
		analyzed, err := ac.transformFromCall(fexpr)
		if err != nil {
			return nil, err
		}
		funcExprs = append(funcExprs, analyzed)
		funcNames = append(funcNames, figureColName(fexpr))
		var coldeflist *nodes.List
		if len(funcItem.Items) > 1 {
			coldeflist, _ = funcItem.Items[1].(*nodes.List)
		}
		funcColdefLists = append(funcColdefLists, coldeflist)
	}

	return ac.addRangeTableEntryForFunction(rf, funcExprs, funcNames, funcColdefLists)
}

// transformFromCall analyzes a function in FROM, where only the function
// itself may return a set.
func (ac *analyzeCtx) transformFromCall(n nodes.Node) (AnalyzedExpr, error) {
	srfs := ac.srfs
	expr, err := ac.transformClause(n, clauseFromFunction)
	if err == nil && ac.srfs != srfs && !ac.catalog.isSetReturning(expr) && ac.strict() {
		err = errNestedInFrom
	}
	return expr, err
}

func isMultiArgUnnest(fc *nodes.FuncCall) bool {
	if fc == nil || fc.FuncVariadic || fc.Args == nil || len(fc.Args.Items) <= 1 || fc.Funcname == nil || len(fc.Funcname.Items) == 0 {
		return false
	}
	return strings.EqualFold(stringVal(fc.Funcname.Items[len(fc.Funcname.Items)-1]), "unnest")
}

// addRangeTableEntryForFunction builds a RTEFunction RangeTableEntry.
//
// pg: src/backend/parser/parse_relation.c — addRangeTableEntryForFunction
func (ac *analyzeCtx) addRangeTableEntryForFunction(
	rf *nodes.RangeFunction, funcExprs []AnalyzedExpr, funcNames []string, funcColdefLists []*nodes.List,
) (JoinNode, error) {
	// Choose alias name.
	alias := ""
	if rf.Alias != nil {
		alias = rf.Alias.Aliasname
	}
	eref := alias
	if eref == "" && len(funcNames) > 0 {
		eref = funcNames[0]
	}

	// Build column info from each function's return type.
	var colNames []string
	var colTypes []uint32
	var colTypMods []int32
	var colCollations []uint32

	unknownColumns := false
	colDefs := make([]*funcColDef, len(funcExprs))
	addColDefList := func(i int, coldeflist *nodes.List) error {
		start := len(colNames)
		if err := ac.appendColumnsFromColdefList(coldeflist, &colNames, &colTypes, &colTypMods, &colCollations); err != nil {
			return err
		}
		def := &funcColDef{
			names:      slices.Clone(colNames[start:]),
			types:      slices.Clone(colTypes[start:]),
			typmods:    slices.Clone(colTypMods[start:]),
			collations: slices.Clone(colCollations[start:]),
		}
		for _, item := range coldeflist.Items {
			cd, _ := item.(*nodes.ColumnDef)
			var name []string
			if cd != nil {
				name = collateClauseName(cd.CollClause)
			}
			def.collNames = append(def.collNames, name)
		}
		colDefs[i] = def
		return nil
	}
	funcColStarts := make([]int, len(funcExprs))
	for i, fexpr := range funcExprs {
		funcColStarts[i] = len(colNames)
		retType := fexpr.exprType()
		cls := ac.catalog.getTypeFuncClass(retType)

		// Under OpaqueUnknownFunctions, a function the catalog does not
		// know has the columns its column definition list gives, or else
		// unknown ones, which only a lone function without ORDINALITY can
		// have: the query's column references then name them.
		if f, ok := fexpr.(*FuncCallExpr); ok && f.FuncOID == 0 && retType == UNKNOWNOID && ac.opts.OpaqueUnknownFunctions {
			if coldeflist := recordFunctionColdefList(rf, funcColdefLists, i, len(funcExprs)); coldeflist != nil {
				if err := addColDefList(i, coldeflist); err != nil {
					return nil, err
				}
				continue
			}
			if len(funcExprs) == 1 && !rf.Ordinality {
				unknownColumns = true
				continue
			}
			// ROWS FROM and WITH ORDINALITY place columns after this
			// function's, whose number is unknown.
			return nil, &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("function %s, whose columns are unknown, needs a column definition list in ROWS FROM or WITH ORDINALITY", funcNames[i])}
		}

		// A stand-in built from a signature may return record, which its
		// column definition list then describes.
		if f, ok := fexpr.(*FuncCallExpr); ok && ac.catalog.isSignatureStandIn(f.FuncOID) {
			if coldeflist := recordFunctionColdefList(rf, funcColdefLists, i, len(funcExprs)); coldeflist != nil {
				if err := addColDefList(i, coldeflist); err != nil {
					return nil, err
				}
				continue
			}
		}

		if cls != typeFuncRecord && recordFunctionColdefList(rf, funcColdefLists, i, len(funcExprs)) != nil {
			// pg: src/backend/parser/parse_relation.c — addRangeTableEntryForFunction
			return nil, &Error{
				Code:    CodeSyntaxError,
				Message: `a column definition list is only allowed for functions returning "record"`,
			}
		}

		switch cls {
		case typeFuncScalar:
			// Single column with name from function.
			cname := ac.chooseScalarFunctionAlias(fexpr, funcNames[i], alias, len(funcExprs))
			colNames = append(colNames, cname)
			colTypes = append(colTypes, retType)
			colTypMods = append(colTypMods, fexpr.exprTypMod())
			var coll uint32
			if ac.catalog.typeCollation(retType) != 0 {
				coll = fexpr.exprCollation()
				if coll == 0 {
					coll = ac.catalog.typeCollation(retType)
				}
			}
			colCollations = append(colCollations, coll)

		case typeFuncComposite:
			// Extract columns from composite type's relation.
			bt := ac.catalog.typeByOID[retType]
			if bt == nil || bt.RelID == 0 {
				return nil, fmt.Errorf("composite type %d has no relation", retType)
			}
			rel := ac.catalog.findRelByOID(bt.RelID)
			if rel == nil {
				return nil, fmt.Errorf("relation %d for composite type not found", bt.RelID)
			}
			for _, col := range rel.Columns {
				colNames = append(colNames, col.Name)
				colTypes = append(colTypes, col.TypeOID)
				colTypMods = append(colTypMods, col.TypeMod)
				colCollations = append(colCollations, col.Collation)
			}

		case typeFuncRecord:
			coldeflist := recordFunctionColdefList(rf, funcColdefLists, i, len(funcExprs))
			if coldeflist != nil {
				if err := addColDefList(i, coldeflist); err != nil {
					return nil, err
				}
				continue
			}
			if ac.appendOutputParamColumns(fexpr, &colNames, &colTypes, &colTypMods, &colCollations) {
				continue
			}
			// pg: src/backend/parser/parse_relation.c — addRangeTableEntryForFunction (TYPEFUNC_RECORD)
			return nil, &Error{
				Code:    CodeSyntaxError,
				Message: `a column definition list is required for functions returning "record"`,
			}
		default:
			return nil, &Error{
				Code:    CodeFeatureNotSupported,
				Message: fmt.Sprintf("unsupported return type for function in FROM: %s", ac.catalog.typeName(retType)),
			}
		}
	}

	var funcColCounts []int
	if !unknownColumns {
		funcColCounts = make([]int, len(funcExprs))
		for i, start := range funcColStarts {
			end := len(colNames)
			if i+1 < len(funcColStarts) {
				end = funcColStarts[i+1]
			}
			funcColCounts[i] = end - start
		}
	}

	// WITH ORDINALITY adds an extra column.
	if rf.Ordinality {
		colNames = append(colNames, "ordinality")
		colTypes = append(colTypes, INT8OID)
		colTypMods = append(colTypMods, -1)
		colCollations = append(colCollations, 0)
	}

	// The alias of a function whose columns are unknown names its first
	// columns.
	aliasColumns := 0
	if unknownColumns && rf.Alias != nil && rf.Alias.Colnames != nil {
		aliasColumns = len(rf.Alias.Colnames.Items)
		for _, item := range rf.Alias.Colnames.Items {
			colNames = append(colNames, stringVal(item))
			colTypes = append(colTypes, UNKNOWNOID)
			colTypMods = append(colTypMods, -1)
			colCollations = append(colCollations, 0)
		}
	}

	// Apply explicit column aliases from rf.Alias.Colnames.
	if rf.Alias != nil && rf.Alias.Colnames != nil {
		if n := len(rf.Alias.Colnames.Items); n > len(colNames) && ac.strict() {
			return nil, &Error{Code: CodeInvalidColumnReference, Message: fmt.Sprintf("table %q has %d columns available but %d columns specified", eref, len(colNames), n)}
		}
		for i, item := range rf.Alias.Colnames.Items {
			if i >= len(colNames) {
				break
			}
			if s, ok := item.(*nodes.String); ok {
				colNames[i] = s.Str
			}
		}
	}

	rtIdx := len(ac.query.RangeTable)
	rte := &RangeTableEntry{
		Kind:           RTEFunction,
		Alias:          alias,
		ERef:           eref,
		ColNames:       colNames,
		ColTypes:       colTypes,
		ColTypMods:     colTypMods,
		ColCollations:  colCollations,
		FuncExprs:      funcExprs,
		FuncColCounts:  funcColCounts,
		Ordinality:     rf.Ordinality,
		Lateral:        rf.Lateral || readsThisLevel(funcExprs...),
		UnknownColumns: unknownColumns,
		aliasColumns:   aliasColumns,
		funcColDefs:    colDefs,
	}
	ac.query.RangeTable = append(ac.query.RangeTable, rte)

	return &RangeTableRef{RTIndex: rtIdx}, nil
}

func recordFunctionColdefList(rf *nodes.RangeFunction, funcColdefLists []*nodes.List, idx, nfuncs int) *nodes.List {
	if idx < len(funcColdefLists) && funcColdefLists[idx] != nil {
		return funcColdefLists[idx]
	}
	if nfuncs == 1 && rf.Coldeflist != nil {
		return rf.Coldeflist
	}
	return nil
}

func (ac *analyzeCtx) appendColumnsFromColdefList(
	coldeflist *nodes.List,
	colNames *[]string,
	colTypes *[]uint32,
	colTypMods *[]int32,
	colCollations *[]uint32,
) error {
	seen := map[string]bool{}
	for _, item := range coldeflist.Items {
		coldef, ok := item.(*nodes.ColumnDef)
		if !ok {
			return fmt.Errorf("invalid column definition in function column definition list")
		}
		// pg: src/backend/parser/parse_relation.c — addRangeTableEntryForFunction
		// (CheckAttributeNamesTypes on the column definition list)
		if seen[coldef.Colname] {
			return &Error{Code: CodeDuplicateColumn, Message: fmt.Sprintf("column name %q specified more than once", coldef.Colname)}
		}
		seen[coldef.Colname] = true
		typ := convertTypeNameToInternal(coldef.TypeName)
		typeOID, typmod, err := ac.catalog.ResolveType(typ)
		if err != nil {
			return err
		}
		// The type's modifiers encode as a column's do, varchar(5) as 9.
		// pg: src/backend/parser/parse_type.c — typenameTypeMod
		if rawMods := extractRawTypmods(coldef.TypeName.Typmods); len(rawMods) > 0 {
			_, name := typeNameParts(coldef.TypeName)
			typmod = encodeTypModByName(name, rawMods)
		}
		coll := ac.catalog.typeCollation(typeOID)
		if oid := builtinCollationOIDOf(collateClauseName(coldef.CollClause)); oid != 0 && coll != 0 {
			coll = oid
		}
		*colNames = append(*colNames, coldef.Colname)
		*colTypes = append(*colTypes, typeOID)
		*colTypMods = append(*colTypMods, typmod)
		*colCollations = append(*colCollations, coll)
	}
	return nil
}

// collateClauseName returns the name a COLLATE clause gives, its schema
// first when it is qualified, or nil without a clause.
func collateClauseName(cc *nodes.CollateClause) []string {
	if cc == nil || cc.Collname == nil {
		return nil
	}
	var parts []string
	for _, item := range cc.Collname.Items {
		parts = append(parts, stringVal(item))
	}
	return parts
}

// builtinCollationOIDOf resolves a possibly qualified collation name to a
// fixed built-in OID, or 0: only an unqualified or pg_catalog name can be one.
func builtinCollationOIDOf(parts []string) uint32 {
	switch {
	case len(parts) == 1:
		return builtinCollationOID(parts[0])
	case len(parts) == 2 && parts[0] == "pg_catalog":
		return builtinCollationOID(parts[1])
	}
	return 0
}

func (ac *analyzeCtx) appendOutputParamColumns(
	fexpr AnalyzedExpr,
	colNames *[]string,
	colTypes *[]uint32,
	colTypMods *[]int32,
	colCollations *[]uint32,
) bool {
	call, ok := fexpr.(*FuncCallExpr)
	if !ok || call.FuncOID == 0 {
		return false
	}

	var modes []byte
	var names []string
	var allArgTypes []uint32
	var kind byte
	if up := ac.catalog.userProcs[call.FuncOID]; up != nil {
		kind = up.Kind
		modes = up.ArgModes
		names = up.ArgNames
		allArgTypes = up.AllArgTypes
	} else if proc := ac.catalog.procByOID[call.FuncOID]; proc != nil {
		kind = proc.Kind
		modes = proc.ArgModes
		names = proc.ArgNames
		allArgTypes = proc.AllArgTypes
	}
	if len(modes) == 0 || len(allArgTypes) == 0 || len(modes) != len(allArgTypes) {
		return false
	}
	if len(names) > 0 && len(names) != len(allArgTypes) {
		return false
	}

	outCount := 0
	type outputColumn struct {
		name    string
		typeOID uint32
	}
	outputs := make([]outputColumn, 0, len(modes))
	for i, mode := range modes {
		if mode != 'o' && mode != 'b' && mode != 't' {
			continue
		}
		outCount++
		name := ""
		if i < len(names) {
			name = names[i]
		}
		if name == "" {
			name = fmt.Sprintf("column%d", outCount)
		}
		outputs = append(outputs, outputColumn{name: name, typeOID: allArgTypes[i]})
	}
	if outCount == 0 || (outCount < 2 && kind != 'p') {
		return false
	}
	for _, output := range outputs {
		typeOID := output.typeOID
		*colNames = append(*colNames, output.name)
		*colTypes = append(*colTypes, typeOID)
		*colTypMods = append(*colTypMods, int32(-1))
		*colCollations = append(*colCollations, ac.catalog.typeCollation(typeOID))
	}
	return true
}

// chooseScalarFunctionAlias picks the column name for a scalar function in FROM.
//
// pg: src/backend/parser/parse_relation.c — chooseScalarFunctionAlias
func (ac *analyzeCtx) chooseScalarFunctionAlias(fexpr AnalyzedExpr, funcName, rteAlias string, nfuncs int) string {
	if pname := ac.funcResultName(fexpr); pname != "" {
		return pname
	}
	if nfuncs == 1 && rteAlias != "" {
		return rteAlias
	}
	return funcName
}

// funcResultName returns the single named OUT/INOUT/TABLE parameter name for
// a function, if one exists.
//
// pg: src/backend/utils/fmgr/funcapi.c — get_func_result_name
func (ac *analyzeCtx) funcResultName(fexpr AnalyzedExpr) string {
	call, ok := fexpr.(*FuncCallExpr)
	if !ok || call.FuncOID == 0 {
		return ""
	}

	var modes []byte
	var names []string
	if up := ac.catalog.userProcs[call.FuncOID]; up != nil {
		modes = up.ArgModes
		names = up.ArgNames
	} else if proc := ac.catalog.procByOID[call.FuncOID]; proc != nil {
		modes = proc.ArgModes
		names = proc.ArgNames
	}
	if len(modes) == 0 || len(names) == 0 {
		return ""
	}

	outCount := 0
	result := ""
	for i, mode := range modes {
		switch mode {
		case 'i', 'v':
			continue
		case 'o', 'b', 't':
			outCount++
			if outCount > 1 || i >= len(names) || names[i] == "" {
				return ""
			}
			result = names[i]
		}
	}
	if outCount != 1 {
		return ""
	}
	return result
}

// transformTargetEntry processes a single SELECT target list entry.
// A star expression expands into multiple entries.
//
// pg: src/backend/parser/parse_target.c — transformTargetEntry
func (ac *analyzeCtx) transformTargetEntry(rt *nodes.ResTarget, startIdx int) ([]*TargetEntry, error) {
	// Check for star expression.
	if cr, ok := rt.Val.(*nodes.ColumnRef); ok {
		if isStar(cr) {
			entries, err := ac.expandStar(cr, startIdx)
			if param := ac.fnParam(cr.Fields.Items, err); param != nil {
				return ac.transformTargetEntry(&nodes.ResTarget{Name: rt.Name, Val: param}, startIdx)
			}
			return entries, err
		}
	}
	val := rt.Val
	if ind, ok := rt.Val.(*nodes.A_Indirection); ok && ind.Indirection != nil && len(ind.Indirection.Items) > 0 {
		items := ind.Indirection.Items
		if _, star := items[len(items)-1].(*nodes.A_Star); star {
			entries, expanded, err := ac.expandIndirectionStar(ind, startIdx)
			if err != nil || expanded {
				return entries, err
			}
			// A row whose fields the catalog does not know stays one entry.
			val = &nodes.A_Indirection{Arg: ind.Arg, Indirection: &nodes.List{Items: items[:len(items)-1]}}
		}
	}

	expr, err := ac.transformExpr(val)
	if err != nil {
		return nil, err
	}

	name := rt.Name
	if name == "" {
		name = figureColName(rt.Val)
	}

	te := &TargetEntry{
		Expr:    expr,
		ResNo:   int16(startIdx + 1),
		ResName: name,
	}

	// Track provenance for simple column refs.
	if v, ok := expr.(*VarExpr); ok && v.LevelsUp == 0 && v.RangeIdx >= 0 && v.RangeIdx < len(ac.query.RangeTable) {
		rte := ac.query.RangeTable[v.RangeIdx]
		te.ResOrigTbl = rte.RelOID
		te.ResOrigCol = v.AttNum
	}

	return []*TargetEntry{te}, nil
}

func (c *Catalog) checkDatabaseQualifier(dbName string) error {
	if !c.otherDatabase(dbName) {
		return nil
	}
	return &Error{
		Code:    CodeFeatureNotSupported,
		Message: fmt.Sprintf("cross-database references are not implemented: %s", dbName),
	}
}

// otherDatabase reports whether a name qualified with database dbName names
// an object of another database than the catalog's, which PostgreSQL
// refuses. A catalog that does not know its database, as one LoadSQL or
// LoadSDL builds, takes every name: the database the statements run in may
// have any name, so refusing one could refuse what PostgreSQL accepts.
func (c *Catalog) otherDatabase(dbName string) bool {
	return dbName != "" && c.databaseName != "" && dbName != c.databaseName
}

// expandStar expands a * or table.* reference.
//
// pg: src/backend/parser/parse_target.c — ExpandAllTables / expandNSItemAttrs
func (ac *analyzeCtx) expandStar(cr *nodes.ColumnRef, startIdx int) ([]*TargetEntry, error) {
	var schemaName, tableName string
	if cr.Fields != nil && len(cr.Fields.Items) >= 2 {
		prefix := cr.Fields.Items[:len(cr.Fields.Items)-1]
		switch len(prefix) {
		case 1:
			tableName = stringVal(prefix[0])
		case 2:
			schemaName = stringVal(prefix[0])
			tableName = stringVal(prefix[1])
		case 3:
			if err := ac.catalog.checkDatabaseQualifier(stringVal(prefix[0])); err != nil {
				return nil, err
			}
			schemaName = stringVal(prefix[1])
			tableName = stringVal(prefix[2])
		default:
			return nil, &Error{Code: CodeSyntaxError, Message: "improper qualified name (too many dotted names)"}
		}
	}

	// The columns of a function whose columns are unknown cannot be listed.
	for _, rte := range ac.query.RangeTable {
		if rte.UnknownColumns && (tableName == "" || (schemaName == "" && rte.ERef == tableName)) {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot expand * over function %q, whose columns are unknown", rte.ERef)}
		}
	}

	var entries []*TargetEntry
	hasSource := false

	if from := ac.fromItems(); tableName == "" && from != nil {
		// Unqualified *: walk the join tree so that JOIN USING deduplication
		// is respected. Each top-level FROM item contributes its columns;
		// for JoinExprNode the RTE already has the correct (deduplicated) list.
		hasSource = len(from) > 0
		for _, jn := range from {
			ac.expandStarFromJoinNode(jn, &entries, startIdx)
		}
	} else {
		if tableName != "" && schemaName == "" {
			if err := ac.checkRefname(tableName); err != nil {
				return nil, err
			}
		}
		// Qualified table.* or no join tree: iterate RTEs directly.
		for rtIdx, rte := range ac.query.RangeTable {
			reached := len(rte.ColNames)
			if tableName != "" {
				n, ok := rte.refColumns(tableName)
				if !ok {
					continue
				}
				reached = n
			} else if rte.qualifiedOnly {
				continue
			}
			if rte.Kind == RTEJoin && rte.Alias == "" && (tableName == "" || rte.JoinUsingAlias != tableName) {
				continue
			}
			if schemaName != "" && !ac.inSchema(rte, schemaName) {
				continue
			}
			if tableName != "" && ac.refused(rtIdx, "", tableName, "") {
				return nil, errLateralRef(rte.ERef)
			}
			if !ac.sees(rtIdx) {
				continue
			}
			hasSource = true
			for colIdx, colName := range rte.ColNames[:reached] {
				v := ac.nsColumnVar(rtIdx, colIdx)
				te := &TargetEntry{
					Expr:    v,
					ResNo:   int16(startIdx + len(entries) + 1),
					ResName: colName,
				}
				if src := ac.query.RangeTable[v.RangeIdx]; src.Kind != RTEJoin {
					te.ResOrigTbl = src.RelOID
					te.ResOrigCol = v.AttNum
				}
				entries = append(entries, te)
			}
			if tableName != "" {
				break
			}
		}
	}

	if len(entries) == 0 {
		if hasSource {
			return entries, nil
		}
		if tableName != "" && ac.outerCols != nil {
			entries, err := ac.outerCols.expandStar(cr, startIdx)
			for _, te := range entries {
				te.Expr.(*VarExpr).LevelsUp += ac.outerColsUp
				te.ResOrigTbl, te.ResOrigCol = 0, 0
			}
			return entries, err
		}
		if tableName != "" {
			return nil, errUndefinedTable(tableName)
		}
		return nil, &Error{Code: CodeSyntaxError, Message: "SELECT * with no tables specified is not valid"}
	}

	return entries, nil
}

// expandStarFromJoinNode expands the columns of a FROM item for unqualified
// *. A join expands to its output columns, USING columns first, each as the
// Var a reference to it analyzes to, so that lineage reaches the base tables.
//
// pg: src/backend/parser/parse_target.c — ExpandAllTables (expandNSItemAttrs)
func (ac *analyzeCtx) expandStarFromJoinNode(jn JoinNode, entries *[]*TargetEntry, startIdx int) {
	rtIdx := joinNodeRTIndex(jn)
	if rtIdx < 0 {
		return
	}
	for colIdx, colName := range ac.query.RangeTable[rtIdx].ColNames {
		v := ac.nsColumnVar(rtIdx, colIdx)
		te := &TargetEntry{
			Expr:    v,
			ResNo:   int16(startIdx + len(*entries) + 1),
			ResName: colName,
		}
		if src := ac.query.RangeTable[v.RangeIdx]; src.Kind != RTEJoin {
			te.ResOrigTbl = src.RelOID
			te.ResOrigCol = v.AttNum
		}
		*entries = append(*entries, te)
	}
}

// transformExpr transforms a raw expression node into an analyzed expression.
//
// pg: src/backend/parser/parse_expr.c — transformExprRecurse
func (ac *analyzeCtx) transformExpr(n nodes.Node) (AnalyzedExpr, error) {
	if n == nil {
		return &ConstExpr{TypeOID: UNKNOWNOID, TypeMod: -1, IsNull: true}, nil
	}

	switch v := n.(type) {
	case *nodes.ColumnRef:
		e, err := ac.transformColumnRef(v)
		if err == nil {
			err = ac.checkColumnRef(e)
		}
		return e, err
	case *nodes.A_Const:
		return ac.transformAConst(v)
	case *nodes.FuncCall:
		return ac.transformFuncCall(v)
	case *nodes.A_Expr:
		return ac.transformAExpr(v)
	case *nodes.TypeCast:
		return ac.transformTypeCast(v)
	case *nodes.BoolExpr:
		return ac.transformBoolExpr(v)
	case *nodes.CaseExpr:
		return ac.transformCaseExpr(v)
	case *nodes.CoalesceExpr:
		return ac.transformCoalesceExpr(v)
	case *nodes.SubLink:
		return ac.transformSubLink(v)
	case *nodes.NullTest:
		return ac.transformNullTest(v)
	case *nodes.MinMaxExpr:
		return ac.transformMinMaxExpr(v)
	case *nodes.BooleanTest:
		return ac.transformBooleanTest(v)
	case *nodes.SQLValueFunction:
		return ac.transformSQLValueFunction(v)
	case *nodes.A_ArrayExpr:
		return ac.transformAArrayExpr(v)
	case *nodes.RowExpr:
		return ac.transformRowExpr(v)
	case *nodes.CollateClause:
		return ac.transformCollateClause(v)
	case *nodes.Integer:
		return ac.transformAConst(&nodes.A_Const{Val: v})
	case *nodes.Float:
		return ac.transformAConst(&nodes.A_Const{Val: v})
	case *nodes.String:
		return ac.transformAConst(&nodes.A_Const{Val: v})
	case *nodes.Boolean:
		return ac.transformAConst(&nodes.A_Const{Val: v})
	case *nodes.A_Indirection:
		return ac.transformIndirection(v)
	case *nodes.NamedArgExpr:
		return ac.transformNamedArgExpr(v)
	case *nodes.ParamRef:
		return ac.transformParamRef(v)
	case *nodes.GroupingFunc:
		return ac.transformGroupingFunc(v)
	case *nodes.XmlExpr:
		return ac.transformXmlExpr(v)
	case *nodes.XmlSerialize:
		return ac.transformXmlSerialize(v)
	case *nodes.SetToDefault:
		// pg: src/backend/parser/parse_expr.c — transformExprRecurse (T_SetToDefault)
		return nil, &Error{
			Code:    CodeSyntaxError,
			Message: "DEFAULT is not allowed in this context",
		}
	case *nodes.MergeSupportFunc:
		if !ac.catalog.release.mergeAction {
			// A release before 17 reads MERGE_ACTION() as a call of a
			// function of that name.
			return ac.transformFuncCall(&nodes.FuncCall{
				Funcname:   &nodes.List{Items: []nodes.Node{&nodes.String{Str: "merge_action"}}},
				FuncFormat: int(nodes.COERCE_EXPLICIT_CALL),
				Loc:        v.Loc,
			})
		}
		// pg: src/backend/parser/parse_expr.c — transformMergeSupportFunc
		for level := ac; level != nil; level = level.parent {
			if level.clause == clauseReturning && level.query.DML.Command == nodes.CMD_MERGE {
				return &MergeActionExprQ{}, nil
			}
		}
		return nil, &Error{
			Code:    CodeSyntaxError,
			Message: "MERGE_ACTION() can only be used in the RETURNING list of a MERGE command",
		}
	case *nodes.JsonIsPredicate:
		return ac.transformJsonIsPredicate(v)
	case *nodes.JsonFuncExpr:
		return ac.transformJsonFuncExpr(v)
	case *nodes.JsonObjectConstructor:
		return ac.transformJsonObjectConstructor(v)
	case *nodes.JsonArrayConstructor:
		return ac.transformJsonArrayConstructor(v)
	case *nodes.JsonArrayQueryConstructor:
		return ac.transformJsonArrayQueryConstructor(v)
	case *nodes.JsonArrayAgg:
		return ac.transformJsonArrayAgg(v)
	case *nodes.JsonObjectAgg:
		return ac.transformJsonObjectAgg(v)
	case *nodes.JsonValueExpr:
		return ac.transformJsonValueExpr(v)
	case *nodes.JsonScalarExpr:
		return ac.transformJsonScalarExpr(v)
	case *nodes.JsonParseExpr:
		return ac.transformJsonParseExpr(v)
	case *nodes.JsonSerializeExpr:
		return ac.transformJsonSerializeExpr(v)
	default:
		return &ConstExpr{TypeOID: UNKNOWNOID, TypeMod: -1, IsNull: true}, nil
	}
}

// transformColumnRef resolves a column reference to a Var.
//
// pg: src/backend/parser/parse_expr.c — transformColumnRef
func (ac *analyzeCtx) transformColumnRef(cr *nodes.ColumnRef) (AnalyzedExpr, error) {
	if cr.Fields == nil {
		return nil, errUndefinedColumn("")
	}

	items := cr.Fields.Items
	var schemaName, tableName, colName string

	switch len(items) {
	case 1:
		colName = stringVal(items[0])
	case 2:
		tableName = stringVal(items[0])
		colName = stringVal(items[1])
	default:
		// schema.table.column — take last two parts.
		colName = stringVal(items[len(items)-1])
		tableName = stringVal(items[len(items)-2])
		schemaName = stringVal(items[len(items)-3])
	}

	// pg: src/backend/parser/parse_expr.c — transformColumnRef
	// EXPR_KIND_COLUMN_DEFAULT rejects ColumnRef before attempting resolution.
	if ac.clause != nil && ac.clause.columnRef != "" {
		return nil, &Error{Code: CodeFeatureNotSupported, Message: "cannot use column reference in " + ac.clause.columnRef}
	}

	// Qualified whole-row star reference (rel.* or schema.rel.*).
	if len(items) >= 2 {
		if _, isStar := items[len(items)-1].(*nodes.A_Star); isStar {
			v, err := ac.resolveWholeRowStar(items[:len(items)-1])
			if param := ac.fnParam(items, err); param != nil {
				return ac.transformExpr(param)
			}
			return v, err
		}
	}
	if len(items) > 4 {
		return nil, &Error{Code: CodeSyntaxError, Message: "improper qualified name (too many dotted names)"}
	}
	if len(items) == 4 {
		if err := ac.catalog.checkDatabaseQualifier(stringVal(items[0])); err != nil {
			return nil, err
		}
	}

	// pg: src/backend/commands/typecmds.c — replace_domain_constraint_value
	// In domain CHECK constraints, "value" is replaced with CoerceToDomainValue.
	if ac.domainConstraint && tableName == "" && strings.EqualFold(colName, "value") {
		return &CoerceToDomainValueExpr{
			TypeOID:   ac.domainBaseTypeOID,
			TypeMod:   ac.domainBaseTypMod,
			Collation: ac.domainBaseCollation,
		}, nil
	}

	if len(items) == 2 {
		if err := ac.checkRefname(tableName); err != nil {
			return nil, err
		}
	}
	v, err := ac.resolveColumnRef(schemaName, tableName, colName)
	if param := ac.fnParam(items, err); param != nil {
		ref, paramErr := ac.transformExpr(param)
		if _, field := param.(*nodes.A_Indirection); field && paramErr != nil {
			return nil, err // not a field of the parameter, so not a reference to it
		}
		return ref, paramErr
	}
	return v, err
}

// fnParam returns the parameter of the SQL function being analyzed that a
// name refers to, given the error of looking the name up as a column, or nil.
//
// pg: src/backend/executor/functions.c — sql_fn_post_column_ref
func (ac *analyzeCtx) fnParam(name []nodes.Node, err error) nodes.Node {
	var refusal *Error
	if ac.opts.fn == nil || !errors.As(err, &refusal) || refusal.Code != CodeUndefinedColumn && refusal.Code != CodeUndefinedTable {
		return nil
	}
	return ac.opts.fn.reference(name)
}

// resolveColumnRef resolves a column name to a VarExpr, searching this
// query level and then the enclosing ones. Under
// AnalyzeOptions.OpaqueUnknownFunctions, a name no level has becomes a
// column of a function in FROM whose columns are unknown, innermost level
// first: the one named, or for an unqualified name the only one at that
// level.
func (ac *analyzeCtx) resolveColumnRef(schemaName, tableName, colName string) (*VarExpr, error) {
	v, err := ac.findColumnRef(schemaName, tableName, colName)
	if !ac.opts.OpaqueUnknownFunctions {
		return v, err
	}
	// limit bounds the levels the inference searches, -1 for all of them.
	limit := -1
	var catErr *Error
	switch {
	case err == nil:
		// An enclosing level's inferred column is no better than one a
		// nearer function could have, so the nearer levels come first.
		if v.LevelsUp == 0 || !ac.inferredAt(v) {
			return v, nil
		}
		limit = v.LevelsUp
	case !errors.As(err, &catErr) || (catErr.Code != CodeUndefinedColumn && catErr.Code != CodeUndefinedTable):
		return v, err
	}
	levelsUp := 0
	for ctx := ac; ctx != nil && (limit < 0 || levelsUp < limit); ctx = ctx.parent {
		w, ambiguous := ctx.addUnknownColumn(tableName, colName)
		if ambiguous {
			// More than one function here could own the name; an
			// enclosing level's must not take it.
			if err == nil {
				return nil, errAmbiguousColumn(colName)
			}
			return nil, err
		}
		if w != nil {
			w.LevelsUp = levelsUp
			return w, nil
		}
		if tableName != "" && ctx.hasVisibleAlias(tableName) {
			// The alias is this level's: an enclosing level's function
			// of the same alias is shadowed.
			return nil, err
		}
		levelsUp++
		if ctx.disallowParentCols && ctx.parent != nil {
			// A FROM subquery that is not LATERAL cannot see its
			// parent's columns, only those above it.
			ctx = ctx.parent
			levelsUp++
		}
	}
	return v, err
}

// inferredAt reports whether v, a Var of an enclosing query level, is a column
// a reference alone added to a function there.
func (ac *analyzeCtx) inferredAt(v *VarExpr) bool {
	ctx := ac
	for i := 0; i < v.LevelsUp && ctx != nil; i++ {
		ctx = ctx.parent
	}
	if ctx == nil || v.RangeIdx < 0 || v.RangeIdx >= len(ctx.query.RangeTable) {
		return false
	}
	return ctx.query.RangeTable[v.RangeIdx].inferredColumn(v.AttNum)
}

// sees reports whether an expression here may refer to range table entry i:
// to any the query has so far, or in a scope only to the scope's. The set is
// built once per ON condition, not once per column the condition names: in a
// left-deep chain of joins each ON condition sees every table before it.
//
// pg: src/backend/parser/parse_clause.c — transformJoinOnClause
func (ac *analyzeCtx) sees(i int) bool {
	if ac.scope == nil {
		return !ac.query.RangeTable[i].hidden
	}
	if ac.scopeVisible == nil {
		visible := map[int]bool{}
		var add func(jn JoinNode)
		add = func(jn JoinNode) {
			switch n := jn.(type) {
			case *RangeTableRef:
				visible[n.RTIndex] = true
			case *JoinExprNode:
				visible[n.RTIndex] = true
				add(n.Left)
				add(n.Right)
			}
		}
		for _, jn := range ac.scope {
			add(jn)
		}
		ac.scopeVisible = visible
	}
	return ac.scopeVisible[i]
}

// see makes items the only ones the expressions that follow see.
//
// pg: src/backend/parser/parse_clause.c — p_namespace
func (ac *analyzeCtx) see(items ...JoinNode) {
	ac.scope = append([]JoinNode{}, items...)
	ac.scopeVisible = nil
}

// fromItems returns the items a bare column name and * read.
func (ac *analyzeCtx) fromItems() []JoinNode {
	if ac.scope != nil {
		return slices.DeleteFunc(slices.Clone(ac.scope), func(jn JoinNode) bool {
			return ac.query.RangeTable[joinNodeRTIndex(jn)].qualifiedOnly
		})
	}
	if ac.query.JoinTree != nil {
		return ac.query.JoinTree.FromList
	}
	return nil
}

// hasVisibleAlias reports whether a range table entry visible at this level
// has the reference name name.
func (ac *analyzeCtx) hasVisibleAlias(name string) bool {
	for i, rte := range ac.query.RangeTable {
		if _, ok := rte.refColumns(name); ok && ac.sees(i) {
			return true
		}
	}
	return false
}

// addUnknownColumn adds colName as a column, of unknown type, of the function
// at this query level whose columns are unknown: the one tableName names, or
// the only one. Within a JOIN's ON condition only the join's inputs count.
// It reports ambiguous when more than one function could own the name.
func (ac *analyzeCtx) addUnknownColumn(tableName, colName string) (v *VarExpr, ambiguous bool) {
	idx := -1
	for i, rte := range ac.query.RangeTable {
		if !rte.UnknownColumns || (tableName != "" && rte.ERef != tableName) || !ac.sees(i) {
			continue
		}
		if idx >= 0 {
			return nil, true
		}
		idx = i
	}
	if idx < 0 {
		return nil, false
	}
	if ac.usingJoinNames(idx, colName) {
		return nil, true
	}
	return ac.appendUnknownColumn(idx, colName, true), false
}

// usingJoinNames reports whether a USING join over range table entry idx
// already matched colName against its inputs' columns. A function's column
// of that name, found later, would make the join's match ambiguous, so it
// cannot be inferred.
func (ac *analyzeCtx) usingJoinNames(idx int, colName string, extra ...JoinNode) bool {
	var visit func(jn JoinNode) (contains, names bool)
	visit = func(jn JoinNode) (bool, bool) {
		switch n := jn.(type) {
		case *RangeTableRef:
			return n.RTIndex == idx, false
		case *JoinExprNode:
			lc, ln := visit(n.Left)
			rc, rn := visit(n.Right)
			contains := lc || rc
			return contains, ln || rn || (contains && slices.Contains(n.UsingClause, colName))
		}
		return false, false
	}
	roots := append(append([]JoinNode(nil), ac.scope...), extra...)
	if ac.query.JoinTree != nil {
		roots = append(roots, ac.query.JoinTree.FromList...)
	}
	for _, jn := range roots {
		if _, names := visit(jn); names {
			return true
		}
	}
	return false
}

// addUnknownColumnIn adds colName, which a USING list names, to the one
// function whose columns are unknown among the base relations of jn, and
// reports whether there was one. extra holds join inputs not yet in the
// join tree.
func (ac *analyzeCtx) addUnknownColumnIn(jn JoinNode, colName string, extra ...JoinNode) bool {
	idx := -1
	for _, i := range joinNodeBaseRTEs(jn) {
		if !ac.query.RangeTable[i].UnknownColumns {
			continue
		}
		if idx >= 0 {
			return false
		}
		idx = i
	}
	if idx < 0 || ac.usingJoinNames(idx, colName, extra...) {
		return false
	}
	ac.appendUnknownColumn(idx, colName, false, extra...)
	return true
}

// appendUnknownColumn adds a column to the function at range table entry idx
// and to every join over it, which outputs it last, so an unqualified
// reference through a join sees it as a comma join would. inferred marks a
// column only a reference named, not an alias or USING. extra holds join
// inputs not yet in the join tree.
func (ac *analyzeCtx) appendUnknownColumn(idx int, colName string, inferred bool, extra ...JoinNode) *VarExpr {
	addColumn := func(rte *RangeTableEntry) {
		rte.ColNames = append(rte.ColNames, colName)
		rte.ColTypes = append(rte.ColTypes, UNKNOWNOID)
		rte.ColTypMods = append(rte.ColTypMods, -1)
		rte.ColCollations = append(rte.ColCollations, 0)
	}
	rte := ac.query.RangeTable[idx]
	for len(rte.inferredCols) < len(rte.ColNames) {
		rte.inferredCols = append(rte.inferredCols, false)
	}
	// A column the function already has is reused: a join built before
	// the column was added, and not yet in the join tree, may lack it.
	colIdx := slices.Index(rte.ColNames, colName)
	if colIdx < 0 {
		addColumn(rte)
		rte.inferredCols = append(rte.inferredCols, inferred)
		colIdx = len(rte.ColNames) - 1
	} else if !inferred {
		rte.inferredCols[colIdx] = false
	}
	v := makeRTEColumnVar(idx, rte, colIdx)
	refersToV := func(e AnalyzedExpr) bool {
		found := false
		WalkAnalyzedExpr(e, func(e AnalyzedExpr) bool {
			if w, ok := e.(*VarExpr); ok && w.RangeIdx == v.RangeIdx && w.AttNum == v.AttNum && w.LevelsUp == 0 {
				found = true
			}
			return !found
		})
		return found
	}

	seen := map[int]bool{}
	var visit func(jn JoinNode) bool
	visit = func(jn JoinNode) bool {
		switch n := jn.(type) {
		case *RangeTableRef:
			return n.RTIndex == idx
		case *JoinExprNode:
			l, r := visit(n.Left), visit(n.Right)
			if (l || r) && !seen[n.RTIndex] && n.RTIndex < len(ac.query.RangeTable) {
				seen[n.RTIndex] = true
				join := ac.query.RangeTable[n.RTIndex]
				if !slices.ContainsFunc(join.JoinAliasVars, refersToV) {
					addColumn(join)
					alias := *v
					join.JoinAliasVars = append(join.JoinAliasVars, &alias)
				}
			}
			return l || r
		}
		return false
	}
	roots := append(append([]JoinNode(nil), ac.scope...), extra...)
	if ac.query.JoinTree != nil {
		roots = append(roots, ac.query.JoinTree.FromList...)
	}
	for _, jn := range roots {
		visit(jn)
	}
	return v
}

// joinNodeRTEs returns the range table indexes of a FROM item: of the
// tables, subqueries and functions under it and of its joins.
func joinNodeRTEs(jn JoinNode) []int {
	return appendJoinNodeRTEs(nil, jn)
}

// appendJoinNodeRTEs appends the range table indexes of a FROM item to out,
// a join's before those of its left input and then its right one. It keeps
// its own stack, so a long chain of joins is listed in time linear in it.
func appendJoinNodeRTEs(out []int, jn JoinNode) []int {
	stack := []JoinNode{jn}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if j, ok := n.(*JoinExprNode); ok {
			out = append(out, j.RTIndex)
			stack = append(stack, j.Right, j.Left)
			continue
		}
		out = append(out, joinNodeRTIndex(n))
	}
	return out
}

// joinNodeBaseRTEs lists the range table entries of the relations, subqueries,
// and functions a FROM item joins.
func joinNodeBaseRTEs(jn JoinNode) []int {
	switch n := jn.(type) {
	case *RangeTableRef:
		return []int{n.RTIndex}
	case *JoinExprNode:
		return append(joinNodeBaseRTEs(n.Left), joinNodeBaseRTEs(n.Right)...)
	}
	return nil
}

// findColumnRef resolves a column name to a VarExpr among the columns the
// query levels have.
func (ac *analyzeCtx) findColumnRef(schemaName, tableName, colName string) (*VarExpr, error) {
	// Within an ON condition only the join's inputs are visible at this
	// level. Other FROM items are hidden, and the search goes on to the
	// enclosing levels.
	// pg: src/backend/parser/parse_clause.c — transformJoinOnClause
	if tableName == "" {
		var cands []*VarExpr
		for _, jn := range ac.fromItems() {
			cands = append(cands, ac.findVarsInRTE(joinNodeRTIndex(jn), colName)...)
		}
		if len(cands) > 0 {
			return ac.pickColumn(cands, colName)
		}
	}

	var cands []*VarExpr
	ownsTable := false
	for rtIdx, rte := range ac.query.RangeTable {
		if ac.refused(rtIdx, schemaName, tableName, colName) {
			// An unqualified name the entry has twice, as a join's columns
			// can, is ambiguous before the reference is refused.
			// pg: src/backend/parser/parse_relation.c — colNameToVar
			if tableName == "" && countName(rte.ColNames, colName) > 1 {
				return nil, errAmbiguousColumn(colName)
			}
			return nil, errLateralRef(rte.ERef)
		}
		reached := len(rte.ColNames)
		if tableName != "" {
			n, ok := rte.refColumns(tableName)
			if !ok {
				continue
			}
			reached = n
		} else if rte.qualifiedOnly {
			continue
		}
		if !ac.sees(rtIdx) {
			continue
		}
		ownsTable = tableName != ""
		var inTable []*VarExpr
		for colIdx, cn := range rte.ColNames[:reached] {
			if cn == colName {
				inTable = append(inTable, makeRTEColumnVar(rtIdx, rte, colIdx))
			}
		}
		if len(inTable) == 0 {
			if v := ac.systemColumnVar(rtIdx, colName); v != nil {
				inTable = append(inTable, v)
			}
		}
		if tableName != "" && len(inTable) > 0 {
			// A table's own columns of one name, as a subquery or alias
			// list can give, make a qualified reference ambiguous.
			// pg: src/backend/parser/parse_relation.c — scanNSItemForColumn
			if len(inTable) > 1 {
				return nil, errAmbiguousColumn(colName)
			}
			return inTable[0], nil
		}
		cands = append(cands, inTable...)
	}
	if len(cands) > 0 {
		return ac.pickColumn(cands, colName)
	}
	// A table name this level has is this level's, even when the column is
	// missing: it shadows an enclosing level's table of the same name.
	// pg: src/backend/parser/parse_relation.c — refnameNamespaceItem
	if ownsTable {
		return nil, errUndefinedColumn(colName)
	}

	var found *VarExpr
	if tableName == "" {
		for rtIdx, rte := range ac.query.RangeTable {
			if ac.refused(rtIdx, "", colName, "") {
				return nil, errLateralRef(rte.ERef)
			}
			if !ac.sees(rtIdx) {
				continue
			}
			if v := ac.makeWholeRowVar(rtIdx, rte, colName); v != nil {
				if found != nil {
					return nil, errAmbiguousAlias(colName)
				}
				found = v
			}
		}
	}

	if found == nil && ac.outerCols != nil {
		// Try resolving in an enclosing level (correlated subquery).
		// pg: src/backend/parser/parse_expr.c — transformColumnRef
		// PG walks up the namespace chain to find outer references.
		outerVar, err := ac.outerCols.findColumnRef(schemaName, tableName, colName)
		if err != nil {
			return nil, err
		}
		return &VarExpr{
			RangeIdx:  outerVar.RangeIdx,
			AttNum:    outerVar.AttNum,
			TypeOID:   outerVar.TypeOID,
			TypeMod:   outerVar.TypeMod,
			Collation: outerVar.Collation,
			LevelsUp:  outerVar.LevelsUp + ac.outerColsUp,
		}, nil
	}

	if found == nil {
		if tableName != "" {
			// No visible table has the name; one an ON condition hides
			// is not found either.
			return nil, errUndefinedTable(tableName)
		}
		return nil, errUndefinedColumn(colName)
	}
	return found, nil
}

// refused reports whether a reference to table tableName's column colName,
// or with colName "" to the table's row, names range table entry i, which
// the reference cannot see where it is: the left side of a FULL or RIGHT
// join seen from its right side, or the relation an UPDATE, DELETE or MERGE
// changes seen from its FROM, USING or source items. An ON condition sees
// only its inputs, and a reference there does not reach the entry.
//
// pg: src/backend/parser/parse_relation.c — check_lateral_ref_ok
func (ac *analyzeCtx) refused(i int, schemaName, tableName, colName string) bool {
	rte := ac.query.RangeTable[i]
	if !rte.hidden || ac.scope != nil {
		return false
	}
	// A name a join's alias conceals does not reach the entry, and the
	// lookup goes on to the enclosing levels.
	// pg: src/backend/parser/parse_relation.c — scanNameSpaceForRefname (p_rel_visible)
	if tableName != "" && rte.concealed {
		return false
	}
	if tableName == "" {
		return !rte.underHiddenJoin && slices.Contains(rte.ColNames, colName)
	}
	if _, named := rte.refColumns(tableName); !named {
		return false
	}
	return schemaName == "" || ac.inSchema(rte, schemaName)
}

// countName counts the names in names that are name.
func countName(names []string, name string) int {
	n := 0
	for _, s := range names {
		if s == name {
			n++
		}
	}
	return n
}

// inSchema reports whether a range table entry is a table, without an
// alias, of schema schemaName, which a schema-qualified name reaches.
//
// pg: src/backend/parser/parse_relation.c — scanNameSpaceForRelid
func (ac *analyzeCtx) inSchema(rte *RangeTableEntry, schemaName string) bool {
	if rte.Kind != RTERelation || rte.Alias != "" {
		return false
	}
	rel := ac.catalog.rteRelation(rte)
	return rel != nil && rel.Schema != nil && rel.Schema.Name == schemaName
}

func errLateralRef(name string) error {
	return &Error{Code: CodeInvalidColumnReference, Message: fmt.Sprintf("invalid reference to FROM-clause entry for table %q", name)}
}

// errAmbiguousAlias refuses a table name two FROM items of one query level
// have: two tables of one name from different schemas, which a FROM list
// takes when neither has an alias.
//
// pg: src/backend/parser/parse_relation.c — scanNameSpaceForRefname
func errAmbiguousAlias(name string) error {
	return &Error{Code: CodeAmbiguousAlias, Message: fmt.Sprintf("table reference %q is ambiguous", name)}
}

// checkRefname refuses a column reference qualified by a table name, and no
// schema, that two FROM items of the innermost level having the name are
// named.
//
// pg: src/backend/parser/parse_relation.c — refnameNamespaceItem
func (ac *analyzeCtx) checkRefname(name string) error {
	for ctx := ac; ctx != nil; ctx = ctx.outerCols {
		n := 0
		for i, rte := range ctx.query.RangeTable {
			if rte.Kind == RTERelation && rte.Alias == "" && rte.ERef == name && !rte.concealed && ctx.sees(i) {
				n++
			}
		}
		if n > 1 {
			return errAmbiguousAlias(name)
		}
		if ctx.hasVisibleAlias(name) {
			return nil
		}
	}
	return nil
}

// pickColumn chooses among the columns an unqualified name matches at one
// query level. A column a reference alone added to a function whose columns
// are unknown is inferred: any other column wins over it, whatever order
// the references come in, since the query text does not say the function
// has it. Columns the text does say exist, a table's or those an alias,
// column definition list, or USING names, are matched alike, so two of them
// are ambiguous. With only inferred candidates, the name is also ambiguous
// while another visible function whose columns are unknown lacks it but
// could have it, as it is before either has gained the column.
func (ac *analyzeCtx) pickColumn(cands []*VarExpr, colName string) (*VarExpr, error) {
	var concrete []*VarExpr
	owners := map[int]bool{}
	for _, v := range cands {
		if ac.query.RangeTable[v.RangeIdx].inferredColumn(v.AttNum) {
			owners[v.RangeIdx] = true
		} else {
			concrete = append(concrete, v)
		}
	}
	if len(concrete) > 0 {
		cands = concrete
	} else {
		for i, rte := range ac.query.RangeTable {
			if rte.UnknownColumns && !owners[i] && !slices.Contains(rte.ColNames, colName) && ac.sees(i) {
				return nil, errAmbiguousColumn(colName)
			}
		}
	}
	if len(cands) > 1 {
		return nil, errAmbiguousColumn(colName)
	}
	return cands[0], nil
}

// findVarsInRTE returns the Var of each column of range table entry rtIdx
// named colName.
func (ac *analyzeCtx) findVarsInRTE(rtIdx int, colName string) []*VarExpr {
	if rtIdx < 0 || rtIdx >= len(ac.query.RangeTable) {
		return nil
	}
	var vars []*VarExpr
	for colIdx, cn := range ac.query.RangeTable[rtIdx].ColNames {
		if cn == colName {
			vars = append(vars, ac.nsColumnVar(rtIdx, colIdx))
		}
	}
	if len(vars) == 0 {
		if v := ac.systemColumnVar(rtIdx, colName); v != nil {
			vars = append(vars, v)
		}
	}
	return vars
}

// systemColumns are the system columns of a table, by attribute number:
// systemColumns[i] is attribute -(i+1).
//
// pg: src/backend/catalog/heap.c — SysAtt
var systemColumns = []struct {
	name    string
	typeOID uint32
}{
	{"ctid", TIDOID},
	{"xmin", XIDOID},
	{"cmin", CIDOID},
	{"xmax", XIDOID},
	{"cmax", CIDOID},
	{"tableoid", OIDOID},
}

// hasSystemColumn reports whether rel has the system column name: every
// relation but a view or a composite type has them.
//
// pg: src/backend/catalog/heap.c — AddNewAttributeTuples
func hasSystemColumn(rel *Relation, name string) bool {
	return systemColumnAttNum(rel, name) < 0
}

// systemColumnAttNum returns the attribute number of rel's system column
// name, below zero, or 0 when rel has no system column of the name.
func systemColumnAttNum(rel *Relation, name string) int16 {
	if rel == nil || rel.RelKind == 'v' || rel.RelKind == 'c' {
		return 0
	}
	for i, sc := range systemColumns {
		if sc.name == name {
			return int16(-(i + 1))
		}
	}
	return 0
}

// isSystemColumnName reports whether name is the name of a system column.
func isSystemColumnName(name string) bool {
	for _, sc := range systemColumns {
		if sc.name == name {
			return true
		}
	}
	return false
}

// A systemColumnRefusal is the message a command refuses a system column
// with, where PostgreSQL's attribute lookup finds one (its number is below
// zero); %q, where the message has it, is the column's name.
type systemColumnRefusal string

const (
	refuseAlterSystemColumn      systemColumnRefusal = "cannot alter system column %q"
	refuseDropSystemColumn       systemColumnRefusal = "cannot drop system column %q"
	refuseRenameSystemColumn     systemColumnRefusal = "cannot rename system column %q"
	refuseIndexSystemColumn      systemColumnRefusal = "index creation on system columns is not supported"
	refuseForeignKeySystemColumn systemColumnRefusal = "system columns cannot be used in foreign keys"
	refuseNotNullSystemColumn    systemColumnRefusal = "cannot add not-null constraint on system column %q"
)

func (r systemColumnRefusal) error(name string) error {
	msg := string(r)
	if strings.Contains(msg, "%q") {
		msg = fmt.Sprintf(msg, name)
	}
	return &Error{Code: CodeFeatureNotSupported, Message: msg}
}

// columnNotFound is the error of a command that looked up column name of
// rel and found none of rel's columns: a system column of rel is refused
// with refusal, and with no refusal, or for any other name, the column is
// missing.
//
// pg: src/backend/utils/cache/syscache.c — SearchSysCacheAttName
func columnNotFound(rel *Relation, name string, refusal systemColumnRefusal) error {
	if refusal != "" && hasSystemColumn(rel, name) {
		return refusal.error(name)
	}
	return errUndefinedColumn(name)
}

// SystemColumnName is the name of system column attNum, a negative
// attribute number, or "" for any other number.
func SystemColumnName(attNum int16) string {
	if i := -int(attNum) - 1; i >= 0 && i < len(systemColumns) {
		return systemColumns[i].name
	}
	return ""
}

// visibleColumns returns how many of rel's columns a range table entry for
// it lists: all but the hidden columns that end it.
func visibleColumns(rel *Relation) int {
	n := len(rel.Columns)
	for n > 0 && rel.Columns[n-1].Hidden {
		n--
	}
	return n
}

// hiddenColumn reports whether rel's column colIdx (0-based) is hidden.
func hiddenColumn(rel *Relation, colIdx int) bool {
	return rel != nil && colIdx < len(rel.Columns) && colIdx >= visibleColumns(rel)
}

// systemColumnVar returns the Var of hidden or system column name of range
// table entry rtIdx, when it is a relation that has one of that name (a
// system column only for a relation that has them, not a view or a
// composite type) and no column of its own of that name.
//
// pg: src/backend/parser/parse_relation.c — scanRTEForColumn
func (ac *analyzeCtx) systemColumnVar(rtIdx int, name string) *VarExpr {
	rte := ac.query.RangeTable[rtIdx]
	if rte.Kind != RTERelation || slices.Contains(rte.ColNames, name) {
		return nil
	}
	rel := ac.catalog.rteRelation(rte)
	if rel != nil && len(rte.ColNames) == visibleColumns(rel) {
		for i := len(rte.ColNames); i < len(rel.Columns); i++ {
			if col := rel.Columns[i]; col.Name == name {
				return &VarExpr{RangeIdx: rtIdx, AttNum: int16(i + 1), TypeOID: col.TypeOID, TypeMod: col.TypeMod, Collation: col.Collation}
			}
		}
	}
	if !ac.systemColumns {
		return nil
	}
	if !hasSystemColumn(rel, name) {
		return nil
	}
	for i, sc := range systemColumns {
		if sc.name == name {
			return &VarExpr{RangeIdx: rtIdx, AttNum: int16(-(i + 1)), TypeOID: sc.typeOID, TypeMod: -1}
		}
	}
	return nil
}

func makeRTEColumnVar(rtIdx int, rte *RangeTableEntry, colIdx int) *VarExpr {
	var coll uint32
	if colIdx < len(rte.ColCollations) {
		coll = rte.ColCollations[colIdx]
	}
	return &VarExpr{
		RangeIdx:  rtIdx,
		AttNum:    int16(colIdx + 1),
		TypeOID:   rte.ColTypes[colIdx],
		TypeMod:   rte.ColTypMods[colIdx],
		Collation: coll,
	}
}

func (ac *analyzeCtx) makeWholeRowVar(rtIdx int, rte *RangeTableEntry, name string) *VarExpr {
	if v := ac.makeScalarFunctionWholeRowVar(rtIdx, rte, name); v != nil {
		return v
	}
	if rte.Kind == RTERelation && rte.ERef == name {
		rel := ac.catalog.rteRelation(rte)
		if rel != nil && rel.RowTypeOID != 0 {
			return &VarExpr{
				RangeIdx: rtIdx,
				AttNum:   0,
				TypeOID:  rel.RowTypeOID,
				TypeMod:  -1,
			}
		}
		if rel != nil && rel.OID < FirstNormalObjectId {
			return &VarExpr{RangeIdx: rtIdx, TypeOID: RECORDOID, TypeMod: -1}
		}
	}
	if rte.Kind == RTERelation || rte.ERef != name || rte.UnknownColumns {
		return nil
	}
	// The row of any other FROM item is a record, but of a function that
	// returns a composite type the row is of that type.
	// pg: src/backend/nodes/makefuncs.c — makeWholeRowVar
	row := &VarExpr{RangeIdx: rtIdx, TypeOID: RECORDOID, TypeMod: -1}
	if rte.Kind == RTEFunction && len(rte.FuncExprs) == 1 && !rte.Ordinality {
		if typ := rte.FuncExprs[0].exprType(); ac.catalog.getTypeFuncClass(typ) == typeFuncComposite {
			row.TypeOID = typ
		}
	}
	return row
}

// up returns the context of the query n levels above.
func (ac *analyzeCtx) up(n int) *analyzeCtx {
	for ; n > 0 && ac != nil; n-- {
		ac = ac.parent
	}
	return ac
}

// wholeRow returns the FROM item whose row e reads, with the context of the
// query that has it, or nil when e is no whole-row reference.
func (ac *analyzeCtx) wholeRow(e AnalyzedExpr) (*VarExpr, *analyzeCtx) {
	v, ok := e.(*VarExpr)
	if !ok || v.AttNum != 0 {
		return nil, nil
	}
	owner := ac.up(v.LevelsUp)
	if owner == nil || v.RangeIdx < 0 || v.RangeIdx >= len(owner.query.RangeTable) {
		return nil, nil
	}
	return v, owner
}

// wholeRowColumns returns the columns of the FROM item whose row e reads, as
// references from the same query.
func (ac *analyzeCtx) wholeRowColumns(e AnalyzedExpr) (names []string, columns []*VarExpr) {
	v, owner := ac.wholeRow(e)
	if v == nil {
		return nil, nil
	}
	names = owner.query.RangeTable[v.RangeIdx].ColNames
	for i := range names {
		column := owner.nsColumnVar(v.RangeIdx, i)
		column.LevelsUp = v.LevelsUp
		columns = append(columns, column)
	}
	return names, columns
}

func (ac *analyzeCtx) resolveWholeRowStar(prefix []nodes.Node) (*VarExpr, error) {
	var schemaName, relName string
	switch len(prefix) {
	case 1:
		relName = stringVal(prefix[0])
	case 2:
		schemaName = stringVal(prefix[0])
		relName = stringVal(prefix[1])
	case 3:
		if err := ac.catalog.checkDatabaseQualifier(stringVal(prefix[0])); err != nil {
			return nil, err
		}
		schemaName = stringVal(prefix[1])
		relName = stringVal(prefix[2])
	default:
		return nil, &Error{Code: CodeSyntaxError, Message: "improper qualified name (too many dotted names)"}
	}
	var found *VarExpr
	for rtIdx, rte := range ac.query.RangeTable {
		if rte.ERef != relName || schemaName != "" && !ac.inSchema(rte, schemaName) {
			continue
		}
		if ac.refused(rtIdx, "", relName, "") {
			return nil, errLateralRef(rte.ERef)
		}
		if !ac.sees(rtIdx) {
			continue
		}
		v := ac.makeWholeRowVar(rtIdx, rte, relName)
		if v == nil {
			continue
		}
		if found != nil {
			return nil, errAmbiguousAlias(relName)
		}
		found = v
	}
	if found != nil {
		return found, nil
	}
	if ac.outerCols != nil {
		outerVar, err := ac.outerCols.resolveWholeRowStar(prefix)
		if err != nil {
			return nil, err
		}
		return &VarExpr{
			RangeIdx:  outerVar.RangeIdx,
			AttNum:    outerVar.AttNum,
			TypeOID:   outerVar.TypeOID,
			TypeMod:   outerVar.TypeMod,
			Collation: outerVar.Collation,
			LevelsUp:  outerVar.LevelsUp + ac.outerColsUp,
		}, nil
	}
	return nil, errUndefinedTable(relName)
}

func (ac *analyzeCtx) makeScalarFunctionWholeRowVar(rtIdx int, rte *RangeTableEntry, name string) *VarExpr {
	if rte.Kind != RTEFunction || rte.ERef != name || rte.Ordinality || len(rte.FuncExprs) != 1 {
		return nil
	}
	fexpr := rte.FuncExprs[0]
	if fexpr == nil || ac.catalog.getTypeFuncClass(fexpr.exprType()) != typeFuncScalar {
		return nil
	}
	return &VarExpr{
		RangeIdx:  rtIdx,
		AttNum:    1,
		TypeOID:   fexpr.exprType(),
		TypeMod:   -1,
		Collation: fexpr.exprCollation(),
	}
}

// transformAConst transforms a constant value.
//
// pg: src/backend/parser/parse_expr.c — make_const
func (ac *analyzeCtx) transformAConst(ac2 *nodes.A_Const) (AnalyzedExpr, error) {
	if ac2.Isnull {
		return &ConstExpr{TypeOID: UNKNOWNOID, TypeMod: -1, IsNull: true}, nil
	}

	switch v := ac2.Val.(type) {
	case *nodes.Integer:
		// pg: make_const — PG uses int4 for values that fit, int8 for larger.
		// pgparser uses Go int64 for Integer, so check if it overflows int32.
		if v.Ival < -2147483648 || v.Ival > 2147483647 {
			return &ConstExpr{TypeOID: INT8OID, TypeMod: -1, Value: fmt.Sprintf("%d", v.Ival)}, nil
		}
		return &ConstExpr{TypeOID: INT4OID, TypeMod: -1, Value: fmt.Sprintf("%d", v.Ival)}, nil
	case *nodes.Float:
		// PG parser puts large integers and real floats here.
		// pg: src/backend/parser/parse_node.c — make_const
		// Check if it looks like an integer (no decimal point or exponent).
		if !strings.Contains(v.Fval, ".") && !strings.ContainsAny(v.Fval, "eE") {
			// Large integer that didn't fit int4. Try int8 first.
			// PG: scanint8 check — if it fits int8, use INT8OID.
			_, err := strconv.ParseInt(v.Fval, 10, 64)
			if err == nil {
				return &ConstExpr{TypeOID: INT8OID, TypeMod: -1, Value: v.Fval}, nil
			}
			// Doesn't fit int8 either → NUMERIC
			return &ConstExpr{TypeOID: NUMERICOID, TypeMod: -1, Value: v.Fval}, nil
		}
		return &ConstExpr{TypeOID: NUMERICOID, TypeMod: -1, Value: v.Fval}, nil
	case *nodes.String:
		return &ConstExpr{TypeOID: UNKNOWNOID, TypeMod: -1, Collation: DEFAULT_COLLATION_OID, Value: v.Str}, nil
	case *nodes.Boolean:
		val := "false"
		if v.Boolval {
			val = "true"
		}
		return &ConstExpr{TypeOID: BOOLOID, TypeMod: -1, Value: val}, nil
	case *nodes.BitString:
		// pg: src/backend/parser/parse_node.c — make_const (T_BitString)
		bits, err := parseBitStringLiteral(v.Bsval)
		if err != nil {
			return nil, err
		}
		return &ConstExpr{TypeOID: BITOID, TypeMod: -1, Value: bits}, nil
	default:
		return &ConstExpr{TypeOID: UNKNOWNOID, TypeMod: -1}, nil
	}
}

// parseBitStringLiteral converts a lexer BitString value ("b..." or "x...") to
// its canonical binary digit string, matching PostgreSQL's bit_in().
func parseBitStringLiteral(bsval string) (string, error) {
	if len(bsval) == 0 {
		return "", nil
	}
	switch bsval[0] {
	case 'b', 'B':
		digits := bsval[1:]
		for i := 0; i < len(digits); i++ {
			if digits[i] != '0' && digits[i] != '1' {
				return "", &Error{
					Code:    CodeInvalidTextRepresentation,
					Message: fmt.Sprintf("%q is not a valid binary digit", string(digits[i])),
				}
			}
		}
		return digits, nil
	case 'x', 'X':
		hex := bsval[1:]
		var sb strings.Builder
		sb.Grow(len(hex) * 4)
		for i := 0; i < len(hex); i++ {
			var nibble byte
			switch c := hex[i]; {
			case c >= '0' && c <= '9':
				nibble = c - '0'
			case c >= 'a' && c <= 'f':
				nibble = c - 'a' + 10
			case c >= 'A' && c <= 'F':
				nibble = c - 'A' + 10
			default:
				return "", &Error{
					Code:    CodeInvalidTextRepresentation,
					Message: fmt.Sprintf("%q is not a valid hexadecimal digit", string(c)),
				}
			}
			for bit := 3; bit >= 0; bit-- {
				if (nibble>>bit)&1 != 0 {
					sb.WriteByte('1')
				} else {
					sb.WriteByte('0')
				}
			}
		}
		return sb.String(), nil
	default:
		return bsval, nil
	}
}

// castByName returns the type a call of one argument casts it to, or 0: one
// named as the function, which the argument has no conversion function to.
//
// pg: src/backend/parser/parse_func.c — func_get_detail (FUNCDETAIL_COERCION)
func (c *Catalog) castByName(name *nodes.List, arg AnalyzedExpr) uint32 {
	if _, named := arg.(*NamedArgExprQ); named {
		return 0
	}
	typ, _, err := c.resolveTypeName(&nodes.TypeName{Names: name, Typemod: -1})
	if err != nil || c.typeRelation(typ) != nil {
		return 0
	}
	from := arg.exprType()
	if from == UNKNOWNOID {
		return typ
	}
	switch path, _ := c.FindCoercionPathway(from, typ, 'e'); path {
	case CoercionRelabel:
		return typ
	case CoercionIO:
		// A row is not made text by a name that could be one of its fields.
		if from != RECORDOID && c.typeRelation(c.getBaseType(from)) == nil || c.typeByOID[typ].Category != 'S' {
			return typ
		}
	}
	return 0
}

// transformFuncCall transforms a function call.
//
// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn
func (ac *analyzeCtx) transformFuncCall(fc *nodes.FuncCall) (AnalyzedExpr, error) {
	fSchema, funcName := qualifiedName(fc.Funcname)

	// Transform arguments.
	srfs := ac.srfs
	var args []AnalyzedExpr
	var argTypes []uint32
	if fc.Args != nil {
		for _, a := range fc.Args.Items {
			expr, err := ac.transformExpr(a)
			if err != nil {
				return nil, err
			}
			args = append(args, expr)
			argTypes = append(argTypes, expr.exprType())
		}
	}

	// The ORDER BY inside the call, or the WITHIN GROUP ordering. The
	// expressions of WITHIN GROUP are aggregated arguments: they follow the
	// direct arguments when the function is looked up and coerced.
	// pg: src/backend/parser/parse_expr.c — transformFuncCall (agg_within_group)
	aggOrder, err := ac.transformAggOrder(fc.AggOrder)
	if err != nil {
		return nil, err
	}
	nDirect := len(args)
	if fc.AggWithinGroup {
		for _, sb := range aggOrder {
			args = append(args, sb.Expr)
			argTypes = append(argTypes, sb.Expr.exprType())
		}
	}
	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (agg_filter)
	var aggFilter AnalyzedExpr
	if fc.AggFilter != nil {
		if aggFilter, err = ac.transformCondition(fc.AggFilter, clauseFilter, "FILTER"); err != nil {
			return nil, err
		}
	}
	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (FUNC_MAX_ARGS)
	if len(args) > funcMaxArgs {
		return nil, &Error{Code: CodeTooManyArguments, Message: fmt.Sprintf("cannot pass more than %d arguments to a function", funcMaxArgs)}
	}
	argNames, err := callArgNames(args)
	if err != nil {
		return nil, err
	}

	// count(*) special case.
	if fc.AggStar && funcName == "count" && (fSchema == "" || fSchema == "pg_catalog") {
		if fc.AggWithinGroup {
			return nil, errNotOrderedSetAggregate(funcName)
		}
		countOID := ac.catalog.countStarOID()
		// If OVER is present, it's a window function.
		if fc.Over != nil {
			if ac.srfs != srfs && ac.strict() {
				return nil, errWindowHoldsSRF
			}
			if err := ac.checkWindowCall([]AnalyzedExpr{aggFilter}); err != nil {
				return nil, err
			}
			winRef, err := ac.resolveWindowDef(fc.Over)
			if err != nil {
				return nil, err
			}
			return &WindowFuncExpr{
				FuncOID:    countOID,
				FuncName:   "count",
				ResultType: INT8OID,
				Args:       nil,
				AggStar:    true,
				AggFilter:  aggFilter,
				WinRef:     winRef,
			}, nil
		}
		level, err := ac.callLevel("aggregate functions", []AnalyzedExpr{aggFilter}, nil)
		if err != nil {
			return nil, err
		}
		return &AggExpr{
			AggFuncOID: countOID,
			AggName:    "count",
			ResultType: INT8OID,
			AggStar:    true,
			AggFilter:  aggFilter,
			LevelsUp:   level,
		}, nil
	}

	procs, err := ac.catalog.procsNamed(fSchema, funcName)
	if err != nil && !ac.opts.OpaqueUnknownFunctions {
		return nil, err
	}
	plain := !fc.AggStar && !fc.AggDistinct && !fc.AggWithinGroup && !fc.FuncVariadic && fc.AggOrder == nil && fc.AggFilter == nil && fc.Over == nil
	if plain && len(args) == 1 && !slices.ContainsFunc(procs, func(p *BuiltinProc) bool { return slices.Equal(p.ArgTypes, argTypes) }) {
		if typ := ac.catalog.castByName(fc.Funcname, args[0]); typ != 0 {
			return ac.castExpr(args[0], typ, 'e')
		}
	}
	if len(procs) == 0 {
		if ac.opts.OpaqueUnknownFunctions {
			return ac.opaqueFuncCall(fc, funcName, args, nDirect, aggOrder, aggFilter)
		}
		if fSchema != "" {
			funcName = fSchema + "." + funcName
		}
		return nil, ac.catalog.errUndefinedFunction(funcName, argTypes)
	}

	proc, declared, err := ac.catalog.resolveFuncOverload(procs, argTypes, argNames, fc.AggStar, fc.FuncVariadic)
	if err != nil {
		if ac.opts.OpaqueUnknownFunctions {
			return ac.opaqueFuncCall(fc, funcName, args, nDirect, aggOrder, aggFilter)
		}
		return nil, err
	}

	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (FUNCDETAIL_PROCEDURE)
	if proc.Kind == PROKIND_PROCEDURE && !ac.lenientCalls() {
		return nil, &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%s is a procedure", ac.catalog.funcSignatureString(fc.Funcname, argNames, argTypes))}
	}
	aggKind := ac.catalog.aggKind(proc)
	if err := ac.catalog.checkFuncCallClauses(fc, funcName, proc, aggKind, aggOrder, aggFilter); err != nil {
		return nil, err
	}
	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (AGGKIND_IS_ORDERED_SET)
	if proc.Kind == PROKIND_AGGREGATE && fc.AggWithinGroup {
		if err := ac.catalog.checkOrderedSetArgs(proc, funcName, argTypes, nDirect, len(aggOrder)); err != nil {
			return nil, err
		}
		if aggKind == 'h' {
			if err := ac.catalog.unifyHypotheticalArgs(args, argTypes, nDirect); err != nil {
				return nil, err
			}
		}
	}

	// A named argument records the parameter it fills.
	// pg: src/backend/parser/parse_func.c — func_get_detail (argnumbers)
	var positions []int
	if argNames != nil {
		positions, _ = namedCallPositions(proc, argNames, fc.FuncVariadic)
		for i, pos := range positions {
			if na, ok := args[i].(*NamedArgExprQ); ok {
				na.ArgNum = pos
			}
		}
	}

	// The polymorphic parameters settle on the argument types, those of the
	// defaults the call leaves to the routine after the call's own, and an
	// unknown argument takes the type its parameter settles on.
	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (argdefaults, enforce_generic_type_consistency)
	defDeclared, defActual := ac.catalog.callDefaultTypes(proc, len(args), positions)
	allDeclared := append(slices.Clone(declared), defDeclared...)
	retType, err := ac.catalog.enforceGenericTypeConsistency(append(slices.Clone(argTypes), defActual...), allDeclared, proc.RetType, false)
	if err != nil {
		if !ac.lenientCalls() {
			return nil, err
		}
		// The call is kept, its result type settled from whichever
		// arguments are known.
		retArgTypes := argTypes
		if positions != nil {
			retArgTypes = make([]uint32, proc.NArgs)
			for i, pos := range positions {
				retArgTypes[pos] = argTypes[i]
			}
		}
		retType = ac.catalog.resolveReturnType(proc, ac.catalog.withDefaultArgTypes(proc, retArgTypes), !fc.FuncVariadic && len(args) >= int(proc.NArgs))
		allDeclared = declared
	}
	declared = allDeclared[:len(args)]
	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (INTERNALOID)
	if ac.catalog.release.internalCallsRefused && !ac.lenientCalls() {
		if slices.Contains(allDeclared, INTERNALOID) {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: `functions accepting type "internal" cannot be called explicitly`}
		}
		if retType == INTERNALOID {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: `functions returning type "internal" cannot be called explicitly`}
		}
	}

	// Insert coercions for mismatched argument types, the trailing arguments
	// of an expanded variadic call included. An argument whose parameter
	// stays polymorphic is passed as it is.
	// pg: src/backend/parser/parse_func.c — make_fn_arguments
	for i := range args {
		if argTypes[i] != declared[i] && !isPolymorphic(declared[i]) {
			if na, ok := args[i].(*NamedArgExprQ); ok {
				na.Arg, err = ac.coerceToTargetType(na.Arg, argTypes[i], declared[i], 'i', 'i')
			} else {
				args[i], err = ac.coerceToTargetType(args[i], argTypes[i], declared[i], 'i', 'i')
			}
			if err != nil {
				return nil, err
			}
		}
	}

	// VARIADIC on a function that is not variadic is forgotten, and a
	// VARIADIC "any" argument must be an array.
	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (vatype)
	funcVariadic := fc.FuncVariadic && proc.Variadic != 0
	if funcVariadic && proc.Variadic == ANYOID && len(args) > 0 {
		if last := argTypes[len(args)-1]; ac.catalog.getBaseElementType(last) == 0 && (last != UNKNOWNOID || !ac.lenientCalls()) {
			return nil, errDatatypeMismatch("VARIADIC argument must be an array")
		}
	}

	// The arguments' set-returning calls, which a window function cannot
	// hold, are counted before the call's own.
	argSRFs := ac.srfs != srfs
	if proc.RetSet {
		if err := ac.checkSetReturningCall(srfs); err != nil {
			return nil, err
		}
	}
	tooManyAggArgs := &Error{Code: CodeTooManyArguments, Message: fmt.Sprintf("aggregates cannot have more than %d arguments", funcMaxArgs-1)}
	starRequired := &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%s(*) must be used to call a parameterless aggregate function", funcName)}

	// Window function: has OVER clause.
	// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (window function path)
	if fc.Over != nil {
		winAgg := proc.Kind == PROKIND_AGGREGATE
		switch {
		case fc.AggDistinct:
			return nil, &Error{Code: CodeFeatureNotSupported, Message: "DISTINCT is not implemented for window functions"}
		case winAgg && ac.catalog.release.aggregateArgLimit && len(args) > funcMaxArgs-1:
			return nil, tooManyAggArgs
		case winAgg && len(args) == 0 && !fc.AggStar:
			return nil, starRequired
		case len(aggOrder) > 0:
			return nil, &Error{Code: CodeFeatureNotSupported, Message: "aggregate ORDER BY is not implemented for window functions"}
		case !winAgg && aggFilter != nil:
			return nil, &Error{Code: CodeFeatureNotSupported, Message: "FILTER is not implemented for non-aggregate window functions"}
		case argSRFs && ac.strict():
			return nil, errWindowHoldsSRF
		case proc.RetSet:
			return nil, &Error{Code: CodeInvalidFunctionDefinition, Message: "window functions cannot return sets"}
		}
		if err := ac.checkWindowCall(append(slices.Clone(args), aggFilter)); err != nil {
			return nil, err
		}
		winRef, err := ac.resolveWindowDef(fc.Over)
		if err != nil {
			return nil, err
		}
		// Derive collation for window function result.
		var winColl uint32
		if ac.catalog.typeCollation(retType) != 0 {
			winColl = resolveCollation(args...)
			if winColl == 0 {
				winColl = ac.catalog.typeCollation(retType)
			}
		}
		return &WindowFuncExpr{
			FuncOID:    proc.OID,
			FuncName:   funcName,
			ResultType: retType,
			Collation:  winColl,
			Args:       args,
			AggStar:    fc.AggStar,
			AggFilter:  aggFilter,
			WinRef:     winRef,
		}, nil
	}

	// Determine if this is an aggregate.
	if proc.Kind == PROKIND_AGGREGATE {
		switch {
		case ac.catalog.release.aggregateArgLimit && len(args) > funcMaxArgs-1:
			return nil, tooManyAggArgs
		case len(args) == 0 && !fc.AggStar && !fc.AggWithinGroup:
			return nil, starRequired
		case proc.RetSet:
			return nil, &Error{Code: CodeInvalidFunctionDefinition, Message: "aggregates cannot return sets"}
		case argNames != nil:
			return nil, &Error{Code: CodeFeatureNotSupported, Message: "aggregates cannot use named arguments"}
		}
		var aggColl uint32
		if ac.catalog.typeCollation(retType) != 0 {
			aggColl = resolveCollation(args...)
			if aggColl == 0 {
				aggColl = ac.catalog.typeCollation(retType)
			}
		}
		if !fc.AggWithinGroup {
			if err := matchAggOrderToArgs(args, aggOrder, fc.AggDistinct); err != nil {
				return nil, err
			}
		}
		agg := newAggExpr(fc, proc.OID, funcName, retType, aggColl, args, nDirect, aggOrder, aggFilter)
		if fc.AggDistinct && ac.strict() {
			for _, arg := range agg.Args {
				if typ := arg.exprType(); typ != UNKNOWNOID && !ac.catalog.hasOrderingOp(typ, "<") {
					return nil, errNoOrderingOp(ac.catalog.typeName(typ))
				}
			}
		}
		if err := ac.catalog.prepareAggSort(agg.AggOrder); err != nil {
			return nil, err
		}
		aggregated, direct := agg.Args, []AnalyzedExpr(nil)
		if agg.AggWithinGroup {
			aggregated, direct = nil, agg.Args
		}
		aggregated = append(slices.Clone(aggregated), agg.AggFilter)
		for _, sb := range agg.AggOrder {
			aggregated = append(aggregated, sb.Expr)
		}
		if agg.LevelsUp, err = ac.callLevel("aggregate functions", aggregated, direct); err != nil {
			return nil, err
		}
		return agg, nil
	}

	// Determine result collation: if result type is collatable, derive from args.
	var funcColl uint32
	if ac.catalog.typeCollation(retType) != 0 {
		funcColl = resolveCollation(args...)
		if funcColl == 0 {
			funcColl = ac.catalog.typeCollation(retType)
		}
	}

	if !fc.FuncVariadic && argNames == nil {
		var folded bool
		if args, folded, err = ac.catalog.foldVariadicArgs(proc, args, argTypes); err != nil {
			return nil, err
		}
		funcVariadic = funcVariadic || folded
	}

	return &FuncCallExpr{
		FuncOID:      proc.OID,
		FuncName:     funcName,
		ResultType:   retType,
		ResultTypMod: -1,
		Collation:    funcColl,
		Args:         args,
		SQLSyntax:    nodes.CoercionForm(fc.FuncFormat) == nodes.COERCE_SQL_SYNTAX,
		FuncVariadic: funcVariadic,
	}, nil
}

// lenientCalls reports whether a call keeps what the catalog cannot settle
// of its routine rather than refuse it, as a definition the server holds,
// or a query analyzed for what it reads, does: an argument of unknown type
// there may be a call of a function the catalog does not know.
func (ac *analyzeCtx) lenientCalls() bool {
	return !ac.strict() || ac.opts.OpaqueUnknownFunctions
}

// foldVariadicArgs gathers the trailing arguments of a variadic call written
// without VARIADIC into the array its variadic parameter takes, unless the
// parameter is VARIADIC "any", and reports whether it did. Such a call is
// then a VARIADIC call, so its text names the array: vf(1, 2) is written
// vf(VARIADIC ARRAY[1, 2]), as pg_get_viewdef writes it. The elements are
// the arguments coerced to the element type; a polymorphic one is settled
// from the arguments as the result type is.
//
// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn
func (c *Catalog) foldVariadicArgs(proc *BuiltinProc, args []AnalyzedExpr, argTypes []uint32) ([]AnalyzedExpr, bool, error) {
	n := int(proc.NArgs)
	if proc.Variadic == 0 || proc.Variadic == ANYOID || n == 0 || len(args) < n {
		return args, false, nil
	}
	vargs := slices.Clone(args[n-1:])
	elem := c.resolvePolymorphicType(proc, argTypes, true, proc.Variadic)
	for i, arg := range vargs {
		if typ := arg.exprType(); typ != elem {
			coerced, err := c.coerceToTargetType(arg, typ, elem, 'i')
			if err != nil {
				return nil, false, err
			}
			vargs[i] = coerced
		}
	}
	arrayType := c.arrayTypeOf(elem)
	if arrayType == 0 {
		return nil, false, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find array type for data type %s", c.formatType(elem, -1))}
	}
	folded := append(slices.Clone(args[:n-1]), &ArrayExprQ{ElementType: elem, ArrayType: arrayType, Elements: vargs})
	return folded, true, nil
}

// newAggExpr builds the AggExpr of an aggregate call. For WITHIN GROUP, args
// holds the direct arguments followed by the ordering expressions, coerced to
// the aggregate's parameter types; those go back to their sort items.
func newAggExpr(fc *nodes.FuncCall, oid uint32, name string, retType, coll uint32, args []AnalyzedExpr, nDirect int, aggOrder []*AggSortBy, aggFilter AnalyzedExpr) *AggExpr {
	agg := &AggExpr{
		AggFuncOID:     oid,
		AggName:        name,
		ResultType:     retType,
		Collation:      coll,
		Args:           args,
		AggStar:        fc.AggStar,
		AggDistinct:    fc.AggDistinct,
		AggOrder:       aggOrder,
		AggWithinGroup: fc.AggWithinGroup,
		AggFilter:      aggFilter,
	}
	if fc.AggWithinGroup {
		for i, sb := range aggOrder {
			sb.Expr = args[nDirect+i]
		}
		agg.Args = args[:nDirect:nDirect]
	}
	return agg
}

// checkFuncCallClauses rejects the aggregate and window clauses a resolved
// function cannot take, so that none of them is silently dropped, as
// PostgreSQL does once it has found the routine. The clauses a window call
// cannot take are refused where it is built.
//
// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn
func (c *Catalog) checkFuncCallClauses(fc *nodes.FuncCall, name string, proc *BuiltinProc, aggKind byte, aggOrder []*AggSortBy, aggFilter AnalyzedExpr) error {
	wrongType := func(format string, a ...any) error {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf(format, a...)}
	}
	notSupported := func(format string, a ...any) error {
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(format, a...)}
	}
	switch proc.Kind {
	case PROKIND_AGGREGATE:
		switch {
		case aggKind == 'n' && fc.AggWithinGroup:
			return errNotOrderedSetAggregate(name)
		case aggKind != 'n' && !fc.AggWithinGroup:
			return wrongType("WITHIN GROUP is required for ordered-set aggregate %s", name)
		case aggKind != 'n' && fc.Over != nil:
			return notSupported("OVER is not supported for ordered-set aggregate %s", name)
		}
	case PROKIND_WINDOW:
		if fc.Over == nil {
			return wrongType("window function %s requires an OVER clause", name)
		}
		if fc.AggWithinGroup {
			return wrongType("window function %s cannot have WITHIN GROUP", name)
		}
	default:
		switch {
		case fc.AggStar:
			return wrongType("%s(*) specified, but %s is not an aggregate function", name, name)
		case fc.AggDistinct:
			return wrongType("DISTINCT specified, but %s is not an aggregate function", name)
		case fc.AggWithinGroup:
			return wrongType("WITHIN GROUP specified, but %s is not an aggregate function", name)
		case len(aggOrder) > 0:
			return wrongType("ORDER BY specified, but %s is not an aggregate function", name)
		case aggFilter != nil:
			return wrongType("FILTER specified, but %s is not an aggregate function", name)
		case fc.Over != nil && !c.isSignatureStandIn(proc.OID):
			// A stand-in built from a signature may be of a window
			// function, WINDOW being an attribute it does not know.
			return wrongType("OVER specified, but %s is not a window function nor an aggregate function", name)
		}
	}
	return nil
}

// checkOrderedSetArgs checks that an ordered-set or hypothetical-set
// aggregate call has the number of direct arguments the aggregate declares.
// A hypothetical-set aggregate whose direct and aggregated arguments are
// both variadic needs one direct argument per ordering column.
//
// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (AGGKIND_IS_ORDERED_SET)
func (c *Catalog) checkOrderedSetArgs(proc *BuiltinProc, name string, argTypes []uint32, nDirect, nOrder int) error {
	catDirect := c.aggNumDirectArgs(proc)
	if catDirect < 0 {
		return nil
	}
	pronargs := int(proc.NArgs)
	nvargs := nDirect + nOrder - pronargs + 1
	ok := nDirect == catDirect
	if proc.Variadic != 0 && catDirect >= pronargs {
		if c.aggKind(proc) == 'h' {
			ok = nvargs == 2*nOrder
		} else {
			ok = nvargs > nOrder
		}
	}
	if !ok {
		return c.errUndefinedFunction(name, argTypes)
	}
	return nil
}

// matchAggOrderToArgs resolves each ORDER BY expression of an aggregate call
// that is one of its arguments, ignoring the implicit casts the argument
// got, to that argument, as PostgreSQL sorts by the argument itself. With
// DISTINCT every ORDER BY expression must be an argument.
//
// pg: src/backend/parser/parse_agg.c — transformAggregateCall
// pg: src/backend/parser/parse_clause.c — findTargetlistEntrySQL99
func matchAggOrderToArgs(args []AnalyzedExpr, aggOrder []*AggSortBy, distinct bool) error {
	for _, sb := range aggOrder {
		found := false
		for _, arg := range args {
			if reflect.DeepEqual(sb.Expr, stripImplicitCoercions(arg)) {
				sb.Expr = arg
				found = true
				break
			}
		}
		if !found && distinct {
			return &Error{Code: CodeInvalidColumnReference, Message: "in an aggregate with DISTINCT, ORDER BY expressions must appear in argument list"}
		}
	}
	return nil
}

// unifyHypotheticalArgs coerces each hypothetical direct argument of a
// hypothetical-set aggregate call and its ordering column to their common
// type, preferring the ordering column's.
//
// pg: src/backend/parser/parse_func.c — unify_hypothetical_args
func (c *Catalog) unifyHypotheticalArgs(args []AnalyzedExpr, argTypes []uint32, nDirect int) error {
	nOrder := len(args) - nDirect
	nonHypothetical := nDirect - nOrder
	if nonHypothetical < 0 {
		return nil
	}
	for h := nonHypothetical; h < nDirect; h++ {
		a := nDirect + h - nonHypothetical
		common, err := c.selectCommonType([]AnalyzedExpr{args[a], args[h]}, "WITHIN GROUP")
		if err != nil {
			return err
		}
		for _, i := range []int{h, a} {
			if argTypes[i] == common {
				continue
			}
			if args[i], err = c.coerceToTargetType(args[i], argTypes[i], common, 'i'); err != nil {
				return err
			}
			argTypes[i] = common
		}
	}
	return nil
}

// prepareAggSort readies the ORDER BY items of an aggregate call for
// sorting: an unknown literal is sorted as text, and every item's type must
// have the ordering operator its direction uses.
//
// pg: src/backend/parser/parse_clause.c — addTargetToSortList
func (c *Catalog) prepareAggSort(aggOrder []*AggSortBy) error {
	for _, sb := range aggOrder {
		typ := sb.Expr.exprType()
		if typ == UNKNOWNOID {
			coerced, err := c.coerceToTargetType(sb.Expr, UNKNOWNOID, TEXTOID, 'i')
			if err != nil {
				return err
			}
			sb.Expr, typ = coerced, TEXTOID
		}
		if sb.UsingOp != 0 {
			continue
		}
		op := "<"
		if sb.Descending {
			op = ">"
		}
		if !c.hasOrderingOp(typ, op) {
			return errNoOrderingOp(c.typeName(typ))
		}
	}
	return nil
}

// hasOrderingOp reports whether a type can be sorted with op, < or >: it has
// the operator and a default btree operator class, or for an array its
// element type can be sorted. The catalog does not hold the classes
// PostgreSQL ships, so the built-in types whose < and > are not btree members
// are listed in builtinTypesWithoutBtreeOrder; a user-defined type with < is
// accepted, as is one whose default btree class CREATE OPERATOR CLASS made
// has op's strategy in its family, whatever the member is named.
//
// pg: src/backend/utils/cache/typcache.c — lookup_type_cache (TYPECACHE_LT_OPR, TYPECACHE_GT_OPR)
func (c *Catalog) hasOrderingOp(typ uint32, op string) bool {
	if t := c.typeByOID[typ]; t != nil && t.Category == 'A' && t.Elem != 0 {
		return c.hasOrderingOp(t.Elem, op)
	}
	if c.hasMadeDefaultBtreeOrder(typ, op) {
		return true
	}
	if builtinTypesWithoutBtreeOrder[typ] {
		return false
	}
	if rel := c.typeRelation(typ); rel != nil {
		return !slices.ContainsFunc(rel.Columns, func(col *Column) bool { return !c.hasOrderingOp(col.TypeOID, op) })
	}
	_, _, _, err := c.resolveOperator(opRef{name: op}, typ, typ, false)
	return err == nil
}

// hasMadeDefaultBtreeOrder reports whether a type, or the type a domain is
// over, has a default btree operator class CREATE OPERATOR CLASS made whose
// family holds op's strategy for the class's type, the operator the type
// cache reads, or is an extension's type, which may have one the extension's
// modeled script leaves out.
//
// pg: src/backend/utils/cache/typcache.c — lookup_type_cache (get_opfamily_member)
func (c *Catalog) hasMadeDefaultBtreeOrder(typ uint32, op string) bool {
	base := c.getBaseType(typ)
	if base >= FirstNormalObjectId && c.isExtensionMember(base) {
		return true
	}
	am := c.accessMethodByName["btree"]
	if am == nil {
		return false
	}
	// pg: src/include/access/stratnum.h — BTLessStrategyNumber, BTEqualStrategyNumber, BTGreaterStrategyNumber
	strategy := map[string]int{"<": 1, "=": 3, ">": 5}[op]
	for _, t := range []uint32{typ, base} {
		opc := c.opClassByKey[opClassKey{amOID: am.OID, typeOID: t}]
		if opc == nil {
			continue
		}
		if fam := c.opFamilies[opc.FamilyOID]; fam != nil && slices.ContainsFunc(fam.Members, func(m OpFamilyMember) bool {
			return !m.IsFunction && m.Number == strategy && m.Left == opc.TypeOID && m.Right == opc.TypeOID
		}) {
			return true
		}
	}
	return false
}

func errNoOrderingOp(typ string) error {
	return &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("could not identify an ordering operator for type %s", typ)}
}

// checkEqualityOp refuses a type whose values cannot be grouped.
//
// pg: src/backend/parser/parse_oper.c — get_sort_group_operators
func (c *Catalog) checkEqualityOp(typ uint32) error {
	if c.snapshot || typ == UNKNOWNOID || c.hasOrderingOp(typ, "=") {
		return nil
	}
	return &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("could not identify an equality operator for type %s", c.typeName(typ))}
}

// coerceToBoolean casts the expression of a boolean clause, such as FILTER,
// to boolean, or fails when it has no cast in assignment context or can
// return a set.
//
// pg: src/backend/parser/parse_coerce.c — coerce_to_boolean
func (c *Catalog) coerceToBoolean(expr AnalyzedExpr, construct string) (AnalyzedExpr, error) {
	typ := expr.exprType()
	if typ != BOOLOID {
		coerced, err := c.coerceToTargetTypeWithFormat(expr, typ, BOOLOID, 'a', 'i')
		if err != nil && typ == UNKNOWNOID {
			return nil, err // a literal boolean's input function refuses
		}
		if err != nil {
			return nil, &Error{Code: CodeDatatypeMismatch, Message: fmt.Sprintf("argument of %s must be type boolean, not type %s", construct, c.formatType(typ, -1))}
		}
		expr = coerced
	}
	if c.returnsSet(expr) {
		return nil, errDatatypeMismatch(fmt.Sprintf("argument of %s must not return a set", construct))
	}
	return expr, nil
}

// stripImplicitCoercions removes the implicit casts at the top of an
// expression.
//
// pg: src/backend/nodes/nodeFuncs.c — strip_implicit_coercions
func stripImplicitCoercions(e AnalyzedExpr) AnalyzedExpr {
	for {
		switch v := e.(type) {
		case *RelabelExpr:
			if v.Format != 'i' {
				return e
			}
			e = v.Arg
		case *CoerceViaIOExpr:
			if v.Format != 'i' {
				return e
			}
			e = v.Arg
		case *FuncCallExpr:
			if v.CoerceFormat != 'i' || len(v.Args) == 0 {
				return e
			}
			e = v.Args[0]
		default:
			return e
		}
	}
}

func errNotOrderedSetAggregate(name string) error {
	return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%s is not an ordered-set aggregate, so it cannot have WITHIN GROUP", name)}
}

// opaqueFuncCall analyzes a call to a function the catalog has no match for,
// under AnalyzeOptions.OpaqueUnknownFunctions. The call keeps its analyzed
// arguments and clauses; its function OID is 0 and its result type unknown.
func (ac *analyzeCtx) opaqueFuncCall(fc *nodes.FuncCall, name string, args []AnalyzedExpr, nDirect int, aggOrder []*AggSortBy, aggFilter AnalyzedExpr) (AnalyzedExpr, error) {
	if fc.Over != nil {
		if len(aggOrder) > 0 {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: "aggregate ORDER BY is not implemented for window functions"}
		}
		winRef, err := ac.resolveWindowDef(fc.Over)
		if err != nil {
			return nil, err
		}
		return &WindowFuncExpr{
			FuncName:   name,
			ResultType: UNKNOWNOID,
			Args:       args,
			AggStar:    fc.AggStar,
			AggFilter:  aggFilter,
			WinRef:     winRef,
		}, nil
	}
	if fc.AggStar || fc.AggDistinct || len(aggOrder) > 0 || aggFilter != nil {
		return newAggExpr(fc, 0, name, UNKNOWNOID, 0, args, nDirect, aggOrder, aggFilter), nil
	}
	return &FuncCallExpr{
		FuncName:     name,
		ResultType:   UNKNOWNOID,
		ResultTypMod: -1,
		Args:         args,
	}, nil
}

// transformAExpr transforms an operator expression.
//
// pg: src/backend/parser/parse_expr.c — transformAExprOp
func (ac *analyzeCtx) transformAExpr(ae *nodes.A_Expr) (AnalyzedExpr, error) {
	// Handle special A_Expr kinds before normal operator resolution.
	// pg: src/backend/parser/parse_expr.c — transformExprRecurse (A_Expr cases)
	switch ae.Kind {
	case nodes.AEXPR_NULLIF:
		return ac.transformNullIf(ae)
	case nodes.AEXPR_IN:
		return ac.transformAExprIn(ae)
	case nodes.AEXPR_BETWEEN, nodes.AEXPR_NOT_BETWEEN:
		return ac.transformBetween(ae)
	case nodes.AEXPR_BETWEEN_SYM, nodes.AEXPR_NOT_BETWEEN_SYM:
		return ac.transformBetween(ae)
	case nodes.AEXPR_DISTINCT, nodes.AEXPR_NOT_DISTINCT:
		return ac.transformDistinct(ae)
	case nodes.AEXPR_OP, nodes.AEXPR_LIKE, nodes.AEXPR_ILIKE, nodes.AEXPR_SIMILAR:
		// These all use normal operator resolution — fall through.
	case nodes.AEXPR_OVERLAPS:
		return ac.transformOverlaps(ae)
	case nodes.AEXPR_OP_ANY:
		return ac.transformAExprOpAny(ae)
	case nodes.AEXPR_OP_ALL:
		return ac.transformAExprOpAll(ae)
	}

	opName := opRefOf(ae.Name)

	if row, ok := ae.Lexpr.(*nodes.RowExpr); ok {
		if sl, ok := ae.Rexpr.(*nodes.SubLink); ok && nodes.SubLinkType(sl.SubLinkType) == nodes.EXPR_SUBLINK {
			return ac.transformSubLink(&nodes.SubLink{SubLinkType: int(nodes.ROWCOMPARE_SUBLINK), Testexpr: row, OperName: ae.Name, Subselect: sl.Subselect})
		}
	}
	srfs := ac.srfs
	var left AnalyzedExpr
	if ae.Lexpr != nil {
		var err error
		if left, err = ac.transformExpr(ae.Lexpr); err != nil {
			return nil, err
		}
	}
	right, err := ac.transformExpr(ae.Rexpr)
	if err != nil {
		return nil, err
	}
	return ac.compare(opName, left, right, srfs)
}

// makeOp resolves an operator on analyzed operands, left nil for a prefix
// operator, and coerces them to the types it takes. srfs is the number of
// set-returning calls analyzed before the operands, for an operator that
// returns a set.
//
// pg: src/backend/parser/parse_oper.c — make_op
func (ac *analyzeCtx) makeOp(opName opRef, left, right AnalyzedExpr, srfs int) (AnalyzedExpr, error) {
	var leftOID uint32
	if left != nil {
		leftOID = left.exprType()
	}
	rightOID := right.exprType()

	op, resolvedLeft, resolvedRight, err := ac.catalog.resolveOperator(opName, leftOID, rightOID, left == nil)
	if err != nil {
		return nil, err
	}

	resultType := op.Result
	if isPolymorphic(resultType) {
		_, _, resultType = ac.catalog.resolveOperTypes(op, resolvedLeft, resolvedRight)
	}
	// pg: src/backend/parser/parse_oper.c — make_op (INTERNALOID)
	if ac.catalog.release.internalCallsRefused && !ac.lenientCalls() {
		if op.Left == INTERNALOID || op.Right == INTERNALOID {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: `functions accepting type "internal" cannot be called explicitly`}
		}
		if resultType == INTERNALOID {
			return nil, &Error{Code: CodeFeatureNotSupported, Message: `functions returning type "internal" cannot be called explicitly`}
		}
	}

	// Insert coercions if needed.
	if left != nil && leftOID != resolvedLeft {
		left, err = ac.coerceToTargetType(left, leftOID, resolvedLeft, 'i', 'i')
		if err != nil {
			return nil, err
		}
	}
	if rightOID != resolvedRight {
		right, err = ac.coerceToTargetType(right, rightOID, resolvedRight, 'i', 'i')
		if err != nil {
			return nil, err
		}
	}

	// pg: src/backend/parser/parse_oper.c — make_op (opretset)
	if ac.catalog.operatorReturnsSet(op.OID) {
		if err := ac.checkSetReturningCall(srfs); err != nil {
			return nil, err
		}
	}

	// Determine result collation for operator.
	var opColl uint32
	if ac.catalog.typeCollation(resultType) != 0 {
		opColl = resolveCollation(left, right)
		if opColl == 0 {
			opColl = ac.catalog.typeCollation(resultType)
		}
	}

	return &OpExpr{
		OpOID:      op.OID,
		OpName:     op.Name,
		ResultType: resultType,
		Collation:  opColl,
		Left:       left,
		Right:      right,
	}, nil
}

// transformTypeCast transforms an explicit type cast.
//
// pg: src/backend/parser/parse_expr.c — transformTypeCast
func (ac *analyzeCtx) transformTypeCast(tc *nodes.TypeCast) (AnalyzedExpr, error) {
	// pg: src/backend/parser/parse_expr.c — transformTypeCast resolves the
	// target type first so empty ARRAY[] constructors know their target type.
	targetOID, targetTypMod, err := ac.catalog.resolveTypeName(tc.TypeName)
	if err != nil {
		return nil, err
	}
	// A shell type takes no value. (The catalog's stand-ins for composite
	// types a definition script names before it creates them are not
	// shells PostgreSQL could hold, and are cast to, as are the shells a
	// snapshot holds for its server's base types.)
	// pg: src/backend/parser/parse_type.c — typenameType
	if t := ac.catalog.typeByOID[targetOID]; ac.catalog.refusedShell(t) && t.Type == 'p' {
		return nil, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type %q is only a shell", typeNameAsWritten(tc.TypeName)), shell: true}
	}

	// An ARRAY[] cast to an array type, or a domain over one, builds that
	// array of its elements each cast to the element type.
	var arg AnalyzedExpr
	ae, isArr := tc.Arg.(*nodes.A_ArrayExpr)
	baseType, baseTypMod := targetOID, targetTypMod
	for dt := ac.catalog.domainTypes[baseType]; dt != nil; dt = ac.catalog.domainTypes[baseType] {
		baseType, baseTypMod = dt.BaseTypeOID, dt.BaseTypMod
	}
	if elem := ac.catalog.getArrayElementType(baseType); isArr && elem != 0 {
		arg, err = ac.transformArrayExpr(ae, baseType, elem, baseTypMod)
	} else {
		arg, err = ac.transformExpr(tc.Arg)
	}
	if err != nil {
		return nil, err
	}
	return ac.castTo(arg, targetOID, targetTypMod)
}

// castTo casts arg explicitly to targetOID with targetTypMod, as a cast
// written in the query does.
//
// pg: src/backend/parser/parse_coerce.c — coerce_to_target_type
func (ac *analyzeCtx) castTo(arg AnalyzedExpr, targetOID uint32, targetTypMod int32) (AnalyzedExpr, error) {
	// An untyped NULL takes the target type itself, as any untyped literal
	// does, unless the target is a domain; a typed one, such as
	// NULL::integer, is cast as any value of its type is, so
	// NULL::integer::date is refused.
	// pg: src/backend/parser/parse_coerce.c — coerce_type
	if c, ok := arg.(*ConstExpr); ok && c.IsNull && c.TypeOID == UNKNOWNOID && ac.catalog.getBaseType(targetOID) == targetOID {
		return &ConstExpr{
			TypeOID: targetOID,
			TypeMod: targetTypMod,
			IsNull:  true,
		}, nil
	}

	srcType := arg.exprType()
	if srcType == UNKNOWNOID {
		if ce, ok := arg.(*ConstExpr); ok && !ce.IsNull {
			if err := ac.catalog.validateLiteralForType(ce.Value, targetOID); err != nil {
				return nil, err
			}
		}
	}
	if srcType == targetOID {
		// Same type — may still need typmod coercion, unless arg has that
		// type modifier already.
		// pg: src/backend/parser/parse_coerce.c — coerce_type_typmod
		if targetTypMod != -1 && arg.exprTypMod() != targetTypMod {
			return &RelabelExpr{
				Arg:        arg,
				ResultType: targetOID,
				TypeMod:    targetTypMod,
				Format:     'e',
			}, nil
		}
		return arg, nil
	}

	result, err := ac.castExpr(arg, targetOID, 'e')
	if err != nil {
		return nil, err
	}
	// Apply typmod if present (e.g., varchar(50) → typmod=54).
	// pg: coerce_type_typmod applies length coercion after type coercion.
	if targetTypMod != -1 {
		switch r := result.(type) {
		case *ConstExpr:
			r.TypeMod = targetTypMod
		case *RelabelExpr:
			r.TypeMod = targetTypMod
		case *FuncCallExpr:
			r.ResultTypMod = targetTypMod
		case *CoerceViaIOExpr:
			// CoerceViaIO doesn't carry typmod directly; wrap in RelabelExpr.
			result = &RelabelExpr{
				Arg:        result,
				ResultType: targetOID,
				TypeMod:    targetTypMod,
				Format:     'i', // implicit
			}
		}
	}
	return result, nil
}

// castExpr casts an expression explicitly, writing the cast in format. A cast
// with no pathway is 42846 here; other callers of coerceToTargetType report
// their own 42804.
//
// pg: src/backend/parser/parse_coerce.c — coerce_type
func (ac *analyzeCtx) castExpr(expr AnalyzedExpr, target uint32, format byte) (AnalyzedExpr, error) {
	c, from := ac.catalog, expr.exprType()
	if from == RECORDOID && c.typeRelation(target) != nil {
		return ac.coerceRecordToComplex(expr, target, 'e', 'e')
	}
	if from != UNKNOWNOID && (target != RECORDOID || !c.IsBinaryCoercible(from, RECORDOID)) {
		if !c.CanCoerce(from, target, 'e') {
			return nil, &Error{Code: CodeCannotCoerce, Message: fmt.Sprintf("cannot cast type %s to %s", c.typeName(from), c.typeName(target))}
		}
	}
	return c.coerceToTargetTypeWithFormat(expr, from, target, 'e', format)
}

// coerceToTargetType coerces expr, of type from, to target in context,
// writing the coercion in format: a record to a composite type field by
// field, with a whole-row reference to a FROM item of this query read as
// its columns.
//
// pg: src/backend/parser/parse_coerce.c — coerce_to_target_type
func (ac *analyzeCtx) coerceToTargetType(expr AnalyzedExpr, from, target uint32, context, format byte) (AnalyzedExpr, error) {
	if from == RECORDOID && ac.catalog.typeRelation(target) != nil {
		return ac.coerceRecordToComplex(expr, target, context, format)
	}
	return ac.catalog.coerceToTargetTypeWithFormat(expr, from, target, context, format)
}

// coerceRecordToComplex coerces a record to target, a composite type or a
// domain over one, each field to its column's type in context. Only the
// fields of a ROW constructor and of a whole-row reference are known: any
// other record is refused, except a whole-row reference this context cannot
// read, which passes. A field that cannot be coerced is refused before the
// count of the fields is, and the coercion of one may refuse it on its own.
//
// pg: src/backend/parser/parse_coerce.c — coerce_record_to_complex
func (ac *analyzeCtx) coerceRecordToComplex(arg AnalyzedExpr, target uint32, context, format byte) (AnalyzedExpr, error) {
	c := ac.catalog
	refuse := func(detail string) error {
		return &Error{Code: CodeCannotCoerce, Message: fmt.Sprintf("cannot cast type record to %s%s", c.formatType(target, -1), detail)}
	}
	var fields []AnalyzedExpr
	if row, ok := arg.(*RowExprQ); ok {
		fields = row.Args
	} else if v, _ := ac.wholeRow(arg); v != nil {
		_, columns := ac.wholeRowColumns(arg)
		for _, column := range columns {
			fields = append(fields, column)
		}
	} else {
		if v, ok := arg.(*VarExpr); ok && v.AttNum == 0 || !ac.strict() {
			return &RelabelExpr{Arg: arg, ResultType: target, TypeMod: -1, Format: format}, nil
		}
		return nil, refuse("")
	}
	columns := c.typeRelation(target).Columns
	out := make([]AnalyzedExpr, len(columns))
	for i, col := range columns {
		if i == len(fields) {
			return nil, refuse("\nDetail: Input has too few columns.")
		}
		from := fields[i].exprType()
		if from != col.TypeOID && from != UNKNOWNOID && !c.CanCoerce(from, col.TypeOID, context) {
			return nil, refuse(fmt.Sprintf("\nDetail: Cannot cast type %s to %s in column %d.", c.formatType(from, -1), c.formatType(col.TypeOID, -1), i+1))
		}
		field, err := ac.coerceToTargetType(fields[i], from, col.TypeOID, context, 'i')
		if err != nil {
			return nil, err
		}
		out[i] = field
	}
	if len(fields) > len(columns) {
		return nil, refuse("\nDetail: Input has too many columns.")
	}
	return &RowExprQ{Args: out, ResultType: target, CastFormat: format}, nil
}

// transformBoolExpr transforms AND/OR/NOT expressions.
//
// pg: src/backend/parser/parse_expr.c — transformBoolExpr
func (ac *analyzeCtx) transformBoolExpr(be *nodes.BoolExpr) (AnalyzedExpr, error) {
	op := BoolAnd
	switch be.Boolop {
	case nodes.OR_EXPR:
		op = BoolOr
	case nodes.NOT_EXPR:
		op = BoolNot
	}

	var args []AnalyzedExpr
	if be.Args != nil {
		for _, a := range be.Args.Items {
			expr, err := ac.transformExpr(a)
			if err != nil {
				return nil, err
			}
			if expr, err = ac.toBoolean(expr, boolOpNames[op]); err != nil {
				return nil, err
			}
			args = append(args, expr)
		}
	}

	return &BoolExprQ{Op: op, Args: args}, nil
}

var boolOpNames = map[BoolOpType]string{BoolAnd: "AND", BoolOr: "OR", BoolNot: "NOT"}

// transformCaseExpr transforms a CASE expression.
//
// pg: src/backend/parser/parse_expr.c — transformCaseExpr
func (ac *analyzeCtx) transformCaseExpr(ce *nodes.CaseExpr) (AnalyzedExpr, error) {
	// Transform the CASE argument for simple CASE (CASE arg WHEN val THEN ...).
	// pg: src/backend/parser/parse_expr.c — transformCaseExpr
	srfs := ac.srfs
	var caseArg AnalyzedExpr
	if ce.Arg != nil {
		var err error
		caseArg, err = ac.transformExpr(ce.Arg)
		if err != nil {
			return nil, err
		}
	}

	var whens []*CaseWhenQ
	var resultExprs []AnalyzedExpr

	if ce.Args != nil {
		for _, a := range ce.Args.Items {
			cw, ok := a.(*nodes.CaseWhen)
			if !ok {
				continue
			}
			whenSRFs := ac.srfs
			cond, err := ac.transformExpr(cw.Expr)
			if err != nil {
				return nil, err
			}
			var eq *OpExpr
			if caseArg != nil {
				arg := caseArg
				if arg.exprType() == UNKNOWNOID {
					// An operand of unknown type is compared as text.
					text := &ConstExpr{TypeOID: TEXTOID, TypeMod: -1}
					if k, ok := arg.(*ConstExpr); ok {
						text.Value, text.IsNull = k.Value, k.IsNull
					}
					arg = text
				}
				cmp, err := ac.makeOp(opRef{name: "="}, arg, cond, whenSRFs)
				if err != nil && ac.strict() {
					return nil, err
				}
				eq, _ = cmp.(*OpExpr)
				// The comparison is a condition, which must be boolean and
				// return no set; the CASE operand it compares stands for a
				// placeholder there, whose set CASE refuses below.
				// pg: src/backend/parser/parse_expr.c — transformCaseExpr (coerce_to_boolean)
				if eq != nil && ac.strict() {
					probe := &OpExpr{OpOID: eq.OpOID, ResultType: eq.ResultType, Left: &ParamExpr{ParamType: eq.Left.exprType()}, Right: eq.Right}
					if _, err := ac.catalog.coerceToBoolean(probe, "CASE/WHEN"); err != nil {
						return nil, err
					}
				}
			}
			if caseArg == nil {
				if cond, err = ac.toBoolean(cond, "CASE/WHEN"); err != nil {
					return nil, err
				}
			}
			result, err := ac.transformExpr(cw.Result)
			if err != nil {
				return nil, err
			}
			whens = append(whens, &CaseWhenQ{Condition: cond, Result: result, eq: eq})
			resultExprs = append(resultExprs, result)
		}
	}

	// The default result comes first when the common type is selected, so
	// it is the most significant.
	var defResult AnalyzedExpr
	if ce.Defresult != nil {
		var err error
		defResult, err = ac.transformExpr(ce.Defresult)
		if err != nil {
			return nil, err
		}
		resultExprs = append([]AnalyzedExpr{defResult}, resultExprs...)
	} else {
		resultExprs = append([]AnalyzedExpr{&ConstExpr{TypeOID: UNKNOWNOID}}, resultExprs...)
	}

	common, err := ac.catalog.selectCommonType(resultExprs, "CASE")
	if err != nil {
		return nil, err
	}

	// Coerce the default result, then each branch's, to the common type.
	if defResult != nil {
		if defResult.exprType() != common {
			defResult, err = ac.catalog.coerceToCommonType(defResult, common, "CASE/ELSE")
			if err != nil {
				return nil, err
			}
		}
	} else {
		// PostgreSQL always adds an implicit ELSE NULL::resultType when
		// there is no ELSE clause.
		defResult = &ConstExpr{TypeOID: common, IsNull: true}
	}
	for i, w := range whens {
		if w.Result.exprType() != common {
			whens[i].Result, err = ac.catalog.coerceToCommonType(w.Result, common, "CASE/WHEN")
			if err != nil {
				return nil, err
			}
		}
	}

	if ac.srfs != srfs && ac.strict() {
		return nil, errSetReturningNotAllowed("CASE")
	}

	// Derive collation from all result expressions.
	var caseColl uint32
	if ac.catalog.typeCollation(common) != 0 {
		var allResults []AnalyzedExpr
		for _, w := range whens {
			allResults = append(allResults, w.Result)
		}
		if defResult != nil {
			allResults = append(allResults, defResult)
		}
		caseColl = resolveCollation(allResults...)
		if caseColl == 0 {
			caseColl = ac.catalog.typeCollation(common)
		}
	}

	return &CaseExprQ{
		Arg:        caseArg,
		When:       whens,
		Default:    defResult,
		ResultType: common,
		Collation:  caseColl,
	}, nil
}

// transformCoalesceExpr transforms a COALESCE expression.
//
// pg: src/backend/parser/parse_expr.c — transformCoalesceExpr
func (ac *analyzeCtx) transformCoalesceExpr(ce *nodes.CoalesceExpr) (AnalyzedExpr, error) {
	srfs := ac.srfs
	var args []AnalyzedExpr

	if ce.Args != nil {
		for _, a := range ce.Args.Items {
			expr, err := ac.transformExpr(a)
			if err != nil {
				return nil, err
			}
			args = append(args, expr)
		}
	}

	if ac.srfs != srfs && ac.strict() {
		return nil, errSetReturningNotAllowed("COALESCE")
	}

	common, err := ac.catalog.selectCommonType(args, "COALESCE")
	if err != nil {
		return nil, err
	}

	// Coerce args to common type.
	// pg: src/backend/parser/parse_expr.c — transformCoalesceExpr
	// PG coerces ALL args including UNKNOWN (string literals).
	for i, arg := range args {
		at := arg.exprType()
		if at != common {
			args[i], err = ac.catalog.coerceToCommonType(arg, common, "COALESCE")
			if err != nil {
				return nil, err
			}
		}
	}

	// Derive collation from args.
	var coalColl uint32
	if ac.catalog.typeCollation(common) != 0 {
		coalColl = resolveCollation(args...)
		if coalColl == 0 {
			coalColl = ac.catalog.typeCollation(common)
		}
	}

	return &CoalesceExprQ{Args: args, ResultType: common, Collation: coalColl}, nil
}

// transformSubLink transforms a subquery expression.
//
// pg: src/backend/parser/parse_expr.c — transformSubLink
func (ac *analyzeCtx) transformSubLink(sl *nodes.SubLink) (AnalyzedExpr, error) {
	if err := ac.checkSubquery(); err != nil {
		return nil, err
	}
	sub, ok := sl.Subselect.(*nodes.SelectStmt)
	if !ok {
		return nil, fmt.Errorf("subquery is not a SELECT")
	}
	query, err := ac.analyzeSubSelect(sub)
	if err != nil {
		return nil, err
	}
	output := nonJunkTargetEntries(query.TargetList)
	kind := nodes.SubLinkType(sl.SubLinkType)
	if kind == nodes.ANY_SUBLINK || kind == nodes.ALL_SUBLINK || kind == nodes.ROWCOMPARE_SUBLINK {
		return ac.compareSubLink(kind, sl, query, output)
	}
	out := &SubLinkExpr{SubLinkType: SubLinkExistsType, SubQuery: query, ResultType: BOOLOID}
	if kind == nodes.EXISTS_SUBLINK {
		return out, nil
	}
	if len(output) < 1 {
		return nil, &Error{Code: CodeSyntaxError, Message: "subquery must return a column"}
	}
	if len(output) > 1 {
		return nil, &Error{Code: CodeSyntaxError, Message: "subquery must return only one column"}
	}
	out.SubLinkType, out.ResultType = SubLinkExprType, output[0].Expr.exprType()
	if kind == nodes.ARRAY_SUBLINK {
		out.SubLinkType = SubLinkArrayType
		if arr := ac.catalog.findArrayType(out.ResultType); arr != 0 {
			out.ResultType = arr
		}
	}
	return out, nil
}

// compareSubLink analyzes an expression, or a row of them, compared with what
// a subquery returns: IN, op ANY, op ALL, and a row with a one-row subquery.
func (ac *analyzeCtx) compareSubLink(kind nodes.SubLinkType, sl *nodes.SubLink, query *Query, output []*TargetEntry) (AnalyzedExpr, error) {
	opName := opRef{name: "="}
	if sl.OperName != nil && len(sl.OperName.Items) > 0 {
		opName = opRefOf(sl.OperName)
	}
	test, err := ac.transformExpr(sl.Testexpr)
	if err != nil {
		return nil, err
	}
	left := []AnalyzedExpr{test}
	row, isRow := test.(*RowExprQ)
	if isRow {
		left = slices.Clone(row.Args)
	}
	if len(left) < len(output) {
		return nil, &Error{Code: CodeSyntaxError, Message: "subquery has too many columns"}
	}
	if len(left) > len(output) {
		return nil, &Error{Code: CodeSyntaxError, Message: "subquery has too few columns"}
	}
	if len(left) == 0 {
		return nil, &Error{Code: CodeFeatureNotSupported, Message: "cannot compare rows of zero length"}
	}
	out := &SubLinkExpr{SubLinkType: SubLinkAnyType, OpName: opName.name, SubQuery: query, ResultType: BOOLOID}
	switch kind {
	case nodes.ALL_SUBLINK:
		out.SubLinkType = SubLinkAllType
	case nodes.ROWCOMPARE_SUBLINK:
		out.SubLinkType = SubLinkRowCompareType
	}
	for i, te := range output {
		op, err := ac.rowCompareOp(opName, left[i], &ParamExpr{ParamType: te.Expr.exprType()})
		if err != nil {
			return nil, err
		}
		left[i] = op.Left
		out.OpOIDs = append(out.OpOIDs, op.OpOID)
	}
	out.TestExpr = left[0]
	if isRow {
		out.TestExpr = &RowExprQ{Args: left, ResultType: row.ResultType}
	}
	return out, nil
}

// transformNullTest transforms IS [NOT] NULL.
//
// pg: src/backend/parser/parse_expr.c — transformNullTest (simplified)
func (ac *analyzeCtx) transformNullTest(nt *nodes.NullTest) (AnalyzedExpr, error) {
	arg, err := ac.transformExpr(nt.Arg)
	if err != nil {
		return nil, err
	}

	return &NullTestExpr{
		Arg:    arg,
		IsNull: nt.Nulltesttype == nodes.IS_NULL,
	}, nil
}

// analyzeSubSelect analyzes a subquery SELECT with parent context for correlation.
//
// pg: src/backend/parser/analyze.c — transformSelectStmt (with parent pstate)
func (ac *analyzeCtx) analyzeSubSelect(stmt *nodes.SelectStmt) (*Query, error) {
	return ac.analyzeSubSelectWithOptions(stmt, false)
}

func (ac *analyzeCtx) analyzeSubSelectWithOptions(stmt *nodes.SelectStmt, disallowParentCols bool) (*Query, error) {
	if rule := ac.ruleRows(); disallowParentCols && len(rule) > 0 {
		// A rule's OLD and NEW are not among the FROM items, whose columns
		// take LATERAL to read.
		scope := ac.scope
		ac.see(rule...)
		defer func() { ac.scope, ac.scopeVisible = scope, nil }()
		disallowParentCols = false
	}
	return ac.subContext(disallowParentCols).analyzeSelect(stmt)
}

// transformMinMaxExpr transforms a GREATEST/LEAST expression.
//
// pg: src/backend/parser/parse_expr.c — transformMinMaxExpr
func (ac *analyzeCtx) transformMinMaxExpr(mme *nodes.MinMaxExpr) (AnalyzedExpr, error) {
	var args []AnalyzedExpr

	if mme.Args != nil {
		for _, a := range mme.Args.Items {
			expr, err := ac.transformExpr(a)
			if err != nil {
				return nil, err
			}
			args = append(args, expr)
		}
	}

	mmContext := "GREATEST"
	if mme.Op == nodes.IS_LEAST {
		mmContext = "LEAST"
	}
	common, err := ac.catalog.selectCommonType(args, mmContext)
	if err != nil {
		return nil, err
	}

	// Coerce args to common type.
	for i, arg := range args {
		at := arg.exprType()
		if at != common {
			args[i], err = ac.catalog.coerceToCommonType(arg, common, mmContext)
			if err != nil {
				return nil, err
			}
		}
	}

	op := MinMaxGreatest
	if mme.Op == nodes.IS_LEAST {
		op = MinMaxLeast
	}

	// Derive collation from args.
	var mmColl uint32
	if ac.catalog.typeCollation(common) != 0 {
		mmColl = resolveCollation(args...)
		if mmColl == 0 {
			mmColl = ac.catalog.typeCollation(common)
		}
	}

	return &MinMaxExprQ{
		Op:         op,
		Args:       args,
		ResultType: common,
		Collation:  mmColl,
	}, nil
}

// transformBooleanTest transforms IS [NOT] TRUE/FALSE/UNKNOWN.
//
// pg: src/backend/parser/parse_expr.c — transformBooleanTest
func (ac *analyzeCtx) transformBooleanTest(bt *nodes.BooleanTest) (AnalyzedExpr, error) {
	arg, err := ac.transformExpr(bt.Arg)
	if err != nil {
		return nil, err
	}

	var testType BoolTestType
	switch bt.Booltesttype {
	case nodes.IS_TRUE:
		testType = BoolIsTrue
	case nodes.IS_NOT_TRUE:
		testType = BoolIsNotTrue
	case nodes.IS_FALSE:
		testType = BoolIsFalse
	case nodes.IS_NOT_FALSE:
		testType = BoolIsNotFalse
	case nodes.IS_UNKNOWN:
		testType = BoolIsUnknown
	case nodes.IS_NOT_UNKNOWN:
		testType = BoolIsNotUnknown
	}
	if arg, err = ac.toBoolean(arg, boolTestNames[testType]); err != nil {
		return nil, err
	}

	return &BooleanTestExpr{
		Arg:      arg,
		TestType: testType,
	}, nil
}

var boolTestNames = map[BoolTestType]string{
	BoolIsTrue: "IS TRUE", BoolIsNotTrue: "IS NOT TRUE", BoolIsFalse: "IS FALSE",
	BoolIsNotFalse: "IS NOT FALSE", BoolIsUnknown: "IS UNKNOWN", BoolIsNotUnknown: "IS NOT UNKNOWN",
}

// transformSQLValueFunction transforms CURRENT_DATE, CURRENT_TIMESTAMP, etc.
//
// pg: src/backend/parser/parse_expr.c — transformSQLValueFunction
func (ac *analyzeCtx) transformSQLValueFunction(svf *nodes.SQLValueFunction) (AnalyzedExpr, error) {
	var op SVFOp
	var typeOID uint32
	typMod := int32(-1)

	switch svf.Op {
	case nodes.SVFOP_CURRENT_DATE:
		op = SVFCurrentDate
		typeOID = DATEOID
	case nodes.SVFOP_CURRENT_TIME:
		op = SVFCurrentTime
		typeOID = TIMETZOID
	case nodes.SVFOP_CURRENT_TIME_N:
		op = SVFCurrentTimeN
		typeOID = TIMETZOID
		typMod = int32(svf.Typmod)
	case nodes.SVFOP_CURRENT_TIMESTAMP:
		op = SVFCurrentTimestamp
		typeOID = TIMESTAMPTZOID
	case nodes.SVFOP_CURRENT_TIMESTAMP_N:
		op = SVFCurrentTimestampN
		typeOID = TIMESTAMPTZOID
		typMod = int32(svf.Typmod)
	case nodes.SVFOP_LOCALTIME:
		op = SVFLocaltime
		typeOID = TIMEOID
	case nodes.SVFOP_LOCALTIME_N:
		op = SVFLocaltimeN
		typeOID = TIMEOID
		typMod = int32(svf.Typmod)
	case nodes.SVFOP_LOCALTIMESTAMP:
		op = SVFLocaltimestamp
		typeOID = TIMESTAMPOID
	case nodes.SVFOP_LOCALTIMESTAMP_N:
		op = SVFLocaltimestampN
		typeOID = TIMESTAMPOID
		typMod = int32(svf.Typmod)
	case nodes.SVFOP_CURRENT_ROLE:
		op = SVFCurrentRole
		typeOID = NAMEOID
	case nodes.SVFOP_CURRENT_USER:
		op = SVFCurrentUser
		typeOID = NAMEOID
	case nodes.SVFOP_USER:
		op = SVFUser
		typeOID = NAMEOID
	case nodes.SVFOP_SESSION_USER:
		op = SVFSessionUser
		typeOID = NAMEOID
	case nodes.SVFOP_CURRENT_CATALOG:
		op = SVFCurrentCatalog
		typeOID = NAMEOID
	case nodes.SVFOP_CURRENT_SCHEMA:
		op = SVFCurrentSchema
		typeOID = NAMEOID
	default:
		return nil, fmt.Errorf("unrecognized SQLValueFunction op: %d", svf.Op)
	}

	return &SQLValueFuncExpr{
		Op:      op,
		TypeOID: typeOID,
		TypeMod: typMod,
	}, nil
}

// transformNullIf transforms a NULLIF(a, b) expression: a = b, which must
// yield boolean and return no set, valued as its first operand.
//
// pg: src/backend/parser/parse_expr.c — transformAExprNullIf
func (ac *analyzeCtx) transformNullIf(ae *nodes.A_Expr) (AnalyzedExpr, error) {
	left, err := ac.transformExpr(ae.Lexpr)
	if err != nil {
		return nil, err
	}
	right, err := ac.transformExpr(ae.Rexpr)
	if err != nil {
		return nil, err
	}
	e, err := ac.makeOp(opRef{name: "="}, left, right, ac.srfs)
	if err != nil {
		return nil, err
	}
	op := e.(*OpExpr)
	if err := ac.checkEqualityConstruct(op, "NULLIF"); err != nil {
		return nil, err
	}
	return &NullIfExprQ{
		OpOID:      op.OpOID,
		Args:       []AnalyzedExpr{op.Left, op.Right},
		ResultType: op.Left.exprType(),
	}, nil
}

// checkEqualityConstruct refuses the = operator of NULLIF or IS DISTINCT FROM
// when it yields other than boolean or returns a set.
//
// pg: src/backend/parser/parse_expr.c — transformAExprNullIf, make_distinct_op
func (ac *analyzeCtx) checkEqualityConstruct(op *OpExpr, construct string) error {
	if op.ResultType != BOOLOID {
		return errDatatypeMismatch(construct + " requires = operator to yield boolean")
	}
	if ac.catalog.operatorReturnsSet(op.OpOID) {
		return errDatatypeMismatch(construct + " must not return a set")
	}
	return nil
}

// makeScalarArrayOp builds a ScalarArrayOpExpr from a scalar and an array expression.
// This is the shared core for IN-list, = ANY(array), and op ALL(array).
//
// pg: src/backend/parser/parse_oper.c — make_scalar_array_op
func (ac *analyzeCtx) makeScalarArrayOp(opName opRef, useOr bool,
	left, right AnalyzedExpr) (AnalyzedExpr, error) {
	leftOID := left.exprType()
	rightOID := right.exprType()

	// The operator takes the array's element type on the right; an untyped
	// literal stays unknown.
	elemOID := uint32(UNKNOWNOID)
	if rightOID != UNKNOWNOID {
		if elemOID = ac.catalog.getBaseElementType(rightOID); elemOID == 0 {
			return nil, &Error{Code: CodeWrongObjectType, Message: "op ANY/ALL (array) requires array on right side"}
		}
	}

	// Resolve operator on element types (not array types).
	op, resolvedLeft, resolvedRight, err := ac.catalog.resolveOperator(opName, leftOID, elemOID, false)
	if err != nil {
		return nil, err
	}
	resultType := op.Result
	if isPolymorphic(resultType) {
		_, _, resultType = ac.catalog.resolveOperTypes(op, resolvedLeft, resolvedRight)
	}
	if resultType != BOOLOID {
		return nil, &Error{Code: CodeWrongObjectType, Message: "op ANY/ALL (array) requires operator to yield boolean"}
	}
	if ac.catalog.operatorReturnsSet(op.OID) {
		return nil, &Error{Code: CodeWrongObjectType, Message: "op ANY/ALL (array) requires operator not to return a set"}
	}

	// The array is coerced to the array of the type the operator takes on
	// the right, which must exist; one it takes as polymorphic is taken as
	// it is.
	arrayType := rightOID
	if !isPolymorphic(op.Right) {
		if arrayType = ac.catalog.findArrayType(resolvedRight); arrayType == 0 {
			return nil, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find array type for data type %s", ac.catalog.FormatType(resolvedRight, -1))}
		}
	}

	// Coerce left argument if needed.
	if leftOID != resolvedLeft {
		left, err = ac.coerceToTargetType(left, leftOID, resolvedLeft, 'i', 'i')
		if err != nil {
			return nil, err
		}
	}
	if arrayType != rightOID {
		right, err = ac.coerceToTargetType(right, rightOID, arrayType, 'i', 'i')
		if err != nil {
			return nil, err
		}
	}

	return &ScalarArrayOpExpr{
		OpOID:  op.OID,
		OpName: op.Name,
		UseOr:  useOr,
		Left:   left,
		Right:  right,
	}, nil
}

// transformAExprIn transforms IN and NOT IN over a list. Constant items, two
// or more of a common type, become one array to compare with; every other item
// is compared on its own.
//
// pg: src/backend/parser/parse_expr.c — transformAExprIn
func (ac *analyzeCtx) transformAExprIn(ae *nodes.A_Expr) (AnalyzedExpr, error) {
	opName := opRefOf(ae.Name)
	isIn := opName.name == "=" // IN is = ANY, NOT IN is <> ALL
	left, err := ac.transformExpr(ae.Lexpr)
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{ae.Rexpr}
	if list, ok := ae.Rexpr.(*nodes.List); ok {
		items = list.Items
	}
	var constant, each []AnalyzedExpr
	for _, item := range items {
		expr, err := ac.transformExpr(item)
		if err != nil {
			return nil, err
		}
		if readsThisLevel(expr) {
			each = append(each, expr)
		} else {
			constant = append(constant, expr)
		}
	}

	var out AnalyzedExpr
	elemType, _ := ac.catalog.selectCommonType(append([]AnalyzedExpr{left}, constant...), "")
	arrayType := ac.catalog.findArrayType(elemType)
	if len(constant) > 1 && elemType != 0 && elemType != RECORDOID && ac.catalog.getBaseElementType(arrayType) != 0 {
		for i, elem := range constant {
			if constant[i], err = ac.coerceToTargetType(elem, elem.exprType(), elemType, 'i', 'i'); err != nil {
				return nil, err
			}
		}
		out, err = ac.makeScalarArrayOp(opName, isIn, left, &ArrayExprQ{ElementType: elemType, ArrayType: arrayType, Elements: constant})
		if err != nil {
			return nil, err
		}
	} else {
		each = append(constant, each...)
	}
	for _, item := range each {
		test, err := ac.compare(opName, left, item, ac.srfs)
		if err != nil {
			return nil, err
		}
		// pg: src/backend/parser/parse_expr.c — transformAExprIn (coerce_to_boolean)
		if test, err = ac.toBoolean(test, "IN"); err != nil {
			return nil, err
		}
		switch {
		case out == nil:
			out = test
		case isIn:
			out = &BoolExprQ{Op: BoolOr, Args: []AnalyzedExpr{out, test}}
		default:
			out = &BoolExprQ{Op: BoolAnd, Args: []AnalyzedExpr{out, test}}
		}
	}
	return out, nil
}

// compare applies an operator to two expressions, column by column to two
// rows. srfs is the number of set-returning calls analyzed before the
// operands.
//
// pg: src/backend/parser/parse_expr.c — transformAExprOp, make_row_comparison_op
func (ac *analyzeCtx) compare(opName opRef, left, right AnalyzedExpr, srfs int) (AnalyzedExpr, error) {
	l, lok := left.(*RowExprQ)
	r, rok := right.(*RowExprQ)
	if !lok || !rok {
		return ac.makeOp(opName, left, right, srfs)
	}
	if len(l.Args) != len(r.Args) {
		return nil, &Error{Code: CodeSyntaxError, Message: "unequal number of entries in row expressions"}
	}
	if len(l.Args) == 0 {
		return nil, &Error{Code: CodeFeatureNotSupported, Message: "cannot compare rows of zero length"}
	}
	cmp := &RowCompareExprQ{}
	var ops []AnalyzedExpr
	for i := range l.Args {
		op, err := ac.rowCompareOp(opName, l.Args[i], r.Args[i])
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
		cmp.LArgs = append(cmp.LArgs, op.Left)
		cmp.RArgs = append(cmp.RArgs, op.Right)
		cmp.OpNos = append(cmp.OpNos, op.OpOID)
	}
	if len(ops) == 1 {
		return ops[0], nil
	}
	if cmp.RCType = opNameToRowCompareType(opName.name); cmp.RCType == 0 {
		return nil, &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("could not determine interpretation of row comparison operator %s", opName.name)}
	}
	switch cmp.RCType {
	case RowCompareEQ:
		return &BoolExprQ{Op: BoolAnd, Args: ops}, nil
	case RowCompareNE:
		return &BoolExprQ{Op: BoolOr, Args: ops}, nil
	}
	return cmp, nil
}

// rowCompareOp applies the operator of a row comparison to one pair of its
// columns. It must yield boolean, not by a cast, and neither it nor its
// operands may return a set.
//
// pg: src/backend/parser/parse_expr.c — make_row_comparison_op
func (ac *analyzeCtx) rowCompareOp(opName opRef, left, right AnalyzedExpr) (*OpExpr, error) {
	e, err := ac.makeOp(opName, left, right, ac.srfs)
	if err != nil {
		return nil, err
	}
	op := e.(*OpExpr)
	if op.ResultType != BOOLOID {
		return nil, errDatatypeMismatch(fmt.Sprintf("row comparison operator must yield type boolean, not type %s", ac.catalog.FormatType(op.ResultType, -1)))
	}
	if ac.catalog.returnsSet(op) {
		return nil, errDatatypeMismatch("row comparison operator must not return a set")
	}
	return op, nil
}

// transformBetween rewrites BETWEEN to the comparisons it stands for.
//
// pg: src/backend/parser/parse_expr.c — transformAExprBetween
func (ac *analyzeCtx) transformBetween(ae *nodes.A_Expr) (AnalyzedExpr, error) {
	bounds, ok := ae.Rexpr.(*nodes.List)
	if !ok || len(bounds.Items) != 2 {
		return nil, fmt.Errorf("BETWEEN requires exactly 2 arguments on the right side")
	}
	a, b, c := ae.Lexpr, bounds.Items[0], bounds.Items[1]
	pair := func(bool2 nodes.BoolExprType, op1 string, r1 nodes.Node, op2 string, r2 nodes.Node) nodes.Node {
		cmp := func(op string, r nodes.Node) nodes.Node {
			return &nodes.A_Expr{Kind: nodes.AEXPR_OP, Name: &nodes.List{Items: []nodes.Node{&nodes.String{Str: op}}}, Lexpr: a, Rexpr: r}
		}
		return &nodes.BoolExpr{Boolop: bool2, Args: &nodes.List{Items: []nodes.Node{cmp(op1, r1), cmp(op2, r2)}}}
	}
	within := pair(nodes.AND_EXPR, ">=", b, "<=", c)
	outside := pair(nodes.OR_EXPR, "<", b, ">", c)
	switch ae.Kind {
	case nodes.AEXPR_NOT_BETWEEN:
		return ac.transformExpr(outside)
	case nodes.AEXPR_BETWEEN_SYM:
		return ac.transformExpr(&nodes.BoolExpr{Boolop: nodes.OR_EXPR, Args: &nodes.List{Items: []nodes.Node{within, pair(nodes.AND_EXPR, ">=", c, "<=", b)}}})
	case nodes.AEXPR_NOT_BETWEEN_SYM:
		return ac.transformExpr(&nodes.BoolExpr{Boolop: nodes.AND_EXPR, Args: &nodes.List{Items: []nodes.Node{outside, pair(nodes.OR_EXPR, "<", c, ">", b)}}})
	}
	return ac.transformExpr(within)
}

// transformDistinct transforms IS [NOT] DISTINCT FROM.
//
// pg: src/backend/parser/parse_expr.c — transformAExprDistinct
func (ac *analyzeCtx) transformDistinct(ae *nodes.A_Expr) (AnalyzedExpr, error) {
	left, err := ac.transformExpr(ae.Lexpr)
	if err != nil {
		return nil, err
	}
	right, err := ac.transformExpr(ae.Rexpr)
	if err != nil {
		return nil, err
	}
	isNot := ae.Kind == nodes.AEXPR_NOT_DISTINCT
	for _, side := range [][2]AnalyzedExpr{{right, left}, {left, right}} {
		if c, ok := side[0].(*ConstExpr); ok && c.IsNull && c.TypeOID == UNKNOWNOID {
			return &NullTestExpr{Arg: side[1], IsNull: isNot, FromDistinct: true}, nil
		}
	}
	out, err := ac.distinct(left, right)
	if err != nil {
		return nil, err
	}
	if isNot {
		out = &BoolExprQ{Op: BoolNot, Args: []AnalyzedExpr{out}}
	}
	return out, nil
}

// pg: src/backend/parser/parse_expr.c — make_row_distinct_op, make_distinct_op
func (ac *analyzeCtx) distinct(left, right AnalyzedExpr) (AnalyzedExpr, error) {
	l, lok := left.(*RowExprQ)
	r, rok := right.(*RowExprQ)
	if !lok || !rok {
		e, err := ac.makeOp(opRef{name: "="}, left, right, ac.srfs)
		if err != nil {
			return nil, err
		}
		op := e.(*OpExpr)
		if err := ac.checkEqualityConstruct(op, "IS DISTINCT FROM"); err != nil {
			return nil, err
		}
		return &DistinctExprQ{OpOID: op.OpOID, OpName: op.OpName, ResultType: BOOLOID, Left: op.Left, Right: op.Right}, nil
	}
	if len(l.Args) != len(r.Args) {
		return nil, &Error{Code: CodeSyntaxError, Message: "unequal number of entries in row expressions"}
	}
	var out AnalyzedExpr
	for i := range l.Args {
		d, err := ac.distinct(l.Args[i], r.Args[i])
		if err != nil {
			return nil, err
		}
		if out != nil {
			d = &BoolExprQ{Op: BoolOr, Args: []AnalyzedExpr{out, d}}
		}
		out = d
	}
	if out == nil {
		out = &ConstExpr{TypeOID: BOOLOID, TypeMod: -1, Value: "false"}
	}
	return out, nil
}

// transformAExprOpAny transforms op ANY (array) expressions.
//
// pg: src/backend/parser/parse_expr.c — transformAExprOpAny
func (ac *analyzeCtx) transformAExprOpAny(ae *nodes.A_Expr) (AnalyzedExpr, error) {
	left, err := ac.transformExpr(ae.Lexpr)
	if err != nil {
		return nil, err
	}
	right, err := ac.transformExpr(ae.Rexpr)
	if err != nil {
		return nil, err
	}

	opName := opRefOf(ae.Name)

	return ac.makeScalarArrayOp(opName, true, left, right)
}

// transformAExprOpAll transforms op ALL (array) expressions.
//
// pg: src/backend/parser/parse_expr.c — transformAExprOpAll
func (ac *analyzeCtx) transformAExprOpAll(ae *nodes.A_Expr) (AnalyzedExpr, error) {
	left, err := ac.transformExpr(ae.Lexpr)
	if err != nil {
		return nil, err
	}
	right, err := ac.transformExpr(ae.Rexpr)
	if err != nil {
		return nil, err
	}

	opName := opRefOf(ae.Name)

	return ac.makeScalarArrayOp(opName, false, left, right)
}

// transformAArrayExpr analyzes an ARRAY[] constructor no cast names a type
// for.
func (ac *analyzeCtx) transformAArrayExpr(ae *nodes.A_ArrayExpr) (AnalyzedExpr, error) {
	return ac.transformArrayExpr(ae, 0, 0, -1)
}

// transformArrayExpr analyzes an ARRAY[] constructor. Cast to arrayType, of
// elemType, each element is cast to elemType with typmod, or to arrayType
// when the array has dimensions of arrays; otherwise the elements take their
// common type. An element that is an array, ARRAY[] or not, makes the array
// one of several dimensions, of that array type.
//
// pg: src/backend/parser/parse_expr.c — transformArrayExpr
func (ac *analyzeCtx) transformArrayExpr(ae *nodes.A_ArrayExpr, arrayType, elemType uint32, typmod int32) (AnalyzedExpr, error) {
	c := ac.catalog
	var elems []AnalyzedExpr
	multidims := false
	if ae.Elements != nil {
		for _, item := range ae.Elements.Items {
			if sub, ok := item.(*nodes.A_ArrayExpr); ok {
				expr, err := ac.transformArrayExpr(sub, arrayType, elemType, typmod)
				if err != nil {
					return nil, err
				}
				elems = append(elems, expr)
				multidims = true
				continue
			}
			expr, err := ac.transformExpr(item)
			if err != nil {
				return nil, err
			}
			if t := expr.exprType(); t != INT2VECTOROID && t != OIDVECTOROID && c.typeIsArray(t) {
				multidims = true
			}
			elems = append(elems, expr)
		}
	}

	if arrayType != 0 {
		target := elemType
		if multidims {
			target, typmod = arrayType, -1
		}
		for i, elem := range elems {
			var err error
			if elems[i], err = ac.castTo(elem, target, typmod); err != nil {
				return nil, err
			}
		}
		return &ArrayExprQ{ElementType: elemType, ArrayType: arrayType, Elements: elems}, nil
	}

	if len(elems) == 0 {
		return nil, &Error{Code: CodeIndeterminateDatatype, Message: "cannot determine type of empty array"}
	}
	common, err := c.selectCommonType(elems, "ARRAY")
	if err != nil {
		return nil, err
	}
	if multidims {
		arrayType, elemType = common, c.getArrayElementType(common)
		if elemType == 0 {
			return nil, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find element type for data type %s", c.typeName(common))}
		}
	} else {
		arrayType, elemType = c.findArrayType(common), common
		if arrayType == 0 {
			return nil, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("could not find array type for data type %s", c.typeName(common))}
		}
	}
	for i, elem := range elems {
		if et := elem.exprType(); et != common {
			if elems[i], err = ac.coerceToTargetType(elem, et, common, 'i', 'i'); err != nil {
				return nil, err
			}
		}
	}
	return &ArrayExprQ{ElementType: elemType, ArrayType: arrayType, Elements: elems}, nil
}

// transformExprList transforms the expressions of a row, where t.* stands for
// the columns of t.
//
// pg: src/backend/parser/parse_target.c — transformExpressionList
func (ac *analyzeCtx) transformExprList(items []nodes.Node) ([]AnalyzedExpr, error) {
	var out []AnalyzedExpr
	for _, item := range items {
		star := false
		switch v := item.(type) {
		case *nodes.ColumnRef:
			star = isStar(v)
		case *nodes.A_Indirection:
			if v.Indirection != nil && len(v.Indirection.Items) > 0 {
				_, star = v.Indirection.Items[len(v.Indirection.Items)-1].(*nodes.A_Star)
			}
		}
		if !star {
			expr, err := ac.transformExpr(item)
			if err != nil {
				return nil, err
			}
			out = append(out, expr)
			continue
		}
		columns, err := ac.transformTargetEntry(&nodes.ResTarget{Val: item}, 0)
		if err != nil {
			return nil, err
		}
		for _, te := range columns {
			out = append(out, te.Expr)
		}
	}
	return out, nil
}

// transformOverlaps makes (a, b) OVERLAPS (c, d) the function call it is.
//
// pg: src/backend/parser/gram.y — row OVERLAPS row
func (ac *analyzeCtx) transformOverlaps(ae *nodes.A_Expr) (AnalyzedExpr, error) {
	var args []nodes.Node
	for _, side := range []nodes.Node{ae.Lexpr, ae.Rexpr} {
		switch v := side.(type) {
		case *nodes.RowExpr:
			if v.Args != nil {
				args = append(args, v.Args.Items...)
			}
		case *nodes.List:
			args = append(args, v.Items...)
		}
	}
	return ac.transformFuncCall(&nodes.FuncCall{
		Funcname:   &nodes.List{Items: []nodes.Node{&nodes.String{Str: "pg_catalog"}, &nodes.String{Str: "overlaps"}}},
		Args:       &nodes.List{Items: args},
		FuncFormat: int(nodes.COERCE_SQL_SYNTAX),
	})
}

// transformRowExpr transforms a ROW constructor.
//
// pg: src/backend/parser/parse_expr.c — transformRowExpr
func (ac *analyzeCtx) transformRowExpr(re *nodes.RowExpr) (AnalyzedExpr, error) {
	out := &RowExprQ{ResultType: RECORDOID}
	if re.Args != nil {
		var err error
		if out.Args, err = ac.transformExprList(re.Args.Items); err != nil {
			return nil, err
		}
	}
	if len(out.Args) > maxTupleAttributeNumber {
		return nil, &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("ROW expressions can have at most %d entries", maxTupleAttributeNumber)}
	}
	return out, nil
}

// subscriptRun returns the subscripts that start at item i of an indirection
// and follow each other, which are one reference, or nil when i continues
// one.
//
// pg: src/backend/parser/parse_expr.c — transformIndirection
func subscriptRun(items []nodes.Node, i int) []*nodes.A_Indices {
	if i > 0 {
		if _, ok := items[i-1].(*nodes.A_Indices); ok {
			return nil
		}
	}
	var run []*nodes.A_Indices
	for _, item := range items[i:] {
		idx, ok := item.(*nodes.A_Indices)
		if !ok {
			break
		}
		run = append(run, idx)
	}
	return run
}

// transformSubscripts analyzes the subscripts of a reference to a container,
// and returns them with the type the reference has: an integer each for an
// array, text or an integer for jsonb. Another type reads what it likes.
//
// pg: src/backend/parser/parse_node.c — transformContainerSubscripts
// pg: src/backend/utils/adt/arraysubs.c — array_subscript_transform
// pg: src/backend/utils/adt/jsonbsubs.c — jsonb_subscript_transform
func (ac *analyzeCtx) transformSubscripts(run []*nodes.A_Indices, container uint32) ([]SubscriptQ, uint32, error) {
	c := ac.catalog
	typ := c.getBaseType(container)
	elem := c.getArrayElementType(typ)
	if t := c.typeByOID[typ]; elem == 0 && t != nil && t.Subscript == rawArraySubscriptHandler {
		elem = t.Elem // point, lseg, box, line and name are arrays of fixed length
	}
	if t := c.typeByOID[typ]; elem == 0 && t != nil && t.Subscript == 0 && typ != UNKNOWNOID && ac.strict() {
		return nil, 0, errDatatypeMismatch(fmt.Sprintf("cannot subscript type %s because it does not support subscripting", c.typeName(container)))
	}
	sliced := slices.ContainsFunc(run, func(idx *nodes.A_Indices) bool { return idx.IsSlice })
	if sliced && typ == JSONBOID && ac.strict() {
		return nil, 0, errDatatypeMismatch("jsonb subscript does not support slices")
	}
	one := func(n nodes.Node) (AnalyzedExpr, error) {
		if n == nil {
			return nil, nil
		}
		expr, err := ac.transformExpr(n)
		if err != nil || elem == 0 && typ != JSONBOID {
			return expr, err
		}
		from, target := expr.exprType(), uint32(INT4OID)
		if typ == JSONBOID && (from == UNKNOWNOID || !c.CanCoerce(from, INT4OID, 'i')) {
			target = TEXTOID
		}
		out, err := c.coerceToTargetTypeWithFormat(expr, from, target, 'a', 'i')
		if err != nil && !ac.strict() {
			return expr, nil
		}
		return out, err
	}
	var out []SubscriptQ
	for _, idx := range run {
		s := SubscriptQ{IsSlice: sliced}
		var err error
		if s.Lower, err = one(idx.Lidx); err != nil {
			return nil, 0, err
		}
		if s.Upper, err = one(idx.Uidx); err != nil {
			return nil, 0, err
		}
		if sliced && !idx.IsSlice {
			// A subscript among slices is one from the first element.
			s.Lower = &ConstExpr{TypeOID: INT4OID, TypeMod: -1, Value: "1"}
		}
		out = append(out, s)
	}
	if elem == 0 {
		return out, container, nil
	}
	if sliced {
		return out, typ, nil // the array, a domain's base type
	}
	return out, elem, nil
}

// rawArraySubscriptHandler is the subscript handler of a type stored as an
// array of fixed length, as point is of two float8.
//
// pg: src/backend/utils/adt/arraysubs.c — raw_array_subscript_handler
const rawArraySubscriptHandler = 6180

// arraySubscriptHandler is the subscript handler of an array type, which a
// type an array is not may not name.
//
// pg: src/backend/utils/adt/arraysubs.c — array_subscript_handler
const arraySubscriptHandler = 6179

// transformIndirection transforms an A_Indirection node into either
// a FieldSelectExprQ (for field access like rec.field) or a SubscriptingRefExpr
// (for array subscript like arr[1]).
//
// pg: src/backend/parser/parse_expr.c — transformIndirection
func (ac *analyzeCtx) transformIndirection(ind *nodes.A_Indirection) (AnalyzedExpr, error) {
	// Transform the base expression.
	result, err := ac.transformExpr(ind.Arg)
	if err != nil {
		return nil, err
	}

	if ind.Indirection == nil {
		return result, nil
	}

	for i, item := range ind.Indirection.Items {
		switch idx := item.(type) {
		case *nodes.A_Indices:
			run := subscriptRun(ind.Indirection.Items, i)
			if run == nil {
				continue // read with the subscript before it
			}
			ref := &SubscriptingRefExpr{ContainerExpr: result}
			if ref.Subscripts, ref.ResultType, err = ac.transformSubscripts(run, result.exprType()); err != nil {
				return nil, err
			}
			result = ref
		case *nodes.String:
			// Field access: rec.field — already handled as FieldSelectExprQ
			fieldName := idx.Str
			// A field of a whole-row reference is that column of the FROM
			// item.
			// pg: src/backend/parser/parse_func.c — ParseComplexProjection
			if v := ac.wholeRowColumn(result, fieldName); v != nil {
				result = v
				continue
			}
			resultType := result.exprType()
			// Try to resolve the field from composite type.
			fieldType, fieldTypMod, fieldColl, fieldNum := ac.catalog.resolveCompositeField(resultType, fieldName)
			if fieldNum == 0 && ac.strict() {
				if row, ok := result.(*RowExprQ); ok {
					// The fields of a ROW constructor are f1, f2, ...
					for i, arg := range row.Args {
						if fieldName == fmt.Sprintf("f%d", i+1) {
							fieldType, fieldTypMod, fieldColl, fieldNum = arg.exprType(), arg.exprTypMod(), arg.exprCollation(), i+1
						}
					}
				}
				if fieldNum == 0 {
					if err := ac.catalog.checkFieldMissing(result, fieldName); err != nil {
						return nil, err
					}
				}
			}
			result = &FieldSelectExprQ{
				Arg:        result,
				FieldNum:   int16(fieldNum),
				FieldName:  fieldName,
				ResultType: fieldType,
				TypeMod:    fieldTypMod,
				Collation:  fieldColl,
			}
		case *nodes.A_Star:
			// A target list or a row expands (row).* before it gets here.
			return nil, &Error{Code: CodeFeatureNotSupported, Message: `row expansion via "*" is not supported here`}
		}
	}
	return result, nil
}

// wholeRowColumn returns the Var of column name of the FROM item that row, a whole-row reference, reads, or nil when row is no such
// reference or the item has no one column of that name.
func (ac *analyzeCtx) wholeRowColumn(row AnalyzedExpr, name string) *VarExpr {
	names, columns := ac.wholeRowColumns(row)
	var found *VarExpr
	for i, column := range columns {
		if names[i] != name {
			continue
		}
		if found != nil {
			return nil
		}
		found = column
	}
	return found
}

// expandIndirectionStar expands (row).* in a target list into one entry per
// field: a column of the FROM item a whole-row reference reads, or a field
// selection from a row of a table's row type. It reports false for any
// other expression, which stays one entry.
//
// pg: src/backend/parser/parse_target.c — ExpandIndirectionStar
func (ac *analyzeCtx) expandIndirectionStar(ind *nodes.A_Indirection, startIdx int) ([]*TargetEntry, bool, error) {
	items := ind.Indirection.Items
	row, err := ac.transformIndirection(&nodes.A_Indirection{Arg: ind.Arg, Indirection: &nodes.List{Items: items[:len(items)-1]}})
	if err != nil {
		return nil, true, err
	}
	var entries []*TargetEntry
	add := func(name string, expr AnalyzedExpr) {
		te := &TargetEntry{Expr: expr, ResNo: int16(startIdx + len(entries) + 1), ResName: name}
		if v, ok := expr.(*VarExpr); ok && v.LevelsUp == 0 {
			if src := ac.query.RangeTable[v.RangeIdx]; src.Kind != RTEJoin {
				te.ResOrigTbl = src.RelOID
				te.ResOrigCol = v.AttNum
			}
		}
		entries = append(entries, te)
	}
	if v, _ := ac.wholeRow(row); v != nil {
		names, columns := ac.wholeRowColumns(row)
		for i, name := range names {
			add(name, columns[i])
		}
		return entries, true, nil
	}
	rel := ac.catalog.typeRelation(row.exprType())
	if rel == nil {
		base := ac.catalog.getBaseType(row.exprType())
		if bt := ac.catalog.typeByOID[base]; bt != nil && bt.Type != 'c' && bt.Type != 'p' && !ac.catalog.snapshot {
			return nil, true, &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("type %s is not composite", ac.catalog.typeName(row.exprType()))}
		}
		return nil, false, nil
	}
	for i, col := range rel.Columns {
		add(col.Name, &FieldSelectExprQ{Arg: row, FieldNum: int16(i + 1), FieldName: col.Name, ResultType: col.TypeOID, TypeMod: col.TypeMod, Collation: col.Collation})
	}
	return entries, true, nil
}

// transformNamedArgExpr transforms a named argument expression (arg_name => value).
//
// pg: src/backend/parser/parse_expr.c — transformExprRecurse (NamedArgExpr case)
func (ac *analyzeCtx) transformNamedArgExpr(nae *nodes.NamedArgExpr) (AnalyzedExpr, error) {
	arg, err := ac.transformExpr(nae.Arg)
	if err != nil {
		return nil, err
	}
	return &NamedArgExprQ{
		Name:   nae.Name,
		Arg:    arg,
		ArgNum: nae.Argnumber,
	}, nil
}

// transformParamRef transforms a $N parameter reference.
//
// pg: src/backend/parser/parse_param.c — variable_paramref_hook
func (ac *analyzeCtx) transformParamRef(pr *nodes.ParamRef) (AnalyzedExpr, error) {
	if ac.opts.DisallowParams || ac.opts.fn != nil && (pr.Number < 1 || pr.Number > len(ac.opts.ParamTypes)) {
		return nil, &Error{
			Code:    CodeUndefinedParameter,
			Message: fmt.Sprintf("there is no parameter $%d", pr.Number),
		}
	}
	paramType := uint32(UNKNOWNOID)
	if pr.Number > 0 && pr.Number <= len(ac.opts.ParamTypes) && ac.opts.ParamTypes[pr.Number-1] != 0 {
		paramType = ac.opts.ParamTypes[pr.Number-1]
	}
	return &ParamExpr{
		ParamNum:  pr.Number,
		ParamType: paramType,
	}, nil
}

// transformCollateClause transforms a COLLATE clause.
//
// pg: src/backend/parser/parse_expr.c — transformCollateClause
func (ac *analyzeCtx) transformCollateClause(cc *nodes.CollateClause) (AnalyzedExpr, error) {
	arg, err := ac.transformExpr(cc.Arg)
	if err != nil {
		return nil, err
	}

	if typ := arg.exprType(); typ != UNKNOWNOID && ac.catalog.typeCollation(typ) == 0 && ac.strict() {
		return nil, errDatatypeMismatch(fmt.Sprintf("collations are not supported by type %s", ac.catalog.FormatType(typ, -1)))
	}

	collName := ""
	var collOID uint32
	if cc.Collname != nil && len(cc.Collname.Items) > 0 {
		collName = stringVal(cc.Collname.Items[len(cc.Collname.Items)-1])
		// pg: src/backend/parser/parse_type.c — LookupCollation
		_, userOID, rerr := ac.catalog.resolveCollationList(cc.Collname)
		if rerr != nil && ac.strict() {
			return nil, rerr
		}
		if rerr == nil && userOID != 0 {
			collOID = userOID
		} else {
			collOID = builtinCollationOID(collName)
		}
	}

	return &CollateExprQ{
		Arg:      arg,
		CollOID:  collOID,
		CollName: collName,
	}, nil
}

// analyzeCTEs processes a WITH clause.
//
// pg: src/backend/parser/parse_cte.c — analyzeCTEList
func (ac *analyzeCtx) analyzeCTEs(withClause *nodes.WithClause) error {
	q := ac.query
	q.IsRecursive = withClause.Recursive
	items := withItems(withClause)
	if ac.strict() {
		seen := map[string]bool{}
		for _, cte := range items {
			if seen[cte.Ctename] {
				return &Error{Code: CodeDuplicateAlias, Message: fmt.Sprintf("WITH query name %q specified more than once", cte.Ctename)}
			}
			seen[cte.Ctename] = true
		}
	}
	if withClause.Recursive {
		ordered, err := orderRecursiveWith(items)
		if err != nil && ac.strict() {
			return err
		}
		if err == nil {
			items = ordered
		}
	}

	for _, cte := range items {
		if _, reads := cte.Ctequery.(*nodes.SelectStmt); !reads && ac.parent != nil && ac.strict() {
			return &Error{Code: CodeFeatureNotSupported, Message: "WITH clause containing a data-modifying statement must be at the top level"}
		}
		item := &CommonTableExprQ{Name: cte.Ctename, Materialized: cte.Ctematerialized, analyzing: true}
		if cte.Aliascolnames != nil {
			for _, name := range cte.Aliascolnames.Items {
				item.Aliases = append(item.Aliases, stringVal(name))
			}
		}
		// The item of a WITH RECURSIVE sees itself, as the columns of its
		// non-recursive term.
		child := ac.subContext(false)
		if withClause.Recursive {
			child.recursive = item
			q.CTEList = append(q.CTEList, item)
		}
		full, err := child.analyzeStmt(cte.Ctequery)
		if err != nil {
			return err
		}
		if err := validateCTEAliasCount(cte.Ctename, item.Aliases, full); err != nil {
			return err
		}
		if item.Recursive && ac.strict() {
			if err := ac.catalog.checkRecursiveTypes(item, full); err != nil {
				return err
			}
		}
		item.Query = full
		if err := ac.transformSearchCycle(item, cte); err != nil {
			return err
		}
		item.analyzing = false
		if !withClause.Recursive {
			q.CTEList = append(q.CTEList, item)
		}
	}
	return nil
}

// checkRecursiveTypes refuses a recursive item whose columns have another
// type or collation over its whole query than in its non-recursive term.
//
// pg: src/backend/parser/parse_cte.c — analyzeCTE
func (c *Catalog) checkRecursiveTypes(item *CommonTableExprQ, full *Query) error {
	columns := nonJunkTargetEntries(full.TargetList)
	for i, te := range nonJunkTargetEntries(item.Query.TargetList) {
		term, whole := cteColumnType(te), columns[i].Expr
		if term != whole.exprType() {
			return errDatatypeMismatch(fmt.Sprintf("recursive query %q column %d has type %s in non-recursive term but type %s overall",
				item.Name, i+1, c.typeName(term), c.typeName(whole.exprType())))
		}
		if coll := cmp.Or(te.Expr.exprCollation(), c.typeCollation(term)); coll != cmp.Or(whole.exprCollation(), coll) {
			return &Error{Code: CodeCollationMismatch, Message: fmt.Sprintf("recursive query %q column %d has a collation in its non-recursive term other than its overall collation", item.Name, i+1)}
		}
	}
	return nil
}

// cteColumnType is the type of a WITH item's column: text for a literal of
// no type, which only the non-recursive term of a recursive item still has.
//
// pg: src/backend/parser/parse_cte.c — analyzeCTETargetList
func cteColumnType(te *TargetEntry) uint32 {
	if _, ok := te.Expr.(*ConstExpr); ok && te.Expr.exprType() == UNKNOWNOID {
		return TEXTOID
	}
	return te.Expr.exprType()
}

func validateCTEAliasCount(name string, aliases []string, query *Query) error {
	if len(aliases) == 0 || query == nil || len(aliases) <= len(query.output()) {
		return nil
	}
	return &Error{
		Code:    CodeInvalidColumnReference,
		Message: fmt.Sprintf("WITH query %q has %d columns available but %d columns specified", name, len(query.output()), len(aliases)),
	}
}

// transformCTERef creates the range table entry for a reference to WITH item
// cte, at place idx of the list that holds it.
//
// pg: src/backend/parser/parse_relation.c — addRangeTableEntryForCTE
func (ac *analyzeCtx) transformCTERef(cte *CommonTableExprQ, idx, levelsUp int, aliasNode *nodes.Alias) (JoinNode, error) {
	subQuery, cteName := cte.Query, cte.Name
	if subQuery == nil {
		return nil, errNonRecursiveTerm(cteName)
	}
	if cte.analyzing {
		cte.Recursive = true
	}

	alias := ""
	if aliasNode != nil {
		alias = aliasNode.Aliasname
	}
	eref := cteName
	if alias != "" {
		eref = alias
	}

	output := subQuery.output()
	if subQuery.DML != nil && len(output) == 0 && ac.strict() {
		return nil, &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("WITH query %q does not have a RETURNING clause", cteName)}
	}
	colNames := make([]string, 0, len(output))
	colTypes := make([]uint32, 0, len(output))
	colTypMods := make([]int32, 0, len(output))
	colCollations := make([]uint32, 0, len(output))
	for i, te := range output {
		name := te.ResName
		if i < len(cte.Aliases) {
			name = cte.Aliases[i]
		}
		colNames = append(colNames, name)
		colTypes = append(colTypes, cteColumnType(te))
		colTypMods = append(colTypMods, int32(-1))
		colCollations = append(colCollations, te.Expr.exprCollation())
	}
	if !cte.analyzing {
		for _, add := range cte.addedColumns() {
			colNames = append(colNames, add.ResName)
			colTypes = append(colTypes, add.Expr.exprType())
			colTypMods = append(colTypMods, -1)
			colCollations = append(colCollations, add.Expr.exprCollation())
		}
	}
	aliasColumns, err := applyColumnAliases(aliasNode, eref, colNames)
	if err != nil {
		return nil, err
	}

	rtIdx := len(ac.query.RangeTable)
	rte := &RangeTableEntry{
		Kind:          RTECTE,
		Alias:         alias,
		ERef:          eref,
		ColNames:      colNames,
		ColTypes:      colTypes,
		ColTypMods:    colTypMods,
		ColCollations: colCollations,
		CTEName:       cteName,
		CTEIndex:      idx,
		cteLevelsUp:   levelsUp,
		selfReference: cte.analyzing,
		aliasColumns:  aliasColumns,
	}
	ac.query.RangeTable = append(ac.query.RangeTable, rte)

	return &RangeTableRef{RTIndex: rtIdx}, nil
}

// findArrayType returns the array type OID for a given element type.
// Returns 0 if no array type is found.
//
// (pgddl helper — PG uses get_array_type)
func (c *Catalog) findArrayType(elemType uint32) uint32 {
	if bt := c.typeByOID[elemType]; bt != nil && bt.Array != 0 {
		return bt.Array
	}
	return 0
}

// opNameToRowCompareType maps operator names to RowCompare type constants.
func opNameToRowCompareType(opName string) int {
	switch opName {
	case "<":
		return RowCompareLT
	case "<=":
		return RowCompareLE
	case "=":
		return RowCompareEQ
	case ">=":
		return RowCompareGE
	case ">":
		return RowCompareGT
	case "<>", "!=":
		return RowCompareNE
	default:
		return 0
	}
}

// rowCompareOpName returns the operator name for a RowCompare type.
func rowCompareOpName(rcType int) string {
	switch rcType {
	case RowCompareLT:
		return "<"
	case RowCompareLE:
		return "<="
	case RowCompareEQ:
		return "="
	case RowCompareGE:
		return ">="
	case RowCompareGT:
		return ">"
	case RowCompareNE:
		return "<>"
	default:
		return "="
	}
}

// getArrayElementType returns the element type OID for an array type, or 0 if not an array.
func (c *Catalog) getArrayElementType(arrayType uint32) uint32 {
	bt := c.typeByOID[arrayType]
	if bt == nil {
		return 0
	}
	if (bt.Category == 'A' || arrayType == RECORDARRAYOID) && bt.Elem != 0 {
		return bt.Elem
	}
	return 0
}

// resolveCompositeField resolves a field name within a composite type.
// Returns the field's type OID, type modifier, collation, and field number (1-based).
// If the composite type or field cannot be resolved, returns UNKNOWNOID with reasonable defaults.
func (c *Catalog) resolveCompositeField(compositeType uint32, fieldName string) (uint32, int32, uint32, int) {
	// Look up composite type's relation.
	bt := c.typeByOID[compositeType]
	if bt == nil {
		return UNKNOWNOID, -1, 0, 0
	}
	// Find the relation that defines this composite type.
	rel := c.typeRelation(compositeType)
	if rel == nil {
		return UNKNOWNOID, -1, 0, 0
	}
	for i, col := range rel.Columns {
		if col.Name == fieldName {
			return col.TypeOID, col.TypeMod, col.Collation, i + 1
		}
	}
	return UNKNOWNOID, -1, 0, 0
}

// checkFieldMissing returns the error for selecting a field that the type of
// row does not have, or nil where the fields are not known, or where the name
// is a function that the notation calls.
//
// pg: src/backend/parser/parse_func.c — unknown_attribute
func (c *Catalog) checkFieldMissing(row AnalyzedExpr, field string) error {
	typeOID := row.exprType()
	bt := c.typeByOID[c.getBaseType(typeOID)]
	if bt == nil || bt.OID == UNKNOWNOID || isPolymorphic(bt.OID) || len(c.procByName[field]) > 0 {
		return nil
	}
	if bt.OID == RECORDOID {
		switch row.(type) {
		case *RowExprQ, *SubLinkExpr:
			return &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("could not identify column %q in record data type", field)}
		}
		return nil
	}
	if bt.Type != 'c' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("column notation .%s applied to type %s, which is not a composite type", field, c.typeName(typeOID))}
	}
	if c.typeRelation(bt.OID) == nil {
		return nil
	}
	return &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q not found in data type %s", field, c.typeName(typeOID))}
}

// typeRelation looks up the relation that defines a composite type, or the
// one a domain is over.
func (c *Catalog) typeRelation(typeOID uint32) *Relation {
	typeOID = c.getBaseType(typeOID)
	for _, s := range c.schemas {
		for _, r := range s.Relations {
			if r.RowTypeOID == typeOID {
				return r
			}
		}
	}
	return nil
}

// --- Helper functions ---

// coerceToTargetType creates a coercion node for the given pathway.
func (c *Catalog) coerceToTargetType(expr AnalyzedExpr, srcType, targetType uint32, context byte) (AnalyzedExpr, error) {
	return c.coerceToTargetTypeWithFormat(expr, srcType, targetType, context, context)
}

func (c *Catalog) coerceToTargetTypeWithFormat(expr AnalyzedExpr, srcType, targetType uint32, context, format byte) (AnalyzedExpr, error) {
	if srcType == targetType {
		return expr, nil
	}
	if targetType == RECORDOID && c.IsBinaryCoercible(srcType, RECORDOID) {
		return expr, nil // any composite type is a record
	}
	if targetType == RECORDARRAYOID && c.IsBinaryCoercible(c.getBaseElementType(srcType), RECORDOID) {
		return expr, nil // and an array of one an array of records
	}
	if srcType == UNKNOWNOID {
		// pg: src/backend/parser/parse_coerce.c — coerce_type
		// For UNKNOWN Const, PG directly changes the Const's type rather than
		// wrapping in a coercion node, and the type's input function reads the
		// literal now. A snapshot's literals have been read by the server.
		if lit, ok := expr.(*ConstExpr); ok {
			if base := c.getBaseType(targetType); base != targetType {
				read, err := c.coerceToTargetTypeWithFormat(expr, srcType, base, context, format)
				if err != nil {
					return nil, err
				}
				return &RelabelExpr{Arg: read, ResultType: targetType, TypeMod: -1, Format: format}, nil
			}
			if !lit.IsNull && !c.snapshot {
				if err := c.validateLiteralForType(lit.Value, targetType); err != nil {
					return nil, err
				}
			}
			value := lit.Value
			if targetType == BOOLOID && !lit.IsNull {
				value = strconv.FormatBool(boolLiteral(value))
			}
			var relOID uint32
			if targetType == REGCLASSOID && !lit.IsNull {
				var err error
				if relOID, err = c.regclassin(value); err != nil && !c.snapshot {
					return nil, err
				}
			}
			var searchOID uint32
			if (targetType == REGCONFIGOID || targetType == REGDICTIONARYOID) && !lit.IsNull {
				searchOID = c.searchObjectIn(targetType, value)
			}
			return &ConstExpr{
				TypeOID:         targetType,
				TypeMod:         -1,
				IsNull:          lit.IsNull,
				Value:           value,
				RelOID:          relOID,
				SearchObjectOID: searchOID,
			}, nil
		}
		if p, ok := expr.(*ParamExpr); ok {
			p.ParamType = targetType
			return p, nil
		}
		return &RelabelExpr{
			Arg:        expr,
			ResultType: targetType,
			TypeMod:    -1,
			Format:     format,
		}, nil
	}

	pathway, funcOID := c.FindCoercionPathway(srcType, targetType, context)
	switch pathway {
	case CoercionRelabel:
		return &RelabelExpr{
			Arg:        expr,
			ResultType: targetType,
			TypeMod:    -1,
			Format:     format,
		}, nil
	case CoercionFunc:
		proc := c.procByOID[funcOID]
		funcName := ""
		if proc != nil {
			funcName = proc.Name
		}
		return &FuncCallExpr{
			FuncOID:      funcOID,
			FuncName:     funcName,
			ResultType:   targetType,
			ResultTypMod: -1,
			Args:         []AnalyzedExpr{expr},
			CoerceFormat: format,
		}, nil
	case CoercionIO:
		return &CoerceViaIOExpr{
			Arg:        expr,
			ResultType: targetType,
			Format:     format,
		}, nil
	}
	// A record is coerced to a composite type, or a domain over one, field
	// by field.
	// pg: src/backend/parser/parse_coerce.c — coerce_type
	if srcType == RECORDOID && c.typeRelation(targetType) != nil {
		return (&analyzeCtx{catalog: c, query: &Query{}}).coerceRecordToComplex(expr, targetType, context, format)
	}
	if c.rowtypeConverts(srcType, targetType) {
		// A ConvertRowtypeExpr, from a domain's base type, which prints as a
		// relabel does: the columns it drops or reorders are not kept here.
		if base := c.getBaseType(srcType); base != srcType {
			expr = &RelabelExpr{Arg: expr, ResultType: base, TypeMod: -1, Format: 'i'}
		}
		return &RelabelExpr{Arg: expr, ResultType: targetType, TypeMod: -1, Format: format}, nil
	}
	return nil, errDatatypeMismatch(fmt.Sprintf(
		"cannot cast type %s to %s",
		c.typeName(srcType), c.typeName(targetType),
	))
}

// procsNamed returns the routines called name in schema, or without one those
// in the schemas of the search path, in its order.
//
// pg: src/backend/catalog/namespace.c — FuncnameGetCandidates
func (c *Catalog) procsNamed(schema, name string) ([]*BuiltinProc, error) {
	path := c.routineSearchPathWithCatalog()
	if schema != "" {
		s := c.schemaByName[schema]
		if s == nil {
			return nil, errUndefinedSchema(schema)
		}
		path = []uint32{s.OID}
	}
	var out []*BuiltinProc
	for _, ns := range path {
		for _, p := range c.procByName[name] {
			if c.procNamespace(p.OID) == ns {
				out = append(out, p)
			}
		}
	}
	return out, nil
}

// opRef is an operator as written: its name, and the schema of OPERATOR(s.=).
type opRef struct{ schema, name string }

func opRefOf(list *nodes.List) opRef {
	schema, name := qualifiedName(list)
	return opRef{schema, name}
}

// operatorsIn returns those of ops in schema, or without one those in the
// schemas of the search path, in its order.
//
// pg: src/backend/catalog/namespace.c — OpernameGetCandidates
func (c *Catalog) operatorsIn(schema string, ops []*BuiltinOperator) []*BuiltinOperator {
	schemas := []string{schema}
	if schema == "" {
		schemas = schemas[:0]
		for _, oid := range c.routineSearchPathWithCatalog() {
			if s := c.schemas[oid]; s != nil {
				schemas = append(schemas, s.Name)
			}
		}
	}
	var out []*BuiltinOperator
	for _, name := range schemas {
		for _, op := range ops {
			if c.operatorSchema(op.OID) == name {
				out = append(out, op)
			}
		}
	}
	return out
}

// operatorSchema is the name of the schema an operator is in.
func (c *Catalog) operatorSchema(oid uint32) string {
	if oid < FirstNormalObjectId {
		return "pg_catalog"
	}
	if s := c.schemas[c.operatorSchemas[oid]]; s != nil {
		return s.Name
	}
	return ""
}

// resolveOperator resolves an operator expression and returns the operator
// along with the resolved types for left and right operands. A shell, which
// an operator's commutator or negator link made, is found as any operator
// is, and refused.
//
// pg: src/backend/parser/parse_oper.c — make_op
func (c *Catalog) resolveOperator(name opRef, leftType, rightType uint32, isPrefix bool) (*BuiltinOperator, uint32, uint32, error) {
	op, l, r, err := c.selectOperator(name, leftType, rightType, isPrefix)
	if err == nil && op != nil && op.Code == 0 {
		return nil, 0, 0, &Error{Code: CodeUndefinedFunction, Message: "operator is only a shell: " + c.opRefSignature(name, op.Left, op.Right), shell: true}
	}
	return op, l, r, err
}

// opRefSignature writes an operator as written with its operand types, left
// 0 for a prefix operator: "integer + integer".
//
// pg: src/backend/parser/parse_oper.c — op_signature_string
func (c *Catalog) opRefSignature(name opRef, left, right uint32) string {
	var b strings.Builder
	if left != 0 {
		b.WriteString(c.FormatType(left, -1) + " ")
	}
	if name.schema != "" {
		b.WriteString(name.schema + ".")
	}
	b.WriteString(name.name + " " + c.FormatType(right, -1))
	return b.String()
}

// selectOperator finds the operator an expression names for its operands'
// types.
//
// pg: src/backend/parser/parse_oper.c — oper, left_oper
func (c *Catalog) selectOperator(name opRef, leftType, rightType uint32, isPrefix bool) (*BuiltinOperator, uint32, uint32, error) {
	if name.schema != "" && c.schemaByName[name.schema] == nil && !c.snapshot {
		return nil, 0, 0, errUndefinedSchema(name.schema)
	}
	if isPrefix {
		// Prefix operator: an exact match, else the candidate the operand
		// coerces to best.
		// pg: src/backend/parser/parse_oper.c — left_oper
		if ops := c.operatorsIn(name.schema, c.operByKey[operKey{name: name.name, left: 0, right: rightType}]); len(ops) > 0 {
			return ops[0], 0, rightType, nil
		}
		return c.resolveOpWithCoercionFull(name, 0, rightType)
	}

	// Binary operator: exact match, an unknown operand taken to have the
	// other's type.
	// pg: src/backend/parser/parse_oper.c — binary_oper_exact
	l, r := leftType, rightType
	if l == UNKNOWNOID {
		l = r
	} else if r == UNKNOWNOID {
		r = l
	}
	if l == UNKNOWNOID {
		l, r = TEXTOID, TEXTOID
	}
	if ops := c.operatorsIn(name.schema, c.operByKey[operKey{name: name.name, left: l, right: r}]); len(ops) > 0 {
		return ops[0], l, r, nil
	}
	if leftType == UNKNOWNOID || rightType == UNKNOWNOID {
		// The other operand may be a domain.
		if base := c.getBaseType(l); base != l {
			if ops := c.operatorsIn(name.schema, c.operByKey[operKey{name: name.name, left: base, right: base}]); len(ops) > 0 {
				return ops[0], base, base, nil
			}
		}
	}

	// Try implicit coercion.
	return c.resolveOpWithCoercionFull(name, leftType, rightType)
}

// funcCandidate represents a candidate during overload resolution.
//
// pg: src/backend/parser/parse_func.c — FuncCandidateList
type funcCandidate struct {
	argTypes []uint32
	op       *BuiltinOperator // set for operator candidates
	proc     *BuiltinProc     // set for function candidates
}

// canCoerceArgs checks whether inputTypes can be implicitly coerced to candidateTypes.
// UNKNOWN inputs are coercible to anything; polymorphic params use IsBinaryCoercible
// to check type-specific compatibility (e.g., ANYENUM only matches enum types).
//
// pg: src/backend/parser/parse_func.c — func_match_argtypes (per-candidate check)
func (c *Catalog) canCoerceArgs(inputTypes, candidateTypes []uint32) bool {
	for i := range inputTypes {
		if inputTypes[i] == UNKNOWNOID {
			continue
		}
		if inputTypes[i] == candidateTypes[i] {
			continue
		}
		// pg: func_match_argtypes uses can_coerce_type which internally
		// calls IsBinaryCoercible for polymorphic types.
		if isPolymorphic(candidateTypes[i]) {
			if c.IsBinaryCoercible(inputTypes[i], candidateTypes[i]) {
				continue
			}
			return false
		}
		if candidateTypes[i] == RECORDOID && c.IsBinaryCoercible(inputTypes[i], RECORDOID) {
			continue
		}
		if !c.CanCoerce(inputTypes[i], candidateTypes[i], 'i') {
			return false
		}
	}
	return !slices.ContainsFunc(candidateTypes, isPolymorphic) || c.genericTypesConsistent(inputTypes, candidateTypes)
}

// genericTypesConsistent reports whether the inputs can fill a candidate's
// polymorphic parameters together: those of the anyelement family settle on
// one type, and those of the anycompatible family have a common type. An
// input whose type is itself polymorphic counts as unknown.
//
// pg: src/backend/parser/parse_coerce.c — check_generic_type_consistency
func (c *Catalog) genericTypesConsistent(inputTypes, declared []uint32) bool {
	var elem, array, rng, mrng, compatRange, compatRangeElem uint32
	var compat []uint32
	haveNonarray, haveEnum, haveCompatNonarray := false, false, false
	for i, decl := range declared {
		actual := inputTypes[i]
		switch decl {
		case ANYNONARRAYOID:
			haveNonarray = true
		case ANYENUMOID:
			haveEnum = true
		case ANYCOMPATIBLENONARRAYOID:
			haveCompatNonarray = true
		}
		if actual == UNKNOWNOID || isPolymorphic(actual) {
			continue
		}
		switch decl {
		case ANYELEMENTOID, ANYNONARRAYOID, ANYENUMOID:
			if !settleType(&elem, actual) {
				return false
			}
		case ANYARRAYOID:
			if !settleType(&array, c.getBaseType(actual)) {
				return false
			}
		case ANYRANGEOID:
			if !settleType(&rng, c.getBaseType(actual)) {
				return false
			}
		case ANYMULTIRANGEOID:
			if !settleType(&mrng, c.getBaseType(actual)) {
				return false
			}
		case ANYCOMPATIBLEOID, ANYCOMPATIBLENONARRAYOID:
			compat = append(compat, actual)
		case ANYCOMPATIBLEARRAYOID:
			base := c.getBaseType(actual)
			if !c.typeIsArray(base) {
				return false
			}
			compat = append(compat, c.typeByOID[base].Elem)
		case ANYCOMPATIBLERANGEOID, ANYCOMPATIBLEMULTIRANGEOID:
			base := c.getBaseType(actual)
			if decl == ANYCOMPATIBLEMULTIRANGEOID {
				if base = c.multirangeRange(base); base == 0 {
					return false
				}
			}
			if compatRange == 0 {
				if compatRangeElem = c.rangeSubtype(base); compatRangeElem == 0 {
					return false
				}
				compat = append(compat, compatRangeElem)
			}
			if !settleType(&compatRange, base) {
				return false
			}
		}
	}
	if array != 0 {
		if !c.typeIsArray(array) || !settleType(&elem, c.typeByOID[array].Elem) {
			return false
		}
	}
	if mrng != 0 {
		if r := c.multirangeRange(mrng); r == 0 || !settleType(&rng, r) {
			return false
		}
	}
	if rng != 0 {
		if sub := c.rangeSubtype(rng); sub == 0 || !settleType(&elem, sub) {
			return false
		}
	}
	if haveNonarray && elem != 0 && c.typeIsArray(c.getBaseType(elem)) {
		return false
	}
	if haveEnum && !c.typeIsEnum(elem) {
		return false
	}
	if len(compat) > 0 {
		common, _ := c.selectCommonTypeCore(compat, "")
		if common == 0 {
			return false
		}
		for _, t := range compat {
			if !c.CanCoerce(t, common, 'i') {
				return false
			}
		}
		if haveCompatNonarray && c.typeIsArray(c.getBaseType(common)) {
			return false
		}
		if compatRangeElem != 0 && compatRangeElem != common {
			return false
		}
	}
	return true
}

// settleType settles *settled on typ, unless it has settled on another type.
func settleType(settled *uint32, typ uint32) bool {
	if *settled != 0 && *settled != typ {
		return false
	}
	*settled = typ
	return true
}

// funcSelectCandidate resolves ambiguous function/operator overloads using
// PG's multi-phase heuristic algorithm.
//
// pg: src/backend/parser/parse_func.c — func_select_candidate
func (c *Catalog) funcSelectCandidate(inputTypes []uint32, candidates []funcCandidate) *funcCandidate {
	nargs := len(inputTypes)
	if len(candidates) <= 1 {
		if len(candidates) == 1 {
			return &candidates[0]
		}
		return nil
	}

	// Phase 1: Domain unwrap + count unknowns.
	// pg: func_select_candidate lines 1051-1062
	inputBase := make([]uint32, nargs)
	nunknowns := 0
	for i := 0; i < nargs; i++ {
		if inputTypes[i] != UNKNOWNOID {
			inputBase[i] = c.getBaseType(inputTypes[i])
		} else {
			inputBase[i] = UNKNOWNOID
			nunknowns++
		}
	}

	// Phase 2: Keep candidates with the most exact type matches at non-UNKNOWN positions.
	// pg: func_select_candidate lines 1068-1106
	nbestMatch := -1
	var filtered []funcCandidate
	for ci := range candidates {
		nmatch := 0
		for i := 0; i < nargs; i++ {
			if inputBase[i] != UNKNOWNOID && candidates[ci].argTypes[i] == inputBase[i] {
				nmatch++
			}
		}
		if nmatch > nbestMatch {
			nbestMatch = nmatch
			filtered = []funcCandidate{candidates[ci]}
		} else if nmatch == nbestMatch {
			filtered = append(filtered, candidates[ci])
		}
	}
	candidates = filtered
	if len(candidates) == 1 {
		return &candidates[0]
	}

	// Phase 3: Prefer candidates with preferred types in the same category.
	// pg: func_select_candidate lines 1115-1155
	slotCategory := make([]byte, nargs)
	for i := 0; i < nargs; i++ {
		if bt := c.typeByOID[inputBase[i]]; bt != nil {
			slotCategory[i] = bt.Category
		}
	}

	nbestMatch = -1
	filtered = nil
	for ci := range candidates {
		nmatch := 0
		for i := 0; i < nargs; i++ {
			if inputBase[i] != UNKNOWNOID {
				if candidates[ci].argTypes[i] == inputBase[i] {
					nmatch++
				} else if ct := c.typeByOID[candidates[ci].argTypes[i]]; ct != nil &&
					ct.IsPreferred && ct.Category == slotCategory[i] {
					nmatch++
				}
			}
		}
		if nmatch > nbestMatch {
			nbestMatch = nmatch
			filtered = []funcCandidate{candidates[ci]}
		} else if nmatch == nbestMatch {
			filtered = append(filtered, candidates[ci])
		}
	}
	candidates = filtered
	if len(candidates) == 1 {
		return &candidates[0]
	}

	// Phase 4: Resolve unknown argument positions using type category heuristics.
	// STRING category wins on conflict (unknown literals look like strings).
	// pg: func_select_candidate lines 1163-1300
	if nunknowns == 0 {
		return nil // no more heuristics without unknowns
	}

	slotCategoryU := make([]byte, nargs)
	slotHasPreferred := make([]bool, nargs)
	resolvedUnknowns := false
	for i := 0; i < nargs; i++ {
		if inputBase[i] != UNKNOWNOID {
			continue
		}
		resolvedUnknowns = true
		slotCategoryU[i] = 0 // TYPCATEGORY_INVALID
		slotHasPreferred[i] = false
		haveConflict := false
		for ci := range candidates {
			ct := c.typeByOID[candidates[ci].argTypes[i]]
			if ct == nil {
				continue
			}
			curCategory := ct.Category
			curIsPreferred := ct.IsPreferred
			if slotCategoryU[i] == 0 {
				// First candidate for this position.
				slotCategoryU[i] = curCategory
				slotHasPreferred[i] = curIsPreferred
			} else if curCategory == slotCategoryU[i] {
				// Same category — merge preferred.
				slotHasPreferred[i] = slotHasPreferred[i] || curIsPreferred
			} else {
				// Category conflict.
				if curCategory == 'S' {
					// STRING always wins.
					slotCategoryU[i] = curCategory
					slotHasPreferred[i] = curIsPreferred
				} else {
					haveConflict = true
				}
			}
		}
		if haveConflict && slotCategoryU[i] != 'S' {
			resolvedUnknowns = false
			break
		}
	}

	if resolvedUnknowns {
		// Filter candidates that don't match resolved categories.
		filtered = nil
		for ci := range candidates {
			keepit := true
			for i := 0; i < nargs; i++ {
				if inputBase[i] != UNKNOWNOID {
					continue
				}
				ct := c.typeByOID[candidates[ci].argTypes[i]]
				if ct == nil {
					keepit = false
					break
				}
				if ct.Category != slotCategoryU[i] {
					keepit = false
					break
				}
				if slotHasPreferred[i] && !ct.IsPreferred {
					keepit = false
					break
				}
			}
			if keepit {
				filtered = append(filtered, candidates[ci])
			}
		}
		if len(filtered) > 0 {
			candidates = filtered
		}
		if len(candidates) == 1 {
			return &candidates[0]
		}
	}

	// Phase 5: Last gasp — if all known-type inputs have the same base type,
	// assume unknowns are that type and see if exactly one candidate matches.
	// pg: func_select_candidate lines 1312-1357
	if nunknowns < nargs {
		knownType := uint32(UNKNOWNOID)
		for i := 0; i < nargs; i++ {
			if inputBase[i] == UNKNOWNOID {
				continue
			}
			if knownType == UNKNOWNOID {
				knownType = inputBase[i]
			} else if knownType != inputBase[i] {
				knownType = UNKNOWNOID
				break
			}
		}

		if knownType != UNKNOWNOID {
			// Pretend all inputs are knownType.
			allKnown := make([]uint32, nargs)
			for i := range allKnown {
				allKnown[i] = knownType
			}
			var lastMatch *funcCandidate
			nmatches := 0
			for ci := range candidates {
				if c.canCoerceArgs(allKnown, candidates[ci].argTypes) {
					nmatches++
					if nmatches > 1 {
						break // not unique
					}
					lastMatch = &candidates[ci]
				}
			}
			if nmatches == 1 {
				return lastMatch
			}
		}
	}

	return nil // failed to select a best candidate
}

// resolveOpWithCoercionFull resolves an operator, binary or, with leftType
// 0, prefix, that no operator of its name matches exactly: of the visible
// operators of the name and kind, an operator hiding those of the same
// operand types later on the search path, it keeps those the operands
// coerce to, and lets funcSelectCandidate choose when more than one does.
// None is 42883; more than one it cannot choose between is 42725.
//
// pg: src/backend/parser/parse_oper.c — oper_select_candidate, op_error
// pg: src/backend/catalog/namespace.c — OpernameGetCandidates
func (c *Catalog) resolveOpWithCoercionFull(name opRef, leftType, rightType uint32) (*BuiltinOperator, uint32, uint32, error) {
	prefix := leftType == 0
	inputTypes := []uint32{leftType, rightType}
	if prefix {
		inputTypes = inputTypes[1:]
	}

	var allCandidates []funcCandidate
	for key, ops := range c.operByKey {
		if key.name != name.name || (key.left == 0) != prefix {
			continue
		}
		visible := c.operatorsIn(name.schema, ops)
		if len(visible) == 0 {
			continue
		}
		op := visible[0]
		argTypes := []uint32{op.Left, op.Right}
		if prefix {
			argTypes = argTypes[1:]
		}
		allCandidates = append(allCandidates, funcCandidate{argTypes: argTypes, op: op})
	}

	slices.SortFunc(allCandidates, func(a, b funcCandidate) int { return cmp.Compare(a.op.OID, b.op.OID) })

	var coercible []funcCandidate
	for _, cand := range allCandidates {
		if c.canCoerceArgs(inputTypes, cand.argTypes) {
			coercible = append(coercible, cand)
		}
	}
	if len(coercible) == 0 {
		return nil, 0, 0, &Error{Code: CodeUndefinedFunction, Message: "operator does not exist: " + c.opRefSignature(name, leftType, rightType)}
	}
	best := &coercible[0]
	if len(coercible) > 1 {
		if best = c.funcSelectCandidate(inputTypes, coercible); best == nil {
			return nil, 0, 0, &Error{Code: CodeAmbiguousFunction, Message: "operator is not unique: " + c.opRefSignature(name, leftType, rightType)}
		}
	}

	resolvedLeft, resolvedRight, _ := c.resolveOperTypes(best.op, leftType, rightType)
	return best.op, resolvedLeft, resolvedRight, nil
}

// resolveOperTypes returns the types op's operands are coerced to, given
// operands of types left and right, and the type op returns: each
// polymorphic one settled from the operands, so that two operands of one
// polymorphic type have one type, which an unknown literal takes from the
// other, and int[] || int returns int[].
//
// pg: src/backend/parser/parse_oper.c — make_op
// pg: src/backend/parser/parse_coerce.c — enforce_generic_type_consistency
func (c *Catalog) resolveOperTypes(op *BuiltinOperator, left, right uint32) (resolvedLeft, resolvedRight, result uint32) {
	proc := &BuiltinProc{NArgs: 2, ArgTypes: []uint32{op.Left, op.Right}, RetType: op.Result}
	args := []uint32{left, right}
	resolve := func(declared uint32) uint32 {
		if !isPolymorphic(declared) {
			return declared
		}
		return c.resolvePolymorphicType(proc, args, false, declared)
	}
	return resolve(op.Left), resolve(op.Right), resolve(op.Result)
}

// resolveFuncOverload resolves function overloading and returns the best match proc
// and the resolved argument types (after resolving UNKNOWN). procs are in the
// order of the search path.
//
// pg: src/backend/parser/parse_func.c — FuncnameGetCandidates + func_select_candidate
func (c *Catalog) resolveFuncOverload(procs []*BuiltinProc, argTypes []uint32, argNames []string, hasStar bool, explicitVariadic bool) (*BuiltinProc, []uint32, error) {
	// 1. Build candidates filtered by arg count, and by argument names for a
	// call in named or mixed notation.
	var candidates []funcCandidate
	for _, p := range procs {
		var candArgTypes []uint32
		ok := false
		if argNames != nil {
			var positions []int
			if positions, ok = namedCallPositions(p, argNames, explicitVariadic); ok {
				candArgTypes = make([]uint32, len(positions))
				for i, pos := range positions {
					candArgTypes[i] = p.ArgTypes[pos]
				}
			}
		} else {
			candArgTypes, ok = candidateArgTypesForCall(p, len(argTypes), explicitVariadic)
		}
		if !ok || slices.ContainsFunc(candidates, func(earlier funcCandidate) bool {
			return c.procNamespace(earlier.proc.OID) != c.procNamespace(p.OID) && slices.Equal(earlier.argTypes, candArgTypes)
		}) {
			continue // not callable so, or hidden by one of an earlier schema
		}
		candidates = append(candidates, funcCandidate{
			argTypes: candArgTypes,
			proc:     p,
		})
	}

	if len(candidates) == 0 {
		return nil, nil, c.errUndefinedFunction(procs[0].Name, argTypes)
	}

	// 2. Check for exact match first.
	for ci := range candidates {
		exact := true
		for i, argOID := range argTypes {
			if argOID != candidates[ci].argTypes[i] {
				exact = false
				break
			}
		}
		if exact {
			return candidates[ci].proc, buildResolvedArgs(argTypes, candidates[ci].argTypes), nil
		}
	}

	// 3. Filter to coercible candidates (func_match_argtypes).
	var coercible []funcCandidate
	for _, cand := range candidates {
		if c.canCoerceArgs(argTypes, cand.argTypes) {
			coercible = append(coercible, cand)
		}
	}
	if len(coercible) == 0 {
		return nil, nil, c.errUndefinedFunction(procs[0].Name, argTypes)
	}
	if len(coercible) == 1 {
		return coercible[0].proc, buildResolvedArgs(argTypes, coercible[0].argTypes), nil
	}

	// 4. Delegate to funcSelectCandidate for multi-phase resolution.
	best := c.funcSelectCandidate(argTypes, coercible)
	if best == nil {
		return nil, nil, errAmbiguousFunction(procs[0].Name)
	}
	return best.proc, buildResolvedArgs(argTypes, best.argTypes), nil
}

func candidateArgTypesForCall(proc *BuiltinProc, nargs int, explicitVariadic bool) ([]uint32, bool) {
	procNArgs := int(proc.NArgs)
	if procNArgs < 0 || procNArgs > len(proc.ArgTypes) {
		return nil, false
	}

	if proc.Variadic == 0 {
		minArgs := procNArgs - int(proc.NArgDefaults)
		if minArgs < 0 {
			minArgs = 0
		}
		if nargs < minArgs || nargs > procNArgs {
			return nil, false
		}
		return proc.ArgTypes[:nargs], true
	}

	if explicitVariadic {
		if nargs != procNArgs {
			return nil, false
		}
		return proc.ArgTypes[:procNArgs], true
	}

	// With fewer arguments than parameters, a variadic function is matched
	// without expanding its variadic parameter, the omitted trailing ones
	// taking their defaults.
	// pg: src/backend/catalog/namespace.c — FuncnameGetCandidates
	if nargs < procNArgs {
		if nargs+int(proc.NArgDefaults) < procNArgs {
			return nil, false
		}
		return proc.ArgTypes[:nargs], true
	}
	fixedArgs := procNArgs - 1
	if fixedArgs < 0 {
		return nil, false
	}

	argTypes := make([]uint32, nargs)
	copy(argTypes, proc.ArgTypes[:fixedArgs])
	variadicType := proc.Variadic
	if variadicType == 0 {
		variadicType = proc.ArgTypes[procNArgs-1]
	}
	for i := fixedArgs; i < nargs; i++ {
		argTypes[i] = variadicType
	}
	return argTypes, true
}

// withDefaultArgTypes fills the parameters a call leaves to their defaults
// with the types of the default expressions, which count when a polymorphic
// result type is resolved. argTypes is in parameter order, with 0 for a
// parameter a named call skips.
//
// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (argdefaults in actual_arg_types)
func (c *Catalog) withDefaultArgTypes(proc *BuiltinProc, argTypes []uint32) []uint32 {
	n := int(proc.NArgs)
	up := c.userProcs[proc.OID]
	if up == nil || len(up.ArgDefaultTypes) == 0 || len(argTypes) > n {
		return argTypes
	}
	out := make([]uint32, n)
	copy(out, argTypes)
	first := n - len(up.ArgDefaultTypes)
	for pos := max(first, 0); pos < n; pos++ {
		if out[pos] == 0 {
			out[pos] = up.ArgDefaultTypes[pos-first]
		}
	}
	return out
}

// callDefaultTypes returns the declared types of the parameters a call of
// proc leaves to their defaults, in their order, and the types of those
// defaults. positions holds the parameter each argument of a call in named
// notation fills, and is nil for a call of nargs positional arguments. It
// returns none when the types of proc's defaults are not known.
//
// pg: src/backend/parser/parse_func.c — func_get_detail (argdefaults)
func (c *Catalog) callDefaultTypes(proc *BuiltinProc, nargs int, positions []int) (declared, actual []uint32) {
	n := int(proc.NArgs)
	up := c.userProcs[proc.OID]
	if up == nil || len(up.ArgDefaultTypes) == 0 || n > len(proc.ArgTypes) || len(up.ArgDefaultTypes) > n {
		return nil, nil
	}
	given := make([]bool, n)
	if positions != nil {
		for _, pos := range positions {
			given[pos] = true
		}
	} else {
		for i := range min(nargs, n) {
			given[i] = true
		}
	}
	first := n - len(up.ArgDefaultTypes)
	for pos := first; pos < n; pos++ {
		if !given[pos] {
			declared = append(declared, proc.ArgTypes[pos])
			actual = append(actual, up.ArgDefaultTypes[pos-first])
		}
	}
	return declared, actual
}

// funcSignatureString writes a call's routine as PostgreSQL's messages name
// it: its name as written and its argument types, each named argument with
// its name.
//
// pg: src/backend/parser/parse_func.c — func_signature_string
func (c *Catalog) funcSignatureString(name *nodes.List, argNames []string, argTypes []uint32) string {
	var items []nodes.Node
	if name != nil {
		items = name.Items
	}
	parts := make([]string, len(argTypes))
	for i, t := range argTypes {
		parts[i] = c.formatType(t, -1)
		if i < len(argNames) && argNames[i] != "" {
			parts[i] = argNames[i] + " => " + parts[i]
		}
	}
	return nameItemsString(items) + "(" + strings.Join(parts, ", ") + ")"
}

// callArgNames returns the name of each argument of a call, "" for a
// positional one, or nil when no argument is named. Positional arguments must
// come first, and no name may repeat.
//
// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn (argnames)
func callArgNames(args []AnalyzedExpr) ([]string, error) {
	var names []string
	for i, arg := range args {
		na, ok := arg.(*NamedArgExprQ)
		if !ok {
			if names != nil {
				return nil, &Error{Code: CodeSyntaxError, Message: "positional argument cannot follow named argument"}
			}
			continue
		}
		if slices.Contains(names, na.Name) {
			return nil, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("argument name %q used more than once", na.Name)}
		}
		if names == nil {
			names = make([]string, i, len(args))
		}
		names = append(names, na.Name)
	}
	return names, nil
}

// namedCallPositions matches a call in named or mixed notation against proc.
// argNames holds each argument's name, "" for a positional one. Positional
// arguments fill the first parameters and each named one the input parameter
// of that name; every parameter left unfilled must have a default. It
// returns the parameter each argument fills, in call order. A variadic
// function matches only when the call passes VARIADIC explicitly.
//
// pg: src/backend/catalog/namespace.c — FuncnameGetCandidates (argnames),
// MatchNamedCall
func namedCallPositions(proc *BuiltinProc, argNames []string, explicitVariadic bool) ([]int, bool) {
	nargs, pronargs := len(argNames), int(proc.NArgs)
	if proc.ArgNames == nil || (proc.Variadic != 0 && !explicitVariadic) ||
		nargs > pronargs || nargs+int(proc.NArgDefaults) < pronargs {
		return nil, false
	}
	// The names of the input parameters, in order.
	var inNames []string
	for i, name := range proc.ArgNames {
		if proc.ArgModes != nil && i < len(proc.ArgModes) {
			if mode := proc.ArgModes[i]; mode != 'i' && mode != 'b' && mode != 'v' {
				continue
			}
		}
		inNames = append(inNames, name)
	}
	given := make([]bool, pronargs)
	positions := make([]int, nargs)
	for i, name := range argNames {
		pos := i
		if name != "" {
			pos = slices.Index(inNames, name)
		}
		if pos < 0 || pos >= pronargs || given[pos] {
			return nil, false
		}
		given[pos] = true
		positions[i] = pos
	}
	firstDefault := pronargs - int(proc.NArgDefaults)
	for pos := 0; pos < firstDefault; pos++ {
		if !given[pos] {
			return nil, false
		}
	}
	return positions, true
}

// buildResolvedArgs constructs the resolved argument type slice from the matched candidate.
func buildResolvedArgs(argTypes []uint32, candidateArgTypes []uint32) []uint32 {
	resolved := make([]uint32, len(argTypes))
	for i := range argTypes {
		if i < len(candidateArgTypes) {
			resolved[i] = candidateArgTypes[i]
		} else {
			resolved[i] = argTypes[i]
		}
	}
	return resolved
}

// figureColName is the name PostgreSQL gives an output column without one.
//
// pg: src/backend/parser/parse_target.c — FigureColname
func figureColName(n nodes.Node) string {
	if name, strength := colNameOf(n); strength > 0 && name != "" {
		return name
	}
	return "?column?"
}

// colNameOf returns the name an expression suggests and how strongly: 2 for a
// column, function or the like, 1 for one a better name replaces, 0 for none.
//
// pg: src/backend/parser/parse_target.c — FigureColnameInternal
func colNameOf(n nodes.Node) (string, int) {
	switch v := n.(type) {
	case *nodes.ColumnRef:
		// t.* is named for t.
		if v.Fields != nil {
			for _, f := range slices.Backward(v.Fields.Items) {
				if s, ok := f.(*nodes.String); ok {
					return s.Str, 2
				}
			}
		}
		return "", 0
	case *nodes.FuncCall:
		if v.Funcname != nil && len(v.Funcname.Items) > 0 {
			return stringVal(v.Funcname.Items[len(v.Funcname.Items)-1]), 2
		}
		return "", 0
	case *nodes.TypeCast:
		// Try inner expression first, then fall back to type name.
		if name, strength := colNameOf(v.Arg); strength > 1 || v.TypeName == nil {
			return name, strength
		}
		_, name := typeNameParts(v.TypeName)
		return name, 1
	case *nodes.A_Expr:
		switch v.Kind {
		case nodes.AEXPR_NULLIF:
			return "nullif", 2
		case nodes.AEXPR_OVERLAPS:
			return "overlaps", 2
		}
		return "", 0
	case *nodes.MergeSupportFunc:
		return "merge_action", 2
	case *nodes.SubLink:
		switch nodes.SubLinkType(v.SubLinkType) {
		case nodes.EXISTS_SUBLINK:
			return "exists", 2
		case nodes.ARRAY_SUBLINK:
			return "array", 2
		case nodes.EXPR_SUBLINK:
			// scalar subquery — use the subquery's first column name
			if sub, ok := v.Subselect.(*nodes.SelectStmt); ok {
				if sub.TargetList != nil && len(sub.TargetList.Items) > 0 {
					if rt, ok := sub.TargetList.Items[0].(*nodes.ResTarget); ok {
						if rt.Name != "" {
							return rt.Name, 2
						}
						return colNameOf(rt.Val)
					}
				}
			}
		}
		return "", 0
	case *nodes.CaseExpr:
		if name, strength := colNameOf(v.Defresult); strength > 1 {
			return name, strength
		}
		return "case", 1
	case *nodes.CoalesceExpr:
		return "coalesce", 2
	case *nodes.MinMaxExpr:
		if v.Op == nodes.IS_GREATEST {
			return "greatest", 2
		}
		return "least", 2
	case *nodes.SQLValueFunction:
		switch v.Op {
		case nodes.SVFOP_CURRENT_DATE:
			return "current_date", 2
		case nodes.SVFOP_CURRENT_TIME, nodes.SVFOP_CURRENT_TIME_N:
			return "current_time", 2
		case nodes.SVFOP_CURRENT_TIMESTAMP, nodes.SVFOP_CURRENT_TIMESTAMP_N:
			return "current_timestamp", 2
		case nodes.SVFOP_LOCALTIME, nodes.SVFOP_LOCALTIME_N:
			return "localtime", 2
		case nodes.SVFOP_LOCALTIMESTAMP, nodes.SVFOP_LOCALTIMESTAMP_N:
			return "localtimestamp", 2
		case nodes.SVFOP_CURRENT_ROLE:
			return "current_role", 2
		case nodes.SVFOP_CURRENT_USER:
			return "current_user", 2
		case nodes.SVFOP_USER:
			return "user", 2
		case nodes.SVFOP_SESSION_USER:
			return "session_user", 2
		case nodes.SVFOP_CURRENT_CATALOG:
			return "current_catalog", 2
		case nodes.SVFOP_CURRENT_SCHEMA:
			return "current_schema", 2
		}
		return "", 0
	case *nodes.A_ArrayExpr:
		return "array", 2
	case *nodes.RowExpr:
		return "row", 2
	case *nodes.CollateClause:
		return colNameOf(v.Arg)
	case *nodes.JsonObjectConstructor:
		return "json_object", 2
	case *nodes.JsonArrayConstructor, *nodes.JsonArrayQueryConstructor:
		return "json_array", 2
	case *nodes.JsonObjectAgg:
		return "json_objectagg", 2
	case *nodes.JsonArrayAgg:
		return "json_arrayagg", 2
	case *nodes.JsonParseExpr:
		return "json", 2
	case *nodes.JsonScalarExpr:
		return "json_scalar", 2
	case *nodes.JsonSerializeExpr:
		return "json_serialize", 2
	case *nodes.JsonFuncExpr:
		switch v.Op {
		case nodes.JSON_EXISTS_OP:
			return "json_exists", 2
		case nodes.JSON_QUERY_OP:
			return "json_query", 2
		case nodes.JSON_VALUE_OP:
			return "json_value", 2
		}
		return "", 0
	case *nodes.XmlExpr:
		switch v.Op {
		case nodes.IS_XMLCONCAT:
			return "xmlconcat", 2
		case nodes.IS_XMLELEMENT:
			return "xmlelement", 2
		case nodes.IS_XMLFOREST:
			return "xmlforest", 2
		case nodes.IS_XMLPARSE:
			return "xmlparse", 2
		case nodes.IS_XMLPI:
			return "xmlpi", 2
		case nodes.IS_XMLROOT:
			return "xmlroot", 2
		case nodes.IS_XMLSERIALIZE:
			return "xmlserialize", 2
		}
		return "", 0
	case *nodes.XmlSerialize:
		return "xmlserialize", 2
	case *nodes.GroupingFunc:
		return "grouping", 2
	case *nodes.A_Indirection:
		if v.Indirection != nil && len(v.Indirection.Items) > 0 {
			last := v.Indirection.Items[len(v.Indirection.Items)-1]
			if s, ok := last.(*nodes.String); ok {
				return s.Str, 2
			}
		}
		return colNameOf(v.Arg)
	}
	return "", 0
}

// isStar checks if a ColumnRef is a star expression.
func isStar(cr *nodes.ColumnRef) bool {
	if cr.Fields == nil {
		return false
	}
	for _, item := range cr.Fields.Items {
		if _, ok := item.(*nodes.A_Star); ok {
			return true
		}
	}
	return false
}

// convertJoinType converts a pgparser JoinType to the catalog JoinType.
// CROSS JOIN is an inner join with no condition, as in PostgreSQL.
func convertJoinType(jt nodes.JoinType) JoinType {
	switch jt {
	case nodes.JOIN_LEFT:
		return JoinLeft
	case nodes.JOIN_RIGHT:
		return JoinRight
	case nodes.JOIN_FULL:
		return JoinFull
	default:
		return JoinInner
	}
}

// convertSetOpType converts pgparser SetOperation to the catalog SetOpType.
func convertSetOpType(op nodes.SetOperation) SetOpType {
	switch op {
	case nodes.SETOP_UNION:
		return SetOpUnion
	case nodes.SETOP_INTERSECT:
		return SetOpIntersect
	case nodes.SETOP_EXCEPT:
		return SetOpExcept
	default:
		return SetOpNone
	}
}

// exprEqual reports whether two analyzed expressions are the same. As in
// equal(), how a coercion, a row or a function call was written (funcformat's
// COERCE_SQL_SYNTAX) does not count.
//
// pg: src/backend/nodes/equalfuncs.c — equal
func exprEqual(a, b AnalyzedExpr) bool {
	return equalNodes(reflect.ValueOf(a), reflect.ValueOf(b))
}

func equalNodes(a, b reflect.Value) bool {
	if a.IsValid() != b.IsValid() {
		return false
	}
	if !a.IsValid() {
		return true
	}
	if a.Type() != b.Type() {
		return false
	}
	switch a.Kind() {
	case reflect.Pointer, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		return a.Kind() == reflect.Pointer && a.Pointer() == b.Pointer() || equalNodes(a.Elem(), b.Elem())
	case reflect.Slice:
		if a.Len() != b.Len() {
			return false
		}
		for i := range a.Len() {
			if !equalNodes(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	case reflect.Struct:
		for i := range a.NumField() {
			if f := a.Type().Field(i); f.Type.Kind() == reflect.Uint8 && strings.HasSuffix(f.Name, "Format") || f.Name == "SQLSyntax" {
				continue
			}
			if !equalNodes(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	}
	return a.Equal(b)
}

// resolveCollation picks a collation from a list of analyzed expressions.
// Simplified from PG's assign_collations_walker: first non-zero collation wins.
//
// (pgddl helper — PG uses select_common_collation / assign_collations_walker)
func resolveCollation(args ...AnalyzedExpr) uint32 {
	for _, arg := range args {
		if arg == nil {
			continue
		}
		if c := arg.exprCollation(); c != 0 {
			return c
		}
	}
	return 0
}

// AnalyzeSelectStmt transforms a raw SelectStmt AST node into a semantically
// analyzed Query. The catalog must already contain the schema (tables, types,
// functions) referenced by the query — load it via Exec() beforehand.
//
// The returned Query contains resolved column references (VarExpr), type
// information, and provenance tracking (TargetEntry.ResOrigTbl/ResOrigCol)
// that can be used to extract column lineage.
//
// pg: src/backend/parser/analyze.c — transformSelectStmt
func (c *Catalog) AnalyzeSelectStmt(stmt *nodes.SelectStmt) (*Query, error) {
	return c.analyzeSelectStmt(stmt)
}

// AnalyzeOptions relaxes how AnalyzeSelectStmtWithOptions treats a query the
// catalog cannot fully resolve. The zero value analyzes as PostgreSQL does.
type AnalyzeOptions struct {
	// OpaqueUnknownFunctions analyzes a call to a function the catalog has
	// no match for, such as one from an extension a synced schema does not
	// carry, as an opaque call instead of failing with "function ... does
	// not exist" (42883). Its arguments and clauses are analyzed as usual,
	// so their columns stay visible. The call becomes a WindowFuncExpr when
	// it has OVER; an AggExpr when it has *, DISTINCT, ORDER BY, WITHIN
	// GROUP, or FILTER; and a FuncCallExpr otherwise. Its function OID is 0
	// and its result type is unknown (UNKNOWNOID). In FROM, such a function
	// has the columns its column definition list gives; otherwise its
	// RangeTableEntry has UnknownColumns set, and each column the query
	// names is added to it. A * over it fails. Use it to read lineage,
	// never to decide whether PostgreSQL accepts the query.
	OpaqueUnknownFunctions bool
	// ParamTypes supplies resolved parameter type OIDs for $1..$N when
	// analyzing a prepared query (e.g. CREATE TABLE ... AS EXECUTE).
	ParamTypes []uint32
	// DisallowParams rejects $N parameter references with 42P02 (used for views).
	DisallowParams bool
	// fn is the SQL function whose body holds the query: ParamTypes are the
	// types of its parameters, $N has no others, and a name no column takes
	// is one of them.
	fn *sqlFnParams
	// rule is the relation of the rule whose action is analyzed, whose OLD
	// and NEW the query an INSERT takes its rows from reads too.
	rule *Relation
}

// AnalyzeSelectStmtWithOptions is AnalyzeSelectStmt with the relaxations
// opts selects.
func (c *Catalog) AnalyzeSelectStmtWithOptions(stmt *nodes.SelectStmt, opts AnalyzeOptions) (*Query, error) {
	return c.analyzeSelectStmtWithOptions(stmt, opts)
}

// AnalyzeExprNoContext analyzes a raw expression node without any range table
// context, as the default of a function parameter.
//
// pg: src/backend/commands/functioncmds.c — interpret_function_parameter_list
func (c *Catalog) AnalyzeExprNoContext(expr nodes.Node) (AnalyzedExpr, error) {
	if expr == nil {
		return nil, nil
	}
	return c.utilityExprCtx(clauseFunctionDefault, nil, false).transformExpr(expr)
}

// AnalyzeTriggerWhenExpr analyzes a trigger WHEN clause in the context of
// OLD (varno=1) and NEW (varno=2) pseudo-relations, whose system columns
// resolve.
//
// pg: src/backend/commands/trigger.c — CreateTrigger (WHEN clause setup)
func (c *Catalog) AnalyzeTriggerWhenExpr(expr nodes.Node, rel *Relation) (AnalyzedExpr, error) {
	if expr == nil {
		return nil, nil
	}
	oldRTE := c.buildRelationRTE(rel)
	oldRTE.ERef = "old"
	newRTE := c.buildRelationRTE(rel)
	newRTE.ERef = "new"
	ac := &analyzeCtx{
		catalog:       c,
		query:         &Query{RangeTable: []*RangeTableEntry{oldRTE, newRTE}},
		clause:        clauseTriggerWhen,
		systemColumns: true,
		opts:          AnalyzeOptions{DisallowParams: true},
	}
	return ac.transformExpr(expr)
}

// analyzeUtilityExpr analyzes an expression of a utility statement in
// clause against rel's columns (none when rel is nil), its system columns
// among them when systemColumns is set.
func (c *Catalog) analyzeUtilityExpr(expr nodes.Node, clause *queryClause, rel *Relation, systemColumns bool) (AnalyzedExpr, error) {
	if expr == nil {
		return nil, nil
	}
	return c.utilityExprCtx(clause, rel, systemColumns).transformExpr(expr)
}

// analyzeIndexExpr analyzes an index expression or predicate, as clause
// says, against rel's columns, its system columns among them, which
// DefineIndex then refuses.
//
// pg: src/backend/parser/parse_utilcmd.c — transformIndexStmt
func (c *Catalog) analyzeIndexExpr(expr nodes.Node, clause *queryClause, rel *Relation) (AnalyzedExpr, error) {
	return c.utilityExprCtx(clause, rel, true).transformExpr(expr)
}

// readsSystemColumn reports whether expr reads a system column of the
// relation it was analyzed against.
func readsSystemColumn(expr AnalyzedExpr) bool {
	found := false
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		if v, ok := e.(*VarExpr); ok && v.LevelsUp == 0 && v.AttNum < 0 {
			found = true
		}
		return !found
	})
	return found
}

// analyzeAlterColumnTransform analyzes the USING expression of ALTER COLUMN
// TYPE against the table's columns, under EXPR_KIND_ALTER_COL_TRANSFORM: no
// parameters, subqueries, aggregates, window functions or set-returning
// functions.
//
// pg: src/backend/commands/tablecmds.c — ATPrepAlterColumnType
// pg: src/backend/parser/parse_agg.c — check_agglevels_and_constraints
func (c *Catalog) analyzeAlterColumnTransform(expr nodes.Node, rel, named *Relation) (AnalyzedExpr, error) {
	rte := c.buildRelationRTE(rel)
	if named != rel {
		// A descendant reads the expression written against the table
		// ALTER names: by that table's name, with its own columns.
		rte.RelName, rte.ERef, rte.SchemaName = named.Name, named.Name, ""
		if named.Schema != nil {
			rte.SchemaName = named.Schema.Name
		}
	}
	ac := &analyzeCtx{
		catalog:       c,
		query:         &Query{RangeTable: []*RangeTableEntry{rte}},
		opts:          AnalyzeOptions{DisallowParams: true},
		systemColumns: true,
	}
	analyzed, err := ac.transformExpr(expr)
	if err != nil {
		return nil, err
	}
	var refusal error
	WalkAnalyzedExpr(analyzed, func(e AnalyzedExpr) bool {
		switch v := e.(type) {
		case *SubLinkExpr:
			refusal = &Error{Code: CodeFeatureNotSupported, Message: "cannot use subquery in transform expression"}
		case *AggExpr:
			refusal = &Error{Code: CodeGroupingError, Message: "aggregate functions are not allowed in transform expressions"}
		case *GroupingFuncExpr:
			refusal = &Error{Code: CodeGroupingError, Message: "grouping operations are not allowed in transform expressions"}
		case *WindowFuncExpr:
			refusal = &Error{Code: CodeWindowingError, Message: "window functions are not allowed in transform expressions"}
		case *FuncCallExpr:
			if proc := c.procByOID[v.FuncOID]; proc != nil && proc.RetSet {
				refusal = &Error{Code: CodeFeatureNotSupported, Message: "set-returning functions are not allowed in transform expressions"}
			}
		case *JsonConstructorExprQ:
			// JSON_ARRAYAGG and JSON_OBJECTAGG are aggregates, or window
			// functions with OVER.
			if v.ConstructorType == JsonConstructorArrayAgg || v.ConstructorType == JsonConstructorObjectAgg {
				if v.HasOver {
					refusal = &Error{Code: CodeWindowingError, Message: "window functions are not allowed in transform expressions"}
				} else {
					refusal = &Error{Code: CodeGroupingError, Message: "aggregate functions are not allowed in transform expressions"}
				}
			}
		}
		return refusal == nil
	})
	if refusal != nil {
		return nil, refusal
	}
	return analyzed, nil
}

// AnalyzeColumnDefaultExpr analyzes a column DEFAULT expression using
// PostgreSQL's EXPR_KIND_COLUMN_DEFAULT semantics.
//
// pg: src/backend/catalog/heap.c — cookDefault
// pg: src/backend/parser/parse_expr.c — transformColumnRef
func (c *Catalog) AnalyzeColumnDefaultExpr(expr nodes.Node, rel *Relation) (AnalyzedExpr, error) {
	if expr == nil {
		return nil, nil
	}
	analyzed, err := c.utilityExprCtx(clauseDefault, rel, false).transformExpr(expr)
	if err != nil {
		return nil, err
	}
	if exprContainsVarExpr(analyzed) {
		return nil, errColumnReferenceInDefault()
	}
	return analyzed, nil
}

func errColumnReferenceInDefault() error {
	return &Error{Code: CodeFeatureNotSupported, Message: "cannot use column reference in DEFAULT expression"}
}

func exprContainsVarExpr(expr AnalyzedExpr) bool {
	found := false
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		switch v := e.(type) {
		case *VarExpr:
			found = true
		case *SubLinkExpr:
			if v.SubQuery != nil {
				for _, te := range v.SubQuery.TargetList {
					if te != nil && exprContainsVarExpr(te.Expr) {
						found = true
						break
					}
				}
			}
		}
		return !found
	})
	return found
}

// AnalyzeDomainDefaultExpr analyzes a domain DEFAULT expression under
// PostgreSQL's EXPR_KIND_COLUMN_DEFAULT semantics (column references and VALUE
// are forbidden).
//
// pg: src/backend/commands/typecmds.c — DefineDomain / AlterDomainDefault
func (c *Catalog) AnalyzeDomainDefaultExpr(expr nodes.Node) (AnalyzedExpr, error) {
	if expr == nil {
		return nil, nil
	}
	return c.utilityExprCtx(clauseDefault, nil, false).transformExpr(expr)
}

// AnalyzeDomainExpr analyzes a raw expression node in the context of a domain
// type. The "VALUE" keyword is intercepted in transformColumnRef and replaced
// with CoerceToDomainValueExpr.
//
// pg: src/backend/commands/typecmds.c — domainAddCheckConstraint
func (c *Catalog) AnalyzeDomainExpr(expr nodes.Node, domainBaseTypeOID uint32, domainBaseTypMod int32) (AnalyzedExpr, error) {
	if expr == nil {
		return nil, nil
	}
	bt := c.typeByOID[domainBaseTypeOID]
	var coll uint32
	if bt != nil {
		coll = bt.Collation
	}
	ac := &analyzeCtx{
		catalog:             c,
		query:               &Query{},
		domainConstraint:    true,
		domainBaseTypeOID:   domainBaseTypeOID,
		domainBaseTypMod:    domainBaseTypMod,
		domainBaseCollation: coll,
		clause:              clauseCheck,
		opts:                AnalyzeOptions{DisallowParams: true},
	}
	return ac.transformExpr(expr)
}

// buildRelationRTE builds a RangeTableEntry from a Relation's columns.
//
// (pgddl helper — PG uses addRangeTableEntryForRelation)
func (c *Catalog) buildRelationRTE(rel *Relation) *RangeTableEntry {
	rte := &RangeTableEntry{
		Kind:    RTERelation,
		drops:   len(rel.droppedAttNums),
		RelOID:  rel.OID,
		RelName: rel.Name,
		ERef:    rel.Name,
	}
	if rel.Schema != nil {
		rte.SchemaName = rel.Schema.Name
	}
	for _, col := range rel.Columns {
		rte.ColNames = append(rte.ColNames, col.Name)
		rte.ColTypes = append(rte.ColTypes, col.TypeOID)
		rte.ColTypMods = append(rte.ColTypMods, col.TypeMod)
		rte.ColCollations = append(rte.ColCollations, col.Collation)
	}
	return rte
}

// transformGroupingFunc transforms a GROUPING(...) expression, which takes
// at most 31 arguments, the bits of its result.
//
// pg: src/backend/parser/parse_agg.c — transformGroupingFunc
func (ac *analyzeCtx) transformGroupingFunc(gf *nodes.GroupingFunc) (AnalyzedExpr, error) {
	var args []AnalyzedExpr
	var refs []int
	if gf.Args != nil && len(gf.Args.Items) > 31 {
		return nil, &Error{Code: CodeTooManyArguments, Message: "GROUPING must have fewer than 32 arguments"}
	}
	if gf.Args != nil {
		for _, a := range gf.Args.Items {
			expr, err := ac.transformExpr(a)
			if err != nil {
				return nil, err
			}
			args = append(args, expr)
		}
	}
	if gf.Refs != nil {
		for _, r := range gf.Refs.Items {
			if iv, ok := r.(*nodes.Integer); ok {
				refs = append(refs, int(iv.Ival))
			}
		}
	}
	level, err := ac.callLevel("grouping operations", args, nil)
	if err != nil {
		return nil, err
	}
	return &GroupingFuncExpr{
		Args:     args,
		Refs:     refs,
		LevelsUp: level,
	}, nil
}

// transformXmlExpr transforms a XmlExpr node into an analyzed XmlExprQ.
//
// pg: src/backend/parser/parse_expr.c — transformXmlExpr
func (ac *analyzeCtx) transformXmlExpr(xe *nodes.XmlExpr) (AnalyzedExpr, error) {
	// Translate AST XmlOptionType (0=DOCUMENT,1=CONTENT) to catalog constants.
	xmlopt := XmlOptionContent
	if xe.Xmloption == nodes.XMLOPTION_DOCUMENT {
		xmlopt = XmlOptionDocument
	}

	result := &XmlExprQ{
		Op:        int(xe.Op),
		Name:      xe.Name,
		Xmloption: xmlopt,
		TypeOID:   XMLOID,
		TypeMod:   -1,
	}

	switch xe.Op {
	case nodes.IS_DOCUMENT:
		result.TypeOID = BOOLOID
	case nodes.IS_XMLSERIALIZE:
		if xe.Type != 0 {
			result.TypeOID = uint32(xe.Type)
		} else {
			result.TypeOID = TEXTOID
		}
		result.TypeMod = xe.Typmod
	}

	// Named args (xml_attributes / XMLFOREST elements).
	// Parser stores these as ResTarget nodes; extract the expression and
	// the AS alias (ResTarget.Name) so ArgNames stays in sync. XMLELEMENT
	// refuses an attribute name given twice.
	// pg: src/backend/parser/parse_expr.c — transformXmlExpr
	var attrNamed []bool // for each attribute, whether AS names it
	if xe.NamedArgs != nil {
		for _, a := range xe.NamedArgs.Items {
			if rt, ok := a.(*nodes.ResTarget); ok {
				expr, err := ac.transformExpr(rt.Val)
				if err != nil {
					return nil, err
				}
				name := rt.Name
				if cr, ok := rt.Val.(*nodes.ColumnRef); ok && name == "" {
					name = figureColName(cr)
				}
				if name == "" {
					if xe.Op == nodes.IS_XMLELEMENT {
						return nil, &Error{Code: CodeSyntaxError, Message: "unnamed XML attribute value must be a column reference"}
					}
					return nil, &Error{Code: CodeSyntaxError, Message: "unnamed XML element value must be a column reference"}
				}
				named := rt.Name != ""
				if xe.Op == nodes.IS_XMLELEMENT {
					for i, other := range result.ArgNames {
						if sameXMLName(name, named, other, attrNamed[i]) {
							return nil, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("XML attribute name %q appears more than once", name)}
						}
					}
				}
				attrNamed = append(attrNamed, named)
				result.NamedArgs = append(result.NamedArgs, expr)
				result.ArgNames = append(result.ArgNames, name)
			} else {
				expr, err := ac.transformExpr(a)
				if err != nil {
					return nil, err
				}
				attrNamed = append(attrNamed, false)
				result.NamedArgs = append(result.NamedArgs, expr)
				result.ArgNames = append(result.ArgNames, "")
			}
		}
	}

	// Arg names (populated from AST when parser fills ArgNames directly).
	if xe.ArgNames != nil {
		for _, a := range xe.ArgNames.Items {
			if s, ok := a.(*nodes.String); ok {
				result.ArgNames = append(result.ArgNames, s.Str)
			}
		}
	}

	// Each argument is cast to the type the function takes; XMLELEMENT's
	// content takes any type, and XMLPARSE's second is its boolean option.
	// pg: src/backend/parser/parse_expr.c — transformXmlExpr
	if xe.Args != nil {
		for i, a := range xe.Args.Items {
			expr, err := ac.transformExpr(a)
			if err != nil {
				return nil, err
			}
			var target uint32
			var construct string
			switch xe.Op {
			case nodes.IS_XMLCONCAT:
				target, construct = XMLOID, "XMLCONCAT"
			case nodes.IS_XMLPARSE:
				if i == 0 {
					target, construct = TEXTOID, "XMLPARSE"
				}
			case nodes.IS_XMLPI:
				target, construct = TEXTOID, "XMLPI"
			case nodes.IS_XMLROOT:
				target, construct = []uint32{XMLOID, TEXTOID, INT4OID}[min(i, 2)], "XMLROOT"
			case nodes.IS_DOCUMENT:
				target, construct = XMLOID, "IS DOCUMENT"
			}
			if target != 0 {
				cast, err := ac.coerceToSpecificType(expr, target, construct)
				if err != nil && ac.strict() {
					return nil, err
				}
				if err == nil {
					expr = cast
				}
			}
			result.Args = append(result.Args, expr)
		}
	}

	return result, nil
}

// sameXMLName reports whether two attribute names of XMLELEMENT, each given
// by AS (named) or taken from a column reference, map to one XML name. A
// column's name has a leading "xml" and every ':' escaped, a name AS gives
// only a leading ':'; otherwise the two map alike, and different names
// never to one XML name, as the mapping escapes "_x" too.
//
// pg: src/backend/utils/adt/xml.c — map_sql_identifier_to_xml_name
func sameXMLName(a string, aNamed bool, b string, bNamed bool) bool {
	if a == "" || a != b {
		return false
	}
	if aNamed == bNamed {
		return true
	}
	return !(len(a) >= 3 && strings.EqualFold(a[:3], "xml")) && !strings.Contains(a[1:], ":")
}

// transformXmlSerialize transforms an XMLSERIALIZE expression into an XmlExprQ.
//
// pg: src/backend/parser/parse_expr.c — transformXmlSerialize
func (ac *analyzeCtx) transformXmlSerialize(xs *nodes.XmlSerialize) (AnalyzedExpr, error) {
	// Transform the inner expression.
	arg, err := ac.transformExpr(xs.Expr)
	if err != nil {
		return nil, err
	}

	// Resolve target type.
	var typeOID uint32 = TEXTOID
	var typMod int32 = -1
	if xs.TypeName != nil {
		typeOID, typMod, err = ac.catalog.resolveTypeName(xs.TypeName)
		if err != nil {
			return nil, err
		}
	}

	// Translate AST XmlOptionType to catalog constants.
	serializeOpt := XmlOptionContent
	if xs.Xmloption == nodes.XMLOPTION_DOCUMENT {
		serializeOpt = XmlOptionDocument
	}

	// The argument is xml, and the text the function returns must cast
	// implicitly to the type it is serialized as.
	// pg: src/backend/parser/parse_expr.c — transformXmlSerialize
	if cast, err := ac.coerceToSpecificType(arg, XMLOID, "XMLSERIALIZE"); err == nil {
		arg = cast
	} else if ac.strict() {
		return nil, err
	}
	if !ac.catalog.CanCoerce(TEXTOID, typeOID, 'i') && ac.strict() {
		return nil, &Error{Code: CodeCannotCoerce, Message: fmt.Sprintf("cannot cast XMLSERIALIZE result to %s", ac.catalog.FormatType(typeOID, -1))}
	}

	return &XmlExprQ{
		Op:        XmlOpSerialize,
		Indent:    xs.Indent,
		Xmloption: serializeOpt,
		Args:      []AnalyzedExpr{arg},
		TypeOID:   typeOID,
		TypeMod:   typMod,
	}, nil
}

// transformRangeTableSampleItem processes a RangeTableSample FROM clause item.
// It first transforms the relation, then attaches the tablesample clause.
//
// pg: src/backend/parser/parse_clause.c — transformRangeTableSample
func (ac *analyzeCtx) transformRangeTableSampleItem(rts *nodes.RangeTableSample) (JoinNode, error) {
	// Transform the inner relation.
	jn, err := ac.transformFromClauseItem(rts.Relation)
	if err != nil {
		return nil, err
	}
	// The inner item should be a RangeTableRef.
	rtRef, ok := jn.(*RangeTableRef)
	if !ok {
		return nil, fmt.Errorf("TABLESAMPLE on non-table item")
	}
	rte := ac.query.RangeTable[rtRef.RTIndex]
	if rel := ac.catalog.rteRelation(rte); ac.strict() && (rel == nil || rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'm') {
		return nil, &Error{Code: CodeFeatureNotSupported, Message: "TABLESAMPLE clause can only be applied to tables and materialized views"}
	}
	if err := ac.transformRangeTableSample(rts, rte); err != nil {
		return nil, err
	}
	return jn, nil
}

// transformRangeTableFunc processes an XMLTABLE(...) FROM clause item.
//
// pg: src/backend/parser/parse_clause.c — transformRangeTableFunc
func (ac *analyzeCtx) transformRangeTableFunc(rtf *nodes.RangeTableFunc) (JoinNode, error) {
	tf := &TableFuncQ{}
	if rtf.Docexpr != nil {
		expr, err := ac.transformExpr(rtf.Docexpr)
		if err != nil {
			return nil, err
		}
		expr, err = ac.coerceToTargetType(expr, expr.exprType(), XMLOID, 'a', 'i')
		if err != nil {
			return nil, err
		}
		tf.DocExpr = expr
	}
	if rtf.Rowexpr != nil {
		expr, err := ac.transformExpr(rtf.Rowexpr)
		if err != nil {
			return nil, err
		}
		expr, err = ac.coerceToTargetType(expr, expr.exprType(), TEXTOID, 'a', 'i')
		if err != nil {
			return nil, err
		}
		tf.RowExpr = expr
	}
	if rtf.Namespaces != nil {
		for _, item := range rtf.Namespaces.Items {
			if rt, ok := item.(*nodes.ResTarget); ok && rt != nil && rt.Val != nil {
				expr, err := ac.transformExpr(rt.Val)
				if err != nil {
					return nil, err
				}
				expr, err = ac.coerceToTargetType(expr, expr.exprType(), TEXTOID, 'a', 'i')
				if err != nil {
					return nil, err
				}
				tf.Namespaces = append(tf.Namespaces, TableFuncNamespaceQ{
					Name: rt.Name,
					Expr: expr,
				})
			}
		}
	}

	var colNames []string
	var colTypes []uint32
	var colTypMods []int32
	var colCollations []uint32
	if rtf.Columns != nil {
		seen := make(map[string]bool, len(rtf.Columns.Items))
		for _, item := range rtf.Columns.Items {
			col, ok := item.(*nodes.RangeTableFuncCol)
			if !ok || col == nil {
				continue
			}
			if seen[col.Colname] {
				return nil, &Error{
					Code:    CodeDuplicateColumn,
					Message: fmt.Sprintf("column name %q is not unique", col.Colname),
				}
			}
			seen[col.Colname] = true
			if col.ForOrdinality {
				colNames = append(colNames, col.Colname)
				colTypes = append(colTypes, INT4OID)
				colTypMods = append(colTypMods, -1)
				colCollations = append(colCollations, 0)
				tf.Columns = append(tf.Columns, TableFuncColQ{
					Name:          col.Colname,
					TypeOID:       INT4OID,
					TypeMod:       -1,
					ForOrdinality: true,
				})
				continue
			}
			var typeOID uint32 = TEXTOID
			var typMod int32 = -1
			if col.TypeName != nil {
				var err error
				typeOID, typMod, err = ac.catalog.resolveTypeName(col.TypeName)
				if err != nil {
					return nil, err
				}
			}
			var colExpr, defExpr AnalyzedExpr
			if col.Colexpr != nil {
				var err error
				colExpr, err = ac.transformExpr(col.Colexpr)
				if err != nil {
					return nil, err
				}
				colExpr, err = ac.coerceToTargetType(colExpr, colExpr.exprType(), TEXTOID, 'a', 'i')
				if err != nil {
					return nil, err
				}
			}
			if col.Coldefexpr != nil {
				var err error
				defExpr, err = ac.transformExpr(col.Coldefexpr)
				if err != nil {
					return nil, err
				}
				defExpr, err = ac.coerceToTargetType(defExpr, defExpr.exprType(), typeOID, 'a', 'i')
				if err != nil {
					return nil, err
				}
			}
			colNames = append(colNames, col.Colname)
			colTypes = append(colTypes, typeOID)
			colTypMods = append(colTypMods, typMod)
			colCollations = append(colCollations, ac.catalog.typeCollation(typeOID))
			tf.Columns = append(tf.Columns, TableFuncColQ{
				Name:        col.Colname,
				TypeOID:     typeOID,
				TypeMod:     typMod,
				IsNotNull:   col.IsNotNull,
				ColExpr:     colExpr,
				DefaultExpr: defExpr,
			})
		}
	}

	rte := &RangeTableEntry{
		Kind:          RTETableFunc,
		ERef:          "xmltable",
		ColNames:      colNames,
		ColTypes:      colTypes,
		ColTypMods:    colTypMods,
		ColCollations: colCollations,
		TableFunc:     tf,
	}
	if rtf.Alias != nil && rtf.Alias.Aliasname != "" {
		rte.Alias, rte.ERef = rtf.Alias.Aliasname, rtf.Alias.Aliasname
	}
	return ac.addTableFunc(rte, rtf.Alias, rtf.Lateral)
}

// transformRangeTableSample processes a TABLESAMPLE clause and attaches it to the RTE.
//
// pg: src/backend/parser/parse_clause.c — transformRangeTableSample
func (ac *analyzeCtx) transformRangeTableSample(rts *nodes.RangeTableSample, rte *RangeTableEntry) error {
	ts := &TablesampleClauseQ{}

	// Method name.
	if rts.Method != nil {
		for _, item := range rts.Method.Items {
			if s, ok := item.(*nodes.String); ok {
				ts.Method = s.Str
			}
		}
		if err := ac.catalog.validateTablesampleMethod(rts.Method); err != nil {
			return err
		}
	}

	// Args.
	if rts.Args != nil {
		for _, a := range rts.Args.Items {
			expr, err := ac.transformClause(a, clauseFromFunction)
			if err != nil {
				return err
			}
			ts.Args = append(ts.Args, expr)
		}
	}

	// REPEATABLE.
	if rts.Repeatable != nil {
		expr, err := ac.transformClause(rts.Repeatable, clauseFromFunction)
		if err != nil {
			return err
		}
		ts.Repeatable = expr
	}

	rte.Tablesample = ts
	return nil
}

// validateTablesampleMethod checks that the TABLESAMPLE method exists as a
// tsm_handler function.
//
// pg: src/backend/parser/parse_clause.c — transformRangeTableSample
func (c *Catalog) validateTablesampleMethod(method *nodes.List) error {
	fSchema, fName := qualifiedName(method)
	var searchNS []uint32
	if fSchema != "" {
		ns := c.schemaByName[fSchema]
		if ns == nil {
			return errUndefinedSchema(fSchema)
		}
		searchNS = []uint32{ns.OID}
	} else {
		searchNS = c.routineSearchPathWithCatalog()
	}
	shown := fName
	if fSchema != "" {
		shown = fSchema + "." + fName
	}
	for _, nsOID := range searchNS {
		for _, p := range c.procByName[fName] {
			if p.Kind == 'p' || len(p.ArgTypes) != 1 || p.ArgTypes[0] != INTERNALOID {
				continue
			}
			pNS := uint32(PGCatalogNamespace)
			if p.OID >= FirstNormalObjectId {
				up := c.userProcs[p.OID]
				if up == nil || up.Schema == nil {
					continue
				}
				pNS = up.Schema.OID
			}
			if pNS != nsOID {
				continue
			}
			if !c.mayReturn(p, TSMHANDLEROID) {
				return &Error{
					Code:    CodeWrongObjectType,
					Message: fmt.Sprintf("function %s must return type tsm_handler", shown),
				}
			}
			return nil
		}
	}
	return &Error{
		Code:    CodeUndefinedObject,
		Message: fmt.Sprintf("tablesample method %s does not exist", shown),
	}
}

// setOpKeyword returns the SQL keyword for a set operation.
func setOpKeyword(op nodes.SetOperation) string {
	switch op {
	case nodes.SETOP_UNION:
		return "UNION"
	case nodes.SETOP_INTERSECT:
		return "INTERSECT"
	case nodes.SETOP_EXCEPT:
		return "EXCEPT"
	default:
		return "SET"
	}
}

// --- JSON Expression Transformers (PG16+) ---

// transformJsonIsPredicate transforms expr IS [NOT] JSON [OBJECT|ARRAY|SCALAR].
//
// pg: src/backend/parser/parse_expr.c — transformJsonIsPredicate
func (ac *analyzeCtx) transformJsonIsPredicate(n *nodes.JsonIsPredicate) (AnalyzedExpr, error) {
	expr, typ, err := ac.transformJsonParseArg(n.Expr, n.Format)
	if err != nil {
		return nil, err
	}
	if typ != TEXTOID && typ != JSONOID && typ != JSONBOID && ac.strict() {
		return nil, errDatatypeMismatch(fmt.Sprintf("cannot use type %s in IS JSON predicate", ac.catalog.formatType(typ, -1)))
	}
	return &JsonIsPredicateExpr{
		Expr:       expr,
		ItemType:   int(n.ItemType),
		UniqueKeys: n.UniqueKeys,
		IsNot:      false, // PG wraps NOT externally via BoolExpr
	}, nil
}

// transformJsonParseArg transforms the document IS JSON and JSON(... WITH
// UNIQUE KEYS) parse, and returns the type it is read as: text for bytea
// and for an unknown or string-category value, which must coerce to text
// implicitly, and its own type for any other.
//
// pg: src/backend/parser/parse_expr.c — transformJsonParseArg
func (ac *analyzeCtx) transformJsonParseArg(raw nodes.Node, format *nodes.JsonFormat) (AnalyzedExpr, uint32, error) {
	expr, err := ac.transformExpr(raw)
	if err != nil {
		return nil, 0, err
	}
	c := ac.catalog
	typ := expr.exprType()
	if typ == BYTEAOID {
		return expr, TEXTOID, nil
	}
	if typ == UNKNOWNOID || c.jsonTypeCategory(typ) == 'S' {
		if typ != TEXTOID && typ != UNKNOWNOID && !c.CanCoerce(typ, TEXTOID, 'i') && ac.strict() {
			return nil, 0, &Error{Code: CodeCannotCoerce, Message: fmt.Sprintf("cannot cast type %s to text", c.formatType(typ, -1))}
		}
		typ = TEXTOID
	}
	if format != nil && format.Encoding != nodes.JS_ENC_DEFAULT && ac.strict() {
		return nil, 0, &Error{Code: CodeFeatureNotSupported, Message: "cannot use JSON FORMAT ENCODING clause for non-bytea input types"}
	}
	return expr, typ, nil
}

// jsonTypeCategory is the category get_type_category_preferred reads for
// typ, which a domain copies from its base type.
func (c *Catalog) jsonTypeCategory(typ uint32) byte {
	if t := c.typeByOID[c.getBaseType(typ)]; t != nil {
		return t.Category
	}
	return 0
}

// transformJsonOutput resolves an optional SQL/JSON RETURNING clause: its
// type, and whether one is written. A RETURNING type may not be a set, nor
// on later releases a pseudo-type, and its FORMAT clause must suit it;
// allowFormat lets FORMAT JSON follow a type that is not a string.
//
// pg: src/backend/parser/parse_expr.c — transformJsonOutput, checkJsonOutputFormat
func (ac *analyzeCtx) transformJsonOutput(output *nodes.JsonOutput, allowFormat bool) (uint32, int32, bool, error) {
	if output == nil || output.TypeName == nil {
		return 0, -1, false, nil
	}
	c := ac.catalog
	typ, typmod, err := c.resolveTypeName(output.TypeName)
	if err != nil {
		return 0, -1, false, err
	}
	if output.TypeName.Setof {
		return 0, -1, false, &Error{Code: CodeFeatureNotSupported, Message: "returning SETOF types is not supported in SQL/JSON functions"}
	}
	if t := c.typeByOID[typ]; c.release.jsonOutputRefusesPseudoTypes && t != nil && t.Type == 'p' {
		return 0, -1, false, &Error{Code: CodeFeatureNotSupported, Message: "returning pseudo-types is not supported in SQL/JSON functions"}
	}
	f := output.Format
	if f == nil || f.FormatType == nodes.JS_FORMAT_DEFAULT || !ac.strict() {
		return typ, typmod, true, nil
	}
	if !allowFormat && typ != BYTEAOID && typ != JSONOID && typ != JSONBOID && c.jsonTypeCategory(typ) != 'S' {
		return 0, -1, false, &Error{Code: CodeFeatureNotSupported, Message: "cannot use JSON format with non-string output types"}
	}
	if f.FormatType == nodes.JS_FORMAT_JSON {
		if typ != BYTEAOID && f.Encoding != nodes.JS_ENC_DEFAULT {
			return 0, -1, false, &Error{Code: CodeFeatureNotSupported, Message: "cannot set JSON encoding for non-bytea output types"}
		}
		if f.Encoding != nodes.JS_ENC_DEFAULT && f.Encoding != nodes.JS_ENC_UTF8 {
			return 0, -1, false, &Error{Code: CodeFeatureNotSupported, Message: "unsupported JSON encoding"}
		}
	}
	return typ, typmod, true, nil
}

// jsonConstructorOutput resolves the RETURNING clause of a SQL/JSON
// constructor, after its arguments. Without one it returns jsonb when an
// argument is jsonb, and json otherwise; a RETURNING type json does not
// coerce to is refused, but bytea, which it is encoded to.
//
// pg: src/backend/parser/parse_expr.c — transformJsonConstructorOutput, coerceJsonFuncExpr
func (ac *analyzeCtx) jsonConstructorOutput(output *nodes.JsonOutput, args []AnalyzedExpr) (uint32, int32, bool, error) {
	typ, typmod, has, err := ac.transformJsonOutput(output, true)
	if err != nil || !has {
		typ = JSONOID
		for _, arg := range args {
			if arg != nil && arg.exprType() == JSONBOID {
				typ = JSONBOID
				break
			}
		}
		return typ, -1, false, err
	}
	if typ != BYTEAOID && !ac.catalog.CanCoerce(JSONOID, typ, 'e') {
		return 0, -1, false, &Error{
			Code:    CodeCannotCoerce,
			Message: fmt.Sprintf("cannot cast type json to %s", ac.catalog.typeName(typ)),
		}
	}
	return typ, typmod, true, nil
}

// transformJsonValueArg transforms a SQL/JSON value expression, retaining
// any explicit FORMAT JSON/JSONB clause. The value is formatted as json or
// jsonb when FORMAT says so, or by defaultFormat unless it is json or jsonb
// already; then, when the caller takes no target, it must be a string or
// bytea, and when it does, it must cast to target. A PASSING argument
// (isArg) is taken as it is, or with to_jsonb.
//
// pg: src/backend/parser/parse_expr.c — transformJsonValueExpr
func (ac *analyzeCtx) transformJsonValueArg(jve *nodes.JsonValueExpr, defaultFormat nodes.JsonFormatType, target uint32, isArg bool) (AnalyzedExpr, error) {
	expr, err := ac.transformExpr(jve.RawExpr)
	if err != nil {
		return nil, err
	}
	if expr.exprType() == UNKNOWNOID {
		if expr, err = ac.coerceToTargetType(expr, UNKNOWNOID, TEXTOID, 'i', 'i'); err != nil {
			return nil, err
		}
	}
	if ac.strict() {
		if err := ac.catalog.checkJsonValueFormat(expr.exprType(), jve.Format, defaultFormat, target, isArg); err != nil {
			return nil, err
		}
	}
	if jve.Format != nil && jve.Format.FormatType != nodes.JS_FORMAT_DEFAULT {
		return &JsonValueExprQ{
			Expr:       expr,
			Format:     int(jve.Format.FormatType),
			ResultType: expr.exprType(),
		}, nil
	}
	return expr, nil
}

// checkJsonValueFormat refuses a SQL/JSON value of type typ that its format
// cannot read; see transformJsonValueArg.
//
// pg: src/backend/parser/parse_expr.c — transformJsonValueExpr
func (c *Catalog) checkJsonValueFormat(typ uint32, f *nodes.JsonFormat, defaultFormat nodes.JsonFormatType, target uint32, isArg bool) error {
	isJSON := typ == JSONOID || typ == JSONBOID
	explicit := f != nil && f.FormatType != nodes.JS_FORMAT_DEFAULT
	format := defaultFormat
	switch {
	case explicit:
		if f.Encoding != nodes.JS_ENC_DEFAULT && typ != BYTEAOID {
			return errDatatypeMismatch("JSON ENCODING clause is only allowed for bytea input type")
		}
		format = f.FormatType
		if isJSON {
			format = nodes.JS_FORMAT_DEFAULT
		}
	case isArg:
		return nil
	case isJSON:
		format = nodes.JS_FORMAT_DEFAULT
	}
	if format == nodes.JS_FORMAT_DEFAULT && (target == 0 || typ == target) {
		return nil
	}
	if target == 0 {
		if !isArg && typ != BYTEAOID && c.jsonTypeCategory(typ) != 'S' {
			which := "implicit"
			if explicit {
				which = "explicit"
			}
			return errDatatypeMismatch(fmt.Sprintf("cannot use non-string types with %s FORMAT JSON clause", which))
		}
		return nil
	}
	from := typ
	if format == nodes.JS_FORMAT_JSON && typ == BYTEAOID {
		from = TEXTOID
	}
	if from != target && !c.CanCoerce(from, target, 'e') {
		return &Error{Code: CodeCannotCoerce, Message: fmt.Sprintf("cannot cast type %s to %s", c.formatType(from, -1), c.formatType(target, -1))}
	}
	return nil
}

// transformJsonObjectConstructor transforms JSON_OBJECT(...).
//
// pg: src/backend/parser/parse_expr.c — transformJsonObjectConstructor
func (ac *analyzeCtx) transformJsonObjectConstructor(n *nodes.JsonObjectConstructor) (AnalyzedExpr, error) {
	var args []AnalyzedExpr
	if n.Exprs != nil {
		for _, item := range n.Exprs.Items {
			if kv, ok := item.(*nodes.JsonKeyValue); ok {
				// Transform key
				keyExpr, err := ac.transformExpr(kv.Key)
				if err != nil {
					return nil, err
				}
				args = append(args, keyExpr)
				// Transform value
				if kv.Value != nil {
					valExpr, err := ac.transformJsonValueArg(kv.Value, nodes.JS_FORMAT_DEFAULT, 0, false)
					if err != nil {
						return nil, err
					}
					args = append(args, valExpr)
				}
			}
		}
	}
	resultType, resultTypMod, hasReturning, err := ac.jsonConstructorOutput(n.Output, args)
	if err != nil {
		return nil, err
	}
	return &JsonConstructorExprQ{
		ConstructorType: JsonConstructorObject,
		Args:            args,
		AbsentOnNull:    n.AbsentOnNull,
		UniqueKeys:      n.UniqueKeys,
		HasReturning:    hasReturning,
		ResultType:      resultType,
		ResultTypeMod:   resultTypMod,
	}, nil
}

// transformJsonArrayConstructor transforms JSON_ARRAY(...).
//
// pg: src/backend/parser/parse_expr.c — transformJsonArrayConstructor
func (ac *analyzeCtx) transformJsonArrayConstructor(n *nodes.JsonArrayConstructor) (AnalyzedExpr, error) {
	var args []AnalyzedExpr
	if n.Exprs != nil {
		for _, item := range n.Exprs.Items {
			if jve, ok := item.(*nodes.JsonValueExpr); ok {
				expr, err := ac.transformJsonValueArg(jve, nodes.JS_FORMAT_DEFAULT, 0, false)
				if err != nil {
					return nil, err
				}
				args = append(args, expr)
			} else {
				expr, err := ac.transformExpr(item)
				if err != nil {
					return nil, err
				}
				args = append(args, expr)
			}
		}
	}
	resultType, resultTypMod, hasReturning, err := ac.jsonConstructorOutput(n.Output, args)
	if err != nil {
		return nil, err
	}
	return &JsonConstructorExprQ{
		ConstructorType: JsonConstructorArray,
		Args:            args,
		AbsentOnNull:    n.AbsentOnNull,
		HasReturning:    hasReturning,
		ResultType:      resultType,
		ResultTypeMod:   resultTypMod,
	}, nil
}

// transformJsonArrayQueryConstructor rewrites JSON_ARRAY(query) to
// (SELECT JSON_ARRAYAGG(a) FROM (query) q(a)).
//
// pg: src/backend/parser/parse_expr.c — transformJsonArrayQueryConstructor
func (ac *analyzeCtx) transformJsonArrayQueryConstructor(n *nodes.JsonArrayQueryConstructor) (AnalyzedExpr, error) {
	sub, ok := n.Query.(*nodes.SelectStmt)
	if !ok {
		return nil, fmt.Errorf("JSON_ARRAY subquery is not a SELECT")
	}
	onlyOne := &Error{Code: CodeSyntaxError, Message: "subquery must return only one column"}
	// The query is analyzed alone first, and must return one column, before
	// the subquery it is turned into is.
	refused := ac.checkSubquery()
	if refused != nil || sub.Op == nodes.SETOP_NONE && sub.TargetList == nil && sub.ValuesLists == nil {
		q, err := ac.analyzeSubSelect(sub)
		if err != nil {
			return nil, err
		}
		if len(nonJunkTargetEntries(q.TargetList)) != 1 {
			return nil, onlyOne
		}
		if refused != nil {
			return nil, refused
		}
	}
	list := func(items ...nodes.Node) *nodes.List { return &nodes.List{Items: items} }
	name := func(s string) nodes.Node { return &nodes.String{Str: s} }
	expr, err := ac.transformSubLink(&nodes.SubLink{
		SubLinkType: int(nodes.EXPR_SUBLINK),
		Subselect: &nodes.SelectStmt{
			TargetList: list(&nodes.ResTarget{Val: &nodes.JsonArrayAgg{
				Arg:          &nodes.JsonValueExpr{RawExpr: &nodes.ColumnRef{Fields: list(name("q"), name("a"))}, Format: n.Format},
				AbsentOnNull: true,
				Constructor:  &nodes.JsonAggConstructor{Output: n.Output},
			}}),
			FromClause: list(&nodes.RangeSubselect{Subquery: sub, Alias: &nodes.Alias{Aliasname: "q", Colnames: list(name("a"))}}),
		},
	})
	if err == nil && len(expr.(*SubLinkExpr).SubQuery.RangeTable[0].ColNames) != 1 {
		return nil, onlyOne
	}
	return expr, err
}

// transformJsonAggClauses analyzes common FILTER / ORDER BY / OVER / RETURNING
// clauses of JSON_ARRAYAGG and JSON_OBJECTAGG.
// args are the call's arguments, before which srfs set-returning calls came.
func (ac *analyzeCtx) transformJsonAggClauses(c *nodes.JsonAggConstructor, args []AnalyzedExpr, srfs int) (
	resultType uint32, resultTypMod int32, hasReturning bool, aggOrder []*AggSortBy, aggFilter AnalyzedExpr, hasOver bool, winRef uint32, level int, err error,
) {
	if c == nil {
		resultType, resultTypMod, _, _ = ac.jsonConstructorOutput(nil, args)
		level, err = ac.callLevel("aggregate functions", args, nil)
		return
	}
	resultType, resultTypMod, hasReturning, err = ac.jsonConstructorOutput(c.Output, args)
	if err != nil {
		return
	}
	if c.Agg_filter != nil {
		aggFilter, err = ac.transformCondition(c.Agg_filter, clauseFilter, "FILTER")
		if err != nil {
			return
		}
	}
	if c.Agg_order != nil {
		aggOrder, err = ac.transformAggOrder(c.Agg_order)
		if err != nil {
			return
		}
	}
	if c.Over != nil {
		if len(aggOrder) > 0 {
			err = &Error{
				Code:    CodeFeatureNotSupported,
				Message: "aggregate ORDER BY is not implemented for window functions",
			}
			return
		}
		if err = ac.checkWindowCall(append(slices.Clone(args), aggFilter)); err != nil {
			return
		}
		if ac.srfs != srfs && ac.strict() {
			err = errWindowHoldsSRF
			return
		}
		winRef, err = ac.resolveWindowDef(c.Over)
		hasOver = true
		return
	}
	args = append(slices.Clone(args), aggFilter)
	for _, sb := range aggOrder {
		args = append(args, sb.Expr)
	}
	level, err = ac.callLevel("aggregate functions", args, nil)
	return
}

// transformJsonArrayAgg transforms JSON_ARRAYAGG(...).
//
// pg: src/backend/parser/parse_expr.c — transformJsonArrayAgg
func (ac *analyzeCtx) transformJsonArrayAgg(n *nodes.JsonArrayAgg) (AnalyzedExpr, error) {
	srfs := ac.srfs
	var args []AnalyzedExpr
	if n.Arg != nil {
		expr, err := ac.transformJsonValueArg(n.Arg, nodes.JS_FORMAT_DEFAULT, 0, false)
		if err != nil {
			return nil, err
		}
		args = append(args, expr)
	}
	resultType, resultTypMod, hasReturning, aggOrder, aggFilter, hasOver, winRef, level, err := ac.transformJsonAggClauses(n.Constructor, args, srfs)
	if err != nil {
		return nil, err
	}
	return &JsonConstructorExprQ{
		LevelsUp:        level,
		ConstructorType: JsonConstructorArrayAgg,
		Args:            args,
		AggOrder:        aggOrder,
		AggFilter:       aggFilter,
		HasOver:         hasOver,
		WinRef:          winRef,
		AbsentOnNull:    n.AbsentOnNull,
		HasReturning:    hasReturning,
		ResultType:      resultType,
		ResultTypeMod:   resultTypMod,
	}, nil
}

// transformJsonObjectAgg transforms JSON_OBJECTAGG(...).
//
// pg: src/backend/parser/parse_expr.c — transformJsonObjectAgg
func (ac *analyzeCtx) transformJsonObjectAgg(n *nodes.JsonObjectAgg) (AnalyzedExpr, error) {
	srfs := ac.srfs
	var args []AnalyzedExpr
	if n.Arg != nil {
		if n.Arg.Key != nil {
			keyExpr, err := ac.transformExpr(n.Arg.Key)
			if err != nil {
				return nil, err
			}
			args = append(args, keyExpr)
		}
		if n.Arg.Value != nil {
			valExpr, err := ac.transformJsonValueArg(n.Arg.Value, nodes.JS_FORMAT_DEFAULT, 0, false)
			if err != nil {
				return nil, err
			}
			args = append(args, valExpr)
		}
	}
	resultType, resultTypMod, hasReturning, aggOrder, aggFilter, hasOver, winRef, level, err := ac.transformJsonAggClauses(n.Constructor, args, srfs)
	if err != nil {
		return nil, err
	}
	return &JsonConstructorExprQ{
		LevelsUp:        level,
		ConstructorType: JsonConstructorObjectAgg,
		Args:            args,
		AggOrder:        aggOrder,
		AggFilter:       aggFilter,
		HasOver:         hasOver,
		WinRef:          winRef,
		AbsentOnNull:    n.AbsentOnNull,
		UniqueKeys:      n.UniqueKeys,
		HasReturning:    hasReturning,
		ResultType:      resultType,
		ResultTypeMod:   resultTypMod,
	}, nil
}

// transformJsonValueExpr transforms a JsonValueExpr (inner expression).
func (ac *analyzeCtx) transformJsonValueExpr(n *nodes.JsonValueExpr) (AnalyzedExpr, error) {
	expr, err := ac.transformExpr(n.RawExpr)
	if err != nil {
		return nil, err
	}
	format := 0
	if n.Format != nil {
		format = int(n.Format.FormatType)
	}
	return &JsonValueExprQ{
		Expr:       expr,
		Format:     format,
		ResultType: expr.exprType(),
	}, nil
}

// transformJsonScalarExpr transforms JSON_SCALAR().
func (ac *analyzeCtx) transformJsonScalarExpr(n *nodes.JsonScalarExpr) (AnalyzedExpr, error) {
	expr, err := ac.transformExpr(n.Expr)
	if err != nil {
		return nil, err
	}
	return &JsonConstructorExprQ{
		ConstructorType: JsonConstructorScalar,
		Args:            []AnalyzedExpr{expr},
		ResultType:      JSONOID,
		ResultTypeMod:   -1,
	}, nil
}

// transformJsonParseExpr transforms JSON() parse expression. WITH UNIQUE
// KEYS reads a string, which the executor parses; without, the value is cast
// to json.
//
// pg: src/backend/parser/parse_expr.c — transformJsonParseExpr
func (ac *analyzeCtx) transformJsonParseExpr(n *nodes.JsonParseExpr) (AnalyzedExpr, error) {
	var inner AnalyzedExpr
	if n.Expr != nil {
		var err error
		if n.UniqueKeys {
			var typ uint32
			if inner, typ, err = ac.transformJsonParseArg(n.Expr.RawExpr, n.Expr.Format); err != nil {
				return nil, err
			}
			if typ != TEXTOID && ac.strict() {
				return nil, errDatatypeMismatch("cannot use non-string types with WITH UNIQUE KEYS clause")
			}
			if f := n.Expr.Format; f != nil && f.FormatType != nodes.JS_FORMAT_DEFAULT {
				inner = &JsonValueExprQ{Expr: inner, Format: int(f.FormatType), ResultType: inner.exprType()}
			}
		} else if inner, err = ac.transformJsonValueArg(n.Expr, nodes.JS_FORMAT_JSON, JSONOID, false); err != nil {
			return nil, err
		}
	}
	return &JsonConstructorExprQ{
		ConstructorType: JsonConstructorParse,
		Args:            []AnalyzedExpr{inner},
		UniqueKeys:      n.UniqueKeys,
		ResultType:      JSONOID,
		ResultTypeMod:   -1,
	}, nil
}

// transformJsonSerializeExpr transforms JSON_SERIALIZE().
//
// pg: src/backend/parser/parse_expr.c — transformJsonSerializeExpr
func (ac *analyzeCtx) transformJsonSerializeExpr(n *nodes.JsonSerializeExpr) (AnalyzedExpr, error) {
	var inner AnalyzedExpr
	if n.Expr != nil {
		var err error
		inner, err = ac.transformJsonValueArg(n.Expr, nodes.JS_FORMAT_JSON, 0, false)
		if err != nil {
			return nil, err
		}
	}
	typ, typmod := uint32(TEXTOID), int32(-1)
	if n.Output != nil && n.Output.TypeName != nil {
		var err error
		if typ, typmod, _, err = ac.transformJsonOutput(n.Output, true); err != nil {
			return nil, err
		}
		if typ != BYTEAOID && ac.catalog.jsonTypeCategory(typ) != 'S' {
			return nil, &Error{Code: CodeDatatypeMismatch, Message: fmt.Sprintf("cannot use type %s in RETURNING clause of JSON_SERIALIZE()", ac.catalog.typeName(typ))}
		}
	}
	return &JsonConstructorExprQ{
		ConstructorType: JsonConstructorSerialize,
		Args:            []AnalyzedExpr{inner},
		ResultType:      typ,
		ResultTypeMod:   typmod,
	}, nil
}

// transformLimit transforms a LIMIT or OFFSET argument, nil for none.
//
// pg: src/backend/parser/parse_clause.c — transformLimitClause
func (ac *analyzeCtx) transformLimit(n nodes.Node, clause *queryClause) (AnalyzedExpr, error) {
	if n == nil {
		return nil, nil
	}
	expr, err := ac.transformClause(n, clause)
	if err != nil || ac.catalog.snapshot {
		return expr, err
	}
	if expr, err = ac.coerceToBigint(expr, clause.name); err != nil {
		return nil, err
	}
	return expr, checkVarFree(expr, clause.name)
}

// coerceToBigint casts the row count of a clause to bigint.
func (ac *analyzeCtx) coerceToBigint(expr AnalyzedExpr, construct string) (AnalyzedExpr, error) {
	return ac.coerceToSpecificType(expr, INT8OID, construct)
}

// coerceToSpecificType casts the argument of a construct to the type the
// construct takes, as an assignment would.
//
// pg: src/backend/parser/parse_coerce.c — coerce_to_specific_type
func (ac *analyzeCtx) coerceToSpecificType(expr AnalyzedExpr, target uint32, construct string) (AnalyzedExpr, error) {
	typ := expr.exprType()
	if typ != UNKNOWNOID && !ac.catalog.CanCoerce(typ, target, 'a') {
		return nil, errDatatypeMismatch(fmt.Sprintf("argument of %s must be type %s, not type %s", construct, ac.catalog.FormatType(target, -1), ac.catalog.FormatType(typ, -1)))
	}
	coerced, err := ac.coerceToTargetType(expr, typ, target, 'a', 'i')
	if err == nil && ac.catalog.returnsSet(coerced) {
		return nil, errDatatypeMismatch(fmt.Sprintf("argument of %s must not return a set", construct))
	}
	return coerced, err
}

// checkVarFree refuses an expression that reads a column of its own query.
//
// pg: src/backend/parser/parse_clause.c — checkExprIsVarFree
func checkVarFree(expr AnalyzedExpr, construct string) error {
	if readsThisLevel(expr) {
		return &Error{Code: CodeInvalidColumnReference, Message: "argument of " + construct + " must not contain variables"}
	}
	return nil
}
