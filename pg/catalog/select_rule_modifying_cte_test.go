package catalog

import "testing"

// TestSelectRuleModifyingCTE holds DefineQueryRewrite's refusal (0A000) of
// a rule on SELECT whose action has a data-modifying statement in WITH,
// which comes after the INSTEAD SELECT check and before the event
// qualification and the view checks. Every code here is what
// postgres:12.22 and postgres:18.7 answered.
func TestSelectRuleModifyingCTE(t *testing.T) {
	const base = "CREATE TABLE t (a int);\nCREATE VIEW v AS SELECT a FROM t;\n"
	tests := []dependencyCase{
		{name: "view rule", sql: `CREATE OR REPLACE RULE "_RETURN" AS ON SELECT TO v DO INSTEAD WITH d AS (DELETE FROM t RETURNING a) SELECT a FROM d`, pg12: "0A000", pg18: "0A000"},
		{name: "before event qualification", sql: `CREATE OR REPLACE RULE "_RETURN" AS ON SELECT TO v WHERE true DO INSTEAD WITH d AS (DELETE FROM t RETURNING a) SELECT a FROM d`, pg12: "0A000", pg18: "0A000"},
		{name: "before already a view", sql: `CREATE RULE r AS ON SELECT TO v DO INSTEAD WITH d AS (DELETE FROM t RETURNING a) SELECT a FROM d`, pg12: "0A000", pg18: "0A000"},
		{name: "table", setup: "CREATE TABLE t2 (a int);", sql: `CREATE RULE "_RETURN" AS ON SELECT TO t2 DO INSTEAD WITH d AS (DELETE FROM t RETURNING a) SELECT a FROM d`, pg12: "0A000", pg18: "42809"},
		{name: "not instead", sql: `CREATE RULE r AS ON SELECT TO v DO ALSO WITH d AS (DELETE FROM t RETURNING a) SELECT a FROM d`, pg12: "0A000", pg18: "0A000"},
		{name: "reading WITH", sql: `CREATE OR REPLACE RULE "_RETURN" AS ON SELECT TO v DO INSTEAD WITH d AS (SELECT a FROM t) SELECT a FROM d`, pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)
}
