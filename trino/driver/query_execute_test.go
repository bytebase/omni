package driver

import (
	"bytes"
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	trinoanalysis "github.com/bytebase/omni/trino/analysis"
)

// TestQuery runs scripts through a session and holds what each statement
// returned: its columns, rows, affected rows and error.
func TestQuery(t *testing.T) {
	ctx := context.Background()

	t.Run("types", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, `SELECT
			CAST(42 AS INTEGER) AS c_integer,
			CAST(42 AS BIGINT) AS c_bigint,
			true AS c_boolean,
			CAST('hi' AS VARCHAR) AS c_varchar,
			CAST('ab' AS CHAR(5)) AS c_char,
			CAST(1.25 AS DECIMAL(5,2)) AS c_decimal,
			CAST(1.5 AS REAL) AS c_real,
			CAST(2.5 AS DOUBLE) AS c_double,
			DATE '2026-01-02' AS c_date,
			TIME '12:34:56.789' AS c_time,
			TIME '12:34:56 +02:00' AS c_time_tz,
			TIMESTAMP '2026-01-02 12:34:56' AS c_timestamp,
			CAST('2026-01-02 12:34:56.123 +02:00' AS TIMESTAMP(3) WITH TIME ZONE) AS c_timestamp_tz,
			X'0102' AS c_varbinary,
			X'' AS c_varbinary_empty,
			UUID '12151fd2-7586-11e9-8f9e-2a86e4085a59' AS c_uuid,
			CAST('10.0.0.1' AS IPADDRESS) AS c_ipaddress,
			INTERVAL '1' DAY AS c_interval,
			CAST('{"a":1}' AS JSON) AS c_json,
			CAST(NULL AS VARCHAR) AS c_null;`, driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		result := results[0]
		wantColumns := []driver.Column{
			{Name: "c_integer", TypeName: "INTEGER"},
			{Name: "c_bigint", TypeName: "BIGINT"},
			{Name: "c_boolean", TypeName: "BOOLEAN"},
			{Name: "c_varchar", TypeName: "VARCHAR"},
			{Name: "c_char", TypeName: "CHAR"},
			{Name: "c_decimal", TypeName: "DECIMAL"},
			{Name: "c_real", TypeName: "REAL"},
			{Name: "c_double", TypeName: "DOUBLE"},
			{Name: "c_date", TypeName: "DATE"},
			{Name: "c_time", TypeName: "TIME"},
			{Name: "c_time_tz", TypeName: "TIME WITH TIME ZONE"},
			{Name: "c_timestamp", TypeName: "TIMESTAMP"},
			{Name: "c_timestamp_tz", TypeName: "TIMESTAMP WITH TIME ZONE"},
			{Name: "c_varbinary", TypeName: "VARBINARY"},
			{Name: "c_varbinary_empty", TypeName: "VARBINARY"},
			{Name: "c_uuid", TypeName: "UUID"},
			{Name: "c_ipaddress", TypeName: "IPADDRESS"},
			{Name: "c_interval", TypeName: "INTERVAL DAY TO SECOND"},
			{Name: "c_json", TypeName: "JSON"},
			{Name: "c_null", TypeName: "VARCHAR"},
		}
		if diff := cmp.Diff(wantColumns, result.Columns); diff != "" {
			t.Errorf("columns (-want +got):\n%s", diff)
		}
		if len(result.Rows) != 1 {
			t.Fatalf("rows = %d, want 1", len(result.Rows))
		}
		wantRow := []driver.Value{
			{Kind: driver.Int64, Int64: 42},
			{Kind: driver.Int64, Int64: 42},
			{Kind: driver.Bool, Bool: true},
			{Kind: driver.String, String: "hi"},
			{Kind: driver.String, String: "ab   "},
			{Kind: driver.String, String: "1.25"},
			{Kind: driver.Float64, Float64: 1.5},
			{Kind: driver.Float64, Float64: 2.5},
			{Kind: driver.String, String: "2026-01-02"},
			{Kind: driver.String, String: "12:34:56.789"},
			{Kind: driver.String, String: "12:34:56+02:00"},
			{Kind: driver.Timestamp, Time: time.Date(2026, 1, 2, 12, 34, 56, 0, time.UTC), Precision: 0},
			{Kind: driver.TimestampTZ, Time: time.Date(2026, 1, 2, 12, 34, 56, 123000000, time.FixedZone("", 2*60*60)), Precision: 3},
			{Kind: driver.Bytes, Bytes: []byte{1, 2}},
			{Kind: driver.Bytes, Bytes: []byte{}},
			{Kind: driver.String, String: "12151fd2-7586-11e9-8f9e-2a86e4085a59"},
			{Kind: driver.String, String: "10.0.0.1"},
			{Kind: driver.String, String: "1 00:00:00.000"},
			{Kind: driver.String, String: `"{\"a\":1}"`},
			{Kind: driver.Null},
		}
		if diff := cmp.Diff(wantRow, result.Rows[0]); diff != "" {
			t.Errorf("row (-want +got):\n%s", diff)
		}
		if result.AffectedRows != nil {
			t.Errorf("AffectedRows = %d, want nil for a result set", *result.AffectedRows)
		}
		if !strings.HasPrefix(result.Statement, "SELECT") {
			t.Errorf("Statement = %q", result.Statement)
		}
	})

	t.Run("a comment ending at a carriage return", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "-- note\rSELECT 1", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if results[0].AffectedRows != nil || len(results[0].Rows) != 1 {
			t.Fatalf("result = %+v, want the row-returning path", results[0])
		}
	})

	t.Run("change and query statements", func(t *testing.T) {
		d := openDriver(t)
		mustExec(t, d, "CREATE SCHEMA memory.omni_query;\nCREATE TABLE memory.omni_query.items (id integer, note varchar);")
		session := openSession(t, d)
		results, err := session.Query(ctx, "INSERT INTO memory.omni_query.items VALUES (1, 'a');\nINSERT INTO memory.omni_query.items VALUES (2, 'b');\nSELECT id, note FROM memory.omni_query.items ORDER BY id;", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 3 {
			t.Fatalf("results = %d, want 3", len(results))
		}
		for i, result := range results[:2] {
			if result.Err != nil {
				t.Fatalf("statement %d: %v", i, result.Err)
			}
			if result.AffectedRows == nil || *result.AffectedRows != 1 {
				t.Errorf("statement %d affected %v, want 1", i, result.AffectedRows)
			}
			if len(result.Columns) != 0 || len(result.Rows) != 0 {
				t.Errorf("statement %d returned a result set: %+v", i, result)
			}
		}
		last := results[2]
		if last.Err != nil {
			t.Fatal(last.Err)
		}
		if last.AffectedRows != nil {
			t.Errorf("SELECT reported affected rows %d", *last.AffectedRows)
		}
		want := [][]driver.Value{
			{{Kind: driver.Int64, Int64: 1}, {Kind: driver.String, String: "a"}},
			{{Kind: driver.Int64, Int64: 2}, {Kind: driver.String, String: "b"}},
		}
		if diff := cmp.Diff(want, last.Rows); diff != "" {
			t.Errorf("rows (-want +got):\n%s", diff)
		}
	})

	t.Run("a statement that states no count reports 0", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, `CREATE SCHEMA memory.omni_query_count;
CREATE TABLE memory.omni_query_count.plain (id integer);
CREATE TABLE memory.omni_query_count.ctas AS SELECT x FROM UNNEST(SEQUENCE(1, 3)) AS t(x);
SET SESSION query_max_run_time = '1m';`, driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 4 {
			t.Fatalf("results = %d, want 4", len(results))
		}
		for _, i := range []int{0, 1, 3} {
			if results[i].Err != nil {
				t.Fatalf("statement %d: %v", i, results[i].Err)
			}
			if results[i].AffectedRows == nil || *results[i].AffectedRows != 0 {
				t.Errorf("statement %d affected %v, want 0: %s", i, results[i].AffectedRows, results[i].Statement)
			}
		}
		// CREATE TABLE AS copies rows, and Trino states that count even though
		// the statement is DDL.
		if results[2].Err != nil {
			t.Fatal(results[2].Err)
		}
		if results[2].AffectedRows == nil || *results[2].AffectedRows != 3 {
			t.Errorf("CREATE TABLE AS affected %v, want 3", results[2].AffectedRows)
		}
	})

	t.Run("failure stops the script", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "SELECT 1;\nSELECT * FROM memory.default.no_such_table;\nSELECT 2;", driver.QueryOptions{})
		if err != nil {
			t.Fatalf("Query returned a script error: %v", err)
		}
		if len(results) != 2 {
			t.Fatalf("results = %d, want 2 (the script stops at the failure)", len(results))
		}
		if results[0].Err != nil {
			t.Fatalf("first statement failed: %v", results[0].Err)
		}
		if results[1].Err == nil {
			t.Fatal("second statement reported no error")
		}
		if !strings.Contains(results[1].Err.Error(), "does not exist") {
			t.Errorf("error = %v, want the server's table-not-found error", results[1].Err)
		}
	})

	t.Run("limit", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "SELECT x FROM UNNEST(SEQUENCE(1, 5)) AS t(x);\nSELECT x FROM UNNEST(SEQUENCE(1, 5)) AS t(x) LIMIT 3;", driver.QueryOptions{Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 2 {
			t.Fatalf("results = %d", len(results))
		}
		if !strings.HasSuffix(results[0].Statement, " LIMIT 2") {
			t.Errorf("Statement = %q, want the limit appended", results[0].Statement)
		}
		if len(results[0].Rows) != 2 {
			t.Errorf("rows = %d, want 2", len(results[0].Rows))
		}
		if strings.Contains(results[1].Statement, "LIMIT 2") {
			t.Errorf("Statement = %q, want the caller's own LIMIT kept", results[1].Statement)
		}
		if len(results[1].Rows) != 3 {
			t.Errorf("rows = %d, want 3", len(results[1].Rows))
		}
	})

	t.Run("limit goes before a trailing comment", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "SELECT x FROM UNNEST(SEQUENCE(1, 5)) AS t(x) -- note", driver.QueryOptions{Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if !strings.Contains(results[0].Statement, " LIMIT 2 -- note") {
			t.Errorf("Statement = %q, want the limit before the trailing comment", results[0].Statement)
		}
		if len(results[0].Rows) != 2 {
			t.Errorf("rows = %d, want 2", len(results[0].Rows))
		}
	})

	t.Run("explain", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		for _, tc := range []struct {
			name       string
			format     analysis.ExplainFormat
			wantPrefix string
		}{
			{"text", analysis.ExplainFormatText, "EXPLAIN SELECT"},
			{"json", analysis.ExplainFormatJSON, "EXPLAIN (FORMAT JSON) SELECT"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				results, err := session.Query(ctx, "SELECT 1", driver.QueryOptions{Explain: true, ExplainFormat: tc.format, Limit: 10})
				if err != nil {
					t.Fatal(err)
				}
				if len(results) != 1 || results[0].Err != nil {
					t.Fatalf("results = %+v", results)
				}
				if !strings.HasPrefix(results[0].Statement, tc.wantPrefix) {
					t.Errorf("Statement = %q, want prefix %q", results[0].Statement, tc.wantPrefix)
				}
				if strings.Contains(results[0].Statement, "LIMIT") {
					t.Errorf("Statement = %q, want no limit rewrite on a plan", results[0].Statement)
				}
				if len(results[0].Rows) == 0 {
					t.Error("the plan returned no rows")
				}
				if results[0].Plan == nil || results[0].Plan.Format != tc.format.String() || results[0].Plan.Executed || results[0].Plan.Content != "" {
					t.Errorf("Plan = %+v, want a %s plan in the rows that did not run the statement", results[0].Plan, tc.format)
				}
			})
		}
	})

	t.Run("explain analyze is refused", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "EXPLAIN ANALYZE SELECT 1", driver.QueryOptions{Explain: true})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err == nil {
			t.Fatalf("results = %+v, want one failed result", results)
		}
		if !strings.Contains(results[0].Err.Error(), "EXPLAIN ANALYZE executes the statement it plans") {
			t.Errorf("error = %v", results[0].Err)
		}
	})

	t.Run("schema", func(t *testing.T) {
		d := openDriver(t)
		mustExec(t, d, "CREATE SCHEMA memory.omni_query_scoped;\nCREATE TABLE memory.omni_query_scoped.scoped (id integer);\nINSERT INTO memory.omni_query_scoped.scoped VALUES (7);")
		session := openSession(t, d)
		results, err := session.Query(ctx, "SELECT id FROM scoped", driver.QueryOptions{Schema: "omni_query_scoped"})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if diff := cmp.Diff([][]driver.Value{{{Kind: driver.Int64, Int64: 7}}}, results[0].Rows); diff != "" {
			t.Errorf("rows (-want +got):\n%s", diff)
		}
	})

	t.Run("a leading comment does not change the statement kind", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "-- a comment\n/* another */ SELECT 1", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if results[0].AffectedRows != nil {
			t.Fatalf("the statement ran as a change script: %+v", results[0])
		}
		if len(results[0].Rows) != 1 {
			t.Fatalf("rows = %d, want 1", len(results[0].Rows))
		}
	})

	t.Run("the SELECT family returns rows", func(t *testing.T) {
		d := openDriver(t)
		mustExec(t, d, "CREATE SCHEMA memory.omni_query_family;\nCREATE TABLE memory.omni_query_family.items (id integer, note varchar);\nINSERT INTO memory.omni_query_family.items VALUES (1, 'a'), (2, 'b');")
		session := openSession(t, d)
		for _, tc := range []struct {
			name, script string
			wantRows     int
		}{
			{"WITH", "WITH t AS (SELECT 1 AS x) SELECT * FROM t", 1},
			{"TABLE", "TABLE memory.omni_query_family.items", 2},
			{"VALUES", "VALUES 1, 2", 2},
			{"parenthesized", "(SELECT 1)", 1},
			{"DESC", "DESC memory.omni_query_family.items", 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				results, err := session.Query(ctx, tc.script, driver.QueryOptions{})
				if err != nil {
					t.Fatal(err)
				}
				if len(results) != 1 || results[0].Err != nil {
					t.Fatalf("results = %+v", results)
				}
				if results[0].AffectedRows != nil {
					t.Fatalf("the statement ran as a change script: %+v", results[0])
				}
				if len(results[0].Rows) != tc.wantRows {
					t.Errorf("rows = %d, want %d", len(results[0].Rows), tc.wantRows)
				}
			})
		}
	})

	t.Run("SHOW takes no limit rewrite", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "SHOW SCHEMAS", driver.QueryOptions{Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if results[0].Statement != "SHOW SCHEMAS" {
			t.Errorf("Statement = %q, want it untouched", results[0].Statement)
		}
		if len(results[0].Rows) == 0 {
			t.Error("SHOW SCHEMAS returned no rows")
		}
	})

	t.Run("a user EXPLAIN plans the same statement", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "EXPLAIN SELECT 1", driver.QueryOptions{Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if strings.Contains(results[0].Statement, "LIMIT") {
			t.Errorf("Statement = %q, want the plan of the statement as written", results[0].Statement)
		}
	})

	t.Run("the limit is measured by tokens", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		for _, tc := range []struct {
			name, script string
			wantRows     int
			wantContains string
			wantAbsent   string
		}{
			{"a literal LIMIT does not suppress the cap", "SELECT ' LIMIT ' AS v FROM UNNEST(SEQUENCE(1, 5)) AS t(x)", 2, " LIMIT 2", ""},
			{"a LIMIT on its own line is respected", "SELECT x FROM UNNEST(SEQUENCE(1, 5)) AS t(x) LIMIT\n3", 3, "LIMIT\n3", " LIMIT 2"},
			{"a nested LIMIT does not suppress the cap", "SELECT (SELECT 1 LIMIT 1) AS v", 1, " LIMIT 2", ""},
			{"a column named limit does not suppress the cap", "SELECT t.limit FROM (VALUES 1, 2, 3) AS t(limit)", 2, " LIMIT 2", ""},
			{"LIMIT ALL is the caller's own cap", "SELECT x FROM UNNEST(SEQUENCE(1, 5)) AS t(x) LIMIT ALL", 5, "LIMIT ALL", " LIMIT 2"},
			{"FETCH FIRST is the caller's own cap", "SELECT x FROM UNNEST(SEQUENCE(1, 5)) AS t(x) FETCH FIRST 2 ROWS ONLY", 2, "FETCH FIRST 2 ROWS ONLY", " LIMIT 2"},
			// UNION CORRESPONDING is read now: its own clause survives, and a
			// statement without one gets the caller's cap.
			{"a UNION CORRESPONDING statement keeps its own cap", "SELECT 1 AS x UNION CORRESPONDING SELECT 1 AS x LIMIT 1", 1, "LIMIT 1", " LIMIT 2"},
			{"a UNION CORRESPONDING statement without a cap gets the caller's cap", "SELECT 1 AS x UNION CORRESPONDING SELECT 1 AS x", 1, " LIMIT 2", ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				results, err := session.Query(ctx, tc.script, driver.QueryOptions{Limit: 2})
				if err != nil {
					t.Fatal(err)
				}
				if len(results) != 1 || results[0].Err != nil {
					t.Fatalf("results = %+v", results)
				}
				if tc.wantContains != "" && !strings.Contains(results[0].Statement, tc.wantContains) {
					t.Errorf("Statement = %q, want %q", results[0].Statement, tc.wantContains)
				}
				if tc.wantAbsent != "" && strings.Contains(results[0].Statement, tc.wantAbsent) {
					t.Errorf("Statement = %q, want no %q", results[0].Statement, tc.wantAbsent)
				}
				if len(results[0].Rows) != tc.wantRows {
					t.Errorf("rows = %d, want %d", len(results[0].Rows), tc.wantRows)
				}
			})
		}
	})

	t.Run("the limit follows a top-level OFFSET", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "SELECT x FROM UNNEST(SEQUENCE(1, 5)) AS t(x) OFFSET 1", driver.QueryOptions{Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		// Trino's grammar puts OFFSET before LIMIT.
		if !strings.Contains(results[0].Statement, " OFFSET 1 LIMIT 2") {
			t.Errorf("Statement = %q, want the limit after OFFSET", results[0].Statement)
		}
		want := [][]driver.Value{{{Kind: driver.Int64, Int64: 2}}, {{Kind: driver.Int64, Int64: 3}}}
		if diff := cmp.Diff(want, results[0].Rows); diff != "" {
			t.Errorf("rows (-want +got):\n%s", diff)
		}
	})

	t.Run("an exact DECIMAL keeps its value", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "SELECT CAST('9007199254740993' AS DECIMAL(16,0)) AS v", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		want := [][]driver.Value{{{Kind: driver.String, String: "9007199254740993"}}}
		if diff := cmp.Diff(want, results[0].Rows); diff != "" {
			t.Errorf("rows (-want +got):\n%s", diff)
		}
	})

	t.Run("result size cap", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)
		results, err := session.Query(ctx, "SELECT x FROM UNNEST(SEQUENCE(1, 100)) AS t(x)", driver.QueryOptions{MaxResultBytes: 100})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if !results[0].Truncated {
			t.Fatal("Truncated = false, want the cap to stop the read")
		}
		if len(results[0].Rows) == 0 || len(results[0].Rows) >= 100 {
			t.Errorf("rows = %d, want some but not all", len(results[0].Rows))
		}
	})

	t.Run("ping", func(t *testing.T) {
		d := openDriver(t)
		if err := d.Ping(ctx); err != nil {
			t.Fatal(err)
		}
	})
}

// TestDescribeExplain holds what a statement's plan says about itself, which a
// plan of a tapeless statement (the timings EXPLAIN ANALYZE prints move between
// runs) can only be read from the text.
func TestDescribeExplain(t *testing.T) {
	for _, tc := range []struct {
		statement, format string
		executed, ok      bool
	}{
		{statement: "SELECT 1"},
		{statement: "EXPLAIN SELECT 1", format: "TEXT", ok: true},
		{statement: "EXPLAIN (FORMAT JSON) SELECT 1", format: "JSON", ok: true},
		{statement: "EXPLAIN (FORMAT GRAPHVIZ) SELECT 1", format: "GRAPHVIZ", ok: true},
		{statement: "EXPLAIN (TYPE DISTRIBUTED) SELECT 1", format: "TEXT", ok: true},
		{statement: "EXPLAIN (TYPE IO) SELECT 1", format: "JSON", ok: true},
		{statement: "EXPLAIN (TYPE IO, FORMAT TEXT) SELECT 1", format: "TEXT", ok: true},
		{statement: "EXPLAIN (TYPE VALIDATE) SELECT 1"},
		{statement: "EXPLAIN ANALYZE SELECT 1", format: "TEXT", executed: true, ok: true},
		{statement: "explain analyze verbose select 1", format: "TEXT", executed: true, ok: true},
	} {
		plan := describeExplain(tc.statement)
		switch {
		case !tc.ok && plan != nil:
			t.Errorf("%q = %+v, want no plan", tc.statement, plan)
		case tc.ok && plan == nil:
			t.Errorf("%q = no plan, want %s", tc.statement, tc.format)
		case tc.ok && (plan.Format != tc.format || plan.Executed != tc.executed || plan.Content != ""):
			t.Errorf("%q = %+v, want %s executed=%v", tc.statement, plan, tc.format, tc.executed)
		}
	}
}

// TestExecute runs change scripts and holds what each step reported.
func TestExecute(t *testing.T) {
	ctx := context.Background()

	t.Run("counts and steps", func(t *testing.T) {
		d := openDriver(t)
		mustExec(t, d, "CREATE SCHEMA memory.omni_execute;\nCREATE TABLE memory.omni_execute.items (id integer, note varchar);")
		log := &stepLogger{}
		script := "INSERT INTO memory.omni_execute.items VALUES (1, 'a');\n\nINSERT INTO memory.omni_execute.items VALUES (2, 'b');"
		affected, err := d.Execute(ctx, script, driver.ExecuteOptions{Log: log})
		if err != nil {
			t.Fatal(err)
		}
		if affected != 2 {
			t.Errorf("affected = %d, want 2", affected)
		}
		first, second := "INSERT INTO memory.omni_execute.items VALUES (1, 'a');", "INSERT INTO memory.omni_execute.items VALUES (2, 'b');"
		secondStart := len(first) + 2
		wantSteps := []string{
			fmt.Sprintf("exec[0:%d]", len(first)-1), "resp:1:[1]",
			fmt.Sprintf("exec[%d:%d]", secondStart, secondStart+len(second)-1), "resp:1:[1]",
		}
		if !slices.Equal(log.steps, wantSteps) {
			t.Errorf("steps = %v, want %v", log.steps, wantSteps)
		}
		for i, command := range log.commands {
			if script[command.ByteStart:command.ByteEnd] != command.Text {
				t.Errorf("command %d range [%d:%d] does not hold its text", i, command.ByteStart, command.ByteEnd)
			}
		}
	})

	t.Run("failure keeps the rows before it", func(t *testing.T) {
		d := openDriver(t)
		mustExec(t, d, "CREATE SCHEMA memory.omni_execute_failure;\nCREATE TABLE memory.omni_execute_failure.items (id integer);")
		log := &stepLogger{}
		affected, err := d.Execute(ctx, "INSERT INTO memory.omni_execute_failure.items VALUES (1);\nINSERT INTO memory.omni_execute_failure.missing VALUES (2);", driver.ExecuteOptions{Log: log})
		if err == nil || !strings.Contains(err.Error(), "failed to execute statement") {
			t.Fatalf("err = %v, want the wrapped execute failure", err)
		}
		if affected != 1 {
			t.Errorf("affected = %d, want the first statement's row", affected)
		}
		if len(log.responses) != 2 || log.responses[1].err == nil {
			t.Errorf("responses = %+v, want the second carrying the error", log.responses)
		}
		if !strings.Contains(log.responses[1].err.Error(), "does not exist") {
			t.Errorf("logged error = %v, want the server's error", log.responses[1].err)
		}
	})

	t.Run("transaction mode is ignored", func(t *testing.T) {
		d := openDriver(t)
		mustExec(t, d, "CREATE SCHEMA memory.omni_execute_tx;\nCREATE TABLE memory.omni_execute_tx.items (id integer);")
		log := &stepLogger{}
		if _, err := d.Execute(ctx, "INSERT INTO memory.omni_execute_tx.items VALUES (1)", driver.ExecuteOptions{
			Transaction: driver.Transactional,
			Isolation:   driver.Serializable,
			Log:         log,
		}); err != nil {
			t.Fatal(err)
		}
		for _, step := range log.steps {
			if strings.HasPrefix(step, "tx:") {
				t.Errorf("steps = %v, want no transaction control", log.steps)
			}
		}
	})

	t.Run("empty script", func(t *testing.T) {
		d := openDriver(t)
		log := &stepLogger{}
		affected, err := d.Execute(ctx, ";;\n-- nothing\n;", driver.ExecuteOptions{Log: log})
		if err != nil || affected != 0 {
			t.Fatalf("Execute = (%d, %v)", affected, err)
		}
		if len(log.steps) != 0 {
			t.Errorf("steps = %v, want none", log.steps)
		}
	})
}

func openSession(t *testing.T, d *Driver) driver.Session {
	t.Helper()
	session, err := d.Session(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

// stepLogger records what Execute reports, in order.
type stepLogger struct {
	steps     []string
	commands  []driver.Command
	responses []stepResponse
}

type stepResponse struct {
	affected  int64
	perResult []int64
	err       error
}

func (l *stepLogger) CommandExecute(command driver.Command) {
	l.commands = append(l.commands, command)
	l.steps = append(l.steps, fmt.Sprintf("exec[%d:%d]", command.ByteStart, command.ByteEnd))
}

func (l *stepLogger) CommandResponse(affected int64, perResult []int64, err error) {
	l.responses = append(l.responses, stepResponse{affected: affected, perResult: perResult, err: err})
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

func (l *stepLogger) Retry(err error, attempt, max int) {
	l.steps = append(l.steps, fmt.Sprintf("retry:%d/%d", attempt, max))
}

func TestWithFunctionRowCapAndExplain(t *testing.T) {
	const baseSQL = "WITH FUNCTION f(x bigint) RETURNS bigint RETURN x + 1 SELECT f(1)"

	if !returnsRows(baseSQL) {
		t.Errorf("returnsRows(%q) = false, want true", baseSQL)
	}
	if !limitable(baseSQL) {
		t.Errorf("limitable(%q) = false, want true", baseSQL)
	}
	if got := applyLimit(baseSQL, 10); got != baseSQL+" LIMIT 10" {
		t.Errorf("applyLimit(%q, 10) = %q, want %q", baseSQL, got, baseSQL+" LIMIT 10")
	}
	if got := applyLimit(baseSQL+" -- note", 10); got != baseSQL+" LIMIT 10 -- note" {
		t.Errorf("applyLimit with trailing comment = %q", got)
	}
	for _, capped := range []string{
		baseSQL + " LIMIT 3",
		baseSQL + " FETCH FIRST 2 ROWS ONLY",
	} {
		hasCap, known := rowCap(capped)
		if !known || !hasCap {
			t.Errorf("rowCap(%q) = (%v, %v), want (true, true)", capped, hasCap, known)
		}
		if got := applyLimit(capped, 10); got != capped {
			t.Errorf("applyLimit(%q, 10) = %q, want unchanged", capped, got)
		}
	}

	if limitable("EXPLAIN " + baseSQL) {
		t.Errorf("limitable(EXPLAIN ...) = true, want false")
	}
	if limitable("EXPLAIN ANALYZE " + baseSQL) {
		t.Errorf("limitable(EXPLAIN ANALYZE ...) = true, want false")
	}

	explained, err := trinoanalysis.Engine.Explain(baseSQL, analysis.ExplainFormatJSON)
	if err != nil {
		t.Fatalf("Explain: %v", err)
	}
	if explained != "EXPLAIN (FORMAT JSON) "+baseSQL {
		t.Errorf("Explain = %q", explained)
	}
	reexplained, err := trinoanalysis.Engine.Explain("EXPLAIN "+baseSQL, analysis.ExplainFormatText)
	if err != nil {
		t.Fatalf("Explain(EXPLAIN ...): %v", err)
	}
	if reexplained != "EXPLAIN "+baseSQL {
		t.Errorf("Explain(EXPLAIN ...) = %q", reexplained)
	}
	if _, err := trinoanalysis.Engine.Explain("EXPLAIN ANALYZE "+baseSQL, analysis.ExplainFormatText); err == nil {
		t.Errorf("Explain(EXPLAIN ANALYZE ...) succeeded, want error")
	}
}

// TestSessionStateAndTemporalVariants pins that a Session preserves SET SESSION
// across separate Query calls and that temporal precision/null variants decode
// consistently.
func TestSessionStateAndTemporalVariants(t *testing.T) {
	ctx := context.Background()

	t.Run("session persists SET SESSION across Query calls", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)

		results, err := session.Query(ctx, "SET SESSION query_max_run_time = '1m'", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("SET SESSION results = %+v", results)
		}

		results, err = session.Query(ctx, "SHOW SESSION LIKE 'query_max_run_time'", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil || len(results[0].Rows) != 1 {
			t.Fatalf("SHOW SESSION results = %+v", results)
		}
		if got := results[0].Rows[0][1].String; got != "1m" {
			t.Errorf("query_max_run_time = %q, want 1m", got)
		}
	})

	t.Run("temporal precision and null variants", func(t *testing.T) {
		d := openDriver(t)
		session := openSession(t, d)

		results, err := session.Query(ctx, `SELECT
			TIME '12:34:56' AS c_time_sec,
			TIME '12:34:56.789 +02:00' AS c_time_tz_ms,
			TIMESTAMP '2026-01-02 12:34:56.789' AS c_timestamp_ms,
			TIMESTAMP '2026-01-02 12:34:56 +02:00' AS c_timestamp_tz_sec,
			CAST(NULL AS DATE) AS c_null_date;`, driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		wantColumns := []driver.Column{
			{Name: "c_time_sec", TypeName: "TIME"},
			{Name: "c_time_tz_ms", TypeName: "TIME WITH TIME ZONE"},
			{Name: "c_timestamp_ms", TypeName: "TIMESTAMP"},
			{Name: "c_timestamp_tz_sec", TypeName: "TIMESTAMP WITH TIME ZONE"},
			{Name: "c_null_date", TypeName: "DATE"},
		}
		if diff := cmp.Diff(wantColumns, results[0].Columns); diff != "" {
			t.Errorf("columns (-want +got):\n%s", diff)
		}
		if len(results[0].Rows) != 1 {
			t.Fatalf("rows = %d, want 1", len(results[0].Rows))
		}
		wantRow := []driver.Value{
			{Kind: driver.String, String: "12:34:56"},
			{Kind: driver.String, String: "12:34:56.789+02:00"},
			{Kind: driver.Timestamp, Time: time.Date(2026, 1, 2, 12, 34, 56, 789000000, time.UTC), Precision: 3},
			{Kind: driver.TimestampTZ, Time: time.Date(2026, 1, 2, 12, 34, 56, 0, time.FixedZone("", 2*60*60)), Precision: 0},
			{Kind: driver.Null},
		}
		if diff := cmp.Diff(wantRow, results[0].Rows[0]); diff != "" {
			t.Errorf("row (-want +got):\n%s", diff)
		}
	})
}

// TestQueryOutOfRangeTimestamps pins that a timestamp google.protobuf.Timestamp
// cannot hold comes back as the server's own text for it.
func TestQueryOutOfRangeTimestamps(t *testing.T) {
	d := openDriver(t)
	session := openSession(t, d)

	results, err := session.Query(context.Background(), `SELECT
		TIMESTAMP '0000-01-01 00:00:00', CAST(TIMESTAMP '0000-01-01 00:00:00' AS varchar),
		TIMESTAMP '0000-06-15 10:00:00.120 UTC', CAST(TIMESTAMP '0000-06-15 10:00:00.120 UTC' AS varchar),
		TIMESTAMP '0001-01-01 00:00:00 +14:00', CAST(TIMESTAMP '0001-01-01 00:00:00 +14:00' AS varchar),
		TIMESTAMP '-0001-01-01 10:00:00', CAST(TIMESTAMP '-0001-01-01 10:00:00' AS varchar),
		TIMESTAMP '12345-01-01 10:00:00.5', CAST(TIMESTAMP '12345-01-01 10:00:00.5' AS varchar),
		TIMESTAMP '-0001-06-15 10:00:00 UTC', CAST(TIMESTAMP '-0001-06-15 10:00:00 UTC' AS varchar),
		TIMESTAMP '12345-06-15 10:00:00 -02:30', CAST(TIMESTAMP '12345-06-15 10:00:00 -02:30' AS varchar),
		TIMESTAMP '0001-01-01 14:00:00 +14:00'`, driver.QueryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Err != nil || len(results[0].Rows) != 1 {
		t.Fatalf("results = %+v", results)
	}
	row := results[0].Rows[0]
	for i := 0; i < 14; i += 2 {
		if row[i].Kind != driver.String || row[i].String != row[i+1].String {
			t.Errorf("column %d = %+v, want the string %q", i, row[i], row[i+1].String)
		}
	}
	if row[14].Kind != driver.TimestampTZ {
		t.Errorf("an instant in year 1 UTC = %+v, want a TimestampTZ", row[14])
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

func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	d := openDriver(t)
	sess := openSession(t, d)

	const querySQL = `SELECT n, 'val-' || CAST(n AS VARCHAR), to_utf8('bin-' || CAST(n AS VARCHAR)) FROM UNNEST(sequence(1, 1200)) AS t(n) ORDER BY n`
	stream := &captureStream{}
	if err := driver.QueryStream(ctx, sess, querySQL, driver.QueryOptions{}, stream); err != nil {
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
		n := i + 1
		if row[0].Kind != driver.Int64 || row[0].Int64 != int64(n) {
			t.Fatalf("row[%d][0] = %+v, want %d", i, row[0], n)
		}
		wantLabel := fmt.Sprintf("val-%d", n)
		if row[1].Kind != driver.String || row[1].String != wantLabel {
			t.Fatalf("row[%d][1] = %+v, want %q", i, row[1], wantLabel)
		}
		wantBin := []byte(fmt.Sprintf("bin-%d", n))
		if row[2].Kind != driver.Bytes || !bytes.Equal(row[2].Bytes, wantBin) {
			t.Fatalf("row[%d][2] = %+v, want %q", i, row[2], wantBin)
		}
	}

	results, err := sess.Query(ctx, querySQL, driver.QueryOptions{})
	if err != nil || len(results) != 1 || results[0].Err != nil {
		t.Fatalf("Session.Query = %+v, %v", results, err)
	}
	if !reflect.DeepEqual(results[0].Rows, stream.rows) {
		t.Fatalf("Session.Query rows differ from QueryStream rows (query=%d, stream=%d)", len(results[0].Rows), len(stream.rows))
	}
}

func TestQueryStreamCallbackAbort(t *testing.T) {
	ctx := context.Background()
	d := openDriver(t)
	sess := openSession(t, d)

	sentinel := errors.New("stop after batch 1")
	stream := &captureStream{rowsErrAt: 1, rowsErr: sentinel}
	err := driver.QueryStream(ctx, sess, "SELECT n, 'val-' || CAST(n AS VARCHAR) FROM UNNEST(sequence(1, 1200)) AS t(n) ORDER BY n", driver.QueryOptions{}, stream)
	if !errors.Is(err, sentinel) {
		t.Fatalf("QueryStream err = %v, want %v", err, sentinel)
	}
	if stream.startCalls != 1 || stream.rowsCalls != 1 || stream.endCalls != 0 {
		t.Fatalf("callbacks = start:%d rows:%d end:%d, want 1/1/0", stream.startCalls, stream.rowsCalls, stream.endCalls)
	}
	if !slices.Equal(stream.batchSizes, []int{driver.DefaultStreamBatchRows}) {
		t.Fatalf("batchSizes = %v, want [%d]", stream.batchSizes, driver.DefaultStreamBatchRows)
	}
}

type fakeAbortConnector struct {
	rowCount int
	mu       sync.Mutex
	lastRows *fakeAbortRows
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

func (f *fakeAbortConn) QueryContext(ctx context.Context, _ string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	r := &fakeAbortRows{ctx: ctx, total: f.c.rowCount}
	f.c.mu.Lock()
	f.c.lastRows = r
	f.c.mu.Unlock()
	return r, nil
}

type fakeAbortRows struct {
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
	}
	return nil
}

func TestQueryStreamCancelsStatementBeforeClose(t *testing.T) {
	sentinel := errors.New("abort consumer")
	cases := []struct {
		name          string
		opts          driver.QueryOptions
		stream        func() *captureStream
		wantErr       error
		wantCtxCancel bool
		wantTruncated bool
	}{
		{
			name:          "OnResultStart error cancels before Close",
			stream:        func() *captureStream { return &captureStream{startErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
		},
		{
			name:          "OnRows error cancels before Close",
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
		},
		{
			name:          "normal completion does not cancel before Close",
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
		},
		{
			name:          "MaxResultBytes truncation does not cancel before Close",
			opts:          driver.QueryOptions{MaxResultBytes: 120},
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
			wantTruncated: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn := &fakeAbortConnector{rowCount: 600}
			sqlDB := sql.OpenDB(conn)
			defer sqlDB.Close()

			d := &Driver{db: sqlDB}
			sess, err := d.Session(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer sess.Close()

			stream := tc.stream()
			err = driver.QueryStream(context.Background(), sess, "SELECT 1", tc.opts, stream)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("QueryStream err = %v, want %v", err, tc.wantErr)
			}
			conn.mu.Lock()
			r := conn.lastRows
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
