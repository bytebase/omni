// Package analysis classifies Elasticsearch REST API requests for masking
// and extracts field references from request bodies.
package analysis

import (
	"slices"
	"strings"
)

// MaskableAPI classifies an Elasticsearch endpoint for data-masking purposes.
type MaskableAPI int

const (
	// APIUnsupported means the request cannot return user data (e.g. PUT, DELETE).
	APIUnsupported MaskableAPI = iota
	// APIMaskSearch means the request is a search that may return masked fields.
	APIMaskSearch
	// APIMaskGetDoc means the request fetches a single document via _doc.
	APIMaskGetDoc
	// APIMaskGetSource means the request fetches document source via _source.
	APIMaskGetSource
	// APIMaskMGet means the request uses the multi-get API (_mget).
	APIMaskMGet
	// APIMaskExplain means the request uses the explain API (_explain).
	APIMaskExplain
	// APIBlocked means the endpoint cannot be safely masked (scroll, SQL, etc.).
	APIBlocked
	// APIMaskWrite means the request writes documents and may answer with
	// them: an update's get, and each bulk item's get, holds the document's
	// _source when the request asks for it.
	APIMaskWrite
)

// BlockedFeature identifies a request body feature that prevents safe masking.
type BlockedFeature int

const (
	BlockedFeatureAggs            BlockedFeature = iota // "aggs" / "aggregations"
	BlockedFeatureSuggest                               // "suggest"
	BlockedFeatureScriptFields                          // "script_fields"
	BlockedFeatureRuntimeMappings                       // "runtime_mappings"
	BlockedFeatureStoredFields                          // "stored_fields"
	BlockedFeatureDocvalueFields                        // "docvalue_fields"
	BlockedFeatureQueryString                           // the q parameter or a query_string query
	BlockedFeatureUnreadQuery                           // a query whose fields cannot be read
	BlockedFeatureInnerHitsSort                         // an inner_hits that sets its own sort
)

// BlockedFeatureNames maps BlockedFeature values to human-readable names.
var BlockedFeatureNames = map[BlockedFeature]string{
	BlockedFeatureAggs:            "aggregations",
	BlockedFeatureSuggest:         "suggest",
	BlockedFeatureScriptFields:    "script_fields",
	BlockedFeatureRuntimeMappings: "runtime_mappings",
	BlockedFeatureStoredFields:    "stored_fields",
	BlockedFeatureDocvalueFields:  "docvalue_fields",
	BlockedFeatureQueryString:     "query strings (the q parameter or query_string)",
	BlockedFeatureUnreadQuery:     "queries whose fields cannot be read (script, wrapper, retriever, a full-text query over every field or by wildcard, or a clause the masking check does not know)",
	BlockedFeatureInnerHitsSort:   "inner_hits sorts",
}

// RequestAnalysis is the result of analysing a single Elasticsearch request.
type RequestAnalysis struct {
	// API is the classified endpoint type.
	API MaskableAPI
	// Index is the target index name extracted from the URL (may be empty).
	Index string
	// Targets is the index expressions the request reads, each the names
	// one search or document resolves, as written: the path's
	// comma-separated target, URL-decoded; a multi-get doc's _index; a
	// multi-search header's index. An empty expression reads every index.
	// A write (APIMaskWrite) has none, which ExpandIndices and resolveTables
	// read as every index: it may create the index it names, and each
	// document it answers with names its own _index.
	// ExpandIndices resolves them against the indices a sync stores.
	Targets [][]string
	// BlockedFeatures lists body features that prevent safe masking.
	BlockedFeatures []BlockedFeature
	// SourceDisabled is true when "_source": false was set in the body.
	SourceDisabled bool
	// SourceFields lists fields from the _source include list: the body's
	// _source (a field, a list, or includes) and the URL's _source or
	// _source_includes.
	SourceFields []string
	// SourceExcludes lists fields from the _source exclude list: the body's
	// _source excludes and the URL's _source_excludes.
	SourceExcludes []string
	// RequestedFields lists the field names and patterns of the top-level
	// "fields" array.
	RequestedFields []string
	// HighlightFields lists field names from highlight.fields.
	HighlightFields []string
	// SortFields holds, for each search the request runs (one, or one per
	// multi-search search, in order), the key of each of its sort clauses in
	// order: a field name, or a key such as _score or _script that sorts by
	// no field. A hit's sort holds one value per clause.
	SortFields [][]string
	// HasInnerHits is true when any nested inner_hits key was found.
	HasInnerHits bool
	// PredicateFields lists field names referenced in the query predicate.
	PredicateFields []string
	// Searches holds, for each search the request runs (as SortFields), the
	// fields its own query and fields parameter name, which PredicateFields
	// and RequestedFields merge.
	Searches []SearchFields
	// ExpandsHidden is true when the request lets its wildcards reach hidden
	// indices, a data stream's backing indices among them. It is set for
	// every API.
	ExpandsHidden bool
}

// SearchFields is the fields one search names: those its query tests and
// the names and patterns of its fields parameter.
type SearchFields struct {
	PredicateFields []string
	RequestedFields []string
}

// blockedEndpoints lists URL patterns that must be rejected when masking is
// active.  These overlap with read patterns but cannot be safely masked.
// Includes both Elasticsearch and OpenSearch equivalents.
var blockedEndpoints = []string{
	// Elasticsearch endpoints.
	"_async_search",
	"_search/scroll",
	"_search_template",
	"_search/template",
	"_msearch/template",
	"_sql",
	"_eql/search",
	"_esql/query",
	"_terms_enum",
	"_termvectors",
	"_mtermvectors",
	"_knn_search",
	// OpenSearch equivalents (plugin-based paths).
	"_plugins/_asynchronous_search",
	"_plugins/_sql",
	"_plugins/_ppl",
}

// ClassifyMaskableAPI determines the MaskableAPI type and target index for an
// Elasticsearch request.
func ClassifyMaskableAPI(method, url string) (MaskableAPI, string) {
	method = strings.ToUpper(method)

	// Strip query parameters.
	path := url
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}

	// Strip leading slash.
	path = strings.TrimPrefix(path, "/")

	// Only GET and POST, and a bulk request's PUT, can return user data.
	switch method {
	case "GET":
		if blocked, index := isBlockedEndpoint(path); blocked {
			return APIBlocked, index
		}
		return classifyGetForMasking(path)
	case "POST":
		if blocked, index := isBlockedEndpoint(path); blocked {
			return APIBlocked, index
		}
		return classifyPostForMasking(path)
	case "PUT":
		if slices.Contains(strings.Split(path, "/"), "_bulk") {
			return APIMaskWrite, extractIndex(path)
		}
		return APIUnsupported, ""
	default:
		// HEAD, DELETE and PATCH do not return user data.
		return APIUnsupported, ""
	}
}

// blockedSegments lists endpoints, each the path's first segment or the one
// after the target index, that masking cannot cover; a graph exploration
// answers with the terms it finds.
var blockedSegments = map[string]bool{
	"_rank_eval": true, "_rollup_search": true, "_graph": true,
}

// isBlockedEndpoint checks whether the path matches a blocked endpoint pattern.
// Returns true and the extracted index if blocked.
func isBlockedEndpoint(path string) (bool, string) {
	segments := strings.Split(path, "/")
	switch segments[0] {
	case "_query":
		// ES|QL.
		return true, ""
	case "_transform", "_ml":
		// A preview answers with the documents or aggregations it would build.
		if slices.Contains(segments, "_preview") {
			return true, ""
		}
	}
	if slices.ContainsFunc(segments[:min(2, len(segments))], func(s string) bool { return blockedSegments[s] }) {
		return true, extractIndex(path)
	}
	for _, pattern := range blockedEndpoints {
		if strings.Contains(path, pattern) {
			return true, extractIndex(path)
		}
	}
	return false, ""
}

// classifyGetForMasking classifies a GET request path for masking.
func classifyGetForMasking(path string) (MaskableAPI, string) {
	for part := range strings.SplitSeq(path, "/") {
		switch part {
		// A count's number and a validation's rewritten query answer by the
		// fields a search's query reads, so they take a search's checks.
		case "_search", "_msearch", "_count", "_validate":
			return APIMaskSearch, extractIndex(path)
		case "_doc":
			return APIMaskGetDoc, extractIndex(path)
		case "_source":
			return APIMaskGetSource, extractIndex(path)
		case "_mget":
			return APIMaskMGet, extractIndex(path)
		case "_explain":
			return APIMaskExplain, extractIndex(path)
		}
	}
	return APIUnsupported, ""
}

// classifyPostForMasking classifies a POST request path for masking.
func classifyPostForMasking(path string) (MaskableAPI, string) {
	for part := range strings.SplitSeq(path, "/") {
		switch part {
		case "_search", "_msearch", "_count", "_validate":
			return APIMaskSearch, extractIndex(path)
		case "_update", "_bulk":
			return APIMaskWrite, extractIndex(path)
		case "_mget":
			return APIMaskMGet, extractIndex(path)
		case "_explain":
			return APIMaskExplain, extractIndex(path)
		}
	}
	return APIUnsupported, ""
}

// extractIndex returns the first path segment if it does not start with "_".
// This extracts the index name from ES URL paths like "<index>/_search".
func extractIndex(path string) string {
	if path == "" {
		return ""
	}
	parts := strings.SplitN(path, "/", 2)
	if len(parts) == 0 {
		return ""
	}
	first := parts[0]
	if strings.HasPrefix(first, "_") {
		return ""
	}
	return first
}

// isMultiSearch reports whether a search's path is the multi-search endpoint:
// one of its segments is _msearch, not a name that holds it.
func isMultiSearch(urlPath string) bool {
	return slices.Contains(strings.Split(strings.Trim(urlPath, "/"), "/"), "_msearch")
}

// AnalyzeRequest combines URL classification with body analysis for an ES
// request.  Body analysis is only performed for search and explain APIs.
func AnalyzeRequest(method, url, body string) *RequestAnalysis {
	api, index := ClassifyMaskableAPI(method, url)
	result := &RequestAnalysis{
		API:           api,
		Index:         index,
		ExpandsHidden: expandsHidden(url, body),
	}
	if api == APIUnsupported {
		return result
	}
	urlPath, query, _ := strings.Cut(url, "?")
	result.Targets = requestTargets(api, strings.TrimPrefix(urlPath, "/"), body)

	// Only analyze the body for APIs that accept a query body.
	switch api {
	case APIMaskSearch, APIMaskExplain:
		var bodyResult *RequestAnalysis
		if api == APIMaskSearch && isMultiSearch(urlPath) {
			bodyResult = analyzeMultiSearchBody(body)
		} else {
			bodyResult = analyzeRequestBody(body)
		}
		result.BlockedFeatures = bodyResult.BlockedFeatures
		result.SourceFields = bodyResult.SourceFields
		result.SourceExcludes = bodyResult.SourceExcludes
		result.SourceDisabled = bodyResult.SourceDisabled
		result.RequestedFields = bodyResult.RequestedFields
		result.HighlightFields = bodyResult.HighlightFields
		result.SortFields = bodyResult.SortFields
		if api == APIMaskSearch && !isMultiSearch(urlPath) {
			result.SortFields[0] = append(result.SortFields[0], urlSortKeys(query)...)
		}
		result.HasInnerHits = bodyResult.HasInnerHits
		result.PredicateFields = bodyResult.PredicateFields
		result.Searches = bodyResult.Searches
		if hasParam(query, "q") {
			result.BlockedFeatures = appendNew(result.BlockedFeatures, BlockedFeatureQueryString)
		}
	default:
		// No body analysis for other API types.
	}
	sourceParams(query, result)

	return result
}
