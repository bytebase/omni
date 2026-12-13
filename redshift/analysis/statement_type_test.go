package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift"
)

func TestGetStatementTypes(t *testing.T) {
	tests := []struct {
		name      string
		statement string
		want      []analysis.StatementType
	}{
		{
			name:      "create table",
			statement: "CREATE TABLE t1 (id INT);",
			want: []analysis.StatementType{
				analysis.CreateTable,
			},
		},
		{
			name:      "create table as select",
			statement: "CREATE TABLE t1 AS SELECT 1;",
			want: []analysis.StatementType{
				analysis.CreateTable,
			},
		},
		{
			name:      "create view",
			statement: "CREATE VIEW v1 AS SELECT 1;",
			want: []analysis.StatementType{
				analysis.CreateView,
			},
		},
		{
			name:      "create materialized view",
			statement: "CREATE MATERIALIZED VIEW mv1 AS SELECT 1;",
			want: []analysis.StatementType{
				analysis.CreateView,
			},
		},
		{
			name:      "create index",
			statement: "CREATE INDEX idx_t1_id ON t1(id);",
			want: []analysis.StatementType{
				analysis.CreateIndex,
			},
		},
		{
			name:      "create sequence",
			statement: "CREATE SEQUENCE seq1;",
			want: []analysis.StatementType{
				analysis.CreateSequence,
			},
		},
		{
			name:      "create schema",
			statement: "CREATE SCHEMA s1;",
			want: []analysis.StatementType{
				analysis.CreateSchema,
			},
		},
		{
			name:      "create database",
			statement: "CREATE DATABASE db1;",
			want: []analysis.StatementType{
				analysis.CreateDatabase,
			},
		},
		{
			name:      "drop table",
			statement: "DROP TABLE t1;",
			want: []analysis.StatementType{
				analysis.DropTable,
			},
		},
		{
			name:      "drop view",
			statement: "DROP VIEW v1;",
			want: []analysis.StatementType{
				analysis.DropView,
			},
		},
		{
			name:      "drop materialized view",
			statement: "DROP MATERIALIZED VIEW mv1;",
			want: []analysis.StatementType{
				analysis.DropTable,
			},
		},
		{
			name:      "drop schema",
			statement: "DROP SCHEMA s1;",
			want: []analysis.StatementType{
				analysis.DropSchema,
			},
		},
		{
			name:      "alter table",
			statement: "ALTER TABLE t1 ADD COLUMN name TEXT;",
			want: []analysis.StatementType{
				analysis.AlterTable,
			},
		},
		{
			name:      "alter datashare",
			statement: "ALTER DATASHARE salesshare ADD SCHEMA public;",
			want:      []analysis.StatementType{},
		},
		{
			name:      "insert update delete",
			statement: "INSERT INTO t1 VALUES (1); UPDATE t1 SET id = 2; DELETE FROM t1;",
			want: []analysis.StatementType{
				analysis.Insert,
				analysis.Update,
				analysis.Delete,
			},
		},
		{
			name:      "merge",
			statement: "MERGE INTO t1 USING t2 ON t1.id = t2.id WHEN MATCHED THEN DELETE;",
			want: []analysis.StatementType{
				analysis.Merge,
			},
		},
		{
			name:      "truncate table",
			statement: "TRUNCATE TABLE t1;",
			want: []analysis.StatementType{
				analysis.Truncate,
			},
		},
		{
			name:      "comment",
			statement: "COMMENT ON TABLE t1 IS 'hello';",
			want: []analysis.StatementType{
				analysis.Comment,
			},
		},
		{
			name:      "call procedure",
			statement: "CALL archive_orders(30);",
			want: []analysis.StatementType{
				analysis.Execute,
			},
		},
		{
			name:      "execute prepared statement",
			statement: "EXECUTE purge_stmt(30);",
			want: []analysis.StatementType{
				analysis.Execute,
			},
		},
		{
			name:      "prepare",
			statement: "PREPARE purge_stmt(int) AS DELETE FROM t1 WHERE id = $1;",
			want:      []analysis.StatementType{},
		},
		{
			name:      "do block",
			statement: "DO $$ BEGIN DELETE FROM t1; END $$;",
			want:      []analysis.StatementType{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmts, err := redshift.Parse(tt.statement)
			require.NoError(t, err)
			var got []analysis.StatementType
			for _, stmt := range stmts {
				if stmt.Empty() {
					continue
				}
				statementType := StatementTypeOf(stmt.AST)
				if statementType == analysis.StatementTypeUnspecified {
					continue
				}
				got = append(got, statementType)
			}
			require.ElementsMatch(t, tt.want, got)
		})
	}
}

func TestStatementTypeOfEveryStatement(t *testing.T) {
	statement := `CREATE TABLE t1 (id INT);
DROP TABLE t2;
INSERT INTO t1 VALUES (1);`
	stmts, err := redshift.Parse(statement)
	require.NoError(t, err)
	require.Len(t, stmts, 3)
	require.Equal(t, analysis.CreateTable, StatementTypeOf(stmts[0].AST))
	require.Equal(t, analysis.DropTable, StatementTypeOf(stmts[1].AST))
	require.Equal(t, analysis.Insert, StatementTypeOf(stmts[2].AST))
}

func TestEngineStatementTypes(t *testing.T) {
	parsed, err := redshift.Parse("CREATE TABLE t (a INT); SELECT 1;")
	require.NoError(t, err)
	var got [][]analysis.StatementType
	for _, statement := range parsed {
		got = append(got, Engine.StatementTypes(analysis.ParsedStatement{Node: statement.AST}))
	}
	require.Equal(t, [][]analysis.StatementType{{analysis.CreateTable}, nil}, got)
	require.Nil(t, Engine.StatementTypes(analysis.ParsedStatement{}))
}
