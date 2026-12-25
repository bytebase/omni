package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestExclusionElementOptions: an exclusion constraint's element keeps its
// ordering and its COLLATE on its index column, as ComputeIndexAttrs gives
// an index's, and the constraint's definition writes them. The indoption and
// indcollation are PostgreSQL 12.22's and 18.7's, which agree.
func TestExclusionElementOptions(t *testing.T) {
	cases := []struct {
		name, sql  string
		indoption  []int16
		collations string // indcollation 950 is "C", 951 "POSIX", 0 "-"
	}{
		{"collate_desc", `CREATE TABLE t (a integer, b text, EXCLUDE USING btree (b COLLATE "C" text_ops DESC NULLS FIRST WITH =, a ASC NULLS LAST WITH =))`,
			[]int16{3, 0}, "C -"},
		{"orderings", `CREATE TABLE t (a integer, b text COLLATE "C", EXCLUDE USING btree (b COLLATE "C" DESC WITH =, a NULLS FIRST WITH =, b COLLATE "POSIX" DESC NULLS LAST WITH =))`,
			[]int16{3, 2, 1}, "C - POSIX"},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%d/%s", v, tc.name), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, tc.sql)
				rel := c.schemaByName["public"].Relations["t"]
				var con *Constraint
				for _, k := range c.consByRel[rel.OID] {
					if k.Type == ConstraintExclude {
						con = k
					}
				}
				if con == nil {
					t.Fatal("no exclusion constraint")
				}
				idx := c.indexes[con.IndexOID]
				if fmt.Sprint(idx.IndOption) != fmt.Sprint(tc.indoption) {
					t.Errorf("indoption %v, want %v", idx.IndOption, tc.indoption)
				}
				if got := keyCollationNames(idx); got != tc.collations {
					t.Errorf("collations %s, want %s", got, tc.collations)
				}
				// The definition the catalog writes makes the same constraint.
				def := formatExcludeConstraintExpr(c, con)
				c2 := NewWithVersion(v)
				execSQL(t, c2, "CREATE TABLE t (a integer, b text); ALTER TABLE t ADD CONSTRAINT x "+def)
				for _, k := range c2.consByRel[c2.schemaByName["public"].Relations["t"].OID] {
					if k.Type != ConstraintExclude {
						continue
					}
					idx2 := c2.indexes[k.IndexOID]
					if fmt.Sprint(idx2.IndOption) != fmt.Sprint(tc.indoption) || keyCollationNames(idx2) != tc.collations {
						t.Errorf("%s makes indoption %v, collations %s", def, idx2.IndOption, keyCollationNames(idx2))
					}
				}
			})
		}
	}
}

// keyCollationNames names the collation each key column of idx is under by
// a COLLATE clause, "-" for none: the catalog keeps a built-in collation by
// its name.
func keyCollationNames(idx *Index) string {
	var out []string
	for i := range idx.IndOption {
		name := "-"
		if i < len(idx.Collations) && len(idx.Collations[i]) > 0 {
			name = idx.Collations[i][len(idx.Collations[i])-1]
		}
		out = append(out, name)
	}
	return strings.Join(out, " ")
}
