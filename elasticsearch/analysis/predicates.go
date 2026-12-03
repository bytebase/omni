package analysis

import (
	"slices"
	"strings"
)

// directFieldClauses are clause types where the keys inside the clause object
// are field names. For example, {"match": {"email": "alice"}} -> field "email".
var directFieldClauses = map[string]bool{
	"match": true, "match_phrase": true, "match_phrase_prefix": true, "match_bool_prefix": true,
	"term": true, "terms": true, "terms_set": true,
	"range":    true,
	"wildcard": true, "prefix": true, "fuzzy": true, "regexp": true,
	"geo_distance": true, "geo_bounding_box": true, "geo_shape": true, "geo_polygon": true,
	"span_term": true, "intervals": true,
}

// fieldClauses are clause types that name their one field in "field".
var fieldClauses = map[string]bool{
	"exists": true, "rank_feature": true, "distance_feature": true,
}

// fieldListClauses are full-text clauses that read the fields their "fields"
// list names, and every field when it names none.
var fieldListClauses = map[string]bool{
	"multi_match": true, "combined_fields": true, "simple_query_string": true,
}

// noFieldClauses are clause types that read no field.
var noFieldClauses = map[string]bool{
	"match_all": true, "match_none": true, "ids": true,
}

// compoundClauses maps clause types to the keys that contain sub-queries.
var compoundClauses = map[string][]string{
	"bool":               {"must", "must_not", "should", "filter"},
	"nested":             {"query"},
	"has_child":          {"query"},
	"has_parent":         {"query"},
	"dis_max":            {"queries"},
	"constant_score":     {"filter"},
	"boosting":           {"positive", "negative"},
	"span_near":          {"clauses"},
	"span_or":            {"clauses"},
	"span_not":           {"include", "exclude"},
	"span_first":         {"match"},
	"span_containing":    {"big", "little"},
	"span_within":        {"big", "little"},
	"span_multi":         {"match"},
	"span_field_masking": {"query"},
}

// functionScoreKeys are the keys of a function_score clause, and of each of
// its functions, that the walk reads past: a function that scores by a
// script, a decay or a field's value reads fields it does not name as a
// filter.
var functionScoreKeys = map[string]bool{
	"query": true, "functions": true, "filter": true, "weight": true,
	"boost": true, "boost_mode": true, "score_mode": true, "max_boost": true, "min_score": true,
}

// predicates collects the fields a request's queries read, and the features
// whose fields it cannot tell.
type predicates struct {
	fields  []string
	blocked []BlockedFeature
}

func (p *predicates) block(feature BlockedFeature) {
	p.blocked = appendNew(p.blocked, feature)
}

// extractPredicates reads every query of a search body: query, post_filter,
// each rescore's rescore_query, each knn's filter, each sort's nested filter,
// and the highlight_query of each highlight, the search's and every inner
// hit's, and of each of their fields. A retriever or a sub-search holds
// queries it does not read.
func extractPredicates(parsed map[string]any) *predicates {
	p := &predicates{}
	if q, ok := parsed["query"]; ok {
		p.query(q)
	}
	if q, ok := parsed["post_filter"]; ok {
		p.query(q)
	}
	// A rescorer other than a query, such as learning_to_rank, scores by
	// fields it does not name.
	for _, rescore := range objects(parsed["rescore"]) {
		for key, value := range rescore {
			switch key {
			case "window_size":
			case "query":
				query, _ := value.(map[string]any)
				if q, ok := query["rescore_query"]; ok {
					p.query(q)
				}
			default:
				p.block(BlockedFeatureUnreadQuery)
			}
		}
	}
	for _, knn := range objects(parsed["knn"]) {
		if field, ok := knn["field"].(string); ok {
			p.fields = append(p.fields, field)
		}
		if filter, ok := knn["filter"]; ok {
			p.queries(filter)
		}
	}
	for _, clause := range objects(parsed["sort"]) {
		for _, options := range clause {
			if options, ok := options.(map[string]any); ok {
				p.sortFilters(options)
			}
		}
	}
	for _, highlight := range append([]any{parsed["highlight"]}, innerHitsHighlights(parsed)...) {
		p.highlight(highlight)
	}
	for _, key := range []string{"retriever", "sub_searches", "rank"} {
		if _, ok := parsed[key]; ok {
			p.block(BlockedFeatureUnreadQuery)
		}
	}
	return p
}

// innerHitsHighlights returns the highlight of every inner_hits in a search
// body.
func innerHitsHighlights(v any) []any {
	var highlights []any
	switch v := v.(type) {
	case map[string]any:
		for key, child := range v {
			if key == "inner_hits" {
				for _, inner := range objects(child) {
					if highlight, ok := inner["highlight"]; ok {
						highlights = append(highlights, highlight)
					}
				}
			}
			highlights = append(highlights, innerHitsHighlights(child)...)
		}
	case []any:
		for _, item := range v {
			highlights = append(highlights, innerHitsHighlights(item)...)
		}
	}
	return highlights
}

// highlight reads a highlight's highlight_query and each of its fields':
// whether a fragment comes back tells whether the query matched. Its fields
// are an object or a list of one-field objects.
func (p *predicates) highlight(v any) {
	highlight, ok := v.(map[string]any)
	if !ok {
		return
	}
	if q, ok := highlight["highlight_query"]; ok {
		p.query(q)
	}
	for _, fields := range objects(highlight["fields"]) {
		for _, options := range fields {
			if options, ok := options.(map[string]any); ok {
				if q, ok := options["highlight_query"]; ok {
					p.query(q)
				}
			}
		}
	}
}

// sortFilters reads the filter of a sort clause's nested option, and of each
// nested option within it: which nested objects match it decides a document's
// sort value and so its place. Elasticsearch 6 names it nested_filter.
func (p *predicates) sortFilters(options map[string]any) {
	if q, ok := options["nested_filter"]; ok {
		p.query(q)
	}
	for nested, ok := options["nested"].(map[string]any); ok; nested, ok = nested["nested"].(map[string]any) {
		if q, ok := nested["filter"]; ok {
			p.query(q)
		}
	}
}

// objects returns a value that is one object or a list of them as a list.
func objects(v any) []map[string]any {
	switch v := v.(type) {
	case map[string]any:
		return []map[string]any{v}
	case []any:
		var out []map[string]any
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

// queries reads a value that holds one query or a list of them.
func (p *predicates) queries(v any) {
	if list, ok := v.([]any); ok {
		for _, item := range list {
			p.query(item)
		}
		return
	}
	p.query(v)
}

// query reads one query object, whose keys are its clauses. A clause the walk
// does not know may read any field, so it blocks the request.
func (p *predicates) query(v any) {
	queryMap, ok := v.(map[string]any)
	if !ok {
		p.block(BlockedFeatureUnreadQuery)
		return
	}
	for clauseType, clauseVal := range queryMap {
		clauseObj, ok := clauseVal.(map[string]any)
		if !ok {
			p.block(BlockedFeatureUnreadQuery)
			continue
		}
		switch {
		case directFieldClauses[clauseType]:
			p.directFields(clauseType, clauseObj)
		case fieldClauses[clauseType]:
			if field, ok := clauseObj["field"].(string); ok {
				p.fields = append(p.fields, field)
			} else {
				p.block(BlockedFeatureUnreadQuery)
			}
		case fieldListClauses[clauseType]:
			p.fieldList(clauseObj["fields"])
		case noFieldClauses[clauseType]:
		case clauseType == "query_string":
			// A query string names fields in its own syntax (email:alice*).
			p.block(BlockedFeatureQueryString)
		case clauseType == "function_score":
			p.functionScore(clauseObj)
		case compoundClauses[clauseType] != nil:
			for _, key := range compoundClauses[clauseType] {
				if sub, ok := clauseObj[key]; ok {
					p.queries(sub)
				}
			}
		default:
			p.block(BlockedFeatureUnreadQuery)
		}
	}
}

// otherFieldParams are the parameters of a field's clause that read another
// field or document: a terms lookup's path, a geo_shape's indexed_shape, an
// interval's use_field, and terms_set's minimum_should_match field or script.
var otherFieldParams = []string{"path", "indexed_shape", "use_field", "minimum_should_match_field", "minimum_should_match_script"}

// clauseParams are, for each clause whose keys are field names, the keys it
// reads as its own parameters when they hold neither an object nor a list;
// any other key names a field, as each clause's fromXContent reads it.
var clauseParams = map[string]map[string]bool{
	"terms":            {"boost": true, "_name": true},
	"terms_set":        {"boost": true, "_name": true},
	"range":            {"boost": true, "_name": true},
	"geo_distance":     {"boost": true, "_name": true, "distance": true, "distance_type": true, "unit": true, "validation_method": true, "ignore_unmapped": true},
	"geo_bounding_box": {"boost": true, "_name": true, "validation_method": true, "ignore_unmapped": true},
	"geo_polygon":      {"boost": true, "_name": true, "validation_method": true, "ignore_unmapped": true},
	"geo_shape":        {"boost": true, "_name": true, "ignore_unmapped": true},
}

// directFields reads a clause whose keys are field names.
func (p *predicates) directFields(clauseType string, clauseObj map[string]any) {
	for fieldName, value := range clauseObj {
		switch value.(type) {
		case map[string]any, []any:
		default:
			if clauseParams[clauseType][fieldName] {
				continue
			}
		}
		p.fields = append(p.fields, fieldName)
		if params, ok := value.(map[string]any); ok && slices.ContainsFunc(otherFieldParams, func(key string) bool { return containsKey(params, key) }) {
			p.block(BlockedFeatureUnreadQuery)
		}
	}
}

// fieldList reads a full-text clause's fields, each a name with an optional
// ^boost. A clause with none reads every field, and a wildcard reads fields it
// does not name.
func (p *predicates) fieldList(v any) {
	list, _ := v.([]any)
	if len(list) == 0 {
		p.block(BlockedFeatureUnreadQuery)
		return
	}
	for _, item := range list {
		field, ok := item.(string)
		if i := strings.IndexByte(field, '^'); i >= 0 {
			field = field[:i]
		}
		if !ok || field == "" || strings.Contains(field, "*") {
			p.block(BlockedFeatureUnreadQuery)
			continue
		}
		p.fields = append(p.fields, field)
	}
}

// functionScore reads a function_score's query and each function's filter.
func (p *predicates) functionScore(clauseObj map[string]any) {
	for _, function := range append([]map[string]any{clauseObj}, objects(clauseObj["functions"])...) {
		for key, value := range function {
			if !functionScoreKeys[key] {
				p.block(BlockedFeatureUnreadQuery)
				continue
			}
			if key == "query" || key == "filter" {
				p.query(value)
			}
		}
	}
}
