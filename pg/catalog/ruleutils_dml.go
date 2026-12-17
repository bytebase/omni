package catalog

import (
	"fmt"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// getDMLDef deparses a statement that changes data.
func (d *deparseCtx) getDMLDef(query *Query) {
	d.query = query
	if len(query.CTEList) > 0 {
		d.getWithClause(query)
	}
	if d.prettyIndent {
		d.indentLevel += prettyIndentStd
		d.buf.WriteByte(' ')
	}
	target := query.RangeTable[query.DML.Target]
	switch query.DML.Command {
	case nodes.CMD_INSERT:
		d.getInsertDef(query, target)
	case nodes.CMD_UPDATE:
		d.getTarget("UPDATE ", target)
		d.buf.WriteString(" SET ")
		d.getAssignments(query.DML.Assignments, target)
		d.getFromClause(query, " FROM ")
		d.getWhere(query)
	case nodes.CMD_DELETE:
		d.getTarget("DELETE FROM ", target)
		d.getFromClause(query, " USING ")
		d.getWhere(query)
	case nodes.CMD_MERGE:
		d.getMergeDef(query, target)
	}
	d.getReturning(query)
	if d.prettyIndent {
		d.indentLevel -= prettyIndentStd
	}
}

// getTarget deparses the relation a statement changes.
func (d *deparseCtx) getTarget(keyword string, rte *RangeTableEntry) {
	d.buf.WriteString(keyword)
	if rte.Only {
		d.buf.WriteString("ONLY ")
	}
	d.buf.WriteString(d.generateRelationName(rte))
	if refname := d.rteRefName(d.query, rte); rte.Alias != "" || refname != d.relationName(rte) {
		d.buf.WriteString(" AS " + quoteIdentifier(refname))
	}
}

func (d *deparseCtx) getWhere(query *Query) {
	if query.JoinTree != nil && query.JoinTree.Quals != nil {
		d.appendContextKeyword(" WHERE ", -prettyIndentStd, prettyIndentStd, 1)
		d.getRuleExpr(query.JoinTree.Quals, false)
	}
}

// pg: src/backend/utils/adt/ruleutils.c — get_insert_query_def
func (d *deparseCtx) getInsertDef(query *Query, target *RangeTableEntry) {
	dml := query.DML
	d.getTarget("INSERT INTO ", target)
	d.buf.WriteByte(' ')
	if len(dml.Assignments) > 0 {
		d.getInsertColumns(dml.Assignments, target)
		d.buf.WriteByte(' ')
	}
	d.getOverride(dml.Override, "", " ")
	switch {
	case dml.Source != nil:
		sub := d.subContext()
		sub.hasParentNamespace, sub.colNamesVisible = true, false
		sub.getQueryDef(dml.Source)
		d.indentLevel = sub.indentLevel
	case len(dml.Rows) > 1:
		d.getValuesDef(dml.Rows)
	case len(dml.Rows) == 1:
		d.appendContextKeyword("VALUES (", -prettyIndentStd, prettyIndentStd, 2)
		d.getRow(dml.Rows[0])
		d.buf.WriteByte(')')
	default:
		d.buf.WriteString("DEFAULT VALUES")
	}
	if dml.OnConflict != nil {
		d.getOnConflict(dml.OnConflict, target)
	}
}

// getRow deparses the values of a row, without the casts assigning them adds.
func (d *deparseCtx) getRow(values []AnalyzedExpr) {
	for i, value := range values {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getRuleExpr(value, false)
	}
}

func (d *deparseCtx) getInsertColumns(columns []*AssignmentQ, target *RangeTableEntry) {
	d.buf.WriteByte('(')
	for i, a := range columns {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		d.getAssigned(a, target)
	}
	d.buf.WriteByte(')')
}

func (d *deparseCtx) getOverride(kind nodes.OverridingKind, before, after string) {
	switch kind {
	case nodes.OVERRIDING_SYSTEM_VALUE:
		d.buf.WriteString(before + "OVERRIDING SYSTEM VALUE" + after)
	case nodes.OVERRIDING_USER_VALUE:
		d.buf.WriteString(before + "OVERRIDING USER VALUE" + after)
	}
}

// getAssigned deparses the column, or the part of one, a statement sets.
//
// pg: src/backend/utils/adt/ruleutils.c — processIndirection
func (d *deparseCtx) getAssigned(a *AssignmentQ, target *RangeTableEntry) {
	name := "???"
	if col := d.catalog.rteColumn(target, a.AttNum); col != nil {
		name = col.Name
	}
	d.buf.WriteString(quoteIdentifier(name))
	for _, step := range a.Path {
		if step.Field != "" {
			d.buf.WriteString("." + quoteIdentifier(step.Field))
			continue
		}
		d.getSubscripts(step.Subscripts)
	}
}

// getAssignments deparses a SET list.
//
// pg: src/backend/utils/adt/ruleutils.c — get_update_query_targetlist_def
func (d *deparseCtx) getAssignments(list []*AssignmentQ, target *RangeTableEntry) {
	for i, a := range list {
		if i > 0 {
			d.buf.WriteString(", ")
		}
		if a.MultiCol == 1 {
			d.buf.WriteByte('(')
		}
		d.getAssigned(a, target)
		value := a.Value
		if a.MultiSource != nil {
			if i+1 < len(list) && list[i+1].MultiSource == a.MultiSource {
				continue
			}
			d.buf.WriteByte(')')
			value = a.MultiSource
		}
		d.buf.WriteString(" = ")
		d.getRuleExpr(value, false)
	}
}

// pg: src/backend/utils/adt/ruleutils.c — get_insert_query_def
func (d *deparseCtx) getOnConflict(oc *OnConflictQ, target *RangeTableEntry) {
	d.buf.WriteString(" ON CONFLICT")
	if len(oc.Elems) > 0 {
		// The parser reads the arbiter's columns as the target's.
		d.bareNames = true
		d.buf.WriteByte('(')
		for i, elem := range oc.Elems {
			if i > 0 {
				d.buf.WriteString(", ")
			}
			d.getInferenceElem(elem)
		}
		d.buf.WriteByte(')')
		if oc.Where != nil {
			d.appendContextKeyword(" WHERE ", -prettyIndentStd, prettyIndentStd, 1)
			d.getRuleExpr(oc.Where, false)
		}
		d.bareNames = false
	} else if oc.ConstraintOID != 0 {
		if con := d.catalog.constraints[oc.ConstraintOID]; con != nil {
			d.buf.WriteString(" ON CONSTRAINT " + quoteIdentifier(con.Name))
		}
	}
	if !oc.DoUpdate {
		d.buf.WriteString(" DO NOTHING")
		return
	}
	d.buf.WriteString(" DO UPDATE SET ")
	d.getAssignments(oc.Set, target)
	if oc.UpdateWhere != nil {
		d.appendContextKeyword(" WHERE ", -prettyIndentStd, prettyIndentStd, 1)
		d.getRuleExpr(oc.UpdateWhere, false)
	}
}

// pg: src/backend/utils/adt/ruleutils.c — get_rule_expr (T_InferenceElem)
func (d *deparseCtx) getInferenceElem(elem *InferenceElemQ) {
	bare := false
	switch v := elem.Expr.(type) {
	case *VarExpr:
		bare = true
	case *FuncCallExpr:
		bare = v.CoerceFormat == 0 && !v.SQLSyntax
	}
	if !bare {
		d.buf.WriteByte('(')
	}
	d.getRuleExpr(elem.Expr, false)
	if !bare {
		d.buf.WriteByte(')')
	}
	if elem.Collation != nil {
		d.buf.WriteString(" COLLATE " + d.collationText(elem.Collation))
	}
	if elem.OpClass != "" {
		d.buf.WriteString(" " + elem.OpClass)
	}
}

// pg: src/backend/utils/adt/ruleutils.c — get_merge_query_def
func (d *deparseCtx) getMergeDef(query *Query, target *RangeTableEntry) {
	dml := query.DML
	d.getTarget("MERGE INTO ", target)
	d.getFromClause(query, " USING ")
	d.appendContextKeyword(" ON ", -prettyIndentStd, prettyIndentStd, 2)
	d.getRuleExpr(dml.MergeJoin, false)
	bySource := slices.ContainsFunc(dml.MergeActions, func(m *MergeActionQ) bool { return m.Match == nodes.MERGE_WHEN_NOT_MATCHED_BY_SOURCE })
	for _, m := range dml.MergeActions {
		d.appendContextKeyword(" WHEN ", -prettyIndentStd, prettyIndentStd, 2)
		switch {
		case m.Match == nodes.MERGE_WHEN_MATCHED:
			d.buf.WriteString("MATCHED")
		case m.Match == nodes.MERGE_WHEN_NOT_MATCHED_BY_SOURCE:
			d.buf.WriteString("NOT MATCHED BY SOURCE")
		case bySource:
			d.buf.WriteString("NOT MATCHED BY TARGET")
		default:
			d.buf.WriteString("NOT MATCHED")
		}
		if m.Qual != nil {
			d.appendContextKeyword(" AND ", -prettyIndentStd, prettyIndentStd, 3)
			d.getRuleExpr(m.Qual, false)
		}
		d.appendContextKeyword(" THEN ", -prettyIndentStd, prettyIndentStd, 3)
		switch m.Command {
		case nodes.CMD_INSERT:
			d.buf.WriteString("INSERT")
			if len(m.Assignments) > 0 {
				d.buf.WriteByte(' ')
				d.getInsertColumns(m.Assignments, target)
			}
			d.getOverride(m.Override, " ", "")
			if len(m.Row) > 0 {
				d.appendContextKeyword(" VALUES (", -prettyIndentStd, prettyIndentStd, 4)
				d.getRow(m.Row)
				d.buf.WriteByte(')')
			} else {
				d.buf.WriteString(" DEFAULT VALUES")
			}
		case nodes.CMD_UPDATE:
			d.buf.WriteString("UPDATE SET ")
			d.getAssignments(m.Assignments, target)
		case nodes.CMD_DELETE:
			d.buf.WriteString("DELETE")
		default:
			d.buf.WriteString("DO NOTHING")
		}
	}
}

// pg: src/backend/utils/adt/ruleutils.c — get_returning_clause
func (d *deparseCtx) getReturning(query *Query) {
	dml := query.DML
	if len(dml.ReturningList) == 0 {
		return
	}
	d.appendContextKeyword(" RETURNING", -prettyIndentStd, prettyIndentStd, 1)
	sep := " WITH ("
	for _, row := range [][3]string{{"OLD", "old", dml.ReturningOld}, {"NEW", "new", dml.ReturningNew}} {
		if row[2] != "" && row[2] != row[1] {
			fmt.Fprintf(d.buf, "%s%s AS %s", sep, row[0], quoteIdentifier(row[2]))
			sep = ", "
		}
	}
	if sep == ", " {
		d.buf.WriteByte(')')
	}
	d.getTargetList(dml.ReturningList)
}

// varPrefix reports whether a query's columns print with their table: when
// it is in another, or its range table holds more than one entry.
//
// pg: src/backend/utils/adt/ruleutils.c — get_query_def (varprefix)
func (d *deparseCtx) varPrefix() bool {
	if d.hasParentNamespace {
		return true
	}
	n := 0
	for _, rte := range d.query.RangeTable {
		if !rte.returningRow {
			n++
		}
	}
	if dml := d.query.DML; dml != nil && (dml.Source != nil || len(dml.Rows) > 1) {
		n++ // the rows an INSERT reads
	}
	return n != 1
}

// getParameter deparses $n, as the name of a SQL function's parameter in its
// body, qualified where a range table could hold a column of the name.
//
// pg: src/backend/utils/adt/ruleutils.c — get_parameter
func (d *deparseCtx) getParameter(num int) {
	if d.fn == nil || num < 1 || num > len(d.fn.names) || d.fn.names[num-1] == "" {
		fmt.Fprintf(d.buf, "$%d", num)
		return
	}
	for p := d; p != nil; p = p.parentCtx {
		if p.query == nil || len(p.query.RangeTable) == 0 && p.query.SetOp == SetOpNone {
			continue
		}
		name := d.fn.name
		if up := d.catalog.userProcs[d.fn.procOID]; up != nil {
			name = up.Name
		}
		d.buf.WriteString(quoteIdentifier(name) + ".")
		break
	}
	d.buf.WriteString(quoteIdentifier(d.fn.names[num-1]))
}
