package analysis

import "github.com/bytebase/omni/analysis"

var _ analysis.ExecutionDescriber = Engine

// Execution runs a script as one batch, the scope of its variables.
func (engine) Execution() analysis.Execution {
	return analysis.Execution{ScriptScoped: true}
}
