package analysis_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/document"
	"github.com/bytebase/omni/elasticsearch/analysis"
)

// maskingSchema tags email, contact.phone, and the voter of each of votes'
// items, and tags other with a tag maskTag does not mask.
func maskingSchema() *document.Schema {
	plain, tagged := &document.Schema{}, &document.Schema{Tag: "mask"}
	return &document.Schema{Properties: map[string]*document.Schema{
		"name":    plain,
		"email":   tagged,
		"other":   {Tag: "none"},
		"tags":    {Type: document.Array, Items: tagged},
		"contact": {Type: document.Object, Properties: map[string]*document.Schema{"phone": tagged, "city": plain}},
		"votes":   {Type: document.Array, Items: &document.Schema{Type: document.Object, Properties: map[string]*document.Schema{"voter": tagged}}},
	}}
}

func maskTag(tag string, value any) (any, bool, error) {
	if tag != "mask" {
		return value, false, nil
	}
	return "***", true, nil
}

func TestFieldTag(t *testing.T) {
	for path, want := range map[string]string{
		"email":              "mask",
		"email.keyword":      "mask",
		"contact.phone":      "mask",
		"tags":               "mask",
		"votes.voter":        "mask",
		"name":               "",
		"contact":            "",
		"contact.city":       "",
		"contact.unknown":    "",
		"deeply.nested.path": "",
		"":                   "",
	} {
		if got := analysis.FieldTag(path, maskingSchema()); got != want {
			t.Errorf("FieldTag(%q) = %q, want %q", path, got, want)
		}
	}
	if got := analysis.FieldTag("email", nil); got != "" {
		t.Errorf("FieldTag with no schema = %q", got)
	}
}

func TestSchemaMasker(t *testing.T) {
	masker := analysis.SchemaMasker(maskingSchema(), maskTag)
	source := map[string]any{"email": "a@x", "name": "A", "contact": []any{map[string]any{"phone": "1", "city": "c"}}}
	want := map[string]any{"email": "***", "name": "A", "contact": []any{map[string]any{"phone": "***", "city": "c"}}}
	if got, err := masker.Source(source); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Source = %v, %v; want %v", got, err, want)
	}
	tests := []struct {
		path        string
		value, want any
	}{
		{path: "email", value: "a@x", want: "***"},
		{path: "email", value: []any{"a", map[string]any{"k": "b"}}, want: []any{"***", map[string]any{"k": "***"}}},
		{path: "name", value: "A", want: "A"},
		{path: "other", value: "o", want: "o"},
	}
	for _, tc := range tests {
		if got, err := masker.Field(tc.path, tc.value); err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Field(%q) = %v, %v; want %v", tc.path, got, err, tc.want)
		}
	}
}

func TestRequestMaskedPredicate(t *testing.T) {
	a := &analysis.RequestAnalysis{PredicateFields: []string{"name", "contact.phone", "email"}}
	if field, tag := a.MaskedPredicate(maskingSchema()); field != "contact.phone" || tag != "mask" {
		t.Errorf("MaskedPredicate = %q, %q", field, tag)
	}
	if field, tag := a.MaskedPredicate(nil); field != "" || tag != "" {
		t.Errorf("MaskedPredicate with no schema = %q, %q", field, tag)
	}
}

func TestMaskSourceField(t *testing.T) {
	tests := []struct{ field, value, want string }{
		{field: "email", value: `"a@x"`, want: `"***"`},
		{field: "name", value: `"A"`, want: `"A"`},
		{field: "contact", value: `{"phone":"1","city":"c"}`, want: `{"city":"c","phone":"***"}`},
		{field: "unknown", value: `{"b":1, "a":2}`, want: `{"b":1, "a":2}`},
	}
	for _, tc := range tests {
		if got, err := analysis.MaskSourceField(tc.field, tc.value, maskingSchema(), maskTag); err != nil || got != tc.want {
			t.Errorf("MaskSourceField(%q) = %s, %v; want %s", tc.field, got, err, tc.want)
		}
	}
	if _, err := analysis.MaskSourceField("email", `{`, maskingSchema(), maskTag); err == nil || !strings.HasPrefix(err.Error(), `failed to unmarshal field "email": `) {
		t.Errorf("unmarshal error = %v", err)
	}
}
