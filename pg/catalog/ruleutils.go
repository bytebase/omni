package catalog

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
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
	hasParentNamespace bool // true when inside a subquery/setop (affects varprefix)
	wrapColumn         int  // line-wrap threshold: 0=always wrap, -1=never wrap
	colNamesVisible    bool // true for views (always show AS for non-Var)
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
	d.getSelectQueryDef(query)
}

// getSelectQueryDef deparses a SELECT query.
//
// pg: src/backend/utils/adt/ruleutils.c — get_select_query_def
func (d *deparseCtx) getSelectQueryDef(query *Query) {
	if query.SetOp != SetOpNone {
		d.getSetOpQuery(query)
		return
	}
	d.getBasicSelectQuery(query)
}

// getBasicSelectQuery deparses a simple SELECT ... FROM ... WHERE ... query.
//
// pg: src/backend/utils/adt/ruleutils.c — get_basic_select_query
func (d *deparseCtx) getBasicSelectQuery(query *Query) {
	savedQuery := d.query
	d.query = query

	// WITH clause (CTEs).
	if len(query.CTEList) > 0 {
		d.getWithClause(query)
	}

	if d.prettyIndent {
		d.indentLevel += prettyIndentStd
		d.buf.WriteByte(' ')
	}

	if rte := simpleValuesRTE(query); rte != nil {
		d.getValuesDef(rte.ValuesLists)
		d.getSelectTail(query)
		if d.prettyIndent {
			d.indentLevel -= prettyIndentStd
		}
		d.query = savedQuery
		return
	}

	d.buf.WriteString("SELECT")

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
	if query.JoinTree != nil && len(query.JoinTree.FromList) > 0 {
		d.getFromClause(query)
	}

	// WHERE clause.
	if query.JoinTree != nil && query.JoinTree.Quals != nil {
		d.appendContextKeyword(" WHERE ", -prettyIndentStd, prettyIndentStd, 1)
		d.getRuleExpr(query.JoinTree.Quals, false)
	}

	// GROUP BY.
	if len(query.GroupingSets) > 0 {
		d.appendContextKeyword(" GROUP BY ", -prettyIndentStd, prettyIndentStd, 1)
		for i, gs := range query.GroupingSets {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getGroupingSet(gs, query.TargetList)
		}
	} else if len(query.GroupClause) > 0 {
		d.appendContextKeyword(" GROUP BY ", -prettyIndentStd, prettyIndentStd, 1)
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

	d.getSelectTail(query)

	if d.prettyIndent {
		d.indentLevel -= prettyIndentStd
	}

	d.query = savedQuery
}

// getSelectTail deparses a query's ORDER BY, OFFSET, LIMIT and locking
// clauses.
//
// pg: src/backend/utils/adt/ruleutils.c — get_select_query_def
func (d *deparseCtx) getSelectTail(query *Query) {
	// ORDER BY.
	//
	// pg: src/backend/utils/adt/ruleutils.c — get_rule_orderby
	if len(query.SortClause) > 0 {
		d.appendContextKeyword(" ORDER BY ", -prettyIndentStd, prettyIndentStd, 1)
		for i, srt := range query.SortClause {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getSortGroupClause(srt, query.TargetList, false)
			// Emit direction and nulls.
			if srt.Descending {
				d.buf.WriteString(" DESC")
				// DESC defaults to NULLS FIRST, so only show NULLS LAST.
				if !srt.NullsFirst {
					d.buf.WriteString(" NULLS LAST")
				}
			} else {
				// ASC is default, so only show NULLS FIRST.
				if srt.NullsFirst {
					d.buf.WriteString(" NULLS FIRST")
				}
			}
		}
	}

	// OFFSET (PG outputs OFFSET before LIMIT).
	if query.LimitOffset != nil {
		d.appendContextKeyword(" OFFSET ", -prettyIndentStd, prettyIndentStd, 0)
		d.getRuleExpr(query.LimitOffset, false)
	}

	// LIMIT.
	if query.LimitCount != nil {
		d.appendContextKeyword(" LIMIT ", -prettyIndentStd, prettyIndentStd, 0)
		d.getRuleExpr(query.LimitCount, false)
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
	savedQuery := d.query
	d.query = query

	// Left branch.
	// pg: get_setop_query — only wrap LHS in parens when the left child is a
	// different set operation (e.g., UNION inside EXCEPT). Same op+all left-associates naturally.
	needParens := false
	if query.LArg != nil && query.LArg.SetOp != SetOpNone {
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
		subCtx.getSelectQueryDef(query.LArg)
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
	needParens = query.RArg != nil && query.RArg.SetOp != SetOpNone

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
		subCtx.getSelectQueryDef(query.RArg)
		d.indentLevel = subCtx.indentLevel
	}

	if d.prettyIndent {
		d.indentLevel -= subindent
	}
	if needParens {
		d.appendContextKeyword(")", 0, 0, 0)
	}

	d.query = savedQuery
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
		colname := te.ResName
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

// getFromClause deparses the FROM clause.
//
// pg: src/backend/utils/adt/ruleutils.c — get_from_clause
func (d *deparseCtx) getFromClause(query *Query) {
	if query.JoinTree == nil || len(query.JoinTree.FromList) == 0 {
		return
	}

	first := true
	for _, jn := range query.JoinTree.FromList {
		if first {
			d.appendContextKeyword(" FROM ", -prettyIndentStd, prettyIndentStd, 2)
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

// relationColumnsRenamed reports whether a table's alias renamed any of its
// columns, which is when PostgreSQL prints the alias column list of a table.
//
// pg: src/backend/utils/adt/ruleutils.c — set_relation_column_names (printaliases)
func (d *deparseCtx) relationColumnsRenamed(rte *RangeTableEntry) bool {
	if rte.aliasColumns == 0 {
		return false
	}
	rel := d.catalog.relationByOID[rte.RelOID]
	if rel == nil {
		return true
	}
	for i, name := range rte.ColNames[:rte.aliasColumns] {
		if i >= len(rel.Columns) || rel.Columns[i].Name != name {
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
			return uniqueColumnAliases(rte.ColNames)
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

// ensureRTERefNames computes and caches the unique deparse reference name for
// every RTE in query together with the union of reserved names across this
// scope and all enclosing scopes, avoiding repeated ancestor recomputation.
//
// pg: src/backend/utils/adt/ruleutils.c — set_rtable_names
func (d *deparseCtx) ensureRTERefNames(query *Query) (map[*RangeTableEntry]string, map[string]bool) {
	if query == nil {
		return nil, nil
	}
	if d.rteRefNamesQuery == query {
		return d.rteRefNames, d.usedRefNames
	}
	var parentUsed map[string]bool
	for p := d.parentCtx; p != nil; p = p.parentCtx {
		if p.query != nil {
			_, parentUsed = p.ensureRTERefNames(p.query)
			break
		}
	}
	if len(query.RangeTable) == 0 {
		d.rteRefNamesQuery = query
		d.rteRefNames = nil
		d.usedRefNames = parentUsed
		return nil, parentUsed
	}
	used := make(map[string]bool, len(parentUsed)+len(query.RangeTable))
	for name := range parentUsed {
		used[name] = true
	}
	names := make(map[*RangeTableEntry]string, len(query.RangeTable))
	// Reserve all explicit aliases and non-unnamed-subquery ERefs first.
	for _, other := range query.RangeTable {
		if other.Kind == RTESubquery && other.Alias == "" {
			continue
		}
		if other.Kind == RTEJoin && other.Alias == "" {
			continue
		}
		name := other.Alias
		if name == "" {
			name = other.ERef
		}
		if name != "" {
			name = clipUTF8Bytes(name, maxPGIdentifierBytes)
			names[other] = name
			used[name] = true
		}
	}
	// Assign unique generated names for unnamed subqueries in RangeTable order.
	for _, other := range query.RangeTable {
		if other.Kind != RTESubquery || other.Alias != "" {
			continue
		}
		base := other.ERef
		if base == "" {
			base = "unnamed_subquery"
		}
		name := clipUTF8Bytes(base, maxPGIdentifierBytes)
		if used[name] {
			for n := 1; ; n++ {
				cand := appendUniqueSuffix(base, n)
				if !used[cand] {
					name = cand
					break
				}
			}
		}
		names[other] = name
		used[name] = true
	}
	d.rteRefNamesQuery = query
	d.rteRefNames = names
	d.usedRefNames = used
	return names, used
}

// rteRefName returns the unique deparse reference name for rte within query,
// disambiguating generated aliases (such as multiple unnamed subqueries)
// against explicit aliases and other generated names.
//
// pg: src/backend/utils/adt/ruleutils.c — set_rtable_names
func (d *deparseCtx) rteRefName(query *Query, rte *RangeTableEntry) string {
	if query == nil || rte == nil {
		if rte != nil {
			if rte.Alias != "" {
				return rte.Alias
			}
			return rte.ERef
		}
		return ""
	}
	if rte.Alias != "" {
		return rte.Alias
	}
	if rte.Kind != RTESubquery {
		return rte.ERef
	}
	names, _ := d.ensureRTERefNames(query)
	if name, ok := names[rte]; ok {
		return name
	}
	return rte.ERef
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
			d.buf.WriteString(d.generateRelationName(rte))
			if rte.Alias != "" {
				d.buf.WriteByte(' ')
				d.buf.WriteString(quoteIdentifier(rte.Alias))
				if d.relationColumnsRenamed(rte) {
					d.writeColumnAliasList(rte.ColNames)
				}
			}
			if rte.Tablesample != nil {
				d.getTablesample(rte.Tablesample)
			}
		case RTESubquery:
			d.buf.WriteByte('(')
			subCtx := d.subContext()
			subCtx.hasParentNamespace = true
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
			if rte.Alias != "" && (rte.Alias != rte.CTEName || rte.aliasColumns > 0) {
				d.buf.WriteByte(' ')
				d.buf.WriteString(quoteIdentifier(rte.Alias))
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
			if single {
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
			refname := rte.Alias
			if refname == "" {
				refname = rte.ERef
			}
			if refname != "" {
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
			d.getTableFunc(rte.TableFunc)
			if rte.Alias != "" {
				d.buf.WriteByte(' ')
				d.buf.WriteString(quoteIdentifier(rte.Alias))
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
			d.buf.WriteString(quoteIdentifier(joinRTE.Alias))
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
		d.buf.WriteString(d.catalog.formatType(typ, def.typmods[i]))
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
	case *ArrayCoerceExprQ:
		d.getArrayCoerceExpr(v, showImplicit)
	case *CaseTestExprQ:
		// pg: CaseTestExpr is not emitted directly by ruleutils
		// It's an internal placeholder; nothing to output.
	case *CoerceToDomainExpr:
		// pg: CoerceToDomain — deparse the inner arg (domain coercion is implicit)
		d.getRuleExpr(v.Arg, showImplicit)
	case *RowCompareExprQ:
		d.getRowCompareExpr(v)
	case *ParamExpr:
		fmt.Fprintf(d.buf, "$%d", v.ParamNum)
	case *SetToDefaultExpr:
		d.buf.WriteString("DEFAULT")
	case *NextValueExprQ:
		// pg: deparse as nextval('seqname'::regclass)
		fmt.Fprintf(d.buf, "nextval('%s'::regclass)", v.SeqName)
	case *ConvertRowtypeExprQ:
		// pg: ConvertRowtypeExpr — deparse the inner arg (conversion is implicit)
		d.getRuleExpr(v.Arg, showImplicit)
	case *FieldStoreExprQ:
		d.getFieldStore(v)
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
	case *SubPlanExpr:
		d.buf.WriteString("/* SubPlan */")
	case *AlternativeSubPlanExpr:
		d.buf.WriteString("/* AlternativeSubPlan */")
	case *MergeSupportFuncExpr:
		d.buf.WriteString("merge_action()")
	case *InferenceElemExpr:
		d.getRuleExpr(v.Expr, showImplicit)
	case *PartitionBoundSpecExpr:
		d.getPartitionBoundSpec(v)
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
					d.buf.WriteString(d.catalog.formatType(v.TypeOID, v.TypeMod))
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
		if v.LevelsUp > 0 || d.hasParentNamespace || len(d.query.RangeTable) != 1 {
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
	case colIdx >= 0 && rte.Kind == RTERelation && hiddenColumn(d.catalog.relationByOID[rte.RelOID], colIdx):
		// A hidden column, which only its name reaches.
		colName = d.catalog.relationByOID[rte.RelOID].Columns[colIdx].Name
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

	// For outer references, always use prefix.
	// For local references: pg: varprefix = (parentnamespace != NIL || list_length(query->rtable) != 1)
	needPrefix := v.LevelsUp > 0 || d.hasParentNamespace || len(d.query.RangeTable) != 1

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
			d.buf.WriteString(d.catalog.formatType(c.TypeOID, c.TypeMod))
		}
		return
	}

	// pg: regclassout — strip schema prefix when relation is visible
	constValue := c.Value
	if c.TypeOID == REGCLASSOID && constValue != "" {
		constValue = d.catalog.regclassout(constValue)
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
			d.buf.WriteString(d.catalog.formatType(c.TypeOID, c.TypeMod))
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

	// AT TIME ZONE — PG deparses timezone() calls with special syntax.
	// Note reversed argument order: timezone(zone, ts) → (ts AT TIME ZONE zone).
	//
	// pg: src/backend/utils/adt/ruleutils.c — get_func_expr (timezone cases)
	switch f.FuncOID {
	case 1026, 1159, 2037, 2038, 2069, 2070:
		// 2-arg timezone: (arg2 AT TIME ZONE arg1)
		if len(f.Args) == 2 {
			d.buf.WriteByte('(')
			d.getRuleExprParen(f.Args[1], false, f)
			d.buf.WriteString(" AT TIME ZONE ")
			d.getRuleExprParen(f.Args[0], false, f)
			d.buf.WriteByte(')')
			return
		}
	case 6334, 6335, 6336:
		// 1-arg timezone: (arg1 AT LOCAL)
		if len(f.Args) == 1 {
			d.buf.WriteByte('(')
			d.getRuleExprParen(f.Args[0], false, f)
			d.buf.WriteString(" AT LOCAL)")
			return
		}
	}

	// Normal function call.
	d.buf.WriteString(d.generateFuncName(f))
	d.buf.WriteByte('(')
	for i, arg := range f.Args {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(arg, true)
	}
	d.buf.WriteByte(')')
}

// getAggExpr deparses an aggregate function call.
//
// pg: src/backend/utils/adt/ruleutils.c — get_agg_expr
func (d *deparseCtx) getAggExpr(a *AggExpr) {
	d.buf.WriteString(a.AggName)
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
		if sb.Descending {
			d.buf.WriteString(" DESC")
			// DESC defaults to NULLS FIRST, so only show NULLS LAST.
			if !sb.NullsFirst {
				d.buf.WriteString(" NULLS LAST")
			}
		} else if sb.NullsFirst {
			// ASC is default, so only show NULLS FIRST.
			d.buf.WriteString(" NULLS FIRST")
		}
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
		d.buf.WriteString(d.generateOpName(o))
		d.buf.WriteByte(' ')
		d.getRuleExprParen(o.Right, true, o)
	} else {
		// Prefix operator.
		d.buf.WriteString(d.generateOpName(o))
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
	d.buf.WriteString(d.catalog.formatType(resultType, typmod))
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
	if n.IsNull {
		d.buf.WriteString(" IS NULL")
	} else {
		d.buf.WriteString(" IS NOT NULL")
	}
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// getSubLink deparses a subquery expression (scalar or EXISTS).
//
// pg: src/backend/utils/adt/ruleutils.c — get_sublink_expr
func (d *deparseCtx) getSubLink(s *SubLinkExpr) {
	switch s.SubLinkType {
	case SubLinkExistsType:
		// pg: get_sublink_expr — EXISTS wraps in parens when !prettyParen
		if !d.prettyParen {
			d.buf.WriteByte('(')
		}
		d.buf.WriteString("EXISTS (")
		subCtx := d.subContext()
		subCtx.hasParentNamespace = true
		subCtx.colNamesVisible = false // EXISTS doesn't care about column names
		subCtx.getQueryDef(s.SubQuery)
		d.indentLevel = subCtx.indentLevel
		d.buf.WriteByte(')')
		if !d.prettyParen {
			d.buf.WriteByte(')')
		}
	case SubLinkAnyType:
		// pg: get_sublink_expr — (testexpr IN ( subquery ))
		d.buf.WriteByte('(')
		if s.TestExpr != nil {
			d.getRuleExpr(s.TestExpr, true)
			d.buf.WriteString(" IN (")
		}
		subCtx := d.subContext()
		subCtx.hasParentNamespace = true
		subCtx.getQueryDef(s.SubQuery)
		d.indentLevel = subCtx.indentLevel
		if s.TestExpr != nil {
			d.buf.WriteString("))")
		} else {
			d.buf.WriteByte(')')
		}
	case SubLinkAllType:
		// pg: get_sublink_expr — (testexpr op ALL ( subquery ))
		d.buf.WriteByte('(')
		if s.TestExpr != nil {
			d.getRuleExpr(s.TestExpr, true)
			d.buf.WriteString(" <> ALL (")
		}
		subCtx := d.subContext()
		subCtx.hasParentNamespace = true
		subCtx.getQueryDef(s.SubQuery)
		d.indentLevel = subCtx.indentLevel
		if s.TestExpr != nil {
			d.buf.WriteString("))")
		} else {
			d.buf.WriteByte(')')
		}
	case SubLinkArrayType:
		// pg: get_sublink_expr — ARRAY( subquery )
		d.buf.WriteString("ARRAY(")
		subCtx := d.subContext()
		subCtx.hasParentNamespace = true
		subCtx.colNamesVisible = false
		subCtx.getQueryDef(s.SubQuery)
		d.indentLevel = subCtx.indentLevel
		d.buf.WriteByte(')')
	default:
		// EXPR_SUBLINK (scalar subquery)
		d.buf.WriteByte('(')
		subCtx := d.subContext()
		subCtx.hasParentNamespace = true
		subCtx.getQueryDef(s.SubQuery)
		d.indentLevel = subCtx.indentLevel
		d.buf.WriteByte(')')
	}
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
	d.getRuleExprParen(b.Arg, true, b)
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

// getDistinctExpr deparses IS [NOT] DISTINCT FROM.
// PG stores NOT DISTINCT FROM as NOT(DistinctExpr), so the deparser for
// IS NOT DISTINCT FROM shows: NOT (a IS DISTINCT FROM b).
//
// pg: src/backend/utils/adt/ruleutils.c — DistinctExpr case
func (d *deparseCtx) getDistinctExpr(de *DistinctExprQ) {
	if de.IsNot {
		// pg: IS NOT DISTINCT FROM is stored as BoolExpr(NOT, [DistinctExpr]).
		// PG deparses as: NOT <left> IS DISTINCT FROM <right> (no inner parens).
		if !d.prettyParen {
			d.buf.WriteByte('(')
		}
		d.buf.WriteString("NOT ")
		d.getRuleExprParen(de.Left, true, de)
		d.buf.WriteString(" IS DISTINCT FROM ")
		d.getRuleExprParen(de.Right, true, de)
		if !d.prettyParen {
			d.buf.WriteByte(')')
		}
		return
	}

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
	d.buf.WriteString(s.OpName)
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
		subCtx.hasParentNamespace = true
		subCtx.getQueryDef(cte.Query)
		d.indentLevel = subCtx.indentLevel
		// pg: newline before ')' for pretty indentation
		if d.prettyIndent {
			d.appendContextKeyword("", 0, 0, 0)
		}
		d.buf.WriteByte(')')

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
		d.buf.WriteString(d.catalog.formatType(a.ArrayType, -1))
	}
}

// getRowExpr deparses a ROW(...) expression.
//
// pg: src/backend/utils/adt/ruleutils.c — RowExpr case
func (d *deparseCtx) getRowExpr(r *RowExprQ) {
	if r.RowFormat == 'e' {
		d.buf.WriteString("ROW(")
	} else {
		d.buf.WriteByte('(')
	}
	for i, arg := range r.Args {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(arg, true)
	}
	d.buf.WriteByte(')')
}

// getCollateExpr deparses a COLLATE clause.
//
// pg: src/backend/utils/adt/ruleutils.c — CollateExpr case
func (d *deparseCtx) getCollateExpr(c *CollateExprQ) {
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}
	d.getRuleExprParen(c.Arg, true, c)
	d.buf.WriteString(" COLLATE ")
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
	d.buf.WriteString(collSQL)
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// getFieldSelect deparses a composite.field selection.
//
// pg: src/backend/utils/adt/ruleutils.c — FieldSelect case
func (d *deparseCtx) getFieldSelect(f *FieldSelectExprQ) {
	d.getRuleExprParen(f.Arg, true, f)
	d.buf.WriteByte('.')
	d.buf.WriteString(quoteIdentifier(f.FieldName))
}

// getWindowFunc deparses a window function call.
//
// pg: src/backend/utils/adt/ruleutils.c — WindowFunc case
func (d *deparseCtx) getWindowFunc(w *WindowFuncExpr) {
	d.buf.WriteString(quoteIdentifier(w.FuncName))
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

// getWindowSpec deparses a window specification.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_windowspec
func (d *deparseCtx) getWindowSpec(wc *WindowClauseQ) {
	needSpace := false

	if len(wc.PartitionBy) > 0 {
		d.buf.WriteString("PARTITION BY ")
		for i, pb := range wc.PartitionBy {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getSortGroupClause(pb, d.query.TargetList, false)
		}
		needSpace = true
	}

	if len(wc.OrderBy) > 0 {
		if needSpace {
			d.buf.WriteByte(' ')
		}
		d.buf.WriteString("ORDER BY ")
		for i, ob := range wc.OrderBy {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getSortGroupClause(ob, d.query.TargetList, false)
			if ob.Descending {
				d.buf.WriteString(" DESC")
				if !ob.NullsFirst {
					d.buf.WriteString(" NULLS LAST")
				}
			} else {
				if ob.NullsFirst {
					d.buf.WriteString(" NULLS FIRST")
				}
			}
		}
		needSpace = true
	}

	// Frame clause (only when non-default frame options were specified).
	// pg: src/backend/utils/adt/ruleutils.c — get_rule_windowspec (FRAMEOPTION_NONDEFAULT)
	if wc.FrameOptions&0x0001 != 0 {
		if needSpace {
			d.buf.WriteByte(' ')
		}
		d.deparseFrameOptions(wc)
	}
}

// deparseFrameOptions deparses a window frame clause.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_windowclause (frame part)
func (d *deparseCtx) deparseFrameOptions(wc *WindowClauseQ) {
	// Frame options are a bitmask. These constants match PG's windowapi.h.
	const (
		frameOptRange       = 0x0002
		frameOptRows        = 0x0004
		frameOptGroups      = 0x0008
		frameOptStartUnbPre = 0x0010
		frameOptEndUnbFol   = 0x0020
		frameOptStartCurRow = 0x0040
		frameOptEndCurRow   = 0x0080
		frameOptStartOffset = 0x0100
		frameOptEndOffset   = 0x0200
		frameOptStartOffPre = 0x0800
		frameOptStartOffFol = 0x1000
		frameOptEndOffPre   = 0x2000
		frameOptEndOffFol   = 0x4000
		frameOptExcCurRow   = 0x8000
		frameOptExcGroup    = 0x10000
		frameOptExcTies     = 0x20000
		frameOptBetween     = 0x0400
	)

	fo := wc.FrameOptions

	// Type.
	switch {
	case fo&frameOptRange != 0:
		d.buf.WriteString("RANGE ")
	case fo&frameOptRows != 0:
		d.buf.WriteString("ROWS ")
	case fo&frameOptGroups != 0:
		d.buf.WriteString("GROUPS ")
	default:
		return // no frame
	}

	if fo&frameOptBetween != 0 {
		d.buf.WriteString("BETWEEN ")
	}

	// Start bound.
	switch {
	case fo&frameOptStartUnbPre != 0:
		d.buf.WriteString("UNBOUNDED PRECEDING")
	case fo&frameOptStartCurRow != 0:
		d.buf.WriteString("CURRENT ROW")
	case fo&frameOptStartOffset != 0:
		if wc.StartOffset != nil {
			d.getRuleExpr(wc.StartOffset, false)
		}
		if fo&frameOptStartOffPre != 0 {
			d.buf.WriteString(" PRECEDING")
		} else {
			d.buf.WriteString(" FOLLOWING")
		}
	}

	if fo&frameOptBetween != 0 {
		d.buf.WriteString(" AND ")

		// End bound.
		switch {
		case fo&frameOptEndUnbFol != 0:
			d.buf.WriteString("UNBOUNDED FOLLOWING")
		case fo&frameOptEndCurRow != 0:
			d.buf.WriteString("CURRENT ROW")
		case fo&frameOptEndOffset != 0:
			if wc.EndOffset != nil {
				d.getRuleExpr(wc.EndOffset, false)
			}
			if fo&frameOptEndOffPre != 0 {
				d.buf.WriteString(" PRECEDING")
			} else {
				d.buf.WriteString(" FOLLOWING")
			}
		}
	}

	// Exclusion.
	switch {
	case fo&frameOptExcCurRow != 0:
		d.buf.WriteString(" EXCLUDE CURRENT ROW")
	case fo&frameOptExcGroup != 0:
		d.buf.WriteString(" EXCLUDE GROUP")
	case fo&frameOptExcTies != 0:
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
	switch tle.Expr.(type) {
	case *ConstExpr:
		d.getRuleExpr(tle.Expr, true)
	case *VarExpr:
		d.getRuleExpr(tle.Expr, true)
	default:
		// Force parens for function-like expressions even when !prettyParen.
		needParen := d.prettyParen
		switch tle.Expr.(type) {
		case *FuncCallExpr, *AggExpr:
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
	d.getRuleExpr(s.ContainerExpr, true)
	if s.IsSlice {
		d.buf.WriteByte('[')
		if len(s.LowerExprs) > 0 && s.LowerExprs[0] != nil {
			d.getRuleExpr(s.LowerExprs[0], false)
		}
		d.buf.WriteByte(':')
		if len(s.SubscriptExprs) > 0 && s.SubscriptExprs[0] != nil {
			d.getRuleExpr(s.SubscriptExprs[0], false)
		}
		d.buf.WriteByte(']')
	} else {
		for _, sub := range s.SubscriptExprs {
			d.buf.WriteByte('[')
			d.getRuleExpr(sub, false)
			d.buf.WriteByte(']')
		}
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

// getArrayCoerceExpr deparses an array coercion expression.
//
// pg: src/backend/utils/adt/ruleutils.c — ArrayCoerceExpr case
func (d *deparseCtx) getArrayCoerceExpr(a *ArrayCoerceExprQ, showImplicit bool) {
	if a.Format == 'i' && !showImplicit {
		d.getRuleExprParen(a.Arg, false, a)
		return
	}
	d.getCoercionExpr(a.Arg, a.ResultType, -1, a)
}

// getRowCompareExpr deparses a row comparison expression.
//
// pg: src/backend/utils/adt/ruleutils.c — RowCompareExpr case
func (d *deparseCtx) getRowCompareExpr(r *RowCompareExprQ) {
	if !d.prettyParen {
		d.buf.WriteByte('(')
	}
	// Left row.
	d.buf.WriteByte('(')
	for i, arg := range r.LArgs {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(arg, true)
	}
	d.buf.WriteString(") ")

	// Operator.
	d.buf.WriteString(rowCompareOpName(r.RCType))
	d.buf.WriteByte(' ')

	// Right row.
	d.buf.WriteByte('(')
	for i, arg := range r.RArgs {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(arg, true)
	}
	d.buf.WriteByte(')')
	if !d.prettyParen {
		d.buf.WriteByte(')')
	}
}

// getFieldStore deparses a composite field store expression.
//
// pg: src/backend/utils/adt/ruleutils.c — FieldStore case
func (d *deparseCtx) getFieldStore(f *FieldStoreExprQ) {
	d.buf.WriteString("ROW(")
	for i, val := range f.NewVals {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(val, true)
	}
	d.buf.WriteByte(')')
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

// getGroupingSet deparses a GROUPING SETS / ROLLUP / CUBE clause.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_groupingset
func (d *deparseCtx) getGroupingSet(gs *GroupingSetQ, tlist []*TargetEntry) {
	switch gs.Kind {
	case GroupingSetSimple:
		if len(gs.Content) == 0 {
			// Empty grouping set: ()
			d.buf.WriteString("()")
		} else if len(gs.Content) == 1 {
			d.getSortGroupClause(gs.Content[0], tlist, false)
		} else {
			d.buf.WriteByte('(')
			for i, sgc := range gs.Content {
				if i > 0 {
					d.buf.WriteString(", ")
				}
				d.getSortGroupClause(sgc, tlist, false)
			}
			d.buf.WriteByte(')')
		}
	case GroupingSetRollup:
		d.buf.WriteString("ROLLUP(")
		for i, sgc := range gs.Content {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getSortGroupClause(sgc, tlist, false)
		}
		d.buf.WriteByte(')')
	case GroupingSetCube:
		d.buf.WriteString("CUBE(")
		for i, sgc := range gs.Content {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getSortGroupClause(sgc, tlist, false)
		}
		d.buf.WriteByte(')')
	case GroupingSetSets:
		d.buf.WriteString("GROUPING SETS(")
		for i, sub := range gs.Sets {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getGroupingSet(sub, tlist)
		}
		d.buf.WriteByte(')')
	}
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
				if i < len(x.ArgNames) && x.ArgNames[i] != "" {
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
			d.getRuleExpr(x.Args[0], false)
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
		d.buf.WriteString(d.catalog.formatType(x.TypeOID, x.TypeMod))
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
	d.buf.WriteByte('(')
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
		*ParamExpr, *SetToDefaultExpr, *CaseTestExprQ:
		// single words: always simple
		return true

	case *ArrayExprQ, *RowExprQ, *CoalesceExprQ, *MinMaxExprQ,
		*NullIfExprQ, *AggExpr, *WindowFuncExpr, *FuncCallExpr,
		*SubscriptingRefExpr, *NextValueExprQ, *GroupingFuncExpr,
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

	case *ArrayCoerceExprQ:
		return isSimpleNode(e.Arg, expr, prettyParen)

	case *CoerceToDomainExpr:
		return isSimpleNode(e.Arg, expr, prettyParen)

	case *ConvertRowtypeExprQ:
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
		query:              d.query,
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
	arm.hasParentNamespace = true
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
		if rel := d.catalog.GetRelationByOID(rte.RelOID); rel != nil {
			relName = rel.Name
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
func (d *deparseCtx) generateFuncName(f *FuncCallExpr) string {
	if up := d.catalog.userProcs[f.FuncOID]; up != nil && up.Schema != nil && !d.catalog.functionNameIsVisible(up) {
		return quoteIdentifier(up.Schema.Name) + "." + quoteIdentifier(f.FuncName)
	}
	return quoteIdentifier(f.FuncName)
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

// generateOpName generates an operator name for deparse.
func (d *deparseCtx) generateOpName(o *OpExpr) string {
	return o.OpName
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
		// pg: format_type_with_typemod — schema-qualify if not visible
		if !c.TypeIsVisible(typeOID) {
			for _, s := range c.schemaByName {
				if s.OID == t.Namespace {
					return quoteIdentifier(s.Name) + "." + quoteIdentifier(t.TypeName)
				}
			}
		}
		return t.TypeName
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

// formatTypeOID returns the display name for a type OID without typmod.
//
// (pgddl helper — convenience wrapper around formatType)
func (c *Catalog) formatTypeOID(typeOID uint32) string {
	return c.formatType(typeOID, -1)
}

// appendContextKeyword appends a keyword with proper indentation.
//
// pg: src/backend/utils/adt/ruleutils.c — appendContextKeyword
func (d *deparseCtx) appendContextKeyword(str string, indentBefore, indentAfter, indentPlus int) {
	if d.prettyIndent {
		d.indentLevel += indentBefore
		// pg: removeStringInfoSpaces — trim trailing spaces before newline
		trimBufTrailingSpaces(d.buf)
		d.buf.WriteByte('\n')
		indentAmount := d.indentLevel + indentPlus
		if indentAmount < 0 {
			indentAmount = 0
		}
		for i := 0; i < indentAmount; i++ {
			d.buf.WriteByte(' ')
		}
		d.indentLevel += indentAfter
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

// quoteIdentifier quotes an identifier if needed.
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

// needsQuoting checks if an identifier needs quoting.
func needsQuoting(name string) bool {
	if len(name) == 0 {
		return true
	}
	if !isIdentStart(name[0]) {
		return true
	}
	for i := 1; i < len(name); i++ {
		if !isIdentCont(name[i]) {
			return true
		}
	}
	if isReservedWord(name) {
		return true
	}
	for _, c := range name {
		if c >= 'A' && c <= 'Z' {
			return true
		}
	}
	return false
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isIdentCont(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9') || c == '$'
}

// isReservedWord checks if an identifier needs quoting per PG's quote_identifier.
// PG quotes everything that is not UNRESERVED_KEYWORD. This includes
// RESERVED_KEYWORD, COL_NAME_KEYWORD, and TYPE_FUNC_NAME_KEYWORD.
//
// pg: src/include/parser/kwlist.h
func isReservedWord(name string) bool {
	switch strings.ToLower(name) {
	// RESERVED_KEYWORD
	case "all", "analyse", "analyze", "and", "any", "array", "as", "asc",
		"asymmetric", "both", "case", "cast", "check", "collate",
		"column", "constraint", "create", "current_catalog",
		"current_date", "current_role", "current_time",
		"current_timestamp", "current_user", "default", "deferrable",
		"desc", "distinct", "do", "else", "end", "except", "false",
		"fetch", "for", "foreign", "from", "grant", "group",
		"having", "in", "initially", "intersect", "into",
		"lateral", "leading", "limit",
		"localtime", "localtimestamp", "not", "null",
		"offset", "on", "only", "or", "order",
		"placing", "primary", "references", "returning",
		"select", "session_user", "some", "symmetric",
		"table", "then", "to", "trailing", "true",
		"union", "unique", "user", "using", "variadic",
		"when", "where", "window", "with":
		return true
	// COL_NAME_KEYWORD
	case "between", "bigint", "bit", "boolean", "char", "character",
		"coalesce", "dec", "decimal", "exists", "extract",
		"float", "greatest", "grouping", "inout", "int", "integer",
		"interval", "json",
		"json_array", "json_arrayagg", "json_exists",
		"json_object", "json_objectagg", "json_query",
		"json_scalar", "json_serialize", "json_table", "json_value",
		"least", "merge_action", "national", "nchar", "none", "normalize", "nullif",
		"numeric", "out", "overlay", "position", "precision",
		"real", "row", "setof", "smallint", "substring", "time",
		"timestamp", "treat", "trim", "values", "varchar",
		"xmlattributes", "xmlconcat", "xmlelement", "xmlexists",
		"xmlforest", "xmlnamespaces", "xmlparse", "xmlpi",
		"xmlroot", "xmlserialize", "xmltable":
		return true
	// TYPE_FUNC_NAME_KEYWORD
	case "authorization", "binary", "collation", "concurrently",
		"cross", "current_schema", "freeze", "full", "ilike",
		"inner", "is", "isnull", "join", "left", "like",
		"natural", "notnull", "outer", "overlaps", "right",
		"similar", "tablesample", "verbose":
		return true
	}
	return false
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
	if tf.RowExpr != nil {
		d.getRuleExpr(tf.RowExpr, true)
	}
	if tf.DocExpr != nil {
		d.buf.WriteString(" PASSING ")
		d.getRuleExpr(tf.DocExpr, true)
	}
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
			d.buf.WriteString(d.catalog.formatType(col.TypeOID, col.TypeMod))
			if col.ColExpr != nil {
				d.buf.WriteString(" PATH ")
				d.getRuleExpr(col.ColExpr, true)
			}
			if col.DefaultExpr != nil {
				d.buf.WriteString(" DEFAULT ")
				d.getRuleExpr(col.DefaultExpr, true)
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
	writeReturning := func(needSpace bool) {
		if j.ResultType != 0 {
			if needSpace {
				d.buf.WriteByte(' ')
			}
			d.buf.WriteString("RETURNING ")
			typMod := j.ResultTypeMod
			if typMod == 0 && !j.HasReturning {
				typMod = -1
			}
			d.buf.WriteString(d.catalog.formatType(j.ResultType, typMod))
		}
	}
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
	switch j.ConstructorType {
	case JsonConstructorObject:
		d.buf.WriteString("JSON_OBJECT(")
		hasContent := len(j.Args) > 0
		for i := 0; i < len(j.Args); i += 2 {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(j.Args[i], true)
			if i+1 < len(j.Args) {
				d.buf.WriteString(" : ")
				d.getRuleExpr(j.Args[i+1], true)
			}
		}
		if j.AbsentOnNull {
			if hasContent {
				d.buf.WriteByte(' ')
			}
			d.buf.WriteString("ABSENT ON NULL")
			hasContent = true
		}
		if j.UniqueKeys {
			if hasContent {
				d.buf.WriteByte(' ')
			}
			d.buf.WriteString("WITH UNIQUE")
			hasContent = true
		}
		writeReturning(hasContent)
		d.buf.WriteByte(')')
	case JsonConstructorArray:
		d.buf.WriteString("JSON_ARRAY(")
		hasContent := len(j.Args) > 0
		for i, arg := range j.Args {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(arg, true)
		}
		if len(j.Args) > 0 {
			if j.AbsentOnNull {
				d.buf.WriteString(" ABSENT ON NULL")
			} else {
				d.buf.WriteString(" NULL ON NULL")
			}
			hasContent = true
		}
		writeReturning(hasContent)
		d.buf.WriteByte(')')
	case JsonConstructorArrayQuery:
		d.buf.WriteString("JSON_ARRAY(")
		hasContent := false
		if j.Subquery != nil {
			subCtx := d.subContext()
			subCtx.hasParentNamespace = true
			subCtx.colNamesVisible = false
			subCtx.getQueryDef(j.Subquery)
			d.indentLevel = subCtx.indentLevel
			hasContent = true
		}
		switch j.Format {
		case 1: // JS_FORMAT_JSON
			d.buf.WriteString(" FORMAT JSON")
			hasContent = true
		case 2: // JS_FORMAT_JSONB
			d.buf.WriteString(" FORMAT JSONB")
			hasContent = true
		}
		writeReturning(hasContent)
		d.buf.WriteByte(')')
	case JsonConstructorArrayAgg:
		d.buf.WriteString("JSON_ARRAYAGG(")
		hasContent := len(j.Args) > 0
		if len(j.Args) > 0 {
			d.getRuleExpr(j.Args[0], true)
		}
		if len(j.AggOrder) > 0 {
			d.buf.WriteString(" ORDER BY ")
			d.getAggOrderBy(j.AggOrder)
			hasContent = true
		}
		if hasContent {
			d.buf.WriteByte(' ')
		}
		if j.AbsentOnNull {
			d.buf.WriteString("ABSENT ON NULL")
		} else {
			d.buf.WriteString("NULL ON NULL")
		}
		hasContent = true
		writeReturning(hasContent)
		d.buf.WriteByte(')')
		writeAggSuffix()
	case JsonConstructorObjectAgg:
		d.buf.WriteString("JSON_OBJECTAGG(")
		hasContent := len(j.Args) > 0
		if len(j.Args) > 0 {
			d.getRuleExpr(j.Args[0], true)
		}
		if len(j.Args) > 1 {
			d.buf.WriteString(" : ")
			d.getRuleExpr(j.Args[1], true)
		}
		if j.AbsentOnNull {
			if hasContent {
				d.buf.WriteByte(' ')
			}
			d.buf.WriteString("ABSENT ON NULL")
			hasContent = true
		}
		if j.UniqueKeys {
			if hasContent {
				d.buf.WriteByte(' ')
			}
			d.buf.WriteString("WITH UNIQUE")
			hasContent = true
		}
		writeReturning(hasContent)
		d.buf.WriteByte(')')
		writeAggSuffix()
	case JsonConstructorScalar:
		d.buf.WriteString("JSON_SCALAR(")
		if len(j.Args) > 0 {
			d.getRuleExpr(j.Args[0], true)
		}
		d.buf.WriteByte(')')
	case JsonConstructorParse:
		d.buf.WriteString("JSON(")
		if len(j.Args) > 0 {
			d.getRuleExpr(j.Args[0], true)
		}
		d.buf.WriteByte(')')
	case JsonConstructorSerialize:
		d.buf.WriteString("JSON_SERIALIZE(")
		if len(j.Args) > 0 {
			d.getRuleExpr(j.Args[0], true)
		}
		d.buf.WriteByte(')')
	default:
		d.buf.WriteString("JSON_OBJECT()")
	}
}

// getJsonExpr deparses JSON_VALUE(...), JSON_QUERY(...), JSON_EXISTS(...).
//
// pg: src/backend/utils/adt/ruleutils.c — JsonExpr case
func (d *deparseCtx) getJsonExpr(j *JsonExprQ) {
	switch j.Op {
	case JsonExprValue:
		d.buf.WriteString("JSON_VALUE(")
	case JsonExprQuery:
		d.buf.WriteString("JSON_QUERY(")
	case JsonExprExists:
		d.buf.WriteString("JSON_EXISTS(")
	}
	if j.Expr != nil {
		d.getRuleExpr(j.Expr, true)
	}
	if j.Path != "" {
		d.buf.WriteString(", ")
		simpleQuoteLiteral(d.buf, j.Path)
	}
	switch j.Op {
	case JsonExprValue:
		if j.HasReturning && (j.ResultType != TEXTOID || j.ResultTypMod != -1) {
			d.buf.WriteString(" RETURNING ")
			d.buf.WriteString(d.catalog.formatType(j.ResultType, j.ResultTypMod))
		}
	case JsonExprQuery:
		retType := j.ResultType
		retMod := int32(-1)
		if retType == 0 {
			retType = JSONBOID
		}
		if j.HasReturning {
			retMod = j.ResultTypMod
		}
		d.buf.WriteString(" RETURNING ")
		d.buf.WriteString(d.catalog.formatType(retType, retMod))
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
	d.buf.WriteByte(')')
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

// getPartitionBoundSpec deparses a partition bound specification.
func (d *deparseCtx) getPartitionBoundSpec(p *PartitionBoundSpecExpr) {
	switch p.Strategy {
	case 'l': // list
		d.buf.WriteString("FOR VALUES IN (")
		for i, v := range p.ListValues {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(v, true)
		}
		d.buf.WriteByte(')')
	case 'r': // range
		d.buf.WriteString("FOR VALUES FROM (")
		for i, v := range p.LowerBound {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(v, true)
		}
		d.buf.WriteString(") TO (")
		for i, v := range p.UpperBound {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(v, true)
		}
		d.buf.WriteByte(')')
	case 'h': // hash
		d.buf.WriteString("FOR VALUES WITH (")
		for i, v := range p.ListValues {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getRuleExpr(v, true)
		}
		d.buf.WriteByte(')')
	default:
		d.buf.WriteString("/* PartitionBoundSpec */")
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
	if len(lc.Tables) > 0 {
		d.buf.WriteString(" OF ")
		for i, t := range lc.Tables {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.buf.WriteString(quoteIdentifier(t))
		}
	}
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
