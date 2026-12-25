package ddlcorpus

import (
	"testing"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

func TestInFamilies(t *testing.T) {
	c := &ddlcorpus.Corpus{Families: []*ddlcorpus.Family{
		{Name: "view", Cases: []ddlcorpus.Case{{ID: "view.create"}}},
		{Name: "sequence", Cases: []ddlcorpus.Case{{ID: "seq.create"}}},
		{Name: "database", Cases: []ddlcorpus.Case{{ID: "db.create"}}},
	}}
	in, err := InFamilies(c, []string{"view", "database"})
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]bool{
		"view.create":                      true,
		"view.create/collision:v_new=t":    true,
		"db.create/long64:d_new":           true,
		"seq.create":                       false,
		"seq.create/missing:rel.view/more": false,
	} {
		if in(id) != want {
			t.Errorf("%s: got %v, want %v", id, !want, want)
		}
	}
	if _, err := InFamilies(c, []string{"views"}); err == nil {
		t.Error("a family the corpus lacks is taken")
	}
}
