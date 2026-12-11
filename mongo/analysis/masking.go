package analysis

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/document"
)

// Masking decides how the schemas of an instance's databases mask the
// statements run in one of them.
type Masking struct {
	current string
	load    func(database string) (*document.Database, error)
	loaded  map[string]*document.Database
}

// NewMasking returns the Masking of the statements run in database current.
// load returns a database of the instance, and runs once per database. A
// view's definition is its options as ExpandViews reads them.
func NewMasking(current string, load func(database string) (*document.Database, error)) *Masking {
	return &Masking{current: current, load: load, loaded: map[string]*document.Database{}}
}

// MaskingRefusal says why masking does not cover a statement: for Read or
// Condition when one is set, or else because the statement reads a collection
// with a schema by an operation, a stage (UnsupportedStage) or a projection
// whose result masking cannot place.
type MaskingRefusal struct {
	// Read is a collection with a tagged field, its Database named, whose
	// documents masking cannot find in the result.
	Read *Namespace
	// Condition tests a tagged field, so a result would tell its value.
	Condition *MaskedCondition
}

// Check returns why masking does not cover a statement, nil when it does,
// which is also the answer for a nil analysis. A statement it refuses is not
// to be run: an error or the time it takes could tell a masked value.
func (m *Masking) Check(a *StatementAnalysis) (*MaskingRefusal, error) {
	if a == nil {
		return nil, nil
	}
	if a.Collection != "" {
		schema, err := m.schema(a.Collection)
		if err != nil {
			return nil, fmt.Errorf("failed to get object schema for collection %q: %w", a.Collection, err)
		}
		if schema != nil && !a.maskable() {
			return &MaskingRefusal{}, nil
		}
	}
	if read, err := m.uncoveredRead(a); err != nil {
		return nil, err
	} else if read != nil {
		return &MaskingRefusal{Read: read}, nil
	}
	if a.Collection == "" || !a.maskable() {
		return nil, nil
	}
	source, joined, err := m.schemas(a)
	if err != nil {
		return nil, err
	}
	if condition := a.maskedCondition(source, joined); condition != nil {
		return &MaskingRefusal{Condition: condition}, nil
	}
	return nil, nil
}

// ResultSchema returns the schema that masks the documents a statement
// returns, nil when nothing does.
func (m *Masking) ResultSchema(a *StatementAnalysis) (*document.Schema, error) {
	if a == nil || a.Collection == "" || !a.maskable() {
		return nil, nil
	}
	source, joined, err := m.schemas(a)
	if err != nil {
		return nil, err
	}
	return a.resultSchema(source, joined), nil
}

// Statements returns the masking of a request's statements, their analyses
// in order, nil for a statement that is not a read.
func (m *Masking) Statements(statements []*StatementAnalysis) document.Masking {
	return &statementsMasking{masking: m, statements: statements}
}

type statementsMasking struct {
	masking    *Masking
	statements []*StatementAnalysis
}

func (s *statementsMasking) Check(context.Context) error {
	for _, a := range s.statements {
		refusal, err := s.masking.Check(a)
		if err != nil {
			return err
		}
		if refusal != nil {
			return refusal.refusal(a)
		}
	}
	return nil
}

// MaskResult masks the document each row holds in its first column.
func (s *statementsMasking) MaskResult(i int, _ []string, rows [][]string, mask document.MaskFunc) error {
	if i >= len(s.statements) {
		return nil
	}
	schema, err := s.masking.ResultSchema(s.statements[i])
	if err != nil || schema == nil {
		return err
	}
	for _, row := range rows {
		if len(row) == 0 || row[0] == "" {
			continue
		}
		masked, err := document.MaskJSON(row[0], schema, mask)
		if err != nil {
			return fmt.Errorf("failed to mask MongoDB response: %w", err)
		}
		row[0] = masked
	}
	return nil
}

// refusal returns the refusal of statement a for the user.
func (r *MaskingRefusal) refusal(a *StatementAnalysis) *document.Refusal {
	if c := r.Condition; c != nil {
		message := fmt.Sprintf("using field %q, which holds masked field %q, in query predicate is not allowed", c.Path, c.Field)
		switch {
		case c.Opaque:
			message = fmt.Sprintf("using %q in query predicate is not allowed on a collection with data masking", c.Path)
		case c.Field == c.Path:
			message = fmt.Sprintf("using masked field %q in query predicate is not allowed", c.Path)
		}
		return &document.Refusal{Message: message, Condition: true}
	}
	switch {
	case r.Read != nil:
		return &document.Refusal{Message: fmt.Sprintf("the query reads collection %q of database %q, which has data masking, through a view, another database, $unionWith, $facet, a $lookup pipeline or a $lookup whose \"as\" is a dotted path; MongoDB dynamic masking supports reading it directly or joining it by localField and foreignField", r.Read.Collection, r.Read.Database)}
	case a.Operation == OpAggregate && a.UnsupportedStage != "":
		return &document.Refusal{Message: fmt.Sprintf("MongoDB aggregate() with stage %q on collection %q is not supported for dynamic masking. Supported operations are find(), findOne(), and aggregate() with shape-preserving stages only", a.UnsupportedStage, a.Collection)}
	case a.Operation == OpFind || a.Operation == OpFindOne:
		return &document.Refusal{Message: fmt.Sprintf("MongoDB %s() with a projection that computes a field on collection %q is not supported for dynamic masking. A projection may only include or exclude fields", a.MethodName, a.Collection)}
	}
	operation := a.MethodName
	if operation == "" {
		operation = "unknown"
	}
	return &document.Refusal{Message: fmt.Sprintf("MongoDB operation %q on collection %q is not supported for dynamic masking in this release. Supported operations are find() and findOne()", operation+"()", a.Collection)}
}

// uncoveredRead returns a read whose result may hold documents of a collection
// with a tagged field that masking does not find, which is any read of it but
// those maskedReads names; nil when there is none.
func (m *Masking) uncoveredRead(a *StatementAnalysis) (*Namespace, error) {
	covered := map[Namespace]int{}
	for _, read := range a.maskedReads() {
		covered[m.qualify(read)]++
	}
	for _, read := range a.Reads {
		read := m.qualify(read)
		var loadErr error
		expanded, err := ExpandViews([]Namespace{read}, func(ns Namespace) (string, bool) {
			db, err := m.database(ns.Database)
			if err != nil {
				loadErr = err
				return "", false
			}
			return viewDefinition(db, ns.Collection)
		})
		if loadErr != nil {
			return nil, loadErr
		}
		if err != nil {
			return &read, nil
		}
		for i, ns := range expanded {
			db, err := m.database(ns.Database)
			if err != nil {
				return nil, err
			}
			s, err := db.SchemaFor(ns.Collection)
			if err != nil {
				return nil, err
			}
			if !s.Tagged() {
				continue
			}
			// The read itself is covered once per place masking finds it; what
			// a view reads never is, since a view has no schema.
			if i == 0 && covered[ns] > 0 {
				covered[ns]--
				continue
			}
			return &ns, nil
		}
	}
	return nil, nil
}

// schemas returns the schemas of a maskable read's collection and of each
// collection it joins, in the order of its Joins.
func (m *Masking) schemas(a *StatementAnalysis) (*document.Schema, []*document.Schema, error) {
	source, err := m.schema(a.Collection)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get object schema for collection %q: %w", a.Collection, err)
	}
	var joined []*document.Schema
	for _, join := range a.Joins {
		schema, err := m.schema(join.Collection)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to get object schema for joined collection %q: %w", join.Collection, err)
		}
		joined = append(joined, schema)
	}
	return source, joined, nil
}

func (m *Masking) schema(collection string) (*document.Schema, error) {
	db, err := m.database(m.current)
	if err != nil {
		return nil, err
	}
	return db.SchemaFor(collection)
}

func (m *Masking) database(name string) (*document.Database, error) {
	if db, ok := m.loaded[name]; ok {
		return db, nil
	}
	db, err := m.load(name)
	if err != nil {
		return nil, err
	}
	m.loaded[name] = db
	return db, nil
}

func (m *Masking) qualify(ns Namespace) Namespace {
	if ns.Database == "" {
		ns.Database = m.current
	}
	return ns
}

// viewDefinition returns the definition of a database's view, false for a
// collection.
func viewDefinition(db *document.Database, name string) (string, bool) {
	definition, ok := "", false
	for _, schema := range db.Metadata.GetSchemas() {
		for _, view := range schema.GetViews() {
			if view.GetName() == name {
				definition, ok = view.GetDefinition(), true
			}
		}
	}
	return definition, ok
}

// maskable reports whether masking can find every field of the documents a
// read returns by the schemas of the collections it reads: a find or findOne
// whose projection only includes or excludes fields, or an aggregate whose
// stages keep each field where its collection holds it, apart from the
// documents each join adds.
func (a *StatementAnalysis) maskable() bool {
	switch a.Operation {
	case OpFind, OpFindOne, OpAggregate:
		return a.UnsupportedStage == ""
	default:
		return false
	}
}

// maskedReads returns, for a maskable read, the reads whose documents its
// result holds where masking finds them: its collection's documents
// themselves, and those of each collection a $lookup or $graphLookup joins,
// an array at the top-level field its "as" names. A join into a dotted "as"
// nests that array, so it is not among them. Each Database is "", the one
// the statement runs in.
func (a *StatementAnalysis) maskedReads() []Namespace {
	if !a.maskable() {
		return nil
	}
	reads := []Namespace{{Collection: a.Collection}}
	for _, join := range a.Joins {
		if !strings.Contains(join.AsField, ".") {
			reads = append(reads, Namespace{Collection: join.Collection})
		}
	}
	return reads
}

// resultSchema returns the schema of the documents a maskable read returns:
// source, its collection's, with the documents of each join an array at the
// field its "as" names, by joined[i] for Joins[i]. A source with no schema
// starts from an empty one, so its joins are still masked; a source the
// schema tags whole keeps its tag, one that is an array its items, and a join
// whose schema is nil is left out.
func (a *StatementAnalysis) resultSchema(source *document.Schema, joined []*document.Schema) *document.Schema {
	return withJoins(source, a.Joins, joined)
}

func withJoins(source *document.Schema, joins []JoinInfo, joined []*document.Schema) *document.Schema {
	return withJoinsInherited(source, "", joins, joined)
}

func withJoinsInherited(source *document.Schema, inheritedDefault string, joins []JoinInfo, joined []*document.Schema) *document.Schema {
	joined = joined[:min(len(joins), len(joined))]
	if len(joined) == 0 {
		return source
	}
	effectiveDefault := inheritedDefault
	if source != nil {
		if source.Exempt {
			effectiveDefault = ""
		}
		if source.DefaultTag != "" {
			effectiveDefault = source.DefaultTag
		}
	}
	if source != nil && source.Type == document.Array && source.Items != nil {
		items := withJoinsInherited(source.Items, effectiveDefault, joins, joined)
		if items == source.Items {
			return source
		}
		return &document.Schema{
			Type:       document.Array,
			Tag:        source.Tag,
			DefaultTag: source.DefaultTag,
			Exempt:     source.Exempt,
			Items:      items,
		}
	}
	if !slices.ContainsFunc(joined, func(s *document.Schema) bool { return s != nil }) && effectiveDefault == "" {
		return source
	}
	properties := map[string]*document.Schema{}
	tag, defaultTag, exempt := "", "", false
	if source != nil {
		maps.Copy(properties, source.Properties)
		tag = source.Tag
		defaultTag = source.DefaultTag
		exempt = source.Exempt
	}
	for i, schema := range joined {
		if schema != nil {
			itemSchema := schema
			if effectiveDefault != "" && schema.DefaultTag == "" && !schema.Exempt {
				cp := *schema
				cp.Exempt = true
				itemSchema = &cp
			}
			properties[joins[i].AsField] = &document.Schema{Type: document.Array, Items: itemSchema}
		} else if effectiveDefault != "" {
			properties[joins[i].AsField] = &document.Schema{Exempt: true}
		}
	}
	return &document.Schema{Type: document.Object, Tag: tag, DefaultTag: defaultTag, Exempt: exempt, Properties: properties}
}

// MaskedCondition is a condition of a read that tests a field a schema tags.
type MaskedCondition struct {
	// Path is the field the condition tests or, when Opaque, the
	// OpaquePredicate through which it may test any field.
	Path   string
	Opaque bool
	// Field is the tagged field, Path or a field Path holds, and Tag its tag;
	// both "" when Opaque.
	Field string
	Tag   string
}

// maskedCondition returns the first condition of a maskable read that tests
// a tagged field, by the schemas resultSchema takes, or nil. Each condition
// is placed in the document it tests, which holds the joins before it. A
// condition on a field holding a tagged field compares that field too, and
// an OpaquePredicate may test any field of a document with a tagged one.
func (a *StatementAnalysis) maskedCondition(source *document.Schema, joined []*document.Schema) *MaskedCondition {
	if a.OpaquePredicate != "" && a.resultSchema(source, joined).Tagged() {
		return &MaskedCondition{Path: a.OpaquePredicate, Opaque: true}
	}
	for _, predicate := range a.Predicates {
		schema := withJoins(source, a.Joins, joined[:min(predicate.Joins, len(joined))])
		tag, node, defaultTag := schemaAt(predicate.Path, schema)
		if tag != "" {
			return &MaskedCondition{Path: predicate.Path, Field: predicate.Path, Tag: tag}
		}
		if field, tag := firstTagged(node, predicate.Path, defaultTag); field != "" {
			return &MaskedCondition{Path: predicate.Path, Field: field, Tag: tag}
		}
	}
	return nil
}

func applyDefaultTag(s *document.Schema, defaultTag string) string {
	if s == nil {
		return defaultTag
	}
	if s.Exempt {
		defaultTag = ""
	}
	if s.DefaultTag != "" {
		defaultTag = s.DefaultTag
	}
	return defaultTag
}

// schemaAt walks a dotted path through the schema, stepping into arrays as
// MongoDB does, a number step indexing one. It returns the first tag on the
// way (or the inherited DefaultTag when the path is unlisted), or else the
// schema of the field the path names along with the inherited DefaultTag.
func schemaAt(path string, schema *document.Schema) (string, *document.Schema, string) {
	current := schema
	defaultTag := applyDefaultTag(current, "")
	for part := range strings.SplitSeq(path, ".") {
		inArray := false
		for current != nil && current.Tag == "" && current.Items != nil {
			current = current.Items
			defaultTag = applyDefaultTag(current, defaultTag)
			inArray = true
		}
		if current != nil && current.Tag != "" {
			return current.Tag, nil, defaultTag
		}
		var child *document.Schema
		if current != nil {
			child = current.Properties[part]
		}
		if child == nil {
			if _, err := strconv.Atoi(part); err == nil && inArray {
				continue
			}
			return defaultTag, nil, defaultTag
		}
		current = child
		defaultTag = applyDefaultTag(current, defaultTag)
	}
	for current != nil && current.Tag == "" && current.Items != nil {
		current = current.Items
		defaultTag = applyDefaultTag(current, defaultTag)
	}
	if current == nil {
		return defaultTag, nil, defaultTag
	}
	return current.Tag, current, defaultTag
}

// firstTagged returns the path and tag of the first field below schema, at
// path, that has a tag or inherits a defaultTag, in name order.
func firstTagged(schema *document.Schema, path, defaultTag string) (string, string) {
	for schema != nil && schema.Tag == "" && schema.Items != nil {
		schema = schema.Items
		defaultTag = applyDefaultTag(schema, defaultTag)
	}
	if schema == nil {
		if defaultTag != "" {
			return path, defaultTag
		}
		return "", ""
	}
	if schema.Tag != "" {
		return path, schema.Tag
	}
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		child := schema.Properties[name]
		if field, tag := firstTagged(child, path+"."+name, applyDefaultTag(child, defaultTag)); field != "" {
			return field, tag
		}
	}
	if defaultTag != "" {
		return path, defaultTag
	}
	return "", ""
}
