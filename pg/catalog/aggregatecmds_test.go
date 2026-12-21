package catalog

import (
	"fmt"
	"slices"
	"testing"
)

// TestDefineAggregateChecks holds CREATE AGGREGATE to what PostgreSQL 12 and
// 18.7 answered for each statement. The DDL corpus (testdata/exec, cases
// agg.create*) covers each check once; these are the cases around them: how
// the support functions are found, OR REPLACE, and where the releases part.
func TestDefineAggregateChecks(t *testing.T) {
	cases := []struct {
		name  string
		setup string
		sql   string
		// pg12 and pg18 are the SQLSTATE each release raised, "" for
		// success, and "-" for a release the case does not run on: one
		// whose built-in functions omni does not hold.
		pg12, pg18 string
	}{
		{
			name: "parallel is lower case",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4pl, STYPE = int, PARALLEL = 'SAFE')`,
			pg12: "42601", pg18: "42601",
		},
		{
			name: "finalfunc_modify is lower case",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4pl, STYPE = int, FINALFUNC = int4abs, FINALFUNC_MODIFY = 'READ_ONLY')`,
			pg12: "42601", pg18: "42601",
		},
		{
			name: "a quoted option name in upper case names none",
			sql:  `CREATE AGGREGATE a (int) ("SFUNC" = int4pl, STYPE = int)`,
			pg12: "42P13", pg18: "42P13",
		},
		{
			name: "hypothetical false on a plain aggregate",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4pl, STYPE = int, HYPOTHETICAL = false)`,
		},
		{
			name: "msspace zero without mstype",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4pl, STYPE = int, MSSPACE = 0)`,
		},
		{
			name: "a quoted state type is a type's own name",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4pl, STYPE = 'integer')`,
			pg12: "42704", pg18: "42704",
		},
		{
			name: "a quoted state type",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4pl, STYPE = 'int4')`,
		},
		{
			name: "state any",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4pl, STYPE = "any")`,
			pg12: "42P13", pg18: "42P13",
		},
		{
			name: "state unknown",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4pl, STYPE = unknown)`,
			pg12: "42P13", pg18: "42P13",
		},
		{
			name: "an internal state's initial value is not read",
			sql:  `CREATE AGGREGATE a (numeric) (SFUNC = numeric_avg_accum, STYPE = internal, FINALFUNC = numeric_avg, INITCOND = 'garbage')`,
		},
		{
			name: "old style basetype any in lower case",
			sql:  `CREATE AGGREGATE a (BASETYPE = 'any', SFUNC = int8inc, STYPE = int8, INITCOND = '0')`,
		},
		{
			name: "old style basetype any qualified is one argument",
			sql:  `CREATE AGGREGATE a (BASETYPE = pg_catalog."any", SFUNC = int8inc, STYPE = int8, INITCOND = '0')`,
			pg12: "42883", pg18: "42883",
		},
		{
			name:  "transition function defaults are not filled",
			setup: `CREATE FUNCTION f(int, int, int DEFAULT 0) RETURNS int LANGUAGE sql AS 'SELECT $1'`,
			sql:   `CREATE AGGREGATE a (int) (SFUNC = f, STYPE = int)`,
			pg12:  "42883", pg18: "42883",
		},
		{
			name:  "transition function VARIADIC is not spread",
			setup: `CREATE FUNCTION f(int, VARIADIC int[]) RETURNS int LANGUAGE sql AS 'SELECT $1'`,
			sql:   `CREATE AGGREGATE a (int) (SFUNC = f, STYPE = int)`,
			pg12:  "42883", pg18: "42883",
		},
		{
			name:  "an aggregate is no transition function",
			setup: `CREATE AGGREGATE a2 (int) (SFUNC = int4pl, STYPE = int)`,
			sql:   `CREATE AGGREGATE a (*) (SFUNC = a2, STYPE = int)`,
			pg12:  "42883", pg18: "42883",
		},
		{
			name: "a window function is no transition function",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = lag, STYPE = int)`,
			pg12: "42883", pg18: "42883",
		},
		{
			name:  "a procedure is no transition function",
			setup: `CREATE PROCEDURE p(int, int) LANGUAGE sql AS 'SELECT 1'`,
			sql:   `CREATE AGGREGATE a (int) (SFUNC = p, STYPE = int)`,
			pg12:  "42883", pg18: "42883",
		},
		{
			name: "ambiguous transition function",
			setup: `CREATE FUNCTION f(int, bigint) RETURNS int LANGUAGE sql AS 'SELECT $1';
				CREATE FUNCTION f(int, numeric) RETURNS int LANGUAGE sql AS 'SELECT $1'`,
			sql:  `CREATE AGGREGATE a (smallint) (SFUNC = f, STYPE = int)`,
			pg12: "42883", pg18: "42883",
		},
		{
			name: "a transition function earlier in the search path hides a later one",
			setup: `CREATE SCHEMA s1; CREATE SCHEMA s2;
				CREATE FUNCTION s2.f(int, int) RETURNS int LANGUAGE sql AS 'SELECT $1';
				CREATE FUNCTION s1.f(int, int) RETURNS bigint LANGUAGE sql AS 'SELECT 1::bigint';
				SET search_path = s1, s2, public`,
			sql:  `CREATE AGGREGATE public.a (int) (SFUNC = f, STYPE = int)`,
			pg12: "42804", pg18: "42804",
		},
		{
			name: "sort operator in a schema that does not exist",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4larger, STYPE = int, SORTOP = OPERATOR(no_such_schema.>))`,
			pg12: "42883", pg18: "42883",
		},
		{
			name: "qualified sort operator",
			sql:  `CREATE AGGREGATE a (int) (SFUNC = int4larger, STYPE = int, SORTOP = OPERATOR(pg_catalog.>))`,
		},
		{
			name:  "anyrange state and an anyelement argument",
			setup: `CREATE FUNCTION f(anyrange, anyelement) RETURNS anyrange LANGUAGE sql AS 'SELECT $1'`,
			sql:   `CREATE AGGREGATE a (anyelement) (SFUNC = f, STYPE = anyrange)`,
			pg12:  "42P13", pg18: "42P13",
		},
		{
			name:  "anyrange state settled to an element by the final function",
			setup: `CREATE FUNCTION f(anyrange, anyelement) RETURNS anyrange LANGUAGE sql AS 'SELECT $1'`,
			sql:   `CREATE AGGREGATE a (anyelement) (SFUNC = f, STYPE = anyrange, FINALFUNC = lower)`,
			pg12:  "", pg18: "42P13",
		},
		{
			name:  "an unknown argument where nothing settles anyrange",
			setup: `CREATE FUNCTION f(anyelement, anyrange) RETURNS anyelement LANGUAGE sql IMMUTABLE AS 'SELECT $1'`,
			sql:   `CREATE AGGREGATE a (unknown) (SFUNC = f, STYPE = integer)`,
			pg12:  "42704", pg18: "42804",
		},
		{
			name: "anycompatible state",
			sql:  `CREATE AGGREGATE a (anycompatible) (SFUNC = array_append, STYPE = anycompatiblearray, INITCOND = '{}')`,
			pg12: "-", pg18: "",
		},
		{
			name: "a built-in aggregate of the same arguments",
			sql:  `CREATE AGGREGATE pg_catalog.sum (int) (SFUNC = int4pl, STYPE = int)`,
			pg12: "42723", pg18: "42723",
		},
		{
			name:  "OR REPLACE may not drop an argument's name",
			setup: `CREATE AGGREGATE a (x int) (SFUNC = int4pl, STYPE = int)`,
			sql:   `CREATE OR REPLACE AGGREGATE a (int) (SFUNC = int4pl, STYPE = int)`,
			pg12:  "42P13", pg18: "42P13",
		},
		{
			name:  "OR REPLACE may name an argument",
			setup: `CREATE AGGREGATE a (int) (SFUNC = int4pl, STYPE = int)`,
			sql:   `CREATE OR REPLACE AGGREGATE a (x int) (SFUNC = int4pl, STYPE = int, PARALLEL = SAFE)`,
		},
		{
			name:  "OR REPLACE may not make an ordered-set aggregate plain",
			setup: `CREATE AGGREGATE a (VARIADIC "any" ORDER BY VARIADIC "any") (SFUNC = ordered_set_transition_multi, STYPE = internal, FINALFUNC = rank_final, FINALFUNC_EXTRA)`,
			sql:   `CREATE OR REPLACE AGGREGATE a (VARIADIC "any") (SFUNC = ordered_set_transition_multi, STYPE = internal, FINALFUNC = rank_final, FINALFUNC_EXTRA)`,
			pg12:  "42809", pg18: "42809",
		},
		{
			name: "a transition function an aggregate uses",
			setup: `CREATE FUNCTION f(int, int) RETURNS int LANGUAGE sql AS 'SELECT $1';
				CREATE AGGREGATE a (int) (SFUNC = f, STYPE = int)`,
			sql:  `DROP FUNCTION f(int, int)`,
			pg12: "2BP01", pg18: "2BP01",
		},
		{
			// AggregateCreate records no dependency on the state type: it
			// counts on the transition function's, which a polymorphic one
			// does not have.
			name: "a state type only polymorphic support functions reach",
			setup: `CREATE TYPE e AS ENUM ('a');
				CREATE FUNCTION tf(anyelement, int) RETURNS anyelement LANGUAGE sql AS 'SELECT $1';
				CREATE FUNCTION ff(anyelement) RETURNS int LANGUAGE sql AS 'SELECT 1';
				CREATE AGGREGATE a (int) (SFUNC = tf, STYPE = e, FINALFUNC = ff, INITCOND = 'a')`,
			sql:  `DROP TYPE e`,
			pg12: "", pg18: "",
		},
		{
			name: "a state type the transition function takes",
			setup: `CREATE TYPE e AS ENUM ('a');
				CREATE FUNCTION tf(e, int) RETURNS e LANGUAGE sql AS 'SELECT $1';
				CREATE FUNCTION ff(e) RETURNS int LANGUAGE sql AS 'SELECT 1';
				CREATE AGGREGATE a (int) (SFUNC = tf, STYPE = e, FINALFUNC = ff, INITCOND = 'a')`,
			sql:  `DROP TYPE e`,
			pg12: "2BP01", pg18: "2BP01",
		},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG18} {
			want := tc.pg18
			if v == PG12 {
				want = tc.pg12
			}
			if want == "-" {
				continue
			}
			t.Run(fmt.Sprintf("%s/%d", tc.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				if tc.setup != "" {
					execSQL(t, c, tc.setup)
				}
				err := execSQLErr(c, tc.sql)
				if want == "" {
					if err != nil {
						t.Fatalf("%s: %v", tc.sql, err)
					}
					return
				}
				assertCode(t, err, want)
			})
		}
	}
}

// TestDefineAggregateStored checks what a created aggregate holds, as
// PostgreSQL 12 and 18.7 store it in pg_proc and pg_aggregate.
func TestDefineAggregateStored(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			aggregate := func(name string) (*BuiltinProc, *UserProc) {
				t.Helper()
				procs := c.procByName[name]
				if len(procs) != 1 {
					t.Fatalf("%s: %d routines", name, len(procs))
				}
				return procs[0], c.userProcs[procs[0].OID]
			}

			// One VARIADIC "any" stands for the direct and the aggregated
			// arguments: pronargs 1, provariadic "any", and DROP AGGREGATE
			// names it the way it was created.
			execSQL(t, c, `CREATE AGGREGATE h (VARIADIC "any" ORDER BY VARIADIC "any") (SFUNC = ordered_set_transition_multi, STYPE = internal, FINALFUNC = rank_final, FINALFUNC_EXTRA, HYPOTHETICAL)`)
			bp, up := aggregate("h")
			if bp.NArgs != 1 || bp.Variadic != ANYOID || up.AggKind != 'h' || up.AggNumDirectArgs != 1 || bp.RetType != INT8OID {
				t.Errorf("h: nargs %d, variadic %d, kind %c, direct %d, returns %d", bp.NArgs, bp.Variadic, up.AggKind, up.AggNumDirectArgs, bp.RetType)
			}
			execSQL(t, c, `DROP AGGREGATE h (VARIADIC "any" ORDER BY VARIADIC "any")`)

			execSQL(t, c, `CREATE AGGREGATE o (ORDER BY VARIADIC "any") (SFUNC = ordered_set_transition_multi, STYPE = internal, FINALFUNC = rank_final, FINALFUNC_EXTRA)`)
			if bp, up := aggregate("o"); bp.NArgs != 1 || bp.Variadic != ANYOID || up.AggKind != 'o' || up.AggNumDirectArgs != 0 {
				t.Errorf("o: nargs %d, variadic %d, kind %c, direct %d", bp.NArgs, bp.Variadic, up.AggKind, up.AggNumDirectArgs)
			}

			// OR REPLACE names an argument and makes the aggregate parallel
			// safe.
			execSQL(t, c, `CREATE AGGREGATE r (int) (SFUNC = int4pl, STYPE = int)`)
			execSQL(t, c, `CREATE OR REPLACE AGGREGATE r (x int) (SFUNC = int4pl, STYPE = int, PARALLEL = SAFE)`)
			if bp, _ := aggregate("r"); !slices.Equal(bp.ArgNames, []string{"x"}) || bp.Parallel != 's' {
				t.Errorf("r: names %q, parallel %c", bp.ArgNames, bp.Parallel)
			}

			// The final function settles a polymorphic result: on 12 lower
			// makes an anyrange state's aggregate return anyelement.
			if v == PG12 {
				execSQL(t, c, `CREATE FUNCTION f(anyrange, anyelement) RETURNS anyrange LANGUAGE sql AS 'SELECT $1'`)
				execSQL(t, c, `CREATE AGGREGATE l (anyelement) (SFUNC = f, STYPE = anyrange, FINALFUNC = lower)`)
				if bp, _ := aggregate("l"); bp.RetType != ANYELEMENTOID {
					t.Errorf("l: returns %d", bp.RetType)
				}
			} else {
				execSQL(t, c, `CREATE AGGREGATE p (anycompatible) (SFUNC = array_append, STYPE = anycompatiblearray, INITCOND = '{}')`)
				if bp, _ := aggregate("p"); bp.RetType != ANYCOMPATIBLEARRAYOID {
					t.Errorf("p: returns %d", bp.RetType)
				}
			}
		})
	}
}
