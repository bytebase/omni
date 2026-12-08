package catalog

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// TestVirtualGeneratedColumnsByRelease runs each form a generated column's
// kind takes at PostgreSQL 17 and 18. 18 reads VIRTUAL, and a kind left out,
// as a virtual column (attgenerated 'v'); 17's grammar requires STORED, so
// it refuses both with 42601 wherever a column is defined. The 18 answers
// are TestVirtualGeneratedColumnsMatchPostgres's, which asks the server.
func TestVirtualGeneratedColumnsByRelease(t *testing.T) {
	const server = "CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; "
	for _, tc := range []struct {
		name     string
		sql      string
		schema   string // where table t is; "" for public
		want17   string // SQLSTATE, or the kind of t.b
		want18   string
		required bool
	}{
		{name: "omitted", sql: "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))", want17: "42601", want18: "v"},
		{name: "virtual", sql: "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)", want17: "42601", want18: "v"},
		{name: "stored", sql: "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)", want17: "s", want18: "s"},
		{name: "add_column", sql: "CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b int GENERATED ALWAYS AS (a * 2)", want17: "42601", want18: "v"},
		{name: "foreign_table", sql: server + "CREATE FOREIGN TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)) SERVER s", want17: "42601", want18: "v"},
		{name: "schema_element", sql: "CREATE SCHEMA sc CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)", schema: "sc", want17: "42601", want18: "v"},
		{name: "domain", sql: "CREATE DOMAIN d AS int GENERATED ALWAYS AS (1) VIRTUAL", want17: "42601", want18: "0A000"},
		{name: "domain_stored", sql: "CREATE DOMAIN d AS int GENERATED ALWAYS AS (1) STORED", want17: "0A000", want18: "0A000"},
	} {
		for _, run := range []struct {
			v    Version
			want string
		}{{PG17, tc.want17}, {PG18, tc.want18}} {
			code, c := execCodeVersion(t, run.v, "", tc.sql)
			got := code
			if code == "" {
				schema := tc.schema
				if schema == "" {
					schema = "public"
				}
				rel := c.GetRelation(schema, "t")
				if rel == nil {
					t.Errorf("%s at %d: no table t", tc.name, run.v)
					continue
				}
				got = string(rel.Columns[1].Generated)
			}
			if got != run.want {
				t.Errorf("%s at %d: got %q, want %q", tc.name, run.v, got, run.want)
			}
		}
	}
}

// TestLoadMetadataVirtualGeneratedColumn loads a synced virtual column as a
// virtual one whatever release the catalog simulates, since the server that
// synced it holds it, and writes one the catalog adds back as
// GenerationMetadata_TYPE_VIRTUAL.
func TestLoadMetadataVirtualGeneratedColumn(t *testing.T) {
	original := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "public",
		Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{
			{Name: "a", Type: "integer", Nullable: true},
			{Name: "b", Type: "integer", Nullable: true, Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: "(a + 1)"}},
			{Name: "s", Type: "integer", Nullable: true, Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_STORED, Expression: "(a + 2)"}},
		}}},
	}}}
	for _, v := range []Version{PG17, PG18} {
		before := NewWithVersion(v)
		before.SetSearchPath([]string{"public"})
		report, err := before.LoadMetadata(context.Background(), original, LoadMetadataOptions{Full: true})
		if err != nil {
			t.Fatalf("LoadMetadata at %d: %v", v, err)
		}
		requireCleanReport(t, report)
		rel := requireRelation(t, before, "public", "t")
		if b := rel.Columns[1]; b.Generated != 'v' || b.GenerationExpr != "(a + 1)" {
			t.Errorf("at %d: b is %q %q, want 'v' %q", v, b.Generated, b.GenerationExpr, "(a + 1)")
		}
		if s := rel.Columns[2]; s.Generated != 's' {
			t.Errorf("at %d: s is %q, want 's'", v, s.Generated)
		}
	}

	before := NewWithVersion(PG18)
	before.SetSearchPath([]string{"public"})
	if _, err := before.LoadMetadata(context.Background(), original, LoadMetadataOptions{Full: true}); err != nil {
		t.Fatal(err)
	}
	after := before.Clone()
	if _, err := after.Exec("ALTER TABLE t ADD COLUMN c int GENERATED ALWAYS AS (a * 2)", nil); err != nil {
		t.Fatal(err)
	}
	updated := ApplyDiffToMetadata(original, before, after, Diff(before, after))
	kinds := map[string]string{}
	for _, col := range updated.GetSchemas()[0].GetTables()[0].GetColumns() {
		if gen := col.GetGeneration(); gen != nil {
			kinds[col.GetName()] = gen.GetType().String() + " " + gen.GetExpression()
		}
	}
	for name, want := range map[string]string{
		"b": "TYPE_VIRTUAL (a + 1)",
		"s": "TYPE_STORED (a + 2)",
		"c": "TYPE_VIRTUAL (a * 2)",
	} {
		if kinds[name] != want {
			t.Errorf("updated metadata: column %s is %q, want %q", name, kinds[name], want)
		}
	}
}

// TestMigrationWritesVirtualGeneratedColumns writes a virtual column with its
// kind, in a CREATE TABLE and an ADD COLUMN, and rebuilds a column whose kind
// changes: PostgreSQL alters neither the kind nor, for a virtual column, the
// expression's absence.
func TestMigrationWritesVirtualGeneratedColumns(t *testing.T) {
	for _, tc := range []struct {
		name, from, to string
		want           []string
	}{
		{
			name: "create_table",
			to:   "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1), c int GENERATED ALWAYS AS (a + 2) STORED)",
			want: []string{`"b" integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL`, `"c" integer GENERATED ALWAYS AS ((a + 2)) STORED`},
		},
		{
			name: "add_column",
			from: "CREATE TABLE t (a int)",
			to:   "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))",
			want: []string{"ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL"},
		},
		{
			name: "stored_to_virtual",
			from: "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)",
			to:   "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)",
			want: []string{"DROP COLUMN b", "ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL"},
		},
		{
			name: "virtual_expression",
			from: "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))",
			to:   "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 2))",
			want: []string{"SET EXPRESSION AS ((a + 2))"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, err := LoadSQLWithVersion(tc.from, PG18)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQLWithVersion(tc.to, PG18)
			if err != nil {
				t.Fatal(err)
			}
			sql := GenerateMigration(from, to, Diff(from, to)).SQL()
			for _, want := range tc.want {
				if !strings.Contains(sql, want) {
					t.Errorf("migration lacks %q:\n%s", want, sql)
				}
			}
		})
	}
}
