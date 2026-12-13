package elasticsearch

import "github.com/bytebase/omni/analysis"

// Engine is Elasticsearch's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter          = Engine
	_ analysis.StatementRanger   = Engine
	_ analysis.Diagnoser         = Engine
	_ analysis.QuerySpanResolver = Engine
)
