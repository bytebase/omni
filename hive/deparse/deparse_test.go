package deparse

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
)

func database(schema *metadatapb.SchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	return &metadatapb.DatabaseSchemaMetadata{Name: "DB", Schemas: []*metadatapb.SchemaMetadata{schema}}
}

// TestDatabaseDefinition holds the order of a script: tables by name whichever
// list they are in, each with its partitions before its constraints, then the
// foreign keys, the views after what they read, and the materialized views.
func TestDatabaseDefinition(t *testing.T) {
	read := func(schema, table string) *metadatapb.DependencyColumn {
		return &metadatapb.DependencyColumn{Schema: schema, Table: table}
	}
	columns := func(names ...string) []*metadatapb.ColumnMetadata {
		var columns []*metadatapb.ColumnMetadata
		for _, name := range names {
			columns = append(columns, &metadatapb.ColumnMetadata{Name: name, Type: "int"})
		}
		return columns
	}
	hive, layout := &metadatapb.HiveTableMetadata{}, &metadatapb.TableLayoutMetadata{}
	partition := &metadatapb.TablePartitionMetadata{Name: "dt=1", Hive: &metadatapb.HivePartitionMetadata{Location: "l"}}
	got, err := DatabaseDefinition(database(&metadatapb.SchemaMetadata{
		Tables: []*metadatapb.TableMetadata{{
			Name: "m", Columns: columns("id"),
			Hive:       hive,
			Indexes:    []*metadatapb.IndexMetadata{{Name: "pk", Primary: true, Unique: true, Expressions: []string{"id"}, Rely: true}},
			Partitions: []*metadatapb.TablePartitionMetadata{partition, {Name: "dt=__HIVE_DEFAULT_PARTITION__"}},
		}},
		ExternalTables: []*metadatapb.ExternalTableMetadata{
			{Name: "z", Columns: columns("id"), Hive: hive},
			{Name: "a", Columns: columns("id"), Hive: hive, ForeignKeys: []*metadatapb.ForeignKeyMetadata{
				{Name: "fk", Columns: []string{"id"}, ReferencedTable: "m", ReferencedColumns: []string{"id"}, Rely: true},
				{Name: "fk_other", Columns: []string{"id"}, ReferencedDatabase: "other", ReferencedTable: "m", ReferencedColumns: []string{"id"}},
			}},
			{Name: "skipped", SkipDump: true},
		},
		Views: []*metadatapb.ViewMetadata{
			// It reads a view of another database named like one here.
			{Name: "a_view", Definition: "SELECT 1", Layout: layout, DependencyColumns: []*metadatapb.DependencyColumn{read("db", "m"), read("other", "z_view"), read("db", "b_view")}},
			{Name: "b_view", Definition: "SELECT 2", Layout: layout},
			{Name: "z_view", Definition: "SELECT 3", Layout: layout},
		},
		MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "a_mv", Definition: "SELECT 4", Hive: hive}},
	}))
	require.NoError(t, err)
	require.Equal(t, "CREATE EXTERNAL TABLE `db`.`a` (\n  `id` int);\n\n"+
		"CREATE TABLE `db`.`m` (\n  `id` int);\n\n"+
		"ALTER TABLE `db`.`m` SET TBLPROPERTIES('EXTERNAL'='FALSE');\n\n"+
		"ALTER TABLE `db`.`m` ADD PARTITION (`dt`='1') LOCATION 'l';\n\n"+
		"ALTER TABLE `db`.`m` ADD CONSTRAINT `pk` PRIMARY KEY (`id`) DISABLE NOVALIDATE RELY;\n\n"+
		"CREATE EXTERNAL TABLE `db`.`z` (\n  `id` int);\n\n"+
		"ALTER TABLE `db`.`a` ADD CONSTRAINT `fk` FOREIGN KEY (`id`) REFERENCES `db`.`m`(`id`) DISABLE NOVALIDATE RELY;\n\n"+
		"ALTER TABLE `db`.`a` ADD CONSTRAINT `fk_other` FOREIGN KEY (`id`) REFERENCES `other`.`m`(`id`) DISABLE NOVALIDATE NORELY;\n\n"+
		"CREATE VIEW `db`.`b_view` AS SELECT 2;\n\n"+
		"CREATE VIEW `db`.`z_view` AS SELECT 3;\n\n"+
		"CREATE VIEW `db`.`a_view` AS SELECT 1;\n\n"+
		"CREATE MATERIALIZED VIEW `db`.`a_mv` DISABLE REWRITE\nAS SELECT 4;\n\n",
		regexp.MustCompile(`(?m)^--.*\n`).ReplaceAllString(got, ""))
}

// TestDatabaseDefinitionNotStated holds an object whose metadata does not state
// its definition to an error that names it, rather than to a script without it.
// An earlier release synced each as the whole statement.
func TestDatabaseDefinitionNotStated(t *testing.T) {
	for want, schema := range map[string]*metadatapb.SchemaMetadata{
		`table "t"`:              {Tables: []*metadatapb.TableMetadata{{Name: "t", CreateOptions: "CREATE TABLE t"}}},
		`table "e"`:              {ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "e", CreateOptions: "CREATE EXTERNAL TABLE e"}}},
		`view "v"`:               {Views: []*metadatapb.ViewMetadata{{Name: "v", Definition: "CREATE VIEW v"}}},
		`materialized view "mv"`: {MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "mv", Definition: "CREATE MATERIALIZED VIEW mv"}}},
		`partition "dt=1" of table "t"`: {Tables: []*metadatapb.TableMetadata{{
			Name: "t", Hive: &metadatapb.HiveTableMetadata{}, Partitions: []*metadatapb.TablePartitionMetadata{{Name: "dt=1"}},
		}}},
	} {
		_, err := DatabaseDefinition(database(schema))
		require.EqualError(t, err, want+": the metadata does not state how Hive defines it")
	}
}

// TestOrderViewsKeepsACycle holds a cycle, which no server states, to an order
// that writes every view.
func TestOrderViewsKeepsACycle(t *testing.T) {
	var names []string
	for _, o := range orderViews([]*object{{name: "b", reads: []string{"a"}}, {name: "a", reads: []string{"b"}}, {name: "c", reads: []string{"c", "a"}}}) {
		names = append(names, o.name)
	}
	require.Equal(t, []string{"a", "b", "c"}, names)
}
