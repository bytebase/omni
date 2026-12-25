package ddlcorpus

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCheckWaivers(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "waivers.tsv"), []byte(
		"a.cc\tcreate\t1050\t\tscope\tanother statement's\n"+
			"a.cc\tdrop\t1051\t5.7\tgap\t\n"+
			"a.cc\talter\t*\t\tfault\ta lost file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{"scope": "", "gap": "", "fault": ""}
	waivers, err := LoadWaivers(dir, classes)
	if err != nil {
		t.Fatal(err)
	}
	took := map[int]bool{}
	got := CheckWaivers("sites/8.0.tsv", MustVersion("8.0.46"), []Site{
		{File: "a.cc", Func: "create", Errno: 1050, Error: "ER_EXISTS", Reached: "ct.taken on 8.0.46"},
		{File: "a.cc", Func: "drop", Errno: 1051, Error: "ER_MISSING"},
		{File: "a.cc", Func: "alter", Errno: 1, Error: "EE_CANTCREATEFILE"},
		{File: "a.cc", Func: "alter", Errno: 1060, Error: "ER_DUP", Reached: "col.add on 8.0.46"},
	}, waivers, took)
	want := []string{
		"waivers.tsv:1: ct.taken on 8.0.46 reaches a.cc create 1050",
		"sites/8.0.tsv: no case reaches 1 sites and waivers.tsv waives none of them:\n\ta.cc\tdrop\t1051\tER_MISSING",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("problems (-want +got):\n%s", diff)
	}
	want = []string{"waivers.tsv:1: waives no unreached site (a.cc create 1050)", "waivers.tsv:2: waives no unreached site (a.cc drop 1051)"}
	if diff := cmp.Diff(want, UnusedWaivers(waivers, took)); diff != "" {
		t.Errorf("unused (-want +got):\n%s", diff)
	}
	if _, err := LoadWaivers(dir, map[string]string{"gap": ""}); err == nil {
		t.Error("a class the corpus has not was read")
	}
}
