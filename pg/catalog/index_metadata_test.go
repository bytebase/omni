package catalog

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestIndexStatement holds an index's parts to its CREATE INDEX as
// pg_get_indexdef writes it on PostgreSQL 18, read as the sync reads it and
// from the statement an older sync stored.
func TestIndexStatement(t *testing.T) {
	for _, tt := range []struct {
		statement string
		index     *metadatapb.IndexMetadata
		// want holds the parts the statement adds to index.
		want *metadatapb.IndexMetadata
	}{
		{
			`CREATE UNIQUE INDEX "t WHERE" ON "S".t USING btree (a, "B" DESC)`,
			&metadatapb.IndexMetadata{Name: "t WHERE", Type: "btree", Unique: true, Expressions: []string{"a", `"B"`}, Descending: []bool{false, true}},
			&metadatapb.IndexMetadata{},
		},
		{
			`CREATE INDEX i ON "S".t USING btree (a COLLATE "C" text_pattern_ops DESC NULLS LAST, lower(b) COLLATE "S"."my coll", (a || b) NULLS FIRST) INCLUDE (c, "last WHERE seen") WITH (fillfactor='70', deduplicate_items=off) WHERE (a <> ' WHERE ('::text)`,
			&metadatapb.IndexMetadata{
				Name: "i", Type: "btree", Expressions: []string{"a", "lower(b)", "(a || b)"}, Descending: []bool{true, false, false},
				OpclassNames: []string{"text_pattern_ops", "text_ops", "text_ops"}, OpclassDefaults: []bool{false, true, true},
			},
			&metadatapb.IndexMetadata{
				Collations:     []string{`"C"`, `"S"."my coll"`, ""},
				NullsFirst:     []bool{false, false, true},
				OpclassNames:   []string{"text_pattern_ops", "text_ops", "text_ops"},
				StoringColumns: []string{"c", "last WHERE seen"},
				Options:        []string{"fillfactor=70", "deduplicate_items=off"},
				Predicate:      `(a <> ' WHERE ('::text)`,
			},
		},
		{
			`CREATE INDEX i ON "S".t USING gist (to_tsvector('simple'::regconfig, a) tsvector_ops (siglen='100'), b "Ext".gist_trgm_ops)`,
			&metadatapb.IndexMetadata{
				Name: "i", Type: "gist", Expressions: []string{"to_tsvector('simple'::regconfig, a)", "b"}, Descending: []bool{false, false},
				OpclassNames: []string{"tsvector_ops", "gist_trgm_ops"}, OpclassDefaults: []bool{true, false},
			},
			&metadatapb.IndexMetadata{
				OpclassNames: []string{"tsvector_ops (siglen='100')", `"Ext".gist_trgm_ops`},
			},
		},
		{
			`CREATE UNIQUE INDEX i ON "S".t USING btree (a) NULLS NOT DISTINCT WHERE active`,
			&metadatapb.IndexMetadata{Name: "i", Type: "btree", Unique: true, Expressions: []string{"a"}, Descending: []bool{false}},
			&metadatapb.IndexMetadata{Clauses: []string{"NULLS NOT DISTINCT"}, Predicate: "active"},
		},
	} {
		old := &metadatapb.IndexMetadata{Definition: tt.statement + ";"}
		old.Name, old.Type, old.Unique, old.Expressions, old.Descending = tt.index.Name, tt.index.Type, tt.index.Unique, tt.index.Expressions, tt.index.Descending
		old.OpclassNames, old.OpclassDefaults = append([]string(nil), tt.index.OpclassNames...), tt.index.OpclassDefaults
		SetIndexClauses(tt.index, tt.statement)
		require.Equal(t, tt.want.Collations, tt.index.Collations)
		require.Equal(t, tt.want.NullsFirst, tt.index.NullsFirst)
		require.Equal(t, tt.want.OpclassNames, tt.index.OpclassNames)
		require.Equal(t, tt.want.StoringColumns, tt.index.StoringColumns)
		require.Equal(t, tt.want.Options, tt.index.Options)
		require.Equal(t, tt.want.Clauses, tt.index.Clauses)
		require.Equal(t, tt.want.Predicate, tt.index.Predicate)
		require.Equal(t, tt.statement, IndexStatement("S", "t", tt.index))
		require.Equal(t, tt.statement, IndexStatement("S", "t", old))
		require.Equal(t, IndexStatement("S", "t", upgradedIndex(old)), IndexStatement("S", "t", tt.index))
	}
}

// TestOldSyncedIndexes holds a snapshot whose indexes an older sync stored as
// their CREATE INDEX to the same definition as one that holds their parts, and
// to no migration between the two.
func TestOldSyncedIndexes(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "driver", "testdata", "sync", "pg18.json"))
	require.NoError(t, err)
	synced := &metadatapb.DatabaseSchemaMetadata{}
	require.NoError(t, protojson.Unmarshal(b, synced))
	old := proto.CloneOf(synced)
	indexes := 0
	store := func(schema, relation string, list []*metadatapb.IndexMetadata, partitioned bool) {
		for _, index := range list {
			indexes++
			statement := indexStatement(schema, relation, index, partitioned)
			for i, class := range index.OpclassNames {
				class, _, _ = strings.Cut(class, " (")
				index.OpclassNames[i] = class[strings.LastIndex(class, ".")+1:]
			}
			index.Definition = statement + ";"
			index.Collations, index.NullsFirst, index.StoringColumns = nil, nil, nil
			index.Options, index.Clauses, index.Predicate = nil, nil, ""
		}
	}
	for _, schema := range old.Schemas {
		for _, table := range schema.Tables {
			store(schema.Name, table.Name, table.Indexes, len(table.Partitions) > 0)
			forEachPartition(schema.Name, table, func(schema string, p *metadatapb.TablePartitionMetadata) {
				store(schema, p.Name, p.Indexes, len(p.Subpartitions) > 0)
			})
		}
		for _, view := range schema.MaterializedViews {
			store(schema.Name, view.Name, view.Indexes, false)
		}
	}
	require.Greater(t, indexes, 20)

	want, err := DatabaseDefinition(synced, DefinitionOptions{})
	require.NoError(t, err)
	got, err := DatabaseDefinition(old, DefinitionOptions{})
	require.NoError(t, err)
	require.Equal(t, want, got)
	for _, pair := range [][2]*metadatapb.DatabaseSchemaMetadata{{old, synced}, {synced, old}} {
		sql, err := testMetadataMigration(pair[0], pair[1])
		require.NoError(t, err)
		require.Empty(t, sql)
	}
	bare := proto.CloneOf(synced)
	for _, schema := range bare.Schemas {
		for _, table := range schema.Tables {
			if len(table.Partitions) > 0 {
				continue
			}
			table.Indexes = slices.DeleteFunc(table.Indexes, func(index *metadatapb.IndexMetadata) bool { return !index.IsConstraint })
		}
	}
	created, err := testMetadataMigration(bare, synced)
	require.NoError(t, err)
	require.Contains(t, created, "CREATE INDEX ticket_mixed ON app.ticket USING btree")
	fromOld, err := testMetadataMigration(bare, old)
	require.NoError(t, err)
	require.Equal(t, created, fromOld)
}
