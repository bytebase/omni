package analysis

import (
	"context"
	"fmt"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/parser"
)

func TestQuerySpanScaffold_QueryTypesAndAccessTables(t *testing.T) {
	tests := []struct {
		name          string
		statement     string
		wantType      analysis.QueryType
		wantResources []analysis.ColumnResource
	}{
		{
			name:      "explain_select_accesses_table",
			statement: "EXPLAIN SELECT * FROM t",
			wantType:  analysis.Explain,
			wantResources: []analysis.ColumnResource{
				{Database: "db", Table: "t"},
			},
		},
		{
			name:      "set_is_select_with_no_access_tables",
			statement: "SET CHARSET DEFAULT",
			wantType:  analysis.Select,
		},
		{
			name:      "show_is_select_info_schema",
			statement: "SHOW DATABASES",
			wantType:  analysis.SelectInfoSchema,
		},
		{
			name:      "plain_explain_keeps_the_tables_it_plans",
			statement: "EXPLAIN SELECT * FROM t",
			wantType:  analysis.Explain,
			wantResources: []analysis.ColumnResource{
				{Database: "db", Table: "t"},
			},
		},
		{
			name:      "describe_is_info_schema",
			statement: "DESCRIBE t",
			wantType:  analysis.SelectInfoSchema,
		},
		{
			name:      "desc_tab_is_info_schema",
			statement: "DESC\t t",
			wantType:  analysis.SelectInfoSchema,
		},
		{
			name:      "desc_newline_is_info_schema",
			statement: "DESC\n t",
			wantType:  analysis.SelectInfoSchema,
		},
		{
			name:          "ddl",
			statement:     "CREATE TABLE t(a INT)",
			wantType:      analysis.DDL,
			wantResources: []analysis.ColumnResource{{Database: "db", Table: "t"}},
		},
		{
			name:          "dml",
			statement:     "INSERT INTO t VALUES(1)",
			wantType:      analysis.DML,
			wantResources: []analysis.ColumnResource{{Database: "db", Table: "t"}},
		},
		{
			name:      "system_select",
			statement: "SELECT * FROM mysql.user",
			wantType:  analysis.SelectInfoSchema,
		},
		{
			name:      "standard_select_accesses_table",
			statement: "SELECT * FROM t WHERE a > 0",
			wantType:  analysis.Select,
			wantResources: []analysis.ColumnResource{
				{Database: "db", Table: "t"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			span, err := resolveExtractorSpan(newExtractorTestCatalog(), tc.statement, "db", false)
			require.NoError(t, err)
			require.Equal(t, tc.wantType, span.Type)
			require.Equal(t, sourceColumnSetFromResources(tc.wantResources), span.SourceColumns)
			if tc.wantType != analysis.Select {
				require.Empty(t, span.Results)
				require.Empty(t, span.PredicateColumns)
			}
		})
	}
}

func TestQuerySpanPhase1_SimpleSelectResultColumns(t *testing.T) {
	tests := []struct {
		name      string
		statement string
		want      []analysis.QuerySpanResult
	}{
		{
			name:      "constant",
			statement: "SELECT 1",
			want: []analysis.QuerySpanResult{
				{Name: "1", SourceColumns: analysis.ColumnSet{}, IsPlainField: true},
			},
		},
		{
			name:      "bare_column",
			statement: "SELECT a FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
			},
		},
		{
			name:      "alias",
			statement: "SELECT a AS x FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "x", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
			},
		},
		{
			name:      "qualified_columns",
			statement: "SELECT a, t.b, db.t.c FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
				{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "c"}}), IsPlainField: true},
			},
		},
		{
			name:      "star",
			statement: "SELECT * FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
				{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "c"}}), IsPlainField: true},
			},
		},
		{
			name:      "star_and_column",
			statement: "SELECT *, a FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
				{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "c"}}), IsPlainField: true},
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
			},
		},
		{
			name:      "table_star",
			statement: "SELECT t.* FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
				{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "c"}}), IsPlainField: true},
			},
		},
	}

	catalog := newExtractorTestCatalog()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
			require.NoError(t, err)
			require.Equal(t, analysis.Select, span.Type)
			require.Equal(t, tc.want, span.Results)
		})
	}
}

func TestQuerySpanPhase2_ExpressionSourceMerging(t *testing.T) {
	span, err := resolveExtractorSpan(newExtractorTestCatalog(),
		"SELECT max(a), a-b AS c1, a=b AS c2, a>b, b in (a, c) FROM t",
		"db",
		false,
	)
	require.NoError(t, err)
	require.Equal(t, []analysis.QuerySpanResult{
		{
			Name:          "max(a)",
			SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}),
			IsPlainField:  false,
		},
		{
			Name: "c1",
			SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
				{Database: "db", Table: "t", Column: "a"},
				{Database: "db", Table: "t", Column: "b"},
			}),
			IsPlainField: false,
		},
		{
			Name: "c2",
			SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
				{Database: "db", Table: "t", Column: "a"},
				{Database: "db", Table: "t", Column: "b"},
			}),
			IsPlainField: false,
		},
		{
			Name: "a>b",
			SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
				{Database: "db", Table: "t", Column: "a"},
				{Database: "db", Table: "t", Column: "b"},
			}),
			IsPlainField: false,
		},
		{
			Name: "b in (a, c)",
			SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
				{Database: "db", Table: "t", Column: "a"},
				{Database: "db", Table: "t", Column: "b"},
				{Database: "db", Table: "t", Column: "c"},
			}),
			IsPlainField: false,
		},
	}, span.Results)
}

// TestQuerySpanKeywordArgAndWeightString covers the omni AST nodes
// introduced with the $-token bump: KeywordArg (the unit selector in
// TIMESTAMPDIFF/TIMESTAMPADD/GET_FORMAT — a keyword, not a column, so no
// lineage) and WeightStringExpr (lineage follows the real operand).
// TIMESTAMPDIFF regressed to "unsupported omni MySQL expression" without
// these cases.
func TestQuerySpanKeywordArgAndWeightString(t *testing.T) {
	span, err := resolveExtractorSpan(newExtractorTestCatalog(),
		"SELECT TIMESTAMPDIFF(SECOND, a, b) AS d1, TIMESTAMPADD(MINUTE, 5, a) AS d2, GET_FORMAT(DATE, 'ISO') AS d3, WEIGHT_STRING(c AS CHAR(10)) AS w FROM t",
		"db",
		false,
	)
	require.NoError(t, err)
	require.Equal(t, []analysis.QuerySpanResult{
		{
			Name: "d1",
			SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
				{Database: "db", Table: "t", Column: "a"},
				{Database: "db", Table: "t", Column: "b"},
			}),
			IsPlainField: false,
		},
		{
			Name: "d2",
			SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
				{Database: "db", Table: "t", Column: "a"},
			}),
			IsPlainField: false,
		},
		{
			Name:          "d3",
			SourceColumns: analysis.ColumnSet{},
			IsPlainField:  false,
		},
		{
			Name: "w",
			SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
				{Database: "db", Table: "t", Column: "c"},
			}),
			IsPlainField: false,
		},
	}, span.Results)
}

func TestQuerySpanPhase3_FromJoinAliasAndScope(t *testing.T) {
	tests := []struct {
		name      string
		statement string
		want      []analysis.QuerySpanResult
	}{
		{
			name:      "table_alias",
			statement: "SELECT x.a FROM t AS x",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
			},
		},
		{
			name:      "join_on_with_qualified_star_and_column",
			statement: "SELECT t1.*, t2.c, 0 FROM t1 JOIN t2 ON 1 = 1",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "a"}}), IsPlainField: true},
				{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "b"}}), IsPlainField: true},
				{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "c"}}), IsPlainField: true},
				{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "c"}}), IsPlainField: true},
				{Name: "0", SourceColumns: analysis.ColumnSet{}, IsPlainField: true},
			},
		},
		{
			name:      "join_using_merges_star_columns",
			statement: "SELECT * FROM t AS t1 JOIN t AS t2 USING(a)",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
				{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "c"}}), IsPlainField: true},
				{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
				{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "c"}}), IsPlainField: true},
			},
		},
	}

	catalog := newExtractorTestCatalog()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
			require.NoError(t, err)
			require.Equal(t, tc.want, span.Results)
		})
	}
}

func TestQuerySpanPhase4_SubqueryExpressions(t *testing.T) {
	catalog := newExtractorTestCatalog()

	t.Run("scalar_subquery_results", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT 1 AS col_1, (SELECT(2)) AS col_2, (SELECT AVG(a + b * c) FROM t) AS avg_a_b_c FROM t",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "col_1", SourceColumns: analysis.ColumnSet{}, IsPlainField: true},
			{Name: "col_2", SourceColumns: analysis.ColumnSet{}, IsPlainField: true},
			{
				Name: "avg_a_b_c",
				SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
					{Database: "db", Table: "t", Column: "a"},
					{Database: "db", Table: "t", Column: "b"},
					{Database: "db", Table: "t", Column: "c"},
				}),
				IsPlainField: false,
			},
		}, span.Results)
		require.Equal(t, sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t"}}), span.SourceColumns)
	})

	t.Run("correlated_subquery_access_tables", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT city, (SELECT COUNT(*) FROM paintings p WHERE g.id = p.gallery_id) AS total_paintings FROM galleries g",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "city", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "galleries", Column: "city"}}), IsPlainField: true},
			{Name: "total_paintings", SourceColumns: analysis.ColumnSet{}, IsPlainField: false},
		}, span.Results)
		require.Equal(t, sourceColumnSetFromResources([]analysis.ColumnResource{
			{Database: "db", Table: "galleries"},
			{Database: "db", Table: "paintings"},
		}), span.SourceColumns)
	})
}

func TestQuerySpanPhase5And6_CTEAndSetOperations(t *testing.T) {
	tests := []struct {
		name      string
		statement string
		want      []analysis.QuerySpanResult
	}{
		{
			name:      "simple_cte",
			statement: "WITH t1 AS (SELECT * FROM t) SELECT * FROM t1",
			want: []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
				{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "c"}}), IsPlainField: true},
			},
		},
		{
			name:      "cte_column_aliases",
			statement: "WITH t1(x, y, z) AS (SELECT * FROM t) SELECT * FROM t1",
			want: []analysis.QuerySpanResult{
				{Name: "x", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				{Name: "y", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
				{Name: "z", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "c"}}), IsPlainField: true},
			},
		},
		{
			name:      "union_merges_positionally",
			statement: "SELECT 1 AS c1 UNION SELECT a FROM t",
			want: []analysis.QuerySpanResult{
				{Name: "c1", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
			},
		},
		{
			name:      "recursive_keyword_non_recursive_cte",
			statement: "WITH RECURSIVE t1 AS (SELECT 1 AS c1 UNION SELECT a FROM t) SELECT * FROM t1",
			want: []analysis.QuerySpanResult{
				{Name: "c1", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: false},
			},
		},
	}

	catalog := newExtractorTestCatalog()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
			require.NoError(t, err)
			require.Equal(t, tc.want, span.Results)
		})
	}
}

func TestQuerySpanPhase7_JSONTable(t *testing.T) {
	span, err := resolveExtractorSpan(newExtractorTestCatalog(),
		`SELECT *
FROM products,
JSON_TABLE(product_info, '$' COLUMNS (
  product_id INT PATH '$.id',
  product_name VARCHAR(50) PATH '$.name'
)) AS jt`,
		"db",
		false,
	)
	require.NoError(t, err)
	require.Equal(t, []analysis.QuerySpanResult{
		{Name: "product_info", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: true},
		{Name: "product_id", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: true},
		{Name: "product_name", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: true},
	}, span.Results)
}

func TestQuerySpanPhase9_ResourceNotFoundFailOpen(t *testing.T) {
	dbMeta := &metadata.DatabaseSchemaMetadata{Name: "db"}
	span, err := resolveExtractorSpan(newExtractorCatalog([]*metadata.DatabaseSchemaMetadata{dbMeta}), "SELECT * FROM t WHERE a > 0", "db", false)
	require.NoError(t, err)
	require.Equal(t, analysis.Select, span.Type)
	require.Equal(t, sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t"}}), span.SourceColumns)
	require.Empty(t, span.Results)
	require.ErrorAs(t, span.NotFoundError, new(*analysis.ResourceNotFoundError))
}

func TestQuerySpanSystematicMigrationRegressions(t *testing.T) {
	catalog := newExtractorTestCatalog()

	t.Run("derived_table_column_aliases_are_applied", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT x.c1 FROM (SELECT a, b FROM t) AS x(c1, c2)",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "c1", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
		}, span.Results)
	})

	t.Run("in_subquery_sources_are_part_of_result_lineage", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT a IN (SELECT t2.c FROM t2) AS matched FROM t1",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{
				Name: "matched",
				SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
					{Database: "db", Table: "t1", Column: "a"},
					{Database: "db", Table: "t2", Column: "c"},
				}),
				IsPlainField: false,
			},
		}, span.Results)
	})

	t.Run("explicit_expression_nodes_do_not_drop_lineage", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			`SELECT
  EXISTS (SELECT t2.a FROM t2 WHERE t2.a = t.a) AS exists_field,
  CONVERT(a USING utf8mb4) AS converted,
  a COLLATE utf8mb4_bin AS collated,
  MATCH(a) AGAINST (b) AS matched,
  ROW(a, b) AS row_field,
  a MEMBER OF(c) AS member_field,
  a + INTERVAL b DAY AS interval_field
FROM t`,
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{
				Name: "exists_field",
				SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{
					{Database: "db", Table: "t2", Column: "a"},
				}),
				IsPlainField: false,
			},
			{Name: "converted", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: false},
			{Name: "collated", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: false},
			{Name: "matched", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t", Column: "b"}}), IsPlainField: false},
			{Name: "row_field", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t", Column: "b"}}), IsPlainField: false},
			{Name: "member_field", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t", Column: "c"}}), IsPlainField: false},
			{Name: "interval_field", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t", Column: "b"}}), IsPlainField: false},
		}, span.Results)
	})

	t.Run("legacy_dml_roots_stay_dml", func(t *testing.T) {
		tests := []string{
			"CALL p()",
			"DO 1",
			"HANDLER t OPEN",
			"HANDLER t READ FIRST",
			"HANDLER t CLOSE",
		}
		for _, statement := range tests {
			span, err := resolveExtractorSpan(catalog, statement, "db", false)
			require.NoError(t, err, statement)
			require.Equal(t, analysis.DML, span.Type, statement)
			require.Empty(t, span.Results, statement)
		}
	})

	// OceanBase has no TABLE statement; only VALUES is a query primary here.
	t.Run("values_root_returns_select_results", func(t *testing.T) {
		valuesSpan, err := resolveExtractorSpan(catalog, "VALUES ROW(1, 2 + 3)", "db", false)
		require.NoError(t, err)
		require.Equal(t, analysis.Select, valuesSpan.Type)
		require.Equal(t, []analysis.QuerySpanResult{
			// MySQL names a VALUES column by its position (span.tsv).
			{Name: "column_0", SourceColumns: analysis.ColumnSet{}, IsPlainField: true},
			{Name: "column_1", SourceColumns: analysis.ColumnSet{}, IsPlainField: false},
		}, valuesSpan.Results)
	})
}

func TestQuerySpanScenarioBatch1_RootAndQueryTypeCoverage(t *testing.T) {
	catalog := newExtractorTestCatalog()

	t.Run("select_family_roots", func(t *testing.T) {
		tests := []struct {
			name          string
			statement     string
			wantType      analysis.QueryType
			wantResults   []analysis.QuerySpanResult
			wantResources []analysis.ColumnResource
		}{
			{
				name:      "values_default",
				statement: "VALUES ROW(DEFAULT)",
				wantType:  analysis.Select,
				wantResults: []analysis.QuerySpanResult{
					// OceanBase names a VALUES column by its position (span.tsv).
					{Name: "column_0", SourceColumns: analysis.ColumnSet{}, IsPlainField: true},
				},
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
				require.NoError(t, err)
				require.Equal(t, tc.wantType, span.Type)
				require.Equal(t, tc.wantResults, span.Results)
				require.Equal(t, sourceColumnSetFromResources(tc.wantResources), span.SourceColumns)
			})
		}
	})

	t.Run("multiple_statements_are_rejected", func(t *testing.T) {
		_, err := resolveExtractorSpan(catalog, "SELECT 1; SELECT 2;", "db", false)
		require.ErrorContains(t, err, "expected exactly 1 statement")
	})

	t.Run("ddl_bucket_roots", func(t *testing.T) {
		tests := []string{
			"CREATE DATABASE d",
			"CREATE VIEW v AS SELECT a FROM t",
			"ALTER TABLE t ADD COLUMN d INT",
			"DROP TABLE t",
			"RENAME TABLE t TO t_new",
			"TRUNCATE TABLE t",
		}
		for _, statement := range tests {
			span, err := resolveExtractorSpan(catalog, statement, "db", false)
			require.NoError(t, err, statement)
			require.Equal(t, analysis.DDL, span.Type, statement)
			require.Empty(t, span.Results, statement)
		}
	})

	t.Run("dml_bucket_roots", func(t *testing.T) {
		tests := []string{
			"UPDATE t SET a = 1",
			"DELETE FROM t WHERE a = 1",
			"BEGIN",
			"COMMIT",
			"ROLLBACK",
			"SAVEPOINT s",
			"LOCK TABLES t READ",
			"UNLOCK TABLES",
			"PREPARE stmt FROM 'SELECT 1'",
			"EXECUTE stmt",
			"DEALLOCATE PREPARE stmt",
		}
		for _, statement := range tests {
			span, err := resolveExtractorSpan(catalog, statement, "db", false)
			require.NoError(t, err, statement)
			require.Equal(t, analysis.DML, span.Type, statement)
			require.Empty(t, span.Results, statement)
		}
	})
}

func TestQuerySpanScenarioBatch4_QueryTypeEdges(t *testing.T) {
	catalog := newExtractorTestCatalog()

	t.Run("legacy_query_type_buckets", func(t *testing.T) {
		tests := []struct {
			statement string
			want      analysis.QueryType
		}{
			{statement: "SET PASSWORD = 'new_password'", want: analysis.DDL},
			{statement: "SET PASSWORD FOR u = PASSWORD('new_password')", want: analysis.DDL},
			{statement: "SET DEFAULT ROLE r TO u", want: analysis.DDL},
			{statement: "SET GLOBAL ob_query_timeout = 10", want: analysis.DDL},
			{statement: "SET @@GLOBAL.ob_query_timeout = 10", want: analysis.DDL},
			{statement: "SET @@global.ob_query_timeout = 10", want: analysis.DDL},
			{statement: "SET sql_mode = '', GLOBAL ob_query_timeout = 10", want: analysis.DDL},
			{statement: "SET GLOBAL TRANSACTION ISOLATION LEVEL READ COMMITTED", want: analysis.DDL},
			{statement: "SET sql_mode = ''", want: analysis.Select},
			{statement: "SET SESSION sql_mode = ''", want: analysis.Select},
			{statement: "SET @@SESSION.sql_mode = ''", want: analysis.Select},
			{statement: "SET @x = 1", want: analysis.Select},
			{statement: "SET NAMES utf8mb4", want: analysis.Select},
			{statement: "SET TRANSACTION ISOLATION LEVEL READ COMMITTED", want: analysis.Select},
			{statement: "USE db", want: analysis.Select},
			{statement: "CHECKSUM TABLE t", want: analysis.DML},
			{statement: "ALTER SYSTEM SET ob_query_timeout = 10", want: analysis.DDL},
			{statement: "ALTER SYSTEM MAJOR FREEZE", want: analysis.DDL},
			{statement: "AUDIT CLUSTER", want: analysis.DDL},
			{statement: "CREATE TENANT a", want: analysis.DDL},
			{statement: "CREATE OUTLINE o ON SELECT 1", want: analysis.DDL},
			{statement: "DUMP ENTITY ALL", want: analysis.DML},
			{statement: "CREATE USER u IDENTIFIED BY 'p'", want: analysis.DDL},
			{statement: "ALTER USER u IDENTIFIED BY 'p2'", want: analysis.DDL},
			{statement: "DROP USER u", want: analysis.DDL},
			{statement: "GRANT SELECT ON *.* TO u", want: analysis.DDL},
			{statement: "REVOKE SELECT ON *.* FROM u", want: analysis.DDL},
			{statement: "IMPORT TABLE FROM '/tmp/t.sdi'", want: analysis.DDL},
			{statement: "REPLACE INTO t VALUES(1, 2, 3)", want: analysis.DML},
			{statement: "LOAD DATA INFILE '/tmp/t.csv' INTO TABLE t", want: analysis.DML},
			{statement: "CHANGE REPLICATION SOURCE TO SOURCE_HOST = '127.0.0.1'", want: analysis.DML},
			{statement: "START REPLICA", want: analysis.DML},
			{statement: "STOP REPLICA", want: analysis.DML},
			{statement: "RESET REPLICA", want: analysis.DML},
			{statement: "PURGE BINARY LOGS TO 'mysql-bin.010'", want: analysis.DML},
			{statement: "RESET MASTER", want: analysis.DML},
			{statement: "START GROUP_REPLICATION", want: analysis.DML},
			{statement: "STOP GROUP_REPLICATION", want: analysis.DML},
			{statement: "HELP 'contents'", want: analysis.SelectInfoSchema},
		}
		for _, tc := range tests {
			span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
			require.NoError(t, err, tc.statement)
			require.Equal(t, tc.want, span.Type, tc.statement)
			require.Empty(t, span.Results, tc.statement)
		}
	})

	// A compound statement parses only inside a stored program's body.
	t.Run("stored_program_statements", func(t *testing.T) {
		for _, node := range []ast.Node{&ast.BeginEndBlock{}, &ast.CaseStmtNode{}} {
			require.Equal(t, analysis.DML, classifyQueryType(node, false, ""), "%T", node)
		}
	})
}

func TestQuerySpanScenarioBatch1_ExpressionCoverage(t *testing.T) {
	catalog := newExtractorTestCatalog()

	t.Run("quoted_identifier_names", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT `select`, `Camel` AS `ExactCase` FROM keyword_table",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "select", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "keyword_table", Column: "select"}}), IsPlainField: true},
			{Name: "ExactCase", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "keyword_table", Column: "Camel"}}), IsPlainField: true},
		}, span.Results)
	})

	t.Run("variable_refs_have_empty_lineage", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT @x AS user_var, @@version AS system_var",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "user_var", SourceColumns: analysis.ColumnSet{}, IsPlainField: true},
			{Name: "system_var", SourceColumns: analysis.ColumnSet{}, IsPlainField: true},
		}, span.Results)
	})

	t.Run("json_extract_operator_uses_object_lineage", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT product_info->'$.id' AS id FROM products",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "id", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: false},
		}, span.Results)
	})

	t.Run("group_concat_separator_is_a_string", func(t *testing.T) {
		// opt_separator is SEPARATOR STRING_VALUE (sql_parser_mysql_mode.y:3975),
		// so a separator reads no column, and OceanBase 4.3.5 answers 1064 for
		// SEPARATOR b.
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT GROUP_CONCAT(a SEPARATOR ',') AS gc FROM t",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "gc", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: false},
		}, span.Results)
		_, err = resolveExtractorSpan(catalog, "SELECT GROUP_CONCAT(a SEPARATOR b) AS gc FROM t", "db", false)
		require.Error(t, err)
	})

	t.Run("group_concat_order_by_contributes_lineage", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT GROUP_CONCAT(a ORDER BY b) AS gc FROM t",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "gc", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t", Column: "b"}}), IsPlainField: false},
		}, span.Results)
	})

	t.Run("duplicate_output_names_are_preserved", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"SELECT a AS x, b AS x FROM t",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "x", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
			{Name: "x", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
		}, span.Results)
	})
}

func TestQuerySpanScenarioBatch2_FromJoinAndScopeCoverage(t *testing.T) {
	catalog := newExtractorTestCatalog()

	t.Run("table_source_variants", func(t *testing.T) {
		tests := []struct {
			name      string
			statement string
			want      []analysis.QuerySpanResult
			wantSrc   []analysis.ColumnResource
		}{
			{
				name:      "database_qualified_table",
				statement: "SELECT db.t.a FROM db.t",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				},
				wantSrc: []analysis.ColumnResource{{Database: "db", Table: "t"}},
			},
			{
				name:      "parenthesized_single_table",
				statement: "SELECT a FROM (t)",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				},
				wantSrc: []analysis.ColumnResource{{Database: "db", Table: "t"}},
			},
			{
				name:      "comma_separated_tables",
				statement: "SELECT t1.a, t2.b FROM t1, t2",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "a"}}), IsPlainField: true},
					{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "b"}}), IsPlainField: true},
				},
				wantSrc: []analysis.ColumnResource{{Database: "db", Table: "t1"}, {Database: "db", Table: "t2"}},
			},
			{
				name:      "dual",
				statement: "SELECT 1 FROM DUAL",
				want: []analysis.QuerySpanResult{
					{Name: "1", SourceColumns: analysis.ColumnSet{}, IsPlainField: true},
				},
			},
			{
				name:      "dual_join_right",
				statement: "SELECT t.a FROM t JOIN DUAL",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				},
				wantSrc: []analysis.ColumnResource{{Database: "db", Table: "t"}},
			},
			{
				name:      "dual_join_left",
				statement: "SELECT t.a FROM DUAL JOIN t",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
				},
				wantSrc: []analysis.ColumnResource{{Database: "db", Table: "t"}},
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
				require.NoError(t, err)
				require.Equal(t, tc.want, span.Results)
				require.Equal(t, sourceColumnSetFromResources(tc.wantSrc), span.SourceColumns)
			})
		}
	})

	t.Run("join_variants_expose_columns", func(t *testing.T) {
		tests := []string{
			"SELECT * FROM t1 STRAIGHT_JOIN t2",
			"SELECT * FROM t1 LEFT JOIN t2 ON t1.a = t2.a",
			"SELECT * FROM t1 RIGHT JOIN t2 ON t1.a = t2.a",
			"SELECT * FROM t1 NATURAL LEFT JOIN t2",
			"SELECT * FROM t1 NATURAL RIGHT JOIN t2",
		}
		// A NATURAL join's merged column comes from both tables.
		want := []analysis.QuerySpanResult{
			{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "a"}, {Database: "db", Table: "t2", Column: "a"}}), IsPlainField: true},
			{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "b"}, {Database: "db", Table: "t2", Column: "b"}}), IsPlainField: true},
			{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "c"}, {Database: "db", Table: "t2", Column: "c"}}), IsPlainField: true},
		}
		wantNonNatural := []analysis.QuerySpanResult{
			{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "a"}}), IsPlainField: true},
			{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "b"}}), IsPlainField: true},
			{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "c"}}), IsPlainField: true},
		}
		wantNonNatural = append(wantNonNatural,
			analysis.QuerySpanResult{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "a"}}), IsPlainField: true},
			analysis.QuerySpanResult{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "b"}}), IsPlainField: true},
			analysis.QuerySpanResult{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "c"}}), IsPlainField: true},
		)
		for i, statement := range tests {
			span, err := resolveExtractorSpan(catalog, statement, "db", false)
			require.NoError(t, err, statement)
			if i < 3 {
				require.Equal(t, wantNonNatural, span.Results, statement)
			} else {
				require.Equal(t, want, span.Results, statement)
			}
			require.Equal(t, sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1"}, {Database: "db", Table: "t2"}}), span.SourceColumns, statement)
		}
	})

	t.Run("derived_table_edges", func(t *testing.T) {
		_, err := resolveExtractorSpan(
			catalog,
			"SELECT * FROM (SELECT a, b FROM t) AS x(c1)",
			"db",
			false,
		)
		require.ErrorContains(t, err, "derived table column list length")

		span, err := resolveExtractorSpan(
			catalog,
			"SELECT y.c1 FROM (SELECT x.c1 FROM (SELECT a FROM t) AS x(c1)) AS y",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "c1", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
		}, span.Results)

		span, err = resolveExtractorSpan(
			catalog,
			"SELECT x.a FROM t, LATERAL (SELECT t.a) AS x",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
		}, span.Results)
	})

	t.Run("join_dependency_edges", func(t *testing.T) {
		tests := []struct {
			name      string
			statement string
			want      []analysis.QuerySpanResult
			wantSrc   []analysis.ColumnResource
		}{
			{
				name:      "join_on_subquery_contributes_access_table",
				statement: "SELECT t1.a FROM t1 JOIN t2 ON EXISTS (SELECT t.a FROM t WHERE t.a = t2.a)",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "a"}}), IsPlainField: true},
				},
				wantSrc: []analysis.ColumnResource{
					{Database: "db", Table: "t1"},
					{Database: "db", Table: "t2"},
					{Database: "db", Table: "t"},
				},
			},
			{
				name:      "nested_join_tree_preserves_visible_order",
				statement: "SELECT * FROM t1 JOIN (t2 JOIN t ON t2.a = t.a) ON t1.a = t2.a",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "a"}}), IsPlainField: true},
					{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "b"}}), IsPlainField: true},
					{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "c"}}), IsPlainField: true},
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "a"}}), IsPlainField: true},
					{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "b"}}), IsPlainField: true},
					{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "c"}}), IsPlainField: true},
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
					{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
					{Name: "c", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "c"}}), IsPlainField: true},
				},
				wantSrc: []analysis.ColumnResource{
					{Database: "db", Table: "t1"},
					{Database: "db", Table: "t2"},
					{Database: "db", Table: "t"},
				},
			},
			{
				name:      "parenthesized_table_reference_list",
				statement: "SELECT t1.a, t2.b FROM (t1, t2)",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t1", Column: "a"}}), IsPlainField: true},
					{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "b"}}), IsPlainField: true},
				},
				wantSrc: []analysis.ColumnResource{
					{Database: "db", Table: "t1"},
					{Database: "db", Table: "t2"},
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
				require.NoError(t, err)
				require.Equal(t, tc.want, span.Results)
				require.Equal(t, sourceColumnSetFromResources(tc.wantSrc), span.SourceColumns)
			})
		}
	})
}

func TestQuerySpanScenarioBatch2_SubqueryCTEAndSetCoverage(t *testing.T) {
	catalog := newExtractorTestCatalog()

	t.Run("subquery_access_locations", func(t *testing.T) {
		tests := []string{
			"SELECT a FROM t WHERE EXISTS (SELECT t2.a FROM t2)",
			"SELECT a FROM t GROUP BY a HAVING EXISTS (SELECT t2.a FROM t2)",
			"SELECT a FROM t ORDER BY (SELECT t2.a FROM t2)",
		}
		for _, statement := range tests {
			span, err := resolveExtractorSpan(catalog, statement, "db", false)
			require.NoError(t, err, statement)
			require.Equal(t, sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t"}, {Database: "db", Table: "t2"}}), span.SourceColumns, statement)
		}
	})

	t.Run("cte_and_set_error_edges", func(t *testing.T) {
		_, err := resolveExtractorSpan(
			catalog,
			"WITH c(x) AS (SELECT a, b FROM t) SELECT * FROM c",
			"db",
			false,
		)
		require.ErrorContains(t, err, "CTE column list")

		_, err = resolveExtractorSpan(
			catalog,
			"WITH RECURSIVE c(x) AS (SELECT a, b FROM t UNION SELECT a, b FROM t2) SELECT * FROM c",
			"db",
			false,
		)
		require.ErrorContains(t, err, "different column counts")

		_, err = resolveExtractorSpan(
			catalog,
			"SELECT a FROM t UNION SELECT a, b FROM t2",
			"db",
			false,
		)
		require.ErrorContains(t, err, "UNION operator left has 1 fields, right has 2 fields")

		span, err := resolveExtractorSpan(
			catalog,
			"WITH c1 AS (SELECT a FROM c2), c2 AS (SELECT a FROM t) SELECT * FROM c1",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Empty(t, span.Results)
		require.ErrorAs(t, span.NotFoundError, new(*analysis.ResourceNotFoundError))
	})

	t.Run("set_operation_in_derived_and_cte", func(t *testing.T) {
		tests := []string{
			"SELECT x.a FROM (SELECT a FROM t UNION SELECT a FROM t2) AS x",
			"WITH c AS (SELECT a FROM t UNION SELECT a FROM t2) SELECT a FROM c",
		}
		for _, statement := range tests {
			span, err := resolveExtractorSpan(catalog, statement, "db", false)
			require.NoError(t, err, statement)
			require.Equal(t, []analysis.QuerySpanResult{
				{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t2", Column: "a"}}), IsPlainField: true},
			}, span.Results, statement)
		}
	})

	t.Run("additional_set_operation_edges", func(t *testing.T) {
		tests := []struct {
			name      string
			statement string
			want      []analysis.QuerySpanResult
		}{
			{
				name:      "intersect",
				statement: "SELECT a FROM t INTERSECT SELECT a FROM t2",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t2", Column: "a"}}), IsPlainField: true},
				},
			},
			{
				name:      "except",
				statement: "SELECT a FROM t EXCEPT SELECT a FROM t2",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t2", Column: "a"}}), IsPlainField: true},
				},
			},
			{
				name:      "parenthesized_grouping",
				statement: "SELECT a FROM t UNION (SELECT a FROM t2 UNION SELECT b FROM t1)",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t2", Column: "a"}, {Database: "db", Table: "t1", Column: "b"}}), IsPlainField: true},
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
				require.NoError(t, err)
				require.Equal(t, tc.want, span.Results)
			})
		}
	})

	t.Run("scope_resolution_edges", func(t *testing.T) {
		tests := []struct {
			name      string
			statement string
			want      []analysis.QuerySpanResult
		}{
			{
				name:      "nested_subquery_nearest_scope_alias",
				statement: "SELECT (SELECT x.a FROM t2 AS x WHERE x.b = outer_t.b) AS inner_a FROM t AS outer_t",
				want: []analysis.QuerySpanResult{
					{Name: "inner_a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "a"}}), IsPlainField: true},
				},
			},
			{
				name:      "unqualified_inner_column_resolves_in_the_subquery_first",
				statement: "SELECT (SELECT a FROM t2) AS inner_a FROM t1",
				want: []analysis.QuerySpanResult{
					{Name: "inner_a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "a"}}), IsPlainField: true},
				},
			},
			{
				name:      "inner_alias_shadows_the_outer_alias",
				statement: "SELECT (SELECT x.a FROM t2 AS x) AS inner_a FROM t1 AS x",
				want: []analysis.QuerySpanResult{
					{Name: "inner_a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "a"}}), IsPlainField: true},
				},
			},
			{
				name:      "cte_name_shadows_physical_table",
				statement: "WITH t AS (SELECT b FROM t2) SELECT * FROM t",
				want: []analysis.QuerySpanResult{
					{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t2", Column: "b"}}), IsPlainField: true},
				},
			},
			{
				name:      "nested_cte_visibility_order",
				statement: "WITH c1 AS (SELECT a FROM t), c2 AS (SELECT a FROM c1 UNION SELECT b FROM t2) SELECT * FROM c2",
				want: []analysis.QuerySpanResult{
					{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t2", Column: "b"}}), IsPlainField: true},
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
				require.NoError(t, err)
				require.Equal(t, tc.want, span.Results)
			})
		}
	})

	t.Run("recursive_cte_reaches_stable_source_closure", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"WITH RECURSIVE c(x) AS (SELECT a FROM t UNION SELECT t2.b FROM t2 JOIN c ON c.x = t2.a) SELECT * FROM c",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "x", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t2", Column: "b"}}), IsPlainField: false},
		}, span.Results)
	})

	t.Run("recursive_cte_left_deep_set_op_registers_before_recursive_left_branch", func(t *testing.T) {
		span, err := resolveExtractorSpan(
			catalog,
			"WITH RECURSIVE c(x) AS (SELECT a FROM t UNION SELECT t2.b FROM t2 JOIN c ON c.x = t2.a UNION SELECT t2.c FROM t2 JOIN c ON c.x = t2.b) SELECT * FROM c",
			"db",
			false,
		)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "x", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}, {Database: "db", Table: "t2", Column: "b"}, {Database: "db", Table: "t2", Column: "c"}}), IsPlainField: false},
		}, span.Results)
	})
}

func TestQuerySpanScenarioBatch4_JSONTableCoverage(t *testing.T) {
	span, err := resolveExtractorSpan(newExtractorTestCatalog(),
		`SELECT *
FROM products,
JSON_TABLE(product_info, '$' COLUMNS (
  product_id INT PATH '$.id',
  NESTED PATH '$.variants[*]' COLUMNS (
    variant_id INT PATH '$.id',
    variant_name VARCHAR(50) PATH '$.name'
  )
)) AS jt`,
		"db",
		false,
	)
	require.NoError(t, err)
	require.Equal(t, []analysis.QuerySpanResult{
		{Name: "product_info", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: true},
		{Name: "product_id", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: true},
		{Name: "variant_id", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: true},
		{Name: "variant_name", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: true},
	}, span.Results)

	// A JSON_TABLE without an alias is one of the grammar's table factor
	// alternatives; its columns carry the lineage of the expression the factor
	// reads, so they resolve named as written.
	span, err = resolveExtractorSpan(newExtractorTestCatalog(),
		`SELECT *
FROM products,
JSON_TABLE(product_info, '$' COLUMNS (
  product_id INT PATH '$.id'
))`,
		"db",
		false,
	)
	require.NoError(t, err)
	require.Equal(t, []analysis.QuerySpanResult{
		{Name: "product_info", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: true},
		{Name: "product_id", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "products", Column: "product_info"}}), IsPlainField: true},
	}, span.Results)
}

func TestQuerySpanScenarioBatch4_AccessTableExpressions(t *testing.T) {
	catalog := newExtractorTestCatalog()

	tests := []struct {
		name      string
		statement string
		want      []analysis.ColumnResource
	}{
		{
			name:      "function_argument_subquery",
			statement: "SELECT COALESCE((SELECT t2.a FROM t2), a) FROM t",
			want: []analysis.ColumnResource{
				{Database: "db", Table: "t"},
				{Database: "db", Table: "t2"},
			},
		},
		{
			name:      "function_order_by_subquery",
			statement: "SELECT GROUP_CONCAT(a ORDER BY (SELECT t2.b FROM t2)) FROM t",
			want: []analysis.ColumnResource{
				{Database: "db", Table: "t"},
				{Database: "db", Table: "t2"},
			},
		},
		{
			name:      "json_table_document_subquery",
			statement: "SELECT * FROM JSON_TABLE((SELECT product_info FROM products), '$' COLUMNS (product_id INT PATH '$.id')) AS jt",
			want: []analysis.ColumnResource{
				{Database: "db", Table: "products"},
			},
		},
		{
			name:      "values_subquery",
			statement: "VALUES ROW((SELECT a FROM t))",
			want: []analysis.ColumnResource{
				{Database: "db", Table: "t"},
			},
		},
		{
			name:      "set_assignment_subquery",
			statement: "SET @x = (SELECT a FROM t)",
			want: []analysis.ColumnResource{
				{Database: "db", Table: "t"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			span, err := resolveExtractorSpan(catalog, tc.statement, "db", false)
			require.NoError(t, err)
			require.Equal(t, sourceColumnSetFromResources(tc.want), span.SourceColumns)
		})
	}
}

func TestQuerySpanScenarioBatch3_ErrorAndMetadataCoverage(t *testing.T) {
	t.Run("error_semantics", func(t *testing.T) {
		catalog := newExtractorTestCatalog()

		_, err := resolveExtractorSpan(catalog, "SELECT a INTO @x FROM t", "db", false)
		require.ErrorContains(t, err, "unsupported select statement with into")

		_, err = resolveExtractorSpan(catalog, "SELECT FROM", "db", false)
		require.Error(t, err)

		_, err = resolveExtractorSpan(catalog, "SELECT * FORM invalid_table;", "db", false)
		require.Error(t, err)

		span, err := resolveExtractorSpan(catalog, "", "db", false)
		require.NoError(t, err)
		require.Equal(t, analysis.Select, span.Type)
		require.Empty(t, span.Results)
		require.Empty(t, span.SourceColumns)

		span, err = resolveExtractorSpan(catalog, "EXPLAIN SELECT * FROM missing", "db", false)
		require.NoError(t, err)
		require.Equal(t, analysis.Explain, span.Type)
		require.Empty(t, span.Results)
		require.Nil(t, span.NotFoundError)

		_, err = resolveExtractorSpan(catalog, "INSERT INTO t SELECT * FROM mysql.user", "db", false)
		require.ErrorIs(t, err, ErrMixUserSystemTables)

		_, err = resolveExtractorSpan(catalog, "CREATE TABLE new_t AS SELECT * FROM mysql.user", "db", false)
		require.ErrorIs(t, err, ErrMixUserSystemTables)

		_, err = resolveExtractorSpan(catalog, "EXPLAIN SELECT * FROM t, mysql.user", "db", false)
		require.ErrorIs(t, err, ErrMixUserSystemTables)

		_, err = resolveExtractorSpan(catalog, "CALL p((SELECT a FROM t), (SELECT user FROM mysql.user))", "db", false)
		require.ErrorIs(t, err, ErrMixUserSystemTables)

		_, err = resolveExtractorSpan(catalog, "SET @x = (SELECT a FROM t), @y = (SELECT user FROM mysql.user)", "db", false)
		require.ErrorIs(t, err, ErrMixUserSystemTables)

		_, err = resolveExtractorSpan(catalog, "LOCK TABLES t READ, mysql.user READ", "db", false)
		require.ErrorIs(t, err, ErrMixUserSystemTables)

		_, err = resolveExtractorSpan(catalog, "DROP TABLE t, mysql.user", "db", false)
		require.ErrorIs(t, err, ErrMixUserSystemTables)

		_, err = resolveExtractorSpan(catalog, "RENAME TABLE t TO t_new, mysql.user TO mysql.user_new", "db", false)
		require.ErrorIs(t, err, ErrMixUserSystemTables)
	})

	t.Run("view_lineage", func(t *testing.T) {
		catalog := newViewExtractorCatalog()

		span, err := resolveExtractorSpan(catalog, "SELECT * FROM v", "db", false)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "va", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
			{Name: "b", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "b"}}), IsPlainField: true},
		}, span.Results)

		span, err = resolveExtractorSpan(catalog, "SELECT * FROM v2", "db", false)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "va", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
		}, span.Results)
	})

	t.Run("missing_view_dependency_fails_open", func(t *testing.T) {
		catalog := newViewExtractorCatalog()
		span, err := resolveExtractorSpan(catalog, "SELECT * FROM broken_v", "db", false)
		require.NoError(t, err)
		require.Equal(t, analysis.Select, span.Type)
		require.Empty(t, span.Results)
		require.ErrorAs(t, span.NotFoundError, new(*analysis.ResourceNotFoundError))
	})

	t.Run("system_schema_detection", func(t *testing.T) {
		tests := []struct {
			name                string
			statement           string
			ignoreCaseSensitive bool
			wantType            analysis.QueryType
			wantSource          []analysis.ColumnResource
			wantNotFound        bool
		}{
			{
				name:      "information_schema_lowercase",
				statement: "SELECT * FROM information_schema.tables",
				wantType:  analysis.SelectInfoSchema,
			},
			{
				name:                "information_schema_uppercase_ignore_case",
				statement:           "SELECT * FROM INFORMATION_SCHEMA.tables",
				ignoreCaseSensitive: true,
				wantType:            analysis.SelectInfoSchema,
			},
			{
				name:      "information_schema_uppercase_case_sensitive",
				statement: "SELECT * FROM INFORMATION_SCHEMA.tables",
				wantType:  analysis.SelectInfoSchema,
			},
			{
				name:      "performance_schema_lowercase",
				statement: "SELECT * FROM performance_schema.events_statements_current",
				wantType:  analysis.SelectInfoSchema,
			},
			{
				name:      "mysql_lowercase",
				statement: "SELECT * FROM mysql.user",
				wantType:  analysis.SelectInfoSchema,
			},
			{
				name:                "mysql_uppercase_ignore_case",
				statement:           "SELECT * FROM MYSQL.user",
				ignoreCaseSensitive: true,
				wantType:            analysis.SelectInfoSchema,
			},
			{
				name:         "mysql_uppercase_case_sensitive",
				statement:    "SELECT * FROM MYSQL.user",
				wantType:     analysis.Select,
				wantNotFound: true,
				wantSource: []analysis.ColumnResource{
					{Database: "MYSQL", Table: "user"},
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				span, err := resolveExtractorSpan(newExtractorTestCatalog(), tc.statement, "db", tc.ignoreCaseSensitive)
				require.NoError(t, err)
				require.Equal(t, tc.wantType, span.Type)
				require.Equal(t, sourceColumnSetFromResources(tc.wantSource), span.SourceColumns)
				if tc.wantNotFound {
					require.ErrorAs(t, span.NotFoundError, new(*analysis.ResourceNotFoundError))
				} else {
					require.Nil(t, span.NotFoundError)
				}
			})
		}
	})
}

func TestQuerySpanScenarioBatch4_CaseSensitivityCoverage(t *testing.T) {
	catalog := newExtractorTestCatalog()

	t.Run("table_alias_case_sensitivity", func(t *testing.T) {
		span, err := resolveExtractorSpan(catalog, "SELECT X.a FROM t AS x", "db", false)
		require.NoError(t, err)
		require.Empty(t, span.Results)
		require.ErrorAs(t, span.NotFoundError, new(*analysis.ResourceNotFoundError))

		span, err = resolveExtractorSpan(catalog, "SELECT X.a FROM t AS x", "db", true)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
		}, span.Results)
	})

	t.Run("derived_table_alias_case_sensitivity", func(t *testing.T) {
		span, err := resolveExtractorSpan(catalog, "SELECT X.a FROM (SELECT a FROM t) AS x", "db", false)
		require.NoError(t, err)
		require.Empty(t, span.Results)
		require.ErrorAs(t, span.NotFoundError, new(*analysis.ResourceNotFoundError))

		span, err = resolveExtractorSpan(catalog, "SELECT X.a FROM (SELECT a FROM t) AS x", "db", true)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
		}, span.Results)
	})

	t.Run("cte_name_case_sensitivity", func(t *testing.T) {
		span, err := resolveExtractorSpan(catalog, "WITH c AS (SELECT a FROM t) SELECT C.a FROM c AS C", "db", false)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
		}, span.Results)
	})
}

func TestQuerySpanScenarioBatch5_MetadataCoverage(t *testing.T) {
	t.Run("duplicate_database_case_uses_ignore_case_setting", func(t *testing.T) {
		catalog := newCaseCollisionExtractorCatalog()

		span, err := resolveExtractorSpan(catalog, "SELECT DB.t.a FROM DB.t", "db", false)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "DB", Table: "t", Column: "a"}}), IsPlainField: true},
		}, span.Results)
		require.Equal(t, sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "DB", Table: "t"}}), span.SourceColumns)

		span, err = resolveExtractorSpan(catalog, "SELECT DB.t.a FROM DB.t", "db", true)
		require.NoError(t, err)
		require.Equal(t, []analysis.QuerySpanResult{
			{Name: "a", SourceColumns: sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "db", Table: "t", Column: "a"}}), IsPlainField: true},
		}, span.Results)
		require.Equal(t, sourceColumnSetFromResources([]analysis.ColumnResource{{Database: "DB", Table: "t"}}), span.SourceColumns)
	})
}

func sourceColumnSetFromResources(resources []analysis.ColumnResource) analysis.ColumnSet {
	result := make(analysis.ColumnSet)
	for _, resource := range resources {
		result[resource] = true
	}
	return result
}

func newViewExtractorCatalog() Catalog {
	dbMeta := &metadata.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadata.SchemaMetadata{
			{
				Name: "",
				Tables: []*metadata.TableMetadata{
					{
						Name: "t",
						Columns: []*metadata.ColumnMetadata{
							{Name: "a"},
							{Name: "b"},
						},
					},
				},
				Views: []*metadata.ViewMetadata{
					{
						Name:       "v",
						Definition: "SELECT a AS va, b FROM t",
					},
					{
						Name:       "v2",
						Definition: "SELECT va FROM v",
					},
					{
						Name:       "broken_v",
						Definition: "SELECT missing FROM t",
					},
				},
			},
		},
	}
	return newExtractorCatalog([]*metadata.DatabaseSchemaMetadata{dbMeta})
}

func newExtractorTestCatalog() Catalog {
	dbMeta := &metadata.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadata.SchemaMetadata{
			{
				Name: "",
				Tables: []*metadata.TableMetadata{
					{
						Name: "t",
						Columns: []*metadata.ColumnMetadata{
							{Name: "a"},
							{Name: "b"},
							{Name: "c"},
						},
					},
					{
						Name: "t1",
						Columns: []*metadata.ColumnMetadata{
							{Name: "a"},
							{Name: "b"},
							{Name: "c"},
						},
					},
					{
						Name: "t2",
						Columns: []*metadata.ColumnMetadata{
							{Name: "a"},
							{Name: "b"},
							{Name: "c"},
						},
					},
					{
						Name: "galleries",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id"},
							{Name: "city"},
						},
					},
					{
						Name: "paintings",
						Columns: []*metadata.ColumnMetadata{
							{Name: "id"},
							{Name: "gallery_id"},
						},
					},
					{
						Name: "products",
						Columns: []*metadata.ColumnMetadata{
							{Name: "product_info"},
						},
					},
					{
						Name: "keyword_table",
						Columns: []*metadata.ColumnMetadata{
							{Name: "select"},
							{Name: "Camel"},
						},
					},
				},
			},
		},
	}
	return newExtractorCatalog([]*metadata.DatabaseSchemaMetadata{dbMeta})
}

func newCaseCollisionExtractorCatalog() Catalog {
	dbMetadata := &metadata.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadata.SchemaMetadata{
			{
				Name: "",
				Tables: []*metadata.TableMetadata{
					{
						Name: "t",
						Columns: []*metadata.ColumnMetadata{
							{Name: "a"},
						},
					},
				},
			},
		},
	}
	upperMetadata := &metadata.DatabaseSchemaMetadata{
		Name: "DB",
		Schemas: []*metadata.SchemaMetadata{
			{
				Name: "",
				Tables: []*metadata.TableMetadata{
					{
						Name: "t",
						Columns: []*metadata.ColumnMetadata{
							{Name: "a"},
						},
					},
				},
			},
		},
	}
	return newExtractorCatalog([]*metadata.DatabaseSchemaMetadata{dbMetadata, upperMetadata})
}

func resolveExtractorSpan(catalog Catalog, statement, defaultDatabase string, ignoreCaseSensitive bool) (*analysis.ResolvedSpan, error) {
	span, _, err := resolveQuerySpan(statement, ResolveOptions{
		DefaultDatabase:     defaultDatabase,
		IgnoreCaseSensitive: ignoreCaseSensitive,
		Catalog:             catalog,
	})
	return span, err
}

func newExtractorCatalog(dbs []*metadata.DatabaseSchemaMetadata) Catalog {
	byName := make(map[string]*metadata.DatabaseSchemaMetadata, len(dbs))
	names := make([]string, 0, len(dbs))
	for _, db := range dbs {
		byName[db.GetName()] = db
		names = append(names, db.GetName())
	}
	return Catalog{
		ListDatabaseNames: func() ([]string, error) {
			return names, nil
		},
		GetDatabase: func(name string) (Database, error) {
			if db, ok := byName[name]; ok {
				return &corpusDatabase{proto: db}, nil
			}
			return nil, fmt.Errorf("database %q not found", name)
		},
	}
}

// TestQueryTypeOfEveryAcceptedStatement resolves every statement that OceanBase and
// the parser both accept in oceanbase/parser's compat.tsv through Engine.QuerySpans,
// the path Bytebase reads a statement's type from. Bytebase refuses
// QueryTypeUnknown, and a statement the read-only check allows must not be
// typed as a write. A statement whose span fails is refused before its type is
// read, so it is not counted.
func TestQueryTypeOfEveryAcceptedStatement(t *testing.T) {
	file, err := compat.ReadFile(filepath.Join("..", "parser", "testdata", "compat.tsv"))
	require.NoError(t, err)
	request := analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: emptyDatabaseCatalog("db")}
	resolved := 0
	for _, row := range file.Rows {
		if row.Expected != compat.Accept {
			continue
		}
		for _, statement := range splitScript(row.Statement) {
			if statement.Empty {
				continue
			}
			list, err := parser.Parse(statement.Text)
			if err != nil || len(list.Items) != 1 {
				continue
			}
			spans, err := Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{{Text: statement.Text}})
			if err != nil {
				continue
			}
			resolved++
			queryType := spans[0].Type
			if use, ok := list.Items[0].(*ast.UseStmt); ok && use.Catalog != "" {
				// Another catalog's databases are not synced, so its USE stays refused.
				require.Equal(t, analysis.QueryTypeUnknown, queryType, statement.Text)
				continue
			}
			if queryType == analysis.QueryTypeUnknown {
				t.Errorf("%T %q: QueryTypeUnknown", list.Items[0], statement.Text)
			}
			readOnly, _ := ValidateQuery(list.Items)
			if readOnly && queryType != analysis.Select && queryType != analysis.SelectInfoSchema && queryType != analysis.Explain {
				t.Errorf("%T %q: read-only, typed %s", list.Items[0], statement.Text, queryType)
			}
		}
	}
	require.Greater(t, resolved, 7000)
}

// TestClassifyQueryTypeNamesEveryStatementNode fails when oceanbase/ast has a
// statement node that classifyQueryType does not name, which would leave the
// statement QueryTypeUnknown.
func TestClassifyQueryTypeNamesEveryStatementNode(t *testing.T) {
	notClassified := map[string]string{
		"RawStmt": "Parse returns statement nodes unwrapped",
	}
	named := typeSwitchCases(t, "query_span_extractor.go", "classifyQueryType")
	for _, name := range statementNodes(t, filepath.Join("..", "ast", "parsenodes.go")) {
		if _, ok := notClassified[name]; ok {
			continue
		}
		if !named[name] {
			t.Errorf("classifyQueryType does not name ast.%s", name)
		}
	}
}

// statementNodes lists the types in an AST file with a stmtNode method.
func statementNodes(t *testing.T, path string) []string {
	t.Helper()
	file, err := goparser.ParseFile(token.NewFileSet(), path, nil, 0)
	require.NoError(t, err)
	var names []string
	for _, decl := range file.Decls {
		fn, ok := decl.(*goast.FuncDecl)
		if !ok || fn.Name.Name != "stmtNode" || fn.Recv == nil || len(fn.Recv.List) != 1 {
			continue
		}
		if star, ok := fn.Recv.List[0].Type.(*goast.StarExpr); ok {
			if ident, ok := star.X.(*goast.Ident); ok {
				names = append(names, ident.Name)
			}
		}
	}
	require.NotEmpty(t, names)
	return names
}

// typeSwitchCases returns the ast types named by the case clauses in function
// fn of the package file path.
func typeSwitchCases(t *testing.T, path, fn string) map[string]bool {
	t.Helper()
	file, err := goparser.ParseFile(token.NewFileSet(), path, nil, 0)
	require.NoError(t, err)
	named := map[string]bool{}
	for _, decl := range file.Decls {
		f, ok := decl.(*goast.FuncDecl)
		if !ok || f.Name.Name != fn {
			continue
		}
		goast.Inspect(f.Body, func(n goast.Node) bool {
			clause, ok := n.(*goast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range clause.List {
				if star, ok := expr.(*goast.StarExpr); ok {
					if sel, ok := star.X.(*goast.SelectorExpr); ok {
						named[sel.Sel.Name] = true
					}
				}
			}
			return true
		})
	}
	require.NotEmpty(t, named, "no case clauses in %s", fn)
	return named
}

// emptyDatabaseCatalog is a catalog holding one database with no tables.
func emptyDatabaseCatalog(name string) analysis.Catalog {
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{name}, nil },
		GetDatabase: func(_ context.Context, database string) (*analysis.Database, error) {
			if database != name {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: &metadata.DatabaseSchemaMetadata{
				Name:    name,
				Schemas: []*metadata.SchemaMetadata{{}},
			}}, nil
		},
	}
}
