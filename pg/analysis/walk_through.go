package analysis

import (
	"context"

	"github.com/bytebase/omni/v1review/code"

	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/catalog"
)

var _ analysis.WalkThrougher = Engine

// WalkThrough runs the script on a catalog loaded with the database's schema
// and applies what the script changed to the database's metadata. The first
// statement the catalog refuses is the finding, placed by its line. The
// catalog simulates the release request.EngineVersion names
// (catalog.ParseVersion), PostgreSQL 17 when it is unknown.
func (engine) WalkThrough(ctx context.Context, request analysis.WalkThroughRequest, _ []analysis.ParsedStatement) analysis.WalkThroughResult {
	if request.Script == "" {
		return analysis.WalkThroughResult{}
	}
	before := catalog.NewWithVersion(catalog.ParseVersion(request.EngineVersion))
	if request.SessionUser != "" {
		before.SetSessionUser(request.SessionUser)
	}
	original := request.Database.Metadata
	if searchPath := analysis.ConfiguredSearchPath(original.GetSearchPath()); len(searchPath) > 0 {
		before.SetSearchPath(searchPath)
	}
	if _, err := before.LoadMetadata(ctx, original, catalog.LoadMetadataOptions{Full: true}); err != nil {
		return walkThroughFailure(code.DDLSimulationFailed, "Failed to load schema", err, 0)
	}
	after := before.Clone()
	results, err := after.Exec(request.Script, &catalog.ExecOptions{ContinueOnError: true})
	if err != nil {
		return walkThroughFailure(code.DDLSimulationFailed, "DDL simulation failed", err, 0)
	}
	for _, r := range results {
		if r.Error != nil {
			return walkThroughFailure(walkThroughCode(r.Error), "DDL simulation failed", r.Error, r.Line)
		}
	}
	updated := catalog.ApplyDiffToMetadata(original, before, after, catalog.Diff(before, after))
	if proto.Equal(original, updated) {
		return analysis.WalkThroughResult{}
	}
	return analysis.WalkThroughResult{Database: &analysis.Database{
		Name:                request.Database.Name,
		Metadata:            updated,
		ObjectCaseSensitive: request.Database.ObjectCaseSensitive,
	}}
}

func walkThroughFailure(code code.Code, title string, err error, line int) analysis.WalkThroughResult {
	return analysis.WalkThroughResult{Finding: &analysis.WalkThroughFinding{
		Code:      code,
		Error:     true,
		Title:     title,
		Content:   err.Error(),
		Statement: -1,
		Start:     analysis.Position{Line: line},
	}}
}

// walkThroughCode maps a catalog error's SQLSTATE to a walk-through code.
func walkThroughCode(err error) code.Code {
	catalogErr, ok := err.(*catalog.Error)
	if !ok {
		return code.DDLSimulationFailed
	}
	switch catalogErr.Code {
	case catalog.CodeDuplicateTable:
		return code.TableExists
	case catalog.CodeUndefinedTable:
		return code.TableNotExists
	case catalog.CodeDuplicateColumn:
		return code.ColumnExists
	case catalog.CodeUndefinedColumn, catalog.CodeInvalidColumnDefinition:
		return code.ColumnNotExists
	case catalog.CodeDuplicateSchema:
		return code.RelationExists
	case catalog.CodeUndefinedSchema:
		return code.SchemaNotExists
	case catalog.CodeDuplicateObject, catalog.CodeUniqueViolation:
		return code.IndexExists
	case catalog.CodeUndefinedObject:
		return code.IndexNotExists
	case catalog.CodeInvalidFK, catalog.CodeForeignKeyViolation:
		return code.TableHasFK
	case catalog.CodeDuplicatePKey:
		return code.PrimaryKeyExists
	case catalog.CodeDatatypeMismatch:
		return code.ChangeColumnType
	case catalog.CodeNotNullViolation:
		return code.ColumnCannotNull
	case catalog.CodeSyntaxError:
		return code.StatementSyntaxError
	case catalog.CodeReservedName:
		return code.NameIsKeywordIdentifier
	default:
		return code.DDLSimulationFailed
	}
}
