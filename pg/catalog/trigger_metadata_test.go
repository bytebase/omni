package catalog

import (
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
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

// TestApplyDiffTakesFiringMode carries ENABLE ALWAYS and ENABLE REPLICA of a
// trigger, a rule and an event trigger into the metadata and back.
func TestApplyDiffTakesFiringMode(t *testing.T) {
	empty, before := NewWithVersion(PG17), NewWithVersion(PG17)
	_, err := before.Exec(`
		CREATE FUNCTION public.f() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END; $$;
		CREATE FUNCTION public.e() RETURNS event_trigger LANGUAGE plpgsql AS $$ BEGIN END; $$;
		CREATE TABLE public.t (id integer);
		CREATE TRIGGER tr BEFORE INSERT ON public.t FOR EACH ROW EXECUTE FUNCTION public.f();
		ALTER TABLE public.t ENABLE ALWAYS TRIGGER tr;
		CREATE RULE r AS ON DELETE TO public.t DO ALSO NOTIFY n;
		ALTER TABLE public.t ENABLE REPLICA RULE r;
		CREATE EVENT TRIGGER et ON ddl_command_end EXECUTE FUNCTION public.e();
		ALTER EVENT TRIGGER et ENABLE ALWAYS;`, nil)
	require.NoError(t, err)
	meta := ApplyDiffToMetadata(&metadatapb.DatabaseSchemaMetadata{Name: "postgres"}, empty, before, Diff(empty, before))
	table := findSchema(meta, "public").Tables[0]
	require.Equal(t, "ALWAYS", table.Triggers[0].EnableMode)
	require.Equal(t, "REPLICA", table.Rules[0].EnableMode)
	require.Equal(t, "ALWAYS", meta.EventTriggers[0].EnableMode)

	script, err := MetadataMigration(t.Context(), &metadatapb.DatabaseSchemaMetadata{Name: "postgres"}, meta, MetadataMigrationOptions{})
	require.NoError(t, err)
	for _, state := range []string{`ENABLE ALWAYS TRIGGER "tr"`, `ENABLE REPLICA RULE "r"`, `ALTER EVENT TRIGGER "et" ENABLE ALWAYS`} {
		require.Contains(t, script, state)
	}
	same, err := MetadataMigration(t.Context(), meta, meta, MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Empty(t, same)
}

// TestMigrationSkipsStateAnOldSyncDidNotRead compares a disabled trigger with the
// snapshot of an older sync, which stored the statement and no state.
func TestMigrationSkipsStateAnOldSyncDidNotRead(t *testing.T) {
	const statement = "CREATE TRIGGER tr BEFORE INSERT ON public.t FOR EACH ROW EXECUTE FUNCTION public.f()"
	enabled, ok := TriggerParts(statement)
	require.True(t, ok)
	disabled := proto.CloneOf(enabled)
	disabled.Disabled = true
	old := &metadatapb.TriggerMetadata{Name: "tr", Body: statement}

	migrate := func(from, to *metadatapb.TriggerMetadata) string {
		snapshot := func(trigger *metadatapb.TriggerMetadata) *metadatapb.DatabaseSchemaMetadata {
			return &metadatapb.DatabaseSchemaMetadata{Name: "postgres", Schemas: []*metadatapb.SchemaMetadata{{
				Name:      "public",
				Functions: []*metadatapb.FunctionMetadata{{Name: "f", Signature: `"f"()`, Definition: "CREATE FUNCTION public.f() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END; $$"}},
				Tables: []*metadatapb.TableMetadata{{
					Name: "t", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "integer", Position: 1}}, Triggers: []*metadatapb.TriggerMetadata{trigger},
				}},
			}}}
		}
		script, err := MetadataMigration(t.Context(), snapshot(from), snapshot(to), MetadataMigrationOptions{})
		require.NoError(t, err)
		return script
	}
	for _, now := range []*metadatapb.TriggerMetadata{enabled, disabled} {
		require.Empty(t, migrate(old, now))
		require.Empty(t, migrate(now, old))
	}
	require.Contains(t, migrate(enabled, disabled), "DISABLE TRIGGER")
}
