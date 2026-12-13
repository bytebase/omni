package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oceanbase/ast"
)

// StatementTypeOf returns the type of a statement. A statement the switch does
// not name is StatementTypeUnspecified.
func StatementTypeOf(node ast.Node) analysis.StatementType {
	switch n := node.(type) {
	// CREATE
	case *ast.CreateDatabaseStmt:
		return analysis.CreateDatabase
	case *ast.CreateTableStmt:
		return analysis.CreateTable
	case *ast.CreateIndexStmt:
		return analysis.CreateIndex
	case *ast.CreateViewStmt:
		return analysis.CreateView
	case *ast.CreateMaterializedViewStmt:
		return analysis.CreateView
	case *ast.CreateEventStmt:
		return analysis.CreateEvent
	case *ast.CreateTriggerStmt:
		return analysis.CreateTrigger
	case *ast.CreateFunctionStmt:
		if n.IsProcedure {
			return analysis.CreateProcedure
		}
		return analysis.CreateFunction

	// DROP
	case *ast.DropDatabaseStmt:
		return analysis.DropDatabase
	case *ast.DropTableStmt:
		return analysis.DropTable
	case *ast.DropIndexStmt:
		return analysis.DropIndex
	case *ast.DropViewStmt:
		return analysis.DropView
	case *ast.DropEventStmt:
		return analysis.DropEvent
	case *ast.DropTriggerStmt:
		return analysis.DropTrigger
	case *ast.DropRoutineStmt:
		if n.IsProcedure {
			return analysis.DropProcedure
		}
		return analysis.DropFunction

	// ALTER
	case *ast.AlterTableStmt:
		return analysis.AlterTable
	case *ast.AlterDatabaseStmt:
		return analysis.AlterDatabase
	case *ast.AlterViewStmt:
		return analysis.AlterView
	case *ast.AlterMaterializedViewStmt:
		return analysis.AlterView
	case *ast.AlterEventStmt:
		return analysis.AlterEvent

	// OTHER DDL
	case *ast.TruncateStmt:
		return analysis.Truncate
	case *ast.RenameTableStmt:
		return analysis.Rename

	// DML
	case *ast.InsertStmt:
		return analysis.Insert
	case *ast.UpdateStmt:
		return analysis.Update
	case *ast.DeleteStmt:
		return analysis.Delete

	// A procedure call or a prepared statement runs code the statement text does
	// not show. PREPARE only defines the statement, so it stays unclassified.
	case *ast.CallStmt, *ast.ExecuteStmt:
		return analysis.Execute

	default:
		return analysis.StatementTypeUnspecified
	}
}

var _ analysis.StatementClassifier = Engine

// StatementTypes returns the statement's one type. A statement without a node,
// or one StatementTypeOf does not name, is StatementTypeUnspecified rather than
// nothing, so a caller cannot read the script as holding only what it named.
func (engine) StatementTypes(statement analysis.ParsedStatement) []analysis.StatementType {
	node, _ := statement.Node.(ast.Node)
	return []analysis.StatementType{StatementTypeOf(node)}
}
