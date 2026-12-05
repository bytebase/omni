package document

import "context"

// FieldMapping is the fields of a table's mapping by their full dotted path,
// as Elasticsearch records them: an index's, or the union of a data stream's
// backing indices'.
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

// MappingReader reads the field mappings of tables, as elasticsearch/driver
// does (Driver.FieldMappings).
type MappingReader interface {
	FieldMappings(ctx context.Context, tables []string) (Mappings, error)
}
