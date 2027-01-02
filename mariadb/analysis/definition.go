package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mariadb/catalog"
	"github.com/bytebase/omni/metadata"
)

var _ analysis.Definer = Engine

// Definitions' object writers ignore the schema name: MariaDB has no schemas.
func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{Database: databaseDefinition, Table: tableDefinition, View: viewDefinition, Function: functionDefinition, Procedure: procedureDefinition, Sequence: sequenceDefinition}
}

func databaseDefinition(database *metadata.DatabaseSchemaMetadata, options analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database, catalog.DefinitionOptions{SDLFormat: options.SDLFormat, PrintHeader: options.PrintHeader})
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

func sequenceDefinition(_ string, sequence *metadata.SequenceMetadata) (string, error) {
	return catalog.SequenceDefinition(sequence)
}
