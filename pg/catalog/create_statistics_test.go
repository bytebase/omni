package catalog

import "testing"

// TestCreateStatisticsElements holds CREATE STATISTICS to the answers of
// PostgreSQL 12.22, 13.23, 14.20 and 18.7 (and the DDL corpus's cst.create
// rows) on the columns and expressions a statistics object is defined on.
// From 14 expressions are analyzed, two equal ones are refused (42701), and
// an expression in multivariate statistics needs a type with a default btree
// operator class (0A000). Before, anything but a simple column reference is
// refused unread (0A000), the columns are counted as they are read, and their
// number and duplicates are checked before the statistics kinds. On every
// release a column needs a type with a default btree operator class.
func TestCreateStatisticsElements(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE TABLE s.t (a integer, b text, c text, p point, x xml, j json, jb jsonb, pa point[], ia integer[]);
CREATE TYPE s.en AS ENUM ('x');
CREATE TYPE s.comp_p AS (q point);
CREATE TYPE s.comp_i AS (q integer);
CREATE DOMAIN s.d_point AS point;
ALTER TABLE s.t ADD COLUMN en s.en, ADD COLUMN cp s.comp_p, ADD COLUMN ci s.comp_i, ADD COLUMN dp s.d_point, ADD COLUMN r int4range, ADD COLUMN tid_c tid;
CREATE VIEW s.v AS SELECT a, b FROM s.t;`
	const ok = "ok"
	tests := []struct {
		sql string
		// before14 is 12's and 13's answer, from14 14's and 18's: a
		// SQLSTATE or ok.
		before14, from14 string
	}{
		{"CREATE STATISTICS s.st ON a, (a) FROM s.t", CodeDuplicateColumn, CodeDuplicateColumn},
		{"CREATE STATISTICS s.st ON (a), b FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON (a + 1), (a + 1) FROM s.t", CodeFeatureNotSupported, CodeDuplicateColumn},
		{"CREATE STATISTICS s.st ON (a + 1), (1 + a) FROM s.t", CodeFeatureNotSupported, ok},
		{"CREATE STATISTICS s.st ON (a::bigint), (a::int8) FROM s.t", CodeFeatureNotSupported, CodeDuplicateColumn},
		{"CREATE STATISTICS s.st ON (p), a FROM s.t", CodeFeatureNotSupported, CodeFeatureNotSupported},
		{"CREATE STATISTICS s.st ON (point(a, a)) FROM s.t", CodeFeatureNotSupported, ok},
		{"CREATE STATISTICS s.st ON a, x FROM s.t", CodeFeatureNotSupported, CodeFeatureNotSupported},
		{"CREATE STATISTICS s.st ON a, j FROM s.t", CodeFeatureNotSupported, CodeFeatureNotSupported},
		{"CREATE STATISTICS s.st ON a, jb FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON a, pa FROM s.t", CodeFeatureNotSupported, CodeFeatureNotSupported},
		{"CREATE STATISTICS s.st ON a, ia FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON a, en FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON a, cp FROM s.t", CodeFeatureNotSupported, CodeFeatureNotSupported},
		{"CREATE STATISTICS s.st ON a, ci FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON a, dp FROM s.t", CodeFeatureNotSupported, CodeFeatureNotSupported},
		{"CREATE STATISTICS s.st ON a, r FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON a, tid_c FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON a, (x::text::xml) FROM s.t", CodeFeatureNotSupported, CodeFeatureNotSupported},
		{"CREATE STATISTICS s.st ON a, (b::varchar) FROM s.t", CodeFeatureNotSupported, ok},
		{"CREATE STATISTICS s.st ON lower(b), a FROM s.t", CodeFeatureNotSupported, ok},
		{"CREATE STATISTICS s.st ON (t.a), b FROM s.t", CodeFeatureNotSupported, ok},
		{"CREATE STATISTICS s.st ON a, (no_such + 1) FROM s.t", CodeFeatureNotSupported, CodeUndefinedColumn},
		{"CREATE STATISTICS s.st ON (a + 1), no_such FROM s.t", CodeFeatureNotSupported, CodeUndefinedColumn},
		{"CREATE STATISTICS s.st ON a, a, p FROM s.t", CodeFeatureNotSupported, CodeFeatureNotSupported},
		{"CREATE STATISTICS s.st (histogram) ON a FROM s.t", CodeInvalidObjectDefinition, CodeSyntaxError},
		{"CREATE STATISTICS s.st (histogram) ON a, a FROM s.t", CodeDuplicateColumn, CodeSyntaxError},
		{"CREATE STATISTICS s.st ON a, b, c, j, jb, ia, en, ci, r, p FROM s.t", CodeFeatureNotSupported, CodeTooManyColumns},
		{"CREATE STATISTICS s.st ON (a + 1), b FROM s.v", CodeWrongObjectType, CodeWrongObjectType},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			v    Version
			want string
		}{{PG12, tt.before14}, {PG13, tt.before14}, {PG14, tt.from14}, {PG18, tt.from14}} {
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

// TestCreateStatisticsMadeDefaultBtreeClass holds CREATE STATISTICS to
// PostgreSQL 12.22's and 18.7's answers on a type a default btree operator
// class was made for with CREATE OPERATOR CLASS, whose members are not named
// < or >: the class orders the type, its arrays and the composites holding
// it.
func TestCreateStatisticsMadeDefaultBtreeClass(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE TABLE s.t (a integer, p point, pa point[]);
CREATE TYPE s.comp_p AS (q point);
ALTER TABLE s.t ADD COLUMN cp s.comp_p;
CREATE FUNCTION s.pcmp(point, point) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 0';
CREATE OPERATOR CLASS s.point_ops DEFAULT FOR TYPE point USING btree AS OPERATOR 1 <<, OPERATOR 3 ~=, OPERATOR 5 >>, FUNCTION 1 s.pcmp(point, point);`
	const ok = "ok"
	tests := []struct {
		sql        string
		pg12, pg18 string
	}{
		{"CREATE STATISTICS s.st ON a, p FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON a, (p) FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON a, (point(a, a)) FROM s.t", CodeFeatureNotSupported, ok},
		{"CREATE STATISTICS s.st ON a, pa FROM s.t", ok, ok},
		{"CREATE STATISTICS s.st ON a, cp FROM s.t", ok, ok},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			v    Version
			want string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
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

// TestCreateStatisticsBtreeStrategyAndSyntax holds CREATE STATISTICS to
// PostgreSQL 14.20's and 18.7's answers: a default btree class made for a
// type orders it only once its family has strategy 1, which ALTER OPERATOR
// FAMILY may add; and a function called in SQL's own syntax equals the
// same call written as a function.
func TestCreateStatisticsBtreeStrategyAndSyntax(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE TABLE s.t (a integer, b text, p point);
CREATE FUNCTION s.pcmp(point, point) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 0';
CREATE OPERATOR CLASS s.point_ops DEFAULT FOR TYPE point USING btree AS OPERATOR 3 ~=, FUNCTION 1 s.pcmp(point, point);`
	const ok = "ok"
	tests := []struct {
		sql  string
		want string
	}{
		{"CREATE STATISTICS s.st ON a, p FROM s.t", CodeFeatureNotSupported},
		{"CREATE VIEW s.v AS SELECT p FROM s.t ORDER BY p", CodeUndefinedFunction},
		{"ALTER OPERATOR FAMILY s.point_ops USING btree ADD OPERATOR 1 << (point, point); CREATE STATISTICS s.st ON a, p FROM s.t", ok},
		{"CREATE STATISTICS s.st ON (substring(b FROM 1)), (pg_catalog.substring(b, 1)) FROM s.t", CodeDuplicateColumn},
		{"CREATE STATISTICS s.st ON (substring(b FROM 1)), (substring(b, 1)) FROM s.t", CodeDuplicateColumn},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG14, PG18} {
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
				t.Errorf("%d %s: got %s (%v), want %s", v, tt.sql, got, err, tt.want)
			}
		}
	}
}
