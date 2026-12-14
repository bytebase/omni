package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
	pgparser "github.com/bytebase/omni/redshift/parser"
)

// =============================================================================
// Implicit shell type tests
// =============================================================================

func TestImplicitShellType_SQLRejects(t *testing.T) {
	c := New()

	// SQL function should NOT auto-create shell types — should get type error.
	err := execSQLErr(c, `CREATE FUNCTION bar(text) RETURNS nonexistent_type AS 'body' LANGUAGE SQL;`)
	if err == nil {
		t.Fatal("expected error for SQL function with nonexistent return type")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("unexpected error: %v", err)
	}
}

// =============================================================================
// Helpers
// =============================================================================

// execSQL parses and executes SQL, fataling on error.
func execSQL(t *testing.T, c *Catalog, sql string) {
	t.Helper()
	stmts := mustParse(t, sql)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("execSQL(%q): %v", sql, err)
		}
	}
}

// execSQLErr parses and executes SQL, returning the first error.
func execSQLErr(c *Catalog, sql string) error {
	list, err := pgparser.Parse(sql)
	if err != nil {
		return err
	}
	if list == nil {
		return nil
	}
	for _, item := range list.Items {
		var node nodes.Node
		if raw, ok := item.(*nodes.RawStmt); ok {
			node = raw.Stmt.(nodes.Node)
		} else {
			node = item.(nodes.Node)
		}
		if err := c.ProcessUtility(node); err != nil {
			return err
		}
	}
	return nil
}

// mustParse parses SQL and returns statement nodes.
func mustParse(t *testing.T, sql string) []nodes.Node {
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
