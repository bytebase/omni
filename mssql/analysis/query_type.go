package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mssql/ast"
)

// classifyQueryType classifies an omni AST node into a QueryType.
// allSystems indicates whether all referenced tables are system/info_schema tables.
// Every statement node has a case; QueryTypeUnknown is only for a nil node,
// USE and a block that holds one. The span of a USE that is a statement of
// its own is a Select, which QuerySpans follows.
func classifyQueryType(node ast.Node, allSystems bool) analysis.QueryType {
	if node == nil {
		return analysis.QueryTypeUnknown
	}

	switch n := node.(type) {
	case *ast.SelectStmt:
		// SELECT ... INTO new_table creates a table — it is a write (DDL), not a read.
		// Without this the write would take the SELECT path and execute under read access.
		// INTO may sit on the first arm of a set operation, not the root. An INTO #temp
		// (or ##temp) target stays a read: it materialises a session-scoped tempdb table
		// that the extractor registers in TempTables for follow-up statements.
		if target := selectIntoTarget(n); target != nil && !strings.HasPrefix(target.Object, "#") {
			return analysis.DDL
		}
		if allSystems {
			return analysis.SelectInfoSchema
		}
		return analysis.Select

	// The value a variable is set to may be a query's.
	case *ast.SetStmt, *ast.DeclareStmt:
		if allSystems {
			return analysis.SelectInfoSchema
		}
		return analysis.Select

	// Session statements that read nothing are treated as Select, as are
	// statements that change nothing: flow that jumps or ends, messages to
	// the client, a wait, and a bare GO.
	case *ast.SetOptionStmt,
		*ast.GoStmt, *ast.BreakStmt, *ast.ContinueStmt, *ast.GotoStmt, *ast.LabelStmt,
		*ast.ReturnStmt, *ast.LinenoStmt, *ast.PrintStmt, *ast.ThrowStmt:
		return analysis.Select

	case *ast.RaiseErrorStmt:
		// WITH LOG writes the message to the server's error log.
		if hasOption(n.Options, "LOG") {
			return analysis.DML
		}
		return analysis.Select

	case *ast.WaitForStmt:
		// WAITFOR (RECEIVE ...) and WAITFOR (GET CONVERSATION GROUP ...) run
		// their statement; WAITFOR DELAY and TIME only wait.
		if n.InnerStmt != nil {
			return blockQueryType(n)
		}
		return analysis.Select

	// IF, WHILE, BEGIN ... END and TRY ... CATCH run the statements they hold.
	case *ast.IfStmt, *ast.WhileStmt, *ast.BeginEndStmt, *ast.TryCatchStmt:
		return blockQueryType(n)

	case *ast.DbccStmt:
		if dbccReportsServerState(n) {
			return analysis.SelectInfoSchema
		}
		return analysis.DML

	case *ast.ServiceBrokerStmt:
		switch n.Action {
		case "CREATE", "ALTER", "DROP":
			return analysis.DDL
		default:
			// SEND, BEGIN and END CONVERSATION, MOVE CONVERSATION, GET
			// CONVERSATION GROUP and BEGIN CONVERSATION TIMER.
			return analysis.DML
		}

	case *ast.RestoreStmt:
		if n.Type == "DATABASE" || n.Type == "LOG" {
			return analysis.DDL
		}
		// HEADERONLY, FILELISTONLY, LABELONLY, VERIFYONLY and REWINDONLY read
		// or rewind backup media.
		return analysis.DML

	// A USE run inside a block, perhaps conditionally, switches the database
	// for the statements after the block in a way the span cannot follow.
	case *ast.UseStmt:
		return analysis.QueryTypeUnknown

	// DML statements, and statements with other side effects: transactions,
	// cursors (a cursor's rows reach the client outside the span's lineage),
	// backups, checkpoints and KILL.
	case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.MergeStmt,
		*ast.BulkInsertStmt, *ast.InsertBulkStmt, *ast.CopyIntoStmt,
		*ast.ReadtextStmt, *ast.WritetextStmt, *ast.UpdatetextStmt,
		*ast.ExecStmt, *ast.ReceiveStmt,
		*ast.BeginTransStmt, *ast.BeginDistributedTransStmt, *ast.CommitTransStmt,
		*ast.RollbackTransStmt, *ast.SaveTransStmt,
		*ast.DeclareCursorStmt, *ast.OpenCursorStmt, *ast.FetchCursorStmt,
		*ast.CloseCursorStmt, *ast.DeallocateCursorStmt,
		*ast.BackupStmt, *ast.CheckpointStmt, *ast.ShutdownStmt,
		*ast.KillStmt, *ast.KillStatsJobStmt, *ast.KillQueryNotificationStmt:
		return analysis.DML

	// DDL statements.
	case *ast.CreateTableStmt, *ast.AlterTableStmt, *ast.DropStmt,
		*ast.TruncateStmt, *ast.RenameStmt,
		*ast.CreateIndexStmt, *ast.AlterIndexStmt,
		*ast.CreateViewStmt,
		*ast.CreateTriggerStmt, *ast.EnableDisableTriggerStmt,
		*ast.CreateFunctionStmt, *ast.CreateProcedureStmt,
		*ast.CreateDatabaseStmt, *ast.AlterDatabaseStmt,
		*ast.CreateSchemaStmt, *ast.AlterSchemaStmt,
		*ast.CreateTypeStmt,
		*ast.CreateSequenceStmt, *ast.AlterSequenceStmt,
		*ast.CreateSynonymStmt,
		*ast.GrantStmt, *ast.SecurityStmt, *ast.SecurityKeyStmt, *ast.SecurityPolicyStmt,
		*ast.SensitivityClassificationStmt, *ast.SignatureStmt,
		*ast.CreateStatisticsStmt, *ast.UpdateStatisticsStmt, *ast.DropStatisticsStmt,
		*ast.CreatePartitionFunctionStmt, *ast.AlterPartitionFunctionStmt,
		*ast.CreatePartitionSchemeStmt, *ast.AlterPartitionSchemeStmt,
		*ast.CreateFulltextIndexStmt, *ast.AlterFulltextIndexStmt,
		*ast.CreateFulltextCatalogStmt, *ast.AlterFulltextCatalogStmt,
		*ast.CreateFulltextStoplistStmt, *ast.AlterFulltextStoplistStmt, *ast.DropFulltextStoplistStmt,
		*ast.CreateSearchPropertyListStmt, *ast.AlterSearchPropertyListStmt, *ast.DropSearchPropertyListStmt,
		*ast.CreateXmlSchemaCollectionStmt, *ast.AlterXmlSchemaCollectionStmt,
		*ast.CreateXmlIndexStmt, *ast.CreateSelectiveXmlIndexStmt,
		*ast.CreateSpatialIndexStmt, *ast.CreateJsonIndexStmt, *ast.CreateVectorIndexStmt,
		*ast.CreateAggregateStmt, *ast.DropAggregateStmt,
		*ast.CreateAssemblyStmt, *ast.AlterAssemblyStmt,
		*ast.CreateTableCloneStmt,
		*ast.CreateTableAsSelectStmt, *ast.CreateRemoteTableAsSelectStmt,
		*ast.CreateFederationStmt, *ast.AlterFederationStmt, *ast.DropFederationStmt, *ast.UseFederationStmt,
		*ast.AlterServerConfigurationStmt, *ast.ReconfigureStmt:
		return analysis.DDL

	default:
		return analysis.QueryTypeUnknown
	}
}

// blockQueryType types a statement that runs the statements it holds. The rows
// they return reach the client outside the span's lineage, so a block is a
// write even when it only reads: Unknown when it holds a statement of that
// type, DDL when it holds DDL, DML otherwise.
func blockQueryType(block ast.Node) analysis.QueryType {
	queryType := analysis.DML
	ast.Inspect(block, func(node ast.Node) bool {
		stmt, ok := node.(ast.StmtNode)
		if !ok || node == block {
			return queryType != analysis.QueryTypeUnknown
		}
		switch classifyQueryType(stmt, false) {
		case analysis.QueryTypeUnknown:
			queryType = analysis.QueryTypeUnknown
		case analysis.DDL:
			queryType = analysis.DDL
		default:
		}
		return false
	})
	return queryType
}

// dbccReportsServerState reports whether a DBCC command only reports session
// or server state. The others check, repair, shrink or clear something, and
// SHOW_STATISTICS returns values of user columns.
func dbccReportsServerState(n *ast.DbccStmt) bool {
	switch n.Command {
	case "OPENTRAN", "USEROPTIONS", "INPUTBUFFER", "TRACESTATUS":
		return true
	case "SQLPERF":
		// SQLPERF(LOGSPACE); any other argument names a counter to clear.
		return n.Args != nil && len(n.Args.Items) == 1 && strings.EqualFold(dbccArgText(n.Args.Items[0]), "LOGSPACE")
	default:
		return false
	}
}

func dbccArgText(arg ast.Node) string {
	switch a := arg.(type) {
	case *ast.ColumnRef:
		return a.Column
	case *ast.Literal:
		return a.Str
	default:
		return ""
	}
}

func hasOption(options *ast.List, name string) bool {
	if options == nil {
		return false
	}
	for _, item := range options.Items {
		if s, ok := item.(*ast.String); ok && strings.EqualFold(s.Str, name) {
			return true
		}
	}
	return false
}

// selectIntoTarget returns the INTO target of sel, searching set-operation
// arms — T-SQL attaches INTO to the first arm of a UNION, not the root.
func selectIntoTarget(sel *ast.SelectStmt) *ast.TableRef {
	if sel == nil {
		return nil
	}
	if sel.IntoTable != nil {
		return sel.IntoTable
	}
	if target := selectIntoTarget(sel.Larg); target != nil {
		return target
	}
	return selectIntoTarget(sel.Rarg)
}
