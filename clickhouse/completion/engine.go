package completion

import "github.com/bytebase/omni/analysis"

// Engine is ClickHouse's analysis.Completer.
var Engine engine

type engine struct{}

var _ analysis.Completer = Engine
