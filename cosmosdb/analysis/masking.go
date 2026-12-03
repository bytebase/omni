package analysis

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/bytebase/omni/document"
)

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
// SELECT * reads from a property or an array's items. Any other value that is not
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
	if a != nil && a.SelectStar && slices.ContainsFunc(a.StarPaths, func(p FieldPath) bool { return len(p) > 1 }) {
		masked, err := maskValue(value, leaf(a.StarPaths), schema, mask)
		if err != nil {
			return "", fmt.Errorf("failed to mask document: %v", err)
		}
		return masked, nil
	}
	names, sourcePaths := a.sourcePaths()
	doc := map[string]any{}
	if err := json.Unmarshal([]byte(value), &doc); err != nil {
		masked, err := maskScalar(value, names, sourcePaths, schema, mask)
		if err != nil {
			return "", fmt.Errorf("failed to mask scalar value: %v", err)
		}
		return masked, nil
	}
	masked := make(map[string]any, len(doc))
	for key, member := range doc {
		m, err := maskProperty(key, member, sourcePaths[key], schema, mask)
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
		o, _ := schemaByPath(schema, fieldNames(paths[0]))
		return document.Mask(value, o, mask)
	}
	o, tags := schemaByPath(schema, []string{key})
	if masked, ok, err := maskByTags(value, tags, mask); ok || err != nil {
		return masked, err
	}
	return document.Mask(value, o, mask)
}

// maskByPaths masks value whole by the first of paths whose tag masks.
func maskByPaths(value any, paths []FieldPath, schema *document.Schema, mask document.MaskFunc) (any, bool, error) {
	for _, path := range paths {
		_, tags := schemaByPath(schema, fieldNames(path))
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
	if json.Unmarshal([]byte(value), &parsed) != nil {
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

// maskShape masks a value of a known shape: an object or array literal's
// members each by its own shape, and any other value as a projected property
// is, by its sources.
func maskShape(value any, s *shape, schema *document.Schema, mask document.MaskFunc) (any, error) {
	switch v := value.(type) {
	case map[string]any:
		if s.kind == objectShape {
			for key, child := range v {
				if m := s.member(key); m != nil {
					masked, err := maskShape(child, m, schema, mask)
					if err != nil {
						return nil, err
					}
					v[key] = masked
				}
			}
			return v, nil
		}
	case []any:
		if s.kind == arrayShape && len(v) == len(s.members) {
			for i, child := range v {
				masked, err := maskShape(child, s.members[i], schema, mask)
				if err != nil {
					return nil, err
				}
				v[i] = masked
			}
			return v, nil
		}
	}
	paths := nonEmpty(s.paths(nil))
	if len(paths) == 0 {
		return value, nil
	}
	return maskProperty("", value, paths, schema, mask)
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
	if err := json.Unmarshal([]byte(value), &parsed); err != nil {
		return value, nil
	}
	for _, name := range names {
		masked, ok, err := maskByPaths(parsed, sourcePaths[name], schema, mask)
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

// schemaByPath returns the schema of the property names select below the
// alias and the tags that may mask it, in order: the root's, the schema's own,
// then those of the properties and items holding it, innermost first. It steps
// into the items of an array of objects, and the schema is nil when it does
// not hold the path.
func schemaByPath(schema *document.Schema, names []string) (*document.Schema, []string) {
	if schema == nil {
		return nil, nil
	}
	var holding []string
	outer, tag := schema, ""
	for _, name := range names {
		next, items := outer, ""
		if outer.Type == document.Array && outer.Items != nil {
			next, items = outer.Items, outer.Items.Tag
		}
		inner := next.Properties[name]
		if next.Type != document.Object || inner == nil {
			holding = appendTag(holding, items)
			outer = nil
			break
		}
		holding = appendTag(appendTag(holding, tag), items)
		outer, tag = inner, inner.Tag
	}
	tags := appendTag(appendTag(nil, schema.Tag), tag)
	for i := len(holding) - 1; i >= 0; i-- {
		tags = append(tags, holding[i])
	}
	return outer, tags
}

func appendTag(tags []string, tag string) []string {
	if tag == "" {
		return tags
	}
	return append(tags, tag)
}

// pathTag returns the first tag on a field path below the alias it starts
// at, stepping into the items of an array an index or a property follows, or
// else the first tag of a field the path holds.
func pathTag(path FieldPath, schema *document.Schema) string {
	steps := documentPath(path)
	if path == nil || schema == nil {
		return ""
	}
	if schema.Tag != "" {
		return schema.Tag
	}
	current := schema
	for _, step := range steps {
		// A JOIN's alias reads an array's items at the array's own path.
		if current.Type == document.Array && current.Items != nil {
			current = current.Items
			if current.Tag != "" {
				return current.Tag
			}
		}
		if step.name == "" || current.Type != document.Object {
			return ""
		}
		child, ok := current.Properties[step.name]
		if !ok || child == nil {
			return ""
		}
		current = child
		if step.indexed {
			if current.Type != document.Array || current.Items == nil {
				return ""
			}
			current = current.Items
		}
		if current.Tag != "" {
			return current.Tag
		}
	}
	return firstTag(current)
}

// firstTag returns the first tag below schema, its items' before its
// properties' and those in name order; a comparison of the value it describes
// compares them.
func firstTag(schema *document.Schema) string {
	if schema == nil {
		return ""
	}
	if schema.Tag != "" {
		return schema.Tag
	}
	if tag := firstTag(schema.Items); tag != "" {
		return tag
	}
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		if tag := firstTag(schema.Properties[name]); tag != "" {
			return tag
		}
	}
	return ""
}

// step is a property a field path selects, marked when an array index
// follows it.
type step struct {
	name    string
	indexed bool
}

// documentPath returns the properties a field path selects below the alias
// it starts at. Consecutive array indexes mark their property once.
func documentPath(path FieldPath) []step {
	var steps []step
	for i, selector := range path {
		if selector.IsArray() && i > 0 {
			steps[len(steps)-1].indexed = true
			continue
		}
		steps = append(steps, step{name: selector.Name, indexed: selector.IsArray()})
	}
	if len(steps) == 0 {
		return nil
	}
	return steps[1:]
}

// fieldNames returns the property names a field path selects below the alias
// it starts at.
func fieldNames(path FieldPath) []string {
	var names []string
	for _, step := range documentPath(path) {
		names = append(names, step.name)
	}
	return names
}
