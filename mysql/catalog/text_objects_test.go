package catalog

import (
	"strings"
	"testing"

	mysqlparser "github.com/bytebase/omni/mysql/parser"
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
	c, err := LoadSDLInDatabase(sdl, "app")
	if err != nil {
		t.Fatal(err)
	}
	db := c.GetDatabase("app")
	if p := db.Procedures["p"]; p == nil || p.Definition != "CREATE PROCEDURE \"p\"() SELECT \"a\" || 'x' FROM \"t\"" || !sameSQLMode(p.SQLMode, "ANSI") {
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
	other, err := LoadSDLInDatabase(strings.Replace(sdl, "'ANSI'", "'ANSI_QUOTES'", 1), "app")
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
	if stripped := StripDatabaseContext(plan, "app"); strings.Contains(stripped, "`app`.") {
		t.Errorf("a qualifier survives:\n%s", stripped)
	}
}

// An SDL states only a program's sql_mode, so a recreate keeps the rest of the synced session,
// and a program held as text lands in the database current where it is written.
func TestSDLMigrationKeepsUnstatedSessionOfTextPrograms(t *testing.T) {
	const source = "SET sql_mode = 'ANSI_QUOTES';\n" +
		"CREATE EVENT \"e\" ON SCHEDULE AT '2030-01-01 00:00:00' DO DELETE FROM \"t\";\n" +
		"CREATE PROCEDURE \"p\"() SELECT \"a\" FROM \"t\";\n" +
		"SET sql_mode = DEFAULT;\n" +
		"CREATE TABLE t (a INT);\n"
	target := strings.ReplaceAll(source, "FROM \"t\"", "FROM \"t\" WHERE \"a\" > 0")
	synced := SessionContext{SQLMode: "ANSI_QUOTES", CharacterSetClient: "latin1", CollationConnection: "latin1_swedish_ci", TimeZone: "+08:00"}
	plan, err := BuildSDLMigrationPlan(source, target, SDLMigrationOptions{Database: "app", SourceSessionContext: &SessionContextMap{
		Events:     map[string]SessionContext{"e": synced},
		Procedures: map[string]SessionContext{"p": synced},
	}})
	if err != nil {
		t.Fatal(err)
	}
	sql := plan.SQL()
	for want, n := range map[string]int{
		"SET sql_mode = 'ANSI_QUOTES'":                 2,
		"SET character_set_client = latin1":            2,
		"SET collation_connection = latin1_swedish_ci": 2,
		"SET time_zone = '+08:00'":                     1,
	} {
		if got := strings.Count(sql, want); got != n {
			t.Errorf("plan states %q %d times, want %d:\n%s", want, got, n, sql)
		}
	}

	c, err := LoadSDLInDatabase("SET sql_mode = 'ANSI_QUOTES';\nCREATE PROCEDURE \"p\"() SELECT 1;\nSET sql_mode = DEFAULT;\nCREATE DATABASE other;\nUSE other;\n", "app")
	if err != nil {
		t.Fatal(err)
	}
	if c.GetDatabase("app").Procedures["p"] == nil {
		t.Errorf("p is not in app")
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

func TestLoadSDLReadsTextProgramsBeforeViews(t *testing.T) {
	// The server ends the statement after "a\", where a backslash is itself.
	if c, err := LoadSDL("CREATE DATABASE app;\nUSE app;\nSET sql_mode = 'ANSI_QUOTES';\n" +
		"CREATE PROCEDURE p() SELECT 1 AS \"a\\\";\nSET sql_mode = DEFAULT;\nCREATE TABLE t (a INT);\n"); err != nil {
		t.Error(err)
	} else if db := c.GetDatabase("app"); db.Procedures["p"] == nil || db.GetTable("t") == nil {
		t.Errorf("procedures = %v, tables = %v", db.Procedures, db.Tables)
	}
	c, err := LoadSDL("CREATE DATABASE app;\nUSE app;\nSET sql_mode = 'ANSI_QUOTES';\n" +
		"CREATE FUNCTION \"f\"() RETURNS INT DETERMINISTIC RETURN 1;\nSET sql_mode = DEFAULT;\nCREATE VIEW v AS SELECT f() AS x;\n")
	if err != nil {
		t.Fatal(err)
	}
	if cols := c.DatabaseMetadata("app").GetSchemas()[0].GetViews()[0].GetColumns(); len(cols) != 1 || cols[0].GetType() != "int" {
		t.Errorf("v's columns = %v", cols)
	}
}

func TestSDLParseText(t *testing.T) {
	const sdl = "SET sql_mode = 'ANSI';\n" +
		"CREATE TRIGGER \"tr\" BEFORE INSERT ON \"t\" FOR EACH ROW SET NEW.\"a\" = 1;\n" +
		"CREATE PROCEDURE \"p\"() SELECT \"a\" || 'x' FROM \"t\";\n" +
		"SET @@SESSION.sql_mode = DEFAULT;\n" +
		"SET GLOBAL sql_mode = '';\n" +
		"SET sql_mode = '', foreign_key_checks = 0;\n" +
		"CREATE FUNCTION f() RETURNS INT DETERMINISTIC RETURN 1;\n"
	got := SDLParseText(sdl)
	if len(got) != len(sdl) || strings.Count(got, "\n") != strings.Count(sdl, "\n") {
		t.Fatalf("offsets moved:\n%s", got)
	}
	var kept []string
	for _, seg := range mysqlparser.Split(got) {
		if !seg.Empty() {
			kept = append(kept, strings.TrimSpace(seg.Text))
		}
	}
	want := []string{"SET GLOBAL sql_mode = ''", "SET sql_mode = '', foreign_key_checks = 0", "CREATE FUNCTION f() RETURNS INT DETERMINISTIC RETURN 1"}
	if strings.Join(kept, "\n") != strings.Join(want, "\n") {
		t.Errorf("kept %q, want %q", kept, want)
	}
}
