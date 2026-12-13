package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// Unit tests for the pipe syntax's analysis: the classification and statement
// type a pipe statement carries, and the query span it yields. A read-only
// pipeline is a Select; a pipeline that writes is DML or DDL; a suffix-only
// statement's output columns cannot be resolved (the input table is implicit),
// so its span fails closed while still recording the tables its operators name.

func TestClassifyPipe(t *testing.T) {
	tests := []struct {
		sql  string
		want analysis.QueryType
	}{
		{"SELECT 1 |> WHERE true", analysis.Select},
		{"SELECT x FROM t |> AGGREGATE COUNT(*) GROUP BY x", analysis.Select},
		// A CALL argument that names a table is an access, so a system table
		// beside it does not make the query a system-only read.
		{"SELECT * FROM INFORMATION_SCHEMA.TABLES |> CALL f(TABLE secret)", analysis.Select},
		{"SELECT * FROM INFORMATION_SCHEMA.TABLES |> UNION ALL TABLE f(TABLE secret)", analysis.Select},
		{"|> AGGREGATE", analysis.Select},
		{"|> WHERE x > 1 |> DISTINCT", analysis.Select},
		// DESCRIBE takes no pipe suffix, so the text does not parse.
		{"DESCRIBE t |> AGGREGATE COUNT(*)", analysis.QueryTypeUnknown},
		// A piped statement merges its head's classification with the suffix's:
		// a suffix may read user tables after SHOW, and a piped CALL still runs
		// code.
		{"SHOW TABLES |> WHERE true", analysis.Select},
		{"CALL p() |> WHERE true", analysis.DML},
		{"|> INSERT t", analysis.DML},
		{"SELECT 1 |> INSERT t", analysis.DML},
		{"|> CREATE TABLE t (x INT64)", analysis.DDL},
		{"SELECT 1 |> IF true THEN (|> INSERT t) ELSE (|> DISTINCT)", analysis.DML},
		{"|> TEE (|> INSERT t), (|> DISTINCT)", analysis.DML},
		// A path that changes schema makes the statement DDL even when another
		// path writes rows.
		{"|> IF true THEN (|> INSERT t) ELSE (|> CREATE TABLE u (x INT64))", analysis.DDL},
		{"|> FORK (|> CREATE TABLE u (x INT64)), (|> INSERT t)", analysis.DDL},
		// EXPORT DATA writes outside the database.
		{"|> EXPORT DATA OPTIONS(uri = 'x')", analysis.DML},
		{"SELECT 1 |> EXPORT DATA OPTIONS(uri = 'x')", analysis.DML},
	}
	for _, tc := range tests {
		if got := classifySQL(tc.sql); got != tc.want {
			t.Errorf("ClassifySQL(%q) = %v, want %v", tc.sql, got, tc.want)
		}
	}
}

func TestStatementTypeOfPipe(t *testing.T) {
	tests := []struct {
		sql  string
		want analysis.StatementType
	}{
		{"SELECT 1 |> WHERE true", analysis.StatementTypeUnspecified},
		{"|> AGGREGATE", analysis.StatementTypeUnspecified},
		{"|> INSERT t", analysis.Insert},
		{"SELECT 1 |> INSERT t", analysis.Insert},
		{"|> CREATE TABLE t (x INT64)", analysis.CreateTable},
		{"|> IF true THEN (|> INSERT t) ELSE (|> DISTINCT)", analysis.Insert},
		{"|> IF true THEN (|> INSERT t) ELSE (|> CREATE TABLE u (x INT64))", analysis.StatementTypeUnspecified},
		{"|> IF true THEN (|> INSERT t) ELSEIF false THEN (|> CREATE TABLE u (x INT64)) ELSE (|> INSERT v)", analysis.StatementTypeUnspecified},
	}
	for _, tc := range tests {
		file, err := parseFile(tc.sql)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.sql, err)
		}
		if got := statementTypeOf(file.Stmts[0]); got != tc.want {
			t.Errorf("StatementTypeOf(%q) = %v, want %v", tc.sql, got, tc.want)
		}
	}
}

func TestSyntacticQuerySpanPipe(t *testing.T) {
	t.Run("a row-only suffix keeps the projection", func(t *testing.T) {
		span, err := syntacticQuerySpan("SELECT x FROM t |> WHERE x > 1 |> ORDER BY x |> LIMIT 5")
		if err != nil {
			t.Fatalf("syntacticQuerySpan: %v", err)
		}
		if got := resultNames(span); len(got) != 1 || got[0] != "x" {
			t.Errorf("results = %v, want [x]", got)
		}
		if got := tableNames(span); len(got) != 1 || got[0] != "t" {
			t.Errorf("tables = %v, want [t]", got)
		}
	})

	t.Run("a sample's embedded query is walked", func(t *testing.T) {
		sql := "SELECT * FROM INFORMATION_SCHEMA.TABLES |> TABLESAMPLE SYSTEM (10 PERCENT PARTITION BY (SELECT x FROM secret))"
		span, err := syntacticQuerySpan(sql)
		if err != nil {
			t.Fatalf("syntacticQuerySpan: %v", err)
		}
		found := false
		for _, name := range tableNames(span) {
			if name == "secret" {
				found = true
			}
		}
		if !found {
			t.Errorf("tables = %v, want secret", tableNames(span))
		}
	})

	t.Run("a projection-changing suffix over concrete columns resolves", func(t *testing.T) {
		for sql, want := range map[string][]string{
			"SELECT secret FROM t |> EXTEND secret AS copy": {"secret", "copy"},
			"SELECT x FROM t |> SELECT x AS y":              {"y"},
			"SELECT x, y FROM t |> DROP x":                  {"y"},
			"SELECT x FROM t |> AGGREGATE COUNT(*)":         {""},
		} {
			span, err := syntacticQuerySpan(sql)
			if err != nil {
				t.Errorf("syntacticQuerySpan(%q): %v", sql, err)
				continue
			}
			if got := resultNames(span); !eqStrings(got, want) {
				t.Errorf("syntacticQuerySpan(%q) results = %q, want %q", sql, got, want)
			}
		}
	})

	t.Run("a projection-changing suffix it cannot place fails closed", func(t *testing.T) {
		for _, sql := range []string{
			// A base table's columns are unknown without metadata.
			"FROM t |> DROP x",
			"FROM t |> RENAME x AS y",
			"SELECT x FROM t |> JOIN u ON true",
			"SELECT * EXCEPT (x) FROM t |> SELECT y",
			// Operators whose output omni does not derive.
			"SELECT x FROM t |> CALL f()",
			"SELECT x FROM t |> NATURAL JOIN (SELECT 1 AS x)",
			"SELECT x, y FROM t |> SET x = 1, x = 2 |> SELECT x |> RENAME z AS w",
			// Name matching that keeps only the shared columns.
			"SELECT x, y FROM t |> INNER UNION ALL BY NAME (SELECT x FROM u)",
			"SELECT x, y FROM t |> UNION ALL CORRESPONDING (SELECT x FROM u)",
			// A PIVOT of an UNNEST is not derived.
			"FROM UNNEST([1]) AS c PIVOT(MAX(c) FOR c IN (1)) |> SELECT *",
			// A star expands a struct element's fields.
			"SELECT secret FROM t |> CROSS JOIN UNNEST([STRUCT(0 AS x, secret AS y)]) AS e |> SELECT *",
			"SELECT secret FROM t |> CROSS JOIN UNNEST([STRUCT(0 AS x, secret AS y)]) AS e |> AS z |> SELECT z.*",
			// A struct element's field read by its name alone.
			"SELECT secret FROM t |> CROSS JOIN UNNEST([STRUCT(0 AS x, secret AS y)]) AS e |> SELECT y",
			"SELECT secret FROM t |> CROSS JOIN UNNEST([STRUCT(0 AS x, secret AS y)]) AS e |> EXTEND y.z AS q",
			// A value table is one struct column.
			"SELECT AS STRUCT public, secret FROM t |> UNION ALL (SELECT AS STRUCT public, secret FROM u)",
			"(SELECT AS VALUE STRUCT(public, secret) FROM t) |> SELECT *",
			"SELECT x FROM t |> JOIN (SELECT AS STRUCT public, secret FROM u) AS s ON true",
			"SELECT x FROM t |> UNION ALL (SELECT AS STRUCT secret FROM u)",
			// An EXISTS subquery's lineage is not resolved.
			"SELECT 0 AS p |> EXTEND EXISTS(SELECT secret FROM t) AS s",
			// BigQuery takes ROLLUP, CUBE and GROUPING SETS only alone.
			"SELECT x, y, secret FROM t |> AGGREGATE COUNT(*) GROUP BY ROLLUP(x, y), ROLLUP(x, secret)",
			"SELECT x, secret FROM t |> AGGREGATE COUNT(*) GROUP BY x, CUBE(x, secret)",
			// A star over a table function adds no columns.
			"SELECT * FROM tvf()",
			"SELECT x, * FROM t, tvf()",
			"FROM (SELECT * FROM tvf()) AS a |> SELECT TO_JSON_STRING(a) AS j",
		} {
			if _, err := syntacticQuerySpan(sql); err == nil {
				t.Errorf("syntacticQuerySpan(%q) returned a span; want fail closed", sql)
			}
		}
	})

	t.Run("a suffix-only statement fails closed", func(t *testing.T) {
		if _, err := syntacticQuerySpan("|> JOIN u ON true"); err == nil {
			t.Fatalf("syntacticQuerySpan accepted a suffix-only statement; want fail closed")
		}
	})

	t.Run("a statement followed by a suffix fails closed", func(t *testing.T) {
		if _, err := syntacticQuerySpan("DESCRIBE t |> AGGREGATE"); err == nil {
			t.Fatalf("syntacticQuerySpan accepted a piped DESCRIBE; want fail closed")
		}
	})

	t.Run("a pipe INSERT is DML", func(t *testing.T) {
		if got := classifySQL("|> INSERT t (x)"); got != analysis.DML {
			t.Errorf("ClassifySQL = %v, want DML", got)
		}
	})

	t.Run("a piped CALL keeps the head's DML classification", func(t *testing.T) {
		if got := classifySQL("CALL p() |> WHERE true"); got != analysis.DML {
			t.Errorf("ClassifySQL = %v, want DML", got)
		}
		file, err := parseFile("CALL p() |> WHERE true")
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		if got := statementTypeOf(file.Stmts[0]); got != analysis.Execute {
			t.Errorf("StatementTypeOf = %v, want Execute", got)
		}
	})
}

// BigQuery's dry run states no column lineage, so span.tsv holds only the
// arity of a pipe's results. These pin the lineage each operator gives, as
// BigQuery evaluates it on inline tables: a range variable reads the original
// row after SET, DROP and RENAME, and SET's values read the input.
func TestResolveQuerySpanPipeLineage(t *testing.T) {
	schemas := pinTables(
		&metadata.TableMetadata{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "x"}, {Name: "y"}, {Name: "secret"}}},
		&metadata.TableMetadata{Name: "u", Columns: []*metadata.ColumnMetadata{{Name: "x"}, {Name: "z"}}},
	)
	tests := []struct {
		sql  string
		want [][]string // each result's name, then its sources
	}{
		{"FROM t |> SET x = secret, secret = x", [][]string{{"x", "t.secret"}, {"y", "t.y"}, {"secret", "t.x"}}},
		{"FROM t AS a |> SET x = secret |> SELECT a.x, x", [][]string{{"x", "t.x"}, {"x_1", "t.secret"}}},
		{"FROM t AS a |> DROP secret |> SELECT a.secret, *", [][]string{{"secret", "t.secret"}, {"x", "t.x"}, {"y", "t.y"}}},
		{"FROM t AS a |> RENAME x AS w |> SELECT a.x, w", [][]string{{"x", "t.x"}, {"w", "t.x"}}},
		{"FROM t |> SET x = secret |> AS a |> SELECT a.x", [][]string{{"x", "t.secret"}}},
		{"FROM t |> EXTEND secret AS s |> DROP secret |> RENAME s AS secret", [][]string{{"x", "t.x"}, {"y", "t.y"}, {"secret", "t.secret"}}},
		{"FROM t |> JOIN u USING (x)", [][]string{{"x", "t.x", "u.x"}, {"y", "t.y"}, {"secret", "t.secret"}, {"z", "u.z"}}},
		{"FROM t |> JOIN u ON t.x = u.x |> SELECT u.x, t.x", [][]string{{"x", "u.x"}, {"x_1", "t.x"}}},
		{"FROM t |> AGGREGATE MAX(secret) AS m GROUP BY y", [][]string{{"y", "t.y"}, {"m", "t.secret"}}},
		{"FROM t |> AGGREGATE COUNT(*) GROUP BY ROLLUP(y, x)", [][]string{{"y", "t.y"}, {"x", "t.x"}, {"f0_"}}},
		{"FROM t |> SELECT x |> UNION ALL (SELECT z FROM u)", [][]string{{"x", "t.x", "u.z"}}},
		{"FROM t |> SELECT x, y |> UNION ALL BY NAME (SELECT z AS y, x FROM u)", [][]string{{"x", "t.x", "u.x"}, {"y", "t.y", "u.z"}}},
		{"FROM t |> SELECT * REPLACE (secret AS x) |> SELECT x", [][]string{{"x", "t.secret"}}},
		// A FROM-first query's range variables survive parentheses and an
		// unaliased FROM subquery.
		{"(FROM t AS a) |> SELECT a.secret", [][]string{{"secret", "t.secret"}}},
		{"(FROM t AS a |> AS b) |> SELECT b.secret", [][]string{{"secret", "t.secret"}}},
		{"SELECT a.secret FROM (FROM t AS a)", [][]string{{"secret", "t.secret"}}},
		{"FROM (FROM t AS a |> SET secret = x) |> SELECT a.secret, secret", [][]string{{"secret", "t.secret"}, {"secret_1", "t.x"}}},
	}
	for _, tc := range tests {
		span := resolvePin(t, bigqueryResolveOptions(), tc.sql, "ds1", schemas)
		var got [][]string
		for _, r := range span.Results {
			got = append(got, append([]string{r.Name}, sourcesOf(r)...))
		}
		require.Equal(t, tc.want, got, "statement: %s", tc.sql)
	}
}

// A range variable used as a value is its relation's whole row, and BigQuery
// resolves a name to a range variable before a column of the same scope:
// `SELECT word FROM shakespeare AS word` and `FROM t AS a |> EXTEND 1 AS a
// |> SELECT a` each return a struct. An inner scope's column still wins over
// an outer range variable.
func TestResolveQuerySpanRangeVariableLineage(t *testing.T) {
	schemas := pinTables(
		&metadata.TableMetadata{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "x"}, {Name: "y"}, {Name: "secret"}}},
		&metadata.TableMetadata{Name: "u", Columns: []*metadata.ColumnMetadata{{Name: "x"}, {Name: "a"}}},
	)
	all := []string{"t.secret", "t.x", "t.y"}
	tests := []struct {
		sql  string
		want [][]string // each result's name, then its sources
	}{
		{"SELECT a FROM t AS a", [][]string{append([]string{"a"}, all...)}},
		{"SELECT t FROM t", [][]string{append([]string{"t"}, all...)}},
		{"SELECT a FROM u AS a", [][]string{{"a", "u.a", "u.x"}}},
		{"SELECT a FROM t AS a JOIN u AS b USING (x)", [][]string{append([]string{"a"}, all...)}},
		{"SELECT TO_JSON_STRING(a) AS j FROM t AS a", [][]string{append([]string{"j"}, all...)}},
		{"SELECT a FROM (SELECT * EXCEPT (secret) FROM t) AS a", [][]string{{"a", "t.x", "t.y"}}},
		{"SELECT s FROM (SELECT a AS s FROM t AS a)", [][]string{append([]string{"s"}, all...)}},
		{"WITH c AS (SELECT secret FROM t) SELECT c FROM c", [][]string{{"c", "t.secret"}}},
		{"SELECT e FROM t, UNNEST([1]) AS e", [][]string{{"e"}}},
		{"FROM t AS a |> SELECT a", [][]string{append([]string{"a"}, all...)}},
		{"FROM t AS a |> EXTEND 1 AS a |> SELECT a", [][]string{append([]string{"a"}, all...)}},
		{"FROM t AS a |> SET x = y |> SELECT a", [][]string{append([]string{"a"}, all...)}},
		{"FROM t |> SELECT x AS a |> SELECT a", [][]string{{"a", "t.x"}}},
		{"FROM t |> AS a |> SELECT a", [][]string{append([]string{"a"}, all...)}},
		{"FROM t |> AS a |> SELECT TO_JSON_STRING(a) AS j", [][]string{append([]string{"j"}, all...)}},
		// A system table's columns add no lineage: system tables are not masked.
		{"SELECT TO_JSON_STRING(a) AS j FROM ds1.INFORMATION_SCHEMA.TABLES AS a", [][]string{{"j"}}},
		{"SELECT TO_JSON_STRING(a) AS j FROM (SELECT * EXCEPT (table_catalog) FROM ds1.INFORMATION_SCHEMA.TABLES) AS a", [][]string{{"j"}}},
		{"FROM (SELECT x, secret FROM t) AS a |> EXTEND TO_JSON_STRING(a) AS j", [][]string{{"x", "t.x"}, {"secret", "t.secret"}, {"j", "t.secret", "t.x"}}},
		// A scalar or ARRAY subquery's value reads its output's sources.
		{"FROM (SELECT (SELECT secret FROM t LIMIT 1) AS s) AS a |> SELECT TO_JSON_STRING(a) AS j", [][]string{{"j", "t.secret"}}},
		{"SELECT a FROM (SELECT s FROM (SELECT ARRAY(SELECT secret FROM t) AS s)) AS a", [][]string{{"a", "t.secret"}}},
		{"WITH c AS (SELECT (SELECT MAX(secret) FROM t) AS s) SELECT c FROM c", [][]string{{"c", "t.secret"}}},
		{"FROM (SELECT WITH(x AS 1, (SELECT secret FROM t LIMIT 1)) AS s) AS a |> SELECT TO_JSON_STRING(a) AS j", [][]string{{"j", "t.secret"}}},
		{"SELECT a FROM (SELECT ARRAY_TRANSFORM([1], e -> (SELECT MAX(secret) FROM t)) AS s) AS a", [][]string{{"a", "t.secret"}}},
		{"SELECT (SELECT AS STRUCT * FROM t) AS s", [][]string{append([]string{"s"}, all...)}},
		{"SELECT 0 AS p |> EXTEND (SELECT secret FROM t LIMIT 1) AS s", [][]string{{"p"}, {"s", "t.secret"}}},
		{"SELECT 0 AS p |> SELECT ARRAY(SELECT secret FROM t) AS s", [][]string{{"s", "t.secret"}}},
		{"SELECT x FROM t |> SET x = (SELECT MAX(secret) FROM t)", [][]string{{"x", "t.secret"}}},
		// A correlated reference reads the enclosing query's column.
		{"FROM t |> SELECT secret AS renamed |> EXTEND (SELECT renamed) AS leaked |> SELECT leaked", [][]string{{"leaked", "t.secret"}}},
		{"SELECT (SELECT renamed FROM u) AS v FROM (SELECT secret AS renamed FROM t)", [][]string{{"v", "t.secret"}}},
		{"FROM (SELECT secret FROM t) AS a |> EXTEND (SELECT a) AS leaked |> SELECT leaked", [][]string{{"leaked", "t.secret"}}},
		{"FROM ds1.t |> EXTEND (SELECT ds1.t.secret) AS leaked |> SELECT leaked", [][]string{{"leaked", "t.secret"}}},
		// A PIVOT aggregate's fully qualified column is not a grouping column.
		{"FROM ds1.t |> PIVOT (MAX(ds1.t.secret) FOR y IN ('v'))", [][]string{{"x", "t.x"}, {"v", "t.secret"}}},
		{"FROM (SELECT 1 AS secret) AS a |> EXTEND (SELECT a.secret FROM (SELECT STRUCT(secret AS secret) AS a FROM t)) AS leaked |> SELECT leaked", [][]string{{"leaked", "t.secret"}}},
		{"SELECT (SELECT secret FROM u) AS v FROM t", [][]string{{"v", "t.secret"}}},
		{"SELECT (SELECT STRING_AGG(e) FROM UNNEST([p.secret]) AS e) AS v FROM t AS p", [][]string{{"v", "t.secret"}}},
	}
	for _, tc := range tests {
		span := resolvePin(t, bigqueryResolveOptions(), tc.sql, "ds1", schemas)
		var got [][]string
		for _, r := range span.Results {
			got = append(got, append([]string{r.Name}, sourcesOf(r)...))
		}
		require.Equal(t, tc.want, got, "statement: %s", tc.sql)
	}

	// Columns omni cannot list fail closed rather than give the row no
	// lineage: a table without metadata, a FROM source with no known
	// projection, and a set operation the consumer merges.
	for _, sql := range []string{
		"SELECT a FROM missing AS a",
		"SELECT f FROM tvf() AS f",
		"SELECT a FROM (SELECT x, y FROM t UNION ALL SELECT * FROM u) AS a",
		// An EXISTS subquery's output has no lineage, so a row that may hold
		// it does not resolve.
		"FROM (SELECT EXISTS(SELECT secret FROM t) AS s) AS a |> SELECT TO_JSON_STRING(a) AS j",
	} {
		opts := bigqueryResolveOptions()
		opts.DefaultDatabase = "ds1"
		opts.GetDatabaseMetadata = corpusGetter(&metadata.DatabaseSchemaMetadata{Name: "ds1", Schemas: schemas})
		if _, err := newQuerySpanResolver(opts).getQuerySpan(sql); err == nil {
			t.Errorf("getQuerySpan(%q) succeeded; want fail closed", sql)
		}
	}
	if _, err := syntacticQuerySpan("SELECT a FROM t AS a"); err == nil {
		t.Errorf("syntacticQuerySpan resolved a base table's range variable without metadata; want fail closed")
	}
}
