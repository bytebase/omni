package catalog

import (
	"fmt"
	"testing"
)

// TestForeignKeyDeleteSetColumns: from 15 an ON DELETE SET NULL or SET
// DEFAULT column list is kept as confdelsetcols, each column once in the
// order first named (validateFkOnDeleteSetColumns), a column constraint's
// list too, and a partition's copy of the key keeps the parent's numbers,
// which addFkRecurseReferencing passes on unmapped, even where the
// partition's columns are numbered otherwise. Probed on 18.7; the DDL
// corpus records confdelsetcols {1} for the ct.create and
// at.add_constraint foreign_key_set_*_columns cases and {3} for
// at.add_column.foreign_key_set_null_columns on 15 to 18.
func TestForeignKeyDeleteSetColumns(t *testing.T) {
	cases := []struct {
		name, sql, rel string
		want           []int16
	}{
		{"set_null", "CREATE TABLE r (a int, b int, PRIMARY KEY (a, b)); CREATE TABLE t (x int, y int, FOREIGN KEY (x, y) REFERENCES r ON DELETE SET NULL (y))", "t", []int16{2}},
		{"set_default_dups", "CREATE TABLE r (a int, b int, PRIMARY KEY (a, b)); CREATE TABLE t (x int, y int); ALTER TABLE t ADD FOREIGN KEY (x, y) REFERENCES r ON DELETE SET DEFAULT (y, x, y)", "t", []int16{2, 1}},
		{"column_constraint", "CREATE TABLE r (a int PRIMARY KEY); CREATE TABLE t (x int, y int); ALTER TABLE t ADD COLUMN c int REFERENCES r (a) ON DELETE SET NULL (c)", "t", []int16{3}},
		{"no_list", "CREATE TABLE r (a int PRIMARY KEY); CREATE TABLE t (x int REFERENCES r ON DELETE SET NULL)", "t", nil},
		{"partition", "CREATE TABLE r (a int PRIMARY KEY); CREATE TABLE p (k int, x int, FOREIGN KEY (x) REFERENCES r ON DELETE SET NULL (x)) PARTITION BY LIST (k); CREATE TABLE p1 (x int, k int); ALTER TABLE p ATTACH PARTITION p1 FOR VALUES IN (1)", "p1", []int16{2}},
	}
	for _, v := range []Version{PG15, PG18} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%d/%s", v, tc.name), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, tc.sql)
				rel := c.schemaByName["public"].Relations[tc.rel]
				for _, con := range c.consByRel[rel.OID] {
					if con.Type == ConstraintFK && fmt.Sprint(con.FKDelSetCols) != fmt.Sprint(tc.want) {
						t.Errorf("%s: confdelsetcols %v, want %v", con.Name, con.FKDelSetCols, tc.want)
					}
				}
			})
		}
	}
}
