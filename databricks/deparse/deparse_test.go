package deparse

import (
	"strings"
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

// TestDatabaseDefinitionNamesTheRoutinesItLeavesOut holds that one routine whose
// body the account may not read does not cost the whole dump.
func TestDatabaseDefinitionNamesTheRoutinesItLeavesOut(t *testing.T) {
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{{
		Name: "default", Functions: []*metadatapb.FunctionMetadata{{Name: "f"}}, Procedures: []*metadatapb.ProcedureMetadata{{Name: "p"}},
	}}})
	require.NoError(t, err)
	require.Equal(t, "CREATE CATALOG `cat`;\n"+
		"-- FUNCTION `cat`.`default`.`f` is left out: its statement is not in the metadata\n"+
		"-- PROCEDURE `cat`.`default`.`p` is left out: its statement is not in the metadata\n", got)
}

func TestOrderObjects(t *testing.T) {
	view := func(name string, reads ...string) *object {
		schema, name, _ := strings.Cut(name, ".")
		o := &object{schema: schema, name: name}
		for _, read := range reads {
			o.reads = append(o.reads, reference{key: read})
		}
		return o
	}
	for _, tc := range []struct {
		name    string
		objects []*object
		want    []string
	}{
		{"what reads nothing here keeps its place", []*object{view("s.b", "s.table"), view("r.z"), view("s.a")}, []string{"s.b", "r.z", "s.a"}},
		{"a chain across schemas", []*object{view("a.v", "z.t"), view("z.t", "b.mid"), view("b.mid", "c.base"), view("c.base")}, []string{"c.base", "b.mid", "z.t", "a.v"}},
		{"a cycle loses no view", []*object{view("s.one", "s.two"), view("s.two", "s.one")}, []string{"s.two", "s.one"}},
		{"one name for two kinds", []*object{view("s.a", "s.c"), view("s.c"), view("s.c")}, []string{"s.c", "s.c", "s.a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, o := range orderObjects(tc.objects) {
				got = append(got, key(o.schema, o.name))
			}
			require.Equal(t, tc.want, got)
		})
	}
}

// TestDatabaseDefinitionOfSharedNames holds that a routine and a table of one
// name are told apart, whichever needs the other.
func TestDatabaseDefinitionOfSharedNames(t *testing.T) {
	table := func(name, column string) *metadatapb.TableMetadata {
		return &metadatapb.TableMetadata{Name: name, CreateOptions: "CREATE TABLE `cat`.`default`.`" + name + "` (`id` INT" + column + ")"}
	}
	function := func(name, body string) *metadatapb.FunctionMetadata {
		return &metadatapb.FunctionMetadata{Name: name, Definition: "CREATE FUNCTION `cat`.`default`.`" + name + "`(id INT) RETURN " + body}
	}
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{{
		Name: "default",
		Tables: []*metadatapb.TableMetadata{
			table("a", " MASK `cat`.`default`.`a`"),
			table("b", " MASK `cat`.`default`.`c`"),
			table("c", ""),
		},
		Functions: []*metadatapb.FunctionMetadata{
			function("a", "id"),
			function("b", "(SELECT max(id) FROM `cat`.`default`.`b`)"),
			function("c", "(SELECT max(id) FROM `cat`.`default`.`c`)"),
		},
		Procedures: []*metadatapb.ProcedureMetadata{
			{Name: "p", Definition: "CREATE PROCEDURE `cat`.`default`.`p`() AS BEGIN INSERT INTO `cat`.`default`.`z` (id) SELECT 1; END"},
			{Name: "z", Definition: "CREATE PROCEDURE `cat`.`default`.`z`() AS BEGIN CALL `cat`.`default`.`p`(); END"},
		},
	}}})
	require.NoError(t, err)
	var order []string
	for line := range strings.Lines(got) {
		if kind, name, ok := strings.Cut(line, " structure for `cat`.`default`."); ok {
			order = append(order, strings.TrimPrefix(kind, "-- ")+" "+strings.TrimSpace(name))
		}
	}
	require.Equal(t, []string{
		"FUNCTION `a`", "MANAGED TABLE `a`", "MANAGED TABLE `c`", "FUNCTION `c`", "MANAGED TABLE `b`", "FUNCTION `b`",
		"PROCEDURE `p`", "PROCEDURE `z`",
	}, order)
}

// TestDatabaseDefinitionOfRoutines holds that a routine is written before what
// calls it and after what it reads, and that foreign keys, which can form a
// cycle, have no part in that.
func TestDatabaseDefinitionOfRoutines(t *testing.T) {
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{{
		Name: "default",
		Tables: []*metadatapb.TableMetadata{
			{Name: "a", CreateOptions: "CREATE TABLE `cat`.`default`.`a` (`id` INT MASK `cat`.`default`.`mask`, FOREIGN KEY (`id`) REFERENCES `cat`.`default`.`b` (`id`))"},
			{Name: "b", CreateOptions: "CREATE TABLE `cat`.`default`.`b` (`id` INT, FOREIGN KEY (`id`) REFERENCES `cat`.`default`.`a` (`id`))"},
		},
		Functions: []*metadatapb.FunctionMetadata{
			{Name: "a_rows", Definition: "CREATE FUNCTION `cat`.`default`.`a_rows`() RETURNS TABLE (id INT) RETURN SELECT id FROM `cat`.`default`.`v`"},
			{Name: "mask", Definition: "CREATE FUNCTION `cat`.`default`.`mask`(id INT) RETURN (SELECT max(id) FROM CAT.default.B)"},
			{Name: "skipped", SkipDump: true},
		},
		Procedures: []*metadatapb.ProcedureMetadata{
			{Name: "p", Definition: "CREATE PROCEDURE `cat`.`default`.`p`() LANGUAGE SQL SQL SECURITY INVOKER AS BEGIN SELECT 1; END"},
			{Name: "skipped", SkipDump: true},
		},
		Views: []*metadatapb.ViewMetadata{{Name: "v", Definition: "CREATE VIEW `cat`.`default`.`v` AS SELECT `cat`.`default`.`mask`(1) AS id"}},
	}}})
	require.NoError(t, err)
	var order []string
	for line := range strings.Lines(got) {
		if kind, name, ok := strings.Cut(line, " structure for `cat`.`default`."); ok {
			order = append(order, strings.TrimPrefix(kind, "-- ")+" "+strings.TrimSpace(name))
		} else if strings.HasPrefix(line, "ALTER TABLE") {
			order = append(order, strings.TrimSpace(line))
		}
	}
	require.Equal(t, []string{
		"MANAGED TABLE `b`", "FUNCTION `mask`", "MANAGED TABLE `a`",
		"ALTER TABLE `cat`.`default`.`b` ADD FOREIGN KEY (`id`) REFERENCES `cat`.`default`.`a` (`id`);",
		"ALTER TABLE `cat`.`default`.`a` ADD FOREIGN KEY (`id`) REFERENCES `cat`.`default`.`b` (`id`);",
		"VIEW `v`", "FUNCTION `a_rows`", "PROCEDURE `p`",
	}, order)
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
	} {
		t.Run(tc.name, func(t *testing.T) {
			create, foreignKeys := splitForeignKeys(tc.stmt)
			require.Equal(t, tc.create, create)
			require.Equal(t, tc.foreignKeys, foreignKeys)
		})
	}
}
