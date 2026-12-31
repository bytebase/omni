package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestTriggerPartsKeepsConstraint splits a constraint trigger that states no
// optional clause, as a migration writes one, and builds it again.
func TestTriggerPartsKeepsConstraint(t *testing.T) {
	trigger, ok := TriggerParts(`CREATE CONSTRAINT TRIGGER "tr" AFTER INSERT ON "public"."t" FOR EACH ROW EXECUTE FUNCTION public.f()`)
	require.True(t, ok)
	require.Equal(t, `CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON public.t NOT DEFERRABLE INITIALLY IMMEDIATE FOR EACH ROW EXECUTE FUNCTION public.f()`, TriggerStatement("public", "t", trigger))
}
