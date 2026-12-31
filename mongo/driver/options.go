package driver

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// collectionOptions returns the options a listCollections answer reports for a
// collection, as canonical Extended JSON, or "" when it has none.
func collectionOptions(info bson.M) (string, error) {
	options, ok := info["options"]
	if !ok || options == nil {
		return "", nil
	}
	return canonicalDocument(options)
}

// indexOptions returns the options a listIndexes answer reports for an
// index beyond its key, name and uniqueness, each name=value with the value as
// canonical Extended JSON. The key is an expression, and the name and uniqueness have fields of
// their own.
func indexOptions(info bson.M) ([]string, error) {
	var options []string
	for _, key := range slices.Sorted(maps.Keys(info)) {
		switch key {
		case "key", "name", "unique":
			continue
		}
		// Only a document encodes on its own.
		text, err := canonicalDocument(bson.D{{Key: "v", Value: info[key]}})
		if err != nil {
			return nil, fmt.Errorf("option %s: %w", key, err)
		}
		options = append(options, key+"="+strings.TrimSuffix(strings.TrimPrefix(text, `{"v":`), "}"))
	}
	return options, nil
}

// canonicalDocument encodes value as canonical Extended JSON, which keeps
// every BSON kind. A bson.M has no order, so its keys are sorted; a bson.D
// keeps the server's order.
func canonicalDocument(value any) (string, error) {
	document := orderedDocument(value)
	if document == nil {
		return "", fmt.Errorf("the options are a %T, not a document", value)
	}
	if len(document) == 0 {
		return "", nil
	}
	text, err := bson.MarshalExtJSON(document, true, false)
	if err != nil {
		return "", err
	}
	return string(text), nil
}

func orderedDocument(value any) bson.D {
	switch document := value.(type) {
	case bson.D:
		ordered := make(bson.D, len(document))
		for i, element := range document {
			ordered[i] = bson.E{Key: element.Key, Value: orderedValue(element.Value)}
		}
		return ordered
	case bson.M:
		keys := make([]string, 0, len(document))
		for key := range document {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		ordered := make(bson.D, len(keys))
		for i, key := range keys {
			ordered[i] = bson.E{Key: key, Value: orderedValue(document[key])}
		}
		return ordered
	}
	return nil
}

func orderedValue(value any) any {
	switch value := value.(type) {
	case bson.D, bson.M:
		return orderedDocument(value)
	case bson.A:
		ordered := make(bson.A, len(value))
		for i, element := range value {
			ordered[i] = orderedValue(element)
		}
		return ordered
	case []any:
		ordered := make(bson.A, len(value))
		for i, element := range value {
			ordered[i] = orderedValue(element)
		}
		return ordered
	}
	return value
}
