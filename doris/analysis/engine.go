package analysis

import (
	"context"
	"errors"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/doris/ast"
	"github.com/bytebase/omni/doris/parser"
	"github.com/bytebase/omni/metadata"
)

// Engine is Doris's implementation of the omni/analysis capability interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter        = Engine
	_ analysis.Parser          = Engine
	_ analysis.StatementRanger = Engine
	_ analysis.Diagnoser       = Engine
	_ analysis.QueryValidator  = Engine
	_ analysis.Explainer       = Engine
	_ analysis.ResultLimiter   = Engine
)

func (engine) Split(script string) ([]analysis.Statement, error) {
	return SplitStatements(script), nil
}

// Parse keeps every segment and parses each non-empty one into its first node,
// if it holds one. A segment holding only white space the lexer does not skip,
// such as U+00A0, is returned empty. A syntax error is positioned in the script.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	parsed := []analysis.ParsedStatement{}
	for _, segment := range SplitStatements(script) {
		statement := analysis.ParsedStatement{Statement: segment}
		statement.Empty = segment.Empty || strings.TrimSpace(segment.Text) == ""
		if !statement.Empty {
			file, err := parser.Parse(segment.Text)
			if err != nil {
				return nil, syntaxError(segment.Text, err, analysis.PositionAt(script, segment.Start))
			}
			if file != nil && len(file.Stmts) > 0 {
				statement.Node = file.Stmts[0]
			}
		}
		parsed = append(parsed, statement)
	}
	return parsed, nil
}

func (engine) StatementRanges(script string) []analysis.LSPRange {
	ranges := StatementRanges(script)
	if len(ranges) == 0 {
		return nil
	}
	return analysis.LSPRanges(script, ranges)
}

func (engine) Diagnose(script string) []analysis.Diagnostic {
	positions := analysis.NewPositions(script)
	syntaxErrors := Diagnose(script)
	diagnostics := make([]analysis.Diagnostic, 0, len(syntaxErrors))
	for _, e := range syntaxErrors {
		diagnostics = append(diagnostics, analysis.Diagnostic{
			Start:    positions.At(e.Offset),
			Severity: analysis.SeverityError,
			Message:  e.Message,
		})
	}
	return diagnostics
}

func (engine) ValidateQuery(script string) (bool, bool, error) {
	readOnly, returnsData, err := ValidateQuery(script)
	if err != nil {
		return false, false, syntaxError(script, err, analysis.Position{Line: 1, Column: 1})
	}
	return readOnly, returnsData, nil
}

// Explain plans in Doris's one plan format whatever the caller asks for.
func (engine) Explain(statement string, _ analysis.ExplainFormat) (string, error) {
	planned, err := ExplainStatement(statement)
	if err != nil {
		return "", syntaxError(statement, err, analysis.Position{Line: 1, Column: 1})
	}
	return planned, nil
}

func (engine) ResultLimit(statement string, limit int, _ string) string {
	return RewriteResultLimit(statement, limit)
}

var _ analysis.QuerySpanResolver = Engine

// QuerySpans resolves the tables each statement reads, an unqualified one in
// the default database or the one an earlier USE switched to: the span carries
// no column lineage. With IgnoreCaseSensitive, as lower_case_table_names 1 and
// 2 call for, a table is named as the catalog spells it, since Doris then
// matches table names but not database names case-insensitively. A syntax
// error is positioned in the script.
func (engine) QuerySpans(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	load := request.Catalog.MetadataLoader()
	databases := map[string]*metadata.DatabaseSchemaMetadata{}
	spans := make([]*analysis.ResolvedSpan, 0, len(statements))
	database := request.DefaultDatabase
	for _, statement := range statements {
		resolved, err := ResolveQuerySpan(statement.Text, ResolveOptions{
			DefaultDatabase:     database,
			IgnoreCaseSensitive: request.IgnoreCaseSensitive,
		})
		if err != nil {
			return nil, syntaxError(statement.Text, err, statement.Start)
		}
		sources := resolved.SourceColumns
		if request.IgnoreCaseSensitive && load != nil {
			if sources, err = metadataTableNames(ctx, load, databases, sources); err != nil {
				return nil, err
			}
		}
		var switched string
		if database != request.DefaultDatabase {
			switched = database
		}
		if resolved.use != "" {
			database = resolved.use
		}
		spans = append(spans, &analysis.ResolvedSpan{
			Type:             resolved.Type,
			Database:         switched,
			SourceColumns:    sources,
			PredicateColumns: analysis.ColumnSet{},
			Results:          []analysis.QuerySpanResult{},
		})
	}
	return spans, nil
}

// metadataTableNames names each table of sources as its database's metadata
// does, matching case-insensitively; a table the catalog lacks keeps its
// written name. databases caches each database's metadata.
func metadataTableNames(ctx context.Context, load func(context.Context, string) (*metadata.DatabaseSchemaMetadata, error), databases map[string]*metadata.DatabaseSchemaMetadata, sources SourceColumnSet) (SourceColumnSet, error) {
	out := make(SourceColumnSet, len(sources))
	for resource := range sources {
		meta, ok := databases[resource.Database]
		if !ok {
			var err error
			var notFound *analysis.ResourceNotFoundError
			if meta, err = load(ctx, resource.Database); err != nil && !errors.As(err, &notFound) {
				return nil, err
			}
			databases[resource.Database] = meta
		}
		resource.Table = metadataTableName(meta, resource.Table)
		out[resource] = true
	}
	return out, nil
}

// metadataTableName returns the metadata spelling of the table, view or
// materialized view that name matches case-insensitively, preferring an exact
// match, or name when none matches.
func metadataTableName(meta *metadata.DatabaseSchemaMetadata, name string) string {
	folded := ""
	match := func(candidate string) bool {
		if candidate == name {
			return true
		}
		if folded == "" && strings.EqualFold(candidate, name) {
			folded = candidate
		}
		return false
	}
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			if match(table.GetName()) {
				return name
			}
		}
		for _, view := range schema.GetViews() {
			if match(view.GetName()) {
				return name
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if match(view.GetName()) {
				return name
			}
		}
	}
	if folded != "" {
		return folded
	}
	return name
}

var _ analysis.ChangeExtractor = Engine

// ExtractChanges reports what the statements write, an unqualified name in the
// default database. A statement without a node changes nothing, and a resource
// that names no table, such as an INSERT into a table ID, is dropped.
func (engine) ExtractChanges(request analysis.ChangeRequest, statements []analysis.ParsedStatement) (*analysis.Changes, error) {
	changes := &analysis.Changes{}
	for _, statement := range statements {
		if statement.Node == nil {
			continue
		}
		node, ok := statement.Node.(ast.Node)
		if !ok {
			return nil, errors.New("expected astNode for Doris")
		}
		statementChanges := ExtractChangedResources(node, request.DefaultDatabase, statement.Text)
		for _, resource := range statementChanges.Resources {
			if resource.DatabaseOnly || resource.Table != "" {
				changes.Resources = append(changes.Resources, resource)
			}
		}
		for _, text := range statementChanges.DMLStatements {
			changes.DMLStatements = append(changes.DMLStatements, analysis.DMLStatement{Text: text, Shape: statementShape(text)})
		}
		changes.DMLCount += statementChanges.DMLCount
		changes.InsertCount += statementChanges.InsertCount
	}
	return changes, nil
}

// syntaxError positions the first parse error of text, which starts at base in
// the script; any other error is returned as is.
func syntaxError(text string, err error, base analysis.Position) error {
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) {
		return err
	}
	return &analysis.SyntaxError{
		Position:   analysis.PositionAt(text, parseErr.Position).Shift(base),
		Message:    parseErr.Error(),
		RawMessage: parseErr.Message,
	}
}
