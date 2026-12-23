package ddlcorpus

import (
	"testing"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// TestSetupFiles holds the setup files' format to what Write writes, which
// the classification reads each setup's own differences from.
func TestSetupFiles(t *testing.T) {
	a := newAnswers()
	key := ddlcorpus.SetupKey([]string{"ALTER TABLE t ALTER COLUMN a SET NOT NULL", "CREATE TABLE u (a int,\n  b int)"})
	a.Setups["f"] = map[string]map[string]string{key: {"17": "changes: none\n", "18": "changes: none\n", "12": "changes: 1 rows\n+ pg_class  table u\n      relkind = r\n"}}
	dir := t.TempDir()
	if err := a.Write(dir); err != nil {
		t.Fatal(err)
	}
	b, err := ReadAnswers(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := b.Setups["f"][key], a.Setups["f"][key]; len(got) != len(want) || got["12"] != want["12"] || got["18"] != want["18"] {
		t.Errorf("setups read back as %v, want %v", got, want)
	}
	if got := ddlcorpus.SetupKeyOf(key + "   ALTER TABLE t DROP COLUMN a\n"); got != key {
		t.Errorf("SetupKeyOf = %q, want %q", got, key)
	}
}
