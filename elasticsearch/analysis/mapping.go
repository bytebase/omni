package analysis

import (
	"strings"

	"github.com/bytebase/omni/document"
)

// FieldMapping is the fields of a table's mapping by their full dotted path:
// an index's, or the union of a data stream's backing indices'.
// elasticsearch/driver reads it (Driver.FieldMappings).
type FieldMapping map[string]*MappedField

// MappedField is one field of a mapping.
type MappedField struct {
	// Type is the field's mapping type, "object" for an object.
	Type string
	// DerivedFrom is the fields whose values the engine also serves under
	// this one: the field an alias names, each field whose copy_to names
	// this one, the field a multi-field indexes, and the sub-field of a
	// passthrough object this name also reaches.
	DerivedFrom []string
	// Runtime is set for a runtime field, whose script may read any field.
	Runtime bool
}

// Mappings is the field mappings of tables, by table name.
type Mappings map[string]FieldMapping

// metadataFields are the fields Elasticsearch adds to every index, and the
// sort keys that sort by no field (_script aside), which no mapping lists.
var metadataFields = map[string]bool{
	"_id": true, "_index": true, "_routing": true, "_ignored": true, "_tier": true,
	"_source": true, "_seq_no": true, "_primary_term": true, "_version": true,
	"_doc_count": true, "_field_names": true, "_data_stream_timestamp": true,
	"_score": true, "_doc": true, "_shard_doc": true, "_geo_distance": true,
}

// fieldError names the field that keeps masking from telling what a name
// reads: a runtime field, whose script may read any field, or one the mapping
// does not hold.
type fieldError struct {
	field   string
	runtime bool
}

// sources returns the fields whose values the engine serves under name, name
// first: name itself and, recursively, each field it derives from (an
// alias's path, the fields that copy into it, the field a multi-field
// indexes). A name the mapping does not hold below a field that is not an
// object, such as a geo_point's coordinates or a flattened field's key, is
// part of that field's value and reads what it reads; a metadata field reads
// itself.
func (m FieldMapping) sources(name string) ([]string, *fieldError) {
	var out []string
	seen := map[string]bool{}
	var visit func(path string) *fieldError
	visit = func(path string) *fieldError {
		if seen[path] {
			return nil
		}
		seen[path] = true
		out = append(out, path)
		field := m[path]
		if field == nil {
			if metadataFields[path] {
				return nil
			}
			if owner := m.owner(path); owner != "" {
				return visit(owner)
			}
			return &fieldError{field: path}
		}
		if field.Runtime {
			return &fieldError{field: path, runtime: true}
		}
		for _, source := range field.DerivedFrom {
			if err := visit(source); err != nil {
				return err
			}
		}
		return nil
	}
	err := visit(name)
	return out, err
}

// owner returns the nearest field above path that the mapping holds when it
// is not an object, so path names part of its value, and "" otherwise.
func (m FieldMapping) owner(path string) string {
	for i := strings.LastIndexByte(path, '.'); i > 0; i = strings.LastIndexByte(path[:i], '.') {
		field := m[path[:i]]
		if field == nil {
			continue
		}
		switch field.Type {
		case "object", "nested", "passthrough":
			return ""
		default:
			return path[:i]
		}
	}
	return ""
}

// tags returns the tags the schema gives, by fieldTags, on each field name
// reaches (sources), and the first of those fields that has one.
func (m FieldMapping) tags(name string, schema *document.Schema) ([]string, string, *fieldError) {
	sources, err := m.sources(name)
	if err != nil {
		return nil, "", err
	}
	var tags []string
	tagged := ""
	for _, source := range sources {
		sourceTags := fieldTags(source, schema)
		if tagged == "" && len(sourceTags) > 0 {
			tagged = source
		}
		tags = append(tags, sourceTags...)
	}
	return tags, tagged, nil
}
