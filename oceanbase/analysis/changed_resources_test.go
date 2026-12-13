package analysis

import (
	"reflect"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oceanbase/parser"
)

func TestExtractChangedResources(t *testing.T) {
	table := func(database, name string, affectsData bool) analysis.ChangedResource {
		return analysis.ChangedResource{Database: database, Table: name, AffectsData: affectsData}
	}
	databaseOnly := func(database string) analysis.ChangedResource {
		return analysis.ChangedResource{Database: database, DatabaseOnly: true}
	}
	tests := []struct {
		statement string
		want      analysis.StatementChanges
	}{
		{"CREATE TABLE t1 (c1 INT)", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("db", "t1", false)}}},
		{"CREATE TABLE other_db.t1 LIKE t2", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("other_db", "t1", false)}}},
		{"DROP TABLE t1, other_db.t2", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("db", "t1", true), table("other_db", "t2", true)}}},
		{"TRUNCATE TABLE t", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("db", "t", true)}}},
		{"ALTER TABLE t1 ADD COLUMN c1 INT", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("db", "t1", true)}}},
		{"RENAME TABLE t1 TO t2, other_db.a TO b", analysis.StatementChanges{Resources: []analysis.ChangedResource{
			table("db", "t1", false), table("db", "t2", false), table("other_db", "a", false), table("db", "b", false),
		}}},
		{"CREATE INDEX i ON other_db.t (a)", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("other_db", "t", false)}}},
		{"DROP INDEX i ON t", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("db", "t", false)}}},
		{"LOAD DATA INFILE '/tmp/f.csv' INTO TABLE other_db.t (a, b)", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("other_db", "t", false)}}},
		{"INSERT INTO t1 (c1) VALUES (1), (5)", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("db", "t1", false)}, InsertCount: 2}},
		// INSERT ... SET inserts one row.
		{"INSERT INTO t1 SET c1 = 7", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("db", "t1", false)}, InsertCount: 1}},
		{"INSERT INTO t1 SELECT * FROM t2", analysis.StatementChanges{
			Resources:     []analysis.ChangedResource{table("db", "t1", false)},
			DMLStatements: []string{"INSERT INTO t1 SELECT * FROM t2;"},
			DMLCount:      1,
		}},
		{"  UPDATE t1 SET c1 = 5  ", analysis.StatementChanges{
			Resources:     []analysis.ChangedResource{table("db", "t1", false)},
			DMLStatements: []string{"UPDATE t1 SET c1 = 5;"},
			DMLCount:      1,
		}},
		{"UPDATE t1 JOIN other_db.t2 ON t1.a = t2.a SET t1.b = 1", analysis.StatementChanges{
			Resources:     []analysis.ChangedResource{table("db", "t1", false), table("other_db", "t2", false)},
			DMLStatements: []string{"UPDATE t1 JOIN other_db.t2 ON t1.a = t2.a SET t1.b = 1;"},
			DMLCount:      1,
		}},
		{"DELETE FROM t1 WHERE a = 1;", analysis.StatementChanges{
			Resources:     []analysis.ChangedResource{table("db", "t1", false)},
			DMLStatements: []string{"DELETE FROM t1 WHERE a = 1;"},
			DMLCount:      1,
		}},
		// A derived table names no base table.
		{"UPDATE (SELECT * FROM t) AS x SET a = 1", analysis.StatementChanges{
			DMLStatements: []string{"UPDATE (SELECT * FROM t) AS x SET a = 1;"},
			DMLCount:      1,
		}},
		{"CREATE PROCEDURE getUser(id INT) SELECT * FROM hello WHERE uid = id", analysis.StatementChanges{}},
		// A qualified non-table object records its database only.
		{"CREATE VIEW other_db.v AS SELECT 1", analysis.StatementChanges{Resources: []analysis.ChangedResource{databaseOnly("other_db")}}},
		{"CREATE MATERIALIZED VIEW other_db.mv AS SELECT 1", analysis.StatementChanges{Resources: []analysis.ChangedResource{databaseOnly("other_db")}}},
		{"CREATE MATERIALIZED VIEW LOG ON other_db.t", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("other_db", "t", false)}}},
		{"CREATE MATERIALIZED VIEW LOG ON t", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("db", "t", false)}}},
		{"ALTER VIEW other_db.v AS SELECT 1", analysis.StatementChanges{Resources: []analysis.ChangedResource{databaseOnly("other_db")}}},
		{"ALTER MATERIALIZED VIEW other_db.mv REFRESH FAST", analysis.StatementChanges{Resources: []analysis.ChangedResource{databaseOnly("other_db")}}},
		{"ALTER MATERIALIZED VIEW LOG ON other_db.t NOPARALLEL", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("other_db", "t", false)}}},
		{"DROP MATERIALIZED VIEW LOG ON other_db.t", analysis.StatementChanges{Resources: []analysis.ChangedResource{table("other_db", "t", false)}}},
		{"DROP VIEW v, other_db.v", analysis.StatementChanges{Resources: []analysis.ChangedResource{databaseOnly("other_db")}}},
		{"CREATE FUNCTION other_db.f() RETURNS INT RETURN 1", analysis.StatementChanges{Resources: []analysis.ChangedResource{databaseOnly("other_db")}}},
		{"ALTER PROCEDURE other_db.p COMMENT 'c'", analysis.StatementChanges{Resources: []analysis.ChangedResource{databaseOnly("other_db")}}},
		{"DROP PROCEDURE other_db.p", analysis.StatementChanges{Resources: []analysis.ChangedResource{databaseOnly("other_db")}}},
		{"DROP TRIGGER other_db.tr", analysis.StatementChanges{Resources: []analysis.ChangedResource{databaseOnly("other_db")}}},
		// An unqualified object falls back to the current database, so it records nothing.
		{"CREATE VIEW v AS SELECT 1", analysis.StatementChanges{}},
		// External catalog and dblink objects belong to remote namespaces, not the local database.
		{"DROP VIEW ext_cat.other_db.v", analysis.StatementChanges{}},
		{"CREATE VIEW other_db.v@remote_link AS SELECT 1", analysis.StatementChanges{}},
		// CREATE TRIGGER's name carries no qualifier in the AST.
		{"CREATE TRIGGER other_db.tr BEFORE INSERT ON other_db.t FOR EACH ROW SET NEW.a = 1", analysis.StatementChanges{}},
		{"SELECT * FROM t", analysis.StatementChanges{}},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			list, err := parser.Parse(tc.statement)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if len(list.Items) != 1 {
				t.Fatalf("got %d statements, want 1", len(list.Items))
			}
			got := extractChangedResources(list.Items[0], "db", tc.statement)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestExtractChangedResourcesNilNode(t *testing.T) {
	if got := extractChangedResources(nil, "db", ""); !reflect.DeepEqual(got, analysis.StatementChanges{}) {
		t.Errorf("got %+v, want nothing", got)
	}
}
