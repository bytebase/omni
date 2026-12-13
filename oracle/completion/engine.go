package completion

import omnianalysis "github.com/bytebase/omni/analysis"

// Engine is Oracle's analysis.Completer.
var Engine engine

type engine struct{}

var _ omnianalysis.Completer = Engine
