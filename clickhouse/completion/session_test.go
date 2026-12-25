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

func testRequest() analysis.CompletionRequest {
	dbs := map[string]*metadatapb.DatabaseSchemaMetadata{
		"db": {Name: "db", Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{
				{Name: "orders", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "UInt64"}, {Name: "user_id", Type: "UInt64"}, {Name: "amount", Type: "Decimal(18, 2)"}}},
				{Name: "users", Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "UInt64"}, {Name: "name", Type: "String"}}},
				{Name: "my-table", Columns: []*metadatapb.ColumnMetadata{{Name: "select", Type: "String"}}},
				{Name: "other", Columns: []*metadatapb.ColumnMetadata{{Name: "shadow", Type: "String"}}},
				{Name: `back\slash`},
			},
			Views:             []*metadatapb.ViewMetadata{{Name: "order_totals", Columns: []*metadatapb.ColumnMetadata{{Name: "total", Type: "Decimal(38, 2)"}}}},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "daily_orders"}},
		}}},
		"other": {Name: "other", Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{Name: "events", Columns: []*metadatapb.ColumnMetadata{{Name: "ts", Type: "DateTime"}}}},
		}}},
	}
	return analysis.CompletionRequest{
		DefaultDatabase: "db",
		Catalog: analysis.Catalog{
			GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
				if db, ok := dbs[name]; ok {
					return &analysis.Database{Name: name, Metadata: db}, nil
				}
				return nil, fmt.Errorf("database %q not found", name)
			},
			ListDatabaseNames: func(context.Context) ([]string, error) {
				return []string{"db", "other"}, nil
			},
		},
	}
}

func completeAt(t *testing.T, request analysis.CompletionRequest, input string) []analysis.Candidate {
	t.Helper()
	text, line, col := caret(t, input)
	return Engine.Complete(context.Background(), request, text, line, col)
}

// texts returns the candidates of type typ, in order.
func texts(cands []analysis.Candidate, typ analysis.CandidateType) []string {
	var out []string
	for _, c := range cands {
		if c.Type == typ {
			out = append(out, c.Text)
		}
	}
	return out
}

func TestCompleteSessionKeywords(t *testing.T) {
	request := testRequest()
	for _, tc := range []struct {
		input   string
		has     []string
		hasNone []string
	}{
		{input: "|", has: []string{"SELECT", "INSERT", "CREATE", "ALTER", "SYSTEM", "OPTIMIZE"}, hasNone: []string{"WHERE", "LIMIT"}},
		{input: "SEL|", has: []string{"SELECT"}, hasNone: []string{"INSERT"}},
		{input: "SELECT * FROM orders |", has: []string{"WHERE", "PREWHERE", "FINAL", "SAMPLE", "GROUP", "ORDER", "LIMIT", "SETTINGS", "FORMAT", "LEFT", "ARRAY", "JOIN"}, hasNone: []string{"SELECT", "VALUES"}},
		{input: "SELECT * FROM orders o LEFT |", has: []string{"JOIN", "OUTER", "ANY", "SEMI"}, hasNone: []string{"WHERE"}},
		{input: "SELECT a FROM t GROUP |", has: []string{"BY"}},
		{input: "CREATE |", has: []string{"TABLE", "VIEW", "MATERIALIZED", "DATABASE", "DICTIONARY", "FUNCTION", "USER"}},
		{input: "CREATE TABLE t (a UInt64) |", has: []string{"ENGINE", "AS", "COMMENT"}},
		{input: "ALTER TABLE t |", has: []string{"ADD", "DROP", "MODIFY", "UPDATE", "DELETE", "FREEZE"}},
		{input: "SYSTEM |", has: []string{"FLUSH", "RELOAD", "START", "STOP"}},
		{input: "SELECT count() OVER (ORDER BY a |", has: []string{"ROWS", "RANGE", "GROUPS"}},
		{input: "INSERT INTO t |", has: []string{"VALUES", "FORMAT", "SELECT", "SETTINGS"}},
		{input: "SELECT 1;\nSHOW |", has: []string{"TABLES", "DATABASES", "PROCESSLIST", "CREATE"}},
		{input: "SELECT 1; SEL|", has: []string{"SELECT"}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got := texts(completeAt(t, request, tc.input), analysis.CandidateKeyword)
			for _, kw := range tc.has {
				require.Contains(t, got, kw)
			}
			for _, kw := range tc.hasNone {
				require.NotContains(t, got, kw)
			}
		})
	}
}

func TestCompleteSessionNames(t *testing.T) {
	request := testRequest()
	for _, tc := range []struct {
		input string
		typ   analysis.CandidateType
		want  []string
	}{
		{input: "SELECT * FROM |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT * FROM |", typ: analysis.CandidateView, want: []string{"order_totals"}},
		{input: "SELECT * FROM |", typ: analysis.CandidateMaterializedView, want: []string{"daily_orders"}},
		{input: "SELECT * FROM |", typ: analysis.CandidateDatabase, want: []string{"db", "other"}},
		{input: "SELECT * FROM ord|", typ: analysis.CandidateTable, want: []string{"orders"}},
		{input: "SELECT * FROM my|", typ: analysis.CandidateTable, want: []string{"`my-table`"}},
		{input: "SELECT * FROM `my|", typ: analysis.CandidateTable, want: []string{"my-table"}},
		{input: "SELECT * FROM `back|", typ: analysis.CandidateTable, want: []string{`back\\slash`}},
		{input: "SELECT * FROM other.|", typ: analysis.CandidateColumn},
		{input: "SELECT other.| FROM other", typ: analysis.CandidateColumn, want: []string{"shadow"}},
		{input: "SELECT * FROM orders, |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT * FROM orders o, |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT * FROM orders ORDER BY id, |", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT * FROM orders ORDER BY id, |", typ: analysis.CandidateTable},
		{input: "SELECT user_id FROM orders GROUP BY user_id, |", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT * FROM other.|", typ: analysis.CandidateTable, want: []string{"events"}},
		{input: "INSERT INTO |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "OPTIMIZE TABLE u|", typ: analysis.CandidateTable, want: []string{"users"}},
		{input: "USE |", typ: analysis.CandidateDatabase, want: []string{"db", "other"}},
		{input: "SELECT | FROM orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT u| FROM orders", typ: analysis.CandidateColumn, want: []string{"user_id"}},
		{input: "SELECT * FROM orders WHERE a|", typ: analysis.CandidateColumn, want: []string{"amount"}},
		{input: "SELECT o.| FROM orders AS o JOIN users u ON o.id = u.id", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT u.| FROM orders AS o JOIN users u ON o.id = u.id", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "SELECT * FROM orders o JOIN users u ON o.id = u.|", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "SELECT orders.| FROM orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT e.| FROM other.events e", typ: analysis.CandidateColumn, want: []string{"ts"}},
		{input: "SELECT other.events.| FROM other.events", typ: analysis.CandidateColumn, want: []string{"ts"}},
		{input: "SELECT | FROM `my-table`", typ: analysis.CandidateColumn, want: []string{"select"}},
		{input: "SELECT * FROM orders WHERE id IN (SELECT | FROM users)", typ: analysis.CandidateColumn, want: []string{"amount", "id", "name", "user_id"}},
		{input: "SELECT * FROM orders o WHERE id IN (SELECT o.| FROM users o)", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "SELECT * FROM orders o WHERE id IN (SELECT o.id FROM users o) AND o.|", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT * FROM orders o WHERE id IN (SELECT id FROM users u WHERE u.id = o.|)", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT EXTRACT(DAY FROM |) FROM orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT EXTRACT(DAY FROM |) FROM orders", typ: analysis.CandidateTable},
		{input: "SELECT trim(BOTH 'x' FROM |) FROM users", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "SELECT * FROM (SELECT * FROM |)", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT id FROM orders o UNION ALL SELECT o.| FROM users o", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "SELECT o.| FROM orders o UNION ALL SELECT id FROM users o", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT | FROM orders EXCEPT SELECT id FROM users", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT * EXCEPT (id) FROM orders WHERE |", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT | FROM orders FINAL, users", typ: analysis.CandidateColumn, want: []string{"amount", "id", "name", "user_id"}},
		{input: "SELECT | FROM orders SAMPLE 1/10 OFFSET 1/2, users", typ: analysis.CandidateColumn, want: []string{"amount", "id", "name", "user_id"}},
		{input: "SELECT * FROM orders FINAL, |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT * FROM orders o SAMPLE 0.1, |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "ALTER TABLE orders UPDATE |", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "ALTER TABLE orders UPDATE |", typ: analysis.CandidateTable},
		{input: "UPDATE |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "UPDATE orders SET | = 1", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT | FROM (orders o INNER JOIN users u ON o.user_id = u.id)", typ: analysis.CandidateColumn, want: []string{"amount", "id", "name", "user_id"}},
		{input: "SELECT u.| FROM (orders o INNER JOIN users u ON o.user_id = u.id)", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "SELECT count(|) FROM orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT |, union FROM orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT |, intersect FROM orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "(SELECT id FROM orders o) UNION ALL (SELECT o.| FROM users o)", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "SELECT | FROM numbers(10), orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT | FROM (SELECT 1) AS x, orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT * FROM numbers(10) n, |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT * FROM orders WHERE id IN (1, |)", typ: analysis.CandidateTable},
		{input: "SELECT * FROM orders ARRAY JOIN |", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT * FROM orders LEFT ARRAY JOIN |", typ: analysis.CandidateTable},
		{input: "SELECT * FROM orders ARRAY JOIN [1] AS x JOIN users u ON u.|", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "WITH users AS (SELECT 1 AS one) SELECT | FROM users", typ: analysis.CandidateColumn},
		{input: "WITH users AS (SELECT 1 AS one) SELECT users.| FROM users", typ: analysis.CandidateColumn},
		{input: "WITH recent AS (SELECT amount FROM orders) SELECT | FROM recent, users", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "WITH 1 AS users SELECT | FROM users", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "SELECT | FROM users WHERE id IN (WITH users AS (SELECT 1 AS id) SELECT id FROM users)", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		// The inner users is the WITH query; the outer table's columns are
		// still there for a correlated reference.
		{input: "SELECT * FROM users WHERE id IN (WITH users AS (SELECT 1 AS id) SELECT | FROM users)", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "SELECT * FROM orders WHERE id IN (WITH users AS (SELECT 1 AS id) SELECT users.| FROM users)", typ: analysis.CandidateColumn},
		{input: "SELECT | FROM orders CROSS JOIN users, other.events", typ: analysis.CandidateColumn, want: []string{"amount", "id", "name", "ts", "user_id"}},
		{input: "SELECT * FROM orders CROSS JOIN users, |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT * FROM orders o JOIN users u ON o.id = u.id, |", typ: analysis.CandidateTable},
		{input: "INSERT INTO orders SELECT | FROM users", typ: analysis.CandidateColumn, want: []string{"id", "name"}},
		{input: "INSERT INTO orders (|) SELECT id FROM users", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "INSERT INTO orders (|", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT | FROM system.settings, orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "SELECT * FROM system.settings, |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT | FROM settings, orders", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "DROP TABLE IF EXISTS |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "DROP DATABASE IF EXISTS |", typ: analysis.CandidateDatabase, want: []string{"db", "other"}},
		{input: "CREATE TABLE IF NOT EXISTS |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "ALTER TABLE IF EXISTS orders UPDATE amount = 0 WHERE |", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
		{input: "DROP VIEW |", typ: analysis.CandidateView, want: []string{"order_totals"}},
		{input: "DETACH VIEW IF EXISTS |", typ: analysis.CandidateView, want: []string{"order_totals"}},
		{input: "DROP MATERIALIZED VIEW |", typ: analysis.CandidateMaterializedView, want: []string{"daily_orders"}},
		{input: "SELECT | FROM (orders, users)", typ: analysis.CandidateColumn, want: []string{"amount", "id", "name", "user_id"}},
		{input: "SELECT * FROM (orders, |)", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT | FROM orders JOIN users USING (id), other.events", typ: analysis.CandidateColumn, want: []string{"amount", "id", "name", "ts", "user_id"}},
		{input: "SELECT * FROM orders JOIN users USING (id), |", typ: analysis.CandidateTable, want: []string{"`back\\\\slash`", "`my-table`", "orders", "other", "users"}},
		{input: "SELECT * FROM orders JOIN users USING (id, |)", typ: analysis.CandidateTable},
		{input: "SELECT * FROM numbers(1, |)", typ: analysis.CandidateTable},
		{input: "ALTER TABLE orders UPDATE amount = 0 WHERE |", typ: analysis.CandidateColumn, want: []string{"amount", "id", "user_id"}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			require.Equal(t, tc.want, texts(completeAt(t, request, tc.input), tc.typ))
		})
	}
}

func TestCompleteSessionQualifiedHasNoKeywords(t *testing.T) {
	got := completeAt(t, testRequest(), "SELECT * FROM other.|")
	require.Empty(t, texts(got, analysis.CandidateKeyword))
}

func TestCompleteSessionNothingToComplete(t *testing.T) {
	request := testRequest()
	for _, input := range []string{
		"SELECT 'ord|",
		"SELECT 1 -- comment |",
		"SELECT 1 # comment |",
		"SELECT 1 /* open |",
	} {
		require.Empty(t, completeAt(t, request, input), input)
	}
}

func TestCompleteSessionWithoutMetadata(t *testing.T) {
	failing := analysis.CompletionRequest{
		DefaultDatabase: "db",
		Catalog: analysis.Catalog{
			GetDatabase: func(context.Context, string) (*analysis.Database, error) {
				return nil, errors.New("down")
			},
			ListDatabaseNames: func(context.Context) ([]string, error) { return nil, errors.New("down") },
		},
	}
	for _, request := range []analysis.CompletionRequest{{}, failing} {
		got := completeAt(t, request, "SELECT * FROM |")
		require.Empty(t, texts(got, analysis.CandidateTable))
		got = completeAt(t, request, "SELECT * FROM t |")
		require.Contains(t, texts(got, analysis.CandidateKeyword), "WHERE")
	}
}

func TestCompleteSessionMultiLineUTF16(t *testing.T) {
	got := completeAt(t, testRequest(), "SELECT '😀😀' AS x,\n  | FROM orders")
	require.Contains(t, texts(got, analysis.CandidateColumn), "amount")
}

// TestCompleteSessionBudget holds a long statement to the completion budget.
func TestCompleteSessionBudget(t *testing.T) {
	saved := completionBudget
	completionBudget = 50 * time.Millisecond
	t.Cleanup(func() { completionBudget = saved })
	var cols []string
	for i := range 3000 {
		cols = append(cols, fmt.Sprintf("coalesce(c%d, 1) + %d AS a%d", i, i, i))
	}
	start := cputime.Now()
	completeAt(t, testRequest(), "SELECT "+strings.Join(cols, ", ")+" FROM orders |")
	require.Less(t, cputime.Now()-start, 5*time.Second)

	// Reading the tables in scope is linear in the statement's tokens.
	names := make([]string, 20000)
	for i := range names {
		names[i] = fmt.Sprintf("c%d", i)
	}
	stmt := "SELECT " + strings.Join(names, ", ") + " FROM orders"
	start = cputime.Now()
	refs := refsInScope(significantTokens(stmt), len(stmt))
	require.Len(t, refs, 1)
	require.Less(t, cputime.Now()-start, time.Second)
}

func TestQuoteIdentifierIfNeeded(t *testing.T) {
	for name, want := range map[string]string{
		"orders":   "orders",
		"Orders_1": "Orders_1",
		"my-table": "`my-table`",
		"select":   "select",
		"from":     "`from`",
		"id":       "id",
		"null":     "`null`",
		"true":     "`true`",
		"FALSE":    "`FALSE`",
		"nan":      "`nan`",
		"1abc":     "`1abc`",
		"a`b":      "`a``b`",
		`a\b`:      "`a\\\\b`",
	} {
		require.Equal(t, want, quoteIdentifierIfNeeded(name), name)
	}
}

// TestCompleteSessionEveryCaret completes at every byte of statements that
// end in odd places: an INSERT's data, an open quote, a comment.
func TestCompleteSessionEveryCaret(t *testing.T) {
	request := testRequest()
	for _, script := range []string{
		"INSERT INTO orders FORMAT CSV\n1,2,3\n;SELECT o.id FROM orders AS o WHERE o.amount > 1",
		"SELECT `my-table`.`select`, \"x\" FROM `my-table` -- tail\n/* open",
		"WITH t AS (SELECT 1) SELECT * FROM t ARRAY JOIN [1] AS x SETTINGS a = 'b",
		"SELECT '😀', x'00' FROM other.events e GLOBAL ANY LEFT JOIN users USING (id) FORMAT JSON",
	} {
		for i := 0; i <= len(script); i++ {
			before := script[:i]
			line := strings.Count(before, "\n") + 1
			col := 0
			for _, r := range before[strings.LastIndexByte(before, '\n')+1:] {
				col++
				if r > 0xFFFF {
					col++
				}
			}
			Engine.Complete(context.Background(), request, script, line, col)
		}
	}
}
