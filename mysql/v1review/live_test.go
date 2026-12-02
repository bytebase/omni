package v1review

import (
	"errors"
	"reflect"
	"strings"
	"testing"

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
		insert = "INSERT INTO t2 SELECT * FROM t WHERE d = 3"
	)
	for _, tc := range []struct {
		name      string
		rule      string
		sql       string
		prober    *v1reviewtest.Prober
		probes    []v1reviewtest.ProbeCall
		estimates []string
		code      code.Code
		content   string
	}{
		{"affected rows within limit", "STATEMENT_AFFECTED_ROW_LIMIT", update, &v1reviewtest.Prober{Rows: 5}, nil, []string{update}, 0, ""},
		{"affected rows over limit", "STATEMENT_AFFECTED_ROW_LIMIT", update, &v1reviewtest.Prober{Rows: 1000}, nil, []string{update},
			code.StatementAffectedRowExceedsLimit, `"` + update + `" affected 1000 rows (estimated). The count exceeds 5.`},
		{"affected rows not estimated", "STATEMENT_AFFECTED_ROW_LIMIT", update, &v1reviewtest.Prober{EstimateErr: errors.New("Table 'test.tech_book' doesn't exist")}, nil, []string{update},
			code.Internal, `failed to get row count for "` + update + `": Table 'test.tech_book' doesn't exist`},
		{"inserted rows over limit", "STATEMENT_INSERT_ROW_LIMIT", insert, &v1reviewtest.Prober{Rows: 100}, nil, []string{insert + ";"},
			code.InsertTooManyRows, `"` + insert + `;" inserts 100 rows. The count exceeds 5.`},
		{"inserted values are counted, not estimated", "STATEMENT_INSERT_ROW_LIMIT", "INSERT INTO t VALUES (1), (2), (3), (4), (5), (6);", &v1reviewtest.Prober{}, nil, nil,
			code.InsertTooManyRows, `"INSERT INTO t VALUES (1), (2), (3), (4), (5), (6);" inserts 6 rows. The count exceeds 5.`},
		{"dry run", "STATEMENT_DML_DRY_RUN", "SELECT 1;\nINSERT INTO tech_book VALUES (1, 'a');\n" + update + "\nDELETE FROM tech_book;", &v1reviewtest.Prober{},
			[]v1reviewtest.ProbeCall{{Statement: "EXPLAIN INSERT INTO tech_book VALUES (1, 'a');"}, {Statement: "EXPLAIN " + update}, {Statement: "EXPLAIN DELETE FROM tech_book;"}}, nil, 0, ""},
		{"dry run refused", "STATEMENT_DML_DRY_RUN", update, &v1reviewtest.Prober{ProbeErr: errors.New("no table")}, []v1reviewtest.ProbeCall{{Statement: "EXPLAIN " + update}}, nil,
			code.StatementDMLDryRunFailed, `"` + update + `" dry runs failed: no table`},
		{"dry run of a script with a SET", "STATEMENT_DML_DRY_RUN", "SET @a = 1;\n" + update, &v1reviewtest.Prober{}, []v1reviewtest.ProbeCall{{Statement: "EXPLAIN " + update}}, nil, 0, ""},
		{"dry run of a script with DDL", "STATEMENT_DML_DRY_RUN", "CREATE TABLE t2 (id INT);\n" + update, &v1reviewtest.Prober{}, nil, nil, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: tc.rule, Payload: limitOf5}, tc.sql, tc.prober.Live())
			if !reflect.DeepEqual(tc.prober.Probes, tc.probes) || !reflect.DeepEqual(tc.prober.Estimates, tc.estimates) {
				t.Errorf("probes = %+v, estimates = %q", tc.prober.Probes, tc.prober.Estimates)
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

// TestRowLimitBudget pins that the rows a statement names itself are counted
// past the statements the rule estimates.
func TestRowLimitBudget(t *testing.T) {
	prober := &v1reviewtest.Prober{Rows: 100}
	sql := strings.Repeat("INSERT INTO t2 SELECT * FROM t;\n", 11) + "INSERT INTO t2 (id) VALUES (1), (2), (3), (4), (5), (6);"
	advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: "STATEMENT_INSERT_ROW_LIMIT", Payload: limitOf5}, sql, prober.Live())
	if len(advices) != 12 || len(prober.Estimates) != 10 {
		t.Fatalf("%d advices, %d estimates", len(advices), len(prober.Estimates))
	}
	if got := advices[10]; got.StartPosition.Line != 11 || !strings.HasPrefix(got.Content, "Only the first 10 statements were estimated; 1 more") {
		t.Errorf("warning = %+v", got)
	}
	if got := advices[11]; got.Content != `"INSERT INTO t2 (id) VALUES (1), (2), (3), (4), (5), (6);" inserts 6 rows. The count exceeds 5.` {
		t.Errorf("advice = %+v", got)
	}
}

// TestLiveRulesUnsupported pins what a rule says when the connection lacks
// what it needs, with and without a connection at all.
func TestLiveRulesUnsupported(t *testing.T) {
	const sql = "UPDATE tech_book SET id = 1;\nINSERT INTO tech_book SELECT * FROM tech_book;"
	for _, tc := range []struct {
		rule string
		live *v1review.Live
		want string
	}{
		{"STATEMENT_AFFECTED_ROW_LIMIT", &v1review.Live{MaxProbes: 10}, "probe the database"},
		{"STATEMENT_AFFECTED_ROW_LIMIT", &v1review.Live{MaxProbes: 10, Prober: &v1reviewtest.Prober{}}, "estimate affected rows"},
		{"STATEMENT_INSERT_ROW_LIMIT", &v1review.Live{MaxProbes: 10, Prober: &v1reviewtest.Prober{}}, "estimate affected rows"},
		{"STATEMENT_DML_DRY_RUN", &v1review.Live{MaxProbes: 10}, "probe the database"},
	} {
		advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: tc.rule, Payload: limitOf5}, sql, tc.live)
		if len(advices) != 1 || !strings.HasSuffix(advices[0].Content, "the live connection cannot "+tc.want+", so this rule did not run") {
			t.Errorf("%s: %+v", tc.rule, advices)
		}
	}
}
