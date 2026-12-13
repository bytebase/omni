package completion

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/catalog"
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

func TestEngineComplete_ReadOnlyFiltersWriteKeywordsAndTiDBBatch(t *testing.T) {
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
	for _, kw := range []string{"INSERT", "BATCH"} {
		require.True(t, containsCandidate(all, kw, analysis.CandidateKeyword), "%s in ALL", kw)
		require.False(t, containsCandidate(ro, kw, analysis.CandidateKeyword), "%s must be dropped in ReadOnly", kw)
	}

	roRequest := analysis.CompletionRequest{ReadOnly: true, DefaultDatabase: "testdb", Catalog: analysis.Catalog{GetDatabase: loader}}
	gotShow := Engine.Complete(context.Background(), roRequest, "SHOW ", 1, len("SHOW "))
	require.True(t, containsCandidate(gotShow, "CREATE", analysis.CandidateKeyword))

	gotFor := Engine.Complete(context.Background(), roRequest, "SELECT 1 FOR ", 1, len("SELECT 1 FOR "))
	require.True(t, containsCandidate(gotFor, "UPDATE", analysis.CandidateKeyword))

	gotCre := Engine.Complete(context.Background(), roRequest, "CRE", 1, len("CRE"))
	require.False(t, containsCandidate(gotCre, "CREATE", analysis.CandidateKeyword))

	gotIns := Engine.Complete(context.Background(), roRequest, "SELECT 1; INS", 1, len("SELECT 1; INS"))
	require.False(t, containsCandidate(gotIns, "INSERT", analysis.CandidateKeyword))

	gotShowCre := Engine.Complete(context.Background(), roRequest, "SHOW CRE", 1, len("SHOW CRE"))
	require.True(t, containsCandidate(gotShowCre, "CREATE", analysis.CandidateKeyword))
}

func TestQuoteIdentifierIfNeeded(t *testing.T) {
	cases := []struct {
		name            string
		caretInBacktick bool
		want            string
	}{
		{"users", false, "users"},
		{"t1", false, "t1"},
		{"comment", false, "comment"},
		{"order", false, "`order`"},
		{"select", false, "`select`"},
		{"Order", false, "`Order`"},
		{"foo-bar", false, "`foo-bar`"},
		{"1col", false, "`1col`"},
		{"a`b", false, "`a``b`"},
		{"a`b", true, "a``b"},
		{"order", true, "order"},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, QuoteIdentifierIfNeeded(tc.name, tc.caretInBacktick),
			"QuoteIdentifierIfNeeded(%q, %v)", tc.name, tc.caretInBacktick)
	}
}

func TestEngineComplete_QualifiedTableAcrossDatabases(t *testing.T) {
	appMeta := &metadatapb.DatabaseSchemaMetadata{
		Name: "appdb",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{Name: "t1", Columns: []*metadatapb.ColumnMetadata{{Name: "c1"}}}},
		}},
	}
	otherMeta := &metadatapb.DatabaseSchemaMetadata{
		Name: "otherdb",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{Name: "t2", Columns: []*metadatapb.ColumnMetadata{{Name: "c2"}}}},
		}},
	}
	request := analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				if db == "otherdb" {
					return &analysis.Database{Name: db, Metadata: otherMeta, ObjectCaseSensitive: true}, nil
				}
				return &analysis.Database{Name: db, Metadata: appMeta, ObjectCaseSensitive: true}, nil
			},
		},
	}

	got := Engine.Complete(context.Background(), request, "SELECT * FROM otherdb.", 1, len("SELECT * FROM otherdb."))
	require.True(t, containsCandidate(got, "t2", analysis.CandidateTable), "got %v", got)
	require.False(t, containsCandidate(got, "t1", analysis.CandidateTable), "got %v", got)

	gotFuncParen := Engine.Complete(context.Background(), request, "SELECT CO(c1) FROM t1", 1, len("SELECT CO"))
	require.True(t, containsCandidate(gotFuncParen, "COUNT", analysis.CandidateFunction), "got %v", gotFuncParen)
	require.False(t, containsCandidate(gotFuncParen, "COUNT()", analysis.CandidateFunction), "got %v", gotFuncParen)

	gotFuncQuote := postProcessSessionCandidates("SELECT ", len("SELECT "), false, []analysis.Candidate{
		{Type: analysis.CandidateFunction, Text: "LEFT"},
		{Type: analysis.CandidateFunction, Text: "my-func"},
		{Type: analysis.CandidateFunction, Text: "f()"},
	}, func(string, int) bool { return true })
	require.True(t, containsCandidate(gotFuncQuote, "LEFT()", analysis.CandidateFunction), "got %v", gotFuncQuote)
	require.False(t, containsCandidate(gotFuncQuote, "`LEFT`()", analysis.CandidateFunction), "got %v", gotFuncQuote)
	require.True(t, containsCandidate(gotFuncQuote, "`my-func`()", analysis.CandidateFunction), "got %v", gotFuncQuote)
	require.True(t, containsCandidate(gotFuncQuote, "`f()`()", analysis.CandidateFunction), "got %v", gotFuncQuote)

	gotRoutineQuote := postProcessSessionCandidates("DROP FUNCTION ", len("DROP FUNCTION "), false, []analysis.Candidate{
		{Type: analysis.CandidateFunction, Text: "my-func"},
		{Type: analysis.CandidateFunction, Text: "f()"},
	}, func(string, int) bool { return false })
	require.True(t, containsCandidate(gotRoutineQuote, "`my-func`", analysis.CandidateFunction), "got %v", gotRoutineQuote)
	require.True(t, containsCandidate(gotRoutineQuote, "`f()`", analysis.CandidateFunction), "got %v", gotRoutineQuote)
	require.False(t, containsCandidate(gotRoutineQuote, "`my-func`()", analysis.CandidateFunction), "got %v", gotRoutineQuote)
	require.False(t, containsCandidate(gotRoutineQuote, "f()", analysis.CandidateFunction), "got %v", gotRoutineQuote)
}

func TestCaretInsideBacktickIdentifier(t *testing.T) {
	cases := []struct {
		statement string
		pos       int
		want      bool
	}{
		{"SELECT * FROM ", 14, false},
		{"SELECT * FROM `o", 16, true},
		{"SELECT `a`, ", 12, false},
		{"`", 1, true},
		{"ab", 99, false},
		{"SELECT '`' FROM ", 16, false},
		{"SELECT /* `x` */ FROM ", 22, false},
		{"SELECT 1 -- `\nFROM ", 19, false},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, CaretInsideBacktickIdentifier(tc.statement, tc.pos),
			"CaretInsideBacktickIdentifier(%q, %d)", tc.statement, tc.pos)
	}
}

func TestStatementReferencesDatabase(t *testing.T) {
	cases := []struct {
		statement string
		db        string
		want      bool
	}{
		{"SELECT * FROM otherdb.t", "otherdb", true},
		{"SELECT * FROM `otherdb`.t", "otherdb", true},
		{"SELECT OTHERDB.t FROM x", "otherdb", true},
		{"SELECT 'otherdb.' FROM t", "otherdb", false},
		{"SELECT /* otherdb. */ * FROM t", "otherdb", false},
		{"SELECT 1 -- otherdb.\n FROM t", "otherdb", false},
		{"SELECT nototherdb.t FROM x", "otherdb", false},
		{"SELECT a FROM t", "otherdb", false},
		{"SELECT * FROM otherdb . t2", "otherdb", true},
		{"SELECT * FROM `otherdb` . t2", "otherdb", true},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, StatementReferencesDatabase(tc.statement, tc.db),
			"StatementReferencesDatabase(%q, %q)", tc.statement, tc.db)
	}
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

	callCat := catalog.New()
	_, _ = callCat.LoadMetadataInto(context.Background(), remoteMeta, "remote")
	if db := callCat.GetDatabase("remote"); db != nil {
		db.Procedures["sync_orders"] = &catalog.Routine{Name: "sync_orders"}
	}
	gotCall := Complete("CALL remote.", len("CALL remote."), callCat)
	require.True(t, containsCandidate(gotCall, "sync_orders", analysis.CandidateProcedure), "got %v", gotCall)
	require.False(t, containsCandidate(gotCall, "orders", analysis.CandidateTable), "got %v", gotCall)
	require.False(t, containsCandidate(gotCall, "order_view", analysis.CandidateView), "got %v", gotCall)

	gotDropView := Engine.Complete(context.Background(), request, "DROP VIEW remote.", 1, len("DROP VIEW remote."))
	require.True(t, containsCandidate(gotDropView, "order_view", analysis.CandidateView), "got %v", gotDropView)
	require.False(t, containsCandidate(gotDropView, "orders", analysis.CandidateTable), "got %v", gotDropView)

	gotCTE := Engine.Complete(context.Background(), request, "WITH c AS (SELECT * FROM remote.orders) SELECT c. FROM c", 1, len("WITH c AS (SELECT * FROM remote.orders) SELECT c."))
	require.True(t, containsCandidate(gotCTE, "order_id", analysis.CandidateColumn), "got %v", gotCTE)
	require.True(t, containsCandidate(gotCTE, "amount", analysis.CandidateColumn), "got %v", gotCTE)
	require.False(t, containsCandidate(gotCTE, "local_col", analysis.CandidateColumn), "got %v", gotCTE)

	gotBacktick := Engine.Complete(context.Background(), request, "SELECT * FROM `or", 1, len("SELECT * FROM `or"))
	require.True(t, containsCandidate(gotBacktick, "orders", analysis.CandidateTable), "got %v", gotBacktick)

	gotUnicode := Engine.Complete(context.Background(), request, "SELECT * FROM café", 1, len("SELECT * FROM café"))
	require.True(t, containsCandidate(gotUnicode, "café_tbl", analysis.CandidateTable), "got %v", gotUnicode)

	gotDollar := Engine.Complete(context.Background(), request, "SELECT * FROM sales$a", 1, len("SELECT * FROM sales$a"))
	require.True(t, containsCandidate(gotDollar, "sales$archive", analysis.CandidateTable), "got %v", gotDollar)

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

	gotCommentDot := Engine.Complete(context.Background(), request, "SELECT * FROM remote /* note */ .", 1, len("SELECT * FROM remote /* note */ ."))
	require.True(t, containsCandidate(gotCommentDot, "orders", analysis.CandidateTable), "got %v", gotCommentDot)
	require.False(t, containsCandidate(gotCommentDot, "café_tbl", analysis.CandidateTable), "got %v", gotCommentDot)

	gotUsingComma := Engine.Complete(context.Background(), request, "SELECT * FROM t JOIN u USING (id), remote.", 1, len("SELECT * FROM t JOIN u USING (id), remote."))
	require.True(t, containsCandidate(gotUsingComma, "orders", analysis.CandidateTable), "got %v", gotUsingComma)

	gotOnComma := Engine.Complete(context.Background(), request, "SELECT * FROM t JOIN u ON t.id=u.id, remote.", 1, len("SELECT * FROM t JOIN u ON t.id=u.id, remote."))
	require.True(t, containsCandidate(gotOnComma, "orders", analysis.CandidateTable), "got %v", gotOnComma)

	noDefRequest := request
	noDefRequest.DefaultDatabase = ""
	gotNoDef := Engine.Complete(context.Background(), noDefRequest, "SELECT * FROM  JOIN remote.orders", 1, len("SELECT * FROM "))
	require.False(t, containsCandidate(gotNoDef, "orders", analysis.CandidateTable), "got %v", gotNoDef)

	gotMissing := Engine.Complete(context.Background(), request, "SELECT * FROM  JOIN missing.t", 1, len("SELECT * FROM "))
	require.True(t, containsCandidate(gotMissing, "remote", analysis.CandidateDatabase), "got %v", gotMissing)
	require.False(t, containsCandidate(gotMissing, "missing", analysis.CandidateDatabase), "got %v", gotMissing)

	gotDropLeft := postProcessSessionCandidates("DROP FUNCTION LEF", len("DROP FUNCTION LEF"), false, []analysis.Candidate{
		{Type: analysis.CandidateFunction, Text: "LEFT"},
	}, func(string, int) bool { return false })
	require.True(t, containsCandidate(gotDropLeft, "`LEFT`", analysis.CandidateFunction), "got %v", gotDropLeft)
	require.False(t, containsCandidate(gotDropLeft, "LEFT", analysis.CandidateFunction), "got %v", gotDropLeft)

	roRequest := request
	roRequest.ReadOnly = true
	gotNestedRO := Engine.Complete(context.Background(), roRequest, "WITH c AS (WITH d AS (SELECT 1) SELECT * FROM d) ", 1, len("WITH c AS (WITH d AS (SELECT 1) SELECT * FROM d) "))
	require.True(t, containsCandidate(gotNestedRO, "SELECT", analysis.CandidateKeyword), "got %v", gotNestedRO)
	require.False(t, containsCandidate(gotNestedRO, "UPDATE", analysis.CandidateKeyword), "got %v", gotNestedRO)
	require.False(t, containsCandidate(gotNestedRO, "DELETE", analysis.CandidateKeyword), "got %v", gotNestedRO)

	gotCommentParen := postProcessSessionCandidates("SELECT my /* note */ ()", len("SELECT my"), false, []analysis.Candidate{
		{Type: analysis.CandidateFunction, Text: "my-func"},
	}, func(string, int) bool { return true })
	require.True(t, containsCandidate(gotCommentParen, "`my-func`", analysis.CandidateFunction), "got %v", gotCommentParen)
	require.False(t, containsCandidate(gotCommentParen, "`my-func`()", analysis.CandidateFunction), "got %v", gotCommentParen)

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

func TestEngineComplete_UnparseableColumnInstanceDBsQualifiersAndCrossDB(t *testing.T) {
	// Unparseable column type falls back to stand-in so all columns still surface.
	standInRequest := analysis.CompletionRequest{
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
	gotStandIn := Engine.Complete(context.Background(), standInRequest, "SELECT  FROM t", 1, len("SELECT "))
	require.True(t, containsCandidate(gotStandIn, "good", analysis.CandidateColumn), "got %v", gotStandIn)
	require.True(t, containsCandidate(gotStandIn, "weird", analysis.CandidateColumn), "got %v", gotStandIn)

	// Instance-level completion without DefaultDatabase surfaces database names.
	instRequest := analysis.CompletionRequest{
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
	gotInst := Engine.Complete(context.Background(), instRequest, "SELECT * FROM ", 1, len("SELECT * FROM "))
	require.True(t, containsCandidate(gotInst, "appdb", analysis.CandidateDatabase), "got %v", gotInst)
	require.True(t, containsCandidate(gotInst, "otherdb", analysis.CandidateDatabase), "got %v", gotInst)

	// Statement isolation, views, core FROM/JOIN/column contexts, qualifier scoping,
	// function parens, and backtick inside string literal.
	request := analysis.CompletionRequest{
		DefaultDatabase: "db",
		Catalog: analysis.Catalog{
			GetDatabase: sessionMetaLoader(&metadatapb.DatabaseSchemaMetadata{
				Name: "db",
				Schemas: []*metadatapb.SchemaMetadata{{
					Tables: []*metadatapb.TableMetadata{
						{Name: "t1", Columns: []*metadatapb.ColumnMetadata{{Name: "a1"}, {Name: "a2"}}},
						{Name: "t2", Columns: []*metadatapb.ColumnMetadata{{Name: "b1"}, {Name: "b2"}}},
						{Name: "order", Columns: []*metadatapb.ColumnMetadata{{Name: "id"}}},
					},
					Views: []*metadatapb.ViewMetadata{{Name: "v1", Definition: "SELECT a1 FROM t1"}},
				}},
			}, true),
		},
	}

	gotIso := Engine.Complete(context.Background(), request, "SELECT * FROM t1; SELECT  FROM t2", 1, len("SELECT * FROM t1; SELECT "))
	require.True(t, containsCandidate(gotIso, "b1", analysis.CandidateColumn), "got %v", gotIso)
	require.True(t, containsCandidate(gotIso, "b2", analysis.CandidateColumn), "got %v", gotIso)
	require.False(t, containsCandidate(gotIso, "a1", analysis.CandidateColumn), "got %v", gotIso)
	require.False(t, containsCandidate(gotIso, "a2", analysis.CandidateColumn), "got %v", gotIso)

	// Table/view contexts: FROM, JOIN, comma-join.
	for _, stmt := range []string{"SELECT * FROM ", "SELECT * FROM t1 JOIN ", "SELECT * FROM t1, "} {
		got := Engine.Complete(context.Background(), request, stmt, 1, len(stmt))
		require.True(t, containsCandidate(got, "t1", analysis.CandidateTable), "%q: got %v", stmt, got)
		require.True(t, containsCandidate(got, "t2", analysis.CandidateTable), "%q: got %v", stmt, got)
		require.True(t, containsCandidate(got, "v1", analysis.CandidateView), "%q: got %v", stmt, got)
	}

	// Column contexts: projection, table-qualified, WHERE, JOIN ON.
	for _, tc := range []struct {
		stmt string
		pos  int
		want []string
	}{
		{"SELECT  FROM t1", len("SELECT "), []string{"a1", "a2"}},
		{"SELECT t1. FROM t1", len("SELECT t1."), []string{"a1", "a2"}},
		{"SELECT * FROM t1 WHERE ", len("SELECT * FROM t1 WHERE "), []string{"a1", "a2"}},
		{"SELECT  FROM t1 JOIN t2 ON t1.a1 = t2.b1", len("SELECT "), []string{"a1", "a2", "b1", "b2"}},
	} {
		got := Engine.Complete(context.Background(), request, tc.stmt, 1, tc.pos)
		for _, col := range tc.want {
			require.True(t, containsCandidate(got, col, analysis.CandidateColumn), "%q missing %s: got %v", tc.stmt, col, got)
		}
	}

	// Qualified column scoping in JOIN.
	for _, tc := range []struct{ stmt, at, want, notWant string }{
		{"SELECT a. FROM t1 AS a JOIN t2 AS b", "SELECT a.", "a1", "b1"},
		{"SELECT b. FROM t1 AS a JOIN t2 AS b", "SELECT b.", "b1", "a1"},
		{"SELECT t1. FROM t1 JOIN t2", "SELECT t1.", "a1", "b1"},
	} {
		got := Engine.Complete(context.Background(), request, tc.stmt, 1, len(tc.at))
		require.True(t, containsCandidate(got, tc.want, analysis.CandidateColumn), "%q: got %v", tc.stmt, got)
		require.False(t, containsCandidate(got, tc.notWant, analysis.CandidateColumn), "%q: got %v", tc.stmt, got)
	}

	// Unknown qualifier offers no columns.
	for _, tc := range []struct{ stmt, at string }{
		{"SELECT x. FROM t1 AS a JOIN t2 AS b", "SELECT x."},
		{"SELECT t3. FROM t1 JOIN t2", "SELECT t3."},
	} {
		got := Engine.Complete(context.Background(), request, tc.stmt, 1, len(tc.at))
		require.False(t, containsCandidate(got, "a1", analysis.CandidateColumn), "%q: got %v", tc.stmt, got)
		require.False(t, containsCandidate(got, "b1", analysis.CandidateColumn), "%q: got %v", tc.stmt, got)
	}

	// Function parens and backtick inside string literal.
	gotFunc := Engine.Complete(context.Background(), request, "SELECT  FROM t1", 1, len("SELECT "))
	require.True(t, containsCandidate(gotFunc, "COUNT()", analysis.CandidateFunction), "got %v", gotFunc)
	require.False(t, containsCandidate(gotFunc, "COUNT", analysis.CandidateFunction), "got %v", gotFunc)

	gotBacktickStr := Engine.Complete(context.Background(), request, "SELECT '`' FROM ", 1, len("SELECT '`' FROM "))
	require.True(t, containsCandidate(gotBacktickStr, "`order`", analysis.CandidateTable), "got %v", gotBacktickStr)

	// Cross-DB qualified column resolution without enumerating databases.
	appMeta := &metadatapb.DatabaseSchemaMetadata{
		Name:    "appdb",
		Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{{Name: "t1", Columns: []*metadatapb.ColumnMetadata{{Name: "c1"}}}}}},
	}
	otherMeta := &metadatapb.DatabaseSchemaMetadata{
		Name:    "otherdb",
		Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{{Name: "t2", Columns: []*metadatapb.ColumnMetadata{{Name: "c2"}, {Name: "c3"}}}}}},
	}
	listCalls := 0
	crossRequest := analysis.CompletionRequest{
		DefaultDatabase: "appdb",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, db string) (*analysis.Database, error) {
				if db == "otherdb" {
					return &analysis.Database{Name: db, Metadata: otherMeta, ObjectCaseSensitive: true}, nil
				}
				return &analysis.Database{Name: db, Metadata: appMeta, ObjectCaseSensitive: true}, nil
			},
			ListDatabaseNames: func(context.Context) ([]string, error) {
				listCalls++
				return []string{"appdb", "otherdb"}, nil
			},
		},
	}
	gotCross := Engine.Complete(context.Background(), crossRequest, "SELECT otherdb.t2. FROM otherdb.t2", 1, len("SELECT otherdb.t2."))
	require.True(t, containsCandidate(gotCross, "c2", analysis.CandidateColumn), "got %v", gotCross)
	require.True(t, containsCandidate(gotCross, "c3", analysis.CandidateColumn), "got %v", gotCross)
	require.Zero(t, listCalls)

	gotDBList := Engine.Complete(context.Background(), crossRequest, "SELECT * FROM ", 1, len("SELECT * FROM "))
	require.True(t, containsCandidate(gotDBList, "otherdb", analysis.CandidateDatabase), "got %v", gotDBList)
	require.Equal(t, 1, listCalls)
}
