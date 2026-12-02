package v1review

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

// TestDMLDryRunLive pins how the dry run probes a DML, and a BATCH in two
// probes: its DRY RUN outside a transaction, then its inner DML's EXPLAIN.
func TestDMLDryRunLive(t *testing.T) {
	explain := func(sql string) v1reviewtest.ProbeCall { return v1reviewtest.ProbeCall{Statement: "EXPLAIN " + sql} }
	batch := func(sql string) v1reviewtest.ProbeCall {
		return v1reviewtest.ProbeCall{Autocommit: true, Statement: sql}
	}
	for _, tc := range []struct {
		name    string
		sql     string
		failOn  string
		probes  []v1reviewtest.ProbeCall
		content string
	}{
		{"plain DML", "DELETE FROM t WHERE id = 1;", "", []v1reviewtest.ProbeCall{explain("DELETE FROM t WHERE id = 1")}, ""},
		{"refused", "  DELETE FROM t WHERE missing_col = 1;", "missing_col", []v1reviewtest.ProbeCall{explain("DELETE FROM t WHERE missing_col = 1")},
			`"DELETE FROM t WHERE missing_col = 1;" dry runs failed: rejected`},
		{"batch delete", "BATCH ON id LIMIT 2 DELETE FROM t WHERE id > 0", "",
			[]v1reviewtest.ProbeCall{batch("BATCH ON id LIMIT 2 DRY RUN DELETE FROM t WHERE id > 0"), explain("DELETE FROM t WHERE id > 0")}, ""},
		{"batch update", "BATCH ON id LIMIT 2 UPDATE t SET name = 'y' WHERE id > 0", "",
			[]v1reviewtest.ProbeCall{batch("BATCH ON id LIMIT 2 DRY RUN UPDATE t SET name = 'y' WHERE id > 0"), explain("UPDATE t SET name = 'y' WHERE id > 0")}, ""},
		{"batch insert", "BATCH ON id LIMIT 2 INSERT INTO t2 SELECT id, name FROM t", "",
			[]v1reviewtest.ProbeCall{batch("BATCH ON id LIMIT 2 DRY RUN INSERT INTO t2 SELECT id, name FROM t"), explain("INSERT INTO t2 SELECT id, name FROM t")}, ""},
		{"batch without ON", "BATCH LIMIT 2 DELETE FROM t WHERE id > 0", "",
			[]v1reviewtest.ProbeCall{batch("BATCH LIMIT 2 DRY RUN DELETE FROM t WHERE id > 0"), explain("DELETE FROM t WHERE id > 0")}, ""},
		{"batch dry run refused", "BATCH ON missing_col LIMIT 2 DELETE FROM t WHERE id > 0", "missing_col",
			[]v1reviewtest.ProbeCall{batch("BATCH ON missing_col LIMIT 2 DRY RUN DELETE FROM t WHERE id > 0")},
			`"BATCH ON missing_col LIMIT 2 DELETE FROM t WHERE id > 0" dry runs failed: rejected`},
		{"script with DDL", "CREATE TABLE t2 (id INT);\nDELETE FROM t;", "", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prober := &v1reviewtest.Prober{ProbeFunc: func(_ driver.ProbeOptions, statement string) (*driver.Result, error) {
				if tc.failOn != "" && strings.Contains(statement, tc.failOn) {
					return nil, errors.New("rejected")
				}
				return &driver.Result{}, nil
			}}
			advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: "STATEMENT_DML_DRY_RUN"}, tc.sql, prober.Live())
			if !reflect.DeepEqual(prober.Probes, tc.probes) {
				t.Errorf("probes = %+v, want %+v", prober.Probes, tc.probes)
			}
			if (tc.content == "") != (advices == nil) || (tc.content != "" && (len(advices) != 1 || advices[0].Content != tc.content)) {
				t.Errorf("advice = %+v", advices)
			}
		})
	}
	advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: "STATEMENT_DML_DRY_RUN"}, "DELETE FROM t;", &v1review.Live{MaxProbes: 10})
	if len(advices) != 1 || advices[0].Content != "Rule check failed: TIDB: the live connection cannot probe the database, so this rule did not run" {
		t.Errorf("advice = %+v", advices)
	}
}
