package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/redshift/catalog"
)

var _ analysis.Definer = Engine

func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{Database: databaseDefinition, Table: tableDefinition, View: catalog.GetViewDefinition}
}

// databaseDefinition writes the restore script: Redshift has no declarative
// form.
func databaseDefinition(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
	return catalog.DatabaseDefinition(database)
}

func tableDefinition(schema string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
	return catalog.GetTableDefinition(schema, table)
}
