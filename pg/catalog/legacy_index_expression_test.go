package catalog

import (
	"strings"
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/parser"
)

func TestStripMatchedOuterParens(t *testing.T) {
	cases := []struct {
		in       string
		want     string
		stripped bool
	}{
		{"(a)", "a", true},
		{"(payload ->> 'k'::text)", "payload ->> 'k'::text", true},
		{"((a))", "(a)", true},
		{"(a + b)", "a + b", true},
		{"a + b", "a + b", false},
		{"(a)+(b)", "(a)+(b)", false},
		{"('(' || name || ')')", "'(' || name || ')'", true},
		{`("name" || ' x')`, `"name" || ' x'`, true},
		{"(", "(", false},
		{")", ")", false},
		{"", "", false},
		{"(a", "(a", false},
		{"a)", "a)", false},
		{"($$)$$ || a)", "$$)$$ || a", true},
		{"($tag$($tag$)", "$tag$($tag$", true},
		{"($$)$$)(a)", "($$)$$)(a)", false},
		{`(E'\'' || ')')`, `E'\'' || ')'`, true},
		{"(a /* ) */)", "a /* ) */", true},
		{"($$)", "($$)", false},
	}
	for _, c := range cases {
		got, ok := stripMatchedOuterParens(c.in)
		if got != c.want || ok != c.stripped {
			t.Errorf("stripMatchedOuterParens(%q) = (%q, %v); want (%q, %v)",
				c.in, got, ok, c.want, c.stripped)
		}
	}
}

func TestIsBareColumnIdent(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"name", true},
		{"  name  ", true},
		{"_col", true},
		{"col1", true},
		{"col$1", true},
		{"a$b$c", true},
		{"$col", false},
		{"naïve", true},
		{"café", true},
		{"名前", true},
		{"1col", false},
		{`"Name"`, true},
		{`"has ""quote"" inside"`, true},
		{"name + 1", false},
		{"payload ->> 'k'", false},
		{"(name)", false},
		{"lower(name)", false},
		{"name.other", false},
		{"1name", false},
		{"", false},
		{`""`, false},
		{`"a`, false},
		{`a"`, false},
		{"true", false},
		{"FALSE", false},
		{"null", false},
		{"current_date", false},
		{"left", false},
		{`"true"`, true},
		{"int", true},
		{"action", true},
	}
	for _, c := range cases {
		if got := isBareColumnIdent(c.s); got != c.want {
			t.Errorf("isBareColumnIdent(%q) = %v; want %v", c.s, got, c.want)
		}
	}
}

func TestIsBareFunctionCall(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"lower(name)", true},
		{"coalesce(a, b)", true},
		{"substring(name, 1, 3)", true},
		{"public.foo(a)", true},
		{"lower (name)", true},
		{"  lower(name)  ", true},
		{"name", false},
		{"name + 1", false},
		{"(lower(name))", false},
		{"lower(name) + 1", false},
		{"(name)", false},
		{"", false},
		{"1lower(name)", false},
		{"f$x(a)", false},
		{"lower(name) + abs(score)", false},
		{"abs(x) - abs(y)", false},
		{"f() OR g()", false},
		{"coalesce(a, b) || coalesce(c, d)", false},
		{"coalesce(lower(name), upper(name))", true},
		{"f(g(h(x)))", true},
		{"left(name, 2)", true},
		{"NOT (a > 1)", false},
		{"ARRAY(a)", false},
		{"length($$)$$)", true},
		{"length($tag$)$tag$)", true},
		{"length($$($$) + length($$)$$)", false},
		{"length($tag$($tag$) + length($tag$)$tag$)", false},
		{"f(a /* ) */)", true},
	}
	for _, c := range cases {
		if got := isBareFunctionCall(c.s); got != c.want {
			t.Errorf("isBareFunctionCall(%q) = %v; want %v", c.s, got, c.want)
		}
	}
}

func TestCanonicalizeIndexKeyExpression(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		// Canonical forms round-trip unchanged.
		{"id", "id"},
		{`"Name"`, `"Name"`},
		{"lower(name)", "lower(name)"},
		{"coalesce(a, b)", "coalesce(a, b)"},
		{"(payload ->> 'k'::text)", "(payload ->> 'k'::text)"},
		{"(id + 1)", "(id + 1)"},
		{"(name::text)", "(name::text)"},

		// Expressions stored without their parentheses are wrapped.
		{"payload ->> 'k'::text", "(payload ->> 'k'::text)"},
		{"id + 1", "(id + 1)"},
		{"name::text", "(name::text)"},
		{"a || b || c", "(a || b || c)"},
		{"a @> b", "(a @> b)"},

		// Over-wrapped expressions collapse to one pair.
		{"((payload ->> 'k'))", "(payload ->> 'k')"},
		{"((id + 1))", "(id + 1)"},
		{"(lower(name))", "lower(name)"},

		{"  id  ", "id"},
		{"  (a + b)  ", "(a + b)"},

		{"lower(name) + abs(score)", "(lower(name) + abs(score))"},
		{"abs(x) - abs(y)", "(abs(x) - abs(y))"},
		{"f() OR g()", "(f() OR g())"},

		{"(true)", "(true)"},
		{"((false))", "(false)"},
		{"null", "(null)"},
		{`("true")`, `"true"`},
		{"(NOT (a > 1))", "(NOT (a > 1))"},
		{"NOT (a > 1)", "(NOT (a > 1))"},
		{"(left(name, 2))", "left(name, 2)"},
		{"ROW(a, b)", "(ROW(a, b))"},
		{"(ROW(a, b))", "(ROW(a, b))"},
		{"row(a)", "(row(a))"},
		{"(COALESCE(a, b))", "COALESCE(a, b)"},
		{"EXTRACT(year FROM a)", "EXTRACT(year FROM a)"},
		{"row.f(a)", "row.f(a)"},

		{"(length($$($$) + length($$)$$))", "(length($$($$) + length($$)$$))"},
		{"length($$($$) + length($$)$$)", "(length($$($$) + length($$)$$))"},
		{"(($tag$)$tag$ || name))", "($tag$)$tag$ || name)"},
		{"(length($$)$$))", "length($$)$$)"},

		{"", ""},
	}
	for _, c := range cases {
		got := CanonicalizeIndexKeyExpression(c.in)
		if got != c.want {
			t.Errorf("CanonicalizeIndexKeyExpression(%q) = %q; want %q", c.in, got, c.want)
		}
		if again := CanonicalizeIndexKeyExpression(got); again != got {
			t.Errorf("CanonicalizeIndexKeyExpression(%q) = %q; not idempotent", got, again)
		}
		if got == "" {
			continue
		}
		if _, err := parser.Parse("CREATE INDEX i ON t (" + got + ")"); err != nil {
			t.Errorf("CREATE INDEX with %q does not parse: %v", got, err)
		}
	}
}

// TestCanonicalizedIndexEmissionParses checks that every expression family a
// functional index can hold renders as parseable DDL after canonicalization,
// whether it was stored canonical or without its parentheses (BYT-9261).
func TestCanonicalizedIndexEmissionParses(t *testing.T) {
	exprs := []string{
		"name",
		`"Name"`,
		"lower(name)",
		"coalesce(a, b)",
		"payload ->> 'k'::text",
		"payload -> 'k'",
		"payload #> '{a,b}'",
		"payload #>> '{a,b}'",
		"name::text",
		"first_name || ' ' || last_name",
		"a + 1",
		"a - b",
		"a = 1",
		"name ~ '^foo'",
		"name ~* 'foo'",
		`payload @> '{"k":1}'::jsonb`,
		"tags <@ ARRAY['a','b']",
	}

	for _, expr := range exprs {
		for _, stored := range []string{expr, "(" + expr + ")"} {
			meta := &metadatapb.DatabaseSchemaMetadata{
				Name: "db",
				Schemas: []*metadatapb.SchemaMetadata{{
					Name: "public",
					Tables: []*metadatapb.TableMetadata{{
						Name: "t",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "a", Position: 1, Type: "integer"},
							{Name: "b", Position: 2, Type: "integer"},
							{Name: "name", Position: 3, Type: "text"},
							{Name: "first_name", Position: 4, Type: "text"},
							{Name: "last_name", Position: 5, Type: "text"},
							{Name: "tags", Position: 6, Type: "text[]"},
							{Name: "payload", Position: 7, Type: "jsonb"},
						},
						Indexes: []*metadatapb.IndexMetadata{{
							Name:        "idx",
							Type:        "btree",
							Expressions: []string{stored},
						}},
					}},
				}},
			}
			CanonicalizeIndexExpressions(meta)
			ddl, err := DatabaseDefinition(meta, DefinitionOptions{})
			if err != nil {
				t.Fatalf("DatabaseDefinition(stored=%q): %v", stored, err)
			}
			if _, err := parser.Parse(ddl); err != nil {
				t.Errorf("parse failed for stored=%q:\n  DDL: %s\n  err: %v", stored, indexLine(ddl), err)
			}
		}
	}
}

func TestCanonicalizeIndexExpressionsPartitionAndMaterializedView(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Name: "public",
			Tables: []*metadatapb.TableMetadata{{
				Name: "t",
				Partitions: []*metadatapb.TablePartitionMetadata{{
					Name: "t_p1",
					Indexes: []*metadatapb.IndexMetadata{{
						Name:        "partition_idx",
						Expressions: []string{"payload ->> 'k'::text"},
					}},
					Subpartitions: []*metadatapb.TablePartitionMetadata{{
						Name: "t_p1_sub",
						Indexes: []*metadatapb.IndexMetadata{{
							Name:        "subpartition_idx",
							Expressions: []string{"a + b"},
						}},
					}},
				}},
			}},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{{
				Name: "mv",
				Indexes: []*metadatapb.IndexMetadata{{
					Name:        "mv_idx",
					Expressions: []string{"lower(name)"},
				}},
			}},
		}},
	}

	CanonicalizeIndexExpressions(meta)

	got := []string{
		meta.Schemas[0].Tables[0].Partitions[0].Indexes[0].Expressions[0],
		meta.Schemas[0].Tables[0].Partitions[0].Subpartitions[0].Indexes[0].Expressions[0],
		meta.Schemas[0].MaterializedViews[0].Indexes[0].Expressions[0],
	}
	want := []string{
		"(payload ->> 'k'::text)",
		"(a + b)",
		"lower(name)",
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("slot %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestCanonicalizedMultiFileIndexExpressionsParse(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Name: "public",
			Tables: []*metadatapb.TableMetadata{{
				Name: "t",
				Columns: []*metadatapb.ColumnMetadata{
					{Name: "a", Position: 1, Type: "integer"},
					{Name: "b", Position: 2, Type: "integer"},
					{Name: "payload", Position: 3, Type: "jsonb"},
				},
				Indexes: []*metadatapb.IndexMetadata{{
					Name:        "t_legacy_idx",
					Type:        "btree",
					Expressions: []string{"payload ->> 'k'::text"},
				}},
				Partitions: []*metadatapb.TablePartitionMetadata{{
					Name:       "t_p1",
					Expression: "RANGE (a)",
					Indexes: []*metadatapb.IndexMetadata{{
						Name:        "t_p1_legacy_idx",
						Type:        "btree",
						Expressions: []string{"a + b"},
					}},
				}},
			}},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{{
				Name:       "mv",
				Definition: "SELECT 1 AS x",
				Indexes: []*metadatapb.IndexMetadata{{
					Name:        "mv_legacy_idx",
					Type:        "btree",
					Expressions: []string{"payload ->> 'k'::text"},
				}},
			}},
		}},
	}

	CanonicalizeIndexExpressions(meta)
	files, err := MultiFileDefinition(meta)
	if err != nil {
		t.Fatalf("MultiFileDefinition: %v", err)
	}

	var sawIndex bool
	for _, f := range files {
		if !strings.Contains(f.Content, "CREATE INDEX") && !strings.Contains(f.Content, "CREATE UNIQUE INDEX") {
			continue
		}
		sawIndex = true
		if _, err := parser.Parse(f.Content); err != nil {
			t.Errorf("parse failed for %s:\n%s\nerr: %v", f.Name, f.Content, err)
		}
	}
	if !sawIndex {
		t.Fatal("no CREATE INDEX emitted in multi-file output; test setup is wrong")
	}
}

func indexLine(ddl string) string {
	for ln := range strings.SplitSeq(ddl, "\n") {
		trimmed := strings.TrimSpace(ln)
		if strings.HasPrefix(trimmed, "CREATE INDEX") || strings.HasPrefix(trimmed, "CREATE UNIQUE INDEX") {
			return trimmed
		}
	}
	return ""
}
