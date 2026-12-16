package catalog

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// GetViewDefinition returns the SQL definition of a view,
// matching pg_get_viewdef() output format.
//
// When pretty is false, matches pg_get_viewdef(oid) (PRETTYFLAG_INDENT only).
// When pretty is true, matches pg_get_viewdef(oid, true) (PRETTYFLAG_INDENT | PRETTYFLAG_PAREN).
//
// pg: src/backend/utils/adt/ruleutils.c — pg_get_viewdef_worker
func (c *Catalog) GetViewDefinition(schema, name string, pretty ...bool) (string, error) {
	rel := c.GetRelation(schema, name)
	if rel == nil {
		return "", errUndefinedTable(name)
	}
	if rel.RelKind != 'v' {
		return "", errWrongObjectType(name, "a view")
	}
	p := false
	if len(pretty) > 0 {
		p = pretty[0]
	}
	return c.deparseRelationQuery(rel, p)
}

// GetMatViewDefinition returns the SQL definition of a materialized view,
// matching pg_get_viewdef() output format (PG's pg_get_viewdef works on matviews too).
//
// When pretty is false, matches pg_get_viewdef(oid) (PRETTYFLAG_INDENT only).
// When pretty is true, matches pg_get_viewdef(oid, true) (PRETTYFLAG_INDENT | PRETTYFLAG_PAREN).
//
// pg: src/backend/utils/adt/ruleutils.c — pg_get_viewdef_worker
func (c *Catalog) GetMatViewDefinition(schema, name string, pretty ...bool) (string, error) {
	rel := c.GetRelation(schema, name)
	if rel == nil {
		return "", errUndefinedTable(name)
	}
	if rel.RelKind != 'm' {
		return "", errWrongObjectType(name, "a materialized view")
	}
	p := false
	if len(pretty) > 0 {
		p = pretty[0]
	}
	return c.deparseRelationQuery(rel, p)
}

// deparseRelationQuery deparses the AnalyzedQuery of a view or matview.
//
// pretty=false: PRETTYFLAG_INDENT only (matches pg_get_viewdef(oid))
// pretty=true: PRETTYFLAG_INDENT | PRETTYFLAG_PAREN (matches pg_get_viewdef(oid, true))
//
// (pgddl helper — shared implementation for GetViewDefinition/GetMatViewDefinition)
func (c *Catalog) deparseRelationQuery(rel *Relation, pretty bool) (string, error) {
	if rel.AnalyzedQuery == nil {
		return "", nil
	}

	ctx := &deparseCtx{
		catalog:     c,
		buf:         &bytes.Buffer{},
		indentLevel: 0,
		// pg: src/backend/utils/adt/ruleutils.c — pg_get_viewdef_worker
		prettyIndent:       true,
		prettyParen:        pretty,
		hasParentNamespace: false,
		wrapColumn:         0, // 0 = always wrap (PG's WRAP_COLUMN_DEFAULT for pg_get_viewdef)
		colNamesVisible:    true,
	}

	for _, col := range rel.Columns {
		ctx.resultNames = append(ctx.resultNames, col.Name)
	}
	ctx.getQueryDef(rel.AnalyzedQuery)
	// pg: src/backend/utils/adt/ruleutils.c — make_viewdef (line 5413)
	// PG always appends ';' after the view definition.
	ctx.buf.WriteByte(';')
	return ctx.buf.String(), nil
}

// DeparseExpr deparses an analyzed expression to SQL text,
// matching pg_get_expr() / pg_get_constraintdef() output format.
//
// pg: src/backend/utils/adt/ruleutils.c — deparse_expression_pretty
func (c *Catalog) DeparseExpr(expr AnalyzedExpr, rtable []*RangeTableEntry, prettyParen bool) string {
	if expr == nil {
		return ""
	}
	ctx := &deparseCtx{
		catalog:      c,
		buf:          &bytes.Buffer{},
		prettyIndent: true,
		prettyParen:  prettyParen,
		query:        &Query{RangeTable: rtable},
	}
	ctx.getRuleExpr(expr, false)
	return ctx.buf.String()
}

// deparseCtx holds state during query deparsing.
//
// pg: src/backend/utils/adt/ruleutils.c — deparse_context
type deparseCtx struct {
	catalog            *Catalog
	buf                *bytes.Buffer
	indentLevel        int
	prettyIndent       bool
	prettyParen        bool
	hasParentNamespace bool         // true when inside a subquery/setop (affects varprefix)
	wrapColumn         int          // line-wrap threshold: 0=always wrap, -1=never wrap
	colNamesVisible    bool         // true for views (always show AS for non-Var)
	inOrderBy          bool         // inside an ORDER BY, where a bare name is an output column's first
	bareNames          bool         // inside an ON CONFLICT target, whose columns are the changed table's
	fn                 *sqlFnParams // the SQL function whose body is printed
	resultNames        []string     // a view's columns, the names its query's columns have, in each arm of a set operation too
	query              *Query
	parentCtx          *deparseCtx // for resolving outer Var references (LevelsUp > 0)

	// setOpLevels counts the set operations whose arm this context is, one
	// directly inside the next, and aboveSetOps is the context above the
	// outermost of them. The analyzer nests each arm of a left-deep UNION a
	// level inside the next, so an outer reference from an arm that stepped
	// up one level at a time made a long UNION of such arms quadratic.
	setOpLevels int
	aboveSetOps *deparseCtx

	// Cached RTE deparse reference names for rteRefNamesQuery and the union of
	// all reserved reference names across this scope and enclosing scopes.
	rteRefNamesQuery *Query
	rteRefNames      map[*RangeTableEntry]string
	usedRefNames     map[string]bool
}

const (
	prettyIndentStd  = 8
	prettyIndentJoin = 4
	prettyIndentVar  = 4
)

// getQueryDef is the top-level query deparser.
//
// pg: src/backend/utils/adt/ruleutils.c — get_query_def
func (d *deparseCtx) getQueryDef(query *Query) {
	d.query = query
	if query.Notify != nil {
		if d.prettyIndent {
			d.appendContextKeyword("", 0, prettyIndentStd, 1)
		}
		d.buf.WriteString("NOTIFY " + quoteIdentifier(query.Notify.Conditionname))
		if query.Notify.Payload != "" {
			d.buf.WriteString(", ")
			simpleQuoteLiteral(d.buf, query.Notify.Payload)
		}
		return
	}
	if query.DML != nil {
		d.getDMLDef(query)
		return
	}
	d.getSelectQueryDef(query)
}

// getSelectQueryDef deparses a SELECT query.
//
// pg: src/backend/utils/adt/ruleutils.c — get_select_query_def
func (d *deparseCtx) getSelectQueryDef(query *Query) {
	savedQuery := d.query
	d.query = query
	if len(query.CTEList) > 0 {
		d.getWithClause(query)
	}
	if query.SetOp != SetOpNone {
		d.getSetOpQuery(query)
	} else {
		d.getBasicSelectQuery(query)
	}
	d.getSelectTail(query)
	if d.prettyIndent && query.SetOp == SetOpNone {
		d.indentLevel -= prettyIndentStd
	}
	d.query = savedQuery
}

// getBasicSelectQuery deparses a simple SELECT ... FROM ... WHERE ... query.
//
// pg: src/backend/utils/adt/ruleutils.c — get_basic_select_query
func (d *deparseCtx) getBasicSelectQuery(query *Query) {
	if d.prettyIndent {
		d.indentLevel += prettyIndentStd
		d.buf.WriteByte(' ')
	}

	if rte := simpleValuesRTE(query); rte != nil {
		d.getValuesDef(rte.ValuesLists)
		return
	}

	if query.IsReturn {
		d.buf.WriteString("RETURN")
	} else {
		d.buf.WriteString("SELECT")
	}

	if query.Distinct {
		if len(query.DistinctOn) > 0 {
			// DISTINCT ON (col1, col2, ...)
			d.buf.WriteString(" DISTINCT ON (")
			for i, dc := range query.DistinctOn {
				if i > 0 {
					d.buf.WriteString(", ")
				}
				d.getSortGroupClause(dc, query.TargetList, false)
			}
			d.buf.WriteByte(')')
		} else {
			d.buf.WriteString(" DISTINCT")
		}
	}

	// Target list.
	d.getTargetList(query.TargetList)

	// FROM clause.
	d.getFromClause(query, " FROM ")

	// WHERE clause.
	d.getWhere(query)

	// GROUP BY.
	groupBy := func() {
		d.appendContextKeyword(" GROUP BY ", -prettyIndentStd, prettyIndentStd, 1)
		if query.GroupDistinct {
			d.buf.WriteString("DISTINCT ")
		}
	}
	if len(query.GroupingSets) > 0 {
		groupBy()
		for i, gs := range query.GroupingSets {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getGroupingSet(gs, query.TargetList, true)
		}
	} else if len(query.GroupClause) > 0 {
		groupBy()
		for i, grp := range query.GroupClause {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getSortGroupClause(grp, query.TargetList, false)
		}
	}

	// HAVING.
	if query.HavingQual != nil {
		d.appendContextKeyword(" HAVING ", -prettyIndentStd, prettyIndentStd, 0)
		d.getRuleExpr(query.HavingQual, false)
	}

	// WINDOW clause.
	//
	// pg: src/backend/utils/adt/ruleutils.c — get_basic_select_query
	hasWindow := false
	for _, wc := range query.WindowClause {
		if wc.Name == "" {
			continue
		}
		if hasWindow {
			d.buf.WriteString(", ")
		} else {
			d.appendContextKeyword(" WINDOW ", -prettyIndentStd, prettyIndentStd, 1)
			hasWindow = true
		}
		d.buf.WriteString(quoteIdentifier(wc.Name))
		d.buf.WriteString(" AS (")
		d.getWindowSpec(wc)
		d.buf.WriteByte(')')
	}
}

// getSelectTail deparses a query's ORDER BY, OFFSET, LIMIT and locking
// clauses.
//
// pg: src/backend/utils/adt/ruleutils.c — get_select_query_def
func (d *deparseCtx) getSelectTail(query *Query) {
	if len(query.SortClause) > 0 {
		d.appendContextKeyword(" ORDER BY ", -prettyIndentStd, prettyIndentStd, 1)
		d.getOrderBy(query.SortClause, query.TargetList, query.SetOp != SetOpNone)
	}

	// OFFSET (PG outputs OFFSET before LIMIT).
	if query.LimitOffset != nil {
		d.appendContextKeyword(" OFFSET ", -prettyIndentStd, prettyIndentStd, 0)
		d.getRuleExpr(query.LimitOffset, false)
	}
	if query.LimitCount != nil {
		if query.LimitWithTies {
			d.appendContextKeyword(" FETCH FIRST (", -prettyIndentStd, prettyIndentStd, 0)
			d.getRuleExpr(query.LimitCount, false)
			d.buf.WriteString(") ROWS WITH TIES")
		} else {
			d.appendContextKeyword(" LIMIT ", -prettyIndentStd, prettyIndentStd, 0)
			if c, ok := query.LimitCount.(*ConstExpr); ok && c.IsNull {
				d.buf.WriteString("ALL")
			} else {
				d.getRuleExpr(query.LimitCount, false)
			}
		}
	}

	// FOR UPDATE/SHARE.
	for _, lc := range query.LockingClauses {
		d.getLockingClause(lc)
	}
}

// simpleValuesRTE returns the VALUES list a query reads as its only FROM item
// under the column names it was given, which then prints as the VALUES alone.
//
// pg: src/backend/utils/adt/ruleutils.c — get_simple_values_rte
func simpleValuesRTE(query *Query) *RangeTableEntry {
	if len(query.RangeTable) != 1 || query.RangeTable[0].Kind != RTEValues || query.JoinTree == nil || len(query.JoinTree.FromList) != 1 {
		return nil
	}
	rte := query.RangeTable[0]
	var names []string
	for _, te := range query.TargetList {
		if !te.ResJunk {
			names = append(names, te.ResName)
		}
	}
	if !slices.Equal(names, rte.ColNames) {
		return nil
	}
	return rte
}

// getValuesDef deparses the rows of a VALUES list.
//
// pg: src/backend/utils/adt/ruleutils.c — get_values_def
func (d *deparseCtx) getValuesDef(rows [][]AnalyzedExpr) {
	d.buf.WriteString("VALUES ")
	for i, row := range rows {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.buf.WriteByte('(')
		for j, expr := range row {
			if j > 0 {
				d.buf.WriteByte(',')
			}
			d.getRuleExpr(expr, false)
		}
		d.buf.WriteByte(')')
	}
}

// getSetOpQuery deparses a UNION/INTERSECT/EXCEPT query.
//
// pg: src/backend/utils/adt/ruleutils.c — get_setop_query
func (d *deparseCtx) getSetOpQuery(query *Query) {
	// Left branch.
	// pg: get_setop_query — only wrap LHS in parens when the left child is a
	// different set operation (e.g., UNION inside EXCEPT). Same op+all left-associates naturally.
	needParens := false
	if query.LArg != nil && query.LArg.SetOp != SetOpNone && !ownClauses(query.LArg) {
		if query.SetOp != query.LArg.SetOp || query.AllSetOp != query.LArg.AllSetOp {
			needParens = true
		}
	}

	subindent := 0
	if needParens {
		d.buf.WriteByte('(')
		subindent = prettyIndentStd
		d.appendContextKeyword("", subindent, 0, 0)
	}
	if query.LArg != nil {
		subCtx := d.armContext()
		subCtx.colNamesVisible = d.colNamesVisible
		subCtx.getSetOpArm(query.LArg)
		d.indentLevel = subCtx.indentLevel
	}

	if needParens {
		d.appendContextKeyword(") ", -subindent, 0, 0)
	} else if d.prettyIndent {
		d.appendContextKeyword("", -subindent, 0, 0)
	} else {
		d.buf.WriteByte(' ')
	}

	// Set operation keyword.
	switch query.SetOp {
	case SetOpUnion:
		d.buf.WriteString("UNION ")
	case SetOpIntersect:
		d.buf.WriteString("INTERSECT ")
	case SetOpExcept:
		d.buf.WriteString("EXCEPT ")
	}
	if query.AllSetOp {
		d.buf.WriteString("ALL ")
	}

	// Right branch.
	// pg: Always parenthesize if RHS is another setop.
	needParens = query.RArg != nil && query.RArg.SetOp != SetOpNone && !ownClauses(query.RArg)

	subindent = 0
	if needParens {
		d.buf.WriteByte('(')
		subindent = prettyIndentStd
	}

	// Newline before right branch.
	d.appendContextKeyword("", subindent, 0, 0)

	if query.RArg != nil {
		subCtx := d.armContext()
		subCtx.colNamesVisible = false // PG sets colNamesVisible=false for right branch
		subCtx.getSetOpArm(query.RArg)
		d.indentLevel = subCtx.indentLevel
	}

	if d.prettyIndent {
		d.indentLevel -= subindent
	}
	if needParens {
		d.appendContextKeyword(")", 0, 0, 0)
	}
}

// ownClauses reports whether an arm of a set operation has clauses of its own
// that the set operation would take without parentheses.
func ownClauses(arm *Query) bool {
	return len(arm.CTEList) > 0 || len(arm.SortClause) > 0 || len(arm.LockingClauses) > 0 || arm.LimitOffset != nil || arm.LimitCount != nil
}

func (d *deparseCtx) getSetOpArm(arm *Query) {
	if !ownClauses(arm) {
		d.getSelectQueryDef(arm)
		return
	}
	d.buf.WriteByte('(')
	d.getSelectQueryDef(arm)
	d.buf.WriteByte(')')
}

// getOrderBy deparses the items of an ORDER BY, by position when byNumber.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_orderby
func (d *deparseCtx) getOrderBy(items []*SortGroupClause, tlist []*TargetEntry, byNumber bool) {
	for i, item := range items {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.inOrderBy = true
		d.getSortGroupClause(item, tlist, byNumber)
		d.inOrderBy = false
		d.getSortOrder(item.SortOrder)
	}
}

// outputHides reports whether an output column of the query has the name of
// the column v reads and is not that column.
//
// pg: src/backend/utils/adt/ruleutils.c — get_variable (varInOrderBy)
func (d *deparseCtx) outputHides(v *VarExpr, name string) bool {
	colno := 0
	for _, te := range d.query.TargetList {
		if te.ResJunk {
			continue
		}
		colno++
		if d.resultName(te, colno) == name && !exprEqual(te.Expr, v) {
			return true
		}
	}
	return false
}

// resultName returns the name of te, the query's output column number colno.
func (d *deparseCtx) resultName(te *TargetEntry, colno int) string {
	if colno <= len(d.resultNames) {
		return d.resultNames[colno-1]
	}
	return te.ResName
}

// getSortOrder deparses a sort item's direction and NULLS option, leaving out
// the defaults.
func (d *deparseCtx) getSortOrder(o SortOrder) {
	switch {
	case o.UsingOp != 0:
		d.buf.WriteString(" USING ")
		d.buf.WriteString(d.operatorName(o.UsingOp, ""))
		if o.NullsFirst {
			d.buf.WriteString(" NULLS FIRST")
		} else {
			d.buf.WriteString(" NULLS LAST")
		}
	case o.Descending:
		d.buf.WriteString(" DESC")
		if !o.NullsFirst {
			d.buf.WriteString(" NULLS LAST")
		}
	case o.NullsFirst:
		d.buf.WriteString(" NULLS FIRST")
	}
}

// getTargetList deparses the SELECT target list.
//
// pg: src/backend/utils/adt/ruleutils.c — get_target_list
func (d *deparseCtx) getTargetList(tlist []*TargetEntry) {
	sep := " "
	colno := 0
	for _, te := range tlist {
		if te.ResJunk {
			continue
		}
		colno++

		d.buf.WriteString(sep)
		sep = ", "

		// Render expression to a temporary buffer so we can check for wrapping.
		var targetBuf bytes.Buffer
		tmpCtx := d.subContextBuf(&targetBuf)

		// pg: get_target_list — Var uses get_variable directly
		var attname string
		if v, ok := te.Expr.(*VarExpr); ok {
			attname = tmpCtx.getVariableTarget(v, true)
		} else {
			tmpCtx.getRuleExpr(te.Expr, true)
			if d.colNamesVisible {
				attname = "" // force AS for non-Var when colNamesVisible
			} else {
				attname = "?column?"
			}
		}

		// Add AS label if needed.
		// pg: show AS when attname != colname
		colname := d.resultName(te, colno)
		if colname != "" && attname != colname {
			targetBuf.WriteString(" AS ")
			targetBuf.WriteString(quoteIdentifier(colname))
		}

		// Propagate indent level changes.
		d.indentLevel = tmpCtx.indentLevel

		target := targetBuf.String()

		// Check for line-wrapping.
		if d.prettyIndent && d.wrapColumn >= 0 {
			leadingNL := len(target) > 0 && target[0] == '\n'

			if leadingNL {
				// Expression starts with newline (e.g., CASE) — remove trailing spaces.
				trimBufTrailingSpaces(d.buf)
			} else if colno > 1 {
				// Wrap to new line.
				d.appendContextKeyword("", -prettyIndentStd, prettyIndentStd, prettyIndentVar)
			}
		}

		d.buf.WriteString(target)
	}
}

// getFromClause deparses the FROM clause, or the USING one, after keyword.
//
// pg: src/backend/utils/adt/ruleutils.c — get_from_clause
func (d *deparseCtx) getFromClause(query *Query, keyword string) {
	if query.JoinTree == nil || len(query.JoinTree.FromList) == 0 {
		return
	}

	first := true
	for _, jn := range query.JoinTree.FromList {
		if first {
			d.appendContextKeyword(keyword, -prettyIndentStd, prettyIndentStd, 2)
			first = false
			d.getFromClauseItem(jn, query)
		} else {
			d.buf.WriteString(", ")

			// Render to temp buffer for wrapping check.
			var itemBuf bytes.Buffer
			tmpCtx := d.subContextBuf(&itemBuf)
			tmpCtx.getFromClauseItem(jn, query)
			d.indentLevel = tmpCtx.indentLevel

			item := itemBuf.String()

			if d.prettyIndent && d.wrapColumn >= 0 {
				if len(item) > 0 && item[0] == '\n' {
					trimBufTrailingSpaces(d.buf)
				} else {
					d.appendContextKeyword("", -prettyIndentStd, prettyIndentStd, prettyIndentVar)
				}
			}

			d.buf.WriteString(item)
		}
	}
}

// unnestOID is pg_proc's unnest(anyarray).
const unnestOID = 2331

// unnestArrays returns the arrays of a FROM item whose functions are all
// unnest, which is how UNNEST of several arrays is analyzed.
//
// pg: src/backend/utils/adt/ruleutils.c — get_from_clause_item (all_unnest)
func unnestArrays(rte *RangeTableEntry) []AnalyzedExpr {
	if len(rte.FuncExprs) < 2 {
		return nil
	}
	var arrays []AnalyzedExpr
	for i, fe := range rte.FuncExprs {
		fc, ok := fe.(*FuncCallExpr)
		if !ok || fc.FuncOID != unnestOID || i < len(rte.funcColDefs) && rte.funcColDefs[i] != nil {
			return nil
		}
		arrays = append(arrays, fc.Args...)
	}
	return arrays
}

// relationColumnsRenamed reports whether a table's alias renamed any of its
// columns, which is when PostgreSQL prints the alias column list of a table.
//
// pg: src/backend/utils/adt/ruleutils.c — set_relation_column_names (printaliases)
func (d *deparseCtx) relationColumnsRenamed(rte *RangeTableEntry) bool {
	if rte.aliasColumns == 0 {
		return false
	}
	for i, name := range rte.ColNames[:rte.aliasColumns] {
		if col := d.catalog.rteColumn(rte, int16(i+1)); col == nil || col.Name != name {
			return true
		}
	}
	return false
}

// writeColumnAliasList prints a FROM item's column alias list, which names
// every column of the item, disambiguating duplicate names as PostgreSQL does.
//
// pg: src/backend/utils/adt/ruleutils.c — get_column_alias_list / make_colname_unique
func (d *deparseCtx) writeColumnAliasList(colNames []string) {
	d.buf.WriteByte('(')
	for i, cn := range uniqueColumnAliases(colNames) {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.buf.WriteString(quoteIdentifier(cn))
	}
	d.buf.WriteByte(')')
}

// rtePrintedColNames returns the column names exposed by rte when deparsed,
// applying duplicate-name disambiguation whenever getFromClauseItem emits a
// column alias list for rte so declarations and Var references stay aligned.
//
// pg: src/backend/utils/adt/ruleutils.c — set_rtable_names / set_relation_column_names
func (d *deparseCtx) rtePrintedColNames(rte *RangeTableEntry) []string {
	switch rte.Kind {
	case RTERelation:
		if rte.Alias != "" && d.relationColumnsRenamed(rte) {
			names := slices.Clone(rte.ColNames)
			for i := rte.aliasColumns; i < len(names); i++ {
				if col := d.catalog.rteColumn(rte, int16(i+1)); col != nil {
					names[i] = col.Name
				}
			}
			return uniqueColumnAliases(names)
		}
	case RTESubquery:
		if (rte.Alias != "" || rte.ERef != "") && rte.aliasColumns > 0 {
			return uniqueColumnAliases(rte.ColNames)
		}
	case RTECTE:
		if rte.Alias != "" && (rte.Alias != rte.CTEName || rte.aliasColumns > 0) && rte.aliasColumns > 0 {
			return uniqueColumnAliases(rte.ColNames)
		}
	case RTEFunction:
		if !rte.UnknownColumns {
			return uniqueColumnAliases(rte.ColNames)
		}
	case RTETableFunc:
		if rte.Alias != "" && rte.aliasColumns > 0 {
			return uniqueColumnAliases(rte.ColNames)
		}
	case RTEJoin:
		if rte.Alias != "" && (rte.aliasColumns > 0 || hasDuplicateStrings(rte.ColNames)) {
			return uniqueColumnAliases(rte.ColNames)
		}
	}
	return rte.ColNames
}

func hasDuplicateStrings(ss []string) bool {
	if len(ss) < 2 {
		return false
	}
	seen := make(map[string]struct{}, len(ss))
	for _, s := range ss {
		s = clipUTF8Bytes(s, maxPGIdentifierBytes)
		if _, dup := seen[s]; dup {
			return true
		}
		seen[s] = struct{}{}
	}
	return false
}

// appendUniqueSuffix appends "_<n>" to base, clipping base at a UTF-8 boundary
// so the resulting identifier stays within PostgreSQL's NAMEDATALEN-1 (63)
// byte limit.
func appendUniqueSuffix(base string, n int) string {
	suffix := fmt.Sprintf("_%d", n)
	return clipUTF8Bytes(base, maxPGIdentifierBytes-len(suffix)) + suffix
}

func uniqueColumnAliases(colNames []string) []string {
	bounded := make([]string, len(colNames))
	for i, cn := range colNames {
		bounded[i] = clipUTF8Bytes(cn, maxPGIdentifierBytes)
	}
	out := make([]string, len(colNames))
	used := make(map[string]bool, len(colNames))
	for i, cn := range bounded {
		name := cn
		if used[name] {
			for n := 1; ; n++ {
				cand := appendUniqueSuffix(cn, n)
				if !used[cand] && !slices.Contains(bounded[i+1:], cand) {
					name = cand
					break
				}
			}
		}
		used[name] = true
		out[i] = name
	}
	return out
}

// ensureRTERefNames returns the name each range table entry of query prints
// under, and those names with the ones the enclosing queries use. A name
// used already, there or earlier in the range table, gets a number, so that
// a reference to an outer table never reads an inner one.
//
// pg: src/backend/utils/adt/ruleutils.c — set_rtable_names
func (d *deparseCtx) ensureRTERefNames(query *Query) (map[*RangeTableEntry]string, map[string]bool) {
	if query == nil {
		return nil, nil
	}
	if d.rteRefNamesQuery == query {
		return d.rteRefNames, d.usedRefNames
	}
	var outer map[string]bool
	for p := d.parentCtx; p != nil; p = p.parentCtx {
		if p.query != nil {
			_, outer = p.ensureRTERefNames(p.query)
			break
		}
	}
	d.rteRefNamesQuery, d.rteRefNames, d.usedRefNames = query, nil, outer
	if len(query.RangeTable) == 0 {
		return nil, outer
	}
	used := make(map[string]bool, len(outer)+len(query.RangeTable))
	for name := range outer {
		used[name] = true
	}
	d.rteRefNames, d.usedRefNames = make(map[*RangeTableEntry]string, len(query.RangeTable)), used
	for _, rte := range query.RangeTable {
		if rte.returningRow {
			continue // its name is what RETURNING calls it
		}
		base := rte.Alias
		if base == "" {
			switch {
			case rte.Kind == RTEJoin:
				continue // an unnamed join
			case rte.Kind == RTERelation && (rte.ERef == "" || rte.ERef == rte.RelName):
				base = d.relationName(rte)
			default:
				base = rte.ERef
			}
		}
		if base == "" {
			base = "unnamed_subquery"
		}
		name := clipUTF8Bytes(base, maxPGIdentifierBytes)
		for n := 1; used[name]; n++ {
			name = appendUniqueSuffix(base, n)
		}
		used[name] = true
		d.rteRefNames[rte] = name
	}
	return d.rteRefNames, used
}

// relationName is the name a relation has now.
func (d *deparseCtx) relationName(rte *RangeTableEntry) string {
	if rel := d.catalog.rteRelation(rte); rel != nil {
		return rel.Name
	}
	return rte.RelName
}

// rteRefName returns the name rte prints under within query.
func (d *deparseCtx) rteRefName(query *Query, rte *RangeTableEntry) string {
	names, _ := d.ensureRTERefNames(query)
	if name, ok := names[rte]; ok {
		return name
	}
	return cmp.Or(rte.Alias, rte.ERef)
}

// getFromClauseItem deparses a single FROM clause item.
//
// pg: src/backend/utils/adt/ruleutils.c — get_from_clause_item
func (d *deparseCtx) getFromClauseItem(jn JoinNode, query *Query) {
	switch v := jn.(type) {
	case *RangeTableRef:
		rte := query.RangeTable[v.RTIndex]

		// LATERAL prefix.
		if rte.Lateral {
			d.buf.WriteString("LATERAL ")
		}

		switch rte.Kind {
		case RTERelation:
			if rte.Only {
				d.buf.WriteString("ONLY ")
			}
			d.buf.WriteString(d.generateRelationName(rte))
			if refname := d.rteRefName(query, rte); rte.Alias != "" || refname != d.relationName(rte) {
				d.buf.WriteByte(' ')
				d.buf.WriteString(quoteIdentifier(refname))
				if d.relationColumnsRenamed(rte) {
					d.writeColumnAliasList(d.rtePrintedColNames(rte))
				}
			}
			if rte.Tablesample != nil {
				d.getTablesample(rte.Tablesample)
			}
		case RTESubquery:
			d.buf.WriteByte('(')
			subCtx := d.subContext()
			subCtx.hasParentNamespace, subCtx.colNamesVisible = true, true
			subCtx.getQueryDef(rte.Subquery)
			d.indentLevel = subCtx.indentLevel
			d.buf.WriteByte(')')
			refname := d.rteRefName(query, rte)
			if refname != "" {
				d.buf.WriteByte(' ')
				d.buf.WriteString(quoteIdentifier(refname))
				if rte.aliasColumns > 0 {
					d.writeColumnAliasList(rte.ColNames)
				}
			}
		case RTEValues:
			// Only a VALUES query whose columns were renamed reads its list
			// as a FROM item.
			d.buf.WriteByte('(')
			d.getValuesDef(rte.ValuesLists)
			d.buf.WriteString(") ")
			d.buf.WriteString(quoteIdentifier(d.rteRefName(query, rte)))
		case RTECTE:
			d.buf.WriteString(quoteIdentifier(rte.CTEName))
			if refname := d.rteRefName(query, rte); refname != rte.CTEName || rte.aliasColumns > 0 {
				d.buf.WriteByte(' ')
				d.buf.WriteString(quoteIdentifier(refname))
				if rte.aliasColumns > 0 {
					d.writeColumnAliasList(rte.ColNames)
				}
			}
		case RTEFunction:
			// pg: src/backend/utils/adt/ruleutils.c — get_from_clause_item RTE_FUNCTION case
			colDef := func(i int) *funcColDef {
				if i < len(rte.funcColDefs) {
					return rte.funcColDefs[i]
				}
				return nil
			}
			// A lone function prints its column definition list as its
			// alias list, unless WITH ORDINALITY needs ROWS FROM for it.
			single := len(rte.FuncExprs) == 1 && (colDef(0) == nil || !rte.Ordinality)
			if arrays := unnestArrays(rte); arrays != nil {
				d.buf.WriteString("UNNEST(")
				d.getExprList(arrays)
				d.buf.WriteByte(')')
			} else if single {
				d.getRuleExpr(rte.FuncExprs[0], false)
			} else {
				d.buf.WriteString("ROWS FROM(")
				for i, fe := range rte.FuncExprs {
					if i > 0 {
						d.buf.WriteString(", ")
					}
					d.getRuleExpr(fe, false)
					if def := colDef(i); def != nil {
						d.buf.WriteString(" AS ")
						d.getColDefList(def.names, def)
					}
				}
				d.buf.WriteByte(')')
			}
			if rte.Ordinality {
				d.buf.WriteString(" WITH ORDINALITY")
			}
			// pg: src/backend/utils/adt/ruleutils.c — get_rte_alias + get_column_alias_list
			// For function RTEs, PG always prints alias and column aliases
			// (printaliases=true) to protect against column name instability.
			if refname := d.rteRefName(query, rte); refname != "" {
				d.buf.WriteByte(' ')
				d.buf.WriteString(quoteIdentifier(refname))
				// pg: get_column_alias_list — always print for function RTEs.
				// For a function whose columns are unknown, only the names
				// its alias gave are positional; the rest were inferred
				// from references.
				colNames := rte.ColNames
				if rte.UnknownColumns {
					colNames = colNames[:min(rte.aliasColumns, len(colNames))]
				}
				if def := colDef(0); single && def != nil {
					// The column definition list is also the alias list.
					d.getColDefList(colNames[:min(len(def.types), len(colNames))], def)
				} else if len(colNames) > 0 {
					d.writeColumnAliasList(colNames)
				}
			}
		case RTETableFunc:
			// pg: src/backend/utils/adt/ruleutils.c — get_from_clause_item RTE_TABLEFUNC case
			if rte.TableFunc.Json != nil {
				d.getJsonTable(rte.TableFunc)
			} else {
				d.getTableFunc(rte.TableFunc)
			}
			if refname := d.rteRefName(query, rte); rte.Alias != "" || refname != rte.ERef {
				d.buf.WriteByte(' ')
				d.buf.WriteString(quoteIdentifier(refname))
				if rte.aliasColumns > 0 {
					d.writeColumnAliasList(rte.ColNames)
				}
			}
		}

	case *JoinExprNode:
		var joinRTE *RangeTableEntry
		if v.RTIndex >= 0 && v.RTIndex < len(query.RangeTable) {
			joinRTE = query.RangeTable[v.RTIndex]
		}
		hasJoinAlias := joinRTE != nil && joinRTE.Alias != ""
		// pg: get_from_clause_item wraps joins in parens when !PRETTY_PAREN or aliased
		needParens := !d.prettyParen || hasJoinAlias
		if needParens {
			d.buf.WriteByte('(')
		}

		d.getFromClauseItem(v.Left, query)
		switch v.JoinType {
		case JoinInner:
			if v.Quals != nil {
				d.appendContextKeyword(" JOIN ", -prettyIndentStd, prettyIndentStd, prettyIndentJoin)
			} else {
				d.appendContextKeyword(" CROSS JOIN ", -prettyIndentStd, prettyIndentStd, prettyIndentJoin)
			}
		case JoinLeft:
			d.appendContextKeyword(" LEFT JOIN ", -prettyIndentStd, prettyIndentStd, prettyIndentJoin)
		case JoinFull:
			d.appendContextKeyword(" FULL JOIN ", -prettyIndentStd, prettyIndentStd, prettyIndentJoin)
		case JoinRight:
			d.appendContextKeyword(" RIGHT JOIN ", -prettyIndentStd, prettyIndentStd, prettyIndentJoin)
		case JoinCross:
			d.appendContextKeyword(" CROSS JOIN ", -prettyIndentStd, prettyIndentStd, prettyIndentJoin)
		}
		d.getFromClauseItem(v.Right, query)

		// pg: src/backend/utils/adt/ruleutils.c — get_from_clause_item (USING vs ON)
		if len(v.UsingClause) > 0 {
			d.buf.WriteString(" USING (")
			for i, col := range v.UsingClause {
				if i > 0 {
					d.buf.WriteString(", ")
				}
				d.buf.WriteString(quoteIdentifier(col))
			}
			d.buf.WriteByte(')')
			if joinRTE != nil && joinRTE.JoinUsingAlias != "" {
				d.buf.WriteString(" AS ")
				d.buf.WriteString(quoteIdentifier(joinRTE.JoinUsingAlias))
			}
		} else if v.Quals != nil {
			d.buf.WriteString(" ON ")
			if !d.prettyParen {
				d.buf.WriteByte('(')
			}
			d.getRuleExpr(v.Quals, false)
			if !d.prettyParen {
				d.buf.WriteByte(')')
			}
		} else if v.JoinType != JoinInner && v.JoinType != JoinCross {
			// An outer join with no condition, such as a NATURAL LEFT JOIN
			// whose inputs share no column name, was not printed as CROSS
			// JOIN, so it needs an ON.
			d.buf.WriteString(" ON TRUE")
		}

		if needParens {
			d.buf.WriteByte(')')
		}
		if hasJoinAlias {
			d.buf.WriteByte(' ')
			d.buf.WriteString(quoteIdentifier(d.rteRefName(query, joinRTE)))
			if joinRTE.aliasColumns > 0 || hasDuplicateStrings(joinRTE.ColNames) {
				d.writeColumnAliasList(joinRTE.ColNames)
			}
		}
	}
}

// getColDefList deparses a function's column definition list, naming its
// columns names.
//
// pg: src/backend/utils/adt/ruleutils.c — get_from_clause_coldeflist
func (d *deparseCtx) getColDefList(names []string, def *funcColDef) {
	d.buf.WriteByte('(')
	for i, typ := range def.types {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		name := def.names[i]
		if i < len(names) {
			name = names[i]
		}
		d.buf.WriteString(quoteIdentifier(name))
		d.buf.WriteByte(' ')
		d.buf.WriteString(d.typeText(typ, def.typmods[i]))
		// A collation other than the type's default is printed: a built-in
		// one by its name, any other as written, qualified if it was.
		if parts := def.collNames[i]; len(parts) > 0 {
			oid := builtinCollationOIDOf(parts)
			switch {
			case oid != 0 && oid != d.catalog.typeCollation(typ):
				d.buf.WriteString(" COLLATE ")
				d.buf.WriteString(quoteIdentifier(parts[len(parts)-1]))
			case oid == 0:
				d.buf.WriteString(" COLLATE ")
				for j, part := range parts {
					if j > 0 {
						d.buf.WriteByte('.')
					}
					d.buf.WriteString(quoteIdentifier(part))
				}
			}
		}
	}
	d.buf.WriteByte(')')
}

// getRuleExpr deparses an analyzed expression node.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_expr
func (d *deparseCtx) getRuleExpr(expr AnalyzedExpr, showImplicit bool) {
	if expr == nil {
		return
	}

	switch v := expr.(type) {
	case *VarExpr:
		d.getVariable(v)
	case *ConstExpr:
		d.getConstExpr(v, 0)
	case *FuncCallExpr:
		d.getFuncExpr(v, showImplicit)
	case *AggExpr:
		d.getAggExpr(v)
	case *OpExpr:
		d.getOpExpr(v)
	case *RelabelExpr:
		d.getRelabelExpr(v, showImplicit)
	case *CoerceViaIOExpr:
		d.getCoerceViaIOExpr(v, showImplicit)
	case *CaseExprQ:
		d.getCaseExpr(v)
	case *CoalesceExprQ:
		d.getCoalesceExpr(v)
	case *BoolExprQ:
		d.getBoolExpr(v)
	case *NullTestExpr:
		d.getNullTest(v)
	case *SubLinkExpr:
		d.getSubLink(v)
	case *NullIfExprQ:
		d.getNullIf(v)
	case *MinMaxExprQ:
		d.getMinMax(v)
	case *BooleanTestExpr:
		d.getBooleanTest(v)
	case *SQLValueFuncExpr:
		d.getSQLValueFunc(v)
	case *DistinctExprQ:
		d.getDistinctExpr(v)
	case *ScalarArrayOpExpr:
		d.getScalarArrayOp(v)
	case *ArrayExprQ:
		d.getArrayExpr(v)
	case *RowExprQ:
		d.getRowExpr(v)
	case *CollateExprQ:
		d.getCollateExpr(v)
	case *FieldSelectExprQ:
		d.getFieldSelect(v)
	case *WindowFuncExpr:
		d.getWindowFunc(v)
	case *CoerceToDomainValueExpr:
		// pg: src/backend/utils/adt/ruleutils.c — get_domaincheck_expr
		d.buf.WriteString("VALUE")
	case *SubscriptingRefExpr:
		d.getSubscriptingRef(v)
	case *NamedArgExprQ:
		d.getNamedArgExpr(v)
	case *RowCompareExprQ:
		d.getRowCompareExpr(v)
	case *ParamExpr:
		d.getParameter(v.ParamNum)
	case *SetToDefaultExpr:
		d.buf.WriteString("DEFAULT")
	case *CurrentOfExprQ:
		d.buf.WriteString("CURRENT OF " + quoteIdentifier(v.Cursor))
	case *MergeActionExprQ:
		d.buf.WriteString("MERGE_ACTION()")
	case *GroupingFuncExpr:
		d.getGroupingFunc(v)
	case *XmlExprQ:
		d.getXmlExpr(v)
	// --- JSON Expression Types (PG16+) ---
	case *JsonConstructorExprQ:
		d.getJsonConstructorExpr(v)
	case *JsonExprQ:
		d.getJsonExpr(v)
	case *JsonIsPredicateExpr:
		d.getJsonIsPredicate(v)
	case *JsonValueExprQ:
		d.getRuleExpr(v.Expr, showImplicit)
		switch v.Format {
		case 1: // JS_FORMAT_JSON
			d.buf.WriteString(" FORMAT JSON")
		case 2: // JS_FORMAT_JSONB
			d.buf.WriteString(" FORMAT JSONB")
		}
	// --- Plan-Internal Stubs ---
	default:
		d.buf.WriteString("???")
	}
}

// getVariable deparses a column reference.
//
// pg: src/backend/utils/adt/ruleutils.c — get_variable
func (d *deparseCtx) getVariable(v *VarExpr) {
	d.getVariableReturningName(v)
}

// getVariableReturningName deparses a column reference and returns the column name.
// pg: src/backend/utils/adt/ruleutils.c — get_variable
func (d *deparseCtx) getVariableReturningName(v *VarExpr) string {
	return d.getVariableTarget(v, false)
}

func (d *deparseCtx) getVariableTarget(v *VarExpr, isTopLevel bool) string {
	// For outer references (LevelsUp > 0), walk up the context chain.
	// pg: src/backend/utils/adt/ruleutils.c — get_variable uses
	// deparse_namespace which tracks multiple levels.
	ctx := d
	for up := v.LevelsUp; up > 0 && ctx.parentCtx != nil; {
		if ctx.setOpLevels > 0 && ctx.setOpLevels < up && ctx.aboveSetOps != nil {
			up -= ctx.setOpLevels + 1
			ctx = ctx.aboveSetOps
			continue
		}
		ctx = ctx.parentCtx
		up--
	}

	if ctx.query == nil || v.RangeIdx >= len(ctx.query.RangeTable) {
		d.buf.WriteString("???")
		return "???"
	}

	rte := ctx.query.RangeTable[v.RangeIdx]
	refName := ctx.rteRefName(ctx.query, rte)
	if v.AttNum == 0 {
		d.buf.WriteString(quoteIdentifier(refName))
		d.buf.WriteString(".*")
		if isTopLevel {
			if v.TypeOID != 0 && v.TypeOID != RECORDOID {
				d.buf.WriteString("::")
				if t := d.catalog.typeByOID[v.TypeOID]; t != nil && v.TypeOID >= FirstNormalObjectId && d.catalog.TypeIsVisible(v.TypeOID) {
					d.buf.WriteString(quoteIdentifier(t.TypeName))
				} else {
					d.buf.WriteString(d.typeText(v.TypeOID, v.TypeMod))
				}
			}
			return ""
		}
		return refName
	}
	colNames := ctx.rtePrintedColNames(rte)
	colIdx := int(v.AttNum - 1)
	if name := SystemColumnName(v.AttNum); name != "" && rte.Kind == RTERelation {
		// pg: get_variable — get_rte_attribute_name names a system column.
		if !d.bareNames && (v.LevelsUp > 0 || rte.returningRow || d.varPrefix()) {
			d.buf.WriteString(quoteIdentifier(refName))
			d.buf.WriteByte('.')
		}
		d.buf.WriteString(quoteIdentifier(name))
		return name
	}
	var colName string
	switch {
	case colIdx >= 0 && colIdx < len(colNames):
		colName = colNames[colIdx]
		if rte.Kind == RTERelation && !d.relationColumnsRenamed(rte) {
			if col := d.catalog.rteColumn(rte, v.AttNum); col != nil {
				colName = col.Name // the column may have been renamed
			}
		}
	case colIdx >= 0 && rte.Kind == RTERelation && hiddenColumn(d.catalog.rteRelation(rte), colIdx):
		// A hidden column, which only its name reaches.
		colName = d.catalog.rteRelation(rte).Columns[colIdx].Name
	default:
		d.buf.WriteString("???")
		return "???"
	}

	// pg: get_variable — a column of an unnamed join prints as the input
	// column it stands for, or bare when it stands for none, as a FULL JOIN
	// USING column does.
	if rte.Kind == RTEJoin && rte.Alias == "" {
		if colIdx < len(rte.JoinAliasVars) {
			if av, ok := rte.JoinAliasVars[colIdx].(*VarExpr); ok {
				return d.getVariableReturningName(&VarExpr{
					RangeIdx: av.RangeIdx,
					AttNum:   av.AttNum,
					TypeOID:  av.TypeOID,
					TypeMod:  av.TypeMod,
					LevelsUp: v.LevelsUp + av.LevelsUp,
				})
			}
		}
		// A merged column a USING alias names is qualified by it: PostgreSQL
		// prints it bare and renames any other column of its name, which
		// this deparser does not, so the bare name could be ambiguous.
		if rte.JoinUsingAlias != "" && colIdx < rte.joinMergedCols {
			d.buf.WriteString(quoteIdentifier(rte.JoinUsingAlias))
			d.buf.WriteByte('.')
		}
		d.buf.WriteString(quoteIdentifier(colName))
		return colName
	}

	needPrefix := !d.bareNames && (v.LevelsUp > 0 || rte.returningRow || d.varPrefix()) || d.inOrderBy && d.outputHides(v, colName)

	if needPrefix {
		d.buf.WriteString(quoteIdentifier(refName))
		d.buf.WriteByte('.')
	}
	d.buf.WriteString(quoteIdentifier(colName))

	return colName
}

// getConstExpr deparses a constant.
//
// pg: src/backend/utils/adt/ruleutils.c — get_const_expr
func (d *deparseCtx) getConstExpr(c *ConstExpr, showType int) {
	if c.IsNull {
		d.buf.WriteString("NULL")
		if showType >= 0 {
			d.buf.WriteString("::")
			d.buf.WriteString(d.typeText(c.TypeOID, c.TypeMod))
		}
		return
	}

	constValue := c.Value
	if c.RelOID != 0 {
		constValue = d.catalog.regclassout(c.RelOID)
	}

	needLabel := false

	switch c.TypeOID {
	case INT4OID:
		allDigits := len(c.Value) > 0
		for i := 0; i < len(c.Value); i++ {
			if c.Value[i] < '0' || c.Value[i] > '9' {
				allDigits = false
				break
			}
		}
		if allDigits {
			d.buf.WriteString(c.Value)
		} else {
			simpleQuoteLiteral(d.buf, c.Value)
			needLabel = true
		}
	case INT8OID:
		// pg: get_const_expr — INT8 constants always shown as 'value'::bigint
		// because bare integers would be parsed as int4 and could overflow.
		simpleQuoteLiteral(d.buf, c.Value)
		needLabel = true
	case NUMERICOID:
		if isPlainNonNegNumeric(c.Value) {
			d.buf.WriteString(c.Value)
		} else {
			simpleQuoteLiteral(d.buf, c.Value)
			needLabel = true
		}
	case BOOLOID:
		d.buf.WriteString(c.Value)
	default:
		simpleQuoteLiteral(d.buf, constValue)
		needLabel = true
	}

	if showType < 0 {
		return
	}

	// pg: get_const_expr — decide whether to show type label
	switch c.TypeOID {
	case BOOLOID, UNKNOWNOID:
		needLabel = false
	case INT4OID:
		// Already determined above.
	case INT8OID:
		needLabel = true
	case NUMERICOID:
		needLabel = needLabel || c.TypeMod >= 0
	default:
		needLabel = true
	}

	if needLabel || showType > 0 {
		d.buf.WriteString("::")
		if c.TypeOID == BITOID && c.TypeMod < 0 {
			// pg: src/backend/utils/adt/format_type.c — format_type_extended
			// Unquoted bit means bit(1) in SQL; quote "bit" to preserve
			// unspecified length (typmod -1) for multi-bit constants.
			d.buf.WriteString(`"bit"`)
		} else {
			d.buf.WriteString(d.typeText(c.TypeOID, c.TypeMod))
		}
	}
}

// getFuncExpr deparses a function call expression.
//
// pg: src/backend/utils/adt/ruleutils.c — get_func_expr
func (d *deparseCtx) getFuncExpr(f *FuncCallExpr, showImplicit bool) {
	// Implicit cast: just show the argument.
	if f.CoerceFormat == 'i' && !showImplicit {
		if len(f.Args) > 0 {
			d.getRuleExprParen(f.Args[0], false, f)
		}
		return
	}

	// Explicit cast or shown implicit cast: show as expression::type.
	if f.CoerceFormat == 'e' || (f.CoerceFormat == 'i' && showImplicit) {
		if len(f.Args) > 0 {
			d.getCoercionExpr(f.Args[0], f.ResultType, f.ResultTypMod, f)
		}
		return
	}

	if f.SQLSyntax && d.getSQLSyntaxCall(f) {
		return
	}

	// Normal function call. A call whose last argument is the variadic
	// array names it VARIADIC, so that it cannot match another function
	// when it is read back.
	d.buf.WriteString(d.generateFuncName(f.FuncOID, f.FuncName))
	d.buf.WriteByte('(')
	for i, arg := range f.Args {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		if f.FuncVariadic && i == len(f.Args)-1 {
			d.buf.WriteString("VARIADIC ")
		}
		d.getRuleExpr(arg, true)
	}
	d.buf.WriteByte(')')
}

// getSQLSyntaxCall deparses a call written in SQL's own syntax, and reports
// false for one that has none.
//
// pg: src/backend/utils/adt/ruleutils.c — get_func_sql_syntax
func (d *deparseCtx) getSQLSyntaxCall(f *FuncCallExpr) bool {
	// Each %N of a form is argument N.
	form, n := "", len(f.Args)
	switch f.FuncName {
	case "timezone":
		form = "(%1 AT LOCAL)"
		if n == 2 {
			form = "(%2 AT TIME ZONE %1)"
		}
	case "overlaps":
		form = "((%1, %2) OVERLAPS (%3, %4))"
	case "extract":
		field, ok := f.Args[0].(*ConstExpr)
		if !ok {
			return false
		}
		d.buf.WriteString("EXTRACT(")
		if quoteIdentifier(field.Value) == field.Value {
			d.buf.WriteString(field.Value)
		} else {
			simpleQuoteLiteral(d.buf, field.Value)
		}
		form = " FROM %2)"
	case "is_normalized", "normalize":
		kind := ""
		if n == 2 {
			c, ok := f.Args[1].(*ConstExpr)
			if !ok {
				return false
			}
			kind = c.Value
		}
		switch {
		case f.FuncName == "normalize" && n == 2:
			form = "NORMALIZE(%1, " + kind + ")"
		case f.FuncName == "normalize":
			form = "NORMALIZE(%1)"
		case n == 2:
			form = "(%1 IS " + kind + " NORMALIZED)"
		default:
			form = "(%1 IS NORMALIZED)"
		}
	case "pg_collation_for":
		form = "COLLATION FOR (%1)"
	case "overlay":
		form = "OVERLAY(%1 PLACING %2 FROM %3)"
		if n == 4 {
			form = "OVERLAY(%1 PLACING %2 FROM %3 FOR %4)"
		}
	case "position":
		form = "POSITION((%2) IN (%1))"
	case "substring":
		second := f.Args[min(1, n-1)].exprType()
		switch {
		case second == INT4OID && n == 3:
			form = "SUBSTRING(%1 FROM %2 FOR %3)"
		case second == INT4OID:
			form = "SUBSTRING(%1 FROM %2)"
		case n == 3:
			form = "SUBSTRING(%1 SIMILAR %2 ESCAPE %3)"
		default:
			return false
		}
	case "btrim", "ltrim", "rtrim":
		form = map[string]string{"btrim": "TRIM(BOTH", "ltrim": "TRIM(LEADING", "rtrim": "TRIM(TRAILING"}[f.FuncName]
		if n == 2 {
			form += " %2"
		}
		form += " FROM %1)"
	case "system_user":
		form = "SYSTEM_USER"
	case "xmlexists":
		form = "XMLEXISTS((%1) PASSING (%2))"
	default:
		return false
	}
	for len(form) > 0 {
		text, rest, found := strings.Cut(form, "%")
		d.buf.WriteString(text)
		if !found {
			break
		}
		d.getRuleExprParen(f.Args[rest[0]-'1'], false, f)
		form = rest[1:]
	}
	return true
}

// getAggExpr deparses an aggregate function call.
//
// pg: src/backend/utils/adt/ruleutils.c — get_agg_expr
func (d *deparseCtx) getAggExpr(a *AggExpr) {
	d.buf.WriteString(d.generateFuncName(a.AggFuncOID, a.AggName))
	d.buf.WriteByte('(')
	if a.AggDistinct {
		d.buf.WriteString("DISTINCT ")
	}
	writeArgs := func() {
		for i, arg := range a.Args {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(arg, true)
		}
	}
	switch {
	case a.AggWithinGroup:
		writeArgs()
		d.buf.WriteString(") WITHIN GROUP (ORDER BY ")
		d.getAggOrderBy(a.AggOrder)
	case a.AggStar:
		d.buf.WriteByte('*')
	default:
		writeArgs()
		if len(a.AggOrder) > 0 {
			d.buf.WriteString(" ORDER BY ")
			d.getAggOrderBy(a.AggOrder)
		}
	}
	if a.AggFilter != nil {
		d.buf.WriteString(") FILTER (WHERE ")
		d.getRuleExpr(a.AggFilter, false)
	}
	d.buf.WriteByte(')')
}

// getAggOrderBy deparses the ORDER BY items of an aggregate call.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_orderby
func (d *deparseCtx) getAggOrderBy(items []*AggSortBy) {
	for i, sb := range items {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getSortExpr(sb.Expr)
		d.getSortOrder(sb.SortOrder)
	}
}

// getSortExpr deparses a sort expression. A constant carries its type, since
// a bare integer would read as a column number; a function-like expression
// is parenthesized, since it could read as CUBE() or ROLLUP().
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_sortgroupclause
func (d *deparseCtx) getSortExpr(expr AnalyzedExpr) {
	switch v := expr.(type) {
	case *ConstExpr:
		d.getConstExpr(v, 1)
	case *VarExpr:
		d.getRuleExpr(v, true)
	default:
		needParen := d.prettyParen
		switch expr.(type) {
		case *FuncCallExpr, *AggExpr, *WindowFuncExpr, *JsonConstructorExprQ:
			needParen = true
		}
		if needParen {
			d.buf.WriteByte('(')
		}
		d.getRuleExpr(expr, true)
		if needParen {
			d.buf.WriteByte(')')
		}
	}
}

// getOpExpr deparses an operator expression.
//
// pg: src/backend/utils/adt/ruleutils.c — get_oper_expr
func (d *deparseCtx) getOpExpr(o *OpExpr) {
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}

	if o.Left != nil {
		// Binary operator.
		d.getRuleExprParen(o.Left, true, o)
		d.buf.WriteByte(' ')
		d.buf.WriteString(d.operatorName(o.OpOID, o.OpName))
		d.buf.WriteByte(' ')
		d.getRuleExprParen(o.Right, true, o)
	} else {
		// Prefix operator.
		d.buf.WriteString(d.operatorName(o.OpOID, o.OpName))
		d.buf.WriteByte(' ')
		d.getRuleExprParen(o.Right, true, o)
	}

	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// getRelabelExpr deparses a binary-compatible cast.
//
// pg: src/backend/utils/adt/ruleutils.c — RelabelType case
func (d *deparseCtx) getRelabelExpr(r *RelabelExpr, showImplicit bool) {
	if r.Format == 'i' && !showImplicit {
		d.getRuleExprParen(r.Arg, false, r)
		return
	}
	d.getCoercionExpr(r.Arg, r.ResultType, r.TypeMod, r)
}

// getCoerceViaIOExpr deparses an I/O conversion cast.
//
// pg: src/backend/utils/adt/ruleutils.c — CoerceViaIO case
func (d *deparseCtx) getCoerceViaIOExpr(c *CoerceViaIOExpr, showImplicit bool) {
	if c.Format == 'i' && !showImplicit {
		d.getRuleExprParen(c.Arg, false, c)
		return
	}
	d.getCoercionExpr(c.Arg, c.ResultType, -1, c)
}

// getCoercionExpr deparses a coercion as (expression)::type.
//
// pg: src/backend/utils/adt/ruleutils.c — get_coercion_expr
func (d *deparseCtx) getCoercionExpr(arg AnalyzedExpr, resultType uint32, typmod int32, parent AnalyzedExpr) {
	// pg: get_coercion_expr wraps arg in parens when !PRETTY_PAREN
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}
	d.getRuleExprParen(arg, false, parent)
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
	d.buf.WriteString("::")
	d.buf.WriteString(d.typeText(resultType, typmod))
}

// getCaseExpr deparses a CASE expression.
//
// pg: src/backend/utils/adt/ruleutils.c — CaseExpr case
func (d *deparseCtx) getCaseExpr(c *CaseExprQ) {
	// pg: appendContextKeyword(context, "CASE", 0, PRETTYINDENT_VAR, 0)
	d.appendContextKeyword("CASE", 0, prettyIndentVar, 0)
	if c.Arg != nil {
		d.buf.WriteByte(' ')
		d.getRuleExpr(c.Arg, false)
	}
	for _, w := range c.When {
		// pg: appendContextKeyword(context, "WHEN ", 0, 0, 0)
		d.appendContextKeyword("WHEN ", 0, 0, 0)
		d.getRuleExpr(w.Condition, false)
		d.buf.WriteString(" THEN ")
		d.getRuleExpr(w.Result, true)
	}
	if c.Default != nil {
		d.appendContextKeyword("ELSE ", 0, 0, 0)
		d.getRuleExpr(c.Default, true)
	}
	// pg: appendContextKeyword(context, "END", -PRETTYINDENT_VAR, 0, 0)
	d.appendContextKeyword("END", -prettyIndentVar, 0, 0)
}

// getCoalesceExpr deparses a COALESCE expression.
//
// pg: src/backend/utils/adt/ruleutils.c — CoalesceExpr case
func (d *deparseCtx) getCoalesceExpr(c *CoalesceExprQ) {
	d.buf.WriteString("COALESCE(")
	for i, arg := range c.Args {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(arg, true)
	}
	d.buf.WriteByte(')')
}

// getBoolExpr deparses AND/OR/NOT expressions.
//
// pg: src/backend/utils/adt/ruleutils.c — BoolExpr case
func (d *deparseCtx) getBoolExpr(b *BoolExprQ) {
	switch b.Op {
	case BoolAnd:
		if !d.prettyParen {
			d.buf.WriteByte('(')
		}
		for i, arg := range b.Args {
			if i > 0 {
				d.buf.WriteString(" AND ")
			}
			d.getRuleExprParen(arg, false, b)
		}
		if !d.prettyParen {
			d.buf.WriteByte(')')
		}
	case BoolOr:
		if !d.prettyParen {
			d.buf.WriteByte('(')
		}
		for i, arg := range b.Args {
			if i > 0 {
				d.buf.WriteString(" OR ")
			}
			d.getRuleExprParen(arg, false, b)
		}
		if !d.prettyParen {
			d.buf.WriteByte(')')
		}
	case BoolNot:
		if !d.prettyParen {
			d.buf.WriteByte('(')
		}
		d.buf.WriteString("NOT ")
		if len(b.Args) > 0 {
			d.getRuleExprParen(b.Args[0], false, b)
		}
		if !d.prettyParen {
			d.buf.WriteByte(')')
		}
	}
}

// getNullTest deparses IS [NOT] NULL.
//
// pg: src/backend/utils/adt/ruleutils.c — NullTest case
func (d *deparseCtx) getNullTest(n *NullTestExpr) {
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}
	d.getRuleExprParen(n.Arg, true, n)
	row := n.FromDistinct && (n.Arg.exprType() == RECORDOID || d.catalog.typeRelation(d.catalog.getBaseType(n.Arg.exprType())) != nil)
	switch {
	case row && n.IsNull:
		d.buf.WriteString(" IS NOT DISTINCT FROM NULL")
	case row:
		d.buf.WriteString(" IS DISTINCT FROM NULL")
	case n.IsNull:
		d.buf.WriteString(" IS NULL")
	default:
		d.buf.WriteString(" IS NOT NULL")
	}
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// getSubLink deparses a subquery expression.
//
// pg: src/backend/utils/adt/ruleutils.c — get_sublink_expr
func (d *deparseCtx) getSubLink(s *SubLinkExpr) {
	if s.SubLinkType == SubLinkArrayType {
		d.buf.WriteString("ARRAY(")
	} else {
		d.buf.WriteByte('(')
	}
	if row, ok := s.TestExpr.(*RowExprQ); ok {
		d.buf.WriteByte('(')
		d.getExprList(row.Args)
		d.buf.WriteByte(')')
	} else if s.TestExpr != nil {
		d.getRuleExpr(s.TestExpr, true)
	}
	parens, op := true, s.OpName
	if len(s.OpOIDs) > 0 {
		op = d.operatorName(s.OpOIDs[0], op)
	}
	switch s.SubLinkType {
	case SubLinkExistsType:
		d.buf.WriteString("EXISTS ")
	case SubLinkAnyType:
		if op == "=" {
			d.buf.WriteString(" IN ")
		} else {
			d.buf.WriteString(" " + op + " ANY ")
		}
	case SubLinkAllType:
		d.buf.WriteString(" " + op + " ALL ")
	case SubLinkRowCompareType:
		d.buf.WriteString(" " + op + " ")
	default:
		parens = false
	}
	if parens {
		d.buf.WriteByte('(')
	}
	sub := d.subContext()
	sub.hasParentNamespace = true
	sub.colNamesVisible = false
	sub.getQueryDef(s.SubQuery)
	d.indentLevel = sub.indentLevel
	if parens {
		d.buf.WriteByte(')')
	}
	d.buf.WriteByte(')')
}

// getNullIf deparses a NULLIF expression.
//
// pg: src/backend/utils/adt/ruleutils.c — NullIfExpr case
func (d *deparseCtx) getNullIf(n *NullIfExprQ) {
	d.buf.WriteString("NULLIF(")
	if len(n.Args) >= 1 {
		d.getRuleExpr(n.Args[0], true)
	}
	if len(n.Args) >= 2 {
		d.buf.WriteString(", ")
		d.getRuleExpr(n.Args[1], true)
	}
	d.buf.WriteByte(')')
}

// getMinMax deparses a GREATEST/LEAST expression.
//
// pg: src/backend/utils/adt/ruleutils.c — MinMaxExpr case
func (d *deparseCtx) getMinMax(m *MinMaxExprQ) {
	switch m.Op {
	case MinMaxGreatest:
		d.buf.WriteString("GREATEST(")
	case MinMaxLeast:
		d.buf.WriteString("LEAST(")
	}
	for i, arg := range m.Args {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(arg, true)
	}
	d.buf.WriteByte(')')
}

// getBooleanTest deparses IS [NOT] TRUE/FALSE/UNKNOWN.
//
// pg: src/backend/utils/adt/ruleutils.c — BooleanTest case
func (d *deparseCtx) getBooleanTest(b *BooleanTestExpr) {
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}
	d.getRuleExprParen(b.Arg, false, b)
	switch b.TestType {
	case BoolIsTrue:
		d.buf.WriteString(" IS TRUE")
	case BoolIsNotTrue:
		d.buf.WriteString(" IS NOT TRUE")
	case BoolIsFalse:
		d.buf.WriteString(" IS FALSE")
	case BoolIsNotFalse:
		d.buf.WriteString(" IS NOT FALSE")
	case BoolIsUnknown:
		d.buf.WriteString(" IS UNKNOWN")
	case BoolIsNotUnknown:
		d.buf.WriteString(" IS NOT UNKNOWN")
	}
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// getSQLValueFunc deparses CURRENT_DATE, CURRENT_TIMESTAMP, etc.
//
// pg: src/backend/utils/adt/ruleutils.c — SQLValueFunction case
func (d *deparseCtx) getSQLValueFunc(s *SQLValueFuncExpr) {
	switch s.Op {
	case SVFCurrentDate:
		d.buf.WriteString("CURRENT_DATE")
	case SVFCurrentTime:
		d.buf.WriteString("CURRENT_TIME")
	case SVFCurrentTimeN:
		fmt.Fprintf(d.buf, "CURRENT_TIME(%d)", s.TypeMod)
	case SVFCurrentTimestamp:
		d.buf.WriteString("CURRENT_TIMESTAMP")
	case SVFCurrentTimestampN:
		fmt.Fprintf(d.buf, "CURRENT_TIMESTAMP(%d)", s.TypeMod)
	case SVFLocaltime:
		d.buf.WriteString("LOCALTIME")
	case SVFLocaltimeN:
		fmt.Fprintf(d.buf, "LOCALTIME(%d)", s.TypeMod)
	case SVFLocaltimestamp:
		d.buf.WriteString("LOCALTIMESTAMP")
	case SVFLocaltimestampN:
		fmt.Fprintf(d.buf, "LOCALTIMESTAMP(%d)", s.TypeMod)
	case SVFCurrentRole:
		d.buf.WriteString("CURRENT_ROLE")
	case SVFCurrentUser:
		d.buf.WriteString("CURRENT_USER")
	case SVFUser:
		d.buf.WriteString("USER")
	case SVFSessionUser:
		d.buf.WriteString("SESSION_USER")
	case SVFCurrentCatalog:
		d.buf.WriteString("CURRENT_CATALOG")
	case SVFCurrentSchema:
		d.buf.WriteString("CURRENT_SCHEMA")
	}
}

// getDistinctExpr deparses IS DISTINCT FROM.
//
// pg: src/backend/utils/adt/ruleutils.c — DistinctExpr case
func (d *deparseCtx) getDistinctExpr(de *DistinctExprQ) {
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}
	d.getRuleExprParen(de.Left, true, de)
	d.buf.WriteString(" IS DISTINCT FROM ")
	d.getRuleExprParen(de.Right, true, de)
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// getScalarArrayOp deparses op ANY/ALL (array) expressions.
//
// pg: src/backend/utils/adt/ruleutils.c — ScalarArrayOpExpr case
func (d *deparseCtx) getScalarArrayOp(s *ScalarArrayOpExpr) {
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}
	d.getRuleExprParen(s.Left, true, s)
	d.buf.WriteByte(' ')
	d.buf.WriteString(d.operatorName(s.OpOID, s.OpName))
	d.buf.WriteByte(' ')
	if s.UseOr {
		d.buf.WriteString("ANY (")
	} else {
		d.buf.WriteString("ALL (")
	}
	d.getRuleExpr(s.Right, true)
	d.buf.WriteByte(')')
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// getWithClause deparses a WITH clause (CTEs).
//
// pg: src/backend/utils/adt/ruleutils.c — get_with_clause
func (d *deparseCtx) getWithClause(query *Query) {
	// pg: indent and prepend space before WITH keyword
	if d.prettyIndent {
		d.indentLevel += prettyIndentStd
		d.buf.WriteByte(' ')
	}

	sep := "WITH "
	if query.IsRecursive {
		sep = "WITH RECURSIVE "
	}

	for _, cte := range query.CTEList {
		d.buf.WriteString(sep)
		d.buf.WriteString(quoteIdentifier(cte.Name))

		// Column aliases.
		if len(cte.Aliases) > 0 {
			d.buf.WriteByte('(')
			for j, a := range cte.Aliases {
				if j > 0 {
					d.buf.WriteString(", ")
				}
				d.buf.WriteString(quoteIdentifier(a))
			}
			d.buf.WriteByte(')')
		}

		d.buf.WriteString(" AS ")

		// MATERIALIZED / NOT MATERIALIZED.
		switch cte.Materialized {
		case 1:
			d.buf.WriteString("MATERIALIZED ")
		case 2:
			d.buf.WriteString("NOT MATERIALIZED ")
		}

		d.buf.WriteByte('(')
		// pg: newline after '(' for pretty indentation
		if d.prettyIndent {
			d.appendContextKeyword("", 0, 0, 0)
		}
		subCtx := d.subContext()
		subCtx.hasParentNamespace, subCtx.colNamesVisible = true, true
		subCtx.getQueryDef(cte.Query)
		d.indentLevel = subCtx.indentLevel
		// pg: newline before ')' for pretty indentation
		if d.prettyIndent {
			d.appendContextKeyword("", 0, 0, 0)
		}
		d.buf.WriteByte(')')
		d.getSearchCycle(cte)

		sep = ", "
	}

	// pg: restore indent and add newline before the main SELECT
	if d.prettyIndent {
		d.indentLevel -= prettyIndentStd
		d.appendContextKeyword("", 0, 0, 0)
	} else {
		d.buf.WriteByte(' ')
	}
}

// getSearchCycle deparses a CTE's SEARCH and CYCLE clauses.
//
// pg: src/backend/utils/adt/ruleutils.c — get_with_clause
func (d *deparseCtx) getSearchCycle(cte *CommonTableExprQ) {
	names := func(cols []string) string {
		quoted := make([]string, len(cols))
		for i, col := range cols {
			quoted[i] = quoteIdentifier(col)
		}
		return strings.Join(quoted, ", ")
	}
	if s := cte.Search; s != nil {
		order := "DEPTH"
		if s.BreadthFirst {
			order = "BREADTH"
		}
		fmt.Fprintf(d.buf, " SEARCH %s FIRST BY %s SET %s", order, names(s.Columns), quoteIdentifier(s.SeqColumn))
	}
	if c := cte.Cycle; c != nil {
		fmt.Fprintf(d.buf, " CYCLE %s SET %s", names(c.Columns), quoteIdentifier(c.MarkColumn))
		isBool := func(e AnalyzedExpr, want string) bool {
			v, ok := e.(*ConstExpr)
			return ok && v.TypeOID == BOOLOID && !v.IsNull && v.Value == want
		}
		if !isBool(c.MarkValue, "true") || !isBool(c.MarkDefault, "false") {
			d.buf.WriteString(" TO ")
			d.getRuleExpr(c.MarkValue, false)
			d.buf.WriteString(" DEFAULT ")
			d.getRuleExpr(c.MarkDefault, false)
		}
		d.buf.WriteString(" USING ")
		d.buf.WriteString(quoteIdentifier(c.PathColumn))
	}
}

// getArrayExpr deparses an ARRAY[...] constructor.
//
// pg: src/backend/utils/adt/ruleutils.c — ArrayExpr case
func (d *deparseCtx) getArrayExpr(a *ArrayExprQ) {
	d.buf.WriteString("ARRAY[")
	for i, elem := range a.Elements {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(elem, true)
	}
	d.buf.WriteByte(']')
	// pg: src/backend/utils/adt/ruleutils.c — get_rule_expr (T_ArrayExpr)
	if len(a.Elements) == 0 && a.ArrayType != 0 {
		d.buf.WriteString("::")
		d.buf.WriteString(d.typeText(a.ArrayType, -1))
	}
}

// getRowExpr deparses a ROW constructor.
//
// pg: src/backend/utils/adt/ruleutils.c — RowExpr case
func (d *deparseCtx) getRowExpr(r *RowExprQ) {
	d.buf.WriteString("ROW(")
	d.getExprList(r.Args)
	d.buf.WriteByte(')')
	if r.CastFormat == 'e' {
		d.buf.WriteString("::" + d.typeText(r.ResultType, -1))
	}
}

func (d *deparseCtx) getExprList(exprs []AnalyzedExpr) {
	for i, expr := range exprs {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(expr, true)
	}
}

// getCollateExpr deparses a COLLATE clause.
//
// pg: src/backend/utils/adt/ruleutils.c — CollateExpr case
func (d *deparseCtx) getCollateExpr(c *CollateExprQ) {
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}
	d.getRuleExprParen(c.Arg, true, c)
	d.buf.WriteString(" COLLATE " + d.collationText(c))
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// pg: src/backend/utils/adt/ruleutils.c — generate_collation_name
func (d *deparseCtx) collationText(c *CollateExprQ) string {
	collSQL := quoteIdentifier(c.CollName)
	if d.catalog != nil && c.CollOID >= FirstNormalObjectId {
		for _, s := range d.catalog.schemas {
			if s == nil {
				continue
			}
			for _, uc := range s.Collations {
				if uc != nil && uc.OID == c.CollOID {
					if s.Name != "public" && s.Name != "pg_catalog" {
						collSQL = quoteIdentifier(s.Name) + "." + quoteIdentifier(uc.Name)
					} else {
						collSQL = quoteIdentifier(uc.Name)
					}
					break
				}
			}
		}
	}
	return collSQL
}

// getFieldSelect deparses a composite.field selection.
//
// pg: src/backend/utils/adt/ruleutils.c — FieldSelect case
func (d *deparseCtx) getFieldSelect(f *FieldSelectExprQ) {
	switch f.Arg.(type) {
	case *SubscriptingRefExpr, *FieldSelectExprQ:
		d.getRuleExpr(f.Arg, true)
	default:
		d.buf.WriteByte('(')
		d.getRuleExpr(f.Arg, true)
		d.buf.WriteByte(')')
	}
	d.buf.WriteByte('.')
	d.buf.WriteString(quoteIdentifier(f.FieldName))
}

// getWindowFunc deparses a window function call.
//
// pg: src/backend/utils/adt/ruleutils.c — WindowFunc case
func (d *deparseCtx) getWindowFunc(w *WindowFuncExpr) {
	d.buf.WriteString(d.generateFuncName(w.FuncOID, w.FuncName))
	d.buf.WriteByte('(')
	if w.AggStar {
		d.buf.WriteByte('*')
	} else {
		for i, arg := range w.Args {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(arg, true)
		}
	}
	d.buf.WriteByte(')')

	// FILTER clause.
	if w.AggFilter != nil {
		d.buf.WriteString(" FILTER (WHERE ")
		d.getRuleExpr(w.AggFilter, false)
		d.buf.WriteByte(')')
	}

	// OVER clause.
	d.buf.WriteString(" OVER ")
	if d.query != nil && int(w.WinRef) < len(d.query.WindowClause) {
		wc := d.query.WindowClause[w.WinRef]
		if wc.Name != "" {
			d.buf.WriteString(quoteIdentifier(wc.Name))
			return
		}
	}

	// Inline window specification.
	d.buf.WriteByte('(')
	if d.query != nil && int(w.WinRef) < len(d.query.WindowClause) {
		d.getWindowSpec(d.query.WindowClause[w.WinRef])
	}
	d.buf.WriteByte(')')
}

// getWindowSpec deparses the inside of a window's parentheses.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_windowspec
func (d *deparseCtx) getWindowSpec(wc *WindowClauseQ) {
	sep := ""
	part := func(text string) {
		d.buf.WriteString(sep)
		d.buf.WriteString(text)
		sep = " "
	}
	if wc.RefName != "" {
		part(quoteIdentifier(wc.RefName))
	} else if len(wc.PartitionBy) > 0 {
		part("PARTITION BY ")
		for i, pb := range wc.PartitionBy {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getSortGroupClause(pb, d.query.TargetList, false)
		}
	}
	if len(wc.OrderBy) > 0 && !wc.CopiedOrder {
		part("ORDER BY ")
		d.getOrderBy(wc.OrderBy, d.query.TargetList, false)
	}
	if wc.FrameOptions&nodes.FRAMEOPTION_NONDEFAULT != 0 {
		part("")
		d.deparseFrameOptions(wc)
	}
}

// deparseFrameOptions deparses a window frame clause.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_windowclause (frame part)
func (d *deparseCtx) deparseFrameOptions(wc *WindowClauseQ) {
	fo := wc.FrameOptions

	// Type.
	switch {
	case fo&nodes.FRAMEOPTION_RANGE != 0:
		d.buf.WriteString("RANGE ")
	case fo&nodes.FRAMEOPTION_ROWS != 0:
		d.buf.WriteString("ROWS ")
	case fo&nodes.FRAMEOPTION_GROUPS != 0:
		d.buf.WriteString("GROUPS ")
	default:
		return // no frame
	}

	if fo&nodes.FRAMEOPTION_BETWEEN != 0 {
		d.buf.WriteString("BETWEEN ")
	}

	// Start bound.
	switch {
	case fo&nodes.FRAMEOPTION_START_UNBOUNDED_PRECEDING != 0:
		d.buf.WriteString("UNBOUNDED PRECEDING")
	case fo&nodes.FRAMEOPTION_START_CURRENT_ROW != 0:
		d.buf.WriteString("CURRENT ROW")
	case fo&nodes.FRAMEOPTION_START_OFFSET != 0:
		if wc.StartOffset != nil {
			d.getRuleExpr(wc.StartOffset, false)
		}
		if fo&nodes.FRAMEOPTION_START_OFFSET_PRECEDING != 0 {
			d.buf.WriteString(" PRECEDING")
		} else {
			d.buf.WriteString(" FOLLOWING")
		}
	}

	if fo&nodes.FRAMEOPTION_BETWEEN != 0 {
		d.buf.WriteString(" AND ")

		// End bound.
		switch {
		case fo&nodes.FRAMEOPTION_END_UNBOUNDED_FOLLOWING != 0:
			d.buf.WriteString("UNBOUNDED FOLLOWING")
		case fo&nodes.FRAMEOPTION_END_CURRENT_ROW != 0:
			d.buf.WriteString("CURRENT ROW")
		case fo&nodes.FRAMEOPTION_END_OFFSET != 0:
			if wc.EndOffset != nil {
				d.getRuleExpr(wc.EndOffset, false)
			}
			if fo&nodes.FRAMEOPTION_END_OFFSET_PRECEDING != 0 {
				d.buf.WriteString(" PRECEDING")
			} else {
				d.buf.WriteString(" FOLLOWING")
			}
		}
	}

	// Exclusion.
	switch {
	case fo&nodes.FRAMEOPTION_EXCLUDE_CURRENT_ROW != 0:
		d.buf.WriteString(" EXCLUDE CURRENT ROW")
	case fo&nodes.FRAMEOPTION_EXCLUDE_GROUP != 0:
		d.buf.WriteString(" EXCLUDE GROUP")
	case fo&nodes.FRAMEOPTION_EXCLUDE_TIES != 0:
		d.buf.WriteString(" EXCLUDE TIES")
	}
}

// getSortGroupClause deparses a GROUP BY / ORDER BY reference.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_sortgroupclause
func (d *deparseCtx) getSortGroupClause(sgc *SortGroupClause, tlist []*TargetEntry, forceColNo bool) {
	// Find the referenced target entry.
	var tle *TargetEntry
	for _, te := range tlist {
		if te.ResSortGroupRef == sgc.TLESortGroupRef {
			tle = te
			break
		}
	}
	if tle == nil {
		d.buf.WriteString("???")
		return
	}

	if forceColNo {
		// For set operations, use column number.
		fmt.Fprintf(d.buf, "%d", tle.ResNo)
		return
	}

	// pg: get_rule_sortgroupclause — for Const/Var, emit directly;
	// for anything else (function calls, aggregates, etc.), wrap in parens
	// to prevent misinterpretation as cube()/rollup() constructs.
	switch v := tle.Expr.(type) {
	case *ConstExpr:
		d.getConstExpr(v, 1) // a bare number would be a position
	case *VarExpr:
		d.getRuleExpr(tle.Expr, true)
	default:
		d.inOrderBy = false // a name inside an expression is never an output column's
		// Force parens for function-like expressions even when !prettyParen.
		needParen := d.prettyParen
		switch tle.Expr.(type) {
		case *FuncCallExpr, *AggExpr, *WindowFuncExpr, *JsonConstructorExprQ:
			needParen = true
		}
		if needParen {
			d.buf.WriteByte('(')
		}
		d.getRuleExpr(tle.Expr, true)
		if needParen {
			d.buf.WriteByte(')')
		}
	}
}

// getSubscriptingRef deparses an array subscript expression.
//
// pg: src/backend/utils/adt/ruleutils.c — SubscriptingRef case
func (d *deparseCtx) getSubscriptingRef(s *SubscriptingRefExpr) {
	switch s.ContainerExpr.(type) {
	case *VarExpr, *FieldSelectExprQ:
		d.getRuleExpr(s.ContainerExpr, true)
	default:
		d.buf.WriteByte('(')
		d.getRuleExpr(s.ContainerExpr, true)
		d.buf.WriteByte(')')
	}
	d.getSubscripts(s.Subscripts)
}

// pg: src/backend/utils/adt/ruleutils.c — printSubscripts
func (d *deparseCtx) getSubscripts(subscripts []SubscriptQ) {
	for _, s := range subscripts {
		d.buf.WriteByte('[')
		if s.IsSlice {
			d.getRuleExpr(s.Lower, false)
			d.buf.WriteByte(':')
		}
		d.getRuleExpr(s.Upper, false)
		d.buf.WriteByte(']')
	}
}

// getNamedArgExpr deparses a named argument expression.
//
// pg: src/backend/utils/adt/ruleutils.c — NamedArgExpr case
func (d *deparseCtx) getNamedArgExpr(n *NamedArgExprQ) {
	d.buf.WriteString(quoteIdentifier(n.Name))
	d.buf.WriteString(" => ")
	d.getRuleExpr(n.Arg, true)
}

// getRowCompareExpr deparses (a, b) < (c, d).
//
// pg: src/backend/utils/adt/ruleutils.c — RowCompareExpr case
func (d *deparseCtx) getRowCompareExpr(r *RowCompareExprQ) {
	d.buf.WriteString("(ROW(")
	d.getExprList(r.LArgs)
	d.buf.WriteString(") ")
	d.buf.WriteString(rowCompareOpName(r.RCType))
	d.buf.WriteString(" ROW(")
	d.getExprList(r.RArgs)
	d.buf.WriteString("))")
}

// getGroupingFunc deparses a GROUPING(col1, col2, ...) expression.
//
// pg: src/backend/utils/adt/ruleutils.c — GroupingFunc case
func (d *deparseCtx) getGroupingFunc(g *GroupingFuncExpr) {
	d.buf.WriteString("GROUPING(")
	for i, arg := range g.Args {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(arg, true)
	}
	d.buf.WriteByte(')')
}

// getGroupingSet deparses one item of GROUP BY or of a grouping set, without
// the parentheses of a lone expression when omitParens.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_groupingset
func (d *deparseCtx) getGroupingSet(gs *GroupingSetQ, tlist []*TargetEntry, omitParens bool) {
	if gs.Kind == GroupingSetSimple {
		parens := !omitParens || len(gs.Content) != 1
		if parens {
			d.buf.WriteByte('(')
		}
		for i, sgc := range gs.Content {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getSortGroupClause(sgc, tlist, false)
		}
		if parens {
			d.buf.WriteByte(')')
		}
		return
	}
	switch gs.Kind {
	case GroupingSetRollup:
		d.buf.WriteString("ROLLUP(")
	case GroupingSetCube:
		d.buf.WriteString("CUBE(")
	default:
		d.buf.WriteString("GROUPING SETS (")
	}
	for i, sub := range gs.Sets {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getGroupingSet(sub, tlist, gs.Kind != GroupingSetSets)
	}
	d.buf.WriteByte(')')
}

// getXmlExpr deparses an XML expression.
//
// pg: src/backend/utils/adt/ruleutils.c — XmlExpr case
func (d *deparseCtx) getXmlExpr(x *XmlExprQ) {
	switch x.Op {
	case XmlOpConcat:
		d.buf.WriteString("XMLCONCAT(")
		for i, arg := range x.Args {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(arg, true)
		}
		d.buf.WriteByte(')')

	case XmlOpElement:
		d.buf.WriteString("XMLELEMENT(NAME ")
		d.buf.WriteString(quoteIdentifier(x.Name))
		// XMLATTRIBUTES
		if len(x.NamedArgs) > 0 {
			d.buf.WriteString(", XMLATTRIBUTES(")
			for i, na := range x.NamedArgs {
				if i > 0 {
					d.buf.WriteString(", ")
				}
				d.getRuleExpr(na, true)
				if x.ArgNames[i] != "" {
					d.buf.WriteString(" AS ")
					d.buf.WriteString(quoteIdentifier(x.ArgNames[i]))
				}
			}
			d.buf.WriteByte(')')
		}
		// Content args
		for _, arg := range x.Args {
			d.buf.WriteString(", ")
			d.getRuleExpr(arg, true)
		}
		d.buf.WriteByte(')')

	case XmlOpForest:
		d.buf.WriteString("XMLFOREST(")
		for i, na := range x.NamedArgs {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(na, true)
			if i < len(x.ArgNames) && x.ArgNames[i] != "" {
				d.buf.WriteString(" AS ")
				d.buf.WriteString(quoteIdentifier(x.ArgNames[i]))
			}
		}
		d.buf.WriteByte(')')

	case XmlOpParse:
		d.buf.WriteString("XMLPARSE(")
		if x.Xmloption == XmlOptionDocument {
			d.buf.WriteString("DOCUMENT ")
		} else {
			d.buf.WriteString("CONTENT ")
		}
		if len(x.Args) > 0 {
			d.getRuleExpr(x.Args[0], true)
		}
		if len(x.Args) > 1 {
			if ws, ok := x.Args[1].(*ConstExpr); ok && !ws.IsNull && boolLiteral(ws.Value) {
				d.buf.WriteString(" PRESERVE WHITESPACE")
			} else {
				d.buf.WriteString(" STRIP WHITESPACE")
			}
		}
		d.buf.WriteByte(')')

	case XmlOpPI:
		d.buf.WriteString("XMLPI(NAME ")
		d.buf.WriteString(quoteIdentifier(x.Name))
		if len(x.Args) > 0 {
			d.buf.WriteString(", ")
			d.getRuleExpr(x.Args[0], true)
		}
		d.buf.WriteByte(')')

	case XmlOpRoot:
		d.buf.WriteString("XMLROOT(")
		if len(x.Args) > 0 {
			d.getRuleExpr(x.Args[0], true)
		}
		if len(x.Args) > 1 {
			d.buf.WriteString(", VERSION ")
			// PG uses VERSION NO VALUE for null
			if c, ok := x.Args[1].(*ConstExpr); ok && c.IsNull {
				d.buf.WriteString("NO VALUE")
			} else {
				d.getRuleExpr(x.Args[1], false)
			}
		}
		if len(x.Args) > 2 {
			if c, ok := x.Args[2].(*ConstExpr); ok && !c.IsNull {
				switch c.Value {
				case "0":
					d.buf.WriteString(", STANDALONE YES")
				case "1":
					d.buf.WriteString(", STANDALONE NO")
				case "2":
					d.buf.WriteString(", STANDALONE NO VALUE")
				}
			}
		}
		d.buf.WriteByte(')')

	case XmlOpSerialize:
		d.buf.WriteString("XMLSERIALIZE(")
		if x.Xmloption == XmlOptionDocument {
			d.buf.WriteString("DOCUMENT ")
		} else {
			d.buf.WriteString("CONTENT ")
		}
		if len(x.Args) > 0 {
			d.getRuleExpr(x.Args[0], false)
		}
		d.buf.WriteString(" AS ")
		d.buf.WriteString(d.typeText(x.TypeOID, x.TypeMod))
		if x.Indent { // NO INDENT is the default, and new in PostgreSQL 16
			d.buf.WriteString(" INDENT")
		}
		d.buf.WriteByte(')')

	case XmlOpDocument:
		// expr IS DOCUMENT
		if !d.prettyParen {
			d.buf.WriteByte('(')
		}
		if len(x.Args) > 0 {
			d.getRuleExprParen(x.Args[0], true, x)
		}
		d.buf.WriteString(" IS DOCUMENT")
		if !d.prettyParen {
			d.buf.WriteByte(')')
		}
	}
}

// getTablesample deparses a TABLESAMPLE clause.
//
// pg: src/backend/utils/adt/ruleutils.c — get_tablesample_def
func (d *deparseCtx) getTablesample(ts *TablesampleClauseQ) {
	d.buf.WriteString(" TABLESAMPLE ")
	d.buf.WriteString(ts.Method)
	d.buf.WriteString(" (")
	for i, arg := range ts.Args {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(arg, false)
	}
	d.buf.WriteByte(')')
	if ts.Repeatable != nil {
		d.buf.WriteString(" REPEATABLE (")
		d.getRuleExpr(ts.Repeatable, false)
		d.buf.WriteByte(')')
	}
}

// getRuleExprParen wraps expression in parentheses if needed.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_expr_paren
func (d *deparseCtx) getRuleExprParen(expr AnalyzedExpr, showImplicit bool, parent AnalyzedExpr) {
	needParen := d.prettyParen && !isSimpleNode(expr, parent, d.prettyParen)
	if needParen {
		d.buf.WriteByte('(')
	}
	d.getRuleExpr(expr, showImplicit)
	if needParen {
		d.buf.WriteByte(')')
	}
}

// isSimpleNode determines if an expression is "simple" and doesn't need parens.
//
// pg: src/backend/utils/adt/ruleutils.c — isSimpleNode
func isSimpleNode(expr AnalyzedExpr, parent AnalyzedExpr, prettyParen bool) bool {
	if expr == nil {
		return false
	}

	switch e := expr.(type) {
	case *VarExpr, *ConstExpr, *CoerceToDomainValueExpr, *SQLValueFuncExpr,
		*ParamExpr:
		// single words: always simple
		return true

	case *ArrayExprQ, *RowExprQ, *CoalesceExprQ, *MinMaxExprQ,
		*NullIfExprQ, *AggExpr, *WindowFuncExpr, *FuncCallExpr,
		*SubscriptingRefExpr, *GroupingFuncExpr,
		*XmlExprQ, *JsonConstructorExprQ, *JsonExprQ:
		// function-like: name(..) or name[..] — always simple
		return true

	case *CaseExprQ:
		// CASE keywords act as parentheses
		return true

	case *FieldSelectExprQ:
		// pg: appears simple since . has top precedence, unless parent is
		// FieldSelect itself!
		_, parentIsFieldSelect := parent.(*FieldSelectExprQ)
		return !parentIsFieldSelect

	case *RelabelExpr:
		// pg: maybe simple, check args
		return isSimpleNode(e.Arg, expr, prettyParen)

	case *CoerceViaIOExpr:
		// pg: maybe simple, check args
		return isSimpleNode(e.Arg, expr, prettyParen)

	case *OpExpr:
		// pg: depends on parent node type; needs further checking
		if prettyParen {
			if parentOp, ok := parent.(*OpExpr); ok {
				return isSimpleOpExpr(e, parentOp)
			}
		}
		// FALLTHROUGH to SubLink handling
		return isSimpleInParent(parent)

	case *SubLinkExpr, *NullTestExpr, *BooleanTestExpr, *DistinctExprQ:
		return isSimpleInParent(parent)

	case *BoolExprQ:
		switch p := parent.(type) {
		case *BoolExprQ:
			if prettyParen {
				switch e.Op {
				case BoolNot, BoolAnd:
					if p.Op == BoolAnd || p.Op == BoolOr {
						return true
					}
				case BoolOr:
					if p.Op == BoolOr {
						return true
					}
				}
			}
			return false
		case *FuncCallExpr:
			if p.CoerceFormat == 'e' || p.CoerceFormat == 'i' || p.CoerceFormat == 's' {
				return false
			}
			return true
		case *CoalesceExprQ, *MinMaxExprQ, *NullIfExprQ,
			*ArrayExprQ, *RowExprQ, *AggExpr, *WindowFuncExpr,
			*CaseExprQ:
			return true
		default:
			return false
		}
	}

	// those we don't know: in dubio complexo
	return false
}

// isSimpleInParent checks if OpExpr/SubLink/NullTest/BooleanTest/DistinctExpr
// is simple in the context of a given parent node type.
//
// pg: src/backend/utils/adt/ruleutils.c — isSimpleNode (T_SubLink case)
func isSimpleInParent(parent AnalyzedExpr) bool {
	switch p := parent.(type) {
	case *FuncCallExpr:
		// special handling for casts and COERCE_SQL_SYNTAX
		if p.CoerceFormat == 'e' || p.CoerceFormat == 'i' || p.CoerceFormat == 's' {
			return false
		}
		return true
	case *BoolExprQ: // lower precedence
		return true
	case *ArrayExprQ, *RowExprQ: // other separators
		return true
	case *CoalesceExprQ, *MinMaxExprQ: // own parentheses
		return true
	case *NullIfExprQ: // other separators
		return true
	case *AggExpr, *WindowFuncExpr: // own parentheses
		return true
	case *CaseExprQ: // other separators
		return true
	default:
		return false
	}
}

// isSimpleOpExpr implements operator precedence logic for OpExpr inside OpExpr.
//
// pg: src/backend/utils/adt/ruleutils.c — isSimpleNode (T_OpExpr with PRETTYFLAG_PAREN)
func isSimpleOpExpr(node *OpExpr, parent *OpExpr) bool {
	op := getSimpleBinaryOpName(node)
	if op == 0 {
		return false
	}

	isLoPriOp := op == '+' || op == '-'
	isHiPriOp := op == '*' || op == '/' || op == '%'
	if !isLoPriOp && !isHiPriOp {
		return false
	}

	parentOp := getSimpleBinaryOpName(parent)
	if parentOp == 0 {
		return false
	}

	isLoPriParent := parentOp == '+' || parentOp == '-'
	isHiPriParent := parentOp == '*' || parentOp == '/' || parentOp == '%'
	if !isLoPriParent && !isHiPriParent {
		return false
	}

	if isHiPriOp && isLoPriParent {
		return true // op binds tighter than parent
	}

	if isLoPriOp && isHiPriParent {
		return false
	}

	// Same priority — can skip parens only if we are the left arg: (a - b) - c, not a - (b - c).
	// pg: node == (Node *) linitial(((OpExpr *) parentNode)->args)
	if parent.Left == node {
		return true
	}

	return false
}

// getSimpleBinaryOpName returns the single-char operator name for a binary OpExpr,
// or 0 if the operator name is not a single character or the op is not binary.
//
// pg: src/backend/utils/adt/ruleutils.c — get_simple_binary_op_name
func getSimpleBinaryOpName(op *OpExpr) byte {
	// Must be binary (has both Left and Right).
	if op.Left == nil || op.Right == nil {
		return 0
	}
	if len(op.OpName) == 1 {
		return op.OpName[0]
	}
	return 0
}

// --- Sub-context helpers ---

// subContext creates a child deparse context sharing the same output buffer.
func (d *deparseCtx) subContext() *deparseCtx {
	return &deparseCtx{
		catalog:            d.catalog,
		buf:                d.buf,
		indentLevel:        d.indentLevel,
		prettyIndent:       d.prettyIndent,
		prettyParen:        d.prettyParen,
		hasParentNamespace: d.hasParentNamespace,
		wrapColumn:         d.wrapColumn,
		colNamesVisible:    d.colNamesVisible,
		fn:                 d.fn,
		parentCtx:          d, // link to parent for outer Var resolution
	}
}

// subContextBuf creates a child deparse context writing to a different buffer.
func (d *deparseCtx) subContextBuf(buf *bytes.Buffer) *deparseCtx {
	if d.query != nil {
		d.ensureRTERefNames(d.query)
	}
	return &deparseCtx{
		catalog:            d.catalog,
		buf:                buf,
		indentLevel:        d.indentLevel,
		prettyIndent:       d.prettyIndent,
		prettyParen:        d.prettyParen,
		hasParentNamespace: d.hasParentNamespace,
		wrapColumn:         d.wrapColumn,
		colNamesVisible:    d.colNamesVisible,
		fn:                 d.fn,
		query:              d.query,
		resultNames:        d.resultNames,
		parentCtx:          d.parentCtx,
		setOpLevels:        d.setOpLevels,
		aboveSetOps:        d.aboveSetOps,
		rteRefNamesQuery:   d.rteRefNamesQuery,
		rteRefNames:        d.rteRefNames,
		usedRefNames:       d.usedRefNames,
	}
}

// armContext creates the context of an arm of the set operation d deparses.
func (d *deparseCtx) armContext() *deparseCtx {
	arm := d.subContext()
	arm.hasParentNamespace, arm.resultNames = true, d.resultNames
	arm.setOpLevels, arm.aboveSetOps = 1, d.parentCtx
	if d.setOpLevels > 0 {
		arm.setOpLevels, arm.aboveSetOps = d.setOpLevels+1, d.aboveSetOps
	}
	return arm
}

// --- Name generation helpers ---

// generateRelationName generates the table name for deparse.
//
// pg: src/backend/utils/adt/ruleutils.c — generate_relation_name
func (d *deparseCtx) generateRelationName(rte *RangeTableEntry) string {
	schemaName := rte.SchemaName
	relName := rte.RelName
	if d.catalog != nil && rte.RelOID != 0 {
		if rel := d.catalog.rteRelation(rte); rel != nil {
			relName = rel.Name
			if d.catalog.systemRelations().byName[[2]string{"pg_catalog", relName}] != nil {
				// Every search path has pg_catalog, so a bare name may be its own.
				if found, err := d.catalog.readRelation("", relName); err == nil && found.OID == rel.OID {
					return quoteIdentifier(relName)
				}
				return quoteIdentifier(rel.Schema.Name) + "." + quoteIdentifier(relName)
			}
			if rel.Schema != nil {
				isUnqualifiedTemp := rel.Persistence == 't' && isTempSchemaName(rel.Schema.Name) && schemaName == ""
				if !isUnqualifiedTemp && (schemaName != "" || rel.Schema.Name != "public") {
					schemaName = rel.Schema.Name
				}
			}
		}
	}
	if schemaName != "" && schemaName != "public" {
		return quoteIdentifier(schemaName) + "." + quoteIdentifier(relName)
	}
	return quoteIdentifier(relName)
}

// generateFuncName generates a function name for deparse, qualifying a user
// function the search path does not find first by its name.
//
// pg: src/backend/utils/adt/ruleutils.c — generate_function_name
func (d *deparseCtx) generateFuncName(oid uint32, name string) string {
	up := d.catalog.userProcs[oid]
	if up == nil {
		return quoteIdentifier(name)
	}
	if up.Schema != nil && !d.catalog.functionNameIsVisible(up) {
		return quoteIdentifier(up.Schema.Name) + "." + quoteIdentifier(up.Name)
	}
	return quoteIdentifier(up.Name)
}

// functionNameIsVisible reports whether up's schema is the first in the search
// path to hold a function of its name. It ignores argument types, so it can
// qualify a name the server would leave bare, never the reverse.
//
// pg: src/backend/catalog/namespace.c — FunctionIsVisibleExt
func (c *Catalog) functionNameIsVisible(up *UserProc) bool {
	for _, nsOID := range c.searchPathWithCatalog() {
		if nsOID == up.Schema.OID {
			return true
		}
		for _, p := range c.procByName[up.Name] {
			if c.procNamespace(p.OID) == nsOID {
				return false
			}
		}
	}
	return false
}

func (c *Catalog) procNamespace(oid uint32) uint32 {
	if up := c.userProcs[oid]; up != nil && up.Schema != nil {
		return up.Schema.OID
	}
	return PGCatalogNamespace
}

// operatorName is an operator's name in a definition, with its schema when
// the search path does not reach it. name is used when oid is not known.
//
// pg: src/backend/utils/adt/ruleutils.c — generate_operator_name
func (d *deparseCtx) operatorName(oid uint32, name string) string {
	op := d.catalog.operByOID[oid]
	if op == nil {
		return name
	}
	if ns := d.catalog.operatorSchemas[oid]; oid >= FirstNormalObjectId && !slices.Contains(d.catalog.routineSearchPathWithCatalog(), ns) {
		return "OPERATOR(" + quoteIdentifier(d.catalog.operatorSchema(oid)) + "." + op.Name + ")"
	}
	return op.Name
}

// typeText is the name of a type in a definition, where CHARACTER would mean
// character(1), so a bpchar of no given length is written as that.
//
// pg: src/backend/utils/adt/format_type.c — format_type_with_typemod
func (d *deparseCtx) typeText(typ uint32, typmod int32) string {
	if typ == BPCHAROID && typmod < 0 {
		return "bpchar"
	}
	return d.catalog.formatType(typ, typmod)
}

// formatType returns the SQL-standard type name for a type OID.
//
// pg: src/backend/utils/adt/format_type.c — format_type_with_typemod
func (c *Catalog) formatType(typeOID uint32, typmod int32) string {
	switch typeOID {
	case BOOLOID:
		return "boolean"
	case INT2OID:
		return "smallint"
	case INT4OID:
		return "integer"
	case INT8OID:
		return "bigint"
	case FLOAT4OID:
		return "real"
	case FLOAT8OID:
		return "double precision"
	case NUMERICOID:
		if typmod >= 0 {
			precision := ((typmod - 4) >> 16) & 0xFFFF
			scale := (typmod - 4) & 0xFFFF
			if scale > 0 {
				return fmt.Sprintf("numeric(%d,%d)", precision, scale)
			}
			return fmt.Sprintf("numeric(%d)", precision)
		}
		return "numeric"
	case TEXTOID:
		return "text"
	case VARCHAROID:
		if typmod >= 0 {
			return fmt.Sprintf("character varying(%d)", typmod-4)
		}
		return "character varying"
	case BPCHAROID:
		if typmod >= 0 {
			return fmt.Sprintf("character(%d)", typmod-4)
		}
		return "character"
	case DATEOID:
		return "date"
	case TIMEOID:
		return "time" + datetimeTypmodOut(typmod) + " without time zone"
	case TIMETZOID:
		return "time" + datetimeTypmodOut(typmod) + " with time zone"
	case TIMESTAMPOID:
		return "timestamp" + datetimeTypmodOut(typmod) + " without time zone"
	case TIMESTAMPTZOID:
		return "timestamp" + datetimeTypmodOut(typmod) + " with time zone"
	case INTERVALOID:
		return "interval" + intervalTypmodOut(typmod)
	case BYTEAOID:
		return "bytea"
	case UUIDOID:
		return "uuid"
	case JSONOID:
		return "json"
	case JSONBOID:
		return "jsonb"
	case XMLOID:
		return "xml"
	case INETOID:
		return "inet"
	case CIDROID:
		return "cidr"
	case MACADDROID:
		return "macaddr"
	case MONEYOID:
		return "money"
	case BITOID:
		if typmod >= 0 {
			return fmt.Sprintf("bit(%d)", typmod)
		}
		return "bit"
	case VARBITOID:
		if typmod >= 0 {
			return fmt.Sprintf("bit varying(%d)", typmod)
		}
		return "bit varying"
	case UNKNOWNOID:
		return "unknown"
	case NAMEOID:
		return "name"
	case OIDOID:
		return "oid"
	case REGCLASSOID:
		return "regclass"
	case REGTYPEOID:
		return "regtype"
	case TSVECTOROID:
		return "tsvector"
	case TSQUERYOID:
		return "tsquery"
	}

	// For array types, check elem type.
	if t := c.typeByOID[typeOID]; t != nil {
		if t.Category == 'A' && t.Elem != 0 {
			return c.formatType(t.Elem, -1) + "[]"
		}
		// pg: format_type_with_typemod — schema-qualify if not visible, and
		// quote the name as quote_qualified_identifier does: "MyType",
		// "user", and "char", which unquoted is character(1).
		if !c.TypeIsVisible(typeOID) {
			for _, s := range c.schemaByName {
				if s.OID == t.Namespace {
					return quoteIdentifier(s.Name) + "." + quoteIdentifier(t.TypeName)
				}
			}
		}
		return quoteIdentifier(t.TypeName)
	}

	return fmt.Sprintf("oid(%d)", typeOID)
}

// datetimeTypmodOut is a time or timestamp typmod's precision.
//
// pg: src/backend/utils/adt/timestamp.c — anytimestamp_typmodout
func datetimeTypmodOut(typmod int32) string {
	if typmod < 0 {
		return ""
	}
	return fmt.Sprintf("(%d)", typmod)
}

// intervalTypmodOut is an interval typmod's fields and precision.
//
// pg: src/backend/utils/adt/timestamp.c — intervaltypmodout
func intervalTypmodOut(typmod int32) string {
	if typmod < 0 {
		return ""
	}
	fields := ""
	switch typmod >> 16 & 0x7FFF {
	case nodes.INTERVAL_MASK_YEAR:
		fields = " year"
	case nodes.INTERVAL_MASK_MONTH:
		fields = " month"
	case nodes.INTERVAL_MASK_DAY:
		fields = " day"
	case nodes.INTERVAL_MASK_HOUR:
		fields = " hour"
	case nodes.INTERVAL_MASK_MINUTE:
		fields = " minute"
	case nodes.INTERVAL_MASK_SECOND:
		fields = " second"
	case nodes.INTERVAL_MASK_YEAR | nodes.INTERVAL_MASK_MONTH:
		fields = " year to month"
	case nodes.INTERVAL_MASK_DAY | nodes.INTERVAL_MASK_HOUR:
		fields = " day to hour"
	case nodes.INTERVAL_MASK_DAY | nodes.INTERVAL_MASK_HOUR | nodes.INTERVAL_MASK_MINUTE:
		fields = " day to minute"
	case nodes.INTERVAL_MASK_DAY | nodes.INTERVAL_MASK_HOUR | nodes.INTERVAL_MASK_MINUTE | nodes.INTERVAL_MASK_SECOND:
		fields = " day to second"
	case nodes.INTERVAL_MASK_HOUR | nodes.INTERVAL_MASK_MINUTE:
		fields = " hour to minute"
	case nodes.INTERVAL_MASK_HOUR | nodes.INTERVAL_MASK_MINUTE | nodes.INTERVAL_MASK_SECOND:
		fields = " hour to second"
	case nodes.INTERVAL_MASK_MINUTE | nodes.INTERVAL_MASK_SECOND:
		fields = " minute to second"
	}
	if precision := typmod & 0xFFFF; precision != intervalFullPrecision {
		return fmt.Sprintf("%s(%d)", fields, precision)
	}
	return fields
}

// appendContextKeyword appends a keyword with proper indentation.
//
// pg: src/backend/utils/adt/ruleutils.c — appendContextKeyword
func (d *deparseCtx) appendContextKeyword(str string, indentBefore, indentAfter, indentPlus int) {
	if d.prettyIndent {
		d.indentLevel += indentBefore
		trimBufTrailingSpaces(d.buf)
		d.buf.WriteByte('\n')
		// Past the limit each level indents less, and the whole wraps around,
		// so a deeply nested definition does not grow quadratically.
		const limit = 40
		indent := max(d.indentLevel, 0)
		if indent >= limit {
			indent = (limit + (indent-limit)/(prettyIndentStd/2)) % limit
		}
		d.buf.WriteString(strings.Repeat(" ", indent+indentPlus))
		d.buf.WriteString(str)
		d.indentLevel = max(d.indentLevel+indentAfter, 0)
		return
	}
	d.buf.WriteString(str)
}

// trimBufTrailingSpaces removes trailing space characters from buf, in place:
// rewriting the whole text to drop them, as a strings.Builder must, made a
// definition take time quadratic in its line count, since a pretty-printed
// definition trims before every line break.
//
// pg: src/backend/utils/adt/ruleutils.c — removeStringInfoSpaces
func trimBufTrailingSpaces(buf *bytes.Buffer) {
	b := buf.Bytes()
	n := len(b)
	for n > 0 && b[n-1] == ' ' {
		n--
	}
	buf.Truncate(n)
}

// quoteIdentifier quotes an identifier unless it starts with a lowercase
// ASCII letter or an underscore, holds only those and digits, and is no
// keyword but an unreserved one. The keyword categories are the parser's
// table, which TestKeywordsMatchKwlist holds to kwlist.h, so a keyword a
// release reserves (SYSTEM_USER in 16) is quoted as the server quotes it.
// An empty name stays empty.
//
// pg: src/backend/utils/adt/ruleutils.c — quote_identifier
func quoteIdentifier(name string) string {
	if name == "" {
		return name
	}
	if needsQuoting(name) {
		return "\"" + strings.ReplaceAll(name, "\"", "\"\"") + "\""
	}
	return name
}

// needsQuoting reports whether quote_identifier quotes name.
func needsQuoting(name string) bool {
	if name == "" || !(name[0] >= 'a' && name[0] <= 'z' || name[0] == '_') {
		return true
	}
	for i := 1; i < len(name); i++ {
		if c := name[i]; !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return true
		}
	}
	kw := pgparser.LookupKeyword(name)
	return kw != nil && kw.Category != pgparser.UnreservedKeyword
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

// getTableFunc deparses an XMLTABLE(...) FROM clause item.
//
// pg: src/backend/utils/adt/ruleutils.c — get_tablefunc
func (d *deparseCtx) getTableFunc(tf *TableFuncQ) {
	d.buf.WriteString("XMLTABLE(")
	if tf == nil {
		d.buf.WriteByte(')')
		return
	}
	if len(tf.Namespaces) > 0 {
		d.buf.WriteString("XMLNAMESPACES(")
		for i, ns := range tf.Namespaces {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			if ns.Name == "" {
				d.buf.WriteString("DEFAULT ")
				d.getRuleExpr(ns.Expr, true)
			} else {
				d.getRuleExpr(ns.Expr, true)
				d.buf.WriteString(" AS ")
				d.buf.WriteString(quoteIdentifier(ns.Name))
			}
		}
		d.buf.WriteString("), ")
	}
	parens := func(expr AnalyzedExpr) {
		d.buf.WriteByte('(')
		d.getRuleExpr(expr, true)
		d.buf.WriteByte(')')
	}
	parens(tf.RowExpr)
	d.buf.WriteString(" PASSING ")
	parens(tf.DocExpr)
	if len(tf.Columns) > 0 {
		d.buf.WriteString(" COLUMNS ")
		for i, col := range tf.Columns {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.buf.WriteString(quoteIdentifier(col.Name))
			if col.ForOrdinality {
				d.buf.WriteString(" FOR ORDINALITY")
				continue
			}
			d.buf.WriteByte(' ')
			d.buf.WriteString(d.typeText(col.TypeOID, col.TypeMod))
			if col.DefaultExpr != nil {
				d.buf.WriteString(" DEFAULT ")
				parens(col.DefaultExpr)
			}
			if col.ColExpr != nil {
				d.buf.WriteString(" PATH ")
				parens(col.ColExpr)
			}
			if col.IsNotNull {
				d.buf.WriteString(" NOT NULL")
			}
		}
	}
	d.buf.WriteByte(')')
}

// --- JSON Expression deparse methods ---

// getJsonConstructorExpr deparses JSON_OBJECT(...), JSON_ARRAY(...),
// JSON_ARRAY(subquery), JSON_ARRAYAGG(...), JSON_OBJECTAGG(...), etc.
//
// pg: src/backend/utils/adt/ruleutils.c — JsonConstructorExpr case
func (d *deparseCtx) getJsonConstructorExpr(j *JsonConstructorExprQ) {
	writeAggSuffix := func() {
		if j.AggFilter != nil {
			d.buf.WriteString(" FILTER (WHERE ")
			d.getRuleExpr(j.AggFilter, false)
			d.buf.WriteByte(')')
		}
		if j.HasOver {
			d.buf.WriteString(" OVER ")
			if d.query != nil && int(j.WinRef) < len(d.query.WindowClause) {
				wc := d.query.WindowClause[j.WinRef]
				if wc.Name != "" {
					d.buf.WriteString(quoteIdentifier(wc.Name))
					return
				}
			}
			d.buf.WriteByte('(')
			if d.query != nil && int(j.WinRef) < len(d.query.WindowClause) {
				d.getWindowSpec(d.query.WindowClause[j.WinRef])
			}
			d.buf.WriteByte(')')
		}
	}
	pairs := j.ConstructorType == JsonConstructorObject || j.ConstructorType == JsonConstructorObjectAgg
	array := j.ConstructorType == JsonConstructorArray || j.ConstructorType == JsonConstructorArrayAgg
	switch j.ConstructorType {
	case JsonConstructorObject:
		d.buf.WriteString("JSON_OBJECT(")
	case JsonConstructorArray:
		d.buf.WriteString("JSON_ARRAY(")
	case JsonConstructorObjectAgg:
		d.buf.WriteString("JSON_OBJECTAGG(")
	case JsonConstructorArrayAgg:
		d.buf.WriteString("JSON_ARRAYAGG(")
	case JsonConstructorScalar:
		d.buf.WriteString("JSON_SCALAR(")
	case JsonConstructorParse:
		d.buf.WriteString("JSON(")
	case JsonConstructorSerialize:
		d.buf.WriteString("JSON_SERIALIZE(")
	}
	for i, arg := range j.Args {
		switch {
		case pairs && i%2 == 1:
			d.buf.WriteString(" : ")
		case i > 0:
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(arg, true)
	}
	if len(j.AggOrder) > 0 {
		d.buf.WriteString(" ORDER BY ")
		d.getAggOrderBy(j.AggOrder)
	}
	// pg: get_json_constructor_options
	switch {
	case pairs && j.AbsentOnNull:
		d.buf.WriteString(" ABSENT ON NULL")
	case array && !j.AbsentOnNull && len(j.Args) > 0:
		d.buf.WriteString(" NULL ON NULL")
	}
	if j.UniqueKeys {
		d.buf.WriteString(" WITH UNIQUE KEYS")
	}
	if j.ConstructorType != JsonConstructorParse && j.ConstructorType != JsonConstructorScalar {
		d.buf.WriteString(" RETURNING ")
		d.buf.WriteString(d.typeText(j.ResultType, j.ResultTypeMod))
	}
	d.buf.WriteByte(')')
	if j.ConstructorType == JsonConstructorArrayAgg || j.ConstructorType == JsonConstructorObjectAgg {
		writeAggSuffix()
	}
}

// getJsonExpr deparses JSON_VALUE(...), JSON_QUERY(...), JSON_EXISTS(...).
//
// pg: src/backend/utils/adt/ruleutils.c — JsonExpr case
func (d *deparseCtx) getJsonExpr(j *JsonExprQ) {
	switch j.Op {
	case JsonExprQuery:
		d.buf.WriteString("JSON_QUERY(")
	case JsonExprExists:
		d.buf.WriteString("JSON_EXISTS(")
	default:
		d.buf.WriteString("JSON_VALUE(")
	}
	d.getRuleExpr(j.Expr, true)
	d.buf.WriteString(", ")
	d.getJsonPath(j.Path)
	if len(j.Passing) > 0 {
		d.buf.WriteString(" PASSING ")
		for i, arg := range j.Passing {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(arg, true)
			d.buf.WriteString(" AS ")
			d.buf.WriteString(quoteIdentifier(j.PassingNames[i]))
		}
	}
	if j.Op != JsonExprExists {
		d.buf.WriteString(" RETURNING ")
		d.buf.WriteString(d.typeText(j.ResultType, j.ResultTypMod))
	}
	d.getJsonExprOptions(j)
	d.buf.WriteByte(')')
}

// pg: src/backend/utils/adt/ruleutils.c — get_json_path_spec
func (d *deparseCtx) getJsonPath(path AnalyzedExpr) {
	if c, ok := path.(*ConstExpr); ok && !c.IsNull {
		d.getConstExpr(c, -1)
		return
	}
	d.getRuleExpr(path, true)
}

// getJsonExprOptions deparses the wrapper, quotes and ON EMPTY and ON ERROR
// behaviors, leaving out a behavior that is the default.
//
// pg: src/backend/utils/adt/ruleutils.c — get_json_expr_options, get_json_behavior
func (d *deparseCtx) getJsonExprOptions(j *JsonExprQ) {
	if j.Op == JsonExprQuery {
		switch nodes.JsonWrapper(j.Wrapper) {
		case nodes.JSW_CONDITIONAL:
			d.buf.WriteString(" WITH CONDITIONAL WRAPPER")
		case nodes.JSW_UNCONDITIONAL:
			d.buf.WriteString(" WITH UNCONDITIONAL WRAPPER")
		default:
			d.buf.WriteString(" WITHOUT WRAPPER")
		}
		if nodes.JsonQuotes(j.Quotes) == nodes.JS_QUOTES_OMIT {
			d.buf.WriteString(" OMIT QUOTES")
		} else {
			d.buf.WriteString(" KEEP QUOTES")
		}
	}
	byDefault := nodes.JSON_BEHAVIOR_NULL
	if j.Op == JsonExprExists {
		byDefault = nodes.JSON_BEHAVIOR_FALSE
	}
	behavior := func(b *JsonBehaviorQ, on string) {
		if b == nil || b.Type == byDefault {
			return
		}
		switch b.Type {
		case nodes.JSON_BEHAVIOR_NULL:
			d.buf.WriteString(" NULL")
		case nodes.JSON_BEHAVIOR_ERROR:
			d.buf.WriteString(" ERROR")
		case nodes.JSON_BEHAVIOR_TRUE:
			d.buf.WriteString(" TRUE")
		case nodes.JSON_BEHAVIOR_FALSE:
			d.buf.WriteString(" FALSE")
		case nodes.JSON_BEHAVIOR_UNKNOWN:
			d.buf.WriteString(" UNKNOWN")
		case nodes.JSON_BEHAVIOR_EMPTY, nodes.JSON_BEHAVIOR_EMPTY_ARRAY:
			d.buf.WriteString(" EMPTY ARRAY")
		case nodes.JSON_BEHAVIOR_EMPTY_OBJECT:
			d.buf.WriteString(" EMPTY OBJECT")
		case nodes.JSON_BEHAVIOR_DEFAULT:
			d.buf.WriteString(" DEFAULT ")
			d.getRuleExpr(b.Expr, false)
		}
		d.buf.WriteString(" ON ")
		d.buf.WriteString(on)
	}
	behavior(j.OnEmpty, "EMPTY")
	behavior(j.OnError, "ERROR")
}

// getJsonTable deparses a JSON_TABLE(...) FROM clause item.
//
// pg: src/backend/utils/adt/ruleutils.c — get_json_table
func (d *deparseCtx) getJsonTable(tf *TableFuncQ) {
	doc := tf.DocExpr.(*JsonExprQ)
	d.buf.WriteString("JSON_TABLE(")
	d.indentLevel += prettyIndentVar
	d.appendContextKeyword("", 0, 0, 0)
	d.getRuleExpr(doc.Expr, true)
	d.buf.WriteString(", ")
	d.getJsonPath(doc.Path)
	d.buf.WriteString(" AS ")
	d.buf.WriteString(quoteIdentifier(tf.Json.PathName))
	if len(doc.Passing) > 0 {
		d.buf.WriteByte(' ')
		d.appendContextKeyword("PASSING ", 0, 0, 0)
		d.indentLevel += prettyIndentVar
		for i, arg := range doc.Passing {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.appendContextKeyword("", 0, 0, 0)
			d.getRuleExpr(arg, false)
			d.buf.WriteString(" AS ")
			d.buf.WriteString(quoteIdentifier(doc.PassingNames[i]))
		}
		d.indentLevel -= prettyIndentVar
	}
	d.getJsonTableColumns(tf, tf.Json)
	if doc.OnError != nil && doc.OnError.Type == nodes.JSON_BEHAVIOR_ERROR {
		d.buf.WriteString(" ERROR ON ERROR")
	}
	d.indentLevel -= prettyIndentVar
	d.appendContextKeyword(")", 0, 0, 0)
}

// pg: src/backend/utils/adt/ruleutils.c — get_json_table_columns, get_json_table_nested_columns
func (d *deparseCtx) getJsonTableColumns(tf *TableFuncQ, level *JsonTableLevelQ) {
	d.buf.WriteByte(' ')
	d.appendContextKeyword("COLUMNS (", 0, 0, 0)
	d.indentLevel += prettyIndentVar
	sep := ""
	for _, i := range level.Columns {
		col := tf.Columns[i]
		d.buf.WriteString(sep)
		sep = ", "
		d.appendContextKeyword("", 0, 0, 0)
		d.buf.WriteString(quoteIdentifier(col.Name))
		if col.ForOrdinality {
			d.buf.WriteString(" FOR ORDINALITY")
			continue
		}
		d.buf.WriteByte(' ')
		d.buf.WriteString(d.typeText(col.TypeOID, col.TypeMod))
		expr := col.ColExpr.(*JsonExprQ)
		if t := d.catalog.typeByOID[d.catalog.getBaseType(col.TypeOID)]; expr.Op == JsonExprQuery && t != nil && t.Category == 'S' {
			d.buf.WriteString(" FORMAT JSON")
		}
		if expr.Op == JsonExprExists {
			d.buf.WriteString(" EXISTS")
		}
		d.buf.WriteString(" PATH ")
		d.getJsonPath(expr.Path)
		d.getJsonExprOptions(expr)
	}
	for _, sub := range level.Nested {
		d.buf.WriteString(sep)
		sep = ", "
		d.appendContextKeyword("", 0, 0, 0)
		d.buf.WriteString("NESTED PATH ")
		d.getConstExpr(&ConstExpr{TypeOID: JSONPATHOID, TypeMod: -1, Value: sub.Path}, -1)
		d.buf.WriteString(" AS ")
		d.buf.WriteString(quoteIdentifier(sub.PathName))
		d.getJsonTableColumns(tf, sub)
	}
	d.indentLevel -= prettyIndentVar
	d.appendContextKeyword(")", 0, 0, 0)
}

// getJsonIsPredicate deparses expr IS [NOT] JSON [OBJECT|ARRAY|SCALAR].
//
// pg: src/backend/utils/adt/ruleutils.c — JsonIsPredicate case
func (d *deparseCtx) getJsonIsPredicate(j *JsonIsPredicateExpr) {
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}
	if j.Expr != nil {
		d.getRuleExprParen(j.Expr, true, j)
	}
	if j.IsNot {
		d.buf.WriteString(" IS NOT JSON")
	} else {
		d.buf.WriteString(" IS JSON")
	}
	switch j.ItemType {
	case 1: // OBJECT
		d.buf.WriteString(" OBJECT")
	case 2: // ARRAY
		d.buf.WriteString(" ARRAY")
	case 3: // SCALAR
		d.buf.WriteString(" SCALAR")
	}
	if j.UniqueKeys {
		d.buf.WriteString(" WITH UNIQUE KEYS")
	}
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// getLockingClause deparses a FOR UPDATE/SHARE clause.
//
// pg: src/backend/utils/adt/ruleutils.c — get_select_query_def (locking part)
func (d *deparseCtx) getLockingClause(lc *LockingClauseQ) {
	switch lc.Strength {
	case LockForUpdate:
		d.appendContextKeyword(" FOR UPDATE", -prettyIndentStd, prettyIndentStd, 0)
	case LockForNoKeyUpdate:
		d.appendContextKeyword(" FOR NO KEY UPDATE", -prettyIndentStd, prettyIndentStd, 0)
	case LockForShare:
		d.appendContextKeyword(" FOR SHARE", -prettyIndentStd, prettyIndentStd, 0)
	case LockForKeyShare:
		d.appendContextKeyword(" FOR KEY SHARE", -prettyIndentStd, prettyIndentStd, 0)
	default:
		return
	}
	d.buf.WriteString(" OF " + quoteIdentifier(d.rteRefName(d.query, d.query.RangeTable[lc.RTIndex])))
	switch lc.WaitPolicy {
	case LockWaitError:
		d.buf.WriteString(" NOWAIT")
	case LockWaitSkip:
		d.buf.WriteString(" SKIP LOCKED")
	}
}

// simpleQuoteLiteral writes a single-quoted literal string.
func simpleQuoteLiteral(buf *bytes.Buffer, val string) {
	buf.WriteByte('\'')
	for _, c := range val {
		if c == '\'' {
			buf.WriteString("''")
		} else {
			buf.WriteRune(c)
		}
	}
	buf.WriteByte('\'')
}
