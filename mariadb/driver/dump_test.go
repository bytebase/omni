package driver

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	mariadbanalysis "github.com/bytebase/omni/mariadb/analysis"
	"github.com/bytebase/omni/mariadb/catalog"
	"github.com/bytebase/omni/mariadb/internal/testcontainer"
	metadatapb "github.com/bytebase/omni/metadata"
)

func TestDump(t *testing.T) {
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			m := readGolden(t, filepath.Join("testdata", "sync", role+".json"))
			before := proto.Clone(m)
			var b strings.Builder
			if err := (&Driver{}).Dump(context.Background(), &b, m); err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(before, m) {
				t.Errorf("Dump mutated its input metadata")
			}
			golden := filepath.Join("testdata", "dump", role+".sql")
			if *update {
				if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, []byte(b.String()), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(string(want), b.String()); diff != "" {
				t.Errorf("Dump on %s differs from %s (-want +got):\n%s", role, golden, diff)
			}
		})
	}
}

func TestDumpRestores(t *testing.T) {
	corpus, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			setup := string(corpus)
			if role == "default" {
				setup += "\n\nCREATE SEQUENCE seq_typed AS INT UNSIGNED START WITH 7 MAXVALUE 4000000000;"
			}
			source, restored, err := dumpAndRestore(t, role, "omni_dump_roundtrip", setup)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("restored database on %s differs from source (-source +restored):\n%s", role, diff)
			}
		})
	}
}

// TestDumpRestoresExactDefinitions pins definitions that read as valid once a
// part is lost, by what the restored database dumps rather than by comparing
// two syncs that would both lose it.
func TestDumpRestoresExactDefinitions(t *testing.T) {
	const setup = `CREATE TABLE gen (a INT, c VARCHAR(50) GENERATED ALWAYS AS (CONCAT('x;', a, '''')) STORED, d VARCHAR(50) GENERATED ALWAYS AS (REPLACE(a, '\\''', 'n\n')) VIRTUAL);

CREATE TABLE p_key (a INT) PARTITION BY LINEAR KEY ALGORITHM=1 (a) PARTITIONS 3;

CREATE TABLE p_subkey (a INT, b INT) PARTITION BY RANGE (a) SUBPARTITION BY KEY ALGORITHM=1 (b) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (10));

CREATE TABLE p_rows (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10) MAX_ROWS=5 MIN_ROWS=2 COMMENT='c', PARTITION p1 VALUES LESS THAN (20));

CREATE TABLE p_sub (a INT, b INT) PARTITION BY RANGE (a) SUBPARTITION BY HASH (b) (PARTITION p0 VALUES LESS THAN (10) (SUBPARTITION s0 MAX_ROWS=7, SUBPARTITION s1));`
	want := []string{
		"concat('x;',`a`,'\\'')",
		"replace(`a`,'\\\\\\'','n\\n')",
		"PARTITION BY LINEAR KEY ALGORITHM = 1 (`a`)",
		"SUBPARTITION BY KEY ALGORITHM = 1 (`b`)",
		"MAX_ROWS = 5 MIN_ROWS = 2",
		"SUBPARTITION `s0` MAX_ROWS = 7",
	}
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			setup, want := setup, want
			if role == "default" {
				setup += "\n\nCREATE TABLE vec (v VECTOR(3) NOT NULL, VECTOR INDEX i (v) M=8 DISTANCE=cosine COMMENT 'c');"
				want = append(slices.Clone(want), "VECTOR KEY `i` (`v`) COMMENT 'c' `M`=8 `DISTANCE`=cosine")
			}
			_, restored, err := dumpAndRestore(t, role, "omni_dump_exact", setup)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
			}
			var dump strings.Builder
			if err := (&Driver{}).Dump(context.Background(), &dump, restored); err != nil {
				t.Fatal(err)
			}
			for _, want := range want {
				if !strings.Contains(dump.String(), want) {
					t.Errorf("restored on %s, no %s in:\n%s", role, want, dump.String())
				}
			}
		})
	}
}

// TestDumpRestoresQuotedBodiesAndCharsets pins what information_schema reports
// differently from SHOW CREATE: escaped CHECK clauses and trigger bodies, a
// function's RETURNS character set, subpartition comments, and a view whose
// name holds a backtick.
func TestDumpRestoresQuotedBodiesAndCharsets(t *testing.T) {
	const setup = "CREATE TABLE t (\n" +
		"\tid INT PRIMARY KEY,\n" +
		"\tkind VARCHAR(10),\n" +
		"\tdoc LONGTEXT,\n" +
		"\tCONSTRAINT chk_quote CHECK (kind <> 'it''s'),\n" +
		"\tCONSTRAINT chk_backslash CHECK (kind <> 'a\\\\b'),\n" +
		"\tCONSTRAINT chk_call CHECK (JSON_VALID(doc))\n" +
		");\n\n" +
		"CREATE TABLE sp (id INT NOT NULL, d INT NOT NULL) PARTITION BY RANGE (d) SUBPARTITION BY KEY (id) (\n" +
		"\tPARTITION p0 VALUES LESS THAN (10) COMMENT 'pc0' (SUBPARTITION s0, SUBPARTITION s1 COMMENT 's1c'),\n" +
		"\tPARTITION p1 VALUES LESS THAN MAXVALUE (SUBPARTITION s2 COMMENT 's2c', SUBPARTITION s3)\n" +
		");\n\n" +
		"CREATE TRIGGER trg_quote BEFORE INSERT ON t FOR EACH ROW SET NEW.kind = CONCAT(NEW.kind, 'a\\\\b', 'it\\'s');\n\n" +
		"CREATE FUNCTION fn_latin() RETURNS VARCHAR(10) CHARSET latin1 DETERMINISTIC RETURN 'a';\n\n" +
		"CREATE FUNCTION fn_bin() RETURNS VARCHAR(10) CHARSET utf8mb4 COLLATE utf8mb4_bin DETERMINISTIC RETURN 'a';\n\n" +
		"CREATE VIEW `v ``q``` AS SELECT id FROM t;"
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			source, restored, err := dumpAndRestore(t, role, "omni_sync_quoted_roundtrip", setup)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
			}
			schema := source.Schemas[0]
			tables := map[string]*metadatapb.TableMetadata{}
			for _, tbl := range schema.Tables {
				tables[tbl.Name] = tbl
			}
			if v := schema.Views[0]; strings.Contains(v.Definition, "omni_sync_quoted_roundtrip") {
				t.Errorf("view %s keeps its database qualifier: %s", v.Name, v.Definition)
			}
			if body := tables["t"].Triggers[0].Body; body != `SET NEW.kind = CONCAT(NEW.kind, 'a\\b', 'it\'s')` {
				t.Errorf("trigger body = %q", body)
			}
			for _, check := range tables["t"].CheckConstraints {
				if check.Name == "chk_quote" && check.Expression != "`kind` <> 'it\\'s'" {
					t.Errorf("chk_quote = %q", check.Expression)
				}
			}
			for _, fn := range schema.Functions {
				if want := map[string]string{"fn_latin": "CHARSET latin1", "fn_bin": "COLLATE utf8mb4_bin"}[fn.Name]; !strings.Contains(fn.Definition, want) {
					t.Errorf("function %s lost its RETURNS %s: %s", fn.Name, want, fn.Definition)
				}
			}
			if p := tables["sp"].Partitions; p[0].Comment != "" || p[0].Subpartitions[0].Comment != "pc0" {
				t.Errorf("sp partitions = %+v", p)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("restored database on %s differs from source (-source +restored):\n%s", role, diff)
			}
		})
	}
}

func restoreDiff(source, restored *metadatapb.DatabaseSchemaMetadata) string {
	return cmp.Diff(source, restored, protocmp.Transform(),
		protocmp.IgnoreFields(&metadatapb.TableMetadata{}, "data_size", "index_size", "data_free", "row_count"),
	)
}

func dumpAndRestore(t *testing.T, role, dbName, setup string) (*metadatapb.DatabaseSchemaMetadata, *metadatapb.DatabaseSchemaMetadata, error) {
	t.Helper()
	ctx := context.Background()
	d := openTestDriver(t, role, dbName)
	execCorpus(t, d.db, setup)

	source, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var dumpBuf strings.Builder
	if err := d.Dump(ctx, &dumpBuf, source); err != nil {
		t.Fatal(err)
	}

	for _, stmt := range []string{
		"DROP DATABASE " + quoteBacktick(dbName),
		"CREATE DATABASE " + quoteBacktick(dbName),
		"USE " + quoteBacktick(dbName),
	} {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	for _, stmt := range splitLikeMySQLClient(dumpBuf.String()) {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			return source, nil, err
		}
	}

	restored, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return source, restored, nil
}

func splitLikeMySQLClient(script string) []string {
	const directive = "DELIMITER "
	var stmts []string
	var cur strings.Builder
	flush := func() {
		if stmt := strings.TrimSpace(cur.String()); stmt != "" {
			stmts = append(stmts, stmt)
		}
		cur.Reset()
	}
	delimiter := ";"
	var quote byte
	for i := 0; i < len(script); {
		c := script[i]
		if quote != 0 {
			cur.WriteByte(c)
			switch {
			case c == '\\' && quote != '`' && i+1 < len(script):
				cur.WriteByte(script[i+1])
				i += 2
				continue
			case c == quote:
				quote = 0
			}
			i++
			continue
		}
		lineEnd := strings.IndexByte(script[i:], '\n')
		if lineEnd < 0 {
			lineEnd = len(script) - i
		}
		switch {
		case strings.TrimSpace(cur.String()) == "" && len(script)-i >= len(directive) && strings.EqualFold(script[i:i+len(directive)], directive):
			delimiter = strings.TrimSpace(script[i+len(directive) : i+lineEnd])
			cur.Reset()
			i += lineEnd
		case strings.HasPrefix(script[i:], delimiter):
			flush()
			i += len(delimiter)
		case c == '#' || strings.HasPrefix(script[i:], "--") && (i+2 == len(script) || script[i+2] <= ' '):
			i += lineEnd
		case strings.HasPrefix(script[i:], "/*") && !strings.HasPrefix(script[i:], "/*!"):
			end := strings.Index(script[i+2:], "*/")
			if end < 0 {
				i = len(script)
			} else {
				i += end + 4
			}
		default:
			if c == '\'' || c == '"' || c == '`' {
				quote = c
			}
			cur.WriteByte(c)
			i++
		}
	}
	flush()
	return stmts
}

// triggerOrders lists each table's triggers in synced order as "name timing event".
func triggerOrders(meta *metadatapb.DatabaseSchemaMetadata) []string {
	var out []string
	for _, tbl := range meta.Schemas[0].Tables {
		for _, tr := range tbl.Triggers {
			out = append(out, tbl.Name+"."+tr.Name+" "+tr.Timing+" "+tr.Event)
		}
	}
	return out
}

const triggerOrderDB = "omni_trigger_order"

const triggerOrderTables = "CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT);\n\n" +
	"CREATE TABLE u (id INT PRIMARY KEY);\n\n"

// Each state names its triggers in creation order; FOLLOWS/PRECEDES puts the
// action order out of both name and creation order.
var triggerOrderFrom = triggerOrderTables +
	"CREATE TRIGGER tr_a BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1;\n\n" +
	"CREATE TRIGGER tr_c BEFORE INSERT ON t FOR EACH ROW PRECEDES tr_a SET NEW.a = 3;\n\n" +
	"CREATE TRIGGER tr_b BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr_c SET NEW.a = 2;\n\n" +
	"CREATE TRIGGER tr_d BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 4;\n\n" +
	"CREATE TRIGGER up_y AFTER UPDATE ON t FOR EACH ROW SET @y = 1;\n\n" +
	"CREATE TRIGGER up_x AFTER UPDATE ON t FOR EACH ROW PRECEDES up_y SET @x = 1;\n\n" +
	"CREATE TRIGGER del_one BEFORE DELETE ON u FOR EACH ROW SET @d = 1;"

var triggerOrderTargets = map[string]string{
	"reversed": triggerOrderTables +
		"CREATE TRIGGER tr_d BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 4;\n\n" +
		"CREATE TRIGGER tr_a BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1;\n\n" +
		"CREATE TRIGGER tr_b BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 2;\n\n" +
		"CREATE TRIGGER tr_c BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 3;\n\n" +
		"CREATE TRIGGER up_y AFTER UPDATE ON t FOR EACH ROW SET @y = 1;\n\n" +
		"CREATE TRIGGER up_x AFTER UPDATE ON t FOR EACH ROW SET @x = 1;\n\n" +
		"CREATE TRIGGER del_one BEFORE DELETE ON u FOR EACH ROW SET @d = 1;",
	"added-changed-dropped": triggerOrderTables +
		"CREATE TRIGGER new_first BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 0;\n\n" +
		"CREATE TRIGGER tr_c BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 3;\n\n" +
		"CREATE TRIGGER new_mid BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 5;\n\n" +
		"CREATE TRIGGER tr_b BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 22;\n\n" +
		"CREATE TRIGGER tr_d BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 4;\n\n" +
		"CREATE TRIGGER zz_tail BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 6;\n\n" +
		"CREATE TRIGGER aa_tail BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 7;\n\n" +
		"CREATE TRIGGER up_x AFTER UPDATE ON t FOR EACH ROW SET @x = 1;\n\n" +
		"CREATE TRIGGER new_up AFTER UPDATE ON t FOR EACH ROW SET @z = 1;\n\n" +
		"CREATE TRIGGER del_two BEFORE DELETE ON u FOR EACH ROW SET @e = 1;\n\n" +
		"CREATE TRIGGER del_one BEFORE DELETE ON u FOR EACH ROW SET @d = 1;",
}

// resetTriggerOrder recreates the test database from script and syncs it.
func resetTriggerOrder(t *testing.T, d *Driver, script string) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	ctx := context.Background()
	for _, stmt := range []string{"DROP DATABASE " + triggerOrderDB, "CREATE DATABASE " + triggerOrderDB, "USE " + triggerOrderDB} {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	execCorpus(t, d.db, script)
	meta, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return meta
}

func TestTriggerOrderRoundTrip(t *testing.T) {
	for _, role := range []string{testcontainer.MariaDB1011, "default"} {
		t.Run(role, func(t *testing.T) {
			ctx := context.Background()
			source, restored, err := dumpAndRestore(t, role, triggerOrderDB, triggerOrderFrom)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
			}
			want := []string{
				"t.tr_c BEFORE INSERT", "t.tr_b BEFORE INSERT", "t.tr_a BEFORE INSERT", "t.tr_d BEFORE INSERT",
				"t.up_x AFTER UPDATE", "t.up_y AFTER UPDATE", "u.del_one BEFORE DELETE",
			}
			if got := triggerOrders(source); !slices.Equal(got, want) {
				t.Errorf("synced trigger order = %q, want %q", got, want)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("restored database on %s differs from source (-source +restored):\n%s", role, diff)
			}

			d := &Driver{db: testcontainer.OpenWith(t, testcontainer.Options{Role: role, Database: triggerOrderDB, MultiStatements: true}), databaseName: triggerOrderDB}
			for _, name := range slices.Sorted(maps.Keys(triggerOrderTargets)) {
				target := resetTriggerOrder(t, d, triggerOrderTargets[name])
				current := resetTriggerOrder(t, d, triggerOrderFrom)
				fromCat, toCat := catalog.New(), catalog.New()
				if _, err := fromCat.LoadMetadataInto(ctx, current, triggerOrderDB); err != nil {
					t.Fatal(err)
				}
				if _, err := toCat.LoadMetadataInto(ctx, target, triggerOrderDB); err != nil {
					t.Fatal(err)
				}
				plan := catalog.GenerateMigration(fromCat, toCat, catalog.Diff(fromCat, toCat))
				if _, err := d.Execute(ctx, plan.SQL(), driver.ExecuteOptions{Transaction: driver.AutoCommit}); err != nil {
					t.Fatalf("%s: applying the migration: %v\n%s", name, err, plan.SQL())
				}
				migrated, err := d.SyncDatabase(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if diff := restoreDiff(target, migrated); diff != "" {
					t.Errorf("%s: migrated database differs from target (-target +migrated):\n%s\nplan:\n%s", name, diff, plan.SQL())
				}
			}
		})
	}
}

func TestSystemVersioningAndPeriodsRoundTrip(t *testing.T) {
	const dbName = "omni_versioning_roundtrip"
	const from = "CREATE TABLE sv (id INT PRIMARY KEY, a INT, b INT);\n\n" +
		"CREATE TABLE stay (id INT NOT NULL, ds DATE NOT NULL, de DATE NOT NULL, v INT, CONSTRAINT own CHECK (ds < de));\n\n" +
		"CREATE TABLE hist (id INT) WITH SYSTEM VERSIONING;\n\n" +
		"CREATE TABLE lim (id INT NOT NULL) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME LIMIT 10;"
	const to = "CREATE TABLE sv (id INT, a INT INVISIBLE WITHOUT SYSTEM VERSIONING, b INT,\n" +
		"\trs TIMESTAMP(6) GENERATED ALWAYS AS ROW START, re TIMESTAMP(6) GENERATED ALWAYS AS ROW END,\n" +
		"\tPERIOD FOR SYSTEM_TIME (rs, re), PRIMARY KEY (id)) WITH SYSTEM VERSIONING;\n\n" +
		"CREATE TABLE stay (id INT, ds DATE, de DATE, v INT, CONSTRAINT own CHECK (ds < de), PERIOD FOR app (ds, de),\n" +
		"\tPRIMARY KEY (id, app WITHOUT OVERLAPS), UNIQUE KEY uk (v, app WITHOUT OVERLAPS), UNIQUE KEY plain (v, de, ds));\n\n" +
		"CREATE TABLE hist (id INT) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS '2024-01-01 00:00:00' PARTITIONS 3;\n\n" +
		"CREATE TABLE lim (id INT NOT NULL) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME LIMIT 100\n" +
		"\tSUBPARTITION BY KEY (id) SUBPARTITIONS 2 (PARTITION ph HISTORY, PARTITION pc CURRENT);"
	for _, role := range []string{testcontainer.MariaDB1011, "default"} {
		t.Run(role, func(t *testing.T) {
			ctx := context.Background()
			source, restored, err := dumpAndRestore(t, role, dbName, to)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
			}
			tables := map[string]*metadatapb.TableMetadata{}
			for _, tbl := range source.Schemas[0].Tables {
				tables[tbl.Name] = tbl
			}
			if a := tables["sv"].Columns[1]; !a.WithoutSystemVersioning || !a.IsInvisible {
				t.Errorf("sv.a = %v", a)
			}
			stay := tables["stay"]
			if p := stay.ApplicationPeriod; p.GetName() != "app" || p.GetStartColumn() != "ds" || p.GetEndColumn() != "de" {
				t.Errorf("stay period = %v", p)
			}
			if len(stay.CheckConstraints) != 1 || stay.CheckConstraints[0].Name != "own" {
				t.Errorf("stay checks = %v", stay.CheckConstraints)
			}
			for _, idx := range stay.Indexes {
				if want := idx.Name != "plain"; idx.WithoutOverlaps != want || len(idx.Expressions) != 3 {
					t.Errorf("stay key %s = %v", idx.Name, idx)
				}
			}
			for name, want := range map[string]string{
				"hist": "INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00' p0 HISTORY p1 HISTORY pn CURRENT",
				"lim":  "LIMIT 100 ph HISTORY pc CURRENT",
			} {
				parts := tables[name].Partitions
				got := parts[0].Expression
				for _, p := range parts {
					if p.Type != metadatapb.TablePartitionMetadata_SYSTEM_TIME {
						t.Errorf("%s partition %s type = %v", name, p.Name, p.Type)
					}
					got += " " + p.Name + " " + p.Value
				}
				if got != want {
					t.Errorf("%s partitions = %q, want %q", name, got, want)
				}
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("restored database on %s differs from source (-source +restored):\n%s", role, diff)
			}

			sdl, err := catalog.DatabaseDefinition(source, catalog.DefinitionOptions{SDLFormat: true})
			if err != nil {
				t.Fatal(err)
			}
			fromSDL := catalog.New()
			if _, err := fromSDL.Exec("CREATE DATABASE "+dbName+"; USE "+dbName+";\n"+sdl, nil); err != nil {
				t.Fatal(err)
			}
			synced := catalog.New()
			if _, err := synced.LoadMetadataInto(ctx, source, dbName); err != nil {
				t.Fatal(err)
			}
			if plan := catalog.GenerateMigration(synced, fromSDL, catalog.Diff(synced, fromSDL)).SQL(); plan != "" {
				t.Errorf("the synced schema differs from its SDL:\n%s", plan)
			}

			d := openTestDriver(t, role, dbName)
			execCorpus(t, d.db, from)
			current, err := d.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			fromCat, toCat := catalog.New(), catalog.New()
			if _, err := fromCat.LoadMetadataInto(ctx, current, dbName); err != nil {
				t.Fatal(err)
			}
			if _, err := toCat.LoadMetadataInto(ctx, source, dbName); err != nil {
				t.Fatal(err)
			}
			plan := catalog.GenerateMigration(fromCat, toCat, catalog.Diff(fromCat, toCat))
			if _, err := d.Execute(ctx, plan.SQL(), driver.ExecuteOptions{Transaction: driver.AutoCommit}); err != nil {
				t.Fatalf("applying the migration: %v\n%s", err, plan.SQL())
			}
			migrated, err := d.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if diff := restoreDiff(source, migrated); diff != "" {
				t.Errorf("migrated database differs from target (-target +migrated):\n%s\nplan:\n%s", diff, plan.SQL())
			}
		})
	}
}

func TestPackagesRoundTrip(t *testing.T) {
	const oracle = "SET sql_mode = ORACLE;\n\n" +
		"CREATE PACKAGE pkg AS\n  FUNCTION f1(a INT) RETURN INT;\n  PROCEDURE p1;\nEND;\n\n" +
		"CREATE PACKAGE BODY pkg AS\n  cnt INT := 0;\n  FUNCTION f1(a INT) RETURN INT AS BEGIN RETURN a + cnt; END;\n" +
		"  PROCEDURE p1 AS BEGIN cnt := cnt + 1; END;\nEND;\n\n" +
		"CREATE PACKAGE spec_only AS\n  FUNCTION g RETURN INT;\nEND;\n\n" +
		"CREATE PACKAGE esc AS\n  FUNCTION s RETURN VARCHAR2;\nEND;\n\n" +
		"SET sql_mode = 'ORACLE,NO_BACKSLASH_ESCAPES';\n\n" +
		"CREATE PACKAGE BODY esc AS\n  FUNCTION s RETURN VARCHAR2 AS BEGIN RETURN 'a\\b'; END;\nEND;\n\n" +
		"SET sql_mode = DEFAULT;"
	const native = "\n\nCREATE PACKAGE native COMMENT 'kept' SQL SECURITY INVOKER\n  FUNCTION f(a INT) RETURNS INT;\nEND;\n\n" +
		"CREATE PACKAGE BODY native\n  DECLARE n INT DEFAULT 1;\n  FUNCTION f(a INT) RETURNS INT BEGIN RETURN a + n; END;\nEND;\n\n" +
		"CREATE VIEW v_native AS SELECT native.f(1) AS x;"
	for _, role := range []string{testcontainer.MariaDB1011, testcontainer.MariaDB114, "default"} {
		t.Run(role, func(t *testing.T) {
			setup, want := oracle, []string{"esc ORACLE body", "pkg ORACLE body", "spec_only ORACLE"}
			// 10.11 reads a package only under sql_mode ORACLE.
			if role != testcontainer.MariaDB1011 {
				setup += native
				want = slices.Insert(want, 1, "native body")
			}
			source, restored, err := dumpAndRestore(t, role, "omni_packages_roundtrip", setup)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
			}
			var got []string
			for _, pkg := range source.Schemas[0].Packages {
				desc := pkg.Name
				if strings.Contains(pkg.SqlMode, "ORACLE") {
					desc += " ORACLE"
				}
				if pkg.Body != nil {
					desc += " body"
				}
				got = append(got, desc)
				if pkg.Name == "esc" && (strings.Contains(pkg.SqlMode, "NO_BACKSLASH_ESCAPES") || !strings.Contains(pkg.GetBody().GetSqlMode(), "NO_BACKSLASH_ESCAPES")) {
					t.Errorf("esc sql_mode = %q, body's %q", pkg.SqlMode, pkg.GetBody().GetSqlMode())
				}
				body := pkg.GetBody().GetDefinition()
				if strings.Contains(pkg.Definition+body, "DEFINER=") || !strings.HasPrefix(pkg.Definition, "CREATE PACKAGE ") ||
					(pkg.Body != nil && !strings.HasPrefix(body, "CREATE PACKAGE BODY ")) {
					t.Errorf("package %s = %q, body %q", pkg.Name, pkg.Definition, body)
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("synced packages = %q, want %q", got, want)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("restored database on %s differs from source (-source +restored):\n%s", role, diff)
			}
		})
	}
}

// TestPackagesMigrate migrates a database to packages and to routines of sql_mode ORACLE, by
// their synced snapshots and declaratively by their SDL, and holds the synced schema to plan
// nothing against its own SDL.
func TestPackagesMigrate(t *testing.T) {
	const dbName = "omni_packages_migrate"
	const from = "SET sql_mode = ORACLE;\n\n" +
		"CREATE FUNCTION fo(a INT) RETURN INT AS BEGIN RETURN a; END;\n\n" +
		"CREATE PACKAGE pkg AS\n  FUNCTION f1(a INT) RETURN INT;\nEND;\n\n" +
		"CREATE PACKAGE BODY pkg AS\n  FUNCTION f1(a INT) RETURN INT AS BEGIN RETURN a; END;\nEND;\n\n" +
		"CREATE PACKAGE gone AS\n  PROCEDURE p;\nEND;\n\n" +
		"SET sql_mode = DEFAULT;\n\n" +
		"CREATE PACKAGE native FUNCTION f(a INT) RETURNS INT;\nEND;"
	const to = "SET sql_mode = ORACLE;\n\n" +
		"CREATE FUNCTION fo(a INT) RETURN INT AS BEGIN RETURN a + 1; END;\n\n" +
		"CREATE PROCEDURE po(a INT) AS n INT := a; BEGIN n := n + 1; END;\n\n" +
		"CREATE PACKAGE pkg AS\n  FUNCTION f1(a INT) RETURN INT;\n  PROCEDURE p1;\nEND;\n\n" +
		"CREATE PACKAGE BODY pkg AS\n  cnt INT := 0;\n  FUNCTION f1(a INT) RETURN INT AS BEGIN RETURN a + cnt; END;\n" +
		"  PROCEDURE p1 AS BEGIN cnt := cnt + 1; END;\nEND;\n\n" +
		"SET sql_mode = DEFAULT;\n\n" +
		"CREATE PACKAGE native COMMENT 'kept' SQL SECURITY INVOKER\n  FUNCTION f(a INT) RETURNS INT;\nEND;\n\n" +
		"CREATE PACKAGE BODY native\n  DECLARE n INT DEFAULT 1;\n  FUNCTION f(a INT) RETURNS INT BEGIN RETURN a + n; END;\nEND;\n\n" +
		"CREATE VIEW v_native AS SELECT native.f(1) AS x;"
	role := testcontainer.MariaDB114
	ctx := context.Background()
	sync := func(script string) (*Driver, *metadatapb.DatabaseSchemaMetadata) {
		t.Helper()
		d := openTestDriver(t, role, dbName)
		execCorpus(t, d.db, script)
		meta, err := d.SyncDatabase(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return d, meta
	}
	sdl := func(meta *metadatapb.DatabaseSchemaMetadata) *catalog.Catalog {
		t.Helper()
		text, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{SDLFormat: true})
		if err != nil {
			t.Fatal(err)
		}
		c, err := catalog.LoadSDL("CREATE DATABASE " + dbName + " COLLATE " + meta.Collation + ";\nUSE " + dbName + ";\n" + text)
		if err != nil {
			t.Fatalf("loading the SDL: %v\n%s", err, text)
		}
		return c
	}
	synced := func(meta *metadatapb.DatabaseSchemaMetadata) *catalog.Catalog {
		t.Helper()
		c := catalog.New()
		report, err := c.LoadMetadataInto(ctx, meta, dbName)
		if err != nil || len(report.Missing)+len(report.Degraded) > 0 {
			t.Fatalf("loading the snapshot: %v %v %v", err, report.Missing, report.Degraded)
		}
		return c
	}
	plan := func(from, to *catalog.Catalog) string {
		return catalog.GenerateMigration(from, to, catalog.Diff(from, to)).SQL()
	}

	_, target := sync(to)
	var got []string
	for _, pkg := range target.Schemas[0].Packages {
		got = append(got, pkg.Name)
	}
	if want := []string{"native", "pkg"}; !slices.Equal(got, want) {
		t.Fatalf("synced packages = %q, want %q", got, want)
	}
	if p := plan(synced(target), sdl(target)); p != "" {
		t.Errorf("the synced schema plans against its SDL:\n%s", p)
	}
	for _, declarative := range []bool{false, true} {
		d, current := sync(from)
		migration := plan(synced(current), synced(target))
		if declarative {
			migration = plan(sdl(current), sdl(target))
		}
		if _, err := d.Execute(ctx, migration, driver.ExecuteOptions{Transaction: driver.AutoCommit}); err != nil {
			t.Fatalf("declarative %v: applying the migration: %v\n%s", declarative, err, migration)
		}
		migrated, err := d.SyncDatabase(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if diff := restoreDiff(target, migrated); diff != "" {
			t.Errorf("declarative %v: migrated database differs from target (-target +migrated):\n%s\nplan:\n%s", declarative, diff, migration)
		}
	}
}

func TestSystemTimeAutoPartitions(t *testing.T) {
	const dbName = "omni_auto_partitions"
	const declared = "CREATE TABLE grown (id INT) WITH SYSTEM VERSIONING\n" +
		"\tPARTITION BY SYSTEM_TIME INTERVAL 1 DAY STARTS '2026-11-01 00:00:00' AUTO PARTITIONS 3;\n\n" +
		"CREATE TABLE listed (id INT) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME INTERVAL 1 DAY\n" +
		"\tSTARTS '2026-11-01 00:00:00' AUTO (PARTITION h0 HISTORY, PARTITION cur CURRENT COMMENT 'now');\n\n" +
		"CREATE TABLE lim (id INT) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME LIMIT 1000 AUTO;\n\n" +
		"CREATE TABLE fresh (id INT) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME INTERVAL 1 HOUR AUTO;"
	// The session clock is past STARTS, so the UPDATE makes the server add a
	// HISTORY partition for each day since.
	const setup = declared + "\n\nINSERT INTO grown VALUES (1);\n\nUPDATE grown SET id = 2;\n\n" +
		"INSERT INTO listed VALUES (1);\n\nUPDATE listed SET id = 2;"
	for _, role := range []string{testcontainer.MariaDB1011, testcontainer.MariaDB114, "default"} {
		t.Run(role, func(t *testing.T) {
			ctx := context.Background()
			source, restored, err := dumpAndRestore(t, role, dbName, setup)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("restored database on %s differs from source (-source +restored):\n%s", role, diff)
			}
			for _, tbl := range source.Schemas[0].Tables {
				if n := map[string]int{"grown": 3, "listed": 2}[tbl.Name]; len(tbl.Partitions) <= n {
					t.Errorf("%s has %d partitions, want the ones the server added", tbl.Name, len(tbl.Partitions))
				}
			}

			synced := catalog.New()
			if _, err := synced.LoadMetadataInto(ctx, source, dbName); err != nil {
				t.Fatal(err)
			}
			plan := func(sdl string) string {
				t.Helper()
				to, err := catalog.LoadSDL("CREATE DATABASE " + dbName + " COLLATE " + source.Collation + ";\nUSE " + dbName + ";\n" + sdl)
				if err != nil {
					t.Fatal(err)
				}
				return catalog.GenerateMigration(synced, to, catalog.Diff(synced, to)).SQL()
			}
			if got := plan(declared); got != "" {
				t.Errorf("the declared tables plan against the synced ones:\n%s", got)
			}
			changed := strings.Replace(declared, "LIMIT 1000", "LIMIT 500", 1)
			migration := plan(changed)
			if !strings.Contains(migration, "LIMIT 500") {
				t.Fatalf("a changed LIMIT plans:\n%s", migration)
			}
			d := openTestDriver(t, role, dbName)
			execCorpus(t, d.db, setup)
			if _, err := d.Execute(ctx, migration, driver.ExecuteOptions{Transaction: driver.AutoCommit}); err != nil {
				t.Fatalf("applying the migration: %v\n%s", err, migration)
			}
			migrated, err := d.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			synced = catalog.New()
			if _, err := synced.LoadMetadataInto(ctx, migrated, dbName); err != nil {
				t.Fatal(err)
			}
			if got := plan(changed); got != "" {
				t.Errorf("the migrated database still plans:\n%s", got)
			}
		})
	}
}

// TestTriggerOrderSDL rolls each target out declaratively: the SDL dump of the current schema
// against the target's SDL files, concatenated in path order, diffed by the catalog. An unchanged
// schema plans nothing, and the plan leaves the server's triggers in the target's order.
func TestTriggerOrderSDL(t *testing.T) {
	for _, role := range []string{testcontainer.MariaDB1011, "default"} {
		t.Run(role, func(t *testing.T) {
			ctx := context.Background()
			d := &Driver{db: testcontainer.OpenWith(t, testcontainer.Options{Role: role, MultiStatements: true}), databaseName: triggerOrderDB}
			if _, err := d.db.ExecContext(ctx, "CREATE DATABASE IF NOT EXISTS "+triggerOrderDB); err != nil {
				t.Fatal(err)
			}
			dump := func(meta *metadatapb.DatabaseSchemaMetadata) string {
				t.Helper()
				text, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{SDLFormat: true})
				if err != nil {
					t.Fatal(err)
				}
				return text
			}
			migrate := func(source, target string) string {
				t.Helper()
				load := func(sdl string) *catalog.Catalog {
					c, err := catalog.LoadSDL("CREATE DATABASE " + triggerOrderDB + ";\nUSE " + triggerOrderDB + ";\n" + sdl)
					if err != nil {
						t.Fatal(err)
					}
					return c
				}
				from, to := load(source), load(target)
				return catalog.GenerateMigration(from, to, catalog.Diff(from, to)).SQL()
			}
			for _, name := range slices.Sorted(maps.Keys(triggerOrderTargets)) {
				target := resetTriggerOrder(t, d, triggerOrderTargets[name])
				targetSDL := dump(target)
				current := resetTriggerOrder(t, d, triggerOrderFrom)
				if plan := migrate(dump(current), dump(current)); plan != "" {
					t.Errorf("%s: unchanged schema planned:\n%s", name, plan)
				}
				plan := migrate(dump(current), targetSDL)
				if _, err := d.Execute(ctx, plan, driver.ExecuteOptions{Transaction: driver.AutoCommit}); err != nil {
					t.Fatalf("%s: applying the migration: %v\n%s", name, err, plan)
				}
				migrated, err := d.SyncDatabase(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if diff := restoreDiff(target, migrated); diff != "" {
					t.Errorf("%s: migrated database differs from target (-target +migrated):\n%s\nplan:\n%s", name, diff, plan)
				}
				if again := migrate(dump(migrated), targetSDL); again != "" {
					t.Errorf("%s: migrated database still plans:\n%s", name, again)
				}
			}
		})
	}
}

const oracleProgramsTables = "CREATE TABLE t (id INT PRIMARY KEY, a INT);\n\n" +
	"CREATE TABLE t2 (id INT);\n\n"

// Each statement sets the sql_mode it is created under: the pool keeps a session's mode.
const oracleProgramsFrom = oracleProgramsTables +
	"SET sql_mode = ORACLE; CREATE FUNCTION fo(a INT) RETURN INT AS BEGIN RETURN a; END;\n\n" +
	"SET sql_mode = ORACLE; CREATE TRIGGER tr_ora BEFORE INSERT ON t FOR EACH ROW DECLARE n INT := 1; BEGIN INSERT INTO \"t2\"(\"id\") VALUES (:NEW.\"id\" + n); END;\n\n" +
	"SET sql_mode = DEFAULT; CREATE TRIGGER tr_plain BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr_ora SET NEW.a = 1;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE TRIGGER tr_mode BEFORE UPDATE ON t FOR EACH ROW SET NEW.a = 2;\n\n" +
	"SET sql_mode = ORACLE; CREATE EVENT ev_ora ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' DISABLE DO BEGIN DELETE FROM \"t\" WHERE \"id\" < 0; END;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE EVENT ev_gone ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' DISABLE DO DELETE FROM \"t2\";\n\n" +
	"SET sql_mode = DEFAULT"

const oracleProgramsTo = oracleProgramsTables +
	"SET sql_mode = ORACLE; CREATE FUNCTION fo(a INT) RETURN INT AS BEGIN RETURN a + 1; END;\n\n" +
	"SET sql_mode = ORACLE; CREATE TRIGGER tr_ora BEFORE INSERT ON t FOR EACH ROW DECLARE n INT := 2; BEGIN INSERT INTO \"t2\"(\"id\") VALUES (:NEW.\"id\" + n); END;\n\n" +
	"SET sql_mode = DEFAULT; CREATE TRIGGER tr_plain BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr_ora SET NEW.a = 1;\n\n" +
	"SET sql_mode = DEFAULT; CREATE TRIGGER tr_mode BEFORE UPDATE ON t FOR EACH ROW SET NEW.a = 2;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE TRIGGER tr_new AFTER DELETE ON t FOR EACH ROW DELETE FROM \"t2\" WHERE \"id\" = OLD.\"id\";\n\n" +
	"SET sql_mode = ORACLE; CREATE EVENT ev_ora ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' DISABLE DO BEGIN DELETE FROM \"t\" WHERE \"id\" < 1; END;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE EVENT ev_new ON SCHEDULE EVERY 1 HOUR STARTS '2030-01-01 00:00:00' DISABLE DO DELETE FROM \"t\";\n\n" +
	"SET sql_mode = DEFAULT"

// TestOracleModeTriggersAndEventsMigrate migrates a database whose triggers and events are
// written under sql_mode ORACLE or ANSI_QUOTES, by their synced snapshots and declaratively by
// their SDL, holds the synced schema to plan nothing against its own SDL, and restores it from
// its dump.
func TestOracleModeTriggersAndEventsMigrate(t *testing.T) {
	const dbName = "omni_oracle_programs"
	role := testcontainer.MariaDB114
	ctx := context.Background()
	d := openTestDriver(t, role, dbName)
	reset := func(script string) *metadatapb.DatabaseSchemaMetadata {
		t.Helper()
		for _, stmt := range []string{"SET sql_mode = DEFAULT", "DROP DATABASE " + dbName, "CREATE DATABASE " + dbName, "USE " + dbName} {
			if _, err := d.db.ExecContext(ctx, stmt); err != nil {
				t.Fatal(err)
			}
		}
		execCorpus(t, d.db, script)
		meta, err := d.SyncDatabase(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return meta
	}
	sdl := func(meta *metadatapb.DatabaseSchemaMetadata) *catalog.Catalog {
		t.Helper()
		text, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{SDLFormat: true})
		if err != nil {
			t.Fatal(err)
		}
		c, err := catalog.LoadSDL("CREATE DATABASE " + dbName + " COLLATE " + meta.Collation + ";\nUSE " + dbName + ";\n" + text)
		if err != nil {
			t.Fatalf("loading the SDL: %v\n%s", err, text)
		}
		return c
	}
	fromSnapshots := func(current, target *metadatapb.DatabaseSchemaMetadata) string {
		t.Helper()
		plan, err := mariadbanalysis.Engine.MetadataMigration(ctx, analysis.MetadataMigrationRequest{
			From: &analysis.Database{Name: dbName, Metadata: current},
			To:   &analysis.Database{Name: dbName, Metadata: target},
		})
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	declarative := func(current, target *metadatapb.DatabaseSchemaMetadata) string {
		from, to := sdl(current), sdl(target)
		return catalog.GenerateMigration(from, to, catalog.Diff(from, to)).SQL()
	}

	target := reset(oracleProgramsTo)
	if plan := declarative(target, target); plan != "" {
		t.Errorf("the synced schema plans against its SDL:\n%s", plan)
	}
	for _, name := range []string{"snapshots", "sdl"} {
		current := reset(oracleProgramsFrom)
		plan := fromSnapshots(current, target)
		if name == "sdl" {
			plan = declarative(current, target)
		}
		if _, err := d.Execute(ctx, plan, driver.ExecuteOptions{Transaction: driver.AutoCommit}); err != nil {
			t.Fatalf("%s: applying the migration: %v\n%s", name, err, plan)
		}
		migrated, err := d.SyncDatabase(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if diff := restoreDiff(target, migrated); diff != "" {
			t.Errorf("%s: migrated database differs from target (-target +migrated):\n%s\nplan:\n%s", name, diff, plan)
		}
	}

	source := reset(oracleProgramsFrom)
	var dump strings.Builder
	if err := d.Dump(ctx, &dump, source); err != nil {
		t.Fatal(err)
	}
	reset("")
	for _, stmt := range append(splitLikeMySQLClient(dump.String()), "SET sql_mode = DEFAULT") {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("restoring the dump: %s: %v", stmt, err)
		}
	}
	restored, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored database differs from source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresUnderSessionSQLMode applies a dump in a session whose
// sql_mode reads '"' as an identifier and a backslash as a character, and
// which a function's own session would otherwise replace for the view after it.
func TestDumpRestoresUnderSessionSQLMode(t *testing.T) {
	for _, role := range []string{testcontainer.MariaDB114, "default"} {
		t.Run(role, func(t *testing.T) {
			ctx := context.Background()
			const dbName = "omni_dump_session_sql_mode"
			d := openTestDriver(t, role, dbName)
			execCorpus(t, d.db, sessionSQLModeSetup)
			source, err := d.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var dump strings.Builder
			if err := d.Dump(ctx, &dump, source); err != nil {
				t.Fatal(err)
			}
			mode := setSessionSQLMode(t, d.db, ansiSessionSQLMode)
			for _, stmt := range append([]string{"DROP DATABASE " + dbName, "CREATE DATABASE " + dbName, "USE " + dbName}, splitLikeMySQLClient(dump.String())...) {
				if _, err := d.db.ExecContext(ctx, stmt); err != nil {
					t.Fatalf("%s: %v", stmt, err)
				}
			}
			if after := sessionSQLMode(t, d.db); after != mode {
				t.Errorf("dump left the session sql_mode %q, want %q", after, mode)
			}
			restored, err := d.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("restored database differs from source (-source +restored):\n%s", diff)
			}
		})
	}
}
