package analysis

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/document"
)

// Masking decides how the schemas of a database's tables mask its requests.
type Masking struct {
	db     *document.Database
	known  map[string]bool
	masked map[string]*document.Schema
}

// NewMasking returns the Masking of the requests run against db.
func NewMasking(db *document.Database) *Masking {
	m := &Masking{db: db, known: map[string]bool{}, masked: map[string]*document.Schema{}}
	for _, schema := range db.Metadata.GetSchemas() {
		for _, table := range schema.GetTables() {
			m.known[table.GetName()] = true
		}
	}
	for _, table := range db.Tables {
		if table.Schema.Tagged() {
			m.masked[table.Name] = table.Schema
		}
	}
	return m
}

// MaskingRefusal says why masking does not cover a request, by the one field
// set, or, when none is, because it uses an API masking does not cover
// (APIBlocked).
type MaskingRefusal struct {
	// Unresolved is the names of which nothing tells what they read.
	Unresolved []string
	// Features is the features used that masking does not cover.
	Features []BlockedFeature
	// SourceTables is the several tables a _source read may read.
	SourceTables []string
	// Field is a field the query tests that Tag tags.
	Field, Tag string
	// ScriptSort is set for a sort by a script.
	ScriptSort bool
}

// Check returns why masking does not cover a request, nil when it does, which
// is also the answer for a nil analysis and while no table has a tagged field.
// A name that reads no synced table is refused, since nothing tells whether it
// is masked; the rest is refused only on a masked table. A request it refuses
// is not to be run: an error or the time it takes could tell a masked value.
func (m *Masking) Check(a *RequestAnalysis) *MaskingRefusal {
	if len(m.masked) == 0 || a == nil || a.API == APIUnsupported {
		return nil
	}
	tables, unresolved := resolveTables(a.Targets, a.ExpandsHidden, m.db.Metadata)
	if len(unresolved) > 0 {
		return &MaskingRefusal{Unresolved: unresolved}
	}
	schemas := m.schemas(tables)
	switch {
	case len(schemas) == 0:
		return nil
	case a.API == APIBlocked:
		return &MaskingRefusal{}
	case len(a.BlockedFeatures) > 0:
		return &MaskingRefusal{Features: a.BlockedFeatures}
	case a.API == APIMaskGetSource && len(tables) > 1:
		return &MaskingRefusal{SourceTables: tables}
	}
	for _, schema := range schemas {
		if field, tag := a.maskedPredicate(schema); tag != "" {
			return &MaskingRefusal{Field: field, Tag: tag}
		}
	}
	if slices.ContainsFunc(a.SortFields, func(keys []string) bool { return slices.Contains(keys, "_script") }) {
		return &MaskingRefusal{ScriptSort: true}
	}
	return nil
}

// UnsyncedIndexError reports a document of an index that reads no synced
// table, so nothing tells whether it is masked.
type UnsyncedIndexError struct {
	Index string
}

func (e *UnsyncedIndexError) Error() string {
	return fmt.Sprintf("index %q is not synced", e.Index)
}

// MaskRow masks, in place, one row of the response to a request, as
// elasticsearch/driver answers with: a column per top-level key, each value
// JSON-encoded. A document is masked by the schema of the index it names in
// _index, and a _source read, which names none, by that of the one table it
// reads. An error leaves the row partly masked, not to be returned; it is an
// UnsyncedIndexError or wraps ErrUnmaskable for a row masking does not cover.
func (m *Masking) MaskRow(a *RequestAnalysis, columns, values []string, mask document.MaskFunc) error {
	if len(m.masked) == 0 || a == nil {
		return nil
	}
	if a.API == APIMaskGetSource {
		return m.maskSource(a, columns, values, mask)
	}
	return maskResponse(a.API, columns, values, a.SortFields, func(index string) (documentMasker, error) {
		table, ok := indexTable(index, func(name string) bool { return m.known[name] })
		if !ok {
			return nil, &UnsyncedIndexError{Index: index}
		}
		schema := m.masked[table]
		if schema == nil {
			return nil, nil
		}
		return schemaMasker{schema: schema, mask: mask}, nil
	})
}

// maskSource masks a _source read, whose columns are the document's top-level
// fields.
func (m *Masking) maskSource(a *RequestAnalysis, columns, values []string, mask document.MaskFunc) error {
	tables, _ := resolveTables(a.Targets, a.ExpandsHidden, m.db.Metadata)
	schemas := m.schemas(tables)
	if len(schemas) == 0 {
		return nil
	}
	for i, column := range columns {
		if i >= len(values) {
			break
		}
		if values[i] == "" {
			continue
		}
		if len(tables) != 1 {
			return fmt.Errorf("a _source read of %s cannot be masked", quoteNames(tables))
		}
		masked, err := maskSourceField(column, values[i], schemas[0], mask)
		if err != nil {
			return err
		}
		values[i] = masked
	}
	return nil
}

// schemas returns the schemas of the masked ones of tables.
func (m *Masking) schemas(tables []string) []*document.Schema {
	var schemas []*document.Schema
	for _, table := range tables {
		if schema := m.masked[table]; schema != nil {
			schemas = append(schemas, schema)
		}
	}
	return schemas
}

func quoteNames(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = fmt.Sprintf("%q", name)
	}
	return strings.Join(quoted, ", ")
}

// schemaMasker masks an index's documents by its schema: a _source by
// document.Mask, and a field's value by the tag fieldTag gives its path, each
// value an object or array holds on its own.
type schemaMasker struct {
	schema *document.Schema
	mask   document.MaskFunc
}

func (m schemaMasker) Source(source any) (any, error) {
	return document.Mask(source, m.schema, m.mask)
}

func (m schemaMasker) Field(path string, value any) (any, error) {
	tag := fieldTag(path, m.schema)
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

// fieldTag returns the first tag the schema gives on a dotted field path,
// through the items of arrays; a field holding an array of tagged items has
// their tag, since a condition on it matches its items. It returns "" when
// the schema does not tag the path.
func fieldTag(path string, schema *document.Schema) string {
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

// maskedPredicate returns the first of the fields the request's query tests
// that the schema tags, by fieldTag, and its tag; both are "" when none is.
func (a *RequestAnalysis) maskedPredicate(schema *document.Schema) (string, string) {
	if schema == nil {
		return "", ""
	}
	for _, field := range a.PredicateFields {
		if tag := fieldTag(field, schema); tag != "" {
			return field, tag
		}
	}
	return "", ""
}

// maskSourceField masks the value of a document's top-level field a _source
// read (APIMaskGetSource) answers as a column, JSON-encoded, by the schema of
// the index it reads: by the tag of a document tagged whole, or else by the
// field's schema. A field the schema does not name is returned as it is.
func maskSourceField(field, value string, schema *document.Schema, mask document.MaskFunc) (string, error) {
	// document.Mask reads a document as one item of an array schema.
	for schema != nil && schema.Tag == "" && schema.Type == document.Array {
		schema = schema.Items
	}
	if schema == nil {
		return value, nil
	}
	fieldSchema, decode := schema.Properties[field], func(text string, v any) error { return json.Unmarshal([]byte(text), v) }
	if schema.Tag != "" {
		// A tag nothing masks leaves a number's digits.
		fieldSchema, decode = schema, unmarshalKeepingNumbers
	}
	if fieldSchema == nil {
		return value, nil
	}
	var member any
	if err := decode(value, &member); err != nil {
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
