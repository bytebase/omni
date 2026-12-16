package catalog

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/mysql/internal/testcontainer"
)

// TestScriptsMatchMySQL runs scripts whose statements meet each other's
// effects on mysql:8.0.46 and in the catalog: both refuse the same statement
// with the same code, or leave the same table t.
func TestScriptsMatchMySQL(t *testing.T) {
	const (
		abc    = "CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c)); "
		two    = "CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT); "
		temp   = "CREATE TABLE t (id INT PRIMARY KEY); CREATE VIEW v AS SELECT 1 AS x; CREATE TEMPORARY TABLE t (x INT); "
		other  = "CREATE TABLE u (z INT); CREATE TEMPORARY TABLE t (x INT); "
		parent = "CREATE TABLE p (id INT PRIMARY KEY); CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)); "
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
		other + "CREATE TABLE t (y INT); DROP TABLE t",
		other + "CREATE VIEW t AS SELECT 1 AS y",
		other + "RENAME TABLE u TO t; DROP TABLE t",
		other + "ALTER TABLE u RENAME TO t; DROP TABLE t",
		other + "CREATE TEMPORARY TABLE w LIKE u; ALTER TABLE w RENAME TO t",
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
				if got != code {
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
