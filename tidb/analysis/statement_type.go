package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/tidb/ast"
)

// StatementTypeOf returns the type of a statement.
func StatementTypeOf(stmt ast.Node) analysis.StatementType {
	switch stmt.(type) {
	// DDL statements
	case *ast.CreateDatabaseStmt:
		return analysis.CreateDatabase
	case *ast.CreateTableStmt:
		return analysis.CreateTable
	case *ast.CreateViewStmt:
		return analysis.CreateView
	case *ast.CreateIndexStmt:
		return analysis.CreateIndex

	case *ast.DropDatabaseStmt:
		return analysis.DropDatabase
	case *ast.DropTableStmt:
		return analysis.DropTable
	case *ast.DropViewStmt:
		return analysis.DropView
	case *ast.DropIndexStmt:
		return analysis.DropIndex

	case *ast.AlterDatabaseStmt:
		return analysis.AlterDatabase
	case *ast.AlterTableStmt:
		return analysis.AlterTable

	case *ast.TruncateStmt:
		return analysis.Truncate
	case *ast.RenameTableStmt:
		return analysis.Rename

	// DML statements
	case *ast.DeleteStmt:
		return analysis.Delete
	case *ast.InsertStmt:
		return analysis.Insert
	case *ast.UpdateStmt:
		return analysis.Update

	// A procedure call or a prepared statement runs code the statement text does
	// not show. PREPARE only defines the statement, so it stays unclassified.
	case *ast.CallStmt, *ast.ExecuteStmt:
		return analysis.Execute
	}

	return analysis.StatementTypeUnspecified
}

var _ analysis.StatementClassifier = Engine

// StatementTypes returns the statement's one type. A statement without a node,
// or one StatementTypeOf does not name, is StatementTypeUnspecified rather than
// nothing, so a caller cannot read the script as holding only what it named.
func (engine) StatementTypes(statement analysis.ParsedStatement) []analysis.StatementType {
	node, _ := statement.Node.(ast.Node)
	return []analysis.StatementType{StatementTypeOf(node)}
}
