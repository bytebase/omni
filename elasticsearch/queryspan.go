package elasticsearch

import (
	"context"
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	esanalysis "github.com/bytebase/omni/elasticsearch/analysis"
)

// QuerySpans classifies each request and carries its masking analysis as the
// span's Document.
func (engine) QuerySpans(_ context.Context, _ analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	var spans []*analysis.ResolvedSpan
	for _, statement := range statements {
		span, err := querySpan(statement.Text)
		if err != nil {
			return nil, err
		}
		spans = append(spans, span)
	}
	return spans, nil
}

// querySpan resolves the one request of statement, which is unclassified when
// it holds none.
func querySpan(statement string) (*analysis.ResolvedSpan, error) {
	parseResult, err := ParseElasticsearchREST(statement)
	if err != nil {
		return nil, err
	}

	if parseResult == nil {
		return &analysis.ResolvedSpan{Type: QueryTypeUnknown}, nil
	}

	if len(parseResult.Errors) > 0 {
		firstErr := parseResult.Errors[0]
		// SyntaxError.Position.Line is 0-based; the message is 1-based like its column.
		return nil, fmt.Errorf("syntax error at line %d, column %d: %s",
			firstErr.Position.Line+1, firstErr.Position.Column, firstErr.Message)
	}

	if len(parseResult.Requests) == 0 {
		return &analysis.ResolvedSpan{Type: QueryTypeUnknown}, nil
	}

	// After splitting, each statement should contain a single request.
	// Use the first request for classification.
	req := parseResult.Requests[0]
	return &analysis.ResolvedSpan{
		Type:     ClassifyRequest(req.Method, req.URL),
		Document: esanalysis.AnalyzeRequest(req.Method, req.URL, strings.Join(req.Data, "\n")),
	}, nil
}
