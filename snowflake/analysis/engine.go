package analysis

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/parser"
)

// Engine is Snowflake's implementation of the omni/analysis capability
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
	_ analysis.QuerySpanResolver = Engine
)

// Parse parses each non-empty segment Split returns into the segment's first
// node. A syntax error is positioned in the script, and its message names that
// position.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	var parsed []analysis.ParsedStatement
	for _, segment := range splitScript(script) {
		if segment.Empty {
			continue
		}
		file, err := parser.Parse(segment.Text)
		if err != nil {
			return nil, syntaxError(segment.Text, err, analysis.PositionAt(script, segment.Start))
		}
		if file == nil || len(file.Stmts) == 0 {
			return nil, errors.New("statement yielded no parse tree")
		}
		parsed = append(parsed, analysis.ParsedStatement{Statement: segment, Node: file.Stmts[0]})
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
		Message:    fmt.Sprintf("Syntax error at line %d:%d \n%s", position.Line, position.Column, parseErr.Message),
		RawMessage: parseErr.Message,
	}
}

// QuerySpans resolves each statement in the default database, or the one an
// earlier USE switched to, and the default schema. A table missing from the
// catalog sets the span's NotFoundError, with the tables the statement
// accesses as its SourceColumns.
func (engine) QuerySpans(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	relations := &relationLookup{catalog: request.Catalog, databases: map[string]*analysis.Lookup{}}
	return resolveStatements(request, statements, func(database, statement string) (*analysis.ResolvedSpan, string, error) {
		return querySpan(ctx, request, database, statement, relations)
	}, func(span *analysis.ResolvedSpan, database string) {
		if span != nil {
			span.Database = database
		}
	})
}

// resolveStatements resolves the statements in order, each in the default
// database or in the one an earlier USE switched to, which setDatabase records
// on its result.
func resolveStatements[T any](
	request analysis.QuerySpanRequest,
	statements []analysis.QuerySpanStatement,
	resolve func(database, statement string) (result T, use string, err error),
	setDatabase func(result T, database string),
) ([]T, error) {
	results := make([]T, 0, len(statements))
	database := request.DefaultDatabase
	for _, statement := range statements {
		result, use, err := resolve(database, statement.Text)
		if err != nil {
			return nil, syntaxError(statement.Text, err, statement.Start)
		}
		if database != request.DefaultDatabase {
			setDatabase(result, database)
		}
		if use != "" {
			database = use
		}
		results = append(results, result)
	}
	return results, nil
}

// requestOptions are the options that resolve a statement of request in
// database.
func requestOptions(ctx context.Context, request analysis.QuerySpanRequest, database string) resolveOptions {
	return resolveOptions{
		DefaultDatabase:     database,
		DefaultSchema:       request.DefaultSchema,
		IgnoreCaseSensitive: request.IgnoreCaseSensitive,
		ResolveTable: func(database, schema, table string) (*Table, error) {
			return lookupTable(ctx, request.Catalog, database, schema, table)
		},
	}
}

func querySpan(ctx context.Context, request analysis.QuerySpanRequest, database, statement string, relations *relationLookup) (*analysis.ResolvedSpan, string, error) {
	span, use, err := resolveQuerySpan(statement, requestOptions(ctx, request, database))
	if err == nil && span != nil && span.Type == analysis.Select {
		access := &analysis.StatementAccess{Tables: span.SourceColumns, TablesBehindViews: analysis.ColumnSet{}, Unexpanded: analysis.ColumnSet{}}
		relations.expand(ctx, access)
		span.TablesBehindViews = access.TablesBehindViews
	}
	if err == nil || errors.Is(err, errMixUserSystemTables) {
		return span, use, err
	}
	var resolveErr *resolveError
	if !errors.As(err, &resolveErr) {
		return nil, "", err
	}
	var notFound *analysis.ResourceNotFoundError
	if errors.As(resolveErr.Err, &notFound) {
		return &analysis.ResolvedSpan{Type: resolveErr.Type, SourceColumns: resolveErr.SourceColumns, Results: []analysis.QuerySpanResult{}, NotFoundError: notFound}, use, nil
	}
	return nil, "", resolveErr.Err
}

// lookupTable finds a table, a view or a stream by its folded names, which must
// match the catalog's spelling exactly. An empty database or schema name
// matches any listed one but looks up the empty name itself.
func lookupTable(ctx context.Context, catalog analysis.Catalog, databaseName, schemaName, tableName string) (*Table, error) {
	if catalog.ListDatabaseNames == nil || catalog.GetDatabase == nil {
		return nil, errors.New("the catalog cannot look tables up")
	}
	databaseNames, err := catalog.ListDatabaseNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all databases: %w", err)
	}
	notFound := &analysis.ResourceNotFoundError{Database: &databaseName, Schema: &schemaName, Table: &tableName}
	if !listed(databaseNames, databaseName) {
		return nil, notFound
	}
	database, err := catalog.GetDatabase(ctx, databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to get database %s: %w", databaseName, err)
	}
	if database == nil {
		return nil, fmt.Errorf("database metadata for database %q not found (database not synced)", databaseName)
	}
	// A lookup that ignores case can find another spelling.
	schema := database.Lookup(true).Schema(schemaName)
	if schema == nil || schema.Proto().GetName() != schemaName {
		return nil, notFound
	}
	if table := schema.Table(tableName); table != nil && table.GetName() == tableName {
		return &Table{Name: tableName, Columns: columnNames(table.GetColumns())}, nil
	}
	if table := schema.ExternalTable(tableName); table != nil && table.GetName() == tableName {
		return &Table{Name: tableName, Columns: columnNames(table.GetColumns())}, nil
	}
	if view := schema.View(tableName); view != nil && view.GetName() == tableName {
		return &Table{Name: tableName, Columns: columnNames(view.GetColumns()), View: true, Definition: view.GetDefinition()}, nil
	}
	if view := schema.MaterializedView(tableName); view != nil && view.GetName() == tableName {
		return &Table{Name: tableName, Columns: columnNames(view.GetColumns()), View: true, Definition: view.GetDefinition()}, nil
	}
	for _, stream := range schema.Proto().GetStreams() {
		if stream.GetName() == tableName {
			of, errs := parser.ParseObjectName(stream.GetTableName())
			if len(errs) > 0 {
				return nil, fmt.Errorf("the relation of the stream %s is not known: %w", tableName, &errs[0])
			}
			return &Table{Name: tableName, StreamOf: of}, nil
		}
	}
	return nil, notFound
}

func columnNames(columns []*metadata.ColumnMetadata) []string {
	names := make([]string, 0, len(columns))
	for _, column := range columns {
		names = append(names, column.GetName())
	}
	return names
}

// listed reports whether names holds name, or any name when name is empty.
func listed(names []string, name string) bool {
	return name == "" && len(names) > 0 || slices.Contains(names, name)
}
