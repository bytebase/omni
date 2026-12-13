package analysis

import (
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// These pins cover masking-leak shapes that CANNOT live in the legacy-recorded
// corpora under testdata/query-span, because the legacy ANTLR resolvers either
// error on them (fail-closed) or produce lineage that is itself a known leak.
// For each, the resolved span must carry CORRECT lineage — the structural rule
// for shapes legacy cannot resolve: correct lineage or a closed failure, never
// silently empty or misaligned attribution (Bytebase's masker is positional and
// fails open).

func resolvePin(t *testing.T, opts ResolveOptions, statement, defaultDatabase string, schemas []*metadata.SchemaMetadata) *analysis.ResolvedSpan {
	t.Helper()
	dbMetadata := &metadata.DatabaseSchemaMetadata{Name: defaultDatabase, Schemas: schemas}
	caseOpts := opts
	caseOpts.DefaultDatabase = defaultDatabase
	caseOpts.GetDatabaseMetadata = corpusGetter(dbMetadata)
	span, err := newQuerySpanResolver(caseOpts).getQuerySpan(statement)
	require.NoError(t, err, "statement: %s", statement)
	return span
}

func pinTables(tables ...*metadata.TableMetadata) []*metadata.SchemaMetadata {
	return []*metadata.SchemaMetadata{{Name: "", Tables: tables}}
}

// sourcesOf renders a result's lineage as sorted "[schema.]table.column" names.
func sourcesOf(r analysis.QuerySpanResult) []string {
	out := make([]string, 0, len(r.SourceColumns))
	for c := range r.SourceColumns {
		name := c.Table + "." + c.Column
		if c.Schema != "" {
			name = c.Schema + "." + name
		}
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// TestLeakPin_LowercaseUsingCoalesce: `SELECT * FROM a JOIN b USING (k)` with a
// lowercase key. Real BigQuery coalesces USING keys case-insensitively (3 output
// columns), but the LEGACY resolver only coalesced upper-case-written keys — its
// lowercase output was 4 uncoalesced columns, shifting every later position
// against the executed result. The coalesced key reads BOTH sides.
func TestLeakPin_LowercaseUsingCoalesce(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT * FROM a JOIN b USING (k);", "ds1", pinTables(
		&metadata.TableMetadata{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "k"}, {Name: "x"}}},
		&metadata.TableMetadata{Name: "b", Columns: []*metadata.ColumnMetadata{{Name: "k"}, {Name: "y"}}},
	))
	require.Len(t, span.Results, 3, "USING key must be coalesced: real output is [k, x, y]")
	require.Equal(t, []string{"a.k", "b.k"}, sourcesOf(span.Results[0]), "coalesced key reads both sides")
	require.Equal(t, []string{"a.x"}, sourcesOf(span.Results[1]))
	require.Equal(t, []string{"b.y"}, sourcesOf(span.Results[2]))
}

// TestLeakPin_ExpressionSubqueryLineage: the legacy resolver gave a scalar or
// ARRAY subquery in the select list no source, so a masked column read through
// one came back unmasked. Its value is its subquery's projection; a star there
// reads every column of its table, and a correlated column the enclosing
// query's. An unqualified name reads the subquery's table when metadata lists
// it there, and the enclosing query's otherwise. An EXISTS reads no column
// into its value.
func TestLeakPin_ExpressionSubqueryLineage(t *testing.T) {
	schemas := pinTables(
		&metadata.TableMetadata{Name: "users", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "ssn"}}},
		&metadata.TableMetadata{Name: "orders", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "user_id"}, {Name: "card"}}},
	)
	for _, tc := range []struct {
		statement string
		want      []string
	}{
		{"SELECT (SELECT u.ssn FROM users u WHERE u.id = o.user_id) AS s FROM orders o", []string{"users.ssn"}},
		{"SELECT ARRAY(SELECT card FROM orders WHERE user_id = u.id) FROM users u", []string{"orders.card"}},
		{"SELECT ARRAY(SELECT AS STRUCT * FROM orders o WHERE o.user_id = u.id) FROM users u", []string{"orders.card", "orders.id", "orders.user_id"}},
		{"SELECT ARRAY(SELECT AS STRUCT * EXCEPT (id) FROM orders) FROM users", []string{"orders.card", "orders.id", "orders.user_id"}},
		{"SELECT (SELECT (SELECT MAX(ssn) FROM users) FROM orders LIMIT 1) FROM users", []string{"users.ssn"}},
		{"SELECT (SELECT ssn FROM users UNION ALL SELECT card FROM orders LIMIT 1)", []string{"orders.card", "users.ssn"}},
		{"SELECT ARRAY(SELECT AS STRUCT * FROM users UNION ALL SELECT * FROM users)", []string{"users.id", "users.ssn"}},
		{"SELECT t.x FROM (SELECT ARRAY(SELECT ssn FROM users) AS x) t", []string{"users.ssn"}},
		{"SELECT e.card FROM users u, UNNEST(ARRAY(SELECT AS STRUCT card FROM orders WHERE user_id = u.id)) AS e", []string{"orders.card"}},
		{"SELECT WITH(x AS 1, (SELECT ssn FROM users)) AS s", []string{"users.ssn"}},
		{"SELECT WITH(x AS 1, y AS (SELECT ssn FROM users), y) AS s", []string{"users.ssn"}},
		{"SELECT (SELECT AS STRUCT * FROM users).ssn AS s", []string{"users.id", "users.ssn"}},
		{"SELECT ARRAY(SELECT u.ssn FROM orders o WHERE o.user_id = u.id) AS x FROM users u", []string{"users.ssn"}},
		{"SELECT (SELECT CONCAT(u.ssn, o.card) FROM orders o LIMIT 1) AS x FROM users u", []string{"orders.card", "users.ssn"}},
		{"SELECT ARRAY(SELECT AS STRUCT ssn, card FROM orders) AS x FROM users", []string{"orders.card", "users.ssn"}},
		{"SELECT (SELECT (SELECT u.ssn FROM orders LIMIT 1) FROM orders LIMIT 1) FROM users u", []string{"users.ssn"}},
		{"SELECT (SELECT t.s FROM orders LIMIT 1) FROM (SELECT ssn AS s FROM users) t", []string{"users.ssn"}},
		{"SELECT (SELECT s FROM orders LIMIT 1) FROM (SELECT ssn AS s FROM users) t", []string{"users.ssn"}},
		{"SELECT (SELECT id FROM orders LIMIT 1) FROM users", []string{"orders.id"}},
		{"SELECT (SELECT ssn FROM orders LIMIT 1) FROM users", []string{"users.ssn"}},
		{"SELECT EXISTS (SELECT ssn FROM users) FROM orders", []string{}},
		{"SELECT (SELECT COUNT(*) FROM users)", []string{}},
	} {
		span := resolvePin(t, spannerResolveOptions(), tc.statement, "db", schemas)
		require.Len(t, span.Results, 1, tc.statement)
		require.Equal(t, tc.want, sourcesOf(span.Results[0]), tc.statement)
	}
}

// TestLeakPin_SpannerLowercaseUsingCoalesce: legacy spanner only coalesced a
// fully-upper-case-written USING token; the lowercase output kept BOTH key
// columns — a positional masking leak. The key keeps the field's metadata case.
func TestLeakPin_SpannerLowercaseUsingCoalesce(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT * FROM users JOIN logins USING (id);", "db", pinTables(
		&metadata.TableMetadata{Name: "users", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "email"}}},
		&metadata.TableMetadata{Name: "logins", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "secret"}}},
	))
	require.Len(t, span.Results, 3, "USING key must be coalesced: real output is [id, email, secret]")
	require.Equal(t, "id", span.Results[0].Name, "the coalesced key keeps the field's metadata case")
	require.Equal(t, []string{"logins.id", "users.id"}, sourcesOf(span.Results[0]), "coalesced key reads both sides")
	require.Equal(t, []string{"users.email"}, sourcesOf(span.Results[1]))
	require.Equal(t, []string{"logins.secret"}, sourcesOf(span.Results[2]))
}

// TestLeakPin_UnnestLineage: the UNNEST output column's lineage is the unnested
// array column. The legacy resolver errored on UNNEST in FROM (fail-closed); a
// silently empty lineage would return the sensitive array elements unmasked.
func TestLeakPin_UnnestLineage(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT elem FROM victim, UNNEST(victim.secret_tokens) AS elem", "ds1", pinTables(
		&metadata.TableMetadata{Name: "victim", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "secret_tokens"}}},
	))
	require.Len(t, span.Results, 1)
	require.Equal(t, []string{"victim.secret_tokens"}, sourcesOf(span.Results[0]),
		"UNNEST element column must carry the array column's lineage")
}

// TestLeakPin_SpannerUnnestLineage: same shape under the spanner dialect.
func TestLeakPin_SpannerUnnestLineage(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT elem FROM victim, UNNEST(victim.secret_tokens) AS elem", "db", pinTables(
		&metadata.TableMetadata{Name: "victim", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "secret_tokens"}}},
	))
	require.Len(t, span.Results, 1)
	require.Equal(t, []string{"victim.secret_tokens"}, sourcesOf(span.Results[0]),
		"UNNEST element column must carry the array column's lineage")
}

// TestLeakPin_UnnestWithOffsetNoLineage: the WITH OFFSET companion column is
// positional metadata, not data — empty lineage is correct for it, while the
// element column keeps the array lineage.
func TestLeakPin_UnnestWithOffsetNoLineage(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(),
		"SELECT elem, pos FROM victim, UNNEST(victim.secret_tokens) AS elem WITH OFFSET AS pos", "ds1", pinTables(
			&metadata.TableMetadata{Name: "victim", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "secret_tokens"}}},
		))
	require.Len(t, span.Results, 2)
	require.Equal(t, []string{"victim.secret_tokens"}, sourcesOf(span.Results[0]))
	require.Empty(t, sourcesOf(span.Results[1]), "OFFSET is positional, carries no data lineage")
}

// TestLeakPin_ByNameMerge: `UNION ALL BY NAME` aligns set-op arms by column
// NAME, not ordinal. The legacy parser errors on BY NAME (fail-closed); an
// ordinal merge would attribute the right arm's sensitive column to the wrong
// output position.
func TestLeakPin_ByNameMerge(t *testing.T) {
	for name, opts := range map[string]ResolveOptions{"spanner": spannerResolveOptions()} {
		t.Run(name, func(t *testing.T) {
			span := resolvePin(t, opts, "SELECT id, label FROM lt UNION ALL BY NAME SELECT b_secret AS label, id FROM rt", "ds1", pinTables(
				&metadata.TableMetadata{Name: "lt", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "label"}}},
				&metadata.TableMetadata{Name: "rt", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "b_secret"}}},
			))
			require.Len(t, span.Results, 2)
			require.Equal(t, []string{"lt.id", "rt.id"}, sourcesOf(span.Results[0]),
				"id merges both arms' id lineage by NAME")
			require.Equal(t, []string{"lt.label", "rt.b_secret"}, sourcesOf(span.Results[1]),
				"label carries the right arm's b_secret lineage (aliased AS label)")
		})
	}
}

// TestLeakPin_ByNameStarArmReversedOrder: a BY NAME set-op whose left arm is a
// star takes the deferred SetOpMerge path (metadata expansion first), which must
// name-merge too — an ordinal merge mis-attributes whenever the arms' column
// orders differ.
func TestLeakPin_ByNameStarArmReversedOrder(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT * FROM pub UNION ALL BY NAME SELECT secret AS label, id FROM priv", "ds1", pinTables(
		&metadata.TableMetadata{Name: "pub", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "label"}}},
		&metadata.TableMetadata{Name: "priv", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "secret"}}},
	))
	require.Len(t, span.Results, 2)
	require.Equal(t, []string{"priv.id", "pub.id"}, sourcesOf(span.Results[0]),
		"id merges by NAME despite the right arm listing it second")
	require.Equal(t, []string{"priv.secret", "pub.label"}, sourcesOf(span.Results[1]),
		"label carries priv.secret (aliased AS label) despite it being first in the right arm")
}

// TestLeakPin_ByNameOnMatchColumns: `BY NAME ON (cols)` outputs ONLY the listed
// columns, in list order — emitting the full ordinal merge would shift the
// positional masker off every real output column.
func TestLeakPin_ByNameOnMatchColumns(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT * FROM pub UNION ALL BY NAME ON (label) SELECT id, secret AS label FROM priv", "ds1", pinTables(
		&metadata.TableMetadata{Name: "pub", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "label"}}},
		&metadata.TableMetadata{Name: "priv", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "secret"}}},
	))
	require.Len(t, span.Results, 1, "ON (label) restricts the output to exactly the listed column")
	require.Equal(t, "label", span.Results[0].Name)
	require.Equal(t, []string{"priv.secret", "pub.label"}, sourcesOf(span.Results[0]),
		"the single output column carries both arms' label lineage")
}

// TestLeakPin_SchemaQualifiedStar: a schema-qualified dot-star expands the named
// schema's table with schema-qualified lineage (the legacy resolver errored with
// "resource not found: column: analytics").
func TestLeakPin_SchemaQualifiedStar(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT analytics.events.* FROM analytics.events", "db", []*metadata.SchemaMetadata{
		{Name: ""},
		{Name: "analytics", Tables: []*metadata.TableMetadata{
			{Name: "events", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "payload"}}},
		}},
	})
	require.Len(t, span.Results, 2, "the schema-qualified star expands events' two columns")
	require.Equal(t, []string{"analytics.events.id"}, sourcesOf(span.Results[0]))
	require.Equal(t, []string{"analytics.events.payload"}, sourcesOf(span.Results[1]))
}

// TestLeakPin_MixedUserSystemRejected: mixing user and system tables keeps
// failing closed, and a system-only query early-returns an EMPTY
// SelectInfoSchema span under the spanner dialect (SPANNER_SYS included).
func TestLeakPin_MixedUserSystemRejected(t *testing.T) {
	opts := spannerResolveOptions()
	opts.DefaultDatabase = "db"
	opts.GetDatabaseMetadata = corpusGetter(&metadata.DatabaseSchemaMetadata{
		Name:    "db",
		Schemas: pinTables(&metadata.TableMetadata{Name: "users", Columns: []*metadata.ColumnMetadata{{Name: "id"}}}),
	})
	_, err := newQuerySpanResolver(opts).getQuerySpan("SELECT * FROM users JOIN INFORMATION_SCHEMA.TABLES ON TRUE")
	require.ErrorIs(t, err, ErrMixUserSystemTables)

	span, err := newQuerySpanResolver(opts).getQuerySpan("SELECT * FROM INFORMATION_SCHEMA.TABLES")
	require.NoError(t, err)
	require.Equal(t, analysis.SelectInfoSchema, span.Type)
	require.Empty(t, span.Results, "system-only query early-returns an empty span (legacy behavior)")
	require.Empty(t, span.SourceColumns)

	span, err = newQuerySpanResolver(opts).getQuerySpan("SELECT * FROM SPANNER_SYS.QUERY_STATS_TOP_MINUTE")
	require.NoError(t, err)
	require.Equal(t, analysis.SelectInfoSchema, span.Type, "SPANNER_SYS is a system schema for the Spanner dialect")
	require.Empty(t, span.Results)

	// A write that names only system tables keeps its write type.
	for statement, want := range map[string]analysis.QueryType{
		"DELETE FROM INFORMATION_SCHEMA.TABLES WHERE TRUE": analysis.DML,
		"CALL p(TABLE INFORMATION_SCHEMA.TABLES)":          analysis.DML,
		"ASSERT (SELECT COUNT(*) FROM SPANNER_SYS.X) > 0":  analysis.SelectInfoSchema,
		"EXPLAIN SELECT * FROM INFORMATION_SCHEMA.TABLES":  analysis.SelectInfoSchema,
	} {
		span, err := newQuerySpanResolver(opts).getQuerySpan(statement)
		require.NoError(t, err, statement)
		require.Equal(t, want, span.Type, statement)
	}
}

// TestQuerySpanSingleStatement: the span covers exactly one statement, and an
// empty text yields an empty span rather than an error.
// TestLeakPin_DeferredStarLineage: a name read from a set operation with a star
// arm, or from a star with EXCEPT or REPLACE, may be any column metadata later
// expands there, so it reads all of them: under-reporting a predicate or a
// result's lineage would leave a masked column unchecked.
func TestLeakPin_DeferredStarLineage(t *testing.T) {
	schemas := pinTables(
		&metadata.TableMetadata{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "phone"}}},
		&metadata.TableMetadata{Name: "u", Columns: []*metadata.ColumnMetadata{{Name: "secret"}}},
		&metadata.TableMetadata{Name: "v", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "secret"}}},
	)
	for _, tc := range []struct {
		statement string
		want      []string
	}{
		{"WITH c AS (SELECT phone AS p FROM t UNION ALL SELECT * FROM u) SELECT 1 FROM c WHERE p = 'x'", []string{"t.phone", "u.secret"}},
		{"WITH c AS (SELECT * FROM u UNION ALL SELECT phone FROM t) SELECT 1 FROM c WHERE secret = 'x'", []string{"t.phone", "u.secret"}},
		{"SELECT 1 FROM (SELECT * FROM u UNION ALL SELECT * FROM t) s WHERE s.secret = 'x'", []string{"t.phone", "u.secret"}},
		{"SELECT 1 FROM (SELECT * REPLACE (UPPER(secret) AS id) FROM v) s WHERE id = 'x'", []string{"v.id", "v.secret"}},
		{"SELECT 1 FROM (SELECT phone FROM t UNION ALL BY NAME SELECT * FROM u) s WHERE phone = 'x'", []string{"t.phone", "u.secret"}},
	} {
		span := resolvePin(t, spannerResolveOptions(), tc.statement, "db", schemas)
		require.Equal(t, tc.want, sourcesOf(analysis.QuerySpanResult{SourceColumns: span.PredicateColumns}), tc.statement)
	}
	span := resolvePin(t, spannerResolveOptions(), "WITH c AS (SELECT phone AS p FROM t UNION ALL SELECT * FROM u) SELECT p FROM c", "db", schemas)
	require.Len(t, span.Results, 1)
	require.Equal(t, []string{"t.phone", "u.secret"}, sourcesOf(span.Results[0]))
}

func TestQuerySpanSingleStatement(t *testing.T) {
	empty, err := newQuerySpanResolver(spannerResolveOptions()).getQuerySpan("")
	require.NoError(t, err)
	require.Empty(t, empty.Results)
	require.Empty(t, empty.SourceColumns)

	_, err = newQuerySpanResolver(spannerResolveOptions()).getQuerySpan("SELECT 1; SELECT 2")
	require.EqualError(t, err, "expecting only one statement to get query span, but got 2")
}

// TestQuerySpanMissingMetadata: a table missing from the synced metadata keeps
// its table-level resource and reports a non-fatal not-found error, which the
// masking consumer treats as "must not mask on this span".
func TestQuerySpanMissingMetadata(t *testing.T) {
	opts := spannerResolveOptions()
	opts.DefaultDatabase = "ds1"
	opts.GetDatabaseMetadata = corpusGetter(&metadata.DatabaseSchemaMetadata{Name: "ds1"})
	span, err := newQuerySpanResolver(opts).getQuerySpan("SELECT id FROM missing")
	require.NoError(t, err)
	require.Equal(t, analysis.Select, span.Type)
	require.NotNil(t, span.NotFoundError)
	require.Equal(t, analysis.ColumnSet{{Database: "ds1", Table: "missing"}: true}, span.SourceColumns)
}

// TestQuerySpanMetadataErrorIsFatal: a metadata lookup failure that is not a
// not-found error aborts the span instead of leaving result lineage silently
// empty (the masker fails open, so an empty lineage would leak).
func TestQuerySpanMetadataErrorIsFatal(t *testing.T) {
	opts := spannerResolveOptions()
	opts.DefaultDatabase = "ds1"
	opts.GetDatabaseMetadata = func(string) (*metadata.DatabaseSchemaMetadata, error) {
		return nil, errors.New("store unavailable")
	}
	_, err := newQuerySpanResolver(opts).getQuerySpan("SELECT id FROM t")
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to get database metadata for database: ds1")
}
