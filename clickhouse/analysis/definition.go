package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/clickhouse/deparse"
	"github.com/bytebase/omni/metadata"
)

var (
	_ analysis.DatabaseDefiner = Engine
	_ analysis.TableDefiner    = Engine
	_ analysis.ViewDefiner     = Engine
)

// DatabaseDefinition writes the restore script: ClickHouse has no declarative form.
func (engine) DatabaseDefinition(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
	return deparse.DatabaseDefinition(database)
}

func (engine) TableDefinition(schema string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
	return deparse.GetTableDefinition(schema, table)
}

func (engine) ViewDefinition(schema string, view *metadata.ViewMetadata) (string, error) {
	return deparse.GetViewDefinition(schema, view)
}
