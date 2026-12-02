package v1review

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

var limitOf5 = v1review.Payload{Number: &v1review.NumberPayload{Number: 5}}

// TestLiveRules pins what each live rule asks the connection and the advice
// it renders from the answers.
func TestLiveRules(t *testing.T) {
	const (
		update = "UPDATE tech_book SET name = 'xz' WHERE id = 1;"
		insert = "INSERT INTO tech_book SELECT * FROM tech_book;"
		plan   = `{"ID":0,"OPERATOR":"DISTRIBUTED UPDATE","NAME":"","EST.ROWS":1000,"CHILD_1":{"ID":1,"OPERATOR":"TABLE FULL SCAN","NAME":"t","EST.ROWS":1000}}`
	)
	explainJSON := func(sql string) []v1reviewtest.ProbeCall {
		return []v1reviewtest.ProbeCall{{Statement: "EXPLAIN format=json " + sql}}
	}
	for _, tc := range []struct {
		name    string
		rule    string
		sql     string
		prober  *v1reviewtest.Prober
		probes  []v1reviewtest.ProbeCall
		lookups []v1review.ColumnRef
		code    code.Code
		content string
	}{
		{"affected rows", "STATEMENT_AFFECTED_ROW_LIMIT", update, &v1reviewtest.Prober{Result: v1reviewtest.TextRows(plan)}, explainJSON(update), nil,
			code.StatementAffectedRowExceedsLimit, `"` + update + `" affected 1000 rows (estimated). The count exceeds 5.`},
		{"affected rows unreadable", "STATEMENT_AFFECTED_ROW_LIMIT", update, &v1reviewtest.Prober{Result: v1reviewtest.TextRows(`{"ID":0,"OPERATOR":"DISTRIBUTED UPDATE","NAME":""}`)}, explainJSON(update), nil,
			code.Internal, `failed to get row count for "` + update + `": operator "DISTRIBUTED UPDATE" has no EST.ROWS`},
		{"a plan split across rows, with fractional rows", "STATEMENT_AFFECTED_ROW_LIMIT", update,
			&v1reviewtest.Prober{Result: v1reviewtest.TextRows(`{"ID":0,"OPERATOR":"DISTRIBUTED UPDATE",`, `"NAME":"","EST.ROWS":41.6,"output":""}`)}, explainJSON(update), nil,
			code.StatementAffectedRowExceedsLimit, `"` + update + `" affected 42 rows (estimated). The count exceeds 5.`},
		{"inserted rows", "STATEMENT_INSERT_ROW_LIMIT", insert, &v1reviewtest.Prober{Result: v1reviewtest.TextRows(plan)}, explainJSON(insert), nil,
			code.InsertTooManyRows, `"` + insert + `" inserts 1000 rows. The count exceeds 5.`},
		{"dry run", "STATEMENT_DML_DRY_RUN", update, &v1reviewtest.Prober{}, []v1reviewtest.ProbeCall{{Statement: "EXPLAIN " + update}}, nil, 0, ""},
		{"offline DDL reads the dropped column's extra", "STATEMENT_DISALLOW_OFFLINE_DDL", "ALTER TABLE tech_book DROP COLUMN name;",
			&v1reviewtest.Prober{Extras: map[v1review.ColumnRef]string{{Database: "TEST_DB", Table: "tech_book", Column: "name"}: "STORED GENERATED"}}, nil,
			[]v1review.ColumnRef{{Database: "TEST_DB", Table: "tech_book", Column: "name"}}, code.StatementOfflineDDL, "Dropping stored generated columns is an offline DDL operation."},
		{"offline DDL leaves an unread extra unknown", "STATEMENT_DISALLOW_OFFLINE_DDL", "ALTER TABLE tech_book DROP COLUMN name;", &v1reviewtest.Prober{LookupErr: errors.New("no such column")}, nil,
			[]v1review.ColumnRef{{Database: "TEST_DB", Table: "tech_book", Column: "name"}}, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: tc.rule, Payload: limitOf5}, tc.sql, tc.prober.Live())
			if !reflect.DeepEqual(tc.prober.Probes, tc.probes) || !reflect.DeepEqual(tc.prober.Lookups, tc.lookups) || tc.prober.Estimates != nil {
				t.Errorf("probes = %+v, lookups = %+v, estimates = %q", tc.prober.Probes, tc.prober.Lookups, tc.prober.Estimates)
			}
			if tc.content == "" {
				if advices != nil {
					t.Errorf("advice = %+v", advices[0])
				}
				return
			}
			if len(advices) != 1 || advices[0].Code != int(tc.code) || advices[0].Content != tc.content {
				t.Errorf("advice = %+v", advices)
			}
		})
	}
}

// TestRowLimitBudget pins that the warning for unestimated statements points
// at the DML's own line, past a leading comment.
func TestRowLimitBudget(t *testing.T) {
	const plan = `{"ID":0,"OPERATOR":"DISTRIBUTED INSERT","NAME":"","EST.ROWS":100}`
	prober := &v1reviewtest.Prober{Result: v1reviewtest.TextRows(plan)}
	sql := strings.Repeat("INSERT INTO t2 SELECT * FROM t;\n", 10) + "-- past the budget\nINSERT INTO t2 SELECT * FROM t;\nINSERT INTO t2 (id) VALUES (1), (2), (3), (4), (5), (6);"
	advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: "STATEMENT_INSERT_ROW_LIMIT", Payload: limitOf5}, sql, prober.Live())
	if len(advices) != 12 || len(prober.Probes) != 10 {
		t.Fatalf("%d advices, %d probes", len(advices), len(prober.Probes))
	}
	if got := advices[10]; got.Status != 2 || got.StartPosition.Line != 12 || got.Content != "Only the first 10 statements were estimated; 1 more were not checked against the row limit." {
		t.Errorf("warning = %+v at %+v", got, got.StartPosition)
	}
}

// TestLiveRulesUnsupported pins what a rule says when the connection lacks
// what it needs.
func TestLiveRulesUnsupported(t *testing.T) {
	const sql = "UPDATE tech_book SET id = 1;\nINSERT INTO tech_book SELECT * FROM tech_book;"
	for _, tc := range []struct {
		rule, sql string
		live      *v1review.Live
		want      string
	}{
		{"STATEMENT_AFFECTED_ROW_LIMIT", sql, &v1review.Live{MaxProbes: 10}, "probe the database"},
		{"STATEMENT_INSERT_ROW_LIMIT", sql, &v1review.Live{MaxProbes: 10}, "probe the database"},
		{"STATEMENT_DML_DRY_RUN", sql, &v1review.Live{MaxProbes: 10}, "probe the database"},
		{"STATEMENT_DISALLOW_OFFLINE_DDL", "ALTER TABLE tech_book DROP COLUMN name;", &v1review.Live{MaxProbes: 10, Prober: onlyProbes{}}, "read a column's catalogue extra"},
		{"STATEMENT_DISALLOW_OFFLINE_DDL", "ALTER TABLE tech_book DROP COLUMN name;", &v1review.Live{MaxProbes: 10}, "read a column's catalogue extra"},
	} {
		advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: tc.rule, Payload: limitOf5}, tc.sql, tc.live)
		if len(advices) != 1 || advices[0].Content != "Rule check failed: OCEANBASE: the live connection cannot "+tc.want+", so this rule did not run" {
			t.Errorf("%s: %+v", tc.rule, advices)
		}
	}
}

type onlyProbes struct{ driver.Prober }
