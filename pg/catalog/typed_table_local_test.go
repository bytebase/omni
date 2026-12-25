package catalog

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// TestTypedTableColumnsAreLocal: a typed table's columns are its own
// (attislocal, no attinhcount), as transformOfType makes them, whether the
// table names options for them, the type gains one with ADD ATTRIBUTE
// CASCADE, or ALTER TABLE OF and NOT OF link and unlink it. Its partitions
// and children inherit them. The answers are PostgreSQL 12.22's and 18.7's,
// which agree:
//
//	SELECT attrelid::regclass, attname, attislocal, attinhcount FROM pg_attribute WHERE attnum > 0 ...
func TestTypedTableColumnsAreLocal(t *testing.T) {
	cases := []struct {
		name, sql, want string
	}{
		{"typed", "CREATE TYPE ct AS (a int, b text); CREATE TABLE t OF ct; CREATE TABLE t2 OF ct (a WITH OPTIONS NOT NULL);",
			"t.a=true/0 t.b=true/0 t2.a=true/0 t2.b=true/0"},
		{"add_attribute", "CREATE TYPE ct AS (a int); CREATE TABLE t OF ct; ALTER TYPE ct ADD ATTRIBUTE b text CASCADE;",
			"t.a=true/0 t.b=true/0"},
		{"alter_of", "CREATE TYPE ct AS (a int, b text); CREATE TABLE t (a int, b text); ALTER TABLE t OF ct; CREATE TABLE u OF ct; ALTER TABLE u NOT OF;",
			"t.a=true/0 t.b=true/0 u.a=true/0 u.b=true/0"},
		{"typed_partitioned", "CREATE TYPE ct AS (a int, k int); CREATE TABLE p OF ct PARTITION BY LIST (k); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1);",
			"p.a=true/0 p.k=true/0 p1.a=false/1 p1.k=false/1"},
		{"typed_parent", "CREATE TYPE ct AS (a int); CREATE TABLE p OF ct; CREATE TABLE c () INHERITS (p);",
			"c.a=false/1 p.a=true/0"},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%d/%s", v, tc.name), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, tc.sql)
				var got []string
				for name, rel := range c.schemaByName["public"].Relations {
					if rel.RelKind != 'r' && rel.RelKind != 'p' {
						continue
					}
					for _, col := range rel.Columns {
						got = append(got, fmt.Sprintf("%s.%s=%t/%d", name, col.Name, col.IsLocal, col.InhCount))
					}
				}
				sort.Strings(got)
				if s := strings.Join(got, " "); s != tc.want {
					t.Errorf("got  %s\nwant %s", s, tc.want)
				}
			})
		}
	}
}
