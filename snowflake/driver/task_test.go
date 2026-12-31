package driver

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestReadTask reads the clauses GET_DDL states of a task that SHOW TASKS does not.
func TestReadTask(t *testing.T) {
	for name, tc := range map[string]struct {
		statement string
		want      *metadatapb.TaskMetadata
	}{
		"only what SHOW states": {
			"create or replace task D.S.T\n\twarehouse=W\n\tschedule='60 MINUTE'\n\tCOMMENT='c'\n\tafter D.S.ROOT\n\twhen true\n\tas SELECT 1;",
			&metadatapb.TaskMetadata{Body: "SELECT 1"},
		},
		"every clause": {
			"create or replace task D.S.T\n WITH TAG (D.S.A='a)', D.S.B='b') WITH CONTACT (SUPPORT = D.S.C)\n\tconfig='{\"a\":1}'\n\tfinalize=D.S.ROOT\n\tEXECUTE AS USER U\n\tas BEGIN\n  SELECT 1;\nEND;",
			&metadatapb.TaskMetadata{Body: "BEGIN\n  SELECT 1;\nEND", Options: []string{"WITH TAG (D.S.A='a)', D.S.B='b') WITH CONTACT (SUPPORT = D.S.C)", `config='{"a":1}'`, "finalize=D.S.ROOT", "EXECUTE AS USER U"}},
		},
		"a statement that is no task stays": {
			"create view V as select 1",
			&metadatapb.TaskMetadata{Definition: "create view V as select 1"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := &metadatapb.TaskMetadata{Definition: tc.statement}
			if err := readTask(got); (err != nil) != (tc.want.Definition != "") {
				t.Errorf("error %v", err)
			}
			if diff := cmp.Diff(tc.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
