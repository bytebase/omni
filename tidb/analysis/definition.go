package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/catalog"
)

var _ analysis.Definer = Engine

// Definitions' object writers ignore the schema name: TiDB has no schemas.
func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{Database: databaseDefinition, Table: tableDefinition, View: viewDefinition, Function: functionDefinition, Procedure: procedureDefinition}
}

// databaseDefinition writes the restore script: TiDB has no declarative form.
func databaseDefinition(database *metadata.DatabaseSchemaMetadata, options analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database, catalog.DefinitionOptions{PrintHeader: options.PrintHeader})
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
