package ddlcorpus

import "testing"

func TestNeedsTwin(t *testing.T) {
	for sql, want := range map[string]bool{
		"ALTER TABLE dbo.plain ADD z INT":                                     false,
		"ALTER TABLE dbo.plain ADD z INT ALTER TABLE dbo.plain DROP COLUMN a": true,
		"ALTER TABLE dbo.plain ALTER COLUMN a BIGINT WITH (ONLINE = ON)":      true,
		"ALTER TABLE dbo.plain ADD [online] INT":                              false,
		"ALTER INDEX ix ON dbo.plain PAUSE":                                   true,
		"ALTER INDEX ix ON dbo.plain REBUILD":                                 false,
		"ALTER DATABASE CURRENT SET RECOVERY SIMPLE":                          true,
		"CREATE TABLE dbo.t_new (id INT) WITH (MEMORY_OPTIMIZED = ON)":        true,
		"CREATE VECTOR INDEX vi ON dbo.js (ve) WITH (METRIC = 'cosine')":      true,
		"CREATE SCHEMA s":                                                        false,
		"CREATE SCHEMA s CREATE TABLE t (id INT)":                                true,
		"DROP TABLE dbo.plain":                                                   false,
		"DROP TABLE dbo.plain, dbo.par":                                          true,
		"DROP INDEX ix ON dbo.plain WITH (MAXDOP = 1, MOVE_TO = ps(id))":         false,
		"SELECT id INTO dbo.t_new FROM dbo.plain":                                true,
		"WITH q AS (SELECT id FROM dbo.plain) SELECT id INTO dbo.t_new FROM q":   true,
		"SELECT id INTO other.dbo.t_new FROM dbo.plain":                          false,
		"CREATE TABLE dbo.t_new WITH (HEAP) AS SELECT id FROM dbo.plain":         true,
		"CREATE VIEW dbo.v_new AS SELECT id FROM dbo.plain":                      false,
		"CREATE PROCEDURE dbo.p_new AS SELECT id INTO dbo.t_new FROM dbo.plain;": false,
	} {
		if got := NeedsTwin(sql); got != want {
			t.Errorf("NeedsTwin(%q) = %v", sql, got)
		}
	}
}
