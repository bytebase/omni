package analysis

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
)

// Engine is SQL Server's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter       = Engine
	_ analysis.Parser         = Engine
	_ analysis.Diagnoser      = Engine
	_ analysis.QueryValidator = Engine
	_ analysis.ResultLimiter  = Engine
)

// Split returns mssql.Split's segments; a GO separator is an empty segment.
func (engine) Split(script string) ([]analysis.Statement, error) {
	return splitScript(script), nil
}

func splitScript(script string) []analysis.Statement {
	segments := mssql.Split(script)
	if len(segments) == 0 {
		return nil
	}
	statements := make([]analysis.Statement, 0, len(segments))
	for _, s := range segments {
		statements = append(statements, analysis.Statement{
			Text:  script[s.ByteStart:s.ByteEnd],
			Empty: s.Empty,
			Start: s.ByteStart,
			End:   s.ByteEnd,
		})
	}
	return statements
}

// Parse parses each non-empty segment and returns one statement per node it
// holds, each carrying its segment and positioned in its text. A syntax error
// is positioned in the script.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	if err := parseBatches(script); err != nil {
		return nil, err
	}
	var parsed []analysis.ParsedStatement
	for _, segment := range splitScript(script) {
		if segment.Empty {
			continue
		}
		list, err := parser.ParseStatement(segment.Text)
		if err != nil {
			return nil, segmentSyntaxError(script, segment, err)
		}
		for _, node := range list.Items {
			parsed = append(parsed, analysis.ParsedStatement{Statement: segment, Node: node})
		}
	}
	return parsed, nil
}

// parseBatches parses whole each batch, the text between GO lines that the
// driver sends as one request, and holds it to where SQL Server lets each
// statement stand (mssql.ParseScript): every segment parsed alone is its
// batch's first, so `SELECT 1; my_proc;` and `SELECT 1; CREATE VIEW ...` pass
// segment by segment.
func parseBatches(script string) error {
	batcher := NewBatcher(script)
	for {
		command, err := batcher.Next()
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if err == nil && command == nil {
			continue
		}
		batch := batcher.Batch()
		if batch.Text != "" {
			if _, parseErr := mssql.ParseScript(batch.Text); parseErr != nil {
				return segmentSyntaxError(script, analysis.Statement{Text: batch.Text, Start: batch.Start}, parseErr)
			}
		}
		if err != nil {
			return nil
		}
		batcher.Reset()
	}
}

func segmentSyntaxError(script string, segment analysis.Statement, err error) error {
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) {
		return err
	}
	position := analysis.PositionAt(segment.Text, parseErr.Position).Shift(analysis.PositionAt(script, segment.Start))
	return &analysis.SyntaxError{
		Position:   position,
		Message:    fmt.Sprintf("Syntax error at line %d: %s", position.Line, parseErr.Message),
		RawMessage: parseErr.Message,
	}
}

// Diagnose reports the script's first syntax error. An error the parser did
// not locate is marked at the script's start.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	diagnostics := []analysis.Diagnostic{}
	err := Diagnose(script)
	if err == nil {
		return diagnostics
	}
	position := analysis.Position{Line: 1, Column: 1}
	if err.Offset >= 0 {
		position = analysis.PositionAt(err.Text, err.Offset)
	}
	return append(diagnostics, analysis.Diagnostic{
		Start:    position,
		Severity: analysis.SeverityError,
		Message:  err.Message,
	})
}

// ValidateQuery returns the parser's own error for a script it rejects.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	statements, err := mssql.ParseScript(script)
	if err != nil {
		return false, false, err
	}
	valid, allQuery := ValidateQuery(statements)
	return valid, allQuery, nil
}

// ResultLimit wraps a statement it cannot rewrite in a CTE.
func (engine) ResultLimit(statement string, limit int, _ string) string {
	rewritten, err := mssql.StatementWithResultLimit(statement, limit)
	if err != nil {
		return fmt.Sprintf("WITH result AS (%s) SELECT TOP %d * FROM result;", analysis.TrimStatement(statement), limit)
	}
	return rewritten
}

var _ analysis.QuerySpanResolver = Engine

// QuerySpans resolves the statements as one batch: the temp tables, plan
// options and USE a statement declares hold for the ones after it. A span
// leaves out Untraced.
func (engine) QuerySpans(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	opts := ResolveOptions{
		DefaultSchema:       request.DefaultSchema,
		IgnoreCaseSensitive: request.IgnoreCaseSensitive,
		ServerCaseSensitive: request.CaseSensitiveDatabaseNames,
		Catalog:             spanCatalog(ctx, request.Catalog),
		TempTables:          map[string]*TempTable{},
		PlanOutput:          map[string]bool{},
	}
	if err := useDatabase(ctx, request.Catalog, &opts, request.DefaultDatabase); err != nil {
		return nil, err
	}
	spans := make([]*analysis.ResolvedSpan, 0, len(statements))
	for _, statement := range statements {
		span, use, err := resolveQuerySpan(statement.Text, opts)
		if err != nil {
			return nil, err
		}
		var database string
		if opts.DefaultDatabase != request.DefaultDatabase {
			database = opts.DefaultDatabase
		}
		if use != "" {
			name, err := request.Catalog.DatabaseName(ctx, use)
			if err != nil {
				return nil, err
			}
			if err := useDatabase(ctx, request.Catalog, &opts, name); err != nil {
				return nil, err
			}
		}
		spans = append(spans, &analysis.ResolvedSpan{
			Type:              span.Type,
			Database:          database,
			ExplainAnalyze:    span.ExplainAnalyze,
			SourceColumns:     span.SourceColumns,
			TablesBehindViews: span.TablesBehindViews,
			Results:           span.Results,
			PredicateColumns:  span.PredicateColumns,
			NotFoundError:     span.NotFoundError,
		})
	}
	return spans, nil
}

// useDatabase makes database the one opts resolves unqualified names in, with
// the case rule of its catalog collation.
func useDatabase(ctx context.Context, catalog analysis.Catalog, opts *ResolveOptions, database string) error {
	opts.DefaultDatabase = database
	opts.CaseSensitiveNames = false
	if catalog.GetDatabase == nil || database == "" {
		return nil
	}
	metadata, err := catalog.GetDatabase(ctx, database)
	if err != nil {
		return err
	}
	opts.CaseSensitiveNames = metadata != nil && metadata.Metadata.GetCaseSensitiveNames()
	return nil
}

func spanCatalog(ctx context.Context, catalog analysis.Catalog) Catalog {
	var c Catalog
	if list := catalog.ListDatabaseNames; list != nil {
		c.ListDatabaseNames = func() ([]string, error) { return list(ctx) }
	}
	if get := catalog.GetDatabase; get != nil {
		// A database whose catalog collation is case-sensitive is indexed by
		// its names as written, whatever ObjectCaseSensitive the caller set.
		caseSensitive := map[*analysis.Database]*analysis.Lookup{}
		c.GetDatabase = func(name string) (Database, error) {
			database, err := get(ctx, name)
			if err != nil || database == nil {
				return nil, err
			}
			if !database.Metadata.GetCaseSensitiveNames() {
				return lookupDatabase{lookup: database.Lookup(false)}, nil
			}
			if caseSensitive[database] == nil {
				caseSensitive[database] = analysis.NewLookup(database.Metadata, true, true)
			}
			return lookupDatabase{lookup: caseSensitive[database], caseSensitive: true}, nil
		}
	}
	return c
}

// lookupDatabase is a synced database's Database, through the caller's name
// matching.
type lookupDatabase struct {
	lookup        *analysis.Lookup
	caseSensitive bool
}

// CaseSensitiveNames reports whether the database's catalog collation is
// case-sensitive.
func (d lookupDatabase) CaseSensitiveNames() bool { return d.caseSensitive }

func (d lookupDatabase) ListSchemaNames() []string { return d.lookup.ListSchemaNames() }

func (d lookupDatabase) GetSchema(name string) Schema {
	schema := d.lookup.Schema(name)
	if schema == nil {
		return nil
	}
	return lookupSchema{schema}
}

type lookupSchema struct{ schema *analysis.SchemaLookup }

func (s lookupSchema) ListTableNames() []string { return s.schema.ListTableNames() }

func (s lookupSchema) GetTable(name string) *metadata.TableMetadata { return s.schema.Table(name) }

func (s lookupSchema) ListViewNames() []string { return s.schema.ListViewNames() }

func (s lookupSchema) GetView(name string) *metadata.ViewMetadata { return s.schema.View(name) }

var _ analysis.ChangeExtractor = Engine

// ExtractChanges reports what the statements write, resolving unqualified
// names in the default database and schema, dbo when none is set. A statement
// without a node changes nothing.
func (engine) ExtractChanges(request analysis.ChangeRequest, statements []analysis.ParsedStatement) (*analysis.Changes, error) {
	schema := request.DefaultSchema
	if schema == "" {
		schema = "dbo"
	}
	changes := &analysis.Changes{}
	for _, statement := range statements {
		if statement.Node == nil {
			continue
		}
		node, ok := statement.Node.(ast.Node)
		if !ok {
			return nil, errors.New("expected AST for MSSQL")
		}
		appendChanges(changes, ExtractChangedResources(node, request.DefaultDatabase, schema, statement.Text))
	}
	return changes, nil
}

func appendChanges(changes *analysis.Changes, statement StatementChanges) {
	changes.Resources = append(changes.Resources, statement.Resources...)
	for _, text := range statement.DMLStatements {
		changes.DMLStatements = append(changes.DMLStatements, analysis.DMLStatement{Text: text, Shape: statementShape(text)})
	}
	changes.DMLCount += statement.DMLCount
	changes.InsertCount += statement.InsertCount
}

var _ analysis.BackupGenerator = Engine

// Backups backs up the script's UPDATE and DELETE statements, whose
// unqualified tables are in the source database, into the backup database.
// A backup's positions are TransformDMLToSelect's.
func (e engine) Backups(ctx context.Context, request analysis.BackupRequest, script string) ([]analysis.Backup, error) {
	stmts, err := e.parseForBackup(script)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare transformation: failed to parse statement: %w", err)
	}
	var databases []string
	if list := request.Catalog.ListDatabaseNames; list != nil {
		if databases, err = list(ctx); err != nil {
			return nil, fmt.Errorf("failed to list databases: %w", err)
		}
	}
	backups, err := TransformDMLToSelect(stmts, request.SourceDatabase, request.BackupDatabase, request.TablePrefix, request.CaseSensitive, request.CaseSensitiveDatabaseNames, databases)
	if err != nil {
		return nil, err
	}
	result := make([]analysis.Backup, 0, len(backups))
	for _, backup := range backups {
		result = append(result, analysis.Backup{
			Statement:    backup.Statement,
			SourceSchema: backup.SourceSchema,
			SourceTable:  backup.SourceTableName,
			BackupTable:  backup.TargetTableName,
			Start:        analysis.Position(backup.StartPosition),
			End:          analysis.Position(backup.EndPosition),
		})
	}
	return result, nil
}

// BackupComment records the source database, schema, dbo when empty, and table
// in the MS_Description of the backup table, which Backups writes into dbo.
// The statement runs in the backup database from any connection.
func (e engine) BackupComment(request analysis.BackupCommentRequest) (string, error) {
	schema := request.SourceSchema
	if schema == "" {
		schema = defaultSchema
	}
	comment, err := e.StringLiteral(analysis.BackupCommentText(request.Label, request.SourceDatabase, schema, request.SourceTable))
	if err != nil {
		return "", err
	}
	table, err := e.StringLiteral(request.BackupTable)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("EXEC %s.sys.sp_addextendedproperty 'MS_Description', %s, 'SCHEMA', '%s', 'TABLE', %s", e.QuoteIdentifier(request.BackupDatabase), comment, defaultSchema, table), nil
}

// RestoreSQL restores the rows the UPDATE and DELETE statements in the
// backup's range changed, writing them back into the source table, which an
// unqualified name finds in dbo.
func (e engine) RestoreSQL(ctx context.Context, request analysis.RestoreRequest) (string, error) {
	stmts, err := e.parseForBackup(request.Script)
	if err != nil {
		return "", fmt.Errorf("failed to extract single SQL: failed to parse statement: %v", err)
	}
	var dmls []BackedUpDML
	var sqls []string
	for _, dml := range BackedUpDMLs(stmts) {
		if analysis.InRange(analysis.Position(dml.StartPosition), analysis.Position(dml.EndPosition), request.Start, request.End) {
			dmls = append(dmls, dml)
			sqls = append(sqls, dml.SQL)
		}
	}
	if len(dmls) == 0 {
		return "", errors.New("no original SQL")
	}
	table, err := analysis.LookUpRestoreTable(ctx, request, defaultSchema, false, func(string) error {
		return errors.New("database metadata is nil")
	})
	if err != nil {
		return "", err
	}
	var nodes []ast.Node
	for _, dml := range dmls {
		if changesTable(dml.Node, request.SourceDatabase, table.Schema, request.SourceTable) {
			nodes = append(nodes, dml.Node)
		}
	}
	if len(nodes) == 0 {
		return "", analysis.StatementNotFoundError(request)
	}
	return RestoreSQL(nodes, RestoreOptions{
		OriginalDatabase: request.SourceDatabase,
		OriginalSchema:   table.Schema,
		OriginalTable:    request.SourceTable,
		BackupDatabase:   request.BackupDatabase,
		BackupTable:      request.BackupTable,
		Table:            table.Table,
		PrimaryKey:       table.PrimaryKey,
		OriginalSQL:      strings.Join(sqls, ";\n") + ";",
	})
}

// parseForBackup is Parse's statements with where each starts in the script.
func (e engine) parseForBackup(script string) ([]ParsedStatement, error) {
	parsed, err := e.Parse(script)
	if err != nil {
		return nil, err
	}
	positions := analysis.NewPositions(script)
	stmts := make([]ParsedStatement, 0, len(parsed))
	for _, statement := range parsed {
		node, _ := statement.Node.(ast.Node)
		start := positions.At(statement.Start)
		stmts = append(stmts, ParsedStatement{Text: statement.Text, Node: node, StartLine: start.Line, StartColumn: start.Column - 1})
	}
	return stmts, nil
}
