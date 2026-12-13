package analysis

import (
	"context"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/bigquery/ast"
	"github.com/bytebase/omni/enginetest/compat"
)

func TestClassifySQL(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want analysis.QueryType
	}{
		// --- SELECT family ---
		{"plain select", "SELECT 1", analysis.Select},
		{"select from", "SELECT a, b FROM t", analysis.Select},
		{"select star", "SELECT * FROM t", analysis.Select},
		{"with cte", "WITH c AS (SELECT 1 AS n) SELECT n FROM c", analysis.Select},
		{"set op union", "SELECT a FROM t UNION ALL SELECT a FROM u", analysis.Select},
		{"parenthesized query", "(SELECT 1) UNION ALL (SELECT 2)", analysis.Select},
		// The `TABLE t` query primary (query_primary: table_clause_reserved) is a
		// read of that table, exactly like `SELECT * FROM t`.
		{"table clause", "TABLE t", analysis.Select},
		{"table clause tvf", "TABLE ds.f(a)", analysis.Select},

		// --- DML ---
		{"insert", "INSERT INTO t (a) VALUES (1)", analysis.DML},
		{"insert select", "INSERT INTO t SELECT a FROM u", analysis.DML},
		{"insert or update (spanner upsert)", "INSERT OR UPDATE INTO t (a) VALUES (1)", analysis.DML},
		{"update", "UPDATE t SET a = 1 WHERE b = 2", analysis.DML},
		{"delete", "DELETE FROM t WHERE a = 1", analysis.DML},
		{"merge", "MERGE INTO t USING s ON t.id = s.id WHEN MATCHED THEN DELETE", analysis.DML},
		{"truncate", "TRUNCATE TABLE t", analysis.DML},

		// --- DDL ---
		{"create view", "CREATE VIEW v AS SELECT 1", analysis.DDL},
		{"create index", "CREATE INDEX idx ON t (a)", analysis.DDL},
		{"create schema", "CREATE SCHEMA s", analysis.DDL},
		{"create database", "CREATE DATABASE d", analysis.DDL},
		{"alter table", "ALTER TABLE t ADD COLUMN b INT64", analysis.DDL},
		{"drop table", "DROP TABLE t", analysis.DDL},
		{"drop view", "DROP VIEW v", analysis.DDL},
		{"grant", "GRANT SELECT ON t TO 'user@example.com'", analysis.DDL},
		{"revoke", "REVOKE SELECT ON t FROM 'user@example.com'", analysis.DDL},

		// --- DDL — BigQuery-only objects (parser-ddl-bigquery node) ---
		{"create function", "CREATE FUNCTION ds.f(x INT64) RETURNS INT64 AS (x + 1)", analysis.DDL},
		{"create table function", "CREATE TABLE FUNCTION ds.f(y INT64) AS SELECT 1 AS n", analysis.DDL},
		{"create procedure", "CREATE PROCEDURE ds.p() BEGIN SELECT 1; END", analysis.DDL},
		{"create materialized view", "CREATE MATERIALIZED VIEW ds.mv AS SELECT 1 AS n", analysis.DDL},
		{"create search index", "CREATE SEARCH INDEX i ON ds.t(ALL COLUMNS)", analysis.DDL},
		{"create vector index", "CREATE VECTOR INDEX i ON ds.t(c) OPTIONS(distance_type='COSINE')", analysis.DDL},
		{"create snapshot table", "CREATE SNAPSHOT TABLE ds.s CLONE ds.t", analysis.DDL},
		{"create row access policy", "CREATE ROW ACCESS POLICY p ON ds.t FILTER USING (TRUE)", analysis.DDL},
		{"create capacity (generic entity)", "CREATE CAPACITY `p.r.c` OPTIONS(slot_count=100)", analysis.DDL},
		{"alter materialized view", "ALTER MATERIALIZED VIEW ds.mv SET OPTIONS(x=1)", analysis.DDL},
		{"alter vector index rebuild", "ALTER VECTOR INDEX i ON ds.t REBUILD", analysis.DDL},
		{"drop function", "DROP FUNCTION ds.f", analysis.DDL},
		{"drop materialized view", "DROP MATERIALIZED VIEW ds.mv", analysis.DDL},
		{"drop snapshot table", "DROP SNAPSHOT TABLE ds.s", analysis.DDL},
		{"drop search index", "DROP SEARCH INDEX i ON ds.t", analysis.DDL},
		{"drop row access policy", "DROP ROW ACCESS POLICY p ON ds.t", analysis.DDL},
		{"drop all row access policies", "DROP ALL ROW ACCESS POLICIES ON ds.t", analysis.DDL},
		{"drop capacity (generic entity)", "DROP CAPACITY `p.r.c`", analysis.DDL},

		// --- DDL — Spanner-only objects (parser-ddl-spanner node). These now PARSE
		// (previously over-rejected), so classification must report DDL, not Unknown. ---
		{"create change stream", "CREATE CHANGE STREAM s FOR ALL", analysis.DDL},
		{"alter change stream", "ALTER CHANGE STREAM s SET FOR ALL", analysis.DDL},
		{"drop change stream", "DROP CHANGE STREAM s", analysis.DDL},
		{"create sequence", "CREATE SEQUENCE q", analysis.DDL},
		{"alter sequence", "ALTER SEQUENCE q SET OPTIONS (start_with_counter=1)", analysis.DDL},
		{"drop sequence", "DROP SEQUENCE q", analysis.DDL},
		{"create role", "CREATE ROLE analyst", analysis.DDL},
		{"drop role", "DROP ROLE analyst", analysis.DDL},
		{"alter locality group", "ALTER LOCALITY GROUP g SET OPTIONS (storage='hdd')", analysis.DDL},
		{"drop locality group", "DROP LOCALITY GROUP g", analysis.DDL},
		{"create proto bundle", "CREATE PROTO BUNDLE (`a.b.C`)", analysis.DDL},
		{"alter proto bundle", "ALTER PROTO BUNDLE INSERT (`a.b.C`)", analysis.DDL},
		{"grant to role", "GRANT SELECT ON TABLE t TO ROLE r", analysis.DDL},
		{"undrop schema", "UNDROP SCHEMA s", analysis.DDL},
		{"grant role to role", "GRANT ROLE a TO ROLE b", analysis.DDL},
		{"revoke role from role", "REVOKE ROLE a FROM ROLE b", analysis.DDL},

		// --- DDL — CREATE PROPERTY GRAPH (parser-gql node). Every CREATE form is
		// DDL; the legacy queryTypeListener lists create_property_graph_statement
		// directly among the DDL alternatives. ---
		{"create property graph", "CREATE PROPERTY GRAPH g NODE TABLES (Person)", analysis.DDL},
		{"create or replace property graph", "CREATE OR REPLACE PROPERTY GRAPH g NODE TABLES (Person) EDGE TABLES (Knows SOURCE KEY (a) REFERENCES Person DESTINATION KEY (b) REFERENCES Person)", analysis.DDL},

		// --- Statements beyond query / DML / DDL ---
		{"show", "SHOW TABLES", analysis.SelectInfoSchema},
		{"describe", "DESCRIBE t", analysis.SelectInfoSchema},
		{"assert", "ASSERT (SELECT COUNT(*) FROM t) > 0 AS 'non-empty'", analysis.Select},
		{"set transaction", "SET TRANSACTION READ ONLY", analysis.Select},
		{"begin transaction", "BEGIN TRANSACTION", analysis.DML},
		{"commit", "COMMIT", analysis.DML},
		{"rollback", "ROLLBACK", analysis.DML},
		{"start batch", "START BATCH DDL", analysis.DML},
		{"run batch", "RUN BATCH", analysis.DML},
		{"abort batch", "ABORT BATCH", analysis.DML},
		{"call", "CALL p(1)", analysis.DML},
		{"execute immediate", "EXECUTE IMMEDIATE 'DELETE FROM t WHERE true'", analysis.DML},
		{"export data", "EXPORT DATA OPTIONS(uri='gs://b/*.csv', format='CSV') AS SELECT * FROM t", analysis.DML},
		{"export model", "EXPORT MODEL m OPTIONS(uri='gs://b/m')", analysis.DML},
		{"export table metadata", "EXPORT TABLE METADATA FROM t", analysis.DML},
		{"load data", "LOAD DATA INTO t FROM FILES(format='CSV', uris=['gs://b/f.csv'])", analysis.DML},
		{"clone data", "CLONE DATA INTO t FROM u", analysis.DML},
		{"analyze", "ANALYZE", analysis.DDL},
		{"rename table", "RENAME TABLE a TO b", analysis.DDL},
		{"import module", "IMPORT MODULE a.b", analysis.DDL},
		{"module", "MODULE a.b", analysis.DDL},
		{"set variable", "SET x = (SELECT MAX(a) FROM t)", analysis.Select},
		{"declare", "DECLARE x INT64 DEFAULT (SELECT MAX(a) FROM t)", analysis.Select},

		// --- Procedural scripts: DDL when a body statement is DDL, else DML ---
		{"begin end block of reads", "BEGIN SELECT 1; END", analysis.DML},
		{"begin end block with ddl", "BEGIN CREATE TEMP TABLE x AS SELECT 1; INSERT INTO x VALUES (2); END", analysis.DDL},
		{"block exception handler with ddl", "BEGIN SELECT 1; EXCEPTION WHEN ERROR THEN DROP TABLE t; END", analysis.DDL},
		{"if", "IF (SELECT COUNT(*) FROM t) > 0 THEN SELECT 1; ELSEIF TRUE THEN SELECT 2; ELSE SELECT 3; END IF", analysis.DML},
		{"if with ddl in elseif", "IF FALSE THEN SELECT 1; ELSEIF TRUE THEN DROP TABLE t; END IF", analysis.DDL},
		{"case", "CASE WHEN TRUE THEN SELECT 1; ELSE DROP TABLE t; END CASE", analysis.DDL},
		{"while", "WHILE FALSE DO SELECT 1; END WHILE", analysis.DML},
		{"loop", "LOOP BREAK; END LOOP", analysis.DML},
		{"repeat", "REPEAT SELECT 1; UNTIL TRUE END REPEAT", analysis.DML},
		{"for in", "FOR r IN (SELECT a FROM t) DO SELECT r.a; END FOR", analysis.DML},
		{"labeled block", "lbl: BEGIN CREATE TABLE u (a INT64); END lbl", analysis.DDL},
		{"break", "BREAK", analysis.DML},
		{"leave", "LEAVE", analysis.DML},
		{"continue", "CONTINUE", analysis.DML},
		{"iterate", "ITERATE", analysis.DML},
		{"return", "RETURN", analysis.DML},
		{"raise", "RAISE USING MESSAGE = 'x'", analysis.DML},

		// --- Unknown / empty ---
		{"empty", "", analysis.QueryTypeUnknown},
		{"whitespace only", "   \n  ", analysis.QueryTypeUnknown},
		{"comment only", "-- just a comment\n", analysis.QueryTypeUnknown},
		{"garbage", "this is not sql", analysis.QueryTypeUnknown},

		// --- GQL graph query: a read of the graph's tables. ---
		{"gql graph query", "GRAPH g MATCH (n) RETURN n", analysis.Select},
		{"gql graph query with ops", "GRAPH g MATCH (a)-[e]->(b) WHERE a.id = 1 RETURN a, b", analysis.Select},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifySQL(tc.sql)
			if got != tc.want {
				t.Errorf("ClassifySQL(%q) = %v, want %v", tc.sql, got, tc.want)
			}
		})
	}
}

// TestClassify_InfoSchema covers the SelectInfoSchema promotion, which is
// dialect-specific: BigQuery promotes only on INFORMATION_SCHEMA; Spanner
// promotes on INFORMATION_SCHEMA or SPANNER_SYS. The promotion fires only for
// SELECT-family statements that read EXCLUSIVELY system tables.
func TestClassify_InfoSchema(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want analysis.QueryType
	}{
		{
			name: "information_schema both",
			sql:  "SELECT * FROM INFORMATION_SCHEMA.TABLES",
			want: analysis.SelectInfoSchema,
		},
		{
			name: "dataset qualified information_schema",
			sql:  "SELECT * FROM mydataset.INFORMATION_SCHEMA.COLUMNS",
			want: analysis.SelectInfoSchema,
		},
		{
			name: "spanner_sys only spanner",
			sql:  "SELECT * FROM SPANNER_SYS.QUERY_STATS_TOP_MINUTE",
			want: analysis.Select, // BigQuery has no SPANNER_SYS notion
		},
		{
			name: "user table stays select",
			sql:  "SELECT * FROM mydataset.users",
			want: analysis.Select,
		},
		{
			name: "non-select referencing info schema is not promoted",
			sql:  "CREATE VIEW v AS SELECT * FROM INFORMATION_SCHEMA.TABLES",
			want: analysis.DDL,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifySQL(tc.sql); got != tc.want {
				t.Errorf("ClassifySQL(%q) = %v, want %v", tc.sql, got, tc.want)
			}
		})
	}
}

// TestClassifyRecordsTheSpanTables: Classify's pass skips lineage and
// projections (spanWalker.tablesOnly), so it must still record exactly the
// tables, in order and with their locations, that the full span pass records.
// The statements reach tables from every place the skipped code sits next to:
// select items, star modifiers, joins of every kind, UNNEST and correlated
// paths, set operations, recursive CTEs, and DML.
func TestClassifyRecordsTheSpanTables(t *testing.T) {
	for _, sql := range []string{
		"SELECT (SELECT a FROM s), * REPLACE ((SELECT b FROM r) AS b) FROM t",
		"SELECT * EXCEPT (a) FROM INFORMATION_SCHEMA.TABLES WHERE a IN (SELECT a FROM u)",
		"SELECT * FROM t JOIN u USING (a) JOIN (SELECT a FROM v UNION ALL SELECT * FROM w) s USING (a)",
		"SELECT * FROM t NATURAL JOIN u, tvf((SELECT 1 FROM v)) JOIN w ON w.a = (SELECT 1 FROM x)",
		"SELECT * FROM t AS a0, a0.arr AS a1, a1.child, UNNEST(a1.list) AS e, e.f, ds.t2",
		"SELECT * FROM (t, u) JOIN (v JOIN (w JOIN x USING (k)) USING (k)) USING (k)",
		"SELECT f(a).b, (SELECT 1 FROM s).c, a[OFFSET(0)].d FROM t",
		"WITH RECURSIVE r AS (SELECT a FROM t UNION ALL SELECT a FROM r JOIN u USING (a)) SELECT * FROM r, SPANNER_SYS.X",
		"WITH c AS (SELECT * FROM t) SELECT * FROM c JOIN c AS d USING (a) UNION ALL BY NAME SELECT * FROM u",
		"SELECT a FROM t UNION ALL (SELECT a FROM u EXCEPT DISTINCT SELECT a FROM v) UNION ALL SELECT * FROM w",
		"INSERT INTO t SELECT * FROM u JOIN v USING (a)",
		"UPDATE t SET a = (SELECT 1 FROM s) FROM u, u.arr AS x WHERE x.b = 1",
		"SELECT x FROM t |> JOIN u ON true |> WHERE x IN (SELECT x FROM v)",
		"|> UNION ALL TABLE u, (SELECT 1 FROM v)",
		"|> WITH c AS (SELECT 1 FROM v) |> JOIN u",
		"SELECT 1 |> INSERT t (x)",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> CALL f(TABLE secret)",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> CALL f(arg => TABLE secret)",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> JOIN INFORMATION_SCHEMA.COLUMNS TABLESAMPLE SYSTEM (10 PERCENT PARTITION BY (SELECT x FROM secret)) ON true",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> JOIN f(TABLE secret) ON true",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> JOIN UNNEST([1]) TABLESAMPLE SYSTEM (10 PERCENT PARTITION BY (SELECT x FROM secret)) ON true",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> CALL f(TABLE g((SELECT x FROM secret)))",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> SELECT t.* REPLACE ((SELECT x FROM secret) AS c)",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> WINDOW t.* REPLACE ((SELECT x FROM secret) AS c)",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> AGGREGATE COUNT(*) GROUP BY ROLLUP((SELECT x FROM secret))",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> UNION ALL TABLE f(TABLE secret)",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> PIVOT(SUM((SELECT x FROM secret)) FOR c IN (1))",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES |> SELECT SUM(x) OVER w WINDOW w AS (PARTITION BY (SELECT y FROM secret))",
	} {
		file, err := parseFile(sql)
		if err != nil {
			t.Fatalf("parse %q: %v", sql, err)
		}
		full := &QuerySpan{}
		newSpanWalker(full).analyzeStmt(file.Stmts[0])
		got := collectAccessTables(file.Stmts[0])
		if !reflect.DeepEqual(got, full.AccessTables) {
			t.Errorf("%q: Classify records %+v, the span records %+v", sql, got, full.AccessTables)
		}
	}
}

func TestClassify_Node(t *testing.T) {
	// nil node is Unknown.
	if got := Classify(nil); got != analysis.QueryTypeUnknown {
		t.Errorf("Classify(nil) = %v, want Unknown", got)
	}
	// An unrecognized node type is Unknown.
	if got := Classify(&ast.File{}); got != analysis.QueryTypeUnknown {
		t.Errorf("Classify(*ast.File) = %v, want Unknown", got)
	}
}

func TestQueryType_String(t *testing.T) {
	tests := []struct {
		qt   analysis.QueryType
		want string
	}{
		{analysis.QueryTypeUnknown, "UNKNOWN"},
		{analysis.Select, "SELECT"},
		{analysis.Explain, "EXPLAIN"},
		{analysis.SelectInfoSchema, "SELECT_INFO_SCHEMA"},
		{analysis.DDL, "DDL"},
		{analysis.DML, "DML"},
	}
	for _, tc := range tests {
		if got := tc.qt.String(); got != tc.want {
			t.Errorf("QueryType(%d).String() = %q, want %q", tc.qt, got, tc.want)
		}
	}
}

// TestClassifyCompatCorpus types every statement of the compat corpus that both
// the engine and the parser accept, through the span resolver Bytebase reads.
// A span that fails closed carries no type to Bytebase; its statement is held
// to Classify, which the span would have carried. A statement the read-only
// validator accepts must classify as a read.
func TestClassifyCompatCorpus(t *testing.T) {
	file, err := compat.ReadFile("../parser/testdata/compat.tsv")
	if err != nil {
		t.Fatal(err)
	}
	statements := 0
	for _, row := range file.Rows {
		if row.Expected != compat.Accept {
			continue
		}
		parsed, err := Engine.Parse(row.Statement)
		if err != nil || len(parsed) == 0 || slices.ContainsFunc(parsed, func(s analysis.ParsedStatement) bool { return s.Node == nil }) {
			continue
		}
		for _, stmt := range parsed {
			statements++
			node := stmt.Node.(ast.Node)
			got := Classify(node)
			spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db"}, []analysis.QuerySpanStatement{{Text: stmt.Text}})
			if err == nil {
				got = spans[0].Type
			}
			if got == analysis.QueryTypeUnknown {
				t.Errorf("%s: %T is Unknown: %q", row.Rule, node, stmt.Text)
				continue
			}
			readOnly, _, err := Engine.ValidateQuery(stmt.Text)
			if err == nil && readOnly && got != analysis.Select && got != analysis.SelectInfoSchema && got != analysis.Explain {
				t.Errorf("%s: the validator calls %T read-only but it classifies as %v: %q", row.Rule, node, got, stmt.Text)
			}
		}
	}
	if statements == 0 {
		t.Fatal("the corpus has no statement both the engine and the parser accept")
	}
}

// TestClassifyHandlesEveryStatementNode fails when the AST declares a statement
// node that Classify has no case for. A statement node is a struct whose name
// ends in Stmt, Statement or Block, or one of the query nodes a statement can
// be on its own.
func TestClassifyHandlesEveryStatementNode(t *testing.T) {
	fset := token.NewFileSet()
	nodes, err := goparser.ParseFile(fset, "../ast/parsenodes.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var statements []string
	for name, obj := range nodes.Scope.Objects {
		spec, ok := obj.Decl.(*goast.TypeSpec)
		if !ok {
			continue
		}
		if _, ok := spec.Type.(*goast.StructType); !ok {
			continue
		}
		if strings.HasSuffix(name, "Stmt") || strings.HasSuffix(name, "Statement") ||
			strings.HasSuffix(name, "Block") || name == "SetOperation" {
			statements = append(statements, name)
		}
	}

	source, err := goparser.ParseFile(fset, "classify.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	handled := map[string]bool{}
	for _, decl := range source.Decls {
		fn, ok := decl.(*goast.FuncDecl)
		if !ok || fn.Name.Name != "Classify" {
			continue
		}
		goast.Inspect(fn.Body, func(n goast.Node) bool {
			clause, ok := n.(*goast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range clause.List {
				if star, ok := expr.(*goast.StarExpr); ok {
					if sel, ok := star.X.(*goast.SelectorExpr); ok {
						handled[sel.Sel.Name] = true
					}
				}
			}
			return true
		})
	}
	if len(handled) == 0 {
		t.Fatal("found no case of Classify's type switch")
	}
	slices.Sort(statements)
	for _, name := range statements {
		if !handled[name] {
			t.Errorf("Classify has no case for *ast.%s", name)
		}
	}
}
