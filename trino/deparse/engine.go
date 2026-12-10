package deparse

import (
	omnianalysis "github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

// Engine is Trino's definition writer. It lives here rather than in
// trino/analysis because this package imports that one.
var Engine engine

type engine struct{}

var _ omnianalysis.Definer = Engine

func (engine) Definitions() omnianalysis.Definitions {
	return omnianalysis.Definitions{
		// The SDL DatabaseDefinitionFromProto renders, Trino's only form.
		Database: func(database *metadatapb.DatabaseSchemaMetadata, _ omnianalysis.DefinitionOptions) (string, error) {
			return DatabaseDefinitionFromProto(database)
		},
	}
}
