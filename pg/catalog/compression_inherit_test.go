package catalog

import "testing"

// TestInheritedCompression holds CREATE TABLE ... INHERITS to what
// PostgreSQL 14.25 and 18.7 answered: an inherited column takes its
// parent's compression method, and a method a parent or the declared column
// gives conflicts with any other one (42804), "default" included.
func TestInheritedCompression(t *testing.T) {
	const fixture = `CREATE TABLE p1 (a int, b text COMPRESSION pglz);
CREATE TABLE p2 (b text COMPRESSION lz4);
CREATE TABLE p3 (b text);`
	cases := []struct {
		name, sql string
		want      string
		comp      byte // the child's b's attcompression, on success
	}{
		{"child_conflict", `CREATE TABLE c (b text COMPRESSION lz4) INHERITS (p1)`, "42804", 0},
		{"parents_conflict", `CREATE TABLE c () INHERITS (p1, p2)`, "42804", 0},
		{"child_same", `CREATE TABLE c (b text COMPRESSION pglz) INHERITS (p1)`, "ok", 'p'},
		{"inherited_copy", `CREATE TABLE c () INHERITS (p1)`, "ok", 'p'},
		{"parent_none_child_lz4", `CREATE TABLE c (b text COMPRESSION lz4) INHERITS (p3)`, "ok", 'l'},
		{"child_default", `CREATE TABLE c (b text COMPRESSION default) INHERITS (p1)`, "42804", 0},
		{"parents_one_none", `CREATE TABLE c () INHERITS (p3, p1)`, "ok", 'p'},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG14, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, fixture)
			got := "ok"
			res, err := c.Exec(tc.sql, nil)
			if err != nil {
				t.Fatalf("%s on %d: %v", tc.name, v, err)
			}
			for _, r := range res {
				if r.Error != nil {
					got = errorVerdict(r.Error)
					break
				}
			}
			if got != tc.want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, tc.want)
				continue
			}
			if got != "ok" {
				continue
			}
			rel := c.GetRelation("public", "c")
			if rel == nil {
				t.Fatalf("%s on %d: no table c", tc.name, v)
			}
			for _, col := range rel.Columns {
				if col.Name == "b" && col.Compression != tc.comp {
					t.Errorf("%s on %d: b's compression %q, want %q", tc.name, v, col.Compression, tc.comp)
				}
			}
		}
	}
}
