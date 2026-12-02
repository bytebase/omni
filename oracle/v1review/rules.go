package v1review

import (
	"fmt"
	"maps"
	"strings"

	"github.com/bytebase/omni/oracle/ast"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

// Engine holds Oracle's V1 rules by rule type and the positions their advice uses.
var Engine = newEngine()

func newEngine() *v1review.Engine[ast.Node] {
	e := v1review.NewEngine(v1review.EngineOptions[ast.Node]{Mode: v1review.PosFindingOrFirstLine})

	maps.Copy(e.Rules, map[string]v1review.Rule[ast.Node]{
		"BUILTIN_PRIOR_BACKUP_CHECK": e.PriorBackup(v1review.PriorBackupConfig[ast.Node]{
			Check: func(in *v1review.Input[ast.Node], facts v1review.PriorBackupFacts) ([]v1review.Finding, error) {
				return PriorBackupCheck(in.Nodes, in.DB(), facts), nil
			},
			Render: func(_ []v1review.Statement[ast.Node], _ []ast.Node, f v1review.Finding) (code.Code, string, *v1review.Position, bool) {
				if f.Code == v1review.PriorBackupUncopyableColumn {
					return code.BuiltinPriorBackupCheck, fmt.Sprintf("Prior backup cannot copy table %q.%q: column(s) %s use the LONG/LONG RAW type, which CREATE TABLE AS SELECT does not support (ORA-00997). Disable prior backup for this issue or migrate the column type", f.Schema, f.Table, f.Value), nil, true
				}
				return 0, "", nil, false
			},
		}),
		"COLUMN_ADD_NOT_NULL_REQUIRE_DEFAULT": e.SimpleStmt(ColumnAddNotNullRequireDefault, code.NotNullColumnWithNoDefault,
			e.FmtName("Adding not null column %q requires default.")),
		"COLUMN_COMMENT": e.ColumnComment(
			func(in *v1review.Input[ast.Node], required bool, maxLength int) []v1review.Finding {
				return ColumnComment(in.Nodes, in.CurrentDatabase, required, maxLength)
			},
			-1, true,
			func(f v1review.Finding) string { return normalizeIdentifierName(f.Table + "." + f.Name) },
		),
		"COLUMN_MAXIMUM_CHARACTER_LENGTH": e.NumberStmt(ColumnMaximumCharacterLength, true, code.CharLengthExceedsLimit,
			e.FmtLimit("The maximum character length is %d.")),
		"COLUMN_MAXIMUM_VARCHAR_LENGTH": e.NumberStmt(ColumnMaximumVarcharLength, true, code.VarcharLengthExceedsLimit,
			e.FmtLimit("The maximum varchar length is %d.")),
		"COLUMN_NO_NULL": e.SimpleBatchDB(ColumnNoNull, code.ColumnCannotNull, "",
			v1review.FmtFindingName("Column %q is nullable, which is not allowed.")),
		"COLUMN_REQUIRED": e.ColumnRequired(v1review.ColumnRequiredConfig[ast.Node]{
			Fn:       ColumnRequired,
			QuoteCol: true,
		}),
		"COLUMN_REQUIRE_DEFAULT": e.SimpleBatchDB(ColumnRequireDefault, code.NoDefault, "",
			v1review.FmtFindingName("Column %q doesn't have default value")),
		"COLUMN_TYPE_DISALLOW_LIST": e.StringArrayStmt(ColumnTypeDisallowList, "string_array_payload is required for column type disallow list rule", code.DisabledColumnType, "", func(_ v1review.Statement[ast.Node], f v1review.Finding) string {
			return fmt.Sprintf("Disallow column type %s but column \"%s\" is", f.Value, f.Name)
		}),
		"INDEX_KEY_NUMBER_LIMIT": e.NumberStmt(IndexKeyNumberLimit, true, code.IndexKeyNumberExceedsLimit,
			e.FmtLimit("Index key number should be less than or equal to %d")),
		"STATEMENT_INSERT_MUST_SPECIFY_COLUMN": e.SimpleConst(StatementInsertMustSpecifyColumn, code.InsertNotSpecifyColumn,
			"INSERT statement should specify column name."),
		"NAMING_IDENTIFIER_CASE": e.NamingIdentifierCase(NamingIdentifierCase, false),
		"NAMING_IDENTIFIER_NO_KEYWORD": e.SimpleStmt(NamingIdentifierNoKeyword, code.NameIsKeywordIdentifier,
			e.FmtName("Identifier %q is a keyword and should be avoided")),
		"NAMING_TABLE": e.NamingRule(
			NamingTable, code.NamingTableConventionMismatch, "", "table", true,
			v1review.DoubleQuotedName,
		),
		"NAMING_TABLE_NO_KEYWORD": e.SimpleStmt(NamingTableNoKeyword, code.NameIsKeywordIdentifier,
			e.FmtName("Table name %q is a keyword identifier and should be avoided.")),
		"STATEMENT_SELECT_NO_SELECT_ALL": e.SimpleConst(StatementSelectNoSelectAll, code.StatementSelectAll,
			"Avoid using SELECT *."),
		"STATEMENT_DISALLOW_TRUNCATE": e.Stmt(StatementDisallowTruncate,
			func(_ v1review.Statement[ast.Node], f v1review.Finding) (code.Code, string, bool) {
				switch f.Code {
				case v1review.Truncate:
					return code.StatementDisallowTruncate, fmt.Sprintf(
						`TRUNCATE TABLE %q is not allowed: it issues an implicit COMMIT and cannot be rolled back. Any prior uncommitted work in the same transaction is also committed. Prior-backup treats this as DDL and does not produce row-level snapshots.`,
						f.Table,
					), true
				case v1review.TruncatePartition:
					return code.StatementDisallowTruncate, fmt.Sprintf(
						`ALTER TABLE %q TRUNCATE %s %q is not allowed: partition truncate shares the implicit-commit gap of TRUNCATE TABLE on Oracle. Prior-backup treats this as DDL and does not produce row-level snapshots.`,
						f.Table, f.Value, f.Name,
					), true
				default:
					return 0, "", false
				}
			},
		),
		"STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS": e.WhereDisallowFuncAndCalc(func(in *v1review.Input[ast.Node]) func([]ast.Node) []v1review.Finding {
			// Oracle sync stores only the connected owner's objects, under the anonymous schema "".
			schema := in.DB()
			currentDB := in.CurrentDatabase
			return func(nodes []ast.Node) []v1review.Finding {
				return StatementWhereDisallowFunctionsAndCalculations(nodes, schema, "", currentDB)
			}
		}, true),
		"TABLE_COMMENT": e.TableComment(
			func(in *v1review.Input[ast.Node], cfg *v1review.TableCommentConfig) []v1review.Finding {
				return TableComment(in.Nodes, in.CurrentDatabase, cfg)
			},
			func(f v1review.Finding) string { return normalizeIdentifierName(f.Name) },
		),
		"TABLE_NO_FOREIGN_KEY": e.SimpleBatchDB(TableNoForeignKey, code.TableHasFK, v1review.TableForeignKey,
			func(f v1review.Finding) string {
				return fmt.Sprintf("Foreign key is not allowed in the table %s.", normalizeIdentifierName(f.Name))
			}),
		"TABLE_REQUIRE_PK": e.SimpleBatchDB(TableRequirePK, code.TableNoPK, v1review.TablePrimaryKeyMissing,
			func(f v1review.Finding) string {
				return fmt.Sprintf("Table %s requires PRIMARY KEY.", normalizeIdentifierName(f.Name))
			}),
		"STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE": e.SimpleConst(StatementWhereNoLeadingWildcardLike, code.StatementLeadingWildcardLike,
			"Avoid using leading wildcard LIKE."),
		"STATEMENT_WHERE_REQUIRE_SELECT": e.SimpleConst(StatementWhereRequireSelect, code.StatementNoWhere,
			"WHERE clause is required for SELECT statement."),
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE": e.SimpleStmt(StatementWhereRequireUpdateDelete, code.StatementNoWhere,
			e.FmtName("WHERE clause is required for %s statement.")),
	})
	addLive(e)
	return e
}

// normalizeIdentifierName normalizes the identifier name to the format of "schema"."table"."column".
func normalizeIdentifierName(name string) string {
	list := strings.Split(name, ".")
	result := make([]string, len(list))
	for i, item := range list {
		result[i] = fmt.Sprintf("%q", item)
	}
	return strings.Join(result, ".")
}
