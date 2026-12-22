package analysis

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/catalog"
)

// TestCatalogKnowsTheSchemasTheSyncSkips checks that pg/catalog, on a
// catalog loaded from a synced schema, takes every schema the sync leaves
// out (systemSchemas) as one the database may hold, and still refuses one
// the sync would have read: the catalog keeps its own list of the schemas
// the sync skips, which must name the same ones. PostgreSQL's own schemas,
// and the pg_ names it reserves for them, are left aside.
func TestCatalogKnowsTheSchemasTheSyncSkips(t *testing.T) {
	load := func() *catalog.Catalog {
		c := catalog.New()
		_, err := c.LoadMetadata(context.Background(), &metadatapb.DatabaseSchemaMetadata{
			Name:    "postgres",
			Schemas: []*metadatapb.SchemaMetadata{{Name: "public"}},
		}, catalog.LoadMetadataOptions{Full: true})
		require.NoError(t, err)
		return c
	}
	comment := func(c *catalog.Catalog, schema string) error {
		results, err := c.Exec(`COMMENT ON SCHEMA "`+schema+`" IS 'x'`, nil)
		require.NoError(t, err)
		require.Len(t, results, 1)
		return results[0].Error
	}
	for _, name := range slices.Sorted(maps.Keys(systemSchemas)) {
		if strings.HasPrefix(name, "pg_") || name == "information_schema" {
			continue
		}
		require.NoError(t, comment(load(), name), "a schema the sync skips: %s", name)
	}
	require.Error(t, comment(load(), "app"), "a schema the sync reads")
}
