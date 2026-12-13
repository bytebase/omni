package analysis

import (
	"context"
	"errors"
	"fmt"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/redshift"
	"github.com/bytebase/omni/redshift/parser"
)

// Engine is Redshift's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter          = Engine
	_ analysis.Parser            = Engine
	_ analysis.StatementRanger   = Engine
	_ analysis.Diagnoser         = Engine
	_ analysis.QueryValidator    = Engine
	_ analysis.Explainer         = Engine
	_ analysis.ChangeExtractor   = Engine
	_ analysis.QuerySpanResolver = Engine
)

// Split cuts the script lexically; a segment's text ends at its own
// semicolon.
func (engine) Split(script string) ([]analysis.Statement, error) {
	return splitScript(script), nil
}

func splitScript(script string) []analysis.Statement {
	segments := redshift.Split(script)
	if len(segments) == 0 {
		return nil
	}
	statements := make([]analysis.Statement, 0, len(segments))
	for _, s := range segments {
		statements = append(statements, analysis.Statement{
			Text:  s.Text,
			Empty: s.Empty(),
			Start: s.ByteStart,
			End:   s.ByteEnd,
		})
	}
	return statements
}

// Parse returns each non-empty segment once per statement it holds, which drops
// one holding none. A syntax error is positioned in the script.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	var parsed []analysis.ParsedStatement
	for _, segment := range splitScript(script) {
		if segment.Empty {
			continue
		}
		statements, err := redshift.Parse(segment.Text)
		if err != nil {
			return nil, syntaxError(segment.Text, err, analysis.PositionAt(script, segment.Start))
		}
		for _, statement := range statements {
			if statement.Empty() {
				continue
			}
			parsed = append(parsed, analysis.ParsedStatement{Statement: segment, Node: statement.AST})
		}
	}
	return parsed, nil
}

// syntaxError converts a parse error in text, which starts at base in the
// script, into a *analysis.SyntaxError. Any other error is returned as is.
func syntaxError(text string, err error, base analysis.Position) error {
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) {
		return err
	}
	position := analysis.PositionAt(text, parseErr.Position).Shift(base)
	return &analysis.SyntaxError{
		Position:   position,
		Message:    fmt.Sprintf("Syntax error at line %d: %s", position.Line, parseErr.Message),
		RawMessage: parseErr.Message,
	}
}

// ExtractChanges reports what the request's script writes, re-parsing the
// script rather than reading the statements.
func (engine) ExtractChanges(request analysis.ChangeRequest, _ []analysis.ParsedStatement) (*analysis.Changes, error) {
	extracted, err := ExtractChangedResources(request.Script, request.DefaultDatabase, request.DefaultSchema)
	if err != nil {
		return nil, err
	}
	changes := &analysis.Changes{Resources: extracted.Resources, DMLCount: extracted.DMLCount, InsertCount: extracted.InsertCount}
	for _, text := range extracted.DMLStatements {
		changes.DMLStatements = append(changes.DMLStatements, analysis.DMLStatement{Text: text, Shape: statementShape(text)})
	}
	return changes, nil
}

// QuerySpans resolves each statement against the default database's search
// path, or the default schema alone when one is set, and then, when none is,
// as the script's earlier statements changed it. A syntax error is positioned
// in the script.
func (engine) QuerySpans(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	if request.Catalog.GetDatabase == nil {
		return nil, errors.New("the catalog cannot look databases up")
	}
	spans := make([]*analysis.ResolvedSpan, 0, len(statements))
	if len(statements) == 0 {
		return spans, nil
	}
	database, err := request.Catalog.GetDatabase(ctx, request.DefaultDatabase)
	if err != nil {
		return nil, fmt.Errorf("failed to get database metadata for database %q: %w", request.DefaultDatabase, err)
	}
	if database == nil {
		return nil, fmt.Errorf("database metadata for database %q not found (database not synced)", request.DefaultDatabase)
	}
	searchPath := analysis.SearchPath(database.Metadata.GetSearchPath())
	if request.DefaultSchema != "" {
		searchPath = []string{request.DefaultSchema}
	}
	script := &scriptSearchPath{initial: searchPath}
	script.changes.Autocommit = true
	for _, statement := range statements {
		// The driver sets the selected schema's search path before each
		// statement.
		if request.DefaultSchema != "" {
			script.changes = redshift.SearchPathTracker{Autocommit: true}
		}
		span, err := querySpan(ctx, request, statement, script)
		if err != nil {
			return nil, err
		}
		spans = append(spans, span)
	}
	return spans, nil
}

func querySpan(ctx context.Context, request analysis.QuerySpanRequest, statement analysis.QuerySpanStatement, script *scriptSearchPath) (*analysis.ResolvedSpan, error) {
	resolver := newQuerySpanResolver(request.DefaultDatabase, script.current(), func(name string) (*metadata.DatabaseSchemaMetadata, error) {
		database, err := request.Catalog.GetDatabase(ctx, name)
		if err != nil || database == nil {
			return nil, err
		}
		return database.Metadata, nil
	})
	resolver.scriptSearchPath = script
	span, err := resolver.getQuerySpan(statement.Text)
	if err != nil {
		return nil, syntaxError(statement.Text, err, statement.Start)
	}
	return span, nil
}
