package catalog

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// TestIndexOnOnlyValidity: CREATE INDEX ON ONLY a partitioned table that has
// partitions makes an invalid index (DefineIndex's INDEX_CREATE_INVALID),
// one on a table with none a valid one, and ALTER INDEX ATTACH PARTITION
// makes it valid once each partition has a valid index attached, and then
// the index it is attached to in turn (validatePartitionedIndex), as
// tablecmds.c does on 12 and 18. The DDL corpus records indisvalid false
// for ix.create_index.partitioned_only on 12 to 18.
func TestIndexOnOnlyValidity(t *testing.T) {
	const setup = `CREATE TABLE p (a int, k int) PARTITION BY LIST (k);
CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1);
CREATE TABLE p2 PARTITION OF p FOR VALUES IN (2) PARTITION BY LIST (a);
CREATE TABLE p2a PARTITION OF p2 FOR VALUES IN (1);
CREATE TABLE e (a int, k int) PARTITION BY LIST (k);
CREATE INDEX ie ON ONLY e (a); CREATE INDEX ip ON ONLY p (a); CREATE INDEX ip1 ON p1 (a);
CREATE INDEX ip2 ON ONLY p2 (a); CREATE INDEX ip2a ON p2a (a);`
	steps := []struct{ sql, want string }{
		{"", "ie=true ip=false ip1=true ip2=false ip2a=true"},
		{"ALTER INDEX ip ATTACH PARTITION ip1", "ie=true ip=false ip1=true ip2=false ip2a=true"},
		{"ALTER INDEX ip ATTACH PARTITION ip2", "ie=true ip=false ip1=true ip2=false ip2a=true"},
		{"ALTER INDEX ip2 ATTACH PARTITION ip2a", "ie=true ip=true ip1=true ip2=true ip2a=true"},
	}
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, setup)
			for _, step := range steps {
				if step.sql != "" {
					execSQL(t, c, step.sql)
				}
				var names, got []string
				for name := range c.schemaByName["public"].Indexes {
					names = append(names, name)
				}
				sort.Strings(names)
				for _, name := range names {
					got = append(got, fmt.Sprintf("%s=%t", name, !c.schemaByName["public"].Indexes[name].Invalid))
				}
				if s := strings.Join(got, " "); s != step.want {
					t.Errorf("after %q:\ngot  %s\nwant %s", step.sql, s, step.want)
				}
			}
		})
	}
}
