package analysis

import (
	"slices"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser/statements"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"

	"github.com/bytebase/omni/analysis"
)

// StatementTypesFromParsed returns the StatementTypes of opaque
// ParsedStatement values, keeping cockroachdb-parser types out of callers.
func StatementTypesFromParsed(stmts []ParsedStatement) []analysis.StatementType {
	return StatementTypes(unwrapStatements(stmts))
}

// StatementTypes returns the type of each statement that has one, in order,
// each followed by the types of the mutations in its CTEs and statement
// sources, each type once per statement. EXPLAIN ANALYZE takes the types of
// the statement it runs. A statement the classifier does not name adds none.
func StatementTypes(stmts statements.Statements) []analysis.StatementType {
	var statementTypes []analysis.StatementType
	for _, parsed := range stmts {
		var types []analysis.StatementType
		add := func(statementType analysis.StatementType) {
			if statementType != analysis.StatementTypeUnspecified && !slices.Contains(types, statementType) {
				types = append(types, statementType)
			}
		}
		stmt := parsed.AST
		// EXPLAIN ANALYZE executes the statement it explains.
		if explain, ok := stmt.(*tree.ExplainAnalyze); ok {
			stmt = explain.Statement
		}
		add(getStatementType(stmt))
		if createTable, ok := stmt.(*tree.CreateTable); ok && createTable.AsSource != nil {
			stmt = createTable.AsSource
		}
		for _, mutationType := range getMutationTypes(stmt) {
			add(mutationType)
		}
		statementTypes = append(statementTypes, types...)
	}
	return statementTypes
}

func getStatementType(stmt tree.Statement) analysis.StatementType {
	switch n := stmt.(type) {
	case *tree.CreateDatabase:
		return analysis.CreateDatabase
	case *tree.CreateTable:
		return analysis.CreateTable
	case *tree.CreateView:
		return analysis.CreateView
	case *tree.CreateIndex:
		return analysis.CreateIndex
	case *tree.CreateSequence:
		return analysis.CreateSequence
	case *tree.CreateSchema:
		return analysis.CreateSchema
	case *tree.CreateRoutine:
		// Procedures are functions here, as PostgreSQL classifies CREATE PROCEDURE.
		return analysis.CreateFunction
	case *tree.CreateTrigger:
		return analysis.CreateTrigger
	case *tree.CreateExtension:
		return analysis.CreateExtension
	case *tree.CreateType:
		return analysis.CreateType

	case *tree.DropDatabase:
		return analysis.DropDatabase
	case *tree.DropTable:
		return analysis.DropTable
	case *tree.DropView:
		// A materialized view holds data, so dropping one is as risky as dropping a table.
		if n.IsMaterialized {
			return analysis.DropTable
		}
		return analysis.DropView
	case *tree.DropIndex:
		return analysis.DropIndex
	case *tree.DropSequence:
		return analysis.DropSequence
	case *tree.DropSchema:
		return analysis.DropSchema
	case *tree.DropType:
		return analysis.DropType
	case *tree.DropTrigger:
		return analysis.DropTrigger
	case *tree.DropRoutine:
		return analysis.DropFunction
	case *tree.Truncate:
		return analysis.Truncate

	case *tree.RenameDatabase, *tree.AlterDatabaseOwner, *tree.ReparentDatabase,
		*tree.AlterDatabaseAddRegion, *tree.AlterDatabaseDropRegion, *tree.AlterDatabasePrimaryRegion,
		*tree.AlterDatabaseSurvivalGoal, *tree.AlterDatabasePlacement, *tree.AlterDatabaseAddSuperRegion,
		*tree.AlterDatabaseDropSuperRegion, *tree.AlterDatabaseAlterSuperRegion, *tree.AlterDatabaseSecondaryRegion,
		*tree.AlterDatabaseDropSecondaryRegion, *tree.AlterDatabaseSetZoneConfigExtension:
		return analysis.AlterDatabase
	case *tree.SetZoneConfig:
		switch {
		case n.Database != "":
			return analysis.AlterDatabase
		case n.TableOrIndex.Index != "":
			return analysis.AlterIndex
		case n.TableOrIndex.Table.ObjectName != "":
			return analysis.AlterTable
		default:
			return analysis.StatementTypeUnspecified
		}
	case *tree.AlterRoleSet:
		// ALTER DATABASE d SET parses as ALTER ROLE ALL IN DATABASE d SET, which sets the same defaults.
		if n.AllRoles && n.DatabaseName != "" {
			return analysis.AlterDatabase
		}
		return analysis.StatementTypeUnspecified
	case *tree.AlterTable, *tree.AlterTableLocality:
		return analysis.AlterTable
	case *tree.AlterTableSetSchema:
		return getRelationAlterType(n.IsView && !n.IsMaterialized, n.IsSequence)
	case *tree.AlterTableOwner:
		return getRelationAlterType(n.IsView && !n.IsMaterialized, n.IsSequence)
	case *tree.AlterIndex, *tree.AlterIndexVisible:
		return analysis.AlterIndex
	case *tree.AlterSequence:
		return analysis.AlterSequence
	case *tree.AlterType:
		return analysis.AlterType

	case *tree.RenameTable:
		switch {
		case n.IsSequence:
			return analysis.RenameSequence
		case n.IsView && !n.IsMaterialized:
			return analysis.AlterView
		default:
			return analysis.AlterTable
		}
	case *tree.RenameIndex:
		return analysis.RenameIndex
	case *tree.AlterSchema:
		if _, ok := n.Cmd.(*tree.AlterSchemaRename); ok {
			return analysis.RenameSchema
		}
		return analysis.StatementTypeUnspecified

	case *tree.CommentOnColumn, *tree.CommentOnConstraint, *tree.CommentOnDatabase, *tree.CommentOnIndex,
		*tree.CommentOnSchema, *tree.CommentOnTable, *tree.CommentOnType:
		return analysis.Comment

	case *tree.Insert:
		return analysis.Insert
	case *tree.Update:
		return analysis.Update
	case *tree.Delete:
		return analysis.Delete

	// A procedure, DO block or prepared statement runs code this classifier does not look into.
	case *tree.Call, *tree.DoBlock, *tree.Execute:
		return analysis.Execute
	default:
		return analysis.StatementTypeUnspecified
	}
}

func getRelationAlterType(isView bool, isSequence bool) analysis.StatementType {
	switch {
	case isSequence:
		return analysis.AlterSequence
	case isView:
		return analysis.AlterView
	default:
		return analysis.AlterTable
	}
}

var _ analysis.StatementClassifier = Engine

// StatementTypes returns StatementTypes of the ParsedStatement the node holds.
func (engine) StatementTypes(statement analysis.ParsedStatement) []analysis.StatementType {
	parsed, ok := statement.Node.(ParsedStatement)
	if !ok {
		return nil
	}
	return StatementTypes(statements.Statements{parsed.stmt})
}
