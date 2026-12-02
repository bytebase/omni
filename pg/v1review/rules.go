package v1review

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

// Engine holds PostgreSQL's V1 rules by rule type and the positions their advice uses.
var Engine = newEngine()

func newEngine() *v1review.Engine[ast.Node] {
	e := v1review.NewEngine(v1review.EngineOptions[ast.Node]{Mode: v1review.PosContentStart})
	maps.Copy(e.Rules, map[string]v1review.Rule[ast.Node]{
		"BUILTIN_PRIOR_BACKUP_CHECK": e.PriorBackup(v1review.PriorBackupConfig[ast.Node]{
			Check: func(in *v1review.Input[ast.Node], facts v1review.PriorBackupFacts) ([]v1review.Finding, error) {
				return PriorBackupCheck(in.Nodes, facts), nil
			},
			Render: func(stmts []v1review.Statement[ast.Node], nodes []ast.Node, f v1review.Finding) (code.Code, string, *v1review.Position, bool) {
				switch f.Code {
				case v1review.PriorBackupMixedDDLAndDML:
					stmt := stmts[f.Statement]
					return code.BuiltinPriorBackupCheck, fmt.Sprintf("Data change can only run DML, \"%s\" is not DML", v1review.TrimmedText(stmt.Text)), e.PosContentStart(stmt, f), true
				case v1review.PriorBackupDataModifyingCTE:
					stmt := stmts[f.Statement]
					msg := fmt.Sprintf("Prior backup does not cover rows changed by data-modifying WITH query %s", f.Value)
					switch nodes[f.Statement].(type) {
					case *ast.UpdateStmt, *ast.DeleteStmt:
						msg = fmt.Sprintf("Prior backup does not support data-modifying WITH query %s; the task will fail unless prior backup is disabled or skipped", f.Value)
					default:
					}
					return code.BuiltinPriorBackupCheck, msg, e.PosContentStart(stmt, f), true
				case v1review.PriorBackupDatabaseMissing:
					return code.SchemaNotExists, fmt.Sprintf("Need schema %q to do prior backup but it does not exist", f.Name), nil, true
				case v1review.PriorBackupMixedDMLOnTable:
					return code.BuiltinPriorBackupCheck, fmt.Sprintf("The statement type is not the same for all statements on the same table %q", f.Table), nil, true
				default:
					return 0, "", nil, false
				}
			},
		}),
		"SYSTEM_CHARSET_ALLOWLIST": e.StringArrayStmt(SystemCharsetAllowlist, "", code.DisabledCharset, "",
			e.FmtName("\"\" used disabled encoding '%s'"),
			func(stmt v1review.Statement[ast.Node], _ v1review.Finding) *v1review.Position {
				return &v1review.Position{Line: int32(stmt.BaseLine)}
			}),
		"SYSTEM_COLLATION_ALLOWLIST": e.StringArrayStmt(SystemCollationAllowlist, "", code.DisabledCollation, "", func(stmt v1review.Statement[ast.Node], f v1review.Finding) string {
			return fmt.Sprintf("Use disabled collation \"%s\", related statement \"%s\"", f.Name, strings.TrimSpace(stmt.Text))
		}),
		"COLUMN_COMMENT": e.ColumnComment(
			func(in *v1review.Input[ast.Node], required bool, maxLength int) []v1review.Finding {
				return ColumnComment(in.Nodes, required, maxLength)
			},
			0, false,
			func(f v1review.Finding) string { return fmt.Sprintf("`%s.%s`", f.Table, f.Name) },
			e.PosSearchOrStart,
		),
		"COLUMN_DEFAULT_DISALLOW_VOLATILE": e.SimpleStmt(ColumnDefaultDisallowVolatile, code.NoDefault,
			e.FmtTableCol(`Column %q.%q in schema "public" has volatile DEFAULT`), e.PosSearchOrStart),
		"COLUMN_DISALLOW_CHANGE_TYPE": e.SimpleStmt(ColumnDisallowChangeType, code.ChangeColumnType, func(stmt v1review.Statement[ast.Node], _ v1review.Finding) string {
			return fmt.Sprintf("The statement \"%s\" changes column type", strings.TrimSpace(v1review.TrimmedText(stmt.Text)))
		}, e.PosSearchOrStart),
		"COLUMN_MAXIMUM_CHARACTER_LENGTH": e.NumberStmt(ColumnMaximumCharacterLength, true, code.CharLengthExceedsLimit, func(_ v1review.Statement[ast.Node], f v1review.Finding, maximum int) string {
			tableName := fmt.Sprintf("%q", f.Table)
			if f.Value != "" {
				tableName = fmt.Sprintf("%q.%q", f.Value, f.Table)
			}
			return fmt.Sprintf("The length of the CHAR column %q in table %s is bigger than %d, please use VARCHAR instead", f.Name, tableName, maximum)
		}, e.PosSearchOrStart),
		"COLUMN_NO_NULL": e.Batch(
			func(in *v1review.Input[ast.Node]) []v1review.Finding {
				texts := make([]string, len(in.Statements))
				for i, stmt := range in.Statements {
					texts[i] = stmt.Text
				}
				return ColumnNoNull(in.Nodes, texts, in.Original.OrZero())
			},
			func(stmts []v1review.Statement[ast.Node], f v1review.Finding) (code.Code, string, *v1review.Position, bool) {
				return code.ColumnCannotNull, fmt.Sprintf("Column %q in %q.%q cannot have NULL value", f.Name, f.Schema, f.Table), e.PosFinding(stmts[f.Statement], f), true
			},
		),
		"COLUMN_REQUIRE_DEFAULT": e.SimpleStmt(ColumnRequireDefault, code.NoDefault,
			e.FmtTableCol(`Column %q.%q in schema "public" doesn't have DEFAULT`), e.PosSearchOrStart),
		"COLUMN_REQUIRED": e.ColumnRequired(v1review.ColumnRequiredConfig[ast.Node]{
			Fn:        ColumnRequired,
			SameGroup: func(a, b v1review.Finding) bool { return a.Start == b.Start && a.End == b.End },
			Pos:       e.PosSearchOrStart,
		}),
		"COLUMN_TYPE_DISALLOW_LIST": e.StringArrayStmt(ColumnTypeDisallowList, "", code.DisabledColumnType, "", func(_ v1review.Statement[ast.Node], f v1review.Finding) string {
			return fmt.Sprintf("Disallow column type %s but column %q.%q is", strings.ToUpper(f.Value), f.Table, f.Name)
		}, e.PosSearchOrStart),
		"SYSTEM_COMMENT_LENGTH": e.NumberStmt(SystemCommentLength, false, code.CommentTooLong,
			e.FmtLimit("The length of comment should be within %d characters")),
		"INDEX_CREATE_CONCURRENTLY": e.BatchNodes(IndexCreateConcurrently,
			func(stmts []v1review.Statement[ast.Node], f v1review.Finding) (code.Code, string, *v1review.Position, bool) {
				switch f.Code {
				case v1review.IndexCreatedNotConcurrently:
					return code.CreateIndexUnconcurrently, "Creating indexes will block writes on the table, unless use CONCURRENTLY", e.PosSearchOrStart(stmts[f.Statement], f), true
				case v1review.IndexDroppedNotConcurrently:
					return code.DropIndexUnconcurrently, "Droping indexes will block writes on the table, unless use CONCURRENTLY", e.PosSearchOrStart(stmts[f.Statement], f), true
				default:
					return 0, "", nil, false
				}
			},
		),
		"INDEX_KEY_NUMBER_LIMIT": e.NumberStmt(IndexKeyNumberLimit, false, code.IndexKeyNumberExceedsLimit, func(_ v1review.Statement[ast.Node], f v1review.Finding, limit int) string {
			return fmt.Sprintf("The number of keys of index %q in table %q should be not greater than %d", f.Name, f.Table, limit)
		}, e.PosSearchOrStart),
		"INDEX_NO_DUPLICATE_COLUMN": e.SimpleStmt(IndexNoDuplicateColumn, code.DuplicateColumnInIndex, func(_ v1review.Statement[ast.Node], f v1review.Finding) string {
			return fmt.Sprintf("%s %q has duplicate column %q.%q", f.Value, f.Name, f.Table, f.Other)
		}, e.PosSearchOrStart),
		"INDEX_PRIMARY_KEY_TYPE_ALLOWLIST": e.StringArrayStmt(IndexPrimaryKeyTypeAllowlist, "", code.IndexPKType, "", func(_ v1review.Statement[ast.Node], f v1review.Finding) string {
			return fmt.Sprintf("The column %q is one of the primary key, but its type %q is not in allowlist", f.Name, f.Value)
		}, e.PosSearchOrStart),
		"INDEX_TOTAL_NUMBER_LIMIT": e.IndexTotalNumberLimit(IndexTotalNumberLimit, func(f v1review.Finding, limit int) string {
			return fmt.Sprintf("The count of index in table %q.%q should be no more than %d, but found %s", f.Schema, f.Table, limit, f.Value)
		}, e.PosContentEnd),
		"STATEMENT_INSERT_DISALLOW_ORDER_BY_RAND": e.SimpleStmt(StatementInsertDisallowOrderByRand, code.InsertUseOrderByRand,
			e.FmtStmt("The INSERT statement uses ORDER BY random() or random_between(), related statement \"%s\"")),
		"STATEMENT_INSERT_MUST_SPECIFY_COLUMN": e.SimpleStmt(StatementInsertMustSpecifyColumn, code.InsertNotSpecifyColumn,
			e.FmtStmt("The INSERT statement must specify columns but \"%s\" does not")),
		"SCHEMA_BACKWARD_COMPATIBILITY": e.BackwardCompatibility(
			func(in *v1review.Input[ast.Node]) []v1review.Finding {
				return SchemaBackwardCompatibility(in.Nodes)
			},
			nil,
			func(stmt v1review.Statement[ast.Node], _ v1review.Finding, _ string) string {
				return fmt.Sprintf(`"%s" may cause incompatibility with the existing data and code`, v1review.TrimmedText(stmt.Text))
			},
		),
		"NAMING_COLUMN": e.NamingRule(
			NamingColumn, code.NamingColumnConventionMismatch, "", "column", true,
			func(f v1review.Finding) string { return fmt.Sprintf(`"%s"."%s"`, f.Table, f.Name) }, e.PosNameOrStart,
		),
		"NAMING_INDEX_FK": e.TemplateNaming(v1review.TemplateNamingConfig[ast.Node]{
			FnNoSchema: NamingForeignKey, Code: code.NamingFKConventionMismatch, Kind: "Foreign key", Pos: e.PosNameOrStart,
		}),
		"NAMING_FULLY_QUALIFIED": e.StmtCtx(
			func(in *v1review.Input[ast.Node]) (func([]ast.Node) []v1review.Finding, error) {
				schema := v1review.Schema{Metadata: in.DBSchema}
				return func(nodes []ast.Node) []v1review.Finding {
					return NamingFullyQualified(nodes, schema)
				}, nil
			},
			func(_ *v1review.Input[ast.Node], _ v1review.Statement[ast.Node], f v1review.Finding) (code.Code, string, bool) {
				if f.Code != v1review.NameUnqualified {
					return 0, "", false
				}
				return code.NamingNotFullyQualifiedName, fmt.Sprintf("unqualified object name: '%s'", f.Name), true
			},
			e.PosContentEnd,
		),
		"NAMING_INDEX_IDX": e.TemplateNaming(v1review.TemplateNamingConfig[ast.Node]{
			FnNoErr: NamingIndex, Code: code.NamingIndexConventionMismatch, Kind: "Index",
		}),
		"NAMING_INDEX_PK": e.TemplateNaming(v1review.TemplateNamingConfig[ast.Node]{
			FnNoErr: NamingPrimaryKey, Code: code.NamingPKConventionMismatch, Kind: "Primary key", Pos: e.PosNameOrStart,
		}),
		"NAMING_TABLE": e.NamingRule(
			NamingTable, code.NamingTableConventionMismatch, "naming_payload is required for naming table rule", "table", true,
			v1review.DoubleQuotedName,
		),
		"NAMING_INDEX_UK": e.TemplateNaming(v1review.TemplateNamingConfig[ast.Node]{
			FnNoErr: NamingUniqueKey, Code: code.NamingUKConventionMismatch, Kind: "Unique key",
			InvalidFmt: "Failed to compile regex for unique key naming convention: %s", NilInvalidPos: true, Pos: e.PosNameOrStart,
		}),
		"STATEMENT_ADD_CHECK_NOT_VALID": e.SimpleConst(StatementAddCheckNotValid, code.StatementAddCheckWithValidation,
			"Adding check constraints with validation will block reads and writes. You can add check constraints not valid and then validate separately"),
		"STATEMENT_ADD_FOREIGN_KEY_NOT_VALID": e.SimpleConst(StatementAddForeignKeyNotValid, code.StatementAddFKWithValidation,
			"Adding foreign keys with validation will block reads and writes. You can add check foreign keys not valid and then validate separately"),
		"STATEMENT_CHECK_SET_ROLE_VARIABLE": e.SimpleBatchNodes(StatementCheckSetRoleVariable, code.StatementCheckSetRoleVariable, "",
			func(v1review.Finding) string { return "No SET ROLE statement found." }, e.PosNil),
		"STATEMENT_CREATE_SPECIFY_SCHEMA": e.SimpleStmt(StatementCreateSpecifySchema, code.StatementCreateWithoutSchemaName,
			e.FmtName("%s schema should be specified.")),
		"STATEMENT_DISALLOW_ADD_COLUMN_WITH_DEFAULT": e.SimpleConst(StatementDisallowAddColumnWithDefault, code.StatementAddColumnWithDefault,
			"Adding column with DEFAULT will locked the whole table and rewriting each rows"),
		"STATEMENT_DISALLOW_ADD_NOT_NULL": e.SimpleStmt(StatementDisallowAddNotNull, code.StatementAddNotNull,
			e.FmtName("Setting NOT NULL will block reads and writes. You can use CHECK (%q IS NOT NULL) instead")),
		"STATEMENT_DISALLOW_COMMIT": e.SimpleStmt(StatementDisallowCommit, code.StatementDisallowCommit, func(stmt v1review.Statement[ast.Node], _ v1review.Finding) string {
			return fmt.Sprintf("Commit is not allowed, related statement: \"%s\"", cmp.Or(v1review.TrimmedText(stmt.Text), "<unknown statement>"))
		}),
		"STATEMENT_DISALLOW_ON_DEL_CASCADE": e.SimpleConst(StatementDisallowOnDelCascade, code.StatementDisallowCascade,
			"The CASCADE option is not permitted for ON DELETE clauses"),
		"STATEMENT_DISALLOW_RM_TBL_CASCADE": e.SimpleConst(StatementDisallowRmTblCascade, code.StatementDisallowCascade,
			"The use of CASCADE is not permitted when removing a table"),
		"STATEMENT_DISALLOW_TRUNCATE": e.SimpleStmt(StatementDisallowTruncate, code.StatementDisallowTruncate, func(_ v1review.Statement[ast.Node], f v1review.Finding) string {
			suffix := ""
			for _, option := range strings.Split(f.Value, ",") {
				switch option {
				case "CASCADE":
					suffix += " CASCADE will wipe dependent tables."
				case "RESTART IDENTITY":
					suffix += " RESTART IDENTITY will reset owned sequences."
				default:
				}
			}
			return fmt.Sprintf(
				`TRUNCATE TABLE %q is not allowed: TRUNCATE bypasses triggers. Unlike Oracle/MySQL/MSSQL, PG TRUNCATE is transactional and rolls back cleanly.%s`,
				f.Table, suffix,
			)
		}, e.PosFinding),
		"STATEMENT_MERGE_ALTER_TABLE": mergeAlterTable(e),
		"STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE": e.SimpleStmt(StatementWhereNoLeadingWildcardLike, code.StatementLeadingWildcardLike,
			e.FmtStmt("\"%s\" uses leading wildcard LIKE")),
		"STATEMENT_SELECT_NO_SELECT_ALL": e.SimpleStmt(StatementSelectNoSelectAll, code.StatementSelectAll, func(stmt v1review.Statement[ast.Node], f v1review.Finding) string {
			text := v1review.TrimmedText(stmt.Text)
			if f.End > f.Start && f.End <= len(stmt.Text) {
				text = strings.TrimSpace(stmt.Text[f.Start:f.End])
			}
			return fmt.Sprintf("\"%s\" uses SELECT all", text)
		}),
		"STATEMENT_NON_TRANSACTIONAL": e.Stmt(StatementNonTransactional,
			func(_ v1review.Statement[ast.Node], _ v1review.Finding) (code.Code, string, bool) {
				return code.StatementNonTransactional, "This statement is non-transactional", true
			},
		),
		"STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS": e.WhereDisallowFuncAndCalc(func(in *v1review.Input[ast.Node]) func([]ast.Node) []v1review.Finding {
			schema := in.DB()
			var searchPath []string
			if in.DBSchema != nil {
				searchPath = analysis.ResolveSearchPath(in.DBSchema.GetSearchPath(), in.SessionUser, func(name string) bool { return schema.SchemaByName(name) != nil })
			}
			if len(searchPath) == 0 {
				searchPath = []string{"public"}
			}
			return func(nodes []ast.Node) []v1review.Finding {
				return StatementWhereDisallowFunctionsAndCalculations(nodes, schema, searchPath)
			}
		}, false, e.PosFinding),
		"STATEMENT_WHERE_REQUIRE_SELECT": e.SimpleStmt(StatementWhereRequireSelect, code.StatementNoWhere, func(stmt v1review.Statement[ast.Node], f v1review.Finding) string {
			text := strings.TrimSpace(stmt.Text)
			if start, end := f.Start, f.End; end > start && end <= len(stmt.Text) {
				if start > 0 && stmt.Text[start-1] == '(' && end < len(stmt.Text) && stmt.Text[end] == ')' {
					start--
					end++
				}
				text = stmt.Text[start:end]
			}
			return fmt.Sprintf("\"%s\" requires WHERE clause", text)
		}),
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE": e.SimpleStmt(StatementWhereRequireUpdateDelete, code.StatementNoWhere,
			e.FmtStmt("\"%s\" requires WHERE clause")),
		"TABLE_COMMENT": e.TableComment(
			func(in *v1review.Input[ast.Node], cfg *v1review.TableCommentConfig) []v1review.Finding {
				return TableComment(in.Nodes, cfg)
			},
			v1review.BacktickName,
		),
		"TABLE_DISALLOW_PARTITION": e.SimpleStmt(TableDisallowPartition, code.CreateTablePartition,
			e.FmtStmt("Table partition is forbidden, but %q creates")),
		"TABLE_DROP_NAMING_CONVENTION": e.NamingRule(
			TableDropNaming, code.TableDropNamingConventionMismatch, "naming_payload is required for table drop naming convention rule", "drop table", false,
			v1review.BacktickName,
		),
		"TABLE_NO_FOREIGN_KEY": e.SimpleStmt(TableNoForeignKey, code.TableHasFK, func(stmt v1review.Statement[ast.Node], f v1review.Finding) string {
			return fmt.Sprintf("Foreign key is not allowed in the table %q.%q, related statement: \"%s\"", f.Value, f.Table, v1review.TrimmedText(stmt.Text))
		}),
		"TABLE_REQUIRE_PK": e.Batch(
			func(in *v1review.Input[ast.Node]) []v1review.Finding {
				startLines := make([]int, len(in.Statements))
				for i, stmt := range in.Statements {
					startLines[i] = stmt.BaseLine + int(e.ContentStartLine(stmt.Text))
				}
				return TableRequirePK(in.Nodes, startLines, in.Original, in.Final)
			},
			func(stmts []v1review.Statement[ast.Node], f v1review.Finding) (code.Code, string, *v1review.Position, bool) {
				if f.Code != v1review.TablePrimaryKeyMissing {
					return 0, "", nil, false
				}
				content := fmt.Sprintf("Table %q.%q requires PRIMARY KEY", f.Value, f.Name)
				line := 0
				if f.Statement >= 0 {
					stmt := stmts[f.Statement]
					line = stmt.BaseLine + int(e.ContentStartLine(stmt.Text))
					if text := v1review.TrimmedText(stmt.Text); text != "" {
						content = fmt.Sprintf("%s, related statement: %q", content, text)
					}
				}
				return code.TableNoPK, content, &v1review.Position{Line: int32(line)}, true
			},
		),
	})
	addLive(e)
	return e
}

func mergeAlterTable(e *v1review.Engine[ast.Node]) v1review.Rule[ast.Node] {
	base := e.BatchNodes(StatementMergeAlterTable,
		func(stmts []v1review.Statement[ast.Node], f v1review.Finding) (code.Code, string, *v1review.Position, bool) {
			// V1 placed the finding on its last statement's last line relative to that
			// statement, without the statement's base line, and ordered findings by that line.
			return code.StatementRedundantAlterTable,
				fmt.Sprintf("There are %s statements to modify table `%s`", f.Value, f.Table),
				&v1review.Position{Line: e.ContentEndLine(stmts[f.Statement].Text)},
				true
		},
	)
	return func(in *v1review.Input[ast.Node]) ([]v1review.Advice, error) {
		adviceList, err := base(in)
		if err != nil {
			return nil, err
		}
		slices.SortStableFunc(adviceList, func(a, b v1review.Advice) int {
			return cmp.Compare(a.Start.Line, b.Start.Line)
		})
		return adviceList, nil
	}
}
