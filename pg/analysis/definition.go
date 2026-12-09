package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/catalog"
)

var (
	_ analysis.DatabaseDefiner  = Engine
	_ analysis.MultiFileDefiner = Engine
	_ analysis.SchemaDefiner    = Engine
	_ analysis.ObjectDefiner    = Engine
)

func (engine) ObjectDefinitions() analysis.ObjectDefinitions {
	return analysis.ObjectDefinitions{Table: catalog.TableDefinition, View: catalog.ViewDefinition, MaterializedView: catalog.MaterializedViewDefinition, Function: catalog.FunctionDefinition, Sequence: catalog.SequenceDefinition}
}

func (engine) DatabaseDefinition(database *metadata.DatabaseSchemaMetadata, options analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database, catalog.DefinitionOptions{SDLFormat: options.SDLFormat})
}

func (engine) MultiFileDefinition(database *metadata.DatabaseSchemaMetadata) ([]analysis.DefinitionFile, error) {
	return analysis.DefinitionFiles(catalog.MultiFileDefinition(database))
}

func (engine) SchemaDefinition(schema *metadata.SchemaMetadata) (string, error) {
	return catalog.SchemaDefinition(schema)
}
