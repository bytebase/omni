package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/trino/ast"
	"github.com/bytebase/omni/trino/parser"
)

// queryTypeOf returns the QueryType of one parsed Trino statement and whether
// it is an EXPLAIN ANALYZE. Every statement node is named in a case, so only
// nil or a non-statement node is Unknown:
//
//   - Queries are Select, and so are the session statements: USE and the
//     SET/RESET family, which rebind the session rather than read or write.
//   - SHOW, SHOW BRANCHES and DESCRIBE INPUT/OUTPUT are SelectInfoSchema.
//   - A plain EXPLAIN is Explain and never executes. EXPLAIN ANALYZE executes
//     the inner statement (oracle-confirmed: Trino 481 runs it), so it returns
//     the inner statement's type with analyze true; a caller that gates
//     writes on read-only-ness must refuse an analyzed non-SELECT.
//   - Statements that change data or have any other effect are DML: INSERT,
//     UPDATE, DELETE, MERGE, TRUNCATE, REFRESH MATERIALIZED VIEW, ANALYZE
//     (it writes table statistics), CALL, transaction control, and the
//     prepared-statement family, whose EXECUTE runs a statement this one
//     cannot see.
//   - Statements that change objects, privileges or roles are DDL.
func queryTypeOf(node ast.Node) (analysis.QueryType, bool) {
	switch n := node.(type) {
	case *parser.QueryStmt, *parser.WithFunctionStmt:
		return analysis.Select, false
	case *parser.SetSessionStmt, *parser.ResetSessionStmt,
		*parser.SetSessionAuthorizationStmt, *parser.ResetSessionAuthorizationStmt,
		*parser.SetPathStmt, *parser.SetRoleStmt, *parser.SetTimeZoneStmt,
		*parser.UseStmt:
		return analysis.Select, false

	case *parser.ShowStmt,
		*parser.DescribeInputStmt, *parser.DescribeOutputStmt:
		return analysis.SelectInfoSchema, false
	case *parser.BranchStmt:
		if n.Kind == parser.BranchShow {
			return analysis.SelectInfoSchema, false
		}
		return analysis.DDL, false

	case *parser.ExplainStmt:
		if n.Analyze {
			innerType, _ := queryTypeOf(n.Statement)
			return innerType, true
		}
		return analysis.Explain, false

	case *parser.InsertStmt, *parser.UpdateStmt, *parser.DeleteStmt,
		*parser.MergeStmt, *parser.TruncateStmt,
		*parser.RefreshMaterializedViewStmt, *parser.AnalyzeStmt,
		*parser.CallStmt,
		*parser.StartTransactionStmt, *parser.CommitStmt, *parser.RollbackStmt,
		*parser.PrepareStmt, *parser.ExecuteStmt, *parser.ExecuteImmediateStmt,
		*parser.DeallocateStmt:
		return analysis.DML, false

	case *parser.CreateTableStmt, *parser.CreateTableAsStmt, *parser.AlterTableStmt,
		*parser.CreateSchemaStmt, *parser.AlterSchemaStmt,
		*parser.CreateViewStmt, *parser.AlterViewStmt,
		*parser.CreateMaterializedViewStmt, *parser.AlterMaterializedViewStmt,
		*parser.DropStmt,
		*parser.CreateCatalogStmt, *parser.DropCatalogStmt,
		*parser.CreateFunctionStmt, *parser.DropFunctionStmt,
		*parser.CommentStmt,
		*parser.CreateRoleStmt, *parser.DropRoleStmt,
		*parser.GrantPrivStmt, *parser.RevokePrivStmt, *parser.DenyStmt,
		*parser.GrantRolesStmt, *parser.RevokeRolesStmt:
		return analysis.DDL, false
	}
	return analysis.QueryTypeUnknown, false
}

// queryTypeFromText parses statement and classifies its single top-level
// statement, applying the legacy statement-text system-schema promotion: a
// Select that references a Trino system/metadata schema becomes
// SelectInfoSchema. EXPLAIN over such a query is likewise promoted.
//
// On parse failure or empty/multi input it returns Unknown.
func queryTypeFromText(statement string) analysis.QueryType {
	file, err := parser.Parse(statement)
	if err != nil || file == nil || len(file.Stmts) == 0 {
		return analysis.QueryTypeUnknown
	}
	qt, _ := queryTypeOf(file.Stmts[0])
	switch qt {
	case analysis.Select, analysis.Explain:
		if hasSystemSchema(statement) {
			return analysis.SelectInfoSchema
		}
	default:
	}
	return qt
}

// isReadOnlyStatement reports whether the given AST node is a read-only Trino
// statement (SELECT family, EXPLAIN, SHOW/DESCRIBE, session-state).
func isReadOnlyStatement(node ast.Node) bool {
	queryType, _ := queryTypeOf(node)
	return queryType == analysis.Select ||
		queryType == analysis.Explain ||
		queryType == analysis.SelectInfoSchema
}

// isDataChangingStatement reports whether the node is a DML statement.
func isDataChangingStatement(node ast.Node) bool {
	queryType, _ := queryTypeOf(node)
	return queryType == analysis.DML
}

// isSchemaChangingStatement reports whether the node is a DDL statement.
func isSchemaChangingStatement(node ast.Node) bool {
	queryType, _ := queryTypeOf(node)
	return queryType == analysis.DDL
}
