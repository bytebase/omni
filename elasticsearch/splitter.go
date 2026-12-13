package elasticsearch

import (
	"strings"

	"github.com/bytebase/omni/analysis"
)

// Split cuts the script into its requests, one holding only whitespace marked
// empty. A request whose body fails to parse still becomes a statement, the
// last request of the script too: it runs through the last non-blank line
// before the next request, the lines Kibana's console reads its body from.
// Split returns no statement for a script that holds no request, and fails
// only on a script the console parser cannot decode.
func (engine) Split(script string) ([]analysis.Statement, error) {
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
