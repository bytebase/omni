package elasticsearch

import "github.com/bytebase/omni/analysis"

var _ analysis.ExecutionDescriber = Engine

// Execution explains a search by running it with profiling on: Elasticsearch
// has no plan apart from a search's profile.
func (engine) Execution() analysis.Execution {
	return analysis.Execution{ExplainRuns: true}
}
