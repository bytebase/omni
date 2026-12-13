package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mssql/ast"
)

// statementTypeOf returns the type of a statement. A statement the switch does
// not name is StatementTypeUnspecified.
func statementTypeOf(node ast.Node) analysis.StatementType {
	switch n := node.(type) {
	case *ast.AlterDatabaseStmt:
		return analysis.AlterDatabase
	case *ast.AlterIndexStmt:
		return analysis.AlterIndex
	case *ast.AlterTableStmt:
		return analysis.AlterTable
	case *ast.CreateDatabaseStmt:
		return analysis.CreateDatabase
	case *ast.CreateIndexStmt:
		return analysis.CreateIndex
	case *ast.CreateSchemaStmt:
		return analysis.CreateSchema
	case *ast.CreateTableStmt:
		return analysis.CreateTable
	case *ast.CreateViewStmt:
		return analysis.CreateView
	case *ast.DropStmt:
		switch n.ObjectType {
		case ast.DropDatabase:
			return analysis.DropDatabase
		case ast.DropIndex:
			return analysis.DropIndex
		case ast.DropSchema:
			return analysis.DropSchema
		case ast.DropTable:
			return analysis.DropTable
		case ast.DropView:
			return analysis.DropView
		default:
		}
	case *ast.TruncateStmt:
		return analysis.Truncate
	case *ast.DeleteStmt:
		return analysis.Delete
	case *ast.InsertStmt:
		return analysis.Insert
	case *ast.UpdateStmt:
		return analysis.Update
	case *ast.ExecStmt:
		return analysis.Execute
	default:
	}
	return analysis.StatementTypeUnspecified
}

var _ analysis.StatementClassifier = Engine

// StatementTypes returns the statement's one type. A statement without a node,
// or one statementTypeOf does not name, is StatementTypeUnspecified rather than
// nothing, so a caller cannot read the script as holding only what it named.
func (engine) StatementTypes(statement analysis.ParsedStatement) []analysis.StatementType {
	node, _ := statement.Node.(ast.Node)
	return []analysis.StatementType{statementTypeOf(node)}
}
