package analysis

import (
	"context"
	"errors"
	"fmt"

	crrawparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// Engine is CockroachDB's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter          = Engine
	_ analysis.Parser            = Engine
	_ analysis.Diagnoser         = Engine
	_ analysis.QueryValidator    = Engine
	_ analysis.Explainer         = Engine
	_ analysis.ResultLimiter     = Engine
	_ analysis.QuerySpanResolver = Engine
	_ analysis.ChangeExtractor   = Engine
)

// Split cuts the script lexically; a segment's text ends at its own
// semicolon.
func (engine) Split(script string) ([]analysis.Statement, error) {
	return splitScript(script), nil
}

func splitScript(script string) []analysis.Statement {
	segments := SplitSegments(script)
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

// Parse returns the script's segments: an empty one without a node, and a
// non-empty one once per statement CockroachDB's parser reads from it in the
// whole script, which drops one it reads none from. A syntax error is
// positioned in the script.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	text := parseText(script)
	stmts, err := crrawparser.Parse(text)
	if err != nil {
		info := extractParseErrorInfo(text, err)
		position := analysis.PositionAt(script, info.Position)
		return nil, &analysis.SyntaxError{
			Position:   position,
			Message:    fmt.Sprintf("Syntax error at line %d: %s", position.Line, info.Message),
			RawMessage: info.Message,
		}
	}
	// The parser reads one statement per span, so a statement belongs to the
	// segment its span starts in.
	spans := scanStmtSpans(text)
	if len(spans) != len(stmts) {
		return nil, fmt.Errorf("CockroachDB's parser read %d statements from %d spans", len(stmts), len(spans))
	}
	var parsed []analysis.ParsedStatement
	next := 0
	for _, segment := range splitScript(script) {
		if segment.Empty {
			parsed = append(parsed, analysis.ParsedStatement{Statement: segment})
			continue
		}
		for ; next < len(spans) && spans[next].start < segment.End; next++ {
			parsed = append(parsed, analysis.ParsedStatement{Statement: segment, Node: ParsedStatement{stmt: stmts[next]}})
		}
	}
	return parsed, nil
}

// Diagnose reports the script's first syntax error.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	diagnostics := []analysis.Diagnostic{}
	err := Diagnose(script)
	if err == nil {
		return diagnostics
	}
	return append(diagnostics, analysis.Diagnostic{
		Start:    analysis.PositionAt(script, err.Offset),
		Severity: analysis.SeverityError,
		Message:  err.Message,
	})
}

// ValidateQuery returns the parser's own error for a script it rejects.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	return ValidateQuery(script)
}

// Explain plans with EXPLAIN, or EXPLAIN (DISTSQL) for JSON, whose diagram link
// is the one machine-readable plan CockroachDB returns.
func (engine) Explain(statement string, format analysis.ExplainFormat) (string, error) {
	return ExplainStatement(statement, format == analysis.ExplainFormatJSON)
}

// ResultLimit wraps in a CTE only what RewriteResultLimit refuses: an empty
// script, one it cannot parse, or several statements.
func (engine) ResultLimit(statement string, limit int, _ string) string {
	rewritten, err := RewriteResultLimit(statement, limit)
	if err != nil {
		return fmt.Sprintf("WITH result AS (\n%s\n) SELECT * FROM result LIMIT %d;", analysis.TrimStatement(statement), limit)
	}
	return rewritten
}

// QuerySpans resolves each statement in the default database, or the one an
// earlier statement switched to, against the default database's search path,
// with a selected schema other than public before public, and then, when no
// schema is selected, as the script's earlier statements changed it. A syntax
// error is positioned in its statement's own text.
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
	switch request.DefaultSchema {
	case "":
	case "public":
		searchPath = []string{"public"}
	default:
		searchPath = []string{request.DefaultSchema, "public"}
	}
	paths := newSearchPathTracker(searchPath)
	paths.autocommit = true
	for _, statement := range statements {
		// The driver sets the selected schema's search path before each
		// statement.
		if request.DefaultSchema != "" {
			paths.current, paths.session = paths.initial, paths.initial
		}
		span, err := querySpan(ctx, request, statement.Text, paths)
		if err != nil {
			return nil, fmt.Errorf("failed to get query span from statement: %s: %w", statement.Text, err)
		}
		spans = append(spans, span)
	}
	return spans, nil
}

// querySpan resolves statement under paths' current database and search path,
// then records the change it makes to them.
func querySpan(ctx context.Context, request analysis.QuerySpanRequest, statement string, paths *searchPathTracker) (*analysis.ResolvedSpan, error) {
	stmt, err := parseSpanStatement(statement)
	if err != nil {
		var syntaxErr *SyntaxError
		if errors.As(err, &syntaxErr) {
			return nil, spanSyntaxError(statement, syntaxErr)
		}
		return nil, err
	}
	database := request.DefaultDatabase
	if paths.database != nil {
		database = *paths.database
	}
	span, err := resolveStatementSpan(stmt, ResolveOptions{
		DefaultDatabase: database,
		SearchPath:      paths.current,
		Catalog: Catalog{GetDatabase: func(name string) (Database, error) {
			database, err := request.Catalog.GetDatabase(ctx, name)
			if err != nil || database == nil {
				return nil, err
			}
			return lookupDatabase{database.Lookup(true)}, nil
		}},
	})
	if err != nil {
		return nil, err
	}
	if database != request.DefaultDatabase {
		span.Database = database
	}
	// A plain EXPLAIN runs nothing, so it calls nothing.
	_, explain := stmt.(*tree.Explain)
	if !paths.apply(stmt) || (!explain && callsSetConfig(statement)) {
		span.Type = analysis.QueryTypeUnknown
	}
	return span, nil
}

// spanSyntaxError positions a span's syntax error at the parser's offset in the
// statement, or at its start when the parser did not locate it.
func spanSyntaxError(statement string, err *SyntaxError) *analysis.SyntaxError {
	if err.Position < 0 {
		return &analysis.SyntaxError{Position: analysis.Position{Line: 1, Column: 1}, Message: err.Error()}
	}
	return &analysis.SyntaxError{Position: analysis.PositionAt(statement, err.Position), Message: err.Error(), RawMessage: err.Error()}
}

// lookupDatabase is a synced database's Database, through the caller's name
// matching.
type lookupDatabase struct{ lookup *analysis.Lookup }

func (d lookupDatabase) Metadata() *metadata.DatabaseSchemaMetadata { return d.lookup.Metadata() }

func (d lookupDatabase) GetTable(schema, table string) *metadata.TableMetadata {
	return d.lookup.Schema(schema).Table(table)
}

func (d lookupDatabase) SearchRelation(searchPath []string, name string) (string, string) {
	return d.lookup.SearchRelation(searchPath, name)
}

// ExtractChanges reports what the statements write. Unqualified names resolve
// along the default schema alone, or else the default database's search path,
// or else public. Each statement's Node is a ParsedStatement.
func (engine) ExtractChanges(request analysis.ChangeRequest, statements []analysis.ParsedStatement) (*analysis.Changes, error) {
	stmts := make([]ParsedStatement, 0, len(statements))
	for _, statement := range statements {
		stmt, ok := statement.Node.(ParsedStatement)
		if !ok {
			return nil, errors.New("expected CockroachDB AST")
		}
		stmts = append(stmts, stmt)
	}
	var setting string
	var lookup *analysis.Lookup
	if request.Database != nil {
		setting = request.Database.Metadata.GetSearchPath()
		lookup = request.Database.Lookup(true)
	}
	searchPath := []string{request.DefaultSchema}
	if request.DefaultSchema == "" {
		// An empty search path means public.
		searchPath = analysis.SearchPath(setting)
	}
	extracted := ExtractChangedResourcesFromParsed(stmts, request.DefaultDatabase, searchPath, changeLookup{lookup})
	changes := &analysis.Changes{Resources: extracted.Resources, DMLCount: extracted.DMLCount, InsertCount: extracted.InsertCount}
	for _, database := range extracted.Databases {
		changes.Resources = append(changes.Resources, analysis.ChangedResource{Database: database, DatabaseOnly: true})
	}
	// A statement's search path is set only when it differs from the initial
	// one, which is never empty.
	for _, dml := range extracted.DMLStatements {
		text, shape := dml.Text, statementShape(dml.Text)
		if dml.SearchPath != nil {
			text, shape = analysis.WithSearchPath(text, dml.SearchPath), analysis.WithSearchPath(shape, dml.SearchPath)
		}
		changes.DMLStatements = append(changes.DMLStatements, analysis.DMLStatement{Text: text, Shape: shape})
	}
	return changes, nil
}

// changeLookup is a synced database's ChangeMetadata, through the caller's
// name matching; a nil lookup finds nothing.
type changeLookup struct{ lookup *analysis.Lookup }

func (m changeLookup) RelationSchema(searchPath []string, name string) string {
	for _, schemaName := range searchPath {
		s := m.lookup.Schema(schemaName)
		if s.Table(name) != nil || s.View(name) != nil || s.MaterializedView(name) != nil {
			return schemaName
		}
	}
	return ""
}

func (m changeLookup) IndexTable(searchPath []string, name string) (string, string, bool) {
	return m.lookup.SearchIndex(searchPath, name)
}
