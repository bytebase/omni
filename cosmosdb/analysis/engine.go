package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/cosmosdb"
)

// Engine is Cosmos DB's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.StrictSplitter = Engine
	_ analysis.QueryValidator = Engine
)

// SplitStrict returns the one query cosmosdb.Parse accepts, and its error for
// a script it rejects.
func (engine) SplitStrict(script string) ([]analysis.Statement, error) {
	statements, err := cosmosdb.Parse(script)
	if err != nil {
		return nil, err
	}
	var segments []analysis.Statement
	for _, statement := range statements {
		segments = append(segments, analysis.Statement{
			Text:  statement.Text,
			Empty: statement.Empty(),
			Start: statement.ByteStart,
			End:   statement.ByteEnd,
		})
	}
	return segments, nil
}

// ValidateQuery returns the parser's own error for a script it rejects.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	return ValidateQuery(script)
}
