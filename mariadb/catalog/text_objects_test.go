package catalog

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
)

const oracleMode = "PIPES_AS_CONCAT,ANSI_QUOTES,IGNORE_SPACE,ORACLE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER,SIMULTANEOUS_ASSIGNMENT"

func TestScanCreateHeader(t *testing.T) {
	for text, want := range map[string]createHeader{
		"/* c */ CREATE FUNCTION \"fo\"(a INT) RETURN INT AS BEGIN RETURN a; END":               {start: 8, name: "fo", nameStart: 24, nameEnd: 28},
		"CREATE OR REPLACE DEFINER=\"a b\"@\"%\" PROCEDURE \"d\".\"p\"\"q\" AS BEGIN NULL; END": {isProcedure: true, orReplace: true, schema: "d", name: "p\"q", nameStart: 46, nameEnd: 56},
		"CREATE DEFINER = CURRENT_USER() AGGREGATE FUNCTION f() RETURNS INT BEGIN END":          {name: "f", nameStart: 51, nameEnd: 52},
		"create package if not exists `pkg` as procedure p; end":                                {isPackage: true, ifNotExists: true, name: "pkg", nameStart: 29, nameEnd: 34},
		"CREATE PACKAGE BODY body_of AS END":                                                    {isPackage: true, isBody: true, name: "body_of", nameStart: 20, nameEnd: 27},
		"CREATE EVENT IF NOT EXISTS \"ev\" ON SCHEDULE EVERY 1 DAY DO BEGIN NULL; END":          {isEvent: true, ifNotExists: true, name: "ev", nameStart: 27, nameEnd: 31},
		"CREATE OR REPLACE TRIGGER \"tr\" BEFORE DELETE ON \"d\".\"t\" FOR EACH ROW FOLLOWS x DECLARE n INT; BEGIN NULL; END": {
			isTrigger: true, orReplace: true, name: "tr", nameStart: 26, nameEnd: 30, timing: "BEFORE", event: "DELETE",
			tableSchema: "d", table: "t", follows: true, orderName: "x", bodyStart: 79,
		},
	} {
		if got, ok := scanCreateHeader(text); !ok || got != want {
			t.Errorf("%s: got %+v, %v, want %+v", text, got, ok, want)
		}
	}
	// Whitespace is what the server's my_isspace takes, after an unquoted account too.
	for _, space := range []string{" ", "\v", "\f"} {
		text := strings.ReplaceAll("CREATE DEFINER = root PROCEDURE \"p\" ( ) SELECT 1", " ", space)
		if got, ok := scanCreateHeader(text); !ok || got.name != "p" {
			t.Errorf("%q: got %+v, %v, want procedure p", text, got, ok)
		}
	}
	// A header holds the comments it was written with.
	for _, dash := range []string{"-- ", "--\r", "--\f", "--\x01", "--\x7f"} {
		text := "CREATE " + dash + " it's\n PROCEDURE p() SELECT 1"
		if got, ok := scanCreateHeader(text); !ok || got.name != "p" {
			t.Errorf("%q: got %+v, %v, want procedure p", text, got, ok)
		}
	}
	for _, text := range []string{"CREATE TABLE t (a INT)", "CREATE PACKAGE", "CREATE OR PACKAGE p END", "SELECT 1", "CREATE FUNCTIONS f"} {
		if h, ok := scanCreateHeader(text); ok {
			t.Errorf("%s: read as %+v", text, h)
		}
	}
}

func TestLoadSDLHoldsPackagesAndOracleRoutinesAsText(t *testing.T) {
	const sdl = dbDDL + "CREATE TABLE t (a INT);\n" +
		"SET sql_mode = '" + oracleMode + "';\n" +
		"CREATE FUNCTION \"fo\"(a INT) RETURN int(11)\nAS BEGIN RETURN a + 1; END;\n" +
		"DELIMITER ;;\nCREATE FUNCTION \"fv\"() RETURN int(11)\nAS n INT := 1; BEGIN RETURN n; END;;\nDELIMITER ;\n" +
		"CREATE PACKAGE \"pkg\" AS\n  FUNCTION f1(a INT) RETURN INT;\nEND;\n" +
		"CREATE PACKAGE BODY \"pkg\" AS\n  FUNCTION f1(a INT) RETURN INT AS BEGIN RETURN a; END;\nEND;\n" +
		"SET sql_mode = DEFAULT;\n" +
		"CREATE FUNCTION fd(a INT) RETURNS INT RETURN a;\n" +
		"CREATE OR REPLACE DEFINER = CURRENT_USER PACKAGE native FUNCTION f(a INT) RETURNS INT;\nEND;\n"
	c, err := LoadSDL(sdl)
	if err != nil {
		t.Fatal(err)
	}
	db := c.GetDatabase("app")
	if fo := db.Functions["fo"]; fo == nil || !strings.HasPrefix(fo.Definition, "CREATE FUNCTION \"fo\"") || fo.SQLMode != oracleMode || !fo.HasSessionContext {
		t.Errorf("fo = %+v", fo)
	}
	if fd := db.Functions["fd"]; fd == nil || fd.Definition != "" || fd.HasSessionContext {
		t.Errorf("fd = %+v", fd)
	}
	if pkg := db.Packages["pkg"]; pkg == nil || pkg.Body == nil || pkg.Body.SQLMode != oracleMode || !strings.HasSuffix(pkg.Body.Definition, "END") {
		t.Errorf("pkg = %+v", pkg)
	}
	if native := db.Packages["native"]; native == nil || native.Body != nil || native.Spec.HasSessionContext {
		t.Errorf("native = %+v", native)
	}

	// The synced snapshot of the same objects loads to the same catalog.
	meta := &metadata.DatabaseSchemaMetadata{Name: "app", Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "a", Type: "int(11)", Nullable: true, Default: "NULL"}}}},
		Functions: []*metadata.FunctionMetadata{
			{Name: "fo", Definition: "CREATE FUNCTION \"fo\"(a INT) RETURN int(11)\nAS BEGIN RETURN a + 1; END", SqlMode: oracleMode},
			{Name: "fd", Definition: "CREATE FUNCTION `fd`(a INT) RETURNS int(11)\nRETURN a"},
			// ORACLE declares before BEGIN, each declaration ending in ';'.
			{Name: "fv", Definition: "CREATE FUNCTION \"fv\"() RETURN int(11)\nAS n INT := 1; BEGIN RETURN n; END", SqlMode: oracleMode},
		},
		Packages: []*metadata.PackageMetadata{
			{Name: "pkg", Definition: "CREATE PACKAGE \"pkg\" AS\n  FUNCTION f1(a INT) RETURN INT;\nEND", SqlMode: oracleMode, Body: &metadata.PackageBodyMetadata{
				Definition: "CREATE PACKAGE BODY \"pkg\" AS\n  FUNCTION f1(a INT) RETURN INT AS BEGIN RETURN a; END;\nEND", SqlMode: oracleMode,
			}},
			{Name: "native", Definition: "CREATE PACKAGE native FUNCTION f(a INT) RETURNS INT;\nEND", SqlMode: "STRICT_TRANS_TABLES"},
		},
	}}}
	synced := New()
	report, err := synced.LoadMetadataInto(context.Background(), meta, "app")
	if err != nil || len(report.Missing)+len(report.Degraded) > 0 {
		t.Fatalf("load: %v %v %v", err, report.Missing, report.Degraded)
	}
	if plan := GenerateMigration(synced, c, Diff(synced, c)).SQL(); plan != "" {
		t.Errorf("the SDL plans against its snapshot:\n%s", plan)
	}
	sdlText, err := DatabaseDefinition(meta, DefinitionOptions{SDLFormat: true})
	if err != nil {
		t.Fatal(err)
	}
	fromSDL, err := LoadSDL(dbDDL + sdlText)
	if err != nil {
		t.Fatalf("the snapshot's SDL does not load: %v\n%s", err, sdlText)
	}
	if plan := GenerateMigration(synced, fromSDL, Diff(synced, fromSDL)).SQL(); plan != "" {
		t.Errorf("the snapshot plans against its SDL:\n%s", plan)
	}
	// Under another sql_mode the routine is another routine.
	changed, err := LoadSDL(strings.Replace(sdl, "SET sql_mode = '"+oracleMode+"'", "SET sql_mode = 'ORACLE'", 1))
	if err != nil {
		t.Fatal(err)
	}
	plan := GenerateMigration(synced, changed, Diff(synced, changed)).SQL()
	if !strings.Contains(plan, "DROP FUNCTION `app`.`fo`") || !strings.Contains(plan, "SET sql_mode = 'ORACLE'") {
		t.Errorf("a changed sql_mode plans:\n%s", plan)
	}
}

func TestLoadSDLKeepsTextHeldProgramsIfNotExists(t *testing.T) {
	c, err := LoadSDL(dbDDL + "CREATE PACKAGE p COMMENT 'first' END; CREATE PACKAGE IF NOT EXISTS p END;\n" +
		"SET sql_mode = ORACLE; CREATE PROCEDURE q AS BEGIN NULL; END; CREATE PROCEDURE IF NOT EXISTS q AS BEGIN q; END;")
	if err != nil {
		t.Fatal(err)
	}
	db := c.GetDatabase("app")
	if p := db.Packages["p"]; !strings.Contains(p.Spec.Definition, "first") {
		t.Errorf("p = %q", p.Spec.Definition)
	}
	if q := db.Procedures["q"]; !strings.Contains(q.Definition, "NULL") {
		t.Errorf("q = %q", q.Definition)
	}
}

func TestLoadSDLTakesPackageBodyBeforeSpecification(t *testing.T) {
	c, err := LoadSDL(dbDDL + "SET NAMES latin1 COLLATE latin1_bin; SET sql_mode = ORACLE;\n" +
		"CREATE PACKAGE BODY p AS PROCEDURE q AS BEGIN NULL; END; END; CREATE PACKAGE p AS PROCEDURE q; END;")
	if err != nil {
		t.Fatal(err)
	}
	p := c.GetDatabase("app").Packages["p"]
	if p.Body == nil || p.Body.CharacterSetClient != "latin1" || p.Body.CollationConnection != "latin1_bin" {
		t.Errorf("p = %+v, body %+v", p, p.Body)
	}
}

func TestLoadSDLKeepsAnEmptySQLModeAndDropsTrailingComments(t *testing.T) {
	c, err := LoadSDL(dbDDL + "SET sql_mode = '';\nCREATE PACKAGE p PROCEDURE q; END -- note\n;")
	if err != nil {
		t.Fatal(err)
	}
	p := c.GetDatabase("app").Packages["p"]
	if !p.Spec.HasSessionContext || p.Spec.SQLMode != "" || !strings.HasSuffix(p.Spec.Definition, "END") {
		t.Errorf("p = %+v", p.Spec)
	}
}

func TestLoadSDLRefusesPackageBodyWithoutSpecification(t *testing.T) {
	for sdl, want := range map[string]string{
		dbDDL + "CREATE PACKAGE BODY p END;":                                                                           "PACKAGE app.p does not exist",
		dbDDL + "CREATE PACKAGE p END; CREATE PACKAGE p END;":                                                          "PACKAGE p already exists",
		dbDDL + "SET sql_mode = ORACLE; CREATE PROCEDURE p AS BEGIN NULL; END; CREATE PROCEDURE p AS BEGIN NULL; END;": "PROCEDURE p already exists",
	} {
		if _, err := LoadSDL(sdl); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", sdl, err, want)
		}
	}
}

// A user-written SDL may order a parsed trigger after one of sql_mode ORACLE, before the table
// both are on.
func TestLoadSDLHoldsOracleTriggersAndEventsAsText(t *testing.T) {
	const sdl = dbDDL + "SET sql_mode = ORACLE;\n" +
		"DELIMITER ;;\nCREATE TRIGGER \"tr\" BEFORE INSERT ON \"t\" FOR EACH ROW DECLARE n INT := 1; BEGIN :NEW.\"a\" := n; END;;\nDELIMITER ;\n" +
		"CREATE EVENT \"e\" ON SCHEDULE EVERY 1 DAY DO BEGIN DELETE FROM \"t\"; END;\n" +
		"SET sql_mode = DEFAULT;\n" +
		"CREATE TRIGGER tr2 BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr SET NEW.a = 2;\n" +
		"CREATE TABLE t (a INT);\n"
	c, err := LoadSDL(sdl)
	if err != nil {
		t.Fatal(err)
	}
	db := c.GetDatabase("app")
	if e := db.Events["e"]; e == nil || e.Definition != "CREATE EVENT \"e\" ON SCHEDULE EVERY 1 DAY DO BEGIN DELETE FROM \"t\"; END" || e.SQLMode != "ORACLE" {
		t.Errorf("e = %+v", e)
	}
	tr, tr2 := db.Triggers["tr"], db.Triggers["tr2"]
	if tr == nil || tr.Body != "DECLARE n INT := 1; BEGIN :NEW.\"a\" := n; END" || !textTrigger(tr) {
		t.Errorf("tr = %+v", tr)
	}
	if tr2 == nil || textTrigger(tr2) || tr2.Order == nil || tr2.Order.TriggerName != "tr" {
		t.Errorf("tr2 = %+v", tr2)
	}
}

func TestLoadSDLReadsBackslashesUnderNoBackslashEscapes(t *testing.T) {
	// The server ends the statement after 'C:\', where a backslash is itself.
	if c, err := LoadSDL(dbDDL + "SET sql_mode = 'ORACLE,NO_BACKSLASH_ESCAPES';\n" +
		"CREATE PROCEDURE p AS BEGIN SELECT 'C:\\'; END;\nSET sql_mode = DEFAULT;\nCREATE TABLE t (a INT);\n"); err != nil {
		t.Error(err)
	} else if db := c.GetDatabase("app"); db.Procedures["p"] == nil || db.GetTable("t") == nil {
		t.Errorf("procedures = %v, tables = %v", db.Procedures, db.Tables)
	}
}
