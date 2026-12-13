package completion

import (
	"context"

	"github.com/bytebase/omni/analysis"
)

// Engine is Trino's analysis.Completer. The caller's databases are Trino
// catalogs.
var Engine engine

type engine struct{}

var _ analysis.Completer = Engine

func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, script string, caretLine, caretOffset int) []analysis.Candidate {
	return CompleteSession(ctx, SessionConfig{
		DefaultCatalog:   request.DefaultDatabase,
		DefaultSchema:    request.DefaultSchema,
		LoadCatalog:      request.Catalog.MetadataLoader(),
		ListCatalogNames: request.Catalog.ListDatabaseNames,
	}, script, caretLine, caretOffset)
}
