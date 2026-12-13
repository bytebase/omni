package parser

import (
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// TestClauseForms parses the clause forms no other test writes: an optional
// WITH or FORCE, a name of fewer parts, and quoted names that keep their quotes.
func TestClauseForms(t *testing.T) {
	for _, sql := range []string{
		"CREATE VIEW v (c WITH PROJECTION POLICY p) AS SELECT c FROM t",
		"CREATE VIEW v (c COMMENT 'x' WITH PROJECTION POLICY p COMMENT 'y') AS SELECT c FROM t",
		"ALTER VIEW v ADD COLUMN c INT WITH PROJECTION POLICY p",
		"ALTER VIEW v ALTER c SET MASKING POLICY m FORCE",
		"ALTER VIEW v ALTER c SET PROJECTION POLICY p FORCE",
		"EXECUTE NOTEBOOK PROJECT db.s.np MAIN_FILE = 'nb.ipynb' COMPUTE_POOL = 'c' QUERY_WAREHOUSE = 'w' RUNTIME = 'r' ARGUMENTS = :args",
	} {
		mustParseOne(t, sql)
	}

	drop, ok := mustParseOne(t, "DROP INDEX s.t.i").(*ast.DropStmt)
	if !ok || drop.Table.String() != "s.t" || drop.Name.String() != "i" {
		t.Errorf("DROP INDEX s.t.i = %+v, want index i on s.t", drop)
	}
	undrop, ok := mustParseOne(t, "UNDROP TABLE t").(*ast.UndropStmt)
	if !ok || undrop.ObjectType() != "TABLE" {
		t.Errorf("UNDROP TABLE t = %+v, want a table", undrop)
	}

	svc, ok := mustParseOne(t, `CREATE CORTEX SEARCH SERVICE svc TEXT INDEXES a VECTOR INDEXES "v 2" ATTRIBUTES a WAREHOUSE = wh TARGET_LAG = '1 day' AS SELECT 1`).(*ast.ObjectStmt)
	if !ok {
		t.Fatal("CREATE CORTEX SEARCH SERVICE is no ObjectStmt")
	}
	var indexes []*ast.CopyOption
	for _, c := range svc.Clauses {
		if c.Keywords == "VECTOR INDEXES" {
			indexes = c.Options
		}
	}
	if len(indexes) != 1 || indexes[0].Name != `"v 2"` {
		t.Errorf("vector indexes = %+v, want the quoted name", indexes)
	}
}
