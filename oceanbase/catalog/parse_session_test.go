package catalog

import (
	"errors"
	"strings"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/oceanbase/internal/testcontainer"
	obparser "github.com/bytebase/omni/oceanbase/parser"
)

// parseSessionScripts write '"' identifiers after the SET statements a script
// turns ANSI_QUOTES on and off with.
var parseSessionScripts = []string{
	`SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" ("a" INT);`,
	`SET sql_mode = 'ANSI'; CREATE TABLE "t" ("a b" INT);`,
	`SET @@session.sql_mode = 'ansi_quotes'; CREATE TABLE "t" (a INT);`,
	`SET LOCAL sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = CONCAT(@@sql_mode, ',ANSI_QUOTES'); CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 4; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 262144; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 8; CREATE TABLE "t" (a INT);`,
	`SET NAMES utf8mb4, sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT);`,
	`/*!50003 SET sql_mode = 'ANSI_QUOTES' */; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = "ANSI_QUOTES"; CREATE TABLE "t" (a INT);`,
	`SET @saved = @@sql_mode; SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT); SET sql_mode = @saved; CREATE TABLE "t2" (a INT);`,
	`SET @saved = @@sql_mode; SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT); SET sql_mode = @saved; CREATE TABLE t2 (a INT COMMENT "c");`,
	`SET @m = 'ANSI_QUOTES'; SET sql_mode = @m; CREATE TABLE "t" (a INT);`,
	`SET @m = 'ANSI_QUOTES', sql_mode = @m; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT); SET sql_mode = DEFAULT; CREATE TABLE "t2" (a INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; SET sql_mode = "TRADITIONAL"; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; SET sql_mode = (''); CREATE TABLE t (a INT COMMENT "c");`,
	`SET sql_mode = 'ANSI_QUOTES'; SET sql_mode = 'a'; CREATE TABLE "t" (a INT);`,
	`SET @n = 0; SET sql_mode = CONCAT('ANSI_QUOTES', @n); CREATE TABLE t (a INT COMMENT "c");`,
	`SET @n = 4; SET sql_mode = @n; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; SET sql_mode = CONCAT(4); CREATE TABLE "t" (a INT);`,
	`SET sql_mode = CONCAT(4); CREATE TABLE t (a INT COMMENT "c");`,
	`SET sql_mode = 'ANSI_QUOTES'; SET sql_mode = ' traditional'; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; SET sql_mode = 'traditional '; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; SET sql_mode = 'traditional , ansi'; CREATE TABLE t (a INT COMMENT "c");`,
	`SET sql_mode = 'ANSI_QUOTES'; SET sql_mode = ''; CREATE TABLE "t" (a INT);`,
	`SET GLOBAL sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT);`,
	`SET GLOBAL sql_mode = 'ANSI_QUOTES'; SET sql_mode = DEFAULT; CREATE TABLE "t" (a INT);`,
	`SET GLOBAL sql_mode = 'ANSI_QUOTES'; SET @g = @@global.sql_mode; SET sql_mode = @g; CREATE TABLE "t" (a INT);`,
	`SET @@global.sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE t (a INT COMMENT "c");`,
	`SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE t (a VARCHAR(10) DEFAULT "x");`,
	`SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE "a""b" ("c\d" INT, "_utf8mb4" INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE /*!50000 "a\" */ (c INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; SELECT "count"(*);`,
	`SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE t (a INT) ROW_FORMAT = "DYNAMIC";`,
	`SET GLOBAL foreign_key_checks = 1, sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; SET @"saved" = @@sql_mode; SET sql_mode = ''; SET sql_mode = @"saved"; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'ANSI_QUOTES'; CREATE USER 'u' "@localhost";`,
	`CREATE TABLE t (a INT); SET sql_mode = 'ANSI_QUOTES'; CREATE VIEW "v" AS SELECT "a" AS "b" FROM "t";`,
	`SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT) /*! WEIRD */;`,
	`SET sql_mode = 256; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 512; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'ORACLE'; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'DB2'; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'MSSQL'; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'MAXDB'; CREATE TABLE "t" (a INT);`,
	`SET sql_mode = 'POSTGRESQL'; CREATE TABLE "t" (a INT);`,
	`CREATE TABLE t (a INT); SET sql_mode = 'ANSI_QUOTES'; CREATE TRIGGER "tr" BEFORE INSERT ON "t" FOR EACH ROW SET NEW."a" = 1;`,
	"SET sql_mode = 'ANSI_QUOTES';\nDELIMITER ;;\nCREATE PROCEDURE \"p\"()\nBEGIN\n  SET sql_mode = '';\n  SELECT \"a\" FROM \"t\";\nEND;;\nDELIMITER ;\nCREATE TABLE \"t\" (a INT);",
}

// TestParseSessionOracle runs each script a statement at a time on one OceanBase
// session, and checks that parsing it in a parse session refuses the statement
// the server first refuses with a syntax error, and no other.
func TestParseSessionOracle(t *testing.T) {
	ctr, cleanup := startContainer(t)
	defer cleanup()
	const reset = "SET GLOBAL sql_mode = DEFAULT; SET sql_mode = DEFAULT; "
	defer func() {
		if err := ctr.execSQL(reset); err != nil {
			t.Error(err)
		}
	}()
	db := testcontainer.DatabaseName("parse_session")
	for _, script := range parseSessionScripts {
		if err := ctr.execSQL(reset + "DROP DATABASE IF EXISTS " + db + "; CREATE DATABASE " + db + "; USE " + db); err != nil {
			t.Fatal(err)
		}
		var segments []obparser.Segment
		for _, seg := range obparser.Split(script) {
			if !seg.Empty() {
				segments = append(segments, seg)
			}
		}
		server := -1
		for i, seg := range segments {
			_, err := ctr.db.ExecContext(ctr.ctx, seg.Text)
			if myErr := (*gomysql.MySQLError)(nil); errors.As(err, &myErr) && myErr.Number == 1064 {
				server = i
				break
			}
		}
		omni := -1
		if _, err := obparser.ParseInSession(script, NewParseSession()); err != nil {
			var parseErr *obparser.ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("%s: %v", script, err)
			}
			for i, seg := range segments {
				if parseErr.Position >= seg.ByteStart && parseErr.Position <= seg.ByteEnd {
					omni = i
				}
			}
		}
		if omni != server {
			t.Errorf("%s: omni refuses statement %d, the server %d (-1 is none)", script, omni, server)
		}
	}
}

func TestExecFollowsSQLMode(t *testing.T) {
	c := New()
	if _, err := c.Exec("CREATE DATABASE d; USE d; SET sql_mode = 'ANSI_QUOTES';", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(`CREATE TABLE "t" ("a" INT); SET sql_mode = DEFAULT; CREATE TABLE t2 (a INT COMMENT "c");`, nil); err != nil {
		t.Fatal(err)
	}
	if tbl := c.GetDatabase("d").Tables["t"]; tbl == nil || tbl.GetColumn("a") == nil {
		t.Errorf(`CREATE TABLE "t" ("a" INT) under ANSI_QUOTES made no table t with column a`)
	}
	if _, err := c.Exec(`SET sql_mode = DEFAULT; SET GLOBAL sql_mode = 'ANSI_QUOTES';`, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(`CREATE TABLE t3 (a INT COMMENT "c");`, nil); err != nil {
		t.Fatal(err)
	}
}

func TestParseSessionBoundsValues(t *testing.T) {
	script := "SET @x = 'a';" + strings.Repeat("SET @x = CONCAT(@x, @x);", 40) + `SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT);`
	if _, err := obparser.ParseInSession(script, NewParseSession()); err != nil {
		t.Fatal(err)
	}
}
