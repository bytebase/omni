package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestCompareTriggersSkipsStateAnOldSyncDidNotRead compares a disabled trigger
// with the snapshot of an older sync, which stored the statement and no state.
func TestCompareTriggersSkipsStateAnOldSyncDidNotRead(t *testing.T) {
	const statement = `CREATE OR REPLACE TRIGGER "S"."TR" BEFORE INSERT ON "S"."T" FOR EACH ROW BEGIN NULL; END;`
	parts, ok := TriggerParts(statement)
	require.True(t, ok)
	parts.Name = "TR"
	disabled := proto.CloneOf(parts)
	disabled.Disabled = true
	old := &metadatapb.TriggerMetadata{Name: "TR", Body: statement}

	compare := func(a, b *metadatapb.TriggerMetadata) []*TriggerDiff {
		return compareTriggers([]*metadatapb.TriggerMetadata{a}, []*metadatapb.TriggerMetadata{b})
	}
	require.Empty(t, compare(old, disabled))
	require.Empty(t, compare(disabled, old))
	require.Empty(t, compare(old, parts))
	require.NotEmpty(t, compare(parts, disabled))
	require.True(t, disabled.Disabled, "comparing changed the metadata")
}
