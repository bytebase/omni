package analysis

import (
	"slices"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/ast"
)

// statementTypes returns the type of the statement followed by the types of its
// data-modifying CTEs, each type once. EXPLAIN ANALYZE takes the types of the
// statement it runs. A statement the classifier does not name adds none.
func statementTypes(node ast.Node) []analysis.StatementType {
	node, _ = UnwrapExplainAnalyze(node, "")
	var types []analysis.StatementType
	add := func(statementType analysis.StatementType) {
		if statementType != analysis.StatementTypeUnspecified && !slices.Contains(types, statementType) {
			types = append(types, statementType)
		}
	}
	add(classifyStatementType(node))
	if with := getWithClause(node); with != nil && with.Ctes != nil {
		for _, item := range with.Ctes.Items {
			if cte, ok := item.(*ast.CommonTableExpr); ok {
				add(classifyStatementType(cte.Ctequery))
			}
		}
	}
	return types
}

// classifyStatementType returns the statement type for an omni AST node.
func classifyStatementType(node ast.Node) analysis.StatementType {
	switch n := node.(type) {
	// DDL - CREATE
	case *ast.CreateStmt:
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
	case *ast.CreateTrigStmt:
		return analysis.CreateTrigger
	case *ast.CreateExtensionStmt:
		return analysis.CreateExtension
	case *ast.CreatedbStmt:
		return analysis.CreateDatabase
	case *ast.DefineStmt:
		if n.Kind == ast.OBJECT_TYPE {
			return analysis.CreateType
		}
		return analysis.StatementTypeUnspecified
	case *ast.CreateEnumStmt:
		return analysis.CreateType
	case *ast.CreateTableAsStmt:
		if n.Objtype == ast.OBJECT_MATVIEW {
			return analysis.CreateView
		}
		return analysis.CreateTable
	case *ast.SelectStmt:
		if hasIntoClause(n) {
			return analysis.CreateTable
		}
		return analysis.StatementTypeUnspecified

	// DDL - DROP
	case *ast.DropStmt:
		return getDropStatementTypeFrom(n)
	case *ast.DropdbStmt:
		return analysis.DropDatabase
	case *ast.TruncateStmt:
		return analysis.Truncate

	// DDL - ALTER
	case *ast.AlterTableStmt:
		if ast.ObjectType(n.ObjType) == ast.OBJECT_VIEW {
			return analysis.AlterView
		}
		return analysis.AlterTable
	case *ast.AlterSeqStmt:
		return analysis.AlterSequence
	case *ast.AlterEnumStmt:
		return analysis.AlterType

	// DDL - RENAME
	case *ast.RenameStmt:
		return getRenameStatementType(n)

	// DDL - COMMENT
	case *ast.CommentStmt:
		return analysis.Comment

	// DDL - DROP FUNCTION (AlterFunctionStmt with drop action, or separate node)
	case *ast.AlterFunctionStmt:
		// This is ALTER FUNCTION, not DROP FUNCTION. Not classified in original code.
		return analysis.StatementTypeUnspecified

	// DML
	case *ast.InsertStmt:
		return analysis.Insert
	case *ast.UpdateStmt:
		return analysis.Update
	case *ast.DeleteStmt:
		return analysis.Delete
	case *ast.MergeStmt:
		return analysis.Merge

	// A procedure, DO block or prepared statement runs code this classifier does not look into.
	case *ast.CallStmt, *ast.DoStmt, *ast.ExecuteStmt:
		return analysis.Execute

	default:
		return analysis.StatementTypeUnspecified
	}
}

// getDropStatementTypeFrom determines the specific DROP statement type from omni AST.
func getDropStatementTypeFrom(n *ast.DropStmt) analysis.StatementType {
	objType := ast.ObjectType(n.RemoveType)
	switch objType {
	case ast.OBJECT_TABLE:
		return analysis.DropTable
	case ast.OBJECT_VIEW:
		return analysis.DropView
	case ast.OBJECT_MATVIEW:
		// DROP MATERIALIZED VIEW holds data — treat as DROP_TABLE for risk assessment.
		return analysis.DropTable
	case ast.OBJECT_INDEX:
		return analysis.DropIndex
	case ast.OBJECT_SEQUENCE:
		return analysis.DropSequence
	case ast.OBJECT_SCHEMA:
		return analysis.DropSchema
	case ast.OBJECT_EXTENSION:
		return analysis.DropExtension
	case ast.OBJECT_TYPE:
		return analysis.DropType
	case ast.OBJECT_TRIGGER:
		return analysis.DropTrigger
	case ast.OBJECT_FUNCTION:
		return analysis.DropFunction
	default:
		return analysis.StatementTypeUnspecified
	}
}

// getRenameStatementType determines the statement type for a RenameStmt.
func getRenameStatementType(n *ast.RenameStmt) analysis.StatementType {
	switch n.RenameType {
	case ast.OBJECT_INDEX:
		return analysis.RenameIndex
	case ast.OBJECT_SCHEMA:
		return analysis.RenameSchema
	case ast.OBJECT_SEQUENCE:
		return analysis.RenameSequence
	case ast.OBJECT_VIEW:
		return analysis.AlterView
	case ast.OBJECT_TABLE, ast.OBJECT_COLUMN, ast.OBJECT_TABCONSTRAINT:
		// RENAME TABLE, RENAME COLUMN, RENAME CONSTRAINT all return ALTER_TABLE
		// Check RelationType for VIEW
		if n.RelationType == ast.OBJECT_VIEW {
			return analysis.AlterView
		}
		return analysis.AlterTable
	default:
		return analysis.StatementTypeUnspecified
	}
}
