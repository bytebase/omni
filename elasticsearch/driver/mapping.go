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

	metadatapb "github.com/bytebase/omni/metadata"
)

// maxMappingRouteLength bounds the route of one mapping request, which names
// the indices it reads: Elasticsearch refuses a request line longer than
// http.max_initial_line_length, 4kB by default.
const maxMappingRouteLength = 3500

// mappingRoute reads the mappings of the named indices and data streams. A
// data stream answers with one entry per backing index. ignore_unavailable
// skips an index deleted since the listing, whose table then holds no
// fields.
func mappingRoute(names []string) string {
	escaped := make([]string, len(names))
	for i, name := range names {
		escaped[i] = url.PathEscape(name)
	}
	return "/" + strings.Join(escaped, ",") + "/_mapping?ignore_unavailable=true"
}

// getFields records every field each table's mapping holds as a column (see
// readMapping), a data stream's as the union of its backing indices'.
// streamOf names the data stream of each backing index.
func (d *Driver) getFields(ctx context.Context, tables []*metadatapb.TableMetadata, streamOf map[string]string) error {
	fields := map[string]fieldSet{}
	for _, table := range tables {
		fields[table.Name] = fieldSet{}
	}
	var batch []string
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		route := mappingRoute(batch)
		batch = nil
		resp, err := d.client.Do(ctx, http.MethodGet, route, nil)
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
			name := index
			if stream, ok := streamOf[index]; ok {
				name = stream
			}
			if set, ok := fields[name]; ok {
				readMapping(result.Mappings, set)
			}
		}
		return nil
	}
	for _, table := range tables {
		if len(batch) > 0 && len(mappingRoute(append(batch, table.Name))) > maxMappingRouteLength {
			if err := flush(); err != nil {
				return err
			}
		}
		batch = append(batch, table.Name)
	}
	if err := flush(); err != nil {
		return err
	}
	for _, table := range tables {
		table.Columns = fields[table.Name].columns()
	}
	return nil
}

// fieldSet is the fields of one table's mapping, by their full dotted path.
type fieldSet map[string]*metadatapb.ColumnMetadata

// add returns the field at path, adding it when the set does not hold it. A
// field first added without a type takes the one a later mention states.
func (s fieldSet) add(path, fieldType string) *metadatapb.ColumnMetadata {
	column := s[path]
	if column == nil {
		column = &metadatapb.ColumnMetadata{Name: path}
		s[path] = column
	}
	if column.Type == "" {
		column.Type = fieldType
	}
	return column
}

// derive records that the engine serves source's values under path too.
func (s fieldSet) derive(path, source string) {
	column := s.add(path, "")
	if !slices.Contains(column.DerivedFrom, source) {
		column.DerivedFrom = append(column.DerivedFrom, source)
	}
}

// columns returns the fields ordered by path, each derived_from sorted.
func (s fieldSet) columns() []*metadatapb.ColumnMetadata {
	columns := make([]*metadatapb.ColumnMetadata, 0, len(s))
	for _, column := range s {
		slices.Sort(column.DerivedFrom)
		columns = append(columns, column)
	}
	slices.SortFunc(columns, func(a, b *metadatapb.ColumnMetadata) int { return strings.Compare(a.Name, b.Name) })
	for i, column := range columns {
		column.Position = int32(i + 1)
	}
	return columns
}

// readMapping adds the fields of one index's mapping to the set: each field
// of its properties, each object's sub-fields and each field's multi-fields
// by their full dotted path, and each runtime field. A field records in
// derived_from the fields whose values the engine also serves under its name:
// an alias's path, every field whose copy_to names it, the field a
// multi-field indexes, and, for a name a passthrough object's sub-field is
// also reached by, that sub-field. A runtime field's script may read any
// field, so it carries a generation instead. Elasticsearch 6.x nests the
// mapping under its one type name.
//
// Ref: https://www.elastic.co/docs/reference/elasticsearch/mapping-reference/field-alias
// Ref: https://www.elastic.co/docs/reference/elasticsearch/mapping-reference/copy-to
// Ref: https://www.elastic.co/docs/reference/elasticsearch/mapping-reference/passthrough
func readMapping(mappings map[string]any, set fieldSet) {
	_, hasProperties := mappings["properties"]
	_, hasRuntime := mappings["runtime"]
	if !hasProperties && !hasRuntime {
		for _, value := range mappings {
			if typeMapping, ok := value.(map[string]any); ok && typeMapping["properties"] != nil {
				readMapping(typeMapping, set)
			}
		}
		return
	}
	properties, _ := mappings["properties"].(map[string]any)
	readProperties("", properties, set)
	runtime, _ := mappings["runtime"].(map[string]any)
	for name, definition := range runtime {
		definition, _ := definition.(map[string]any)
		fieldType, _ := definition["type"].(string)
		generation := runtimeGeneration(definition)
		set.add(name, fieldType).Generation = generation
		subFields, _ := definition["fields"].(map[string]any)
		for sub, subDefinition := range subFields {
			subDefinition, _ := subDefinition.(map[string]any)
			subType, _ := subDefinition["type"].(string)
			set.add(name+"."+sub, subType).Generation = generation
		}
	}
	paths := slices.Sorted(maps.Keys(set))
	for _, path := range paths {
		if set[path].Type != "passthrough" {
			continue
		}
		for _, other := range paths {
			if rest, ok := strings.CutPrefix(other, path+"."); ok {
				set.add(rest, set[other].Type)
				set.derive(rest, other)
			}
		}
	}
}

// readProperties adds the fields of an object's properties, each named below
// prefix.
func readProperties(prefix string, properties map[string]any, set fieldSet) {
	for name, definition := range properties {
		definition, _ := definition.(map[string]any)
		path := prefix + name
		fieldType, _ := definition["type"].(string)
		if fieldType == "" {
			fieldType = "object"
		}
		set.add(path, fieldType)
		if target, ok := definition["path"].(string); ok && fieldType == "alias" {
			set.derive(path, target)
		}
		for _, target := range stringList(definition["copy_to"]) {
			set.derive(target, path)
		}
		readMultiFields(path, definition, set)
		if sub, ok := definition["properties"].(map[string]any); ok {
			readProperties(path+".", sub, set)
		}
	}
}

// readMultiFields adds the multi-fields of the field at path, each indexing
// the field's value.
func readMultiFields(path string, definition map[string]any, set fieldSet) {
	fields, _ := definition["fields"].(map[string]any)
	for name, sub := range fields {
		sub, _ := sub.(map[string]any)
		subType, _ := sub["type"].(string)
		subPath := path + "." + name
		set.add(subPath, subType)
		set.derive(subPath, path)
		readMultiFields(subPath, sub, set)
	}
}

// runtimeGeneration is a runtime field's script as a virtual generation: its
// source when the mapping writes it, inline or as an object's source.
func runtimeGeneration(definition map[string]any) *metadatapb.GenerationMetadata {
	generation := &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_VIRTUAL}
	switch script := definition["script"].(type) {
	case string:
		generation.Expression = script
	case map[string]any:
		generation.Expression, _ = script["source"].(string)
	}
	return generation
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
