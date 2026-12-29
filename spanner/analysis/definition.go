package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/deparse"
)

var _ analysis.Definer = Engine

func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{
		Database: databaseDefinition,
		Schema:   deparse.SchemaDefinition,
		Table:    tableDefinition,
		View:     deparse.ViewDefinition,
		Function: deparse.FunctionDefinition,
		Sequence: deparse.SequenceDefinition,
	}
}

// databaseDefinition writes the restore script: Spanner has no declarative
// form.
func databaseDefinition(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
	return deparse.DatabaseDefinition(database)
}

func tableDefinition(schema string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
	return deparse.TableDefinition(schema, table)
}
