package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/redshift/catalog"
)

var (
	_ analysis.DatabaseDefiner = Engine
	_ analysis.TableDefiner    = Engine
	_ analysis.ViewDefiner     = Engine
)

// DatabaseDefinition writes the restore script: Redshift has no declarative form.
func (engine) DatabaseDefinition(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database)
}

func (engine) TableDefinition(schema string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
	return catalog.GetTableDefinition(schema, table)
}

func (engine) ViewDefinition(schema string, view *metadata.ViewMetadata) (string, error) {
	return catalog.GetViewDefinition(schema, view)
}
