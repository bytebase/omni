package analysis

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oceanbase/catalog"
)

func oceanBaseMigration(t *testing.T, from, to *metadata.SchemaMetadata) (string, error) {
	t.Helper()
	database := func(schema *metadata.SchemaMetadata) *analysis.Database {
		return &analysis.Database{Metadata: &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{schema}}, ObjectCaseSensitive: true}
	}
	return Engine.MetadataMigration(context.Background(), analysis.MetadataMigrationRequest{From: database(from), To: database(to)})
}

func TestEngineMetadataMigrationOceanBase(t *testing.T) {
	id := &metadata.ColumnMetadata{Name: "id", Type: "int"}
	extra := &metadata.ColumnMetadata{Name: "name", Type: "varchar(64)", Nullable: true, Default: "NULL"}
	sql, err := oceanBaseMigration(t,
		&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{id}}}},
		&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{id, extra}}}})
	if err != nil || sql != "ALTER TABLE `t` ADD COLUMN `name` varchar(64) DEFAULT NULL" {
		t.Fatalf("migration = %q, %v", sql, err)
	}
}

func TestEngineMetadataMigrationOceanBaseRefusesEventWithoutDefinition(t *testing.T) {
	withEvent := &metadata.SchemaMetadata{Events: []*metadata.EventMetadata{{Name: "e"}}}
	if _, err := oceanBaseMigration(t, withEvent, &metadata.SchemaMetadata{}); err == nil || !strings.Contains(err.Error(), "event:e") {
		t.Fatalf("dropped event error = %v", err)
	}
	if _, err := oceanBaseMigration(t, &metadata.SchemaMetadata{}, withEvent); err == nil || !strings.Contains(err.Error(), "event:e") {
		t.Fatalf("added event error = %v", err)
	}
}

func TestEngineExtractMetadataOceanBase(t *testing.T) {
	meta, err := Engine.ExtractMetadata(context.Background(), "CREATE TABLE `t` (`a` int NOT NULL, PRIMARY KEY (`a`));")
	if err != nil || meta.GetName() != "tmp" || len(meta.GetSchemas()) != 1 || len(meta.GetSchemas()[0].GetTables()) != 1 {
		t.Fatalf("extracted = %v, %v", meta, err)
	}
}

// fakeMetadataMigration loads empty catalogs, failing with loadErr or
// reporting problems, and renders sql when both snapshots loaded under
// bbcatalog.
func fakeMetadataMigration(loadErr error, problems map[string]error, sql string) metadataMigrator {
	var loaded []string
	return metadataMigrator{
		load: func(_ context.Context, meta *metadata.DatabaseSchemaMetadata, database string) (*catalog.Catalog, []map[string]error, error) {
			if loadErr != nil {
				return nil, nil, loadErr
			}
			if meta == nil {
				return nil, nil, errors.New("nil snapshot")
			}
			loaded = append(loaded, database)
			return catalog.New(), []map[string]error{problems}, nil
		},
		migration: func(_, _ *catalog.Catalog) string {
			if !reflect.DeepEqual(loaded[len(loaded)-2:], []string{"bbcatalog", "bbcatalog"}) {
				return "unexpected load"
			}
			return sql
		},
	}
}

func oneTable(name string, mutate ...func(*metadata.TableMetadata)) *analysis.Database {
	table := &metadata.TableMetadata{Name: name, Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}}
	for _, m := range mutate {
		m(table)
	}
	return &analysis.Database{Name: "d", Metadata: &metadata.DatabaseSchemaMetadata{Name: "d", Schemas: []*metadata.SchemaMetadata{{Tables: []*metadata.TableMetadata{table}}}}}
}

func TestMetadataMigrationWithAFakeCatalog(t *testing.T) {
	ctx := context.Background()
	run := func(m metadataMigrator, from, to *analysis.Database) (string, string) {
		sql, err := m.metadataMigration(ctx, analysis.MetadataMigrationRequest{From: from, To: to})
		if err != nil {
			return sql, err.Error()
		}
		return sql, ""
	}
	plain := fakeMetadataMigration(nil, nil, "ALTER TABLE `bbcatalog`.`t` ADD COLUMN `b` int")

	if sql, err := run(plain, nil, &analysis.Database{}); sql != "ALTER TABLE `t` ADD COLUMN `b` int" || err != "" {
		t.Fatalf("nil and empty sides = %q, %q", sql, err)
	}
	if _, err := run(fakeMetadataMigration(errors.New("boom"), nil, ""), nil, nil); err != "failed to load source schema: boom" {
		t.Fatalf("load error = %q", err)
	}

	caseSensitive := func(d *analysis.Database) *analysis.Database { d.ObjectCaseSensitive = true; return d }
	for _, tc := range []struct {
		name     string
		from, to *analysis.Database
		want     string
	}{
		{"rename", caseSensitive(oneTable("Foo")), oneTable("foo"), `case-only rename "Foo" to "foo" is not supported by the catalog diff`},
		{"collision", oneTable("Foo"), caseSensitive(&analysis.Database{Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "Foo"}},
			Views:  []*metadata.ViewMetadata{{Name: "foo"}},
		}}}}), `case-sensitive schema has "Foo" and "foo", which the catalog cannot distinguish`},
		{"insensitive", oneTable("Foo"), oneTable("foo"), ""},
	} {
		if _, err := run(plain, tc.from, tc.to); err != tc.want {
			t.Errorf("%s: error = %q, want %q", tc.name, err, tc.want)
		}
	}

	broken := fakeMetadataMigration(nil, map[string]error{"table:t": errors.New("bad default")}, "")
	if _, err := run(broken, oneTable("t"), oneTable("t", func(t *metadata.TableMetadata) { t.Comment = "c" })); err != "cannot generate a migration for objects whose definitions could not be loaded: table:t: bad default" {
		t.Fatalf("changed unloadable table = %q", err)
	}
	statistics := func(t *metadata.TableMetadata) { t.RowCount, t.DataSize, t.IndexSize, t.DataFree = 1, 2, 3, 4 }
	if _, err := run(broken, oneTable("t"), oneTable("t", statistics)); err != "" {
		t.Fatalf("statistics of an unloadable table = %q", err)
	}
	sequence := func(lastValue string) *analysis.Database {
		return &analysis.Database{Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Sequences: []*metadata.SequenceMetadata{{Name: "s", Start: "1", LastValue: lastValue}},
		}}}}
	}
	brokenSequence := fakeMetadataMigration(nil, map[string]error{"sequence:s": errors.New("bad")}, "")
	if _, err := run(brokenSequence, sequence("1"), sequence("42")); err != "" {
		t.Fatalf("last value of an unloadable sequence = %q", err)
	}
}

func TestMetadataMigrationKeepsAnAliasNamedLikeTheDatabase(t *testing.T) {
	var loaded []string
	m := metadataMigrator{
		load: func(_ context.Context, _ *metadata.DatabaseSchemaMetadata, database string) (*catalog.Catalog, []map[string]error, error) {
			loaded = append(loaded, database)
			return catalog.New(), nil, nil
		},
		migration: func(_, _ *catalog.Catalog) string {
			to := loaded[len(loaded)-1]
			return "CREATE VIEW `" + to + "`.`v` AS select `bbcatalog`.`id` AS `id` from `" + to + "`.`t` `bbcatalog`"
		},
	}
	snapshot := func(definition string) *analysis.Database {
		return &analysis.Database{Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Views: []*metadata.ViewMetadata{{Name: "v", Definition: definition}},
		}}}}
	}
	for _, tc := range []struct{ fromDefinition, database string }{
		{"select 1", "bbcatalog_1"},
		{"select 1 from `BBCATALOG_1`", "bbcatalog_2"},
	} {
		loaded = nil
		sql, err := m.metadataMigration(context.Background(), analysis.MetadataMigrationRequest{
			From: snapshot(tc.fromDefinition),
			To:   snapshot("select `bbcatalog`.`id` AS `id` from `t` `bbcatalog`"),
		})
		if want := "CREATE VIEW `v` AS select `bbcatalog`.`id` AS `id` from `t` `bbcatalog`"; sql != want || err != nil {
			t.Errorf("migration = %q, %v, want %q", sql, err, want)
		}
		if want := []string{tc.database, tc.database}; !reflect.DeepEqual(loaded, want) {
			t.Errorf("loaded under %q, want %q", loaded, want)
		}
	}
}

func TestStripDatabaseQualifier(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"ALTER TABLE `t` ADD COLUMN `b` int", "ALTER TABLE `t` ADD COLUMN `b` int"},
		{"CREATE VIEW `bbcatalog`.`v` AS select `bbcatalog`.`t`.`a` from `bbcatalog`.`t`", "CREATE VIEW `v` AS select `t`.`a` from `t`"},
		{"select '`bbcatalog`.`t`', \"`bbcatalog`.`u`\" from `bbcatalog`.`t`", "select '`bbcatalog`.`t`', \"`bbcatalog`.`u`\" from `t`"},
		{"select 'it''s \\' `bbcatalog`.`t`' from `bbcatalog`.`t`", "select 'it''s \\' `bbcatalog`.`t`' from `t`"},
		{"CREATE TABLE `bbcatalog`.`bbcatalog` (`bbcatalog` int)", "CREATE TABLE `bbcatalog` (`bbcatalog` int)"},
		{"BEGIN\n-- don't `bbcatalog`.`a`\n# it's `bbcatalog`.`b`\n/* it's `bbcatalog`.`c` */ SELECT 1 FROM `bbcatalog`.`t`; END", "BEGIN\n-- don't `bbcatalog`.`a`\n# it's `bbcatalog`.`b`\n/* it's `bbcatalog`.`c` */ SELECT 1 FROM `t`; END"},
		{"SELECT 1 /*!50000 FROM `bbcatalog`.`t` */", "SELECT 1 /*!50000 FROM `t` */"},
		{"SELECT 1--`bbcatalog`.`t`", "SELECT 1--`t`"},
		{"SELECT `bbcatalog`.x, `bbcatalog`.`t", "SELECT `bbcatalog`.x, `t"},
	} {
		if got := stripDatabaseQualifier(tc.in, "bbcatalog"); got != tc.want {
			t.Errorf("stripDatabaseQualifier(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

type fakeScriptCatalog struct {
	scripts *[]string
	results []catalogResult
	runErr  error
}

func (c fakeScriptCatalog) Run(script string) ([]catalogResult, error) {
	*c.scripts = append(*c.scripts, script)
	if len(*c.scripts) == 1 {
		return nil, nil
	}
	return c.results, c.runErr
}

func (fakeScriptCatalog) DatabaseMetadata(database string) *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{Name: database}
}

func TestMetadataExtractionWithAFakeCatalog(t *testing.T) {
	ctx := context.Background()
	var scripts []string
	extract := func(c fakeScriptCatalog, script string) (*metadata.DatabaseSchemaMetadata, string) {
		scripts = nil
		c.scripts = &scripts
		x := metadataExtractor{database: "tmp", newCatalog: func() scriptCatalog { return c }}
		meta, err := x.extractMetadata(ctx, script)
		if err != nil {
			return meta, err.Error()
		}
		return meta, ""
	}

	if meta, err := extract(fakeScriptCatalog{}, " \n\t"); err != "" || meta == nil || meta.Name != "" || scripts != nil {
		t.Fatalf("empty script = %v, %q, ran %q", meta, err, scripts)
	}
	meta, err := extract(fakeScriptCatalog{results: []catalogResult{{}}}, "CREATE TABLE t (id int);")
	if err != "" || meta.GetName() != "tmp" {
		t.Fatalf("script = %v, %q", meta, err)
	}
	if want := []string{"SET foreign_key_checks = 0;\nCREATE DATABASE IF NOT EXISTS `tmp`;\nUSE `tmp`;", "CREATE TABLE t (id int);"}; !reflect.DeepEqual(scripts, want) {
		t.Fatalf("scripts = %q, want %q", scripts, want)
	}
	if _, err := extract(fakeScriptCatalog{runErr: errors.New("syntax")}, "x"); err != "failed to parse schema DDL: syntax" {
		t.Fatalf("parse error = %q", err)
	}
	failed := []catalogResult{{}, {Index: 1, Error: errors.New("first")}, {Index: 2, Error: errors.New("second")}}
	if _, err := extract(fakeScriptCatalog{results: failed}, "x"); err != "failed to execute schema DDL: first" {
		t.Fatalf("statement error = %q", err)
	}
}
