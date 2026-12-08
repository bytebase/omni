package analysis

import (
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/bytebase/omni/doris/parser"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		input string
		want  QueryType
	}{
		// SELECT / WITH
		{"SELECT 1", QueryTypeSelect},
		{"select * from t", QueryTypeSelect},
		{"WITH cte AS (SELECT 1) SELECT * FROM cte", QueryTypeSelect},
		{"((SELECT 1))", QueryTypeSelect},
		{"(SELECT 1) UNION SELECT 2", QueryTypeSelect},
		{"with cte as (select 1) select * from cte", QueryTypeSelect},
		// VALUES is a query primary (DorisParser.g4:1186), so its rows are a
		// SELECT-shaped read, not a DML keyword.
		{"VALUES(1)", QueryTypeSelect},
		{"values(1), (2)", QueryTypeSelect},

		// Info-schema / admin reads
		{"SHOW TABLES", QueryTypeSelectInfoSchema},
		{"show databases", QueryTypeSelectInfoSchema},
		{"DESCRIBE t", QueryTypeSelectInfoSchema},
		{"describe my_table", QueryTypeSelectInfoSchema},
		{"DESC t", QueryTypeSelectInfoSchema},
		{"desc my_table", QueryTypeSelectInfoSchema},
		{"EXPLAIN SELECT 1", QueryTypeSelectInfoSchema},
		{"explain select * from t", QueryTypeSelectInfoSchema},
		{"HELP", QueryTypeSelectInfoSchema},
		{"help topics", QueryTypeSelectInfoSchema},

		// DML
		{"INSERT INTO t VALUES (1)", QueryTypeDML},
		{"insert into t values (1)", QueryTypeDML},
		{"UPDATE t SET c=1", QueryTypeDML},
		{"update t set c=1 where id=2", QueryTypeDML},
		{"DELETE FROM t", QueryTypeDML},
		{"delete from t where id=1", QueryTypeDML},
		{"TRUNCATE TABLE t", QueryTypeDML},
		{"truncate table t", QueryTypeDML},
		{"MERGE INTO t USING s ON t.id = s.id WHEN MATCHED THEN DELETE", QueryTypeDML},
		{"LOAD DATA INFILE 'f' INTO TABLE t", QueryTypeDML},
		{"EXPORT TABLE t TO 's3://bucket'", QueryTypeDML},
		{"COPY INTO t FROM 's3://bucket'", QueryTypeDML},

		// DDL / session control
		{"CREATE TABLE t (id INT)", QueryTypeDDL},
		{"create table t (id int)", QueryTypeDDL},
		{"ALTER TABLE t ADD COLUMN c INT", QueryTypeDDL},
		{"alter table t drop column c", QueryTypeDDL},
		{"DROP TABLE t", QueryTypeDDL},
		// REPLACE leads a procedure statement alone (DorisParser.g4:43), so
		// the keyword alone says DDL.
		{"REPLACE PROCEDURE a()", QueryTypeDDL},
		{"drop view v", QueryTypeDDL},
		{"GRANT SELECT ON t TO u", QueryTypeDDL},
		{"REVOKE INSERT ON t FROM u", QueryTypeDDL},
		{"SET x = 1", QueryTypeDDL},
		{"set names utf8", QueryTypeDDL},
		{"UNSET x", QueryTypeDDL},
		{"BEGIN", QueryTypeDDL},
		{"BEGIN TRANSACTION", QueryTypeDDL},
		{"COMMIT", QueryTypeDDL},
		{"ROLLBACK", QueryTypeDDL},
		{"USE db", QueryTypeDDL},
		{"use mydb", QueryTypeDDL},
		{"KILL 123", QueryTypeDDL},
		{"ADMIN SET FRONTEND CONFIG ('key'='value')", QueryTypeDDL},
		{"ANALYZE TABLE t", QueryTypeDDL},
		{"REFRESH CATALOG my_catalog", QueryTypeDDL},
		{"CANCEL LOAD FROM db WHERE LABEL = 'lbl'", QueryTypeDDL},
		{"RECOVER TABLE t", QueryTypeDDL},
		{"CLEAN LABEL 'lbl' FROM db", QueryTypeDDL},
		{"BACKUP SNAPSHOT snap TO repo", QueryTypeDDL},
		{"RESTORE SNAPSHOT snap FROM repo", QueryTypeDDL},
		{"LOCK TABLES t READ", QueryTypeDDL},
		{"UNLOCK TABLES", QueryTypeDDL},
		{"INSTALL PLUGIN FROM '/path/plugin.so'", QueryTypeDDL},
		{"UNINSTALL PLUGIN plugin_name", QueryTypeDDL},
		{"SYNC", QueryTypeDDL},
		{"PAUSE ROUTINE LOAD FOR job", QueryTypeDDL},
		{"RESUME ROUTINE LOAD FOR job", QueryTypeDDL},
		{"WARM UP CLUSTER c WITH TABLE t", QueryTypeDDL},

		// Comment skipping
		{"-- comment\nSELECT 1", QueryTypeSelect},
		{"/* block comment */ SELECT 1", QueryTypeSelect},
		// '#' is no comment in either engine, so this is not the INSERT.
		{"# hash comment\nINSERT INTO t VALUES (1)", QueryTypeUnknown},
		{"-- leading comment\nCREATE TABLE t (id INT)", QueryTypeDDL},

		// Unknown / edge cases
		{"", QueryTypeUnknown},
		{"FOOBAR", QueryTypeUnknown},
		{"42", QueryTypeUnknown},
		// Query-grouping parens are transparent: (SELECT 1) is a SELECT
		// (engine-verified; the paren dispatch parses it as one).
		{"(SELECT 1)", QueryTypeSelect},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got := Classify(tc.input)
			if got != tc.want {
				t.Errorf("Classify(%q) = %s, want %s", tc.input, got, tc.want)
			}
		})
	}
}

func TestQueryTypeString(t *testing.T) {
	tests := []struct {
		qt   QueryType
		want string
	}{
		{QueryTypeUnknown, "UNKNOWN"},
		{QueryTypeSelect, "SELECT"},
		{QueryTypeSelectInfoSchema, "SELECT_INFO_SCHEMA"},
		{QueryTypeDML, "DML"},
		{QueryTypeDDL, "DDL"},
		{QueryType(999), "UNKNOWN"},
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
		want      QueryType
	}{
		{"WITH c AS (SELECT 1 AS a) INSERT INTO t (a) SELECT a FROM c", QueryTypeDML},
		{"WITH c AS (SELECT 1 AS a) UPDATE t SET a = 2 WHERE a IN (SELECT a FROM c)", QueryTypeDML},
		{"WITH c AS (SELECT 1 AS a) DELETE FROM t WHERE a IN (SELECT a FROM c)", QueryTypeDML},
		{"EXPLAIN WITH c AS (SELECT 1 AS a) DELETE FROM t", QueryTypeExplain},
		{"WITH c AS (SELECT 1 AS a) SELECT * FROM c", QueryTypeSelect},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			if got := ClassifyStatement(tc.statement); got != tc.want {
				t.Errorf("ClassifyStatement(%q) = %s, want %s", tc.statement, got, tc.want)
			}
			// The keyword classifier alone cannot tell: WITH is its first
			// token, so it answers SELECT for the forms that begin with one.
			// That fallback answer is what the AST path replaces.
			if strings.HasPrefix(tc.statement, "WITH") {
				if got := Classify(tc.statement); got != QueryTypeSelect {
					t.Errorf("Classify(%q) = %s, want the keyword fallback %s", tc.statement, got, QueryTypeSelect)
				}
			}
		})
	}
}

// A load-property statement is DML, as a LOAD is; before it parsed, the
// keyword fallback classified `DELETE ON 1` as DML.
func TestClassifyStatementLoadProperty(t *testing.T) {
	for _, sql := range []string{"DELETE ON 1", "ORDER BY a", "COLUMNS(a)"} {
		if got := ClassifyStatement(sql); got != QueryTypeDML {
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
		want      QueryType
	}{
		{"COPY INTO t FROM @stage", QueryTypeDML},
		{"COPY INTO t(c) FROM (SELECT a FROM @stage)", QueryTypeDML},
		{"ALTER PROCEDURE a()", QueryTypeDDL},
		{"CREATE PROCEDURE a()", QueryTypeDDL},
		{"REPLACE PROCEDURE a()", QueryTypeDDL},
		{"DROP PROC a", QueryTypeDDL},
		{"SHOW CREATE PROCEDURE a", QueryTypeSelectInfoSchema},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			if got := ClassifyStatement(tc.statement); got != tc.want {
				t.Errorf("ClassifyStatement(%q) = %s, want %s", tc.statement, got, tc.want)
			}
			// The keyword fallback answers the same, REPLACE included.
			if got := Classify(tc.statement); got != tc.want {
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
		want      QueryType
	}{
		// An export writes the result out of the database.
		{"SELECT 1", QueryTypeSelect},
		{"SELECT * FROM t INTO OUTFILE 's3://b/x'", QueryTypeDML},
		{"SELECT a FROM t1 UNION SELECT a FROM t2 INTO OUTFILE '/tmp/x'", QueryTypeDML},
		{"(SELECT 1 ORDER BY 1) ORDER BY 1 INTO OUTFILE '/tmp/x'", QueryTypeDML},
		{"VALUES (1) INTO OUTFILE '/tmp/x'", QueryTypeDML},
		// EXPLAIN only plans a query or DML.
		{"EXPLAIN SELECT 1", QueryTypeExplain},
		{"EXPLAIN VERBOSE SELECT * FROM t", QueryTypeExplain},
		{"DESCRIBE INSERT INTO t SELECT 1", QueryTypeExplain},
		{"EXPLAIN UPDATE t SET a = 1", QueryTypeExplain},
		{"EXPLAIN DELETE FROM t", QueryTypeExplain},
		{"EXPLAIN a", QueryTypeSelectInfoSchema},
		{"EXPLAIN FUNCTION a()", QueryTypeSelectInfoSchema},
		{"EXPLAIN SELECT 1 INTO OUTFILE '/tmp/x'", QueryTypeDML},
		// A session variable is read-only; server state is configuration.
		{"SET query_timeout = 3600", QueryTypeSelect},
		{"SET NAMES utf8mb4", QueryTypeSelect},
		{"UNSET VARIABLE ALL", QueryTypeSelect},
		{"SET GLOBAL query_timeout = 3600", QueryTypeDDL},
		{"UNSET GLOBAL VARIABLE ALL", QueryTypeDDL},
		{"SET PROPERTY FOR 'u' 'max_user_connections' = '1000'", QueryTypeDDL},
		{"SET PASSWORD = 'a'", QueryTypeDDL},
		// Data changes.
		{"LOAD LABEL a(DATA FROM TABLE a INTO TABLE a)", QueryTypeDML},
		{"EXPORT TABLE a TO 'a'", QueryTypeDML},
		{"SYNC", QueryTypeDML},
		{"REFRESH MATERIALIZED VIEW a COMPLETE", QueryTypeDML},
		{"REFRESH DICTIONARY a", QueryTypeDML},
		// Side effects that change no schema.
		{"BEGIN", QueryTypeDML},
		{"START TRANSACTION", QueryTypeDML},
		{"COMMIT", QueryTypeDML},
		{"ROLLBACK", QueryTypeDML},
		{"LOCK TABLES a READ", QueryTypeDML},
		{"UNLOCK TABLES", QueryTypeDML},
		{"KILL 1", QueryTypeDML},
		{"KILL ANALYZE 1", QueryTypeDML},
		{"CALL a()", QueryTypeDML},
		{"PLAN REPLAYER DUMP SELECT 1", QueryTypeDML},
		{"ANALYZE TABLE a", QueryTypeDML},
		{"DROP STATS a", QueryTypeDML},
		{"REFRESH TABLE a", QueryTypeDML},
		{"REFRESH CATALOG a", QueryTypeDML},
		{"CLEAN ALL PROFILE", QueryTypeDML},
		{"WARM UP CLUSTER a WITH CLUSTER a", QueryTypeDML},
		{"BACKUP SNAPSHOT a TO a", QueryTypeDML},
		{"CANCEL LOAD", QueryTypeDML},
		{"PAUSE ROUTINE LOAD FOR a", QueryTypeDML},
		{"RESUME ROUTINE LOAD FOR a", QueryTypeDML},
		{"STOP ROUTINE LOAD FOR a", QueryTypeDML},
		{"PAUSE JOB WHERE jobName = 'a'", QueryTypeDML},
		{"RESUME JOB WHERE jobName = 'a'", QueryTypeDML},
		{"CANCEL TASK WHERE jobName = 'a' AND taskId = 1", QueryTypeDML},
		{"PAUSE MATERIALIZED VIEW JOB ON a", QueryTypeDML},
		{"RESUME MATERIALIZED VIEW JOB ON a", QueryTypeDML},
		{"CANCEL MATERIALIZED VIEW TASK 1 ON a", QueryTypeDML},
		// Schema objects, privileges and the server.
		{"RESTORE SNAPSHOT a FROM a", QueryTypeDDL},
		{"RECOVER TABLE a", QueryTypeDDL},
		{"ADMIN SHOW FRONTEND CONFIG", QueryTypeDDL},
		{"ALTER SYSTEM ADD BACKEND 'a'", QueryTypeDDL},
		{"GRANT a ON a TO a", QueryTypeDDL},
		// USE of another catalog and SWITCH rebind the session to databases
		// the catalog does not sync.
		{"USE a", QueryTypeSelect},
		{"USE internal.a", QueryTypeSelect},
		{"USE c.a", QueryTypeUnknown},
		{"SWITCH a", QueryTypeUnknown},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			if _, err := parser.Parse(tc.statement); err != nil {
				t.Fatalf("Parse(%q): %v", tc.statement, err)
			}
			if got := ClassifyStatement(tc.statement); got != tc.want {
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
// Tag method) whose name ends in Stmt, plus the query wrappers named.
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
		for _, decl := range file.Decls {
			fn, ok := decl.(*goast.FuncDecl)
			if !ok || fn.Name.Name != "Tag" || fn.Recv == nil || len(fn.Recv.List) != 1 {
				continue
			}
			star, ok := fn.Recv.List[0].Type.(*goast.StarExpr)
			if !ok {
				continue
			}
			if ident, ok := star.X.(*goast.Ident); ok && strings.HasSuffix(ident.Name, "Stmt") {
				nodes[ident.Name] = true
			}
		}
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
