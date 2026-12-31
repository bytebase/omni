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
	metadatapb "github.com/bytebase/omni/metadata"
	mysqlanalysis "github.com/bytebase/omni/mysql/analysis"
	"github.com/bytebase/omni/mysql/catalog"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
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

const gapMarker = "-- not restorable: TestDumpGaps"

func restorable(corpus string) string {
	var kept []string
	for _, line := range strings.Split(corpus, "\n") {
		if !strings.HasSuffix(line, gapMarker) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// TestDumpRestores syncs the restorable subset of corpus.sql on each server,
// dumps it, recreates the database, applies the dump through a
// mysql-client-style DELIMITER splitter, and checks that resyncing yields the
// same schema.
func TestDumpRestores(t *testing.T) {
	corpus, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	setup := restorable(string(corpus))
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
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

func TestDumpRestoresStringDefaultsAndPartitionComments(t *testing.T) {
	const setup = `CREATE TABLE literal_defaults (
	id INT PRIMARY KEY,
	a VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
	b VARCHAR(40) NOT NULL DEFAULT 'current_date_label',
	ts DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) COMMENT='PARTITIONS 9 SUBPARTITIONS 7';

CREATE TABLE hash_commented (
	id INT NOT NULL PRIMARY KEY COMMENT 'PARTITIONS 9'
) COMMENT='PARTITIONS 11' PARTITION BY HASH (id) PARTITIONS 2;

CREATE TABLE range_commented (
	id INT NOT NULL PRIMARY KEY
) COMMENT='PARTITIONS 9 SUBPARTITIONS 7'
PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) SUBPARTITIONS 2 (
	PARTITION p0 VALUES LESS THAN (100),
	PARTITION p1 VALUES LESS THAN (MAXVALUE)
);`
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84} {
		t.Run(role, func(t *testing.T) {
			source, restored, err := dumpAndRestore(t, role, "omni_sync_defect_roundtrip", setup)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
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

// TestDumpRestoresExactDefinitions pins definitions that read as valid once a
// part is lost, by what the restored database dumps rather than by comparing
// two syncs that would both lose it.
func TestDumpRestoresExactDefinitions(t *testing.T) {
	const setup = `CREATE TABLE gen (a INT, c VARCHAR(50) GENERATED ALWAYS AS (CONCAT('x;', a, '''')) STORED, d VARCHAR(50) GENERATED ALWAYS AS (REPLACE(a, '\\''', 'n\n')) VIRTUAL);

CREATE TABLE bin (a VARBINARY(20) NOT NULL DEFAULT 0xFF00, b BINARY(4) DEFAULT 'ab\0c', c BINARY(4) DEFAULT 'ab', d VARBINARY(9) DEFAULT 'q''\\', e VARBINARY(9) DEFAULT '');

CREATE TABLE p_rows (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10) MAX_ROWS=5 MIN_ROWS=2 COMMENT='c', PARTITION p1 VALUES LESS THAN (20));

CREATE TABLE p_sub (a INT, b INT) PARTITION BY RANGE (a) SUBPARTITION BY HASH (b) (PARTITION p0 VALUES LESS THAN (10) (SUBPARTITION s0 MAX_ROWS=7, SUBPARTITION s1));`
	want := []string{
		"concat(_utf8mb4'x;',`a`,_utf8mb4'\\'')",
		"replace(`a`,_utf8mb4'\\\\\\'',_utf8mb4'n\\n')",
		"`a` varbinary(20) NOT NULL DEFAULT 0xff00",
		"`b` binary(4) DEFAULT 0x61620063",
		"`c` binary(4) DEFAULT 'ab'",
		"`d` varbinary(9) DEFAULT 'q\\'\\\\'",
		"`e` varbinary(9) DEFAULT ''",
		"MAX_ROWS = 5 MIN_ROWS = 2",
		"SUBPARTITION `s0` MAX_ROWS = 7",
	}
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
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

func TestDumpRestoresCheckNotEnforcedAndViewOptions(t *testing.T) {
	const setup = `CREATE TABLE t_chk (
	id INT PRIMARY KEY,
	x INT NOT NULL,
	note VARCHAR(20) NOT SECONDARY,
	CONSTRAINT chk_enf CHECK (x > 0),
	CONSTRAINT chk_ne CHECK (x < 10) NOT ENFORCED
);

CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_opts AS
	SELECT id, x FROM t_chk WHERE x > 0 WITH LOCAL CHECK OPTION;

CREATE TABLE part_ts (
	id INT NOT NULL,
	yr INT NOT NULL,
	PRIMARY KEY (id, yr)
) PARTITION BY RANGE (yr) (
	PARTITION p0 VALUES LESS THAN (2025) TABLESPACE = innodb_file_per_table,
	PARTITION p1 VALUES LESS THAN MAXVALUE
);`
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84} {
		t.Run(role, func(t *testing.T) {
			source, restored, err := dumpAndRestore(t, role, "omni_sync_options_roundtrip", setup)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
			}
			tables := map[string]*metadatapb.TableMetadata{}
			for _, tbl := range source.Schemas[0].Tables {
				tables[tbl.Name] = tbl
			}
			chk := tables["t_chk"].CheckConstraints
			if len(chk) != 2 || chk[0].NotEnforced || !chk[1].NotEnforced {
				t.Fatalf("unexpected check constraints on %s: %+v", role, chk)
			}
			var noteNotSecondary bool
			for _, col := range tables["t_chk"].Columns {
				if col.Name == "note" {
					noteNotSecondary = col.NotSecondary
				}
			}
			if !noteNotSecondary {
				t.Fatalf("expected t_chk.note NotSecondary=true on %s, got %+v", role, tables["t_chk"].Columns)
			}
			parts := tables["part_ts"].Partitions
			if len(parts) != 2 || parts[0].GetTablespace() != "innodb_file_per_table" || parts[1].GetTablespace() != "innodb_file_per_table" {
				t.Fatalf("unexpected partition tablespaces on %s: %+v", role, parts)
			}
			if len(source.Schemas[0].Views) != 1 {
				t.Fatalf("unexpected views on %s: %+v", role, source.Schemas[0].Views)
			}
			v := source.Schemas[0].Views[0]
			if v.Algorithm != "MERGE" || v.SqlSecurity != "INVOKER" || v.CheckOption != "LOCAL" {
				t.Fatalf("unexpected view options on %s: %+v", role, v)
			}
			if strings.Contains(strings.ToUpper(v.Definition), "CHECK OPTION") {
				t.Fatalf("expected normalized Definition without CHECK OPTION, got %q", v.Definition)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("restored database on %s differs from source (-source +restored):\n%s", role, diff)
			}
		})
	}
}

// TestDumpRestoresTablespacesKeyBlockSizesAndKeyAlgorithms pins what only
// SHOW CREATE TABLE states: a table's general or system tablespace, an index's
// KEY_BLOCK_SIZE, and KEY partitioning's ALGORITHM, through sync, dump and
// restore.
func TestDumpRestoresTablespacesKeyBlockSizesAndKeyAlgorithms(t *testing.T) {
	const setup = `CREATE TABLESPACE ts_sync ADD DATAFILE 'ts_sync.ibd';

CREATE TABLE t_ts (id INT PRIMARY KEY) TABLESPACE ts_sync;

CREATE TABLE ` + "`t-ts`" + ` (id INT PRIMARY KEY) TABLESPACE ts_sync;

CREATE TABLE t_sys (id INT PRIMARY KEY) TABLESPACE innodb_system;

CREATE TABLE T_SYS (id INT PRIMARY KEY);

CREATE TABLE t_plain (id INT PRIMARY KEY);

CREATE TABLE t_kbs (a INT, b INT, KEY ka (a) KEY_BLOCK_SIZE=4, KEY kb (b)) ROW_FORMAT=COMPRESSED KEY_BLOCK_SIZE=8;

CREATE TABLE t_myisam (a INT, KEY ka (a) KEY_BLOCK_SIZE=1024) ENGINE=MyISAM;

CREATE TABLE p_key (a INT) PARTITION BY KEY ALGORITHM=1 (a) PARTITIONS 2;

CREATE TABLE p_sub (a INT, b INT) PARTITION BY RANGE (a) SUBPARTITION BY KEY ALGORITHM=1 (b) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (10));

CREATE TABLE p_quoted (` + "`a,b`" + ` INT, c INT) PARTITION BY KEY (` + "`a,b`" + `, c) PARTITIONS 2;

CREATE TABLE t_fn (code VARCHAR(10), KEY k1 ((CONCAT(code, 'a\'b'))), KEY k2 ((CONCAT(code, 'c\\d'))));

CREATE TABLE p_hash_named (id INT) PARTITION BY HASH(id) PARTITIONS 2 (PARTITION pa COMMENT='first', PARTITION pb);

CREATE TABLE p_key_named (id INT) PARTITION BY KEY(id) PARTITIONS 2 (PARTITION ka, PARTITION kb);`
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84} {
		t.Run(role, func(t *testing.T) {
			const dbName = "omni_sync_show_create_roundtrip"
			source, restored, err := dumpAndRestore(t, role, dbName, setup)
			if err != nil {
				t.Fatalf("restoring dump on %s: %v", role, err)
			}
			tables := map[string]*metadatapb.TableMetadata{}
			for _, tbl := range source.Schemas[0].Tables {
				tables[tbl.Name] = tbl
			}
			for name, want := range map[string]string{"t_ts": "ts_sync", "t-ts": "ts_sync", "t_sys": "innodb_system", "t_plain": ""} {
				if got := tables[name].GetTablespace(); got != want {
					t.Errorf("%s tablespace on %s = %q, want %q", name, role, got, want)
				}
			}
			kbs := map[string]int64{}
			for _, tbl := range []string{"t_kbs", "t_myisam"} {
				for _, idx := range tables[tbl].Indexes {
					kbs[tbl+"."+idx.Name] = idx.KeyBlockSize
				}
			}
			if kbs["t_kbs.ka"] != 4 || kbs["t_kbs.kb"] != 0 || kbs["t_myisam.ka"] != 1024 {
				t.Errorf("index KEY_BLOCK_SIZEs on %s = %v", role, kbs)
			}
			for _, p := range tables["p_key"].Partitions {
				if p.Algorithm != 1 {
					t.Errorf("p_key partition %s ALGORITHM on %s = %d, want 1", p.Name, role, p.Algorithm)
				}
			}
			for _, p := range tables["p_sub"].Partitions {
				for _, sp := range p.Subpartitions {
					if sp.Algorithm != 1 {
						t.Errorf("p_sub subpartition %s ALGORITHM on %s = %d, want 1", sp.Name, role, sp.Algorithm)
					}
				}
			}
			for name, want := range map[string]string{"p_hash_named": "pa,pb", "p_key_named": "ka,kb"} {
				var names []string
				for _, p := range tables[name].Partitions {
					names = append(names, p.Name)
				}
				if strings.Join(names, ",") != want {
					t.Errorf("%s partitions on %s = %v, want %s", name, role, names, want)
				}
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("restored database on %s differs from source (-source +restored):\n%s", role, diff)
			}
			// The tablespace is the server's; drop it with the tables in it.
			cleanup := openTestDriver(t, role, dbName)
			if _, err := cleanup.db.ExecContext(context.Background(), "DROP TABLESPACE ts_sync"); err != nil {
				t.Fatalf("DROP TABLESPACE ts_sync on %s: %v", role, err)
			}
		})
	}
}

// TestDumpRestoresQuotedBodiesAndCharsets pins what information_schema reports
// differently from SHOW CREATE: escaped CHECK clauses and trigger bodies, a
// function's RETURNS character set, subpartition comments, a FULLTEXT parser,
// and a view whose name holds a backtick.
func TestDumpRestoresQuotedBodiesAndCharsets(t *testing.T) {
	const setup = "CREATE TABLE t (\n" +
		"\tid INT PRIMARY KEY,\n" +
		"\tkind VARCHAR(10),\n" +
		"\tdoc JSON,\n" +
		"\tbody TEXT,\n" +
		"\tFULLTEXT KEY ft_body (body) WITH PARSER ngram,\n" +
		"\tCONSTRAINT chk_quote CHECK (kind <> 'it''s'),\n" +
		"\tCONSTRAINT chk_backslash CHECK (kind <> 'a\\\\b'),\n" +
		"\tCONSTRAINT chk_call CHECK (JSON_VALID(doc))\n" +
		");\n\n" +
		"CREATE TABLE sp (id INT NOT NULL, d INT NOT NULL) PARTITION BY RANGE (d) SUBPARTITION BY KEY (id) (\n" +
		"\tPARTITION p0 VALUES LESS THAN (10) COMMENT 'pc0' (SUBPARTITION s0, SUBPARTITION s1 COMMENT 's1c'),\n" +
		"\tPARTITION p1 VALUES LESS THAN MAXVALUE (SUBPARTITION s2 COMMENT 's2c', SUBPARTITION s3)\n" +
		");\n\n" +
		"CREATE TRIGGER trg_quote BEFORE INSERT ON t FOR EACH ROW SET NEW.kind = CONCAT(NEW.kind, 'it''s');\n\n" +
		"CREATE FUNCTION fn_latin() RETURNS VARCHAR(10) CHARSET latin1 DETERMINISTIC RETURN 'a';\n\n" +
		"CREATE FUNCTION fn_bin() RETURNS VARCHAR(10) CHARSET utf8mb4 COLLATE utf8mb4_bin DETERMINISTIC RETURN 'a';\n\n" +
		"CREATE VIEW `v ``q``` AS SELECT id FROM t;"
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84} {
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
			if body := tables["t"].Triggers[0].Body; body != "SET NEW.kind = CONCAT(NEW.kind, 'it''s')" {
				t.Errorf("trigger body = %q", body)
			}
			for _, idx := range tables["t"].Indexes {
				if idx.Name == "ft_body" && idx.Parser != "ngram" {
					t.Errorf("ft_body parser = %q, want ngram", idx.Parser)
				}
			}
			for _, check := range tables["t"].CheckConstraints {
				if check.Name == "chk_quote" && check.Expression != "(`kind` <> _utf8mb4'it\\'s')" {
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
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84} {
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

			d := &Driver{db: testcontainer.OpenRoot(t, testcontainer.Options{Role: role, Database: triggerOrderDB, MultiStatements: true}), databaseName: triggerOrderDB}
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

// TestTriggerOrderSDL rolls each target out declaratively, as Bytebase does: the SDL dump of the
// current schema against the target's SDL files, concatenated in path order. An unchanged schema
// plans nothing, and the plan leaves the server's triggers in the target's order.
func TestTriggerOrderSDL(t *testing.T) {
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84} {
		t.Run(role, func(t *testing.T) {
			ctx := context.Background()
			d := &Driver{db: testcontainer.OpenRoot(t, testcontainer.Options{Role: role, MultiStatements: true}), databaseName: triggerOrderDB}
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
			files := func(meta *metadatapb.DatabaseSchemaMetadata) string {
				t.Helper()
				defs, err := catalog.MultiFileDefinition(meta)
				if err != nil {
					t.Fatal(err)
				}
				slices.SortFunc(defs, func(a, b catalog.DefinitionFile) int { return strings.Compare(a.Name, b.Name) })
				var contents []string
				for _, def := range defs {
					contents = append(contents, def.Content)
				}
				return strings.Join(contents, "\n")
			}
			migrate := func(current *metadatapb.DatabaseSchemaMetadata, target string) string {
				t.Helper()
				plan, err := mysqlanalysis.Engine.SDLMigration(ctx, analysis.SDLMigrationRequest{
					Source:  dump(current),
					Target:  target,
					Current: &analysis.Database{Name: triggerOrderDB, Metadata: current},
				})
				if err != nil {
					t.Fatal(err)
				}
				return plan
			}
			for _, name := range slices.Sorted(maps.Keys(triggerOrderTargets)) {
				target := resetTriggerOrder(t, d, triggerOrderTargets[name])
				targetSDL := files(target)
				current := resetTriggerOrder(t, d, triggerOrderFrom)
				if plan := migrate(current, files(current)); plan != "" {
					t.Errorf("%s: unchanged schema planned:\n%s", name, plan)
				}
				plan := migrate(current, targetSDL)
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
				if again := migrate(migrated, targetSDL); again != "" {
					t.Errorf("%s: migrated database still plans:\n%s", name, again)
				}
			}
		})
	}
}

// Each statement sets the sql_mode it is created under: the pool keeps a session's mode.
const ansiQuotesFrom = "CREATE TABLE t (id INT PRIMARY KEY, a INT);\n\n" +
	"CREATE TABLE t2 (id INT);\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE FUNCTION f_ansi() RETURNS INT READS SQL DATA RETURN (SELECT COUNT(\"id\") FROM \"t\");\n\n" +
	"SET sql_mode = 'ANSI'; CREATE PROCEDURE p_ansi() BEGIN SELECT \"id\" || 'x' FROM \"t\"; END;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE PROCEDURE p_gone() SELECT \"id\" FROM \"t\";\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE PROCEDURE p_switch() SELECT \"id\" FROM \"t\";\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE TRIGGER tr_ansi BEFORE INSERT ON t FOR EACH ROW BEGIN INSERT INTO \"t2\"(\"id\") VALUES (NEW.\"id\"); END;\n\n" +
	"SET sql_mode = DEFAULT; CREATE TRIGGER tr_plain BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr_ansi SET NEW.a = 1;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE TRIGGER tr_mode BEFORE UPDATE ON t FOR EACH ROW SET NEW.a = 2;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE EVENT ev_ansi ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' DISABLE DO DELETE FROM \"t\" WHERE \"id\" < 0;\n\n" +
	"SET sql_mode = DEFAULT; CREATE VIEW v AS SELECT f_ansi() AS n;"

const ansiQuotesTo = "CREATE TABLE t (id INT PRIMARY KEY, a INT);\n\n" +
	"CREATE TABLE t2 (id INT);\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE FUNCTION f_ansi() RETURNS INT READS SQL DATA RETURN (SELECT COUNT(\"a\") FROM \"t\");\n\n" +
	"SET sql_mode = 'ANSI'; CREATE PROCEDURE p_ansi() BEGIN SELECT \"id\" || 'x' FROM \"t\"; END;\n\n" +
	"SET sql_mode = DEFAULT; CREATE PROCEDURE p_switch() SELECT \"id\" FROM t;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE PROCEDURE p_new() SELECT \"id\" FROM \"t2\";\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE TRIGGER tr_ansi BEFORE INSERT ON t FOR EACH ROW BEGIN INSERT INTO \"t2\"(\"id\") VALUES (NEW.\"id\" + 1); END;\n\n" +
	"SET sql_mode = DEFAULT; CREATE TRIGGER tr_plain BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr_ansi SET NEW.a = 1;\n\n" +
	"SET sql_mode = DEFAULT; CREATE TRIGGER tr_mode BEFORE UPDATE ON t FOR EACH ROW SET NEW.a = 2;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE TRIGGER tr_new AFTER DELETE ON t FOR EACH ROW DELETE FROM \"t2\" WHERE \"id\" = OLD.\"id\";\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE EVENT ev_ansi ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' DISABLE DO DELETE FROM \"t\" WHERE \"id\" < 1;\n\n" +
	"SET sql_mode = 'ANSI_QUOTES'; CREATE EVENT ev_new ON SCHEDULE EVERY 1 HOUR STARTS '2030-01-01 00:00:00' DISABLE DO DELETE FROM \"t2\";\n\n" +
	"SET sql_mode = DEFAULT; CREATE VIEW v AS SELECT f_ansi() AS n;"

// TestANSIQuotesProgramsMigrate migrates a database whose routines, triggers and events are
// written under ANSI_QUOTES, by their synced snapshots and declaratively by their SDL, holds the
// synced schema to plan nothing against its own SDL, and restores it from its dump.
func TestANSIQuotesProgramsMigrate(t *testing.T) {
	const dbName = "omni_ansi_quotes_programs"
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84} {
		t.Run(role, func(t *testing.T) {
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
				if _, err := d.db.ExecContext(ctx, "SET sql_mode = DEFAULT"); err != nil {
					t.Fatal(err)
				}
				meta, err := d.SyncDatabase(ctx)
				if err != nil {
					t.Fatal(err)
				}
				return meta
			}
			sdl := func(meta *metadatapb.DatabaseSchemaMetadata) string {
				t.Helper()
				text, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{SDLFormat: true})
				if err != nil {
					t.Fatal(err)
				}
				return text
			}
			files := func(meta *metadatapb.DatabaseSchemaMetadata) string {
				t.Helper()
				defs, err := catalog.MultiFileDefinition(meta)
				if err != nil {
					t.Fatal(err)
				}
				slices.SortFunc(defs, func(a, b catalog.DefinitionFile) int { return strings.Compare(a.Name, b.Name) })
				var contents []string
				for _, def := range defs {
					contents = append(contents, def.Content)
				}
				return strings.Join(contents, "\n")
			}
			declarative := func(current *metadatapb.DatabaseSchemaMetadata, target string) string {
				t.Helper()
				plan, err := mysqlanalysis.Engine.SDLMigration(ctx, analysis.SDLMigrationRequest{
					Source:  sdl(current),
					Target:  target,
					Current: &analysis.Database{Name: dbName, Metadata: current},
				})
				if err != nil {
					t.Fatal(err)
				}
				return plan
			}
			fromSnapshots := func(current, target *metadatapb.DatabaseSchemaMetadata) string {
				t.Helper()
				plan, err := mysqlanalysis.Engine.MetadataMigration(ctx, analysis.MetadataMigrationRequest{
					From: &analysis.Database{Name: dbName, Metadata: current},
					To:   &analysis.Database{Name: dbName, Metadata: target},
				})
				if err != nil {
					t.Fatal(err)
				}
				return plan
			}

			target := reset(ansiQuotesTo)
			if plan := declarative(target, sdl(target)); plan != "" {
				t.Errorf("the synced schema plans against its SDL:\n%s", plan)
			}
			if plan := declarative(target, files(target)); plan != "" {
				t.Errorf("the synced schema plans against its SDL files:\n%s", plan)
			}
			for _, name := range []string{"snapshots", "sdl", "files"} {
				current := reset(ansiQuotesFrom)
				var plan string
				switch name {
				case "snapshots":
					plan = fromSnapshots(current, target)
				case "sdl":
					plan = declarative(current, sdl(target))
				default:
					plan = declarative(current, files(target))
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

			source := reset(ansiQuotesFrom)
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
		})
	}
}

// TestDumpRestoresUnderSessionSQLMode applies a dump in a session whose
// sql_mode reads '"' as an identifier and a backslash as a character, and
// which a function's own session would otherwise replace for the view after it.
func TestDumpRestoresUnderSessionSQLMode(t *testing.T) {
	for _, role := range []string{testcontainer.Default, testcontainer.MySQL84} {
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
