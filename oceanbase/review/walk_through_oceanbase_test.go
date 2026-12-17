package review

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk/walktest"
)

// oceanBaseSchema is walkSchema as Bytebase syncs it from OceanBase, with
// an external table and a materialized view, whose storage table the sync
// lists as a table.
func oceanBaseSchema() *metadata.DatabaseSchemaMetadata {
	db := walkSchema()
	s := db.Schemas[0]
	s.Tables = append(s.Tables, &metadata.TableMetadata{Name: "__mv_container_500001", Columns: []*metadata.ColumnMetadata{{Name: "a", Type: "int(11)", Nullable: true}}})
	s.ExternalTables = []*metadata.ExternalTableMetadata{{Name: "ext", Columns: []*metadata.ColumnMetadata{{Name: "a"}}}}
	s.MaterializedViews = []*metadata.MaterializedViewMetadata{{Name: "mv", SkipDump: true}}
	return db
}

// TestWalkThroughOceanBase pins each delta of the OceanBase spec
// (docs/specs/2026-10-27-walk-through-oceanbase.md), against what MySQL's
// walk says of the same change where they differ.
func TestWalkThroughOceanBase(t *testing.T) {
	shop := review.Target{Schema: oceanBaseSchema(), LowerCaseTableNames: 1}
	oneFinding(t, "CREATE TABLE x (a int);\nCREATE TABLE t (a int);", 1, "Table `t` already exists.", shop)
	// method_opt is a statement that runs nothing; the walk follows it.
	noFinding(t, "FOR COLUMNS;", shop)
	oneFinding(t, "FOR COLUMNS;\nALTER TABLE t ADD COLUMN c int;\nALTER TABLE t ADD COLUMN c int;", 2, "Column `c` already exists in `t`.", shop)
	// An external table is a relation of no kind, as a synced one is: its
	// CREATE claims the name and its ALTER is followed like O7's.
	noFinding(t, "CREATE EXTERNAL TABLE ext2 (a INT) LOCATION '/tmp/x' FORMAT(TYPE = 'CSV');", shop)
	oneFinding(t, "CREATE EXTERNAL TABLE ext (a INT) LOCATION '/tmp/x' FORMAT(TYPE = 'CSV');", 0, "The name `ext` is already taken.", shop)
	noFinding(t, "CREATE EXTERNAL TABLE ext2 (a INT) LOCATION '/tmp/x' FORMAT(TYPE = 'CSV');\nALTER EXTERNAL TABLE ext2 ADD COLUMN b INT;", shop)
	// An ALTER EXTERNAL TABLE changes nothing the walk holds, and it does not
	// end the walk: the duplicate below is still found.
	oneFinding(t, "ALTER EXTERNAL TABLE ext ADD PARTITION() LOCATION '/tmp/x';\nALTER TABLE t ADD COLUMN c int;\nALTER TABLE t ADD COLUMN c int;", 2, "Column `c` already exists in `t`.", shop)
	// DROP TABLE takes an external table, the snapshot's or one the change made.
	noFinding(t, "DROP TABLE ext;", shop)
	noFinding(t, "CREATE EXTERNAL TABLE ext2 (a INT) LOCATION '/tmp/x' FORMAT(TYPE = 'CSV');\nDROP TABLE ext2;", shop)
	// A rename moves the ledger's name with it, so the new name is an external
	// table too, and the name goes when it is dropped.
	noFinding(t, "CREATE EXTERNAL TABLE ext2 (a INT) LOCATION '/tmp/x' FORMAT(TYPE = 'CSV');\nALTER EXTERNAL TABLE ext2 RENAME TO ext3;\nDROP TABLE ext3;", shop)
	oneFinding(t, "ALTER EXTERNAL TABLE ext RENAME TO t;", 0, "The name `t` is already taken.", shop)
	// ALTER EXTERNAL TABLE names an external table.
	oneFinding(t, "ALTER EXTERNAL TABLE nosuch ADD COLUMN b INT;", 0, "Table `nosuch` doesn't exist.", shop)
	oneFinding(t, "ALTER EXTERNAL TABLE t ADD COLUMN b INT;", 0, "`t` is a table, not an external table.", shop)

	t.Run("external tables and materialized views", func(t *testing.T) {
		// They share the tables' namespace, of no kind the walk claims.
		oneFinding(t, "CREATE TABLE ext (a int);", 0, "The name `ext` is already taken.", shop)
		oneFinding(t, "CREATE VIEW mv AS SELECT 1 AS a;", 0, "The name `mv` is already taken.", shop)
		oneFinding(t, "RENAME TABLE t TO mv;", 0, "The name `mv` is already taken.", shop)
		noFinding(t, "DROP VIEW ext;\nDROP TABLE mv;\nTRUNCATE TABLE ext;\nCREATE INDEX k ON mv (a);\nCREATE OR REPLACE VIEW ext AS SELECT 1 AS a;\nCREATE TABLE x LIKE mv;\nINSERT INTO ext VALUES (1);", shop)
		// What they hold is unknown, and ALTER TABLE of one ends the walk.
		noFinding(t, "ALTER TABLE ext DROP COLUMN zz;\nALTER TABLE t DROP COLUMN zz;", shop)
		noFinding(t, "RENAME TABLE mv TO mv2;\nALTER TABLE mv2 ADD COLUMN a int;", shop)
		oneFinding(t, "RENAME TABLE ext TO e2;\nDROP TABLE ext;", 1, "Table `ext` doesn't exist.", shop)
	})

	t.Run("materialized views the sync could not read", func(t *testing.T) {
		unread := oceanBaseSchema()
		unread.Schemas[0].MaterializedViews = nil
		target := review.Target{Schema: unread, LowerCaseTableNames: 1}
		noFinding(t, "DROP TABLE nosuch;\nALTER TABLE nosuch2 ADD COLUMN a int;\nRENAME TABLE nosuch3 TO x;", target)
		oneFinding(t, "ALTER TABLE t DROP COLUMN zz;", 0, "Column `zz` doesn't exist in `t`.", target)
		oneFinding(t, "DROP TABLE nosuch;", 0, "Table `nosuch` doesn't exist.", shop)
	})

	t.Run("ALTER TABLE of a view", func(t *testing.T) {
		noFinding(t, "ALTER TABLE v COMMENT 'x';\nCREATE TABLE t (a int);", shop)
		oneFinding(t, "ALTER TABLE nosuch COMMENT 'x';", 0, "Table `nosuch` doesn't exist.", shop)
	})

	t.Run("the primary key", func(t *testing.T) {
		// No invisible primary key: a table listed without PRIMARY has none.
		oneFinding(t, "ALTER TABLE nokey DROP PRIMARY KEY;", 0, "`nokey` has no primary key.", shop)
		oneFinding(t, "CREATE TABLE x (a int);\nALTER TABLE x DROP PRIMARY KEY;", 1, "`x` has no primary key.", shop)
		oneFinding(t, "ALTER TABLE nokey ADD COLUMN x int AFTER my_row_id;", 0, serverText("Unknown column 'my_row_id' in 'nokey'", 1054), shop)
		// A listed PRIMARY may be a secondary index of the name.
		noFinding(t, "ALTER TABLE t ADD PRIMARY KEY (a);", shop)
		// The hidden column of a keyless table is never listed.
		noFinding(t, "ALTER TABLE nokey ADD COLUMN y int AFTER __pk_increment;\nALTER TABLE nokey ADD COLUMN __pk_increment int;\nALTER TABLE t ALTER COLUMN __pk_increment SET DEFAULT 1;", shop)
		noFinding(t, "CREATE TABLE x (id int PRIMARY KEY);\nALTER TABLE x ADD COLUMN y int AFTER __pk_increment;", shop)
		noFinding(t, "CREATE TABLE x (id int PRIMARY KEY, y int);\nALTER TABLE x ADD COLUMN __pk_increment int;\nALTER TABLE x DROP COLUMN __pk_increment;\nALTER TABLE x DROP PRIMARY KEY;\nALTER TABLE x ADD COLUMN z int AFTER __pk_increment;", shop)
	})

	t.Run("indexes named PRIMARY", func(t *testing.T) {
		noFinding(t, "CREATE INDEX `PRIMARY` ON t (a);\nCREATE TABLE t (a int);", shop)
		noFinding(t, "ALTER TABLE t ADD INDEX `PRIMARY` (a);\nCREATE TABLE t (a int);", shop)
		noFinding(t, "DROP INDEX `PRIMARY` ON nokey;\nCREATE TABLE t (a int);", shop)
		noFinding(t, "ALTER TABLE nokey DROP INDEX `PRIMARY`;\nCREATE TABLE t (a int);", shop)
		noFinding(t, "ALTER TABLE t RENAME INDEX `PRIMARY` TO k;\nCREATE TABLE t (a int);", shop)
		oneFinding(t, "CREATE TABLE x (a int, KEY `PRIMARY` (a));", 0, serverText("Incorrect index name 'PRIMARY'", 1280), shop)
	})

	t.Run("foreign keys", func(t *testing.T) {
		// Every table keeps its foreign keys, whatever its engine.
		oneFinding(t, "ALTER TABLE t ENGINE=MyISAM;\nALTER TABLE t DROP FOREIGN KEY nosuch;", 1, "Foreign key `nosuch` doesn't exist in `t`.", shop)
		oneFinding(t, "CREATE TABLE my (id int, a int) ENGINE=MyISAM;\nALTER TABLE my DROP FOREIGN KEY nosuch;", 1, "Foreign key `nosuch` doesn't exist in `my`.", shop)
		// A foreign key dropped twice in one statement is dropped.
		oneFinding(t, "ALTER TABLE t DROP FOREIGN KEY fk1, DROP FOREIGN KEY fk1;\nALTER TABLE t DROP FOREIGN KEY fk1;", 1, "Foreign key `fk1` doesn't exist in `t`.", shop)
		// Generated names are <table>_OBFK_<16 digits>, and a rename keeps
		// them.
		const g = "CREATE TABLE g (id int PRIMARY KEY, b int, FOREIGN KEY (b) REFERENCES r (id));\n"
		noFinding(t, g+"ALTER TABLE g DROP FOREIGN KEY g_obfk_1700000000000000;", shop)
		oneFinding(t, g+"ALTER TABLE g DROP FOREIGN KEY g_ibfk_1;", 1, "Foreign key `g_ibfk_1` doesn't exist in `g`.", shop)
		noFinding(t, g+"RENAME TABLE g TO h;\nALTER TABLE h DROP FOREIGN KEY g_obfk_1700000000000000;", shop)
		oneFinding(t, g+"RENAME TABLE g TO h;\nALTER TABLE h DROP FOREIGN KEY h_obfk_1700000000000000;", 2, "Foreign key `h_obfk_1700000000000000` doesn't exist in `h`.", shop)
		// An unqualified parent is in the current database.
		on := review.Target{Schema: oceanBaseSchema(), LowerCaseTableNames: 1, ForeignKeyChecks: review.SwitchOn}
		const child = "CREATE DATABASE q;\nCREATE TABLE q.parent (id int PRIMARY KEY);\nCREATE TABLE q.child (id int, FOREIGN KEY (id) REFERENCES "
		noFinding(t, child+"r (id));", on)
		oneFinding(t, child+"parent (id));", 2, "Referenced table `parent` doesn't exist.", on)
		noFinding(t, "DROP DATABASE shop;\nCREATE TABLE q.c (id int, FOREIGN KEY (id) REFERENCES nosuch (id));", on)
	})

	t.Run("name lengths", func(t *testing.T) {
		long := func(n int) string { return strings.Repeat("a", n) }
		noFinding(t, "CREATE DATABASE "+long(100)+";\nALTER TABLE t ADD COLUMN "+long(100)+" int;\nCREATE TABLE x (a int, CONSTRAINT "+long(100)+" FOREIGN KEY (a) REFERENCES r (id));", shop)
		oneFinding(t, "ALTER TABLE t ADD COLUMN "+long(129)+" int;", 0, "The name "+review.Code(long(129))+" is longer than OceanBase's 128-character limit.", shop)
		oneFinding(t, "CREATE TABLE "+long(65)+" (a int);", 0, "The name `"+long(65)+"` is longer than OceanBase's 64-character limit.", shop)
		oneFinding(t, "CREATE INDEX "+long(65)+" ON t (a);", 0, "The name `"+long(65)+"` is longer than OceanBase's 64-character limit.", shop)
		// The name after FOREIGN KEY names nothing: the foreign key takes
		// its symbol or a generated name, and adds no index.
		for _, stmt := range []string{"CREATE TABLE w (a int, FOREIGN KEY " + long(129) + " (a) REFERENCES r (id));", "ALTER TABLE nokey ADD FOREIGN KEY " + long(129) + " (a) REFERENCES r (id);"} {
			noFinding(t, stmt, shop)
		}
		oneFinding(t, "CREATE TABLE w (a int, FOREIGN KEY fw (a) REFERENCES r (id));\nALTER TABLE w DROP FOREIGN KEY fw;", 1, "Foreign key `fw` doesn't exist in `w`.", shop)
	})

	t.Run("SET foreign_key_checks", func(t *testing.T) {
		on := review.Target{Schema: oceanBaseSchema(), LowerCaseTableNames: 1, ForeignKeyChecks: review.SwitchOn}
		const fk = "CREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nosuch (id));"
		const missing = "Referenced table `nosuch` doesn't exist."
		// A scope keyword reaches only the first assignment.
		const scoped = "SET GLOBAL foreign_key_checks = 1, foreign_key_checks = 0;\n" + fk
		noFinding(t, scoped, on)
		// A later assignment writes its own scope, and it reaches no other.
		oneFinding(t, "SET @a = 1, GLOBAL foreign_key_checks = 0;\n"+fk, 1, missing, on)
		noFinding(t, "SET GLOBAL sql_mode = '', SESSION foreign_key_checks = 0;\n"+fk, on)
		noFinding(t, "SET SESSION sql_mode = '', GLOBAL sql_mode = '', foreign_key_checks = 0;\n"+fk, on)
		oneFinding(t, "SET GLOBAL foreign_key_checks = 0;\n"+fk, 1, missing, on)
		oneFinding(t, "SET GLOBAL foreign_key_checks = 0, wait_timeout = 28800;\n"+fk, 1, missing, on)
		// An assignment after one to DEFAULT may not take its value.
		const afterDefault = "SET foreign_key_checks = 0;\nSET sql_mode = DEFAULT, foreign_key_checks = 1;\n" + fk
		noFinding(t, afterDefault, on)
		oneFinding(t, "SET foreign_key_checks = 0;\nSET foreign_key_checks = 1, sql_mode = DEFAULT;\n"+fk, 2, missing, on)
		oneFinding(t, "SET foreign_key_checks = 0;\nSET sql_mode = 'STRICT_TRANS_TABLES', foreign_key_checks = 1;\n"+fk, 2, missing, on)
	})

	t.Run("DROP DATABASE drops its temporary tables", func(t *testing.T) {
		const change = "CREATE DATABASE q;\nCREATE TEMPORARY TABLE q.tmp (a int);\nDROP DATABASE q;\nCREATE DATABASE q;\nDROP TEMPORARY TABLE q.tmp;"
		oneFinding(t, change, 4, "Temporary table `q.tmp` doesn't exist.", shop)
	})

	t.Run("views", func(t *testing.T) {
		oneFinding(t, "DROP VIEW IF EXISTS t;", 0, "`t` is a table, not a view.", shop)
		noFinding(t, "CREATE TEMPORARY TABLE t (a int);\nDROP VIEW IF EXISTS t;", shop)
		const move = "CREATE DATABASE q;\nRENAME TABLE v TO q.v;\nDROP VIEW v;"
		oneFinding(t, move, 2, "View `v` doesn't exist.", shop)
	})

	t.Run("routines and events", func(t *testing.T) {
		// No loadable function: an unqualified DROP FUNCTION is the stored
		// one's, but with no database selected.
		oneFinding(t, "DROP FUNCTION nosuch;", 0, "Function `nosuch` doesn't exist.", shop)
		noFinding(t, "DROP DATABASE shop;\nDROP FUNCTION IF EXISTS f;\nDROP FUNCTION f;", shop)
		oneFinding(t, "DROP DATABASE shop;\nDROP PROCEDURE IF EXISTS p;", 1, "No database is selected for `p`.", shop)
		// A listed event may be a dropped database's.
		noFinding(t, "CREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SELECT 1;", shop)
		noFinding(t, "CREATE EVENT e9 ON SCHEDULE EVERY 1 DAY STARTS '2090-01-01' DO SELECT 1;\nALTER EVENT e9 RENAME TO e;", shop)
		oneFinding(t, "DROP EVENT nosuch;", 0, "Event `nosuch` doesn't exist.", shop)
		oneFinding(t, "CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY DO SELECT 1;\nCREATE EVENT E2 ON SCHEDULE EVERY 1 DAY DO SELECT 1;", 1, "Event `E2` already exists.", shop)
		// OceanBase splits an event name at its period.
		noFinding(t, "CREATE EVENT `shop.e3` ON SCHEDULE EVERY 1 DAY DO SELECT 1;\nCREATE TABLE t (a int);", shop)
		noFinding(t, "CREATE EVENT e9 ON SCHEDULE EVERY 1 DAY STARTS '2090-01-01' DO SELECT 1;\nALTER EVENT e9 RENAME TO `q.e`;\nCREATE TABLE t (a int);", shop)
	})

	t.Run("FLASHBACK stops the walk and SET CATALOG marks session lost", func(t *testing.T) {
		noFinding(t, "DROP TABLE t;\nFLASHBACK TABLE t TO BEFORE DROP;\nALTER TABLE t ADD COLUMN c int;", shop)
		noFinding(t, "SET CATALOG ext_cat;\nALTER TABLE nosuch ADD COLUMN c int;", shop)
	})
}

// oceanBaseForms are the statement forms OceanBase's deltas add to
// walkForms, on oceanBaseSchema.
var oceanBaseForms = []walktest.Form{
	{SQL: "ALTER TABLE v COMMENT 'x';", Last: true},
	{SQL: "ALTER TABLE ext ADD COLUMN b int;", Last: true},
	{SQL: "ALTER TABLE mv COMMENT 'x';", Last: true},
	{SQL: "DROP TABLE ext;"},
	{SQL: "RENAME TABLE mv TO mv2;"},
	{SQL: "CREATE INDEX k ON mv (a);"},
	{SQL: "DROP VIEW IF EXISTS t;"},
	{SQL: "DROP FUNCTION f;"},
	{SQL: "ALTER TABLE t ENGINE = MyISAM;"},
}

func TestWalkThroughOceanBaseLowersEveryForm(t *testing.T) {
	walktest.Coverage(t, append(append([]walktest.Form{}, walkForms...), oceanBaseForms...), formLowering(oceanBaseSchema()))
}
