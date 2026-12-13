package completion

import "github.com/bytebase/omni/analysis"

// Engine is Redshift's analysis.Completer.
var Engine engine

type engine struct{}

var _ analysis.Completer = Engine
