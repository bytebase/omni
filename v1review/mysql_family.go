package v1review

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/v1review/code"
)

// MySQLFamilyRules are the rule functions of a MySQL-family engine (MySQL,
// MariaDB, TiDB, OceanBase), whose V1 advisors printed the same advice. A nil
// function is a rule the engine does not have.
type MySQLFamilyRules[N any] struct {
	// DefinesColumn, ReadsColumnType and DropsColumn name the statements whose
	// V1 advisor read a snapshot even when Bytebase held none, and so failed.
	DefinesColumn   func(N) bool
	ReadsColumnType func(N) bool
	DropsColumn     func(N) bool
	// IsCreateTable tells TABLE_TEXT_FIELDS_TOTAL_LENGTH which code to print.
	IsCreateTable func(N) bool

	MaxStatementsInTransaction bool

	ColumnAutoIncrementInitialValue           func([]N, int) []Finding
	ColumnAutoIncrementMustInteger            func([]N) []Finding
	ColumnAutoIncrementMustUnsigned           func([]N) []Finding
	ColumnComment                             func([]N, bool, int) []Finding
	ColumnCurrentTimeCountLimit               func([]N) []Finding
	ColumnDisallowChange                      func([]N) []Finding
	ColumnDisallowChangeType                  func([]N, Schema) []Finding
	ColumnDisallowChangingOrder               func([]N) []Finding
	ColumnDisallowDrop                        func([]N) []Finding
	ColumnDisallowDropInIndex                 func([]N, Schema) []Finding
	ColumnDisallowSetCharset                  func([]N) []Finding
	ColumnMaximumCharacterLength              func([]N, int) []Finding
	ColumnMaximumVarcharLength                func([]N, int) []Finding
	ColumnNoNull                              func([]N, Schema) []Finding
	ColumnRequireCharset                      func([]N) []Finding
	ColumnRequireCollation                    func([]N) []Finding
	ColumnRequireDefault                      func([]N) []Finding
	ColumnRequired                            func([]N, []string) []Finding
	ColumnSetDefaultForNotNull                func([]N) []Finding
	ColumnTypeDisallowList                    func([]N, []string) []Finding
	DatabaseDropEmptyDatabase                 func([]N, Schema) []Finding
	EngineMySQLUseInnoDB                      func([]N) []Finding
	IndexKeyNumberLimit                       func([]N, int) []Finding
	IndexNoDuplicateColumn                    func([]N) []Finding
	IndexPKTypeLimit                          func([]N, Schema) ([]Finding, error)
	IndexPrimaryKeyTypeAllowlist              func([]N, []string, Schema) ([]Finding, error)
	IndexTotalNumberLimit                     func([]N, int, Schema) ([]Finding, error)
	IndexTypeAllowList                        func([]N, []string) []Finding
	IndexTypeNoBlob                           func([]N, Schema) ([]Finding, error)
	NamingAutoIncrementColumn                 func([]N, NamingConfig) ([]Finding, error)
	NamingColumn                              func([]N, NamingConfig) ([]Finding, error)
	NamingForeignKey                          func([]N, TemplateConfig) ([]Finding, error)
	NamingIdentifierNoKeyword                 func([]N) []Finding
	NamingIndex                               func([]N, TemplateConfig, Schema) []Finding
	NamingTable                               func([]N, NamingConfig) ([]Finding, error)
	NamingUniqueKey                           func([]N, TemplateConfig, Schema) []Finding
	SchemaBackwardCompatibility               func([]N) []Finding
	StatementAddColumnWithoutPosition         func([]N) []Finding
	StatementDisallowCommit                   func([]N) []Finding
	StatementDisallowLimit                    func([]N) []Finding
	StatementDisallowOrderBy                  func([]N) []Finding
	StatementDisallowTruncate                 func([]N) []Finding
	StatementInsertDisallowOrderByRand        func([]N) []Finding
	StatementInsertMustSpecifyColumn          func([]N) []Finding
	StatementMaxExecutionTime                 func([]N) []Finding
	StatementMergeAlterTable                  func([]N) []Finding
	StatementRequireAlgorithmOption           func([]N) []Finding
	StatementRequireLockOption                func([]N) []Finding
	StatementSelectNoSelectAll                func([]N) []Finding
	StatementWhereDisallowFunctionsAndCalc    func([]N, Schema) []Finding
	StatementWhereMaximumLogicalOperatorCount func([]N, int) []Finding
	StatementWhereNoEqualNull                 func([]N) []Finding
	StatementWhereNoLeadingWildcardLike       func([]N) []Finding
	StatementWhereRequireSelect               func([]N) []Finding
	StatementWhereRequireUpdateDelete         func([]N) []Finding
	SystemCharsetAllowlist                    func([]N, []string) []Finding
	SystemCollationAllowlist                  func([]N, []string) []Finding
	SystemEventDisallowCreate                 func([]N) []Finding
	SystemFunctionDisallowCreate              func([]N) []Finding
	SystemFunctionDisallowedList              func([]N, []string) []Finding
	SystemProcedureDisallowCreate             func([]N) []Finding
	SystemViewDisallowCreate                  func([]N) []Finding
	TableComment                              func([]N, *TableCommentConfig) []Finding
	TableDisallowDDL                          func([]N, []string) []Finding
	TableDisallowDML                          func([]N, []string) []Finding
	TableDisallowPartition                    func([]N) []Finding
	TableDisallowSetCharset                   func([]N) []Finding
	TableDisallowTrigger                      func([]N) []Finding
	TableDropNaming                           func([]N, NamingConfig) ([]Finding, error)
	TableLimitSize                            func([]N, *metadata.DatabaseSchemaMetadata, int) []Finding
	TableNoDuplicateIndex                     func([]N) []Finding
	TableNoForeignKey                         func([]N) []Finding
	TableRequireCharset                       func([]N) []Finding
	TableRequireCollation                     func([]N) []Finding
	TableRequirePK                            func([]N, *Schema) []Finding
	TableTextFieldsTotalLength                func([]N, *Schema, int) []Finding
}

var (
	dmlLimitCodes   = map[string]code.Code{"INSERT": code.InsertUseLimit, "UPDATE": code.UpdateUseLimit, "DELETE": code.DeleteUseLimit}
	dmlOrderByCodes = map[string]code.Code{"UPDATE": code.UpdateUseOrderBy, "DELETE": code.DeleteUseOrderBy}
)

// AddMySQLFamily adds every non-nil rule of rules to e's rules.
func (e *Engine[N]) AddMySQLFamily(rules MySQLFamilyRules[N]) {
	add := func(ruleType string, rule Rule[N]) { e.rules[ruleType] = rule }
	addSimple := func(ruleType string, fn func([]N) []Finding, c code.Code, pos PosFunc[N], content func(Statement[N], Finding) string) {
		if fn != nil {
			add(ruleType, e.SimpleStmt(fn, c, content, pos))
		}
	}
	fmtStmt := func(format string) func(Statement[N], Finding) string {
		return func(stmt Statement[N], _ Finding) string { return fmt.Sprintf(format, e.stmtText(stmt, false)) }
	}
	addDisallowCreate := func(ruleType string, fn func([]N) []Finding, c code.Code, object string) {
		addSimple(ruleType, fn, c, e.posBaseLineTwice, fmtStmt(object+" is forbidden, but \"%s\" creates"))
	}
	addNumber := func(ruleType string, fn func([]N, int) []Finding, missingMsg string, positiveOnly bool, c code.Code, pos PosFunc[N], content func(Statement[N], Finding, int) string) {
		if fn != nil {
			add(ruleType, e.numberStmtWithMsg(fn, missingMsg, positiveOnly, c, content, pos))
		}
	}
	addStringArray := func(ruleType string, fn func([]N, []string) []Finding, c code.Code, pos PosFunc[N], content func(Statement[N], Finding) string) {
		if fn != nil {
			add(ruleType, e.StringArrayStmt(fn, "", c, "", content, pos))
		}
	}
	addNaming := func(ruleType string, fn func([]N, NamingConfig) ([]Finding, error), c code.Code, missingMsg, kind string, checkLength bool, subject func(Finding) string, pos PosFunc[N]) {
		if fn != nil {
			add(ruleType, e.NamingRule(fn, c, missingMsg, kind, checkLength, subject, pos))
		}
	}
	addSimpleBatch := func(ruleType string, fn func([]N) []Finding, c code.Code, content func(Finding) string, pos PosFunc[N]) {
		if fn != nil {
			add(ruleType, e.SimpleBatchNodes(fn, c, "", content, pos))
		}
	}
	addOriginalSchemaBatch := func(ruleType string, fn func([]N, Schema) ([]Finding, error), c code.Code, content func(Finding) string) {
		if fn != nil {
			add(ruleType, e.SchemaBatch(c, func(_ *Input[N], f Finding) string { return content(f) }, func(in *Input[N]) ([]Finding, *Schema, error) {
				findings, err := fn(in.Nodes, in.Original.OrZero())
				return findings, in.Original, err
			}, e.PosFinding))
		}
	}

	addSimple("COLUMN_AUTO_INCREMENT_MUST_INTEGER", rules.ColumnAutoIncrementMustInteger, code.AutoIncrementColumnNotInteger, e.posAbsOrFinding, e.FmtTableCol("Auto-increment column `%s`.`%s` requires integer type"))
	addSimple("COLUMN_AUTO_INCREMENT_MUST_UNSIGNED", rules.ColumnAutoIncrementMustUnsigned, code.AutoIncrementColumnSigned, e.posAbsOrFinding, e.FmtTableCol("Auto-increment column `%s`.`%s` is not UNSIGNED type"))
	addSimple("COLUMN_DISALLOW_CHANGE", rules.ColumnDisallowChange, code.UseChangeColumnStatement, e.posStatementAbsOrStmt, fmtStmt("\"%s\" contains CHANGE COLUMN statement"))
	addSimple("COLUMN_DISALLOW_CHANGING_ORDER", rules.ColumnDisallowChangingOrder, code.ChangeColumnOrder, e.posStatementAbsOrStmt, fmtStmt("\"%s\" changes column order"))
	addSimple("COLUMN_DISALLOW_DROP", rules.ColumnDisallowDrop, code.DropColumn, e.posAbsOrFinding, func(_ Statement[N], f Finding) string {
		return fmt.Sprintf("drops column \"%s\" of table \"%s\"", f.Name, f.Table)
	})
	addSimple("COLUMN_DISALLOW_SET_CHARSET", rules.ColumnDisallowSetCharset, code.SetColumnCharset, e.PosStatement, fmtStmt("Disallow set column charset but \"%s\" does"))
	addSimple("COLUMN_REQUIRE_CHARSET", rules.ColumnRequireCharset, code.NoCharset, e.posAbsOrFinding, e.FmtName("Column %s does not have a character set specified"))
	addSimple("COLUMN_REQUIRE_COLLATION", rules.ColumnRequireCollation, code.NoCollation, e.posAbsOrFinding, e.FmtName("Column %s does not have a collation specified"))
	addSimple("COLUMN_REQUIRE_DEFAULT", rules.ColumnRequireDefault, code.NoDefault, e.posAbsOrFinding, e.FmtTableCol("Column `%s`.`%s` doesn't have DEFAULT."))
	addSimple("COLUMN_SET_DEFAULT_FOR_NOT_NULL", rules.ColumnSetDefaultForNotNull, code.NotNullColumnWithNoDefault, e.posAlterFirstToken, e.FmtTableCol("Column `%s`.`%s` is NOT NULL but doesn't have DEFAULT"))
	addSimple("ENGINE_MYSQL_USE_INNODB", rules.EngineMySQLUseInnoDB, code.NotInnoDBEngine, e.PosSearchOrStart, e.FmtStmt("\"%s;\" doesn't use InnoDB engine"))
	addSimple("INDEX_NO_DUPLICATE_COLUMN", rules.IndexNoDuplicateColumn, code.DuplicateColumnInIndex, e.PosFinding, func(stmt Statement[N], f Finding) string {
		return fmt.Sprintf("%s `%s` has duplicate column `%s`.`%s`", f.Value, keyName(stmt.Text, f, e.tidbQuirks), f.Table, f.Other)
	})
	addSimple("NAMING_IDENTIFIER_NO_KEYWORD", rules.NamingIdentifierNoKeyword, code.NameIsKeywordIdentifier, e.posSearchOrFinding, e.FmtName("Identifier %q is a keyword and should be avoided"))
	addSimple("STATEMENT_ADD_COLUMN_WITHOUT_POSITION", rules.StatementAddColumnWithoutPosition, code.StatementAddColumnWithPosition, e.PosFinding, e.FmtName("add column with position \"%s\""))
	addSimple("STATEMENT_DISALLOW_COMMIT", rules.StatementDisallowCommit, code.StatementDisallowCommit, e.posFindingOrTiDBFirstToken, fmtStmt("Commit is not allowed, related statement: \"%s\""))
	addSimple("STATEMENT_INSERT_DISALLOW_ORDER_BY_RAND", rules.StatementInsertDisallowOrderByRand, code.InsertUseOrderByRand, e.posFindingOrTiDBFirstToken, fmtStmt("\"%s\" uses ORDER BY RAND in the INSERT statement"))
	addSimple("STATEMENT_INSERT_MUST_SPECIFY_COLUMN", rules.StatementInsertMustSpecifyColumn, code.InsertNotSpecifyColumn, e.posAbsOrFinding, func(stmt Statement[N], _ Finding) string {
		return fmt.Sprintf("The INSERT statement must specify columns but \"%s\" does not", e.stmtText(stmt, true))
	})
	addSimple("STATEMENT_REQUIRE_ALGORITHM_OPTION", rules.StatementRequireAlgorithmOption, code.StatementNoAlgorithmOption, e.PosFinding, e.FmtName("ALTER TABLE statement should include %s option"))
	addSimple("STATEMENT_REQUIRE_LOCK_OPTION", rules.StatementRequireLockOption, code.StatementNoLockOption, e.PosFinding, e.FmtName("ALTER TABLE statement should include %s option"))
	addSimple("STATEMENT_SELECT_NO_SELECT_ALL", rules.StatementSelectNoSelectAll, code.StatementSelectAll, e.posFindingOrTiDBFirstToken, fmtStmt("\"%s\" uses SELECT all"))
	addSimple("STATEMENT_WHERE_NO_EQUAL_NULL", rules.StatementWhereNoEqualNull, code.StatementWhereNoEqualNull, e.PosFinding, fmtStmt("WHERE clause contains equal null: %s"))
	addSimple("STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE", rules.StatementWhereNoLeadingWildcardLike, code.StatementLeadingWildcardLike, e.posFindingOrTiDBFirstToken, fmtStmt("\"%s\" uses leading wildcard LIKE"))
	addSimple("STATEMENT_WHERE_REQUIRE_SELECT", rules.StatementWhereRequireSelect, code.StatementNoWhere, e.posFindingOrTiDBFirstToken, fmtStmt("\"%s\" requires WHERE clause"))
	addSimple("STATEMENT_WHERE_REQUIRE_UPDATE_DELETE", rules.StatementWhereRequireUpdateDelete, code.StatementNoWhere, e.posFindingOrTiDBFirstToken, fmtStmt("\"%s\" requires WHERE clause"))
	addSimple("TABLE_DISALLOW_PARTITION", rules.TableDisallowPartition, code.CreateTablePartition, e.PosStatement, fmtStmt("Table partition is forbidden, but \"%s\" creates"))
	addSimple("TABLE_DISALLOW_SET_CHARSET", rules.TableDisallowSetCharset, code.DisallowSetCharset, e.PosStatement, fmtStmt("Set charset on tables is disallowed, but \"%s\" uses"))
	addSimple("TABLE_REQUIRE_CHARSET", rules.TableRequireCharset, code.NoCharset, e.PosStatement, e.FmtName("Table %s does not have a character set specified"))
	addSimple("TABLE_REQUIRE_COLLATION", rules.TableRequireCollation, code.NoCollation, e.PosStatement, e.FmtName("Table %s does not have a collation specified"))

	addDisallowCreate("SYSTEM_EVENT_DISALLOW_CREATE", rules.SystemEventDisallowCreate, code.DisallowCreateEvent, "Event")
	addDisallowCreate("SYSTEM_FUNCTION_DISALLOW_CREATE", rules.SystemFunctionDisallowCreate, code.DisallowCreateFunction, "Function")
	addDisallowCreate("SYSTEM_PROCEDURE_DISALLOW_CREATE", rules.SystemProcedureDisallowCreate, code.DisallowCreateProcedure, "Procedure")
	addDisallowCreate("SYSTEM_VIEW_DISALLOW_CREATE", rules.SystemViewDisallowCreate, code.DisallowCreateView, "View")
	addDisallowCreate("TABLE_DISALLOW_TRIGGER", rules.TableDisallowTrigger, code.CreateTableTrigger, "Trigger")

	addNumber("COLUMN_AUTO_INCREMENT_INITIAL_VALUE", rules.ColumnAutoIncrementInitialValue, "number_payload is required for column auto increment initial value rule", false, code.AutoIncrementColumnInitialValueNotMatch, e.posAbsOrFinding, func(_ Statement[N], f Finding, value int) string {
		return fmt.Sprintf("The initial auto-increment value in table `%s` is %s, which doesn't equal %v", f.Table, f.Value, value)
	})
	addNumber("COLUMN_MAXIMUM_CHARACTER_LENGTH", rules.ColumnMaximumCharacterLength, "number_payload is required for column maximum character length rule", true, code.CharLengthExceedsLimit, e.posAbsOrFinding, func(_ Statement[N], f Finding, maximum int) string {
		if e.tidbQuirks {
			return fmt.Sprintf("The length of the CHAR column `%s` is %s, bigger than %d, please use VARCHAR instead", f.Name, f.Value, maximum)
		}
		return fmt.Sprintf("The length of the CHAR column `%s.%s` is bigger than %d, please use VARCHAR instead", f.Table, f.Name, maximum)
	})
	addNumber("COLUMN_MAXIMUM_VARCHAR_LENGTH", rules.ColumnMaximumVarcharLength, "number_payload is required for column maximum varchar length rule", true, code.VarcharLengthExceedsLimit, e.posAbsOrFinding, func(_ Statement[N], f Finding, maximum int) string {
		return fmt.Sprintf("The length of the VARCHAR column `%s.%s` is bigger than %d", f.Table, f.Name, maximum)
	})
	addNumber("INDEX_KEY_NUMBER_LIMIT", rules.IndexKeyNumberLimit, "", false, code.IndexKeyNumberExceedsLimit, e.PosFinding, func(stmt Statement[N], f Finding, limit int) string {
		return fmt.Sprintf("The number of index `%s` in table `%s` should be not greater than %d", keyName(stmt.Text, f, e.tidbQuirks), f.Table, limit)
	})
	addNumber("STATEMENT_WHERE_MAXIMUM_LOGICAL_OPERATOR_COUNT", rules.StatementWhereMaximumLogicalOperatorCount, "", false, code.StatementWhereMaximumLogicalOperatorCount, e.PosFinding, func(stmt Statement[N], f Finding, maximum int) string {
		op := "the OR predicate"
		if f.Name == "IN" {
			op = "IN predicate"
		}
		return fmt.Sprintf("Number of tokens (%s) in %s operation exceeds limit (%d) in statement %q.", f.Value, op, maximum, strings.TrimSpace(stmt.Text))
	})

	addStringArray("COLUMN_TYPE_DISALLOW_LIST", rules.ColumnTypeDisallowList, code.DisabledColumnType, e.posAbsOrFinding, func(_ Statement[N], f Finding) string {
		return fmt.Sprintf("Disallow column type %s but column `%s`.`%s` is", f.Value, f.Table, f.Name)
	})
	addStringArray("INDEX_TYPE_ALLOW_LIST", rules.IndexTypeAllowList, code.IndexTypeNotAllowed, e.PosFinding, func(_ Statement[N], f Finding) string {
		return fmt.Sprintf("Index type `%s` is not allowed", f.Value)
	})
	addStringArray("SYSTEM_CHARSET_ALLOWLIST", rules.SystemCharsetAllowlist, code.DisabledCharset, e.posAllowlist, func(stmt Statement[N], f Finding) string {
		return fmt.Sprintf("\"%s\" used disabled charset '%s'", strings.TrimSpace(stmt.Text), f.Name)
	})
	addStringArray("SYSTEM_COLLATION_ALLOWLIST", rules.SystemCollationAllowlist, code.DisabledCollation, e.posAllowlist, func(stmt Statement[N], f Finding) string {
		return fmt.Sprintf("\"%s\" used disabled collation '%s'", strings.TrimSpace(stmt.Text), f.Name)
	})
	addStringArray("SYSTEM_FUNCTION_DISALLOWED_LIST", rules.SystemFunctionDisallowedList, code.DisabledFunction, e.posBaseLineTwice, func(stmt Statement[N], f Finding) string {
		return fmt.Sprintf("Function \"%s\" is disallowed, but \"%s\" uses", f.Name, strings.TrimSpace(stmt.Text))
	})
	addStringArray("TABLE_DISALLOW_DDL", rules.TableDisallowDDL, code.TableDisallowDDL, e.PosFinding, e.FmtName("DDL is disallowed on table %s."))
	addStringArray("TABLE_DISALLOW_DML", rules.TableDisallowDML, code.TableDisallowDML, e.PosFinding, e.FmtName("DML is disallowed on table %s."))

	btTableCol := func(f Finding) string { return fmt.Sprintf("`%s`.`%s`", f.Table, f.Name) }
	addNaming("NAMING_TABLE", rules.NamingTable, code.NamingTableConventionMismatch, "naming_payload is required for naming table rule", "table", true, BacktickName, e.PosFinding)
	addNaming("NAMING_COLUMN", rules.NamingColumn, code.NamingColumnConventionMismatch, "naming_payload is required for naming column rule", "column", true, btTableCol, e.posAbsOrFinding)
	addNaming("NAMING_COLUMN_AUTO_INCREMENT", rules.NamingAutoIncrementColumn, code.NamingAutoIncrementColumnConventionMismatch, "", "auto_increment column", true, btTableCol, e.posAbsOrFinding)
	addNaming("TABLE_DROP_NAMING_CONVENTION", rules.TableDropNaming, code.TableDropNamingConventionMismatch, "naming_payload is required for table drop naming convention rule", "drop table", false, BacktickName, e.posAbsOrFinding)

	invalidTemplateContent := func(stmt Statement[N], f Finding) string {
		return fmt.Sprintf("%q meet internal error %q", TrimmedText(stmt.Text), f.Detail)
	}
	if rules.NamingForeignKey != nil {
		add("NAMING_INDEX_FK", e.TemplateNaming(TemplateNamingConfig[N]{
			FnNoSchema: rules.NamingForeignKey, Code: code.NamingFKConventionMismatch, Kind: "Foreign key",
			InvalidContent: invalidTemplateContent, NilInvalidPos: true, BacktickQuote: true, Pos: e.PosFinding,
		}))
	}
	if rules.NamingIndex != nil {
		errTitle := "Internal error for unique key naming convention rule"
		if e.tidbQuirks {
			errTitle = ""
		}
		add("NAMING_INDEX_IDX", e.TemplateNaming(TemplateNamingConfig[N]{
			FnNoErr: rules.NamingIndex, Code: code.NamingIndexConventionMismatch, Kind: "Index", ErrTitle: errTitle,
			InvalidContent: invalidTemplateContent, NilInvalidPos: true, BacktickQuote: true, Pos: e.PosFinding,
		}))
	}
	if rules.NamingUniqueKey != nil {
		add("NAMING_INDEX_UK", e.TemplateNaming(TemplateNamingConfig[N]{
			FnNoErr: rules.NamingUniqueKey, Code: code.NamingUKConventionMismatch, Kind: "Unique key",
			InvalidContent: invalidTemplateContent, NilInvalidPos: true, BacktickQuote: true, Pos: e.PosFinding,
		}))
	}

	addDMLClause := func(ruleType string, fn func([]N) []Finding, codes map[string]code.Code, format string) {
		if fn != nil {
			add(ruleType, e.StmtNodes(fn, func(stmt Statement[N], f Finding) (code.Code, string, bool) {
				return codes[f.Name], fmt.Sprintf(format, e.stmtText(stmt, false)), true
			}, e.posFindingOrTiDBFirstToken))
		}
	}
	addDMLClause("STATEMENT_DISALLOW_LIMIT", rules.StatementDisallowLimit, dmlLimitCodes, "LIMIT clause is forbidden in INSERT, UPDATE and DELETE statement, but \"%s\" uses")
	addDMLClause("STATEMENT_DISALLOW_ORDER_BY", rules.StatementDisallowOrderBy, dmlOrderByCodes, "ORDER BY clause is forbidden in DELETE and UPDATE statements, but \"%s\" uses")
	if rules.StatementDisallowTruncate != nil {
		add("STATEMENT_DISALLOW_TRUNCATE", e.StmtNodes(rules.StatementDisallowTruncate, func(_ Statement[N], f Finding) (code.Code, string, bool) {
			switch f.Code {
			case Truncate:
				return code.StatementDisallowTruncate, fmt.Sprintf(`TRUNCATE TABLE %q is not allowed: TRUNCATE auto-commits (breaking surrounding transactional work), bypasses triggers, and resets AUTO_INCREMENT. Prior-backup treats this as DDL and does not produce row-level snapshots.`, f.Table), true
			case TruncatePartition:
				return code.StatementDisallowTruncate, fmt.Sprintf(`ALTER TABLE %q TRUNCATE PARTITION %q is not allowed: partition truncate shares the auto-commit and prior-backup gaps of TRUNCATE TABLE on MySQL.`, f.Table, f.Name), true
			default:
				return 0, "", false
			}
		}, e.PosFinding))
	}
	if rules.TableNoForeignKey != nil {
		add("TABLE_NO_FOREIGN_KEY", e.StmtNodes(rules.TableNoForeignKey, func(_ Statement[N], f Finding) (code.Code, string, bool) {
			if f.Code != "" && f.Code != TableForeignKey {
				return 0, "", false
			}
			return code.TableHasFK, fmt.Sprintf("Foreign key is not allowed in the table `%s`", cmp.Or(f.Table, f.Name)), true
		}, e.posBaseLineTwice))
	}

	if rules.ColumnCurrentTimeCountLimit != nil {
		add("COLUMN_CURRENT_TIME_COUNT_LIMIT", e.BatchNodes(rules.ColumnCurrentTimeCountLimit, func(stmts []Statement[N], f Finding) (code.Code, string, *Position, bool) {
			switch f.Code {
			case ColumnDefaultCurrentTimeCount:
				return code.DefaultCurrentTimeColumnCountExceedsLimit, fmt.Sprintf("Table `%s` has %s DEFAULT CURRENT_TIMESTAMP() columns. The count greater than %d.", f.Table, f.Value, 2), e.posAbsOrFinding(stmts[f.Statement], f), true
			case ColumnOnUpdateCurrentTimeCount:
				return code.OnUpdateCurrentTimeColumnCountExceedsLimit, fmt.Sprintf("Table `%s` has %s ON UPDATE CURRENT_TIMESTAMP() columns. The count greater than %d.", f.Table, f.Value, 1), e.posAbsOrFinding(stmts[f.Statement], f), true
			default:
				return 0, "", nil, false
			}
		}))
	}
	if fn := rules.SchemaBackwardCompatibility; fn != nil {
		add("SCHEMA_BACKWARD_COMPATIBILITY", e.BackwardCompatibility(
			func(in *Input[N]) []Finding { return fn(in.Nodes) },
			nil,
			func(stmt Statement[N], _ Finding, _ string) string {
				return fmt.Sprintf("\"%s\" may cause incompatibility with the existing data and code", e.stmtText(stmt, true))
			},
			e.posBaseLineTwice,
		))
	}
	addSimpleBatch("STATEMENT_MAX_EXECUTION_TIME", rules.StatementMaxExecutionTime, code.StatementNoMaxExecutionTime, FmtFindingName("The %s is not set"), e.PosNil)
	addSimpleBatch("STATEMENT_MERGE_ALTER_TABLE", rules.StatementMergeAlterTable, code.StatementRedundantAlterTable, func(f Finding) string {
		return fmt.Sprintf("There are %s statements to modify table `%s`", f.Value, f.Table)
	}, e.posFindingOrTiDBFirstToken)
	addSimpleBatch("TABLE_NO_DUPLICATE_INDEX", rules.TableNoDuplicateIndex, code.DuplicateIndexInTable, func(f Finding) string {
		return fmt.Sprintf("`%s` has duplicate index `%s`", f.Table, f.Name)
	}, e.PosFinding)

	if fn := rules.StatementWhereDisallowFunctionsAndCalc; fn != nil {
		add("STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS", e.WhereDisallowFuncAndCalc(func(in *Input[N]) func([]N) []Finding {
			schema := in.DB()
			return func(nodes []N) []Finding { return fn(nodes, schema) }
		}, false, e.PosFinding))
	}
	addOriginalSchemaBatch("INDEX_PK_TYPE_LIMIT", rules.IndexPKTypeLimit, code.IndexPKType, func(f Finding) string {
		return fmt.Sprintf("Columns in primary key must be INT/BIGINT but `%s`.`%s` is %s", f.Table, f.Name, f.Value)
	})
	addOriginalSchemaBatch("INDEX_TYPE_NO_BLOB", rules.IndexTypeNoBlob, code.IndexTypeNoBlob, func(f Finding) string {
		return fmt.Sprintf("Columns in index must not be BLOB but `%s`.`%s` is %s", f.Table, f.Name, f.Value)
	})
	if fn := rules.IndexPrimaryKeyTypeAllowlist; fn != nil {
		add("INDEX_PRIMARY_KEY_TYPE_ALLOWLIST", e.SchemaBatch(code.IndexPKType, func(_ *Input[N], f Finding) string {
			return fmt.Sprintf("The column `%s` in table `%s` is one of the primary key, but its type \"%s\" is not in allowlist", f.Name, f.Table, f.Value)
		}, func(in *Input[N]) ([]Finding, *Schema, error) {
			list, err := requireStrings(in, "string_array_payload is required for this rule")
			if err != nil {
				return nil, nil, err
			}
			findings, err := fn(in.Nodes, list, in.Original.OrZero())
			return findings, in.Original, err
		}, e.PosFinding))
	}
	if fn := rules.IndexTotalNumberLimit; fn != nil {
		add("INDEX_TOTAL_NUMBER_LIMIT", e.IndexTotalNumberLimit(fn, func(f Finding, limit int) string {
			return fmt.Sprintf("The count of index in table `%s` should be no more than %d, but found %s", f.Table, limit, f.Value)
		}, e.PosFinding))
	}

	if rules.MaxStatementsInTransaction {
		add("STATEMENT_MAXIMUM_STATEMENTS_IN_TRANSACTION", func(in *Input[N]) ([]Advice, error) {
			_, err := requireNumber(in, "number_payload is required for this rule")
			return nil, err
		})
	}
	if fn := rules.ColumnComment; fn != nil {
		add("COLUMN_COMMENT", e.mysqlColumnComment(fn))
	}
	if fn := rules.ColumnDisallowChangeType; fn != nil {
		add("COLUMN_DISALLOW_CHANGE_TYPE", e.StmtCtx(
			func(in *Input[N]) (func([]N) []Finding, error) {
				guardNilSchema(in.Original, in.Nodes, rules.ReadsColumnType)
				schema := in.Original.OrZero()
				return func(nodes []N) []Finding { return fn(nodes, schema) }, nil
			},
			func(_ *Input[N], stmt Statement[N], _ Finding) (code.Code, string, bool) {
				return code.ChangeColumnType, fmt.Sprintf("\"%s\" changes column type", e.stmtText(stmt, false)), true
			},
			e.posAbsOrFinding,
		))
	}
	if fn := rules.ColumnDisallowDropInIndex; fn != nil {
		add("COLUMN_DISALLOW_DROP_IN_INDEX", e.SimpleBatch(
			func(in *Input[N]) []Finding {
				guardNilSchema(in.Original, in.Nodes, rules.DropsColumn)
				return fn(in.Nodes, in.Original.OrZero())
			},
			code.DropIndexColumn, "",
			func(f Finding) string { return fmt.Sprintf("`%s`.`%s` cannot drop index column", f.Table, f.Name) },
			e.posFindingOrTiDBFirstToken,
		))
	}
	if fn := rules.ColumnNoNull; fn != nil {
		add("COLUMN_NO_NULL", e.mysqlColumnNoNull(rules.DefinesColumn, fn))
	}
	if fn := rules.ColumnRequired; fn != nil {
		add("COLUMN_REQUIRED", e.ColumnRequired(ColumnRequiredConfig[N]{
			Fn:        fn,
			Batch:     true,
			SameGroup: func(a, b Finding) bool { return a.Table == b.Table },
			TableFmt:  "Table `%s` requires columns: %s",
			Pos: func(stmt Statement[N], f Finding) *Position {
				if e.tidbQuirks {
					return e.PosStatement(stmt, f)
				}
				return &Position{Line: int32(stmt.BaseLine()) + e.FindingLine(stmt.Text, f)}
			},
		}))
	}
	if fn := rules.DatabaseDropEmptyDatabase; fn != nil {
		add("DATABASE_DROP_EMPTY_DATABASE", e.StmtCtx(
			func(in *Input[N]) (func([]N) []Finding, error) {
				schema := in.Original.OrZero()
				return func(nodes []N) []Finding { return fn(nodes, schema) }, nil
			},
			func(in *Input[N], _ Statement[N], f Finding) (code.Code, string, bool) {
				switch f.Code {
				case DatabaseNotCurrent:
					return code.NotCurrentDatabase, fmt.Sprintf("Database `%s` that is trying to be deleted is not the current database `%s`", f.Name, in.Original.Metadata.GetName()), true
				case DatabaseNotEmpty:
					return code.DatabaseNotEmpty, fmt.Sprintf("Database `%s` is not allowed to drop if not empty", f.Name), true
				default:
					return 0, "", false
				}
			},
			e.posBaseLineTwice,
		))
	}
	if fn := rules.TableComment; fn != nil {
		add("TABLE_COMMENT", e.StmtCtx(
			func(in *Input[N]) (func([]N) []Finding, error) {
				var cfg *TableCommentConfig
				if p := in.Payload.Comment; p != nil {
					cfg = &TableCommentConfig{Required: p.Required, MaxLength: p.MaxLength}
				}
				return func(nodes []N) []Finding { return fn(nodes, cfg) }, nil
			},
			func(in *Input[N], _ Statement[N], f Finding) (code.Code, string, bool) {
				switch f.Code {
				case TableCommentMissing:
					return code.CommentEmpty, fmt.Sprintf("Table `%s` requires comments", f.Name), true
				case TableCommentTooLong:
					return code.CommentTooLong, fmt.Sprintf("The length of table `%s` comment should be within %d characters", f.Name, in.Payload.Comment.MaxLength), true
				default:
					return 0, "", false
				}
			},
			e.PosStatement,
		))
	}
	if fn := rules.TableLimitSize; fn != nil {
		add("TABLE_LIMIT_SIZE", e.SchemaBatch(code.TableExceedLimitSize,
			func(_ *Input[N], f Finding) string {
				return fmt.Sprintf("Apply DDL on large table '%s' ( %s rows ) will lock table for a long time", f.Name, f.Value)
			},
			func(in *Input[N]) ([]Finding, *Schema, error) {
				limit, err := requireNumber(in, "number_payload is required for this rule")
				if err != nil {
					return nil, nil, err
				}
				return fn(in.Nodes, in.DBSchema, limit), nil, nil
			},
			e.PosStatement,
		))
	}
	if fn := rules.TableRequirePK; fn != nil {
		add("TABLE_REQUIRE_PK", e.Batch(
			func(in *Input[N]) []Finding { return fn(in.Nodes, in.Original) },
			func(stmts []Statement[N], f Finding) (code.Code, string, *Position, bool) {
				if f.Code != TablePrimaryKeyMissing {
					return 0, "", nil, false
				}
				pos := LinePosition(0)
				if f.Statement >= 0 {
					pos = e.posAbsOrFinding(stmts[f.Statement], f)
				}
				return code.TableNoPK, fmt.Sprintf("Table `%s` requires PRIMARY KEY", f.Name), pos, true
			},
		))
	}
	if fn := rules.TableTextFieldsTotalLength; fn != nil {
		add("TABLE_TEXT_FIELDS_TOTAL_LENGTH", e.StmtCtx(
			func(in *Input[N]) (func([]N) []Finding, error) {
				maximum, err := requireNumber(in, "number_payload is required for this rule")
				if err != nil {
					return nil, err
				}
				return func(nodes []N) []Finding { return fn(nodes, in.Final, maximum) }, nil
			},
			func(in *Input[N], stmt Statement[N], f Finding) (code.Code, string, bool) {
				if f.Code != TableTextTooLong {
					return 0, "", false
				}
				adviceCode := code.TotalTextLengthExceedsLimit
				if rules.IsCreateTable != nil && rules.IsCreateTable(stmt.Node) {
					adviceCode = code.IndexCountExceedsLimit
				}
				return adviceCode, fmt.Sprintf("Table %q total text column length (%s) exceeds the limit (%d).", f.Name, f.Value, in.Payload.Number.Number), true
			},
			func(stmt Statement[N], f Finding) *Position {
				return &Position{Line: int32(stmt.BaseLine()) + e.FindingLine(stmt.Text, f)}
			},
		))
	}
}

// guardNilSchema fails as the V1 advisor did when a statement made it read a
// snapshot Bytebase did not hold.
func guardNilSchema[N any](s *Schema, nodes []N, pred func(N) bool) {
	if s == nil && pred != nil && slices.ContainsFunc(nodes, pred) {
		panicNilSchema()
	}
}

func (e *Engine[N]) mysqlColumnComment(fn func([]N, bool, int) []Finding) Rule[N] {
	return func(in *Input[N]) ([]Advice, error) {
		payload := in.Payload.Comment
		required, maxLength := true, 0
		if e.tidbQuirks {
			required, maxLength = false, -1
		}
		if payload != nil {
			required, maxLength = payload.Required, payload.MaxLength
		}
		var out []Advice
		for i, stmt := range in.Statements {
			for _, f := range fn(one(in.Nodes, i), required, maxLength) {
				if payload == nil {
					return nil, errors.New("comment_convention_payload is required for column comment rule")
				}
				var a Advice
				switch f.Code {
				case ColumnCommentTooLong:
					if e.tidbQuirks && payload.MaxLength < 0 {
						continue
					}
					a = advice(code.CommentTooLong, fmt.Sprintf("The length of column `%s`.`%s` comment should be within %d characters", f.Table, f.Name, payload.MaxLength), nil)
				case ColumnCommentMissing:
					a = advice(code.CommentEmpty, fmt.Sprintf("Column `%s`.`%s` requires comments", f.Table, f.Name), nil)
				default:
					continue
				}
				a.Start = e.posAlterFirstToken(stmt, f)
				out = append(out, a)
			}
		}
		return out, nil
	}
}

func (e *Engine[N]) mysqlColumnNoNull(definesColumn func(N) bool, fn func([]N, Schema) []Finding) Rule[N] {
	return func(in *Input[N]) ([]Advice, error) {
		guardNilSchema(in.Final, in.Nodes, definesColumn)
		type placed struct {
			pos    *Position
			column string
			table  string
		}
		var columns []placed
		for _, f := range fn(in.Nodes, in.Final.OrZero()) {
			columns = append(columns, placed{pos: e.posAbsOrFinding(in.Statements[f.Statement], f), column: f.Name, table: f.Table})
		}
		slices.SortStableFunc(columns, func(a, b placed) int {
			return cmp.Or(cmp.Compare(a.pos.Line, b.pos.Line), cmp.Compare(a.column, b.column))
		})
		var out []Advice
		for _, c := range columns {
			out = append(out, advice(code.ColumnCannotNull, fmt.Sprintf("`%s`.`%s` cannot have NULL value", c.table, c.column), c.pos))
		}
		return out, nil
	}
}
