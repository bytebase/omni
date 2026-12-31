package driver

import (
	"context"
	"database/sql"
	"fmt"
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
	oceanbaseanalysis "github.com/bytebase/omni/oceanbase/analysis"
	"github.com/bytebase/omni/oceanbase/catalog"
	"github.com/bytebase/omni/oceanbase/internal/testcontainer"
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
	source, restored, err := dumpAndRestore(t, "omni_dump_roundtrip", restorable(string(corpus)))
	if err != nil {
		t.Fatalf("restoring dump: %v", err)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored database differs from source (-source +restored):\n%s", diff)
	}
}

func restoreDiff(source, restored *metadatapb.DatabaseSchemaMetadata) string {
	return cmp.Diff(source, restored, protocmp.Transform(),
		protocmp.IgnoreFields(&metadatapb.DatabaseSchemaMetadata{}, "name"),
		protocmp.IgnoreFields(&metadatapb.TableMetadata{}, "data_size", "index_size", "data_free", "row_count"),
	)
}

func dumpAndRestore(t *testing.T, dbName, setup string) (*metadatapb.DatabaseSchemaMetadata, *metadatapb.DatabaseSchemaMetadata, error) {
	t.Helper()
	ctx := context.Background()
	restoredName := dbName + "_restored"
	testcontainer.Reset(t, func(ctx context.Context, db *sql.DB) error {
		for _, stmt := range []string{
			"DROP DATABASE IF EXISTS " + quoteBacktick(dbName),
			"DROP DATABASE IF EXISTS " + quoteBacktick(restoredName),
			"CREATE DATABASE " + quoteBacktick(dbName),
			"CREATE DATABASE " + quoteBacktick(restoredName),
		} {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	})
	db := testcontainer.OpenWith(t, testcontainer.Options{
		Database:        dbName,
		MultiStatements: true,
	})
	t.Cleanup(func() { _ = db.Close() })

	src := &Driver{db: db, databaseName: dbName}
	execCorpus(t, src.db, setup)

	source, err := src.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sourceColumns := materializedViewColumnTypes(t, db, dbName)
	sourceReturns := functionReturnCollations(t, db, dbName)
	var dumpBuf strings.Builder
	if err := src.Dump(ctx, &dumpBuf, source); err != nil {
		t.Fatal(err)
	}

	if _, err := db.ExecContext(ctx, "USE "+quoteBacktick(restoredName)); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range splitLikeMySQLClient(dumpBuf.String()) {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return source, nil, err
		}
	}

	dst := &Driver{db: db, databaseName: restoredName}
	restored, err := dst.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Sync qualifies every reference with the view's database, so a restored view
	// that still names the source database reads it.
	definitions := map[string]*string{}
	for _, v := range restored.Schemas[0].Views {
		definitions[v.Name] = &v.Definition
	}
	for _, v := range restored.Schemas[0].MaterializedViews {
		definitions[v.Name] = &v.Definition
	}
	for name, def := range definitions {
		if strings.Contains(*def, quoteBacktick(dbName)+".") {
			t.Errorf("restored view %s reads the source database: %s", name, *def)
		}
		*def = strings.ReplaceAll(*def, quoteBacktick(restoredName)+".", quoteBacktick(dbName)+".")
	}
	// The snapshot carries no materialized view's columns, so the restored container's own
	// are compared here: a view materialized from a temporary placeholder takes the
	// placeholder's literal types instead of the real view's.
	if diff := cmp.Diff(sourceColumns, materializedViewColumnTypes(t, db, restoredName)); diff != "" {
		t.Errorf("restored materialized view columns differ from source (-source +restored):\n%s", diff)
	}
	if diff := cmp.Diff(sourceReturns, functionReturnCollations(t, db, restoredName)); diff != "" {
		t.Errorf("restored function return collations differ from source (-source +restored):\n%s", diff)
	}
	return source, restored, nil
}

// materializedViewColumnTypes reads the column type of every materialized view's container
// table in dbName, keyed by view and column, so a container's storage is compared across a
// round trip that the snapshot cannot compare.
func materializedViewColumnTypes(t *testing.T, db *sql.DB, dbName string) map[string]string {
	t.Helper()
	const query = `
		SELECT m.MVIEW_NAME, c.COLUMN_NAME, c.COLUMN_TYPE
		FROM oceanbase.DBA_MVIEWS m
		JOIN information_schema.COLUMNS c
		ON c.TABLE_SCHEMA = m.OWNER AND c.TABLE_NAME = m.CONTAINER_NAME
		WHERE m.OWNER = ?
		ORDER BY m.MVIEW_NAME, c.ORDINAL_POSITION`
	rows, err := db.QueryContext(context.Background(), query, dbName)
	if err != nil {
		t.Fatalf("materialized view columns of %s: %v", dbName, err)
	}
	defer rows.Close()
	columns := make(map[string]string)
	for rows.Next() {
		var view, column, columnType string
		if err := rows.Scan(&view, &column, &columnType); err != nil {
			t.Fatal(err)
		}
		columns[view+"."+column] = columnType
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return columns
}

// functionReturnCollations reads the collation of every function's return value in dbName,
// which the snapshot states only where it differs from the function's collation_connection.
func functionReturnCollations(t *testing.T, db *sql.DB, dbName string) map[string]string {
	t.Helper()
	const query = `
		SELECT SPECIFIC_NAME, IFNULL(COLLATION_NAME, '')
		FROM information_schema.PARAMETERS
		WHERE SPECIFIC_SCHEMA = ? AND ROUTINE_TYPE = 'FUNCTION' AND ORDINAL_POSITION = 0
		ORDER BY SPECIFIC_NAME`
	rows, err := db.QueryContext(context.Background(), query, dbName)
	if err != nil {
		t.Fatalf("function return collations of %s: %v", dbName, err)
	}
	defer rows.Close()
	collations := make(map[string]string)
	for rows.Next() {
		var name, collation string
		if err := rows.Scan(&name, &collation); err != nil {
			t.Fatal(err)
		}
		collations[name] = collation
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return collations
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

CREATE TABLE bin (a VARBINARY(20) NOT NULL DEFAULT 0xFF00, b BINARY(4) DEFAULT 'ab\0c', c VARBINARY(9) DEFAULT 'q''\\');`
	want := []string{
		"CONCAT('x;',`a`,'\\'')",
		"replace(`a`,'\\\\\\'','n\\n')",
		"`a` varbinary(20) NOT NULL DEFAULT 0xff00",
		"`b` binary(4) DEFAULT 'ab\\0c'",
		"`c` varbinary(9) DEFAULT 'q\\'\\\\'",
	}
	_, restored, err := dumpAndRestore(t, "omni_dump_exact", setup)
	if err != nil {
		t.Fatalf("restoring dump: %v", err)
	}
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
	const setup = `CREATE TABLE t_chk (
	id INT PRIMARY KEY,
	x INT NOT NULL,
	CONSTRAINT chk_enf CHECK (x > 0),
	CONSTRAINT chk_ne CHECK (x < 10) NOT ENFORCED
);

CREATE MATERIALIZED VIEW LOG ON t_chk;

CREATE VIEW v_opts AS
	SELECT id, x FROM t_chk WHERE x > 0 WITH LOCAL CHECK OPTION;`
	source, restored, err := dumpAndRestore(t, "omni_ob_options_roundtrip", setup)
	if err != nil {
		t.Fatalf("restoring OceanBase dump: %v", err)
	}
	if len(source.Schemas[0].Tables) != 1 || len(source.Schemas[0].Tables[0].CheckConstraints) != 2 {
		t.Fatalf("unexpected OceanBase check constraints: %+v", source.Schemas[0].Tables)
	}
	tbl := source.Schemas[0].Tables[0]
	if tbl.HasMaterializedViewLog == nil || !*tbl.HasMaterializedViewLog {
		t.Fatalf("expected HasMaterializedViewLog=true on t_chk, got %v", tbl.HasMaterializedViewLog)
	}
	chk := tbl.CheckConstraints
	if chk[0].NotEnforced || !chk[1].NotEnforced {
		t.Fatalf("unexpected OceanBase NotEnforced flags: %+v", chk)
	}
	if len(source.Schemas[0].Views) != 1 {
		t.Fatalf("unexpected OceanBase views: %+v", source.Schemas[0].Views)
	}
	v := source.Schemas[0].Views[0]
	if v.CheckOption != "LOCAL" {
		t.Fatalf("unexpected OceanBase view CheckOption: %+v", v)
	}
	if strings.Contains(strings.ToUpper(v.Definition), "CHECK OPTION") {
		t.Fatalf("expected normalized Definition without CHECK OPTION, got %q", v.Definition)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored OceanBase database differs from source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresColumnGroupsAndVectorIndexes pins what only SHOW CREATE TABLE
// states on oceanbase-ce 4.3.5.6: a table's column groups, a vector index,
// which information_schema.STATISTICS lists over hidden columns beside the
// hidden tables that support it, and a SPATIAL key, which it lists as a BTREE
// over hidden columns.
func TestDumpRestoresColumnGroupsAndVectorIndexes(t *testing.T) {
	const setup = `CREATE TABLE t_cg (a INT, b INT) WITH COLUMN GROUP(all columns, each column);

CREATE TABLE t_each (a INT) WITH COLUMN GROUP(each column);

CREATE TABLE t_vec (id INT PRIMARY KEY, v VECTOR(3), VECTOR INDEX vi(v) WITH (distance=l2, type=hnsw));

CREATE TABLE p_quoted (` + "`a,b`" + ` INT, c INT) PARTITION BY KEY (` + "`a,b`" + `, c) PARTITIONS 2;

CREATE TABLE t_fn (code VARCHAR(10), KEY k1 ((CONCAT(code, 'a\'b'))), KEY k2 ((CONCAT(code, 'c\\d'))));

CREATE TABLE t_ft (id INT PRIMARY KEY, body VARCHAR(200), FULLTEXT KEY fk (body) WITH PARSER ngram PARSER_PROPERTIES=(ngram_token_size=3));

CREATE TABLE t_ft_default (id INT PRIMARY KEY, body VARCHAR(200), FULLTEXT KEY fk2 (body));

CREATE TABLE t_global (a INT, b INT, c INT, KEY k_plain (c), UNIQUE KEY k_global (b) GLOBAL) PARTITION BY HASH(a) PARTITIONS 2;

CREATE TABLE t_storing (a INT, b INT, c INT, KEY k_cover (a) STORING (b, c));

CREATE TABLE t_spatial (id INT PRIMARY KEY, position POINT NOT NULL, SPATIAL KEY sk (position));`
	source, restored, err := dumpAndRestore(t, "omni_ob_show_create_roundtrip", setup)
	if err != nil {
		t.Fatalf("restoring OceanBase dump: %v", err)
	}
	tables := map[string]*metadatapb.TableMetadata{}
	for _, tbl := range source.Schemas[0].Tables {
		tables[tbl.Name] = tbl
	}
	if got := tables["t_cg"].ColumnGroups; got != "all columns, each column" {
		t.Errorf("t_cg column groups = %q", got)
	}
	if got := tables["t_each"].ColumnGroups; got != "each column" {
		t.Errorf("t_each column groups = %q", got)
	}
	var names []string
	for _, idx := range tables["t_vec"].Indexes {
		names = append(names, idx.Name)
		if idx.Name == "vi" {
			if !idx.IsVector || len(idx.Expressions) != 1 || idx.Expressions[0] != "v" ||
				strings.Join(idx.VectorParams, ",") != "DISTANCE=L2,TYPE=HNSW,LIB=VSAG,M=16,EF_CONSTRUCTION=200,EF_SEARCH=64" {
				t.Errorf("vector index vi = %+v", idx)
			}
		}
	}
	if strings.Join(names, ",") != "PRIMARY,vi" {
		t.Errorf("t_vec indexes = %v, want PRIMARY and vi alone", names)
	}
	for _, tc := range []struct{ table, parser, props string }{{"t_ft", "ngram", "map[ngram_token_size:3]"}, {"t_ft_default", "", "map[]"}} {
		for _, idx := range tables[tc.table].Indexes {
			if idx.Primary {
				continue
			}
			if idx.Parser != tc.parser || fmt.Sprint(idx.ParserProperties) != tc.props || strings.Join(idx.Expressions, ",") != "body" {
				t.Errorf("%s full-text index = %+v", tc.table, idx)
			}
		}
	}
	for _, idx := range tables["t_spatial"].Indexes {
		if idx.Name == "sk" && (idx.Type != "SPATIAL" || strings.Join(idx.Expressions, ",") != "position" || fmt.Sprint(idx.KeyLength) != "[-1]") {
			t.Errorf("t_spatial spatial index = %+v", idx)
		}
	}
	for _, idx := range tables["t_storing"].Indexes {
		if idx.Name == "k_cover" && strings.Join(idx.StoringColumns, ",") != "b,c" {
			t.Errorf("t_storing k_cover STORING = %v, want b,c", idx.StoringColumns)
		}
	}
	for _, idx := range tables["t_global"].Indexes {
		wantGlobal := idx.Name == "k_global"
		if idx.IsGlobal != wantGlobal || (wantGlobal && idx.Scope != "GLOBAL") || (!wantGlobal && idx.Scope != "") {
			t.Errorf("t_global index %s scope = %q, global = %v", idx.Name, idx.Scope, idx.IsGlobal)
		}
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored OceanBase database differs from source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresQuotedBodies pins what information_schema reports
// differently from SHOW CREATE: escaped CHECK clauses and trigger bodies, a
// CHECK on a bare function call, a FULLTEXT parser, and a BIT default.
func TestDumpRestoresQuotedBodies(t *testing.T) {
	const setup = "CREATE TABLE t (\n" +
		"\tid INT PRIMARY KEY,\n" +
		"\tkind VARCHAR(10),\n" +
		"\tdoc JSON,\n" +
		"\tbody TEXT,\n" +
		"\tflags BIT(4) DEFAULT b'101',\n" +
		"\tFULLTEXT KEY ft_body (body) WITH PARSER ngram,\n" +
		"\tCONSTRAINT chk_quote CHECK (kind <> 'it''s'),\n" +
		"\tCONSTRAINT chk_backslash CHECK (kind <> 'a\\\\b'),\n" +
		"\tCONSTRAINT chk_call CHECK (JSON_VALID(doc))\n" +
		");\n\n" +
		"CREATE TRIGGER trg_quote BEFORE INSERT ON t FOR EACH ROW SET NEW.kind = CONCAT(NEW.kind, 'it''s', 'a\\\\b', 'x\\'y');"
	source, restored, err := dumpAndRestore(t, "omni_ob_quoted_roundtrip", setup)
	if err != nil {
		t.Fatalf("restoring OceanBase dump: %v", err)
	}
	tbl := source.Schemas[0].Tables[0]
	if body := tbl.Triggers[0].Body; body != `SET NEW.kind = CONCAT(NEW.kind, 'it''s', 'a\\b', 'x\'y')` {
		t.Errorf("trigger body = %q", body)
	}
	for _, idx := range tbl.Indexes {
		if idx.Name == "ft_body" && idx.Parser != "ngram" {
			t.Errorf("ft_body parser = %q, want ngram", idx.Parser)
		}
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored OceanBase database differs from source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresReturnCharsetsTableOptionsAndViews pins what SHOW CREATE leaves
// out or qualifies: a function's return charset, which SHOW CREATE FUNCTION never
// states, a table's COMPRESSION and ROW_FORMAT, and view bodies, which name the
// source database.
func TestDumpRestoresReturnCharsetsTableOptionsAndViews(t *testing.T) {
	const setup = `CREATE TABLE t_lz4 (id INT PRIMARY KEY) COMPRESSION = 'lz4_1.0';

CREATE TABLE t_none (id INT PRIMARY KEY) ROW_FORMAT = COMPRESSED COMPRESSION = 'none';

CREATE TABLE t_default (id INT PRIMARY KEY);

CREATE FUNCTION fn_latin1() RETURNS VARCHAR(8) CHARSET latin1 DETERMINISTIC RETURN 'a';

CREATE FUNCTION fn_latin1_bin() RETURNS VARCHAR(8) CHARSET latin1 COLLATE latin1_bin DETERMINISTIC RETURN 'a';

CREATE FUNCTION fn_utf8mb4_bin() RETURNS ENUM('a', 'b') COLLATE utf8mb4_bin DETERMINISTIC RETURN 'a';

CREATE FUNCTION fn_plain() RETURNS VARCHAR(8) DETERMINISTIC RETURN 'a';

CREATE FUNCTION fn_int() RETURNS INT DETERMINISTIC RETURN 1;

CREATE VIEW v_join AS SELECT a.id, fn_latin1() AS tag FROM t_lz4 a JOIN t_none b ON a.id = b.id;

CREATE VIEW v_view AS SELECT id FROM v_join;

CREATE MATERIALIZED VIEW mv_join AS SELECT id FROM v_join;`
	source, restored, err := dumpAndRestore(t, "omni_ob_charset_roundtrip", setup)
	if err != nil {
		t.Fatalf("restoring OceanBase dump: %v", err)
	}
	options := map[string]string{}
	for _, tbl := range source.Schemas[0].Tables {
		options[tbl.Name] = tbl.CreateOptions
	}
	if diff := cmp.Diff(map[string]string{
		"t_lz4":     "compression='lz4_1.0'",
		"t_none":    "row_format=COMPRESSED compression='none'",
		"t_default": "",
	}, options); diff != "" {
		t.Errorf("create options (-want +got):\n%s", diff)
	}
	returns := map[string]string{}
	for _, fn := range source.Schemas[0].Functions {
		_, after, _ := strings.Cut(fn.Definition, " RETURNS ")
		returns[fn.Name], _, _ = strings.Cut(after, "\n")
	}
	if diff := cmp.Diff(map[string]string{
		"fn_latin1":      "varchar(8) CHARSET latin1 COLLATE latin1_swedish_ci",
		"fn_latin1_bin":  "varchar(8) CHARSET latin1 COLLATE latin1_bin",
		"fn_utf8mb4_bin": "enum('a','b') CHARSET utf8mb4 COLLATE utf8mb4_bin",
		"fn_plain":       "varchar(8)",
		"fn_int":         "int(11)",
	}, returns); diff != "" {
		t.Errorf("function RETURNS clauses (-want +got):\n%s", diff)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored OceanBase database differs from source (-source +restored):\n%s", diff)
	}
}

// triggerOrders lists each table's triggers in synced order as "name timing event".
func TestDumpRestoresStorageOptions(t *testing.T) {
	const setup = `CREATE TABLE t_storage (id INT PRIMARY KEY, a INT, KEY ia (a)) BLOCK_SIZE = 32768 USE_BLOOM_FILTER = TRUE TABLET_SIZE = 268435456 PCTFREE = 20;

CREATE TABLE t_ignored (id INT PRIMARY KEY) REPLICA_NUM = 3 ENABLE_MACRO_BLOCK_BLOOM_FILTER = TRUE;

CREATE TABLE t_default (id INT PRIMARY KEY) BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0;`
	source, restored, err := dumpAndRestore(t, "omni_ob_storage_roundtrip", setup)
	if err != nil {
		t.Fatalf("restoring OceanBase dump: %v", err)
	}
	options := map[string]string{}
	for _, tbl := range source.Schemas[0].Tables {
		options[tbl.Name] = tbl.CreateOptions
	}
	if diff := cmp.Diff(map[string]string{
		"t_storage": "block_size=32768 use_bloom_filter=TRUE tablet_size=268435456 pctfree=20",
		"t_ignored": "",
		"t_default": "",
	}, options); diff != "" {
		t.Errorf("create options (-want +got):\n%s", diff)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored OceanBase database differs from source (-source +restored):\n%s", diff)
	}
}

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
	ctx := context.Background()
	source, restored, err := dumpAndRestore(t, triggerOrderDB, triggerOrderFrom)
	if err != nil {
		t.Fatalf("restoring dump: %v", err)
	}
	want := []string{
		"t.tr_c BEFORE INSERT", "t.tr_b BEFORE INSERT", "t.tr_a BEFORE INSERT", "t.tr_d BEFORE INSERT",
		"t.up_x AFTER UPDATE", "t.up_y AFTER UPDATE", "u.del_one BEFORE DELETE",
	}
	if got := triggerOrders(source); !slices.Equal(got, want) {
		t.Errorf("synced trigger order = %q, want %q", got, want)
	}
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("restored database differs from source (-source +restored):\n%s", diff)
	}

	d := &Driver{db: testcontainer.OpenWith(t, testcontainer.Options{Database: triggerOrderDB, MultiStatements: true}), databaseName: triggerOrderDB}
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
}

// TestTriggerOrderSDL rolls each target out declaratively: the SDL dump of the current schema
// against the target's SDL, diffed by the catalog. An unchanged schema plans nothing,
// and the plan leaves the server's triggers in the target's order.
func TestTriggerOrderSDL(t *testing.T) {
	ctx := context.Background()
	d := &Driver{db: testcontainer.OpenWith(t, testcontainer.Options{MultiStatements: true}), databaseName: triggerOrderDB}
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
}

// Each statement stands alone: OceanBase answers 4016 to a CREATE FUNCTION sent with a SET.
const ansiQuotesTables = "CREATE TABLE t (id INT PRIMARY KEY, a INT);\n\n" +
	"CREATE TABLE t2 (id INT);\n\n"

const ansiQuotesFrom = ansiQuotesTables +
	"SET sql_mode = 'ANSI_QUOTES';\n\n" +
	"CREATE FUNCTION f_ansi() RETURNS INT READS SQL DATA RETURN (SELECT COUNT(\"id\") FROM \"t\");\n\n" +
	"CREATE PROCEDURE p_gone() SELECT \"id\" FROM \"t\";\n\n" +
	"CREATE PROCEDURE p_switch() SELECT \"id\" FROM \"t\";\n\n" +
	"CREATE TRIGGER tr_ansi BEFORE INSERT ON t FOR EACH ROW BEGIN INSERT INTO \"t2\"(\"id\") VALUES (NEW.\"id\"); END;\n\n" +
	"CREATE TRIGGER tr_mode BEFORE UPDATE ON t FOR EACH ROW SET NEW.a = 2;\n\n" +
	"SET sql_mode = DEFAULT;\n\n" +
	"CREATE TRIGGER tr_plain BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr_ansi SET NEW.a = 1;"

const ansiQuotesTo = ansiQuotesTables +
	"SET sql_mode = 'ANSI_QUOTES';\n\n" +
	"CREATE FUNCTION f_ansi() RETURNS INT READS SQL DATA RETURN (SELECT COUNT(\"a\") FROM \"t\");\n\n" +
	"CREATE PROCEDURE p_new() SELECT \"id\" FROM \"t2\";\n\n" +
	"CREATE TRIGGER tr_ansi BEFORE INSERT ON t FOR EACH ROW BEGIN INSERT INTO \"t2\"(\"id\") VALUES (NEW.\"id\" + 1); END;\n\n" +
	"CREATE TRIGGER tr_new AFTER DELETE ON t FOR EACH ROW DELETE FROM \"t2\" WHERE \"id\" = OLD.\"id\";\n\n" +
	"SET sql_mode = DEFAULT;\n\n" +
	"CREATE PROCEDURE p_switch() SELECT \"id\" FROM t;\n\n" +
	"CREATE TRIGGER tr_plain BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr_ansi SET NEW.a = 1;\n\n" +
	"CREATE TRIGGER tr_mode BEFORE UPDATE ON t FOR EACH ROW SET NEW.a = 2;"

// TestANSIQuotesProgramsMigrate migrates a database whose routines and triggers are written
// under ANSI_QUOTES, by their synced snapshots and declaratively by their SDL, holds the synced
// schema to plan nothing against its own SDL, and restores it from its dump. Events are left
// out: OceanBase records an event's sql_mode as its default whatever the session's.
func TestANSIQuotesProgramsMigrate(t *testing.T) {
	const dbName = "omni_ansi_quotes_programs"
	ctx := context.Background()
	d := openTestDriver(t, dbName)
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
		c, err := catalog.LoadSDL("CREATE DATABASE " + dbName + ";\nUSE " + dbName + ";\n" + text)
		if err != nil {
			t.Fatalf("loading the SDL: %v\n%s", err, text)
		}
		return c
	}
	fromSnapshots := func(current, target *metadatapb.DatabaseSchemaMetadata) string {
		t.Helper()
		plan, err := oceanbaseanalysis.Engine.MetadataMigration(ctx, analysis.MetadataMigrationRequest{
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

	target := reset(ansiQuotesTo)
	if plan := declarative(target, target); plan != "" {
		t.Errorf("the synced schema plans against its SDL:\n%s", plan)
	}
	for _, name := range []string{"snapshots", "sdl"} {
		current := reset(ansiQuotesFrom)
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
}

// TestDumpRestoresUnderSessionSQLMode applies a dump in a session whose
// sql_mode reads '"' as an identifier and a backslash as a character, and
// which a function's own session would otherwise replace for the view after it.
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
