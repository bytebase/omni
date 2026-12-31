package analysis

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/metadata"
)

// SetViewOptions states view by the options listCollections reports for it, as
// an Extended JSON document: {"viewOn": ..., "pipeline": [...]} and what else it
// was created with, such as a collation.
func SetViewOptions(view *metadata.ViewMetadata, options string) error {
	dec := json.NewDecoder(strings.NewReader(options))
	if token, err := dec.Token(); err != nil {
		return err
	} else if token != json.Delim('{') {
		return errors.New("the options are not a document")
	}
	var viewOn, pipeline string
	var others []string
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		switch key {
		case "viewOn":
			if err := json.Unmarshal(value, &viewOn); err != nil {
				return err
			}
		case "pipeline":
			pipeline = string(value)
		default:
			others = append(others, strconv.Quote(fmt.Sprint(key))+":"+string(value))
		}
	}
	if viewOn == "" {
		return errors.New("the options hold no viewOn")
	}
	view.Mongodb = &metadata.MongoDBViewMetadata{ViewOn: viewOn, Pipeline: pipeline}
	if len(others) > 0 {
		view.Mongodb.Options = "{" + strings.Join(others, ",") + "}"
	}
	return nil
}

// UpgradedView returns a view by its parts: view itself, or the parts of the
// options that an older sync stored as the definition.
func UpgradedView(view *metadata.ViewMetadata) (*metadata.ViewMetadata, error) {
	if view.GetDefinition() == "" {
		return view, nil
	}
	upgraded := proto.CloneOf(view)
	upgraded.Definition = ""
	if err := SetViewOptions(upgraded, view.GetDefinition()); err != nil {
		return nil, fmt.Errorf("view %q: %w", view.GetName(), err)
	}
	return upgraded, nil
}
