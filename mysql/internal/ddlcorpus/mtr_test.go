package ddlcorpus

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

func TestCheckMTR(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mtr.tsv"), []byte(
		"# header\n"+
			"CREATE_TABLE\t1050\tcase a\texists\n"+
			"CREATE_TABLE\t1051\tcase a\tanother error\n"+
			"CREATE_TABLE\t1005\tengine\tNDB\n"+
			"DROP_TABLE\t1051\tcase gone\tno such case\n"+
			"DROP_TABLE\t1146\tcase b\tunanswered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rows, err := LoadMTR(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := &Corpus{Families: []*ddlcorpus.Family{{Name: "f", Cases: []ddlcorpus.Case{{ID: "a"}, {ID: "b"}}}}}
	old := &ddlcorpus.Answers{Text: map[string]map[string]string{
		"a": {"8.0.46/lctn0": "result: ERROR 1050\n", "5.7.44/lctn0": "result: ok\n"},
	}}
	want := []string{
		"mtr.tsv:3: a raises error 1051 on no target (answers 1050, ok)",
		"mtr.tsv:5: no case gone",
	}
	if diff := cmp.Diff(want, CheckMTR(rows, c, old)); diff != "" {
		t.Errorf("problems (-want +got):\n%s", diff)
	}
	if _, err := LoadMTR(t.TempDir()); err == nil {
		t.Error("LoadMTR of a directory with no mtr.tsv succeeded")
	}
}
