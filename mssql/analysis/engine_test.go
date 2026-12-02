package analysis

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/internal/testcontainer"
	"github.com/bytebase/omni/mssql/parser"
)

func TestEngineSplitAndParse(t *testing.T) {
	script := "SELECT 1;\nGO\nSELECT 2;"
	segments := Engine.Split(script)
	if len(segments) != 3 || segments[0].Text != "SELECT 1;" || !segments[1].Empty || segments[2].Text != "\nSELECT 2;" {
		t.Fatalf("Split = %+v", segments)
	}
	for _, s := range segments {
		if script[s.Start:s.End] != s.Text {
			t.Fatalf("segment %+v does not tile the script", s)
		}
	}

	parsed, err := Engine.Parse(script)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 2 || parsed[1].Text != "\nSELECT 2;" {
		t.Fatalf("Parse kept %d statements: %+v", len(parsed), parsed)
	}
	if _, ok := parsed[0].Node.(*ast.SelectStmt); !ok {
		t.Fatalf("node = %T", parsed[0].Node)
	}
	if parsed, err := Engine.Parse(""); err != nil || parsed != nil {
		t.Fatalf("Parse of an empty script = %#v, %v", parsed, err)
	}
}

func TestEngineParseErrorIsPositionedInTheScript(t *testing.T) {
	for script, want := range map[string]analysis.Position{
		"SELECT 1;\nSELECT * FROM;":             {Line: 2, Column: 14},
		"SELECT 1; SELECT * FROM;":              {Line: 1, Column: 24},
		"SELECT 1;\n  SELECT 2; SELECT * FROM;": {Line: 2, Column: 26},
	} {
		_, err := Engine.Parse(script)
		var syntaxErr *analysis.SyntaxError
		if !errors.As(err, &syntaxErr) || *syntaxErr != (analysis.SyntaxError{
			Position:   want,
			Message:    fmt.Sprintf(`Syntax error at line %d: syntax error at or near ";"`, want.Line),
			RawMessage: `syntax error at or near ";"`,
		}) {
			t.Fatalf("Parse(%q) err = %#v", script, err)
		}
		if diagnostics := Engine.Diagnose(script); len(diagnostics) != 1 || diagnostics[0].Start != want {
			t.Fatalf("Diagnose(%q) = %+v", script, diagnostics)
		}
	}
}

// A procedure named without EXEC is a call only as its batch's first
// statement, which a segment parsed alone always is.
func TestEngineParseReadsEachBatchWhole(t *testing.T) {
	for script, want := range map[string]analysis.Position{
		"SELECT 1; SELEC 2;":                   {Line: 1, Column: 11},
		"SELECT 1;\nGO\nSELECT 2; my_proc;":    {Line: 3, Column: 11},
		"my_proc\nGO\nSELECT 2;\n  my_proc 1;": {Line: 4, Column: 3},
	} {
		_, err := Engine.Parse(script)
		var syntaxErr *analysis.SyntaxError
		if !errors.As(err, &syntaxErr) || syntaxErr.Position != want || !strings.HasPrefix(syntaxErr.RawMessage, "syntax error at or near") {
			t.Fatalf("Parse(%q) err = %#v", script, err)
		}
	}
	parsed, err := Engine.Parse("SELECT 1;\nGO\nmy_proc 1;\nGO 2\nmy_proc")
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 3 || parsed[1].Text != "\nmy_proc 1;" || parsed[2].Text != "\nmy_proc" {
		t.Fatalf("Parse = %+v", parsed)
	}
	if call, ok := parsed[1].Node.(*ast.ExecStmt); !ok || !call.Implied {
		t.Fatalf("node = %#v", parsed[1].Node)
	}
}

// A GO line ends its batch, so a statement whose last item is optional never
// reads it as that item. GO elsewhere is a name.
func TestEngineReadsAGoLineAsTheEndOfItsBatch(t *testing.T) {
	for script, text := range map[string]string{
		"SELECT 1;\nGO":           "SELECT 1;",
		"UPDATE STATISTICS a\nGO": "UPDATE STATISTICS a",
		"FETCH FROM GLOBAL\nGO":   "FETCH FROM GLOBAL",
		"my_proc\nGO -- end":      "my_proc",
		"ROLLBACK TRAN\r\n  go\t": "ROLLBACK TRAN",
		"BEGIN TRAN\nGO":          "BEGIN TRAN",
		"COMMIT\nGO 2":            "COMMIT",
	} {
		segments := Engine.Split(script)
		if len(segments) < 2 || segments[0].Text != text || !segments[1].Empty || !segments[len(segments)-1].Empty {
			t.Fatalf("Split(%q) = %+v", script, segments)
		}
		parsed, err := Engine.Parse(script)
		if err != nil || len(parsed) != 1 || parsed[0].Text != text {
			t.Fatalf("Parse(%q) = %+v, %v", script, parsed, err)
		}
		if diagnostics := Engine.Diagnose(script); len(diagnostics) != 0 {
			t.Fatalf("Diagnose(%q) = %+v", script, diagnostics)
		}
	}
	// The rest of a GO line is sqlcmd's comment, which no segment reads again.
	parsed, err := Engine.Parse("SELECT 1\nGO --(* note\nSELECT 2")
	if err != nil || len(parsed) != 2 || parsed[1].Text != "\nSELECT 2" {
		t.Fatalf("Parse = %+v, %v", parsed, err)
	}
	// A batch that ends early fails where it ends, before its GO line.
	end := analysis.Position{Line: 1, Column: 11}
	if diagnostics := Engine.Diagnose("SELECT 1 +\nGO"); len(diagnostics) != 1 || diagnostics[0].Start != end {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
	var syntaxErr *analysis.SyntaxError
	if _, err := Engine.Parse("SELECT 1 +\nGO"); !errors.As(err, &syntaxErr) || syntaxErr.Position != end {
		t.Fatalf("Parse err = %#v", err)
	}
	parsed, err = Engine.Parse("SELECT 1 GO")
	if err != nil || len(parsed) != 1 || parsed[0].Node.(*ast.SelectStmt).TargetList.Items[0].(*ast.ResTarget).Name != "GO" {
		t.Fatalf("Parse = %+v, %v", parsed, err)
	}
	if diagnostics := Engine.Diagnose("SELECT 1; GO"); len(diagnostics) != 1 || diagnostics[0].Start != (analysis.Position{Line: 1, Column: 11}) {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
}

// The batcher reads a line to its line feed, so a GO line with text after a
// lone carriage return separates nothing: SQL Server reads GO as an alias.
func TestEngineReadsAGoBeforeALoneCarriageReturnAsAName(t *testing.T) {
	for _, script := range []string{"SELECT 1\nGO\rSELECT 2", "SELECT 1\nGO -- c\rSELECT 2"} {
		list, err := parser.Parse(script)
		if err != nil || len(list.Items) != 2 || list.Items[0].(*ast.SelectStmt).TargetList.Items[0].(*ast.ResTarget).Name != "GO" {
			t.Fatalf("Parse(%q) = %v, %v", script, list, err)
		}
		for _, segment := range Engine.Split(script) {
			if segment.Empty {
				t.Fatalf("Split(%q) = %+v", script, Engine.Split(script))
			}
		}
		if diagnostics := Engine.Diagnose(script); len(diagnostics) != 0 {
			t.Fatalf("Diagnose(%q) = %+v", script, diagnostics)
		}
	}
	// Parse reads each segment as the script does, though one ends with GO.
	for _, script := range []string{"SELECT 1\nGO\rSELECT 2", "SELECT 1\nGO SELECT 2"} {
		parsed, err := Engine.Parse(script)
		if err != nil || len(parsed) != 2 || parsed[0].Text != "SELECT 1\nGO" || parsed[0].Node.(*ast.SelectStmt).TargetList.Items[0].(*ast.ResTarget).Name != "GO" {
			t.Fatalf("Engine.Parse(%q) = %+v, %v", script, parsed, err)
		}
	}
	if _, err := parser.Parse("SELECT 1\nGO 2\rSELECT 2"); err == nil {
		t.Fatal("Parse accepted GO 2 before a lone carriage return")
	}
	if list, err := parser.Parse("SELECT 1\nGO\r\r\nSELECT 2"); err != nil || len(list.Items) != 3 {
		t.Fatalf("Parse = %v, %v", list, err)
	}
}

// A statement after a procedure in its batch is the procedure's body, where
// RETURN may take a value.
func TestEngineParseReadsAStatementInItsBatch(t *testing.T) {
	parsed, err := Engine.Parse("CREATE PROCEDURE p AS SELECT 1\nRETURN 1\nGO\nSELECT 2")
	if err != nil || len(parsed) != 3 || parsed[1].Text != "\nRETURN 1" {
		t.Fatalf("Parse = %+v, %v", parsed, err)
	}
	if loc := ast.NodeLoc(parsed[1].Node.(ast.Node)); loc != (ast.Loc{Start: 1, End: 9}) {
		t.Fatalf("RETURN at %+v, want its place in its segment", loc)
	}
}

// SQL Server refuses a view after another statement in its batch (Msg 111),
// which Split still reads as two statements.
func TestEngineRefusesAStatementThatMustBeginItsBatch(t *testing.T) {
	script := "SELECT 1\nCREATE VIEW v AS SELECT 1 AS a"
	message := "'CREATE VIEW' must be the first statement in a query batch."
	_, err := Engine.Parse(script)
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) || *syntaxErr != (analysis.SyntaxError{
		Position:   analysis.Position{Line: 2, Column: 1},
		Message:    "Syntax error at line 2: " + message,
		RawMessage: message,
	}) {
		t.Fatalf("Parse err = %#v", err)
	}
	if diagnostics := Engine.Diagnose(script); len(diagnostics) != 1 || diagnostics[0].Start != (analysis.Position{Line: 2, Column: 1}) {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
	if _, _, err := Engine.ValidateQuery(script); err == nil {
		t.Fatal("ValidateQuery accepted")
	}
	if segments := Engine.Split(script); len(segments) != 2 || segments[1].Empty {
		t.Fatalf("Split = %+v", segments)
	}
	separated := "SELECT 1\nGO\nCREATE VIEW v AS SELECT 1 AS a"
	if parsed, err := Engine.Parse(separated); err != nil || len(parsed) != 2 {
		t.Fatalf("Parse = %+v, %v", parsed, err)
	}
	if diagnostics := Engine.Diagnose(separated); len(diagnostics) != 0 {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
	if _, _, err := Engine.ValidateQuery(separated); err != nil {
		t.Fatal(err)
	}
}

// SQL Server reports a block comment left open, nested or not, as Msg 113.
func TestEngineRejectsAnUnterminatedBlockComment(t *testing.T) {
	for _, script := range []string{"/* a /* b */", "SELECT 1; /* a /* b */", "SELECT 1\nGO\n/* a", "SELECT 1 /* a /* b */"} {
		_, err := Engine.Parse(script)
		var syntaxErr *analysis.SyntaxError
		if !errors.As(err, &syntaxErr) || syntaxErr.RawMessage != "unterminated block comment" {
			t.Fatalf("Parse(%q) err = %#v", script, err)
		}
		if diagnostics := Engine.Diagnose(script); len(diagnostics) != 1 {
			t.Fatalf("Diagnose(%q) = %+v", script, diagnostics)
		}
		if _, _, err := Engine.ValidateQuery(script); err == nil {
			t.Fatalf("ValidateQuery(%q) accepted", script)
		}
	}
}

// SQL Server ends a -- comment at a carriage return and nests block comments,
// so a GO line inside a comment separates nothing anywhere.
func TestEngineReadsCommentsAsTheServerDoes(t *testing.T) {
	parsed, err := Engine.Parse("SELECT 1 AS a --c\r, 2 AS b")
	if err != nil || len(parsed) != 1 || len(parsed[0].Node.(*ast.SelectStmt).TargetList.Items) != 2 {
		t.Fatalf("Parse = %+v, %v", parsed, err)
	}
	for _, script := range []string{"SELECT 1\n/* a /* b */\nGO\n*/\nSELECT 2", "SELECT 1 --c\r/* a\nGO\n*/\nSELECT 2"} {
		for _, segment := range Engine.Split(script) {
			if segment.Empty {
				t.Fatalf("Split(%q) = %+v", script, Engine.Split(script))
			}
		}
		if parsed, err := Engine.Parse(script); err != nil || len(parsed) != 2 {
			t.Fatalf("Parse(%q) = %+v, %v", script, parsed, err)
		}
	}
}

func TestEngineDiagnose(t *testing.T) {
	if diagnostics := Engine.Diagnose("SELECT 1;"); diagnostics == nil || len(diagnostics) != 0 {
		t.Fatalf("Diagnose of valid SQL = %#v", diagnostics)
	}
	diagnostics := Engine.Diagnose("SELECT 1; SELECT * FROM;")
	if len(diagnostics) != 1 || diagnostics[0].Start != (analysis.Position{Line: 1, Column: 24}) || diagnostics[0].Message != `syntax error at or near ";"` {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
}

func TestEngineValidateQueryAndLimit(t *testing.T) {
	if valid, allQuery, err := Engine.ValidateQuery("SET NOCOUNT ON; SELECT 1;"); err != nil || !valid || allQuery {
		t.Fatalf("ValidateQuery = %v %v %v", valid, allQuery, err)
	}
	var parseErr *parser.ParseError
	if _, _, err := Engine.ValidateQuery("SELECT FROM ;"); !errors.As(err, &parseErr) {
		t.Fatalf("ValidateQuery err = %#v, want the parser's own error", err)
	}
	if got := Engine.ResultLimit("SELECT * FROM dbo.t;", 10, ""); got != "SELECT TOP 10 * FROM dbo.t;" {
		t.Fatalf("ResultLimit = %q", got)
	}
	if got := Engine.ResultLimit("SELECT FROM ;", 10, ""); got != "WITH result AS (SELECT FROM) SELECT TOP 10 * FROM result;" {
		t.Fatalf("ResultLimit fallback = %q", got)
	}
}

func mssqlSpanCatalog() analysis.Catalog {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{
		{Name: "dbo", Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}}}},
		{Name: "s1", Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}}}},
	}}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"db"}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if name != "db" {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: db}, nil
		},
	}
}

func mssqlQuerySpans(t *testing.T, schema string, texts ...string) []*analysis.ResolvedSpan {
	t.Helper()
	statements := make([]analysis.QuerySpanStatement, 0, len(texts))
	for _, text := range texts {
		statements = append(statements, analysis.QuerySpanStatement{Text: text})
	}
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", DefaultSchema: schema, Catalog: mssqlSpanCatalog()}, statements)
	if err != nil {
		t.Fatal(err)
	}
	return spans
}

func TestEngineQuerySpansResolveInTheDefaultSchema(t *testing.T) {
	for schema, want := range map[string]string{"": "dbo", "s1": "s1"} {
		spans := mssqlQuerySpans(t, schema, "SELECT id FROM t")
		if len(spans[0].Results) != 1 || !spans[0].Results[0].SourceColumns[analysis.ColumnResource{Database: "db", Schema: want, Table: "t", Column: "id"}] {
			t.Fatalf("schema %q: spans = %+v", schema, spans[0])
		}
	}
}

func TestEngineQuerySpansCarryTheBatchStateAcrossStatements(t *testing.T) {
	spans := mssqlQuerySpans(t, "", "CREATE TABLE #t (c1 INT);", "SELECT c1 FROM #t;", "SET SHOWPLAN_XML ON;", "SELECT id FROM t;", "SET SHOWPLAN_XML OFF;", "SET STATISTICS XML ON;", "SELECT id FROM t;")
	if len(spans[1].Results) != 1 || spans[1].Results[0].Name != "c1" {
		t.Fatalf("temp table read = %+v", spans[1])
	}
	if spans[3].Type != Explain || spans[6].Type != Select || !spans[6].ExplainAnalyze {
		t.Fatalf("plan output: %+v, %+v", spans[3], spans[6])
	}
	if spans := mssqlQuerySpans(t, "", "SELECT id FROM t;"); spans[0].Type != Select || spans[0].ExplainAnalyze {
		t.Fatalf("a new script starts with no plan option on: %+v", spans[0])
	}
}

func TestEngineQuerySpansFollowTheDefaultDatabasesNameCase(t *testing.T) {
	table := func(name string, columns ...string) *metadata.TableMetadata {
		t := &metadata.TableMetadata{Name: name}
		for _, column := range columns {
			t.Columns = append(t.Columns, &metadata.ColumnMetadata{Name: column, Type: "int"})
		}
		return t
	}
	databases := map[string]*metadata.DatabaseSchemaMetadata{
		"csdb": {Name: "csdb", CaseSensitiveNames: true, Schemas: []*metadata.SchemaMetadata{
			{Name: "dbo", Tables: []*metadata.TableMetadata{table("T", "pub"), table("t", "secret")}},
		}},
		"cidb": {Name: "cidb", Schemas: []*metadata.SchemaMetadata{
			{Name: "dbo", Tables: []*metadata.TableMetadata{table("t", "secret"), table("u", "C"), table("p", "Region", "Amount", "Status")}, Views: []*metadata.ViewMetadata{
				{Name: "v", Definition: "CREATE VIEW dbo.v AS SELECT secret AS A, secret + 1 AS B FROM dbo.t"},
			}},
		}},
	}
	catalog := analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"cidb", "csdb"}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			db := databases[name]
			if db == nil {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: db}, nil
		},
	}
	// SQL Server's server collation here is case-insensitive, so database,
	// temp table and table variable names fold in csdb too.
	for _, tc := range []struct {
		database, statement string
		want                string
	}{
		{"csdb", "SELECT * FROM dbo.t", "csdb.dbo.t.secret"},
		{"csdb", "SELECT * FROM dbo.T", "csdb.dbo.T.pub"},
		{"csdb", "SELECT * FROM CSDB.dbo.t", "csdb.dbo.t.secret"},
		{"csdb", "SELECT * FROM DBO.t", "not found"},
		{"csdb", "SELECT t.secret FROM dbo.t", "csdb.dbo.t.secret"},
		{"cidb", "SELECT * FROM DBO.T", "cidb.dbo.t.secret"},
		{"csdb", "SELECT * FROM cidb.DBO.T", "cidb.dbo.t.secret"},
		{"cidb", "SELECT * FROM csdb.dbo.t", "csdb.dbo.t.secret"},
		{"cidb", "SELECT * FROM csdb.DBO.t", "not found"},
		{"csdb", "SELECT c FROM cidb.dbo.u", "cidb.dbo.u.C"},
		{"csdb", "SELECT x.c FROM cidb.dbo.u AS x", "cidb.dbo.u.C"},
		{"csdb", "SELECT T.secret FROM cidb.DBO.T", "cidb.dbo.t.secret"},
		{"csdb", "SELECT a FROM cidb.dbo.V", "cidb.dbo.t.secret"},
		{"csdb", "SELECT b FROM cidb.dbo.v", "cidb.dbo.t.secret"},
		{"csdb", "SELECT * FROM cidb.dbo.p PIVOT (SUM(amount) FOR status IN ([new])) x", "cidb.dbo.p.Region,cidb.dbo.p.Amount+cidb.dbo.p.Status"},
		{"csdb", "SELECT * FROM cidb.dbo.p UNPIVOT (v FOR k IN (amount, status)) x", "cidb.dbo.p.Region,cidb.dbo.p.Amount+cidb.dbo.p.Status,"},
	} {
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: tc.database, IgnoreCaseSensitive: true, Catalog: catalog}, []analysis.QuerySpanStatement{{Text: tc.statement}})
		if err != nil {
			t.Fatalf("%s in %s: %v", tc.statement, tc.database, err)
		}
		got := "not found"
		if spans[0].NotFoundError == nil {
			var results []string
			for _, result := range spans[0].Results {
				var sources []string
				for c := range result.SourceColumns {
					sources = append(sources, c.Database+"."+c.Schema+"."+c.Table+"."+c.Column)
				}
				slices.Sort(sources)
				results = append(results, strings.Join(sources, "+"))
			}
			got = strings.Join(results, ",")
		}
		if got != tc.want {
			t.Errorf("%s in %s reads %s, want %s", tc.statement, tc.database, got, tc.want)
		}
	}
	// tempdb holds temp tables and table variables, so their names and their
	// columns' fold too, but an alias of one does not.
	batch := []analysis.QuerySpanStatement{{Text: "CREATE TABLE #T (C INT);"}, {Text: "DECLARE @V TABLE (C INT);"}}
	reads := []string{"SELECT c FROM #t;", "SELECT #t.c FROM #T;", "SELECT #t.* FROM #T;", "SELECT c FROM #T AS X;", "SELECT c FROM @V;"}
	for _, text := range reads {
		batch = append(batch, analysis.QuerySpanStatement{Text: text})
	}
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "csdb", IgnoreCaseSensitive: true, Catalog: catalog}, batch)
	if err != nil {
		t.Fatal(err)
	}
	for i, text := range reads {
		if span := spans[i+2]; len(span.Results) != 1 || len(span.Results[0].SourceColumns) != 1 {
			t.Errorf("%s in csdb = %+v", text, span)
		}
	}
	if _, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "csdb", IgnoreCaseSensitive: true, Catalog: catalog}, []analysis.QuerySpanStatement{batch[0], {Text: "SELECT x.C FROM #T AS X;"}}); err == nil {
		t.Error("SELECT x.C FROM #T AS X in csdb resolved, want SQL Server's unbound identifier")
	}
	for _, text := range []string{"SELECT X.c FROM cidb.dbo.u AS x", "SELECT c FROM (SELECT C FROM cidb.dbo.u) s"} {
		if _, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "csdb", IgnoreCaseSensitive: true, Catalog: catalog}, []analysis.QuerySpanStatement{{Text: text}}); err == nil {
			t.Errorf("%s in csdb resolved, want SQL Server's unbound identifier", text)
		}
	}
	spans, err = Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "csdb", IgnoreCaseSensitive: true, Catalog: catalog}, []analysis.QuerySpanStatement{{Text: "CREATE TABLE #U (C INT, D INT);"}, {Text: "WITH x AS (SELECT C AS A, D AS a FROM #U) SELECT a FROM x;"}})
	if err != nil || len(spans[1].Results) != 1 || !spans[1].Results[0].SourceColumns[analysis.ColumnResource{Table: "#U", Column: "D"}] {
		t.Fatalf("a derived alias of a temp table column in csdb = %+v, %v", spans[1], err)
	}
}

func TestEngineQuerySpansFollowTheServersDatabaseNameCase(t *testing.T) {
	databases := map[string]*metadata.DatabaseSchemaMetadata{
		"Secret": {Name: "Secret", Schemas: []*metadata.SchemaMetadata{
			{Name: "dbo", Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "upper", Type: "int"}}}}},
		}},
		"secret": {Name: "secret", Schemas: []*metadata.SchemaMetadata{
			{Name: "dbo", Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "lower", Type: "int"}}}}},
		}},
	}
	catalog := analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"Secret", "secret"}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			db := databases[name]
			if db == nil {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: db}, nil
		},
	}
	read := func(caseSensitiveServer bool, statements ...string) (string, error) {
		var batch []analysis.QuerySpanStatement
		for _, text := range statements {
			batch = append(batch, analysis.QuerySpanStatement{Text: text})
		}
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "secret", IgnoreCaseSensitive: true, CaseSensitiveDatabaseNames: caseSensitiveServer, Catalog: catalog}, batch)
		if err != nil {
			return "", err
		}
		span := spans[len(spans)-1]
		if span.NotFoundError != nil {
			return "not found", nil
		}
		var sources []string
		for _, result := range span.Results {
			for c := range result.SourceColumns {
				sources = append(sources, c.Database+"."+c.Schema+"."+c.Table+"."+c.Column)
			}
		}
		slices.Sort(sources)
		return strings.Join(sources, ","), nil
	}
	// Each database's own collation is case-insensitive, so the names in it
	// fold whatever the server's collation does.
	for _, tc := range []struct {
		statement           string
		caseSensitiveServer bool
		want                string
	}{
		{"SELECT * FROM Secret.dbo.t", true, "Secret.dbo.t.upper"},
		{"SELECT * FROM secret.dbo.t", true, "secret.dbo.t.lower"},
		{"SELECT * FROM SECRET.dbo.t", true, "not found"},
		{"SELECT * FROM SECRET.dbo.t", false, "Secret.dbo.t.upper"},
		{"SELECT * FROM Secret.DBO.T", true, "Secret.dbo.t.upper"},
		{"SELECT * FROM DBO.T", true, "secret.dbo.t.lower"},
	} {
		got, err := read(tc.caseSensitiveServer, tc.statement)
		if err != nil {
			t.Fatalf("%s: %v", tc.statement, err)
		}
		if got != tc.want {
			t.Errorf("%s on a server that compares database names as written=%v reads %s, want %s", tc.statement, tc.caseSensitiveServer, got, tc.want)
		}
	}
	// tempdb's collation is the server's, so a temp table's name is written
	// as declared there.
	if got, err := read(true, "CREATE TABLE #T (C INT);", "SELECT C FROM #T;"); err != nil || got != "..#T.C" {
		t.Errorf("SELECT C FROM #T = %s, %v", got, err)
	}
	if got, err := read(true, "CREATE TABLE #T (C INT);", "SELECT C FROM #t;"); err == nil && got == "..#T.C" {
		t.Error("SELECT C FROM #t read #T on a case-sensitive server")
	}
}

func TestEngineQuerySpansReturnTheParsersError(t *testing.T) {
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: mssqlSpanCatalog()}, []analysis.QuerySpanStatement{{Text: "SELECT * FROM", Start: analysis.Position{Line: 3, Column: 1}}})
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) || err != error(parseErr) {
		t.Fatalf("err = %T %v", err, err)
	}
}

func mssqlChangeStatements(t *testing.T, script string) []analysis.ParsedStatement {
	t.Helper()
	statements, err := Engine.Parse(script)
	if err != nil {
		t.Fatal(err)
	}
	return statements
}

func TestEngineExtractChangesResolveInTheDefaultDatabaseAndSchema(t *testing.T) {
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db", DefaultSchema: "s1"}, mssqlChangeStatements(t, "UPDATE t SET a = 1;\nGO\nINSERT INTO other.dbo.t1 VALUES (1), (2);"))
	if err != nil {
		t.Fatal(err)
	}
	want := []analysis.ChangedResource{{Database: "db", Schema: "s1", Table: "t"}, {Database: "other", Schema: "dbo", Table: "t1"}}
	if !reflect.DeepEqual(changes.Resources, want) || changes.DMLCount != 1 || changes.InsertCount != 2 {
		t.Fatalf("changes = %+v", changes)
	}
	if !reflect.DeepEqual(changes.DMLStatements, []analysis.DMLStatement{{Text: "UPDATE t SET a = 1;", Shape: "UPDATE t SET a = ? ;"}}) {
		t.Fatalf("DML statements = %+v", changes.DMLStatements)
	}
}

func TestEngineExtractChangesResolveUnpinnedSchemaInDbo(t *testing.T) {
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db"}, mssqlChangeStatements(t, "UPDATE t SET a = 1;\nGO\nDELETE FROM s2.t2;"))
	if err != nil {
		t.Fatal(err)
	}
	want := []analysis.ChangedResource{{Database: "db", Schema: "dbo", Table: "t"}, {Database: "db", Schema: "s2", Table: "t2"}}
	if !reflect.DeepEqual(changes.Resources, want) {
		t.Fatalf("resources = %+v", changes.Resources)
	}
}

func TestEngineExtractChangesSkipANilNodeAndRejectAForeignOne(t *testing.T) {
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{}, []analysis.ParsedStatement{{Node: nil}})
	if err != nil || len(changes.Resources) != 0 {
		t.Fatalf("nil node: changes = %+v, err = %v", changes, err)
	}
	if _, err := Engine.ExtractChanges(analysis.ChangeRequest{}, []analysis.ParsedStatement{{Node: "not a node"}}); err == nil || err.Error() != "expected AST for MSSQL" {
		t.Fatalf("foreign node: err = %v", err)
	}
}

func mssqlBackupCatalog() analysis.Catalog {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "a", Type: "int"}},
			Indexes: []*metadata.IndexMetadata{{Name: "PK_T", Primary: true, Unique: true, Expressions: []string{"id"}}},
		}},
	}}}
	return analysis.Catalog{GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
		if name != "db" {
			return nil, nil
		}
		return &analysis.Database{Name: name, Metadata: db}, nil
	}}
}

func mssqlRestoreRequest(script string, backup analysis.Backup) analysis.RestoreRequest {
	return analysis.RestoreRequest{
		Script: script, SourceDatabase: "db", SourceTable: backup.SourceTable, BackupDatabase: "bbdataarchive", BackupTable: backup.BackupTable,
		Start: backup.Start, End: backup.End, Catalog: mssqlBackupCatalog(),
	}
}

// The restore quotes every UPDATE and DELETE in the range, on any table.
func TestEngineBackupsRoundTripThroughRestoreSQL(t *testing.T) {
	script := "UPDATE t SET a = 1 WHERE id = 1\nGO\nDELETE FROM t1;\nUPDATE t SET a = 2 WHERE id = 2;"
	backups, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db", BackupDatabase: "bbdataarchive", TablePrefix: "p"}, script)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 2 || backups[0].SourceTable != "t" || backups[0].SourceSchema != "dbo" ||
		backups[0].Start != (analysis.Position{Line: 1, Column: 0}) || backups[0].End != (analysis.Position{Line: 4, Column: 31}) ||
		backups[1].SourceTable != "t1" || backups[1].Start != (analysis.Position{Line: 3, Column: 0}) {
		t.Fatalf("backups = %+v", backups)
	}
	sql, err := Engine.RestoreSQL(context.Background(), mssqlRestoreRequest(script, backups[0]))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(sql, "/*\nOriginal SQL:\nUPDATE t SET a = 1 WHERE id = 1;\nDELETE FROM t1;\nUPDATE t SET a = 2 WHERE id = 2;\n*/\n") ||
		!strings.Contains(sql, "[db].[dbo].[t]") || !strings.Contains(sql, "[bbdataarchive].[dbo].["+backups[0].BackupTable+"]") {
		t.Fatalf("sql = %s", sql)
	}
}

func TestEngineRestoreSQLCoversEveryUpdateOfTheTable(t *testing.T) {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "a", Type: "int"}, {Name: "b", Type: "int"}},
			Indexes: []*metadata.IndexMetadata{
				{Name: "PK_T", Primary: true, Unique: true, Expressions: []string{"id"}},
				{Name: "UQ_T_B", Unique: true, Expressions: []string{"b"}},
			},
		}},
	}}}
	request := mssqlRestoreRequest("", analysis.Backup{SourceTable: "t", BackupTable: "b"})
	request.Catalog = analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
		return &analysis.Database{Name: "db", Metadata: db}, nil
	}}
	// The second UPDATE of t changes the primary key, so UQ_T_B keys the
	// MERGE, and t1's column is no column of t.
	// other.dbo.t is another database's t. A is a, as the case-insensitive
	// collation reads it.
	request.Script = "UPDATE t SET a = 1 WHERE id = 1;\nUPDATE t1 SET z = 1;\nUPDATE other.dbo.t SET z = 1;\nUPDATE x SET id = 5 FROM t AS x WHERE x.id = 2;\nUPDATE t SET A = 2;"
	request.Start, request.End = analysis.Position{Line: 1, Column: 0}, analysis.Position{Line: 5, Column: 19}
	sql, err := Engine.RestoreSQL(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	want := "MERGE INTO [db].[dbo].[t] AS t\nUSING [bbdataarchive].[dbo].[b] AS b\n  ON t.[b] = b.[b]\n" +
		"WHEN MATCHED THEN\n  UPDATE SET t.[a] = b.[a], t.[id] = b.[id]\nWHEN NOT MATCHED THEN\n INSERT ([id], [a], [b]) VALUES (b.[id], b.[a], b.[b]);"
	if !strings.Contains(sql, "UPDATE t SET A = 2;\n*/\n") || !strings.HasSuffix(sql, "\n*/\n"+want) {
		t.Fatalf("sql = %s", sql)
	}
}

// A statement that starts mid-line is placed by its column in the script, so
// the backup's range ends after the earlier, longer statement on its line.
func TestEngineBackupsPlaceAStatementByItsColumnInTheScript(t *testing.T) {
	script := "UPDATE t SET a = 1 WHERE id = 1 AND a > 0; UPDATE t SET b = 2;"
	backups, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db", BackupDatabase: "bbdataarchive", TablePrefix: "p"}, script)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 || backups[0].Start != (analysis.Position{Line: 1, Column: 0}) || backups[0].End != (analysis.Position{Line: 1, Column: 61}) {
		t.Fatalf("backups = %+v", backups)
	}
	request := mssqlRestoreRequest(script, backups[0])
	request.Catalog = analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
		return &analysis.Database{Name: "db", Metadata: &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Tables: []*metadata.TableMetadata{{
				Name:    "t",
				Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "a", Type: "int"}, {Name: "b", Type: "int"}},
				Indexes: []*metadata.IndexMetadata{{Name: "PK_T", Primary: true, Unique: true, Expressions: []string{"id"}}},
			}},
		}}}}, nil
	}}
	sql, err := Engine.RestoreSQL(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(sql, "/*\nOriginal SQL:\nUPDATE t SET a = 1 WHERE id = 1 AND a > 0;\nUPDATE t SET b = 2;\n*/\n") ||
		!strings.Contains(sql, "UPDATE SET t.[a] = b.[a], t.[b] = b.[b]") {
		t.Fatalf("sql = %s", sql)
	}
}

func TestEngineRestoreSQLErrors(t *testing.T) {
	script := "UPDATE t SET a = 1;"
	request := mssqlRestoreRequest(script, analysis.Backup{SourceTable: "t", BackupTable: "p_t", Start: analysis.Position{Line: 2}, End: analysis.Position{Line: 3}})
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || err.Error() != "no original SQL" {
		t.Fatalf("err = %v", err)
	}
	request.Start, request.End, request.SourceDatabase = analysis.Position{Line: 1}, analysis.Position{Line: 2}, "other"
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || err.Error() != "database metadata is nil" {
		t.Fatalf("err = %v", err)
	}
	request.Script = "UPDATE t SET a = ("
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || !strings.HasPrefix(err.Error(), "failed to extract single SQL: failed to parse statement: ") {
		t.Fatalf("err = %v", err)
	}
	if _, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db"}, "UPDATE t SET a = ("); err == nil ||
		!strings.HasPrefix(err.Error(), "failed to prepare transformation: failed to parse statement: ") {
		t.Fatalf("err = %v", err)
	}
}

func TestEngineBackupsCompareTheUseDatabaseByTheRequestsCaseSensitivity(t *testing.T) {
	script := "USE DB;\nUPDATE t SET a = 1;"
	if backups, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db", BackupDatabase: "bbdataarchive"}, script); err != nil || len(backups) != 1 {
		t.Fatalf("case-insensitive: backups = %+v, err = %v", backups, err)
	}
	if _, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db", BackupDatabase: "bbdataarchive", CaseSensitive: true}, script); err == nil {
		t.Fatal("a case-sensitive USE of another database must fail")
	}
	if _, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db", BackupDatabase: "bbdataarchive", CaseSensitiveDatabaseNames: true}, script); err == nil {
		t.Fatal("a USE of another database under a case-sensitive server collation must fail")
	}
	listed := analysis.Catalog{ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"db", "DB"}, nil }}
	if _, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db", BackupDatabase: "bbdataarchive", Catalog: listed}, script); err == nil {
		t.Fatal("a USE of a database named exactly DB must fail")
	}
}

// commentedName holds every character a backup comment's statement escapes.
const commentedName = "a'b\"c]d"

func TestBackupComment(t *testing.T) {
	tests := []struct {
		request analysis.BackupCommentRequest
		want    string
	}{
		{
			analysis.BackupCommentRequest{BackupDatabase: "bbdataarchive", BackupTable: "_t", Label: "task 101", SourceDatabase: "app", SourceSchema: "s", SourceTable: "test"},
			`EXEC "bbdataarchive".sys.sp_addextendedproperty 'MS_Description', N'task 101, source table (app, s, test)', 'SCHEMA', 'dbo', 'TABLE', N'_t'`,
		},
		{
			analysis.BackupCommentRequest{BackupDatabase: "bbdataarchive", BackupTable: "_t", Label: "task 101", SourceDatabase: "app", SourceTable: "test"},
			`EXEC "bbdataarchive".sys.sp_addextendedproperty 'MS_Description', N'task 101, source table (app, dbo, test)', 'SCHEMA', 'dbo', 'TABLE', N'_t'`,
		},
		{
			analysis.BackupCommentRequest{BackupDatabase: commentedName, BackupTable: commentedName, Label: "task 1", SourceDatabase: commentedName, SourceSchema: commentedName, SourceTable: commentedName},
			`EXEC "a'b""c]d".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (a''b"c]d, a''b"c]d, a''b"c]d)', 'SCHEMA', 'dbo', 'TABLE', N'a''b"c]d'`,
		},
	}
	for _, tt := range tests {
		got, err := Engine.BackupComment(tt.request)
		if err != nil || got != tt.want {
			t.Errorf("BackupComment(%+v) = %q, %v, want %q", tt.request, got, err, tt.want)
		}
	}
}

// TestBackupCommentOnEngine comments a backup table in dbo of the test's
// database from a session in master, and reads the comment back.
func TestBackupCommentOnEngine(t *testing.T) {
	db := testcontainer.Open(t)
	database := testcontainer.Database(t)
	if _, err := db.Exec("CREATE TABLE dbo." + Engine.QuoteIdentifier(commentedName) + " (id INT)"); err != nil {
		t.Fatal(err)
	}
	statement, err := Engine.BackupComment(analysis.BackupCommentRequest{BackupDatabase: database, BackupTable: commentedName, Label: "task 1", SourceDatabase: commentedName, SourceSchema: commentedName, SourceTable: commentedName})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("USE master"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
	if _, err := db.Exec("USE " + Engine.QuoteIdentifier(database)); err != nil {
		t.Fatal(err)
	}
	var comment string
	if err := db.QueryRow("SELECT CAST(value AS nvarchar(max)) FROM sys.extended_properties WHERE major_id = OBJECT_ID(@p1) AND minor_id = 0 AND name = 'MS_Description'", "dbo."+Engine.QuoteIdentifier(commentedName)).Scan(&comment); err != nil {
		t.Fatal(err)
	}
	if want := analysis.BackupCommentText("task 1", commentedName, commentedName, commentedName); comment != want {
		t.Errorf("comment = %q, want %q", comment, want)
	}
}

func TestEngineQuerySpansPreferTheDatabaseAsWritten(t *testing.T) {
	// A server whose collation is case-sensitive holds both databases.
	databases := map[string]*metadata.DatabaseSchemaMetadata{}
	for _, name := range []string{"Secret", "secret"} {
		databases[name] = &metadata.DatabaseSchemaMetadata{Name: name, Schemas: []*metadata.SchemaMetadata{
			{Name: "dbo", Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "ssn", Type: "int"}}}}},
		}}
	}
	catalog := analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"Secret", "secret"}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if db := databases[name]; db != nil {
				return &analysis.Database{Name: name, Metadata: db}, nil
			}
			return nil, nil
		},
	}
	for _, tc := range []struct{ statement, want string }{
		{"SELECT ssn FROM secret.dbo.t", "secret"},
		{"SELECT ssn FROM Secret.dbo.t", "Secret"},
		{"SELECT ssn FROM SECRET.dbo.t", "Secret"},
	} {
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "Secret", IgnoreCaseSensitive: true, Catalog: catalog}, []analysis.QuerySpanStatement{{Text: tc.statement}})
		if err != nil {
			t.Fatalf("%s: %v", tc.statement, err)
		}
		var got []string
		for c := range spans[0].Results[0].SourceColumns {
			got = append(got, c.Database)
		}
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("%s reads %v, want %s", tc.statement, got, tc.want)
		}
	}
}
