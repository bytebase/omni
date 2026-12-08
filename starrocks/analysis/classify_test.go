package analysis

import (
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/bytebase/omni/starrocks/parser"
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

		// Info-schema / admin reads
		{"SHOW TABLES", QueryTypeSelectInfoSchema},
		{"show databases", QueryTypeSelectInfoSchema},
		{"DESCRIBE t", QueryTypeSelectInfoSchema},
		{"describe my_table", QueryTypeSelectInfoSchema},
		{"DESC t", QueryTypeSelectInfoSchema},
		{"desc my_table", QueryTypeSelectInfoSchema},
		{"DESC STORAGE VOLUME v", QueryTypeSelectInfoSchema},
		{"DESCRIBE STORAGE VOLUME v", QueryTypeSelectInfoSchema},
		{"EXPLAIN SELECT 1", QueryTypeSelectInfoSchema},
		{"TRACE ALL SELECT 1", QueryTypeSelectInfoSchema},
		{"CACHE SELECT a FROM t", QueryTypeDDL},
		{"SUBMIT TASK AS INSERT INTO t SELECT 1", QueryTypeDDL},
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
		// StarRocks has no COPY statement, so a COPY text names no operation:
		// Unknown is denied, where DML was a write the engine would refuse.
		{"COPY INTO t FROM 's3://bucket'", QueryTypeUnknown},

		// DDL / session control
		{"CREATE TABLE t (id INT)", QueryTypeDDL},
		{"create table t (id int)", QueryTypeDDL},
		{"ALTER TABLE t ADD COLUMN c INT", QueryTypeDDL},
		{"alter table t drop column c", QueryTypeDDL},
		{"DROP TABLE t", QueryTypeDDL},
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
		// WARM is no keyword of StarRocksLex.g4, and the server refuses the
		// statement, so the leading word classifies as Unknown and a
		// permission check denies it.
		{"WARM UP CLUSTER c WITH TABLE t", QueryTypeUnknown},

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
	// StarRocks writes withClause before UPDATE and DELETE only
	// (StarRocks.g4:1201,1205); its insertStatement has no withClause, and the
	// pinned 3.4.10 server rejects `WITH ... INSERT`. So the two DML forms
	// classify from the tree, and the INSERT form stays the keyword fallback's
	// answer — a write the engine never accepts.
	for _, tc := range []struct {
		statement string
		want      QueryType
	}{
		{"WITH c AS (SELECT 1 AS a) UPDATE t SET a = 2 WHERE a IN (SELECT a FROM c)", QueryTypeDML},
		{"WITH c AS (SELECT 1 AS a) DELETE FROM t WHERE a IN (SELECT a FROM c)", QueryTypeDML},
		{"EXPLAIN WITH c AS (SELECT 1 AS a) DELETE FROM t", QueryTypeExplain},
		{"WITH c AS (SELECT 1 AS a) INSERT INTO t (a) SELECT a FROM c", QueryTypeSelect},
		{"WITH c AS (SELECT 1 AS a) SELECT * FROM c", QueryTypeSelect},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			if got := ClassifyStatement(tc.statement); got != tc.want {
				t.Errorf("ClassifyStatement(%q) = %s, want %s", tc.statement, got, tc.want)
			}
		})
	}
}

// New statement nodes get their classification from the tree, not only from
// the leading keyword.
func TestClassifyStatementStarRocksTaskAndCacheStatements(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      QueryType
	}{
		{"TRACE ALL SELECT 1", QueryTypeExplain},
		{"CACHE SELECT a FROM t", QueryTypeDDL},
		{"SUBMIT TASK AS INSERT INTO t SELECT 1", QueryTypeDDL},
		{"DROP TASK t", QueryTypeDDL},
		{"ALTER LOAD FOR t", QueryTypeDDL},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			if got := ClassifyStatement(tc.statement); got != tc.want {
				t.Errorf("ClassifyStatement(%q) = %s, want %s", tc.statement, got, tc.want)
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
		{"(SELECT 1)", QueryTypeSelect},
		{`SELECT a FROM t INTO OUTFILE "s3://b/x"`, QueryTypeDML},
		{`SELECT 1 UNION (SELECT a FROM t INTO OUTFILE "s3://b/x")`, QueryTypeDML},
		// EXPLAIN only plans a query or DML; EXPLAIN ANALYZE runs it, and TRACE
		// only plans.
		{"EXPLAIN SELECT 1", QueryTypeExplain},
		{"EXPLAIN VERBOSE SELECT * FROM t", QueryTypeExplain},
		{"DESC INSERT INTO t SELECT 1", QueryTypeExplain},
		{"EXPLAIN UPDATE t SET a = 1", QueryTypeExplain},
		{"EXPLAIN DELETE FROM t", QueryTypeExplain},
		{"EXPLAIN ANALYZE SELECT 1", QueryTypeSelect},
		{"EXPLAIN ANALYZE INSERT INTO t SELECT 1", QueryTypeDML},
		{`EXPLAIN SELECT a FROM t INTO OUTFILE "s3://b/x"`, QueryTypeDML},
		{"TRACE ALL SELECT 1", QueryTypeExplain},
		{`TRACE ALL SELECT 1 INTO OUTFILE "s3://b/x"`, QueryTypeExplain},
		// A session variable, role or catalog is read-only; server state is
		// configuration.
		{"SET query_timeout = 3600", QueryTypeSelect},
		{"SET NAMES utf8mb4", QueryTypeSelect},
		{"SET ROLE ALL", QueryTypeSelect},
		{"SET CATALOG a", QueryTypeUnknown},
		{"SET GLOBAL query_timeout = 3600", QueryTypeDDL},
		{"SET DEFAULT ROLE NONE TO a", QueryTypeDDL},
		{"SET a AS DEFAULT STORAGE VOLUME", QueryTypeDDL},
		{"SET PASSWORD = 'a'", QueryTypeDDL},
		{"SET PASSWORD = ('a')", QueryTypeDDL},
		// Data changes.
		{"LOAD LABEL a (DATA INFILE('a') INTO TABLE a)", QueryTypeDML},
		{"EXPORT TABLE a TO 'a'", QueryTypeDML},
		{"SYNC", QueryTypeDML},
		{"REFRESH MATERIALIZED VIEW a", QueryTypeDML},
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
		{"PREPARE a FROM SELECT 1", QueryTypeDML},
		{"EXECUTE a", QueryTypeDML},
		{"DEALLOCATE PREPARE a", QueryTypeDML},
		{"ANALYZE TABLE a", QueryTypeDML},
		{"DROP STATS a", QueryTypeDML},
		{"REFRESH EXTERNAL TABLE a", QueryTypeDML},
		{"REFRESH CATALOG a", QueryTypeDML},
		{"CLEAN TEMPORARY TABLE ON SESSION '6f1b9c3e-0d2a-4b7e-9c1f-2a3b4c5d6e7f'", QueryTypeDML},
		{"BACKUP SNAPSHOT a TO a", QueryTypeDML},
		{"CANCEL LOAD", QueryTypeDML},
		{"PAUSE ROUTINE LOAD FOR a", QueryTypeDML},
		{"RESUME ROUTINE LOAD FOR a", QueryTypeDML},
		{"STOP ROUTINE LOAD FOR a", QueryTypeDML},
		// Schema objects, privileges and the server.
		{"RESTORE SNAPSHOT a FROM a", QueryTypeDDL},
		{"RECOVER TABLE a", QueryTypeDDL},
		{"ADMIN SHOW FRONTEND CONFIG", QueryTypeDDL},
		{"EXECUTE AS a", QueryTypeDDL},
		{"TRANSLATE trino SELECT 1", QueryTypeDDL},
		{"GRANT a TO a", QueryTypeDDL},
		// USE rebinds the session.
		{"USE a", QueryTypeSelect},
		{"USE default_catalog.a", QueryTypeSelect},
		{"USE c.a", QueryTypeUnknown},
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
	statements := statementNodes(t, filepath.Join("..", "ast"), "ParenSelect")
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
