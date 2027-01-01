package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/ast"
)

// QueryTypeOf classifies one parsed statement. Every statement node is named
// in a case, so only nil or a non-statement node is QueryTypeUnknown:
//
//   - SELECT and set operations are Select, and so are the session commands
//     USE, SET and UNSET. One that calls a procedure it defines in place, as
//     FROM (WITH p AS PROCEDURE ... CALL p()) does, is DML like the CALL.
//   - SHOW, DESCRIBE and LIST (a stage's file listing) are SelectInfoSchema.
//   - The statements of a result pipe (->>) all run, so it is DDL or DML when
//     one of them is, and Select when one of the rest is.
//   - EXPLAIN is Explain whatever it plans; Snowflake never runs the plan.
//   - Statements that change data or have any other effect are DML: INSERT,
//     UPDATE, DELETE, MERGE, TRUNCATE, every COPY, PUT, GET (it writes files
//     on the client), REMOVE, transaction control, CALL, every EXECUTE, and
//     Snowflake Scripting blocks and statements, whose effect is the code
//     they run.
//   - Statements that change objects, privileges or configuration are DDL:
//     every CREATE, ALTER (ALTER SESSION among them), DROP and UNDROP,
//     COMMENT, GRANT and REVOKE.
func QueryTypeOf(node ast.Node) analysis.QueryType {
	switch n := node.(type) {
	case *ast.SelectStmt, *ast.SetOperationStmt, *ast.QueryExpr, *ast.SetStmt:
		if holds[*ast.CallStmt](n) {
			return analysis.DML
		}
		return analysis.Select

	case *ast.UseStmt, *ast.UnsetStmt:
		return analysis.Select

	case *ast.ShowStmt, *ast.DescribeStmt, *ast.ListStmt:
		return analysis.SelectInfoSchema

	case *ast.ResultScanStmt:
		return pipeType(QueryTypeOf(n.Source), QueryTypeOf(n.Query))

	case *ast.ExplainStmt:
		return analysis.Explain

	case *ast.InsertStmt, *ast.InsertMultiStmt, *ast.UpdateStmt, *ast.DeleteStmt,
		*ast.MergeStmt, *ast.TruncateStmt,
		*ast.CopyIntoTableStmt, *ast.CopyIntoLocationStmt, *ast.CopyFilesStmt,
		*ast.PutStmt, *ast.GetStmt, *ast.RemoveStmt,
		*ast.BeginStmt, *ast.CommitStmt, *ast.RollbackStmt,
		*ast.CallStmt, *ast.ExecuteImmediateStmt, *ast.ExecuteTaskStmt, *ast.ExecuteAlertStmt:
		return analysis.DML

	case *ast.ScriptBlockStmt, *ast.ScriptAssignStmt, *ast.ScriptLetStmt,
		*ast.ScriptIfStmt, *ast.ScriptCaseStmt, *ast.ScriptForStmt,
		*ast.ScriptWhileStmt, *ast.ScriptRepeatStmt, *ast.ScriptLoopStmt,
		*ast.ScriptBreakStmt, *ast.ScriptContinueStmt, *ast.ScriptReturnStmt,
		*ast.ScriptOpenStmt, *ast.ScriptFetchStmt, *ast.ScriptCloseStmt, *ast.ScriptRaiseStmt,
		*ast.ScriptNullStmt, *ast.ScriptAsyncStmt, *ast.ScriptAwaitStmt, *ast.ScriptCancelStmt,
		*ast.ScriptCallStmt:
		// A USE inside a block, perhaps run conditionally, switches the
		// database of the statements after the block in a way the span
		// cannot follow.
		if holds[*ast.UseStmt](n) {
			return analysis.QueryTypeUnknown
		}
		return analysis.DML

	case *ast.ObjectStmt:
		// EXECUTE [ INFERENCE ] JOB SERVICE, EXECUTE NOTEBOOK and EXECUTE of a
		// dbt or DCM project or a code bundle run the object; CREATE and ALTER
		// change it.
		if n.Verb == "EXECUTE" {
			return analysis.DML
		}
		return analysis.DDL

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
		*ast.CreateRoutineStmt, *ast.AlterRoutineStmt,
		*ast.CreateDynamicTableStmt, *ast.AlterDynamicTableStmt,
		*ast.CreateExternalTableStmt, *ast.AlterExternalTableStmt,
		*ast.CreateEventTableStmt,
		*ast.CreateSequenceStmt, *ast.AlterSequenceStmt,
		*ast.CreateWarehouseStmt, *ast.AlterWarehouseStmt,
		*ast.CreateNetworkRuleStmt, *ast.AlterNetworkRuleStmt,
		*ast.AlterSessionStmt:
		return analysis.DDL
	}
	return analysis.QueryTypeUnknown
}

// pipeType returns the type of a result pipe of a source and a query of these
// types.
func pipeType(source, query analysis.QueryType) analysis.QueryType {
	for _, t := range []analysis.QueryType{analysis.QueryTypeUnknown, analysis.DDL, analysis.DML, analysis.Select} {
		if source == t || query == t {
			return t
		}
	}
	return query
}

// holds reports whether node is a T or one is nested in it.
func holds[T ast.Node](node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if _, ok := n.(T); ok {
			found = true
		}
		return !found
	})
	return found
}
