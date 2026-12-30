package driver

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestReadTableStatement holds the parts of a stated table that a reader can
// lose its place in: a key whose quote Hive does not escape, a value over
// several lines, which earlier releases write, and constraints with or without
// a semicolon.
func TestReadTableStatement(t *testing.T) {
	got, err := readTableStatement("CREATE EXTERNAL TABLE `t`(\n  `id` decimal(10,2) COMMENT 'a ) b\nALTER TABLE x')\n" +
		"COMMENT 'PARTITIONED BY (x)'\nPARTITIONED BY ( \n  `d``t` decimal(10,2), \n  `n` int COMMENT 'c')\n" +
		"STORED BY \n  'h' \nWITH SERDEPROPERTIES ( \n  'field.delim'='\\u0001')\nLOCATION\n  'l'\n" +
		"TBLPROPERTIES (\n  'it's'='a, 'b' ', \n  'lines'='a\nb', \n  'x'='{\"a\":1}')\n" +
		"ALTER TABLE `t`.`t` CHANGE COLUMN `c` `c` int CONSTRAINT  DEFAULT 5 ENABLE NOVALIDATE RELY;\n" +
		"ALTER TABLE `d`.`t` ADD CONSTRAINT `pk` PRIMARY KEY (`id`) DISABLE NOVALIDATE RELY")
	require.NoError(t, err)
	require.Equal(t, &tableStatement{
		partitionColumns: []string{"d`t", "n"},
		storageHandler:   "h",
		serdeProperties:  map[string]string{"field.delim": "\x01"},
		properties:       map[string]string{"it's": "a, 'b' ", "lines": "a\nb", "x": `{"a":1}`},
		constraints: []statedConstraint{
			{column: "c", options: "ENABLE NOVALIDATE RELY"},
			{name: "pk", options: "DISABLE NOVALIDATE RELY"},
		},
	}, got)

	got, err = readTableStatement("CREATE TABLE `t`(\n  `id` int)\nPARTITIONED BY SPEC ( \nYEAR(`ts`), \nBUCKET(4, `id`))\nALTER TABLE `d`.`t` ADD CONSTRAINT `a` CHECK (`id` > 1) ENABLE NOVALIDATE RELY\nALTER TABLE `d`.`t` ADD CONSTRAINT `b` UNIQUE (`id`) DISABLE NOVALIDATE RELY")
	require.NoError(t, err)
	require.Equal(t, "YEAR(`ts`), BUCKET(4, `id`)", got.partitionSpec)
	require.Equal(t, []statedConstraint{{name: "a", options: "ENABLE NOVALIDATE RELY"}, {name: "b", options: "DISABLE NOVALIDATE RELY"}}, got.constraints)
}

// TestReadTableStatementRefuses holds a statement that cannot be read whole to
// an error, however it is cut.
func TestReadTableStatementRefuses(t *testing.T) {
	const stmt = "CREATE TABLE `t`(\n  `id` int)\nCLUSTERED BY (\n  `id`)\nSORTED BY ( \n  `id` ASC) \nINTO 2 BUCKETS\nSKEWED BY (`id`)\n  ON (('1'),('2'))\nROW FORMAT SERDE \n  's'\nTBLPROPERTIES (\n  'a'='b')"
	_, err := readTableStatement(stmt)
	require.NoError(t, err)
	for i := range stmt {
		// A cut must not loop or panic, whatever it answers.
		_, _ = readTableStatement(stmt[:i])
	}
	for _, stmt := range []string{
		"", "CREATE TABLE `t`", "CREATE TABLE `t`(`id` int", "CREATE TABLE `t(`id` int)",
		"CREATE TABLE `t`(`id` int)\nLIFECYCLE 5", "CREATE TABLE `t`(`id` int)\nSTORED AS 'x'",
		"CREATE TABLE `t`(`id` int)\nSKEWED BY (`id`) ON (1)", "CREATE TABLE `t`(`id` int)\nTBLPROPERTIES ('a'='b'",
		"CREATE TABLE `t`(`id` int)\nALTER TABLE `t` RENAME TO `u`",
	} {
		_, err := readTableStatement(stmt)
		require.Error(t, err, stmt)
	}
}

// TestReadViewStatement holds where a view's query begins.
func TestReadViewStatement(t *testing.T) {
	partitions, query, err := readViewStatement("CREATE VIEW `AS v` PARTITIONED ON (`dt`, `n`) AS SELECT ' AS ' FROM `t`")
	require.NoError(t, err)
	require.Equal(t, []string{"dt", "n"}, partitions)
	require.Equal(t, "SELECT ' AS ' FROM `t`", query)

	_, _, err = readViewStatement("CREATE VIEW `v`")
	require.Error(t, err)
}
