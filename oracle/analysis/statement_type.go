package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oracle/ast"
)

// StatementTypeOf returns the type of a statement. A statement the switch does
// not name is StatementTypeUnspecified.
func StatementTypeOf(node ast.Node) analysis.StatementType {
	switch n := node.(type) {
	case *ast.CreateTableStmt:
		return analysis.CreateTable
	case *ast.CreateIndexStmt:
		return analysis.CreateIndex
	case *ast.CreateViewStmt:
		return analysis.CreateView
	case *ast.CreateSequenceStmt:
		return analysis.CreateSequence
	case *ast.CreateSchemaStmt:
		return analysis.CreateSchema
	case *ast.CreateFunctionStmt:
		return analysis.CreateFunction
	case *ast.CreateTriggerStmt:
		return analysis.CreateTrigger
	case *ast.CreateProcedureStmt:
		return analysis.CreateProcedure
	case *ast.CreateTypeStmt:
		return analysis.CreateType
	case *ast.DropStmt:
		return dropStatementType(n.ObjectType)
	case *ast.AdminDDLStmt:
		return adminDDLStatementType(n.Action, n.ObjectType)
	case *ast.AlterTableStmt:
		return analysis.AlterTable
	case *ast.AlterIndexStmt:
		return analysis.AlterIndex
	case *ast.AlterViewStmt:
		return analysis.AlterView
	case *ast.AlterSequenceStmt:
		return analysis.AlterSequence
	case *ast.AlterTypeStmt:
		return analysis.AlterType
	case *ast.TruncateStmt:
		return analysis.Truncate
	case *ast.RenameStmt:
		return analysis.Rename
	case *ast.CommentStmt:
		return analysis.Comment
	case *ast.InsertStmt:
		return analysis.Insert
	case *ast.UpdateStmt:
		return analysis.Update
	case *ast.DeleteStmt:
		return analysis.Delete
	// An anonymous block is how Oracle runs a procedure (SQL*Plus EXEC expands to
	// one), and its body is not classified statement by statement.
	case *ast.CallStmt, *ast.PLSQLBlock:
		return analysis.Execute
	default:
		return analysis.StatementTypeUnspecified
	}
}

func adminDDLStatementType(action string, objectType ast.ObjectType) analysis.StatementType {
	if objectType != ast.OBJECT_DATABASE {
		return analysis.StatementTypeUnspecified
	}
	switch strings.ToUpper(action) {
	case "CREATE":
		return analysis.CreateDatabase
	case "ALTER":
		return analysis.AlterDatabase
	case "DROP":
		return analysis.DropDatabase
	default:
		return analysis.StatementTypeUnspecified
	}
}

func dropStatementType(objectType ast.ObjectType) analysis.StatementType {
	switch objectType {
	case ast.OBJECT_DATABASE:
		return analysis.DropDatabase
	case ast.OBJECT_TABLE:
		return analysis.DropTable
	case ast.OBJECT_VIEW, ast.OBJECT_MATERIALIZED_VIEW:
		return analysis.DropView
	case ast.OBJECT_INDEX:
		return analysis.DropIndex
	case ast.OBJECT_SEQUENCE:
		return analysis.DropSequence
	case ast.OBJECT_FUNCTION:
		return analysis.DropFunction
	case ast.OBJECT_TRIGGER:
		return analysis.DropTrigger
	case ast.OBJECT_PROCEDURE:
		return analysis.DropProcedure
	case ast.OBJECT_TYPE, ast.OBJECT_TYPE_BODY:
		return analysis.DropType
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
