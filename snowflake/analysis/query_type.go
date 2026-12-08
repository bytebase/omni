package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/ast"
)

// QueryType is the permission class of a statement. The values mirror
// Bytebase's base.QueryType.
type QueryType = analysis.QueryType

const (
	// QueryTypeUnknown is no statement: nil, or a node that is not one.
	// Bytebase's SQL service denies it before execution.
	QueryTypeUnknown = analysis.QueryTypeUnknown
	// Select is a read-only query.
	Select = analysis.Select
	// Explain is an EXPLAIN statement.
	Explain = analysis.Explain
	// SelectInfoSchema reads system metadata: SHOW and DESCRIBE.
	SelectInfoSchema = analysis.SelectInfoSchema
	// DDL changes schema.
	DDL = analysis.DDL
	// DML changes table data.
	DML = analysis.DML
)

// QueryTypeOf classifies one parsed statement. Every statement node is named
// in a case, so only nil or a non-statement node is QueryTypeUnknown:
//
//   - SELECT and set operations are Select, and so are the session commands
//     USE, SET and UNSET.
//   - SHOW, DESCRIBE and LIST (a stage's file listing) are SelectInfoSchema,
//     except that a result pipe (SHOW ... ->> <query>) takes the piped
//     query's type.
//   - stmt ->> <query> takes its source statement's type when the source
//     writes, and the query's otherwise, since both run.
//   - EXPLAIN is Explain whatever it plans; Snowflake never runs the plan.
//   - Statements that change data or have any other effect are DML: INSERT,
//     UPDATE, DELETE, MERGE, TRUNCATE, every COPY, PUT, GET (it writes files
//     on the client), REMOVE, transaction control, CALL, every EXECUTE, and
//     Snowflake Scripting blocks and statements, whose effect is the code
//     they run.
//   - Statements that change objects, privileges or configuration are DDL:
//     every CREATE, ALTER (ALTER SESSION among them), DROP and UNDROP,
//     COMMENT, GRANT and REVOKE.
func QueryTypeOf(node ast.Node) QueryType {
	switch n := node.(type) {
	case *ast.SelectStmt, *ast.SetOperationStmt,
		*ast.UseStmt, *ast.SetStmt, *ast.UnsetStmt:
		return Select

	case *ast.ShowStmt:
		// Classify a piped SHOW by its query, so the query is checked and
		// masked as one instead of passing as metadata access.
		if n.Pipe != nil {
			return QueryTypeOf(n.Pipe)
		}
		return SelectInfoSchema
	case *ast.DescribeStmt, *ast.ListStmt:
		return SelectInfoSchema

	case *ast.ResultScanStmt:
		if source := QueryTypeOf(n.Source); source == DML || source == DDL {
			return source
		}
		return QueryTypeOf(n.Query)

	case *ast.ExplainStmt:
		return Explain

	case *ast.InsertStmt, *ast.InsertMultiStmt, *ast.UpdateStmt, *ast.DeleteStmt,
		*ast.MergeStmt, *ast.TruncateStmt,
		*ast.CopyIntoTableStmt, *ast.CopyIntoLocationStmt, *ast.CopyFilesStmt,
		*ast.PutStmt, *ast.GetStmt, *ast.RemoveStmt,
		*ast.BeginStmt, *ast.CommitStmt, *ast.RollbackStmt,
		*ast.CallStmt, *ast.ExecuteImmediateStmt, *ast.ExecuteTaskStmt, *ast.ExecuteAlertStmt:
		return DML

	case *ast.ScriptBlockStmt, *ast.ScriptAssignStmt, *ast.ScriptLetStmt,
		*ast.ScriptIfStmt, *ast.ScriptCaseStmt, *ast.ScriptForStmt,
		*ast.ScriptWhileStmt, *ast.ScriptRepeatStmt, *ast.ScriptLoopStmt,
		*ast.ScriptBreakStmt, *ast.ScriptContinueStmt, *ast.ScriptReturnStmt,
		*ast.ScriptOpenStmt, *ast.ScriptFetchStmt, *ast.ScriptCloseStmt, *ast.ScriptRaiseStmt:
		// A USE inside a block, perhaps run conditionally, switches the
		// database of the statements after the block in a way the span
		// cannot follow.
		if holdsUse(n) {
			return QueryTypeUnknown
		}
		return DML

	case *ast.ObjectStmt:
		// EXECUTE [ INFERENCE ] JOB SERVICE, EXECUTE NOTEBOOK and EXECUTE of a
		// dbt or DCM project or a code bundle run the object; CREATE and ALTER
		// change it.
		if n.Verb == "EXECUTE" {
			return DML
		}
		return DDL

	case *ast.CommentStmt, *ast.GrantStmt, *ast.RevokeStmt,
		*ast.CreateTableStmt, *ast.AlterTableStmt,
		*ast.CreateDatabaseStmt, *ast.AlterDatabaseStmt, *ast.DropDatabaseStmt, *ast.UndropDatabaseStmt,
		*ast.CreateSchemaStmt, *ast.AlterSchemaStmt, *ast.DropSchemaStmt, *ast.UndropSchemaStmt,
		*ast.DropStmt, *ast.UndropStmt,
		*ast.CreateViewStmt, *ast.CreateMaterializedViewStmt, *ast.AlterViewStmt, *ast.AlterMaterializedViewStmt,
		*ast.CreateStageStmt, *ast.AlterStageStmt,
		*ast.CreateFileFormatStmt, *ast.AlterFileFormatStmt,
		*ast.CreateIntegrationStmt, *ast.AlterIntegrationStmt,
		*ast.CreateReplicationGroupStmt, *ast.AlterReplicationGroupStmt,
		*ast.CreateAccountStmt, *ast.AlterAccountStmt,
		*ast.CreateShareStmt, *ast.AlterShareStmt,
		*ast.CreateTagStmt, *ast.AlterTagStmt,
		*ast.CreateSemanticViewStmt, *ast.AlterSemanticViewStmt,
		*ast.CreateDatasetStmt, *ast.AlterDatasetStmt,
		*ast.CreatePipeStmt, *ast.AlterPipeStmt,
		*ast.CreateStreamStmt, *ast.AlterStreamStmt,
		*ast.CreateTaskStmt, *ast.AlterTaskStmt,
		*ast.CreateAlertStmt, *ast.AlterAlertStmt,
		*ast.CreateRoleStmt, *ast.AlterRoleStmt,
		*ast.CreateUserStmt, *ast.AlterUserStmt,
		*ast.CreatePolicyStmt, *ast.AlterPolicyStmt,
		*ast.CreateRoutineStmt, *ast.CreateAiFunctionStmt, *ast.AlterRoutineStmt,
		*ast.CreateDynamicTableStmt, *ast.AlterDynamicTableStmt,
		*ast.CreateExternalTableStmt, *ast.AlterExternalTableStmt,
		*ast.CreateEventTableStmt,
		*ast.CreateSequenceStmt, *ast.AlterSequenceStmt,
		*ast.CreateWarehouseStmt, *ast.AlterWarehouseStmt,
		*ast.CreateNetworkRuleStmt, *ast.AlterNetworkRuleStmt,
		*ast.AlterSessionStmt:
		return DDL
	}
	return QueryTypeUnknown
}

// holdsUse reports whether a USE statement is nested in node.
func holdsUse(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if _, ok := n.(*ast.UseStmt); ok {
			found = true
		}
		return !found
	})
	return found
}
