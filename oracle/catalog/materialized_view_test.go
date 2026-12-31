package catalog

import (
	"strings"
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestDumpedMaterializedViewText writes a materialized view from each form a sync
// stored: the refresh clause in its own field, and, by an older sync, before the
// query.
func TestDumpedMaterializedViewText(t *testing.T) {
	for _, tc := range []struct {
		refresh, definition string // As synced now.
		stored              string // As an older sync stored both.
		want                string
	}{
		{"", "SELECT ID FROM T\n", "SELECT ID FROM T\n", "AS SELECT ID FROM T\n"},
		{"REFRESH FORCE ON DEMAND", "SELECT ID FROM T\n", "SELECT ID FROM T\n", "AS SELECT ID FROM T\n"},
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
		if got := dumpedMaterializedViewText(view); got != tc.want {
			t.Errorf("%s %s: %q, want %q", tc.refresh, tc.definition, got, tc.want)
		}
		if got := dumpedMaterializedViewText(old); got != tc.want {
			t.Errorf("stored as %s: %q, want %q", tc.stored, got, tc.want)
		}
		if materializedViewChanged(old, view) {
			t.Errorf("%s: a new sync reads as a change from the older one", tc.stored)
		}
	}
}

// TestMaterializedViewRefreshOfDDL reads the refresh clause of a CREATE as the
// sync states it, sees a change of it, and writes the one asked for.
func TestMaterializedViewRefreshOfDDL(t *testing.T) {
	load := func(refresh string) (*Catalog, string) {
		meta, err := GetDatabaseMetadata("CREATE TABLE t (id NUMBER PRIMARY KEY);\nCREATE MATERIALIZED VIEW mv " + refresh + " AS SELECT id FROM t;")
		if err != nil {
			t.Fatal(err)
		}
		c := New()
		if _, err := c.LoadMetadata(t.Context(), meta); err != nil {
			t.Fatal(err)
		}
		return c, meta.Schemas[0].MaterializedViews[0].Refresh
	}
	for _, tc := range []struct{ from, to, refresh, want string }{
		{"REFRESH FORCE ON DEMAND", "REFRESH FAST ON DEMAND", "REFRESH FAST ON DEMAND", `"MV" REFRESH FAST ON DEMAND AS`},
		{"REFRESH FORCE ON COMMIT", "REFRESH FAST ON COMMIT", "REFRESH FAST ON COMMIT", `"MV" REFRESH FAST ON COMMIT AS`},
		{"REFRESH FAST", "REFRESH FORCE", "REFRESH FORCE ON DEMAND", `"MV" AS`},
		{"REFRESH COMPLETE", "ON PREBUILT TABLE REFRESH COMPLETE", "ON PREBUILT TABLE REFRESH COMPLETE ON DEMAND", `"MV" ON PREBUILT TABLE REFRESH COMPLETE ON DEMAND AS`},
		{"NEVER REFRESH", "BUILD DEFERRED", "BUILD DEFERRED REFRESH FORCE ON DEMAND", `"MV" BUILD DEFERRED REFRESH FORCE ON DEMAND AS`},
		{"REFRESH FORCE ON DEMAND", "REFRESH FORCE ON DEMAND ENABLE QUERY REWRITE", "REFRESH FORCE ON DEMAND", `"MV" ENABLE QUERY REWRITE AS`},
		{"ENABLE QUERY REWRITE", "REFRESH FORCE ENABLE QUERY REWRITE", "REFRESH FORCE ON DEMAND", ""},
		// The same policy, spelled another way.
		{"REFRESH FAST ON DEMAND", "BUILD IMMEDIATE REFRESH FAST", "REFRESH FAST ON DEMAND", ""},
		{"REFRESH FORCE ON DEMAND", "", "", ""},
		// A dump of a view that is refreshed FAST states no clause.
		{"REFRESH FAST ON DEMAND", "", "", ""},
	} {
		from, _ := load(tc.from)
		to, refresh := load(tc.to)
		if refresh != tc.refresh {
			t.Errorf("%q reads as %q, want %q", tc.to, refresh, tc.refresh)
		}
		got := GenerateMigration(from, to, Diff(from, to)).SQL()
		if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
			t.Errorf("from %q to %q: %q, want %q", tc.from, tc.to, got, tc.want)
		}
	}
}
