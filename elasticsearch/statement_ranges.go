package elasticsearch

import "github.com/bytebase/omni/analysis"

// StatementRanges returns one range per request the script parses to, leaving
// out a request whose body fails to parse. It returns an empty, non-nil list
// for a script with no request, or one the console parser cannot decode.
func (engine) StatementRanges(script string) []analysis.LSPRange {
	ranges := []analysis.ByteRange{}
	if parseResult, _, _ := parseREST(script, false); parseResult != nil {
		for _, r := range parseResult.Requests {
			if r != nil && r.EndOffset > r.StartOffset {
				ranges = append(ranges, analysis.ByteRange{Start: r.StartOffset, End: r.EndOffset})
			}
		}
	}
	return analysis.LSPRanges(script, ranges)
}
