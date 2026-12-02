package v1review

import (
	"fmt"
	"maps"

	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

// Engine holds Snowflake's V1 rules by rule type and the positions their advice uses.
var Engine = newEngine()

func newEngine() *v1review.Engine[ast.Node] {
	e := v1review.NewEngine(v1review.EngineOptions[ast.Node]{Mode: v1review.PosFindingOrFirstLine})

	compat := func(c code.Code, obj string, warning bool) v1review.CompatEntry {
		return v1review.CompatEntry{Code: c, Format: "Drop " + obj + " %s may cause incompatibility with the existing data and code", Warning: warning}
	}
	compatEntries := map[v1review.Code]v1review.CompatEntry{
		v1review.IncompatibleDropTable:            compat(code.CompatibilityDropTable, "table", false),
		v1review.IncompatibleDropMaybeNewTable:    compat(code.CompatibilityDropTable, "table", true),
		v1review.IncompatibleDropSchema:           compat(code.CompatibilityDropSchema, "schema", false),
		v1review.IncompatibleDropMaybeNewSchema:   compat(code.CompatibilityDropSchema, "schema", true),
		v1review.IncompatibleDropDatabase:         compat(code.CompatibilityDropDatabase, "database", false),
		v1review.IncompatibleDropMaybeNewDatabase: compat(code.CompatibilityDropDatabase, "database", true),
		v1review.IncompatibleDropColumn:           compat(code.CompatibilityDropColumn, "column", false),
	}

	maps.Copy(e.Rules, map[string]v1review.Rule[ast.Node]{
		"COLUMN_MAXIMUM_VARCHAR_LENGTH": e.NumberStmt(ColumnMaximumVarcharLength, true, code.VarcharLengthExceedsLimit,
			e.FmtLimit("The maximum varchar length is %d.")),
		"COLUMN_NO_NULL": e.SimpleStmt(ColumnNoNull, code.ColumnCannotNull,
			e.FmtName("Column %s is nullable, which is not allowed.")),
		"COLUMN_REQUIRED": e.StringArrayStmt(ColumnRequired, "string_array_payload is required for column required rule", code.NoRequiredColumn, "",
			e.FmtTableCol("Table %s missing required column %q")),
		"SCHEMA_BACKWARD_COMPATIBILITY": e.BackwardCompatibility(
			func(in *v1review.Input[ast.Node]) []v1review.Finding {
				return SchemaBackwardCompatibility(in.Nodes, in.CurrentDatabase)
			},
			compatEntries,
			func(_ v1review.Statement[ast.Node], f v1review.Finding, format string) string {
				return fmt.Sprintf(format, f.Name)
			},
		),
		"NAMING_IDENTIFIER_CASE": e.NamingIdentifierCase(NamingIdentifierCase, true),
		"NAMING_IDENTIFIER_NO_KEYWORD": e.SimpleStmt(NamingIdentifierNoKeyword, code.NameIsKeywordIdentifier,
			e.FmtName("Identifier %s is a keyword and should be avoided")),
		"NAMING_TABLE": e.NamingRule(
			NamingTable, code.NamingTableConventionMismatch, "", "table", true,
			v1review.DoubleQuotedName,
		),
		"NAMING_TABLE_NO_KEYWORD": e.SimpleStmt(NamingTableNoKeyword, code.NameIsKeywordIdentifier,
			e.FmtName("Table name %q is a keyword identifier and should be avoided."), e.PosNil),
		"STATEMENT_SELECT_NO_SELECT_ALL": e.SimpleConst(StatementSelectNoSelectAll, code.StatementSelectAll,
			"Avoid using SELECT *."),
		"TABLE_DROP_NAMING_CONVENTION": e.NamingRule(
			TableDropNaming, code.TableDropNamingConventionMismatch, "naming_payload is required for table drop naming convention rule", "drop table", false,
			func(f v1review.Finding) string { return fmt.Sprintf("%q", f.Name) },
		),
		"TABLE_NO_FOREIGN_KEY": e.SimpleBatchNodes(TableNoForeignKey, code.TableHasFK, v1review.TableForeignKey,
			v1review.FmtFindingName("FOREIGN KEY is not allowed in the table %s.")),
		"TABLE_REQUIRE_PK": e.SimpleBatchNodes(TableRequirePK, code.TableNoPK, v1review.TablePrimaryKeyMissing,
			v1review.FmtFindingName("Table %s requires PRIMARY KEY.")),
		"STATEMENT_WHERE_REQUIRE_SELECT": e.Stmt(StatementWhereRequireSelect,
			func(_ v1review.Statement[ast.Node], _ v1review.Finding) (code.Code, string, bool) {
				return code.StatementNoWhere, "WHERE clause is required for SELECT statement.", true
			},
		),
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE": e.SimpleStmt(StatementWhereRequireUpdateDelete, code.StatementNoWhere,
			e.FmtName("WHERE clause is required for %s statement.")),
	})
	return e
}
