package deparse

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// Engine is Databricks's definition writer.
var Engine engine

type engine struct{}

var _ analysis.Definer = Engine

func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{
		// The restore script: Databricks has no declarative form.
		Database: func(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
			return DatabaseDefinition(database)
		},
	}
}
