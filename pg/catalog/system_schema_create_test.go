package catalog

import "testing"

// TestRelationInSystemSchema holds the creation of a relation in pg_catalog
// or pg_toast to PostgreSQL 12.22's and 18.7's answers (and the DDL corpus's
// rows): a table, view, materialized view, table created AS, sequence,
// foreign table, composite type, partition, or the sequence of a serial or
// identity column, is refused (42501) once every other check of its
// creation has passed, while an index on a user table moved into pg_catalog
// is made, as is a relation in pg_temp, and CREATE OR REPLACE VIEW replaces a
// system view.
func TestRelationInSystemSchema(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE TABLE s.t (a integer);
CREATE TABLE s.pt (a integer) PARTITION BY LIST (a);
CREATE TABLE s.ut (a integer);
ALTER TABLE s.ut SET SCHEMA pg_catalog;
CREATE FOREIGN DATA WRAPPER w;
CREATE SERVER srv FOREIGN DATA WRAPPER w;`
	const ok = "ok"
	tests := []struct {
		sql string
		// want is the SQLSTATE PostgreSQL 12.22 and 18.7 answer, or ok.
		want string
	}{
		{"CREATE TABLE pg_catalog.tt (a integer)", CodeInsufficientPrivilege},
		{"CREATE TABLE pg_toast.tt (a integer)", CodeInsufficientPrivilege},
		{"CREATE TABLE pg_catalog.tt (a serial)", CodeInsufficientPrivilege},
		{"CREATE TABLE pg_catalog.tt (LIKE s.t)", CodeInsufficientPrivilege},
		{"CREATE TABLE pg_catalog.pt1 PARTITION OF s.pt FOR VALUES IN (1)", CodeInsufficientPrivilege},
		{"CREATE TABLE pg_catalog.int4 (a integer)", CodeDuplicateObject},
		{"CREATE TABLE pg_temp.tt (a integer)", ok},
		{"CREATE TABLE s.t2 (a integer GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME pg_catalog.sq))", CodeInsufficientPrivilege},
		{"ALTER TABLE s.t ADD COLUMN b integer GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME pg_catalog.sq)", CodeInsufficientPrivilege},
		{"ALTER TABLE pg_catalog.ut ADD COLUMN b serial", CodeInsufficientPrivilege},
		{"ALTER TABLE pg_catalog.ut ADD COLUMN b integer GENERATED ALWAYS AS IDENTITY", CodeInsufficientPrivilege},
		{"CREATE INDEX ON pg_catalog.ut (a)", ok},
		{"CREATE SEQUENCE pg_catalog.sq", CodeInsufficientPrivilege},
		{"CREATE SEQUENCE pg_catalog.sq INCREMENT 0", CodeInvalidParameterValue},
		{"CREATE VIEW pg_catalog.vv AS SELECT 1 AS a", CodeInsufficientPrivilege},
		{"CREATE VIEW pg_toast.vv AS SELECT 1 AS a", CodeInsufficientPrivilege},
		{"CREATE VIEW pg_catalog.vv AS SELECT no_such_col FROM s.t", CodeUndefinedColumn},
		{"CREATE OR REPLACE VIEW pg_catalog.pg_roles AS SELECT * FROM pg_catalog.pg_roles", ok},
		{"CREATE MATERIALIZED VIEW pg_catalog.mv AS SELECT 1 AS a", CodeInsufficientPrivilege},
		{"CREATE TABLE pg_catalog.ct AS SELECT 1 AS a", CodeInsufficientPrivilege},
		{"CREATE TYPE pg_catalog.ct AS (a integer)", CodeInsufficientPrivilege},
		{"CREATE TYPE pg_catalog.int4 AS (a integer)", CodeDuplicateObject},
		{"CREATE FOREIGN TABLE pg_catalog.ft (a integer) SERVER srv", CodeInsufficientPrivilege},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, setup)
			err := execSQLErr(c, tt.sql)
			got := sqlstate(err)
			switch {
			case err == nil:
				got = ok
			case got == "":
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("%d %s: got %s, want %s", v, tt.sql, got, tt.want)
			}
		}
	}

	// From 13, a superuser may turn allow_system_table_mods on, which lets
	// the relation be created.
	c := NewWithVersion(PG18)
	execSQL(t, c, "SET allow_system_table_mods = on")
	if err := execSQLErr(c, "CREATE TABLE pg_catalog.tt (a integer)"); err != nil {
		t.Errorf("allow_system_table_mods on: %v", err)
	}
}
