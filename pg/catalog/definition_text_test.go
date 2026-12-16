package catalog

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// textCase is a kind of definition whose text the catalog prints as the
// server does.
type textCase struct {
	files  []string // the scripts under testdata that make the schema
	lines  string   // the file under testdata with a definition on each line
	create string   // the statement that stores one, a %s standing for the line
	ask    string   // the query that reads its text
	print  func(c *Catalog) (string, error)
	// shorten, when set, drops from the server's text what print leaves out.
	shorten func(text string) string
	// differs are the lines whose text is not the server's, and why.
	differs map[string]string
}

// check runs each line on a server of role and in a catalog of its release.
// The texts are the same, character for character, and a line the server
// refuses is refused with its SQLSTATE.
func (tc textCase) check(t *testing.T, role string, version Version) {
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	ctx := context.Background()
	conn, err := testcontainer.OpenRole(t, role).Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	base := NewWithVersion(version)
	for _, file := range tc.files {
		if _, err := conn.ExecContext(ctx, read(file)); err != nil {
			t.Fatal(err)
		}
		if err := execAll(base, read(file)); err != nil {
			t.Fatal(err)
		}
	}
	for line := range strings.Lines(read(tc.lines)) {
		line = strings.TrimSpace(line)
		create := strings.Replace(tc.create, "%s", line, 1)
		want := tc.server(t, ctx, conn, create)
		c := base.Clone()
		got := ""
		var refusal *Error
		if err := execAll(c, create); errors.As(err, &refusal) {
			got = "refused " + refusal.Code
		} else if err != nil {
			got = err.Error()
		} else if got, err = tc.print(c); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(want, "refused 42601") && strings.Contains(got, "(SQLSTATE 42601)") {
			got = want // a syntax error
		}
		if why := tc.differs[line]; (why != "") == (got == want) {
			t.Errorf("%s\n   known to differ: %q\n   omni       %s\n   PostgreSQL %s", line, why, got, want)
		}
	}
}

// server returns the text the server gives what create makes, which it then
// undoes.
func (tc textCase) server(t *testing.T, ctx context.Context, conn *sql.Conn, create string) (text string) {
	t.Helper()
	if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
			t.Fatal(err)
		}
	}()
	var refusal *pgconn.PgError
	if _, err := conn.ExecContext(ctx, create); errors.As(err, &refusal) {
		return "refused " + refusal.Code
	} else if err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRowContext(ctx, tc.ask).Scan(&text); err != nil {
		t.Fatal(err)
	}
	if tc.shorten != nil {
		text = tc.shorten(text)
	}
	return text
}

// TestViewTextMatchesPostgreSQL holds GetViewDefinition to pg_get_viewdef. A
// migration recreates a view from this text.
func TestViewTextMatchesPostgreSQL(t *testing.T) {
	const (
		noIndent = "NO INDENT is the default, and PostgreSQL 15 does not take it"
		accepts  = "omni accepts what the server refuses"
	)
	textCase{
		files:  []string{"view_text.sql"},
		lines:  "view_text.txt",
		create: "CREATE VIEW _v AS %s",
		ask:    "SELECT pg_get_viewdef('_v')",
		print:  func(c *Catalog) (string, error) { return c.GetViewDefinition("public", "_v") },
		differs: map[string]string{
			"SELECT XMLSERIALIZE(CONTENT x AS text) AS v FROM t":                                               noIndent,
			"SELECT XMLSERIALIZE(CONTENT x AS text NO INDENT) AS v FROM t":                                     noIndent,
			"SELECT XMLSERIALIZE(DOCUMENT x AS varchar(10) INDENT) AS v FROM t":                                "the server shows the length coercion of the result as a cast of its own",
			`SELECT * FROM JSON_TABLE('[1]', '$[*]?(@ > $"k")' PASSING 1 AS k COLUMNS (a int PATH '$')) jt(z)`: "the server forgets the column alias, which its SELECT list then names",
			`SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int FORMAT JSON PATH '$."a"')) jt`:            accepts,
			"SELECT * FROM JSON_TABLE('[1]', '$[*]' COLUMNS (json_table_path_0 int PATH '$')) jt":              "the server names the path as the column, which it cannot read back",
			"SELECT EXTRACT('%9' FROM ts) AS n FROM t":                                                         "the server leaves the field unquoted, which it cannot read back",
			"SELECT a = c = true AS r FROM t":                                                                  accepts,
			"SELECT a = c = true FROM t":                                                                       accepts,
		},
	}.check(t, testcontainer.Default, PG17)
}

// TestViewScriptMatchesPostgreSQL holds to pg_get_viewdef a view whose text
// or refusal depends on the statements around it: a search path, a relation
// with a system catalog's name, a later rename.
func TestViewScriptMatchesPostgreSQL(t *testing.T) {
	const (
		temp      = "the catalog keeps a temporary table in the first schema of the search path, after pg_catalog"
		qualified = "omni qualifies a relation outside public and pg_catalog whatever the search path"
	)
	textCase{
		files:  []string{"view_text.sql"},
		lines:  "view_script.txt",
		create: "%s",
		ask:    "SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'",
		print: func(c *Catalog) (string, error) {
			if c.GetRelation("pg_temp", "_v") != nil {
				return c.GetViewDefinition("pg_temp", "_v")
			}
			return c.GetViewDefinition("public", "_v")
		},
		differs: map[string]string{
			"CREATE TEMP TABLE pg_class (tmp int); CREATE VIEW _v AS SELECT tmp FROM pg_class":                                                          temp,
			"CREATE TEMP TABLE pg_class (tmp int); CREATE VIEW _v AS SELECT relname FROM pg_class":                                                      temp,
			"CREATE TABLE public.tables (zz int); SET search_path = information_schema, public; CREATE VIEW public._v AS SELECT table_name FROM tables": qualified,
			"SET search_path = public, information_schema; CREATE VIEW _v AS SELECT column_name FROM columns":                                           qualified,
		},
	}.check(t, testcontainer.PG18, PG18)
}

// TestCallScriptMatchesPostgreSQL holds to pg_get_viewdef the function a call
// names, when several schemas have one of its name.
func TestCallScriptMatchesPostgreSQL(t *testing.T) {
	const qualified = "omni qualifies a name an earlier schema has too, whatever the argument types"
	textCase{
		files:  []string{"view_text.sql", "call_script.sql"},
		lines:  "call_script.txt",
		create: "%s",
		ask:    "SELECT pg_get_viewdef('public._v'::regclass)",
		print:  func(c *Catalog) (string, error) { return c.GetViewDefinition("public", "_v") },
		differs: map[string]string{
			"CREATE VIEW _v AS SELECT lower(m) AS l FROM lt":                                                 qualified,
			"SET search_path = public, s1, s2; CREATE VIEW _v AS SELECT f(a) AS x, f(a::bigint) AS y FROM t": qualified,
		},
	}.check(t, testcontainer.PG18, PG18)
}

// TestBodyTextMatchesPostgreSQL holds the body stored for a SQL-standard
// routine to pg_get_function_sqlbody.
func TestBodyTextMatchesPostgreSQL(t *testing.T) {
	textCase{
		files:  []string{"view_text.sql", "body_text.sql"},
		lines:  "body_text.txt",
		create: "CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC %s; END",
		ask:    "SELECT pg_get_function_sqlbody('_f'::regproc)",
		print: func(c *Catalog) (string, error) {
			for _, up := range c.userProcs {
				if up.Name == "_f" {
					return c.procBody(up), nil
				}
			}
			return "", errors.New("no function")
		},
	}.check(t, testcontainer.PG18, PG18)
}

// TestRuleTextMatchesPostgreSQL holds a rule's condition and actions to
// pg_get_ruledef, but for its line breaks.
func TestRuleTextMatchesPostgreSQL(t *testing.T) {
	head, space := regexp.MustCompile(`(?s)^.*? TO \S+\s+`), regexp.MustCompile(`\s+`)
	textCase{
		files:  []string{"view_text.sql", "body_text.sql"},
		lines:  "rule_text.txt",
		create: "CREATE RULE _r AS %s",
		ask:    `SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'`,
		print: func(c *Catalog) (string, error) {
			for _, r := range c.rules {
				if r.Name != "_r" {
					continue
				}
				var b strings.Builder
				if where := c.deparseRuleWhere(r); where != "" {
					b.WriteString("WHERE " + where + " ")
				}
				b.WriteString("DO ")
				if r.Instead {
					b.WriteString("INSTEAD ")
				}
				actions := c.deparseRuleActions(r)
				switch len(actions) {
				case 0:
					b.WriteString("NOTHING;")
				case 1:
					b.WriteString(actions[0] + ";")
				default:
					b.WriteString("(" + strings.Join(actions, "; ") + ";);")
				}
				return b.String(), nil
			}
			return "", errors.New("no rule")
		},
		shorten: func(text string) string {
			text = space.ReplaceAllString(head.ReplaceAllString(text, ""), " ")
			return strings.NewReplacer("( ", "(", " )", ")").Replace(text)
		},
		differs: map[string]string{
			"ON INSERT TO t DO ALSO INSERT INTO log (a) SELECT new.a UNION ALL SELECT new.c":                  "omni refuses it with 42P01, the server with 42P10",
			"ON INSERT TO t DO ALSO WITH w AS (INSERT INTO log (a) SELECT new.a RETURNING a) SELECT * FROM w": "omni refuses it with 42P01, the server with 0A000",
		},
	}.check(t, testcontainer.PG18, PG18)
}
