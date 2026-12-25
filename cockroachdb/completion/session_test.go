package completion

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/cputime"
	metadatapb "github.com/bytebase/omni/metadata"
)

// caret removes the "|" marker from input and returns the text with the
// marker's 1-based line and 0-based UTF-16 column.
func caret(t *testing.T, input string) (string, int, int) {
	t.Helper()
	line, col := 1, 0
	for i, r := range input {
		if r == '|' {
			return input[:i] + input[i+1:], line, col
		}
		if r == '\n' {
			line++
			col = 0
			continue
		}
		if r > 0xFFFF {
			col += 2
		} else {
			col++
		}
	}
	t.Fatalf("missing caret marker in %q", input)
	return "", 0, 0
}

func has(cands []analysis.Candidate, text string, typ analysis.CandidateType) bool {
	for _, c := range cands {
		if c.Text == text && c.Type == typ {
			return true
		}
	}
	return false
}

func hasText(cands []analysis.Candidate, text string) bool {
	for _, c := range cands {
		if c.Text == text {
			return true
		}
	}
	return false
}

func testMetadata() *metadatapb.DatabaseSchemaMetadata {
	return &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "orders",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "INT8"},
							{Name: "amount", Type: "DECIMAL"},
						},
						Indexes: []*metadatapb.IndexMetadata{
							{Name: "orders_pkey", Primary: true},
							{Name: "orders_amount_idx"},
						},
					},
					{
						Name: "order",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "INT8"},
						},
					},
					{
						Name: "Order Items",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "Item ID", Type: "INT8"},
							{Name: "Order ID", Type: "INT8"},
						},
					},
					{
						Name: "my-table",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "col1", Type: "INT8"},
						},
					},
					{
						Name: "pg_class",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "mine", Type: "INT8"},
						},
					},
					{
						Name: "events_log",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "message", Type: "STRING"},
							{Name: "rowid", Type: "INT8", IsInvisible: true},
						},
					},
				},
				Views: []*metadatapb.ViewMetadata{
					{
						Name: "active_orders",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "INT8"},
							{Name: "amount", Type: "DECIMAL"},
						},
					},
				},
				MaterializedViews: []*metadatapb.MaterializedViewMetadata{
					{Name: "orders_summary", Definition: "SELECT id, amount FROM orders"},
				},
				Sequences: []*metadatapb.SequenceMetadata{
					{Name: "order_seq"},
				},
				EnumTypes: []*metadatapb.EnumTypeMetadata{
					{Name: "status", Values: []string{"open", "closed"}},
					{Name: "OrderStatus", Values: []string{"new"}},
				},
				Functions: []*metadatapb.FunctionMetadata{
					{Name: "now"},
					{Name: "CalculateTotal", Definition: `CREATE FUNCTION public."CalculateTotal"() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$`},
				},
			},
			{
				Name: "analytics",
				EnumTypes: []*metadatapb.EnumTypeMetadata{
					{Name: "level", Values: []string{"low"}},
					{Name: "status", Values: []string{"open"}},
				},
				Functions: []*metadatapb.FunctionMetadata{
					{Name: "score"},
				},
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "events",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "event_id", Type: "INT8"},
						},
					},
				},
			},
		},
	}
}

func testRequest() analysis.CompletionRequest { return completionRequest(testMetadata()) }

func completionRequest(meta *metadatapb.DatabaseSchemaMetadata) analysis.CompletionRequest {
	return analysis.CompletionRequest{
		DefaultDatabase: "db",
		DefaultSchema:   "public",
		Catalog: analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
			return &analysis.Database{Name: "db", Metadata: meta}, nil
		}},
	}
}

func completeAt(t *testing.T, request analysis.CompletionRequest, input string) []analysis.Candidate {
	t.Helper()
	stmt, line, col := caret(t, input)
	return Engine.Complete(context.Background(), request, stmt, line, col)
}

func TestQuoteIdentifierIfNeeded(t *testing.T) {
	require.Equal(t, "orders", quoteIdentifierIfNeeded("orders", false))
	require.Equal(t, "_orders_1", quoteIdentifierIfNeeded("_orders_1", false))
	require.Equal(t, `"order"`, quoteIdentifierIfNeeded("order", false))
	require.Equal(t, `"Order Items"`, quoteIdentifierIfNeeded("Order Items", false))
	require.Equal(t, `"my-table"`, quoteIdentifierIfNeeded("my-table", false))
	require.Equal(t, `"1abc"`, quoteIdentifierIfNeeded("1abc", false))
	require.Equal(t, `"a""b"`, quoteIdentifierIfNeeded(`a"b`, false))
	require.Equal(t, `""`, quoteIdentifierIfNeeded("", false))
	// An unreserved CockroachDB keyword reads back bare.
	require.Equal(t, "zone", quoteIdentifierIfNeeded("zone", false))

	require.Equal(t, "order", quoteIdentifierIfNeeded("order", true))
	require.Equal(t, `a""b`, quoteIdentifierIfNeeded(`a"b`, true))
}

func TestEngineCompleteQuotingAndSearchPath(t *testing.T) {
	request := testRequest()

	got := completeAt(t, request, "SELECT 1 FROM |")
	for _, want := range []analysis.Candidate{
		{Text: "public", Type: analysis.CandidateSchema},
		{Text: "analytics", Type: analysis.CandidateSchema},
		{Text: "orders", Type: analysis.CandidateTable},
		{Text: `"order"`, Type: analysis.CandidateTable},
		{Text: `"Order Items"`, Type: analysis.CandidateTable},
		{Text: `"my-table"`, Type: analysis.CandidateTable},
		{Text: "active_orders", Type: analysis.CandidateView},
		{Text: "orders_summary", Type: analysis.CandidateMaterializedView},
		{Text: "order_seq", Type: analysis.CandidateSequence},
	} {
		require.Truef(t, has(got, want.Text, want.Type), "missing %v in %v", want, got)
	}

	// Inside double quotes the outer quotes are left out.
	got = completeAt(t, request, `SELECT * FROM "ord|"`)
	require.True(t, has(got, "order", analysis.CandidateTable), "got %v", got)
	require.True(t, has(got, "orders", analysis.CandidateTable), "got %v", got)
	require.False(t, has(got, "SELECT", analysis.CandidateKeyword), "got %v", got)

	got = completeAt(t, request, `SELECT * FROM "Ord|`)
	require.True(t, has(got, "Order Items", analysis.CandidateTable), "got %v", got)

	// A quote in a comment or a dollar-quoted string does not open one.
	got = completeAt(t, request, `SELECT * FROM /* " */ |`)
	require.True(t, has(got, `"Order Items"`, analysis.CandidateTable), "got %v", got)
	got = completeAt(t, request, `SELECT $tag$"$tag$, | FROM "Order Items"`)
	require.True(t, has(got, `"Item ID"`, analysis.CandidateColumn), "got %v", got)

	// A non-public DefaultSchema resolves unqualified names first.
	analyticsRequest := testRequest()
	analyticsRequest.DefaultSchema = "analytics"
	got = completeAt(t, analyticsRequest, "SELECT | FROM events")
	require.True(t, has(got, "event_id", analysis.CandidateColumn), "got %v", got)
	got = completeAt(t, analyticsRequest, "SELECT * FROM ev|")
	require.True(t, has(got, "events", analysis.CandidateTable), "got %v", got)
}

func TestEngineCompleteStatementIsolation(t *testing.T) {
	request := testRequest()

	got := completeAt(t, request, "SELECT * FROM orders; SELECT | FROM analytics.events")
	require.True(t, has(got, "event_id", analysis.CandidateColumn), "got %v", got)
	require.False(t, has(got, "amount", analysis.CandidateColumn), "got %v", got)

	got = completeAt(t, request, "SELECT * FROM orders;| SELECT 1")
	require.True(t, has(got, "SELECT", analysis.CandidateKeyword), "got %v", got)

	got = completeAt(t, request, "SELECT 1;|")
	require.True(t, has(got, "SELECT", analysis.CandidateKeyword), "got %v", got)
	require.True(t, has(got, "UPSERT", analysis.CandidateKeyword), "got %v", got)

	got = completeAt(t, request, "SELECT '😀', | FROM orders")
	require.True(t, has(got, "id", analysis.CandidateColumn), "got %v", got)
	require.True(t, has(got, "amount", analysis.CandidateColumn), "got %v", got)

	// Broken later statements and a long script do not stall completion.
	var sheet strings.Builder
	sheet.WriteString("SELECT  FROM orders JOIN analytics.events a2 ON orders.id = a2.event_id;\n")
	sheet.WriteString("SELEC broken FROM oops;\n")
	for i := range 2000 {
		fmt.Fprintf(&sheet, "SELECT col_a, col_b FROM table_%04d WHERE col_a = %d;\n", i, i)
	}
	cputime.Within(t, 2*time.Second, "completion", func() {
		got = Engine.Complete(context.Background(), request, sheet.String(), 1, 7)
	})
	require.True(t, has(got, "id", analysis.CandidateColumn), "got %v", got)
	require.True(t, has(got, "event_id", analysis.CandidateColumn), "got %v", got)
}

func TestEngineCompleteFunctions(t *testing.T) {
	request := testRequest()

	got := completeAt(t, request, "SELECT | FROM orders")
	require.True(t, has(got, `"CalculateTotal"()`, analysis.CandidateFunction), "got %v", got)

	got = completeAt(t, request, "SELECT Calc|(1) FROM orders")
	require.True(t, has(got, `"CalculateTotal"`, analysis.CandidateFunction), "got %v", got)

	got = completeAt(t, request, `SELECT "Calc| FROM orders`)
	require.True(t, has(got, "CalculateTotal", analysis.CandidateFunction), "got %v", got)
}

func TestEngineCompleteWithoutMetadata(t *testing.T) {
	for _, request := range []analysis.CompletionRequest{
		{DefaultDatabase: "db", DefaultSchema: "public"},
		{
			DefaultDatabase: "db",
			DefaultSchema:   "public",
			Catalog: analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
				return nil, errors.New("boom")
			}},
		},
	} {
		for _, c := range completeAt(t, request, "SELECT 1 FROM |") {
			require.NotContains(t, []analysis.CandidateType{
				analysis.CandidateSchema, analysis.CandidateTable, analysis.CandidateView,
				analysis.CandidateMaterializedView, analysis.CandidateColumn, analysis.CandidateSequence,
			}, c.Type)
		}

		// Statement-local names stay available.
		got := completeAt(t, request, "WITH c(x) AS (SELECT 1) SELECT | FROM c")
		require.True(t, has(got, "x", analysis.CandidateColumn), "got %v", got)

		got = completeAt(t, request, "WITH c(x) AS (SELECT 1) SELECT * FROM |")
		require.True(t, has(got, "c", analysis.CandidateTable), "got %v", got)
	}
}

func TestEngineCompleteMetadataMatrix(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   []analysis.Candidate
		absent []string
	}{
		{
			name:   "schema-qualified FROM offers that schema's tables",
			input:  "SELECT 1 FROM analytics.|",
			want:   []analysis.Candidate{{Text: "events", Type: analysis.CandidateTable}},
			absent: []string{"orders", "active_orders", "SELECT"},
		},
		{
			name:  "database-qualified FROM reads the public schema",
			input: "SELECT 1 FROM db.|",
			want:  []analysis.Candidate{{Text: "orders", Type: analysis.CandidateTable}},
		},
		{
			name:  "projection offers table columns",
			input: "SELECT | FROM orders",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "WHERE offers table columns",
			input: "SELECT * FROM orders WHERE |",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "JOIN ON offers both sides' columns",
			input: "SELECT * FROM orders o JOIN analytics.events e ON |",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "event_id", Type: analysis.CandidateColumn}},
		},
		{
			name:   "alias-qualified columns",
			input:  "SELECT o.| FROM orders AS o",
			want:   []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
			absent: []string{"event_id", "SELECT"},
		},
		{
			name:   "schema table-qualified columns",
			input:  "SELECT events.| FROM analytics.events",
			want:   []analysis.Candidate{{Text: "event_id", Type: analysis.CandidateColumn}},
			absent: []string{"amount"},
		},
		{
			name:   "unknown qualifier does not broaden column scope",
			input:  "SELECT missing.| FROM orders",
			absent: []string{"id", "amount", "event_id"},
		},
		{
			name:  "view columns",
			input: "SELECT | FROM active_orders",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "materialized view columns come from its definition",
			input: "SELECT | FROM orders_summary",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "CTE relation after FROM",
			input: "WITH recent_orders AS (SELECT * FROM orders) SELECT * FROM |",
			want:  []analysis.Candidate{{Text: "recent_orders", Type: analysis.CandidateTable}},
		},
		{
			name:  "CTE columns from its column list",
			input: "WITH recent_orders(id_alias, amount_alias) AS (SELECT id, amount FROM orders) SELECT | FROM recent_orders",
			want:  []analysis.Candidate{{Text: "id_alias", Type: analysis.CandidateColumn}, {Text: "amount_alias", Type: analysis.CandidateColumn}},
		},
		{
			name:  "CTE columns from a star",
			input: "WITH r AS (SELECT * FROM orders) SELECT r.| FROM r",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "set-operation CTE takes its left branch's columns",
			input: "WITH combined AS (SELECT id, amount FROM orders UNION SELECT event_id, event_id FROM analytics.events) SELECT combined.| FROM combined",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "subquery alias columns",
			input: "SELECT s.| FROM (SELECT id AS order_id FROM orders) AS s",
			want:  []analysis.Candidate{{Text: "order_id", Type: analysis.CandidateColumn}},
		},
		{
			name:  "correlated subquery sees the outer table",
			input: "SELECT * FROM orders o WHERE EXISTS (SELECT 1 FROM analytics.events e WHERE e.event_id = o.|)",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:   "INSERT INTO offers tables, qualified outside the search path",
			input:  "INSERT INTO |",
			want:   []analysis.Candidate{{Text: "orders", Type: analysis.CandidateTable}, {Text: "analytics.events", Type: analysis.CandidateTable}},
			absent: []string{"events"},
		},
		{
			name:   "a table outside the search path is offered with its schema",
			input:  "SELECT * FROM ev|",
			want:   []analysis.Candidate{{Text: "analytics.events", Type: analysis.CandidateTable}},
			absent: []string{"events"},
		},
		{
			name:   "an inner alias hides an outer one of the same name",
			input:  "SELECT (SELECT o.am| FROM analytics.events AS o) FROM orders AS o",
			absent: []string{"amount"},
		},
		{
			name:   "a qualified column resolves in the innermost query",
			input:  "SELECT (SELECT o.| FROM analytics.events AS o) FROM orders AS o",
			want:   []analysis.Candidate{{Text: "event_id", Type: analysis.CandidateColumn}},
			absent: []string{"amount", "id"},
		},
		{
			name:  "an outer alias stays visible where no inner one hides it",
			input: "SELECT (SELECT o.am| FROM analytics.events AS e) FROM orders AS o",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "JOIN USING offers the columns both sides have",
			input: "SELECT * FROM orders AS a JOIN orders AS b USING (am|)",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:   "JOIN USING offers no column one side lacks",
			input:  "SELECT * FROM orders AS a JOIN active_orders AS b USING (|)",
			want:   []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
			absent: []string{"event_id"},
		},
		{
			name:  "a function in FROM names its one column after the alias",
			input: "SELECT g.| FROM generate_series(1, 3) AS g",
			want:  []analysis.Candidate{{Text: "g", Type: analysis.CandidateColumn}},
		},
		{
			name:  "an unaliased function in FROM is named after the function",
			input: "SELECT generate_series.| FROM generate_series(1, 3)",
			want:  []analysis.Candidate{{Text: "generate_series", Type: analysis.CandidateColumn}},
		},
		{
			name:  "json_each returns key and value",
			input: "SELECT j.| FROM json_each('{}') AS j",
			want:  []analysis.Candidate{{Text: "key", Type: analysis.CandidateColumn}, {Text: "value", Type: analysis.CandidateColumn}},
		},
		{
			name:  "unnest of two arrays returns two columns",
			input: "SELECT u.| FROM unnest(ARRAY[1], ARRAY[2]) AS u(a)",
			want:  []analysis.Candidate{{Text: "a", Type: analysis.CandidateColumn}, {Text: "unnest", Type: analysis.CandidateColumn}},
		},
		{
			name:  "WITH ORDINALITY adds a column",
			input: "SELECT g.| FROM generate_series(1, 3) WITH ORDINALITY AS g",
			want:  []analysis.Candidate{{Text: "g", Type: analysis.CandidateColumn}, {Text: `"ordinality"`, Type: analysis.CandidateColumn}},
		},
		{
			name:  "a recursive CTE's recursive term sees its non-recursive term's columns",
			input: "WITH RECURSIVE c AS (SELECT id, amount FROM orders UNION ALL SELECT c.| FROM c) SELECT * FROM c",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:   "a recursive CTE's column list wins",
			input:  "WITH RECURSIVE c(x, y) AS (SELECT id, amount FROM orders UNION ALL SELECT c.| FROM c) SELECT 1",
			want:   []analysis.Candidate{{Text: "x", Type: analysis.CandidateColumn}, {Text: "y", Type: analysis.CandidateColumn}},
			absent: []string{"id", "amount"},
		},
		{
			name:   "INSERT column list offers the target's columns",
			input:  "INSERT INTO orders (|",
			want:   []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
			absent: []string{"event_id"},
		},
		{
			name:  "UPDATE offers tables",
			input: "UPDATE |",
			want:  []analysis.Candidate{{Text: "orders", Type: analysis.CandidateTable}},
		},
		{
			name:  "UPDATE SET offers the target's columns",
			input: "UPDATE orders SET |",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "UPDATE WHERE offers the target's columns",
			input: "UPDATE orders SET amount = 1 WHERE |",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}},
		},
		{
			name:  "DELETE FROM offers tables",
			input: "DELETE FROM |",
			want:  []analysis.Candidate{{Text: "orders", Type: analysis.CandidateTable}},
		},
		{
			name:  "DELETE WHERE offers the target's columns",
			input: "DELETE FROM orders WHERE |",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "quoted column names are quoted",
			input: `SELECT | FROM "Order Items"`,
			want:  []analysis.Candidate{{Text: `"Item ID"`, Type: analysis.CandidateColumn}, {Text: `"Order ID"`, Type: analysis.CandidateColumn}},
		},
		{
			name:   "typed prefix filters objects",
			input:  "SELECT 1 FROM ord|",
			want:   []analysis.Candidate{{Text: "orders", Type: analysis.CandidateTable}, {Text: "orders_summary", Type: analysis.CandidateMaterializedView}},
			absent: []string{"events", "active_orders"},
		},
		{
			name:  "incomplete trailing clause still sees the FROM table",
			input: "SELECT | FROM orders WHERE",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}},
		},
		{
			name:   "hidden rowid is not offered unprompted",
			input:  "SELECT | FROM events_log",
			want:   []analysis.Candidate{{Text: "message", Type: analysis.CandidateColumn}},
			absent: []string{"rowid"},
		},
		{
			name:  "hidden rowid is offered once named",
			input: "SELECT row| FROM events_log",
			want:  []analysis.Candidate{{Text: "rowid", Type: analysis.CandidateColumn}},
		},
		{
			name:   "star in a CTE leaves out the hidden rowid",
			input:  "WITH l AS (SELECT * FROM events_log) SELECT l.r| FROM l",
			absent: []string{"rowid"},
		},
		{
			name:  "schema-qualified function",
			input: "SELECT public.Calc|() FROM orders",
			want:  []analysis.Candidate{{Text: `"CalculateTotal"`, Type: analysis.CandidateFunction}},
		},
		{
			name:  "pg_catalog-qualified built-in function",
			input: "SELECT pg_catalog.now| FROM orders",
			want:  []analysis.Candidate{{Text: "now()", Type: analysis.CandidateFunction}},
		},
		{
			name:   "pg_catalog-qualified call leaves out grammar special forms",
			input:  "SELECT pg_catalog.coa| FROM orders",
			absent: []string{"coalesce()", "coalesce", "COALESCE"},
		},
		{
			name:  "an unqualified call offers grammar special forms",
			input: "SELECT coa| FROM orders",
			want:  []analysis.Candidate{{Text: "coalesce()", Type: analysis.CandidateFunction}},
		},
		{
			name:   "pg_catalog-qualified type leaves out type keywords",
			input:  "SELECT amount::pg_catalog.IN| FROM orders",
			want:   []analysis.Candidate{{Text: "INT8", Type: analysis.CandidateType_}},
			absent: []string{"INT", "INTEGER"},
		},
		{
			name:  "schema-qualified type",
			input: "SELECT amount::public.st| FROM orders",
			want:  []analysis.Candidate{{Text: "status", Type: analysis.CandidateType_}},
		},
		{
			name:  "LATERAL subquery sees the FROM items before it",
			input: "SELECT * FROM orders o, LATERAL (SELECT o.| FROM analytics.events e) x",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "LATERAL join sees its left side",
			input: "SELECT * FROM orders o JOIN LATERAL (SELECT o.|) x ON true",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:   "a plain FROM subquery does not see the items before it",
			input:  "SELECT * FROM orders o, (SELECT o.|) x",
			absent: []string{"id", "amount"},
		},
		{
			name:  "a FROM subquery sees enclosing queries",
			input: "SELECT * FROM orders o WHERE EXISTS (SELECT * FROM (SELECT o.|) s)",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a partial alias list keeps the columns it does not rename",
			input: "SELECT t.| FROM orders AS t(order_id)",
			want:  []analysis.Candidate{{Text: "order_id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a partial CTE column list keeps the columns it does not rename",
			input: "WITH c(x) AS (SELECT id, amount FROM orders) SELECT c.| FROM c",
			want:  []analysis.Candidate{{Text: "x", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "ORDER BY offers output aliases",
			input: "SELECT amount AS total FROM orders ORDER BY tot|",
			want:  []analysis.Candidate{{Text: "total", Type: analysis.CandidateColumn}},
		},
		{
			name:  "GROUP BY offers output aliases",
			input: "SELECT amount AS total FROM orders GROUP BY tot|",
			want:  []analysis.Candidate{{Text: "total", Type: analysis.CandidateColumn}},
		},
		{
			name:  "an unaliased FROM subquery's columns are visible",
			input: "SELECT x| FROM (SELECT 1 AS x)",
			want:  []analysis.Candidate{{Text: "x", Type: analysis.CandidateColumn}},
		},
		{
			name:   "a table behind a pg_catalog relation of its name is qualified",
			input:  "SELECT * FROM pg_cl|",
			want:   []analysis.Candidate{{Text: "public.pg_class", Type: analysis.CandidateTable}},
			absent: []string{"pg_class"},
		},
		{
			name:   "an unqualified pg_catalog relation's name reads pg_catalog",
			input:  "SELECT mi| FROM pg_class",
			absent: []string{"mine"},
		},
		{
			name:  "a qualified name reads the user's table",
			input: "SELECT mi| FROM public.pg_class",
			want:  []analysis.Candidate{{Text: "mine", Type: analysis.CandidateColumn}},
		},
		{
			name:   "a type outside the search path is qualified",
			input:  "SELECT 1::lev|",
			want:   []analysis.Candidate{{Text: "analytics.level", Type: analysis.CandidateType_}},
			absent: []string{"level"},
		},
		{
			name:  "a type behind one of its name on the search path is qualified",
			input: "SELECT 1::sta|",
			want:  []analysis.Candidate{{Text: "status", Type: analysis.CandidateType_}, {Text: "analytics.status", Type: analysis.CandidateType_}},
		},
		{
			name:   "a function outside the search path is qualified",
			input:  "SELECT sco| FROM orders",
			want:   []analysis.Candidate{{Text: "analytics.score()", Type: analysis.CandidateFunction}},
			absent: []string{"score()"},
		},
		{
			name:  "a built-in hides a user function of its name",
			input: "SELECT now| FROM orders",
			want:  []analysis.Candidate{{Text: "now()", Type: analysis.CandidateFunction}, {Text: "public.now()", Type: analysis.CandidateFunction}},
		},
		{
			name:   "a call's name offers functions, not columns",
			input:  "SELECT am|() FROM orders",
			absent: []string{"amount"},
		},
		{
			name:   "USING merges its column in a CTE's star",
			input:  "WITH c(x, y, z) AS (SELECT * FROM orders a JOIN orders b USING (id)) SELECT c.| FROM c",
			want:   []analysis.Candidate{{Text: "x", Type: analysis.CandidateColumn}, {Text: "y", Type: analysis.CandidateColumn}, {Text: "z", Type: analysis.CandidateColumn}},
			absent: []string{"amount", "id"},
		},
		{
			name:   "NATURAL merges the common columns",
			input:  "WITH c(x, y) AS (SELECT * FROM orders a NATURAL JOIN active_orders b) SELECT c.| FROM c",
			want:   []analysis.Candidate{{Text: "x", Type: analysis.CandidateColumn}, {Text: "y", Type: analysis.CandidateColumn}},
			absent: []string{"id", "amount"},
		},
		{
			name:  "a USING join's sides keep their columns",
			input: "SELECT b.| FROM orders a JOIN orders b USING (id)",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:   "an ON condition does not see later FROM items",
			input:  "SELECT * FROM orders a JOIN orders b ON e.ev| = a.id, analytics.events e",
			absent: []string{"event_id"},
		},
		{
			name:   "a later FROM item does not hide an enclosing alias in ON",
			input:  "SELECT (SELECT 1 FROM orders a JOIN orders b ON o.am| = a.id, analytics.events o) FROM orders o",
			want:   []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
			absent: []string{"event_id"},
		},
		{
			name:  "DISTINCT ON offers output aliases",
			input: "SELECT DISTINCT ON (tot|) amount AS total FROM orders",
			want:  []analysis.Candidate{{Text: "total", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a database-qualified table resolves in public",
			input: "SELECT o.| FROM db.orders AS o",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a three-part table name resolves",
			input: "SELECT o.| FROM db.analytics.events AS o",
			want:  []analysis.Candidate{{Text: "event_id", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a schema-qualified column matches a database-qualified table",
			input: "SELECT public.orders.am| FROM db.orders",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a database-qualified table's indexes",
			input: "SELECT * FROM db.orders@ord|",
			want:  []analysis.Candidate{{Text: "orders_amount_idx", Type: analysis.CandidateIndex}},
		},
		{
			name:  "a quoted alias does not hide an unquoted one",
			input: `SELECT (SELECT o.am| FROM analytics.events AS "O") FROM orders AS o`,
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:   "a quoted qualifier names only its quoted alias",
			input:  `SELECT "O".am| FROM orders AS o`,
			absent: []string{"amount"},
		},
		{
			name:   "WHERE does not offer output aliases",
			input:  "SELECT amount AS total FROM orders WHERE tot|",
			absent: []string{"total"},
		},
		{
			name:   "a nested CTE is not visible outside its query",
			input:  "WITH q AS (WITH hidden AS (SELECT 1) SELECT * FROM hidden) SELECT * FROM hi|",
			absent: []string{"hidden"},
		},
		{
			name:  "a nested CTE is visible inside its query",
			input: "WITH q AS (WITH hidden AS (SELECT 1) SELECT * FROM hi|) SELECT 1",
			want:  []analysis.Candidate{{Text: "hidden", Type: analysis.CandidateTable}},
		},
		{
			name:  "unaliased expressions take CockroachDB's column names",
			input: "WITH c AS (SELECT count(*), 1 + 1, amount::INT8 FROM orders) SELECT c.| FROM c",
			want:  []analysis.Candidate{{Text: "count", Type: analysis.CandidateColumn}, {Text: `"?column?"`, Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "an aliased parenthesized join offers both tables' columns",
			input: "SELECT j.| FROM (orders o JOIN analytics.events e ON true) AS j",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}, {Text: "event_id", Type: analysis.CandidateColumn}},
		},
		{
			name:  "an unaliased parenthesized join keeps its tables' names",
			input: "SELECT e.| FROM (orders o JOIN analytics.events e ON o.id = e.event_id)",
			want:  []analysis.Candidate{{Text: "event_id", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a parenthesized join's ON sees both tables",
			input: "SELECT * FROM (orders o JOIN analytics.events e ON e.|) AS j",
			want:  []analysis.Candidate{{Text: "event_id", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a DELETE CTE takes its RETURNING columns",
			input: "WITH d AS (DELETE FROM orders RETURNING id, amount AS total) SELECT d.| FROM d",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "total", Type: analysis.CandidateColumn}},
		},
		{
			name:  "an INSERT CTE expands RETURNING *",
			input: "WITH i AS (INSERT INTO orders VALUES (1, 2) RETURNING *) SELECT i.| FROM i",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}, {Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "an UPDATE statement source takes its RETURNING columns",
			input: "SELECT u.| FROM [UPDATE orders SET amount = 1 RETURNING id] AS u",
			want:  []analysis.Candidate{{Text: "id", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a named window sees the query's sources",
			input: "WITH c AS (SELECT amount AS total FROM orders) SELECT sum(total) OVER w FROM c WINDOW w AS (ORDER BY c.to|)",
			want:  []analysis.Candidate{{Text: "total", Type: analysis.CandidateColumn}},
		},
		{
			name:  "a named window's partition sees the query's sources",
			input: "SELECT rank() OVER w FROM orders WINDOW w AS (PARTITION BY am|)",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "an inline window sees the query's sources",
			input: "SELECT rank() OVER (ORDER BY am|) FROM orders",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "an ON CONFLICT arbiter predicate sees the target",
			input: "INSERT INTO orders VALUES (1) ON CONFLICT (id) WHERE am| DO NOTHING",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "user-defined types are quoted",
			input: "SELECT 1::Ord|",
			want:  []analysis.Candidate{{Text: `"OrderStatus"`, Type: analysis.CandidateType_}},
		},
		{
			name:   "a new alias offers no objects",
			input:  "SELECT * FROM orders AS |",
			absent: []string{"orders", "id"},
		},
	}

	request := testRequest()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := completeAt(t, request, tc.input)
			for _, w := range tc.want {
				require.Truef(t, has(got, w.Text, w.Type), "missing %v in %v", w, got)
			}
			for _, a := range tc.absent {
				require.Falsef(t, hasText(got, a), "unexpected %q in %v", a, got)
			}
		})
	}
}

func TestEngineCompleteCockroachDBSyntax(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   []analysis.Candidate
		absent []string
	}{
		{
			name:  "UPSERT starts a statement",
			input: "UPS|",
			want:  []analysis.Candidate{{Text: "UPSERT", Type: analysis.CandidateKeyword}},
		},
		{
			name:  "UPSERT INTO offers tables",
			input: "UPSERT INTO |",
			want:  []analysis.Candidate{{Text: "orders", Type: analysis.CandidateTable}},
		},
		{
			name:  "UPSERT column list offers the target's columns",
			input: "UPSERT INTO orders (|) VALUES (1)",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "AS OF SYSTEM TIME",
			input: "SELECT * FROM orders AS OF |",
			want:  []analysis.Candidate{{Text: "SYSTEM", Type: analysis.CandidateKeyword}},
		},
		{
			name:  "index hint offers the table's indexes",
			input: "SELECT * FROM orders@|",
			want:  []analysis.Candidate{{Text: "orders_pkey", Type: analysis.CandidateIndex}, {Text: "orders_amount_idx", Type: analysis.CandidateIndex}},
		},
		{
			name:  "aliased index hint",
			input: "SELECT o.id FROM orders@ord| AS o",
			want:  []analysis.Candidate{{Text: "orders_amount_idx", Type: analysis.CandidateIndex}},
		},
		{
			name:  "ALTER TABLE offers CockroachDB's commands",
			input: "ALTER TABLE orders |",
			want: []analysis.Candidate{
				{Text: "CONFIGURE", Type: analysis.CandidateKeyword},
				{Text: "SCATTER", Type: analysis.CandidateKeyword},
				{Text: "SPLIT", Type: analysis.CandidateKeyword},
				{Text: "UNSPLIT", Type: analysis.CandidateKeyword},
			},
		},
		{
			name:  "CONFIGURE ZONE",
			input: "ALTER TABLE orders CONFIGURE |",
			want:  []analysis.Candidate{{Text: "ZONE", Type: analysis.CandidateKeyword}},
		},
		{
			name:  "SHOW RANGES",
			input: "SHOW RAN|",
			want:  []analysis.Candidate{{Text: "RANGES", Type: analysis.CandidateKeyword}},
		},
		{
			name:  "SHOW RANGES FROM TABLE offers tables",
			input: "SHOW RANGES FROM TABLE |",
			want:  []analysis.Candidate{{Text: "orders", Type: analysis.CandidateTable}},
		},
		{
			name:  "SHOW COLUMNS FROM offers tables",
			input: "SHOW COLUMNS FROM |",
			want:  []analysis.Candidate{{Text: "orders", Type: analysis.CandidateTable}},
		},
		{
			name:  "CREATE TABLE offers IF",
			input: "CREATE TABLE |",
			want:  []analysis.Candidate{{Text: "IF", Type: analysis.CandidateKeyword}},
		},
		{
			name:   "keywords used only as names are not offered",
			input:  "SELECT * FROM orders WHERE |",
			want:   []analysis.Candidate{{Text: "NOT", Type: analysis.CandidateKeyword}, {Text: "EXISTS", Type: analysis.CandidateKeyword}},
			absent: []string{"ABORT", "ZONE"},
		},
		{
			name:  "lookahead keywords: NOT before IN",
			input: "SELECT * FROM orders WHERE id |",
			want:  []analysis.Candidate{{Text: "NOT", Type: analysis.CandidateKeyword}, {Text: "IN", Type: analysis.CandidateKeyword}},
		},
		{
			name:  "CREATE INDEX column list offers the table's columns",
			input: "CREATE INDEX ON orders (|)",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "ALTER TABLE DROP COLUMN offers the table's columns",
			input: "ALTER TABLE orders DROP COLUMN |",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "computed column sees the declared columns",
			input: "CREATE TABLE t (amount INT, doubled INT AS (am| * 2) STORED)",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "CHECK sees the declared columns",
			input: "CREATE TABLE t (amount INT, CHECK (t.am| > 0))",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:   "DEFAULT sees no column",
			input:  "CREATE TABLE t (amount INT, d INT DEFAULT am|)",
			absent: []string{"amount"},
		},
		{
			name:   "SET DEFAULT sees no column",
			input:  "ALTER TABLE orders ALTER COLUMN id SET DEFAULT am|",
			absent: []string{"amount"},
		},
		{
			name:  "unfinished RENAME COLUMN offers the table's columns",
			input: "ALTER TABLE orders RENAME COLUMN am|",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "unfinished DROP COLUMN offers the table's columns",
			input: "ALTER TABLE orders DROP COLUMN am|",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "unfinished ALTER COLUMN offers the table's columns",
			input: "ALTER TABLE orders ALTER COLUMN am|",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "unfinished CREATE INDEX column list offers the table's columns",
			input: "CREATE INDEX ON orders (am|",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "unfinished STORING offers the table's columns",
			input: "CREATE INDEX ON orders (id) STORING (am|",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "unfinished COMMENT ON COLUMN offers the table's columns",
			input: "COMMENT ON COLUMN orders.am|",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "unfinished INSERT column list offers the table's columns",
			input: "INSERT INTO orders (am|",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "unfinished UPDATE SET offers the table's columns",
			input: "UPDATE orders SET am|",
			want:  []analysis.Candidate{{Text: "amount", Type: analysis.CandidateColumn}},
		},
		{
			name:  "statement source",
			input: "SELECT * FROM [SHOW COLUMNS FROM |]",
			want:  []analysis.Candidate{{Text: "orders", Type: analysis.CandidateTable}},
		},
	}

	request := testRequest()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := completeAt(t, request, tc.input)
			for _, w := range tc.want {
				require.Truef(t, has(got, w.Text, w.Type), "missing %v in %v", w, got)
			}
			for _, a := range tc.absent {
				require.Falsef(t, hasText(got, a), "unexpected %q in %v", a, got)
			}
		})
	}
}

// TestEngineCompleteKeywordSets pins the keywords offered at the table and
// expression positions users type most. A keyword the grammar only reads as
// a name or a function call there is not offered as a keyword.
func TestEngineCompleteKeywordSets(t *testing.T) {
	keywords := func(cands []analysis.Candidate) []string {
		var out []string
		for _, c := range cands {
			if c.Type == analysis.CandidateKeyword {
				out = append(out, c.Text)
			}
		}
		return out
	}
	request := testRequest()
	require.Equal(t, []string{"LATERAL", "ONLY", "ROWS"}, keywords(completeAt(t, request, "SELECT * FROM |")))
	require.Equal(t, []string{
		"ARRAY", "CASE", "CURRENT_CATALOG", "CURRENT_ROLE", "DEFAULT", "EXISTS", "FALSE", "NOT", "NULL", "TRUE", "USER",
	}, keywords(completeAt(t, request, "SELECT * FROM orders WHERE |")))
	// After a bare SELECT the target list may still be empty, so clause
	// keywords parse too (SELECT FROM t, SELECT WHERE true).
	require.Equal(t, []string{
		"ALL", "ARRAY", "CASE", "CURRENT_CATALOG", "CURRENT_ROLE", "DEFAULT", "DISTINCT", "EXCEPT", "EXISTS",
		"FALSE", "FETCH", "FOR", "FROM", "GROUP", "HAVING", "INTERSECT", "LIMIT", "NOT", "NULL", "OFFSET",
		"ORDER", "TRUE", "UNION", "USER", "WHERE", "WINDOW",
	}, keywords(completeAt(t, request, "SELECT |")))

	for _, input := range []string{"SELECT * FROM |", "SELECT |", "SELECT * FROM orders WHERE |", "SELECT * FROM orders o JOIN analytics.events e ON |"} {
		got := keywords(completeAt(t, request, input))
		for _, noise := range []string{"JOIN", "CROSS", "LEFT", "INNER", "CAST", "BIGINT", "INT", "STRING", "IS", "LIKE", "BETWEEN", "AUTHORIZATION", "COLLATION", "WORK", "VALUES", "CURRENT_DATE", "SUBSTRING", "COALESCE"} {
			require.NotContainsf(t, got, noise, "%s", input)
		}
	}
}

func TestEngineCompleteFunctionForms(t *testing.T) {
	request := testRequest()
	got := completeAt(t, request, "SELECT sub|")
	require.True(t, has(got, "substring()", analysis.CandidateFunction), "got %v", got)
	require.False(t, hasText(got, "SUBSTRING"), "got %v", got)
	require.False(t, hasText(got, `"substring"()`), "got %v", got)

	// CockroachDB, unlike PostgreSQL, takes session_user() as a call; the
	// pinned server answers it.
	got = completeAt(t, request, "SELECT sess|")
	require.Equal(t, []analysis.Candidate{{Text: "session_user()", Type: analysis.CandidateFunction}}, got)

	got = completeAt(t, request, "SELECT coal|")
	require.Equal(t, []analysis.Candidate{{Text: "coalesce()", Type: analysis.CandidateFunction}}, got)

	got = completeAt(t, request, "SELECT current_d|")
	require.True(t, has(got, "current_date()", analysis.CandidateFunction), "got %v", got)
	require.False(t, has(got, "CURRENT_DATE", analysis.CandidateKeyword), "got %v", got)

	got = completeAt(t, request, "SELECT substr|ing('abc', 2)")
	require.True(t, has(got, "substring", analysis.CandidateFunction), "got %v", got)

	// Functions are not offered where a table name goes.
	got = completeAt(t, request, "SELECT * FROM cur|")
	require.Empty(t, got)

	// A user function named by a reserved keyword is quoted.
	meta := testMetadata()
	meta.Schemas[0].Functions = append(meta.Schemas[0].Functions, &metadatapb.FunctionMetadata{Name: "order"})
	orderRequest := completionRequest(meta)
	got = completeAt(t, orderRequest, "SELECT ord| FROM orders")
	require.True(t, has(got, `"order"()`, analysis.CandidateFunction), "got %v", got)
}

func TestEngineCompleteBuiltins(t *testing.T) {
	request := testRequest()
	for _, tc := range []struct {
		input  string
		want   []analysis.Candidate
		absent []string
	}{
		{input: "SELECT gen_random_u| FROM orders", want: []analysis.Candidate{{Text: "gen_random_uuid()", Type: analysis.CandidateFunction}}},
		{input: "SELECT * FROM orders WHERE amount > now|", want: []analysis.Candidate{{Text: "now()", Type: analysis.CandidateFunction}}},
		{input: "SELECT now|() FROM orders", want: []analysis.Candidate{{Text: "now", Type: analysis.CandidateFunction}}},
		{input: "SELECT o.now| FROM orders o", absent: []string{"now", "now()"}},
		{input: "CREATE TABLE t (a |", want: []analysis.Candidate{{Text: "INT8", Type: analysis.CandidateType_}, {Text: "JSONB", Type: analysis.CandidateType_}, {Text: "UUID", Type: analysis.CandidateType_}, {Text: "STRING", Type: analysis.CandidateType_}, {Text: "TIMESTAMPTZ", Type: analysis.CandidateType_}, {Text: "BYTES", Type: analysis.CandidateType_}, {Text: "status", Type: analysis.CandidateType_}}},
		{input: "CREATE TABLE t (a JS|", want: []analysis.Candidate{{Text: "JSONB", Type: analysis.CandidateType_}}, absent: []string{"orders"}},
		{input: "SELECT CAST(amount AS |) FROM orders", want: []analysis.Candidate{{Text: "DECIMAL", Type: analysis.CandidateType_}}, absent: []string{"orders", "amount"}},
		{input: "SELECT amount::ST| FROM orders", want: []analysis.Candidate{{Text: "STRING", Type: analysis.CandidateType_}}},
		{input: "ALTER TABLE orders ADD COLUMN note |", want: []analysis.Candidate{{Text: "STRING", Type: analysis.CandidateType_}}},
		{input: "ALTER TABLE orders ALTER COLUMN amount TYPE |", want: []analysis.Candidate{{Text: "FLOAT8", Type: analysis.CandidateType_}}},
	} {
		got := completeAt(t, request, tc.input)
		for _, w := range tc.want {
			require.Truef(t, has(got, w.Text, w.Type), "%s: missing %v in %v", tc.input, w, got)
		}
		for _, a := range tc.absent {
			require.Falsef(t, hasText(got, a), "%s: unexpected %q in %v", tc.input, a, got)
		}
		// A type keyword is offered once, as a type.
		require.Falsef(t, has(got, "STRING", analysis.CandidateKeyword) && has(got, "STRING", analysis.CandidateType_), "%s: STRING twice", tc.input)
	}
}

func TestEngineCompleteBudget(t *testing.T) {
	// A long sum collapses into nothing shorter, so probing every keyword
	// after it takes seconds. Cut short by the budget, completion returns
	// fewer keywords, and the columns still.
	stmt := "SELECT * FROM orders WHERE amount = 0" + strings.Repeat(" + 1", 4000) + " AND "
	countKeywords := func(cands []analysis.Candidate) int {
		n := 0
		for _, c := range cands {
			if c.Type == analysis.CandidateKeyword {
				n++
			}
		}
		return n
	}
	keywordCache.reset()
	all := Engine.Complete(context.Background(), testRequest(), stmt, 1, len(stmt))

	withBudget(t, time.Millisecond)
	keywordCache.reset()
	got := Engine.Complete(context.Background(), testRequest(), stmt, 1, len(stmt))
	require.True(t, has(got, "amount", analysis.CandidateColumn), "got %v", got)
	require.Less(t, countKeywords(got), countKeywords(all))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got = Engine.Complete(ctx, testRequest(), "SELECT * FROM orders WHERE ", 1, 27)
	require.True(t, has(got, "amount", analysis.CandidateColumn), "got %v", got)
}

func TestEngineCompleteNestedCTEsAreLinear(t *testing.T) {
	// Each level hides the one below behind a CTE; walking a body more than
	// once per level would double the work with every level.
	query := "SELECT id AS n FROM orders"
	for range 30 {
		query = "WITH c AS (" + query + ") SELECT n FROM c"
	}
	stmt := "WITH c AS (" + query + ") SELECT c.| FROM c"
	// A walk that doubles per level runs out of a second long before it
	// reaches the outer query; a linear one takes about a millisecond.
	withBudget(t, time.Second)
	keywordCache.reset()
	got := completeAt(t, testRequest(), stmt)
	require.True(t, has(got, "n", analysis.CandidateColumn), "got %v", got)
}

// withBudget sets completionBudget for the rest of the test.
func withBudget(t *testing.T, budget time.Duration) {
	saved := completionBudget
	completionBudget = budget
	t.Cleanup(func() { completionBudget = saved })
}

func TestEngineCompleteNothingToComplete(t *testing.T) {
	request := testRequest()
	for _, input := range []string{
		"SELECT 'ord|",
		"SELECT 1 -- comment |",
		"SELECT 1 /* open |",
	} {
		require.Empty(t, completeAt(t, request, input), input)
	}
}

// benchStatements builds statements of about size bytes, each with a caret
// in the middle and one at the end: a long select list, which keyword
// probing collapses, and a long WHERE conjunction, which it cannot.
func benchStatements(size int) []benchCase {
	var list strings.Builder
	list.WriteString("SELECT ")
	i := 0
	for list.Len() < size/2 {
		fmt.Fprintf(&list, "o.amount + %d AS a%d, ", i, i)
		i++
	}
	listMid := list.Len()
	for list.Len() < size-120 {
		fmt.Fprintf(&list, "o.id * %d AS b%d, ", i, i)
		i++
	}
	list.WriteString("1 FROM orders AS o JOIN analytics.events AS e ON o.id = e.event_id WHERE o.amount > 0 AND ")

	var where strings.Builder
	where.WriteString("SELECT o.id FROM orders AS o JOIN analytics.events AS e ON o.id = e.event_id WHERE ")
	i = 0
	for where.Len() < size/2 {
		fmt.Fprintf(&where, "o.amount > %d AND ", i)
		i++
	}
	whereMid := where.Len()
	for where.Len() < size {
		fmt.Fprintf(&where, "e.event_id <> %d AND ", i)
		i++
	}
	return []benchCase{
		{"list/mid", list.String(), listMid},
		{"list/end", list.String(), list.Len()},
		{"where/mid", where.String(), whereMid},
		{"where/end", where.String(), where.Len()},
	}
}

type benchCase struct {
	name string
	stmt string
	pos  int
}

// BenchmarkEngineComplete measures a first keystroke: the keyword cache is
// emptied before every completion.
func BenchmarkEngineComplete(b *testing.B) {
	request := testRequest()
	for _, size := range []int{2 << 10, 11 << 10} {
		for _, bc := range benchStatements(size) {
			b.Run(fmt.Sprintf("%dB/%s", size, bc.name), func(b *testing.B) {
				for b.Loop() {
					keywordCache.reset()
					got := Engine.Complete(context.Background(), request, bc.stmt, 1, bc.pos)
					if len(got) == 0 {
						b.Fatal("no candidates")
					}
				}
			})
		}
	}
}
