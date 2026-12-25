package completion

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/cputime"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/parser"
)

func catchCaretUTF16(t *testing.T, input string) (string, int, int) {
	t.Helper()
	line := 1
	col := 0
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

func hasSessionCandidate(cands []analysis.Candidate, text string, typ analysis.CandidateType) bool {
	for _, c := range cands {
		if c.Text == text && c.Type == typ {
			return true
		}
	}
	return false
}

func pgTestMetadata() *metadatapb.DatabaseSchemaMetadata {
	return &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "orders",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "amount", Type: "numeric"},
						},
					},
					{
						Name: "order",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
						},
					},
					{
						Name: "Order Items",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "Item ID", Type: "bigint"},
							{Name: "Order ID", Type: "integer"},
						},
					},
					{
						Name: "my-table",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "col1", Type: "integer"},
						},
					},
				},
				ExternalTables: []*metadatapb.ExternalTableMetadata{
					{
						Name: "spectrum_orders",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "external_id", Type: "varchar"},
						},
					},
				},
				Views: []*metadatapb.ViewMetadata{
					{
						Name: "active_orders",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
							{Name: "amount", Type: "numeric"},
						},
					},
				},
				MaterializedViews: []*metadatapb.MaterializedViewMetadata{
					{Name: "orders_summary", Definition: "SELECT id, amount FROM orders"},
				},
				Sequences: []*metadatapb.SequenceMetadata{
					{Name: "order_seq"},
				},
				Functions: []*metadatapb.FunctionMetadata{
					{Name: "CalculateTotal", Definition: "CREATE FUNCTION public.\"CalculateTotal\"() RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$"},
				},
			},
			{
				Name: "analytics",
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "events",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "event_id", Type: "bigint"},
						},
					},
				},
			},
		},
	}
}

func pgCompletionRequest() analysis.CompletionRequest {
	meta := pgTestMetadata()
	return analysis.CompletionRequest{
		DefaultDatabase: "db",
		DefaultSchema:   "public",
		Catalog: analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
			return &analysis.Database{Name: "db", Metadata: meta}, nil
		}},
	}
}

func TestCaretInsideDoubleQuotes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "unquoted", input: "SELECT * FROM ord|", want: false},
		{name: "inside double quotes", input: `SELECT * FROM "ord|"`, want: true},
		{name: "after closed double quotes", input: `SELECT * FROM "ord"|`, want: false},
		{name: "quote inside comment", input: `SELECT * FROM /* " */ |`, want: false},
		{name: "quote inside dollar-quoted string", input: `SELECT $tag$"$tag$, | FROM orders`, want: false},
		{name: "quote inside single-quoted string", input: `SELECT '"' , | FROM orders`, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stmt, line, col := catchCaretUTF16(t, tc.input)
			pos := analysis.CaretOffset(stmt, line, col)
			require.Equal(t, tc.want, caretInsideDoubleQuotes(stmt, pos))
		})
	}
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

	require.Equal(t, "order", quoteIdentifierIfNeeded("order", true))
	require.Equal(t, `a""b`, quoteIdentifierIfNeeded(`a"b`, true))
}

// TestQuoteIdentifierIfNeededQuotesKeywords holds completion to the keywords
// quote_identifier quotes, every one but the unreserved: a type_func_name
// keyword such as left is no table name unquoted (SELECT * FROM left is a
// syntax error), nor a col_name keyword such as between a function name.
// pg/catalog's TestQuoteIdentifierMatchesPostgres holds the same rule to the
// server's quote_ident, and TestKeywordsMatchKwlist the categories to
// kwlist.h.
func TestQuoteIdentifierIfNeededQuotesKeywords(t *testing.T) {
	for _, kw := range parser.Keywords {
		want := kw.Name
		if kw.Category != parser.UnreservedKeyword {
			want = `"` + kw.Name + `"`
		}
		require.Equal(t, want, quoteIdentifierIfNeeded(kw.Name, false), "keyword %s", kw.Name)
	}
	require.Equal(t, `"system_user"`, quoteIdentifierIfNeeded("system_user", false))
	require.Equal(t, `"left"`, quoteIdentifierIfNeeded("left", false))
	require.Equal(t, `"between"`, quoteIdentifierIfNeeded("between", false))
	require.Equal(t, "name", quoteIdentifierIfNeeded("name", false))
}

func TestEngineComplete_QuotingSequencesAndSearchPath(t *testing.T) {
	request := pgCompletionRequest()

	stmt, line, col := catchCaretUTF16(t, "SELECT 1 FROM |")
	got := Engine.Complete(context.Background(), request, stmt, line, col)
	require.True(t, hasSessionCandidate(got, "public", analysis.CandidateSchema), "got %v", got)
	require.True(t, hasSessionCandidate(got, "analytics", analysis.CandidateSchema), "got %v", got)
	require.True(t, hasSessionCandidate(got, "orders", analysis.CandidateTable), "got %v", got)
	require.True(t, hasSessionCandidate(got, `"order"`, analysis.CandidateTable), "got %v", got)
	require.True(t, hasSessionCandidate(got, `"Order Items"`, analysis.CandidateTable), "got %v", got)
	require.True(t, hasSessionCandidate(got, `"my-table"`, analysis.CandidateTable), "got %v", got)
	require.True(t, hasSessionCandidate(got, "active_orders", analysis.CandidateView), "got %v", got)
	require.True(t, hasSessionCandidate(got, "orders_summary", analysis.CandidateMaterializedView), "got %v", got)
	require.True(t, hasSessionCandidate(got, "order_seq", analysis.CandidateSequence), "got %v", got)
	require.True(t, slices.IsSortedFunc(got, compareSessionCandidates))

	// Inside double quotes, outer quotes are omitted.
	stmtQ, lineQ, colQ := catchCaretUTF16(t, `SELECT * FROM "ord|"`)
	gotQ := Engine.Complete(context.Background(), request, stmtQ, lineQ, colQ)
	require.True(t, hasSessionCandidate(gotQ, "order", analysis.CandidateTable), "got %v", gotQ)
	require.True(t, hasSessionCandidate(gotQ, "orders", analysis.CandidateTable), "got %v", gotQ)

	// Quote in comment or dollar-quoted string does not suppress quoting.
	stmtComment, lineCm, colCm := catchCaretUTF16(t, `SELECT * FROM /* " */ |`)
	gotCm := Engine.Complete(context.Background(), request, stmtComment, lineCm, colCm)
	require.True(t, hasSessionCandidate(gotCm, `"Order Items"`, analysis.CandidateTable), "got %v", gotCm)

	stmtDollar, lineD, colD := catchCaretUTF16(t, `SELECT $tag$"$tag$, | FROM "Order Items"`)
	gotD := Engine.Complete(context.Background(), request, stmtDollar, lineD, colD)
	require.True(t, hasSessionCandidate(gotD, `"Item ID"`, analysis.CandidateColumn), "got %v", gotD)

	// Non-public DefaultSchema is prepended to search_path.
	analyticsRequest := pgCompletionRequest()
	analyticsRequest.DefaultSchema = "analytics"
	stmtA, lineA, colA := catchCaretUTF16(t, "SELECT | FROM events")
	gotA := Engine.Complete(context.Background(), analyticsRequest, stmtA, lineA, colA)
	require.True(t, hasSessionCandidate(gotA, "event_id", analysis.CandidateColumn), "got %v", gotA)
}

func TestEngineComplete_StatementIsolationAndTrailingBrokenSQL(t *testing.T) {
	request := pgCompletionRequest()

	// Earlier statement does not leak columns.
	stmt, line, col := catchCaretUTF16(t, "SELECT * FROM orders; SELECT | FROM analytics.events")
	got := Engine.Complete(context.Background(), request, stmt, line, col)
	require.True(t, hasSessionCandidate(got, "event_id", analysis.CandidateColumn), "got %v", got)
	require.False(t, hasSessionCandidate(got, "amount", analysis.CandidateColumn), "got %v", got)

	// Caret immediately after semicolon begins a fresh statement.
	stmtSemi, lineS, colS := catchCaretUTF16(t, "SELECT * FROM orders;| SELECT 1")
	gotSemi := Engine.Complete(context.Background(), request, stmtSemi, lineS, colS)
	require.True(t, hasSessionCandidate(gotSemi, "SELECT", analysis.CandidateKeyword), "got %v", gotSemi)

	// Caret immediately after the final semicolon (no trailing space) starts an empty scope.
	stmtFinalSemi, lineFS, colFS := catchCaretUTF16(t, "SELECT 1;|")
	gotFinalSemi := Engine.Complete(context.Background(), request, stmtFinalSemi, lineFS, colFS)
	require.True(t, hasSessionCandidate(gotFinalSemi, "SELECT", analysis.CandidateKeyword), "got %v", gotFinalSemi)

	// Quoted user-defined functions are quoted before appending "()", and omit "()" in DDL contexts.
	require.Equal(t, `"CalculateTotal"()`, formatSessionCandidateText(analysis.Candidate{Text: "CalculateTotal", Type: analysis.CandidateFunction}, false, true))
	require.Equal(t, `"CalculateTotal"`, formatSessionCandidateText(analysis.Candidate{Text: "CalculateTotal", Type: analysis.CandidateFunction}, false, false))
	require.Equal(t, "CalculateTotal", formatSessionCandidateText(analysis.Candidate{Text: "CalculateTotal", Type: analysis.CandidateFunction}, true, true))
	require.Equal(t, "my_func()", formatSessionCandidateText(analysis.Candidate{Text: "my_func", Type: analysis.CandidateFunction}, false, true))

	// UTF-16 caret after emoji resolves columns accurately.
	stmtEmoji, lineE, colE := catchCaretUTF16(t, "SELECT '😀', | FROM orders")
	gotE := Engine.Complete(context.Background(), request, stmtEmoji, lineE, colE)
	require.True(t, hasSessionCandidate(gotE, "id", analysis.CandidateColumn), "got %v", gotE)
	require.True(t, hasSessionCandidate(gotE, "amount", analysis.CandidateColumn), "got %v", gotE)

	// Broken trailing statements must not stall completion.
	var sheet strings.Builder
	sheet.WriteString("SELECT  FROM orders JOIN analytics.events a2 ON orders.id = a2.event_id;\n")
	sheet.WriteString("SELEC broken FROM oops;\n")
	for i := range 2000 {
		fmt.Fprintf(&sheet, "SELECT col_a, col_b FROM table_%04d WHERE col_a = %d;\n", i, i)
	}
	var gotBig []analysis.Candidate
	cputime.Within(t, 2*time.Second, "completion", func() {
		gotBig = Engine.Complete(context.Background(), request, sheet.String(), 1, 7)
	})
	require.True(t, hasSessionCandidate(gotBig, "id", analysis.CandidateColumn), "got %v", gotBig)
	require.True(t, hasSessionCandidate(gotBig, "event_id", analysis.CandidateColumn), "got %v", gotBig)
}

func TestEngineComplete_NilOrFailedMetadata(t *testing.T) {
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
		stmt, line, col := catchCaretUTF16(t, "SELECT 1 FROM |")
		for _, c := range Engine.Complete(context.Background(), request, stmt, line, col) {
			require.NotContains(t, []analysis.CandidateType{
				analysis.CandidateSchema, analysis.CandidateTable, analysis.CandidateView,
				analysis.CandidateMaterializedView, analysis.CandidateColumn, analysis.CandidateSequence,
			}, c.Type)
		}

		// Statement-local scopes (CTEs and alias columns) remain available without metadata.
		stmtCTE, lineC, colC := catchCaretUTF16(t, "WITH c(x) AS (SELECT 1) SELECT | FROM c")
		gotCTE := Engine.Complete(context.Background(), request, stmtCTE, lineC, colC)
		require.True(t, hasSessionCandidate(gotCTE, "x", analysis.CandidateColumn), "got %v", gotCTE)

		stmtCTERel, lineR, colR := catchCaretUTF16(t, "WITH c(x) AS (SELECT 1) SELECT * FROM |")
		gotCTERel := Engine.Complete(context.Background(), request, stmtCTERel, lineR, colR)
		require.True(t, hasSessionCandidate(gotCTERel, "c", analysis.CandidateTable), "got %v", gotCTERel)
	}
}

func TestEngineComplete_MetadataCoverageMatrix(t *testing.T) {
	type wantSpec struct {
		text string
		typ  analysis.CandidateType
	}
	tests := []struct {
		name       string
		input      string
		want       []wantSpec
		absentText []string
	}{
		{
			name:  "FROM offers schemas and current-schema relations including foreign tables",
			input: "SELECT 1 FROM |",
			want: []wantSpec{
				{"public", analysis.CandidateSchema},
				{"analytics", analysis.CandidateSchema},
				{"orders", analysis.CandidateTable},
				{"spectrum_orders", analysis.CandidateTable},
				{"active_orders", analysis.CandidateView},
				{"orders_summary", analysis.CandidateMaterializedView},
				{"order_seq", analysis.CandidateSequence},
				{`"order"`, analysis.CandidateTable},
				{`"Order Items"`, analysis.CandidateTable},
				{`"my-table"`, analysis.CandidateTable},
			},
		},
		{
			name:       "schema-qualified FROM offers that schema's tables",
			input:      "SELECT 1 FROM analytics.|",
			want:       []wantSpec{{"events", analysis.CandidateTable}},
			absentText: []string{"orders", "active_orders"},
		},
		{
			name:  "projection offers table columns",
			input: "SELECT | FROM orders",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"amount", analysis.CandidateColumn}},
		},
		{
			name:  "WHERE offers table columns",
			input: "SELECT * FROM orders WHERE |",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"amount", analysis.CandidateColumn}},
		},
		{
			name:  "JOIN ON offers both sides' columns",
			input: "SELECT * FROM orders o JOIN analytics.events e ON |",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"event_id", analysis.CandidateColumn}},
		},
		{
			name:       "alias-qualified columns",
			input:      "SELECT o.| FROM orders AS o",
			want:       []wantSpec{{"id", analysis.CandidateColumn}, {"amount", analysis.CandidateColumn}},
			absentText: []string{"event_id"},
		},
		{
			name:  "dollar-signed qualifier columns",
			input: "SELECT t$1.| FROM orders AS t$1",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"amount", analysis.CandidateColumn}},
		},
		{
			name:       "schema table-qualified columns",
			input:      "SELECT events.| FROM analytics.events",
			want:       []wantSpec{{"event_id", analysis.CandidateColumn}},
			absentText: []string{"amount"},
		},
		{
			name:       "unknown qualifier does not broaden column scope",
			input:      "SELECT missing.| FROM orders",
			absentText: []string{"id", "amount", "event_id"},
		},
		{
			name:  "view columns are available",
			input: "SELECT | FROM active_orders",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"amount", analysis.CandidateColumn}},
		},
		{
			name:  "materialized view columns are available",
			input: "SELECT | FROM orders_summary",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"amount", analysis.CandidateColumn}},
		},
		{
			name:  "foreign table columns are available",
			input: "SELECT | FROM spectrum_orders",
			want:  []wantSpec{{"external_id", analysis.CandidateColumn}},
		},
		{
			name:  "CTE relation is offered after FROM",
			input: "WITH recent_orders AS (SELECT * FROM orders) SELECT * FROM |",
			want:  []wantSpec{{"recent_orders", analysis.CandidateTable}},
		},
		{
			name:  "CTE columns are offered in projection",
			input: "WITH recent_orders(id_alias, amount_alias) AS (SELECT id, amount FROM orders) SELECT | FROM recent_orders",
			want:  []wantSpec{{"id_alias", analysis.CandidateColumn}, {"amount_alias", analysis.CandidateColumn}},
		},
		{
			name:  "set-operation CTE infers output columns from left branch",
			input: "WITH combined AS (SELECT id, amount FROM orders UNION SELECT event_id, event_id FROM analytics.events) SELECT combined.| FROM combined",
			want:  []wantSpec{{"id", analysis.CandidateColumn}, {"amount", analysis.CandidateColumn}},
		},
		{
			name:  "INSERT INTO offers tables",
			input: "INSERT INTO |",
			want:  []wantSpec{{"orders", analysis.CandidateTable}, {"events", analysis.CandidateTable}},
		},
		{
			name:  "UPDATE table context offers tables",
			input: "UPDATE |",
			want:  []wantSpec{{"orders", analysis.CandidateTable}},
		},
		{
			name:  "DELETE FROM offers tables",
			input: "DELETE FROM |",
			want:  []wantSpec{{"orders", analysis.CandidateTable}},
		},
		{
			name:  "quoted column names are surfaced quoted",
			input: `SELECT | FROM "Order Items"`,
			want:  []wantSpec{{`"Item ID"`, analysis.CandidateColumn}, {`"Order ID"`, analysis.CandidateColumn}},
		},
		{
			name:       "typed prefix filters object candidates",
			input:      "SELECT 1 FROM ord|",
			want:       []wantSpec{{"orders", analysis.CandidateTable}, {"orders_summary", analysis.CandidateMaterializedView}},
			absentText: []string{"events", "active_orders"},
		},
	}

	request := pgCompletionRequest()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stmt, line, col := catchCaretUTF16(t, tc.input)
			got := Engine.Complete(context.Background(), request, stmt, line, col)
			for _, w := range tc.want {
				require.Truef(t, hasSessionCandidate(got, w.text, w.typ), "missing {%s, %v} in %v", w.text, w.typ, got)
			}
			for _, absent := range tc.absentText {
				for _, c := range got {
					require.NotEqualf(t, absent, c.Text, "unexpected %q in %v", absent, got)
				}
			}
		})
	}
}
