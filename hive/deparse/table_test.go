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
// column in its definition, and any other after the table.
func TestTableStatementsConstraints(t *testing.T) {
	create, local, _, err := tableStatements("db", &metadatapb.ExternalTableMetadata{
		Name: "t",
		Columns: []*metadatapb.ColumnMetadata{
			{Name: "a", Type: "int", Comment: "c", Clauses: []string{"CONSTRAINT `nn` NOT NULL ENABLE NOVALIDATE RELY", "CONSTRAINT `df` DEFAULT 1 DISABLE NOVALIDATE RELY"}},
			{Name: "b", Type: "int"},
		},
		CheckConstraints: []*metadatapb.CheckConstraintMetadata{{Name: "ck", Expression: "1", NotEnforced: true, Rely: true}},
	}, "TABLE", "", []string{"TBLPROPERTIES ('TRANSLATED_TO_EXTERNAL'='TRUE')"})
	require.NoError(t, err)
	require.Equal(t, "CREATE TABLE `db`.`t` (\n  `a` int CONSTRAINT `nn` NOT NULL ENABLE NOVALIDATE RELY COMMENT 'c',\n  `b` int)\nTBLPROPERTIES ('TRANSLATED_TO_EXTERNAL'='TRUE')", create)
	require.Equal(t, []string{
		"ALTER TABLE `db`.`t` CHANGE COLUMN `a` `a` int CONSTRAINT `df` DEFAULT 1 DISABLE NOVALIDATE RELY COMMENT 'c'",
		"ALTER TABLE `db`.`t` ADD CONSTRAINT `ck` CHECK (1) DISABLE NOVALIDATE RELY",
	}, local)
}

// TestTableStatementsClauses holds the clauses of a table: a partition column is
// declared in the clause and not among the columns, an Iceberg table's partitions
// are of columns the table declares, and the location goes before the properties.
func TestTableStatementsClauses(t *testing.T) {
	table := &metadatapb.TableMetadata{
		Name: "t", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "a", Type: "int"}, {Name: "b`c", Type: "int"}},
		Clauses: []string{"CLUSTERED BY (`id`) INTO 4 BUCKETS", "TBLPROPERTIES ('k'='v')"}, PartitionBy: "PARTITIONED BY (`a`, `b``c`)",
	}
	const storage = "\nCLUSTERED BY (`id`) INTO 4 BUCKETS\nLOCATION 'l'\nTBLPROPERTIES ('k'='v')"
	create, _, _, err := tableStatements("db", table, "EXTERNAL TABLE", "l", table.GetClauses())
	require.NoError(t, err)
	require.Equal(t, "CREATE EXTERNAL TABLE `db`.`t` (\n  `id` int)\nPARTITIONED BY (\n  `a` int,\n  `b``c` int)"+storage, create)

	table.PartitionBy = "PARTITIONED BY SPEC (BUCKET(4, `id`))"
	create, _, _, err = tableStatements("db", table, "EXTERNAL TABLE", "l", table.GetClauses())
	require.NoError(t, err)
	require.Equal(t, "CREATE EXTERNAL TABLE `db`.`t` (\n  `id` int,\n  `a` int,\n  `b``c` int)\nPARTITIONED BY SPEC (BUCKET(4, `id`))"+storage, create)

	table.PartitionBy = "PARTITIONED BY (`a`)"
	_, _, _, err = tableStatements("db", table, "EXTERNAL TABLE", "l", table.GetClauses())
	require.EqualError(t, err, "its partition columns are not the last of its columns: PARTITIONED BY (`a`)")
}

// TestPartitionStatements holds the statement that adds a partition, and the ones
// after it that set what it does not share with its table.
func TestPartitionStatements(t *testing.T) {
	got, err := partitionStatements("db", "t", &metadatapb.TablePartitionMetadata{
		Name: "dt=1", Clauses: []string{"LOCATION 'l'"}, Alters: []string{"UNSET SERDEPROPERTIES ('a')", "SET SERDEPROPERTIES ('b'='c')"},
	}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{
		"ALTER TABLE `db`.`t` ADD PARTITION (`dt`='1') LOCATION 'l'",
		"ALTER TABLE `db`.`t` PARTITION (`dt`='1') UNSET SERDEPROPERTIES ('a')",
		"ALTER TABLE `db`.`t` PARTITION (`dt`='1') SET SERDEPROPERTIES ('b'='c')",
	}, got)
}

// TestViewStatement holds a view's clauses. Hive states the names a column list
// gave as a projection over the query, which a list of comments takes the place
// of.
func TestViewStatement(t *testing.T) {
	const query = "SELECT `id` AS `id`, `dt` AS `label` FROM (SELECT `t`.`id`, `t`.`dt` FROM `db`.`t`) `v`"
	view := &metadatapb.ViewMetadata{
		Name: "v", Definition: query,
		Columns: []*metadatapb.ColumnMetadata{{Name: "id"}, {Name: "label"}},
	}
	got, err := viewStatement("db", view)
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW `db`.`v` AS "+query, got)

	view.Comment = "it's"
	view.Columns[1].Comment = `a \label`
	view.Clauses = []string{"PARTITIONED ON (`label`)", "TBLPROPERTIES ('team'='core')"}
	got, err = viewStatement("db", view)
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW `db`.`v` (`id`, `label` COMMENT 'a \\\\label') COMMENT 'it\\'s' PARTITIONED ON (`label`)"+
		" TBLPROPERTIES ('team'='core') AS SELECT `t`.`id`, `t`.`dt` FROM `db`.`t`", got)
}

// TestORCTableWithAnotherFormat holds an ORC table one partition of which is not
// ORC: it is created as text, and its partitions and then it take their own
// storage.
func TestORCTableWithAnotherFormat(t *testing.T) {
	clauses := []string{"ROW FORMAT SERDE 'x.OrcSerde'", "WITH SERDEPROPERTIES ('a'='1')", "STORED AS INPUTFORMAT 'in'\nOUTPUTFORMAT 'out'", "TBLPROPERTIES ('p'='q')"}
	table := &metadatapb.TableMetadata{
		Name: "t", Clauses: clauses, PartitionBy: "PARTITIONED BY (`dt`)",
		Columns: []*metadatapb.ColumnMetadata{{Name: "a", Type: "int"}, {Name: "dt", Type: "string"}},
		Partitions: []*metadatapb.TablePartitionMetadata{
			{Name: "dt=1", Clauses: []string{"LOCATION 'l1'"}, Alters: []string{"SET FILEFORMAT TEXT"}},
			{Name: "dt=2", Clauses: []string{"LOCATION 'l2'"}},
		},
	}
	got, err := tableObject("db", table, "TABLE", "")
	require.NoError(t, err)
	require.Equal(t, []string{
		"CREATE TABLE `db`.`t` (\n  `a` int)\nPARTITIONED BY (\n  `dt` string)\nSTORED AS TEXTFILE\nTBLPROPERTIES ('p'='q')",
		"ALTER TABLE `db`.`t` ADD PARTITION (`dt`='1') LOCATION 'l1'",
		"ALTER TABLE `db`.`t` PARTITION (`dt`='1') SET SERDEPROPERTIES ('a'='1')",
		"ALTER TABLE `db`.`t` PARTITION (`dt`='1') SET FILEFORMAT TEXT",
		"ALTER TABLE `db`.`t` ADD PARTITION (`dt`='2') LOCATION 'l2'",
		"ALTER TABLE `db`.`t` PARTITION (`dt`='2') SET FILEFORMAT INPUTFORMAT 'in' OUTPUTFORMAT 'out' SERDE 'x.OrcSerde'",
		"ALTER TABLE `db`.`t` PARTITION (`dt`='2') SET SERDEPROPERTIES ('a'='1')",
		"ALTER TABLE `db`.`t` SET FILEFORMAT INPUTFORMAT 'in' OUTPUTFORMAT 'out' SERDE 'x.OrcSerde'",
		"ALTER TABLE `db`.`t` SET SERDEPROPERTIES ('a'='1')",
	}, got.stmts)

	table.Partitions = table.Partitions[1:]
	got, err = tableObject("db", table, "TABLE", "")
	require.NoError(t, err)
	require.Len(t, got.stmts, 2)
}
