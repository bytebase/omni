package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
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
			nodes, err := parseNodes(tt.statement)
			require.NoError(t, err)
			var got []analysis.StatementType
			for _, node := range nodes {
				statementType := statementTypeOf(node)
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
	nodes, err := parseNodes(statement)
	require.NoError(t, err)
	require.Len(t, nodes, 3)
	require.Equal(t, analysis.CreateTable, statementTypeOf(nodes[0]))
	require.Equal(t, analysis.DropTable, statementTypeOf(nodes[1]))
	require.Equal(t, analysis.Insert, statementTypeOf(nodes[2]))
}

func TestEngineStatementTypes(t *testing.T) {
	nodes, err := parseNodes("CREATE TABLE t (a INT); SELECT 1;")
	require.NoError(t, err)
	var got [][]analysis.StatementType
	for _, node := range nodes {
		got = append(got, Engine.StatementTypes(analysis.ParsedStatement{Node: node}))
	}
	require.Equal(t, [][]analysis.StatementType{{analysis.CreateTable}, nil}, got)
	require.Nil(t, Engine.StatementTypes(analysis.ParsedStatement{}))
}
