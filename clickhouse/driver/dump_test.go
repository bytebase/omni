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
	"google.golang.org/protobuf/testing/protocmp"

	chanalysis "github.com/bytebase/omni/clickhouse/analysis"
	"github.com/bytebase/omni/clickhouse/internal/testcontainer"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// gapMarker ends a corpus line whose object a dump cannot faithfully restore
// yet, so TestDumpRestores leaves it out; TestDumpGaps holds each such gap and
// why.
const gapMarker = "-- not restorable: TestDumpGaps"

// dumpCorpus is testdata/dump/corpus.sql, with the database the test created put
// where the fixture names it: a dictionary's engine argument and a materialized
// view's literal hold a qualified name.
func dumpCorpus(t *testing.T) string {
	t.Helper()
	corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.sql"))
	require.NoError(t, err)
	return strings.ReplaceAll(string(corpus), "$database", testcontainer.Database(t))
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

// syncAndDump syncs the driver's database and dumps what the sync read.
func syncAndDump(t *testing.T, d *Driver) (*metadatapb.DatabaseSchemaMetadata, string) {
	t.Helper()
	ctx := context.Background()
	synced, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	var dump strings.Builder
	require.NoError(t, d.Dump(ctx, &dump, synced))
	return synced, dump.String()
}

// TestDump holds the corpus's dump to testdata/dump/database.sql.
func TestDump(t *testing.T) {
	d := openTestDriver(t)
	execCorpus(t, d.db, dumpCorpus(t))
	_, dumped := syncAndDump(t, d)

	golden := filepath.Join("testdata", "dump", "database.sql")
	if *update {
		require.NoError(t, os.WriteFile(golden, []byte(dumped), 0o644))
		return
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), dumped)
}

// TestDumpRestores writes the restorable corpus, dumps it, drops the database
// and its row policies, applies the dump to a database of the same name, and
// syncs again. A dump the server refuses, or one that loses an attribute the
// sync read, fails here, and so does one that loses a fact the sync does not
// read, which the server's own statements state.
func TestDumpRestores(t *testing.T) {
	d := openTestDriver(t)
	execCorpus(t, d.db, restorable(dumpCorpus(t)))
	checkDumpRestores(t, d)
}

// TestDumpRestoresExperimental does so for the objects a session has to ask
// for: a TimeSeries table and window views, which state inner tables. The
// session is one connection, so that the restore has the settings too.
func TestDumpRestoresExperimental(t *testing.T) {
	d := openTestDriver(t)
	d.db.SetMaxOpenConns(1)
	d.db.SetMaxIdleConns(1)
	execCorpus(t, d.db, `SET allow_experimental_time_series_table = 1;
SET allow_experimental_window_view = 1;
SET allow_experimental_analyzer = 0;
CREATE TABLE metrics ENGINE = TimeSeries;
CREATE TABLE events (ts DateTime, id UInt64) ENGINE = MergeTree ORDER BY ts;
CREATE TABLE counts (c UInt64, w DateTime) ENGINE = MergeTree ORDER BY w;
CREATE WINDOW VIEW own ENGINE = Memory WATERMARK = STRICTLY_ASCENDING ALLOWED_LATENESS = INTERVAL '2' SECOND AS SELECT count() AS c, tumbleStart(w_id) AS w FROM events GROUP BY tumble(ts, INTERVAL '10' SECOND) AS w_id;
CREATE WINDOW VIEW forward TO counts INNER ENGINE = MergeTree ORDER BY tuple() AS SELECT count() AS c, tumbleStart(w_id) AS w FROM events GROUP BY tumble(ts, INTERVAL '10' SECOND) AS w_id;`)
	checkDumpRestores(t, d)
}

// TestDumpRestoresKeys does so for the tables that state their keys in another way
// than ORDER BY: in the arguments of an old MergeTree, or as a primary key only.
func TestDumpRestoresKeys(t *testing.T) {
	d := openTestDriver(t)
	d.db.SetMaxOpenConns(1)
	d.db.SetMaxIdleConns(1)
	execCorpus(t, d.db, `SET allow_deprecated_syntax_for_merge_tree = 1;
CREATE TABLE old (day Date, id UInt32, name String) ENGINE = MergeTree(day, (id, name), 8192);
CREATE TABLE old_sampled (day Date, id UInt32) ENGINE = MergeTree(day, intHash32(id), (id, intHash32(id)), 4096);
CREATE TABLE old_summing (day Date, id UInt32, c UInt64) ENGINE = SummingMergeTree(day, id, 8192, (c));
CREATE TABLE primary_only (id UInt32, name String) ENGINE = MergeTree PRIMARY KEY (id, name);
CREATE TABLE rocks (id UInt32, name String) ENGINE = EmbeddedRocksDB PRIMARY KEY id;`)
	source, err := d.SyncDatabase(context.Background())
	require.NoError(t, err)
	type keys struct{ sorting, primary []string }
	got := map[string]keys{}
	for _, table := range source.Schemas[0].Tables {
		k := keys{sorting: table.SortingKeys}
		for _, index := range table.Indexes {
			if index.Primary {
				k.primary = index.Expressions
			}
		}
		got[table.Name] = k
	}
	require.Equal(t, map[string]keys{
		"old":          {[]string{"id", "name"}, []string{"id", "name"}},
		"old_sampled":  {[]string{"id", "intHash32(id)"}, []string{"id", "intHash32(id)"}},
		"old_summing":  {[]string{"id"}, []string{"id"}},
		"primary_only": {[]string{"id", "name"}, []string{"id", "name"}},
		"rocks":        {nil, []string{"id"}},
	}, got)
	checkDumpRestores(t, d)
}

func checkDumpRestores(t *testing.T, d *Driver) {
	t.Helper()
	ctx := context.Background()
	source, dump := syncAndDump(t, d)
	stated := serverStatements(t, d)

	recreateDatabase(t, d, testcontainer.Database(t))
	_, err := d.Execute(ctx, dump, driver.ExecuteOptions{})
	require.NoError(t, err, "restoring the dump")

	if diff := cmp.Diff(stated, serverStatements(t, d)); diff != "" {
		t.Errorf("the restored database is stated otherwise (-source +restored):\n%s\nthe dump:\n%s", diff, dump)
	}
	restored, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	dropStorageTables(source)
	dropStorageTables(restored)
	if diff := cmp.Diff(source, restored, protocmp.Transform()); diff != "" {
		t.Errorf("the restored catalog differs from the source (-source +restored):\n%s", diff)
	}
}

// serverStatements returns the statement the server states for each object of
// the driver's database, by name, but for the tables it named itself.
func serverStatements(t *testing.T, d *Driver) map[string]string {
	t.Helper()
	rows, err := d.db.QueryContext(context.Background(), "SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() ORDER BY name")
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	stated := map[string]string{}
	for rows.Next() {
		var name, statement string
		require.NoError(t, rows.Scan(&name, &statement))
		if !storageTable.MatchString(name) {
			stated[name] = statement
		}
	}
	require.NoError(t, rows.Err())
	return stated
}

// dropStorageTables takes out the tables the server named itself, whose names a
// restore cannot repeat.
func dropStorageTables(database *metadatapb.DatabaseSchemaMetadata) {
	for _, schema := range database.Schemas {
		schema.Tables = slices.DeleteFunc(schema.Tables, func(table *metadatapb.TableMetadata) bool { return table.SkipDump })
	}
}

// TestDumpGaps holds what a dump cannot faithfully restore. Each gap fails here
// once it closes.
func TestDumpGaps(t *testing.T) {
	for _, gap := range []struct {
		// database names the gap's own database, and check reads the restored
		// one and fails if the gap has closed.
		name     string
		database string
		setup    []string
		check    func(t *testing.T, db *sql.DB, database string)
	}{
		{
			// The dump carries a database's objects, not the database: only
			// SHOW CREATE DATABASE states its engine and comment, and the
			// caller creates the database a restore goes into. A dump that
			// carried the CREATE DATABASE would either fail on the database
			// the restore already made or bring the comment back.
			name:     "the database itself",
			database: "omni_gap_database",
			setup: []string{
				"DROP DATABASE IF EXISTS `omni_gap_database`",
				"CREATE DATABASE `omni_gap_database` ENGINE = Atomic COMMENT 'a comment the dump leaves out'",
				"CREATE TABLE `omni_gap_database`.t (id UInt64) ENGINE = MergeTree ORDER BY id",
			},
			check: func(t *testing.T, db *sql.DB, database string) {
				t.Helper()
				var comment string
				require.NoError(t, db.QueryRowContext(context.Background(),
					"SELECT comment FROM system.databases WHERE name = ?", database).Scan(&comment))
				if comment != "" {
					t.Fatalf("the dump restored the database's comment %q; if the gap closed, remove it", comment)
				}
			},
		},
		{
			// A materialized view with its own engine has a table the server
			// named itself, ".inner_id.<uuid>", which the sync reads as a
			// table of the database. The dump leaves it out, since a restore
			// would otherwise carry a second one beside the view's own, so the
			// restored database's inner table is a name the source never had.
			name:     "a materialized view's inner table",
			database: "omni_gap_mv",
			setup: []string{
				"DROP DATABASE IF EXISTS `omni_gap_mv`",
				"CREATE DATABASE `omni_gap_mv`",
				"CREATE TABLE `omni_gap_mv`.src (id UInt64) ENGINE = MergeTree ORDER BY id",
				"CREATE MATERIALIZED VIEW `omni_gap_mv`.mv ENGINE = MergeTree ORDER BY id AS SELECT id FROM `omni_gap_mv`.src",
			},
			check: func(t *testing.T, db *sql.DB, database string) {
				t.Helper()
				// The source table and the view came back, and the view's new
				// inner table is the one the server named for this restore. A
				// dump that carried the source's inner table would leave two,
				// since the view makes one of its own.
				countTables(t, db, database, "name NOT LIKE '.%'", 2)
				countTables(t, db, database, "name LIKE '.%'", 1)
			},
		},
	} {
		t.Run(gap.name, func(t *testing.T) {
			ctx := context.Background()
			db := testcontainer.Open(t)
			defer func() { _ = db.Close() }()
			d := &Driver{db: db, databaseName: gap.database}
			for _, statement := range gap.setup {
				_, err := db.ExecContext(ctx, statement)
				require.NoError(t, err)
			}

			_, dumped := syncAndDump(t, d)
			recreateDatabase(t, d, gap.database)
			_, err := d.Execute(ctx, dumped, driver.ExecuteOptions{})
			require.NoError(t, err, "restoring the dump")
			gap.check(t, db, gap.database)
		})
	}
}

// countTables holds a database to n tables matching condition.
func countTables(t *testing.T, db *sql.DB, database, condition string, n int) {
	t.Helper()
	query := "SELECT count() FROM system.tables WHERE database = ? AND " + condition
	var got int
	require.NoError(t, db.QueryRowContext(context.Background(), query, database).Scan(&got))
	require.Equalf(t, n, got, "%s in %s", condition, database)
}

// recreateDatabase replaces database with an empty one of the same name, which
// is what a restore applies a dump to, and drops the row policies on it, which
// outlive the database.
func recreateDatabase(t *testing.T, d *Driver, name string) {
	t.Helper()
	ctx := context.Background()
	quote := chanalysis.Engine.QuoteIdentifier
	policies, err := d.getRowPolicies(ctx, name)
	require.NoError(t, err)
	statements := []string{
		"DROP DATABASE IF EXISTS " + quote(name),
		"CREATE DATABASE " + quote(name),
	}
	for _, policy := range policies {
		table := "*"
		if policy.Table != "" {
			table = quote(policy.Table)
		}
		statements = append(statements, "DROP ROW POLICY "+quote(policy.Name)+" ON "+quote(name)+"."+table)
	}
	for _, statement := range statements {
		if _, err := d.db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
}

// TestStorageTable holds the shape a dump leaves out: the server's own tables
// for an object, a materialized view's, a TimeSeries table's and a window view's,
// and not a name a user gave one.
func TestStorageTable(t *testing.T) {
	for _, table := range []struct {
		name  string
		owned bool
	}{
		{".inner_id.dedbe44b-c0d9-4414-831b-1e6b7b766089", true},
		{".inner_id.samples.dedbe44b-c0d9-4414-831b-1e6b7b766089", true},
		{".inner_id.recent_samples.dedbe44b-c0d9-4414-831b-1e6b7b766089", true},
		{".inner.dedbe44b-c0d9-4414-831b-1e6b7b766089", true},
		{".inner.target.dedbe44b-c0d9-4414-831b-1e6b7b766089", true},
		{".inner_id.notes", false},
		{".inner.notes", false},
		{".events", false},
		{".innerXid.events", false},
		{"events__", false},
		{"dedbe44b-c0d9-4414-831b-1e6b7b766089", false},
	} {
		require.Equal(t, table.owned, storageTable.MatchString(table.name), table.name)
	}
}
