package completion

import "github.com/bytebase/omni/analysis"

// Engine is Trino's analysis.Completer. The caller's databases are Trino
// catalogs.
var Engine engine

type engine struct{}

var _ analysis.Completer = Engine
