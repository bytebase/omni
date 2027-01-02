package catalog

import (
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestFunctionBodyKeepsBackslashes qualifies the table of a body written as a plain
// string, whose backslashes are read as escapes and have to be written again.
func TestFunctionBodyKeepsBackslashes(t *testing.T) {
	def := `CREATE FUNCTION f() RETURNS int STABLE AS 'SELECT count(*) FROM t WHERE c = \'a\\\\b\'' LANGUAGE sql`
	want := `CREATE FUNCTION f() RETURNS int STABLE AS 'SELECT count(*) FROM "other".t WHERE c = ''a\\\\b''' LANGUAGE sql`
	if got := qualifyRedshiftFunctionDependencies(def, "s", []*metadatapb.DependencyTable{{Schema: "other", Table: "t"}}, false); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
