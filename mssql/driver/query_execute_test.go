package driver

import (
	"bytes"
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"time"

	gomssqldb "github.com/microsoft/go-mssqldb"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/mssql/parser"
)

func quoteIdent(name string) string {
	return "[" + strings.ReplaceAll(name, "]", "]]") + "]"
}

type stepLogger struct {
	steps []string
}

func (l *stepLogger) CommandExecute(command driver.Command) {
	l.steps = append(l.steps, fmt.Sprintf("exec[%d:%d]", command.ByteStart, command.ByteEnd))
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

func TestQuery(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	execCorpus(t, d.db, `
CREATE TABLE q_items (id INT PRIMARY KEY, note NVARCHAR(100), bin VARBINARY(16), flag BIT, amount DECIMAL(10,2), uid UNIQUEIDENTIFIER, created DATETIME2(3), offset_at DATETIMEOFFSET(0));
INSERT INTO q_items VALUES (1, N'a', 0x01, 1, 1.50, 'A0EEBC99-9C0B-4EF8-BB6D-6BB9BD380A11', '2026-03-04 05:06:07.891', '2026-03-04 05:06:07.891 +02:00');
INSERT INTO q_items VALUES (2, N'b', NULL, 0, 2.50, NULL, NULL, NULL);
INSERT INTO q_items VALUES (3, N'c', 0x, 1, 3.50, NULL, NULL, NULL);
GO
CREATE PROCEDURE q_sp_items AS
BEGIN
	SELECT id, note FROM q_items WHERE id = 1;
	SELECT COUNT(*) AS n FROM q_items;
END;
`)

	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	// One statement per type, then a row read back.
	results, err := sess.Query(ctx, `SELECT
		42 AS i,
		3.5 AS f,
		N'hello' AS s,
		CAST(1 AS BIT) AS b,
		CAST(0 AS BIT) AS b0,
		CAST(12.3400 AS DECIMAL(10,4)) AS num,
		CAST('A0EEBC99-9C0B-4EF8-BB6D-6BB9BD380A11' AS UNIQUEIDENTIFIER) AS uid,
		CAST(0xDEADBEEF AS VARBINARY(4)) AS bin,
		CAST(0x AS VARBINARY(4)) AS empty_bin,
		CAST('12:34:56' AS TIME) AS t,
		CAST('2026-03-04' AS DATE) AS dt,
		CAST('2026-03-04 05:06:07.891' AS DATETIME2(3)) AS ts,
		CAST('2026-03-04 05:06:07 +02:00' AS DATETIMEOFFSET(0)) AS tstz,
		NULL AS nul;`, driver.QueryOptions{})
	if err != nil || len(results) != 1 || results[0].Err != nil {
		var detail error
		if len(results) == 1 {
			detail = results[0].Err
		}
		t.Fatalf("types query = %v, %v", detail, err)
	}
	row := results[0].Rows[0]
	if row[0].Int64 != 42 || row[2].String != "hello" {
		t.Errorf("scalars = %+v", row[:3])
	}
	// BIT is shown as 1/0.
	if row[3].Int64 != 1 || row[4].Int64 != 0 {
		t.Errorf("bits = %v %v", row[3], row[4])
	}
	if row[5].String != "12.3400" {
		t.Errorf("decimal = %q", row[5].String)
	}
	if !strings.EqualFold(row[6].String, "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11") {
		t.Errorf("uniqueidentifier = %q", row[6].String)
	}
	if !bytes.Equal(row[7].Bytes, []byte{0xde, 0xad, 0xbe, 0xef}) {
		t.Errorf("varbinary = %x", row[7].Bytes)
	}
	if row[8].Kind != driver.Bytes || len(row[8].Bytes) != 0 {
		t.Errorf("empty varbinary = %+v", row[8])
	}
	if row[9].String != "12:34:56" || row[10].String != "2026-03-04" {
		t.Errorf("time/date = %q %q", row[9].String, row[10].String)
	}
	if row[11].Kind != driver.Timestamp {
		t.Errorf("datetime2 = %+v", row[11])
	}
	if _, offset := row[12].Time.Zone(); row[12].Kind != driver.TimestampTZ || offset != 7200 {
		t.Errorf("datetimeoffset = %+v (offset %d), want TimestampTZ with offset 7200", row[12], offset)
	}
	if row[13].Kind != driver.Null {
		t.Errorf("null = %+v", row[13])
	}

	// The limit rewrite caps a SELECT and leaves a batch's statements in order.
	limited, err := sess.Query(ctx, "SELECT id FROM q_items ORDER BY id;", driver.QueryOptions{Limit: 2})
	if err != nil || len(limited) != 1 || len(limited[0].Rows) != 2 {
		t.Fatalf("limit query = %+v, %v", limited, err)
	}

	// A row-count statement reports affected rows rather than a result set.
	inserted, err := sess.Query(ctx, "INSERT INTO q_items (id, note, flag) VALUES (4, N'd', 1);", driver.QueryOptions{})
	if err != nil || len(inserted) != 1 || inserted[0].AffectedRows == nil || *inserted[0].AffectedRows != 1 {
		t.Fatalf("insert result = %+v, %v", inserted, err)
	}

	// A procedure's result sets are returned, in order, after the statements'.
	procedure, err := sess.Query(ctx, "EXEC q_sp_items;", driver.QueryOptions{})
	if err != nil || len(procedure) != 2 {
		t.Fatalf("procedure results = %+v, %v", procedure, err)
	}

	// Every statement of a batch keeps its text, including one that reports
	// neither rows nor a count: a caller shows each result beside its statement.
	texts, err := sess.Query(ctx, "SET NOCOUNT OFF;\nSELECT 1 AS one;", driver.QueryOptions{})
	if err != nil || len(texts) != 2 || texts[0].Err != nil || texts[1].Err != nil {
		t.Fatalf("statement texts = %+v, %v", texts, err)
	}
	if texts[0].Statement != "SET NOCOUNT OFF;" || texts[1].Statement != "\nSELECT 1 AS one;" {
		t.Errorf("statement texts = %q, %q", texts[0].Statement, texts[1].Statement)
	}

	// A procedure's further result sets come after every statement's result of
	// the script, not after those of the procedure's own batch, so a caller
	// pairing results with the request's statements keeps its order.
	acrossBatches, err := sess.Query(ctx, "EXEC q_sp_items;\nGO\nSELECT 1 AS one;", driver.QueryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(acrossBatches) != 3 {
		t.Fatalf("across batches = %d results, want 3", len(acrossBatches))
	}
	if acrossBatches[1].Statement != "SELECT 1 AS one;" || acrossBatches[2].Statement != "EXEC q_sp_items;" {
		t.Errorf("across batches = %q, %q, %q", acrossBatches[0].Statement, acrossBatches[1].Statement, acrossBatches[2].Statement)
	}
	if len(acrossBatches[2].Rows) != 1 || len(acrossBatches[2].Rows[0]) != 1 {
		t.Errorf("the procedure's further result set = %+v, want its COUNT", acrossBatches[2].Rows)
	}

	// A limit caps a statement the rewrite cannot reach, such as a procedure
	// call's result sets.
	limitedExec, err := sess.Query(ctx, "EXEC('SELECT TOP 200 name FROM sys.all_objects');", driver.QueryOptions{Limit: 2})
	if err != nil || len(limitedExec) != 1 || limitedExec[0].Err != nil {
		t.Fatalf("limited procedure = %+v, %v", limitedExec, err)
	}
	if len(limitedExec[0].Rows) != 2 {
		t.Errorf("limited procedure kept %d rows, want 2", len(limitedExec[0].Rows))
	}
	// A capped result set is read to its end, so the next one still arrives.
	limitedSets, err := sess.Query(ctx, "EXEC('SELECT TOP 200 name FROM sys.all_objects; SELECT 7 AS n;');", driver.QueryOptions{Limit: 2})
	if err != nil || len(limitedSets) != 2 {
		t.Fatalf("limited procedure sets = %+v, %v", limitedSets, err)
	}
	if len(limitedSets[0].Rows) != 2 || len(limitedSets[1].Rows) != 1 {
		t.Errorf("limited procedure sets kept %d and %d rows, want 2 and 1", len(limitedSets[0].Rows), len(limitedSets[1].Rows))
	}

	// With masking on, rows the statement does not trace to columns are withheld.
	withheld, err := sess.Query(ctx, "EXEC q_sp_items;", driver.QueryOptions{MaskingEnabled: true})
	if err != nil || len(withheld) != 2 {
		t.Fatalf("masked procedure results = %+v, %v", withheld, err)
	}
	for _, result := range withheld {
		if len(result.Rows) != 0 || result.Err == nil {
			t.Errorf("masked result kept rows: %+v", result)
		}
	}

	// Withholding a procedure's rows is not a statement failure: the batches
	// after it still run.
	maskedAcrossBatches, err := sess.Query(ctx, "EXEC q_sp_items;\nGO\nSELECT 1 AS one;", driver.QueryOptions{MaskingEnabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(maskedAcrossBatches) != 3 {
		t.Fatalf("masked across batches = %d results, want 3", len(maskedAcrossBatches))
	}
	if maskedAcrossBatches[1].Err != nil || maskedAcrossBatches[1].Rows == nil {
		t.Errorf("the statement after the masked procedure = %+v, want its rows", maskedAcrossBatches[1])
	}
	if maskedAcrossBatches[2].Err == nil || maskedAcrossBatches[2].Rows != nil {
		t.Errorf("the procedure's further result set = %+v, want it withheld", maskedAcrossBatches[2])
	}

	// The plan the server prints is the result of an explain request.
	plan, err := sess.Query(ctx, "SELECT note FROM q_items WHERE id > 1;", driver.QueryOptions{Explain: true})
	if err != nil || len(plan) != 1 || plan[0].Err != nil || len(plan[0].Columns) == 0 {
		t.Fatalf("explain = %+v, %v", plan, err)
	}
	physicalOpIndex := -1
	for i, column := range plan[0].Columns {
		if column.Name == "PhysicalOp" {
			physicalOpIndex = i
		}
	}
	if physicalOpIndex < 0 {
		t.Fatalf("explain plan has no PhysicalOp column: %+v", plan[0].Columns)
	}
	if plan[0].Plan == nil || plan[0].Plan.Format != "TEXT" || plan[0].Plan.Executed || plan[0].Plan.Content != "" {
		t.Errorf("tabular plan = %+v, want a TEXT plan in the rows that did not run the statement", plan[0].Plan)
	}
	var physicalOps []string
	for _, row := range plan[0].Rows {
		if op := row[physicalOpIndex].String; op != "" {
			physicalOps = append(physicalOps, op)
		}
	}
	if len(physicalOps) == 0 {
		t.Errorf("explain plan names no operator: %+v", plan[0].Rows)
	}
	xmlPlan, err := sess.Query(ctx, "SELECT note FROM q_items WHERE id > 1;", driver.QueryOptions{Explain: true, ExplainFormat: analysis.ExplainFormatXML})
	if err != nil || len(xmlPlan) != 1 || xmlPlan[0].Err != nil || len(xmlPlan[0].Rows) != 1 {
		t.Fatalf("xml explain = %+v, %v", xmlPlan, err)
	}
	if !strings.Contains(xmlPlan[0].Rows[0][0].String, "ShowPlanXML") {
		t.Errorf("xml plan = %q", xmlPlan[0].Rows[0][0].String)
	}
	if xmlPlan[0].Plan == nil || xmlPlan[0].Plan.Format != "XML" {
		t.Errorf("xml plan metadata = %+v, want XML", xmlPlan[0].Plan)
	}

	// A batch keeps what SQL Server scopes to it: a DECLARE'd variable holds
	// across the batch's statements, which one request carries.
	scoped, err := sess.Query(ctx, "DECLARE @id int = 1;\nSELECT @id AS id;", driver.QueryOptions{})
	if err != nil || len(scoped) != 2 || scoped[1].Err != nil || scoped[1].Rows[0][0].Int64 != 1 {
		t.Fatalf("batch-scoped variable = %+v, %v", scoped, err)
	}

	// A lone failing statement reports the error as its result, with every
	// message the server sent.
	errorResults, err := sess.Query(ctx, "SELECT * FROM q_missing_table;", driver.QueryOptions{})
	if err != nil || len(errorResults) != 1 || errorResults[0].Err == nil {
		t.Fatalf("error result = %+v, %v", errorResults, err)
	}
	if text := errorResults[0].Err.Error(); !strings.Contains(text, "Msg 208") || !strings.Contains(text, "q_missing_table") {
		t.Errorf("error text = %q, want SQL Server's 208 and the object's name", text)
	}

	// A failing statement ends the script: the batch after it does not run.
	failScript, err := sess.Query(ctx, "SELECT * FROM q_missing_table;\nGO\nDELETE FROM q_items WHERE id = 1;", driver.QueryOptions{})
	if err != nil || len(failScript) != 1 || failScript[0].Err == nil {
		t.Fatalf("failing script = %+v, %v", failScript, err)
	}
	var serverError gomssqldb.Error
	if !errors.As(failScript[0].Err, &serverError) || serverError.Number != 208 {
		t.Fatalf("statement error = %v, want SQL Server's 208", failScript[0].Err)
	}
	counted, err := sess.Query(ctx, "SELECT COUNT(*) FROM q_items WHERE id = 1;", driver.QueryOptions{})
	if err != nil || len(counted) != 1 || counted[0].Err != nil || counted[0].Rows[0][0].Int64 != 1 {
		t.Fatalf("the batch after the failure ran: %+v, %v", counted, err)
	}

	// A batch of statements that report no rows answers with columnless results,
	// which still leaves each statement its own result.
	batchy, err := sess.Query(ctx, "CREATE TABLE q_scratch (id INT);\nINSERT INTO q_scratch VALUES (1);", driver.QueryOptions{})
	if err != nil || len(batchy) != 2 || batchy[0].Err != nil || batchy[1].Err != nil {
		t.Fatalf("columnless batch = %+v, %v", batchy, err)
	}
	if batchy[0].AffectedRows == nil || *batchy[0].AffectedRows != 0 || batchy[1].AffectedRows != nil {
		t.Fatalf("columnless batch counts = %v, %v; want 0 for the DDL and none for the INSERT", batchy[0].AffectedRows, batchy[1].AffectedRows)
	}

	// DDL, SET and SELECT @v = ... report no count, and affect 0 rows.
	created, err := sess.Query(ctx, "CREATE TABLE q_archive (id INT, note NVARCHAR(100));", driver.QueryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(created) != 1 || created[0].AffectedRows == nil || *created[0].AffectedRows != 0 {
		t.Fatalf("DDL result = %+v, want 0 affected rows", created)
	}

	// A limit bounds a result set, so it leaves a SELECT ... INTO materialising
	// every row as it would.
	into, err := sess.Query(ctx, "SELECT id, note INTO q_archive2 FROM q_items;", driver.QueryOptions{Limit: 1})
	if err != nil || len(into) != 1 || into[0].Err != nil {
		t.Fatalf("SELECT INTO = %+v, %v", into, err)
	}
	counted2, err := sess.Query(ctx, "SELECT COUNT(*) FROM q_archive2;", driver.QueryOptions{})
	if err != nil || counted2[0].Rows[0][0].Int64 < 2 {
		t.Fatalf("SELECT INTO materialised %+v, %v; want every row", counted2, err)
	}

	// The size cap truncates the statement and the next one still runs.
	truncated, err := sess.Query(ctx, "SELECT id, REPLICATE(N'x', 200) AS payload FROM q_items ORDER BY id;\nSELECT 7 AS after_cap;", driver.QueryOptions{MaxResultBytes: 200})
	if err != nil || len(truncated) != 2 || !truncated[0].Truncated || truncated[1].Rows[0][0].Int64 != 7 {
		t.Fatalf("truncated = %+v, %v", truncated, err)
	}

	// A result set cut off at the size cap does not swallow the next one: the
	// client learns of it only as it reads past the cut set's end.
	cut, err := sess.Query(ctx, "SELECT id FROM q_items ORDER BY id;\nSELECT 9 AS after_cut;", driver.QueryOptions{MaxResultBytes: 1})
	if err != nil || len(cut) != 2 || !cut[0].Truncated || cut[1].Err != nil {
		t.Fatalf("cut result sets = %+v, %v", cut, err)
	}
	if len(cut[1].Rows) != 1 || cut[1].Rows[0][0].Int64 != 9 {
		t.Errorf("the result set after a cut one = %+v", cut[1].Rows)
	}

	// A batch separator splits batches, and a failed statement ends its own.
	batches, err := sess.Query(ctx, "SELECT 1 AS a;\nGO\nSELECT 2 AS b;", driver.QueryOptions{})
	if err != nil || len(batches) != 2 || batches[1].Rows[0][0].Int64 != 2 {
		t.Fatalf("GO batches = %+v, %v", batches, err)
	}

	// A batch of more than one statement yields an empty result for a statement
	// that reports only a count: SQL Server states those in the ReturnMessage
	// message loop, which a tape cannot carry, having no message argument and no
	// ordered counts beside its result sets.
	inserted, err = sess.Query(ctx, "INSERT INTO q_items (id, note, flag) VALUES (5, N'e', 1);\nSELECT 1 AS after_insert;", driver.QueryOptions{})
	if err != nil || len(inserted) != 2 || inserted[0].AffectedRows != nil || inserted[1].Rows[0][0].Int64 != 1 {
		t.Fatalf("batched insert = %+v, %v", inserted, err)
	}

	// A statement the parser cannot read fails the batch before it runs.
	if _, err := sess.Query(ctx, "SELECT FROM WHERE;", driver.QueryOptions{}); err == nil {
		t.Fatal("an unparseable batch should fail")
	}
}

func TestExecute(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	execCorpus(t, d.db, "CREATE TABLE e_items (id INT PRIMARY KEY, note NVARCHAR(64));")

	// Transactional: both batches commit, and every step is reported.
	log := &stepLogger{}
	affected, err := d.Execute(ctx, "INSERT INTO e_items VALUES (1, N'a'), (2, N'b');\nGO\nUPDATE e_items SET note = N'z' WHERE id <= 1;", driver.ExecuteOptions{
		Transaction: driver.Transactional,
		Log:         log,
	})
	if err != nil || affected != 3 {
		t.Fatalf("execute = %d, %v", affected, err)
	}
	wantSteps := []string{
		"tx:BEGIN",
		"exec[0:48]", "resp:2:[2]",
		"exec[52:97]", "resp:1:[1]",
		"tx:COMMIT",
	}
	if !slices.Equal(log.steps, wantSteps) {
		t.Fatalf("steps = %v, want %v", log.steps, wantSteps)
	}

	// A failure rolls the batch back.
	rollback := &stepLogger{}
	if _, err := d.Execute(ctx, "INSERT INTO e_items VALUES (10, N'x');\nGO\nINSERT INTO e_items VALUES (1, N'duplicate');", driver.ExecuteOptions{
		Transaction: driver.Transactional,
		Log:         rollback,
	}); err == nil {
		t.Fatal("expected a duplicate key error")
	}
	if !slices.Contains(rollback.steps, "tx:ROLLBACK") {
		t.Fatalf("steps = %v, want a rollback", rollback.steps)
	}
	var count int
	if err := d.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM e_items WHERE id = 10").Scan(&count); err != nil || count != 0 {
		t.Fatalf("rolled-back row count = %d, %v", count, err)
	}

	// Auto-commit keeps what ran before the failure.
	partial, err := d.Execute(ctx, "INSERT INTO e_items VALUES (20, N'kept');\nGO\nINSERT INTO e_items VALUES (1, N'duplicate');", driver.ExecuteOptions{
		Transaction: driver.AutoCommit,
	})
	if err == nil || partial != 1 {
		t.Fatalf("auto-commit = %d, %v", partial, err)
	}
	if err := d.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM e_items WHERE id = 20").Scan(&count); err != nil || count != 1 {
		t.Fatalf("auto-commit row count = %d, %v", count, err)
	}

	// GO <count> runs the batch that many times.
	repeated, err := d.Execute(ctx, "UPDATE e_items SET note = N'r' WHERE id = 2;\nGO 3", driver.ExecuteOptions{Transaction: driver.AutoCommit})
	if err != nil || repeated != 3 {
		t.Fatalf("GO 3 = %d, %v", repeated, err)
	}

	// CreateDatabase runs the statement as given.
	newDatabase := "omni_created_" + strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
	defer func() {
		_, _ = d.db.ExecContext(context.Background(), "DROP DATABASE IF EXISTS "+quoteIdent(newDatabase))
	}()
	if _, err := d.Execute(ctx, "CREATE DATABASE "+quoteIdent(newDatabase), driver.ExecuteOptions{CreateDatabase: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.SyncInstance(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestCountAffectedRows(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	execCorpus(t, d.db, `
CREATE TABLE c_big (id INT PRIMARY KEY, s_id INT NOT NULL, v INT);
INSERT INTO c_big SELECT TOP 1000 ROW_NUMBER() OVER (ORDER BY (SELECT NULL)), (ROW_NUMBER() OVER (ORDER BY (SELECT NULL)) % 100) + 1, 0 FROM sys.all_objects;
CREATE TABLE c_archive (id INT PRIMARY KEY, s_id INT NOT NULL, v INT);
UPDATE STATISTICS c_big;
`)

	estimated, err := d.CountAffectedRows(ctx, "DELETE FROM c_big WHERE s_id <= 50;")
	if err != nil {
		t.Fatal(err)
	}
	if estimated <= 0 {
		t.Fatalf("estimate = %d, want more than 0", estimated)
	}
	if _, err := d.CountAffectedRows(ctx, "SELECT * FROM app.missing_table;"); err == nil {
		t.Fatal("a missing table should fail its plan")
	}
}

// TestCountAffectedRowsShapes pins SHOWPLAN_ALL row estimates across INSERT
// DEFAULT VALUES, leading comments, predicate narrowing, joins, subqueries,
// INSERT ... SELECT, and MERGE.
func TestCountAffectedRowsShapes(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	execCorpus(t, d.db, `
CREATE TABLE dbo.t (id INT IDENTITY(1,1) PRIMARY KEY, c1 INT NULL);
GO

INSERT INTO dbo.t (c1) VALUES (1),(2),(3),(4),(5);
GO

CREATE TABLE dbo.s (id INT PRIMARY KEY, flag BIT NOT NULL);
CREATE TABLE dbo.big (id INT PRIMARY KEY, s_id INT NOT NULL, v INT NOT NULL);
CREATE TABLE dbo.big_archive (id INT PRIMARY KEY, s_id INT NOT NULL, v INT NOT NULL);
GO

INSERT INTO dbo.s SELECT n, CASE WHEN n <= 10 THEN 1 ELSE 0 END FROM (SELECT TOP (100) ROW_NUMBER() OVER (ORDER BY (SELECT NULL)) AS n FROM sys.all_objects) AS seq;
INSERT INTO dbo.big SELECT n, n % 100 + 1, 0 FROM (SELECT TOP (10000) ROW_NUMBER() OVER (ORDER BY (SELECT NULL)) AS n FROM sys.all_objects AS a CROSS JOIN sys.all_objects AS b) AS seq;
GO

CREATE INDEX big_s_id ON dbo.big (s_id);
CREATE STATISTICS s_flag ON dbo.s (flag);
GO

UPDATE STATISTICS dbo.t WITH FULLSCAN;
UPDATE STATISTICS dbo.s WITH FULLSCAN;
UPDATE STATISTICS dbo.big WITH FULLSCAN;
GO
`)

	t.Run("insert_default_values_estimates_one_row", func(t *testing.T) {
		rows, err := d.CountAffectedRows(ctx, "INSERT INTO dbo.t DEFAULT VALUES;")
		if err != nil {
			t.Fatal(err)
		}
		if rows != 1 {
			t.Errorf("estimate = %d, want 1", rows)
		}
	})

	t.Run("leading_comment_does_not_change_estimate", func(t *testing.T) {
		const update = "UPDATE dbo.t SET c1 = 99 WHERE id = 1;"
		withComment, err := d.CountAffectedRows(ctx, "-- header comment\n"+update)
		if err != nil {
			t.Fatal(err)
		}
		bare, err := d.CountAffectedRows(ctx, update)
		if err != nil {
			t.Fatal(err)
		}
		if withComment != bare {
			t.Errorf("with comment = %d, bare = %d", withComment, bare)
		}
	})

	t.Run("predicate_narrows_the_estimate", func(t *testing.T) {
		rows, err := d.CountAffectedRows(ctx, "UPDATE dbo.t SET c1 = c1 + 1 WHERE id > 2;")
		if err != nil {
			t.Fatal(err)
		}
		if rows != 3 {
			t.Errorf("estimate = %d, want 3", rows)
		}
	})

	for _, tc := range []struct {
		name        string
		statement   string
		changedRows int64
	}{
		{
			name:        "delete_with_predicate",
			statement:   "DELETE FROM dbo.big WHERE s_id <= 3;",
			changedRows: 300,
		},
		{
			name:        "delete_join",
			statement:   "DELETE b FROM dbo.big AS b JOIN dbo.s AS s ON b.s_id = s.id WHERE s.flag = 1;",
			changedRows: 1000,
		},
		{
			name:        "update_from_join",
			statement:   "UPDATE b SET v = 1 FROM dbo.big AS b JOIN dbo.s AS s ON b.s_id = s.id WHERE s.flag = 1;",
			changedRows: 1000,
		},
		{
			name:        "delete_where_in_subquery",
			statement:   "DELETE FROM dbo.big WHERE s_id IN (SELECT id FROM dbo.s WHERE flag = 1);",
			changedRows: 1000,
		},
		{
			name:        "insert_select_with_filter",
			statement:   "INSERT INTO dbo.big_archive SELECT id, s_id, v FROM dbo.big WHERE s_id > 95;",
			changedRows: 500,
		},
		{
			name:        "insert_select_with_join",
			statement:   "INSERT INTO dbo.big_archive SELECT b.id, b.s_id, b.v FROM dbo.big AS b JOIN dbo.s AS s ON b.s_id = s.id WHERE s.flag = 1;",
			changedRows: 1000,
		},
		{
			name: "merge",
			statement: `MERGE dbo.big_archive AS tgt
USING (SELECT b.id, b.s_id, b.v FROM dbo.big AS b JOIN dbo.s AS s ON b.s_id = s.id WHERE s.flag = 1) AS src
ON tgt.id = src.id
WHEN NOT MATCHED THEN INSERT (id, s_id, v) VALUES (src.id, src.s_id, src.v);`,
			changedRows: 1000,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := d.CountAffectedRows(ctx, tc.statement)
			if err != nil {
				t.Fatal(err)
			}
			if rows <= tc.changedRows/2 || rows > tc.changedRows*2 {
				t.Errorf("estimate = %d, want within (%d, %d]", rows, tc.changedRows/2, tc.changedRows*2)
			}
		})
	}
}

// TestClassifyReceiveAndReadText pins that the statements whose rows masking
// cannot trace are marked, so masking withholds them.
func TestClassifyReceiveAndReadText(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want stmtType
	}{
		{"RECEIVE conversation_handle FROM dbo.q;", stmtTypeResultSetGenerating | stmtTypeRowCountGenerating | stmtTypeUntraced},
		{"RECEIVE @h = conversation_handle FROM dbo.q;", stmtTypeRowCountGenerating},
		{"READTEXT t.c @ptr 0 100;", stmtTypeResultSetGenerating | stmtTypeRowCountGenerating | stmtTypeUntraced},
	} {
		list, err := parser.Parse(tc.sql)
		if err != nil || len(list.Items) != 1 {
			t.Fatalf("%q: %v", tc.sql, err)
		}
		got, err := getStmtType(list.Items[0])
		if err != nil {
			t.Fatalf("%q: %v", tc.sql, err)
		}
		if got != tc.want {
			t.Errorf("%q: type = %d, want %d", tc.sql, got, tc.want)
		}
	}
}

// fakeReadErrorConnector answers every query with a result set and then fails
// while the next is read, as SQL Server reports an error in the middle of a
// batch. A tape holds an answer as rows or as an error, so it cannot carry a
// mid-stream failure.
type fakeReadErrorConnector struct{}

func (*fakeReadErrorConnector) Connect(context.Context) (sqldriver.Conn, error) {
	return &fakeReadErrorConn{}, nil
}

func (*fakeReadErrorConnector) Driver() sqldriver.Driver { return nil }

type fakeReadErrorConn struct{}

func (*fakeReadErrorConn) Prepare(string) (sqldriver.Stmt, error) {
	return nil, sqldriver.ErrSkip
}

func (*fakeReadErrorConn) Close() error { return nil }

func (*fakeReadErrorConn) Begin() (sqldriver.Tx, error) {
	return nil, errors.New("the fake connection starts no transaction")
}

func (*fakeReadErrorConn) QueryContext(context.Context, string, []sqldriver.NamedValue) (sqldriver.Rows, error) {
	return &fakeReadErrorRows{}, nil
}

// fakeReadErrorRows answers two result sets; the second reports one row and
// then SQL Server's divide by zero error.
type fakeReadErrorRows struct {
	set, row int
}

func (r *fakeReadErrorRows) Columns() []string {
	if r.set == 0 {
		return []string{"a"}
	}
	return []string{"b"}
}

func (*fakeReadErrorRows) Close() error { return nil }

func (r *fakeReadErrorRows) Next(dest []sqldriver.Value) error {
	switch {
	case r.row == 0:
		r.row = 1
		dest[0] = int64(r.set + 1)
		return nil
	case r.set == 0:
		return io.EOF
	default:
		return gomssqldb.Error{Number: 8134, Class: 16, State: 1, Message: "Divide by zero error encountered.", ServerName: "db.example.com", LineNo: 1}
	}
}

func (r *fakeReadErrorRows) HasNextResultSet() bool { return r.set == 0 }

func (r *fakeReadErrorRows) NextResultSet() error {
	if r.set == 1 {
		return io.EOF
	}
	r.set, r.row = 1, 0
	return nil
}

// TestQueryBatchUnpacksTheErrorItMeetsWhileReadingRows holds a batch's row read
// to the package's error formatting: the text is the server's message block,
// not the client's "mssql: <message> (<number>)" wrapper, and the client's own
// error stays reachable.
func TestQueryBatchUnpacksTheErrorItMeetsWhileReadingRows(t *testing.T) {
	ctx := context.Background()
	db := sql.OpenDB(&fakeReadErrorConnector{})
	defer db.Close()
	sess, err := (&Driver{db: db}).Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	results, err := sess.Query(ctx, "SELECT 1 AS a;\nSELECT 2 AS b;", driver.QueryOptions{})
	if err == nil {
		t.Fatalf("Query = %+v, want the error met while reading the second result set", results)
	}
	const want = "Msg 8134, Level 16, State 1, Server db.example.com, Line 1\nDivide by zero error encountered."
	if got := err.Error(); got != want {
		t.Errorf("error text = %q, want %q", got, want)
	}
	var server gomssqldb.Error
	if !errors.As(err, &server) || server.Number != 8134 {
		t.Errorf("error = %v, want SQL Server's 8134 still reachable", err)
	}
}

// TestClassifySetNoExecOutputAndControlFlow pins statement classification for
// SET NOEXEC/PARSEONLY refusals, DML OUTPUT clauses (with and without INTO),
// and unsupported control flow statements.
func TestClassifySetNoExecOutputAndControlFlow(t *testing.T) {
	for _, tc := range []struct {
		sql     string
		want    stmtType
		wantErr string
	}{
		{sql: "SET NOEXEC ON;", wantErr: "SET NOEXEC is not supported"},
		{sql: "SET ANSI_NULLS, NOEXEC ON;", wantErr: "SET NOEXEC is not supported"},
		{sql: "SET PARSEONLY ON;", wantErr: "SET PARSEONLY is not supported"},
		{sql: "SET NOCOUNT OFF;", want: stmtTypeUnknown},
		{sql: "UPDATE dbo.t SET id = id OUTPUT inserted.id;", want: stmtTypeResultSetGenerating | stmtTypeRowCountGenerating | stmtTypeOutput},
		{sql: "UPDATE dbo.t SET id = id OUTPUT inserted.id INTO dbo.audit;", want: stmtTypeRowCountGenerating},
		{sql: "IF 1 = 1 SELECT 1;", wantErr: "unsupported control flow statement"},
	} {
		list, err := parser.Parse(tc.sql)
		if err != nil || len(list.Items) != 1 {
			t.Fatalf("%q: parse = %d, %v", tc.sql, len(list.Items), err)
		}
		got, err := getStmtType(list.Items[0])
		if tc.wantErr != "" {
			if err == nil || err.Error() != tc.wantErr {
				t.Errorf("%q: err = %v, want %q", tc.sql, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: unexpected err = %v", tc.sql, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%q: type = %d, want %d", tc.sql, got, tc.want)
		}
	}
}

// TestMatchResultsRefusesAmbiguousBatchAndMarksOutputWithheld pins the batch
// matcher's refusal when a procedure call shares a batch with another
// result-producing statement, and its withholding flag on OUTPUT clauses.
func TestMatchResultsRefusesAmbiguousBatchAndMarksOutputWithheld(t *testing.T) {
	_, _, err := matchResults(
		[]string{"EXEC dbo.two_sets;", "SELECT 1 AS one;"},
		[]stmtType{stmtTypeProcedure, stmtTypeResultSetGenerating | stmtTypeRowCountGenerating},
		[]*driver.Result{{Columns: []driver.Column{{Name: "id"}}}, {Columns: []driver.Column{{Name: "s"}}}, {Columns: []driver.Column{{Name: "one"}}}},
	)
	if err == nil || !strings.Contains(err.Error(), "cannot match the batch's result sets to its statements") {
		t.Fatalf("ambiguous batch err = %v, want mismatch error", err)
	}

	results, extras, err := matchResults(
		[]string{"UPDATE dbo.t SET id = id OUTPUT inserted.id;", "SELECT id FROM dbo.t;"},
		[]stmtType{
			stmtTypeResultSetGenerating | stmtTypeRowCountGenerating | stmtTypeOutput,
			stmtTypeResultSetGenerating | stmtTypeRowCountGenerating,
		},
		[]*driver.Result{
			{Columns: []driver.Column{{Name: "id"}}},
			{Columns: []driver.Column{{Name: "id"}}},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(extras) != 0 || len(results) != 2 {
		t.Fatalf("matched = %d results, %d extras", len(results), len(extras))
	}
	if !results[0].withheld || results[1].withheld {
		t.Fatalf("withheld = [%v, %v], want [true, false]", results[0].withheld, results[1].withheld)
	}
}

type fakeBatchConnector struct {
	sentSQL string
	rows    *fakeCountingRows
}

func (c *fakeBatchConnector) Connect(context.Context) (sqldriver.Conn, error) {
	return &fakeBatchConn{parent: c}, nil
}

func (*fakeBatchConnector) Driver() sqldriver.Driver { return nil }

type fakeBatchConn struct{ parent *fakeBatchConnector }

func (*fakeBatchConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*fakeBatchConn) Close() error                           { return nil }
func (*fakeBatchConn) Begin() (sqldriver.Tx, error)           { return nil, errors.New("unused") }

func (c *fakeBatchConn) QueryContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	c.parent.sentSQL = query
	return c.parent.rows, nil
}

type fakeCountingRows struct {
	total   int
	read    int
	payload string
}

func (*fakeCountingRows) Columns() []string                     { return []string{"v"} }
func (*fakeCountingRows) Close() error                          { return nil }
func (*fakeCountingRows) ColumnTypeDatabaseTypeName(int) string { return "VARCHAR" }
func (r *fakeCountingRows) Next(dest []sqldriver.Value) error {
	if r.read >= r.total {
		return io.EOF
	}
	r.read++
	dest[0] = r.payload
	return nil
}

// TestBatchLimitRewriteAndKeptRowSizeCap pins that a multi-statement batch
// records its rewritten TOP statement text and that MaxResultBytes counts only
// the rows kept under Limit rather than rows skipped past it.
func TestBatchLimitRewriteAndKeptRowSizeCap(t *testing.T) {
	ctx := context.Background()

	rows := &fakeCountingRows{total: 2, payload: "ok"}
	connector := &fakeBatchConnector{rows: rows}
	db := sql.OpenDB(connector)
	defer db.Close()
	sess, err := (&Driver{db: db}).Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	results, err := sess.Query(ctx, "SET NOCOUNT OFF;\nSELECT TOP 3 id FROM dbo.t ORDER BY id;", driver.QueryOptions{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d, want 2", len(results))
	}
	if results[0].Statement != "SET NOCOUNT OFF;" {
		t.Errorf("results[0].Statement = %q, want SET NOCOUNT OFF;", results[0].Statement)
	}
	if results[1].Statement != "\nSELECT TOP 2 id FROM dbo.t ORDER BY id;" {
		t.Errorf("results[1].Statement = %q, want rewritten TOP 2 statement", results[1].Statement)
	}
	if !strings.Contains(connector.sentSQL, "SELECT TOP 2 id FROM dbo.t ORDER BY id;") {
		t.Errorf("sent SQL = %q, want TOP 2 rewrite", connector.sentSQL)
	}

	// 200 rows of 100 bytes would far exceed 500 bytes, but Limit keeps only 2
	// rows (~200 bytes), so MaxResultBytes must not truncate the result while
	// still draining the rest of the set.
	manyRows := &fakeCountingRows{total: 200, payload: strings.Repeat("a", 100)}
	capDB := sql.OpenDB(&fakeBatchConnector{rows: manyRows})
	defer capDB.Close()
	sqlRows, err := capDB.QueryContext(ctx, "SELECT v FROM t")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlRows.Close()

	res, err := readRows(sqlRows, 500, 2)
	if err != nil {
		t.Fatal(err)
	}
	if res.Truncated {
		t.Errorf("result was truncated even though kept rows fit under MaxResultBytes")
	}
	if len(res.Rows) != 2 {
		t.Errorf("kept rows = %d, want 2", len(res.Rows))
	}
	if manyRows.read != 200 {
		t.Errorf("drained rows = %d, want all 200", manyRows.read)
	}
}

type fakeTypedConnector struct {
	rows sqldriver.Rows
}

func (c *fakeTypedConnector) Connect(context.Context) (sqldriver.Conn, error) {
	return &fakeTypedConn{rows: c.rows}, nil
}

func (*fakeTypedConnector) Driver() sqldriver.Driver { return nil }

type fakeTypedConn struct{ rows sqldriver.Rows }

func (*fakeTypedConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*fakeTypedConn) Close() error                           { return nil }
func (*fakeTypedConn) Begin() (sqldriver.Tx, error)           { return nil, errors.New("unused") }
func (c *fakeTypedConn) QueryContext(context.Context, string, []sqldriver.NamedValue) (sqldriver.Rows, error) {
	return c.rows, nil
}

type fakeTypedRows struct {
	cols   []string
	types  []string
	scales []int64
	row    []sqldriver.Value
	done   bool
}

func (r *fakeTypedRows) Columns() []string                       { return r.cols }
func (*fakeTypedRows) Close() error                              { return nil }
func (r *fakeTypedRows) ColumnTypeDatabaseTypeName(i int) string { return r.types[i] }
func (r *fakeTypedRows) ColumnTypePrecisionScale(i int) (int64, int64, bool) {
	if r.scales[i] < 0 {
		return 0, 0, false
	}
	return 0, r.scales[i], true
}

func (r *fakeTypedRows) Next(dest []sqldriver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	copy(dest, r.row)
	return nil
}

// TestReadRowsTemporalPrecisionAndOffset pins that readRows preserves
// fractional-seconds precision from ColumnType.DecimalSize for DATETIME2 and
// DATETIMEOFFSET alongside timezone offset and empty binary cells.
func TestReadRowsTemporalPrecisionAndOffset(t *testing.T) {
	ctx := context.Background()
	tz := time.FixedZone("UTC+2", 7200)
	dto := time.Date(2024, 1, 2, 3, 4, 5, 123000000, tz)
	dt2 := time.Date(2024, 1, 2, 3, 4, 5, 120000000, time.UTC)

	typedRows := &fakeTypedRows{
		cols:   []string{"empty_bin", "dto", "dt2"},
		types:  []string{"VARBINARY", "DATETIMEOFFSET", "DATETIME2"},
		scales: []int64{-1, 7, 2},
		row:    []sqldriver.Value{[]byte{}, dto, dt2},
	}
	db := sql.OpenDB(&fakeTypedConnector{rows: typedRows})
	defer db.Close()

	sqlRows, err := db.QueryContext(ctx, "SELECT 1")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlRows.Close()

	res, err := readRows(sqlRows, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || len(res.Rows[0]) != 3 {
		t.Fatalf("rows = %+v", res.Rows)
	}
	row := res.Rows[0]
	if row[0].Kind != driver.Bytes || row[0].Bytes == nil || len(row[0].Bytes) != 0 {
		t.Errorf("empty_bin = %+v, want non-nil empty bytes", row[0])
	}
	if _, offset := row[1].Time.Zone(); row[1].Kind != driver.TimestampTZ || row[1].Precision != 7 || offset != 7200 {
		t.Errorf("dto = %+v (offset %d), want TimestampTZ precision 7 offset 7200", row[1], offset)
	}
	if row[2].Kind != driver.Timestamp || row[2].Precision != 2 {
		t.Errorf("dt2 = %+v, want Timestamp precision 2", row[2])
	}
}
