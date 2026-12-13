package validate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/enginetest/tape"
	"github.com/bytebase/omni/oceanbase/internal/testcontainer"
	"github.com/bytebase/omni/oceanbase/parser"
)

type routineValidationOracle struct {
	db  *sql.DB
	ctx context.Context
}

// startRoutineValidationOracle returns OceanBase with the package's database
// empty and selected, as a server of its own would be: a replay of the test's
// tape, or the pinned server in a recording (see testcontainer.OpenDatabase).
func startRoutineValidationOracle(t *testing.T) *routineValidationOracle {
	t.Helper()
	return &routineValidationOracle{db: testcontainer.OpenDatabase(t, "oceanbase_validate"), ctx: context.Background()}
}

// TestMain runs the tests through the tape harness, and removes the server a
// recording started.
func TestMain(m *testing.M) {
	code := tape.Main(m)
	testcontainer.OceanBase.Terminate()
	os.Exit(code)
}

// TestRoutineValidationOracleAlignment holds Parse plus Validate to the error OceanBase
// answers when it creates each program, none when it creates it. A code missing from a probe
// is 0, OceanBase creating the program.
func TestRoutineValidationOracleAlignment(t *testing.T) {
	o := startRoutineValidationOracle(t)
	mustExecRoutineOracle(t, o, "CREATE TABLE t (id INT PRIMARY KEY, v INT, l LONGTEXT)")
	mustExecRoutineOracle(t, o, "CREATE PROCEDURE o(OUT x INT) SET x = 1")

	for _, p := range []struct {
		sql  string
		code int
		omni int // what omni answers, where that is another error, or -1 where it gives up
	}{
		// Programs OceanBase creates.
		{sql: `CREATE PROCEDURE p() BEGIN SELECT 1; END`},
		{sql: `CREATE FUNCTION f(a INT) RETURNS INT DETERMINISTIC RETURN a + 1`},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET NEW.v = COALESCE(NEW.v, 0)`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE done INT DEFAULT 0; DECLARE x INT; DECLARE c CURSOR FOR SELECT id FROM t; DECLARE CONTINUE HANDLER FOR NOT FOUND SET done = 1; OPEN c; rd: LOOP FETCH c INTO x; IF done THEN LEAVE rd; END IF; SET @last = x; END LOOP rd; CLOSE c; END`},
		// End label: 1308.
		{sql: `CREATE PROCEDURE p() a: BEGIN SET @x = 1; END b`, code: 1308},
		{sql: `CREATE PROCEDURE p() a: LOOP LEAVE a; END LOOP b`, code: 1308},
		{sql: `CREATE PROCEDURE p() a: WHILE 0 DO SET @x = 1; END WHILE b`, code: 1308},
		{sql: `CREATE PROCEDURE p() a: REPEAT SET @x = 1; UNTIL 1 END REPEAT b`, code: 1308},
		{sql: `CREATE PROCEDURE p() A: BEGIN END a`},
		{sql: "CREATE PROCEDURE p() `é`: BEGIN END `É`", code: 1308},
		// LEAVE and ITERATE: 1308.
		{sql: `CREATE PROCEDURE p() BEGIN LEAVE nowhere; END`, code: 1308},
		{sql: `CREATE PROCEDURE p() BEGIN ITERATE nowhere; END`, code: 1308},
		{sql: `CREATE PROCEDURE p() a: BEGIN ITERATE a; END a`, code: 1308},
		{sql: `CREATE PROCEDURE p() a: BEGIN LEAVE A; END a`},
		{sql: `CREATE PROCEDURE p() BEGIN a: LOOP b: BEGIN ITERATE a; END b; END LOOP a; END`},
		{sql: `CREATE PROCEDURE p() BEGIN a: BEGIN END a; LEAVE a; END`},
		{sql: `CREATE PROCEDURE p() BEGIN a: BEGIN END a; a: LOOP ITERATE a; END LOOP a; END`, code: 1308},
		{sql: `CREATE PROCEDURE p() BEGIN IF 1 THEN a: BEGIN END a; ELSEIF 2 THEN LEAVE a; END IF; END`, code: 1308},
		{sql: `CREATE PROCEDURE p() a: BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION BEGIN LEAVE a; END; END a`, code: 1308},
		{sql: `CREATE PROCEDURE p() a: BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION a: BEGIN LEAVE a; END a; END a`},
		// A label inside a block or loop that has it: 1309.
		{sql: `CREATE PROCEDURE p() a: BEGIN a: BEGIN END a; END a`, code: 1309},
		{sql: `CREATE PROCEDURE p() a: LOOP a: LOOP LEAVE a; END LOOP; END LOOP`, code: 1309},
		{sql: `CREATE PROCEDURE p() a: BEGIN A: BEGIN END A; END a`},
		{sql: `CREATE PROCEDURE p() BEGIN a: LOOP LEAVE a; END LOOP a; a: LOOP LEAVE a; END LOOP a; END`},
		{sql: `CREATE PROCEDURE p() BEGIN IF 1 THEN a: BEGIN END a; ELSE a: BEGIN END a; END IF; END`},
		{sql: `CREATE PROCEDURE p() BEGIN a: BEGIN END a; b: BEGIN a: BEGIN END a; END b; END`},
		// RETURN outside a function: 1313, and a function without one: 1320.
		{sql: `CREATE PROCEDURE p() BEGIN RETURN 1; END`, code: 1313},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN RETURN 1; END`, code: 1313},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW RETURN 1`, code: 1313},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO NEW.l; RETURN 1; END`, code: 1313, omni: -1},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO OLD.v; RETURN 1; END`, code: 1362, omni: -1},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO t.v; RETURN 1; END`, code: 1109, omni: -1},
		{sql: `CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN SET @x = 1; END`, code: 1320},
		{sql: `CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN SIGNAL SQLSTATE '45000'; END`, code: 1320},
		{sql: `CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN SELECT 1; END`, code: 1415, omni: 1320},
		{sql: `CREATE FUNCTION f(x INT) RETURNS INT DETERMINISTIC BEGIN IF x > 0 THEN RETURN 1; END IF; END`},
		{sql: `CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN DECLARE EXIT HANDLER FOR 1062 RETURN 1; END`},
		{sql: `CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN LEAVE nowhere; END`, code: 1308},
		// A variable that is not declared: 1327.
		{sql: `CREATE PROCEDURE p() BEGIN SET nosuch = 1; END`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET nosuch = 1`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET @a = 1, nosuch = 2`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET SESSION sql_mode = '', nosuch = 1`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET GLOBAL nosuch = 1`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET SESSION nosuch = 1`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET @@nosuch = 1`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET @@session.nosuch = 1`, code: 1327},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a INT; SET SESSION a = 1; END`, code: 1327},
		{sql: `CREATE PROCEDURE p() BEGIN BEGIN DECLARE a INT; END; SET a = 1; END`, code: 1327},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION SET nosuch = 1; END`, code: 1327},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO nosuch; END`, code: 1327},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO NEW.v, nosuch; END`, code: 1327, omni: -1},
		{sql: `CREATE PROCEDURE p() SET @a = nosuch`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET @a = CONCAT(nosuch, 1)`, code: 1327},
		{sql: `CREATE PROCEDURE p() IF nosuch THEN SET @a = 1; END IF`, code: 1327},
		{sql: `CREATE PROCEDURE p() WHILE nosuch DO SET @a = 1; END WHILE`, code: 1327},
		{sql: `CREATE PROCEDURE p() CASE nosuch WHEN 1 THEN SET @a = 1; END CASE`, code: 1327},
		{sql: `CREATE PROCEDURE p() REPEAT BEGIN DECLARE a INT; END; UNTIL a END REPEAT`, code: 1327},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a INT DEFAULT nosuch; END`, code: 1327},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a INT DEFAULT a; END`, code: 1327},
		{sql: `CREATE FUNCTION f() RETURNS INT DETERMINISTIC RETURN nosuch`, code: 1327},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET v = 1`, code: 1327},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET @a = v`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET sql_log_bin = 0`, code: 1327},
		{sql: `CREATE PROCEDURE p() SET SQL_MODE = '', ob_query_timeout = 1000000, tx_isolation = 'READ-COMMITTED'`},
		{sql: `CREATE PROCEDURE p() SET @@session.sql_mode = '', @@global.sql_mode = '', @@SQL_MODE = ''`},
		{sql: `CREATE PROCEDURE p() SET @a = sql_mode`},
		{sql: `CREATE PROCEDURE p() SET @@autocommit = a`},
		{sql: `CREATE PROCEDURE p() SET NAMES utf8mb4`},
		{sql: `CREATE PROCEDURE p() SET CHARACTER SET utf8mb4`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a INT; BEGIN SET A = 1; END; END`},
		{sql: `CREATE PROCEDURE p(IN a INT) SET a = 1`},
		{sql: "CREATE PROCEDURE p() BEGIN DECLARE `é` INT; SET `É` = 1; SET e = 1; END"},
		{sql: `CREATE PROCEDURE p() SET @a = nosuch + (SELECT 1)`},
		{sql: `CREATE PROCEDURE p() SET @a = nosuch + @u`},
		{sql: `CREATE PROCEDURE p() SET @a = SQLCODE`},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET NEW.v = NEW.id`},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO NEW.v; END`},
		// A name declared twice: 1330 to 1333.
		{sql: `CREATE PROCEDURE p(a INT, A INT) BEGIN END`, code: 1330},
		{sql: `CREATE FUNCTION f(a INT, a INT) RETURNS INT DETERMINISTIC RETURN 1`, code: 1330},
		{sql: "CREATE PROCEDURE p(`é` INT, `É` INT) BEGIN END"},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a INT; DECLARE a INT; END`, code: 1331},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a INT; DECLARE A INT; END`, code: 1331},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a, a INT; END`, code: 1331},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a INT; DECLARE b INT DEFAULT a; DECLARE a INT; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a INT; BEGIN DECLARE a INT; END; END`},
		{sql: `CREATE PROCEDURE p(a INT) BEGIN DECLARE a INT; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE a INT; DECLARE a CONDITION FOR 1062; DECLARE a CURSOR FOR SELECT 1; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE c CONDITION FOR 1063; END`, code: 1332},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE C CONDITION FOR 1063; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; BEGIN DECLARE c CONDITION FOR 1062; END; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1; DECLARE C CURSOR FOR SELECT 1; END`, code: 1333},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1; BEGIN DECLARE c CURSOR FOR SELECT 1; END; END`},
		// A cursor that is not declared: 1324.
		{sql: `CREATE PROCEDURE p() BEGIN OPEN nosuch; END`, code: 1324},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE x INT; FETCH nosuch INTO x; END`, code: 1324},
		{sql: `CREATE PROCEDURE p() BEGIN CLOSE nosuch; END`, code: 1324},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c INT; OPEN c; END`, code: 1324},
		{sql: `CREATE PROCEDURE p() BEGIN BEGIN DECLARE c CURSOR FOR SELECT 1; END; OPEN c; END`, code: 1324},
		{sql: "CREATE PROCEDURE p() BEGIN DECLARE `é` CURSOR FOR SELECT 1; OPEN `É`; END", code: 1324},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT * FROM nosuch; BEGIN OPEN C; CLOSE c; END; END`},
		// A handler condition that is not declared, 1319, or taken twice in a block, 1413.
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR nosuch SET @e = 1; END`, code: 1319},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR nosuch LEAVE nowhere; END`, code: 1308},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; BEGIN DECLARE EXIT HANDLER FOR C SET @e = 1; END; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR SQLSTATE '23000', SQLSTATE VALUE '23000' SET @e = 1; END`, code: 1413},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR 1062, 01062 SET @e = 1; END`, code: 1413},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE EXIT HANDLER FOR c, 1062 SET @e = 1; END`, code: 1413},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE C CONDITION FOR 1063; DECLARE EXIT HANDLER FOR c, 1063 SET @e = 1; END`, code: 1413},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE C CONDITION FOR 1063; DECLARE EXIT HANDLER FOR c, 1062 SET @e = 1; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE CONTINUE HANDLER FOR SQLEXCEPTION SET @e = 1; DECLARE EXIT HANDLER FOR SQLEXCEPTION SET @e = 1; END`, code: 1413},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR 1062, 1063, SQLSTATE '23000', NOT FOUND, SQLSTATE '02000', SQLWARNING, SQLEXCEPTION SET @e = 1; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR 1062 BEGIN DECLARE EXIT HANDLER FOR 1062 SET @e = 1; END; BEGIN DECLARE EXIT HANDLER FOR 1062 SET @e = 1; END; END`},
		// A statement at which the resolver stops without refusing the program.
		{sql: `CREATE PROCEDURE p(s VARCHAR(9)) BEGIN SET @a = LEFT(s, s); LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(i INT) BEGIN SET i = (1, 2); LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN SET @a = COUNT(*); LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN SET @a = FORMAT(); LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN SET @a = @@nosuch; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(i INT, s VARCHAR(9)) BEGIN SET i = s COLLATE latin1_bin; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(i INT) BEGIN SET i = 1e400; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(i INT) BEGIN SET i = DEFAULT; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(x VARCHAR(9), y VARCHAR(9) COLLATE utf8mb4_unicode_ci) BEGIN SET @a = x = y; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(x INT, y GEOMETRY) BEGIN SET @a = x < y; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(s VARCHAR(9)) BEGIN WHILE s COLLATE latin1_bin DO SET @x = 1; END WHILE; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN BEGIN DECLARE z ENUM('a', 'A'); END; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN BEGIN DECLARE z CHAR(9) CHARACTER SET nosuch; END; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN BEGIN DECLARE z DECIMAL(5, 10); END; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN BEGIN DECLARE c CURSOR FOR SELECT 1; SET c = 1; END; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(c INT) BEGIN BEGIN DECLARE c CURSOR FOR SELECT 1; SET c = 1; END; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN BEGIN DECLARE c CURSOR FOR SELECT 1; SET @a = c + 1; END; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(i INT, l LONGTEXT) BEGIN SET l = i; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p(f FLOAT, y YEAR) BEGIN SET y = f; LEAVE nowhere; END`},
		{sql: `CREATE FUNCTION f() RETURNS LONGTEXT DETERMINISTIC BEGIN RETURN 1; LEAVE nowhere; END`},
		{sql: `CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN SET NEW.l = 1; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN SELECT 1 LIMIT nosuch; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN SELECT 1 LIMIT t.v; LEAVE nowhere; END`},
		{sql: "CREATE PROCEDURE p() BEGIN DECLARE `é` INT; DELETE FROM t LIMIT nosuch; LEAVE nowhere; END"},
		{sql: `CREATE PROCEDURE p() BEGIN INSERT INTO t VALUES ((SELECT 1 LIMIT nosuch), 1, 'a'); LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN SET @a = (SELECT 1 LIMIT nosuch); LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN SET @a = EXISTS (SELECT 1 LIMIT nosuch); LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1 LIMIT nosuch; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO t.*; LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN CALL nosuch.q(); LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN CALL o(1); LEAVE nowhere; END`},
		{sql: `CREATE PROCEDURE p() BEGIN DROP TRIGGER nosuch; LEAVE nowhere; END`},
		{sql: `CREATE FUNCTION f(s VARCHAR(9)) RETURNS INT DETERMINISTIC BEGIN SET @a = LEFT(s, s); END`},
	} {
		t.Run(p.sql, func(t *testing.T) {
			engine := engineCode(t, o, p.sql)
			if engine != p.code {
				t.Errorf("OceanBase answered %d, want %d", engine, p.code)
			}
			if p.omni != 0 {
				engine = max(p.omni, 0)
			}
			if got := omniCode(p.sql); got != engine {
				t.Errorf("omni answered %d, want %d", got, engine)
			}
		})
	}
}

// omniCode is the error omni refuses a program with, 0 when it takes it.
func omniCode(sql string) int {
	list, err := parser.Parse(sql)
	if err != nil {
		return 1064
	}
	if found := Validate(list, Options{}); len(found) > 0 {
		return found[0].Errno
	}
	return 0
}

// engineCode creates a program on OceanBase and returns the error it answers, 0 when it
// creates it. The program is dropped again, so that the next one may have its name.
func engineCode(t testing.TB, o *routineValidationOracle, sql string) int {
	t.Helper()
	accepted, detail := engineExecAccepts(t, o, sql)
	if accepted {
		kind, rest, _ := strings.Cut(strings.TrimPrefix(sql, "CREATE "), " ")
		mustExecRoutineOracle(t, o, "DROP "+kind+" "+rest[:strings.IndexAny(rest, "( ")])
		return 0
	}
	var code int
	if _, err := fmt.Sscanf(detail, "ERR %d:", &code); err != nil {
		t.Fatalf("OceanBase's verdict %q: %v", detail, err)
	}
	return code
}

// engineExecAccepts reports whether OceanBase runs sql without an error, and the
// error it answered otherwise.
//
// Anything that is not a server error — a dropped connection, a timeout — is no
// verdict at all and fails the test. Reporting it as a rejection would pass every
// probe that expects OceanBase to refuse, against a server that never answered.
func engineExecAccepts(t testing.TB, o *routineValidationOracle, sql string) (bool, string) {
	t.Helper()
	_, err := o.db.ExecContext(o.ctx, sql)
	if err == nil {
		return true, "ok"
	}
	var myErr *gomysql.MySQLError
	if errors.As(err, &myErr) {
		return false, "ERR " + mysqlOracleItoa(int(myErr.Number)) + ": " + trimFirstLine(myErr.Message)
	}
	t.Fatalf("OceanBase gave no verdict for %q: %v", sql, err)
	return false, ""
}

func mustExecRoutineOracle(t testing.TB, o *routineValidationOracle, sql string) {
	t.Helper()
	if _, err := o.db.ExecContext(o.ctx, sql); err != nil {
		t.Fatalf("seed failed: %v\nsql: %s", err, sql)
	}
}

func trimFirstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func mysqlOracleItoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
