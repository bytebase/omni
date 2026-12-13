package analysis

import (
	"errors"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
	cassandraparser "github.com/bytebase/omni/cassandra/parser"
	"github.com/bytebase/omni/metadata"
)

// corpusCase is one row of testdata/query_span.yaml. The goldens were recorded
// from the query-span extractor Bytebase shipped for Cassandra — the behavior
// this package replaces — so they are the parity bar, never re-recorded against
// this implementation. Two kinds of row are exceptions, written rather than
// recorded from the old extractor: the trailing `SELECT * FROM user_summary`
// rows pin the later behavior change that expands a star over a view, against
// what Cassandra records for a materialized view, and the WRITETIME row takes
// the column name and lineage Cassandra's result metadata gives
// (testdata/span.tsv).
type corpusCase struct {
	Statement        string           `yaml:"statement"`
	DefaultKeyspace  string           `yaml:"defaultKeyspace"`
	WithMetadata     bool             `yaml:"withMetadata"`
	Error            bool             `yaml:"error"`
	Type             int              `yaml:"type"`
	Results          []corpusResult   `yaml:"results"`
	SourceColumns    []corpusResource `yaml:"sourcecolumns"`
	PredicateColumns []corpusResource `yaml:"predicatecolumns"`
}

type corpusResult struct {
	Name           string           `yaml:"name"`
	SourceColumns  []corpusResource `yaml:"sourcecolumns"`
	IsPlainField   bool             `yaml:"isplainfield"`
	SelectAsterisk bool             `yaml:"selectasterisk"`
}

type corpusResource struct {
	Database string `yaml:"database"`
	Table    string `yaml:"table"`
	Column   string `yaml:"column"`
}

// corpusMetadata is the keyspace fixture the withMetadata rows expand against.
// user_summary is a view: a materialized view reaches a synced Cassandra
// snapshot that way (system_schema.views), with its own column list.
func corpusMetadata() *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{
		Name: "test_keyspace",
		Schemas: []*metadata.SchemaMetadata{{
			Name: "",
			Tables: []*metadata.TableMetadata{
				{Name: "users", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "name"}, {Name: "email"}, {Name: "secret"}}},
				{Name: "products", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "name"}}},
			},
			Views: []*metadata.ViewMetadata{
				{Name: "user_summary", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "name"}}},
			},
		}},
	}
}

func corpusOptions(withMetadata bool) ResolveOptions {
	opts := ResolveOptions{DefaultKeyspace: "test_keyspace"}
	if withMetadata {
		opts.GetDatabaseMetadata = func(keyspace string) (*metadata.DatabaseSchemaMetadata, error) {
			if keyspace != "test_keyspace" {
				return nil, nil
			}
			return corpusMetadata(), nil
		}
	}
	return opts
}

func renderResources(set analysis.ColumnSet) []corpusResource {
	out := make([]corpusResource, 0, len(set))
	for r := range set {
		out = append(out, corpusResource{Database: r.Database, Table: r.Table, Column: r.Column})
	}
	slices.SortFunc(out, func(a, b corpusResource) int {
		return compareResource(a, b)
	})
	return out
}

func compareResource(a, b corpusResource) int {
	as, bs := a.Database+"\x00"+a.Table+"\x00"+a.Column, b.Database+"\x00"+b.Table+"\x00"+b.Column
	switch {
	case as < bs:
		return -1
	case as > bs:
		return 1
	}
	return 0
}

func renderResults(results []analysis.QuerySpanResult) []corpusResult {
	if len(results) == 0 {
		return nil
	}
	out := make([]corpusResult, 0, len(results))
	for _, r := range results {
		out = append(out, corpusResult{
			Name:           r.Name,
			SourceColumns:  renderResources(r.SourceColumns),
			IsPlainField:   r.IsPlainField,
			SelectAsterisk: r.SelectAsterisk,
		})
	}
	return out
}

// TestQuerySpanCorpus replays the recorded corpus through the package.
func TestQuerySpanCorpus(t *testing.T) {
	raw, err := os.ReadFile("testdata/query_span.yaml")
	require.NoError(t, err)
	var cases []corpusCase
	require.NoError(t, yaml.Unmarshal(raw, &cases))
	require.NotEmpty(t, cases)

	for i, tc := range cases {
		t.Run(tc.Statement, func(t *testing.T) {
			span, err := resolveQuerySpan(tc.Statement, corpusOptions(tc.WithMetadata))
			if tc.Error {
				require.Errorf(t, err, "case %d", i+1)
				// The adapter turns the raw parse error into Bytebase's
				// SyntaxError, so the error must carry the parser's position.
				var parseErr *cassandraparser.ParseError
				require.Truef(t, errors.As(err, &parseErr), "case %d: error %T is not a *parser.ParseError", i+1, err)
				return
			}
			require.NoErrorf(t, err, "case %d", i+1)
			require.Equal(t, analysis.QueryType(tc.Type), span.Type, "case %d", i+1)
			require.Equal(t, tc.SourceColumns, renderResources(span.SourceColumns), "case %d source columns", i+1)
			require.Equal(t, tc.PredicateColumns, renderResources(span.PredicateColumns), "case %d predicate columns", i+1)
			require.Equal(t, tc.Results, renderResults(span.Results), "case %d results", i+1)
		})
	}
}

// TestQuerySpanMultiStatement: the span covers exactly one statement.
func TestQuerySpanMultiStatement(t *testing.T) {
	_, err := resolveQuerySpan("SELECT * FROM a; SELECT * FROM b", corpusOptions(false))
	require.EqualError(t, err, "expecting only one statement to get query span, but got 2")
}

// TestQuerySpanMetadataError: a failed metadata lookup fails the span. Answering
// a SelectAsterisk marker instead would read as a statement that touches no
// column after a transient store failure, which no consumer can tell from a
// statement that genuinely reads nothing.
func TestQuerySpanMetadataError(t *testing.T) {
	errStore := errors.New("store unavailable")
	span, err := resolveQuerySpan("SELECT * FROM users", ResolveOptions{
		DefaultKeyspace: "test_keyspace",
		GetDatabaseMetadata: func(string) (*metadata.DatabaseSchemaMetadata, error) {
			return nil, errStore
		},
	})
	require.Error(t, err)
	require.Nil(t, span)
	require.ErrorContains(t, err, `failed to get database metadata for keyspace "test_keyspace"`)
	require.ErrorIs(t, err, errStore)

	// A keyspace the caller does not hold is not an error: the star stays a
	// SelectAsterisk marker so the read is still recorded.
	span, err = resolveQuerySpan("SELECT * FROM users", ResolveOptions{
		DefaultKeyspace: "test_keyspace",
		GetDatabaseMetadata: func(string) (*metadata.DatabaseSchemaMetadata, error) {
			return nil, nil
		},
	})
	require.NoError(t, err)
	require.Equal(t, []analysis.QuerySpanResult{{SourceColumns: analysis.ColumnSet{}, SelectAsterisk: true}}, span.Results)
}

// TestQuerySpanStarOverView expands a star over a view the way a table's is
// expanded: from the relation's own ordered column list.
func TestQuerySpanStarOverView(t *testing.T) {
	span, err := resolveQuerySpan("SELECT * FROM user_summary", corpusOptions(true))
	require.NoError(t, err)
	require.Equal(t, []analysis.QuerySpanResult{
		{Name: "id", SourceColumns: analysis.ColumnSet{{Database: "test_keyspace", Table: "user_summary", Column: "id"}: true}, IsPlainField: true},
		{Name: "name", SourceColumns: analysis.ColumnSet{{Database: "test_keyspace", Table: "user_summary", Column: "name"}: true}, IsPlainField: true},
	}, span.Results)
}

// TestQuerySpanStarTableNotFound: a star over a table the keyspace metadata
// does not describe stays unexpanded rather than dropping the read.
func TestQuerySpanStarTableNotFound(t *testing.T) {
	span, err := resolveQuerySpan("SELECT * FROM missing", corpusOptions(true))
	require.NoError(t, err)
	require.Len(t, span.Results, 1)
	require.True(t, span.Results[0].SelectAsterisk)
	require.Empty(t, span.Results[0].SourceColumns)
}

// Each statement kind the extractor classifies, written as the corpus writes
// it.
func TestQuerySpanTypesEachStatementKind(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      analysis.QueryType
	}{
		{"SELECT * FROM t", analysis.Select},
		{"DESCRIBE CLUSTER", analysis.SelectInfoSchema},
		{"DESCRIBE KEYSPACES", analysis.SelectInfoSchema},
		{"DESC TABLE ks.t", analysis.SelectInfoSchema},
		{"LIST ALL", analysis.SelectInfoSchema},
		{"LIST ROLES", analysis.SelectInfoSchema},
		{"LIST USERS", analysis.SelectInfoSchema},
		{"INSERT INTO t (a) VALUES (1)", analysis.DML},
		{"BEGIN BATCH INSERT INTO t (a) VALUES (1); APPLY BATCH", analysis.DML},
		{"TRUNCATE t", analysis.DML},
		{"USE ks", analysis.DML},
		{"CREATE TABLE t (a int PRIMARY KEY)", analysis.DDL},
		{"CREATE ROLE a", analysis.DDL},
		{"ALTER ROLE a WITH LOGIN = true", analysis.DDL},
		{"DROP ROLE a", analysis.DDL},
		{"CREATE USER a", analysis.DDL},
		{"ALTER USER a SUPERUSER", analysis.DDL},
		{"DROP USER a", analysis.DDL},
		{"GRANT ALL ON KEYSPACE ks TO a", analysis.DDL},
		{"REVOKE ALL ON KEYSPACE ks FROM a", analysis.DDL},
		{"GRANT a TO a", analysis.DDL},
		{"REVOKE a FROM a", analysis.DDL},
		{"ADD IDENTITY a TO ROLE a", analysis.DDL},
		{"DROP IDENTITY a", analysis.DDL},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			span, err := resolveQuerySpan(tc.statement, ResolveOptions{DefaultKeyspace: "ks"})
			if err != nil {
				t.Fatalf("resolveQuerySpan(%q): %v", tc.statement, err)
			}
			if span.Type != tc.want {
				t.Errorf("resolveQuerySpan(%q).Type = %s, want %s", tc.statement, span.Type, tc.want)
			}
		})
	}
}

// TestQueryTypeListsEveryStatementNode fails when cassandra/ast declares a
// statement node queryType has no case for, so a new node gets its type on
// purpose rather than from the default. RawStmt wraps a statement and is never
// one.
func TestQueryTypeListsEveryStatementNode(t *testing.T) {
	statements := map[string]bool{}
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join("..", "ast", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := goparser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*goast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				name := spec.(*goast.TypeSpec).Name.Name
				if strings.HasSuffix(name, "Stmt") && name != "RawStmt" {
					statements[name] = true
				}
			}
		}
	}
	if len(statements) == 0 {
		t.Fatal("no statement node found in cassandra/ast")
	}

	file, err := goparser.ParseFile(fset, "query_span.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*goast.FuncDecl)
		if !ok || fn.Name.Name != "queryType" {
			continue
		}
		goast.Inspect(fn.Body, func(n goast.Node) bool {
			if clause, ok := n.(*goast.CaseClause); ok {
				for _, expr := range clause.List {
					if star, ok := expr.(*goast.StarExpr); ok {
						if sel, ok := star.X.(*goast.SelectorExpr); ok {
							listed[sel.Sel.Name] = true
						}
					}
				}
			}
			return true
		})
	}
	var missing []string
	for name := range statements {
		if !listed[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("queryType has no case for %s", strings.Join(missing, ", "))
	}
}
