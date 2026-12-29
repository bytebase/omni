package analysis

import (
	"context"
	"errors"
	"fmt"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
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
	segments := parser.Split(script)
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
		nodes, err := parseNodes(segment.Text)
		if err != nil {
			return nil, syntaxError(segment.Text, err, analysis.PositionAt(script, segment.Start))
		}
		for _, node := range nodes {
			parsed = append(parsed, analysis.ParsedStatement{Statement: segment, Node: node})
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
	extracted, err := extractChangedResources(request.Script, request.DefaultDatabase, request.DefaultSchema)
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
	return resolveStatements(ctx, request, statements, (*querySpanResolver).getQuerySpan)
}

// resolveStatements calls resolve for each statement with a resolver for the
// search path the statement runs under, which records what the statement does
// to it for the ones after. A syntax error is positioned in the script. A
// catalog that cannot look databases up has none of the statements' tables.
func resolveStatements[T any](ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement, resolve func(q *querySpanResolver, statement string) (T, error)) ([]T, error) {
	results := make([]T, 0, len(statements))
	if len(statements) == 0 {
		return results, nil
	}
	get := request.Catalog.GetDatabase
	var setting string
	if get == nil {
		get = func(context.Context, string) (*analysis.Database, error) { return nil, nil }
	} else {
		database, err := get(ctx, request.DefaultDatabase)
		if err != nil {
			return nil, fmt.Errorf("failed to get database metadata for database %q: %w", request.DefaultDatabase, err)
		}
		if database == nil {
			return nil, fmt.Errorf("database metadata for database %q not found (database not synced)", request.DefaultDatabase)
		}
		setting = database.Metadata.GetSearchPath()
	}
	searchPath := analysis.SearchPath(setting)
	if request.DefaultSchema != "" {
		searchPath = []string{request.DefaultSchema}
	}
	script := &scriptSearchPath{initial: searchPath}
	script.changes.Autocommit = true
	for _, statement := range statements {
		// The driver sets the selected schema's search path before each
		// statement.
		if request.DefaultSchema != "" {
			script.changes = searchPathTracker{Autocommit: true}
		}
		resolver := newQuerySpanResolver(request.DefaultDatabase, script.current(), func(name string) (*metadata.DatabaseSchemaMetadata, error) {
			database, err := get(ctx, name)
			if err != nil || database == nil {
				return nil, err
			}
			return database.Metadata, nil
		})
		resolver.scriptSearchPath = script
		result, err := resolve(resolver, statement.Text)
		if err != nil {
			return nil, syntaxError(statement.Text, err, statement.Start)
		}
		results = append(results, result)
	}
	return results, nil
}
