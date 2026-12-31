package deparse

import (
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestQuoteType holds the names of a struct's fields, which Hive describes
// without quotes, and the commas and types that are not a field's.
func TestQuoteType(t *testing.T) {
	for stated, want := range map[string]string{
		"decimal(10,2)":                                    "decimal(10,2)",
		"map<string,int>":                                  "map<string,int>",
		"struct<date:string,a b:int>":                      "struct<`date`:string,`a b`:int>",
		"uniontype<int,struct<a:int>>":                     "uniontype<int,struct<`a`:int>>",
		"struct<m:map<string,int>,n:int>":                  "struct<`m`:map<string,int>,`n`:int>",
		"array<struct<a:decimal(10,2),b`c:struct<d:int>>>": "array<struct<`a`:decimal(10,2),`b``c`:struct<`d`:int>>>",
		"struct<a:int":                                     "struct<`a`:int",
	} {
		require.Equal(t, want, quoteType(stated), stated)
	}
}

// TestTableStatementsConstraints holds where a constraint goes: the first of a
// column in its definition, any other after the table, and a constraint Hive
// enforces in a statement that is not CREATE EXTERNAL TABLE.
func TestTableStatementsConstraints(t *testing.T) {
	table := func(clauses []string, checks ...*metadatapb.CheckConstraintMetadata) *metadatapb.ExternalTableMetadata {
		return &metadatapb.ExternalTableMetadata{
			Name:             "t",
			Columns:          []*metadatapb.ColumnMetadata{{Name: "a", Type: "int", Comment: "c", Clauses: clauses}, {Name: "b", Type: "int"}},
			CheckConstraints: checks,
			Hive:             &metadatapb.HiveTableMetadata{},
			Layout:           &metadatapb.TableLayoutMetadata{Properties: map[string]string{"TRANSLATED_TO_EXTERNAL": "TRUE"}},
		}
	}

	create, local, _, err := tableStatements("db", table(
		[]string{"CONSTRAINT `nn` NOT NULL ENABLE NOVALIDATE RELY", "CONSTRAINT `df` DEFAULT 1 DISABLE NOVALIDATE RELY"},
		&metadatapb.CheckConstraintMetadata{Name: "ck", Expression: "1", NotEnforced: true, Rely: true},
	), true)
	require.NoError(t, err)
	require.Equal(t, "CREATE TABLE `db`.`t` (\n  `a` int CONSTRAINT `nn` NOT NULL ENABLE NOVALIDATE RELY COMMENT 'c',\n  `b` int)\nTBLPROPERTIES ('TRANSLATED_TO_EXTERNAL'='TRUE')", create)
	require.Equal(t, []string{
		"ALTER TABLE `db`.`t` CHANGE COLUMN `a` `a` int CONSTRAINT `df` DEFAULT 1 DISABLE NOVALIDATE RELY COMMENT 'c'",
		"ALTER TABLE `db`.`t` ADD CONSTRAINT `ck` CHECK (1) DISABLE NOVALIDATE RELY",
	}, local)

	create, _, _, err = tableStatements("db", table([]string{"CONSTRAINT `nn` NOT NULL DISABLE NOVALIDATE RELY"}), true)
	require.NoError(t, err)
	require.Contains(t, create, "CREATE EXTERNAL TABLE")

	create, _, _, err = tableStatements("db", table(nil, &metadatapb.CheckConstraintMetadata{Name: "ck", Expression: "1"}), true)
	require.NoError(t, err)
	require.Contains(t, create, "CREATE TABLE")
}

// TestTableStatementsLayout holds the clauses a table's layout states: a
// partition column is declared in the clause and not among the columns, and an
// Iceberg table's partitions are of columns the table declares.
func TestTableStatementsLayout(t *testing.T) {
	table := &metadatapb.TableMetadata{
		Name: "t", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "a", Type: "int"}, {Name: "b`c", Type: "int"}},
		Hive: &metadatapb.HiveTableMetadata{}, SortingKeys: []string{"`id` DESC", "`x` ASC"}, Location: "l",
		Layout: &metadatapb.TableLayoutMetadata{
			PartitionBy:  "`a`, `b``c`",
			Distribution: &metadatapb.DistributionMetadata{Type: "HASH", Columns: []string{"id"}, Buckets: 4},
		},
	}
	const storage = "\nCLUSTERED BY (`id`) SORTED BY (`id` DESC, `x` ASC) INTO 4 BUCKETS\nLOCATION 'l'"
	create, _, _, err := tableStatements("db", table, false)
	require.NoError(t, err)
	require.Equal(t, "CREATE TABLE `db`.`t` (\n  `id` int)\nPARTITIONED BY (\n  `a` int,\n  `b``c` int)"+storage, create)

	table.Layout.PartitionBy = "SPEC (BUCKET(4, `id`))"
	create, _, _, err = tableStatements("db", table, false)
	require.NoError(t, err)
	require.Equal(t, "CREATE TABLE `db`.`t` (\n  `id` int,\n  `a` int,\n  `b``c` int)\nPARTITIONED BY SPEC (BUCKET(4, `id`))"+storage, create)

	table.Layout.PartitionBy = "`a`"
	_, _, _, err = tableStatements("db", table, false)
	require.EqualError(t, err, "its partition columns `a` are not the last of its columns")
}

// TestPartitionStatements holds the statements a partition needs beside the one
// that adds it: none when it reads its files as the table does, an ALTER for a
// file format or a SerDe property of its own, and an error for a layout ADD
// PARTITION does not carry.
func TestPartitionStatements(t *testing.T) {
	const added = "ALTER TABLE `db`.`t` ADD PARTITION (`dt`='1') LOCATION 'l'"
	for _, test := range []struct {
		name    string
		hive    *metadatapb.HivePartitionMetadata
		want    []string
		wantErr string
	}{
		{name: "the table's own storage", hive: &metadatapb.HivePartitionMetadata{Location: "l"}, want: []string{added}},
		{
			name: "a file format",
			hive: &metadatapb.HivePartitionMetadata{Location: "l", Serde: "OrcSerDe", InputFormat: "OrcIn", OutputFormat: "OrcOut"},
			want: []string{added, "ALTER TABLE `db`.`t` PARTITION (`dt`='1') SET FILEFORMAT INPUTFORMAT 'OrcIn' OUTPUTFORMAT 'OrcOut' SERDE 'OrcSerDe'"},
		},
		{
			name: "SerDe properties",
			hive: &metadatapb.HivePartitionMetadata{
				Location: "l", UnsetSerdeProperties: []string{"serialization.format"},
				SerdeProperties: map[string]string{"escape.delim": `\`, "field.delim": "\x01"},
			},
			want: []string{
				added, "ALTER TABLE `db`.`t` PARTITION (`dt`='1') UNSET SERDEPROPERTIES ('serialization.format')",
				"ALTER TABLE `db`.`t` PARTITION (`dt`='1') SET SERDEPROPERTIES ('escape.delim'='\\\\', 'field.delim'='\\u0001')",
			},
		},
		{
			name:    "a layout",
			hive:    &metadatapb.HivePartitionMetadata{Location: "l", OwnLayout: "Num Buckets 8"},
			wantErr: "it states its own Num Buckets 8, which ADD PARTITION does not carry",
		},
		{
			name:    "a file format without its classes",
			hive:    &metadatapb.HivePartitionMetadata{Location: "l", Serde: "OrcSerDe"},
			wantErr: "its file format is incomplete",
		},
	} {
		got, err := partitionStatements("db", "t", &metadatapb.TablePartitionMetadata{Name: "dt=1", Hive: test.hive})
		if test.wantErr != "" {
			require.EqualError(t, err, test.wantErr, test.name)
			continue
		}
		require.NoError(t, err, test.name)
		require.Equal(t, test.want, got, test.name)
	}
}

// TestViewStatement holds a view's clauses. Hive states the names a column list
// gave as a projection over the query, which a list of comments takes the place
// of.
func TestViewStatement(t *testing.T) {
	const query = "SELECT `id` AS `id`, `dt` AS `label` FROM (SELECT `t`.`id`, `t`.`dt` FROM `db`.`t`) `v`"
	view := &metadatapb.ViewMetadata{
		Name: "v", Definition: query, Layout: &metadatapb.TableLayoutMetadata{},
		Columns: []*metadatapb.ColumnMetadata{{Name: "id"}, {Name: "label"}},
	}
	got, err := viewStatement("db", view)
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW `db`.`v` AS "+query, got)

	view.Comment = "it's"
	view.Columns[1].Comment = `a \label`
	view.Layout = &metadatapb.TableLayoutMetadata{PartitionBy: "`label`", Properties: map[string]string{"team": "core", "a": `b\c`}}
	got, err = viewStatement("db", view)
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW `db`.`v` (`id`, `label` COMMENT 'a \\\\label') COMMENT 'it\\'s' PARTITIONED ON (`label`)"+
		" TBLPROPERTIES ('a'='b\\\\c', 'team'='core') AS SELECT `t`.`id`, `t`.`dt` FROM `db`.`t`", got)
}
