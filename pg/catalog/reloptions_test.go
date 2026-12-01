package catalog

import (
	"slices"
	"testing"
)

func TestStorageParameters(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{"a SET replaces what it names and appends", `CREATE TABLE t (a text) WITH (fillfactor = 70, autovacuum_enabled = false);
			ALTER TABLE t SET (fillfactor = 60, toast.autovacuum_enabled = off)`,
			[]string{"autovacuum_enabled=false", "fillfactor=60", "toast.autovacuum_enabled=off"}},
		{"a RESET removes", `CREATE TABLE t (a text) WITH (fillfactor = 70, toast.autovacuum_enabled = false);
			ALTER TABLE t RESET (toast.autovacuum_enabled, fillfactor)`, nil},
		{"a table without a TOAST table drops toast options", `CREATE TABLE t (a int) WITH (toast.autovacuum_enabled = false, fillfactor = 70)`,
			[]string{"fillfactor=70"}},
		{"a TOAST table outlives the columns that needed it", `CREATE TABLE t (a int, b text) WITH (toast.autovacuum_enabled = false);
			ALTER TABLE t DROP COLUMN b;
			ALTER TABLE t SET (fillfactor = 70)`,
			[]string{"fillfactor=70", "toast.autovacuum_enabled=false"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := LoadSQL(tt.sql)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.GetRelation("public", "t").Options; !slices.Equal(got, tt.want) {
				t.Errorf("options %q, want %q", got, tt.want)
			}
		})
	}
}
