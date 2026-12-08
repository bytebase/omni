package catalog

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// returningFixture is what every returning script runs after: two tables
// and a view whose rules write the first.
const returningFixture = "CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; "

// returningScripts are the scripts the RETURNING oracles run after
// returningFixture, each on an empty schema public: PostgreSQL 18's OLD and
// NEW in a RETURNING list, and RETURNING WITH (...), in a SQL-standard
// function body, a quoted SQL body, PL/pgSQL, DO, PREPARE, a view and a
// rule, with the names a statement may already use and the refusals of
// transformReturningClause.
var returningScripts = []struct{ name, sql string }{
	{"old", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = a + 1 RETURNING old.a; END"},
	{"aliases", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = a + 1 RETURNING WITH (OLD AS o, NEW AS n) o.a + n.a; END"},
	{"new_before_old", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = a + 1 RETURNING WITH (NEW AS n, OLD AS o) o.a + n.a; END"},
	{"old_star", "CREATE FUNCTION f() RETURNS SETOF t BEGIN ATOMIC DELETE FROM t RETURNING old.*; END"},
	{"quoted_alias_star", `CREATE FUNCTION f() RETURNS SETOF t BEGIN ATOMIC UPDATE t x SET a = 1 RETURNING WITH (NEW AS "N e") "N e".*; END`},
	{"whole_row", "CREATE FUNCTION f() RETURNS t BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old; END"},
	{"default_names_written", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC INSERT INTO t VALUES (1) RETURNING WITH (OLD AS old, NEW AS new) new.a; END"},
	{"insert_old", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC INSERT INTO t VALUES (1) ON CONFLICT DO NOTHING RETURNING old.a; END"},
	{"merge", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING WITH (OLD AS o) o.a; END"},
	{"merge_old_and_new", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT VALUES (u.a) RETURNING old.a, new.a; END"},
	{"merge_source_old", "CREATE FUNCTION f() RETURNS text BEGIN ATOMIC MERGE INTO t USING u AS old ON t.a = old.a WHEN MATCHED THEN UPDATE SET b = 'q' RETURNING old.c; END"},
	{"alias_names_merge_source", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING WITH (OLD AS u) u.a; END"},
	{"swapped", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (NEW AS old) old.a; END"},
	{"keyword_alias", `CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (OLD AS "select") "select".b; END`},
	{"subquery", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING (SELECT old.a); END"},
	{"cte", "CREATE FUNCTION f() RETURNS SETOF int BEGIN ATOMIC WITH x AS (UPDATE t SET a = 1 RETURNING old.a) SELECT * FROM x; END"},
	{"coerced_result", "CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old.a; END"},
	{"table_named_old", "CREATE TABLE old (a int, x text); CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE old SET a = 1 RETURNING old.x; END"},
	{"target_alias_old", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t AS old SET a = 1 RETURNING old.a; END"},
	{"from_alias_new", "CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE t SET a = 1 FROM u AS new RETURNING new.c; END"},
	{"from_function_old", "CREATE FUNCTION old() RETURNS SETOF t LANGUAGE sql AS 'SELECT * FROM t'; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE u SET a = 0 FROM old() RETURNING old.b; END"},
	{"alias_names_from_function", "CREATE FUNCTION old() RETURNS SETOF t LANGUAGE sql AS 'SELECT * FROM t'; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE u SET a = 0 FROM old() RETURNING WITH (OLD AS old) old.b; END"},
	{"using_alias_old", "CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE u SET a = 0 FROM t x JOIN t y USING (b) AS old RETURNING old.b; END"},
	{"alias_names_using_alias", "CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE u SET a = 0 FROM t x JOIN t y USING (b) AS old RETURNING WITH (OLD AS old) old.b; END"},
	{"repeated_old", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS o, OLD AS p) o.a; END"},
	{"repeated_new", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (NEW AS o, NEW AS p) o.a; END"},
	{"alias_twice", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS o, NEW AS o) o.a; END"},
	{"alias_names_target", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS t) t.a; END"},
	{"alias_names_target_alias", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t AS x RETURNING WITH (OLD AS x) x.a; END"},
	{"alias_names_using", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t USING u RETURNING WITH (NEW AS u) u.a; END"},
	{"alias_names_table_old", "CREATE TABLE old (a int, x text); CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE old SET a = 1 RETURNING WITH (NEW AS old) old.x; END"},
	{"old_renamed", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS new) new.a, old.a; END"},
	{"default_replaced", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (OLD AS o) old.a; END"},
	{"alias_outside_returning", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 WHERE old.a = 1 RETURNING a; END"},
	{"unknown_column", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old.z; END"},
	{"too_many_columns", "CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT VALUES (u.a) RETURNING old.a, new.a; END; CREATE FUNCTION g() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old.a, new.a; END"},
	{"quoted_body", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'UPDATE t SET a = 1 RETURNING old.a'"},
	{"quoted_body_with", "CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a'"},
	{"plpgsql", "CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE x int; BEGIN UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a INTO x; RETURN x; END $$"},
	{"do", "DO $$ DECLARE x int; BEGIN UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a INTO x; END $$"},
	{"prepare", "PREPARE p AS UPDATE t SET a = 1 RETURNING old.a, new.a; DEALLOCATE p"},
	{"prepare_with", "PREPARE p AS UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a; DEALLOCATE p"},
	{"view", "CREATE VIEW w AS WITH x AS (UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a) SELECT * FROM x"},
	{"rule_old_new", "CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a WHERE t.a = old.a RETURNING old.a, new.b"},
	{"rule_alias", "CREATE RULE r AS ON DELETE TO v DO INSTEAD DELETE FROM t WHERE t.a = old.a RETURNING WITH (OLD AS o) o.*"},
	{"rule_alias_and_new", "CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS o) o.a, new.b"},
	{"rule_alias_old", "CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS old) old.*"},
	{"rule_alias_new", "CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS new) new.a, new.b"},
	{"rule_wrong_type", "CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS o) o.a, o.a"},
	{"rule_wrong_type_rule_old", "CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING old.a, old.a"},
	{"rule_wrong_size", "CREATE TABLE w (a int, b varchar(5)); CREATE VIEW vw AS SELECT a, b::varchar(3) AS b FROM w; CREATE RULE r AS ON UPDATE TO vw DO INSTEAD UPDATE w SET a = new.a RETURNING old.a, w.b"},
	{"rule_insert_old", "CREATE RULE r AS ON INSERT TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) RETURNING old.*"},
	{"rule_insert_new", "CREATE RULE r AS ON INSERT TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) RETURNING new.*"},
	{"rule_insert_alias", "CREATE RULE r AS ON INSERT TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) RETURNING WITH (NEW AS n) n.*"},
	{"rule_insert_on_conflict", "CREATE RULE r AS ON UPDATE TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) ON CONFLICT DO NOTHING RETURNING old.a, new.b"},
}

// returningTextGaps are the scripts whose RETURNING list the catalog prints
// otherwise than PostgreSQL 18 stores it, with the catalog's print. An entry
// fails once the catalog prints otherwise.
var returningTextGaps = map[string]string{
	// A whole-row reference prints bare, as the catalog prints the target's
	// (RETURNING t, where ruleutils prints t.*::t AS t); it reads the same.
	"whole_row": "function f RETURNING old;",
	// A column of a JOIN's USING alias prints by the alias, as written,
	// where ruleutils prints it through the join input it comes from (x.b).
	"using_alias_old": "function f RETURNING old.b;",
}

// TestReturningOldNewMatchPostgres holds the catalog at PG18 to the pg18
// pin. Each script is refused with PostgreSQL's SQLSTATE, or leaves the
// functions and rules PostgreSQL stores, compared by the RETURNING list
// pg_get_functiondef and pg_get_ruledef print; the DDL GenerateMigration
// writes for that schema, run on an empty one, leaves them too.
func TestReturningOldNewMatchPostgres(t *testing.T) {
	o := newGeneratedOracle(t, testcontainer.PG18)
	for _, tc := range returningScripts {
		t.Run(tc.name, func(t *testing.T) {
			script := returningFixture + tc.sql
			pgErr := o.run(t, script)
			c := NewWithVersion(PG18)
			omniErr := execAll(c, script)
			want, got := o.state(t, pgErr), omniState(t, omniErr)
			if got != want {
				t.Fatalf("omni: %s (%v), postgres: %s (%v)", got, omniErr, want, pgErr)
			}
			if want != "ok" {
				return
			}
			stored := o.returningLists(t)
			checkReturningLists(t, returningTextGaps, tc.name, catalogReturningLists(c), stored)
			migration := GenerateMigration(NewWithVersion(PG18), c, Diff(NewWithVersion(PG18), c)).SQL()
			if err := o.run(t, migration); err != nil {
				t.Fatalf("PostgreSQL refuses the catalog's DDL: %v\n%s", err, migration)
			}
			if again := o.returningLists(t); !slices.Equal(again, stored) {
				t.Errorf("after the catalog's DDL:\nrebuilt:  %q\npostgres: %q\n%s", again, stored, migration)
			}
		})
	}
}

// TestReturningOldNewMatchPostgres17 holds the catalog at PG17 to the default
// pin, PostgreSQL 17, whose grammar has no RETURNING WITH (...) and whose
// RETURNING list has no OLD or NEW: each script is refused with PostgreSQL
// 17's SQLSTATE, or leaves the functions and rules it stores.
func TestReturningOldNewMatchPostgres17(t *testing.T) {
	o := newGeneratedOracle(t, testcontainer.Default)
	for _, tc := range returningScripts {
		t.Run(tc.name, func(t *testing.T) {
			script := returningFixture + tc.sql
			pgErr := o.run(t, script)
			c := NewWithVersion(PG17)
			omniErr := execAll(c, script)
			want, got := o.state(t, pgErr), omniState(t, omniErr)
			if got != want {
				t.Fatalf("omni: %s (%v), postgres: %s (%v)", got, omniErr, want, pgErr)
			}
			if want == "ok" {
				checkReturningLists(t, returningTextGaps, tc.name, catalogReturningLists(c), o.returningLists(t))
			}
		})
	}
}

// checkReturningLists compares the catalog's RETURNING lists with those
// PostgreSQL stores, unless gaps lists the script.
func checkReturningLists(t *testing.T, gaps map[string]string, name string, omni, stored []string) {
	t.Helper()
	if gap, ok := gaps[name]; ok {
		switch {
		case slices.Equal(omni, stored):
			t.Errorf("the text gaps list %s, and the catalog now prints what PostgreSQL stores: remove the entry", name)
		case strings.Join(omni, "\n") != gap:
			t.Errorf("the text gaps record the catalog printing %q, and it prints %q; PostgreSQL stores %q", gap, omni, stored)
		}
		return
	}
	if !slices.Equal(omni, stored) {
		t.Errorf("RETURNING lists:\nomni:     %q\npostgres: %q", omni, stored)
	}
}

// returningLists reads each SQL-standard function body and rule of schema
// public, as pg_get_functiondef and pg_get_ruledef print it, by name, and
// returns its RETURNING list on.
func (o *generatedOracle) returningLists(t *testing.T) []string {
	t.Helper()
	rows, err := o.conn.QueryContext(o.ctx, `SELECT 'function ' || p.proname, pg_catalog.pg_get_functiondef(p.oid)
		FROM pg_catalog.pg_proc p
		WHERE p.pronamespace = 'public'::pg_catalog.regnamespace AND p.prosqlbody IS NOT NULL
		UNION ALL
		SELECT 'rule ' || r.rulename, pg_catalog.pg_get_ruledef(r.oid)
		FROM pg_catalog.pg_rewrite r JOIN pg_catalog.pg_class c ON c.oid = r.ev_class
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND r.rulename <> '_RETURN'
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name, def string
		if err := rows.Scan(&name, &def); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(name, "function ") {
			def = strings.TrimSuffix(strings.TrimSpace(def), "END")
		}
		out = append(out, name+" "+returningList(def))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// catalogReturningLists is returningLists's reading of the catalog.
func catalogReturningLists(c *Catalog) []string {
	var out []string
	for _, up := range c.userProcs {
		if up.HasSqlBody && up.Schema != nil && up.Schema.Name == "public" {
			body := strings.TrimSuffix(strings.TrimSpace(c.procBody(up)), "END")
			out = append(out, "function "+up.Name+" "+returningList(body))
		}
	}
	for _, rel := range c.GetSchema("public").Relations {
		for name, r := range rel.Rules {
			if name != "_RETURN" {
				out = append(out, "rule "+name+" "+returningList(strings.Join(c.deparseRuleActions(r), "; ")+";"))
			}
		}
	}
	slices.Sort(out)
	return out
}

var (
	spaceRun     = regexp.MustCompile(`\s+`)
	spaceInParen = regexp.MustCompile(`\( | \)`)
)

// returningList is text from its first RETURNING on, with each run of
// white space one space and none inside a parenthesis's edge, as ruleutils
// pretty-prints and the catalog does not.
func returningList(text string) string {
	if i := strings.Index(text, "RETURNING"); i >= 0 {
		text = text[i:]
	}
	text = strings.TrimSpace(spaceRun.ReplaceAllString(text, " "))
	return spaceInParen.ReplaceAllStringFunc(text, func(s string) string { return strings.TrimSpace(s) })
}
