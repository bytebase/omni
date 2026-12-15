package analysis

import (
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/doris/parser"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		input string
		want  analysis.QueryType
	}{
		// SELECT / WITH
		{"SELECT 1", analysis.Select},
		{"select * from t", analysis.Select},
		{"WITH cte AS (SELECT 1) SELECT * FROM cte", analysis.Select},
		{"((SELECT 1))", analysis.Select},
		{"(SELECT 1) UNION SELECT 2", analysis.Select},
		{"with cte as (select 1) select * from cte", analysis.Select},
		// VALUES is a query primary (DorisParser.g4:1186), so its rows are a
		// SELECT-shaped read, not a DML keyword.
		{"VALUES(1)", analysis.Select},
		{"values(1), (2)", analysis.Select},

		// Info-schema / admin reads
		{"SHOW TABLES", analysis.SelectInfoSchema},
		{"show databases", analysis.SelectInfoSchema},
		{"DESCRIBE t", analysis.SelectInfoSchema},
		{"describe my_table", analysis.SelectInfoSchema},
		{"DESC t", analysis.SelectInfoSchema},
		{"desc my_table", analysis.SelectInfoSchema},
		{"EXPLAIN SELECT 1", analysis.SelectInfoSchema},
		{"explain select * from t", analysis.SelectInfoSchema},
		{"HELP", analysis.SelectInfoSchema},
		{"help topics", analysis.SelectInfoSchema},

		// DML
		{"INSERT INTO t VALUES (1)", analysis.DML},
		{"insert into t values (1)", analysis.DML},
		{"UPDATE t SET c=1", analysis.DML},
		{"update t set c=1 where id=2", analysis.DML},
		{"DELETE FROM t", analysis.DML},
		{"delete from t where id=1", analysis.DML},
		{"TRUNCATE TABLE t", analysis.DML},
		{"truncate table t", analysis.DML},
		{"MERGE INTO t USING s ON t.id = s.id WHEN MATCHED THEN DELETE", analysis.DML},
		{"LOAD DATA INFILE 'f' INTO TABLE t", analysis.DML},
		{"EXPORT TABLE t TO 's3://bucket'", analysis.DML},
		{"COPY INTO t FROM 's3://bucket'", analysis.DML},

		// DDL / session control
		{"CREATE TABLE t (id INT)", analysis.DDL},
		{"create table t (id int)", analysis.DDL},
		{"ALTER TABLE t ADD COLUMN c INT", analysis.DDL},
		{"alter table t drop column c", analysis.DDL},
		{"DROP TABLE t", analysis.DDL},
		// REPLACE leads a procedure statement alone (DorisParser.g4:43), so
		// the keyword alone says DDL.
		{"REPLACE PROCEDURE a()", analysis.DDL},
		{"drop view v", analysis.DDL},
		{"GRANT SELECT ON t TO u", analysis.DDL},
		{"REVOKE INSERT ON t FROM u", analysis.DDL},
		{"SET x = 1", analysis.DDL},
		{"set names utf8", analysis.DDL},
		{"UNSET x", analysis.DDL},
		{"BEGIN", analysis.DDL},
		{"BEGIN TRANSACTION", analysis.DDL},
		{"COMMIT", analysis.DDL},
		{"ROLLBACK", analysis.DDL},
		{"USE db", analysis.DDL},
		{"use mydb", analysis.DDL},
		{"KILL 123", analysis.DDL},
		{"ADMIN SET FRONTEND CONFIG ('key'='value')", analysis.DDL},
		{"ANALYZE TABLE t", analysis.DDL},
		{"REFRESH CATALOG my_catalog", analysis.DDL},
		{"CANCEL LOAD FROM db WHERE LABEL = 'lbl'", analysis.DDL},
		{"RECOVER TABLE t", analysis.DDL},
		{"CLEAN LABEL 'lbl' FROM db", analysis.DDL},
		{"BACKUP SNAPSHOT snap TO repo", analysis.DDL},
		{"RESTORE SNAPSHOT snap FROM repo", analysis.DDL},
		{"LOCK TABLES t READ", analysis.DDL},
		{"UNLOCK TABLES", analysis.DDL},
		{"INSTALL PLUGIN FROM '/path/plugin.so'", analysis.DDL},
		{"UNINSTALL PLUGIN plugin_name", analysis.DDL},
		{"SYNC", analysis.DDL},
		{"PAUSE ROUTINE LOAD FOR job", analysis.DDL},
		{"RESUME ROUTINE LOAD FOR job", analysis.DDL},
		{"WARM UP CLUSTER c WITH TABLE t", analysis.DDL},

		// Comment skipping
		{"-- comment\nSELECT 1", analysis.Select},
		{"/* block comment */ SELECT 1", analysis.Select},
		// '#' is no comment in either engine, so this is not the INSERT.
		{"# hash comment\nINSERT INTO t VALUES (1)", analysis.QueryTypeUnknown},
		{"-- leading comment\nCREATE TABLE t (id INT)", analysis.DDL},

		// Unknown / edge cases
		{"", analysis.QueryTypeUnknown},
		{"FOOBAR", analysis.QueryTypeUnknown},
		{"42", analysis.QueryTypeUnknown},
		// Query-grouping parens are transparent: (SELECT 1) is a SELECT
		// (engine-verified; the paren dispatch parses it as one).
		{"(SELECT 1)", analysis.Select},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got := classify(tc.input)
			if got != tc.want {
				t.Errorf("Classify(%q) = %s, want %s", tc.input, got, tc.want)
			}
		})
	}
}

func TestQueryTypeString(t *testing.T) {
	tests := []struct {
		qt   analysis.QueryType
		want string
	}{
		{analysis.QueryTypeUnknown, "UNKNOWN"},
		{analysis.Select, "SELECT"},
		{analysis.SelectInfoSchema, "SELECT_INFO_SCHEMA"},
		{analysis.DML, "DML"},
		{analysis.DDL, "DDL"},
		{analysis.QueryType(999), "UNKNOWN"},
	}
	for _, tc := range tests {
		got := tc.qt.String()
		if got != tc.want {
			t.Errorf("QueryType(%d).String() = %q, want %q", int(tc.qt), got, tc.want)
		}
	}
}

func TestClassifyStatementCTEPrefixedDML(t *testing.T) {
	// Doris prefixes INSERT, UPDATE and DELETE with a WITH clause
	// (DorisParser.g4:138,145,149). The leading keyword says SELECT, so only
	// the tree's real operation keeps a write from being permitted as a read.
	for _, tc := range []struct {
		statement string
		want      analysis.QueryType
	}{
		{"WITH c AS (SELECT 1 AS a) INSERT INTO t (a) SELECT a FROM c", analysis.DML},
		{"WITH c AS (SELECT 1 AS a) UPDATE t SET a = 2 WHERE a IN (SELECT a FROM c)", analysis.DML},
		{"WITH c AS (SELECT 1 AS a) DELETE FROM t WHERE a IN (SELECT a FROM c)", analysis.DML},
		{"EXPLAIN WITH c AS (SELECT 1 AS a) DELETE FROM t", analysis.Explain},
		{"WITH c AS (SELECT 1 AS a) SELECT * FROM c", analysis.Select},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			if got := classifyStatement(tc.statement); got != tc.want {
				t.Errorf("ClassifyStatement(%q) = %s, want %s", tc.statement, got, tc.want)
			}
			// The keyword classifier alone cannot tell: WITH is its first
			// token, so it answers SELECT for the forms that begin with one.
			// That fallback answer is what the AST path replaces.
			if strings.HasPrefix(tc.statement, "WITH") {
				if got := classify(tc.statement); got != analysis.Select {
					t.Errorf("Classify(%q) = %s, want the keyword fallback %s", tc.statement, got, analysis.Select)
				}
			}
		})
	}
}

// A load-property statement is DML, as a LOAD is; before it parsed, the
// keyword fallback classified `DELETE ON 1` as DML.
func TestClassifyStatementLoadProperty(t *testing.T) {
	for _, sql := range []string{"DELETE ON 1", "ORDER BY a", "COLUMNS(a)"} {
		if got := classifyStatement(sql); got != analysis.DML {
			t.Errorf("ClassifyStatement(%q) = %s, want DML", sql, got)
		}
	}
}

// COPY INTO loads a table from a stage, so the tree answers DML where the
// keyword fallback does; the procedure statements are DDL, and SHOW CREATE
// PROCEDURE is the info-schema read every SHOW is.
func TestClassifyStatementCopyAndProcedures(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      analysis.QueryType
	}{
		{"COPY INTO t FROM @stage", analysis.DML},
		{"COPY INTO t(c) FROM (SELECT a FROM @stage)", analysis.DML},
		{"ALTER PROCEDURE a()", analysis.DDL},
		{"CREATE PROCEDURE a()", analysis.DDL},
		{"REPLACE PROCEDURE a()", analysis.DDL},
		{"DROP PROC a", analysis.DDL},
		{"SHOW CREATE PROCEDURE a", analysis.SelectInfoSchema},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			if got := classifyStatement(tc.statement); got != tc.want {
				t.Errorf("ClassifyStatement(%q) = %s, want %s", tc.statement, got, tc.want)
			}
			// The keyword fallback answers the same, REPLACE included.
			if got := classify(tc.statement); got != tc.want {
				t.Errorf("Classify(%q) = %s, want %s", tc.statement, got, tc.want)
			}
		})
	}
}

// Each statement kind whose type the tree decides, written as the corpus
// writes it.
func TestClassifyStatementTypesEachStatementKind(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      analysis.QueryType
	}{
		// An export writes the result out of the database.
		{"SELECT 1", analysis.Select},
		{"SELECT * FROM t INTO OUTFILE 's3://b/x'", analysis.DML},
		{"SELECT a FROM t1 UNION SELECT a FROM t2 INTO OUTFILE '/tmp/x'", analysis.DML},
		{"(SELECT 1 ORDER BY 1) ORDER BY 1 INTO OUTFILE '/tmp/x'", analysis.DML},
		{"VALUES (1) INTO OUTFILE '/tmp/x'", analysis.DML},
		// EXPLAIN only plans a query or DML.
		{"EXPLAIN SELECT 1", analysis.Explain},
		{"EXPLAIN VERBOSE SELECT * FROM t", analysis.Explain},
		{"DESCRIBE INSERT INTO t SELECT 1", analysis.Explain},
		{"EXPLAIN UPDATE t SET a = 1", analysis.Explain},
		{"EXPLAIN DELETE FROM t", analysis.Explain},
		{"EXPLAIN a", analysis.SelectInfoSchema},
		{"EXPLAIN FUNCTION a()", analysis.SelectInfoSchema},
		{"EXPLAIN SELECT 1 INTO OUTFILE '/tmp/x'", analysis.DML},
		// A session variable is read-only; server state is configuration.
		{"SET query_timeout = 3600", analysis.Select},
		{"SET NAMES utf8mb4", analysis.Select},
		{"UNSET VARIABLE ALL", analysis.Select},
		{"SET GLOBAL query_timeout = 3600", analysis.DDL},
		{"UNSET GLOBAL VARIABLE ALL", analysis.DDL},
		{"SET PROPERTY FOR 'u' 'max_user_connections' = '1000'", analysis.DDL},
		{"SET PASSWORD = 'a'", analysis.DDL},
		// Data changes.
		{"LOAD LABEL a(DATA FROM TABLE a INTO TABLE a)", analysis.DML},
		{"EXPORT TABLE a TO 'a'", analysis.DML},
		{"SYNC", analysis.DML},
		{"REFRESH MATERIALIZED VIEW a COMPLETE", analysis.DML},
		{"REFRESH DICTIONARY a", analysis.DML},
		// Side effects that change no schema.
		{"BEGIN", analysis.DML},
		{"START TRANSACTION", analysis.DML},
		{"COMMIT", analysis.DML},
		{"ROLLBACK", analysis.DML},
		{"LOCK TABLES a READ", analysis.DML},
		{"UNLOCK TABLES", analysis.DML},
		{"KILL 1", analysis.DML},
		{"KILL ANALYZE 1", analysis.DML},
		{"CALL a()", analysis.DML},
		{"PLAN REPLAYER DUMP SELECT 1", analysis.DML},
		{"ANALYZE TABLE a", analysis.DML},
		{"DROP STATS a", analysis.DML},
		{"REFRESH TABLE a", analysis.DML},
		{"REFRESH CATALOG a", analysis.DML},
		{"CLEAN ALL PROFILE", analysis.DML},
		{"WARM UP CLUSTER a WITH CLUSTER a", analysis.DML},
		{"BACKUP SNAPSHOT a TO a", analysis.DML},
		{"CANCEL LOAD", analysis.DML},
		{"PAUSE ROUTINE LOAD FOR a", analysis.DML},
		{"RESUME ROUTINE LOAD FOR a", analysis.DML},
		{"STOP ROUTINE LOAD FOR a", analysis.DML},
		{"PAUSE JOB WHERE jobName = 'a'", analysis.DML},
		{"RESUME JOB WHERE jobName = 'a'", analysis.DML},
		{"CANCEL TASK WHERE jobName = 'a' AND taskId = 1", analysis.DML},
		{"PAUSE MATERIALIZED VIEW JOB ON a", analysis.DML},
		{"RESUME MATERIALIZED VIEW JOB ON a", analysis.DML},
		{"CANCEL MATERIALIZED VIEW TASK 1 ON a", analysis.DML},
		// Schema objects, privileges and the server.
		{"RESTORE SNAPSHOT a FROM a", analysis.DDL},
		{"RECOVER TABLE a", analysis.DDL},
		{"ADMIN SHOW FRONTEND CONFIG", analysis.DDL},
		{"ALTER SYSTEM ADD BACKEND 'a'", analysis.DDL},
		{"GRANT a ON a TO a", analysis.DDL},
		// USE of another catalog and SWITCH rebind the session to databases
		// the catalog does not sync.
		{"USE a", analysis.Select},
		{"USE internal.a", analysis.Select},
		{"USE c.a", analysis.QueryTypeUnknown},
		{"SWITCH a", analysis.QueryTypeUnknown},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			if _, err := parser.Parse(tc.statement); err != nil {
				t.Fatalf("Parse(%q): %v", tc.statement, err)
			}
			if got := classifyStatement(tc.statement); got != tc.want {
				t.Errorf("ClassifyStatement(%q) = %s, want %s", tc.statement, got, tc.want)
			}
		})
	}
}

// TestAstQueryTypeListsEveryStatementNode fails when the ast package declares
// a statement node astQueryType has no case for, so a new node gets its type
// on purpose rather than from the default.
func TestAstQueryTypeListsEveryStatementNode(t *testing.T) {
	statements := statementNodes(t, filepath.Join("..", "ast"), "GroupedQuery")
	listed := typeSwitchCases(t, "classify.go", "astQueryType")
	var missing []string
	for name := range statements {
		if !listed[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("astQueryType has no case for %s", strings.Join(missing, ", "))
	}
}

// statementNodes returns the node types the ast package in dir declares (a
// struct embedding Loc) whose name ends in Stmt, plus the query wrappers named.
func statementNodes(t *testing.T, dir string, wrappers ...string) map[string]bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	nodes := map[string]bool{}
	for _, wrapper := range wrappers {
		nodes[wrapper] = true
	}
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := goparser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		goast.Inspect(file, func(n goast.Node) bool {
			spec, ok := n.(*goast.TypeSpec)
			if !ok {
				return true
			}
			if st, ok := spec.Type.(*goast.StructType); ok && strings.HasSuffix(spec.Name.Name, "Stmt") {
				for _, field := range st.Fields.List {
					if id, ok := field.Type.(*goast.Ident); ok && id.Name == "Loc" && len(field.Names) == 0 {
						nodes[spec.Name.Name] = true
					}
				}
			}
			return true
		})
	}
	if len(nodes) == len(wrappers) {
		t.Fatalf("no statement node found in %s", dir)
	}
	return nodes
}

// typeSwitchCases returns the ast.X types the type switches of function fn in
// path list as cases.
func typeSwitchCases(t *testing.T, path, fn string) map[string]bool {
	t.Helper()
	file, err := goparser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{}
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
				star, ok := expr.(*goast.StarExpr)
				if !ok {
					continue
				}
				if sel, ok := star.X.(*goast.SelectorExpr); ok {
					cases[sel.Sel.Name] = true
				}
			}
			return true
		})
	}
	if len(cases) == 0 {
		t.Fatalf("no case found in %s's %s", path, fn)
	}
	return cases
}
