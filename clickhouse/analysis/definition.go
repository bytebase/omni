package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/clickhouse/deparse"
	"github.com/bytebase/omni/metadata"
)

var _ analysis.Definer = Engine

func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{Database: databaseDefinition, Table: tableDefinition, View: deparse.GetViewDefinition}
}

// databaseDefinition writes the restore script: ClickHouse has no declarative
// form.
func databaseDefinition(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
	return deparse.DatabaseDefinition(database)
}

func tableDefinition(schema string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
	return deparse.GetTableDefinition(schema, table)
}
