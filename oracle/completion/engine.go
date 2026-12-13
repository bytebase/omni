package completion

import (
	"context"

	omnianalysis "github.com/bytebase/omni/analysis"
)

// Engine is Oracle's analysis.Completer.
var Engine engine

type engine struct{}

var _ omnianalysis.Completer = Engine

// Complete treats the request's default database as the default schema, as an
// Oracle database is a schema.
func (engine) Complete(ctx context.Context, request omnianalysis.CompletionRequest, script string, caretLine, caretOffset int) []omnianalysis.Candidate {
	candidates := CompleteSession(ctx, SessionConfig{
		ReadOnly:        request.ReadOnly,
		DefaultSchema:   request.DefaultDatabase,
		LoadSchema:      request.Catalog.MetadataLoader(),
		ListSchemaNames: request.Catalog.ListDatabaseNames,
	}, script, caretLine, caretOffset)
	// A package variable is the user's, not a server system variable.
	for i := range candidates {
		if candidates[i].Type == CandidateVariable {
			candidates[i].Type = omnianalysis.CandidateUserVariable
		}
	}
	return candidates
}
