package driver

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/cockroachdb/internal/testcontainer"
)

// TestDump writes the server's own DDL, holds it to testdata/dump/default.sql,
// then drops the schema, restores that text, and requires the same metadata
// back. CockroachDB publishes no DDL for functions or user types, so the
// corpus holds the object kinds SHOW CREATE ALL TABLES can recreate.
func TestDump(t *testing.T) {
	corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	d := openTestDriver(t)
	ctx := context.Background()
	mustExec(t, d.db, string(corpus))

	before, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}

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
	mustExec(t, d.db, out.String())
	after, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(before, after, protocmp.Transform()); diff != "" {
		t.Errorf("the dump did not restore the schema (-before +after):\n%s", diff)
	}
}

// TestCreateStatementsMatchShowCreateAllTables holds the statements the dump
// reads in one scan to what the server's own SHOW CREATE ALL TABLES answers.
func TestCreateStatementsMatchShowCreateAllTables(t *testing.T) {
	// 24.1 has neither row-level security nor triggers.
	const since252 = `
CREATE TABLE secured (id INT PRIMARY KEY, owner STRING);
ALTER TABLE secured ENABLE ROW LEVEL SECURITY;
CREATE POLICY own_rows ON secured USING (owner = current_user);
CREATE FUNCTION touch() RETURNS TRIGGER LANGUAGE PLpgSQL AS $$ BEGIN RETURN NEW; END $$;
CREATE TRIGGER touched BEFORE INSERT ON secured FOR EACH ROW EXECUTE FUNCTION touch();`
	for role, extra := range map[string]string{"default": since252, testcontainer.V241: ""} {
		t.Run(role, func(t *testing.T) {
			db := testcontainer.OpenRole(t, role)
			t.Cleanup(func() { _ = db.Close() })
			d := &Driver{db: db, databaseName: testcontainer.Database(t)}
			ctx := context.Background()
			corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "order.sql"))
			if err != nil {
				t.Fatal(err)
			}
			mustExec(t, d.db, string(corpus)+extra)
			txn, err := d.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer txn.Rollback()
			got, err := listCreateStatements(ctx, txn)
			if err != nil {
				t.Fatal(err)
			}
			rows, err := txn.QueryContext(ctx, "SELECT create_statement FROM [SHOW CREATE ALL TABLES];")
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			var want []string
			for rows.Next() {
				var statement string
				if err := rows.Scan(&statement); err != nil {
					t.Fatal(err)
				}
				want = append(want, statement)
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("statements differ from SHOW CREATE ALL TABLES (-want +got):\n%s", diff)
			}
		})
	}
}
