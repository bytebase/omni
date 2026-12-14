package driver

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	mysqlanalysis "github.com/bytebase/omni/mysql/analysis"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
)

// mysql57Database is the database every step of TestMySQL57Outputs creates
// anew, so that a schema synced in one step and restored in another compares
// object by object under one name.
const mysql57Database = "omni_mysql57"

// mysql57Backups holds the prior-backup tables.
const mysql57Backups = "omni_mysql57_backup"

// TestMySQL57Outputs runs the SQL omni writes for MySQL on MySQL 5.7.16, the
// oldest release Bytebase supports, and holds each output to what that
// server does with it. testdata/mysql57/corpus.sql is a schema 5.7 holds,
// and changes.sql takes it to a second version; both are created and synced
// on 5.7.16. Each output that writes a schema runs, statement by statement as
// Execute splits it, in a new database (a migration between the versions, in
// one holding the first), and the database must then sync as the schema the
// output was written for. The EXPLAIN statements omni writes for a corpus of
// queries, its prior-backup, backup-comment and restore statements for a
// corpus of DML scripts, and its CREATE DATABASE must run.
//
// Every failure is an entry of mysql57Gaps: a refused statement with the
// server's error, an object that synced differently, or an output omni
// refused to write. A case passes only while it fails exactly as its entries
// say, so an entry cannot hide another failure or outlive its gap.
func TestMySQL57Outputs(t *testing.T) {
	ctx := context.Background()
	corpus := readMySQL57(t, "corpus.sql")
	changes := readMySQL57(t, "changes.sql")
	gaps := newMySQL57Book(t)

	// The second version is synced first: every step recreates the database.
	d := openTestDriver(t, testcontainer.MySQL57, mysql57Database)
	execCorpus(t, d.db, corpus+"\n\n"+changes)
	v2 := syncMySQL57(t, d)
	v2Server := serverDefinitions(t, d)

	d = openTestDriver(t, testcontainer.MySQL57, mysql57Database)
	instance, err := d.SyncInstance(ctx)
	if err != nil {
		t.Fatalf("SyncInstance on 5.7.16: %v", err)
	}
	if instance.Version != "5.7.16" {
		t.Fatalf("SyncInstance records version %q, want 5.7.16", instance.Version)
	}
	empty := syncMySQL57(t, d)
	execCorpus(t, d.db, corpus)
	v1 := syncMySQL57(t, d)
	v1Server := serverDefinitions(t, d)

	for _, out := range mysql57SchemaOutputs(ctx, instance.Version, empty, v1, v2) {
		out.wantServer = v1Server
		if out.want == v2 {
			out.wantServer = v2Server
		}
		t.Run(out.name, func(t *testing.T) {
			gaps.check(t, runSchemaOutput(t, corpus, out))
		})
	}

	d = openTestDriver(t, testcontainer.MySQL57, mysql57Database)
	execCorpus(t, d.db, corpus)
	execCorpus(t, d.db, readMySQL57(t, "data.sql"))
	for _, q := range mysql57Queries {
		formats := []struct {
			name   string
			format analysis.ExplainFormat
		}{{"default", analysis.ExplainFormatDefault}, {"text", analysis.ExplainFormatText}, {"json", analysis.ExplainFormatJSON}}
		for _, f := range formats {
			t.Run("explain/"+q.name+"/"+f.name, func(t *testing.T) {
				text, err := mysqlanalysis.Engine.Explain(q.statement, f.format)
				if err != nil {
					gaps.check(t, []mysql57Failure{{"(Explain)", err.Error()}})
					return
				}
				gaps.check(t, runQuery(ctx, d, text))
			})
		}
		// The driver's JSON plan, which sets the plan's format version where
		// the server has one.
		if !q.describes {
			t.Run("explain/"+q.name+"/explain_json", func(t *testing.T) {
				var failures []mysql57Failure
				if _, err := d.ExplainJSON(ctx, q.statement); err != nil {
					failures = append(failures, mysql57Failure{"(ExplainJSON) " + q.statement, mysql57Error(err)})
				}
				gaps.check(t, failures)
			})
		}
		if q.estimate {
			t.Run("explain/"+q.name+"/count_affected_rows", func(t *testing.T) {
				var failures []mysql57Failure
				if _, err := d.CountAffectedRows(ctx, q.statement); err != nil {
					failures = append(failures, mysql57Failure{"(CountAffectedRows) " + q.statement, mysql57Error(err)})
				}
				gaps.check(t, failures)
			})
		}
		if q.dml {
			t.Run("explain/"+q.name+"/dry_run", func(t *testing.T) {
				var failures []mysql57Failure
				if err := d.Explain(ctx, q.statement); err != nil {
					failures = append(failures, mysql57Failure{"(Explain) " + q.statement, mysql57Error(err)})
				}
				gaps.check(t, failures)
			})
			continue
		}
		// The SQL editor runs a query under a result limit.
		t.Run("limit/"+q.name, func(t *testing.T) {
			gaps.check(t, runQuery(ctx, d, mysqlanalysis.StatementWithResultLimit(q.statement, 2)))
		})
	}

	testcontainer.Reset(t, testcontainer.MySQL57, func(ctx context.Context, db *sql.DB) error {
		for _, stmt := range []string{"DROP DATABASE IF EXISTS " + mysql57Backups, "CREATE DATABASE " + mysql57Backups} {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	})
	catalog := analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{mysql57Database}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if name != mysql57Database {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: v1}, nil
		},
	}
	for i, c := range mysql57BackupCases {
		t.Run("backup/"+c.name, func(t *testing.T) {
			gaps.check(t, runBackup(ctx, t, d, catalog, fmt.Sprintf("_%d_", i+1), c.script))
		})
	}

	for _, c := range mysql57CreateDatabases {
		t.Run("create_database/"+c.name, func(t *testing.T) {
			gaps.check(t, runCreateDatabase(ctx, t, c.request))
		})
	}
}

// mysql57Output is one output omni writes a schema in, and the database it
// must leave.
type mysql57Output struct {
	name string
	// onV1 runs the output in a database holding corpus.sql, as a migration
	// from it runs; otherwise the database is new.
	onV1 bool
	// unordered runs the statements as a set, as the files of a multi-file
	// SDL are: a statement the server refused runs again while one more runs.
	unordered bool
	// want is the schema the database must sync as afterwards, on the
	// objects view keeps.
	want *metadatapb.DatabaseSchemaMetadata
	view func(*metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata
	// wantServer is the server's own text of want's objects
	// (serverDefinitions).
	wantServer map[string]string
	// refused is the error with which omni refuses to write the output, by
	// design; "" when it writes one.
	refused string
	render  func() (string, error)
}

// mysql57SchemaOutputs are the outputs of a synced schema omni writes for
// MySQL: the dump and the database definition (Definer's, as SDL too), the
// multi-file SDL, each object's definition, and the metadata and SDL
// migrations, from an empty database and from the first version to the
// second, asked for the server's version as the sync records it and for an
// unknown one.
func mysql57SchemaOutputs(ctx context.Context, version string, empty, v1, v2 *metadatapb.DatabaseSchemaMetadata) []mysql57Output {
	definitions := mysqlanalysis.Engine.Definitions()
	sdl := func(m *metadatapb.DatabaseSchemaMetadata) (string, error) {
		return definitions.Database(m, analysis.DefinitionOptions{SDLFormat: true})
	}
	files := func(m *metadatapb.DatabaseSchemaMetadata) (string, error) {
		fs, err := definitions.MultiFile(m)
		slices.SortFunc(fs, func(a, b analysis.SDLFile) int { return strings.Compare(a.Path, b.Path) })
		var texts []string
		for _, f := range fs {
			texts = append(texts, f.Text)
		}
		return strings.Join(texts, "\n"), err
	}
	outputs := []mysql57Output{
		{name: "dump", want: v1, render: func() (string, error) {
			var b strings.Builder
			err := (&Driver{}).Dump(ctx, &b, v1)
			return b.String(), err
		}},
		{name: "definition", want: v1, render: func() (string, error) { return definitions.Database(v1, analysis.DefinitionOptions{}) }},
		{name: "sdl", want: v1, render: func() (string, error) { return sdl(v1) }},
		{name: "multi_file", want: v1, unordered: true, render: func() (string, error) { return files(v1) }},
		{name: "objects", want: v1, unordered: true, view: withoutTriggersAndEvents, render: func() (string, error) { return objectDefinitions(v1) }},
	}
	versions := []struct{ name, version string }{{version, version}, {"unknown", ""}}
	for _, v := range versions {
		migration := func(from, to *metadatapb.DatabaseSchemaMetadata) func() (string, error) {
			return func() (string, error) {
				return mysqlanalysis.Engine.MetadataMigration(ctx, analysis.MetadataMigrationRequest{
					From:          &analysis.Database{Name: mysql57Database, Metadata: from},
					To:            &analysis.Database{Name: mysql57Database, Metadata: to},
					EngineVersion: v.version,
				})
			}
		}
		outputs = append(outputs,
			mysql57Output{name: "metadata_migration/from_empty/" + v.name, want: v1, render: migration(empty, v1)},
			mysql57Output{name: "metadata_migration/v1_to_v2/" + v.name, onV1: true, want: v2, render: migration(v1, v2)},
		)
		declarative := func(from, to *metadatapb.DatabaseSchemaMetadata, target func(*metadatapb.DatabaseSchemaMetadata) (string, error)) func() (string, error) {
			return func() (string, error) {
				source, err := sdl(from)
				if err != nil {
					return "", err
				}
				text, err := target(to)
				if err != nil {
					return "", err
				}
				return mysqlanalysis.Engine.SDLMigration(ctx, analysis.SDLMigrationRequest{
					Source:        source,
					Target:        text,
					Current:       &analysis.Database{Name: mysql57Database, Metadata: from},
					EngineVersion: v.version,
				})
			}
		}
		// The declarative path refuses a server before 8.0 by design
		// (unsupportedSDLVersion).
		refused := ""
		if v.version != "" {
			refused = "declarative schema change requires MySQL 8.0 or later, but this instance runs MySQL " + v.version
		}
		outputs = append(outputs,
			mysql57Output{name: "sdl_migration/from_empty/" + v.name, want: v1, refused: refused, render: declarative(empty, v1, sdl)},
			mysql57Output{name: "sdl_migration/v1_to_v2/" + v.name, onV1: true, want: v2, refused: refused, render: declarative(v1, v2, sdl)},
			mysql57Output{name: "sdl_migration/v1_to_v2_files/" + v.name, onV1: true, want: v2, refused: refused, render: declarative(v1, v2, files)},
		)
	}
	return outputs
}

// objectDefinitions writes each table's, view's, function's and procedure's
// definition, as Definer writes one object; MySQL's Definer writes none of a
// trigger or an event.
func objectDefinitions(m *metadatapb.DatabaseSchemaMetadata) (string, error) {
	definitions := mysqlanalysis.Engine.Definitions()
	var texts []string
	for _, s := range m.GetSchemas() {
		for _, table := range s.GetTables() {
			text, err := definitions.Table(s.GetName(), table, nil)
			if err != nil {
				return "", fmt.Errorf("table %s: %w", table.GetName(), err)
			}
			texts = append(texts, text)
		}
		for _, function := range s.GetFunctions() {
			text, err := definitions.Function(s.GetName(), function)
			if err != nil {
				return "", fmt.Errorf("function %s: %w", function.GetName(), err)
			}
			texts = append(texts, text)
		}
		for _, procedure := range s.GetProcedures() {
			text, err := definitions.Procedure(s.GetName(), procedure)
			if err != nil {
				return "", fmt.Errorf("procedure %s: %w", procedure.GetName(), err)
			}
			texts = append(texts, text)
		}
		for _, view := range s.GetViews() {
			text, err := definitions.View(s.GetName(), view)
			if err != nil {
				return "", fmt.Errorf("view %s: %w", view.GetName(), err)
			}
			texts = append(texts, text)
		}
	}
	return strings.Join(texts, "\n"), nil
}

// withoutTriggersAndEvents returns m without what no object definition
// writes.
func withoutTriggersAndEvents(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	m = proto.CloneOf(m)
	for _, s := range m.Schemas {
		s.Events = nil
		for _, table := range s.Tables {
			table.Triggers = nil
		}
	}
	return m
}

// runSchemaOutput writes out, runs it in a new database of 5.7.16 (holding
// corpus first for a migration from it), and syncs the database. It returns
// what omni refused, what the server refused, and each object that synced
// differently from out.want.
func runSchemaOutput(t *testing.T, corpus string, out mysql57Output) []mysql57Failure {
	t.Helper()
	text, err := out.render()
	if out.refused != "" {
		if err == nil || err.Error() != out.refused {
			t.Fatalf("omni writes the output for 5.7.16 (error %v), which it refuses by design with %q:\n%s", err, out.refused, text)
		}
		return nil
	}
	if err != nil {
		return []mysql57Failure{{"(omni)", err.Error()}}
	}
	d := openTestDriver(t, testcontainer.MySQL57, mysql57Database)
	if out.onV1 {
		execCorpus(t, d.db, corpus)
	}
	failures := applyMySQL57(t, d, text, out.unordered)
	if _, err := d.db.ExecContext(context.Background(), "SET sql_mode = DEFAULT"); err != nil {
		t.Fatal(err)
	}
	restored, err := d.SyncDatabase(context.Background())
	if err != nil {
		return append(failures, mysql57Failure{"(sync)", err.Error()})
	}
	view := out.view
	if view == nil {
		view = func(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata { return m }
	}
	diffs := objectDiffs(view(out.want), view(restored))
	failures = append(failures, diffs...)
	failures = append(failures, serverDiffs(out.wantServer, serverDefinitions(t, d), out.view != nil, diffs)...)
	if len(failures) > 0 {
		t.Logf("output:\n%s", text)
	}
	return failures
}

// applyMySQL57 runs text on d's connection statement by statement, as
// Execute splits it, and returns each statement the server refused.
func applyMySQL57(t *testing.T, d *Driver, text string, unordered bool) []mysql57Failure {
	t.Helper()
	commands := splitCommands(text)
	for {
		var failures []mysql57Failure
		var again []string
		for _, c := range commands {
			if _, err := d.db.ExecContext(context.Background(), c.Text); err != nil {
				failures = append(failures, mysql57Failure{withoutLeadingComments(c.Text), mysql57Error(err)})
				again = append(again, c.Text)
			}
		}
		if !unordered || len(again) == 0 || len(again) == len(commands) {
			return failures
		}
		commands = commands[:0]
		for _, text := range again {
			commands = append(commands, driver.Command{Text: text})
		}
	}
}

// withoutLeadingComments returns text from its first line that is not a
// "--" comment.
func withoutLeadingComments(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for len(lines) > 1 && strings.HasPrefix(strings.TrimSpace(lines[0]), "--") {
		lines = lines[1:]
	}
	return strings.Join(lines, "\n")
}

// runQuery runs text and reads every row it returns.
func runQuery(ctx context.Context, d *Driver, text string) []mysql57Failure {
	rows, err := d.db.QueryContext(ctx, text)
	if err != nil {
		return []mysql57Failure{{text, mysql57Error(err)}}
	}
	defer rows.Close()
	for rows.Next() {
	}
	if err := rows.Err(); err != nil {
		return []mysql57Failure{{text, mysql57Error(err)}}
	}
	return nil
}

// mysql57Queries are the statements EXPLAIN plans, each one 5.7.16 runs.
var mysql57Queries = []struct {
	name, statement string
	// dml marks a statement the driver's dry run takes, and the SQL editor
	// runs without a result limit.
	dml bool
	// estimate marks a statement whose plan states the rows it changes, which
	// the driver's row estimate reads. The plan of an INSERT or REPLACE of
	// VALUES states none on 8.0.46 either.
	estimate bool
	// describes marks a statement that plans nothing: the driver's JSON plan
	// reads a plan, on any server.
	describes bool
}{
	{name: "point", statement: "SELECT * FROM accounts WHERE id = 1"},
	{name: "join_group", statement: "SELECT a.id, COUNT(o.id) FROM accounts a LEFT JOIN orders o ON o.account_id = a.id GROUP BY a.id"},
	{name: "union_limit", statement: "SELECT id FROM orders UNION SELECT id FROM legacy_latin ORDER BY id LIMIT 5"},
	{name: "derived", statement: "SELECT * FROM (SELECT id, total FROM orders) d WHERE d.total > 1"},
	{name: "in_subquery", statement: "SELECT id FROM accounts WHERE id IN (SELECT account_id FROM orders)"},
	{name: "hint_view", statement: "SELECT /*+ MAX_EXECUTION_TIME(1000) */ * FROM v_order_totals"},
	{name: "fulltext", statement: "SELECT id FROM accounts WHERE MATCH (bio) AGAINST ('bio')"},
	{name: "partition", statement: "SELECT * FROM metrics_range PARTITION (p0) WHERE val > 0"},
	{name: "for_update", statement: "SELECT id FROM orders WHERE total > 1 FOR UPDATE"},
	{name: "explain_given", statement: "EXPLAIN SELECT id FROM orders"},
	{name: "explain_json_given", statement: "EXPLAIN FORMAT=JSON SELECT id FROM orders"},
	{name: "describe", statement: "DESCRIBE accounts", describes: true},
	{name: "update", statement: "UPDATE orders SET total = total + 1 WHERE id = 1", dml: true, estimate: true},
	{name: "delete", statement: "DELETE FROM t_keyless WHERE id = 99", dml: true, estimate: true},
	{name: "delete_order_limit", statement: "DELETE FROM legacy_latin WHERE id > 200 ORDER BY id LIMIT 1", dml: true, estimate: true},
	{name: "insert_select", statement: "INSERT INTO trig_log (id) SELECT id FROM trig_t", dml: true, estimate: true},
	{name: "insert_values", statement: "INSERT INTO trig_log (id) VALUES (7), (8)", dml: true},
	{name: "replace", statement: "REPLACE INTO trig_log VALUES (1)", dml: true},
	{name: "update_join", statement: "UPDATE orders o JOIN accounts a ON a.id = o.account_id SET o.total = 0 WHERE a.id = 99", dml: true, estimate: true},
	{name: "delete_join", statement: "DELETE o FROM orders o JOIN accounts a ON a.id = o.account_id WHERE a.id = 99", dml: true, estimate: true},
}

// mysql57BackupCases are DML scripts prior backup backs up, each one 5.7.16
// runs.
var mysql57BackupCases = []struct{ name, script string }{
	{"update", "UPDATE accounts SET balance = balance + 1 WHERE id = 1"},
	{"delete_order_limit", "DELETE FROM legacy_latin WHERE id > 100 ORDER BY id DESC LIMIT 1"},
	{"two_statements", "UPDATE metrics_hash SET val = 0 WHERE id = 1; UPDATE metrics_hash SET val = 5 WHERE id = 2"},
	{"update_join", "UPDATE `back``tick` b JOIN metrics_hash m ON m.id = b.id SET b.`c``ol` = m.val WHERE m.id = 1"},
	{"keyless", "DELETE FROM t_keyless WHERE id = 1"},
	{"outer_join", "DELETE b FROM metrics_hash m LEFT JOIN `back``tick` b ON b.id = m.id WHERE m.id = 3"},
	{"comment", "DELETE /* note */ FROM t_keyless WHERE a = 2"},
	{"partitioned", "UPDATE metrics_range SET val = val + 1 WHERE ts < 100"},
	{"latin", "UPDATE legacy_latin SET name = 'z', ts = ts WHERE id = 101"},
}

// runBackup backs up script's DML, runs the backup, comments the backup table,
// runs script, and runs the restore of each backup.
func runBackup(ctx context.Context, t *testing.T, d *Driver, catalog analysis.Catalog, prefix, script string) []mysql57Failure {
	t.Helper()
	backups, err := mysqlanalysis.Engine.Backups(ctx, analysis.BackupRequest{
		DefaultDatabase: mysql57Database,
		SourceDatabase:  mysql57Database,
		BackupDatabase:  mysql57Backups,
		TablePrefix:     prefix,
		Version:         "5.7.16",
		Catalog:         catalog,
	}, script)
	if err != nil {
		return []mysql57Failure{{"(Backups)", err.Error()}}
	}
	if len(backups) == 0 {
		t.Fatalf("no backup of %s", script)
	}
	var failures []mysql57Failure
	for _, backup := range backups {
		failures = append(failures, applyMySQL57(t, d, backup.Statement, false)...)
		comment, err := mysqlanalysis.Engine.BackupComment(analysis.BackupCommentRequest{
			BackupDatabase: mysql57Backups,
			BackupTable:    backup.BackupTable,
			Label:          "issue 1",
			SourceDatabase: mysql57Database,
			SourceTable:    backup.SourceTable,
		})
		if err != nil {
			failures = append(failures, mysql57Failure{"(BackupComment)", err.Error()})
			continue
		}
		failures = append(failures, applyMySQL57(t, d, comment, false)...)
	}
	for _, c := range splitCommands(script) {
		if _, err := d.db.ExecContext(ctx, c.Text); err != nil {
			t.Fatalf("the script's own %s: %v", c.Text, err)
		}
	}
	for _, backup := range backups {
		restore, err := mysqlanalysis.Engine.RestoreSQL(ctx, analysis.RestoreRequest{
			Script:         script,
			SourceDatabase: mysql57Database,
			SourceTable:    backup.SourceTable,
			BackupDatabase: mysql57Backups,
			BackupTable:    backup.BackupTable,
			Start:          backup.Start,
			End:            backup.End,
			Catalog:        catalog,
		})
		if err != nil {
			failures = append(failures, mysql57Failure{"(RestoreSQL)", err.Error()})
			continue
		}
		failures = append(failures, applyMySQL57(t, d, restore, false)...)
	}
	return failures
}

// mysql57CreateDatabases are databases Bytebase asks omni to create: with
// Bytebase's own default character set and collation for MySQL, with 5.7's
// server default, under a name that needs quoting, and under
// lower_case_table_names=1.
var mysql57CreateDatabases = []struct {
	name    string
	request analysis.CreateDatabaseRequest
}{
	{"bytebase_default", analysis.CreateDatabaseRequest{Name: "omni_mysql57_created", CharacterSet: "utf8mb4", Collation: "utf8mb4_general_ci"}},
	{"server_default", analysis.CreateDatabaseRequest{Name: "omni_mysql57_created", CharacterSet: "latin1", Collation: "latin1_swedish_ci"}},
	{"quoted", analysis.CreateDatabaseRequest{Name: "omni_mysql57 `created`", CharacterSet: "utf8mb4", Collation: "utf8mb4_unicode_ci"}},
	{"folded", analysis.CreateDatabaseRequest{Name: "Omni_MySQL57_Created", CharacterSet: "utf8", Collation: "utf8_bin", LowerCaseTableNames: 1}},
}

// runCreateDatabase runs the CREATE DATABASE omni writes for request and reads
// the database's character set and collation back.
func runCreateDatabase(ctx context.Context, t *testing.T, request analysis.CreateDatabaseRequest) []mysql57Failure {
	t.Helper()
	name, script, err := mysqlanalysis.Engine.CreateDatabase(request)
	if err != nil {
		return []mysql57Failure{{"(CreateDatabase)", err.Error()}}
	}
	testcontainer.Reset(t, testcontainer.MySQL57, func(ctx context.Context, db *sql.DB) error {
		_, err := db.ExecContext(ctx, "DROP DATABASE IF EXISTS "+quoteBacktick(name))
		return err
	})
	db := testcontainer.OpenRoot(t, testcontainer.Options{Role: testcontainer.MySQL57})
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.ExecContext(ctx, script); err != nil {
		return []mysql57Failure{{script, mysql57Error(err)}}
	}
	var charset, collation string
	if err := db.QueryRowContext(ctx, "SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?", name).Scan(&charset, &collation); err != nil {
		t.Fatalf("read %s back: %v", name, err)
	}
	var failures []mysql57Failure
	if charset != request.CharacterSet || collation != request.Collation {
		failures = append(failures, mysql57Failure{script, fmt.Sprintf("the database is %s %s", charset, collation)})
	}
	if _, err := db.ExecContext(ctx, "DROP DATABASE "+quoteBacktick(name)); err != nil {
		t.Fatal(err)
	}
	return failures
}

// serverDefinitions returns the text the server renders for each table, view
// and event in d's database, keyed as objectDiffs names it: SHOW CREATE TABLE
// without the AUTO_INCREMENT counter, which no schema records, SHOW CREATE
// VIEW, and SHOW CREATE EVENT with its sql_mode. It holds what the server
// states and a sync may not read. A routine's or trigger's text is the
// statement as written, which the sync reads whole.
//
// The results are binary, as for SHOW CREATE TABLE they must be to state a
// binary column's default whole on 5.7.
func serverDefinitions(t *testing.T, d *Driver) map[string]string {
	t.Helper()
	ctx := context.Background()
	type object struct{ key, show, column string }
	var objects []object
	list := func(query string, each func(name, kind string)) {
		t.Helper()
		rows, err := d.db.QueryContext(ctx, query)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		defer rows.Close()
		for rows.Next() {
			var name, kind string
			if err := rows.Scan(&name, &kind); err != nil {
				t.Fatal(err)
			}
			each(name, kind)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
	}
	list("SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() ORDER BY TABLE_NAME", func(name, kind string) {
		if kind == "VIEW" {
			objects = append(objects, object{"view " + name, "SHOW CREATE VIEW " + quoteBacktick(name), "Create View"})
		} else {
			objects = append(objects, object{"table " + name, "SHOW CREATE TABLE " + quoteBacktick(name), "Create Table"})
		}
	})
	list("SELECT EVENT_NAME, '' FROM information_schema.EVENTS WHERE EVENT_SCHEMA = DATABASE() ORDER BY EVENT_NAME", func(name, _ string) {
		objects = append(objects, object{"event " + name, "SHOW CREATE EVENT " + quoteBacktick(name), "Create Event"})
	})
	out := map[string]string{}
	if _, err := d.db.ExecContext(ctx, "SET character_set_results = binary"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := d.db.ExecContext(ctx, "SET character_set_results = DEFAULT"); err != nil {
			t.Fatal(err)
		}
	}()
	for _, o := range objects {
		rows, err := d.db.QueryContext(ctx, o.show)
		if err != nil {
			t.Fatalf("%s: %v", o.show, err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		values := make([]sql.RawBytes, len(columns))
		dest := make([]any, len(columns))
		for i := range values {
			dest[i] = &values[i]
		}
		if !rows.Next() {
			t.Fatalf("%s returned no row: %v", o.show, rows.Err())
		}
		if err := rows.Scan(dest...); err != nil {
			t.Fatal(err)
		}
		var text []string
		for i, c := range columns {
			if c == o.column || c == "sql_mode" {
				text = append(text, strconv.QuoteToASCII(string(values[i])))
			}
		}
		rows.Close()
		out[o.key] = autoIncrementOption.ReplaceAllString(strings.Join(text, "\n"), "")
	}
	return out
}

var autoIncrementOption = regexp.MustCompile(` AUTO_INCREMENT=\d+`)

// serverDiffs returns a failure for each object the server states otherwise
// in got than in want, where the sync read both alike: a fact the sync does
// not read, which the output changed. An object a sync difference already
// names is left out, as is, with partial, an object got lacks, which the
// output does not write.
func serverDiffs(want, got map[string]string, partial bool, synced []mysql57Failure) []mysql57Failure {
	named := map[string]bool{}
	for _, f := range synced {
		named[f.what] = true
	}
	var failures []mysql57Failure
	for _, key := range slices.Sorted(maps.Keys(want)) {
		if named[key] {
			continue
		}
		g, ok := got[key]
		if !ok {
			if !partial {
				failures = append(failures, mysql57Failure{"server: " + key, "missing after the output ran"})
			}
			continue
		}
		if diff := lineDiff(want[key], g); diff != "" {
			failures = append(failures, mysql57Failure{"server: " + key, diff})
		}
	}
	return failures
}

// lineDiff returns the lines of want that got lacks, marked "-", and those got
// adds, marked "+", in any order and without a trailing comma: a definition
// lists its indexes in an order of its own, which no schema records. want and
// got are QuoteToASCII texts, split at their escaped newlines.
func lineDiff(want, got string) string {
	split := func(s string) []string {
		lines := strings.Split(s, `\n`)
		for i, line := range lines {
			lines[i] = strings.TrimSuffix(strings.TrimSpace(line), ",")
		}
		return lines
	}
	w, g := split(want), split(got)
	var lines []string
	for _, line := range w {
		if !slices.Contains(g, line) {
			lines = append(lines, "- "+line)
		}
	}
	for _, line := range g {
		if !slices.Contains(w, line) {
			lines = append(lines, "+ "+line)
		}
	}
	return strings.Join(lines, "\n")
}

// objectDiffs returns a failure for each table, view, function, procedure and
// event got holds differently from want, and one for the rest of the
// database.
func objectDiffs(want, got *metadatapb.DatabaseSchemaMetadata) []mysql57Failure {
	want, got = proto.CloneOf(want), proto.CloneOf(got)
	ws, gs := soleSchema(want), soleSchema(got)
	var failures []mysql57Failure
	failures = append(failures, namedDiffs("table", ws.Tables, gs.Tables, (*metadatapb.TableMetadata).GetName)...)
	failures = append(failures, namedDiffs("view", ws.Views, gs.Views, (*metadatapb.ViewMetadata).GetName)...)
	failures = append(failures, namedDiffs("function", ws.Functions, gs.Functions, (*metadatapb.FunctionMetadata).GetName)...)
	failures = append(failures, namedDiffs("procedure", ws.Procedures, gs.Procedures, (*metadatapb.ProcedureMetadata).GetName)...)
	failures = append(failures, namedDiffs("event", ws.Events, gs.Events, (*metadatapb.EventMetadata).GetName)...)
	ws.Tables, ws.Views, ws.Functions, ws.Procedures, ws.Events = nil, nil, nil, nil, nil
	gs.Tables, gs.Views, gs.Functions, gs.Procedures, gs.Events = nil, nil, nil, nil, nil
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		failures = append(failures, mysql57Failure{"database", changedLines(diff)})
	}
	return failures
}

// changedLines returns the lines of a cmp.Diff that differ, "-" for the
// schema's and "+" for the restored database's, each without the indent.
func changedLines(diff string) string {
	var lines []string
	for _, line := range strings.Split(diff, "\n") {
		if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "+") {
			lines = append(lines, line[:1]+" "+strings.Join(strings.Fields(line[1:]), " "))
		}
	}
	return strings.Join(lines, "\n")
}

func soleSchema(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.SchemaMetadata {
	if len(m.Schemas) == 0 {
		m.Schemas = []*metadatapb.SchemaMetadata{{}}
	}
	return m.Schemas[0]
}

// namedDiffs compares want and got object by object, by name.
func namedDiffs[M proto.Message](kind string, want, got []M, name func(M) string) []mysql57Failure {
	byName := map[string]M{}
	for _, m := range got {
		byName[name(m)] = m
	}
	var failures []mysql57Failure
	for _, w := range want {
		g, ok := byName[name(w)]
		delete(byName, name(w))
		if !ok {
			failures = append(failures, mysql57Failure{kind + " " + name(w), "missing after the output ran"})
			continue
		}
		if diff := cmp.Diff(w, g, protocmp.Transform(),
			protocmp.IgnoreFields(&metadatapb.TableMetadata{}, "data_size", "index_size", "data_free", "row_count"),
		); diff != "" {
			failures = append(failures, mysql57Failure{kind + " " + name(w), changedLines(diff)})
		}
	}
	for _, n := range slices.Sorted(maps.Keys(byName)) {
		failures = append(failures, mysql57Failure{kind + " " + n, "made by the output, which the schema does not hold"})
	}
	return failures
}

func syncMySQL57(t *testing.T, d *Driver) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatalf("SyncDatabase on 5.7.16: %v", err)
	}
	return m
}

func readMySQL57(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "mysql57", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// mysql57Error renders a server error as the tape does: number, SQLSTATE and
// message.
func mysql57Error(err error) string {
	if text, ok := (testcontainer.Codec{}).EncodeError(err); ok {
		return text
	}
	return err.Error()
}

// A mysql57Failure is what one case of TestMySQL57Outputs did wrong: a
// statement and the server's error, an object and how it synced differently,
// or a capability and the error omni returned.
type mysql57Failure struct {
	what, message string
}

// A mysql57Gap is a failure a case holds today: a phrase of the failure's
// statement or object, a phrase of the server's error or of the difference,
// and why. A cause starts with its kind, one of the constants below.
type mysql57Gap struct {
	what, err, cause string
}

// The kinds of cause.
const (
	// newerSyntax is syntax a MySQL release after 5.7 added.
	newerSyntax = "syntax newer than 5.7: "
	// changedDefault is a default 5.7 has otherwise than 8.0, which the
	// output leaves to the server.
	changedDefault = "a default that changed meaning: "
	// followsRefusal is a failure that follows from an earlier one of the
	// same case.
	followsRefusal = "follows an earlier refusal: "
	// printedForm is text the output writes as MySQL 8.0 prints it, where
	// 5.7 keeps the text it was given, so the object syncs changed.
	printedForm = "8.0's printed form, which 5.7 keeps: "
	// syncLoss is a fact the sync does not read whole from 5.7.
	syncLoss = "a fact the 5.7 sync loses: "
	// rewrittenRoutine is a routine whose text the output rewrites, which
	// fails on 8.0.46 as well: the server keeps a routine's text as given.
	rewrittenRoutine = "a routine rewritten, on 8.0.46 too: "
)

// mysql57Gaps lists, by subtest of TestMySQL57Outputs, the failures each case
// holds on MySQL 5.7.16 today, in the order the case reports them. A case
// passes only while it fails exactly as listed, so an entry cannot hide
// another failure and cannot outlive its gap: a fix fails the case until its
// entry goes, and so does an entry no case ran.
//
// This is the work list. An entry is not a way to make a new failure pass.
var mysql57Gaps = map[string][]mysql57Gap{
	"TestMySQL57Outputs/dump":       mysql57DefinitionGaps,
	"TestMySQL57Outputs/definition": mysql57DefinitionGaps,
	"TestMySQL57Outputs/sdl":        mysql57DefinitionGaps,
	"TestMySQL57Outputs/multi_file": mysql57DefinitionGaps,
	"TestMySQL57Outputs/objects":    mysql57DefinitionGaps,

	"TestMySQL57Outputs/metadata_migration/from_empty/5.7.16": slices.Concat(mysql57FromEmptyGaps, []mysql57Gap{
		gapCountOrdersQuoted, gapFormatTagCharset, gapTouchOrderQuoted,
	}),
	"TestMySQL57Outputs/metadata_migration/from_empty/unknown": slices.Concat(mysql57FromEmptyGaps, []mysql57Gap{
		gapCountOrdersQuoted, gapFormatTagCharset, gapTouchOrderQuoted,
	}),
	"TestMySQL57Outputs/sdl_migration/from_empty/unknown": slices.Concat(mysql57FromEmptyGaps, []mysql57Gap{
		gapCountOrdersQuoted, gapFormatTagCharset,
		{"function fn_latin", "- CREATE FUNCTION `fn_latin`() RETURNS varchar(10)", changedDefault +
			"the SDL migration states RETURNS varchar(10) CHARSET utf8mb4 where the sync recorded no character set, " +
			"taking 8.0's utf8mb4 for the database's, which on 5.7 is latin1"},
		gapTouchOrderQuoted,
	}),

	"TestMySQL57Outputs/metadata_migration/v1_to_v2/5.7.16":   mysql57V1ToV2Gaps,
	"TestMySQL57Outputs/metadata_migration/v1_to_v2/unknown":  mysql57V1ToV2Gaps,
	"TestMySQL57Outputs/sdl_migration/v1_to_v2/unknown":       mysql57V1ToV2Gaps,
	"TestMySQL57Outputs/sdl_migration/v1_to_v2_files/unknown": mysql57V1ToV2Gaps,
}

// Failures several cases hold.
var (
	gapOnUpdateNoAction = mysql57Gap{"table orders", `- "on_update": string("NO ACTION"),`, changedDefault +
		"a foreign key's ON UPDATE NO ACTION is left out, and 5.7 records an omitted action as RESTRICT, where 8.0 records NO ACTION"}
	gapCountOrdersQuoted = mysql57Gap{"function fn_count_orders", "+ \"`\",", rewrittenRoutine +
		"the migration backquotes the parameter's name"}
	gapFormatTagCharset = mysql57Gap{"function fn_format_tag", "- CREATE FUNCTION `fn_format_tag`(p_prefix VARCHAR(16) CHARSET utf8mb4, p_id BIGINT) RETURNS varchar", rewrittenRoutine +
		"the migration drops the parameter's CHARSET utf8mb4, so in 5.7's latin1 database p_prefix holds latin1"}
	gapTouchOrderQuoted = mysql57Gap{"procedure sp_touch_order", "+ \"`\",", rewrittenRoutine +
		"the migration backquotes the parameters' names"}
	gapHashPartitionQuoted = func(table string) mysql57Gap {
		return mysql57Gap{"table " + table, `- "expression": string("id"),`, printedForm +
			"the migration writes the partition expression as `id`, and 5.7 keeps a partition expression as given"}
	}
)

// mysql57DefinitionGaps are the failures of each output that writes the
// whole first version into a new database.
var mysql57DefinitionGaps = []mysql57Gap{
	{"CREATE TABLE `stamps` (", "1067 42000 Invalid default value for 'ts_null'", changedDefault +
		"a nullable TIMESTAMP is written `timestamp DEFAULT NULL`, without NULL; with explicit_defaults_for_timestamp off, " +
		"as 5.7 starts, that column is NOT NULL and refuses DEFAULT NULL"},
	gapOnUpdateNoAction,
	{"table stamps", "missing after the output ran", followsRefusal + "CREATE TABLE `stamps` was refused"},
	{"server: table accounts", "- `raw_bytes` varbinary(16) NOT NULL DEFAULT '\\x01\\\\0\\xfe'", syncLoss +
		"5.7's COLUMN_DEFAULT cuts a binary default at its first byte that is not UTF-8, so DEFAULT 0x0100fe syncs, " +
		"and is written, as 0x0100"},
}

// mysql57FromEmptyGaps are the failures of a migration from an empty
// database to the first version, up to its routines.
var mysql57FromEmptyGaps = []mysql57Gap{
	{"CREATE TABLE `stamps` (", "1292 22007 Incorrect datetime value: '2020-01-01 00:00:00+00:00' for column 'ts_fixed'", newerSyntax +
		"a TIMESTAMP default is written with a time zone offset, which 8.0.19 added; 5.7 refuses the statement, " +
		"though it creates the table, with the default cut at the offset"},
	{"table accounts", `+ "_utf8mb4",`, printedForm +
		"the migration writes a generation expression with _utf8mb4 introducers on its literals, as 8.0 prints it, " +
		"and 5.7 keeps an introducer given"},
	gapHashPartitionQuoted("hash_commented"),
	gapHashPartitionQuoted("metrics_hash"),
	{"table metrics_range", `- "expression": string("ts"),`, printedForm +
		"the migration writes the partition and subpartition expressions backquoted, and 5.7 keeps them as given"},
	gapOnUpdateNoAction,
	gapHashPartitionQuoted("p_hash_named"),
	gapHashPartitionQuoted("p_linear"),
	{"table p_years", `- "expression": string("YEAR(d)"),`, printedForm +
		"the migration writes the partition expression as year(`d`), and 5.7 keeps it as given"},
	{"table sp", `- "expression": string("d"),`, printedForm +
		"the migration writes the partition and subpartition expressions backquoted, and 5.7 keeps them as given"},
	{"table t_options", "- \"create_options\": string(`max_rows=1000 avg_row_length=64 ENCRYPTION=\"N\"`),", printedForm +
		"the migration leaves out ENCRYPTION='N', as 8.0.46's SHOW CREATE TABLE does, and 5.7 keeps the option given"},
}

// mysql57V1ToV2Gaps are the failures of a migration from the first version
// to the second.
var mysql57V1ToV2Gaps = []mysql57Gap{
	gapHashPartitionQuoted("metrics_hash"),
	gapFormatTagCharset,
	{"procedure sp_new", "+ \"`\",", rewrittenRoutine + "the migration backquotes the parameter's name"},
}

// mysql57Book checks each case against mysql57Gaps and, once the test ends,
// that every entry was a case that ran.
type mysql57Book struct {
	mu   sync.Mutex
	seen map[string]bool
}

func newMySQL57Book(t *testing.T) *mysql57Book {
	b := &mysql57Book{seen: map[string]bool{}}
	top := t.Name()
	t.Cleanup(func() {
		// A run of chosen subtests leaves the others' entries unvisited.
		if f := flag.Lookup("test.run"); f != nil && strings.Contains(f.Value.String(), "/") {
			return
		}
		for _, name := range slices.Sorted(maps.Keys(mysql57Gaps)) {
			if !b.seen[name] && strings.HasPrefix(name, top+"/") {
				t.Errorf("mysql57Gaps lists %s, but no such case ran: remove the entry", name)
			}
		}
	})
	return b
}

// check holds t's failures to its entries in mysql57Gaps.
func (b *mysql57Book) check(t *testing.T, failures []mysql57Failure) {
	t.Helper()
	b.mu.Lock()
	b.seen[t.Name()] = true
	b.mu.Unlock()
	gaps, listed := mysql57Gaps[t.Name()]
	matches := len(failures) == len(gaps)
	for i := 0; matches && i < len(gaps); i++ {
		matches = strings.Contains(failures[i].what, gaps[i].what) && strings.Contains(failures[i].message, gaps[i].err)
	}
	switch {
	case matches && listed:
		for _, g := range gaps {
			t.Logf("known gap: %s", g.cause)
		}
	case matches:
	case listed && len(failures) == 0:
		t.Errorf("mysql57Gaps lists %d failures for this case, but it passes: the gap is closed, remove the entry", len(gaps))
	default:
		var b strings.Builder
		for _, f := range failures {
			fmt.Fprintf(&b, "\n--- %s\n%s", f.what, f.message)
		}
		b.WriteString("\n\nas entries:\n")
		for _, f := range failures {
			fmt.Fprintf(&b, "\t{what: %q, err: %q, cause: \"\"},\n", firstLine(f.what), firstLine(f.message))
		}
		t.Errorf("%d failures, where mysql57Gaps lists %d:%s", len(failures), len(gaps), b.String())
	}
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	if len(s) > 100 {
		s = s[:100]
	}
	return s
}
