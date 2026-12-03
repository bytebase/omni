package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/bytebase/omni/elasticsearch/analysis"
)

// maxMappingRouteLength bounds the route of one mapping request, which names
// the indices it reads: Elasticsearch refuses a request line longer than
// http.max_initial_line_length, 4kB by default.
const maxMappingRouteLength = 3500

// mappingRoute reads the mappings of the named indices and data streams. A
// data stream answers with one entry per backing index.
func mappingRoute(names []string) string {
	escaped := make([]string, len(names))
	for i, name := range names {
		escaped[i] = url.PathEscape(name)
	}
	return "/" + strings.Join(escaped, ",") + "/_mapping"
}

// FieldMappings reads the field mapping of each of tables, indices and data
// streams by name, for masking (analysis.Masking.TablesNeedingMapping): a
// data stream's is the union of its backing indices'. It reads them in as few
// requests as keep each request line within maxMappingRouteLength, and fails
// when Elasticsearch refuses one, as it does for a name that is not an index
// or a data stream.
func (d *Driver) FieldMappings(ctx context.Context, tables []string) (analysis.Mappings, error) {
	mappings := analysis.Mappings{}
	var batch []string
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		names := batch
		batch = nil
		resp, err := d.client.Do(ctx, http.MethodGet, mappingRoute(names), nil)
		if err != nil {
			return fmt.Errorf("failed to get mappings: %w", err)
		}
		body, err := readBody(resp)
		if err != nil {
			return fmt.Errorf("failed to get mappings: %w", err)
		}
		var results map[string]struct {
			Mappings map[string]any `json:"mappings"`
		}
		if err := json.Unmarshal(body, &results); err != nil {
			return fmt.Errorf("failed to parse Elasticsearch mappings response: %s: %w", truncate(body, 500), err)
		}
		for index, result := range results {
			table, ok := analysis.TableOfIndex(index, names)
			if !ok {
				continue
			}
			if mappings[table] == nil {
				mappings[table] = analysis.FieldMapping{}
			}
			readMapping(result.Mappings, mappings[table])
		}
		return nil
	}
	for _, table := range tables {
		if len(batch) > 0 && len(mappingRoute(append(batch, table))) > maxMappingRouteLength {
			if err := flush(); err != nil {
				return nil, err
			}
		}
		batch = append(batch, table)
	}
	if err := flush(); err != nil {
		return nil, err
	}
	for _, mapping := range mappings {
		for _, field := range mapping {
			slices.Sort(field.DerivedFrom)
		}
	}
	return mappings, nil
}

// add returns the field at path, adding it when the mapping does not hold it.
// A field first added without a type takes the one a later mention states.
func add(mapping analysis.FieldMapping, path, fieldType string) *analysis.MappedField {
	field := mapping[path]
	if field == nil {
		field = &analysis.MappedField{}
		mapping[path] = field
	}
	if field.Type == "" {
		field.Type = fieldType
	}
	return field
}

// derive records that the engine serves source's values under path too.
func derive(mapping analysis.FieldMapping, path, source string) {
	field := add(mapping, path, "")
	if !slices.Contains(field.DerivedFrom, source) {
		field.DerivedFrom = append(field.DerivedFrom, source)
	}
}

// readMapping adds the fields of one index's mapping: each field of its
// properties, each object's sub-fields and each field's multi-fields by their
// full dotted path, and each runtime field. A field records in DerivedFrom the
// fields whose values the engine also serves under its name: an alias's path,
// every field whose copy_to names it, the field a multi-field indexes, and,
// for a name a passthrough object's sub-field is also reached by, that
// sub-field. Elasticsearch 6.x nests the mapping under its one type name.
//
// Ref: https://www.elastic.co/docs/reference/elasticsearch/mapping-reference/field-alias
// Ref: https://www.elastic.co/docs/reference/elasticsearch/mapping-reference/copy-to
// Ref: https://www.elastic.co/docs/reference/elasticsearch/mapping-reference/passthrough
func readMapping(mappings map[string]any, mapping analysis.FieldMapping) {
	_, hasProperties := mappings["properties"]
	_, hasRuntime := mappings["runtime"]
	if !hasProperties && !hasRuntime {
		for _, value := range mappings {
			if typeMapping, ok := value.(map[string]any); ok && typeMapping["properties"] != nil {
				readMapping(typeMapping, mapping)
			}
		}
		return
	}
	properties, _ := mappings["properties"].(map[string]any)
	readProperties("", properties, mapping)
	runtime, _ := mappings["runtime"].(map[string]any)
	for name, definition := range runtime {
		definition, _ := definition.(map[string]any)
		fieldType, _ := definition["type"].(string)
		add(mapping, name, fieldType).Runtime = true
		subFields, _ := definition["fields"].(map[string]any)
		for sub, subDefinition := range subFields {
			subDefinition, _ := subDefinition.(map[string]any)
			subType, _ := subDefinition["type"].(string)
			add(mapping, name+"."+sub, subType).Runtime = true
		}
	}
	paths := slices.Sorted(maps.Keys(mapping))
	for _, path := range paths {
		if mapping[path].Type != "passthrough" {
			continue
		}
		for _, other := range paths {
			if rest, ok := strings.CutPrefix(other, path+"."); ok {
				add(mapping, rest, mapping[other].Type)
				derive(mapping, rest, other)
			}
		}
	}
}

// readProperties adds the fields of an object's properties, each named below
// prefix.
func readProperties(prefix string, properties map[string]any, mapping analysis.FieldMapping) {
	for name, definition := range properties {
		definition, _ := definition.(map[string]any)
		path := prefix + name
		fieldType, _ := definition["type"].(string)
		if fieldType == "" {
			fieldType = "object"
		}
		add(mapping, path, fieldType)
		if target, ok := definition["path"].(string); ok && fieldType == "alias" {
			derive(mapping, path, target)
		}
		for _, target := range stringList(definition["copy_to"]) {
			derive(mapping, target, path)
		}
		readMultiFields(path, definition, mapping)
		if sub, ok := definition["properties"].(map[string]any); ok {
			readProperties(path+".", sub, mapping)
		}
	}
}

// readMultiFields adds the multi-fields of the field at path, each indexing
// the field's value.
func readMultiFields(path string, definition map[string]any, mapping analysis.FieldMapping) {
	fields, _ := definition["fields"].(map[string]any)
	for name, sub := range fields {
		sub, _ := sub.(map[string]any)
		subType, _ := sub["type"].(string)
		subPath := path + "." + name
		add(mapping, subPath, subType)
		derive(mapping, subPath, path)
		readMultiFields(subPath, sub, mapping)
	}
}

// stringList reads a value that is one string or a list of them.
func stringList(v any) []string {
	switch v := v.(type) {
	case string:
		return []string{v}
	case []any:
		var out []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}
