package analysis_test

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/elasticsearch/analysis"
	"github.com/bytebase/omni/metadata"
)

func TestRequestTargets(t *testing.T) {
	for _, tc := range []struct {
		method, url, body string
		want              [][]string
	}{
		{"GET", "/users/_search", "", [][]string{{"users"}}},
		{"GET", "/_search", "", [][]string{nil}},
		{"GET", "/users,orders/_search", "", [][]string{{"users", "orders"}}},
		{"GET", "/users%2Corders/_search", "", [][]string{{"users", "orders"}}},
		{"GET", "/user*,-users_archive/_search", "", [][]string{{"user*", "-users_archive"}}},
		{"GET", "/users/_doc/1", "", [][]string{{"users"}}},
		{"POST", "/_mget", `{"docs":[{"_index":"users","_id":"1"},{"_index":"orders","_id":"2"}]}`, [][]string{{"users"}, {"orders"}}},
		{"POST", "/u/_mget", `{"docs":[{"_id":"1"},{"_index":"orders","_id":"2"}]}`, [][]string{{"u"}, {"orders"}}},
		{"POST", "/_msearch", "{\"index\":\"users\"}\n{}\n{\"index\":[\"a\",\"b\"]}\n{}\n{}\n{}\n", [][]string{{"users"}, {"a", "b"}, nil}},
		{"POST", "/x/_msearch", "{}\n{}\n{\"index\":\"y,z\"}\n{}\n", [][]string{{"x"}, {"y", "z"}}},
		{"POST", "/x/_msearch", "{\"indices\":\"orders\"}\n{}\n", [][]string{{"orders"}}},
		{"POST", "/x/_msearch", "{\n  \"index\": \"orders\"\n}\n{\n  \"query\": {\"match_all\": {}}\n}\n{}\n{}\n", [][]string{{"orders"}, {"x"}}},
		{"PUT", "/users/_doc/1", `{}`, nil},
	} {
		got := analysis.AnalyzeRequest(tc.method, tc.url, tc.body).Targets
		if !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Errorf("%s %s: Targets = %q, want %q", tc.method, tc.url, got, tc.want)
		}
	}
}

func TestExpandIndices(t *testing.T) {
	known := []string{".customers", "logs[eu]-1", "logsp-1", "orders", "users", "users_archive"}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Synonyms: []*metadata.SynonymMetadata{
			{Name: "everyone", TargetName: "users"},
			{Name: "everyone", TargetName: "users_archive"},
			{Name: "people", TargetName: "users"},
		},
	}}}
	for _, name := range known {
		meta.Schemas[0].Tables = append(meta.Schemas[0].Tables, &metadata.TableMetadata{Name: name})
	}
	for _, tc := range []struct {
		targets [][]string
		want    []string
	}{
		{nil, known},
		{[][]string{{"_all"}}, known},
		{[][]string{{"*"}}, known},
		{[][]string{{".*"}}, []string{".customers"}},
		{[][]string{{"user*"}}, []string{"users", "users_archive"}},
		{[][]string{{"user*", "-users_archive"}}, []string{"users"}},
		{[][]string{{"*", "-user*", "-logs*", "-.*"}}, []string{"orders"}},
		{[][]string{{"nothing*"}}, nil},
		{[][]string{{"logs[eu]*"}}, []string{"logs[eu]-1"}},
		{[][]string{{"u*s"}}, []string{"users"}},
		// An alias reads its indices, by name or by a wildcard.
		{[][]string{{"people", "orders"}}, []string{"orders", "users"}},
		{[][]string{{"everyone"}}, []string{"users", "users_archive"}},
		{[][]string{{"peo*"}}, []string{"users"}},
		{[][]string{{"*", "-people"}}, known},
		// A name the sync does not store is kept as written.
		{[][]string{{"events-app"}}, []string{"events-app"}},
		// Each expression expands on its own: one search's exclusion
		// leaves another's names alone.
		{[][]string{{"users"}, {"*", "-users"}}, known},
		{[][]string{{"orders"}, nil}, known},
	} {
		if got := analysis.ExpandIndices(tc.targets, meta); !slices.Equal(got, tc.want) {
			t.Errorf("ExpandIndices(%q) = %q, want %q", tc.targets, got, tc.want)
		}
	}
}

func TestSourceFiltering(t *testing.T) {
	for _, tc := range []struct {
		url, body          string
		includes, excludes []string
		disabled           bool
	}{
		{"/u/_search", `{"_source":"name"}`, []string{"name"}, nil, false},
		{"/u/_search", `{"_source":{"includes":"a","excludes":["b"]}}`, []string{"a"}, []string{"b"}, false},
		{"/u/_search", `{"_source":{"include":["a"],"exclude":"b"}}`, []string{"a"}, []string{"b"}, false},
		{"/u/_search?_source=false", `{}`, nil, nil, true},
		{"/u/_search?_source=a,b", `{}`, []string{"a", "b"}, nil, false},
		{"/u/_search?_source_excludes=b", `{"_source":["a","b"]}`, nil, []string{"b"}, false},
		{"/u/_search?_source=true", `{"_source":false}`, nil, nil, false},
		{"/u/_doc/1?_source_includes=a", "", []string{"a"}, nil, false},
		{"/u/_source/1?_source_excludes=a", "", nil, []string{"a"}, false},
		{"/u/_search", `{"_source":{"excludes":["ssn"],"exclude":["email"]}}`, nil, []string{"email"}, false},
		{"/u/_search?_source_excludes=ssn&_source_excludes=email", `{}`, nil, []string{"email"}, false},
		{"/u/_search?_source=a&_source=false", `{}`, nil, nil, true},
		{"/u/_search", `{"_source":{"include":"a","includes":["b","c"]}}`, []string{"b", "c"}, nil, false},
	} {
		method := "POST"
		if tc.body == "" {
			method = "GET"
		}
		a := analysis.AnalyzeRequest(method, tc.url, tc.body)
		if !slices.Equal(a.SourceFields, tc.includes) || !slices.Equal(a.SourceExcludes, tc.excludes) || a.SourceDisabled != tc.disabled {
			t.Errorf("%s %s: includes %q excludes %q disabled %v, want %q %q %v", tc.url, tc.body, a.SourceFields, a.SourceExcludes, a.SourceDisabled, tc.includes, tc.excludes, tc.disabled)
		}
	}
}

func TestResolveTables(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{Name: "logs-app"}, {Name: "orders"}, {Name: "users"}},
		Synonyms: []*metadata.SynonymMetadata{
			{Name: "everything", TargetName: "orders"},
			{Name: "everything", TargetName: "users"},
			{Name: "people", TargetName: "users"},
		},
	}}}
	for _, tc := range []struct {
		method, url, body  string
		tables, unresolved []string
	}{
		{"GET", "/users/_search", "", []string{"users"}, nil},
		{"GET", "/user*/_search", "", []string{"users"}, nil},
		{"GET", "/people/_search", "", []string{"users"}, nil},
		{"GET", "/everything/_search", "", []string{"orders", "users"}, nil},
		{"GET", "/orders,people/_search", "", []string{"orders", "users"}, nil},
		{"GET", "/orders%2Cusers/_search", "", []string{"orders", "users"}, nil},
		{"GET", "/_all/_search", "", []string{"logs-app", "orders", "users"}, nil},
		{"GET", "/*/_search", "", []string{"logs-app", "orders", "users"}, nil},
		{"GET", "/_search", "", []string{"logs-app", "orders", "users"}, nil},
		{"GET", "/logs-app/_search", "", []string{"logs-app"}, nil},
		{"GET", "/.ds-logs-app-2026.11.26-000001/_search", "", []string{"logs-app"}, nil},
		{"GET", "/.ds-logs-app-000001/_doc/1", "", []string{"logs-app"}, nil},
		{"GET", "/.fs-logs-app-2026.11.26-000002/_search", "", []string{"logs-app"}, nil},
		{"GET", "/.ds-logs-app/_search", "", nil, []string{".ds-logs-app"}},
		{"GET", "/.ds-logs-app-x1/_search", "", nil, []string{".ds-logs-app-x1"}},
		{"GET", "/.ds-other-2026.11.26-000001/_search", "", nil, []string{".ds-other-2026.11.26-000001"}},
		{"GET", "/newindex/_search", "", nil, []string{"newindex"}},
		{"GET", "/remote:users/_search", "", nil, []string{"remote:users"}},
		{"GET", "/.ds-*/_search", "", nil, []string{".ds-*"}},
		{"GET", "/orders*/_search?expand_wildcards=all", "", []string{"orders"}, []string{"orders*"}},
		{"GET", "/_search?expand_wildcards=open,hidden", "", []string{"logs-app", "orders", "users"}, []string{"_all"}},
		{"GET", "/orders/_mget", `{"docs":[{"_id":"1"},{"_index":"people","_id":"2"}]}`, []string{"orders", "users"}, nil},
		{"GET", "/_msearch", "{\"index\":\"orders\"}\n{}\n{\"index\":\"people\"}\n{}", []string{"orders", "users"}, nil},
		{"GET", "/orders/_msearch", "{\"index\":\"orders\",\"expand_wildcards\":\"all\"}\n{}\n{\"index\":\"o*\"}\n{}", []string{"orders"}, []string{"o*"}},
	} {
		request := analysis.AnalyzeRequest(tc.method, tc.url, tc.body)
		tables, unresolved := analysis.ResolveTables(request.Targets, request.ExpandsHidden, meta)
		if !slices.Equal(tables, tc.tables) || !slices.Equal(unresolved, tc.unresolved) {
			t.Errorf("%s %s: ResolveTables = %q, %q, want %q, %q", tc.method, tc.url, tables, unresolved, tc.tables, tc.unresolved)
		}
	}
}

func TestIndexTable(t *testing.T) {
	known := func(name string) bool { return name == "logs" || name == "app-2026.11.26" }
	for _, tc := range []struct {
		index, want string
		ok          bool
	}{
		{"logs", "logs", true},
		{".ds-logs-2026.11.26-000001", "logs", true},
		{".fs-logs-2026.11.26-000002", "logs", true},
		{".ds-logs-000001", "logs", true},
		// A pre-7.11 backing index of a stream whose name ends in a date.
		{".ds-app-2026.11.26-000003", "app-2026.11.26", true},
		{".ds-logs", "", false},
		{".ds-logs-", "", false},
		{".ds-logs-1a", "", false},
		{".ds-metrics-2026.11.26-000001", "", false},
		{"ds-logs-000001", "", false},
	} {
		got, ok := analysis.IndexTable(tc.index, known)
		if got != tc.want || ok != tc.ok {
			t.Errorf("IndexTable(%q) = %q, %v, want %q, %v", tc.index, got, ok, tc.want, tc.ok)
		}
	}
}
