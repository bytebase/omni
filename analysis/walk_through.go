package analysis

import (
	"context"

	"github.com/bytebase/omni/v1review/code"
)

// WalkThroughRequest is a script simulated against a database's synced schema.
type WalkThroughRequest struct {
	// Database is the reviewed database; its Metadata is the schema before the
	// script.
	Database *Database
	// Script is the whole script the statements were parsed from.
	Script string
	// SessionUser is the user the script runs as, or "" for the catalog's default.
	SessionUser string
	// EngineVersion is the version of the database's server, or "" when
	// unknown.
	EngineVersion string
}

// WalkThroughCode is the advice code a walk-through finding reports.
type WalkThroughCode = code.Code

const (
	// WalkThroughDDLSimulationFailed is a failure the catalog reports with no
	// more specific code, or a failure to set the catalog up.
	WalkThroughDDLSimulationFailed WalkThroughCode = code.DDLSimulationFailed
	// WalkThroughNotCurrentDatabase is a reference to another database.
	WalkThroughNotCurrentDatabase WalkThroughCode = code.NotCurrentDatabase
	// WalkThroughDatabaseIsDeleted is a drop of the reviewed database.
	WalkThroughDatabaseIsDeleted WalkThroughCode = code.DatabaseIsDeleted
	// WalkThroughCreateTableAs is a CREATE TABLE ... AS SELECT, whose columns
	// the catalog cannot know.
	WalkThroughCreateTableAs                        WalkThroughCode = code.StatementCreateTableAs
	WalkThroughTableExists                          WalkThroughCode = code.TableExists
	WalkThroughTableNotExists                       WalkThroughCode = code.TableNotExists
	WalkThroughColumnExists                         WalkThroughCode = code.ColumnExists
	WalkThroughColumnNotExists                      WalkThroughCode = code.ColumnNotExists
	WalkThroughInvalidColumnDefault                 WalkThroughCode = code.InvalidColumnDefault
	WalkThroughIndexExists                          WalkThroughCode = code.IndexExists
	WalkThroughIndexNotExists                       WalkThroughCode = code.IndexNotExists
	WalkThroughPrimaryKeyExists                     WalkThroughCode = code.PrimaryKeyExists
	WalkThroughSpatialIndexKeyNullable              WalkThroughCode = code.SpatialIndexKeyNullable
	WalkThroughAutoIncrementExists                  WalkThroughCode = code.AutoIncrementExists
	WalkThroughOnUpdateColumnNotDatetimeOrTimestamp WalkThroughCode = code.OnUpdateColumnNotDatetimeOrTimestamp
	WalkThroughTableHasFK                           WalkThroughCode = code.TableHasFK
	WalkThroughRelationExists                       WalkThroughCode = code.RelationExists
	WalkThroughSchemaNotExists                      WalkThroughCode = code.SchemaNotExists
	WalkThroughChangeColumnType                     WalkThroughCode = code.ChangeColumnType
	WalkThroughColumnCannotNull                     WalkThroughCode = code.ColumnCannotNull
	WalkThroughSyntaxError                          WalkThroughCode = code.StatementSyntaxError
	WalkThroughNameIsKeywordIdentifier              WalkThroughCode = code.NameIsKeywordIdentifier
)

// WalkThroughFinding is the first problem a walk-through finds.
type WalkThroughFinding struct {
	Code WalkThroughCode
	// Error is true for an error and false for a warning.
	Error   bool
	Title   string
	Content string
	// Statement is the index of the statement the finding is at, or -1 when
	// Start places it.
	Statement int
	// Start is where the finding is when Statement is -1; line 0 means the
	// script as a whole.
	Start Position
}

// WalkThroughResult is a walk-through's outcome.
type WalkThroughResult struct {
	// Database is the catalog's schema after the script, or nil when a finding
	// stopped the simulation. An engine may also return nil when the script
	// leaves the schema unchanged.
	Database *Database
	Finding  *WalkThroughFinding
}

// WalkThrougher simulates a script's DDL against a database's schema.
type WalkThrougher interface {
	WalkThrough(ctx context.Context, request WalkThroughRequest, statements []ParsedStatement) WalkThroughResult
}
