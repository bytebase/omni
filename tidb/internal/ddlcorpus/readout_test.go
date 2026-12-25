package ddlcorpus

import (
	"encoding/json"
	"testing"
)

// TestObjectOf reads tables as GET /schema/<database> writes them, cut to
// the fields a repair needs.
func TestObjectOf(t *testing.T) {
	for _, tc := range []struct {
		text   string
		kind   string
		cached bool
	}{
		{`{"id": 104, "name": {"O": "T1", "L": "t1"}, "cache_table_status": 0, "view": null, "sequence": null}`, "TABLE", false},
		{`{"id": 104, "name": {"O": "T1", "L": "t1"}, "cache_table_status": 1, "view": null, "sequence": null}`, "TABLE", true},
		{`{"id": 104, "name": {"O": "T1", "L": "t1"}, "cache_table_status": 0, "view": {"view_checkoption": 2}, "sequence": null}`, "VIEW", false},
	} {
		var m map[string]any
		if err := json.Unmarshal([]byte(tc.text), &m); err != nil {
			t.Fatal(err)
		}
		o, err := objectOf("rel", m)
		if err != nil {
			t.Fatal(err)
		}
		if o.path() != "rel.T1" || o.kind != tc.kind || o.cached != tc.cached {
			t.Errorf("%s: got %s %s, cached %v", tc.text, o.kind, o.path(), o.cached)
		}
	}
}

// TestRowKeys holds that a change of a view asks for the columns of the
// views on it again, and of no table.
func TestRowKeys(t *testing.T) {
	before := &schema{objects: map[string]*object{
		"rel.t": {db: "rel", name: "t", kind: "TABLE", create: "CREATE TABLE t (a INT)"},
		"rel.v": {db: "rel", name: "v", kind: "VIEW", create: "CREATE VIEW v AS SELECT a FROM t"},
		"rel.w": {db: "rel", name: "w", kind: "VIEW", create: "CREATE VIEW w AS SELECT a FROM v"},
	}}
	after := &schema{objects: map[string]*object{
		"rel.t": before.objects["rel.t"],
		"rel.w": before.objects["rel.w"],
	}}
	was, is := before.rowKeys(), after.rowKeys()
	if was["rel.t"] != is["rel.t"] {
		t.Error("the table's rows are read again")
	}
	if was["rel.w"] == is["rel.w"] {
		t.Error("the view on the dropped view keeps its rows")
	}
}
