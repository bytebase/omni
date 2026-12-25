package catalog

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// TestColumnArrayDimensions: attndims is the number of array bounds a
// column's declaration writes (BuildDescForRelation, ATExecAddColumn,
// ATExecAlterColumnType), none for a name such as _int4 or a domain over
// an array, and none for a column made from a type's OID: an inherited
// one, even where the child declares it too, a partition's, LIKE's, a
// query's. An index column has its table column's. The answers are
// PostgreSQL 12.22's and 18.7's, which agree:
//
//	SELECT attrelid::regclass, attname, attndims FROM pg_attribute WHERE attnum > 0 ...
func TestColumnArrayDimensions(t *testing.T) {
	cases := []struct {
		name, sql, want string
	}{
		{"create_forms", "CREATE TABLE t (a int[], b int[3][4], c int ARRAY, d int ARRAY[5], e _int4, f int[][][]);",
			"t.a=1 t.b=2 t.c=1 t.d=1 t.e=0 t.f=3"},
		{"inherit_merge", "CREATE TABLE p (a int[][], b int); CREATE TABLE c (a int[][], z int[]) INHERITS (p); CREATE TABLE c2 () INHERITS (p);",
			"c.a=0 c.b=0 c.z=1 c2.a=0 c2.b=0 p.a=2 p.b=0"},
		{"like", "CREATE TABLE p (a int[][]); CREATE TABLE l (LIKE p);",
			"l.a=0 p.a=2"},
		{"partition", "CREATE TABLE p (a int[][], k int) PARTITION BY LIST (k); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1); CREATE TABLE p2 (a int[][][], k int); ALTER TABLE p ATTACH PARTITION p2 FOR VALUES IN (2);",
			"p.a=2 p.k=0 p1.a=0 p1.k=0 p2.a=3 p2.k=0"},
		{"alter_type", "CREATE TABLE t (a int[], b int[][], c int); ALTER TABLE t ALTER COLUMN a TYPE bigint[][][], ALTER COLUMN b TYPE _int8, ALTER COLUMN c TYPE int[][] USING ARRAY[[c]];",
			"t.a=3 t.b=0 t.c=2"},
		{"add_column_recurse", "CREATE TABLE p (k int); CREATE TABLE c () INHERITS (p); CREATE TABLE c3 (x int[]) INHERITS (p); ALTER TABLE p ADD COLUMN x int[][];",
			"c.k=0 c.x=2 c3.k=0 c3.x=1 p.k=0 p.x=2"},
		{"ctas_view", "CREATE TABLE t (a int[][]); CREATE TABLE t2 AS SELECT * FROM t; CREATE VIEW v AS SELECT * FROM t; CREATE MATERIALIZED VIEW mv AS SELECT a FROM t;",
			"mv.a=0 t.a=2 t2.a=0 v.a=0"},
		{"composite_type", "CREATE TYPE ct AS (a int[][]); CREATE TABLE tt OF ct; ALTER TYPE ct ADD ATTRIBUTE b text[][] CASCADE; ALTER TYPE ct ALTER ATTRIBUTE a TYPE bigint[] CASCADE;",
			"ct.a=1 ct.b=2 tt.a=1 tt.b=2"},
		{"domain_array", "CREATE DOMAIN da AS int[]; CREATE TABLE t (a da, b da[]);",
			"t.a=0 t.b=1"},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%d/%s", v, tc.name), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, tc.sql)
				var got []string
				for name, rel := range c.schemaByName["public"].Relations {
					for _, col := range rel.Columns {
						got = append(got, fmt.Sprintf("%s.%s=%d", name, col.Name, col.Ndims))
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

// TestDomainArrayDimensions: a domain's typndims is the number of array
// bounds its base type's name writes, as DefineDomain counts them; the DDL
// corpus's dom.create.array_bounds records 1 for int[] on every release
// from 12, and a name such as _int4 writes none.
func TestDomainArrayDimensions(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, "CREATE DOMAIN d1 AS int[]; CREATE DOMAIN d2 AS int[3][4]; CREATE DOMAIN d3 AS _int4; CREATE DOMAIN d4 AS int;")
		ns := c.schemaByName["public"].OID
		for name, want := range map[string]int32{"d1": 1, "d2": 2, "d3": 0, "d4": 0} {
			if got := c.typeByName[typeKey{ns: ns, name: name}].NDims; got != want {
				t.Errorf("PostgreSQL %d: %s typndims %d, want %d", v, name, got, want)
			}
		}
	}
}
