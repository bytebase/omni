package deparse

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestDefinitionReferences holds the references a definition names to the
// objects in its database, so a script's order is built from the parser's view
// of the server's statement rather than from its text, and the functions it
// calls to those a script has to create before the definition replays.
func TestDefinitionReferences(t *testing.T) {
	tests := []struct {
		name     string
		stmt     string
		database string
		want     []string
		wantCall []string
		wantBare []string
	}{
		{
			name:     "view reads a table",
			stmt:     "CREATE VIEW `v` (k) AS SELECT `internal`.`db`.`t`.`k` AS `k` FROM `internal`.`db`.`t`",
			database: "db",
			want:     []string{"t"},
		},
		{
			name:     "view reads a view",
			stmt:     "CREATE VIEW `v` (k) AS SELECT `internal`.`db`.`w`.`k` AS `k` FROM `internal`.`db`.`w`",
			database: "db",
			want:     []string{"w"},
		},
		{
			name:     "another database is not the dump's object",
			stmt:     "CREATE VIEW `v` (k) AS SELECT `k` FROM `other`.`t`",
			database: "db",
			want:     nil,
		},
		{
			name:     "another catalog with the same database name is not the dump's object",
			stmt:     "CREATE VIEW `v` (k) AS SELECT `k` FROM `external`.`db`.`t`",
			database: "db",
			want:     nil,
		},
		{
			name:     "a CTE is not an object",
			stmt:     "CREATE VIEW `v` (k) AS WITH `w` AS (SELECT 1 AS k) SELECT k FROM w",
			database: "db",
			want:     nil,
		},
		{
			name:     "a CTE body reads a view",
			stmt:     "CREATE VIEW `v` (k) AS WITH `c` AS (SELECT `internal`.`db`.`w`.`k` AS `k` FROM `internal`.`db`.`w`) SELECT `c`.`k` AS `k` FROM c",
			database: "db",
			want:     []string{"w"},
		},
		{
			name:     "a set operation's operand reads a view",
			stmt:     "CREATE VIEW `v` (k) AS SELECT `internal`.`db`.`w`.`k` AS `k` FROM `internal`.`db`.`w` UNION ALL SELECT `internal`.`db`.`w`.`k` AS `k` FROM `internal`.`db`.`w`",
			database: "db",
			want:     []string{"w", "w"},
		},
		{
			name:     "a subquery reads a view",
			stmt:     "CREATE VIEW `v` (k) AS SELECT (SELECT max(`internal`.`db`.`w`.`k`) FROM `internal`.`db`.`w`) AS `k`",
			database: "db",
			want:     []string{"w"},
			wantBare: []string{"max"},
		},
		{
			name:     "materialized view reads a table",
			stmt:     "CREATE MATERIALIZED VIEW mv (k) BUILD DEFERRED REFRESH COMPLETE ON MANUAL DISTRIBUTED BY HASH(k) BUCKETS 1 AS SELECT `internal`.`db`.`t`.`k` AS `k` FROM `internal`.`db`.`t`",
			database: "db",
			want:     []string{"t"},
		},
		{
			name:     "a database function's call is qualified with its database",
			stmt:     "CREATE VIEW `v` (k) AS SELECT `db`.`alias_abs`(`internal`.`db`.`t`.`k`) AS `k` FROM `internal`.`db`.`t`",
			database: "db",
			want:     []string{"t"},
			wantCall: []string{"alias_abs"},
		},
		{
			name:     "a database function's call is qualified with its catalog and database",
			stmt:     "CREATE VIEW `v` (k) AS SELECT `internal`.`db`.`alias_abs`(`internal`.`db`.`t`.`k`) AS `k` FROM `internal`.`db`.`t`",
			database: "db",
			want:     []string{"t"},
			wantCall: []string{"alias_abs"},
		},
		{
			name:     "a built-in call is bare and is not a routine",
			stmt:     "CREATE VIEW `v` (k) AS SELECT abs(`internal`.`db`.`t`.`k`) AS `k` FROM `internal`.`db`.`t`",
			database: "db",
			want:     []string{"t"},
			wantBare: []string{"abs"},
		},
		{
			name:     "another database's function is not the dump's",
			stmt:     "CREATE VIEW `v` (k) AS SELECT `other`.`alias_abs`(`internal`.`db`.`t`.`k`) AS `k` FROM `internal`.`db`.`t`",
			database: "db",
			want:     []string{"t"},
		},
		{
			name:     "an alias function's body states a call as it was written",
			stmt:     "CREATE ALIAS FUNCTION f(int) WITH PARAMETER(a) AS g((`a` - 1), 'c:\\')",
			database: "db",
			wantBare: []string{"g"},
		},
		{
			name:     "a function that is not an alias calls nothing",
			stmt:     `CREATE FUNCTION f(int) RETURNS int PROPERTIES ("file"="file:///f.jar", "symbol"="S", "type"="JAVA_UDF")`,
			database: "db",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := DefinitionReferences(test.stmt, test.database)
			if err != nil {
				t.Fatal(err)
			}
			want := &References{Relations: test.want, Functions: test.wantCall, UnqualifiedFunctions: test.wantBare}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("references differ (-want +got):\n%s", diff)
			}
		})
	}
}

// TestOrderDefinitions holds definitions to a dependency order: a
// definition follows every definition in the set that it reads, and the order
// does not depend on the order the objects were collected in. A reference cycle
// ends in name order rather than dropping a definition.
func TestOrderDefinitions(t *testing.T) {
	objects := []*object{
		{kind: kindView, name: "a_child", reads: []string{"z_parent"}},
		{kind: kindView, name: "z_parent"},
		{kind: kindMaterializedView, name: "m_child", reads: []string{"m_parent"}},
		{kind: kindMaterializedView, name: "m_parent"},
		{kind: kindView, name: "b_cycle", reads: []string{"c_cycle"}},
		{kind: kindView, name: "c_cycle", reads: []string{"b_cycle"}},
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

func TestGlobalFunctionIfNotExists(t *testing.T) {
	tests := []struct{ stmt, want string }{
		{
			stmt: "CREATE GLOBAL ALIAS FUNCTION gf(int) WITH PARAMETER(x) AS abs(`x`)",
			want: "CREATE GLOBAL ALIAS FUNCTION IF NOT EXISTS gf(int) WITH PARAMETER(x) AS abs(`x`)",
		},
		{
			stmt: `CREATE GLOBAL AGGREGATE FUNCTION ga(int) RETURNS bigint PROPERTIES ("file"="file:///f.jar", "symbol"="S", "type"="JAVA_UDF")`,
			want: `CREATE GLOBAL AGGREGATE FUNCTION IF NOT EXISTS ga(int) RETURNS bigint PROPERTIES ("file"="file:///f.jar", "symbol"="S", "type"="JAVA_UDF")`,
		},
		{
			stmt: "CREATE GLOBAL ALIAS FUNCTION IF NOT EXISTS gf(int) WITH PARAMETER(x) AS abs(`x`)",
			want: "CREATE GLOBAL ALIAS FUNCTION IF NOT EXISTS gf(int) WITH PARAMETER(x) AS abs(`x`)",
		},
	}
	for _, test := range tests {
		got, err := globalFunctionIfNotExists(test.stmt)
		if err != nil || got != test.want {
			t.Errorf("globalFunctionIfNotExists(%q) = %q, %v; want %q", test.stmt, got, err, test.want)
		}
	}
	if got, err := globalFunctionIfNotExists("CREATE ALIAS FUNCTION f(int) WITH PARAMETER(x) AS abs(`x`)"); err == nil {
		t.Errorf("globalFunctionIfNotExists of a database function = %q, want an error", got)
	}
}

// TestDatabaseDefinitionMissingStatement holds an object the metadata has no
// statement for to an error that names it, rather than to a script without it.
// TestOldSyncedSyncMaterializedView holds a synchronous materialized view whose
// query an older sync stored alone to the statement of its clauses.
func TestOldSyncedSyncMaterializedView(t *testing.T) {
	const want = "CREATE MATERIALIZED VIEW `mv` AS SELECT k FROM t"
	for _, index := range []*metadatapb.IndexMetadata{
		{Name: "mv", Clauses: []string{"AS SELECT k FROM t"}},
		{Name: "mv", Definition: "SELECT k FROM t"},
	} {
		if got := syncMaterializedViewStatement(index); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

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
		{schema: &metadatapb.SchemaMetadata{Functions: []*metadatapb.FunctionMetadata{{Name: "f", Signature: "f(int)"}}}, want: `function "f(int)"`},
		{schema: &metadatapb.SchemaMetadata{Procedures: []*metadatapb.ProcedureMetadata{{Name: "P"}}}, want: `procedure "P"`},
	}
	for _, test := range tests {
		script, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadatapb.SchemaMetadata{test.schema}})
		if err == nil || !strings.HasPrefix(err.Error(), test.want) {
			t.Errorf("DatabaseDefinition = %q, %v; want an error naming %s", script, err, test.want)
		}
	}
}
