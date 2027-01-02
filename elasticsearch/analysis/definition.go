package analysis

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

var _ analysis.Definer = Engine

func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{
		Database: func(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
			return DatabaseDefinition(database)
		},
	}
}

// DatabaseDefinition writes database as the Dev Console requests that create its
// indices, each with its aliases, mappings and settings. A data stream is named in
// a comment.
func DatabaseDefinition(database *metadata.DatabaseSchemaMetadata) (string, error) {
	var out bytes.Buffer
	for _, schema := range database.GetSchemas() {
		for _, table := range schema.GetTables() {
			if table.GetSkipDump() {
				fmt.Fprintf(&out, "# data stream %s is left out\n\n", table.GetName())
				continue
			}
			if table.GetCreateOptions() == "" {
				return "", fmt.Errorf("the metadata of index %s states no definition: sync it again", table.GetName())
			}
			fmt.Fprintf(&out, "PUT /%s\n", url.PathEscape(table.GetName()))
			if err := json.Indent(&out, []byte(table.GetCreateOptions()), "", "  "); err != nil {
				return "", fmt.Errorf("index %s: %w", table.GetName(), err)
			}
			out.WriteString("\n\n")
		}
	}
	return out.String(), nil
}
