package catalog

import (
	"fmt"
	"testing"
)

// TestBoolChainsDeparse: a chain of ANDs or of ORs is one node, as gram.y's
// makeAndExpr and makeOrExpr build it, so a constraint or a view writes it
// flat, a parenthesized link of the chain included; a chain inside a right
// operand stays nested. Every text is what pg_get_constraintdef answered
// on PostgreSQL 12.22 and 18.7, and pg_get_viewdef on 18.7 (12.22 writes
// the view's columns qualified, t.k, around the same flat chain).
func TestBoolChainsDeparse(t *testing.T) {
	checks := map[string]string{
		"c1": "((k IS NOT NULL) AND (k >= 100) AND (k < 200))",
		"c2": "((k > 1) AND (j > 1) AND (k < 9))",
		"c3": "((k > 1) AND ((j > 1) AND (k < 9)))",
		"c4": "((k > 1) OR (j > 1) OR (k = 5))",
	}
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, `CREATE TABLE t (k int, j int,
  CONSTRAINT c1 CHECK (k IS NOT NULL AND k >= 100 AND k < 200),
  CONSTRAINT c2 CHECK ((k > 1 AND j > 1) AND k < 9),
  CONSTRAINT c3 CHECK (k > 1 AND (j > 1 AND k < 9)),
  CONSTRAINT c4 CHECK (k > 1 OR j > 1 OR k = 5));
CREATE VIEW v AS SELECT k FROM t WHERE k > 1 AND k < 5 AND k <> 3 OR k IS NULL;`)
			for _, con := range c.consByRel[c.schemaByName["public"].Relations["t"].OID] {
				if want, ok := checks[con.Name]; ok && con.CheckExpr != want {
					t.Errorf("%s: CHECK %s, want CHECK %s", con.Name, con.CheckExpr, want)
				}
			}
			if v != PG18 {
				return
			}
			def, err := c.GetViewDefinition("public", "v")
			if err != nil {
				t.Fatal(err)
			}
			if want := " SELECT k\n   FROM t\n  WHERE (((k > 1) AND (k < 5) AND (k <> 3)) OR (k IS NULL));"; def != want {
				t.Errorf("view:\n%q\nwant\n%q", def, want)
			}
		})
	}
}
