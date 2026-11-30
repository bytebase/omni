package parser

import (
	"errors"
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/mssql/ast"
)

// Each refusal is SQL Server 2022's (Msg 111 or 156), measured. Parse accepts
// a statement after another that must begin its batch, as a desired-state
// script holds them.
func TestParseScriptHoldsABatchToWhereEachStatementStands(t *testing.T) {
	notFirst := func(name string) string { return "'" + name + "' must be the first statement in a query batch." }
	for _, tc := range []struct {
		sql, message, at string
		code             int
	}{
		{"SELECT 1\nCREATE VIEW v AS SELECT 1 AS a", notFirst("CREATE VIEW"), "CREATE", 111},
		{"EXEC p;\nALTER VIEW v AS SELECT 1 AS a", notFirst("ALTER VIEW"), "ALTER", 111},
		{"SELECT 1\nCREATE OR ALTER VIEW v AS SELECT 1 AS a", notFirst("CREATE VIEW"), "CREATE", 111},
		{"SELECT 1;CREATE PROC p AS SELECT 1", notFirst("CREATE/ALTER PROCEDURE"), "CREATE", 111},
		{"SELECT 1\nALTER FUNCTION f() RETURNS INT AS BEGIN RETURN 1 END", notFirst("ALTER FUNCTION"), "ALTER", 111},
		{"SELECT 1\nCREATE TRIGGER t ON DATABASE FOR CREATE_TABLE AS SELECT 1", notFirst("CREATE TRIGGER"), "CREATE TRIGGER", 111},
		{"DECLARE @a INT\nCREATE SCHEMA s", notFirst("CREATE SCHEMA"), "CREATE", 111},
		{"SELECT 1\nCREATE DEFAULT d AS 1", notFirst("CREATE DEFAULT"), "CREATE", 111},
		{"SELECT 1\nCREATE RULE r AS @x > 1", notFirst("CREATE RULE"), "CREATE", 111},
		{"CREATE VIEW v AS SELECT 1 AS a\n;\nSELECT 1", `syntax error at or near "SELECT"`, "SELECT 1", 0},
		{"CREATE SCHEMA s;\nCREATE TABLE t (a INT)", `syntax error at or near "CREATE"`, "CREATE", 0},
		{"CREATE FUNCTION f() RETURNS TABLE AS RETURN SELECT 1 AS a\nSELECT 1", `syntax error at or near "SELECT"`, "SELECT 1", 0},
		{"CREATE PROCEDURE p AS EXTERNAL NAME a.b.c\nSELECT 1", `syntax error at or near "SELECT"`, "SELECT", 0},
		{"CREATE DEFAULT d AS 1;\nCREATE RULE r AS @x > 1", `syntax error at or near "CREATE"`, "CREATE RULE", 0},
		{"CREATE PROCEDURE p AS SELECT 1\nCREATE PROCEDURE q AS SELECT 1", `syntax error at or near "PROCEDURE"`, "PROCEDURE q", 0},
		{"CREATE OR ALTER PROCEDURE p AS SELECT 1\nCREATE OR ALTER VIEW v AS SELECT 1 AS a", `syntax error at or near "OR"`, "OR ALTER VIEW", 0},
		{"CREATE TRIGGER t ON DATABASE FOR CREATE_TABLE AS SELECT 1\nCREATE SCHEMA s", `syntax error at or near "SCHEMA"`, "SCHEMA", 0},
		{"p\nCREATE VIEW v AS SELECT 1 AS a", `syntax error at or near "VIEW"`, "VIEW", 0},
		{"p;\nCREATE OR ALTER PROCEDURE q AS SELECT 1", `syntax error at or near "OR"`, "OR", 0},
		{"p\nCREATE TABLE t (a INT)\nCREATE VIEW v AS SELECT 1 AS a", notFirst("CREATE VIEW"), "CREATE VIEW", 111},
	} {
		if _, err := Parse(tc.sql); err != nil {
			t.Errorf("Parse(%q) = %v", tc.sql, err)
		}
		at := strings.LastIndex(tc.sql, tc.at)
		_, err := ParseScript(tc.sql)
		var parseErr *ParseError
		if !errors.As(err, &parseErr) || parseErr.Message != tc.message || parseErr.Position != at || parseErr.Code != tc.code {
			t.Errorf("ParseScript(%q) = %#v, want %q at %d", tc.sql, err, tc.message, at)
		}
	}
}

// SQL Server refuses such a statement inside another (Msg 156, measured).
func TestParseRefusesABatchStatementInsideAnother(t *testing.T) {
	for sql, near := range map[string]string{
		"IF 1 = 1 CREATE VIEW v AS SELECT 1 AS a":                        "VIEW",
		"BEGIN CREATE VIEW v AS SELECT 1 AS a END":                       "VIEW",
		"IF 1 = 1 CREATE OR ALTER VIEW v AS SELECT 1 AS a":               "OR",
		"WHILE 1 = 0 CREATE SCHEMA s":                                    "SCHEMA",
		"CREATE PROCEDURE p AS BEGIN CREATE VIEW v AS SELECT 1 AS a END": "VIEW",
	} {
		_, err := Parse(sql)
		var parseErr *ParseError
		if !errors.As(err, &parseErr) || parseErr.Position != strings.Index(sql, near) {
			t.Errorf("Parse(%q) = %#v, want an error at %q", sql, err, near)
		}
	}
}

// SQL Server refuses a statement cut short after words that begin one (Msg
// 102 or 156, measured).
func TestParseRefusesAStatementCutShort(t *testing.T) {
	for sql, at := range map[string]int{
		"ALTER":                       5,
		"ALTER RESOURCE":              14,
		"ALTER DATABASE SCOPED":       21,
		"DROP SERVER":                 11,
		"SELECT 1;\nALTER":            15,
		"CREATE PROCEDURE p AS ALTER": 27,
		"IF 1 = 1 ALTER RESOURCE":     23,
		"BEGIN ALTER RESOURCE END":    21,
	} {
		_, err := Parse(sql)
		var parseErr *ParseError
		if !errors.As(err, &parseErr) || parseErr.Position != at {
			t.Errorf("Parse(%q) = %#v, want an error at %d", sql, err, at)
		}
	}
}

func TestParseScriptAcceptsWhatSQLServerDoes(t *testing.T) {
	for _, sql := range []string{
		";CREATE VIEW v AS SELECT 1 AS a",
		"/* c */ -- x\n  CREATE VIEW v AS SELECT 1 AS a;;",
		"CREATE SCHEMA s CREATE VIEW v AS SELECT 1 AS a",
		"CREATE PROCEDURE p AS SELECT 1\nRETURN 1",
		"CREATE TRIGGER t ON a AFTER INSERT AS SELECT 1\nSELECT 2",
		"SELECT 1\nGO\nCREATE VIEW v AS SELECT 1 AS a\nGO\nCREATE VIEW w AS SELECT 1 AS a",
		"SELECT 1\nCREATE TABLE t (a INT)\nCREATE SEQUENCE s\nALTER SCHEMA s TRANSFER a",
	} {
		if _, err := ParseScript(sql); err != nil {
			t.Errorf("ParseScript(%q) = %v", sql, err)
		}
	}
}

// A segment of a script ends with GO used as a name when the line goes on in
// the script; it begins a procedure's body when the batch is one.
func TestParseStatementReadsAStatementAsItsBatchDoes(t *testing.T) {
	list, err := ParseStatement("SELECT 1\nGO")
	if err != nil || len(list.Items) != 1 || list.Items[0].(*nodes.SelectStmt).TargetList.Items[0].(*nodes.ResTarget).Name != "GO" {
		t.Fatalf("ParseStatement = %v, %v", list, err)
	}
	list, err = ParseStatement("\nRETURN 1")
	if err != nil || len(list.Items) != 1 || nodes.NodeLoc(list.Items[0]) != (nodes.Loc{Start: 1, End: 9}) {
		t.Fatalf("ParseStatement = %v, %v", list, err)
	}
}
