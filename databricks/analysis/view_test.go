package analysis

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/databricks/parser"
)

func TestQualifyReads(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		// want is query itself where empty.
		want  string
		reads []string
	}{
		{
			name:  "one, two and three part names, and not a column, an alias or a string",
			query: "SELECT t.a, 'FROM t' FROM T JOIN other.u t2 ON t2.a = t.a JOIN x.y.z WHERE EXISTS (SELECT 1 FROM `odd-name`)",
			want:  "SELECT t.a, 'FROM t' FROM `cat`.`sch`.`T` JOIN `cat`.`other`.`u` t2 ON t2.a = t.a JOIN x.y.z WHERE EXISTS (SELECT 1 FROM `cat`.`sch`.`odd-name`)",
			reads: []string{"cat.other.u", "cat.sch.odd-name", "cat.sch.t", "x.y.z"},
		},
		{
			name:  "a CTE hides a table outside its own query, and not a qualified one",
			query: "WITH t AS (SELECT * FROM t) SELECT * FROM t JOIN other.t",
			want:  "WITH t AS (SELECT * FROM `cat`.`sch`.`t`) SELECT * FROM t JOIN `cat`.`other`.`t`",
			reads: []string{"cat.other.t", "cat.sch.t"},
		},
		{
			name:  "a name that does not resolve stays",
			query: "SELECT * FROM unknown, t",
			want:  "SELECT * FROM unknown, `cat`.`sch`.`t`",
			reads: []string{"cat.sch.t"},
		},
		{
			name:  "one table named three ways is read once",
			query: "SELECT * FROM Orders JOIN orders JOIN cat.sch.ORDERS",
			want:  "SELECT * FROM `cat`.`sch`.`Orders` JOIN `cat`.`sch`.`orders` JOIN cat.sch.ORDERS",
			reads: []string{"cat.sch.orders"},
		},
		{
			name:  "relations only Databricks has",
			query: "SELECT * FROM STREAM a.s JOIN m MATCH_RECOGNIZE (ORDER BY x PATTERN (p) DEFINE p AS x > 1)",
			want:  "SELECT * FROM STREAM `cat`.`a`.`s` JOIN `cat`.`sch`.`m` MATCH_RECOGNIZE (ORDER BY x PATTERN (p) DEFINE p AS x > 1)",
			reads: []string{"cat.a.s", "cat.sch.m"},
		},
		{
			name:  "a union, a TABLE shorthand and a table function's argument",
			query: "SELECT * FROM a UNION ALL TABLE b UNION ALL SELECT * FROM f(TABLE(c))",
			want:  "SELECT * FROM `cat`.`sch`.`a` UNION ALL TABLE `cat`.`sch`.`b` UNION ALL SELECT * FROM `cat`.`fn`.`f`(TABLE(`cat`.`sch`.`c`))",
			reads: []string{"cat.sch.a", "cat.sch.b", "cat.sch.c"},
		},
		{
			name:  "a FROM first and pipes",
			query: "FROM `my cat`.`my sch`.tbl |> JOIN t ON t.id = 1 |> SELECT *",
			want:  "FROM `my cat`.`my sch`.tbl |> JOIN `cat`.`sch`.`t` ON t.id = 1 |> SELECT *",
			reads: []string{"cat.sch.t", "my cat.my sch.tbl"},
		},
		{
			name:  "a version, and not files or a dynamic name",
			query: "SELECT * FROM delta.`/mnt/t` JOIN h@v3 JOIN IDENTIFIER('t' || x)",
			want:  "SELECT * FROM delta.`/mnt/t` JOIN `cat`.`sch`.`h`@v3 JOIN IDENTIFIER('t' || x)",
			reads: []string{"cat.sch.h"},
		},
		{
			name:  "a name that IDENTIFIER writes out, and a table with its schema after it",
			query: "BEGIN SELECT * FROM IDENTIFIER('t'), STREAM(u); SHOW COLUMNS IN t IN sch; END",
			want:  "BEGIN SELECT * FROM `cat`.`sch`.`t`, STREAM(`cat`.`sch`.`u`); SHOW COLUMNS IN `cat`.`sch`.`t`; END",
			reads: []string{"cat.sch.t", "cat.sch.u"},
		},
		{name: "a statement that names no table it reads", query: "DROP TABLE t"},
		{
			name:  "functions, which are not read",
			query: "SELECT f(a, s.g(b)), abs(c), `odd name`(1), c.d.e(2), IDENTIFIER('f')(1) FROM t, tf(1, TABLE(u)) x WHERE f(1) > 0",
			want:  "SELECT `cat`.`fn`.`f`(a, `cat`.`s`.`g`(b)), abs(c), `cat`.`fn`.`odd name`(1), c.d.e(2), IDENTIFIER('f')(1) FROM `cat`.`sch`.`t`, `cat`.`fn`.`tf`(1, TABLE(`cat`.`sch`.`u`)) x WHERE `cat`.`fn`.`f`(1) > 0",
			reads: []string{"cat.sch.t", "cat.sch.u"},
		},
		{
			name:  "a script",
			query: "BEGIN DECLARE x INT DEFAULT f(1); INSERT INTO t SELECT * FROM u; IF x > 0 THEN MERGE INTO m USING n ON m.a = n.a WHEN MATCHED THEN DELETE; END IF; CALL p(g(1)); UPDATE w SET a = 1; DELETE FROM w; TRUNCATE TABLE w; END",
			want:  "BEGIN DECLARE x INT DEFAULT `cat`.`fn`.`f`(1); INSERT INTO `cat`.`sch`.`t` SELECT * FROM `cat`.`sch`.`u`; IF x > 0 THEN MERGE INTO `cat`.`sch`.`m` USING `cat`.`sch`.`n` ON m.a = n.a WHEN MATCHED THEN DELETE; END IF; CALL `cat`.`fn`.`p`(`cat`.`fn`.`g`(1)); UPDATE `cat`.`sch`.`w` SET a = 1; DELETE FROM `cat`.`sch`.`w`; TRUNCATE TABLE `cat`.`sch`.`w`; END",
			reads: []string{"cat.sch.m", "cat.sch.n", "cat.sch.t", "cat.sch.u", "cat.sch.w"},
		},
		{name: "two queries", query: "SELECT * FROM t; SELECT * FROM t"},
		{name: "text the parser does not accept", query: "SELECT 1 + FROM t WHERE"},
		{name: "nothing", query: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, reads := QualifyReads(tc.query, func(parts []string, kind parser.NameKind) []string {
				switch {
				case kind == parser.NameFunction && parts[0] == "abs":
					return nil
				case kind != parser.NameTable && len(parts) == 1:
					return []string{"cat", "fn", parts[0]}
				case len(parts) == 2:
					return []string{"cat", parts[0], parts[1]}
				case parts[0] == "unknown":
					return nil
				default:
					return []string{"cat", "sch", parts[0]}
				}
			})
			want := tc.want
			if want == "" {
				want = tc.query
			}
			if got != want {
				t.Errorf("QualifyReads =\n  %s\nwant:\n  %s", got, want)
			}
			if diff := cmp.Diff(tc.reads, reads); diff != "" {
				t.Errorf("reads (-want +got):\n%s", diff)
			}
		})
	}
}

func TestQualifyExpression(t *testing.T) {
	resolve := func(parts []string, kind parser.NameKind) []string { return append([]string{"c", "s"}, parts...) }
	for expression, want := range map[string]string{
		"a + f(b) -- why\n * 2":                "a + `c`.`s`.`f`(b) -- why\n * 2",
		"(SELECT max(x) FROM t) + 1":           "(SELECT `c`.`s`.`max`(x) FROM `c`.`s`.`t`) + 1",
		"CASE WHEN a > 0 THEN f(1) ELSE 2 END": "CASE WHEN a > 0 THEN `c`.`s`.`f`(1) ELSE 2 END",
		"f(1":                                  "f(1",
	} {
		if got := QualifyExpression(expression, resolve); got != want {
			t.Errorf("QualifyExpression(%q) = %q, want %q", expression, got, want)
		}
	}
}

func TestIsQuery(t *testing.T) {
	for text, want := range map[string]bool{
		"SELECT 1": true, "WITH q AS (SELECT 1) SELECT * FROM q": true, "(SELECT 1)": true, "VALUES (1)": true,
		"a": false, "SELECT 1) + (SELECT 2": false, "": false, "SELECT 1; SELECT 2": false, "DROP TABLE t": false,
	} {
		if got := IsQuery(text); got != want {
			t.Errorf("IsQuery(%q) = %t, want %t", text, got, want)
		}
	}
}

func TestChangesSession(t *testing.T) {
	for statement, want := range map[string]bool{
		"USE CATALOG c":                       true,
		"USE SCHEMA s":                        true,
		"USE s":                               true,
		"SET CATALOG c":                       true,
		"SET spark.sql.ansi.enabled = false":  true,
		"SET VAR x = 1":                       true,
		"SET TIME ZONE 'UTC'":                 true,
		"RESET":                               true,
		"DECLARE x INT DEFAULT 1":             true,
		"DECLARE OR REPLACE VARIABLE x INT":   true,
		"DROP TEMPORARY VARIABLE x":           true,
		"BEGIN TRANSACTION":                   true,
		"COMMIT":                              true,
		"ROLLBACK":                            true,
		"EXECUTE IMMEDIATE 'USE s'":           true,
		"CREATE TEMPORARY VIEW v AS SELECT 1": true,
		"CREATE OR REPLACE TEMP VIEW v AS SELECT 1":     true,
		"CREATE TEMPORARY FUNCTION f() RETURN 1":        true,
		"NOT A STATEMENT":                               true,
		"CREATE OR REPLACE VIEW v AS SELECT 1":          false,
		"CREATE TABLE temporary (a INT)":                false,
		"INSERT INTO t VALUES (1)":                      false,
		"SELECT 1":                                      false,
		"BEGIN DECLARE x INT; SET x = 1; SELECT x; END": false,
	} {
		if got := ChangesSession(statement); got != want {
			t.Errorf("ChangesSession(%q) = %v, want %v", statement, got, want)
		}
	}
}
