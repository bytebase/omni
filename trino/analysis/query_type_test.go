package analysis

import (
	"context"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/trino/parser"
)

func queryTypeOfText(t *testing.T, statement string) (omnianalysis.QueryType, bool) {
	t.Helper()
	file, err := parser.Parse(statement)
	require.NoErrorf(t, err, "%q", statement)
	require.Len(t, file.Stmts, 1)
	return QueryTypeOf(file.Stmts[0])
}

// TestQueryTypeClassification verifies the statement classification (the
// query_type contract) and the read-only / data-changing / schema-changing
// helpers against the AST. It replaces the adapter test that asserted an
// ANTLR-specific StatementType enum; the user-facing behavior (QueryType plus
// the Is*Statement predicates) is preserved here.
func TestQueryTypeClassification(t *testing.T) {
	tests := []struct {
		name          string
		sql           string
		wantQueryType omnianalysis.QueryType
		wantIsAnalyze bool
	}{
		{name: "SELECT statement", sql: "SELECT * FROM users", wantQueryType: omnianalysis.Select},
		{name: "WITH FUNCTION query", sql: "WITH FUNCTION f(x bigint) RETURNS bigint RETURN x + 1 SELECT f(10)", wantQueryType: omnianalysis.Select},
		{name: "EXPLAIN statement", sql: "EXPLAIN SELECT * FROM users", wantQueryType: omnianalysis.Explain},
		{name: "EXPLAIN ANALYZE statement", sql: "EXPLAIN ANALYZE SELECT * FROM users", wantQueryType: omnianalysis.Select, wantIsAnalyze: true},
		{name: "INSERT statement", sql: "INSERT INTO users (id, name) VALUES (1, 'John')", wantQueryType: omnianalysis.DML},
		{name: "UPDATE statement", sql: "UPDATE users SET name = 'John' WHERE id = 1", wantQueryType: omnianalysis.DML},
		{name: "DELETE statement", sql: "DELETE FROM users WHERE id = 1", wantQueryType: omnianalysis.DML},
		{name: "CREATE TABLE statement", sql: "CREATE TABLE users (id INT, name VARCHAR)", wantQueryType: omnianalysis.DDL},
		{name: "CREATE TABLE AS SELECT statement", sql: "CREATE TABLE new_users AS SELECT * FROM users", wantQueryType: omnianalysis.DDL},
		{name: "CREATE VIEW statement", sql: "CREATE VIEW user_view AS SELECT id, name FROM users", wantQueryType: omnianalysis.DDL},
		{name: "ALTER TABLE ADD COLUMN", sql: "ALTER TABLE users ADD COLUMN email VARCHAR", wantQueryType: omnianalysis.DDL},
		{name: "ALTER TABLE DROP COLUMN", sql: "ALTER TABLE users DROP COLUMN email", wantQueryType: omnianalysis.DDL},
		{name: "ALTER TABLE RENAME COLUMN", sql: "ALTER TABLE users RENAME COLUMN old_name TO new_name", wantQueryType: omnianalysis.DDL},
		{name: "ALTER TABLE SET COLUMN TYPE", sql: "ALTER TABLE users ALTER COLUMN name SET DATA TYPE VARCHAR(100)", wantQueryType: omnianalysis.DDL},
		{name: "DROP TABLE statement", sql: "DROP TABLE users", wantQueryType: omnianalysis.DDL},
		{name: "DROP VIEW statement", sql: "DROP VIEW user_view", wantQueryType: omnianalysis.DDL},
		{name: "CREATE SCHEMA statement", sql: "CREATE SCHEMA new_schema", wantQueryType: omnianalysis.DDL},
		{name: "DROP SCHEMA statement", sql: "DROP SCHEMA old_schema", wantQueryType: omnianalysis.DDL},
		{name: "RENAME TABLE statement", sql: "ALTER TABLE users RENAME TO new_users", wantQueryType: omnianalysis.DDL},
		{name: "RENAME SCHEMA statement", sql: "ALTER SCHEMA old_schema RENAME TO new_schema", wantQueryType: omnianalysis.DDL},
		{name: "SHOW TABLES statement", sql: "SHOW TABLES", wantQueryType: omnianalysis.SelectInfoSchema},
		{name: "SHOW SCHEMAS statement", sql: "SHOW SCHEMAS", wantQueryType: omnianalysis.SelectInfoSchema},
		{name: "SHOW COLUMNS statement", sql: "SHOW COLUMNS FROM users", wantQueryType: omnianalysis.SelectInfoSchema},
		{name: "SET SESSION statement", sql: "SET SESSION optimize_hash_generation = true", wantQueryType: omnianalysis.Select},
		{name: "USE statement", sql: "USE hive.web", wantQueryType: omnianalysis.Select},
		{name: "SET ROLE statement", sql: "SET ROLE ALL", wantQueryType: omnianalysis.Select},
		{name: "DESCRIBE OUTPUT statement", sql: "DESCRIBE OUTPUT q", wantQueryType: omnianalysis.SelectInfoSchema},
		{name: "SHOW BRANCHES statement", sql: "SHOW BRANCHES FROM TABLE t", wantQueryType: omnianalysis.SelectInfoSchema},
		{name: "CREATE BRANCH statement", sql: "CREATE BRANCH b IN TABLE t", wantQueryType: omnianalysis.DDL},
		{name: "TRUNCATE statement", sql: "TRUNCATE TABLE users", wantQueryType: omnianalysis.DML},
		{name: "CALL statement", sql: "CALL system.flush_metadata_cache()", wantQueryType: omnianalysis.DML},
		{name: "ANALYZE statement", sql: "ANALYZE users", wantQueryType: omnianalysis.DML},
		{name: "REFRESH MATERIALIZED VIEW statement", sql: "REFRESH MATERIALIZED VIEW mv", wantQueryType: omnianalysis.DML},
		{name: "START TRANSACTION statement", sql: "START TRANSACTION", wantQueryType: omnianalysis.DML},
		{name: "COMMIT statement", sql: "COMMIT", wantQueryType: omnianalysis.DML},
		{name: "ROLLBACK statement", sql: "ROLLBACK", wantQueryType: omnianalysis.DML},
		{name: "PREPARE statement", sql: "PREPARE q FROM SELECT 1", wantQueryType: omnianalysis.DML},
		{name: "EXECUTE statement", sql: "EXECUTE q", wantQueryType: omnianalysis.DML},
		{name: "EXECUTE IMMEDIATE statement", sql: "EXECUTE IMMEDIATE 'DELETE FROM users'", wantQueryType: omnianalysis.DML},
		{name: "DEALLOCATE PREPARE statement", sql: "DEALLOCATE PREPARE q", wantQueryType: omnianalysis.DML},
		{name: "EXPLAIN ANALYZE COMMIT", sql: "EXPLAIN ANALYZE COMMIT", wantQueryType: omnianalysis.DML, wantIsAnalyze: true},
		{name: "COMMENT statement", sql: "COMMENT ON TABLE users IS 'x'", wantQueryType: omnianalysis.DDL},
		{name: "GRANT statement", sql: "GRANT SELECT ON users TO alice", wantQueryType: omnianalysis.DDL},
		{name: "DENY statement", sql: "DENY SELECT ON users TO alice", wantQueryType: omnianalysis.DDL},
		{name: "CREATE ROLE statement", sql: "CREATE ROLE r", wantQueryType: omnianalysis.DDL},
		{name: "CREATE CATALOG statement", sql: "CREATE CATALOG c USING memory", wantQueryType: omnianalysis.DDL},
		{name: "CREATE FUNCTION statement", sql: "CREATE FUNCTION f() RETURNS bigint RETURN 1", wantQueryType: omnianalysis.DDL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := parser.Parse(tt.sql)
			require.NoError(t, err)
			require.Len(t, file.Stmts, 1)
			node := file.Stmts[0]

			queryType, isAnalyze := QueryTypeOf(node)
			assert.Equal(t, tt.wantQueryType, queryType, "Query type mismatch")
			assert.Equal(t, tt.wantIsAnalyze, isAnalyze, "isAnalyze mismatch")

			assert.Equal(t, tt.wantQueryType == omnianalysis.Select || tt.wantQueryType == omnianalysis.Explain || tt.wantQueryType == omnianalysis.SelectInfoSchema, IsReadOnlyStatement(node), "IsReadOnlyStatement mismatch")
			assert.Equal(t, tt.wantQueryType == omnianalysis.DML, IsDataChangingStatement(node), "IsDataChangingStatement mismatch")
			assert.Equal(t, tt.wantQueryType == omnianalysis.DDL, IsSchemaChangingStatement(node), "IsSchemaChangingStatement mismatch")
		})
	}
}

// TestQueryTypeOfCoversTheCompatCorpus resolves every statement Trino and the
// parser both accept through Engine.QuerySpans, as Bytebase reads its type.
func TestQueryTypeOfCoversTheCompatCorpus(t *testing.T) {
	file, err := compat.ReadFile("../parser/testdata/compat.tsv")
	require.NoError(t, err)
	catalog := omnianalysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"cat"}, nil },
		GetDatabase:       func(context.Context, string) (*omnianalysis.Database, error) { return nil, nil },
	}
	accepted := 0
	for _, row := range file.Rows {
		if row.Expected != compat.Accept {
			continue
		}
		parsed, err := parser.Parse(row.Statement)
		if err != nil || len(parsed.Stmts) != 1 {
			continue
		}
		accepted++
		spans, err := Engine.QuerySpans(context.Background(), omnianalysis.QuerySpanRequest{DefaultDatabase: "cat", Catalog: catalog}, []omnianalysis.QuerySpanStatement{{Text: row.Statement}})
		if !assert.NoError(t, err, row.Statement) {
			continue
		}
		assert.NotEqual(t, omnianalysis.QueryTypeUnknown, spans[0].Type, "%T is untyped: %s", parsed.Stmts[0], row.Statement)
	}
	require.NotZero(t, accepted)
}

// TestQueryTypeOfNamesEveryStatementNode fails when the parser declares a
// statement node (a type named *Stmt) that QueryTypeOf has no case for, so a
// new statement cannot fall through to Unknown unnoticed.
func TestQueryTypeOfNamesEveryStatementNode(t *testing.T) {
	fset := token.NewFileSet()
	classifier, err := goparser.ParseFile(fset, "query_type.go", nil, 0)
	require.NoError(t, err)
	cased := map[string]bool{}
	goast.Inspect(classifier, func(n goast.Node) bool {
		if fn, ok := n.(*goast.FuncDecl); ok && fn.Name.Name != "QueryTypeOf" {
			return false
		}
		if clause, ok := n.(*goast.CaseClause); ok {
			for _, expr := range clause.List {
				if star, ok := expr.(*goast.StarExpr); ok {
					if sel, ok := star.X.(*goast.SelectorExpr); ok {
						cased[sel.Sel.Name] = true
					}
				}
			}
		}
		return true
	})
	sources, err := filepath.Glob("../parser/*.go")
	require.NoError(t, err)
	statements := 0
	for _, source := range sources {
		if strings.HasSuffix(source, "_test.go") {
			continue
		}
		file, err := goparser.ParseFile(fset, source, nil, 0)
		require.NoError(t, err)
		for _, decl := range file.Decls {
			gen, ok := decl.(*goast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				name := spec.(*goast.TypeSpec).Name.Name
				if !strings.HasSuffix(name, "Stmt") {
					continue
				}
				statements++
				assert.True(t, cased[name], "QueryTypeOf has no case for parser.%s", name)
			}
		}
	}
	require.NotZero(t, statements)
}

// TestQueryTypeOfEXPLAINANALYZEWrite pins the flag that makes the editor refuse
// an EXPLAIN ANALYZE of a write: the inner type is DML and analyze is true, not
// a read-only Explain.
func TestQueryTypeOfEXPLAINANALYZEWrite(t *testing.T) {
	queryType, isAnalyze := queryTypeOfText(t, "EXPLAIN ANALYZE UPDATE users SET name = 'John'")
	require.Equal(t, omnianalysis.DML, queryType)
	require.True(t, isAnalyze)
}

// TestQueryTypeFromText pins the statement-text system-schema promotion that
// only a text entry point can apply.
func TestQueryTypeFromText(t *testing.T) {
	tests := []struct {
		statement string
		want      omnianalysis.QueryType
	}{
		{"SELECT * FROM users", omnianalysis.Select},
		{"SELECT * FROM system.runtime.nodes", omnianalysis.SelectInfoSchema},
		{"SELECT * FROM information_schema.tables", omnianalysis.SelectInfoSchema},
		{"SELECT * FROM catalog.schemas", omnianalysis.SelectInfoSchema},
		{"SELECT * FROM metadata.schemas", omnianalysis.SelectInfoSchema},
		{"EXPLAIN SELECT * FROM system.runtime.nodes", omnianalysis.SelectInfoSchema},
		{"INSERT INTO users VALUES (1)", omnianalysis.DML},
		{"", omnianalysis.QueryTypeUnknown},
		{"SELECT * FROM", omnianalysis.QueryTypeUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.statement, func(t *testing.T) {
			require.Equal(t, tt.want, queryTypeFromText(tt.statement))
		})
	}
}
