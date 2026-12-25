package catalog

import (
	"fmt"
	"testing"
)

// TestSystemCatalogColumnCollation: a system catalog's collatable column,
// an array of a collatable type's included, is under "C", as genbki.pl
// writes attcollation, and so is each collatable column of
// information_schema, whose domains are under "C"; a table LIKE or
// INHERITS copies it. The DDL corpus records "C" for reloptions and
// relpartbound of CREATE TABLE ... (LIKE pg_catalog.pg_class) and
// INHERITS (pg_catalog.pg_class) on 12 to 18.
func TestSystemCatalogColumnCollation(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, `CREATE TABLE a (LIKE pg_catalog.pg_class); CREATE TABLE d () INHERITS (pg_catalog.pg_class);
CREATE TABLE b (LIKE information_schema.sql_features);`)
			for _, name := range []string{"a", "d", "b"} {
				rel := c.schemaByName["public"].Relations[name]
				for _, col := range rel.Columns {
					if c.typeCollation(col.TypeOID) == 0 {
						continue
					}
					if col.Collation != C_COLLATION_OID {
						t.Errorf("%s.%s is under collation %d, want C", name, col.Name, col.Collation)
					}
				}
			}
		})
	}
}
