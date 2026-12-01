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

	"github.com/bytebase/omni/driver"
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

func TestTriggerOrderRoundTrip(t *testing.T) {
	const table = "CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT);\n\n" +
		"CREATE TABLE u (id INT PRIMARY KEY);\n\n"
	const dbName = "omni_trigger_order"
	// Each state names its triggers in creation order; FOLLOWS/PRECEDES puts the
	// action order out of both name and creation order.
	from := table +
		"CREATE TRIGGER tr_a BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1;\n\n" +
		"CREATE TRIGGER tr_c BEFORE INSERT ON t FOR EACH ROW PRECEDES tr_a SET NEW.a = 3;\n\n" +
		"CREATE TRIGGER tr_b BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr_c SET NEW.a = 2;\n\n" +
		"CREATE TRIGGER tr_d BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 4;\n\n" +
		"CREATE TRIGGER up_y AFTER UPDATE ON t FOR EACH ROW SET @y = 1;\n\n" +
		"CREATE TRIGGER up_x AFTER UPDATE ON t FOR EACH ROW PRECEDES up_y SET @x = 1;\n\n" +
		"CREATE TRIGGER del_one BEFORE DELETE ON u FOR EACH ROW SET @d = 1;"
	targets := map[string]string{
		"reversed": table +
			"CREATE TRIGGER tr_d BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 4;\n\n" +
			"CREATE TRIGGER tr_a BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1;\n\n" +
			"CREATE TRIGGER tr_b BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 2;\n\n" +
			"CREATE TRIGGER tr_c BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 3;\n\n" +
			"CREATE TRIGGER up_y AFTER UPDATE ON t FOR EACH ROW SET @y = 1;\n\n" +
			"CREATE TRIGGER up_x AFTER UPDATE ON t FOR EACH ROW SET @x = 1;\n\n" +
			"CREATE TRIGGER del_one BEFORE DELETE ON u FOR EACH ROW SET @d = 1;",
		"added-changed-dropped": table +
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
	for _, role := range []string{testcontainer.MariaDB1011, "default"} {
		t.Run(role, func(t *testing.T) {
			ctx := context.Background()
			source, restored, err := dumpAndRestore(t, role, dbName, from)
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

			d := &Driver{db: testcontainer.OpenWith(t, testcontainer.Options{Role: role, Database: dbName, MultiStatements: true}), databaseName: dbName}
			reset := func(script string) *metadatapb.DatabaseSchemaMetadata {
				t.Helper()
				for _, stmt := range []string{"DROP DATABASE " + dbName, "CREATE DATABASE " + dbName, "USE " + dbName} {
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
			for _, name := range slices.Sorted(maps.Keys(targets)) {
				target := reset(targets[name])
				current := reset(from)
				fromCat, toCat := catalog.New(), catalog.New()
				if _, err := fromCat.LoadMetadataInto(ctx, current, dbName); err != nil {
					t.Fatal(err)
				}
				if _, err := toCat.LoadMetadataInto(ctx, target, dbName); err != nil {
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
