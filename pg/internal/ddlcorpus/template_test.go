package ddlcorpus

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// TestUnqualifiedMarker holds a marker of a schema or of an object of a kind
// with no schema: it resolves against the fixture, is mutated missing, and
// takes neither a missing schema nor name resolution.
func TestUnqualifiedMarker(t *testing.T) {
	objs := newObjects([]Object{{Kind: "server", Path: "srv_plain"}, {Kind: "schema", Path: "rel"}})
	tmpl := parseTemplate("ALTER SERVER {srv_plain} OWNER TO owner_a")
	if got, err := writeTemplate(tmpl, objs, ddlcorpus.Rendering{}); err != nil || got != "ALTER SERVER srv_plain OWNER TO owner_a" {
		t.Fatalf("write = %q, %v", got, err)
	}
	c := &Corpus{}
	out, err := c.mutate(18, objs, "x", ddlcorpus.Case{ID: "s"}, tmpl, nil)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, g := range out {
		ids = append(ids, g.ID+" "+g.Statement)
	}
	if want := []string{"s/missing:srv_plain ALTER SERVER missing OWNER TO owner_a"}; strings.Join(ids, "\n") != strings.Join(want, "\n") {
		t.Errorf("mutations:\n%s\nwant:\n%s", strings.Join(ids, "\n"), strings.Join(want, "\n"))
	}
	if _, err := writeTemplate(parseTemplate("ALTER SERVER {srv_missing} OWNER TO owner_a"), objs, ddlcorpus.Rendering{}); err == nil {
		t.Errorf("a marker of an object the fixture lacks writes")
	}
	if got, _ := writeTemplate(parseTemplate("CREATE TABLE {rel}.t (a integer)"), objs, ddlcorpus.Rendering{}); got != "CREATE TABLE rel.t (a integer)" {
		t.Errorf("schema marker writes %q", got)
	}
}

// TestDuplicateMutationIDs holds Generate to numbering the mutations two
// markers of one kind draw alike, so that neither answer replaces the other.
func TestDuplicateMutationIDs(t *testing.T) {
	objs := newObjects(nil)
	c := &Corpus{Swaps: []Swap{{Mutation: "type", For: "*", Label: "text", Value: "text"}}, Families: []*ddlcorpus.Family{{Name: "x", Cases: []ddlcorpus.Case{{
		ID: "s", Intent: ddlcorpus.Intent{{Want: "success"}},
		Statement: "SELECT {type:integer}, {type:integer}",
	}}}}}
	out, err := c.Generate(18, objs)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, g := range out {
		ids = append(ids, g.ID+" "+g.Statement)
	}
	want := []string{"s SELECT integer, integer", "s/type:text SELECT text, integer", "s/type:text#2 SELECT integer, text"}
	if strings.Join(ids, "\n") != strings.Join(want, "\n") {
		t.Errorf("generated:\n%s\nwant:\n%s", strings.Join(ids, "\n"), strings.Join(want, "\n"))
	}
}
