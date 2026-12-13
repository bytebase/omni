package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift/ast"
)

// statementTypeOf returns the type of a statement. A statement this switch does
// not name is StatementTypeUnspecified.
func statementTypeOf(node ast.Node) analysis.StatementType {
	switch n := node.(type) {
	case *ast.CreateStmt:
		return analysis.CreateTable
	case *ast.CreateTableAsStmt:
		if ast.ObjectType(n.Objtype) == ast.OBJECT_MATVIEW {
			return analysis.CreateView
		}
		return analysis.CreateTable
	case *ast.ViewStmt:
		return analysis.CreateView
	case *ast.IndexStmt:
		return analysis.CreateIndex
	case *ast.CreateSeqStmt:
		return analysis.CreateSequence
	case *ast.CreateSchemaStmt:
		return analysis.CreateSchema
	case *ast.CreateFunctionStmt:
		return analysis.CreateFunction
	case *ast.CreatedbStmt:
		return analysis.CreateDatabase
	case *ast.DropdbStmt:
		return analysis.DropDatabase
	case *ast.DropStmt:
		return dropStatementType(ast.ObjectType(n.RemoveType))
	case *ast.AlterTableStmt:
		if ast.ObjectType(n.ObjType) == ast.OBJECT_VIEW || ast.ObjectType(n.ObjType) == ast.OBJECT_MATVIEW {
			return analysis.AlterView
		}
		return analysis.AlterTable
	case *ast.AlterSeqStmt:
		return analysis.AlterSequence
	case *ast.RenameStmt:
		return renameStatementType(n.RenameType)
	case *ast.CommentStmt:
		return analysis.Comment
	case *ast.TruncateStmt:
		return analysis.Truncate
	case *ast.InsertStmt:
		return analysis.Insert
	case *ast.UpdateStmt:
		return analysis.Update
	case *ast.DeleteStmt:
		return analysis.Delete
	case *ast.MergeStmt:
		return analysis.Merge
	// A procedure or prepared statement runs code this classifier does not look
	// into. Redshift has no DO.
	case *ast.CallStmt, *ast.ExecuteStmt:
		return analysis.Execute
	case *ast.RedshiftObjectStmt:
		return redshiftObjectStatementType(n.Command, n.ObjectType)
	default:
		return analysis.StatementTypeUnspecified
	}
}

func dropStatementType(objectType ast.ObjectType) analysis.StatementType {
	switch objectType {
	case ast.OBJECT_TABLE:
		return analysis.DropTable
	case ast.OBJECT_VIEW:
		return analysis.DropView
	case ast.OBJECT_MATVIEW:
		return analysis.DropTable
	case ast.OBJECT_SCHEMA:
		return analysis.DropSchema
	case ast.OBJECT_INDEX:
		return analysis.DropIndex
	case ast.OBJECT_SEQUENCE:
		return analysis.DropSequence
	case ast.OBJECT_FUNCTION:
		return analysis.DropFunction
	default:
		return analysis.StatementTypeUnspecified
	}
}

func renameStatementType(objectType ast.ObjectType) analysis.StatementType {
	switch objectType {
	case ast.OBJECT_INDEX:
		return analysis.RenameIndex
	case ast.OBJECT_SCHEMA:
		return analysis.RenameSchema
	case ast.OBJECT_SEQUENCE:
		return analysis.RenameSequence
	case ast.OBJECT_VIEW, ast.OBJECT_MATVIEW:
		return analysis.AlterView
	case ast.OBJECT_TABLE:
		return analysis.AlterTable
	default:
		return analysis.StatementTypeUnspecified
	}
}

func redshiftObjectStatementType(command, objectType string) analysis.StatementType {
	switch strings.ToLower(command) {
	case "create":
		switch strings.ToLower(objectType) {
		case "database":
			return analysis.CreateDatabase
		case "schema", "external schema":
			return analysis.CreateSchema
		default:
			return analysis.StatementTypeUnspecified
		}
	case "alter":
		switch strings.ToLower(objectType) {
		case "database":
			return analysis.AlterDatabase
		case "index":
			return analysis.AlterIndex
		case "sequence":
			return analysis.AlterSequence
		case "table":
			return analysis.AlterTable
		case "view", "external view", "materialized view":
			return analysis.AlterView
		default:
			return analysis.StatementTypeUnspecified
		}
	case "drop":
		switch strings.ToLower(objectType) {
		case "database":
			return analysis.DropDatabase
		case "schema", "external schema":
			return analysis.DropSchema
		default:
			return analysis.StatementTypeUnspecified
		}
	default:
		return analysis.StatementTypeUnspecified
	}
}

var _ analysis.StatementClassifier = Engine

// StatementTypes returns the statement's type, or nothing for a statement
// without a node or one statementTypeOf does not name.
func (engine) StatementTypes(statement analysis.ParsedStatement) []analysis.StatementType {
	node, ok := statement.Node.(ast.Node)
	if !ok {
		return nil
	}
	if statementType := statementTypeOf(node); statementType != analysis.StatementTypeUnspecified {
		return []analysis.StatementType{statementType}
	}
	return nil
}
