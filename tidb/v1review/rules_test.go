package v1review

import (
	"maps"
	"slices"
	"testing"

	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/parser"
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
		"COLUMN_NO_NULL",
		"COLUMN_REQUIRED",
		"COLUMN_REQUIRE_DEFAULT",
		"COLUMN_SET_DEFAULT_FOR_NOT_NULL",
		"COLUMN_TYPE_DISALLOW_LIST",
		"DATABASE_DROP_EMPTY_DATABASE",
		"INDEX_KEY_NUMBER_LIMIT",
		"INDEX_NO_DUPLICATE_COLUMN",
		"INDEX_PK_TYPE_LIMIT",
		"INDEX_PRIMARY_KEY_TYPE_ALLOWLIST",
		"INDEX_TOTAL_NUMBER_LIMIT",
		"INDEX_TYPE_NO_BLOB",
		"NAMING_COLUMN",
		"NAMING_COLUMN_AUTO_INCREMENT",
		"NAMING_INDEX_FK",
		"NAMING_INDEX_IDX",
		"NAMING_INDEX_UK",
		"NAMING_TABLE",
		"SCHEMA_BACKWARD_COMPATIBILITY",
		"STATEMENT_DISALLOW_COMMIT",
		"STATEMENT_DISALLOW_LIMIT",
		"STATEMENT_DISALLOW_ORDER_BY",
		"STATEMENT_INSERT_DISALLOW_ORDER_BY_RAND",
		"STATEMENT_INSERT_MUST_SPECIFY_COLUMN",
		"STATEMENT_MERGE_ALTER_TABLE",
		"STATEMENT_SELECT_NO_SELECT_ALL",
		"STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE",
		"STATEMENT_WHERE_REQUIRE_SELECT",
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE",
		"SYSTEM_CHARSET_ALLOWLIST",
		"SYSTEM_COLLATION_ALLOWLIST",
		"TABLE_COMMENT",
		"TABLE_DISALLOW_PARTITION",
		"TABLE_DROP_NAMING_CONVENTION",
		"TABLE_NO_FOREIGN_KEY",
		"TABLE_REQUIRE_PK",
	}
	if got := slices.Sorted(maps.Keys(Engine.Rules())); !slices.Equal(got, want) {
		t.Errorf("rules = %q, want %q", got, want)
	}

	sql := "CREATE TABLE t (\n  a CHAR(30)\n);"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	nodes := []ast.Node(list.Items)
	in := &v1review.Input[ast.Node]{Nodes: nodes, Request: v1review.Request{Type: "COLUMN_MAXIMUM_CHARACTER_LENGTH", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 20}}, CurrentDatabase: "db"}}
	for _, node := range nodes {
		in.Statements = append(in.Statements, v1review.Statement[ast.Node]{Node: node, Text: sql, BaseLine: 2, Start: &v1review.Position{Line: 3, Column: 1}})
	}
	got, err := Engine.Rules()["COLUMN_MAXIMUM_CHARACTER_LENGTH"](in)
	if err != nil {
		t.Fatal(err)
	}
	wantAdvice := []v1review.Advice{{Code: code.CharLengthExceedsLimit, Content: "The length of the CHAR column `a` is 30, bigger than 20, please use VARCHAR instead", Start: &v1review.Position{Line: 4}}}
	if !slices.EqualFunc(got, wantAdvice, sameAdvice) {
		t.Errorf("advice = %+v, want %+v", got, wantAdvice)
	}
}

func sameAdvice(a, b v1review.Advice) bool {
	return a.Code == b.Code && a.Title == b.Title && a.Content == b.Content && a.Warning == b.Warning &&
		(a.Start == nil) == (b.Start == nil) && (a.Start == nil || *a.Start == *b.Start)
}
