package v1review

import (
	"maps"
	"slices"
	"testing"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/parser"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

func TestEngineRules(t *testing.T) {
	want := []string{
		"BUILTIN_PRIOR_BACKUP_CHECK",
		"COLUMN_COMMENT",
		"COLUMN_DEFAULT_DISALLOW_VOLATILE",
		"COLUMN_DISALLOW_CHANGE_TYPE",
		"COLUMN_MAXIMUM_CHARACTER_LENGTH",
		"COLUMN_NO_NULL",
		"COLUMN_REQUIRED",
		"COLUMN_REQUIRE_DEFAULT",
		"COLUMN_TYPE_DISALLOW_LIST",
		"INDEX_CREATE_CONCURRENTLY",
		"INDEX_KEY_NUMBER_LIMIT",
		"INDEX_NO_DUPLICATE_COLUMN",
		"INDEX_PRIMARY_KEY_TYPE_ALLOWLIST",
		"INDEX_TOTAL_NUMBER_LIMIT",
		"NAMING_COLUMN",
		"NAMING_FULLY_QUALIFIED",
		"NAMING_INDEX_FK",
		"NAMING_INDEX_IDX",
		"NAMING_INDEX_PK",
		"NAMING_INDEX_UK",
		"NAMING_TABLE",
		"SCHEMA_BACKWARD_COMPATIBILITY",
		"STATEMENT_ADD_CHECK_NOT_VALID",
		"STATEMENT_ADD_FOREIGN_KEY_NOT_VALID",
		"STATEMENT_CHECK_SET_ROLE_VARIABLE",
		"STATEMENT_CREATE_SPECIFY_SCHEMA",
		"STATEMENT_DISALLOW_ADD_COLUMN_WITH_DEFAULT",
		"STATEMENT_DISALLOW_ADD_NOT_NULL",
		"STATEMENT_DISALLOW_COMMIT",
		"STATEMENT_DISALLOW_ON_DEL_CASCADE",
		"STATEMENT_DISALLOW_RM_TBL_CASCADE",
		"STATEMENT_DISALLOW_TRUNCATE",
		"STATEMENT_INSERT_DISALLOW_ORDER_BY_RAND",
		"STATEMENT_INSERT_MUST_SPECIFY_COLUMN",
		"STATEMENT_MERGE_ALTER_TABLE",
		"STATEMENT_NON_TRANSACTIONAL",
		"STATEMENT_SELECT_NO_SELECT_ALL",
		"STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS",
		"STATEMENT_WHERE_NO_LEADING_WILDCARD_LIKE",
		"STATEMENT_WHERE_REQUIRE_SELECT",
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE",
		"SYSTEM_CHARSET_ALLOWLIST",
		"SYSTEM_COLLATION_ALLOWLIST",
		"SYSTEM_COMMENT_LENGTH",
		"TABLE_COMMENT",
		"TABLE_DISALLOW_PARTITION",
		"TABLE_DROP_NAMING_CONVENTION",
		"TABLE_NO_FOREIGN_KEY",
		"TABLE_REQUIRE_PK",
	}
	if got := slices.Sorted(maps.Keys(Engine.Rules())); !slices.Equal(got, want) {
		t.Errorf("rules = %q, want %q", got, want)
	}

	sql := "TRUNCATE t CASCADE;"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	nodes := []ast.Node(list.Items)
	in := &v1review.Input[ast.Node]{Nodes: nodes, Request: v1review.Request{Type: "STATEMENT_DISALLOW_TRUNCATE", Payload: v1review.Payload{}, CurrentDatabase: "db"}}
	for _, node := range nodes {
		in.Statements = append(in.Statements, v1review.Statement[ast.Node]{Node: node, Text: sql, BaseLine: 2, Start: &v1review.Position{Line: 3, Column: 1}})
	}
	got, err := Engine.Rules()["STATEMENT_DISALLOW_TRUNCATE"](in)
	if err != nil {
		t.Fatal(err)
	}
	wantAdvice := []v1review.Advice{{Code: code.StatementDisallowTruncate, Content: `TRUNCATE TABLE "t" is not allowed: TRUNCATE bypasses triggers. Unlike Oracle/MySQL/MSSQL, PG TRUNCATE is transactional and rolls back cleanly. CASCADE will wipe dependent tables.`, Start: &v1review.Position{Line: 3}}}
	if !slices.EqualFunc(got, wantAdvice, sameAdvice) {
		t.Errorf("advice = %+v, want %+v", got, wantAdvice)
	}
}

func sameAdvice(a, b v1review.Advice) bool {
	return a.Code == b.Code && a.Title == b.Title && a.Content == b.Content && a.Warning == b.Warning &&
		(a.Start == nil) == (b.Start == nil) && (a.Start == nil || *a.Start == *b.Start)
}

func TestWhereDisallowFunctionsResolvesSessionUserSearchPath(t *testing.T) {
	sql := "SELECT * FROM tech_book WHERE UPPER(name) = 'X';"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	nodes := []ast.Node(list.Items)
	table := &metadata.TableMetadata{
		Name:    "tech_book",
		Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer"}, {Name: "name", Type: "text"}},
		Indexes: []*metadata.IndexMetadata{{Name: "tech_book_name_idx", Expressions: []string{"name"}}},
	}
	for _, tc := range []struct {
		sessionUser string
		want        int
	}{
		{"alice", 1},
		{"", 0},
		{"bob", 0},
	} {
		in := &v1review.Input[ast.Node]{Nodes: nodes, Request: v1review.Request{
			Type: "STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS",
			DBSchema: &metadata.DatabaseSchemaMetadata{Name: "db", SearchPath: `"$user", public`, Schemas: []*metadata.SchemaMetadata{
				{Name: "public"},
				{Name: "alice", Tables: []*metadata.TableMetadata{table}},
			}},
			ObjectCaseSensitive: true,
			SessionUser:         tc.sessionUser,
		}}
		for _, node := range nodes {
			in.Statements = append(in.Statements, v1review.Statement[ast.Node]{Node: node, Text: sql})
		}
		got, err := Engine.Rules()[in.Type](in)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != tc.want {
			t.Errorf("session user %q: advice = %+v, want %d", tc.sessionUser, got, tc.want)
		}
	}
}
