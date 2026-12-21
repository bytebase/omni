package catalog

import (
	nodes "github.com/bytebase/omni/pg/ast"
)

// returningOldNew reports whether the catalog reads a RETURNING list as
// PostgreSQL 18 does, where OLD and NEW, or the aliases RETURNING WITH (...)
// gives them, name the target's row before and after the change. A snapshot
// reads it so whatever its release: its server took the text, and only
// PostgreSQL 18 takes a RETURNING list that names them.
func (c *Catalog) returningOldNew() bool {
	return c.release.returningOldNew || c.snapshot
}

// dmlReturningClause is the RETURNING clause of an INSERT, UPDATE, DELETE or
// MERGE, nil for another statement or one without RETURNING.
func dmlReturningClause(n nodes.Node) *nodes.ReturningClause {
	switch v := n.(type) {
	case *nodes.InsertStmt:
		return v.ReturningClause
	case *nodes.UpdateStmt:
		return v.ReturningClause
	case *nodes.DeleteStmt:
		return v.ReturningClause
	case *nodes.MergeStmt:
		return v.ReturningClause
	}
	return nil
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

func singleRangeFuncName(fnItem nodes.Node) string {
	expr := fnItem
	if pair, ok := fnItem.(*nodes.List); ok && len(pair.Items) > 0 {
		expr = pair.Items[0]
	}
	if fc, ok := expr.(*nodes.FuncCall); ok && fc != nil && fc.Funcname != nil && len(fc.Funcname.Items) > 0 {
		return stringVal(fc.Funcname.Items[len(fc.Funcname.Items)-1])
	}
	if name := figureColName(expr); name != "" && name != "?column?" {
		return name
	}
	return ""
}
