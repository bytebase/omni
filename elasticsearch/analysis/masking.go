package analysis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/document"
)

// Masking decides how the schemas of a database's tables mask its requests.
type Masking struct {
	db      *document.Database
	known   map[string]bool
	masked  map[string]*document.Schema
	checked map[string]bool
}

// NewMasking returns the Masking of the requests run against db.
func NewMasking(db *document.Database) *Masking {
	m := &Masking{
		db:      db,
		known:   map[string]bool{},
		masked:  map[string]*document.Schema{},
		checked: map[string]bool{},
	}
	for _, schema := range db.Metadata.GetSchemas() {
		for _, table := range schema.GetTables() {
			m.known[table.GetName()] = true
		}
	}
	for _, table := range db.Tables {
		if m.checked[table.Name] {
			continue
		}
		m.checked[table.Name] = true
		if table.Schema.Tagged() {
			m.masked[table.Name] = table.Schema
		}
	}
	return m
}

func (m *Masking) hasMasking() bool {
	return len(m.masked) > 0 || m.db.Default != nil
}

// tableSchema returns the tagged schema for table, consulting db.Default once
// for tables not listed in db.Tables.
func (m *Masking) tableSchema(table string) (*document.Schema, error) {
	if s, ok := m.masked[table]; ok {
		return s, nil
	}
	if m.checked[table] || m.db.Default == nil {
		return nil, nil
	}
	s, err := m.db.Default(table)
	if err != nil {
		return nil, err
	}
	m.checked[table] = true
	if s.Tagged() {
		m.masked[table] = s
		return s, nil
	}
	return nil, nil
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
	// Table is the table of RuntimeField.
	Table string
	// MissingMapping is a masked table the request names fields of whose
	// mapping Check was not given.
	MissingMapping string
	// SchemaError is the error Database.Default returned when resolving a table.
	SchemaError error
}

// TablesNeedingMapping returns the masked tables whose field mappings Check
// and MaskRow need for a request: those it reads, unless Check refuses it
// whatever their fields. It is nil when the request reads no masked table,
// and for a write or a _source read, whose answers name no field.
func (m *Masking) TablesNeedingMapping(a *RequestAnalysis) []string {
	masked, _ := m.tablesNeedingMapping(a)
	return masked
}

func (m *Masking) tablesNeedingMapping(a *RequestAnalysis) ([]string, error) {
	if a == nil || a.API == APIMaskWrite || a.API == APIMaskGetSource {
		return nil, nil
	}
	masked, _, err := m.readMasked(a)
	return masked, err
}

// readMasked returns the masked tables a request reads, or the refusal of a
// request that reads one and that masking does not cover whatever their
// fields; neither when it reads none.
func (m *Masking) readMasked(a *RequestAnalysis) ([]string, *MaskingRefusal, error) {
	if !m.hasMasking() || a == nil || a.API == APIUnsupported {
		return nil, nil, nil
	}
	tables, unresolved := resolveTables(a.Targets, a.ExpandsHidden, m.db.Metadata)
	if len(unresolved) > 0 {
		return nil, &MaskingRefusal{Unresolved: unresolved}, nil
	}
	var masked []string
	for _, table := range tables {
		s, err := m.tableSchema(table)
		if err != nil {
			return nil, nil, err
		}
		if s != nil {
			masked = append(masked, table)
		}
	}
	switch {
	case len(masked) == 0:
		return nil, nil, nil
	case a.API == APIBlocked:
		return nil, &MaskingRefusal{}, nil
	case len(a.BlockedFeatures) > 0:
		return nil, &MaskingRefusal{Features: a.BlockedFeatures}, nil
	case a.API == APIMaskGetSource && len(tables) > 1:
		return nil, &MaskingRefusal{SourceTables: tables}, nil
	}
	return masked, nil, nil
}

// Check returns why masking does not cover a request, nil when it does, which
// is also the answer for a nil analysis and while no table has a tagged field.
// A name that reads no synced table is refused, since nothing tells whether it
// is masked; the rest is refused only on a masked table. mappings holds the
// field mapping of each table TablesNeedingMapping names, read for this
// request. A request it refuses is not to be run: an error or the time it
// takes could tell a masked value.
func (m *Masking) Check(a *RequestAnalysis, mappings Mappings) *MaskingRefusal {
	refusal, err := m.check(a, mappings)
	if err != nil {
		return &MaskingRefusal{SchemaError: err}
	}
	return refusal
}

func (m *Masking) check(a *RequestAnalysis, mappings Mappings) (*MaskingRefusal, error) {
	masked, refusal, err := m.readMasked(a)
	if err != nil {
		return nil, err
	}
	if len(masked) == 0 {
		return refusal, nil
	}
	for _, table := range masked {
		if refusal := taggedPredicate(a.PredicateFields, m.masked[table], mappings[table]); refusal != nil {
			return refusal, nil
		}
	}
	for _, scope := range a.fieldScopes() {
		scopeTables := masked
		if scope.targets != nil {
			read, _ := resolveTables(scope.targets, a.ExpandsHidden, m.db.Metadata)
			scopeTables = nil
			for _, table := range read {
				s, err := m.tableSchema(table)
				if err != nil {
					return nil, err
				}
				if s != nil {
					scopeTables = append(scopeTables, table)
				}
			}
		}
		for _, table := range scopeTables {
			if refusal := scope.check(table, mappings[table]); refusal != nil {
				return refusal, nil
			}
		}
	}
	if slices.ContainsFunc(a.SortFields, func(keys []string) bool { return slices.Contains(keys, "_script") }) {
		return &MaskingRefusal{ScriptSort: true}, nil
	}
	return nil, nil
}

// Requests returns the masking of a request's statements, their analyses in
// order, by the field mappings Check reads from reader, whose errors it
// returns as they are.
func (m *Masking) Requests(requests []*RequestAnalysis, reader document.MappingReader) document.Masking {
	return &requestsMasking{masking: m, requests: requests, reader: reader}
}

type requestsMasking struct {
	masking  *Masking
	requests []*RequestAnalysis
	reader   document.MappingReader
	// mappings is, per request, the field mappings Check read for it.
	mappings []Mappings
}

// Check reads the mappings of the masked tables each request reads, afresh,
// and checks the request by them.
func (r *requestsMasking) Check(ctx context.Context) error {
	r.mappings = nil
	for _, a := range r.requests {
		var mappings Mappings
		tables, err := r.masking.tablesNeedingMapping(a)
		if err != nil {
			return err
		}
		if len(tables) > 0 {
			if mappings, err = r.reader.FieldMappings(ctx, tables); err != nil {
				return err
			}
		}
		refusal, err := r.masking.check(a, mappings)
		if err != nil {
			return err
		}
		if refusal != nil {
			return refusal.refusal()
		}
		r.mappings = append(r.mappings, mappings)
	}
	return nil
}

func (r *requestsMasking) MaskResult(i int, columns []string, rows [][]string, mask document.MaskFunc) error {
	if i >= len(r.requests) {
		return nil
	}
	var mappings Mappings
	if i < len(r.mappings) {
		mappings = r.mappings[i]
	}
	for _, row := range rows {
		err := r.masking.MaskRow(r.requests[i], mappings, columns, row, mask)
		var refusal *document.Refusal
		switch {
		case errors.As(err, &refusal):
			return refusal
		case errors.Is(err, ErrUnmaskable):
			return &document.Refusal{Message: err.Error()}
		case err != nil:
			return fmt.Errorf("failed to mask ES response: %w", err)
		}
	}
	return nil
}

// refusal returns the refusal for the user.
func (r *MaskingRefusal) refusal() *document.Refusal {
	switch {
	case len(r.Unresolved) > 0:
		return &document.Refusal{Message: fmt.Sprintf("cannot tell which indices %s read when data masking is configured; name synced indices, aliases or data streams, or sync the database", quoteNames(r.Unresolved))}
	case len(r.Features) > 0:
		names := make([]string, 0, len(r.Features))
		for _, f := range r.Features {
			names = append(names, blockedFeatureNames[f])
		}
		return &document.Refusal{Message: "the following features are not supported when data masking is configured: " + strings.Join(names, ", ")}
	case len(r.SourceTables) > 0:
		return &document.Refusal{Message: fmt.Sprintf("a _source read of %s is not supported when data masking is configured; name one index", quoteNames(r.SourceTables))}
	case r.Tag != "" && r.TaggedField != "":
		return &document.Refusal{Message: fmt.Sprintf("using field %q, which holds masked field %q, in query predicate is not allowed", r.Field, r.TaggedField), Condition: true}
	case r.Tag != "":
		return &document.Refusal{Message: fmt.Sprintf("using masked field %q in query predicate is not allowed", r.Field), Condition: true}
	case r.ScriptSort:
		return &document.Refusal{Message: fmt.Sprintf("the values of a script sort %v; sort by fields", ErrUnmaskable), Condition: true}
	case r.RuntimeField != "":
		return &document.Refusal{Message: fmt.Sprintf("using runtime field %q of index %q in a query, sort or fields parameter is not allowed when data masking is configured: its script may read masked fields", r.RuntimeField, r.Table), Condition: true}
	case r.MissingMapping != "":
		return &document.Refusal{Message: fmt.Sprintf("the field mapping of index %q, which has data masking configured, was not read", r.MissingMapping)}
	case r.SchemaError != nil:
		return &document.Refusal{Message: fmt.Sprintf("cannot check data masking rules: %v", r.SchemaError)}
	}
	return &document.Refusal{Message: "this Elasticsearch API is not supported when data masking is configured on the target index"}
}

// MaskRow masks, in place, one row of the response to a request, as
// elasticsearch/driver answers with: a column per top-level key, each value
// JSON-encoded. A document is masked by the schema of the index it names in
// _index, and a _source read, which names none, by that of the one table it
// reads. A field a document names is masked through mappings, those Check
// was given. An error leaves the row partly masked, not to be returned; it is
// a *document.Refusal for a document of an index that reads no synced table,
// so nothing tells whether it is masked, or wraps ErrUnmaskable for a row
// masking does not cover.
func (m *Masking) MaskRow(a *RequestAnalysis, mappings Mappings, columns, values []string, mask document.MaskFunc) error {
	if !m.hasMasking() || a == nil {
		return nil
	}
	if a.API == APIMaskGetSource {
		return m.maskSource(a, columns, values, mask)
	}
	return maskResponse(a.API, columns, values, a.SortFields, func(index string) (documentMasker, error) {
		table, ok := indexTable(index, func(name string) bool { return m.known[name] })
		if !ok {
			return nil, &document.Refusal{Message: fmt.Sprintf("the result holds documents of index %q, which is not synced, and data masking is configured; sync the database and run the query again", index)}
		}
		schema, err := m.tableSchema(table)
		if err != nil {
			return nil, err
		}
		if schema == nil {
			return nil, nil
		}
		return schemaMasker{schema: schema, mapping: mappings[table], table: table, mask: mask}, nil
	})
}

// maskSource masks a _source read, whose columns are the document's top-level
// fields.
func (m *Masking) maskSource(a *RequestAnalysis, columns, values []string, mask document.MaskFunc) error {
	tables, unresolved := resolveTables(a.Targets, a.ExpandsHidden, m.db.Metadata)
	if len(unresolved) > 0 {
		return (&MaskingRefusal{Unresolved: unresolved}).refusal()
	}
	schemas, err := m.schemas(tables)
	if err != nil {
		return err
	}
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
func (m *Masking) schemas(tables []string) ([]*document.Schema, error) {
	var schemas []*document.Schema
	for _, table := range tables {
		schema, err := m.tableSchema(table)
		if err != nil {
			return nil, err
		}
		if schema != nil {
			schemas = append(schemas, schema)
		}
	}
	return schemas, nil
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
// path reaches in the table's mapping (mappedTags) that masks, each
// value an object or array holds on its own.
type schemaMasker struct {
	schema  *document.Schema
	mapping FieldMapping
	table   string
	mask    document.MaskFunc
}

func (m schemaMasker) Source(source any) (any, error) {
	return document.Mask(source, m.schema, m.mask)
}

func (m schemaMasker) Field(path string, value any) (any, error) {
	tags, _, err := mappedTags(m.mapping, path, m.schema)
	if err != nil {
		if err.runtime {
			return nil, fmt.Errorf("the values of runtime field %q of %q %w", err.field, m.table, ErrUnmaskable)
		}
		return nil, fmt.Errorf("field %q is not in the mapping of %q read for the request, so its values %w; run the request again", err.field, m.table, ErrUnmaskable)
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
// items has their tag, since a condition on it matches its items. An inherited
// DefaultTag is appended last unless cleared by Exempt.
func fieldTags(path string, schema *document.Schema) []string {
	var tags []string
	current := schema
	defaultTag := ""
	apply := func(s *document.Schema) {
		if s == nil {
			return
		}
		if s.Exempt {
			defaultTag = ""
		}
		if s.DefaultTag != "" {
			defaultTag = s.DefaultTag
		}
	}
	collect := func() {
		for current != nil {
			apply(current)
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
	if path != "" {
		for part := range strings.SplitSeq(path, ".") {
			if current == nil {
				break
			}
			current = current.Properties[part]
			collect()
		}
	}
	if defaultTag != "" {
		tags = append(tags, defaultTag)
	}
	return tags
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
// (mappedTags), nil when none does; a field the mapping cannot resolve
// is read by its own path. It checks a multi-search's fields on every table
// the request reads. A tag refuses whether or not it names a masking.
func taggedPredicate(fields []string, schema *document.Schema, mapping FieldMapping) *MaskingRefusal {
	for _, field := range fields {
		tags, tagged, err := mappedTags(mapping, field, schema)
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
// masked table, by the table's mapping, nil when it can: a runtime field the
// query, sort or fields parameter names, a pattern of the fields parameter
// that matches one, or fields named on a table whose mapping is missing. A
// field the mapping does not hold is not in the index and reads nothing.
func (scope fieldScope) check(table string, mapping FieldMapping) *MaskingRefusal {
	names := slices.Concat(scope.predicates, slices.DeleteFunc(slices.Clone(scope.sorts), func(key string) bool { return key == "_script" }))
	for _, pattern := range scope.requested {
		if !strings.Contains(pattern, "*") {
			names = append(names, pattern)
			continue
		}
		for _, path := range slices.Sorted(maps.Keys(mapping)) {
			if wildcardMatch(pattern, path) {
				names = append(names, path)
			}
		}
	}
	if mapping == nil && (len(names) > 0 || len(scope.requested) > 0) {
		return &MaskingRefusal{MissingMapping: table}
	}
	for _, name := range names {
		if _, err := mappedSources(mapping, name); err != nil && err.runtime {
			return &MaskingRefusal{RuntimeField: err.field, Table: table}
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
	defaultTag := ""
	for schema != nil {
		if schema.Exempt {
			defaultTag = ""
		}
		if schema.DefaultTag != "" {
			defaultTag = schema.DefaultTag
		}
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
	if len(tags) == 0 && fieldSchema == nil && defaultTag == "" {
		return value, nil
	}
	var member any
	if err := unmarshalKeepingNumbers(value, &member); err != nil {
		return "", fmt.Errorf("failed to unmarshal field %q: %w", field, err)
	}
	masked, ok, err := maskByTags(tags, member, mask)
	if err == nil && !ok {
		target := fieldSchema
		if defaultTag != "" {
			if target == nil {
				target = &document.Schema{DefaultTag: defaultTag}
			} else if !target.Exempt && target.DefaultTag == "" {
				cp := *target
				cp.DefaultTag = defaultTag
				target = &cp
			}
		}
		masked, err = document.Mask(member, target, mask)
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
