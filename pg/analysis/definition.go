package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/catalog"
)

var (
	_ analysis.DatabaseDefiner         = Engine
	_ analysis.MultiFileDefiner        = Engine
	_ analysis.SchemaDefiner           = Engine
	_ analysis.TableDefiner            = Engine
	_ analysis.ViewDefiner             = Engine
	_ analysis.MaterializedViewDefiner = Engine
	_ analysis.FunctionDefiner         = Engine
	_ analysis.SequenceDefiner         = Engine
)

func (engine) DatabaseDefinition(database *metadata.DatabaseSchemaMetadata, options analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database, catalog.DefinitionOptions{SDLFormat: options.SDLFormat})
}

func (engine) MultiFileDefinition(database *metadata.DatabaseSchemaMetadata) ([]analysis.DefinitionFile, error) {
	return analysis.DefinitionFiles(catalog.MultiFileDefinition(database))
}

func (engine) SchemaDefinition(schema *metadata.SchemaMetadata) (string, error) {
	return catalog.SchemaDefinition(schema)
}

func (engine) TableDefinition(schema string, table *metadata.TableMetadata, sequences []*metadata.SequenceMetadata) (string, error) {
	return catalog.TableDefinition(schema, table, sequences)
}

func (engine) ViewDefinition(schema string, view *metadata.ViewMetadata) (string, error) {
	return catalog.ViewDefinition(schema, view)
}

func (engine) MaterializedViewDefinition(schema string, view *metadata.MaterializedViewMetadata) (string, error) {
	return catalog.MaterializedViewDefinition(schema, view)
}

func (engine) FunctionDefinition(schema string, function *metadata.FunctionMetadata) (string, error) {
	return catalog.FunctionDefinition(schema, function)
}

func (engine) SequenceDefinition(schema string, sequence *metadata.SequenceMetadata) (string, error) {
	return catalog.SequenceDefinition(schema, sequence)
}
