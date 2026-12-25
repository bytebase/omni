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
