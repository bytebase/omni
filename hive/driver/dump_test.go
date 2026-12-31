package driver

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/hive/deparse"
	metadatapb "github.com/bytebase/omni/metadata"
)

// dumpDatabase is the database the dump tests read, spelled as a caller may
// spell it: Hive stores a database name in lower case and resolves it whatever
// the case, so the corpus names it the way the server states it and the driver
// is opened on the other spelling.
const dumpDatabase = "OMNI_DUMP"

// gapMarker ends a corpus line whose object a dump cannot faithfully restore
// yet, so TestDumpRestores leaves it out; TestDumpGaps holds each such gap and
// why.
const gapMarker = "-- not restorable: TestDumpGaps"

func dumpCorpus(t *testing.T) string {
	t.Helper()
	corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.sql"))
	require.NoError(t, err)
	return string(corpus)
}

// restorable is the corpus without its gapMarker lines.
func restorable(corpus string) string {
	var kept []string
	for _, line := range strings.Split(corpus, "\n") {
		if !strings.HasSuffix(line, gapMarker) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// TestDump writes the corpus's DDL as it was synced and holds it to
// testdata/dump/database.sql.
func TestDump(t *testing.T) {
	d := openTestDatabase(t, dumpDatabase)
	execCorpus(t, d.db, dumpCorpus(t))

	dumped := dumpScript(t, d, syncDatabase(t, d))

	golden := filepath.Join("testdata", "dump", "database.sql")
	if *update {
		require.NoError(t, os.WriteFile(golden, []byte(dumped), 0o644))
		return
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), dumped)
}

// TestDumpRestores writes the restorable corpus, dumps it, drops the database,
// applies the dump to a database of the same name, and syncs again. A dump the
// server refuses, or one that loses an attribute the sync read, fails here, as
// does a second dump that states something else.
func TestDumpRestores(t *testing.T) {
	ctx := context.Background()
	d := openTestDatabase(t, dumpDatabase)
	execCorpus(t, d.db, restorable(dumpCorpus(t)))

	source := syncDatabase(t, d)
	before := proto.Clone(source)
	dump := dumpScript(t, d, source)
	require.True(t, proto.Equal(before, source), "Dump mutated its input metadata")

	statements := serverStatements(t, d)
	recreateDatabase(t, d, dumpDatabase)
	_, err := d.Execute(ctx, dump, driver.ExecuteOptions{})
	require.NoError(t, err, "restoring the dump")
	if diff := cmp.Diff(statements, serverStatements(t, d)); diff != "" {
		t.Errorf("the server states the restored objects differently (-source +restored):\n%s", diff)
	}
	restored := syncDatabase(t, d)
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("the restored catalog differs from the source (-source +restored):\n%s", diff)
	}

	require.Equal(t, dump, dumpScript(t, d, restored), "the restored database dumps to a different script")
}

// serverStatements returns what the server itself states for each object of d's
// database, with the ALTER TABLE lines after a table in one order.
func serverStatements(t *testing.T, d *Driver) map[string][]string {
	t.Helper()
	ctx := context.Background()
	database := strings.ToLower(d.databaseName)
	names, err := d.listTablesNames(ctx, database)
	require.NoError(t, err)
	statements := map[string][]string{}
	for _, name := range names {
		stmt, err := d.getStatement(ctx, database, name)
		require.NoError(t, err)
		parts := strings.Split(stmt, "\nALTER TABLE ")
		for i, part := range parts {
			parts[i] = strings.TrimSuffix(strings.TrimSpace(part), ";")
		}
		slices.Sort(parts[1:])
		statements[name] = parts
	}
	return statements
}

// restoreDiff compares two synced databases. A table's size and row count are
// the rows it holds, which a dump of the schema does not carry.
func restoreDiff(source, restored *metadatapb.DatabaseSchemaMetadata) string {
	return cmp.Diff(source.GetSchemas(), restored.GetSchemas(), protocmp.Transform(),
		protocmp.IgnoreFields(&metadatapb.TableMetadata{}, "data_size", "row_count"),
	)
}

// gapResult is what a gap's check reads: the synced source, the dump, and the
// synced restore.
type gapResult struct {
	driver   *Driver
	source   *metadatapb.DatabaseSchemaMetadata
	dumped   string
	restored *metadatapb.DatabaseSchemaMetadata
}

// TestDumpGaps holds what a dump cannot faithfully restore. Each gap fails here
// once it closes.
func TestDumpGaps(t *testing.T) {
	for _, gap := range []struct {
		// database names the gap's own database, and check holds the loss the
		// gap describes. A gap with wantErr is one the server refuses to replay
		// at all.
		name     string
		database string
		setup    []string
		wantErr  bool
		check    func(t *testing.T, g gapResult)
	}{
		{
			// A view whose source is gone keeps the statement the server states,
			// and the server refuses to create it again: Hive resolves a view's
			// query when it creates the view, and the table it reads is not
			// there. The dump carries the view, ordered by name because the
			// server cannot say what it reads.
			name:     "a view whose source is gone",
			database: "omni_gap_broken_view",
			setup: []string{
				"CREATE TABLE `omni_gap_broken_view`.t (id INT) STORED AS PARQUET",
				"CREATE VIEW `omni_gap_broken_view`.v AS SELECT id FROM `omni_gap_broken_view`.t",
				"DROP TABLE `omni_gap_broken_view`.t",
			},
			wantErr: true,
		},
		{
			// Hive names the partition a null value lives in for the value it
			// has lost — dt=__HIVE_DEFAULT_PARTITION__ — and takes neither
			// statement that would state it: ALTER TABLE ... ADD PARTITION with
			// the name as a literal fails on the reserved substring (error
			// 10111), and dt=null fails as a partition column of type void
			// (error 10248). The dump therefore leaves the partition out.
			name:     "a partition whose value is null",
			database: "omni_gap_null_partition",
			setup: []string{
				"CREATE TABLE `omni_gap_null_partition`.p (id INT) PARTITIONED BY (dt STRING) STORED AS PARQUET",
				"ALTER TABLE `omni_gap_null_partition`.p SET TBLPROPERTIES('EXTERNAL'='FALSE')",
				"INSERT INTO `omni_gap_null_partition`.p VALUES (1, null)",
			},
			check: func(t *testing.T, g gapResult) {
				t.Helper()
				partitions := g.source.Schemas[0].Tables[0].Partitions
				if len(partitions) != 1 || partitions[0].Name != "dt=__HIVE_DEFAULT_PARTITION__" {
					t.Fatalf("the source's partitions are %v; the fixture is not what the gap names", partitions)
				}
				if restored := g.restored.Schemas[0].Tables[0].Partitions; len(restored) != 0 {
					t.Fatalf("the dump restored %d partitions; if the gap closed, remove it", len(restored))
				}
				for _, statement := range []string{
					"ALTER TABLE `omni_gap_null_partition`.p ADD PARTITION (dt='__HIVE_DEFAULT_PARTITION__')",
					"ALTER TABLE `omni_gap_null_partition`.p ADD PARTITION (dt=null)",
				} {
					if _, err := g.driver.db.ExecContext(context.Background(), statement); err == nil {
						t.Fatalf("%s is a statement the server takes; if the gap closed, remove it", statement)
					}
				}
			},
		},
		{
			// The dump carries a database's objects, not the database: SHOW
			// CREATE DATABASE states its comment, owner and location, and the
			// caller creates the database a restore goes into. The metadata
			// cannot carry them either — DatabaseSchemaMetadata holds the name,
			// the schemas and the extension list — so the loss needs a field
			// before a dump could state it.
			name:     "the database itself",
			database: "omni_gap_database",
			setup: []string{
				"DROP DATABASE IF EXISTS `omni_gap_database` CASCADE",
				"CREATE DATABASE `omni_gap_database` COMMENT 'a comment the dump leaves out'",
				"CREATE TABLE `omni_gap_database`.t (id INT) STORED AS PARQUET",
			},
			check: func(t *testing.T, g gapResult) {
				t.Helper()
				if strings.Contains(g.dumped, "CREATE DATABASE") {
					t.Fatalf("the dump carries the database; if the gap closed, remove it:\n%s", g.dumped)
				}
				var statement string
				require.NoError(t, g.driver.db.QueryRowContext(context.Background(),
					"SHOW CREATE DATABASE "+quoteBacktick("omni_gap_database")).Scan(&statement))
				if strings.Contains(statement, "a comment the dump leaves out") {
					t.Fatalf("the database's comment came back; if the gap closed, remove it:\n%s", statement)
				}
			},
		},
	} {
		t.Run(gap.name, func(t *testing.T) {
			ctx := context.Background()
			d := openTestDatabase(t, gap.database)
			for _, statement := range gap.setup {
				if _, err := d.db.ExecContext(ctx, statement); err != nil {
					t.Fatalf("%s: %v", statement, err)
				}
			}

			source := syncDatabase(t, d)
			dumped := dumpScript(t, d, source)
			recreateDatabase(t, d, gap.database)
			_, err := d.Execute(ctx, dumped, driver.ExecuteOptions{})
			if gap.wantErr {
				require.Error(t, err, "the dump replays a statement the server refuses")
				return
			}
			require.NoError(t, err, "restoring the dump")
			gap.check(t, gapResult{driver: d, source: source, dumped: dumped, restored: syncDatabase(t, d)})
		})
	}
}

// recreateDatabase replaces database with an empty one of the same name, which
// is what a restore applies a dump to. The connection keeps using the name it
// was opened on, which Hive drops and creates again without complaint.
func recreateDatabase(t *testing.T, d *Driver, name string) {
	t.Helper()
	ctx := context.Background()
	conn, err := d.db.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()
	for _, statement := range []string{
		"DROP DATABASE IF EXISTS " + quoteBacktick(name) + " CASCADE",
		"CREATE DATABASE " + quoteBacktick(name),
	} {
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
}

// dumpScript returns the dump of a synced database.
func dumpScript(t *testing.T, d *Driver, db *metadatapb.DatabaseSchemaMetadata) string {
	t.Helper()
	var dumped strings.Builder
	require.NoError(t, d.Dump(context.Background(), &dumped, db))
	return dumped.String()
}

// syncDatabase syncs d's database.
func syncDatabase(t *testing.T, d *Driver) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	metadata, err := d.SyncDatabase(context.Background())
	require.NoError(t, err)
	return metadata
}

// TestUnescapeDescribed holds a value DESCRIBE FORMATTED renders: the
// formatter escapes a parameter Java's way, so what it states is not what the
// server stored.
func TestUnescapeDescribed(t *testing.T) {
	for _, value := range []struct{ name, shown, want string }{
		{name: "no escape", shown: "the users' rows", want: "the users' rows"},
		{name: "an escaped backslash", shown: `a\\b`, want: `a\b`},
		{name: "an escaped quote", shown: `{\"a\":\"b\"}`, want: `{"a":"b"}`},
		{name: "an escaped line break", shown: `a\nb`, want: "a\nb"},
		{name: "an escaped control character", shown: `\u0001`, want: "\x01"},
		{name: "an escape the formatter does not write", shown: `a\qb`, want: `a\qb`},
	} {
		require.Equal(t, value.want, unescapeDescribed(value.shown), value.name)
	}
}

// TestQueryRow holds how a query the server states over several rows reads
// back: each row is a line, a line the query holds empty is one, and the rows
// that end the section state none.
func TestQueryRow(t *testing.T) {
	null := sql.NullString{}
	for _, row := range []struct {
		name              string
		label             string
		dataType, comment sql.NullString
		want              string
		wantOK            bool
	}{
		{
			name:     "the line a row states",
			dataType: sql.NullString{String: "SELECT 1bad         ", Valid: true},
			want:     "SELECT 1bad",
			wantOK:   true,
		},
		{
			name:     "the line that falls in the cell beside it",
			dataType: sql.NullString{String: strings.Repeat(" ", 21), Valid: true},
			comment:  sql.NullString{String: "FROM omni_dump.z_users", Valid: true},
			want:     "FROM omni_dump.z_users",
			wantOK:   true,
		},
		{
			name:     "a line the query holds empty",
			dataType: sql.NullString{String: strings.Repeat(" ", 21), Valid: true},
			want:     "",
			wantOK:   true,
		},
		{
			name:     "a line holding an indent",
			dataType: sql.NullString{String: "    b", Valid: true},
			want:     "    b",
			wantOK:   true,
		},
		{
			name:     "the row that ends the section",
			dataType: null,
			comment:  null,
			want:     "",
			wantOK:   false,
		},
		{
			name:     "a row stating another field",
			label:    "Rewrite Enabled:",
			dataType: sql.NullString{String: "No", Valid: true},
			want:     "",
			wantOK:   false,
		},
	} {
		line, ok := queryRow(row.label, row.dataType, row.comment)
		require.Equal(t, row.wantOK, ok, row.name)
		require.Equal(t, row.want, line, row.name)
	}
}

// TestPartitionAlters holds what sets a partition's storage: nothing when it reads
// its files as the table does, an ALTER for a file format or a SerDe property of
// its own, and an error for a layout no statement sets.
func TestPartitionAlters(t *testing.T) {
	table := storage{
		serde: "serde", inputFormat: "in", outputFormat: "out",
		layout: map[string]string{"Num Buckets:": "4"}, params: map[string]string{"serialization.format": "1", "escape.delim": "x"},
	}
	for _, test := range []struct {
		name    string
		change  func(*storage)
		want    []string
		wantErr string
	}{
		{name: "the table's own storage", change: func(*storage) {}},
		{
			name:   "a file format",
			change: func(s *storage) { s.serde, s.inputFormat, s.outputFormat = "OrcSerDe", "OrcIn", "OrcOut" },
			want:   []string{"SET FILEFORMAT INPUTFORMAT 'OrcIn' OUTPUTFORMAT 'OrcOut' SERDE 'OrcSerDe'"},
		},
		{
			name:   "SerDe properties",
			change: func(s *storage) { s.params = map[string]string{"escape.delim": `\`, "field.delim": "\x01"} },
			want: []string{
				"UNSET SERDEPROPERTIES ('serialization.format')",
				`SET SERDEPROPERTIES ('escape.delim'='\\', 'field.delim'='\u0001')`,
			},
		},
		{
			name:    "a layout",
			change:  func(s *storage) { s.layout = map[string]string{"Num Buckets:": "8"} },
			wantErr: "it states its own Num Buckets 8, which no statement sets",
		},
		{
			name:    "a file format without its classes",
			change:  func(s *storage) { s.serde, s.inputFormat = "OrcSerDe", "" },
			wantErr: "its file format is incomplete",
		},
	} {
		partition := table
		test.change(&partition)
		got, err := partitionAlters(table, partition)
		if test.wantErr != "" {
			require.EqualError(t, err, test.wantErr, test.name)
			continue
		}
		require.NoError(t, err, test.name)
		require.Equal(t, test.want, got, test.name)
	}
}

// TestCreateTableKind holds the external table that only CREATE TABLE makes: one
// Hive translated, with a constraint CREATE EXTERNAL TABLE refuses.
func TestCreateTableKind(t *testing.T) {
	for _, test := range []struct {
		translated    string
		enabled, rely bool
		want          string
	}{
		{"TRUE", true, true, "TABLE"},
		{"TRUE", false, false, "TABLE"},
		{"TRUE", false, true, ""},
		{"", true, true, ""},
	} {
		info := &TableInfo{tableType: "EXTERNAL_TABLE", constraints: []*constraint{{kind: "CHECK", name: "ck", expression: "1"}}}
		options := deparse.ConstraintOptions(test.enabled, test.rely)
		layout, err := info.layout("db", &tableStatement{
			properties: map[string]string{"TRANSLATED_TO_EXTERNAL": test.translated}, constraints: []statedConstraint{{name: "ck", options: options}},
		})
		require.NoError(t, err)
		require.Equal(t, test.want, layout.kind, "%s %s", test.translated, options)
	}
}

// TestStorageReader holds what a DESCRIBE FORMATTED storage section states: the
// three classes, the parameters under their heading, and every other label as
// the layout.
func TestStorageReader(t *testing.T) {
	var reader storageReader
	for _, row := range [][3]string{
		{"SerDe Library:", "serde"},
		{"InputFormat:", "in"},
		{"OutputFormat:", "out"},
		{"Compressed:", "No"},
		{"", "a row before the parameters", ""},
		{"Storage Desc Params:"},
		{"", "field.delim", `\t`},
		{""},
	} {
		reader.read(row[0], row[1], row[2])
	}
	require.Equal(t, storage{
		serde: "serde", inputFormat: "in", outputFormat: "out",
		layout: map[string]string{"Compressed:": "No"},
		params: map[string]string{"field.delim": "\t"},
	}, reader.storage)
}
