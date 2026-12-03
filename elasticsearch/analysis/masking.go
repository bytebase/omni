package analysis

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/document"
	"github.com/bytebase/omni/metadata"
)

// Masking decides how the schemas of a database's tables mask its requests.
type Masking struct {
	db       *document.Database
	known    map[string]bool
	mappings map[string]fieldMapping
	masked   map[string]*document.Schema
}

// NewMasking returns the Masking of the requests run against db.
func NewMasking(db *document.Database) *Masking {
	m := &Masking{db: db, known: map[string]bool{}, mappings: map[string]fieldMapping{}, masked: map[string]*document.Schema{}}
	for _, schema := range db.Metadata.GetSchemas() {
		for _, table := range schema.GetTables() {
			m.known[table.GetName()] = true
			mapping := fieldMapping{}
			for _, column := range table.GetColumns() {
				mapping[column.GetName()] = column
			}
			m.mappings[table.GetName()] = mapping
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
	// TaggedField is the field Tag tags when it is not Field but one whose
	// values the engine serves under Field: an alias's path, a field that
	// copies into Field, or the field a multi-field indexes.
	TaggedField string
	// ScriptSort is set for a sort by a script.
	ScriptSort bool
	// RuntimeField is a runtime field of Table, whose script may read any
	// field, that the request's query, sort or fields parameter names.
	RuntimeField string
	// UnsyncedField is a field the request's query, sort or fields parameter
	// names that the synced mapping of Table does not hold: the mapping
	// changed since the database was synced, or the sync did not record
	// fields.
	UnsyncedField string
	// Table is the table of RuntimeField or UnsyncedField.
	Table string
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
	masked := slices.DeleteFunc(slices.Clone(tables), func(table string) bool { return m.masked[table] == nil })
	switch {
	case len(masked) == 0:
		return nil
	case a.API == APIBlocked:
		return &MaskingRefusal{}
	case len(a.BlockedFeatures) > 0:
		return &MaskingRefusal{Features: a.BlockedFeatures}
	case a.API == APIMaskGetSource && len(tables) > 1:
		return &MaskingRefusal{SourceTables: tables}
	}
	for _, table := range masked {
		if refusal := taggedPredicate(a.PredicateFields, m.masked[table], m.mappings[table]); refusal != nil {
			return refusal
		}
	}
	for _, scope := range a.fieldScopes() {
		scopeTables := masked
		if scope.targets != nil {
			read, _ := resolveTables(scope.targets, a.ExpandsHidden, m.db.Metadata)
			scopeTables = slices.DeleteFunc(read, func(table string) bool { return m.masked[table] == nil })
		}
		for _, table := range scopeTables {
			if refusal := scope.check(m.mappings[table]); refusal != nil {
				refusal.Table = table
				return refusal
			}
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
		return schemaMasker{schema: schema, mapping: m.mappings[table], table: table, mask: mask}, nil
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

// schemaMasker masks the documents of an index, the table's, by its schema: a
// _source by document.Mask, and a field's value by the first of the tags its
// path reaches in the table's mapping (fieldMapping.tags) that masks, each
// value an object or array holds on its own.
type schemaMasker struct {
	schema  *document.Schema
	mapping fieldMapping
	table   string
	mask    document.MaskFunc
}

func (m schemaMasker) Source(source any) (any, error) {
	return document.Mask(source, m.schema, m.mask)
}

func (m schemaMasker) Field(path string, value any) (any, error) {
	tags, _, err := m.mapping.tags(path, m.schema)
	if err != nil {
		if err.runtime {
			return nil, fmt.Errorf("the values of runtime field %q of %q %w", err.field, m.table, ErrUnmaskable)
		}
		return nil, fmt.Errorf("field %q is not in the synced mapping of %q, so its values %w; sync the database", err.field, m.table, ErrUnmaskable)
	}
	return maskLeaves(tags, value, m.mask)
}

func maskLeaves(tags []string, value any, mask document.MaskFunc) (any, error) {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			masked, err := maskLeaves(tags, child, mask)
			if err != nil {
				return nil, err
			}
			v[key] = masked
		}
	case []any:
		for i, child := range v {
			masked, err := maskLeaves(tags, child, mask)
			if err != nil {
				return nil, err
			}
			v[i] = masked
		}
	default:
		masked, _, err := maskByTags(tags, value, mask)
		return masked, err
	}
	return value, nil
}

// maskByTags masks value whole by the first of tags that masks.
func maskByTags(tags []string, value any, mask document.MaskFunc) (any, bool, error) {
	for _, tag := range tags {
		if masked, ok, err := mask(tag, value); ok || err != nil {
			return masked, ok, err
		}
	}
	return value, false, nil
}

// fieldTags returns the tags the schema gives on a dotted field path, from the
// root on, through the items of arrays; a field holding an array of tagged
// items has their tag, since a condition on it matches its items.
func fieldTags(path string, schema *document.Schema) []string {
	var tags []string
	current := schema
	collect := func() {
		for current != nil {
			if current.Tag != "" {
				tags = append(tags, current.Tag)
			}
			if current.Items == nil {
				return
			}
			current = current.Items
		}
	}
	collect()
	for part := range strings.SplitSeq(path, ".") {
		if current == nil {
			break
		}
		current = current.Properties[part]
		collect()
	}
	return tags
}

// fieldMapping is the fields a table's synced mapping holds, by their full
// dotted path, each as the column elasticsearch/driver's sync records it.
type fieldMapping map[string]*metadata.ColumnMetadata

// metadataFields are the fields Elasticsearch adds to every index, and the
// sort keys that sort by no field (_script aside), which no mapping lists.
var metadataFields = map[string]bool{
	"_id": true, "_index": true, "_routing": true, "_ignored": true, "_tier": true,
	"_source": true, "_seq_no": true, "_primary_term": true, "_version": true,
	"_doc_count": true, "_field_names": true, "_data_stream_timestamp": true,
	"_score": true, "_doc": true, "_shard_doc": true, "_geo_distance": true,
}

// fieldError names the field that keeps masking from telling what a name
// reads: a runtime field, whose script may read any field, or one the synced
// mapping does not hold.
type fieldError struct {
	field   string
	runtime bool
}

// sources returns the fields whose values the engine serves under name, name
// first: name itself and, recursively, each field its column derives from (an
// alias's path, the fields that copy into it, the field a multi-field
// indexes). A name the mapping does not hold below a field that is not an
// object, such as a geo_point's coordinates or a flattened field's key, is
// part of that field's value and reads what it reads; a metadata field reads
// itself.
func (m fieldMapping) sources(name string) ([]string, *fieldError) {
	var out []string
	seen := map[string]bool{}
	var visit func(path string) *fieldError
	visit = func(path string) *fieldError {
		if seen[path] {
			return nil
		}
		seen[path] = true
		out = append(out, path)
		column := m[path]
		if column == nil {
			if metadataFields[path] {
				return nil
			}
			if owner := m.owner(path); owner != "" {
				return visit(owner)
			}
			return &fieldError{field: path}
		}
		if column.GetGeneration() != nil {
			return &fieldError{field: path, runtime: true}
		}
		for _, source := range column.GetDerivedFrom() {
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
func (m fieldMapping) owner(path string) string {
	for i := strings.LastIndexByte(path, '.'); i > 0; i = strings.LastIndexByte(path[:i], '.') {
		column := m[path[:i]]
		if column == nil {
			continue
		}
		switch column.GetType() {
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
func (m fieldMapping) tags(name string, schema *document.Schema) ([]string, string, *fieldError) {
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

// fieldScope is fields a request names and the index expressions they are
// read on, nil for every table the request reads.
type fieldScope struct {
	targets               [][]string
	predicates, requested []string
	sorts                 []string
}

// fieldScopes returns each search's fields with the index expression it
// reads, when the request's searches line up with its targets: a search, or a
// multi-search whose every header has a body. Otherwise it returns every field
// the request names, read on every table it reads.
func (a *RequestAnalysis) fieldScopes() []fieldScope {
	if n := len(a.Searches); n > 0 && n == len(a.Targets) && n == len(a.SortFields) {
		scopes := make([]fieldScope, n)
		for i, search := range a.Searches {
			scopes[i] = fieldScope{targets: a.Targets[i : i+1], predicates: search.PredicateFields, requested: search.RequestedFields, sorts: a.SortFields[i]}
		}
		return scopes
	}
	return []fieldScope{{predicates: a.PredicateFields, requested: a.RequestedFields, sorts: slices.Concat(a.SortFields...)}}
}

// taggedPredicate returns the refusal of the first of fields a query tests
// that reaches a tag on a masked table, by the table's schema and mapping
// (fieldMapping.tags), nil when none does; a field the mapping cannot resolve
// is read by its own path. It checks a multi-search's fields on every table
// the request reads. A tag refuses whether or not it names a masking.
func taggedPredicate(fields []string, schema *document.Schema, mapping fieldMapping) *MaskingRefusal {
	for _, field := range fields {
		tags, tagged, err := mapping.tags(field, schema)
		if err != nil {
			tags, tagged = fieldTags(field, schema), field
		}
		if len(tags) > 0 {
			refusal := &MaskingRefusal{Field: field, Tag: tags[0]}
			if tagged != field {
				refusal.TaggedField = tagged
			}
			return refusal
		}
	}
	return nil
}

// check returns why masking cannot tell what the scope's fields read on a
// masked table, by the table's mapping, nil when it can: a field the query,
// sort or fields parameter names that is a runtime field or one the mapping
// does not hold. A pattern of the fields parameter is checked on each field
// of the mapping it matches.
func (scope fieldScope) check(mapping fieldMapping) *MaskingRefusal {
	refuse := func(err *fieldError) *MaskingRefusal {
		if err.runtime {
			return &MaskingRefusal{RuntimeField: err.field}
		}
		return &MaskingRefusal{UnsyncedField: err.field}
	}
	for _, field := range scope.predicates {
		if _, err := mapping.sources(field); err != nil {
			return refuse(err)
		}
	}
	for _, key := range scope.sorts {
		if key == "_script" {
			continue
		}
		if _, err := mapping.sources(key); err != nil {
			return refuse(err)
		}
	}
	for _, pattern := range scope.requested {
		if !strings.Contains(pattern, "*") {
			if _, err := mapping.sources(pattern); err != nil {
				return refuse(err)
			}
			continue
		}
		for _, path := range slices.Sorted(maps.Keys(mapping)) {
			if !wildcardMatch(pattern, path) {
				continue
			}
			if _, err := mapping.sources(path); err != nil {
				return refuse(err)
			}
		}
	}
	return nil
}

// maskSourceField masks the value of a document's top-level field a _source
// read (APIMaskGetSource) answers as a column, JSON-encoded, by the schema of
// the index it reads: by the tag of a document tagged whole, or else by the
// field's schema. A field the schema does not name is returned as it is.
func maskSourceField(field, value string, schema *document.Schema, mask document.MaskFunc) (string, error) {
	var tags []string
	var fieldSchema *document.Schema
	for schema != nil {
		if schema.Tag != "" {
			tags = append(tags, schema.Tag)
		}
		// document.Mask reads a document as one item of an array schema.
		if schema.Type != document.Array {
			fieldSchema = schema.Properties[field]
			break
		}
		schema = schema.Items
	}
	if len(tags) == 0 && fieldSchema == nil {
		return value, nil
	}
	var member any
	if err := unmarshalKeepingNumbers(value, &member); err != nil {
		return "", fmt.Errorf("failed to unmarshal field %q: %w", field, err)
	}
	masked, ok, err := maskByTags(tags, member, mask)
	if err == nil && !ok {
		masked, err = document.Mask(member, fieldSchema, mask)
	}
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(masked)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked field %q: %w", field, err)
	}
	return string(out), nil
}
