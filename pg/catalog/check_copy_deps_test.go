package catalog

import (
	"slices"
	"testing"
)

// TestCheckCopyDependencies holds a CHECK constraint CREATE TABLE copies,
// through INHERITS, LIKE INCLUDING CONSTRAINTS and PARTITION OF, to what
// the DDL corpus records on 12 to 18 (ct.create.inherits_check,
// ct.create.like_constraints, ctp.partition_of.inherits): the copy depends
// normally on the columns its expression reads, beside its automatic
// dependency on its key columns, as the parent's does.
func TestCheckCopyDependencies(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, `CREATE TABLE p (a int, b text, CONSTRAINT ck_a CHECK (a > 0));
CREATE TABLE ci (c int) INHERITS (p);
CREATE TABLE cl (LIKE p INCLUDING CONSTRAINTS);
CREATE TABLE pt (a int, b text, CONSTRAINT ck_a CHECK (a > 0)) PARTITION BY RANGE (a);
CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (0) TO (10);`)
		for _, name := range []string{"p", "ci", "cl", "pt", "pt1"} {
			rel := c.GetRelation("public", name)
			con := c.constraintNamed(rel, "ck_a")
			if con == nil {
				t.Fatalf("on %d: %s has no ck_a", v, name)
			}
			var got []DepType
			for _, d := range c.deps {
				if d.ObjType == 'c' && d.ObjOID == con.OID && d.RefType == 'r' && d.RefOID == rel.OID && d.RefSubID == 1 {
					got = append(got, d.DepType)
				}
			}
			slices.Sort(got)
			if want := []DepType{DepAuto, DepNormal}; !slices.Equal(got, want) {
				t.Errorf("on %d: %s.ck_a depends on column a as %q, want %q", v, name, got, want)
			}
		}
	}
}
