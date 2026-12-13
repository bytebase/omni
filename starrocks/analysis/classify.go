package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/starrocks/ast"
	"github.com/bytebase/omni/starrocks/parser"
)

// firstKeywordType maps a leading keyword TokenKind to its QueryType.
// Populated in init() using parser.KeywordToken so we don't depend on the
// numeric values of the unexported kw* constants.
var firstKeywordType map[parser.TokenKind]analysis.QueryType

func init() {
	firstKeywordType = make(map[parser.TokenKind]analysis.QueryType)

	register := func(qt analysis.QueryType, names ...string) {
		for _, name := range names {
			kind, ok := parser.KeywordToken(name)
			if !ok {
				panic("starrocks/analysis: unknown keyword: " + name)
			}
			firstKeywordType[kind] = qt
		}
	}

	// User SELECT queries (may be refined by downstream analysis for CTEs).
	register(analysis.Select,
		"SELECT",
		"WITH",
	)

	// Administrative / info-schema reads.
	register(analysis.SelectInfoSchema,
		"SHOW",
		"DESCRIBE",
		"DESC",
		"HELP",
		"EXPLAIN",
		"TRACE",
	)

	// Data manipulation language.
	register(analysis.DML,
		"INSERT",
		"UPDATE",
		"DELETE",
		"MERGE",
		"LOAD",
		"EXPORT",
		"TRUNCATE",
	)

	// Data definition language and session / administrative control.
	register(analysis.DDL,
		"CREATE",
		"EXECUTE",
		"DEALLOCATE",
		"PREPARE",
		"TRANSLATE",
		"ADD",
		"CLEAR",
		"CACHE",
		"SUBMIT",
		"ALTER",
		"DROP",
		"GRANT",
		"REVOKE",
		"ADMIN",
		"BEGIN",
		"START",
		"COMMIT",
		"ROLLBACK",
		"KILL",
		"SET",
		"UNSET",
		"REFRESH",
		"CANCEL",
		"RECOVER",
		"CLEAN",
		"ANALYZE",
		"SYNC",
		"INSTALL",
		"UNINSTALL",
		"BACKUP",
		"RESTORE",
		"LOCK",
		"UNLOCK",
		"USE",
		"PAUSE",
		"RESUME",
	)
}

// tokEOF is the zero value returned by the lexer at end-of-input.
// Matches the unexported parser.tokEOF = 0.
const tokEOF parser.TokenKind = 0

// classifyStatement classifies a statement by inspecting its first top-level
// AST node, falling back to the keyword-based Classify when the text does not
// parse. AST inspection reads the real operation off the tree — a
// `WITH ... INSERT` is DML and a `USE` is Unknown — rather than trusting the
// leading keyword.
func classifyStatement(statement string) analysis.QueryType {
	file, err := parser.Parse(statement)
	if err != nil || file == nil || len(file.Stmts) == 0 {
		return classify(statement)
	}
	if queryType, ok := astQueryType(file.Stmts[0]); ok {
		return queryType
	}
	return classify(statement)
}

// astQueryType maps a top-level AST node to its QueryType. The bool return is
// false only when the node is nil-shaped (an EXPLAIN with no inner query); the
// caller then falls back to Classify.
//
// Every statement node is listed: TestAstQueryTypeListsEveryStatementNode
// fails on one that is not. The default, DDL, is the safe upper bound for a
// node that is not a statement.
func astQueryType(node ast.Node) (analysis.QueryType, bool) {
	if node == nil {
		return 0, false
	}
	switch n := node.(type) {
	case *ast.SelectStmt, *ast.SetOpStmt, *ast.ParenSelect:
		// INTO OUTFILE writes the result to S3 or HDFS, past masking and the
		// export gate, as the read-only check holds (isReadOnlyQuery).
		if isReadOnlyQuery(node) {
			return analysis.Select, true
		}
		return analysis.DML, true
	case *ast.ShowStmt,
		*ast.ShowRoutineLoadStmt, *ast.ShowRoutineLoadTaskStmt,
		*ast.ShowJobStmt, *ast.ShowJobTaskStmt,
		*ast.ShowConstraintsStmt, *ast.ShowAnalyzeStmt, *ast.ShowStatsStmt,
		*ast.DescribeStmt, *ast.DescStorageVolumeStmt, *ast.DescPipeStmt, *ast.HelpStmt:
		return analysis.SelectInfoSchema, true
	case *ast.ExplainStmt:
		if n.Query == nil {
			return 0, false
		}
		// EXPLAIN ANALYZE runs the statement it plans, so it is what it runs;
		// so is a plan the read-only check refuses (an export).
		if n.Type != "ANALYZE" && isExplainableInner(n.Query) {
			return analysis.Explain, true
		}
		return astQueryType(n.Query)
	case *ast.OptimizerTraceStmt:
		if n.Query == nil {
			return 0, false
		}
		// TRACE plans the query it wraps and never runs it.
		return analysis.Explain, true
	case *ast.SetStmt, *ast.UnsetStmt:
		// SET CATALOG rebinds the session to databases the catalog does not
		// sync, as a USE of another catalog does.
		if set, ok := n.(*ast.SetStmt); ok && set.Type == "CATALOG" {
			return analysis.QueryTypeUnknown, true
		}
		// A session variable, role or catalog is what the read-only check
		// admits; a global variable, a user's default role, the LDAP password
		// or the default storage volume is configuration.
		if needsExecute(node) {
			return analysis.Select, true
		}
		return analysis.DDL, true
	case *ast.UseStmt:
		// QuerySpans follows a USE of an internal database to the statements
		// after it. A USE of another catalog rebinds the session to databases
		// the catalog does not sync, so it stays Unknown, which the permission
		// check refuses.
		if _, ok := followedUse(n); ok {
			return analysis.Select, true
		}
		return analysis.QueryTypeUnknown, true
	case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.TruncateTableStmt,
		*ast.LoadDataStmt, *ast.ExportStmt, *ast.SyncStmt,
		*ast.RefreshMTMVStmt, *ast.RefreshDictionaryStmt:
		return analysis.DML, true
	case *ast.BeginStmt, *ast.CommitStmt, *ast.RollbackStmt,
		*ast.LockTablesStmt, *ast.UnlockTablesStmt,
		*ast.KillStmt, *ast.KillAnalyzeStmt,
		*ast.PrepareStmt, *ast.ExecuteStmt, *ast.DeallocateStmt,
		*ast.AnalyzeStmt, *ast.DropStatsStmt,
		*ast.RefreshExternalTableStmt, *ast.RefreshCatalogStmt,
		*ast.CleanStmt, *ast.WarmUpStmt, *ast.BackupStmt, *ast.CancelStmt,
		*ast.PauseRoutineLoadStmt, *ast.ResumeRoutineLoadStmt, *ast.StopRoutineLoadStmt,
		*ast.PauseJobStmt, *ast.ResumeJobStmt, *ast.CancelTaskStmt,
		*ast.PauseMTMVJobStmt, *ast.ResumeMTMVJobStmt, *ast.CancelMTMVTaskStmt:
		// Transaction control, locks, KILL, prepared statements, statistics
		// and cache maintenance, backups, and job control change no schema
		// but have effects of their own.
		return analysis.DML, true
	case *ast.DataCacheSelectStmt:
		// CACHE SELECT reads a table into StarRocks's data cache. It is a
		// cache-management statement, not a read, so it stays DDL: classifying
		// it as a query would let a read-only grant populate the cache.
		return analysis.DDL, true
	case *ast.CreateDatabaseStmt, *ast.AlterDatabaseStmt, *ast.DropDatabaseStmt,
		*ast.CreateTableStmt, *ast.AlterTableStmt, *ast.DropTableStmt,
		*ast.CreateViewStmt, *ast.AlterViewStmt, *ast.DropViewStmt,
		*ast.CreateMTMVStmt, *ast.AlterMTMVStmt, *ast.DropMTMVStmt,
		*ast.CreateIndexStmt, *ast.DropIndexStmt, *ast.BuildIndexStmt,
		*ast.CreateFunctionStmt, *ast.DropFunctionStmt,
		*ast.CreateProcedureStmt, *ast.DropProcedureStmt,
		*ast.CreateCatalogStmt, *ast.AlterCatalogStmt, *ast.DropCatalogStmt,
		*ast.RecoverStmt, *ast.RestoreStmt,
		*ast.CreateDictionaryStmt, *ast.AlterDictionaryStmt, *ast.DropDictionaryStmt,
		*ast.CreateRoutineLoadStmt, *ast.AlterRoutineLoadStmt, *ast.AlterLoadStmt,
		*ast.CreateJobStmt, *ast.AlterJobStmt, *ast.DropJobStmt,
		*ast.SubmitTaskStmt, *ast.DropTaskStmt,
		*ast.CreatePipeStmt, *ast.AlterPipeStmt, *ast.DropPipeStmt,
		*ast.CreateStorageVolumeStmt, *ast.AlterStorageVolumeStmt, *ast.DropStorageVolumeStmt,
		*ast.CreateStoragePolicyStmt, *ast.AlterStoragePolicyStmt, *ast.DropStoragePolicyStmt,
		*ast.CreateRepositoryStmt, *ast.AlterRepositoryStmt, *ast.DropRepositoryStmt,
		*ast.CreateFileStmt, *ast.DropFileStmt,
		*ast.CreateResourceStmt, *ast.AlterResourceStmt, *ast.DropResourceStmt,
		*ast.CreateResourceGroupStmt, *ast.AlterResourceGroupStmt, *ast.DropResourceGroupStmt,
		*ast.CreateWarehouseStmt, *ast.DropWarehouseStmt,
		*ast.SuspendWarehouseStmt, *ast.ResumeWarehouseStmt,
		*ast.CreateDataCacheRuleStmt, *ast.DropDataCacheRuleStmt, *ast.ClearDataCacheRulesStmt,
		*ast.AlterPlanAdvisorStmt, *ast.TruncatePlanAdvisorStmt, *ast.BlacklistStmt,
		*ast.CreateRowPolicyStmt, *ast.DropRowPolicyStmt,
		*ast.CreateEncryptKeyStmt, *ast.DropEncryptKeyStmt,
		*ast.CreateUserStmt, *ast.AlterUserStmt, *ast.DropUserStmt, *ast.SetPasswordStmt,
		*ast.CreateRoleStmt, *ast.AlterRoleStmt, *ast.DropRoleStmt,
		*ast.GrantStmt, *ast.RevokeStmt, *ast.ExecuteAsStmt,
		*ast.AdminStmt, *ast.SystemAlterStmt, *ast.CancelDecommissionStmt,
		*ast.InstallPluginStmt, *ast.UninstallPluginStmt:
		// ADMIN SHOW reads rows, but the read-only check refuses it with the
		// rest of ADMIN.
		return analysis.DDL, true
	case *ast.TranslateStmt:
		// TRANSLATE answers with SQL rather than running it, but the
		// read-only check refuses it, so it keeps the write type.
		return analysis.DDL, true
	}
	return analysis.DDL, true
}

// classify determines the QueryType for a SQL statement by lexing the first
// meaningful token. It does NOT fully parse the statement.
//
// Whitespace and comments are skipped automatically by the lexer. The
// function returns QueryTypeUnknown for empty input or unrecognised leading
// tokens.
func classify(statement string) analysis.QueryType {
	l := parser.NewLexer(statement)
	tok := l.NextToken()
	// Query-grouping parentheses are transparent for classification:
	// (SELECT ...) and ((SELECT ...)) are SELECT statements
	// (engine-verified accepts).
	for tok.Kind == parser.TokenKind('(') {
		tok = l.NextToken()
	}
	if tok.Kind == tokEOF {
		return analysis.QueryTypeUnknown
	}
	if qt, ok := firstKeywordType[tok.Kind]; ok {
		return qt
	}
	return analysis.QueryTypeUnknown
}
