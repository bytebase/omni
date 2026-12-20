package main

import "testing"

func TestUnrecorded(t *testing.T) {
	for _, c := range []struct {
		name    string
		changed []string
		fails   bool
	}{
		{"answers alone", []string{"pg/catalog/testdata/exec/answers/drop.txt"}, true},
		{"index alone", []string{"pg/catalog/testdata/exec/index.tsv", "docs/specs/x.md"}, true},
		{"with a case", []string{"pg/catalog/testdata/exec/answers/drop.txt", "pg/catalog/testdata/exec/cases/drop.tsv"}, false},
		{"with the recorder", []string{"pg/catalog/testdata/exec/baseline/pg18.txt", "pg/internal/ddlcorpus/record.go"}, false},
		{"with a pin", []string{"pg/catalog/testdata/exec/objects/pg18.tsv", "pg/testdata/pins.tsv"}, false},
		{"a case alone", []string{"pg/catalog/testdata/exec/cases/drop.tsv"}, false},
		{"nothing recorded", []string{"pg/catalog/catalog.go"}, false},
	} {
		if got := len(unrecorded(c.changed)) > 0; got != c.fails {
			t.Errorf("%s: fails %v, want %v", c.name, got, c.fails)
		}
	}
}
