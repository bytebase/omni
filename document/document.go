// Package document walks the JSON documents a document database (MongoDB,
// Cosmos DB, Elasticsearch) returns against a Schema that tags the fields to
// mask. The engines' analysis packages place a result's documents and a
// request's conditions on it; the caller supplies the schema and the masking.
package document

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bytebase/omni/metadata"
)

// Type is what a Schema declares a value to be, as far as a walk reads it.
type Type int

const (
	// Other is any type but an object or an array, or none.
	Other Type = iota
	// Object is a JSON object.
	Object
	// Array is a JSON array.
	Array
)

// DerivedTag marks values computed or derived from masked sources (such as
// SUBSTRING or ToString over a masked field) so callers can apply a full mask
// instead of a partial semantic-type masker. When a MaskFunc reports false for
// DerivedTag, callers fall back to the source tag.
const DerivedTag = "__omni_derived__"

// Schema describes a document's fields and tags those to mask.
type Schema struct {
	Type Type
	// Properties holds an object's fields by name; nil when the schema
	// declares none.
	Properties map[string]*Schema
	// Items describes an array's items; nil when the schema declares none, so
	// an array is then a list of values of the schema itself.
	Items *Schema
	// Tag names how a value is masked, "" for none. A value its tag masks is
	// masked whole: no walk enters it. One whose tag names no masking is masked
	// by what the schema declares below it, as if untagged.
	Tag string
	// DefaultTag is inherited down through objects and arrays to mask scalar
	// leaves that have no Tag of their own, unless a descendant overrides it
	// with another DefaultTag or clears it with Exempt.
	DefaultTag string
	// Exempt clears any inherited DefaultTag for this node and its subtree.
	Exempt bool
}

// Database is what a sync stored of a database, its views among it, and the
// schemas of its tables (collections, containers or indices). The zero value
// is a database that is not synced.
type Database struct {
	Metadata *metadata.DatabaseSchemaMetadata
	Tables   []Table
	// Default returns the schema for a table not listed in Tables; nil means
	// unlisted tables have no schema.
	Default func(table string) (*Schema, error)
}

// Table is a table's schema, nil when it has none.
type Table struct {
	Name   string
	Schema *Schema
}

// Schema returns the schema of the first table of that name, nil when no
// table has the name.
func (d *Database) Schema(table string) *Schema {
	for _, t := range d.Tables {
		if t.Name == table {
			return t.Schema
		}
	}
	return nil
}

// SchemaFor returns the schema of the first table of that name in Tables (even
// when its Schema is nil), or calls Default if the table is not listed and
// Default is non-nil.
func (d *Database) SchemaFor(table string) (*Schema, error) {
	if d == nil {
		return nil, nil
	}
	for _, t := range d.Tables {
		if t.Name == table {
			return t.Schema, nil
		}
	}
	if d.Default != nil {
		return d.Default(table)
	}
	return nil, nil
}

// MaskFunc masks a value a schema tags with tag, or reports false when tag
// names no masking.
type MaskFunc func(tag string, value any) (any, bool, error)

// Masking masks the results of a request's statements, for a caller that
// knows no engine: each engine's analysis package builds one.
type Masking interface {
	// Check returns a *Refusal when masking does not cover one of the
	// statements, which are then not to be run: an error or the time one takes
	// could tell a masked value. Any other error is one of reading what masking
	// needs.
	Check(ctx context.Context) error
	// MaskResult masks, in place, the rows of the result of statement i, each a
	// value per column as the engine's driver writes it. A *Refusal answers the
	// statement in place of its rows.
	MaskResult(i int, columns []string, rows [][]string, mask MaskFunc) error
}

// Refusal says why masking does not cover a statement or its result, in a
// message for the user.
type Refusal struct {
	Message string
	// Condition is set for a statement that tests a masked value: the refusal
	// is the statement's answer rather than the request's error.
	Condition bool
}

func (r *Refusal) Error() string { return r.Message }

// Tagged reports whether s or any schema below it has a tag or default tag.
func (s *Schema) Tagged() bool {
	if s == nil {
		return false
	}
	if s.Tag != "" || s.DefaultTag != "" {
		return true
	}
	for _, child := range s.Properties {
		if child.Tagged() {
			return true
		}
	}
	return s.Items.Tagged()
}

// Mask masks value, as encoding/json decodes it into an any, by schema and
// returns it; objects and arrays are masked in place. A value whose schema is
// tagged is passed to mask whole, and when its tag names no masking, or it has
// none, an object's fields are masked by its Properties and an array's items
// by its Items, carrying DefaultTag down to scalar leaves unless a descendant
// overrides it with another DefaultTag or clears it with Exempt. An array
// schema's value that is not an array is one item, as an unwound field holds.
func Mask(value any, schema *Schema, mask MaskFunc) (any, error) {
	return maskWithDefault(value, schema, "", mask)
}

func maskWithDefault(value any, schema *Schema, defaultTag string, mask MaskFunc) (any, error) {
	if schema != nil {
		if schema.Exempt {
			defaultTag = ""
		}
		if schema.DefaultTag != "" {
			defaultTag = schema.DefaultTag
		}
		if schema.Tag != "" {
			if masked, ok, err := mask(schema.Tag, value); ok || err != nil {
				return masked, err
			}
		}
		if _, ok := value.([]any); !ok && schema.Type == Array {
			return maskWithDefault(value, schema.Items, defaultTag, mask)
		}
	} else if defaultTag == "" {
		return value, nil
	}
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			var childSchema *Schema
			if schema != nil {
				childSchema = schema.Properties[key]
			}
			if childSchema == nil && defaultTag == "" {
				continue
			}
			masked, err := maskWithDefault(child, childSchema, defaultTag, mask)
			if err != nil {
				return nil, err
			}
			v[key] = masked
		}
	case []any:
		var items *Schema
		if schema != nil {
			items = schema
			if schema.Items != nil {
				items = schema.Items
			}
		}
		if items == nil && defaultTag == "" {
			return value, nil
		}
		for i, item := range v {
			masked, err := maskWithDefault(item, items, defaultTag, mask)
			if err != nil {
				return nil, err
			}
			v[i] = masked
		}
	default:
		if defaultTag != "" {
			if masked, ok, err := mask(defaultTag, value); ok || err != nil {
				return masked, err
			}
		}
	}
	return value, nil
}

// Unmarshal decodes JSON text as json.Unmarshal does, but keeps each number's
// digits as a json.Number: a long past 2^53 read as a float64 would come back
// rounded.
func Unmarshal(text string, v any) error {
	if !json.Valid([]byte(text)) {
		return json.Unmarshal([]byte(text), v)
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	return decoder.Decode(v)
}

// MaskJSON decodes text, masks it by schema and encodes it again. It returns
// text as it is when text is empty or schema is nil.
func MaskJSON(text string, schema *Schema, mask MaskFunc) (string, error) {
	if text == "" || schema == nil {
		return text, nil
	}
	var value any
	if err := Unmarshal(text, &value); err != nil {
		return "", fmt.Errorf("failed to unmarshal document: %w", err)
	}
	masked, err := Mask(value, schema, mask)
	if err != nil {
		return "", fmt.Errorf("failed to mask document: %w", err)
	}
	out, err := json.Marshal(masked)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked document: %w", err)
	}
	return string(out), nil
}
