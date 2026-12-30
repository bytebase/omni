package catalog

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	metadatapb "github.com/bytebase/omni/metadata"
)

// ruleStatements are rules as pg_get_ruledef states them, with their parts.
var ruleStatements = []struct {
	statement string
	rule      *metadatapb.RuleMetadata
}{
	{
		statement: "CREATE RULE r AS\n    ON DELETE TO app.t DO INSTEAD NOTHING;",
		rule:      &metadatapb.RuleMetadata{Name: "r", Event: "DELETE", IsInstead: true, Action: "NOTHING"},
	},
	{
		statement: "CREATE RULE r AS\n    ON INSERT TO app.t DO\n NOTIFY y;",
		rule:      &metadatapb.RuleMetadata{Name: "r", Event: "INSERT", Action: "NOTIFY y"},
	},
	{
		// The words that split the statement are in a name, a string and a subquery too.
		statement: "CREATE RULE \"DO WHERE ON\" AS\n    ON UPDATE TO app.t\n   WHERE old.s = ' DO INSTEAD '::text AND (new.id IN ( SELECT log_1.id\n           FROM app.log log_1\n          WHERE log_1.s = ' WHERE '::text)) DO INSTEAD  UPDATE app.log SET s = 'a DO b; c'::text\n  WHERE log.id = old.id;",
		rule: &metadatapb.RuleMetadata{
			Name: "DO WHERE ON", Event: "UPDATE", IsInstead: true,
			Condition: "old.s = ' DO INSTEAD '::text AND (new.id IN ( SELECT log_1.id\n           FROM app.log log_1\n          WHERE log_1.s = ' WHERE '::text))",
			Action:    "UPDATE app.log SET s = 'a DO b; c'::text\n  WHERE log.id = old.id",
		},
	},
	{
		statement: "CREATE RULE r AS\n    ON INSERT TO app.t\n   WHERE\n        CASE\n            WHEN new.id > 1 THEN true\n            ELSE false\n        END DO  SELECT 1 AS \"?column?\";",
		rule: &metadatapb.RuleMetadata{
			Name: "r", Event: "INSERT", Action: "SELECT 1 AS \"?column?\"",
			Condition: "CASE\n            WHEN new.id > 1 THEN true\n            ELSE false\n        END",
		},
	},
	{
		statement: "CREATE RULE r AS\n    ON DELETE TO app.t DO ( DELETE FROM app.log\n  WHERE log.id = 3;\n DELETE FROM app.log;\n);",
		rule:      &metadatapb.RuleMetadata{Name: "r", Event: "DELETE", Action: "( DELETE FROM app.log\n  WHERE log.id = 3;\n DELETE FROM app.log;\n)"},
	},
	{
		// A release newer than the parser may write a clause it does not know.
		statement: "CREATE RULE r AS\n    ON INSERT TO app.t DO INSTEAD  FROB app.log WITHIN 3;",
		rule:      &metadatapb.RuleMetadata{Name: "r", Event: "INSERT", IsInstead: true, Action: "FROB app.log WITHIN 3"},
	},
}

// TestRuleParts splits each statement, writes it again from its parts, and
// upgrades it from the form an older sync stored.
func TestRuleParts(t *testing.T) {
	for _, tc := range ruleStatements {
		tc.rule.IsEnabled = true
		got := upgradedRule(&metadatapb.RuleMetadata{Name: tc.rule.Name, IsEnabled: true, Condition: "cut short", Action: tc.statement, Definition: tc.statement})
		if diff := cmp.Diff(tc.rule, got, protocmp.Transform()); diff != "" {
			t.Errorf("parts of %s (-want +got):\n%s", tc.statement, diff)
		}
		if diff := cmp.Diff(tc.statement, ruleStatement("app", "t", tc.rule)); diff != "" {
			t.Errorf("statement (-want +got):\n%s", diff)
		}
	}
	for _, statement := range []string{"", "not a rule", "CREATE RULE r AS ON INSERT TO t", "CREATE RULE r AS ON INSERT TO t DO", "CREATE RULE r AS ON INSERT TO t DO INSTEAD;"} {
		if _, ok := RuleParts(statement); ok {
			t.Errorf("%q reads as a rule", statement)
		}
	}
}

// TestDumpWritesRulesFromTheirParts dumps a rule in both forms, a disabled rule
// and an event trigger.
func TestDumpWritesRulesFromTheirParts(t *testing.T) {
	statement := "CREATE RULE \"Copy\" AS\n    ON INSERT TO app.t\n   WHERE new.id > 1 DO  INSERT INTO app.log (id)\n  VALUES (new.id);"
	for _, rule := range []*metadatapb.RuleMetadata{
		{Name: "Copy", Event: "INSERT", Condition: "new.id > 1", Action: "INSERT INTO app.log (id)\n  VALUES (new.id)", IsEnabled: true},
		{Name: "Copy", Event: "INSERT", Condition: "new.id > 1", Action: statement, Definition: statement, IsEnabled: true},
	} {
		got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{
			EventTriggers: []*metadatapb.EventTriggerMetadata{{Name: "e", Event: "sql_drop", Tags: []string{"DROP TABLE"}, FunctionSchema: "app", FunctionName: "f", Enabled: true}},
			Schemas: []*metadatapb.SchemaMetadata{{Name: "app", Tables: []*metadatapb.TableMetadata{{
				Name:    "t",
				Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "integer"}},
				Rules:   []*metadatapb.RuleMetadata{rule, {Name: "off", Event: "DELETE", IsInstead: true, Action: "NOTHING"}},
			}}}},
		}, DefinitionOptions{})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			statement,
			`ALTER TABLE "app"."t" DISABLE RULE "off";`,
			"CREATE EVENT TRIGGER \"e\" ON sql_drop\n  WHEN TAG IN ('DROP TABLE')\n  EXECUTE FUNCTION \"app\".\"f\"();",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("the dump has no\n%s\n\n%s", want, got)
			}
		}
	}
}
