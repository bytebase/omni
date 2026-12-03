package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/document"
	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/elasticsearch"
	"github.com/bytebase/omni/elasticsearch/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

// TestSyncMappings holds the fields of each table testdata/mapping.http creates
// to testdata/sync/mapping.json: every field of an index's mapping by its full
// path, with what it derives from (an alias's path, the fields that copy into
// it, the field a multi-field indexes, the sub-field a passthrough object's
// field is also reached by) and each runtime field as a virtual generation; a
// closed index's; and a data stream's, the union of its backing indices',
// where only the newer one maps user_alias.
func TestSyncMappings(t *testing.T) {
	d := openDriver(t)
	executeCorpus(t, d, mustRead(t, filepath.Join("testdata", "mapping.http")))

	got, err := d.SyncDatabase(context.Background())
	require.NoError(t, err)
	writeOrCompareGolden(t, filepath.Join("testdata", "sync", "mapping.json"), got)
}

// TestReadMappingOfAType reads an Elasticsearch 6.x mapping, which nests the
// fields under the index's one type.
func TestReadMappingOfAType(t *testing.T) {
	set := fieldSet{}
	readMapping(map[string]any{"_doc": map[string]any{"properties": map[string]any{
		"ssn":       map[string]any{"type": "keyword", "copy_to": "all_text"},
		"ssn_alias": map[string]any{"type": "alias", "path": "ssn"},
	}}}, set)
	var got []string
	for _, column := range set.columns() {
		got = append(got, fmt.Sprintf("%s:%s<%s", column.Name, column.Type, strings.Join(column.DerivedFrom, ",")))
	}
	require.Equal(t, []string{"all_text:<ssn", "ssn:keyword<", "ssn_alias:alias<ssn"}, got)
}

// TestGetFieldsBatchesIndices reads the mappings of many indices in requests
// whose routes stay within the bound, every index read once.
func TestGetFieldsBatchesIndices(t *testing.T) {
	var routes []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		routes = append(routes, r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		names, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		var entries []string
		for name := range strings.SplitSeq(names, ",") {
			entries = append(entries, fmt.Sprintf(`%q:{"mappings":{"properties":{"f":{"type":"keyword"}}}}`, name))
		}
		_, _ = w.Write([]byte("{" + strings.Join(entries, ",") + "}"))
	}))
	defer srv.Close()
	d, err := Open(context.Background(), driver.Config{Host: srv.URL})
	require.NoError(t, err)
	defer func() { _ = d.Close() }()

	var tables []*metadatapb.TableMetadata
	for i := range 300 {
		tables = append(tables, &metadatapb.TableMetadata{Name: fmt.Sprintf("index-with-a-long-name-%03d", i)})
	}
	require.NoError(t, d.getFields(context.Background(), tables, nil))
	require.Greater(t, len(routes), 1)
	for _, route := range routes {
		require.LessOrEqual(t, len(route), maxMappingRouteLength)
	}
	for _, table := range tables {
		require.Len(t, table.Columns, 1, table.Name)
	}
}

// TestMaskingOfDerivedFields runs, on testdata/mapping.http, requests that
// read people's ssn and the logs' user through fields the mapping derives from
// them, and holds that, with ssn, kids.kssn, attributes.pssn and user tagged,
// masking refuses each before it runs or masks every value it returns. Each
// request first runs unmasked, to show the value is there to mask.
func TestMaskingOfDerivedFields(t *testing.T) {
	d := openDriver(t)
	executeCorpus(t, d, mustRead(t, filepath.Join("testdata", "mapping.http")))
	synced, err := d.SyncDatabase(context.Background())
	require.NoError(t, err)
	tagged := &document.Schema{Tag: "secret"}
	masking := analysis.NewMasking(&document.Database{Metadata: synced, Tables: []document.Table{
		{Name: "people", Schema: &document.Schema{Properties: map[string]*document.Schema{
			"ssn":        tagged,
			"kids":       {Properties: map[string]*document.Schema{"kssn": tagged}},
			"attributes": {Properties: map[string]*document.Schema{"pssn": tagged}},
		}}},
		{Name: "logs-omni-app", Schema: &document.Schema{Properties: map[string]*document.Schema{"user": tagged}}},
	}})
	mask := func(tag string, value any) (any, bool, error) {
		if tag != "secret" {
			return value, false, nil
		}
		return "***", true, nil
	}
	// Executing the mapping change only after the sync leaves ssn_alias2 out
	// of the synced mapping.
	executeCorpus(t, d, `PUT /people/_mapping
{"properties": {"ssn_alias2": {"type": "alias", "path": "ssn"}}}`)
	sess := openSession(t, d)

	tests := []struct {
		name      string
		statement string
		// refusal is what Check refuses the request by, "" when it runs.
		refusal string
		// unmaskable is set when MaskRow refuses the response.
		unmaskable bool
		// reveals is what the unmasked response holds that tells a tagged
		// value, "6789" when empty.
		reveals string
		// sourceOnly is set for a response whose _source holds none of the
		// fields the mapping derives.
		sourceOnly bool
	}{
		{name: "fields an alias, a multi-field, a copy_to target and a passthrough name return", statement: `GET /people/_search
{"_source": false, "fields": ["ssn_alias", "ssn.raw", "all_text", "all_text.kw", "pssn", "kids.kssn"]}`},
		{name: "an alias's sort values", statement: `GET /people/_search
{"_source": false, "sort": ["ssn_alias"]}`},
		{name: "highlights of a copy_to target and a multi-field", statement: `GET /people/_search
{"_source": false, "query": {"match": {"name": "Ann"}}, "highlight": {"require_field_match": false, "fields": {"all_text": {"number_of_fragments": 0}, "ssn.raw": {"number_of_fragments": 0}}}}`},
		{name: "a _source, which holds no derived field", statement: `GET /people/_search`, sourceOnly: true},
		{name: "a data stream's alias", statement: `GET /logs-omni-app/_search
{"_source": false, "fields": ["user_alias"]}`},
		{name: "a predicate on an alias", statement: `GET /people/_search
{"query": {"term": {"ssn_alias": "Ann 123-45-6789"}}}`, refusal: "tag"},
		{name: "a predicate on a copy_to target", statement: `GET /people/_count
{"query": {"match": {"all_text": "123-45-6789"}}}`, refusal: "tag", reveals: "count=1"},
		{name: "a runtime field requested", statement: `GET /people/_search
{"_source": false, "fields": ["ssn_rt"]}`, refusal: "runtime", unmaskable: true},
		{name: "a runtime field sorted", statement: `GET /people/_search
{"_source": false, "sort": ["ssn_rt"]}`, refusal: "runtime", unmaskable: true},
		{name: "every field requested", statement: `GET /people/_search
{"_source": false, "fields": ["*"]}`, refusal: "runtime", unmaskable: true},
		{name: "an alias added since the sync", statement: `GET /people/_search
{"_source": false, "fields": ["ssn_alias2"]}`, refusal: "unsynced", unmaskable: true},
		{name: "a pattern that reaches an alias added since the sync", statement: `GET /people/_search
{"_source": false, "fields": ["ssn_alias*"]}`, unmaskable: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			span, err := elasticsearch.GetQuerySpan(tc.statement)
			require.NoError(t, err)
			refusal := masking.Check(span.ElasticsearchAnalysis)
			switch tc.refusal {
			case "":
				require.Nil(t, refusal)
			case "tag":
				require.NotNil(t, refusal)
				require.Equal(t, "secret", refusal.Tag)
			case "runtime":
				require.NotNil(t, refusal)
				require.NotEmpty(t, refusal.RuntimeField)
			case "unsynced":
				require.NotNil(t, refusal)
				require.Equal(t, "ssn_alias2", refusal.UnsyncedField)
			}

			results, err := sess.Query(context.Background(), tc.statement, driver.QueryOptions{})
			require.NoError(t, err)
			require.Len(t, results, 1)
			require.NoError(t, results[0].Err)
			var columns []string
			for _, column := range results[0].Columns {
				columns = append(columns, column.Name)
			}
			require.Len(t, results[0].Rows, 1)
			values := make([]string, len(columns))
			for i, value := range results[0].Rows[0] {
				values[i] = value.String
			}
			var lines []string
			for i, column := range columns {
				lines = append(lines, column+"="+values[i])
			}
			raw := strings.Join(lines, "\n")
			reveals := tc.reveals
			if reveals == "" {
				reveals = "6789"
			}
			require.Contains(t, raw, reveals, "the response tells a tagged value")
			if tc.refusal != "" && !tc.unmaskable {
				return
			}

			err = masking.MaskRow(span.ElasticsearchAnalysis, columns, values, mask)
			if tc.unmaskable {
				require.True(t, errors.Is(err, analysis.ErrUnmaskable), "MaskRow error = %v", err)
				return
			}
			require.NoError(t, err)
			masked := strings.Join(values, "\n")
			require.NotContains(t, masked, "6789")
			require.Contains(t, masked, "***")
			if tc.sourceOnly {
				var hits struct {
					Hits []struct {
						Source map[string]any `json:"_source"`
					} `json:"hits"`
				}
				require.NoError(t, json.Unmarshal([]byte(values[slices.Index(columns, "hits")]), &hits))
				require.Len(t, hits.Hits, 1)
				require.ElementsMatch(t, []string{"attributes", "attrs", "kids", "loc", "name", "ssn"}, slices.Collect(maps.Keys(hits.Hits[0].Source)))
			}
		})
	}
}
