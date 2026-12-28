package review

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math/rand"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
	"github.com/bytebase/omni/review/walk/walktest"
	"github.com/bytebase/omni/tidb/internal/testcontainer"
	"github.com/bytebase/omni/tidb/parser"
)

// walkBase is the shop database the curated cases start from: tables with
// keys and foreign keys, one of a generated name, a view, and a sequence.
// t's primary key is NONCLUSTERED, which TiDB can drop.
const walkBase = `
CREATE TABLE r (id int PRIMARY KEY);
CREATE TABLE t (id int, a int, b int, PRIMARY KEY (id) NONCLUSTERED, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (b) REFERENCES r (id));
CREATE TABLE child (id int PRIMARY KEY, b int, FOREIGN KEY (b) REFERENCES r (id));
CREATE TABLE nokey (a int);
CREATE VIEW v AS SELECT id FROM r;
CREATE SEQUENCE sq;
`

// walkCase is a change on walkBase, after setup when it has one. The
// server enforces CHECK constraints, as the package's other oracle tests
// need, but for a case with checksOff, which runs with
// tidb_enable_check_constraint off, as TiDB ships it.
type walkCase struct {
	name      string
	setup     string
	change    string
	complete  bool
	checksOff bool
}

// long is a name of 65 characters, one more than TiDB's identifiers take.
var long = strings.Repeat("a", 65)

// walkCases cover every row of the MySQL spec's §5 that TiDB keeps, and
// every TiDB delta of docs/specs/2026-10-26-walk-through-mariadb-tidb.md
// §3. TiDB drops some objects of a multi-object DROP of base tables, views,
// or sequences that it then fails, and fails two DROP FOREIGN KEY of one
// name after dropping it. Judge stops judging a change at such a statement
// (walktest.PartialRejecter), so each of those forms ends its case. Two
// ADD FOREIGN KEY of one name in one ALTER leave TiDB retrying the job's
// rollback without end, so only the unit tests pin that one.
var walkCases = []walkCase{
	// Databases and USE.
	{name: "databases", change: "CREATE DATABASE shop;\nCREATE DATABASE q;\nCREATE DATABASE q;\nCREATE DATABASE IF NOT EXISTS q;\nDROP DATABASE IF EXISTS nosuch;\nUSE nosuch;\nCREATE TABLE q.x (a int);\nCREATE TABLE q.x (a int);\nDROP DATABASE q;\nCREATE TABLE q.y (a int);", complete: true},
	{name: "no database selected", change: "DROP DATABASE shop;\nALTER DATABASE CHARACTER SET utf8mb4;\nCREATE TABLE x (a int);\nCREATE TEMPORARY TABLE tx (a int);\nDROP TABLE IF EXISTS tx;\nCREATE VIEW vx AS SELECT 1 AS a;\nCREATE SEQUENCE sx;\nDROP SEQUENCE IF EXISTS sx;", complete: true},
	{name: "objects in a dropped database", change: "CREATE DATABASE z;\nDROP DATABASE z;\nCREATE VIEW z.w AS SELECT 1 AS a;\nCREATE TEMPORARY TABLE z.tmp (a int);\nCREATE SEQUENCE z.s;\nCREATE TABLE z.t (a int);", complete: true},
	{name: "USE moves unqualified names", change: "CREATE DATABASE q;\nUSE q;\nCREATE TABLE t (a int);\nCREATE TABLE t (a int);\nUSE shop;\nCREATE TABLE t (a int);", complete: true},
	// Tables.
	{name: "create a table that exists", change: "CREATE TABLE t (a int);\nCREATE TABLE v (a int);\nCREATE TABLE sq (a int);\nCREATE TABLE IF NOT EXISTS t (a int);\nCREATE TABLE IF NOT EXISTS v (a int);\nCREATE TABLE IF NOT EXISTS sq (a int, a int);\nCREATE TABLE IF NOT EXISTS v LIKE nosuch;\nCREATE TABLE x LIKE nosuch;\nCREATE TABLE x LIKE v;\nCREATE TABLE x LIKE sq;", complete: true},
	{name: "a new table's text", change: "CREATE TABLE x (a int, a int);\nCREATE TABLE x (a int, b int, KEY k (a), KEY k (b));\nCREATE TABLE x (a int PRIMARY KEY, b int, PRIMARY KEY (b));\nCREATE TABLE x (a int, KEY `PRIMARY` (a));", complete: true},
	{name: "a new table holds what it declares", change: "CREATE TABLE x (a int, b int UNIQUE, KEY k (a), CONSTRAINT fx FOREIGN KEY (a) REFERENCES r (id));\nALTER TABLE x ADD COLUMN a int;\nALTER TABLE x ADD INDEX k (b);\nALTER TABLE x DROP COLUMN zz;\nALTER TABLE x DROP INDEX k, DROP INDEX k;\nALTER TABLE x DROP PRIMARY KEY;\nALTER TABLE x ADD CONSTRAINT FX FOREIGN KEY (a) REFERENCES r (id);\nALTER TABLE nokey ADD CONSTRAINT fx FOREIGN KEY (a) REFERENCES r (id);\nALTER TABLE x DROP FOREIGN KEY fx;\nALTER TABLE x DROP FOREIGN KEY fx;\nCREATE TABLE y LIKE x;\nALTER TABLE y DROP INDEX k;", complete: true},
	// TiDB checks the length of a name it creates, but not in CHANGE,
	// RENAME COLUMN, or DROP TABLE.
	{name: "names too long", change: "CREATE TABLE " + long + " (a int);\nALTER TABLE t ADD COLUMN " + long + " int;\nCREATE INDEX " + long + " ON t (a);\nRENAME TABLE nokey TO " + long + ";\nALTER TABLE nokey RENAME TO " + long + ";\nCREATE SEQUENCE " + long + ";\nCREATE VIEW " + long + " AS SELECT 1 AS a;\nDROP TABLE IF EXISTS " + long + ";\nDROP TABLE " + long + ";\nALTER TABLE t CHANGE a " + long + " int;\nALTER TABLE t RENAME COLUMN b TO b" + long + ";", complete: true},
	// ALTER TABLE judges every subcommand against the table as it was.
	{name: "ALTER TABLE judges the table as it was", change: "ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (a);\nALTER TABLE t ADD COLUMN a int, DROP COLUMN a;\nALTER TABLE t ADD COLUMN z int, DROP COLUMN z;\nALTER TABLE t DROP COLUMN a, ADD COLUMN a int;\nALTER TABLE t DROP INDEX i, ADD INDEX i (b);\nALTER TABLE t RENAME COLUMN a TO b2, RENAME COLUMN b TO a;\nALTER TABLE t ADD COLUMN y1 int, ADD COLUMN y2 int AFTER y1;\nALTER TABLE t ADD COLUMN x int, MODIFY x bigint;\nALTER TABLE t RENAME COLUMN a TO c, ADD COLUMN a int;\nALTER TABLE t ADD INDEX m (a), RENAME INDEX m TO m2;\nALTER TABLE t DROP INDEX i, ADD INDEX j (b);\nALTER TABLE t DROP INDEX j, DROP COLUMN a;\nALTER TABLE t ADD COLUMN a int;", complete: true},
	{name: "ALTER TABLE subcommands", change: "ALTER TABLE nosuch ADD COLUMN a int;\nALTER TABLE v ADD COLUMN a int;\nALTER TABLE sq ADD COLUMN a int;\nALTER TABLE sq COMMENT 'x';\nALTER TABLE t ADD COLUMN A int;\nALTER TABLE t ADD COLUMN c int AFTER nosuch;\nALTER TABLE t DROP COLUMN nosuch;\nALTER TABLE t MODIFY COLUMN nosuch int;\nALTER TABLE t CHANGE nosuch c int;\nALTER TABLE t CHANGE a b int;\nALTER TABLE t ALTER COLUMN nosuch SET DEFAULT 1;\nALTER TABLE t ADD INDEX I (b);\nALTER TABLE t ADD INDEX `PRIMARY` (b);\nALTER TABLE t DROP INDEX nosuch;\nALTER TABLE t ADD PRIMARY KEY (a);\nALTER TABLE t RENAME INDEX nosuch TO j;\nALTER TABLE t ALTER INDEX nosuch INVISIBLE;", complete: true},
	// Two subcommands on one column or index fail with 8200.
	{name: "repeated subcommands", change: "ALTER TABLE t ADD COLUMN c int, ADD COLUMN c int;\nALTER TABLE t DROP COLUMN a, DROP COLUMN a;\nALTER TABLE t ADD INDEX k (a), ADD INDEX k (b);\nALTER TABLE nokey ADD PRIMARY KEY (a), ADD PRIMARY KEY (a);\nALTER TABLE t DROP INDEX i, DROP INDEX I;\nALTER TABLE t DROP PRIMARY KEY, DROP PRIMARY KEY;\nALTER TABLE t DROP PRIMARY KEY, DROP INDEX `PRIMARY`;\nALTER TABLE t CHANGE a z int, CHANGE b z int;\nALTER TABLE t ADD COLUMN z int, RENAME COLUMN a TO z;\nALTER TABLE t DROP COLUMN IF EXISTS zz, DROP COLUMN IF EXISTS zz;", complete: true},
	// RENAME TO takes no other subcommand but ALGORITHM and LOCK.
	{name: "RENAME TO beside other subcommands", change: "ALTER TABLE t COMMENT 'x', RENAME TO t2;\nALTER TABLE t RENAME TO t2, ADD COLUMN c int;\nALTER TABLE t ENGINE = InnoDB, RENAME TO t2;\nALTER TABLE t RENAME INDEX i TO i2, RENAME TO t2;\nALTER TABLE t COMMENT 'x', RENAME TO t;\nALTER TABLE t ALGORITHM = INSTANT, RENAME TO t2;\nALTER TABLE t2 LOCK = NONE, RENAME TO t3;\nALTER TABLE t3 RENAME TO t;\nALTER TABLE t ADD COLUMN a int;", complete: true},
	{name: "DROP COLUMN IF EXISTS", change: "ALTER TABLE t DROP COLUMN IF EXISTS zz;\nALTER TABLE t ADD COLUMN q int, DROP COLUMN IF EXISTS q;\nALTER TABLE t DROP COLUMN q;\nALTER TABLE t DROP COLUMN IF EXISTS a;\nALTER TABLE t DROP COLUMN a;\nALTER TABLE t DROP COLUMN q;", complete: true},
	// Foreign key names are the table's.
	// A vector column runs on a server with no TiFlash, and a vector index does not (8200,
	// which the walk does not claim), so all an index case can hold here is its table.
	{name: "vector columns", change: "CREATE TABLE x (a VECTOR(3));\nCREATE TABLE x (a VECTOR);\nALTER TABLE x ADD COLUMN b VECTOR<FLOAT>(3);\nALTER TABLE x ADD COLUMN b VECTOR;\nALTER TABLE x MODIFY nosuch VECTOR(3);\nALTER TABLE x CHANGE b c VECTOR(4);\nALTER TABLE x DROP COLUMN b;\nCREATE VECTOR INDEX i ON nosuch ((VEC_COSINE_DISTANCE(a)));\nALTER TABLE nosuch ADD VECTOR INDEX i ((VEC_COSINE_DISTANCE(a)));", complete: true},
	{name: "foreign keys", change: "CREATE TABLE y0 (a int, FOREIGN KEY (a) REFERENCES v (id));\nCREATE TABLE y00 (a int, CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id));\nALTER TABLE nokey DROP FOREIGN KEY fk1;\nALTER TABLE nokey ADD CONSTRAINT FK1 FOREIGN KEY (a) REFERENCES r (id);\nALTER TABLE nokey ADD CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id);\nALTER TABLE t ADD CONSTRAINT FK1 FOREIGN KEY (a) REFERENCES r (id);\nALTER TABLE t DROP FOREIGN KEY nosuch;\nALTER TABLE child DROP FOREIGN KEY fk_1, ADD CONSTRAINT fk_1 FOREIGN KEY (b) REFERENCES r (id);\nALTER TABLE t DROP FOREIGN KEY fk1;\nALTER TABLE t DROP FOREIGN KEY fk1;\nCREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nCREATE TABLE ys (a int, FOREIGN KEY (a) REFERENCES sq (id));\nSET foreign_key_checks = 0;\nCREATE TABLE y (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET foreign_key_checks = 1;\nCREATE TABLE z (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nCREATE TABLE w (id int PRIMARY KEY, p int, FOREIGN KEY (p) REFERENCES w (id));", complete: true},
	// The CONSTRAINT symbol names a foreign key and its index, and a UNIQUE
	// key too; the name after FOREIGN KEY or UNIQUE names them only without
	// a symbol, and a long one fails only then.
	{name: "a constraint's name and its index's", change: "CREATE TABLE x (a int, CONSTRAINT cx FOREIGN KEY fx (a) REFERENCES r (id));\nALTER TABLE x DROP FOREIGN KEY cx;\nALTER TABLE x DROP FOREIGN KEY cx;\nALTER TABLE x DROP INDEX cx;\nCREATE TABLE y (a int, FOREIGN KEY fy (a) REFERENCES r (id));\nALTER TABLE y DROP FOREIGN KEY fy;\nALTER TABLE y DROP INDEX fy;\nALTER TABLE t ADD CONSTRAINT nk FOREIGN KEY fk1 (a) REFERENCES r (id);\nCREATE TABLE u (a int, b int, CONSTRAINT cu UNIQUE KEY uu (a));\nALTER TABLE u DROP INDEX cu;\nALTER TABLE u DROP INDEX cu;\nALTER TABLE u ADD CONSTRAINT cv UNIQUE INDEX uv (b);\nALTER TABLE u DROP INDEX cv;\nCREATE TABLE w (a int, CONSTRAINT cw FOREIGN KEY " + long + " (a) REFERENCES r (id));\nCREATE TABLE w2 (a int, FOREIGN KEY " + long + " (a) REFERENCES r (id));\nCREATE TABLE w3 (a int, CONSTRAINT cw3 UNIQUE KEY " + long + " (a));\nCREATE TABLE w4 (a int, UNIQUE KEY " + long + " (a));", complete: true},
	// EXPLAIN reports a plan and changes nothing; EXPLAIN ANALYZE runs the
	// statement it carries, and on TiDB that reaches ALTER TABLE, so the
	// walk must follow the change the second one makes and the first one
	// does not (tidb/parser/explain_forms_test.go measures both).
	{name: "EXPLAIN", change: "EXPLAIN ALTER TABLE t ADD COLUMN c int;\nALTER TABLE t ADD COLUMN c int;\nEXPLAIN ANALYZE ALTER TABLE t ADD COLUMN d int;\nALTER TABLE t ADD COLUMN d int;\nEXPLAIN ANALYZE ALTER TABLE nosuch ADD COLUMN e int;\nEXPLAIN FORMAT = 'brief' ALTER TABLE t ADD COLUMN f int;\nALTER TABLE t ADD COLUMN f int;\nEXPLAIN SELECT 1;\nEXPLAIN ANALYZE SELECT 1;\nEXPLAIN t;\nEXPLAIN ANALYZE UPDATE t SET a = 1;", complete: true},
	// With CHECK constraints off, TiDB takes a CHECK constraint's long name
	// with a warning.
	{name: "a CHECK constraint's long name", checksOff: true, change: "CREATE TABLE k1 (a int, CONSTRAINT " + long + " CHECK (a > 0));\nALTER TABLE k1 ADD CONSTRAINT " + long + "x CHECK (a > 1);\nCREATE TABLE k2 (a int, CHECK (a > 0), CONSTRAINT " + long + " CHECK (a > 1));\nALTER TABLE k2 DROP CHECK " + long + ";\nCREATE TABLE " + long + " (a int);", complete: true},
	{name: "an unqualified parent is in the child's database", change: "CREATE DATABASE q;\nCREATE TABLE q.parent (id int PRIMARY KEY);\nCREATE TABLE q.child (id int, FOREIGN KEY (id) REFERENCES parent (id));\nALTER TABLE q.child ADD CONSTRAINT c2 FOREIGN KEY (id) REFERENCES parent (id);\nCREATE TABLE q.orphan (id int, FOREIGN KEY (id) REFERENCES nosuch (id));", complete: true},
	// TiDB ignores ENGINE: every table keeps its foreign keys.
	{name: "ENGINE is ignored", change: "CREATE TABLE my (id int PRIMARY KEY, a int, FOREIGN KEY (a) REFERENCES nosuch (id)) ENGINE=MyISAM;\nCREATE TABLE my (id int PRIMARY KEY, a int) ENGINE=MyISAM;\nALTER TABLE my DROP FOREIGN KEY nosuch;\nALTER TABLE my ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES nosuch (id);\nALTER TABLE my ENGINE=MyISAM;\nALTER TABLE my ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES r (id);\nALTER TABLE my ADD CONSTRAINT F FOREIGN KEY (a) REFERENCES r (id);", complete: true},
	{name: "a temporary table is no parent", change: "CREATE TEMPORARY TABLE tp (id int PRIMARY KEY);\nCREATE TABLE y1 (a int, FOREIGN KEY (a) REFERENCES tp (id));\nCREATE TEMPORARY TABLE r (id int PRIMARY KEY);\nCREATE TABLE y2 (a int, FOREIGN KEY (a) REFERENCES r (id));", complete: true},
	{name: "foreign keys named twice", change: "CREATE TABLE x (a int, b int, CONSTRAINT f FOREIGN KEY (a) REFERENCES r (id), CONSTRAINT f FOREIGN KEY (b) REFERENCES r (id));\nCREATE TABLE x (a int, b int, CONSTRAINT f FOREIGN KEY (a) REFERENCES r (id), CONSTRAINT F FOREIGN KEY (a) REFERENCES r (id));\nCREATE TABLE x (a int, b int);", complete: true},
	// Generated names are fk_<n>, and RENAME TABLE keeps them.
	{name: "generated foreign key names", change: "CREATE TABLE g (id int PRIMARY KEY, b int, FOREIGN KEY (b) REFERENCES r (id));\nRENAME TABLE g TO h;\nALTER TABLE h DROP FOREIGN KEY fk_1;\nALTER TABLE h DROP FOREIGN KEY fk_1;\nALTER TABLE nokey ADD CONSTRAINT fk_1 FOREIGN KEY (a) REFERENCES r (id);\nRENAME TABLE child TO kid;\nALTER TABLE kid DROP FOREIGN KEY fk_1;\nALTER TABLE kid DROP FOREIGN KEY fk_1;\nALTER TABLE kid RENAME TO c2;\nALTER TABLE c2 ADD CONSTRAINT fk_1 FOREIGN KEY (b) REFERENCES r (id);\nALTER TABLE c2 ADD CONSTRAINT fk_1 FOREIGN KEY (b) REFERENCES r (id);", complete: true},
	// TiDB has no invisible primary key.
	{name: "a table without a primary key has none", change: "ALTER TABLE nokey DROP PRIMARY KEY;\nCREATE TABLE g (a int);\nALTER TABLE g DROP PRIMARY KEY;\nALTER TABLE g DROP INDEX `PRIMARY`;\nALTER TABLE g ADD PRIMARY KEY (a);\nALTER TABLE g ADD PRIMARY KEY (a);", complete: true},
	// r and child are clustered by their primary keys, t is not; the sync
	// says which (TIDB_PK_TYPE).
	{name: "a clustered primary key stays", change: "ALTER TABLE r DROP PRIMARY KEY;\nALTER TABLE child DROP INDEX `PRIMARY`;\nDROP INDEX `PRIMARY` ON r;\nALTER TABLE child SHARD_ROW_ID_BITS = 4;\nALTER TABLE r SHARD_ROW_ID_BITS 1, COMMENT 'c';\nALTER TABLE r SHARD_ROW_ID_BITS = 0;\nALTER TABLE t SHARD_ROW_ID_BITS = 4;\nRENAME TABLE child TO kid;\nALTER TABLE kid DROP PRIMARY KEY;\nALTER TABLE t DROP PRIMARY KEY;", complete: true},
	{name: "a view stays in its database", change: "CREATE DATABASE q;\nRENAME TABLE v TO q.v;\nDROP VIEW v;", complete: true},
	{name: "RENAME", change: "RENAME TABLE nosuch TO x;\nRENAME TABLE t TO r;\nRENAME TABLE t TO tmp, r TO t, tmp TO r;\nALTER TABLE r ADD COLUMN a int;\nALTER TABLE t RENAME TO r;\nALTER TABLE t RENAME TO t2;\nALTER TABLE t ADD COLUMN zz int;\nCREATE DATABASE q;\nRENAME TABLE nokey TO q.nokey;\nCREATE TABLE q.nokey (a int);\nRENAME TABLE sq TO q.sq;\nCREATE SEQUENCE q.sq;\nRENAME TABLE t2 TO t3, nosuch TO t4;\nALTER TABLE t2 RENAME TO `q.t2`;\nCREATE TABLE `q.t2` (a int);\nRENAME TABLE r TO R;\nALTER TABLE r ADD COLUMN zz int, RENAME TO R;", complete: true},
	// DROP and TRUNCATE.
	{name: "DROP TABLE IF EXISTS leaves a view", setup: "CREATE DATABASE q;\nCREATE VIEW q.v AS SELECT 1 AS a;", change: "DROP TABLE IF EXISTS q.v;\nDROP VIEW q.v;\nDROP VIEW q.v;"},
	{name: "DROP TABLE IF EXISTS leaves a sequence", change: "DROP TABLE IF EXISTS sq;\nDROP SEQUENCE sq;\nDROP SEQUENCE sq;", complete: true},
	{name: "DROP TABLE", change: "DROP TABLE nosuch;\nDROP TABLE v;\nDROP TABLE sq;\nDROP TABLE IF EXISTS nosuch, nokey;\nDROP TABLE nokey;\nDROP VIEW t;\nDROP VIEW IF EXISTS t;\nDROP VIEW IF EXISTS sq;\nDROP VIEW nosuch;\nDROP VIEW IF EXISTS nosuch, v;\nDROP VIEW v;\nTRUNCATE TABLE nosuch;\nTRUNCATE TABLE v;\nTRUNCATE TABLE sq;", complete: true},
	{name: "sequences", change: "CREATE SEQUENCE sq;\nCREATE SEQUENCE SQ;\nCREATE SEQUENCE t;\nCREATE SEQUENCE v;\nCREATE SEQUENCE IF NOT EXISTS sq;\nCREATE VIEW sq AS SELECT 1 AS a;\nCREATE OR REPLACE VIEW sq AS SELECT 1 AS a;\nDROP SEQUENCE t;\nDROP SEQUENCE v;\nDROP SEQUENCE nosuch;\nDROP SEQUENCE IF EXISTS nosuch, t;\nCREATE TEMPORARY TABLE sq (a int);\nDROP SEQUENCE sq;\nDROP SEQUENCE sq;\nCREATE SEQUENCE s2;\nRENAME TABLE s2 TO s3;\nDROP SEQUENCE s2;\nDROP SEQUENCE s3;\nCREATE TEMPORARY TABLE tt (a int);\nDROP SEQUENCE tt;", complete: true},
	{name: "a temporary table's definition", change: "CREATE TEMPORARY TABLE tmp (a int, a int);\nCREATE TEMPORARY TABLE tmp (a int, KEY k (a), KEY k (a));\nCREATE TEMPORARY TABLE tmp (a int PRIMARY KEY, PRIMARY KEY (a));\nCREATE TEMPORARY TABLE tmp (a int);\nCREATE TEMPORARY TABLE IF NOT EXISTS tmp (a int, a int);\nCREATE TEMPORARY TABLE tmp (a int);\nCREATE TEMPORARY TABLE TMP (a int);", complete: true},
	{name: "temporary tables outlive their database", change: "CREATE DATABASE q;\nCREATE TEMPORARY TABLE q.tmp (a int);\nDROP DATABASE q;\nCREATE DATABASE q;\nDROP TEMPORARY TABLE q.tmp;\nDROP TEMPORARY TABLE q.tmp;", complete: true},
	{name: "temporary tables", change: "CREATE TEMPORARY TABLE t (z int);\nALTER TABLE nokey ADD COLUMN z int;\nINSERT INTO t (z) VALUES (1);\nDROP TABLE t;\nINSERT INTO t (id) VALUES (1);\nDROP TEMPORARY TABLE t;\nDROP TEMPORARY TABLE IF EXISTS t;\nCREATE TEMPORARY TABLE tt (a int);\nCREATE TEMPORARY TABLE tt (a int);\nTRUNCATE TABLE tt;\nINSERT INTO tt VALUES (1);", complete: true},
	// TiDB refuses ALTER, CREATE INDEX, and RENAME of a local temporary
	// table (8200), which ends the walk.
	{name: "a local temporary table ends the walk", change: "CREATE TEMPORARY TABLE tt (a int);\nALTER TABLE tt ADD COLUMN b int;\nCREATE INDEX k ON tt (a);\nRENAME TABLE tt TO tt2;\nCREATE TABLE t (a int);"},
	// Indexes and views.
	{name: "CREATE and DROP INDEX", change: "CREATE INDEX k ON nosuch (a);\nCREATE INDEX i ON t (b);\nCREATE INDEX I ON t (b);\nCREATE INDEX `PRIMARY` ON t (b);\nCREATE INDEX IF NOT EXISTS i ON t (b);\nDROP INDEX nosuch ON t;\nDROP INDEX i ON nosuch;\nDROP INDEX i ON t;\nDROP INDEX i ON t;", complete: true},
	// CREATE INDEX of an expression succeeds on a view or a sequence, which
	// ends the walk.
	{name: "LOCK STATS and UNLOCK STATS", change: "LOCK STATS t;\nUNLOCK STATS t;\nLOCK STATS t, r;\nUNLOCK STATS t, r;\nLOCK STATS test.t;\nUNLOCK STATS test.t;"},
	{name: "DROP INDEX IF EXISTS", change: "DROP INDEX IF EXISTS nosuch ON t;\nDROP INDEX IF EXISTS i ON nosuch;\nDROP INDEX IF EXISTS i ON t;\nDROP INDEX IF EXISTS i ON t;\nCREATE INDEX i ON t (a);\nDROP INDEX IF EXISTS i ON t;", complete: true},
	{name: "an index on a view or a sequence", change: "CREATE INDEX k ON v ((1 + 1));\nCREATE INDEX k ON sq ((1 + 1));\nDROP INDEX k ON sq;\nCREATE TABLE t (a int);"},
	{name: "views", change: "CREATE VIEW t AS SELECT 1 AS a;\nCREATE VIEW v AS SELECT 1 AS a;\nCREATE OR REPLACE VIEW t AS SELECT 1 AS a;\nCREATE OR REPLACE VIEW v AS SELECT 1 AS a;\nDROP VIEW IF EXISTS t;\nDROP VIEW t;", complete: true},
	// DML.
	{name: "DML targets", change: "INSERT INTO nosuch VALUES (1);\nUPDATE nosuch SET a = 1;\nDELETE FROM nosuch;\nREPLACE INTO nosuch VALUES (1);\nINSERT INTO nokey VALUES (1);\nUPDATE nokey SET a = 2;\nDELETE nokey FROM nokey JOIN r ON r.id = nokey.a;", complete: true},
	// Name case: tables and databases always fold (lower_case_table_names
	// 2), as do the other spaces.
	{name: "name case", change: "CREATE TABLE T (a int);\nDROP TABLE NOKEY;\nCREATE DATABASE Q;\nCREATE DATABASE q;\nCREATE TABLE Q.x (a int);\nCREATE TABLE q.X (a int);\nALTER TABLE R ADD COLUMN ID int;\nCREATE VIEW V AS SELECT 1 AS a;\nCREATE SEQUENCE SQ;\nDROP SEQUENCE Sq;\nDROP SEQUENCE sQ;\nALTER TABLE T DROP FOREIGN KEY FK1;\nALTER TABLE t DROP FOREIGN KEY fk1;", complete: true},
	// What the walk leaves Unknown by design: databases other than the
	// target, the tables a query reads, generated index names, the hidden
	// row id, index columns, what TiDB does not support, and procedures,
	// which end the walk.
	// TiDB drops what it finds of these before it fails: each is judged by
	// its error code, and ends its case.
	{name: "DROP TABLE drops the tables before a missing name", change: "DROP TABLE t, nosuch;", complete: true},
	{name: "DROP TABLE drops the tables before a missing name, listed last", change: "DROP TABLE nosuch, nokey;", complete: true},
	{name: "DROP TABLE drops the tables before a view", change: "DROP TABLE nokey, v;", complete: true},
	{name: "DROP TABLE drops the tables before a sequence", change: "DROP TABLE nokey, sq;", complete: true},
	{name: "DROP VIEW drops the views before a missing name", change: "DROP VIEW v, nosuch;", complete: true},
	{name: "DROP VIEW IF EXISTS drops the views before a table", change: "DROP VIEW IF EXISTS v, t;", complete: true},
	{name: "DROP SEQUENCE drops the sequences before a missing name", change: "DROP SEQUENCE sq, nosuch;", complete: true},
	{name: "DROP SEQUENCE drops the sequences before a table", change: "DROP SEQUENCE sq, t;", complete: true},
	{name: "DROP FOREIGN KEY twice drops it", change: "ALTER TABLE t DROP FOREIGN KEY fk1, DROP FOREIGN KEY fk1;", complete: true},
	// TiDB compares names outside ASCII by rules of its own per space, and
	// takes the Kelvin sign for k: the walk follows no such name.
	{name: "names outside ASCII", setup: "CREATE TABLE kel (`\u212a` int, a int);\nCREATE TABLE `t\u212a` (a int);", change: "ALTER TABLE kel DROP COLUMN k;\nALTER TABLE kel DROP COLUMN zz;\nDROP TABLE tk;\nCREATE TABLE x (id int, café int, KEY ké (id));\nALTER TABLE x DROP COLUMN CAFé;\nALTER TABLE x DROP INDEX KÉ;\nALTER TABLE x DROP INDEX Ké;"},
	{name: "a string outside ASCII is no name", change: "CREATE TABLE y (a varchar(10)) COMMENT '中文';\nCREATE TABLE y (a int);\nINSERT INTO y VALUES ('é');\nINSERT INTO nosuch VALUES ('é');", complete: true},
	// Every assignment of foreign_key_checks reaches the session's checks,
	// GLOBAL too, in order; emptyTiDB sets the global back.
	{name: "SET foreign_key_checks in any scope", change: "SET GLOBAL foreign_key_checks = 1, @@session.foreign_key_checks = 0;\nCREATE TABLE y (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET GLOBAL foreign_key_checks = 1, foreign_key_checks = 0;\nCREATE TABLE z (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET GLOBAL foreign_key_checks = 1;\nCREATE TABLE z2 (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET @@global.foreign_key_checks = 0;\nCREATE TABLE z3 (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET GLOBAL foreign_key_checks = 0, @@session.foreign_key_checks = 1;\nCREATE TABLE z4 (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET @@session.foreign_key_checks = 1, @@global.foreign_key_checks = 0;\nCREATE TABLE z5 (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET GLOBAL foreign_key_checks = 1;\nCREATE TABLE w (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", complete: true},
	// A later assignment has a scope of its own, and the words ON and OFF are the
	// values 1 and 0, bare or quoted.
	{name: "SET foreign_key_checks later in the list", change: "SET @x = 1, GLOBAL foreign_key_checks = 0;\nCREATE TABLE y (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET @x = 1, SESSION foreign_key_checks = 1;\nCREATE TABLE z (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", complete: true},
	{name: "SET foreign_key_checks to a word", change: "SET foreign_key_checks = OFF;\nCREATE TABLE y (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET foreign_key_checks = ON;\nCREATE TABLE z (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET foreign_key_checks = 'off';\nCREATE TABLE w (a int, FOREIGN KEY (a) REFERENCES nosuch (id));\nSET foreign_key_checks = 'on';\nCREATE TABLE v (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", complete: true},
	// TiDB's ADMIN. The one thing the walk predicts in this family is that
	// a kind naming relations needs each of them (1146); a view and a
	// sequence are relations here, and the walk must follow every other
	// kind without reporting anything, or an ADMIN statement would end the
	// walk and hide what comes after it.
	{name: "ADMIN", change: "ADMIN SHOW DDL;\nADMIN SHOW DDL JOBS 5;\nADMIN CHECK TABLE t, v, sq;\nADMIN CHECK INDEX t i;\nADMIN SHOW t NEXT_ROW_ID;\nADMIN CLEANUP TABLE LOCK t;\nADMIN CHECK TABLE nosuch;\nADMIN CHECKSUM TABLE nosuch;\nADMIN SHOW nosuch NEXT_ROW_ID;\nADMIN CLEANUP TABLE LOCK nosuch;\nADMIN CHECK INDEX nosuch i;\nADMIN RECOVER INDEX nosuch i;\nADMIN CLEANUP INDEX nosuch i;\nADMIN FLUSH BINDINGS;\nADMIN SHOW SLOW TOP 3;\nDROP TABLE nokey;\nADMIN CHECK TABLE nokey;", complete: true},
	// The standalone admin statements this harness's single tidb-server does run:
	// the walk must follow them without reporting anything, or one in a change would
	// end the walk and hide what comes after it. PAUSE, RESUME, STOP and PURGE BACKUP
	// LOGS and the rest answer 1105 for want of TiKV here, which says nothing about
	// the walk, so tidb_admin_test.go pins those.
	{name: "standalone admin statements", change: "RECOMMEND INDEX SHOW;\nRECOMMEND INDEX RUN FOR 'select * from t where a = 1';\nSET CONFIG tikv nosuch.item = 1;\nALTER RANGE global PLACEMENT POLICY DEFAULT;\nALTER RANGE meta PLACEMENT POLICY SET DEFAULT;\nKILL 999999;\nKILL QUERY 999999;\nKILL TIDB 999999;\nKILL TIDB CONNECTION 999999;\nCANCEL BR JOB 1;\nSHOW BR JOB QUERY 1;\nSHOW BACKUP METADATA FROM 'noop://';\nFLUSH PRIVILEGES;\nDROP TABLE nosuch;", complete: true},
	{name: "unknown by design", change: "DROP DATABASE nosuch;\nRENAME TABLE t TO nodb.t;\nCREATE VIEW nodb.w AS SELECT 1 AS a;\nCREATE TABLE x AS SELECT 1 AS a;\nCREATE TABLE x (a int, b int UNIQUE);\nALTER TABLE x DROP INDEX zz;\nALTER TABLE nokey ADD COLUMN _tidb_rowid int;\nALTER TABLE nokey ADD COLUMN y int AFTER _tidb_rowid;\nALTER TABLE nokey DROP COLUMN _tidb_rowid;\nALTER TABLE t ADD COLUMN q int, ADD INDEX kq (q);\nALTER TABLE t DROP COLUMN IF EXISTS a, DROP COLUMN a;\nALTER TABLE t ALTER COLUMN a SET DEFAULT 1, MODIFY a int;\nALTER TABLE t DROP CONSTRAINT nosuch;\nINSERT INTO v VALUES (1);\nCREATE TABLE c3 (id int, a int, FOREIGN KEY (id) REFERENCES r (id), CONSTRAINT fk_1 FOREIGN KEY (a) REFERENCES r (id));\nCREATE PROCEDURE p() SELECT 1;\nCREATE TABLE t (a int);"},
}

// The walk's tests replay their tapes (testdata/tapes) and start no server.
// A recording asks the pinned one:
//
//	OMNI_RECORD=1 go test ./tidb/review/ -run '^TestWalkThrough(Against|Sweep)TiDB$'
//
// A case takes three connections, each a stream of its tape: one sets shop up
// and closes, so its temporary tables and session settings end before the
// change; one syncs the target and then lists the server's objects around
// every statement; and the change runs on the third, as Bytebase runs it.
// What they send follows from the case and the server's answers alone, never
// from what the walk reports, so a change to the walk replays.

func TestWalkThroughAgainstTiDB(t *testing.T) {
	var found, rejected int
	for _, tt := range walkCases {
		t.Run(tt.name, func(t *testing.T) {
			f, r := judgeTiDB(t, walkBase, tt, false)
			found += f
			rejected += r
		})
	}
	t.Logf("found %d of the %d statements the server rejects", found, rejected)
}

// systemDatabases are the databases TiDB keeps for itself.
const systemDatabases = "('mysql', 'information_schema', 'performance_schema', 'metrics_schema', 'sys')"

// emptyTiDB leaves the pinned server holding no database a test made, an
// empty test, the global foreign_key_checks on, and CHECK constraints
// enforced, which TiDB otherwise parses and drops. It runs in a recording
// only, outside the tape (testcontainer.Reset), so a tape starts from the
// same server whatever ran before it.
func emptyTiDB(t testing.TB) {
	t.Helper()
	testcontainer.Reset(t, func(ctx context.Context, db *sql.DB) error {
		conn, err := db.Conn(ctx)
		if err != nil {
			return err
		}
		defer conn.Close()
		rows, err := conn.QueryContext(ctx, "SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE LOWER(SCHEMA_NAME) NOT IN "+systemDatabases)
		if err != nil {
			return err
		}
		var names []string
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				rows.Close()
				return err
			}
			names = append(names, n)
		}
		if err := rows.Close(); err != nil {
			return err
		}
		// A table of one database may reference another's.
		stmts := []string{"SET GLOBAL foreign_key_checks = 1", "SET GLOBAL tidb_enable_check_constraint = ON", "SET foreign_key_checks = 0"}
		for _, n := range names {
			stmts = append(stmts, "DROP DATABASE `"+strings.ReplaceAll(n, "`", "``")+"`")
		}
		stmts = append(stmts, "CREATE DATABASE test")
		for _, q := range stmts {
			if _, err := conn.ExecContext(ctx, q); err != nil {
				return fmt.Errorf("%s: %w", q, err)
			}
		}
		return nil
	})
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

// judgeTiDB sets shop up from base on an empty server, syncs it, and runs the
// change on a session of its own with shop selected, as Bytebase runs it,
// holding the walk to it (walktest.Judge). With lenient, a setup statement
// the server refuses is passed over: a sweep's base is random.
func judgeTiDB(t *testing.T, base string, c walkCase, lenient bool) (found, rejected int) {
	t.Helper()
	ctx := context.Background()
	emptyTiDB(t)

	setup := testcontainer.Open(t)
	mustExec(t, setup, "CREATE DATABASE shop", "USE shop")
	mustExec(t, setup, splitWalk(base)...)
	for _, q := range splitWalk(c.setup) {
		_, err := setup.ExecContext(ctx, q)
		var me *gomysql.MySQLError
		if err != nil && !(lenient && errors.As(err, &me)) {
			t.Fatalf("setup %s: %v", q, err)
		}
	}
	// The change's session starts from the global foreign_key_checks, which a
	// sweep's base may have turned off.
	mustExec(t, setup, "SET GLOBAL foreign_key_checks = 1")
	if c.checksOff {
		// TiDB's own default, for the rest of the case. emptyTiDB turns the
		// checks on again before the next.
		mustExec(t, setup, "SET GLOBAL tidb_enable_check_constraint = OFF")
	}
	// The setup's temporary tables and session settings end with its session.
	if err := setup.Close(); err != nil {
		t.Fatal(err)
	}

	catalog := testcontainer.OpenWith(t, testcontainer.Options{MultiStatements: true})
	mustExec(t, catalog, "SET SESSION group_concat_max_len = 16777216")
	schema := walkSync(t, catalog)

	// The session checks foreign keys, as the target says, whatever global
	// a sweep's base left for it to start from.
	session := testcontainer.Open(t)
	mustExec(t, session, "USE shop", "SET foreign_key_checks = 1")
	e := &tidbEngine{
		session: session,
		catalog: catalog,
		target: review.Target{
			Schema: schema,
			// TiDB's lower_case_table_names is 2, and fixed.
			LowerCaseTableNames: 2,
			ForeignKeyChecks:    review.SwitchOn,
		},
	}
	return walktest.Judge(t, e, c.change, c.complete)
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

// tidbEngine is TiDB's side of one change (walktest.Lister). TiDB commits
// DDL as it runs, so a rejected statement leaves the database as it was only
// through its own atomicity, which the list taken before and after it shows.
type tidbEngine struct {
	// session is the change's session, and catalog the connection that
	// lists the server's objects.
	session *sql.DB
	catalog *sql.DB
	target  review.Target
	// reported is the statement of the finding Report returned last, which
	// walktest passes to Codes next.
	reported string
}

// RejectsPartially marks TiDB as a server that may change the database in
// a statement it rejects: multi-object drops drop what they find before
// they fail, and a repeated DROP FOREIGN KEY drops the key first
// (walktest.PartialRejecter).
func (*tidbEngine) RejectsPartially() {}

func (e *tidbEngine) Statements(change string) []string { return splitWalk(change) }

func (e *tidbEngine) Exec(t testing.TB, stmt string) walktest.Outcome {
	t.Helper()
	if _, err := e.session.ExecContext(context.Background(), stmt); err != nil {
		var me *gomysql.MySQLError
		if !errors.As(err, &me) {
			t.Fatalf("%s: %v", stmt, err)
		}
		return walktest.Outcome{Code: strconv.Itoa(int(me.Number)), Message: me.Message}
	}
	return walktest.Outcome{}
}

func (e *tidbEngine) Report(t testing.TB, change string) *walktest.Finding {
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

func (e *tidbEngine) Violation(t testing.TB, change string) *walk.Violation {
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

// walkCodes maps a finding's message to the TiDB errors it stands for.
// 8200 is TiDB's "Unsupported operate same column" and its kin. Where one
// text stands for several statements' errors, the statement it is on
// (leads) tells them apart: DROP TABLE and TRUNCATE refuse a view as a
// missing table.
var walkCodes = []struct {
	match func(m, stmt string) bool
	codes []string
}{
	// The shape and foreign key checks (walk_table_shape.go, walk_fk.go,
	// walk_columns.go), first: their texts begin as others' do.
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.HasSuffix(m, " so a foreign key can't set it to `NULL`.")
	}, []string{"1830"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Referenced column ") }, []string{"3734"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "No index of ") && strings.HasSuffix(m, " starts with the columns a foreign key references there.")
	}, []string{"1822"}},
	{func(m, stmt string) bool {
		return strings.HasPrefix(m, "Table ") && strings.Contains(m, " is referenced by foreign key ") && leads(stmt, "TRUNCATE")
	}, []string{"1701"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Table ") && strings.Contains(m, " is referenced by foreign key ")
	}, []string{"3730"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, " is in foreign key ") && strings.HasSuffix(m, ", and can't be dropped.")
	}, []string{"1828", "8200"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, " is referenced by foreign key ") && strings.HasSuffix(m, ", and can't be dropped.")
	}, []string{"1829", "8200"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Index ") && strings.HasSuffix(m, ", and no other index does.")
	}, []string{"1553"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Check constraint ") && strings.HasSuffix(m, ", which can't be dropped or renamed.")
	}, []string{"3959"}},
	{func(m, _ string) bool {
		return (strings.HasPrefix(m, "Foreign key ") || strings.HasPrefix(m, "A foreign key ")) && strings.HasSuffix(m, ", types that don't match.")
	}, []string{"3780"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB can't drop column ") && strings.Contains(m, ", which is in the primary key of ")
	}, []string{"8200", "3855"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB can't drop column ") || strings.HasPrefix(m, "TiDB can't change primary key column ") ||
			strings.HasPrefix(m, "TiDB can't change column ") && strings.Contains(m, ", which rewrites its data, in partitioned table ")
	}, []string{"8200"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "TiDB can't move `AUTO_ID_CACHE` ") }, []string{"1105"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB can't drop the primary key of ") || strings.HasPrefix(m, "TiDB can't set `SHARD_ROW_ID_BITS` on ")
	}, []string{"8200"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "TTL column ") }, []string{"8148"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " can't be invisible.") }, []string{"3522"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB can't change whether generated column ") || strings.HasPrefix(m, "TiDB can't change the expression of generated column ")
	}, []string{"3106"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, " is read by generated column ")
	}, []string{"3108"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Every unique key of ") }, []string{"1503", "8264"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "TiDB can't add an index or a constraint with ") }, []string{"1846"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Collation ") && strings.Contains(m, " isn't one of character set ")
	}, []string{"1253"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Generated column ") && strings.HasSuffix(m, ", whose value isn't deterministic.")
	}, []string{"3102", "3106"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "An expression index can't call ")
	}, []string{"3758"}},
	{func(m, _ string) bool { return strings.Contains(m, " reads a JSON document or a string, and column ") }, []string{"3146"}},
	{func(m, _ string) bool { return m == "`APPROX_PERCENTILE` takes 2 arguments." }, []string{"1105"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Temporary table ") && strings.HasSuffix(m, " already exists.")
	}, []string{"1050"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Temporary table ") }, []string{"1051"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Referenced table ") || strings.HasSuffix(m, ", not a table a foreign key can reference.")
	}, []string{"1824", "3734", "3780"}},
	{func(m, _ string) bool {
		return saysTwice(m, "foreign key", "declares", "adds") || strings.HasPrefix(m, "Foreign key ") && strings.Contains(m, " already exists in ")
	}, []string{"1826"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "TiDB doesn't accept `RENAME TABLE` of view ") }, []string{"1450"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Foreign key ") || saysTwice(m, "foreign key", "drops")
	}, []string{"1091"}},
	{func(m, _ string) bool {
		return (strings.HasPrefix(m, "Table ") || strings.HasPrefix(m, "View ") || strings.HasPrefix(m, "Sequence ")) && strings.HasSuffix(m, " already exists.") ||
			strings.HasPrefix(m, "The name ") && strings.HasSuffix(m, " is already taken.")
	}, []string{"1050"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " already has a primary key.") }, []string{"1068", "8200"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " has no primary key.") }, []string{"1091"}},
	{func(m, stmt string) bool {
		return strings.HasSuffix(m, ", not a table.") && leads(stmt, "DROP TABLE", "DROP TABLES", "TRUNCATE")
	}, []string{"1146", "1051"}},
	{func(m, _ string) bool {
		return (strings.HasPrefix(m, "Table ") || strings.HasPrefix(m, "`")) && strings.HasSuffix(m, " doesn't exist.")
	}, []string{"1146", "1051"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "View ") }, []string{"1051"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " has conflicting options.") }, []string{"4136"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Sequence ") }, []string{"4139", "1146"}},
	{func(m, _ string) bool { return saysWrongKind(m) }, []string{"1347"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Database ") && strings.HasSuffix(m, " already exists.")
	}, []string{"1007"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Database ") }, []string{"1049", "1008", "1025"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "No database is selected for ") }, []string{"1046"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, " is read by the partitioning of ")
	}, []string{"3855"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Column ") && strings.Contains(m, " already exists in ") || saysTwice(m, "column", "declares", "adds", "drops")
	}, []string{"1060", "1091", "8200"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Column ") }, []string{"1054", "1091", "1072", "1488"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Index ") && strings.Contains(m, " already exists in ") || saysTwice(m, "index", "declares", "adds")
	}, []string{"1061", "8200"}},
	{func(m, _ string) bool { return m == reservedPrimary }, []string{"1280"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Index ") || saysTwice(m, "index", "drops") || m == "This statement drops the primary key twice."
	}, []string{"1091", "1176", "8200", "8109", "1505"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't accept `RENAME TO` with other changes ")
	}, []string{"8200"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't support `HISTORY` partitions.") ||
			strings.HasPrefix(m, "TiDB doesn't support `CURRENT` partitions.")
	}, []string{"4113", "1480", "1505"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB can't exchange a partition of ")
	}, []string{"1732", "1505"}},
	{func(m, _ string) bool {
		return saysTwice(m, "partition", "declares") || saysTwice(m, "subpartition", "declares")
	}, []string{"1517", "1479", "1505"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Table ") && strings.HasSuffix(m, " is not partitioned.")
	}, []string{"1505", "1105"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "TiDB can't cache ") }, []string{"8242"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`COALESCE PARTITION` works only on ") }, []string{"1509"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "`REORGANIZE PARTITION` of ") || strings.HasPrefix(m, "TiDB can't change the character set of ")
	}, []string{"8200"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Each partition of ") }, []string{"1492"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition ") && strings.Contains(m, " needs `VALUES ")
	}, []string{"1479"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition ") && strings.Contains(m, " can't use `VALUES ")
	}, []string{"1480"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition ") && strings.Contains(m, " can't have more than one ")
	}, []string{"1657"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition ") && strings.Contains(m, " already exists in ")
	}, []string{"1517"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition ") && strings.Contains(m, " can't use `VALUES` with ")
	}, []string{"1480"}},
	{func(m, stmt string) bool {
		return strings.HasPrefix(m, "Partition ") && strings.Contains(m, " doesn't exist in ") && strings.Contains(strings.ToUpper(stmt), "DROP PARTITION")
	}, []string{"1507"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition ") && strings.Contains(m, " doesn't exist in ")
	}, []string{"1735"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "Partition column ") }, []string{"1659"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "This statement removes every partition of ") }, []string{"1508"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "`DROP PARTITION` works only on ") }, []string{"1512"}},
	{func(m, _ string) bool { return m == "`COALESCE PARTITION` must remove at least one partition." }, []string{"1515"}},
	{func(m, _ string) bool { return m == "`MAXVALUE` can only bound the last partition." }, []string{"1481"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Each partition's `VALUES LESS THAN` bound must be greater ")
	}, []string{"1493"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "The partitions' `VALUES IN` name ") }, []string{"1495"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't support a foreign key on partitioned table ")
	}, []string{"1506"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Table ") && strings.HasSuffix(m, " column to rebase.")
	}, []string{"8216"}},
	{func(m, _ string) bool { return m == "A view's query can't read a variable." }, []string{"1351", "1350"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A view's query can't hold a parameter marker ") }, []string{"1149"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, "()` needs at least one argument.") }, []string{"1582"}},
	{func(m, _ string) bool { return m == "`USER()` takes no argument." }, []string{"1582"}},
	{func(m, _ string) bool { return m == "A `ROWS` window frame counts whole rows, not a fraction." }, []string{"3586"}},
	{func(m, _ string) bool { return strings.HasSuffix(m, " takes a constant, not a column, as its count.") }, []string{"1210"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Window ") && strings.Contains(m, " isn't defined in the query's ")
	}, []string{"3579", "1210"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Window ") && strings.HasSuffix(m, " is defined twice.")
	}, []string{"3591"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A window frame can't start at ") }, []string{"3584"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "A window frame can't end ")
	}, []string{"3585"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "A `ROWS` window frame can't take an `INTERVAL` bound.")
	}, []string{"3596", "3585"}},
	{func(m, _ string) bool { return saysTwice(m, "view column", "names") }, []string{"1060"}},
	{func(m, _ string) bool { return m == "TiDB doesn't support `MATCH ... AGAINST`." }, []string{"1105"}},
	{func(m, _ string) bool {
		return m == "TiDB doesn't support a `GROUPS` window frame." ||
			m == "TiDB doesn't support `CAST(... AS ... ARRAY)` outside an index."
	}, []string{"1235"}},
	{func(m, _ string) bool {
		return strings.HasSuffix(m, " literal.") && strings.Contains(m, "` isn't a valid ")
	}, []string{"1292"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Function ") && strings.HasSuffix(m, " has no stored functions.")
	}, []string{"1305"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "A select item can't be a row of ") }, []string{"1241"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't support `CREATE TABLE ... SELECT`.") ||
			strings.HasPrefix(m, "TiDB doesn't support `CONVERT TO CHARSET DEFAULT`.") ||
			strings.HasPrefix(m, "TiDB doesn't support partition option ") ||
			strings.HasPrefix(m, "TiDB doesn't support column indexes on view ") ||
			strings.HasPrefix(m, "`FOREIGN KEY` can't reference a functional expression.")
	}, []string{"1105"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't support table option `UNION`.")
	}, []string{"8232"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't support table option `INSERT_METHOD`.")
	}, []string{"8233"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't recognize storage engine ")
	}, []string{"1286"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't recognize `AFFINITY` value ")
	}, []string{"8266"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB requires `ATTRIBUTES` entries ")
	}, []string{"8237"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't support adding column ") && strings.HasSuffix(m, " with `AUTO_RANDOM`.")
	}, []string{"8216"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't support a `STORED` generated column ")
	}, []string{"3106"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't support a sequence default ")
	}, []string{"8230"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't support ") ||
			strings.HasPrefix(m, "TiDB requires `FIRST` and `LAST` partitions ")
	}, []string{"8200"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't recognize character set ")
	}, []string{"1115"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "TiDB doesn't allow ") && strings.HasSuffix(m, " in a column `DEFAULT` expression.")
	}, []string{"3770"}},
	{func(m, _ string) bool {
		return strings.HasSuffix(m, " has an invalid default value for its type.")
	}, []string{"1067"}},
	{func(m, _ string) bool {
		return strings.HasSuffix(m, " has an invalid `ON UPDATE` clause for its type.")
	}, []string{"1294"}},
	{func(m, _ string) bool {
		return strings.Contains(m, " declares duplicate ENUM value ") || strings.Contains(m, " declares duplicate SET value ")
	}, []string{"1291"}},
	{func(m, _ string) bool {
		return m == "`CREATE TABLE` must define at least one column."
	}, []string{"1113"}},
	{func(m, _ string) bool {
		return m == "`CREATE VIEW` expands `*` with no table to read from."
	}, []string{"1051"}},
	{func(m, _ string) bool {
		return m == "`FOREIGN KEY` must name the referenced columns." || m == "`FOREIGN KEY` must reference as many columns as it holds."
	}, []string{"1239"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "An expression index can't be a lone column") }, []string{"3762"}},
	{func(m, _ string) bool { return m == "A primary key can't hold an expression." }, []string{"3756"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Generated column ") && strings.Contains(m, " can't read `AUTO_INCREMENT` column ")
	}, []string{"3109"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Generated column ") && strings.HasSuffix(m, ", which is defined after it.")
	}, []string{"3107"}},
	{func(m, _ string) bool { return strings.HasPrefix(m, "TiDB doesn't recognize collation ") }, []string{"1273"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "Partition bound expression can't reference column ")
	}, []string{"1054", "1480", "1505"}},
	{func(m, _ string) bool {
		return strings.HasPrefix(m, "The name ") && strings.HasSuffix(m, "'s 64-character limit.")
	}, []string{"1059"}},
}

// saysTwice reports whether a message says the statement names kind
// twice, by one of verbs.
func saysTwice(m, kind string, verbs ...string) bool {
	for _, v := range verbs {
		if strings.HasPrefix(m, "This statement "+v+" "+kind+" ") && strings.HasSuffix(m, " twice.") {
			return true
		}
	}
	return false
}

// saysWrongKind reports whether a message says a relation is of another
// kind than the statement needs.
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

func (e *tidbEngine) Codes(message string) []string {
	for _, c := range walkCodes {
		if c.match(message, e.reported) {
			return c.codes
		}
	}
	return nil
}

// tidbInventory lists every object a change may make in a user database,
// one to a line: its space, database, table, name, and kind, separated by
// tabs. A database's line holds its name alone. A session's local temporary
// tables are in no information_schema view, its own included, so Inventory
// looks for them by name (temporaryCandidates).
const tidbInventory = `SELECT COUNT(*), GROUP_CONCAT(o.line ORDER BY BINARY o.line SEPARATOR '\n') FROM (
SELECT CONCAT_WS('\t', 'database', SCHEMA_NAME, '', '', '') AS line, SCHEMA_NAME AS db FROM information_schema.SCHEMATA
UNION ALL SELECT CONCAT_WS('\t', 'relation', TABLE_SCHEMA, '', TABLE_NAME, TABLE_TYPE), TABLE_SCHEMA FROM information_schema.TABLES
UNION ALL SELECT CONCAT_WS('\t', 'column', TABLE_SCHEMA, TABLE_NAME, COLUMN_NAME, ''), TABLE_SCHEMA FROM information_schema.COLUMNS
UNION ALL SELECT DISTINCT CONCAT_WS('\t', 'index', TABLE_SCHEMA, TABLE_NAME, INDEX_NAME, ''), TABLE_SCHEMA FROM information_schema.STATISTICS
UNION ALL SELECT CONCAT_WS('\t', 'table foreign key', CONSTRAINT_SCHEMA, TABLE_NAME, CONSTRAINT_NAME, ''), CONSTRAINT_SCHEMA FROM information_schema.REFERENTIAL_CONSTRAINTS
) o WHERE LOWER(o.db) NOT IN ` + systemDatabases

// Inventory lists the server's objects with tidbInventory, and the session's
// temporary tables of the names the change creates.
func (e *tidbEngine) Inventory(t testing.TB, change string) []walktest.Object {
	t.Helper()
	ctx := context.Background()
	var n int
	var lines sql.NullString
	if err := e.catalog.QueryRowContext(ctx, tidbInventory).Scan(&n, &lines); err != nil {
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
			switch kind {
			case "BASE TABLE":
				kind = relTable
			case "VIEW":
				kind = relView
			case "SEQUENCE":
				kind = relSequence
			default:
				kind = strings.ToLower(kind)
			}
			objects = append(objects, walktest.Object{Key: walk.Key{Space: spaceRelation, Parent: walk.Path(db), Name: name}, Kind: kind})
		case spaceColumn, spaceIndex, spaceTableForeignKey:
			objects = append(objects, walktest.Object{Key: walk.Key{Space: space, Parent: walk.Path(db, table), Name: name}})
		default:
			t.Fatalf("an object of the unknown space %q: %q", space, line)
		}
	}
	if n != 0 {
		t.Fatalf("the server listed %d more objects than it wrote, so the list is cut short: raise group_concat_max_len", n)
	}
	// A temporary table shadows a table of its name, and SHOW CREATE TABLE
	// shows the temporary one.
	for _, db := range databases {
		for _, name := range temporaryCandidates(change) {
			if table, ok := e.temporary(t, db, name); ok {
				objects = append(objects, walktest.Object{Key: walk.Key{Space: spaceTemporary, Parent: walk.Path(db), Name: table}})
			}
		}
	}
	return objects
}

// temporary reports whether the session holds a temporary table of the name
// in db, and its name as stored. SHOW CREATE TABLE of a view or a sequence
// answers other columns, and of nothing an error.
func (e *tidbEngine) temporary(t testing.TB, db, name string) (string, bool) {
	t.Helper()
	q := "SHOW CREATE TABLE " + quoteName(db) + "." + quoteName(name)
	rows, err := e.session.QueryContext(context.Background(), q)
	var me *gomysql.MySQLError
	if errors.As(err, &me) {
		return "", false
	}
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	values := make([]sql.NullString, len(columns))
	into := make([]any, len(values))
	for i := range values {
		into[i] = &values[i]
	}
	if !rows.Next() {
		t.Fatalf("%s: no row: %v", q, rows.Err())
	}
	if err := rows.Scan(into...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	if columns[0] != "Table" || !strings.HasPrefix(values[1].String, "CREATE TEMPORARY TABLE") {
		return "", false
	}
	return values[0].String, true
}

// createTemporary matches the name a CREATE TEMPORARY TABLE creates,
// unqualified or after its database.
var createTemporary = regexp.MustCompile("(?i)\\bCREATE\\s+TEMPORARY\\s+TABLE\\s+(?:IF\\s+NOT\\s+EXISTS\\s+)?((?:`[^`]+`|\\w+)(?:\\.(?:`[^`]+`|\\w+))?)")

// temporaryCandidates returns the names of the temporary tables a change
// creates, without their database and folded, sorted. Inventory looks for
// each in every database, so it needs no USE the change makes.
func temporaryCandidates(change string) []string {
	seen := map[string]bool{}
	for _, m := range createTemporary.FindAllStringSubmatch(change, -1) {
		parts := strings.Split(m[1], ".")
		name := strings.ToLower(strings.Trim(parts[len(parts)-1], "`"))
		seen[name] = true
	}
	return slices.Sorted(maps.Keys(seen))
}

func quoteName(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }

// Same compares a key the walk claims to a stored one. The walk folds an
// ASCII name and marks one outside ASCII (nameKey): a marked name compares as
// written, and every other as TiDB folds it, lower_case_table_names 2
// included.
func (e *tidbEngine) Same(claimed, stored walk.Key) bool {
	if claimed.Space != stored.Space {
		return false
	}
	return slices.EqualFunc(append(walk.Names(claimed.Parent), claimed.Name), append(walk.Names(stored.Parent), stored.Name), func(c, s string) bool {
		if name, marked := strings.CutPrefix(c, nonASCII); marked {
			return name == s
		}
		return c == strings.ToLower(s)
	})
}

// walkSync reads shop as Bytebase's TiDB sync does, query for query, in
// the parts WalkThrough reads: indexes from TIDB_INDEXES; columns; views
// from VIEWS; foreign keys from REFERENTIAL_CONSTRAINTS joined to
// KEY_COLUMN_USAGE; check constraints from CHECK_CONSTRAINTS joined to
// TABLE_CONSTRAINTS; sequences from SEQUENCES; and from TABLES the BASE
// TABLE rows as tables and the VIEW rows VIEWS lists as views, passing
// over the others, a sequence's included. A sync that lists less than the
// server holds then shows in the oracle as a false finding.
//
// bytebase: backend/plugin/db/tidb/sync.go — SyncDBSchema,
// getForeignKeyList, getCheckConstraintList, getSequenceList
func walkSync(t *testing.T, db *sql.DB) *metadata.DatabaseSchemaMetadata {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	query := func(q string, scan func(*sql.Rows) error) {
		t.Helper()
		rows, err := conn.QueryContext(ctx, q, "shop")
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		defer rows.Close()
		for rows.Next() {
			if err := scan(rows); err != nil {
				t.Fatal(err)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
	}
	indexes := make(map[string]map[string]*metadata.IndexMetadata)
	query("SELECT TABLE_NAME, KEY_NAME, NON_UNIQUE FROM information_schema.TIDB_INDEXES WHERE TABLE_SCHEMA = ?", func(r *sql.Rows) error {
		var table, key string
		var nonUnique bool
		if err := r.Scan(&table, &key, &nonUnique); err != nil {
			return err
		}
		if indexes[table] == nil {
			indexes[table] = make(map[string]*metadata.IndexMetadata)
		}
		if indexes[table][key] == nil {
			indexes[table][key] = &metadata.IndexMetadata{Name: key, Unique: !nonUnique, Primary: key == "PRIMARY"}
		}
		return nil
	})
	columns := make(map[string][]*metadata.ColumnMetadata)
	query("SELECT TABLE_NAME, IFNULL(COLUMN_NAME, '') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION", func(r *sql.Rows) error {
		var table, column string
		if err := r.Scan(&table, &column); err != nil {
			return err
		}
		columns[table] = append(columns[table], &metadata.ColumnMetadata{Name: column})
		return nil
	})
	views := make(map[string]bool)
	query("SELECT TABLE_NAME FROM information_schema.VIEWS WHERE TABLE_SCHEMA = ?", func(r *sql.Rows) error {
		var name string
		if err := r.Scan(&name); err != nil {
			return err
		}
		views[name] = true
		return nil
	})
	foreignKeys := make(map[string][]*metadata.ForeignKeyMetadata)
	query(`SELECT fks.TABLE_NAME, fks.CONSTRAINT_NAME, fks.REFERENCED_TABLE_NAME
		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS fks
			JOIN INFORMATION_SCHEMA.KEY_COLUMN_USAGE kcu
			ON fks.CONSTRAINT_SCHEMA = kcu.TABLE_SCHEMA
				AND fks.TABLE_NAME = kcu.TABLE_NAME
				AND fks.CONSTRAINT_NAME = kcu.CONSTRAINT_NAME
		WHERE kcu.POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND fks.CONSTRAINT_SCHEMA = ?
		ORDER BY fks.TABLE_NAME, fks.CONSTRAINT_NAME, kcu.ORDINAL_POSITION`, func(r *sql.Rows) error {
		var table, name, ref string
		if err := r.Scan(&table, &name, &ref); err != nil {
			return err
		}
		// One row per column: a key of several columns is one foreign key.
		if fks := foreignKeys[table]; len(fks) == 0 || fks[len(fks)-1].Name != name {
			foreignKeys[table] = append(fks, &metadata.ForeignKeyMetadata{Name: name, ReferencedTable: ref})
		}
		return nil
	})
	checks := make(map[string][]*metadata.CheckConstraintMetadata)
	query(`SELECT tc.TABLE_NAME, cc.CONSTRAINT_NAME
		FROM information_schema.CHECK_CONSTRAINTS cc
			JOIN information_schema.TABLE_CONSTRAINTS tc
				ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
				AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
		WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ? AND cc.CONSTRAINT_SCHEMA = tc.TABLE_SCHEMA`, func(r *sql.Rows) error {
		var table, name string
		if err := r.Scan(&table, &name); err != nil {
			return err
		}
		checks[table] = append(checks[table], &metadata.CheckConstraintMetadata{Name: name})
		return nil
	})
	s := &metadata.SchemaMetadata{}
	query("SELECT SEQUENCE_NAME FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME", func(r *sql.Rows) error {
		var name string
		if err := r.Scan(&name); err != nil {
			return err
		}
		s.Sequences = append(s.Sequences, &metadata.SequenceMetadata{Name: name})
		return nil
	})
	query("SELECT TABLE_NAME, TABLE_TYPE, IFNULL(ENGINE, ''), IFNULL(TIDB_PK_TYPE, '') FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME", func(r *sql.Rows) error {
		var name, kind, engine, pkType string
		if err := r.Scan(&name, &kind, &engine, &pkType); err != nil {
			return err
		}
		switch kind {
		case "BASE TABLE":
			table := &metadata.TableMetadata{Name: name, Columns: columns[name], ForeignKeys: foreignKeys[name], CheckConstraints: checks[name], Engine: engine, PrimaryKeyType: pkType}
			for _, key := range slices.Sorted(maps.Keys(indexes[name])) {
				table.Indexes = append(table.Indexes, indexes[name][key])
			}
			s.Tables = append(s.Tables, table)
		case "VIEW":
			if views[name] {
				s.Views = append(s.Views, &metadata.ViewMetadata{Name: name})
			}
		}
		return nil
	})
	return &metadata.DatabaseSchemaMetadata{Name: "shop", Schemas: []*metadata.SchemaMetadata{s}}
}

// The sweep's size and seed. They are fixed because the sweep's tape holds
// these changes: to sweep others, change them and record.
const (
	tidbSweepN    = 40
	tidbSweepSeed = 20261026
)

// TestWalkThroughSweepTiDB runs random changes over a small pool of names
// that collide often, case included, each on a random base. Precision must
// hold on every one; recall is logged.
//
// A change ends its judging at a statement TiDB rejects after changing the
// database (walktest.PartialRejecter). The templates leave out two ADD
// FOREIGN KEY of one name in one ALTER, which leave TiDB retrying the
// job's rollback without end.
func TestWalkThroughSweepTiDB(t *testing.T) {
	changes := walktest.SweepChanges(tidbSweepN, tidbSweepSeed, func(rng *rand.Rand) (string, string) {
		return walkSweepChange(rng, 8+rng.Intn(8)), walkSweepChange(rng, 15+rng.Intn(15))
	})
	var found, rejected int
	for i, c := range changes {
		t.Run(fmt.Sprintf("change%d", i), func(t *testing.T) {
			f, r := judgeTiDB(t, "", walkCase{setup: c.Base, change: c.Change}, true)
			found += f
			rejected += r
			if t.Failed() {
				t.Logf("base:\n%s\nchange:\n%s", c.Base, c.Change)
			}
		})
	}
	t.Logf("seed %d: found %d of the %d statements the server rejects", tidbSweepSeed, found, rejected)
}

func walkSweepChange(rng *rand.Rand, n int) string {
	pick := func(xs ...string) string { return xs[rng.Intn(len(xs))] }
	maybe := func(s string) string {
		if rng.Intn(3) == 0 {
			return s
		}
		return ""
	}
	db := func() string { return pick("", "", "", "q.") }
	name := func() string { return pick("a", "b", "c", "A", "v", "s") }
	tbl := func() string { return db() + name() }
	col := func() string { return pick("x", "y", "z", "X") }
	idx := func() string { return pick("i", "j", "x", "I") }
	fk := func() string { return pick("f", "F", "fk_1", "g") }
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
		switch rng.Intn(28) {
		case 0, 1:
			stmt = fmt.Sprintf("CREATE %sTABLE %s%s (id int PRIMARY KEY, x int%s, y int)", maybe("TEMPORARY "), maybe("IF NOT EXISTS "), tbl(), maybe(" UNIQUE"))
		case 2:
			stmt = fmt.Sprintf("CREATE TABLE %s (x int, y int, KEY %s (x)%s)", tbl(), idx(), maybe(", "+fkDef()+" (y) REFERENCES a (id)"))
		case 3:
			stmt = fmt.Sprintf("CREATE TABLE %s%s LIKE %s", maybe("IF NOT EXISTS "), tbl(), tbl())
		case 4:
			stmt = fmt.Sprintf("CREATE SEQUENCE %s%s", maybe("IF NOT EXISTS "), tbl())
		case 5:
			stmt = fmt.Sprintf("DROP %sTABLE %s%s%s", maybe("TEMPORARY "), maybe("IF EXISTS "), tbl(), maybe(", "+tbl()))
		case 6:
			stmt = fmt.Sprintf("DROP SEQUENCE %s%s%s", maybe("IF EXISTS "), tbl(), maybe(", "+tbl()))
		case 7:
			stmt = fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s int%s", tbl(), col(), maybe(" AFTER "+col()))
		case 8:
			stmt = fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s%s%s", tbl(), maybe("IF EXISTS "), col(), maybe(", ADD COLUMN "+col()+" int"))
		case 9:
			stmt = fmt.Sprintf("ALTER TABLE %s CHANGE %s %s int%s", tbl(), col(), col(), maybe(", "+pick("CHANGE "+col()+" "+col()+" int", "RENAME COLUMN "+col()+" TO "+col(), "MODIFY "+col()+" bigint")))
		case 10:
			stmt = fmt.Sprintf("ALTER TABLE %s ADD %sINDEX %s (%s)", tbl(), unique(), idx(), col())
		case 11:
			stmt = fmt.Sprintf("ALTER TABLE %s DROP INDEX %s%s", tbl(), idx(), maybe(", ADD INDEX "+idx()+" (id)"))
		case 12:
			stmt = fmt.Sprintf("ALTER TABLE %s ADD %s (x) REFERENCES %s (id)", tbl(), fkDef(), tbl())
		case 13:
			stmt = fmt.Sprintf("ALTER TABLE %s DROP FOREIGN KEY %s%s", tbl(), fk(), maybe(", "+pick("ADD COLUMN "+col()+" int", "DROP FOREIGN KEY "+fk())))
		case 14:
			stmt = fmt.Sprintf("ALTER TABLE %s %s", tbl(), pick("ADD PRIMARY KEY (x)", "DROP PRIMARY KEY", "RENAME INDEX i TO j", "RENAME TO "+name(), "ENGINE = InnoDB", "COMMENT 'x', RENAME TO "+name()))
		case 15:
			stmt = fmt.Sprintf("RENAME TABLE %s TO %s%s", tbl(), tbl(), maybe(", "+tbl()+" TO "+tbl()))
		case 16:
			stmt = fmt.Sprintf("CREATE %sINDEX %s%s ON %s (%s)", maybe("UNIQUE "), maybe("IF NOT EXISTS "), idx(), tbl(), col())
		case 17:
			stmt = fmt.Sprintf("DROP INDEX %s ON %s", idx(), tbl())
		case 18:
			stmt = fmt.Sprintf("CREATE %sVIEW %s AS SELECT 1 AS x", maybe("OR REPLACE "), tbl())
		case 19:
			stmt = fmt.Sprintf("DROP VIEW %s%s%s", maybe("IF EXISTS "), tbl(), maybe(", "+tbl()))
		case 20:
			stmt = pick("CREATE DATABASE q", "CREATE DATABASE IF NOT EXISTS q", "DROP DATABASE IF EXISTS q", "USE q", "USE shop")
		case 21:
			stmt = fmt.Sprintf("TRUNCATE TABLE %s", tbl())
		case 22:
			stmt = fmt.Sprintf("INSERT INTO %s (x) VALUES (1)", tbl())
		case 23:
			stmt = pick("SET foreign_key_checks = 0", "SET foreign_key_checks = 1", "SET GLOBAL foreign_key_checks = 0", "SET @@session.foreign_key_checks = 1, @@global.foreign_key_checks = 0")
		case 24:
			stmt = fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s int, DROP COLUMN %s", tbl(), col(), col())
		case 25:
			stmt = fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s%s", tbl(), col(), col(), maybe(", ADD COLUMN "+col()+" int"))
		case 26:
			stmt = fmt.Sprintf("CREATE TABLE %s AS SELECT 1 AS x", tbl())
		case 27:
			stmt = fmt.Sprintf("UPDATE %s SET x = 1", tbl())
		}
		b.WriteString(stmt)
		b.WriteString(";\n")
	}
	return b.String()
}
