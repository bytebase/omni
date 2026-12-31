package catalog

import (
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/stretchr/testify/require"
)

// TestTriggerPartsKeepsConstraint splits a constraint trigger that states no
// optional clause, as a migration writes one, and builds it again.
func TestTriggerPartsKeepsConstraint(t *testing.T) {
	trigger, ok := TriggerParts(`CREATE CONSTRAINT TRIGGER "tr" AFTER INSERT ON "public"."t" FOR EACH ROW EXECUTE FUNCTION public.f()`)
	require.True(t, ok)
	require.Equal(t, `CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON public.t NOT DEFERRABLE INITIALLY IMMEDIATE FOR EACH ROW EXECUTE FUNCTION public.f()`, TriggerStatement("public", "t", trigger))
}

// TestTriggerPartsTransitionNamedExecute gives a transition table the name of
// the word that starts the action.
func TestTriggerPartsTransitionNamedExecute(t *testing.T) {
	const statement = `CREATE TRIGGER tr AFTER UPDATE ON public.t REFERENCING OLD TABLE AS execute NEW TABLE AS n FOR EACH STATEMENT EXECUTE FUNCTION public.f()`
	trigger, ok := TriggerParts(statement)
	require.True(t, ok)
	require.Equal(t, "OLD TABLE AS execute NEW TABLE AS n", trigger.Referencing)
	require.Equal(t, statement, TriggerStatement("public", "t", trigger))
	_, ok = TriggerParts("CREATE TRIGGER tr AFTER UPDATE ON public.t REFERENCING OLD TABLE AS execute")
	require.False(t, ok)
}

// TestApplyDiffTakesTriggerState enables a disabled trigger in the script that
// renames its table.
func TestApplyDiffTakesTriggerState(t *testing.T) {
	empty, before := NewWithVersion(PG17), NewWithVersion(PG17)
	_, err := before.Exec(`
		CREATE FUNCTION public.f() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END; $$;
		CREATE TABLE public.t (id integer);
		CREATE TRIGGER tr BEFORE INSERT ON public.t FOR EACH ROW EXECUTE FUNCTION public.f();
		ALTER TABLE public.t DISABLE TRIGGER tr;`, nil)
	require.NoError(t, err)
	meta := ApplyDiffToMetadata(&metadatapb.DatabaseSchemaMetadata{Name: "postgres"}, empty, before, Diff(empty, before))
	require.True(t, findSchema(meta, "public").Tables[0].Triggers[0].Disabled)

	after := before.Clone()
	_, err = after.Exec("ALTER TABLE public.t ENABLE TRIGGER tr; ALTER TABLE public.t RENAME TO t2;", nil)
	require.NoError(t, err)
	renamed := findSchema(ApplyDiffToMetadata(meta, before, after, Diff(before, after)), "public").Tables[0]
	require.Equal(t, "t2", renamed.Name)
	require.False(t, renamed.Triggers[0].Disabled)
}
