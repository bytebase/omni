package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mariadb/catalog"
	"github.com/bytebase/omni/metadata"
)

var (
	_ analysis.DatabaseDefiner  = Engine
	_ analysis.TableDefiner     = Engine
	_ analysis.ViewDefiner      = Engine
	_ analysis.FunctionDefiner  = Engine
	_ analysis.ProcedureDefiner = Engine
	_ analysis.SequenceDefiner  = Engine
)

func (engine) DatabaseDefinition(database *metadata.DatabaseSchemaMetadata, options analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database, catalog.DefinitionOptions{SDLFormat: options.SDLFormat})
}

func (engine) TableDefinition(_ string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
	return catalog.TableDefinition(table)
}

func (engine) ViewDefinition(_ string, view *metadata.ViewMetadata) (string, error) {
	return catalog.ViewDefinition(view)
}

func (engine) FunctionDefinition(_ string, function *metadata.FunctionMetadata) (string, error) {
	return catalog.FunctionDefinition(function)
}

func (engine) ProcedureDefinition(_ string, procedure *metadata.ProcedureMetadata) (string, error) {
	return catalog.ProcedureDefinition(procedure)
}

func (engine) SequenceDefinition(_ string, sequence *metadata.SequenceMetadata) (string, error) {
	return catalog.SequenceDefinition(sequence)
}
