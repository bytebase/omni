package review

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
	"github.com/bytebase/omni/mysql/parser"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
	"github.com/bytebase/omni/review/walk/walktest"
)

// walkBase is the shop database the curated cases start from: tables with
// keys and foreign keys, one of a generated name, a table with a trigger,
// a view, a routine of each kind, and an event.
const walkBase = `
CREATE TABLE r (id int PRIMARY KEY);
CREATE TABLE t (id int PRIMARY KEY, a int, b int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (b) REFERENCES r (id));
CREATE TABLE child (id int PRIMARY KEY, b int, FOREIGN KEY (b) REFERENCES r (id));
CREATE TABLE nokey (a int);
CREATE TABLE trg (a int);
CREATE TRIGGER tr BEFORE INSERT ON trg FOR EACH ROW SET NEW.a = 1;
CREATE VIEW v AS SELECT id FROM r;
CREATE PROCEDURE p() SELECT 1;
CREATE FUNCTION f() RETURNS int DETERMINISTIC RETURN 1;
CREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SELECT 1;
`

// walkCase is a change on walkBase, after setup when it has one.
type walkCase struct {
	name     string
	setup    string
	change   string
	complete bool
}

var walkCases = []walkCase{
	// Databases and USE.
	{name: "databases", change: "CREATE DATABASE shop;\nCREATE DATABASE q;\nCREATE DATABASE q;\nCREATE DATABASE IF NOT EXISTS q;\nDROP DATABASE IF EXISTS nosuch;\nUSE nosuch;\nCREATE TABLE q.x (a int);\nCREATE TABLE q.x (a int);\nDROP DATABASE q;\nCREATE TABLE q.y (a int);", complete: true},
	{name: "no database selected", change: "DROP DATABASE shop;\nALTER DATABASE CHARACTER SET utf8mb4;\nCREATE TABLE x (a int);\nCREATE PROCEDURE p2() SELECT 1;\nDROP PROCEDURE IF EXISTS p;\nDROP FUNCTION shop.f;\nDROP TRIGGER IF EXISTS tr;\nCREATE EVENT e2 ON SCHEDULE EVERY 1 DAY DO SELECT 1;\nALTER EVENT e COMMENT 'x';", complete: true},
	// With no database selected, an unqualified DROP FUNCTION looks for a
	// loadable function alone: IF EXISTS is a note, and without it the
	// statement fails with 1305 where none is loaded.
	{name: "DROP FUNCTION with no database selected", change: "DROP DATABASE shop;\nDROP FUNCTION IF EXISTS nosuch;\nDROP FUNCTION IF EXISTS f;\nDROP PROCEDURE IF EXISTS p;\nDROP FUNCTION IF EXISTS shop.f;\nDROP VIEW IF EXISTS v;\nDROP EVENT IF EXISTS e;\nDROP TABLE IF EXISTS nokey;", complete: true},
	{name: "DROP FUNCTION with no database selected may find a loadable one", change: "DROP DATABASE shop;\nDROP FUNCTION nosuch;\nCREATE FUNCTION service_get_read_locks RETURNS INT SONAME 'locking_service.so';\nDROP FUNCTION service_get_read_locks;"},
	{name: "objects in a dropped database", change: "CREATE DATABASE z;\nDROP DATABASE z;\nCREATE PROCEDURE z.p() SELECT 1;\nCREATE FUNCTION z.f() RETURNS int DETERMINISTIC RETURN 1;\nCREATE VIEW z.w AS SELECT 1 AS a;\nCREATE TEMPORARY TABLE z.tmp (a int);", complete: true},
	{name: "USE moves unqualified names", change: "CREATE DATABASE q;\nUSE q;\nCREATE TABLE t (a int);\nCREATE TABLE t (a int);\nUSE shop;\nCREATE TABLE t (a int);", complete: true},
	// Tables.
	{name: "create a table that exists", change: "CREATE TABLE t (a int);\nCREATE TABLE v (a int);\nCREATE TABLE IF NOT EXISTS t (a int);\nCREATE TABLE IF NOT EXISTS v (a int);\nCREATE TABLE IF NOT EXISTS v LIKE nosuch;\nCREATE TABLE x LIKE nosuch;", complete: true},
	{name: "a new table's text", change: "CREATE TABLE x (a int, a int);\nCREATE TABLE x (a int, b int, KEY k (a), KEY k (b));\nCREATE TABLE x (a int PRIMARY KEY, b int, PRIMARY KEY (b));\nCREATE TABLE x (a int, KEY `PRIMARY` (a));", complete: true},
	{name: "a new table holds what it declares", change: "CREATE TABLE x (a int, b int UNIQUE, KEY k (a), CONSTRAINT fx FOREIGN KEY (a) REFERENCES r (id));\nALTER TABLE x ADD COLUMN a int;\nALTER TABLE x ADD INDEX k (b);\nALTER TABLE x DROP COLUMN zz;\nALTER TABLE x DROP INDEX k, DROP INDEX k;\nALTER TABLE nokey ADD CONSTRAINT fx FOREIGN KEY (a) REFERENCES r (id);\nCREATE TABLE y LIKE x;\nALTER TABLE y DROP INDEX k;", complete: true},
	{name: "names too long", change: "CREATE TABLE " + strings.Repeat("a", 65) + " (a int);\nALTER TABLE t ADD COLUMN " + strings.Repeat("c", 65) + " int;", complete: true},
	// ALTER TABLE.
	{name: "ALTER TABLE drops first", change: "ALTER TABLE t ADD COLUMN a int, DROP COLUMN a;\nALTER TABLE t DROP INDEX i, ADD INDEX i (b);\nALTER TABLE t DROP COLUMN a;\nALTER TABLE t DROP COLUMN a;\nALTER TABLE t RENAME COLUMN b TO c, ADD COLUMN b int;\nALTER TABLE t DROP COLUMN zz, ADD COLUMN y int;", complete: true},
	{name: "ALTER TABLE subcommands", change: "ALTER TABLE nosuch ADD COLUMN a int;\nALTER TABLE v ADD COLUMN a int;\nALTER TABLE t ADD COLUMN A int;\nALTER TABLE t ADD COLUMN c int AFTER nosuch;\nALTER TABLE t DROP COLUMN nosuch;\nALTER TABLE t MODIFY COLUMN nosuch int;\nALTER TABLE t CHANGE nosuch c int;\nALTER TABLE t CHANGE a b int;\nALTER TABLE t ALTER COLUMN nosuch SET DEFAULT 1;\nALTER TABLE t ADD INDEX I (b);\nALTER TABLE t ADD INDEX `PRIMARY` (b);\nALTER TABLE t DROP INDEX nosuch;\nALTER TABLE t ADD PRIMARY KEY (a);\nALTER TABLE t RENAME INDEX nosuch TO j;\nALTER TABLE t RENAME INDEX i TO PRIMARY2;\nALTER TABLE t ALTER INDEX nosuch INVISIBLE;", complete: true},
	{name: "repeated subcommands", change: "ALTER TABLE t ADD COLUMN c int, ADD COLUMN c int;\nALTER TABLE t DROP COLUMN a, DROP COLUMN a;\nALTER TABLE t ADD INDEX k (a), ADD INDEX k (b);\nALTER TABLE nokey ADD PRIMARY KEY (a), ADD PRIMARY KEY (a);\nALTER TABLE t DROP INDEX i, DROP INDEX i;\nALTER TABLE t DROP FOREIGN KEY fk1, DROP FOREIGN KEY fk1;\nALTER TABLE t DROP PRIMARY KEY, DROP PRIMARY KEY;\nALTER TABLE t DROP PRIMARY KEY, DROP INDEX `PRIMARY`;", complete: true},
	{name: "foreign keys", change: "CREATE TABLE y0 (a int, FOREIGN KEY (a) REFERENCES v (id));\nCREATE TABLE y00 (a int, CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id));\nALTER TABLE nokey DROP FOREIGN KEY fk1;\nALTER TABLE nokey ADD CONSTRAINT FK1 FOREIGN KEY (a) REFERENCES r (id);\nALTER TABLE t DROP FOREIGN KEY nosuch;\nALTER TABLE t DROP FOREIGN KEY fk1;\nALTER TABLE t DROP FOREIGN KEY fk1;\nCREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET foreign_key_checks = 0;\nCREATE TABLE y (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET foreign_key_checks = 1;\nCREATE TABLE z (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nCREATE TABLE w (id int PRIMARY KEY, p int, FOREIGN KEY (p) REFERENCES w (id));", complete: true},
	// The CONSTRAINT symbol names a foreign key; the name after FOREIGN KEY
	// names only its index, and without a symbol the foreign key's name is
	// generated. A long name there counts only without a symbol.
	{name: "a foreign key's name and its index's", change: "CREATE TABLE x (a int, CONSTRAINT cx FOREIGN KEY fx (a) REFERENCES r (id));\nALTER TABLE x DROP FOREIGN KEY cx;\nALTER TABLE x DROP FOREIGN KEY cx;\nALTER TABLE x DROP INDEX cx;\nCREATE TABLE y (a int, FOREIGN KEY fy (a) REFERENCES r (id));\nALTER TABLE y DROP FOREIGN KEY y_ibfk_1;\nALTER TABLE y DROP INDEX fy;\nCREATE TABLE z (a int, CONSTRAINT fy FOREIGN KEY (a) REFERENCES r (id));\nALTER TABLE nokey ADD CONSTRAINT nk FOREIGN KEY fk1 (a) REFERENCES r (id);\nALTER TABLE nokey ADD CONSTRAINT nk2 FOREIGN KEY fk1 (a) REFERENCES r (id), ADD CONSTRAINT nk3 FOREIGN KEY fk1 (a) REFERENCES r (id);\nCREATE TABLE w (a int, CONSTRAINT cw FOREIGN KEY " + strings.Repeat("f", 65) + " (a) REFERENCES r (id));\nCREATE TABLE w2 (a int, FOREIGN KEY " + strings.Repeat("f", 65) + " (a) REFERENCES r (id));\nCREATE TABLE w3 (a int, CONSTRAINT fk1 FOREIGN KEY fw (a) REFERENCES r (id));", complete: true},
	// An ALTER TABLE that also renames its table resolves a parent by rules
	// of its own: in the database the table moves to, and the old name as
	// the table itself.
	{name: "a parent beside a RENAME", change: "CREATE DATABASE q;\nCREATE TABLE q.p2 (id int PRIMARY KEY);\nCREATE TABLE m (a int);\nALTER TABLE m RENAME TO q.m, ADD FOREIGN KEY (a) REFERENCES p2 (id);\nCREATE TABLE m2 (id int PRIMARY KEY, a int);\nALTER TABLE m2 RENAME TO m3, ADD FOREIGN KEY (a) REFERENCES m2 (id);\nCREATE TABLE m4 (id int PRIMARY KEY, a int);\nALTER TABLE m4 RENAME TO m5, ADD FOREIGN KEY (a) REFERENCES m5 (id);"},
	{name: "an unqualified parent is in the child's database", change: "CREATE DATABASE q;\nCREATE TABLE q.parent (id int PRIMARY KEY);\nCREATE TABLE q.child (id int, FOREIGN KEY (id) REFERENCES parent (id));\nALTER TABLE q.child ADD CONSTRAINT c2 FOREIGN KEY (id) REFERENCES parent (id);\nCREATE TABLE q.orphan (id int, FOREIGN KEY (id) REFERENCES nosuch (id));", complete: true},
	// An engine other than InnoDB parses foreign keys and ignores them.
	{name: "an engine that ignores foreign keys", setup: "CREATE TABLE my (id int PRIMARY KEY, a int) ENGINE=MyISAM;", change: "ALTER TABLE my DROP FOREIGN KEY nosuch;\nALTER TABLE my ADD CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES nosuch (id);\nCREATE TABLE m2 (a int, CONSTRAINT mf FOREIGN KEY (a) REFERENCES nosuch (id), CONSTRAINT mf FOREIGN KEY (a) REFERENCES r (id)) ENGINE=MyISAM;\nCREATE TABLE ok (a int, CONSTRAINT mf FOREIGN KEY (a) REFERENCES r (id));\nCREATE TABLE m3 LIKE my;\nALTER TABLE m3 ADD CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id);\nCREATE TABLE inn (id int PRIMARY KEY, a int);\nALTER TABLE inn ENGINE=MyISAM;\nALTER TABLE inn ADD CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES nosuch (id);\nALTER TABLE inn DROP FOREIGN KEY whatever;\nALTER TABLE inn ENGINE=InnoDB;\nALTER TABLE inn DROP FOREIGN KEY whatever;"},
	{name: "column names a statement adds", setup: "CREATE TABLE cols (a int, b int, c int);", change: "ALTER TABLE cols RENAME COLUMN a TO z, RENAME COLUMN b TO z;\nALTER TABLE cols CHANGE a z int, CHANGE b z int;\nALTER TABLE cols ADD COLUMN z int, RENAME COLUMN a TO z;\nALTER TABLE cols CHANGE a z int, ADD COLUMN Z int;\nALTER TABLE cols RENAME COLUMN a TO b, RENAME COLUMN b TO a;\nALTER TABLE cols ADD COLUMN b2 int AFTER b;\nALTER TABLE cols RENAME COLUMN a TO b, RENAME COLUMN b TO y;\nALTER TABLE cols ADD COLUMN y2 int AFTER y, ADD COLUMN b3 int AFTER b;\nALTER TABLE cols ADD COLUMN a int;\nALTER TABLE cols ADD KEY i (a), ADD KEY j (b);\nALTER TABLE cols RENAME INDEX i TO j, RENAME INDEX j TO i;\nALTER TABLE cols DROP INDEX i, DROP INDEX j;\nALTER TABLE cols ADD KEY i (a), ADD KEY j (b);\nALTER TABLE cols RENAME INDEX i TO j, DROP INDEX j;\nALTER TABLE cols DROP INDEX j;\nALTER TABLE cols DROP INDEX j;\nALTER TABLE cols CHANGE a A int, ADD COLUMN d int;\nALTER TABLE cols MODIFY a int PRIMARY KEY, MODIFY b int PRIMARY KEY;\nALTER TABLE cols CHANGE a a int PRIMARY KEY, ADD PRIMARY KEY (b);\nALTER TABLE cols MODIFY a int NOT NULL PRIMARY KEY, ADD COLUMN e int PRIMARY KEY;", complete: true},
	{name: "a temporary table is no parent", change: "CREATE TEMPORARY TABLE tp (id int PRIMARY KEY);\nCREATE TABLE y1 (a int, FOREIGN KEY (a) REFERENCES tp (id));\nCREATE TEMPORARY TABLE r (id int PRIMARY KEY);\nCREATE TABLE y2 (a int, FOREIGN KEY (a) REFERENCES r (id));", complete: true},
	{name: "foreign keys named twice", change: "CREATE TABLE x (a int, b int, CONSTRAINT f FOREIGN KEY (a) REFERENCES r (id), CONSTRAINT f FOREIGN KEY (b) REFERENCES r (id));\nCREATE TABLE x (a int, b int, CONSTRAINT f FOREIGN KEY (a) REFERENCES r (id), CONSTRAINT F FOREIGN KEY (a) REFERENCES r (id));\nCREATE TABLE x (a int, b int);\nALTER TABLE x ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES r (id), ADD CONSTRAINT F FOREIGN KEY (b) REFERENCES r (id);", complete: true},
	// RENAME TABLE renames the foreign keys named <table>_ibfk_...
	{name: "renamed generated foreign key names", change: "CREATE TABLE g (id int PRIMARY KEY, b int, FOREIGN KEY (b) REFERENCES r (id));\nRENAME TABLE g TO h;\nALTER TABLE nokey ADD CONSTRAINT g_ibfk_1 FOREIGN KEY (a) REFERENCES r (id);\nALTER TABLE h DROP FOREIGN KEY h_ibfk_1;\nALTER TABLE h DROP FOREIGN KEY h_ibfk_1;\nRENAME TABLE child TO kid;\nALTER TABLE kid DROP FOREIGN KEY kid_ibfk_1;\nALTER TABLE kid DROP FOREIGN KEY kid_ibfk_1;\nALTER TABLE kid RENAME TO c2;\nCREATE TABLE child (id int PRIMARY KEY, b int, CONSTRAINT child_ibfk_1 FOREIGN KEY (b) REFERENCES r (id));", complete: true},
	{name: "a table with no primary key may get an invisible one", change: "CREATE TABLE g (a int);\nALTER TABLE g DROP PRIMARY KEY;\nALTER TABLE g ADD PRIMARY KEY (a);"},
	{name: "the sync may not list an invisible primary key", setup: "SET GLOBAL show_gipk_in_create_table_and_information_schema = OFF;\nSET SESSION sql_generate_invisible_primary_key = ON;\nCREATE TABLE gk (a int);", change: "ALTER TABLE gk ADD COLUMN x int AFTER my_row_id;\nALTER TABLE gk ADD COLUMN my_row_id int;\nALTER TABLE gk ADD PRIMARY KEY (a);"},
	{name: "a view stays in its database", change: "CREATE DATABASE q;\nRENAME TABLE v TO q.v;\nDROP VIEW v;", complete: true},
	{name: "RENAME", change: "RENAME TABLE nosuch TO x;\nRENAME TABLE t TO r;\nRENAME TABLE t TO tmp, r TO t, tmp TO r;\nALTER TABLE r ADD COLUMN a int;\nALTER TABLE t RENAME TO r;\nALTER TABLE t RENAME TO t2;\nALTER TABLE t ADD COLUMN zz int;\nCREATE DATABASE q;\nRENAME TABLE nokey TO q.nokey;\nCREATE TABLE q.nokey (a int);", complete: true},
	// DROP and TRUNCATE.
	{name: "DROP TABLE IF EXISTS leaves a view", setup: "CREATE DATABASE q;\nCREATE VIEW q.v AS SELECT 1 AS a;", change: "DROP TABLE IF EXISTS q.v;\nDROP VIEW q.v;\nDROP VIEW q.v;"},
	{name: "DROP TABLE", change: "DROP TABLE t, nosuch;\nDROP TABLE v;\nDROP TABLE IF EXISTS nosuch, nokey;\nDROP TABLE nokey;\nDROP VIEW t;\nDROP VIEW nosuch;\nDROP VIEW IF EXISTS nosuch, v;\nDROP VIEW v;\nTRUNCATE TABLE nosuch;\nTRUNCATE TABLE v;", complete: true},
	{name: "a temporary table's definition", change: "CREATE TEMPORARY TABLE tmp (a int, a int);\nCREATE TEMPORARY TABLE tmp (a int, KEY k (a), KEY k (a));\nCREATE TEMPORARY TABLE tmp (a int PRIMARY KEY, PRIMARY KEY (a));\nCREATE TEMPORARY TABLE tmp (a int);\nCREATE TEMPORARY TABLE IF NOT EXISTS tmp (a int, a int);\nCREATE TEMPORARY TABLE tmp (a int);", complete: true},
	{name: "temporary tables outlive their database", change: "CREATE DATABASE q;\nCREATE TEMPORARY TABLE q.tmp (a int);\nDROP DATABASE q;\nCREATE DATABASE q;\nDROP TEMPORARY TABLE q.tmp;\nDROP TEMPORARY TABLE q.tmp;", complete: true},
	{name: "temporary tables", change: "CREATE TEMPORARY TABLE t (z int);\nALTER TABLE nokey ADD COLUMN z int;\nINSERT INTO t (z) VALUES (1);\nDROP TABLE t;\nINSERT INTO t (id) VALUES (1);\nDROP TEMPORARY TABLE t;\nDROP TEMPORARY TABLE IF EXISTS t;\nCREATE TEMPORARY TABLE tt (a int);\nCREATE TEMPORARY TABLE tt (a int);\nTRUNCATE TABLE tt;", complete: true},
	// Indexes, views, triggers, routines, events.
	{name: "CREATE and DROP INDEX", change: "CREATE INDEX k ON nosuch (a);\nCREATE INDEX k ON v (id);\nCREATE INDEX i ON t (b);\nCREATE INDEX `PRIMARY` ON t (b);\nDROP INDEX nosuch ON t;\nDROP INDEX i ON nosuch;\nDROP INDEX i ON t;\nDROP INDEX i ON t;", complete: true},
	{name: "views", change: "CREATE VIEW t AS SELECT 1 AS a;\nCREATE VIEW v AS SELECT 1 AS a;\nCREATE OR REPLACE VIEW t AS SELECT 1 AS a;\nCREATE OR REPLACE VIEW v AS SELECT 1 AS a;\nALTER VIEW nosuch AS SELECT 1 AS a;\nALTER VIEW t AS SELECT 1 AS a;\nDROP VIEW IF EXISTS t;\nDROP VIEW t;", complete: true},
	{name: "triggers", change: "CREATE TRIGGER tr BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;\nCREATE TRIGGER tr2 BEFORE INSERT ON nosuch FOR EACH ROW SET NEW.a = 1;\nDROP TRIGGER nosuch;\nDROP TRIGGER tr;\nDROP TRIGGER tr;\nCREATE TRIGGER TR BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;", complete: true},
	{name: "qualified triggers", setup: "CREATE DATABASE q;\nCREATE TABLE q.only_q (id int);\nCREATE TABLE q.t (id int);", change: "CREATE TRIGGER q.tr BEFORE INSERT ON only_q FOR EACH ROW SET NEW.id = 1;\nCREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.id = 1;\nDROP TRIGGER q.tr;\nCREATE TRIGGER q.tr2 BEFORE INSERT ON q.t FOR EACH ROW SET NEW.id = 1;\nCREATE TRIGGER q.tr3 BEFORE INSERT ON shop.t FOR EACH ROW SET NEW.id = 1;\nCREATE TRIGGER tr4 BEFORE INSERT ON q.t FOR EACH ROW SET NEW.id = 1;\nDROP TRIGGER q.tr2;\nDROP TRIGGER q.tr3;\nDROP TRIGGER tr;"},
	{name: "qualified events", setup: "CREATE DATABASE q;\nCREATE EVENT q.e ON SCHEDULE EVERY 1 DAY DO SELECT 2;", change: "DROP EVENT q.e;\nALTER EVENT e COMMENT 'x';\nALTER EVENT q.e COMMENT 'x';\nCREATE EVENT q.f ON SCHEDULE EVERY 1 DAY DO SELECT 3;\nALTER EVENT q.f RENAME TO g;\nALTER EVENT g RENAME TO q.h;\nALTER EVENT q.h COMMENT 'y';\nCREATE EVENT h ON SCHEDULE EVERY 1 DAY DO SELECT 5;\nCREATE EVENT q.h ON SCHEDULE EVERY 1 DAY DO SELECT 4;\nDROP EVENT q.h;\nDROP EVENT h;"},
	{name: "routines and events", change: "CREATE PROCEDURE p() SELECT 1;\nCREATE PROCEDURE P() SELECT 1;\nCREATE FUNCTION p() RETURNS int DETERMINISTIC RETURN 1;\nCREATE FUNCTION f() RETURNS int DETERMINISTIC RETURN 1;\nDROP PROCEDURE nosuch;\nDROP FUNCTION shop.nosuch;\nALTER PROCEDURE nosuch COMMENT 'x';\nCREATE EVENT E ON SCHEDULE EVERY 1 DAY DO SELECT 1;\nDROP EVENT nosuch;\nALTER EVENT nosuch COMMENT 'x';\nALTER EVENT e RENAME TO e2;\nDROP EVENT e;\nCREATE EVENT `shop.e2` ON SCHEDULE EVERY 1 DAY DO SELECT 1;\nDROP EVENT `shop.e2`;\nDROP EVENT `shop.e2`;", complete: true},
	{name: "programs that set variables", change: "CREATE PROCEDURE p() SET zzz = 1;\nCREATE PROCEDURE p2() BEGIN DECLARE x INT; SET x = 1, SESSION zzz = 1; END;\nCREATE FUNCTION f() RETURNS int DETERMINISTIC BEGIN SET zzz = 1; RETURN 1; END;\nCREATE TRIGGER tr2 BEFORE INSERT ON nosuch FOR EACH ROW SET zzz = 1;\nCREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SET zzz = 1;\nALTER EVENT nosuch DO SET @@zzz = 1;\nCREATE PROCEDURE p2(x INT) BEGIN DECLARE y INT; SET x = 1, y = 2, sql_mode = '', @z = 3; END;\nCREATE TRIGGER tr2 BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;", complete: true},
	// An unqualified DROP FUNCTION drops a loadable function of the name
	// first, which the sync does not list.
	{name: "loadable functions", change: "CREATE FUNCTION service_get_read_locks RETURNS INT SONAME 'locking_service.so';\nDROP FUNCTION service_get_read_locks;\nDROP FUNCTION shop.service_get_read_locks;\nCREATE FUNCTION service_get_read_locks RETURNS INT SONAME 'locking_service.so';\nCREATE FUNCTION service_get_read_locks() RETURNS int DETERMINISTIC RETURN 1;\nDROP FUNCTION service_get_read_locks;\nDROP FUNCTION shop.service_get_read_locks;\nDROP FUNCTION shop.service_get_read_locks;", complete: true},
	// DML.
	{name: "DML targets", change: "INSERT INTO nosuch VALUES (1);\nUPDATE nosuch SET a = 1;\nDELETE FROM nosuch;\nREPLACE INTO nosuch VALUES (1);\nINSERT INTO v VALUES (1);\nINSERT INTO nokey VALUES (1);", complete: true},
	// Name case: tables and databases fold only under lower_case_table_names
	// 1; the other spaces always fold, triggers aside.
	{name: "name case", change: "CREATE TABLE T (a int);\nDROP TABLE NOKEY;\nCREATE DATABASE Q;\nCREATE DATABASE q;\nCREATE TABLE Q.x (a int);\nCREATE TABLE q.X (a int);\nALTER TABLE R ADD COLUMN ID int;\nCREATE VIEW V AS SELECT 1 AS a;\nDROP PROCEDURE P;\nDROP FUNCTION F;\nDROP EVENT E;\nDROP TRIGGER TR;\nCREATE TRIGGER Tr BEFORE INSERT ON r FOR EACH ROW SET NEW.id = 1;", complete: true},
	// Names outside ASCII: MySQL compares them by rules of its own per space
	// (spec §2), and takes some for ASCII names, so the walk follows none.
	// CAFé is café as a column and KÉ is ké as an index; the Kelvin sign is
	// k as a column and an index, and é is e as a routine, an event, and a
	// trigger.
	{name: "names outside ASCII", change: "CREATE TABLE x (id int, café int, KEY ké (id));\nALTER TABLE x DROP COLUMN CAFé;\nALTER TABLE x DROP INDEX KÉ;\nALTER TABLE x DROP INDEX Ké;\nALTER TABLE x DROP COLUMN zz;"},
	{name: "an ASCII name may be one outside ASCII", setup: "CREATE TABLE kel (`\u212a` int, a int, KEY `\u212a` (a));\nCREATE PROCEDURE `pé`() SELECT 1;\nCREATE FUNCTION `fé`() RETURNS int DETERMINISTIC RETURN 1;\nCREATE EVENT `eé` ON SCHEDULE EVERY 1 DAY DO SELECT 1;\nCREATE TRIGGER `tré` BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;", change: "ALTER TABLE kel DROP COLUMN k;\nALTER TABLE kel DROP INDEX k;\nDROP PROCEDURE pe;\nDROP FUNCTION shop.fe;\nDROP EVENT ee;\nDROP TRIGGER tre;\nALTER TABLE kel DROP COLUMN zz;\nDROP PROCEDURE nosuch;\nALTER TABLE t DROP COLUMN zz;"},
	// Each assignment of a SET has a scope of its own (spec §4): an
	// unprefixed one the statement's, an @@session or bare @@ one the
	// session's. A global assignment leaves the session's checks as they
	// are; resetWalk sets the global back.
	{name: "SET foreign_key_checks in each assignment's scope", change: "SET GLOBAL foreign_key_checks = 1, @@session.foreign_key_checks = 0;\nCREATE TABLE y (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET GLOBAL foreign_key_checks = 1, @@foreign_key_checks = 1;\nCREATE TABLE z (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET @@global.foreign_key_checks = 1, foreign_key_checks = 0;\nCREATE TABLE z2 (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET GLOBAL foreign_key_checks = 1;\nCREATE TABLE z3 (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET foreign_key_checks = 1;\nSET GLOBAL foreign_key_checks = 0;\nCREATE TABLE z4 (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET GLOBAL foreign_key_checks = 1, foreign_key_checks = 0;\nCREATE TABLE w (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", complete: true},
	{name: "SET foreign_key_checks under a later scope", change: "SET @a = 1, GLOBAL foreign_key_checks = 0;\nCREATE TABLE y (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET GLOBAL foreign_key_checks = 1, SESSION foreign_key_checks = 0;\nCREATE TABLE z (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET SESSION foreign_key_checks = 1, GLOBAL foreign_key_checks = 1, foreign_key_checks = 0;\nCREATE TABLE w (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", complete: true},
	// What the walk leaves Unknown by design (spec §6): databases other than
	// the target, the tables a query reads, generated index names, foreign
	// key names held per database, a primary key GIPK may have added, a key
	// two parts of one ALTER TABLE both change, and a function an
	// unqualified DROP FUNCTION may find loaded.
	{name: "unknown by design", change: "DROP FUNCTION nosuch;\nDROP DATABASE nosuch;\nRENAME TABLE t TO nodb.t;\nCREATE VIEW nodb.w AS SELECT 1 AS a;\nCREATE TABLE x AS SELECT * FROM nosuch;\nCREATE TABLE x (a int, b int UNIQUE);\nALTER TABLE x DROP INDEX zz;\nCREATE TABLE y (a int, CONSTRAINT fy FOREIGN KEY (a) REFERENCES r (id));\nCREATE TABLE z LIKE y;\nALTER TABLE z DROP FOREIGN KEY fy;\nALTER TABLE nokey DROP PRIMARY KEY;\nALTER TABLE t ADD COLUMN z int, DROP COLUMN z;\nALTER TABLE t ADD INDEX j (b), DROP INDEX j;\nALTER TABLE t ADD COLUMN x int, RENAME COLUMN x TO y;"},
	{name: "a trigger of another database may create a temporary table", setup: "DROP TRIGGER tr;\nCREATE DATABASE q;\nCREATE TABLE q.o (a int);\nCREATE TRIGGER q.ot BEFORE INSERT ON q.o FOR EACH ROW CREATE TEMPORARY TABLE IF NOT EXISTS shop.made (a int);", change: "INSERT INTO q.o VALUES (1);\nDROP TEMPORARY TABLE made;\nDROP TEMPORARY TABLE made;"},
	{name: "a query's function may create a temporary table", setup: "CREATE FUNCTION mk() RETURNS int DETERMINISTIC BEGIN CREATE TEMPORARY TABLE IF NOT EXISTS made (a int); RETURN 1; END;", change: "CREATE TABLE c AS SELECT mk() AS x;\nDROP TEMPORARY TABLE made;\nDROP TEMPORARY TABLE made;"},
	// A stored function may create a temporary table when a view's query
	// calls it, and an unqualified call after USE runs one of that
	// database. A call before a base table read in one query counts too.
	{name: "a function a view or another database holds may create a temporary table", setup: "CREATE DATABASE q;\nCREATE FUNCTION q.mk() RETURNS int DETERMINISTIC BEGIN CREATE TEMPORARY TABLE IF NOT EXISTS shop.made (a int); RETURN 1; END;\nCREATE FUNCTION q.mk2() RETURNS int DETERMINISTIC BEGIN CREATE TEMPORARY TABLE IF NOT EXISTS shop.made2 (a int); RETURN 1; END;\nCREATE FUNCTION q.mk3() RETURNS int DETERMINISTIC BEGIN CREATE TEMPORARY TABLE IF NOT EXISTS shop.made3 (a int); RETURN 1; END;\nCREATE FUNCTION q.mk4() RETURNS int DETERMINISTIC BEGIN CREATE TEMPORARY TABLE IF NOT EXISTS shop.made4 (a int); RETURN 1; END;\nCREATE VIEW vv AS SELECT q.mk() AS x;\nCREATE VIEW q.qv AS SELECT q.mk3() AS x;\nINSERT INTO nokey VALUES (1);", change: "SELECT q.mk4() FROM nokey;\nDROP TEMPORARY TABLE made4;\nSELECT * FROM vv;\nDROP TEMPORARY TABLE made;\nUSE q;\nSELECT mk2();\nUSE shop;\nDROP TEMPORARY TABLE made2;\nINSERT INTO nokey SELECT x FROM q.qv;\nDROP TEMPORARY TABLE made3;\nDROP TEMPORARY TABLE made3;", complete: true},
	{name: "a trigger may create a temporary table", change: "CREATE TRIGGER tt BEFORE INSERT ON nokey FOR EACH ROW CREATE TEMPORARY TABLE IF NOT EXISTS shadow (a int);\nINSERT INTO nokey VALUES (1);\nINSERT INTO shadow VALUES (1);\nDROP TABLE shadow;"},
}

// walkServer is one MySQL configuration the oracle runs on: a role of
// mysql/testdata/pins.tsv, and its lower_case_table_names.
type walkServer struct {
	role string
	lctn int
}

var (
	walkDefault = walkServer{role: testcontainer.Default}
	walkFolded  = walkServer{role: testcontainer.Folded, lctn: 1}
	walk84      = walkServer{role: testcontainer.MySQL84}
)

// The oracle replays its tapes (testdata/tapes) and starts no server. A
// recording asks the pinned ones:
//
//	OMNI_RECORD=1 go test ./mysql/review/ -run '^TestWalkThrough' -timeout 30m
//
// A case takes three connections, each a stream of its tape: one sets the
// database up and closes, so its temporary tables and session settings end
// before the change; one syncs the target and then lists the server's objects
// around every statement; and the change runs on the third, as Bytebase runs
// it. What they send follows from the case and the server's answers alone,
// never from what the walk reports, so a change to the walk replays.

func TestWalkThroughAgainstMySQL(t *testing.T) {
	runWalkCases(t, walkDefault)
}

// TestWalkThroughAgainstMySQLFolded runs the cases with lower_case_table_names=1,
// where table and database names fold.
func TestWalkThroughAgainstMySQLFolded(t *testing.T) {
	runWalkCases(t, walkFolded)
}

func TestWalkThroughAgainstMySQL84(t *testing.T) {
	runWalkCases(t, walk84)
}

func runWalkCases(t *testing.T, s walkServer) {
	var found, rejected int
	for _, tt := range walkCases {
		t.Run(tt.name, func(t *testing.T) {
			f, r := judgeWalk(t, s, walkBase+tt.setup, tt.change, tt.complete, false)
			found += f
			rejected += r
		})
	}
	t.Logf("found %d of the %d statements the server rejects", found, rejected)
}

// mustExec runs statements on db and fails the test at the first one the server
// refuses.
func mustExec(t testing.TB, db *sql.DB, stmts ...string) {
	t.Helper()
	for _, q := range stmts {
		if _, err := db.ExecContext(context.Background(), q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
}

// splitWalk splits a change into its statements, each with its ';' so
// the statements joined again are a change.
func splitWalk(sql string) []string {
	var out []string
	for _, seg := range parser.Split(sql) {
		if seg.Empty() {
			continue
		}
		if text := strings.TrimSpace(seg.Text); text != "" {
			out = append(out, text+";")
		}
	}
	return out
}

// judgeWalk empties the server, sets shop up from base, syncs it, and runs
// the change on a session of its own with shop selected, as Bytebase runs it,
// holding the walk to it (walktest.Judge). With lenient, a base statement the
// server refuses is passed over: a sweep's base is random.
func judgeWalk(t *testing.T, s walkServer, base, change string, complete, lenient bool) (found, rejected int) {
	t.Helper()
	ctx := context.Background()
	setup := testcontainer.OpenEmptyWith(t, testcontainer.Options{Role: s.role})
	mustExec(t, setup, "CREATE DATABASE shop", "USE shop")
	for _, q := range splitWalk(base) {
		if _, err := setup.ExecContext(ctx, q); err != nil {
			var me *gomysql.MySQLError
			if !lenient || !errors.As(err, &me) {
				t.Fatalf("base %s: %v", q, err)
			}
		}
	}
	// The setup's temporary tables and session settings end with its session.
	if err := setup.Close(); err != nil {
		t.Fatal(err)
	}

	catalog := testcontainer.OpenRoot(t, testcontainer.Options{Role: s.role, MultiStatements: true})
	mustExec(t, catalog, "SET SESSION group_concat_max_len = 16777216")
	schema := walkSync(t, catalog)

	// The session checks foreign keys, as the target says: one opened while
	// a change had the global foreign_key_checks off starts with them off.
	session := testcontainer.OpenRoot(t, testcontainer.Options{Role: s.role})
	mustExec(t, session, "USE shop", "SET foreign_key_checks = 1")
	e := &mysqlEngine{
		session: session,
		catalog: catalog,
		fold:    s.lctn != 0,
		target: review.Target{
			Schema:              schema,
			LowerCaseTableNames: s.lctn,
			ForeignKeyChecks:    review.SwitchOn,
		},
	}
	return walktest.Judge(t, e, change, complete)
}

// mysqlEngine is the oracle's MySQL side of one change (walktest.Lister).
// MySQL commits DDL as it runs, so a rejected statement leaves the database
// as it was only through its own atomicity, which the list taken before and
// after it shows.
type mysqlEngine struct {
	// session is the change's session, and catalog the connection that
	// lists the server's objects.
	session *sql.DB
	catalog *sql.DB
	fold    bool
	target  review.Target
	// reported is the statement of the finding Report returned last, which
	// walktest passes to Codes next.
	reported string
}

func (e *mysqlEngine) Statements(change string) []string { return splitWalk(change) }

// exec runs one statement on the change's session.
func (e *mysqlEngine) exec(stmt string) error {
	_, err := e.session.ExecContext(context.Background(), stmt)
	return err
}

func (e *mysqlEngine) Exec(t testing.TB, stmt string) walktest.Outcome {
	t.Helper()
	if err := e.exec(stmt); err != nil {
		var me *gomysql.MySQLError
		if !errors.As(err, &me) {
			t.Fatalf("%s: %v", stmt, err)
		}
		return walktest.Outcome{Code: strconv.Itoa(int(me.Number)), Message: me.Message}
	}
	return walktest.Outcome{}
}

func (e *mysqlEngine) Report(t testing.TB, change string) *walktest.Finding {
	t.Helper()
	if strings.TrimSpace(change) == "" {
		return nil
	}
	result, err := Review(context.Background(), change, review.Options{Rules: []review.Rule{review.WalkThrough}}, []review.Target{e.target})
	if err != nil {
		t.Fatalf("Review: %v", err)
	}
	var out *walktest.Finding
	for _, f := range result.Findings {
		if err := review.CheckCodes(f); err != nil {
			t.Error(err)
		}
		switch f.Rule {
		case review.Syntax:
			t.Fatalf("syntax: %s\n%s", f.Message, change)
		case review.WalkThrough:
			if out != nil {
				t.Errorf("more than one finding: %q and %q", out.Message, f.Message)
			}
			out = &walktest.Finding{Statement: f.Statement, Message: f.Message}
		}
	}
	e.reported = ""
	if stmts := e.Statements(change); out != nil && out.Statement < len(stmts) {
		e.reported = stmts[out.Statement]
	}
	return out
}

func (e *mysqlEngine) Violation(t testing.TB, change string) *walk.Violation {
	t.Helper()
	stmts, syntax := parse(change, statementRanges(change))
	if syntax != nil {
		t.Fatalf("syntax: %s", syntax.Message)
	}
	v, err := walkThrough(context.Background(), change, stmts, e.target)
	if err != nil || v == nil {
		t.Fatalf("no violation for a change Review reports on (%v):\n%s", err, change)
	}
	return v
}

// walkCodes maps a finding's message to the MySQL errors it stands for
// (5.7's codes included). Where one text stands for several statements'
// errors, the statement it is on (leads) tells them apart: DROP TABLE and
// TRUNCATE refuse a view as a missing table, and ALTER VIEW reports a
// missing view as a missing table.
var walkCodes = []struct {
	match func(m, stmt string) bool
	codes []string
}{
	{func(m, _ string) bool { return strings.HasPrefix(m, "An event's `EVERY` interval ") }, []string{"1542"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "An event's `ENDS` comes before ") }, []string{"1543"}},
	// Columns, keys, and CHECK constraints (walk_lower_columns.go).
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Check constraint ") && strings.Contains(m, " already exists in ")
	}, []string{"3822"}},
	{func(m, _ string) bool {
		return strings.HasSuffix(m, " can't change between a virtual generated column and a stored or plain one.")
	}, []string{"3106"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Generated column ") && strings.HasSuffix(m, " can't take a default.")
	}, []string{"1221"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Generated column ") && strings.Contains(m, ", whose value isn't deterministic.")
	}, []string{"3763"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A `CHECK` constraint can't call ") }, []string{"3814"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A functional key part can't call ") }, []string{"3758"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Generated column ") && strings.Contains(m, " can't read `AUTO_INCREMENT` column ")
	}, []string{"3109"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "A `CHECK` constraint can't read `AUTO_INCREMENT` column ")
	}, []string{"3818"}},
	{func(m, _ string) bool { return m == "A primary key can't have a functional key part." }, []string{"3756"}},
	{func(m, _ string) bool { return m == "A primary key can't be invisible." }, []string{"3522"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " must have at least one visible column.") }, []string{"4028"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, "'s limit for its type; use ")
	}, []string{"1074"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, " twice in its `")
	}, []string{"1291"}},
	// A view's query (walk_lower_query.go).
	{func(m, _ string) bool {
		return strings.HasSuffix(m, " literal.") && strings.Contains(m, " isn't a valid ")
	}, []string{"1525"}},
	{func(m, _ string) bool { return m == "A view's query can't read a variable." }, []string{"1351"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A view's query can't hold an `INTO` clause") }, []string{"1350"}},
	{func(m, _ string) bool { return strings.Contains(m, " takes a number, not ") }, []string{"1327"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "The locking clause names ") }, []string{"3568"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "The select list's ") }, []string{"1051"}},
	// Table options (walk_lower_options.go).
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Character set ") && strings.HasSuffix(m, " doesn't exist.")
	}, []string{"1115"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "MySQL has no storage engine ") }, []string{"1286"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Collation ") && strings.Contains(m, " isn't one of character set ")
	}, []string{"1253", "1302"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " has no secondary engine.") }, []string{"3889"}},
	// Partitioning (walk_lower_partition.go).
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition ") && (strings.Contains(m, " can't take a `VALUES` bound") || strings.Contains(m, " can't take `VALUES "))
	}, []string{"1480"}},
	{func(m, _ string) bool { return m == "`MAXVALUE` can only bound the last partition." }, []string{"1481"}},
	{func(m, _ string) bool {
		return strings.HasSuffix(m, "'s bound must be greater than the partition's before it.")
	}, []string{"1493"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "The partitions' `VALUES IN` name ") }, []string{"1495"}},
	{func(m, _ string) bool { return m == "`REORGANIZE PARTITION` must name consecutive partitions." }, []string{"1519"}},
	{func(m, _ string) bool { return saysTwice(m, "partition", "names") }, []string{"1517"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition column ") && strings.HasSuffix(m, ", and the partitioning function must be an integer.")
	}, []string{"1659"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, ", which no partitioning can read.") }, []string{"1502"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`DROP PARTITION` works only on ") }, []string{"1512"}},
	{func(m, stmt string) bool {
		return partitionNotFound(m) && strings.Contains(strings.ToUpper(stmt), "DROP PARTITION")
	}, []string{"1507"}},
	{func(m, _ string) bool { return partitionNotFound(m) }, []string{"1735"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`COALESCE PARTITION` must remove ") }, []string{"1515"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`REORGANIZE PARTITION` of `HASH` or `KEY` ") }, []string{"1510"}},
	{func(m, _ string) bool {
		return strings.Contains(m, " is partitioned, and a partition can be exchanged ")
	}, []string{"1732"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Check constraint ") && strings.HasSuffix(m, ", which can't be dropped or renamed.")
	}, []string{"3959"}},
	// Foreign keys (walk_lower_fk.go).
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, " is referenced by foreign key ")
	}, []string{"1829"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, ", types that don't match.") }, []string{"3780"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, ", character sets that don't match.") }, []string{"3780"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Referenced table ") && strings.HasSuffix(m, " for the foreign key.")
	}, []string{"1822", "6125"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.HasSuffix(m, " sets it `NULL`.")
	}, []string{"1830"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Stored generated column ") && strings.HasSuffix(m, " can't take a foreign key that sets or cascades it.")
	}, []string{"3104"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " of a `SPATIAL` index must be `NOT NULL`.") }, []string{"1252"}},
	{func(m, _ string) bool {
		return strings.HasSuffix(m, " can't change its SRID while a `SPATIAL` index holds it.")
	}, []string{"3644"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Referenced column ") }, []string{"3734"}},
	{func(m, stmt string) bool {
		return strings.Contains(m, " is referenced by foreign key ") && leads(stmt, "TRUNCATE")
	}, []string{"1701"}},
	{func(m, _ string) bool { return strings.Contains(m, " is referenced by foreign key ") }, []string{"3730"}},
	{func(m, _ string) bool { return strings.Contains(m, " keeps no foreign keys.") }, []string{"3776"}},
	// ALGORITHM and LOCK (walk_lower_algorithm.go).
	{func(m, _ string) bool { return strings.HasPrefix(m, "`ALGORITHM=INSTANT` can't take `LOCK=") }, []string{"1221"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`ALGORITHM=COPY` needs a lock") }, []string{"1846"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "InnoDB can't ") }, []string{"1845", "1846"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A view's query can't hold a parameter marker ") }, []string{"1064", "1351"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Window ") && strings.HasSuffix(m, " is defined twice.")
	}, []string{"3591"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Window ") && strings.Contains(m, " isn't defined in ")
	}, []string{"3579"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " takes a constant, not a column.") }, []string{"1210"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`GROUPING()` needs ") }, []string{"1111"}},
	{func(m, _ string) bool { return strings.Contains(m, " takes geometry values, ") }, []string{"1367"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`JSON_VALUE` reads ") }, []string{"3146"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "`CAST(... AT TIME ZONE ...)` takes a `TIMESTAMP`")
	}, []string{"3998"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`CAST(... AT TIME ZONE ...)` takes only ") }, []string{"1298", "3998"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A select item can't be a row of ") }, []string{"1241"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A view can't take `DEFAULT(") }, []string{"1143", "1364"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " query needs the same number of columns.") }, []string{"1136"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " needs at least one column.") }, []string{"3942"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " can't take `DEFAULT`.") }, []string{"3943"}},
	{func(m, _ string) bool {
		return strings.HasSuffix(m, " window frame.") && strings.HasPrefix(m, "MySQL doesn't support ")
	}, []string{"1235"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " can't take an `INTERVAL` bound.") }, []string{"3596"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A window frame can't start at ") }, []string{"3584"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A window frame can't end at ") }, []string{"3585"}},
	{func(m, _ string) bool { return m == "A window frame can't end before it starts." }, []string{"3586"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Temporary table ") && strings.HasSuffix(m, " already exists.")
	}, []string{"1050"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Temporary table ") }, []string{"1051"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Referenced table ") || strings.HasSuffix(m, ", not a table a foreign key can reference.")
	}, []string{"1824", "1215"}},
	{func(m, _ string) bool { return saysTwice(m, "foreign key", "declares", "adds") }, []string{"1826", "1061"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "MySQL doesn't accept `RENAME TABLE` of view ") }, []string{"1450"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Foreign key in ") && strings.HasSuffix(m, " must name matching referenced columns.")
	}, []string{"1239"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Foreign key ") && strings.HasSuffix(m, " already exists.")
	}, []string{"1826", "1022"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Foreign key ") || saysTwice(m, "foreign key", "drops")
	}, []string{"1091"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Table ") && strings.HasSuffix(m, " must have at least one column.")
	}, []string{"4028"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Table ") && (strings.HasSuffix(m, " cannot exchange a partition with itself.") || strings.HasSuffix(m, " cannot be created LIKE itself."))
	}, []string{"1066"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Table ") && strings.HasSuffix(m, " is not partitioned.")
	}, []string{"1505"}},
	{func(m, _ string) bool {
		return (strings.HasPrefix(m, "Table ") || strings.HasPrefix(m, "View ")) && strings.HasSuffix(m, " already exists.") ||
			strings.HasPrefix(m, "The name ") && strings.HasSuffix(m, " is already taken.")
	}, []string{"1050"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " already has a primary key.") }, []string{"1068"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " has no primary key.") }, []string{"1091"}},
	{func(m, stmt string) bool {
		return strings.HasSuffix(m, ", not a table.") && leads(stmt, "DROP TABLE", "DROP TABLES", "TRUNCATE")
	}, []string{"1146", "1051", "1017"}},
	{func(m, _ string) bool {
		return (strings.HasPrefix(m, "Table ") || strings.HasPrefix(m, "`")) && strings.HasSuffix(m, " doesn't exist.")
	}, []string{"1146", "1051", "1017"}},
	{func(m, stmt string) bool { return strings.HasPrefix(m, "View ") && leads(stmt, "ALTER") }, []string{"1146", "1051", "1017"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "View ") }, []string{"1051"}},
	{func(m, _ string) bool { return saysWrongKind(m) }, []string{"1347"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Database ") && strings.HasSuffix(m, " already exists.")
	}, []string{"1007"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Database ") }, []string{"1049", "1008", "1025"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "No database is selected for ") }, []string{"1046"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, " has a display width or length ")
	}, []string{"1439"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Column ") && strings.Contains(m, "`SRID`") }, []string{"1221"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Column ") && strings.Contains(m, "`ON UPDATE`") }, []string{"1294"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.HasSuffix(m, " has an invalid default value.")
	}, []string{"1067"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, "`AUTO_INCREMENT`")
	}, []string{"1075"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Column ") && strings.Contains(m, "`FULLTEXT`") }, []string{"1283"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Column ") && strings.Contains(m, "`SPATIAL`") }, []string{"1687"}},
	{func(m, _ string) bool { return m == spatialOnePart }, []string{"1070"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.HasSuffix(m, " cannot use an index prefix length.")
	}, []string{"1089"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.HasSuffix(m, " is used by the table's partitioning function.")
	}, []string{"3855"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.HasSuffix(m, " is needed by a foreign key constraint.")
	}, []string{"1828"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, " already exists in ") || saysTwice(m, "column", "declares", "adds", "drops")
	}, []string{"1060", "1091"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Column ") }, []string{"1054", "1091"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Index ") && strings.HasSuffix(m, " is needed by a foreign key constraint.")
	}, []string{"1553"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Index ") && strings.Contains(m, " already exists in ") || saysTwice(m, "index", "declares", "adds")
	}, []string{"1061"}},
	{func(m, _ string) bool { return m == reservedPrimary }, []string{"1280"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Index ") || saysTwice(m, "index", "drops") || m == "This statement drops the primary key twice."
	}, []string{"1091", "1176"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Trigger ") && strings.HasSuffix(m, " already exists.")
	}, []string{"1359"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Trigger ") }, []string{"1360"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "System variable ") }, []string{"1193"}},
	{func(m, _ string) bool {
		return (strings.HasPrefix(m, "Procedure ") || strings.HasPrefix(m, "Function ")) && strings.HasSuffix(m, " already exists.")
	}, []string{"1304"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Procedure ") || strings.HasPrefix(m, "Function ") }, []string{"1305"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Event ") && strings.HasSuffix(m, " cannot be renamed to the same name.")
	}, []string{"1551"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Event ") && strings.HasSuffix(m, " already exists.")
	}, []string{"1537"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Event ") }, []string{"1539"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "The name ") && strings.HasSuffix(m, "'s 64-character limit.")
	}, []string{"1059"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Spatial reference system requires a ") }, []string{"3708"}},
	{func(m, _ string) bool {
		return strings.Contains(m, "spatial reference system SRID 0")
	}, []string{"3714"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Spatial reference system `NAME` ") }, []string{"3710"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Spatial reference system `DEFINITION` ") }, []string{"3517"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Key column ") && strings.Contains(m, " doesn't exist in ")
	}, []string{"1072"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Partition column ") }, []string{"1488"}},
	{func(m, _ string) bool { return saysTwice(m, "column", "names") }, []string{"1060"}},
	{func(m, _ string) bool { return saysTwice(m, "partition column", "lists") }, []string{"1652"}},
	{func(m, _ string) bool {
		return saysTwice(m, "partition", "adds") || strings.HasPrefix(m, "Partition ") && strings.Contains(m, " already exists in ")
	}, []string{"1517"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition ") && strings.Contains(m, " requires a `VALUES` ")
	}, []string{"1479"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Generated column ") }, []string{"3107"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Default expression of column ") }, []string{"3767"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Check constraint ") && strings.HasSuffix(m, " must be a boolean expression.")
	}, []string{"3812"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Check constraint ") && strings.Contains(m, " doesn't exist in ")
	}, []string{"3821"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Constraint ") && strings.HasSuffix(m, " is not a check constraint.")
	}, []string{"3941"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Constraint ") && strings.Contains(m, " doesn't exist in ")
	}, []string{"3940"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Functional index key part ") }, []string{"3762"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partitioned table ") && strings.Contains(m, "`FULLTEXT`")
	}, []string{"1214"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partitioned table ") && strings.Contains(m, "foreign keys.")
	}, []string{"1506"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Every unique key of ") && strings.Contains(m, "partitioning function.")
	}, []string{"1503"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Each partition must be defined ") }, []string{"1492"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`SUBPARTITION BY` is only supported ") }, []string{"1500"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`REORGANIZE PARTITION` without parameters ") }, []string{"1511"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`COALESCE PARTITION` is only valid ") }, []string{"1509"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Cannot remove all partitions ") }, []string{"1508"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Invalid `ENCRYPTION` option value ") }, []string{"3184"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "InnoDB doesn't support ") }, []string{"1478"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`AUTOEXTEND_SIZE` value ") }, []string{"4025"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`WITH/WITHOUT VALIDATION` requires ") }, []string{"1221"}},
	{func(m, _ string) bool { return strings.Contains(m, "`START TRANSACTION` as a table option.") }, []string{"3979"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Primary key of ") && strings.HasSuffix(m, " is needed by a foreign key constraint.")
	}, []string{"1553"}},
	{func(m, _ string) bool { return strings.Contains(m, "`AUTO_INCREMENT`") }, []string{"1075"}},
}

// partitionNotFound reports whether a message says a partition doesn't
// exist.
func partitionNotFound(m string) bool {
	return strings.HasPrefix(m, "Partition `") && strings.Contains(m, " doesn't exist in ")
}

// saysTwice reports whether a message says the statement names kind twice, by
// one of verbs.
func saysTwice(m, kind string, verbs ...string) bool {
	for _, v := range verbs {
		if strings.HasPrefix(m, "This statement "+v+" "+kind+" ") && strings.HasSuffix(m, " twice.") {
			return true
		}
	}
	return false
}

// saysWrongKind reports whether a message says a relation is of another kind
// than the statement needs.
func saysWrongKind(m string) bool {
	for _, need := range []string{"table", "view", "sequence"} {
		if strings.HasSuffix(m, ", not a "+need+".") || strings.HasSuffix(m, " isn't a "+need+".") {
			return true
		}
	}
	return false
}

// leads reports whether a statement starts with one of phrases, each a
// run of keywords.
func leads(stmt string, phrases ...string) bool {
	f := strings.Fields(strings.ToUpper(stmt))
	for _, p := range phrases {
		if w := strings.Fields(p); len(f) >= len(w) && slices.Equal(f[:len(w)], w) {
			return true
		}
	}
	return false
}

func (e *mysqlEngine) Codes(message string) []string {
	var codes []string
	for _, c := range walkCodes {
		if c.match(message, e.reported) {
			codes = c.codes
			break
		}
	}
	return codes
}

// walkSystem lists the databases a MySQL server starts with.
const walkSystem = "'mysql', 'information_schema', 'performance_schema', 'sys'"

// walkInventory lists every object a change may make in a user database, one
// to a line: its space, database, table, name, and kind, separated by tabs.
// A temporary table is in no information_schema view: Inventory looks for one
// on the change's session (temporaryNames).
const walkInventory = `SELECT COUNT(*), GROUP_CONCAT(o.line ORDER BY BINARY o.line SEPARATOR '\n') FROM (
SELECT CONCAT_WS('\t', 'database', SCHEMA_NAME, '', '', '') AS line, SCHEMA_NAME AS db FROM information_schema.SCHEMATA
UNION ALL SELECT CONCAT_WS('\t', 'relation', TABLE_SCHEMA, '', TABLE_NAME, TABLE_TYPE), TABLE_SCHEMA FROM information_schema.TABLES
UNION ALL SELECT CONCAT_WS('\t', 'column', TABLE_SCHEMA, TABLE_NAME, COLUMN_NAME, ''), TABLE_SCHEMA FROM information_schema.COLUMNS
UNION ALL SELECT DISTINCT CONCAT_WS('\t', 'index', TABLE_SCHEMA, TABLE_NAME, INDEX_NAME, ''), TABLE_SCHEMA FROM information_schema.STATISTICS
UNION ALL SELECT CONCAT_WS('\t', 'foreign key', CONSTRAINT_SCHEMA, TABLE_NAME, CONSTRAINT_NAME, ''), CONSTRAINT_SCHEMA FROM information_schema.REFERENTIAL_CONSTRAINTS
UNION ALL SELECT CONCAT_WS('\t', 'trigger', TRIGGER_SCHEMA, '', TRIGGER_NAME, ''), TRIGGER_SCHEMA FROM information_schema.TRIGGERS
UNION ALL SELECT CONCAT_WS('\t', LOWER(ROUTINE_TYPE), ROUTINE_SCHEMA, '', ROUTINE_NAME, ''), ROUTINE_SCHEMA FROM information_schema.ROUTINES
UNION ALL SELECT CONCAT_WS('\t', 'event', EVENT_SCHEMA, '', EVENT_NAME, ''), EVENT_SCHEMA FROM information_schema.EVENTS
) o WHERE o.db NOT IN (` + walkSystem + `)`

// Inventory lists the server's objects with walkInventory, and the session's
// temporary tables among the names the change writes after TEMPORARY TABLE.
// MySQL cannot list a session's temporary tables, so each such name is asked
// for on the change's session itself, in every database the list holds and in
// the one the change names: SHOW CREATE TABLE answers a temporary one with
// CREATE TEMPORARY TABLE.
func (e *mysqlEngine) Inventory(t testing.TB, change string) []walktest.Object {
	t.Helper()
	ctx := context.Background()
	var n int
	var lines sql.NullString
	if err := e.catalog.QueryRowContext(ctx, walkInventory).Scan(&n, &lines); err != nil {
		t.Fatalf("list the server's objects: %v", err)
	}
	var objects []walktest.Object
	var databases []string
	for line := range strings.SplitSeq(lines.String, "\n") {
		if line == "" {
			continue
		}
		n--
		f := strings.Split(line, "\t")
		if len(f) != 5 {
			t.Fatalf("an object's line is %q, want its space, database, table, name, and kind", line)
		}
		space, db, table, name, kind := f[0], f[1], f[2], f[3], f[4]
		switch space {
		case spaceDatabase:
			databases = append(databases, db)
			objects = append(objects, walktest.Object{Key: walk.Key{Space: spaceDatabase, Name: db}})
		case spaceRelation:
			if kind == "VIEW" {
				kind = relView
			} else {
				kind = relTable
			}
			objects = append(objects, walktest.Object{Key: walk.Key{Space: spaceRelation, Parent: walk.Path(db), Name: name}, Kind: kind})
		case spaceColumn, spaceIndex:
			objects = append(objects, walktest.Object{Key: walk.Key{Space: space, Parent: walk.Path(db, table), Name: name}})
		case spaceForeignKey:
			// A foreign key has two keys: in its database, and on its table.
			objects = append(objects,
				walktest.Object{Key: walk.Key{Space: spaceForeignKey, Parent: walk.Path(db), Name: name}},
				walktest.Object{Key: walk.Key{Space: spaceTableForeignKey, Parent: walk.Path(db, table), Name: name}})
		case spaceTrigger, spaceProcedure, spaceFunction, spaceEvent:
			objects = append(objects, walktest.Object{Key: walk.Key{Space: space, Parent: walk.Path(db), Name: name}})
		default:
			t.Fatalf("an object of the unknown space %q: %q", space, line)
		}
	}
	if n != 0 {
		t.Fatalf("the server listed %d more objects than it wrote, so the list is cut short: raise group_concat_max_len", n)
	}
	for _, c := range temporaryNames(change, databases) {
		table, ddl, err := showCreate(ctx, e.session, c[0], c[1])
		var me *gomysql.MySQLError
		switch {
		case err == nil:
			if strings.HasPrefix(ddl, "CREATE TEMPORARY TABLE") {
				objects = append(objects, walktest.Object{Key: walk.Key{Space: spaceTemporary, Parent: walk.Path(c[0]), Name: table}})
			}
		case errors.As(err, &me):
			// 1146 for a missing table, 1049 for a missing database.
		default:
			t.Fatalf("look for temporary table %s.%s: %v", c[0], c[1], err)
		}
	}
	return objects
}

// showCreate reads SHOW CREATE TABLE's name and text. A view answers four
// columns, a table two; the name and the text come first in either.
func showCreate(ctx context.Context, db *sql.DB, database, name string) (string, string, error) {
	rows, err := db.QueryContext(ctx, "SHOW CREATE TABLE "+quoteName(database)+"."+quoteName(name))
	if err != nil {
		return "", "", err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return "", "", err
	}
	values := make([]sql.NullString, len(columns))
	into := make([]any, len(values))
	for i := range values {
		into[i] = &values[i]
	}
	if !rows.Next() || len(values) < 2 {
		return "", "", fmt.Errorf("SHOW CREATE TABLE %s.%s: no text", database, name)
	}
	if err := rows.Scan(into...); err != nil {
		return "", "", err
	}
	return values[0].String, values[1].String, rows.Close()
}

// temporaryName matches what a change writes after TEMPORARY TABLE: a list of
// names, each perhaps qualified, quoted or not.
var temporaryName = regexp.MustCompile("(?i)\\bTEMPORARY\\s+TABLES?\\s+(?:IF\\s+(?:NOT\\s+)?EXISTS\\s+)?((?:(?:`[^`]+`|[\\w$\\x{80}-\\x{10FFFF}]+)(?:\\s*\\.\\s*(?:`[^`]+`|[\\w$\\x{80}-\\x{10FFFF}]+))?\\s*,\\s*)*(?:`[^`]+`|[\\w$\\x{80}-\\x{10FFFF}]+)(?:\\s*\\.\\s*(?:`[^`]+`|[\\w$\\x{80}-\\x{10FFFF}]+))?)")

// temporaryNames returns the database and name of each table the change may
// make or drop as a temporary one, in order and once each: a qualified name in
// its database, an unqualified one in each of databases and in each database
// the change names.
func temporaryNames(change string, databases []string) [][2]string {
	var qualified, bare [][2]string
	dbs := slices.Clone(databases)
	for _, m := range temporaryName.FindAllStringSubmatch(change, -1) {
		for item := range strings.SplitSeq(m[1], ",") {
			parts := strings.Split(item, ".")
			for i := range parts {
				parts[i] = strings.Trim(strings.TrimSpace(parts[i]), "`")
			}
			if len(parts) == 2 {
				qualified = append(qualified, [2]string{parts[0], parts[1]})
				dbs = append(dbs, parts[0])
			} else {
				bare = append(bare, [2]string{"", parts[0]})
			}
		}
	}
	slices.Sort(dbs)
	dbs = slices.Compact(dbs)
	out := qualified
	for _, b := range bare {
		for _, d := range dbs {
			out = append(out, [2]string{d, b[1]})
		}
	}
	slices.SortFunc(out, func(a, b [2]string) int { return strings.Compare(a[0]+"\x00"+a[1], b[0]+"\x00"+b[1]) })
	return slices.Compact(out)
}

func quoteName(s string) string { return "`" + strings.ReplaceAll(s, "`", "``") + "`" }

// Same compares a key the walk claims to a stored one as MySQL folds names:
// databases and tables fold only under lower_case_table_names 1, columns,
// indexes, foreign keys, triggers, routines and events always. A name the walk
// marks as holding a byte outside ASCII is compared byte for byte.
func (e *mysqlEngine) Same(claimed, stored walk.Key) bool {
	if claimed.Space != stored.Space {
		return false
	}
	c := append(walk.Names(claimed.Parent), claimed.Name)
	s := append(walk.Names(stored.Parent), stored.Name)
	if len(c) != len(s) {
		return false
	}
	for i := range c {
		folds := e.fold
		if i == len(c)-1 {
			switch claimed.Space {
			case spaceDatabase, spaceRelation, spaceTemporary:
			default:
				folds = true
			}
		}
		name, marked := strings.CutPrefix(c[i], nonASCII)
		if marked || !folds {
			if name != s[i] {
				return false
			}
		} else if !strings.EqualFold(name, s[i]) {
			return false
		}
	}
	return true
}

// walkSync reads shop into the metadata Bytebase's MySQL sync produces for
// what WalkThrough reads: base tables with their engines, columns, indexes,
// foreign keys, and triggers, views, routines, and events.
//
// bytebase: backend/plugin/db/mysql/sync.go
func walkSync(t *testing.T, db *sql.DB) *metadata.DatabaseSchemaMetadata {
	t.Helper()
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	out := syncSchema(t, conn)
	s := out.Schemas[0]
	query := func(q string, add func(kind, name string)) {
		rows, err := conn.QueryContext(context.Background(), q)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		defer rows.Close()
		for rows.Next() {
			var kind, name string
			if err := rows.Scan(&kind, &name); err != nil {
				t.Fatal(err)
			}
			add(kind, name)
		}
	}
	query("SELECT ROUTINE_TYPE, ROUTINE_NAME FROM information_schema.ROUTINES WHERE ROUTINE_SCHEMA = 'shop' ORDER BY ROUTINE_TYPE, ROUTINE_NAME", func(kind, name string) {
		if kind == "PROCEDURE" {
			s.Procedures = append(s.Procedures, &metadata.ProcedureMetadata{Name: name})
		} else {
			s.Functions = append(s.Functions, &metadata.FunctionMetadata{Name: name})
		}
	})
	query("SELECT 'EVENT', EVENT_NAME FROM information_schema.EVENTS WHERE EVENT_SCHEMA = 'shop' ORDER BY EVENT_NAME", func(_, name string) {
		s.Events = append(s.Events, &metadata.EventMetadata{Name: name})
	})
	query("SELECT TABLE_NAME, ENGINE FROM information_schema.TABLES WHERE TABLE_SCHEMA = 'shop' AND TABLE_TYPE = 'BASE TABLE' ORDER BY TABLE_NAME", func(name, engine string) {
		for _, t := range s.Tables {
			if t.Name == name {
				t.Engine = engine
			}
		}
	})
	return out
}

// The sweep's size and seed. They are fixed because the sweep's tape holds
// these changes: to sweep others, change them and record.
const (
	walkSweepN    = 40
	walkSweepSeed = 20261023
)

// TestWalkThroughSweepMySQL runs random changes over a small pool of names
// that collide often, case included, on mysql:8.0.46 with each
// lower_case_table_names. Precision must hold on every one; recall is logged.
func TestWalkThroughSweepMySQL(t *testing.T) {
	changes := walktest.SweepChanges(walkSweepN, walkSweepSeed, func(rng *rand.Rand) (string, string) {
		return walkSweepChange(rng, 8+rng.Intn(8)), walkSweepChange(rng, 15+rng.Intn(15))
	})
	for _, s := range []walkServer{walkDefault, walkFolded} {
		t.Run(fmt.Sprintf("lctn%d", s.lctn), func(t *testing.T) {
			var found, rejected int
			for i, c := range changes {
				t.Run(fmt.Sprintf("change%d", i), func(t *testing.T) {
					f, r := judgeWalk(t, s, c.Base, c.Change, false, true)
					found += f
					rejected += r
					if t.Failed() {
						t.Logf("base:\n%s\nchange:\n%s", c.Base, c.Change)
					}
				})
			}
			t.Logf("lctn=%d seed %d: found %d of the %d statements the server rejects", s.lctn, walkSweepSeed, found, rejected)
		})
	}
}

func walkSweepChange(rng *rand.Rand, n int) string {
	return sweepChange(rng, n, "a_ibfk_1")
}

// sweepChange is a sweep's change of n statements. generated is a name
// the server may generate for a foreign key of table a.
func sweepChange(rng *rand.Rand, n int, generated string) string {
	pick := func(xs ...string) string { return xs[rng.Intn(len(xs))] }
	maybe := func(s string) string {
		if rng.Intn(3) == 0 {
			return s
		}
		return ""
	}
	db := func() string { return pick("", "", "", "q.") }
	tbl := func() string { return db() + pick("a", "b", "c", "A", "v", generated) }
	col := func() string { return pick("x", "y", "z", "X") }
	idx := func() string { return pick("i", "j", "x", "I") }
	fk := func() string { return pick("f", "F", generated, "g") }
	// fkDef is a foreign key's head: a CONSTRAINT symbol, the name after
	// FOREIGN KEY, or both, which name it apart.
	fkDef := func() string {
		return pick("CONSTRAINT "+fk()+" FOREIGN KEY", "CONSTRAINT "+fk()+" FOREIGN KEY "+fk(), "FOREIGN KEY "+fk())
	}
	// unique is a UNIQUE key's head, with a CONSTRAINT symbol at times.
	unique := func() string { return pick("", "UNIQUE ", "CONSTRAINT "+idx()+" UNIQUE ") }
	var b strings.Builder
	for range n {
		var stmt string
		switch rng.Intn(26) {
		case 0, 1:
			stmt = fmt.Sprintf("CREATE %sTABLE %s%s (id int PRIMARY KEY, x int%s, y int)", maybe("TEMPORARY "), maybe("IF NOT EXISTS "), tbl(), maybe(" UNIQUE"))
		case 2:
			stmt = fmt.Sprintf("CREATE TABLE %s (x int, y int, KEY %s (x)%s)", tbl(), idx(), maybe(", "+fkDef()+" (y) REFERENCES a (id)"))
		case 3:
			stmt = fmt.Sprintf("CREATE TABLE %s%s LIKE %s", maybe("IF NOT EXISTS "), tbl(), tbl())
		case 4:
			stmt = fmt.Sprintf("CREATE TABLE %s AS SELECT 1 AS x", tbl())
		case 5, 6:
			temporary, ifExists, first := maybe("TEMPORARY "), maybe("IF EXISTS "), tbl()
			second := maybe(", " + tbl())
			// A list that names one table twice is 1066 while the server parses it,
			// which the parser refuses as well, so the sweep names it once.
			if second == ", "+first {
				second = ""
			}
			stmt = fmt.Sprintf("DROP %sTABLE %s%s%s", temporary, ifExists, first, second)
		case 7:
			stmt = fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s int%s", tbl(), col(), maybe(" AFTER "+col()))
		case 8:
			stmt = fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s%s", tbl(), col(), maybe(", ADD COLUMN "+col()+" int"))
		case 9:
			stmt = fmt.Sprintf("ALTER TABLE %s CHANGE %s %s int", tbl(), col(), col())
		case 10:
			stmt = fmt.Sprintf("ALTER TABLE %s ADD %sINDEX %s (%s)", tbl(), unique(), idx(), col())
		case 11:
			stmt = fmt.Sprintf("ALTER TABLE %s DROP INDEX %s%s", tbl(), idx(), maybe(", ADD INDEX "+idx()+" (x)"))
		case 12:
			stmt = fmt.Sprintf("ALTER TABLE %s ADD %s (x) REFERENCES %s (id)", tbl(), fkDef(), tbl())
		case 13:
			stmt = fmt.Sprintf("ALTER TABLE %s DROP FOREIGN KEY %s", tbl(), fk())
		case 14:
			stmt = fmt.Sprintf("ALTER TABLE %s %s", tbl(), pick("ADD PRIMARY KEY (x)", "DROP PRIMARY KEY", "RENAME INDEX i TO j", "RENAME TO "+tbl(), "ENGINE = InnoDB"))
		case 15:
			stmt = fmt.Sprintf("RENAME TABLE %s TO %s%s", tbl(), tbl(), maybe(", "+tbl()+" TO "+tbl()))
		case 16:
			stmt = fmt.Sprintf("CREATE %sINDEX %s ON %s (%s)", maybe("UNIQUE "), idx(), tbl(), col())
		case 17:
			stmt = fmt.Sprintf("DROP INDEX %s ON %s", idx(), tbl())
		case 18:
			stmt = fmt.Sprintf("CREATE %sVIEW %s AS SELECT 1 AS x", maybe("OR REPLACE "), tbl())
		case 19:
			stmt = fmt.Sprintf("DROP VIEW %s%s", maybe("IF EXISTS "), tbl())
		case 20:
			stmt = pick("CREATE DATABASE q", "CREATE DATABASE IF NOT EXISTS q", "DROP DATABASE IF EXISTS q", "USE q", "USE shop")
		case 21:
			stmt = fmt.Sprintf("TRUNCATE TABLE %s", tbl())
		case 22:
			stmt = fmt.Sprintf("INSERT INTO %s (x) VALUES (1)", tbl())
		case 23:
			stmt = pick("SET foreign_key_checks = 0", "SET foreign_key_checks = 1", "SET GLOBAL foreign_key_checks = 0", "SET GLOBAL foreign_key_checks = 1, @@session.foreign_key_checks = 0", "SET GLOBAL foreign_key_checks = 0, foreign_key_checks = 1")
		case 24:
			stmt = fmt.Sprintf("CREATE TRIGGER %s BEFORE INSERT ON %s FOR EACH ROW SET NEW.x = 1", pick("tr", "TR", "tr2"), tbl())
		case 25:
			stmt = fmt.Sprintf("DROP TRIGGER %s%s", maybe("IF EXISTS "), pick("tr", "TR", "tr2"))
		}
		b.WriteString(stmt)
		b.WriteString(";\n")
	}
	return b.String()
}
