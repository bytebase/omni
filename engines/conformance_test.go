package engines

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
)

// validStatement is a statement each engine accepts, for an engine that does
// not accept the default one. Its ";" in a string and a comment ends nothing.
var validStatement = map[engine.Kind]string{
	engine.Cassandra: "SELECT a FROM t WHERE b = ';' /* ; */",
	engine.DynamoDB:  "SELECT * FROM t WHERE a = ';' /* ; */",
}

// TestConformance runs each capability an engine has on the same scripts and
// checks the rules its interface documents.
func TestConformance(t *testing.T) {
	for _, kind := range kinds() {
		t.Run(kind.String(), func(t *testing.T) {
			if has[analysis.DocumentMasker](kind) {
				t.Skip("a document engine speaks no SQL; its own package tests its syntax")
			}
			valid := cmp.Or(validStatement[kind], "SELECT ';' /* ; */")
			two := valid + ";\n" + valid + ";"
			// The error is on line 2, at or after "é", which a column counted
			// in bytes would place one further.
			broken := valid + ";\nSELECT é FROM;"
			noStatements := []string{"", " \n\t", "-- c\n"}

			if splitter, ok := Capability[analysis.Splitter](kind); ok {
				for _, script := range append(slices.Clone(noStatements), two, broken) {
					segments, err := splitter.Split(script)
					if err != nil {
						t.Errorf("Split(%q): %v", script, err)
					}
					end := 0
					for _, s := range segments {
						if s.Start != end || s.Text != script[s.Start:s.End] {
							t.Errorf("Split(%q) segment %+v does not follow %d", script, s, end)
						}
						end = s.End
					}
					if end != len(script) {
						t.Errorf("Split(%q) ends at %d, not the script's end", script, end)
					}
					want := 0
					if script == two || script == broken {
						want = 2
					}
					if got := len(slices.DeleteFunc(segments, func(s analysis.Statement) bool { return s.Empty })); got != want {
						t.Errorf("Split(%q) has %d statements, want %d", script, got, want)
					}
				}
			}

			var parsed []analysis.ParsedStatement
			if parser, ok := Capability[analysis.Parser](kind); ok {
				for _, script := range noStatements {
					if statements, err := parser.Parse(script); len(statements) != 0 || err != nil {
						t.Errorf("Parse(%q) = %+v, %v; want no statements", script, statements, err)
					}
				}
				var err error
				if parsed, err = parser.Parse(two); len(parsed) != 2 || err != nil || slices.ContainsFunc(parsed, func(s analysis.ParsedStatement) bool { return s.Node == nil }) {
					t.Errorf("Parse(%q) = %+v, %v; want two statements", two, parsed, err)
				}
				// An engine whose parser does not cover its language keeps the
				// statement it rejects, with no node.
				statements, err := parser.Parse(broken)
				if err != nil || len(statements) != 2 || statements[1].Node != nil {
					checkSyntaxError(t, "Parse", err, 2)
				}
			}

			if validator, ok := Capability[analysis.QueryValidator](kind); ok {
				for _, script := range append(noStatements, two) {
					if _, _, err := validator.ValidateQuery(script); err != nil {
						t.Errorf("ValidateQuery(%q): %v", script, err)
					}
				}
				// A validator may decline a script without parsing it.
				if _, _, err := validator.ValidateQuery(broken); err != nil {
					checkSyntaxError(t, "ValidateQuery", err, 2)
				}
				if _, _, err := validator.ValidateQuery("-- c\nSELECT é FROM;"); err != nil {
					checkSyntaxError(t, "ValidateQuery", err, 2)
				}
			}

			spans, resolvesSpans := Capability[analysis.QuerySpanResolver](kind)
			accesses, resolvesAccesses := Capability[analysis.AccessResolver](kind)
			if resolvesSpans || resolvesAccesses {
				database := &analysis.Database{Name: "db", Metadata: &metadata.DatabaseSchemaMetadata{Name: "db"}}
				request := analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: analysis.Catalog{
					ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"db"}, nil },
					GetDatabase:       func(context.Context, string) (*analysis.Database, error) { return database, nil },
				}}
				statement := analysis.QuerySpanStatement{Text: "SELECT é FROM", Start: analysis.Position{Line: 2, Column: 1}}
				if resolvesSpans {
					_, err := spans.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{statement})
					checkSyntaxError(t, "QuerySpans", err, 2)
				}
				if resolvesAccesses {
					_, err := accesses.Accesses(context.Background(), request, []analysis.QuerySpanStatement{statement})
					checkSyntaxError(t, "Accesses", err, 2)
				}
			}

			if diagnoser, ok := Capability[analysis.Diagnoser](kind); ok {
				for _, script := range append(noStatements, two) {
					if diagnostics := diagnoser.Diagnose(script); len(diagnostics) != 0 {
						t.Errorf("Diagnose(%q) = %+v, want none", script, diagnostics)
					}
				}
				diagnostics := diagnoser.Diagnose(broken)
				if len(diagnostics) == 0 {
					t.Errorf("Diagnose(%q) reports nothing", broken)
				}
				for i, d := range diagnostics {
					if d.Start.Line != 2 || slices.Contains(diagnostics[:i], d) {
						t.Errorf("Diagnose(%q) = %+v, want each once on line 2", broken, diagnostics)
						break
					}
				}
			}

			if ranger, ok := Capability[analysis.StatementRanger](kind); ok {
				if ranges := ranger.StatementRanges(two); len(ranges) != 2 {
					t.Errorf("StatementRanges(%q) = %+v, want two", two, ranges)
				}
			}

			if extractor, ok := Capability[analysis.ChangeExtractor](kind); ok && parsed != nil {
				if _, err := extractor.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db", Script: two}, parsed); err != nil {
					t.Errorf("ExtractChanges with no synced database: %v", err)
				}
			}

			if liner, ok := Capability[analysis.SingleLiner](kind); ok {
				if got, err := liner.SingleLine("SELECT\n  1 -- c\n"); got != "SELECT 1" || err != nil {
					t.Errorf("SingleLine = %q, %v; want %q", got, err, "SELECT 1")
				}
			}
		})
	}
}

// checkSyntaxError checks that err is a *analysis.SyntaxError, not wrapped,
// on line in "SELECT é FROM;", columns counted in code points.
func checkSyntaxError(t *testing.T, call string, err error, line int) {
	t.Helper()
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) || err != error(syntaxErr) {
		t.Errorf("%s error is %T %v, want a *analysis.SyntaxError", call, err, err)
		return
	}
	if p := syntaxErr.Position; p.Line != line || p.Column < 1 || p.Column > len("SELECT é FROM;")-1 {
		t.Errorf("%s error is at %d:%d, want line %d within the statement", call, p.Line, p.Column, line)
	}
}

// TestQuerySpansWithoutCatalog holds QuerySpans to Catalog's contract: a nil
// function is something the caller knows nothing of, not a panic. Accesses
// needs no catalog to say what a statement names.
func TestQuerySpansWithoutCatalog(t *testing.T) {
	for _, kind := range kinds() {
		spans, resolvesSpans := Capability[analysis.QuerySpanResolver](kind)
		accesses, resolvesAccesses := Capability[analysis.AccessResolver](kind)
		if !resolvesSpans && !resolvesAccesses {
			continue
		}
		t.Run(kind.String(), func(t *testing.T) {
			statement := analysis.QuerySpanStatement{Text: "SELECT a FROM t", Start: analysis.Position{Line: 1, Column: 1}}
			if resolvesSpans {
				spans, err := spans.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db"}, []analysis.QuerySpanStatement{statement})
				if err == nil && len(spans) != 1 {
					t.Errorf("got %d spans and no error", len(spans))
				}
			}
			if resolvesAccesses {
				accesses, err := accesses.Accesses(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db"}, []analysis.QuerySpanStatement{statement})
				if err != nil || len(accesses) != 1 || len(accesses[0].Tables) != 1 || len(accesses[0].Unexpanded) != 1 {
					t.Errorf("Accesses = %+v, %v; want t, unexpanded", accesses, err)
				}
			}
		})
	}
}

// TestQuerySpansOfUnreadableView fails for an engine that reports a stored
// view it cannot parse as a syntax error in the query that reads it, or that
// cannot say what the query accesses.
func TestQuerySpansOfUnreadableView(t *testing.T) {
	database := &analysis.Database{Name: "db", Metadata: &metadata.DatabaseSchemaMetadata{Name: "db"}}
	for _, schema := range []string{"", "public", "dbo"} {
		database.Metadata.Schemas = append(database.Metadata.Schemas, &metadata.SchemaMetadata{
			Name:  schema,
			Views: []*metadata.ViewMetadata{{Name: "v", Definition: "CREATE VIEW v AS SELECT a FROM WHERE", Columns: []*metadata.ColumnMetadata{{Name: "a", Type: "int"}}}},
		})
	}
	get := func(context.Context, string) (*analysis.Database, error) { return database, nil }
	request := analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: analysis.Catalog{
		ListDatabaseNames:   func(context.Context) ([]string, error) { return []string{"db"}, nil },
		GetDatabase:         get,
		GetInstanceDatabase: func(ctx context.Context, _, name string) (*analysis.Database, error) { return get(ctx, name) },
	}}
	for _, kind := range kinds() {
		spans, resolvesSpans := Capability[analysis.QuerySpanResolver](kind)
		accesses, resolvesAccesses := Capability[analysis.AccessResolver](kind)
		if !resolvesSpans && !resolvesAccesses {
			continue
		}
		t.Run(kind.String(), func(t *testing.T) {
			statements := []analysis.QuerySpanStatement{{Text: "SELECT a FROM v", Start: analysis.Position{Line: 1, Column: 1}}}
			if resolvesSpans {
				_, err := spans.QuerySpans(context.Background(), request, statements)
				if syntaxErr, ok := errors.AsType[*analysis.SyntaxError](err); ok {
					t.Errorf("the query is valid, got %v", syntaxErr)
				}
			}
			if resolvesAccesses {
				accesses, err := accesses.Accesses(context.Background(), request, statements)
				if err != nil || len(accesses) != 1 || !maps.Equal(accesses[0].Tables, accesses[0].Unexpanded) || len(accesses[0].Tables) != 1 {
					t.Errorf("Accesses = %+v, %v; want v, unexpanded", accesses, err)
				}
			}
		})
	}
}
