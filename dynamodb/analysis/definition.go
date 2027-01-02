package analysis

import (
	"bytes"
	"encoding/json"
	"fmt"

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

// DatabaseDefinition writes database as the CreateTable request of each table, a
// JSON document that "aws dynamodb create-table --cli-input-json" takes.
func DatabaseDefinition(database *metadata.DatabaseSchemaMetadata) (string, error) {
	var out bytes.Buffer
	for _, schema := range database.GetSchemas() {
		for _, table := range schema.GetTables() {
			if table.GetCreateOptions() == "" {
				return "", fmt.Errorf("the metadata of table %s states no definition: sync it again", table.GetName())
			}
			if err := json.Indent(&out, []byte(table.GetCreateOptions()), "", "  "); err != nil {
				return "", fmt.Errorf("table %s: %w", table.GetName(), err)
			}
			out.WriteString("\n\n")
		}
	}
	return out.String(), nil
}
