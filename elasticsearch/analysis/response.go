package analysis

import (
	"encoding/json"
	"fmt"
	"strings"
)

// DocumentMasker masks the documents of one index that a response returns.
type DocumentMasker interface {
	// Source masks a document's _source.
	Source(source any) (any, error)
	// Field masks one value the response returns for a dotted field path: an
	// item of a hit's fields or highlight, or the hit's sort value for a sort
	// field.
	Field(path string, value any) (any, error)
}

// MaskResponse masks the documents one row of a response to a request of api
// holds, in place. The row is the one elasticsearch/driver answers with: a
// column per top-level key of the response, each value JSON-encoded. A hit or
// document is masked by maskers(index) for the index its _index names ("" when
// it names none), which is nil to leave it as it is; an error maskers returns
// is returned as is. Searches mask the hits (and their inner hits) of the hits
// and responses columns, a multi-get the docs column, and a _doc or _explain
// read its _source column by the _index column. A _source read
// (APIMaskGetSource) answers the document's top-level fields as columns and
// names no index, so it is the caller's to mask; MaskResponse leaves it, and
// any empty value, as it is.
func MaskResponse(api MaskableAPI, columns, values, sortFields []string, maskers func(index string) (DocumentMasker, error)) error {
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
			masked, err = maskHitsColumn(value, sortFields, maskers)
		case api == APIMaskSearch && column == "responses":
			masked, err = maskResponsesColumn(value, sortFields, maskers)
		case (api == APIMaskGetDoc || api == APIMaskExplain) && column == "_source":
			masked, err = maskSourceColumn(value, docIndex, maskers)
		case api == APIMaskMGet && column == "docs":
			masked, err = maskDocsColumn(value, maskers)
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
func maskHitsColumn(value string, sortFields []string, maskers func(string) (DocumentMasker, error)) (string, error) {
	var hits map[string]any
	if err := unmarshalKeepingNumbers(value, &hits); err != nil {
		return "", fmt.Errorf("failed to unmarshal hits column: %w", err)
	}
	array, ok := hits["hits"].([]any)
	if !ok {
		return value, nil
	}
	if err := maskHits(array, sortFields, maskers); err != nil {
		return "", err
	}
	out, err := json.Marshal(hits)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked hits column: %w", err)
	}
	return string(out), nil
}

// maskResponsesColumn masks the hits of each search a multi-search's
// responses column holds.
func maskResponsesColumn(value string, sortFields []string, maskers func(string) (DocumentMasker, error)) (string, error) {
	var responses []any
	if err := unmarshalKeepingNumbers(value, &responses); err != nil {
		return "", fmt.Errorf("failed to unmarshal responses column: %w", err)
	}
	for _, response := range responses {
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
		if err := maskHits(array, sortFields, maskers); err != nil {
			return "", err
		}
	}
	out, err := json.Marshal(responses)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked responses column: %w", err)
	}
	return string(out), nil
}

// maskSourceColumn masks the _source column of a _doc or _explain read.
func maskSourceColumn(value, index string, maskers func(string) (DocumentMasker, error)) (string, error) {
	masker, err := maskers(index)
	if err != nil {
		return "", err
	}
	if masker == nil {
		return value, nil
	}
	var source any
	if err := json.Unmarshal([]byte(value), &source); err != nil {
		return "", fmt.Errorf("failed to unmarshal document: %w", err)
	}
	masked, err := masker.Source(source)
	if err != nil {
		return "", fmt.Errorf("failed to mask document: %w", err)
	}
	out, err := json.Marshal(masked)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked document: %w", err)
	}
	return string(out), nil
}

// maskDocsColumn masks the _source of each document a multi-get's docs column
// holds.
func maskDocsColumn(value string, maskers func(string) (DocumentMasker, error)) (string, error) {
	var docs []any
	if err := unmarshalKeepingNumbers(value, &docs); err != nil {
		return "", fmt.Errorf("failed to unmarshal docs column: %w", err)
	}
	for i, doc := range docs {
		doc, ok := doc.(map[string]any)
		if !ok {
			continue
		}
		source, ok := doc["_source"].(map[string]any)
		if !ok {
			continue
		}
		masker, err := maskers(indexOf(doc))
		if err != nil {
			return "", err
		}
		if masker == nil {
			continue
		}
		masked, err := masker.Source(source)
		if err != nil {
			return "", fmt.Errorf("failed to mask _source in doc %d: %w", i, err)
		}
		doc["_source"] = masked
	}
	out, err := json.Marshal(docs)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked docs column: %w", err)
	}
	return string(out), nil
}

// maskHits masks each hit by the masker of the index it names in _index, so a
// search over several indices, an alias or a data stream masks every hit by
// its own index.
func maskHits(hits []any, sortFields []string, maskers func(string) (DocumentMasker, error)) error {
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
		if err := maskHit(hit, sortFields, masker); err != nil {
			return fmt.Errorf("failed to mask hit %d: %w", i, err)
		}
	}
	return nil
}

// maskHit masks a hit's _source, fields, highlight, sort and inner hits. An
// inner hit is of its parent's index.
func maskHit(hit map[string]any, sortFields []string, masker DocumentMasker) error {
	if source, ok := hit["_source"].(map[string]any); ok {
		masked, err := masker.Source(source)
		if err != nil {
			return err
		}
		hit["_source"] = masked
	}
	// fields and highlight map a dotted path to a list of values, highlight's
	// being fragments of the field's text.
	for _, section := range []string{"fields", "highlight"} {
		paths, ok := hit[section].(map[string]any)
		if !ok {
			continue
		}
		for path, values := range paths {
			values, ok := values.([]any)
			if !ok {
				continue
			}
			for i, value := range values {
				masked, err := masker.Field(path, value)
				if err != nil {
					return err
				}
				values[i] = masked
			}
		}
	}
	// A hit's sort holds one value per sort clause, in order.
	if values, ok := hit["sort"].([]any); ok {
		for i, value := range values {
			if i >= len(sortFields) {
				break
			}
			if sortFields[i] == "" {
				continue
			}
			masked, err := masker.Field(sortFields[i], value)
			if err != nil {
				return err
			}
			values[i] = masked
		}
	}
	// inner_hits.<name>.hits.hits holds hits of the same shape.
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
			if err := maskHit(inner, sortFields, masker); err != nil {
				return fmt.Errorf("failed to mask inner_hits.%s hit %d: %w", name, i, err)
			}
		}
	}
	return nil
}
