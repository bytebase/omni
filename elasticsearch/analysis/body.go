package analysis

import (
	"bytes"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
)

// analyzeRequestBody parses the JSON body and extracts fields and blocked
// features.
func analyzeRequestBody(body string) *RequestAnalysis {
	result := &RequestAnalysis{SortFields: [][]string{sortKeys(body)}, Searches: []SearchFields{{}}}

	parsed := make(map[string]any)
	if json.Unmarshal([]byte(body), &parsed) != nil {
		return result
	}

	predicates := extractPredicates(parsed)
	result.BlockedFeatures = append(detectBlockedFeatures(parsed), predicates.blocked...)
	result.BlockedFeatures = appendNew(result.BlockedFeatures, innerHitsBlocked(parsed)...)
	extractSource(body, parsed, result)
	result.RequestedFields = requestedFields(parsed["fields"])
	result.HighlightFields = extractHighlightFields(parsed)
	result.HasInnerHits = containsKey(parsed, "inner_hits")
	result.PredicateFields = predicates.fields
	result.Searches[0] = SearchFields{PredicateFields: result.PredicateFields, RequestedFields: result.RequestedFields}

	return result
}

// analyzeMultiSearchBody analyzes each search of a multi-search body, whose
// JSON values alternate a header and a search, and merges them into one
// analysis: every search's blocked features and field references, each
// search's sort keys in order, and a _source filter that keeps each field
// some search keeps.
func analyzeMultiSearchBody(body string) *RequestAnalysis {
	result := &RequestAnalysis{}
	held, returned := 0, 0
	decoder := json.NewDecoder(strings.NewReader(body))
	for i := 0; ; i++ {
		var raw json.RawMessage
		if decoder.Decode(&raw) != nil {
			break
		}
		if i%2 == 0 {
			continue
		}
		held++
		search := analyzeRequestBody(string(raw))
		result.BlockedFeatures = appendNew(result.BlockedFeatures, search.BlockedFeatures...)
		result.RequestedFields = appendNew(result.RequestedFields, search.RequestedFields...)
		result.HighlightFields = appendNew(result.HighlightFields, search.HighlightFields...)
		result.SortFields = append(result.SortFields, search.SortFields...)
		result.Searches = append(result.Searches, search.Searches...)
		result.PredicateFields = appendNew(result.PredicateFields, search.PredicateFields...)
		result.HasInnerHits = result.HasInnerHits || search.HasInnerHits
		if search.SourceDisabled {
			continue
		}
		// An include list keeps a field when any search's does, and every
		// field when one search's is empty; an exclude pattern removes a
		// field only when every search excludes it.
		if len(search.SourceFields) == 0 {
			search.SourceFields = nil
		}
		if returned == 0 {
			result.SourceFields, result.SourceExcludes = search.SourceFields, search.SourceExcludes
		} else {
			if result.SourceFields == nil || search.SourceFields == nil {
				result.SourceFields = nil
			} else {
				result.SourceFields = appendNew(result.SourceFields, search.SourceFields...)
			}
			result.SourceExcludes = slices.DeleteFunc(result.SourceExcludes, func(p string) bool {
				return !slices.Contains(search.SourceExcludes, p)
			})
		}
		returned++
	}
	result.SourceDisabled = held > 0 && returned == 0
	return result
}

// appendNew appends each value the list does not hold yet.
func appendNew[T comparable](list []T, values ...T) []T {
	for _, v := range values {
		if !slices.Contains(list, v) {
			list = append(list, v)
		}
	}
	return list
}

// detectBlockedFeatures checks for top-level keys that indicate blocked
// features.
func detectBlockedFeatures(parsed map[string]any) []BlockedFeature {
	var blocked []BlockedFeature

	if _, ok := parsed["aggs"]; ok {
		blocked = append(blocked, BlockedFeatureAggs)
	} else if _, ok := parsed["aggregations"]; ok {
		blocked = append(blocked, BlockedFeatureAggs)
	}
	if _, ok := parsed["suggest"]; ok {
		blocked = append(blocked, BlockedFeatureSuggest)
	}
	if _, ok := parsed["script_fields"]; ok {
		blocked = append(blocked, BlockedFeatureScriptFields)
	}
	if _, ok := parsed["runtime_mappings"]; ok {
		blocked = append(blocked, BlockedFeatureRuntimeMappings)
	}
	if _, ok := parsed["stored_fields"]; ok {
		blocked = append(blocked, BlockedFeatureStoredFields)
	}
	if _, ok := parsed["docvalue_fields"]; ok {
		blocked = append(blocked, BlockedFeatureDocvalueFields)
	}

	return blocked
}

// innerHitsBlocked returns, in order, the blocked features of every
// inner_hits in a search body: an inner hit blocks what a search does, and
// its own sort, whose values maskResponse cannot tell the field of and whose
// script would run before the response is refused.
func innerHitsBlocked(v any) []BlockedFeature {
	var blocked []BlockedFeature
	switch v := v.(type) {
	case map[string]any:
		for key, child := range v {
			if key == "inner_hits" {
				for _, inner := range objects(child) {
					blocked = appendNew(blocked, detectBlockedFeatures(inner)...)
					if _, ok := inner["sort"]; ok {
						blocked = appendNew(blocked, BlockedFeatureInnerHitsSort)
					}
				}
			}
			blocked = appendNew(blocked, innerHitsBlocked(child)...)
		}
	case []any:
		for _, item := range v {
			blocked = appendNew(blocked, innerHitsBlocked(item)...)
		}
	}
	slices.Sort(blocked)
	return blocked
}

// extractSource handles the three forms of _source in the request body.
func extractSource(body string, parsed map[string]any, result *RequestAnalysis) {
	src, ok := parsed["_source"]
	if !ok {
		return
	}

	switch v := src.(type) {
	case bool:
		if !v {
			result.SourceDisabled = true
		}
	case string:
		result.SourceFields = []string{v}
	case []any:
		result.SourceFields = toStringSlice(v)
	case map[string]any:
		result.SourceFields, result.SourceExcludes = sourceObject(body)
	default:
	}
}

// sourceObject reads a _source object's include and exclude lists from the
// body as written. Each spelling (includes or include, excludes or exclude)
// sets its list, so the last one written wins, as Elasticsearch's
// FetchSourceContext parses it; a generic decode loses the keys' order.
func sourceObject(body string) (includes, excludes []string) {
	var top struct {
		Source json.RawMessage `json:"_source"`
	}
	if json.Unmarshal([]byte(body), &top) != nil {
		return nil, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(top.Source))
	if tok, err := decoder.Token(); err != nil || tok != json.Delim('{') {
		return nil, nil
	}
	for decoder.More() {
		tok, err := decoder.Token()
		if err != nil {
			return includes, excludes
		}
		key, _ := tok.(string)
		var value any
		if err := decoder.Decode(&value); err != nil {
			return includes, excludes
		}
		switch key {
		case "includes", "include":
			includes = stringOrList(value)
		case "excludes", "exclude":
			excludes = stringOrList(value)
		}
	}
	return includes, excludes
}

// stringOrList reads a _source filter value: one field or a list of them.
func stringOrList(v any) []string {
	switch v := v.(type) {
	case string:
		return []string{v}
	case []any:
		return toStringSlice(v)
	default:
		return nil
	}
}

// expandsHidden reports whether expand_wildcards is hidden or all in the query
// string, or is named anywhere in the body, where a multi-search header may set
// it. Reading the body as text over-reports, which only makes masking refuse
// more.
func expandsHidden(rawURL, body string) bool {
	if strings.Contains(body, "expand_wildcards") {
		return true
	}
	_, query, _ := strings.Cut(rawURL, "?")
	values, err := url.ParseQuery(query)
	if err != nil {
		return strings.Contains(query, "expand_wildcards")
	}
	for _, value := range values["expand_wildcards"] {
		for option := range strings.SplitSeq(value, ",") {
			if option == "hidden" || option == "all" {
				return true
			}
		}
	}
	return false
}

// hasParam reports whether a query string holds the parameter, even in a pair
// whose escaping url.ParseQuery would drop.
func hasParam(query, name string) bool {
	for pair := range strings.SplitSeq(query, "&") {
		key, _, _ := strings.Cut(pair, "=")
		if unescaped, err := url.QueryUnescape(key); err == nil {
			key = unescaped
		}
		if key == name {
			return true
		}
	}
	return false
}

// sourceParams reads the URL's _source filtering, which Elasticsearch takes on
// every API that returns a document: _source (true, false or a
// comma-separated include list), _source_includes and _source_excludes. When
// the URL holds any of them, they replace the body's _source.
func sourceParams(query string, result *RequestAnalysis) {
	values, err := url.ParseQuery(query)
	if err != nil {
		return
	}
	// A repeated parameter keeps its last value, as Elasticsearch's
	// RestUtils.decodeQueryString overwrites the earlier ones.
	list := func(key string) []string {
		v := values[key]
		if len(v) == 0 {
			return nil
		}
		var out []string
		for field := range strings.SplitSeq(v[len(v)-1], ",") {
			if field != "" {
				out = append(out, field)
			}
		}
		return out
	}
	_, source := values["_source"]
	_, includes := values["_source_includes"]
	_, excludes := values["_source_excludes"]
	if !source && !includes && !excludes {
		return
	}
	result.SourceDisabled, result.SourceFields, result.SourceExcludes = false, nil, nil
	if v := values["_source"]; len(v) > 0 {
		switch v[len(v)-1] {
		case "false":
			result.SourceDisabled = true
		case "true", "":
		default:
			result.SourceFields = list("_source")
		}
	}
	if includes {
		result.SourceFields = list("_source_includes")
	}
	result.SourceExcludes = list("_source_excludes")
}

// requestedFields reads the fields parameter of a search: each item a field
// name or pattern, or an object naming one in "field".
func requestedFields(v any) []string {
	list, _ := v.([]any)
	var fields []string
	for _, item := range list {
		switch item := item.(type) {
		case string:
			fields = append(fields, item)
		case map[string]any:
			if field, ok := item["field"].(string); ok {
				fields = append(fields, field)
			}
		}
	}
	return fields
}

// extractHighlightFields extracts field names from highlight.fields.
func extractHighlightFields(parsed map[string]any) []string {
	highlight, ok := parsed["highlight"]
	if !ok {
		return nil
	}
	hlMap, ok := highlight.(map[string]any)
	if !ok {
		return nil
	}
	fields, ok := hlMap["fields"]
	if !ok {
		return nil
	}
	fieldsMap, ok := fields.(map[string]any)
	if !ok {
		return nil
	}
	result := make([]string, 0, len(fieldsMap))
	for k := range fieldsMap {
		result = append(result, k)
	}
	slices.Sort(result)
	return result
}

// sortKeys returns the key of each clause of a body's sort, in order: a field
// name, or a key such as _score or _script that sorts by no field. A sort is
// one clause or a list of them, and an object clause holds one clause per
// key, so its keys are read in the order written.
func sortKeys(body string) []string {
	var top struct {
		Sort json.RawMessage `json:"sort"`
	}
	if json.Unmarshal([]byte(body), &top) != nil || top.Sort == nil {
		return nil
	}
	var clauses []json.RawMessage
	if json.Unmarshal(top.Sort, &clauses) != nil {
		clauses = []json.RawMessage{top.Sort}
	}
	var keys []string
	for _, clause := range clauses {
		var field string
		if json.Unmarshal(clause, &field) == nil {
			keys = append(keys, field)
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(clause))
		if tok, err := decoder.Token(); err != nil || tok != json.Delim('{') {
			continue
		}
		for decoder.More() {
			tok, err := decoder.Token()
			if err != nil {
				break
			}
			key, _ := tok.(string)
			var value json.RawMessage
			if decoder.Decode(&value) != nil {
				break
			}
			keys = append(keys, key)
		}
	}
	return keys
}

// urlSortKeys returns the key of each clause of a search's sort query
// parameter, a comma-separated list of field or field:order, which
// Elasticsearch adds after the body's clauses. A malformed pair elsewhere in
// the query does not hide it.
func urlSortKeys(query string) []string {
	values, _ := url.ParseQuery(query)
	sorts := values["sort"]
	if len(sorts) == 0 {
		return nil
	}
	var keys []string
	for clause := range strings.SplitSeq(sorts[len(sorts)-1], ",") {
		if i := strings.LastIndexByte(clause, ':'); i >= 0 {
			clause = clause[:i]
		}
		if clause != "" {
			keys = append(keys, clause)
		}
	}
	return keys
}

// containsKey recursively searches for a key in a nested map structure.
func containsKey(data map[string]any, key string) bool {
	for k, v := range data {
		if k == key {
			return true
		}
		if containsKeyInValue(v, key) {
			return true
		}
	}
	return false
}

// containsKeyInValue checks if any nested map within v contains the given key.
func containsKeyInValue(v any, key string) bool {
	switch child := v.(type) {
	case map[string]any:
		return containsKey(child, key)
	case []any:
		for _, item := range child {
			if m, ok := item.(map[string]any); ok && containsKey(m, key) {
				return true
			}
		}
	default:
	}
	return false
}

// toStringSlice converts a []any to a []string, skipping non-string elements.
func toStringSlice(arr []any) []string {
	result := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok {
			result = append(result, s)
		}
	}
	return result
}
