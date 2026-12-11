package document_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/bytebase/omni/document"
)

func object(properties map[string]*document.Schema) *document.Schema {
	return &document.Schema{Type: document.Object, Properties: properties}
}

func array(items *document.Schema) *document.Schema {
	return &document.Schema{Type: document.Array, Items: items}
}

var (
	plain  = &document.Schema{}
	masked = &document.Schema{Tag: "mask"}
)

// maskTag masks the values tagged "mask", an object or array with the JSON it
// encodes, and no others.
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

func TestMaskJSON(t *testing.T) {
	contact := object(map[string]*document.Schema{"phone": masked, "city": plain})
	tests := []struct {
		name   string
		schema *document.Schema
		input  string
		want   string
	}{
		{name: "no schema keeps the text", input: `{"b":1, "a":2}`, want: `{"b":1, "a":2}`},
		{name: "empty text", schema: masked},
		{name: "untagged", schema: object(map[string]*document.Schema{"name": plain}), input: `{"name":"Alice","age":3}`, want: `{"age":3,"name":"Alice"}`},
		{name: "nested object", schema: object(map[string]*document.Schema{"contact": contact}), input: `{"contact":{"phone":"1","city":"NYC"},"phone":"2"}`, want: `{"contact":{"city":"NYC","phone":"***"},"phone":"2"}`},
		{name: "array items", schema: object(map[string]*document.Schema{"tags": array(masked)}), input: `{"tags":["a",1,null]}`, want: `{"tags":["***","***","***"]}`},
		{name: "array of objects", schema: array(contact), input: `[{"phone":"1"},{"city":"c"}]`, want: `[{"phone":"***"},{"city":"c"}]`},
		{name: "array of arrays", schema: array(array(masked)), input: `[["a"],["b"]]`, want: `[["***"],["***"]]`},
		{name: "a field not declared an array holding one masks each item", schema: object(map[string]*document.Schema{"contact": contact}), input: `{"contact":[{"phone":"1"},{"phone":"2","city":"c"}]}`, want: `{"contact":[{"phone":"***"},{"city":"c","phone":"***"}]}`},
		{name: "an array's unwound scalar", schema: object(map[string]*document.Schema{"tags": array(masked)}), input: `{"tags":"a"}`, want: `{"tags":"***"}`},
		{name: "an array's unwound object", schema: object(map[string]*document.Schema{"friends": array(contact)}), input: `{"friends":{"phone":"1","city":"c"}}`, want: `{"friends":{"city":"c","phone":"***"}}`},
		{name: "an array with no items", schema: object(map[string]*document.Schema{"tags": array(nil)}), input: `{"tags":["a",{"b":1}],"x":"a"}`, want: `{"tags":["a",{"b":1}],"x":"a"}`},
		{name: "a tagged object is masked whole", schema: object(map[string]*document.Schema{"profile": {Type: document.Object, Tag: "mask", Properties: map[string]*document.Schema{"ssn": plain}}}), input: `{"profile":{"ssn":"1"}}`, want: `{"profile":"***{\"ssn\":\"1\"}"}`},
		{name: "a tagged array is masked whole", schema: object(map[string]*document.Schema{"tags": {Type: document.Array, Tag: "mask", Items: plain}}), input: `{"tags":["a","b"]}`, want: `{"tags":"***[\"a\",\"b\"]"}`},
		{name: "a tagged array's unwound scalar", schema: object(map[string]*document.Schema{"tags": {Type: document.Array, Tag: "mask"}}), input: `{"tags":"a"}`, want: `{"tags":"***"}`},
		{name: "a tag that names no masking leaves a value below it untagged", schema: object(map[string]*document.Schema{"profile": {Type: document.Object, Tag: "none", Properties: map[string]*document.Schema{"city": plain}}}), input: `{"profile":{"city":"c","x":"1"}}`, want: `{"profile":{"city":"c","x":"1"}}`},
		{name: "a tagged field below a tag that names no masking", schema: &document.Schema{Type: document.Object, Tag: "none", Properties: map[string]*document.Schema{"profile": {Type: document.Object, Tag: "none", Properties: map[string]*document.Schema{"ssn": masked, "city": plain}}}}, input: `{"profile":{"ssn":"1","city":"c"}}`, want: `{"profile":{"city":"c","ssn":"***"}}`},
		{name: "tagged items below a tag that names no masking", schema: object(map[string]*document.Schema{"tags": {Type: document.Array, Tag: "none", Items: masked}}), input: `{"tags":["a"]}`, want: `{"tags":["***"]}`},
		{name: "an unwound item below a tag that names no masking", schema: object(map[string]*document.Schema{"tags": {Type: document.Array, Tag: "none", Items: masked}}), input: `{"tags":"a"}`, want: `{"tags":"***"}`},
		{name: "a tag that masks hides the tags below it", schema: object(map[string]*document.Schema{"profile": {Type: document.Object, Tag: "mask", Properties: map[string]*document.Schema{"ssn": masked}}}), input: `{"profile":{"ssn":"1"}}`, want: `{"profile":"***{\"ssn\":\"1\"}"}`},
		{name: "a tagged root", schema: masked, input: `"raw"`, want: `"***"`},
		{name: "a number keeps its digits", schema: object(map[string]*document.Schema{"email": masked}), input: `{"id":9007199254740993,"email":"a","f":1.50}`, want: `{"email":"***","f":1.50,"id":9007199254740993}`},
		{name: "a root that is not an object", schema: object(map[string]*document.Schema{"a": masked}), input: `"raw"`, want: `"raw"`},
		{name: "extended JSON", schema: object(map[string]*document.Schema{"_id": object(map[string]*document.Schema{"$oid": plain}), "email": masked}), input: `{"_id":{"$oid":"65"},"email":"a"}`, want: `{"_id":{"$oid":"65"},"email":"***"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := document.MaskJSON(tc.input, tc.schema, maskTag)
			if err != nil || got != tc.want {
				t.Errorf("MaskJSON = %s, %v; want %s", got, err, tc.want)
			}
		})
	}
}

func TestMaskJSONErrors(t *testing.T) {
	for text, want := range map[string]string{
		`{`:         "failed to unmarshal document: unexpected end of JSON input",
		`{"a":1} x`: "failed to unmarshal document: invalid character 'x' after top-level value",
	} {
		if _, err := document.MaskJSON(text, masked, maskTag); err == nil || err.Error() != want {
			t.Errorf("MaskJSON(%s) error = %v, want %s", text, err, want)
		}
	}
	failed := errors.New("failed")
	fail := func(string, any) (any, bool, error) { return nil, true, failed }
	for _, schema := range []*document.Schema{masked, array(masked), object(map[string]*document.Schema{"a": masked})} {
		if _, err := document.MaskJSON(`{"a":1}`, schema, fail); !errors.Is(err, failed) {
			t.Errorf("mask error = %v", err)
		}
	}
	if _, err := document.Mask([]any{"a"}, array(masked), fail); !errors.Is(err, failed) {
		t.Errorf("item error = %v", err)
	}
}

func TestTagged(t *testing.T) {
	tests := []struct {
		schema *document.Schema
		want   bool
	}{
		{schema: nil},
		{schema: plain},
		{schema: masked, want: true},
		{schema: object(map[string]*document.Schema{"a": plain, "b": nil})},
		{schema: object(map[string]*document.Schema{"a": object(map[string]*document.Schema{"b": masked})}), want: true},
		{schema: array(nil)},
		{schema: array(array(masked)), want: true},
	}
	for i, tc := range tests {
		if got := tc.schema.Tagged(); got != tc.want {
			t.Errorf("case %d: Tagged() = %v, want %v", i, got, tc.want)
		}
	}
}

func TestMaskJSONDefaultTag(t *testing.T) {
	byTag := func(tag string, _ any) (any, bool, error) {
		return "[" + tag + "]", true, nil
	}
	schema := &document.Schema{
		Type:       document.Object,
		DefaultTag: "default",
		Properties: map[string]*document.Schema{
			"exempt": {Exempt: true},
			"strong": {Tag: "strong"},
			"nested": {
				Type:       document.Object,
				DefaultTag: "nested_default",
				Properties: map[string]*document.Schema{
					"ok": {Exempt: true},
				},
			},
			"inherited_obj": {
				Type: document.Object,
				Properties: map[string]*document.Schema{
					"ok": {Exempt: true},
				},
			},
		},
	}
	input := `{"exempt":{"sub":"a"},"strong":"c","extra":{"deep":"d","arr":["x",{"y":1}]},"nested":{"ok":"e","hidden":"f"},"inherited_obj":{"ok":"g","other":"h"}}`
	want := `{"exempt":{"sub":"a"},"extra":{"arr":["[default]",{"y":"[default]"}],"deep":"[default]"},"inherited_obj":{"ok":"g","other":"[default]"},"nested":{"hidden":"[nested_default]","ok":"e"},"strong":"[strong]"}`
	got, err := document.MaskJSON(input, schema, byTag)
	if err != nil || got != want {
		t.Errorf("MaskJSON = %s, %v; want %s", got, err, want)
	}
	if !(&document.Schema{Type: document.Object, DefaultTag: "default"}).Tagged() {
		t.Error("Tagged() with DefaultTag = false, want true")
	}
	if (&document.Schema{Type: document.Object, Exempt: true}).Tagged() {
		t.Error("Tagged() with Exempt only = true, want false")
	}
}

func TestDatabaseSchemaFor(t *testing.T) {
	var called []string
	defaultSchema := &document.Schema{DefaultTag: "PII"}
	explicitSchema := object(map[string]*document.Schema{"email": masked})
	errBoom := errors.New("boom")

	db := &document.Database{
		Tables: []document.Table{
			{Name: "users", Schema: explicitSchema},
			{Name: "exempt", Schema: nil},
		},
		Default: func(table string) (*document.Schema, error) {
			called = append(called, table)
			if table == "broken" {
				return nil, errBoom
			}
			return defaultSchema, nil
		},
	}

	if got, err := db.SchemaFor("users"); err != nil || got != explicitSchema {
		t.Errorf("SchemaFor(users) = %v, %v; want explicitSchema", got, err)
	}
	if got, err := db.SchemaFor("exempt"); err != nil || got != nil {
		t.Errorf("SchemaFor(exempt) = %v, %v; want nil, nil", got, err)
	}
	if len(called) != 0 {
		t.Errorf("Default called for listed tables: %v", called)
	}
	if got, err := db.SchemaFor("other"); err != nil || got != defaultSchema {
		t.Errorf("SchemaFor(other) = %v, %v; want defaultSchema", got, err)
	}
	if _, err := db.SchemaFor("broken"); !errors.Is(err, errBoom) {
		t.Errorf("SchemaFor(broken) error = %v, want %v", err, errBoom)
	}

	noDefault := &document.Database{Tables: db.Tables}
	if got, err := noDefault.SchemaFor("other"); err != nil || got != nil {
		t.Errorf("SchemaFor without Default = %v, %v; want nil, nil", got, err)
	}
	var nilDB *document.Database
	if got, err := nilDB.SchemaFor("users"); err != nil || got != nil {
		t.Errorf("nil Database.SchemaFor = %v, %v; want nil, nil", got, err)
	}
}
