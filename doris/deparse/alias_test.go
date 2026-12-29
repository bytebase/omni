package deparse

import "testing"

// TestAliasFunctionSource holds the source the dump states for what the server
// states, case by case; doris/driver's
// TestDumpAliasFunctionRestores holds it to the server.
func TestAliasFunctionSource(t *testing.T) {
	const head = "CREATE ALIAS FUNCTION f(int, int) WITH PARAMETER(x, y) AS "
	tests := []struct {
		name, stmt, want string
	}{
		{name: "arithmetic", stmt: head + "abs((`x` - `y`))", want: head + "abs(`x` - `y`)"},
		{name: "written parentheses", stmt: head + "abs(((`x` - `y`)))", want: head + "abs((`x` - `y`))"},
		{name: "nested arithmetic", stmt: head + "abs((((`x` & 1) | `y`) ^ 3))", want: head + "abs(`x` & 1 | `y` ^ 3)"},
		{name: "negation", stmt: head + "abs(((-1 * `x`) + `y`))", want: head + "abs(-`x` + `y`)"},
		{name: "negated parentheses", stmt: head + "abs((-1 * ((`x` - `y`))))", want: head + "abs(-(`x` - `y`))"},
		{name: "double negation", stmt: head + "abs((-1 * (-1 * `x`)))", want: head + "abs(- -`x`)"},
		{name: "negative literal", stmt: head + "abs((`x` - -1))", want: head + "abs(`x` - -1)"},
		{name: "comparison", stmt: head + "if(((`x` + 1) > `y`), 1, 0)", want: head + "if((`x` + 1 > `y`), 1, 0)"},
		{name: "backslash", stmt: head + `concat('a\b''c\', ` + "`x`, `y`)", want: head + `concat('a\\b''c\\', ` + "`x`, `y`)"},
		{name: "global", stmt: "CREATE GLOBAL ALIAS FUNCTION g(int) WITH PARAMETER(x) AS abs((`x` - 1))", want: "CREATE GLOBAL ALIAS FUNCTION g(int) WITH PARAMETER(x) AS abs(`x` - 1)"},
		{
			name: "not an alias",
			stmt: `CREATE FUNCTION j(int) RETURNS int PROPERTIES ("file"="file:///a\b.jar", "symbol"="J", "type"="JAVA_UDF")`,
			want: `CREATE FUNCTION j(int) RETURNS int PROPERTIES ("file"="file:///a\b.jar", "symbol"="J", "type"="JAVA_UDF")`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := aliasFunctionSource(test.stmt)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("aliasFunctionSource(%q)\n got %q\nwant %q", test.stmt, got, test.want)
			}
		})
	}
}
