package v1review

import (
	"maps"
	"slices"
	"testing"

	"github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/parser"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

func TestEngineRules(t *testing.T) {
	want := []string{
		"BUILTIN_PRIOR_BACKUP_CHECK",
		"COLUMN_AUTO_INCREMENT_INITIAL_VALUE",
		"COLUMN_AUTO_INCREMENT_MUST_INTEGER",
		"COLUMN_AUTO_INCREMENT_MUST_UNSIGNED",
		"COLUMN_COMMENT",
		"COLUMN_CURRENT_TIME_COUNT_LIMIT",
		"COLUMN_DISALLOW_CHANGE",
		"COLUMN_DISALLOW_CHANGE_TYPE",
		"COLUMN_DISALLOW_CHANGING_ORDER",
		"COLUMN_DISALLOW_DROP_IN_INDEX",
		"COLUMN_DISALLOW_SET_CHARSET",
		"COLUMN_MAXIMUM_CHARACTER_LENGTH",
		"COLUMN_MAXIMUM_VARCHAR_LENGTH",
		"COLUMN_NO_NULL",
		"COLUMN_REQUIRED",
		"COLUMN_REQUIRE_CHARSET",
		"COLUMN_REQUIRE_COLLATION",
		"COLUMN_REQUIRE_DEFAULT",
		"COLUMN_SET_DEFAULT_FOR_NOT_NULL",
		"COLUMN_TYPE_DISALLOW_LIST",
		"DATABASE_DROP_EMPTY_DATABASE",
		"ENGINE_MYSQL_USE_INNODB",
		"INDEX_KEY_NUMBER_LIMIT",
		"INDEX_NO_DUPLICATE_COLUMN",
		"INDEX_PK_TYPE_LIMIT",
		"INDEX_PRIMARY_KEY_TYPE_ALLOWLIST",
		"INDEX_TOTAL_NUMBER_LIMIT",
		"INDEX_TYPE_ALLOW_LIST",
		"INDEX_TYPE_NO_BLOB",
		"NAMING_COLUMN",
		"NAMING_COLUMN_AUTO_INCREMENT",
		"NAMING_IDENTIFIER_NO_KEYWORD",
		"NAMING_INDEX_FK",
		"NAMING_INDEX_IDX",
		"NAMING_INDEX_UK",
		"NAMING_TABLE",
		"SCHEMA_BACKWARD_COMPATIBILITY",
		"STATEMENT_DISALLOW_COMMIT",
		"STATEMENT_DISALLOW_LIMIT",
		"STATEMENT_DISALLOW_ORDER_BY",
		"STATEMENT_DISALLOW_TRUNCATE",
		"STATEMENT_INSERT_DISALLOW_ORDER_BY_RAND",
		"STATEMENT_INSERT_MUST_SPECIFY_COLUMN",
		"STATEMENT_MAXIMUM_STATEMENTS_IN_TRANSACTION",
		"STATEMENT_MAX_EXECUTION_TIME",
		"STATEMENT_MERGE_ALTER_TABLE",
		"STATEMENT_REQUIRE_ALGORITHM_OPTION",
		"STATEMENT_REQUIRE_LOCK_OPTION",
		"STATEMENT_SELECT_NO_SELECT_ALL",
		"STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS",
		"STATEMENT_WHERE_MAXIMUM_LOGICAL_OPERATOR_COUNT",
		"STATEMENT_WHERE_NO_EQUAL_NULL",
		"STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE",
		"STATEMENT_WHERE_REQUIRE_SELECT",
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE",
		"SYSTEM_CHARSET_ALLOWLIST",
		"SYSTEM_COLLATION_ALLOWLIST",
		"SYSTEM_EVENT_DISALLOW_CREATE",
		"SYSTEM_FUNCTION_DISALLOWED_LIST",
		"SYSTEM_FUNCTION_DISALLOW_CREATE",
		"SYSTEM_PROCEDURE_DISALLOW_CREATE",
		"SYSTEM_VIEW_DISALLOW_CREATE",
		"TABLE_COMMENT",
		"TABLE_DISALLOW_DDL",
		"TABLE_DISALLOW_DML",
		"TABLE_DISALLOW_PARTITION",
		"TABLE_DISALLOW_SET_CHARSET",
		"TABLE_DISALLOW_TRIGGER",
		"TABLE_DROP_NAMING_CONVENTION",
		"TABLE_LIMIT_SIZE",
		"TABLE_NO_DUPLICATE_INDEX",
		"TABLE_NO_FOREIGN_KEY",
		"TABLE_REQUIRE_CHARSET",
		"TABLE_REQUIRE_COLLATION",
		"TABLE_REQUIRE_PK",
		"TABLE_TEXT_FIELDS_TOTAL_LENGTH",
	}
	if got := slices.Sorted(maps.Keys(Engine.Rules())); !slices.Equal(got, want) {
		t.Errorf("rules = %q, want %q", got, want)
	}

	sql := "\nSELECT * FROM t;"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	nodes := []ast.Node(list.Items)
	in := &v1review.Input[ast.Node]{Nodes: nodes, Request: v1review.Request{Type: "STATEMENT_SELECT_NO_SELECT_ALL", Payload: v1review.Payload{}, CurrentDatabase: "db"}}
	for _, node := range nodes {
		in.Statements = append(in.Statements, v1review.Statement[ast.Node]{Node: node, Text: sql, BaseLine: 2, Start: &v1review.Position{Line: 3, Column: 1}})
	}
	got, err := Engine.Rules()["STATEMENT_SELECT_NO_SELECT_ALL"](in)
	if err != nil {
		t.Fatal(err)
	}
	wantAdvice := []v1review.Advice{{Code: code.StatementSelectAll, Content: "\"SELECT * FROM t;\" uses SELECT all", Start: &v1review.Position{Line: 4}}}
	if !slices.EqualFunc(got, wantAdvice, sameAdvice) {
		t.Errorf("advice = %+v, want %+v", got, wantAdvice)
	}
}

func sameAdvice(a, b v1review.Advice) bool {
	return a.Code == b.Code && a.Title == b.Title && a.Content == b.Content && a.Warning == b.Warning &&
		(a.Start == nil) == (b.Start == nil) && (a.Start == nil || *a.Start == *b.Start)
}
