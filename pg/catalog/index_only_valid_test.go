package catalog

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// TestIndexOnOnlyValidity holds to each pinned server of 12 and 18 the
// validity of indexes made ON ONLY a partitioned table: an index on a table
// with partitions is made invalid (DefineIndex's INDEX_CREATE_INVALID), one
// on a table with none valid, and ALTER INDEX ATTACH PARTITION makes it
// valid once each partition has a valid index attached, and then the index
// it is attached to in turn (validatePartitionedIndex). After the setup and
// after each step, the server's indisvalid of every index is compared with
// the catalog's. The steps run in a transaction rolled back after.
func TestIndexOnOnlyValidity(t *testing.T) {
	setup := []string{
		`CREATE SCHEMA iov`,
		`CREATE TABLE iov.p (a int, k int) PARTITION BY LIST (k)`,
		`CREATE TABLE iov.p1 PARTITION OF iov.p FOR VALUES IN (1)`,
		`CREATE TABLE iov.p2 PARTITION OF iov.p FOR VALUES IN (2) PARTITION BY LIST (a)`,
		`CREATE TABLE iov.p2a PARTITION OF iov.p2 FOR VALUES IN (1)`,
		`CREATE TABLE iov.e (a int, k int) PARTITION BY LIST (k)`,
		`CREATE INDEX ie ON ONLY iov.e (a)`,
		`CREATE INDEX ip ON ONLY iov.p (a)`,
		`CREATE INDEX ip1 ON iov.p1 (a)`,
		`CREATE INDEX ip2 ON ONLY iov.p2 (a)`,
		`CREATE INDEX ip2a ON iov.p2a (a)`,
	}
	steps := []string{
		"",
		`ALTER INDEX iov.ip ATTACH PARTITION iov.ip1`,
		`ALTER INDEX iov.ip ATTACH PARTITION iov.ip2`,
		`ALTER INDEX iov.ip2 ATTACH PARTITION iov.ip2a`,
		`CREATE TABLE iov.p3 PARTITION OF iov.p FOR VALUES IN (3)`,
	}
	const query = `SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname`
	ctx := context.Background()
	for _, r := range []struct {
		role    string
		release Version
	}{{"pg12", PG12}, {"pg18", PG18}} {
		t.Run(r.role, func(t *testing.T) {
			conn, err := testcontainer.OpenRole(t, r.role).Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
				t.Fatal(err)
			}
			defer conn.ExecContext(ctx, "ROLLBACK")
			c := NewWithVersion(r.release)
			for _, stmt := range setup {
				if _, err := conn.ExecContext(ctx, stmt); err != nil {
					t.Fatalf("%s: %v", stmt, err)
				}
				execSQL(t, c, stmt)
			}
			for _, step := range steps {
				if step != "" {
					if _, err := conn.ExecContext(ctx, step); err != nil {
						t.Fatalf("%s: %v", step, err)
					}
					execSQL(t, c, step)
				}
				rows, err := conn.QueryContext(ctx, query)
				if err != nil {
					t.Fatal(err)
				}
				var want []string
				for rows.Next() {
					var name string
					var valid bool
					if err := rows.Scan(&name, &valid); err != nil {
						t.Fatal(err)
					}
					want = append(want, fmt.Sprintf("%s=%t", name, valid))
				}
				rows.Close()
				var got []string
				for name, idx := range c.schemaByName["iov"].Indexes {
					got = append(got, fmt.Sprintf("%s=%t", name, !idx.Invalid))
				}
				sort.Slice(got, func(i, j int) bool { return strings.Split(got[i], "=")[0] < strings.Split(got[j], "=")[0] })
				if g, w := strings.Join(got, " "), strings.Join(want, " "); g != w {
					t.Errorf("after %q:\nthe catalog %s\nPostgreSQL  %s", step, g, w)
				}
			}
		})
	}
}
