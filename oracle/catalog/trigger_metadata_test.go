package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

const oldTriggerStatement = `CREATE OR REPLACE TRIGGER "S"."TR" BEFORE INSERT ON "S"."R" FOR EACH ROW BEGIN NULL; END;`

// triggerSnapshots returns a snapshot with trigger on a table, and one with it
// on a view.
func triggerSnapshots(trigger *metadatapb.TriggerMetadata) map[string]*metadatapb.DatabaseSchemaMetadata {
	columns := []*metadatapb.ColumnMetadata{{Name: "ID", Type: "NUMBER", Nullable: true, Position: 1}}
	triggers := []*metadatapb.TriggerMetadata{trigger}
	return map[string]*metadatapb.DatabaseSchemaMetadata{
		"table": {Name: "S", Schemas: []*metadatapb.SchemaMetadata{{Name: "S", Tables: []*metadatapb.TableMetadata{{Name: "R", Columns: columns, Triggers: triggers}}}}},
		"view":  {Name: "S", Schemas: []*metadatapb.SchemaMetadata{{Name: "S", Views: []*metadatapb.ViewMetadata{{Name: "R", Definition: "SELECT 1 AS ID FROM DUAL", Columns: columns, Triggers: triggers}}}}},
	}
}

// TestMigrationSkipsStateAnOldSyncDidNotRead compares a disabled trigger with the
// snapshot of an older sync, which stored the statement and no state.
func TestMigrationSkipsStateAnOldSyncDidNotRead(t *testing.T) {
	enabled, ok := TriggerParts(oldTriggerStatement)
	require.True(t, ok)
	enabled.Name = "TR"
	disabled := proto.CloneOf(enabled)
	disabled.Disabled = true
	old := &metadatapb.TriggerMetadata{Name: "TR", Body: oldTriggerStatement}

	for _, relation := range []string{"table", "view"} {
		migrate := func(from, to *metadatapb.TriggerMetadata) string {
			script, err := Engine.MetadataMigration(t.Context(), analysis.MetadataMigrationRequest{
				From: &analysis.Database{Metadata: triggerSnapshots(from)[relation]},
				To:   &analysis.Database{Metadata: triggerSnapshots(to)[relation]},
			})
			require.NoError(t, err)
			return script
		}
		for _, now := range []*metadatapb.TriggerMetadata{enabled, disabled} {
			require.Empty(t, migrate(old, now), relation)
			require.Empty(t, migrate(now, old), relation)
		}
		require.NotEmpty(t, migrate(enabled, disabled), relation)
	}
	require.True(t, proto.Equal(old, &metadatapb.TriggerMetadata{Name: "TR", Body: oldTriggerStatement}), "the migration changed the snapshot")
}

// TestExecChangesStateAnOldSyncDidNotRead replays a change of the state on a
// snapshot of an older sync, which stored the statement and no state.
func TestExecChangesStateAnOldSyncDidNotRead(t *testing.T) {
	for relation, meta := range triggerSnapshots(&metadatapb.TriggerMetadata{Name: "TR", Body: oldTriggerStatement}) {
		load := func(statement string) *Catalog {
			c := New()
			_, err := c.LoadMetadata(t.Context(), proto.CloneOf(meta))
			require.NoError(t, err)
			results, err := c.Exec(statement, nil)
			require.NoError(t, err)
			for _, result := range results {
				require.NoError(t, result.Error)
			}
			return c
		}
		before, after := load(""), load("ALTER TRIGGER TR DISABLE")
		require.False(t, Diff(before, after).IsEmpty(), relation)
		require.False(t, Diff(after, load("ALTER TRIGGER TR ENABLE")).IsEmpty(), relation)
		require.True(t, Diff(before, load("ALTER TRIGGER TR ENABLE")).IsEmpty(), relation)
	}
}
