package elasticsearch

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/elasticsearch/analysis"
)

// QuerySpan is the result of analysing a single Elasticsearch REST statement:
// its query classification and masking analysis.
type QuerySpan struct {
	// Type is the high-level classification of the request.
	Type QueryType
	// ElasticsearchAnalysis holds the body-level masking analysis result.
	ElasticsearchAnalysis *analysis.RequestAnalysis
}

// GetQuerySpan parses a single Elasticsearch REST statement and returns a
// QuerySpan describing its type and masking analysis.
func GetQuerySpan(statement string) (*QuerySpan, error) {
	parseResult, err := ParseElasticsearchREST(statement)
	if err != nil {
		return nil, err
	}

	if parseResult == nil {
		return &QuerySpan{Type: QueryTypeUnknown}, nil
	}

	if len(parseResult.Errors) > 0 {
		firstErr := parseResult.Errors[0]
		// SyntaxError.Position.Line is 0-based; the message is 1-based like its column.
		return nil, fmt.Errorf("syntax error at line %d, column %d: %s",
			firstErr.Position.Line+1, firstErr.Position.Column, firstErr.Message)
	}

	if len(parseResult.Requests) == 0 {
		return &QuerySpan{Type: QueryTypeUnknown}, nil
	}

	// After splitting, each statement should contain a single request.
	// Use the first request for classification.
	req := parseResult.Requests[0]
	return &QuerySpan{
		Type:                  ClassifyRequest(req.Method, req.URL),
		ElasticsearchAnalysis: analysis.AnalyzeRequest(req.Method, req.URL, strings.Join(req.Data, "\n")),
	}, nil
}
