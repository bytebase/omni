package analysis

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
)

// checkedSpan is resolveQuerySpan, holding resolveAccess to the span it
// returns, or to what it returns beside the error of a query whose lineage it
// cannot resolve.
func checkedSpan(t testing.TB, statement string, opts resolveOptions) (*analysis.ResolvedSpan, error) {
	t.Helper()
	resolved, use, err := resolveQuerySpan(statement, opts)
	checked := resolved
	if resolveErr := (*resolveError)(nil); errors.As(err, &resolveErr) {
		checked = &analysis.ResolvedSpan{Type: resolveErr.Type, SourceColumns: resolveErr.SourceColumns}
	}
	if checked != nil {
		access, accessUse, accessErr := resolveAccess(context.Background(), statement, opts, newRelationLookup(analysis.Catalog{}))
		span.CheckAccess(t, statement, checked, access, accessErr)
		if err == nil && accessUse != use {
			t.Errorf("the access switches to database %q, the span to %q\n    %s", accessUse, use, statement)
		}
	}
	return resolved, err
}

// accessNames returns set's resources, sorted, those in DB.PUBLIC by their
// table alone.
func accessNames(set analysis.ColumnSet) []string {
	names := []string{}
	for r := range set {
		name := r.Database + "." + r.Schema + "." + r.Table
		if r.Database == "DB" && r.Schema == "PUBLIC" {
			name = r.Table
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// accessCatalog has tables T, U and W in DB.PUBLIC and DB2.PUBLIC, table LOCAL
// in DB.APP, and in DB.PUBLIC the views V over T, OUTERV over V and an unknown
// GONE, SECURE, whose definition is not visible, CTEV, which reads T through a
// CTE and PUBLIC.C, and MV, a materialized view over T, with the streams ST on
// T and SGONE on a table that is not there. DB.APP has a view V over LOCAL.
func accessCatalog() analysis.Catalog {
	tables := func(names ...string) []*metadata.TableMetadata {
		var tables []*metadata.TableMetadata
		for _, name := range names {
			tables = append(tables, &metadata.TableMetadata{Name: name, Columns: []*metadata.ColumnMetadata{{Name: "ID"}, {Name: "NAME"}}})
		}
		return tables
	}
	databases := map[string]*metadata.DatabaseSchemaMetadata{
		"DB": {Name: "DB", Schemas: []*metadata.SchemaMetadata{{
			Name:   "PUBLIC",
			Tables: tables("T", "U", "W"),
			ExternalTables: []*metadata.ExternalTableMetadata{{
				Name: "EXT",
			}},
			Views: []*metadata.ViewMetadata{
				{Name: "V", Definition: "SELECT ID, NAME FROM T"},
				{Name: "OUTERV", Definition: "SELECT V.ID FROM V JOIN GONE ON V.ID = GONE.ID"},
				{Name: "SECURE"},
				{Name: "CTEV", Definition: "WITH C AS (SELECT * FROM T) SELECT C.ID FROM C, PUBLIC.C AS X"},
				{Name: "FNV", Definition: "SELECT F.X FROM T, TABLE(MY_UDTF(T.ID)) F"},
				{Name: "DYNV", Definition: "SELECT * FROM TABLE(RESULT_SCAN(LAST_QUERY_ID()))"},
			},
			MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "MV", Definition: "SELECT ID FROM T"}},
			Streams:           []*metadata.StreamMetadata{{Name: "ST", TableName: "DB.PUBLIC.T"}, {Name: "SGONE", TableName: "DB.PUBLIC.GONE"}},
		}, {
			Name:   "APP",
			Tables: tables("LOCAL"),
			Views:  []*metadata.ViewMetadata{{Name: "V", Definition: "SELECT ID FROM LOCAL"}, {Name: "FAR", Definition: "SELECT ID FROM T"}},
		}}},
		"DB2": {Name: "DB2", Schemas: []*metadata.SchemaMetadata{{Name: "PUBLIC", Tables: tables("T", "U", "W")}}},
	}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"DB", "DB2"}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if databases[name] == nil {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: databases[name], ObjectCaseSensitive: true}, nil
		},
	}
}

func accesses(schema string, script ...string) ([]*analysis.StatementAccess, error) {
	var statements []analysis.QuerySpanStatement
	for _, text := range script {
		statements = append(statements, analysis.QuerySpanStatement{Text: text, Start: analysis.Position{Line: 1, Column: 1}})
	}
	return Engine.Accesses(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB", DefaultSchema: schema, Catalog: accessCatalog()}, statements)
}

// TestAccessesCTEScope holds access to leaving out a name only where it is
// certain to be a CTE's: the documentation has a CTE take precedence over a
// table of its name, in the query the WITH clause belongs to. The span of the
// same statement names the same tables.
//
// https://docs.snowflake.com/en/sql-reference/constructs/with
// https://docs.snowflake.com/en/user-guide/queries-cte
func TestAccessesCTEScope(t *testing.T) {
	for _, tc := range []struct {
		name, statement string
		want            []string
	}{
		{"a CTE", "WITH c AS (SELECT * FROM t) SELECT * FROM c", []string{"T"}},
		{"in an ORDER BY after a parenthesis", "WITH c AS (SELECT * FROM t) SELECT id FROM c UNION (SELECT id FROM u) ORDER BY (SELECT MAX(id) FROM c)", []string{"T", "U"}},
		{"out of the parenthesis it ends in", "(WITH c AS (SELECT * FROM t) SELECT id FROM c) UNION (SELECT id FROM u) ORDER BY (SELECT MAX(id) FROM c)", []string{"C", "T", "U"}},
		{"in a subquery", "WITH c AS (SELECT * FROM t) SELECT id FROM u WHERE id IN (SELECT id FROM c)", []string{"T", "U"}},
		{"in a derived table", "WITH c AS (SELECT * FROM t) SELECT * FROM (SELECT * FROM c) AS q", []string{"T"}},
		{"shadowing a table", "WITH t AS (SELECT * FROM u) SELECT * FROM t", []string{"U"}},

		// Its own body reads the table of its name.
		{"in its own body", "WITH t AS (SELECT * FROM t) SELECT * FROM t", []string{"T"}},
		{"in a subquery of its own body", "WITH t AS (SELECT id FROM u WHERE id IN (SELECT id FROM t)) SELECT * FROM t", []string{"T", "U"}},

		// A body sees the CTEs before it alone.
		{"an earlier CTE", "WITH a AS (SELECT * FROM t), b AS (SELECT * FROM a) SELECT * FROM b", []string{"T"}},
		{"a later CTE", "WITH a AS (SELECT * FROM b), b AS (SELECT * FROM t) SELECT * FROM a, b", []string{"B", "T"}},
		{"a later CTE, with RECURSIVE", "WITH RECURSIVE a AS (SELECT * FROM b), b AS (SELECT * FROM t) SELECT * FROM a, b", []string{"B", "T"}},

		// A CTE of an inner query ends with it.
		{"an inner CTE outside", "SELECT * FROM (WITH c AS (SELECT * FROM t) SELECT * FROM c) AS q, c", []string{"C", "T"}},
		{"an inner CTE beside a WHERE", "SELECT * FROM c WHERE id IN (WITH c AS (SELECT * FROM t) SELECT id FROM c)", []string{"C", "T"}},
		{"an inner CTE of a body", "WITH a AS (WITH c AS (SELECT * FROM t) SELECT * FROM c) SELECT * FROM a, c", []string{"C", "T"}},
		{"an inner and an outer CTE of one name", "WITH c AS (SELECT * FROM t) SELECT * FROM c, (WITH c AS (SELECT * FROM u) SELECT * FROM c) AS q", []string{"T", "U"}},
		{"an inner CTE over the outer one of its name", "WITH c AS (SELECT * FROM t) SELECT * FROM (WITH c AS (SELECT * FROM c) SELECT * FROM c) AS q", []string{"T"}},

		// A WITH clause covers a whole set operation, and in parentheses the
		// operand it is in.
		{"every operand", "WITH c AS (SELECT * FROM t) SELECT * FROM c UNION ALL SELECT * FROM c MINUS SELECT * FROM c", []string{"T"}},
		{"a parenthesized operand after it", "WITH c AS (SELECT * FROM t) SELECT * FROM c UNION ALL (SELECT * FROM c)", []string{"T"}},
		{"in a parenthesized first operand", "(WITH c AS (SELECT * FROM t) SELECT * FROM c) UNION ALL SELECT * FROM c", []string{"C", "T"}},
		{"in a parenthesized pair of operands", "(WITH c AS (SELECT * FROM t) SELECT * FROM c UNION SELECT * FROM c) UNION ALL SELECT * FROM c", []string{"C", "T"}},
		{"in a parenthesized pair without one after it", "(WITH c AS (SELECT * FROM t) SELECT * FROM c UNION SELECT * FROM c) UNION ALL SELECT * FROM u", []string{"T", "U"}},
		{"in a parenthesized second operand", "SELECT * FROM c UNION ALL (WITH c AS (SELECT * FROM t) SELECT * FROM c)", []string{"C", "T"}},

		// A qualified name is a table's.
		{"qualified by the schema", "WITH c AS (SELECT * FROM t) SELECT * FROM c, public.c AS x", []string{"C", "T"}},
		{"qualified by the database", "WITH c AS (SELECT * FROM t) SELECT * FROM c, db.public.c AS x", []string{"C", "T"}},
		{"qualified by another database", "WITH c AS (SELECT * FROM t) SELECT * FROM c, db2.public.c AS x", []string{"DB2.PUBLIC.C", "T"}},

		// A WITH before a parenthesis reaches into it and after it.
		{"before a parenthesis", "WITH c AS (SELECT * FROM t) (SELECT * FROM c) UNION (SELECT id, name FROM c)", []string{"T"}},
		{"after a parenthesis", "WITH c AS (SELECT * FROM t) (SELECT * FROM u) ORDER BY (SELECT MAX(id) FROM c)", []string{"T", "U"}},
		{"recursion sorted after a parenthesis", "WITH r AS ((SELECT id FROM t) UNION ALL (SELECT id FROM r) ORDER BY 1) SELECT * FROM r", []string{"T"}},
		{"a CALL", "WITH c AS (SELECT * FROM t) CALL p((SELECT MAX(id) FROM c))", []string{"T"}},

		// An unquoted name is the upper-case one, and a quoted one itself.
		{"unquoted names of two cases", "WITH Cte AS (SELECT * FROM t) SELECT * FROM cTE", []string{"T"}},
		{"a quoted upper-case CTE", `WITH "C" AS (SELECT * FROM t) SELECT * FROM c`, []string{"T"}},
		{"a quoted upper-case reference", `WITH c AS (SELECT * FROM t) SELECT * FROM "C"`, []string{"T"}},
		{"a quoted lower-case CTE", `WITH "c" AS (SELECT * FROM t) SELECT * FROM c`, []string{"C", "T"}},
		{"a quoted lower-case reference", `WITH c AS (SELECT * FROM t) SELECT * FROM "c"`, []string{"T", "c"}},
		{"a quoted lower-case CTE and reference", `WITH "c" AS (SELECT * FROM t) SELECT * FROM "c"`, []string{"T"}},

		// The recursive term of UNION ALL reads the CTE, with the keyword or
		// without it. The anchor and any other body read the table.
		{"recursion", "WITH RECURSIVE r AS (SELECT id FROM t UNION ALL SELECT r.id FROM r JOIN u ON r.id = u.id) SELECT * FROM r", []string{"T", "U"}},
		{"recursion by a string", "WITH RECURSIVE r AS (SELECT id FROM t UNION ALL SELECT r.id FROM TABLE('r') JOIN IDENTIFIER('R') AS s ON r.id = s.id) SELECT * FROM r", []string{"T"}},
		{"recursion without the keyword", "WITH r AS (SELECT id FROM t UNION ALL SELECT id FROM r) SELECT * FROM r", []string{"T"}},
		{"recursion after two anchors", "WITH RECURSIVE r AS (SELECT id FROM t UNION ALL SELECT id FROM u UNION ALL SELECT id FROM r) SELECT * FROM r", []string{"T", "U"}},
		{"the anchor of a recursion", "WITH RECURSIVE r AS (SELECT id FROM r UNION ALL SELECT id FROM r) SELECT * FROM r", []string{"R"}},
		{"the second anchor of a recursion", "WITH RECURSIVE r AS (SELECT id FROM t UNION ALL SELECT id FROM r UNION ALL SELECT id FROM r) SELECT * FROM r", []string{"R", "T"}},
		{"a subquery of the recursive term", "WITH RECURSIVE r AS (SELECT id FROM t UNION ALL SELECT id FROM r WHERE id IN (SELECT id FROM r)) SELECT * FROM r", []string{"R", "T"}},
		{"a UNION that is no recursion", "WITH RECURSIVE r AS (SELECT id FROM t UNION SELECT id FROM r) SELECT * FROM r", []string{"R", "T"}},
		{"a UNION ALL BY NAME that is no recursion", "WITH RECURSIVE r AS (SELECT id FROM t UNION ALL BY NAME SELECT id FROM r) SELECT * FROM r", []string{"R", "T"}},
		{"a recursive term qualified by the schema", "WITH RECURSIVE r AS (SELECT id FROM t UNION ALL SELECT id FROM public.r) SELECT * FROM r", []string{"R", "T"}},

		// A target is never a CTE.
		{"the target of an INSERT", "INSERT INTO c WITH c AS (SELECT * FROM t) SELECT * FROM c", []string{"C", "T"}},
		{"the query of a CREATE TABLE", "CREATE TABLE n AS WITH c AS (SELECT * FROM t) SELECT * FROM c", []string{"T"}},
		{"an EXPLAIN", "EXPLAIN WITH c AS (SELECT * FROM t) SELECT * FROM c", []string{"T"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := accesses("", tc.statement)
			require.NoError(t, err)
			require.Equal(t, tc.want, accessNames(got[0].Tables), tc.statement)
			_, err = checkedSpan(t, tc.statement, resolveOptions{DefaultDatabase: "DB", ResolveTable: predicateCatalog.resolve, ResolveFunctions: noFunctions})
			if err != nil {
				require.ErrorAs(t, err, new(*resolveError))
			}
		})
	}
}

// TestAccessesNameEveryTable holds access to naming the tables of every
// clause, the target of a write, and the table functions a query reads.
func TestAccessesNameEveryTable(t *testing.T) {
	for _, tc := range []struct {
		statement  string
		want       []string
		unexpanded []string
		conditions bool
	}{
		// Writes name their target.
		{statement: "INSERT INTO t VALUES (1, 'a')", want: []string{"T"}},
		{statement: "INSERT OVERWRITE INTO t SELECT * FROM u", want: []string{"T", "U"}},
		{statement: "INSERT ALL WHEN id > 1 THEN INTO t ELSE INTO u SELECT id FROM w", want: []string{"T", "U", "W"}},
		{statement: "UPDATE t SET id = u.id FROM u WHERE t.id = u.id", want: []string{"T", "U"}},
		{statement: "DELETE FROM t USING u WHERE t.id = u.id", want: []string{"T", "U"}},
		{statement: "MERGE INTO t USING u ON t.id = u.id WHEN MATCHED THEN DELETE", want: []string{"T", "U"}},
		{statement: "TRUNCATE TABLE db2.public.t", want: []string{"DB2.PUBLIC.T"}},
		{statement: "COPY INTO t FROM @s", want: []string{"T"}},
		{statement: "COPY INTO @s FROM t", want: []string{"T"}},
		{statement: "COPY INTO @s FROM (SELECT * FROM t)", want: []string{"T"}},
		{statement: "EXPLAIN INSERT INTO db2.public.t SELECT * FROM u", want: []string{"DB2.PUBLIC.T", "U"}},
		{statement: "CREATE TABLE n AS SELECT * FROM t", want: []string{"T"}},
		{statement: "CREATE TASK k WAREHOUSE = w AS INSERT INTO t SELECT * FROM u", want: []string{"T", "U"}},
		{statement: "TABLE t", want: []string{"T"}},

		// A subquery in any clause.
		{statement: "SELECT id FROM t START WITH id = (SELECT MIN(id) FROM u) CONNECT BY PRIOR id = name", want: []string{"T", "U"}, conditions: true},
		{statement: "SELECT * REPLACE ((SELECT MAX(id) FROM u) AS id) FROM t", want: []string{"T", "U"}},
		{statement: "SELECT t.id FROM t ASOF JOIN u MATCH_CONDITION (t.id >= (SELECT MAX(id) FROM w))", want: []string{"T", "U", "W"}, conditions: true},
		{statement: "SELECT * FROM t AT(TIMESTAMP => (SELECT MAX(name) FROM u))", want: []string{"T", "U"}},
		{statement: "SELECT * FROM t PIVOT(SUM(id) FOR name IN (SELECT name FROM u))", want: []string{"T", "U"}, conditions: true},
		{statement: "SELECT * FROM t PIVOT(SUM(id) FOR name IN ('a')) PIVOT(MAX(x) FOR x IN (SELECT name FROM u))", want: []string{"T", "U"}, conditions: true},
		{statement: "SELECT * FROM t MATCH_RECOGNIZE(ORDER BY id MEASURES (SELECT MAX(id) FROM u) AS m PATTERN (a) DEFINE a AS id > 1)", want: []string{"T", "U"}, conditions: true},
		{statement: "SELECT * FROM (VALUES ((SELECT MAX(id) FROM u))) AS x", want: []string{"U"}},
		{statement: "SET x = (SELECT MAX(id) FROM t)", want: []string{"T"}},

		// A table function is named, unless it is a built-in one that reads no
		// table, or one whose argument names the table.
		{statement: "SELECT * FROM TABLE(my_udtf(1))", want: []string{"MY_UDTF"}, unexpanded: []string{"MY_UDTF"}},
		{statement: "SELECT * FROM t, TABLE(db2.app.my_udtf(t.id)) AS f", want: []string{"DB2.APP.MY_UDTF", "T"}, unexpanded: []string{"DB2.APP.MY_UDTF"}, conditions: true},
		{statement: "SELECT * FROM TABLE(INFORMATION_SCHEMA.QUERY_HISTORY())", want: []string{"DB.INFORMATION_SCHEMA.QUERY_HISTORY"}, unexpanded: []string{"DB.INFORMATION_SCHEMA.QUERY_HISTORY"}},
		{statement: "SELECT f.value FROM t, LATERAL FLATTEN(INPUT => t.name) AS f", want: []string{"T"}, conditions: true},
		{statement: "SELECT * FROM TABLE(GENERATOR(ROWCOUNT => 5))", want: []string{}},
		{statement: "SELECT * FROM TABLE(SPLIT_TO_TABLE('a.b', '.'))", want: []string{}},
		{statement: "SELECT * FROM TABLE(app.flatten(1))", want: []string{"DB.APP.FLATTEN"}, unexpanded: []string{"DB.APP.FLATTEN"}},
		{statement: "SELECT * FROM TABLE(app.result_scan('01b0'))", want: []string{"DB.APP.RESULT_SCAN"}, unexpanded: []string{"DB.APP.RESULT_SCAN"}},
		{statement: "SELECT * FROM TABLE(VALIDATE(t, JOB_ID => '_last'))", want: []string{"T"}, conditions: true},
		{statement: "SELECT * FROM TABLE(VALIDATE(db2.public.t, JOB_ID => '_last'))", want: []string{"DB2.PUBLIC.T"}, conditions: true},

		// IDENTIFIER of a string is the name in it.
		{statement: "SELECT * FROM IDENTIFIER('t')", want: []string{"T"}},
		{statement: `SELECT * FROM IDENTIFIER('db2.public."t"')`, want: []string{"DB2.PUBLIC.t"}, unexpanded: []string{"DB2.PUBLIC.t"}},
		{statement: "INSERT INTO IDENTIFIER('db2.public.t') SELECT * FROM t", want: []string{"DB2.PUBLIC.T", "T"}},

		// So is TABLE of a string.
		{statement: "SELECT * FROM TABLE('db2.public.t')", want: []string{"DB2.PUBLIC.T"}},
		{statement: "WITH c AS (SELECT * FROM t) SELECT * FROM TABLE('c')", want: []string{"T"}},
		{statement: "SELECT * FROM db2..t", want: []string{"DB2.PUBLIC.T"}},

		// A stage is no table.
		{statement: "INSERT INTO t SELECT $1, $2 FROM @s/a.csv", want: []string{"T"}},
		{statement: "COPY INTO t FROM (SELECT $1, u.id FROM @s, u)", want: []string{"T", "U"}},

		// The tables a function takes, and the object whose method it is.
		{statement: "INSERT INTO t SELECT * FROM TABLE(f(TABLE(u)))", want: []string{"F", "T", "U"}, unexpanded: []string{"F"}, conditions: true},
		{statement: "INSERT INTO t SELECT * FROM TABLE(m!FORECAST(1))", want: []string{"M", "T"}, unexpanded: []string{"M"}},
		{statement: "INSERT INTO t SELECT a FROM SEMANTIC_VIEW(sv METRICS a WHERE b = (SELECT MAX(id) FROM u))", want: []string{"SV", "T", "U"}, unexpanded: []string{"SV"}, conditions: true},

		{statement: "SELECT id FROM t FOR UPDATE", want: []string{"T"}},

		// The system views of a database, and a shared one's.
		{statement: "SELECT * FROM t, INFORMATION_SCHEMA.TABLES", want: []string{"DB.INFORMATION_SCHEMA.TABLES", "T"}},
		{statement: "SELECT * FROM snowflake.account_usage.query_history", want: []string{"SNOWFLAKE.ACCOUNT_USAGE.QUERY_HISTORY"}, unexpanded: []string{"SNOWFLAKE.ACCOUNT_USAGE.QUERY_HISTORY"}},

		// A result pipe names what each of its statements does.
		{statement: "SELECT * FROM t ->> SELECT * FROM $1, u", want: []string{"T", "U"}},
		{statement: "SHOW TABLES ->> SELECT * FROM $1", want: []string{}},
		{statement: "SELECT id FROM t ->> SELECT id FROM u ->> SELECT * FROM $1 JOIN $2 USING (id)", want: []string{"T", "U"}, conditions: true},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			got, err := accesses("", tc.statement)
			require.NoError(t, err)
			require.Equal(t, tc.want, accessNames(got[0].Tables))
			require.ElementsMatch(t, tc.unexpanded, accessNames(got[0].Unexpanded))
			require.Empty(t, got[0].TablesBehindViews)
			require.Equal(t, tc.conditions, got[0].HasConditions)
		})
	}
}

// TestAccessesBehindViews holds access to reading a view's definition in the
// view's own schema, and to saying which reads it cannot tell.
func TestAccessesBehindViews(t *testing.T) {
	for _, tc := range []struct {
		statement                string
		want, behind, unexpanded []string
	}{
		{statement: "SELECT * FROM v", want: []string{"V"}, behind: []string{"T"}},
		{statement: "SELECT * FROM v, t", want: []string{"T", "V"}},
		{statement: "SELECT * FROM outerv", want: []string{"OUTERV"}, behind: []string{"GONE", "T", "V"}, unexpanded: []string{"GONE"}},
		{statement: "SELECT * FROM secure", want: []string{"SECURE"}, unexpanded: []string{"SECURE"}},
		{statement: "SELECT * FROM ctev", want: []string{"CTEV"}, behind: []string{"C", "T"}, unexpanded: []string{"C"}},
		{statement: "SELECT * FROM fnv", want: []string{"FNV"}, behind: []string{"MY_UDTF", "T"}, unexpanded: []string{"MY_UDTF"}},
		{statement: "SELECT * FROM fnv, TABLE(my_udtf(1))", want: []string{"FNV", "MY_UDTF"}, behind: []string{"T"}, unexpanded: []string{"MY_UDTF"}},
		{statement: "SELECT * FROM dynv", want: []string{"DYNV"}, unexpanded: []string{"DYNV"}},
		{statement: "SELECT * FROM mv", want: []string{"MV"}, behind: []string{"T"}},
		{statement: "SELECT * FROM ext", want: []string{"EXT"}},
		{statement: "SELECT * FROM st", want: []string{"ST"}, behind: []string{"T"}},
		{statement: "SELECT * FROM sgone", want: []string{"SGONE"}, behind: []string{"GONE"}, unexpanded: []string{"GONE"}},
		// The view's schema, and not the statement's, nor PUBLIC after it.
		{statement: "SELECT * FROM app.v", want: []string{"DB.APP.V"}, behind: []string{"DB.APP.LOCAL"}},
		{statement: "SELECT * FROM app.far", want: []string{"DB.APP.FAR"}, behind: []string{"DB.APP.T"}, unexpanded: []string{"DB.APP.T"}},
		{statement: "SELECT * FROM created", want: []string{"CREATED"}, unexpanded: []string{"CREATED"}},
		{statement: "SELECT * FROM db3.public.t", want: []string{"DB3.PUBLIC.T"}, unexpanded: []string{"DB3.PUBLIC.T"}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			got, err := accesses("", tc.statement)
			require.NoError(t, err)
			require.Equal(t, tc.want, accessNames(got[0].Tables))
			require.ElementsMatch(t, tc.behind, accessNames(got[0].TablesBehindViews))
			require.ElementsMatch(t, tc.unexpanded, accessNames(got[0].Unexpanded))
		})
	}
}

// TestAccessesSearchPath holds access to where a query and a write look an
// unqualified name up with a schema selected: the default SEARCH_PATH is
// $current, $public, and DML and DDL use the current schema alone.
//
// https://docs.snowflake.com/en/sql-reference/name-resolution
func TestAccessesSearchPath(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      []string
	}{
		{"SELECT * FROM local", []string{"DB.APP.LOCAL"}},
		{"SELECT * FROM t", []string{"T"}},
		{"SELECT * FROM v", []string{"DB.APP.V"}},
		// The catalog has it in neither schema, so it may be in either.
		{"SELECT * FROM created", []string{"CREATED", "DB.APP.CREATED"}},
		{"SELECT * FROM TABLE(my_udtf(1))", []string{"DB.APP.MY_UDTF", "MY_UDTF"}},
		// A table of a function's name is not the function.
		{"SELECT * FROM TABLE(local(1))", []string{"DB.APP.LOCAL", "LOCAL"}},
		{"SELECT * FROM TABLE(t(1))", []string{"DB.APP.T", "T"}},
		{"SELECT * FROM local, TABLE(app.my_udtf(1))", []string{"DB.APP.LOCAL", "DB.APP.MY_UDTF"}},
		{"SELECT * FROM app.t", []string{"DB.APP.T"}},
		{"EXPLAIN SELECT * FROM t", []string{"T"}},
		{"WITH c AS (SELECT * FROM t) SELECT * FROM c", []string{"T"}},
		{"SELECT * FROM t WHERE EXISTS (WITH p AS PROCEDURE () RETURNS TABLE () LANGUAGE SQL AS 'x' CALL p())", []string{"T"}},
		{"SELECT * FROM t WHERE EXISTS (WITH p AS PROCEDURE () RETURNS TABLE () LANGUAGE SQL AS 'x' CALL p()) ->> SELECT * FROM $1", []string{"T"}},
		{"SHOW TABLES ->> SELECT * FROM t WHERE EXISTS (WITH p AS PROCEDURE () RETURNS TABLE () LANGUAGE SQL AS 'x' CALL p()) ->> SELECT * FROM $1", []string{"T"}},
		{"SELECT * FROM t WHERE EXISTS (WITH p AS PROCEDURE () RETURNS TABLE () LANGUAGE SQL AS 'x' CALL p()) ->> DELETE FROM u", []string{"DB.APP.T", "DB.APP.U"}},
		{"INSERT INTO t SELECT * FROM u", []string{"DB.APP.T", "DB.APP.U"}},
		{"EXPLAIN INSERT INTO t SELECT * FROM u", []string{"DB.APP.T", "DB.APP.U"}},
		{"CREATE TABLE n AS SELECT * FROM t", []string{"DB.APP.T"}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			got, err := accesses("APP", tc.statement)
			require.NoError(t, err)
			require.Equal(t, tc.want, accessNames(got[0].Tables))
		})
	}
}

// TestAccessesMatchTheCatalogsSpellingExactly holds access to telling "t" from
// T in a catalog that compares names without case.
func TestAccessesMatchTheCatalogsSpellingExactly(t *testing.T) {
	database := &analysis.Database{Name: "DB", Metadata: &metadata.DatabaseSchemaMetadata{Name: "DB", Schemas: []*metadata.SchemaMetadata{
		{Name: "APP", Tables: []*metadata.TableMetadata{{Name: "t"}}},
		{Name: "PUBLIC", Tables: []*metadata.TableMetadata{{Name: "T"}}, Views: []*metadata.ViewMetadata{{Name: "t", Definition: `SELECT * FROM T`}}},
	}}}
	catalog := analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"DB"}, nil },
		GetDatabase:       func(context.Context, string) (*analysis.Database, error) { return database, nil },
	}
	for statement, want := range map[string]struct{ tables, behind []string }{
		"SELECT * FROM t":          {[]string{"T"}, []string{}},
		`SELECT * FROM "t"`:        {[]string{"DB.APP.t"}, []string{}},
		`SELECT * FROM public."t"`: {[]string{"t"}, []string{"T"}},
	} {
		got, err := Engine.Accesses(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB", DefaultSchema: "APP", Catalog: catalog}, []analysis.QuerySpanStatement{{Text: statement}})
		require.NoError(t, err)
		require.Equal(t, want.tables, accessNames(got[0].Tables), statement)
		require.Equal(t, want.behind, accessNames(got[0].TablesBehindViews), statement)
		require.Empty(t, got[0].Unexpanded, statement)
	}
}

// TestRequestAsksTheCatalogOnce holds a request to one answer for the names and
// one for each database, however many tables and statements it reads.
func TestRequestAsksTheCatalogOnce(t *testing.T) {
	table := func(name string) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Columns: []*metadata.ColumnMetadata{{Name: "A"}}}
	}
	lists, gets := 0, 0
	request := analysis.QuerySpanRequest{DefaultDatabase: "DB", DefaultSchema: "APP", Catalog: analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) {
			lists++
			return []string{"DB"}, nil
		},
		GetDatabase: func(context.Context, string) (*analysis.Database, error) {
			gets++
			return &analysis.Database{Name: "DB", ObjectCaseSensitive: true, Metadata: &metadata.DatabaseSchemaMetadata{Name: "DB", Schemas: []*metadata.SchemaMetadata{
				{Name: "PUBLIC", Tables: []*metadata.TableMetadata{table("T1"), table("T2")}, Views: []*metadata.ViewMetadata{{Name: "V", Definition: "SELECT A FROM T1"}}},
			}}}, nil
		},
	}}
	statements := []analysis.QuerySpanStatement{{Text: "SELECT T1.A FROM T1 JOIN T2 ON T1.A = T2.A JOIN V ON V.A = T1.A"}, {Text: "SELECT * FROM NONE.T1"}, {Text: "SELECT * FROM T2"}}
	_, err := Engine.Accesses(context.Background(), request, statements)
	require.NoError(t, err)
	require.Equal(t, []int{1, 1}, []int{lists, gets})

	lists, gets = 0, 0
	_, err = Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{statements[0], statements[2]})
	require.NoError(t, err)
	require.Equal(t, []int{1, 1}, []int{lists, gets})
}

// TestAccessesAnswerUnnamedSources holds access to answering a statement whose
// text does not name everything it reads or writes, where its lineage resolves:
// it holds the tables the text names, as the span does, and in Unexpanded each
// built-in function that selects what it reads by its arguments.
func TestAccessesAnswerUnnamedSources(t *testing.T) {
	for _, tc := range []struct {
		statement        string
		kind             analysis.QueryType // Select, if unset
		want, unexpanded []string
		conditions       bool
	}{
		{statement: "SELECT * FROM TABLE(RESULT_SCAN('01b0'))", want: []string{}, unexpanded: []string{"..RESULT_SCAN"}},
		{statement: `SELECT * FROM TABLE("RESULT_SCAN"('01b0'))`, want: []string{}, unexpanded: []string{"..RESULT_SCAN"}},
		{statement: "SELECT COUNT(*) FROM TABLE(RESULT_SCAN('01b0'))", want: []string{}, unexpanded: []string{"..RESULT_SCAN"}},
		{statement: "SELECT t.id, r.* FROM t, TABLE(RESULT_SCAN('01b0')) AS r", want: []string{"T"}, unexpanded: []string{"..RESULT_SCAN"}},
		{statement: "SELECT id FROM t WHERE id IN (SELECT id FROM TABLE(RESULT_SCAN(LAST_QUERY_ID())))", want: []string{"T"}, unexpanded: []string{"..RESULT_SCAN"}, conditions: true},
		{statement: "WITH c AS (SELECT * FROM TABLE(RESULT_SCAN('01b0'))) SELECT * FROM c", want: []string{}, unexpanded: []string{"..RESULT_SCAN"}},
		{statement: "INSERT INTO t SELECT id FROM TABLE(RESULT_SCAN('01b0'))", kind: analysis.DML, want: []string{"T"}, unexpanded: []string{"..RESULT_SCAN"}},
		{statement: "CREATE TABLE n AS SELECT id FROM TABLE(RESULT_SCAN('01b0'))", kind: analysis.DDL, want: []string{}, unexpanded: []string{"..RESULT_SCAN"}},
		{statement: "EXPLAIN SELECT id FROM TABLE(RESULT_SCAN('01b0'))", kind: analysis.Explain, want: []string{}, unexpanded: []string{"..RESULT_SCAN"}},
		{statement: "SELECT * FROM TABLE(TO_QUERY('SELECT * FROM t'))", want: []string{}, unexpanded: []string{"..TO_QUERY"}},
		{statement: "SELECT * FROM TABLE(CORTEX_SEARCH_DATA_SCAN(SERVICE_NAME => 's'))", want: []string{}, unexpanded: []string{"..CORTEX_SEARCH_DATA_SCAN"}},
		{statement: "SELECT * FROM TABLE(SYSTEM$DATA_METRIC_SCAN(REF_ENTITY_NAME => 't', METRIC_NAME => 'm'))", want: []string{}, unexpanded: []string{"..SYSTEM$DATA_METRIC_SCAN"}},
		{statement: "SELECT * FROM TABLE(VALIDATE('t', JOB_ID => '_last'))", want: []string{}, unexpanded: []string{"..VALIDATE"}},

		// No result column comes from the table that the variable names.
		{statement: "INSERT INTO IDENTIFIER($x) SELECT * FROM t", kind: analysis.DML, want: []string{"IDENTIFIER($X)", "T"}, unexpanded: []string{"IDENTIFIER($X)"}},
		{statement: "INSERT INTO t SELECT * FROM IDENTIFIER($x)", kind: analysis.DML, want: []string{"IDENTIFIER($X)", "T"}, unexpanded: []string{"IDENTIFIER($X)"}},
		{statement: "SELECT id FROM t WHERE id IN (SELECT id FROM IDENTIFIER($x))", want: []string{"IDENTIFIER($X)", "T"}, unexpanded: []string{"IDENTIFIER($X)"}, conditions: true},
		{statement: "EXPLAIN SELECT * FROM IDENTIFIER($x)", kind: analysis.Explain, want: []string{"IDENTIFIER($X)"}, unexpanded: []string{"IDENTIFIER($X)"}},

		{statement: "SELECT size FROM DIRECTORY(@s)", want: []string{}, conditions: true},
		{statement: "SELECT * FROM $1", want: []string{}},
		{statement: "SELECT t.id FROM t, $1 AS r", want: []string{"T"}},
		{statement: "USE DATABASE IDENTIFIER($d)", want: []string{}},
		{statement: "USE IDENTIFIER('db2')", want: []string{}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			got, err := accesses("", tc.statement)
			require.NoError(t, err)
			require.Equal(t, cmp.Or(tc.kind, analysis.Select), got[0].Type)
			require.Equal(t, tc.want, accessNames(got[0].Tables))
			require.ElementsMatch(t, tc.unexpanded, accessNames(got[0].Unexpanded))
			require.Equal(t, tc.conditions, got[0].HasConditions)
			spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB", Catalog: accessCatalog()}, []analysis.QuerySpanStatement{{Text: tc.statement}})
			require.NoError(t, err)
			span.CheckAccess(t, tc.statement, spans[0], got[0], nil)
		})
	}
}

// TestAccessesRefuse holds access to refusing a query whose text does not say
// what it reads or switches to, where its lineage does not resolve either.
func TestAccessesRefuse(t *testing.T) {
	for _, tc := range []struct{ statement, want string }{
		{"SELECT id FROM TABLE(RESULT_SCAN(LAST_QUERY_ID()))", "RESULT_SCAN"},
		{"SELECT $1 FROM TABLE(TO_QUERY('SELECT * FROM t'))", "TO_QUERY"},
		{"SELECT * FROM TABLE(RESULT_SCAN('01b0')) ->> SELECT * FROM $1", "RESULT_SCAN"},
		{"SELECT * FROM IDENTIFIER($x)", "IDENTIFIER($x)"},
		{"SELECT * FROM TABLE($x)", "TABLE($x)"},
		{"SELECT $1 FROM @s/a.csv", "@s/a.csv"},
		{"SELECT * FROM t, IDENTIFIER($x) AS x", "IDENTIFIER($x)"},
		{"SELECT (SELECT MAX(id) FROM IDENTIFIER($x)) FROM t", "IDENTIFIER($x)"},
		{"WITH c AS (SELECT * FROM IDENTIFIER($x)) SELECT 1", "IDENTIFIER($x)"},
		{"SELECT * FROM t ->> SELECT * FROM $2", "$2"},
		{"SELECT * FROM t ->> SELECT * FROM $0", "$0"},
		{"USE DATABASE db2 ->> SELECT * FROM t", "USE in a result pipe"},
		{"USE DATABASE db2 ->> SELECT * FROM information_schema.tables", "USE in a result pipe"},
		{"SHOW TABLES ->> USE DATABASE db2", "USE in a result pipe"},
		{"SELECT * FROM t ->> USE DATABASE db2 ->> SELECT * FROM t", "USE in a result pipe"},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			_, err := accesses("", tc.statement)
			require.ErrorContains(t, err, tc.want)
			_, err = Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB", Catalog: accessCatalog()}, []analysis.QuerySpanStatement{{Text: tc.statement}})
			require.Error(t, err)
		})
	}
}

// TestAccessesIgnoreUnnamedColumns holds access to answering a query whose
// lineage is unknown only for the column an IDENTIFIER(...) names, which adds
// no table.
func TestAccessesIgnoreUnnamedColumns(t *testing.T) {
	for statement, want := range map[string][]string{
		"SELECT IDENTIFIER($c) FROM t":                             {"T"},
		"SELECT IDENTIFIER($c) FROM t, TABLE(RESULT_SCAN('01b0'))": {"T"},
	} {
		got, err := accesses("", statement)
		require.NoError(t, err, statement)
		require.Equal(t, want, accessNames(got[0].Tables), statement)
	}
}

// TestAccessesAfterUnnamedDatabase holds access to the statements after a USE
// that names its database by a variable: a query is refused where one of its
// result columns is from an unqualified table.
func TestAccessesAfterUnnamedDatabase(t *testing.T) {
	const use = "USE DATABASE IDENTIFIER($d)"
	for statement, want := range map[string][]string{
		"SELECT 1":                  {},
		"SELECT * FROM db.public.t": {"T"},
		"SELECT id FROM db.public.t WHERE id IN (SELECT id FROM u)": {"IDENTIFIER($D).PUBLIC.U", "T"},
		"INSERT INTO t VALUES (1, 'a')":                             {"IDENTIFIER($D).PUBLIC.T"},
	} {
		got, err := accesses("", use, statement)
		require.NoError(t, err, statement)
		require.Equal(t, want, accessNames(got[1].Tables), statement)
	}
	for _, use := range []string{use, "USE IDENTIFIER('db2')"} {
		_, err := accesses("", use, "SELECT * FROM t")
		require.ErrorContains(t, err, "t is in the database a USE IDENTIFIER(", use)
	}
	got, err := accesses("", use, "USE DATABASE db2", "SELECT * FROM t")
	require.NoError(t, err)
	require.Equal(t, []string{"DB2.PUBLIC.T"}, accessNames(got[2].Tables))
}

// TestAccessesSyntaxError holds access to placing a syntax error in the script
// the statement is from.
func TestAccessesSyntaxError(t *testing.T) {
	_, err := Engine.Accesses(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB", Catalog: accessCatalog()}, []analysis.QuerySpanStatement{
		{Text: "SELECT * FROM t;", Start: analysis.Position{Line: 1, Column: 1}},
		{Text: "SELECT * FORM t", Start: analysis.Position{Line: 3, Column: 5}},
	})
	var syntaxErr *analysis.SyntaxError
	require.ErrorAs(t, err, &syntaxErr)
	assert.Equal(t, 3, int(syntaxErr.Position.Line))
}

// TestAccessesFollowUse holds access to following a USE as QuerySpans does: it
// carries the database to the statements after it, and neither resolves one
// that selects a schema the statements after it would not see.
func TestAccessesFollowUse(t *testing.T) {
	script := []string{"SELECT * FROM t", "USE db2", "SELECT * FROM t", "USE SCHEMA db.public", "SELECT * FROM t", "USE WAREHOUSE w", "INSERT INTO t VALUES (1, 'a')", "USE SCHEMA app", "-- nothing"}
	got, err := accesses("", script...)
	require.NoError(t, err)
	require.Len(t, got, len(script))
	var statements []analysis.QuerySpanStatement
	for _, text := range script {
		statements = append(statements, analysis.QuerySpanStatement{Text: text})
	}
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB", Catalog: accessCatalog()}, statements)
	require.NoError(t, err)
	want := []struct {
		database string
		kind     analysis.QueryType
		tables   []string
	}{
		{"", analysis.Select, []string{"T"}},
		{"", analysis.Select, []string{}},
		{"DB2", analysis.Select, []string{"DB2.PUBLIC.T"}},
		{"DB2", analysis.Select, []string{}},
		{"", analysis.Select, []string{"T"}},
		{"", analysis.Select, []string{}},
		{"", analysis.DML, []string{"T"}},
		{"", analysis.QueryTypeUnknown, []string{}},
		{"", analysis.Select, []string{}},
	}
	for i, w := range want {
		assert.Equal(t, w.database, got[i].Database, script[i])
		assert.Equal(t, w.kind, got[i].Type, script[i])
		assert.Equal(t, w.tables, accessNames(got[i].Tables), script[i])
		if spans[i] != nil {
			assert.Equal(t, w.database, spans[i].Database, script[i])
			span.CheckAccess(t, script[i], spans[i], got[i], nil)
		}
	}
}
