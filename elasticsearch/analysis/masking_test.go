package analysis

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/document"
	"github.com/bytebase/omni/metadata"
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

func TestFieldTags(t *testing.T) {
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
		if got := strings.Join(fieldTags(path, maskingSchema()), ","); got != want {
			t.Errorf("fieldTags(%q) = %q, want %q", path, got, want)
		}
	}
	if got := fieldTags("email", nil); got != nil {
		t.Errorf("fieldTags with no schema = %q", got)
	}
}

func TestSchemaMasker(t *testing.T) {
	masker := schemaMasker{schema: maskingSchema(), mask: maskTag}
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

// unmaskedTags is maskingSchema where the root, contact and the items of votes
// have a tag maskTag does not mask, and so does an array of tagged items.
func unmaskedTags() *document.Schema {
	schema := maskingSchema()
	schema.Tag = "none"
	schema.Properties["contact"].Tag = "none"
	schema.Properties["votes"].Items.Tag = "none"
	schema.Properties["tags"].Tag = "none"
	return schema
}

func TestSchemaMaskerBelowUnmaskedTags(t *testing.T) {
	masker := schemaMasker{schema: unmaskedTags(), mask: maskTag}
	source := map[string]any{"email": "a@x", "name": "A", "tags": []any{"t"}, "contact": map[string]any{"phone": "1", "city": "c"}}
	want := map[string]any{"email": "***", "name": "A", "tags": []any{"***"}, "contact": map[string]any{"phone": "***", "city": "c"}}
	if got, err := masker.Source(source); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Source = %v, %v; want %v", got, err, want)
	}
	for path, want := range map[string]any{"email": "***", "email.keyword": "***", "contact.phone": "***", "tags": "***", "votes.voter": "***", "name": "v", "other": "v", "contact.city": "v"} {
		if got, err := masker.Field(path, "v"); err != nil || got != want {
			t.Errorf("Field(%q) = %v, %v; want %v", path, got, err, want)
		}
	}
	failed := errors.New("failed")
	fail := schemaMasker{schema: unmaskedTags(), mask: func(string, any) (any, bool, error) { return nil, true, failed }}
	if _, err := fail.Field("name", "v"); !errors.Is(err, failed) {
		t.Errorf("Field error = %v", err)
	}
	// A condition is refused by the first tag, which may name no masking.
	a := &RequestAnalysis{PredicateFields: []string{"contact.phone"}}
	if field, tag := a.maskedPredicate(unmaskedTags()); field != "contact.phone" || tag != "none" {
		t.Errorf("maskedPredicate = %q, %q", field, tag)
	}
}

func TestRequestMaskedPredicate(t *testing.T) {
	a := &RequestAnalysis{PredicateFields: []string{"name", "contact.phone", "email"}}
	if field, tag := a.maskedPredicate(maskingSchema()); field != "contact.phone" || tag != "mask" {
		t.Errorf("maskedPredicate = %q, %q", field, tag)
	}
	if field, tag := a.maskedPredicate(nil); field != "" || tag != "" {
		t.Errorf("maskedPredicate with no schema = %q, %q", field, tag)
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
		if got, err := maskSourceField(tc.field, tc.value, maskingSchema(), maskTag); err != nil || got != tc.want {
			t.Errorf("maskSourceField(%q) = %s, %v; want %s", tc.field, got, err, tc.want)
		}
	}
	tagged := &document.Schema{Tag: "mask"}
	for name, tc := range map[string]struct {
		schema             *document.Schema
		field, value, want string
	}{
		"tagged whole":                       {schema: tagged, field: "email", value: `"a@x"`, want: `"***"`},
		"tagged whole, an object":            {schema: tagged, field: "contact", value: `{"phone":"1"}`, want: `"***"`},
		"tagged whole, with properties":      {schema: &document.Schema{Tag: "mask", Properties: map[string]*document.Schema{"name": {}, "other": {Tag: "none"}}}, field: "other", value: `"o"`, want: `"***"`},
		"tagged whole, a tag nothing masks":  {schema: &document.Schema{Tag: "none"}, field: "id", value: `9007199254740993`, want: `9007199254740993`},
		"a field below an unmasked tag":      {schema: unmaskedTags(), field: "contact", value: `{"phone":"1","city":"c"}`, want: `{"city":"c","phone":"***"}`},
		"an array below an unmasked tag":     {schema: &document.Schema{Type: document.Array, Tag: "none", Items: maskingSchema()}, field: "email", value: `"a@x"`, want: `"***"`},
		"an array tagged whole":              {schema: &document.Schema{Type: document.Array, Tag: "mask", Items: &document.Schema{}}, field: "email", value: `"a@x"`, want: `"***"`},
		"array of documents tagged whole":    {schema: &document.Schema{Type: document.Array, Items: tagged}, field: "email", value: `"a@x"`, want: `"***"`},
		"array of documents":                 {schema: &document.Schema{Type: document.Array, Items: maskingSchema()}, field: "email", value: `"a@x"`, want: `"***"`},
		"array of documents, untagged field": {schema: &document.Schema{Type: document.Array, Items: maskingSchema()}, field: "name", value: `"A"`, want: `"A"`},
		"a number keeps its digits":          {schema: maskingSchema(), field: "name", value: `9007199254740993`, want: `9007199254740993`},
		"array of no items":                  {schema: &document.Schema{Type: document.Array}, field: "email", value: `"a@x"`, want: `"a@x"`},
		"no properties":                      {schema: &document.Schema{}, field: "email", value: `"a@x"`, want: `"a@x"`},
	} {
		if got, err := maskSourceField(tc.field, tc.value, tc.schema, maskTag); err != nil || got != tc.want {
			t.Errorf("%s: maskSourceField = %s, %v; want %s", name, got, err, tc.want)
		}
	}
	unmaskable := errors.New("cannot mask")
	if got, err := maskSourceField("email", `"a@x"`, tagged, func(string, any) (any, bool, error) { return nil, true, unmaskable }); got != "" || !errors.Is(err, unmaskable) {
		t.Errorf("maskSourceField of an unmaskable value = %s, %v", got, err)
	}
	if _, err := maskSourceField("email", `{`, maskingSchema(), maskTag); err == nil || !strings.HasPrefix(err.Error(), `failed to unmarshal field "email": `) {
		t.Errorf("unmarshal error = %v", err)
	}
}

// testMasking is the Masking of users (masked), orders (not masked) and the
// data stream logs-app (masked), with the alias people on users and the alias
// everything on users and orders.
func testMasking() *Masking {
	return NewMasking(&document.Database{
		Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "logs-app"}, {Name: "orders"}, {Name: "users"}},
			Synonyms: []*metadata.SynonymMetadata{
				{Name: "everything", TargetName: "orders"},
				{Name: "everything", TargetName: "users"},
				{Name: "people", TargetName: "users"},
			},
		}}},
		Tables: []document.Table{
			{Name: "logs-app", Schema: maskingSchema()},
			{Name: "orders", Schema: &document.Schema{Properties: map[string]*document.Schema{"email": {}}}},
			{Name: "users", Schema: maskingSchema()},
		},
	})
}

func TestMaskingCheck(t *testing.T) {
	const aggs = `{"aggs":{"a":{"terms":{"field":"email"}}}}`
	aggregations := &MaskingRefusal{Features: []BlockedFeature{BlockedFeatureAggs}}
	tests := []struct {
		method, url, body string
		want              *MaskingRefusal
	}{
		{method: "GET", url: "/orders/_search", body: aggs},
		{method: "GET", url: "/people/_search", body: aggs, want: aggregations},
		{method: "GET", url: "/user*/_search", body: aggs, want: aggregations},
		{method: "GET", url: "/orders,users/_search", body: aggs, want: aggregations},
		{method: "GET", url: "/_search", body: aggs, want: aggregations},
		{method: "GET", url: "/.ds-logs-app-2026.11.26-000001/_search", body: aggs, want: aggregations},
		{method: "GET", url: "/orders/_msearch", body: "{\"index\":\"people\"}\n" + aggs, want: aggregations},
		{method: "GET", url: "/users/_search", body: `{"collapse":{"field":"name","inner_hits":{"name":"i","script_fields":{"x":{"script":"doc['email'].value"}}}}}`, want: &MaskingRefusal{Features: []BlockedFeature{BlockedFeatureScriptFields}}},
		{method: "POST", url: "/_sql", body: `{"query":"SELECT email FROM users"}`, want: &MaskingRefusal{}},
		{method: "POST", url: "/_search/scroll", body: `{"scroll_id":"x"}`, want: &MaskingRefusal{}},
		{method: "GET", url: "/newindex/_search", want: &MaskingRefusal{Unresolved: []string{"newindex"}}},
		{method: "GET", url: "/.ds-*/_search", want: &MaskingRefusal{Unresolved: []string{".ds-*"}}},
		{method: "GET", url: "/everything/_source/1", want: &MaskingRefusal{SourceTables: []string{"orders", "users"}}},
		{method: "GET", url: "/people/_source/1"},
		{method: "PUT", url: "/newindex/_doc/1", body: `{}`},
		{method: "PUT", url: "/newindex", body: `{}`},
		{method: "GET", url: "/orders/_search", body: `{"query":{"term":{"email":"g"}},"sort":{"_script":{"type":"number","script":"0"}}}`},
		{method: "GET", url: "/people/_search", body: `{"query":{"term":{"email":"g"}}}`, want: &MaskingRefusal{Field: "email", Tag: "mask"}},
		{method: "GET", url: "/users/_explain/1", body: `{"query":{"range":{"contact.phone":{"gte":"5"}}}}`, want: &MaskingRefusal{Field: "contact.phone", Tag: "mask"}},
		{method: "GET", url: "/orders/_msearch", body: "{}\n{}\n{\"index\":\"users\"}\n{\"post_filter\":{\"term\":{\"email\":\"g\"}}}", want: &MaskingRefusal{Field: "email", Tag: "mask"}},
		{method: "GET", url: "/users/_search", body: `{"sort":{"_script":{"type":"number","script":"doc['email'].value == 'g' ? 1 : 0"}}}`, want: &MaskingRefusal{ScriptSort: true}},
		{method: "GET", url: "/users/_search", body: `{"query":{"match_all":{}},"highlight":{"highlight_query":{"term":{"email":"g"}},"fields":{"name":{}}}}`, want: &MaskingRefusal{Field: "email", Tag: "mask"}},
		{method: "GET", url: "/users/_search", body: `{"highlight":{"fields":{"name":{},"email":{"highlight_query":{"prefix":{"email":"g"}}}}}}`, want: &MaskingRefusal{Field: "email", Tag: "mask"}},
		{method: "GET", url: "/users/_search", body: `{"highlight":{"fields":[{"name":{}},{"contact.phone":{"highlight_query":{"range":{"contact.phone":{"gte":"5"}}}}}]}}`, want: &MaskingRefusal{Field: "contact.phone", Tag: "mask"}},
		{method: "GET", url: "/users/_search", body: `{"query":{"nested":{"path":"votes","query":{"match_all":{}},"inner_hits":{"highlight":{"fields":{"votes.voter":{"highlight_query":{"term":{"votes.voter":"g"}}}}}}}}}`, want: &MaskingRefusal{Field: "votes.voter", Tag: "mask"}},
		{method: "GET", url: "/users/_search", body: `{"collapse":{"field":"name","inner_hits":[{"name":"a","highlight":{"highlight_query":{"term":{"email":"g"}}}}]}}`, want: &MaskingRefusal{Field: "email", Tag: "mask"}},
		{method: "GET", url: "/users/_search", body: `{"highlight":{"highlight_query":{"script":{"script":"doc['email'].value == 'g'"}}}}`, want: &MaskingRefusal{Features: []BlockedFeature{BlockedFeatureUnreadQuery}}},
		{method: "GET", url: "/users/_search", body: `{"query":{"term":{"name":"a"}},"highlight":{"highlight_query":{"match":{"name":"a"}},"fields":{"email":{},"name":{"highlight_query":{"term":{"name":"b"}}}}}}`},
		{method: "GET", url: "/orders/_search", body: `{"highlight":{"highlight_query":{"term":{"email":"g"}}}}`},
	}
	for _, tc := range tests {
		t.Run(tc.url+tc.body, func(t *testing.T) {
			if got := testMasking().Check(AnalyzeRequest(tc.method, tc.url, tc.body)); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Check = %+v, want %+v", got, tc.want)
			}
		})
	}

	if got := testMasking().Check(nil); got != nil {
		t.Errorf("Check(nil) = %+v", got)
	}
	unmasked := NewMasking(&document.Database{Tables: []document.Table{{Name: "orders", Schema: &document.Schema{}}}})
	if got := unmasked.Check(AnalyzeRequest("GET", "/newindex/_search", "")); got != nil {
		t.Errorf("Check with no tagged field = %+v", got)
	}
}

func TestMaskRow(t *testing.T) {
	tests := []struct {
		name            string
		url, body       string
		columns, values []string
		want            []string
		unsynced        bool
		wantErr         string
	}{
		{
			name:    "hits by their own index",
			url:     "/orders,users/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"orders","_source":{"email":"o@x"}},{"_index":"users","_source":{"email":"u@x","name":"u"}}]}`},
			want:    []string{`{"hits":[{"_index":"orders","_source":{"email":"o@x"}},{"_index":"users","_source":{"email":"***","name":"u"}}]}`},
		},
		{
			name:    "hits of a data stream name its backing index",
			url:     "/logs-app/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":".ds-logs-app-2026.11.26-000001","_source":{"email":"l@x"}}]}`},
			want:    []string{`{"hits":[{"_index":".ds-logs-app-2026.11.26-000001","_source":{"email":"***"}}]}`},
		},
		{
			name:    "fields, highlight and sort of a hit",
			url:     "/users/_search",
			body:    `{"sort":["age","email"]}`,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"users","fields":{"email":["u@x"]},"highlight":{"email":["u"]},"sort":[30,"u@x"]}]}`},
			want:    []string{`{"hits":[{"_index":"users","fields":{"email":["***"]},"highlight":{"email":["***"]},"sort":[30,"***"]}]}`},
		},
		{
			name:    "a _source read through an alias",
			url:     "/people/_source/1",
			columns: []string{"email", "name", "contact", "tags"},
			values:  []string{`"u@x"`, `"u"`, `{"phone":"1"}`},
			want:    []string{`"***"`, `"u"`, `{"phone":"***"}`},
		},
		{
			name:    "a _source read of an unmasked table",
			url:     "/orders/_source/1",
			columns: []string{"email"},
			values:  []string{`"o@x"`},
			want:    []string{`"o@x"`},
		},
		{
			name:    "a _source read of two tables",
			url:     "/everything/_source/1",
			columns: []string{"email"},
			values:  []string{`"u@x"`},
			wantErr: `a _source read of "orders", "users" cannot be masked`,
		},
		{
			name:     "a hit of an index the sync did not store",
			url:      "/orders*/_search",
			columns:  []string{"hits"},
			values:   []string{`{"hits":[{"_index":"orders-new","_source":{"email":"n@x"}}]}`},
			unsynced: true,
			wantErr:  `index "orders-new" is not synced`,
		},
		{
			name:     "a hit that names no index",
			url:      "/users/_search",
			columns:  []string{"hits"},
			values:   []string{`{"hits":[{"_source":{"email":"u@x"}}]}`},
			unsynced: true,
			wantErr:  `index "" is not synced`,
		},
		{
			name:    "a script sort",
			url:     "/users/_search",
			body:    `{"sort":{"_script":{"type":"string","script":"doc['email'].value"}}}`,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"users","sort":["u@x"]}]}`},
			wantErr: "failed to mask hit 0: the values of a script sort cannot be masked; sort by fields",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := testMasking().MaskRow(AnalyzeRequest("GET", tc.url, tc.body), tc.columns, tc.values, maskTag)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("MaskRow error = %v, want %s", err, tc.wantErr)
				}
				var unsynced *UnsyncedIndexError
				if errors.As(err, &unsynced) != tc.unsynced {
					t.Errorf("MaskRow error is a %T", err)
				}
				return
			}
			if err != nil || !slices.Equal(tc.values, tc.want) {
				t.Errorf("MaskRow = %s, %v; want %s", tc.values, err, tc.want)
			}
		})
	}

	values := []string{`{"hits":[{"_index":"new","_source":{"email":"n@x"}}]}`}
	unmasked := NewMasking(&document.Database{})
	if err := unmasked.MaskRow(AnalyzeRequest("GET", "/new/_search", ""), []string{"hits"}, values, maskTag); err != nil {
		t.Errorf("MaskRow with no tagged field: %v", err)
	}
	if err := testMasking().MaskRow(nil, []string{"hits"}, values, maskTag); err != nil {
		t.Errorf("MaskRow of no request: %v", err)
	}
}
