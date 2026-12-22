package catalog

import (
	"fmt"
	"testing"
)

// TestExclusionPartitionKeys holds an exclusion constraint on a
// partitioned table to PostgreSQL 17.12's and 18.7's answers: DefineIndex
// matches each partition key column with the element that is that column,
// a column under COLLATE clauses too, under the element's collation and with
// the element's own operator, which has to be equality.
func TestExclusionPartitionKeys(t *testing.T) {
	const setup = `CREATE TABLE pr (a int, r int4range, b text COLLATE "C") PARTITION BY RANGE (r);
CREATE TABLE pb (b text COLLATE "C", r int4range) PARTITION BY LIST (b);`
	const missing = "unique constraint on partitioned table must include all partitioning columns\nDetail: EXCLUDE constraint on table \"pb\" lacks column \"b\" which is part of the partition key."
	tests := []struct {
		name, sql, code, message string
	}{
		{"key's equality after an expression", "ALTER TABLE pr ADD EXCLUDE USING gist ((r * r) WITH &&, r WITH =)", "", ""},
		{"key's overlap after an expression's equality", "ALTER TABLE pr ADD EXCLUDE USING gist ((r * r) WITH =, r WITH &&)", CodeFeatureNotSupported, `cannot match partition key to index on column "r" using non-equal operator "&&"`},
		{"key under its own collation", `ALTER TABLE pb ADD EXCLUDE USING btree ((b COLLATE "C") WITH =)`, "", ""},
		{"key under another collation", `ALTER TABLE pb ADD EXCLUDE USING btree ((b COLLATE "POSIX") WITH =)`, CodeFeatureNotSupported, missing},
		{"element's other collation", `ALTER TABLE pb ADD EXCLUDE USING btree (b COLLATE "POSIX" WITH =)`, CodeFeatureNotSupported, missing},
		{"element's own collation", `ALTER TABLE pb ADD EXCLUDE USING btree (b COLLATE "C" WITH =)`, "", ""},
		{"element's clause over the column's", `ALTER TABLE pb ADD EXCLUDE USING btree ((b COLLATE "POSIX") COLLATE "C" WITH =)`, "", ""},
		{"key under a clause and a cast", `ALTER TABLE pb ADD EXCLUDE USING btree (((b COLLATE "C")::text) WITH =)`, "", ""},
		{"parenthesized key's overlap", "ALTER TABLE pr ADD EXCLUDE USING gist ((r) WITH &&)", CodeFeatureNotSupported, `cannot match partition key to index on column "r" using non-equal operator "&&"`},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG17, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				code, message := tt.code, tt.message
				if v < PG17 {
					// pg: src/backend/parser/parse_utilcmd.c:904 (REL_12_22) — transformTableConstraint
					code, message = CodeFeatureNotSupported, "exclusion constraints are not supported on partitioned tables"
				}
				if code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, code)
				if e, ok := err.(*Error); ok && e.Message != message {
					t.Fatalf("message: got %q, want %q", e.Message, message)
				}
			})
		}
	}
}
