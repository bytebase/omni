package analysis

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/starrocks/internal/testcontainer"
)

// spanFixture is a small stored schema for the resolver's unit tests.
var spanFixture = testcontainer.SpanFixture{Databases: []testcontainer.SpanDatabase{{
	Name: "shop",
	Tables: []testcontainer.SpanRelation{
		{Name: "customers", Columns: []string{"id", "name", "info"}},
		{Name: "orders", Columns: []string{"id", "customer_id", "amount"}},
	},
	Views: []testcontainer.SpanRelation{
		{Name: "broken", Columns: []string{"id"}, Definition: "SELECT id FROM orders WHERE"},
		{Name: "big", Columns: []string{"id"}, Definition: "SELECT id FROM shop.orders WHERE amount > 5"},
		{Name: "big_statement", Columns: []string{"order_id"}, Definition: "CREATE VIEW `big_statement` (`order_id`) SECURITY NONE AS SELECT `shop`.`orders`.`id`\nFROM `shop`.`orders`\nWHERE `shop`.`orders`.`amount` > 5"},
	},
	MaterializedViews: []testcontainer.SpanRelation{
		{Name: "totals", Definition: "CREATE MATERIALIZED VIEW `totals` (`cid`, `total`)\nREFRESH MANUAL\nAS SELECT customer_id, sum(amount) FROM shop.orders GROUP BY customer_id"},
	},
}}}

// A materialized view's columns follow its stored CREATE statement's query
// and column list, and reading it reads the tables behind it.
func TestResolveQuerySpanMaterializedView(t *testing.T) {
	span, err := resolveWithCatalog(t, "SELECT cid, total FROM totals")
	if err != nil {
		t.Fatal(err)
	}
	if span.NotFoundError != nil {
		t.Fatalf("NotFoundError %v", span.NotFoundError)
	}
	if len(span.Results) != 2 || !span.Results[1].SourceColumns[analysis.ColumnResource{Database: "shop", Table: "orders", Column: "amount"}] {
		t.Errorf("results %+v, want total to read orders.amount", span.Results)
	}
	if !span.SourceColumns[analysis.ColumnResource{Database: "shop", Table: "orders"}] || !span.SourceColumns[analysis.ColumnResource{Database: "shop", Table: "totals"}] {
		t.Errorf("tables %v, want totals and orders", span.SourceColumns)
	}
}

func resolveWithCatalog(t *testing.T, statement string) (*analysis.ResolvedSpan, error) {
	t.Helper()
	span, _, err := resolveQuerySpan(statement, resolveOptions{DefaultDatabase: "shop", Catalog: spanCatalog(spanFixture)})
	return span, err
}

// A view's definition is the CREATE VIEW statement a sync stores, or the query
// alone that one stored before; either way the view reads what the query reads,
// under the view's own column names.
func TestResolveQuerySpanCreateView(t *testing.T) {
	for _, view := range []string{"big", "big_statement"} {
		span, err := resolveWithCatalog(t, "SELECT * FROM "+view)
		if err != nil {
			t.Fatalf("%s: %v", view, err)
		}
		if len(span.Results) != 1 || !span.Results[0].SourceColumns[analysis.ColumnResource{Database: "shop", Table: "orders", Column: "id"}] {
			t.Errorf("%s: results %+v, want one column that reads orders.id", view, span.Results)
		}
	}
}

// A view whose stored definition does not parse fails the span: resolving
// it without its definition would leave out the tables it reads.
func TestResolveQuerySpanViewDefinitionFails(t *testing.T) {
	if span, err := resolveWithCatalog(t, "SELECT * FROM broken"); err == nil {
		t.Fatalf("resolveQuerySpan = %+v, want an error", span)
	}
}

// A semi or anti join returns one side's columns, and reads both sides.
func TestResolveQuerySpanSemiJoin(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      []string
	}{
		{"SELECT * FROM orders o LEFT SEMI JOIN customers c ON o.id = c.id", []string{"id", "customer_id", "amount"}},
		{"SELECT * FROM orders o LEFT ANTI JOIN customers c ON o.id = c.id", []string{"id", "customer_id", "amount"}},
		{"SELECT * FROM orders o RIGHT SEMI JOIN customers c ON o.id = c.id", []string{"id", "name", "info"}},
		{"SELECT * FROM orders o RIGHT ANTI JOIN customers c ON o.id = c.id", []string{"id", "name", "info"}},
	} {
		span, err := resolveWithCatalog(t, tc.statement)
		if err != nil {
			t.Fatalf("%s: %v", tc.statement, err)
		}
		var names []string
		for _, r := range span.Results {
			names = append(names, r.Name)
		}
		if !slices.Equal(names, tc.want) {
			t.Errorf("%s: results %v, want %v", tc.statement, names, tc.want)
		}
		if len(span.SourceColumns) != 2 {
			t.Errorf("%s: tables %v, want both", tc.statement, span.SourceColumns)
		}
	}
}

// A star names a table of another catalog by its catalog too; the
// metadata cannot expand it.
func TestResolveQuerySpanExternalStar(t *testing.T) {
	for _, statement := range []string{
		"SELECT * FROM ext.shop.orders",
		"SELECT ext.shop.orders.* FROM ext.shop.orders",
		"SELECT o.* FROM ext.shop.orders o",
	} {
		span, err := resolveWithCatalog(t, statement)
		if err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
		if span.NotFoundError != nil {
			t.Fatalf("%s: NotFoundError %v", statement, span.NotFoundError)
		}
		if len(span.Results) != 1 || !span.Results[0].SelectAsterisk {
			t.Errorf("%s: results %+v, want one unexpanded star", statement, span.Results)
		}
	}
}

// SelectAsterisk marks a star, never a column a star names.
func TestResolveQuerySpanSelectAsterisk(t *testing.T) {
	for _, statement := range []string{"SELECT '*'", "SELECT 1 AS '*'", "SELECT id AS 'o.*' FROM orders"} {
		for _, opts := range []resolveOptions{
			{DefaultDatabase: "shop", Catalog: spanCatalog(spanFixture)},
			{DefaultDatabase: "shop"},
		} {
			span, _, err := resolveQuerySpan(statement, opts)
			if err != nil {
				t.Fatalf("%s: %v", statement, err)
			}
			if len(span.Results) != 1 || span.Results[0].SelectAsterisk {
				t.Errorf("%s (catalog %t): results %+v, want one column", statement, opts.Catalog.GetDatabase != nil, span.Results)
			}
		}
	}
}

// A star the metadata cannot expand stays one through derived tables,
// CTEs and set operations.
func TestResolveQuerySpanStarThroughQueries(t *testing.T) {
	for _, statement := range []string{
		"SELECT * FROM (SELECT * FROM ext.shop.orders) d",
		"WITH c AS (SELECT * FROM ext.shop.orders) SELECT * FROM c",
		"SELECT * FROM ext.shop.orders UNION ALL SELECT * FROM ext.shop.orders",
		"SELECT * FROM ext.shop.orders UNION ALL SELECT 1",
	} {
		span, err := resolveWithCatalog(t, statement)
		if err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
		if span.NotFoundError != nil {
			t.Fatalf("%s: NotFoundError %v", statement, span.NotFoundError)
		}
		if len(span.Results) != 1 || !span.Results[0].SelectAsterisk {
			t.Errorf("%s: results %+v, want one unexpanded star", statement, span.Results)
		}
	}
	span, err := resolveWithCatalog(t, "SELECT d.anything FROM (SELECT * FROM ext.shop.orders) d")
	if err != nil || span.NotFoundError != nil {
		t.Fatalf("a column of a derived table over an unexpanded star: %v %v", err, span.NotFoundError)
	}
}

// A struct field path reads its column: s.f and t.s.f name column s.
func TestResolveQuerySpanStructField(t *testing.T) {
	info := analysis.ColumnResource{Database: "shop", Table: "customers", Column: "info"}
	for _, statement := range []string{
		"SELECT info.city FROM customers",
		"SELECT c.info.city FROM customers c",
		"SELECT customers.info.city.zip FROM customers",
	} {
		span, err := resolveWithCatalog(t, statement)
		if err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
		if span.NotFoundError != nil {
			t.Fatalf("%s: NotFoundError %v", statement, span.NotFoundError)
		}
		if len(span.Results) != 1 || len(span.Results[0].SourceColumns) != 1 || !span.Results[0].SourceColumns[info] {
			t.Errorf("%s: results %+v, want customers.info", statement, span.Results)
		}
	}
	span, err := resolveWithCatalog(t, "SELECT nope.city FROM customers")
	if err != nil || span.NotFoundError == nil {
		t.Errorf("a path on no column: %v, NotFoundError %v; want one", err, span.NotFoundError)
	}
}

// A table function's columns read its arguments, through a star and the
// derived table over it.
func TestResolveQuerySpanTableFunctionThroughStar(t *testing.T) {
	amount := analysis.ColumnResource{Database: "shop", Table: "orders", Column: "amount"}
	for _, statement := range []string{
		"SELECT u.unnest FROM orders o, unnest(o.amount) u",
		"SELECT d.unnest FROM (SELECT u.* FROM orders o, unnest(o.amount) u) d",
		"SELECT u.* FROM orders o, unnest(o.amount) u",
	} {
		span, err := resolveWithCatalog(t, statement)
		if err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
		if span.NotFoundError != nil {
			t.Fatalf("%s: NotFoundError %v", statement, span.NotFoundError)
		}
		if len(span.Results) != 1 || !span.Results[0].SourceColumns[amount] {
			t.Errorf("%s: results %+v, want orders.amount", statement, span.Results)
		}
	}
}

// A field path on a lambda parameter, x -> x.f, is no column: the array the
// lambda maps is what the result reads.
func TestResolveQuerySpanLambdaFieldPath(t *testing.T) {
	span, err := resolveWithCatalog(t, "SELECT array_map(x -> x.city, info) AS cities FROM customers")
	if err != nil {
		t.Fatal(err)
	}
	if span.NotFoundError != nil {
		t.Fatalf("NotFoundError %v", span.NotFoundError)
	}
	info := analysis.ColumnResource{Database: "shop", Table: "customers", Column: "info"}
	if len(span.Results) != 1 || len(span.Results[0].SourceColumns) != 1 || !span.Results[0].SourceColumns[info] {
		t.Errorf("results %+v, want customers.info", span.Results)
	}
}

// An EXPLAIN or a TRACE reads what its query reads, views expanded, and
// answers with a plan rather than the query's columns.
func TestResolveQuerySpanExplain(t *testing.T) {
	for _, statement := range []string{"EXPLAIN SELECT * FROM big", "TRACE ALL SELECT * FROM big"} {
		span, err := resolveWithCatalog(t, statement)
		if err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
		if !span.SourceColumns[analysis.ColumnResource{Database: "shop", Table: "orders"}] || !span.SourceColumns[analysis.ColumnResource{Database: "shop", Table: "big"}] {
			t.Errorf("%s: tables %v, want big and orders", statement, span.SourceColumns)
		}
		if len(span.Results) != 0 {
			t.Errorf("%s: results %+v, want none", statement, span.Results)
		}
	}
	span, err := resolveWithCatalog(t, "EXPLAIN SELECT nope FROM orders")
	if err != nil || span.NotFoundError == nil {
		t.Errorf("EXPLAIN of a missing column: %v, NotFoundError %v; want one", err, span.NotFoundError)
	}
}

// A PIVOT keeps the FROM columns it does not use and adds one column per
// IN value and aggregate, which reads the aggregate's arguments and the FOR
// columns, inside a subquery too.
func TestResolveQuerySpanPivot(t *testing.T) {
	amount := analysis.ColumnResource{Database: "shop", Table: "orders", Column: "amount"}
	customer := analysis.ColumnResource{Database: "shop", Table: "orders", Column: "customer_id"}
	id := analysis.ColumnResource{Database: "shop", Table: "orders", Column: "id"}
	for _, tc := range []struct {
		statement string
		want      []string
		reads     map[string][]analysis.ColumnResource
	}{
		{
			"SELECT * FROM orders PIVOT (SUM(amount) FOR customer_id IN (1, 'x' AS two))",
			[]string{"id", "1", "two"},
			map[string][]analysis.ColumnResource{"id": {id}, "1": {amount, customer}, "two": {amount, customer}},
		},
		{
			"SELECT * FROM orders PIVOT (SUM(amount), count(*) AS n FOR (customer_id, id) IN ((1, 2), ('a', 3) AS b))",
			[]string{"{1,2}_sum(shop.orders.amount)", "{1,2}_n", "b_sum(shop.orders.amount)", "b_n"},
			map[string][]analysis.ColumnResource{"{1,2}_n": {customer, id}, "b_sum(shop.orders.amount)": {amount, customer, id}},
		},
		{
			"SELECT * FROM orders PIVOT (sum(amount + 1) AS s FOR customer_id IN (1))",
			[]string{"id", "amount", "1"},
			map[string][]analysis.ColumnResource{"amount": {amount}, "1": {amount, customer}},
		},
		{
			"SELECT p.c FROM (SELECT customer_id AS c FROM orders PIVOT (sum(amount) FOR id IN (1))) p",
			[]string{"c"},
			map[string][]analysis.ColumnResource{"c": {customer}},
		},
	} {
		span, err := resolveWithCatalog(t, tc.statement)
		if err != nil {
			t.Fatalf("%s: %v", tc.statement, err)
		}
		if span.NotFoundError != nil {
			t.Fatalf("%s: NotFoundError %v", tc.statement, span.NotFoundError)
		}
		var names []string
		for _, r := range span.Results {
			names = append(names, r.Name)
			if want, ok := tc.reads[r.Name]; ok && len(r.SourceColumns) != len(want) {
				t.Errorf("%s: %s reads %v, want %v", tc.statement, r.Name, r.SourceColumns, want)
			} else if ok {
				for _, c := range want {
					if !r.SourceColumns[c] {
						t.Errorf("%s: %s reads %v, want %v", tc.statement, r.Name, r.SourceColumns, want)
					}
				}
			}
		}
		if !slices.Equal(names, tc.want) {
			t.Errorf("%s: results %v, want %v", tc.statement, names, tc.want)
		}
	}
}
