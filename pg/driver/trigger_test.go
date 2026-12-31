package driver

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// triggerSetup has the clauses of CREATE TRIGGER, and names and code that hold
// the words between them.
const triggerSetup = `
CREATE SCHEMA app;
CREATE FUNCTION app.f() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NULL; END';
CREATE FUNCTION app."when ("() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NULL; END';
CREATE TABLE app.t (id int PRIMARY KEY, name text, "on" int);
CREATE TABLE app."For Each" (id int PRIMARY KEY, "when" text);
CREATE VIEW app.v AS SELECT id FROM app.t;
CREATE TRIGGER plain BEFORE INSERT ON app.t FOR EACH ROW EXECUTE PROCEDURE app.f();
CREATE TRIGGER once AFTER INSERT OR DELETE OR UPDATE OR TRUNCATE ON app.t EXECUTE PROCEDURE app.f('it''s', 'WHEN (x) EXECUTE');
CREATE TRIGGER of_columns AFTER UPDATE OF name, "on" ON app.t FOR EACH ROW WHEN (((old.name IS DISTINCT FROM new.name) AND (new.name <> ' FOR EACH ROW '))) EXECUTE PROCEDURE app.f();
CREATE TRIGGER "Execute ON" BEFORE UPDATE ON app."For Each" FOR EACH ROW WHEN (new."when" = 'x') EXECUTE PROCEDURE app."when ("();
CREATE TRIGGER transitions AFTER UPDATE ON app.t REFERENCING OLD TABLE AS o NEW TABLE AS "When" FOR EACH STATEMENT EXECUTE PROCEDURE app.f();
CREATE TRIGGER instead INSTEAD OF INSERT OR DELETE ON app.v FOR EACH ROW EXECUTE PROCEDURE app.f();
CREATE CONSTRAINT TRIGGER checked AFTER INSERT ON app.t FOR EACH ROW EXECUTE PROCEDURE app.f();
CREATE CONSTRAINT TRIGGER deferred AFTER INSERT ON app.t FROM app."For Each" DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (new.id > 0) EXECUTE PROCEDURE app.f();
CREATE TRIGGER switched_off BEFORE DELETE ON app.t FOR EACH ROW EXECUTE PROCEDURE app.f();
ALTER TABLE app.t DISABLE TRIGGER switched_off;
CREATE TRIGGER always BEFORE DELETE ON app.t FOR EACH ROW EXECUTE PROCEDURE app.f();
ALTER TABLE app.t ENABLE ALWAYS TRIGGER always;
CREATE TRIGGER replica BEFORE DELETE ON app.t FOR EACH ROW EXECUTE PROCEDURE app.f();
ALTER TABLE app.t ENABLE REPLICA TRIGGER replica;
CREATE FUNCTION app.seen() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END';
CREATE EVENT TRIGGER seen_always ON ddl_command_end EXECUTE FUNCTION app.seen();
ALTER EVENT TRIGGER seen_always ENABLE ALWAYS;
CREATE EVENT TRIGGER seen_replica ON ddl_command_end EXECUTE FUNCTION app.seen();
ALTER EVENT TRIGGER seen_replica ENABLE REPLICA;
`

// TestTriggerStatementIsTheServers holds the CREATE TRIGGER the dump builds from
// a trigger's parts to pg_get_triggerdef on every release, and restores the
// dump, in which every trigger and event trigger keeps its state.
func TestTriggerStatementIsTheServers(t *testing.T) {
	for _, role := range versions {
		t.Run(role, func(t *testing.T) {
			source, restored := restoreDump(t, role, testcontainer.Database(t), triggerSetup)
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
			dump, err := dumpDefinition(source)
			if err != nil {
				t.Fatal(err)
			}
			for name, statement := range serverTriggers(t, role, testcontainer.Database(t)) {
				if !strings.Contains(dump, "\n"+statement+";\n") {
					t.Errorf("the dump does not write trigger %s as the server does:\n%s", name, statement)
				}
			}
			modes := map[string]string{"always": "ALWAYS", "replica": "REPLICA", "seen_always": "ALWAYS", "seen_replica": "REPLICA"}
			for _, trigger := range source.GetEventTriggers() {
				if trigger.GetEnableMode() != modes[trigger.GetName()] {
					t.Errorf("event trigger %s: mode = %s", trigger.GetName(), trigger.GetEnableMode())
				}
			}
			for _, schema := range source.GetSchemas() {
				for _, table := range schema.GetTables() {
					for _, trigger := range table.GetTriggers() {
						if !strings.HasPrefix(trigger.GetBody(), "EXECUTE ") {
							t.Errorf("trigger %s stores more than what it runs: %s", trigger.GetName(), trigger.GetBody())
						}
						if trigger.GetDisabled() != (trigger.GetName() == "switched_off") {
							t.Errorf("trigger %s: disabled = %t", trigger.GetName(), trigger.GetDisabled())
						}
						if trigger.GetEnableMode() != modes[trigger.GetName()] {
							t.Errorf("trigger %s: mode = %s", trigger.GetName(), trigger.GetEnableMode())
						}
					}
				}
			}
			if t.Failed() {
				t.Log(dump)
			}
		})
	}
}

// serverTriggers returns the statement the server states for each trigger of the
// database, as the sync reads it.
func serverTriggers(t *testing.T, role, name string) map[string]string {
	t.Helper()
	db := testcontainer.OpenDatabaseNumberingOIDs(t, role, name)
	t.Cleanup(func() { db.Close() })
	rows, err := db.QueryContext(context.Background(), `SELECT tgname, pg_get_triggerdef(oid) FROM pg_trigger WHERE NOT tgisinternal ORDER BY tgname`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	statements := map[string]string{}
	for rows.Next() {
		var trigger, statement string
		if err := rows.Scan(&trigger, &statement); err != nil {
			t.Fatal(err)
		}
		statements[trigger] = statement
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(statements) != strings.Count(triggerSetup, "EXECUTE PROCEDURE") {
		t.Fatalf("read %d triggers", len(statements))
	}
	return statements
}
