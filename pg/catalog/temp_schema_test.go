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
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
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
	})
}
