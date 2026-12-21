package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// funcCallSetup holds the routines the function call cases call.
const funcCallSetup = `
CREATE FUNCTION sfunc(integer, integer) RETURNS integer LANGUAGE sql AS $$ SELECT $1 $$;
CREATE AGGREGATE agg_named(x integer) (SFUNC = sfunc, STYPE = integer);
CREATE AGGREGATE agg_any(VARIADIC "any") (SFUNC = ordered_set_transition_multi, STYPE = internal, FINALFUNC = numeric_avg);
CREATE FUNCTION f_aa(a anyarray, b anyarray) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION f_r(a anyrange) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION f_elem(a anyelement, b anyelement) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION f_def(a anyelement, b anyelement DEFAULT 1) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION f_nonarray(a anynonarray, b anyelement DEFAULT '{1}'::integer[]) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fv(VARIADIC anyarray) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION wset() RETURNS SETOF bigint WINDOW LANGUAGE internal AS 'window_row_number';
CREATE PROCEDURE p() LANGUAGE sql AS $$ SELECT 1 $$;
CREATE TABLE t (a int);
`

// TestFuncCallChecks holds a function call in a view to what PostgreSQL
// 12.22 and 18.7 answer it: ParseFuncOrColumn's checks of the routine it
// found and of the call's clauses, in their order, and the polymorphic
// arguments enforce_generic_type_consistency settles, defaults included.
// An empty want is a view PostgreSQL creates; "12" and "18" give a
// release's own answer.
func TestFuncCallChecks(t *testing.T) {
	args := func(n int) string { return strings.TrimSuffix(strings.Repeat("1,", n), ",") }
	cases := []struct {
		name, sql    string
		want, want12 string // "code message", or "" for none
		sameOn12     bool
	}{
		{name: "unknown only", sql: "SELECT to_json(NULL)",
			want: "42804 could not determine polymorphic type because input has type unknown", sameOn12: true},
		{name: "default unlike", sql: "SELECT f_def('x'::text)",
			want: `42804 arguments declared "anyelement" are not all alike`, sameOn12: true},
		{name: "default nonarray", sql: "SELECT f_nonarray('x')",
			want: "42804 type matched to anynonarray is an array type: integer[]", sameOn12: true},
		{name: "anyarray inputs", sql: "SELECT f_aa(array_in('{1}', 23, -1), array_in('{1}', 23, -1)) AS c",
			want: `42804 cannot determine element type of "anyarray" argument`, want12: ""},
		{name: "anyrange input", sql: "SELECT f_r(anyrange_in('[1,2)', 'int4range'::regtype, -1)) AS c",
			want: "42804 argument declared anyrange is not a range type but type anyrange", want12: ""},
		{name: "anyarray input element", sql: "SELECT unnest(array_in('{1}', 23, -1))",
			want:   `42804 cannot determine element type of "anyarray" argument`,
			want12: "42804 argument declared anyarray is not an array but type anyarray"},
		{name: "procedure", sql: "SELECT p()",
			want: "42809 p() is a procedure", sameOn12: true},
		{name: "too many arguments", sql: "SELECT concat(" + args(101) + ")",
			want: "54023 cannot pass more than 100 arguments to a function", sameOn12: true},
		{name: "variadic any not array", sql: "SELECT format('%s', VARIADIC 1)",
			want: "42804 VARIADIC argument must be an array", sameOn12: true},
		{name: "returns internal", sql: "SELECT internal_in('x')",
			want:   `0A000 functions returning type "internal" cannot be called explicitly`,
			want12: `42P16 column "internal_in" has pseudo-type internal`},
		{name: "aggregate without star", sql: "SELECT count() FROM t",
			want: "42809 count(*) must be used to call a parameterless aggregate function", sameOn12: true},
		{name: "window distinct", sql: "SELECT count(DISTINCT a) OVER () FROM t",
			want: "0A000 DISTINCT is not implemented for window functions", sameOn12: true},
		{name: "window aggregate without star", sql: "SELECT count() OVER () FROM t",
			want: "42809 count(*) must be used to call a parameterless aggregate function", sameOn12: true},
		{name: "aggregate arguments", sql: "SELECT agg_any(" + args(100) + ") FROM t",
			want: "54023 aggregates cannot have more than 99 arguments", want12: ""},
		{name: "window aggregate arguments", sql: "SELECT agg_any(" + args(100) + ") OVER () FROM t",
			want: "54023 aggregates cannot have more than 99 arguments", want12: ""},
		{name: "window returns set", sql: "SELECT wset() OVER () FROM t",
			want: "42P13 window functions cannot return sets", sameOn12: true},
		{name: "window aggregate named", sql: "SELECT agg_named(x => a) OVER () FROM t", sameOn12: true},
		{name: "aggregate named", sql: "SELECT agg_named(x => a) FROM t",
			want: "0A000 aggregates cannot use named arguments", sameOn12: true},
		{name: "grouping arguments", sql: "SELECT GROUPING(a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a,a) FROM t GROUP BY a",
			want: "54023 GROUPING must have fewer than 32 arguments", sameOn12: true},
		{name: "merge action", sql: "SELECT MERGE_ACTION()",
			want:   "42601 MERGE_ACTION() can only be used in the RETURNING list of a MERGE command",
			want12: "42883 function merge_action() does not exist"},
		{name: "coalesce convert", sql: "SELECT COALESCE(ARRAY[1], ARRAY['x'::text])",
			want: "42846 COALESCE could not convert type text[] to integer[]", sameOn12: true},
		{name: "case convert", sql: "SELECT CASE WHEN true THEN ARRAY[1] ELSE ARRAY['x'::text] END",
			want: "42846 CASE/WHEN could not convert type integer[] to text[]", sameOn12: true},
		{name: "least convert", sql: "SELECT LEAST(ARRAY[1], ARRAY['x'::text])",
			want: "42846 LEAST could not convert type text[] to integer[]", sameOn12: true},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%d/%s", v, tc.name), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, funcCallSetup)
				want := tc.want
				if v == PG12 && !tc.sameOn12 {
					want = tc.want12
				}
				err := execSQLErr(c, "CREATE VIEW v AS "+tc.sql)
				got := ""
				if err != nil {
					ce, ok := err.(*Error)
					if !ok {
						t.Fatalf("got %T %v", err, err)
					}
					got = ce.Code + " " + ce.Message
				}
				if got != want {
					t.Errorf("got %q, want %q", got, want)
				}
			})
		}
	}
}

// TestFuncCallCoercion holds the arguments a view's expressions coerce to
// what PostgreSQL 12.22 and 18.7 store of the view: an unknown argument of a
// polymorphic call takes the type its parameter settled on, and CASE
// settles on a common type its default result leads.
func TestFuncCallCoercion(t *testing.T) {
	cases := []struct{ name, sql, want12, want18 string }{
		{"anyelement", "SELECT f_elem('1', 2) AS c",
			" SELECT f_elem(1, 2) AS c;", " SELECT f_elem(1, 2) AS c;"},
		{"variadic anyarray", "SELECT fv(1, '2') AS c",
			" SELECT fv(VARIADIC ARRAY[1, 2]) AS c;", " SELECT fv(VARIADIC ARRAY[1, 2]) AS c;"},
		{"case else first", "SELECT CASE WHEN true THEN 'a'::varchar ELSE 'b'::text END AS c",
			" SELECT\n        CASE\n            WHEN true THEN ('a'::character varying)::text\n            ELSE 'b'::text\n        END AS c;",
			" SELECT\n        CASE\n            WHEN true THEN ('a'::character varying)::text\n            ELSE 'b'::text\n        END AS c;"},
		{"case else first varchar", "SELECT CASE WHEN true THEN 'a'::text ELSE 'b'::varchar END AS c",
			" SELECT\n        CASE\n            WHEN true THEN ('a'::text)::character varying\n            ELSE 'b'::character varying\n        END AS c;",
			" SELECT\n        CASE\n            WHEN true THEN ('a'::text)::character varying\n            ELSE 'b'::character varying\n        END AS c;"},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%d/%s", v, tc.name), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, funcCallSetup)
				execSQL(t, c, "CREATE VIEW v AS "+tc.sql)
				got, err := c.GetViewDefinition("public", "v")
				if err != nil {
					t.Fatal(err)
				}
				want := tc.want18
				if v == PG12 {
					want = tc.want12
				}
				if got != want {
					t.Errorf("got %q, want %q", got, want)
				}
			})
		}
	}
}
