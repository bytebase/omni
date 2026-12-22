package catalog

import (
	"fmt"
	"testing"
)

// TestNamespaceAndAggregateLevelChecks holds what a query's FROM items let
// a reference see, and how a CTE reference counts toward an aggregate's
// level, to PostgreSQL's answers: 12.22, 13.23, 14.25 and 18.7. The right
// side of a FULL or RIGHT join cannot refer to its left side's items, nor an
// UPDATE's FROM items to the table it changes (check_lateral_ref_ok, 42P10);
// a table name two FROM items have is ambiguous (scanNameSpaceForRefname,
// 42P09); and a CTE below an aggregate's level is a lower-level variable on
// 13 and refused on 14 (check_agg_arguments).
func TestNamespaceAndAggregateLevelChecks(t *testing.T) {
	const setup = `CREATE SCHEMA s1; CREATE SCHEMA s2;
CREATE TABLE t (a int, b text);
CREATE TABLE t2 (a int, b text);
CREATE TABLE u (a int, b text);
CREATE TABLE s1.u (a int, b text);
CREATE TABLE s2.u (a int, c text);
CREATE DOMAIN d_srf AS integer;
CREATE FUNCTION f_srf(d_srf, d_srf) RETURNS SETOF boolean LANGUAGE sql AS $$ SELECT true $$;
CREATE OPERATOR = (LEFTARG = d_srf, RIGHTARG = d_srf, FUNCTION = f_srf);`
	all := func(code string) map[Version]string {
		return map[Version]string{PG12: code, PG13: code, PG14: code, PG18: code}
	}
	tests := []struct {
		name, sql string
		codes     map[Version]string // "" for success
	}{
		// check_lateral_ref_ok.
		{"FULL JOIN LATERAL reading the left side", "SELECT * FROM t x FULL JOIN LATERAL (SELECT x.a) s ON true", all(CodeInvalidColumnReference)},
		{"RIGHT JOIN LATERAL reading the left side", "SELECT * FROM t x RIGHT JOIN LATERAL (SELECT x.a) s ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL in a view", "CREATE VIEW v AS SELECT * FROM t x FULL JOIN LATERAL (SELECT x.a AS z) s ON true", all(CodeInvalidColumnReference)},
		{"LEFT JOIN LATERAL reading the left side", "SELECT * FROM t x LEFT JOIN LATERAL (SELECT x.a AS z) s ON true", all("")},
		{"JOIN LATERAL reading the left side", "SELECT * FROM t x JOIN LATERAL (SELECT x.a AS z) s ON true", all("")},
		{"FULL JOIN of a function reading the left side", "SELECT * FROM t x FULL JOIN generate_series(1, x.a) g ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN of a function WITH ORDINALITY", "SELECT * FROM t x FULL JOIN LATERAL unnest(ARRAY[x.a]) WITH ORDINALITY g ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL reading a left column unqualified", "SELECT * FROM t x FULL JOIN LATERAL (SELECT b AS z) s ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL reading the left row", "SELECT * FROM t x FULL JOIN LATERAL (SELECT x AS z) s ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL expanding the left row", "SELECT * FROM t x FULL JOIN LATERAL (SELECT x.*) s ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL passing the left row", "SELECT * FROM t x FULL JOIN LATERAL (SELECT row_to_json(x.*) AS z) s ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL reading an earlier FROM item", "SELECT * FROM t y, t x FULL JOIN LATERAL (SELECT y.a AS z) s ON true", all("")},
		{"FULL JOIN of a join reading the left side", "SELECT * FROM t x FULL JOIN (t y JOIN LATERAL (SELECT x.a AS z) s ON true) ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL reading a left join's alias", "SELECT * FROM (t x JOIN t y USING (a, b)) j FULL JOIN LATERAL (SELECT j.a AS z) s ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL reading a left CTE", "CREATE VIEW v AS WITH c AS (SELECT 1 AS k) SELECT * FROM c FULL JOIN LATERAL (SELECT c.k AS z) s ON true", all(CodeInvalidColumnReference)},
		{"FULL JOIN of a subquery reading the left side", "SELECT * FROM t x FULL JOIN (SELECT x.a AS z) s ON true", all(CodeUndefinedTable)},
		{"ON condition inside the right side reading the left side", "SELECT * FROM t x FULL JOIN (t y JOIN t z ON x.a = y.a) ON true", all(CodeUndefinedTable)},
		{"FULL JOIN condition", "SELECT * FROM t x FULL JOIN t y ON x.a = y.a", all("")},
		{"UPDATE FROM ON condition reading the target", "CREATE RULE r AS ON INSERT TO t2 DO INSTEAD UPDATE u SET a = 1 FROM t JOIN t2 x ON u.a = t.a", all(CodeUndefinedTable)},
		{"UPDATE FROM LATERAL reading the target", "CREATE RULE r AS ON INSERT TO t2 DO INSTEAD UPDATE u SET a = 1 FROM t, LATERAL (SELECT u.a AS z) s", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL reading an outer table of the left side's name and another schema", "CREATE VIEW v AS SELECT (SELECT 1 FROM s1.u FULL JOIN LATERAL (SELECT s2.u.a) r ON true LIMIT 1) AS x FROM s2.u", all("")},
		{"FULL JOIN LATERAL reading the left side's table by its schema", "CREATE VIEW v AS SELECT (SELECT 1 FROM s1.u FULL JOIN LATERAL (SELECT s1.u.a) r ON true LIMIT 1) AS x FROM s2.u", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL expanding an outer table of the left side's name", "CREATE VIEW v AS SELECT (SELECT 1 FROM s1.u FULL JOIN LATERAL (SELECT s2.u.*) r ON true LIMIT 1) AS x FROM s2.u", all("")},
		{"FULL JOIN LATERAL passing an outer table of the left side's name", "CREATE VIEW v AS SELECT (SELECT 1 FROM s1.u FULL JOIN LATERAL (SELECT row_to_json(s2.u.*) AS z) r ON true LIMIT 1) AS x FROM s2.u", all("")},
		{"FULL JOIN LATERAL expanding the left side's table by its schema", "CREATE VIEW v AS SELECT (SELECT 1 FROM s1.u FULL JOIN LATERAL (SELECT s1.u.*) r ON true LIMIT 1) AS x FROM s2.u", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL reading an outer column past a left unaliased join", "CREATE VIEW v AS SELECT (SELECT 1 FROM (t x CROSS JOIN t y) FULL JOIN LATERAL (SELECT c AS z) z ON true LIMIT 1) AS x FROM s2.u", all("")},
		{"FULL JOIN LATERAL reading an outer table a left join's alias conceals", "CREATE VIEW v AS SELECT (SELECT 1 FROM (t CROSS JOIN t2) AS j FULL JOIN LATERAL (SELECT t.a AS z) r ON true LIMIT 1) AS x FROM t", all("")},
		{"FULL JOIN LATERAL expanding an outer table a left join's alias conceals", "CREATE VIEW v AS SELECT (SELECT 1 FROM (t CROSS JOIN t2) AS j FULL JOIN LATERAL (SELECT t.*) r ON true LIMIT 1) AS x FROM t", all("")},
		{"FULL JOIN LATERAL passing an outer table a left join's alias conceals", "CREATE VIEW v AS SELECT (SELECT 1 FROM (t CROSS JOIN t2) AS j FULL JOIN LATERAL (SELECT row_to_json(t) AS z) r ON true LIMIT 1) AS x FROM t", all("")},
		{"FULL JOIN LATERAL reading a table a left join's alias conceals", "CREATE VIEW v AS SELECT (SELECT 1 FROM (t CROSS JOIN t2) AS j FULL JOIN LATERAL (SELECT t.a AS z) r ON true LIMIT 1) AS x FROM u", all(CodeUndefinedTable)},
		{"FULL JOIN LATERAL reading a left join by its alias", "CREATE VIEW v AS SELECT (SELECT 1 FROM (t CROSS JOIN t2) AS j FULL JOIN LATERAL (SELECT j.b AS z) r ON true LIMIT 1) AS x FROM t", all(CodeInvalidColumnReference)},
		{"FULL JOIN LATERAL reading a column a left unaliased join has twice", "CREATE VIEW v AS SELECT (SELECT 1 FROM (t x CROSS JOIN t y) FULL JOIN LATERAL (SELECT b) z ON true LIMIT 1) AS a FROM u", all(CodeAmbiguousColumn)},
		{"FULL JOIN LATERAL reading a left unaliased join's column", "CREATE VIEW v AS SELECT (SELECT 1 FROM (t x CROSS JOIN s2.u y) FULL JOIN LATERAL (SELECT c AS z) z ON true LIMIT 1) AS x FROM t", all(CodeInvalidColumnReference)},
		// scanNameSpaceForRefname.
		{"table name a join alias hides", "CREATE VIEW v AS SELECT u.a FROM (s1.u CROSS JOIN t2) AS j, s2.u", all("")},
		{"column of a table name two FROM items have", "SELECT u.a FROM s1.u, s2.u", all(CodeAmbiguousAlias)},
		{"view reading a table name two FROM items have", "CREATE VIEW v AS SELECT u.a FROM s1.u, s2.u", all(CodeAmbiguousAlias)},
		{"missing column of a table name two FROM items have", "SELECT u.zz FROM s1.u, s2.u", all(CodeAmbiguousAlias)},
		{"column of a schema-qualified table", "SELECT s1.u.a FROM s1.u, s2.u", all("")},
		{"star of a table name two FROM items have", "SELECT u.* FROM s1.u, s2.u", all(CodeAmbiguousAlias)},
		{"row of a table name two FROM items have passed", "SELECT row_to_json(u.*) FROM s1.u, s2.u", all(CodeAmbiguousAlias)},
		{"row of a table name two FROM items have", "SELECT u FROM s1.u, s2.u", all(CodeAmbiguousAlias)},
		{"column two FROM items have", "SELECT a FROM s1.u, s2.u", all(CodeAmbiguousColumn)},
		{"column one of two FROM items has", "SELECT c FROM s1.u, s2.u", all("")},
		{"table name of an inner level", "SELECT (SELECT u.a FROM s2.u) FROM s1.u", all("")},
		{"table name two outer FROM items have", "SELECT (SELECT u.a) FROM s1.u, s2.u", all(CodeAmbiguousAlias)},
		{"ON condition reading a table name two inputs have", "SELECT 1 FROM s1.u JOIN s2.u ON u.a = 1", all(CodeAmbiguousAlias)},
		// check_agg_arguments: CTE references.
		{"outer aggregate over a nested CTE", "CREATE VIEW v AS SELECT (WITH c(x) AS (SELECT 1) SELECT count((SELECT t.a FROM c))) FROM t",
			map[Version]string{PG12: "", PG13: "", PG14: CodeFeatureNotSupported, PG18: CodeFeatureNotSupported}},
		{"outer aggregate's direct argument over a nested CTE", "CREATE VIEW v AS SELECT (WITH c(x) AS (SELECT 0.5::float8) SELECT percentile_disc((SELECT x FROM c)) WITHIN GROUP (ORDER BY t.a)) FROM t",
			map[Version]string{PG12: "", PG13: CodeGroupingError, PG14: CodeFeatureNotSupported, PG18: CodeFeatureNotSupported}},
		{"aggregate over a nested CTE, grouped", "CREATE VIEW v AS SELECT (WITH c(x) AS (SELECT 1) SELECT count((SELECT t.a FROM c))) FROM t GROUP BY b",
			map[Version]string{PG12: "", PG13: CodeGroupingError, PG14: CodeFeatureNotSupported, PG18: CodeFeatureNotSupported}},
		{"GROUPING over a nested CTE", "CREATE VIEW v AS SELECT (WITH c(x) AS (SELECT 1) SELECT GROUPING((SELECT t.a FROM c))) FROM t GROUP BY (SELECT 1)",
			map[Version]string{PG12: CodeGroupingError, PG13: CodeGroupingError, PG14: CodeFeatureNotSupported, PG18: CodeFeatureNotSupported}},
		{"aggregate over a CTE of its own arguments", "CREATE VIEW v AS SELECT (SELECT count((WITH c(x) AS (SELECT 1) SELECT t.a FROM c))) FROM t", all("")},
		{"aggregate over a CTE of its own level", "CREATE VIEW v AS WITH c(x) AS (SELECT 1) SELECT count((SELECT t.a FROM c)) FROM t", all("")},
		{"aggregate over a nested CTE alone", "CREATE VIEW v AS SELECT (WITH c(x) AS (SELECT 1) SELECT count((SELECT x FROM c))) FROM t", all("")},
		{"aggregate over a FROM subquery of a nested CTE", "CREATE VIEW v AS SELECT (WITH c(x) AS (SELECT 1) SELECT count(s.y) FROM (SELECT t.a AS y FROM c) s) FROM t", all("")},
		{"aggregate over a set-returning operator", "CREATE VIEW v AS SELECT count(1::d_srf = 1::d_srf) FROM t", all(CodeFeatureNotSupported)},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG13, PG14, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := runStatements(t, c, tt.sql)
				if code := tt.codes[v]; code == "" {
					if err != nil {
						t.Fatal(err)
					}
				} else {
					assertCode(t, err, code)
				}
			})
		}
	}
}
