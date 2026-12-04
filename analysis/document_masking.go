package analysis

import "github.com/bytebase/omni/document"

// DocumentMasker builds the masking of a document database's statements from
// their spans' Document analyses.
type DocumentMasker interface {
	DocumentMasking(request DocumentMaskingRequest) (document.Masking, error)
}

// DocumentMaskingRequest is what a DocumentMasker reads.
type DocumentMaskingRequest struct {
	// Spans are the statements' spans, in order.
	Spans []*ResolvedSpan
	// Database is the database the statements run in.
	Database string
	// Load returns a database of the instance by name.
	Load func(database string) (*document.Database, error)
	// Container is the Cosmos DB container the statements query.
	Container string
	// Mappings reads the field mappings Elasticsearch masking checks a request
	// by, nil when the driver reads none.
	Mappings document.MappingReader
}

// SpanDocuments returns each span's Document as a T, the zero T for one that
// is not a T.
func SpanDocuments[T any](spans []*ResolvedSpan) []T {
	documents := make([]T, len(spans))
	for i, span := range spans {
		if document, ok := span.Document.(T); ok {
			documents[i] = document
		}
	}
	return documents
}
