package v1review

import (
	"fmt"
	"maps"
	"strings"

	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

// Engine holds SQL Server's V1 rules by rule type and the positions their advice uses.
var Engine = newEngine()

func newEngine() *v1review.Engine[ast.Node] {
	e := v1review.NewEngine(v1review.EngineOptions[ast.Node]{Mode: v1review.PosFindingStart})

	compat := func(c code.Code, prefix string) v1review.CompatEntry {
		return v1review.CompatEntry{Code: c, Format: prefix + " may cause incompatibility with the existing data and code"}
	}
	compatEntries := map[v1review.Code]v1review.CompatEntry{
		v1review.IncompatibleDropTable:            compat(code.CompatibilityDropSchema, "Drop table %s"),
		v1review.IncompatibleDropSchema:           compat(code.CompatibilityDropSchema, "Drop schema %s"),
		v1review.IncompatibleDropDatabase:         compat(code.CompatibilityDropSchema, "Drop database %s"),
		v1review.IncompatibleDropColumn:           compat(code.CompatibilityDropSchema, "Drop column %s"),
		v1review.IncompatibleAlterColumn:          compat(code.CompatibilityAlterColumn, "Alter COLUMN %s"),
		v1review.IncompatibleAddForeignKeyNoCheck: compat(code.CompatibilityAddForeignKey, "Add FOREIGN KEY WITH NO CHECK"),
		v1review.IncompatibleAddCheckNoCheck:      compat(code.CompatibilityAddForeignKey, "Add CHECK WITH NO CHECK"),
		v1review.IncompatibleAddPrimaryKey:        compat(code.CompatibilityAddPrimaryKey, "Add PRIMARY KEY"),
		v1review.IncompatibleAddUniqueKey:         compat(code.CompatibilityAddUniqueKey, "Add UNIQUE KEY"),
		v1review.IncompatibleAddCheck:             compat(code.CompatibilityAddCheck, "Add CHECK"),
		v1review.IncompatibleAddForeignKey:        compat(code.CompatibilityAddForeignKey, "Add FOREIGN KEY"),
		v1review.IncompatibleRenameTable:          {Code: code.CompatibilityRenameTable, Format: "sp_rename may cause incompatibility with the existing data and code, and break scripts and stored procedures."},
	}

	line1 := &v1review.Position{Line: 1}
	maps.Copy(e.Rules, map[string]v1review.Rule[ast.Node]{
		"BUILTIN_PRIOR_BACKUP_CHECK": e.PriorBackup(v1review.PriorBackupConfig[ast.Node]{
			DefaultPos: line1,
			Check: func(in *v1review.Input[ast.Node], facts v1review.PriorBackupFacts) ([]v1review.Finding, error) {
				return PriorBackupCheck(in.Nodes, in.DB(), facts), nil
			},
			Render: func(_ []v1review.Statement[ast.Node], _ []ast.Node, f v1review.Finding) (code.Code, string, *v1review.Position, bool) {
				switch f.Code {
				case v1review.PriorBackupScriptTooLarge:
					return code.BuiltinPriorBackupCheck, fmt.Sprintf("The size of statements in the sheet exceeds the limit of %s", f.Value), line1, true
				case v1review.PriorBackupMixedDMLOnTable:
					return code.BuiltinPriorBackupCheck, fmt.Sprintf("The statement type is not the same for all statements on the same table %q", f.Table), line1, true
				default:
					return 0, "", nil, false
				}
			},
		}),
		"COLUMN_MAXIMUM_VARCHAR_LENGTH": e.NumberStmt(ColumnMaximumVarcharLength, true, code.VarcharLengthExceedsLimit,
			e.FmtLimit("The maximum varchar length is %d.")),
		"COLUMN_NO_NULL": e.SimpleStmt(ColumnNoNull, code.ColumnCannotNull,
			e.FmtName("Column [%s] is nullable, which is not allowed.")),
		"COLUMN_REQUIRED": e.StringArrayStmt(ColumnRequired, "string_array_payload is required for column required rule", code.NoRequiredColumn, "",
			e.FmtTableCol("Table %s missing required column %q")),
		"COLUMN_TYPE_DISALLOW_LIST": e.StringArrayStmt(ColumnTypeDisallowList, "string_array_payload is required for column type disallow list rule", code.DisabledColumnType, "", func(_ v1review.Statement[ast.Node], f v1review.Finding) string {
			return "Column type " + f.Value + " is disallowed"
		}),
		"SYSTEM_FUNCTION_DISALLOW_CREATE": e.SimpleConst(SystemFunctionDisallowCreate, code.DisallowCreateFunction,
			"Creating or altering functions is prohibited"),
		"INDEX_NOT_REDUNDANT": e.SimpleBatch(
			func(in *v1review.Input[ast.Node]) []v1review.Finding {
				return IndexNotRedundant(in.Nodes, v1review.Schema{Metadata: in.DBSchema}, in.CurrentDatabase)
			},
			code.RedundantIndex, "",
			func(f v1review.Finding) string {
				return fmt.Sprintf("Redundant indexes with the same prefix ('%s' and '%s') in '%s.%s' is not allowed", f.Other, f.Name, f.Schema, f.Table)
			},
		),
		"SCHEMA_BACKWARD_COMPATIBILITY": e.BackwardCompatibility(
			func(in *v1review.Input[ast.Node]) []v1review.Finding {
				return SchemaBackwardCompatibility(in.Nodes, in.CurrentDatabase)
			},
			compatEntries,
			func(_ v1review.Statement[ast.Node], f v1review.Finding, format string) string {
				if strings.Contains(format, "%s") {
					return fmt.Sprintf(format, f.Name)
				}
				return format
			},
		),
		"NAMING_IDENTIFIER_NO_KEYWORD": e.SimpleStmt(NamingIdentifierNoKeyword, code.NameIsKeywordIdentifier,
			e.FmtName("Identifier [%s] is a keyword identifier and should be avoided."), e.PosSearchOrStart),
		"NAMING_TABLE": e.NamingRule(
			NamingTable, code.NamingTableConventionMismatch, "", "table", true,
			func(f v1review.Finding) string { return f.Name },
		),
		"NAMING_TABLE_NO_KEYWORD": e.SimpleStmt(NamingTableNoKeyword, code.NameIsKeywordIdentifier,
			e.FmtName("Table name [%s] is a reserved keyword and should be avoided.")),
		"SYSTEM_PROCEDURE_DISALLOW_CREATE": e.SimpleConst(SystemProcedureDisallowCreate, code.DisallowCreateProcedure,
			"Creating or altering procedures is prohibited"),
		"STATEMENT_SELECT_NO_SELECT_ALL": e.SimpleConst(StatementSelectNoSelectAll, code.StatementSelectAll,
			"Avoid using SELECT *."),
		"STATEMENT_DISALLOW_CROSS_DB_QUERIES": e.SimpleBatchDB(StatementDisallowCrossDBQueries, code.StatementDisallowCrossDBQueries, "",
			func(f v1review.Finding) string {
				return fmt.Sprintf("Cross database queries (target databse: '%s', current database: '%s') are prohibited", f.Name, f.Value)
			}),
		"STATEMENT_DISALLOW_TRUNCATE": e.SimpleStmt(StatementDisallowTruncate, code.StatementDisallowTruncate, func(_ v1review.Statement[ast.Node], f v1review.Finding) string {
			return fmt.Sprintf(
				`TRUNCATE TABLE %q is not allowed: TRUNCATE is minimally logged, bypasses DELETE triggers, and requires ALTER TABLE permission. Prior-backup treats this as DDL and does not produce row-level snapshots.`,
				f.Table,
			)
		}),
		"STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS": e.WhereDisallowFuncAndCalc(func(in *v1review.Input[ast.Node]) func([]ast.Node) []v1review.Finding {
			schema := in.DB()
			return func(nodes []ast.Node) []v1review.Finding {
				return StatementWhereDisallowFunctionsAndCalculations(nodes, schema)
			}
		}, false),
		"STATEMENT_WHERE_REQUIRE_SELECT": e.SimpleConst(StatementWhereRequireSelect, code.StatementNoWhere,
			"WHERE clause is required for SELETE statement."),
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE": e.SimpleStmt(StatementWhereRequireUpdateDelete, code.StatementNoWhere,
			e.FmtName("WHERE clause is required for %s statement.")),
		"TABLE_DISALLOW_DDL": e.StringArrayStmt(TableDisallowDDL, "string_array_payload is required for table disallow DDL rule", code.TableDisallowDDL, v1review.TableDisallowed,
			e.FmtName("DDL is disallowed on table %s.")),
		"TABLE_DISALLOW_DML": e.StringArrayStmt(TableDisallowDML, "string_array_payload is required for table disallow DML rule", code.TableDisallowDML, v1review.TableDisallowed,
			e.FmtName("DML is disallowed on table %s.")),
		"TABLE_DROP_NAMING_CONVENTION": e.NamingRule(
			TableDropNaming, code.TableDropNamingConventionMismatch, "naming_payload is required for table drop naming convention rule", "drop table", false,
			func(f v1review.Finding) string { return fmt.Sprintf("[%s]", f.Name) },
		),
		"TABLE_NO_FOREIGN_KEY": e.SimpleBatchNodes(TableNoForeignKey, code.TableHasFK, v1review.TableForeignKey,
			v1review.FmtFindingName("FOREIGN KEY is not allowed in the table %s.")),
		"TABLE_REQUIRE_PK": e.SimpleBatchNodes(TableRequirePK, code.TableNoPK, v1review.TablePrimaryKeyMissing,
			v1review.FmtFindingName("Table %s requires PRIMARY KEY.")),
	})
	return e
}
