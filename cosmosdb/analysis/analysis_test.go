package analysis_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/cosmosdb"
	"github.com/bytebase/omni/cosmosdb/analysis"
	"github.com/bytebase/omni/cosmosdb/ast"
	"github.com/bytebase/omni/cosmosdb/parser"
)

func parseSelect(t *testing.T, sql string) *ast.SelectStmt {
	t.Helper()
	stmts, err := cosmosdb.Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q): %v", sql, err)
	}
	if len(stmts) != 1 {
		t.Fatalf("Parse(%q): got %d statements, want 1", sql, len(stmts))
	}
	sel, ok := stmts[0].AST.(*ast.SelectStmt)
	if !ok {
		t.Fatalf("Parse(%q): AST is %T, want *ast.SelectStmt", sql, stmts[0].AST)
	}
	return sel
}

func pathStr(fp analysis.FieldPath) string {
	return fp.String()
}

func TestAnalyzeSelectStar(t *testing.T) {
	sel := parseSelect(t, "SELECT * FROM c")
	qa := analysis.Analyze(sel)
	if !qa.SelectStar {
		t.Error("SelectStar: got false, want true")
	}
	if len(qa.Projections) != 0 {
		t.Errorf("Projections: got %d, want 0", len(qa.Projections))
	}
}

func TestAnalyzeSimpleProjection(t *testing.T) {
	sel := parseSelect(t, "SELECT c.name FROM c")
	qa := analysis.Analyze(sel)
	if qa.SelectStar {
		t.Error("SelectStar: got true, want false")
	}
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if p.Name != "name" {
		t.Errorf("Name: got %q, want %q", p.Name, "name")
	}
	if len(p.SourcePaths) != 1 {
		t.Fatalf("SourcePaths: got %d, want 1", len(p.SourcePaths))
	}
	if got := pathStr(p.SourcePaths[0]); got != "c.name" {
		t.Errorf("SourcePaths[0]: got %q, want %q", got, "c.name")
	}
}

func TestAnalyzeAliasedProjection(t *testing.T) {
	sel := parseSelect(t, "SELECT c.name AS n FROM c")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	if qa.Projections[0].Name != "n" {
		t.Errorf("Name: got %q, want %q", qa.Projections[0].Name, "n")
	}
}

func TestAnalyzeAliasResolution(t *testing.T) {
	sel := parseSelect(t, "SELECT t.name FROM container t")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if len(p.SourcePaths) != 1 {
		t.Fatalf("SourcePaths: got %d, want 1", len(p.SourcePaths))
	}
	if got := pathStr(p.SourcePaths[0]); got != "container.name" {
		t.Errorf("SourcePaths[0]: got %q, want %q", got, "container.name")
	}
}

func TestAnalyzeDotChain(t *testing.T) {
	sel := parseSelect(t, "SELECT c.address.city FROM c")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if p.Name != "city" {
		t.Errorf("Name: got %q, want %q", p.Name, "city")
	}
	if len(p.SourcePaths) != 1 {
		t.Fatalf("SourcePaths: got %d, want 1", len(p.SourcePaths))
	}
	if got := pathStr(p.SourcePaths[0]); got != "c.address.city" {
		t.Errorf("SourcePaths[0]: got %q, want %q", got, "c.address.city")
	}
}

func TestAnalyzeBracketAccess(t *testing.T) {
	sel := parseSelect(t, "SELECT c.addresses[1].country FROM c")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if len(p.SourcePaths) != 1 {
		t.Fatalf("SourcePaths: got %d, want 1", len(p.SourcePaths))
	}
	if got := pathStr(p.SourcePaths[0]); got != "c.addresses[1].country" {
		t.Errorf("SourcePaths[0]: got %q, want %q", got, "c.addresses[1].country")
	}
}

func TestAnalyzeBracketStringAccess(t *testing.T) {
	sel := parseSelect(t, `SELECT c["field"] FROM c`)
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if len(p.SourcePaths) != 1 {
		t.Fatalf("SourcePaths: got %d, want 1", len(p.SourcePaths))
	}
	if got := pathStr(p.SourcePaths[0]); got != "c.field" {
		t.Errorf("SourcePaths[0]: got %q, want %q", got, "c.field")
	}
}

func TestAnalyzeExpressionMultiplePaths(t *testing.T) {
	sel := parseSelect(t, "SELECT c.name ?? c.nickname AS displayName FROM c")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if p.Name != "displayName" {
		t.Errorf("Name: got %q, want %q", p.Name, "displayName")
	}
	if len(p.SourcePaths) != 2 {
		t.Fatalf("SourcePaths: got %d, want 2", len(p.SourcePaths))
	}
}

func TestAnalyzeFunctionCall(t *testing.T) {
	sel := parseSelect(t, "SELECT CONCAT(c.first, c.last) AS fullName FROM c")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if p.Name != "fullName" {
		t.Errorf("Name: got %q, want %q", p.Name, "fullName")
	}
	if len(p.SourcePaths) != 2 {
		t.Fatalf("SourcePaths: got %d, want 2", len(p.SourcePaths))
	}
}

func TestAnalyzeUDFCall(t *testing.T) {
	sel := parseSelect(t, "SELECT udf.myFunc(c.name) AS result FROM c")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if p.Name != "result" {
		t.Errorf("Name: got %q, want %q", p.Name, "result")
	}
	if len(p.SourcePaths) != 1 {
		t.Fatalf("SourcePaths: got %d, want 1", len(p.SourcePaths))
	}
	if got := pathStr(p.SourcePaths[0]); got != "c.name" {
		t.Errorf("SourcePaths[0]: got %q, want %q", got, "c.name")
	}
}

func TestAnalyzeWherePredicate(t *testing.T) {
	sel := parseSelect(t, `SELECT * FROM c WHERE c.country = "US"`)
	qa := analysis.Analyze(sel)
	if !qa.SelectStar {
		t.Error("SelectStar: got false, want true")
	}
	if len(qa.Predicates) != 1 {
		t.Fatalf("Predicates: got %d, want 1", len(qa.Predicates))
	}
	if got := pathStr(qa.Predicates[0]); got != "c.country" {
		t.Errorf("Predicates[0]: got %q, want %q", got, "c.country")
	}
}

func TestAnalyzeWhereMultiplePredicates(t *testing.T) {
	sel := parseSelect(t, "SELECT * FROM c WHERE c.age > 18 AND c.active = true")
	qa := analysis.Analyze(sel)
	if len(qa.Predicates) != 2 {
		t.Fatalf("Predicates: got %d, want 2", len(qa.Predicates))
	}
	paths := map[string]bool{}
	for _, p := range qa.Predicates {
		paths[pathStr(p)] = true
	}
	if !paths["c.age"] {
		t.Error("missing predicate c.age")
	}
	if !paths["c.active"] {
		t.Error("missing predicate c.active")
	}
}

func TestAnalyzeWhereBetween(t *testing.T) {
	sel := parseSelect(t, "SELECT * FROM c WHERE c.population BETWEEN 100000 AND 5000000")
	qa := analysis.Analyze(sel)
	if len(qa.Predicates) != 1 {
		t.Fatalf("Predicates: got %d, want 1", len(qa.Predicates))
	}
	if got := pathStr(qa.Predicates[0]); got != "c.population" {
		t.Errorf("Predicates[0]: got %q, want %q", got, "c.population")
	}
}

func TestAnalyzeWhereIn(t *testing.T) {
	sel := parseSelect(t, `SELECT * FROM c WHERE c.country IN ("US", "UK")`)
	qa := analysis.Analyze(sel)
	if len(qa.Predicates) != 1 {
		t.Fatalf("Predicates: got %d, want 1", len(qa.Predicates))
	}
	if got := pathStr(qa.Predicates[0]); got != "c.country" {
		t.Errorf("Predicates[0]: got %q, want %q", got, "c.country")
	}
}

func TestAnalyzeJoin(t *testing.T) {
	sel := parseSelect(t, "SELECT p.name, t.tag FROM products p JOIN t IN p.tags")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 2 {
		t.Fatalf("Projections: got %d, want 2", len(qa.Projections))
	}
	// p.name -> products.name
	if len(qa.Projections[0].SourcePaths) != 1 {
		t.Fatalf("Projections[0].SourcePaths: got %d, want 1", len(qa.Projections[0].SourcePaths))
	}
	if got := pathStr(qa.Projections[0].SourcePaths[0]); got != "products.name" {
		t.Errorf("Projections[0] path: got %q, want %q", got, "products.name")
	}
	// t.tag -> products.tags.tag
	if len(qa.Projections[1].SourcePaths) != 1 {
		t.Fatalf("Projections[1].SourcePaths: got %d, want 1", len(qa.Projections[1].SourcePaths))
	}
	if got := pathStr(qa.Projections[1].SourcePaths[0]); got != "products.tags.tag" {
		t.Errorf("Projections[1] path: got %q, want %q", got, "products.tags.tag")
	}
}

func TestAnalyzeJoinWherePredicate(t *testing.T) {
	sel := parseSelect(t, "SELECT p.name FROM products p JOIN t IN p.tags WHERE t.active = true")
	qa := analysis.Analyze(sel)
	if len(qa.Predicates) != 1 {
		t.Fatalf("Predicates: got %d, want 1", len(qa.Predicates))
	}
	if got := pathStr(qa.Predicates[0]); got != "products.tags.active" {
		t.Errorf("Predicates[0]: got %q, want %q", got, "products.tags.active")
	}
}

func TestAnalyzeNestedJoin(t *testing.T) {
	sel := parseSelect(t, "SELECT s.size FROM products p JOIN t IN p.tags JOIN s IN t.sizes")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if len(p.SourcePaths) != 1 {
		t.Fatalf("SourcePaths: got %d, want 1", len(p.SourcePaths))
	}
	if got := pathStr(p.SourcePaths[0]); got != "products.tags.sizes.size" {
		t.Errorf("SourcePaths[0]: got %q, want %q", got, "products.tags.sizes.size")
	}
}

func TestAnalyzeSelectValue(t *testing.T) {
	sel := parseSelect(t, "SELECT VALUE c.name FROM c")
	qa := analysis.Analyze(sel)
	if qa.SelectStar {
		t.Error("SelectStar: got true, want false")
	}
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	p := qa.Projections[0]
	if len(p.SourcePaths) != 1 {
		t.Fatalf("SourcePaths: got %d, want 1", len(p.SourcePaths))
	}
	if got := pathStr(p.SourcePaths[0]); got != "c.name" {
		t.Errorf("SourcePaths[0]: got %q, want %q", got, "c.name")
	}
}

func TestAnalyzeNoFrom(t *testing.T) {
	sel := parseSelect(t, "SELECT 1")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	if len(qa.Projections[0].SourcePaths) != 0 {
		t.Errorf("SourcePaths: got %d, want 0", len(qa.Projections[0].SourcePaths))
	}
}

func TestAnalyzeValueCount(t *testing.T) {
	sel := parseSelect(t, "SELECT VALUE COUNT(1) FROM c")
	qa := analysis.Analyze(sel)
	if len(qa.Projections) != 1 {
		t.Fatalf("Projections: got %d, want 1", len(qa.Projections))
	}
	if len(qa.Projections[0].SourcePaths) != 0 {
		t.Errorf("SourcePaths: got %d, want 0", len(qa.Projections[0].SourcePaths))
	}
}

// TestAnalyzeNamesAndSubqueries pins the names Cosmos DB returns items under
// and the sources resolved through aliases and subqueries, which
// testdata/span.tsv holds to the emulator, and the predicates of subqueries,
// which it does not judge.
func TestAnalyzeNamesAndSubqueries(t *testing.T) {
	type proj struct{ name, paths string }
	for _, tc := range []struct {
		sql        string
		want       []proj
		star       string // StarPaths, when SELECT * stays a star
		predicates string
	}{
		{sql: `SELECT UPPER(c.name), c.name, c.tags[0], LOWER(c.nick) AS l, [c.n] FROM c`,
			want: []proj{{"$1", "c.name"}, {"name", "c.name"}, {"$2", "c.tags[0]"}, {"l", "c.nick"}, {"$3", "c.n"}}},
		{sql: `SELECT c FROM container c`, want: []proj{{"c", "container"}}},
		{sql: `SELECT t FROM c JOIN t IN c.tags`, want: []proj{{"t", "c.tags"}}},
		{sql: `SELECT VALUE c.name FROM c`, want: []proj{{"", "c.name"}}},
		{sql: `SELECT a.city, address.zip FROM c.address a JOIN address IN c.address`,
			want: []proj{{"city", "c.address.city"}, {"zip", "c.address.zip"}}},
		{sql: `SELECT {"k": c.name}.k FROM c`, want: []proj{{"k", "c.name"}}},
		{sql: `SELECT {"k": {"j": c.address}}.k.j.city, {"k": c.name}.x, [c.a, c.b][1] FROM c`,
			want: []proj{{"city", "c.address.city"}, {"x", ""}, {"$1", "c.b"}}},
		{sql: `SELECT s.k, t.o.k FROM (SELECT VALUE {"k": c.name} FROM c) s JOIN (SELECT {"k": c.nick} AS o FROM c) t`,
			want: []proj{{"k", "c.name"}, {"k", "c.nick"}}},
		{sql: `SELECT * FROM (SELECT VALUE {"a": c.name, "b": c.nick} FROM c) s`, want: []proj{{"a", "c.name"}, {"b", "c.nick"}}},
		{sql: `SELECT ARRAY(SELECT VALUE {"k": x.name} FROM x IN c.tags)[0].k AS k FROM c`, want: []proj{{"k", "c.tags.name"}}},
		{sql: `SELECT t.k FROM (SELECT VALUE [{"k": c.name}, {"k": c.nick}] FROM c) arr JOIN t IN arr`,
			want: []proj{{"k", "c.name c.nick"}}},
		{sql: `SELECT ARRAY_CONCAT([c.name], [c.nick])[1] AS n, ARRAY_SLICE([c.name, c.nick], 1, 1)[0] AS m FROM c`,
			want: []proj{{"n", "c.name[1] c.nick[1] c.name c.nick"}, {"m", "c.name[0] c.nick[0] c.name c.nick"}}},
		{sql: `SELECT * FROM (SELECT VALUE {"k": c.name} ?? {"k": c.nick, "j": c.n} FROM c) s`,
			want: []proj{{"k", "c.name c.nick"}, {"j", "c.n"}}},
		{sql: `SELECT s.k FROM (SELECT * FROM (SELECT VALUE {"k": c.name} ?? {"k": c.nick} FROM c) s) s`,
			want: []proj{{"k", "c.name c.nick"}}},
		{sql: `SELECT (c.address ?? c.home).city AS city FROM c`, want: []proj{{"city", "c.address.city c.home.city"}}},
		{sql: `SELECT ARRAY(SELECT VALUE t.name FROM t IN c.tags WHERE t.ssn = "x") AS n FROM c`,
			want: []proj{{"n", "c.tags.name"}}, predicates: "c.tags.ssn"},
		{sql: `SELECT c.name FROM c WHERE EXISTS(SELECT VALUE t FROM t IN c.tags WHERE t.ssn = "x")`,
			want: []proj{{"name", "c.name"}}, predicates: "c.tags.ssn"},
		{sql: `SELECT s.city, s FROM (SELECT c.name, c.address.city FROM c) s`,
			want: []proj{{"city", "c.address.city"}, {"s", "c.name c.address.city"}}},
		{sql: `SELECT * FROM (SELECT c.name AS n FROM c) s`, want: []proj{{"n", "c.name"}}},
		{sql: `SELECT s.zip FROM (SELECT VALUE c.address FROM c) s`, want: []proj{{"zip", "c.address.zip"}}},
		{sql: `SELECT t.name FROM c JOIN (SELECT VALUE x FROM x IN c.tags) t`, want: []proj{{"name", "c.tags.name"}}},
		{sql: `SELECT * FROM t IN c.tags`, star: "c.tags"},
		{sql: `SELECT * FROM (SELECT VALUE c.address FROM c) s`, star: "c.address"},
		{sql: `SELECT * FROM root`, star: "root"},
	} {
		qa := analysis.Analyze(parseSelect(t, tc.sql))
		join := func(fps []analysis.FieldPath) string {
			var s []string
			for _, fp := range fps {
				s = append(s, fp.String())
			}
			return strings.Join(s, " ")
		}
		var got []proj
		for _, p := range qa.Projections {
			got = append(got, proj{p.Name, join(p.SourcePaths)})
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: projections %v, want %v", tc.sql, got, tc.want)
		}
		if star := join(qa.StarPaths); qa.SelectStar != (tc.star != "") || star != tc.star {
			t.Errorf("%s: SelectStar %v over %q, want over %q", tc.sql, qa.SelectStar, star, tc.star)
		}
		if p := join(qa.Predicates); p != tc.predicates {
			t.Errorf("%s: predicates %q, want %q", tc.sql, p, tc.predicates)
		}
	}
}

func TestAnalyzeQuery(t *testing.T) {
	if qa, err := analysis.AnalyzeQuery(" \n\t"); qa != nil || err != nil {
		t.Fatalf("AnalyzeQuery(blank) = %+v, %v", qa, err)
	}
	qa, err := analysis.AnalyzeQuery("SELECT c.id FROM c WHERE c.age > 18")
	if err != nil || len(qa.Projections) != 1 || qa.Projections[0].Name != "id" || len(qa.Predicates) != 1 {
		t.Fatalf("AnalyzeQuery = %+v, %v", qa, err)
	}
	var parseErr *parser.ParseError
	if _, err := analysis.AnalyzeQuery("SELCT * FRM c"); !errors.As(err, &parseErr) {
		t.Fatalf("AnalyzeQuery(invalid) error = %v", err)
	}
}
