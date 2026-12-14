package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
	pgparser "github.com/bytebase/omni/redshift/parser"
)

func TestExecStopsAtFirstError(t *testing.T) {
	c := New()
	err := c.Exec(`
		CREATE TABLE t1 (id int);
		CREATE TABLE t1 (id int);
		CREATE TABLE t2 (id int);`)
	assertErrorCode(t, err, CodeDuplicateTable)
	if c.GetRelation("", "t1") == nil {
		t.Error("t1 is missing")
	}
	if c.GetRelation("", "t2") != nil {
		t.Error("t2 was created after the failing statement")
	}
}

func TestExecSkipsQueriesAndDML(t *testing.T) {
	c := New()
	if err := c.Exec(`
		CREATE TABLE t (id int);
		INSERT INTO t VALUES (1);
		UPDATE t SET id = 2;
		DELETE FROM t;
		SELECT missing FROM nowhere;
		CREATE VIEW v AS SELECT id FROM t;`); err != nil {
		t.Fatal(err)
	}
	if c.GetRelation("", "v") == nil {
		t.Error("v is missing")
	}
}

func TestExecRefusesOtherStatements(t *testing.T) {
	for _, sql := range []string{
		"ALTER TABLE t ADD COLUMN b int",
		"DROP TABLE t",
		"GRANT SELECT ON t TO PUBLIC",
		"COMMENT ON TABLE t IS 'x'",
		"SET search_path = public",
	} {
		c := New()
		if err := c.Exec("CREATE TABLE t (a int)"); err != nil {
			t.Fatal(err)
		}
		if err := c.Exec(sql); err == nil {
			t.Errorf("%s: no error", sql)
		}
	}
}

func TestExecParseError(t *testing.T) {
	if err := New().Exec("CREATE TABLE (;"); err == nil {
		t.Error("no error")
	}
}

// parseStmts parses SQL and returns a slice of nodes.
func parseStmts(t *testing.T, sql string) []nodes.Node {
	t.Helper()
	list, err := pgparser.Parse(sql)
	if err != nil {
		t.Fatalf("parse error: %v\nSQL: %s", err, sql)
	}
	if list == nil || len(list.Items) == 0 {
		t.Fatalf("parse returned no statements\nSQL: %s", sql)
	}
	out := make([]nodes.Node, len(list.Items))
	for i, item := range list.Items {
		if raw, ok := item.(*nodes.RawStmt); ok {
			out[i] = raw.Stmt
		} else {
			out[i] = item
		}
	}
	return out
}
