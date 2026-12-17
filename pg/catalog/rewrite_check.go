package catalog

import (
	"fmt"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// checkRewrite checks what PostgreSQL's rewriter refuses of a statement that
// changes data, and of those in its WITH clause. A routine's body is
// rewritten when it is validated and a statement when it is prepared; a
// rule's action only when the rule fires.
//
// pg: src/backend/rewrite/rewriteHandler.c — RewriteQuery
func (c *Catalog) checkRewrite(q *Query) error {
	for _, cte := range q.CTEList {
		if err := c.checkRewrite(cte.Query); err != nil {
			return err
		}
	}
	dml := q.DML
	if dml == nil {
		return nil
	}
	target := q.RangeTable[dml.Target]
	rel := c.rteRelation(target)
	check := func(command nodes.CmdType, list []*AssignmentQ, rows [][]AnalyzedExpr, override nodes.OverridingKind) error {
		return c.checkRewrittenTargets(rel, command, list, rows, override)
	}
	if err := check(dml.Command, dml.Assignments, dml.Rows, dml.Override); err != nil {
		return err
	}
	if dml.OnConflict != nil {
		if err := check(nodes.CMD_UPDATE, dml.OnConflict.Set, nil, 0); err != nil {
			return err
		}
	}
	for _, m := range dml.MergeActions {
		var rows [][]AnalyzedExpr
		if m.Row != nil {
			rows = [][]AnalyzedExpr{m.Row}
		}
		if err := check(m.Command, m.Assignments, rows, m.Override); err != nil {
			return err
		}
	}
	if rel.RelKind != 'v' || rel.OID < FirstNormalObjectId {
		return nil
	}
	commands := []nodes.CmdType{dml.Command}
	if dml.Command == nodes.CMD_MERGE {
		commands = nil
		for _, m := range dml.MergeActions {
			if m.Command != nodes.CMD_NOTHING {
				commands = append(commands, m.Command)
			}
		}
	}
	for _, command := range commands {
		if !c.viewTakes(rel, command) {
			verb := map[nodes.CmdType]string{nodes.CMD_INSERT: "insert into", nodes.CMD_UPDATE: "update", nodes.CMD_DELETE: "delete from"}[command]
			return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("cannot %s view %q", verb, rel.Name)}
		}
	}
	return nil
}

// checkRewrittenTargets checks the columns an INSERT or UPDATE sets: each
// once, unless only parts of it, and a generated or GENERATED ALWAYS AS
// IDENTITY one only to its default.
//
// pg: src/backend/rewrite/rewriteHandler.c — rewriteTargetListIU
func (c *Catalog) checkRewrittenTargets(rel *Relation, command nodes.CmdType, list []*AssignmentQ, rows [][]AnalyzedExpr, override nodes.OverridingKind) error {
	for i, a := range list {
		if slices.ContainsFunc(list[:i], func(prev *AssignmentQ) bool {
			return prev.AttNum == a.AttNum && (len(prev.Path) == 0 || len(a.Path) == 0)
		}) {
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("multiple assignments to same column %q", rel.Columns[a.AttNum-1].Name)}
		}
		col := rel.Columns[a.AttNum-1]
		if col.Generated == 0 && col.Identity != 'a' {
			continue
		}
		isDefault := false
		if command == nodes.CMD_UPDATE {
			_, isDefault = a.Value.(*SetToDefaultExpr)
		} else {
			isDefault = len(rows) > 0 && !slices.ContainsFunc(rows, func(row []AnalyzedExpr) bool {
				_, ok := row[i].(*SetToDefaultExpr)
				return !ok
			}) || col.Identity == 'a' && override != nodes.OVERRIDING_NOT_SET
		}
		if isDefault {
			continue
		}
		message := "cannot insert a non-DEFAULT value into column %q"
		if command == nodes.CMD_UPDATE {
			message = "column %q can only be updated to DEFAULT"
		}
		return &Error{Code: CodeGeneratedAlways, Message: fmt.Sprintf(message, col.Name)}
	}
	return nil
}

// viewTakes reports whether a command can change a view: an INSTEAD rule or
// trigger takes it, or PostgreSQL changes the table under the view.
//
// pg: src/backend/rewrite/rewriteHandler.c — rewriteTargetView
func (c *Catalog) viewTakes(rel *Relation, command nodes.CmdType) bool {
	for _, rule := range rel.Rules {
		if rule.Event == command && rule.Instead && rule.where == nil {
			return true
		}
	}
	event := map[nodes.CmdType]TriggerEvent{nodes.CMD_INSERT: TriggerEventInsert, nodes.CMD_UPDATE: TriggerEventUpdate, nodes.CMD_DELETE: TriggerEventDelete}[command]
	for _, trig := range c.triggersByRel[rel.OID] {
		if trig.Timing == TriggerInsteadOf && trig.Events&event != 0 {
			return true
		}
	}
	// A DELETE sets no column, so it needs none that can be set.
	return rel.AnalyzedQuery == nil || c.checkViewAutoUpdatable(rel.AnalyzedQuery, command != nodes.CMD_DELETE) == nil
}
