package analysis

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/catalog"
)

func tidbSnapshot(db string, column *metadata.ColumnMetadata, views ...*metadata.ViewMetadata) *analysis.Database {
	return &analysis.Database{Name: db, ObjectCaseSensitive: true, Metadata: &metadata.DatabaseSchemaMetadata{
		Name: db,
		Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{column}}},
			Views:  views,
		}},
	}}
}

func tidbMigration(t *testing.T, from, to *analysis.Database) (string, error) {
	t.Helper()
	return Engine.MetadataMigration(context.Background(), analysis.MetadataMigrationRequest{From: from, To: to})
}

func TestEngineMetadataMigrationTiDBAcrossDatabaseNames(t *testing.T) {
	id := &metadata.ColumnMetadata{Name: "id", Type: "int"}
	view := func(db string) *metadata.ViewMetadata {
		return &metadata.ViewMetadata{Name: "v", Definition: "select `" + db + "`.`t`.`id` AS `id` from `" + db + "`.`t`"}
	}
	if sql, err := tidbMigration(t, tidbSnapshot("prod", id, view("prod")), tidbSnapshot("staging", id, view("staging"))); sql != "" || err != nil {
		t.Fatalf("same schema = %q, %v", sql, err)
	}
	sql, err := tidbMigration(t, tidbSnapshot("prod", id), tidbSnapshot("staging", id, view("staging")))
	if err != nil || strings.Contains(sql, "staging") || !strings.Contains(sql, "VIEW `v` (`id`) AS SELECT `t`.`id` AS `id` FROM `t`") {
		t.Fatalf("new view = %q, %v", sql, err)
	}
}

func TestEngineMetadataMigrationTiDBRefusesAChangedUnloadableObject(t *testing.T) {
	id := &metadata.ColumnMetadata{Name: "id", Type: "int"}
	unparsable := &metadata.ColumnMetadata{Name: "id", Type: "int", Default: "((("}
	if _, err := tidbMigration(t, tidbSnapshot("d", id), tidbSnapshot("d", unparsable)); err == nil || !strings.Contains(err.Error(), "table:t") {
		t.Fatalf("changed table error = %v", err)
	}
	if sql, err := tidbMigration(t, tidbSnapshot("d", unparsable), tidbSnapshot("d", unparsable)); sql != "" || err != nil {
		t.Fatalf("same table = %q, %v", sql, err)
	}
}

func TestEngineMetadataMigrationTiDBAutoRandom(t *testing.T) {
	snapshot := func(value string) *analysis.Database {
		return &analysis.Database{Name: "d", ObjectCaseSensitive: true, Metadata: &metadata.DatabaseSchemaMetadata{Name: "d", Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", Default: value}}}},
		}}}}
	}
	plain, random := snapshot(""), snapshot("AUTO_RANDOM(5)")
	for _, tc := range []struct {
		from, to *analysis.Database
		want     string
	}{
		{plain, random, "ALTER TABLE `t` MODIFY COLUMN `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */"},
		{random, plain, "ALTER TABLE `t` MODIFY COLUMN `id` bigint NOT NULL"},
	} {
		got, err := Engine.MetadataMigration(context.Background(), analysis.MetadataMigrationRequest{From: tc.from, To: tc.to})
		if err != nil || got != tc.want {
			t.Errorf("migration = %q, %v, want %q", got, err, tc.want)
		}
	}
}

func TestEngineExtractMetadataTiDB(t *testing.T) {
	ctx := context.Background()
	if meta, err := Engine.ExtractMetadata(ctx, "  \n"); err != nil || len(meta.GetSchemas()) != 0 {
		t.Fatalf("empty script = %v, %v", meta, err)
	}
	if _, err := Engine.ExtractMetadata(ctx, "CREATE TABLE ("); err == nil {
		t.Fatal("a syntax error is accepted")
	}
	meta, err := Engine.ExtractMetadata(ctx, "CREATE TABLE t (id INT PRIMARY KEY);\nCREATE VIEW v AS SELECT id FROM t;")
	if err != nil || meta.GetName() != "" || len(meta.GetSchemas()) != 1 || len(meta.GetSchemas()[0].GetViews()) != 1 {
		t.Fatalf("scratch database = %v, %v", meta, err)
	}
	if definition := meta.GetSchemas()[0].GetViews()[0].GetDefinition(); strings.Contains(definition, scratchDatabase) {
		t.Fatalf("scratch view definition = %q", definition)
	}
	meta, err = Engine.ExtractMetadata(ctx, "CREATE DATABASE app;\nUSE app;\nCREATE TABLE t (id INT PRIMARY KEY);\nCREATE VIEW v AS SELECT id FROM t;")
	if err != nil || meta.GetName() != "app" || len(meta.GetSchemas()) != 1 || len(meta.GetSchemas()[0].GetViews()) != 1 {
		t.Fatalf("selected database = %v, %v", meta, err)
	}
	if definition := meta.GetSchemas()[0].GetViews()[0].GetDefinition(); !strings.Contains(definition, "`app`.") {
		t.Fatalf("selected view definition = %q", definition)
	}
}

func TestEngineExtractMetadataTiDBKeepsTextNamedLikeTheScratchDatabase(t *testing.T) {
	for _, tc := range []struct{ view, want string }{
		{
			"SELECT _bytebase_schema_scratch.id, '`_bytebase_schema_scratch`.x' AS s FROM t AS _bytebase_schema_scratch",
			"SELECT `_bytebase_schema_scratch`.`id` AS `id`,_UTF8MB4'`_bytebase_schema_scratch`.x' AS `s` FROM `t` AS `_bytebase_schema_scratch`",
		},
		// The script never spells the name; the stored literal does.
		{"SELECT '`_byt\\ebase_schema_scratch`.x' AS s FROM t", "SELECT _UTF8MB4'`_bytebase_schema_scratch`.x' AS `s` FROM `t`"},
	} {
		meta, err := Engine.ExtractMetadata(context.Background(), "CREATE TABLE t (id INT PRIMARY KEY);\nCREATE VIEW v AS "+tc.view+";")
		if err != nil || meta.GetName() != "" || len(meta.GetSchemas()) != 1 || len(meta.GetSchemas()[0].GetViews()) != 1 {
			t.Fatalf("scratch database = %v, %v", meta, err)
		}
		if definition := meta.GetSchemas()[0].GetViews()[0].GetDefinition(); definition != tc.want {
			t.Errorf("view definition = %q, want %q", definition, tc.want)
		}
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
	current string
}

func (c fakeScriptCatalog) Run(script string) ([]catalogResult, error) {
	*c.scripts = append(*c.scripts, script)
	if len(*c.scripts) == 1 {
		return nil, nil
	}
	return c.results, c.runErr
}

func (c fakeScriptCatalog) CurrentDatabase() string { return c.current }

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
	meta, err := extract(fakeScriptCatalog{results: []catalogResult{{}}, current: "tmp"}, "CREATE TABLE t (id int);")
	if err != "" || meta == nil || meta.GetName() != "" {
		t.Fatalf("script = %v, %q", meta, err)
	}
	if want := []string{"SET foreign_key_checks = 0;\nCREATE DATABASE IF NOT EXISTS `tmp`;\nUSE `tmp`;", "CREATE TABLE t (id int);"}; !reflect.DeepEqual(scripts, want) {
		t.Fatalf("scripts = %q, want %q", scripts, want)
	}
	if meta, _ := extract(fakeScriptCatalog{current: "app"}, "USE app;"); meta.GetName() != "app" {
		t.Fatalf("export = %v", meta)
	}
	if _, err := extract(fakeScriptCatalog{runErr: errors.New("syntax")}, "x"); err != "failed to parse schema DDL: syntax" {
		t.Fatalf("parse error = %q", err)
	}
	failed := []catalogResult{{}, {Index: 1, Error: errors.New("first")}, {Index: 2, Error: errors.New("second")}}
	if _, err := extract(fakeScriptCatalog{results: failed}, "x"); err != "failed to execute schema DDL: first" {
		t.Fatalf("statement error = %q", err)
	}
}
