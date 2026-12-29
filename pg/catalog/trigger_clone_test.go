package catalog

import (
	"slices"
	"testing"
)

// TestTriggerClones holds a partitioned table's row triggers on its
// partitions to PostgreSQL 12 and 18 (trigger.c, CreateTriggerFiringOn):
// each clone depends on its function, automatically on its partition, and
// on the columns it is UPDATE OF, but not on what its WHEN condition reads,
// which it takes analyzed already; a constraint trigger is cloned too, with
// a constraint of its own on the partition, by CREATE TRIGGER and by ATTACH
// PARTITION alike, and goes with the trigger it was cloned from.
func TestTriggerClones(t *testing.T) {
	const fixture = `CREATE FUNCTION tf() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NEW; END$$;
CREATE FUNCTION g(int) RETURNS bool LANGUAGE sql IMMUTABLE AS 'SELECT $1 > 0';
CREATE TABLE pt (a int, b int) PARTITION BY RANGE (a);
CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (0) TO (10);`
	clone := func(c *Catalog, rel, name string) *Trigger {
		r := c.GetRelation("public", rel)
		for _, trig := range c.triggersByRel[r.OID] {
			if trig.Name == name {
				return trig
			}
		}
		return nil
	}
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, fixture)
		execSQL(t, c, `CREATE TRIGGER tr AFTER UPDATE OF b ON pt FOR EACH ROW WHEN (g(NEW.a)) EXECUTE FUNCTION tf();
CREATE TABLE pt2 (a int, b int);
ALTER TABLE pt ATTACH PARTITION pt2 FOR VALUES FROM (10) TO (20);`)
		for _, rel := range []string{"pt1", "pt2"} {
			trig := clone(c, rel, "tr")
			if trig == nil {
				t.Fatalf("on %d: no clone of tr on %s", v, rel)
			}
			part := c.GetRelation("public", rel)
			var got []string
			for _, d := range c.deps {
				if d.ObjType != 'g' || d.ObjOID != trig.OID {
					continue
				}
				switch {
				case d.RefType == 'r' && d.RefOID == part.OID && d.RefSubID == 0:
					got = append(got, "partition "+string(d.DepType))
				case d.RefType == 'r' && d.RefOID == part.OID:
					got = append(got, "column "+part.Columns[d.RefSubID-1].Name)
				case d.RefType == 'f':
					got = append(got, c.userProcs[d.RefOID].Name)
				}
			}
			slices.Sort(got)
			if want := []string{"column b", "partition a", "tf"}; !slices.Equal(got, want) {
				t.Errorf("on %d: clone on %s depends on %v, want %v", v, rel, got, want)
			}
		}

		c = NewWithVersion(v)
		execSQL(t, c, fixture)
		execSQL(t, c, `CREATE CONSTRAINT TRIGGER ct AFTER DELETE ON pt DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION tf();
CREATE TABLE pt2 (a int, b int);
ALTER TABLE pt ATTACH PARTITION pt2 FOR VALUES FROM (10) TO (20);
CREATE TABLE pt3 PARTITION OF pt FOR VALUES FROM (20) TO (30);`)
		for _, rel := range []string{"pt1", "pt2", "pt3"} {
			trig := clone(c, rel, "ct")
			if trig == nil || !trig.IsConstraint || !trig.Deferrable || !trig.Initdeferred {
				t.Fatalf("on %d: the constraint trigger's clone on %s is %+v", v, rel, trig)
			}
			if con := c.constraintNamed(c.GetRelation("public", rel), "ct"); con == nil || con.Type != ConstraintTrigger || !con.Deferrable || !con.Deferred {
				t.Errorf("on %d: the clone on %s has constraint %+v", v, rel, con)
			}
		}
		execSQL(t, c, `DROP TRIGGER ct ON pt`)
		// A partition's trigger of the name refuses the clone (42710) and
		// stays as it was.
		execSQL(t, c, `CREATE TRIGGER ct AFTER INSERT ON pt1 FOR EACH ROW EXECUTE FUNCTION tf()`)
		if got := errorVerdict(execSQLErr(c, `CREATE CONSTRAINT TRIGGER ct AFTER DELETE ON pt DEFERRABLE FOR EACH ROW EXECUTE FUNCTION tf()`)); got != "42710" {
			t.Errorf("on %d: a constraint trigger whose name a partition's trigger has answered %s, want 42710", v, got)
		}
		if trig := clone(c, "pt1", "ct"); trig == nil || trig.IsConstraint || trig.ParentTriggerOID != 0 {
			t.Errorf("on %d: pt1's own trigger ct became %+v", v, trig)
		}
		execSQL(t, c, `DROP TRIGGER ct ON pt1`)
		// So does the trigger of a table ATTACH PARTITION makes one.
		execSQL(t, c, `CREATE CONSTRAINT TRIGGER ct AFTER DELETE ON pt DEFERRABLE FOR EACH ROW EXECUTE FUNCTION tf();
CREATE TABLE pt4 (a int, b int);
CREATE TRIGGER ct AFTER INSERT ON pt4 FOR EACH ROW EXECUTE FUNCTION tf();`)
		if got := errorVerdict(execSQLErr(c, `ALTER TABLE pt ATTACH PARTITION pt4 FOR VALUES FROM (30) TO (40)`)); got != "42710" {
			t.Errorf("on %d: ATTACH of a table with a trigger of the constraint trigger's name answered %s, want 42710", v, got)
		}
		if n := len(c.triggersByRel[c.GetRelation("public", "pt4").OID]); n != 1 {
			t.Errorf("on %d: pt4 has %d triggers after the refused ATTACH, want 1", v, n)
		}
		execSQL(t, c, `DROP TABLE pt4; DROP TRIGGER ct ON pt`)
		for _, rel := range []string{"pt", "pt1", "pt2", "pt3"} {
			if clone(c, rel, "ct") != nil || c.constraintNamed(c.GetRelation("public", rel), "ct") != nil {
				t.Errorf("on %d: DROP TRIGGER left ct on %s", v, rel)
			}
		}
	}
}
