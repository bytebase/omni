package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// ProcessUtility runs the statements a synced snapshot is loaded with
// (metadata_load.go): a schema, its relations and sequences, and its functions.
// Any other statement is an error.
//
// pg: src/backend/tcop/utility.c — standard_ProcessUtility
func (c *Catalog) ProcessUtility(stmt nodes.Node) error {
	switch s := stmt.(type) {
	case *nodes.CreateSchemaStmt:
		return c.CreateSchemaCommand(s)
	case *nodes.CreateStmt:
		return c.DefineRelation(s)
	case *nodes.ViewStmt:
		return c.DefineView(s)
	case *nodes.CreateSeqStmt:
		return c.DefineSequence(s)
	case *nodes.CreateFunctionStmt:
		return c.CreateFunctionStmt(s)
	case *nodes.CreateTableAsStmt:
		return c.ExecCreateTableAs(s)
	default:
		return errInvalidParameterValue(fmt.Sprintf("unsupported utility statement: %T", stmt))
	}
}
