package analysis

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
)

type testDatabase struct {
	schemas map[string]*metadata.SchemaMetadata
	order   []string
}

func (d *testDatabase) ListSchemaNames() []string { return d.order }

func (d *testDatabase) GetSchema(name string) Schema {
	for _, schemaName := range d.order {
		if strings.EqualFold(schemaName, name) {
			return testSchema{d.schemas[schemaName]}
		}
	}
	return nil
}

type testSchema struct{ schema *metadata.SchemaMetadata }

func (s testSchema) ListTableNames() []string {
	var names []string
	for _, table := range s.schema.Tables {
		names = append(names, table.Name)
	}
	return names
}

func (s testSchema) GetTable(name string) *metadata.TableMetadata {
	for _, table := range s.schema.Tables {
		if strings.EqualFold(table.Name, name) {
			return table
		}
	}
	return nil
}

func (s testSchema) ListViewNames() []string {
	var names []string
	for _, view := range s.schema.Views {
		names = append(names, view.Name)
	}
	return names
}

func (s testSchema) GetView(name string) *metadata.ViewMetadata {
	for _, view := range s.schema.Views {
		if strings.EqualFold(view.Name, name) {
			return view
		}
	}
	return nil
}

func columns(names ...string) []*metadata.ColumnMetadata {
	var result []*metadata.ColumnMetadata
	for _, name := range names {
		result = append(result, &metadata.ColumnMetadata{Name: name})
	}
	return result
}

// encryptedView is a view WITH ENCRYPTION as a sync stores it, over tables, or
// over what the sync cannot tell.
func encryptedView(name string, tables ...string) *metadata.ViewMetadata {
	view := &metadata.ViewMetadata{Name: name, Definition: "/* Definition of view dbo." + name + " is encrypted. */", Columns: columns("a")}
	for _, table := range tables {
		view.DependencyColumns = append(view.DependencyColumns, &metadata.DependencyColumn{Schema: "dbo", Table: table})
	}
	return view
}

func testCatalog() Catalog {
	databases := []*metadata.DatabaseSchemaMetadata{
		{
			Name: "db",
			Schemas: []*metadata.SchemaMetadata{
				{
					Name: "dbo",
					Tables: []*metadata.TableMetadata{
						{Name: "t", Columns: columns("a", "b", "c")},
						{Name: "t1", Columns: columns("a", "b")},
						{Name: "ident_t", Columns: []*metadata.ColumnMetadata{{Name: "id", IsIdentity: true}, {Name: "payload"}}},
						{Name: "bare_edge"},
						{Name: "t_sum", Columns: []*metadata.ColumnMetadata{{Name: "a"}, {Name: "s", Type: "AS ([a]+len([b])) PERSISTED"}}},
						{Name: "t_calls", Columns: []*metadata.ColumnMetadata{{Name: "a"}, {Name: "s", Type: "AS ([dbo].[f]([a]))"}}},
					},
					Views: []*metadata.ViewMetadata{
						{Name: "v", Definition: "CREATE VIEW v (x, y) AS SELECT a, b + c FROM t"},
						{Name: "v_cycle", Definition: "CREATE VIEW v_cycle AS SELECT a FROM v_cycle"},
						{Name: "v_filtered", Definition: "CREATE VIEW v_filtered AS SELECT a FROM t WHERE b > 0"},
						{Name: "v_other", Definition: "CREATE VIEW v_other AS SELECT a FROM other.dbo.t2"},
						{Name: "v_via", Definition: "CREATE VIEW v_via AS SELECT a FROM v_other"},
						{Name: "v_back", Definition: "CREATE VIEW v_back AS SELECT a FROM other.dbo.v_back"},
						{Name: "v_sys", Definition: "CREATE VIEW v_sys AS SELECT name FROM master.dbo.spt_values"},
						{Name: "v_calls", Definition: "CREATE VIEW v_calls AS SELECT a, dbo.f(a) AS s FROM t"},
						{Name: "v_query", Definition: "CREATE VIEW v_query AS SELECT t.a, q.a AS s FROM t CROSS JOIN OPENQUERY(srv, 'SELECT a FROM t') AS q"},
						encryptedView("v_enc", "t", "t1"),
						encryptedView("v_enc_calls", "t_calls"),
						encryptedView("v_enc_gone", "t", "gone"),
						encryptedView("v_enc_hidden"),
						{Name: "v_over_enc", Definition: "CREATE VIEW v_over_enc AS SELECT a FROM v_enc"},
						{Name: "v_over_hidden", Definition: "CREATE VIEW v_over_hidden AS SELECT t1.a FROM t1, v_enc_hidden"},
					},
				},
			},
		},
		{
			Name: "other",
			Schemas: []*metadata.SchemaMetadata{{
				Name:   "dbo",
				Tables: []*metadata.TableMetadata{{Name: "t2", Columns: columns("a")}, {Name: "t3", Columns: columns("a")}},
				Views: []*metadata.ViewMetadata{
					{Name: "v_back", Definition: "CREATE VIEW v_back AS SELECT a FROM db.dbo.t UNION ALL SELECT a FROM t3"},
				},
			}},
		},
		{
			Name:    "master",
			Schemas: []*metadata.SchemaMetadata{{Name: "dbo", Tables: []*metadata.TableMetadata{{Name: "spt_values", Columns: columns("name")}}}},
		},
	}
	return Catalog{
		ListDatabaseNames: func() ([]string, error) {
			var names []string
			for _, database := range databases {
				names = append(names, database.Name)
			}
			return names, nil
		},
		GetDatabase: func(name string) (Database, error) {
			for _, database := range databases {
				if database.Name != name {
					continue
				}
				d := &testDatabase{schemas: map[string]*metadata.SchemaMetadata{}}
				for _, schema := range database.Schemas {
					d.schemas[schema.Name] = schema
					d.order = append(d.order, schema.Name)
				}
				return d, nil
			}
			return nil, fmt.Errorf("database %q not found", name)
		},
	}
}

func resolve(t *testing.T, statement string) *analysis.ResolvedSpan {
	t.Helper()
	span, err := ResolveQuerySpan(statement, ResolveOptions{DefaultDatabase: "db", IgnoreCaseSensitive: true, Catalog: testCatalog()})
	if err != nil {
		t.Fatalf("ResolveQuerySpan(%q): %v", statement, err)
	}
	return span
}

func column(table, name string) analysis.ColumnResource {
	return analysis.ColumnResource{Database: "db", Schema: "dbo", Table: table, Column: name}
}

func set(resources ...analysis.ColumnResource) analysis.ColumnSet {
	result := analysis.ColumnSet{}
	for _, resource := range resources {
		result[resource] = true
	}
	return result
}

func equalSet(a, b analysis.ColumnSet) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func TestResolveQuerySpanLineage(t *testing.T) {
	tests := []struct {
		statement string
		want      []analysis.QuerySpanResult
	}{
		{
			statement: "SELECT a, b + c AS s FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: set(column("t", "a")), IsPlainField: true},
				{Name: "s", SourceColumns: set(column("t", "b"), column("t", "c"))},
			},
		},
		{
			// A view's column list renames its columns. A column read through a
			// view is plain only where the view selects it plainly.
			statement: "SELECT x, y FROM v",
			want: []analysis.QuerySpanResult{
				{Name: "x", SourceColumns: set(column("t", "a")), IsPlainField: true},
				{Name: "y", SourceColumns: set(column("t", "b"), column("t", "c"))},
			},
		},
		{
			statement: "WITH r AS (SELECT a FROM t UNION ALL SELECT r.a FROM r JOIN t1 ON r.a = t1.b) SELECT a FROM r",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: set(column("t", "a")), IsPlainField: true},
			},
		},
		{
			// The recursive arm reads the CTE by its column list's names.
			statement: "WITH r(n) AS (SELECT a FROM t UNION ALL SELECT n + 1 FROM r WHERE n < 10) SELECT n FROM r",
			want: []analysis.QuerySpanResult{
				{Name: "n", SourceColumns: set(column("t", "a"))},
			},
		},
		{
			statement: "SELECT PARSE(b AS int) AS p, TRY_PARSE(c AS int USING 'en-US') AS q, JSON_OBJECT('k': a) AS j FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "p", SourceColumns: set(column("t", "b"))},
				{Name: "q", SourceColumns: set(column("t", "c"))},
				{Name: "j", SourceColumns: set(column("t", "a"))},
			},
		},
		{
			statement: "SELECT COALESCE((SELECT a FROM t1), 0) AS c, IIF(1 = 1, (SELECT b FROM t1), 0) AS i FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "c", SourceColumns: set(column("t1", "a"))},
				{Name: "i", SourceColumns: set(column("t1", "b"))},
			},
		},
		{
			statement: "SELECT $IDENTITY FROM ident_t",
			want: []analysis.QuerySpanResult{
				{Name: "id", SourceColumns: set(column("ident_t", "id")), IsPlainField: true},
			},
		},
		{
			// An instance method reads its receiver.
			statement: "SELECT CAST(a AS xml).value('.', 'int') AS v FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "v", SourceColumns: set(column("t", "a"))},
			},
		},
		{
			statement: "SELECT value FROM STRING_SPLIT('a,b', ',')",
			want: []analysis.QuerySpanResult{
				{Name: "value", SourceColumns: set()},
			},
		},
		{
			// An ODBC escape is an expression like its T-SQL spelling, and an
			// unaliased one has no name, as SQL Server gives it none.
			statement: "SELECT {fn UCASE(a)} AS u, {d '2020-01-01'} AS d, {fn UCASE(b)} FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "u", SourceColumns: set(column("t", "a"))},
				{Name: "d", SourceColumns: set()},
				{SourceColumns: set(column("t", "b"))},
			},
		},
	}
	for _, tc := range tests {
		span := resolve(t, tc.statement)
		if span.Type != analysis.Select || len(span.Results) != len(tc.want) {
			t.Fatalf("%q: got %+v", tc.statement, span)
		}
		for i, want := range tc.want {
			got := span.Results[i]
			if got.Name != want.Name || !equalSet(got.SourceColumns, want.SourceColumns) || got.IsPlainField != want.IsPlainField {
				t.Errorf("%q result %d: got %+v, want %+v", tc.statement, i, got, want)
			}
		}
	}
}

func TestResolveQuerySpanPredicates(t *testing.T) {
	span := resolve(t, "SELECT a FROM t WHERE b IN (SELECT a FROM t1 WHERE t1.b > 0) ORDER BY c OFFSET 0 ROWS FETCH NEXT (SELECT COUNT(*) FROM t1) ROWS ONLY")
	want := set(column("t", "b"), column("t1", "a"), column("t1", "b"))
	if !equalSet(span.PredicateColumns, want) {
		t.Errorf("got %v, want %v", span.PredicateColumns, want)
	}
}

func TestResolveQuerySpanPredicatesThroughMethodReceivers(t *testing.T) {
	span := resolve(t, "SELECT a FROM t WHERE CAST(b AS xml).exist('/x') = 1")
	want := set(column("t", "b"))
	if !equalSet(span.PredicateColumns, want) {
		t.Errorf("got %v, want %v", span.PredicateColumns, want)
	}
}

func TestResolveQuerySpanPredicatesThroughExpressionsAndViews(t *testing.T) {
	tests := []struct {
		statement string
		want      analysis.ColumnSet
	}{
		{"SELECT a FROM t WHERE PARSE(b AS int) > 0", set(column("t", "b"))},
		{"SELECT a FROM t WHERE JSON_OBJECT('k': c) IS NOT NULL", set(column("t", "c"))},
		// A graph pattern names tables, not columns: its nodes and edges are
		// the aliases of the FROM clause's graph tables, whose columns the
		// predicate filters.
		{"SELECT t.a FROM t, t1 WHERE MATCH(t -(t1)-> t1)", set(column("t", "a"), column("t", "b"), column("t", "c"), column("t1", "a"), column("t1", "b"))},
		{"SELECT a FROM v_filtered", set(column("t", "b"))},
	}
	for _, tc := range tests {
		if got := resolve(t, tc.statement).PredicateColumns; !equalSet(got, tc.want) {
			t.Errorf("%q: got %v, want %v", tc.statement, got, tc.want)
		}
	}
}

func TestResolveQuerySpanCaseSensitiveAliases(t *testing.T) {
	for _, statement := range []string{
		"SELECT D.X FROM (SELECT a AS X FROM t) AS D",
		"WITH C(X) AS (SELECT a FROM t) SELECT C.X FROM C",
	} {
		span, err := ResolveQuerySpan(statement, ResolveOptions{DefaultDatabase: "db", Catalog: testCatalog()})
		if err != nil {
			t.Fatalf("%q: %v", statement, err)
		}
		if len(span.Results) != 1 || span.Results[0].Name != "X" || !equalSet(span.Results[0].SourceColumns, set(column("t", "a"))) {
			t.Errorf("%q: got %+v", statement, span.Results)
		}
	}
}

func TestResolveQuerySpanAccessTables(t *testing.T) {
	table := func(database, name string) analysis.ColumnResource {
		return analysis.ColumnResource{Database: database, Schema: "dbo", Table: name}
	}
	tests := []struct {
		statement string
		want      analysis.ColumnSet
		// behind is what TablesBehindViews must hold.
		behind analysis.ColumnSet
	}{
		{"SELECT COALESCE((SELECT a FROM t1), 0)", set(table("db", "t1")), nil},
		{"SELECT NULLIF(a, (SELECT b FROM t1)) FROM t", set(table("db", "t"), table("db", "t1")), nil},
		{"SELECT TOP ((SELECT COUNT(*) FROM t1)) a FROM t", set(table("db", "t"), table("db", "t1")), nil},
		// A CTE reference names no physical table, in every arm of a set
		// operation, while a schema-qualified name still does.
		{"WITH x AS (SELECT a FROM t) SELECT a FROM x UNION SELECT a FROM x UNION SELECT a FROM x", set(table("db", "t")), nil},
		{"WITH x AS (SELECT a FROM t) SELECT x.a FROM x JOIN dbo.x AS y ON x.a = y.a", set(table("db", "t"), table("db", "x")), nil},
		{"WITH x AS (SELECT a FROM t1) DELETE FROM t WHERE a IN (SELECT a FROM x)", set(table("db", "t"), table("db", "t1")), nil},
		{"UPDATE t SET a = (SELECT a FROM t1)", set(table("db", "t"), table("db", "t1")), nil},
		{"INSERT INTO t (a) VALUES ((SELECT a FROM t1))", set(table("db", "t"), table("db", "t1")), nil},
		// A view is the statement's own table; the user tables and views it
		// reads, in any database, are behind it.
		{"SELECT a FROM v_filtered", set(table("db", "v_filtered")), set(table("db", "t"))},
		{"SELECT a FROM v_other", set(table("db", "v_other")), set(table("other", "t2"))},
		{"SELECT a FROM v_via", set(table("db", "v_via")), set(table("db", "v_other"), table("other", "t2"))},
		{"SELECT a FROM v_back", set(table("db", "v_back")), set(table("other", "v_back"), table("db", "t"), table("other", "t3"))},
		{"SELECT name FROM v_sys", set(table("db", "v_sys")), nil},
		// A table the statement names stays its own when a view reads it too.
		{"SELECT v_filtered.a FROM v_filtered JOIN t ON v_filtered.a = t.a", set(table("db", "v_filtered"), table("db", "t")), nil},
	}
	for _, tc := range tests {
		span, err := ResolveQuerySpan(tc.statement, ResolveOptions{DefaultDatabase: "db", IgnoreCaseSensitive: true, Catalog: testCatalog()})
		if err != nil {
			t.Fatalf("%q: %v", tc.statement, err)
		}
		if !equalSet(span.SourceColumns, tc.want) {
			t.Errorf("%q: got %v, want %v", tc.statement, span.SourceColumns, tc.want)
		}
		if !equalSet(span.TablesBehindViews, tc.behind) {
			t.Errorf("%q: got behind views %v, want %v", tc.statement, span.TablesBehindViews, tc.behind)
		}
	}

	span := resolve(t, "WITH x AS (SELECT name FROM master.dbo.spt_values) SELECT * FROM x")
	if span.Type != analysis.SelectInfoSchema || !equalSet(span.SourceColumns, set(table("master", "spt_values"))) {
		t.Errorf("system CTE: got %+v", span)
	}
	for _, statement := range []string{
		"SELECT COALESCE((SELECT name FROM master.dbo.spt_values), a) FROM t",
		"SELECT IIF(a > 0, (SELECT name FROM master.dbo.spt_values), '') FROM t",
		"SELECT TOP ((SELECT COUNT(*) FROM master.dbo.spt_values)) a FROM t",
	} {
		if _, err := ResolveQuerySpan(statement, ResolveOptions{DefaultDatabase: "db", Catalog: testCatalog()}); err != errMixUserSystemTables {
			t.Errorf("%q: got %v, want ErrMixUserSystemTables", statement, err)
		}
	}
}

func TestResolveQuerySpanNotFound(t *testing.T) {
	span := resolve(t, "SELECT a FROM missing")
	if span.NotFoundError == nil || *span.NotFoundError.Table != "missing" || len(span.Results) != 0 {
		t.Fatalf("got %+v", span)
	}
	if got := span.NotFoundError.Error(); got != "resource not found: database: db, schema: dbo, table: missing" {
		t.Errorf("got %q", got)
	}
	for _, statement := range []string{
		"SELECT missing FROM t",
		"SELECT a FROM t WHERE t.missing > 0",
		"SELECT a FROM t WHERE b IN (SELECT x FROM t1)",
	} {
		_, err := ResolveQuerySpan(statement, ResolveOptions{DefaultDatabase: "db", Catalog: testCatalog()})
		var notFound *analysis.ResourceNotFoundError
		if err == nil || errors.As(err, &notFound) {
			t.Errorf("%q: got %v, want a hard error", statement, err)
		}
	}
}

func TestResolveQuerySpanErrors(t *testing.T) {
	_, err := ResolveQuerySpan("SELECT * FROM t, master.dbo.spt_values", ResolveOptions{DefaultDatabase: "db", Catalog: testCatalog()})
	if err != errMixUserSystemTables {
		t.Errorf("mixed tables: got %v", err)
	}
	_, err = ResolveQuerySpan("SELECT * FROM v_cycle", ResolveOptions{DefaultDatabase: "db", Catalog: testCatalog()})
	if err == nil || !strings.Contains(err.Error(), "cyclic view reference") {
		t.Errorf("cycle: got %v", err)
	}
	var typeNotSupported *analysis.TypeNotSupportedError
	_, err = newQuerySpanExtractor("db", "", testCatalog(), nil, false, caseRules{}).resolveExpressionNode(&ast.WindowDef{})
	if !errors.As(err, &typeNotSupported) || typeNotSupported.Type != "*ast.WindowDef" {
		t.Errorf("unmodeled expression: got %v", err)
	}
	_, err = ResolveQuerySpan("SELECT $edge_id FROM bare_edge", ResolveOptions{DefaultDatabase: "db", Catalog: testCatalog()})
	if err == nil || !strings.Contains(err.Error(), "cannot derive lineage") {
		t.Errorf("graph pseudo-column: got %v", err)
	}
	catalog := testCatalog()
	catalog.ListDatabaseNames = func() ([]string, error) { return nil, errors.New("boom") }
	_, err = ResolveQuerySpan("SELECT a FROM t", ResolveOptions{Catalog: catalog})
	if err == nil || err.Error() != "failed to list databases: boom" {
		t.Errorf("list: got %v", err)
	}
	_, err = ResolveQuerySpan("SELECT FROM", ResolveOptions{Catalog: catalog})
	if err == nil {
		t.Error("syntax error: got nil")
	}
}

func TestResolveQuerySpanNonQueries(t *testing.T) {
	tests := []struct {
		statement string
		want      analysis.QueryType
	}{
		{"INSERT INTO t SELECT a, b, c FROM t1", analysis.DML},
		{"EXEC sp_who", analysis.DML},
		{"CREATE TABLE t2 (a INT)", analysis.DDL},
		{"SELECT a INTO t2 FROM t", analysis.DDL},
		{"SET NOCOUNT ON", analysis.Select},
		{"SELECT * FROM master.dbo.spt_values", analysis.SelectInfoSchema},
		{"BEGIN TRAN", analysis.DML},
	}
	for _, tc := range tests {
		if got := resolve(t, tc.statement).Type; got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.statement, got, tc.want)
		}
	}
}

func TestResolveQuerySpanTempTables(t *testing.T) {
	tempTables := map[string]*tempTable{}
	opts := ResolveOptions{DefaultDatabase: "db", IgnoreCaseSensitive: true, Catalog: testCatalog(), TempTables: tempTables}
	for _, statement := range []string{
		"DECLARE @v TABLE (id INT, name NVARCHAR(10))",
		"CREATE TABLE #c (x INT)",
		"SELECT a, b + c INTO #s FROM t",
	} {
		if _, err := ResolveQuerySpan(statement, opts); err != nil {
			t.Fatalf("%q: %v", statement, err)
		}
	}
	for name, want := range map[string][]string{"@v": {"id", "name"}, "#c": {"x"}, "#s": {"a", "b+c"}} {
		if got := tempTables[name]; got == nil || strings.Join(got.Columns, ",") != strings.Join(want, ",") {
			t.Errorf("%s: got %+v, want columns %v", name, got, want)
		}
	}
	span, err := ResolveQuerySpan("SELECT id FROM @V", opts)
	if err != nil || len(span.Results) != 1 || !span.Results[0].SourceColumns[analysis.ColumnResource{Table: "@v", Column: "id"}] {
		t.Errorf("table variable: got %+v, %v", span, err)
	}
}

func TestResolveQuerySpanPlanOutput(t *testing.T) {
	output := map[string]bool{}
	opts := ResolveOptions{DefaultDatabase: "db", Catalog: testCatalog(), PlanOutput: output}
	steps := []struct {
		statement   string
		wantType    analysis.QueryType
		wantAnalyze bool
	}{
		{"SELECT a FROM t", analysis.Select, false},
		{"SET SHOWPLAN_XML ON", analysis.Explain, false},
		{"SELECT a FROM t", analysis.Explain, false},
		{"INSERT INTO t1 VALUES (1, 2)", analysis.DML, false},
		{"SET SHOWPLAN_XML OFF", analysis.Explain, false},
		{"SET STATISTICS XML ON", analysis.Select, true},
		{"INSERT INTO t1 VALUES (1, 2)", analysis.DML, true},
	}
	for _, step := range steps {
		span, err := ResolveQuerySpan(step.statement, opts)
		if err != nil {
			t.Fatalf("%q: %v", step.statement, err)
		}
		if span.Type != step.wantType || span.ExplainAnalyze != step.wantAnalyze {
			t.Errorf("%q: got type %v analyze %v, want %v %v", step.statement, span.Type, span.ExplainAnalyze, step.wantType, step.wantAnalyze)
		}
	}
	if output["SHOWPLAN_XML"] || !output["STATISTICS XML"] {
		t.Errorf("plan output: got %v", output)
	}
}

func TestClassifyQueryTypeSelectInto(t *testing.T) {
	tests := []struct {
		statement string
		want      analysis.QueryType
	}{
		// SELECT ... INTO creates a table, so it is a write, including when
		// INTO sits on the first arm of a set operation.
		{"SELECT a INTO dbo.new_t FROM dbo.src", analysis.DDL},
		{"SELECT a INTO new_t FROM x UNION SELECT b FROM y", analysis.DDL},
		// INTO a session-scoped temp table stays a read.
		{"SELECT a INTO #t FROM dbo.src", analysis.Select},
		{"SELECT a INTO ##g FROM dbo.src", analysis.Select},
		{"SELECT a FROM dbo.src", analysis.Select},
	}
	for _, tc := range tests {
		list, err := parser.Parse(tc.statement)
		if err != nil || len(list.Items) != 1 {
			t.Fatalf("%q: %v", tc.statement, err)
		}
		if got := classifyQueryType(list.Items[0], false); got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.statement, got, tc.want)
		}
	}
}

func TestSystemObjects(t *testing.T) {
	if !isSystemResource(analysis.ColumnResource{Database: "MASTER"}, true) || isSystemResource(analysis.ColumnResource{Database: "MASTER"}, false) {
		t.Error("system database case rules")
	}
	if !isSystemResource(analysis.ColumnResource{Schema: "sys"}, false) || isSystemResource(analysis.ColumnResource{Schema: "SYS"}, false) {
		t.Error("system schema case rules")
	}
}
