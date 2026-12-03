package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/catalog"
)

var (
	_ analysis.DatabaseDefiner  = Engine
	_ analysis.TableDefiner     = Engine
	_ analysis.ViewDefiner      = Engine
	_ analysis.FunctionDefiner  = Engine
	_ analysis.ProcedureDefiner = Engine
)

// DatabaseDefinition writes the restore script: TiDB has no declarative form.
func (engine) DatabaseDefinition(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database, catalog.DefinitionOptions{})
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
