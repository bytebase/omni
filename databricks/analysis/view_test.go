package analysis

import (
	"testing"

	"github.com/google/go-cmp/cmp"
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
			want:  "SELECT * FROM `cat`.`sch`.`a` UNION ALL TABLE `cat`.`sch`.`b` UNION ALL SELECT * FROM f(TABLE(`cat`.`sch`.`c`))",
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
			query: "SELECT * FROM delta.`/mnt/t` JOIN h@v3 JOIN IDENTIFIER('t')",
			want:  "SELECT * FROM delta.`/mnt/t` JOIN `cat`.`sch`.`h`@v3 JOIN IDENTIFIER('t')",
			reads: []string{"cat.sch.h"},
		},
		{name: "a statement that is not a query", query: "DROP TABLE t"},
		{name: "two queries", query: "SELECT * FROM t; SELECT * FROM t"},
		{name: "text the parser does not accept", query: "SELECT 1 + FROM t WHERE"},
		{name: "nothing", query: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, reads := QualifyReads(tc.query, func(parts []string) []string {
				switch {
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
