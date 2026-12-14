package parser

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/bytebase/omni/cassandra/ast"
)

type LocViolation struct {
	Path   string
	Start  int
	End    int
	Reason string
}

func (v LocViolation) String() string {
	return fmt.Sprintf("%s: %s (Start=%d, End=%d)", v.Path, v.Reason, v.Start, v.End)
}

type locContext struct {
	sqlLen     int
	violations *[]LocViolation
}

func CheckLocations(t *testing.T, sql string) []LocViolation {
	t.Helper()
	list, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q): %v", sql, err)
	}
	var violations []LocViolation
	ctx := &locContext{sqlLen: len(sql), violations: &violations}
	for i, item := range list.Items {
		raw := item.(*ast.RawStmt)
		path := fmt.Sprintf("stmts[%d]", i)
		parentLoc := ast.Loc{Start: raw.StmtLocation, End: raw.StmtLocation + raw.StmtLen}
		walkNodeLocs(reflect.ValueOf(raw.Stmt), path, parentLoc, ctx)
	}
	return violations
}

var locType = reflect.TypeOf(ast.Loc{})

func walkNodeLocs(v reflect.Value, path string, parentLoc ast.Loc, ctx *locContext) {
	switch v.Kind() {
	case reflect.Ptr:
		if v.IsNil() {
			return
		}
		walkNodeLocs(v.Elem(), path, parentLoc, ctx)
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		elem := v.Elem()
		typeName := elem.Type().Name()
		if elem.Kind() == reflect.Ptr {
			typeName = elem.Type().Elem().Name()
		}
		walkNodeLocs(elem, path+"("+typeName+")", parentLoc, ctx)
	case reflect.Struct:
		t := v.Type()
		locField := v.FieldByName("Loc")
		currentLoc := parentLoc
		if locField.IsValid() && locField.Type() == locType {
			loc := locField.Interface().(ast.Loc)
			if loc.Start >= 0 && loc.End >= 0 {
				if loc.End <= loc.Start {
					*ctx.violations = append(*ctx.violations, LocViolation{
						Path: path, Start: loc.Start, End: loc.End,
						Reason: "End <= Start",
					})
				}
				if loc.End > ctx.sqlLen {
					*ctx.violations = append(*ctx.violations, LocViolation{
						Path: path, Start: loc.Start, End: loc.End,
						Reason: fmt.Sprintf("End > len(sql) (%d)", ctx.sqlLen),
					})
				}
				if loc.Start > ctx.sqlLen {
					*ctx.violations = append(*ctx.violations, LocViolation{
						Path: path, Start: loc.Start, End: loc.End,
						Reason: fmt.Sprintf("Start > len(sql) (%d)", ctx.sqlLen),
					})
				}
				if parentLoc.Start >= 0 && parentLoc.End >= 0 {
					if loc.Start < parentLoc.Start {
						*ctx.violations = append(*ctx.violations, LocViolation{
							Path: path, Start: loc.Start, End: loc.End,
							Reason: fmt.Sprintf("Start < parent Start (%d)", parentLoc.Start),
						})
					}
					if loc.End > parentLoc.End {
						*ctx.violations = append(*ctx.violations, LocViolation{
							Path: path, Start: loc.Start, End: loc.End,
							Reason: fmt.Sprintf("End > parent End (%d)", parentLoc.End),
						})
					}
				}
				currentLoc = loc
			} else if (loc.Start < 0) != (loc.End < 0) {
				*ctx.violations = append(*ctx.violations, LocViolation{
					Path: path, Start: loc.Start, End: loc.End,
					Reason: "mixed unknown sentinel",
				})
			}
		}
		for i := range t.NumField() {
			field := t.Field(i)
			if !field.IsExported() || field.Name == "Loc" {
				continue
			}
			walkNodeLocs(v.Field(i), path+"."+field.Name, currentLoc, ctx)
		}
	case reflect.Slice:
		for i := range v.Len() {
			elem := v.Index(i)
			walkNodeLocs(elem, fmt.Sprintf("%s[%d]", path, i), parentLoc, ctx)
		}
	}
}

func TestCheckLocations(t *testing.T) {
	tests := []string{
		// DML
		"SELECT * FROM users",
		"SELECT DISTINCT name, age FROM ks.users WHERE id = 1 LIMIT 10 ALLOW FILTERING",
		"SELECT JSON name AS n FROM users",
		"INSERT INTO users (id, name) VALUES (1, 'Alice')",
		"INSERT INTO ks.users (id, name) VALUES (1, 'Bob') IF NOT EXISTS",
		"INSERT INTO users (id, name) VALUES (1, 'Charlie') USING TTL 86400",
		"INSERT INTO users JSON '{\"id\": 1, \"name\": \"Dave\"}'",
		"UPDATE users SET name = 'Alice' WHERE id = 1",
		"UPDATE ks.users USING TTL 3600 SET name = 'Bob' WHERE id = 2",
		"UPDATE users SET name = 'Charlie' WHERE id = 3 IF EXISTS",
		"UPDATE users SET name = 'Dave' WHERE id = 4 IF name = 'old'",
		"DELETE FROM users WHERE id = 1",
		"DELETE name FROM ks.users WHERE id = 2",
		`BEGIN BATCH
			INSERT INTO users (id, name) VALUES (1, 'Alice');
			UPDATE users SET name = 'Bob' WHERE id = 2;
			DELETE FROM users WHERE id = 3;
		APPLY BATCH`,
		"TRUNCATE users",
		"USE my_keyspace",

		// DDL
		"CREATE KEYSPACE ks WITH REPLICATION = {'class': 'SimpleStrategy', 'replication_factor': '1'}",
		"ALTER KEYSPACE ks WITH REPLICATION = {'class': 'SimpleStrategy', 'replication_factor': '3'}",
		"DROP KEYSPACE IF EXISTS ks",
		"CREATE TABLE users (id int, name text, PRIMARY KEY (id))",
		"CREATE TABLE t (id int, name text, age int, PRIMARY KEY ((id, name), age)) WITH CLUSTERING ORDER BY (age DESC)",
		"ALTER TABLE users ADD email text",
		"DROP TABLE IF EXISTS users",
		"CREATE INDEX ON users (name)",
		"DROP INDEX IF EXISTS users_name_idx",
		"CREATE TYPE address (street text, city text)",
		"ALTER TYPE address ADD zip text",
		"DROP TYPE IF EXISTS address",
		"CREATE MATERIALIZED VIEW mv AS SELECT * FROM users WHERE id IS NOT NULL PRIMARY KEY (id)",
		"CREATE MATERIALIZED VIEW mv AS SELECT col1, col2 FROM users WHERE col1 IS NOT NULL AND col2 IS NOT NULL PRIMARY KEY (col1, col2)",

		// Auth
		"GRANT SELECT ON TABLE users TO reader",
		"REVOKE ALL ON ALL KEYSPACES FROM admin",
		"LIST ALL PERMISSIONS OF admin",
		"LIST ROLES",
		"LIST ROLES OF admin NORECURSIVE",
		"CREATE ROLE myrole WITH PASSWORD = 'secret' AND LOGIN = true",
		"ALTER ROLE myrole WITH PASSWORD = 'newsecret'",
		"DROP ROLE IF EXISTS myrole",
		"LIST USERS",
		"LIST CREATE, SELECT ON ALL TABLES IN KEYSPACE ks OF r NORECURSIVE",
		"CREATE ROLE 'r' WITH ACCESS FROM CIDRS {'a', 'b'}",
		"ADD IDENTITY 'id' TO ROLE r",
		"DROP IDENTITY IF EXISTS 'id'",

		// DESCRIBE
		"DESCRIBE FULL SCHEMA",
		"DESCRIBE ONLY KEYSPACE ks WITH INTERNALS",
		"DESC TABLE ks.t",
		"DESCRIBE ks.t",

		// Grammar forms
		"CREATE KEYSPACE ks WITH replication = {'class': 'SimpleStrategy'} AND durable_writes = true AND x = KEYS",
		"CREATE INDEX ON t(a, KEYS(m)) USING 'sai' WITH OPTIONS = {'k': 'v'}",
		"CREATE INDEX ON t()",
		"CREATE AGGREGATE a(int, text) SFUNC f STYPE int",
		"CREATE TABLE t(a int PRIMARY KEY, b text MASKED WITH mask_inner(1, null), c ks.addr,)",
		"ALTER TABLE t ALTER a TYPE text",
		"ALTER TABLE t ALTER a MASKED WITH DEFAULT",
		"ALTER TABLE t ADD (a int STATIC, b frozen<list<int>>)",
		"ALTER TABLE t DROP (a, b) USING TIMESTAMP 10",
		"CREATE MATERIALIZED VIEW v AS SELECT a FROM t WHERE a = 'x' PRIMARY KEY(a)",

		// Multi-statement
		"SELECT * FROM users; INSERT INTO users (id) VALUES (1); USE ks",
	}
	for _, sql := range tests {
		t.Run(sql, func(t *testing.T) {
			violations := CheckLocations(t, sql)
			for _, v := range violations {
				t.Errorf("Loc violation: %s", v)
			}
		})
	}
}
