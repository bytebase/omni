package v1review

import (
	"maps"
	"slices"
	"testing"

	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

func TestEngineRules(t *testing.T) {
	want := []string{
		"BUILTIN_PRIOR_BACKUP_CHECK",
		"COLUMN_MAXIMUM_VARCHAR_LENGTH",
		"COLUMN_NO_NULL",
		"COLUMN_REQUIRED",
		"COLUMN_TYPE_DISALLOW_LIST",
		"INDEX_NOT_REDUNDANT",
		"NAMING_IDENTIFIER_NO_KEYWORD",
		"NAMING_TABLE",
		"NAMING_TABLE_NO_KEYWORD",
		"SCHEMA_BACKWARD_COMPATIBILITY",
		"STATEMENT_DISALLOW_CROSS_DB_QUERIES",
		"STATEMENT_DISALLOW_TRUNCATE",
		"STATEMENT_SELECT_NO_SELECT_ALL",
		"STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS",
		"STATEMENT_WHERE_REQUIRE_SELECT",
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE",
		"SYSTEM_FUNCTION_DISALLOW_CREATE",
		"SYSTEM_PROCEDURE_DISALLOW_CREATE",
		"TABLE_DISALLOW_DDL",
		"TABLE_DISALLOW_DML",
		"TABLE_DROP_NAMING_CONVENTION",
		"TABLE_NO_FOREIGN_KEY",
		"TABLE_REQUIRE_PK",
	}
	if got := slices.Sorted(maps.Keys(Engine.Rules())); !slices.Equal(got, want) {
		t.Errorf("rules = %q, want %q", got, want)
	}

	sql := "DROP TABLE t;"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	nodes := []ast.Node(list.Items)
	in := &v1review.Input[ast.Node]{Nodes: nodes, Request: v1review.Request{Type: "SCHEMA_BACKWARD_COMPATIBILITY", Payload: v1review.Payload{}, CurrentDatabase: "db"}}
	for _, node := range nodes {
		in.Statements = append(in.Statements, v1review.Statement[ast.Node]{Node: node, Text: sql, BaseLine: 2, Start: &v1review.Position{Line: 3, Column: 1}})
	}
	got, err := Engine.Rules()["SCHEMA_BACKWARD_COMPATIBILITY"](in)
	if err != nil {
		t.Fatal(err)
	}
	wantAdvice := []v1review.Advice{{Code: code.CompatibilityDropSchema, Content: "Drop table db.dbo.t may cause incompatibility with the existing data and code", Start: &v1review.Position{Line: 3}}}
	if !slices.EqualFunc(got, wantAdvice, sameAdvice) {
		t.Errorf("advice = %+v, want %+v", got, wantAdvice)
	}
}

func sameAdvice(a, b v1review.Advice) bool {
	return a.Code == b.Code && a.Title == b.Title && a.Content == b.Content && a.Warning == b.Warning &&
		(a.Start == nil) == (b.Start == nil) && (a.Start == nil || *a.Start == *b.Start)
}
