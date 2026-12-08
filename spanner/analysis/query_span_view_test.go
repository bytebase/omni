package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/metadata"
)

// viewSchemas is a database as spanner/driver's sync stores it: two tables, a
// view over both, a view over that view with a derived column, a view in a
// named schema, and a view whose definition reads its own name.
func viewSchemas() []*metadata.SchemaMetadata {
	columns := func(names ...string) []*metadata.ColumnMetadata {
		var out []*metadata.ColumnMetadata
		for _, n := range names {
			out = append(out, &metadata.ColumnMetadata{Name: n})
		}
		return out
	}
	return []*metadata.SchemaMetadata{
		{
			Tables: []*metadata.TableMetadata{
				{Name: "Customers", Columns: columns("Id", "Email")},
				{Name: "Orders", Columns: columns("CustomerId", "Amount")},
			},
			Views: []*metadata.ViewMetadata{
				{
					Name:       "CustomerOrders",
					Definition: "SELECT c.Id, c.Email, o.Amount FROM Customers AS c JOIN Orders AS o ON c.Id = o.CustomerId",
					Columns:    columns("Id", "Email", "Amount"),
				},
				{
					Name:       "BigOrders",
					Definition: "SELECT co.Id, UPPER(co.Email) AS Shout FROM CustomerOrders AS co WHERE co.Amount > 100",
					Columns:    columns("Id", "Shout"),
				},
				{
					Name:       "Loop",
					Definition: "SELECT a FROM Loop",
					Columns:    columns("a"),
				},
			},
		},
		{
			Name: "sales",
			Views: []*metadata.ViewMetadata{{
				Name:       "Contacts",
				Definition: "SELECT c.Email AS Mail FROM Customers AS c",
				Columns:    columns("Mail"),
			}},
		},
	}
}

// TestViewLineageReachesBaseColumns: a column read through a view names the
// base table column it comes from, through nested views, so a semantic type on
// the table masks it.
func TestViewLineageReachesBaseColumns(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT id, shout FROM bigorders", "db", viewSchemas())
	require.Len(t, span.Results, 2)
	require.Equal(t, []string{"BigOrders.Id", "CustomerOrders.Id", "Customers.Id"}, sourcesOf(span.Results[0]))
	require.Equal(t, []string{"BigOrders.Shout", "CustomerOrders.Email", "Customers.Email"}, sourcesOf(span.Results[1]))

	span = resolvePin(t, spannerResolveOptions(), "SELECT b.Shout, c.Id FROM BigOrders AS b JOIN Customers AS c ON b.Id = c.Id", "db", viewSchemas())
	require.Equal(t, []string{"BigOrders.Shout", "CustomerOrders.Email", "Customers.Email"}, sourcesOf(span.Results[0]))
	require.Equal(t, []string{"Customers.Id"}, sourcesOf(span.Results[1]))
}

// TestViewInNamedSchema: a view in a named schema resolves its definition as a
// query does, in the default schema.
func TestViewInNamedSchema(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT * FROM SALES.contacts", "db", viewSchemas())
	require.Len(t, span.Results, 1)
	require.Equal(t, []string{"Customers.Email", "sales.Contacts.Mail"}, sourcesOf(span.Results[0]))
}

// TestViewStarIsNoPlainField: a star over a view is a plain field only where
// the view's column is: the view's query passes Id through but transforms
// Email.
func TestViewStarIsNoPlainField(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT * FROM BigOrders", "db", viewSchemas())
	require.Len(t, span.Results, 2)
	require.True(t, span.Results[0].IsPlainField)
	require.False(t, span.Results[1].IsPlainField)
	require.Equal(t, []string{"BigOrders.Shout", "CustomerOrders.Email", "Customers.Email"}, sourcesOf(span.Results[1]))
}

// TestSelfReadingViewStops: a definition that reaches its own view (which
// Spanner refuses to store, but metadata can hold) stops there.
func TestSelfReadingViewStops(t *testing.T) {
	span := resolvePin(t, spannerResolveOptions(), "SELECT a FROM Loop", "db", viewSchemas())
	require.Equal(t, []string{"Loop.a"}, sourcesOf(span.Results[0]))
}
