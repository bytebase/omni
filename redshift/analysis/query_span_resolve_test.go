package analysis

import (
	"context"
	"fmt"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/redshift"
	"github.com/stretchr/testify/require"
)

func TestRedshiftQuerySpanSupportedShapes(t *testing.T) {
	q := newQuerySpanResolver("db", []string{"analytics", "public"}, redshiftQuerySpanContext(t))

	tests := []struct {
		name             string
		statement        string
		wantResults      []ResolvedQuerySpanResult
		wantSource       []ColumnResource
		wantPredicate    []ColumnResource
		wantNotFoundText string
	}{
		{
			name:      "plain columns and expression",
			statement: "SELECT id, amount AS total, amount + tax AS gross FROM orders WHERE status = 'open'",
			wantResults: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
				{Name: "total", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "amount"}}), IsPlainField: true},
				{Name: "gross", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{
					{Database: "db", Schema: "public", Table: "orders", Column: "amount"},
					{Database: "db", Schema: "public", Table: "orders", Column: "tax"},
				})},
			},
			wantSource: []ColumnResource{
				{Database: "db", Schema: "public", Table: "orders"},
			},
			wantPredicate: []ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "status"}},
		},
		{
			name:      "schema-qualified external table",
			statement: "SELECT external_id FROM spectrum.spectrum_orders",
			wantResults: []ResolvedQuerySpanResult{
				{Name: "external_id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "spectrum", Table: "spectrum_orders", Column: "external_id"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{{Database: "db", Schema: "spectrum", Table: "spectrum_orders"}},
		},
		{
			name:      "cte lineage",
			statement: "WITH q(x) AS (SELECT id FROM orders) SELECT x FROM q",
			wantResults: []ResolvedQuerySpanResult{
				{Name: "x", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{
				{Database: "db", Schema: "public", Table: "orders"},
			},
		},
		{
			name:      "view definition lineage",
			statement: "SELECT id, amount FROM active_orders",
			wantResults: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
				{Name: "amount", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "amount"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{
				{Database: "db", Schema: "public", Table: "active_orders"},
			},
		},
		{
			name:             "missing relation returns NotFoundError span",
			statement:        "SELECT id FROM missing_orders",
			wantResults:      []ResolvedQuerySpanResult{},
			wantSource:       []ColumnResource{{Database: "db"}},
			wantNotFoundText: "missing_orders",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			span, err := q.getQuerySpan(test.statement)
			require.NoError(t, err)
			require.NotNil(t, span)
			require.Equal(t, Select, span.Type)
			require.Equal(t, test.wantResults, span.Results)
			require.Equal(t, redshiftSourceColumnSetFromList(test.wantSource), span.SourceColumns)
			require.Equal(t, redshiftSourceColumnSetFromList(test.wantPredicate), span.PredicateColumns)
			if test.wantNotFoundText != "" {
				require.Error(t, span.NotFoundError)
				require.ErrorContains(t, span.NotFoundError, test.wantNotFoundText)
			} else {
				require.NoError(t, span.NotFoundError)
			}
		})
	}
}

func TestRedshiftQuerySpanNonSelectTypes(t *testing.T) {
	q := newQuerySpanResolver("db", []string{"public"}, redshiftQuerySpanContext(t))

	tests := []struct {
		name      string
		statement string
		want      QueryType
	}{
		{
			name:      "copy is dml",
			statement: "COPY orders FROM 's3://bucket/orders.csv' IAM_ROLE 'arn:aws:iam::123456789012:role/redshift';",
			want:      DML,
		},
		{
			name:      "call is dml",
			statement: "CALL refresh_orders();",
			want:      DML,
		},
		{
			name:      "create table is ddl",
			statement: "CREATE TABLE created_orders(id int);",
			want:      DDL,
		},
		{
			name:      "comment is ddl",
			statement: "COMMENT ON TABLE orders IS 'hello';",
			want:      DDL,
		},
		{
			name:      "create user is ddl",
			statement: "CREATE USER report_user PASSWORD 'Password1';",
			want:      DDL,
		},
		{
			name:      "alter user is ddl",
			statement: "ALTER USER report_user RENAME TO report_user2;",
			want:      DDL,
		},
		{
			name:      "alter user options is ddl",
			statement: "ALTER USER report_user PASSWORD 'Password2';",
			want:      DDL,
		},
		{
			name:      "alter user set is ddl",
			statement: "ALTER USER report_user SET search_path TO public;",
			want:      DDL,
		},
		{
			name:      "drop user is ddl",
			statement: "DROP USER report_user;",
			want:      DDL,
		},
		{
			name:      "grant role is ddl",
			statement: "GRANT report_role TO report_user;",
			want:      DDL,
		},
		{
			name:      "show tables is information schema",
			statement: "SHOW TABLES;",
			want:      SelectInfoSchema,
		},
		{
			name:      "desc table is information schema",
			statement: "DESC TABLE orders;",
			want:      SelectInfoSchema,
		},
		{
			name:      "system table query is information schema",
			statement: "SELECT oid FROM pg_class;",
			want:      SelectInfoSchema,
		},
		{
			name:      "explain select is explain",
			statement: "EXPLAIN SELECT id FROM orders;",
			want:      Explain,
		},
		{
			name:      "explain analyze select has sources but no result columns",
			statement: "EXPLAIN ANALYZE SELECT id FROM orders;",
			want:      Select,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			span, err := q.getQuerySpan(test.statement)
			require.NoError(t, err)
			require.NotNil(t, span)
			require.Equal(t, test.want, span.Type)
			require.Empty(t, span.Results)
			if test.name == "explain analyze select has sources but no result columns" {
				require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders"}}), span.SourceColumns)
			} else {
				require.Empty(t, span.SourceColumns)
			}
		})
	}

	t.Run("unload is dml export with inner sources", func(t *testing.T) {
		span, err := q.getQuerySpan("UNLOAD ('SELECT id FROM orders WHERE status = ''open''') TO 's3://bucket/out' IAM_ROLE DEFAULT;")
		require.NoError(t, err)
		require.NotNil(t, span)
		require.Equal(t, DML, span.Type)
		require.Empty(t, span.Results)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders"}}), span.SourceColumns)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "status"}}), span.PredicateColumns)
	})
}

func TestRedshiftQuerySpanUsesPath(t *testing.T) {
	opts := redshiftQuerySpanContext(t)
	opts.SearchPath = []string{"public"}
	span, err := ResolveQuerySpan("SELECT id FROM orders", opts)
	require.NoError(t, err)
	require.NotNil(t, span)
	require.Equal(t, []ResolvedQuerySpanResult{
		{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
	}, span.Results)
}

func TestRedshiftQuerySpanUnsyncedDatabase(t *testing.T) {
	_, err := ResolveQuerySpan("SELECT id FROM orders", ResolveOptions{
		DefaultDatabase: "db",
		GetDatabaseMetadata: func(string) (*metadata.DatabaseSchemaMetadata, error) {
			return nil, nil
		},
	})
	require.ErrorContains(t, err, "database: db")
}

func TestRedshiftQuerySpanDefaultSearchPath(t *testing.T) {
	span, err := newQuerySpanResolver("db", nil, redshiftQuerySpanContext(t)).getQuerySpan("SELECT id FROM orders")
	require.NoError(t, err)
	require.Equal(t, []ResolvedQuerySpanResult{
		{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
	}, span.Results)
	require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders"}}), span.SourceColumns)
}

func TestRedshiftQuerySpanRootAndQueryTypeCoverage(t *testing.T) {
	q := newQuerySpanResolver("db", []string{"public"}, redshiftQuerySpanContext(t))

	t.Run("empty statement returns empty select span", func(t *testing.T) {
		span, err := q.getQuerySpan("")
		require.NoError(t, err)
		require.Equal(t, Select, span.Type)
		require.Empty(t, span.Results)
		require.Empty(t, span.SourceColumns)
	})

	t.Run("multiple statements are rejected", func(t *testing.T) {
		_, err := q.getQuerySpan("SELECT 1; SELECT 2;")
		require.ErrorContains(t, err, "expected exactly 1 statement")
	})

	tests := []struct {
		name      string
		statement string
		want      QueryType
	}{
		{name: "set is select", statement: "SET search_path TO public;", want: Select},
		{name: "select into is ddl", statement: "SELECT id INTO new_orders FROM orders;", want: DDL},
		{name: "set operation select into is ddl", statement: "SELECT id INTO new_orders FROM orders UNION SELECT id FROM orders;", want: DDL},
		{name: "create table as is ddl", statement: "CREATE TABLE copied_orders AS SELECT id FROM orders;", want: DDL},
		{name: "drop table is ddl", statement: "DROP TABLE orders;", want: DDL},
		{name: "alter table is ddl", statement: "ALTER TABLE orders ADD COLUMN note varchar(100);", want: DDL},
		{name: "truncate is ddl", statement: "TRUNCATE TABLE orders;", want: DDL},
		{name: "insert is dml", statement: "INSERT INTO orders(id) SELECT event_id FROM analytics.events;", want: DML},
		{name: "update is dml", statement: "UPDATE orders SET amount = amount + 1 WHERE id = 1;", want: DML},
		{name: "delete is dml", statement: "DELETE FROM orders WHERE id = 1;", want: DML},
		{name: "refresh materialized view is dml", statement: "REFRESH MATERIALIZED VIEW order_totals_mv;", want: DML},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			span, err := q.getQuerySpan(test.statement)
			require.NoError(t, err)
			require.Equal(t, test.want, span.Type)
			require.Empty(t, span.Results)
		})
	}
}

func TestRedshiftQuerySpanExpressionCoverage(t *testing.T) {
	q := newQuerySpanResolver("db", []string{"public"}, redshiftQuerySpanContext(t))

	tests := []struct {
		name      string
		statement string
		want      []ResolvedQuerySpanResult
	}{
		{
			name:      "star expands table columns",
			statement: "SELECT * FROM orders",
			want: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
				{Name: "amount", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "amount"}}), IsPlainField: true},
				{Name: "tax", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "tax"}}), IsPlainField: true},
				{Name: "status", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "status"}}), IsPlainField: true},
				{Name: "customer_id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "customer_id"}}), IsPlainField: true},
			},
		},
		{
			name:      "table alias star expands aliased table",
			statement: "SELECT o.* FROM orders AS o",
			want: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
				{Name: "amount", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "amount"}}), IsPlainField: true},
				{Name: "tax", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "tax"}}), IsPlainField: true},
				{Name: "status", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "status"}}), IsPlainField: true},
				{Name: "customer_id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "customer_id"}}), IsPlainField: true},
			},
		},
		{
			name:      "duplicate output names are preserved",
			statement: "SELECT amount AS value, tax AS value FROM orders",
			want: []ResolvedQuerySpanResult{
				{Name: "value", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "amount"}}), IsPlainField: true},
				{Name: "value", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "tax"}}), IsPlainField: true},
			},
		},
		{
			name:      "quoted identifiers preserve exact output names",
			statement: `SELECT "select", "Camel" AS "ExactCase" FROM keyword_table`,
			want: []ResolvedQuerySpanResult{
				{Name: "select", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "keyword_table", Column: "select"}}), IsPlainField: true},
				{Name: "ExactCase", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "keyword_table", Column: "Camel"}}), IsPlainField: true},
			},
		},
		{
			name:      "case cast and coalesce merge expression sources",
			statement: "SELECT CASE WHEN amount > 0 THEN tax ELSE customer_id END AS case_value, CAST(amount AS decimal(10,2)) AS cast_value, COALESCE(amount, tax) AS coalesced FROM orders",
			want: []ResolvedQuerySpanResult{
				{Name: "case_value", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{
					{Database: "db", Schema: "public", Table: "orders", Column: "amount"},
					{Database: "db", Schema: "public", Table: "orders", Column: "tax"},
					{Database: "db", Schema: "public", Table: "orders", Column: "customer_id"},
				})},
				{Name: "cast_value", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "amount"}})},
				{Name: "coalesced", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{
					{Database: "db", Schema: "public", Table: "orders", Column: "amount"},
					{Database: "db", Schema: "public", Table: "orders", Column: "tax"},
				})},
			},
		},
		{
			name:      "aggregate expressions keep argument sources",
			statement: "SELECT SUM(amount) AS total, AVG(tax) AS avg_tax FROM orders",
			want: []ResolvedQuerySpanResult{
				{Name: "total", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "amount"}})},
				{Name: "avg_tax", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "tax"}})},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			span, err := q.getQuerySpan(test.statement)
			require.NoError(t, err)
			require.Equal(t, test.want, span.Results)
		})
	}
}

func TestRedshiftQuerySpanJoinAndScopeCoverage(t *testing.T) {
	q := newQuerySpanResolver("db", []string{"analytics", "public"}, redshiftQuerySpanContext(t))

	tests := []struct {
		name          string
		statement     string
		wantResults   []ResolvedQuerySpanResult
		wantSource    []ColumnResource
		wantPredicate []ColumnResource
	}{
		{
			name:      "join aliases resolve both sides",
			statement: "SELECT o.id, c.name FROM orders AS o JOIN customers AS c ON o.customer_id = c.id WHERE c.region = 'apac'",
			wantResults: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
				{Name: "name", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "customers", Column: "name"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{
				{Database: "db", Schema: "public", Table: "orders"},
				{Database: "db", Schema: "public", Table: "customers"},
			},
			wantPredicate: []ColumnResource{
				{Database: "db", Schema: "public", Table: "orders", Column: "customer_id"},
				{Database: "db", Schema: "public", Table: "customers", Column: "id"},
				{Database: "db", Schema: "public", Table: "customers", Column: "region"},
			},
		},
		{
			name:      "comma separated tables preserve access tables",
			statement: "SELECT o.id, c.name FROM orders o, customers c WHERE o.customer_id = c.id",
			wantResults: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
				{Name: "name", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "customers", Column: "name"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{
				{Database: "db", Schema: "public", Table: "orders"},
				{Database: "db", Schema: "public", Table: "customers"},
			},
			wantPredicate: []ColumnResource{
				{Database: "db", Schema: "public", Table: "orders", Column: "customer_id"},
				{Database: "db", Schema: "public", Table: "customers", Column: "id"},
			},
		},
		{
			name:      "derived table aliases flow source columns",
			statement: "SELECT d.order_id, d.gross FROM (SELECT id AS order_id, amount + tax AS gross FROM orders) AS d",
			wantResults: []ResolvedQuerySpanResult{
				{Name: "order_id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
				{Name: "gross", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{
					{Database: "db", Schema: "public", Table: "orders", Column: "amount"},
					{Database: "db", Schema: "public", Table: "orders", Column: "tax"},
				}), IsPlainField: false},
			},
			wantSource: []ColumnResource{{Database: "db", Schema: "public", Table: "orders"}},
		},
		{
			name:      "search path resolves analytics before public",
			statement: "SELECT event_id FROM events",
			wantResults: []ResolvedQuerySpanResult{
				{Name: "event_id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "analytics", Table: "events", Column: "event_id"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{{Database: "db", Schema: "analytics", Table: "events"}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			span, err := q.getQuerySpan(test.statement)
			require.NoError(t, err)
			require.Equal(t, test.wantResults, span.Results)
			require.Equal(t, redshiftSourceColumnSetFromList(test.wantSource), span.SourceColumns)
			require.Equal(t, redshiftSourceColumnSetFromList(test.wantPredicate), span.PredicateColumns)
		})
	}
}

func TestRedshiftQuerySpanSubqueryAndCTECoverage(t *testing.T) {
	q := newQuerySpanResolver("db", []string{"public"}, redshiftQuerySpanContext(t))

	tests := []struct {
		name       string
		statement  string
		want       []ResolvedQuerySpanResult
		wantSource []ColumnResource
	}{
		{
			name:      "target subquery carries inner lineage",
			statement: "SELECT (SELECT name FROM customers WHERE customers.id = orders.customer_id) AS customer_name FROM orders",
			want: []ResolvedQuerySpanResult{
				{Name: "customer_name", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "customers", Column: "name"}})},
			},
			wantSource: []ColumnResource{
				{Database: "db", Schema: "public", Table: "orders"},
				{Database: "db", Schema: "public", Table: "customers"},
			},
		},
		{
			name:      "where exists contributes access tables",
			statement: "SELECT id FROM orders WHERE EXISTS (SELECT 1 FROM line_items WHERE line_items.order_id = orders.id)",
			want: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{
				{Database: "db", Schema: "public", Table: "orders"},
				{Database: "db", Schema: "public", Table: "line_items"},
			},
		},
		{
			name:      "cte name shadows physical table",
			statement: "WITH orders AS (SELECT id FROM line_items) SELECT id FROM orders",
			want: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "line_items", Column: "id"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{{Database: "db", Schema: "public", Table: "line_items"}},
		},
		{
			name:      "multiple independent ctes join",
			statement: "WITH base AS (SELECT id FROM orders), named AS (SELECT name FROM customers) SELECT base.id, named.name FROM base JOIN named ON true",
			want: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
				{Name: "name", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "customers", Column: "name"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{
				{Database: "db", Schema: "public", Table: "orders"},
				{Database: "db", Schema: "public", Table: "customers"},
			},
		},
		{
			name:      "nested cte shadow does not hide outer physical table",
			statement: "SELECT id FROM orders WHERE EXISTS (WITH orders AS (SELECT 1) SELECT 1 FROM orders)",
			want: []ResolvedQuerySpanResult{
				{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
			},
			wantSource: []ColumnResource{{Database: "db", Schema: "public", Table: "orders"}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			span, err := q.getQuerySpan(test.statement)
			require.NoError(t, err)
			require.Equal(t, test.want, span.Results)
			require.Equal(t, redshiftSourceColumnSetFromList(test.wantSource), span.SourceColumns)
		})
	}
}

func TestRedshiftQuerySpanMetadataAndErrorCoverage(t *testing.T) {
	q := newQuerySpanResolver("db", []string{"public"}, redshiftQuerySpanContext(t))

	t.Run("materialized view definition lineage", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT customer_id, total_amount FROM order_totals_mv")
		require.NoError(t, err)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "customer_id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "customer_id"}}), IsPlainField: true},
			{Name: "total_amount", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "amount"}}), IsPlainField: false},
		}, span.Results)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "order_totals_mv"}}), span.SourceColumns)
	})

	t.Run("view definition waits for later dependency", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT id FROM a_view")
		require.NoError(t, err)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
		}, span.Results)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "a_view"}}), span.SourceColumns)
	})

	t.Run("view definition resolves unqualified dependencies from view schema", func(t *testing.T) {
		snapshot := &metadata.DatabaseSchemaMetadata{
			Name:       "db",
			SearchPath: "analytics, public",
			Schemas: []*metadata.SchemaMetadata{
				{
					Name: "public",
					Tables: []*metadata.TableMetadata{
						{
							Name:    "orders",
							Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}},
						},
					},
					Views: []*metadata.ViewMetadata{
						{
							Name:       "unqualified_orders_view",
							Definition: "CREATE VIEW public.unqualified_orders_view AS SELECT id FROM orders;",
							Columns:    []*metadata.ColumnMetadata{{Name: "id", Type: "int"}},
						},
					},
				},
				{
					Name: "analytics",
					Tables: []*metadata.TableMetadata{
						{
							Name: "orders",
							Columns: []*metadata.ColumnMetadata{
								{Name: "id", Type: "int"},
								{Name: "event_id", Type: "int"},
							},
						},
					},
				},
			},
		}
		getter, _ := redshiftMockDatabaseMetadataGetter([]*metadata.DatabaseSchemaMetadata{snapshot})
		localQ := newQuerySpanResolver("db", []string{"analytics", "public"}, ResolveOptions{
			GetDatabaseMetadata: getter,
		})
		span, err := localQ.getQuerySpan("SELECT id FROM unqualified_orders_view")
		require.NoError(t, err)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
		}, span.Results)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "unqualified_orders_view"}}), span.SourceColumns)
	})

	t.Run("full create view definition applies column aliases", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT order_id FROM aliased_orders")
		require.NoError(t, err)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "order_id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
		}, span.Results)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "aliased_orders"}}), span.SourceColumns)
	})

	t.Run("full create materialized view definition applies column aliases", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT order_id FROM aliased_orders_mv")
		require.NoError(t, err)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "order_id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: true},
		}, span.Results)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "aliased_orders_mv"}}), span.SourceColumns)
	})

	t.Run("sql udf body contributes source columns", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT reporting_fn()")
		require.NoError(t, err)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders"}}), span.SourceColumns)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "reporting_fn", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}})},
		}, span.Results)
	})

	t.Run("schema qualified sql udf body contributes source columns", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT analytics.reporting_fn()")
		require.NoError(t, err)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "analytics", Table: "events"}}), span.SourceColumns)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "reporting_fn", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "analytics", Table: "events", Column: "event_id"}})},
		}, span.Results)
	})

	t.Run("sql udf body result sources propagate through cte", func(t *testing.T) {
		span, err := q.getQuerySpan("WITH c AS (SELECT reporting_fn() AS x) SELECT x FROM c")
		require.NoError(t, err)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "x", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: false},
		}, span.Results)
	})

	t.Run("sql udf body result sources propagate through subquery", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT c.x FROM (SELECT reporting_fn() AS x) AS c")
		require.NoError(t, err)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "x", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "orders", Column: "id"}}), IsPlainField: false},
		}, span.Results)
	})

	t.Run("sql udf body missing relation returns not found span", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT stale_reporting_fn()")
		require.NoError(t, err)
		require.Error(t, span.NotFoundError)
		require.ErrorContains(t, span.NotFoundError, "missing_orders")
		require.Equal(t, Select, span.Type)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db"}}), span.SourceColumns)
	})

	t.Run("unsupported sql udf body returns function not supported span", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT unsupported_reporting_fn()")
		require.NoError(t, err)
		require.Error(t, span.FunctionNotSupportedError)
		require.ErrorContains(t, span.FunctionNotSupportedError, "public.unsupported_reporting_fn")
		require.Equal(t, Select, span.Type)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db"}}), span.SourceColumns)
	})

	t.Run("sequence read uses default sequence columns", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT last_value, log_cnt, is_called FROM order_id_seq")
		require.NoError(t, err)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "order_id_seq"}}), span.SourceColumns)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "last_value", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "order_id_seq", Column: "last_value"}}), IsPlainField: true},
			{Name: "log_cnt", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "order_id_seq", Column: "log_cnt"}}), IsPlainField: true},
			{Name: "is_called", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "order_id_seq", Column: "is_called"}}), IsPlainField: true},
		}, span.Results)
	})

	t.Run("view fallback uses declared columns when definition is missing", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT id, amount FROM fallback_view")
		require.NoError(t, err)
		require.Equal(t, []ResolvedQuerySpanResult{
			{Name: "id", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "fallback_view", Column: "id"}}), IsPlainField: true},
			{Name: "amount", SourceColumns: redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db", Schema: "public", Table: "fallback_view", Column: "amount"}}), IsPlainField: true},
		}, span.Results)
	})

	t.Run("missing relation inside subquery returns not found span", func(t *testing.T) {
		span, err := q.getQuerySpan("SELECT id FROM orders WHERE EXISTS (SELECT 1 FROM missing_orders)")
		require.NoError(t, err)
		require.Error(t, span.NotFoundError)
		require.ErrorContains(t, span.NotFoundError, "missing_orders")
		require.Empty(t, span.Results)
		require.Equal(t, redshiftSourceColumnSetFromList([]ColumnResource{{Database: "db"}}), span.SourceColumns)
	})

	t.Run("mixed system and user tables are rejected", func(t *testing.T) {
		_, err := q.getQuerySpan("SELECT orders.id FROM orders, pg_class")
		require.ErrorIs(t, err, ErrMixUserSystemTables)
	})

}

func redshiftQuerySpanContext(t *testing.T) ResolveOptions {
	t.Helper()
	getter, _ := redshiftMockDatabaseMetadataGetter([]*metadata.DatabaseSchemaMetadata{redshiftQuerySpanMetadata()})
	return ResolveOptions{
		DefaultDatabase:     "db",
		SearchPath:          []string{"analytics", "public"},
		GetDatabaseMetadata: getter,
	}
}

func redshiftQuerySpanMetadata() *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{
		Name:       "db",
		SearchPath: "analytics, public",
		Schemas: []*metadata.SchemaMetadata{
			{
				Name: "public",
				Tables: []*metadata.TableMetadata{
					{
						Name: "orders",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id", Type: "int"},
							{Name: "amount", Type: "numeric"},
							{Name: "tax", Type: "numeric"},
							{Name: "status", Type: "varchar"},
							{Name: "customer_id", Type: "int"},
						},
					},
					{
						Name: "customers",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id", Type: "int"},
							{Name: "name", Type: "varchar"},
							{Name: "region", Type: "varchar"},
						},
					},
					{
						Name: "line_items",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id", Type: "int"},
							{Name: "order_id", Type: "int"},
							{Name: "sku", Type: "varchar"},
						},
					},
					{
						Name: "keyword_table",
						Columns: []*metadata.ColumnMetadata{
							{Name: "select", Type: "int"},
							{Name: "Camel", Type: "int"},
						},
					},
				},
				Views: []*metadata.ViewMetadata{
					{
						Name:       "active_orders",
						Definition: "CREATE VIEW public.active_orders AS SELECT id, amount FROM public.orders WHERE status = 'open';",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id", Type: "int"},
							{Name: "amount", Type: "numeric"},
						},
					},
					{
						Name:       "a_view",
						Definition: "CREATE VIEW public.a_view AS SELECT id FROM public.z_view;",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id", Type: "int"},
						},
					},
					{
						Name: "fallback_view",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id", Type: "int"},
							{Name: "amount", Type: "numeric"},
						},
					},
					{
						Name:       "z_view",
						Definition: "CREATE VIEW public.z_view AS SELECT id FROM public.orders;",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id", Type: "int"},
						},
					},
					{
						Name:       "aliased_orders",
						Definition: "CREATE VIEW public.aliased_orders(order_id) AS SELECT id FROM public.orders;",
						Columns: []*metadata.ColumnMetadata{
							{Name: "order_id", Type: "int"},
						},
					},
				},
				MaterializedViews: []*metadata.MaterializedViewMetadata{
					{
						Name:       "order_totals_mv",
						Definition: "CREATE MATERIALIZED VIEW public.order_totals_mv AS SELECT customer_id, SUM(amount) AS total_amount FROM public.orders GROUP BY customer_id;",
					},
					{
						Name:       "aliased_orders_mv",
						Definition: "CREATE MATERIALIZED VIEW public.aliased_orders_mv(order_id) AS SELECT id FROM public.orders;",
					},
				},
				Functions: []*metadata.FunctionMetadata{
					{
						Name:       "reporting_fn",
						Definition: "CREATE FUNCTION public.reporting_fn() RETURNS int STABLE AS $$ SELECT id FROM public.orders $$ LANGUAGE SQL;",
						Signature:  "reporting_fn()",
					},
					{
						Name:       "stale_reporting_fn",
						Definition: "CREATE FUNCTION public.stale_reporting_fn() RETURNS int STABLE AS $$ SELECT id FROM public.missing_orders $$ LANGUAGE SQL;",
						Signature:  "stale_reporting_fn()",
					},
					{
						Name:       "unsupported_reporting_fn",
						Definition: "CREATE FUNCTION public.unsupported_reporting_fn() RETURNS int STABLE AS $$ BEGIN RETURN 1; END; $$ LANGUAGE plpgsql;",
						Signature:  "unsupported_reporting_fn()",
					},
				},
				Sequences: []*metadata.SequenceMetadata{
					{
						Name: "order_id_seq",
					},
				},
			},
			{
				Name: "analytics",
				Tables: []*metadata.TableMetadata{
					{
						Name: "events",
						Columns: []*metadata.ColumnMetadata{
							{Name: "event_id", Type: "int"},
							{Name: "order_id", Type: "int"},
						},
					},
				},
				Functions: []*metadata.FunctionMetadata{
					{
						Name:       "reporting_fn",
						Definition: "CREATE FUNCTION analytics.reporting_fn() RETURNS int STABLE AS $$ SELECT event_id FROM analytics.events $$ LANGUAGE SQL;",
						Signature:  "reporting_fn()",
					},
				},
			},
			{
				Name: "spectrum",
				ExternalTables: []*metadata.ExternalTableMetadata{
					{
						Name: "spectrum_orders",
						Columns: []*metadata.ColumnMetadata{
							{Name: "external_id", Type: "varchar"},
						},
					},
				},
			},
		},
	}
}

func redshiftMockDatabaseMetadataGetter(databaseMetadata []*metadata.DatabaseSchemaMetadata) (func(string) (*metadata.DatabaseSchemaMetadata, error), func() ([]string, error)) {
	return func(databaseName string) (*metadata.DatabaseSchemaMetadata, error) {
			for _, metadata := range databaseMetadata {
				if metadata.GetName() == databaseName {
					return metadata, nil
				}
			}
			return nil, fmt.Errorf("database %q not found", databaseName)
		}, func() ([]string, error) {
			names := make([]string, 0, len(databaseMetadata))
			for _, metadata := range databaseMetadata {
				names = append(names, metadata.GetName())
			}
			return names, nil
		}
}
func redshiftSourceColumnSetFromList(columns []ColumnResource) ColumnSet {
	result := make(ColumnSet)
	for _, column := range columns {
		result[column] = true
	}
	return result
}

// TestRedshiftQuerySpanHierarchicalClauses pins the tables a hierarchical query
// reads through START WITH and CONNECT BY: a subquery in either one names a
// table the rest of the statement may not.
func TestRedshiftQuerySpanHierarchicalClauses(t *testing.T) {
	span, err := ResolveQuerySpan(
		"SELECT id FROM orders START WITH id IN (SELECT order_id FROM line_items) CONNECT BY PRIOR id = tax",
		redshiftQuerySpanContext(t),
	)
	require.NoError(t, err)
	require.NotNil(t, span)
	for _, want := range []ColumnResource{
		{Database: "db", Schema: "public", Table: "orders"},
		{Database: "db", Schema: "public", Table: "line_items"},
	} {
		require.Contains(t, span.SourceColumns, want)
	}
	for _, want := range []ColumnResource{
		{Database: "db", Schema: "public", Table: "orders", Column: "tax"},
	} {
		require.Contains(t, span.PredicateColumns, want)
	}
}

// TestQuerySpanTypeCoversCompatCorpus resolves every statement of
// redshift/parser/testdata/compat.tsv that omni accepts and Redshift's
// documentation does not reject through QuerySpans, the path Bytebase reads a
// statement's permission from, and fails on any that comes back
// QueryTypeUnknown. A statement whose span fails for another reason, such as
// an UNLOAD whose query is not SQL, is classified on its AST instead.
func TestQuerySpanTypeCoversCompatCorpus(t *testing.T) {
	for _, stmt := range acceptedCorpusStatements(t) {
		got := querySpanType(stmt.AST, false)
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: redshiftSpanCatalog()}, []analysis.QuerySpanStatement{{Text: stmt.Text}})
		if err == nil {
			got = spans[0].Type
		}
		if got == QueryTypeUnknown {
			t.Errorf("%q (%T) is QueryTypeUnknown", stmt.Text, stmt.AST)
		}
	}
}

// acceptedCorpusStatements returns the statements of compat.tsv's rows that
// omni accepts and Redshift's documentation does not reject: the
// documentation leaves much of what Redshift runs undocumented.
func acceptedCorpusStatements(t *testing.T) []redshift.Statement {
	t.Helper()
	f, err := compat.ReadFile(filepath.Join("..", "parser", "testdata", "compat.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var statements []redshift.Statement
	for _, row := range f.Rows {
		if row.Omni != compat.Accept || (row.Expected != compat.Accept && row.Expected != compat.Undocumented) {
			continue
		}
		stmts, err := redshift.Parse(row.Statement)
		if err != nil {
			t.Fatalf("%s: %q: compat.tsv says omni accepts it, but Parse fails: %v", row.Rule, row.Statement, err)
		}
		for _, stmt := range stmts {
			if !stmt.Empty() {
				statements = append(statements, stmt)
			}
		}
	}
	return statements
}

// notTopLevelStmts are the statement nodes of redshift/ast that the parser
// never returns as a statement of its own.
var notTopLevelStmts = []string{
	"RawStmt",          // the wrapper redshift.Parse unwraps
	"ReturnStmt",       // the body of a SQL-standard function
	"SetOperationStmt", // a node of the planner's tree; the parser builds SelectStmt
}

// TestQuerySpanTypeHandlesEveryStatementNode fails when redshift/ast declares
// a statement node that querySpanType has no case for, which it would leave
// QueryTypeUnknown.
func TestQuerySpanTypeHandlesEveryStatementNode(t *testing.T) {
	nodes, err := goparser.ParseFile(token.NewFileSet(), filepath.Join("..", "ast", "parsenodes.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	declared := map[string]bool{}
	for _, decl := range nodes.Decls {
		gen, ok := decl.(*goast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			if name := spec.(*goast.TypeSpec).Name.Name; strings.HasSuffix(name, "Stmt") {
				declared[name] = true
			}
		}
	}
	handled := switchCaseTypes(t, "query_span_resolve.go", "querySpanType")
	for _, name := range notTopLevelStmts {
		if !declared[name] {
			t.Errorf("notTopLevelStmts names %s, which redshift/ast no longer declares", name)
		}
		delete(declared, name)
	}
	for name := range declared {
		if !handled[name] {
			t.Errorf("querySpanType has no case for *ast.%s", name)
		}
	}
}

// switchCaseTypes returns the ast types named in the case clauses of the
// function fn in file.
func switchCaseTypes(t *testing.T, file, fn string) map[string]bool {
	t.Helper()
	f, err := goparser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]bool{}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*goast.FuncDecl); ok && fd.Name.Name == fn {
			goast.Inspect(fd.Body, func(n goast.Node) bool {
				if clause, ok := n.(*goast.CaseClause); ok {
					for _, expr := range clause.List {
						if star, ok := expr.(*goast.StarExpr); ok {
							if sel, ok := star.X.(*goast.SelectorExpr); ok {
								types[sel.Sel.Name] = true
							}
						}
					}
				}
				return true
			})
		}
	}
	if len(types) == 0 {
		t.Fatalf("found no case clauses in %s's %s", file, fn)
	}
	return types
}

func TestQuerySpanType(t *testing.T) {
	testCases := []struct {
		statement string
		want      QueryType
	}{
		{"BEGIN", DML},
		{"START TRANSACTION", DML},
		{"COMMIT", DML},
		{"END", DML},
		{"ROLLBACK", DML},
		{"ABORT", DML},
		{"PREPARE p AS SELECT 1", DML},
		{"EXECUTE p", DML},
		{"DEALLOCATE p", DML},
		{"DECLARE c CURSOR FOR SELECT * FROM t", DML},
		{"CLOSE c", DML},
		{"LISTEN ch", DML},
		{"UNLISTEN ch", DML},
		{"NOTIFY ch", DML},
		{"CREATE AGGREGATE a (int) (SFUNC = f, STYPE = int)", DDL},
		{"CREATE TYPE ty AS (a int)", DDL},
		// ValidateQuery runs FETCH and MOVE read-only, and UntracedRows
		// withholds FETCH's rows under masking.
		{"FETCH NEXT FROM c", Select},
		{"MOVE NEXT FROM c", Select},
		// A data-modifying CTE writes, as ValidateQuery also judges it.
		{"WITH x AS (DELETE FROM t RETURNING id) SELECT * FROM x", DML},
		{"EXPLAIN ANALYZE WITH x AS (DELETE FROM t RETURNING id) SELECT * FROM x", DML},
		{"EXPLAIN ANALYZE EXECUTE p", DML},
	}
	for _, tc := range testCases {
		t.Run(tc.statement, func(t *testing.T) {
			stmts, err := redshift.Parse(tc.statement)
			require.NoError(t, err)
			require.Len(t, stmts, 1)
			require.Equal(t, tc.want, querySpanType(stmts[0].AST, false))
		})
	}
}

// TestQuerySpanTypeAgreesWithValidateQuery holds the read-only check and the
// permission check to the same answer: a statement ValidateQuery lets run
// read-only must be typed as a read.
func TestQuerySpanTypeAgreesWithValidateQuery(t *testing.T) {
	reads := []QueryType{Select, SelectInfoSchema, Explain}
	for _, stmt := range acceptedCorpusStatements(t) {
		readOnly, _ := validateEditorStatement(stmt.AST)
		if got := querySpanType(stmt.AST, false); readOnly && !slices.Contains(reads, got) {
			t.Errorf("%q: ValidateQuery allows it read-only, but querySpanType = %v", stmt.Text, got)
		}
	}
}
