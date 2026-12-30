package parser

import "testing"

// TestAccountAnswers holds forms on which the documentation is silent or loose to
// what a Snowflake account (release 10.44) said of each when it parsed the
// statement.
func TestAccountAnswers(t *testing.T) {
	accepted := []string{
		// Types: what Oracle writes, and what the account ignores.
		"CREATE TABLE t (a VARCHAR2(5), b DEC(5, 2), c CHARACTER VARYING(5))",
		"CREATE TABLE t (a VARCHAR(), b CHAR(5 BYTE), c STRING(5 CHAR))",
		"CREATE TABLE t (a FLOAT(5), b REAL(), c FLOAT8(5))",
		// Conditions in parentheses are operands, and a comparison takes what follows IS and IN.
		"SELECT (a IS NULL) IS NULL, (EXISTS (SELECT 1)) = 1, a = (NOT b)",
		"SELECT a IS NULL = b IS NULL, a IN (1) = 2, a IS NULL NOT IN (1)",
		"SELECT a LIKE 'x' IS NULL, a BETWEEN 1 AND 2 IS NULL, a = b IS NULL",
		"SELECT a IS NOT DISTINCT FROM b + 1, NOT EXISTS (SELECT 1) AND NOT a = b",
		"SELECT n BETWEEN 1 IS NULL AND 2, n BETWEEN 1 IS NOT DISTINCT FROM 2 AND 3",
		// Paths.
		"SELECT a.b.c, a:b.c, a[0].b, $1.a, $1:a.b, (a):b, f(a):b, a::VARIANT:b",
		// Scripting.
		"BEGIN RETURN :x; END",
		"BEGIN SYSTEM$LOG('info', 'x'); IF (a) THEN f(); END IF; END",
		"EXPLAIN PLAN FOR SELECT 1",
		`COPY INTO t FROM @s."a-b"/x`,
		`COPY INTO t FROM '@"a b"/x'`,
		"EXPLAIN USING JSON PLAN FOR SELECT 1",
		"SELECT * FROM t MATCH_RECOGNIZE (PATTERN (^ (a | b)+ c{2,} $) DEFINE a AS TRUE)",
	}
	for _, sql := range accepted {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q): %v", sql, err)
		}
	}
	refused := []string{
		"CREATE TABLE t (a VARCHAR(5, 2))",
		"CREATE TABLE t (a TIMESTAMP(5, 2))",
		"CREATE TABLE t (a BINARY(5, 2))",
		"CREATE TABLE t (a DOUBLE(5))",
		"CREATE TABLE t (a NUMBER())",
		"SELECT a IS NULL IS NULL",
		"SELECT a IS NULL + 1",
		"SELECT a IN (1) IS NULL",
		"SELECT a IN (1) || 'x'",
		"SELECT a IN (1)::INT",
		"SELECT EXISTS (SELECT 1) = 1",
		"SELECT 1 + EXISTS (SELECT 1)",
		"SELECT a = NOT b",
		"SELECT a LIKE NOT b",
		"SELECT n BETWEEN 1 AND NOT 2",
		"SELECT (a).b",
		"SELECT f(a).b",
		"SELECT CASE WHEN a THEN b END.c",
		"SELECT 0x1F",
		"SELECT 12e",
		"SELECT SUM(a) OVER (ORDER BY b RANGE INTERVAL '1' DAY PRECEDING) FROM t",
		"UPDATE t SET IDENTIFIER('a') = 1",
		"BEGIN x : = 1; END",
		"BEGIN a.f(1); END",
		`BEGIN "f"(1); END`,
		"BEGIN f(x => 1); END",
		"BEGIN f(1,); END",
		"BEGIN f(1) + 1; END",
		"EXPLAIN PLAN SELECT 1",
		"MERGE INTO t USING u ON a = b",
		"TRUNCATE MATERIALIZED VIEW v",
		"SELECT * FROM t MATCH_RECOGNIZE (PATTERN (a))",
		"SELECT * FROM t MATCH_RECOGNIZE (DEFINE a AS TRUE)",
	}
	for _, sql := range refused {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) succeeded, want an error", sql)
		}
	}
}
