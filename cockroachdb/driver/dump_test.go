package driver

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	crrawanalysis "github.com/bytebase/omni/cockroachdb/analysis"
)

// TestDump renders the synced schema, holds it to testdata/dump/default.sql,
// then drops the schema, restores that text, and requires the same metadata
// back, and from the server the same CREATE TABLE for each table: metadata
// that leaves something out is the same before and after without it.
func TestDump(t *testing.T) {
	d := openTestDriver(t)
	ctx := context.Background()
	for _, name := range []string{"corpus.sql", "partitions.sql"} {
		corpus, err := os.ReadFile(filepath.Join("testdata", "dump", name))
		if err != nil {
			t.Fatal(err)
		}
		execScript(t, d.db, string(corpus))
	}

	before, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	statements := createTableStatements(t, d.db)

	var out bytes.Buffer
	if err := d.Dump(ctx, &out, before); err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "dump", "default.sql")
	if *update {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), out.String()); diff != "" {
		t.Errorf("Dump differs from %s (-want +got):\n%s", golden, diff)
	}

	mustExec(t, d.db, "DROP SCHEMA app CASCADE;")
	execScript(t, d.db, out.String())
	after, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(before, after, protocmp.Transform()); diff != "" {
		t.Errorf("the dump did not restore the schema (-before +after):\n%s", diff)
	}
	if diff := cmp.Diff(statements, createTableStatements(t, d.db)); diff != "" {
		t.Errorf("the dump did not restore the tables (-before +after):\n%s", diff)
	}
}

// execScript runs a script one statement at a time: CockroachDB sets
// schema_locked only in a statement of its own.
func execScript(t *testing.T, db *sql.DB, script string) {
	t.Helper()
	for _, stmt := range crrawanalysis.Split(script) {
		if strings.TrimSpace(stmt) != "" {
			mustExec(t, db, stmt)
		}
	}
}

// createTableStatements returns the server's CREATE TABLE of each table of the
// schema app, by name.
func createTableStatements(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
		WHERE database_name = current_database() AND schema_name = 'app' AND descriptor_type = 'table'
		ORDER BY descriptor_name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	statements := make(map[string]string)
	for rows.Next() {
		var name, statement string
		if err := rows.Scan(&name, &statement); err != nil {
			t.Fatal(err)
		}
		statements[name] = statement
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return statements
}
