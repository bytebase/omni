package catalog

import (
	"testing"

	"github.com/bytebase/omni/metadata"
)

// TestLoadMetadataKeepsChildGenerationAsSynced: a synced inheritance child's
// own column installs as the server holds it, though CREATE TABLE ...
// INHERITS would make it generated as its parent's column is, or refuse it.
// PostgreSQL 18's ALTER TABLE ADD COLUMN leaves a child's own column plain
// under a generated parent column, and a release before 16 let a child's
// column be generated under a plain one.
func TestLoadMetadataKeepsChildGenerationAsSynced(t *testing.T) {
	stored := func(expr string) *metadata.GenerationMetadata {
		return &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_STORED, Expression: expr}
	}
	cases := []struct {
		name        string
		parentB     *metadata.GenerationMetadata
		childB      *metadata.GenerationMetadata
		wantChildGn byte
	}{
		{"plain child under generated parent", stored("(a + 1)"), nil, 0},
		{"generated child under plain parent", nil, stored("(a + 2)"), 's'},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			schema := &metadata.SchemaMetadata{
				Name: "public",
				Tables: []*metadata.TableMetadata{
					{Name: "p", Columns: []*metadata.ColumnMetadata{
						{Name: "a", Type: "integer", Nullable: true},
						{Name: "b", Type: "integer", Nullable: true, Generation: tc.parentB},
					}},
					{Name: "c", Inherits: []*metadata.DependencyTable{{Schema: "public", Table: "p"}}, Columns: []*metadata.ColumnMetadata{
						{Name: "a", Type: "integer", Nullable: true},
						{Name: "b", Type: "integer", Nullable: true, Generation: tc.childB},
					}},
				},
			}
			c, report := loadSnapshot(t, true, schema)
			requireCleanReport(t, report)
			child := requireRelation(t, c, "public", "c")
			if got := child.Columns[child.colByName["b"]].Generated; got != tc.wantChildGn {
				t.Errorf("c.b attgenerated = %q, want %q", got, tc.wantChildGn)
			}
		})
	}
}
