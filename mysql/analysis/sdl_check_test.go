package analysis

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/catalog"
	"github.com/bytebase/omni/v1review/code"
)

func TestCheckSDL(t *testing.T) {
	// A program of an ANSI_QUOTES sql_mode is framed in SET sql_mode statements.
	framed, err := catalog.DatabaseDefinition(&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables:     []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}}},
		Procedures: []*metadata.ProcedureMetadata{{Name: "p", Definition: "CREATE PROCEDURE \"p\"()\nBEGIN SELECT \"id\" FROM \"t\"; END", SqlMode: "ANSI_QUOTES"}},
	}}}, catalog.DefinitionOptions{SDLFormat: true})
	if err != nil || !strings.Contains(framed, "SET sql_mode = 'ANSI_QUOTES'") {
		t.Fatalf("SDL = %q, %v", framed, err)
	}
	for _, tc := range []struct {
		sql  string
		want []string
		line int
	}{
		{sql: framed},
		{sql: "CREATE TABLE t (id INT); CREATE INDEX i ON t (id); CREATE VIEW v AS SELECT 1; CREATE FUNCTION f() RETURNS INT RETURN 1; CREATE PROCEDURE p() BEGIN END; CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET @a = 1; CREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SELECT 1;"},
		{sql: "CREATE TABLE t (id INT);\nDROP\nTABLE old;\n", want: []string{"DROP_TABLE"}, line: 3},
		// A statement the classifier does not name is refused too.
		{sql: "CREATE TABLE t (id INT);\nGRANT SELECT ON *.* TO 'x'@'%';\n", want: []string{"STATEMENT_TYPE_UNSPECIFIED"}, line: 2},
		{sql: "ALTER TABLE t ADD c INT; INSERT INTO t VALUES (1); UPDATE t SET a = 1; DELETE FROM t; CREATE DATABASE d;", want: []string{"ALTER_TABLE", "INSERT", "UPDATE", "DELETE", "CREATE_DATABASE"}, line: 1},
	} {
		got := Engine.CheckSDL([]analysis.SDLFile{{Path: "a", Text: tc.sql}})[0]
		if len(got) != len(tc.want) {
			t.Fatalf("%s: findings = %+v, want %v", tc.sql, got, tc.want)
		}
		for i, f := range got {
			if f.Code != code.StatementDisallowedInSDL || !f.Error || f.Line != tc.line || !strings.HasPrefix(f.Content, "Statement type '"+tc.want[i]+"' is not allowed in SDL files.\n") {
				t.Errorf("%s: finding = %+v, want %s on line %d", tc.sql, f, tc.want[i], tc.line)
			}
		}
	}
	// A text whose SET sql_mode is left out reads in the default mode.
	got := Engine.CheckSDL([]analysis.SDLFile{{Path: "a", Text: "SET sql_mode = 'ANSI_QUOTES';\nCREATE TABLE \"t\" (id INT); DROP TABLE old;"}})[0]
	if len(got) != 1 || got[0].Code != code.StatementSyntaxError || !got[0].Error || got[0].Line != 2 {
		t.Errorf("findings = %+v, want a syntax error", got)
	}
}
