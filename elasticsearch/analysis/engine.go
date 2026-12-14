package analysis

import (
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/document"
)

// Engine is Elasticsearch's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter          = Engine
	_ analysis.StatementRanger   = Engine
	_ analysis.Diagnoser         = Engine
	_ analysis.QuerySpanResolver = Engine
)

var _ analysis.DocumentMasker = Engine

// DocumentMasking masks the requests by the database's schemas and by the
// field mappings request.Mappings reads when they run.
func (engine) DocumentMasking(request analysis.DocumentMaskingRequest) (document.Masking, error) {
	db, err := request.Load(request.Database)
	if err != nil {
		return nil, err
	}
	if request.Mappings == nil {
		return nil, errors.New("the Elasticsearch driver reads no field mappings")
	}
	return NewMasking(db).Requests(analysis.SpanDocuments[*RequestAnalysis](request.Spans), request.Mappings), nil
}
