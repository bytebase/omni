package parsertest

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// findFKConstraint finds a FOREIGN KEY constraint in table elements.
func findFKConstraint(t *testing.T, stmt *nodes.CreateStmt) *nodes.Constraint {
	t.Helper()
	for _, elt := range stmt.TableElts.Items {
		switch v := elt.(type) {
		case *nodes.Constraint:
			if v.Contype == nodes.CONSTR_FOREIGN {
				return v
			}
		case *nodes.ColumnDef:
			if v.Constraints != nil {
				for _, c := range v.Constraints.Items {
					if cc, ok := c.(*nodes.Constraint); ok && cc.Contype == nodes.CONSTR_FOREIGN {
						return cc
					}
				}
			}
		}
	}
	return nil
}

func TestForeignKeyOnDeleteSetNullNoColumns(t *testing.T) {
	input := "CREATE TABLE t (a int, FOREIGN KEY (a) REFERENCES p(id) ON DELETE SET NULL)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt := result.Items[0].(*nodes.CreateStmt)
	fk := findFKConstraint(t, stmt)
	if fk == nil {
		t.Fatal("expected a FOREIGN KEY constraint")
	}

	if fk.FkDelaction != 'n' {
		t.Errorf("expected FkDelaction='n' (SET NULL), got %q", fk.FkDelaction)
	}
}
