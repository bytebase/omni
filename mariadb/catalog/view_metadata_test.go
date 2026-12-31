package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/metadata"
)

// TestViewCheckOption dumps a view alike whether its check option is in its own
// field or, as an older sync stored it, at the end of the query, and sees no
// change between the two.
func TestViewCheckOption(t *testing.T) {
	t.Parallel()

	snapshot := func(definition, option string) *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Position: 1, Type: "int(11)"}}}},
			Views:  []*metadata.ViewMetadata{{Name: "v", Definition: definition, CheckOption: option, Columns: []*metadata.ColumnMetadata{{Name: "id", Position: 1, Type: "int(11)"}}}},
		}}}
	}
	const query = "select `db`.`t`.`id` AS `id` from `db`.`t` where `db`.`t`.`id` > 0"
	parts := snapshot(query, "LOCAL")
	stored := snapshot(query+" WITH LOCAL CHECK OPTION", "")

	for _, sdl := range []bool{false, true} {
		want, err := DatabaseDefinition(parts, DefinitionOptions{SDLFormat: sdl})
		require.NoError(t, err)
		require.Contains(t, want, "WITH LOCAL CHECK OPTION")
		got, err := DatabaseDefinition(stored, DefinitionOptions{SDLFormat: sdl})
		require.NoError(t, err)
		require.Equal(t, want, got)
	}

	load := func(meta *metadata.DatabaseSchemaMetadata) *Catalog {
		c := New()
		report, err := c.LoadMetadataInto(t.Context(), meta, "db")
		require.NoError(t, err)
		require.Empty(t, report.Degraded)
		return c
	}
	require.True(t, Diff(load(stored), load(parts)).IsEmpty())
	require.False(t, Diff(load(snapshot(query, "")), load(parts)).IsEmpty())
}
