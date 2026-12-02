package analysis_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/bytebase/omni/elasticsearch/analysis"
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

// testMaskers masks users and logs by email and contact.phone, leaves orders
// as it is, and fails any other index.
func testMaskers(index string) (analysis.DocumentMasker, error) {
	switch index {
	case "users", "logs":
		return pathMasker{"email": true, "contact.phone": true}, nil
	case "orders":
		return nil, nil
	default:
		return nil, errUnknownIndex
	}
}

func TestMaskResponse(t *testing.T) {
	for _, tc := range []struct {
		name       string
		api        analysis.MaskableAPI
		columns    []string
		values     []string
		sortFields []string
		want       []string
		wantErr    string
	}{
		{
			name:    "hits by their own index",
			api:     analysis.APIMaskSearch,
			columns: []string{"hits", "took"},
			values:  []string{`{"total":{"value":2},"hits":[{"_index":"orders","_source":{"email":"o@x"}},{"_index":"users","_source":{"name":"u","email":"u@x","contact":{"phone":"1","city":"c"}}}]}`, `3`},
			want:    []string{`{"hits":[{"_index":"orders","_source":{"email":"o@x"}},{"_index":"users","_source":{"contact":{"city":"c","phone":"******"},"email":"******","name":"u"}}],"total":{"value":2}}`, `3`},
		},
		{
			name:    "numbers keep their digits",
			api:     analysis.APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"orders","_source":{"id":9007199254740993,"f":1.50}}]}`},
			want:    []string{`{"hits":[{"_index":"orders","_source":{"f":1.50,"id":9007199254740993}}]}`},
		},
		{
			name:    "no hits array is left as written",
			api:     analysis.APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"total": {"value": 0}}`},
			want:    []string{`{"total": {"value": 0}}`},
		},
		{
			name:       "fields, highlight and sort",
			api:        analysis.APIMaskSearch,
			columns:    []string{"hits"},
			values:     []string{`{"hits":[{"_index":"users","fields":{"email":["a","b"],"contact.phone":["1"],"name":["n"]},"highlight":{"email":["<em>a</em>"],"name":["<em>n</em>"]},"sort":[30,"a","extra"]}]}`},
			sortFields: []string{"age", "email"},
			want:       []string{`{"hits":[{"_index":"users","fields":{"contact.phone":["******"],"email":["******","******"],"name":["n"]},"highlight":{"email":["******"],"name":["\u003cem\u003en\u003c/em\u003e"]},"sort":[30,"******","extra"]}]}`},
		},
		{
			name:       "an empty sort field is not masked",
			api:        analysis.APIMaskSearch,
			columns:    []string{"hits"},
			values:     []string{`{"hits":[{"_index":"users","sort":["a","b"]}]}`},
			sortFields: []string{"", "email"},
			want:       []string{`{"hits":[{"_index":"users","sort":["a","******"]}]}`},
		},
		{
			name:    "inner hits, nested, by the parent's index",
			api:     analysis.APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"users","_source":{"email":"r"},"inner_hits":{"a":{"hits":{"hits":[{"_index":"orders","_source":{"email":"l1"},"fields":{"email":["l1"]},"inner_hits":{"b":{"hits":{"hits":[{"_source":{"email":"l2"}}]}}}}]}},"c":{"hits":{"hits":[{"_source":{"email":"c"}}]}}}}]}`},
			want:    []string{`{"hits":[{"_index":"users","_source":{"email":"******"},"inner_hits":{"a":{"hits":{"hits":[{"_index":"orders","_source":{"email":"******"},"fields":{"email":["******"]},"inner_hits":{"b":{"hits":{"hits":[{"_source":{"email":"******"}}]}}}}]}},"c":{"hits":{"hits":[{"_source":{"email":"******"}}]}}}}]}`},
		},
		{
			name:    "a hit of an index the maskers refuse",
			api:     analysis.APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`{"hits":[{"_index":"orders"},{"_source":{"email":"x"}}]}`},
			wantErr: "unknown index",
		},
		{
			name:    "hits that do not decode",
			api:     analysis.APIMaskSearch,
			columns: []string{"hits"},
			values:  []string{`[]`},
			wantErr: "failed to unmarshal hits column: json: cannot unmarshal array into Go value of type map[string]interface {}",
		},
		{
			name:    "multi-search responses",
			api:     analysis.APIMaskSearch,
			columns: []string{"responses"},
			values:  []string{`[{"status":200},{"hits":{"total":{"value":1},"hits":[{"_index":"logs","_source":{"email":"l"}}]}},{"hits":{"hits":[{"_index":"orders","_source":{"email":"o"}}]}}]`},
			want:    []string{`[{"status":200},{"hits":{"hits":[{"_index":"logs","_source":{"email":"******"}}],"total":{"value":1}}},{"hits":{"hits":[{"_index":"orders","_source":{"email":"o"}}]}}]`},
		},
		{
			name:    "multi-get docs",
			api:     analysis.APIMaskMGet,
			columns: []string{"docs"},
			values:  []string{`[{"_index":"orders","_source":{"email":"o"}},{"_index":"users","found":true,"_source":{"email":"u","n":12345678901234567890}},{"_index":"missing","found":false}]`},
			want:    []string{`[{"_index":"orders","_source":{"email":"o"}},{"_index":"users","_source":{"email":"******","n":12345678901234567890},"found":true},{"_index":"missing","found":false}]`},
		},
		{
			name:    "a _doc read by its _index column",
			api:     analysis.APIMaskGetDoc,
			columns: []string{"_id", "_index", "_source"},
			values:  []string{`"1"`, `"users"`, `{"email":"u","n":1.50}`},
			want:    []string{`"1"`, `"users"`, `{"email":"******","n":1.5}`},
		},
		{
			name:    "an _explain read of an index left as it is",
			api:     analysis.APIMaskExplain,
			columns: []string{"_index", "_source"},
			values:  []string{`"orders"`, `{"email": "o"}`},
			want:    []string{`"orders"`, `{"email": "o"}`},
		},
		{
			name:    "a _doc read with no _index column",
			api:     analysis.APIMaskGetDoc,
			columns: []string{"_source"},
			values:  []string{`{"email":"u"}`},
			wantErr: "unknown index",
		},
		{
			name:    "a _source read is the caller's",
			api:     analysis.APIMaskGetSource,
			columns: []string{"email"},
			values:  []string{`"u"`},
			want:    []string{`"u"`},
		},
		{
			name:    "empty values and columns past the row",
			api:     analysis.APIMaskSearch,
			columns: []string{"hits", "responses"},
			values:  []string{""},
			want:    []string{""},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := slices.Clone(tc.values)
			err := analysis.MaskResponse(tc.api, tc.columns, values, tc.sortFields, testMaskers)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("MaskResponse error = %v, want %q", err, tc.wantErr)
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

func TestMaskResponseRefusesByMaskersError(t *testing.T) {
	values := []string{`{"hits":[{"_index":"users","_source":{}},{"_index":"other"}]}`}
	err := analysis.MaskResponse(analysis.APIMaskSearch, []string{"hits"}, values, nil, testMaskers)
	if !errors.Is(err, errUnknownIndex) {
		t.Fatalf("MaskResponse error = %v, want %v", err, errUnknownIndex)
	}
}
