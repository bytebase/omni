package catalog

import (
	"cmp"
	"errors"
	"testing"

	pgparser "github.com/bytebase/omni/pg/parser"
)

// TestDatabaseQualifiers checks that a name qualified with the catalog's own
// database resolves, and that one of another database or of too many parts
// is refused wherever a statement names it.
func TestDatabaseQualifiers(t *testing.T) {
	base := New()
	base.databaseName = "app"
	if _, err := base.Exec("CREATE TABLE public.t (a int); CREATE FUNCTION public.f(int) RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE SEQUENCE public.s0;", nil); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		sql, code, message string
	}{
		{sql: "CREATE DOMAIN app.public.d AS int"},
		{sql: "CREATE TABLE public.t2 (a app.pg_catalog.int4)"},
		{sql: "CREATE TYPE app.public.shell"},
		{sql: "COMMENT ON COLUMN app.public.t.a IS 'x'"},
		{sql: "CREATE SEQUENCE public.s OWNED BY app.public.t.a"},
		{sql: "DROP TABLE app.public.t"},
		{sql: "ALTER FUNCTION app.public.f(int) STABLE"},
		{sql: "ALTER TABLE public.t ADD COLUMN b int DEFAULT app.public.f(1)"},
		// PostgreSQL skips an existing relation before it decodes a name
		// inside the statement, and reads an option's text as text.
		{sql: "CREATE TABLE IF NOT EXISTS public.t (a other.pg_catalog.int4)"},
		{sql: "CREATE SEQUENCE IF NOT EXISTS public.s0 AS other.pg_catalog.int8"},
		{sql: "CREATE AGGREGATE public.cat(text) (SFUNC = textcat, STYPE = text, INITCOND = other.public.seed)"},
		{sql: "CREATE TABLE no_such.t2 (a other.pg_catalog.int4)", code: CodeUndefinedSchema},
		{sql: "ALTER TABLE IF EXISTS public.missing ADD COLUMN a other.pg_catalog.int4"},
		{sql: "ALTER TABLE IF EXISTS public.t ADD COLUMN b other.pg_catalog.int4", code: CodeFeatureNotSupported},
		{sql: "ALTER TABLE IF EXISTS other.public.missing ADD COLUMN a int", code: CodeFeatureNotSupported},
		{sql: "ALTER SEQUENCE IF EXISTS public.missing AS other.pg_catalog.int8"},
		{sql: "ALTER SEQUENCE IF EXISTS public.s0 AS other.pg_catalog.int8", code: CodeFeatureNotSupported},
		{sql: "CREATE TABLE IF NOT EXISTS public.t2 (a other.pg_catalog.int4)", code: CodeFeatureNotSupported},
		{sql: "CREATE AGGREGATE public.cat(text) (SFUNC = other.pg_catalog.textcat, STYPE = text)", code: CodeFeatureNotSupported},
		{sql: "CREATE FOREIGN DATA WRAPPER w HANDLER other.public.h", code: CodeFeatureNotSupported},
		{sql: "CREATE DOMAIN other.public.d AS int", code: CodeFeatureNotSupported, message: "cross-database references are not implemented: other.public.d"},
		{sql: "CREATE TABLE public.t2 (a other.pg_catalog.int4)", code: CodeFeatureNotSupported},
		{sql: "CREATE TABLE public.t2 (a w.x.y.int4)", code: CodeSyntaxError, message: "improper qualified name (too many dotted names): w.x.y.int4"},
		{sql: "CREATE TYPE w.x.y.shell", code: CodeSyntaxError},
		{sql: "CREATE TYPE a.a.a", code: CodeFeatureNotSupported},
		{sql: "DROP TABLE other.public.t", code: CodeFeatureNotSupported, message: `cross-database references are not implemented: "other.public.t"`},
		{sql: "DROP TABLE w.x.y.t", code: CodeSyntaxError, message: "improper relation name (too many dotted names): w.x.y.t"},
		{sql: "COMMENT ON COLUMN other.public.t.a IS 'x'", code: CodeFeatureNotSupported},
		{sql: "CREATE SEQUENCE public.s OWNED BY other.public.t.a", code: CodeFeatureNotSupported},
		{sql: "ALTER FUNCTION public.f(other.public.t.a%TYPE) STABLE", code: CodeFeatureNotSupported},
		{sql: "ALTER FUNCTION other.public.f(int) STABLE", code: CodeFeatureNotSupported},
		{sql: "ALTER TABLE public.t ADD COLUMN b int DEFAULT other.public.f(1)", code: CodeFeatureNotSupported},
		{sql: "ALTER TABLE public.t ADD COLUMN b text COLLATE other.pg_catalog.\"C\"", code: CodeFeatureNotSupported},
		{sql: "DROP OPERATOR CLASS other.public.oc USING btree", code: CodeFeatureNotSupported},
		{sql: "ALTER TYPE other.public.e RENAME TO e2", code: CodeFeatureNotSupported},
	} {
		results, err := base.Clone().Exec(tc.sql, &ExecOptions{ContinueOnError: true})
		if err != nil {
			t.Fatalf("%s: %v", tc.sql, err)
		}
		got := results[0].Error
		var e *Error
		switch {
		case tc.code == "" && got != nil:
			t.Errorf("%s: %v, want success", tc.sql, got)
		case tc.code == "":
		case !errors.As(got, &e) || e.Code != tc.code:
			t.Errorf("%s: %v, want %s", tc.sql, got, tc.code)
		case tc.message != "" && e.Message != tc.message:
			t.Errorf("%s: %q, want %q", tc.sql, e.Message, tc.message)
		}
	}
}

// TestDatabaseQualifiersBeforePredeclare checks that Exec does not declare a
// CREATE OR REPLACE FUNCTION ahead of its statement when the statement names
// another database, which ProcessUtility then refuses.
func TestDatabaseQualifiersBeforePredeclare(t *testing.T) {
	c := New()
	c.databaseName = "app"
	results, err := c.Exec("CREATE OR REPLACE FUNCTION other.public.g() RETURNS int LANGUAGE sql AS 'SELECT 2';", nil)
	if err != nil {
		t.Fatal(err)
	}
	var e *Error
	if !errors.As(results[0].Error, &e) || e.Code != CodeFeatureNotSupported {
		t.Fatalf("CREATE OR REPLACE FUNCTION other.public.g(): %v, want %s", results[0].Error, CodeFeatureNotSupported)
	}
	results, err = c.Exec("DROP FUNCTION public.g();", &ExecOptions{ContinueOnError: true})
	if err != nil {
		t.Fatal(err)
	}
	if !errors.As(results[0].Error, &e) || e.Code != CodeUndefinedFunction {
		t.Errorf("DROP FUNCTION public.g(): %v, want %s: the refused statement declared it", results[0].Error, CodeUndefinedFunction)
	}
}

// TestDatabaseQualifiersSkippedColumn checks the names of a column ADD
// COLUMN IF NOT EXISTS skips, as PostgreSQL 12 and 13 answer them: from 13
// none is looked up, and 12 looks up the type, the collation and the CHECK
// and FOREIGN KEY constraints, but not the default or the generation
// expression.
func TestDatabaseQualifiersSkippedColumn(t *testing.T) {
	for _, tc := range []struct {
		sql      string
		pg12     string // the SQLSTATE 12 refuses the statement with, "" for none
		bothFail bool
	}{
		{sql: "ALTER TABLE public.t ADD COLUMN IF NOT EXISTS a int DEFAULT other.public.f()"},
		{sql: "ALTER TABLE public.t ADD COLUMN IF NOT EXISTS a int GENERATED ALWAYS AS (other.public.f()) STORED"},
		{sql: "ALTER TABLE public.t ADD COLUMN IF NOT EXISTS a other.pg_catalog.int4", pg12: CodeFeatureNotSupported},
		{sql: `ALTER TABLE public.t ADD COLUMN IF NOT EXISTS a text COLLATE other.pg_catalog."C"`, pg12: CodeFeatureNotSupported},
		{sql: "ALTER TABLE public.t ADD COLUMN IF NOT EXISTS a int CHECK (other.public.f() > 0)", pg12: CodeFeatureNotSupported},
		{sql: "ALTER TABLE public.t ADD COLUMN IF NOT EXISTS a int REFERENCES other.public.p", pg12: CodeFeatureNotSupported},
		{sql: "ALTER TABLE public.t ADD COLUMN IF NOT EXISTS b int, ADD COLUMN IF NOT EXISTS b int DEFAULT other.public.f()"},
		{sql: "ALTER TABLE public.t ADD COLUMN IF NOT EXISTS b int, ADD COLUMN IF NOT EXISTS b other.pg_catalog.int4", pg12: CodeFeatureNotSupported},
		{sql: "ALTER TABLE public.t ADD COLUMN IF NOT EXISTS b int DEFAULT other.public.f()", bothFail: true},
	} {
		for _, r := range []Version{PG12, PG13} {
			c := NewWithVersion(r)
			c.databaseName = "app"
			if _, err := c.Exec("CREATE TABLE public.t (a int);", nil); err != nil {
				t.Fatal(err)
			}
			want := ""
			switch {
			case tc.bothFail:
				want = CodeFeatureNotSupported
			case r == PG12:
				want = tc.pg12
			}
			results, err := c.Exec(tc.sql+";", &ExecOptions{ContinueOnError: true})
			if err != nil {
				t.Fatal(err)
			}
			var e *Error
			got := results[0].Error
			switch {
			case want == "" && got != nil:
				t.Errorf("PostgreSQL %d: %s: %v, want success", r, tc.sql, got)
			case want != "" && (!errors.As(got, &e) || e.Code != want):
				t.Errorf("PostgreSQL %d: %s: %v, want %s", r, tc.sql, got, want)
			}
		}
	}
}

// TestDatabaseQualifiersUnknownDatabase checks that a catalog that does not
// know its database, as LoadSQL and LoadSDL build one, takes a name of any
// database, which may be the one the statements run in, and still refuses a
// name of more than three parts.
func TestDatabaseQualifiersUnknownDatabase(t *testing.T) {
	for _, load := range []struct {
		name string
		load func(string) (*Catalog, error)
	}{{"LoadSQL", LoadSQL}, {"LoadSDL", LoadSDL}} {
		c, err := load.load("CREATE TABLE mydb.public.t (a int); CREATE VIEW mydb.public.v AS SELECT a FROM mydb.public.t;")
		if err != nil {
			t.Fatalf("%s: %v", load.name, err)
		}
		if c.GetRelation("public", "v") == nil {
			t.Errorf("%s: view mydb.public.v not created", load.name)
		}
	}
	c := New()
	for _, tc := range []struct{ sql, code string }{
		{sql: "CREATE TABLE mydb.public.t (a int)"},
		{sql: "CREATE TYPE other.public.e AS ENUM ('x')"},
		{sql: "CREATE TABLE w.x.y.t (a int)", code: CodeSyntaxError},
	} {
		results, err := c.Exec(tc.sql, &ExecOptions{ContinueOnError: true})
		got := err
		if got == nil {
			got = results[0].Error
		}
		code := ""
		var e *Error
		var pe *pgparser.ParseError
		switch {
		case errors.As(got, &e):
			code = e.Code
		case errors.As(got, &pe):
			code = cmp.Or(pe.Code, CodeSyntaxError)
		case got != nil:
			code = got.Error()
		}
		if code != tc.code {
			t.Errorf("%s: %v, want %q", tc.sql, got, tc.code)
		}
	}
}
