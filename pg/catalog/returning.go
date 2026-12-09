package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// returningOldNew reports whether the catalog reads a RETURNING list as
// PostgreSQL 18 does, where OLD and NEW, or the aliases RETURNING WITH (...)
// gives them, name the target's row before and after the change. A snapshot
// reads it so whatever its release: its server took the text, and only
// PostgreSQL 18 takes a RETURNING list that names them.
func (c *Catalog) returningOldNew() bool {
	return c.Version() >= PG18 || c.snapshot
}

// bindReturningClause binds the RETURNING clause of stmt, an INSERT, UPDATE,
// DELETE or MERGE whose target is targetOID and whose names are in ctx.
// parent is the context the statement was bound in.
//
// An INSERT's RETURNING list sees its target alone: transformInsertStmt
// sets the namespace to the target before it, which hides a rule's OLD and
// NEW and the ON CONFLICT clause's EXCLUDED.
//
// From PostgreSQL 18, the clause's options name OLD and NEW, and a name the
// statement does not already use at its own level, OLD and NEW themselves
// by default, names the target's row before or after the change. Naming OLD
// or NEW twice is refused with 42601, and a name the statement already uses
// with 42712. A rule's OLD and NEW are in the namespace of each action but an
// INSERT, so they keep their names there.
//
// pg: src/backend/parser/analyze.c — transformReturningClause, transformInsertStmt
func (c *Catalog) bindReturningClause(b *ruleBindings, stmt nodes.Node, targetOID uint32, ctx, parent *ruleEvalContext) error {
	rc := dmlReturningClause(stmt)
	if rc == nil {
		return nil
	}
	retCtx := &ruleEvalContext{}
	if ctx != nil {
		*retCtx = *ctx
	}
	_, isInsert := stmt.(*nodes.InsertStmt)
	if isInsert {
		retCtx.scope = make(map[string]ruleScopeEntry)
		retCtx.scopeOrder = nil
		if rv := stmt.(*nodes.InsertStmt).Relation; rv != nil && ctx != nil {
			name := rv.Relname
			if rv.Alias != nil && rv.Alias.Aliasname != "" {
				name = rv.Alias.Aliasname
			}
			if se, ok := ctx.scope[name]; ok {
				retCtx.scope[name] = se
				retCtx.scopeOrder = []string{name}
			}
		}
		retCtx.hideRuleOldNew = true
	}
	if c.returningOldNew() {
		ruleOldNew := b.ownerRelOID != 0 && parent != nil && parent.ruleAction && !isInsert
		taken := func(name string) bool {
			if _, ok := retCtx.scope[name]; ok {
				return true
			}
			if _, ok := retCtx.returning[name]; ok {
				return true
			}
			return ruleOldNew && (name == "old" || name == "new")
		}
		retCtx.returning = make(map[string]ruleScopeEntry)
		add := func(name string) {
			retCtx.returning[name] = ruleScopeEntry{relOID: targetOID, hasAlias: true, alias: name}
		}
		var oldAlias, newAlias string
		if rc.Options != nil {
			for _, item := range rc.Options.Items {
				opt, ok := item.(*nodes.ReturningOption)
				if !ok {
					continue
				}
				switch opt.Option {
				case nodes.RETURNING_OPTION_OLD:
					if oldAlias != "" && !c.snapshot {
						return errReturningOptionRepeated("OLD")
					}
					oldAlias = opt.Value
				case nodes.RETURNING_OPTION_NEW:
					if newAlias != "" && !c.snapshot {
						return errReturningOptionRepeated("NEW")
					}
					newAlias = opt.Value
				}
				if taken(opt.Value) && !c.snapshot {
					return &Error{
						Code:    CodeDuplicateAlias,
						Message: fmt.Sprintf("table name %q specified more than once", opt.Value),
					}
				}
				add(opt.Value)
			}
		}
		if oldAlias == "" && !taken("old") {
			add("old")
		}
		if newAlias == "" && !taken("new") {
			add("new")
		}
	}
	return c.bindAndValidateReturningList(b, rc.Exprs, targetOID, retCtx)
}

// errReturningOptionRepeated is transformReturningClause's refusal of OLD or
// NEW named twice in RETURNING WITH (...).
func errReturningOptionRepeated(kind string) error {
	return &Error{Code: CodeSyntaxError, Message: kind + " cannot be specified multiple times"}
}

// ruleOldNewVisible reports whether name, qualifying a column at ctx, is the
// rule's OLD or NEW: a name there (ruleOldNewName), with no RETURNING alias
// of that name nearer and no INSERT's RETURNING list or ON CONFLICT clause
// hiding it. A reference it finds is recorded, for transformRuleStmt's check
// that the action reads only what its event allows (checkRuleActionOldNew).
func (b *ruleBindings) ruleOldNewVisible(ctx *ruleEvalContext, name string) bool {
	if !b.ruleOldNewName(name) {
		return false
	}
	for cur := ctx; cur != nil; cur = cur.outer {
		if cur.hideRuleOldNew {
			return false
		}
		if _, ok := cur.returning[name]; ok {
			return false
		}
	}
	if strings.EqualFold(name, "old") {
		b.oldRefs++
	} else {
		b.newRefs++
	}
	return true
}

// ruleOldNewName reports whether name is the rule's OLD or NEW where the
// bindings are: in an action both are in the namespace whatever the event,
// and the event decides only afterwards which the action may read; in the
// rule's WHERE only the ones the event has are.
//
// pg: src/backend/parser/parse_utilcmd.c — transformRuleStmt
func (b *ruleBindings) ruleOldNewName(name string) bool {
	if b == nil || b.ownerRelOID == 0 {
		return false
	}
	isOld, isNew := strings.EqualFold(name, "old"), strings.EqualFold(name, "new")
	if b.inRuleAction {
		return isOld || isNew
	}
	return (isOld && b.allowOld) || (isNew && b.allowNew)
}

// deparseReturningClause prints a RETURNING clause as get_returning_clause
// does: WITH (...) names OLD's and NEW's aliases only where they are not
// old and new, OLD first.
//
// pg: src/backend/utils/adt/ruleutils.c — get_returning_clause
func (d *ruleDeparser) deparseReturningClause(rc *nodes.ReturningClause) string {
	if rc == nil || rc.Exprs == nil || len(rc.Exprs.Items) == 0 {
		return ""
	}
	var oldAlias, newAlias string
	if rc.Options != nil {
		for _, item := range rc.Options.Items {
			opt, ok := item.(*nodes.ReturningOption)
			if !ok {
				continue
			}
			switch {
			case opt.Option == nodes.RETURNING_OPTION_OLD && oldAlias == "":
				oldAlias = opt.Value
			case opt.Option == nodes.RETURNING_OPTION_NEW && newAlias == "":
				newAlias = opt.Value
			}
		}
	}
	var with []string
	if oldAlias != "" && oldAlias != "old" {
		with = append(with, "OLD AS "+quoteIdentifier(oldAlias))
	}
	if newAlias != "" && newAlias != "new" {
		with = append(with, "NEW AS "+quoteIdentifier(newAlias))
	}
	var b strings.Builder
	b.WriteString(" RETURNING ")
	if len(with) > 0 {
		b.WriteString("WITH (")
		b.WriteString(strings.Join(with, ", "))
		b.WriteString(") ")
	}
	b.WriteString(d.deparseTargetList(rc.Exprs))
	return b.String()
}

// ReturningRowNames returns the names the RETURNING list of stmt, an
// INSERT, UPDATE, DELETE or MERGE, reads its target's row before and after
// the change by, from PostgreSQL 18: the aliases its WITH (...) gives OLD
// and NEW, and old and new for one it gives none, unless the statement
// already names a relation so at its own level (an INSERT names only its
// target there). It reads the statement alone, so a rule's OLD and NEW,
// which keep their names in the rule's actions, are not seen.
//
// pg: src/backend/parser/analyze.c — transformReturningClause
func ReturningRowNames(stmt nodes.Node) []string {
	returning := dmlReturningClause(stmt)
	if returning == nil {
		return nil
	}
	taken := make(map[string]bool)
	add := func(n nodes.Node) {
		for _, name := range fromItemNames(n) {
			taken[name] = true
		}
	}
	switch v := stmt.(type) {
	case *nodes.InsertStmt:
		add(v.Relation)
	case *nodes.UpdateStmt:
		add(v.Relation)
		add(v.FromClause)
	case *nodes.DeleteStmt:
		add(v.Relation)
		add(v.UsingClause)
	case *nodes.MergeStmt:
		add(v.Relation)
		add(v.SourceRelation)
	default:
	}
	var names []string
	var oldSet, newSet bool
	if returning.Options != nil {
		for _, item := range returning.Options.Items {
			opt, ok := item.(*nodes.ReturningOption)
			if !ok {
				continue
			}
			names = append(names, opt.Value)
			oldSet = oldSet || opt.Option == nodes.RETURNING_OPTION_OLD
			newSet = newSet || opt.Option == nodes.RETURNING_OPTION_NEW
		}
	}
	if !oldSet && !taken["old"] {
		names = append(names, "old")
	}
	if !newSet && !taken["new"] {
		names = append(names, "new")
	}
	return names
}

// fromItemNames returns the names the items of a FROM list, or one item,
// are referred to by at the statement's level: each item's RangeRefname,
// and the names inside an unaliased join with its USING alias.
func fromItemNames(n nodes.Node) []string {
	switch v := n.(type) {
	case *nodes.List:
		if v == nil {
			return nil
		}
		var names []string
		for _, item := range v.Items {
			names = append(names, fromItemNames(item)...)
		}
		return names
	case *nodes.JoinExpr:
		if v.Alias == nil {
			names := append(fromItemNames(v.Larg), fromItemNames(v.Rarg)...)
			if v.JoinUsing != nil && v.JoinUsing.Aliasname != "" {
				names = append(names, v.JoinUsing.Aliasname)
			}
			return names
		}
	case *nodes.RangeVar:
		if v == nil {
			return nil
		}
	default:
	}
	if name := RangeRefname(n); name != "" {
		return []string{name}
	}
	return nil
}

// RangeRefname returns the name a FROM item is referred to by: a table's
// alias or name, sampled or not; a subquery's alias; a function's alias or,
// for a single function with none, the function's name; XMLTABLE's and
// JSON_TABLE's alias or xmltable and json_table; and a join's alias. It is
// "" for an unaliased join or subquery.
//
// pg: src/backend/parser/parse_relation.c — addRangeTableEntryForFunction (eref)
func RangeRefname(item nodes.Node) string {
	switch v := item.(type) {
	case *nodes.RangeVar:
		if v.Alias != nil && v.Alias.Aliasname != "" {
			return v.Alias.Aliasname
		}
		return v.Relname
	case *nodes.RangeSubselect:
		if v.Alias != nil {
			return v.Alias.Aliasname
		}
	case *nodes.RangeFunction:
		if v.Alias != nil && v.Alias.Aliasname != "" {
			return v.Alias.Aliasname
		}
		if v.Functions != nil && len(v.Functions.Items) == 1 {
			return singleRangeFuncName(v.Functions.Items[0])
		}
	case *nodes.RangeTableSample:
		return RangeRefname(v.Relation)
	case *nodes.RangeTableFunc:
		if v.Alias != nil && v.Alias.Aliasname != "" {
			return v.Alias.Aliasname
		}
		return "xmltable"
	case *nodes.JsonTable:
		if v.Alias != nil && v.Alias.Aliasname != "" {
			return v.Alias.Aliasname
		}
		return "json_table"
	case *nodes.JoinExpr:
		if v.Alias != nil {
			return v.Alias.Aliasname
		}
	default:
	}
	return ""
}
