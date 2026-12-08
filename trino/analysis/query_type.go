package analysis

import (
	"github.com/bytebase/omni/trino/ast"
	"github.com/bytebase/omni/trino/parser"
)

// QueryTypeOf returns the QueryType of one parsed Trino statement and whether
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
func QueryTypeOf(node ast.Node) (QueryType, bool) {
	switch n := node.(type) {
	case *parser.QueryStmt, *parser.WithFunctionStmt:
		return Select, false
	case *parser.SetSessionStmt, *parser.ResetSessionStmt,
		*parser.SetSessionAuthorizationStmt, *parser.ResetSessionAuthorizationStmt,
		*parser.SetPathStmt, *parser.SetRoleStmt, *parser.SetTimeZoneStmt,
		*parser.UseStmt:
		return Select, false

	case *parser.ShowStmt,
		*parser.DescribeInputStmt, *parser.DescribeOutputStmt:
		return SelectInfoSchema, false
	case *parser.BranchStmt:
		if n.Kind == parser.BranchShow {
			return SelectInfoSchema, false
		}
		return DDL, false

	case *parser.ExplainStmt:
		if n.Analyze {
			innerType, _ := QueryTypeOf(n.Statement)
			return innerType, true
		}
		return Explain, false

	case *parser.InsertStmt, *parser.UpdateStmt, *parser.DeleteStmt,
		*parser.MergeStmt, *parser.TruncateStmt,
		*parser.RefreshMaterializedViewStmt, *parser.AnalyzeStmt,
		*parser.CallStmt,
		*parser.StartTransactionStmt, *parser.CommitStmt, *parser.RollbackStmt,
		*parser.PrepareStmt, *parser.ExecuteStmt, *parser.ExecuteImmediateStmt,
		*parser.DeallocateStmt:
		return DML, false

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
		return DDL, false
	}
	return Unknown, false
}

// queryTypeFromText parses statement and classifies its single top-level
// statement, applying the legacy statement-text system-schema promotion: a
// Select that references a Trino system/metadata schema becomes
// SelectInfoSchema. EXPLAIN over such a query is likewise promoted.
//
// On parse failure or empty/multi input it returns Unknown.
func queryTypeFromText(statement string) QueryType {
	file, err := parser.Parse(statement)
	if err != nil || file == nil || len(file.Stmts) == 0 {
		return Unknown
	}
	qt, _ := QueryTypeOf(file.Stmts[0])
	switch qt {
	case Select, Explain:
		if hasSystemSchema(statement) {
			return SelectInfoSchema
		}
	default:
	}
	return qt
}

// IsReadOnlyStatement reports whether the given AST node is a read-only Trino
// statement (SELECT family, EXPLAIN, SHOW/DESCRIBE, session-state).
func IsReadOnlyStatement(node ast.Node) bool {
	queryType, _ := QueryTypeOf(node)
	return queryType == Select ||
		queryType == Explain ||
		queryType == SelectInfoSchema
}

// IsDataChangingStatement reports whether the node is a DML statement.
func IsDataChangingStatement(node ast.Node) bool {
	queryType, _ := QueryTypeOf(node)
	return queryType == DML
}

// IsSchemaChangingStatement reports whether the node is a DDL statement.
func IsSchemaChangingStatement(node ast.Node) bool {
	queryType, _ := QueryTypeOf(node)
	return queryType == DDL
}
