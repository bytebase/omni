package driver

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	crrawanalysis "github.com/bytebase/omni/cockroachdb/analysis"
)

// TestDump renders the synced schema, holds it to testdata/dump/default.sql,
// then drops the schema, restores that text, and requires the same metadata
// back, and from the server the same CREATE statements: metadata that leaves
// something out is the same before and after without it.
func TestDump(t *testing.T) {
	d := openTestDriver(t)
	ctx := context.Background()
	for _, name := range []string{"corpus.sql", "partitions.sql", "guards.sql"} {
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
	statements := createStatements(t, d.db)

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
	if diff := cmp.Diff(statements, createStatements(t, d.db)); diff != "" {
		t.Errorf("the dump did not restore the statements (-before +after):\n%s", diff)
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

// createStatements returns the server's CREATE statement of each table, view and
// sequence of the schema app by name, a table's row-level security and
// constraints on lines of their own, and the trigger SHOW CREATE TRIGGER can name.
func createStatements(t *testing.T, db *sql.DB) map[string][]string {
	t.Helper()
	statements := make(map[string][]string)
	for _, query := range []string{
		`SELECT descriptor_name, create_statement || e'\n' || array_to_string(rls_statements, e'\n') FROM crdb_internal.create_statements
			WHERE database_name = current_database() AND schema_name = 'app' ORDER BY descriptor_name`,
		`SELECT 'guarded ' || trigger_name, create_statement FROM [SHOW CREATE TRIGGER log_removal ON app.guarded]`,
	} {
		rows, err := db.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var name, statement string
			if err := rows.Scan(&name, &statement); err != nil {
				t.Fatal(err)
			}
			statements[name] = createLines(statement)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		rows.Close()
	}
	return statements
}

// createLines is a statement's lines, those of the constraints, indexes,
// comments and policies CockroachDB lists in the order they were made sorted. The server
// states AS only for a sequence created with it, INT8 or not.
func createLines(statement string) []string {
	statement = strings.Replace(statement, " AS INT8 MINVALUE ", " MINVALUE ", 1)
	lines := strings.Split(statement, "\n")
	unordered := regexp.MustCompile(`^(\t(CONSTRAINT|UNIQUE INDEX|INDEX|INVERTED INDEX|crdb_internal_\w+_shard_)|COMMENT ON |CREATE POLICY )`)
	var kept, sorted []string
	for _, line := range lines {
		line = strings.TrimRight(line, ",;")
		if unordered.MatchString(line) {
			sorted = append(sorted, line)
		} else {
			kept = append(kept, line)
		}
	}
	slices.Sort(sorted)
	return append(kept, sorted...)
}
