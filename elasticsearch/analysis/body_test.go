package analysis_test

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/elasticsearch/analysis"
)

// TestMultiSearchBody holds a multi-search to the analysis of each of its
// searches: a blocked feature in any search blocks the request, and the one
// _source filter keeps every field some search keeps.
func TestMultiSearchBody(t *testing.T) {
	for _, tc := range []struct {
		body              string
		blocked           []analysis.BlockedFeature
		disabled          bool
		includes, exclude []string
		predicates        []string
	}{
		{body: "{}\n{\"_source\":[\"name\"]}\n", includes: []string{"name"}},
		{body: "{}\n{\"query\":{\"term\":{\"ssn\":\"1\"}}}\n{}\n{\"aggs\":{\"a\":{\"terms\":{\"field\":\"ssn\"}}}}\n", blocked: []analysis.BlockedFeature{analysis.BlockedFeatureAggs}, predicates: []string{"ssn"}},
		{body: "{}\n{\"_source\":[\"name\"]}\n{}\n{\"_source\":[\"email\",\"name\"]}\n", includes: []string{"name", "email"}},
		{body: "{}\n{\"_source\":[\"name\"]}\n{}\n{}\n"},
		{body: "{}\n{\"_source\":false}\n{}\n{\"_source\":[\"name\"]}\n", includes: []string{"name"}},
		{body: "{}\n{\"_source\":false}\n", disabled: true},
		{body: "{}\n{\"_source\":{\"excludes\":[\"ssn\",\"age\"]}}\n{}\n{\"_source\":{\"excludes\":[\"ssn\"]}}\n", exclude: []string{"ssn"}},
		{body: "{}\n{\"_source\":{\"excludes\":[\"ssn\"]}}\n{}\n{}\n"},
		{body: "{}\n{\"_source\":[]}\n{}\n{\"_source\":[\"name\"]}\n"},
		{body: "{}\n{\"_source\":{\"includes\":[]}}\n{}\n{\"_source\":[\"name\"]}\n"},
	} {
		a := analysis.AnalyzeRequest("POST", "/users/_msearch", tc.body)
		if !slices.Equal(a.BlockedFeatures, tc.blocked) || a.SourceDisabled != tc.disabled ||
			!slices.Equal(a.SourceFields, tc.includes) || !slices.Equal(a.SourceExcludes, tc.exclude) ||
			!slices.Equal(a.PredicateFields, tc.predicates) {
			t.Errorf("%q: blocked %v, disabled %v, includes %q, excludes %q, predicates %q; want %v, %v, %q, %q, %q",
				tc.body, a.BlockedFeatures, a.SourceDisabled, a.SourceFields, a.SourceExcludes, a.PredicateFields,
				tc.blocked, tc.disabled, tc.includes, tc.exclude, tc.predicates)
		}
	}
}

// TestSearchOfAnIndexNamedMultiSearch holds a search of an index whose name
// holds _msearch to the analysis of one JSON body.
func TestSearchOfAnIndexNamedMultiSearch(t *testing.T) {
	a := analysis.AnalyzeRequest("POST", "/logs_msearch/_search", `{"aggs":{"a":{"terms":{"field":"ssn"}}}}`)
	if !slices.Equal(a.BlockedFeatures, []analysis.BlockedFeature{analysis.BlockedFeatureAggs}) {
		t.Errorf("blocked %v, want aggregations", a.BlockedFeatures)
	}
	if want := [][]string{{"logs_msearch"}}; !slices.EqualFunc(a.Targets, want, slices.Equal) {
		t.Errorf("Targets = %q, want %q", a.Targets, want)
	}
}

// TestSortFields holds each search's sort to the key of each of its clauses,
// in the order written, with a search's URL sort after its body's.
func TestSortFields(t *testing.T) {
	for _, tc := range []struct {
		method, url, body string
		want              [][]string
	}{
		{method: "POST", url: "/users/_search", body: `{"sort":["_score","email"]}`, want: [][]string{{"_score", "email"}}},
		{method: "POST", url: "/users/_search", body: `{"sort":"email"}`, want: [][]string{{"email"}}},
		{method: "POST", url: "/users/_search", body: `{"sort":{"age":"asc","email":{"order":"desc"},"_script":{}}}`, want: [][]string{{"age", "email", "_script"}}},
		{method: "POST", url: "/users/_search", body: `{"sort":[{"name":"asc","email":"asc"},"_doc"]}`, want: [][]string{{"name", "email", "_doc"}}},
		{method: "GET", url: "/users/_search?sort=email:asc,age&sort=name:desc", want: [][]string{{"name"}}},
		{method: "POST", url: "/users/_search?sort=a:b:asc", body: `{"sort":["email"]}`, want: [][]string{{"email", "a:b"}}},
		{method: "GET", url: "/users/_search?q=%zz&sort=email", want: [][]string{{"email"}}},
		{method: "POST", url: "/users/_search", body: `{}`, want: [][]string{nil}},
		{method: "POST", url: "/users/_msearch", body: "{}\n{\"sort\":[\"name\"]}\n{}\n{}\n{}\n{\"sort\":[\"_score\",\"email\"]}\n", want: [][]string{{"name"}, nil, {"_score", "email"}}},
	} {
		got := analysis.AnalyzeRequest(tc.method, tc.url, tc.body).SortFields
		if !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Errorf("%s %s %s: SortFields = %q, want %q", tc.method, tc.url, tc.body, got, tc.want)
		}
	}
}

func TestExpandsHidden(t *testing.T) {
	for _, tc := range []struct {
		method, url, body string
		want              bool
	}{
		{method: "GET", url: "/logs-*/_search"},
		{method: "GET", url: "/logs-*/_search?expand_wildcards=open"},
		{method: "GET", url: "/logs-*/_search?expand_wildcards=open,hidden", want: true},
		{method: "GET", url: "/logs-*/_search?expand_wildcards=all", want: true},
		{method: "GET", url: "/logs-*/_search?q=%zz&expand_wildcards=open", want: true},
		{method: "POST", url: "/_msearch", body: "{\"index\":\"logs-*\",\"expand_wildcards\":\"open\"}\n{}", want: true},
		{method: "PUT", url: "/logs/_settings?expand_wildcards=all", want: true},
	} {
		if got := analysis.AnalyzeRequest(tc.method, tc.url, tc.body).ExpandsHidden; got != tc.want {
			t.Errorf("%s %s: ExpandsHidden = %v, want %v", tc.method, tc.url, got, tc.want)
		}
	}
}
