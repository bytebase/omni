package analysis

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

func names(set analysis.ColumnSet) []string {
	var out []string
	for c := range set {
		out = append(out, c.String())
	}
	slices.Sort(out)
	return out
}

// Without a catalog every table's columns are unknown: a column resolves to
// each table it could belong to, and nothing is reported missing.
func TestResolveQuerySpanWithoutCatalog(t *testing.T) {
	got, err := resolveQuerySpan("SELECT o.amount, note FROM shop.orders AS o JOIN notes ON notes.id = o.id", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if got.NotFoundError != nil {
		t.Fatalf("NotFoundError %v", got.NotFoundError)
	}
	if want := []string{"shop.notes", "shop.orders"}; !slices.Equal(names(got.SourceColumns), want) {
		t.Errorf("tables %v, want %v", names(got.SourceColumns), want)
	}
	want := [][]string{{"shop.orders.amount"}, {"shop.notes.note", "shop.orders.note"}}
	for i, r := range got.Results {
		if !slices.Equal(names(r.SourceColumns), want[i]) {
			t.Errorf("result %d (%s) reads %v, want %v", i, r.Name, names(r.SourceColumns), want[i])
		}
	}
}

type oneDatabase struct{ view *metadata.ViewMetadata }

func (oneDatabase) GetTable(string) *metadata.TableMetadata { return nil }
func (d oneDatabase) GetView(string) *metadata.ViewMetadata { return d.view }

// A view whose stored definition does not parse fails the span rather than
// omit what the view reads.
func TestResolveQuerySpanUnreadableView(t *testing.T) {
	db := oneDatabase{view: &metadata.ViewMetadata{Name: "v", Definition: "CREATE VIEW shop.v AS SELEC", Columns: []*metadata.ColumnMetadata{{Name: "a"}}}}
	_, err := resolveQuerySpan("SELECT a FROM v", resolveOptions{
		DefaultDatabase: "shop",
		Catalog:         catalog{GetDatabase: func(string) (Database, error) { return db, nil }},
	})
	if err == nil || !strings.Contains(err.Error(), "view shop.v") {
		t.Fatalf("err %v, want the view's parse error", err)
	}
}

// A statement that is not a query has its type and no span.
func TestResolveQuerySpanNotAQuery(t *testing.T) {
	got, err := resolveQuerySpan("INSERT INTO t VALUES (1)", resolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != analysis.DML || len(got.Results) != 0 || len(got.SourceColumns) != 0 {
		t.Fatalf("got %+v", got)
	}
}

// A window that inherits itself, which ClickHouse refuses, still ends.
func TestResolveQuerySpanWindowCycle(t *testing.T) {
	if _, err := resolveQuerySpan("SELECT count() OVER w FROM t WINDOW w AS (w)", resolveOptions{}); err != nil {
		t.Fatal(err)
	}
}

// A quoted name holding a dot is one name.
func TestResolveQuerySpanQuotedDottedName(t *testing.T) {
	got, err := resolveQuerySpan("SELECT `a.b` FROM (SELECT 1 AS `a.b`)", resolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 1 || got.Results[0].Name != "a.b" {
		t.Fatalf("results %+v", got.Results)
	}
}

// Without a catalog a subquery's * leaves its columns unknown, and a name
// read from it reads that column of the tables the * read.
func TestResolveQuerySpanStarWithoutCatalog(t *testing.T) {
	for _, q := range []string{
		"SELECT email FROM (SELECT * FROM shop.customers)",
		"WITH c AS (SELECT * FROM shop.customers) SELECT email FROM c",
	} {
		got, err := resolveQuerySpan(q, resolveOptions{DefaultDatabase: "shop"})
		if err != nil {
			t.Fatal(err)
		}
		if got.NotFoundError != nil || len(got.Results) != 1 {
			t.Fatalf("%s: %+v", q, got)
		}
		if want := []string{"shop.customers.email"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
			t.Errorf("%s: reads %v, want %v", q, names(got.Results[0].SourceColumns), want)
		}
	}
}

// Aliases built on aliases resolve in linear time.
func TestResolveQuerySpanNestedAliases(t *testing.T) {
	var b strings.Builder
	b.WriteString("WITH email AS a0")
	for i := 1; i <= 200; i++ {
		fmt.Fprintf(&b, ", concat(a%d, a%d) AS a%d", i-1, i-1, i)
	}
	b.WriteString(" SELECT a200 FROM shop.customers")
	got, err := resolveQuerySpan(b.String(), resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shop.customers.email"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("reads %v, want %v", names(got.Results[0].SourceColumns), want)
	}
}

// A deep expression is named without writing it out once per level.
func TestResolveQuerySpanDeepExpression(t *testing.T) {
	q := "SELECT 1" + strings.Repeat("+1", 20000)
	got, err := resolveQuerySpan(q, resolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 1 || got.Results[0].Name != q[len("SELECT "):] {
		t.Fatalf("results %d, name of %d bytes", len(got.Results), len(got.Results[0].Name))
	}
}

// A catalog that fails fails the span, also where x IN t asks for t.
func TestResolveQuerySpanCatalogError(t *testing.T) {
	broken := errors.New("catalog unavailable")
	_, err := resolveQuerySpan("SELECT 1 IN allowed_ids", resolveOptions{
		DefaultDatabase: "shop",
		Catalog:         catalog{GetDatabase: func(string) (Database, error) { return nil, broken }},
	})
	if !errors.Is(err, broken) {
		t.Fatalf("err %v, want the catalog's", err)
	}
}

// Without a catalog, a * over a subquery that also names a column keeps the
// subquery's unexpanded * beside that column.
func TestResolveQuerySpanStarBesideColumnWithoutCatalog(t *testing.T) {
	got, err := resolveQuerySpan("SELECT * FROM (SELECT *, email AS masked FROM shop.customers)", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 2 || !got.Results[0].SelectAsterisk || got.Results[1].Name != "masked" {
		t.Fatalf("results %+v", got.Results)
	}
	if want := []string{"shop.customers"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("* reads %v, want %v", names(got.Results[0].SourceColumns), want)
	}
}

// A column computed in a subquery or by an alias is no plain field where
// it is read by name.
func TestResolveQuerySpanPlainField(t *testing.T) {
	for q, plain := range map[string]bool{
		"SELECT x FROM (SELECT lower(email) AS x FROM shop.customers)":      false,
		"WITH lower(email) AS x SELECT x FROM shop.customers":               false,
		"SELECT x FROM (SELECT email AS x FROM shop.customers)":             true,
		"SELECT email FROM shop.customers":                                  true,
		"SELECT x AS y FROM (SELECT lower(email) AS x FROM shop.customers)": false,
		"WITH lower(email) AS x, x AS y SELECT y FROM shop.customers":       false,
		"SELECT x AS y FROM (SELECT email AS x FROM shop.customers)":        true,
	} {
		got, err := resolveQuerySpan(q, resolveOptions{DefaultDatabase: "shop"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Results[0].IsPlainField != plain {
			t.Errorf("%s: IsPlainField %v, want %v", q, got.Results[0].IsPlainField, plain)
		}
	}
}

// A recursive CTE that moves a value one column a pass converges however
// many columns it moves it through.
func TestResolveQuerySpanRecursiveConvergence(t *testing.T) {
	const n = 40
	var seed, step []string
	seed = append(seed, "email AS c0")
	step = append(step, "r.c0 AS c0")
	for i := 1; i <= n; i++ {
		seed = append(seed, fmt.Sprintf("'' AS c%d", i))
		step = append(step, fmt.Sprintf("r.c%d AS c%d", i-1, i))
	}
	q := fmt.Sprintf("WITH RECURSIVE r AS (SELECT %s FROM shop.customers UNION ALL SELECT %s FROM r) SELECT c%d FROM r",
		strings.Join(seed, ", "), strings.Join(step, ", "), n)
	got, err := resolveQuerySpan(q, resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shop.customers.email"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("c%d reads %v, want %v", n, names(got.Results[0].SourceColumns), want)
	}
}

// x IN t.m where t is an alias's tuple reads the member, not a table t.m.
func TestResolveQuerySpanInAliasMember(t *testing.T) {
	got, err := resolveQuerySpan("WITH CAST(tuple([email]), 'Tuple(vals Array(String))') AS t SELECT 'a' IN t.vals FROM shop.customers", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if got.NotFoundError != nil {
		t.Fatalf("NotFoundError %v", got.NotFoundError)
	}
	if want := []string{"shop.customers.email"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("reads %v, want %v", names(got.Results[0].SourceColumns), want)
	}
}

// A chain of ALIAS columns, each reading the one before, resolves to the
// column at its root in linear time.
func TestResolveQuerySpanAliasColumnChain(t *testing.T) {
	const n = 60
	cols := []*metadata.ColumnMetadata{{Name: "email"}}
	for i := 1; i <= n; i++ {
		prev := "email"
		if i > 1 {
			prev = fmt.Sprintf("a%d", i-1)
		}
		cols = append(cols, &metadata.ColumnMetadata{Name: fmt.Sprintf("a%d", i), Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: "concat(" + prev + ", " + prev + ")"}})
	}
	db := tableDatabase{table: &metadata.TableMetadata{Name: "t", Columns: cols}}
	got, err := resolveQuerySpan(fmt.Sprintf("SELECT a%d FROM t", n), resolveOptions{
		DefaultDatabase: "shop",
		Catalog:         catalog{GetDatabase: func(string) (Database, error) { return db, nil }},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Results[0].SourceColumns[analysis.ColumnResource{Database: "shop", Table: "t", Column: "email"}] {
		t.Errorf("a%d reads %v, want shop.t.email among them", n, names(got.Results[0].SourceColumns))
	}
}

type tableDatabase struct{ table *metadata.TableMetadata }

func (d tableDatabase) GetTable(name string) *metadata.TableMetadata {
	if name == d.table.Name {
		return d.table
	}
	return nil
}
func (tableDatabase) GetView(string) *metadata.ViewMetadata { return nil }

// A self-named alias (email AS email reads the column) does not stop the
// aliases built on it from being resolved once.
func TestResolveQuerySpanSelfNamedAlias(t *testing.T) {
	var b strings.Builder
	b.WriteString("WITH concat(email, email) AS email, email AS a0")
	for i := 1; i <= 200; i++ {
		fmt.Fprintf(&b, ", concat(a%d, a%d) AS a%d", i-1, i-1, i)
	}
	b.WriteString(" SELECT a200 FROM shop.customers")
	got, err := resolveQuerySpan(b.String(), resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shop.customers.email"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("reads %v, want %v", names(got.Results[0].SourceColumns), want)
	}
}

// Nested one-element tuples are named in linear time.
func TestResolveQuerySpanNestedTuples(t *testing.T) {
	q := "SELECT " + strings.Repeat("tuple(", 60) + "email" + strings.Repeat(")", 60) + " FROM shop.customers"
	got, err := resolveQuerySpan(q, resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Repeat("(", 60) + "email" + strings.Repeat(")", 60); got.Results[0].Name != want {
		t.Errorf("name %q, want %q", got.Results[0].Name, want)
	}
}

// A subquery inside a table function's argument is read; the argument's
// other names are the function's, not columns.
func TestResolveQuerySpanTableFunctionArgument(t *testing.T) {
	got, err := resolveQuerySpan("SELECT number FROM numbers(toUInt64((SELECT count() FROM shop.customers)))", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shop.customers"}; !slices.Equal(names(got.SourceColumns), want) {
		t.Errorf("tables %v, want %v", names(got.SourceColumns), want)
	}
}

// An expression whose name repeats a subexpression (BETWEEN names its
// operand twice) is named within a bound, keeping its text past it.
func TestResolveQuerySpanNameBudget(t *testing.T) {
	e := "email"
	for i := 0; i < 30; i++ {
		e = "(" + e + " BETWEEN 0 AND 1)"
	}
	q := "SELECT " + e + " FROM shop.customers"
	got, err := resolveQuerySpan(q, resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if name := got.Results[0].Name; len(name) > len(q) {
		t.Errorf("a name of %d bytes for a query of %d", len(name), len(q))
	}
}

// Without a catalog, a REPLACE on a * that cannot be expanded still reads
// what its expression reads.
func TestResolveQuerySpanReplaceWithoutCatalog(t *testing.T) {
	got, err := resolveQuerySpan("SELECT * REPLACE ((SELECT email FROM shop.secrets LIMIT 1) AS email) FROM shop.customers", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shop.customers", "shop.secrets"}; !slices.Equal(names(got.SourceColumns), want) {
		t.Errorf("tables %v, want %v", names(got.SourceColumns), want)
	}
	if !got.Results[0].SourceColumns[analysis.ColumnResource{Database: "shop", Table: "secrets", Column: "email"}] {
		t.Errorf("* reads %v, want shop.secrets.email among them", names(got.Results[0].SourceColumns))
	}
}

// untuple of a column, whose elements the catalog does not say, fails.
func TestResolveQuerySpanUntupleUnknown(t *testing.T) {
	if _, err := resolveQuerySpan("SELECT untuple(point) FROM shop.events", resolveOptions{DefaultDatabase: "shop"}); err == nil {
		t.Fatal("no error for an untuple of unknown arity")
	}
}

// Aliases that each read the one before through scalar subqueries, whose
// scopes defeat reuse, fail past the expansion bound rather than run
// exponentially.
func TestResolveQuerySpanAliasExpansionBound(t *testing.T) {
	var b strings.Builder
	b.WriteString("WITH email AS a0")
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&b, ", concat((SELECT a%d), (SELECT a%d)) AS a%d", i-1, i-1, i)
	}
	b.WriteString(" SELECT a40 FROM shop.customers")
	done := make(chan error, 1)
	go func() {
		_, err := resolveQuerySpan(b.String(), resolveOptions{DefaultDatabase: "shop"})
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "too many to analyze") {
			t.Fatalf("err %v, want the expansion bound's", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("resolution did not end")
	}
}

// Without a catalog, COLUMNS('re') keeps an unexpanded marker reading the
// table, as * does.
func TestResolveQuerySpanColumnsWithoutCatalog(t *testing.T) {
	got, err := resolveQuerySpan("SELECT COLUMNS('.*'), 42 FROM shop.customers", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 2 || !got.Results[0].SelectAsterisk {
		t.Fatalf("results %+v", got.Results)
	}
	if want := []string{"shop.customers"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("reads %v, want %v", names(got.Results[0].SourceColumns), want)
	}
}

func (d tableDatabase) TableNames() []string { return []string{d.table.Name} }

// merge() keeps an ALIAS column's dependencies on the columns it reads.
func TestResolveQuerySpanMergeAliasColumn(t *testing.T) {
	db := tableDatabase{table: &metadata.TableMetadata{Name: "calc", Columns: []*metadata.ColumnMetadata{
		{Name: "email"},
		{Name: "a", Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: "email"}},
	}}}
	opts := resolveOptions{DefaultDatabase: "shop", Catalog: catalog{GetDatabase: func(string) (Database, error) { return db, nil }}}
	got, err := resolveQuerySpan("SELECT a FROM merge('shop', '^calc$')", opts)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shop.calc.a", "shop.calc.email"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("reads %v, want %v", names(got.Results[0].SourceColumns), want)
	}
	got, err = resolveQuerySpan("SELECT * FROM merge('shop', '^calc$')", opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 1 || got.Results[0].Name != "email" {
		t.Errorf("* over merge returns %+v, want email alone", got.Results)
	}
}

// dictHas and dictIsIn read the dictionary they name.
func TestResolveQuerySpanDictionaryPredicates(t *testing.T) {
	for _, q := range []string{"SELECT dictHas('shop.d', toUInt64(1))", "SELECT dictIsIn('shop.d', toUInt64(1), toUInt64(2))"} {
		got, err := resolveQuerySpan(q, resolveOptions{DefaultDatabase: "shop"})
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"shop.d"}; !slices.Equal(names(got.SourceColumns), want) || !slices.Equal(names(got.Results[0].SourceColumns), want) {
			t.Errorf("%s: tables %v, result %v, want %v", q, names(got.SourceColumns), names(got.Results[0].SourceColumns), want)
		}
	}
}

// Without a catalog, a column read from a subquery whose * a REPLACE
// changed reads the replacement's own column, not one of its name.
func TestResolveQuerySpanReplaceThroughDerived(t *testing.T) {
	got, err := resolveQuerySpan("SELECT email FROM (SELECT * REPLACE ((SELECT secret FROM shop.secrets LIMIT 1) AS email) FROM shop.customers)", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	sources := got.Results[0].SourceColumns
	if !sources[analysis.ColumnResource{Database: "shop", Table: "secrets", Column: "secret"}] || sources[analysis.ColumnResource{Database: "shop", Table: "secrets", Column: "email"}] {
		t.Errorf("reads %v, want shop.secrets.secret and no shop.secrets.email", names(sources))
	}
}

func customersCatalog() catalog {
	db := tableDatabase{table: &metadata.TableMetadata{Name: "customers", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "email"}}}}
	return catalog{GetDatabase: func(string) (Database, error) { return db, nil }}
}

// APPLY(f) of a WITH-bound lambda reads what the lambda captures.
func TestResolveQuerySpanApplyLambdaAlias(t *testing.T) {
	got, err := resolveQuerySpan("WITH x -> concat(toString(x), email) AS f SELECT * APPLY(f) FROM customers", resolveOptions{DefaultDatabase: "shop", Catalog: customersCatalog()})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shop.customers.email", "shop.customers.id"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("f(id) reads %v, want %v", names(got.Results[0].SourceColumns), want)
	}
}

// With prefer_column_name_to_alias, an alias no column shares is still
// the alias.
func TestResolveQuerySpanPreferColumnsAlias(t *testing.T) {
	got, err := resolveQuerySpan("WITH tuple(email, id) AS t SELECT untuple(t), 42 FROM customers SETTINGS prefer_column_name_to_alias = 1", resolveOptions{DefaultDatabase: "shop", Catalog: customersCatalog()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 3 {
		t.Errorf("results %+v, want three", got.Results)
	}
}

// Without a catalog, a column an open derived relation names is found
// there before a later relation's column of that name.
func TestResolveQuerySpanOpenRelationNamedColumn(t *testing.T) {
	got, err := resolveQuerySpan("SELECT email FROM (SELECT *, secret AS email FROM shop.secrets) AS a CROSS JOIN (SELECT 'public' AS email) AS b", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Results[0].SourceColumns[analysis.ColumnResource{Database: "shop", Table: "secrets", Column: "secret"}] {
		t.Errorf("reads %v, want shop.secrets.secret among them", names(got.Results[0].SourceColumns))
	}
}

// dictionary('db.d') reads the dictionary.
func TestResolveQuerySpanDictionaryTableFunction(t *testing.T) {
	got, err := resolveQuerySpan("SELECT email FROM dictionary('shop.d')", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shop.d"}; !slices.Equal(names(got.SourceColumns), want) {
		t.Errorf("tables %v, want %v", names(got.SourceColumns), want)
	}
	if want := []string{"shop.d.email"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("reads %v, want %v", names(got.Results[0].SourceColumns), want)
	}
}

// dictionary() of a computed name fails the span; it does not panic.
func TestResolveQuerySpanDictionaryComputedName(t *testing.T) {
	if _, err := resolveQuerySpan("SELECT email FROM dictionary(concat('shop.', 'd'))", resolveOptions{DefaultDatabase: "shop"}); err == nil {
		t.Fatal("no error for a computed dictionary name")
	}
}

// A column alias list renames a table function's columns.
func TestResolveQuerySpanTableFunctionColumnAliases(t *testing.T) {
	for _, q := range []string{"SELECT x FROM numbers(1) AS n(x)", "SELECT * FROM numbers(1) AS n(x)"} {
		got, err := resolveQuerySpan(q, resolveOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if got.NotFoundError != nil || len(got.Results) != 1 || got.Results[0].Name != "x" {
			t.Errorf("%s: %+v", q, got)
		}
	}
}

// A parenthesized arm of a set operation inherits the first arm's WITH.
func TestResolveQuerySpanParenthesizedArmWith(t *testing.T) {
	got, err := resolveQuerySpan("WITH email AS x SELECT x FROM customers UNION ALL (SELECT x FROM customers)", resolveOptions{DefaultDatabase: "shop", Catalog: customersCatalog()})
	if err != nil {
		t.Fatal(err)
	}
	if got.NotFoundError != nil || len(got.Results) != 1 {
		t.Fatalf("%+v", got)
	}
}

// A wide expression collects its sources in linear time.
func TestResolveQuerySpanWideExpression(t *testing.T) {
	cols := make([]string, 8000)
	for i := range cols {
		cols[i] = fmt.Sprintf("c%d", i)
	}
	start := time.Now()
	got, err := resolveQuerySpan("SELECT tuple("+strings.Join(cols, ", ")+") FROM shop.t", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(got.Results[0].SourceColumns); n != len(cols) {
		t.Errorf("%d sources, want %d", n, len(cols))
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
}

// merge() keeps which generated columns are ALIAS, for the asterisk
// settings.
func TestResolveQuerySpanMergeAsteriskSettings(t *testing.T) {
	db := tableDatabase{table: &metadata.TableMetadata{Name: "calc", Columns: []*metadata.ColumnMetadata{
		{Name: "email"},
		{Name: "a", Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: "email"}},
	}}}
	opts := resolveOptions{DefaultDatabase: "shop", Catalog: catalog{GetDatabase: func(string) (Database, error) { return db, nil }}}
	for q, want := range map[string]int{
		"SELECT * FROM merge('shop', '^calc$') SETTINGS asterisk_include_alias_columns = 1":        2,
		"SELECT * FROM merge('shop', '^calc$') SETTINGS asterisk_include_materialized_columns = 1": 1,
	} {
		got, err := resolveQuerySpan(q, opts)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Results) != want {
			t.Errorf("%s: %d results, want %d", q, len(got.Results), want)
		}
	}
}

// A left-deep chain collects its sources in linear time.
func TestResolveQuerySpanLongChain(t *testing.T) {
	cols := make([]string, 8000)
	for i := range cols {
		cols[i] = fmt.Sprintf("c%d", i)
	}
	start := time.Now()
	got, err := resolveQuerySpan("SELECT "+strings.Join(cols, " + ")+" AS s FROM shop.t", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(got.Results[0].SourceColumns); n != len(cols) {
		t.Errorf("%d sources, want %d", n, len(cols))
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
}

// Without a catalog, x IN db.t over a relation of unknown columns reads the
// table t as well as any column the name might be.
func TestResolveQuerySpanInGuessedName(t *testing.T) {
	got, err := resolveQuerySpan("SELECT id IN shop.allowed_ids FROM shop.customers", resolveOptions{DefaultDatabase: "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if !got.SourceColumns[analysis.ColumnResource{Database: "shop", Table: "allowed_ids"}] {
		t.Errorf("tables %v, want shop.allowed_ids among them", names(got.SourceColumns))
	}
}

// An alias defined in a JOIN condition is visible to the select list.
func TestResolveQuerySpanJoinConditionAlias(t *testing.T) {
	db := tableDatabase{table: &metadata.TableMetadata{Name: "customers", Columns: []*metadata.ColumnMetadata{{Name: "id"}}}}
	got, err := resolveQuerySpan("SELECT x FROM customers c JOIN customers o ON (c.id AS x) = o.id", resolveOptions{
		DefaultDatabase: "shop",
		Catalog:         catalog{GetDatabase: func(string) (Database, error) { return db, nil }},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.NotFoundError != nil || !got.Results[0].SourceColumns[analysis.ColumnResource{Database: "shop", Table: "customers", Column: "id"}] {
		t.Fatalf("%+v", got)
	}
}

// enable_global_with_statement = 0 keeps the first query's WITH its own.
func TestResolveQuerySpanLocalWith(t *testing.T) {
	got, err := resolveQuerySpan("WITH 'public' AS email SELECT email FROM customers UNION ALL SELECT email FROM customers SETTINGS enable_global_with_statement = 0", resolveOptions{DefaultDatabase: "shop", Catalog: customersCatalog()})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Results[0].SourceColumns[analysis.ColumnResource{Database: "shop", Table: "customers", Column: "email"}] {
		t.Errorf("reads %v, want shop.customers.email among them", names(got.Results[0].SourceColumns))
	}
}

type viewDatabase struct {
	tableDatabase
	view *metadata.ViewMetadata
}

func (d viewDatabase) GetView(name string) *metadata.ViewMetadata {
	if name == d.view.Name {
		return d.view
	}
	return nil
}

// A parameterized view called as a table function reads what its query
// reads.
func TestResolveQuerySpanParameterizedView(t *testing.T) {
	db := viewDatabase{
		tableDatabase: tableDatabase{table: &metadata.TableMetadata{Name: "customers", Columns: []*metadata.ColumnMetadata{{Name: "id"}, {Name: "email"}}}},
		view:          &metadata.ViewMetadata{Name: "v", Definition: "CREATE VIEW shop.v AS SELECT email FROM shop.customers WHERE id = {id:UInt32}", Columns: []*metadata.ColumnMetadata{{Name: "email"}}},
	}
	got, err := resolveQuerySpan("SELECT email FROM v(id = 1)", resolveOptions{DefaultDatabase: "shop", Catalog: catalog{GetDatabase: func(string) (Database, error) { return db, nil }}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shop.customers.email", "shop.v.email"}; !slices.Equal(names(got.Results[0].SourceColumns), want) {
		t.Errorf("reads %v, want %v", names(got.Results[0].SourceColumns), want)
	}
}

// A chain of aliases each reading the one before fails past the memo's
// bound instead of holding a growing set per alias.
func TestResolveQuerySpanAliasChainBound(t *testing.T) {
	var b strings.Builder
	b.WriteString("WITH c0 AS a0")
	for i := 1; i < 4000; i++ {
		fmt.Fprintf(&b, ", plus(a%d, c%d) AS a%d", i-1, i, i)
	}
	b.WriteString(" SELECT a3999 FROM shop.t")
	start := time.Now()
	_, err := resolveQuerySpan(b.String(), resolveOptions{DefaultDatabase: "shop"})
	if err == nil || !strings.Contains(err.Error(), "too many to analyze") {
		t.Fatalf("err %v, want the bound's", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
}

// untuple sees through parentheses.
func TestResolveQuerySpanUntupleParentheses(t *testing.T) {
	got, err := resolveQuerySpan("SELECT untuple((tuple(email, id))), 42 FROM customers", resolveOptions{DefaultDatabase: "shop", Catalog: customersCatalog()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 3 {
		t.Errorf("results %+v, want three", got.Results)
	}
}

// merge()'s _table is a column a name reads and * leaves out.
func TestResolveQuerySpanMergeTableColumn(t *testing.T) {
	opts := resolveOptions{DefaultDatabase: "shop", Catalog: customersCatalog()}
	got, err := resolveQuerySpan("SELECT _table, email FROM merge('shop', '^customers$')", opts)
	if err != nil {
		t.Fatal(err)
	}
	if got.NotFoundError != nil || len(got.Results) != 2 {
		t.Fatalf("%+v", got)
	}
	got, err = resolveQuerySpan("SELECT * FROM merge('shop', '^customers$')", opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 2 {
		t.Errorf("* returns %+v, want id and email", got.Results)
	}
}

// A deeply dotted identifier is flattened in linear time.
func TestResolveQuerySpanDeepDottedName(t *testing.T) {
	start := time.Now()
	if _, err := resolveQuerySpan("SELECT t"+strings.Repeat(".x", 8000)+" FROM t", resolveOptions{}); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("took %v", d)
	}
}

// APPLY after REPLACE applies to the replacement's value.
func TestResolveQuerySpanReplaceThenApply(t *testing.T) {
	got, err := resolveQuerySpan("SELECT * REPLACE(i + 1 AS i) EXCEPT (j) APPLY(sum) FROM (SELECT 1 AS i, 2 AS j, 3 AS k)", resolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, r := range got.Results {
		names = append(names, r.Name)
	}
	if want := []string{"sum(plus(i, 1))", "sum(k)"}; !slices.Equal(names, want) {
		t.Errorf("names %v, want %v", names, want)
	}
}

// A * that asterisk_include_virtual_columns widens fails the span.
func TestResolveQuerySpanStarVirtualColumns(t *testing.T) {
	if _, err := resolveQuerySpan("SELECT *, 42 FROM customers SETTINGS asterisk_include_virtual_columns = 1", resolveOptions{DefaultDatabase: "shop", Catalog: customersCatalog()}); err == nil {
		t.Fatal("no error")
	}
}
