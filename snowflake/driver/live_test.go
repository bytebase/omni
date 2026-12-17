package driver

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/snowflakedb/gosnowflake/v2"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/enginetest"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/internal/testcontainer"
)

// The recorded tests replay tapes of one scratch account, and record against it
// again under OMNI_RECORD=1 with SNOWFLAKE_DSN set. The corpus they read is
// testdata/corpus.sql.
//
// The TestLive* tests reach an account and skip with the variable's name when
// none is set: TestLiveSyncInstance reads the account's users, whose names do not
// belong in a tape, and TestLiveSyncDatabaseShare needs a second account that
// shares a database in.

// dsnVariables are the environment variables a live test accepts, in the order
// it reads them.
var dsnVariables = []string{"SNOWFLAKE_DSN", "SNOWFLAKE_COMPAT_DSN"}

// liveConfig reads the account's connection settings out of the first DSN
// variable that is set, and skips the test when none is. The DSN is written in
// gosnowflake's own form, user[:password]@account[/database][?warehouse=w],
// which is the form a Snowflake user already has.
func liveConfig(t *testing.T) driver.Config {
	t.Helper()
	var dsn, variable string
	for _, name := range dsnVariables {
		if value := os.Getenv(name); value != "" {
			dsn, variable = value, name
			break
		}
	}
	if dsn == "" {
		t.Skipf("no %s to reach an account: the live tests need a scratch Snowflake account (a trial instance works), and skip rather than reach a stand-in", strings.Join(dsnVariables, " or "))
	}

	config, err := gosnowflake.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("%s does not parse as a Snowflake DSN: %v", variable, err)
	}
	// The client states the account and the region apart, and derives the host
	// from them; a DSN that names an endpoint of its own is written in the
	// account@host form instead (VERIFY.md).
	host := config.Account
	if host == "" {
		host = config.Host
	}
	if host == "" {
		t.Fatalf("%s names no account", variable)
	}
	cfg := driver.Config{
		Host:     host,
		User:     config.User,
		Password: config.Password,
		Database: config.Database,
	}
	if config.Port != 0 {
		cfg.Port = strconv.Itoa(config.Port)
	}
	options := Options{Region: config.Region, Warehouse: config.Warehouse, Role: config.Role}
	if config.PrivateKey != nil {
		der, err := x509.MarshalPKCS8PrivateKey(config.PrivateKey)
		if err != nil {
			t.Fatalf("%s holds an unreadable private key: %v", variable, err)
		}
		options.PrivateKey = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	}
	cfg.Options = options
	return cfg
}

// openLive returns an open driver for the account the environment names.
func openLive(t *testing.T) *Driver {
	t.Helper()
	d, err := Open(context.Background(), liveConfig(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	return d
}

// openTape returns a driver on the database the tapes were recorded against,
// whose connection answers from t's tape.
func openTape(t *testing.T) *Driver {
	t.Helper()
	d := &Driver{db: testcontainer.Open(t), databaseName: testcontainer.Database}
	if err := d.Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	return d
}

// TestLiveSyncInstance reads the account's version, databases and users, and
// pins the two things every other live test stands on: the version reads, and
// the database the driver connects to is listed.
func TestLiveSyncInstance(t *testing.T) {
	d := openLive(t)

	instance, err := d.SyncInstance(context.Background())
	if err != nil {
		t.Fatalf("SyncInstance: %v (VERIFY.md: the login needs a role that can read SNOWFLAKE.ACCOUNT_USAGE and SHOW SHARES)", err)
	}
	if instance.Version == "" {
		t.Error("Version is empty, want CURRENT_VERSION()'s answer")
	}
	if len(instance.Roles) == 0 {
		t.Error("Roles is empty, want the account's users")
	}
	var found bool
	for _, database := range instance.Databases {
		if database.Name == d.databaseName {
			found = true
		}
	}
	if !found {
		t.Errorf("Databases does not hold %q", d.databaseName)
	}
}

// TestSyncDatabase reads the schema of the database the driver connects to:
// the queries a sync sends, and the metadata they produce.
func TestSyncDatabase(t *testing.T) {
	d := openTape(t)

	database, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatalf("SyncDatabase: %v", err)
	}
	if database.Name != d.databaseName {
		t.Errorf("Name = %q, want %q", database.Name, d.databaseName)
	}
	if len(database.Schemas) == 0 {
		t.Fatal("Schemas is empty, want at least PUBLIC")
	}
	var foundPublic bool
	for _, schema := range database.Schemas {
		if schema.Name == "PUBLIC" {
			foundPublic = true
		}
	}
	if !foundPublic {
		t.Error("Schemas does not hold PUBLIC")
	}
	checkGolden(t, filepath.Join("testdata", "sync", database.Name+".json"), protojson.Format(database), func(body string) bool {
		want := &metadatapb.DatabaseSchemaMetadata{}
		if err := protojson.Unmarshal([]byte(body), want); err != nil {
			t.Fatalf("read the golden: %v", err)
		}
		return proto.Equal(database, want)
	})
}

// checkGolden writes got to path in a recording, and holds it to the committed
// file in a replay. same compares the file's content with it.
func checkGolden(t *testing.T, path, got string, same func(body string) bool) {
	t.Helper()
	if enginetest.Recording(t) && !enginetest.Verifying(t) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.TrimRight(got, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s (record it): %v", path, err)
	}
	if !same(string(body)) {
		t.Errorf("the answer differs from %s:\n%s", path, got)
	}
}

// TestLiveSyncDatabaseShare covers the inbound-share branch of
// getDatabaseNames: a database a second account shared in is left out of the
// account's list, because a share is immutable and its DDL is not the account's
// to read.
//
// Creating the share needs a second Snowflake account, so the test reads what
// this account's SHOW SHARES answers instead of naming a database in the
// environment, and skips when the account consumes no share at all.
func TestLiveSyncDatabaseShare(t *testing.T) {
	ctx := context.Background()
	d := openLive(t)

	session, err := d.Session(ctx)
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	defer func() { _ = session.Close() }()
	results, err := session.Query(ctx, "SHOW SHARES", driver.QueryOptions{})
	if err != nil {
		t.Fatalf("Query SHOW SHARES: %v", err)
	}
	if len(results) != 1 || results[0].Err != nil {
		t.Fatalf("SHOW SHARES = %+v, want one result carrying no error", results)
	}
	shared := inboundShareDatabases(t, results[0])
	if len(shared) == 0 {
		t.Skipf("no inbound share on this account: the branch needs a second Snowflake account that shares a database into this one, so SHOW SHARES reports it as INBOUND and there is one for the sync to leave out (VERIFY.md step 2)")
	}

	instance, err := d.SyncInstance(ctx)
	if err != nil {
		t.Fatalf("SyncInstance: %v", err)
	}
	listed := make(map[string]bool, len(instance.Databases))
	for _, database := range instance.Databases {
		listed[database.Name] = true
	}
	for _, name := range shared {
		if listed[name] {
			t.Errorf("Databases holds %q, which SHOW SHARES reports as an inbound share", name)
		}
	}
}

// inboundShareDatabases reads the database names a SHOW SHARES answer states for
// its INBOUND rows. The columns are read by name, as the driver reads them.
func inboundShareDatabases(t *testing.T, result *driver.Result) []string {
	t.Helper()
	kindIndex, databaseIndex := -1, -1
	for i, column := range result.Columns {
		switch {
		case strings.EqualFold(column.Name, "kind"):
			kindIndex = i
		case strings.EqualFold(column.Name, "database_name"):
			databaseIndex = i
		}
	}
	if kindIndex < 0 || databaseIndex < 0 {
		t.Fatalf("SHOW SHARES Columns = %+v, want kind and database_name", result.Columns)
	}
	var shared []string
	for _, row := range result.Rows {
		if kindIndex >= len(row) || databaseIndex >= len(row) {
			t.Fatalf("SHOW SHARES row = %+v, want a cell per column", row)
		}
		if row[kindIndex].Kind != driver.String || row[kindIndex].String != "INBOUND" {
			continue
		}
		if name := row[databaseIndex].String; name != "" {
			shared = append(shared, name)
		}
	}
	return shared
}

// TestQuery runs statements through a session: a query that returns rows, a
// command that reports affected rows, the limit rewrite and the plan.
func TestQuery(t *testing.T) {
	ctx := context.Background()
	d := openTape(t)

	session, err := d.Session(ctx)
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	defer session.Close()

	// A query: one row, one fixed-point column.
	results, err := session.Query(ctx, "SELECT 1 AS N", driver.QueryOptions{})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	result := results[0]
	if result.Err != nil {
		t.Fatalf("result error: %v", result.Err)
	}
	if len(result.Columns) != 1 || result.Columns[0].Name != "N" || result.Columns[0].TypeName != "FIXED" {
		t.Errorf("Columns = %+v, want one FIXED column N", result.Columns)
	}
	if len(result.Rows) != 1 || len(result.Rows[0]) != 1 || result.Rows[0][0].Int64 != 1 {
		t.Errorf("Rows = %+v, want one row holding int64 1", result.Rows)
	}

	// The limit rewrite caps a union.
	limited, err := session.Query(ctx, "SELECT 1 AS N UNION ALL SELECT 2", driver.QueryOptions{Limit: 1})
	if err != nil {
		t.Fatalf("Query with Limit: %v", err)
	}
	if len(limited) != 1 || len(limited[0].Rows) != 1 {
		t.Errorf("limited results = %+v, want one result holding one row", limited)
	}

	// A command: the result reports affected rows and no rows.
	created, err := session.Query(ctx, "CREATE TEMPORARY TABLE omni_query_probe (A INT)", driver.QueryOptions{})
	if err != nil {
		t.Fatalf("Query with a command: %v", err)
	}
	if len(created) != 1 || created[0].AffectedRows == nil {
		t.Errorf("command results = %+v, want one result reporting affected rows", created)
	}

	// A plan: rows of operations, marked as a plan.
	planned, err := session.Query(ctx, "SELECT * FROM omni_query_probe", driver.QueryOptions{Explain: true})
	if err != nil {
		t.Fatalf("Query with Explain: %v", err)
	}
	if len(planned) != 1 || planned[0].Plan == nil || planned[0].Plan.Format != "text" {
		t.Errorf("explained results = %+v, want one result carrying a text plan", planned)
	}
	if strings.HasPrefix(planned[0].Statement, "EXPLAIN EXPLAIN") {
		t.Errorf("Statement = %q, want one EXPLAIN", planned[0].Statement)
	}

	// A failing statement's error is the server's own.
	failed, err := session.Query(ctx, "SELECT * FROM omni_no_such_table", driver.QueryOptions{})
	if err != nil {
		t.Fatalf("Query with a failing statement: %v", err)
	}
	if len(failed) != 1 || failed[0].Err == nil {
		t.Fatalf("failing results = %+v, want one result carrying an error", failed)
	}
	var serverError *gosnowflake.SnowflakeError
	if !errors.As(failed[0].Err, &serverError) {
		t.Errorf("error = %T, want the server's *gosnowflake.SnowflakeError", failed[0].Err)
	}
}

// TestExecute runs a script in one transaction and then one that fails, and
// checks the failure leaves nothing behind.
func TestExecute(t *testing.T) {
	ctx := context.Background()
	d := openTape(t)

	// Execute sets no schema, and a login that names none has none, so a script
	// qualifies its names.
	//
	// A table the database keeps, not a temporary one: a temporary table lives
	// in the session that made it, and Execute's connection ends with the call.
	if _, err := d.Execute(ctx, "CREATE TABLE PUBLIC.omni_execute_probe (A INT)", driver.ExecuteOptions{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	t.Cleanup(func() {
		cleanup, err := d.Session(context.Background())
		if err != nil {
			return
		}
		defer func() { _ = cleanup.Close() }()
		_, _ = cleanup.Query(context.Background(), "DROP TABLE IF EXISTS PUBLIC.omni_execute_probe", driver.QueryOptions{})
	})
	affected, err := d.Execute(ctx, "INSERT INTO PUBLIC.omni_execute_probe VALUES (1), (2)", driver.ExecuteOptions{})
	if err != nil {
		t.Fatalf("Execute insert: %v", err)
	}
	if affected != 2 {
		t.Errorf("affected rows = %d, want 2", affected)
	}

	// A failing statement rolls the transaction back: neither row is inserted.
	if _, err := d.Execute(ctx, "INSERT INTO PUBLIC.omni_execute_probe VALUES (3); INSERT INTO PUBLIC.omni_execute_probe VALUES ('not an int')", driver.ExecuteOptions{}); err == nil {
		t.Error("Execute accepted a script whose second statement fails")
	}
	session, err := d.Session(ctx)
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	defer session.Close()
	results, err := session.Query(ctx, "SELECT COUNT(*) AS C FROM PUBLIC.omni_execute_probe", driver.QueryOptions{})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(results) != 1 || len(results[0].Rows) != 1 || results[0].Rows[0][0].Int64 != 2 {
		t.Errorf("count = %+v, want 2 after the rollback", results)
	}
}

// TestDump writes the database's own definition and checks the statements a
// dump must not write: the CREATE DATABASE it opens with, and any CREATE OR
// REPLACE that would replace an object the target holds.
func TestDump(t *testing.T) {
	d := openTape(t)

	var out strings.Builder
	if err := d.Dump(context.Background(), &out, nil); err != nil {
		t.Fatalf("Dump: %v", err)
	}
	definition := out.String()
	if definition == "" {
		t.Fatal("Dump wrote nothing")
	}
	for _, unwanted := range []string{"create or replace", "CREATE OR REPLACE"} {
		if strings.Contains(definition, unwanted) {
			t.Errorf("the dump still holds %q:\n%s", unwanted, definition)
		}
	}
	if strings.Contains(strings.ToLower(definition), "database "+strings.ToLower(d.databaseName)) {
		t.Errorf("the dump still creates the database:\n%s", definition)
	}
	checkGolden(t, filepath.Join("testdata", "dump", d.databaseName+".sql"), definition, func(body string) bool {
		return strings.TrimRight(body, "\n") == strings.TrimRight(definition, "\n")
	})
}
