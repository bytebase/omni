package analysis

import (
	"errors"
	"maps"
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

// maskingMapping is the synced mapping of a table maskingSchema masks: each
// field maskingSchema names, email's multi-field, and age.
func maskingMapping() fieldMapping {
	return mappingOf(
		field("name", "text"), field("email", "keyword"), field("email.keyword", "keyword", "email"),
		field("other", "keyword"), field("tags", "keyword"), field("age", "long"),
		field("contact", "object"), field("contact.phone", "keyword"), field("contact.city", "keyword"),
		field("votes", "nested"), field("votes.voter", "keyword"),
	)
}

// field is a column of a synced mapping, the fields it derives from named.
func field(path, fieldType string, derivedFrom ...string) *metadata.ColumnMetadata {
	return &metadata.ColumnMetadata{Name: path, Type: fieldType, DerivedFrom: derivedFrom}
}

// runtimeField is a column of a synced mapping that a script computes.
func runtimeField(path string) *metadata.ColumnMetadata {
	return &metadata.ColumnMetadata{Name: path, Type: "keyword", Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: "emit('x')"}}
}

func mappingOf(columns ...*metadata.ColumnMetadata) fieldMapping {
	mapping := fieldMapping{}
	for _, column := range columns {
		mapping[column.Name] = column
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
			Tables: []*metadata.TableMetadata{
				{Name: "logs-app", Columns: slices.Collect(maps.Values(maskingMapping()))},
				{Name: "orders", Columns: []*metadata.ColumnMetadata{field("email", "keyword")}},
				{Name: "users", Columns: slices.Collect(maps.Values(maskingMapping()))},
			},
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

// derivedMapping is the synced mapping of people, whose schema (derivedSchema)
// tags ssn, kids.kssn and attributes.pssn: ssn with a multi-field, an alias of
// it, a copy_to target three fields copy into with a multi-field of its own,
// a geo_point, a flattened field, a nested field, a passthrough object, and
// runtime fields, one composite.
func derivedMapping() []*metadata.ColumnMetadata {
	return []*metadata.ColumnMetadata{
		field("ssn", "keyword"), field("ssn.raw", "text", "ssn"), field("ssn_alias", "alias", "ssn"),
		field("name", "text"), field("addr", "object"), field("addr.zip", "keyword"),
		field("all_text", "text", "addr.zip", "name", "ssn"), field("all_text.kw", "keyword", "all_text"),
		field("loc", "geo_point"), field("attrs", "flattened"),
		field("kids", "nested"), field("kids.kssn", "keyword"),
		field("attributes", "passthrough"), field("attributes.pssn", "keyword"), field("pssn", "keyword", "attributes.pssn"),
		runtimeField("ssn_rt"), runtimeField("comp"), runtimeField("comp.a"),
	}
}

func derivedSchema() *document.Schema {
	tagged := &document.Schema{Tag: "mask"}
	return &document.Schema{Properties: map[string]*document.Schema{
		"ssn":        tagged,
		"name":       {},
		"kids":       {Type: document.Array, Items: &document.Schema{Properties: map[string]*document.Schema{"kssn": tagged}}},
		"attributes": {Properties: map[string]*document.Schema{"pssn": tagged}},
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
		{name: "_ssn", wantErr: &fieldError{field: "_ssn"}},
		{name: "_script", wantErr: &fieldError{field: "_script"}},
	}
	for _, tc := range tests {
		got, err := mapping.sources(tc.name)
		if !reflect.DeepEqual(err, tc.wantErr) || (tc.wantErr == nil && !slices.Equal(got, tc.want)) {
			t.Errorf("sources(%q) = %q, %+v; want %q, %+v", tc.name, got, err, tc.want, tc.wantErr)
		}
	}
	// Elasticsearch refuses an alias of an alias, but a cycle still ends.
	cycle := mappingOf(field("a", "alias", "b"), field("b", "alias", "a"))
	if got, err := cycle.sources("a"); err != nil || !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("sources of a cycle = %q, %+v", got, err)
	}
	if _, err := fieldMapping(nil).sources("ssn"); !reflect.DeepEqual(err, &fieldError{field: "ssn"}) {
		t.Errorf("sources with no mapping = %+v", err)
	}
	tags, tagged, err := mapping.tags("all_text.kw", derivedSchema())
	if err != nil || !slices.Equal(tags, []string{"mask"}) || tagged != "ssn" {
		t.Errorf("tags(all_text.kw) = %q, %q, %+v", tags, tagged, err)
	}
}

// derivedMasking is the Masking of people (masked, derivedMapping), orders (not
// masked, with a runtime field), stale (masked, synced before fields were
// recorded), the data stream logs-app (masked, derivedMapping), empty (masked,
// synced with no fields) and events (masking only actor), with the alias
// everyone on people and orders.
func derivedMasking() *Masking {
	return NewMasking(&document.Database{
		Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{
				{Name: "empty"},
				{Name: "events", Columns: []*metadata.ColumnMetadata{field("actor", "keyword"), field("ssn", "keyword")}},
				{Name: "logs-app", Columns: derivedMapping()},
				{Name: "orders", Columns: []*metadata.ColumnMetadata{field("status", "keyword"), field("ssn", "keyword"), runtimeField("order_rt")}},
				{Name: "people", Columns: derivedMapping()},
				{Name: "stale"},
			},
			Synonyms: []*metadata.SynonymMetadata{{Name: "everyone", TargetName: "orders"}, {Name: "everyone", TargetName: "people"}},
		}}},
		Tables: []document.Table{
			{Name: "empty", Schema: derivedSchema()},
			{Name: "events", Schema: &document.Schema{Properties: map[string]*document.Schema{"actor": {Tag: "mask"}}}},
			{Name: "logs-app", Schema: derivedSchema()},
			{Name: "orders", Schema: &document.Schema{Properties: map[string]*document.Schema{"status": {}}}},
			{Name: "people", Schema: derivedSchema()},
			{Name: "stale", Schema: derivedSchema()},
		},
	})
}

func TestMaskingCheckDerivedFields(t *testing.T) {
	tagged := func(field, taggedField string) *MaskingRefusal {
		return &MaskingRefusal{Field: field, Tag: "mask", TaggedField: taggedField}
	}
	runtime := func(field, table string) *MaskingRefusal {
		return &MaskingRefusal{RuntimeField: field, Table: table}
	}
	unsynced := func(field, table string) *MaskingRefusal {
		return &MaskingRefusal{UnsyncedField: field, Table: table}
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
		{name: "a field the mapping does not hold", url: "/people/_search", body: `{"query":{"term":{"level":"error"}}}`, want: unsynced("level", "people")},
		{name: "a sort the mapping does not hold", url: "/people/_search", body: `{"sort":[{"level":{"unmapped_type":"keyword"}}]}`, want: unsynced("level", "people")},
		{name: "a requested field the mapping does not hold", url: "/people/_search", body: `{"fields":["level"]}`, want: unsynced("level", "people")},
		{name: "a field of a table synced before fields", url: "/stale/_search", body: `{"query":{"term":{"name":"a"}}}`, want: unsynced("name", "stale")},
		{name: "a sort of a table synced before fields", url: "/stale/_search", body: `{"sort":["name"]}`, want: unsynced("name", "stale")},
		{name: "a table synced before fields, naming no field", url: "/stale/_search", body: `{"query":{"match_all":{}},"sort":["_score","_doc"]}`},
		{name: "a field of a table with no fields", url: "/empty/_search", body: `{"fields":["name"]}`, want: unsynced("name", "empty")},
		{name: "an untagged table", url: "/orders/_search", body: `{"query":{"term":{"order_rt":"1"}},"sort":["level"],"fields":["*","level"]}`},
		{name: "a tagged table beside an untagged one", url: "/orders,people/_search", body: `{"query":{"term":{"order_rt":"1"}}}`, want: unsynced("order_rt", "people")},
		{name: "a runtime field through an alias of two tables", url: "/everyone/_search", body: `{"fields":["ssn_rt"]}`, want: runtime("ssn_rt", "people")},
		{name: "a pattern target", url: "/peo*,orders/_search", body: `{"query":{"term":{"ssn_alias":"1"}}}`, want: tagged("ssn_alias", "ssn")},
		{name: "a script sort", url: "/people/_search", body: `{"sort":{"_script":{"type":"number","script":"0"}}}`, want: &MaskingRefusal{ScriptSort: true}},
		{name: "a field named with an underscore", url: "/people/_search", body: `{"query":{"term":{"_ssn":"1"}}}`, want: unsynced("_ssn", "people")},
		{name: "metadata fields", url: "/people/_search", body: `{"query":{"bool":{"filter":[{"term":{"_id":"1"}},{"terms":{"_index":["people"],"boost":2,"_name":"q"}},{"range":{"name":{"gte":"a"},"_name":"r"}}]}},"fields":["_id"],"sort":["_doc"]}`},
		{name: "a multi-search, each search on its own index", url: "/_msearch", body: "{\"index\":\"orders\"}\n{\"query\":{\"term\":{\"status\":\"open\"}},\"fields\":[\"order_rt\"],\"sort\":[\"status\"]}\n{\"index\":\"people\"}\n{\"query\":{\"term\":{\"name\":\"a\"}}}\n"},
		{name: "a multi-search's search on a masked index", url: "/_msearch", body: "{\"index\":\"orders\"}\n{\"query\":{\"term\":{\"status\":\"open\"}}}\n{\"index\":\"people\"}\n{\"fields\":[\"order_rt\"]}\n", want: unsynced("order_rt", "people")},
		{name: "a multi-search whose last header has no body", url: "/_msearch", body: "{\"index\":\"people\"}\n{\"query\":{\"term\":{\"name\":\"a\"}}}\n{\"index\":\"orders\"}\n{\"query\":{\"term\":{\"status\":\"open\"}}}\n{\"index\":\"people\"}\n", want: unsynced("status", "people")},
		{name: "a geo field named like a parameter of another geo query", url: "/people/_search", body: `{"query":{"geo_shape":{"distance":{"shape":{"type":"envelope","coordinates":[[0,10],[10,0]]}}}}}`, want: unsynced("distance", "people")},
		{name: "a geo_distance field named like its parameter", url: "/people/_search", body: `{"query":{"geo_distance":{"distance":"1km","ignore_unmapped":{"lat":1,"lon":2}}}}`, want: unsynced("ignore_unmapped", "people")},
		{name: "a field named boost", url: "/people/_search", body: `{"query":{"term":{"boost":"1"}}}`, want: unsynced("boost", "people")},
		{name: "terms parameters", url: "/people/_search", body: `{"query":{"terms":{"name":["a"],"boost":2,"_name":"q"}}}`},
		{name: "a tag on the second of two masked tables", url: "/events,people/_search", body: `{"query":{"term":{"ssn_alias":"1"}}}`, want: tagged("ssn_alias", "ssn")},
		{name: "a tagged field of a table synced before fields", url: "/stale/_search", body: `{"query":{"term":{"ssn":"1"}}}`, want: tagged("ssn", "")},
		{name: "the second of two masked tables", url: "/logs-app,stale/_search", body: `{"query":{"term":{"name":"a"}}}`, want: unsynced("name", "stale")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := derivedMasking().Check(AnalyzeRequest("GET", tc.url, tc.body)); !reflect.DeepEqual(got, tc.want) {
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
			name:    "an untagged table's runtime and unsynced fields",
			url:     "/orders/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"orders","fields":{"order_rt":["1"],"level":["x"]}}]}`},
			want:    []string{`{"hits":[{"_index":"orders","fields":{"level":["x"],"order_rt":["1"]}}]}`},
		},
		{
			name:    "a table synced before fields, its _source",
			url:     "/stale/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"stale","_source":{"ssn":"1"}}]}`},
			want:    []string{`{"hits":[{"_index":"stale","_source":{"ssn":"***"}}]}`},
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
			wantErr: `failed to mask hit 0: field "ssn_copy" is not in the synced mapping of "people", so its values cannot be masked; sync the database`,
		},
		{
			name:    "a field of a table synced before fields",
			url:     "/stale/_search",
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"stale","fields":{"name":["Ann"]}}]}`},
			wantErr: `failed to mask hit 0: field "name" is not in the synced mapping of "stale", so its values cannot be masked; sync the database`,
		},
		{
			name:    "a sort the mapping does not hold",
			url:     "/people/_search",
			body:    `{"sort":["level"]}`,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"people","sort":["x"]}]}`},
			wantErr: `failed to mask hit 0: field "level" is not in the synced mapping of "people", so its values cannot be masked; sync the database`,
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
			err := derivedMasking().MaskRow(AnalyzeRequest(method, tc.url, tc.body), tc.columns, tc.values, maskTag)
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
