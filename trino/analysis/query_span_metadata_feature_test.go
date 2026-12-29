package analysis

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

// These tests exercise the omni-backed query-span extractor end-to-end through
// the public extractor API (newResolver + getQuerySpan). They replace
// the legacy feature tests that poked at ANTLR-listener internals
// (newTrinoQuerySpanListener, extractor.sourceColumns, addPredicateColumn,
// extractor.tableSourcesFrom, …) which no longer exist after the cutover. The
// behaviour under test — CTE table resolution, predicate-column extraction,
// UNNEST/LATERAL handling, and Trino's 3-part naming — is preserved.

// withoutMetadata builds an extractor with no metadata getter, so source tables
// stay at the table level (Column empty); useful for asserting which physical
// tables a query reads.
func tablesFromSpan(t *testing.T, sql, defaultDatabase string) analysis.ColumnSet {
	t.Helper()
	extractor := newResolver(defaultDatabase, "public", resolveOptions{})
	span, err := extractor.checkedSpan(t, sql)
	require.NoError(t, err)
	return span.SourceColumns
}

func TestQuerySpan_PredicateExtraction(t *testing.T) {
	// A WHERE predicate's columns are reported as predicate columns once they
	// resolve against the (metadata-expanded) source columns.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "users",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "name", Type: "varchar"},
						},
					},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	extractor := newResolver("catalog1", "public", gCtx)
	span, err := extractor.checkedSpan(t, "SELECT id, name FROM users WHERE id > 10 AND name LIKE 'A%'")
	require.NoError(t, err)

	var foundID, foundName bool
	for col := range span.PredicateColumns {
		switch col.Column {
		case "id":
			foundID = true
		case "name":
			foundName = true
		default:
		}
	}
	assert.True(t, foundID, "expected 'id' predicate column")
	assert.True(t, foundName, "expected 'name' predicate column")
}

func TestQuerySpan_CTEHandling(t *testing.T) {
	// A CTE name is not reported as a source table; the physical table the CTE
	// reads from is.
	sources := tablesFromSpan(t, "WITH temp_cte AS (SELECT id FROM users) SELECT id FROM temp_cte", "catalog1")

	assert.Equal(t, 1, len(sources), "expected exactly one physical source table")
	_, hasUsers := sources[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users"}]
	assert.True(t, hasUsers, "expected physical table catalog1.public.users; got %v", sources)
	_, hasCTE := sources[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "temp_cte"}]
	assert.False(t, hasCTE, "CTE name temp_cte must not appear as a source table")
}

func TestQuerySpan_UnnestAndLateral(t *testing.T) {
	// UNNEST over a column of a base table still reports the base table.
	unnest := tablesFromSpan(t, "SELECT id, t.name FROM users CROSS JOIN UNNEST(names) AS t(name)", "catalog1")
	_, hasUsers := unnest[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users"}]
	assert.True(t, hasUsers, "UNNEST query should still report base table users; got %v", unnest)

	// A LATERAL derived table that selects only computed expressions reports the
	// outer base table.
	lateral := tablesFromSpan(t, "SELECT u.id, t.x FROM users u, LATERAL (SELECT id + 1 AS x) t", "catalog1")
	_, hasUsersLateral := lateral[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users"}]
	assert.True(t, hasUsersLateral, "LATERAL query should report base table users; got %v", lateral)
}

func TestQuerySpan_SelectStarColumnOrder(t *testing.T) {
	// SELECT * must report result columns in the table's metadata column order,
	// not Go map order. The masker applies per-result maskers positionally
	// against the executed result's column order (query_result_masker.go), so a
	// nondeterministic order here could apply a column's masker to a different
	// column and leak sensitive data.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "accounts",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "secret", Type: "varchar"},
							{Name: "name", Type: "varchar"},
							{Name: "balance", Type: "double"},
						},
					},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	want := []string{"id", "secret", "name", "balance"}

	// Repeat to catch nondeterministic map iteration: a single pass can pass by
	// luck, so assert a stable order across many runs.
	for i := 0; i < 50; i++ {
		extractor := newResolver("catalog1", "public", gCtx)
		span, err := extractor.checkedSpan(t, "SELECT * FROM accounts")
		require.NoError(t, err)
		var got []string
		for _, r := range span.Results {
			got = append(got, r.Name)
		}
		assert.Equal(t, want, got, "SELECT * results must be in metadata column order (iteration %d)", i)
	}
}

func TestQuerySpan_AliasedColumnSourceColumns(t *testing.T) {
	// An aliased, alias-qualified select item (u.email over "users u") must
	// resolve back to the physical column users.email. Otherwise the per-result
	// SourceColumns are empty, the masker treats the column as a constant
	// expression, and a sensitive aliased column is returned unmasked.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "users",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "email", Type: "varchar"},
						},
					},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	extractor := newResolver("catalog1", "public", gCtx)
	span, err := extractor.checkedSpan(t, "SELECT u.email FROM users u")
	require.NoError(t, err)

	require.Len(t, span.Results, 1)
	res := span.Results[0]
	assert.Equal(t, "email", res.Name)
	_, ok := res.SourceColumns[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users", Column: "email"}]
	assert.True(t, ok, "aliased column u.email must resolve to physical users.email; got %v", res.SourceColumns)
}

func TestQuerySpan_SystemSchemaNoNotFoundError(t *testing.T) {
	// A system / information_schema query must NOT surface a
	// ResourceNotFoundError. sql_service turns a span's NotFoundError into a hard
	// "failed to mask data" rejection of an otherwise-successful result, so
	// resolving Trino's pseudo-catalogs (which are not Bytebase-tracked
	// databases) as metadata would fail valid SQL-info queries after execution.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name:    "mydb",
		Schemas: []*metadatapb.SchemaMetadata{{Name: "public"}},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	extractor := newResolver("mydb", "public", gCtx)

	for _, stmt := range []string{
		"SELECT * FROM system.runtime.nodes",
		"SELECT table_name FROM information_schema.tables",
	} {
		span, err := extractor.checkedSpan(t, stmt)
		require.NoError(t, err, "stmt: %s", stmt)
		assert.Equal(t, analysis.SelectInfoSchema, span.Type, "stmt %q should classify as SelectInfoSchema", stmt)
		assert.Nil(t, span.NotFoundError, "system query %q must not set NotFoundError", stmt)
	}
}

func TestQuerySpan_SystemSubstringDoesNotBypassMasking(t *testing.T) {
	// A real, maskable table must still be column-expanded and typed Select
	// even when the statement text contains "system." in a string literal.
	// System detection is per resolved table, so the literal must not suppress
	// lineage for users.email.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "users",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "email", Type: "varchar"},
						},
					},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	extractor := newResolver("catalog1", "public", gCtx)
	span, err := extractor.checkedSpan(t, "SELECT email FROM users WHERE 'system.' = 'system.'")
	require.NoError(t, err)

	require.Equal(t, analysis.Select, span.Type)
	require.Len(t, span.Results, 1)
	_, ok := span.Results[0].SourceColumns[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users", Column: "email"}]
	assert.True(t, ok, "users.email must stay masked despite the 'system.' literal; got %v", span.Results[0].SourceColumns)
}

func TestQuerySpan_SystemTypeFollowsTheTables(t *testing.T) {
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name:    "hive_catalog",
		Schemas: []*metadatapb.SchemaMetadata{{Name: "public", Tables: []*metadatapb.TableMetadata{{Name: "users", Columns: []*metadatapb.ColumnMetadata{{Name: "email"}}}}}},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	extractor := newResolver("hive_catalog", "public", resolveOptions{GetDatabaseMetadata: getter, ListDatabases: lister})
	for _, tc := range []struct {
		statement string
		want      analysis.QueryType
	}{
		{"SELECT * FROM system.runtime.nodes", analysis.SelectInfoSchema},
		{"SELECT * FROM information_schema.tables", analysis.SelectInfoSchema},
		{"EXPLAIN SELECT * FROM system.runtime.nodes", analysis.SelectInfoSchema},
		{"SELECT email FROM hive_catalog.public.users", analysis.Select},
		{"SELECT 'system.'", analysis.Select},
		{"SELECT u.email FROM users u JOIN system.runtime.nodes n ON true", analysis.Select},
		{"EXPLAIN SELECT email FROM users WHERE 'metadata.' <> ''", analysis.Explain},
	} {
		span, err := extractor.checkedSpan(t, tc.statement)
		require.NoError(t, err, tc.statement)
		assert.Equal(t, tc.want, span.Type, tc.statement)
	}
}

func TestQuerySpan_SelfJoinStarColumnCount(t *testing.T) {
	// SELECT * over a self-join returns one set of columns per table instance
	// (2N for a 2-way self-join). The positional masker needs a span result per
	// output column, so the expansion must NOT collapse the duplicate physical
	// columns or the trailing instance's columns would get no masker.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "users",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "email", Type: "varchar"},
						},
					},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	extractor := newResolver("catalog1", "public", gCtx)
	span, err := extractor.checkedSpan(t, "SELECT * FROM users u1 JOIN users u2 ON u1.id = u2.id")
	require.NoError(t, err)

	require.Len(t, span.Results, 4, "self-join SELECT * must yield 2N=4 result columns")
	var ids, emails int
	for _, r := range span.Results {
		switch r.Name {
		case "id":
			ids++
		case "email":
			emails++
		default:
		}
	}
	assert.Equal(t, 2, ids, "expected two 'id' result columns (one per instance)")
	assert.Equal(t, 2, emails, "expected two 'email' result columns (one per instance)")
}

func TestQuerySpan_ShadowedAliasStillMasked(t *testing.T) {
	// An alias reused across scopes ("u" for users outside, for orders inside an
	// EXISTS subquery) must not drop lineage for the outer u.email. Additive
	// alias resolution keeps users.email so the sensitive column stays masked.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "users",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "email", Type: "varchar"},
						},
					},
					{
						Name: "orders",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
						},
					},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	extractor := newResolver("catalog1", "public", gCtx)
	span, err := extractor.checkedSpan(t, "SELECT u.email FROM users u WHERE EXISTS (SELECT 1 FROM orders u)")
	require.NoError(t, err)

	require.Equal(t, analysis.Select, span.Type)
	require.Len(t, span.Results, 1)
	_, ok := span.Results[0].SourceColumns[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users", Column: "email"}]
	assert.True(t, ok, "u.email must resolve to users.email despite the shadowing inner alias; got %v", span.Results[0].SourceColumns)
}

func TestQuerySpan_QualifiedStarSourceColumns(t *testing.T) {
	// A qualified star (u.*) must expand to the aliased relation's columns, each
	// carrying its physical source column so they stay maskable. omni names the
	// result "u.*"; only u's table (users) is expanded, not the joined orders.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "users",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "email", Type: "varchar"},
						},
					},
					{
						Name: "orders",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "amount", Type: "double"},
						},
					},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	// Genuine qualified stars in several written forms must all expand to users'
	// columns (id, email), each mapped to its physical source column, and never
	// the joined orders. Covers alias (u.*), bare table (users.*) and
	// schema-qualified (public.users.*) qualifiers.
	for _, stmt := range []string{
		"SELECT u.* FROM users u JOIN orders o ON u.id = o.id",
		"SELECT users.* FROM users JOIN orders o ON users.id = o.id",
		"SELECT public.users.* FROM users JOIN orders o ON users.id = o.id",
	} {
		extractor := newResolver("catalog1", "public", gCtx)
		span, err := extractor.checkedSpan(t, stmt)
		require.NoError(t, err, "stmt: %s", stmt)

		require.Lenf(t, span.Results, 2, "qualified star must yield exactly 2 result columns; stmt: %s", stmt)
		assert.Equalf(t, "id", span.Results[0].Name, "stmt: %s", stmt)
		assert.Equalf(t, "email", span.Results[1].Name, "stmt: %s", stmt)
		_, ok := span.Results[0].SourceColumns[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users", Column: "id"}]
		assert.Truef(t, ok, "result id must map to users.id; stmt: %s got %v", stmt, span.Results[0].SourceColumns)
		_, ok = span.Results[1].SourceColumns[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users", Column: "email"}]
		assert.Truef(t, ok, "result email must map to users.email; stmt: %s got %v", stmt, span.Results[1].SourceColumns)
		for _, r := range span.Results {
			for sc := range r.SourceColumns {
				assert.NotEqualf(t, "orders", sc.Table, "qualified star must not include orders columns; stmt: %s got %v", stmt, r.SourceColumns)
			}
		}
	}
}

func TestQuerySpan_QualifiedStarDistinguishesSameNamedTables(t *testing.T) {
	// Two tables named "users" in different schemas. A qualified star s1.users.*
	// must expand to ONLY s1.users' columns, not s2.users' — matching on the full
	// (database, schema, table), not just the table name. Otherwise the positional
	// masker could apply s2's policies to s1's columns and leak.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "s1",
				Tables: []*metadatapb.TableMetadata{
					{Name: "users", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "integer"}, {Name: "secret", Type: "varchar"}}},
				},
			},
			{
				Name: "s2",
				Tables: []*metadatapb.TableMetadata{
					{Name: "users", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "integer"}, {Name: "name", Type: "varchar"}}},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	extractor := newResolver("catalog1", "s1", gCtx)
	span, err := extractor.checkedSpan(t, "SELECT s1.users.* FROM s1.users JOIN s2.users ON s1.users.id = s2.users.id")
	require.NoError(t, err)

	require.Len(t, span.Results, 2, "s1.users.* must expand to exactly s1.users' two columns")
	_, hasSecret := span.Results[1].SourceColumns[analysis.ColumnResource{Database: "catalog1", Schema: "s1", Table: "users", Column: "secret"}]
	assert.True(t, hasSecret, "expected s1.users.secret; got %v", span.Results[1].SourceColumns)
	// No column may resolve to schema s2.
	for _, r := range span.Results {
		for sc := range r.SourceColumns {
			assert.NotEqual(t, "s2", sc.Schema, "s1.users.* must not include s2.users columns; got %v", r.SourceColumns)
		}
	}
}

func TestQuerySpan_AliasEndingInStarIsNotExpanded(t *testing.T) {
	// A column aliased to a quoted identifier that ends in ".*" (SELECT email AS
	// "u.*") must NOT be treated as a qualified star. It is one output column
	// (email); star-expanding it would emit several results and misalign the
	// positional masker, leaking the value. Detection keys on the source-ref
	// shape, so this resolves to a single email result.
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "users",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "email", Type: "varchar"},
						},
					},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{metadata})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}
	extractor := newResolver("catalog1", "public", gCtx)
	span, err := extractor.checkedSpan(t, `SELECT email AS "u.*" FROM users u`)
	require.NoError(t, err)

	require.Len(t, span.Results, 1, `SELECT email AS "u.*" is one column, not a star expansion`)
	_, ok := span.Results[0].SourceColumns[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users", Column: "email"}]
	assert.True(t, ok, "the aliased column must still resolve to users.email; got %v", span.Results[0].SourceColumns)
}

func TestQuerySpan_ThreePartNaming(t *testing.T) {
	// Trino's catalog.schema.table maps onto Database/Schema/Table, and the
	// default database/schema are NOT applied when the reference is fully
	// qualified.
	sources := tablesFromSpan(t,
		"SELECT a.id, b.id FROM catalog1.public.users a JOIN catalog2.public.orders b ON a.id = b.user_id",
		"catalog3")

	_, hasUsers := sources[analysis.ColumnResource{Database: "catalog1", Schema: "public", Table: "users"}]
	_, hasOrders := sources[analysis.ColumnResource{Database: "catalog2", Schema: "public", Table: "orders"}]
	assert.True(t, hasUsers, "expected catalog1.public.users; got %v", sources)
	assert.True(t, hasOrders, "expected catalog2.public.orders; got %v", sources)
}

func TestQuerySpan_WithFunctionStmt(t *testing.T) {
	cat1 := &metadatapb.DatabaseSchemaMetadata{
		Name:    "cat1",
		Schemas: []*metadatapb.SchemaMetadata{{Name: "public"}},
	}
	cat2 := &metadatapb.DatabaseSchemaMetadata{
		Name: "cat2",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "users",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "bigint"},
							{Name: "email", Type: "varchar"},
						},
					},
				},
			},
		},
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{cat1, cat2})
	gCtx := resolveOptions{
		GetDatabaseMetadata: getter,
		ListDatabases:       lister,
	}

	t.Run("direct select", func(t *testing.T) {
		sql := "WITH FUNCTION f(x bigint) RETURNS bigint RETURN x + 1 SELECT f(id) AS fid, email FROM cat2.public.users"
		span, err := newResolver("cat1", "public", gCtx).checkedSpan(t, sql)
		require.NoError(t, err)
		assert.Equal(t, analysis.Select, span.Type)
		require.Len(t, span.Results, 2)
		assert.True(t, span.Results[0].SourceColumns[analysis.ColumnResource{Database: "cat2", Schema: "public", Table: "users", Column: "id"}])
		assert.True(t, span.Results[1].SourceColumns[analysis.ColumnResource{Database: "cat2", Schema: "public", Table: "users", Column: "email"}])
	})

	t.Run("with CTE", func(t *testing.T) {
		sql := "WITH FUNCTION f(x bigint) RETURNS bigint RETURN x + 1 WITH c AS (SELECT id, email FROM cat2.public.users) SELECT f(id) AS fid, email FROM c"
		span, err := newResolver("cat1", "public", gCtx).checkedSpan(t, sql)
		require.NoError(t, err)
		assert.Equal(t, analysis.Select, span.Type)
		require.Len(t, span.Results, 2)
		assert.True(t, span.Results[0].SourceColumns[analysis.ColumnResource{Database: "cat2", Schema: "public", Table: "users", Column: "id"}])
		assert.True(t, span.Results[1].SourceColumns[analysis.ColumnResource{Database: "cat2", Schema: "public", Table: "users", Column: "email"}])
	})

	t.Run("explain and explain analyze", func(t *testing.T) {
		for _, tc := range []struct {
			sql         string
			wantType    analysis.QueryType
			wantAnalyze bool
		}{
			{"EXPLAIN WITH FUNCTION f(x bigint) RETURNS bigint RETURN x + 1 SELECT f(id) AS fid, email FROM cat2.public.users", analysis.Explain, false},
			{"EXPLAIN ANALYZE WITH FUNCTION f(x bigint) RETURNS bigint RETURN x + 1 SELECT f(id) AS fid, email FROM cat2.public.users", analysis.Select, true},
		} {
			span, err := newResolver("cat1", "public", gCtx).checkedSpan(t, tc.sql)
			require.NoError(t, err)
			assert.Equal(t, tc.wantType, span.Type)
			assert.Equal(t, tc.wantAnalyze, span.ExplainAnalyze)
			require.Len(t, span.Results, 2)
			assert.True(t, span.Results[0].SourceColumns[analysis.ColumnResource{Database: "cat2", Schema: "public", Table: "users", Column: "id"}])
			assert.True(t, span.Results[1].SourceColumns[analysis.ColumnResource{Database: "cat2", Schema: "public", Table: "users", Column: "email"}])
		}
	})

	t.Run("system schema", func(t *testing.T) {
		sql := "WITH FUNCTION f(x bigint) RETURNS bigint RETURN x + 1 SELECT * FROM system.runtime.nodes"
		span, err := newResolver("cat1", "public", gCtx).checkedSpan(t, sql)
		require.NoError(t, err)
		assert.Equal(t, analysis.SelectInfoSchema, span.Type)
		assert.Nil(t, span.NotFoundError)
	})
}

// Each predicate column resolves through the select block that reads it, so a
// condition is attributed to the column it compares and to no same-named one.
func TestQuerySpan_PredicateResolution(t *testing.T) {
	table := func(name string, columns ...string) *metadatapb.TableMetadata {
		meta := &metadatapb.TableMetadata{Name: name}
		for _, c := range columns {
			meta.Columns = append(meta.Columns, &metadatapb.ColumnMetadata{Name: c, Type: "varchar"})
		}
		return meta
	}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadatapb.DatabaseSchemaMetadata{{
		Name:    "catalog1",
		Schemas: []*metadatapb.SchemaMetadata{{Name: "public", Tables: []*metadatapb.TableMetadata{table("users", "id", "name", "ssn"), table("orders", "id", "user_id", "note"), table("audit", "id", "name")}}},
	}})
	users := func(c string) string { return "users." + c }
	orders := func(c string) string { return "orders." + c }
	audit := func(c string) string { return "audit." + c }
	for _, tc := range []struct {
		sql  string
		want []string
	}{
		{`SELECT name FROM users WHERE id IN (SELECT user_id FROM orders WHERE note = 'x')`, []string{orders("note"), orders("user_id"), users("id")}},
		{`SELECT name FROM users WHERE id IN (SELECT user_id FROM orders)`, []string{orders("user_id"), users("id")}},
		{`SELECT note FROM orders WHERE note IN (SELECT ssn FROM users)`, []string{orders("note"), users("ssn")}},
		{`SELECT note FROM orders WHERE note = (SELECT max(ssn) FROM users)`, []string{orders("note"), users("ssn")}},
		{`SELECT name FROM users WHERE EXISTS (SELECT 1 FROM orders o WHERE o.user_id = users.id AND ssn = 'x')`, []string{orders("user_id"), users("id"), users("ssn")}},
		{`WITH c AS (SELECT id, ssn FROM users WHERE ssn = 'x') SELECT id FROM c`, []string{users("ssn")}},
		{`WITH c AS (SELECT id, ssn FROM users) SELECT id FROM c WHERE ssn = 'x'`, []string{users("ssn")}},
		{`SELECT s.id FROM (SELECT id, ssn FROM users) s WHERE s.ssn = 'x'`, []string{users("ssn")}},
		{`SELECT x FROM (SELECT id AS x, ssn AS y FROM users) s WHERE y = 'x'`, []string{users("ssn")}},
		{`SELECT note FROM orders o JOIN (SELECT id, ssn FROM users) u ON u.id = o.user_id WHERE u.ssn = 'x'`, []string{orders("user_id"), users("id"), users("ssn")}},
		{`SELECT o.id FROM orders o JOIN users u ON u.id = o.user_id WHERE o.note = 'ssn'`, []string{orders("note"), orders("user_id"), users("id")}},
		{`SELECT name FROM users HAVING count(*) FILTER (WHERE ssn = 'x') > 0`, []string{users("ssn")}},
		{`SELECT count(*) FILTER (WHERE ssn = 'x') FROM users`, []string{users("ssn")}},
		{`SELECT note FROM orders INTERSECT SELECT ssn FROM users`, []string{orders("note"), users("ssn")}},
		{`SELECT name FROM users WHERE id = '1' UNION ALL SELECT note FROM orders WHERE note = 'y'`, []string{orders("note"), users("id")}},
		{`SELECT name FROM users WHERE EXISTS (SELECT 1 FROM orders WHERE id = '1')`, []string{orders("id")}},
		{`SELECT note FROM orders WHERE EXISTS (SELECT ssn FROM users)`, nil},
		{`SELECT id FROM users WHERE EXISTS (SELECT 1 FROM orders WHERE note = name) AND id NOT IN (SELECT id FROM audit)`, []string{orders("note"), users("name"), users("id"), audit("id")}},
		{`WITH c AS (SELECT 'x' AS ssn) SELECT * FROM c WHERE ssn = 'x'`, nil},
		{`SELECT name, count(*) FROM users GROUP BY name ORDER BY name`, nil},
		{`SELECT ssn FROM users WHERE id = '1' ORDER BY ssn LIMIT 1`, []string{users("id")}},
	} {
		extractor := newResolver("catalog1", "public", resolveOptions{GetDatabaseMetadata: getter, ListDatabases: lister})
		span, err := extractor.checkedSpan(t, tc.sql)
		require.NoError(t, err, tc.sql)
		var got []string
		for col := range span.PredicateColumns {
			require.Equal(t, "catalog1", col.Database, tc.sql)
			require.Equal(t, "public", col.Schema, tc.sql)
			got = append(got, col.Table+"."+col.Column)
		}
		assert.ElementsMatch(t, tc.want, got, tc.sql)
	}
}
