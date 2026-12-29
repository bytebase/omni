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
	got, err := DatabaseDefinition(database(&metadatapb.SchemaMetadata{
		Tables: []*metadatapb.TableMetadata{{
			Name:          "m",
			CreateOptions: "CREATE TABLE m\nALTER TABLE m ADD CONSTRAINT pk PRIMARY KEY (id)",
			Partitions:    []*metadatapb.TablePartitionMetadata{{Name: "dt=1", Definition: "ADD 1"}, {Name: "dt=__HIVE_DEFAULT_PARTITION__"}},
		}},
		ExternalTables: []*metadatapb.ExternalTableMetadata{
			{Name: "z", CreateOptions: "CREATE EXTERNAL TABLE z", Partitions: []*metadatapb.TablePartitionMetadata{{Name: "dt=2", Definition: "ADD 2"}}},
			{Name: "a", CreateOptions: "CREATE EXTERNAL TABLE a\nALTER TABLE a ADD CONSTRAINT fk FOREIGN KEY (id) REFERENCES m(id)"},
			{Name: "skipped", SkipDump: true},
		},
		Views: []*metadatapb.ViewMetadata{
			// It reads a view of another database named like one here.
			{Name: "a_view", Definition: "VIEW a_view", DependencyColumns: []*metadatapb.DependencyColumn{read("db", "m"), read("other", "z_view"), read("db", "b_view")}},
			{Name: "b_view", Definition: "VIEW b_view"},
			{Name: "z_view", Definition: "VIEW z_view"},
		},
		MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "a_mv", Definition: "MATERIALIZED VIEW a_mv"}},
	}))
	require.NoError(t, err)
	require.Equal(t, `CREATE EXTERNAL TABLE a;

CREATE TABLE m;

ALTER TABLE `+"`db`.`m`"+` SET TBLPROPERTIES('EXTERNAL'='FALSE');

ADD 1;

ALTER TABLE m ADD CONSTRAINT pk PRIMARY KEY (id);

CREATE EXTERNAL TABLE z;

ADD 2;

ALTER TABLE a ADD CONSTRAINT fk FOREIGN KEY (id) REFERENCES m(id);

VIEW b_view;

VIEW z_view;

VIEW a_view;

MATERIALIZED VIEW a_mv;

`, regexp.MustCompile(`(?m)^--.*\n`).ReplaceAllString(got, ""))
}

// TestDatabaseDefinitionMissingStatement holds an object the metadata has no
// statement for to an error that names it, rather than to a script without it.
func TestDatabaseDefinitionMissingStatement(t *testing.T) {
	for want, schema := range map[string]*metadatapb.SchemaMetadata{
		`table "t"`:              {Tables: []*metadatapb.TableMetadata{{Name: "t"}}},
		`table "e"`:              {ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "e"}}},
		`view "v"`:               {Views: []*metadatapb.ViewMetadata{{Name: "v"}}},
		`materialized view "mv"`: {MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "mv"}}},
		`partition "dt=1" of table "t"`: {Tables: []*metadatapb.TableMetadata{{
			Name: "t", CreateOptions: "CREATE TABLE t", Partitions: []*metadatapb.TablePartitionMetadata{{Name: "dt=1"}},
		}}},
	} {
		_, err := DatabaseDefinition(database(schema))
		require.EqualError(t, err, want+": its statement is not in the metadata")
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
