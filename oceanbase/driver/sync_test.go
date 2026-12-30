package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oceanbase/catalog"
	"github.com/bytebase/omni/oceanbase/internal/testcontainer"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata/sync and testdata/dump from this run")

func openTestDriver(t *testing.T, dbName string) *Driver {
	t.Helper()
	testcontainer.Reset(t, func(ctx context.Context, db *sql.DB) error {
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
	d := openTestDriver(t, "omni_sync_corpus")
	execCorpus(t, d.db, string(corpus))
	got, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "sync", "default.json")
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
		t.Errorf("SyncDatabase differs from %s (-want +got):\n%s", golden, diff)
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
	testcontainer.Reset(t, func(ctx context.Context, db *sql.DB) error {
		dbRows, err := db.QueryContext(ctx, "SELECT SCHEMA_NAME FROM information_schema.SCHEMATA")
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
			lower := strings.ToLower(name)
			if lower == "information_schema" || lower == "mysql" || lower == "oceanbase" || lower == "sys" || lower == "test" || strings.HasPrefix(lower, "__") {
				continue
			}
			extraDBs = append(extraDBs, name)
		}
		_ = dbRows.Close()
		for _, name := range extraDBs {
			rRows, err := db.QueryContext(ctx, "SELECT ROUTINE_TYPE, ROUTINE_NAME FROM INFORMATION_SCHEMA.ROUTINES WHERE ROUTINE_SCHEMA = ?", name)
			if err != nil {
				return err
			}
			var dropRoutines []string
			for rRows.Next() {
				var rt, rn string
				if err := rRows.Scan(&rt, &rn); err != nil {
					_ = rRows.Close()
					return err
				}
				dropRoutines = append(dropRoutines, fmt.Sprintf("DROP %s IF EXISTS %s.%s", rt, quoteBacktick(name), quoteBacktick(rn)))
			}
			_ = rRows.Close()
			for _, stmt := range dropRoutines {
				if _, err := db.ExecContext(ctx, stmt); err != nil {
					return err
				}
			}
			if _, err := db.ExecContext(ctx, "DROP DATABASE IF EXISTS "+quoteBacktick(name)); err != nil {
				return err
			}
		}

		uRows, err := db.QueryContext(ctx, "SELECT user, host FROM mysql.user WHERE user LIKE 'sync_%'")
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
			if _, err := db.ExecContext(ctx, fmt.Sprintf("DROP USER IF EXISTS %s@%s", quoteSingle(u[0]), quoteSingle(u[1]))); err != nil {
				return err
			}
		}

		for _, stmt := range []string{
			"CREATE DATABASE sync_inst_db CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci",
			"CREATE USER 'sync_reader'@'%' IDENTIFIED BY 'reader-pass'",
			"GRANT SELECT ON sync_inst_db.* TO 'sync_reader'@'%'",
		} {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	})
	db := testcontainer.OpenWith(t, testcontainer.Options{MultiStatements: true})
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
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	out := string(b) + "\n"

	golden := filepath.Join("testdata", "sync", "instance.json")
	if *update {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), out); diff != "" {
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

// TestTriggerBody pins the header ACTION_STATEMENT repeats. The pinned server's answers
// cover a plain body, a BEGIN…END one and an order clause; a quoted name, a body that
// holds the header's own words, and a label named like an order clause pin the scan.
func TestTriggerBody(t *testing.T) {
	for _, tc := range []struct {
		name, statement, want string
	}{
		{
			name:      "single statement",
			statement: "TRIGGER trg_1 BEFORE INSERT ON trg_t FOR EACH ROW SET NEW.v = 1",
			want:      "SET NEW.v = 1",
		},
		{
			name:      "compound statement",
			statement: "TRIGGER trg_1 BEFORE INSERT ON trg_t FOR EACH ROW BEGIN IF NEW.v < 0 THEN SET NEW.v = 0; END IF; END",
			want:      "BEGIN IF NEW.v < 0 THEN SET NEW.v = 0; END IF; END",
		},
		{
			name:      "quoted names",
			statement: "TRIGGER `trg odd` AFTER DELETE ON `trg_t` FOR EACH ROW INSERT INTO trg_t (id) VALUES (1)",
			want:      "INSERT INTO trg_t (id) VALUES (1)",
		},
		{
			name:      "body holds the header's words",
			statement: "TRIGGER t1 BEFORE UPDATE ON t FOR EACH ROW SET NEW.x = 'FOR EACH ROW'",
			want:      "SET NEW.x = 'FOR EACH ROW'",
		},
		{
			name:      "follows clause",
			statement: "TRIGGER trg_2 BEFORE INSERT ON trg_t FOR EACH ROW FOLLOWS `trg 1` SET NEW.v = 2",
			want:      "SET NEW.v = 2",
		},
		{
			name:      "precedes clause",
			statement: "TRIGGER trg_0 BEFORE INSERT ON trg_t FOR EACH ROW precedes trg_1 SET NEW.v = 0",
			want:      "SET NEW.v = 0",
		},
		{
			name:      "label named follows",
			statement: "TRIGGER trg_l BEFORE UPDATE ON trg_t FOR EACH ROW follows: BEGIN SET NEW.v = 3; END follows",
			want:      "follows: BEGIN SET NEW.v = 3; END follows",
		},
		{
			name:      "already a body",
			statement: "SET NEW.v = 1",
			want:      "SET NEW.v = 1",
		},
		{
			name:      "no header terminator",
			statement: "TRIGGER t1 BEFORE UPDATE ON t",
			want:      "TRIGGER t1 BEFORE UPDATE ON t",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := triggerBody(tc.statement); got != tc.want {
				t.Errorf("triggerBody(%q) = %q, want %q", tc.statement, got, tc.want)
			}
		})
	}
}

// TestTemporalDefaultWithPrecision pins the precision a temporal default takes from its
// column type, which OceanBase leaves out of COLUMN_DEFAULT.
func TestTemporalDefaultWithPrecision(t *testing.T) {
	for _, tc := range []struct {
		value, columnType, want string
	}{
		{"CURRENT_TIMESTAMP", "datetime(6)", "CURRENT_TIMESTAMP(6)"},
		{"CURRENT_TIMESTAMP", "timestamp(3)", "CURRENT_TIMESTAMP(3)"},
		{"CURRENT_TIMESTAMP", "datetime", "CURRENT_TIMESTAMP"},
		{"CURRENT_TIMESTAMP(6)", "datetime(6)", "CURRENT_TIMESTAMP(6)"},
		{"CURRENT_DATE", "date", "CURRENT_DATE"},
		{"CURRENT_TIME", "time(2)", "CURRENT_TIME(2)"},
	} {
		if got := temporalDefaultWithPrecision(tc.value, tc.columnType); got != tc.want {
			t.Errorf("temporalDefaultWithPrecision(%q, %q) = %q, want %q", tc.value, tc.columnType, got, tc.want)
		}
	}
}

// TestEventBody pins the statement an event runs, from the EVENT_DEFINITION OceanBase
// states, which leaves out the BEGIN ... END around several statements.
func TestEventBody(t *testing.T) {
	for _, tc := range []struct{ definition, want string }{
		{"", ""},
		{"DELETE FROM t", "DELETE FROM t"},
		{"DELETE FROM t;", "DELETE FROM t"},
		{"DELETE FROM t WHERE a = ';'", "DELETE FROM t WHERE a = ';'"},
		{"DELETE FROM t;DELETE FROM u;", "BEGIN DELETE FROM t;DELETE FROM u; END"},
	} {
		if got := eventBody(tc.definition); got != tc.want {
			t.Errorf("eventBody(%q) = %q, want %q", tc.definition, got, tc.want)
		}
	}
}

// eventRowsDriver answers the event query with the rows a test sets, so the
// recreated-database case needs no server.
type eventRowsDriver struct{ rows [][]sqldriver.Value }

func (eventRowsDriver) Open(string) (sqldriver.Conn, error) { return eventRowsConn{}, nil }

type eventRowsConn struct{}

func (eventRowsConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (eventRowsConn) Close() error                           { return nil }
func (eventRowsConn) Begin() (sqldriver.Tx, error)           { return nil, sqldriver.ErrSkip }

func (eventRowsConn) QueryContext(context.Context, string, []sqldriver.NamedValue) (sqldriver.Rows, error) {
	return &eventRows{d: testEventRows}, nil
}

// eventRows returns the duplicate rows a dropped database's event and the
// database created again under its name both list.
type eventRows struct {
	d    [][]sqldriver.Value
	idx  int
	done bool
}

func (r *eventRows) Columns() []string {
	return []string{"EVENT_NAME", "DEFINER", "EXECUTE_AT", "INTERVAL_VALUE", "INTERVAL_FIELD", "STARTS", "ENDS", "STATUS", "ON_COMPLETION", "EVENT_COMMENT", "TIME_ZONE", "SQL_MODE", "EVENT_DEFINITION"}
}
func (r *eventRows) Close() error { return nil }
func (r *eventRows) Next(dest []sqldriver.Value) error {
	if r.idx >= len(r.d) {
		return io.EOF
	}
	copy(dest, r.d[r.idx])
	r.idx++
	return nil
}

var testEventRows = [][]sqldriver.Value{
	{"e", "root@%", "", "1", "DAY", "2030-01-01 00:00:00", "", "DISABLED", "PRESERVE", "", "SYSTEM", "ONLY_FULL_GROUP_BY", "INSERT INTO t VALUES (1)"},
	{"e", "root@%", "", "1", "DAY", "2030-01-01 00:00:00", "", "DISABLED", "PRESERVE", "", "SYSTEM", "ONLY_FULL_GROUP_BY", "INSERT INTO t VALUES (1)"},
}

// TestGetEventListDeduplicatesRecreatedDatabaseEvents pins the case
// information_schema.EVENTS cannot state: a database created again under a
// dropped one's name lists that database's event until OceanBase forgets it,
// and the sync must list the name once.
func TestGetEventListDeduplicatesRecreatedDatabaseEvents(t *testing.T) {
	sql.Register("test_oceanbase_event_rows", eventRowsDriver{})
	db, err := sql.Open("test_oceanbase_event_rows", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	d := &Driver{db: db, q: db, databaseName: "db"}
	events, err := d.getEventList(context.Background(), "db")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("getEventList returned %d events, want 1: %+v", len(events), events)
	}
}

// TestExternalTableFacts reads the LOCATION, PATTERN and FORMAT clauses SHOW
// CREATE TABLE states, and leaves them empty when the statement has none.
func TestExternalTableFacts(t *testing.T) {
	ddl := "CREATE EXTERNAL TABLE `ext_t` (\n" +
		"  `c1` int(11) GENERATED ALWAYS AS (metadata$filecol1),\n" +
		"  `c2` varchar(10) GENERATED ALWAYS AS (metadata$filecol2)\n" +
		") \n" +
		"LOCATION='file:///tmp'\n" +
		"AUTO_REFRESH = OFF\n" +
		"FORMAT (\n" +
		"  TYPE = 'CSV',\n" +
		"  ENCODING = 'utf8mb4'\n" +
		") DEFAULT CHARSET = utf8mb4"
	location, pattern, autoRefresh, format := externalTableFacts(ddl)
	if location != "file:///tmp" {
		t.Errorf("location = %q, want %q", location, "file:///tmp")
	}
	if format != "TYPE = 'CSV', ENCODING = 'utf8mb4'" {
		t.Errorf("format = %q, want %q", format, "TYPE = 'CSV', ENCODING = 'utf8mb4'")
	}
	if pattern != "" {
		t.Errorf("pattern = %q, want empty", pattern)
	}
	if autoRefresh != "OFF" {
		t.Errorf("auto refresh = %q, want %q", autoRefresh, "OFF")
	}

	location, pattern, autoRefresh, format = externalTableFacts("CREATE EXTERNAL TABLE `ext_t` (`c1` int) LOCATION='file:///tmp' PATTERN='.*[.]csv' AUTO_REFRESH = IMMEDIATE")
	if location != "file:///tmp" || pattern != ".*[.]csv" || autoRefresh != "IMMEDIATE" || format != "" {
		t.Errorf("without FORMAT = %q, %q, %q, %q; want %q, %q, %q, empty", location, pattern, autoRefresh, format, "file:///tmp", ".*[.]csv", "IMMEDIATE")
	}

	// A MySQL backslash escape in a column comment must not end the quote
	// before LOCATION and FORMAT.
	ddl = "CREATE EXTERNAL TABLE `ext_t` (`c1` int COMMENT 'owner\\'s note') " +
		"LOCATION='file:///tmp/it\\'s' FORMAT (TYPE = 'CSV')"
	location, pattern, autoRefresh, format = externalTableFacts(ddl)
	if location != "file:///tmp/it's" {
		t.Errorf("escaped location = %q, want %q", location, "file:///tmp/it's")
	}
	if pattern != "" {
		t.Errorf("escaped pattern = %q, want empty", pattern)
	}
	if autoRefresh != "" {
		t.Errorf("escaped auto refresh = %q, want empty", autoRefresh)
	}
	if format != "TYPE = 'CSV'" {
		t.Errorf("escaped format = %q, want %q", format, "TYPE = 'CSV'")
	}
}

type stubQueryDriver struct {
	err error
}

func (s stubQueryDriver) Open(string) (sqldriver.Conn, error) { return stubQueryConn(s), nil }

type stubQueryConn struct {
	err error
}

func (stubQueryConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (stubQueryConn) Close() error                           { return nil }
func (stubQueryConn) Begin() (sqldriver.Tx, error)           { return nil, sqldriver.ErrSkip }
func (c stubQueryConn) QueryContext(context.Context, string, []sqldriver.NamedValue) (sqldriver.Rows, error) {
	return nil, c.err
}

var (
	stubMViewErrMu sync.Mutex
	stubMViewErr   error
)

type stubMViewSwitchDriver struct{}

func (stubMViewSwitchDriver) Open(string) (sqldriver.Conn, error) { return stubMViewSwitchConn{}, nil }

type stubMViewSwitchConn struct{}

func (stubMViewSwitchConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (stubMViewSwitchConn) Close() error                           { return nil }
func (stubMViewSwitchConn) Begin() (sqldriver.Tx, error)           { return nil, sqldriver.ErrSkip }
func (stubMViewSwitchConn) QueryContext(context.Context, string, []sqldriver.NamedValue) (sqldriver.Rows, error) {
	stubMViewErrMu.Lock()
	err := stubMViewErr
	stubMViewErrMu.Unlock()
	return nil, err
}

func init() {
	sql.Register("test_oceanbase_mview_err", stubMViewSwitchDriver{})
}

func TestListMaterializedViewLogsErrorHandling(t *testing.T) {
	db, err := sql.Open("test_oceanbase_mview_err", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	d := &Driver{db: db, q: db, databaseName: "db"}

	for _, tc := range []struct {
		name    string
		err     error
		wantErr bool
	}{
		{
			name:    "privilege denied suppressed",
			err:     &gomysql.MySQLError{Number: 1142, Message: "SELECT command denied"},
			wantErr: false,
		},
		{
			name:    "catalog table missing suppressed",
			err:     &gomysql.MySQLError{Number: 1146, Message: "Table doesn't exist"},
			wantErr: false,
		},
		{
			name:    "transient connection error propagated",
			err:     &gomysql.MySQLError{Number: 1105, Message: "unknown internal failure"},
			wantErr: true,
		},
		{
			name:    "generic driver error propagated",
			err:     errors.New("connection reset by peer"),
			wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubMViewErrMu.Lock()
			stubMViewErr = tc.err
			stubMViewErrMu.Unlock()

			hasLog, logTables, gotErr := d.listMaterializedViewLogs(context.Background(), "db")
			if tc.wantErr {
				if gotErr == nil {
					t.Fatalf("listMaterializedViewLogs() err = nil, want %v", tc.err)
				}
				return
			}
			if gotErr != nil || hasLog != nil || logTables != nil {
				t.Fatalf("listMaterializedViewLogs() = (%v, %v, %v), want (nil, nil, nil)", hasLog, logTables, gotErr)
			}
		})
	}
}

// sessionSQLModeSetup holds what SHOW CREATE and QUOTE() print differently
// under another session sql_mode, a function created under its own session,
// and a table created under ANSI_QUOTES.
const sessionSQLModeSetup = "CREATE TABLE t (id INT PRIMARY KEY, name VARCHAR(20) DEFAULT 'x\\\\y' COMMENT 'it''s a\\\\b', CHECK (id > 0)) COMMENT 'tab''s'\n\n" +
	"CREATE TABLE k (id INT, KEY (id)) PARTITION BY KEY (id) PARTITIONS 2\n\n" +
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
	d := openTestDriver(t, "omni_session_sql_mode")
	execCorpus(t, d.db, sessionSQLModeSetup)
	want, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p := want.Schemas[0].Tables[1].Partitions[0]; p.Expression != "`a`, `b`" || p.Subpartitions[0].Expression != "`b`" {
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
}

// TestUpgradedEventsAreAsSynced upgrades the events of the corpus as a sync
// stored them before it stated their parts, and holds them to the parts and to
// a migration that finds nothing to do. That sync did not state who an event runs as.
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
		want = proto.CloneOf(want)
		want.Definer = ""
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
