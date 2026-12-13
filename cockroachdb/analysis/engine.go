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

// Parse returns each non-empty segment once per statement CockroachDB's parser
// reads from it in the whole script, which drops one it reads none from. A
// syntax error is positioned in the script.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	text := parseText(script)
	stmts, err := crrawparser.Parse(text)
	if err != nil {
		return nil, syntaxError(script, err)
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
			continue
		}
		for ; next < len(spans) && spans[next].start < segment.End; next++ {
			parsed = append(parsed, analysis.ParsedStatement{Statement: segment, Node: ParsedStatement{stmt: stmts[next]}})
		}
	}
	return parsed, nil
}

// syntaxError positions the parser's error for script in the script.
func syntaxError(script string, err error) *analysis.SyntaxError {
	info := extractParseErrorInfo(parseText(script), err)
	position := analysis.PositionAt(script, info.Position)
	return &analysis.SyntaxError{
		Position:   position,
		Message:    fmt.Sprintf("Syntax error at line %d: %s", position.Line, info.Message),
		RawMessage: info.Message,
	}
}

// QuerySpans resolves each statement in the default database, or the one an
// earlier statement switched to, against the default database's search path,
// with a selected schema other than public before public, and then, when no
// schema is selected, as the script's earlier statements changed it.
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
		span, err := querySpan(ctx, request, statement, paths)
		if err != nil {
			return nil, err
		}
		spans = append(spans, span)
	}
	return spans, nil
}

// querySpan resolves statement under paths' current database and search path,
// then records the change it makes to them.
func querySpan(ctx context.Context, request analysis.QuerySpanRequest, statement analysis.QuerySpanStatement, paths *searchPathTracker) (*analysis.ResolvedSpan, error) {
	stmts, err := Parse(statement.Text)
	if err != nil {
		return nil, spanSyntaxError(statement, err)
	}
	if len(stmts) != 1 {
		return nil, fmt.Errorf("expected exactly 1 statement, got %d", len(stmts))
	}
	stmt := stmts[0].AST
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
	if !paths.apply(stmt) || (!explain && callsSetConfig(statement.Text)) {
		span.Type = analysis.QueryTypeUnknown
	}
	return span, nil
}

// spanSyntaxError positions the parser's error for a span's statement in the
// script. Its message is the parser's own, without the position.
func spanSyntaxError(statement analysis.QuerySpanStatement, err error) *analysis.SyntaxError {
	offset := extractParseErrorInfo(statement.Text, err).Position
	return &analysis.SyntaxError{Position: analysis.PositionAt(statement.Text, offset).Shift(statement.Start), Message: err.Error(), RawMessage: err.Error()}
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
