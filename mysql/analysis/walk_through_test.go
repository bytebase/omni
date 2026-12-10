package analysis

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/parser"
)

func TestClassifyWalkThroughStatement(t *testing.T) {
	if got := ClassifyWalkThroughStatement(nil); !reflect.DeepEqual(got, WalkThroughStatement{}) {
		t.Fatalf("ClassifyWalkThroughStatement(nil) = %+v, want zero value", got)
	}
	if got := ClassifyWalkThroughStatement((*ast.CreateTableStmt)(nil)); !reflect.DeepEqual(got, WalkThroughStatement{}) {
		t.Fatalf("ClassifyWalkThroughStatement(typed nil) = %+v, want zero value", got)
	}

	tests := []struct {
		name string
		sql  string
		want WalkThroughStatement
	}{
		{
			name: "select is other",
			sql:  "SELECT 1",
			want: WalkThroughStatement{Kind: WalkThroughStatementOther},
		},
		{
			name: "create database",
			sql:  "CREATE DATABASE db1",
			want: WalkThroughStatement{Kind: WalkThroughStatementCreateDatabase, Database: "db1"},
		},
		{
			name: "alter database",
			sql:  "ALTER DATABASE db1 CHARACTER SET utf8mb4",
			want: WalkThroughStatement{Kind: WalkThroughStatementAlterDatabase, Database: "db1"},
		},
		{
			name: "drop database",
			sql:  "DROP DATABASE db1",
			want: WalkThroughStatement{Kind: WalkThroughStatementDropDatabase, Database: "db1"},
		},
		{
			name: "create table",
			sql:  "CREATE TABLE db1.t1 (id INT)",
			want: WalkThroughStatement{
				Kind:      WalkThroughStatementCreateTable,
				TableRefs: []TableRef{{Schema: "db1", Name: "t1"}},
			},
		},
		{
			name: "create table if not exists",
			sql:  "CREATE TABLE IF NOT EXISTS t1 (id INT)",
			want: WalkThroughStatement{
				Kind:        WalkThroughStatementCreateTable,
				IfNotExists: true,
				TableRefs:   []TableRef{{Name: "t1"}},
			},
		},
		{
			name: "create table as select",
			sql:  "CREATE TABLE IF NOT EXISTS db1.t2 AS SELECT * FROM t1",
			want: WalkThroughStatement{
				Kind:        WalkThroughStatementCreateTable,
				IfNotExists: true,
				IsCTAS:      true,
				TableRefs:   []TableRef{{Schema: "db1", Name: "t2"}},
			},
		},
		{
			name: "alter table add column",
			sql:  "ALTER TABLE db1.t1 ADD COLUMN c INT",
			want: WalkThroughStatement{
				Kind:      WalkThroughStatementTableRefCheck,
				TableRefs: []TableRef{{Schema: "db1", Name: "t1"}},
			},
		},
		{
			name: "alter table rename",
			sql:  "ALTER TABLE db1.t1 RENAME TO db2.t2",
			want: WalkThroughStatement{
				Kind:      WalkThroughStatementTableRefCheck,
				TableRefs: []TableRef{{Schema: "db1", Name: "t1"}},
				RenamePairs: []RenamePair{
					{Old: TableRef{Schema: "db1", Name: "t1"}, New: TableRef{Schema: "db2", Name: "t2"}},
				},
			},
		},
		{
			name: "drop table multiple",
			sql:  "DROP TABLE t1, db2.t2",
			want: WalkThroughStatement{
				Kind:      WalkThroughStatementDropTable,
				TableRefs: []TableRef{{Name: "t1"}, {Schema: "db2", Name: "t2"}},
			},
		},
		{
			name: "create index",
			sql:  "CREATE INDEX idx ON db1.t1 (id)",
			want: WalkThroughStatement{
				Kind:      WalkThroughStatementTableRefCheck,
				TableRefs: []TableRef{{Schema: "db1", Name: "t1"}},
			},
		},
		{
			name: "drop index",
			sql:  "DROP INDEX idx ON db1.t1",
			want: WalkThroughStatement{
				Kind:      WalkThroughStatementTableRefCheck,
				TableRefs: []TableRef{{Schema: "db1", Name: "t1"}},
			},
		},
		{
			name: "truncate table",
			sql:  "TRUNCATE TABLE db1.t1",
			want: WalkThroughStatement{
				Kind:      WalkThroughStatementTableRefCheck,
				TableRefs: []TableRef{{Schema: "db1", Name: "t1"}},
			},
		},
		{
			name: "rename table multi-pair",
			sql:  "RENAME TABLE t1 TO db2.t2, db1.a TO db3.b",
			want: WalkThroughStatement{
				Kind:      WalkThroughStatementRenameTable,
				TableRefs: []TableRef{{Name: "t1"}, {Schema: "db1", Name: "a"}},
				RenamePairs: []RenamePair{
					{Old: TableRef{Name: "t1"}, New: TableRef{Schema: "db2", Name: "t2"}},
					{Old: TableRef{Schema: "db1", Name: "a"}, New: TableRef{Schema: "db3", Name: "b"}},
				},
			},
		},
		{
			name: "create view",
			sql:  "CREATE VIEW db1.v1 AS SELECT 1",
			want: WalkThroughStatement{
				Kind:      WalkThroughStatementTableRefCheck,
				TableRefs: []TableRef{{Schema: "db1", Name: "v1"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, err := parser.Parse(tt.sql)
			if err != nil {
				t.Fatalf("parser.Parse(%q) error = %v", tt.sql, err)
			}
			if list == nil || len(list.Items) != 1 {
				t.Fatalf("parser.Parse(%q) returned %d statements, want 1", tt.sql, len(list.Items))
			}
			got := ClassifyWalkThroughStatement(list.Items[0])
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ClassifyWalkThroughStatement(%q) =\n%+v\nwant:\n%+v", tt.sql, got, tt.want)
			}
		})
	}
}

func TestIsCreateTableAs(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want bool
	}{
		{name: "ctas with AS", sql: "CREATE TABLE t2 AS SELECT * FROM t1;", want: true},
		{name: "ctas without AS", sql: "CREATE TABLE t2 (b INT) SELECT a FROM t1;", want: true},
		{name: "ctas temporary if not exists", sql: "CREATE TEMPORARY TABLE IF NOT EXISTS db.t2 AS SELECT 1;", want: true},
		{name: "ctas values row", sql: "CREATE TABLE tvx SELECT x, z FROM (VALUES ROW(1,3,5), ROW(2,4,6)) AS v(x,y,z);", want: true},
		{name: "ctas as table", sql: "CREATE TABLE t2 AS TABLE t1;", want: true},
		{name: "ctas bare table", sql: "CREATE TABLE t2 TABLE t1;", want: true},
		{name: "ctas parenthesized table", sql: "CREATE TABLE t2 (TABLE t1);", want: true},
		{name: "ctas as values row", sql: "CREATE TABLE t2 AS VALUES ROW(1, 2);", want: true},
		{name: "ctas parenthesized values row", sql: "CREATE TABLE t2 (a INT) ((VALUES ROW(1)));", want: true},
		{name: "ctas parenthesized cte table", sql: "CREATE TABLE t2 (WITH cte AS (VALUES ROW(1)) TABLE cte);", want: true},
		{name: "ctas with comments", sql: "-- lead\nCREATE /* mid */ TEMPORARY # hash\nTABLE t2 AS SELECT 1", want: true},
		{name: "ctas lowercase", sql: "create table t2 select 1", want: true},
		{name: "ctas executable comment", sql: "CREATE TABLE t2 /*!50000 SELECT 1 */", want: true},
		{name: "regular create table", sql: "CREATE TABLE t1 (id INT);", want: false},
		{name: "partitioned table with VALUES LESS THAN", sql: "CREATE TABLE t1 (id INT) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10));", want: false},
		{name: "partitioned table with VALUES IN", sql: "CREATE TABLE t1 (id INT) PARTITION BY LIST (id) (PARTITION p0 VALUES IN (1, 2));", want: false},
		{name: "create table with tablespace", sql: "CREATE TABLE t1 (id INT) TABLESPACE ts1;", want: false},
		{name: "create table fulltext with parser", sql: "CREATE TABLE t1 (body TEXT, FULLTEXT INDEX ft (body) WITH PARSER ngram);", want: false},
		{name: "select in single-quoted default", sql: "CREATE TABLE t1 (a VARCHAR(20) DEFAULT 'SELECT');", want: false},
		{name: "select in escaped single quote", sql: `CREATE TABLE t1 (a VARCHAR(20) DEFAULT 'it\'s SELECT');`, want: false},
		{name: "select in double-quoted comment", sql: `CREATE TABLE t1 (a INT COMMENT "SELECT 1");`, want: false},
		{name: "select in backtick identifier", sql: "CREATE TABLE t1 (`select` INT);", want: false},
		{name: "select in comments", sql: "CREATE TABLE t1 (a INT) /* SELECT */ -- SELECT\n# SELECT", want: false},
		{name: "dot-qualified select table name", sql: "CREATE TABLE db.select (a INT);", want: false},
		{name: "select-qualified schema name", sql: "CREATE TABLE select.t1 (a INT);", want: false},
		{name: "select in next statement after semicolon", sql: "CREATE TABLE t1 (a INT); SELECT 1;", want: false},
		{name: "create view as select", sql: "CREATE VIEW v1 AS SELECT 1;", want: false},
		{name: "plain select", sql: "SELECT 1;", want: false},
		{name: "empty", sql: "", want: false},
		{name: "comment only", sql: "-- CREATE TABLE t AS SELECT 1", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsCreateTableAs(tt.sql); got != tt.want {
				t.Errorf("IsCreateTableAs(%q) = %v, want %v", tt.sql, got, tt.want)
			}
		})
	}
}

func mysqlWalkThroughDatabase(caseSensitive bool) *analysis.Database {
	return &analysis.Database{
		Name: "test",
		Metadata: &metadata.DatabaseSchemaMetadata{Name: "test", Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "t1", Columns: []*metadata.ColumnMetadata{{Name: "a", Type: "int", Nullable: true}}}},
		}}},
		ObjectCaseSensitive: caseSensitive,
	}
}

func walkThroughMySQL(t *testing.T, database *analysis.Database, script string) analysis.WalkThroughResult {
	t.Helper()
	statements, err := Engine.Parse(script)
	if err != nil {
		t.Fatalf("Parse(%q): %v", script, err)
	}
	return Engine.WalkThrough(context.Background(), analysis.WalkThroughRequest{Database: database, Script: script}, statements)
}

func TestEngineWalkThroughFindings(t *testing.T) {
	warning := func(code analysis.WalkThroughCode, content string, statement int) *analysis.WalkThroughFinding {
		return &analysis.WalkThroughFinding{Code: code, Title: content, Content: content, Statement: statement}
	}
	failure := func(code analysis.WalkThroughCode, content string, line int) *analysis.WalkThroughFinding {
		return &analysis.WalkThroughFinding{Code: code, Error: true, Title: content, Content: content, Statement: -1, Start: analysis.Position{Line: line}}
	}
	tests := []struct {
		name   string
		script string
		want   *analysis.WalkThroughFinding
	}{
		{"another database", "CREATE TABLE t2 (a INT);\nCREATE DATABASE other;", warning(analysis.WalkThroughNotCurrentDatabase, "Database `other` is not the current database `test`", 1)},
		{"a precheck before a later catalog error", "CREATE DATABASE other;\nDROP TABLE missing;", warning(analysis.WalkThroughNotCurrentDatabase, "Database `other` is not the current database `test`", 0)},
		{"a catalog error over a precheck on one statement", "ALTER TABLE other.t1 ADD COLUMN b INT;", failure(analysis.WalkThroughNotCurrentDatabase, "Database `other` is not the current database `test`", 1)},
		{"the current database dropped", "-- c\nDROP DATABASE TEST;", warning(analysis.WalkThroughDatabaseIsDeleted, "Database `TEST` is deleted", 0)},
		{"a catalog error by its line", "CREATE TABLE t2 (a INT);\nDROP TABLE missing;", failure(analysis.WalkThroughTableNotExists, "Table `missing` does not exist", 2)},
		{"an earlier catalog error before a later precheck", "DROP TABLE missing; CREATE DATABASE other;", failure(analysis.WalkThroughTableNotExists, "Table `missing` does not exist", 1)},
		{"an error over a warning on one statement", "CREATE TABLE t1 AS SELECT 1;", failure(analysis.WalkThroughTableExists, "Table `t1` already exists", 1)},
		{"a blob default", "CREATE TABLE t2 (a BLOB DEFAULT 'x');", failure(analysis.WalkThroughInvalidColumnDefault, "BLOB, TEXT, GEOMETRY or JSON column `a` can't have a default value", 1)},
		{"a null default", "CREATE TABLE t2 (a INT NOT NULL DEFAULT NULL);", failure(analysis.WalkThroughInvalidColumnDefault, "Invalid default value for column `a`", 1)},
		{"two auto columns", "CREATE TABLE t2 (a INT AUTO_INCREMENT, b INT AUTO_INCREMENT);", failure(analysis.WalkThroughAutoIncrementExists, "Incorrect table definition; there can be only one auto column and it must be defined as a key", 1)},
		{"ON UPDATE of an int", "CREATE TABLE t2 (a INT ON UPDATE NOW());", failure(analysis.WalkThroughOnUpdateColumnNotDatetimeOrTimestamp, "Invalid ON UPDATE clause for 'a' column", 1)},
		{"a nullable spatial key", "CREATE TABLE t2 (a GEOMETRY); CREATE SPATIAL INDEX s ON t2 (a);", failure(analysis.WalkThroughSpatialIndexKeyNullable, "All parts of a SPATIAL index must be NOT NULL", 1)},
		{"an unmapped error", "CREATE TABLE t2 (a INT, KEY k (nope));", failure(analysis.WalkThroughDDLSimulationFailed, "Key column 'nope' doesn't exist in table", 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := walkThroughMySQL(t, mysqlWalkThroughDatabase(false), tt.script)
			if got.Database != nil || !reflect.DeepEqual(got.Finding, tt.want) {
				t.Fatalf("WalkThrough = %+v, %+v; want finding %+v", got.Database, got.Finding, tt.want)
			}
		})
	}
}

func TestEngineWalkThroughPlacesCreateTableAsByItsSegment(t *testing.T) {
	script := "CREATE TABLE t2 (a INT);\n  /* 日本 */ CREATE TABLE t3 AS SELECT 1;"
	got := walkThroughMySQL(t, mysqlWalkThroughDatabase(true), script)
	want := &analysis.WalkThroughFinding{
		Code:      analysis.WalkThroughCreateTableAs,
		Title:     `CREATE TABLE AS statement is used in "/* 日本 */ CREATE TABLE t3 AS SELECT 1;"`,
		Content:   `CREATE TABLE AS statement is used in "/* 日本 */ CREATE TABLE t3 AS SELECT 1;"`,
		Statement: -1,
		Start:     analysis.Position{Line: 1, Column: 25},
	}
	if !reflect.DeepEqual(got.Finding, want) {
		t.Fatalf("finding = %+v, want %+v", got.Finding, want)
	}
}

func TestEngineWalkThroughReturnsTheSchemaAfter(t *testing.T) {
	if got := walkThroughMySQL(t, mysqlWalkThroughDatabase(false), " \n"); got.Database != nil || got.Finding != nil {
		t.Fatalf("blank script = %+v", got)
	}
	got := walkThroughMySQL(t, mysqlWalkThroughDatabase(false), "CREATE TABLE IF NOT EXISTS T1 AS SELECT 1; CREATE TABLE t2 (a INT); RENAME TABLE t1 TO other.t1;")
	if got.Finding != nil || got.Database == nil {
		t.Fatalf("WalkThrough = %+v", got)
	}
	if got.Database.Name != "test" || !got.Database.ObjectCaseSensitive {
		t.Fatalf("database = %q, case-sensitive %v", got.Database.Name, got.Database.ObjectCaseSensitive)
	}
	var tables []string
	for _, table := range got.Database.Metadata.GetSchemas()[0].GetTables() {
		tables = append(tables, table.GetName())
	}
	if !reflect.DeepEqual(tables, []string{"t2"}) {
		t.Fatalf("tables = %v, want [t2]", tables)
	}
}

func TestWalkThroughStatementKindString(t *testing.T) {
	tests := []struct {
		kind WalkThroughStatementKind
		want string
	}{
		{WalkThroughStatementOther, "OTHER"},
		{WalkThroughStatementCreateDatabase, "CREATE_DATABASE"},
		{WalkThroughStatementAlterDatabase, "ALTER_DATABASE"},
		{WalkThroughStatementDropDatabase, "DROP_DATABASE"},
		{WalkThroughStatementCreateTable, "CREATE_TABLE"},
		{WalkThroughStatementDropTable, "DROP_TABLE"},
		{WalkThroughStatementTableRefCheck, "TABLE_REF_CHECK"},
		{WalkThroughStatementRenameTable, "RENAME_TABLE"},
		{WalkThroughStatementKind(99), "OTHER"},
	}

	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("WalkThroughStatementKind(%d).String() = %q, want %q", tt.kind, got, tt.want)
		}
	}
}

// fakeSimulationCatalog accepts every statement unless told to fail.
type fakeSimulationCatalog struct {
	loadErr, runErr error
	scripts         *[]string
}

func (c fakeSimulationCatalog) Load(context.Context, *metadata.DatabaseSchemaMetadata) error {
	return c.loadErr
}

func (c fakeSimulationCatalog) Run(script string) ([]catalogResult, error) {
	*c.scripts = append(*c.scripts, script)
	if c.runErr != nil && len(*c.scripts) > 1 {
		return nil, c.runErr
	}
	return nil, nil
}

func (fakeSimulationCatalog) DatabaseMetadata(database string) *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{Name: database}
}

func TestWalkThroughWithAFakeCatalog(t *testing.T) {
	database := &analysis.Database{Name: "test", Metadata: &metadata.DatabaseSchemaMetadata{Name: "test"}}
	run := func(c fakeSimulationCatalog, script string) analysis.WalkThroughResult {
		t.Helper()
		statements, err := Engine.Parse(script)
		if err != nil {
			t.Fatalf("Parse(%q): %v", script, err)
		}
		w := walkThroughSimulation{newCatalog: func() simulationCatalog { return c }}
		return w.walkThrough(context.Background(), analysis.WalkThroughRequest{Database: database, Script: script}, statements)
	}

	var scripts []string
	script := "RENAME TABLE t TO `b``x`.t; RENAME TABLE u TO `b``x`.u;"
	got := run(fakeSimulationCatalog{scripts: &scripts}, script)
	if got.Finding != nil || got.Database == nil || got.Database.Name != "test" || !got.Database.ObjectCaseSensitive {
		t.Fatalf("renames = %+v", got)
	}
	if want := []string{"SET foreign_key_checks = 0;\nCREATE DATABASE IF NOT EXISTS `b``x`;", script}; !reflect.DeepEqual(scripts, want) {
		t.Fatalf("scripts = %q, want %q", scripts, want)
	}

	// A table an earlier statement created does not excuse a later
	// CREATE TABLE IF NOT EXISTS ... AS.
	scripts = nil
	got = run(fakeSimulationCatalog{scripts: &scripts}, "CREATE TABLE t (id INT); CREATE TABLE IF NOT EXISTS t AS SELECT 1;")
	if got.Finding == nil || got.Finding.Code != analysis.WalkThroughCreateTableAs {
		t.Fatalf("created then CTAS = %+v", got.Finding)
	}

	// A failure of the whole script sorts after a precheck.
	scripts = nil
	got = run(fakeSimulationCatalog{scripts: &scripts, runErr: errors.New("boom")}, "CREATE TABLE IF NOT EXISTS t AS SELECT 1;")
	if got.Finding == nil || got.Finding.Code != analysis.WalkThroughCreateTableAs {
		t.Fatalf("precheck and script failure = %+v", got.Finding)
	}
	scripts = nil
	got = run(fakeSimulationCatalog{scripts: &scripts, runErr: errors.New("boom")}, "SELECT 1;")
	if want := (&analysis.WalkThroughFinding{Code: analysis.WalkThroughDDLSimulationFailed, Error: true, Title: "boom", Content: "boom", Statement: -1}); !reflect.DeepEqual(got.Finding, want) {
		t.Fatalf("script failure = %+v, want %+v", got.Finding, want)
	}

	scripts = nil
	got = run(fakeSimulationCatalog{scripts: &scripts, loadErr: errors.New("bad schema")}, "SELECT 1;")
	if want := (&analysis.WalkThroughFinding{Code: analysis.WalkThroughDDLSimulationFailed, Error: true, Title: "Failed to load schema", Content: "bad schema", Statement: -1}); !reflect.DeepEqual(got.Finding, want) {
		t.Fatalf("load failure = %+v, want %+v", got.Finding, want)
	}
}
