package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

// TestTriggerEventsReadBothForms holds the events to the form of every engine,
// and reads the one an older sync stored.
func TestTriggerEventsReadBothForms(t *testing.T) {
	trigger, ok := TriggerParts("CREATE TRIGGER dbo.tr ON dbo.t AFTER INSERT , UPDATE,DELETE AS SELECT 1")
	require.True(t, ok)
	trigger.Name = "tr"
	require.Equal(t, "INSERT OR UPDATE OR DELETE", trigger.Event)
	require.Contains(t, triggerStatement("dbo", "t", trigger), "\nAFTER INSERT, UPDATE, DELETE\n")

	old := proto.CloneOf(trigger)
	old.Event = "INSERT,UPDATE,DELETE"
	require.True(t, triggersEqual(old, trigger))
}
