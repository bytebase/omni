package review

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/mariadb/catalog"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
	"github.com/bytebase/omni/review/walk/walktest"
)

// walkSchema is the synced shop database the unit tests walk on, as
// Bytebase's sync since #21665 lists it: a sequence s, and a
// system-versioned table vt, marked in its create options.
func walkSchema() *metadata.DatabaseSchemaMetadata {
	return schemaOf(`CREATE TABLE r (id int PRIMARY KEY);
CREATE TABLE t (id int PRIMARY KEY, a int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (id) REFERENCES r (id));
CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1;
CREATE TABLE nokey (a int);
CREATE TABLE vt (id int PRIMARY KEY, a int) WITH SYSTEM VERSIONING;
CREATE VIEW v AS SELECT 1 AS x;
CREATE SEQUENCE s;
CREATE PROCEDURE p() SELECT 1;
CREATE FUNCTION f() RETURNS int RETURN 1;
CREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SELECT 1;`)
}

// schemaOf returns the schema ddl makes, as the sync lists it.
func schemaOf(ddl string) *metadata.DatabaseSchemaMetadata {
	c, err := catalog.LoadSQL("CREATE DATABASE shop;\nUSE shop;\n" + ddl)
	if err != nil {
		panic(err)
	}
	return c.DatabaseMetadata("shop")
}

func walkFindings(t *testing.T, sql string, targets ...review.Target) []review.Finding {
	t.Helper()
	result, err := Review(context.Background(), sql, review.Options{Rules: []review.Rule{review.WalkThrough}}, targets)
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
	got := walkFindings(t, sql, target)
	if len(got) != 1 || got[0].Statement != statement || got[0].Message != message {
		t.Errorf("%s\nfindings = %+v, want statement %d: %q", sql, got, statement, message)
	}
}

func noFinding(t *testing.T, sql string, target review.Target) {
	t.Helper()
	if got := walkFindings(t, sql, target); len(got) != 0 {
		t.Errorf("%s\nfindings = %+v, want none", sql, got)
	}
}

func TestWalkThroughMariaDB(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	oneFinding(t, "CREATE TABLE x (a int);\nCREATE TABLE t (a int);", 1, "Table `t` already exists.", shop)
	oneFinding(t, "ALTER TABLE v ADD COLUMN b int;", 0, "`v` is a view, not a table.", shop)
	oneFinding(t, "ALTER TABLE t ADD COLUMN A int;", 0, "Column `A` already exists in `t`.", shop)
	oneFinding(t, "ALTER TABLE t DROP COLUMN zz;", 0, "Column `zz` doesn't exist in `t`.", shop)
	oneFinding(t, "ALTER TABLE t ADD INDEX I (a);", 0, "Index `I` already exists in `t`.", shop)
	oneFinding(t, "ALTER TABLE t ADD PRIMARY KEY (a);", 0, "`t` already has a primary key.", shop)
	oneFinding(t, "ALTER TABLE nokey ADD CONSTRAINT FK1 FOREIGN KEY (a) REFERENCES r (id);", 0, "Foreign key `FK1` already exists.", shop)
	oneFinding(t, "DROP VIEW t;", 0, "`t` is a table, not a view.", shop)
	oneFinding(t, "DROP TABLE v;", 0, "`v` is a view, not a table.", shop)
	oneFinding(t, "CREATE TRIGGER tr BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;", 0, "Trigger `tr` already exists.", shop)
	oneFinding(t, "DROP PROCEDURE nosuch;", 0, "Procedure `nosuch` doesn't exist.", shop)
	oneFinding(t, "CREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SELECT 1;", 0, "Event `e` already exists.", shop)
	// ALTER TABLE judges drops against the table as it was.
	noFinding(t, "ALTER TABLE t ADD COLUMN a int, DROP COLUMN a;\nALTER TABLE t DROP COLUMN a;", shop)
	oneFinding(t, "ALTER TABLE t ADD COLUMN b int, ADD COLUMN b int;", 0, "MariaDB refuses this statement: Duplicate column name 'b' (error 1060).", shop)
	// RENAME TABLE runs its pairs in order.
	noFinding(t, "RENAME TABLE t TO tmp, r TO t, tmp TO r;\nALTER TABLE r ADD COLUMN zz int;\nALTER TABLE t ADD COLUMN zz int;", shop)
	oneFinding(t, "RENAME TABLE t TO u;\nCREATE TABLE u (a int);", 1, "Table `u` already exists.", shop)
	// IF EXISTS skips a pair whose table is missing, or an earlier pair
	// renamed away (catalog.renameTable does the same).
	noFinding(t, "RENAME TABLE IF EXISTS t TO zu, t TO zv;\nCREATE TABLE zv (id int);", shop)
	oneFinding(t, "RENAME TABLE IF EXISTS nope TO zu, t TO zv;\nCREATE TABLE zv (id int);", 1, "Table `zv` already exists.", shop)
	// MariaDB has no invisible primary key.
	oneFinding(t, "ALTER TABLE nokey DROP PRIMARY KEY;", 0, "`nokey` has no primary key.", shop)
	oneFinding(t, "CREATE TABLE g (a int);\nALTER TABLE g DROP PRIMARY KEY;", 1, "`g` has no primary key.", shop)
}

// TestWalkThroughMariaDBAuthority pins what the sync is trusted for: the
// relations, sequences and system-versioned tables among them, and the
// triggers it does not list are missing; the columns of a
// system-versioned table are not all listed.
func TestWalkThroughMariaDBAuthority(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	oneFinding(t, "ALTER TABLE nosuch ADD COLUMN b int;", 0, "Table `nosuch` doesn't exist.", shop)
	oneFinding(t, "DROP TABLE t, nosuch;", 0, "Table `nosuch` doesn't exist.", shop)
	oneFinding(t, "DROP VIEW nosuch;", 0, "View `nosuch` doesn't exist.", shop)
	oneFinding(t, "DROP SEQUENCE nosuch;", 0, "Sequence `nosuch` doesn't exist.", shop)
	oneFinding(t, "TRUNCATE TABLE nosuch;", 0, "Table `nosuch` doesn't exist.", shop)
	oneFinding(t, "INSERT INTO nosuch VALUES (1);", 0, "`nosuch` doesn't exist.", shop)
	oneFinding(t, "DROP TRIGGER nosuch;", 0, "Trigger `nosuch` doesn't exist.", shop)
	noFinding(t, "DROP SEQUENCE s;\nDROP TABLE vt;", shop)
	// What the change drops is followed.
	oneFinding(t, "DROP TABLE nokey;\nDROP TABLE nokey;", 1, "Table `nokey` doesn't exist.", shop)
	oneFinding(t, "DROP TRIGGER tr;\nDROP TRIGGER tr;", 1, "Trigger `tr` doesn't exist.", shop)
	// A system-versioned table hides row_start and row_end, and an ALTER
	// TABLE of one ends the walk.
	noFinding(t, "ALTER TABLE vt ADD COLUMN x int AFTER row_start;\nCREATE TABLE t (a int);", shop)
	noFinding(t, "CREATE TABLE w (a int) WITH SYSTEM VERSIONING;\nALTER TABLE w ADD COLUMN x int AFTER row_end;\nCREATE TABLE t (a int);", shop)
	noFinding(t, "CREATE TABLE w (a int WITH SYSTEM VERSIONING, b int);\nALTER TABLE w DROP COLUMN row_start;", shop)
	noFinding(t, "CREATE TABLE w LIKE vt;\nALTER TABLE w ADD COLUMN x int AFTER row_start;\nCREATE TABLE t (a int);", shop)
	noFinding(t, "RENAME TABLE vt TO w;\nALTER TABLE w ADD COLUMN x int AFTER row_start;\nCREATE TABLE t (a int);", shop)
	// Its indexes are listed as any table's.
	oneFinding(t, "DROP INDEX nosuch ON vt;", 0, "Index `nosuch` doesn't exist in `vt`.", shop)
	// A table replaced without versioning is followed again.
	oneFinding(t, "CREATE OR REPLACE TABLE vt (a int);\nALTER TABLE vt DROP COLUMN row_start;", 1, "Column `row_start` doesn't exist in `vt`.", shop)
}

func TestWalkThroughMariaDBOrReplace(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	noFinding(t, "CREATE OR REPLACE TABLE t (id int PRIMARY KEY, CONSTRAINT fk1 FOREIGN KEY (id) REFERENCES r (id));", shop)
	noFinding(t, "CREATE OR REPLACE TABLE s (a int);\nALTER TABLE s ADD COLUMN b int;", shop)
	oneFinding(t, "CREATE OR REPLACE TABLE v (a int);", 0, "`v` is a view, not a table.", shop)
	oneFinding(t, "CREATE OR REPLACE TABLE nokey (a int, CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id));", 0, "Foreign key `fk1` already exists.", shop)
	oneFinding(t, "CREATE OR REPLACE TABLE t (b int);\nALTER TABLE t DROP COLUMN a;", 1, "Column `a` doesn't exist in `t`.", shop)
	noFinding(t, "CREATE OR REPLACE INDEX i ON t (a);", shop)
	noFinding(t, "CREATE OR REPLACE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1;", shop)
	noFinding(t, "CREATE OR REPLACE PROCEDURE p() SELECT 1;\nCREATE OR REPLACE FUNCTION f() RETURNS int DETERMINISTIC RETURN 1;", shop)
	noFinding(t, "CREATE OR REPLACE EVENT e ON SCHEDULE EVERY 1 DAY DO SELECT 1;", shop)
	// OR REPLACE of the current database leaves none selected.
	oneFinding(t, "CREATE OR REPLACE DATABASE shop;\nCREATE TABLE x (a int);", 1, "No database is selected for `x`.", shop)
	oneFinding(t, "CREATE DATABASE q;\nCREATE TABLE q.x (a int);\nCREATE OR REPLACE DATABASE q;\nCREATE TABLE q.x (a int);\nCREATE TABLE q.x (a int);", 4, "Table `q.x` already exists.", shop)
}

func TestWalkThroughMariaDBIfExists(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	noFinding(t, "ALTER TABLE t DROP COLUMN IF EXISTS zz, DROP INDEX IF EXISTS zz, DROP FOREIGN KEY IF EXISTS zz, DROP CONSTRAINT IF EXISTS zz;", shop)
	noFinding(t, "ALTER TABLE t DROP COLUMN IF EXISTS a, DROP COLUMN IF EXISTS a;", shop)
	noFinding(t, "ALTER TABLE t DROP INDEX IF EXISTS `PRIMARY`;\nALTER TABLE t ADD PRIMARY KEY (a);", shop)
	oneFinding(t, "ALTER TABLE t DROP COLUMN IF EXISTS a;\nALTER TABLE t DROP COLUMN a;", 1, "Column `a` doesn't exist in `t`.", shop)
	oneFinding(t, "ALTER TABLE t DROP INDEX IF EXISTS i;\nDROP INDEX i ON t;", 1, "Index `i` doesn't exist in `t`.", shop)
	// The standalone DROP INDEX reads IF EXISTS too, and it speaks for the
	// index, not for the table.
	noFinding(t, "DROP INDEX IF EXISTS nosuch ON t;", shop)
	noFinding(t, "DROP INDEX i ON t;\nDROP INDEX IF EXISTS i ON t;", shop)
	noFinding(t, "DROP INDEX IF EXISTS i ON t;\nCREATE INDEX i ON t (a);", shop)
	oneFinding(t, "DROP INDEX IF EXISTS i ON nosuch;", 0, "Table `nosuch` doesn't exist.", shop)
	// Another table's foreign key of the name stays.
	oneFinding(t, "ALTER TABLE nokey DROP FOREIGN KEY IF EXISTS fk1;\nALTER TABLE nokey ADD CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id);", 1, "Foreign key `fk1` already exists.", shop)
	noFinding(t, "ALTER TABLE t DROP FOREIGN KEY IF EXISTS fk1;\nALTER TABLE nokey ADD CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id);", shop)
}

func TestWalkThroughMariaDBCreateTable(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	// A temporary table needs no database.
	noFinding(t, "CREATE DATABASE q;\nDROP DATABASE q;\nCREATE TEMPORARY TABLE q.tmp (a int);", shop)
	oneFinding(t, "CREATE DATABASE q;\nDROP DATABASE q;\nCREATE TABLE q.x (a int);", 2, "Database `q` doesn't exist.", shop)
	// IF NOT EXISTS of a table that exists reads no LIKE source; of a
	// temporary table it does.
	noFinding(t, "DROP TABLE r;\nCREATE TABLE IF NOT EXISTS t LIKE r;", shop)
	oneFinding(t, "DROP TABLE r;\nCREATE TEMPORARY TABLE tmp (a int);\nCREATE TEMPORARY TABLE IF NOT EXISTS tmp LIKE r;", 2, "Table `r` doesn't exist.", shop)
	oneFinding(t, "DROP TABLE r;\nCREATE TABLE x LIKE r;", 1, "Table `r` doesn't exist.", shop)
	// LIKE of a sequence makes a sequence, and of a view fails.
	noFinding(t, "CREATE TABLE x LIKE s;\nDROP SEQUENCE x;", shop)
	oneFinding(t, "CREATE TABLE x LIKE v;", 0, "`v` is a view, not a table.", shop)
}

// TestWalkThroughMariaDBWith checks that a WITH clause names tables for its own
// query alone.
func TestWalkThroughMariaDBWith(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	noFinding(t, "CREATE VIEW w AS WITH x AS (SELECT 1 AS a), y AS (SELECT a FROM x) SELECT a FROM y UNION ALL SELECT a FROM t WHERE a IN (SELECT a FROM x);", shop)
	oneFinding(t, "CREATE VIEW w AS SELECT d.a FROM (WITH x AS (SELECT 1 AS a) SELECT a FROM x) d, x;", 0, "Table `x` doesn't exist.", shop)
	oneFinding(t, "CREATE VIEW w AS SELECT NEXTVAL(x) AS a FROM (WITH x AS (SELECT 1 AS a) SELECT a FROM x) d;", 0, "Table `x` doesn't exist.", shop)
}

func TestWalkThroughMariaDBSequences(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	oneFinding(t, "CREATE SEQUENCE t;", 0, "The name `t` is already taken.", shop)
	oneFinding(t, "CREATE TABLE s (a int);", 0, "The name `s` is already taken.", shop)
	oneFinding(t, "CREATE VIEW s AS SELECT 1 AS a;", 0, "The name `s` is already taken.", shop)
	oneFinding(t, "CREATE OR REPLACE VIEW s AS SELECT 1 AS a;", 0, "`s` is a sequence, not a view.", shop)
	oneFinding(t, "CREATE SEQUENCE x;\nCREATE SEQUENCE x;", 1, "Sequence `x` already exists.", shop)
	noFinding(t, "CREATE SEQUENCE IF NOT EXISTS t;\nCREATE OR REPLACE SEQUENCE t;\nDROP SEQUENCE t;", shop)
	oneFinding(t, "CREATE OR REPLACE SEQUENCE v;", 0, "`v` is a view, not a table or sequence.", shop)
	oneFinding(t, "DROP SEQUENCE t;", 0, "`t` is a table, not a sequence.", shop)
	oneFinding(t, "DROP SEQUENCE v;", 0, "`v` is a view, not a sequence.", shop)
	oneFinding(t, "DROP SEQUENCE s;\nDROP SEQUENCE s;", 1, "Sequence `s` doesn't exist.", shop)
	oneFinding(t, "DROP VIEW s;", 0, "`s` is a sequence, not a view.", shop)
	noFinding(t, "DROP SEQUENCE IF EXISTS t, v, nosuch;", shop)
	noFinding(t, "DROP TABLE s;\nCREATE TABLE s (a int);", shop)
	noFinding(t, "RENAME TABLE s TO s2;\nDROP SEQUENCE s2;", shop)
	// Sequences: valid ALTER TABLE options keep the walk going; invalid
	// sequence operations report findings directly.
	oneFinding(t, "ALTER TABLE s COMMENT 'x';\nCREATE TABLE t (a int);", 1, "Table `t` already exists.", shop)
	oneFinding(t, "ALTER TABLE s ADD COLUMN z int;", 0, "MariaDB refuses this statement: Sequence 'shop.s' table structure is invalid (Wrong number of columns) (error 4086).", shop)
	oneFinding(t, "TRUNCATE TABLE s;\nCREATE TABLE t (a int);", 0, "`s` is a sequence, not a table.", shop)
	oneFinding(t, "CREATE INDEX k ON s (cache_size);\nCREATE TABLE t (a int);", 0, "`s` is a sequence, not a table.", shop)
	oneFinding(t, "DROP INDEX k ON s;", 0, "Index `k` doesn't exist in `s`.", shop)
	noFinding(t, "DROP INDEX IF EXISTS k ON s;", shop)
	oneFinding(t, "CREATE TRIGGER trs BEFORE INSERT ON s FOR EACH ROW SET @x = 1;\nCREATE TABLE t (a int);", 0, "`s` is a sequence, not a table.", shop)
	// ALTER SEQUENCE checks target existence, kind, and signed 64-bit increment bounds.
	noFinding(t, "ALTER SEQUENCE s NOMINVALUE RESTART 1;", shop)
	noFinding(t, "ALTER SEQUENCE IF EXISTS nosuch NOMINVALUE;", shop)
	oneFinding(t, "ALTER SEQUENCE IF EXISTS t NOMINVALUE;", 0, "`t` is a table, not a sequence.", shop)
	oneFinding(t, "ALTER SEQUENCE nosuch NOMINVALUE;", 0, "Sequence `nosuch` doesn't exist.", shop)
	oneFinding(t, "ALTER SEQUENCE t NOMINVALUE;", 0, "`t` is a table, not a sequence.", shop)
	oneFinding(t, "ALTER SEQUENCE v NOMINVALUE;", 0, "`v` is a view, not a sequence.", shop)
	oneFinding(t, "ALTER SEQUENCE s INCREMENT -9223372036854775808;", 0, "MariaDB refuses this statement: Sequence 'shop.s' has out of range value for options (error 4085).", shop)
	// Temporary sequences: DROP SEQUENCE drops one before a base one,
	// passes over a temporary table, and DROP TEMPORARY SEQUENCE finds
	// only a temporary sequence.
	noFinding(t, "CREATE TEMPORARY SEQUENCE s;\nDROP SEQUENCE s;\nDROP SEQUENCE s;", shop)
	oneFinding(t, "CREATE TEMPORARY SEQUENCE s;\nDROP SEQUENCE s;\nDROP SEQUENCE s;\nDROP SEQUENCE s;", 3, "Sequence `s` doesn't exist.", shop)
	noFinding(t, "CREATE TEMPORARY TABLE s (a int);\nDROP SEQUENCE s;\nDROP TEMPORARY TABLE s;", shop)
	oneFinding(t, "DROP TEMPORARY SEQUENCE s;", 0, "Temporary sequence `s` doesn't exist.", shop)
	oneFinding(t, "CREATE TEMPORARY TABLE tt (a int);\nDROP TEMPORARY SEQUENCE tt;", 1, "`tt` is a temporary table, not a sequence.", shop)
	oneFinding(t, "CREATE TEMPORARY TABLE tt (a int);\nCREATE TEMPORARY SEQUENCE tt;", 1, "The name `tt` is already taken.", shop)
	noFinding(t, "CREATE TEMPORARY SEQUENCE q.ts;", shop)
}

// TestWalkThroughMariaDBMySQLForms pins that the walk ends at the MySQL
// ALTER TABLE forms omni's MariaDB parser takes and MariaDB rejects.
func TestWalkThroughMariaDBMySQLForms(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	for _, sql := range []string{
		"ALTER TABLE t ALTER CHECK c NOT ENFORCED;\nCREATE TABLE t (a int);",
		"ALTER TABLE t SECONDARY_LOAD;\nCREATE TABLE t (a int);",
	} {
		noFinding(t, sql, shop)
	}
	// MariaDB's ALTER INDEX ... [NOT] IGNORED checks index existence unless IF EXISTS.
	oneFinding(t, "ALTER TABLE t ALTER INDEX nosuch IGNORED;\nCREATE TABLE t (a int);", 0, "Index `nosuch` doesn't exist in `t`.", shop)
	noFinding(t, "ALTER TABLE t ALTER INDEX i IGNORED;\nALTER TABLE t ALTER INDEX i NOT IGNORED;", shop)
	noFinding(t, "ALTER TABLE t ALTER INDEX IF EXISTS nosuch IGNORED;", shop)
}

func TestWalkThroughMariaDBCase(t *testing.T) {
	sensitive := review.Target{Schema: walkSchema()}
	folded := review.Target{Schema: walkSchema(), LowerCaseTableNames: 1}
	noFinding(t, "CREATE TABLE T (a int);", sensitive)
	oneFinding(t, "CREATE TABLE T (a int);", 0, "Table `T` already exists.", folded)
	// Trigger names compare with case: TR beside tr is a second trigger.
	noFinding(t, "CREATE TRIGGER TR BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;", sensitive)
	noFinding(t, "CREATE TRIGGER TR BEFORE UPDATE ON nokey FOR EACH ROW SET NEW.a = 1;\nDROP TRIGGER TR;\nDROP TRIGGER tr;", sensitive)
	oneFinding(t, "DROP TRIGGER tr;\nDROP TRIGGER tr;", 1, "Trigger `tr` doesn't exist.", sensitive)
}

// TestWalkThroughMariaDBNamesOutsideASCII pins that the walk follows no
// name outside ASCII, which MariaDB compares by rules of its own per
// space: a statement that names one ends the walk, and a synced space
// that lists one has no name known to be absent, since ſ is s as a column
// and é is e as a routine.
func TestWalkThroughMariaDBNamesOutsideASCII(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	noFinding(t, "ALTER TABLE t DROP COLUMN `é`;", shop)
	noFinding(t, "CREATE TABLE x (id INT, café INT);\nALTER TABLE x DROP COLUMN CAFé;", shop)
	noFinding(t, "CREATE TABLE x (s INT);\nALTER TABLE x DROP COLUMN ſ;\nALTER TABLE x DROP COLUMN zz;", shop)
	noFinding(t, "CREATE DATABASE q;\nCREATE PROCEDURE q.`pé`() SELECT 1;\nDROP PROCEDURE q.pe;", shop)
	// A string is no name.
	oneFinding(t, "CREATE TABLE x (a int) COMMENT '中文';\nCREATE TABLE x (a int);", 1, "Table `x` already exists.", shop)
	oneFinding(t, "INSERT INTO nokey VALUES ('é');\nDROP TEMPORARY TABLE nosuch;", 1, "Temporary table `nosuch` doesn't exist.", shop)
	mixed := walkSchema()
	schema := mixed.Schemas[0]
	for _, table := range schema.Tables {
		if table.Name == "nokey" {
			table.Columns = append(table.Columns, &metadata.ColumnMetadata{Name: "ſ", Type: "int(11)"})
		}
	}
	schema.Procedures = append(schema.Procedures, &metadata.ProcedureMetadata{Name: "pé"})
	target := review.Target{Schema: mixed}
	noFinding(t, "ALTER TABLE nokey DROP COLUMN s;\nALTER TABLE nokey DROP COLUMN zz;\nDROP PROCEDURE pe;\nDROP PROCEDURE nosuch;", target)
	// A space that lists none still knows its absent names.
	oneFinding(t, "ALTER TABLE t DROP COLUMN zz;", 0, "Column `zz` doesn't exist in `t`.", target)
	oneFinding(t, "DROP EVENT nosuch;", 0, "Event `nosuch` doesn't exist.", target)
}

// TestWalkThroughMariaDBSequenceEngineTables pins that the walk judges no
// name the SEQUENCE engine answers for (sequenceEngineTable): such a table
// is in every database though the sync lists none, so DROP TABLE and
// CREATE TRIGGER take it, and DML on it fails for another reason (1031).
// A name that only resembles one is still judged.
func TestWalkThroughMariaDBSequenceEngineTables(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	for _, sql := range []string{
		"DROP TABLE seq_1_to_4;",
		"DROP TABLE seq_1_to_4;\nDROP TABLE seq_1_to_4;",
		"DROP TABLE seq_0_to_0;",
		"CREATE TRIGGER trq BEFORE INSERT ON seq_1_to_3 FOR EACH ROW SET @x = 1;",
		"INSERT INTO seq_1_to_3 VALUES (1);",
		"UPDATE seq_1_to_10_step_2 SET seq = 1;",
		"ALTER TABLE seq_1_to_100 ENGINE = BLACKHOLE;",
	} {
		noFinding(t, sql, shop)
	}
	oneFinding(t, "DROP TABLE seq_1_to_3x;", 0, "Table `seq_1_to_3x` doesn't exist.", shop)
	oneFinding(t, "DROP TABLE seq_1_to_;", 0, "Table `seq_1_to_` doesn't exist.", shop)
	oneFinding(t, "DROP TABLE SEQ_1_TO_3;", 0, "Table `SEQ_1_TO_3` doesn't exist.", shop)
	noFinding(t, "DROP TABLE SEQ_1_TO_3;", review.Target{Schema: walkSchema(), LowerCaseTableNames: 1})
	// A table of such a name the sync lists keeps its triggers.
	synced := walkSchema()
	synced.Schemas[0].Tables = append(synced.Schemas[0].Tables, &metadata.TableMetadata{Name: "seq_1_to_3", Triggers: []*metadata.TriggerMetadata{{Name: "trq"}}})
	noFinding(t, "DROP TRIGGER trq;", review.Target{Schema: synced})
	oneFinding(t, "DROP TRIGGER trq;\nDROP TRIGGER trq;", 1, "Trigger `trq` doesn't exist.", review.Target{Schema: synced})
}

func TestWalkThroughMariaDBSession(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	// Another database is unknown, until the change makes it.
	noFinding(t, "USE other;\nCREATE TABLE t (a int);", shop)
	oneFinding(t, "CREATE DATABASE q;\nCREATE TABLE q.x (a int);\nCREATE TABLE q.x (a int);", 2, "Table `q.x` already exists.", shop)
	oneFinding(t, "DROP DATABASE shop;\nCREATE TABLE x (a int);", 1, "No database is selected for `x`.", shop)
	oneFinding(t, "DROP DATABASE shop;\nCREATE TEMPORARY TABLE x (a int);", 1, "No database is selected for `x`.", shop)
	// A temporary table shadows the base table.
	noFinding(t, "DROP TABLE nokey;\nCREATE TEMPORARY TABLE nokey (a int);\nINSERT INTO nokey VALUES (1);", shop)
	oneFinding(t, "DROP TEMPORARY TABLE t;", 0, "Temporary table `t` doesn't exist.", shop)
	// A trigger may create a temporary table of any name.
	noFinding(t, "CREATE TEMPORARY TABLE x (a int);\nDROP TEMPORARY TABLE x;\nINSERT INTO t VALUES (1, 1);\nDROP TEMPORARY TABLE x;", shop)
	oneFinding(t, "CREATE TEMPORARY TABLE x (a int);\nDROP TEMPORARY TABLE x;\nINSERT INTO nokey VALUES (1);\nDROP TEMPORARY TABLE x;", 3, "Temporary table `x` doesn't exist.", shop)
	// A foreign key's target is checked only while the checks are on.
	noFinding(t, "DROP TABLE r;\nCREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES r (id));", shop)
	oneFinding(t, "DROP TABLE nokey;\nSET foreign_key_checks = 1;\nCREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nokey (a));", 2, "Referenced table `nokey` doesn't exist.", shop)
	oneFinding(t, "SET foreign_key_checks = 1;\nCREATE TABLE x (a bigint, FOREIGN KEY (a) REFERENCES s (next_not_cached_value));", 1, "`s` is a sequence, not a table a foreign key can reference.", shop)
	// Each assignment has a scope of its own: an unprefixed one the
	// statement's, past a prefixed one, and an @@session or bare @@ one the
	// session's. A global one leaves the session's checks as they are.
	on := review.Target{Schema: walkSchema(), ForeignKeyChecks: review.SwitchOn}
	const fk = "CREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES nokey (a));"
	const missing = "Referenced table `nokey` doesn't exist."
	oneFinding(t, "DROP TABLE nokey;\nSET GLOBAL foreign_key_checks = 0;\n"+fk, 2, missing, on)
	oneFinding(t, "DROP TABLE nokey;\nSET @@global.foreign_key_checks = 0;\n"+fk, 2, missing, on)
	noFinding(t, "DROP TABLE nokey;\nSET GLOBAL foreign_key_checks = 1;\n"+fk, shop)
	oneFinding(t, "DROP TABLE nokey;\nSET GLOBAL sql_mode = DEFAULT, foreign_key_checks = 0;\n"+fk, 2, missing, on)
	oneFinding(t, "DROP TABLE nokey;\nSET GLOBAL sql_mode = DEFAULT, @@session.foreign_key_checks = 1, foreign_key_checks = 0;\n"+fk, 2, missing, shop)
	noFinding(t, "DROP TABLE nokey;\nSET GLOBAL sql_mode = DEFAULT, @@session.foreign_key_checks = 0;\n"+fk, on)
	noFinding(t, "DROP TABLE nokey;\nSET GLOBAL sql_mode = DEFAULT, @@foreign_key_checks = 0;\n"+fk, on)
	noFinding(t, "DROP TABLE nokey;\nSET @@global.foreign_key_checks = 1, foreign_key_checks = 0;\n"+fk, on)
	noFinding(t, "DROP TABLE nokey;\nSET LOCAL foreign_key_checks = 0;\n"+fk, on)
	// SET STATEMENT sets foreign_key_checks for its statement alone, and puts it back after,
	// whatever the statement set it to. A variable it does not name stays as the statement set it.
	noFinding(t, "DROP TABLE nokey;\nSET STATEMENT foreign_key_checks = 0 FOR "+fk, on)
	oneFinding(t, "DROP TABLE nokey;\nSET STATEMENT foreign_key_checks = 0 FOR "+fk+"\n"+fk, 2, "Table `x` already exists.", on)
	oneFinding(t, "DROP TABLE nokey;\nSET STATEMENT foreign_key_checks = 0 FOR SET foreign_key_checks = 0;\n"+fk, 2, missing, on)
	noFinding(t, "DROP TABLE nokey;\nSET STATEMENT max_statement_time = 1 FOR SET foreign_key_checks = 0;\n"+fk, on)
	oneFinding(t, "DROP TABLE nokey;\nSET STATEMENT max_statement_time = 1 FOR "+fk, 1, missing, on)
	oneFinding(t, "DROP TABLE nokey;\nSET STATEMENT foreign_key_checks = 0, foreign_key_checks = 1 FOR "+fk, 1, missing, on)
	noFinding(t, "DROP TABLE nokey;\nSET STATEMENT sql_mode = '' FOR SET STATEMENT foreign_key_checks = 0 FOR "+fk, on)
	// SET STATEMENT refuses a stored function or a table in an option, and what it wraps does not
	// happen, so the walk follows none of it. A built-in function is no such thing.
	noFinding(t, "CREATE FUNCTION mk() RETURNS int DETERMINISTIC RETURN 1;\nSET STATEMENT max_statement_time = mk() FOR DROP TABLE nokey;\nDROP TABLE nokey;", shop)
	noFinding(t, "SET STATEMENT max_statement_time = (SELECT COUNT(*) FROM t) FOR DROP TABLE nokey;\nDROP TABLE nokey;", shop)
	oneFinding(t, "SET STATEMENT max_statement_time = ABS(1) FOR DROP TABLE nokey;\nDROP TABLE nokey;", 1, "Table `nokey` doesn't exist.", shop)
	oneFinding(t, "SET STATEMENT max_statement_time = (SELECT 1) FOR DROP TABLE nokey;\nDROP TABLE nokey;", 1, "Table `nokey` doesn't exist.", shop)
	// A later assignment writes its own scope, and the most recent scope reaches one that
	// writes none.
	oneFinding(t, "DROP TABLE nokey;\nSET @a = 1, GLOBAL foreign_key_checks = 0;\n"+fk, 2, missing, on)
	noFinding(t, "DROP TABLE nokey;\nSET GLOBAL sql_mode = DEFAULT, SESSION foreign_key_checks = 0;\n"+fk, on)
	oneFinding(t, "DROP TABLE nokey;\nSET SESSION sql_mode = DEFAULT, GLOBAL sql_mode = DEFAULT, foreign_key_checks = 0;\n"+fk, 2, missing, on)
	noFinding(t, "DROP TABLE nokey;\nSET GLOBAL sql_mode = DEFAULT, SESSION sql_mode = DEFAULT, foreign_key_checks = 0;\n"+fk, on)
	// With another spec of the plan, only the change's own facts count.
	other := review.Target{Schema: walkSchema(), OtherSpecs: true}
	noFinding(t, "CREATE TABLE t (a int);", other)
	oneFinding(t, "CREATE TABLE x (a int);\nCREATE TABLE x (a int);", 1, "Table `x` already exists.", other)
}

// TestWalkThroughMariaDBForeignKeyNames pins the name a foreign key and
// its index take: the CONSTRAINT symbol, or without one the name after
// FOREIGN KEY, which counts as long only then (verified on 11.8.9).
func TestWalkThroughMariaDBForeignKeyNames(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	long := strings.Repeat("f", 65)
	noFinding(t, "CREATE TABLE x (a int, CONSTRAINT cx FOREIGN KEY fx (a) REFERENCES r (id));\nALTER TABLE x DROP FOREIGN KEY cx;\nALTER TABLE x DROP INDEX cx;", shop)
	oneFinding(t, "CREATE TABLE x (a int, CONSTRAINT cx FOREIGN KEY fx (a) REFERENCES r (id));\nALTER TABLE x DROP FOREIGN KEY fx;", 1, "Foreign key `fx` doesn't exist in `x`.", shop)
	noFinding(t, "CREATE TABLE y (a int, FOREIGN KEY fy (a) REFERENCES r (id));\nALTER TABLE y DROP FOREIGN KEY fy;", shop)
	oneFinding(t, "CREATE TABLE y (a int, FOREIGN KEY fy (a) REFERENCES r (id));\nCREATE TABLE z (a int, CONSTRAINT fy FOREIGN KEY (a) REFERENCES r (id));", 1, "Foreign key `fy` already exists.", shop)
	noFinding(t, "ALTER TABLE nokey ADD CONSTRAINT nk FOREIGN KEY fk1 (a) REFERENCES r (id);", shop)
	oneFinding(t, "ALTER TABLE nokey ADD FOREIGN KEY fk1 (a) REFERENCES r (id);", 0, "Foreign key `fk1` already exists.", shop)
	noFinding(t, "CREATE TABLE w (a int, CONSTRAINT cw FOREIGN KEY "+long+" (a) REFERENCES r (id));", shop)
	noFinding(t, "ALTER TABLE nokey ADD CONSTRAINT cw FOREIGN KEY "+long+" (a) REFERENCES r (id);", shop)
	oneFinding(t, "CREATE TABLE w (a int, FOREIGN KEY "+long+" (a) REFERENCES r (id));", 0, "The name `"+long+"` is longer than MariaDB's 64-character limit.", shop)
	oneFinding(t, "ALTER TABLE nokey ADD FOREIGN KEY "+long+" (a) REFERENCES r (id);", 0, "The name `"+long+"` is longer than MariaDB's 64-character limit.", shop)
}

// TestWalkThroughMariaDBNoDatabase pins what fails once the change drops
// the current database: an unqualified name (1046), but for DROP
// FUNCTION, which then looks for a loadable function alone (verified on
// 11.8.9).
func TestWalkThroughMariaDBNoDatabase(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	noFinding(t, "DROP DATABASE shop;\nDROP FUNCTION IF EXISTS nosuch;\nDROP FUNCTION nosuch;\nDROP FUNCTION IF EXISTS shop.f;", shop)
	for stmt, name := range map[string]string{"DROP PROCEDURE IF EXISTS p;": "p", "DROP TRIGGER IF EXISTS tr;": "tr", "DROP VIEW IF EXISTS v;": "v", "DROP EVENT IF EXISTS e;": "e", "DROP SEQUENCE IF EXISTS s;": "s", "CREATE FUNCTION f2() RETURNS int DETERMINISTIC RETURN 1;": "f2", "ALTER FUNCTION f COMMENT 'x';": "f"} {
		oneFinding(t, "DROP DATABASE shop;\n"+stmt, 1, "No database is selected for `"+name+"`.", shop)
	}
}

// TestWalkThroughMariaDBParentBesideRename pins that an ALTER TABLE that
// also renames its table checks no foreign key's parent: MariaDB resolves
// it in the database the table moves to (verified on 11.8.9).
func TestWalkThroughMariaDBParentBesideRename(t *testing.T) {
	on := review.Target{Schema: walkSchema(), ForeignKeyChecks: review.SwitchOn}
	const gone = "CREATE TABLE p2 (id int PRIMARY KEY);\nDROP TABLE p2;\n"
	noFinding(t, gone+"CREATE DATABASE q;\nCREATE TABLE q.p2 (id int PRIMARY KEY);\nALTER TABLE nokey RENAME TO q.nokey, ADD FOREIGN KEY (a) REFERENCES p2 (id);", on)
	noFinding(t, gone+"ALTER TABLE nokey RENAME TO nk, ADD FOREIGN KEY (a) REFERENCES p2 (id);", on)
	oneFinding(t, gone+"ALTER TABLE nokey ADD FOREIGN KEY (a) REFERENCES p2 (id);", 2, "Referenced table `p2` doesn't exist.", on)
}

// TestWalkThroughMariaDBStoredFunctions pins the calls that may run a
// stored function, which may create a temporary table (verified on
// 11.8.9): one a view's query makes, and an unqualified one after a USE of
// a database the change did not make.
func TestWalkThroughMariaDBStoredFunctions(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	const drop = "DROP TEMPORARY TABLE made;"
	noFinding(t, "SELECT * FROM v;\n"+drop, shop)
	noFinding(t, "INSERT INTO nokey SELECT a FROM q.qv;\n"+drop, shop)
	noFinding(t, "USE q;\nSELECT mk();\nUSE shop;\n"+drop, shop)
	noFinding(t, "SELECT f();\n"+drop, shop)
	// A call found stays found past a base table read after it.
	noFinding(t, "SELECT f() FROM r;\n"+drop, shop)
	noFinding(t, "SELECT q.mk() FROM nokey WHERE a IN (SELECT id FROM r);\n"+drop, shop)
	// A base table or a sequence runs no function, nor does a call to one
	// the current database certainly lacks.
	oneFinding(t, "SELECT * FROM nokey;\n"+drop, 1, "Temporary table `made` doesn't exist.", shop)
	oneFinding(t, "SELECT NEXTVAL(s) FROM s;\n"+drop, 1, "Temporary table `made` doesn't exist.", shop)
	oneFinding(t, "SELECT mk();\n"+drop, 1, "Temporary table `made` doesn't exist.", shop)
}

// TestWalkThroughMariaDBSequenceRenamed pins that a relation keeps its
// kind through ALTER TABLE ... RENAME: one made LIKE another database's
// sequence may be a sequence, and stays one (verified on 11.8.9).
func TestWalkThroughMariaDBSequenceRenamed(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	noFinding(t, "CREATE TABLE t2 LIKE q.s;\nALTER TABLE t2 RENAME TO t3;\nDROP SEQUENCE t3;", shop)
	noFinding(t, "CREATE TABLE t2 LIKE q.s;\nALTER TABLE t2 RENAME TO q.t3, COMMENT 'x';\nDROP SEQUENCE q.t3;", shop)
	oneFinding(t, "CREATE TABLE t2 (a int);\nALTER TABLE t2 RENAME TO t3;\nDROP SEQUENCE t3;", 2, "`t3` is a table, not a sequence.", shop)
}

// TestWalkThroughMariaDBTargetGroups pins OtherSpecs and ForeignKeyChecks
// in the target grouping: two targets of one schema that differ in either
// are walked apart.
func TestWalkThroughMariaDBTargetGroups(t *testing.T) {
	schema := walkSchema()
	got := walkFindings(t, "CREATE TABLE t (a int);", review.Target{Schema: schema}, review.Target{Schema: schema, OtherSpecs: true})
	if len(got) != 1 || len(got[0].Targets) != 1 || got[0].Targets[0] != 0 {
		t.Errorf("OtherSpecs: findings = %+v, want one on target 0", got)
	}
	const fk = "CREATE TABLE gone (id int PRIMARY KEY);\nDROP TABLE gone;\nCREATE TABLE x (a int, FOREIGN KEY (a) REFERENCES gone (id));"
	got = walkFindings(t, fk, review.Target{Schema: schema}, review.Target{Schema: schema, ForeignKeyChecks: review.SwitchOn})
	if len(got) != 1 || len(got[0].Targets) != 1 || got[0].Targets[0] != 1 {
		t.Errorf("ForeignKeyChecks: findings = %+v, want one on target 1", got)
	}
}

// TestWalkThroughMariaDBAlterIfExistsAndPartitionMaintenance pins that
// ALTER TABLE IF EXISTS on a missing table and partition maintenance actions
// (OPTIMIZE, ANALYZE, CHECK, REPAIR PARTITION) produce no SQL error on
// mariadb:11.8.8, so WALK_THROUGH stays silent on them.
func TestWalkThroughMariaDBAlterIfExistsAndPartitionMaintenance(t *testing.T) {
	shop := review.Target{Schema: walkSchema()}
	for _, stmt := range []string{
		"ALTER TABLE IF EXISTS nosuch;",
		"ALTER TABLE IF EXISTS nosuch ADD COLUMN x int;",
		"ALTER TABLE nosuch OPTIMIZE PARTITION ALL;",
		"ALTER TABLE nosuch ANALYZE PARTITION ALL;",
		"ALTER TABLE nosuch CHECK PARTITION ALL;",
		"ALTER TABLE nosuch REPAIR PARTITION ALL;",
		"ALTER TABLE v CHECK PARTITION ALL;",
	} {
		noFinding(t, stmt, shop)
	}
	// ALTER TABLE IF EXISTS on an existing table still checks its subcommands.
	oneFinding(t, "ALTER TABLE IF EXISTS t ADD COLUMN a int;", 0, "Column `a` already exists in `t`.", shop)
	oneFinding(t, "ALTER TABLE nosuch REBUILD PARTITION ALL;", 0, "Table `nosuch` doesn't exist.", shop)
}

// walkForms are the statement forms of the MySQL spec's §5 table and the
// MariaDB spec's §2.3, each on walkSchema. A form the tables list must
// lower.
var walkForms = []walktest.Form{
	{SQL: "CREATE DATABASE q;"},
	{SQL: "CREATE DATABASE IF NOT EXISTS shop;"},
	{SQL: "CREATE OR REPLACE DATABASE q;"},
	{SQL: "DROP DATABASE IF EXISTS q;"},
	{SQL: "ALTER DATABASE shop CHARACTER SET utf8mb4;"},
	{SQL: "USE shop;"},
	{SQL: "CREATE TABLE x (a int PRIMARY KEY, b int UNIQUE, KEY k (b), CONSTRAINT fx FOREIGN KEY (a) REFERENCES r (id), CHECK (a > 0));"},
	{SQL: "CREATE TABLE IF NOT EXISTS t (a int);"},
	{SQL: "CREATE OR REPLACE TABLE t (a int);"},
	{SQL: "CREATE TABLE x (a int) WITH SYSTEM VERSIONING;"},
	{SQL: "CREATE TEMPORARY TABLE tmp (a int);"},
	{SQL: "CREATE OR REPLACE TEMPORARY TABLE tmp (a int);"},
	{SQL: "CREATE TABLE x LIKE t;"},
	{SQL: "CREATE TABLE x AS SELECT 1 AS a;"},
	{SQL: "ALTER TABLE t ADD COLUMN b int AFTER a, ADD COLUMN (c int, d int);"},
	{SQL: "ALTER TABLE t DROP COLUMN a;"},
	{SQL: "ALTER TABLE t DROP COLUMN IF EXISTS a;"},
	{SQL: "ALTER TABLE t MODIFY COLUMN a bigint;"},
	{SQL: "ALTER TABLE t CHANGE a b int;"},
	{SQL: "ALTER TABLE t RENAME COLUMN a TO b;"},
	{SQL: "ALTER TABLE t ALTER COLUMN a SET DEFAULT 1;"},
	{SQL: "ALTER TABLE t ADD INDEX k (a), ADD UNIQUE (a), ADD FULLTEXT INDEX ft (a);"},
	{SQL: "ALTER TABLE nokey ADD PRIMARY KEY (a);"},
	{SQL: "ALTER TABLE nokey ADD CONSTRAINT fk2 FOREIGN KEY (a) REFERENCES r (id);"},
	{SQL: "ALTER TABLE t ADD CONSTRAINT c CHECK (a > 0);"},
	{SQL: "ALTER TABLE t DROP INDEX i, DROP KEY i2;"},
	{SQL: "ALTER TABLE t DROP INDEX IF EXISTS i, DROP KEY IF EXISTS i2;"},
	{SQL: "ALTER TABLE t DROP PRIMARY KEY;"},
	{SQL: "ALTER TABLE t DROP FOREIGN KEY fk1;"},
	{SQL: "ALTER TABLE t DROP FOREIGN KEY IF EXISTS fk1;"},
	{SQL: "ALTER TABLE t DROP CONSTRAINT c;"},
	{SQL: "ALTER TABLE t DROP CONSTRAINT IF EXISTS c;"},
	{SQL: "ALTER TABLE t RENAME INDEX i TO j;"},
	{SQL: "ALTER TABLE t RENAME TO t2;"},
	{SQL: "ALTER TABLE t ENGINE = InnoDB, COMMENT 'x', ALGORITHM = INPLACE, LOCK = NONE;"},
	{SQL: "ALTER TABLE t CONVERT TO CHARACTER SET utf8mb4;"},
	{SQL: "ALTER TABLE t FORCE;"},
	{SQL: "RENAME TABLE t TO t2, r TO r2;"},
	{SQL: "DROP TABLE IF EXISTS t, nosuch;"},
	{SQL: "DROP TABLE s;"},
	{SQL: "DROP TEMPORARY TABLE IF EXISTS tmp;"},
	{SQL: "TRUNCATE TABLE t;"},
	{SQL: "CREATE SEQUENCE x;"},
	{SQL: "CREATE OR REPLACE SEQUENCE s;"},
	{SQL: "CREATE SEQUENCE IF NOT EXISTS s;"},
	{SQL: "CREATE TEMPORARY SEQUENCE x;"},
	{SQL: "ALTER SEQUENCE s NOMINVALUE;"},
	{SQL: "DROP SEQUENCE s;"},
	{SQL: "DROP SEQUENCE IF EXISTS s, nosuch;"},
	{SQL: "DROP TEMPORARY SEQUENCE IF EXISTS x;"},
	{SQL: "CREATE UNIQUE INDEX k ON t (a);"},
	{SQL: "CREATE OR REPLACE INDEX i ON t (a);"},
	{SQL: "CREATE INDEX IF NOT EXISTS i ON t (a);"},
	{SQL: "DROP INDEX i ON t;"},
	{SQL: "CREATE VIEW w AS SELECT 1 AS a;"},
	{SQL: "CREATE OR REPLACE VIEW v AS SELECT 1 AS a;"},
	{SQL: "ALTER VIEW v AS SELECT 2 AS a;"},
	{SQL: "DROP VIEW IF EXISTS v, w;"},
	{SQL: "CREATE TRIGGER tr2 BEFORE INSERT ON nokey FOR EACH ROW SET NEW.a = 1;"},
	{SQL: "CREATE OR REPLACE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1;"},
	{SQL: "DROP TRIGGER IF EXISTS tr;"},
	{SQL: "CREATE PROCEDURE p2() SELECT 1;"},
	{SQL: "CREATE OR REPLACE PROCEDURE p() SELECT 1;"},
	{SQL: "CREATE FUNCTION f2() RETURNS int DETERMINISTIC RETURN 1;"},
	{SQL: "ALTER PROCEDURE p COMMENT 'x';"},
	{SQL: "DROP FUNCTION IF EXISTS f;"},
	{SQL: "CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY DO SELECT 1;"},
	{SQL: "CREATE OR REPLACE EVENT e ON SCHEDULE EVERY 1 DAY DO SELECT 1;"},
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

func TestWalkThroughMariaDBFKGeneratedIndex(t *testing.T) {
	schema := &metadata.DatabaseSchemaMetadata{
		Name: "shop",
		Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{
				{
					Name:    "parent",
					Columns: []*metadata.ColumnMetadata{{Name: "b"}},
					Indexes: []*metadata.IndexMetadata{{Name: "PRIMARY", Expressions: []string{"b"}, Primary: true, Unique: true}},
				},
				{
					Name:    "a",
					Columns: []*metadata.ColumnMetadata{{Name: "b"}, {Name: "a"}, {Name: "d"}},
					Indexes: []*metadata.IndexMetadata{
						{Name: "PRIMARY", Expressions: []string{"b"}, Primary: true, Unique: true},
						{Name: "idx_d", Expressions: []string{"d"}},
						{Name: "a", Expressions: []string{"a"}},
					},
					ForeignKeys: []*metadata.ForeignKeyMetadata{
						{Name: "a", Columns: []string{"a"}, ReferencedTable: "parent"},
					},
				},
			},
		}},
	}
	target := review.Target{Schema: schema, ForeignKeyChecks: review.SwitchOn}

	// MariaDB silently drops an InnoDB auto-generated FK backing index when an
	// explicit BTREE/default index covers its columns, even under the same name.
	noFinding(t, "CREATE INDEX a ON a (a);", target)
	noFinding(t, "CREATE UNIQUE INDEX a ON a (a);", target)
	noFinding(t, "ALTER TABLE a ADD KEY a (a);", target)
	noFinding(t, "ALTER TABLE a ADD KEY a (a, d);", target)
	noFinding(t, "ALTER TABLE a ADD UNIQUE a TYPE BTREE (a);", target)

	// Once replaced by an explicit index, a second index of the same name fails (1061).
	oneFinding(t, "CREATE INDEX a ON a (a);\nCREATE INDEX a ON a (a);", 1, "Index `a` already exists in `a`.", target)

	// Non-covering, HASH, or unrelated existing indexes still report 1061.
	oneFinding(t, "ALTER TABLE a ADD KEY a (d);", 0, "Index `a` already exists in `a`.", target)
	oneFinding(t, "CREATE INDEX a USING HASH ON a (a);", 0, "Index `a` already exists in `a`.", target)
	oneFinding(t, "CREATE INDEX idx_d ON a (d);", 0, "Index `idx_d` already exists in `a`.", target)

	// Tracking survives column rename and table rename.
	noFinding(t, "ALTER TABLE a RENAME COLUMN a TO x;\nCREATE INDEX a ON a (x);", target)
	noFinding(t, "RENAME TABLE a TO c;\nCREATE INDEX a ON c (a);", target)

	// Adding a different covering index may drop the implicit FK index `a`, so
	// a follow-up ADD KEY a (d) is no longer certain to collide.
	noFinding(t, "ALTER TABLE a ADD KEY zzz (a);\nALTER TABLE a ADD KEY a (d);", target)
}

func TestWalkThroughMariaDBLowersEveryForm(t *testing.T) {
	walktest.Coverage(t, walkForms, func(t *testing.T, sql string) (n, lowered int, last bool) {
		t.Helper()
		ranges := statementRanges(sql)
		stmts, syntax := parse(sql, ranges)
		if syntax != nil {
			t.Fatalf("syntax: %s\n%s", syntax.Message, sql)
		}
		w := newWalker(sql, stmts, review.Target{Schema: walkSchema()})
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
	})
}

// TestWalkThroughMariaDBCatalog pins what the replay on the catalog reports
// (walk_catalog.go), and where it keeps quiet. mariadb/catalog's
// TestScriptsMatchMariaDB holds each error it can answer to mariadb:11.8.8.
func TestWalkThroughMariaDBCatalog(t *testing.T) {
	const (
		twice  = "MariaDB refuses this statement: Duplicate column name 'b' (error 1060)."
		dates  = "MariaDB refuses this statement: Column 'd' cannot be part of FULLTEXT index (error 1283)."
		parser = "ALTER TABLE t ADD COLUMN b text, ADD FULLTEXT j (b) WITH PARSER mecab;"
	)
	shop := review.Target{Schema: walkSchema(), ForeignKeyChecks: review.SwitchOn}
	oneFinding(t, "CREATE TABLE x (b int, b int);", 0, twice, shop)
	// The first statement that fails is the finding, whichever part judges it.
	oneFinding(t, "CREATE TABLE x (b int, b int);\nDROP TABLE nosuch;", 0, twice, shop)
	oneFinding(t, "DROP TABLE nosuch;\nCREATE TABLE x (b int, b int);", 0, "Table `nosuch` doesn't exist.", shop)
	// It follows what the change made, and a SET STATEMENT.
	oneFinding(t, "ALTER TABLE t ADD COLUMN d date;\nALTER TABLE t ADD FULLTEXT j (d);", 1, dates, shop)
	oneFinding(t, "SET STATEMENT foreign_key_checks = 0 FOR CREATE TABLE x (b int, b int);", 0, twice, shop)
	// One the script does not write out ends the replay, as DEFAULT does, which
	// takes the global value.
	noFinding(t, "SET GLOBAL sql_mode = 'IGNORE_BAD_TABLE_OPTIONS';\nSET SESSION sql_mode = DEFAULT;\nALTER TABLE t x = 1;", shop)
	noFinding(t, "SET foreign_key_checks = DEFAULT;\nCREATE TABLE x (b int, b int);", shop)
	// A session setting changes what MariaDB refuses.
	noFinding(t, "SET sql_mode = '';\nCREATE TABLE x (b int) ENGINE = nosuch;", shop)
	oneFinding(t, "SET GLOBAL sql_mode = '';\nCREATE TABLE x (b int) ENGINE = nosuch;", 1, "MariaDB refuses this statement: Unknown storage engine 'nosuch' (error 1286).", shop)
	oneFinding(t, "CREATE TABLE x (b int) ENGINE = nosuch;", 0, "MariaDB refuses this statement: Unknown storage engine 'nosuch' (error 1286).", shop)

	// It ends where the walk does, and where a stored function or a trigger may
	// make a temporary table.
	noFinding(t, "CALL p();\nALTER TABLE t ADD COLUMN c int, ADD INDEX j (nosuch);", shop)
	noFinding(t, "SELECT f();\nALTER TABLE nokey ADD COLUMN d date, ADD FULLTEXT j (d);", shop)
	noFinding(t, "INSERT INTO t VALUES (1, 1);\nALTER TABLE nokey ADD COLUMN d date, ADD FULLTEXT j (d);", shop)
	oneFinding(t, "SELECT a FROM nokey;\nALTER TABLE nokey ADD COLUMN d date, ADD FULLTEXT j (d);", 1, dates, shop)
	// An object of another database is not missing, nor a foreign key's parent.
	noFinding(t, "ALTER TABLE q.x ADD COLUMN b int;\nDROP FUNCTION elsewhere;", shop)
	noFinding(t, "CREATE TABLE x (b int, FOREIGN KEY (b) REFERENCES q.parent (id));", shop)
	// A plugin may add an engine or a full-text parser.
	noFinding(t, "CREATE TABLE x (b int) ENGINE = BLACKHOLE;", shop)
	noFinding(t, parser, shop)
	// An older release alters a foreign key's column with the checks off.
	oneFinding(t, "ALTER TABLE t MODIFY id bigint;", 0, "MariaDB refuses this statement: Cannot change column 'id': used in a foreign key constraint 'fk1' (error 1832).", shop)
	noFinding(t, "SET foreign_key_checks = 0;\nALTER TABLE t MODIFY id bigint;", shop)
	noFinding(t, "SET STATEMENT foreign_key_checks = 0 FOR ALTER TABLE t MODIFY id bigint;", shop)
	// @@system_versioning_alter_history may allow it.
	noFinding(t, "ALTER TABLE vt ADD COLUMN b int, ADD COLUMN b int;", shop)

	// Another spec may have changed any table first.
	other := review.Target{Schema: walkSchema(), OtherSpecs: true}
	noFinding(t, "ALTER TABLE t ADD INDEX j (nosuch);", other)
	oneFinding(t, "CREATE TABLE x (b int, b int);", 0, twice, other)
	noFinding(t, "CREATE TABLE IF NOT EXISTS x (a int);\nALTER TABLE x ADD INDEX j (b);", other)
	noFinding(t, "CREATE SEQUENCE IF NOT EXISTS x;\nALTER SEQUENCE x MAXVALUE 1 MINVALUE 2;", other)

	// The catalog cannot keep apart two names that differ in case.
	noFinding(t, "CREATE TEMPORARY TABLE T (b int);\nALTER TABLE t ADD COLUMN b int;", shop)
	oneFinding(t, "CREATE TEMPORARY TABLE T (b int);\nALTER TABLE t ADD COLUMN b int;", 1, twice, review.Target{Schema: walkSchema(), LowerCaseTableNames: 1})

	// Nor does it judge a statement on a table it could not load whole, or on
	// one a foreign key ties to it.
	partly := walkSchema()
	for _, table := range partly.Schemas[0].Tables {
		if table.Name == "t" {
			table.Columns[1].Type = "some type"
		}
	}
	noFinding(t, "ALTER TABLE t ADD COLUMN d date, ADD FULLTEXT j (d);", review.Target{Schema: partly})
	noFinding(t, "ALTER TABLE r ADD COLUMN d date, ADD FULLTEXT j (d);", review.Target{Schema: partly})
	oneFinding(t, "CREATE TABLE x (b int, b int);", 0, twice, review.Target{Schema: partly})
}
