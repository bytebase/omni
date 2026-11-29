package elasticsearch

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/review"
)

// Statement is a single parsed Elasticsearch REST API request with position and byte range info.
type Statement struct {
	Text  string   `yaml:"text,omitempty"`
	Empty bool     `yaml:"empty,omitempty"`
	Start Position `yaml:"start,omitempty"`
	End   Position `yaml:"end,omitempty"`
	Range Range    `yaml:"range,omitempty"`
}

// Range holds the byte start and end offsets of a statement.
type Range struct {
	Start int `yaml:"start"`
	End   int `yaml:"end"`
}

// SplitMultiSQL splits the input into individual Elasticsearch REST API requests.
// A request whose body fails to parse still becomes a statement, the last
// request of the script too: it runs through the last non-blank line before
// the next request, the lines Kibana's console reads its body from. A script
// that is not blank but holds no request is returned whole, with no position.
func SplitMultiSQL(statement string) ([]Statement, error) {
	requests, err := splitRequests(statement)
	if err != nil {
		return nil, err
	}

	if len(requests) == 0 {
		if len(strings.TrimSpace(statement)) == 0 {
			return nil, nil
		}
		return []Statement{{Text: statement}}, nil
	}

	index := review.Index(statement)
	var statements []Statement
	for _, request := range requests {
		startLine, startColumn := index.Position(request.Start)
		endLine, endColumn := index.Position(request.End)

		statements = append(statements, Statement{
			Text:  request.Text,
			Empty: request.Empty,
			Start: Position{
				Line:   startLine,
				Column: startColumn,
			},
			End: Position{
				Line:   endLine,
				Column: endColumn,
			},
			Range: Range{
				Start: request.Start,
				End:   request.End,
			},
		})
	}
	return statements, nil
}

// splitRequests returns the byte range of each request of the script, a
// request holding only whitespace marked empty.
func splitRequests(script string) ([]analysis.Statement, error) {
	parseResult, ends, err := parseREST(script, false)
	if err != nil || parseResult == nil {
		return nil, err
	}
	var requests []analysis.Statement
	for i, req := range parseResult.Requests {
		if req == nil {
			continue
		}
		text := script[req.StartOffset:ends[i]]
		requests = append(requests, analysis.Statement{
			Text:  text,
			Empty: len(strings.TrimSpace(text)) == 0,
			Start: req.StartOffset,
			End:   ends[i],
		})
	}
	return requests, nil
}
