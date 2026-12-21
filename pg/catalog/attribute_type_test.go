package catalog

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestCheckAttributeType holds the types a column, a composite type's
// attribute, an index expression and a statistics expression may have to
// PostgreSQL 12.22's and 18.7's answers (and the DDL corpus's rows of
// CheckAttributeType and CheckAttributeNamesTypes): no pseudo-type, record
// and record[] among them; no composite type a value would make a member of
// itself, through an array or another composite; no system column's name in
// a relation that has system columns; and, for a statistics expression, a
// collatable type only with a collation. A new relation's columns are
// checked before its name is found taken, OR REPLACE VIEW of a table refuses
// the table first, and ALTER COLUMN TYPE checks the new type before it finds
// the view that reads the column.
func TestCheckAttributeType(t *testing.T) {
	const setup = `CREATE TYPE pair AS (x int, y int);
CREATE TABLE s (a int, b int, c text COLLATE "C", d text COLLATE "POSIX");
CREATE TYPE c1 AS (a int);
CREATE VIEW v AS SELECT 1 AS a;
CREATE FOREIGN DATA WRAPPER w;
CREATE SERVER sv FOREIGN DATA WRAPPER w;
CREATE TYPE wrap AS (x s);
CREATE VIEW sv1 AS SELECT a FROM s;`
	const ok = "ok"
	// unchecked marks a release the case does not hold omni to.
	const unchecked = ""
	tests := []struct {
		sql string
		// pg18 and pg12 are each release's SQLSTATE, or ok.
		pg18, pg12 string
	}{
		{"CREATE TABLE n (a record)", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE TABLE n (a record[])", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE TABLE n (a anyarray)", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE TABLE n (a int, ctid int)", CodeDuplicateColumn, CodeDuplicateColumn},
		{"CREATE TABLE n (oid int)", ok, ok},
		{"CREATE FOREIGN TABLE n (ctid int) SERVER sv", CodeDuplicateColumn, CodeDuplicateColumn},
		{"CREATE TYPE n AS (ctid int, a anyelement)", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE TYPE n AS (ctid int)", ok, ok},
		{"CREATE TABLE s (a anyelement)", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE TABLE n AS SELECT ROW(1, 2) AS r", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE TABLE n AS SELECT 1 AS xmin", CodeDuplicateColumn, CodeDuplicateColumn},
		{"CREATE TABLE n (x) AS SELECT a, b FROM s", ok, ok},
		{"CREATE TABLE n (x, y, z) AS SELECT a, b FROM s", CodeSyntaxError, CodeSyntaxError},
		{"CREATE MATERIALIZED VIEW n AS SELECT 1 AS xmin", CodeDuplicateColumn, CodeDuplicateColumn},
		{"CREATE MATERIALIZED VIEW n AS SELECT ROW(1, 2) AS r", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE MATERIALIZED VIEW n (x) AS SELECT a, b FROM s", ok, ok},
		{"ALTER TABLE s ADD COLUMN e anyelement", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"ALTER TABLE s ADD COLUMN e s", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"ALTER TABLE s ADD COLUMN e s[]", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"ALTER TABLE s ADD COLUMN e wrap", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"ALTER TABLE s ADD COLUMN e pair", ok, ok},
		{"ALTER TYPE c1 ADD ATTRIBUTE b c1", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"ALTER TYPE c1 ALTER ATTRIBUTE a TYPE c1", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"ALTER TABLE s ALTER COLUMN b TYPE s USING NULL", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"ALTER TABLE s ALTER COLUMN a TYPE anyelement", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"ALTER TABLE s ALTER COLUMN a TYPE bigint", CodeFeatureNotSupported, CodeFeatureNotSupported},
		{"ALTER TABLE s ALTER COLUMN a TYPE point", CodeDatatypeMismatch, CodeDatatypeMismatch},
		{"ALTER TABLE s ALTER COLUMN a TYPE no_such_type", CodeUndefinedObject, CodeUndefinedObject},
		{"CREATE OR REPLACE VIEW s AS SELECT ROW(1, 2) AS r", CodeWrongObjectType, CodeWrongObjectType},
		{"CREATE VIEW v AS SELECT ROW(1, 2) AS r", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE OR REPLACE VIEW v AS SELECT 1 AS a, ROW(1, 2) AS r", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE OR REPLACE VIEW v AS SELECT 1 AS a, NULL::v[] AS b", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE OR REPLACE VIEW v AS SELECT 1 AS a, NULL::pair AS b", ok, ok},
		{"CREATE VIEW n AS SELECT ARRAY[ROW(1, 2)] AS r", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE VIEW n AS SELECT a AS ctid FROM s", ok, ok},
		{"CREATE INDEX ON s ((ROW(a, b)))", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE INDEX ON s ((ARRAY[ROW(a, b)]))", CodeInvalidTableDefinition, CodeInvalidTableDefinition},
		{"CREATE INDEX ON s (((ROW(a, b)::pair)))", ok, ok},
		// Before 14 a statistics object is defined on columns alone, and
		// PostgreSQL refuses an expression (0A000), which the catalog does not.
		{"CREATE STATISTICS st ON (ROW(a, b)) FROM s", CodeInvalidTableDefinition, unchecked},
		{"CREATE STATISTICS st ON (c || d), a FROM s", CodeInvalidTableDefinition, unchecked},
		{"CREATE STATISTICS st ON (ARRAY[c || d]) FROM s", CodeInvalidTableDefinition, unchecked},
		{"CREATE STATISTICS st ON (c || 'x'), a FROM s", ok, unchecked},
		{"CREATE STATISTICS st ON ((ROW(a, b)::pair)) FROM s", ok, unchecked},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			v    Version
			want string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
			if r.want == unchecked {
				continue
			}
			c := NewWithVersion(r.v)
			execSQL(t, c, setup)
			err := execSQLErr(c, tt.sql)
			got := sqlstate(err)
			switch {
			case err == nil:
				got = ok
			case got == "":
				got = err.Error()
			}
			if got != r.want {
				t.Errorf("%d %s: got %s (%v), want %s", r.v, tt.sql, got, err, r.want)
			}
		}
	}
}

// TestCheckAttributeTypeSharedComposites checks composites of composites
// that share their attributes' types, each type twice the one below, so a
// walk of every path to a type would take 2^40 steps. Each type's
// attributes are checked once, and a member of itself is still found at the
// bottom: PostgreSQL 12.22 and 18.7 accept the table and refuse both
// attributes, for t0..t3, with 42P16.
func TestCheckAttributeTypeSharedComposites(t *testing.T) {
	const depth = 40
	var b strings.Builder
	b.WriteString("CREATE TYPE t0 AS (x int);\n")
	for i := 1; i <= depth; i++ {
		fmt.Fprintf(&b, "CREATE TYPE t%d AS (a t%d, b t%d);\n", i, i-1, i-1)
	}
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, b.String())
		execSQL(t, c, fmt.Sprintf("CREATE TABLE r (c t%d, d t%d[]);", depth, depth))
		for _, tt := range []struct{ sql, msg string }{
			{fmt.Sprintf("ALTER TYPE t0 ADD ATTRIBUTE z t%d;", depth), "composite type t0 cannot be made a member of itself"},
			{fmt.Sprintf("ALTER TYPE t1 ADD ATTRIBUTE z t%d[];", depth), "composite type t1 cannot be made a member of itself"},
		} {
			err := execSQLErr(c, tt.sql)
			var e *Error
			if !errors.As(err, &e) || e.Code != CodeInvalidTableDefinition || e.Message != tt.msg {
				t.Errorf("%d %s: got %v, want 42P16 %s", v, tt.sql, err, tt.msg)
			}
		}
	}
}
