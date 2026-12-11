package analysis_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/cosmosdb/analysis"
	"github.com/bytebase/omni/document"
)

func object(properties map[string]*document.Schema) *document.Schema {
	return &document.Schema{Type: document.Object, Properties: properties}
}

// maskingSchema tags email, location, contact.phone and the number of each of
// cards, and tags other with a tag maskTag does not mask.
func maskingSchema() *document.Schema {
	plain, tagged := &document.Schema{}, &document.Schema{Tag: "mask"}
	return object(map[string]*document.Schema{
		"name":     plain,
		"country":  plain,
		"email":    tagged,
		"other":    {Tag: "none"},
		"location": {Type: document.Object, Tag: "mask", Properties: map[string]*document.Schema{"type": plain}},
		"contact":  object(map[string]*document.Schema{"phone": tagged, "city": plain}),
		"cards":    {Type: document.Array, Items: object(map[string]*document.Schema{"number": tagged, "brand": plain})},
	})
}

func maskTag(tag string, value any) (any, bool, error) {
	if tag != "mask" {
		return value, false, nil
	}
	switch value.(type) {
	case map[string]any, []any:
		text, err := json.Marshal(value)
		return "***" + string(text), true, err
	}
	return "***", true, nil
}

func TestMaskResult(t *testing.T) {
	tests := []struct {
		query string
		value string
		want  string
	}{
		{query: `SELECT * FROM c`, value: `{"name":"A","email":"a@x","contact":{"phone":"1","city":"c"}}`, want: `{"contact":{"city":"c","phone":"***"},"email":"***","name":"A"}`},
		{query: `SELECT c.name, c.email FROM c`, value: `{"name":"A","email":"a@x"}`, want: `{"email":"***","name":"A"}`},
		{query: `SELECT c.contact.phone AS p, c.contact AS k FROM c`, value: `{"p":"1","k":{"phone":"1","city":"c"}}`, want: `{"k":{"city":"c","phone":"***"},"p":"***"}`},
		{query: `SELECT UPPER(c.name) AS email FROM c`, value: `{"email":"A"}`, want: `{"email":"A"}`},
		{query: `SELECT UPPER(c.email) AS up FROM c`, value: `{"up":"A@X"}`, want: `{"up":"***"}`},
		{query: `SELECT CONCAT(c.name, c.email) AS label FROM c`, value: `{"label":"Aa@x"}`, want: `{"label":"***"}`},
		{query: `SELECT CONCAT(c.other, c.email) AS label FROM c`, value: `{"label":"Aa@x"}`, want: `{"label":"***"}`},
		{query: `SELECT c.cards[0].number AS n, c.cards[0].brand AS b, c.cards FROM c`, value: `{"n":"1","b":"v","cards":[{"number":"1","brand":"v"}]}`, want: `{"b":"v","cards":[{"brand":"v","number":"***"}],"n":"***"}`},
		{query: `SELECT c.location FROM c`, value: `{"location":{"type":"Point"}}`, want: `{"location":"***{\"type\":\"Point\"}"}`},
		{query: `SELECT COUNT(1) AS total FROM c`, value: `{"total":42}`, want: `{"total":42}`},
		{query: `SELECT VALUE c.email FROM c`, value: `"a@x"`, want: `"***"`},
		{query: `SELECT VALUE CONCAT(c.name, c.email) FROM c`, value: `"Aa@x"`, want: `"***"`},
		{query: `SELECT VALUE c.name FROM c`, value: ` "A" `, want: ` "A" `},
		{query: `SELECT VALUE COUNT(1) FROM c`, value: `42`, want: `42`},
		{query: `SELECT VALUE c.email FROM c`, value: `["a@x"]`, want: `"***[\"a@x\"]"`},
		{query: `SELECT VALUE c.email FROM c`, value: `not json`, want: `not json`},
		{query: `SELECT * FROM c`, value: ``, want: ``},
		{query: `SELECT * FROM c`, value: `{"id":9007199254740993,"email":"a@x"}`, want: `{"email":"***","id":9007199254740993}`},
		{query: `SELECT * FROM c.contact`, value: `{"id":9007199254740993,"phone":"1"}`, want: `{"id":9007199254740993,"phone":"***"}`},
		{query: `SELECT VALUE [c.name, c.contact] FROM c`, value: `[9007199254740993,{"phone":"1"}]`, want: `[9007199254740993,{"phone":"***"}]`},
		{query: `SELECT VALUE c.contact FROM c`, value: `{"id":9007199254740993,"phone":"1"}`, want: `{"id":9007199254740993,"phone":"***"}`},
		{query: `SELECT c.location.type AS t, c.location FROM c`, value: `{"t":"Point","location":{"type":"Point"}}`, want: `{"location":"***{\"type\":\"Point\"}","t":"***"}`},
		{query: `SELECT VALUE c.location.type FROM c`, value: `"Point"`, want: `"***"`},
		{query: `SELECT VALUE c.contact FROM c`, value: `{"phone":"1","city":"c"}`, want: `{"city":"c","phone":"***"}`},
		{query: `SELECT * FROM c.contact`, value: `{"phone":"1","city":"c","email":"e"}`, want: `{"city":"c","email":"e","phone":"***"}`},
		{query: `SELECT * FROM t IN c.cards`, value: `{"number":"1","brand":"v"}`, want: `{"brand":"v","number":"***"}`},
		{query: `SELECT * FROM c.location`, value: `{"type":"Point"}`, want: `"***{\"type\":\"Point\"}"`},
		{query: `SELECT VALUE c.cards FROM c`, value: `[{"number":"1","brand":"v"}]`, want: `[{"brand":"v","number":"***"}]`},
		{query: `SELECT VALUE t FROM c JOIN t IN c.cards`, value: `{"number":"1","brand":"v"}`, want: `{"brand":"v","number":"***"}`},
		{query: `SELECT VALUE {"e": c.email} FROM c`, value: `{"e":"a@x"}`, want: `"***{\"e\":\"a@x\"}"`},
		{query: `SELECT VALUE {"contact": c.contact, "k": c.contact, "n": c.name} FROM c`, value: `{"contact":{"phone":"1"},"k":{"phone":"2","city":"c"},"n":"A"}`, want: `{"contact":{"phone":"***"},"k":{"city":"c","phone":"***"},"n":"A"}`},
		{query: `SELECT VALUE [c.email, c.contact, c.name] FROM c`, value: `["a@x",{"phone":"1"},"A"]`, want: `"***[\"a@x\",{\"phone\":\"1\"},\"A\"]"`},
		{query: `SELECT VALUE [c.contact, c.name] FROM c`, value: `[{"phone":"1"},"A"]`, want: `[{"phone":"***"},"A"]`},
		{query: `SELECT VALUE {"o": {"e": c.email}} FROM c`, value: `{"o":{"e":"a@x"}}`, want: `"***{\"o\":{\"e\":\"a@x\"}}"`},
		{query: `SELECT VALUE {"o": {"k": c.contact}} FROM c`, value: `{"o":{"k":{"phone":"1"}}}`, want: `{"o":{"k":{"phone":"***"}}}`},
		{query: `SELECT VALUE ({"contact": c.contact} ?? {"contact": c.country}) FROM c`, value: `{"contact":{"phone":"1","city":"c"}}`, want: `{"contact":{"city":"c","phone":"***"}}`},
		{query: `SELECT VALUE (c.name = "A" ? {"k": c.contact} : {"k": c.country}) FROM c`, value: `{"k":{"phone":"1"}}`, want: `{"k":{"phone":"***"}}`},
		{query: `SELECT VALUE (c.contact ?? c.country) FROM c`, value: `{"phone":"1","city":"c"}`, want: `{"city":"c","phone":"***"}`},
		{query: `SELECT VALUE (c.contact ?? c.country) FROM c`, value: `[{"phone":"1"}]`, want: `[{"phone":"***"}]`},
		{query: `SELECT VALUE ARRAY_CONCAT([{"k": c.contact}], [c.name]) FROM c`, value: `[{"k":{"phone":"1"}},"A"]`, want: `[{"k":{"phone":"***"}},"A"]`},
		{query: `SELECT VALUE ARRAY(SELECT VALUE {"n": t.number} FROM t IN c.cards) FROM c`, value: `[{"n":"1"},{"n":"2"}]`, want: `"***[{\"n\":\"1\"},{\"n\":\"2\"}]"`},
		{query: `SELECT VALUE ARRAY(SELECT VALUE {"n": t.brand, "k": c.contact} FROM t IN c.cards) FROM c`, value: `[{"n":"v","k":{"phone":"1"}}]`, want: `[{"k":{"phone":"***"},"n":"v"}]`},
		{query: `SELECT ARRAY_CONCAT([c.cards[0]], [c.cards[1]]) AS x FROM c`, value: `{"x":[{"number":"1","brand":"v"},{"number":"2","brand":"w"}]}`, want: `{"x":[{"brand":"v","number":"***"},{"brand":"w","number":"***"}]}`},
		{query: `SELECT VALUE ARRAY_SLICE([c.contact, c.country], 1) FROM c`, value: `[{"phone":"1"}]`, want: `[{"phone":"***"}]`},
		{query: `SELECT VALUE IIF(c.name = "A", [c.country], [c.contact]) FROM c`, value: `[{"phone":"1"}]`, want: `[{"phone":"***"}]`},
		{query: `SELECT VALUE (c.country ?? [c.country, c.contact]) FROM c`, value: `[{"phone":"1"},{"phone":"2"}]`, want: `[{"phone":"***"},{"phone":"***"}]`},
		{query: `SELECT * FROM (SELECT VALUE IIF(c.name = "A", {"contact": c.contact}, {"contact": c.country}) FROM c) s`, value: `{"contact":{"phone":"1","city":"c"}}`, want: `{"contact":{"city":"c","phone":"***"}}`},
		{query: `SELECT * FROM (SELECT * FROM (SELECT VALUE IIF(c.name = "A", {"k": c.contact}, {"k": c.country}) FROM c) s) t`, value: `{"k":{"phone":"1"}}`, want: `{"k":{"phone":"***"}}`},
		{query: `SELECT s.k FROM (SELECT VALUE IIF(c.name = "A", {"k": c.contact}, {"k": c.country}) FROM c) s`, value: `{"k":{"phone":"1"}}`, want: `{"k":{"phone":"***"}}`},
		{query: `SELECT VALUE t.k FROM (SELECT VALUE ARRAY_CONCAT([{"k": c.contact}], [{"k": c.country}]) FROM c) arr JOIN t IN arr`, value: `{"phone":"1"}`, want: `{"phone":"***"}`},
		{query: `SELECT VALUE t FROM t IN (SELECT VALUE [{"k": c.contact}] FROM c)`, value: `{"k":{"phone":"1"}}`, want: `{"k":{"phone":"***"}}`},
		{query: `SELECT VALUE x.k FROM (SELECT * FROM (SELECT VALUE ({"k": c.contact} ?? c.country) FROM c) s) x`, value: `{"phone":"1"}`, want: `{"phone":"***"}`},
		{query: `SELECT VALUE ARRAY(SELECT * FROM (SELECT VALUE IIF(c.name = "A", {"k": c.contact}, {"k": c.country}) FROM c) s) FROM c`, value: `[{"k":{"phone":"1"}}]`, want: `[{"k":{"phone":"***"}}]`},
		{query: `SELECT VALUE ARRAY_CONCAT([c.country], [c.contact])[1] FROM c`, value: `{"phone":"1"}`, want: `{"phone":"***"}`},
		{query: `SELECT VALUE ARRAY_CONCAT([{"k": c.country}], [{"k": c.contact}])[1].k FROM c`, value: `{"phone":"1"}`, want: `{"phone":"***"}`},
		{query: `SELECT VALUE {"a": ARRAY_CONCAT([c.country], [c.contact])} FROM c`, value: `{"a":[{"phone":"1"},{"phone":"2"}]}`, want: `{"a":[{"phone":"***"},{"phone":"***"}]}`},
		{query: `SELECT {"contact": c.contact} AS x, (c.contact ?? c.country) AS y FROM c`, value: `{"x":{"contact":{"phone":"1"}},"y":{"phone":"2","city":"c"}}`, want: `{"x":{"contact":{"phone":"***"}},"y":{"city":"c","phone":"***"}}`},
		{query: `SELECT COUNT(1) AS email FROM c`, value: `{"email":3}`, want: `{"email":"***"}`},
		{query: `SELECT VALUE (c.location ?? c.country) FROM c`, value: `{"type":"Point"}`, want: `"***{\"type\":\"Point\"}"`},
		{query: `SELECT c.email AS e, c.name AS e FROM c`, value: `{"e":"a@x"}`, want: `{"e":"***"}`},
		{query: `SELECT * FROM (SELECT VALUE (c.country ?? c.contact) FROM c) s`, value: `{"phone":"1","city":"c"}`, want: `{"city":"c","phone":"***"}`},
		{query: `SELECT VALUE c.contact FROM c`, value: ` {"city" : "c"} `, want: `{"city":"c"}`},
		{query: `SELECT VALUE c.cards FROM c`, value: ` [] `, want: ` [] `},
	}
	for _, tc := range tests {
		t.Run(tc.query+" "+tc.value, func(t *testing.T) {
			qa, err := analysis.AnalyzeQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			got, err := qa.MaskResult(tc.value, maskingSchema(), maskTag)
			if err != nil || got != tc.want {
				t.Errorf("MaskResult = %s, %v; want %s", got, err, tc.want)
			}
		})
	}

	root := maskingSchema()
	root.Tag = "mask"
	var none *analysis.QueryAnalysis
	if got, err := none.MaskResult(`{"a":"1","b":2}`, root, maskTag); err != nil || got != `{"a":"***","b":"***"}` {
		t.Errorf("MaskResult by a tagged root = %s, %v", got, err)
	}
	if got, err := none.MaskResult(`{"email":"a@x"}`, maskingSchema(), maskTag); err != nil || got != `{"email":"***"}` {
		t.Errorf("MaskResult with no analysis = %s, %v", got, err)
	}
	if got, err := none.MaskResult(`{"b":1, "a":2}`, nil, maskTag); err != nil || got != `{"b":1, "a":2}` {
		t.Errorf("MaskResult with no schema = %s, %v", got, err)
	}
}

func TestMaskResultBelowUnmaskedTags(t *testing.T) {
	schema := maskingSchema()
	schema.Tag = "none"
	schema.Properties["contact"].Tag = "none"
	schema.Properties["cards"].Tag = "none"
	tests := []struct {
		query string
		value string
		want  string
	}{
		{query: `SELECT * FROM c`, value: `{"name":"A","email":"a@x","contact":{"phone":"1","city":"c"},"cards":[{"number":"1"}]}`, want: `{"cards":[{"number":"***"}],"contact":{"city":"c","phone":"***"},"email":"***","name":"A"}`},
		{query: `SELECT c.email AS e, c.contact.phone AS p, c.contact AS k, c.contact.city AS z FROM c`, value: `{"e":"a@x","p":"1","k":{"phone":"1","email":"k"},"z":"c"}`, want: `{"e":"***","k":{"email":"k","phone":"***"},"p":"***","z":"c"}`},
		{query: `SELECT VALUE c.email FROM c`, value: `"a@x"`, want: `"***"`},
		{query: `SELECT VALUE c.name FROM c`, value: `"A"`, want: `"A"`},
	}
	for _, tc := range tests {
		t.Run(tc.query, func(t *testing.T) {
			qa, err := analysis.AnalyzeQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			got, err := qa.MaskResult(tc.value, schema, maskTag)
			if err != nil || got != tc.want {
				t.Errorf("MaskResult = %s, %v; want %s", got, err, tc.want)
			}
		})
	}
	schema.Tag = "mask"
	var none *analysis.QueryAnalysis
	if got, err := none.MaskResult(`{"contact":{"phone":"1"}}`, schema, maskTag); err != nil || got != `{"contact":"***{\"phone\":\"1\"}"}` {
		t.Errorf("MaskResult by a tagged root = %s, %v", got, err)
	}
}

func TestMaskResultTagOrder(t *testing.T) {
	// Each tag masks a value as its own name.
	byName := func(tag string, _ any) (any, bool, error) { return tag, true, nil }
	schema := object(map[string]*document.Schema{
		"contact": {Type: document.Object, Tag: "contact", Properties: map[string]*document.Schema{"phone": {Tag: "phone"}, "city": {}}},
		"cards":   {Type: document.Array, Items: &document.Schema{Type: document.Object, Tag: "card", Properties: map[string]*document.Schema{"brand": {}}}},
		"decks":   {Type: document.Array, Tag: "decks", Items: &document.Schema{Type: document.Object, Tag: "deck", Properties: map[string]*document.Schema{"brand": {}}}},
	})
	tests := []struct{ query, value, want string }{
		{query: `SELECT c.contact.phone AS p, c.contact.city AS t FROM c`, value: `{"p":"1","t":"c"}`, want: `{"p":"phone","t":"contact"}`},
		{query: `SELECT c.cards[0].brand AS b FROM c`, value: `{"b":"v"}`, want: `{"b":"card"}`},
		{query: `SELECT c.decks[0].brand AS b FROM c`, value: `{"b":"v"}`, want: `{"b":"deck"}`},
		{query: `SELECT c.cards[0].nope AS n FROM c`, value: `{"n":"v"}`, want: `{"n":"card"}`},
	}
	for _, tc := range tests {
		qa, err := analysis.AnalyzeQuery(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := qa.MaskResult(tc.value, schema, byName); err != nil || got != tc.want {
			t.Errorf("%s: MaskResult = %s, %v; want %s", tc.query, got, err, tc.want)
		}
	}
}

func TestMaskResultArrayItemTags(t *testing.T) {
	// The items of cards are tagged whole; a computed value that may hold
	// one masks it whole too.
	schema := maskingSchema()
	schema.Properties["cards"].Items.Tag = "mask"
	tests := []struct{ query, value, want string }{
		{query: `SELECT (c.cards ?? c.country) AS x FROM c`, value: `{"x":[{"number":"1","brand":"v"}]}`, want: `{"x":["***{\"brand\":\"v\",\"number\":\"1\"}"]}`},
		{query: `SELECT VALUE IIF(c.name = "A", c.cards, []) FROM c`, value: `[{"number":"1","brand":"v"}]`, want: `["***{\"brand\":\"v\",\"number\":\"1\"}"]`},
		{query: `SELECT VALUE ARRAY_CONCAT(c.cards, [c.name]) FROM c`, value: `[{"number":"1"},"A"]`, want: `["***{\"number\":\"1\"}","***"]`},
		{query: `SELECT VALUE t FROM c JOIN t IN c.cards`, value: `{"number":"1"}`, want: `"***{\"number\":\"1\"}"`},
		{query: `SELECT c.cards FROM c`, value: `{"cards":[{"number":"1"}]}`, want: `{"cards":["***{\"number\":\"1\"}"]}`},
	}
	for _, tc := range tests {
		qa, err := analysis.AnalyzeQuery(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := qa.MaskResult(tc.value, schema, maskTag); err != nil || got != tc.want {
			t.Errorf("%s: MaskResult = %s, %v; want %s", tc.query, got, err, tc.want)
		}
	}
}

func TestMaskResultNestedArrayItemTags(t *testing.T) {
	// grid is an array of rows, each an array of cells: rows tagged "row" by
	// gridRows, cells tagged "cell" by gridCells.
	byName := func(tag string, _ any) (any, bool, error) { return tag, true, nil }
	cell := &document.Schema{Type: document.Object, Properties: map[string]*document.Schema{"v": {}}}
	gridRows := object(map[string]*document.Schema{"grid": {Type: document.Array, Items: &document.Schema{Type: document.Array, Tag: "row", Items: cell}}, "other": {}})
	cellTagged := *cell
	cellTagged.Tag = "cell"
	gridCells := object(map[string]*document.Schema{"grid": {Type: document.Array, Items: &document.Schema{Type: document.Array, Items: &cellTagged}}, "other": {}})
	tests := []struct {
		schema             *document.Schema
		query, value, want string
	}{
		{schema: gridRows, query: `SELECT (c.grid ?? c.other) AS x FROM c`, value: `{"x":[[{"v":1}],[{"v":2}]]}`, want: `{"x":["row","row"]}`},
		{schema: gridRows, query: `SELECT c.grid AS x FROM c`, value: `{"x":[[{"v":1}]]}`, want: `{"x":["row"]}`},
		{schema: gridRows, query: `SELECT VALUE IIF(c.v, c.grid, []) FROM c`, value: `[[{"v":1}]]`, want: `["row"]`},
		{schema: gridRows, query: `SELECT VALUE r FROM c JOIN r IN c.grid`, value: `[{"v":1}]`, want: `"row"`},
		{schema: gridRows, query: `SELECT c.grid[0] AS r FROM c`, value: `{"r":[{"v":1}]}`, want: `{"r":"row"}`},
		{schema: gridCells, query: `SELECT (c.grid ?? c.other) AS x FROM c`, value: `{"x":[[{"v":1},{"v":2}]]}`, want: `{"x":[["cell","cell"]]}`},
		{schema: gridCells, query: `SELECT VALUE x FROM c JOIN r IN c.grid JOIN x IN r`, value: `{"v":1}`, want: `"cell"`},
		{schema: gridCells, query: `SELECT c.grid[0][1] AS x FROM c`, value: `{"x":{"v":1}}`, want: `{"x":"cell"}`},
		// Values shaped as the query does not return them are still masked by
		// the tags at every level their sources' schemas declare.
		{schema: gridCells, query: `SELECT (c.grid ?? c.other) AS x FROM c`, value: `{"x":{"v":1}}`, want: `{"x":{"v":"cell"}}`},
		{schema: gridCells, query: `SELECT VALUE IIF(c.v, c.grid, []) FROM c`, value: `"s"`, want: `"` + document.DerivedTag + `"`},
		{schema: gridCells, query: `SELECT c.grid AS x FROM c`, value: `"s"`, want: `"cell"`},
		{schema: gridRows, query: `SELECT c.other[0] AS x FROM c`, value: `{"x":"o"}`, want: `{"x":"o"}`},
	}
	for _, tc := range tests {
		qa, err := analysis.AnalyzeQuery(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := qa.MaskResult(tc.value, tc.schema, byName); err != nil || got != tc.want {
			t.Errorf("%s: MaskResult = %s, %v; want %s", tc.query, got, err, tc.want)
		}
	}
	qa, err := analysis.AnalyzeQuery(`SELECT * FROM c JOIN r IN c.grid JOIN x IN r WHERE x.v = 1`)
	if err != nil {
		t.Fatal(err)
	}
	if _, tag := qa.MaskedPredicate(gridCells); tag != "cell" {
		t.Errorf("MaskedPredicate through two IN aliases = %q, want cell", tag)
	}
}

func TestMaskResultErrors(t *testing.T) {
	fail := func(string, any) (any, bool, error) { return nil, true, errors.New("failed") }
	for query, want := range map[string]string{
		`SELECT VALUE c.email FROM c`: "failed to mask scalar value: failed",
		`SELECT c.email FROM c`:       "failed to mask document: failed",
		`SELECT * FROM c`:             "failed to mask document: failed",
	} {
		qa, err := analysis.AnalyzeQuery(query)
		if err != nil {
			t.Fatal(err)
		}
		value := `{"email":"a@x"}`
		if strings.Contains(query, "VALUE") {
			value = `"a@x"`
		}
		if _, err := qa.MaskResult(value, maskingSchema(), fail); err == nil || err.Error() != want {
			t.Errorf("%s: MaskResult error = %v, want %s", query, err, want)
		}
	}
}

func TestMaskedPredicateTag(t *testing.T) {
	schema := object(map[string]*document.Schema{"a": object(map[string]*document.Schema{
		"b": {Type: document.Array, Tag: "b", Items: object(map[string]*document.Schema{"c": {Tag: "c"}})},
		"d": {Type: document.Array, Items: &document.Schema{Type: document.Object, Tag: "d", Properties: map[string]*document.Schema{"e": {}}}},
	})})
	container, a, b := analysis.ItemSelector("container"), analysis.ItemSelector("a"), analysis.ItemSelector("b")
	tests := []struct {
		path analysis.FieldPath
		want string
	}{
		{path: analysis.FieldPath{container, a, b}, want: "b"},
		{path: analysis.FieldPath{container, a, b, analysis.ArraySelector("1", 1), analysis.ItemSelector("c")}, want: "b"},
		{path: analysis.FieldPath{container, a, analysis.ItemSelector("c")}},
		{path: analysis.FieldPath{container, a, analysis.ItemSelector("d"), analysis.ItemSelector("e")}, want: "d"},
		{path: analysis.FieldPath{container}, want: "b"},
		{path: analysis.FieldPath{container, analysis.ItemSelector("x")}},
		{path: analysis.FieldPath{container, a, analysis.ItemSelector("d"), analysis.ArraySelector("0", 0)}, want: "d"},
	}
	for _, tc := range tests {
		qa := &analysis.QueryAnalysis{Predicates: []analysis.FieldPath{tc.path}}
		if _, tag := qa.MaskedPredicate(schema); tag != tc.want {
			t.Errorf("MaskedPredicate(%s) = %q, want %q", tc.path, tag, tc.want)
		}
	}
}

func TestMaskedPredicate(t *testing.T) {
	tests := []struct {
		query string
		path  string
	}{
		{query: `SELECT * FROM c WHERE c.email != "a@x"`, path: "c.email"},
		{query: `SELECT * FROM c WHERE c.name = "A" AND c.contact.phone = "1"`, path: "c.contact.phone"},
		{query: `SELECT * FROM c WHERE CONTAINS(c.email, "a")`, path: "c.email"},
		{query: `SELECT * FROM c WHERE c.cards[1].number = "1"`, path: "c.cards[1].number"},
		{query: `SELECT * FROM c WHERE c.location.type = "Point"`, path: "c.location.type"},
		{query: `SELECT * FROM c WHERE c.contact = {"phone": "1", "city": "c"}`, path: "c.contact"},
		{query: `SELECT * FROM c WHERE ARRAY_CONTAINS(c.cards, {"number": "1"}, true)`, path: "c.cards"},
		{query: `SELECT * FROM c WHERE c.cards[0] = {"number": "1"}`, path: "c.cards[0]"},
		{query: `SELECT * FROM c WHERE IS_DEFINED(c)`, path: "c"},
		{query: `SELECT * FROM (SELECT VALUE IIF(c.name = "A", {"k": c.contact}, {"k": c.country}) FROM c) s WHERE s.k.phone = "1"`, path: "c.contact.phone"},
		{query: `SELECT * FROM (SELECT * FROM (SELECT VALUE {"k": c.contact} FROM c) x) s WHERE s.k.phone = "1"`, path: "c.contact.phone"},
		{query: `SELECT * FROM (SELECT VALUE ARRAY_CONCAT([{"k": c.contact}], []) FROM c) arr JOIN t IN arr WHERE t.k.phone = "1"`, path: "c.contact.phone"},
		{query: `SELECT * FROM c WHERE c.contact.city = "c"`},
		{query: `SELECT * FROM c WHERE c.cards[1].brand = "v" AND c.name IN ("A", "B")`},
		{query: `SELECT * FROM c WHERE c.cards.number = "1"`, path: "c.cards.number"},
		{query: `SELECT * FROM c JOIN t IN c.cards WHERE t.number = "1"`, path: "c.cards.number"},
		{query: `SELECT * FROM c WHERE EXISTS(SELECT VALUE t FROM t IN c.cards WHERE t.number = "1")`, path: "c.cards.number"},
		{query: `SELECT * FROM c JOIN t IN c.cards WHERE t.brand = "v"`},
		{query: `SELECT c.email FROM c`},
	}
	for _, tc := range tests {
		t.Run(tc.query, func(t *testing.T) {
			qa, err := analysis.AnalyzeQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			path, tag := qa.MaskedPredicate(maskingSchema())
			if path.String() != tc.path || (tag != "") != (tc.path != "") {
				t.Errorf("MaskedPredicate = %s, %q; want %s", path, tag, tc.path)
			}
			if _, tag := qa.MaskedPredicate(nil); tag != "" {
				t.Errorf("MaskedPredicate with no schema = %q", tag)
			}
		})
	}
	var none *analysis.QueryAnalysis
	if _, tag := none.MaskedPredicate(maskingSchema()); tag != "" {
		t.Errorf("MaskedPredicate with no analysis = %q", tag)
	}
}

func TestMasking(t *testing.T) {
	analyze := func(query string) []*analysis.QueryAnalysis {
		qa, err := analysis.AnalyzeQuery(query)
		if err != nil {
			t.Fatal(err)
		}
		return []*analysis.QueryAnalysis{qa}
	}
	masking := analysis.NewMasking(analyze(`SELECT * FROM c`), maskingSchema())
	if err := masking.Check(context.Background()); err != nil {
		t.Errorf("Check = %v", err)
	}
	rows := [][]string{{`{"name":"A","email":"a@x"}`}, {`{"email":"a@x"}`, ""}, {}}
	for i := range 2 {
		if err := masking.MaskResult(i, nil, rows, maskTag); err != nil {
			t.Fatal(err)
		}
	}
	if want := [][]string{{`{"email":"***","name":"A"}`}, {`{"email":"a@x"}`, ""}, {}}; !reflect.DeepEqual(rows, want) {
		t.Errorf("MaskResult = %q, want %q", rows, want)
	}

	refused := analysis.NewMasking(analyze(`SELECT * FROM c WHERE c.contact.phone = "1"`), maskingSchema())
	want := document.Refusal{Message: `using masked path "c.contact.phone" in WHERE clause is not allowed`, Condition: true}
	var refusal *document.Refusal
	if err := refused.Check(context.Background()); !errors.As(err, &refusal) || *refusal != want {
		t.Errorf("Check of a query testing a masked path = %v, want %+v", err, want)
	}
	if err := refused.MaskResult(0, nil, nil, maskTag); !errors.As(err, &refusal) || *refusal != want {
		t.Errorf("MaskResult of a query testing a masked path = %v, want %+v", err, want)
	}
	for _, queries := range [][]*analysis.QueryAnalysis{nil, append(analyze(`SELECT * FROM c`), analyze(`SELECT * FROM c`)...)} {
		if err := analysis.NewMasking(queries, maskingSchema()).MaskResult(0, nil, nil, maskTag); err == nil || err.Error() != "expected one span for CosmosDB" {
			t.Errorf("MaskResult of %d queries = %v", len(queries), err)
		}
	}
}

func TestMaskResultRootArraySchema(t *testing.T) {
	// A container whose schema is an array reads each document as one of its
	// items. A scalar shaped as no query returns is masked by the tags of
	// every level, and stops at a level with none.
	byName := func(tag string, _ any) (any, bool, error) { return tag, true, nil }
	item := func(tag string) *document.Schema {
		return &document.Schema{Type: document.Object, Tag: tag, Properties: map[string]*document.Schema{"v": {Tag: "mask"}}}
	}
	plain := &document.Schema{Type: document.Array, Items: item("")}
	tagged := &document.Schema{Type: document.Array, Items: item("row")}
	leaves := &document.Schema{Type: document.Array, Items: &document.Schema{Tag: "leaf"}}
	tests := []struct {
		schema             *document.Schema
		query, value, want string
	}{
		{schema: plain, query: `SELECT c FROM c`, value: `"s"`, want: `"s"`},
		{schema: plain, query: `SELECT x FROM c JOIN x IN c`, value: `"s"`, want: `"s"`},
		{schema: plain, query: `SELECT c FROM c`, value: `{"c":{"v":"1"}}`, want: `{"c":{"v":"mask"}}`},
		{schema: tagged, query: `SELECT (c ?? 1) AS x FROM c`, value: `"s"`, want: `"row"`},
		{schema: tagged, query: `SELECT c[0] AS z FROM c`, value: `"s"`, want: `"row"`},
		{schema: tagged, query: `SELECT VALUE c[0] FROM c`, value: `[{"v":"1"}]`, want: `"row"`},
		{schema: leaves, query: `SELECT c FROM c`, value: `"s"`, want: `"leaf"`},
	}
	for _, tc := range tests {
		qa, err := analysis.AnalyzeQuery(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := qa.MaskResult(tc.value, tc.schema, byName); err != nil || got != tc.want {
			t.Errorf("%s: MaskResult = %s, %v; want %s", tc.query, got, err, tc.want)
		}
	}
}

func TestMaskResultDefaultTag(t *testing.T) {
	byTag := func(tag string, _ any) (any, bool, error) {
		return "[" + tag + "]", true, nil
	}
	schema := &document.Schema{
		Type:       document.Object,
		DefaultTag: "__bb_coll_c#1",
		Properties: map[string]*document.Schema{
			"public": {Exempt: true},
			"secret": {Tag: "bb.secret#1"},
			"nested": {
				Type:       document.Object,
				DefaultTag: "__bb_nested#1",
				Properties: map[string]*document.Schema{"ok": {Exempt: true}},
			},
			"inherited": {
				Type:       document.Object,
				Properties: map[string]*document.Schema{"ok": {Exempt: true}},
			},
		},
	}

	tests := []struct {
		query, value, want string
	}{
		{query: `SELECT c.secret FROM c`, value: `{"secret":"s"}`, want: `{"secret":"[bb.secret#1]"}`},
		{query: `SELECT c.public FROM c`, value: `{"public":"p"}`, want: `{"public":"p"}`},
		{query: `SELECT c.extra FROM c`, value: `{"extra":"e"}`, want: `{"extra":"[__bb_coll_c#1]"}`},
		{query: `SELECT c.extra FROM c`, value: `{"extra":{"deep":"e"}}`, want: `{"extra":{"deep":"[__bb_coll_c#1]"}}`},
		{query: `SELECT c.inherited FROM c`, value: `{"inherited":{"ok":"1","other":"2"}}`, want: `{"inherited":{"ok":"1","other":"[__bb_coll_c#1]"}}`},
		{query: `SELECT * FROM c`, value: `{"public":"p","secret":"s","extra":"e","nested":{"ok":"1","other":"2"}}`, want: `{"extra":"[__bb_coll_c#1]","nested":{"ok":"1","other":"[__bb_nested#1]"},"public":"p","secret":"[bb.secret#1]"}`},
		{query: `SELECT VALUE c.extra FROM c`, value: `"e"`, want: `"[__bb_coll_c#1]"`},
		{query: `SELECT VALUE c.public FROM c`, value: `"p"`, want: `"p"`},
	}
	for _, tc := range tests {
		t.Run(tc.query, func(t *testing.T) {
			qa, err := analysis.AnalyzeQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			got, err := qa.MaskResult(tc.value, schema, byTag)
			if err != nil || got != tc.want {
				t.Errorf("MaskResult = %s, %v; want %s", got, err, tc.want)
			}
		})
	}

	// Predicates: exempt fields allowed; unknown and tagged fields refused cleanly without leaking raw tags.
	for _, allowed := range []string{
		`SELECT * FROM c WHERE c.public = "x"`,
		`SELECT * FROM c WHERE c.public.sub = "x"`,
		`SELECT * FROM c WHERE c.nested.ok = "1"`,
		`SELECT * FROM c WHERE c.inherited.ok = "1"`,
	} {
		qa, err := analysis.AnalyzeQuery(allowed)
		if err != nil {
			t.Fatal(err)
		}
		if err := analysis.NewMasking([]*analysis.QueryAnalysis{qa}, schema).Check(context.Background()); err != nil {
			t.Errorf("Check(%s) = %v; want nil", allowed, err)
		}
	}
	for _, tc := range []struct {
		query string
		want  string
	}{
		{query: `SELECT * FROM c WHERE c.extra = "x"`, want: `using masked path "c.extra" in WHERE clause is not allowed`},
		{query: `SELECT * FROM c WHERE c.secret = "x"`, want: `using masked path "c.secret" in WHERE clause is not allowed`},
		{query: `SELECT * FROM c WHERE c.nested = {"ok": "1"}`, want: `using masked path "c.nested" in WHERE clause is not allowed`},
		{query: `SELECT * FROM c WHERE c.inherited.other = "2"`, want: `using masked path "c.inherited.other" in WHERE clause is not allowed`},
	} {
		qa, err := analysis.AnalyzeQuery(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		err = analysis.NewMasking([]*analysis.QueryAnalysis{qa}, schema).Check(context.Background())
		var refusal *document.Refusal
		if !errors.As(err, &refusal) || refusal.Message != tc.want || !refusal.Condition {
			t.Errorf("Check(%s) = %v; want refusal %q", tc.query, err, tc.want)
		}
		if strings.Contains(refusal.Message, "__bb_") || strings.Contains(refusal.Message, "bb.secret") {
			t.Errorf("refusal leaked raw tag: %q", refusal.Message)
		}
	}
}

func TestMaskResultDerivedLeaks(t *testing.T) {
	// Masker distinguishes partial "email" masking from full DerivedTag masking.
	mask := func(tag string, value any) (any, bool, error) {
		switch tag {
		case document.DerivedTag:
			return "FULL_MASK", true, nil
		case "email":
			return "PARTIAL_EMAIL", true, nil
		case "phone":
			return "PARTIAL_PHONE", true, nil
		default:
			return value, false, nil
		}
	}
	// Legacy masker does not handle DerivedTag and expects fallback to source tag.
	legacyMask := func(tag string, value any) (any, bool, error) {
		switch tag {
		case "email":
			return "PARTIAL_EMAIL", true, nil
		case "phone":
			return "PARTIAL_PHONE", true, nil
		default:
			return value, false, nil
		}
	}
	schema := object(map[string]*document.Schema{
		"name":    {},
		"email":   {Tag: "email"},
		"contact": object(map[string]*document.Schema{"phone": {Tag: "phone"}, "city": {}}),
	})

	tests := []struct {
		name   string
		query  string
		value  string
		maskFn document.MaskFunc
		want   string
	}{
		{
			name:   "plain field keeps partial masker",
			query:  `SELECT c.email FROM c`,
			value:  `{"email":"alice@example.com"}`,
			maskFn: mask,
			want:   `{"email":"PARTIAL_EMAIL"}`,
		},
		{
			name:   "SUBSTRING invokes DerivedTag",
			query:  `SELECT SUBSTRING(c.email, 2, 6) AS sub FROM c`,
			value:  `{"sub":"ice@ex"}`,
			maskFn: mask,
			want:   `{"sub":"FULL_MASK"}`,
		},
		{
			name:   "SELECT VALUE SUBSTRING invokes DerivedTag",
			query:  `SELECT VALUE SUBSTRING(c.email, 2, 6) FROM c`,
			value:  `"ice@ex"`,
			maskFn: mask,
			want:   `"FULL_MASK"`,
		},
		{
			name:   "SUBSTRING falls back to source tag when DerivedTag unhandled",
			query:  `SELECT SUBSTRING(c.email, 2, 6) AS sub FROM c`,
			value:  `{"sub":"ice@ex"}`,
			maskFn: legacyMask,
			want:   `{"sub":"PARTIAL_EMAIL"}`,
		},
		{
			name:   "ToString on object with tagged child invokes DerivedTag",
			query:  `SELECT ToString(c.contact) AS s FROM c`,
			value:  `{"s":"{\"phone\":\"555-1234\",\"city\":\"NYC\"}"}`,
			maskFn: mask,
			want:   `{"s":"FULL_MASK"}`,
		},
		{
			name:   "SELECT VALUE ToString on object with tagged child invokes DerivedTag",
			query:  `SELECT VALUE ToString(c.contact) FROM c`,
			value:  `"{\"phone\":\"555-1234\",\"city\":\"NYC\"}"`,
			maskFn: mask,
			want:   `"FULL_MASK"`,
		},
		{
			name:   "ToString falls back to child tag when DerivedTag unhandled",
			query:  `SELECT ToString(c.contact) AS s FROM c`,
			value:  `{"s":"{\"phone\":\"555-1234\",\"city\":\"NYC\"}"}`,
			maskFn: legacyMask,
			want:   `{"s":"PARTIAL_PHONE"}`,
		},
		{
			name:   "non-opaque object path holding unexpected scalar is masked",
			query:  `SELECT c.contact FROM c`,
			value:  `{"contact":"raw-scalar"}`,
			maskFn: mask,
			want:   `{"contact":"FULL_MASK"}`,
		},
		{
			name:   "untagged expression stays unmasked",
			query:  `SELECT SUBSTRING(c.name, 1, 3) AS sub FROM c`,
			value:  `{"sub":"Ali"}`,
			maskFn: mask,
			want:   `{"sub":"Ali"}`,
		},
		{
			name:   "computed array still masks members individually",
			query:  `SELECT VALUE ARRAY_CONCAT([{"k": c.contact}], [c.name]) FROM c`,
			value:  `[{"k":{"phone":"555-1234","city":"NYC"}},"Alice"]`,
			maskFn: mask,
			want:   `[{"k":{"city":"NYC","phone":"PARTIAL_PHONE"}},"Alice"]`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			qa, err := analysis.AnalyzeQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			got, err := qa.MaskResult(tc.value, schema, tc.maskFn)
			if err != nil || got != tc.want {
				t.Errorf("MaskResult = %s, %v; want %s", got, err, tc.want)
			}
		})
	}

	// Unrecognized tags act as untagged: DerivedTag must not fire unless a source tag masks.
	unhandledRootSchema := &document.Schema{
		Type: document.Object,
		Tag:  "none",
		Properties: map[string]*document.Schema{
			"name":  {Type: document.Other},
			"email": {Type: document.Other, Tag: "email"},
			"contact": {
				Type: document.Object,
				Tag:  "none",
				Properties: map[string]*document.Schema{
					"city":  {Type: document.Other, Tag: "none"},
					"phone": {Type: document.Other, Tag: "phone"},
				},
			},
		},
	}
	for _, tc := range []struct {
		name, query, value, want string
	}{
		{"SUBSTRING on field under unhandled root tag stays unmasked", `SELECT VALUE SUBSTRING(c.name, 0, 3) FROM c`, `"Ali"`, `"Ali"`},
		{"SUBSTRING on masked field under unhandled root tag invokes DerivedTag", `SELECT VALUE SUBSTRING(c.email, 0, 3) FROM c`, `"ali"`, `"FULL_MASK"`},
		{"ToString on object with unhandled tag and masked child invokes DerivedTag", `SELECT VALUE ToString(c.contact) FROM c`, `"{\"phone\":\"555\"}"`, `"FULL_MASK"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa, err := analysis.AnalyzeQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			got, err := qa.MaskResult(tc.value, unhandledRootSchema, mask)
			if err != nil || got != tc.want {
				t.Errorf("MaskResult = %s, %v; want %s", got, err, tc.want)
			}
		})
	}
}
