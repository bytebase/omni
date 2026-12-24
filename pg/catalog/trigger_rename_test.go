package catalog

import (
	"slices"
	"testing"
)

// TestRenameTriggerReleases holds ALTER TRIGGER ... RENAME to what
// PostgreSQL 12.22, 14.20, 15.14, 17.12 and 18.7 do. Before 15 it renames
// the one trigger, a partition's clone of its parent's too, and looks for
// the new name first, the trigger's own included. From 15 a partitioned
// table's rename takes its partitions' clones along, a clone is not renamed
// (XX000, from 18 0A000), and the trigger's own name changes nothing.
func TestRenameTriggerReleases(t *testing.T) {
	const setup = `CREATE FUNCTION tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';
CREATE TABLE p (a int) PARTITION BY LIST (a); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1);
CREATE TABLE t (a int);`
	names := func(c *Catalog, rel string) []string {
		var out []string
		for _, trig := range c.triggersByRel[c.schemaByName["public"].Relations[rel].OID] {
			out = append(out, trig.Name)
		}
		slices.Sort(out)
		return out
	}
	for _, tc := range []struct {
		name, setup, sql string
		want             answers
		p, p1            []string // the triggers of p and p1 where the rename is taken, by release from 15
		p12, p112        []string // and before
	}{
		{"clone", `CREATE TRIGGER tr AFTER INSERT ON p FOR EACH ROW EXECUTE FUNCTION tf();`,
			`ALTER TRIGGER tr ON p1 RENAME TO tr2`, answers{{PG12, "ok"}, {PG15, "XX000"}, {PG18, "0A000"}},
			nil, nil, []string{"tr"}, []string{"tr2"}},
		{"parent", `CREATE TRIGGER tr AFTER INSERT ON p FOR EACH ROW EXECUTE FUNCTION tf();`,
			`ALTER TRIGGER tr ON p RENAME TO tr2`, answers{{PG12, "ok"}},
			[]string{"tr2"}, []string{"tr2"}, []string{"tr2"}, []string{"tr"}},
		{"parent_name_on_partition", `CREATE TRIGGER tr AFTER INSERT ON p FOR EACH ROW EXECUTE FUNCTION tf(); CREATE TRIGGER tr2 AFTER INSERT ON p1 FOR EACH ROW EXECUTE FUNCTION tf();`,
			`ALTER TRIGGER tr ON p RENAME TO tr2`, answers{{PG12, "ok"}, {PG15, "42710"}},
			nil, nil, []string{"tr2"}, []string{"tr", "tr2"}},
		{"clone_to_taken", `CREATE TRIGGER tr AFTER INSERT ON p FOR EACH ROW EXECUTE FUNCTION tf(); CREATE TRIGGER tx AFTER INSERT ON p1 FOR EACH ROW EXECUTE FUNCTION tf();`,
			`ALTER TRIGGER tr ON p1 RENAME TO tx`, answers{{PG12, "42710"}, {PG15, "XX000"}, {PG18, "0A000"}}, nil, nil, nil, nil},
		{"statement_trigger_parent", `CREATE TRIGGER ts AFTER INSERT ON p FOR EACH STATEMENT EXECUTE FUNCTION tf(); CREATE TRIGGER ts2 AFTER INSERT ON p1 FOR EACH ROW EXECUTE FUNCTION tf();`,
			`ALTER TRIGGER ts ON p RENAME TO ts2`, answers{{PG12, "ok"}},
			[]string{"ts2"}, []string{"ts2"}, []string{"ts2"}, []string{"ts2"}},
		{"same_name", `CREATE TRIGGER tr AFTER INSERT ON t FOR EACH ROW EXECUTE FUNCTION tf();`,
			`ALTER TRIGGER tr ON t RENAME TO tr`, answers{{PG12, "42710"}, {PG15, "ok"}}, nil, nil, nil, nil},
		{"missing_to_taken", `CREATE TRIGGER tr AFTER INSERT ON t FOR EACH ROW EXECUTE FUNCTION tf();`,
			`ALTER TRIGGER nosuch ON t RENAME TO tr`, answers{{PG12, "42710"}, {PG15, "42704"}}, nil, nil, nil, nil},
	} {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, setup+tc.setup)
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if got != "ok" {
				continue
			}
			wantP, wantP1 := tc.p, tc.p1
			if v < PG15 {
				wantP, wantP1 = tc.p12, tc.p112
			}
			if gotP, gotP1 := names(c, "p"), names(c, "p1"); !slices.Equal(gotP, wantP) || !slices.Equal(gotP1, wantP1) {
				t.Errorf("%s on %d: triggers p %v, p1 %v; want %v, %v", tc.name, v, gotP, gotP1, wantP, wantP1)
			}
		}
	}
}
