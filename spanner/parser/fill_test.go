package parser

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/spanner/ast"
)

// TestParse_ReachesEverySubquery holds the tree of a File to holding the parse
// of each query in the text, wherever the text has it, and the parser to
// rejecting a malformed one there. Each query to find reads table q.
func TestParse_ReachesEverySubquery(t *testing.T) {
	for _, sql := range []string{
		// Expressions that ast.File.Unplaced holds.
		"@{x=(SELECT 1 FROM q)} SELECT 1",
		"SELECT@{x=(SELECT 1 FROM q)} 1",
		"SELECT 1 FROM t@{x=1, y=(SELECT 1 FROM q)} JOIN@{x=(SELECT 1 FROM q)} u ON TRUE",
		"SELECT WITH DIFFERENTIAL_PRIVACY OPTIONS (epsilon=(SELECT 1 FROM q), delta=1) COUNT(*) FROM t",
		"SELECT ANON_COUNT(* WITH REPORT(format=(SELECT 1 FROM q))) FROM t",
		"SELECT SUM(a HAVING MIN b GROUP BY (SELECT 1 FROM q), c) FROM t",
		"DELETE t.a[(SELECT 1 FROM q)] WHERE TRUE",
		"UPDATE t SET a[(SELECT 1 FROM q)] = (SELECT 1 FROM q) WHERE TRUE",
		// The same inside parentheses.
		"SELECT (SELECT 1 FROM t@{x=(SELECT 1 FROM q)})",
		"SELECT 1 FROM (t@{x=(SELECT 1 FROM q)} JOIN u ON TRUE)",
		"SELECT ARRAY(SELECT 1 FROM t@{x=EXISTS(SELECT 1 FROM q@{x=ARRAY(SELECT 1 FROM q)})})",

		// Statements whose expressions no query holds.
		"GRAPH g MATCH (n) WHERE n.a IN (SELECT 1 FROM q) RETURN (SELECT 1 FROM q) AS x ORDER BY (SELECT 1 FROM q)",
		"CREATE VIEW v SQL SECURITY INVOKER AS SELECT (SELECT 1 FROM q) AS a",
		"CREATE TABLE t (a INT64 DEFAULT ((SELECT 1 FROM q))) PRIMARY KEY (a)",
		"ALTER TABLE t SET OPTIONS (x = (SELECT 1 FROM q))",
	} {
		file, err := Parse(sql)
		if err != nil {
			t.Errorf("%s: %v", sql, err)
			continue
		}
		found := map[*ast.TableExpr]bool{}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.TableExpr:
				if n.Path != nil && strings.Join(n.Path.Parts, ".") == "q" {
					found[n] = true
				}
			case *ast.SubqueryExpr:
				if n.Query == nil {
					t.Errorf("%s: subquery %q has no Query", sql, n.RawText)
				}
			}
			return true
		})
		if want := strings.Count(sql, "FROM q"); len(found) != want {
			t.Errorf("%s: the tree holds %d queries of q, want %d", sql, len(found), want)
		}

		// Each query in turn with a stray name after its table.
		for i, at := 0, 0; ; i++ {
			next := strings.Index(sql[at:], "FROM q")
			if next < 0 {
				break
			}
			at += next + len("FROM q")
			if malformed := sql[:at] + " a b" + sql[at:]; !rejects(malformed) {
				t.Errorf("Parse accepts %s", malformed)
			}
		}
	}
}

func rejects(sql string) bool {
	_, err := Parse(sql)
	return err != nil
}
