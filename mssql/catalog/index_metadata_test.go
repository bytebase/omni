package catalog

import (
	"strings"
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
		{"PRIMARY", "CREATE PRIMARY XML INDEX [i]", &metadata.IndexMetadata{Type: "XML"}},
		{
			"USING XML INDEX p x FOR VALUE", "USING XML INDEX [p x] FOR VALUE",
			&metadata.IndexMetadata{Type: "XML", Clauses: []string{"USING XML INDEX [p x] FOR VALUE"}},
		},
		{
			"SELECTIVE FOR (p1 = '/a')", "CREATE SELECTIVE XML INDEX [i] ON [dbo].[t] ([a])\nFOR (p1 = '/a')",
			&metadata.IndexMetadata{Type: "XML", Clauses: []string{"FOR (p1 = '/a')"}},
		},
	} {
		tt.new.Name, tt.new.Expressions, tt.new.Descending = "i", []string{"a"}, []bool{false}
		old := proto.CloneOf(tt.new)
		old.StoringColumns, old.Predicate, old.Clauses, old.Definition = nil, "", nil, tt.old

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

// TestPartitionedTableMigration holds a migration that adds a partitioned table
// to where the table and its index are, and to the partition scheme when the
// database has none.
func TestPartitionedTableMigration(t *testing.T) {
	objects := []*metadata.ObjectMetadata{
		{Type: "PARTITION FUNCTION", Name: "pf", Clauses: []string{"(int) AS RANGE RIGHT", "FOR VALUES (1)"}},
		{Type: "PARTITION SCHEME", Name: "ps", Clauses: []string{"AS PARTITION [pf]", "ALL TO ([PRIMARY])"}},
	}
	target := &metadata.DatabaseSchemaMetadata{OtherObjects: objects, Schemas: []*metadata.SchemaMetadata{{Name: "dbo", Tables: []*metadata.TableMetadata{{
		Name:        "t",
		Columns:     []*metadata.ColumnMetadata{{Name: "a", Type: "int"}},
		Indexes:     []*metadata.IndexMetadata{{Name: "i", Type: "NONCLUSTERED", Expressions: []string{"a"}, Clauses: []string{"ON [PRIMARY]"}}},
		PartitionBy: "ON [ps]([a])",
	}}}}}
	const creates = "CREATE PARTITION FUNCTION [pf] (int) AS RANGE RIGHT FOR VALUES (1);\nGO\n\nCREATE PARTITION SCHEME [ps] AS PARTITION [pf] ALL TO ([PRIMARY]);\nGO\n\n"
	for _, existing := range [][]*metadata.ObjectMetadata{nil, objects} {
		from, to := New(), New()
		require.NoError(t, from.LoadMetadata(t.Context(), &metadata.DatabaseSchemaMetadata{OtherObjects: existing, Schemas: []*metadata.SchemaMetadata{{Name: "dbo"}}}))
		require.NoError(t, to.LoadMetadata(t.Context(), target))
		got := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.Contains(t, got, ") ON [ps]([a]);")
		require.Contains(t, got, "([a]) ON [PRIMARY];")
		require.Equal(t, existing == nil, strings.HasPrefix(got, creates), got)
	}
}
