package deparse

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestDefinitionReads holds the references a definition names to the objects
// in its database, so a script's order is built from the parser's view of
// the server's statement rather than from its text.
func TestDefinitionReads(t *testing.T) {
	tests := []struct {
		name     string
		stmt     string
		database string
		want     []string
	}{
		{
			name:     "view reads a table",
			stmt:     "CREATE VIEW `v` (`k`) SECURITY NONE AS SELECT `db`.`t`.`k`\nFROM `db`.`t`",
			database: "db",
			want:     []string{"t"},
		},
		{
			name:     "view reads a view",
			stmt:     "CREATE VIEW `v` (`k`) SECURITY NONE AS SELECT `db`.`w`.`k`\nFROM `db`.`w`",
			database: "db",
			want:     []string{"w"},
		},
		{
			name:     "view without SECURITY reads a table",
			stmt:     "CREATE VIEW `v` (`k`) AS SELECT `db`.`t`.`k` FROM `db`.`t`",
			database: "db",
			want:     []string{"t"},
		},
		{
			name:     "another database is not the dump's object",
			stmt:     "CREATE VIEW `v` (`k`) SECURITY NONE AS SELECT `k`\nFROM `other`.`t`",
			database: "db",
			want:     nil,
		},
		{
			name:     "a CTE is not an object",
			stmt:     "CREATE VIEW `v` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT 1 AS `k`) SELECT `c`.`k`\nFROM `c`",
			database: "db",
			want:     nil,
		},
		{
			name:     "a CTE body reads a view",
			stmt:     "CREATE VIEW `v` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT `db`.`w`.`k`\nFROM `db`.`w`) SELECT `c`.`k`\nFROM `c`",
			database: "db",
			want:     []string{"w"},
		},
		{
			name:     "a set operation's operand reads a view",
			stmt:     "CREATE VIEW `v` (`k`) SECURITY NONE AS (SELECT `db`.`w`.`k`\nFROM `db`.`w`) UNION ALL (SELECT `db`.`w`.`k`\nFROM `db`.`w`)",
			database: "db",
			want:     []string{"w", "w"},
		},
		{
			name:     "a scalar subquery reads a view",
			stmt:     "CREATE VIEW `v` (`k`) SECURITY NONE AS SELECT (SELECT max(`db`.`w`.`k`)\nFROM `db`.`w`) AS `k`",
			database: "db",
			want:     []string{"w"},
		},
		{
			name:     "a FROM subquery reads a view",
			stmt:     "CREATE VIEW `v` (`k`) SECURITY NONE AS SELECT `x`.`k`\nFROM (SELECT `db`.`w`.`k`\nFROM `db`.`w`) `x`",
			database: "db",
			want:     []string{"w"},
		},
		{
			name:     "materialized view reads a view",
			stmt:     "CREATE MATERIALIZED VIEW `mv` (`k`, `s`)\nDISTRIBUTED BY HASH(`k`) BUCKETS 1 \nREFRESH MANUAL\nAS SELECT `w`.`k`, sum(`w`.`s`) AS `s`\nFROM `db`.`w`\nGROUP BY `w`.`k`",
			database: "db",
			want:     []string{"w"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := definitionReads(test.stmt, test.database)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("reads differ (-want +got):\n%s", diff)
			}
		})
	}
}

// TestOrderDefinitions holds definitions to a dependency order: a definition
// follows every definition in the set that it reads, and the order does not
// depend on the order the objects were collected in. A reference cycle ends in
// name order rather than dropping a definition.
func TestOrderDefinitions(t *testing.T) {
	objects := []*object{
		{name: "a_child", reads: []string{"z_parent"}},
		{name: "z_parent"},
		{name: "m_child", reads: []string{"m_parent"}},
		{name: "m_parent"},
		{name: "b_cycle", reads: []string{"c_cycle"}},
		{name: "c_cycle", reads: []string{"b_cycle"}},
	}
	names := make(map[string]bool, len(objects))
	for _, o := range objects {
		names[o.name] = true
	}
	// The cycle cannot be satisfied; it holds only that no definition is
	// dropped and that the order is stable.
	cycle := map[string]bool{"b_cycle": true, "c_cycle": true}

	order := objectNames(orderDefinitions(objects))
	if len(order) != len(objects) {
		t.Fatalf("ordered %d of %d definitions: %v", len(order), len(objects), order)
	}
	position := make(map[string]int, len(order))
	for i, name := range order {
		position[name] = i
	}
	for _, o := range objects {
		for _, read := range o.reads {
			if names[read] && !cycle[o.name] && !cycle[read] && position[read] > position[o.name] {
				t.Errorf("%s reads %s, but is ordered before it: %v", o.name, read, order)
			}
		}
	}

	reversed := make([]*object, 0, len(objects))
	for i := len(objects) - 1; i >= 0; i-- {
		reversed = append(reversed, objects[i])
	}
	if again := objectNames(orderDefinitions(reversed)); !slices.Equal(again, order) {
		t.Errorf("order depends on the collection order: %v, then %v", order, again)
	}
}

func objectNames(objects []*object) []string {
	names := make([]string, 0, len(objects))
	for _, o := range objects {
		names = append(names, o.name)
	}
	return names
}

// TestDatabaseDefinitionMissingStatement holds an object the metadata has no
// statement for to an error that names it, rather than to a script without it.
func TestDatabaseDefinitionMissingStatement(t *testing.T) {
	tests := []struct {
		schema *metadatapb.SchemaMetadata
		want   string
	}{
		{schema: &metadatapb.SchemaMetadata{Tables: []*metadatapb.TableMetadata{{Name: "t"}}}, want: `table "t"`},
		{schema: &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{{Name: "v"}}}, want: `view "v"`},
		{schema: &metadatapb.SchemaMetadata{MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "mv"}}}, want: `materialized view "mv"`},
		// An earlier release synced a view as its whole statement.
		{schema: &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{{Name: "v", Definition: "CREATE VIEW `v` AS SELECT 1"}}}, want: `view "v"`},
	}
	for _, test := range tests {
		script, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadatapb.SchemaMetadata{test.schema}})
		if err == nil || !strings.HasPrefix(err.Error(), test.want) {
			t.Errorf("DatabaseDefinition = %q, %v; want an error naming %s", script, err, test.want)
		}
	}
}
