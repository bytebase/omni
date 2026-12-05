package analysis

import (
	"strings"

	"github.com/bytebase/omni/document"
)

// FieldMapping, MappedField and Mappings are document's, which
// elasticsearch/driver reads a table's mapping into.
type (
	FieldMapping = document.FieldMapping
	MappedField  = document.MappedField
	Mappings     = document.Mappings
)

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

// mappedSources returns the fields whose values the engine serves under name, name
// first: name itself and, recursively, each field it derives from (an
// alias's path, the fields that copy into it, the field a multi-field
// indexes). A name the mapping does not hold below a field that is not an
// object, such as a geo_point's coordinates or a flattened field's key, is
// part of that field's value and reads what it reads; a metadata field reads
// itself.
func mappedSources(m FieldMapping, name string) ([]string, *fieldError) {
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
			if owner := mappedOwner(m, path); owner != "" {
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

// mappedOwner returns the nearest field above path that the mapping holds when it
// is not an object, so path names part of its value, and "" otherwise.
func mappedOwner(m FieldMapping, path string) string {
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

// mappedTags returns the tags the schema gives, by fieldTags, on each field name
// reaches (mappedSources), and the first of those fields that has one.
func mappedTags(m FieldMapping, name string, schema *document.Schema) ([]string, string, *fieldError) {
	sources, err := mappedSources(m, name)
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
