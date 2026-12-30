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
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/cockroachdb/internal/testcontainer"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata/sync from this run")

// serverVersion is what SHOW CLUSTER SETTING version answers for the pin.
const serverVersion = "25.2"

func openTestDriver(t *testing.T) *Driver {
	t.Helper()
	db := testcontainer.Open(t)
	t.Cleanup(func() { _ = db.Close() })
	return &Driver{db: db, databaseName: testcontainer.Database(t), engineVersion: serverVersion}
}

func mustExec(t *testing.T, db *sql.DB, script string) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), script); err != nil {
		t.Fatalf("%v", err)
	}
}

// TestSyncDatabase syncs testdata/corpus.sql and holds the result to
// testdata/sync/default.json.
func TestSyncDatabase(t *testing.T) {
	corpus, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	d := openTestDriver(t)
	mustExec(t, d.db, string(corpus))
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

// TestSyncInstance reads the server version, databases and roles and holds
// them to testdata/sync/instance.json.
func TestSyncInstance(t *testing.T) {
	d := openTestDriver(t)
	mustExec(t, d.db, `
CREATE DATABASE sync_extra;
CREATE ROLE sync_reader;
CREATE USER sync_login;
CREATE ROLE sync_admin WITH CREATEROLE CREATEDB LOGIN;`)

	instance, err := d.SyncInstance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	databases := make([]string, 0, len(instance.Databases))
	for _, db := range instance.Databases {
		databases = append(databases, fmt.Sprintf("%s %s %s", db.Name, db.CharacterSet, db.Collation))
	}
	roles := make([]string, 0, len(instance.Roles))
	for _, r := range instance.Roles {
		roles = append(roles, r.Name+": "+*r.Attribute)
	}
	b, err := json.MarshalIndent(map[string]any{"version": instance.Version, "databases": databases, "roles": roles}, "  ", "  ")
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, '\n')

	golden := filepath.Join("testdata", "sync", "instance.json")
	if *update {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), string(b)); diff != "" {
		t.Errorf("SyncInstance differs from %s (-want +got):\n%s", golden, diff)
	}
}

// TestSyncDatabaseNotFound reports driver.ErrNotFound for a database the
// server does not have.
func TestSyncDatabaseNotFound(t *testing.T) {
	db := testcontainer.Open(t)
	t.Cleanup(func() { _ = db.Close() })
	d := &Driver{db: db, databaseName: "omni_no_such_database", engineVersion: serverVersion}
	if _, err := d.SyncDatabase(context.Background()); !errors.Is(err, driver.ErrNotFound) {
		t.Fatalf("SyncDatabase = %v, want driver.ErrNotFound", err)
	}
}

// TestSyncQueriesOrderTheirRows holds every row-returning query in sync.go to
// an ORDER BY. A sync query's row order decides the order of the metadata's
// slices, so an order the container picks records a different tape and golden
// on the next run.
func TestSyncQueriesOrderTheirRows(t *testing.T) {
	b, err := os.ReadFile("sync.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		listForeignKeyQuery,
		listSchemaQuery,
		getListForeignTableQuery(),
		getListTableQuery(true),
		listTablePartitionQuery,
		listColumnQuery,
		listMaterializedViewQuery,
		listViewQuery,
		listViewDependencyQuery,
		listIndexQuery(false),
		listIndexQuery(true),
		listFunctionQuery(false),
		listFunctionQuery(true),
		listEnumTypeQuery(false),
		listEnumTypeQuery(true),
		listTriggerQuery,
		listOwnedSequenceQuery,
	} {
		if !strings.Contains(strings.ToUpper(query), "ORDER BY") {
			t.Errorf("a sync query returns rows the container orders itself:\n%s", query)
		}
	}
	if !strings.Contains(strings.ToUpper(string(b)), "ORDER BY") {
		t.Error("sync.go holds no ORDER BY")
	}
}

// TestCreateClausesWithoutPrivileges reads the clauses as a login with no
// privilege on the tables, which must get what root does: some catalog tables
// leave such a table out and report nothing.
func TestCreateClausesWithoutPrivileges(t *testing.T) {
	for _, role := range []string{"default", testcontainer.V241, testcontainer.V261, testcontainer.V264} {
		t.Run(role, func(t *testing.T) {
			db := testcontainer.OpenRole(t, role)
			t.Cleanup(func() { _ = db.Close() })
			mustExec(t, db, `
CREATE TABLE touched (id INT PRIMARY KEY, at TIMESTAMP DEFAULT now() ON UPDATE now(), FAMILY f1 (id), FAMILY f2 (at));
CREATE SEQUENCE cached CACHE 10;
CREATE USER no_privileges;`)
			read := func(asUser string) (string, map[tableKey][]*metadatapb.ColumnFamilyMetadata, map[tableKey]sequenceOptions) {
				txn, err := db.BeginTx(context.Background(), nil)
				if err != nil {
					t.Fatal(err)
				}
				defer txn.Rollback()
				if _, err := txn.Exec("SET LOCAL ROLE " + asUser); err != nil {
					t.Fatal(err)
				}
				blocked, err := internalsBlocked(txn, testcontainer.ServerVersion(t, role))
				if err != nil {
					t.Fatal(err)
				}
				at := &metadatapb.ColumnMetadata{Name: "at"}
				clauses, err := getCreateClauses(txn, blocked, map[tableKey][]*metadatapb.ColumnMetadata{{Schema: "public", Table: "touched"}: {at}}, nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				return at.OnUpdate, clauses.families, clauses.sequences
			}
			onUpdate, families, caches := read("root")
			if onUpdate == "" || len(families) != 1 || len(caches) != 1 {
				t.Fatalf("root read ON UPDATE %q, families %v and caches %v", onUpdate, families, caches)
			}
			gotOnUpdate, gotFamilies, gotCaches := read("no_privileges")
			if gotOnUpdate != onUpdate {
				t.Errorf("ON UPDATE %q, want %q", gotOnUpdate, onUpdate)
			}
			if diff := cmp.Diff(families, gotFamilies, protocmp.Transform()); diff != "" {
				t.Errorf("families (-root +login):\n%s", diff)
			}
			if diff := cmp.Diff(caches, gotCaches, cmp.AllowUnexported(sequenceOptions{})); diff != "" {
				t.Errorf("sequence caches (-root +login):\n%s", diff)
			}
		})
	}
}

// TestSyncTriggers reads the triggers as an admin and as a login that has no
// privilege on one of the tables: SHOW TRIGGERS fails on it, which must not fail
// the sync.
func TestSyncTriggers(t *testing.T) {
	d := openTestDriver(t)
	mustExec(t, d.db, `
CREATE TABLE seen (id INT8 PRIMARY KEY);
CREATE TABLE unseen (id INT8 PRIMARY KEY);
CREATE FUNCTION f() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN RETURN NEW; END $$;
CREATE TRIGGER on_seen BEFORE INSERT ON seen FOR EACH ROW EXECUTE FUNCTION f();
CREATE TRIGGER on_unseen BEFORE INSERT ON unseen FOR EACH ROW EXECUTE FUNCTION f();
CREATE USER reads_one;
GRANT SELECT ON seen TO reads_one;
CREATE TABLE quoted (id INT8 PRIMARY KEY);
CREATE TRIGGER "On Quoted" BEFORE INSERT ON quoted FOR EACH ROW EXECUTE FUNCTION f('it is');
CREATE TRIGGER "q""r" AFTER DELETE ON quoted FOR EACH ROW WHEN ((OLD).id > 1) EXECUTE FUNCTION f();
CREATE TRIGGER plain AFTER DELETE ON quoted FOR EACH ROW EXECUTE FUNCTION f();
GRANT SELECT ON quoted TO reads_one;`)
	bodies := func(asUser string) map[string][]string {
		txn, err := d.db.BeginTx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer txn.Rollback()
		if _, err := txn.Exec("SET LOCAL ROLE " + asUser); err != nil {
			t.Fatal(err)
		}
		triggers, err := getTriggers(txn, false)
		if err != nil {
			t.Fatal(err)
		}
		got := make(map[string][]string)
		for key, list := range triggers {
			for _, trigger := range list {
				got[key.Table] = append(got[key.Table], trigger.Name+" "+trigger.Timing+" "+trigger.Event+": "+trigger.Body)
			}
		}
		return got
	}
	// v25.2.3's SHOW CREATE TRIGGER finds no name that needs quotes, and only an
	// admin may read a table's descriptor.
	database := d.databaseName + ".public."
	seen := []string{"on_seen BEFORE INSERT: CREATE TRIGGER on_seen BEFORE INSERT ON " + database + "seen FOR EACH ROW EXECUTE FUNCTION " + database + "f()"}
	plain := "plain AFTER DELETE: CREATE TRIGGER plain AFTER DELETE ON " + database + "quoted FOR EACH ROW EXECUTE FUNCTION " + database + "f()"
	// In the order of the tape.
	for _, tc := range []struct {
		user string
		want map[string][]string
	}{
		{"root", map[string][]string{
			"seen":   seen,
			"unseen": {"on_unseen BEFORE INSERT: CREATE TRIGGER on_unseen BEFORE INSERT ON " + database + "unseen FOR EACH ROW EXECUTE FUNCTION " + database + "f()"},
			"quoted": {
				`On Quoted BEFORE INSERT: CREATE TRIGGER "On Quoted" BEFORE INSERT ON public.quoted FOR EACH ROW EXECUTE FUNCTION public.f('it is')`,
				plain,
				`q"r AFTER DELETE: CREATE TRIGGER "q""r" AFTER DELETE ON public.quoted FOR EACH ROW WHEN ((old).id > 1) EXECUTE FUNCTION public.f()`,
			},
		}},
		{"reads_one", map[string][]string{"seen": seen, "quoted": {plain}}},
	} {
		t.Run(tc.user, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, bodies(tc.user)); diff != "" {
				t.Errorf("triggers (-want +got):\n%s", diff)
			}
		})
	}
}

// TestSyncViewDependencyQuoting syncs a schema and view whose names hold an
// apostrophe. The dependency query binds both names, so a quote cannot break
// it and one object cannot prevent the database from syncing.
func TestSyncViewDependencyQuoting(t *testing.T) {
	d := openTestDriver(t)
	mustExec(t, d.db, `
CREATE SCHEMA "app's";
CREATE TABLE "app's".t (id INT8 PRIMARY KEY);
CREATE VIEW "app's"."owner's_view" AS SELECT id FROM "app's".t;
CREATE VIEW "app's".pg_indexes AS SELECT id FROM "app's".t;
CREATE TABLE "app's".pg_class (id INT8 PRIMARY KEY);`)

	got, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, schema := range got.Schemas {
		if schema.Name != "app's" {
			continue
		}
		if len(schema.Views) != 2 {
			t.Fatalf("views = %+v, want owner's_view and pg_indexes", schema.Views)
		}
		for _, view := range schema.Views {
			if len(view.DependencyColumns) != 1 {
				t.Errorf("%s dependency columns = %+v, want one", view.Name, view.DependencyColumns)
			}
		}
		for _, table := range schema.Tables {
			if table.Name == "pg_class" {
				return
			}
		}
		t.Fatal("table pg_class is missing")
	}
	t.Fatal("schema app's is missing")
}

// TestSyncViewDependencies syncs views of two schemas, two of them of one
// name, a view that reads nothing and a materialized view. One query reads
// them all, so each must get its own columns, by schema, table and column.
func TestSyncViewDependencies(t *testing.T) {
	d := openTestDriver(t)
	mustExec(t, d.db, `
CREATE SCHEMA app;
CREATE SCHEMA sales;
CREATE TABLE app.t (b INT, a INT PRIMARY KEY);
CREATE TABLE app.s (id INT PRIMARY KEY);
CREATE TABLE sales.t (id INT PRIMARY KEY);
CREATE VIEW app.v AS SELECT t.b, t.a, s.id, st.id AS sales_id FROM sales.t st, app.t t, app.s s;
CREATE VIEW sales.v AS SELECT id FROM sales.t;
CREATE VIEW app.on_view AS SELECT sales_id FROM app.v;
CREATE VIEW app.constant AS SELECT 1 AS one;
CREATE MATERIALIZED VIEW app.mv AS SELECT a FROM app.t;`)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	add := func(view string, columns []*metadatapb.DependencyColumn) {
		got[view] = []string{}
		for _, c := range columns {
			got[view] = append(got[view], c.Schema+"."+c.Table+"."+c.Column)
		}
	}
	for _, schema := range m.Schemas {
		for _, view := range schema.Views {
			add(schema.Name+"."+view.Name, view.DependencyColumns)
		}
		for _, view := range schema.MaterializedViews {
			add(schema.Name+"."+view.Name, view.DependencyColumns)
		}
	}
	want := map[string][]string{
		"app.v":   {"app.s.id", "app.t.a", "app.t.b", "sales.t.id"},
		"sales.v": {"sales.t.id"},
		// CockroachDB has a view depend on every column of a view it reads.
		"app.on_view":  {"app.v.a", "app.v.b", "app.v.id", "app.v.sales_id"},
		"app.constant": {},
		"app.mv":       {"app.t.a"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("dependency columns differ (-want +got):\n%s", diff)
	}
}

// TestSyncForeignKeyQuotedSchema syncs a foreign key whose schema holds a
// period. The catalog query returns the relation name on its own, so the
// period is not mistaken for a qualifier.
func TestSyncForeignKeyQuotedSchema(t *testing.T) {
	d := openTestDriver(t)
	mustExec(t, d.db, `
CREATE SCHEMA "sales.eu";
CREATE TABLE "sales.eu".parent (id INT8 PRIMARY KEY);
CREATE TABLE "sales.eu".child (id INT8 PRIMARY KEY, parent_id INT8 REFERENCES "sales.eu".parent(id));
CREATE SCHEMA app;
CREATE TABLE app.parent_comma ("last,first" INT8 PRIMARY KEY);
CREATE TABLE app.child_comma ("last,first" INT8 REFERENCES app.parent_comma("last,first"));
CREATE TABLE app.parent_paren ("x(y" INT8 PRIMARY KEY);
CREATE TABLE app.child_paren ("x(y" INT8 REFERENCES app.parent_paren("x(y"));
CREATE TABLE app.parent_ref ("references" INT8 PRIMARY KEY);
CREATE TABLE app.child_ref ("references" INT8 REFERENCES app.parent_ref("references"));`)

	got, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, schema := range got.Schemas {
		switch schema.Name {
		case "sales.eu":
			for _, table := range schema.Tables {
				if table.Name != "child" {
					continue
				}
				if len(table.ForeignKeys) != 1 {
					t.Fatalf("foreign keys = %+v, want one", table.ForeignKeys)
				}
				if table.ForeignKeys[0].ReferencedTable != "parent" {
					t.Errorf("referenced table = %q, want parent", table.ForeignKeys[0].ReferencedTable)
				}
			}
		case "app":
			for _, table := range schema.Tables {
				switch table.Name {
				case "child_comma":
					if len(table.ForeignKeys) != 1 {
						t.Fatalf("foreign keys = %+v, want one", table.ForeignKeys)
					}
					fk := table.ForeignKeys[0]
					if len(fk.Columns) != 1 || fk.Columns[0] != "last,first" {
						t.Errorf("columns = %+v, want last,first", fk.Columns)
					}
					if len(fk.ReferencedColumns) != 1 || fk.ReferencedColumns[0] != "last,first" {
						t.Errorf("referenced columns = %+v, want last,first", fk.ReferencedColumns)
					}
				case "child_paren":
					if len(table.ForeignKeys) != 1 {
						t.Fatalf("foreign keys = %+v, want one", table.ForeignKeys)
					}
					fk := table.ForeignKeys[0]
					if len(fk.Columns) != 1 || fk.Columns[0] != "x(y" {
						t.Errorf("columns = %+v, want x(y", fk.Columns)
					}
					if len(fk.ReferencedColumns) != 1 || fk.ReferencedColumns[0] != "x(y" {
						t.Errorf("referenced columns = %+v, want x(y", fk.ReferencedColumns)
					}
				case "child_ref":
					if len(table.ForeignKeys) != 1 {
						t.Fatalf("foreign keys = %+v, want one", table.ForeignKeys)
					}
					fk := table.ForeignKeys[0]
					if len(fk.Columns) != 1 || fk.Columns[0] != "references" {
						t.Errorf("columns = %+v, want references", fk.Columns)
					}
					if len(fk.ReferencedColumns) != 1 || fk.ReferencedColumns[0] != "references" {
						t.Errorf("referenced columns = %+v, want references", fk.ReferencedColumns)
					}
				}
			}
		}
	}
}

// TestKeywordOutsideQuotes pins the foreign-key scanner on a name whose
// uppercase spelling is a different byte length.
func TestKeywordOutsideQuotes(t *testing.T) {
	name := strings.Repeat("ı", 30)
	definition := `FOREIGN KEY ("` + name + `") REFERENCES parent(id)`
	columns, referenced, err := getForeignKeyColumnsAndReferencedColumns(definition)
	if err != nil {
		t.Fatal(err)
	}
	if len(columns) != 1 || columns[0] != name {
		t.Errorf("columns = %+v, want %q", columns, name)
	}
	if len(referenced) != 1 || referenced[0] != "id" {
		t.Errorf("referenced = %+v, want id", referenced)
	}
}

// TestCalledSequences decodes the sequence a default calls, quoted and
// escaped as CockroachDB states it.
func TestCalledSequences(t *testing.T) {
	for expr, want := range map[string]string{
		`nextval('public.t_id_seq'::REGCLASS)`:      "public.t_id_seq",
		`nextval('public."t''x_id_seq"'::REGCLASS)`: "public.t'x_id_seq",
		`nextval('app."Self Seq"'::REGCLASS) + 1`:   "app.Self Seq",
		`nextval('plain')`:                          "public.plain",
		`unique_rowid()`:                            "",
	} {
		got := strings.ReplaceAll(strings.Join(calledSequences(expr), ","), "\x00", ".")
		if got != want {
			t.Errorf("calledSequences(%s) = %q, want %q", expr, got, want)
		}
	}
}

// TestWithoutEmptyFamily reads the empty first family SHOW CREATE states on
// v25.2.3, which its own CREATE TABLE refuses (42601).
func TestWithoutEmptyFamily(t *testing.T) {
	for statement, want := range map[string][2]string{
		"CREATE TABLE public.fam (\n\tid INT8 NOT NULL,\n\tb STRING NULL,\n\tCONSTRAINT fam_pkey PRIMARY KEY (id ASC),\n\tFAMILY f0 (),\n\tFAMILY f1 (id, b)\n);": {
			"CREATE TABLE public.fam (\n\tid INT8 NOT NULL,\n\tb STRING NULL,\n\tCONSTRAINT fam_pkey PRIMARY KEY (id ASC),\n\tFAMILY f1 (id, b)\n);", "f0",
		},
		"CREATE TABLE public.\"Fam Q\" (\n\tid INT8 NOT NULL,\n\tCONSTRAINT \"Fam Q_pkey\" PRIMARY KEY (id ASC),\n\tFAMILY \"First \"\"Fam\" (),\n\tFAMILY f1 (id)\n)": {
			"CREATE TABLE public.\"Fam Q\" (\n\tid INT8 NOT NULL,\n\tCONSTRAINT \"Fam Q_pkey\" PRIMARY KEY (id ASC),\n\tFAMILY f1 (id)\n)", `First "Fam`,
		},
		"CREATE TABLE public.q (\n\t\"a,\n\tFAMILY f0 ()b\" INT8 NOT NULL,\n\tc STRING NULL DEFAULT e'\\',\n\tFAMILY f1 ()',\n\tCONSTRAINT q_pkey PRIMARY KEY (\"a,\n\tFAMILY f0 ()b\" ASC),\n\tFAMILY f2 (),\n\tFAMILY f3 (\"a,\n\tFAMILY f0 ()b\", c)\n)": {
			"CREATE TABLE public.q (\n\t\"a,\n\tFAMILY f0 ()b\" INT8 NOT NULL,\n\tc STRING NULL DEFAULT e'\\',\n\tFAMILY f1 ()',\n\tCONSTRAINT q_pkey PRIMARY KEY (\"a,\n\tFAMILY f0 ()b\" ASC),\n\tFAMILY f3 (\"a,\n\tFAMILY f0 ()b\", c)\n)", "f2",
		},
		"CREATE TABLE public.t (\n\tid INT8 NOT NULL,\n\tCONSTRAINT t_pkey PRIMARY KEY (id ASC),\n\tFAMILY f0 (id)\n)": {
			"CREATE TABLE public.t (\n\tid INT8 NOT NULL,\n\tCONSTRAINT t_pkey PRIMARY KEY (id ASC),\n\tFAMILY f0 (id)\n)", "",
		},
	} {
		got, name := withoutEmptyFamily(statement)
		if got != want[0] || name != want[1] {
			t.Errorf("withoutEmptyFamily(%q) = %q, %q; want %q, %q", statement, got, name, want[0], want[1])
		}
	}
}
