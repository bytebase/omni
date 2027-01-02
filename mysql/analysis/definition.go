package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/catalog"
)

var _ analysis.Definer = Engine

// Definitions' object writers ignore the schema name: MySQL has no schemas.
func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{Database: databaseDefinition, MultiFile: multiFileDefinition, Table: tableDefinition, View: viewDefinition, Function: functionDefinition, Procedure: procedureDefinition}
}

func databaseDefinition(database *metadata.DatabaseSchemaMetadata, options analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database, catalog.DefinitionOptions{SDLFormat: options.SDLFormat, PrintHeader: options.PrintHeader})
}

func multiFileDefinition(database *metadata.DatabaseSchemaMetadata) ([]analysis.SDLFile, error) {
	return analysis.SDLFiles(catalog.MultiFileDefinition(database))
}

func tableDefinition(_ string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
	return catalog.TableDefinition(table)
}

func viewDefinition(_ string, view *metadata.ViewMetadata) (string, error) {
	return catalog.ViewDefinition(view)
}

func functionDefinition(_ string, function *metadata.FunctionMetadata) (string, error) {
	return catalog.FunctionDefinition(function)
}

func procedureDefinition(_ string, procedure *metadata.ProcedureMetadata) (string, error) {
	return catalog.ProcedureDefinition(procedure)
}
