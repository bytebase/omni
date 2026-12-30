package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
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
	"github.com/bytebase/omni/enginetest/stub"
	"github.com/bytebase/omni/mariadb/catalog"
	"github.com/bytebase/omni/mariadb/internal/testcontainer"
	metadatapb "github.com/bytebase/omni/metadata"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata/sync and testdata/dump from this run")

var roles = []string{
	testcontainer.MariaDB107,
	testcontainer.MariaDB1011,
	testcontainer.MariaDB114,
	"default",
}

func openTestDriver(t *testing.T, role, dbName string) *Driver {
	t.Helper()
	testcontainer.ResetOn(t, role, func(ctx context.Context, db *sql.DB) error {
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
	db := testcontainer.OpenWith(t, testcontainer.Options{
		Role:            role,
		Database:        dbName,
		MultiStatements: true,
	})
	t.Cleanup(func() { _ = db.Close() })
	return &Driver{db: db, databaseName: dbName}
}

func execCorpus(t *testing.T, db *sql.DB, script string) {
	t.Helper()
	for _, chunk := range strings.Split(script, "\n\n") {
		if stmt := strings.TrimSpace(chunk); stmt != "" {
			if _, err := db.ExecContext(context.Background(), stmt); err != nil {
				t.Fatalf("%s:\n%v", stmt, err)
			}
		}
	}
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
			if role == "default" {
				execCorpus(t, d.db, "CREATE SEQUENCE seq_typed AS INT UNSIGNED START WITH 7 MAXVALUE 4000000000;")
			}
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
			testcontainer.ResetOn(t, role, func(ctx context.Context, db *sql.DB) error {
				dbRows, err := db.QueryContext(ctx, "SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE LOWER(SCHEMA_NAME) NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys', 'test')")
				if err != nil {
					return err
				}
				var extraDBs []string
				for dbRows.Next() {
					var name string
					if err := dbRows.Scan(&name); err != nil {
						_ = dbRows.Close()
						return err
					}
					extraDBs = append(extraDBs, name)
				}
				_ = dbRows.Close()
				for _, name := range extraDBs {
					if _, err := db.ExecContext(ctx, "DROP DATABASE "+quoteBacktick(name)); err != nil {
						return err
					}
				}

				uRows, err := db.QueryContext(ctx, "SELECT user, host FROM mysql.user WHERE user = 'healthcheck' OR user LIKE 'sync_%'")
				if err != nil {
					return err
				}
				var extraUsers [][2]string
				for uRows.Next() {
					var u, h string
					if err := uRows.Scan(&u, &h); err != nil {
						_ = uRows.Close()
						return err
					}
					extraUsers = append(extraUsers, [2]string{u, h})
				}
				_ = uRows.Close()
				for _, u := range extraUsers {
					if _, err := db.ExecContext(ctx, fmt.Sprintf("DROP USER %s@%s", quoteSingle(u[0]), quoteSingle(u[1]))); err != nil {
						return err
					}
				}

				for _, stmt := range []string{
					"CREATE DATABASE sync_inst_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
					"CREATE USER 'sync_reader'@'%' IDENTIFIED BY 'reader-pass'",
					"GRANT SELECT ON sync_inst_db.* TO 'sync_reader'@'%'",
				} {
					if _, err := db.ExecContext(ctx, stmt); err != nil {
						return err
					}
				}
				return nil
			})
			db := testcontainer.OpenWith(t, testcontainer.Options{Role: role, MultiStatements: true})
			t.Cleanup(func() { _ = db.Close() })
			d := &Driver{db: db}

			inst, err := d.SyncInstance(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			var foundDB string
			for _, m := range inst.Databases {
				if m.Name == "sync_inst_db" {
					foundDB = fmt.Sprintf("%s %s %s", m.Name, m.CharacterSet, m.Collation)
				}
			}
			var roleList []string
			for _, r := range inst.Roles {
				if strings.HasPrefix(r.Name, "'sync_") {
					roleList = append(roleList, r.Name+": "+*r.Attribute)
				}
			}
			b, err := json.MarshalIndent(map[string]any{
				"version":             inst.Version,
				"lowerCaseTableNames": inst.LowerCaseTableNames,
				"foreignKeyChecks":    inst.ForeignKeyChecks,
				"database":            foundDB,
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
	db := testcontainer.OpenWith(t, testcontainer.Options{})
	t.Cleanup(func() { _ = db.Close() })
	d := &Driver{db: db, databaseName: "omni_no_such_database"}
	if _, err := d.SyncDatabase(context.Background()); !errors.Is(err, driver.ErrNotFound) {
		t.Fatalf("SyncDatabase missing db err = %v, want driver.ErrNotFound", err)
	}
}

func TestSyncForeignKeyReferencedDatabase(t *testing.T) {
	testcontainer.Reset(t, func(ctx context.Context, db *sql.DB) error {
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
	db := testcontainer.OpenWith(t, testcontainer.Options{Database: "omni_fk_local", MultiStatements: true})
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

func TestSetColumnMetadataDefaultKeepsStringLiteralsQuoted(t *testing.T) {
	for _, lit := range []string{"'CURRENT_TIMESTAMP'", "'CURRENT_DATE'", "'CURRENT_TIME'", "'current_date_label'"} {
		col := &metadatapb.ColumnMetadata{Type: "varchar(32)"}
		setColumnMetadataDefault(col, sql.NullString{Valid: true, String: lit}, false, "")
		if col.Default != lit {
			t.Errorf("varchar default %s -> %q, want %s", lit, col.Default, lit)
		}
	}
	dt := &metadatapb.ColumnMetadata{Type: "datetime(6)"}
	setColumnMetadataDefault(dt, sql.NullString{Valid: true, String: "'current_timestamp(6)'"}, false, "on update current_timestamp(6)")
	if dt.Default != "current_timestamp(6)" || dt.OnUpdate != "CURRENT_TIMESTAMP(6)" {
		t.Errorf("datetime(6) default=%q onUpdate=%q", dt.Default, dt.OnUpdate)
	}
}

func TestWithoutDefiner(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"CREATE DEFINER=`root`@`%` PROCEDURE `p`() SELECT 1", "CREATE PROCEDURE `p`() SELECT 1"},
		{"CREATE DEFINER=`root`@`localhost` AGGREGATE FUNCTION `f`(x INT) RETURNS INT", "CREATE AGGREGATE FUNCTION `f`(x INT) RETURNS INT"},
		{`CREATE DEFINER="root"@"%" PACKAGE "pkg" AS`, `CREATE PACKAGE "pkg" AS`},
		{"CREATE DEFINER=`a PACKAGE b`@`%` PACKAGE BODY `pkg` END", "CREATE PACKAGE BODY `pkg` END"},
		{"CREATE DEFINER=`a``b`@`h` PROCEDURE p() BEGIN END", "CREATE PROCEDURE p() BEGIN END"},
		{"CREATE DEFINER=`role_x` FUNCTION f() RETURNS INT RETURN 1", "CREATE FUNCTION f() RETURNS INT RETURN 1"},
		{"CREATE PROCEDURE p() BEGIN END", "CREATE PROCEDURE p() BEGIN END"},
		{"CREATE DEFINER=`unterminated", "CREATE DEFINER=`unterminated"},
	} {
		if got := withoutDefiner(tc.in); got != tc.want {
			t.Errorf("withoutDefiner(%q) = %q, want %q", tc.in, got, tc.want)
		}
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
	for _, role := range []string{testcontainer.MariaDB114, "default"} {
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

// TestSequenceAttributesResume holds the read of the sequences to go on after
// one the server refuses.
func TestSequenceAttributesResume(t *testing.T) {
	server := &stub.Server{Answer: func(query string) ([]string, [][]sqldriver.Value, error) {
		if strings.HasSuffix(query, "`s1`") {
			return nil, nil, errors.New("refused")
		}
		return []string{"start_value", "minimum_value", "maximum_value", "increment", "cache_size", "cycle_option"}, [][]sqldriver.Value{{"1", "1", "9", "1", "0", int64(0)}}, nil
	}}
	d := &Driver{q: server.Open(t)}
	sequences := []*metadatapb.SequenceMetadata{{Name: "s0"}, {Name: "s1"}, {Name: "s2"}}
	if err := d.readMariaDBSequenceAttributes(context.Background(), "app", sequences); err != nil {
		t.Fatal(err)
	}
	if sequences[0].MaxValue != "9" || sequences[1].MaxValue != "" || sequences[2].MaxValue != "9" {
		t.Errorf("sequences = %v, want attributes on s0 and s2 alone", sequences)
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
	for _, role := range roles {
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
				if name == "no_escapes_comment" {
					// The server doubles the backslash, which would then stay
					// doubled under the event's sql_mode.
					want = strings.Replace(want, `C:\\dir`, `C:\dir`, 1)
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
