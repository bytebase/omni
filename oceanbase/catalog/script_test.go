package catalog

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// TestScriptsMatchOceanBase runs scripts whose statements, or the clauses of
// one, meet each other's effects on the pinned server and in the catalog: both
// refuse the same statements with the same code and message, and leave the same
// tables and views.
func TestScriptsMatchOceanBase(t *testing.T) {
	const (
		abc    = "CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b)); "
		parent = "CREATE TABLE p (id INT PRIMARY KEY, u INT); CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, KEY i (a), CONSTRAINT ck CHECK (b > 0), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)); "
		reads  = "CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, g INT AS (a + 1), KEY f ((b + 1))); "
	)
	for i, script := range []string{
		// A rename gives up its name at once, and a drop keeps it to the end.
		abc + "ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a",
		abc + "ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO c, RENAME COLUMN c TO a",
		abc + "ALTER TABLE t CHANGE a b INT, CHANGE b a VARCHAR(10); ALTER TABLE t ADD a INT, CHANGE a x VARCHAR(10); ALTER TABLE t ADD y INT AFTER x, RENAME COLUMN x TO z",
		abc + "ALTER TABLE t DROP a, ADD a INT; ALTER TABLE t DROP a, RENAME COLUMN b TO a; ALTER TABLE t DROP a, ADD y INT AFTER a; ALTER TABLE t DROP b, MODIFY b INT; ALTER TABLE t DROP c, MODIFY y BIGINT AFTER c",
		abc + "ALTER TABLE t ADD KEY i (c), RENAME KEY i TO k; ALTER TABLE t RENAME KEY i TO k, ADD KEY i (a); ALTER TABLE t RENAME KEY i TO j; ALTER TABLE t ADD KEY (b), ADD KEY (b)",
		// A column is named as the table has it, and once.
		abc + "ALTER TABLE t ADD x INT, MODIFY x BIGINT; ALTER TABLE t ADD x INT, DROP x; ALTER TABLE t CHANGE a x INT, DROP x; ALTER TABLE t MODIFY a BIGINT, CHANGE a x INT; ALTER TABLE t ALTER a SET DEFAULT 1, MODIFY a BIGINT; ALTER TABLE t RENAME COLUMN a TO x, ALTER x SET DEFAULT 1; ALTER TABLE t DROP x, MODIFY x INT; ALTER TABLE t DROP a, CHANGE a x INT; ALTER TABLE t DROP c, DROP c",
		abc + "ALTER TABLE t ADD KEY k (a), DROP KEY k; ALTER TABLE t RENAME KEY i TO k, RENAME KEY k TO i; ALTER TABLE t DROP KEY i, ADD KEY i (c); ALTER TABLE t ADD UNIQUE k (c), DROP KEY j; ALTER TABLE t DROP KEY nosuch, ADD KEY k (a)",
		// A column beside itself stays where it is.
		abc + "ALTER TABLE t MODIFY a INT AFTER a; ALTER TABLE t CHANGE a x INT AFTER a; ALTER TABLE t CHANGE x a INT BEFORE a; ALTER TABLE t MODIFY a INT AFTER c; ALTER TABLE t MODIFY a INT AFTER nosuch; ALTER TABLE t ADD z INT AFTER z",
		// Keys come last.
		abc + "ALTER TABLE t ADD KEY k (b(30)), MODIFY b VARCHAR(40); ALTER TABLE t ADD KEY k2 (b(8)), MODIFY b VARCHAR(5); ALTER TABLE t ADD KEY k3 (x), ADD x INT; ALTER TABLE t ADD KEY k4 (x(5)), ADD y INT; ALTER TABLE t ADD KEY k5 ((y + 1)), ADD y INT",
		// What stands alone.
		parent + "ALTER TABLE t ADD CHECK (a > 0), ADD x INT; ALTER TABLE t ADD x INT CHECK (x > 0), ADD y INT; ALTER TABLE t ADD x INT REFERENCES p (id) CHECK (nosuch > 0), ADD y INT; ALTER TABLE t ALTER CHECK ck NOT ENFORCED, COMMENT 'x'; ALTER TABLE t DROP CHECK ck, ADD z INT",
		parent + "ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id), ADD x INT; ALTER TABLE t ADD FOREIGN KEY (x) REFERENCES p (id), ADD x INT; ALTER TABLE t DROP FOREIGN KEY f, ADD FOREIGN KEY (a) REFERENCES p (id); ALTER TABLE t COMMENT 'x', ADD FOREIGN KEY (b) REFERENCES p (id); ALTER TABLE t DROP FOREIGN KEY f, DROP FOREIGN KEY f",
		parent + "ALTER TABLE t ADD CONSTRAINT g FOREIGN KEY (b) REFERENCES p (id), LOCK = NONE, MAX_ROWS 5; ALTER TABLE t DROP PRIMARY KEY, ADD x INT; ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (b), ADD x INT; ALTER TABLE t ADD x INT, ADD PRIMARY KEY (b); ALTER TABLE t ADD PRIMARY KEY (b), DROP PRIMARY KEY, ALGORITHM = INPLACE",
		// The index a foreign key rests on.
		parent + "ALTER TABLE t DROP KEY i; ALTER TABLE t ALTER INDEX i INVISIBLE; DROP INDEX i ON t; ALTER TABLE t ADD KEY i2 (a), ADD KEY i3 (a, b); ALTER TABLE t DROP KEY i3; ALTER TABLE t DROP KEY i; ALTER TABLE t DROP KEY i2; ALTER TABLE t DROP FOREIGN KEY f; ALTER TABLE t DROP KEY i2",
		// A column others read is changed, not renamed or dropped.
		reads + "ALTER TABLE t RENAME COLUMN a TO z; ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a; ALTER TABLE t RENAME COLUMN b TO z; ALTER TABLE t DROP b; ALTER TABLE t DROP a; ALTER TABLE t DROP a, DROP g; ALTER TABLE t MODIFY b BIGINT",
		"CREATE TABLE t (a INT, b INT, c INT, PRIMARY KEY (a, b)) PARTITION BY KEY (a, b) PARTITIONS 2; ALTER TABLE t RENAME COLUMN b TO z; ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a; ALTER TABLE t DROP b; ALTER TABLE t CHANGE b z INT; ALTER TABLE t MODIFY z INT DEFAULT 3",
		"CREATE TABLE t (a INT, b INT, c INT, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2; ALTER TABLE t RENAME COLUMN b TO z",
		abc + "ALTER TABLE t PARTITION BY HASH (id) PARTITIONS 2, ADD UNIQUE (a), RENAME KEY i TO k; ALTER TABLE t DROP KEY i",
		// Names declared twice, and keys on what cannot be one.
		"CREATE TABLE p (id INT PRIMARY KEY); CREATE TABLE t (a INT PRIMARY KEY, b INT, PRIMARY KEY (b)); CREATE TABLE t (a INT, KEY `PRIMARY` (a)); CREATE TABLE t (a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id), CONSTRAINT F FOREIGN KEY (b) REFERENCES p (id)); CREATE TABLE t (a INT, KEY k (a), KEY K (a)); CREATE TABLE t (a TEXT, KEY (a)); CREATE TABLE t (a INT, b TEXT); CREATE INDEX k ON t (b)",
		"CREATE TABLE t (a INT, b INT AS (RAND()) VIRTUAL); CREATE TABLE t (a INT AUTO_INCREMENT, b INT AUTO_INCREMENT, KEY (a), KEY (b)); CREATE TABLE t (a INT); ALTER TABLE t ADD g DATETIME AS (NOW())",
		// Each assignment of a SET has a scope of its own.
		"CREATE TABLE p (id INT PRIMARY KEY); SET GLOBAL foreign_key_checks = 0; CREATE TABLE t (a INT, FOREIGN KEY (a) REFERENCES nosuch (id)); SET GLOBAL foreign_key_checks = 1, foreign_key_checks = 0; CREATE TABLE t (a INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES nosuch (id)); SET foreign_key_checks = 1",
		// The clause and the column a query's 1054 names.
		"CREATE TABLE t (a INT, b INT); CREATE VIEW v AS SELECT x.a FROM t; CREATE VIEW v AS SELECT t.x FROM t; CREATE VIEW v AS SELECT x.a; CREATE VIEW v AS SELECT a FROM t WHERE x = 1; CREATE VIEW v AS SELECT a FROM t WHERE x.b = 1; CREATE VIEW v AS SELECT t.a FROM t JOIN t y ON t.a = y.x; CREATE VIEW v AS SELECT a FROM t GROUP BY x; CREATE VIEW v AS SELECT a FROM t GROUP BY a HAVING x > 1; CREATE VIEW v AS SELECT a FROM t ORDER BY x; CREATE VIEW v AS SELECT a FROM t WHERE b = 1",
		// A key takes no name the table has, even one another rename frees.
		abc + "ALTER TABLE t RENAME KEY i TO j, RENAME KEY j TO i; ALTER TABLE t RENAME KEY i TO j, RENAME KEY j TO k; ALTER TABLE t RENAME KEY i TO k, ADD KEY i (c); ALTER TABLE t ADD KEY j (c), RENAME KEY j TO m; ALTER TABLE t RENAME KEY k TO K",
		// CONVERT TO leaves the keys as they are.
		abc + "ALTER TABLE t ADD KEY k (a(1)), CONVERT TO CHARACTER SET gbk; ALTER TABLE t CONVERT TO CHARACTER SET utf8mb4, DROP KEY i, RENAME KEY j TO k; ALTER TABLE t DROP KEY i; ALTER TABLE t ADD KEY k (c), DEFAULT CHARACTER SET gbk",
	} {
		t.Run(script, func(t *testing.T) {
			ctx := context.Background()
			db, c, name := engineDatabase(t, fmt.Sprintf("scripts_%02d", i))
			for _, stmt := range strings.Split(script, "; ") {
				if stmt == "" {
					continue
				}
				_, err := db.ExecContext(ctx, stmt)
				code, _, message := simulationCauseEngineRefusal(t, stmt, err)
				got, _, gotMessage := simulationCauseCatalogRefusal(t, c, stmt)
				if got != code || gotMessage != message {
					t.Errorf("%s:\ncatalog   %d %q\noceanbase %d %q", stmt, got, gotMessage, code, message)
				}
			}
			forms, err := simulationForms(ctx, db)
			if err != nil {
				t.Fatal(err)
			}
			if same := storesForms(name, c, forms); !same.Same {
				t.Error(same.Why)
			}
		})
	}
}
