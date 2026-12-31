package driver

import (
	"context"
	"database/sql"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/catalog"
	"github.com/bytebase/omni/tidb/internal/testcontainer"
)

func TestDump(t *testing.T) {
	m := readGolden(t, filepath.Join("testdata", "sync", "default.json"))
	before := proto.Clone(m)
	var b strings.Builder
	if err := (&Driver{}).Dump(context.Background(), &b, m); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(before, m) {
		t.Errorf("Dump mutated its input metadata")
	}
	golden := filepath.Join("testdata", "dump", "default.sql")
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
		t.Errorf("Dump differs from %s (-want +got):\n%s", golden, diff)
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

func TestDumpRestores(t *testing.T) {
	corpus, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	source, restored := dumpAndRestore(t, "omni_dump_roundtrip", restorable(string(corpus)))
	diff := restoreDiff(source, restored)
	if diff != "" {
		t.Errorf("restored database differs from source (-source +restored):\n%s", diff)
	}
}

func restoreDiff(source, restored *metadatapb.DatabaseSchemaMetadata) string {
	return cmp.Diff(source, restored, protocmp.Transform(),
		protocmp.IgnoreFields(&metadatapb.TableMetadata{}, "data_size", "index_size", "data_free", "row_count"),
	)
}

func dumpAndRestore(t *testing.T, dbName, setup string) (*metadatapb.DatabaseSchemaMetadata, *metadatapb.DatabaseSchemaMetadata) {
	t.Helper()
	ctx := context.Background()
	d := openTestDriver(t, dbName)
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
			t.Fatalf("restoring statement:\n%s\nerr: %v", stmt, err)
		}
	}

	restored, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return source, restored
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
		case strings.HasPrefix(script[i:], "/*") && !strings.HasPrefix(script[i:], "/*!") && !strings.HasPrefix(script[i:], "/*T!"):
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

CREATE TABLE bits (a BIT(17) DEFAULT b'101', b BIT(1) NOT NULL DEFAULT b'0', c BINARY(4) DEFAULT 'ab\0c', d INT UNSIGNED ZEROFILL, e ENUM('e\\f', 'a''b'));

CREATE TABLE names (` + "`a``b`" + ` INT PRIMARY KEY, c INT, CONSTRAINT ` + "`f``k`" + ` FOREIGN KEY (c) REFERENCES names (` + "`a``b`" + `));

CREATE TABLE p (a INT) PARTITION BY RANGE (a) (PARTITION ` + "`p 1`" + ` VALUES LESS THAN (10), PARTITION ` + "`P_LT_2024-01-01`" + ` VALUES LESS THAN (20));`
	want := []string{
		"concat(_utf8mb4'x;', `a`, _utf8mb4'''')",
		"`a` bit(17) DEFAULT b'101'",
		"`b` bit(1) NOT NULL DEFAULT b'0'",
		"`c` binary(4) DEFAULT 'ab\\0c'",
		"`d` int(10) unsigned zerofill",
		"`e` enum('e\\\\f','a''b')",
		"`a``b` int NOT NULL",
		"CONSTRAINT `f``k` FOREIGN KEY (`c`) REFERENCES `names` (`a``b`)",
		"PARTITION `p 1` VALUES",
		"PARTITION `P_LT_2024-01-01` VALUES",
	}
	_, restored := dumpAndRestore(t, "omni_dump_exact", setup)
	var dump strings.Builder
	if err := (&Driver{}).Dump(context.Background(), &dump, restored); err != nil {
		t.Fatal(err)
	}
	for _, want := range want {
		if !strings.Contains(dump.String(), want) {
			t.Errorf("restored, no %s in:\n%s", want, dump.String())
		}
	}
}

func TestDumpRestoresCheckNotEnforcedAndViewOptions(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t, "omni_options_roundtrip")
	if _, err := d.db.ExecContext(ctx, "SET GLOBAL tidb_enable_check_constraint = 1"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = d.db.ExecContext(ctx, "SET GLOBAL tidb_enable_check_constraint = 0")
	}()

	const setup = `CREATE TABLE t_chk (
	id INT PRIMARY KEY,
	x INT NOT NULL,
	CONSTRAINT chk_enf CHECK (x > 0),
	CONSTRAINT chk_ne CHECK (x < 10) NOT ENFORCED,
	CONSTRAINT chk_and CHECK (x > 0 AND x <> 5),
	KEY k_vis (x),
	KEY k_inv (x) INVISIBLE,
	UNIQUE KEY u_inv (id, x) INVISIBLE,
	KEY k_expr_inv ((x + 1)) INVISIBLE
);

CREATE TABLE t_ttl (
	id INT PRIMARY KEY,
	ts DATETIME NOT NULL
) TTL = ts + INTERVAL 1 DAY TTL_ENABLE = 'OFF' TTL_JOB_INTERVAL = '2h';

CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_opts AS
	SELECT id, x FROM t_chk WHERE x > 0 WITH LOCAL CHECK OPTION;`
	execCorpus(t, d.db, setup)

	source, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tables := map[string]*metadatapb.TableMetadata{}
	for _, tbl := range source.Schemas[0].Tables {
		tables[tbl.Name] = tbl
	}
	if tables["t_chk"] == nil {
		t.Fatalf("no t_chk: %+v", source.Schemas[0].Tables)
	}
	checks := map[string]string{}
	for _, c := range tables["t_chk"].CheckConstraints {
		checks[c.Name] = c.Expression
		if c.NotEnforced {
			checks[c.Name] += " NOT ENFORCED"
		}
	}
	if want := map[string]string{
		"chk_and": "(`x` > 0 and `x` != 5)",
		"chk_enf": "(`x` > 0)",
		"chk_ne":  "(`x` < 10) NOT ENFORCED",
	}; !maps.Equal(checks, want) {
		t.Fatalf("TiDB check constraints = %v, want %v", checks, want)
	}
	visible := map[string]bool{}
	for _, idx := range tables["t_chk"].Indexes {
		visible[idx.Name] = idx.Visible
	}
	if want := map[string]bool{"PRIMARY": true, "k_vis": true, "k_inv": false, "u_inv": false, "k_expr_inv": false}; !maps.Equal(visible, want) {
		t.Fatalf("TiDB index visibility = %v, want %v", visible, want)
	}
	ttl := tables["t_ttl"]
	if ttl == nil || ttl.TtlColumn != "ts" || ttl.TtlInterval != "interval 1 day" || ttl.TtlEnable || ttl.TtlJobInterval != "2h" {
		t.Fatalf("unexpected TiDB TTL metadata: %+v", ttl)
	}
	if len(source.Schemas[0].Views) != 1 {
		t.Fatalf("unexpected TiDB views: %+v", source.Schemas[0].Views)
	}
	v := source.Schemas[0].Views[0]
	if v.Algorithm != "MERGE" || v.SqlSecurity != "INVOKER" || v.CheckOption != "LOCAL" {
		t.Fatalf("unexpected TiDB view options: %+v", v)
	}

	var dumpBuf strings.Builder
	if err := d.Dump(ctx, &dumpBuf, source); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		"DROP DATABASE `omni_options_roundtrip`",
		"CREATE DATABASE `omni_options_roundtrip`",
		"USE `omni_options_roundtrip`",
	} {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	for _, stmt := range splitLikeMySQLClient(dumpBuf.String()) {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("restoring statement:\n%s\nerr: %v", stmt, err)
		}
	}
	restored, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored TiDB database differs from source (-source +restored):\n%s", diff)
	}
}

func TestDumpRestoresExtendedTiDBObjects(t *testing.T) {
	ctx := context.Background()
	testcontainer.Reset(t, func(ctx context.Context, db *sql.DB) error {
		for _, stmt := range []string{
			"DROP DATABASE IF EXISTS `omni_ext_roundtrip`",
			"DROP PLACEMENT POLICY IF EXISTS `p_sync_ext`",
			"CREATE PLACEMENT POLICY `p_sync_ext` PRIMARY_REGION='us-east' REGIONS='us-east'",
			"CREATE DATABASE `omni_ext_roundtrip` PLACEMENT POLICY = `p_sync_ext`",
		} {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	})
	db := testcontainer.OpenWith(t, testcontainer.Options{MultiStatements: true})
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.ExecContext(ctx, "USE `omni_ext_roundtrip`"); err != nil {
		t.Fatal(err)
	}
	d := &Driver{db: db, databaseName: "omni_ext_roundtrip"}
	if _, err := d.db.ExecContext(ctx, "SET GLOBAL tidb_enable_check_constraint = 1"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = d.db.ExecContext(ctx, "SET GLOBAL tidb_enable_check_constraint = 0")
	}()

	const setup = `CREATE TABLE t_chk_a (
	id INT PRIMARY KEY,
	a INT NOT NULL,
	CONSTRAINT chk_a CHECK (a > 0)
);

CREATE TABLE t_chk_b (
	id INT PRIMARY KEY,
	b INT NOT NULL,
	CONSTRAINT chk_b CHECK (b < 100) NOT ENFORCED
);

CREATE GLOBAL TEMPORARY TABLE gtt_del (
	id INT PRIMARY KEY
) ON COMMIT DELETE ROWS;

CREATE TABLE t_part_global (
	id INT NOT NULL,
	k INT NOT NULL,
	PRIMARY KEY (id) NONCLUSTERED,
	UNIQUE KEY uk_k (k) /*T![global_index] GLOBAL */
) PARTITION BY HASH (id) PARTITIONS 2;

CREATE TABLE t_cmp_ws (
	id INT PRIMARY KEY
) COMPRESSION='custom value';

CREATE TABLE t_cmp_bt (
	id INT PRIMARY KEY
) COMPRESSION='` + "`custom`" + `';`
	execCorpus(t, d.db, setup)

	source, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if source.PlacementPolicy != "p_sync_ext" {
		t.Fatalf("database PlacementPolicy = %q, want p_sync_ext", source.PlacementPolicy)
	}
	tables := map[string]*metadatapb.TableMetadata{}
	for _, tbl := range source.Schemas[0].Tables {
		tables[tbl.Name] = tbl
	}
	if got := tables["t_chk_a"].CheckConstraints; len(got) != 1 || !strings.Contains(got[0].Expression, "a") || got[0].NotEnforced {
		t.Fatalf("t_chk_a checks = %+v", got)
	}
	if got := tables["t_chk_b"].CheckConstraints; len(got) != 1 || !strings.Contains(got[0].Expression, "b") || !got[0].NotEnforced {
		t.Fatalf("t_chk_b checks = %+v", got)
	}
	if got := tables["gtt_del"]; got == nil || !got.IsGlobalTemporary || got.OnCommit != "DELETE ROWS" {
		t.Fatalf("gtt_del = %+v, want IsGlobalTemporary + DELETE ROWS", got)
	}
	if got := tables["t_part_global"]; got == nil || len(got.Indexes) < 2 {
		t.Fatalf("t_part_global = %+v", got)
	} else {
		var ukGlobal bool
		for _, idx := range got.Indexes {
			if idx.Name == "uk_k" {
				ukGlobal = idx.IsGlobal
			}
		}
		if !ukGlobal {
			t.Fatalf("uk_k IsGlobal = false, want true: %+v", got.Indexes)
		}
	}
	if got := tables["t_cmp_ws"].CreateOptions; got != "compression='custom value'" {
		t.Fatalf("t_cmp_ws CreateOptions = %q", got)
	}
	if got := tables["t_cmp_bt"].CreateOptions; got != "compression='`custom`'" {
		t.Fatalf("t_cmp_bt CreateOptions = %q", got)
	}
	if got := tables["t_part_global"].PlacementPolicy; got != "p_sync_ext" {
		t.Fatalf("t_part_global PlacementPolicy = %q, want p_sync_ext", got)
	}

	var dumpBuf strings.Builder
	if err := d.Dump(ctx, &dumpBuf, source); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		"DROP DATABASE `omni_ext_roundtrip`",
		"CREATE DATABASE `omni_ext_roundtrip`",
		"USE `omni_ext_roundtrip`",
	} {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	for _, stmt := range splitLikeMySQLClient(dumpBuf.String()) {
		if _, err := d.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("restoring statement:\n%s\nerr: %v", stmt, err)
		}
	}
	restored, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored extended TiDB database differs from source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresAllocationOptions pins AUTO_ID_CACHE and PRE_SPLIT_REGIONS,
// which TiDB v8.5.5 states only in SHOW CREATE TABLE, through sync, dump and
// restore.
func TestDumpRestoresAllocationOptions(t *testing.T) {
	const setup = `CREATE TABLE t_cache (id BIGINT AUTO_INCREMENT PRIMARY KEY) AUTO_ID_CACHE = 1;

CREATE TABLE t_split (id INT) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 2;

CREATE TABLE p_quoted (` + "`a,b`" + ` INT, c INT) PARTITION BY KEY (` + "`a,b`" + `, c) PARTITIONS 2;`
	source, restored := dumpAndRestore(t, "omni_alloc_roundtrip", setup)
	tables := map[string]*metadatapb.TableMetadata{}
	for _, tbl := range source.Schemas[0].Tables {
		tables[tbl.Name] = tbl
	}
	if got := tables["t_cache"].AutoIdCache; got != 1 {
		t.Errorf("t_cache AUTO_ID_CACHE = %d, want 1", got)
	}
	if got := tables["t_split"].PreSplitRegions; got != 2 {
		t.Errorf("t_split PRE_SPLIT_REGIONS = %d, want 2", got)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored TiDB database differs from source (-source +restored):\n%s", diff)
	}
}

// TestTableOptionsRoundTrip holds TiDB's own table options (TTL, AUTO_ID_CACHE,
// AUTO_RANDOM, SHARD_ROW_ID_BITS, PRE_SPLIT_REGIONS, a table's or a
// partition's PLACEMENT POLICY) to the server on each path a schema takes: a
// synced snapshot dumps and restores to the same schema, the catalog Exec
// builds from the script is the snapshot's schema, and the migration from one
// snapshot to the other, applied, stores what the other stores. A pair TiDB cannot migrate in place names the
// warning the refused statement carries.
func TestTableOptionsRoundTrip(t *testing.T) {
	const policies = "CREATE PLACEMENT POLICY p1 FOLLOWERS=1; CREATE PLACEMENT POLICY p2 FOLLOWERS=2"
	const ttl = "CREATE TABLE t (id int PRIMARY KEY, ts datetime, ts2 datetime)"
	const autoInc = "CREATE TABLE t (id bigint AUTO_INCREMENT PRIMARY KEY)"
	const parted = "CREATE TABLE p (a int) PARTITION BY RANGE (a)"
	const options = "CREATE TABLE s (id bigint AUTO_INCREMENT, ts datetime, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 AUTO_ID_CACHE=100 PLACEMENT POLICY=p2 TTL = ts + INTERVAL '1' DAY TTL_ENABLE='OFF' TTL_JOB_INTERVAL='3h'"
	pairs := []struct{ name, a, b, refused string }{
		{name: "ttl added", a: ttl, b: ttl + " TTL = ts + INTERVAL 1 DAY"},
		{name: "ttl removed", a: ttl + " TTL = ts + INTERVAL 1 DAY TTL_ENABLE = 'OFF' TTL_JOB_INTERVAL = '3h'", b: ttl},
		{name: "ttl interval", a: ttl + " TTL = ts + INTERVAL 1 DAY", b: ttl + " TTL = ts + INTERVAL 12 HOUR"},
		{name: "ttl string interval", a: ttl, b: ttl + " TTL = ts + INTERVAL '1 2' DAY_HOUR"},
		{name: "ttl disabled", a: ttl + " TTL = ts + INTERVAL 1 DAY", b: ttl + " TTL = ts + INTERVAL 1 DAY TTL_ENABLE = 'OFF'"},
		{name: "ttl enabled", a: ttl + " TTL = ts + INTERVAL 1 DAY TTL_ENABLE = 'OFF'", b: ttl + " TTL = ts + INTERVAL 1 DAY"},
		{name: "ttl job interval", a: ttl + " TTL = ts + INTERVAL 1 DAY", b: ttl + " TTL = ts + INTERVAL 1 DAY TTL_JOB_INTERVAL = '24h'"},
		{name: "ttl job interval reset", a: ttl + " TTL = ts + INTERVAL 1 DAY TTL_JOB_INTERVAL = '2h'", b: ttl + " TTL = ts + INTERVAL 1 DAY"},
		{name: "ttl column", a: ttl + " TTL = ts + INTERVAL 1 DAY", b: ttl + " TTL = ts2 + INTERVAL 1 DAY"},
		{name: "auto id cache added", a: autoInc, b: autoInc + " AUTO_ID_CACHE = 100"},
		{name: "auto id cache changed", a: autoInc + " AUTO_ID_CACHE = 100", b: autoInc + " AUTO_ID_CACHE = 200"},
		{name: "auto id cache removed", a: autoInc + " AUTO_ID_CACHE = 100", b: autoInc},
		{name: "auto id cache set to 1", a: autoInc, b: autoInc + " AUTO_ID_CACHE = 1", refused: "AUTO_ID_CACHE between 1"},
		{name: "auto id cache 1 removed", a: autoInc + " AUTO_ID_CACHE = 1", b: autoInc, refused: "AUTO_ID_CACHE between 1"},
		{name: "auto random table", a: "CREATE TABLE keep (a int)", b: "CREATE TABLE keep (a int); CREATE TABLE t (id bigint AUTO_RANDOM(5, 54) PRIMARY KEY)"},
		{name: "auto random widened", a: "CREATE TABLE t (id bigint AUTO_RANDOM(5) PRIMARY KEY)", b: "CREATE TABLE t (id bigint AUTO_RANDOM(6) PRIMARY KEY)"},
		{name: "auto random narrowed from default", a: "CREATE TABLE t (id bigint AUTO_RANDOM PRIMARY KEY)", b: "CREATE TABLE t (id bigint AUTO_RANDOM(4) PRIMARY KEY)", refused: "AUTO_RANDOM"},
		{name: "auto random range bits", a: "CREATE TABLE t (id bigint AUTO_RANDOM(5) PRIMARY KEY)", b: "CREATE TABLE t (id bigint AUTO_RANDOM(5, 60) PRIMARY KEY)", refused: "range bits"},
		{name: "shard added", a: "CREATE TABLE t (a int)", b: "CREATE TABLE t (a int) SHARD_ROW_ID_BITS = 4"},
		{name: "shard removed", a: "CREATE TABLE t (a int) SHARD_ROW_ID_BITS = 4", b: "CREATE TABLE t (a int)"},
		{name: "pre split table", a: "CREATE TABLE keep (a int)", b: "CREATE TABLE keep (a int); CREATE TABLE t (id bigint PRIMARY KEY NONCLUSTERED) SHARD_ROW_ID_BITS = 3 PRE_SPLIT_REGIONS = 3"},
		{name: "pre split changed", a: "CREATE TABLE t (a int) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 2", b: "CREATE TABLE t (a int) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 3", refused: "PRE_SPLIT_REGIONS"},
		{name: "placement added", a: "CREATE TABLE t (a int)", b: "CREATE TABLE t (a int) PLACEMENT POLICY = p1"},
		{name: "placement changed", a: "CREATE TABLE t (a int) PLACEMENT POLICY = p1", b: "CREATE TABLE t (a int) PLACEMENT POLICY = p2"},
		{name: "placement removed", a: "CREATE TABLE t (a int) PLACEMENT POLICY = p1", b: "CREATE TABLE t (a int)"},
		{name: "database placement", a: "ALTER DATABASE PLACEMENT POLICY = p1; CREATE TABLE d (a int) PLACEMENT POLICY = DEFAULT", b: "ALTER DATABASE PLACEMENT POLICY = p1; CREATE TABLE d (a int) PLACEMENT POLICY = DEFAULT; CREATE TABLE t (a int)"},
		{name: "partition placement added", a: parted + " (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))", b: parted + " (PARTITION p0 VALUES LESS THAN (10) PLACEMENT POLICY = p1, PARTITION p1 VALUES LESS THAN (20))"},
		{name: "partition placement changed and removed", a: parted + " (PARTITION p0 VALUES LESS THAN (10) PLACEMENT POLICY = p1, PARTITION p1 VALUES LESS THAN (20) PLACEMENT POLICY = p2)", b: parted + " (PARTITION p0 VALUES LESS THAN (10) PLACEMENT POLICY = p2, PARTITION p1 VALUES LESS THAN (20))"},
		{name: "partition placement under table placement", a: "CREATE TABLE p (a int) PLACEMENT POLICY = p1 PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20) PLACEMENT POLICY = p2)", b: "CREATE TABLE p (a int) PLACEMENT POLICY = p2 PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10) PLACEMENT POLICY = p1, PARTITION p1 VALUES LESS THAN (20))"},
		{name: "partition appended with placement", a: parted + " (PARTITION p0 VALUES LESS THAN (10))", b: parted + " (PARTITION p0 VALUES LESS THAN (10) PLACEMENT POLICY = p2, PARTITION p1 VALUES LESS THAN (20) PLACEMENT POLICY = p1)"},
		{name: "hash partition placement", a: "CREATE TABLE h (a int) PARTITION BY HASH (a) PARTITIONS 2", b: "CREATE TABLE h (a int) PARTITION BY HASH (a) (PARTITION p0 PLACEMENT POLICY = p1, PARTITION p1)"},
		{name: "repartitioned with placement", a: "CREATE TABLE p (a int) PARTITION BY HASH (a) PARTITIONS 2", b: parted + " (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (MAXVALUE) PLACEMENT POLICY = p2)"},
		{name: "like copies options", a: options + "; CREATE TABLE r (id bigint AUTO_RANDOM(6, 60) PRIMARY KEY)", b: options + "; CREATE TABLE r (id bigint AUTO_RANDOM(6, 60) PRIMARY KEY); CREATE TABLE sl LIKE s; CREATE TABLE rl LIKE r"},
	}

	const dbA, dbB = "omni_opt_a", "omni_opt_b"
	testcontainer.Reset(t, func(ctx context.Context, db *sql.DB) error {
		for _, stmt := range append([]string{"DROP DATABASE IF EXISTS " + dbA, "DROP DATABASE IF EXISTS " + dbB}, strings.Split(policies, "; ")...) {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	})
	ctx := context.Background()
	db := testcontainer.OpenWith(t, testcontainer.Options{MultiStatements: true})
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	mustExec := func(t *testing.T, stmt string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	recreate := func(t *testing.T, name string) {
		t.Helper()
		mustExec(t, "DROP DATABASE IF EXISTS "+name)
		mustExec(t, "CREATE DATABASE "+name)
		mustExec(t, "USE "+name)
	}
	syncDB := func(t *testing.T, name string) *metadatapb.DatabaseSchemaMetadata {
		t.Helper()
		mustExec(t, "USE "+name)
		meta, err := (&Driver{db: db, databaseName: name}).SyncDatabase(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return meta
	}
	// stored is SHOW CREATE of the database and its tables, less the database
	// name and the AUTO_INCREMENT and AUTO_RANDOM_BASE counters.
	stored := func(t *testing.T, name string) string {
		t.Helper()
		var parts []string
		var ignored, create string
		if err := db.QueryRowContext(ctx, "SHOW CREATE DATABASE "+name).Scan(&ignored, &create); err != nil {
			t.Fatal(err)
		}
		parts = append(parts, strings.ReplaceAll(create, name, "db"))
		rows, err := db.QueryContext(ctx, "SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME", name)
		if err != nil {
			t.Fatal(err)
		}
		var tables []string
		for rows.Next() {
			var table string
			if err := rows.Scan(&table); err != nil {
				t.Fatal(err)
			}
			tables = append(tables, table)
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		for _, table := range tables {
			if err := db.QueryRowContext(ctx, "SHOW CREATE TABLE "+name+"."+quoteBacktick(table)).Scan(&ignored, &create); err != nil {
				t.Fatal(err)
			}
			parts = append(parts, tableCounters.ReplaceAllString(create, ""))
		}
		return strings.Join(parts, "\n")
	}
	loadAs := func(t *testing.T, meta *metadatapb.DatabaseSchemaMetadata, name string) *catalog.Catalog {
		t.Helper()
		c := catalog.New()
		if _, err := c.LoadMetadataInto(ctx, meta, name); err != nil {
			t.Fatal(err)
		}
		return c
	}
	ignoreName := protocmp.IgnoreFields(&metadatapb.DatabaseSchemaMetadata{}, "name")

	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			sides := []struct {
				db, script string
				meta       *metadatapb.DatabaseSchemaMetadata
				want       string
			}{{db: dbA, script: p.a}, {db: dbB, script: p.b}}
			for i := range sides {
				s := &sides[i]
				recreate(t, s.db)
				for _, stmt := range strings.Split(s.script, "; ") {
					mustExec(t, stmt)
				}
				s.meta, s.want = syncDB(t, s.db), stored(t, s.db)

				var dump strings.Builder
				if err := (&Driver{}).Dump(ctx, &dump, s.meta); err != nil {
					t.Fatal(err)
				}
				recreate(t, s.db)
				for _, stmt := range splitLikeMySQLClient(dump.String()) {
					mustExec(t, stmt)
				}
				if diff := restoreDiff(s.meta, syncDB(t, s.db)); diff != "" {
					t.Errorf("%s: restored snapshot differs (-source +restored):\n%s", s.db, diff)
				}
				if got := stored(t, s.db); got != s.want {
					t.Errorf("%s: restored schema differs\n--- got\n%s\n--- want\n%s", s.db, got, s.want)
				}

				execd := catalog.New()
				results, err := execd.Exec(policies+"; CREATE DATABASE "+s.db+"; USE "+s.db+"; "+s.script, nil)
				if err != nil {
					t.Fatal(err)
				}
				for _, r := range results {
					if r.Error != nil {
						t.Fatalf("catalog: line %d: %v", r.Line, r.Error)
					}
				}
				snapshot := loadAs(t, s.meta, s.db)
				if d := catalog.Diff(execd, snapshot); !d.IsEmpty() {
					t.Errorf("%s: the script's catalog and the snapshot differ:\n%s", s.db, catalog.GenerateMigration(execd, snapshot, d).SQL())
				}
			}

			from, to := loadAs(t, sides[0].meta, dbA), loadAs(t, sides[1].meta, dbA)
			plan := catalog.GenerateMigration(from, to, catalog.Diff(from, to))
			mustExec(t, "USE "+dbA)
			for _, op := range plan.Ops {
				_, err := db.ExecContext(ctx, op.SQL)
				switch {
				case err == nil:
					continue
				case p.refused == "":
					t.Fatalf("TiDB refuses %q: %v\nplan:\n%s", op.SQL, err, plan.SQL())
				case !strings.Contains(op.Warning, p.refused):
					t.Fatalf("TiDB refuses %q (%v), and its warning %q does not name %s", op.SQL, err, op.Warning, p.refused)
				}
				return
			}
			if p.refused != "" {
				t.Fatalf("listed as refused (%s), but TiDB applies the plan:\n%s", p.refused, plan.SQL())
			}
			if diff := cmp.Diff(sides[1].meta, syncDB(t, dbA), protocmp.Transform(), ignoreName,
				protocmp.IgnoreFields(&metadatapb.TableMetadata{}, "data_size", "index_size", "data_free", "row_count")); diff != "" {
				t.Errorf("migrated snapshot differs (-want +got):\n%s\nplan:\n%s", diff, plan.SQL())
			}
			if got := stored(t, dbA); got != sides[1].want {
				t.Errorf("migrated schema differs\n--- got\n%s\n--- want\n%s\nplan:\n%s", got, sides[1].want, plan.SQL())
			}
		})
	}
}

var tableCounters = regexp.MustCompile(` AUTO_INCREMENT=\d+| /\*T!\[auto_rand_base\] AUTO_RANDOM_BASE=\d+ \*/`)

// TestDumpRestoresUnderSessionSQLMode applies a dump in a session whose
// sql_mode reads '"' as an identifier and a backslash as a character.
func TestDumpRestoresUnderSessionSQLMode(t *testing.T) {
	ctx := context.Background()
	const dbName = "omni_dump_session_sql_mode"
	d := openTestDriver(t, dbName)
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
}
