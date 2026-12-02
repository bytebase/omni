package analysis

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bytebase/omni/document"
)

// SchemaMasker returns the DocumentMasker that masks an index's documents by
// its schema: a _source by document.Mask, and a field's value by the tag
// FieldTag gives its path, each value an object or array holds on its own.
func SchemaMasker(schema *document.Schema, mask document.MaskFunc) DocumentMasker {
	return schemaMasker{schema: schema, mask: mask}
}

type schemaMasker struct {
	schema *document.Schema
	mask   document.MaskFunc
}

func (m schemaMasker) Source(source any) (any, error) {
	return document.Mask(source, m.schema, m.mask)
}

func (m schemaMasker) Field(path string, value any) (any, error) {
	tag := FieldTag(path, m.schema)
	if tag == "" {
		return value, nil
	}
	return maskLeaves(tag, value, m.mask)
}

func maskLeaves(tag string, value any, mask document.MaskFunc) (any, error) {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			masked, err := maskLeaves(tag, child, mask)
			if err != nil {
				return nil, err
			}
			v[key] = masked
		}
	case []any:
		for i, child := range v {
			masked, err := maskLeaves(tag, child, mask)
			if err != nil {
				return nil, err
			}
			v[i] = masked
		}
	default:
		masked, _, err := mask(tag, value)
		return masked, err
	}
	return value, nil
}

// FieldTag returns the first tag the schema gives on a dotted field path,
// through the items of arrays; a field holding an array of tagged items has
// their tag, since a condition on it matches its items. It returns "" when
// the schema does not tag the path.
func FieldTag(path string, schema *document.Schema) string {
	current := schema
	for part := range strings.SplitSeq(path, ".") {
		for current != nil && current.Tag == "" && current.Items != nil {
			current = current.Items
		}
		if current == nil {
			return ""
		}
		if current.Tag != "" {
			return current.Tag
		}
		child, ok := current.Properties[part]
		if !ok {
			return ""
		}
		current = child
	}
	for current != nil && current.Tag == "" && current.Items != nil {
		current = current.Items
	}
	if current == nil {
		return ""
	}
	return current.Tag
}

// MaskedPredicate returns the first of the fields the request's query tests
// that the schema tags, by FieldTag, and its tag; both are "" when none is.
func (a *RequestAnalysis) MaskedPredicate(schema *document.Schema) (string, string) {
	if schema == nil {
		return "", ""
	}
	for _, field := range a.PredicateFields {
		if tag := FieldTag(field, schema); tag != "" {
			return field, tag
		}
	}
	return "", ""
}

// MaskSourceField masks the value of a document's top-level field a _source
// read (APIMaskGetSource) answers as a column, JSON-encoded, by the schema of
// the index it reads. A field the schema does not name is returned as it is.
func MaskSourceField(field, value string, schema *document.Schema, mask document.MaskFunc) (string, error) {
	var fieldSchema *document.Schema
	if schema != nil {
		fieldSchema = schema.Properties[field]
	}
	if fieldSchema == nil {
		return value, nil
	}
	var member any
	if err := json.Unmarshal([]byte(value), &member); err != nil {
		return "", fmt.Errorf("failed to unmarshal field %q: %w", field, err)
	}
	masked, err := document.Mask(member, fieldSchema, mask)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(masked)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked field %q: %w", field, err)
	}
	return string(out), nil
}
