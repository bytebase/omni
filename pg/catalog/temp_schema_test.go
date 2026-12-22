package catalog

import (
	"fmt"
	"testing"
)

// TestTempSchema holds temporary objects to PostgreSQL 12.22's and 18.7's
// answers (and the DDL corpus's, ct.create.temp_schema and the rows beside
// it): a temporary relation lives in pg_temp, which the first object created
// in it makes and a refused statement leaves unmade, and temporary and other
// relations do not mix.
func TestTempSchema(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE TABLE s.t (a int);
CREATE TABLE s.pk (a int PRIMARY KEY);`
	tests := []struct {
		name, sql string
		// pg12 is PostgreSQL 12's answer where it differs from 18's.
		code, pg12 string
	}{
		{name: "create in pg_temp", sql: "CREATE TABLE pg_temp.t (a int)"},
		{name: "temporary in a permanent schema", sql: "CREATE TEMPORARY TABLE s.t2 (a int)", code: CodeInvalidTableDefinition},
		{name: "unlogged in pg_temp", sql: "CREATE UNLOGGED TABLE pg_temp.t (a int)", code: CodeInvalidTableDefinition},
		{name: "index on a temporary table", sql: "CREATE TEMP TABLE tt (a int); CREATE INDEX ON pg_temp.tt (a)"},
		{name: "function and domain in pg_temp", sql: "CREATE FUNCTION pg_temp.f() RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE DOMAIN pg_temp.d AS int"},
		{name: "sequence in pg_temp", sql: "CREATE SEQUENCE pg_temp.sq"},
		{name: "permanent foreign key to a temporary table", sql: "CREATE TEMP TABLE tt (a int PRIMARY KEY); CREATE TABLE s.p (a int REFERENCES pg_temp.tt (a))", code: CodeInvalidTableDefinition},
		{name: "temporary foreign key to a permanent table", sql: "CREATE TEMP TABLE t2 (a int REFERENCES s.pk (a))", code: CodeInvalidTableDefinition},
		{name: "temporary child of a permanent table", sql: "CREATE TEMP TABLE c () INHERITS (s.t)"},
		{name: "permanent child of a temporary table", sql: "CREATE TEMP TABLE tt (a int); CREATE TABLE s.c2 () INHERITS (pg_temp.tt)", code: CodeWrongObjectType},
		{name: "temporary partition of a permanent table", sql: "CREATE TABLE s.pp (a int) PARTITION BY RANGE (a); CREATE TEMP TABLE pc PARTITION OF s.pp FOR VALUES FROM (0) TO (10)", code: CodeWrongObjectType},
		{name: "set logged on a temporary table", sql: "CREATE TEMP TABLE tt (a int); ALTER TABLE pg_temp.tt SET LOGGED", code: CodeInvalidTableDefinition},
		{name: "set schema into pg_temp", sql: "ALTER TABLE s.t SET SCHEMA pg_temp", code: CodeFeatureNotSupported},
		{name: "set schema out of pg_temp", sql: "CREATE TEMP TABLE tt (a int); ALTER TABLE pg_temp.tt SET SCHEMA s", code: CodeFeatureNotSupported},
		{name: "materialized view on a temporary table", sql: "CREATE TEMP TABLE tt (a int); CREATE MATERIALIZED VIEW s.mv AS SELECT a FROM pg_temp.tt", code: CodeFeatureNotSupported},
		{name: "materialized view in pg_temp", sql: "CREATE MATERIALIZED VIEW pg_temp.mv AS SELECT 1 AS a", pg12: CodeInsufficientPrivilege},
		{name: "temporary identity sequence in a permanent schema", sql: "CREATE TEMP TABLE t3 (a int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME s.seq))", code: CodeInvalidTableDefinition, pg12: CodeUndefinedTable},
		{name: "explicit pg_temp before any temporary object", sql: "DROP TABLE pg_temp.x", code: CodeUndefinedSchema},
		{name: "view made in pg_temp through the search path", sql: "SET search_path = pg_temp, public; CREATE VIEW v AS SELECT 1 AS a; CREATE MATERIALIZED VIEW s.mv AS SELECT * FROM v", code: CodeFeatureNotSupported},
		{name: "table made in pg_temp through the search path", sql: "SET search_path = pg_temp, public; CREATE TABLE t2 (a int); CREATE MATERIALIZED VIEW s.mv AS SELECT * FROM t2", code: CodeFeatureNotSupported},
		{name: "lookup passes over a temporary schema not made", sql: "CREATE TYPE public.e AS ENUM ('x'); SET search_path = pg_temp, public; ALTER TYPE e ADD VALUE 'y'; DROP TYPE e; CREATE TYPE public.e AS ENUM ('z')"},
		{name: "cross-database type in pg_temp", sql: "CREATE TABLE pg_temp.t (a other.pg_catalog.int4)", code: CodeFeatureNotSupported},
		{name: "cross-database type through the search path", sql: "SET search_path = pg_temp, public; CREATE TABLE t (a other.pg_catalog.int4)", code: CodeFeatureNotSupported},
		{name: "temporary in a permanent schema before nested names", sql: "CREATE TEMP TABLE s.t2 (a other.pg_catalog.int4)", code: CodeInvalidTableDefinition},
		{name: "collation into pg_temp", sql: `CREATE COLLATION s.c FROM "C"; ALTER COLLATION s.c SET SCHEMA pg_temp`, code: CodeFeatureNotSupported},
		{name: "operator into pg_temp", sql: "CREATE FUNCTION s.f(int, int) RETURNS bool LANGUAGE sql AS 'SELECT true'; CREATE OPERATOR s.=== (LEFTARG = int, RIGHTARG = int, FUNCTION = s.f); ALTER OPERATOR s.=== (int, int) SET SCHEMA pg_temp", code: CodeFeatureNotSupported},
		{name: "operator family into pg_temp", sql: "CREATE OPERATOR FAMILY s.fam USING btree; ALTER OPERATOR FAMILY s.fam USING btree SET SCHEMA pg_temp", code: CodeFeatureNotSupported},
		{name: "operator class into pg_temp", sql: "CREATE OPERATOR CLASS s.cls FOR TYPE int4 USING hash AS OPERATOR 1 =, FUNCTION 1 hashint4(int4); ALTER OPERATOR CLASS s.cls USING hash SET SCHEMA pg_temp", code: CodeFeatureNotSupported},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				c.databaseName = "app"
				execSQL(t, c, setup)
				want := tt.code
				if v == PG12 && tt.pg12 != "" {
					want = tt.pg12
				}
				err := execSQLErr(c, tt.sql)
				if want == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, want)
			})
		}
	}

	t.Run("a temporary relation lives in pg_temp", func(t *testing.T) {
		c := New()
		execSQL(t, c, "CREATE TABLE pg_temp.t (a int); CREATE TEMP TABLE u (a serial)")
		for _, name := range []string{"t", "u"} {
			rel := c.GetRelation("pg_temp", name)
			if rel == nil || rel.Persistence != 't' {
				t.Fatalf("pg_temp.%s: %+v", name, rel)
			}
		}
		if seq := c.schemaByName["pg_temp"].Sequences["u_a_seq"]; seq == nil || seq.Persistence != 't' {
			t.Fatalf("pg_temp.u_a_seq: %+v", seq)
		}
	})

	t.Run("a refused statement leaves no temporary schema", func(t *testing.T) {
		c := New()
		assertCode(t, execSQLErr(c, "CREATE TABLE pg_temp.t (a nosuchtype)"), CodeUndefinedObject)
		assertCode(t, execSQLErr(c, "DROP TABLE pg_temp.x"), CodeUndefinedSchema)
		// Exec declares a replaceable function ahead of its statement.
		results, err := c.Exec("CREATE OR REPLACE FUNCTION pg_temp.f() RETURNS nosuchtype LANGUAGE sql AS 'SELECT 1'", nil)
		if err != nil || len(results) != 1 {
			t.Fatalf("Exec: %v %+v", err, results)
		}
		assertCode(t, results[0].Error, CodeUndefinedObject)
		assertCode(t, execSQLErr(c, "DROP TABLE pg_temp.x"), CodeUndefinedSchema)
	})
}
