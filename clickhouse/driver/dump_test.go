package driver

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/clickhouse/internal/testcontainer"
	"github.com/bytebase/omni/driver"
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

// TestDump writes the corpus's DDL as the server states it and holds it to
// testdata/dump/database.sql.
func TestDump(t *testing.T) {
	d := openTestDriver(t)
	execCorpus(t, d.db, dumpCorpus(t))

	var dumped strings.Builder
	require.NoError(t, d.Dump(context.Background(), &dumped, nil))

	golden := filepath.Join("testdata", "dump", "database.sql")
	if *update {
		require.NoError(t, os.WriteFile(golden, []byte(dumped.String()), 0o644))
		return
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), dumped.String())
}

// TestDumpRestores writes the restorable corpus, dumps it, drops the database,
// applies the dump to a database of the same name, and syncs again. A dump the
// server refuses, or one that loses an attribute the sync read, fails here.
func TestDumpRestores(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	execCorpus(t, d.db, restorable(dumpCorpus(t)))

	source, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	before := proto.Clone(source)
	var dump strings.Builder
	require.NoError(t, d.Dump(ctx, &dump, source))
	require.True(t, proto.Equal(before, source), "Dump mutated its input metadata")

	recreateDatabase(t, d, testcontainer.Database(t))
	_, err = d.Execute(ctx, dump.String(), driver.ExecuteOptions{})
	require.NoError(t, err, "restoring the dump")

	restored, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	if diff := cmp.Diff(source, restored, protocmp.Transform()); diff != "" {
		t.Errorf("the restored catalog differs from the source (-source +restored):\n%s", diff)
	}

	// The sync reads no row policy, so the restored database's dump holds them
	// to the source's, with every object beside them.
	var again strings.Builder
	require.NoError(t, d.Dump(ctx, &again, restored))
	require.Equal(t, dump.String(), again.String(), "the restored database's dump differs from the source's")
}

// TestDumpRowPoliciesDenied holds a dump by a login that may read the database's
// tables but not its row policies: every object, and a comment that says the
// policies are left out.
func TestDumpRowPoliciesDenied(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	database := testcontainer.Database(t)
	execCorpus(t, d.db, `CREATE TABLE t (id UInt64) ENGINE = MergeTree ORDER BY id;
CREATE ROW POLICY hidden ON t USING id > 0 TO ALL;
CREATE USER omni_no_policies IDENTIFIED WITH no_password;
GRANT SELECT, SHOW ON `+dumpIdentifier(database)+`.* TO omni_no_policies;
GRANT SELECT ON system.tables TO omni_no_policies;`)
	impersonate(t, d, "omni_no_policies")

	var dumped strings.Builder
	require.NoError(t, d.Dump(ctx, &dumped, nil))
	require.Contains(t, dumped.String(), "CREATE TABLE "+database+".t\n")
	require.Contains(t, dumped.String(), "-- Row policies are left out")
	require.NotContains(t, dumped.String(), "hidden")
}

// TestDumpMissing holds a database the server does not have to driver.ErrNotFound:
// a dump is a read of the database it names, not a sync that reports an empty
// schema.
func TestDumpMissing(t *testing.T) {
	db := testcontainer.OpenMissingDatabase(t, "omni_missing")
	defer func() { _ = db.Close() }()

	var dumped strings.Builder
	err := (&Driver{db: db, databaseName: "omni_missing"}).Dump(context.Background(), &dumped, nil)
	require.ErrorIs(t, err, driver.ErrNotFound)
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

			var dumped strings.Builder
			require.NoError(t, d.Dump(ctx, &dumped, nil))

			recreateDatabase(t, d, gap.database)
			_, err := d.Execute(ctx, dumped.String(), driver.ExecuteOptions{})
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
	conn, err := d.db.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()
	statements := []string{
		"DROP DATABASE IF EXISTS " + dumpIdentifier(name),
		"CREATE DATABASE " + dumpIdentifier(name),
	}
	policies, denied, err := dumpRowPolicies(ctx, conn, name)
	require.NoError(t, err)
	require.False(t, denied)
	for _, p := range policies {
		statements = append(statements, "DROP ROW POLICY "+p.target)
	}
	for _, statement := range statements {
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
}

// TestDumpStorageTablePattern holds the shape the dump leaves out: the server's
// own tables for an object, a materialized view's and a TimeSeries table's, and
// not a name a user gave one.
func TestDumpStorageTablePattern(t *testing.T) {
	pattern, err := regexp.Compile(dumpStorageTablePattern)
	require.NoError(t, err)
	for _, table := range []struct {
		name  string
		owned bool
	}{
		{".inner_id.dedbe44b-c0d9-4414-831b-1e6b7b766089", true},
		{".inner_id.samples.dedbe44b-c0d9-4414-831b-1e6b7b766089", true},
		{".inner_id.recent_samples.dedbe44b-c0d9-4414-831b-1e6b7b766089", true},
		{".inner_id.notes", false},
		{".events", false},
		{".innerXid.events", false},
		{"events__", false},
		{"dedbe44b-c0d9-4414-831b-1e6b7b766089", false},
	} {
		require.Equal(t, table.owned, pattern.MatchString(table.name), table.name)
	}
}

// TestDumpASTRelations holds the AST node shapes the order reads: a relation is
// a node of its own, a name the server writes with a line break continues on the
// lines after it, and a string literal that spells the marker is not a node.
func TestDumpASTRelations(t *testing.T) {
	const ast = "CreateQuery db a_top (children 2)\n" +
		" ExpressionList (children 1)\n" +
		"  Literal " + "\u0060" + "TableIdentifier db.mv_base" + "\u0060" + "\n" +
		"  Literal TableIdentifier db.mv_base\n" +
		"  TableIdentifier db.mv_base\n" +
		"  TableIdentifier db.a_top extra\n" +
		"  TableIdentifier db.z (alias zz)\n" +
		"  TableIdentifier db.nl\nmv\n" +
		" ViewTargets\n"
	require.Equal(t, []string{"db.mv_base", "db.a_top extra", "db.z", "db.nl\nmv"}, dumpASTRelations(ast))

	// A relation the statement writes without its database is the session's.
	definitions := map[string]*dumpObject{
		"mv_base": {name: "mv_base"},
		"a_top":   {name: "a_top"},
		"odd":     {name: "odd"},
		"nl\nmv":  {name: "nl\nmv"},
	}
	require.Equal(t, []string{"mv_base"}, dumpASTReads("\n  TableIdentifier db.mv_base\n", "db", "a_top", definitions))
	require.Equal(t, []string{"mv_base"}, dumpASTReads("\n  TableIdentifier mv_base\n", "db", "a_top", definitions))
}

// TestDumpDictionaryTableReads holds what a table on the Dictionary engine reads:
// the clauses that state it, and not a comment that spells an object's name.
func TestDumpDictionaryTableReads(t *testing.T) {
	byName := map[string]*dumpObject{
		"d":       {name: "d", stmt: "CREATE DICTIONARY db.d\n(\n    `id` UInt64\n)\nPRIMARY KEY id\nSOURCE(CLICKHOUSE(TABLE 'v_src' DB 'db'))\nLIFETIME(MIN 0 MAX 300)\nLAYOUT(FLAT())"},
		"dt":      {name: "dt", stmt: "CREATE TABLE db.dt\n(\n    `id` UInt64\n)\nCOMMENT 'a_mv'\nENGINE = Dictionary('db.d')"},
		"v_src":   {name: "v_src"},
		"a_mv":    {name: "a_mv"},
		"dt_user": {name: "dt_user", stmt: "CREATE TABLE db.dt_user\n(\n    `id` UInt64\n)\nENGINE = MergeTree ORDER BY id"},
	}
	require.Equal(t, []string{"v_src"}, dumpDictionaryTableReads(byName["dt"], "db", byName))
	require.Empty(t, dumpDictionaryTableReads(byName["dt_user"], "db", byName))

	// A name the server escapes, in the ENGINE argument and in the source, is
	// decoded before it is looked up.
	byName["d'ict"] = &dumpObject{name: "d'ict", stmt: "CREATE DICTIONARY db.`d'ict`\n(\n    `id` UInt64\n)\nPRIMARY KEY id\nSOURCE(CLICKHOUSE(TABLE 'v\\\\src'))\nLAYOUT(FLAT())"}
	byName["v\\src"] = &dumpObject{name: "v\\src"}
	byName["escaped"] = &dumpObject{name: "escaped", stmt: "CREATE TABLE db.escaped\n(\n    `id` UInt64\n)\nENGINE = Dictionary('db.d\\'ict')"}
	require.Equal(t, []string{"v\\src"}, dumpDictionaryTableReads(byName["escaped"], "db", byName))

	// A dictionary qualified with another database is not this one's, whatever
	// it is called here.
	byName["foreign"] = &dumpObject{name: "foreign", stmt: "CREATE TABLE db.foreign\n(\n    `id` UInt64\n)\nENGINE = Dictionary('other.d')"}
	require.Empty(t, dumpDictionaryTableReads(byName["foreign"], "db", byName))

	// A query the rendering writes after INVALIDATE_QUERY is the one that reads.
	byName["inv"] = &dumpObject{name: "inv", stmt: "CREATE DICTIONARY db.inv\n(\n    `id` UInt64\n)\nPRIMARY KEY id\nSOURCE(CLICKHOUSE(INVALIDATE_QUERY 'SELECT 1' QUERY 'SELECT id FROM db.a_mv'))\nLAYOUT(FLAT())"}
	byName["inv_table"] = &dumpObject{name: "inv_table", stmt: "CREATE TABLE db.inv_table\n(\n    `id` UInt64\n)\nENGINE = Dictionary('db.inv')"}
	query, ok := dumpDictionarySourceQuery(byName["inv_table"], "db", byName)
	require.True(t, ok)
	require.Equal(t, "SELECT id FROM db.a_mv", query)

	// Another source's query is written for another database, and a remote
	// ClickHouse source's names its own tables: neither is sent to this one's
	// parser, and neither is a read here.
	for _, source := range []struct {
		name string
		stmt string
	}{
		{"fq", "CREATE DICTIONARY db.fq\n(\n    `id` UInt64\n)\nPRIMARY KEY id\nSOURCE(MYSQL(QUERY 'SELECT id FROM db.a_mv'))\nLAYOUT(FLAT())"},
		{"remote", "CREATE DICTIONARY db.remote\n(\n    `id` UInt64\n)\nPRIMARY KEY id\nSOURCE(CLICKHOUSE(HOST 'other.example.com' PORT 9000 TABLE 'a_mv'))\nLAYOUT(FLAT())"},
		{"elsewhere", "CREATE DICTIONARY db.elsewhere\n(\n    `id` UInt64\n)\nPRIMARY KEY id\nSOURCE(CLICKHOUSE(QUERY 'SELECT id FROM db.a_mv' DB 'other'))\nLAYOUT(FLAT())"},
	} {
		byName[source.name] = &dumpObject{name: source.name, stmt: source.stmt}
		table := source.name + "_table"
		byName[table] = &dumpObject{name: table, stmt: "CREATE TABLE db." + table + "\n(\n    `id` UInt64\n)\nENGINE = Dictionary('db." + source.name + "')"}
		_, ok := dumpDictionarySourceQuery(byName[table], "db", byName)
		require.False(t, ok, source.name)
		require.Empty(t, dumpDictionaryTableReads(byName[table], "db", byName), source.name)
	}
}

// TestDumpViewTargetReads holds the TO clause a materialized view writes, which
// the AST states without its target.
func TestDumpViewTargetReads(t *testing.T) {
	definitions := map[string]*dumpObject{
		"target": {name: "target"},
		"a.b":    {name: "a.b"},
	}
	for _, statement := range []struct {
		stmt string
		read string
	}{
		{"CREATE MATERIALIZED VIEW db.mv TO db.target\n(\n    `id` UInt64\n)\nAS SELECT id FROM db.src", "target"},
		{"CREATE MATERIALIZED VIEW db.mv TO db.`a.b`\n(\n    `id` UInt64\n)\nAS SELECT id FROM db.src", "a.b"},
		{"CREATE MATERIALIZED VIEW db.mv (\n    `id` UInt64\n)\nENGINE = MergeTree ORDER BY id AS SELECT id FROM db.src", ""},
	} {
		require.Equal(t, statements(statement.read), dumpViewTargetReads(statement.stmt, "db", definitions))
	}
}

// statements is the list a single read makes, and none for no read.
func statements(read string) []string {
	if read == "" {
		return nil
	}
	return []string{read}
}

// TestDumpMayRead holds which statements the dump parses for what they read.
func TestDumpMayRead(t *testing.T) {
	definitions := map[string]*dumpObject{"v_self": {}, "v_other": {}}
	for _, tc := range []struct {
		statement string
		want      bool
	}{
		{"CREATE VIEW db.v_self AS SELECT 1 FROM db.t", false},
		{"CREATE VIEW db.v_self AS SELECT 1 FROM db.v_other", true},
		{"CREATE VIEW db.v_self AS SELECT 1 FROM db.`v_other`", true},
	} {
		require.Equal(t, tc.want, dumpMayRead("v_self", tc.statement, definitions), tc.statement)
	}
	definitions["v\nother"] = &dumpObject{}
	require.True(t, dumpMayRead("v_self", "CREATE VIEW db.v_self AS SELECT 1 FROM db.`v\\nother`", definitions))
}
