package catalog

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/mysql/internal/testcontainer"
)

// TestScriptsMatchMySQL runs scripts whose statements meet each other's
// effects on mysql:8.0.46 and in the catalog: both refuse the same statement
// with the same code and message, or leave the same table t.
func TestScriptsMatchMySQL(t *testing.T) {
	const (
		keyed   = "CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2; "
		swapped = "CREATE TABLE p (a INT PRIMARY KEY, b VARCHAR(10) UNIQUE); CREATE TABLE t (x INT, FOREIGN KEY (x) REFERENCES p (a)); "
		abc     = "CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c)); "
		two     = "CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT); "
		temp    = "CREATE TABLE t (id INT PRIMARY KEY); CREATE VIEW v AS SELECT 1 AS x; CREATE TEMPORARY TABLE t (x INT); "
		other   = "CREATE TABLE u (z INT); CREATE TEMPORARY TABLE t (x INT); "
		parent  = "CREATE TABLE p (id INT PRIMARY KEY); CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)); "
	)
	for _, script := range []string{
		// One ALTER TABLE drops and renames what the table has, together, and
		// then adds.
		abc + "ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a",
		abc + "ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO d",
		abc + "ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO c, RENAME COLUMN c TO a",
		abc + "ALTER TABLE t CHANGE a b INT, CHANGE b a VARCHAR(10)",
		abc + "ALTER TABLE t CHANGE a b BIGINT, DROP COLUMN b",
		abc + "ALTER TABLE t RENAME COLUMN a TO b, DROP COLUMN b",
		abc + "ALTER TABLE t DROP COLUMN b, RENAME COLUMN a TO b",
		abc + "ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a",
		abc + "ALTER TABLE t ADD COLUMN a INT AFTER c, DROP COLUMN a",
		abc + "ALTER TABLE t ADD COLUMN b INT, RENAME COLUMN b TO z",
		abc + "ALTER TABLE t ADD COLUMN b INT, CHANGE b z INT",
		abc + "ALTER TABLE t RENAME COLUMN a TO b",
		abc + "ALTER TABLE t RENAME COLUMN a TO z, RENAME COLUMN b TO z",
		abc + "ALTER TABLE t RENAME COLUMN a TO z, ADD KEY zz (a)",
		abc + "ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a, ADD KEY zz (a)",
		abc + "ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a, ADD COLUMN x INT AFTER a",
		abc + "ALTER TABLE t MODIFY a BIGINT, RENAME COLUMN b TO a",
		abc + "ALTER TABLE t RENAME INDEX i TO j, RENAME INDEX j TO i",
		abc + "ALTER TABLE t RENAME INDEX i TO j, DROP INDEX j",
		abc + "ALTER TABLE t RENAME INDEX i TO z, RENAME INDEX j TO z",
		abc + "ALTER TABLE t RENAME INDEX i TO j",
		abc + "ALTER TABLE t ADD INDEX i (c), DROP INDEX i",
		abc + "ALTER TABLE t ADD INDEX i (c), RENAME INDEX i TO z",
		two + "ALTER TABLE t ADD PRIMARY KEY (a), DROP PRIMARY KEY",
		two + "ALTER TABLE t DROP COLUMN id, ADD COLUMN id INT",
		two + "ALTER TABLE t ADD UNIQUE KEY u (a); ALTER TABLE t ADD CONSTRAINT u UNIQUE (b), DROP CONSTRAINT u",
		two + "ALTER TABLE t ADD COLUMN g INT AS (a + 1); ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a",
		two + "ALTER TABLE t ADD KEY f ((a + 1)); ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a",
		two + "ALTER TABLE t ADD KEY f ((a + 1)); ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a",
		two + "ALTER TABLE t ADD CHECK (a > 0); ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a",
		parent + "ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a",
		parent + "ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a",
		"CREATE TABLE t (id INT, a INT, b INT) PARTITION BY HASH (a) PARTITIONS 2; ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a",
		"CREATE TABLE t (id INT, a INT, b INT) PARTITION BY HASH (a) PARTITIONS 2; ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a",
		"CREATE TABLE t (a INT, b INT, c INT, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2; ALTER TABLE t RENAME COLUMN b TO b; ALTER TABLE t RENAME COLUMN b TO z; ALTER TABLE t DROP COLUMN z; ALTER TABLE t REMOVE PARTITIONING",
		keyed + "ALTER TABLE t DROP COLUMN b; ALTER TABLE t ADD UNIQUE u (a); ALTER TABLE t REMOVE PARTITIONING",
		keyed + "ALTER TABLE t ADD UNIQUE u (a); ALTER TABLE t REMOVE PARTITIONING",
		keyed + "ALTER TABLE t DROP PRIMARY KEY; ALTER TABLE t REMOVE PARTITIONING",
		keyed + "ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (c); ALTER TABLE t ADD UNIQUE u (c); ALTER TABLE t REMOVE PARTITIONING",
		keyed + "ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (c), ADD UNIQUE u (a, b); ALTER TABLE t REMOVE PARTITIONING",
		keyed + "ALTER TABLE t RENAME COLUMN b TO z; CREATE UNIQUE INDEX u ON t (a, z); ALTER TABLE t REMOVE PARTITIONING",
		two + "ALTER TABLE t ADD s SET('s') BYTE, ADD KEY (s(1))",
		"CREATE TABLE t (a INT, b INT, PRIMARY KEY (a, b)) PARTITION BY KEY (b) PARTITIONS 2; ALTER TABLE t RENAME COLUMN b TO b",
		// An index a foreign key made gives way to one of its name for good.
		parent + "CREATE INDEX f ON t (a)",
		parent + "ALTER TABLE t ALTER INDEX f INVISIBLE; CREATE INDEX f ON t (a)",
		parent + "ALTER TABLE t DROP FOREIGN KEY f; CREATE INDEX f ON t (a)",
		parent + "ALTER TABLE t DROP FOREIGN KEY f; CREATE INDEX g ON t (a, b)",
		parent + "ALTER TABLE t RENAME INDEX f TO g; CREATE INDEX g ON t (a)",
		// What a view's query and a generated column may not be.
		two + "CREATE VIEW v AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN 1 FOLLOWING AND CURRENT ROW) AS n FROM t",
		two + "CREATE VIEW v AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN CURRENT ROW AND 1 PRECEDING) AS n FROM t",
		two + "CREATE VIEW v AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN 1 PRECEDING AND 2 PRECEDING) AS n FROM t",
		two + "ALTER TABLE t ADD ts TIMESTAMP NULL; CREATE VIEW v AS SELECT CAST(ts AT TIME ZONE 'utc' AS DATETIME) AS d FROM t",
		two + "ALTER TABLE t ADD ts TIMESTAMP NULL; CREATE VIEW v AS SELECT CAST(ts AT TIME ZONE 'UTC' AS DATETIME) AS d FROM t",
		two + "ALTER TABLE t MODIFY a INT AS (id + 1) VIRTUAL",
		two + "ALTER TABLE t MODIFY a INT AS (id + 1) STORED",
		// Foreign keys of other tables follow a parent's columns as they trade
		// names.
		swapped + "ALTER TABLE p RENAME COLUMN a TO b, RENAME COLUMN b TO a",
		swapped + "ALTER TABLE p RENAME COLUMN a TO b, RENAME COLUMN b TO a; ALTER TABLE t MODIFY x INT NOT NULL",
		swapped + "ALTER TABLE p CHANGE a b INT NOT NULL, CHANGE b a VARCHAR(10)",
		swapped + "ALTER TABLE p CHANGE a b BIGINT NOT NULL",
		swapped + "ALTER TABLE p RENAME COLUMN a TO c, RENAME COLUMN b TO a",
		"CREATE TABLE t (a INT PRIMARY KEY, b VARCHAR(10) UNIQUE, x INT, FOREIGN KEY (x) REFERENCES t (a)); ALTER TABLE t CHANGE a b INT NOT NULL, CHANGE b a VARCHAR(10)",
		// A temporary table hides a table or view of its name, and
		// RENAME TABLE does not see it.
		temp,
		temp + "DROP TABLE t",
		temp + "DROP TEMPORARY TABLE t",
		temp + "DROP TEMPORARY TABLE t; DROP TEMPORARY TABLE t",
		temp + "CREATE TABLE t (y INT)",
		temp + "CREATE TEMPORARY TABLE t (y INT)",
		temp + "CREATE TEMPORARY TABLE IF NOT EXISTS t (y INT)",
		temp + "ALTER TABLE t ADD COLUMN y INT, ADD KEY (x)",
		temp + "CREATE INDEX i ON t (x)",
		temp + "ALTER TABLE t RENAME TO w",
		temp + "ALTER TABLE t RENAME TO v; ALTER TABLE v RENAME TO t",
		temp + "RENAME TABLE t TO w; DROP TABLE t; RENAME TABLE w TO t",
		temp + "CREATE TEMPORARY TABLE v (x INT); DROP VIEW v; CREATE VIEW v AS SELECT 2 AS y",
		// A foreign key reads the tables a temporary one hides.
		"CREATE TABLE p (id INT PRIMARY KEY); CREATE TEMPORARY TABLE p (id TEXT); CREATE TABLE t (a INT, FOREIGN KEY (a) REFERENCES p (id))",
		parent + "CREATE TEMPORARY TABLE p (id TEXT); ALTER TABLE t MODIFY a INT NOT NULL",
		parent + "CREATE TEMPORARY TABLE p (id INT, z INT); ALTER TABLE p DROP COLUMN id; TRUNCATE TABLE p; DROP TABLE p",
		parent + "CREATE TEMPORARY TABLE p (id INT PRIMARY KEY); ALTER TABLE p DROP PRIMARY KEY; ALTER TABLE p RENAME TO q, RENAME COLUMN id TO i2",
		parent + "CREATE TEMPORARY TABLE p (id INT PRIMARY KEY); ALTER TABLE p MODIFY id TEXT, DROP PRIMARY KEY",
		other + "CREATE TABLE t (y INT); DROP TABLE t",
		other + "CREATE VIEW t AS SELECT 1 AS y",
		other + "RENAME TABLE u TO t; DROP TABLE t",
		other + "ALTER TABLE u RENAME TO t; DROP TABLE t",
		other + "CREATE TEMPORARY TABLE w LIKE u; ALTER TABLE w RENAME TO t",
		// A column's new definition brings its keys.
		two + "ALTER TABLE t MODIFY a INT PRIMARY KEY",
		two + "ALTER TABLE t DROP PRIMARY KEY, MODIFY a INT PRIMARY KEY",
		two + "ALTER TABLE t MODIFY a INT UNIQUE; ALTER TABLE t MODIFY a INT UNIQUE",
		two + "ALTER TABLE t CHANGE a z INT UNIQUE KEY",
		two + "ALTER TABLE t DROP PRIMARY KEY, MODIFY a INT PRIMARY KEY, MODIFY b INT PRIMARY KEY",
		two + "ALTER TABLE t DROP PRIMARY KEY, CHANGE a a INT PRIMARY KEY, ADD PRIMARY KEY (b)",
		parent + "ALTER TABLE t DROP INDEX f, MODIFY COLUMN a INT UNIQUE",
		// The names the server makes from a table's follow it.
		"CREATE TABLE p (id INT PRIMARY KEY); CREATE TABLE g (id INT PRIMARY KEY, a INT, CHECK (a > 0), FOREIGN KEY (a) REFERENCES p (id)); RENAME TABLE g TO t",
		"CREATE TABLE p (id INT PRIMARY KEY); CREATE TABLE g (id INT PRIMARY KEY, a INT, CHECK (a > 0), FOREIGN KEY (a) REFERENCES p (id)); ALTER TABLE g RENAME TO t",
		"CREATE TABLE p (id INT PRIMARY KEY); CREATE TABLE g (id INT PRIMARY KEY, a INT, CONSTRAINT g_ibfk_x FOREIGN KEY (a) REFERENCES p (id)); RENAME TABLE g TO t",
		"CREATE TABLE p (id INT PRIMARY KEY); CREATE TABLE g (id INT PRIMARY KEY, CONSTRAINT g_ibfk_1 CHECK (id > 0), CONSTRAINT g_chk_1 FOREIGN KEY (id) REFERENCES p (id)); RENAME TABLE g TO t",
		// MyISAM reads a foreign key and keeps none.
		"CREATE TABLE p (id INT PRIMARY KEY); CREATE TABLE t (a INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)) ENGINE = MyISAM; ALTER TABLE t DROP FOREIGN KEY f; ALTER TABLE t DROP FOREIGN KEY nosuch",
		"CREATE TABLE t (a INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id), CONSTRAINT f FOREIGN KEY (a) REFERENCES q (id)) ENGINE = MyISAM",
		"CREATE TABLE t (a INT) ENGINE = MyISAM; ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES nosuch (id)",
		"CREATE TABLE t (a INT, FOREIGN KEY (a) REFERENCES nosuch (id)) ENGINE = MyISAM",
		two + "SET SESSION innodb_strict_mode = 0; ALTER TABLE t ROW_FORMAT = FIXED; ALTER TABLE t ROW_FORMAT = COMPACT",
		two + "SET SESSION innodb_strict_mode = 0; ALTER TABLE t COMPRESSION = 'y'",
		two + "CREATE VIEW v AS SELECT ?",
		two + "ALTER TABLE t RENAME COLUMN id TO i2 PARTITION BY HASH (i2) PARTITIONS 2",
		two + "ALTER TABLE t ADD COLUMN c INT, DROP PRIMARY KEY, ADD PRIMARY KEY (c) PARTITION BY HASH (c) PARTITIONS 2",
		two + "CREATE VIEW v AS SELECT 1 AS x; RENAME TABLE v TO nosuch.v",
		// The whole of a fixed-width column is no prefix.
		"CREATE TABLE t (a TINYINT, b INT, c BIGINT, d DECIMAL(10,2), e DATETIME(3), f BIT(9), g YEAR, KEY (a(1)), KEY (b(4)), KEY (c(8)), KEY (d(5)), KEY (e(7)), KEY (f(2)), KEY (g(1))); ALTER TABLE t ADD KEY (b(3)); ALTER TABLE t ADD KEY (b(5)); ALTER TABLE t ADD h ENUM('x'), ADD KEY (h(1))",
		// What a refusal says.
		two + "ALTER TABLE t PARTITION BY RANGE (id); ALTER TABLE t PARTITION BY LIST COLUMNS (id); CREATE TABLE u (a INT) PARTITION BY LIST (a)",
		"CREATE TABLE t (a INT) PARTITION BY LIST (a) (PARTITION p0 VALUES IN (1)); ALTER TABLE t ADD PARTITION PARTITIONS 2; ALTER TABLE t COALESCE PARTITION 1",
		two + "ALTER TABLE t ADD c BIT(65); ALTER TABLE t ADD c BIT(4294967296); ALTER TABLE t ADD c INT(256); ALTER TABLE t ADD c INT(4294967296)",
		parent + "ALTER TABLE t ADD FOREIGN KEY g (b) REFERENCES p; ALTER TABLE t ADD CONSTRAINT h FOREIGN KEY g (b) REFERENCES p; CREATE TABLE u (a INT, FOREIGN KEY g (a) REFERENCES p)",
		parent + "DROP TABLE p; ALTER TABLE t ALTER CONSTRAINT f ENFORCED",
		two + "ALTER TABLE t CONVERT TO CHARACTER SET utf8mb4 COLLATE latin1_bin; ALTER TABLE t CONVERT TO CHARACTER SET DEFAULT COLLATE latin1_bin; ALTER TABLE t DEFAULT CHARACTER SET UTF8 COLLATE LATIN1_bin",
		two + "ALTER TABLE t ADD c CHAR(5) CHARACTER SET utf8 COLLATE latin1_bin; ALTER TABLE t MODIFY a CHAR(5) CHARACTER SET latin1 COLLATE utf8mb4_bin; CREATE TABLE u (a INT) CHARSET latin1 COLLATE utf8mb4_bin; CREATE TABLE u (a CHAR(5) CHARACTER SET latin1 COLLATE utf8mb4_bin)",
		two + "ALTER TABLE t ADD CONSTRAINT k CHECK (a < b); ALTER TABLE t RENAME COLUMN a TO z, DROP COLUMN b; ALTER TABLE t DROP COLUMN a, DROP COLUMN b; ALTER TABLE t RENAME COLUMN b TO y, RENAME COLUMN a TO z",
		two + "ALTER TABLE t ADD g DOUBLE AS (RAND() + NOW()); ALTER TABLE t ADD g DATETIME AS (CURRENT_TIMESTAMP); ALTER TABLE t ADD g TIME AS (CURRENT_TIME); ALTER TABLE t ADD g DATE AS (CURRENT_DATE()); ALTER TABLE t ADD g INT AS (position (a))",
		two + "ALTER TABLE t ADD g INT AS (@x + RAND()); ALTER TABLE t ADD g INT AS ((SELECT 1)); ALTER TABLE t ADD g INT AS (RAND() + (SELECT 1)); ALTER TABLE t ADD g INT AS ((SELECT RAND())); ALTER TABLE t ADD g INT DEFAULT (@x); ALTER TABLE t ADD g INT DEFAULT ((SELECT 1))",
		two + "ALTER TABLE t ADD g INT AS (a + 1); ALTER TABLE t DROP COLUMN a; ALTER TABLE t CHANGE a z INT; ALTER TABLE t DROP COLUMN a, ADD COLUMN a INT; ALTER TABLE t DROP COLUMN a, DROP COLUMN g",
		two + "ALTER TABLE t ADD g INT AS (a + 1), ADD h INT AS (g + 1); ALTER TABLE t DROP COLUMN g, MODIFY h INT; ALTER TABLE t DROP COLUMN g, DROP COLUMN h, DROP COLUMN a",
		two + "ALTER TABLE t ADD CHECK (a > 0), ALGORITHM = INSTANT; ALTER TABLE t ADD CHECK (a > 0), ALGORITHM = INPLACE; ALTER TABLE t ADD KEY (a), ALGORITHM = INSTANT",
		two + "ALTER TABLE t ADD s TEXT, ADD KEY (s); CREATE TABLE u (a INT, s BLOB, KEY (a, s)); CREATE TEMPORARY TABLE u (a INT) TABLESPACE innodb_file_per_table",
		two + "ALTER TABLE t ADD CONSTRAINT k CHECK (a > @x); ALTER TABLE t ADD CONSTRAINT k CHECK (a > (SELECT 1)); ALTER TABLE t ADD CONSTRAINT k CHECK (a > (SELECT RAND())); ALTER TABLE t ADD CONSTRAINT k CHECK (a > CURRENT_TIMESTAMP)",
		two + "CREATE TABLE u (a VARCHAR(20), CHECK (a <> '(select one)')); ALTER TABLE t ADD CHECK (other.f(a) > 0); ALTER TABLE t ADD g INT AS (other.f(a))",
		two + "CREATE TABLE u (a INT DEFAULT (?)); CREATE VIEW v AS\nSELECT a,\n? AS x FROM t WHERE a <> '" + strings.Repeat("x", 90) + "'",
		two + "CREATE VIEW v AS SELECT a FROM t WHERE nosuch = 1; CREATE VIEW v AS SELECT nosuch FROM t; CREATE VIEW v AS SELECT x.a FROM t x JOIN t y ON x.id = y.nosuch; CREATE VIEW v AS SELECT a FROM t WHERE a IN (SELECT nosuch FROM t)",
	} {
		t.Run(script, func(t *testing.T) {
			conn := testcontainer.OpenEmpty(t)
			ctx := context.Background()
			c := New()
			for _, setup := range []string{"CREATE DATABASE test", "USE test"} {
				simulationCatalogRefusal(t, c, setup)
			}
			for _, stmt := range strings.Split(script, "; ") {
				if stmt == "" {
					continue
				}
				_, err := conn.ExecContext(ctx, stmt)
				code, message := simulationEngineRefusal(t, stmt, err)
				got, gotMessage := simulationCatalogRefusal(t, c, stmt)
				if got != code || gotMessage != message {
					t.Fatalf("%s: catalog answers %d %q, mysql %d %q", stmt, got, gotMessage, code, message)
				}
			}
			var name, want string
			if err := conn.QueryRowContext(ctx, "SHOW CREATE TABLE t").Scan(&name, &want); err != nil {
				t.Fatal(err)
			}
			if got := c.ShowCreateTable("test", "t"); got != want {
				t.Errorf("catalog\n%s\nmysql\n%s", got, want)
			}
		})
	}

}
