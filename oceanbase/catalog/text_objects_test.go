package catalog

import (
	"strings"
	"testing"
)

func TestScanCreateHeader(t *testing.T) {
	for text, want := range map[string]createHeader{
		"/* c */ CREATE FUNCTION \"fo\"(a INT) RETURNS INT RETURN a":          {start: 8, kind: "FUNCTION", name: "fo", nameStart: 24, nameEnd: 28},
		"CREATE DEFINER=\"a b\"@\"%\" PROCEDURE \"d\".\"p\"\"q\"() SELECT 1":  {kind: "PROCEDURE", schema: "d", name: "p\"q", nameStart: 35, nameEnd: 45},
		"create event if not exists `ev` on schedule every 1 day do select 1": {kind: "EVENT", ifNotExists: true, name: "ev", nameStart: 27, nameEnd: 31},
		"CREATE DEFINER = CURRENT_USER TRIGGER \"d\".tr AFTER UPDATE ON \"d\".\"t\" FOR EACH ROW PRECEDES `x` SET @a = 1": {
			kind: "TRIGGER", schema: "d", name: "tr", nameStart: 38, nameEnd: 44, timing: "AFTER", event: "UPDATE",
			tableSchema: "d", table: "t", tableStart: 61, orderName: "x", bodyStart: 95,
		},
	} {
		if got, ok := scanCreateHeader(text); !ok || got != want {
			t.Errorf("%s: got %+v, %v, want %+v", text, got, ok, want)
		}
	}
	for _, text := range []string{"CREATE TABLE t (a INT)", "CREATE TRIGGER tr ON t", "CREATE TRIGGER tr BEFORE INSERT ON t SET @a = 1", "SELECT 1", "CREATE FUNCTIONS f"} {
		if h, ok := scanCreateHeader(text); ok {
			t.Errorf("%s: read as %+v", text, h)
		}
	}
}

// A user-written SDL may quote any name with '"' under ANSI, and order a parsed trigger after
// one held as text, before the table both are on.
func TestLoadSDLHoldsANSIQuotesProgramsAsText(t *testing.T) {
	const sdl = "SET sql_mode = 'ANSI';\n" +
		"CREATE TRIGGER \"tr\" BEFORE INSERT ON \"t\" FOR EACH ROW SET NEW.\"a\" = 1;\n" +
		"CREATE PROCEDURE \"p\"() SELECT \"a\" || 'x' FROM \"t\";\n" +
		"CREATE EVENT \"e\" ON SCHEDULE EVERY 1 DAY DO DELETE FROM \"t\";\n" +
		"SET sql_mode = DEFAULT;\n" +
		"CREATE TRIGGER tr2 BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr SET NEW.a = 2;\n" +
		"CREATE FUNCTION f() RETURNS INT DETERMINISTIC RETURN 1;\n" +
		"CREATE TABLE t (a INT);\n"
	c, err := LoadSDL("CREATE DATABASE app;\nUSE app;\n" + sdl)
	if err != nil {
		t.Fatal(err)
	}
	db := c.GetDatabase("app")
	if p := db.Procedures["p"]; p == nil || p.Definition != "CREATE PROCEDURE \"p\"() SELECT \"a\" || 'x' FROM \"t\"" || p.SQLMode != "ANSI" {
		t.Errorf("p = %+v", p)
	}
	if e := db.Events["e"]; e == nil || !strings.HasPrefix(e.Definition, "CREATE EVENT \"e\"") || !e.HasSessionContext {
		t.Errorf("e = %+v", e)
	}
	if f := db.Functions["f"]; f == nil || f.Definition != "" || f.HasSessionContext {
		t.Errorf("f = %+v", f)
	}
	tr, tr2 := db.Triggers["tr"], db.Triggers["tr2"]
	if tr == nil || tr.Body != "SET NEW.\"a\" = 1" || !textTrigger(tr) || tr.ActionOrder != 1 {
		t.Errorf("tr = %+v", tr)
	}
	if tr2 == nil || textTrigger(tr2) || tr2.ActionOrder != 2 {
		t.Errorf("tr2 = %+v", tr2)
	}

	// Another sql_mode reads the same text otherwise, and a recreate states the target's.
	other, err := LoadSDL("CREATE DATABASE app;\nUSE app;\n" + strings.Replace(sdl, "'ANSI'", "'ANSI_QUOTES'", 1))
	if err != nil {
		t.Fatal(err)
	}
	plan := GenerateMigration(c, other, Diff(c, other)).SQL()
	for _, want := range []string{
		"DROP PROCEDURE `app`.`p`", "CREATE PROCEDURE `app`.`p`() SELECT \"a\" || 'x' FROM \"t\"",
		"DROP EVENT IF EXISTS `e`", "DROP TRIGGER `app`.`tr`", "SET sql_mode = 'ANSI_QUOTES'",
	} {
		if !strings.Contains(plan, want) {
			t.Errorf("plan lacks %q:\n%s", want, plan)
		}
	}
}

func TestTextProgramSignatureAndBackslashes(t *testing.T) {
	c, err := LoadSDL("CREATE DATABASE app;\nUSE app;\nSET sql_mode = 'ANSI_QUOTES';\n" +
		"CREATE FUNCTION \"f\"(\"a\" INT) RETURNS INT DETERMINISTIC RETURN \"a\" + 1;\nSET sql_mode = DEFAULT;\n")
	if err != nil {
		t.Fatal(err)
	}
	if f := c.GetDatabase("app").Functions["f"]; f == nil || f.Definition == "" || f.Returns != "int" || len(f.Params) != 1 || f.Params[0].Name != "a" {
		t.Errorf("f = %+v", f)
	}
	// The server ends the statement after 'C:\', where a backslash is itself.
	if c, err := LoadSDL("CREATE DATABASE app;\nUSE app;\nSET sql_mode = 'ANSI_QUOTES,NO_BACKSLASH_ESCAPES';\n" +
		"CREATE PROCEDURE p() SELECT 'C:\\';\nSET sql_mode = DEFAULT;\nCREATE TABLE t (a INT);\n"); err != nil {
		t.Error(err)
	} else if db := c.GetDatabase("app"); db.Procedures["p"] == nil || db.GetTable("t") == nil {
		t.Errorf("procedures = %v, tables = %v", db.Procedures, db.Tables)
	}
}

func TestLoadSDLReadsBackslashesInIdentifiers(t *testing.T) {
	// The server ends the statement after "a\", where a backslash is itself.
	if c, err := LoadSDL("CREATE DATABASE app;\nUSE app;\nSET sql_mode = 'ANSI_QUOTES';\n" +
		"CREATE PROCEDURE p() SELECT 1 AS \"a\\\";\nSET sql_mode = DEFAULT;\nCREATE TABLE t (a INT);\n"); err != nil {
		t.Error(err)
	} else if db := c.GetDatabase("app"); db.Procedures["p"] == nil || db.GetTable("t") == nil {
		t.Errorf("procedures = %v, tables = %v", db.Procedures, db.Tables)
	}
}
