package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestOperatorConstructs holds the constructs built on an operator to
// PostgreSQL 12.22's and 18.7's answers, as a query and as a column
// DEFAULT: how an operator is chosen and refused (op_error), the checks
// make_op, make_scalar_array_op, NULLIF, IS DISTINCT FROM and a row
// comparison make of the operator they find, and coerce_to_boolean's and
// coerce_to_specific_type's refusal of an argument that returns a set.
func TestOperatorConstructs(t *testing.T) {
	const setup = `CREATE SCHEMA fn; CREATE SCHEMA ty; CREATE SCHEMA s1; CREATE SCHEMA s2;
CREATE TABLE t (a int, b text);
CREATE DOMAIN ty.d_int AS integer;
CREATE FUNCTION fn.f_int(ty.d_int, ty.d_int) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE OPERATOR fn.= (LEFTARG = ty.d_int, RIGHTARG = ty.d_int, FUNCTION = fn.f_int);
CREATE DOMAIN ty.d_srf AS integer;
CREATE FUNCTION fn.f_srf(ty.d_srf, ty.d_srf) RETURNS SETOF boolean LANGUAGE sql AS $$ SELECT true $$;
CREATE OPERATOR fn.= (LEFTARG = ty.d_srf, RIGHTARG = ty.d_srf, FUNCTION = fn.f_srf);
CREATE OPERATOR fn.~# (RIGHTARG = cstring, FUNCTION = internal_in);
CREATE OPERATOR s1.=== (LEFTARG = int8, RIGHTARG = int8, FUNCTION = int8eq);
CREATE OPERATOR s2.=== (LEFTARG = int8, RIGHTARG = int8, FUNCTION = int8eq);
CREATE DOMAIN ia AS int[];
SET search_path = fn, public;`
	tests := []struct {
		name, sql string
		pg12      string // the code on 12, when it differs from 18's
		code      string // "" for success
		message   string
	}{
		// op_error: no candidate is 42883, more than one undecided 42725.
		{name: "ambiguous operator", sql: "SELECT '1' + '1'", code: CodeAmbiguousFunction, message: "operator is not unique: unknown + unknown"},
		{name: "ambiguous operator in DEFAULT", sql: "CREATE TABLE x (c int DEFAULT ('1' + '1'))", code: CodeAmbiguousFunction},
		{name: "ambiguous prefix operator", sql: "SELECT - '1'", code: CodeAmbiguousFunction, message: "operator is not unique: - unknown"},
		{name: "prefix operator of an unknown literal", sql: "SELECT @ '1'"},
		{name: "missing prefix operator", sql: "SELECT - 'x'::text", code: CodeUndefinedFunction, message: "operator does not exist: - text"},
		{name: "prefix operator by coercion", sql: "SELECT |/ 25"},
		{name: "prefix operator of a domain", sql: "SELECT - 1::ty.d_int"},
		{name: "operator hidden by the search path", sql: "SET search_path = s1, s2; SELECT 1 === 1"},
		// make_op refuses internal from 14; before, a DEFAULT refuses its type.
		{name: "prefix operator returning internal", sql: "CREATE TABLE x (c int DEFAULT (OPERATOR(fn.~#) 'x'))", pg12: CodeDatatypeMismatch, code: CodeFeatureNotSupported, message: `functions returning type "internal" cannot be called explicitly`},
		// A set-returning operator is placed as a set-returning call is.
		{name: "set-returning operator", sql: "SELECT 1::ty.d_srf = 1::ty.d_srf"},
		{name: "set-returning operator in DEFAULT", sql: "CREATE TABLE x (c boolean DEFAULT (1::ty.d_srf = 1::ty.d_srf))", code: CodeFeatureNotSupported},
		{name: "set-returning operator in WHERE", sql: "SELECT 1 FROM t WHERE 1::ty.d_srf = 1::ty.d_srf", code: CodeFeatureNotSupported},
		// make_scalar_array_op.
		{name: "ANY of no array", sql: "SELECT 1 = ANY (1)", code: CodeWrongObjectType, message: "op ANY/ALL (array) requires array on right side"},
		{name: "ANY of an operator yielding integer", sql: "SELECT 1 + ANY (ARRAY[1])", code: CodeWrongObjectType, message: "op ANY/ALL (array) requires operator to yield boolean"},
		{name: "ANY of a set-returning operator", sql: "SELECT 1::ty.d_srf OPERATOR(fn.=) ANY (ARRAY[1::ty.d_srf])", code: CodeWrongObjectType, message: "op ANY/ALL (array) requires operator not to return a set"},
		{name: "ANY of an operator taking an array", sql: `SELECT '{}'::jsonb ?| ANY ('{"a"}')`, code: CodeUndefinedObject, message: "could not find array type for data type text[]"},
		{name: "ANY of an array of arrays", sql: `SELECT '{}'::jsonb ?| ANY (ARRAY[ARRAY['a']])`, code: CodeUndefinedFunction, message: "operator does not exist: jsonb ?| text"},
		{name: "IN list of a set-returning operator", sql: "SELECT 1::ty.d_srf IN (1::ty.d_srf, 2::ty.d_srf)", code: CodeWrongObjectType},
		{name: "IN list of an operator yielding integer", sql: "SELECT 1::ty.d_int IN (1::ty.d_int, 2::ty.d_int)", code: CodeWrongObjectType},
		{name: "ANY of two unknown literals", sql: "SELECT 'a' = ANY ('{a}')"},
		{name: "ANY of a domain over an array", sql: "SELECT 1 = ANY ('{1}'::public.ia)"},
		{name: "ANY of a polymorphic operator", sql: "SELECT int4range(1, 5) @> ANY (ARRAY[1, 2])"},
		// IN compared item by item makes each comparison boolean.
		{name: "IN item of an operator yielding integer", sql: "SELECT 1::ty.d_int IN (1::ty.d_int)", code: CodeDatatypeMismatch, message: "argument of IN must be type boolean, not type integer"},
		{name: "IN item compared with a set", sql: "SELECT generate_series(1, 3) IN (1)", code: CodeDatatypeMismatch, message: "argument of IN must not return a set"},
		{name: "IN item compared with a set to a column", sql: "SELECT generate_series(1, 3) IN (a) FROM t", code: CodeDatatypeMismatch},
		{name: "IN list compared with a set", sql: "SELECT generate_series(1, 3) IN (1, 2)"},
		// NULLIF and IS DISTINCT FROM.
		{name: "NULLIF of an operator yielding integer", sql: "SELECT NULLIF(1::ty.d_int, 1::ty.d_int)", code: CodeDatatypeMismatch, message: "NULLIF requires = operator to yield boolean"},
		{name: "NULLIF of a set-returning operator", sql: "SELECT NULLIF(1::ty.d_srf, 1::ty.d_srf)", code: CodeDatatypeMismatch, message: "NULLIF must not return a set"},
		{name: "NULLIF of a set-returning operator in DEFAULT", sql: "CREATE TABLE x (c int DEFAULT NULLIF(1::ty.d_srf, 1::ty.d_srf))", code: CodeFeatureNotSupported},
		{name: "NULLIF of a set", sql: "SELECT NULLIF(generate_series(1, 2), 1)"},
		{name: "IS DISTINCT FROM an operator yielding integer", sql: "SELECT 1::ty.d_int IS DISTINCT FROM 1::ty.d_int", code: CodeDatatypeMismatch, message: "IS DISTINCT FROM requires = operator to yield boolean"},
		{name: "IS NOT DISTINCT FROM a set-returning operator", sql: "SELECT 1::ty.d_srf IS NOT DISTINCT FROM 1::ty.d_srf", code: CodeDatatypeMismatch, message: "IS DISTINCT FROM must not return a set"},
		{name: "IS DISTINCT FROM of a set", sql: "SELECT generate_series(1, 2) IS DISTINCT FROM 1"},
		{name: "rows DISTINCT FROM by an operator yielding integer", sql: "SELECT ROW(1::ty.d_int, 1) IS DISTINCT FROM ROW(1::ty.d_int, 1)", code: CodeDatatypeMismatch},
		// make_row_comparison_op.
		{name: "row comparison yielding integer", sql: "SELECT ROW(1::ty.d_int, 1) = ROW(1::ty.d_int, 1)", code: CodeDatatypeMismatch, message: "row comparison operator must yield type boolean, not type integer"},
		{name: "row comparison by a set-returning operator", sql: "SELECT ROW(1::ty.d_srf, 1) = ROW(1::ty.d_srf, 1)", code: CodeDatatypeMismatch, message: "row comparison operator must not return a set"},
		{name: "row comparison of a set", sql: "SELECT ROW(generate_series(1, 2), 1) = ROW(1, 1)", code: CodeDatatypeMismatch, message: "row comparison operator must not return a set"},
		{name: "one-column row comparison of a set", sql: "SELECT ROW(generate_series(1, 2)) = ROW(1)", code: CodeDatatypeMismatch},
		{name: "rows added", sql: "SELECT ROW(1, 2) + ROW(1, 2)", code: CodeDatatypeMismatch, message: "row comparison operator must yield type boolean, not type integer"},
		{name: "ANY subquery by an operator yielding integer", sql: "SELECT 1::ty.d_int = ANY (SELECT 1::ty.d_int)", code: CodeDatatypeMismatch},
		{name: "ANY subquery by a set-returning operator", sql: "SELECT 1::ty.d_srf = ANY (SELECT 1::ty.d_srf)", code: CodeDatatypeMismatch, message: "row comparison operator must not return a set"},
		{name: "ANY subquery compared with a set", sql: "SELECT generate_series(1, 2) = ANY (SELECT 1)", code: CodeDatatypeMismatch},
		// coerce_to_boolean and coerce_to_specific_type.
		{name: "NOT of a set", sql: "SELECT NOT (generate_series(1, 2) > 0)", code: CodeDatatypeMismatch, message: "argument of NOT must not return a set"},
		{name: "NOT of a set in a view", sql: "CREATE VIEW v AS SELECT NOT (generate_series(1, 2) > 0)", code: CodeDatatypeMismatch},
		{name: "AND of a set", sql: "SELECT generate_series(1, 2) > 0 AND true", code: CodeDatatypeMismatch, message: "argument of AND must not return a set"},
		{name: "BETWEEN of a set", sql: "SELECT generate_series(1, 3) BETWEEN 1 AND 2", code: CodeDatatypeMismatch, message: "argument of AND must not return a set"},
		{name: "CASE condition of a set", sql: "SELECT CASE WHEN generate_series(1, 2) > 0 THEN 1 END", code: CodeDatatypeMismatch, message: "argument of CASE/WHEN must not return a set"},
		{name: "IS TRUE of a set", sql: "SELECT (generate_series(1, 2) > 0) IS TRUE", code: CodeDatatypeMismatch, message: "argument of IS TRUE must not return a set"},
		{name: "NOT of a set-returning operator", sql: "SELECT NOT (1::ty.d_srf = 1::ty.d_srf)", code: CodeDatatypeMismatch},
		{name: "NOT of a subquery returning a set", sql: "SELECT NOT (SELECT generate_series(1, 2) > 0)"},
		{name: "NOT of an aggregate", sql: "SELECT NOT bool_and(true) FROM t"},
		{name: "simple CASE by an operator yielding integer", sql: "SELECT CASE 1::ty.d_int WHEN 1::ty.d_int THEN 1 END", code: CodeDatatypeMismatch, message: "argument of CASE/WHEN must be type boolean, not type integer"},
		{name: "simple CASE value of a set", sql: "SELECT CASE 1 WHEN generate_series(1, 2) THEN 1 END", code: CodeDatatypeMismatch, message: "argument of CASE/WHEN must not return a set"},
		{name: "simple CASE operand of a set", sql: "SELECT CASE generate_series(1, 2) WHEN 1 THEN 1 END", code: CodeFeatureNotSupported, message: "set-returning functions are not allowed in CASE"},
		{name: "simple CASE by a set-returning operator", sql: "SELECT CASE 1::ty.d_srf WHEN 1::ty.d_srf THEN 1 END", code: CodeDatatypeMismatch, message: "argument of CASE/WHEN must not return a set"},
		{name: "XMLCONCAT of a set", sql: "SELECT XMLCONCAT(unnest(ARRAY['<a/>'::xml]))", code: CodeDatatypeMismatch, message: "argument of XMLCONCAT must not return a set"},
		{name: "XMLPARSE of a set", sql: "SELECT XMLPARSE(CONTENT unnest(ARRAY['<a/>'::text]))", code: CodeDatatypeMismatch},
		{name: "IS DOCUMENT of a set", sql: "SELECT unnest(ARRAY['<a/>'::xml]) IS DOCUMENT", code: CodeDatatypeMismatch},
		{name: "XMLROOT of a set", sql: "SELECT XMLROOT(unnest(ARRAY['<a/>'::xml]), VERSION '1.0')", code: CodeDatatypeMismatch},
		{name: "XMLPI of a set", sql: "SELECT XMLPI(NAME a, unnest(ARRAY['x'::text]))", code: CodeDatatypeMismatch},
		{name: "XMLELEMENT of a set", sql: "SELECT XMLELEMENT(NAME a, unnest(ARRAY['<a/>'::xml]))"},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := runStatements(t, c, tt.sql)
				code := tt.code
				if v == PG12 && tt.pg12 != "" {
					code = tt.pg12
				}
				if code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, code)
				if e, ok := err.(*Error); tt.message != "" && ok && code == tt.code && e.Message != tt.message {
					t.Fatalf("message: got %q, want %q", e.Message, tt.message)
				}
			})
		}
	}
}

// runStatements runs sql's statements on c, the last analyzed as a query
// when it is a SELECT and run as DDL otherwise, and returns its error.
func runStatements(t *testing.T, c *Catalog, sql string) error {
	t.Helper()
	stmts := strings.Split(sql, "; ")
	for _, s := range stmts[:len(stmts)-1] {
		execSQL(t, c, s)
	}
	last := stmts[len(stmts)-1]
	if strings.HasPrefix(last, "SELECT ") {
		_, err := analyzeWithOptions(t, c, last, AnalyzeOptions{})
		return err
	}
	return execSQLErr(c, last)
}
