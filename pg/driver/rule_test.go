package driver

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// ruleSetup makes rules that reach every form pg_get_ruledef writes, some of
// them with the words that split a statement in a name, a string or a subquery.
const ruleSetup = `
CREATE SCHEMA app;
CREATE TABLE app.t (id int, s text);
CREATE TABLE app.log (id int, s text);
CREATE TABLE app."O dd""T" (id int, "WHERE" text);
CREATE VIEW app.v AS SELECT id, s FROM app.t;
CREATE RULE nothing AS ON DELETE TO app.t DO INSTEAD NOTHING;
CREATE RULE also AS ON INSERT TO app.t DO ALSO INSERT INTO app.log VALUES (new.id, new.s);
CREATE RULE split_words AS ON UPDATE TO app.t WHERE old.s = ' DO INSTEAD ' AND new.id IN (SELECT id FROM app.log WHERE s = ' WHERE ')
    DO INSTEAD UPDATE app.log SET s = 'a DO b; c' WHERE id = old.id;
CREATE RULE "DO WHERE ""x" AS ON INSERT TO app."O dd""T" WHERE new."WHERE" <> 'it''s \' DO INSTEAD NOTHING;
CREATE RULE several AS ON INSERT TO app.t WHERE new.id > 5
    DO ALSO (INSERT INTO app.log VALUES (1, 'x;y'); DELETE FROM app.log WHERE id = 3);
CREATE RULE notify_only AS ON DELETE TO app.t DO ALSO NOTIFY y;
CREATE RULE begins_with_case AS ON INSERT TO app.log WHERE CASE WHEN new.id > 1 THEN true ELSE false END DO ALSO SELECT 1;
CREATE RULE set_operation AS ON DELETE TO app.log DO ALSO ((SELECT 1 LIMIT 1) UNION ALL SELECT 2);
CREATE RULE with_query AS ON UPDATE TO app.log
    DO ALSO WITH w AS (SELECT 1 AS id) INSERT INTO app.t SELECT id, 'w' FROM w;
CREATE RULE view_insert AS ON INSERT TO app.v DO INSTEAD INSERT INTO app.t VALUES (new.id, new.s) RETURNING t.id, t.s;
CREATE RULE line_break AS ON INSERT TO app.v WHERE new.id < 0 DO ALSO INSERT INTO app.log VALUES (new.id, E'line\nbreak');
CREATE RULE switched_off AS ON DELETE TO app.t DO ALSO NOTIFY z;
ALTER TABLE app.t DISABLE RULE switched_off;
CREATE RULE always AS ON DELETE TO app.t DO ALSO NOTIFY a;
ALTER TABLE app.t ENABLE ALWAYS RULE always;
CREATE RULE replica AS ON DELETE TO app.t DO ALSO NOTIFY r;
ALTER TABLE app.t ENABLE REPLICA RULE replica;
`

// TestRuleStatementIsTheServers holds the CREATE RULE the dump builds from a
// rule's parts to pg_get_ruledef on every release, and restores the dump, in
// which every rule keeps its state.
func TestRuleStatementIsTheServers(t *testing.T) {
	for _, role := range versions {
		t.Run(role, func(t *testing.T) {
			source, restored := restoreDump(t, role, testcontainer.Database(t), ruleSetup)
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
			dump, err := dumpDefinition(source)
			if err != nil {
				t.Fatal(err)
			}
			for name, statement := range serverRules(t, role, testcontainer.Database(t)) {
				if !strings.Contains(dump, "\n"+statement+"\n") {
					t.Errorf("the dump does not write rule %s as the server does:\n%s", name, statement)
				}
			}
			for _, schema := range source.GetSchemas() {
				for _, table := range schema.GetTables() {
					for _, rule := range table.GetRules() {
						if rule.GetDefinition() != "" {
							t.Errorf("rule %s stores its statement", rule.GetName())
						}
						if want := map[string]string{"always": "ALWAYS", "replica": "REPLICA"}[rule.GetName()]; rule.GetEnableMode() != want {
							t.Errorf("rule %s: mode = %s", rule.GetName(), rule.GetEnableMode())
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

// serverRules returns the statement the server states for each rule of the
// database, as the sync reads it.
func serverRules(t *testing.T, role, name string) map[string]string {
	t.Helper()
	db := testcontainer.OpenDatabaseNumberingOIDs(t, role, name)
	t.Cleanup(func() { db.Close() })
	rows, err := db.QueryContext(context.Background(), `
		SELECT r.rulename, pg_get_ruledef(r.oid, true)
		FROM pg_rewrite r
		JOIN pg_class c ON c.oid = r.ev_class
		WHERE c.relnamespace = 'app'::regnamespace AND r.rulename <> '_RETURN'
		ORDER BY r.rulename`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	statements := map[string]string{}
	for rows.Next() {
		var rule, statement string
		if err := rows.Scan(&rule, &statement); err != nil {
			t.Fatal(err)
		}
		statements[rule] = statement
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(statements) != strings.Count(ruleSetup, "CREATE RULE") {
		t.Fatalf("read %d rules", len(statements))
	}
	return statements
}
