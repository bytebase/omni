package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/metadata"
)

// TestOldSyncedIndexes holds an index that an older sync stored as one string
// to the same definition as its parts, and to no migration between the two.
func TestOldSyncedIndexes(t *testing.T) {
	database := func(indexes ...*metadata.IndexMetadata) *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "dbo", Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "a", Type: "int"}, {Name: "b", Type: "int"}, {Name: "c d", Type: "int"}, {Name: "doc", Type: "xml"}},
			Indexes: indexes,
		}}}}}
	}
	for _, tt := range []struct {
		old  string
		want string
		new  *metadata.IndexMetadata
	}{
		{"", "", &metadata.IndexMetadata{Type: "NONCLUSTERED"}},
		{"WHERE ([b]>(0))", "WHERE ([b]>(0))", &metadata.IndexMetadata{Type: "NONCLUSTERED", Predicate: "([b]>(0))"}},
		{"INCLUDE:b\x00c d", "INCLUDE ([b], [c d])", &metadata.IndexMetadata{Type: "NONCLUSTERED", StoringColumns: []string{"b", "c d"}}},
		{
			"INCLUDE:b\x00c d WHERE ([b]>(0))", "INCLUDE ([b], [c d])\nWHERE ([b]>(0))",
			&metadata.IndexMetadata{Type: "NONCLUSTERED", StoringColumns: []string{"b", "c d"}, Predicate: "([b]>(0))"},
		},
		{"PRIMARY", "CREATE PRIMARY XML INDEX [i]", &metadata.IndexMetadata{Type: "XML", XmlConfig: &metadata.XmlIndexConfig{Kind: "PRIMARY"}}},
		{
			"USING XML INDEX p x FOR VALUE", "USING XML INDEX [p x] FOR VALUE",
			&metadata.IndexMetadata{Type: "XML", XmlConfig: &metadata.XmlIndexConfig{Kind: "VALUE", PrimaryIndex: "p x"}},
		},
		{
			"SELECTIVE FOR (p1 = '/a')", "CREATE SELECTIVE XML INDEX [i] ON [dbo].[t] ([a])\nFOR (p1 = '/a')",
			&metadata.IndexMetadata{Type: "XML", XmlConfig: &metadata.XmlIndexConfig{Kind: "SELECTIVE", SelectiveClauses: "FOR (p1 = '/a')"}},
		},
	} {
		tt.new.Name, tt.new.Expressions, tt.new.Descending = "i", []string{"a"}, []bool{false}
		old := proto.CloneOf(tt.new)
		old.StoringColumns, old.Predicate, old.XmlConfig, old.Definition = nil, "", nil, tt.old

		want, err := DatabaseDefinition(database(tt.new), DefinitionOptions{})
		require.NoError(t, err)
		require.Contains(t, want, tt.want)
		got, err := DatabaseDefinition(database(old), DefinitionOptions{})
		require.NoError(t, err)
		require.Equal(t, want, got)
		for _, pair := range [][2]*metadata.IndexMetadata{{old, tt.new}, {tt.new, old}} {
			require.True(t, indexesEqual(pair[0], pair[1]), tt.old)
		}
	}
}

// TestIncludedColumnNamedLikeAClause holds an included column whose name reads
// as a WHERE clause to its name.
func TestIncludedColumnNamedLikeAClause(t *testing.T) {
	c := New()
	results, err := c.Exec("CREATE TABLE dbo.t (a INT NOT NULL, [last WHERE seen] INT NULL);\nCREATE INDEX i ON dbo.t (a) INCLUDE ([last WHERE seen]);", nil)
	require.NoError(t, err)
	for _, result := range results {
		require.NoError(t, result.Error)
	}
	got, err := GetTableDefinition("dbo", c.GetTable("dbo", "t"), nil)
	require.NoError(t, err)
	require.Contains(t, got, "INCLUDE ([last WHERE seen]);")
}
