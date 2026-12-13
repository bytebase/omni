package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/tidb/ast"
)

// getQueryType classifies an omni TiDB statement. The second return value is
// true for EXPLAIN ANALYZE over a read, which runs the wrapped statement. omni
// has no DML/DDL marker interface (pingcap's DMLNode/DDLNode), so the
// statement families are enumerated.
func getQueryType(node ast.Node, allSystem bool) (analysis.QueryType, bool) {
	switch n := node.(type) {
	case *ast.SelectStmt, *ast.TableStmt, *ast.ValuesStmt:
		if allSystem {
			return analysis.SelectInfoSchema, false
		}
		return analysis.Select, false
	case *ast.ExplainStmt:
		if n.Analyze {
			t, _ := getQueryType(n.Stmt, allSystem)
			return t, true
		}
		return analysis.Explain, false
	case *ast.ShowStmt, *ast.HelpStmt, *ast.CalibrateResourceStmt:
		return analysis.SelectInfoSchema, false
	case *ast.SetStmt, *ast.SetTransactionStmt:
		if setsBeyondSession(n) {
			return analysis.DDL, false
		}
		return analysis.Select, false
	case *ast.SetResourceGroupStmt, *ast.SetRoleStmt:
		return analysis.Select, false
	case *ast.UseStmt:
		// QuerySpans follows USE to the statements after it.
		return analysis.Select, false
	case *ast.AdminStmt:
		return adminQueryType(n.Kind), false
	case *ast.BRIEStmt:
		return brieQueryType(n.Kind), false
	case *ast.RecommendIndexStmt:
		if n.Action == ast.RecommendIndexShow {
			return analysis.SelectInfoSchema, false
		}
		// RUN stores its recommendations, and SET changes the advisor's options.
		return analysis.DML, false
	case *ast.SetConfigStmt, *ast.SetBindingStmt, *ast.SetDefaultRoleStmt, *ast.SetPasswordStmt,
		*ast.CreateDatabaseStmt, *ast.CreateTableStmt, *ast.CreateViewStmt, *ast.CreateIndexStmt,
		*ast.CreateSequenceStmt, *ast.CreateUserStmt, *ast.CreateRoleStmt, *ast.CreateEventStmt,
		*ast.CreateTriggerStmt, *ast.CreateFunctionStmt, *ast.CreateBindingStmt,
		*ast.CreatePlacementPolicyStmt, *ast.CreateResourceGroupStmt, *ast.CreateStatisticsStmt,
		*ast.CreateSpatialRefSysStmt,
		*ast.AlterDatabaseStmt, *ast.AlterTableStmt, *ast.AlterViewStmt, *ast.AlterSequenceStmt,
		*ast.AlterUserStmt, *ast.AlterInstanceStmt, *ast.AlterEventStmt, *ast.AlterRoutineStmt,
		*ast.AlterResourceGroupStmt, *ast.AlterPlacementPolicyStmt, *ast.AlterRangeStmt,
		*ast.DropDatabaseStmt, *ast.DropTableStmt, *ast.DropViewStmt, *ast.DropIndexStmt,
		*ast.DropSequenceStmt, *ast.DropUserStmt, *ast.DropRoleStmt, *ast.DropEventStmt,
		*ast.DropTriggerStmt, *ast.DropRoutineStmt, *ast.DropStatisticsStmt, *ast.DropStatsStmt,
		*ast.DropBindingStmt, *ast.DropPlacementPolicyStmt, *ast.DropResourceGroupStmt,
		*ast.DropSpatialRefSysStmt, *ast.DropQueryWatchStmt,
		*ast.RenameTableStmt, *ast.RenameUserStmt, *ast.TruncateStmt, *ast.RecoverTableStmt,
		*ast.FlashbackTableStmt, *ast.FlashbackDatabaseStmt, *ast.FlashbackToTimestampStmt,
		*ast.GrantStmt, *ast.RevokeStmt, *ast.GrantRoleStmt, *ast.RevokeRoleStmt,
		*ast.AddQueryWatchStmt, *ast.CloneStmt, *ast.InstallPluginStmt, *ast.UninstallPluginStmt,
		*ast.InstallComponentStmt, *ast.UninstallComponentStmt:
		return analysis.DDL, false
	case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.LoadDataStmt, *ast.ImportIntoStmt,
		*ast.BatchStmt, *ast.SplitRegionStmt, *ast.CallStmt, *ast.DoStmt, *ast.PrepareStmt,
		*ast.ExecuteStmt, *ast.DeallocateStmt, *ast.BeginStmt, *ast.CommitStmt, *ast.RollbackStmt,
		*ast.SavepointStmt, *ast.LockTablesStmt, *ast.UnlockTablesStmt, *ast.AnalyzeTableStmt,
		*ast.OptimizeTableStmt, *ast.CheckTableStmt, *ast.ChecksumTableStmt, *ast.RepairTableStmt,
		*ast.FlushStmt, *ast.KillStmt, *ast.ShutdownStmt, *ast.RestartStmt, *ast.XAStmt,
		*ast.TraceStmt, *ast.PlanReplayerStmt, *ast.LoadStatsStmt, *ast.CacheIndexStmt,
		*ast.LoadIndexIntoCacheStmt,
		*ast.LockStatsStmt, *ast.UnlockStatsStmt, *ast.DistributeTableStmt,
		*ast.CancelDistributionJobStmt, *ast.CancelImportJobStmt,
		*ast.HandlerOpenStmt, *ast.HandlerReadStmt, *ast.HandlerCloseStmt,
		*ast.LockInstanceStmt, *ast.UnlockInstanceStmt, *ast.BinlogStmt, *ast.ResetPersistStmt,
		*ast.ChangeReplicationSourceStmt, *ast.ChangeReplicationFilterStmt,
		*ast.StartReplicaStmt, *ast.StopReplicaStmt, *ast.ResetReplicaStmt,
		*ast.PurgeBinaryLogsStmt, *ast.ResetMasterStmt,
		*ast.StartGroupReplicationStmt, *ast.StopGroupReplicationStmt,
		*ast.SignalStmt, *ast.ResignalStmt, *ast.GetDiagnosticsStmt, *ast.DeclareVarStmt,
		*ast.DeclareConditionStmt, *ast.DeclareHandlerStmt, *ast.DeclareCursorStmt,
		*ast.BeginEndBlock, *ast.CaseStmtNode, *ast.IfStmt, *ast.WhileStmt, *ast.RepeatStmt,
		*ast.LoopStmt, *ast.LeaveStmt, *ast.IterateStmt, *ast.ReturnStmt,
		*ast.OpenCursorStmt, *ast.FetchCursorStmt, *ast.CloseCursorStmt:
		return analysis.DML, false
	}

	return analysis.QueryTypeUnknown, false
}

// adminQueryType classifies an ADMIN statement by its subcommand: the SHOW
// forms read DDL jobs, the slow log and table metadata, REPAIR TABLE rewrites
// a table's definition, and the plugin and BDR role forms change the cluster's
// configuration. Every other form checks, repairs or manages jobs, caches and
// bindings, and a subcommand added later is a write until classified.
func adminQueryType(kind ast.AdminKind) analysis.QueryType {
	switch kind {
	case ast.AdminShowDDL, ast.AdminShowDDLJobs, ast.AdminShowDDLJobQueries,
		ast.AdminShowDDLJobQueriesWithRange, ast.AdminShowNextRowID, ast.AdminShowSlow,
		ast.AdminShowBDRRole:
		return analysis.SelectInfoSchema
	case ast.AdminRepairTable, ast.AdminPluginEnable, ast.AdminPluginDisable,
		ast.AdminSetBDRRole, ast.AdminUnsetBDRRole:
		return analysis.DDL
	default:
		return analysis.DML
	}
}

// brieQueryType classifies a backup or restore statement. A restore creates
// the databases and tables it restores; a backup copies data out and a log
// task or job statement changes the task; the SHOW forms read backup metadata
// and job status.
func brieQueryType(kind ast.BRIEKind) analysis.QueryType {
	switch kind {
	case ast.BRIEShowLogsStatus, ast.BRIEShowLogsMetadata, ast.BRIEShowBackupMetadata,
		ast.BRIEShowJob, ast.BRIEShowJobQuery:
		return analysis.SelectInfoSchema
	case ast.BRIERestore, ast.BRIERestorePoint:
		return analysis.DDL
	default:
		return analysis.DML
	}
}
