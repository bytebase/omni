package driver

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/catalog"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata/sync and testdata/dump from this run")

var roles = []string{testcontainer.Default, testcontainer.Folded, testcontainer.MySQL84}

func openTestDriver(t *testing.T, role, dbName string) *Driver {
	t.Helper()
	testcontainer.Reset(t, role, func(ctx context.Context, db *sql.DB) error {
		for _, stmt := range []string{
			"DROP DATABASE IF EXISTS " + quoteBacktick(dbName),
			"CREATE DATABASE " + quoteBacktick(dbName),
		} {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	})
	db := testcontainer.OpenRoot(t, testcontainer.Options{
		Role:            role,
		Database:        dbName,
		MultiStatements: true,
	})
	t.Cleanup(func() { _ = db.Close() })
	return &Driver{db: db, databaseName: dbName}
}

func execCorpus(t *testing.T, db *sql.DB, script string) {
	t.Helper()
	for _, stmt := range splitCorpus(script) {
		if _, err := db.ExecContext(context.Background(), stmt); err != nil {
			t.Fatalf("%s:\n%v", stmt, err)
		}
	}
}

// splitCorpus splits corpus.sql into top-level DDL statements without requiring
// DELIMITER directives around routine/trigger/event BEGIN ... END bodies.
func splitCorpus(script string) []string {
	var out []string
	for _, chunk := range strings.Split(script, "\n\n") {
		if s := strings.TrimSpace(chunk); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func TestSyncDatabase(t *testing.T) {
	corpus, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			d := openTestDriver(t, role, "omni_sync_corpus")
			execCorpus(t, d.db, string(corpus))
			got, err := d.SyncDatabase(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			golden := filepath.Join("testdata", "sync", role+".json")
			if *update {
				if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
					t.Fatal(err)
				}
				b, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(got)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, append(b, '\n'), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want := readGolden(t, golden)
			if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
				t.Errorf("SyncDatabase on %s differs from %s (-want +got):\n%s", role, golden, diff)
			}
		})
	}
}

func readGolden(t *testing.T, path string) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m := &metadatapb.DatabaseSchemaMetadata{}
	if err := protojson.Unmarshal(b, m); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return m
}

func TestSyncInstance(t *testing.T) {
	got := map[string]json.RawMessage{}
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			db := testcontainer.OpenEmptyWith(t, testcontainer.Options{
				Role:            role,
				Database:        "test",
				MultiStatements: true,
			})
			t.Cleanup(func() { _ = db.Close() })
			d := &Driver{db: db, databaseName: "test"}

			if _, err := db.ExecContext(context.Background(), `
				CREATE DATABASE sync_extra CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
				CREATE USER 'sync_reader'@'%' IDENTIFIED BY 'reader-pass';
				GRANT SELECT ON sync_extra.* TO 'sync_reader'@'%';
				CREATE USER 'sync''quote'@'%' IDENTIFIED BY 'quote-pass';
			`); err != nil {
				t.Fatal(err)
			}

			inst, err := d.SyncInstance(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			dbs := make([]string, 0, len(inst.Databases))
			for _, m := range inst.Databases {
				dbs = append(dbs, fmt.Sprintf("%s %s %s", m.Name, m.CharacterSet, m.Collation))
			}
			roleList := make([]string, 0, len(inst.Roles))
			for _, r := range inst.Roles {
				if strings.HasPrefix(r.Name, "'sync") {
					roleList = append(roleList, r.Name+": "+*r.Attribute)
				}
			}
			b, err := json.MarshalIndent(map[string]any{
				"version":             inst.Version,
				"lowerCaseTableNames": inst.LowerCaseTableNames,
				"foreignKeyChecks":    inst.ForeignKeyChecks,
				"databases":           dbs,
				"roles":               roleList,
			}, "  ", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got[role] = b
		})
	}

	var buf strings.Builder
	buf.WriteString("{\n")
	for i, role := range roles {
		if i > 0 {
			buf.WriteString(",\n")
		}
		fmt.Fprintf(&buf, "  %q: %s", role, got[role])
	}
	buf.WriteString("\n}\n")

	golden := filepath.Join("testdata", "sync", "instance.json")
	if *update {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(buf.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), buf.String()); diff != "" {
		t.Errorf("SyncInstance differs from %s (-want +got):\n%s", golden, diff)
	}
}

func TestSyncDatabaseNotFound(t *testing.T) {
	db := testcontainer.OpenRoot(t, testcontainer.Options{Role: testcontainer.Default})
	t.Cleanup(func() { _ = db.Close() })
	d := &Driver{db: db, databaseName: "omni_no_such_database"}
	if _, err := d.SyncDatabase(context.Background()); !errors.Is(err, driver.ErrNotFound) {
		t.Fatalf("SyncDatabase missing db err = %v, want driver.ErrNotFound", err)
	}
}

func TestSyncForeignKeyReferencedDatabase(t *testing.T) {
	testcontainer.Reset(t, testcontainer.Default, func(ctx context.Context, db *sql.DB) error {
		for _, stmt := range []string{
			"DROP DATABASE IF EXISTS omni_fk_local",
			"DROP DATABASE IF EXISTS omni_fk_remote",
			"CREATE DATABASE omni_fk_local",
			"CREATE DATABASE omni_fk_remote",
		} {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	})
	db := testcontainer.OpenRoot(t, testcontainer.Options{
		Role:            testcontainer.Default,
		Database:        "omni_fk_local",
		MultiStatements: true,
	})
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.ExecContext(context.Background(), `
		CREATE TABLE omni_fk_remote.parent (id INT PRIMARY KEY);
		CREATE TABLE omni_fk_local.parent (id INT PRIMARY KEY);
		CREATE TABLE omni_fk_local.child (
			id INT PRIMARY KEY,
			local_id INT,
			qualified_id INT,
			remote_id INT,
			CONSTRAINT fk_local FOREIGN KEY (local_id) REFERENCES parent (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			CONSTRAINT fk_qualified FOREIGN KEY (qualified_id) REFERENCES omni_fk_local.parent (id) ON DELETE SET NULL ON UPDATE RESTRICT,
			CONSTRAINT fk_remote FOREIGN KEY (remote_id) REFERENCES omni_fk_remote.parent (id) ON DELETE CASCADE ON UPDATE RESTRICT
		);
	`); err != nil {
		t.Fatal(err)
	}

	d := &Driver{db: db, q: db, databaseName: "omni_fk_local"}
	fks, err := d.getForeignKeyList(context.Background(), "omni_fk_local")
	if err != nil {
		t.Fatal(err)
	}
	want := []*metadatapb.ForeignKeyMetadata{
		{Name: "fk_local", Columns: []string{"local_id"}, ReferencedTable: "parent", ReferencedColumns: []string{"id"}, OnDelete: "RESTRICT", OnUpdate: "RESTRICT", MatchType: "NONE"},
		{Name: "fk_qualified", Columns: []string{"qualified_id"}, ReferencedTable: "parent", ReferencedColumns: []string{"id"}, OnDelete: "SET NULL", OnUpdate: "RESTRICT", MatchType: "NONE"},
		{Name: "fk_remote", Columns: []string{"remote_id"}, ReferencedSchema: "omni_fk_remote", ReferencedTable: "parent", ReferencedColumns: []string{"id"}, OnDelete: "CASCADE", OnUpdate: "RESTRICT", MatchType: "NONE"},
	}
	if diff := cmp.Diff(want, fks["child"], protocmp.Transform()); diff != "" {
		t.Errorf("foreign keys diff (-want +got):\n%s", diff)
	}
}

func TestColumnDefaultsAndHelpers(t *testing.T) {
	cases := []struct {
		name       string
		colType    string
		def        sql.NullString
		nullable   bool
		extra      string
		binFmt     binaryDefaultFormat
		wantDef    string
		wantUpdate string
	}{
		{"auto_increment", "int", sql.NullString{}, false, "auto_increment", binaryDefaultHexNotation, "AUTO_INCREMENT", ""},
		{"nullable null", "varchar(20)", sql.NullString{}, true, "", binaryDefaultHexNotation, "NULL", ""},
		{"not null no default", "int", sql.NullString{}, false, "", binaryDefaultHexNotation, "", ""},
		{"quoted string", "varchar(20)", sql.NullString{Valid: true, String: "'hello'"}, true, "", binaryDefaultHexNotation, "'hello'", ""},
		{"current_timestamp(6) on update", "datetime(6)", sql.NullString{Valid: true, String: "'CURRENT_TIMESTAMP(6)'"}, false, "DEFAULT_GENERATED on update CURRENT_TIMESTAMP(6)", binaryDefaultHexNotation, "CURRENT_TIMESTAMP(6)", "CURRENT_TIMESTAMP(6)"},
		{"lowercase on update current_timestamp(6)", "datetime(6)", sql.NullString{Valid: true, String: "'CURRENT_TIMESTAMP(6)'"}, false, "on update current_timestamp(6)", binaryDefaultHexNotation, "CURRENT_TIMESTAMP(6)", "CURRENT_TIMESTAMP(6)"},
		{"varchar literal CURRENT_TIMESTAMP keeps quotes", "varchar(40)", sql.NullString{Valid: true, String: "'CURRENT_TIMESTAMP'"}, false, "", binaryDefaultHexNotation, "'CURRENT_TIMESTAMP'", ""},
		{"varchar literal current_date_label keeps quotes", "varchar(40)", sql.NullString{Valid: true, String: "'current_date_label'"}, false, "", binaryDefaultHexNotation, "'current_date_label'", ""},
		{"expression default", "varchar(36)", sql.NullString{Valid: true, String: `'json_object(\\'k\\',1)'`}, true, "DEFAULT_GENERATED", binaryDefaultHexNotation, "(json_object('k',1))", ""},
		{"8.0 binary printable", "binary(4)", sql.NullString{Valid: true, String: "'0x6162'"}, false, "", binaryDefaultHexNotation, "'ab'", ""},
		{"8.0 varbinary non-printable", "varbinary(8)", sql.NullString{Valid: true, String: "'0x0100fe'"}, false, "", binaryDefaultHexNotation, "0x0100fe", ""},
		{"5.7 binary NUL-padded", "binary(4)", sql.NullString{Valid: true, String: "'ab\\0\\0'"}, false, "", binaryDefaultRawBytes, "'ab'", ""},
	}
	for _, tc := range cases {
		col := &metadatapb.ColumnMetadata{Type: tc.colType}
		setColumnMetadataDefault(col, tc.def, tc.nullable, tc.extra, tc.binFmt)
		if col.Default != tc.wantDef || col.OnUpdate != tc.wantUpdate {
			t.Errorf("%s: got Default=%q OnUpdate=%q, want %q / %q", tc.name, col.Default, col.OnUpdate, tc.wantDef, tc.wantUpdate)
		}
	}

	if got := unescapeCheckClause("(`status` in (_utf8mb4\\'open\\',_utf8mb4\\'closed\\'))"); got != "(`status` in (_utf8mb4'open',_utf8mb4'closed'))" {
		t.Errorf("unescapeCheckClause = %q", got)
	}
	fnDef := "CREATE FUNCTION `f`(p_a VARCHAR(10) CHARSET utf8mb4) RETURNS char(36) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci\nRETURN p_a"
	wantFn := "CREATE FUNCTION `f`(p_a VARCHAR(10) CHARSET utf8mb4) RETURNS char(36)\nRETURN p_a"
	if got := stripReturnsCharset(fnDef, "utf8mb4_unicode_ci"); got != wantFn {
		t.Errorf("stripReturnsCharset = %q, want %q", got, wantFn)
	}
	// A return character set other than the database's is the function's own.
	if got := stripReturnsCharset(fnDef, "utf8mb4_0900_ai_ci"); got != fnDef {
		t.Errorf("stripReturnsCharset under another collation = %q", got)
	}
	latinDef := "CREATE FUNCTION `f`() RETURNS varchar(10) CHARSET latin1\nRETURN 'a'"
	if got := stripReturnsCharset(latinDef, "utf8mb4_0900_ai_ci"); got != latinDef {
		t.Errorf("stripReturnsCharset latin1 = %q", got)
	}
	if got := stripReturnsCharset(latinDef, "latin1_swedish_ci"); got != "CREATE FUNCTION `f`() RETURNS varchar(10)\nRETURN 'a'" {
		t.Errorf("stripReturnsCharset latin1 in a latin1 database = %q", got)
	}
	if got := unescapeCheckClause(`(` + "`k`" + ` <> _utf8mb4\'it\\\'s\')`); got != "(`k` <> _utf8mb4'it\\'s')" {
		t.Errorf("unescapeCheckClause escaped quote = %q", got)
	}
	if iso, err := utf8ToISO88591("caf\u00e9"); err != nil || iso != "caf\xe9" {
		t.Errorf("utf8ToISO88591 Latin-1 = %q, %v", iso, err)
	}
	if _, err := utf8ToISO88591("日本語"); err == nil {
		t.Error("utf8ToISO88591 accepted non-Latin-1 rune")
	}

	// Comments mentioning PARTITIONS / SUBPARTITIONS must not override actual partition counts.
	parts, subparts := parsePartitionCounts("CREATE TABLE `t` (\n" +
		"  `id` int NOT NULL COMMENT 'PARTITIONS 9 SUBPARTITIONS 7',\n" +
		"  PRIMARY KEY (`id`)\n" +
		") ENGINE=InnoDB COMMENT='PARTITIONS 11'\n" +
		"/*!50100 PARTITION BY HASH (`id`)\nPARTITIONS 2 */")
	if parts != 2 || subparts != 0 {
		t.Errorf("parsePartitionCounts hash = (%d, %d), want (2, 0)", parts, subparts)
	}
	parts, subparts = parsePartitionCounts("CREATE TABLE `r` (\n" +
		"  `id` int NOT NULL,\n" +
		"  PRIMARY KEY (`id`)\n" +
		") ENGINE=InnoDB COMMENT='PARTITIONS 9'\n" +
		"/*!50100 PARTITION BY RANGE (`id`)\nSUBPARTITION BY HASH (`id`)\nSUBPARTITIONS 3\n" +
		"(PARTITION p0 VALUES LESS THAN (10)) */")
	if parts != 0 || subparts != 3 {
		t.Errorf("parsePartitionCounts range = (%d, %d), want (0, 3)", parts, subparts)
	}
}

// sessionSQLModeSetup holds what SHOW CREATE and QUOTE() print differently
// under another session sql_mode, a function created under its own session,
// and a table whose KEY column list is stored as ANSI_QUOTES writes it.
const sessionSQLModeSetup = "CREATE TABLE t (id INT PRIMARY KEY, name VARCHAR(20) DEFAULT 'x\\\\y' COMMENT 'it''s a\\\\b', CHECK (id > 0)) COMMENT 'tab''s'\n\n" +
	"CREATE TABLE k (id INT, KEY (id)) PARTITION BY KEY ALGORITHM=1 (id) PARTITIONS 2\n\n" +
	"CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v AS SELECT id, name FROM t WHERE id > 1 WITH CASCADED CHECK OPTION\n\n" +
	"CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.name = 'it''s'\n\n" +
	"CREATE EVENT e ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' DO DELETE FROM t WHERE id < 0\n\n" +
	"SET NAMES latin1\n\n" +
	"SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES'\n\n" +
	"CREATE FUNCTION fn() RETURNS VARCHAR(10) DETERMINISTIC RETURN 'a\\b'\n\n" +
	"SET NAMES utf8mb4\n\n" +
	"SET SESSION sql_mode = 'ANSI_QUOTES'\n\n" +
	"CREATE TABLE rc (a INT, b INT) PARTITION BY RANGE COLUMNS(a, b) SUBPARTITION BY KEY (b) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (1, 2))\n\n" +
	"SET SESSION sql_mode = DEFAULT\n\n" +
	"CREATE VIEW vb AS SELECT 'a\\\\b' AS x, 'é' AS y, fn() AS z"

// The pool holds one connection, so the session sql_mode set here is the one
// each sync starts from.
const ansiSessionSQLMode = "ANSI,NO_BACKSLASH_ESCAPES"

// setSessionSQLMode sets the session sql_mode and returns it as the server states it.
func setSessionSQLMode(t *testing.T, db *sql.DB, mode string) string {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), "SET SESSION sql_mode = '"+mode+"'"); err != nil {
		t.Fatal(err)
	}
	return sessionSQLMode(t, db)
}

func sessionSQLMode(t *testing.T, db *sql.DB) string {
	t.Helper()
	var mode string
	if err := db.QueryRowContext(context.Background(), "SELECT @@SESSION.sql_mode").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	return mode
}

func TestSyncIgnoresSessionSQLMode(t *testing.T) {
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84} {
		t.Run(role, func(t *testing.T) {
			d := openTestDriver(t, role, "omni_session_sql_mode")
			execCorpus(t, d.db, sessionSQLModeSetup)
			want, err := d.SyncDatabase(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if p := want.Schemas[0].Tables[1].Partitions[0]; p.Expression != "`a`,`b`" || p.Subpartitions[0].Expression != "`b`" {
				t.Errorf("rc partition = %v", p)
			}
			mode := setSessionSQLMode(t, d.db, ansiSessionSQLMode)
			got, err := d.SyncDatabase(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
				t.Errorf("sync under sql_mode %s differs (-default +%s):\n%s", ansiSessionSQLMode, ansiSessionSQLMode, diff)
			}
			if after := sessionSQLMode(t, d.db); after != mode {
				t.Errorf("sync left the session sql_mode %q, want %q", after, mode)
			}
		})
	}
}

func TestBacktickColumnList(t *testing.T) {
	for _, tc := range []struct{ method, list, want string }{
		{"RANGE COLUMNS", `"a","b"`, "`a`,`b`"},
		{"LINEAR KEY", `"a""b",` + "`c\"`", "`a\"b`,`c\"`"},
		{"KEY", "`a``b`", "`a``b`"},
		{"RANGE", `"a" + 1`, `"a" + 1`},
	} {
		if got := backtickColumnList(tc.method, tc.list); got != tc.want {
			t.Errorf("backtickColumnList(%q, %q) = %q, want %q", tc.method, tc.list, got, tc.want)
		}
	}
}

// TestUpgradedEventsAreAsSynced upgrades the events of the corpus as a sync
// stored them before it stated their parts, and holds them to the parts and to
// a migration that finds nothing to do.
func TestUpgradedEventsAreAsSynced(t *testing.T) {
	upgraded := readGolden(t, filepath.Join("testdata", "events_as_statements.json"))
	catalog.UpgradeMetadata(upgraded)
	synced := readGolden(t, filepath.Join("testdata", "sync", "default.json"))
	events := &metadatapb.SchemaMetadata{}
	for _, got := range upgraded.GetSchemas()[0].GetEvents() {
		i := slices.IndexFunc(synced.GetSchemas()[0].GetEvents(), func(e *metadatapb.EventMetadata) bool { return e.GetName() == got.GetName() })
		if i < 0 {
			t.Fatalf("no synced event is named %s", got.GetName())
		}
		want := synced.GetSchemas()[0].GetEvents()[i]
		events.Events = append(events.Events, want)
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("event %s (-synced +upgraded):\n%s", got.GetName(), diff)
		}
	}
	load := func(meta *metadatapb.DatabaseSchemaMetadata) *catalog.Catalog {
		c := catalog.New()
		report, err := c.LoadMetadataInto(context.Background(), meta, "db")
		if err != nil || len(report.Degraded) > 0 {
			t.Fatalf("load: %v, degraded %v", err, report.Degraded)
		}
		return c
	}
	if diff := catalog.Diff(load(upgraded), load(&metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{events}})); !diff.IsEmpty() {
		t.Errorf("upgraded and synced events differ: %+v", diff.Events)
	}
}

// eventCases are CREATE EVENT statements, each under the sql_mode it runs in,
// that reach every clause and what SHOW CREATE EVENT writes in its own way.
var eventCases = []struct{ mode, statement string }{
	{"", "CREATE EVENT once ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE DO DELETE FROM t"},
	{"", "CREATE EVENT once_dropped ON SCHEDULE AT '2035-06-01 12:00:00' + INTERVAL 1 DAY DISABLE DO DELETE FROM t"},
	{"", "CREATE EVENT bounds ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT ends_only ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT expression ON SCHEDULE EVERY 60*2 SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT padded ON SCHEDULE EVERY '05' MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT every_year_month ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT every_day_hour ON SCHEDULE EVERY '3 04' DAY_HOUR STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT every_day_minute ON SCHEDULE EVERY '1 02:03' DAY_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT every_day_second ON SCHEDULE EVERY '1 02:03:04' DAY_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT every_hour_minute ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT every_hour_second ON SCHEDULE EVERY '01:30:05' HOUR_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT every_minute_second ON SCHEDULE EVERY '10:05' MINUTE_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT disabled ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE DO DELETE FROM t"},
	{"", "CREATE EVENT replica ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE ON SLAVE DO DELETE FROM t"},
	{"", "CREATE EVENT `na``me \"q\" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT comment_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\\\ \\n line\\r \\t tab \\Z sub \\0 nul \"q\" é' DO DELETE FROM t"},
	{"", "CREATE DEFINER=`a``b@c`@`10.0.%` EVENT definer ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t"},
	{"", "CREATE EVENT body ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO BEGIN\n  -- it's a comment\n  DELETE FROM t WHERE b = 'it''s \\\\ \\n 50%' OR b = \"x\"; /* done */\nEND"},
	{"NO_BACKSLASH_ESCAPES", "CREATE EVENT no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\\'"},
	{"NO_BACKSLASH_ESCAPES", "CREATE EVENT no_escapes_comment ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'C:\\dir' DO DELETE FROM t"},
	{"ANSI_QUOTES", "CREATE EVENT \"ansi`s\" ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\\\ \\n' DO DELETE FROM \"t\" WHERE \"b\" = 'x'"},
	{"ANSI_QUOTES,NO_BACKSLASH_ESCAPES", "CREATE EVENT ansi_no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM \"t\" WHERE \"b\" = 'C:\\'"},
}

// TestEventStatementIsTheServers holds the CREATE EVENT a dump writes from an
// event's parts to SHOW CREATE EVENT, which an older sync stored, byte for byte
// but for the DEFINER, and a dump of that older form to the same script.
func TestEventStatementIsTheServers(t *testing.T) {
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84, testcontainer.MySQL57} {
		t.Run(role, func(t *testing.T) {
			ctx := context.Background()
			d := openTestDriver(t, role, "omni_event_statements")
			// A temporary change of the mode has to hold for the next statement.
			d.db.SetMaxOpenConns(1)
			if _, err := d.db.ExecContext(ctx, "CREATE TABLE t (b VARCHAR(20))"); err != nil {
				t.Fatal(err)
			}
			for _, tc := range eventCases {
				if _, err := d.db.ExecContext(ctx, "SET SESSION sql_mode = '"+tc.mode+"'"); err != nil {
					t.Fatal(err)
				}
				if _, err := d.db.ExecContext(ctx, tc.statement); err != nil {
					t.Fatalf("%s: %v", tc.statement, err)
				}
			}
			if _, err := d.db.ExecContext(ctx, "SET SESSION sql_mode = DEFAULT"); err != nil {
				t.Fatal(err)
			}
			synced, err := d.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			events := synced.GetSchemas()[0].GetEvents()
			if len(events) != len(eventCases) {
				t.Fatalf("synced %d events, want %d", len(events), len(eventCases))
			}
			for _, event := range events {
				var name, mode, zone, statement, client, connection, collation string
				quoted := "`" + strings.ReplaceAll(event.GetName(), "`", "``") + "`"
				if err := d.db.QueryRowContext(ctx, "SHOW CREATE EVENT "+quoted).Scan(&name, &mode, &zone, &statement, &client, &connection, &collation); err != nil {
					t.Fatal(err)
				}
				stored := proto.CloneOf(event)
				stored.Reset()
				stored.Name, stored.Definition, stored.Comment = event.GetName(), statement, event.GetComment()
				stored.SqlMode, stored.TimeZone = event.GetSqlMode(), event.GetTimeZone()
				stored.CharacterSetClient, stored.CollationConnection = event.GetCharacterSetClient(), event.GetCollationConnection()

				got, old := dumpEvent(t, event), dumpEvent(t, stored)
				if got != old {
					t.Errorf("%s: the dump of the stored statement differs:\n%s\nfrom the parts:\n%s", name, old, got)
				}
				_, afterDefiner, _ := strings.Cut(statement, " EVENT ")
				want := "CREATE EVENT " + afterDefiner
				switch name {
				case "replica":
					// The spelling of MySQL 8.4, which older releases refuse.
					want = strings.Replace(want, "DISABLE ON REPLICA", "DISABLE ON SLAVE", 1)
				case "no_escapes_comment":
					// The server doubles the backslash, which would then stay
					// doubled under the event's sql_mode.
					want = strings.Replace(want, `C:\\dir`, `C:\dir`, 1)
				default:
				}
				if !strings.Contains(got, "\n"+want+";;\n") {
					t.Errorf("%s: the dump\n%s\nlacks the server's\n%s", name, got, want)
				}
			}
		})
	}
}

func dumpEvent(t *testing.T, event *metadatapb.EventMetadata) string {
	t.Helper()
	dump, err := catalog.DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{{Events: []*metadatapb.EventMetadata{event}}}}, catalog.DefinitionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return dump
}
