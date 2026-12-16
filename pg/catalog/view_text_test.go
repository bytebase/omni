package catalog

import (
	"os"
	"strings"
	"testing"
)

// TestViewTextMatchesPostgreSQL holds GetViewDefinition to pg_get_viewdef: for
// each query of testdata/view_text.txt, over the tables of view_text.sql, the
// view's text is the server's, character for character, and a query the
// server refuses is refused. A migration recreates a view from this text.
func TestViewTextMatchesPostgreSQL(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// differs are the queries whose text is not the server's, and why.
	const (
		noIndent = "NO INDENT is the default, and PostgreSQL 15 does not take it"
		armAlias = "the server leaves out the name no one reads of a second arm's column"
		accepts  = "omni accepts what the server refuses"
	)
	differs := map[string]string{
		"SELECT XMLSERIALIZE(CONTENT x AS text) AS v FROM t":                                               noIndent,
		"SELECT XMLSERIALIZE(CONTENT x AS text NO INDENT) AS v FROM t":                                     noIndent,
		"SELECT XMLSERIALIZE(DOCUMENT x AS varchar(10) INDENT) AS v FROM t":                                "the server shows the length coercion of the result as a cast of its own",
		"SELECT a FROM t WHERE a IN (SELECT a FROM u UNION SELECT c FROM t ORDER BY 1 LIMIT 5)":            armAlias,
		"SELECT a FROM t WHERE a IN (SELECT a FROM u UNION SELECT c FROM t WHERE c > 1)":                   armAlias,
		`SELECT * FROM JSON_TABLE('[1]', '$[*]?(@ > $"k")' PASSING 1 AS k COLUMNS (a int PATH '$')) jt(z)`: "the server forgets the column alias, which its SELECT list then names",
		`SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int FORMAT JSON PATH '$."a"')) jt`:            accepts,
		"SELECT * FROM JSON_TABLE('[1]', '$[*]' COLUMNS (json_table_path_0 int PATH '$')) jt":              "the server names the path as the column, which it cannot read back",
		"SELECT EXTRACT('%9' FROM ts) AS n FROM t":                                                         "the server leaves the field unquoted, which it cannot read back",
		"SELECT a = c = true AS r FROM t":                                                                  accepts,
		"SELECT a = c = true FROM t":                                                                       accepts,
	}
	schema := read("view_text.sql")
	pg := startPGContainer(t)
	pg.execSQL(t, schema)
	base := New()
	if _, err := base.Exec(schema, nil); err != nil {
		t.Fatal(err)
	}
	for query := range strings.Lines(read("view_text.txt")) {
		query = strings.TrimSpace(query)
		create := "CREATE VIEW _v AS " + query
		want := "refused"
		if _, err := pg.db.ExecContext(pg.ctx, create); err == nil {
			if err := pg.db.QueryRowContext(pg.ctx, "SELECT pg_get_viewdef('_v')").Scan(&want); err != nil {
				t.Fatal(err)
			}
			pg.execSQL(t, "DROP VIEW _v")
		}
		got := "refused"
		c := base.Clone()
		if results, err := c.Exec(create, nil); err == nil && results[0].Error == nil {
			if got, err = c.GetViewDefinition("public", "_v"); err != nil {
				t.Fatal(err)
			}
		}
		if why := differs[query]; (why != "") == (got == want) {
			t.Errorf("%s\n   known to differ: %q\n   omni       %s\n   PostgreSQL %s", query, why, got, want)
		}
	}
}
