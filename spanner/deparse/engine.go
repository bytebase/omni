package deparse

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// Engine is Spanner's definition writer. It lives here rather than in
// spanner/analysis because this package imports that one.
var Engine engine

type engine struct{}

var _ analysis.Definer = Engine

func (engine) Definitions() analysis.Definitions {
	return analysis.Definitions{
		// The restore script: Spanner has no declarative form.
		Database: func(database *metadata.DatabaseSchemaMetadata, _ analysis.DefinitionOptions) (string, error) {
			return DatabaseDefinition(database)
		},
		Schema: SchemaDefinition,
		Table: func(schema string, table *metadata.TableMetadata, _ []*metadata.SequenceMetadata) (string, error) {
			return TableDefinition(schema, table)
		},
		View:     ViewDefinition,
		Function: FunctionDefinition,
		Sequence: SequenceDefinition,
	}
}
