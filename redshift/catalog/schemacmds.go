package catalog

import (
	"strings"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// CreateSchemaCommand creates a schema.
//
// pg: src/backend/commands/schemacmds.c — CreateSchemaCommand
func (c *Catalog) CreateSchemaCommand(stmt *nodes.CreateSchemaStmt) error {
	name := stmt.Schemaname
	if strings.HasPrefix(name, "pg_") {
		return &Error{
			Code:    CodeReservedName,
			Message: "unacceptable schema name \"" + name + "\"\nDetail: The prefix \"pg_\" is reserved for system schemas.",
		}
	}
	if c.schemaByName[name] != nil {
		if stmt.IfNotExists {
			return nil
		}
		return errDuplicateSchema(name)
	}
	c.addSchema(c.oidGen.Next(), name)
	return nil
}
