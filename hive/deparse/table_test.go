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
	columns := []*metadatapb.ColumnMetadata{{Name: "a", Type: "int", Comment: "c"}, {Name: "b", Type: "int"}}
	constraint := func(kind, name, options string, columns ...string) *metadatapb.HiveConstraintMetadata {
		return &metadatapb.HiveConstraintMetadata{Kind: kind, Name: name, Clauses: []string{options}, Columns: columns, Expression: "1"}
	}
	translated := map[string]string{"TRANSLATED_TO_EXTERNAL": "TRUE"}

	create, local, _, err := tableStatements("db", "t", "", true, columns, &metadatapb.HiveTableMetadata{Properties: translated, Constraints: []*metadatapb.HiveConstraintMetadata{
		constraint("NOT NULL", "nn", "ENABLE NOVALIDATE RELY", "a"),
		constraint("DEFAULT", "df", disabledRely, "a"),
		constraint("CHECK", "ck", disabledRely),
	}})
	require.NoError(t, err)
	require.Equal(t, "CREATE TABLE `db`.`t` (\n  `a` int CONSTRAINT `nn` NOT NULL ENABLE NOVALIDATE RELY COMMENT 'c',\n  `b` int)\nTBLPROPERTIES ('TRANSLATED_TO_EXTERNAL'='TRUE')", create)
	require.Equal(t, []string{
		"ALTER TABLE `db`.`t` CHANGE COLUMN `a` `a` int CONSTRAINT `df` DEFAULT 1 DISABLE NOVALIDATE RELY COMMENT 'c'",
		"ALTER TABLE `db`.`t` ADD CONSTRAINT `ck` CHECK (1) DISABLE NOVALIDATE RELY",
	}, local)

	create, _, _, err = tableStatements("db", "t", "", true, columns, &metadatapb.HiveTableMetadata{Properties: translated, Constraints: []*metadatapb.HiveConstraintMetadata{
		constraint("NOT NULL", "nn", disabledRely, "a"),
	}})
	require.NoError(t, err)
	require.Contains(t, create, "CREATE EXTERNAL TABLE")

	for want, hive := range map[string]*metadatapb.HiveTableMetadata{
		`constraint "nn" is on column "x", which the table does not have`: {Constraints: []*metadatapb.HiveConstraintMetadata{constraint("NOT NULL", "nn", "", "x")}},
		`constraint "k" is of an unknown kind "INDEX"`:                    {Constraints: []*metadatapb.HiveConstraintMetadata{constraint("INDEX", "k", "")}},
		`its partition columns ["a"] are not the last of its columns`:     {PartitionColumns: []string{"a"}},
	} {
		_, _, _, err := tableStatements("db", "t", "", false, columns, hive)
		require.EqualError(t, err, want)
	}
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
		Name: "v", Definition: query, Hive: &metadatapb.HiveTableMetadata{},
		Columns: []*metadatapb.ColumnMetadata{{Name: "id"}, {Name: "label"}},
	}
	got, err := viewStatement("db", view)
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW `db`.`v` AS "+query, got)

	view.Comment = "it's"
	view.Columns[1].Comment = `a \label`
	view.Hive = &metadatapb.HiveTableMetadata{PartitionColumns: []string{"label"}, Properties: map[string]string{"team": "core", "a": `b\c`}}
	got, err = viewStatement("db", view)
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW `db`.`v` (`id`, `label` COMMENT 'a \\\\label') COMMENT 'it\\'s' PARTITIONED ON (`label`)"+
		" TBLPROPERTIES ('a'='b\\\\c', 'team'='core') AS SELECT `t`.`id`, `t`.`dt` FROM `db`.`t`", got)
}
