package analysis

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift/catalog"
)

func TestQuerySpanSimpleColumnsAndStar(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`CREATE TABLE users (id int, name text, email text, amount int);`, nil); err != nil {
		t.Fatal(err)
	}

	span := mustQuerySpan(t, c, `SELECT id, users.name, amount AS total, users.* FROM users`)
	assertResult(t, span.Results[0], "id", true, []analysis.ColumnResource{{Schema: "public", Table: "users", Column: "id"}})
	assertResult(t, span.Results[1], "name", true, []analysis.ColumnResource{{Schema: "public", Table: "users", Column: "name"}})
	assertResult(t, span.Results[2], "total", true, []analysis.ColumnResource{{Schema: "public", Table: "users", Column: "amount"}})
	assertResult(t, span.Results[3], "id", true, []analysis.ColumnResource{{Schema: "public", Table: "users", Column: "id"}})
	assertResult(t, span.Results[4], "name", true, []analysis.ColumnResource{{Schema: "public", Table: "users", Column: "name"}})
	assertResult(t, span.Results[5], "email", true, []analysis.ColumnResource{{Schema: "public", Table: "users", Column: "email"}})
}

func TestQuerySpanExpressionsAndPredicates(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE users (id int, name text);
CREATE TABLE payments (id int, user_id int, amount numeric);
`, nil); err != nil {
		t.Fatal(err)
	}

	span := mustQuerySpan(t, c, `
SELECT users.name, payments.amount + 1 AS adjusted
FROM users
JOIN payments ON users.id = payments.user_id
WHERE payments.amount > 10
`)
	assertResult(t, span.Results[0], "name", true, []analysis.ColumnResource{{Schema: "public", Table: "users", Column: "name"}})
	assertResult(t, span.Results[1], "adjusted", false, []analysis.ColumnResource{{Schema: "public", Table: "payments", Column: "amount"}})
	assertColumnsContain(t, span.SourceColumns,
		analysis.ColumnResource{Schema: "public", Table: "users", Column: "name"},
		analysis.ColumnResource{Schema: "public", Table: "payments", Column: "amount"},
		analysis.ColumnResource{Schema: "public", Table: "users", Column: "id"},
		analysis.ColumnResource{Schema: "public", Table: "payments", Column: "user_id"},
	)
	assertColumnsEqual(t, span.PredicateColumns,
		analysis.ColumnResource{Schema: "public", Table: "payments", Column: "amount"},
		analysis.ColumnResource{Schema: "public", Table: "payments", Column: "user_id"},
		analysis.ColumnResource{Schema: "public", Table: "users", Column: "id"},
	)
}

func TestQuerySpanJoinUsing(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE left_t (id int, name text);
CREATE TABLE right_t (id int, status text);
`, nil); err != nil {
		t.Fatal(err)
	}

	span := mustQuerySpan(t, c, `SELECT * FROM left_t JOIN right_t USING(id)`)
	assertColumnsContain(t, span.SourceColumns,
		analysis.ColumnResource{Schema: "public", Table: "left_t", Column: "id"},
		analysis.ColumnResource{Schema: "public", Table: "right_t", Column: "id"},
	)
	assertColumnsContain(t, span.PredicateColumns,
		analysis.ColumnResource{Schema: "public", Table: "left_t", Column: "id"},
		analysis.ColumnResource{Schema: "public", Table: "right_t", Column: "id"},
	)
}

func TestQuerySpanCTESubqueryAndSetOperation(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE t1 (a int, b text);
CREATE TABLE t2 (c int, d text);
`, nil); err != nil {
		t.Fatal(err)
	}

	cteSpan := mustQuerySpan(t, c, `WITH q(x, y) AS (SELECT a, b FROM t1) SELECT y FROM q`)
	assertResult(t, cteSpan.Results[0], "y", true, []analysis.ColumnResource{{Schema: "public", Table: "t1", Column: "b"}})

	implicitCTESpan := mustQuerySpan(t, c, `WITH q AS (SELECT a, b FROM t1) SELECT b FROM q`)
	assertResult(t, implicitCTESpan.Results[0], "b", true, []analysis.ColumnResource{{Schema: "public", Table: "t1", Column: "b"}})

	subquerySpan := mustQuerySpan(t, c, `SELECT x FROM (SELECT a AS x FROM t1) s`)
	assertResult(t, subquerySpan.Results[0], "x", true, []analysis.ColumnResource{{Schema: "public", Table: "t1", Column: "a"}})

	setSpan := mustQuerySpan(t, c, `SELECT a FROM t1 UNION ALL SELECT c FROM t2`)
	assertResult(t, setSpan.Results[0], "a", true, []analysis.ColumnResource{
		{Schema: "public", Table: "t1", Column: "a"},
		{Schema: "public", Table: "t2", Column: "c"},
	})
}

func TestQuerySpanViewDefinitionLineage(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE base (a int, b text);
CREATE VIEW v AS SELECT a, b FROM base;
`, nil); err != nil {
		t.Fatal(err)
	}

	span := mustQuerySpan(t, c, `SELECT * FROM v`)
	assertResult(t, span.Results[0], "a", true, []analysis.ColumnResource{{Schema: "public", Table: "base", Column: "a"}})
	assertResult(t, span.Results[1], "b", true, []analysis.ColumnResource{{Schema: "public", Table: "base", Column: "b"}})
}

func TestQuerySpanRedshiftSelectExtensions(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`CREATE TABLE users (id int, password text, amount int);`, nil); err != nil {
		t.Fatal(err)
	}

	excludeSpan := mustQuerySpan(t, c, `SELECT * EXCLUDE (password) FROM users`)
	if len(excludeSpan.Results) != 2 {
		t.Fatalf("EXCLUDE result count = %d, want 2: %#v", len(excludeSpan.Results), excludeSpan.Results)
	}
	assertResult(t, excludeSpan.Results[0], "id", true, []analysis.ColumnResource{{Schema: "public", Table: "users", Column: "id"}})
	assertResult(t, excludeSpan.Results[1], "amount", true, []analysis.ColumnResource{{Schema: "public", Table: "users", Column: "amount"}})

	qualifySpan := mustQuerySpan(t, c, `SELECT id FROM users QUALIFY amount > 10`)
	assertColumnsEqual(t, qualifySpan.PredicateColumns,
		analysis.ColumnResource{Schema: "public", Table: "users", Column: "amount"},
	)
}

func TestQuerySpanRedshiftTopAndMinus(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE all_products (product_id int, name text);
CREATE TABLE discontinued_products (product_id int);
`, nil); err != nil {
		t.Fatal(err)
	}

	topSpan := mustQuerySpan(t, c, `SELECT TOP 10 product_id FROM all_products ORDER BY product_id`)
	assertResult(t, topSpan.Results[0], "product_id", true, []analysis.ColumnResource{{Schema: "public", Table: "all_products", Column: "product_id"}})

	minusSpan := mustQuerySpan(t, c, `SELECT product_id FROM all_products MINUS SELECT product_id FROM discontinued_products`)
	assertResult(t, minusSpan.Results[0], "product_id", true, []analysis.ColumnResource{
		{Schema: "public", Table: "all_products", Column: "product_id"},
		{Schema: "public", Table: "discontinued_products", Column: "product_id"},
	})
}

func TestQuerySpanRejectsMutatingRedshiftSelect(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`CREATE TABLE users (id int, manager_id int);`, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := GetQuerySpan(c, `SELECT id INTO new_users FROM users`); err == nil {
		t.Fatalf("expected SELECT INTO query span to be rejected")
	}
}

// A hierarchical query is a read-only query like any other: its conditions are
// the statement's filters, so both columns they name are predicate columns.
func TestQuerySpanHierarchicalSelect(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`CREATE TABLE users (id int, manager_id int, name text);`, nil); err != nil {
		t.Fatal(err)
	}
	span, err := GetQuerySpan(c, `SELECT id FROM users START WITH manager_id IS NULL CONNECT BY PRIOR id = manager_id`)
	if err != nil {
		t.Fatalf("GetQuerySpan: %v", err)
	}
	if len(span.Results) != 1 || span.Results[0].Name != "id" {
		t.Fatalf("results = %#v, want one column id", span.Results)
	}
	wantPredicates := map[string]bool{"users.manager_id": true, "users.id": true}
	for _, col := range span.PredicateColumns {
		delete(wantPredicates, col.Table+"."+col.Column)
	}
	for missing := range wantPredicates {
		t.Fatalf("predicate columns = %#v, want %s among them", span.PredicateColumns, missing)
	}
}

// A FROM item's alias column list renames its first columns, so a renamed
// column still reads the column beneath it.
func TestQuerySpanColumnAliases(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`CREATE TABLE t (id int, email text, ssn text);`, nil); err != nil {
		t.Fatal(err)
	}
	col := func(name string) analysis.ColumnResource {
		return analysis.ColumnResource{Schema: "public", Table: "t", Column: name}
	}

	span := mustQuerySpan(t, c, `SELECT v.x, email FROM (SELECT ssn, email FROM t) v(x) WHERE v.x = '1'`)
	assertResult(t, span.Results[0], "x", true, []analysis.ColumnResource{col("ssn")})
	assertResult(t, span.Results[1], "email", true, []analysis.ColumnResource{col("email")})
	assertColumnsEqual(t, span.PredicateColumns, col("ssn"))

	span = mustQuerySpan(t, c, `SELECT x FROM t AS v(x, y) WHERE y = 'a'`)
	assertResult(t, span.Results[0], "x", true, []analysis.ColumnResource{col("id")})
	assertColumnsEqual(t, span.PredicateColumns, col("email"))

	span = mustQuerySpan(t, c, `WITH c AS (SELECT ssn FROM t) SELECT x FROM c AS v(x)`)
	assertResult(t, span.Results[0], "x", true, []analysis.ColumnResource{col("ssn")})
}

func mustQuerySpan(t *testing.T, c *catalog.Catalog, sql string) *QuerySpan {
	t.Helper()
	span, err := GetQuerySpan(c, sql)
	if err != nil {
		t.Fatalf("GetQuerySpan(%q) returned error: %v", sql, err)
	}
	return span
}

func assertResult(t *testing.T, got QuerySpanResult, name string, plain bool, sources []analysis.ColumnResource) {
	t.Helper()
	if got.Name != name {
		t.Fatalf("result name = %q, want %q", got.Name, name)
	}
	if got.IsPlainField != plain {
		t.Fatalf("result %q plain = %v, want %v", name, got.IsPlainField, plain)
	}
	assertColumnsEqual(t, got.SourceColumns, sources...)
}

func assertColumnsContain(t *testing.T, got []analysis.ColumnResource, want ...analysis.ColumnResource) {
	t.Helper()
	for _, w := range want {
		found := false
		for _, g := range got {
			if g == w {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing column %#v in %#v", w, got)
		}
	}
}

func assertColumnsEqual(t *testing.T, got []analysis.ColumnResource, want ...analysis.ColumnResource) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("columns = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("columns[%d] = %#v, want %#v; all = %#v", i, got[i], want[i], got)
		}
	}
}

func TestQuerySpanJoinColumnsAndClauses(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE left_t (id int, name text, secret text);
CREATE TABLE right_t (id int, status text);
`, nil); err != nil {
		t.Fatal(err)
	}
	leftID := analysis.ColumnResource{Schema: "public", Table: "left_t", Column: "id"}
	rightID := analysis.ColumnResource{Schema: "public", Table: "right_t", Column: "id"}
	secret := analysis.ColumnResource{Schema: "public", Table: "left_t", Column: "secret"}
	status := analysis.ColumnResource{Schema: "public", Table: "right_t", Column: "status"}

	// An unqualified column of a join reads the input it comes from; a FULL
	// JOIN USING column reads both inputs.
	span := mustQuerySpan(t, c, `SELECT status, id FROM left_t FULL JOIN right_t USING (id)`)
	assertResult(t, span.Results[0], "status", true, []analysis.ColumnResource{status})
	assertResult(t, span.Results[1], "id", false, []analysis.ColumnResource{leftID, rightID})

	span = mustQuerySpan(t, c, `SELECT id, status FROM left_t NATURAL JOIN right_t`)
	assertResult(t, span.Results[0], "id", true, []analysis.ColumnResource{leftID})
	assertColumnsEqual(t, span.PredicateColumns, leftID, rightID)

	// FILTER and the ORDER BY of an aggregate are read too.
	span = mustQuerySpan(t, c, `SELECT count(*) FILTER (WHERE secret = 'x') AS n, string_agg(name, ',' ORDER BY secret) AS s FROM left_t`)
	assertColumnsEqual(t, span.Results[0].SourceColumns, secret)
	assertColumnsEqual(t, span.Results[1].SourceColumns, analysis.ColumnResource{Schema: "public", Table: "left_t", Column: "name"}, secret)

	// A set operation in FROM reads the column from both branches.
	span = mustQuerySpan(t, c, `SELECT s.v FROM (SELECT secret AS v FROM left_t UNION SELECT status FROM right_t) s`)
	assertColumnsEqual(t, span.Results[0].SourceColumns, secret, status)
}

func TestQuerySpanSubqueryColumnAfterWindow(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`CREATE TABLE left_t (id int, name text, secret text);`, nil); err != nil {
		t.Fatal(err)
	}
	// The window's PARTITION BY entry must not shift the subquery's
	// later columns.
	span := mustQuerySpan(t, c, `SELECT s.v FROM (SELECT id, sum(id) OVER (PARTITION BY name) AS w, secret AS v FROM left_t) s`)
	assertColumnsEqual(t, span.Results[0].SourceColumns, analysis.ColumnResource{Schema: "public", Table: "left_t", Column: "secret"})
}

func TestQuerySpanOuterQueryReferences(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE t (id int, email text, ssn text);
CREATE TABLE o (id int);
`, nil); err != nil {
		t.Fatal(err)
	}
	ssn := analysis.ColumnResource{Schema: "public", Table: "t", Column: "ssn"}
	email := analysis.ColumnResource{Schema: "public", Table: "t", Column: "email"}

	// A CTE of the enclosing query, not the nested query's own.
	span := mustQuerySpan(t, c, `WITH c AS (SELECT ssn AS x FROM t) SELECT (WITH d AS (SELECT email AS x FROM t) SELECT x FROM c LIMIT 1) AS y`)
	assertResult(t, span.Results[0], "y", false, []analysis.ColumnResource{ssn})
	// A column of the enclosing query.
	span = mustQuerySpan(t, c, `SELECT (SELECT t.ssn FROM o LIMIT 1) AS y FROM t`)
	assertResult(t, span.Results[0], "y", false, []analysis.ColumnResource{ssn})
	// A recursive CTE's reference to itself ends the walk.
	span = mustQuerySpan(t, c, `WITH RECURSIVE c(x) AS (SELECT ssn FROM t UNION ALL SELECT x FROM c) SELECT x FROM c`)
	assertResult(t, span.Results[0], "x", true, []analysis.ColumnResource{ssn})
	// A CTE of the set operation a branch belongs to.
	span = mustQuerySpan(t, c, `WITH c AS (SELECT ssn FROM t) SELECT ssn FROM c UNION ALL SELECT email FROM t`)
	assertResult(t, span.Results[0], "ssn", true, []analysis.ColumnResource{ssn, email})
}

// Each CTE reads the one before it twice, so the check must not walk a CTE's
// output again for every path that reaches it.
func TestQuerySpanPlainFieldOfChainedCTEs(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`CREATE TABLE t (id int);`, nil); err != nil {
		t.Fatal(err)
	}
	ctes := []string{"c0 AS (SELECT id FROM t)"}
	for i := 1; i < 30; i++ {
		ctes = append(ctes, fmt.Sprintf("c%d AS (SELECT id FROM c%d UNION ALL SELECT id FROM c%d)", i, i-1, i-1))
	}
	statement := "WITH " + strings.Join(ctes, ", ") + " SELECT id FROM c29"
	span := mustQuerySpan(t, c, statement)
	if len(span.Results) != 1 || !span.Results[0].IsPlainField {
		t.Fatalf("results = %+v, want one plain field", span.Results)
	}
}

// A view's column is plain when its definition, and that of every view it
// reads, selects the column plainly.
func TestQuerySpanPlainFieldsThroughViews(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE t (id int, ssn text);
CREATE VIEW w AS SELECT id, ssn FROM t;
CREATE VIEW v AS SELECT upper(ssn) AS p FROM t;
CREATE VIEW overw AS SELECT ssn AS s FROM w;
CREATE VIEW overv AS SELECT p AS q FROM v;
`, nil); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		statement string
		want      []bool
	}{
		{"SELECT * FROM w", []bool{true, true}},
		{"SELECT s FROM overw", []bool{true}},
		{"SELECT p FROM v", []bool{false}},
		{"SELECT q FROM overv", []bool{false}},
		{"SELECT x.p FROM (SELECT p FROM v) x", []bool{false}},
	} {
		span := mustQuerySpan(t, c, tc.statement)
		var got []bool
		for _, result := range span.Results {
			got = append(got, result.IsPlainField)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: plain = %v, want %v", tc.statement, got, tc.want)
		}
	}
}

func TestQuerySpanPlainFields(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE t (id int, email text, ssn text);
CREATE TABLE o (id int);
`, nil); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		statement string
		want      []bool
	}{
		{"SELECT *, id::text FROM t", []bool{true, true, true, false}},
		{"SELECT s.e FROM (SELECT id::text AS e FROM t) s", []bool{false}},
		{"SELECT a.e, b.e FROM (SELECT email AS e FROM t) a, (SELECT upper(email) AS e FROM t) b", []bool{true, false}},
		{"WITH c AS (SELECT email FROM t) SELECT email FROM c UNION ALL SELECT email FROM c", []bool{true}},
		{"WITH RECURSIVE c(x) AS (SELECT ssn FROM t UNION ALL SELECT upper(x) FROM c) SELECT x FROM c", []bool{false}},
	} {
		span := mustQuerySpan(t, c, tc.statement)
		var got []bool
		for _, result := range span.Results {
			got = append(got, result.IsPlainField)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: plain = %v, want %v", tc.statement, got, tc.want)
		}
	}
}

// A condition nested in a subquery, CTE, derived table or EXISTS decides which
// rows come back as a top-level one does.
func TestQuerySpanNestedPredicates(t *testing.T) {
	c := catalog.New()
	if _, err := c.Exec(`
CREATE TABLE users (id int, name text, ssn text);
CREATE TABLE orders (id int, user_id int, note text);
`, nil); err != nil {
		t.Fatal(err)
	}
	users := func(name string) analysis.ColumnResource {
		return analysis.ColumnResource{Schema: "public", Table: "users", Column: name}
	}
	orders := func(name string) analysis.ColumnResource {
		return analysis.ColumnResource{Schema: "public", Table: "orders", Column: name}
	}
	for _, tc := range []struct {
		sql  string
		want []analysis.ColumnResource
	}{
		{`SELECT name FROM users WHERE id IN (SELECT user_id FROM orders WHERE note = 'x')`, []analysis.ColumnResource{orders("note"), orders("user_id"), users("id")}},
		{`SELECT name FROM users WHERE EXISTS (SELECT 1 FROM orders o WHERE o.user_id = users.id AND users.ssn = 'x')`, []analysis.ColumnResource{orders("user_id"), users("id"), users("ssn")}},
		{`WITH c AS (SELECT id FROM users WHERE ssn = 'x') SELECT id FROM c`, []analysis.ColumnResource{users("ssn")}},
		{`SELECT id FROM (SELECT id FROM users WHERE ssn = 'x') s`, []analysis.ColumnResource{users("ssn")}},
		{`SELECT o.note FROM orders o JOIN (SELECT id, ssn FROM users) u ON u.id = o.user_id WHERE u.ssn = 'x'`, []analysis.ColumnResource{orders("user_id"), users("id"), users("ssn")}},
		{`SELECT (SELECT max(note) FROM orders WHERE user_id = users.id) FROM users`, []analysis.ColumnResource{orders("user_id"), users("id")}},
		{`SELECT note FROM orders INTERSECT SELECT ssn FROM users`, []analysis.ColumnResource{orders("note"), users("ssn")}},
		{`SELECT note FROM orders EXCEPT SELECT ssn FROM users WHERE id = 1`, []analysis.ColumnResource{orders("note"), users("id"), users("ssn")}},
		{`SELECT name FROM users UNION ALL SELECT note FROM orders WHERE user_id = 2`, []analysis.ColumnResource{orders("user_id")}},
		{`SELECT ssn FROM users ORDER BY ssn`, nil},
	} {
		span := mustQuerySpan(t, c, tc.sql)
		assertColumnsEqual(t, span.PredicateColumns, tc.want...)
	}
}
