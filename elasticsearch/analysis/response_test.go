package analysis

import (
	"errors"
	"slices"
	"testing"
)

// pathMasker masks the values at its paths, through the items of arrays.
type pathMasker map[string]bool

func (m pathMasker) Source(source any) (any, error) { return m.mask("", source), nil }

func (m pathMasker) Field(path string, value any) (any, error) {
	if m[path] {
		return "******", nil
	}
	return value, nil
}

func (m pathMasker) mask(path string, value any) any {
	switch value := value.(type) {
	case map[string]any:
		for key, child := range value {
			childPath := key
			if path != "" {
				childPath = path + "." + key
			}
			if m[childPath] {
				value[key] = "******"
			} else {
				value[key] = m.mask(childPath, child)
			}
		}
	case []any:
		for i, item := range value {
			value[i] = m.mask(path, item)
		}
	}
	return value
}

var errUnknownIndex = errors.New("unknown index")

// testMaskers masks users and logs by email, contact.phone and
// posts.votes.voter, leaves orders
// as it is, and fails any other index.
func testMaskers(index string) (documentMasker, error) {
	switch index {
	case "users", "logs":
		return pathMasker{"email": true, "contact.phone": true, "posts.votes.voter": true}, nil
	case "orders":
		return nil, nil
	default:
		return nil, errUnknownIndex
	}
}

func TestMaskResponse(t *testing.T) {
	for _, tc := range []struct {
		name       string
		api        MaskableAPI
		columns    []string
		values     []string
		sortFields [][]string
		want       []string
		wantErr    string
	}{
		{
			name:    "hits by their own index",
			api:     APIMaskSearch,
			columns: []string{"hits", "took"},
			values:  []string{`{"total":{"value":2},"hits":[{"_index":"orders","_source":{"email":"o@x"}},{"_index":"users","_source":{"name":"u","email":"u@x","contact":{"phone":"1","city":"c"}}}]}`, `3`},
			want:    []string{`{"hits":[{"_index":"orders","_source":{"email":"o@x"}},{"_index":"users","_source":{"contact":{"city":"c","phone":"******"},"email":"******","name":"u"}}],"total":{"value":2}}`, `3`},
		},
		{
			name:    "numbers keep their digits",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"orders","_source":{"id":9007199254740993,"f":1.50}}]}`},
			want:    []string{`{"hits":[{"_index":"orders","_source":{"f":1.50,"id":9007199254740993}}]}`},
		},
		{
			name:    "no hits array is left as written",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"total": {"value": 0}}`},
			want:    []string{`{"total": {"value": 0}}`},
		},
		{
			name:       "fields, highlight and sort",
			api:        APIMaskSearch,
			columns:    []string{"hits"},
			values:     []string{`{"hits":[{"_index":"users","fields":{"email":["a","b"],"contact.phone":["1"],"name":["n"]},"highlight":{"email":["<em>a</em>"],"name":["<em>n</em>"]},"sort":[30,"a","extra"]}]}`},
			sortFields: [][]string{{"age", "email"}},
			want:       []string{`{"hits":[{"_index":"users","fields":{"contact.phone":["******"],"email":["******","******"],"name":["n"]},"highlight":{"email":["******"],"name":["\u003cem\u003en\u003c/em\u003e"]},"sort":[30,"******","extra"]}]}`},
		},
		{
			name:    "ignored field values",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"users","_ignored":["email"],"ignored_field_values":{"email":["a","b"],"contact.phone":["1"],"posts":[{"votes":[{"voter":"v","n":1}]}],"name":["n"]},"inner_hits":{"i":{"hits":{"hits":[{"_index":"users","ignored_field_values":{"email":["c"]}}]}}}},{"_index":"orders","ignored_field_values":{"email":["o"]}}]}`},
			want:    []string{`{"hits":[{"_ignored":["email"],"_index":"users","ignored_field_values":{"contact.phone":["******"],"email":["******","******"],"name":["n"],"posts":[{"votes":[{"n":1,"voter":"******"}]}]},"inner_hits":{"i":{"hits":{"hits":[{"_index":"users","ignored_field_values":{"email":["******"]}}]}}}},{"_index":"orders","ignored_field_values":{"email":["o"]}}]}`},
		},
		{
			name:    "ignored field values of a multi-search",
			api:     APIMaskSearch,
			columns: []string{"responses"},
			values:  []string{`[{"hits":{"hits":[{"_index":"users","ignored_field_values":{"email":["a"]}}]}}]`},
			want:    []string{`[{"hits":{"hits":[{"_index":"users","ignored_field_values":{"email":["******"]}}]}}]`},
		},
		{
			name:       "a sort by _score keeps the clauses after it in place",
			api:        APIMaskSearch,
			columns:    []string{"hits"},
			values:     []string{`{"hits":[{"_index":"users","sort":[1.5,"a"]}]}`},
			sortFields: [][]string{{"_score", "email"}},
			want:       []string{`{"hits":[{"_index":"users","sort":[1.5,"******"]}]}`},
		},
		{
			name:       "a script sort is refused",
			api:        APIMaskSearch,
			columns:    []string{"hits"},
			values:     []string{`{"hits":[{"_index":"users","sort":["a"]}]}`},
			sortFields: [][]string{{"_script"}},
			wantErr:    "failed to mask hit 0: the values of a script sort cannot be masked; sort by fields",
		},
		{
			name:       "a script sort of an unmasked index is left as it is",
			api:        APIMaskSearch,
			columns:    []string{"hits"},
			values:     []string{`{"hits":[{"_index":"orders","sort":["a"]}]}`},
			sortFields: [][]string{{"_script"}},
			want:       []string{`{"hits":[{"_index":"orders","sort":["a"]}]}`},
		},
		{
			name:    "fields grouping a nested field's values",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"users","fields":{"contact":[{"phone":["1"],"city":["c"]}],"posts":[{"votes":[{"voter":["v"]}]}]}}]}`},
			want:    []string{`{"hits":[{"_index":"users","fields":{"contact":[{"city":["c"],"phone":["******"]}],"posts":[{"votes":[{"voter":["******"]}]}]}}]}`},
		},
		{
			name:    "an object value of a masked field",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"users","fields":{"contact.phone":[{"type":"Point","coordinates":[1,2]}]}}]}`},
			want:    []string{`{"hits":[{"_index":"users","fields":{"contact.phone":["******"]}}]}`},
		},
		{
			name:    "inner hits, nested, by the parent's index",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"users","_source":{"email":"r"},"inner_hits":{"a":{"hits":{"hits":[{"_index":"orders","_source":{"email":"l1"},"fields":{"email":["l1"]},"inner_hits":{"b":{"hits":{"hits":[{"_source":{"email":"l2"}}]}}}}]}},"c":{"hits":{"hits":[{"_source":{"email":"c"}}]}}}}]}`},
			want:    []string{`{"hits":[{"_index":"users","_source":{"email":"******"},"inner_hits":{"a":{"hits":{"hits":[{"_index":"orders","_source":{"email":"******"},"fields":{"email":["******"]},"inner_hits":{"b":{"hits":{"hits":[{"_source":{"email":"******"}}]}}}}]}},"c":{"hits":{"hits":[{"_source":{"email":"******"}}]}}}}]}`},
		},
		{
			name:    "nested inner hits by their _nested path",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"users","inner_hits":{"contact":{"hits":{"hits":[{"_nested":{"field":"contact","offset":0},"_source":{"phone":"1","email":"e"},"fields":{"contact.phone":["1"]}}]}},"posts":{"hits":{"hits":[{"_nested":{"field":"posts","offset":0},"_source":{"votes":[{"voter":"v"}]},"inner_hits":{"votes":{"hits":{"hits":[{"_nested":{"field":"posts","offset":0,"_nested":{"field":"votes","offset":0}},"_source":{"voter":"v"}}]}}}}]}}}}]}`},
			want:    []string{`{"hits":[{"_index":"users","inner_hits":{"contact":{"hits":{"hits":[{"_nested":{"field":"contact","offset":0},"_source":{"email":"e","phone":"******"},"fields":{"contact.phone":["******"]}}]}},"posts":{"hits":{"hits":[{"_nested":{"field":"posts","offset":0},"_source":{"votes":[{"voter":"******"}]},"inner_hits":{"votes":{"hits":{"hits":[{"_nested":{"_nested":{"field":"votes","offset":0},"field":"posts","offset":0},"_source":{"voter":"******"}}]}}}}]}}}}]}`},
		},
		{
			name:    "a nested inner hit whose object is masked whole",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"users","inner_hits":{"email":{"hits":{"hits":[{"_nested":{"field":"email","offset":0},"_source":{"local":"a"}}]}}}}]}`},
			want:    []string{`{"hits":[{"_index":"users","inner_hits":{"email":{"hits":{"hits":[{"_nested":{"field":"email","offset":0},"_source":"******"}]}}}}]}`},
		},
		{
			name:       "inner hits with their own sort are refused",
			api:        APIMaskSearch,
			columns:    []string{"hits"},
			values:     []string{`{"hits":[{"_index":"users","inner_hits":{"contact":{"hits":{"hits":[{"_nested":{"field":"contact","offset":0},"sort":["1"]}]}}}}]}`},
			sortFields: [][]string{{"name"}},
			wantErr:    "failed to mask hit 0: the sort values of inner_hits.contact, which sets its own sort, cannot be masked",
		},
		{
			name:    "a hit of an index the maskers refuse",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"orders"},{"_source":{"email":"x"}}]}`},
			wantErr: "unknown index",
		},
		{
			name:    "hits that do not decode",
			api:     APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`[]`},
			wantErr: "failed to unmarshal hits column: json: cannot unmarshal array into Go value of type map[string]interface {}",
		},
		{
			name:    "multi-search responses",
			api:     APIMaskSearch,
			columns: []string{"responses"},
			values:  []string{`[{"status":200},{"hits":{"total":{"value":1},"hits":[{"_index":"logs","_source":{"email":"l"}}]}},{"hits":{"hits":[{"_index":"orders","_source":{"email":"o"}}]}}]`},
			want:    []string{`[{"status":200},{"hits":{"hits":[{"_index":"logs","_source":{"email":"******"}}],"total":{"value":1}}},{"hits":{"hits":[{"_index":"orders","_source":{"email":"o"}}]}}]`},
		},
		{
			name:       "multi-search responses by their own search's sort",
			api:        APIMaskSearch,
			columns:    []string{"responses"},
			values:     []string{`[{"hits":{"hits":[{"_index":"users","sort":["n"]}]}},{"hits":{"hits":[{"_index":"users","sort":["e"]}]}},{"hits":{"hits":[{"_index":"users","sort":["x"]}]}}]`},
			sortFields: [][]string{{"name"}, {"email"}},
			want:       []string{`[{"hits":{"hits":[{"_index":"users","sort":["n"]}]}},{"hits":{"hits":[{"_index":"users","sort":["******"]}]}},{"hits":{"hits":[{"_index":"users","sort":["x"]}]}}]`},
		},
		{
			name:    "multi-get docs",
			api:     APIMaskMGet,
			columns: []string{"docs"},
			values:  []string{`[{"_index":"orders","_source":{"email":"o"}},{"_index":"users","found":true,"_source":{"email":"u","n":12345678901234567890}},{"_index":"missing","found":false}]`},
			want:    []string{`[{"_index":"orders","_source":{"email":"o"}},{"_index":"users","_source":{"email":"******","n":12345678901234567890},"found":true},{"_index":"missing","found":false}]`},
		},
		{
			name:    "multi-get stored fields",
			api:     APIMaskMGet,
			columns: []string{"docs"},
			values:  []string{`[{"_index":"users","fields":{"email":["u"],"name":["n"]}}]`},
			want:    []string{`[{"_index":"users","fields":{"email":["******"],"name":["n"]}}]`},
		},
		{
			name:    "a _doc read by its _index column",
			api:     APIMaskGetDoc,
			columns: []string{"_id", "_index", "_source"},
			values:  []string{`"1"`, `"users"`, `{"email":"u","n":1.50}`},
			want:    []string{`"1"`, `"users"`, `{"email":"******","n":1.50}`},
		},
		{
			name:    "a _doc read's stored fields",
			api:     APIMaskGetDoc,
			columns: []string{"_index", "fields"},
			values:  []string{`"users"`, `{"email":["u"],"name":["n"]}`},
			want:    []string{`"users"`, `{"email":["******"],"name":["n"]}`},
		},
		{
			name:    "an _explain read's document",
			api:     APIMaskExplain,
			columns: []string{"_index", "explanation", "get"},
			values:  []string{`"users"`, `{"value":1}`, `{"found":true,"_source":{"email":"u","name":"n"},"fields":{"email":["u"]}}`},
			want:    []string{`"users"`, `{"value":1}`, `{"_source":{"email":"******","name":"n"},"fields":{"email":["******"]},"found":true}`},
		},
		{
			name:    "an _explain read of an index left as it is",
			api:     APIMaskExplain,
			columns: []string{"_index", "get"},
			values:  []string{`"orders"`, `{"_source": {"email": "o"}}`},
			want:    []string{`"orders"`, `{"_source": {"email": "o"}}`},
		},
		{
			name:    "an update's get",
			api:     APIMaskWrite,
			columns: []string{"_id", "_index", "get", "result"},
			values:  []string{`"1"`, `"users"`, `{"found":true,"_source":{"name":"a","email":"a@x","contact":[{"phone":"1"},{"phone":"2"}]}}`, `"updated"`},
			want:    []string{`"1"`, `"users"`, `{"_source":{"contact":[{"phone":"******"},{"phone":"******"}],"email":"******","name":"a"},"found":true}`, `"updated"`},
		},
		{
			name:    "each bulk item's get by its own index",
			api:     APIMaskWrite,
			columns: []string{"errors", "items"},
			values:  []string{`false`, `[{"update":{"_index":"users","_id":"2","get":{"_source":{"email":"b@x"}},"status":200}},{"update":{"_index":"orders","_id":"3","get":{"_source":{"email":"o@x"}}}},{"index":{"_index":"other","_id":"4","status":201}}]`},
			want:    []string{`false`, `[{"update":{"_id":"2","_index":"users","get":{"_source":{"email":"******"}},"status":200}},{"update":{"_id":"3","_index":"orders","get":{"_source":{"email":"o@x"}}}},{"index":{"_id":"4","_index":"other","status":201}}]`},
		},
		{
			name:    "a bulk item's get of an unknown index",
			api:     APIMaskWrite,
			columns: []string{"items"},
			values:  []string{`[{"update":{"_index":"other","get":{"_source":{"email":"b@x"}}}}]`},
			wantErr: "unknown index",
		},
		{
			name:    "a _doc read with no _index column",
			api:     APIMaskGetDoc,
			columns: []string{"_source"},
			values:  []string{`{"email":"u"}`},
			wantErr: "unknown index",
		},
		{
			name:    "a _source read is the caller's",
			api:     APIMaskGetSource,
			columns: []string{"email"},
			values:  []string{`"u"`},
			want:    []string{`"u"`},
		},
		{
			name:    "empty values and columns past the row",
			api:     APIMaskSearch,
			columns: []string{"hits", "responses"},
			values:  []string{""},
			want:    []string{""},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := slices.Clone(tc.values)
			err := maskResponse(tc.api, tc.columns, values, tc.sortFields, testMaskers)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("maskResponse error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for i, want := range tc.want {
				if values[i] != want {
					t.Errorf("value %d = %s, want %s", i, values[i], want)
				}
			}
		})
	}
}

func TestMaskResponseRefusesUnmaskableValues(t *testing.T) {
	values := []string{`{"hits":[{"_index":"users","sort":["a"]}]}`}
	err := maskResponse(APIMaskSearch, []string{"hits"}, values, [][]string{{"_script"}}, testMaskers)
	if !errors.Is(err, ErrUnmaskable) {
		t.Fatalf("maskResponse error = %v, want %v", err, ErrUnmaskable)
	}
}

func TestMaskResponseRefusesByMaskersError(t *testing.T) {
	values := []string{`{"hits":[{"_index":"users","_source":{}},{"_index":"other"}]}`}
	err := maskResponse(APIMaskSearch, []string{"hits"}, values, nil, testMaskers)
	if !errors.Is(err, errUnknownIndex) {
		t.Fatalf("maskResponse error = %v, want %v", err, errUnknownIndex)
	}
}
