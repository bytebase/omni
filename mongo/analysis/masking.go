package analysis

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/document"
)

// Maskable reports whether masking can find every field of the documents a
// read returns by the schemas of the collections it reads: a find or findOne
// whose projection only includes or excludes fields, or an aggregate whose
// stages keep each field where its collection holds it, apart from the
// documents each join adds.
func (a *StatementAnalysis) Maskable() bool {
	switch a.Operation {
	case OpFind, OpFindOne, OpAggregate:
		return a.UnsupportedStage == ""
	default:
		return false
	}
}

// MaskedReads returns, for a maskable read, the reads whose documents its
// result holds where masking finds them: its collection's documents
// themselves, and those of each collection a $lookup or $graphLookup joins,
// an array at the top-level field its "as" names. A join into a dotted "as"
// nests that array, so it is not among them. Each Database is "", the one
// the statement runs in.
func (a *StatementAnalysis) MaskedReads() []Namespace {
	if !a.Maskable() {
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

// ResultSchema returns the schema of the documents a maskable read returns:
// source, its collection's, with the documents of each join an array at the
// field its "as" names, by joined[i] for Joins[i]. A source with no schema
// starts from an empty one, so its joins are still masked; a source the
// schema tags whole stays as it is, and a join whose schema is nil is left
// out.
func (a *StatementAnalysis) ResultSchema(source *document.Schema, joined []*document.Schema) *document.Schema {
	return withJoins(source, a.Joins, joined)
}

func withJoins(source *document.Schema, joins []JoinInfo, joined []*document.Schema) *document.Schema {
	joined = joined[:min(len(joins), len(joined))]
	if !slices.ContainsFunc(joined, func(s *document.Schema) bool { return s != nil }) || (source != nil && source.Tag != "") {
		return source
	}
	properties := map[string]*document.Schema{}
	if source != nil {
		maps.Copy(properties, source.Properties)
	}
	for i, schema := range joined {
		if schema != nil {
			properties[joins[i].AsField] = &document.Schema{Type: document.Array, Items: schema}
		}
	}
	return &document.Schema{Type: document.Object, Properties: properties}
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

// MaskedCondition returns the first condition of a maskable read that tests
// a tagged field, by the schemas ResultSchema takes, or nil. Each condition
// is placed in the document it tests, which holds the joins before it. A
// condition on a field holding a tagged field compares that field too, and
// an OpaquePredicate may test any field of a document with a tagged one.
func (a *StatementAnalysis) MaskedCondition(source *document.Schema, joined []*document.Schema) *MaskedCondition {
	if a.OpaquePredicate != "" && a.ResultSchema(source, joined).Tagged() {
		return &MaskedCondition{Path: a.OpaquePredicate, Opaque: true}
	}
	for _, predicate := range a.Predicates {
		schema := withJoins(source, a.Joins, joined[:min(predicate.Joins, len(joined))])
		tag, node := schemaAt(predicate.Path, schema)
		if tag != "" {
			return &MaskedCondition{Path: predicate.Path, Field: predicate.Path, Tag: tag}
		}
		if field, tag := firstTagged(node, predicate.Path); field != "" {
			return &MaskedCondition{Path: predicate.Path, Field: field, Tag: tag}
		}
	}
	return nil
}

// schemaAt walks a dotted path through the schema, stepping into arrays as
// MongoDB does, a number step indexing one. It returns the first tag on the
// way, or else the schema of the field the path names; both are empty when
// the schema does not hold the path.
func schemaAt(path string, schema *document.Schema) (string, *document.Schema) {
	current := schema
	for part := range strings.SplitSeq(path, ".") {
		inArray := false
		for current != nil && current.Tag == "" && current.Items != nil {
			current = current.Items
			inArray = true
		}
		if current != nil && current.Tag != "" {
			return current.Tag, nil
		}
		var child *document.Schema
		ok := false
		if current != nil {
			child, ok = current.Properties[part]
		}
		if !ok {
			if _, err := strconv.Atoi(part); err == nil && inArray {
				continue
			}
			return "", nil
		}
		current = child
	}
	for current != nil && current.Tag == "" && current.Items != nil {
		current = current.Items
	}
	if current == nil {
		return "", nil
	}
	return current.Tag, current
}

// firstTagged returns the path and tag of the first field below schema, at
// path, that has a tag, in name order.
func firstTagged(schema *document.Schema, path string) (string, string) {
	for schema != nil && schema.Tag == "" && schema.Items != nil {
		schema = schema.Items
	}
	if schema == nil {
		return "", ""
	}
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		child := schema.Properties[name]
		if child != nil && child.Tag != "" {
			return path + "." + name, child.Tag
		}
		if field, tag := firstTagged(child, path+"."+name); field != "" {
			return field, tag
		}
	}
	return "", ""
}
