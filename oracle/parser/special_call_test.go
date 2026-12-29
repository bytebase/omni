package parser

import (
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/oracle/ast"
)

// callArguments returns the text of each argument of the outermost call of a
// function name in sql, and of its Returning type.
func callArguments(t *testing.T, sql, name string) (arguments []string, returning string) {
	t.Helper()
	text := func(node ast.Node) string {
		loc := ast.NodeLoc(node)
		return sql[loc.Start:loc.End]
	}
	found := false
	ast.Inspect(ParseAndCheck(t, sql), func(node ast.Node) bool {
		call, ok := node.(*ast.FuncCallExpr)
		if !ok || found || call.FuncName.Name != name {
			return !found
		}
		found = true
		for _, argument := range call.Args.Items {
			arguments = append(arguments, text(argument))
		}
		if call.Returning != nil {
			returning = text(call.Returning)
		}
		if got := text(call); !strings.HasPrefix(got, name) || !strings.HasSuffix(got, ")") {
			t.Errorf("%s: the call is %q", sql, got)
		}
		return false
	})
	if !found {
		t.Errorf("%s: no call of %s", sql, name)
	}
	return arguments, returning
}

// TestParseSpecialCallArguments holds every expression Oracle 23.26.3 reads in
// the calls whose syntax is their own to the call's arguments.
func TestParseSpecialCallArguments(t *testing.T) {
	for _, tc := range []struct {
		sql, name string
		arguments []string
		returning string
	}{
		{sql: "SELECT XMLQUERY('1' RETURNING CONTENT) FROM t", name: "XMLQUERY", arguments: []string{"'1'"}},
		{sql: "SELECT XMLQUERY(b PASSING a RETURNING CONTENT NULL ON EMPTY) FROM t", name: "XMLQUERY", arguments: []string{"b", "a"}},
		{sql: `SELECT XMLQUERY('$x' PASSING BY VALUE a AS "x", UPPER(b) AS y, c RETURNING CONTENT) FROM t`, name: "XMLQUERY", arguments: []string{"'$x'", "a", "UPPER(b)", "c"}},
		{sql: "SELECT XMLQUERY('/a' PASSING BY REF (SELECT a FROM u) RETURNING SEQUENCE BY VALUE NULL ON EMPTY) FROM t", name: "XMLQUERY", arguments: []string{"'/a'", "(SELECT a FROM u)"}},
		{sql: "SELECT XMLQUERY('/a' PASSING a RETURNING CONTENT).getclobval() FROM t", name: "XMLQUERY", arguments: []string{"'/a'", "a"}},
		{sql: "SELECT XMLCAST(a AS VARCHAR2(10)) FROM t", name: "XMLCAST", arguments: []string{"a"}, returning: "VARCHAR2(10)"},
		{sql: "SELECT XMLCAST((SELECT a FROM u) AS TIMESTAMP WITH TIME ZONE) FROM t", name: "XMLCAST", arguments: []string{"(SELECT a FROM u)"}, returning: "TIMESTAMP WITH TIME ZONE"},
		{sql: "SELECT XMLCAST(a AS NUMBER DEFAULT 1 ON CONVERSION ERROR) + 1 FROM t", name: "XMLCAST", arguments: []string{"a", "1"}, returning: "NUMBER"},
		{sql: "SELECT JSON_VALUE(a FORMAT JSON, '$.x' RETURNING NUMBER DEFAULT 1 ON ERROR) FROM t", name: "JSON_VALUE", arguments: []string{"a", "'$.x'"}, returning: "NUMBER"},
		{sql: `SELECT JSON_VALUE(a, '$.x' PASSING b + 1 AS "v", (SELECT c FROM u) AS w, d AS value RETURNING NUMBER ERROR ON MISMATCH (TYPE ERROR)) FROM t`, name: "JSON_VALUE", arguments: []string{"a", "'$.x'", "b + 1", "(SELECT c FROM u)", "d"}, returning: "NUMBER"},
		{sql: `SELECT JSON_QUERY(a FORMAT JSON, '$.x' PASSING CASE WHEN b > 1 THEN c END AS "v" WITH CONDITIONAL ARRAY WRAPPER) FROM t`, name: "JSON_QUERY", arguments: []string{"a", "'$.x'", "CASE WHEN b > 1 THEN c END"}},
		{sql: `SELECT a FROM t WHERE JSON_EXISTS(a FORMAT JSON, '$.x?(@ == $v)' PASSING b AS "v" FALSE ON ERROR)`, name: "JSON_EXISTS", arguments: []string{"a", "'$.x?(@ == $v)'", "b"}},
		{sql: "SELECT JSON_MERGEPATCH(a FORMAT JSON, (SELECT b FROM u) RETURNING CLOB PRETTY) FROM t", name: "JSON_MERGEPATCH", arguments: []string{"a", "(SELECT b FROM u)"}, returning: "CLOB"},
		{sql: `SELECT JSON_VALUE(a, '$.x' PASSING b || c AS "v", SYSTIMESTAMP AT TIME ZONE 'UTC' AS "w") FROM t`, name: "JSON_VALUE", arguments: []string{"a", "'$.x'", "b || c", "SYSTIMESTAMP AT TIME ZONE 'UTC'"}},
	} {
		arguments, returning := callArguments(t, tc.sql, tc.name)
		if !slices.Equal(arguments, tc.arguments) || returning != tc.returning {
			t.Errorf("%s: arguments %q returning %q, want %q returning %q", tc.sql, arguments, returning, tc.arguments, tc.returning)
		}
	}
}

// TestParseSpecialCallRejects holds the forms Oracle 23.26.3 refuses, each with
// the error it gives.
func TestParseSpecialCallRejects(t *testing.T) {
	for _, sql := range []string{
		"SELECT XMLQUERY() FROM t",                                                      // ORA-00936
		"SELECT XMLQUERY('/a' PASSING a) FROM t",                                        // ORA-19100
		"SELECT XMLQUERY('$x' PASSING RETURNING CONTENT) FROM t",                        // ORA-19100
		`SELECT XMLQUERY('$x' PASSING a "x" RETURNING CONTENT) FROM t`,                  // ORA-19100
		`SELECT XMLQUERY('$x' PASSING a > 1 AS "x" RETURNING CONTENT) FROM t`,           // ORA-19100
		`SELECT XMLQUERY('$x' PASSING a AS "x", RETURNING CONTENT) FROM t`,              // ORA-19100
		`SELECT XMLQUERY('$x' PASSING BY VALUE a, BY VALUE b RETURNING CONTENT) FROM t`, // ORA-00936
		"SELECT XMLQUERY('$x' PASSING a AS select RETURNING CONTENT) FROM t",            // ORA-00931
		"SELECT XMLQUERY('/a' PASSING BY a RETURNING CONTENT) FROM t",                   // ORA-19103
		"SELECT XMLQUERY('/a' PASSING a RETURNING) FROM t",                              // ORA-19101
		"SELECT XMLQUERY('/a' PASSING a RETURNING CONTENT BY VALUE) FROM t",             // ORA-00907
		"SELECT XMLQUERY('/a' PASSING a RETURNING CONTENT ERROR ON EMPTY) FROM t",       // ORA-00907
		"SELECT XMLCAST() FROM t",                                                       // ORA-00936
		"SELECT XMLCAST(a) FROM t",                                                      // ORA-02000
		"SELECT XMLCAST(a NUMBER) FROM t",                                               // ORA-02000
		"SELECT XMLCAST(a AS NUMBER, 'x') FROM t",                                       // ORA-00907
		`SELECT JSON_VALUE(a, '$.x' PASSING) FROM t`,                                    // ORA-00936
		`SELECT JSON_VALUE(a, '$.x' PASSING b) FROM t`,                                  // ORA-02000
		`SELECT JSON_VALUE(a, '$.x' PASSING b "v") FROM t`,                              // ORA-02000
		`SELECT JSON_VALUE(a, '$.x' PASSING b > 1 AS "v") FROM t`,                       // ORA-02000
		`SELECT JSON_VALUE(a, '$.x' PASSING b AS "v", ) FROM t`,                         // ORA-00936
		`SELECT JSON_VALUE(a, '$.x' PASSING b AS select) FROM t`,                        // ORA-00931
		`SELECT JSON_VALUE(SELECT b FROM u, '$.x') FROM t`,                              // ORA-00936
		`SELECT JSON_VALUE(a, '$.x' DEFAULT (SELECT b FROM u) ON ERROR) FROM t`,         // ORA-40455
	} {
		ParseShouldFail(t, sql)
	}
}
