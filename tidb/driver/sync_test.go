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
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	tidbanalysis "github.com/bytebase/omni/tidb/analysis"
	"github.com/bytebase/omni/tidb/internal/testcontainer"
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
	db := testcontainer.Open(t)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.ExecContext(context.Background(), "USE "+quoteBacktick(dbName)); err != nil {
		t.Fatal(err)
	}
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
		dbRows, err := db.QueryContext(ctx, "SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE LOWER(SCHEMA_NAME) NOT IN ('information_schema', 'metrics_schema', 'mysql', 'performance_schema', 'sys', 'test')")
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
			if _, err := db.ExecContext(ctx, fmt.Sprintf("DROP USER %s@%s", quoteSingle(u[0]), quoteSingle(u[1]))); err != nil {
				return err
			}
		}

		for _, stmt := range []string{
			"CREATE DATABASE sync_inst_db CHARACTER SET utf8mb4 COLLATE utf8mb4_bin",
			"CREATE USER 'sync_reader'@'%' IDENTIFIED BY 'reader-pass'",
			"GRANT SELECT ON sync_inst_db.* TO 'sync_reader'@'%'",
		} {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	})
	db := testcontainer.Open(t)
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
	db := testcontainer.Open(t)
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
	db := testcontainer.Open(t)
	t.Cleanup(func() { _ = db.Close() })
	for _, stmt := range []string{
		"CREATE TABLE omni_fk_remote.parent (id INT PRIMARY KEY)",
		"CREATE TABLE omni_fk_local.parent (id INT PRIMARY KEY)",
		`CREATE TABLE omni_fk_local.child (
			id INT PRIMARY KEY,
			local_id INT,
			qualified_id INT,
			remote_id INT,
			CONSTRAINT fk_local FOREIGN KEY (local_id) REFERENCES omni_fk_local.parent (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			CONSTRAINT fk_remote FOREIGN KEY (remote_id) REFERENCES omni_fk_remote.parent (id) ON DELETE CASCADE ON UPDATE RESTRICT
		)`,
	} {
		if _, err := db.ExecContext(context.Background(), stmt); err != nil {
			t.Fatal(err)
		}
	}

	d := &Driver{db: db, q: db, databaseName: "omni_fk_local"}
	fks, err := d.getForeignKeyList(context.Background(), "omni_fk_local")
	if err != nil {
		t.Fatal(err)
	}
	want := []*metadatapb.ForeignKeyMetadata{
		{Name: "fk_local", Columns: []string{"local_id"}, ReferencedTable: "parent", ReferencedColumns: []string{"id"}, OnDelete: "RESTRICT", OnUpdate: "RESTRICT", MatchType: "NONE"},
		{Name: "fk_remote", Columns: []string{"remote_id"}, ReferencedSchema: "omni_fk_remote", ReferencedTable: "parent", ReferencedColumns: []string{"id"}, OnDelete: "CASCADE", OnUpdate: "RESTRICT", MatchType: "NONE"},
	}
	if diff := cmp.Diff(want, fks["child"], protocmp.Transform()); diff != "" {
		t.Errorf("foreign keys diff (-want +got):\n%s", diff)
	}
}

type fakeSyncDriver struct{}

func (fakeSyncDriver) Open(string) (sqldriver.Conn, error) { return fakeSyncConn{}, nil }

type fakeSyncConn struct{}

func (fakeSyncConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (fakeSyncConn) Close() error                           { return nil }
func (fakeSyncConn) Begin() (sqldriver.Tx, error)           { return nil, sqldriver.ErrSkip }

func (fakeSyncConn) ExecContext(context.Context, string, []sqldriver.NamedValue) (sqldriver.Result, error) {
	return sqldriver.ResultNoRows, nil
}

func (fakeSyncConn) QueryContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	switch {
	case strings.Contains(query, "SELECT VERSION()"):
		return &fakeRows{cols: []string{"VERSION()"}, rows: [][]sqldriver.Value{{"8.0.11-TiDB-v8.5.5"}}}, nil
	case strings.Contains(query, "FROM information_schema.TIDB_INDEXES"):
		return &fakeRows{
			cols: []string{"TABLE_NAME", "KEY_NAME", "COLUMN_NAME", "SEQ_IN_INDEX", "NON_UNIQUE", "INDEX_COMMENT", "SUB_PART", "EXPRESSION", "IS_VISIBLE"},
			rows: [][]sqldriver.Value{
				{"t_vec", "PRIMARY", "id", int64(1), false, "", nil, nil, "YES"},
				{"t_vec", "idx_v", nil, int64(1), true, "", nil, "VEC_COSINE_DISTANCE(v)", "YES"},
				{"t_vec", "uk_k", "k", int64(1), false, "", nil, nil, "YES"},
			},
		}, nil
	case strings.Contains(query, "FROM information_schema.COLUMNS"):
		return &fakeRows{
			cols: []string{"TABLE_NAME", "COLUMN_NAME", "ORDINAL_POSITION", "COLUMN_DEFAULT", "IS_NULLABLE", "COLUMN_TYPE", "CHARACTER_SET_NAME", "COLLATION_NAME", "COLUMN_COMMENT", "GENERATION_EXPRESSION", "EXTRA"},
			rows: [][]sqldriver.Value{
				{"t_other", "id", int64(1), nil, "NO", "int", "", "", "''", nil, ""},
				{"t_other", "m", int64(2), nil, "NO", "int", "", "", "''", nil, ""},
				{"t_vec", "id", int64(1), nil, "NO", "int", "", "", "''", nil, ""},
				{"t_vec", "k", int64(2), nil, "NO", "int", "", "", "''", nil, ""},
				{"t_vec", "v", int64(3), nil, "YES", "vector(3)", "", "", "''", nil, ""},
			},
		}, nil
	case strings.Contains(query, "FROM information_schema.VIEWS"):
		return &fakeRows{cols: []string{"TABLE_NAME", "VIEW_DEFINITION", "SECURITY_TYPE", "CHECK_OPTION"}}, nil
	case strings.Contains(query, "FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS"):
		return &fakeRows{cols: []string{"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME", "COLUMN_NAME", "REFERENCED_TABLE_SCHEMA", "REFERENCED_TABLE_NAME", "REFERENCED_COLUMN_NAME", "DELETE_RULE", "UPDATE_RULE", "MATCH_OPTION"}}, nil
	case strings.Contains(query, "FROM information_schema.CHECK_CONSTRAINTS"):
		return &fakeRows{
			cols: []string{"CONSTRAINT_NAME", "CHECK_CLAUSE"},
			rows: [][]sqldriver.Value{
				{"chk_other", "(`m` < 100)"},
				{"chk_vec", "(`k` > 0)"},
			},
		}, nil
	case strings.Contains(query, "FROM information_schema.TIFLASH_REPLICA"):
		return &fakeRows{
			cols: []string{"TABLE_NAME", "REPLICA_COUNT", "LOCATION_LABELS"},
			rows: [][]sqldriver.Value{
				{"t_vec", int64(2), "zone, rack"},
			},
		}, nil
	case strings.Contains(query, "FROM information_schema.SEQUENCES"):
		return &fakeRows{cols: []string{"SEQUENCE_NAME", "START", "MIN_VALUE", "MAX_VALUE", "INCREMENT", "CYCLE", "CACHE_VALUE", "COMMENT"}}, nil
	case strings.Contains(query, "FROM INFORMATION_SCHEMA.PARTITIONS"):
		return &fakeRows{cols: []string{"TABLE_NAME", "PARTITION_NAME", "SUBPARTITION_NAME", "PARTITION_METHOD", "SUBPARTITION_METHOD", "PARTITION_EXPRESSION", "SUBPARTITION_EXPRESSION", "PARTITION_DESCRIPTION", "PARTITION_COMMENT"}}, nil
	case strings.Contains(query, "FROM information_schema.TABLES"):
		return &fakeRows{
			cols: []string{"TABLE_NAME", "TABLE_TYPE", "ENGINE", "TABLE_COLLATION", "TABLE_ROWS", "DATA_LENGTH", "INDEX_LENGTH", "DATA_FREE", "CREATE_OPTIONS", "TABLE_COMMENT", "SHARDING", "PK_TYPE", "POLICY"},
			rows: [][]sqldriver.Value{
				{"t_other", "BASE TABLE", "InnoDB", "utf8mb4_bin", int64(0), int64(0), int64(0), int64(0), "", "''", "", "CLUSTERED", ""},
				{"t_vec", "BASE TABLE", "InnoDB", "utf8mb4_bin", int64(0), int64(0), int64(0), int64(0), "", "''", "", "CLUSTERED", "p_hot"},
			},
		}, nil
	case strings.Contains(query, "SHOW CREATE TABLE"):
		if strings.Contains(query, "`t_other`") {
			ddl := "CREATE TABLE `t_other` (\n" +
				"  `id` int NOT NULL,\n" +
				"  `m` int NOT NULL,\n" +
				"  CONSTRAINT `chk_other` CHECK ((`m` < 100))\n" +
				") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin"
			return &fakeRows{cols: []string{"Table", "Create Table"}, rows: [][]sqldriver.Value{{"t_other", ddl}}}, nil
		}
		ddl := "CREATE TABLE `t_vec` (\n" +
			"  `id` int NOT NULL,\n" +
			"  `k` int NOT NULL,\n" +
			"  `v` vector(3) DEFAULT NULL,\n" +
			"  PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,\n" +
			"  UNIQUE KEY `uk_k` (`k`) /*T![global_index] GLOBAL */,\n" +
			"  VECTOR INDEX `idx_v`((VEC_COSINE_DISTANCE(`v`))) USING HNSW,\n" +
			"  CONSTRAINT `chk_vec` CHECK ((`k` > 0))\n" +
			") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMPRESSION='`custom`' /*T![placement] PLACEMENT POLICY=`p_hot` */"
		return &fakeRows{cols: []string{"Table", "Create Table"}, rows: [][]sqldriver.Value{{"t_vec", ddl}}}, nil
	case strings.Contains(query, "FROM information_schema.SCHEMATA"):
		return &fakeRows{
			cols: []string{"DEFAULT_CHARACTER_SET_NAME", "DEFAULT_COLLATION_NAME", "TIDB_PLACEMENT_POLICY_NAME"},
			rows: [][]sqldriver.Value{{"utf8mb4", "utf8mb4_bin", "p_db"}},
		}, nil
	default:
		return nil, fmt.Errorf("unexpected query: %s", query)
	}
}

type fakeRows struct {
	cols []string
	rows [][]sqldriver.Value
	idx  int
}

func (r *fakeRows) Columns() []string { return r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []sqldriver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func init() {
	sql.Register("test_tidb_fake_sync", fakeSyncDriver{})
}

func TestSyncTiFlashVectorGlobalAndPlacementPolicy(t *testing.T) {
	db, err := sql.Open("test_tidb_fake_sync", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	d := &Driver{db: db, databaseName: "app"}
	meta, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if meta.PlacementPolicy != "p_db" {
		t.Fatalf("db PlacementPolicy = %q, want p_db", meta.PlacementPolicy)
	}
	if len(meta.Schemas) != 1 || len(meta.Schemas[0].Tables) != 2 {
		t.Fatalf("unexpected schemas/tables: %+v", meta.Schemas)
	}
	byTbl := map[string]*metadatapb.TableMetadata{}
	for _, tbl := range meta.Schemas[0].Tables {
		byTbl[tbl.Name] = tbl
	}
	if chk := byTbl["t_other"].CheckConstraints; len(chk) != 1 || chk[0].Expression != "(`m` < 100)" {
		t.Fatalf("t_other checks = %+v", chk)
	}
	tbl := byTbl["t_vec"]
	if chk := tbl.CheckConstraints; len(chk) != 1 || chk[0].Expression != "(`k` > 0)" {
		t.Fatalf("t_vec checks = %+v", chk)
	}
	if tbl.TiflashReplica != 2 || len(tbl.TiflashLocationLabels) != 2 || tbl.TiflashLocationLabels[0] != "zone" || tbl.TiflashLocationLabels[1] != "rack" {
		t.Fatalf("TiFlash = (%d, %v), want (2, [zone rack])", tbl.TiflashReplica, tbl.TiflashLocationLabels)
	}
	if tbl.PlacementPolicy != "p_hot" {
		t.Fatalf("table PlacementPolicy = %q, want p_hot", tbl.PlacementPolicy)
	}
	if tbl.CreateOptions != "compression='`custom`'" {
		t.Fatalf("CreateOptions = %q", tbl.CreateOptions)
	}
	idxByName := map[string]*metadatapb.IndexMetadata{}
	for _, idx := range tbl.Indexes {
		idxByName[idx.Name] = idx
	}
	if idx := idxByName["idx_v"]; idx == nil || !idx.IsVector || idx.Type != "HNSW" {
		t.Fatalf("vector index = %+v, want IsVector+HNSW", idx)
	}
	if idx := idxByName["uk_k"]; idx == nil || !idx.IsGlobal {
		t.Fatalf("global index = %+v, want IsGlobal=true", idx)
	}

	var dumpBuf strings.Builder
	if err := d.Dump(context.Background(), &dumpBuf, meta); err != nil {
		t.Fatal(err)
	}
	dumped := dumpBuf.String()
	for _, want := range []string{
		"ALTER DATABASE PLACEMENT POLICY=`p_db`;",
		"VECTOR INDEX `idx_v`",
		"/*T![global_index] GLOBAL */",
		"COMPRESSION='`custom`'",
		"ALTER TABLE `t_vec` SET TIFLASH REPLICA 2 LOCATION LABELS 'zone', 'rack';",
	} {
		if !strings.Contains(dumped, want) {
			t.Errorf("Dump missing %q:\n%s", want, dumped)
		}
	}
}

// sessionSQLModeSetup holds what SHOW CREATE and QUOTE() print differently
// under another session sql_mode, and a table created under ANSI_QUOTES.
const sessionSQLModeSetup = "CREATE TABLE t (id INT PRIMARY KEY, name VARCHAR(20) DEFAULT 'x\\\\y' COMMENT 'it''s a\\\\b') COMMENT 'tab''s'\n\n" +
	"CREATE TABLE k (id INT, KEY (id)) PARTITION BY KEY (id) PARTITIONS 2\n\n" +
	"CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v AS SELECT id, name FROM t WHERE id > 1 WITH CASCADED CHECK OPTION\n\n" +
	"SET SESSION sql_mode = 'ANSI_QUOTES'\n\n" +
	"CREATE TABLE rc (a INT, b INT) PARTITION BY RANGE COLUMNS(a, b) (PARTITION p0 VALUES LESS THAN (1, 2))\n\n" +
	"SET SESSION sql_mode = DEFAULT\n\n" +
	"CREATE VIEW vb AS SELECT 'a\\\\b' AS x, 'é' AS y"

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

// TestSyncConstantDefaultUnderOnUpdate holds a constant DATETIME or TIMESTAMP
// default on a column with ON UPDATE CURRENT_TIMESTAMP to its literal. TiDB
// states DEFAULT_GENERATED for every such column, as it does for an
// expression default. The dump restores the literal, and a migration between
// two snapshots that differ on the table loads both and applies (BYT-10800).
func TestSyncConstantDefaultUnderOnUpdate(t *testing.T) {
	ctx := context.Background()
	const dbName = "omni_on_update_default"
	// The zero dates need a sql_mode without NO_ZERO_DATE. The pool holds one
	// connection, so the restore and the migration run under it too.
	const setup = "SET SESSION sql_mode = ''\n\n" + `CREATE TABLE t (
	id BIGINT PRIMARY KEY,
	zero_ts TIMESTAMP NOT NULL DEFAULT '0000-00-00 00:00:00' ON UPDATE CURRENT_TIMESTAMP,
	zero_dt3 DATETIME(3) NOT NULL DEFAULT '0000-00-00 00:00:00.000' ON UPDATE CURRENT_TIMESTAMP(3),
	dt DATETIME NOT NULL DEFAULT '2020-01-01 00:00:00' ON UPDATE CURRENT_TIMESTAMP,
	dt6 DATETIME(6) DEFAULT '2020-01-01 00:00:00.123456' ON UPDATE CURRENT_TIMESTAMP(6),
	expr DATETIME DEFAULT (DATE_FORMAT(NOW(), '%Y-%m-%d')) ON UPDATE CURRENT_TIMESTAMP,
	now_ts TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
)`
	source, restored := dumpAndRestore(t, dbName, setup)
	defaults := map[string]string{}
	for _, col := range source.GetSchemas()[0].GetTables()[0].GetColumns() {
		defaults[col.GetName()] = col.GetDefault()
	}
	want := map[string]string{
		"id":       "",
		"zero_ts":  "'0000-00-00 00:00:00'",
		"zero_dt3": "'0000-00-00 00:00:00.000'",
		"dt":       "'2020-01-01 00:00:00'",
		"dt6":      "'2020-01-01 00:00:00.123456'",
		"expr":     "(date_format(now(), _utf8mb4'%Y-%m-%d'))",
		"now_ts":   "CURRENT_TIMESTAMP",
	}
	if diff := cmp.Diff(want, defaults); diff != "" {
		t.Errorf("synced defaults differ (-want +got):\n%s", diff)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored database differs from source (-source +restored):\n%s", diff)
	}

	d := &Driver{db: testcontainer.Open(t), databaseName: dbName}
	for _, stmt := range []string{"SET SESSION sql_mode = ''", "USE " + dbName, "ALTER TABLE t ALTER COLUMN dt SET DEFAULT '2021-06-01 12:00:00'"} {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	changed, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	migration, err := tidbanalysis.Engine.MetadataMigration(ctx, analysis.MetadataMigrationRequest{
		From: &analysis.Database{Name: dbName, Metadata: changed},
		To:   &analysis.Database{Name: dbName, Metadata: source},
	})
	if err != nil {
		t.Fatal(err)
	}
	if migration == "" {
		t.Fatal("no migration between snapshots that differ on dt's default")
	}
	for _, stmt := range splitLikeMySQLClient(migration) {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("applying migration statement:\n%s\nerr: %v", stmt, err)
		}
	}
	migrated, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if diff := restoreDiff(source, migrated); diff != "" {
		t.Errorf("migrated database differs from source (-source +migrated):\n%s\nmigration:\n%s", diff, migration)
	}
}
