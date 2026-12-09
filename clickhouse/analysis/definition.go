package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/clickhouse/deparse"
	"github.com/bytebase/omni/metadata"
)

var (
	_ analysis.DatabaseDefiner = Engine
	_ analysis.ObjectDefiner   = Engine
)

func (engine) ObjectDefinitions() analysis.ObjectDefinitions {
	return analysis.ObjectDefinitions{Table: tableDefinition, View: deparse.GetViewDefinition}
}

// DatabaseDefinition writes the restore script: ClickHouse has no declarative form.
func (engine) DatabaseDefinition(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
	return deparse.DatabaseDefinition(database)
}

func tableDefinition(schema string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
	return deparse.GetTableDefinition(schema, table)
}
