package analysis_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	bigquery "github.com/bytebase/omni/bigquery/analysis"
	cassandra "github.com/bytebase/omni/cassandra/analysis"
	databricks "github.com/bytebase/omni/databricks/analysis"
	mariadb "github.com/bytebase/omni/mariadb/analysis"
	"github.com/bytebase/omni/metadata"
	mssql "github.com/bytebase/omni/mssql/analysis"
	mysql "github.com/bytebase/omni/mysql/analysis"
	oceanbase "github.com/bytebase/omni/oceanbase/analysis"
	oracle "github.com/bytebase/omni/oracle/analysis"
	pg "github.com/bytebase/omni/pg/analysis"
	redshift "github.com/bytebase/omni/redshift/analysis"
	snowflake "github.com/bytebase/omni/snowflake/analysis"
	spanner "github.com/bytebase/omni/spanner/analysis"
	tidb "github.com/bytebase/omni/tidb/analysis"
	trino "github.com/bytebase/omni/trino/analysis"
)

// maskingSpanEngine is one masking engine's catalog for TestSpanMaskingFields:
// tables t(id, name, phone) and u(id, phone) in database db, view v(p) over
// UPPER(t.phone) and view w(phone) over t.phone.
type maskingSpanEngine struct {
	resolver analysis.QuerySpanResolver
	schema   string
	// upper spells every stored identifier in upper case, as a case-folding
	// engine stores it.
	upper bool
	// text is the engine's character type, for {text} in a query.
	text string
	// createView stores a view's definition as its whole CREATE VIEW
	// statement.
	createView bool
}

// maskingSpanCase is a query, whether each of its result columns is plain, and
// its predicate columns as table.column.
type maskingSpanCase struct {
	query      string
	plain      []bool
	predicates []string
	// skip names the engines without the query's syntax.
	skip []string
}

// TestSpanMaskingFields holds every masking engine's query span to the contract
// on QuerySpanResult.IsPlainField and ResolvedSpan.PredicateColumns, which
// Bytebase's dynamic masking reads the same way on every engine.
func TestSpanMaskingFields(t *testing.T) {
	engines := map[string]maskingSpanEngine{
		"mysql":      {resolver: mysql.Engine, text: "CHAR"},
		"mariadb":    {resolver: mariadb.Engine, text: "CHAR"},
		"tidb":       {resolver: tidb.Engine, text: "CHAR"},
		"oceanbase":  {resolver: oceanbase.Engine, text: "CHAR"},
		"bigquery":   {resolver: bigquery.Engine, text: "STRING"},
		"spanner":    {resolver: spanner.Engine, text: "STRING"},
		"pg":         {resolver: pg.Engine, schema: "public", text: "text"},
		"redshift":   {resolver: redshift.Engine, schema: "public", text: "text"},
		"mssql":      {resolver: mssql.Engine, schema: "dbo", text: "varchar(10)", createView: true},
		"oracle":     {resolver: oracle.Engine, upper: true, text: "VARCHAR2(10)"},
		"snowflake":  {resolver: snowflake.Engine, schema: "PUBLIC", upper: true, text: "VARCHAR", createView: true},
		"trino":      {resolver: trino.Engine, schema: "public", text: "varchar"},
		"databricks": {resolver: databricks.Engine, schema: "default", text: "STRING"},
		"cassandra":  {resolver: cassandra.Engine, text: "text"},
	}
	// CQL reads one table, without joins, subqueries or set operations, and
	// reads t.phone as a field of a user-defined type.
	cql := []string{"cassandra"}
	// Cassandra has only materialized views.
	noViews := []string{"cassandra"}
	plain, expression := []bool{true}, []bool{false}
	cases := []maskingSpanCase{
		{query: "SELECT phone FROM t", plain: plain},
		{query: "SELECT t.phone FROM t", plain: plain, skip: cql},
		{query: "SELECT phone AS p FROM t", plain: plain},
		{query: "SELECT (phone) FROM t", plain: plain, skip: cql},
		{query: "SELECT DISTINCT phone FROM t", plain: plain},
		{query: "SELECT * FROM t", plain: []bool{true, true, true}},
		{query: "SELECT t.* FROM t", plain: []bool{true, true, true}, skip: cql},
		{query: "SELECT phone FROM (SELECT phone FROM t) s", plain: plain, skip: cql},
		{query: "WITH c AS (SELECT phone FROM t) SELECT phone FROM c", plain: plain, skip: cql},
		{query: "SELECT phone FROM t UNION ALL SELECT phone FROM u", plain: plain, skip: cql},
		{query: "SELECT phone FROM w", plain: plain, skip: noViews},

		{query: "SELECT id + 1 FROM t", plain: expression},
		{query: "SELECT UPPER(phone) FROM t", plain: expression},
		{query: "SELECT CAST(id AS {text}) FROM t", plain: expression},
		{query: "SELECT CASE WHEN phone IS NULL THEN 'x' ELSE phone END FROM t", plain: expression, skip: cql},
		{query: "SELECT MAX(phone) FROM t", plain: expression},
		{query: "SELECT p FROM (SELECT UPPER(phone) AS p FROM t) s", plain: expression, skip: cql},
		{query: "WITH c AS (SELECT UPPER(phone) AS p FROM t) SELECT p FROM c", plain: expression, skip: cql},
		{query: "SELECT phone FROM t UNION ALL SELECT UPPER(phone) FROM u", plain: expression, skip: cql},
		{query: "SELECT p FROM v", plain: expression, skip: noViews},
		{query: "SELECT * FROM v", plain: expression, skip: noViews},

		{query: "SELECT id FROM t WHERE phone = 'x'", plain: plain, predicates: []string{"t.phone"}},
		{query: "SELECT t.id FROM t JOIN u ON t.phone = u.phone", plain: plain, predicates: []string{"t.phone", "u.phone"}, skip: cql},
		{query: "SELECT t.id FROM t JOIN u USING (phone)", plain: plain, predicates: []string{"t.phone", "u.phone"}, skip: []string{"cassandra", "mssql"}},
		{query: "SELECT name FROM t GROUP BY name HAVING MAX(phone) = 'x'", plain: plain, predicates: []string{"t.phone"}, skip: cql},
		{query: "SELECT id FROM t WHERE id IN (SELECT id FROM u WHERE phone = 'x')", plain: plain, predicates: []string{"t.id", "u.id", "u.phone"}, skip: cql},
		// Engines that cannot read a select-list alias in HAVING reject the
		// query.
		{query: "SELECT MAX(phone) AS p FROM t HAVING p = 'x'", plain: expression, predicates: []string{"t.phone"}, skip: []string{"cassandra", "mssql", "redshift", "trino"}},
	}
	for _, c := range cases {
		for name, e := range engines {
			if slices.Contains(c.skip, name) {
				continue
			}
			query := strings.ReplaceAll(c.query, "{text}", e.text)
			t.Run(name+"/"+query, func(t *testing.T) {
				spans, err := e.resolver.QuerySpans(context.Background(), analysis.QuerySpanRequest{
					Instance:        "instance",
					DefaultDatabase: maskingIdent(e, "db"),
					Catalog:         maskingSpanCatalog(e),
				}, []analysis.QuerySpanStatement{{Text: query, Start: analysis.Position{Line: 1, Column: 1}}})
				require.NoError(t, err)
				require.Len(t, spans, 1)
				span := spans[0]
				require.Nil(t, span.LookupFailure())
				var plain []bool
				for _, result := range span.Results {
					plain = append(plain, result.IsPlainField)
				}
				require.Equal(t, c.plain, plain, "IsPlainField")
				var predicates []string
				for column := range span.PredicateColumns {
					predicates = append(predicates, strings.ToLower(column.Table+"."+column.Column))
				}
				slices.Sort(predicates)
				require.Equal(t, c.predicates, predicates, "PredicateColumns")
			})
		}
	}
}

func maskingSpanCatalog(e maskingSpanEngine) analysis.Catalog {
	table := func(name string, columns ...string) *metadata.TableMetadata {
		table := &metadata.TableMetadata{Name: maskingIdent(e, name)}
		for _, column := range columns {
			columnType := "text"
			if column == "id" {
				columnType = "integer"
			}
			table.Columns = append(table.Columns, &metadata.ColumnMetadata{Name: maskingIdent(e, column), Type: columnType})
		}
		return table
	}
	view := func(name, column, selection string) *metadata.ViewMetadata {
		definition := "SELECT " + selection + " FROM t"
		if e.createView {
			definition = "CREATE VIEW " + e.schema + "." + name + " AS " + definition
		}
		return &metadata.ViewMetadata{Name: maskingIdent(e, name), Definition: definition, Columns: []*metadata.ColumnMetadata{{Name: maskingIdent(e, column), Type: "text"}}}
	}
	db := &metadata.DatabaseSchemaMetadata{Name: maskingIdent(e, "db"), Schemas: []*metadata.SchemaMetadata{{
		Name:   e.schema,
		Tables: []*metadata.TableMetadata{table("t", "id", "name", "phone"), table("u", "id", "phone")},
		Views:  []*metadata.ViewMetadata{view("v", "p", "UPPER(phone) AS p"), view("w", "phone", "phone")},
	}}}
	get := func(_ context.Context, name string) (*analysis.Database, error) {
		if name != db.Name {
			return nil, nil
		}
		return &analysis.Database{Name: name, Metadata: db, ObjectCaseSensitive: !e.upper}, nil
	}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{db.Name}, nil },
		GetDatabase:       get,
		GetInstanceDatabase: func(ctx context.Context, _, name string) (*analysis.Database, error) {
			return get(ctx, name)
		},
	}
}

func maskingIdent(e maskingSpanEngine, name string) string {
	if e.upper {
		return strings.ToUpper(name)
	}
	return name
}
