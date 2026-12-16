package catalog

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/simulate"
	"github.com/bytebase/omni/metadata"
)

// TestSQLFunctionBodyAccepts holds the checks of a SQL function's body to
// what PostgreSQL's regression suite accepts.
func TestSQLFunctionBodyAccepts(t *testing.T) {
	for _, sql := range []string{
		// The validator runs once the function exists, so a body may call it.
		`CREATE FUNCTION fact(n int) RETURNS int LANGUAGE sql AS 'SELECT CASE WHEN n <= 1 THEN 1 ELSE n * fact(n - 1) END'`,
		// The catalog holds no system catalog, which a body may read.
		`CREATE FUNCTION error1(text) RETURNS text LANGUAGE sql AS $$ SELECT relname::text FROM pg_class c WHERE c.oid = $1::regclass $$`,
		// A polymorphic operator's result is not resolved, so it is not compared.
		`CREATE FUNCTION tfnp(int[], int) RETURNS int[] AS 'select $1 || $2' LANGUAGE SQL`,
		// pg_dump turns the checks off to create a function before its table.
		`SET check_function_bodies = false; CREATE FUNCTION later() RETURNS bigint LANGUAGE sql AS 'SELECT count(*) FROM made_later'`,
		`SET check_function_bodies = false; CREATE FUNCTION later() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1 END $$`,
		// CALL passes NULL for an OUT parameter.
		`CREATE PROCEDURE p(OUT n int) LANGUAGE plpgsql AS $$ BEGIN n := 1; END $$; CALL p(NULL)`,
		// A quoted mixed-case parameter is assignable.
		`CREATE FUNCTION f("X" int) RETURNS int LANGUAGE plpgsql AS $$ BEGIN "X" := 2; RETURN "X"; END $$`,
		// SELECT INTO may target a record field.
		`CREATE TABLE t(x int); CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE r t%ROWTYPE; BEGIN SELECT 1 INTO r.x; RETURN r.x; END $$`,
		// A composite parameter's fields.
		`CREATE TYPE pair AS (a int, b int); CREATE FUNCTION f(v pair) RETURNS int LANGUAGE sql AS 'SELECT v.a'`,
		`CREATE TYPE pair AS (a int, b int); CREATE FUNCTION f(v pair) RETURNS SETOF pair LANGUAGE sql AS 'SELECT v.*'`,
		`CREATE TYPE pair AS (a int, b int); CREATE FUNCTION f(v pair) RETURNS int LANGUAGE sql AS 'SELECT f.v.b'`,
		`CREATE TYPE pair AS (a int, b int); CREATE FUNCTION f(v pair) RETURNS int LANGUAGE sql RETURN (v).a + v.b`,
		// CALL chooses among every routine on the search path.
		`CREATE SCHEMA s1; CREATE SCHEMA s2; CREATE FUNCTION s1.p(bigint) RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE PROCEDURE s2.p(int) LANGUAGE sql AS 'SELECT 1'; SET search_path = s1, s2; CALL p(1)`,
		// A replacement's body sees the defaults it adds.
		`CREATE FUNCTION f(n int) RETURNS int LANGUAGE sql AS 'SELECT n'; CREATE OR REPLACE FUNCTION f(n int DEFAULT 0) RETURNS int LANGUAGE sql AS 'SELECT CASE WHEN n > 0 THEN f() ELSE 0 END'`,
	} {
		results, err := New().Exec(sql, nil)
		for _, r := range results {
			if err == nil {
				err = r.Error
			}
		}
		if err != nil {
			t.Errorf("%s: %v", sql, err)
		}
	}
}

// TestSQLBodyCallRefused holds that a SQL-standard body may not CALL, as
// PostgreSQL 17 and 18 refuse it.
func TestSQLBodyCallRefused(t *testing.T) {
	results, err := New().Exec(`CREATE PROCEDURE helper() LANGUAGE sql AS 'SELECT 1';
CREATE PROCEDURE outer_p() LANGUAGE sql BEGIN ATOMIC CALL helper(); END`, nil)
	if err != nil {
		t.Fatal(err)
	}
	last := results[len(results)-1].Error
	var ce *Error
	if !errors.As(last, &ce) || ce.Code != CodeFeatureNotSupported {
		t.Fatalf("CALL in BEGIN ATOMIC: got %v, want 0A000", last)
	}
}

// TestSnapshotFunctionBodyChecked holds a catalog loaded from a snapshot to
// checking a SQL function's body against what it holds once the session
// turns check_function_bodies on, and to taking a name it does not hold as
// present otherwise.
func TestSnapshotFunctionBodyChecked(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
		Name:   "public",
		Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "n", Type: "integer"}}}},
	}}}
	for _, tc := range []struct{ sql, code string }{
		{"CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT nope FROM t'", CodeUndefinedColumn},
		{"CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT n FROM missing_t'", CodeUndefinedTable},
		{"CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT nope FROM t; END", CodeUndefinedColumn},
		{"CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT n FROM t'", ""},
	} {
		for _, check := range []bool{false, true} {
			c := New()
			if _, err := c.LoadMetadata(context.Background(), meta, LoadMetadataOptions{Full: true}); err != nil {
				t.Fatal(err)
			}
			sql := tc.sql
			if check {
				sql = "SET check_function_bodies = on; " + sql
			}
			results, err := c.Exec(sql, nil)
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			var e *Error
			if errors.As(results[len(results)-1].Error, &e) {
				got = e.Code
			}
			want := ""
			if check {
				want = tc.code
			}
			if got != want {
				t.Errorf("%s (check %v): code = %q, want %q", tc.sql, check, got, want)
			}
		}
	}
}

// TestQuotedBodyAgreesWithView runs each query of testdata/queries, which
// PostgreSQL judged as a view's, as a quoted SQL function body, which
// PostgreSQL analyzes the same way: it answers the same for all but a SELECT
// INTO, a utility statement in a body, and a column whose type only a view
// refuses.
func TestQuotedBodyAgreesWithView(t *testing.T) {
	// gaps are the queries the analyzer answers with another code.
	gaps := map[string]bool{
		"SELECT DISTINCT a INTO a":                    true,
		"SELECT JSON_OBJECT(a VALUE a RETURNING a)":   true,
		"SELECT JSON_ARRAY(a RETURNING a)":            true,
		"SELECT JSON_ARRAY(SELECT FORMAT JSON)":       true,
		"SELECT JSON_ARRAY(SELECT RETURNING a)":       true,
		"SELECT JSON_EXISTS(a, a DEFAULT a ON ERROR)": true,
	}
	file, err := simulate.ReadFile(filepath.Join("testdata", "queries", "simulate.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	fixtures := map[string]*Catalog{}
	for _, row := range file.Rows {
		c := fixtures[row.Fixture]
		if c == nil {
			sql, err := os.ReadFile(filepath.Join("testdata", "fixtures", row.Fixture+".sql"))
			if err != nil {
				t.Fatal(err)
			}
			if c, err = LoadSQL(string(sql)); err != nil {
				t.Fatal(err)
			}
			fixtures[row.Fixture] = c
		}
		query := strings.TrimPrefix(row.Statement, "CREATE VIEW _v AS ")
		want := row.Expected
		if row.Accepted() || want == CodeFeatureNotSupported && strings.Contains(query, "INTO") || want == CodeInvalidTableDefinition {
			want = ""
		}
		got := ""
		results, err := c.Clone().Exec("CREATE FUNCTION _f() RETURNS void LANGUAGE sql AS $body$"+query+"$body$", nil)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		var refusal *Error
		if errors.As(results[0].Error, &refusal) {
			got = refusal.Code
		}
		if agrees := got == want; agrees == gaps[query] {
			t.Errorf("%s: the body answers %q, PostgreSQL %q, known gap %v", query, got, want, gaps[query])
		}
	}
}

// TestSnapshotConstraintsJudged checks that a constraint a statement adds to
// a synced schema is judged, unlike the queries of its definitions.
func TestSnapshotConstraintsJudged(t *testing.T) {
	c, err := LoadSQL("CREATE TABLE t (a int, b int)")
	if err != nil {
		t.Fatal(err)
	}
	c.snapshot = true
	for _, sql := range []string{"ALTER TABLE t ADD CHECK (a)", "ALTER TABLE t ADD EXCLUDE (a WITH =) WHERE (b)"} {
		results, err := c.Clone().Exec(sql, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertErrorCode(t, results[0].Error, CodeDatatypeMismatch)
	}
}

// TestSnapshotQueriesNotJudged checks that a catalog loaded from a synced
// schema takes a query PostgreSQL would refuse: its definitions are on the
// server, whatever the analysis makes of them.
func TestSnapshotQueriesNotJudged(t *testing.T) {
	for _, query := range []string{
		"SELECT 1 FROM t WHERE a",
		"SELECT a, count(*) FROM t",
		"SELECT a FROM t WHERE count(*) > 1",
		"SELECT DISTINCT a FROM t ORDER BY b",
		"SELECT count(*) FROM t FOR UPDATE",
		"WITH w AS (SELECT 1), w AS (SELECT 2) SELECT * FROM w",
	} {
		c, err := LoadSQL("CREATE TABLE t (a int, b int)")
		if err != nil {
			t.Fatal(err)
		}
		for _, snapshot := range []bool{false, true} {
			c.snapshot = snapshot
			results, err := c.Clone().Exec("CREATE VIEW v AS "+query, nil)
			if err != nil {
				t.Fatal(err)
			}
			if taken := results[0].Error == nil; taken != snapshot {
				t.Errorf("%s: snapshot %v, error %v", query, snapshot, results[0].Error)
			}
		}
	}
}
