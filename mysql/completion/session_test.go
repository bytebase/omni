package completion

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

func sessionMetaLoader(meta *metadatapb.DatabaseSchemaMetadata, caseSensitive bool) func(context.Context, string) (*analysis.Database, error) {
	return func(_ context.Context, db string) (*analysis.Database, error) {
		return &analysis.Database{Name: db, Metadata: meta, ObjectCaseSensitive: caseSensitive}, nil
	}
}

func TestEngineComplete_ReservedWordIdentifiersSurface(t *testing.T) {
	request := analysis.CompletionRequest{
		DefaultDatabase: "testdb",
		Catalog: analysis.Catalog{
			GetDatabase: sessionMetaLoader(&metadatapb.DatabaseSchemaMetadata{
				Name: "testdb",
				Schemas: []*metadatapb.SchemaMetadata{{
					Tables: []*metadatapb.TableMetadata{{
						Name: "order",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "select"},
							{Name: "key"},
						},
					}},
				}},
			}, true),
		},
	}

	got := Engine.Complete(context.Background(), request, "SELECT * FROM ", 1, len("SELECT * FROM "))
	require.True(t, containsCandidate(got, "`order`", analysis.CandidateTable), "got %v", got)

	got2 := Engine.Complete(context.Background(), request, "SELECT  FROM `order`", 1, len("SELECT "))
	require.True(t, containsCandidate(got2, "`select`", analysis.CandidateColumn), "got %v", got2)
	require.True(t, containsCandidate(got2, "`key`", analysis.CandidateColumn), "got %v", got2)
}

func TestEngineComplete_UnparseableColumnTypeFallsBackToStandIn(t *testing.T) {
	request := analysis.CompletionRequest{
		DefaultDatabase: "db",
		Catalog: analysis.Catalog{
			GetDatabase: sessionMetaLoader(&metadatapb.DatabaseSchemaMetadata{
				Name: "db",
				Schemas: []*metadatapb.SchemaMetadata{{
					Tables: []*metadatapb.TableMetadata{{
						Name: "t",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "good", Type: "int"},
							{Name: "weird", Type: ")"},
						},
					}},
				}},
			}, true),
		},
	}

	got := Engine.Complete(context.Background(), request, "SELECT  FROM t", 1, len("SELECT "))
	require.True(t, containsCandidate(got, "good", analysis.CandidateColumn), "got %v", got)
	require.True(t, containsCandidate(got, "weird", analysis.CandidateColumn), "got %v", got)
}

func TestEngineComplete_ReadOnlyFiltersWriteKeywords(t *testing.T) {
	loader := sessionMetaLoader(&metadatapb.DatabaseSchemaMetadata{
		Name:    "testdb",
		Schemas: []*metadatapb.SchemaMetadata{{}},
	}, true)
	const stmt = "SELECT 1; "
	all := Engine.Complete(context.Background(), analysis.CompletionRequest{DefaultDatabase: "testdb", Catalog: analysis.Catalog{GetDatabase: loader}}, stmt, 1, len(stmt))
	ro := Engine.Complete(context.Background(), analysis.CompletionRequest{ReadOnly: true, DefaultDatabase: "testdb", Catalog: analysis.Catalog{GetDatabase: loader}}, stmt, 1, len(stmt))

	for _, kw := range []string{"SELECT", "WITH", "SHOW"} {
		require.True(t, containsCandidate(all, kw, analysis.CandidateKeyword), "%s in ALL", kw)
		require.True(t, containsCandidate(ro, kw, analysis.CandidateKeyword), "%s in ReadOnly", kw)
	}
	for _, kw := range []string{"INSERT", "UPDATE", "DELETE", "CREATE", "ALTER", "DROP"} {
		require.True(t, containsCandidate(all, kw, analysis.CandidateKeyword), "%s in ALL", kw)
		require.False(t, containsCandidate(ro, kw, analysis.CandidateKeyword), "%s must be dropped in ReadOnly", kw)
	}

	roRequest := analysis.CompletionRequest{ReadOnly: true, DefaultDatabase: "testdb", Catalog: analysis.Catalog{GetDatabase: loader}}
	for _, tc := range []struct{ stmt, keep string }{
		{"SHOW ", "CREATE"},
		{"SELECT 1 FOR ", "UPDATE"},
	} {
		got := Engine.Complete(context.Background(), roRequest, tc.stmt, 1, len(tc.stmt))
		require.True(t, containsCandidate(got, tc.keep, analysis.CandidateKeyword), "%q after %q", tc.keep, tc.stmt)
	}

	gotCre := Engine.Complete(context.Background(), roRequest, "CRE", 1, len("CRE"))
	require.False(t, containsCandidate(gotCre, "CREATE", analysis.CandidateKeyword))

	gotIns := Engine.Complete(context.Background(), roRequest, "SELECT 1; INS", 1, len("SELECT 1; INS"))
	require.False(t, containsCandidate(gotIns, "INSERT", analysis.CandidateKeyword))

	gotShowCre := Engine.Complete(context.Background(), roRequest, "SHOW CRE", 1, len("SHOW CRE"))
	require.True(t, containsCandidate(gotShowCre, "CREATE", analysis.CandidateKeyword))

	gotEmpty := Engine.Complete(context.Background(), roRequest, "", 1, 0)
	require.False(t, containsCandidate(gotEmpty, "SHUTDOWN", analysis.CandidateKeyword))

	for _, postCTE := range []string{"WITH c AS (SELECT 1) ", "WITH c AS (SELECT 1) UP", "WITH c AS (SELECT 1) DEL"} {
		gotPostCTE := Engine.Complete(context.Background(), roRequest, postCTE, 1, len(postCTE))
		require.False(t, containsCandidate(gotPostCTE, "UPDATE", analysis.CandidateKeyword), "postCTE %q", postCTE)
		require.False(t, containsCandidate(gotPostCTE, "DELETE", analysis.CandidateKeyword), "postCTE %q", postCTE)
	}
}

func TestEngineComplete_CrossDBAndLazyEnumeration(t *testing.T) {
	appMeta := &metadatapb.DatabaseSchemaMetadata{
		Name: "appdb",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{Name: "t1", Columns: []*metadatapb.ColumnMetadata{{Name: "c1"}}}},
		}},
	}
	otherMeta := &metadatapb.DatabaseSchemaMetadata{
		Name: "otherdb",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{Name: "t2", Columns: []*metadatapb.ColumnMetadata{{Name: "c2"}, {Name: "c3"}}}},
		}},
	}
	loads := map[string]int{}
	listCalls := 0
	request := analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				loads[db]++
				switch db {
				case "appdb":
					return &analysis.Database{Name: db, Metadata: appMeta, ObjectCaseSensitive: true}, nil
				case "otherdb":
					return &analysis.Database{Name: db, Metadata: otherMeta, ObjectCaseSensitive: true}, nil
				default:
					return nil, nil
				}
			},
			ListDatabaseNames: func(context.Context) ([]string, error) {
				listCalls++
				return []string{"appdb", "otherdb", "unuseddb"}, nil
			},
		},
	}

	got := Engine.Complete(context.Background(), request, "SELECT otherdb.t2. FROM otherdb.t2", 1, len("SELECT otherdb.t2."))
	require.True(t, containsCandidate(got, "c2", analysis.CandidateColumn))
	require.True(t, containsCandidate(got, "c3", analysis.CandidateColumn))
	require.Zero(t, loads["unuseddb"])
	require.Zero(t, listCalls)

	otherFullMeta := &metadatapb.DatabaseSchemaMetadata{
		Name: "otherdb",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{Name: "other_tbl", Columns: []*metadatapb.ColumnMetadata{{Name: "c2"}}}},
			Views:  []*metadatapb.ViewMetadata{{Name: "other_view", Definition: "SELECT c2 FROM other_tbl"}},
		}},
	}
	otherOnlyRequest := analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				if db == "otherdb" {
					return &analysis.Database{Name: db, Metadata: otherFullMeta, ObjectCaseSensitive: true}, nil
				}
				return &analysis.Database{Name: db, Metadata: appMeta, ObjectCaseSensitive: true}, nil
			},
		},
	}
	gotOtherTbl := Engine.Complete(context.Background(), otherOnlyRequest, "SELECT * FROM otherdb.", 1, len("SELECT * FROM otherdb."))
	require.True(t, containsCandidate(gotOtherTbl, "other_tbl", analysis.CandidateTable), "got %v", gotOtherTbl)
	require.True(t, containsCandidate(gotOtherTbl, "other_view", analysis.CandidateView), "got %v", gotOtherTbl)
	require.False(t, containsCandidate(gotOtherTbl, "t1", analysis.CandidateTable), "must not leak appdb.t1 into otherdb.; got %v", gotOtherTbl)

	gotOtherView := Engine.Complete(context.Background(), otherOnlyRequest, "DROP VIEW otherdb.", 1, len("DROP VIEW otherdb."))
	require.True(t, containsCandidate(gotOtherView, "other_view", analysis.CandidateView), "got %v", gotOtherView)

	got2 := Engine.Complete(context.Background(), request, "SELECT * FROM ", 1, len("SELECT * FROM "))
	require.True(t, containsCandidate(got2, "otherdb", analysis.CandidateDatabase))
	require.True(t, containsCandidate(got2, "unuseddb", analysis.CandidateDatabase))
	require.Equal(t, 1, listCalls)
}

func TestEngineComplete_CaseCollidingAndFoldedQualifiers(t *testing.T) {
	caseSensRequest := analysis.CompletionRequest{
		DefaultDatabase: "foo",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				switch db {
				case "foo":
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{
						Name: "foo",
						Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{
							{Name: "t", Columns: []*metadatapb.ColumnMetadata{{Name: "lower_col", Type: "int"}}},
							{Name: "lower_only", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "int"}}},
						}}},
					}, ObjectCaseSensitive: true}, nil
				case "Foo":
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{
						Name: "Foo",
						Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{
							{Name: "t", Columns: []*metadatapb.ColumnMetadata{{Name: "upper_col", Type: "int"}}},
							{Name: "upper_only", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "int"}}},
						}}},
					}, ObjectCaseSensitive: true}, nil
				default:
					return nil, nil
				}
			},
		},
	}

	gotUpper := Engine.Complete(context.Background(), caseSensRequest, "SELECT Foo.t. FROM Foo.t", 1, len("SELECT Foo.t."))
	require.True(t, containsCandidate(gotUpper, "upper_col", analysis.CandidateColumn))
	require.False(t, containsCandidate(gotUpper, "lower_col", analysis.CandidateColumn))

	// Colliding default DB (foo) must NOT merge its distinct tables (lower_only) into Foo.
	gotUpperTbl := Engine.Complete(context.Background(), caseSensRequest, "SELECT * FROM Foo.", 1, len("SELECT * FROM Foo."))
	require.True(t, containsCandidate(gotUpperTbl, "upper_only", analysis.CandidateTable), "got %v", gotUpperTbl)
	require.False(t, containsCandidate(gotUpperTbl, "lower_only", analysis.CandidateTable), "foo.lower_only must not merge into Foo.; got %v", gotUpperTbl)

	// Unqualified default-DB completion keeps foo and does not merge Foo.upper_only.
	gotDefaultTbl := Engine.Complete(context.Background(), caseSensRequest, "SELECT * FROM ", 1, len("SELECT * FROM "))
	require.True(t, containsCandidate(gotDefaultTbl, "lower_only", analysis.CandidateTable), "got %v", gotDefaultTbl)
	require.False(t, containsCandidate(gotDefaultTbl, "upper_only", analysis.CandidateTable), "got %v", gotDefaultTbl)

	stmtMulti := "SELECT * FROM Foo.t JOIN foo.t ON Foo.t.lower_col = foo.t.lower_col WHERE foo.t."
	gotLower := Engine.Complete(context.Background(), caseSensRequest, stmtMulti, 1, len(stmtMulti))
	require.True(t, containsCandidate(gotLower, "lower_col", analysis.CandidateColumn))
	require.False(t, containsCandidate(gotLower, "upper_col", analysis.CandidateColumn))

	gotDerived := Engine.Complete(context.Background(), caseSensRequest, "SELECT x. FROM (SELECT * FROM Foo.t) x", 1, len("SELECT x."))
	require.True(t, containsCandidate(gotDerived, "upper_col", analysis.CandidateColumn))
	require.False(t, containsCandidate(gotDerived, "lower_col", analysis.CandidateColumn))

	gotFolded := Engine.Complete(context.Background(), analysis.CompletionRequest{
		DefaultDatabase: "",
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"appdb", "db_b"}, nil
			},
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				if db != "db_b" {
					return nil, nil
				}
				return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{
					Name:    "db_b",
					Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{{Name: "orders", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "int"}}}}}},
				}}, nil
			},
		},
	}, "SELECT DB_B.orders. FROM DB_B.orders", 1, len("SELECT DB_B.orders."))
	require.True(t, containsCandidate(gotFolded, "id", analysis.CandidateColumn))
}

func TestEngineComplete_StatementIsolationUTF16AndFunctions(t *testing.T) {
	request := analysis.CompletionRequest{
		DefaultDatabase: "db",
		Catalog: analysis.Catalog{
			GetDatabase: sessionMetaLoader(&metadatapb.DatabaseSchemaMetadata{
				Name: "db",
				Schemas: []*metadatapb.SchemaMetadata{{
					Tables: []*metadatapb.TableMetadata{
						{Name: "t1", Columns: []*metadatapb.ColumnMetadata{{Name: "a1"}}},
						{Name: "t2", Columns: []*metadatapb.ColumnMetadata{{Name: "b1"}}},
						{Name: "order", Columns: []*metadatapb.ColumnMetadata{{Name: "id"}}},
					},
					Views: []*metadatapb.ViewMetadata{{Name: "v1", Definition: "SELECT a1 FROM t1"}},
					Functions: []*metadatapb.FunctionMetadata{
						{Name: "my_udf", Definition: "CREATE FUNCTION my_udf() RETURNS INT RETURN 1"},
						{Name: "my-func", Definition: "CREATE FUNCTION `my-func`() RETURNS INT RETURN 1"},
						{Name: "f()", Definition: "CREATE FUNCTION `f()`() RETURNS INT RETURN 1"},
					},
				}},
			}, true),
		},
	}

	gotIso := Engine.Complete(context.Background(), request, "SELECT * FROM t1; SELECT  FROM t2", 1, len("SELECT * FROM t1; SELECT "))
	require.True(t, containsCandidate(gotIso, "b1", analysis.CandidateColumn))
	require.False(t, containsCandidate(gotIso, "a1", analysis.CandidateColumn))

	gotFunc := Engine.Complete(context.Background(), request, "SELECT  FROM t1", 1, len("SELECT "))
	require.True(t, containsCandidate(gotFunc, "COUNT()", analysis.CandidateFunction))
	require.True(t, containsCandidate(gotFunc, "LEFT()", analysis.CandidateFunction), "reserved built-in must stay unquoted; got %v", gotFunc)
	require.False(t, containsCandidate(gotFunc, "`LEFT`()", analysis.CandidateFunction))
	require.True(t, containsCandidate(gotFunc, "my_udf()", analysis.CandidateFunction))
	require.True(t, containsCandidate(gotFunc, "`my-func`()", analysis.CandidateFunction), "got %v", gotFunc)
	require.True(t, containsCandidate(gotFunc, "`f()`()", analysis.CandidateFunction), "got %v", gotFunc)
	require.False(t, containsCandidate(gotFunc, "my-func()", analysis.CandidateFunction))
	require.False(t, containsCandidate(gotFunc, "f()", analysis.CandidateFunction))
	require.False(t, containsCandidate(gotFunc, "COUNT", analysis.CandidateFunction))

	gotFuncParen := Engine.Complete(context.Background(), request, "SELECT CO(a1) FROM t1", 1, len("SELECT CO"))
	require.True(t, containsCandidate(gotFuncParen, "COUNT", analysis.CandidateFunction), "got %v", gotFuncParen)
	require.False(t, containsCandidate(gotFuncParen, "COUNT()", analysis.CandidateFunction), "must not insert duplicate () before existing (; got %v", gotFuncParen)

	// DDL and SHOW routine-name contexts must NOT append () to function candidates,
	// while still backtick-quoting non-identifier stored function names.
	for _, routineStmt := range []string{
		"DROP FUNCTION ",
		"DROP FUNCTION IF EXISTS ",
		"ALTER FUNCTION ",
		"SHOW CREATE FUNCTION ",
	} {
		gotRoutine := Engine.Complete(context.Background(), request, routineStmt, 1, len(routineStmt))
		require.True(t, containsCandidate(gotRoutine, "my_udf", analysis.CandidateFunction), "%q should offer bare my_udf; got %v", routineStmt, gotRoutine)
		require.True(t, containsCandidate(gotRoutine, "`my-func`", analysis.CandidateFunction), "%q should quote `my-func`; got %v", routineStmt, gotRoutine)
		require.True(t, containsCandidate(gotRoutine, "`f()`", analysis.CandidateFunction), "%q should quote `f()`; got %v", routineStmt, gotRoutine)
		require.False(t, containsCandidate(gotRoutine, "f()", analysis.CandidateFunction), "%q must preserve parens as quoted identifier; got %v", routineStmt, gotRoutine)
		require.False(t, containsCandidate(gotRoutine, "my_udf()", analysis.CandidateFunction), "%q must not append (); got %v", routineStmt, gotRoutine)
		require.False(t, containsCandidate(gotRoutine, "`my-func`()", analysis.CandidateFunction), "%q must not append (); got %v", routineStmt, gotRoutine)
	}

	gotQualifiedFunc := postProcessSessionCandidates("DROP FUNCTION otherdb.", len("DROP FUNCTION otherdb."), false, []analysis.Candidate{
		{Type: analysis.CandidateFunction, Text: "LEFT"},
		{Type: analysis.CandidateFunction, Text: "my-func"},
	}, func(string, int) bool { return false })
	require.True(t, containsCandidate(gotQualifiedFunc, "`my-func`", analysis.CandidateFunction), "got %v", gotQualifiedFunc)
	require.True(t, containsCandidate(gotQualifiedFunc, "`LEFT`", analysis.CandidateFunction), "qualified stored function matching builtin keyword should quote; got %v", gotQualifiedFunc)

	gotQualifiedExprFunc := postProcessSessionCandidates("SELECT otherdb.", len("SELECT otherdb."), false, []analysis.Candidate{
		{Type: analysis.CandidateFunction, Text: "LEFT"},
		{Type: analysis.CandidateFunction, Text: "my-func"},
	}, func(string, int) bool { return true })
	require.True(t, containsCandidate(gotQualifiedExprFunc, "`LEFT`()", analysis.CandidateFunction), "got %v", gotQualifiedExprFunc)
	require.True(t, containsCandidate(gotQualifiedExprFunc, "`my-func`()", analysis.CandidateFunction), "got %v", gotQualifiedExprFunc)

	gotViewList := Engine.Complete(context.Background(), request, "SELECT * FROM ", 1, len("SELECT * FROM "))
	require.True(t, containsCandidate(gotViewList, "v1", analysis.CandidateView), "got %v", gotViewList)

	gotView := Engine.Complete(context.Background(), request, "SELECT  FROM v1", 1, len("SELECT "))
	require.True(t, containsCandidate(gotView, "a1", analysis.CandidateColumn))

	gotQuote := Engine.Complete(context.Background(), request, "SELECT '`' FROM ", 1, len("SELECT '`' FROM "))
	require.True(t, containsCandidate(gotQuote, "`order`", analysis.CandidateTable))

	roRequest := request
	roRequest.ReadOnly = true
	gotGap := Engine.Complete(context.Background(), roRequest, "SELECT * FROM t1; ; SELEC broken", 1, len("SELECT * FROM t1; "))
	require.True(t, containsCandidate(gotGap, "SELECT", analysis.CandidateKeyword))
	require.False(t, containsCandidate(gotGap, "INSERT", analysis.CandidateKeyword))

	stmtEmoji := "SELECT '😀',  FROM t1"
	gotEmoji := Engine.Complete(context.Background(), request, stmtEmoji, 1, len("SELECT '")+2+len("', "))
	require.True(t, containsCandidate(gotEmoji, "a1", analysis.CandidateColumn))

	require.Equal(t, "`order`", QuoteIdentifierIfNeeded("order", false))
	require.Equal(t, "order", QuoteIdentifierIfNeeded("order", true))
	require.Equal(t, "a``b", QuoteIdentifierIfNeeded("a`b", true))
	require.Equal(t, "`a``b`", QuoteIdentifierIfNeeded("a`b", false))
	require.Equal(t, "users", QuoteIdentifierIfNeeded("users", false))
	require.True(t, CaretInsideBacktickIdentifier("SELECT * FROM `o", 16))
	require.False(t, CaretInsideBacktickIdentifier("SELECT '`' FROM ", 16))
	require.True(t, StatementReferencesDatabase("SELECT * FROM `otherdb` . t2", "otherdb"))
	require.False(t, StatementReferencesDatabase("SELECT /* otherdb. */ * FROM t", "otherdb"))
}

func TestEngineComplete_BrokenTrailingStatementScalesLinearly(t *testing.T) {
	var sheet strings.Builder
	sheet.WriteString("SELECT a2. FROM t1 JOIN t2 a2 ON t1.c1 = a2.c1;\n")
	sheet.WriteString("SELEC broken FROM oops;\n")
	for i := range 800 {
		fmt.Fprintf(&sheet, "SELECT col_a, col_b, col_c FROM table_%04d WHERE col_a = %d AND col_b LIKE 'pattern%%' ORDER BY col_c LIMIT 100;\n", i, i)
	}

	request := analysis.CompletionRequest{
		DefaultDatabase: "db",
		Catalog: analysis.Catalog{
			GetDatabase: sessionMetaLoader(&metadatapb.DatabaseSchemaMetadata{
				Name: "db",
				Schemas: []*metadatapb.SchemaMetadata{{
					Tables: []*metadatapb.TableMetadata{
						{Name: "t1", Columns: []*metadatapb.ColumnMetadata{{Name: "c1"}}},
						{Name: "t2", Columns: []*metadatapb.ColumnMetadata{{Name: "c1"}, {Name: "c2"}}},
					},
				}},
			}, true),
		},
	}

	started := time.Now()
	got := Engine.Complete(context.Background(), request, sheet.String(), 1, 10)
	elapsed := time.Since(started)

	require.True(t, containsCandidate(got, "c1", analysis.CandidateColumn))
	require.True(t, containsCandidate(got, "c2", analysis.CandidateColumn))
	require.Less(t, elapsed, 2*time.Second)
}

func TestDatabaseQualifiersInStatement(t *testing.T) {
	tests := []struct {
		name          string
		statement     string
		defaultDB     string
		caseSensitive bool
		want          []string
	}{
		{name: "table alias column qualifier ignored", statement: "SELECT a. FROM users a", defaultDB: "appdb"},
		{name: "join alias qualifiers in ON ignored", statement: "SELECT a2. FROM t1 JOIN t2 a2 ON t1.c1 = a2.c1", defaultDB: "appdb"},
		{name: "update set and where table qualifiers ignored", statement: "UPDATE users u SET u.name = 'x' WHERE u.id = 1", defaultDB: "appdb"},
		{name: "extract from inside scalar function ignored", statement: "SELECT EXTRACT(YEAR FROM u.created_at) FROM users u", defaultDB: "appdb"},
		{name: "cross-db table and three-part column extracts db only", statement: "SELECT otherdb.t2. FROM otherdb.t2", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "cross-db in FROM with alias qualifier in SELECT extracts db only", statement: "SELECT u. FROM otherdb.users u", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "comma-joined cross-db table", statement: "SELECT a.id FROM users a, otherdb.orders o WHERE a.id = o.user_id", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "derived table subquery cross-db reference", statement: "SELECT sub.c1 FROM (SELECT a.c1 FROM otherdb.t2 a) sub WHERE sub.c1 = 1", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "default database excluded case-insensitively", statement: "SELECT * FROM APPDB.users u WHERE u.id = 1", defaultDB: "appdb"},
		{name: "preserves backtick-quoted database casing", statement: "SELECT * FROM `OtherDB`.`users` u WHERE u.id = 1", defaultDB: "appdb", want: []string{"OtherDB"}},
		{name: "table qualifier in insert column list ignored while target db extracted", statement: "INSERT INTO otherdb.t2 (t2.c1) VALUES (1)", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "insert with priority/ignore modifiers keeps target state before INTO", statement: "INSERT LOW_PRIORITY IGNORE INTO otherdb.", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "replace with delayed modifier keeps target state before INTO", statement: "REPLACE DELAYED INTO otherdb.", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "drop view preserves object list across comma", statement: "DROP VIEW appdb.v1, otherdb.", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "drop temporary table preserves object list across comma", statement: "DROP TEMPORARY TABLE IF EXISTS appdb.t1, otherdb.", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "analyze table maintenance statement preserves list across comma and modifier", statement: "ANALYZE NO_WRITE_TO_BINLOG TABLE appdb.t1, otherdb.", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "check optimize repair checksum flush preserve list across comma", statement: "CHECK TABLE appdb.t1, db2.; OPTIMIZE LOCAL TABLE appdb.t1, db3.; REPAIR TABLE appdb.t1, db4.; CHECKSUM TABLE appdb.t1, db5.; FLUSH TABLES appdb.t1, db6.", defaultDB: "appdb", want: []string{"db2", "db3", "db4", "db5", "db6"}},
		{name: "on duplicate key update and for update do not treat qualifiers as databases", statement: "INSERT INTO appdb.t1 (id) VALUES (1) ON DUPLICATE KEY UPDATE id = a.id; SELECT * FROM t1 u FOR UPDATE OF u.", defaultDB: "appdb"},
		{name: "grant and revoke extract target db on ON and ignore role after FROM", statement: "GRANT SELECT, INSERT ON otherdb.t1 TO u; REVOKE UPDATE ON third_db.t2 FROM r.user", defaultDB: "appdb", want: []string{"otherdb", "third_db"}},
		{name: "show full columns and delete with modifiers extract db", statement: "SHOW FULL COLUMNS FROM otherdb.; DELETE LOW_PRIORITY IGNORE FROM third_db.t1 WHERE id = u.id", defaultDB: "appdb", want: []string{"otherdb", "third_db"}},
		{name: "ddl create trigger on cross-db table", statement: "CREATE TRIGGER tr BEFORE INSERT ON otherdb.t2 FOR EACH ROW SET NEW.c1 = 1", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "join with incomplete qualifier in FROM and ON", statement: "SELECT a. FROM users a JOIN otherdb.orders o ON a. = o.user_id WHERE o.", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "desc in order by ignored", statement: "SELECT * FROM users u ORDER BY u.id DESC", defaultDB: "appdb"},
		{name: "truncate without TABLE keyword extracts db while TRUNCATE function call does not", statement: "TRUNCATE otherdb.; SELECT TRUNCATE(a.amount, 2) FROM users a", defaultDB: "appdb", want: []string{"otherdb"}},
		{name: "drop sequence comma list and tidb import into extract dbs", statement: "DROP SEQUENCE IF EXISTS db1.s1, otherdb.; IMPORT INTO third_db.t1 FROM 's3://bucket/path'", defaultDB: "appdb", want: []string{"db1", "otherdb", "third_db"}},
		{name: "cache index and load index into cache extract table lists", statement: "CACHE INDEX db1.t1, db2. IN hot_cache; LOAD INDEX INTO CACHE db3.t1 INDEX (idx1), db4.", defaultDB: "appdb", want: []string{"db1", "db2", "db3", "db4"}},
		{name: "function return expression does not treat qualifier as database", statement: "CREATE FUNCTION fn() RETURNS INT RETURN a.x", defaultDB: "appdb"},
		{name: "dollar and unicode identifiers preserved as single database qualifiers", statement: "SELECT sales$archive.t1., café$2. FROM café$2.users u JOIN users a$1 ON a$1.id = u.id", defaultDB: "appdb", want: []string{"sales$archive", "café$2"}},
		{name: "parenthesized table references in UPDATE and DELETE USING extract dbs", statement: "UPDATE LOW_PRIORITY (otherdb.t1 JOIN db2.t2 ON t1.id = t2.id) SET t1.c = a.c; DELETE FROM db3.t1 USING (db4.t1 JOIN db5.t2 ON t1.id = t2.id) WHERE a.id = 1", defaultDB: "appdb", want: []string{"otherdb", "db2", "db3", "db4", "db5"}},
		{name: "case-sensitive mode preserves case-distinct database qualifiers", statement: "SELECT Foo.t. FROM Foo.t", defaultDB: "foo", caseSensitive: true, want: []string{"Foo"}},
		{name: "delete multi-table target before FROM extracts db while ignoring alias wildcard", statement: "DELETE otherdb., db2.t1 FROM otherdb.t1 JOIN db2.t1; DELETE a.* FROM users a", defaultDB: "appdb", want: []string{"otherdb", "db2"}},
		{name: "grant wildcard on database still extracts db", statement: "GRANT SELECT ON otherdb.* TO 'u'@'%'", defaultDB: "appdb", want: []string{"otherdb"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := databaseQualifiersInStatement(tc.statement, tc.defaultDB, tc.caseSensitive)
			require.Equal(t, tc.want, got)
		})
	}
}

// populateCatalog reports what Complete's first catalog holds for a statement.
func populateCatalog(
	ctx context.Context,
	request analysis.CompletionRequest,
	statement string,
	pos int,
	hasDBRule func(sql string, offset int) bool,
	registerDB func(name string),
	loadDB func(name string, meta *metadatapb.DatabaseSchemaMetadata),
	setCurrentDB func(name string),
) {
	plan := buildSessionCatalogPlan(ctx, request, statement, pos, hasDBRule)
	for _, entry := range plan.primaryEntries {
		if entry.meta != nil {
			loadDB(entry.name, entry.meta)
		} else {
			registerDB(entry.name)
		}
	}
	setCurrentDB(plan.primaryCurrentDB)
}

func TestPopulateCatalog_SkipsEnumerationAndCollidingMerges(t *testing.T) {
	listCalls := 0
	var loaded []string
	var registered []string

	request := analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				listCalls++
				return []string{"appdb", "otherdb", "unuseddb"}, nil
			},
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				loaded = append(loaded, db)
				return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: db}, ObjectCaseSensitive: true}, nil
			},
		},
	}

	populateCatalog(
		context.Background(),
		request,
		"SELECT a. FROM users a",
		len("SELECT a."),
		func(string, int) bool { return false },
		func(name string) { registered = append(registered, name) },
		func(string, *metadatapb.DatabaseSchemaMetadata) {},
		func(string) {},
	)
	require.Zero(t, listCalls)
	require.Empty(t, registered)
	require.Equal(t, []string{"appdb"}, loaded)

	loaded = nil
	populateCatalog(
		context.Background(),
		request,
		"SELECT otherdb.t2. FROM otherdb.t2",
		len("SELECT otherdb.t2."),
		func(string, int) bool { return false },
		func(name string) { registered = append(registered, name) },
		func(string, *metadatapb.DatabaseSchemaMetadata) {},
		func(string) {},
	)
	require.Zero(t, listCalls)
	require.Empty(t, registered)
	require.Equal(t, []string{"appdb", "otherdb"}, loaded)

	loaded = nil
	populateCatalog(
		context.Background(),
		request,
		"SELECT * FROM ",
		len("SELECT * FROM "),
		func(string, int) bool { return true },
		func(name string) { registered = append(registered, name) },
		func(string, *metadatapb.DatabaseSchemaMetadata) {},
		func(string) {},
	)
	require.Equal(t, 1, listCalls)
	require.Equal(t, []string{"otherdb", "unuseddb"}, registered)
	require.Equal(t, []string{"appdb"}, loaded)

	// Case-sensitive mode loads only the prioritized database per lowercased catalog slot.
	caseSensListCalls := 0
	var caseSensLoaded []string
	populateCatalog(
		context.Background(),
		analysis.CompletionRequest{
			DefaultDatabase: "foo",
			Catalog: analysis.Catalog{
				ListDatabaseNames: func(context.Context) ([]string, error) {
					caseSensListCalls++
					return []string{"foo", "Foo"}, nil
				},
				GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
					if db != "foo" && db != "Foo" {
						return nil, nil
					}
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: db}, ObjectCaseSensitive: true}, nil
				},
			},
		},
		"SELECT Foo.t. FROM Foo.t",
		len("SELECT Foo.t."),
		func(string, int) bool { return false },
		func(string) {},
		func(name string, _ *metadatapb.DatabaseSchemaMetadata) { caseSensLoaded = append(caseSensLoaded, name) },
		func(string) {},
	)
	require.Zero(t, caseSensListCalls)
	require.Equal(t, []string{"Foo"}, caseSensLoaded)

	// Case-folded qualifier resolves canonically via lazy enumeration on miss.
	caseFoldListCalls := 0
	var caseFoldLoaded []string
	populateCatalog(
		context.Background(),
		analysis.CompletionRequest{
			DefaultDatabase: "appdb",
			Catalog: analysis.Catalog{
				ListDatabaseNames: func(context.Context) ([]string, error) {
					caseFoldListCalls++
					return []string{"appdb", "db_b"}, nil
				},
				GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
					if db != "appdb" && db != "db_b" {
						return nil, nil
					}
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: db}}, nil
				},
			},
		},
		"SELECT DB_B.orders. FROM DB_B.orders",
		len("SELECT DB_B.orders."),
		func(string, int) bool { return false },
		func(string) {},
		func(name string, _ *metadatapb.DatabaseSchemaMetadata) { caseFoldLoaded = append(caseFoldLoaded, name) },
		func(string) {},
	)
	require.Equal(t, 1, caseFoldListCalls)
	require.Equal(t, []string{"appdb", "db_b"}, caseFoldLoaded)

	var multiCaseLoaded []string
	stmtMultiCase := "SELECT * FROM Foo.t JOIN foo.t ON Foo.t.id = foo.t.id WHERE foo.t."
	populateCatalog(
		context.Background(),
		analysis.CompletionRequest{
			DefaultDatabase: "appdb",
			Catalog: analysis.Catalog{
				GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: db}, ObjectCaseSensitive: true}, nil
				},
			},
		},
		stmtMultiCase,
		len(stmtMultiCase),
		func(string, int) bool { return false },
		func(string) {},
		func(name string, _ *metadatapb.DatabaseSchemaMetadata) {
			multiCaseLoaded = append(multiCaseLoaded, name)
		},
		func(string) {},
	)
	require.Equal(t, []string{"appdb", "foo"}, multiCaseLoaded)

	missingDefaultListCalls := 0
	populateCatalog(
		context.Background(),
		analysis.CompletionRequest{
			DefaultDatabase: "missing_db",
			Catalog: analysis.Catalog{
				ListDatabaseNames: func(context.Context) ([]string, error) {
					missingDefaultListCalls++
					return []string{"missing_db", "otherdb"}, nil
				},
				GetDatabase: func(_ context.Context, _ string) (*analysis.Database, error) {
					return nil, nil
				},
			},
		},
		"SELECT a. FROM users a",
		len("SELECT a."),
		func(string, int) bool { return false },
		func(string) {},
		func(string, *metadatapb.DatabaseSchemaMetadata) {},
		func(string) {},
	)
	require.Zero(t, missingDefaultListCalls)

	var aliasCaseLoaded []string
	stmtAliasCase := "SELECT x. FROM foo.t y JOIN Foo.t x"
	populateCatalog(
		context.Background(),
		analysis.CompletionRequest{
			DefaultDatabase: "appdb",
			Catalog: analysis.Catalog{
				GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: db}, ObjectCaseSensitive: true}, nil
				},
			},
		},
		stmtAliasCase,
		len("SELECT x."),
		func(string, int) bool { return false },
		func(string) {},
		func(name string, _ *metadatapb.DatabaseSchemaMetadata) {
			aliasCaseLoaded = append(aliasCaseLoaded, name)
		},
		func(string) {},
	)
	require.Equal(t, []string{"appdb", "Foo"}, aliasCaseLoaded)

	var unqualifiedLoaded []string
	populateCatalog(
		context.Background(),
		analysis.CompletionRequest{
			DefaultDatabase: "foo",
			Catalog: analysis.Catalog{
				GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: db}, ObjectCaseSensitive: true}, nil
				},
			},
		},
		"SELECT  FROM local JOIN Foo.remote",
		len("SELECT "),
		func(string, int) bool { return false },
		func(string) {},
		func(name string, _ *metadatapb.DatabaseSchemaMetadata) {
			unqualifiedLoaded = append(unqualifiedLoaded, name)
		},
		func(string) {},
	)
	require.Equal(t, []string{"foo"}, unqualifiedLoaded)

	for _, tc := range []struct {
		name string
		stmt string
		pos  int
	}{
		{name: "derived table alias", stmt: "SELECT x. FROM (SELECT * FROM Foo.t) x", pos: len("SELECT x.")},
		{name: "cte alias", stmt: "WITH c AS (SELECT * FROM Foo.t) SELECT x. FROM c x", pos: len("WITH c AS (SELECT * FROM Foo.t) SELECT x.")},
		{name: "cte alias case-insensitive and nested CTE isolation", stmt: "WITH C AS (SELECT * FROM Foo.t) SELECT x., (WITH c AS (SELECT * FROM foo.t) SELECT 1 FROM c) FROM c x", pos: len("WITH C AS (SELECT * FROM Foo.t) SELECT x.")},
		{name: "multi-db CTE projects non-default case-colliding db", stmt: "WITH c AS (SELECT Foo.t.remote FROM foo.local JOIN Foo.t) SELECT x. FROM c x", pos: len("WITH c AS (SELECT Foo.t.remote FROM foo.local JOIN Foo.t) SELECT x.")},
		{name: "multi-db derived table projects non-default case-colliding db", stmt: "SELECT x. FROM (SELECT Foo.t.remote FROM foo.local JOIN Foo.t) x", pos: len("SELECT x.")},
		{name: "multi-db derived table projects aliased star", stmt: "SELECT x. FROM (SELECT y.* FROM foo.t z JOIN Foo.t y) x", pos: len("SELECT x.")},
		{name: "multi-db CTE projects aliased column inside expression and ignores WHERE", stmt: "WITH c AS (SELECT COALESCE(y.remote, 0) FROM foo.local z JOIN Foo.t y WHERE foo.local.id = 1) SELECT x. FROM c x", pos: len("WITH c AS (SELECT COALESCE(y.remote, 0) FROM foo.local z JOIN Foo.t y WHERE foo.local.id = 1) SELECT x.")},
		{name: "multi-db double-parenthesized CTE projects aliased star", stmt: "WITH c AS ((SELECT y.* FROM foo.t z JOIN Foo.t y)) SELECT x. FROM c x", pos: len("WITH c AS ((SELECT y.* FROM foo.t z JOIN Foo.t y)) SELECT x.")},
		{name: "unqualified caret with sole colliding explicit source", stmt: "SELECT  FROM Foo.t", pos: len("SELECT ")},
		{name: "unqualified caret inside subquery ignores outer unqualified table", stmt: "SELECT (SELECT  FROM Foo.t) FROM local", pos: len("SELECT (SELECT ")},
		{name: "unqualified caret with sole CTE backed by colliding source", stmt: "WITH c AS (SELECT * FROM Foo.t) SELECT  FROM c", pos: len("WITH c AS (SELECT * FROM Foo.t) SELECT ")},
		{name: "unqualified caret in INSERT column list of colliding source", stmt: "INSERT INTO Foo.t (", pos: len("INSERT INTO Foo.t (")},
		{name: "constant CTE without backing DB before colliding explicit source", stmt: "WITH c AS (SELECT 1 AS n) SELECT  FROM c JOIN Foo.t", pos: len("WITH c AS (SELECT 1 AS n) SELECT ")},
		{name: "recursive constant CTE without backing DB before colliding explicit source", stmt: "WITH RECURSIVE c AS (SELECT 1 AS n UNION ALL SELECT n+1 FROM c WHERE n < 2) SELECT  FROM c JOIN Foo.t", pos: len("WITH RECURSIVE c AS (SELECT 1 AS n UNION ALL SELECT n+1 FROM c WHERE n < 2) SELECT ")},
		{name: "lateral derived table on colliding explicit source", stmt: "SELECT  FROM LATERAL (SELECT * FROM Foo.t) x", pos: len("SELECT ")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var loadedOrder []string
			populateCatalog(
				context.Background(),
				analysis.CompletionRequest{
					DefaultDatabase: "foo",
					Catalog: analysis.Catalog{
						GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
							return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: db}, ObjectCaseSensitive: true}, nil
						},
					},
				},
				tc.stmt,
				tc.pos,
				func(string, int) bool { return false },
				func(string) {},
				func(name string, _ *metadatapb.DatabaseSchemaMetadata) { loadedOrder = append(loadedOrder, name) },
				func(string) {},
			)
			require.Equal(t, []string{"Foo"}, loadedOrder)
		})
	}
}

func TestPostProcessSessionCandidates_PreservesDistinctDefinitionsAndParens(t *testing.T) {
	got := postProcessSessionCandidates(
		"SELECT '😀', ",
		len("SELECT '😀', "),
		false,
		[]analysis.Candidate{
			{Type: analysis.CandidateColumn, Text: "id", Definition: "appdb.t2.id | int"},
			{Type: analysis.CandidateColumn, Text: "id", Definition: "appdb.t1.id | int"},
			{Type: analysis.CandidateFunction, Text: "COUNT"},
			{Type: analysis.CandidateFunction, Text: "f()"},
			{Type: analysis.CandidateFunction, Text: "SUM"},
		},
		func(string, int) bool { return true },
	)

	require.Equal(t, []analysis.Candidate{
		{Type: analysis.CandidateColumn, Text: "id", Definition: "appdb.t1.id | int"},
		{Type: analysis.CandidateColumn, Text: "id", Definition: "appdb.t2.id | int"},
		{Type: analysis.CandidateFunction, Text: "COUNT()"},
		{Type: analysis.CandidateFunction, Text: "SUM()"},
		{Type: analysis.CandidateFunction, Text: "`f()`()"},
	}, got)

	for _, tc := range []struct {
		name string
		stmt string
		pos  int
	}{
		{name: "immediate paren", stmt: "SELECT CO(id) FROM t", pos: len("SELECT CO")},
		{name: "mid-ident before paren", stmt: "SELECT COUNT(id) FROM t", pos: len("SELECT CO")},
		{name: "space before paren", stmt: "SELECT CO (id) FROM t", pos: len("SELECT CO")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotParen := postProcessSessionCandidates(
				tc.stmt,
				tc.pos,
				false,
				[]analysis.Candidate{{Type: analysis.CandidateFunction, Text: "COUNT"}},
				func(string, int) bool { return true },
			)
			require.Equal(t, []analysis.Candidate{{Type: analysis.CandidateFunction, Text: "COUNT"}}, gotParen)
		})
	}
}

func TestDollarAndUnicodeIdentifiersConsistentAcrossHelpers(t *testing.T) {
	require.Equal(t, len("sales$archive"), extractIdentPrefixLen("USE sales$archive", len("USE sales$archive")))
	require.Equal(t, len("sales$"), extractIdentPrefixLen("SELECT * FROM sales$", len("SELECT * FROM sales$")))
	require.Equal(t, len("café$2"), extractIdentPrefixLen("USE café$2", len("USE café$2")))
	require.Equal(t, 1, extractIdentPrefixLen("sales$archive.t", len("sales$archive.t")))

	require.True(t, StatementReferencesDatabase("SELECT * FROM sales$archive.t1", "sales$archive"))
	require.False(t, StatementReferencesDatabase("SELECT * FROM sales$archive.t1", "archive"))
	require.False(t, StatementReferencesDatabase("SELECT * FROM café.t1", "fé"))

	require.False(t, identifierNeedsQuoting("sales$archive", nil))
	require.True(t, identifierNeedsQuoting("1$bad", nil))

	require.Equal(t, "a``b", quoteIdentifierIfNeeded("a`b", true, nil))
	require.Equal(t, "`a``b`", quoteIdentifierIfNeeded("a`b", false, nil))

	ident, _, ok := identBeforeDot("SELECT * FROM otherdb.", len("SELECT * FROM otherdb."))
	require.True(t, ok)
	require.Equal(t, "otherdb", ident)
	ident, _, ok = identBeforeDot("SELECT * FROM `a``b` . ", len("SELECT * FROM `a``b` . "))
	require.True(t, ok)
	require.Equal(t, "a`b", ident)
	_, _, ok = identBeforeDot("SELECT * FROM ", len("SELECT * FROM "))
	require.False(t, ok)

	require.True(t, caretAtStatementStart("WITH c AS (SELECT 1) ", len("WITH c AS (SELECT 1) ")))
	require.True(t, caretAtStatementStart("WITH RECURSIVE c1(a) AS (SELECT 1), c2 AS (SELECT 2) UP", len("WITH RECURSIVE c1(a) AS (SELECT 1), c2 AS (SELECT 2) UP")))
	require.False(t, caretAtStatementStart("WITH c AS (SELECT 1), ", len("WITH c AS (SELECT 1), ")))
	require.False(t, caretAtStatementStart("WITH c AS (SELECT 1) SELECT * FROM c WHERE a = 1 FOR ", len("WITH c AS (SELECT 1) SELECT * FROM c WHERE a = 1 FOR ")))
	require.False(t, caretAtStatementStart("WITH c AS (SELECT 1) SELECT (1) ", len("WITH c AS (SELECT 1) SELECT (1) ")))
}

func TestEngineComplete_All12ReproScenarios(t *testing.T) {
	remoteMeta := &metadatapb.DatabaseSchemaMetadata{
		Name: "remote",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{
				Name:    "orders",
				Columns: []*metadatapb.ColumnMetadata{{Name: "order_id"}, {Name: "amount"}},
			}},
			Views: []*metadatapb.ViewMetadata{{
				Name:       "order_view",
				Definition: "SELECT order_id FROM orders",
			}},
			Procedures: []*metadatapb.ProcedureMetadata{{
				Name:       "sync_orders",
				Definition: "CREATE PROCEDURE sync_orders() BEGIN SELECT 1; END",
			}},
		}},
	}
	appMeta := &metadatapb.DatabaseSchemaMetadata{
		Name: "appdb",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{
				{Name: "orders", Columns: []*metadatapb.ColumnMetadata{{Name: "local_col"}}},
				{Name: "café_tbl", Columns: []*metadatapb.ColumnMetadata{{Name: "id"}}},
				{Name: "sales$archive", Columns: []*metadatapb.ColumnMetadata{{Name: "id"}}},
			},
			Functions: []*metadatapb.FunctionMetadata{
				{Name: "LEFT", Definition: "CREATE FUNCTION `LEFT`() RETURNS INT RETURN 1"},
				{Name: "my-func", Definition: "CREATE FUNCTION `my-func`() RETURNS INT RETURN 1"},
			},
		}},
	}
	upperFoo := &metadatapb.DatabaseSchemaMetadata{
		Name: "Foo",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{
				Name:    "up",
				Columns: []*metadatapb.ColumnMetadata{{Name: "up_col"}},
			}},
		}},
	}
	lowerFoo := &metadatapb.DatabaseSchemaMetadata{
		Name: "foo",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{
				Name:    "lo",
				Columns: []*metadatapb.ColumnMetadata{{Name: "lo_col"}},
			}},
		}},
	}

	request := analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"appdb", "remote"}, nil
			},
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				switch db {
				case "appdb":
					return &analysis.Database{Name: db, Metadata: appMeta, ObjectCaseSensitive: true}, nil
				case "remote":
					return &analysis.Database{Name: db, Metadata: remoteMeta, ObjectCaseSensitive: true}, nil
				default:
					return nil, nil
				}
			},
		},
	}

	// 1. Qualified routine/view names resolve as procedures/views, not tables.
	gotCall := Engine.Complete(context.Background(), request, "CALL remote.", 1, len("CALL remote."))
	require.True(t, containsCandidate(gotCall, "sync_orders", analysis.CandidateProcedure), "got %v", gotCall)
	require.False(t, containsCandidate(gotCall, "orders", analysis.CandidateTable), "got %v", gotCall)
	require.False(t, containsCandidate(gotCall, "order_view", analysis.CandidateView), "got %v", gotCall)

	gotDropView := Engine.Complete(context.Background(), request, "DROP VIEW remote.", 1, len("DROP VIEW remote."))
	require.True(t, containsCandidate(gotDropView, "order_view", analysis.CandidateView), "got %v", gotDropView)
	require.False(t, containsCandidate(gotDropView, "orders", analysis.CandidateTable), "got %v", gotDropView)

	// 2. CTE columns resolve from remote tables without falling back to defaultDB.
	gotCTE := Engine.Complete(context.Background(), request, "WITH c AS (SELECT * FROM remote.orders) SELECT c. FROM c", 1, len("WITH c AS (SELECT * FROM remote.orders) SELECT c."))
	require.True(t, containsCandidate(gotCTE, "order_id", analysis.CandidateColumn), "got %v", gotCTE)
	require.True(t, containsCandidate(gotCTE, "amount", analysis.CandidateColumn), "got %v", gotCTE)
	require.False(t, containsCandidate(gotCTE, "local_col", analysis.CandidateColumn), "got %v", gotCTE)

	// 3. Quoted, Unicode, and $ identifiers complete mid-token.
	gotBacktick := Engine.Complete(context.Background(), request, "SELECT * FROM `or", 1, len("SELECT * FROM `or"))
	require.True(t, containsCandidate(gotBacktick, "orders", analysis.CandidateTable), "got %v", gotBacktick)

	gotUnicode := Engine.Complete(context.Background(), request, "SELECT * FROM café", 1, len("SELECT * FROM café"))
	require.True(t, containsCandidate(gotUnicode, "café_tbl", analysis.CandidateTable), "got %v", gotUnicode)

	gotDollar := Engine.Complete(context.Background(), request, "SELECT * FROM sales$a", 1, len("SELECT * FROM sales$a"))
	require.True(t, containsCandidate(gotDollar, "sales$archive", analysis.CandidateTable), "got %v", gotDollar)

	// 4. Case-sensitive databases never collapse and missing case variant stays empty.
	csRequest := analysis.CompletionRequest{
		DefaultDatabase: "foo",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				switch db {
				case "Foo":
					return &analysis.Database{Name: db, Metadata: upperFoo, ObjectCaseSensitive: true}, nil
				case "foo":
					return &analysis.Database{Name: db, Metadata: lowerFoo, ObjectCaseSensitive: true}, nil
				default:
					return nil, nil
				}
			},
		},
	}
	gotBothCS := Engine.Complete(context.Background(), csRequest, "SELECT  FROM Foo.up JOIN foo.lo", 1, len("SELECT "))
	require.True(t, containsCandidate(gotBothCS, "up_col", analysis.CandidateColumn), "got %v", gotBothCS)
	require.True(t, containsCandidate(gotBothCS, "lo_col", analysis.CandidateColumn), "got %v", gotBothCS)

	gotWrongCase := Engine.Complete(context.Background(), csRequest, "SELECT * FROM FOO.", 1, len("SELECT * FROM FOO."))
	require.False(t, containsCandidate(gotWrongCase, "lo", analysis.CandidateTable), "got %v", gotWrongCase)

	// 5. Comment between qualifier and dot still resolves target database.
	gotCommentDot := Engine.Complete(context.Background(), request, "SELECT * FROM remote /* note */ .", 1, len("SELECT * FROM remote /* note */ ."))
	require.True(t, containsCandidate(gotCommentDot, "orders", analysis.CandidateTable), "got %v", gotCommentDot)
	require.False(t, containsCandidate(gotCommentDot, "café_tbl", analysis.CandidateTable), "got %v", gotCommentDot)

	// 6. Comma after JOIN USING(...) or ON ... still loads subsequent database.
	gotUsingComma := Engine.Complete(context.Background(), request, "SELECT * FROM t JOIN u USING (id), remote.", 1, len("SELECT * FROM t JOIN u USING (id), remote."))
	require.True(t, containsCandidate(gotUsingComma, "orders", analysis.CandidateTable), "got %v", gotUsingComma)

	gotOnComma := Engine.Complete(context.Background(), request, "SELECT * FROM t JOIN u ON t.id=u.id, remote.", 1, len("SELECT * FROM t JOIN u ON t.id=u.id, remote."))
	require.True(t, containsCandidate(gotOnComma, "orders", analysis.CandidateTable), "got %v", gotOnComma)

	// 7. Empty DefaultDatabase must not adopt remote DB as current default.
	noDefRequest := request
	noDefRequest.DefaultDatabase = ""
	gotNoDef := Engine.Complete(context.Background(), noDefRequest, "SELECT * FROM  JOIN remote.orders", 1, len("SELECT * FROM "))
	require.False(t, containsCandidate(gotNoDef, "orders", analysis.CandidateTable), "got %v", gotNoDef)

	// 8. Failed GetDatabase lookup must not invent a database suggestion.
	gotMissing := Engine.Complete(context.Background(), request, "SELECT * FROM  JOIN missing.t", 1, len("SELECT * FROM "))
	require.True(t, containsCandidate(gotMissing, "remote", analysis.CandidateDatabase), "got %v", gotMissing)
	require.False(t, containsCandidate(gotMissing, "missing", analysis.CandidateDatabase), "got %v", gotMissing)

	// 9. Stored function named like reserved built-in keyword quotes in DDL.
	gotDropLeft := Engine.Complete(context.Background(), request, "DROP FUNCTION LEF", 1, len("DROP FUNCTION LEF"))
	require.True(t, containsCandidate(gotDropLeft, "`LEFT`", analysis.CandidateFunction), "got %v", gotDropLeft)
	require.False(t, containsCandidate(gotDropLeft, "LEFT", analysis.CandidateFunction), "got %v", gotDropLeft)

	// 10. Nested CTE still filters write keywords in read-only mode.
	roRequest := request
	roRequest.ReadOnly = true
	gotNestedRO := Engine.Complete(context.Background(), roRequest, "WITH c AS (WITH d AS (SELECT 1) SELECT * FROM d) ", 1, len("WITH c AS (WITH d AS (SELECT 1) SELECT * FROM d) "))
	require.True(t, containsCandidate(gotNestedRO, "SELECT", analysis.CandidateKeyword), "got %v", gotNestedRO)
	require.False(t, containsCandidate(gotNestedRO, "UPDATE", analysis.CandidateKeyword), "got %v", gotNestedRO)
	require.False(t, containsCandidate(gotNestedRO, "DELETE", analysis.CandidateKeyword), "got %v", gotNestedRO)

	// 11. Comment before existing '(' suppresses extra '()'.
	gotCommentParen := Engine.Complete(context.Background(), request, "SELECT my /* note */ ()", 1, len("SELECT my"))
	require.True(t, containsCandidate(gotCommentParen, "`my-func`", analysis.CandidateFunction), "got %v", gotCommentParen)
	require.False(t, containsCandidate(gotCommentParen, "`my-func`()", analysis.CandidateFunction), "got %v", gotCommentParen)

	// 12. StatementReferencesDatabase respects quoted identifier token boundaries.
	require.False(t, StatementReferencesDatabase("SELECT `old.db.foo` FROM t", "db"))
	require.True(t, StatementReferencesDatabase("SELECT * FROM `a``b`.t", "a`b"))
}

func TestEngineComplete_CodexRound4Fixes(t *testing.T) {
	dbs := map[string]*metadatapb.DatabaseSchemaMetadata{
		"appdb": {
			Name: "appdb",
			Schemas: []*metadatapb.SchemaMetadata{{
				Tables: []*metadatapb.TableMetadata{
					{
						Name:    "t1",
						Columns: []*metadatapb.ColumnMetadata{{Name: "outer_col"}, {Name: "shared_id"}},
					},
					{
						Name:    "t2",
						Columns: []*metadatapb.ColumnMetadata{{Name: "inner_col"}, {Name: "shared_id"}},
					},
				},
			}},
		},
		"remote": {
			Name: "remote",
			Schemas: []*metadatapb.SchemaMetadata{{
				Tables: []*metadatapb.TableMetadata{
					{
						Name:    "orders",
						Columns: []*metadatapb.ColumnMetadata{{Name: "order_id"}, {Name: "amount"}},
					},
				},
			}},
		},
	}
	var loaded []string
	request := analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				loaded = append(loaded, db)
				meta, ok := dbs[strings.ToLower(db)]
				if !ok {
					return nil, nil
				}
				return &analysis.Database{Name: meta.Name, Metadata: meta}, nil
			},
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"appdb", "remote"}, nil
			},
		},
	}

	// 1. Correlated outer table alias resolves inside subquery SELECT & EXISTS,
	//    while matching inner aliases shadow outer ones.
	gotCorr := Engine.Complete(context.Background(), request, "SELECT (SELECT o. FROM t2 i) FROM t1 o", 1, len("SELECT (SELECT o."))
	require.True(t, containsCandidate(gotCorr, "outer_col", analysis.CandidateColumn), "got %v", gotCorr)
	require.False(t, containsCandidate(gotCorr, "inner_col", analysis.CandidateColumn), "got %v", gotCorr)

	gotExists := Engine.Complete(context.Background(), request, "SELECT * FROM t1 o WHERE EXISTS (SELECT 1 FROM t2 i WHERE o.)", 1, len("SELECT * FROM t1 o WHERE EXISTS (SELECT 1 FROM t2 i WHERE o."))
	require.True(t, containsCandidate(gotExists, "outer_col", analysis.CandidateColumn), "got %v", gotExists)
	require.False(t, containsCandidate(gotExists, "inner_col", analysis.CandidateColumn), "got %v", gotExists)

	gotShadow := Engine.Complete(context.Background(), request, "SELECT (SELECT o. FROM t2 o) FROM t1 o", 1, len("SELECT (SELECT o."))
	require.True(t, containsCandidate(gotShadow, "inner_col", analysis.CandidateColumn), "got %v", gotShadow)
	require.False(t, containsCandidate(gotShadow, "outer_col", analysis.CandidateColumn), "got %v", gotShadow)

	// 2. Executable comments retain qualifier discovery and target lookup.
	loaded = nil
	gotExecWhere := Engine.Complete(context.Background(), request, "SELECT * FROM /*! remote.orders */ WHERE ", 1, len("SELECT * FROM /*! remote.orders */ WHERE "))
	require.Contains(t, loaded, "remote")
	require.True(t, containsCandidate(gotExecWhere, "order_id", analysis.CandidateColumn), "got %v", gotExecWhere)
	require.True(t, containsCandidate(gotExecWhere, "amount", analysis.CandidateColumn), "got %v", gotExecWhere)

	gotExecVerWhere := Engine.Complete(context.Background(), request, "SELECT * FROM /*!50000 remote.orders */ WHERE ", 1, len("SELECT * FROM /*!50000 remote.orders */ WHERE "))
	require.True(t, containsCandidate(gotExecVerWhere, "order_id", analysis.CandidateColumn), "got %v", gotExecVerWhere)

	gotExecDot := Engine.Complete(context.Background(), request, "SELECT * FROM /*! remote. */", 1, len("SELECT * FROM /*! remote."))
	require.True(t, containsCandidate(gotExecDot, "orders", analysis.CandidateTable), "got %v", gotExecDot)

	// 3. Repeated duplicate wildcard expansion in chained CTEs stays bounded.
	var sb strings.Builder
	sb.WriteString("WITH c0 AS (SELECT 1 AS col)")
	for i := 1; i <= 25; i++ {
		fmt.Fprintf(&sb, ", c%d AS (SELECT c%d.*, c%d.* FROM c%d)", i, i-1, i-1, i-1)
	}
	sb.WriteString(" SELECT c25. FROM c25")
	sql := sb.String()
	gotCTEChain := Engine.Complete(context.Background(), request, sql, 1, len(sql)-len(" FROM c25"))
	require.Len(t, gotCTEChain, 1)
	require.True(t, containsCandidate(gotCTEChain, "col", analysis.CandidateColumn), "got %v", gotCTEChain)

	// 4. Wrapper CTEs on set-operation derived tables project columns accurately.
	unionSQL := "SELECT d. FROM (WITH x AS (SELECT 1 AS n) SELECT * FROM x UNION ALL SELECT * FROM x) d"
	gotUnionDerived := Engine.Complete(context.Background(), request, unionSQL, 1, len("SELECT d."))
	require.True(t, containsCandidate(gotUnionDerived, "n", analysis.CandidateColumn), "got %v", gotUnionDerived)

	// 5. Recursive CTE columns are visible inside the recursive arm (both explicit and implicit).
	recExplicit := "WITH RECURSIVE c(n) AS (SELECT 1 UNION ALL SELECT c. FROM c) SELECT * FROM c"
	gotRecExplicit := Engine.Complete(context.Background(), request, recExplicit, 1, len("WITH RECURSIVE c(n) AS (SELECT 1 UNION ALL SELECT c."))
	require.True(t, containsCandidate(gotRecExplicit, "n", analysis.CandidateColumn), "got %v", gotRecExplicit)

	recImplicit := "WITH RECURSIVE c AS (SELECT 1 AS n UNION ALL SELECT c. FROM c) SELECT * FROM c"
	gotRecImplicit := Engine.Complete(context.Background(), request, recImplicit, 1, len("WITH RECURSIVE c AS (SELECT 1 AS n UNION ALL SELECT c."))
	require.True(t, containsCandidate(gotRecImplicit, "n", analysis.CandidateColumn), "got %v", gotRecImplicit)
}

func TestEngineComplete_InstanceLevelDatabaseCandidates(t *testing.T) {
	request := analysis.CompletionRequest{
		DefaultDatabase: "",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: db, Schemas: []*metadatapb.SchemaMetadata{{}}}, ObjectCaseSensitive: true}, nil
			},
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"appdb", "otherdb"}, nil
			},
		},
	}

	got := Engine.Complete(context.Background(), request, "SELECT * FROM ", 1, len("SELECT * FROM "))
	require.True(t, containsCandidate(got, "appdb", analysis.CandidateDatabase), "got %v", got)
	require.True(t, containsCandidate(got, "otherdb", analysis.CandidateDatabase), "got %v", got)
}

func TestEngineComplete_SkipsDatabaseEnumerationAndCaseResolution(t *testing.T) {
	var metaCalls []string
	listCalls := 0
	request := analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				metaCalls = append(metaCalls, db)
				return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{
					Name: db,
					Schemas: []*metadatapb.SchemaMetadata{{
						Tables: []*metadatapb.TableMetadata{{
							Name:    "t1",
							Columns: []*metadatapb.ColumnMetadata{{Name: "c1"}},
						}},
					}},
				}, ObjectCaseSensitive: true}, nil
			},
			ListDatabaseNames: func(context.Context) ([]string, error) {
				listCalls++
				return []string{"appdb", "otherdb"}, nil
			},
		},
	}

	for _, tc := range []struct {
		name      string
		stmt      string
		caretCol  int
		wantType  analysis.CandidateType
		wantText  string
		wantLoads []string
	}{
		{"unqualified column", "SELECT  FROM t1", len("SELECT "), analysis.CandidateColumn, "c1", []string{"appdb"}},
		{"table alias column", "SELECT a. FROM t1 a WHERE a.c1 = 1", len("SELECT a."), analysis.CandidateColumn, "c1", []string{"appdb"}},
		{"insert with modifier", "INSERT LOW_PRIORITY INTO otherdb.", len("INSERT LOW_PRIORITY INTO otherdb."), analysis.CandidateTable, "t1", []string{"appdb", "otherdb"}},
		{"analyze table comma list", "ANALYZE TABLE appdb.t1, otherdb.", len("ANALYZE TABLE appdb.t1, otherdb."), analysis.CandidateTable, "t1", []string{"appdb", "otherdb"}},
		{"drop temporary table comma list", "DROP TEMPORARY TABLE appdb.t1, otherdb.", len("DROP TEMPORARY TABLE appdb.t1, otherdb."), analysis.CandidateTable, "t1", []string{"appdb", "otherdb"}},
		{"truncate without table keyword", "TRUNCATE otherdb.", len("TRUNCATE otherdb."), analysis.CandidateTable, "t1", []string{"appdb", "otherdb"}},
		{"parenthesized update join", "UPDATE (otherdb.", len("UPDATE (otherdb."), analysis.CandidateTable, "t1", []string{"appdb", "otherdb"}},
		{"multi-table delete target", "DELETE otherdb.", len("DELETE otherdb."), analysis.CandidateTable, "t1", []string{"appdb", "otherdb"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			metaCalls = nil
			listCalls = 0
			got := Engine.Complete(context.Background(), request, tc.stmt, 1, tc.caretCol)
			require.True(t, containsCandidate(got, tc.wantText, tc.wantType), "got %v", got)
			require.Zero(t, listCalls)
			require.Equal(t, tc.wantLoads, metaCalls)
		})
	}

	// Dollar-signed database qualifier resolves without database enumeration.
	metaCalls = nil
	listCalls = 0
	dollarRequest := analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				metaCalls = append(metaCalls, db)
				if db == "sales$archive" {
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{
						Name: db,
						Schemas: []*metadatapb.SchemaMetadata{{
							Tables: []*metadatapb.TableMetadata{{
								Name:    "orders",
								Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "int"}},
							}},
						}},
					}, ObjectCaseSensitive: true}, nil
				}
				return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: db}, ObjectCaseSensitive: true}, nil
			},
			ListDatabaseNames: func(context.Context) ([]string, error) {
				listCalls++
				return []string{"appdb", "sales$archive"}, nil
			},
		},
	}
	gotDollarCol := Engine.Complete(context.Background(), dollarRequest, "SELECT sales$archive.orders. FROM sales$archive.orders", 1, len("SELECT sales$archive.orders."))
	require.True(t, containsCandidate(gotDollarCol, "id", analysis.CandidateColumn), "got %v", gotDollarCol)
	require.Zero(t, listCalls)
	require.Equal(t, []string{"appdb", "sales$archive"}, metaCalls)

	metaCalls = nil
	gotDollarTbl := Engine.Complete(context.Background(), dollarRequest, "SELECT * FROM sales$archive.", 1, len("SELECT * FROM sales$archive."))
	require.True(t, containsCandidate(gotDollarTbl, "orders", analysis.CandidateTable), "got %v", gotDollarTbl)
	require.Zero(t, listCalls)
	require.Equal(t, []string{"appdb", "sales$archive"}, metaCalls)

	// Case-folded qualifier with non-empty DefaultDatabase resolves via ListDatabaseNames.
	gotFolded := Engine.Complete(context.Background(), analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"appdb", "db_b"}, nil
			},
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				switch db {
				case "appdb":
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{Name: "appdb"}}, nil
				case "db_b":
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{
						Name: "db_b",
						Schemas: []*metadatapb.SchemaMetadata{{
							Tables: []*metadatapb.TableMetadata{{
								Name:    "orders",
								Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "int"}},
							}},
						}},
					}}, nil
				default:
					return nil, nil
				}
			},
		},
	}, "SELECT DB_B.orders. FROM DB_B.orders", 1, len("SELECT DB_B.orders."))
	require.True(t, containsCandidate(gotFolded, "id", analysis.CandidateColumn), "got %v", gotFolded)

	// Case-colliding databases: alias and unqualified default-DB carets stay isolated.
	csRequest := analysis.CompletionRequest{
		DefaultDatabase: "foo",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				switch db {
				case "foo":
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{
						Name:    "foo",
						Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: []*metadatapb.ColumnMetadata{{Name: "lower_col", Type: "int"}}}}}},
					}, ObjectCaseSensitive: true}, nil
				case "Foo":
					return &analysis.Database{Name: db, Metadata: &metadatapb.DatabaseSchemaMetadata{
						Name:    "Foo",
						Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: []*metadatapb.ColumnMetadata{{Name: "upper_col", Type: "int"}}}}}},
					}, ObjectCaseSensitive: true}, nil
				default:
					return nil, nil
				}
			},
		},
	}

	gotAliasUpper := Engine.Complete(context.Background(), csRequest, "SELECT x. FROM foo.t y JOIN Foo.t x", 1, len("SELECT x."))
	require.True(t, containsCandidate(gotAliasUpper, "upper_col", analysis.CandidateColumn), "got %v", gotAliasUpper)
	require.False(t, containsCandidate(gotAliasUpper, "lower_col", analysis.CandidateColumn), "got %v", gotAliasUpper)

	gotUnqualDefault := Engine.Complete(context.Background(), csRequest, "SELECT  FROM t JOIN Foo.other", 1, len("SELECT "))
	require.True(t, containsCandidate(gotUnqualDefault, "lower_col", analysis.CandidateColumn), "got %v", gotUnqualDefault)
	require.False(t, containsCandidate(gotUnqualDefault, "upper_col", analysis.CandidateColumn), "got %v", gotUnqualDefault)
}
