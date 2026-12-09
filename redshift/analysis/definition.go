package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/redshift/catalog"
)

var (
	_ analysis.DatabaseDefiner = Engine
	_ analysis.ObjectDefiner   = Engine
)

func (engine) ObjectDefinitions() analysis.ObjectDefinitions {
	return analysis.ObjectDefinitions{Table: tableDefinition, View: catalog.GetViewDefinition}
}

// DatabaseDefinition writes the restore script: Redshift has no declarative form.
func (engine) DatabaseDefinition(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database)
}

func tableDefinition(schema string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
	return catalog.GetTableDefinition(schema, table)
}
