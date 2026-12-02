package v1review_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/v1reviewtest"
)

// TestDMLDryRunLive pins that the dry run explains outside a transaction,
// where BEGIN would open a PL/SQL block instead.
func TestDMLDryRunLive(t *testing.T) {
	const sql = "UPDATE TECH_BOOK SET NAME = 'xz' WHERE ID = 1;"
	prober := &v1reviewtest.Prober{}
	if advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: "STATEMENT_DML_DRY_RUN"}, sql, prober.Live()); advices != nil {
		t.Errorf("advice = %+v", advices)
	}
	if want := []v1reviewtest.ProbeCall{{Autocommit: true, Statement: "EXPLAIN PLAN FOR UPDATE TECH_BOOK SET NAME = 'xz' WHERE ID = 1"}}; !reflect.DeepEqual(prober.Probes, want) {
		t.Errorf("probes = %+v, want %+v", prober.Probes, want)
	}

	prober = &v1reviewtest.Prober{ProbeErr: errors.New("ORA-00942")}
	advices := newCorpus().ReviewLive(v1reviewtest.Rule{Type: "STATEMENT_DML_DRY_RUN"}, sql, prober.Live())
	if len(advices) != 1 || advices[0].Content != "Failed to dry run statement at line 1: ORA-00942" || advices[0].StartPosition.Line != 1 {
		t.Errorf("advice = %+v", advices)
	}

	advices = newCorpus().ReviewLive(v1reviewtest.Rule{Type: "STATEMENT_DML_DRY_RUN"}, sql, &v1review.Live{MaxProbes: 10})
	if len(advices) != 1 || advices[0].Content != "Rule check failed: ORACLE: the live connection cannot probe the database, so this rule did not run" {
		t.Errorf("advice = %+v", advices)
	}
}
