package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// ExecCreateTableAs creates a table or materialized view from a query.
//
// pg: src/backend/commands/createas.c — ExecCreateTableAs
func (c *Catalog) ExecCreateTableAs(stmt *nodes.CreateTableAsStmt) error {
	into := stmt.Into
	if into == nil || into.Rel == nil {
		return errInvalidParameterValue("CREATE MATERIALIZED VIEW requires a target name")
	}
	schema, err := c.resolveTargetSchema(into.Rel.Schemaname)
	if err != nil {
		return err
	}
	name := into.Rel.Relname
	if c.relationNameTaken(schema, name) {
		if stmt.IfNotExists {
			return nil
		}
		return errDuplicateTable(name)
	}

	sel, ok := stmt.Query.(*nodes.SelectStmt)
	if !ok {
		return errInvalidParameterValue("CREATE MATERIALIZED VIEW requires a SELECT query")
	}
	query, err := c.analyzeSelectStmt(sel)
	if err != nil {
		return err
	}
	if into.ColNames != nil {
		targets, names := nonJunkTargetEntries(query.TargetList), stringListItems(into.ColNames)
		if len(names) != len(targets) {
			return &Error{
				Code:    CodeSyntaxError,
				Message: fmt.Sprintf("CREATE MATERIALIZED VIEW specifies %d column names, but query produces %d columns", len(names), len(targets)),
			}
		}
		for i, n := range names {
			targets[i].ResName = n
		}
	}

	kind := RelationKindMaterializedView
	if stmt.Objtype == nodes.OBJECT_TABLE {
		kind = RelationKindTable
	}
	return c.addRelation(schema, name, kind, queryColumns(query), query)
}
