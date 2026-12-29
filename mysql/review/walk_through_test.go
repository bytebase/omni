package review

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/catalog"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
	"github.com/bytebase/omni/review/walk/walktest"
)

// walkSchema is the synced shop database the unit tests walk on.
func walkSchema() *metadata.DatabaseSchemaMetadata {
	return schemaOf(`
CREATE TABLE r (id int PRIMARY KEY);
CREATE TABLE t (id int PRIMARY KEY, a int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (id) REFERENCES r (id));
CREATE TABLE nokey (a int);
CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1;
CREATE VIEW v AS SELECT id FROM r;
CREATE PROCEDURE p() SELECT 1;
CREATE FUNCTION f() RETURNS int DETERMINISTIC RETURN 1;
CREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SELECT 1;`)
}

// schemaOf is the schema of a shop database that ddl makes.
func schemaOf(ddl string) *metadata.DatabaseSchemaMetadata {
	c, err := catalog.LoadSQL("CREATE DATABASE shop;\nUSE shop;\n" + ddl)
	if err != nil {
		panic(err)
	}
	return c.DatabaseMetadata("shop")
}

func walkFindings(t *testing.T, sql string, targets ...review.Target) []review.Finding {
	t.Helper()
	return reviewFindings(t, Review, sql, targets...)
}

func reviewFindings(t *testing.T, rev reviewFunc, sql string, targets ...review.Target) []review.Finding {
	t.Helper()
	result, err := rev(context.Background(), sql, review.Options{Rules: []review.Rule{review.WalkThrough}}, targets)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range result.Findings {
		if err := review.CheckCodes(f); err != nil {
			t.Error(err)
		}
	}
	return result.Findings
}

// oneFinding asserts the change's one WALK_THROUGH finding.
func oneFinding(t *testing.T, sql string, statement int, message string, target review.Target) {
	t.Helper()
	oneFindingOf(t, Review, sql, statement, message, target)
}

func noFinding(t *testing.T, sql string, target review.Target) {
	t.Helper()
	noFindingOf(t, Review, sql, target)
}

func oneFindingOf(t *testing.T, rev reviewFunc, sql string, statement int, message string, target review.Target) {
	t.Helper()
	got := reviewFindings(t, rev, sql, target)
	if len(got) != 1 || got[0].Statement != statement || got[0].Message != message {
		t.Errorf("%s\nfindings = %+v, want statement %d: %q", sql, got, statement, message)
	}
}

func noFindingOf(t *testing.T, rev reviewFunc, sql string, target review.Target) {
	t.Helper()
	if got := reviewFindings(t, rev, sql, target); len(got) != 0 {
		t.Errorf("%s\nfindings = %+v, want none", sql, got)
	}
}

func TestWalkThroughMySQL(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	oneFinding(t, "CREATE TABLE x (a int);\nCREATE TABLE t (a int);", 1, "Table `t` already exists.", shop)
	oneFinding(t, "ALTER TABLE nosuch ADD COLUMN b int;", 0, "Table `nosuch` doesn't exist.", shop)
	oneFinding(t, "ALTER TABLE v ADD COLUMN b int;", 0, "`v` is a view, not a table.", shop)
	oneFinding(t, "ALTER TABLE t ADD COLUMN A int;", 0, "Column `A` already exists in `t`.", shop)
	oneFinding(t, "ALTER TABLE t DROP COLUMN zz;", 0, "Column `zz` doesn't exist in `t`.", shop)
	oneFinding(t, "ALTER TABLE t ADD INDEX I (a);", 0, "Index `I` already exists in `t`.", shop)
	oneFinding(t, "ALTER TABLE t ADD PRIMARY KEY (a);", 0, "`t` already has a primary key.", shop)
	oneFinding(t, "ALTER TABLE nokey ADD CONSTRAINT FK1 FOREIGN KEY (a) REFERENCES r (id);", 0, "Foreign key `FK1` already exists.", shop)
	oneFinding(t, "DROP TABLE t, nosuch;", 0, "Table `nosuch` doesn't exist.", shop)
	oneFinding(t, "DROP VIEW t;", 0, "`t` is a table, not a view.", shop)
	oneFinding(t, "CREATE TRIGGER tr BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;", 0, "Trigger `tr` already exists.", shop)
	oneFinding(t, "DROP PROCEDURE nosuch;", 0, "Procedure `nosuch` doesn't exist.", shop)
	oneFinding(t, "CREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SELECT 1;", 0, "Event `e` already exists.", shop)
	// ALTER TABLE judges drops against the table as it was.
	noFinding(t, "ALTER TABLE t ADD COLUMN a int, DROP COLUMN a;\nALTER TABLE t DROP COLUMN a;", shop)
	oneFinding(t, "ALTER TABLE t ADD COLUMN b int, ADD COLUMN b int;", 0, "MySQL refuses this statement: Duplicate column name 'b' (error 1060).", shop)
	// RENAME TABLE runs its pairs in order.
	noFinding(t, "RENAME TABLE t TO tmp, r TO t, tmp TO r;\nALTER TABLE r ADD COLUMN zz int;\nALTER TABLE t ADD COLUMN zz int;", shop)
	oneFinding(t, "RENAME TABLE t TO u;\nCREATE TABLE u (a int);", 1, "Table `u` already exists.", shop)
}

func TestWalkThroughMySQLCase(t *testing.T) {
	sensitive := review.Target{Schema: walkSchema()}
	folded := review.Target{Schema: walkSchema(), LowerCaseTableNames: 1}
	noFinding(t, "CREATE TABLE T (a int);", sensitive)
	oneFinding(t, "CREATE TABLE T (a int);", 0, "Table `T` already exists.", folded)
	// A trigger's name ignores case whatever the setting.
	oneFinding(t, "CREATE TRIGGER TR BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;", 0, "Trigger `TR` already exists.", sensitive)
	oneFinding(t, "DROP TRIGGER TR;\nDROP TRIGGER tr;", 1, "Trigger `tr` doesn't exist.", sensitive)
}

// TestWalkThroughMySQLNamesOutsideASCII pins that the walk follows no name
// outside ASCII, which MySQL compares by rules of its own per space: a
// statement that names one ends the walk, and a synced space that lists
// one has no name known to be absent, since the Kelvin sign is k as a
// column and é is e as a routine or a trigger.
func TestWalkThroughMySQLNamesOutsideASCII(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	noFinding(t, "ALTER TABLE t DROP COLUMN `é`;", shop)
	noFinding(t, "CREATE TABLE x (id INT, café INT);\nALTER TABLE x DROP COLUMN CAFé;", shop)
	noFinding(t, "CREATE TABLE x (k INT);\nALTER TABLE x DROP COLUMN `\u212a`;\nALTER TABLE x DROP COLUMN zz;", shop)
	noFinding(t, "CREATE DATABASE q;\nCREATE PROCEDURE q.`pé`() SELECT 1;\nDROP PROCEDURE q.pe;", shop)
	// A string is no name.
	oneFinding(t, "CREATE TABLE x (a int) COMMENT '中文';\nCREATE TABLE x (a int);", 1, "Table `x` already exists.", shop)
	oneFinding(t, "INSERT INTO nokey VALUES ('é');\nDROP TEMPORARY TABLE nosuch;", 1, "Temporary table `nosuch` doesn't exist.", shop)
	mixed := walkSchema()
	schema := mixed.Schemas[0]
	nokey, t2 := schema.Tables[0], schema.Tables[2]
	nokey.Columns = append(nokey.Columns, &metadata.ColumnMetadata{Name: "\u212a"})
	t2.Triggers = append(t2.Triggers, &metadata.TriggerMetadata{Name: "tré"})
	schema.Tables = append(schema.Tables, &metadata.TableMetadata{Name: "t\u212a"})
	schema.Procedures = append(schema.Procedures, &metadata.ProcedureMetadata{Name: "pé"})
	target := review.Target{Schema: mixed}
	noFinding(t, "ALTER TABLE nokey DROP COLUMN k;\nALTER TABLE nokey DROP COLUMN zz;\nDROP PROCEDURE pe;\nDROP PROCEDURE nosuch;\nDROP TRIGGER tre;\nDROP TRIGGER nosuch;", target)
	noFinding(t, "DROP TABLE tk;\nDROP TABLE nosuch;", review.Target{Schema: mixed, LowerCaseTableNames: 1})
	// A space that lists none still knows its absent names.
	oneFinding(t, "ALTER TABLE t DROP COLUMN zz;", 0, "Column `zz` doesn't exist in `t`.", target)
	oneFinding(t, "DROP EVENT nosuch;", 0, "Event `nosuch` doesn't exist.", target)
}

func TestWalkThroughMySQLSession(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	// Another database is unknown, until the change makes it.
	noFinding(t, "USE other;\nCREATE TABLE t (a int);", shop)
	oneFinding(t, "CREATE DATABASE q;\nCREATE TABLE q.x (a int);\nCREATE TABLE q.x (a int);", 2, "Table `q.x` already exists.", shop)
	oneFinding(t, "DROP DATABASE shop;\nCREATE TABLE x (a int);", 1, "No database is selected for `x`.", shop)
	// A temporary table shadows the base table.
	noFinding(t, "CREATE TEMPORARY TABLE nosuch (a int);\nALTER TABLE t ADD COLUMN zz int;\nINSERT INTO nosuch VALUES (1);", shop)
	oneFinding(t, "DROP TEMPORARY TABLE t;", 0, "Temporary table `t` doesn't exist.", shop)
	// A trigger may create a temporary table of any name.
	noFinding(t, "INSERT INTO t VALUES (1, 1);\nINSERT INTO nosuch VALUES (1);", shop)
	oneFinding(t, "INSERT INTO nokey VALUES (1);\nINSERT INTO nosuch VALUES (1);", 1, "`nosuch` doesn't exist.", shop)
	// A WITH clause names tables for its own query, and for the branches after
	// its own in a set operation.
	noFinding(t, "CREATE VIEW w AS WITH x AS (SELECT 1 AS a), y AS (SELECT a FROM x) SELECT a FROM y UNION ALL SELECT a FROM t WHERE a IN (SELECT a FROM x);", shop)
	noFinding(t, "CREATE VIEW w AS (WITH x AS (SELECT 1 AS a) SELECT a FROM x) UNION ALL SELECT a FROM x;", shop)
	oneFinding(t, "CREATE VIEW w AS SELECT d.a FROM (WITH x AS (SELECT 1 AS a) SELECT a FROM x) d, x;", 0, "Table `x` doesn't exist.", shop)
	// A foreign key's target is checked only while the checks are on.
	noFinding(t, "CREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", shop)
	oneFinding(t, "SET foreign_key_checks = 1;\nCREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", 1, "Referenced table `nosuch` doesn't exist.", shop)
	on := review.Target{Schema: walkSchema(), ForeignKeyChecks: review.SwitchOn}
	oneFinding(t, "CREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", 0, "Referenced table `nosuch` doesn't exist.", on)
	noFinding(t, "SET FOREIGN_KEY_CHECKS = 0;\nCREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", on)
	// Each assignment has a scope of its own: an unprefixed one the
	// statement's, past a prefixed one, and an @@session or bare @@ one the
	// session's. A global one leaves the session's checks as they are.
	const fk = "CREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nosuch (id));"
	const missing = "Referenced table `nosuch` doesn't exist."
	oneFinding(t, "SET GLOBAL foreign_key_checks = 0;\n"+fk, 1, missing, on)
	oneFinding(t, "SET @@global.foreign_key_checks = 0;\n"+fk, 1, missing, on)
	oneFinding(t, "SET PERSIST foreign_key_checks = 0;\n"+fk, 1, missing, on)
	oneFinding(t, "SET PERSIST_ONLY foreign_key_checks = 0;\n"+fk, 1, missing, on)
	noFinding(t, "SET GLOBAL foreign_key_checks = 1;\n"+fk, shop)
	oneFinding(t, "SET GLOBAL sql_mode = DEFAULT, foreign_key_checks = 0;\n"+fk, 1, missing, on)
	oneFinding(t, "SET GLOBAL sql_mode = DEFAULT, @@session.foreign_key_checks = 1, foreign_key_checks = 0;\n"+fk, 1, missing, shop)
	noFinding(t, "SET GLOBAL sql_mode = DEFAULT, @@session.foreign_key_checks = 0;\n"+fk, on)
	noFinding(t, "SET GLOBAL sql_mode = DEFAULT, @@foreign_key_checks = 0;\n"+fk, on)
	noFinding(t, "SET PERSIST sql_mode = DEFAULT, @@local.foreign_key_checks = 0;\n"+fk, on)
	noFinding(t, "SET @@global.foreign_key_checks = 1, foreign_key_checks = 0;\n"+fk, on)
	noFinding(t, "SET SESSION foreign_key_checks = 0;\n"+fk, on)
	noFinding(t, "SET LOCAL foreign_key_checks = 0;\n"+fk, on)
	// A later assignment writes its own scope, and the most recent scope reaches one that
	// writes none.
	oneFinding(t, "SET @a = 1, GLOBAL foreign_key_checks = 0;\n"+fk, 1, missing, on)
	oneFinding(t, "SET @a = 1, PERSIST foreign_key_checks = 0;\n"+fk, 1, missing, on)
	noFinding(t, "SET GLOBAL sql_mode = DEFAULT, SESSION foreign_key_checks = 0;\n"+fk, on)
	oneFinding(t, "SET SESSION sql_mode = DEFAULT, GLOBAL sql_mode = DEFAULT, foreign_key_checks = 0;\n"+fk, 1, missing, on)
	noFinding(t, "SET GLOBAL sql_mode = DEFAULT, SESSION sql_mode = DEFAULT, foreign_key_checks = 0;\n"+fk, on)
	// With another spec of the plan, only the change's own facts count.
	other := review.Target{Schema: walkSchema(), OtherSpecs: true}
	noFinding(t, "CREATE TABLE t (a int);", other)
	oneFinding(t, "CREATE TABLE x (a int);\nCREATE TABLE x (a int);", 1, "Table `x` already exists.", other)
}

// TestWalkThroughMySQLForeignKeyNames pins the names a foreign key takes:
// the CONSTRAINT symbol, or without one a generated name, never the name
// after FOREIGN KEY, which names only its index (verified on 8.0.46). A
// long name there fails only without a symbol.
func TestWalkThroughMySQLForeignKeyNames(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	long := strings.Repeat("f", 65)
	noFinding(t, "CREATE TABLE x (a int, CONSTRAINT cx FOREIGN KEY fx (a) REFERENCES r (id));\nALTER TABLE x DROP FOREIGN KEY cx;\nALTER TABLE x DROP INDEX cx;", shop)
	oneFinding(t, "CREATE TABLE x (a int, CONSTRAINT cx FOREIGN KEY fx (a) REFERENCES r (id));\nALTER TABLE x DROP FOREIGN KEY fx;", 1, "Foreign key `fx` doesn't exist in `x`.", shop)
	noFinding(t, "CREATE TABLE y (a int, FOREIGN KEY fy (a) REFERENCES r (id));\nALTER TABLE y DROP FOREIGN KEY y_ibfk_1;", shop)
	noFinding(t, "CREATE TABLE y (a int, FOREIGN KEY fy (a) REFERENCES r (id));\nCREATE TABLE z (a int, CONSTRAINT fy FOREIGN KEY (a) REFERENCES r (id));", shop)
	noFinding(t, "ALTER TABLE nokey ADD CONSTRAINT nk FOREIGN KEY fk1 (a) REFERENCES r (id);", shop)
	noFinding(t, "ALTER TABLE nokey ADD CONSTRAINT nk FOREIGN KEY f (a) REFERENCES r (id), ADD CONSTRAINT nk2 FOREIGN KEY f (a) REFERENCES r (id);", shop)
	oneFinding(t, "ALTER TABLE nokey ADD CONSTRAINT fk1 FOREIGN KEY nk (a) REFERENCES r (id);", 0, "Foreign key `fk1` already exists.", shop)
	noFinding(t, "CREATE TABLE w (a int, CONSTRAINT cw FOREIGN KEY "+long+" (a) REFERENCES r (id));", shop)
	noFinding(t, "ALTER TABLE nokey ADD CONSTRAINT cw FOREIGN KEY "+long+" (a) REFERENCES r (id);", shop)
	oneFinding(t, "CREATE TABLE w (a int, FOREIGN KEY "+long+" (a) REFERENCES r (id));", 0, "The name `"+long+"` is longer than MySQL's 64-character limit.", shop)
	oneFinding(t, "ALTER TABLE nokey ADD FOREIGN KEY "+long+" (a) REFERENCES r (id);", 0, "The name `"+long+"` is longer than MySQL's 64-character limit.", shop)
}

// TestWalkThroughMySQLNoDatabase pins what fails once the change drops
// the current database: an unqualified name (1046), but for DROP FUNCTION,
// which then looks for a loadable function alone (verified on 8.0.46).
func TestWalkThroughMySQLNoDatabase(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	noFinding(t, "DROP DATABASE shop;\nDROP FUNCTION IF EXISTS nosuch;\nDROP FUNCTION nosuch;\nDROP FUNCTION IF EXISTS shop.f;", shop)
	for stmt, name := range map[string]string{"DROP PROCEDURE IF EXISTS p;": "p", "DROP TRIGGER IF EXISTS tr;": "tr", "DROP VIEW IF EXISTS v;": "v", "DROP EVENT IF EXISTS e;": "e", "DROP TABLE IF EXISTS nokey;": "nokey", "CREATE FUNCTION f2() RETURNS int DETERMINISTIC RETURN 1;": "f2", "ALTER FUNCTION f COMMENT 'x';": "f"} {
		oneFinding(t, "DROP DATABASE shop;\n"+stmt, 1, "No database is selected for `"+name+"`.", shop)
	}
}

// TestWalkThroughMySQLParentBesideRename pins that an ALTER TABLE that
// also renames its table checks no foreign key's parent: MySQL resolves
// it in the database the table moves to (verified on 8.0.46).
func TestWalkThroughMySQLParentBesideRename(t *testing.T) {
	on := review.Target{Schema: walkSchema(), ForeignKeyChecks: review.SwitchOn}
	noFinding(t, "CREATE DATABASE q;\nCREATE TABLE q.p2 (id int PRIMARY KEY);\nALTER TABLE nokey RENAME TO q.nokey, ADD FOREIGN KEY (a) REFERENCES p2 (id);", on)
	noFinding(t, "ALTER TABLE nokey RENAME TO nk, ADD FOREIGN KEY (a) REFERENCES nosuch (id);", on)
	oneFinding(t, "ALTER TABLE nokey ADD FOREIGN KEY (a) REFERENCES nosuch (id);", 0, "Referenced table `nosuch` doesn't exist.", on)
}

// TestWalkThroughMySQLStoredFunctions pins the calls that may run a stored
// function, which may create a temporary table (verified on 8.0.46): one a
// view's query makes, and an unqualified one after a USE of a database the
// change did not make.
func TestWalkThroughMySQLStoredFunctions(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	const drop = "DROP TEMPORARY TABLE made;"
	noFinding(t, "SELECT * FROM v;\n"+drop, shop)
	noFinding(t, "INSERT INTO nokey SELECT a FROM q.qv;\n"+drop, shop)
	noFinding(t, "SELECT 1 FROM nokey WHERE a IN (SELECT a FROM v);\n"+drop, shop)
	noFinding(t, "USE q;\nSELECT mk();\nUSE shop;\n"+drop, shop)
	noFinding(t, "SELECT f();\n"+drop, shop)
	noFinding(t, "SELECT q.mk();\n"+drop, shop)
	// A call found stays found past a base table read after it.
	noFinding(t, "SELECT f() FROM r;\n"+drop, shop)
	noFinding(t, "SELECT q.mk() FROM nokey WHERE a IN (SELECT id FROM r);\n"+drop, shop)
	// A base table runs no function, nor does a call to one the current
	// database certainly lacks.
	oneFinding(t, "SELECT * FROM nokey;\n"+drop, 1, "Temporary table `made` doesn't exist.", shop)
	oneFinding(t, "SELECT mk();\n"+drop, 1, "Temporary table `made` doesn't exist.", shop)
	oneFinding(t, "CREATE DATABASE q;\nUSE q;\nSELECT mk();\nUSE shop;\n"+drop, 4, "Temporary table `made` doesn't exist.", shop)
}

// TestWalkThroughMySQLTargetGroups pins OtherSpecs and ForeignKeyChecks in
// the target grouping: two targets of one schema that differ in either are
// walked apart.
func TestWalkThroughMySQLTargetGroups(t *testing.T) {
	schema := walkSchema()
	got := walkFindings(t, "CREATE TABLE t (a int);", review.Target{Schema: schema}, review.Target{Schema: schema, OtherSpecs: true})
	if len(got) != 1 || len(got[0].Targets) != 1 || got[0].Targets[0] != 0 {
		t.Errorf("OtherSpecs: findings = %+v, want one on target 0", got)
	}
	got = walkFindings(t, "CREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nosuch (id));", review.Target{Schema: schema}, review.Target{Schema: schema, ForeignKeyChecks: review.SwitchOn})
	if len(got) != 1 || len(got[0].Targets) != 1 || got[0].Targets[0] != 1 {
		t.Errorf("ForeignKeyChecks: findings = %+v, want one on target 1", got)
	}
}

// TestWalkThroughMySQLPartitionMaintenance pins that ALTER TABLE with only
// ANALYZE, CHECK, OPTIMIZE, or REPAIR PARTITION reports a status row instead
// of a SQL error on a missing table or view (measured on mysql:8.0.46), so
// WALK_THROUGH must stay silent on them.
func TestWalkThroughMySQLPartitionMaintenance(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	for _, stmt := range []string{
		"ALTER TABLE nosuch OPTIMIZE PARTITION ALL;",
		"ALTER TABLE nosuch ANALYZE PARTITION ALL;",
		"ALTER TABLE nosuch CHECK PARTITION ALL;",
		"ALTER TABLE nosuch REPAIR PARTITION ALL;",
		"ALTER TABLE v CHECK PARTITION ALL;",
	} {
		noFinding(t, stmt, shop)
	}
	oneFinding(t, "ALTER TABLE nosuch REBUILD PARTITION ALL;", 0, "Table `nosuch` doesn't exist.", shop)
}

// walkForms are the statement forms of the MySQL spec's §5 table, each on
// walkSchema. A form the table lists must lower.
var walkForms = []walktest.Form{
	{SQL: "CREATE DATABASE q;"},
	{SQL: "CREATE DATABASE IF NOT EXISTS shop;"},
	{SQL: "DROP DATABASE IF EXISTS q;"},
	{SQL: "ALTER DATABASE shop CHARACTER SET utf8mb4;"},
	{SQL: "USE shop;"},
	{SQL: "CREATE TABLE x (a int PRIMARY KEY, b int UNIQUE, KEY k (b), CONSTRAINT fx FOREIGN KEY (a) REFERENCES r (id), CHECK (a > 0));"},
	{SQL: "CREATE TABLE IF NOT EXISTS t (a int);"},
	{SQL: "CREATE TEMPORARY TABLE tmp (a int);"},
	{SQL: "CREATE TABLE x LIKE t;"},
	{SQL: "CREATE TABLE x AS SELECT 1 AS a;"},
	{SQL: "ALTER TABLE t ADD COLUMN b int AFTER a, ADD COLUMN (c int, d int);"},
	{SQL: "ALTER TABLE t DROP COLUMN a;"},
	{SQL: "ALTER TABLE t MODIFY COLUMN a bigint;"},
	{SQL: "ALTER TABLE t CHANGE a b int;"},
	{SQL: "ALTER TABLE t RENAME COLUMN a TO b;"},
	{SQL: "ALTER TABLE t ALTER COLUMN a SET DEFAULT 1;"},
	{SQL: "ALTER TABLE t ADD INDEX k (a), ADD UNIQUE (a), ADD FULLTEXT INDEX ft (a);"},
	{SQL: "ALTER TABLE nokey ADD PRIMARY KEY (a);"},
	{SQL: "ALTER TABLE nokey ADD CONSTRAINT fk2 FOREIGN KEY (a) REFERENCES r (id);"},
	{SQL: "ALTER TABLE t ADD CONSTRAINT c CHECK (a > 0);"},
	{SQL: "ALTER TABLE t DROP INDEX i, DROP KEY i2;"},
	{SQL: "ALTER TABLE t DROP PRIMARY KEY;"},
	{SQL: "ALTER TABLE t DROP FOREIGN KEY fk1;"},
	{SQL: "ALTER TABLE t DROP CHECK c;"},
	{SQL: "ALTER TABLE t DROP CONSTRAINT c;"},
	{SQL: "ALTER TABLE t RENAME INDEX i TO j;"},
	{SQL: "ALTER TABLE t ALTER INDEX i INVISIBLE;"},
	{SQL: "ALTER TABLE t RENAME TO t2;"},
	{SQL: "ALTER TABLE t ENGINE = InnoDB, COMMENT 'x', ALGORITHM = INPLACE, LOCK = NONE;"},
	{SQL: "ALTER TABLE t CONVERT TO CHARACTER SET utf8mb4;"},
	{SQL: "ALTER TABLE t FORCE;"},
	{SQL: "RENAME TABLE t TO t2, r TO r2;"},
	{SQL: "DROP TABLE IF EXISTS t, nosuch;"},
	{SQL: "DROP TEMPORARY TABLE IF EXISTS tmp;"},
	{SQL: "TRUNCATE TABLE t;"},
	{SQL: "CREATE UNIQUE INDEX k ON t (a);"},
	{SQL: "DROP INDEX i ON t;"},
	{SQL: "CREATE VIEW w AS SELECT 1 AS a;"},
	{SQL: "CREATE OR REPLACE VIEW v AS SELECT 1 AS a;"},
	{SQL: "ALTER VIEW v AS SELECT 2 AS a;"},
	{SQL: "DROP VIEW IF EXISTS v, w;"},
	{SQL: "CREATE TRIGGER tr2 BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;"},
	{SQL: "DROP TRIGGER IF EXISTS tr;"},
	{SQL: "CREATE PROCEDURE p2() SELECT 1;"},
	{SQL: "CREATE FUNCTION f2() RETURNS int DETERMINISTIC RETURN 1;"},
	{SQL: "ALTER PROCEDURE p COMMENT 'x';"},
	{SQL: "DROP FUNCTION IF EXISTS f;"},
	{SQL: "CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY DO SELECT 1;"},
	{SQL: "ALTER EVENT e RENAME TO e2;"},
	{SQL: "DROP EVENT IF EXISTS e;"},
	{SQL: "INSERT INTO nokey VALUES (1);"},
	{SQL: "REPLACE INTO nokey VALUES (1);"},
	{SQL: "UPDATE nokey SET a = 1;"},
	{SQL: "DELETE FROM nokey;"},
	{SQL: "SELECT 1;"},
	{SQL: "SET foreign_key_checks = 0;\nSET @@session.foreign_key_checks = ON;\nSET NAMES utf8mb4;"},
	{SQL: "BEGIN;\nSAVEPOINT a;\nRELEASE SAVEPOINT a;\nCOMMIT;"},
	{SQL: "SHOW TABLES;\nANALYZE TABLE t;\nOPTIMIZE TABLE t;\nCHECK TABLE t;"},
	{SQL: "GRANT SELECT ON shop.t TO 'u'@'%';"},
}

func TestWalkThroughMySQLLowersEveryForm(t *testing.T) {
	walktest.Coverage(t, walkForms, formLowering(walkSchema()))
}

func TestWalkThroughMySQLFKGeneratedIndex(t *testing.T) {
	schema := schemaOf(`
CREATE TABLE parent (id int PRIMARY KEY);
CREATE TABLE child (id int PRIMARY KEY, pid int, other int, KEY fk_pid (pid), KEY idx_other (other), UNIQUE KEY uq_pid (pid),
  CONSTRAINT fk_pid FOREIGN KEY (pid) REFERENCES parent (id));`)
	target := review.Target{Schema: schema, ForeignKeyChecks: review.SwitchOn}

	// Synced index fk_pid matches the FK's columns and could be HA_GENERATED_KEY,
	// so CREATE/ADD INDEX reusing its name must not false-positive.
	noFinding(t, "CREATE INDEX fk_pid ON child (pid);", target)
	noFinding(t, "CREATE UNIQUE INDEX fk_pid ON child (pid);", target)
	noFinding(t, "ALTER TABLE child ADD KEY fk_pid (pid);", target)

	// Once created explicitly, a second CREATE INDEX of the same name fails (1061).
	oneFinding(t, "CREATE INDEX fk_pid ON child (pid);\nCREATE INDEX fk_pid ON child (pid);", 1, "Index `fk_pid` already exists in `child`.", target)

	// Non-matching or UNIQUE indexes cannot be HA_GENERATED_KEY and still report 1061.
	oneFinding(t, "CREATE INDEX idx_other ON child (other);", 0, "Index `idx_other` already exists in `child`.", target)
	oneFinding(t, "CREATE INDEX uq_pid ON child (pid);", 0, "Index `uq_pid` already exists in `child`.", target)

	// Adding another index may drop the generated fk_pid, so a later DROP INDEX fk_pid
	// must stay silent; without an intervening ADD, dropping twice still catches the second.
	noFinding(t, "ALTER TABLE child ADD KEY idx_new (pid);\nDROP INDEX fk_pid ON child;", target)
	oneFinding(t, "DROP INDEX fk_pid ON child;\nDROP INDEX fk_pid ON child;", 1, "Index `fk_pid` doesn't exist in `child`.", target)

	// RENAME TABLE carries the FK-generated index candidate to the new table name.
	noFinding(t, "RENAME TABLE child TO child2;\nCREATE INDEX fk_pid ON child2 (pid);", target)

	// Explicitly adding fk_pid in a multi-command ALTER preserves its Present fact
	// regardless of whether an unrelated ADD INDEX comes before or after it.
	oneFinding(t, "ALTER TABLE child ADD INDEX fk_pid (pid), ADD INDEX idx_new (other);\nCREATE INDEX fk_pid ON child (pid);", 1, "Index `fk_pid` already exists in `child`.", target)
	oneFinding(t, "ALTER TABLE child ADD INDEX idx_new (other), ADD INDEX fk_pid (pid);\nCREATE INDEX fk_pid ON child (pid);", 1, "Index `fk_pid` already exists in `child`.", target)

	// Dropping or renaming fk_pid alongside another ADD INDEX in the same ALTER
	// preserves its Absent fact for subsequent statements.
	oneFinding(t, "ALTER TABLE child DROP INDEX fk_pid, ADD INDEX idx_new (other);\nDROP INDEX fk_pid ON child;", 1, "Index `fk_pid` doesn't exist in `child`.", target)
	oneFinding(t, "ALTER TABLE child RENAME INDEX fk_pid TO fk_pid_explicit, ADD INDEX idx_new (other);\nDROP INDEX fk_pid ON child;", 1, "Index `fk_pid` doesn't exist in `child`.", target)

	// Dropping the foreign key leaves the index as replaceable as it was.
	noFinding(t, "ALTER TABLE child DROP FOREIGN KEY fk_pid;\nCREATE INDEX fk_pid ON child (pid);", target)
	noFinding(t, "ALTER TABLE child DROP FOREIGN KEY fk_pid, ADD KEY fk_pid (pid);", target)
}

// formLowering walks a form on the schema, as walktest.Coverage asks.
func formLowering(schema *metadata.DatabaseSchemaMetadata) func(t *testing.T, sql string) (n, lowered int, last bool) {
	return func(t *testing.T, sql string) (n, lowered int, last bool) {
		t.Helper()
		ranges := statementRanges(sql)
		stmts, syntax := parse(sql, ranges)
		if syntax != nil {
			t.Fatalf("syntax: %s\n%s", syntax.Message, sql)
		}
		w := newWalker(sql, stmts, review.Target{Schema: schema})
		l := walk.NewLedger(w.snap)
		for i := range stmts {
			s := w.lower(i, l)
			if s == nil {
				return len(stmts), i, false
			}
			if s.Last {
				return len(stmts), i + 1, true
			}
			if s.Apply != nil {
				s.Apply(l)
			}
		}
		return len(stmts), len(stmts), false
	}
}

// TestWalkThroughMySQLCatalog holds the catalog's part of WALK_THROUGH: what
// it reports, and where it must not judge.
func TestWalkThroughMySQLCatalog(t *testing.T) {
	const (
		twice  = "MySQL refuses this statement: Duplicate column name 'b' (error 1060)."
		longer = "MySQL refuses this statement: BLOB/TEXT column 's' used in key specification without a key length (error 1170)."
		check  = "MySQL refuses this statement: An expression of non-boolean type specified to a check constraint 'x_chk_1'. (error 3812)."
	)
	shop := review.Target{Schema: walkSchema()}
	oneFinding(t, "CREATE TABLE x (b int, b int);", 0, twice, shop)
	// The first statement that fails is the finding, whichever part judges it.
	oneFinding(t, "CREATE TABLE x (b int, b int);\nDROP TABLE nosuch;", 0, twice, shop)
	oneFinding(t, "DROP TABLE nosuch;\nCREATE TABLE x (b int, b int);", 0, "Table `nosuch` doesn't exist.", shop)
	// It follows what the change made.
	oneFinding(t, "ALTER TABLE t ADD COLUMN s text;\nALTER TABLE t ADD INDEX s (s);", 1, longer, shop)
	// It follows a table a query makes.
	oneFinding(t, "CREATE TABLE x AS SELECT 1 AS b;\nALTER TABLE x ADD COLUMN c int;\nCREATE TABLE y (b int, b int);", 2, twice, shop)
	// A table it doesn't follow ends its part: the catalog makes no column of
	// a query column whose type it does not know.
	noFinding(t, "CREATE TABLE x AS SELECT ST_GeomFromText('POINT(1 1)') AS g;\nALTER TABLE x ADD COLUMN c int;\nCREATE TABLE y (b int, b int);", shop)
	// Nor does it follow what a procedure or a prepared statement does.
	noFinding(t, "CALL p();\nALTER TABLE t ADD COLUMN c int, ADD INDEX j (nosuch);", shop)
	noFinding(t, "CREATE TABLE x (b int);\nCALL p();\nALTER TABLE x ADD INDEX j (b), ADD COLUMN b int;", shop)
	// Nor a temporary table a stored function or a trigger may make.
	noFinding(t, "SELECT f();\nALTER TABLE nokey ADD COLUMN s text, ADD INDEX j (s);", shop)
	noFinding(t, "INSERT INTO t VALUES (1, 1);\nALTER TABLE nokey ADD COLUMN s text, ADD INDEX j (s);", shop)
	oneFinding(t, "SELECT a FROM nokey;\nALTER TABLE nokey ADD COLUMN s text, ADD INDEX j (s);", 1, longer, shop)
	noFinding(t, "ALTER TABLE nokey ADD s SERIAL;\nALTER TABLE nokey ALTER INDEX s INVISIBLE;", shop)
	// An object of another database is not missing.
	noFinding(t, "ALTER TABLE q.x ADD COLUMN b int;\nDROP FUNCTION elsewhere;", shop)
	// The server may hide an invisible primary key.
	noFinding(t, "ALTER TABLE nokey DROP PRIMARY KEY;", shop)

	oneFinding(t, "CREATE TABLE x (b int, CHECK (b));", 0, check, shop)

	// Another spec may have changed any table first.
	other := review.Target{Schema: walkSchema(), OtherSpecs: true}
	noFinding(t, "ALTER TABLE t ADD INDEX j (nosuch);", other)
	oneFinding(t, "CREATE TABLE x (b int, b int);", 0, twice, other)
	noFinding(t, "CREATE TABLE IF NOT EXISTS x (a int);\nALTER TABLE x ADD INDEX j (b);", other)

	// MySQL may take a name outside ASCII for the one written.
	accented := review.Target{Schema: schemaOf("CREATE TABLE r (id int PRIMARY KEY); CREATE TABLE t (id int, a int, KEY i (id), CONSTRAINT `fé` FOREIGN KEY (id) REFERENCES r (id)); CREATE TABLE u (`\u212a` int);")}
	noFinding(t, "ALTER TABLE t DROP FOREIGN KEY fe;", accented)
	noFinding(t, "ALTER TABLE u ADD INDEX j (k);", accented)
	oneFinding(t, "ALTER TABLE t ADD COLUMN s text, ADD INDEX j (s);", 0, longer, accented)

	// Targets of one schema on two releases are judged apart.
	shared := schemaOf("CREATE TABLE p (id int PRIMARY KEY, a int, KEY i (a));")
	fk := "CREATE TABLE c (a int, FOREIGN KEY (a) REFERENCES p (a));"
	for _, versions := range [][2]string{{"8.0.46", "8.4.13"}, {"8.4.13", "8.0.46"}} {
		got := walkFindings(t, fk,
			review.Target{Schema: shared, ForeignKeyChecks: review.SwitchOn, EngineVersion: versions[0]},
			review.Target{Schema: shared, ForeignKeyChecks: review.SwitchOn, EngineVersion: versions[1]})
		if len(got) != 1 || len(got[0].Targets) != 1 || versions[got[0].Targets[0]] != "8.4.13" {
			t.Errorf("%v: findings = %+v, want one for 8.4.13", versions, got)
		}
	}

	// The catalog keeps apart two names that differ in case where the server
	// does, on lower_case_table_names 0.
	cased := walkSchema()
	tables := &cased.Schemas[0].Tables
	*tables = append(*tables, &metadata.TableMetadata{Name: "T", Columns: []*metadata.ColumnMetadata{{Name: "s", Type: "text"}}})
	oneFinding(t, "ALTER TABLE t ADD INDEX j (id, a), ADD COLUMN b text, ADD INDEX k (b);", 0,
		"MySQL refuses this statement: BLOB/TEXT column 'b' used in key specification without a key length (error 1170).", review.Target{Schema: cased})
	oneFinding(t, "ALTER TABLE T ADD INDEX k (s);", 0, longer, review.Target{Schema: cased})
	noFinding(t, "ALTER TABLE T ADD INDEX k (s(10));", review.Target{Schema: cased})

	// And two names of the change's own.
	for _, change := range []string{
		"CREATE TEMPORARY TABLE T (b int);\nALTER TABLE t ADD COLUMN b int;",
		"CREATE TABLE x (c int);\nCREATE TEMPORARY TABLE X (b int);\nALTER TABLE x ADD COLUMN b int;",
		"CREATE DATABASE IF NOT EXISTS Shop;\nCREATE TABLE IF NOT EXISTS Shop.t (z int);\nALTER TABLE Shop.t ADD COLUMN a int;",
	} {
		noFinding(t, change, shop)
	}
	oneFinding(t, "CREATE TEMPORARY TABLE T (b int);\nALTER TABLE t ADD COLUMN b int;", 1, twice, review.Target{Schema: walkSchema(), LowerCaseTableNames: 1})
	// A table may have its database's name in any case.
	oneFinding(t, "CREATE TABLE Shop (b int, b int);", 0, twice, shop)

	// Nor does it judge a statement on a table it could not load whole.
	partly := walkSchema()
	for _, table := range partly.Schemas[0].Tables {
		if table.Name == "t" {
			table.Columns[1].Type = "some type"
		}
	}
	noFinding(t, "ALTER TABLE t ADD COLUMN b text, ADD INDEX k (b);", review.Target{Schema: partly})
	// Or on one a foreign key ties to it.
	noFinding(t, "ALTER TABLE r MODIFY id int, ADD COLUMN b text, ADD INDEX k (b);", review.Target{Schema: partly})
	oneFinding(t, "CREATE TABLE x (b int, b int);", 0, twice, review.Target{Schema: partly})
}
