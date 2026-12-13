package completion

import (
	"context"

	"github.com/bytebase/omni/analysis"
)

// Engine is MongoDB's analysis.Completer.
var Engine engine

type engine struct{}

var _ analysis.Completer = Engine

// Complete completes against the default database; MongoDB has no schemas.
func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, script string, caretLine, caretOffset int) []analysis.Candidate {
	return CompleteSession(ctx, SessionConfig{
		DefaultDatabase: request.DefaultDatabase,
		LoadDatabase:    request.Catalog.MetadataLoader(),
	}, script, caretLine, caretOffset)
}
