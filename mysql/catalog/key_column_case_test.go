package catalog

import (
	"strings"
	"testing"
)

// TestKeyColumnCase holds the names of the columns a key lists to what
// mysql:8.0.46 showed for the same statements: each key part, foreign key
// column and partitioning expression names the column as the table spells
// it, whatever the statement's case, and so does the index name taken from
// the first column. A partitioning column list and a CHECK clause keep the
// statement's names.
func TestKeyColumnCase(t *testing.T) {
	c := New()
	mustExec(t, c, `CREATE DATABASE rel; USE rel;
		CREATE TABLE p (a INT PRIMARY KEY, Bc INT, UNIQUE KEY uk (Bc));
		CREATE TABLE c1 (x INT, y INT, KEY (X), FOREIGN KEY (X) REFERENCES p (A), CONSTRAINT f2 FOREIGN KEY (Y) REFERENCES p (bC));
		ALTER TABLE c1 ADD COLUMN z INT, ADD CONSTRAINT f3 FOREIGN KEY (Z) REFERENCES p (A);
		CREATE TABLE k1 (a INT NOT NULL, b VARCHAR(10), c TEXT, g POINT NOT NULL SRID 0,
			PRIMARY KEY (A), UNIQUE (B), KEY (B(3)), FULLTEXT (C), SPATIAL (G), KEY kd (B DESC));
		CREATE TABLE kx (a INT, b INT, KEY kx ((A + B)));
		CREATE TABLE ph (a INT, b INT) PARTITION BY HASH (A + B) PARTITIONS 2;
		CREATE TABLE pk (a INT, b INT) PARTITION BY KEY (A, B) PARTITIONS 2;
		CREATE TABLE prc (a INT, b INT) PARTITION BY RANGE COLUMNS (A, B) (PARTITION p0 VALUES LESS THAN (1, 1), PARTITION p1 VALUES LESS THAN (MAXVALUE, MAXVALUE));
		CREATE TABLE psh (a INT, b INT) PARTITION BY RANGE (A) SUBPARTITION BY HASH (B) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (10));
		CREATE TABLE a1 (a INT NOT NULL, b INT);
		ALTER TABLE a1 ADD PRIMARY KEY (A), ADD UNIQUE KEY (B), ADD INDEX ((A * 2));
		CREATE INDEX ci ON a1 (B);
		CREATE TABLE g1 (a INT, CHECK (A > 0));`)
	for table, want := range map[string][]string{
		"c1": {"  KEY `x` (`x`),", "  KEY `f2` (`y`),", "  KEY `f3` (`z`),",
			"  CONSTRAINT `c1_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`a`),",
			"  CONSTRAINT `f2` FOREIGN KEY (`y`) REFERENCES `p` (`Bc`),",
			"  CONSTRAINT `f3` FOREIGN KEY (`z`) REFERENCES `p` (`a`)"},
		"k1": {"  PRIMARY KEY (`a`),", "  UNIQUE KEY `b` (`b`),", "  KEY `b_2` (`b`(3)),", "  SPATIAL KEY `g` (`g`),",
			"  KEY `kd` (`b` DESC),", "  FULLTEXT KEY `c` (`c`)"},
		"kx":  {"  KEY `kx` (((`a` + `b`)))"},
		"ph":  {"/*!50100 PARTITION BY HASH ((`a` + `b`))"},
		"pk":  {"/*!50100 PARTITION BY KEY (A,B)"},
		"prc": {"/*!50500 PARTITION BY RANGE  COLUMNS(A,B)"},
		"psh": {"/*!50100 PARTITION BY RANGE (`a`)", "SUBPARTITION BY HASH (`b`)"},
		"a1":  {"  PRIMARY KEY (`a`),", "  UNIQUE KEY `b` (`b`),", "  KEY `ci` (`b`),", "  KEY `functional_index` (((`a` * 2)))"},
		"g1":  {"  CONSTRAINT `g1_chk_1` CHECK ((`A` > 0))"},
	} {
		text := c.ShowCreateTable("rel", table)
		lines := strings.Split(text, "\n")
		for _, w := range want {
			found := false
			for _, l := range lines {
				if l == w {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s: no line %q in\n%s", table, w, text)
			}
		}
	}

	// information_schema keeps a partitioning expression and a functional
	// key part as the statement wrote them: PARTITION_EXPRESSION and
	// STATISTICS.EXPRESSION are (`A` + `B`) on mysql:8.0.46.
	rel := c.GetDatabase("rel")
	if got := rel.GetTable("ph").Partitioning.Expr; got != "(`A` + `B`)" {
		t.Errorf("ph: Partitioning.Expr = %q, want the statement's (`A` + `B`)", got)
	}
	if got := rel.GetTable("kx").Indexes[0].Columns[0].Expr; got != "(`A` + `B`)" {
		t.Errorf("kx: key part Expr = %q, want the statement's (`A` + `B`)", got)
	}
}
