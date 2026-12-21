package parser

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestForeignPartitionElements: CREATE FOREIGN TABLE ... PARTITION OF takes
// OptTypedTableElementList (gram.y:5713), as CREATE TABLE ... PARTITION OF
// does, so its list holds column options, a ColumnDef with no type, and table
// constraints. compat.tsv's suite:foreign-partition-elements holds what
// PostgreSQL accepts there.
func TestForeignPartitionElements(t *testing.T) {
	list, err := Parse("CREATE FOREIGN TABLE a PARTITION OF b (c WITH OPTIONS NOT NULL DEFAULT 1, d PRIMARY KEY, CONSTRAINT e CHECK (c > 0)) FOR VALUES FROM (1) TO (2) SERVER s")
	if err != nil {
		t.Fatal(err)
	}
	stmt, ok := list.Items[0].(*nodes.RawStmt).Stmt.(*nodes.CreateForeignTableStmt)
	if !ok {
		t.Fatalf("got %T, want a CreateForeignTableStmt", list.Items[0].(*nodes.RawStmt).Stmt)
	}
	if stmt.Base.Partbound == nil || stmt.Servername != "s" {
		t.Fatalf("got bound %v and server %q, want a bound and server s", stmt.Base.Partbound, stmt.Servername)
	}
	elts := stmt.Base.TableElts.Items
	if len(elts) != 3 {
		t.Fatalf("got %d elements, want 3", len(elts))
	}
	c, ok := elts[0].(*nodes.ColumnDef)
	if !ok || c.Colname != "c" || c.TypeName != nil || !hasConstraint(c, nodes.CONSTR_NOTNULL) || !hasConstraint(c, nodes.CONSTR_DEFAULT) {
		t.Errorf("first element: got %#v, want column c with no type, NOT NULL and a default", elts[0])
	}
	d, ok := elts[1].(*nodes.ColumnDef)
	if !ok || d.Colname != "d" || d.TypeName != nil || !hasConstraint(d, nodes.CONSTR_PRIMARY) {
		t.Errorf("second element: got %#v, want column d with no type and a PRIMARY KEY", elts[1])
	}
	if e, ok := elts[2].(*nodes.Constraint); !ok || e.Contype != nodes.CONSTR_CHECK || e.Conname != "e" {
		t.Errorf("third element: got %#v, want CHECK constraint e", elts[2])
	}
}

func hasConstraint(c *nodes.ColumnDef, kind nodes.ConstrType) bool {
	if c.Constraints == nil {
		return false
	}
	for _, n := range c.Constraints.Items {
		if con, ok := n.(*nodes.Constraint); ok && con.Contype == kind {
			return true
		}
	}
	return false
}
