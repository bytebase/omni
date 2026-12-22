package catalog

import (
	"fmt"
	"testing"
)

// TestExclusionElements holds an exclusion constraint's elements to
// PostgreSQL 12.22's and 18.7's answers: ComputeIndexAttrs resolves each
// element in turn, a column or an expression, its collation, its operator
// class, then its operator, which has to take the element's type without a
// run-time coercion (42883), be found alone (42725), commute and be a member
// of the class's family (42809), and only then refuses a system column.
func TestExclusionElements(t *testing.T) {
	const setup = `CREATE TABLE t (a int, s smallint, b text, ch char(3), vc varchar(10), r int4range, p point, tm time, x text COLLATE "C", y text COLLATE "POSIX", v tsvector, f float8, d date, ip inet);
CREATE COLLATION nd (provider = icu, locale = 'und', deterministic = false);
CREATE TABLE tn (b text COLLATE nd);
CREATE DOMAIN dint AS int;
CREATE TABLE td (d dint);
CREATE SCHEMA rel;`
	const notMember = "operator %s is not a member of operator family %q"
	tests := []struct {
		name, sql, code, message string
	}{
		{"not a member of integer_ops", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(integer,integer)", "integer_ops")},
		{"not a member of text_ops", "ALTER TABLE t ADD EXCLUDE USING btree (b WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(text,text)", "text_ops")},
		{"not a member of float_ops", "ALTER TABLE t ADD EXCLUDE USING btree (f WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(double precision,double precision)", "float_ops")},
		{"not a member of datetime_ops", "ALTER TABLE t ADD EXCLUDE USING btree (d WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(date,date)", "datetime_ops")},
		{"varchar not a member of text_ops", "ALTER TABLE t ADD EXCLUDE USING btree (vc WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(text,text)", "text_ops")},
		{"hash not a member", "ALTER TABLE t ADD EXCLUDE USING hash (a WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(integer,integer)", "integer_ops")},
		{"hash not commutative", "ALTER TABLE t ADD EXCLUDE USING hash (a WITH <)", CodeWrongObjectType, "operator <(integer,integer) is not commutative"},
		{"named class not a member", "ALTER TABLE t ADD EXCLUDE USING btree (a int4_ops WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(integer,integer)", "integer_ops")},
		{"varchar equality", "ALTER TABLE t ADD EXCLUDE USING btree (vc WITH =)", "", ""},
		{"smallint equality", "ALTER TABLE t ADD EXCLUDE USING btree (s WITH =)", "", ""},
		{"domain equality", "ALTER TABLE td ADD EXCLUDE USING btree (d WITH =)", "", ""},
		{"run-time coercion", "ALTER TABLE t ADD EXCLUDE USING btree (ch WITH ~~)", CodeUndefinedFunction, "operator requires run-time type coercion: character ~~ character"},
		{"qualified run-time coercion", "ALTER TABLE t ADD EXCLUDE USING btree (ch WITH OPERATOR(pg_catalog.~~))", CodeUndefinedFunction, "operator requires run-time type coercion: character pg_catalog.~~ character"},
		{"qualified equality", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH OPERATOR(pg_catalog.=))", "", ""},
		{"qualified not a member", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH OPERATOR(pg_catalog.<>))", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(integer,integer)", "integer_ops")},
		{"qualified in a schema without it", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH OPERATOR(public.=))", CodeUndefinedFunction, "operator does not exist: integer public.= integer"},
		{"qualified ambiguous", "CREATE OPERATOR rel.=== (LEFTARG = bigint, RIGHTARG = bigint, FUNCTION = int8eq, COMMUTATOR = OPERATOR(rel.===)); CREATE OPERATOR rel.=== (LEFTARG = numeric, RIGHTARG = numeric, FUNCTION = numeric_eq, COMMUTATOR = OPERATOR(rel.===)); ALTER TABLE t ADD EXCLUDE (s WITH OPERATOR(rel.===))", CodeAmbiguousFunction, "operator is not unique: smallint rel.=== smallint"},
		{"ambiguous", "CREATE OPERATOR public.=== (LEFTARG = bigint, RIGHTARG = bigint, FUNCTION = int8eq, COMMUTATOR = OPERATOR(public.===)); CREATE OPERATOR public.=== (LEFTARG = numeric, RIGHTARG = numeric, FUNCTION = numeric_eq, COMMUTATOR = OPERATOR(public.===)); ALTER TABLE t ADD EXCLUDE (s WITH ===)", CodeAmbiguousFunction, "operator is not unique: smallint === smallint"},
		{"qualified one by coercion", "CREATE OPERATOR rel.=== (LEFTARG = bigint, RIGHTARG = bigint, FUNCTION = int8eq, COMMUTATOR = OPERATOR(rel.===)); ALTER TABLE t ADD EXCLUDE USING btree (s WITH OPERATOR(rel.===))", CodeUndefinedFunction, "operator requires run-time type coercion: smallint rel.=== smallint"},
		{"expression's type", "ALTER TABLE t ADD EXCLUDE USING gist ((to_tsvector('simple', b)) WITH @@)", CodeUndefinedFunction, "operator does not exist: tsvector @@ tsvector"},
		{"column after an expression", "ALTER TABLE t ADD EXCLUDE USING btree ((a + 0) WITH =, b WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(text,text)", "text_ops")},
		{"expression not commutative", "ALTER TABLE t ADD EXCLUDE USING btree ((a + 0) WITH <)", CodeWrongObjectType, "operator <(integer,integer) is not commutative"},
		{"expression not a member", "ALTER TABLE t ADD EXCLUDE USING btree ((a + 0) WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(integer,integer)", "integer_ops")},
		{"expression without a default class", "ALTER TABLE t ADD EXCLUDE USING btree ((point(a, a)) WITH ~=)", CodeUndefinedObject, `data type point has no default operator class for access method "btree"`},
		{"expression and column", "ALTER TABLE t ADD EXCLUDE USING btree ((a + 0) WITH =, b WITH =)", "", ""},
		{"column without a default class", "ALTER TABLE t ADD EXCLUDE USING btree (p WITH ~=)", CodeUndefinedObject, `data type point has no default operator class for access method "btree"`},
		{"parenthesized system column without a default class", "ALTER TABLE t ADD EXCLUDE USING btree ((xmin) WITH =)", CodeUndefinedObject, `data type xid has no default operator class for access method "btree"`},
		{"system column without a default class", "ALTER TABLE t ADD EXCLUDE USING btree (xmin WITH =)", CodeUndefinedObject, `data type xid has no default operator class for access method "btree"`},
		{"system column with a class", "ALTER TABLE t ADD EXCLUDE USING hash ((xmin) WITH =)", CodeFeatureNotSupported, "index creation on system columns is not supported"},
		{"ctid", "ALTER TABLE t ADD EXCLUDE USING btree ((ctid) WITH =)", CodeFeatureNotSupported, "index creation on system columns is not supported"},
		{"system column's operator first", "ALTER TABLE t ADD EXCLUDE USING hash ((xmin) WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(xid,xid)", "xid_ops")},
		{"first element first", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH <>, (xmin) WITH =)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(integer,integer)", "integer_ops")},
		{"gist DESC", "ALTER TABLE t ADD EXCLUDE USING gist (r DESC WITH &&)", CodeFeatureNotSupported, `access method "gist" does not support ASC/DESC options`},
		{"btree DESC", "ALTER TABLE t ADD EXCLUDE USING btree (a DESC NULLS FIRST WITH =)", "", ""},
		{"expression without a collation", "ALTER TABLE t ADD EXCLUDE USING btree ((x || y) WITH =)", CodeIndeterminateCollation, "could not determine which collation to use for index expression"},
		{"expression with COLLATE", `ALTER TABLE t ADD EXCLUDE USING btree ((x || y) COLLATE "C" WITH =)`, "", ""},
		{"pattern class under a nondeterministic collation", "ALTER TABLE tn ADD EXCLUDE USING btree (b text_pattern_ops WITH =)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"pattern class under COLLATE C", `ALTER TABLE tn ADD EXCLUDE USING btree (b COLLATE "C" text_pattern_ops WITH =)`, "", ""},
		{"pattern class not a member", "ALTER TABLE tn ADD EXCLUDE USING btree (b text_pattern_ops WITH <>)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(text,text)", "text_pattern_ops")},
		{"user operator added to a built-in family", "CREATE FUNCTION f_rr(int4range, int4range) RETURNS boolean IMMUTABLE LANGUAGE sql AS 'SELECT $1 && $2'; CREATE OPERATOR &&& (LEFTARG = int4range, RIGHTARG = int4range, FUNCTION = f_rr, COMMUTATOR = OPERATOR(&&&)); ALTER OPERATOR FAMILY range_ops USING gist ADD OPERATOR 40 &&& (int4range, int4range); ALTER TABLE t ADD EXCLUDE USING gist (r WITH &&&)", "", ""},
		{"operator not returning boolean", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH +)", CodeWrongObjectType, fmt.Sprintf(notMember, "+(integer,integer)", "integer_ops")},
		{"missing operator", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH ===)", CodeUndefinedFunction, "operator does not exist: integer === integer"},
		{"CREATE TABLE expression's type", "CREATE TABLE t2 (b text, EXCLUDE USING gist ((to_tsvector('simple', b)) WITH @@))", CodeUndefinedFunction, "operator does not exist: tsvector @@ tsvector"},
		{"INCLUDE after an expression", "ALTER TABLE t ADD EXCLUDE USING btree ((a + 0) WITH =) INCLUDE (b)", "", ""},
		{"spgist inet equality", "ALTER TABLE t ADD EXCLUDE USING spgist (ip WITH =)", "", ""},
		{"gist range equality", "ALTER TABLE t ADD EXCLUDE USING gist (r WITH =)", "", ""},
		{"gist point same", "ALTER TABLE t ADD EXCLUDE USING gist (p WITH ~=)", "", ""},
		{"btree when no access method is named", "CREATE TABLE z (r int4range, EXCLUDE (r WITH &&))", CodeWrongObjectType, fmt.Sprintf(notMember, "&&(anyrange,anyrange)", "range_ops")},
		{"btree equality when no access method is named", "CREATE TABLE z (a int, EXCLUDE (a WITH =))", "", ""},
		{"missing column after an operator", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH <>, nosuch WITH =)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(integer,integer)", "integer_ops")},
		{"missing INCLUDE column after an operator", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH <>) INCLUDE (nosuch)", CodeWrongObjectType, fmt.Sprintf(notMember, "<>(integer,integer)", "integer_ops")},
		{"INCLUDE system column", "ALTER TABLE t ADD EXCLUDE USING btree (a WITH =) INCLUDE (xmin)", CodeFeatureNotSupported, "index creation on system columns is not supported"},
		{"shell commutator", "CREATE OPERATOR === (LEFTARG = int, RIGHTARG = int, PROCEDURE = int4eq, COMMUTATOR = ====); ALTER TABLE t ADD EXCLUDE USING btree (a WITH ====)", CodeWrongObjectType, ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if tt.code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, tt.code)
				if e, ok := err.(*Error); tt.message != "" && ok && e.Message != tt.message {
					t.Fatalf("message: got %q, want %q", e.Message, tt.message)
				}
			})
		}
	}
}
