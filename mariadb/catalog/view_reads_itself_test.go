package catalog

import (
	"context"
	"testing"
)

// TestDatabaseMetadataViewReadsItself: a view may come to read itself, or two
// views each other. Resolving its columns ends all the same: following it for
// ever overflows the stack, which kills the process.
func TestDatabaseMetadataViewReadsItself(t *testing.T) {
	for name, script := range map[string]string{
		"renamed to the table it reads": `
			CREATE TABLE t (a INT, b INT); CREATE VIEW v AS SELECT a, b FROM t;
			DROP TABLE t; RENAME TABLE v TO t;`,
		"replaced by a query of itself": `
			CREATE TABLE t (a INT, b INT); CREATE VIEW v AS SELECT a, b FROM t;
			CREATE OR REPLACE VIEW v AS SELECT a, b FROM v;`,
		"replaced by an expression over itself": `
			CREATE TABLE t (a INT, b INT); CREATE VIEW v AS SELECT a, b FROM t;
			CREATE OR REPLACE VIEW v AS SELECT IF(a > 0, a, b) AS a, COALESCE(a, b) + MAX(b) AS b FROM v GROUP BY a;`,
		"replaced by a union with itself": `
			CREATE TABLE t (a INT, b INT); CREATE VIEW v AS SELECT a, b FROM t;
			CREATE OR REPLACE VIEW v AS SELECT a, b FROM t UNION ALL SELECT b, a FROM v;`,
		"through a second view": `
			CREATE TABLE t (a INT, b INT); CREATE VIEW v AS SELECT a, b FROM t; CREATE VIEW w AS SELECT b AS a, a AS b FROM v;
			CREATE OR REPLACE VIEW v AS SELECT a, b FROM w;`,
	} {
		t.Run(name, func(t *testing.T) {
			c := New()
			for _, sql := range []string{"CREATE DATABASE rel; USE rel;", script} {
				if _, err := c.Exec(sql, nil); err != nil {
					t.Fatal(err)
				}
			}
			meta := c.DatabaseMetadata("rel")
			for _, view := range meta.Schemas[0].Views {
				if len(view.Columns) != 2 {
					t.Errorf("view %s has %d columns, want 2", view.Name, len(view.Columns))
				}
			}
			// A synced schema may hold such a view too.
			loaded := New()
			if _, err := loaded.LoadMetadata(context.Background(), meta); err != nil {
				t.Fatalf("load: %v", err)
			}
			loaded.DatabaseMetadata("rel")
		})
	}
}
