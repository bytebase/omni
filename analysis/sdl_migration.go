package analysis

import "context"

// SDLMigrationRequest is a declarative schema change: the SDL of the current
// schema and the SDL the user wants.
type SDLMigrationRequest struct {
	Source string
	Target string
	// Current is the synced schema Source was rendered from, or nil when the
	// source is SDL text only. MySQL recreates a routine, trigger or event
	// under the session context Current records for it.
	Current *Database
	// EngineVersion is the target server's version, or "" when unknown.
	EngineVersion string
	// SkipSchemas names schemas the migration leaves alone.
	SkipSchemas []string
}

// SDLMigrator generates the DDL for a declarative schema change and reports
// the changes in it that lose data or replace an object.
type SDLMigrator interface {
	// SDLMigration returns the migration, or "" when Source and Target define
	// the same schema.
	SDLMigration(ctx context.Context, request SDLMigrationRequest) (string, error)
	// SDLChanges returns a finding for each destructive or replacing change
	// in the migration, in migration order.
	SDLChanges(ctx context.Context, request SDLMigrationRequest) ([]SDLFinding, error)
}

// SDLFindingCode names what an SDL finding reports.
type SDLFindingCode string

const (
	// SDLDropOperation is a change that drops an object or data.
	SDLDropOperation SDLFindingCode = "sdl-drop-operation"
	// SDLReplaceOperation is a change that replaces an object's definition.
	SDLReplaceOperation SDLFindingCode = "sdl-replace-operation"
	// SDLUnsupportedVersion is a server the declarative path refuses; it is
	// the only finding when present.
	SDLUnsupportedVersion SDLFindingCode = "sdl-unsupported-version"
)

// SDLFinding is one change an SDL migration reports.
type SDLFinding struct {
	Code    SDLFindingCode
	Error   bool
	Title   string
	Content string
}

// SDLDropFinding is a warning for a change that drops an object or data.
func SDLDropFinding(content string) SDLFinding {
	return SDLFinding{Code: SDLDropOperation, Title: "DROP operation detected", Content: content}
}

// SDLReplaceFinding is a warning for a change that replaces an object's
// definition.
func SDLReplaceFinding(content string) SDLFinding {
	return SDLFinding{Code: SDLReplaceOperation, Title: "CREATE OR REPLACE operation detected", Content: content}
}
