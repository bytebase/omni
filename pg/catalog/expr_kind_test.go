package catalog

import (
	"fmt"
	"testing"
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
