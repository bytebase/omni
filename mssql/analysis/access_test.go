package analysis

import (
	"maps"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/span"
)

// checkedSpan is ResolveQuerySpan, holding resolveAccess to the span it
// returns.
func checkedSpan(t testing.TB, statement string, opts ResolveOptions) (*analysis.ResolvedSpan, error) {
	t.Helper()
	resolved, err := ResolveQuerySpan(statement, opts)
	if err == nil {
		access, _, accessErr := resolveAccess(statement, opts)
		span.CheckAccess(t, statement, resolved, access, accessErr)
	}
	return resolved, err
}

// TestResolveAccessLinkedServer holds access to refusing every query that
// reads another server, wherever in it the read is: without the server, the
// four-part name of a read is a table a grant here may cover.
func TestResolveAccessLinkedServer(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      linkedServerError
	}{
		{"SELECT * FROM srv.db.dbo.t", linkedServerError{Server: "srv", Table: "db.dbo.t"}},
		{"SELECT a FROM [my srv].db.dbo.t AS x", linkedServerError{Server: "my srv", Table: "db.dbo.t"}},
		{"SELECT a FROM t WHERE b IN (SELECT x FROM srv.db.dbo.t)", linkedServerError{Server: "srv", Table: "db.dbo.t"}},
		{"SELECT a FROM t JOIN srv.db.dbo.t AS s ON s.a = t.a", linkedServerError{Server: "srv", Table: "db.dbo.t"}},
		{"SELECT a FROM t UNION ALL SELECT a FROM srv.db.dbo.t", linkedServerError{Server: "srv", Table: "db.dbo.t"}},
		{"WITH c AS (SELECT a FROM srv.db.dbo.t) SELECT a FROM c", linkedServerError{Server: "srv", Table: "db.dbo.t"}},
		{"SELECT (SELECT MAX(a) FROM srv.db.dbo.t) AS m, COUNT(*) FROM t", linkedServerError{Server: "srv", Table: "db.dbo.t"}},
		{"SELECT a INTO #copied FROM srv.db.dbo.t", linkedServerError{Server: "srv", Table: "db.dbo.t"}},
		{"SELECT name FROM srv.master.sys.databases", linkedServerError{Server: "srv", Table: "master.sys.databases"}},
		{"SELECT * FROM OPENQUERY(srv, 'SELECT a FROM t') AS o", linkedServerError{Server: "srv", PassThrough: true}},
		{"SELECT * FROM t CROSS JOIN OPENQUERY(srv, 'SELECT a FROM t') AS o", linkedServerError{Server: "srv", PassThrough: true}},
		{"SELECT s.name FROM sys.objects AS s, OPENQUERY(srv, 'SELECT a FROM t') AS o", linkedServerError{Server: "srv", PassThrough: true}},
		{"SELECT * FROM OPENROWSET('SQLNCLI', 'x', 'SELECT 1')", linkedServerError{}},
		{"SELECT * FROM OPENDATASOURCE('MSOLEDBSQL', 'x').db.dbo.t", linkedServerError{}},
		// A variable takes the rows as well.
		{"DECLARE @v INT = (SELECT MAX(a) FROM srv.db.dbo.t)", linkedServerError{Server: "srv", Table: "db.dbo.t"}},
		{"SET @v = (SELECT MAX(a) FROM OPENQUERY(srv, 'SELECT a FROM t') AS o)", linkedServerError{Server: "srv", PassThrough: true}},
	} {
		_, _, err := resolveAccess(tc.statement, ResolveOptions{DefaultDatabase: "db", IgnoreCaseSensitive: true, Catalog: testCatalog()})
		linked, ok := err.(*linkedServerError)
		if !ok {
			t.Errorf("%q: got %v, want a *linkedServerError", tc.statement, err)
			continue
		}
		if *linked != tc.want {
			t.Errorf("%q: got %+v, want %+v", tc.statement, *linked, tc.want)
		}
	}
}

// TestResolveAccessTables holds access to naming what a statement reads and
// what it cannot see behind, where a span is an error or says nothing.
func TestResolveAccessTables(t *testing.T) {
	table := func(database, name string) analysis.ColumnResource {
		return analysis.ColumnResource{Database: database, Schema: "dbo", Table: name}
	}
	for _, tc := range []struct {
		statement          string
		tables, unexpanded analysis.ColumnSet
		behind             analysis.ColumnSet
		conditions         bool
	}{
		// A write through a linked server keeps its access: it returns no
		// rows, and the server is on the table it names.
		{statement: "UPDATE srv.db.dbo.t SET a = 1", tables: set(analysis.ColumnResource{Server: "srv", Database: "db", Schema: "dbo", Table: "t"}), unexpanded: set(analysis.ColumnResource{Server: "srv", Database: "db", Schema: "dbo", Table: "t"})},
		// A view over a linked server is this instance's, and its own table
		// is behind it.
		{statement: "SELECT * FROM v_other", tables: set(table("db", "v_other")), behind: set(table("other", "t2"))},
		{statement: "SELECT * FROM v_cycle", tables: set(table("db", "v_cycle"))},
		// A user-defined table function is named like a view, and a rowset
		// function or an xml column's method is none.
		{statement: "SELECT * FROM dbo.fn(1) AS f", tables: set(table("db", "fn")), unexpanded: set(table("db", "fn"))},
		{statement: "SELECT * FROM other.dbo.fn(1) AS f", tables: set(table("other", "fn")), unexpanded: set(table("other", "fn"))},
		{statement: "SELECT * FROM t CROSS APPLY fn(t.a) AS f", tables: set(table("db", "t"), table("db", "fn")), unexpanded: set(table("db", "fn")), conditions: true},
		{statement: "SELECT * FROM t CROSS APPLY STRING_SPLIT(t.b, ',') AS s", tables: set(table("db", "t")), conditions: true},
		{statement: "SELECT * FROM t CROSS APPLY t.b.nodes('/r') AS n(c)", tables: set(table("db", "t")), conditions: true},
		// Without a column alias, and in another case, it is a function named
		// nodes.
		{statement: "SELECT * FROM dbo.nodes('/r') AS n", tables: set(table("db", "nodes")), unexpanded: set(table("db", "nodes"))},
		{statement: "SELECT * FROM dbo.nodes(1)", tables: set(table("db", "nodes")), unexpanded: set(table("db", "nodes"))},
		{statement: "SELECT * FROM t CROSS APPLY dbo.NODES('/r') AS n(c)", tables: set(table("db", "t"), table("db", "NODES")), unexpanded: set(table("db", "NODES"))},
		{statement: "SELECT dbo.f(a) FROM t", tables: set(table("db", "t"))},
		// A user's function may have the name of a rowset function that reads
		// another server.
		{statement: "SELECT dbo.[OPENROWSET](1) FROM t", tables: set(table("db", "t"))},
		{statement: "SELECT * FROM dbo.[OPENQUERY](5)", tables: set(table("db", "OPENQUERY")), unexpanded: set(table("db", "OPENQUERY"))},
		// What a variable is set to is read like any query.
		{statement: "DECLARE @v INT = (SELECT MAX(a) FROM t)", tables: set(table("db", "t"))},
		{statement: "DECLARE @a INT = 1, @b INT = 1 + (SELECT MAX(t2.a) FROM other.dbo.t2 WHERE t2.a > 1)", tables: set(table("other", "t2")), conditions: true},
		{statement: "SET @v = (SELECT MAX(a) FROM v_other)", tables: set(table("db", "v_other")), behind: set(table("other", "t2"))},
		{statement: "SET @c = CURSOR FOR SELECT a FROM t", tables: set(table("db", "t"))},
		{statement: "SET @v = 1", tables: set()},
		// The table sources no span models.
		{statement: "SELECT * FROM CONTAINSTABLE(t, a, 'x') AS k", tables: set(table("db", "t")), conditions: true},
		{statement: "SELECT * FROM t JOIN FREETEXTTABLE(other.dbo.t2, *, 'x') AS k ON 1 = 1", tables: set(table("db", "t"), table("other", "t2")), conditions: true},
		{statement: "SELECT * FROM SEMANTICKEYPHRASETABLE(t, *) AS k", tables: set(table("db", "t")), conditions: true},
		{statement: "SELECT * FROM PREDICT(MODEL = @m, DATA = t AS d) WITH (s FLOAT) AS p", tables: set(table("db", "t"))},
		{statement: "SELECT * FROM OPENXML(@h, '/r', 1) WITH t", tables: set(table("db", "t")), conditions: true},
	} {
		access, _, err := resolveAccess(tc.statement, ResolveOptions{DefaultDatabase: "db", IgnoreCaseSensitive: true, Catalog: testCatalog()})
		if err != nil {
			t.Errorf("%q: %v", tc.statement, err)
			continue
		}
		if !maps.Equal(access.Tables, tc.tables) || !maps.Equal(access.TablesBehindViews, tc.behind) || !maps.Equal(access.Unexpanded, tc.unexpanded) {
			t.Errorf("%q: got tables %v, behind views %v, unexpanded %v; want %v, %v, %v", tc.statement, access.Tables, access.TablesBehindViews, access.Unexpanded, tc.tables, tc.behind, tc.unexpanded)
		}
		if access.HasConditions != tc.conditions {
			t.Errorf("%q: HasConditions is %t", tc.statement, access.HasConditions)
		}
	}
}

// TestResolveAccessEncryptedViews holds access to reading an encrypted view
// through the tables its sync names.
func TestResolveAccessEncryptedViews(t *testing.T) {
	for _, tc := range []struct {
		view               string
		behind, unexpanded []string
	}{
		{view: "v_enc", behind: []string{"t", "t1"}},
		{view: "v_enc_gone", behind: []string{"gone", "t"}, unexpanded: []string{"gone"}},
		{view: "v_enc_hidden", unexpanded: []string{"v_enc_hidden"}},
		{view: "v_over_enc", behind: []string{"t", "t1", "v_enc"}},
		{view: "v_over_hidden", behind: []string{"t1", "v_enc_hidden"}, unexpanded: []string{"v_enc_hidden"}},
	} {
		names := func(tables ...string) analysis.ColumnSet {
			resources := analysis.ColumnSet{}
			for _, table := range tables {
				resources[analysis.ColumnResource{Database: "db", Schema: "dbo", Table: table}] = true
			}
			return resources
		}
		access, _, err := resolveAccess("SELECT a FROM "+tc.view, ResolveOptions{DefaultDatabase: "db", IgnoreCaseSensitive: true, Catalog: testCatalog()})
		if err != nil {
			t.Fatal(err)
		}
		if !maps.Equal(access.Tables, names(tc.view)) || !maps.Equal(access.TablesBehindViews, names(tc.behind...)) || !maps.Equal(access.Unexpanded, names(tc.unexpanded...)) {
			t.Errorf("%s: got tables %v, behind views %v, unexpanded %v", tc.view, access.Tables, access.TablesBehindViews, access.Unexpanded)
		}
	}
}

// TestResolveAccessReadsKnown holds ReadsKnown to a query that returns nothing
// but what the tables it names hold.
func TestResolveAccessReadsKnown(t *testing.T) {
	for statement, want := range map[string]bool{
		"SELECT a, UPPER(b), COUNT(*) OVER (PARTITION BY c) FROM t WHERE a = 1":            true,
		"WITH x AS (SELECT a FROM t) SELECT * FROM x UNION ALL SELECT a FROM other.dbo.t2": true,
		"SELECT s.value FROM t CROSS APPLY STRING_SPLIT(t.b, ',') AS s":                    true,
		"SELECT * FROM v_enc WHERE a = 1":                                                  true,
		"SELECT * FROM v_over_enc":                                                         true,
		"SELECT * FROM v_other":                                                            true,
		"SELECT * FROM t_sum":                                                              true,
		"SELECT a, @@SPID FROM t":                                                          true,
		"SELECT * FROM v_enc_hidden":                                                       false,
		"SELECT * FROM v_over_hidden":                                                      false,
		"SELECT * FROM v_enc_gone":                                                         false,
		"SELECT * FROM gone":                                                               false,
		"SELECT a, dbo.f(a) FROM t":                                                        false,
		"SELECT a FROM t WHERE a = other.dbo.f(1)":                                         false,
		"SELECT a, (SELECT MAX(dbo.f(b)) FROM t1) FROM t":                                  false,
		"SELECT * FROM v_calls":                                                            false,
		"SELECT * FROM v_enc_calls":                                                        false,
		"SELECT a FROM t_calls":                                                            false,
		"SELECT * FROM t CROSS APPLY fn(t.a) AS f":                                         false,
		"SELECT * FROM t CROSS APPLY dbo.fn(t.a) AS f":                                     false,
		"SELECT * FROM v_query":                                                            false,
		"SELECT * FROM v_sys":                                                              false,
		"SELECT * FROM sys.objects":                                                        false,
		"SELECT * FROM PREDICT(MODEL = (SELECT b FROM t1), DATA = t AS d) WITH (s FLOAT) AS p": false,
		"SELECT geography::Point(a, b, 4326) FROM t":                                           false,
		"SELECT t.a, x.a FROM t JOIN #x AS x ON x.a = t.a":                                     false,
		"SELECT t.a, x.a FROM t CROSS JOIN @x AS x":                                            false,
		"SELECT a, @v FROM t":                                  false,
		"SELECT a INTO copied FROM t":                          false,
		"INSERT INTO t (a) OUTPUT inserted.a SELECT a FROM t1": false,
		"UPDATE t SET a = 1 OUTPUT deleted.a":                  false,
		"DECLARE @v INT = (SELECT MAX(a) FROM t)":              false,
		"SET @v = (SELECT MAX(a) FROM t)":                      false,
		"SELECT 1":                                             true,
		"EXEC p":                                               false,
		"IF EXISTS (SELECT 1 FROM t) SELECT a FROM t1":         false,
	} {
		access, _, err := resolveAccess(statement, ResolveOptions{DefaultDatabase: "db", IgnoreCaseSensitive: true, Catalog: testCatalog()})
		if err != nil {
			t.Errorf("%q: %v", statement, err)
			continue
		}
		if access.ReadsKnown != want {
			t.Errorf("%q: ReadsKnown is %t", statement, access.ReadsKnown)
		}
	}
}

// TestResolveAccessPlanOutput holds access to marking the statements a plan
// comes back for as a span does.
func TestResolveAccessPlanOutput(t *testing.T) {
	spanOptions := ResolveOptions{DefaultDatabase: "db", IgnoreCaseSensitive: true, Catalog: testCatalog(), PlanOutput: map[string]bool{}}
	accessOptions := spanOptions
	accessOptions.PlanOutput = map[string]bool{}
	for _, statement := range []string{
		"SET SHOWPLAN_XML ON", "SELECT a FROM t", "USE db", "UPDATE t SET a = 1", "SET SHOWPLAN_XML OFF", "SELECT a FROM t",
		"SET STATISTICS XML ON", "SELECT a FROM t", "USE db", "SET STATISTICS XML OFF", "SELECT a FROM t",
	} {
		resolved, err := ResolveQuerySpan(statement, spanOptions)
		if err != nil {
			t.Fatalf("%q: %v", statement, err)
		}
		access, _, err := resolveAccess(statement, accessOptions)
		if err != nil {
			t.Fatalf("%q: %v", statement, err)
		}
		span.CheckAccess(t, statement, resolved, access, nil)
	}
}
