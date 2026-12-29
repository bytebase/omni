package deparse

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/hive/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// TestPartitionSpec holds what a partition name states: the columns and
// values ADD PARTITION takes, Hive's escapes read back, and nothing for the
// partition a null value lives in.
func TestPartitionSpec(t *testing.T) {
	for _, partition := range []struct {
		name string
		spec string
		ok   bool
	}{
		{name: "dt=2024-01-01", spec: "`dt`='2024-01-01'", ok: true},
		{name: "dt=2024-01-01/hr=05", spec: "`dt`='2024-01-01', `hr`='05'", ok: true},
		// Hive escapes the characters that would end a level, name one, or spell
		// an escape, so a value holding any of them reads back whole.
		{name: "dt=a%2Fb", spec: "`dt`='a/b'", ok: true},
		{name: "dt=a%3Db/hr=a%2Fb", spec: "`dt`='a=b', `hr`='a/b'", ok: true},
		{name: "dt=a%25b", spec: "`dt`='a%b'", ok: true},
		{name: "dt=a%23b", spec: "`dt`='a#b'", ok: true},
		// A value's quote and backslash are the two a replay escapes again.
		{name: "dt=a%27b", spec: "`dt`='a\\'b'", ok: true},
		{name: "dt=a%5Cb", spec: "`dt`='a\\\\b'", ok: true},
		// Hive escapes a column's name as it escapes a value's.
		{name: "d%25t=2024-01-01", spec: "`d%t`='2024-01-01'", ok: true},
		{name: "d%3Di%2Fx=a%2Fb", spec: "`d=i/x`='a/b'", ok: true},
		{name: "dt=__HIVE_DEFAULT_PARTITION__", ok: false},
		{name: "dt=a/dt=__HIVE_DEFAULT_PARTITION__", ok: false},
		{name: "dt", ok: false},
	} {
		spec, ok := PartitionSpec(partition.name)
		require.Equal(t, partition.ok, ok, partition.name)
		require.Equal(t, partition.spec, spec, partition.name)
	}
}

// TestClauseStart holds where a stated CREATE TABLE's column list ends: at
// the parenthesis that closes it, past the parentheses a column type and a
// column comment hold.
func TestClauseStart(t *testing.T) {
	for _, stmt := range []struct {
		name   string
		stmt   string
		clause string
	}{
		{
			name:   "a plain column list",
			stmt:   "CREATE TABLE `db`.`t`(\n  `id` int)\nROW FORMAT SERDE \n  'x'",
			clause: "\nROW FORMAT SERDE \n  'x'",
		},
		{
			name:   "a type holding parentheses",
			stmt:   "CREATE TABLE `db`.`t`(\n  `amount` decimal(10,2))\nLOCATION\n  'x'",
			clause: "\nLOCATION\n  'x'",
		},
		{
			name:   "a comment holding a parenthesis and a quote",
			stmt:   "CREATE TABLE `db`.`t`(\n  `note` string COMMENT 'a ) note, it\\'s')\nCOMMENT 'the table'",
			clause: "\nCOMMENT 'the table'",
		},
		{
			name:   "a name holding a parenthesis",
			stmt:   "CREATE TABLE `db`.`a (b`(\n  `id` int)\nLOCATION\n  'x'",
			clause: "\nLOCATION\n  'x'",
		},
		{
			name:   "a column named with a backquote",
			stmt:   "CREATE TABLE `db`.`t`(\n  `a``b` int)\nLOCATION\n  'x'",
			clause: "\nLOCATION\n  'x'",
		},
	} {
		clause, err := clauseStart(stmt.stmt)
		require.NoError(t, err, stmt.name)
		require.Equal(t, stmt.clause, stmt.stmt[clause:], stmt.name)
	}
}

// TestStatesPartitions holds where a stated CREATE TABLE declares its
// partitions, and that a name or a comment spelling the clause is not one.
func TestStatesPartitions(t *testing.T) {
	for _, stmt := range []struct {
		name  string
		stmt  string
		state bool
	}{
		{name: "a plain table", stmt: "CREATE TABLE `db`.`t`(\n  `id` int)\nLOCATION\n  'x'"},
		{name: "a partitioned table", stmt: "CREATE TABLE `db`.`t`(\n  `id` int)\nPARTITIONED BY ( \n  `dt` string)", state: true},
		{name: "a comment spelling it", stmt: "CREATE TABLE `db`.`t`(\n  `id` int COMMENT 'PARTITIONED BY (x)')"},
		{name: "a comment spelling it beside the clause", stmt: "CREATE TABLE `db`.`t`(\n  `id` int)\nCOMMENT 'PARTITIONED BY (x)'\nPARTITIONED BY ( \n  `dt` string)", state: true},
		{name: "a name spelling it", stmt: "CREATE TABLE `db`.`PARTITIONED BY`(\n  `id` int)"},
	} {
		require.Equal(t, stmt.state, StatesPartitions(stmt.stmt), stmt.name)
	}
}

// TestMaterializedViewClauses holds the clauses CREATE MATERIALIZED VIEW
// takes from a stated CREATE TABLE: a partition clause names its columns
// without the types the statement states them with.
func TestMaterializedViewClauses(t *testing.T) {
	for _, clauses := range []struct {
		name string
		in   string
		out  string
	}{
		{
			name: "no partition clause",
			in:   "\nCOMMENT 'c'\nROW FORMAT SERDE \n  'x'",
			out:  "\nCOMMENT 'c'\nROW FORMAT SERDE \n  'x'",
		},
		{
			name: "one partition column",
			in:   "\nPARTITIONED BY ( \n  `dt` string)\nROW FORMAT SERDE \n  'x'",
			out:  "\nPARTITIONED ON (`dt`)\nROW FORMAT SERDE \n  'x'",
		},
		{
			name: "a comment spelling the clause",
			in:   "\nCOMMENT 'says PARTITIONED BY (old)'\nPARTITIONED BY ( \n  `dt` string)\nLOCATION\n  'x'",
			out:  "\nCOMMENT 'says PARTITIONED BY (old)'\nPARTITIONED ON (`dt`)\nLOCATION\n  'x'",
		},
		{
			name: "a comment before it and a type holding a comma",
			in:   "\nCOMMENT 'a comment'\nPARTITIONED BY ( \n  `region` string, \n  `amount` decimal(10,2))\nLOCATION\n  'x'",
			out:  "\nCOMMENT 'a comment'\nPARTITIONED ON (`region`, `amount`)\nLOCATION\n  'x'",
		},
		{
			name: "an unquoted column",
			in:   "\nPARTITIONED BY (dt string)",
			out:  "\nPARTITIONED ON (dt)",
		},
	} {
		out, err := materializedViewClauses(clauses.in)
		require.NoError(t, err, clauses.name)
		require.Equal(t, clauses.out, out, clauses.name)
	}
}

// TestMaterializedViewQuery holds the text a materialized view's query
// replays from: the expansion, which quotes every name and, for a partitioned
// view, wraps the query in the projection Hive reads the partitions through, or
// the text the view was created with, which its normalisation may have left
// without the backquotes a name needs.
func TestMaterializedViewQuery(t *testing.T) {
	// p_events_mv's pair, as the pinned server states them.
	const (
		partitionedOriginal = "SELECT id, dt FROM omni_dump.events"
		partitionedExpanded = "SELECT `id`, `dt` FROM (SELECT `events`.`id`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`"
	)
	for _, query := range []struct {
		name        string
		original    string
		expanded    string
		partitioned bool
		want        string
	}{
		{
			name:     "a view whose partitions are not its own",
			original: "SELECT 1bad\nFROM omni_dump.z_users",
			expanded: "SELECT `z_users`.`1bad`\n\nFROM `omni_dump`.`z_users`",
			want:     "SELECT `z_users`.`1bad`\n\nFROM `omni_dump`.`z_users`",
		},
		{
			name:        "a partitioned view whose expansion quotes only names the text states",
			original:    partitionedOriginal,
			expanded:    partitionedExpanded,
			partitioned: true,
			want:        partitionedOriginal,
		},
		{
			name:        "a partitioned view whose expansion quotes a name the text lost",
			original:    "SELECT id AS it's, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `it's`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `it's`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a keyword",
			original:    "SELECT id AS select, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `select`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `select`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a number",
			original:    "SELECT id AS 123, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `123`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `123`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a name beginning with an underscore",
			original:    "SELECT id AS _id, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `_id`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `_id`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a name holding a dollar sign",
			original:    "SELECT id AS a$b, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `a$b`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			want:        "SELECT `events`.`id` AS `a$b`, `events`.`dt` FROM `omni_dump`.`events`",
		},
		{
			name:        "a partitioned view whose expansion quotes a name beginning with a digit",
			original:    "SELECT id AS 1bad, dt FROM omni_dump.events",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id` AS `1bad`, `events`.`dt` FROM `omni_dump`.`events`) `p_events_mv`",
			partitioned: true,
			// Hive's identifier begins with a letter or a digit, and the corpus
			// creates a view named that way from the text it states.
			want: "SELECT id AS 1bad, dt FROM omni_dump.events",
		},
		{
			name:        "a partitioned view whose expansion is no projection",
			original:    partitionedOriginal,
			expanded:    "SELECT `id`, `dt` FROM `omni_dump`.`events`",
			partitioned: true,
			want:        partitionedOriginal,
		},
		{
			name:        "a partitioned view whose literal holds a backquoted name",
			original:    "SELECT id, dt FROM omni_dump.events WHERE body = \"`x y`\"",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `events`.`id`, `events`.`dt` FROM `omni_dump`.`events` WHERE `events`.`body` = \"`x y`\") `p_events_mv`",
			partitioned: true,
			want:        "SELECT id, dt FROM omni_dump.events WHERE body = \"`x y`\"",
		},
		{
			name:        "a projection over a query of its own",
			expanded:    "SELECT `a`, `dt` FROM (SELECT `x`.`a`, `x`.`dt` FROM (SELECT `b` AS `a`, `c` AS `dt` FROM `db`.`t`) `x`) `mv`",
			partitioned: true,
			want:        "SELECT `x`.`a`, `x`.`dt` FROM (SELECT `b` AS `a`, `c` AS `dt` FROM `db`.`t`) `x`",
		},
		{
			name:        "a query holding a parenthesis in a double-quoted literal",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `id`, `dt` FROM `db`.`t` WHERE `body` = \")\") `mv`",
			partitioned: true,
			want:        "SELECT `id`, `dt` FROM `db`.`t` WHERE `body` = \")\"",
		},
		{
			name:        "a query holding a parenthesis in a literal",
			expanded:    "SELECT `id`, `dt` FROM (SELECT `id`, `dt` FROM `db`.`t` WHERE `note` = 'a ) note') `mv`",
			partitioned: true,
			want:        "SELECT `id`, `dt` FROM `db`.`t` WHERE `note` = 'a ) note'",
		},
	} {
		require.Equal(t, query.want, materializedViewQuery(query.original, query.expanded, query.partitioned), query.name)
	}
}

// TestPartitionSpecEscapesLineBreak holds a value Hive states with a line break in it: the
// literal escapes the break, so a restore reaches the statement whole instead of
// the splitter cutting it at the value's own semicolon.
func TestPartitionSpecEscapesLineBreak(t *testing.T) {
	// Hive names the partition by its directory and percent-encodes the break.
	spec, ok := PartitionSpec("dt=a%3B%0Ab")
	require.True(t, ok)
	require.Equal(t, "`dt`='a;\\nb'", spec)

	script := "ALTER TABLE `db`.`t` ADD PARTITION (" + spec + ") LOCATION 'file:/tmp/db/t/dt=a%3B%0Ab';\n"
	segments := parser.Split(script)
	require.Len(t, segments, 2)
	require.True(t, segments[1].Empty())
}

// TestSplitTableStatement holds splitting SHOW CREATE TABLE outputs that
// append constraint ALTER TABLE lines after CREATE TABLE without a semicolon.
func TestSplitTableStatement(t *testing.T) {
	// Plain CREATE TABLE with a multi-line comment mentioning ALTER TABLE stays intact.
	plain := "CREATE EXTERNAL TABLE `db`.`t`(\n  `id` int COMMENT 'line1\nALTER TABLE fake')\nLOCATION\n  'x'"
	createStmt, local, fks := splitTableStatement(plain)
	require.Equal(t, plain, createStmt)
	require.Empty(t, local)
	require.Empty(t, fks)

	// Constraints split into local alters and deferred FK alters.
	withConstraints := "CREATE EXTERNAL TABLE `db`.`a_child`(\n  `id` int,\n  `pid` int)\nTBLPROPERTIES (\n  'bucketing_version'='2')\n" +
		"ALTER TABLE `db`.`a_child` ADD CONSTRAINT `fk_p` FOREIGN KEY (`pid`) REFERENCES `db`.`z_parent`(`id`) DISABLE NOVALIDATE RELY;\n" +
		"ALTER TABLE `db`.`a_child` CHANGE COLUMN `id` `id` int CONSTRAINT `nn_id` NOT NULL DISABLE NOVALIDATE RELY;\n" +
		"ALTER TABLE `db`.`a_child` ADD CONSTRAINT `pk_a` PRIMARY KEY (`id`) DISABLE NOVALIDATE RELY;"
	createStmt, local, fks = splitTableStatement(withConstraints)
	require.Equal(t, "CREATE EXTERNAL TABLE `db`.`a_child`(\n  `id` int,\n  `pid` int)\nTBLPROPERTIES (\n  'bucketing_version'='2')", createStmt)
	require.Equal(t, []string{
		"ALTER TABLE `db`.`a_child` ADD CONSTRAINT `pk_a` PRIMARY KEY (`id`) DISABLE NOVALIDATE RELY",
		"ALTER TABLE `db`.`a_child` CHANGE COLUMN `id` `id` int CONSTRAINT `nn_id` NOT NULL DISABLE NOVALIDATE RELY",
	}, local)
	require.Equal(t, []string{
		"ALTER TABLE `db`.`a_child` ADD CONSTRAINT `fk_p` FOREIGN KEY (`pid`) REFERENCES `db`.`z_parent`(`id`) DISABLE NOVALIDATE RELY",
	}, fks)
}

// TestPartitionDefinition holds the statements a partition needs beside the one
// that adds it: none when it reads its files as the table does, an ALTER for a
// file format or a SerDe property of its own, and an error for a layout ADD
// PARTITION does not carry.
func TestPartitionDefinition(t *testing.T) {
	const added = "ALTER TABLE `db`.`t` ADD PARTITION (`dt`='1') LOCATION 'file:/tmp/dt=1'"
	parquet := func(params, layout map[string]string) Storage {
		return Storage{SerDe: "ParquetSerDe", InputFormat: "ParquetIn", OutputFormat: "ParquetOut", Params: params, Layout: layout}
	}
	table := parquet(map[string]string{"field.delim": "|", "serialization.format": "1"}, map[string]string{"Compressed:": "No"})
	for _, test := range []struct {
		name    string
		storage Storage
		want    string
		wantErr string
	}{
		{name: "the table's own storage", storage: table, want: added},
		{
			name:    "a file format",
			storage: Storage{SerDe: "OrcSerDe", InputFormat: "OrcIn", OutputFormat: "OrcOut", Params: table.Params, Layout: table.Layout},
			want:    added + ";\n\nALTER TABLE `db`.`t` PARTITION (`dt`='1') SET FILEFORMAT INPUTFORMAT 'OrcIn' OUTPUTFORMAT 'OrcOut' SERDE 'OrcSerDe'",
		},
		{
			name:    "SerDe properties",
			storage: parquet(map[string]string{"escape.delim": `\`, "field.delim": "\t"}, table.Layout),
			want: added + ";\n\nALTER TABLE `db`.`t` PARTITION (`dt`='1') UNSET SERDEPROPERTIES ('serialization.format')" +
				";\n\nALTER TABLE `db`.`t` PARTITION (`dt`='1') SET SERDEPROPERTIES ('escape.delim'='\\\\', 'field.delim'='\\t')",
		},
		{
			name:    "a layout",
			storage: parquet(table.Params, map[string]string{"Compressed:": "No", "Skewed:": "true"}),
			wantErr: "partition dt=1 of db.t states its own Skewed true, which ADD PARTITION does not carry",
		},
		{
			name:    "a file format without its classes",
			storage: Storage{SerDe: "OrcSerDe", Params: table.Params, Layout: table.Layout},
			wantErr: `partition dt=1 of db.t states incomplete file format ("", "")`,
		},
	} {
		got, err := PartitionDefinition("db", "t", "dt=1", "file:/tmp/dt=1", table, test.storage)
		if test.wantErr != "" {
			require.EqualError(t, err, test.wantErr, test.name)
			continue
		}
		require.NoError(t, err, test.name)
		require.Equal(t, test.want, got, test.name)
	}

	got, err := PartitionDefinition("db", "t", "dt=__HIVE_DEFAULT_PARTITION__", "file:/tmp/dt", table, table)
	require.NoError(t, err)
	require.Empty(t, got)
}

// TestViewDefinition holds the clauses Hive leaves out of the CREATE VIEW it
// states: the comments of the columns, for which the projection that names them
// is unwrapped, the view's comment, and the properties Hive does not manage.
func TestViewDefinition(t *testing.T) {
	const (
		plain   = "CREATE VIEW `db`.`v` AS SELECT `t`.`id`, ' AS ' FROM `db`.`t`"
		wrapped = "CREATE VIEW `db`.`AS v` AS SELECT `id` AS `id`, `name` AS `label` FROM (SELECT `t`.`id`, `t`.`name` FROM `db`.`t`) `AS v`"
	)
	system := map[string]string{"bucketing_version": "2", "transient_lastDdlTime": "1", "last_modified_by": "hive"}
	for _, test := range []struct {
		name, stmt, comment string
		params              map[string]string
		columns             []*metadatapb.ColumnMetadata
		want                string
	}{
		{name: "nothing left out", stmt: plain, params: system, columns: []*metadatapb.ColumnMetadata{{Name: "id"}}, want: plain},
		{
			name: "a comment and a property", stmt: plain, comment: "it's",
			params: map[string]string{"comment": "it's", "team": "core", "bucketing_version": "2", "a": `b\c`},
			want:   "CREATE VIEW `db`.`v` COMMENT 'it\\'s' TBLPROPERTIES ('a'='b\\\\c', 'team'='core') AS SELECT `t`.`id`, ' AS ' FROM `db`.`t`",
		},
		{
			name: "column comments", stmt: wrapped,
			columns: []*metadatapb.ColumnMetadata{{Name: "id"}, {Name: "label", Comment: `a \label`}},
			want:    "CREATE VIEW `db`.`AS v` (`id`, `label` COMMENT 'a \\\\label') AS SELECT `t`.`id`, `t`.`name` FROM `db`.`t`",
		},
		{
			name: "a partitioned view", stmt: "CREATE VIEW `db`.`v` PARTITIONED ON (`dt`) AS SELECT `id` AS `id`, `dt` AS `dt` FROM (SELECT `t`.`id`, `t`.`dt` FROM `db`.`t`) `v`",
			comment: "c", params: map[string]string{"team": "core"},
			columns: []*metadatapb.ColumnMetadata{{Name: "id", Comment: "the id"}, {Name: "dt"}},
			want:    "CREATE VIEW `db`.`v` (`id` COMMENT 'the id', `dt`) COMMENT 'c' PARTITIONED ON (`dt`) TBLPROPERTIES ('team'='core') AS SELECT `t`.`id`, `t`.`dt` FROM `db`.`t`",
		},
	} {
		got, err := ViewDefinition(test.stmt, test.comment, test.params, test.columns)
		require.NoError(t, err, test.name)
		require.Equal(t, test.want, got, test.name)
	}

	_, err := ViewDefinition("CREATE VIEW `db`.`v`", "c", nil, nil)
	require.Error(t, err)
}
