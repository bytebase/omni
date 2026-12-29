package catalog

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// TestEnableDisableTriggerRecursion holds ENABLE and DISABLE TRIGGER to what
// PostgreSQL 12.22, 14.20, 15.20 and 18.7 answered. A partitioned table's
// row trigger passes the mode on to its clones on every partition below
// unless ONLY, and a statement trigger to none; an inheritance child's
// trigger of the same name stays. Before 15 the clone is found by name, so
// a renamed clone refuses the statement (42704), and so does a deferrable
// key's internal trigger under ALL; on 12 USER leaves a clone, which it
// then cannot find (42704). ALL sets a deferrable key's internal trigger,
// and USER leaves it.
func TestEnableDisableTriggerRecursion(t *testing.T) {
	const fixture = `CREATE FUNCTION tf() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NEW; END$$;
CREATE TABLE pt (a int, b int) PARTITION BY RANGE (a);
CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (a);
CREATE TABLE pt11 PARTITION OF pt1 FOR VALUES FROM (0) TO (5);
CREATE TABLE pt2 PARTITION OF pt FOR VALUES FROM (10) TO (20);
CREATE TRIGGER tr AFTER INSERT ON pt FOR EACH ROW EXECUTE FUNCTION tf();
CREATE TRIGGER ts AFTER INSERT ON pt FOR EACH STATEMENT EXECUTE FUNCTION tf();
CREATE TRIGGER own AFTER INSERT ON pt2 FOR EACH ROW EXECUTE FUNCTION tf();`
	all := []Version{PG12, PG14, PG15, PG18}
	same := func(want string) map[Version]string {
		return map[Version]string{PG12: want, PG14: want, PG15: want, PG18: want}
	}
	cases := []struct {
		name, setup, sql string
		// want is the state of every trigger after the statement, or the
		// SQLSTATE that refused it.
		want map[Version]string
	}{
		{"named", "", `ALTER TABLE pt DISABLE TRIGGER tr`, same("pt.tr:D pt.ts:O pt1.tr:D pt11.tr:D pt2.own:O pt2.tr:D")},
		{"named_only", "", `ALTER TABLE ONLY pt DISABLE TRIGGER tr`, same("pt.tr:D pt.ts:O pt1.tr:O pt11.tr:O pt2.own:O pt2.tr:O")},
		{"named_mid", "", `ALTER TABLE pt1 ENABLE REPLICA TRIGGER tr`, same("pt.tr:O pt.ts:O pt1.tr:R pt11.tr:R pt2.own:O pt2.tr:O")},
		{"all", "", `ALTER TABLE pt DISABLE TRIGGER ALL`, same("pt.tr:D pt.ts:D pt1.tr:D pt11.tr:D pt2.own:O pt2.tr:D")},
		{"all_only", "", `ALTER TABLE ONLY pt DISABLE TRIGGER ALL`, same("pt.tr:D pt.ts:D pt1.tr:O pt11.tr:O pt2.own:O pt2.tr:O")},
		{"user", "", `ALTER TABLE pt DISABLE TRIGGER USER`, map[Version]string{PG12: "42704",
			PG14: "pt.tr:D pt.ts:D pt1.tr:D pt11.tr:D pt2.own:O pt2.tr:D", PG15: "pt.tr:D pt.ts:D pt1.tr:D pt11.tr:D pt2.own:O pt2.tr:D",
			PG18: "pt.tr:D pt.ts:D pt1.tr:D pt11.tr:D pt2.own:O pt2.tr:D"}},
		{"user_on_partition", "", `ALTER TABLE pt2 DISABLE TRIGGER USER`, map[Version]string{PG12: "pt.tr:O pt.ts:O pt1.tr:O pt11.tr:O pt2.own:D pt2.tr:O",
			PG14: "pt.tr:O pt.ts:O pt1.tr:O pt11.tr:O pt2.own:D pt2.tr:D", PG15: "pt.tr:O pt.ts:O pt1.tr:O pt11.tr:O pt2.own:D pt2.tr:D",
			PG18: "pt.tr:O pt.ts:O pt1.tr:O pt11.tr:O pt2.own:D pt2.tr:D"}},
		{"partition_differs", `ALTER TABLE pt2 DISABLE TRIGGER tr`, `ALTER TABLE pt ENABLE TRIGGER tr`, same("pt.tr:O pt.ts:O pt1.tr:O pt11.tr:O pt2.own:O pt2.tr:O")},
		{"renamed_clone", `ALTER TRIGGER tr ON pt2 RENAME TO tr2`, `ALTER TABLE pt DISABLE TRIGGER tr`, map[Version]string{PG12: "42704", PG14: "42704"}},
		{"deferrable_key_partitioned", `CREATE TABLE up (a int, UNIQUE (a) DEFERRABLE) PARTITION BY RANGE (a);
CREATE TABLE up1 PARTITION OF up FOR VALUES FROM (0) TO (10)`, `ALTER TABLE up DISABLE TRIGGER ALL`,
			map[Version]string{PG12: "42704", PG14: "42704", PG15: "up.u:D up1.u:O", PG18: "up.u:D up1.u:O"}},
		{"deferrable_key", `CREATE TABLE up (a int UNIQUE DEFERRABLE)`, `ALTER TABLE up DISABLE TRIGGER ALL`, same("up.u:D")},
		{"deferrable_key_user", `CREATE TABLE up (a int UNIQUE DEFERRABLE); ALTER TABLE up DISABLE TRIGGER ALL`, `ALTER TABLE up ENABLE TRIGGER USER`, same("up.u:D")},
	}
	state := func(c *Catalog) string {
		var out []string
		for _, name := range []string{"pt", "pt1", "pt11", "pt2"} {
			rel := c.GetRelation("public", name)
			for _, trig := range c.triggersByRel[rel.OID] {
				mode := trig.Enabled
				if mode == 0 {
					mode = 'O'
				}
				out = append(out, fmt.Sprintf("%s.%s:%c", name, trig.Name, mode))
			}
		}
		if c.GetRelation("public", "up") != nil {
			out = nil
		}
		for _, name := range []string{"up", "up1"} {
			rel := c.GetRelation("public", name)
			if rel == nil {
				continue
			}
			for _, con := range c.consByRel[rel.OID] {
				if deferrableKeyTrigger(con) {
					mode := con.TriggerEnabled
					if mode == 0 {
						mode = 'O'
					}
					out = append(out, fmt.Sprintf("%s.u:%c", name, mode))
				}
			}
		}
		sort.Strings(out)
		return strings.Join(out, " ")
	}
	for _, tc := range cases {
		for _, v := range all {
			want, ok := tc.want[v]
			if !ok {
				continue
			}
			c := NewWithVersion(v)
			execSQL(t, c, fixture)
			if tc.setup != "" {
				execSQL(t, c, tc.setup)
			}
			before := state(c)
			var got string
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
				// A refused statement changes nothing.
				if after := state(c); after != before {
					t.Errorf("%s on %d: refused, yet the triggers went from\n  %s\n  to %s", tc.name, v, before, after)
				}
			} else {
				got = state(c)
			}
			if got != want {
				t.Errorf("%s on %d: %s\n  got  %s\n  want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}
}
