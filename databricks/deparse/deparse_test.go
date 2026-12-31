package deparse

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/databricks/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

func read(schema, table string) *metadatapb.DependencyColumn {
	return &metadatapb.DependencyColumn{Schema: schema, Table: table}
}

// typed returns columns whose names and types alternate in fields.
func typed(fields ...string) []*metadatapb.ColumnMetadata {
	var columns []*metadatapb.ColumnMetadata
	for i := 0; i < len(fields); i += 2 {
		columns = append(columns, &metadatapb.ColumnMetadata{
			Name: fields[i], Nullable: true, DeclaredType: fields[i+1],
		})
	}
	return columns
}

func table(name string, columns []*metadatapb.ColumnMetadata, foreignKeys ...*metadatapb.ForeignKeyMetadata) *metadatapb.TableMetadata {
	return &metadatapb.TableMetadata{
		Name: name, Columns: columns, ForeignKeys: foreignKeys, Clauses: []string{"USING DELTA"},
	}
}

func view(name, query string, reads ...*metadatapb.DependencyColumn) *metadatapb.ViewMetadata {
	return &metadatapb.ViewMetadata{Name: name, Definition: query, DependencyColumns: reads, Clauses: []string{"WITH SCHEMA BINDING"}}
}

// TestDatabaseDefinition holds the order of a script: the catalog, its schemas,
// the tables of every schema, their foreign keys, and the views after what they
// read, whichever schema and kind those are.
func TestDatabaseDefinition(t *testing.T) {
	skipped := table("skipped", nil)
	skipped.SkipDump = true
	keyed := table("a", typed("id", "INT"),
		&metadatapb.ForeignKeyMetadata{Name: "fk", Columns: []string{"id"}, ReferencedSchema: "s", ReferencedTable: "z", ReferencedColumns: []string{"id"}},
		&metadatapb.ForeignKeyMetadata{Columns: []string{"id"}, ReferencedDatabase: "other", ReferencedSchema: "s", ReferencedTable: "z", ReferencedColumns: []string{"id"}, Rely: true})
	keyed.Indexes = []*metadatapb.IndexMetadata{{Primary: true, Unique: true, Expressions: []string{"id", TimeSeriesKey("at-time")}, Rely: true}}
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{
		{
			Name: "s",
			Tables: []*metadatapb.TableMetadata{
				table("z", typed("id", "INT")),
				keyed,
				skipped,
			},
			ExternalTables: []*metadatapb.ExternalTableMetadata{
				{Name: "e", Columns: typed("id", "INT"), Location: "s3://b/e", PartitionBy: "PARTITIONED BY (`id`)", Clauses: []string{"USING PARQUET"}},
			},
			Views: []*metadatapb.ViewMetadata{view("a_view", "SELECT 1", read("s", "a"), read("s", "b_mv"))},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{
				{Name: "b_mv", Columns: typed("id", "INT"), Definition: "SELECT 2", DependencyColumns: []*metadatapb.DependencyColumn{read("DEFAULT", "Z_View")}},
			},
		},
		{Name: "information_schema", Views: []*metadatapb.ViewMetadata{{Name: "tables", Definition: "SELECT 1"}}},
		{Name: "empty`"},
		{Name: "default", Views: []*metadatapb.ViewMetadata{view("z_view", "SELECT 3")}},
		{Name: "skipped", SkipDump: true},
	}})
	require.NoError(t, err)
	require.Equal(t, "CREATE CATALOG `cat`;\n"+
		"CREATE SCHEMA `cat`.`empty```;\n"+
		"CREATE SCHEMA `cat`.`s`;\n"+
		"--\n-- MANAGED TABLE structure for `cat`.`s`.`a`\n--\nCREATE TABLE `cat`.`s`.`a` (\n  `id` INT,\n  PRIMARY KEY (`id`, `at-time` TIMESERIES) RELY)\nUSING DELTA;\n"+
		"--\n-- EXTERNAL TABLE structure for `cat`.`s`.`e`\n--\nCREATE TABLE `cat`.`s`.`e` (\n  `id` INT)\nUSING PARQUET\nPARTITIONED BY (`id`)\nLOCATION 's3://b/e';\n"+
		"--\n-- MANAGED TABLE structure for `cat`.`s`.`z`\n--\nCREATE TABLE `cat`.`s`.`z` (\n  `id` INT)\nUSING DELTA;\n"+
		"--\n-- FOREIGN KEYS of `cat`.`s`.`a`\n--\nALTER TABLE `cat`.`s`.`a` ADD CONSTRAINT `fk` FOREIGN KEY (`id`) REFERENCES `cat`.`s`.`z` (`id`);\n"+
		"ALTER TABLE `cat`.`s`.`a` ADD FOREIGN KEY (`id`) REFERENCES `other`.`s`.`z` (`id`) RELY;\n"+
		"--\n-- VIEW structure for `cat`.`default`.`z_view`\n--\nCREATE VIEW `cat`.`default`.`z_view`\nWITH SCHEMA BINDING\nAS SELECT 3;\n"+
		"--\n-- MATERIALIZED VIEW structure for `cat`.`s`.`b_mv`\n--\nCREATE MATERIALIZED VIEW `cat`.`s`.`b_mv` (\n  `id` INT)\nAS SELECT 2;\n"+
		"--\n-- VIEW structure for `cat`.`s`.`a_view`\n--\nCREATE VIEW `cat`.`s`.`a_view`\nWITH SCHEMA BINDING\nAS SELECT 1;\n", got)
}

// TestDatabaseDefinitionWritesEveryField renders each clause a sync reads.
func TestDatabaseDefinitionWritesEveryField(t *testing.T) {
	stream := &metadatapb.MaterializedViewMetadata{
		Name: "st", Comment: "it's", Definition: "SELECT id FROM STREAM t", Refresh: "TRIGGER ON UPDATE", Columns: typed("id", "BIGINT"),
		Kind: "STREAMING TABLE", Clauses: []string{"CLUSTER BY AUTO"}, Elements: []string{"CONSTRAINT `p q` EXPECT (id > 0)"},
	}
	table := table("t", []*metadatapb.ColumnMetadata{
		{Name: "g", Position: 3, Nullable: true, DeclaredType: "INT", Generation: &metadatapb.GenerationMetadata{Expression: "d + 1"}},
		{Name: "i", Position: 1, DeclaredType: "BIGINT", IsIdentity: true, IdentityGeneration: metadatapb.ColumnMetadata_BY_DEFAULT, IdentitySeed: -5, IdentityIncrement: 2},
		{Name: "d", Position: 2, Nullable: true, Default: "1", Comment: `a\'b`, DeclaredType: "INT", Clauses: []string{"MASK `cat`.`s`.`m` USING COLUMNS (`g`, 'k')"}},
	})
	table.Clauses = []string{
		"USING ICEBERG", "OPTIONS (\n  'o' = '1')", "DEFAULT COLLATION UTF8_LCASE", "WITH ROW FILTER `cat`.`s`.`f` ON (`i`)",
		"TBLPROPERTIES (\n  'a' = '1',\n  'b' = '2')",
	}
	table.SortingKeys = []string{"`s`.`x`"}
	refreshed := &metadatapb.MaterializedViewMetadata{
		Name: "mv", Columns: typed("a", "INT"), Definition: "SELECT 1 AS a", Refresh: "SCHEDULE EVERY 1 WEEKS", Clauses: []string{"REFRESH POLICY INCREMENTAL STRICT"},
	}
	metric := view("mt", "source: '$$'\n")
	metric.Clauses = []string{MetricView}
	bound := view("v", "SELECT 1 AS a")
	bound.Columns = []*metadatapb.ColumnMetadata{{Name: "a", Comment: "c"}}
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{{
		Name: "default", Tables: []*metadatapb.TableMetadata{table}, MaterializedViews: []*metadatapb.MaterializedViewMetadata{stream, refreshed},
		Views: []*metadatapb.ViewMetadata{metric, bound},
	}}})
	require.NoError(t, err)
	var statements []string
	for _, statement := range strings.Split(got, ";\n")[1:] {
		if _, statement, ok := strings.Cut(statement, "\n--\n"); ok {
			statements = append(statements, statement)
		}
	}
	require.Equal(t, []string{
		"CREATE TABLE `cat`.`default`.`t` (\n  `i` BIGINT NOT NULL GENERATED BY DEFAULT AS IDENTITY (START WITH -5 INCREMENT BY 2),\n" +
			"  `d` INT DEFAULT 1 COMMENT 'a\\\\\\'b' MASK `cat`.`s`.`m` USING COLUMNS (`g`, 'k'),\n  `g` INT GENERATED ALWAYS AS ( d + 1 ))\n" +
			"USING ICEBERG\nOPTIONS (\n  'o' = '1')\nDEFAULT COLLATION UTF8_LCASE\nWITH ROW FILTER `cat`.`s`.`f` ON (`i`)\n" +
			"CLUSTER BY (`s`.`x`)\nTBLPROPERTIES (\n  'a' = '1',\n  'b' = '2')",
		"CREATE VIEW `cat`.`default`.`mt`\nWITH METRICS\nLANGUAGE YAML\nAS $body$source: '$$'\n$body$",
		"CREATE MATERIALIZED VIEW `cat`.`default`.`mv` (\n  `a` INT)\nSCHEDULE EVERY 1 WEEKS\nREFRESH POLICY INCREMENTAL STRICT\nAS SELECT 1 AS a",
		"CREATE STREAMING TABLE `cat`.`default`.`st` (\n  `id` BIGINT,\n  CONSTRAINT `p q` EXPECT (id > 0))\nCOMMENT 'it\\'s'\nCLUSTER BY AUTO\n" +
			"TRIGGER ON UPDATE\nAS SELECT id FROM STREAM t",
		"CREATE VIEW `cat`.`default`.`v` (\n  `a` COMMENT 'c')\nWITH SCHEMA BINDING\nAS SELECT 1 AS a",
	}, statements)
	for _, statement := range statements {
		_, err := parser.Parse(statement)
		require.NoError(t, err, statement)
	}
}

// TestEvolvingView holds that a view that takes on its table's new columns names
// none, since the service refuses that one with a column list.
func TestEvolvingView(t *testing.T) {
	view := relation{
		create: "CREATE VIEW", clauses: []string{"WITH SCHEMA EVOLUTION"}, query: "SELECT * FROM t",
		columns: []*metadatapb.ColumnMetadata{{Name: "a"}, {Name: "b c", Comment: "it's"}},
	}
	got, err := viewStatement("v", view)
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW v\nWITH SCHEMA EVOLUTION\nAS SELECT * FROM t;\nCOMMENT ON COLUMN v.`b c` IS 'it\\'s'", got)
	view.clauses = []string{"WITH SCHEMA TYPE EVOLUTION"}
	got, err = viewStatement("v", view)
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW v (\n  `a`,\n  `b c` COMMENT 'it\\'s')\nWITH SCHEMA TYPE EVOLUTION\nAS SELECT * FROM t", got)
}

func TestDatabaseDefinitionOfSystemCatalog(t *testing.T) {
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "system", Schemas: []*metadatapb.SchemaMetadata{
		{Name: "access", Tables: []*metadatapb.TableMetadata{{Name: "audit"}}},
	}})
	require.NoError(t, err)
	require.Empty(t, got)
}

// TestDatabaseDefinitionRefusesWhatIsNotStated holds that an object the metadata
// does not state whole fails the script rather than going missing from it or
// being written as another. That is one the sync could not read, and any that an
// earlier omni synced, which kept a view's definition alone.
func TestDatabaseDefinitionRefusesWhatIsNotStated(t *testing.T) {
	const notStated = "its definition is not in the metadata, sync the catalog again"
	stated := []string{"USING DELTA"}
	for _, tc := range []struct {
		want   string
		schema *metadatapb.SchemaMetadata
	}{
		{"managed table `cat`.`s`.`o`: ", &metadatapb.SchemaMetadata{Tables: []*metadatapb.TableMetadata{{Name: "o", CreateOptions: "CREATE TABLE cat.s.o (id INT)"}}}},
		{"managed table `cat`.`s`.`o`: column `id`: ", &metadatapb.SchemaMetadata{Tables: []*metadatapb.TableMetadata{
			{Name: "o", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "INT"}}, Clauses: stated},
		}}},
		{"external table `cat`.`s`.`o`: ", &metadatapb.SchemaMetadata{ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "o"}}}},
		{"external table `cat`.`s`.`o`: ", &metadatapb.SchemaMetadata{ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "o", Clauses: stated}}}},
		{"view `cat`.`s`.`o`: ", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{{Name: "o", Definition: "SELECT 1"}}}},
		{"view `cat`.`s`.`o`: ", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{{Name: "o", Definition: "\nversion: 0.1\nsource: cat.s.t\n"}}}},
		{"view `cat`.`s`.`o`: ", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{{Name: "o", Clauses: stated}}}},
		{"materialized view `cat`.`s`.`o`: ", &metadatapb.SchemaMetadata{MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "o", Definition: "SELECT 1"}}}},
		{"materialized view `cat`.`s`.`o`: ", &metadatapb.SchemaMetadata{MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "o", Clauses: stated}}}},
	} {
		tc.schema.Name = "s"
		_, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{tc.schema}})
		require.EqualError(t, err, tc.want+notStated)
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
	masked := func(name, mask string) *metadatapb.TableMetadata {
		columns := typed("id", "INT")
		columns[0].Clauses = []string{"MASK `cat`.`default`.`" + mask + "`"}
		return table(name, columns)
	}
	function := func(name, body string) *metadatapb.FunctionMetadata {
		return &metadatapb.FunctionMetadata{Name: name, Definition: "CREATE FUNCTION `cat`.`default`.`" + name + "`(id INT) RETURN " + body}
	}
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{{
		Name: "default",
		Tables: []*metadatapb.TableMetadata{
			masked("a", "a"),
			masked("b", "c"),
			table("c", typed("id", "INT")),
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
	columns := typed("id", "INT")
	columns[0].Clauses = []string{"MASK `cat`.`default`.`mask`"}
	references := func(name string) *metadatapb.ForeignKeyMetadata {
		return &metadatapb.ForeignKeyMetadata{Columns: []string{"id"}, ReferencedSchema: "default", ReferencedTable: name, ReferencedColumns: []string{"id"}}
	}
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{{
		Name:   "default",
		Tables: []*metadatapb.TableMetadata{table("a", columns, references("b")), table("b", typed("id", "INT"), references("a"))},
		Functions: []*metadatapb.FunctionMetadata{
			{Name: "a_rows", Definition: "CREATE FUNCTION `cat`.`default`.`a_rows`() RETURNS TABLE (id INT) RETURN SELECT id FROM `cat`.`default`.`v`"},
			{Name: "mask", Definition: "CREATE FUNCTION `cat`.`default`.`mask`(id INT) RETURN (SELECT max(id) FROM CAT.default.B)"},
			{Name: "skipped", SkipDump: true},
		},
		Procedures: []*metadatapb.ProcedureMetadata{
			{Name: "p", Definition: "CREATE PROCEDURE `cat`.`default`.`p`() LANGUAGE SQL SQL SECURITY INVOKER AS BEGIN SELECT 1; END"},
			{Name: "skipped", SkipDump: true},
		},
		Views: []*metadatapb.ViewMetadata{view("v", "SELECT `cat`.`default`.`mask`(1) AS id")},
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

func TestDollarQuote(t *testing.T) {
	for body, want := range map[string]string{
		"return 1":              "$$",
		"return '$$'":           "$body$",
		"return 1 # $":          "$body$",
		"return 1 # $$ $body":   "$bodyy$",
		"return 1 # $$ $body$":  "$bodyy$",
		"# $$ $body$x $bodyy":   "$bodyyy$",
		"return 1 # $$ $bo":     "$body$",
		"return 1 # $body$ $ x": "$$",
	} {
		quote := DollarQuote(body)
		require.Equal(t, want, quote, body)
		_, err := parser.Parse("CREATE FUNCTION f() RETURNS INT LANGUAGE PYTHON AS " + quote + body + quote)
		require.NoError(t, err, body)
	}
}
