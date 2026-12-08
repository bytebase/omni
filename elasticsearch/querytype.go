package elasticsearch

import (
	"net/url"
	"strings"

	"github.com/bytebase/omni/analysis"
)

// QueryType classifies an Elasticsearch REST request for cost and routing decisions.
type QueryType = analysis.QueryType

const (
	QueryTypeUnknown          = analysis.QueryTypeUnknown
	QueryTypeSelect           = analysis.Select           // Read-only data query
	QueryTypeExplain          = analysis.Explain          // Query explanation
	QueryTypeSelectInfoSchema = analysis.SelectInfoSchema // Read-only cluster/node metadata
	QueryTypeDDL              = analysis.DDL              // Index/alias/mapping management
	QueryTypeDML              = analysis.DML              // Document write (index, update, delete)
)

// route is a request path split into the API it calls. An index name cannot
// start with '_', so the first segment that does names the API, and an index,
// document ID or other parameter after it cannot pose as one.
type route struct {
	// api is the first API segment, such as "_search" or "_cluster"; "" for
	// the root path or an index itself.
	api string
	// rest is every segment after api, lowercased.
	rest []string
	// undecodable is a path whose percent-encoding does not decode.
	undecodable bool
}

func parseRoute(rawURL string) route {
	path, _, _ := strings.Cut(rawURL, "?")
	var segments []string
	for _, segment := range strings.Split(path, "/") {
		if segment == "" {
			continue
		}
		// Elasticsearch decodes each segment before it routes the request.
		decoded, err := url.PathUnescape(segment)
		if err != nil {
			return route{undecodable: true}
		}
		segments = append(segments, strings.ToLower(decoded))
	}
	// _all names every index, not an API.
	if len(segments) > 0 && (!strings.HasPrefix(segments[0], "_") || segments[0] == "_all") {
		segments = segments[1:]
	}
	if len(segments) == 0 {
		return route{}
	}
	return route{api: segments[0], rest: segments[1:]}
}

func (r route) restHas(segments ...string) bool {
	for _, segment := range r.rest {
		for _, s := range segments {
			if segment == s {
				return true
			}
		}
	}
	return false
}

// documentAPIs write documents.
var documentAPIs = map[string]bool{
	"_doc":             true,
	"_create":          true,
	"_update":          true,
	"_bulk":            true,
	"_delete_by_query": true,
	"_update_by_query": true,
	"_reindex":         true,
}

// searchAPIs read documents, whether the request is a GET or a POST carrying
// the query in its body.
var searchAPIs = map[string]bool{
	"_async_search":  true,
	"_count":         true,
	"_eql":           true,
	"_explain":       true,
	"_field_caps":    true,
	"_graph":         true,
	"_knn_search":    true,
	"_mget":          true,
	"_msearch":       true,
	"_mtermvectors":  true,
	"_mvt":           true,
	"_query":         true, // ES|QL, which has no command that writes
	"_rank_eval":     true,
	"_render":        true,
	"_rollup_search": true,
	"_search":        true,
	"_search_shards": true,
	"_sql":           true,
	"_terms_enum":    true,
	"_termvectors":   true,
	"_validate":      true,
}

// metadataAPIs read cluster, index or feature configuration and state when
// called with GET or HEAD, except for the data actions dataActions names.
var metadataAPIs = map[string]bool{
	"_alias":                true,
	"_aliases":              true,
	"_application":          true,
	"_autoscaling":          true,
	"_capabilities":         true,
	"_cat":                  true,
	"_ccr":                  true,
	"_cluster":              true,
	"_component_template":   true,
	"_connector":            true,
	"_dangling":             true,
	"_data_stream":          true,
	"_enrich":               true,
	"_features":             true,
	"_field_usage_stats":    true,
	"_health_report":        true,
	"_ilm":                  true,
	"_index_template":       true,
	"_inference":            true,
	"_info":                 true,
	"_ingest":               true,
	"_internal":             true,
	"_license":              true,
	"_lifecycle":            true,
	"_logstash":             true,
	"_mapping":              true,
	"_migration":            true,
	"_ml":                   true,
	"_nodes":                true,
	"_profiling":            true,
	"_query_rules":          true,
	"_recovery":             true,
	"_remote":               true,
	"_resolve":              true,
	"_rollup":               true,
	"_script_context":       true,
	"_script_language":      true,
	"_scripts":              true,
	"_searchable_snapshots": true,
	"_security":             true,
	"_segments":             true,
	"_settings":             true,
	"_shard_stores":         true,
	"_slm":                  true,
	"_snapshot":             true,
	"_ssl":                  true,
	"_stats":                true,
	"_streams":              true,
	"_synonyms":             true,
	"_tasks":                true,
	"_template":             true,
	"_transform":            true,
	"_watcher":              true,
	"_xpack":                true,
}

// dataActions are the segments that, under a metadata API, read documents or
// secrets rather than metadata: machine learning results, previews of a
// datafeed or transform, a search application's search, an ingest
// simulation, and a connector secret.
var dataActions = []string{"results", "_preview", "_explain", "_search", "_simulate", "_secret"}

// ClassifyRequest determines the QueryType for an Elasticsearch REST API request.
func ClassifyRequest(method, url string) QueryType {
	r := parseRoute(url)
	if r.undecodable {
		return QueryTypeDDL
	}
	switch strings.ToUpper(method) {
	case "GET", "HEAD":
		// Elasticsearch answers a HEAD with the GET handler when the path has
		// no HEAD handler of its own.
		return classifyGetRequest(r)
	case "POST":
		return classifyPostRequest(r)
	case "PUT":
		if r.api == "_doc" || r.api == "_create" || r.api == "_bulk" {
			return QueryTypeDML
		}
		return QueryTypeDDL
	case "DELETE":
		if r.api == "_doc" {
			return QueryTypeDML
		}
		return QueryTypeDDL
	default:
		// PATCH, the one other Console method, routes to no endpoint.
		return QueryTypeDML
	}
}

// getReadAPIs read documents or text, besides searchAPIs, when called with GET.
var getReadAPIs = map[string]bool{
	"_analyze":        true,
	"_doc":            true,
	"_fleet":          true,
	"_source":         true,
	"_text_structure": true,
}

func classifyGetRequest(r route) QueryType {
	switch {
	case getHasSideEffect(r):
		return classifyPostRequest(r)
	case r.api == "":
		// GET / is the cluster's info, and GET /{index} an index's definition.
		return QueryTypeSelectInfoSchema
	case metadataAPIs[r.api]:
		if r.restHas(dataActions...) {
			return QueryTypeSelect
		}
		return QueryTypeSelectInfoSchema
	case searchAPIs[r.api] || getReadAPIs[r.api]:
		return QueryTypeSelect
	}
	// An API not known to answer a GET is typed as a POST to it would be.
	return classifyPostRequest(r)
}

// getHasSideEffect reports the endpoints under a metadata API that
// Elasticsearch runs for a GET and that change something: a Painless script
// and an enrollment, which creates credentials. A flush, a refresh and an
// analyzer reload answer a GET too, and fall to the POST type as an API not
// listed as a read.
func getHasSideEffect(r route) bool {
	switch r.api {
	case "_scripts":
		return r.restHas("_execute")
	case "_security":
		return len(r.rest) > 0 && r.rest[0] == "enroll"
	}
	return false
}

func classifyPostRequest(r route) QueryType {
	switch {
	case documentAPIs[r.api]:
		return QueryTypeDML
	case (r.api == "_sql" && r.restHas("close")) || (r.api == "_query" && r.restHas("stop")):
		// Closing an SQL cursor or stopping an async ES|QL query ends work
		// that may be another session's.
		return QueryTypeDML
	case searchAPIs[r.api]:
		return QueryTypeSelect
	case r.api == "_fleet" && r.restHas("_fleet_search", "_fleet_msearch"):
		return QueryTypeSelect
	case r.api == "_application" && r.restHas("_search"):
		return QueryTypeSelect
	case r.api == "_ml" && r.restHas("_explain"):
		return QueryTypeSelect
	case r.api == "_cluster" && len(r.rest) == 2 && r.rest[0] == "allocation" && r.rest[1] == "explain":
		return QueryTypeSelectInfoSchema
	}
	// Every other POST manages indices, the cluster or a feature, or is not
	// known to be read-only.
	return QueryTypeDDL
}
