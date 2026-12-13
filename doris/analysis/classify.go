package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/doris/ast"
	"github.com/bytebase/omni/doris/parser"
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
				panic("doris/analysis: unknown keyword: " + name)
			}
			firstKeywordType[kind] = qt
		}
	}

	// User SELECT queries (may be refined by downstream analysis for CTEs).
	// VALUES is a query (DorisParser.g4:1186 queryPrimary), not a DML keyword:
	// it produces rows and is classified with SELECT.
	register(analysis.Select,
		"SELECT",
		"WITH",
		"VALUES",
	)

	// Administrative / info-schema reads.
	register(analysis.SelectInfoSchema,
		"SHOW",
		"DESCRIBE",
		"DESC",
		"HELP",
		"EXPLAIN",
	)

	// Data manipulation language. ORDER, COLUMNS, PRECEDING and WHERE start the
	// load properties Doris's grammar also derives as statements of their own
	// (DorisParser.g4:389-393), which are the only statements they can start.
	register(analysis.DML,
		"INSERT",
		"UPDATE",
		"DELETE",
		"MERGE",
		"LOAD",
		"EXPORT",
		"TRUNCATE",
		"COPY",
		"ORDER",
		"COLUMNS",
		"PRECEDING",
		"WHERE",
	)

	// Data definition language and session / administrative control.
	register(analysis.DDL,
		"CREATE",
		"ALTER",
		"DROP",
		"REPLACE",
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
		"WARM",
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
// `WITH ... DELETE` is DML and a `USE` is Unknown — rather than trusting the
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
	case *ast.SelectStmt, *ast.SetOpStmt, *ast.ValuesStmt, *ast.GroupedQuery:
		// INTO OUTFILE writes the result to S3 or HDFS, past masking and the
		// export gate, as the read-only check holds (isReadOnlyAST).
		if isReadOnlyAST(node) {
			return analysis.Select, true
		}
		return analysis.DML, true
	case *ast.ShowStmt,
		*ast.ShowRoutineLoadStmt, *ast.ShowRoutineLoadTaskStmt,
		*ast.ShowJobStmt, *ast.ShowJobTaskStmt,
		*ast.ShowConstraintsStmt, *ast.ShowAnalyzeStmt, *ast.ShowStatsStmt,
		*ast.DescribeStmt, *ast.HelpStmt:
		return analysis.SelectInfoSchema, true
	case *ast.ExplainStmt:
		if n.Query == nil {
			return 0, false
		}
		// EXPLAIN a and EXPLAIN FUNCTION a() describe, as DESCRIBE does.
		if _, ok := n.Query.(*ast.DescribeStmt); ok {
			return analysis.SelectInfoSchema, true
		}
		// Doris has no executing plan form: every level only plans. What
		// the read-only check refuses to plan (an export, anything but a
		// query or DML) keeps the type of the statement it wraps.
		if isExplainableInner(n.Query) {
			return analysis.Explain, true
		}
		return astQueryType(n.Query)
	case *ast.SetStmt, *ast.UnsetStmt:
		// A session variable is what the read-only check admits; a global
		// variable, a user's properties or the LDAP password is configuration.
		if needsExecute(node) {
			return analysis.Select, true
		}
		return analysis.DDL, true
	case *ast.UseStmt:
		// QuerySpans follows a USE of an internal database to the statements
		// after it. SWITCH and a USE of another catalog rebind the session to
		// databases the catalog does not sync, so they stay Unknown, which the
		// permission check refuses.
		if _, ok := followedUse(n); ok {
			return analysis.Select, true
		}
		return analysis.QueryTypeUnknown, true
	case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.MergeStmt,
		*ast.TruncateTableStmt, *ast.CopyIntoStmt, *ast.LoadPropertyStmt,
		*ast.LoadDataStmt, *ast.ExportStmt, *ast.SyncStmt,
		*ast.RefreshMTMVStmt, *ast.RefreshDictionaryStmt:
		// LoadPropertyStmt is one of the load properties Doris's grammar also
		// derives as a statement (DorisParser.g4:389-393), and LOAD is DML.
		// COPY INTO loads a table from a stage, as LOAD does.
		return analysis.DML, true
	case *ast.BeginStmt, *ast.StartTransactionStmt, *ast.CommitStmt, *ast.RollbackStmt,
		*ast.LockTablesStmt, *ast.UnlockTablesStmt,
		*ast.KillStmt, *ast.KillAnalyzeStmt,
		*ast.CallProcedureStmt, *ast.ReplayStmt,
		*ast.AnalyzeStmt, *ast.DropStatsStmt,
		*ast.RefreshStmt, *ast.RefreshCatalogStmt,
		*ast.CleanStmt, *ast.WarmUpStmt, *ast.BackupStmt, *ast.CancelStmt,
		*ast.PauseRoutineLoadStmt, *ast.ResumeRoutineLoadStmt, *ast.StopRoutineLoadStmt,
		*ast.PauseJobStmt, *ast.ResumeJobStmt, *ast.CancelTaskStmt,
		*ast.PauseMTMVJobStmt, *ast.ResumeMTMVJobStmt, *ast.CancelMTMVTaskStmt:
		// Transaction control, locks, KILL, running a procedure or a plan
		// replay, statistics and cache maintenance, backups, and job control
		// change no schema but have effects of their own.
		return analysis.DML, true
	case *ast.CreateDatabaseStmt, *ast.AlterDatabaseStmt, *ast.DropDatabaseStmt,
		*ast.CreateTableStmt, *ast.AlterTableStmt, *ast.DropTableStmt,
		*ast.CreateViewStmt, *ast.AlterViewStmt, *ast.DropViewStmt,
		*ast.CreateMTMVStmt, *ast.AlterMTMVStmt, *ast.DropMTMVStmt,
		*ast.CreateIndexStmt, *ast.DropIndexStmt, *ast.BuildIndexStmt,
		*ast.CreateInvertedIndexStmt, *ast.DropInvertedIndexStmt,
		*ast.AddConstraintStmt, *ast.DropConstraintStmt,
		*ast.CreateFunctionStmt, *ast.DropFunctionStmt,
		*ast.CreateProcedureStmt, *ast.AlterProcedureStmt, *ast.DropProcedureStmt,
		*ast.CreateCatalogStmt, *ast.AlterCatalogStmt, *ast.DropCatalogStmt,
		*ast.DropCatalogRecycleBinStmt, *ast.RecoverStmt, *ast.RestoreStmt,
		*ast.CreateDictionaryStmt, *ast.AlterDictionaryStmt, *ast.DropDictionaryStmt,
		*ast.CreateRoutineLoadStmt, *ast.AlterRoutineLoadStmt,
		*ast.CreateJobStmt, *ast.AlterJobStmt, *ast.DropJobStmt,
		*ast.CreateStorageVaultStmt, *ast.AlterStorageVaultStmt, *ast.DropStorageVaultStmt,
		*ast.SetDefaultStorageVaultStmt, *ast.UnsetDefaultStorageVaultStmt,
		*ast.CreateStoragePolicyStmt, *ast.AlterStoragePolicyStmt, *ast.DropStoragePolicyStmt,
		*ast.CreateRepositoryStmt, *ast.AlterRepositoryStmt, *ast.DropRepositoryStmt,
		*ast.CreateStageStmt, *ast.DropStageStmt, *ast.CreateFileStmt, *ast.DropFileStmt,
		*ast.CreateResourceStmt, *ast.AlterResourceStmt, *ast.DropResourceStmt,
		*ast.CreateWorkloadGroupStmt, *ast.AlterWorkloadGroupStmt, *ast.DropWorkloadGroupStmt,
		*ast.CreateWorkloadPolicyStmt, *ast.AlterWorkloadPolicyStmt, *ast.DropWorkloadPolicyStmt,
		*ast.CreateSQLBlockRuleStmt, *ast.AlterSQLBlockRuleStmt, *ast.DropSQLBlockRuleStmt,
		*ast.AlterComputeGroupStmt, *ast.AlterColocateGroupStmt,
		*ast.CreateRowPolicyStmt, *ast.DropRowPolicyStmt,
		*ast.CreateEncryptKeyStmt, *ast.DropEncryptKeyStmt,
		*ast.CreateUserStmt, *ast.AlterUserStmt, *ast.DropUserStmt, *ast.SetPasswordStmt,
		*ast.CreateRoleStmt, *ast.AlterRoleStmt, *ast.DropRoleStmt,
		*ast.GrantStmt, *ast.RevokeStmt,
		*ast.AdminStmt, *ast.SystemAlterStmt, *ast.CancelDecommissionStmt,
		*ast.InstallPluginStmt, *ast.UninstallPluginStmt:
		// ADMIN SHOW reads rows, but the read-only check refuses it with the
		// rest of ADMIN.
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
