package analysis

import "testing"

// TestStripDatashareQualifier holds the rewrite a datashare query needs to
// what a shared object is addressed by: the database's name comes off an
// object reference and nothing else changes.
func TestStripDatashareQualifier(t *testing.T) {
	for _, tc := range []struct {
		name      string
		statement string
		want      string
	}{
		{
			name:      "a qualified table loses the database",
			statement: `SELECT * FROM shared.facts`,
			want:      `SELECT * FROM facts`,
		},
		{
			name:      "a quoted database name loses it too",
			statement: `SELECT * FROM "shared".facts JOIN shared.dims ON true`,
			want:      `SELECT * FROM facts JOIN dims ON true`,
		},
		{
			name:      "every reference in a statement is rewritten",
			statement: `SELECT * FROM shared.facts WHERE id IN (SELECT id FROM shared.dims)`,
			want:      `SELECT * FROM facts WHERE id IN (SELECT id FROM dims)`,
		},
		{
			name:      "a literal that spells the same text is left alone",
			statement: `SELECT 'shared.facts' AS name FROM shared.facts`,
			want:      `SELECT 'shared.facts' AS name FROM facts`,
		},
		{
			name:      "a comment that spells the same text is left alone",
			statement: "SELECT * -- shared.facts\nFROM shared.facts",
			want:      "SELECT * -- shared.facts\nFROM facts",
		},
		{
			name:      "a column qualifier is not a database qualifier",
			statement: `SELECT shared.id FROM facts AS shared`,
			want:      `SELECT shared.id FROM facts AS shared`,
		},
		{
			name:      "a schema-qualified name keeps its schema",
			statement: `SELECT * FROM shared.app.facts`,
			want:      `SELECT * FROM app.facts`,
		},
		{
			name:      "a schema named like the database keeps its name",
			statement: `SELECT * FROM shared.shared.facts`,
			want:      `SELECT * FROM shared.facts`,
		},
		{
			name:      "a longer identifier that ends in the database's name is left alone",
			statement: `SELECT * FROM not_shared.facts`,
			want:      `SELECT * FROM not_shared.facts`,
		},
		{
			name:      "a quoted name in another case is another database",
			statement: `SELECT * FROM "SHARED".facts`,
			want:      `SELECT * FROM "SHARED".facts`,
		},
		{
			name:      "an expression's FROM does not open a relation list",
			statement: `SELECT EXTRACT(day FROM shared.ts) FROM app.a AS shared`,
			want:      `SELECT EXTRACT(day FROM shared.ts) FROM app.a AS shared`,
		},
		{
			name:      "a relation inside a subquery is rewritten",
			statement: `SELECT z FROM app.a WHERE id IN (SELECT id FROM shared.b)`,
			want:      `SELECT z FROM app.a WHERE id IN (SELECT id FROM b)`,
		},
		{
			name:      "a function call before a relation does not hide it",
			statement: `SELECT EXTRACT(day FROM shared.ts) FROM shared.facts`,
			want:      `SELECT EXTRACT(day FROM shared.ts) FROM facts`,
		},
		{
			name:      "a relation after a subquery is still in the relation list",
			statement: `SELECT * FROM (SELECT 1) AS x, shared.t`,
			want:      `SELECT * FROM (SELECT 1) AS x, t`,
		},
		{
			name:      "a derived table's alias is not the database's name",
			statement: `SELECT p FROM (SELECT products FROM app.orders) AS shared, shared.products AS p`,
			want:      `SELECT p FROM (SELECT products FROM app.orders) AS shared, shared.products AS p`,
		},
		{
			name:      "a relation alias's SUPER column is not the database's name",
			statement: `SELECT p FROM app.orders AS shared, shared.products AS p`,
			want:      `SELECT p FROM app.orders AS shared, shared.products AS p`,
		},
		{
			// A qualifier that names an alias is left alone: the alias could be
			// a relation's column, so the database's name is not assumed.
			name:      "a bare alias's name is left alone too",
			statement: `SELECT shared.id FROM app.orders shared, shared.facts`,
			want:      `SELECT shared.id FROM app.orders shared, shared.facts`,
		},
		{
			name:      "a function argument is not a relation list",
			statement: `SELECT up.product FROM app.orders AS shared, UNNEST(shared.products) AS up(product)`,
			want:      `SELECT up.product FROM app.orders AS shared, UNNEST(shared.products) AS up(product)`,
		},
		{
			name:      "QUALIFY ends the relation list",
			statement: `SELECT shared.id FROM app.a AS shared, app.b AS b QUALIFY ROW_NUMBER() OVER (PARTITION BY shared.id ORDER BY shared.id) = 1`,
			want:      `SELECT shared.id FROM app.a AS shared, app.b AS b QUALIFY ROW_NUMBER() OVER (PARTITION BY shared.id ORDER BY shared.id) = 1`,
		},
		{
			name:      "a relation after a joined subquery is rewritten",
			statement: `SELECT * FROM shared.a JOIN (SELECT 1 AS n) AS s ON true JOIN shared.b ON true`,
			want:      `SELECT * FROM a JOIN (SELECT 1 AS n) AS s ON true JOIN b ON true`,
		},
		{
			name:      "a quoted database name right after a keyword keeps the keyword apart",
			statement: `SELECT * FROM"shared".facts JOIN"shared"."dims" ON true`,
			want:      `SELECT * FROM facts JOIN"dims" ON true`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := StripDatashareQualifier(tc.statement, "shared"); got != tc.want {
				t.Errorf("StripDatashareQualifier(%q) = %q, want %q", tc.statement, got, tc.want)
			}
		})
	}
}
