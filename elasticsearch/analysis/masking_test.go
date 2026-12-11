package analysis

import (
	"context"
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

// maskingMapping is the mapping of a table maskingSchema masks: each field
// maskingSchema names, email's multi-field, and age.
func maskingMapping() FieldMapping {
	return mappingOf(
		field("name", "text"), field("email", "keyword"), field("email.keyword", "keyword", "email"),
		field("other", "keyword"), field("tags", "keyword"), field("age", "long"),
		field("contact", "object"), field("contact.phone", "keyword"), field("contact.city", "keyword"),
		field("votes", "nested"), field("votes.voter", "keyword"),
	)
}

// mappedEntry is a field of a mapping at its path.
type mappedEntry struct {
	path  string
	field *MappedField
}

// field is a field of a mapping, the fields it derives from named.
func field(path, fieldType string, derivedFrom ...string) mappedEntry {
	return mappedEntry{path: path, field: &MappedField{Type: fieldType, DerivedFrom: derivedFrom}}
}

// runtimeField is a field of a mapping that a script computes.
func runtimeField(path string) mappedEntry {
	return mappedEntry{path: path, field: &MappedField{Type: "keyword", Runtime: true}}
}

func mappingOf(entries ...mappedEntry) FieldMapping {
	mapping := FieldMapping{}
	for _, entry := range entries {
		mapping[entry.path] = entry.field
	}
	return mapping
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
	masker := schemaMasker{schema: maskingSchema(), mapping: maskingMapping(), mask: maskTag}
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
	masker := schemaMasker{schema: unmaskedTags(), mapping: maskingMapping(), mask: maskTag}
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
	fail := schemaMasker{schema: unmaskedTags(), mapping: maskingMapping(), mask: func(string, any) (any, bool, error) { return nil, true, failed }}
	if _, err := fail.Field("name", "v"); !errors.Is(err, failed) {
		t.Errorf("Field error = %v", err)
	}
	// A condition is refused by the first tag, which may name no masking.
	if got, want := taggedPredicate([]string{"contact.phone"}, unmaskedTags(), maskingMapping()), (&MaskingRefusal{Field: "contact.phone", Tag: "none"}); !reflect.DeepEqual(got, want) {
		t.Errorf("taggedPredicate = %+v, want %+v", got, want)
	}
}

func TestRequestMaskedPredicate(t *testing.T) {
	fields := []string{"name", "contact.phone", "email"}
	if got, want := taggedPredicate(fields, maskingSchema(), maskingMapping()), (&MaskingRefusal{Field: "contact.phone", Tag: "mask"}); !reflect.DeepEqual(got, want) {
		t.Errorf("taggedPredicate = %+v, want %+v", got, want)
	}
	if got := taggedPredicate(fields, nil, maskingMapping()); got != nil {
		t.Errorf("check with no schema = %+v", got)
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

// testMappings is the mappings of testMasking's tables.
func testMappings() Mappings {
	return Mappings{"logs-app": maskingMapping(), "orders": mappingOf(field("email", "keyword")), "users": maskingMapping()}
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
		{method: "GET", url: "/users/_search", body: `{"sort":[{"name":"asc"},{"votes.at":{"order":"asc","missing":"_last","nested":{"path":"votes","filter":{"term":{"votes.voter":"g"}}}}}]}`, want: &MaskingRefusal{Field: "votes.voter", Tag: "mask"}},
		{method: "GET", url: "/users/_search", body: `{"sort":{"votes.at":{"nested":{"path":"votes","nested":{"path":"votes.replies","filter":{"prefix":{"email":"g"}}}}}}}`, want: &MaskingRefusal{Field: "email", Tag: "mask"}},
		{method: "GET", url: "/users/_search", body: `{"sort":[{"votes.at":{"nested_path":"votes","nested_filter":{"term":{"votes.voter":"g"}}}}]}`, want: &MaskingRefusal{Field: "votes.voter", Tag: "mask"}},
		{method: "GET", url: "/users/_msearch", body: "{}\n{\"sort\":[{\"votes.at\":{\"nested\":{\"path\":\"votes\",\"filter\":{\"term\":{\"votes.voter\":\"g\"}}}}}]}", want: &MaskingRefusal{Field: "votes.voter", Tag: "mask"}},
		{method: "GET", url: "/users/_search", body: `{"sort":[{"votes.at":{"nested":{"path":"votes","filter":{"script":{"script":"doc['votes.voter'].value == 'g'"}}}}}]}`, want: &MaskingRefusal{Features: []BlockedFeature{BlockedFeatureUnreadQuery}}},
		{method: "GET", url: "/users/_search", body: `{"sort":[{"votes.at":{"nested":{"path":"votes","filter":{"term":{"votes.at":"1"}}}}}]}`},
		{method: "GET", url: "/orders/_search", body: `{"sort":[{"votes.at":{"nested":{"path":"votes","filter":{"term":{"email":"g"}}}}}]}`},
	}
	for _, tc := range tests {
		t.Run(tc.url+tc.body, func(t *testing.T) {
			if got := testMasking().Check(AnalyzeRequest(tc.method, tc.url, tc.body), testMappings()); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Check = %+v, want %+v", got, tc.want)
			}
		})
	}

	if got := testMasking().Check(nil, testMappings()); got != nil {
		t.Errorf("Check(nil) = %+v", got)
	}
	unmasked := NewMasking(&document.Database{Tables: []document.Table{{Name: "orders", Schema: &document.Schema{}}}})
	if got := unmasked.Check(AnalyzeRequest("GET", "/newindex/_search", ""), nil); got != nil {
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
			wantErr:  `the result holds documents of index "orders-new", which is not synced, and data masking is configured; sync the database and run the query again`,
		},
		{
			name:     "a hit that names no index",
			url:      "/users/_search",
			columns:  []string{"hits"},
			values:   []string{`{"hits":[{"_source":{"email":"u@x"}}]}`},
			unsynced: true,
			wantErr:  `the result holds documents of index "", which is not synced, and data masking is configured; sync the database and run the query again`,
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
			err := testMasking().MaskRow(AnalyzeRequest("GET", tc.url, tc.body), testMappings(), tc.columns, tc.values, maskTag)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("MaskRow error = %v, want %s", err, tc.wantErr)
				}
				var unsynced *document.Refusal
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
	if err := unmasked.MaskRow(AnalyzeRequest("GET", "/new/_search", ""), nil, []string{"hits"}, values, maskTag); err != nil {
		t.Errorf("MaskRow with no tagged field: %v", err)
	}
	if err := testMasking().MaskRow(nil, testMappings(), []string{"hits"}, values, maskTag); err != nil {
		t.Errorf("MaskRow of no request: %v", err)
	}
}

// derivedMapping is the mapping of people, whose schema (derivedSchema) tags
// ssn, kids.kssn, attributes.pssn and fields named like query parameters: ssn
// with a multi-field and two aliases, a copy_to target three fields copy into
// with a multi-field of its own, a geo_point, a flattened field, a nested
// field, a passthrough object, and runtime fields, one composite.
func derivedMapping() []mappedEntry {
	return []mappedEntry{
		field("ssn", "keyword"), field("ssn.raw", "text", "ssn"), field("ssn_alias", "alias", "ssn"),
		field("name", "text"), field("addr", "object"), field("addr.zip", "keyword"),
		field("all_text", "text", "addr.zip", "name", "ssn"), field("all_text.kw", "keyword", "all_text"),
		field("loc", "geo_point"), field("attrs", "flattened"),
		field("kids", "nested"), field("kids.kssn", "keyword"),
		field("attributes", "passthrough"), field("attributes.pssn", "keyword"), field("pssn", "keyword", "attributes.pssn"),
		runtimeField("ssn_rt"), runtimeField("comp"), runtimeField("comp.a"),
		field("_ssn", "alias", "ssn"), field("distance", "geo_shape"), field("ignore_unmapped", "geo_point"), field("boost", "keyword"),
	}
}

func derivedSchema() *document.Schema {
	tagged := &document.Schema{Tag: "mask"}
	return &document.Schema{Properties: map[string]*document.Schema{
		"ssn":             tagged,
		"distance":        tagged,
		"ignore_unmapped": tagged,
		"boost":           tagged,
		"name":            {},
		"kids":            {Type: document.Array, Items: &document.Schema{Properties: map[string]*document.Schema{"kssn": tagged}}},
		"attributes":      {Properties: map[string]*document.Schema{"pssn": tagged}},
	}}
}

func TestFieldMappingSources(t *testing.T) {
	mapping := mappingOf(derivedMapping()...)
	tests := []struct {
		name    string
		want    []string
		wantErr *fieldError
	}{
		{name: "ssn", want: []string{"ssn"}},
		{name: "ssn.raw", want: []string{"ssn.raw", "ssn"}},
		{name: "ssn_alias", want: []string{"ssn_alias", "ssn"}},
		{name: "all_text.kw", want: []string{"all_text.kw", "all_text", "addr.zip", "name", "ssn"}},
		{name: "loc.coordinates", want: []string{"loc.coordinates", "loc"}},
		{name: "attrs.deep.x", want: []string{"attrs.deep.x", "attrs"}},
		{name: "pssn", want: []string{"pssn", "attributes.pssn"}},
		{name: "kids.kssn", want: []string{"kids.kssn"}},
		{name: "_id", want: []string{"_id"}},
		{name: "_score", want: []string{"_score"}},
		{name: "ssn_rt", wantErr: &fieldError{field: "ssn_rt", runtime: true}},
		{name: "comp.a", wantErr: &fieldError{field: "comp.a", runtime: true}},
		{name: "comp.a.b", wantErr: &fieldError{field: "comp.a", runtime: true}},
		{name: "addr.unknown", wantErr: &fieldError{field: "addr.unknown"}},
		{name: "kids.unknown", wantErr: &fieldError{field: "kids.unknown"}},
		{name: "attributes.unknown", wantErr: &fieldError{field: "attributes.unknown"}},
		{name: "level", wantErr: &fieldError{field: "level"}},
		{name: "_ssn", want: []string{"_ssn", "ssn"}},
		{name: "_tier_x", wantErr: &fieldError{field: "_tier_x"}},
		{name: "_script", wantErr: &fieldError{field: "_script"}},
	}
	for _, tc := range tests {
		got, err := mappedSources(mapping, tc.name)
		if !reflect.DeepEqual(err, tc.wantErr) || (tc.wantErr == nil && !slices.Equal(got, tc.want)) {
			t.Errorf("sources(%q) = %q, %+v; want %q, %+v", tc.name, got, err, tc.want, tc.wantErr)
		}
	}
	// Elasticsearch refuses an alias of an alias, but a cycle still ends.
	cycle := mappingOf(field("a", "alias", "b"), field("b", "alias", "a"))
	if got, err := mappedSources(cycle, "a"); err != nil || !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("sources of a cycle = %q, %+v", got, err)
	}
	if _, err := mappedSources(nil, "ssn"); !reflect.DeepEqual(err, &fieldError{field: "ssn"}) {
		t.Errorf("sources with no mapping = %+v", err)
	}
	tags, tagged, err := mappedTags(mapping, "all_text.kw", derivedSchema())
	if err != nil || !slices.Equal(tags, []string{"mask"}) || tagged != "ssn" {
		t.Errorf("tags(all_text.kw) = %q, %q, %+v", tags, tagged, err)
	}
}

// derivedMasking is the Masking of people (masked), orders (not masked),
// unread (masked, its mapping not read), the data stream logs-app (masked),
// empty (masked, a mapping of no fields) and events (masking only actor), with
// the alias everyone on people and orders. derivedMappings is their mappings.
func derivedMasking() *Masking {
	return NewMasking(&document.Database{
		Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{
				{Name: "empty"}, {Name: "events"}, {Name: "logs-app"}, {Name: "orders"}, {Name: "people"}, {Name: "unread"},
			},
			Synonyms: []*metadata.SynonymMetadata{{Name: "everyone", TargetName: "orders"}, {Name: "everyone", TargetName: "people"}},
		}}},
		Tables: []document.Table{
			{Name: "empty", Schema: derivedSchema()},
			{Name: "events", Schema: &document.Schema{Properties: map[string]*document.Schema{"actor": {Tag: "mask"}}}},
			{Name: "logs-app", Schema: derivedSchema()},
			{Name: "orders", Schema: &document.Schema{Properties: map[string]*document.Schema{"status": {}}}},
			{Name: "people", Schema: derivedSchema()},
			{Name: "unread", Schema: derivedSchema()},
		},
	})
}

func derivedMappings() Mappings {
	return Mappings{
		"empty":    FieldMapping{},
		"events":   mappingOf(field("actor", "keyword"), field("ssn", "keyword")),
		"logs-app": mappingOf(derivedMapping()...),
		"orders":   mappingOf(field("status", "keyword"), field("ssn", "keyword"), runtimeField("order_rt")),
		"people":   mappingOf(derivedMapping()...),
	}
}

func TestMaskingCheckDerivedFields(t *testing.T) {
	tagged := func(field, taggedField string) *MaskingRefusal {
		return &MaskingRefusal{Field: field, Tag: "mask", TaggedField: taggedField}
	}
	runtime := func(field, table string) *MaskingRefusal {
		return &MaskingRefusal{RuntimeField: field, Table: table}
	}
	missing := func(table string) *MaskingRefusal {
		return &MaskingRefusal{MissingMapping: table}
	}
	tests := []struct {
		name, url, body string
		want            *MaskingRefusal
	}{
		{name: "a tagged field", url: "/people/_search", body: `{"query":{"term":{"ssn":"1"}}}`, want: tagged("ssn", "")},
		{name: "an alias", url: "/people/_search", body: `{"query":{"term":{"ssn_alias":"1"}}}`, want: tagged("ssn_alias", "ssn")},
		{name: "a multi-field", url: "/people/_search", body: `{"query":{"term":{"ssn.raw":"1"}}}`, want: tagged("ssn.raw", "")},
		{name: "a copy_to target", url: "/people/_search", body: `{"query":{"match":{"all_text":"1"}}}`, want: tagged("all_text", "ssn")},
		{name: "a copy_to target's multi-field", url: "/people/_search", body: `{"query":{"term":{"all_text.kw":"1"}}}`, want: tagged("all_text.kw", "ssn")},
		{name: "a passthrough name", url: "/people/_search", body: `{"query":{"term":{"pssn":"1"}}}`, want: tagged("pssn", "attributes.pssn")},
		{name: "a nested field", url: "/people/_search", body: `{"query":{"nested":{"path":"kids","query":{"term":{"kids.kssn":"1"}}}}}`, want: tagged("kids.kssn", "")},
		{name: "a field list", url: "/people/_search", body: `{"query":{"multi_match":{"query":"1","fields":["name","ssn_alias^2"]}}}`, want: tagged("ssn_alias", "ssn")},
		{name: "a count", url: "/people/_count", body: `{"query":{"term":{"ssn_alias":"1"}}}`, want: tagged("ssn_alias", "ssn")},
		{name: "an explain", url: "/people/_explain/1", body: `{"query":{"term":{"all_text":"1"}}}`, want: tagged("all_text", "ssn")},
		{name: "a data stream", url: "/logs-app/_search", body: `{"query":{"term":{"ssn_alias":"1"}}}`, want: tagged("ssn_alias", "ssn")},
		{name: "a multi-search", url: "/orders/_msearch", body: "{}\n{}\n{\"index\":\"people\"}\n{\"query\":{\"term\":{\"ssn_alias\":\"1\"}}}\n", want: tagged("ssn_alias", "ssn")},
		{name: "an untagged field", url: "/people/_search", body: `{"query":{"term":{"name":"a"}},"sort":["ssn_alias","_score"],"fields":["ssn_alias","all_text","addr.*","loc"]}`},
		{name: "a geo query's parameters", url: "/people/_search", body: `{"query":{"bool":{"filter":[{"geo_distance":{"distance":"1km","distance_type":"arc","validation_method":"STRICT","ignore_unmapped":true,"loc":[1,2]}},{"geo_bounding_box":{"validation_method":"STRICT","loc":{"top_left":[0,1],"bottom_right":[1,0]}}}]}}}`},
		{name: "a runtime field tested", url: "/people/_search", body: `{"query":{"term":{"ssn_rt":"1"}}}`, want: runtime("ssn_rt", "people")},
		{name: "a runtime field sorted", url: "/people/_search", body: `{"sort":[{"ssn_rt":"asc"}]}`, want: runtime("ssn_rt", "people")},
		{name: "a runtime field sorted by the URL", url: "/people/_search?sort=ssn_rt:asc", want: runtime("ssn_rt", "people")},
		{name: "a runtime field requested", url: "/people/_search", body: `{"fields":["name","ssn_rt"]}`, want: runtime("ssn_rt", "people")},
		{name: "a runtime field requested by an object", url: "/people/_search", body: `{"fields":[{"field":"ssn_rt","format":"x"}]}`, want: runtime("ssn_rt", "people")},
		{name: "a composite runtime field's field", url: "/people/_search", body: `{"fields":["comp.a"]}`, want: runtime("comp.a", "people")},
		{name: "every field requested", url: "/people/_search", body: `{"fields":["*"]}`, want: runtime("comp", "people")},
		{name: "a pattern that matches a runtime field", url: "/people/_search", body: `{"fields":["ssn*"]}`, want: runtime("ssn_rt", "people")},
		{name: "a pattern that matches none", url: "/people/_search", body: `{"fields":["addr*","nothing*"]}`},
		{name: "a runtime field of a data stream", url: "/logs-app/_search", body: `{"fields":["ssn_rt"]}`, want: runtime("ssn_rt", "logs-app")},
		{name: "a field the mapping does not hold", url: "/people/_search", body: `{"query":{"term":{"level":"error"}},"sort":[{"level":{"unmapped_type":"keyword"}}],"fields":["level"]}`},
		{name: "a field of a table whose mapping was not read", url: "/unread/_search", body: `{"query":{"term":{"name":"a"}}}`, want: missing("unread")},
		{name: "a sort of a table whose mapping was not read", url: "/unread/_search", body: `{"sort":["name"]}`, want: missing("unread")},
		{name: "a requested field of a table whose mapping was not read", url: "/unread/_search", body: `{"fields":["*"]}`, want: missing("unread")},
		{name: "a table whose mapping was not read, naming no field", url: "/unread/_search", body: `{"query":{"match_all":{}},"sort":["_script"]}`, want: &MaskingRefusal{ScriptSort: true}},
		{name: "a table with no fields", url: "/empty/_search", body: `{"query":{"term":{"name":"a"}},"fields":["*","name"]}`},
		{name: "an untagged table", url: "/orders/_search", body: `{"query":{"term":{"order_rt":"1"}},"sort":["level"],"fields":["*","level"]}`},
		{name: "a tagged table beside an untagged one", url: "/orders,people/_search", body: `{"query":{"term":{"order_rt":"1"}}}`},
		{name: "a runtime field through an alias of two tables", url: "/everyone/_search", body: `{"fields":["ssn_rt"]}`, want: runtime("ssn_rt", "people")},
		{name: "a pattern target", url: "/peo*,orders/_search", body: `{"query":{"term":{"ssn_alias":"1"}}}`, want: tagged("ssn_alias", "ssn")},
		{name: "a script sort", url: "/people/_search", body: `{"sort":{"_script":{"type":"number","script":"0"}}}`, want: &MaskingRefusal{ScriptSort: true}},
		{name: "a field named with an underscore", url: "/people/_search", body: `{"query":{"term":{"_ssn":"1"}}}`, want: tagged("_ssn", "ssn")},
		{name: "metadata fields", url: "/people/_search", body: `{"query":{"bool":{"filter":[{"term":{"_id":"1"}},{"terms":{"_index":["people"],"boost":2,"_name":"q"}},{"range":{"name":{"gte":"a"},"_name":"r"}}]}},"fields":["_id"],"sort":["_doc"]}`},
		{name: "a multi-search, each search on its own index", url: "/_msearch", body: "{\"index\":\"orders\"}\n{\"query\":{\"term\":{\"order_rt\":\"x\"}},\"fields\":[\"ssn_rt\"],\"sort\":[\"comp\"]}\n{\"index\":\"people\"}\n{\"query\":{\"term\":{\"name\":\"a\"}}}\n"},
		{name: "a multi-search's search on a masked index", url: "/_msearch", body: "{\"index\":\"orders\"}\n{\"query\":{\"term\":{\"status\":\"open\"}}}\n{\"index\":\"people\"}\n{\"fields\":[\"ssn_rt\"]}\n", want: runtime("ssn_rt", "people")},
		{name: "a multi-search whose last header has no body", url: "/_msearch", body: "{\"index\":\"people\"}\n{\"query\":{\"term\":{\"name\":\"a\"}}}\n{\"index\":\"orders\"}\n{\"fields\":[\"ssn_rt\"]}\n{\"index\":\"people\"}\n", want: runtime("ssn_rt", "people")},
		{name: "a geo field named like a parameter of another geo query", url: "/people/_search", body: `{"query":{"geo_shape":{"distance":{"shape":{"type":"envelope","coordinates":[[0,10],[10,0]]}}}}}`, want: tagged("distance", "")},
		{name: "a geo_distance field named like its parameter", url: "/people/_search", body: `{"query":{"geo_distance":{"distance":"1km","ignore_unmapped":{"lat":1,"lon":2}}}}`, want: tagged("ignore_unmapped", "")},
		{name: "a field named boost", url: "/people/_search", body: `{"query":{"term":{"boost":"1"}}}`, want: tagged("boost", "")},
		{name: "terms parameters", url: "/people/_search", body: `{"query":{"terms":{"name":["a"],"boost":2,"_name":"q"}}}`},
		{name: "a tag on the second of two masked tables", url: "/events,people/_search", body: `{"query":{"term":{"ssn_alias":"1"}}}`, want: tagged("ssn_alias", "ssn")},
		{name: "a tagged field of a table whose mapping was not read", url: "/unread/_search", body: `{"query":{"term":{"ssn":"1"}}}`, want: tagged("ssn", "")},
		{name: "the second of two masked tables", url: "/logs-app,unread/_search", body: `{"query":{"term":{"name":"a"}}}`, want: missing("unread")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := derivedMasking().Check(AnalyzeRequest("GET", tc.url, tc.body), derivedMappings()); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Check = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestMaskRowDerivedFields(t *testing.T) {
	tests := []struct {
		name, url, body string
		columns, values []string
		want            []string
		wantErr         string
	}{
		{
			name:    "fields the mapping derives from ssn",
			url:     "/people/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","fields":{"all_text":["1","Ann"],"all_text.kw":["1"],"name":["Ann"],"pssn":["2"],"ssn.raw":["1"],"ssn_alias":["1"]}}]}`},
			want:    []string{`{"hits":[{"_index":"people","fields":{"all_text":["***","***"],"all_text.kw":["***"],"name":["Ann"],"pssn":["***"],"ssn.raw":["***"],"ssn_alias":["***"]}}]}`},
		},
		{
			name:    "highlight, sort and ignored values of an alias",
			url:     "/people/_search",
			body:    `{"sort":["ssn_alias","_score"]}`,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","highlight":{"ssn_alias":["<em>1</em>"]},"ignored_field_values":{"ssn_alias":["1"]},"sort":["1",2]}]}`},
			want:    []string{`{"hits":[{"_index":"people","highlight":{"ssn_alias":["***"]},"ignored_field_values":{"ssn_alias":["***"]},"sort":["***",2]}]}`},
		},
		{
			name:    "values a field holds as objects",
			url:     "/people/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","fields":{"attrs":[{"deep":{"x":"y"},"k":"v"}],"kids":[{"kssn":["9"]}],"loc":[{"coordinates":[2,1],"type":"Point"}]}}]}`},
			want:    []string{`{"hits":[{"_index":"people","fields":{"attrs":[{"deep":{"x":"y"},"k":"v"}],"kids":[{"kssn":["***"]}],"loc":[{"coordinates":[2,1],"type":"Point"}]}}]}`},
		},
		{
			name:    "a data stream's backing index",
			url:     "/logs-app/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":".ds-logs-app-2026.11.26-000001","fields":{"ssn_alias":["1"]}}]}`},
			want:    []string{`{"hits":[{"_index":".ds-logs-app-2026.11.26-000001","fields":{"ssn_alias":["***"]}}]}`},
		},
		{
			name:    "a multi-get's fields",
			url:     "/_mget",
			body:    `{"docs":[{"_index":"people","_id":"1","stored_fields":["all_text"]}]}`,
			columns: []string{"docs"},
			values:  []string{`[{"_index":"people","_id":"1","fields":{"all_text":["1"]}}]`},
			want:    []string{`[{"_id":"1","_index":"people","fields":{"all_text":["***"]}}]`},
		},
		{
			name:    "a document's fields",
			url:     "/people/_doc/1?stored_fields=ssn.raw",
			columns: []string{"_index", "fields"},
			values:  []string{`"people"`, `{"ssn.raw":["1"]}`},
			want:    []string{`"people"`, `{"ssn.raw":["***"]}`},
		},
		{
			name:    "a _source holds only the fields a document sets",
			url:     "/people/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","_source":{"addr":{"zip":"94107"},"attributes":{"pssn":"2"},"kids":[{"kssn":"9"}],"name":"Ann","ssn":"1"}}]}`},
			want:    []string{`{"hits":[{"_index":"people","_source":{"addr":{"zip":"94107"},"attributes":{"pssn":"***"},"kids":[{"kssn":"***"}],"name":"Ann","ssn":"***"}}]}`},
		},
		{
			name:    "a _source read",
			url:     "/people/_source/1",
			columns: []string{"name", "ssn"},
			values:  []string{`"Ann"`, `"1"`},
			want:    []string{`"Ann"`, `"***"`},
		},
		{
			name:    "an untagged table's runtime and unmapped fields",
			url:     "/orders/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"orders","fields":{"order_rt":["1"],"level":["x"]}}]}`},
			want:    []string{`{"hits":[{"_index":"orders","fields":{"level":["x"],"order_rt":["1"]}}]}`},
		},
		{
			name:    "a table whose mapping was not read, its _source",
			url:     "/unread/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"unread","_source":{"ssn":"1"}}]}`},
			want:    []string{`{"hits":[{"_index":"unread","_source":{"ssn":"***"}}]}`},
		},
		{
			name:    "a runtime field",
			url:     "/people/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","fields":{"ssn_rt":["1"]}}]}`},
			wantErr: `failed to mask hit 0: the values of runtime field "ssn_rt" of "people" cannot be masked`,
		},
		{
			name:    "a composite runtime field's field",
			url:     "/people/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","fields":{"comp.a":["1"]}}]}`},
			wantErr: `failed to mask hit 0: the values of runtime field "comp.a" of "people" cannot be masked`,
		},
		{
			name:    "a field the mapping does not hold",
			url:     "/people/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","fields":{"ssn_copy":["1"]}}]}`},
			wantErr: `failed to mask hit 0: field "ssn_copy" is not in the mapping of "people" read for the request, so its values cannot be masked; run the request again`,
		},
		{
			name:    "a field of a table whose mapping was not read",
			url:     "/unread/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"unread","fields":{"name":["Ann"]}}]}`},
			wantErr: `failed to mask hit 0: field "name" is not in the mapping of "unread" read for the request, so its values cannot be masked; run the request again`,
		},
		{
			name:    "a sort the mapping does not hold",
			url:     "/people/_search",
			body:    `{"sort":["level"]}`,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","sort":["x"]}]}`},
			wantErr: `failed to mask hit 0: field "level" is not in the mapping of "people" read for the request, so its values cannot be masked; run the request again`,
		},
		{
			name:    "an inner hit's runtime field",
			url:     "/people/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","inner_hits":{"k":{"hits":{"hits":[{"_index":"people","fields":{"ssn_rt":["1"]}}]}}}}]}`},
			wantErr: `failed to mask hit 0: failed to mask inner_hits.k hit 0: the values of runtime field "ssn_rt" of "people" cannot be masked`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			method := "GET"
			err := derivedMasking().MaskRow(AnalyzeRequest(method, tc.url, tc.body), derivedMappings(), tc.columns, tc.values, maskTag)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr || !errors.Is(err, ErrUnmaskable) {
					t.Fatalf("MaskRow error = %v, want %s", err, tc.wantErr)
				}
				return
			}
			if err != nil || !slices.Equal(tc.values, tc.want) {
				t.Errorf("MaskRow = %s, %v; want %s", tc.values, err, tc.want)
			}
		})
	}
}

func TestTablesNeedingMapping(t *testing.T) {
	tests := []struct {
		method, url, body string
		want              []string
	}{
		{method: "GET", url: "/people/_search", want: []string{"people"}},
		{method: "GET", url: "/orders/_search"},
		{method: "GET", url: "/orders,people/_search", want: []string{"people"}},
		{method: "GET", url: "/everyone/_search", want: []string{"people"}},
		{method: "GET", url: "/logs-*,events/_search", want: []string{"events", "logs-app"}},
		{method: "GET", url: "/_msearch", body: "{\"index\":\"orders\"}\n{}\n{\"index\":\"people\"}\n{}\n", want: []string{"people"}},
		{method: "GET", url: "/people/_doc/1", want: []string{"people"}},
		{method: "GET", url: "/_mget", body: `{"docs":[{"_index":"people","_id":"1"}]}`, want: []string{"people"}},
		{method: "GET", url: "/people/_search", body: `{"aggs":{"a":{"terms":{"field":"name"}}}}`},
		{method: "GET", url: "/newindex/_search"},
		{method: "GET", url: "/people/_source/1"},
		{method: "POST", url: "/people/_update/1", body: `{"doc":{}}`},
		{method: "PUT", url: "/people"},
	}
	for _, tc := range tests {
		if got := derivedMasking().TablesNeedingMapping(AnalyzeRequest(tc.method, tc.url, tc.body)); !slices.Equal(got, tc.want) {
			t.Errorf("TablesNeedingMapping(%s %s) = %q, want %q", tc.method, tc.url, got, tc.want)
		}
	}
	if got := derivedMasking().TablesNeedingMapping(nil); got != nil {
		t.Errorf("TablesNeedingMapping(nil) = %q", got)
	}
	unmasked := NewMasking(&document.Database{Tables: []document.Table{{Name: "people", Schema: &document.Schema{}}}})
	if got := unmasked.TablesNeedingMapping(AnalyzeRequest("GET", "/people/_search", "")); got != nil {
		t.Errorf("TablesNeedingMapping with no tagged field = %q", got)
	}
}

// mappingReader answers mappings and records the tables each read names; err
// fails every read.
type mappingReader struct {
	mappings Mappings
	err      error
	reads    [][]string
}

func (r *mappingReader) FieldMappings(_ context.Context, tables []string) (Mappings, error) {
	r.reads = append(r.reads, tables)
	if r.err != nil {
		return nil, r.err
	}
	out := Mappings{}
	for _, table := range tables {
		if mapping, ok := r.mappings[table]; ok {
			out[table] = mapping
		}
	}
	return out, nil
}

func testRequests(reader document.MappingReader, requests ...string) document.Masking {
	var analyses []*RequestAnalysis
	for _, request := range requests {
		method, rest, _ := strings.Cut(request, " ")
		url, body, _ := strings.Cut(rest, "\n")
		analyses = append(analyses, AnalyzeRequest(method, url, body))
	}
	return testMasking().Requests(analyses, reader)
}

func TestRequestsMaskingCheck(t *testing.T) {
	mappings := testMappings()
	mappings["users"]["email_alias"] = &MappedField{Type: "alias", DerivedFrom: []string{"email"}}
	mappings["users"]["email_rt"] = &MappedField{Type: "keyword", Runtime: true}
	tests := []struct {
		request   string
		want      string
		condition bool
	}{
		{request: "GET /users/_search"},
		{request: "GET /newindex,other/_search", want: `cannot tell which indices "newindex", "other" read when data masking is configured; name synced indices, aliases or data streams, or sync the database`},
		{request: "POST /_sql\n{\"query\":\"SELECT email FROM users\"}", want: "this Elasticsearch API is not supported when data masking is configured on the target index"},
		{request: "GET /users/_search\n{\"aggs\":{\"a\":{\"terms\":{\"field\":\"email\"}}},\"suggest\":{}}", want: "the following features are not supported when data masking is configured: aggregations, suggest"},
		{request: "GET /everything/_source/1", want: `a _source read of "orders", "users" is not supported when data masking is configured; name one index`},
		{request: "GET /users/_search\n{\"query\":{\"term\":{\"email\":\"g\"}}}", want: `using masked field "email" in query predicate is not allowed`, condition: true},
		{request: "GET /users/_search\n{\"sort\":{\"_script\":{\"type\":\"number\",\"script\":\"0\"}}}", want: "the values of a script sort cannot be masked; sort by fields", condition: true},
		{request: "GET /users/_search\n{\"query\":{\"term\":{\"email_alias\":\"g\"}}}", want: `using field "email_alias", which holds masked field "email", in query predicate is not allowed`, condition: true},
		{request: "GET /users/_search\n{\"sort\":[\"email_rt\"]}", want: `using runtime field "email_rt" of index "users" in a query, sort or fields parameter is not allowed when data masking is configured: its script may read masked fields`, condition: true},
	}
	for _, tc := range tests {
		t.Run(tc.request, func(t *testing.T) {
			err := testRequests(&mappingReader{mappings: mappings}, "GET /orders/_search", tc.request).Check(context.Background())
			var refusal *document.Refusal
			if tc.want == "" && err != nil || tc.want != "" && (!errors.As(err, &refusal) || *refusal != document.Refusal{Message: tc.want, Condition: tc.condition}) {
				t.Errorf("Check = %v, want %q", err, tc.want)
			}
		})
	}
	err := testRequests(&mappingReader{mappings: Mappings{}}, "GET /users/_search\n{\"query\":{\"term\":{\"name\":\"a\"}}}").Check(context.Background())
	if want := `the field mapping of index "users", which has data masking configured, was not read`; err == nil || err.Error() != want {
		t.Errorf("Check with no mapping read = %v, want %s", err, want)
	}
}

// TestRequestsMaskingReadsMappings reads, on each Check, the mapping of each
// masked table a request reads and none for a request that reads none, and
// returns the error of a read as it is.
func TestRequestsMaskingReadsMappings(t *testing.T) {
	reader := &mappingReader{mappings: testMappings()}
	masking := testRequests(reader, "GET /orders/_search", "GET /everything/_search\n{\"query\":{\"term\":{\"email_alias2\":\"g\"}}}")
	if err := masking.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	if want := [][]string{{"users"}}; !reflect.DeepEqual(reader.reads, want) {
		t.Errorf("reads = %q, want %q", reader.reads, want)
	}
	reader.mappings["users"]["email_alias2"] = &MappedField{Type: "alias", DerivedFrom: []string{"email"}}
	var refusal *document.Refusal
	if err := masking.Check(context.Background()); !errors.As(err, &refusal) || !refusal.Condition {
		t.Errorf("Check after the mapping changed = %v", err)
	}

	errDown := errors.New("down")
	if err := testRequests(&mappingReader{err: errDown}, "GET /users/_search").Check(context.Background()); err != errDown {
		t.Errorf("Check of a mapping that cannot be read = %v", err)
	}
}

func TestRequestsMaskingMaskResult(t *testing.T) {
	ctx := context.Background()
	masking := testRequests(&mappingReader{mappings: testMappings()}, "GET /orders,users/_search", "GET /user*/_search")
	if err := masking.Check(ctx); err != nil {
		t.Fatal(err)
	}
	rows := [][]string{{`{"hits":[{"_index":"orders","_source":{"email":"o"}},{"_index":"users","_source":{"email":"u","n":9007199254740993}}]}`}}
	if err := masking.MaskResult(0, []string{"hits"}, rows, maskTag); err != nil {
		t.Fatal(err)
	}
	if want := `{"hits":[{"_index":"orders","_source":{"email":"o"}},{"_index":"users","_source":{"email":"***","n":9007199254740993}}]}`; rows[0][0] != want {
		t.Errorf("MaskResult = %s, want %s", rows[0][0], want)
	}
	if err := masking.MaskResult(2, []string{"hits"}, [][]string{{"{"}}, maskTag); err != nil {
		t.Errorf("MaskResult of a result past the requests = %v", err)
	}
	tests := []struct {
		value, want string
		refusal     bool
	}{
		{value: `{"hits":[{"_index":"users-new","_source":{"email":"n"}}]}`, want: `the result holds documents of index "users-new", which is not synced, and data masking is configured; sync the database and run the query again`, refusal: true},
		{value: `{"hits":[{"_index":"users","fields":{"email_copy":["u"]}}]}`, want: `failed to mask hit 0: field "email_copy" is not in the mapping of "users" read for the request, so its values cannot be masked; run the request again`, refusal: true},
		{value: `{`, want: "failed to mask ES response: failed to unmarshal hits column: unexpected EOF"},
	}
	for _, tc := range tests {
		err := masking.MaskResult(1, []string{"hits"}, [][]string{{`{"hits":[]}`}, {tc.value}}, maskTag)
		var refusal *document.Refusal
		if err == nil || err.Error() != tc.want || errors.As(err, &refusal) != tc.refusal {
			t.Errorf("MaskResult of %s = %v, want %s", tc.value, err, tc.want)
		}
	}
}

func TestMaskingDefaultTag(t *testing.T) {
	byTag := func(tag string, _ any) (any, bool, error) {
		return "[" + tag + "]", true, nil
	}
	schema := &document.Schema{
		Type:       document.Object,
		DefaultTag: "__bb_idx_users#1",
		Properties: map[string]*document.Schema{
			"public":              {Exempt: true},
			"secret":              {Tag: "bb.secret#1"},
			"exempt_secret_alias": {Exempt: true},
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
	mappings := Mappings{
		"users": mappingOf(
			field("public", "keyword"),
			field("secret", "keyword"),
			field("secret_alias", "alias", "secret"),
			field("exempt_secret_alias", "alias", "secret"),
			field("extra", "keyword"),
			field("nested", "object"),
			field("nested.ok", "keyword"),
			field("nested.other", "keyword"),
			field("inherited", "object"),
			field("inherited.ok", "keyword"),
			field("inherited.other", "keyword"),
		),
	}
	db := &document.Database{
		Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "users"}},
		}}},
		Tables: []document.Table{{Name: "users", Schema: schema}},
	}
	m := NewMasking(db)

	// Predicates: exempt fields allowed; unknown, strong, and alias fields refused cleanly without leaking raw tags.
	for _, body := range []string{
		`{"query":{"term":{"public":"ok"}}}`,
		`{"query":{"term":{"nested.ok":"1"}}}`,
		`{"query":{"term":{"inherited.ok":"1"}}}`,
	} {
		req := AnalyzeRequest("GET", "/users/_search", body)
		if err := m.Requests([]*RequestAnalysis{req}, &mappingReader{mappings: mappings}).Check(context.Background()); err != nil {
			t.Errorf("Check(%s) = %v; want nil", body, err)
		}
	}
	for _, tc := range []struct {
		body string
		want string
	}{
		{body: `{"query":{"term":{"extra":"e"}}}`, want: `using masked field "extra" in query predicate is not allowed`},
		{body: `{"query":{"term":{"unmapped_extra":"e"}}}`, want: `using masked field "unmapped_extra" in query predicate is not allowed`},
		{body: `{"query":{"term":{"secret":"s"}}}`, want: `using masked field "secret" in query predicate is not allowed`},
		{body: `{"query":{"term":{"nested.other":"2"}}}`, want: `using masked field "nested.other" in query predicate is not allowed`},
		{body: `{"query":{"term":{"inherited.other":"2"}}}`, want: `using masked field "inherited.other" in query predicate is not allowed`},
		{body: `{"query":{"term":{"secret_alias":"s"}}}`, want: `using masked field "secret_alias" in query predicate is not allowed`},
		{body: `{"query":{"term":{"exempt_secret_alias":"s"}}}`, want: `using field "exempt_secret_alias", which holds masked field "secret", in query predicate is not allowed`},
	} {
		req := AnalyzeRequest("GET", "/users/_search", tc.body)
		err := m.Requests([]*RequestAnalysis{req}, &mappingReader{mappings: mappings}).Check(context.Background())
		var refusal *document.Refusal
		if !errors.As(err, &refusal) || refusal.Message != tc.want || !refusal.Condition {
			t.Errorf("Check(%s) = %v; want refusal %q", tc.body, err, tc.want)
		}
		if strings.Contains(refusal.Message, "__bb_") || strings.Contains(refusal.Message, "bb.secret") {
			t.Errorf("refusal leaked raw tag: %q", refusal.Message)
		}
	}

	// Masking in _source, fields, sort.
	searchReq := AnalyzeRequest("GET", "/users/_search", `{"sort":["public","secret","extra"]}`)
	values := []string{`{"hits":[{"_index":"users","_source":{"public":"p","secret":"s","extra":"e","nested":{"ok":"1","other":"2"},"inherited":{"ok":"3","other":"4"}},"fields":{"public":["p"],"secret":["s"],"extra":["e"]},"sort":["p","s","e"]}]}`}
	want := `{"hits":[{"_index":"users","_source":{"extra":"[__bb_idx_users#1]","inherited":{"ok":"3","other":"[__bb_idx_users#1]"},"nested":{"ok":"1","other":"[__bb_nested#1]"},"public":"p","secret":"[bb.secret#1]"},"fields":{"extra":["[__bb_idx_users#1]"],"public":["p"],"secret":["[bb.secret#1]"]},"sort":["p","[bb.secret#1]","[__bb_idx_users#1]"]}]}`
	if err := m.MaskRow(searchReq, mappings, []string{"hits"}, values, byTag); err != nil || values[0] != want {
		t.Errorf("MaskRow search = %s, %v; want %s", values[0], err, want)
	}

	// Masking in _source GET.
	srcReq := AnalyzeRequest("GET", "/users/_source/1", "")
	srcCols := []string{"public", "secret", "extra", "nested", "inherited"}
	srcVals := []string{`"p"`, `"s"`, `{"deep":"e"}`, `{"ok":"1","other":"2"}`, `{"ok":"3","other":"4"}`}
	wantSrc := []string{`"p"`, `"[bb.secret#1]"`, `{"deep":"[__bb_idx_users#1]"}`, `{"ok":"1","other":"[__bb_nested#1]"}`, `{"ok":"3","other":"[__bb_idx_users#1]"}`}
	if err := m.MaskRow(srcReq, mappings, srcCols, srcVals, byTag); err != nil || !slices.Equal(srcVals, wantSrc) {
		t.Errorf("MaskRow _source = %q, %v; want %q", srcVals, err, wantSrc)
	}
}

func TestMaskingDatabaseDefaultAndUnsynced(t *testing.T) {
	byTag := func(tag string, _ any) (any, bool, error) {
		return "[" + tag + "]", true, nil
	}
	defaultSchema := &document.Schema{
		Type:       document.Object,
		DefaultTag: "__bb_default#1",
		Properties: map[string]*document.Schema{"public": {Exempt: true}},
	}

	// Leak 1: unsynced cluster (Metadata == nil, Tables == nil, Default != nil) must fail closed.
	unsynced := NewMasking(&document.Database{
		Default: func(string) (*document.Schema, error) { return defaultSchema, nil },
	})
	for _, url := range []string{"/users/_search", "/_search", "/user*/_search", "/users/_source/1"} {
		req := AnalyzeRequest("GET", url, "")
		err := unsynced.Requests([]*RequestAnalysis{req}, &mappingReader{}).Check(context.Background())
		var refusal *document.Refusal
		if !errors.As(err, &refusal) {
			t.Errorf("unsynced Check(%s) = %v; want *document.Refusal", url, err)
		}
	}
	// MaskRow on an unsynced cluster with Default != nil also refuses hits of unsynced indices.
	err := unsynced.MaskRow(AnalyzeRequest("GET", "/users/_search", ""), nil, []string{"hits"}, []string{`{"hits":[{"_index":"users","_source":{"secret":"s"}}]}`}, byTag)
	var refusal *document.Refusal
	if !errors.As(err, &refusal) {
		t.Errorf("unsynced MaskRow = %v; want *document.Refusal", err)
	}

	// Synced cluster with Database.Default resolving an index absent from Tables,
	// while an explicitly listed nil-schema table stays unmasked.
	errBoom := errors.New("default schema error")
	var defaultCalls []string
	synced := NewMasking(&document.Database{
		Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "orders"}, {Name: "users"}, {Name: "broken"}},
		}}},
		Tables: []document.Table{
			{Name: "orders", Schema: nil},
		},
		Default: func(table string) (*document.Schema, error) {
			defaultCalls = append(defaultCalls, table)
			if table == "broken" {
				return nil, errBoom
			}
			return defaultSchema, nil
		},
	})
	reader := &mappingReader{mappings: Mappings{
		"users": mappingOf(field("public", "keyword"), field("secret", "keyword")),
	}}

	// Listed unmasked table does not trigger Default and is allowed.
	if err := synced.Requests([]*RequestAnalysis{AnalyzeRequest("GET", "/orders/_search", `{"query":{"term":{"secret":"s"}}}`)}, reader).Check(context.Background()); err != nil {
		t.Errorf("Check(orders) = %v; want nil", err)
	}
	if len(defaultCalls) != 0 {
		t.Errorf("Default called for listed table orders: %v", defaultCalls)
	}

	// Resolved index absent from Tables uses Database.Default for Check, TablesNeedingMapping, and MaskResult.
	usersSearch := AnalyzeRequest("GET", "/users/_search", `{"query":{"term":{"public":"ok"}}}`)
	reqMasking := synced.Requests([]*RequestAnalysis{usersSearch}, reader)
	if err := reqMasking.Check(context.Background()); err != nil {
		t.Fatalf("Check(users) = %v", err)
	}
	if !reflect.DeepEqual(reader.reads, [][]string{{"users"}}) {
		t.Errorf("mapping reads = %v; want [[users]]", reader.reads)
	}
	rows := [][]string{{`{"hits":[{"_index":"users","_source":{"public":"ok","secret":"s"}}]}`}}
	if err := reqMasking.MaskResult(0, []string{"hits"}, rows, byTag); err != nil {
		t.Fatalf("MaskResult(users) = %v", err)
	}
	if want := `{"hits":[{"_index":"users","_source":{"public":"ok","secret":"[__bb_default#1]"}}]}`; rows[0][0] != want {
		t.Errorf("MaskResult(users) = %s; want %s", rows[0][0], want)
	}
	// Predicate on unknown field of Default-backed index is refused.
	if err := synced.Requests([]*RequestAnalysis{AnalyzeRequest("GET", "/users/_search", `{"query":{"term":{"secret":"s"}}}`)}, reader).Check(context.Background()); !errors.As(err, &refusal) || !refusal.Condition {
		t.Errorf("Check(users predicate on secret) = %v; want condition refusal", err)
	}

	// Error from Database.Default fails closed in Check and propagates from Requests().Check and MaskResult.
	brokenSearch := AnalyzeRequest("GET", "/broken/_search", "")
	if r := synced.Check(brokenSearch, reader.mappings); r == nil || !errors.Is(r.SchemaError, errBoom) {
		t.Errorf("direct Check(broken) = %+v; want SchemaError %v", r, errBoom)
	}
	brokenReq := synced.Requests([]*RequestAnalysis{brokenSearch}, reader)
	if err := brokenReq.Check(context.Background()); !errors.Is(err, errBoom) {
		t.Errorf("Check(broken) = %v; want %v", err, errBoom)
	}
	if err := brokenReq.MaskResult(0, []string{"hits"}, [][]string{{`{"hits":[{"_index":"broken","_source":{"a":1}}]}`}}, byTag); !errors.Is(err, errBoom) {
		t.Errorf("MaskResult(broken) = %v; want %v", err, errBoom)
	}
}
