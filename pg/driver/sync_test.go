package driver

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	pganalysis "github.com/bytebase/omni/pg/analysis"
	"github.com/bytebase/omni/pg/catalog"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata/sync from this run")

// TestSyncQueriesOrderTheirRows holds every query sync.go sends to an
// ORDER BY. A sync query's row order decides the recorded OIDs (the
// testcontainer numbers them as the test reads them) and the order of the
// metadata's slices, so an order the container picks records a different
// tape and golden on the next run, and re-recording cannot prove a change.
func TestSyncQueriesOrderTheirRows(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sync.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var exprs []ast.Expr
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ValueSpec:
			exprs = append(exprs, n.Values...)
		case *ast.AssignStmt:
			exprs = append(exprs, n.Rhs...)
		case *ast.ReturnStmt:
			exprs = append(exprs, n.Results...)
		}
		return true
	})
	for _, e := range exprs {
		text, ok := queryText(e)
		if !ok || !readQuery.MatchString(text) || !readsRows.MatchString(text) || ordersRows.MatchString(text) {
			continue
		}
		t.Errorf("the query at %s returns rows the container orders itself, which a recording cannot reproduce. Add an ORDER BY that makes the order a function of the data:\n%s",
			fset.Position(e.Pos()), strings.TrimSpace(text))
	}
}

var (
	readQuery  = regexp.MustCompile(`(?is)^\s*(select|with|table|values)\b`)
	readsRows  = regexp.MustCompile(`(?i)\bfrom\b`)
	ordersRows = regexp.MustCompile(`(?i)\border\s+by\b`)
)

// queryText is the text of a query an expression builds: its string literals,
// with an fmt.Sprintf call contributing its format string, so a query written
// as concatenation is read whole. It reports false for anything else.
func queryText(e ast.Expr) (string, bool) {
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(v.Value)
		if err != nil {
			return "", false
		}
		return s, true
	case *ast.ParenExpr:
		return queryText(v.X)
	case *ast.BinaryExpr:
		if v.Op != token.ADD {
			return "", false
		}
		left, leftOK := queryText(v.X)
		right, rightOK := queryText(v.Y)
		if !leftOK || !rightOK {
			return "", false
		}
		return left + right, true
	case *ast.CallExpr:
		if len(v.Args) == 0 {
			return "", false
		}
		return queryText(v.Args[0])
	}
	return "", false
}

// versions are the pinned servers of every major release Bytebase
// supports, oldest first.
var versions = []string{"pg12", "pg13", "pg14", "pg15", "pg16", testcontainer.Default, testcontainer.PG18}

// openDriver returns a driver on t's database on the server of role: a
// replay of t's tape, or the pinned server in a recording.
func openDriver(t *testing.T, role string) *Driver {
	t.Helper()
	db := testcontainer.OpenRoleNumberingOIDs(t, role)
	t.Cleanup(func() { db.Close() })
	return &Driver{db: db, databaseName: testcontainer.Database(t)}
}

func mustExec(t *testing.T, db *sql.DB, script string) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), script); err != nil {
		t.Fatalf("%v", err)
	}
}

// TestSyncDatabase syncs testdata/corpus.sql on each pinned server and holds
// the result to testdata/sync/<role>.json.
func TestSyncDatabase(t *testing.T) {
	corpus, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range versions {
		t.Run(role, func(t *testing.T) {
			d := openDriver(t, role)
			mustExec(t, d.db, string(corpus))
			got, err := d.SyncDatabase(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			golden := filepath.Join("testdata", "sync", role+".json")
			if *update {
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

// TestSyncViewDependencies syncs views of two schemas, two of them of one
// name, a view that reads nothing and a materialized view. One query reads
// them all, so each must get its own columns, by schema, table and column.
func TestSyncViewDependencies(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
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
CREATE MATERIALIZED VIEW app.mv AS SELECT a FROM app.t;
CREATE VIEW app.row_count AS SELECT count(*) AS n FROM app.t;`)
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
		"app.v":        {"app.s.id", "app.t.a", "app.t.b", "sales.t.id"},
		"sales.v":      {"sales.t.id"},
		"app.on_view":  {"app.v.sales_id"},
		"app.constant": {},
		"app.mv":       {"app.t.a"},
		// A view that reads no column depends on the table as a whole.
		"app.row_count": {"app.t."},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("dependency columns differ (-want +got):\n%s", diff)
	}
}

// TestSyncInstance reads each pinned server's version, databases and roles,
// and holds them to testdata/sync/instance.json, with the release a catalog
// simulates for the version (catalog.ParseVersion), which Bytebase passes to
// the migrations as it records it.
func TestSyncInstance(t *testing.T) {
	got := map[string]json.RawMessage{}
	for _, role := range versions {
		t.Run(role, func(t *testing.T) {
			d := openDriver(t, role)
			mustExec(t, d.db, `
CREATE ROLE sync_nologin NOLOGIN;
CREATE ROLE sync_admin SUPERUSER NOINHERIT CREATEROLE CREATEDB REPLICATION BYPASSRLS LOGIN VALID UNTIL '2030-06-01 12:00:00+00';
CREATE ROLE sync_plain LOGIN;`)
			instance, err := d.SyncInstance(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			databases := make([]string, 0, len(instance.Databases))
			for _, db := range instance.Databases {
				databases = append(databases, fmt.Sprintf("%s %s %s %s", db.Name, db.CharacterSet, db.Collation, db.Owner))
			}
			roles := make([]string, 0, len(instance.Roles))
			for _, r := range instance.Roles {
				roles = append(roles, r.Name+": "+*r.Attribute)
			}
			b, err := json.MarshalIndent(map[string]any{"version": instance.Version, "catalog": catalog.ParseVersion(instance.Version), "databases": databases, "roles": roles}, "  ", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got[role] = b
		})
	}
	golden := filepath.Join("testdata", "sync", "instance.json")
	b, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, '\n')
	if *update {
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

func TestSyncDatabaseNotFound(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
	d.databaseName = "no_such_database"
	if _, err := d.SyncDatabase(context.Background()); !errors.Is(err, driver.ErrNotFound) {
		t.Fatalf("SyncDatabase of a missing database: %v, want driver.ErrNotFound", err)
	}
}

func TestIsAtLeastMajorVersion(t *testing.T) {
	for _, tc := range []struct {
		version string
		want    bool
	}{
		{"hello", true},
		{"", true},
		{"9.6.24", false},
		{"9.624", false},
		{"10.0.0", true},
		{"16.0.0", true},
		{"16.14", true},
		{"v12", true},
	} {
		if got := isAtLeastMajorVersion(tc.version, 10); got != tc.want {
			t.Errorf("isAtLeastMajorVersion(%q, 10) = %v, want %v", tc.version, got, tc.want)
		}
	}
}

// findTable returns schema.table from m, failing t when it is missing.
func findTable(t *testing.T, m *metadatapb.DatabaseSchemaMetadata, schema, table string) *metadatapb.TableMetadata {
	t.Helper()
	for _, s := range m.Schemas {
		if s.Name != schema {
			continue
		}
		for _, tb := range s.Tables {
			if tb.Name == table {
				return tb
			}
		}
	}
	t.Fatalf("%s.%s not found in the synced metadata", schema, table)
	return nil
}

func columnDefaults(table *metadatapb.TableMetadata) map[string]string {
	m := map[string]string{}
	for _, c := range table.Columns {
		m[c.Name] = c.Default
	}
	return m
}

// TestSyncColumnDefaults: a default names its types, sequences and functions
// with their schema, since the sync clears the search path first.
func TestSyncColumnDefaults(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, `
CREATE TYPE test_size AS ENUM ('small', 'medium', 'large');
CREATE SEQUENCE test_sequence START 1;
CREATE SCHEMA custom_schema;
CREATE TYPE custom_schema.status_type AS ENUM ('active', 'inactive');
CREATE SEQUENCE custom_schema.my_sequence START 100;
CREATE FUNCTION custom_schema.get_prefix() RETURNS text AS $$ BEGIN RETURN 'p'; END $$ LANGUAGE plpgsql IMMUTABLE;
CREATE TABLE test_defaults (
    id integer,
    col_null_default text DEFAULT NULL,
    col_string_literal varchar(50) DEFAULT 'hello',
    col_numeric integer DEFAULT 42,
    col_boolean boolean DEFAULT true,
    col_function timestamp DEFAULT now(),
    col_expression integer DEFAULT (10 + 20),
    col_serial serial,
    col_enum test_size DEFAULT 'medium',
    col_sequence integer DEFAULT nextval('test_sequence'),
    col_array integer[] DEFAULT '{1,2,3}',
    col_json jsonb DEFAULT '{"key": "value"}',
    col_binary bytea DEFAULT '\xDEADBEEF',
    col_cross_enum custom_schema.status_type DEFAULT 'active',
    col_cross_sequence integer DEFAULT nextval('custom_schema.my_sequence'),
    col_cross_function text DEFAULT custom_schema.get_prefix()
);`)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := columnDefaults(findTable(t, m, "public", "test_defaults"))
	want := map[string]string{
		"id":                 "",
		"col_null_default":   "",
		"col_string_literal": "'hello'::character varying",
		"col_numeric":        "42",
		"col_boolean":        "true",
		"col_function":       "now()",
		"col_expression":     "(10 + 20)",
		"col_serial":         "nextval('public.test_defaults_col_serial_seq'::regclass)",
		"col_enum":           "'medium'::public.test_size",
		"col_sequence":       "nextval('public.test_sequence'::regclass)",
		"col_array":          "'{1,2,3}'::integer[]",
		"col_json":           `'{"key": "value"}'::jsonb`,
		"col_binary":         `'\xdeadbeef'::bytea`,
		"col_cross_enum":     "'active'::custom_schema.status_type",
		"col_cross_sequence": "nextval('custom_schema.my_sequence'::regclass)",
		"col_cross_function": "custom_schema.get_prefix()",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("column defaults (-want +got):\n%s", diff)
	}
}

// TestSyncSequenceOwner: a sequence's owner column is the one its attnum
// names, even after a column before it was dropped.
func TestSyncSequenceOwner(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, `
CREATE TABLE seq_owner (removed text, id serial, payload text);
ALTER TABLE seq_owner DROP COLUMN removed;
CREATE TABLE identity_owner (gone int, other int, id int GENERATED ALWAYS AS IDENTITY);
ALTER TABLE identity_owner DROP COLUMN gone;`)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range m.Schemas {
		for _, seq := range s.Sequences {
			got[seq.Name] = seq.OwnerTable + "." + seq.OwnerColumn
		}
	}
	want := map[string]string{
		"seq_owner_id_seq":      "seq_owner.id",
		"identity_owner_id_seq": "identity_owner.id",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("sequence owners (-want +got):\n%s", diff)
	}
}

// TestSyncConstraintComments reads COMMENT ON CONSTRAINT into a check
// constraint's and a foreign key's comment, which PostgreSQL keeps in
// pg_description beside the constraint rather than in it.
func TestSyncConstraintComments(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, `
CREATE TABLE parent (
    id integer PRIMARY KEY,
    CONSTRAINT parent_id_check CHECK (id > 0)
);
CREATE TABLE child (
    id integer CONSTRAINT child_id_check CHECK (id > 0),
    parent_id integer,
    during tsrange,
    CONSTRAINT child_uncommented CHECK (id <> 42),
    CONSTRAINT child_parent_fk FOREIGN KEY (parent_id) REFERENCES parent (id),
    CONSTRAINT child_no_overlap EXCLUDE USING gist (during WITH &&)
);
COMMENT ON CONSTRAINT child_id_check ON child IS 'a child has a positive id';
COMMENT ON CONSTRAINT child_no_overlap ON child IS 'children do not overlap';
COMMENT ON CONSTRAINT child_parent_fk ON child IS 'the parent of a child';
COMMENT ON CONSTRAINT parent_id_check ON parent IS 'a parent''s id is positive
and the note keeps its line break';`)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	comments := func(table *metadatapb.TableMetadata) []string {
		var out []string
		for _, check := range table.CheckConstraints {
			out = append(out, "check "+check.Name+": "+check.Comment)
		}
		for _, fk := range table.ForeignKeys {
			out = append(out, "fk "+fk.Name+": "+fk.Comment)
		}
		for _, exclude := range table.ExcludeConstraints {
			out = append(out, "exclude "+exclude.Name+": "+exclude.Comment)
		}
		return out
	}
	got := map[string][]string{
		"parent": comments(findTable(t, m, "public", "parent")),
		"child":  comments(findTable(t, m, "public", "child")),
	}
	want := map[string][]string{
		"parent": {"check parent_id_check: a parent's id is positive\nand the note keeps its line break"},
		"child":  {"check child_id_check: a child has a positive id", "check child_uncommented: ", "fk child_parent_fk: the parent of a child", "exclude child_no_overlap: children do not overlap"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("constraint comments (-want +got):\n%s", diff)
	}
}

// TestSyncCompositeTypes pins composite types exactly: the definition
// round trip compares two syncs with each other, which a sync wrong the same
// way on both sides passes.
func TestSyncCompositeTypes(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, `
CREATE TYPE zz_base AS (street text COLLATE "C", city varchar(50));
COMMENT ON TYPE zz_base IS 'base address type';
COMMENT ON COLUMN zz_base.street IS 'street line';
CREATE TYPE aa_nested AS (home zz_base, homes zz_base[], tags text[]);
CREATE TYPE empty_type AS ();
CREATE SCHEMA geo;
CREATE TYPE geo.point2 AS (lat numeric(9,6), lng numeric(9,6));
CREATE TYPE wrapper AS (p geo.point2);
CREATE TABLE plain_table (id int);
CREATE SCHEMA locale;
CREATE COLLATION locale.mycoll (locale = 'C');
CREATE TYPE coll_qualified AS (v text COLLATE locale.mycoll);`)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, s := range m.Schemas {
		for _, c := range s.CompositeTypes {
			attrs := []string{"comment=" + c.Comment}
			for _, a := range c.Attributes {
				attrs = append(attrs, fmt.Sprintf("%s %s collate=%s comment=%s", a.Name, a.Type, a.Collation, a.Comment))
			}
			got[s.Name+"."+c.Name] = attrs
		}
	}
	want := map[string][]string{
		"public.aa_nested":      {"comment=", "home public.zz_base collate= comment=", "homes public.zz_base[] collate= comment=", "tags text[] collate= comment="},
		"public.coll_qualified": {"comment=", "v text collate=locale.mycoll comment="},
		"public.empty_type":     {"comment="},
		"public.wrapper":        {"comment=", "p geo.point2 collate= comment="},
		"public.zz_base":        {"comment=base address type", `street text collate="C" comment=street line`, "city character varying(50) collate= comment="},
		"geo.point2":            {"comment=", "lat numeric(9,6) collate= comment=", "lng numeric(9,6) collate= comment="},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("composite types (-want +got):\n%s", diff)
	}
}

// legacyListColumnQuery is the information_schema.columns query the
// pg_catalog one replaced; for a user with every privilege the two must
// return the same rows. information_schema.columns names a column's collation
// but not the schema it lives in, so the query reads that beside it, as the
// pg_catalog one does, and with it whether the column is only inherited. A
// column typed by a domain is restated as the pg_catalog query reads it: by
// the domain's name, with the column's own nullability and collation, and a
// user type's name is quoted as a dump writes it.
var legacyListColumnQuery = `
SELECT
	cols.table_schema,
	cols.table_name,
	cols.column_name,
	CASE WHEN cols.domain_name IS NOT NULL THEN 'USER-DEFINED' ELSE cols.data_type END,
	cols.character_maximum_length,
	cols.numeric_precision,
	cols.numeric_scale,
	CASE WHEN pa.atttypid IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
		THEN pg_catalog.format_type(pa.atttypid, pa.atttypmod) END AS datetime_type,
	CASE WHEN pa.atttypmod >= 0 THEN pg_catalog.format_type(pa.atttypid, pa.atttypmod) END AS modified_type,
	cols.ordinal_position,
	cols.column_default,
	pa.attgenerated AS generation_kind,
	cols.generation_expression,
	CASE WHEN cols.domain_name IS NULL THEN cols.is_nullable WHEN pa.attnotnull THEN 'NO' ELSE 'YES' END,
	CASE WHEN cols.domain_name IS NULL THEN cols.collation_name WHEN pa.attcollation <> dt.typcollation THEN dco.collname END,
	CASE WHEN cols.domain_name IS NULL THEN NULLIF(nco.nspname, 'pg_catalog') WHEN pa.attcollation <> dt.typcollation THEN NULLIF(dnco.nspname, 'pg_catalog') END AS collation_schema,
	quote_ident(COALESCE(cols.domain_schema, cols.udt_schema)),
	quote_ident(COALESCE(cols.domain_name, cols.udt_name)),
	cols.identity_generation,
	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
	COALESCE(array_to_json(pa.attfdwoptions)::text, '[]') AS column_options,
	NOT pa.attislocal AND c.relkind = 'r' AND NOT c.relispartition AS inherited
FROM INFORMATION_SCHEMA.COLUMNS AS cols
LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
LEFT JOIN pg_attribute pa ON pa.attrelid = c.oid AND pa.attname = cols.column_name AND NOT pa.attisdropped
LEFT JOIN pg_type dt ON dt.oid = pa.atttypid
LEFT JOIN (pg_catalog.pg_collation dco JOIN pg_catalog.pg_namespace dnco ON dco.collnamespace = dnco.oid) ON dco.oid = pa.attcollation
LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
	ON pa.attcollation = co.oid AND (nco.nspname <> 'pg_catalog' OR co.collname <> 'default')` + fmt.Sprintf(`
WHERE cols.table_schema NOT IN (%s)
  AND cols.table_schema NOT LIKE 'pg_temp%%'
  AND cols.table_schema NOT LIKE 'pg_toast%%'
ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;`, pganalysis.SystemSchemaWhereClause)

// queryRows returns a query's rows as text, sorted by its first columns.
func queryRows(t *testing.T, q interface {
	Query(string, ...any) (*sql.Rows, error)
}, query string, sortBy int) [][]string {
	t.Helper()
	rows, err := q.Query(query)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for rows.Next() {
		values := make([]sql.NullString, len(columns))
		ptrs := make([]any, len(columns))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		row := make([]string, len(columns))
		for i, v := range values {
			row[i] = v.String
			if !v.Valid {
				row[i] = "<null>"
			}
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	// The queries order exotic names differently: information_schema sorts
	// varchar in the database collation, pg_catalog sorts name in C.
	slices.SortFunc(out, func(a, b []string) int {
		return strings.Compare(strings.Join(a[:sortBy], "\x00"), strings.Join(b[:sortBy], "\x00"))
	})
	return out
}

func TestListColumnQueryMatchesInformationSchema(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, `
CREATE SCHEMA app;
CREATE TYPE app.mood AS ENUM ('happy', 'sad');
CREATE TYPE public.shirt_size AS ENUM ('s', 'm', 'l');
CREATE DOMAIN app.positive_int AS integer NOT NULL CHECK (VALUE > 0);
CREATE DOMAIN public.us_zip AS varchar(10);
CREATE DOMAIN app.int_array AS integer[];
CREATE DOMAIN app.c_text AS text COLLATE "C";
CREATE SEQUENCE app.seq1;
CREATE TABLE app.kitchen_sink (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    id2 integer GENERATED BY DEFAULT AS IDENTITY,
    c_smallint smallint,
    c_int integer NOT NULL DEFAULT 42,
    c_bigint bigint DEFAULT nextval('app.seq1'),
    c_numeric numeric,
    c_numeric_p numeric(8),
    c_numeric_p0 numeric(8, 0),
    c_numeric_ps numeric(10, 2),
    c_real real,
    c_double double precision,
    c_money money,
    c_char char,
    c_char_n char(5),
    c_varchar varchar,
    c_varchar_n varchar(20) DEFAULT 'hello',
    c_text text COLLATE "C",
    c_bytea bytea,
    c_bool boolean DEFAULT true,
    c_date date,
    c_time time,
    c_time_p time(3),
    c_timetz time with time zone,
    c_timetz_p time(5) with time zone,
    c_ts timestamp,
    c_ts_p timestamp(2),
    c_tstz timestamp with time zone DEFAULT now(),
    c_tstz_p timestamp(4) with time zone,
    c_interval interval,
    c_interval_p interval(3),
    c_uuid uuid,
    c_json json,
    c_jsonb jsonb DEFAULT '{}'::jsonb,
    c_xml xml,
    c_inet inet,
    c_cidr cidr,
    c_macaddr macaddr,
    c_bit bit,
    c_bit_n bit(3),
    c_varbit varbit,
    c_varbit_n varbit(8),
    c_int_array integer[],
    c_text_matrix text[][],
    c_varchar_array varchar(5)[],
    c_enum app.mood DEFAULT 'happy',
    c_enum_public public.shirt_size,
    c_enum_array app.mood[],
    c_domain app.positive_int,
    c_domain_varchar public.us_zip DEFAULT 'x',
    c_domain_array app.int_array,
    c_domain_not_null app.positive_int NOT NULL,
    c_domain_collated app.c_text,
    c_domain_recollated app.c_text COLLATE "POSIX",
    c_domain_default_collated app.c_text COLLATE "default",
    c_point point,
    c_tsvector tsvector,
    c_int4range int4range,
    c_oid oid,
    c_name name,
    c_internal_char "char",
    c_generated integer GENERATED ALWAYS AS (c_int * 2) STORED,
    c_drop_me text
);
ALTER TABLE app.kitchen_sink DROP COLUMN c_drop_me;
COMMENT ON COLUMN app.kitchen_sink.c_int IS 'int comment';
CREATE TABLE app.parted (id integer, region text NOT NULL) PARTITION BY LIST (region);
CREATE TABLE app.parted_us PARTITION OF app.parted FOR VALUES IN ('us');
CREATE VIEW app.v_sink AS SELECT id, c_int, c_text FROM app.kitchen_sink;
CREATE TABLE public.plain (a serial, b text);
CREATE TABLE app.parent_t (a int, b text);
CREATE TABLE app.child_t (b text, c int) INHERITS (app.parent_t);`)
	txn, err := d.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer txn.Rollback()
	// The sync clears the search path before reading columns, so that
	// defaults name their schemas.
	if err := setTxSearchPath(txn, ""); err != nil {
		t.Fatal(err)
	}
	legacy := queryRows(t, txn, legacyListColumnQuery, 2)
	current := queryRows(t, txn, getListColumnQuery(true), 2)
	if len(legacy) < 50 {
		t.Fatalf("information_schema returned %d columns, want the kitchen sink's 50 and more", len(legacy))
	}
	if diff := cmp.Diff(legacy, current); diff != "" {
		t.Errorf("column query rows (-information_schema +pg_catalog):\n%s", diff)
	}
}

// legacyListForeignTableQuery is the information_schema.foreign_tables query
// the pg_catalog one replaced.
const legacyListForeignTableQuery = `SELECT
	foreign_table.foreign_table_schema,
	foreign_table.foreign_table_name,
	foreign_table.foreign_server_catalog,
	foreign_table.foreign_server_name
FROM information_schema.foreign_tables AS foreign_table
ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;`

const foreignTableSetup = `
CREATE EXTENSION postgres_fdw;
CREATE SERVER loopback_server FOREIGN DATA WRAPPER postgres_fdw OPTIONS (host 'localhost', dbname 'postgres');
CREATE SCHEMA fdw_schema;
CREATE FOREIGN TABLE fdw_schema.remote_orders (
    id integer NOT NULL,
    note varchar(30)
) SERVER loopback_server OPTIONS (schema_name 'public', table_name 'orders');
CREATE FOREIGN TABLE public.remote_items (
    item_id bigint
) SERVER loopback_server OPTIONS (schema_name 'public', table_name 'items');
`

func TestListForeignTableQueryMatchesInformationSchema(t *testing.T) {
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, foreignTableSetup)
	legacy := queryRows(t, d.db, legacyListForeignTableQuery, 2)
	current := queryRows(t, d.db, getListForeignTableQuery(), 2)
	if len(legacy) != 2 {
		t.Fatalf("information_schema returned %d foreign tables, want 2", len(legacy))
	}
	if diff := cmp.Diff(legacy, current); diff != "" {
		t.Errorf("foreign table query rows (-information_schema +pg_catalog):\n%s", diff)
	}
}

// openUnprivileged returns a driver whose one connection runs as a new
// role that holds pg_read_all_stats and no privilege on any table:
// information_schema hides every table from it, pg_catalog does not.
func openUnprivileged(t *testing.T, setup string) *Driver {
	t.Helper()
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, setup+`
CREATE ROLE limited LOGIN;
GRANT pg_read_all_stats TO limited;`)
	d.db.SetMaxOpenConns(1)
	d.db.SetMaxIdleConns(1)
	mustExec(t, d.db, "SET ROLE limited")
	return d
}

func countRows(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSyncColumnsWithoutTablePrivilege(t *testing.T) {
	d := openUnprivileged(t, `
CREATE SCHEMA restricted;
CREATE TABLE restricted.secret_table (
    id integer PRIMARY KEY,
    name varchar(50) NOT NULL DEFAULT 'anon',
    amount numeric(10, 2),
    CONSTRAINT positive_amount CHECK (amount >= 0)
);
CREATE INDEX idx_secret_name ON restricted.secret_table (name);
CREATE TEMP TABLE staging (id integer PRIMARY KEY);`)
	if n := countRows(t, d.db, `SELECT count(*) FROM information_schema.columns WHERE table_schema = 'restricted'`); n != 0 {
		t.Fatalf("information_schema.columns shows the unprivileged role %d columns, want 0", n)
	}
	if n := countRows(t, d.db, `SELECT count(*) FROM pg_tables WHERE schemaname LIKE 'pg\_temp\_%' AND tablename = 'staging'`); n != 1 {
		t.Fatalf("the server holds %d temporary staging tables, want 1", n)
	}
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range m.Schemas {
		if strings.HasPrefix(s.Name, "pg_") {
			t.Errorf("synced schema %s", s.Name)
		}
	}
	table := findTable(t, m, "restricted", "secret_table")
	if len(table.Indexes) == 0 || len(table.CheckConstraints) == 0 {
		t.Errorf("secret_table synced with %d indexes and %d checks, want both", len(table.Indexes), len(table.CheckConstraints))
	}
	var got []string
	for _, c := range table.Columns {
		got = append(got, fmt.Sprintf("%s %s nullable=%v default=%s", c.Name, c.Type, c.Nullable, c.Default))
	}
	want := []string{
		"id integer nullable=false default=",
		"name character varying(50) nullable=false default='anon'::character varying",
		"amount numeric(10,2) nullable=true default=",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("columns (-want +got):\n%s", diff)
	}
}

func TestSyncForeignTablesWithoutTablePrivilege(t *testing.T) {
	d := openUnprivileged(t, foreignTableSetup)
	if n := countRows(t, d.db, `SELECT count(*) FROM information_schema.foreign_tables`); n != 0 {
		t.Fatalf("information_schema.foreign_tables shows the unprivileged role %d tables, want 0", n)
	}
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range m.Schemas {
		for _, e := range s.ExternalTables {
			got = append(got, fmt.Sprintf("%s.%s server=%s options=%v", s.Name, e.Name, e.ExternalServerName, e.Options))
			for _, c := range e.Columns {
				got = append(got, fmt.Sprintf("  %s %s nullable=%v", c.Name, c.Type, c.Nullable))
			}
		}
	}
	want := []string{
		"fdw_schema.remote_orders server=loopback_server options=[schema_name=public table_name=orders]",
		"  id integer nullable=false",
		"  note character varying(30) nullable=true",
		"public.remote_items server=loopback_server options=[schema_name=public table_name=items]",
		"  item_id bigint nullable=true",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("foreign tables (-want +got):\n%s", diff)
	}
}

// TestSyncTimePrecision: a time column keeps the precision it names and no
// other, so the synced schema has nothing to change against its own DDL.
func TestSyncTimePrecision(t *testing.T) {
	const ddl = `CREATE SCHEMA app;
CREATE TABLE app.clock (
    t time,
    t_p time(3),
    ttz time with time zone,
    ts timestamp,
    ts_6 timestamp(6),
    tstz timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    tstz_0 timestamp(0) with time zone,
    iv interval,
    iv_p interval day to second(2)
);`
	d := openDriver(t, testcontainer.Default)
	mustExec(t, d.db, ddl)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, column := range findTable(t, m, "app", "clock").GetColumns() {
		got[column.GetName()] = column.GetType()
	}
	want := map[string]string{
		"t":      "time without time zone",
		"t_p":    "time(3) without time zone",
		"ttz":    "time with time zone",
		"ts":     "timestamp without time zone",
		"ts_6":   "timestamp(6) without time zone",
		"tstz":   "timestamp with time zone",
		"tstz_0": "timestamp(0) with time zone",
		"iv":     "interval",
		"iv_p":   "interval day to second(2)",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("column types (-want +got):\n%s", diff)
	}
	sdl, err := sdlDefinition(m)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := catalog.BuildSDLMigrationPlan(sdl, ddl, catalog.SDLMigrationOptions{SkipSchemas: []string{"public"}})
	if err != nil {
		t.Fatal(err)
	}
	if plan != nil {
		t.Errorf("the synced schema migrates to its own DDL with:\n%s", plan.SQL())
	}
}

// TestSDLIdentityOptions holds identity columns' sequence options to the
// SDL of a synced schema: it migrates nothing against the DDL that built the
// schema, and an SDL changing an option migrates the server to it and back.
func TestSDLIdentityOptions(t *testing.T) {
	const ddl = `CREATE SCHEMA app;
CREATE TABLE app.t (
    a integer GENERATED ALWAYS AS IDENTITY,
    b bigint GENERATED BY DEFAULT AS IDENTITY (START WITH 10 INCREMENT BY 5 MINVALUE 10 MAXVALUE 1000 CACHE 20 CYCLE),
    c smallint GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY -2)
);`
	const a = "a integer GENERATED ALWAYS AS IDENTITY,"
	const b = "b bigint GENERATED BY DEFAULT AS IDENTITY (START WITH 10 INCREMENT BY 5 MINVALUE 10 MAXVALUE 1000 CACHE 20 CYCLE),"
	const c = "c smallint GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY -2)"
	changes := []struct{ name, old, new, want string }{
		{"increment", a, "a integer GENERATED ALWAYS AS IDENTITY (INCREMENT BY 3),", "SET INCREMENT BY 3"},
		{"minvalue", a, "a integer GENERATED ALWAYS AS IDENTITY (MINVALUE 0),", "SET MINVALUE 0"},
		{"maxvalue", a, "a integer GENERATED ALWAYS AS IDENTITY (MAXVALUE 500),", "SET MAXVALUE 500"},
		{"start", a, "a integer GENERATED ALWAYS AS IDENTITY (START WITH 7),", "SET START WITH 7"},
		{"cache", a, "a integer GENERATED ALWAYS AS IDENTITY (CACHE 50),", "SET CACHE 50"},
		{"cycle", a, "a integer GENERATED ALWAYS AS IDENTITY (CYCLE),", "SET CYCLE"},
		{"no_cycle", b, "b bigint GENERATED BY DEFAULT AS IDENTITY (START WITH 10 INCREMENT BY 5 MINVALUE 10 MAXVALUE 1000 CACHE 20),", "SET NO CYCLE"},
		{"defaults", b, "b bigint GENERATED BY DEFAULT AS IDENTITY,", "SET MAXVALUE 9223372036854775807"},
		{"descending", c, "c smallint GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY -3 MINVALUE -100)", "SET INCREMENT BY -3 SET MINVALUE -100"},
	}
	for _, role := range []string{"pg16", testcontainer.Default} {
		t.Run(role, func(t *testing.T) {
			d := openDriver(t, role)
			mustExec(t, d.db, ddl)
			// migrate plans the server's SDL to target, runs the plan, and
			// requires the synced result to plan nothing against target.
			migrate := func(target string) string {
				t.Helper()
				plan := sdlPlan(t, d, target)
				if plan == nil {
					return ""
				}
				mustExec(t, d.db, plan.SQL())
				if again := sdlPlan(t, d, target); again != nil {
					t.Errorf("after running\n%s\nthe server still migrates with:\n%s", plan.SQL(), again.SQL())
				}
				return plan.SQL()
			}
			if got := migrate(ddl); got != "" {
				t.Fatalf("the synced schema migrates to its own DDL with:\n%s", got)
			}
			for _, change := range changes {
				target := strings.Replace(ddl, change.old, change.new, 1)
				if got := migrate(target); !strings.Contains(got, change.want) {
					t.Errorf("%s: the migration is\n%s\nwant one with %q", change.name, got, change.want)
				}
				if got := migrate(ddl); got == "" {
					t.Errorf("%s: no migration back to the DDL", change.name)
				}
			}
		})
	}
}

// sdlPlan syncs d and plans its SDL's migration to target.
func sdlPlan(t *testing.T, d *Driver, target string) *catalog.MigrationPlan {
	t.Helper()
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	sdl, err := sdlDefinition(m)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := catalog.BuildSDLMigrationPlan(sdl, target, catalog.SDLMigrationOptions{SkipSchemas: []string{"public"}})
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestUserDatabases(t *testing.T) {
	databases := []*metadatapb.DatabaseSchemaMetadata{{Name: "template0"}, {Name: "template1"}, {Name: "postgres"}, {Name: "appdb"}}
	names := func(neon bool) []string {
		var got []string
		for _, database := range userDatabases(databases, neon) {
			got = append(got, database.Name)
		}
		return got
	}
	if got := names(false); !slices.Equal(got, []string{"postgres", "appdb"}) {
		t.Errorf("userDatabases = %v", got)
	}
	if got := names(true); !slices.Equal(got, []string{"appdb"}) {
		t.Errorf("userDatabases on Neon = %v", got)
	}
}

// TestSyncedRowSecurityMigrates migrates between two synced schemas that differ
// in row-level security, policies and persistence, through the metadata
// migration and through SDL, applies each migration on the server, and holds
// the result to the target: a field the sync drops would leave a difference
// the migration cannot see. lookup turns unlogged after lookup_ref, which
// references it, though its name sorts first.
func TestSyncedRowSecurityMigrates(t *testing.T) {
	ctx := context.Background()
	changed := rowSecuritySchema + rowSecurityChange
	for _, role := range []string{"pg16", testcontainer.Default} {
		t.Run(role, func(t *testing.T) {
			for _, dir := range []struct{ name, from, to string }{
				{"forward", rowSecuritySchema, changed},
				{"reverse", changed, rowSecuritySchema},
			} {
				target := syncSetup(t, role, "omni_rls_"+dir.name+"_target", dir.to)
				migrations := map[string]func(from *metadatapb.DatabaseSchemaMetadata) (string, error){
					"metadata": func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
						return catalog.MetadataMigration(ctx, from, target.meta, catalog.MetadataMigrationOptions{})
					},
					"sdl": func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
						source, err := sdlDefinition(from)
						if err != nil {
							return "", err
						}
						want, err := sdlDefinition(target.meta)
						if err != nil {
							return "", err
						}
						plan, err := catalog.BuildSDLMigrationPlan(source, want, catalog.SDLMigrationOptions{})
						if err != nil {
							return "", err
						}
						return plan.SQL(), nil
					},
				}
				for _, kind := range []string{"metadata", "sdl"} {
					source := syncSetup(t, role, "omni_rls_"+dir.name+"_"+kind, dir.from)
					migration, err := migrations[kind](source.meta)
					if err != nil {
						t.Fatalf("%s %s: %v", dir.name, kind, err)
					}
					if _, err := source.db.ExecContext(ctx, migration); err != nil {
						t.Fatalf("%s %s migration failed: %v\n%s", dir.name, kind, err, migration)
					}
					migrated, err := source.SyncDatabase(ctx)
					if err != nil {
						t.Fatal(err)
					}
					if diff := restoreDiff(target.meta, migrated); diff != "" {
						t.Errorf("%s %s migration leaves the database different from its target (-target +migrated):\n%s", dir.name, kind, diff)
					}
				}
			}
		})
	}
}

// syncSetup runs setup in a database of its own on the server of role and
// returns a driver on it with the database's metadata.
func syncSetup(t *testing.T, role, name, setup string) struct {
	*Driver
	meta *metadatapb.DatabaseSchemaMetadata
} {
	t.Helper()
	d := &Driver{db: testcontainer.OpenDatabaseNumberingOIDs(t, role, name), databaseName: name}
	t.Cleanup(func() { d.db.Close() })
	mustExec(t, d.db, setup)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return struct {
		*Driver
		meta *metadatapb.DatabaseSchemaMetadata
	}{d, m}
}

// engineMigrations are the migrations Bytebase asks pg/analysis's Engine for
// on a server of version, each from a synced schema to target: the metadata
// migration, and the SDL migration from the synced schema's SDL to target's.
func engineMigrations(ctx context.Context, target *metadatapb.DatabaseSchemaMetadata, version string) map[string]func(*metadatapb.DatabaseSchemaMetadata) (string, error) {
	return map[string]func(*metadatapb.DatabaseSchemaMetadata) (string, error){
		"metadata": func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
			return pganalysis.Engine.MetadataMigration(ctx, omnianalysis.MetadataMigrationRequest{
				From:          &omnianalysis.Database{Metadata: from},
				To:            &omnianalysis.Database{Metadata: target},
				EngineVersion: version,
			})
		},
		"sdl": func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
			source, err := sdlDefinition(from)
			if err != nil {
				return "", err
			}
			want, err := sdlDefinition(target)
			if err != nil {
				return "", err
			}
			return pganalysis.Engine.SDLMigration(ctx, omnianalysis.SDLMigrationRequest{
				Source:        source,
				Target:        want,
				Current:       &omnianalysis.Database{Metadata: from},
				EngineVersion: version,
			})
		},
	}
}

// rowSecuritySchema and rowSecurityChange are the two sides
// TestSyncedRowSecurityMigrates migrates between. The policies call a function
// outside the search path, which a migration must name with its schema.
const rowSecuritySchema = `
CREATE SCHEMA rls;
CREATE FUNCTION rls.allowed(n text) RETURNS boolean LANGUAGE sql STABLE AS $$ SELECT n <> 'x' $$;
CREATE TABLE rls.lookup (k text PRIMARY KEY);
CREATE TABLE rls.lookup_ref (k text REFERENCES rls.lookup);
CREATE TABLE rls.secrets (id int PRIMARY KEY, owner_name text, body text);
ALTER TABLE rls.secrets ENABLE ROW LEVEL SECURITY;
ALTER TABLE rls.secrets FORCE ROW LEVEL SECURITY;
CREATE POLICY p_read ON rls.secrets FOR SELECT TO pg_monitor, PUBLIC USING (owner_name = current_user);
CREATE POLICY p_write ON rls.secrets AS RESTRICTIVE FOR INSERT WITH CHECK (rls.allowed(body));
CREATE POLICY "p upd" ON rls.secrets FOR UPDATE USING (id > 0) WITH CHECK (id > 1);
COMMENT ON POLICY p_read ON rls.secrets IS 'owner''s rows';
CREATE TABLE rls.only_enabled (id int);
ALTER TABLE rls.only_enabled ENABLE ROW LEVEL SECURITY;
CREATE UNLOGGED TABLE rls.cache (k text PRIMARY KEY, n serial);
CREATE TABLE rls.parted (id int, d date) PARTITION BY RANGE (d);
ALTER TABLE rls.parted ENABLE ROW LEVEL SECURITY;
CREATE POLICY parted_p ON rls.parted USING (id > 0);
CREATE TABLE rls.parted_2025 PARTITION OF rls.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
`

const rowSecurityChange = `
ALTER TABLE rls.only_enabled DISABLE ROW LEVEL SECURITY;
ALTER TABLE rls.secrets NO FORCE ROW LEVEL SECURITY;
ALTER TABLE rls.lookup ENABLE ROW LEVEL SECURITY;
DROP POLICY "p upd" ON rls.secrets;
ALTER POLICY p_read ON rls.secrets TO pg_monitor USING (owner_name = session_user);
DROP POLICY p_write ON rls.secrets;
CREATE POLICY p_write ON rls.secrets FOR INSERT TO pg_monitor WITH CHECK (rls.allowed(body));
CREATE POLICY lookup_p ON rls.lookup AS RESTRICTIVE USING (rls.allowed(k));
COMMENT ON POLICY p_read ON rls.secrets IS 'mine';
ALTER TABLE rls.cache SET LOGGED;
ALTER TABLE rls.lookup_ref SET UNLOGGED;
ALTER TABLE rls.lookup SET UNLOGGED;
CREATE UNLOGGED TABLE rls.fresh (id serial PRIMARY KEY, note text);
ALTER TABLE rls.fresh ENABLE ROW LEVEL SECURITY;
CREATE POLICY fresh_p ON rls.fresh FOR SELECT USING (rls.allowed(note));
`

// TestSyncedStorageAndDeferralMigrates migrates between two schemas that
// differ in storage parameters (a table's, its TOAST table's, a partition's,
// an index's and a key constraint's) and in which constraints are
// DEFERRABLE, through the metadata migration, through SDL, and through SDL
// to the schema's own DDL. Each migration must leave the server as the target
// is, and a second migration to the target must find nothing to do. SDL
// states a partition's key through its parent's, so only the metadata
// migration carries the storage parameters of a partition's copy of it.
func TestSyncedStorageAndDeferralMigrates(t *testing.T) {
	ctx := context.Background()
	for _, role := range []string{"pg16", testcontainer.Default} {
		t.Run(role, func(t *testing.T) {
			all := []string{"metadata", "sdl", "ddl"}
			for _, dir := range []struct {
				name, from, to string
				kinds          []string
			}{
				{"forward", storageSchema, storageChanged, all},
				{"reverse", storageChanged, storageSchema, all},
				{"keyed_forward", keyedSchema, keyedSchema + keyedChange, []string{"metadata"}},
				{"keyed_reverse", keyedSchema + keyedChange, keyedSchema, []string{"metadata"}},
			} {
				target := syncSetup(t, role, "omni_storage_"+dir.name+"_target", dir.to)
				want, err := sdlDefinition(target.meta)
				if err != nil {
					t.Fatal(err)
				}
				// The DDL leaves the public schema's comment as the server made it.
				ddl := "COMMENT ON SCHEMA public IS 'standard public schema';\n" + dir.to
				if len(dir.kinds) == len(all) {
					if plan, err := catalog.BuildSDLMigrationPlan(want, ddl, catalog.SDLMigrationOptions{}); err != nil {
						t.Fatal(err)
					} else if plan != nil && plan.SQL() != "" {
						t.Errorf("%s: the synced schema's SDL differs from the DDL that made it:\n%s", dir.name, plan.SQL())
					}
				}
				sdlTo := func(target string) func(*metadatapb.DatabaseSchemaMetadata) (string, error) {
					return func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
						source, err := sdlDefinition(from)
						if err != nil {
							return "", err
						}
						plan, err := catalog.BuildSDLMigrationPlan(source, target, catalog.SDLMigrationOptions{})
						if err != nil || plan == nil {
							return "", err
						}
						return plan.SQL(), nil
					}
				}
				migrations := map[string]func(*metadatapb.DatabaseSchemaMetadata) (string, error){
					"metadata": func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
						return catalog.MetadataMigration(ctx, from, target.meta, catalog.MetadataMigrationOptions{})
					},
					"sdl": sdlTo(want),
					"ddl": sdlTo(ddl),
				}
				for _, kind := range dir.kinds {
					source := syncSetup(t, role, "omni_storage_"+dir.name+"_"+kind, dir.from)
					migration, err := migrations[kind](source.meta)
					if err != nil {
						t.Fatalf("%s %s: %v", dir.name, kind, err)
					}
					if _, err := source.db.ExecContext(ctx, migration); err != nil {
						t.Fatalf("%s %s migration failed: %v\n%s", dir.name, kind, err, migration)
					}
					migrated, err := source.SyncDatabase(ctx)
					if err != nil {
						t.Fatal(err)
					}
					if diff := restoreDiff(target.meta, migrated); diff != "" {
						t.Errorf("%s %s migration leaves the database different from its target (-target +migrated):\n%s\n%s", dir.name, kind, diff, migration)
					}
					if again, err := migrations[kind](migrated); err != nil || again != "" {
						t.Errorf("%s %s: a second migration is not empty (%v):\n%s", dir.name, kind, err, again)
					}
				}
			}
		})
	}
}

// TestSyncedSerialAndMatViewOptionsMigrate migrates between two synced schemas
// that differ in serial sequences' options and materialized views' storage
// parameters.
func TestSyncedSerialAndMatViewOptionsMigrate(t *testing.T) {
	for _, role := range []string{"pg16", testcontainer.Default, testcontainer.PG18} {
		t.Run(role, func(t *testing.T) {
			checkSyncedMigrations(t, role, "omni_serial", serialOptionsSchema, serialOptionsChanged)
		})
	}
}

// TestSyncedSchemaObjectsMigrate migrates through the synced SDL from a schema
// holding one object of each kind to a schema replacing them, and between two schemas that differ in collations, range
// types, foreign data wrappers, servers and tables, and in comments on them,
// on constraints and on view columns. The metadata migration refuses changes to collations, range types
// and foreign tables, and the catalog does not bundle postgres_fdw, whose
// wrapper the DDL's server names, so only the SDL is held to them.
func TestSyncedSchemaObjectsMigrate(t *testing.T) {
	checkSyncedMigrations(t, testcontainer.Default, "omni_schema_objects_create", schemaObjectsOneEach, schemaObjectsSchema, "sdl")
	checkSyncedMigrations(t, testcontainer.Default, "omni_schema_objects", schemaObjectsSchema, schemaObjectsSchema+schemaObjectsChange, "sdl")
}

// schemaObjectsOneEach declares one object of each kind an SDL manages only
// once it declares one, so a migration away from it drops them.
const schemaObjectsOneEach = `
CREATE SCHEMA so;
CREATE FOREIGN DATA WRAPPER so_min;
CREATE SERVER so_min_srv FOREIGN DATA WRAPPER so_min;
CREATE FOREIGN TABLE so.min_ft (id int) SERVER so_min_srv;
CREATE COLLATION so.min_c (provider = libc, locale = 'C');
CREATE TYPE so.min_r AS RANGE (subtype = int4);
`

const schemaObjectsSchema = `
CREATE SCHEMA so;
CREATE EXTENSION postgres_fdw;
CREATE COLLATION so.ci (provider = icu, locale = 'und-u-ks-level2', deterministic = false);
COMMENT ON COLLATION so.ci IS 'case-insensitive';
CREATE COLLATION so.c (provider = libc, locale = 'C');
CREATE FUNCTION so.time_diff(x time, y time) RETURNS float8 LANGUAGE sql STRICT IMMUTABLE AS 'SELECT EXTRACT(EPOCH FROM (x - y))';
CREATE TYPE so.timerange AS RANGE (subtype = time, subtype_diff = so.time_diff);
CREATE TYPE so.floatrange AS RANGE (subtype = float8, subtype_diff = float8mi);
COMMENT ON TYPE so.floatrange IS 'floats';
CREATE TYPE so.textrange AS RANGE (subtype = text, collation = so.c);
CREATE FOREIGN DATA WRAPPER so_plain OPTIONS (debug 'true');
CREATE FUNCTION so.check_options(text[], oid) RETURNS void LANGUAGE plpgsql AS 'BEGIN END';
CREATE FOREIGN DATA WRAPPER so_checked VALIDATOR so.check_options;
CREATE FOREIGN DATA WRAPPER so_handled HANDLER postgres_fdw_handler VALIDATOR postgres_fdw_validator;
CREATE SERVER so_remote FOREIGN DATA WRAPPER postgres_fdw OPTIONS (host 'localhost', dbname 'x');
CREATE SERVER so_local TYPE 'pg' VERSION '17' FOREIGN DATA WRAPPER so_plain;
CREATE FUNCTION so.token() RETURNS text LANGUAGE sql AS $$ SELECT 'x'::text $$;
CREATE FOREIGN TABLE so.ft (id int NOT NULL, name text COLLATE so.ci DEFAULT so.token(), CONSTRAINT ft_id CHECK (id > 0)) SERVER so_remote OPTIONS (table_name 't');
COMMENT ON FOREIGN TABLE so.ft IS 'remote rows';
COMMENT ON COLUMN so.ft.id IS 'remote id';
COMMENT ON CONSTRAINT ft_id ON so.ft IS 'positive';
CREATE TABLE so.t (id int PRIMARY KEY, r so.floatrange, w so.timerange, tr so.textrange, n text COLLATE so.ci, u int CONSTRAINT t_u UNIQUE, CONSTRAINT t_id CHECK (id > 0));
COMMENT ON CONSTRAINT t_pkey ON so.t IS 'key';
COMMENT ON CONSTRAINT t_u ON so.t IS 'unique u';
COMMENT ON CONSTRAINT t_id ON so.t IS 'positive';
CREATE UNIQUE INDEX t_u_id ON so.t (u, id);
COMMENT ON INDEX so.t_u_id IS 'plain unique index';
CREATE TABLE so.c (tid int CONSTRAINT c_t REFERENCES so.t, during tsrange, CONSTRAINT c_ex EXCLUDE USING gist (during WITH &&));
COMMENT ON CONSTRAINT c_t ON so.c IS 'to t';
COMMENT ON CONSTRAINT c_ex ON so.c IS 'no overlap';
COMMENT ON INDEX so.c_ex IS 'overlap index';
CREATE VIEW so.v AS SELECT id, n FROM so.t;
COMMENT ON COLUMN so.v.id IS 'view id';
CREATE MATERIALIZED VIEW so.mv AS SELECT id FROM so.t;
COMMENT ON COLUMN so.mv.id IS 'mv id';
`

const schemaObjectsChange = `
COMMENT ON COLLATION so.ci IS 'ci';
CREATE COLLATION so.de (provider = icu, locale = 'de-DE');
COMMENT ON TYPE so.floatrange IS NULL;
CREATE TYPE so.smallrange AS RANGE (subtype = int2);
ALTER FOREIGN DATA WRAPPER so_plain OPTIONS (SET debug 'false');
ALTER SERVER so_local OPTIONS (ADD host 'h');
CREATE SERVER so_extra FOREIGN DATA WRAPPER so_plain;
CREATE FOREIGN TABLE so.ft2 (k int) SERVER so_extra;
COMMENT ON FOREIGN TABLE so.ft IS 'remote';
COMMENT ON COLUMN so.ft.name IS 'remote name';
COMMENT ON CONSTRAINT t_pkey ON so.t IS 'primary';
COMMENT ON CONSTRAINT c_ex ON so.c IS 'disjoint';
COMMENT ON CONSTRAINT c_t ON so.c IS NULL;
COMMENT ON COLUMN so.v.n IS 'view n';
COMMENT ON COLUMN so.v.id IS NULL;
COMMENT ON COLUMN so.mv.id IS 'mv key';
`

// TestSyncedSerialNamesMigrate migrates to serial columns whose sequence names
// need quoting, in the search path and out of it.
func TestSyncedSerialNamesMigrate(t *testing.T) {
	for _, role := range []string{"pg16", testcontainer.Default, testcontainer.PG18} {
		t.Run(role, func(t *testing.T) {
			checkSyncedMigrations(t, role, "omni_serial_names", serialNamesSchema, serialNamesChanged)
		})
	}
}

// TestSyncedQuotedNamesMigrate migrates to and from a schema whose every
// name holds a double quote, through the metadata migration, the synced SDL
// and the DDL.
func TestSyncedQuotedNamesMigrate(t *testing.T) {
	for _, role := range []string{"pg16", testcontainer.Default, testcontainer.PG18} {
		t.Run(role, func(t *testing.T) {
			checkSyncedMigrations(t, role, "omni_quoted", quotedNamesSchema, quotedNamesSchema+quotedNamesChange)
		})
	}
}

// TestSyncedDropsAndAddsMigrate migrates between a schema of commented
// objects and one without them, which adds columns to a kept table and drops
// composite attributes along with their types. The sequence default is
// written quoted, which the sync writes unquoted. Each pin is a test of its
// own so that a recording starts one server at a time.
func TestSyncedDropsAndAddsMigrate(t *testing.T) {
	checkSyncedMigrations(t, testcontainer.Default, "omni_drops_adds", droppedObjectsSchema, addedColumnsSchema)
}

func TestSyncedDropsAndAddsMigratePG16(t *testing.T) {
	checkSyncedMigrations(t, "pg16", "omni_drops_adds", droppedObjectsSchema, addedColumnsSchema)
}

const droppedObjectsSchema = `
CREATE SCHEMA qs;
CREATE SEQUENCE qs.seq;
CREATE TABLE qs.t (id int DEFAULT nextval('"qs"."seq"'), note text);
COMMENT ON COLUMN qs.t.note IS 'column';
CREATE TYPE qs.mood AS ENUM ('a', 'b');
CREATE DOMAIN qs.moods AS qs.mood;
CREATE TYPE qs.pair AS (x int, m qs.mood, ms qs.moods[]);
CREATE SCHEMA gone;
COMMENT ON SCHEMA gone IS 'schema';
CREATE TABLE gone.t (id int);
COMMENT ON TABLE gone.t IS 'table in a dropped schema';
CREATE TABLE qs.dropped (id int, note text);
COMMENT ON TABLE qs.dropped IS 'table';
COMMENT ON COLUMN qs.dropped.note IS 'column of a dropped table';
CREATE INDEX dropped_note ON qs.dropped (note);
COMMENT ON INDEX qs.dropped_note IS 'index';
CREATE FUNCTION qs.touch() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NEW; END$$;
COMMENT ON FUNCTION qs.touch() IS 'function';
CREATE TRIGGER dropped_touch BEFORE INSERT ON qs.dropped FOR EACH ROW EXECUTE FUNCTION qs.touch();
COMMENT ON TRIGGER dropped_touch ON qs.dropped IS 'trigger';
CREATE POLICY dropped_p ON qs.dropped USING (id > 0);
COMMENT ON POLICY dropped_p ON qs.dropped IS 'policy';
CREATE VIEW qs.v AS SELECT id FROM qs.dropped;
COMMENT ON VIEW qs.v IS 'view';
CREATE MATERIALIZED VIEW qs.mv AS SELECT id FROM qs.dropped;
COMMENT ON MATERIALIZED VIEW qs.mv IS 'materialized view';
CREATE SEQUENCE qs.seq2;
COMMENT ON SEQUENCE qs.seq2 IS 'sequence';
CREATE TYPE qs.kind AS ENUM ('k');
COMMENT ON TYPE qs.kind IS 'type';
CREATE DOMAIN qs.pos AS int CONSTRAINT pos_ck CHECK (VALUE > 0);
COMMENT ON DOMAIN qs.pos IS 'domain';
`

const addedColumnsSchema = `
CREATE SCHEMA qs;
CREATE SEQUENCE qs.seq;
CREATE TABLE qs.t (id int DEFAULT nextval('"qs"."seq"'), z int, a int, m text);
CREATE TYPE qs.pair AS (x int);
`

// quotedNamesChange alters quotedNamesSchema's objects, and adds others of
// quoted names, for TestSyncedQuotedNamesMigrate.
const quotedNamesChange = `
ALTER TABLE "q""s"."ta""ble" ADD COLUMN "e""xtra" int DEFAULT 0;
CREATE INDEX "i""dx2" ON "q""s"."ta""ble" ("c""ol", "m""ood");
CREATE OR REPLACE VIEW "q""s"."v""iew" AS SELECT "i""d", "c""ol", "m""ood" FROM "q""s"."ta""ble";
COMMENT ON TABLE "q""s"."ta""ble" IS 't"able 2';
ALTER TABLE "q""s"."ch""ild" ADD CONSTRAINT "c""hk2" CHECK ("i""d" > 0);
ALTER TABLE "q""s"."ch""ild" ADD CONSTRAINT "f""k2" FOREIGN KEY ("i""d") REFERENCES "q""s"."ta""ble" ("i""d") ON DELETE CASCADE;
CREATE OR REPLACE FUNCTION "q""s"."f""n"("a""rg" int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 2';
ALTER POLICY "p""ol" ON "q""s"."ta""ble" USING (false);
ALTER TYPE "q""s"."pa""ir" ADD ATTRIBUTE "c""z" int;
ALTER DOMAIN "q""s"."po""s" ADD CONSTRAINT "po""s_max" CHECK (VALUE < 100);
CREATE SEQUENCE "q""s"."se""q2" OWNED BY "q""s"."ta""ble"."e""xtra";
CREATE TABLE "q""s"."pa""rt2" PARTITION OF "q""s"."pa""rted" FOR VALUES FROM (10) TO (20);
`

// TestSyncedRebuildsKeepDependents migrates across a table rebuilt by DROP
// TABLE ... CASCADE and across routines dropped and created again. What
// depends on them (defaults, checks, generated columns, indexes, domain
// checks, policies, other routines and columns of the table's row type) must
// come back as the target has it.
func TestSyncedRebuildsKeepDependents(t *testing.T) {
	for _, role := range []string{"pg16", testcontainer.Default, testcontainer.PG18} {
		t.Run(role, func(t *testing.T) {
			checkSyncedMigrations(t, role, "omni_rebuilt", strings.ReplaceAll(rebuiltSchema, "$KEY", "RANGE"), strings.ReplaceAll(rebuiltSchema, "$KEY", "LIST"))
			checkSyncedMigrations(t, role, "omni_recreated", recreatedSchema, recreatedChanged)
		})
	}
}

// checkSyncedMigrations migrates a database synced from one schema to the
// other, each way, through the metadata migration, the synced SDL and the
// DDL, or through kinds of them, in catalogs of the server's release. Each
// migration must apply, leave the server as the target is, and leave nothing
// for a second migration to do.
func checkSyncedMigrations(t *testing.T, role, name, from, to string, kinds ...string) {
	t.Helper()
	ctx := context.Background()
	version := catalog.ParseVersion(testcontainer.ServerVersion(t, role))
	if len(kinds) == 0 {
		kinds = []string{"metadata", "sdl", "ddl"}
	}
	for _, dir := range []struct{ name, from, to string }{
		{"forward", from, to},
		{"reverse", to, from},
	} {
		target := syncSetup(t, role, name+"_"+dir.name+"_target", dir.to)
		want, err := sdlDefinition(target.meta)
		if err != nil {
			t.Fatal(err)
		}
		ddl := "COMMENT ON SCHEMA public IS 'standard public schema';\n" + dir.to
		if slices.Contains(kinds, "ddl") {
			if plan, err := catalog.BuildSDLMigrationPlan(want, ddl, catalog.SDLMigrationOptions{Version: version}); err != nil {
				t.Fatal(err)
			} else if plan != nil && plan.SQL() != "" {
				t.Errorf("%s: the synced schema's SDL differs from the DDL that made it:\n%s", dir.name, plan.SQL())
			}
		}
		sdlTo := func(target string) func(*metadatapb.DatabaseSchemaMetadata) (string, error) {
			return func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
				source, err := sdlDefinition(from)
				if err != nil {
					return "", err
				}
				plan, err := catalog.BuildSDLMigrationPlan(source, target, catalog.SDLMigrationOptions{Version: version})
				if err != nil || plan == nil {
					return "", err
				}
				return plan.SQL(), nil
			}
		}
		migrations := map[string]func(*metadatapb.DatabaseSchemaMetadata) (string, error){
			"metadata": func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
				return catalog.MetadataMigration(ctx, from, target.meta, catalog.MetadataMigrationOptions{Version: version})
			},
			"sdl": sdlTo(want),
			"ddl": sdlTo(ddl),
		}
		for _, kind := range kinds {
			source := syncSetup(t, role, name+"_"+dir.name+"_"+kind, dir.from)
			migration, err := migrations[kind](source.meta)
			if err != nil {
				t.Fatalf("%s %s: %v", dir.name, kind, err)
			}
			if _, err := source.db.ExecContext(ctx, migration); err != nil {
				t.Fatalf("%s %s migration failed: %v\n%s", dir.name, kind, err, migration)
			}
			migrated, err := source.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			// A migration sets none of a partition's own defaults, which a table
			// it drops takes from the partition it detaches.
			for _, m := range []*metadatapb.DatabaseSchemaMetadata{target.meta, migrated} {
				clearPartitionAlters(m)
			}
			if diff := restoreDiff(target.meta, migrated); diff != "" {
				t.Errorf("%s %s migration leaves the database different from its target (-target +migrated):\n%s\n%s", dir.name, kind, diff, migration)
			}
			if again, err := migrations[kind](migrated); err != nil || again != "" {
				t.Errorf("%s %s: a second migration is not empty (%v):\n%s", dir.name, kind, err, again)
			}
		}
	}
}

// serialNamesSchema and serialNamesChanged are the two sides
// TestSyncedSerialNamesMigrate migrates between. uses reads two of the
// sequences from defaults of its own.
const serialNamesSchema = `
CREATE SCHEMA sn;
CREATE TABLE sn.keep (id int);
CREATE TABLE public.keep (id int);
`

const serialNamesChanged = `
CREATE SCHEMA sn;
CREATE TABLE sn.keep (id int, "Ser" serial);
CREATE TABLE public.keep (id int, "Ser" serial);
CREATE TABLE sn."Mixed" (id serial PRIMARY KEY, "Other Col" bigserial, v text);
CREATE TABLE public."Pub" (id serial, "Q" smallserial);
CREATE TABLE public."we'q" (id serial);
CREATE TABLE public."Order" (id serial);
CREATE TABLE public.uses (a int DEFAULT nextval('"Pub_id_seq"'), b int DEFAULT nextval('sn."Mixed_id_seq"'));
`

// rebuiltSchema is the schema TestSyncedRebuildsKeepDependents rebuilds t in,
// by changing its partition key ($KEY). u, w and the routines depend on t, its
// row type or its serial's sequence. A generated column is dropped and added
// again, so each is a table's last column.
const rebuiltSchema = `
CREATE SCHEMA rb;
CREATE TABLE rb.t (id serial, d date) PARTITION BY $KEY (d);
CREATE TABLE rb.t_2025 PARTITION OF rb.t DEFAULT;
CREATE FUNCTION rb.cnt() RETURNS bigint LANGUAGE sql STABLE BEGIN ATOMIC SELECT count(*) FROM rb.t; END;
CREATE FUNCTION rb.rowid(r rb.t) RETURNS int LANGUAGE sql IMMUTABLE AS $$ SELECT 1 $$;
CREATE TABLE rb.u (
    id int PRIMARY KEY,
    n bigint DEFAULT rb.cnt(),
    m bigint CONSTRAINT m_ok CHECK (m <> rb.cnt()),
    s int DEFAULT nextval('rb.t_id_seq'),
    k int DEFAULT rb.rowid(NULL),
    r rb.t,
    ra rb.t[],
    g int GENERATED ALWAYS AS (rb.rowid(NULL) + id) STORED
);
CREATE TABLE rb.w (id int);
CREATE POLICY w_p ON rb.w USING (id < rb.cnt());
CREATE POLICY w_q ON rb.w FOR SELECT USING (EXISTS (SELECT 1 FROM rb.t WHERE t.id = w.id));
`

// recreatedSchema and recreatedChanged are the two sides
// TestSyncedRebuildsKeepDependents migrates between: dbl renames its
// parameter, which only DROP and CREATE can do, and quad calls it. g's type
// changes along with its routine, h's with no routine involved.
const recreatedSchema = `
CREATE SCHEMA fr;
CREATE FUNCTION fr.dbl(x int) RETURNS int LANGUAGE sql IMMUTABLE AS $$ SELECT x * 2 $$;
CREATE FUNCTION fr.quad(x int) RETURNS int LANGUAGE sql IMMUTABLE BEGIN ATOMIC SELECT fr.dbl(fr.dbl(x)); END;
CREATE DOMAIN fr.even AS int CHECK (fr.dbl(VALUE) % 4 = 0);
CREATE TABLE fr.t (
    id int PRIMARY KEY,
    a int DEFAULT fr.quad(1),
    b int CHECK (fr.quad(b) > 0),
    e fr.even,
    h int GENERATED ALWAYS AS (a + 1) STORED,
    g int GENERATED ALWAYS AS (fr.quad(a)) STORED
);
CREATE INDEX t_a ON fr.t (fr.dbl(a));
`

const recreatedChanged = `
CREATE SCHEMA fr;
CREATE FUNCTION fr.dbl(y int) RETURNS int LANGUAGE sql IMMUTABLE AS $$ SELECT y * 2 $$;
CREATE FUNCTION fr.quad(x int) RETURNS int LANGUAGE sql IMMUTABLE BEGIN ATOMIC SELECT fr.dbl(fr.dbl(x)); END;
CREATE DOMAIN fr.even AS int CHECK (fr.dbl(VALUE) % 4 = 0);
CREATE TABLE fr.t (
    id int PRIMARY KEY,
    a int DEFAULT fr.quad(1),
    b int CHECK (fr.quad(b) > 0),
    e fr.even,
    h bigint GENERATED ALWAYS AS (a + 1) STORED,
    g bigint GENERATED ALWAYS AS (fr.quad(a)) STORED
);
CREATE INDEX t_a ON fr.t (fr.dbl(a));
`

// serialOptionsSchema and serialOptionsChanged are the two sides
// TestSyncedSerialAndMatViewOptionsMigrate migrates between: keep's serial
// changes options, grow gains a serial column, shrink's id stops being one,
// fresh is a new table whose serial has options of its own, and the
// materialized views change and gain storage parameters. keep_k is a unique
// index pg_get_indexdef prints with INCLUDE before NULLS NOT DISTINCT.
const serialOptionsSchema = `
CREATE SCHEMA gs;
CREATE TABLE gs.keep (id serial, k int, v int);
CREATE UNIQUE INDEX keep_k ON gs.keep (k) INCLUDE (v) NULLS NOT DISTINCT;
CREATE TABLE gs.grow (a int);
CREATE TABLE gs.shrink (id serial, a int);
CREATE MATERIALIZED VIEW gs.mv WITH (fillfactor = 70) AS SELECT k, v FROM gs.keep;
`

const serialOptionsChanged = `
CREATE SCHEMA gs;
CREATE TABLE gs.keep (id serial, k int, v int);
ALTER SEQUENCE gs.keep_id_seq INCREMENT BY 5 CACHE 10;
CREATE UNIQUE INDEX keep_k ON gs.keep (k) INCLUDE (v) NULLS NOT DISTINCT;
CREATE TABLE gs.grow (a int, id serial);
ALTER SEQUENCE gs.grow_id_seq START WITH 100;
CREATE TABLE gs.shrink (id int NOT NULL, a int);
CREATE TABLE gs.fresh (id bigserial, body text);
ALTER SEQUENCE gs.fresh_id_seq INCREMENT BY 2 MAXVALUE 1000000;
CREATE MATERIALIZED VIEW gs.mv WITH (fillfactor = 50, autovacuum_enabled = false) AS SELECT k, v FROM gs.keep;
CREATE MATERIALIZED VIEW gs.mv_text WITH (toast.autovacuum_enabled = false) AS SELECT body FROM gs.fresh;
`

// storageSchema and storageChanged are the two sides
// TestSyncedStorageAndDeferralMigrates migrates between. They declare
// DEFERRABLE on columns as well as on tables, which PostgreSQL applies to the
// key before it. Their keys' INCLUDE and NULLS NOT DISTINCT check that the
// dump and SDL keep a key's index clauses. parted_2025_id is attached to
// parted_id on both sides, grow
// gains the column that makes its TOAST table along with a TOAST option, and
// child's and ref_user's foreign keys change their deferral while the key or
// unique index they reference is rebuilt.
const storageSchema = `
CREATE SCHEMA st;
CREATE FUNCTION st.noop() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NULL; END$$;
CREATE TABLE st.parent (id int PRIMARY KEY, code text, CONSTRAINT parent_code_key UNIQUE (code) WITH (fillfactor = 70));
CREATE TABLE st.child (
    id int CONSTRAINT child_pkey PRIMARY KEY WITH (fillfactor = 80),
    parent_id int REFERENCES st.parent,
    note text,
    during tstzrange,
    CONSTRAINT child_no_overlap EXCLUDE USING gist (during WITH &&)
) WITH (fillfactor = 70, autovacuum_enabled = false);
CREATE INDEX child_note ON st.child (note) WITH (fillfactor = 60);
CREATE TABLE st.parted (id int, d date) PARTITION BY RANGE (d);
CREATE TABLE st.parted_2025 PARTITION OF st.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') WITH (fillfactor = 90);
CREATE INDEX parted_2025_id ON st.parted_2025 (id);
CREATE INDEX parted_id ON st.parted (id);
CREATE TABLE st.grow (id int);
CREATE TABLE st.ref (id int, payload int);
CREATE UNIQUE INDEX ref_id ON st.ref (id);
CREATE TABLE st.ref_user (ref_id int REFERENCES st.ref (id));
CREATE CONSTRAINT TRIGGER child_check AFTER INSERT ON st.child FOR EACH ROW EXECUTE FUNCTION st.noop();
`

const storageChanged = `
CREATE SCHEMA st;
CREATE FUNCTION st.noop() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NULL; END$$;
CREATE TABLE st.parent (id int, code text, PRIMARY KEY (id) INCLUDE (code), CONSTRAINT parent_code_key UNIQUE (code) DEFERRABLE INITIALLY DEFERRED);
CREATE TABLE st.child (
    id int CONSTRAINT child_pkey PRIMARY KEY WITH (fillfactor = 50) DEFERRABLE,
    parent_id int REFERENCES st.parent DEFERRABLE INITIALLY DEFERRED,
    note text,
    during tstzrange,
    CONSTRAINT child_no_overlap EXCLUDE USING gist (during WITH &&) WITH (fillfactor = 40) DEFERRABLE
) WITH (fillfactor = 60, toast.autovacuum_enabled = false);
CREATE INDEX child_note ON st.child (note);
CREATE TABLE st.parted (id int, d date) PARTITION BY RANGE (d);
CREATE TABLE st.parted_2025 PARTITION OF st.parted FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
CREATE TABLE st.parted_2026 PARTITION OF st.parted FOR VALUES FROM ('2026-01-01') TO ('2027-01-01') WITH (autovacuum_enabled = off);
CREATE INDEX parted_2025_id ON st.parted_2025 (id) WITH (fillfactor = 70);
CREATE INDEX parted_id ON st.parted (id);
CREATE TABLE st.grow (id int, body text) WITH (toast.autovacuum_enabled = false);
CREATE TABLE st.ref (id int, payload int);
CREATE UNIQUE INDEX ref_id ON st.ref (id) INCLUDE (payload);
CREATE TABLE st.ref_user (ref_id int REFERENCES st.ref (id) DEFERRABLE);
CREATE TABLE st.fresh (
    id int PRIMARY KEY WITH (fillfactor = 85) DEFERRABLE,
    body text,
    CONSTRAINT fresh_body_key UNIQUE NULLS NOT DISTINCT (body)
) WITH (toast.autovacuum_enabled = false, fillfactor = 75);
CREATE INDEX fresh_body ON st.fresh (body) WITH (fillfactor = 65);
CREATE CONSTRAINT TRIGGER child_check AFTER INSERT ON st.child DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION st.noop();
`

// keyedSchema is a partitioned table whose partition's copy of the primary
// key keyedChange gives storage parameters of its own, as it does a new
// partition's.
const keyedSchema = `
CREATE SCHEMA st;
CREATE TABLE st.keyed (id int PRIMARY KEY) PARTITION BY RANGE (id);
CREATE TABLE st.keyed_1 PARTITION OF st.keyed FOR VALUES FROM (0) TO (10);
`

const keyedChange = `ALTER INDEX st.keyed_1_pkey SET (fillfactor = 60);
CREATE TABLE st.keyed_2 PARTITION OF st.keyed FOR VALUES FROM (10) TO (20);
ALTER INDEX st.keyed_2_pkey SET (fillfactor = 50);
`

// TestSyncedInheritanceAndDomainsMigrates migrates between two synced schemas
// that differ in table inheritance and domains, through the metadata migration
// and through SDL, applies each migration on the server, and holds the result
// to the target. The children's names sort before their parents' on purpose.
// Each migration is asked for the server's version, as Bytebase asks.
func TestSyncedInheritanceAndDomainsMigrates(t *testing.T) {
	ctx := context.Background()
	changed := inheritanceDomainSchema + inheritanceDomainChange
	for _, role := range []string{"pg16", testcontainer.Default} {
		t.Run(role, func(t *testing.T) {
			version := catalog.ParseVersion(testcontainer.ServerVersion(t, role))
			for _, dir := range []struct{ name, from, to string }{
				{"forward", inheritanceDomainSchema, changed},
				{"reverse", changed, inheritanceDomainSchema},
			} {
				target := syncSetup(t, role, "omni_inh_"+dir.name+"_target", dir.to)
				migrations := map[string]func(from *metadatapb.DatabaseSchemaMetadata) (string, error){
					"metadata": func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
						return catalog.MetadataMigration(ctx, from, target.meta, catalog.MetadataMigrationOptions{Version: version})
					},
					"sdl": func(from *metadatapb.DatabaseSchemaMetadata) (string, error) {
						source, err := sdlDefinition(from)
						if err != nil {
							return "", err
						}
						want, err := sdlDefinition(target.meta)
						if err != nil {
							return "", err
						}
						plan, err := catalog.BuildSDLMigrationPlan(source, want, catalog.SDLMigrationOptions{Version: version})
						if err != nil {
							return "", err
						}
						if plan == nil {
							return "", nil
						}
						return plan.SQL(), nil
					},
				}
				for _, kind := range []string{"metadata", "sdl"} {
					source := syncSetup(t, role, "omni_inh_"+dir.name+"_"+kind, dir.from)
					migration, err := migrations[kind](source.meta)
					if err != nil {
						t.Fatalf("%s %s: %v", dir.name, kind, err)
					}
					if _, err := source.db.ExecContext(ctx, migration); err != nil {
						t.Fatalf("%s %s migration failed: %v\n%s", dir.name, kind, err, migration)
					}
					migrated, err := source.SyncDatabase(ctx)
					if err != nil {
						t.Fatal(err)
					}
					want := target.meta
					if kind == "sdl" {
						want, migrated = validChecks(want), validChecks(migrated)
					}
					if diff := restoreDiff(want, migrated); diff != "" {
						t.Errorf("%s %s migration leaves the database different from its target (-target +migrated):\n%s\n%s", dir.name, kind, diff, migration)
					}
					again, err := migrations[kind](migrated)
					if err != nil {
						t.Fatal(err)
					}
					if again != "" {
						t.Errorf("%s %s: a second migration from the migrated database is not empty:\n%s", dir.name, kind, again)
					}
				}
			}
		})
	}
}

// validChecks returns m with its domains' NOT VALID checks and its tables'
// inherited ones valid: SDL has no ALTER DOMAIN, and a table its SDL creates
// takes its parents' CHECKs valid.
func validChecks(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	m = proto.CloneOf(m)
	for _, schema := range m.Schemas {
		for _, domain := range schema.Domains {
			for _, check := range domain.CheckConstraints {
				check.Expression = strings.TrimSuffix(check.Expression, " NOT VALID")
			}
		}
		for _, table := range schema.Tables {
			for _, check := range table.CheckConstraints {
				if check.Inherited {
					check.Expression = strings.TrimSuffix(check.Expression, " NOT VALID")
				}
			}
		}
	}
	return m
}

// inheritanceDomainSchema and inheritanceDomainChange are the two sides
// TestSyncedInheritanceAndDomainsMigrates migrates between.
const inheritanceDomainSchema = `
CREATE SCHEMA inh;
CREATE TABLE inh.zparent (id int NOT NULL, name text DEFAULT 'x', CONSTRAINT zparent_id_check CHECK (id > 0));
CREATE TABLE inh.other (tag text);
CREATE TABLE inh.child (extra int, name text, tag text) INHERITS (inh.zparent);
CREATE TABLE inh.grandchild () INHERITS (inh.child);
CREATE SCHEMA dom;
CREATE DOMAIN dom.posint AS integer CONSTRAINT posint_check CHECK (VALUE > 0) NOT NULL DEFAULT 1;
CREATE DOMAIN dom.email AS text COLLATE "C" CHECK (VALUE ~ '@');
CREATE DOMAIN dom.small AS dom.posint CHECK (VALUE < 100);
CREATE TABLE dom.t (id dom.posint, e dom.email, n integer, s dom.small);
CREATE DOMAIN dom."Mixed Code" AS integer;
CREATE DOMAIN dom.lax AS numeric(10,2);
ALTER DOMAIN dom.lax ADD CONSTRAINT lax_c CHECK (VALUE > 0) NOT VALID;
CREATE TABLE dom.quoted (x dom."Mixed Code", l dom.lax, e dom.email COLLATE "default");
`

const inheritanceDomainChange = `
ALTER TABLE inh.child INHERIT inh.other;
ALTER TABLE inh.child ALTER COLUMN id SET DEFAULT 5;
ALTER TABLE inh.zparent ADD COLUMN created date;
ALTER TABLE inh.zparent ADD COLUMN rank int DEFAULT 1;
ALTER TABLE inh.child ALTER COLUMN rank SET DEFAULT 2;
CREATE TABLE inh.achild (note text) INHERITS (inh.zparent);
ALTER TABLE inh.zparent ADD CONSTRAINT zparent_name CHECK (name <> '') NOT VALID;
ALTER DOMAIN dom.posint DROP CONSTRAINT posint_check;
ALTER DOMAIN dom.posint ADD CONSTRAINT posint_big CHECK (VALUE > 10) NOT VALID;
ALTER DOMAIN dom.email SET DEFAULT 'a@b';
ALTER DOMAIN dom.email SET NOT NULL;
COMMENT ON DOMAIN dom.email IS 'mail';
CREATE DOMAIN dom.code AS varchar(10) CHECK (VALUE <> '');
ALTER TABLE dom.t ADD COLUMN c dom.code;
ALTER TABLE dom.t ALTER COLUMN n TYPE dom.small;
CREATE TABLE inh.ztyped (id dom.code) INHERITS (inh.other);
ALTER TABLE inh.grandchild ALTER COLUMN name DROP DEFAULT;
ALTER DOMAIN dom.lax VALIDATE CONSTRAINT lax_c;
CREATE FUNCTION dom.is_even(n bigint) RETURNS boolean LANGUAGE sql IMMUTABLE AS $$ SELECT n % 2 = 0 $$;
CREATE SEQUENCE dom.ticket_seq;
CREATE DOMAIN dom.ticket AS bigint DEFAULT nextval('dom.ticket_seq') CHECK (dom.is_even(VALUE));
CREATE TABLE dom.ticketed (t dom.ticket);
`

// TestSyncNotEnforcedConstraints syncs PostgreSQL 18's NOT ENFORCED checks
// and foreign keys: sync reads conenforced into NotEnforced, and a check's
// expression ends as pg_get_constraintdef writes it, in NOT ENFORCED for such
// a check and NOT VALID for an enforced one not yet validated.
func TestSyncNotEnforcedConstraints(t *testing.T) {
	d := openDriver(t, testcontainer.PG18)
	mustExec(t, d.db, `
CREATE TABLE parent (
    id integer PRIMARY KEY,
    a integer CONSTRAINT a_pos CHECK (a > 0) NOT ENFORCED,
    b integer,
    CONSTRAINT b_pos CHECK (b > 0),
    CONSTRAINT b_small CHECK (b < 100) NOT ENFORCED NO INHERIT
);
ALTER TABLE parent ADD CONSTRAINT b_odd CHECK (b % 2 = 1) NOT VALID;
ALTER TABLE parent ADD CONSTRAINT b_even CHECK (b % 2 = 0) NOT VALID NOT ENFORCED;
CREATE TABLE child () INHERITS (parent);
CREATE TABLE ref (
    a integer CONSTRAINT ref_a_fk REFERENCES parent NOT ENFORCED,
    b integer CONSTRAINT ref_b_fk REFERENCES parent DEFERRABLE INITIALLY DEFERRED
);`)
	m, err := d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var fks []string
	for _, fk := range findTable(t, m, "public", "ref").ForeignKeys {
		fks = append(fks, fmt.Sprintf("%s: not_enforced=%t deferrable=%t initially_deferred=%t", fk.Name, fk.NotEnforced, fk.Deferrable, fk.InitiallyDeferred))
	}
	if diff := cmp.Diff([]string{
		"ref_a_fk: not_enforced=true deferrable=false initially_deferred=false",
		"ref_b_fk: not_enforced=false deferrable=true initially_deferred=true",
	}, fks); diff != "" {
		t.Errorf("foreign keys (-want +got):\n%s", diff)
	}
	checks := func(table *metadatapb.TableMetadata) []string {
		var out []string
		for _, check := range table.CheckConstraints {
			out = append(out, fmt.Sprintf("%s: %s not_enforced=%t inherited=%t", check.Name, check.Expression, check.NotEnforced, check.Inherited))
		}
		return out
	}
	got := map[string][]string{
		"parent": checks(findTable(t, m, "public", "parent")),
		"child":  checks(findTable(t, m, "public", "child")),
	}
	want := map[string][]string{
		"parent": {
			"a_pos: (a > 0) NOT ENFORCED not_enforced=true inherited=false",
			"b_even: ((b % 2) = 0) NOT ENFORCED not_enforced=true inherited=false",
			"b_odd: ((b % 2) = 1) NOT VALID not_enforced=false inherited=false",
			"b_pos: (b > 0) not_enforced=false inherited=false",
			"b_small: (b < 100) NO INHERIT NOT ENFORCED not_enforced=true inherited=false",
		},
		// A table that inherits a CHECK takes it valid, and NOT ENFORCED
		// when its parent's is.
		"child": {
			"a_pos: (a > 0) NOT ENFORCED not_enforced=true inherited=true",
			"b_even: ((b % 2) = 0) NOT ENFORCED not_enforced=true inherited=true",
			"b_odd: ((b % 2) = 1) not_enforced=false inherited=true",
			"b_pos: (b > 0) not_enforced=false inherited=true",
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("checks (-want +got):\n%s", diff)
	}
}

// TestSyncedEnforcementMigrates migrates between two PostgreSQL 18 schemas
// that differ in which CHECKs and foreign keys are NOT ENFORCED, through the
// metadata migration and the synced SDL, as Bytebase asks pg/analysis's
// Engine for them with the server's version. The migration must leave the
// server as the target is, and a second migration to the target must find
// nothing to do.
func TestSyncedEnforcementMigrates(t *testing.T) {
	ctx := context.Background()
	version := testcontainer.ServerVersion(t, testcontainer.PG18)
	for _, dir := range []struct{ name, from, to string }{
		{"forward", enforcementSchema, enforcementSchema + enforcementChange},
		{"reverse", enforcementSchema + enforcementChange, enforcementSchema},
	} {
		target := syncSetup(t, testcontainer.PG18, "omni_enforced_"+dir.name+"_target", dir.to)
		migrations := engineMigrations(ctx, target.meta, version)
		for _, kind := range []string{"metadata", "sdl"} {
			source := syncSetup(t, testcontainer.PG18, "omni_enforced_"+dir.name+"_"+kind, dir.from)
			migration, err := migrations[kind](source.meta)
			if err != nil {
				t.Fatalf("%s %s: %v", dir.name, kind, err)
			}
			if _, err := source.db.ExecContext(ctx, migration); err != nil {
				t.Fatalf("%s %s migration failed: %v\n%s", dir.name, kind, err, migration)
			}
			migrated, err := source.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if diff := restoreDiff(target.meta, migrated); diff != "" {
				t.Errorf("%s %s migration leaves the database different from its target (-target +migrated):\n%s\n%s", dir.name, kind, diff, migration)
			}
			if again, err := migrations[kind](migrated); err != nil || again != "" {
				t.Errorf("%s %s: a second migration is not empty (%v):\n%s", dir.name, kind, err, again)
			}
		}
	}
}

// enforcementSchema and enforcementChange are the two sides
// TestSyncedEnforcementMigrates migrates between: a CHECK becomes enforced,
// another NOT ENFORCED, a foreign key NOT ENFORCED and another enforced, and a
// new table declares a NOT ENFORCED column CHECK and foreign key.
const enforcementSchema = `
CREATE SCHEMA enf;
CREATE TABLE enf.t (
    id int PRIMARY KEY,
    a int CONSTRAINT a_pos CHECK (a > 0) NOT ENFORCED,
    b int,
    CONSTRAINT b_pos CHECK (b > 0),
    CONSTRAINT b_small CHECK (b < 100) NOT ENFORCED
);
CREATE TABLE enf.r (
    x int CONSTRAINT x_fk REFERENCES enf.t,
    y int CONSTRAINT y_fk REFERENCES enf.t NOT ENFORCED
);
`

const enforcementChange = `
ALTER TABLE enf.t DROP CONSTRAINT a_pos;
ALTER TABLE enf.t ADD CONSTRAINT a_pos CHECK (a > 0);
ALTER TABLE enf.t DROP CONSTRAINT b_pos;
ALTER TABLE enf.t ADD CONSTRAINT b_pos CHECK (b > 0) NOT ENFORCED;
ALTER TABLE enf.r ALTER CONSTRAINT x_fk NOT ENFORCED;
ALTER TABLE enf.r ALTER CONSTRAINT y_fk ENFORCED;
CREATE TABLE enf.fresh (x int CONSTRAINT x_nonzero CHECK (x <> 0) NOT ENFORCED REFERENCES enf.t NOT ENFORCED);
`

func clearPartitionAlters(m *metadatapb.DatabaseSchemaMetadata) {
	var clear func([]*metadatapb.TablePartitionMetadata)
	clear = func(partitions []*metadatapb.TablePartitionMetadata) {
		for _, p := range partitions {
			p.Alters = nil
			clear(p.Subpartitions)
		}
	}
	for _, schema := range m.Schemas {
		for _, table := range schema.Tables {
			clear(table.Partitions)
		}
	}
}
