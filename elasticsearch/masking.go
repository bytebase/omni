package elasticsearch

import (
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/document"
	esanalysis "github.com/bytebase/omni/elasticsearch/analysis"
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
	return esanalysis.NewMasking(db).Requests(analysis.SpanDocuments[*esanalysis.RequestAnalysis](request.Spans), request.Mappings), nil
}
