package v1review

import (
	"maps"
	"slices"
	"testing"

	"github.com/bytebase/omni/oracle/ast"
	"github.com/bytebase/omni/oracle/parser"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

func TestEngineRules(t *testing.T) {
	want := []string{
		"BUILTIN_PRIOR_BACKUP_CHECK",
		"COLUMN_ADD_NOT_NULL_REQUIRE_DEFAULT",
		"COLUMN_COMMENT",
		"COLUMN_MAXIMUM_CHARACTER_LENGTH",
		"COLUMN_MAXIMUM_VARCHAR_LENGTH",
		"COLUMN_NO_NULL",
		"COLUMN_REQUIRED",
		"COLUMN_REQUIRE_DEFAULT",
		"COLUMN_TYPE_DISALLOW_LIST",
		"INDEX_KEY_NUMBER_LIMIT",
		"NAMING_IDENTIFIER_CASE",
		"NAMING_IDENTIFIER_NO_KEYWORD",
		"NAMING_TABLE",
		"NAMING_TABLE_NO_KEYWORD",
		"STATEMENT_DISALLOW_TRUNCATE",
		"STATEMENT_INSERT_MUST_SPECIFY_COLUMN",
		"STATEMENT_SELECT_NO_SELECT_ALL",
		"STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS",
		"STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE",
		"STATEMENT_WHERE_REQUIRE_SELECT",
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE",
		"TABLE_COMMENT",
		"TABLE_NO_FOREIGN_KEY",
		"TABLE_REQUIRE_PK",
	}
	if got := slices.Sorted(maps.Keys(Engine.Rules())); !slices.Equal(got, want) {
		t.Errorf("rules = %q, want %q", got, want)
	}

	sql := "SELECT * FROM t"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	nodes := []ast.Node(list.Items)
	in := &v1review.Input[ast.Node]{Nodes: nodes, Request: v1review.Request{Type: "STATEMENT_WHERE_REQUIRE_SELECT", Payload: v1review.Payload{}, CurrentDatabase: "db"}}
	for _, node := range nodes {
		in.Statements = append(in.Statements, v1review.Statement[ast.Node]{Node: node, Text: sql, BaseLine: 2, Start: &v1review.Position{Line: 3, Column: 1}})
	}
	got, err := Engine.Rules()["STATEMENT_WHERE_REQUIRE_SELECT"](in)
	if err != nil {
		t.Fatal(err)
	}
	wantAdvice := []v1review.Advice{{Code: code.StatementNoWhere, Content: "WHERE clause is required for SELECT statement.", Start: &v1review.Position{Line: 3}}}
	if !slices.EqualFunc(got, wantAdvice, sameAdvice) {
		t.Errorf("advice = %+v, want %+v", got, wantAdvice)
	}
}

func sameAdvice(a, b v1review.Advice) bool {
	return a.Code == b.Code && a.Title == b.Title && a.Content == b.Content && a.Warning == b.Warning &&
		(a.Start == nil) == (b.Start == nil) && (a.Start == nil || *a.Start == *b.Start)
}
