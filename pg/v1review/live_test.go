package v1review_test

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/pg/ast"
	pgv1review "github.com/bytebase/omni/pg/v1review"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

// plans answers an EXPLAIN of a statement with a plan whose ModifyTable node
// is fed the statement's rows, and refuses any other statement.
func plans(rows map[string]int) *v1reviewtest.Prober {
	return &v1reviewtest.Prober{ProbeFunc: func(_ driver.ProbeOptions, query string) (*driver.Result, error) {
		statement := strings.TrimPrefix(strings.TrimPrefix(query, "EXPLAIN (FORMAT JSON) "), "EXPLAIN ")
		n, ok := rows[statement]
		if !ok {
			return nil, fmt.Errorf("relation in %q does not exist", statement)
		}
		if n < 0 {
			return v1reviewtest.TextRows("Insert on t2  (cost=0.00..17.00 rows=0 width=0)"), nil
		}
		return v1reviewtest.TextRows(fmt.Sprintf(`[{"Plan": {"Node Type": "ModifyTable", "Plan Rows": 0, "Plans": [{"Node Type": "Seq Scan", "Parent Relationship": "Outer", "Plan Rows": %d}]}}]`, n)), nil
	}}
}

func statements(prober *v1reviewtest.Prober) []string {
	var out []string
	for _, p := range prober.Probes {
		out = append(out, p.Statement)
	}
	return out
}

type liveCase struct {
	name    string
	sql     string
	rows    map[string]int
	probes  []string
	code    code.Code
	content string
}

func runLiveCases(t *testing.T, rule v1reviewtest.Rule, cases []liveCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prober := plans(tc.rows)
			advices := newCorpus().ReviewLive(rule, tc.sql, prober.Live())
			if got := statements(prober); !reflect.DeepEqual(got, tc.probes) {
				t.Errorf("probes = %q, want %q", got, tc.probes)
			}
			if tc.content == "" {
				if advices != nil {
					t.Errorf("advice = %+v", advices[0])
				}
				return
			}
			if len(advices) != 1 || advices[0].Code != int(tc.code) || advices[0].Content != tc.content || advices[0].StartPosition.Line != 1 {
				t.Errorf("advice = %+v", advices)
			}
		})
	}
}

func TestAffectedRowLimitLive(t *testing.T) {
	const exceeded = code.StatementAffectedRowExceedsLimit
	runLiveCases(t, v1reviewtest.Rule{Type: "STATEMENT_AFFECTED_ROW_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 1000}}}, []liveCase{
		{"exceeds limit", "UPDATE big SET v = 1 WHERE s_id = 1;", map[string]int{"UPDATE big SET v = 1 WHERE s_id = 1": 3333},
			[]string{"EXPLAIN (FORMAT JSON) UPDATE big SET v = 1 WHERE s_id = 1"}, exceeded,
			`The statement "UPDATE big SET v = 1 WHERE s_id = 1" affected 3333 rows (estimated). The count exceeds 1000.`},
		{"within limit", "DELETE FROM big WHERE id = 1;", map[string]int{"DELETE FROM big WHERE id = 1": 1},
			[]string{"EXPLAIN (FORMAT JSON) DELETE FROM big WHERE id = 1"}, 0, ""},
		{"explain analyze runs the statement it explains", "EXPLAIN (ANALYZE, BUFFERS) DELETE FROM big WHERE s_id <= 50;", map[string]int{"DELETE FROM big WHERE s_id <= 50": 5000},
			[]string{"EXPLAIN (FORMAT JSON) DELETE FROM big WHERE s_id <= 50"}, exceeded,
			`The statement "DELETE FROM big WHERE s_id <= 50" affected 5000 rows (estimated). The count exceeds 1000.`},
		{"refused", "DELETE FROM missing;", nil, []string{"EXPLAIN (FORMAT JSON) DELETE FROM missing"}, exceeded,
			`"DELETE FROM missing" dry runs failed: relation in "DELETE FROM missing" does not exist`},
		{"unreadable plan", "DELETE FROM big;", map[string]int{"DELETE FROM big": -1}, []string{"EXPLAIN (FORMAT JSON) DELETE FROM big"}, code.Internal,
			`failed to get row count for "DELETE FROM big": failed to parse the EXPLAIN (FORMAT JSON) output: invalid character 'I' looking for beginning of value`},
	})
}

func TestInsertRowLimitLive(t *testing.T) {
	const exceeded = code.InsertTooManyRows
	runLiveCases(t, v1reviewtest.Rule{Type: "STATEMENT_INSERT_ROW_LIMIT", Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 100}}}, []liveCase{
		{"exceeds limit", "INSERT INTO t2 SELECT * FROM t;", map[string]int{"INSERT INTO t2 SELECT * FROM t": 1000},
			[]string{"EXPLAIN (FORMAT JSON) INSERT INTO t2 SELECT * FROM t"}, exceeded,
			`The statement "INSERT INTO t2 SELECT * FROM t" inserts 1000 rows. The count exceeds 100.`},
		{"within limit", "INSERT INTO t2 SELECT * FROM t LIMIT 30;", map[string]int{"INSERT INTO t2 SELECT * FROM t LIMIT 30": 30},
			[]string{"EXPLAIN (FORMAT JSON) INSERT INTO t2 SELECT * FROM t LIMIT 30"}, 0, ""},
		{"refused", "INSERT INTO missing SELECT * FROM t;", nil, []string{"EXPLAIN (FORMAT JSON) INSERT INTO missing SELECT * FROM t"}, exceeded,
			`"INSERT INTO missing SELECT * FROM t" dry runs failed: relation in "INSERT INTO missing SELECT * FROM t" does not exist`},
		{"unreadable plan", "INSERT INTO t2 SELECT * FROM t;", map[string]int{"INSERT INTO t2 SELECT * FROM t": -1}, []string{"EXPLAIN (FORMAT JSON) INSERT INTO t2 SELECT * FROM t"}, code.Internal,
			`failed to get row count for "INSERT INTO t2 SELECT * FROM t": failed to parse the EXPLAIN (FORMAT JSON) output: invalid character 'I' looking for beginning of value`},
	})
}

func TestDMLDryRunLive(t *testing.T) {
	const merge = "MERGE INTO t USING s ON t.id = s.id WHEN MATCHED THEN DELETE"
	runLiveCases(t, v1reviewtest.Rule{Type: "STATEMENT_DML_DRY_RUN"}, []liveCase{
		{"insert, update, delete and merge", "INSERT INTO t VALUES (1);\nUPDATE t SET v = 1;\nDELETE FROM t;\n" + merge + ";",
			map[string]int{"INSERT INTO t VALUES (1)": 1, "UPDATE t SET v = 1": 1, "DELETE FROM t": 1, merge: 1},
			[]string{"EXPLAIN INSERT INTO t VALUES (1)", "EXPLAIN UPDATE t SET v = 1", "EXPLAIN DELETE FROM t", "EXPLAIN " + merge}, 0, ""},
		{"data-modifying CTE", "WITH d AS (DELETE FROM t RETURNING *) SELECT count(*) FROM d;", map[string]int{"WITH d AS (DELETE FROM t RETURNING *) SELECT count(*) FROM d": 1},
			[]string{"EXPLAIN WITH d AS (DELETE FROM t RETURNING *) SELECT count(*) FROM d"}, 0, ""},
		{"explain analyze runs the statement it explains", "EXPLAIN (ANALYZE, BUFFERS) INSERT INTO t VALUES (1);", map[string]int{"INSERT INTO t VALUES (1)": 1},
			[]string{"EXPLAIN INSERT INTO t VALUES (1)"}, 0, ""},
		{"select and explain without analyze", "SELECT * FROM t;\nEXPLAIN DELETE FROM t;", nil, nil, 0, ""},
		{"script with DDL", "CREATE TABLE t (id int);\nDELETE FROM t;", nil, nil, 0, ""},
		{"refused", "DELETE FROM missing;", nil, []string{"EXPLAIN DELETE FROM missing"}, code.StatementDMLDryRunFailed,
			`"DELETE FROM missing" dry runs failed: relation in "DELETE FROM missing" does not exist`},
	})
}

// TestLiveProbesUnderSessionSettings pins that a probe runs after the role and
// search path the script set before its statement.
func TestLiveProbesUnderSessionSettings(t *testing.T) {
	prober := plans(map[string]int{"UPDATE t SET v = 1": 1, "DELETE FROM t": 1})
	sql := "SET search_path = app;\nUPDATE t SET v = 1;\nSET ROLE admin;\nDELETE FROM t;"
	if advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: "STATEMENT_DML_DRY_RUN"}, sql, prober.Live()); advices != nil {
		t.Errorf("advice = %+v", advices[0])
	}
	want := []v1reviewtest.ProbeCall{
		{PreExecutions: []string{"SET search_path = app"}, Statement: "EXPLAIN UPDATE t SET v = 1"},
		{PreExecutions: []string{"SET search_path = app", "SET ROLE admin"}, Statement: "EXPLAIN DELETE FROM t"},
	}
	if !reflect.DeepEqual(prober.Probes, want) {
		t.Errorf("probes = %+v, want %+v", prober.Probes, want)
	}
}

func TestRowLimitBudgetLive(t *testing.T) {
	rows := map[string]int{}
	var sql []string
	for i := range 11 {
		s := fmt.Sprintf("INSERT INTO t2 SELECT * FROM t WHERE id = %d", i)
		rows[s] = 1
		sql = append(sql, s+";")
	}
	sql = append(sql, "INSERT INTO t2 VALUES (1), (2), (3);", "INSERT INTO t2 SELECT * FROM t;")
	prober := plans(rows)
	rule := v1reviewtest.Rule{Type: "STATEMENT_INSERT_ROW_LIMIT", Error: true, Payload: v1review.Payload{Number: &v1review.NumberPayload{Number: 2}}}
	advices := newCorpus().ReviewLive(rule, strings.Join(sql, "\n"), prober.Live())
	if len(prober.Probes) != 10 || len(advices) != 2 {
		t.Fatalf("%d probes, advices %+v", len(prober.Probes), advices)
	}
	// Review sorts advice by line; the warning keeps status WARNING.
	if got := advices[0]; got.Status != 2 || got.StartPosition.Line != 11 || got.Content != "Only the first 10 statements were estimated; 2 more were not checked against the row limit." {
		t.Errorf("warning = %+v at %+v", got, got.StartPosition)
	}
	if got := advices[1]; got.Status != 3 || got.StartPosition.Line != 12 || got.Content != `The statement "INSERT INTO t2 VALUES (1), (2), (3)" inserts 3 rows. The count exceeds 2.` {
		t.Errorf("advice = %+v at %+v", got, got.StartPosition)
	}
}

// TestObjectOwnerCheckLive pins where the current role comes from.
func TestObjectOwnerCheckLive(t *testing.T) {
	rule := v1reviewtest.Rule{Type: "STATEMENT_OBJECT_OWNER_CHECK"}
	const sql = "CREATE SCHEMA s1;"
	owned := func(role string) string {
		return `Database "test" is owned by "", but the current role is "` + role + `".`
	}
	reviewed := func(live *v1review.Live) string {
		advices := newCorpus().ReviewLive(rule, sql, live)
		if advices == nil {
			return ""
		}
		return advices[0].Content
	}
	prober := &v1reviewtest.Prober{Result: v1reviewtest.TextRows("alice")}
	if got := reviewed(prober.Live()); got != owned("alice") {
		t.Errorf("session role: %q", got)
	}
	if got := statements(prober); !reflect.DeepEqual(got, []string{"SELECT CURRENT_USER"}) {
		t.Errorf("probes = %q", got)
	}
	// An unreadable or refused CURRENT_USER, and tenant mode, fall back to
	// the synced owner, which is this database's.
	for _, live := range []*v1review.Live{
		(&v1reviewtest.Prober{}).Live(),
		(&v1reviewtest.Prober{ProbeErr: fmt.Errorf("refused")}).Live(),
		(&v1reviewtest.Prober{Result: &driver.Result{Rows: [][]driver.Value{{{Kind: driver.Int64, Int64: 1}}}}}).Live(),
		{TenantMode: true},
	} {
		if got := reviewed(live); got != "" {
			t.Errorf("synced owner: %q", got)
		}
	}
	if got := reviewed(&v1review.Live{}); got != "Rule check failed: POSTGRES: the live connection cannot probe the database, so this rule did not run" {
		t.Errorf("no connection: %q", got)
	}
}

// TestObjectOwnerCheckWithoutSchema pins V1's failure, which Bytebase reports
// as the rule's error, over reporting advice from no snapshot.
func TestObjectOwnerCheckWithoutSchema(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	_, _ = pgv1review.Engine.LiveRules()["STATEMENT_OBJECT_OWNER_CHECK"](context.Background(), &v1review.Input[ast.Node]{}, &v1review.Live{TenantMode: true})
}
