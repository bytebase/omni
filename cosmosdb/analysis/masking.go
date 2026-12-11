package analysis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/bytebase/omni/document"
)

// NewMasking returns the masking of a request's queries, which masks a
// request of one query, by schema, that of the container the query reads.
func NewMasking(queries []*QueryAnalysis, schema *document.Schema) document.Masking {
	return &masking{queries: queries, schema: schema}
}

type masking struct {
	queries []*QueryAnalysis
	schema  *document.Schema
}

// Check refuses a query that tests a masked path before it runs, as its
// running time or error could tell the value.
func (m *masking) Check(context.Context) error {
	for _, a := range m.queries {
		if refusal := a.predicateRefusal(m.schema); refusal != nil {
			return refusal
		}
	}
	return nil
}

// MaskResult masks each result by the request's one query, a row holding one
// document.
func (m *masking) MaskResult(_ int, _ []string, rows [][]string, mask document.MaskFunc) error {
	if len(m.queries) != 1 {
		return errors.New("expected one span for CosmosDB")
	}
	a := m.queries[0]
	if refusal := a.predicateRefusal(m.schema); refusal != nil {
		return refusal
	}
	for _, row := range rows {
		if len(row) != 1 {
			continue
		}
		masked, err := a.MaskResult(row[0], m.schema, mask)
		if err != nil {
			return err
		}
		row[0] = masked
	}
	return nil
}

func (a *QueryAnalysis) predicateRefusal(schema *document.Schema) *document.Refusal {
	if path, tag := a.MaskedPredicate(schema); tag != "" {
		return &document.Refusal{Message: fmt.Sprintf("using masked path %q in WHERE clause is not allowed", path.String()), Condition: true}
	}
	return nil
}

// MaskedPredicate returns the first of the query's predicates whose path the
// schema tags, or that holds a tagged field, with the first tag on the path or
// else below it; it returns "" when none does.
func (a *QueryAnalysis) MaskedPredicate(schema *document.Schema) (FieldPath, string) {
	if a == nil {
		return nil, ""
	}
	for _, path := range a.Predicates {
		if tag := pathTag(path, schema); tag != "" {
			return path, tag
		}
	}
	return nil, ""
}

// MaskResult masks a document the query returns, value as the driver writes
// it, by the schema of the container it reads. A property the query projects
// is masked whole by the first of its source paths whose tag masks, or else
// walked by the schema of its first; any other property, as a SELECT * returns
// it, by the container's property of its name. A SELECT VALUE item, which has
// no name, is masked as a projected property is, and so is a document a
// SELECT * reads from anything but the container: a property, an array's
// items or a subquery. Any other value that is not
// an object is masked whole by the first source path of any projection whose
// tag masks. The analysis may be nil.
func (a *QueryAnalysis) MaskResult(value string, schema *document.Schema, mask document.MaskFunc) (string, error) {
	if value == "" || schema == nil {
		return value, nil
	}
	if a != nil && a.value != nil && len(nonEmpty(a.value.paths(nil))) > 0 {
		masked, err := maskValue(value, a.value, schema, mask)
		if err != nil {
			return "", fmt.Errorf("failed to mask scalar value: %v", err)
		}
		return masked, nil
	}
	if a != nil && a.star != nil && !(a.star.kind == leafShape && !slices.ContainsFunc(a.star.leaf, func(p FieldPath) bool { return len(p) > 1 })) {
		masked, err := maskValue(value, a.star, schema, mask)
		if err != nil {
			return "", fmt.Errorf("failed to mask document: %v", err)
		}
		return masked, nil
	}
	names, sourcePaths := a.sourcePaths()
	doc := map[string]any{}
	if err := document.Unmarshal(value, &doc); err != nil {
		masked, err := maskScalar(value, names, sourcePaths, schema, mask)
		if err != nil {
			return "", fmt.Errorf("failed to mask scalar value: %v", err)
		}
		return masked, nil
	}
	masked := make(map[string]any, len(doc))
	for key, member := range doc {
		var m any
		var err error
		if item := a.item(key); item != nil {
			m, err = maskShape(member, item, schema, mask)
		} else {
			m, err = maskProperty(key, member, sourcePaths[key], schema, mask)
		}
		if err != nil {
			return "", fmt.Errorf("failed to mask document: %v", err)
		}
		masked[key] = m
	}
	out, err := json.Marshal(masked)
	if err != nil {
		return "", fmt.Errorf("failed to marshal masked document: %v", err)
	}
	return string(out), nil
}

// item returns the shape of the projection named key, nil when the query
// projects none of that name or its value has no source.
func (a *QueryAnalysis) item(key string) *shape {
	if a == nil || a.items[key] == nil || len(nonEmpty(a.items[key].paths(nil))) == 0 {
		return nil
	}
	return a.items[key]
}

// sourcePaths returns the source paths of each property the query projects,
// by its name, and the names in the order the query first projects them.
func (a *QueryAnalysis) sourcePaths() ([]string, map[string][]FieldPath) {
	var names []string
	paths := map[string][]FieldPath{}
	if a == nil {
		return names, paths
	}
	for _, projection := range a.Projections {
		for _, path := range projection.SourcePaths {
			if len(path) == 0 {
				continue
			}
			if _, ok := paths[projection.Name]; !ok {
				names = append(names, projection.Name)
			}
			paths[projection.Name] = append(paths[projection.Name], path)
		}
	}
	return names, paths
}

func maskProperty(key string, value any, paths []FieldPath, schema *document.Schema, mask document.MaskFunc) (any, error) {
	if len(paths) > 0 {
		if masked, ok, err := maskByPaths(value, paths, schema, mask); ok || err != nil {
			return masked, err
		}
		o, _, defaultTag := schemaByPath(schema, documentPath(paths[0]))
		if len(paths) == 1 {
			return maskNode(value, o, defaultTag, mask)
		}
		if isScalar(value) && defaultTag == "" {
			for _, p := range paths[1:] {
				if _, _, dt := schemaByPath(schema, documentPath(p)); dt != "" {
					defaultTag = dt
					break
				}
			}
		}
		return document.Mask(value, withDefaultTag(o, defaultTag), mask)
	}
	o, tags, defaultTag := schemaByPath(schema, []step{{name: key}})
	if masked, ok, err := maskByTags(value, tags, mask); ok || err != nil {
		return masked, err
	}
	return maskNode(value, o, defaultTag, mask)
}

func isScalar(value any) bool {
	switch value.(type) {
	case map[string]any, []any:
		return false
	}
	return true
}

func isContainerSchema(o *document.Schema) bool {
	return o != nil && (o.Type == document.Object || o.Type == document.Array || len(o.Properties) > 0 || o.Items != nil)
}

func withDefaultTag(o *document.Schema, defaultTag string) *document.Schema {
	if defaultTag == "" {
		return o
	}
	if o == nil {
		return &document.Schema{DefaultTag: defaultTag}
	}
	if o.DefaultTag == defaultTag {
		return o
	}
	cp := *o
	cp.DefaultTag = defaultTag
	return &cp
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

func maskNode(value any, o *document.Schema, defaultTag string, mask document.MaskFunc) (any, error) {
	if isContainerSchema(o) && isScalar(value) {
		if tags := collectTags(o, defaultTag, nil); len(tags) > 0 {
			return maskDerived(value, tags, mask)
		}
	}
	return document.Mask(value, withDefaultTag(o, defaultTag), mask)
}

func maskOpaqueScalar(value any, paths []FieldPath, schema *document.Schema, mask document.MaskFunc) (any, error) {
	var tags []string
	for _, p := range paths {
		o, pathTags, defaultTag := schemaByPath(schema, documentPath(p))
		tags = append(tags, pathTags...)
		tags = collectTags(o, defaultTag, tags)
	}
	return maskDerived(value, tags, mask)
}

// maskDerived verifies that at least one source tag actually masks before
// promoting the derived value to document.DerivedTag, respecting Schema's rule
// that unrecognized tags act as untagged.
func maskDerived(value any, tags []string, mask document.MaskFunc) (any, error) {
	masked, ok, err := maskByTags(value, tags, mask)
	if !ok || err != nil {
		return masked, err
	}
	if derived, derivedOK, derivedErr := mask(document.DerivedTag, value); derivedOK || derivedErr != nil {
		return derived, derivedErr
	}
	return masked, nil
}

func collectTags(schema *document.Schema, defaultTag string, dst []string) []string {
	if schema == nil {
		return appendTag(dst, defaultTag)
	}
	if schema.Tag != "" {
		dst = append(dst, schema.Tag)
	}
	if schema.Items != nil {
		dst = collectTags(schema.Items, applyDefaultTag(schema.Items, defaultTag), dst)
	}
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		child := schema.Properties[name]
		dst = collectTags(child, applyDefaultTag(child, defaultTag), dst)
	}
	return appendTag(dst, defaultTag)
}

// maskByPaths masks value whole by the first of paths whose tag masks.
func maskByPaths(value any, paths []FieldPath, schema *document.Schema, mask document.MaskFunc) (any, bool, error) {
	for _, path := range paths {
		_, tags, _ := schemaByPath(schema, documentPath(path))
		if masked, ok, err := maskByTags(value, tags, mask); ok || err != nil {
			return masked, ok, err
		}
	}
	return value, false, nil
}

// maskByTags masks value whole by the first of tags that masks.
func maskByTags(value any, tags []string, mask document.MaskFunc) (any, bool, error) {
	for _, tag := range tags {
		if masked, ok, err := mask(tag, value); ok || err != nil {
			return masked, ok, err
		}
	}
	return value, false, nil
}

// maskValue masks the bare item a SELECT VALUE returns, leaving value as it
// is when it is not JSON.
func maskValue(value string, item *shape, schema *document.Schema, mask document.MaskFunc) (string, error) {
	var parsed any
	if document.Unmarshal(value, &parsed) != nil {
		return value, nil
	}
	before, err := json.Marshal(parsed)
	if err != nil {
		return "", err
	}
	masked, err := maskShape(parsed, item, schema, mask)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(masked)
	if err != nil {
		return "", err
	}
	// An object is written as MaskResult writes a document; any other value
	// is kept as the driver wrote it unless masked.
	if _, ok := parsed.(map[string]any); !ok && string(out) == string(before) {
		return value, nil
	}
	return string(out), nil
}

// maskShape masks a value of a known shape. A stored property is masked as
// a projected property is, by its source. Any other value is masked whole by
// the first of its sources whose tag masks, and else member by member: an
// object literal's by its own members, an array's elements each by every
// element any operand may supply, and a value that is one of several (??,
// ?:) or computed from several by that member of every operand. A scalar
// left over is masked as a projected property is, by all its sources.
func maskShape(value any, s *shape, schema *document.Schema, mask document.MaskFunc) (any, error) {
	paths := nonEmpty(s.paths(nil))
	if s.kind == leafShape && len(paths) <= 1 {
		if len(paths) == 0 {
			return value, nil
		}
		return maskProperty("", value, paths, schema, mask)
	}
	if s.kind == opaqueShape && isScalar(value) {
		return maskOpaqueScalar(value, paths, schema, mask)
	}
	if masked, ok, err := maskByPaths(value, paths, schema, mask); ok || err != nil {
		return masked, err
	}
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			masked, err := maskShape(child, memberOf(s, key), schema, mask)
			if err != nil {
				return nil, err
			}
			v[key] = masked
		}
		return v, nil
	case []any:
		element := elementOf(s)
		for i, child := range v {
			masked, err := maskShape(child, element, schema, mask)
			if err != nil {
				return nil, err
			}
			v[i] = masked
		}
		return v, nil
	}
	if len(paths) == 0 {
		return value, nil
	}
	if masked, ok, err := maskByPaths(value, everyLevel(paths, schema), schema, mask); ok || err != nil {
		return masked, err
	}
	// If every source path points to an untagged container holding tagged
	// fields, mask the unexpected scalar rather than returning plaintext.
	var firstTaggedNode *document.Schema
	var firstDefaultTag string
	allTaggedContainers := true
	for _, p := range paths {
		o, _, dt := schemaByPath(schema, documentPath(p))
		if isContainerSchema(o) && o.Tag == "" && firstTag(o, dt) != "" {
			if firstTaggedNode == nil {
				firstTaggedNode, firstDefaultTag = o, dt
			}
		} else {
			allTaggedContainers = false
			break
		}
	}
	if allTaggedContainers && firstTaggedNode != nil {
		return maskNode(value, firstTaggedNode, firstDefaultTag, mask)
	}
	return maskProperty("", value, paths, schema, mask)
}

// everyLevel returns paths, each followed by the paths of its items at every
// level its schema declares, for a scalar whose level in them is unknown: a
// computed value's, or a result shaped as no query returns.
func everyLevel(paths []FieldPath, schema *document.Schema) []FieldPath {
	var out []FieldPath
	for _, p := range paths {
		o, _, _ := schemaByPath(schema, documentPath(p))
		for {
			out = append(out, p)
			if o == nil || o.Type != document.Array || o.Items == nil {
				break
			}
			o, p = o.Items, extend(p, []Selector{itemStep()})
		}
	}
	return out
}

// operands returns the shapes a value of s may take its structure from:
// s itself, or each operand of a union or of a computed value, each once.
func operands(s *shape) []*shape {
	var out []*shape
	seen := map[*shape]bool{}
	stack := []*shape{s}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[n] {
			continue
		}
		seen[n] = true
		if n.kind == unionShape || n.kind == opaqueShape {
			for i := len(n.members) - 1; i >= 0; i-- {
				stack = append(stack, n.members[i])
			}
			continue
		}
		out = append(out, n)
	}
	return out
}

// memberOf is the shape of property key of a value of s: an object
// literal's member, and else that property of each source.
func memberOf(s *shape, key string) *shape {
	var members []*shape
	for _, o := range operands(s) {
		if o.kind == objectShape {
			if m := o.member(key); m != nil {
				members = append(members, m)
			}
			continue
		}
		var paths []FieldPath
		for _, p := range o.paths(nil) {
			paths = append(paths, extend(p, []Selector{ItemSelector(key)}))
		}
		members = append(members, leaf(paths))
	}
	return union(members)
}

// elementOf is the shape of an element of a value of s: any element of any
// operand, since a computed array (ARRAY_CONCAT, ARRAY_SLICE) may hold any of
// them anywhere: an array literal's, ARRAY(SELECT ...)'s one element, and each
// item of a stored array.
func elementOf(s *shape) *shape {
	var elements []*shape
	for _, o := range operands(s) {
		switch o.kind {
		case arrayShape:
			elements = append(elements, o.members...)
		case elementsShape:
			elements = append(elements, o.members[0])
		default:
			var paths []FieldPath
			for _, p := range o.paths(nil) {
				paths = append(paths, extend(p, []Selector{itemStep()}))
			}
			elements = append(elements, leaf(paths))
		}
	}
	return union(elements)
}

// nonEmpty returns the paths that select something.
func nonEmpty(paths []FieldPath) []FieldPath {
	var out []FieldPath
	for _, path := range paths {
		if len(path) > 0 {
			out = append(out, path)
		}
	}
	return out
}

// maskScalar masks a value that is not an object, leaving value as it is
// when no source path masks it or it is not JSON.
func maskScalar(value string, names []string, sourcePaths map[string][]FieldPath, schema *document.Schema, mask document.MaskFunc) (string, error) {
	var parsed any
	if err := document.Unmarshal(value, &parsed); err != nil {
		return value, nil
	}
	for _, name := range names {
		masked, ok, err := maskByPaths(parsed, everyLevel(sourcePaths[name], schema), schema, mask)
		if err != nil {
			return "", err
		}
		if !ok {
			continue
		}
		out, err := json.Marshal(masked)
		if err != nil {
			return "", err
		}
		return string(out), nil
	}
	return value, nil
}

// schemaByPath returns the schema a document path selects below the alias,
// the explicit tags that may mask it whole (root's, the schema's own, then
// ancestors innermost first), and the inherited DefaultTag at that path. A
// property of an array is its items' property. The schema is nil when it does
// not hold the path.
func schemaByPath(schema *document.Schema, steps []step) (*document.Schema, []string, string) {
	if schema == nil {
		return nil, nil, ""
	}
	var tags []string
	outer, defaultTag := walkPath(schema, steps, func(node *document.Schema) {
		tags = append(tags, node.Tag)
	})
	own := ""
	if len(tags) > 0 {
		own, tags = tags[len(tags)-1], tags[:len(tags)-1]
	}
	out := appendTag(appendTag(nil, schema.Tag), own)
	for i := len(tags) - 1; i >= 0; i-- {
		out = appendTag(out, tags[i])
	}
	return outer, out, defaultTag
}

// walkPath calls visit with each schema a document path passes below the
// root, a property's and then each item's its indexes step into, and returns
// the schema it selects (nil when the schema does not hold the path) along
// with the inherited DefaultTag at that point.
func walkPath(schema *document.Schema, steps []step, visit func(*document.Schema)) (*document.Schema, string) {
	current := schema
	defaultTag := applyDefaultTag(current, "")
	for _, step := range steps {
		if step.root {
			current, defaultTag = walkItems(current, step.items, defaultTag, visit)
			continue
		}
		for current.Type == document.Array && current.Items != nil {
			current = current.Items
			defaultTag = applyDefaultTag(current, defaultTag)
			visit(current)
		}
		child := current.Properties[step.name]
		if current.Type != document.Object || child == nil {
			return nil, defaultTag
		}
		current = child
		defaultTag = applyDefaultTag(current, defaultTag)
		visit(current)
		current, defaultTag = walkItems(current, step.items, defaultTag, visit)
	}
	return current, defaultTag
}

// walkItems steps into the items of schema levels times. An array the schema
// does not declare one holds values of the schema itself, as document.Mask
// reads it.
func walkItems(schema *document.Schema, levels int, defaultTag string, visit func(*document.Schema)) (*document.Schema, string) {
	for range levels {
		if schema.Type == document.Array && schema.Items != nil {
			schema = schema.Items
			defaultTag = applyDefaultTag(schema, defaultTag)
			visit(schema)
		}
	}
	return schema, defaultTag
}

func appendTag(tags []string, tag string) []string {
	if tag == "" {
		return tags
	}
	return append(tags, tag)
}

// pathTag returns the first tag on a field path below the alias it starts
// at, stepping into the items of an array an index or a property follows, or
// else the first tag or inherited DefaultTag of a field the path holds.
func pathTag(path FieldPath, schema *document.Schema) string {
	if path == nil || schema == nil {
		return ""
	}
	if schema.Tag != "" {
		return schema.Tag
	}
	tag := ""
	node, defaultTag := walkPath(schema, documentPath(path), func(node *document.Schema) {
		if tag == "" {
			tag = node.Tag
		}
	})
	if tag != "" {
		return tag
	}
	return firstTag(node, defaultTag)
}

// firstTag returns the first tag below schema (or inherited defaultTag), its
// items' before its properties' and those in name order; a comparison of the
// value it describes compares them.
func firstTag(schema *document.Schema, defaultTag string) string {
	if schema == nil {
		return defaultTag
	}
	if schema.Tag != "" {
		return schema.Tag
	}
	if schema.Items != nil {
		if tag := firstTag(schema.Items, applyDefaultTag(schema.Items, defaultTag)); tag != "" {
			return tag
		}
	}
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		child := schema.Properties[name]
		if tag := firstTag(child, applyDefaultTag(child, defaultTag)); tag != "" {
			return tag
		}
	}
	return defaultTag
}

// step is a property a field path selects, or the alias for root, and how
// many array levels its indexes, or an IN alias's items, step into below it.
type step struct {
	name  string
	root  bool
	items int
}

// documentPath returns the properties a field path selects below the alias
// it starts at, after the array levels its indexes step into on the alias
// itself.
func documentPath(path FieldPath) []step {
	var steps []step
	for i, selector := range path {
		if selector.IsArray() && i > 0 {
			steps[len(steps)-1].items++
			continue
		}
		steps = append(steps, step{name: selector.Name, root: i == 0})
	}
	if len(steps) == 0 {
		return nil
	}
	if steps[0].items > 0 {
		return steps
	}
	return steps[1:]
}
