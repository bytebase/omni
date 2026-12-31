package catalog

import (
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestMaterializedViewText writes a materialized view from each form a sync
// stored: the refresh clause in its own field, and, by an older sync, before the
// query.
func TestMaterializedViewText(t *testing.T) {
	for _, tc := range []struct {
		refresh, definition string // As synced now.
		stored              string // As an older sync stored both.
		want                string
	}{
		{"", "SELECT ID FROM T\n", "SELECT ID FROM T\n", "AS SELECT ID FROM T\n"},
		{"BUILD DEFERRED REFRESH COMPLETE ON DEMAND", "SELECT ID AS A FROM T\n", "BUILD DEFERRED REFRESH COMPLETE ON DEMAND AS SELECT ID AS A FROM T\n", "BUILD DEFERRED REFRESH COMPLETE ON DEMAND AS SELECT ID AS A FROM T\n"},
		{"NEVER REFRESH", "WITH A AS (SELECT 1 X FROM DUAL) SELECT X FROM A\n", "NEVER REFRESH AS WITH A AS (SELECT 1 X FROM DUAL) SELECT X FROM A\n", "NEVER REFRESH AS WITH A AS (SELECT 1 X FROM DUAL) SELECT X FROM A\n"},
		// The older sync stored neither clause that a dump cannot write.
		{"REFRESH FAST ON DEMAND", "SELECT ID FROM T\n", "SELECT ID FROM T\n", "AS SELECT ID FROM T\n"},
		{"REFRESH FAST ON COMMIT", "SELECT ID FROM T\n", "REFRESH FORCE ON COMMIT AS SELECT ID FROM T\n", "REFRESH FORCE ON COMMIT AS SELECT ID FROM T\n"},
		{"ON PREBUILT TABLE REFRESH FORCE ON DEMAND", "SELECT ID FROM T\n", "SELECT ID FROM T\n", "AS SELECT ID FROM T\n"},
		{"ON PREBUILT TABLE NEVER REFRESH", "SELECT ID FROM T\n", "NEVER REFRESH AS SELECT ID FROM T\n", "NEVER REFRESH AS SELECT ID FROM T\n"},
	} {
		view := &metadatapb.MaterializedViewMetadata{Name: "MV", Refresh: tc.refresh, Definition: tc.definition}
		old := &metadatapb.MaterializedViewMetadata{Name: "MV", Definition: tc.stored}
		if got := materializedViewText(view); got != tc.want {
			t.Errorf("%s %s: %q, want %q", tc.refresh, tc.definition, got, tc.want)
		}
		if got := materializedViewText(old); got != tc.want {
			t.Errorf("stored as %s: %q, want %q", tc.stored, got, tc.want)
		}
		if materializedViewChanged(old, view) {
			t.Errorf("%s: a new sync reads as a change from the older one", tc.stored)
		}
	}
}
