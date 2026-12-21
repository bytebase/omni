package catalog

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestUtilityExprKinds holds the expressions of utility statements to
// PostgreSQL 12.22's and 18.7's answers (and the DDL corpus's /expr: rows):
// each clause refuses aggregates, window functions, set-returning functions,
// subqueries and $n parameters as its ParseExprKind does, with the clause's
// own wording, and before the expression is made boolean.
func TestUtilityExprKinds(t *testing.T) {
	const setup = `CREATE TABLE t (a int, b text);
CREATE FUNCTION trf() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;
PREPARE p(int) AS SELECT $1;`
	tests := []struct {
		name, sql, code, message string
	}{
		{"check aggregate", "CREATE TABLE c (a int CHECK (count(*) > 0))", CodeGroupingError, "aggregate functions are not allowed in check constraints"},
		{"check window", "CREATE TABLE c (a int CHECK (row_number() OVER () > 0))", CodeWindowingError, "window functions are not allowed in check constraints"},
		{"check set-returning", "CREATE TABLE c (a int CHECK (generate_series(1, 2) > 0))", CodeFeatureNotSupported, "set-returning functions are not allowed in check constraints"},
		{"check subquery", "CREATE TABLE c (a int CHECK ((SELECT 1) > 0))", CodeFeatureNotSupported, "cannot use subquery in check constraint"},
		{"check parameter", "CREATE TABLE c (a int CHECK ($1))", CodeUndefinedParameter, "there is no parameter $1"},
		{"check system column", "CREATE TABLE c (a int CHECK (xmin::text <> ''))", CodeInvalidColumnReference, `system column "xmin" reference in check constraint is invalid`},
		{"check tableoid", "CREATE TABLE c (a int CHECK (tableoid > 0))", "", ""},
		{"added check aggregate", "ALTER TABLE t ADD CHECK (count(*) > 0)", CodeGroupingError, "aggregate functions are not allowed in check constraints"},
		{"column default parameter", "CREATE TABLE c (a int DEFAULT $1)", CodeUndefinedParameter, "there is no parameter $1"},
		{"domain check not boolean", "CREATE DOMAIN d AS int CHECK (random())", CodeDatatypeMismatch, ""},
		{"domain check aggregate", "CREATE DOMAIN d AS int CHECK (count(*) > 0)", CodeGroupingError, "aggregate functions are not allowed in check constraints"},
		{"added domain check not boolean", "CREATE DOMAIN d AS int; ALTER DOMAIN d ADD CHECK (random())", CodeDatatypeMismatch, ""},
		{"domain default column", "CREATE DOMAIN d AS int DEFAULT VALUE", CodeFeatureNotSupported, "cannot use column reference in DEFAULT expression"},
		{"domain default aggregate", "CREATE DOMAIN d AS int DEFAULT count(*)", CodeGroupingError, "aggregate functions are not allowed in DEFAULT expressions"},
		{"function default aggregate", "CREATE FUNCTION f(x int DEFAULT count(*)) RETURNS int LANGUAGE sql AS 'SELECT x'", CodeGroupingError, "aggregate functions are not allowed in DEFAULT expressions"},
		{"function default parameter", "CREATE FUNCTION f(x int DEFAULT $1) RETURNS int LANGUAGE sql AS 'SELECT x'", CodeUndefinedParameter, "there is no parameter $1"},
		{"function default of an output", "CREATE FUNCTION f(a int, OUT b int DEFAULT 1) LANGUAGE sql AS 'SELECT a'", CodeInvalidFunctionDefinition, "only input parameters can have default values"},
		{"index expression aggregate", "CREATE INDEX ON t ((count(*)))", CodeGroupingError, "aggregate functions are not allowed in index expressions"},
		{"index expression subquery", "CREATE INDEX ON t ((a + (SELECT 1)))", CodeFeatureNotSupported, "cannot use subquery in index expression"},
		{"index predicate window", "CREATE INDEX ON t (a) WHERE row_number() OVER () > 0", CodeWindowingError, "window functions are not allowed in index predicates"},
		{"exclusion expression aggregate", "CREATE TABLE c (a int, EXCLUDE USING btree ((count(*)) WITH =))", CodeGroupingError, "aggregate functions are not allowed in index expressions"},
		{"exclusion expression volatile", "CREATE TABLE c (a int, EXCLUDE USING btree ((random()) WITH =))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"exclusion expression", "CREATE TABLE c (a int, EXCLUDE USING btree ((a + 0) WITH =))", "", ""},
		{"trigger condition not boolean", "CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW WHEN (NEW.a) EXECUTE FUNCTION trf()", CodeDatatypeMismatch, "argument of WHEN must be type boolean, not type integer"},
		{"trigger condition aggregate", "CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW WHEN (count(*) > 0) EXECUTE FUNCTION trf()", CodeGroupingError, "aggregate functions are not allowed in trigger WHEN conditions"},
		{"policy aggregate", "CREATE POLICY p ON t USING (count(*) > 0)", CodeGroupingError, "aggregate functions are not allowed in policy expressions"},
		{"policy system column", "CREATE POLICY p ON t USING (xmin)", CodeDatatypeMismatch, ""},
		{"policy subquery", "CREATE POLICY p ON t USING (a IN (SELECT 1))", "", ""},
		{"partition key volatile", "CREATE TABLE k (a int) PARTITION BY RANGE ((a + random()::int))", CodeInvalidObjectDefinition, "functions in partition key expression must be marked IMMUTABLE"},
		{"partition key system column", "CREATE TABLE k (a int) PARTITION BY RANGE ((xmin::text))", CodeInvalidObjectDefinition, "partition key expressions cannot contain system column references"},
		{"partition key aggregate", "CREATE TABLE k (a int) PARTITION BY RANGE ((count(*)))", CodeGroupingError, "aggregate functions are not allowed in partition key expressions"},
		{"partition key", "CREATE TABLE k (a int) PARTITION BY RANGE ((a + 1))", "", ""},
		{"partition key stable", "CREATE TABLE k (a int) PARTITION BY RANGE ((a + length(now()::text)))", CodeInvalidObjectDefinition, "functions in partition key expression must be marked IMMUTABLE"},
		{"partition key volatile folded away", "CREATE TABLE k (a int) PARTITION BY RANGE ((CASE WHEN false THEN random()::int ELSE a END))", "", ""},
		{"partition key volatile after COALESCE constant", "CREATE TABLE k (a int) PARTITION BY RANGE ((COALESCE(a, 1, random()::int)))", "", ""},
		{"index expression volatile under a NULL strict call", "CREATE INDEX ON t ((a + NULL::int * random()::int))", "", ""},
		{"index expression volatile under a constant", "CREATE INDEX ON t ((a + 0 * random()::int))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"index predicate volatile after AND false", "CREATE INDEX ON t (a) WHERE false AND random() > 0", "", ""},
		{"index expression volatile folded away", "CREATE INDEX ON t ((CASE WHEN false THEN random()::int ELSE a END))", "", ""},
		{"index expression volatile after a TRUE condition", "CREATE INDEX ON t ((CASE WHEN true THEN random() ELSE a END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"index expression volatile after FALSE then TRUE", "CREATE INDEX ON t ((CASE WHEN false THEN random() WHEN true THEN a END))", "", ""},
		{"index expression volatile after a NULL condition", "CREATE INDEX ON t ((CASE WHEN NULL THEN random() ELSE a END))", "", ""},
		{"index expression volatile after a column condition", "CREATE INDEX ON t ((CASE WHEN a > 0 THEN random() ELSE a END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"index expression volatile before a constant condition", "CREATE INDEX ON t ((CASE WHEN a > 0 THEN random() WHEN 1 > 2 THEN 1 END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"index expression volatile after a COALESCE NULL", "CREATE INDEX ON t ((COALESCE(NULL::float8, random())))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"index expression volatile before a COALESCE constant", "CREATE INDEX ON t ((COALESCE(random(), 1)))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"index predicate volatile after AND true", "CREATE INDEX ON t (a) WHERE true AND random() > 0", CodeInvalidObjectDefinition, "functions in index predicate must be marked IMMUTABLE"},
		{"index predicate volatile after OR true", "CREATE INDEX ON t (a) WHERE true OR random() > 0", "", ""},
		{"index expression array output", "CREATE TABLE ar (x int[]); CREATE INDEX ON ar ((x::text))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"partition key volatile after a TRUE condition", "CREATE TABLE k (a int) PARTITION BY RANGE ((CASE WHEN true THEN random()::int ELSE a END))", CodeInvalidObjectDefinition, "functions in partition key expression must be marked IMMUTABLE"},
		{"domain check naming the domain after another check", "CREATE DOMAIN d AS int CHECK (true) CHECK (pg_typeof(NULL::d[]) IS NOT NULL)", "", ""},
		{"domain check casting to the domain after another check", "CREATE DOMAIN d AS boolean CHECK (true) CHECK (NULL::d)", "", ""},
		{"index expression volatile beside a folded call", "CREATE INDEX ON t ((random() + abs(1::float8)))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"index expression volatile beside a NULL strict call", "CREATE INDEX ON t ((random() + abs(NULL::float8)))", "", ""},
		{"simple CASE taking a volatile arm", "CREATE INDEX ON t ((CASE 1 WHEN 1 THEN random() ELSE a END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"simple CASE dropping a volatile arm", "CREATE INDEX ON t ((CASE 1 WHEN 2 THEN random() ELSE a END))", "", ""},
		{"simple CASE of a NULL operand", "CREATE INDEX ON t ((CASE NULL::int WHEN 1 THEN random() ELSE a END))", "", ""},
		{"simple CASE comparing a column", "CREATE INDEX ON t ((CASE 1 WHEN a THEN random() ELSE 0 END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"simple CASE falling past a constant to a volatile ELSE", "CREATE INDEX ON t ((CASE 1 WHEN 2 THEN a ELSE random() END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"simple CASE matching a constant written with a leading zero", "CREATE INDEX ON t ((CASE 1 WHEN 01 THEN random() ELSE a END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"simple CASE of text dropping a volatile arm", "CREATE INDEX ON t ((CASE 'x'::text WHEN 'y' THEN random() ELSE a END))", "", ""},
		{"simple CASE of a boolean taking a volatile arm", "CREATE INDEX ON t ((CASE true WHEN 't' THEN random() ELSE a END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"generation expression volatile beside a NULL ROW field", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + (ROW(NULL::float8)).f1) STORED)", "", ""},
		{"simple CASE taking a column arm", "CREATE INDEX ON t ((CASE 1 WHEN 1 THEN a ELSE random() END))", "", ""},
		{"CASE taking a volatile arm by a computed TRUE", "CREATE INDEX ON t ((CASE WHEN 1 = 1 THEN random() ELSE a END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"CASE dropping a volatile arm by a computed FALSE", "CREATE INDEX ON t ((CASE WHEN 1 = 2 THEN random() ELSE a END))", "", ""},
		{"CASE dropping a volatile arm by <>", "CREATE INDEX ON t ((CASE WHEN 1 <> 1 THEN random() ELSE a END))", "", ""},
		{"CASE dropping a volatile arm by NOT and AND", "CREATE INDEX ON t ((CASE WHEN NOT (1 = 1 AND true) THEN random() ELSE a END))", "", ""},
		{"CASE taking a column arm by an OR with TRUE", "CREATE INDEX ON t ((CASE WHEN a > 0 OR 1 = 1 THEN a ELSE random() END))", "", ""},
		{"CASE taking a column arm by an integer ordering", "CREATE INDEX ON t ((CASE WHEN 1 < 2 THEN a ELSE random() END))", "", ""},
		{"index predicate volatile beside a computed TRUE", "CREATE INDEX ON t (a) WHERE random() > 0 AND 1 = 1", CodeInvalidObjectDefinition, "functions in index predicate must be marked IMMUTABLE"},
		{"index predicate volatile beside a computed FALSE", "CREATE INDEX ON t (a) WHERE random() > 0 AND 1 = 2", "", ""},
		{"index predicate volatile in an OR with a computed TRUE", "CREATE INDEX ON t (a) WHERE random() > 0 OR 1 = 1", "", ""},
		{"index predicate volatile beside NULL and a computed FALSE", "CREATE INDEX ON t (a) WHERE random() > 0 AND NULL::bool AND 1 = 2", "", ""},
		{"generation expression volatile after a coerced constant in COALESCE", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (COALESCE(1, random())) STORED)", "", ""},
		{"simple CASE taking a volatile arm by a computed value", "CREATE INDEX ON t ((CASE 1 WHEN 1 + 0 THEN random() ELSE a END))", CodeInvalidObjectDefinition, "functions in index expression must be marked IMMUTABLE"},
		{"quote_nullable of a NULL timestamptz", "CREATE TABLE g (a int, b text GENERATED ALWAYS AS (quote_nullable(NULL::timestamptz)) STORED)", "", ""},
		{"quote_literal of a NULL timestamptz", "CREATE INDEX ON t ((quote_literal(NULL::timestamptz)))", "", ""},
		{"text concatenated with a NULL timestamptz", "CREATE TABLE g (a int, b text GENERATED ALWAYS AS ('x' || NULL::timestamptz) STORED)", "", ""},
		{"quote_nullable of a timestamptz column", "CREATE TABLE g (a timestamptz, b text GENERATED ALWAYS AS (quote_nullable(a)) STORED)", CodeInvalidObjectDefinition, "generation expression is not immutable"},
		{"index expression volatile beside a CASE left with no arm", "CREATE INDEX ON t ((random() + CASE WHEN NULL THEN 1::float8 END))", "", ""},
		{"generation expression volatile beside a CASE left with no arm", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + CASE WHEN false THEN 1::float8 END) STORED)", "", ""},
		{"generation expression volatile beside a CASE TRUE arm of NULL", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + CASE WHEN true THEN NULL::float8 ELSE 1 END) STORED)", "", ""},
		{"generation expression volatile beside a simple CASE taking a NULL arm", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + CASE 1 WHEN 1 THEN NULL::float8 ELSE 0::float8 END) STORED)", "", ""},
		{"generation expression volatile beside a simple CASE dropping a NULL arm", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + CASE 1 WHEN 2 THEN NULL::float8 ELSE 0::float8 END) STORED)", CodeInvalidObjectDefinition, "generation expression is not immutable"},
		{"generation expression volatile beside a simple CASE left with no arm", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + CASE 1 WHEN 2 THEN 0::float8 END) STORED)", "", ""},
		{"generation expression volatile beside a simple CASE of a NULL operand", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + CASE NULL::int WHEN 1 THEN 0::float8 END) STORED)", "", ""},
		{"generation expression volatile beside a simple CASE of a column", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + CASE a WHEN 1 THEN NULL::float8 END) STORED)", CodeInvalidObjectDefinition, "generation expression is not immutable"},
		{"generation expression volatile after a NULL strict call in COALESCE", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (COALESCE(('{}'::jsonb ->> 'x')::float8, random())) STORED)", CodeInvalidObjectDefinition, "generation expression is not immutable"},
		{"generation expression volatile beside a strict call of a constant", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + abs(1::float8)) STORED)", CodeInvalidObjectDefinition, "generation expression is not immutable"},
		{"generation expression volatile beside a CASE of a column condition", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + CASE WHEN a > 0 THEN NULL::float8 END) STORED)", CodeInvalidObjectDefinition, "generation expression is not immutable"},
		{"EXECUTE parameter aggregate", "CREATE TABLE x AS EXECUTE p(count(*))", CodeGroupingError, "aggregate functions are not allowed in EXECUTE parameters"},
		{"EXECUTE parameter subquery", "CREATE TABLE x AS EXECUTE p((SELECT 1))", CodeFeatureNotSupported, "cannot use subquery in EXECUTE parameter"},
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

// TestRefusedDomainKeepsArrayName holds a CREATE DOMAIN whose CHECK is
// refused to PostgreSQL 12.22's and 18.7's answer: the domain is gone and
// the array type it moved out of its way takes its name back.
func TestRefusedDomainKeepsArrayName(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, "CREATE TYPE d AS ENUM ('x')")
			assertCode(t, execSQLErr(c, "CREATE DOMAIN _d AS int CHECK (1)"), CodeDatatypeMismatch)
			execSQL(t, c, "CREATE TABLE t (a _d)")
			col := c.GetRelation("public", "t").Columns[0]
			if got := c.FormatType(col.TypeOID, col.TypeMod); got != "d[]" {
				t.Fatalf("column type: got %s, want d[]", got)
			}
		})
	}
}

// TestInlinedSQLFunctionMutability holds the mutability check of an index
// expression and a generation expression to PostgreSQL 12.22's, 14.20's
// and 18.7's answers where the planner inlines a SQL function: a call is
// read as the expression its body selects, with the call's arguments,
// unless the body is more volatile than the function, a strict function's
// body is not strict or leaves a parameter unread, a parameter read twice
// is given a volatile argument, or the body is more than one expression. A
// parameter the call leaves out is read as its default.
func TestInlinedSQLFunctionMutability(t *testing.T) {
	const setup = `CREATE TABLE t (a int);
CREATE FUNCTION vr(x int) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT random() + x';
CREATE FUNCTION vid(int) RETURNS int LANGUAGE sql VOLATILE AS 'select $1';
CREATE FUNCTION ir(int) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT random() + $1';
CREATE FUNCTION sp(int) RETURNS int LANGUAGE sql STABLE AS 'SELECT $1 + 1';
CREATE FUNCTION sr(int) RETURNS float8 LANGUAGE sql STABLE AS 'SELECT random() + $1';
CREATE FUNCTION strict_co(int) RETURNS int LANGUAGE sql VOLATILE STRICT AS 'SELECT coalesce($1, 0)';
CREATE FUNCTION strict_p(int) RETURNS int LANGUAGE sql VOLATILE STRICT AS 'SELECT $1 + 1';
CREATE FUNCTION unused(int) RETURNS int LANGUAGE sql VOLATILE AS 'SELECT 1';
CREATE FUNCTION twice(int) RETURNS int LANGUAGE sql VOLATILE AS 'SELECT $1 + $1';
CREATE FUNCTION fromf(int) RETURNS int LANGUAGE sql VOLATILE AS 'SELECT x FROM generate_series($1, $1) x';
CREATE FUNCTION nf(x float8, y float8) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT x';
CREATE FUNCTION poly(anyelement) RETURNS anyelement LANGUAGE sql VOLATILE AS 'SELECT $1';`
	const refused = "functions in index expression must be marked IMMUTABLE"
	tests := []struct {
		name, sql, message string
		pg12               bool // PostgreSQL 12 has the statement
	}{
		{"volatile body", "CREATE INDEX ON t ((vr(a)))", refused, true},
		{"volatile function of an immutable body", "CREATE INDEX ON t ((vid(a)))", "", true},
		{"immutable function of a volatile body", "CREATE INDEX ON t ((ir(a)))", "", true},
		{"stable function of an immutable body", "CREATE INDEX ON t ((sp(a)))", "", true},
		{"stable function of a volatile body", "CREATE INDEX ON t ((sr(a)))", refused, true},
		{"strict function of a body that is not strict", "CREATE INDEX ON t ((strict_co(a)))", refused, true},
		{"strict function of a strict body", "CREATE INDEX ON t ((strict_p(a)))", "", true},
		{"volatile argument the body does not read", "CREATE INDEX ON t ((unused(random()::int)))", "", true},
		{"volatile argument the body reads twice", "CREATE INDEX ON t ((twice(random()::int)))", refused, true},
		{"column the body reads twice", "CREATE INDEX ON t ((twice(a)))", "", true},
		{"body reading a table", "CREATE INDEX ON t ((fromf(a)))", refused, true},
		{"volatile argument named for the parameter read", "CREATE INDEX ON t ((nf(y => a, x => random())))", refused, true},
		{"volatile argument named for a parameter not read", "CREATE INDEX ON t ((nf(y => random(), x => a)))", "", true},
		{"polymorphic function", "CREATE INDEX ON t ((poly(a)))", "", true},
		{"stable coercion to the return type", "CREATE TABLE dt (d date); CREATE FUNCTION rc(d date) RETURNS timestamptz LANGUAGE sql VOLATILE AS 'SELECT d'; CREATE INDEX ON dt ((rc(d)))", refused, false},
		{"immutable coercion to the return type", "CREATE FUNCTION cast_ret(int) RETURNS bigint LANGUAGE sql VOLATILE AS 'SELECT $1'; CREATE INDEX ON t ((cast_ret(a)))", "", false},
		{"field of a ROW holding a volatile call", "CREATE INDEX ON t (((ROW(random(), a)).f1))", refused, true},
		{"column field of a ROW beside a volatile call", "CREATE INDEX ON t (((ROW(random(), a)).f2))", "", true},
		{"parameter left to its default unread", "CREATE FUNCTION dflt(a int, b int DEFAULT 1) RETURNS int LANGUAGE sql VOLATILE AS 'SELECT $1'; CREATE INDEX ON t ((dflt(a)))", "", true},
		{"parameter left to an immutable default read", "CREATE FUNCTION fd(x int, y int DEFAULT 1) RETURNS int LANGUAGE sql VOLATILE AS 'SELECT x + y'; CREATE INDEX ON t ((fd(a)))", "", true},
		{"parameter left to an immutable default read twice", "CREATE FUNCTION fd2(x int, y int DEFAULT 1) RETURNS int LANGUAGE sql VOLATILE AS 'SELECT x + y + y'; CREATE INDEX ON t ((fd2(a)))", "", true},
		{"generation expression reading an immutable default", "CREATE FUNCTION fd3(x int, y int DEFAULT 1) RETURNS int LANGUAGE sql VOLATILE AS 'SELECT x + y'; CREATE TABLE g (a int, b int GENERATED ALWAYS AS (fd3(a)) STORED)", "", true},
		{"parameter left to a volatile default read", "CREATE FUNCTION dflt2(a int, b float8 DEFAULT random()) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT $1 + $2'; CREATE INDEX ON t ((dflt2(a)))", refused, true},
		{"default resolved on the path the function was created on", "CREATE SCHEMA s; CREATE FUNCTION s.def() RETURNS int LANGUAGE sql VOLATILE AS 'SELECT random()::int'; SET search_path = s, public; CREATE FUNCTION public.fdp(x int DEFAULT def()) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT x'; SET search_path = public; CREATE FUNCTION public.def() RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1'; CREATE INDEX ON t ((public.fdp()))", refused, true},
		{"volatile argument folded away before a body reading it twice", "CREATE INDEX ON t ((twice(CASE WHEN false THEN random()::int ELSE a END)))", "", true},
		{"generation expression folding away a volatile argument read twice", "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (twice(CASE WHEN false THEN random()::int ELSE a END)) STORED)", "", true},
		{"strict call left to a NULL default", "CREATE FUNCTION snd(x float8 DEFAULT NULL) RETURNS float8 LANGUAGE sql VOLATILE STRICT AS 'SELECT random()'; CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (snd()) STORED)", "", true},
		{"strict PL/pgSQL call left to a NULL default", "CREATE FUNCTION pnd(x float8 DEFAULT NULL) RETURNS float8 LANGUAGE plpgsql VOLATILE STRICT AS $$begin return random(); end$$; CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (pnd()) STORED)", "", true},
		{"strict PL/pgSQL call left to a default of one", "CREATE FUNCTION pd1(x float8 DEFAULT 1) RETURNS float8 LANGUAGE plpgsql VOLATILE STRICT AS $$begin return random(); end$$; CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (pd1()) STORED)", "generation expression is not immutable", true},
		{"PL/pgSQL call left to a NULL default", "CREATE FUNCTION pnn(x float8 DEFAULT NULL) RETURNS float8 LANGUAGE plpgsql VOLATILE AS $$begin return random(); end$$; CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (pnn()) STORED)", "generation expression is not immutable", true},
		{"non-strict cast of NULL", "CREATE TYPE ce AS ENUM ('x'); CREATE FUNCTION cast_ce(ce) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT random()'; CREATE CAST (ce AS float8) WITH FUNCTION cast_ce(ce); CREATE INDEX ON t (((NULL::ce)::float8))", refused, true},
		{"strict cast of NULL", "CREATE TYPE ce AS ENUM ('x'); CREATE FUNCTION cast_ce(ce) RETURNS float8 LANGUAGE sql VOLATILE STRICT AS 'SELECT random()'; CREATE CAST (ce AS float8) WITH FUNCTION cast_ce(ce); CREATE INDEX ON t (((NULL::ce)::float8))", "", true},
		{"body selecting NULL beside a volatile call", "CREATE FUNCTION null_f() RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT NULL::float8'; CREATE INDEX ON t ((random() + null_f()))", "", true},
		{"generation expression of a body selecting NULL beside a volatile call", "CREATE FUNCTION null_f() RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT NULL::float8'; CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (random() + null_f()) STORED)", "", true},
		{"volatile body folding to NULL beside a volatile call", "CREATE FUNCTION null_v() RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT CASE WHEN false THEN 1::float8 END'; CREATE INDEX ON t ((random() + null_v()))", "", true},
		{"body selecting its parameter given NULL beside a volatile call", "CREATE FUNCTION nn_f(x float8) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT x'; CREATE INDEX ON t ((random() + nn_f(NULL)))", "", true},
		{"body selecting its parameter given a column beside a volatile call", "CREATE FUNCTION nn_f(x float8) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT x'; CREATE INDEX ON t ((random() + nn_f(a)))", refused, true},
		{"volatile RETURN body", "CREATE FUNCTION retr(x int) RETURNS float8 LANGUAGE sql VOLATILE RETURN random() + x; CREATE INDEX ON t ((retr(a)))", refused, false},
		{"immutable RETURN body", "CREATE FUNCTION retf(x int) RETURNS int LANGUAGE sql VOLATILE RETURN x + 1; CREATE INDEX ON t ((retf(a)))", "", false},
		{"generation expression of a volatile body", "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (vr(a)) STORED)", "generation expression is not immutable", true},
		{"generation expression of an immutable body", "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (vid(a)) STORED)", "", true},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG14, PG18} {
			if v == PG12 && !tt.pg12 {
				continue
			}
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if tt.message == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, CodeInvalidObjectDefinition)
				if e, ok := err.(*Error); ok && e.Message != tt.message {
					t.Fatalf("message: got %q, want %q", e.Message, tt.message)
				}
			})
		}
	}
}

// TestInlinedSQLFunctionChain holds the mutability check to a bound on the
// bodies it inlines: each level of this chain calls the one below twice,
// which PostgreSQL 18.7 expands 2^n times (7 seconds at 18 levels) and
// accepts at 10 levels, with a volatile call beside it refused. Past the
// bound a call keeps the VOLATILE its function declares; without the bound,
// 40 levels would not finish.
func TestInlinedSQLFunctionChain(t *testing.T) {
	var b strings.Builder
	b.WriteString("CREATE TABLE t (a int);\nCREATE FUNCTION f0(x int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT x';\nCREATE FUNCTION v(x int) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT random() + x';\n")
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&b, "CREATE FUNCTION f%d(x int) RETURNS int LANGUAGE sql VOLATILE AS 'SELECT public.f%d(x) + public.f%d(x)';\n", i, i-1, i-1)
	}
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, b.String())
			execSQL(t, c, "CREATE INDEX ON t ((f10(a)))")
			for _, sql := range []string{
				"CREATE INDEX ON t ((f10(a) + v(a)))",
				"CREATE INDEX ON t ((f40(a)))",
				"CREATE TABLE g (a int, b int GENERATED ALWAYS AS (f40(a)) STORED)",
			} {
				assertCode(t, execSQLErr(c, sql), CodeInvalidObjectDefinition)
			}
		})
	}
}

// TestEndlessDefaults holds a call whose defaults expand without end to
// PostgreSQL 12.22's and 18.7's answer, which stop at their stack depth
// limit (54001): the planner expands every default of a call before it
// folds or inlines it, whether the body reads the parameter or not. A
// function called on a call of itself that passes what it reads expands
// once.
func TestEndlessDefaults(t *testing.T) {
	const loop = "CREATE FUNCTION f(x int DEFAULT 1) RETURNS int LANGUAGE sql %[1]s AS 'SELECT x'; CREATE OR REPLACE FUNCTION f(x int DEFAULT public.f()) RETURNS int LANGUAGE sql %[1]s AS 'SELECT x';"
	tests := []struct {
		name, sql, code string
	}{
		{"strict index", fmt.Sprintf(loop, "STRICT") + "CREATE INDEX ON t ((f()))", CodeStatementTooComplex},
		{"index", fmt.Sprintf(loop, "") + "CREATE INDEX ON t ((f()))", CodeStatementTooComplex},
		{"generation expression", fmt.Sprintf(loop, "STRICT") + "CREATE TABLE g (a int, b int GENERATED ALWAYS AS (f() + a) STORED)", CodeStatementTooComplex},
		{"default unread", "CREATE FUNCTION f(x int, y int DEFAULT 1) RETURNS int LANGUAGE sql AS 'SELECT x'; CREATE OR REPLACE FUNCTION f(x int, y int DEFAULT public.f(1)) RETURNS int LANGUAGE sql AS 'SELECT x'; CREATE INDEX ON t ((f(a)))", CodeStatementTooComplex},
		{"call of itself", "CREATE FUNCTION f(x int, y int DEFAULT 1) RETURNS int LANGUAGE sql STRICT AS 'SELECT x + y'; CREATE INDEX ON t ((f(f(a))))", ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, "CREATE TABLE t (a int)")
				err := execSQLErr(c, tt.sql)
				if tt.code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, tt.code)
			})
		}
	}
}

// TestIndexExprPlanning holds what CREATE INDEX's mutability check reads
// of a NULLIF and of nested SQL functions, and the search path it analyzes
// an inlined body on, to PostgreSQL 12.22's through 18.7's answers: 14
// folds a NULLIF, and 17 analyzes a body on pg_catalog, pg_temp, where a
// function of public named unqualified is not found. A partition key and
// a generation expression keep the session's path.
func TestIndexExprPlanning(t *testing.T) {
	const setup = `CREATE TABLE t (a int, x float8);
CREATE SCHEMA s;
CREATE FUNCTION s.ieq(int, int) RETURNS bool LANGUAGE sql VOLATILE AS 'SELECT false';
CREATE OPERATOR s.= (leftarg = int, rightarg = int, function = s.ieq);
CREATE FUNCTION f(float8) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT CASE WHEN false THEN $1 + $1 ELSE 1::float8 END';
CREATE FUNCTION g(float8) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT f($1)';
CREATE FUNCTION gi(float8) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT f($1)';
CREATE FUNCTION gq(float8) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT public.f($1)';
CREATE FUNCTION gs(float8) RETURNS float8 LANGUAGE sql IMMUTABLE SET search_path = public AS 'SELECT f($1)';`
	const (
		refused  = CodeInvalidObjectDefinition
		notFound = CodeUndefinedFunction
	)
	tests := []struct {
		name, sql string
		codes     map[Version]string // by release; a release not named accepts
	}{
		{"NULLIF under an equality of another schema", "SET search_path = s, pg_catalog, public; CREATE INDEX ON public.t ((random() + NULLIF(1, 1)))",
			map[Version]string{PG12: refused, PG13: refused, PG14: refused, PG16: refused, PG17: refused, PG18: refused}},
		{"NULLIF of a constant and itself", "CREATE INDEX ON t ((random() + NULLIF(1, 1)))", map[Version]string{PG12: refused, PG13: refused}},
		{"NULLIF of NULL", "CREATE INDEX ON t ((random() + NULLIF(NULL::int, 1)))", map[Version]string{PG12: refused, PG13: refused}},
		{"volatile argument a nested body reads twice", "CREATE INDEX ON t ((gq(random())))",
			map[Version]string{PG12: refused, PG13: refused, PG14: refused, PG16: refused, PG17: refused, PG18: refused}},
		{"column a nested body reads twice", "CREATE INDEX ON t ((gq(x)))", nil},
		{"body naming a function unqualified", "CREATE INDEX ON t ((g(x)))", map[Version]string{PG17: notFound, PG18: notFound}},
		{"immutable body naming a function unqualified", "CREATE INDEX ON t ((gi(x)))", map[Version]string{PG17: notFound, PG18: notFound}},
		{"predicate naming a function unqualified", "CREATE INDEX ON t (a) WHERE gi(x) > 0", map[Version]string{PG17: notFound, PG18: notFound}},
		{"exclusion naming a function unqualified", "ALTER TABLE t ADD EXCLUDE USING btree ((gi(x)) WITH =)", map[Version]string{PG17: notFound, PG18: notFound}},
		{"function setting its search path", "CREATE INDEX ON t ((gs(x)))", nil},
		{"partition key naming a function unqualified", "CREATE TABLE k (x float8) PARTITION BY RANGE ((gi(x)))", nil},
		{"generation expression naming a function unqualified", "CREATE TABLE g1 (x float8, y float8 GENERATED ALWAYS AS (gi(x)) STORED)", nil},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG13, PG14, PG16, PG17, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if want := tt.codes[v]; want != "" {
					assertCode(t, err, want)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestInlinedConstantArguments holds a generation expression's mutability
// check to PostgreSQL 12.22's and 18.7's answers where a SQL function's
// body decides a CASE or COALESCE by a parameter: the planner substitutes
// the constant argument first, through each inlining.
func TestInlinedConstantArguments(t *testing.T) {
	const setup = `CREATE FUNCTION f(flag boolean) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT CASE WHEN flag THEN random() ELSE 0::float8 END';
CREATE FUNCTION g(x int) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT CASE x WHEN 1 THEN random() ELSE 0::float8 END';
CREATE FUNCTION h(x int) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT CASE WHEN x < 2 THEN 0::float8 ELSE random() END';
CREATE FUNCTION k(x int) RETURNS int LANGUAGE sql VOLATILE AS 'SELECT COALESCE(x, random()::int)';
CREATE FUNCTION o(flag boolean) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT f(flag)';`
	const refused = CodeInvalidObjectDefinition
	tests := []struct {
		name, expr, code string
	}{
		{"FALSE dropping a volatile arm", "f(false) + a", ""},
		{"TRUE taking a volatile arm", "f(true) + a", refused},
		{"simple CASE operand of another value", "g(2) + a", ""},
		{"simple CASE operand matching a volatile arm", "g(1) + a", refused},
		{"integer ordering taking a constant arm", "h(1) + a", ""},
		{"integer ordering falling to a volatile ELSE", "h(5) + a", refused},
		{"COALESCE ended by a constant", "k(1) + a", ""},
		{"FALSE through two inlinings", "o(false) + a", ""},
		{"TRUE through two inlinings", "o(true) + a", refused},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, "CREATE TABLE t (a int, b float8 GENERATED ALWAYS AS ("+tt.expr+") STORED)")
				if tt.code != "" {
					assertCode(t, err, tt.code)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestPlannedCallArguments holds the mutability check to PostgreSQL
// 12.22's and 18.7's answers where what a call's argument becomes decides
// it: a simple CASE's comparison keeps the cast that brings its operand to
// the = it resolves, a parameter read twice costs what its argument costs
// once simplified, and a field of a row passed as an argument is the
// expression written for it.
func TestPlannedCallArguments(t *testing.T) {
	const setup = `CREATE TYPE e AS ENUM ('x', 'y');
CREATE FUNCTION e_int(e) RETURNS int VOLATILE LANGUAGE sql AS 'SELECT 1';
CREATE CAST (e AS int) WITH FUNCTION e_int(e) AS IMPLICIT;
CREATE FUNCTION f(x e) RETURNS int VOLATILE LANGUAGE sql AS 'SELECT CASE x WHEN 1 THEN 1 ELSE 0 END';
CREATE FUNCTION twice(int) RETURNS int VOLATILE LANGUAGE sql AS 'SELECT $1 + $1';
CREATE TYPE pair AS (x int, y float8);
CREATE FUNCTION fx(p pair) RETURNS int VOLATILE LANGUAGE sql AS 'SELECT (p).x';
CREATE FUNCTION fy(p pair) RETURNS float8 VOLATILE LANGUAGE sql AS 'SELECT (p).y';
CREATE FUNCTION costly(int) RETURNS int IMMUTABLE LANGUAGE sql COST 100 AS 'SELECT $1';
CREATE FUNCTION yes() RETURNS boolean LANGUAGE sql VOLATILE AS 'SELECT true';
CREATE FUNCTION no() RETURNS boolean LANGUAGE sql VOLATILE AS 'SELECT false';
CREATE FUNCTION one() RETURNS int LANGUAGE sql VOLATILE AS 'SELECT 1';
CREATE FUNCTION same(timestamptz) RETURNS boolean VOLATILE LANGUAGE sql AS 'SELECT CASE WHEN false THEN $1 = $1 ELSE true END';
CREATE TYPE e2 AS ENUM ('x');
CREATE FUNCTION e2_int(e2) RETURNS int VOLATILE LANGUAGE plpgsql AS 'begin return 1; end';
CREATE CAST (e2 AS int) WITH FUNCTION e2_int(e2) AS IMPLICIT;
CREATE FUNCTION nf(x int) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT random() + NULLIF(x, x)';
CREATE FUNCTION g(x float8 DEFAULT random()) RETURNS float8 LANGUAGE sql IMMUTABLE SECURITY DEFINER AS 'SELECT x';
CREATE FUNCTION f0() RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT public.g()';
CREATE FUNCTION gp(x float8 DEFAULT random()) RETURNS float8 LANGUAGE plpgsql IMMUTABLE AS 'begin return x; end';
CREATE TABLE t (a int, b e);`
	const refused = CodeInvalidObjectDefinition
	tests := []struct {
		name, sql, code string
	}{
		{"simple CASE by a volatile cast in an inlined body", "CREATE INDEX ON t ((f(b)))", refused},
		{"simple CASE by a volatile cast", "CREATE INDEX ON t ((CASE b WHEN 1 THEN 1 ELSE 0 END))", refused},
		{"costly call in a dropped arm of an argument read twice", "CREATE TABLE g (a int, c int GENERATED ALWAYS AS (twice(CASE WHEN false THEN length(to_tsvector('english'::regconfig, a::text)) ELSE a END)) STORED)", ""},
		{"costly call in a kept arm of an argument read twice", "CREATE TABLE g (a int, c int GENERATED ALWAYS AS (twice(CASE WHEN a > 0 THEN length(to_tsvector('english'::regconfig, a::text)) ELSE a END)) STORED)", refused},
		{"costly call of constants in an argument read twice", "CREATE TABLE g (a int, c int GENERATED ALWAYS AS (twice(length(to_tsvector('english'::regconfig, 'x')) + a)) STORED)", ""},
		{"field of a row argument beside a volatile one", "CREATE TABLE g (a int, c int GENERATED ALWAYS AS (fx(ROW(a, random())::pair)) STORED)", ""},
		{"volatile field of a row argument", "CREATE TABLE g (a int, c float8 GENERATED ALWAYS AS (fy(ROW(a, random())::pair)) STORED)", refused},
		{"costly SQL call inlined in an argument read twice", "CREATE TABLE g (a int, c int GENERATED ALWAYS AS (twice(costly(a))) STORED)", ""},
		{"CASE taking a column arm by an inlined TRUE", "CREATE TABLE g (a int, c float8 GENERATED ALWAYS AS (CASE WHEN yes() THEN a::float8 ELSE random() END) STORED)", ""},
		{"CASE dropping a volatile arm by an inlined FALSE", "CREATE TABLE g (a int, c float8 GENERATED ALWAYS AS (CASE WHEN no() THEN random() ELSE a::float8 END) STORED)", ""},
		{"CASE taking a volatile arm by an inlined TRUE", "CREATE TABLE g (a int, c float8 GENERATED ALWAYS AS (CASE WHEN yes() THEN random() ELSE a::float8 END) STORED)", refused},
		{"volatile cast of a dropped comparison in an argument read twice", "CREATE TABLE g (a int, c boolean GENERATED ALWAYS AS (same(CASE 1 WHEN 1 THEN now() WHEN 'x'::e THEN now() END)) STORED)", ""},
		{"inlined cast of a kept comparison in an argument read twice", "CREATE TABLE g (a int, c boolean GENERATED ALWAYS AS (same(CASE a WHEN 1 THEN now() WHEN 'x'::e THEN now() END)) STORED)", ""},
		{"volatile cast of a kept comparison in an argument read twice", "CREATE TABLE g (a int, c boolean GENERATED ALWAYS AS (same(CASE a WHEN 1 THEN now() WHEN 'x'::e2 THEN now() END)) STORED)", refused},
		{"PL/pgSQL cast of a dropped comparison in an argument read twice", "CREATE TABLE g (a int, c boolean GENERATED ALWAYS AS (same(CASE 1 WHEN 1 THEN now() WHEN 'x'::e2 THEN now() END)) STORED)", ""},
		{"kept call given a volatile default in an inlined body", "CREATE INDEX ON t ((f0()))", refused},
		{"kept call given a volatile default", "CREATE INDEX ON t ((gp()))", refused},
		{"kept call given its argument", "CREATE INDEX ON t ((gp(a)))", ""},
		{"stable call left of an argument read twice", "CREATE TABLE g (a int, c boolean GENERATED ALWAYS AS (same(CASE WHEN false THEN clock_timestamp() ELSE now() END)) STORED)", ""},
		{"volatile call kept in an argument read twice", "CREATE TABLE g (a int, c boolean GENERATED ALWAYS AS (same(CASE WHEN a > 0 THEN clock_timestamp() ELSE now() END)) STORED)", refused},
		{"COALESCE ended by an inlined constant", "CREATE TABLE g (a int, c int GENERATED ALWAYS AS (COALESCE(one(), random()::int) + a) STORED)", ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if tt.code != "" {
					assertCode(t, err, tt.code)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestFoldedValuesByRelease holds the mutability check to PostgreSQL's
// answers where a release decides: from 14 a NULLIF of an inlined body's
// parameter given one constant twice folds to NULL, and a cast from jsonb
// is no value the check can count on, as 18 casts a JSON null to NULL and
// 12 to 17 fail planning on it.
func TestFoldedValuesByRelease(t *testing.T) {
	const setup = `CREATE TABLE t (a int);
CREATE FUNCTION nf(x int) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT random() + NULLIF(x, x)';`
	refused := CodeInvalidObjectDefinition
	all := []Version{PG12, PG13, PG14, PG18}
	tests := []struct {
		name, sql string
		releases  []Version
		codes     map[Version]string // by release; a release not named accepts
	}{
		{"NULLIF of a parameter given one constant", "CREATE TABLE g (a int, c float8 GENERATED ALWAYS AS (nf(1)) STORED)", all, map[Version]string{PG12: refused, PG13: refused}},
		{"NULLIF of a parameter given a column", "CREATE TABLE g (a int, c float8 GENERATED ALWAYS AS (nf(a)) STORED)", all, map[Version]string{PG12: refused, PG13: refused, PG14: refused, PG18: refused}},
		// 12 to 17 fail planning with 22023, which the check, evaluating
		// no cast, does not reach.
		{"COALESCE past a cast of a JSON null", "CREATE INDEX ON t ((COALESCE(('null'::jsonb)::float8, random())))", []Version{PG18}, map[Version]string{PG18: refused}},
		{"COALESCE ended by a cast integer", "CREATE INDEX ON t ((COALESCE(1::float8, random())))", all, nil},
	}
	for _, tt := range tests {
		for _, v := range tt.releases {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if want := tt.codes[v]; want != "" {
					assertCode(t, err, want)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestSyncedPartitionKeyKept holds that a partition key installed from a
// synced snapshot is not checked for mutability: the server holding it
// accepted it, and one the check cannot fold, as COALESCE(abs(1), ...),
// which PostgreSQL accepts, would otherwise lose the table.
func TestSyncedPartitionKeyKept(t *testing.T) {
	c := New()
	c.installingSnapshot = true
	execSQL(t, c, "CREATE TABLE k (a int) PARTITION BY RANGE ((a + COALESCE(abs(1), random()::int)))")
	c.installingSnapshot = false
	if rel := c.GetRelation("public", "k"); rel == nil || rel.RelKind != 'p' {
		t.Fatalf("synced partitioned table: got %+v", rel)
	}
}

// TestSimpleCaseEquality holds CREATE INDEX's mutability check of a simple
// CASE to PostgreSQL 12.22's and 18.7's answers where its comparison is not
// a built-in immutable =: the planner calls an operator of another schema
// on the operand's constant, so its arm is not settled by the constants
// written, and keeps a mutable = unless a strict one is given a NULL. A SQL
// function whose body compares by a mutable = is not inlined.
func TestSimpleCaseEquality(t *testing.T) {
	const setup = `CREATE TABLE t (a int, d date);
CREATE SCHEMA s;
CREATE FUNCTION s.f_false(int, int) RETURNS bool IMMUTABLE LANGUAGE sql AS 'SELECT false';
CREATE FUNCTION s.f_plf(int, int) RETURNS bool IMMUTABLE LANGUAGE plpgsql AS 'begin return false; end';
CREATE FUNCTION s.f_plv(int, int) RETURNS bool VOLATILE LANGUAGE plpgsql AS 'begin return $1 = $2; end';
CREATE FUNCTION s.f_svol(int, int) RETURNS bool VOLATILE STRICT LANGUAGE plpgsql AS 'begin return $1 = $2; end';
CREATE FUNCTION s.f_vol(int, int) RETURNS bool VOLATILE LANGUAGE sql AS 'SELECT $1 OPERATOR(pg_catalog.=) $2';
CREATE FUNCTION f(d date) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT CASE d WHEN ''2020-01-01''::timestamptz THEN 1 ELSE 0 END';`
	const refused = CodeInvalidObjectDefinition
	tests := []struct {
		name, fn, sql, code string
	}{
		{"constant equal by an operator answering false", "f_false", "CREATE INDEX ON t ((CASE 1 WHEN 1 THEN a ELSE random()::int END))", refused},
		{"constant equal by a PL/pgSQL operator", "f_plf", "CREATE INDEX ON t ((CASE 1 WHEN 1 THEN a ELSE random()::int END))", refused},
		{"constant by a volatile operator", "f_plv", "CREATE INDEX ON t ((CASE 1 WHEN 1 THEN a END))", refused},
		{"NULL by a volatile operator", "f_plv", "CREATE INDEX ON t ((CASE NULL::int WHEN 1 THEN a END))", refused},
		{"NULL by a strict volatile operator", "f_svol", "CREATE INDEX ON t ((CASE NULL::int WHEN 1 THEN a END))", ""},
		{"constant by an inlined volatile operator", "f_vol", "CREATE INDEX ON t ((CASE 1 WHEN 1 THEN a END))", ""},
		{"column by an inlined volatile operator", "f_vol", "CREATE INDEX ON t ((CASE a WHEN 1 THEN 1 END))", refused},
		{"text beside an integer operator", "f_false", "CREATE INDEX ON t ((CASE 'a'::text WHEN 'a' THEN a ELSE random()::int END))", ""},
		{"column by a stable built-in operator", "", "CREATE INDEX ON t ((CASE d WHEN '2020-01-01'::timestamptz THEN 1 END))", refused},
		{"column by a stable built-in operator with NULL", "", "CREATE INDEX ON t ((CASE d WHEN NULL::timestamptz THEN 1 END))", ""},
		{"constant by a stable built-in operator", "", "CREATE INDEX ON t ((CASE '2020-01-01'::date WHEN '2020-01-01'::timestamptz THEN a END))", refused},
		{"immutable function comparing by a stable built-in operator", "", "CREATE INDEX ON t ((f(d)))", ""},
		{"generation expression of an immutable function comparing by a stable built-in operator", "", "CREATE TABLE g1 (d date, y int GENERATED ALWAYS AS (f(d)) STORED)", ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				if tt.fn != "" {
					execSQL(t, c, "CREATE OPERATOR s.= (leftarg = int, rightarg = int, function = s."+tt.fn+"); SET search_path = s, public, pg_catalog")
				}
				err := execSQLErr(c, tt.sql)
				if tt.code != "" {
					assertCode(t, err, tt.code)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestCoercedWhenValues holds a simple CASE whose WHEN value is NULL cast to
// the type its = takes to PostgreSQL 12.22's and 18.7's answers: the arm is
// dropped only when the cast value folds to NULL, which a cast called on NULL
// input need not answer.
func TestCoercedWhenValues(t *testing.T) {
	const setup = `CREATE TABLE t (a int);
CREATE TYPE e AS ENUM ('x', 'y');
CREATE TYPE e2 AS ENUM ('x', 'y');
CREATE TYPE e3 AS ENUM ('x', 'y');
CREATE FUNCTION e_int(e) RETURNS int VOLATILE CALLED ON NULL INPUT LANGUAGE plpgsql AS 'begin return (random()*10)::int; end';
CREATE CAST (e AS int) WITH FUNCTION e_int(e) AS IMPLICIT;
CREATE FUNCTION e2_int(e2) RETURNS int VOLATILE STRICT LANGUAGE plpgsql AS 'begin return (random()*10)::int; end';
CREATE CAST (e2 AS int) WITH FUNCTION e2_int(e2) AS IMPLICIT;
CREATE FUNCTION e3_int(e3) RETURNS int IMMUTABLE CALLED ON NULL INPUT LANGUAGE plpgsql AS 'begin return 1; end';
CREATE CAST (e3 AS int) WITH FUNCTION e3_int(e3) AS IMPLICIT;
CREATE FUNCTION fnull(x int) RETURNS int VOLATILE LANGUAGE sql AS 'SELECT CASE x WHEN NULL::public.e THEN 1 ELSE 0 END';
CREATE FUNCTION fnull2(x int) RETURNS int VOLATILE LANGUAGE sql AS 'SELECT CASE x WHEN NULL::public.e2 THEN 1 ELSE 0 END';
CREATE FUNCTION fnull3(x int) RETURNS float8 VOLATILE LANGUAGE sql AS 'SELECT CASE 1 WHEN NULL::public.e3 THEN random() ELSE x END';
CREATE FUNCTION fnull4(x int) RETURNS int VOLATILE LANGUAGE sql AS 'SELECT CASE 1 WHEN NULL::public.e THEN 1 ELSE x END';`
	const refused = CodeInvalidObjectDefinition
	tests := []struct {
		name, sql, code string
	}{
		{"column beside NULL by a volatile cast called on NULL", "CREATE INDEX ON t ((fnull(a)))", refused},
		{"column beside NULL by a strict volatile cast", "CREATE INDEX ON t ((fnull2(a)))", ""},
		{"constant beside NULL by an immutable cast called on NULL", "CREATE INDEX ON t ((fnull3(a)))", refused},
		{"constant beside NULL by a volatile cast called on NULL", "CREATE INDEX ON t ((fnull4(a)))", refused},
		{"NULL by a volatile cast called on NULL in a CASE beside a column", "CREATE INDEX ON t ((COALESCE(CASE 1 WHEN NULL::e THEN 1 END, a)))", refused},
		{"NULL by a strict volatile cast in a CASE folding to NULL", "CREATE INDEX ON t ((COALESCE(CASE 1 WHEN NULL::e2 THEN 1 END, a)))", ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if tt.code != "" {
					assertCode(t, err, tt.code)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestRepeatedArgumentCost holds an argument a SQL function's body reads
// twice to PostgreSQL 12.22's and 18.7's answers: the planner inlines the
// call only when what the argument calls costs at most ten operators, a
// scalar array comparison costing its operator for half the elements of its
// array, an I/O coercion its two I/O functions, and GREATEST one operator.
func TestRepeatedArgumentCost(t *testing.T) {
	const setup = `CREATE TABLE t (a int, c int[]);
CREATE FUNCTION twice(x boolean) RETURNS boolean VOLATILE LANGUAGE sql AS 'SELECT x OR x';`
	const refused = CodeInvalidObjectDefinition
	ints := func(from, to int) string {
		var s []string
		for i := from; i <= to; i++ {
			s = append(s, fmt.Sprint(i))
		}
		return strings.Join(s, ",")
	}
	repeat := func(s, sep string, n int) string {
		return strings.Join(slices.Repeat([]string{s}, n), sep)
	}
	var greatest []string
	for i := 1; i <= 6; i++ {
		greatest = append(greatest, fmt.Sprintf("GREATEST(a, %d)", i))
	}
	tests := []struct {
		name, arg, code string
	}{
		{"ARRAY of 16", "a = ANY(ARRAY[" + ints(1, 16) + "])", ""},
		{"ARRAY of 20", "a = ANY(ARRAY[" + ints(1, 20) + "])", ""},
		{"ARRAY of 21", "a = ANY(ARRAY[" + ints(1, 21) + "])", refused},
		{"ARRAY of 32", "a = ANY(ARRAY[" + ints(1, 32) + "])", refused},
		{"array literal of 20", "a = ANY('{" + ints(1, 20) + "}'::int[])", ""},
		{"array literal of 22", "a = ANY('{" + ints(1, 22) + "}'::int[])", refused},
		{"IN list of 22", "a IN (" + ints(1, 22) + ")", refused},
		{"array column", "a = ANY(c)", ""},
		{"NULL array", "a = ANY(NULL::int[])", ""},
		{"two-dimensional ARRAY of 22", "a = ANY(ARRAY[[" + ints(1, 11) + "],[" + ints(12, 22) + "]])", refused},
		{"ARRAY of 20 reading a column", "a = ANY(ARRAY[a," + ints(2, 20) + "])", ""},
		{"ARRAY of 22 reading a column", "a = ANY(ARRAY[a," + ints(2, 22) + "])", refused},
		{"ARRAY of 10 read twice inlined", "twice(a = ANY(ARRAY[" + ints(1, 10) + "]))", ""},
		{"row comparison of 10", "ROW(" + repeat("a", ",", 10) + ") < ROW(" + repeat("1", ",", 10) + ")", ""},
		{"row comparison of 11", "ROW(" + repeat("a", ",", 11) + ") < ROW(" + repeat("1", ",", 11) + ")", refused},
		{"IS DISTINCT FROM 10 times", repeat("a IS DISTINCT FROM 1", " AND ", 10), ""},
		{"IS DISTINCT FROM 11 times", repeat("a IS DISTINCT FROM 1", " AND ", 11), refused},
		{"NULLIF 10 times", repeat("NULLIF(a, 1) IS NULL", " AND ", 10), ""},
		{"NULLIF 11 times", repeat("NULLIF(a, 1) IS NULL", " AND ", 11), refused},
		{"I/O coercions costing 10", "a::text::int + a::text::int > 0", ""},
		{"I/O coercions costing 11", "a::text::int + a::text::int + 0 > 0", refused},
		{"GREATEST 5 times", strings.Join(greatest[:5], " + ") + " > 0", ""},
		{"GREATEST 6 times", strings.Join(greatest, " + ") + " > 0", refused},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, "CREATE INDEX ON t ((twice("+tt.arg+")))")
				if tt.code != "" {
					assertCode(t, err, tt.code)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestNestedBooleanFolding holds calls of a SQL function whose body reads its
// boolean parameter twice, nested thirty deep around a constant, to
// PostgreSQL 12.22's and 18.7's answers, which fold them at once: the check
// reads each inlined body once, where reading each parameter's argument
// again doubles the work at every level.
func TestNestedBooleanFolding(t *testing.T) {
	const setup = `CREATE TABLE t (a int);
CREATE FUNCTION f(x boolean) RETURNS boolean VOLATILE LANGUAGE sql AS 'SELECT x AND x';`
	const refused = CodeInvalidObjectDefinition
	nest := func(inner string) string {
		return strings.Repeat("f(", 30) + inner + strings.Repeat(")", 30)
	}
	tests := []struct {
		name, sql, code string
	}{
		{"TRUE taking a column arm", "CREATE INDEX ON t ((CASE WHEN " + nest("true") + " THEN a END))", ""},
		{"FALSE dropping a volatile arm", "CREATE INDEX ON t ((CASE WHEN " + nest("false") + " THEN random() ELSE a END))", ""},
		{"TRUE taking a volatile arm", "CREATE INDEX ON t ((CASE WHEN " + nest("true") + " THEN random() ELSE a END))", refused},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				done := make(chan error, 1)
				go func() { done <- execSQLErr(c, tt.sql) }()
				var err error
				select {
				case err = <-done:
				case <-time.After(5 * time.Second):
					t.Fatal("the check did not finish in 5 seconds")
				}
				if tt.code != "" {
					assertCode(t, err, tt.code)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestArrayLiteralItems holds the count of an array constant's elements to
// what array_in reads of its text.
func TestArrayLiteralItems(t *testing.T) {
	tests := []struct {
		text string
		n    float64
		ok   bool
	}{
		{"{}", 0, true},
		{"{ }", 0, true},
		{"{1,2,3}", 3, true},
		{"{{1,2},{3,4}}", 4, true},
		{`{"a,b",c}`, 2, true},
		{`{a\,b,c}`, 2, true},
		{`{"a\"b", "c"}`, 2, true},
		{"[1:2]={1,2}", 2, true},
		{"{NULL,1}", 2, true},
		{"1,2", 0, false},
		{"{1,2", 0, false},
		{"{1}x", 0, false},
	}
	for _, tt := range tests {
		n, ok := arrayLiteralItems(tt.text)
		if ok != tt.ok || ok && n != tt.n {
			t.Errorf("arrayLiteralItems(%q) = %v, %v; want %v, %v", tt.text, n, ok, tt.n, tt.ok)
		}
	}
}

// TestFoldedNullArms holds expressions whose parts fold to NULL to
// PostgreSQL 12.22's and 18.7's answers: an arm of a simple CASE whose
// comparison folds to NULL is dropped with its result, NOT of NULL and AND
// or OR of NULL and the value that does not decide it fold to NULL, which a
// strict call then answers, and COLLATE and a field of a composite keep a
// strict function's body strict, so the planner inlines it.
func TestFoldedNullArms(t *testing.T) {
	const setup = `CREATE TABLE t (a int, s text);
CREATE TYPE pair AS (x int, y float8);
CREATE FUNCTION fcase(x int) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT CASE x WHEN NULL THEN random() ELSE x END';
CREATE FUNCTION fcase2(x int) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT CASE x WHEN NULL::int THEN random() WHEN 1 THEN 2 ELSE x END';
CREATE FUNCTION fcase3(x int) RETURNS float8 LANGUAGE sql VOLATILE AS 'SELECT CASE x WHEN 1 THEN random() ELSE x END';
CREATE FUNCTION fcoll(x text) RETURNS text LANGUAGE sql VOLATILE STRICT AS 'SELECT x COLLATE "C"';
CREATE FUNCTION fsx(p pair) RETURNS int LANGUAGE sql VOLATILE STRICT AS 'SELECT (p).x';`
	const refused = CodeInvalidObjectDefinition
	generated := func(expr string) string {
		return "CREATE TABLE g (a int, b float8 GENERATED ALWAYS AS (" + expr + ") STORED)"
	}
	tests := []struct {
		name, sql, code string
	}{
		{"column beside a NULL arm in an inlined body", generated("fcase(a)"), ""},
		{"index on a column beside a NULL arm in an inlined body", "CREATE INDEX ON t ((fcase(a)))", ""},
		{"column beside a typed NULL arm in an inlined body", generated("fcase2(a)"), ""},
		{"column beside a kept volatile arm in an inlined body", generated("fcase3(a)"), refused},
		{"column beside a NULL arm", generated("CASE a WHEN NULL THEN random() ELSE a END"), ""},
		{"strict body with COLLATE", "CREATE TABLE g (s text, b text GENERATED ALWAYS AS (fcoll(s)) STORED)", ""},
		{"index on a strict body with COLLATE", "CREATE INDEX ON t ((fcoll(s)))", ""},
		{"strict body selecting a field", "CREATE TABLE g (a int, c int GENERATED ALWAYS AS (fsx(ROW(a, 1)::pair)) STORED)", ""},
		{"NOT NULL", generated("random() + (NOT NULL::boolean)::int"), ""},
		{"NOT NOT NULL", generated("random() + (NOT (NOT NULL::boolean))::int"), ""},
		{"NULL AND TRUE", generated("random() + (NULL::boolean AND true)::int"), ""},
		{"NOT (NULL AND TRUE)", generated("random() + (NOT (NULL::boolean AND true))::int"), ""},
		{"NULL OR FALSE", generated("random() + (NULL::boolean OR false)::int"), ""},
		{"NULL AND NULL", generated("random() + (NULL::boolean AND NULL)::int"), ""},
		{"NULL AND FALSE", generated("random() + (NULL::boolean AND false)::int"), refused},
		{"NULL OR TRUE", generated("random() + (NULL::boolean OR true)::int"), refused},
		{"NULL AND a column", generated("random() + (NULL::boolean AND a > 0)::int"), refused},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if tt.code != "" {
					assertCode(t, err, tt.code)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestCollatedConstants holds constants under COLLATE to PostgreSQL 12.22's
// and 18.7's answers: planning folds COLLATE of a constant to the constant,
// so a NULL one makes a strict call NULL, one other than NULL ends a
// COALESCE, and an array one counts its elements.
func TestCollatedConstants(t *testing.T) {
	const setup = `CREATE TABLE t (a int, s text);
CREATE FUNCTION twice(x boolean) RETURNS boolean VOLATILE LANGUAGE sql AS 'SELECT x OR x';`
	const refused = CodeInvalidObjectDefinition
	ints := func(n int) string {
		var s []string
		for i := 1; i <= n; i++ {
			s = append(s, fmt.Sprintf("'%d'", i))
		}
		return strings.Join(s, ",")
	}
	tests := []struct {
		name, sql, code string
	}{
		{"NULL under COLLATE in a strict call", `CREATE TABLE g (a int, b text GENERATED ALWAYS AS (random()::text || (NULL::text COLLATE "C")) STORED)`, ""},
		{"value under COLLATE ending a COALESCE", `CREATE TABLE g (a int, b text GENERATED ALWAYS AS (COALESCE('x' COLLATE "C", random()::text)) STORED)`, ""},
		{"column under COLLATE in a strict call", `CREATE TABLE g (s text, b text GENERATED ALWAYS AS (random()::text || (s COLLATE "C")) STORED)`, refused},
		{"ARRAY of 20 under COLLATE read twice", `CREATE INDEX ON t ((twice(s = ANY(ARRAY[` + ints(20) + `] COLLATE "C"))))`, ""},
		{"ARRAY of 22 under COLLATE read twice", `CREATE INDEX ON t ((twice(s = ANY(ARRAY[` + ints(22) + `] COLLATE "C"))))`, refused},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if tt.code != "" {
					assertCode(t, err, tt.code)
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
