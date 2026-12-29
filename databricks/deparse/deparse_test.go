package deparse

import (
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
)

func read(schema, table string) *metadatapb.DependencyColumn {
	return &metadatapb.DependencyColumn{Schema: schema, Table: table}
}

// TestDatabaseDefinition holds the order of a script: the catalog, its schemas,
// the tables of every schema, their foreign keys, and the views after what they
// read, whichever schema and kind those are.
func TestDatabaseDefinition(t *testing.T) {
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{
		{
			Name: "s",
			Tables: []*metadatapb.TableMetadata{
				{Name: "z", CreateOptions: "CREATE TABLE cat.s.z (id INT)"},
				{Name: "a", CreateOptions: "CREATE TABLE cat.s.a (\n  id INT,\n  CONSTRAINT `fk` FOREIGN KEY (`id`) REFERENCES `cat`.`s`.`z` (`id`))\nUSING delta"},
				{Name: "skipped", SkipDump: true},
			},
			ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "e", CreateOptions: "CREATE TABLE cat.s.e (id INT) LOCATION 's3://b/e'"}},
			Views: []*metadatapb.ViewMetadata{
				{Name: "a_view", Definition: "VIEW s.a_view", DependencyColumns: []*metadatapb.DependencyColumn{read("s", "a"), read("s", "b_mv")}},
			},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{
				{Name: "b_mv", Definition: "MATERIALIZED VIEW s.b_mv", DependencyColumns: []*metadatapb.DependencyColumn{read("DEFAULT", "Z_View")}},
			},
		},
		{Name: "information_schema", Views: []*metadatapb.ViewMetadata{{Name: "tables", Definition: "SELECT 1"}}},
		{Name: "empty`"},
		{Name: "default", Views: []*metadatapb.ViewMetadata{{Name: "z_view", Definition: "VIEW default.z_view"}}},
		{Name: "skipped", SkipDump: true},
	}})
	require.NoError(t, err)
	require.Equal(t, "CREATE CATALOG `cat`;\n"+
		"CREATE SCHEMA `cat`.`empty```;\n"+
		"CREATE SCHEMA `cat`.`s`;\n"+
		"--\n-- MANAGED TABLE structure for `cat`.`s`.`a`\n--\nCREATE TABLE cat.s.a (\n  id INT)\nUSING delta;\n"+
		"--\n-- EXTERNAL TABLE structure for `cat`.`s`.`e`\n--\nCREATE TABLE cat.s.e (id INT) LOCATION 's3://b/e';\n"+
		"--\n-- MANAGED TABLE structure for `cat`.`s`.`z`\n--\nCREATE TABLE cat.s.z (id INT);\n"+
		"--\n-- FOREIGN KEYS of `cat`.`s`.`a`\n--\nALTER TABLE `cat`.`s`.`a` ADD CONSTRAINT `fk` FOREIGN KEY (`id`) REFERENCES `cat`.`s`.`z` (`id`);\n"+
		"--\n-- VIEW structure for `cat`.`default`.`z_view`\n--\nVIEW default.z_view;\n"+
		"--\n-- MATERIALIZED VIEW structure for `cat`.`s`.`b_mv`\n--\nMATERIALIZED VIEW s.b_mv;\n"+
		"--\n-- VIEW structure for `cat`.`s`.`a_view`\n--\nVIEW s.a_view;\n", got)
}

func TestDatabaseDefinitionOfSystemCatalog(t *testing.T) {
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "system", Schemas: []*metadatapb.SchemaMetadata{
		{Name: "access", Tables: []*metadatapb.TableMetadata{{Name: "audit"}}},
	}})
	require.NoError(t, err)
	require.Empty(t, got)
}

// TestDatabaseDefinitionNeedsStatements holds that an object whose statement the
// sync did not store fails the script rather than going missing from it.
func TestDatabaseDefinitionNeedsStatements(t *testing.T) {
	for kind, schema := range map[string]*metadatapb.SchemaMetadata{
		"managed table":     {Name: "s", Tables: []*metadatapb.TableMetadata{{Name: "o"}}},
		"external table":    {Name: "s", ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "o"}}},
		"view":              {Name: "s", Views: []*metadatapb.ViewMetadata{{Name: "o"}}},
		"materialized view": {Name: "s", MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "o"}}},
	} {
		_, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{schema}})
		require.EqualError(t, err, kind+" `cat`.`s`.`o`: its statement is not in the metadata")
	}
}

func TestOrderViews(t *testing.T) {
	view := func(schema, name string, reads ...*metadatapb.DependencyColumn) *object {
		return &object{schema: schema, name: name, reads: reads}
	}
	for _, tc := range []struct {
		name  string
		views []*object
		want  []string
	}{
		{"names order what reads nothing here", []*object{view("s", "b", read("s", "table")), view("r", "z"), view("s", "a")}, []string{"r.z", "s.a", "s.b"}},
		{"a chain across schemas", []*object{view("a", "v", read("z", "t")), view("z", "t", read("b", "mid")), view("b", "mid", read("c", "base")), view("c", "base")}, []string{"c.base", "b.mid", "z.t", "a.v"}},
		{"a cycle loses no view", []*object{view("s", "one", read("s", "two")), view("s", "two", read("s", "one"))}, []string{"s.two", "s.one"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, o := range orderViews(tc.views) {
				got = append(got, key(o.schema, o.name))
			}
			require.Equal(t, tc.want, got)
		})
	}
}

func TestSplitForeignKeys(t *testing.T) {
	for _, tc := range []struct {
		name, stmt, create string
		foreignKeys        []string
	}{
		{
			name:        "between other constraints",
			stmt:        "CREATE TABLE c.s.t (\n  a DECIMAL(12,2) COMMENT 'x, FOREIGN KEY (',\n  b INT,\n  CONSTRAINT `f1` FOREIGN KEY (`a`, `b`) REFERENCES `c`.`s`.`u` (`a`, `b`),\n  CONSTRAINT `pk` PRIMARY KEY (`a`),\n  FOREIGN KEY (`b`) REFERENCES `c`.`s`.`w` (`b`))\nUSING delta\nTBLPROPERTIES (\n  'k' = 'v')",
			create:      "CREATE TABLE c.s.t (\n  a DECIMAL(12,2) COMMENT 'x, FOREIGN KEY (',\n  b INT,\n  CONSTRAINT `pk` PRIMARY KEY (`a`))\nUSING delta\nTBLPROPERTIES (\n  'k' = 'v')",
			foreignKeys: []string{"CONSTRAINT `f1` FOREIGN KEY (`a`, `b`) REFERENCES `c`.`s`.`u` (`a`, `b`)", "FOREIGN KEY (`b`) REFERENCES `c`.`s`.`w` (`b`)"},
		},
		{name: "a table without one", stmt: "CREATE TABLE t (constraint INT, foreign INT)", create: "CREATE TABLE t (constraint INT, foreign INT)"},
		{name: "a table without columns", stmt: "CREATE TABLE t USING delta TBLPROPERTIES ('a' = 'b')", create: "CREATE TABLE t USING delta TBLPROPERTIES ('a' = 'b')"},
		{name: "a view", stmt: "CREATE VIEW v (a, foreign) AS SELECT 1", create: "CREATE VIEW v (a, foreign) AS SELECT 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			create, foreignKeys := splitForeignKeys(tc.stmt)
			require.Equal(t, tc.create, create)
			require.Equal(t, tc.foreignKeys, foreignKeys)
		})
	}
}
