package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestAddColumnForeignKeyRecursion holds ADD COLUMN ... REFERENCES to what
// the DDL corpus records on PostgreSQL 12 to 18 (at.add_column.foreign_key):
// an inheritance child takes the column but not the foreign key, and every
// partition below takes a clone of the parent's foreign key, of the
// parent's name, linked to the parent's.
func TestAddColumnForeignKeyRecursion(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, `CREATE TABLE tgt (a int PRIMARY KEY);
CREATE TABLE p (k int) PARTITION BY RANGE (k);
CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (k);
CREATE TABLE p11 PARTITION OF p1 FOR VALUES FROM (0) TO (5);
CREATE TABLE ip (k int);
CREATE TABLE ic () INHERITS (ip);
ALTER TABLE p ADD COLUMN q int REFERENCES tgt (a);
ALTER TABLE ip ADD COLUMN q int REFERENCES tgt (a);`)
		var got []string
		for _, name := range []string{"p", "p1", "p11", "ip", "ic"} {
			rel := c.GetRelation("public", name)
			if _, ok := rel.colByName["q"]; !ok {
				t.Errorf("on %d: %s has no column q", v, name)
			}
			for _, con := range c.consByRel[rel.OID] {
				if con.Type != ConstraintFK {
					continue
				}
				parent := "-"
				if pc := c.constraints[con.ConParentID]; pc != nil {
					parent = c.relationByOID[pc.RelOID].Name + "." + pc.Name
				}
				got = append(got, fmt.Sprintf("%s.%s<%s", name, con.Name, parent))
			}
		}
		want := "p.p_q_fkey<- p1.p_q_fkey<p.p_q_fkey p11.p_q_fkey<p1.p_q_fkey ip.ip_q_fkey<-"
		if s := strings.Join(got, " "); s != want {
			t.Errorf("on %d: foreign keys\n  got  %s\n  want %s", v, s, want)
		}
	}
}
