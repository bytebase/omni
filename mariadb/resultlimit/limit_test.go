package resultlimit

import (
	"testing"

	"github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/mariadb/parser"
)

func TestRewriteSelect(t *testing.T) {
	const sql = "SELECT 'é' FROM t LIMIT 3, 20 FOR UPDATE;"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RewriteSelect(sql, list.Items[0].(*ast.SelectStmt), 5)
	if err != nil || got != "SELECT 'é' FROM t LIMIT 3, 5 FOR UPDATE;" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestRewriteDoesNotWrap(t *testing.T) {
	for _, sql := range []string{"SELECT (", "SELECT 1; SELECT 2", "SELECT * FROM t LIMIT ?"} {
		if got, err := Rewrite(sql, 5); err == nil || got != "" {
			t.Errorf("Rewrite(%q) = %q, %v", sql, got, err)
		}
	}
}
