package analysis

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// documentMasker masks the documents of one index that a response returns.
type documentMasker interface {
	// Source masks a document's _source.
	Source(source any) (any, error)
	// Field masks one value the response returns for a dotted field path: an
	// item of a hit's or document's fields, ignored_field_values or highlight,
	// or the hit's sort value for a sort clause.
	Field(path string, value any) (any, error)
}

// ErrUnmaskable is wrapped by the error MaskRow returns for a value of a
// masked index that it cannot tell the field of.
var ErrUnmaskable = errors.New("cannot be masked")

// maskResponse masks the documents one row of a response to a request of api
// holds, in place. The row is the one elasticsearch/driver answers with: a
// column per top-level key of the response, each value JSON-encoded. A hit or
// document is masked by maskers(index) for the index its _index names ("" when
// it names none), which is nil to leave it as it is; an error maskers returns
// is returned as is. Searches mask the hits (and their inner hits) of the hits
// column by sortFields[0] and of the responses column by sortFields[i] for the
// i-th response, a multi-get the docs column, a _doc read its _source and
// fields columns, an _explain read and an update the document their get
// column holds, the last three by the _index column, and a bulk request the
// get of each item of its items column by the item's _index. A _source read (APIMaskGetSource) answers the
// document's top-level fields as columns and names no index, so maskSource
// masks it; maskResponse leaves it, and any empty value, as it is.
func maskResponse(api MaskableAPI, columns, values []string, sortFields [][]string, maskers func(index string) (documentMasker, error)) error {
	docIndex := ""
	for i, column := range columns {
		if column == "_index" && i < len(values) {
			_ = json.Unmarshal([]byte(values[i]), &docIndex)
		}
	}
	for i, column := range columns {
		if i >= len(values) {
			break
		}
		value := values[i]
		if value == "" {
			continue
		}
		var masked string
		var err error
		switch {
		case api == APIMaskSearch && column == "hits":
			masked, err = maskHitsColumn(value, sortOf(sortFields, 0), maskers)
		case api == APIMaskSearch && column == "responses":
			masked, err = maskResponsesColumn(value, sortFields, maskers)
		case api == APIMaskGetDoc && (column == "_source" || column == "fields"),
			api == APIMaskExplain && column == "get",
			api == APIMaskWrite && column == "get":
			masked, err = maskDocumentColumn(column, value, docIndex, maskers)
		case api == APIMaskMGet && column == "docs":
			masked, err = maskDocsColumn(value, maskers)
		case api == APIMaskWrite && column == "items":
			masked, err = maskItemsColumn(value, maskers)
		default:
			continue
		}
		if err != nil {
			return err
		}
		values[i] = masked
	}
	return nil
}

// sortOf returns the sort keys of the i-th search.
func sortOf(sortFields [][]string, i int) []string {
	if i < len(sortFields) {
		return sortFields[i]
	}
	return nil
}

// indexOf returns the index a hit or document names in _index.
func indexOf(doc map[string]any) string {
	index, _ := doc["_index"].(string)
	return index
}

// unmarshalKeepingNumbers decodes a response whose documents may be returned
// unmasked, keeping each number's digits as a json.Number: a long past 2^53
// read as a float64 would come back rounded.
func unmarshalKeepingNumbers(text string, v any) error {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	return decoder.Decode(v)
}

// maskHitsColumn masks the hits of a search's hits column,
// {"total":...,"hits":[...]}.
func maskHitsColumn(value string, sortKeys []string, maskers func(string) (documentMasker, error)) (string, error) {
	var hits map[string]any
	if err := unmarshalKeepingNumbers(value, &hits); err != nil {
		return "", fmt.Errorf("failed to unmarshal hits column: %w", err)
	}
	array, ok := hits["hits"].([]any)
	if !ok {
		return value, nil
	}
	if err := maskHits(array, sortKeys, maskers); err != nil {
		return "", err
	}
	out, err := json.Marshal(hits)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked hits column: %w", err)
	}
	return string(out), nil
}

// maskResponsesColumn masks the hits of each search a multi-search's
// responses column holds, each by its own search's sort.
func maskResponsesColumn(value string, sortFields [][]string, maskers func(string) (documentMasker, error)) (string, error) {
	var responses []any
	if err := unmarshalKeepingNumbers(value, &responses); err != nil {
		return "", fmt.Errorf("failed to unmarshal responses column: %w", err)
	}
	for i, response := range responses {
		response, ok := response.(map[string]any)
		if !ok {
			continue
		}
		hits, ok := response["hits"].(map[string]any)
		if !ok {
			continue
		}
		array, ok := hits["hits"].([]any)
		if !ok {
			continue
		}
		if err := maskHits(array, sortOf(sortFields, i), maskers); err != nil {
			return "", err
		}
	}
	out, err := json.Marshal(responses)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked responses column: %w", err)
	}
	return string(out), nil
}

// maskDocumentColumn masks a column of a _doc read, an _explain read or an
// update: a _doc read's _source or fields, or the get of the others, which
// holds the document's _source and fields.
func maskDocumentColumn(column, value, index string, maskers func(string) (documentMasker, error)) (string, error) {
	masker, err := maskers(index)
	if err != nil {
		return "", err
	}
	if masker == nil {
		return value, nil
	}
	var member any
	if err := unmarshalKeepingNumbers(value, &member); err != nil {
		return "", fmt.Errorf("failed to unmarshal %s column: %w", column, err)
	}
	doc := map[string]any{column: member}
	if column == "get" {
		doc, _ = member.(map[string]any)
	}
	if err := maskDocument(doc, masker); err != nil {
		return "", fmt.Errorf("failed to mask document: %w", err)
	}
	if column != "get" {
		member = doc[column]
	}
	out, err := json.Marshal(member)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked %s column: %w", column, err)
	}
	return string(out), nil
}

// maskDocsColumn masks each document a multi-get's docs column holds.
func maskDocsColumn(value string, maskers func(string) (documentMasker, error)) (string, error) {
	var docs []any
	if err := unmarshalKeepingNumbers(value, &docs); err != nil {
		return "", fmt.Errorf("failed to unmarshal docs column: %w", err)
	}
	for i, doc := range docs {
		doc, ok := doc.(map[string]any)
		if !ok || (doc["_source"] == nil && doc["fields"] == nil) {
			continue
		}
		masker, err := maskers(indexOf(doc))
		if err != nil {
			return "", err
		}
		if masker == nil {
			continue
		}
		if err := maskDocument(doc, masker); err != nil {
			return "", fmt.Errorf("failed to mask doc %d: %w", i, err)
		}
	}
	out, err := json.Marshal(docs)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked docs column: %w", err)
	}
	return string(out), nil
}

// maskItemsColumn masks the document each bulk item's get holds: an item is
// {"<action>": {"_index": ..., "get": {...}}}.
func maskItemsColumn(value string, maskers func(string) (documentMasker, error)) (string, error) {
	var items []any
	if err := unmarshalKeepingNumbers(value, &items); err != nil {
		return "", fmt.Errorf("failed to unmarshal items column: %w", err)
	}
	for i, item := range items {
		item, _ := item.(map[string]any)
		for _, result := range item {
			result, ok := result.(map[string]any)
			if !ok {
				continue
			}
			get, ok := result["get"].(map[string]any)
			if !ok {
				continue
			}
			masker, err := maskers(indexOf(result))
			if err != nil {
				return "", err
			}
			if masker == nil {
				continue
			}
			if err := maskDocument(get, masker); err != nil {
				return "", fmt.Errorf("failed to mask item %d: %w", i, err)
			}
		}
	}
	out, err := json.Marshal(items)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked items column: %w", err)
	}
	return string(out), nil
}

// maskDocument masks a document's _source and the stored fields its fields
// holds.
func maskDocument(doc map[string]any, masker documentMasker) error {
	if source := doc["_source"]; source != nil {
		masked, err := masker.Source(source)
		if err != nil {
			return err
		}
		doc["_source"] = masked
	}
	return maskFields(doc, "fields", masker)
}

// maskFields masks a section of a hit or document that maps a dotted path to
// a list of values: fields, ignored_field_values (those of fields the index
// ignored), or highlight, whose values are fragments of the field's text. The
// fields API returns a nested field's values as objects grouped under its
// path, so an object value the field leaves as it is is masked by the paths of
// its members.
func maskFields(doc map[string]any, section string, masker documentMasker) error {
	paths, ok := doc[section].(map[string]any)
	if !ok {
		return nil
	}
	for path, values := range paths {
		masked, err := maskFieldValue(path, values, masker)
		if err != nil {
			return err
		}
		paths[path] = masked
	}
	return nil
}

func maskFieldValue(path string, value any, masker documentMasker) (any, error) {
	switch value := value.(type) {
	case []any:
		for i, item := range value {
			masked, err := maskFieldValue(path, item, masker)
			if err != nil {
				return nil, err
			}
			value[i] = masked
		}
		return value, nil
	case map[string]any:
		// An object is one value of the field, such as a geo_point's GeoJSON,
		// unless the field leaves it as it is.
		masked, err := masker.Field(path, value)
		if err != nil {
			return nil, err
		}
		object, ok := masked.(map[string]any)
		if !ok {
			return masked, nil
		}
		for key, child := range object {
			masked, err := maskFieldValue(path+"."+key, child, masker)
			if err != nil {
				return nil, err
			}
			object[key] = masked
		}
		return object, nil
	default:
		return masker.Field(path, value)
	}
}

// maskHits masks each hit by the masker of the index it names in _index, so a
// search over several indices, an alias or a data stream masks every hit by
// its own index.
func maskHits(hits []any, sortKeys []string, maskers func(string) (documentMasker, error)) error {
	for i, hit := range hits {
		hit, ok := hit.(map[string]any)
		if !ok {
			continue
		}
		masker, err := maskers(indexOf(hit))
		if err != nil {
			return err
		}
		if masker == nil {
			continue
		}
		if err := maskHit(hit, sortKeys, masker); err != nil {
			return fmt.Errorf("failed to mask hit %d: %w", i, err)
		}
	}
	return nil
}

// maskHit masks a hit's _source, fields, ignored_field_values, highlight, sort
// and inner hits. A hit's sort holds one value per sort clause, in order, and
// a trailing one for a tiebreaker the search adds, such as a point in time's
// _shard_doc.
func maskHit(hit map[string]any, sortKeys []string, masker documentMasker) error {
	if err := maskDocument(hit, nestedMasker(hit, masker)); err != nil {
		return err
	}
	for _, section := range []string{"ignored_field_values", "highlight"} {
		if err := maskFields(hit, section, masker); err != nil {
			return err
		}
	}
	if values, ok := hit["sort"].([]any); ok {
		for i, value := range values {
			if i >= len(sortKeys) {
				break
			}
			if sortKeys[i] == "_script" {
				return fmt.Errorf("the values of a script sort %w; sort by fields", ErrUnmaskable)
			}
			masked, err := masker.Field(sortKeys[i], value)
			if err != nil {
				return err
			}
			values[i] = masked
		}
	}
	// inner_hits.<name>.hits.hits holds hits of the parent's index. An inner
	// hit carries a sort only for its own inner_hits sort, which the request
	// analysis blocks rather than reads.
	groups, ok := hit["inner_hits"].(map[string]any)
	if !ok {
		return nil
	}
	for name, group := range groups {
		group, ok := group.(map[string]any)
		if !ok {
			continue
		}
		hits, ok := group["hits"].(map[string]any)
		if !ok {
			continue
		}
		array, ok := hits["hits"].([]any)
		if !ok {
			continue
		}
		for i, inner := range array {
			inner, ok := inner.(map[string]any)
			if !ok {
				continue
			}
			if _, ok := inner["sort"]; ok {
				return fmt.Errorf("the sort values of inner_hits.%s, which sets its own sort, %w", name, ErrUnmaskable)
			}
			if err := maskHit(inner, nil, masker); err != nil {
				return fmt.Errorf("failed to mask inner_hits.%s hit %d: %w", name, i, err)
			}
		}
	}
	return nil
}

// nestedMasker returns the masker of a hit's _source: a nested inner hit's
// _source is the nested object its _nested names, a chain of fields each
// relative to the one before, so it is masked as that object placed at its
// path in a document. Its fields and highlight name full paths.
func nestedMasker(hit map[string]any, masker documentMasker) documentMasker {
	var path []string
	for nested, ok := hit["_nested"].(map[string]any); ok; nested, ok = nested["_nested"].(map[string]any) {
		field, _ := nested["field"].(string)
		path = append(path, strings.Split(field, ".")...)
	}
	if len(path) == 0 {
		return masker
	}
	return nestedSource{documentMasker: masker, path: path}
}

type nestedSource struct {
	documentMasker
	path []string
}

func (n nestedSource) Source(source any) (any, error) {
	doc := source
	for i := len(n.path) - 1; i >= 0; i-- {
		doc = map[string]any{n.path[i]: doc}
	}
	masked, err := n.documentMasker.Source(doc)
	if err != nil {
		return nil, err
	}
	// A masker that replaced an object on the path replaced the source too.
	for _, field := range n.path {
		object, ok := masked.(map[string]any)
		if !ok {
			break
		}
		masked = object[field]
	}
	return masked, nil
}
