package v1review_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

// dmlOnly classifies node 9 as DDL and every other node as UPDATE.
type dmlOnly struct{}

func (dmlOnly) StatementTypes(stmt analysis.ParsedStatement) []analysis.StatementType {
	if stmt.Node == 9 {
		return []analysis.StatementType{analysis.CreateTable}
	}
	return []analysis.StatementType{analysis.Update}
}

func all(nodes []int) []int {
	want := make([]int, len(nodes))
	for i := range nodes {
		want[i] = i
	}
	return want
}

// judge reports probe errors, count errors and rows over maxRow, in order.
func judge(nodes []int, probes map[int]v1review.Probe, maxRow int) []v1review.Finding {
	var out []v1review.Finding
	for i := range nodes {
		p, ok := probes[i]
		switch {
		case !ok:
		case p.Error != "":
			out = append(out, v1review.Finding{Statement: i, Code: v1review.DryRunFailed, Value: p.Error})
		case p.CountError != "":
			out = append(out, v1review.Finding{Statement: i, Code: v1review.RowCountFailed, Value: p.CountError})
		case p.Rows > int64(maxRow):
			out = append(out, v1review.Finding{Statement: i, Code: v1review.RowLimitExceeded, Value: strconv.FormatInt(p.Rows, 10)})
		}
	}
	return out
}

func liveEngine(cfg v1review.RowLimitConfig[int]) *v1review.Engine[int] {
	e := v1review.NewEngine(v1review.EngineOptions[int]{Mode: v1review.PosContentStart})
	cfg.Probes, cfg.Judge = all, judge
	e.AddLiveRules(map[string]v1review.LiveRule[int]{"RULE": e.RowLimit(cfg)})
	return e
}

func input(payload v1review.Payload, texts ...string) *v1review.Input[int] {
	in := &v1review.Input[int]{Request: v1review.Request{Type: "RULE", Payload: payload}}
	line := 0
	for i, text := range texts {
		in.Statements = append(in.Statements, v1review.Statement[int]{Node: i, Text: text, Start: &v1review.Position{Line: int32(line + 1)}})
		in.Nodes = append(in.Nodes, i)
		line += strings.Count(text, "\n") + 1
	}
	return in
}

func limit(n int) v1review.Payload {
	return v1review.Payload{Number: &v1review.NumberPayload{Number: n}}
}

func run(t *testing.T, e *v1review.Engine[int], rule string, in *v1review.Input[int], live *v1review.Live) []v1review.Advice {
	t.Helper()
	advices, err := e.LiveRules()[rule](context.Background(), in, live)
	if err != nil {
		t.Fatal(err)
	}
	return advices
}

func contents(advices []v1review.Advice) []string {
	var out []string
	for _, a := range advices {
		out = append(out, a.Content)
	}
	return out
}

func wantContents(t *testing.T, got []v1review.Advice, want ...string) {
	t.Helper()
	if !reflect.DeepEqual(contents(got), want) {
		t.Errorf("got %q, want %q", contents(got), want)
	}
}

func wantErr(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestRowLimit(t *testing.T) {
	texts := make([]string, 12)
	for i := range texts {
		texts[i] = fmt.Sprintf("UPDATE t SET a = %d;", i)
	}
	e := liveEngine(v1review.RowLimitConfig[int]{
		ExceededCode:   code.StatementAffectedRowExceedsLimit,
		ExceededVerb:   "affected",
		ExceededPrefix: "The statement ",
		PositiveOnly:   true,
	})

	p := &v1reviewtest.Prober{Rows: 100}
	if got := run(t, e, "RULE", input(limit(0), texts...), p.Live()); got != nil || p.Estimates != nil {
		t.Errorf("a limit of 0 was checked: %v", got)
	}

	got := run(t, e, "RULE", input(limit(10), texts...), p.Live())
	if len(p.Estimates) != 10 || p.Estimates[0] != "UPDATE t SET a = 0;" {
		t.Errorf("estimates = %q", p.Estimates)
	}
	if len(got) != 11 {
		t.Fatalf("got %d advices, want 11: %q", len(got), contents(got))
	}
	if want := (v1review.Advice{Code: code.StatementAffectedRowExceedsLimit, Content: `The statement "UPDATE t SET a = 0;" affected 100 rows (estimated). The count exceeds 10.`, Start: &v1review.Position{Line: 1}}); !reflect.DeepEqual(got[0], want) {
		t.Errorf("got %+v, want %+v", got[0], want)
	}
	// The unprobed statements get one warning at the first of them, whatever
	// the rule's level.
	if want := (v1review.Advice{Code: code.StatementAffectedRowExceedsLimit, Content: "Only the first 10 statements were estimated; 2 more were not checked against the row limit.", Start: &v1review.Position{Line: 11}, Warning: true}); !reflect.DeepEqual(got[10], want) {
		t.Errorf("got %+v, want %+v", got[10], want)
	}

	if _, err := e.LiveRules()["RULE"](context.Background(), input(v1review.Payload{}, texts...), p.Live()); err == nil || err.Error() != "number_payload is required for this rule" {
		t.Errorf("err = %v", err)
	}
}

func TestRowLimitEstimates(t *testing.T) {
	e := liveEngine(v1review.RowLimitConfig[int]{ExceededCode: code.InsertTooManyRows, ExceededVerb: "inserts"})
	trimmed := liveEngine(v1review.RowLimitConfig[int]{ExceededCode: code.InsertTooManyRows, ExceededVerb: "inserts", TrimEstimate: true})

	p := &v1reviewtest.Prober{Rows: 100}
	wantContents(t, run(t, e, "RULE", input(limit(5), "INSERT INTO t SELECT 1"), p.Live()),
		`"INSERT INTO t SELECT 1;" inserts 100 rows. The count exceeds 5.`)
	wantContents(t, run(t, trimmed, "RULE", input(limit(5), "INSERT INTO t SELECT 1"), p.Live()),
		`"INSERT INTO t SELECT 1;" inserts 100 rows. The count exceeds 5.`)
	if want := []string{"INSERT INTO t SELECT 1", "INSERT INTO t SELECT 1;"}; !reflect.DeepEqual(p.Estimates, want) {
		t.Errorf("estimates = %q, want %q", p.Estimates, want)
	}

	p = &v1reviewtest.Prober{EstimateErr: errors.New("no table")}
	wantContents(t, run(t, e, "RULE", input(limit(5), "INSERT INTO t SELECT 1"), p.Live()),
		`failed to get row count for "INSERT INTO t SELECT 1;": no table`)

	in := input(limit(5), "INSERT INTO t SELECT 1")
	_, err := e.LiveRules()["RULE"](context.Background(), in, &v1review.Live{MaxProbes: 10})
	wantErr(t, err, "the live connection cannot probe the database, so this rule did not run")
	_, err = e.LiveRules()["RULE"](context.Background(), in, &v1review.Live{Prober: p, MaxProbes: 10})
	wantErr(t, err, "the live connection cannot estimate affected rows, so this rule did not run")
	var unsupported *v1review.UnsupportedError
	if !errors.As(err, &unsupported) || unsupported.Need != "estimate affected rows" {
		t.Errorf("err = %#v", err)
	}
}

func TestDMLDryRun(t *testing.T) {
	e := v1review.NewEngine(v1review.EngineOptions[int]{Mode: v1review.PosContentStart})
	e.AddLiveRules(map[string]v1review.LiveRule[int]{"RULE": e.DMLDryRun(v1review.DMLDryRunConfig[int]{
		Probes: all,
		Judge: func(nodes []int, probes map[int]v1review.Probe) []v1review.Finding {
			return judge(nodes, probes, 0)
		},
		Classifier:    dmlOnly{},
		StatementText: func(stmt v1review.Statement[int]) string { return v1review.TrimmedText(stmt.Text) },
	})})
	in := input(v1review.Payload{}, "UPDATE t SET a = 1;", "DELETE FROM t;")

	_, err := e.LiveRules()["RULE"](context.Background(), in, &v1review.Live{MaxProbes: 10})
	wantErr(t, err, "the live connection cannot probe the database, so this rule did not run")

	p := &v1reviewtest.Prober{ProbeErr: errors.New("boom")}
	got := run(t, e, "RULE", in, p.Live())
	if want := []v1reviewtest.ProbeCall{{Statement: "EXPLAIN UPDATE t SET a = 1"}, {Statement: "EXPLAIN DELETE FROM t"}}; !reflect.DeepEqual(p.Probes, want) {
		t.Errorf("probes = %+v, want %+v", p.Probes, want)
	}
	wantContents(t, got, `"UPDATE t SET a = 1" dry runs failed: boom`, `"DELETE FROM t" dry runs failed: boom`)
	if want := (v1review.Advice{Code: code.StatementDMLDryRunFailed, Content: `"DELETE FROM t" dry runs failed: boom`, Start: &v1review.Position{Line: 2}}); !reflect.DeepEqual(got[1], want) {
		t.Errorf("got %+v, want %+v", got[1], want)
	}

	// A script holding DDL is not dry-run.
	in.Statements = append(in.Statements, v1review.Statement[int]{Node: 9, Text: "CREATE TABLE t (a INT)"})
	in.Nodes = append(in.Nodes, 9)
	p = &v1reviewtest.Prober{ProbeErr: errors.New("boom")}
	if got := run(t, e, "RULE", in, p.Live()); got != nil || p.Probes != nil {
		t.Errorf("a script with DDL was dry-run: %v, probes %v", got, p.Probes)
	}

	// No more than live.MaxProbes statements are dry-run.
	p = &v1reviewtest.Prober{ProbeErr: errors.New("boom")}
	live := p.Live()
	live.MaxProbes = 1
	in = input(v1review.Payload{}, "UPDATE t SET a = 1;", "DELETE FROM t;")
	run(t, e, "RULE", in, live)
	if len(p.Probes) != 1 {
		t.Errorf("probes = %+v, want one", p.Probes)
	}
}

func TestPlanRows(t *testing.T) {
	ctx := context.Background()
	parse := func(plan string) (int64, error) { return strconv.ParseInt(plan, 10, 64) }

	_, err := v1review.PlanRows(ctx, &v1review.Live{}, nil, "EXPLAIN SELECT 1", parse)
	wantErr(t, err, "the live connection cannot probe the database, so this rule did not run")

	for _, tc := range []struct {
		name   string
		prober *v1reviewtest.Prober
		want   v1review.Probe
	}{
		{"rows", &v1reviewtest.Prober{Result: v1reviewtest.TextRows("42")}, v1review.Probe{Rows: 42}},
		{"plan split across rows and cells", &v1reviewtest.Prober{Result: &driver.Result{Rows: [][]driver.Value{{{Kind: driver.String, String: "4"}, {Kind: driver.Int64, Int64: 9}}, {{Kind: driver.Bytes, Bytes: []byte("2")}}}}}, v1review.Probe{Rows: 42}},
		{"refused", &v1reviewtest.Prober{ProbeErr: errors.New("syntax error")}, v1review.Probe{Error: "syntax error"}},
		{"unreadable plan", &v1reviewtest.Prober{Result: v1reviewtest.TextRows("x")}, v1review.Probe{CountError: `strconv.ParseInt: parsing "x": invalid syntax`}},
		{"no cell", &v1reviewtest.Prober{Result: &driver.Result{}}, v1review.Probe{CountError: "the probe result has no cell to read as a plan"}},
	} {
		got, err := v1review.PlanRows(ctx, tc.prober.Live(), []string{"SET x"}, "EXPLAIN SELECT 1", parse)
		if err != nil || got != tc.want {
			t.Errorf("%s: got %+v, %v; want %+v", tc.name, got, err, tc.want)
		}
		if want := []v1reviewtest.ProbeCall{{PreExecutions: []string{"SET x"}, Statement: "EXPLAIN SELECT 1"}}; !reflect.DeepEqual(tc.prober.Probes, want) {
			t.Errorf("%s: probes = %+v", tc.name, tc.prober.Probes)
		}
	}
}

func TestOnlineMigration(t *testing.T) {
	newEngine := func(found ...int) *v1review.Engine[int] {
		e := v1review.NewEngine(v1review.EngineOptions[int]{})
		e.AddMySQLLive(v1review.MySQLLiveRules[int]{
			OnlineMigration: func(_ []int, _ v1review.Schema, db string, minRows int64) []v1review.Finding {
				var out []v1review.Finding
				for _, i := range found {
					out = append(out, v1review.Finding{Statement: i, Table: db + ".t", Value: strconv.FormatInt(minRows, 10)})
				}
				return out
			},
		})
		return e
	}
	const rule = "ADVICE_ONLINE_MIGRATION"
	one := input(limit(5), "ALTER TABLE t\n ADD c INT;")
	one.CurrentDatabase = "db"
	two := input(limit(5), "ALTER TABLE t ADD c INT;", "SELECT 1;")

	got := run(t, newEngine(0), rule, one, &v1review.Live{})
	if want := []v1review.Advice{{
		Code:    code.AdviseOnlineMigration,
		Content: `Estimated table row count of "db.t" is 5 exceeding the set value 5. Consider using online migration for this statement`,
		Start:   &v1review.Position{Line: 1},
		End:     &v1review.Position{Line: 2},
	}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	// Only a script of one statement gets the script-wide code.
	if got := run(t, newEngine(0), rule, two, &v1review.Live{}); len(got) != 1 || got[0].Code != code.AdviseOnlineMigrationForStatement {
		t.Errorf("got %+v", got)
	}
	if got := run(t, newEngine(0, 1), rule, two, &v1review.Live{}); len(got) != 2 || got[0].Code != code.AdviseOnlineMigrationForStatement {
		t.Errorf("got %+v", got)
	}
	if got := run(t, newEngine(), rule, one, &v1review.Live{}); got != nil {
		t.Errorf("got %+v", got)
	}

	ghost := &v1review.Live{EnableGhost: true, GhostDatabase: "archive", DatabaseExists: func(_ context.Context, name string) bool { return name == "archive" }}
	if got := run(t, newEngine(0), rule, one, ghost); got != nil {
		t.Errorf("got %+v", got)
	}
	wantContents(t, run(t, newEngine(), rule, one, ghost), "Advise to disable online migration because found no statements that need online migration")
	for _, live := range []*v1review.Live{
		{EnableGhost: true, GhostDatabase: "archive"},
		{EnableGhost: true, GhostDatabase: "archive", DatabaseExists: func(context.Context, string) bool { return false }},
	} {
		wantContents(t, run(t, newEngine(0), rule, one, live), `Needs database "archive" to save temporary data for online migration but it does not exist`)
	}
	if _, err := newEngine(0).LiveRules()[rule](context.Background(), input(v1review.Payload{}, "x"), &v1review.Live{}); err == nil || err.Error() != "number_payload is required for this rule" {
		t.Errorf("err = %v", err)
	}
}
