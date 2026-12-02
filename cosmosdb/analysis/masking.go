package analysis

import (
	"encoding/json"
	"fmt"

	"github.com/bytebase/omni/document"
)

// MaskedPredicate returns the first of the query's predicates whose path the
// schema tags, with the first tag on the path; it returns "" when none does.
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
// is masked whole by the first of its source paths the schema tags, or else
// walked by the schema of its first; any other property, as a SELECT * returns
// it, by the container's property of its name. A value that is not an object,
// as SELECT VALUE returns, is masked whole by the first source path of any
// projection the schema tags. The analysis may be nil.
func (a *QueryAnalysis) MaskResult(value string, schema *document.Schema, mask document.MaskFunc) (string, error) {
	if value == "" || schema == nil {
		return value, nil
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
	o, tag := schemaByPath(schema, []string{key})
	if tag != "" {
		if masked, ok, err := mask(tag, value); ok || err != nil {
			return masked, err
		}
	}
	return document.Mask(value, o, mask)
}

// maskByPaths masks value whole by the first of paths whose tag masks.
func maskByPaths(value any, paths []FieldPath, schema *document.Schema, mask document.MaskFunc) (any, bool, error) {
	for _, path := range paths {
		_, tag := schemaByPath(schema, fieldNames(path))
		if tag == "" {
			continue
		}
		if masked, ok, err := mask(tag, value); ok || err != nil {
			return masked, ok, err
		}
	}
	return value, false, nil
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
// alias and the tag of the last schema on the way, stepping into the items of
// an array of objects; the schema is nil when it does not hold the path. A
// tagged schema is returned at once.
func schemaByPath(schema *document.Schema, names []string) (*document.Schema, string) {
	if schema == nil {
		return nil, ""
	}
	outer, tag := schema, schema.Tag
	if tag != "" {
		return outer, tag
	}
	for _, name := range names {
		properties := outer.Properties
		switch outer.Type {
		case document.Object:
		case document.Array:
			if outer.Items == nil || outer.Items.Type != document.Object {
				return nil, tag
			}
			properties = outer.Items.Properties
		default:
			return nil, tag
		}
		inner, ok := properties[name]
		if !ok || inner == nil {
			return nil, tag
		}
		outer, tag = inner, inner.Tag
	}
	return outer, tag
}

// pathTag returns the first tag on a field path below the alias it starts
// at, stepping into the items of an array an index follows.
func pathTag(path FieldPath, schema *document.Schema) string {
	steps := documentPath(path)
	if len(steps) == 0 || schema == nil {
		return ""
	}
	if schema.Tag != "" {
		return schema.Tag
	}
	current := schema
	for _, step := range steps {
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
