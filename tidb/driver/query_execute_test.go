package driver

import (
	"bytes"
	"context"
	"crypto/md5"
	"database/sql"
	sqldriver "database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	tidbanalysis "github.com/bytebase/omni/tidb/analysis"
	"github.com/bytebase/omni/tidb/internal/testcontainer"
)

type stepLogger struct {
	steps []string
}

func (l *stepLogger) CommandExecute(cmd driver.Command) {
	l.steps = append(l.steps, fmt.Sprintf("exec[%d:%d]", cmd.ByteStart, cmd.ByteEnd))
}

func (l *stepLogger) CommandResponse(affected int64, perResult []int64, err error) {
	if err != nil {
		l.steps = append(l.steps, "resp:err")
		return
	}
	l.steps = append(l.steps, fmt.Sprintf("resp:%d:%v", affected, perResult))
}

func (l *stepLogger) TransactionControl(op driver.TransactionOp, err error) {
	if err != nil {
		l.steps = append(l.steps, fmt.Sprintf("tx:%s:err", op))
		return
	}
	l.steps = append(l.steps, fmt.Sprintf("tx:%s", op))
}

func (l *stepLogger) Retry(_ error, attempt, max int) {
	l.steps = append(l.steps, fmt.Sprintf("retry:%d/%d", attempt, max))
}

func TestQueryExecuteAndStats(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t, "omni_qe_test")

	// 1. Execute: transactional commit, rollback on error, and auto-commit partial commit.
	txLog := &stepLogger{}
	const setupScript = "CREATE TABLE items (id INT PRIMARY KEY, note VARCHAR(64));\nINSERT INTO items VALUES (1, 'a'), (2, 'b'), (3, 'c');\nUPDATE items SET note = 'z' WHERE id <= 2;"
	aff, err := d.Execute(ctx, setupScript, driver.ExecuteOptions{
		Transaction: driver.Transactional,
		Log:         txLog,
	})
	if err != nil || aff != 5 {
		t.Fatalf("Execute tx = (%d, %v)", aff, err)
	}
	wantSteps := []string{
		"tx:BEGIN",
		"exec[0:58]", "resp:0:[0]",
		"exec[58:113]", "resp:3:[3]",
		"exec[113:156]", "resp:2:[2]",
		"tx:COMMIT",
	}
	if !slices.Equal(txLog.steps, wantSteps) {
		t.Fatalf("tx steps = %v, want %v", txLog.steps, wantSteps)
	}

	rbLog := &stepLogger{}
	if _, err := d.Execute(ctx, "INSERT INTO items VALUES (10, 'rb');\nINSERT INTO items VALUES (1, 'dup');", driver.ExecuteOptions{
		Transaction: driver.Transactional,
		Log:         rbLog,
	}); err == nil {
		t.Fatal("expected duplicate PK error")
	}
	if !slices.Contains(rbLog.steps, "tx:ROLLBACK") {
		t.Fatalf("missing rollback: %v", rbLog.steps)
	}

	if _, err := d.Execute(ctx, "INSERT INTO items VALUES (10, 'kept');\nINSERT INTO items VALUES (1, 'dup');", driver.ExecuteOptions{
		Transaction: driver.AutoCommit,
	}); err == nil {
		t.Fatal("expected duplicate PK error in auto-commit")
	}

	// 2. CountAffectedRows, Explain, and DryRunAutoCommit (TiDB BATCH DRY RUN).
	est, err := d.CountAffectedRows(ctx, "DELETE FROM items WHERE id <= 2;")
	if err != nil || est < 1 {
		t.Fatalf("CountAffectedRows = (%d, %v)", est, err)
	}
	for _, statement := range []string{"SELECT 1;", "SELECT * FROM items;"} {
		if _, err := d.CountAffectedRows(ctx, statement); err == nil || !strings.Contains(err.Error(), "expected an INSERT, UPDATE or DELETE") {
			t.Errorf("CountAffectedRows(%q) err = %v", statement, err)
		}
	}
	if _, err := d.CountAffectedRows(ctx, "DELETE FROM items WHERE id <= 2; SELECT 1;"); err == nil || !strings.Contains(err.Error(), "exactly one statement") {
		t.Errorf("CountAffectedRows of a script err = %v", err)
	}
	if err := d.Explain(ctx, "UPDATE items SET note = 'x' WHERE id = 1"); err != nil {
		t.Fatalf("Explain dry run failed: %v", err)
	}
	if err := d.DryRunAutoCommit(ctx, "BATCH ON id LIMIT 2 DRY RUN DELETE FROM items WHERE id > 0;"); err != nil {
		t.Fatalf("DryRunAutoCommit BATCH DRY RUN failed: %v", err)
	}

	// 3. Session.Query: types, limit rewrite, EXPLAIN FORMAT=tidb_json, truncation,
	// pre-validation, and runtime error wrapping.
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	res, err := sess.Query(ctx, `SELECT
		42 AS i,
		3.5 AS f,
		'hello' AS s,
		CAST('2026-03-04 05:06:07.123456' AS DATETIME(6)) AS dt,
		NULL AS nul;`, driver.QueryOptions{})
	if err != nil || len(res) != 1 || res[0].Err != nil {
		t.Fatalf("types query = %+v, %v", res, err)
	}
	emptyBytes := []byte{}
	if got := convertValue("BIT", nil, &emptyBytes); got.Kind != driver.Bytes || len(got.Bytes) != 0 {
		t.Fatalf("convertValue empty []byte = %+v, want empty Bytes", got)
	}
	var nilBytes []byte
	if got := convertValue("BIT", nil, &nilBytes); got.Kind != driver.Null {
		t.Fatalf("convertValue nil []byte = %+v, want Null", got)
	}
	row := res[0].Rows[0]
	if row[0].Int64 != 42 || row[2].String != "hello" || row[3].Kind != driver.Timestamp || row[4].Kind != driver.Null {
		t.Fatalf("decoded row = %+v", row)
	}

	limRes, err := sess.Query(ctx, "SELECT id FROM items ORDER BY id;", driver.QueryOptions{Limit: 2})
	if err != nil || len(limRes[0].Rows) != 2 {
		t.Fatalf("limit query = %+v, %v", limRes, err)
	}

	jsonPlan, err := sess.Query(ctx, "SELECT note FROM items WHERE id > 1", driver.QueryOptions{
		Explain:       true,
		ExplainFormat: analysis.ExplainFormatJSON,
	})
	if err != nil || len(jsonPlan) != 1 || jsonPlan[0].Plan == nil || jsonPlan[0].Plan.Format != "JSON" {
		t.Fatalf("json explain = %+v, %v", jsonPlan, err)
	}
	var tidbPlan []map[string]any
	if err := json.Unmarshal([]byte(jsonPlan[0].Rows[0][0].String), &tidbPlan); err != nil || len(tidbPlan) == 0 {
		t.Fatalf("tidb_json body = %q, err = %v", jsonPlan[0].Rows[0][0].String, err)
	}

	if _, err := sess.Query(ctx, "EXPLAIN ANALYZE SELECT 1;", driver.QueryOptions{Explain: true}); !errors.Is(err, tidbanalysis.ErrExplainAnalyzeExecutes) {
		t.Errorf("EXPLAIN ANALYZE err = %v", err)
	}

	// Pre-validation rejects syntax errors before running earlier statements.
	if _, err := sess.Query(ctx, "INSERT INTO items VALUES (99, 'never'); SELECT FROM WHERE;", driver.QueryOptions{}); err == nil {
		t.Fatal("expected syntax error")
	}
	chkRes, err := sess.Query(ctx, "SELECT COUNT(*) FROM items WHERE id = 99;", driver.QueryOptions{})
	if err != nil || chkRes[0].Rows[0][0].Int64 != 0 {
		t.Fatalf("row 99 ran before syntax error: %+v, %v", chkRes, err)
	}

	// Runtime error wraps *mysql.MySQLError and stops the script.
	errRes, err := sess.Query(ctx, "SELECT 1;\nSELECT * FROM missing_tbl;\nSELECT 2;", driver.QueryOptions{})
	if err != nil || len(errRes) != 2 {
		t.Fatalf("runtime error script = %+v, %v", errRes, err)
	}
	var myErr *gomysql.MySQLError
	if !errors.As(errRes[1].Err, &myErr) || myErr.Number != 1146 {
		t.Fatalf("errRes[1].Err = %v, want MySQLError 1146", errRes[1].Err)
	}

	// MaxResultBytes truncates and continues to the next statement.
	truncRes, err := sess.Query(ctx, "SELECT id, repeat('x', 80) FROM items ORDER BY id;\nSELECT 7;", driver.QueryOptions{MaxResultBytes: 120})
	if err != nil || len(truncRes) != 2 || !truncRes[0].Truncated || len(truncRes[0].Rows) >= 4 || truncRes[1].Rows[0][0].Int64 != 7 {
		t.Fatalf("truncRes = %+v, %v", truncRes, err)
	}
}

// TestExecuteDelimiterAndDDLFlows pins DELIMITER script splitting, CREATE INDEX
// inside an explicit transaction block, and PREPARE/EXECUTE/DEALLOCATE DDL flows.
func TestExecuteDelimiterAndDDLFlows(t *testing.T) {
	ctx := context.Background()
	const dbName = "omni_qe_ddl_flows"
	d := openTestDriver(t, dbName)

	// 1. DELIMITER groups statements without sending the directive to the server.
	if _, err := d.Execute(ctx, `
		DELIMITER //
		CREATE TABLE delimiter_one (id INT)//
		CREATE TABLE delimiter_two (id INT)//
		DELIMITER ;
	`, driver.ExecuteOptions{}); err != nil {
		t.Fatalf("DELIMITER Execute failed: %v", err)
	}
	for _, table := range []string{"delimiter_one", "delimiter_two"} {
		var count int
		if err := d.db.QueryRowContext(ctx, fmt.Sprintf(
			"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = '%s' AND table_name = '%s'", dbName, table,
		)).Scan(&count); err != nil || count != 1 {
			t.Fatalf("table %s count = (%d, %v), want 1", table, count, err)
		}
	}

	// 2. Explicit BEGIN/CREATE INDEX/COMMIT inside Execute.
	if _, err := d.Execute(ctx, fmt.Sprintf(`
		USE %[1]s;
		CREATE TABLE %[1]s.execute_create_index_in_transaction (id INT);
		BEGIN;
		CREATE INDEX idx_execute_create_index_in_transaction ON %[1]s.execute_create_index_in_transaction(id);
		COMMIT;
	`, dbName), driver.ExecuteOptions{}); err != nil {
		t.Fatalf("CREATE INDEX in tx failed: %v", err)
	}
	var idxCount int
	if err := d.db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(*) FROM information_schema.tidb_indexes
		WHERE table_schema = '%s' AND table_name = 'execute_create_index_in_transaction' AND key_name = 'idx_execute_create_index_in_transaction'
	`, dbName)).Scan(&idxCount); err != nil || idxCount != 1 {
		t.Fatalf("tx index count = (%d, %v), want 1", idxCount, err)
	}

	// 3. PREPARE / EXECUTE / DEALLOCATE dynamic DDL flow.
	if _, err := d.Execute(ctx, fmt.Sprintf(`
		USE %[1]s;
		CREATE TABLE %[1]s.prepare_statement_flow (id INT);
		SET @sql := 'CREATE INDEX idx_prepare_statement_flow ON %[1]s.prepare_statement_flow(id)';
		PREPARE stmt FROM @sql;
		EXECUTE stmt;
		DEALLOCATE PREPARE stmt;
	`, dbName), driver.ExecuteOptions{}); err != nil {
		t.Fatalf("prepared DDL flow failed: %v", err)
	}
	if err := d.db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(*) FROM information_schema.tidb_indexes
		WHERE table_schema = '%s' AND table_name = 'prepare_statement_flow' AND key_name = 'idx_prepare_statement_flow'
	`, dbName)).Scan(&idxCount); err != nil || idxCount != 1 {
		t.Fatalf("prepared index count = (%d, %v), want 1", idxCount, err)
	}
}

// TestQueryExplainAndSessionState pins session variable persistence across
// Query calls, EXPLAIN JSON/TEXT rewriting and plan detection, and parser
// error formatting.
func TestQueryExplainAndSessionState(t *testing.T) {
	ctx := context.Background()
	const dbName = "omni_qe_explain_session"
	d := openTestDriver(t, dbName)
	if _, err := d.db.ExecContext(ctx, "CREATE TABLE plan_target (id INT PRIMARY KEY, note VARCHAR(64))"); err != nil {
		t.Fatal(err)
	}

	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	// Session variables persist across calls on the same session.
	if res, err := sess.Query(ctx, "SET @omni_session_probe = 42", driver.QueryOptions{}); err != nil || len(res) != 1 || res[0].Err != nil {
		t.Fatalf("SET session var = %+v, %v", res, err)
	}
	probe, err := sess.Query(ctx, "SELECT @omni_session_probe", driver.QueryOptions{})
	if err != nil || len(probe) != 1 || probe[0].Err != nil || len(probe[0].Rows) != 1 || probe[0].Rows[0][0].Int64 != 42 {
		t.Fatalf("SELECT session var = %+v, %v", probe, err)
	}

	const stmt = "SELECT note FROM plan_target WHERE id > 100"
	explain := func(s string, opts driver.QueryOptions) *driver.Result {
		t.Helper()
		res, err := sess.Query(ctx, s, opts)
		if err != nil || len(res) != 1 || res[0].Err != nil {
			t.Fatalf("Query(%q) = %+v, %v", s, res, err)
		}
		return res[0]
	}
	requireJSONRootID := func(res *driver.Result) {
		t.Helper()
		if len(res.Columns) != 1 || len(res.Rows) != 1 {
			t.Fatalf("expected 1x1 JSON plan, got %d cols x %d rows", len(res.Columns), len(res.Rows))
		}
		var plan []struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(res.Rows[0][0].String), &plan); err != nil || len(plan) == 0 || plan[0].ID == "" {
			t.Fatalf("tidb_json plan = %q, err = %v", res.Rows[0][0].String, err)
		}
	}

	// JSON explain rewrite.
	jsonPlan := explain(stmt, driver.QueryOptions{Explain: true, ExplainFormat: analysis.ExplainFormatJSON})
	if jsonPlan.Statement != "EXPLAIN FORMAT=tidb_json "+stmt {
		t.Errorf("json explain statement = %q", jsonPlan.Statement)
	}
	requireJSONRootID(jsonPlan)
	if jsonPlan.Plan == nil || jsonPlan.Plan.Format != "JSON" || jsonPlan.Plan.Executed {
		t.Errorf("json explain plan = %+v", jsonPlan.Plan)
	}

	// Default TEXT explain stays tabular.
	textPlan := explain(stmt, driver.QueryOptions{Explain: true})
	if textPlan.Statement != "EXPLAIN "+stmt || len(textPlan.Columns) <= 1 {
		t.Errorf("text explain = stmt %q, %d cols", textPlan.Statement, len(textPlan.Columns))
	}

	// Existing EXPLAIN is replanned in the requested format rather than wrapped.
	replanned := explain("EXPLAIN FORMAT=brief "+stmt, driver.QueryOptions{Explain: true, ExplainFormat: analysis.ExplainFormatJSON})
	if replanned.Statement != "EXPLAIN FORMAT=tidb_json "+stmt {
		t.Errorf("replanned statement = %q", replanned.Statement)
	}
	requireJSONRootID(replanned)

	// User-written EXPLAIN FORMAT=tidb_json and plain EXPLAIN report typed Plan.
	ranJSON := explain("EXPLAIN FORMAT=tidb_json "+stmt, driver.QueryOptions{})
	if ranJSON.Plan == nil || ranJSON.Plan.Format != "JSON" || ranJSON.Plan.Executed {
		t.Errorf("ran JSON plan = %+v", ranJSON.Plan)
	}
	requireJSONRootID(ranJSON)

	ranText := explain("EXPLAIN "+stmt, driver.QueryOptions{})
	if ranText.Plan == nil || ranText.Plan.Format != "TEXT" || ranText.Plan.Executed {
		t.Errorf("ran TEXT plan = %+v", ranText.Plan)
	}

	// Parser error retains message, position, and related text.
	_, err = sess.Query(ctx, "SELECT FROM WHERE", driver.QueryOptions{})
	if err == nil || !strings.Contains(err.Error(), `syntax error at or near "FROM" (line 1, column 8)`) || !strings.Contains(err.Error(), "related text: SELECT FROM WHERE") {
		t.Errorf("parse error = %v", err)
	}
}

// TestProbeAndDryRun pins TiDB's dry-run and session rollback behavior: Explain
// refuses invalid statements, BATCH ... DRY RUN fails inside a transaction and
// succeeds in autocommit mode, and transactional session writes roll back.
func TestProbeAndDryRun(t *testing.T) {
	ctx := context.Background()
	const dbName = "omni_qe_probe"
	d := openTestDriver(t, dbName)
	if _, err := d.db.ExecContext(ctx, "CREATE TABLE t (id INT PRIMARY KEY, note VARCHAR(64))"); err != nil {
		t.Fatal(err)
	}

	if err := d.Explain(ctx, "DELETE FROM t WHERE id = 1"); err != nil {
		t.Fatalf("Explain valid DELETE failed: %v", err)
	}
	if err := d.Explain(ctx, "DELETE FROM t WHERE missing_column = 1"); err == nil {
		t.Fatal("Explain on missing_column succeeded, want error")
	}

	const batchDryRun = "BATCH ON id LIMIT 2 DRY RUN DELETE FROM t WHERE id > 0"
	if err := d.DryRunAutoCommit(ctx, batchDryRun); err != nil {
		t.Fatalf("DryRunAutoCommit BATCH DRY RUN failed: %v", err)
	}

	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	// BATCH ... DRY RUN is refused inside an explicit transaction.
	if res, err := sess.Query(ctx, "START TRANSACTION", driver.QueryOptions{}); err != nil || len(res) != 1 || res[0].Err != nil {
		t.Fatalf("START TRANSACTION = %+v, %v", res, err)
	}
	batchRes, err := sess.Query(ctx, batchDryRun, driver.QueryOptions{})
	if err == nil && (len(batchRes) == 0 || batchRes[0].Err == nil) {
		t.Fatalf("BATCH DRY RUN inside transaction succeeded: %+v", batchRes)
	}
	if res, err := sess.Query(ctx, "ROLLBACK", driver.QueryOptions{}); err != nil || len(res) != 1 || res[0].Err != nil {
		t.Fatalf("ROLLBACK after BATCH DRY RUN = %+v, %v", res, err)
	}

	// Pre-execution writes inside a probe transaction are visible to the probed
	// query and gone after ROLLBACK.
	for _, stmt := range []string{
		"START TRANSACTION",
		"INSERT INTO t VALUES (42, 'probe')",
	} {
		if res, err := sess.Query(ctx, stmt, driver.QueryOptions{}); err != nil || len(res) != 1 || res[0].Err != nil {
			t.Fatalf("%s = %+v, %v", stmt, res, err)
		}
	}
	inTx, err := sess.Query(ctx, "SELECT COUNT(*) FROM t", driver.QueryOptions{})
	if err != nil || len(inTx) != 1 || inTx[0].Err != nil || len(inTx[0].Rows) != 1 || inTx[0].Rows[0][0].Int64 != 1 {
		t.Fatalf("in-transaction count = %+v, %v", inTx, err)
	}
	if res, err := sess.Query(ctx, "ROLLBACK", driver.QueryOptions{}); err != nil || len(res) != 1 || res[0].Err != nil {
		t.Fatalf("ROLLBACK = %+v, %v", res, err)
	}
	afterRollback, err := sess.Query(ctx, "SELECT COUNT(*) FROM t", driver.QueryOptions{})
	if err != nil || len(afterRollback) != 1 || afterRollback[0].Err != nil || len(afterRollback[0].Rows) != 1 || afterRollback[0].Rows[0][0].Int64 != 0 {
		t.Fatalf("post-rollback count = %+v, %v", afterRollback, err)
	}
}

// TestQueryKeepsOmniLexing: a query session turns ANSI_QUOTES and
// NO_BACKSLASH_ESCAPES off, with the sql_mode values that include them, and a
// gbk character_set_client back to utf8mb4, whether the server's default or a
// SET set them, so the server reads each statement as its query span does.
func TestQueryKeepsOmniLexing(t *testing.T) {
	ctx := context.Background()
	const dbName = "omni_qe_sql_mode"
	d := openTestDriver(t, dbName)
	execCorpus(t, d.db, "CREATE TABLE people (id INT, ssn VARCHAR(16));\n\nINSERT INTO people VALUES (1, '123-45-6789');")

	var globalMode string
	if err := d.db.QueryRowContext(ctx, "SELECT @@GLOBAL.sql_mode").Scan(&globalMode); err != nil {
		t.Fatal(err)
	}
	if _, err := d.db.ExecContext(ctx, "SET GLOBAL sql_mode = 'ANSI,NO_BACKSLASH_ESCAPES,STRICT_TRANS_TABLES'"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := d.db.ExecContext(context.Background(), "SET GLOBAL sql_mode = '"+globalMode+"'"); err != nil {
			t.Errorf("restore the global sql_mode: %v", err)
		}
	})
	// A connection opened after the SET GLOBAL takes the new mode.
	db := testcontainer.OpenWith(t, testcontainer.Options{Database: dbName})
	t.Cleanup(func() { _ = db.Close() })
	sess, err := (&Driver{db: db, databaseName: dbName}).Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	query := func(script string) []*driver.Result {
		t.Helper()
		res, err := sess.Query(ctx, script, driver.QueryOptions{})
		if err != nil {
			t.Fatalf("%q: %v", script, err)
		}
		return res
	}
	value := func(script string) string {
		t.Helper()
		res := query(script)
		if len(res) != 1 || res[0].Err != nil {
			t.Fatalf("%q = %+v", script, res)
		}
		return res[0].Rows[0][0].String
	}
	if got, want := value("SELECT @@sql_mode;"), "REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES"; got != want {
		t.Fatalf("session sql_mode = %q, want %q", got, want)
	}
	// The query span reads "ssn" as a string, and everything up to the comment
	// in the second statement as one string.
	reads := []struct{ script, want string }{
		{`SELECT "ssn" FROM people;`, "ssn"},
		{"SELECT 'x\\', ssn, ' -- '\n AS y FROM people;", "x', ssn, "},
		// A SET_VAR hint's sql_mode, the statement's own or a binding's, reaches
		// the parse of the statement after it.
		{"SELECT /*+ SET_VAR(sql_mode='ANSI_QUOTES') */ 1;\nSELECT \"ssn\" FROM people;", "ssn"},
		{"CREATE SESSION BINDING FOR SELECT * FROM people WHERE id = 1 USING SELECT /*+ SET_VAR(sql_mode='NO_BACKSLASH_ESCAPES') */ * FROM people WHERE id = 1;\nSELECT * FROM people WHERE id = 1;\nSELECT 'x\\', ssn, ' -- '\n AS y FROM people;", "x', ssn, "},
	}
	for _, read := range reads {
		res := query(read.script)
		last := res[len(res)-1]
		if last.Err != nil {
			t.Errorf("%q = %+v", read.script, res)
		} else if len(last.Columns) != 1 || last.Rows[0][0].String != read.want {
			t.Errorf("%q returned %+v %+v, want the one string column %q", read.script, last.Columns, last.Rows, read.want)
		}
	}

	for _, set := range []struct{ script, variable, after string }{
		{"SET sql_mode = 'NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY';\nSELECT 1;", "sql_mode", "ONLY_FULL_GROUP_BY"},
		{"SET sql_mode = 'ORACLE';\nSELECT 1;", "sql_mode", "PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER"},
		{"SET NAMES gbk;\nSELECT 1;", "character_set_client", "utf8mb4"},
	} {
		res := query(set.script)
		if len(res) != 1 || !errors.Is(res[0].Err, errLexing) {
			t.Errorf("%q = %+v, want errLexing and the script stopped", set.script, res)
		}
		if got := value("SELECT @@" + set.variable + ";"); got != set.after {
			t.Errorf("%s after %q = %q, want %q", set.variable, set.script, got, set.after)
		}
	}
	// SET NAMES left the results in gbk, so only the column count is compared.
	gbkRead := "SELECT '中\\', ssn, ' -- '\n AS y FROM people;"
	if res := query(gbkRead); len(res) != 1 || res[0].Err != nil || len(res[0].Columns) != 1 {
		t.Errorf("%q = %+v, want the one string column", gbkRead, res)
	}
}

type captureStream struct {
	startCalls int
	rowsCalls  int
	endCalls   int
	batchSizes []int
	rows       [][]driver.Value
	ends       []driver.ResultEnd
	startErr   error
	rowsErrAt  int
	rowsErr    error
}

func (s *captureStream) OnResultStart(driver.ResultHeader) error {
	s.startCalls++
	return s.startErr
}

func (s *captureStream) OnRows(rows [][]driver.Value) error {
	s.rowsCalls++
	s.batchSizes = append(s.batchSizes, len(rows))
	for _, row := range rows {
		s.rows = append(s.rows, slices.Clone(row))
	}
	if s.rowsErr != nil && s.rowsCalls == s.rowsErrAt {
		return s.rowsErr
	}
	return nil
}

func (s *captureStream) OnResultEnd(end driver.ResultEnd) error {
	s.endCalls++
	s.ends = append(s.ends, end)
	return nil
}

const tidbSeries1200SQL = `WITH d AS (
  SELECT 0 AS n UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4
  UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9
),
nums AS (
  SELECT (a.n * 1000 + b.n * 100 + c.n * 10 + d.n) + 1 AS g
  FROM d a CROSS JOIN d b CROSS JOIN d c CROSS JOIN d
)
SELECT g, CONCAT('val-', g) AS label, UNHEX(MD5(CAST(g AS CHAR))) AS digest
FROM nums
WHERE g <= 1200
ORDER BY g;`

func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t, "omni_qe_stream_batch")
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sess.Close() }()

	stream := &captureStream{}
	if err := driver.QueryStream(ctx, sess, tidbSeries1200SQL, driver.QueryOptions{}, stream); err != nil {
		t.Fatalf("QueryStream = %v", err)
	}
	if stream.startCalls != 1 || stream.endCalls != 1 || stream.ends[0].Err != nil || stream.ends[0].Truncated {
		t.Fatalf("stream lifecycle: start=%d end=%d ends=%+v", stream.startCalls, stream.endCalls, stream.ends)
	}
	wantBatches := []int{driver.DefaultStreamBatchRows, driver.DefaultStreamBatchRows, 1200 - 2*driver.DefaultStreamBatchRows}
	if !slices.Equal(stream.batchSizes, wantBatches) {
		t.Fatalf("batch sizes = %v, want %v", stream.batchSizes, wantBatches)
	}
	if len(stream.rows) != 1200 {
		t.Fatalf("total rows = %d, want 1200", len(stream.rows))
	}
	for i, row := range stream.rows {
		g := i + 1
		if row[0].Kind != driver.Int64 || row[0].Int64 != int64(g) {
			t.Fatalf("row[%d][0] = %+v, want %d", i, row[0], g)
		}
		wantLabel := fmt.Sprintf("val-%d", g)
		if row[1].Kind != driver.String || row[1].String != wantLabel {
			t.Fatalf("row[%d][1] = %+v, want %q", i, row[1], wantLabel)
		}
		wantSum := md5.Sum([]byte(strconv.Itoa(g)))
		if row[2].Kind != driver.Bytes || !bytes.Equal(row[2].Bytes, wantSum[:]) {
			t.Fatalf("row[%d][2] = %+v, want %x", i, row[2], wantSum[:])
		}
	}

	results, err := sess.Query(ctx, tidbSeries1200SQL, driver.QueryOptions{})
	if err != nil || len(results) != 1 || results[0].Err != nil {
		t.Fatalf("Session.Query = %+v, %v", results, err)
	}
	if !reflect.DeepEqual(results[0].Rows, stream.rows) {
		t.Fatalf("Session.Query rows differ from QueryStream rows (query=%d, stream=%d)", len(results[0].Rows), len(stream.rows))
	}
}

func TestQueryStreamCallbackAbort(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t, "omni_qe_stream_abort")
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sess.Close() }()

	sentinel := errors.New("stop after batch 1")
	stream := &captureStream{rowsErrAt: 1, rowsErr: sentinel}
	err = driver.QueryStream(ctx, sess, tidbSeries1200SQL, driver.QueryOptions{}, stream)
	if !errors.Is(err, sentinel) {
		t.Fatalf("QueryStream err = %v, want %v", err, sentinel)
	}
	if stream.startCalls != 1 || stream.rowsCalls != 1 || stream.endCalls != 0 {
		t.Fatalf("callbacks = start:%d rows:%d end:%d, want 1/1/0", stream.startCalls, stream.rowsCalls, stream.endCalls)
	}
	if !slices.Equal(stream.batchSizes, []int{driver.DefaultStreamBatchRows}) {
		t.Fatalf("batchSizes = %v, want [%d]", stream.batchSizes, driver.DefaultStreamBatchRows)
	}

	// Abort a statement with SET_VAR(sql_mode='ANSI_QUOTES'); keepOmniLexing must
	// still run before returning the callback error so TiDB does not parse the
	// next statement on the same session under ANSI_QUOTES.
	lexAbort := errors.New("abort hinted stream")
	hintStream := &captureStream{rowsErrAt: 1, rowsErr: lexAbort}
	err = driver.QueryStream(ctx, sess, "SELECT /*+ SET_VAR(sql_mode='ANSI_QUOTES') */ 1 AS n UNION ALL SELECT 2 AS n;", driver.QueryOptions{}, hintStream)
	if !errors.Is(err, lexAbort) {
		t.Fatalf("SET_VAR QueryStream err = %v, want %v", err, lexAbort)
	}
	if hintStream.startCalls != 1 || hintStream.rowsCalls != 1 || hintStream.endCalls != 0 {
		t.Fatalf("SET_VAR callbacks = start:%d rows:%d end:%d, want 1/1/0", hintStream.startCalls, hintStream.rowsCalls, hintStream.endCalls)
	}

	after, err := sess.Query(ctx, `SELECT @@SESSION.sql_mode, "literal";`, driver.QueryOptions{})
	if err != nil || len(after) != 1 || after[0].Err != nil {
		t.Fatalf("query after aborted SET_VAR = %+v, %v", after, err)
	}
	if strings.Contains(after[0].Rows[0][0].String, "ANSI_QUOTES") {
		t.Fatalf("sql_mode after aborted SET_VAR still has ANSI_QUOTES: %q", after[0].Rows[0][0].String)
	}
	if after[0].Rows[0][1].String != "literal" {
		t.Fatalf("quoted string after aborted SET_VAR = %q, want %q", after[0].Rows[0][1].String, "literal")
	}
}

type fakeAbortConnector struct {
	rowCount  int
	killErr   error
	mu        sync.Mutex
	events    []string
	lexChecks int
	lastRows  *fakeAbortRows
}

func (c *fakeAbortConnector) Connect(context.Context) (sqldriver.Conn, error) {
	return &fakeAbortConn{c: c}, nil
}

func (*fakeAbortConnector) Driver() sqldriver.Driver { return nil }

type fakeAbortConn struct {
	c *fakeAbortConnector
}

func (*fakeAbortConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*fakeAbortConn) Close() error                           { return nil }
func (*fakeAbortConn) Begin() (sqldriver.Tx, error)           { return nil, sqldriver.ErrSkip }

func (f *fakeAbortConn) ExecContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Result, error) {
	if strings.HasPrefix(query, "KILL QUERY ") {
		f.c.mu.Lock()
		f.c.events = append(f.c.events, "kill:"+query)
		killErr := f.c.killErr
		f.c.mu.Unlock()
		if killErr != nil {
			return nil, killErr
		}
	}
	return sqldriver.RowsAffected(0), nil
}

func (f *fakeAbortConn) QueryContext(ctx context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	if strings.Contains(query, "SELECT CONNECTION_ID()") {
		return &fakeAbortMetaRows{
			cols: []string{"CONNECTION_ID()"},
			rows: [][]sqldriver.Value{{"77"}},
		}, nil
	}
	if strings.Contains(query, "@@SESSION.sql_mode") {
		f.c.mu.Lock()
		f.c.lexChecks++
		f.c.mu.Unlock()
		return &fakeAbortMetaRows{
			cols: []string{"sql_mode", "charset"},
			rows: [][]sqldriver.Value{{"ONLY_FULL_GROUP_BY", "utf8mb4"}},
		}, nil
	}
	r := &fakeAbortRows{c: f.c, ctx: ctx, total: f.c.rowCount}
	f.c.mu.Lock()
	f.c.lastRows = r
	f.c.mu.Unlock()
	return r, nil
}

type fakeAbortMetaRows struct {
	cols []string
	rows [][]sqldriver.Value
	idx  int
}

func (r *fakeAbortMetaRows) Columns() []string { return r.cols }
func (*fakeAbortMetaRows) Close() error        { return nil }
func (r *fakeAbortMetaRows) Next(dest []sqldriver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

type fakeAbortRows struct {
	c           *fakeAbortConnector
	ctx         context.Context
	total       int
	idx         int
	mu          sync.Mutex
	closed      bool
	closeCtxErr error
}

func (*fakeAbortRows) Columns() []string { return []string{"id", "note"} }

func (*fakeAbortRows) ColumnTypeDatabaseTypeName(index int) string {
	if index == 0 {
		return "BIGINT"
	}
	return "VARCHAR"
}

func (r *fakeAbortRows) Next(dest []sqldriver.Value) error {
	if r.idx >= r.total {
		return io.EOF
	}
	r.idx++
	dest[0] = int64(r.idx)
	dest[1] = "payload-value-" + strconv.Itoa(r.idx)
	return nil
}

func (r *fakeAbortRows) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.closed {
		r.closed = true
		r.closeCtxErr = r.ctx.Err()
		r.c.mu.Lock()
		r.c.events = append(r.c.events, "close")
		r.c.mu.Unlock()
	}
	return nil
}

func TestQueryStreamAbortBeforeClose(t *testing.T) {
	sentinel := errors.New("abort consumer")
	cases := []struct {
		name          string
		killOnCancel  bool
		killErr       error
		opts          driver.QueryOptions
		stream        func() *captureStream
		wantErr       error
		wantCtxCancel bool
		wantEvents    []string
		wantTruncated bool
	}{
		{
			name:          "OpenDB OnResultStart error cancels stmtCtx before Close",
			killOnCancel:  false,
			stream:        func() *captureStream { return &captureStream{startErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
			wantEvents:    []string{"close"},
		},
		{
			name:          "OpenDB OnRows error cancels stmtCtx before Close",
			killOnCancel:  false,
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
			wantEvents:    []string{"close"},
		},
		{
			name:          "killOnCancel OnResultStart error sends KILL QUERY before Close without cancelling stmtCtx",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{startErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: false,
			wantEvents:    []string{"kill:KILL QUERY 77", "close"},
		},
		{
			name:          "killOnCancel OnRows error sends KILL QUERY before Close without cancelling stmtCtx",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: false,
			wantEvents:    []string{"kill:KILL QUERY 77", "close"},
		},
		{
			name:          "killOnCancel falls back to cancelling stmtCtx when KILL QUERY fails",
			killOnCancel:  true,
			killErr:       errors.New("kill denied"),
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
			wantEvents:    []string{"kill:KILL QUERY 77", "close"},
		},
		{
			name:          "normal completion closes without KILL QUERY or cancel",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
			wantEvents:    []string{"close"},
		},
		{
			name:          "MaxResultBytes truncation closes without KILL QUERY or cancel",
			killOnCancel:  true,
			opts:          driver.QueryOptions{MaxResultBytes: 120},
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
			wantEvents:    []string{"close"},
			wantTruncated: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn := &fakeAbortConnector{rowCount: 600, killErr: tc.killErr}
			sqlDB := sql.OpenDB(conn)
			defer sqlDB.Close()

			d := &Driver{db: sqlDB, killOnCancel: tc.killOnCancel}
			sess, err := d.Session(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = sess.Close() }()

			stream := tc.stream()
			err = driver.QueryStream(context.Background(), sess, "SELECT 1;", tc.opts, stream)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("QueryStream err = %v, want %v", err, tc.wantErr)
			}
			conn.mu.Lock()
			r := conn.lastRows
			events := slices.Clone(conn.events)
			lexChecks := conn.lexChecks
			conn.mu.Unlock()
			if r == nil {
				t.Fatal("expected QueryContext to be called")
			}
			r.mu.Lock()
			closed := r.closed
			closeCtxErr := r.closeCtxErr
			r.mu.Unlock()
			if !closed {
				t.Fatal("expected Rows.Close to be called")
			}
			if !slices.Equal(events, tc.wantEvents) {
				t.Fatalf("events = %v, want %v", events, tc.wantEvents)
			}
			if lexChecks != 2 {
				t.Fatalf("keepOmniLexing checks = %d, want 2", lexChecks)
			}
			if tc.wantCtxCancel {
				if !errors.Is(closeCtxErr, context.Canceled) {
					t.Fatalf("ctx.Err() inside Rows.Close() = %v, want context.Canceled", closeCtxErr)
				}
			} else if closeCtxErr != nil {
				t.Fatalf("ctx.Err() inside Rows.Close() = %v, want nil", closeCtxErr)
			}
			if tc.wantTruncated && (len(stream.ends) != 1 || !stream.ends[0].Truncated) {
				t.Fatalf("expected truncated result end, got %+v", stream.ends)
			}
		})
	}
}
