package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/catalog"
)

var _ analysis.Definer = Engine

func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{
		Database:         databaseDefinition,
		MultiFile:        multiFileDefinition,
		Schema:           catalog.SchemaDefinition,
		Table:            catalog.TableDefinition,
		View:             catalog.ViewDefinition,
		MaterializedView: catalog.MaterializedViewDefinition,
		Function:         catalog.FunctionDefinition,
		Sequence:         catalog.SequenceDefinition,
	}
}

func databaseDefinition(database *metadata.DatabaseSchemaMetadata, options analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database, catalog.DefinitionOptions{SDLFormat: options.SDLFormat, PrintHeader: options.PrintHeader})
}

func multiFileDefinition(database *metadata.DatabaseSchemaMetadata) ([]analysis.SDLFile, error) {
	return analysis.SDLFiles(catalog.MultiFileDefinition(database))
}
