package catalog

import (
	"fmt"
	"testing"
)

// TestIndexKeyCollations holds the collation a partitioned table's unique
// index compares a partition key column under to PostgreSQL 12.22's,
// 16.16's, 17.12's and 18.7's answers. A copy of an index that
// generateClonedIndexStmt makes, for CREATE TABLE PARTITION OF, ATTACH
// PARTITION, and from 17 CREATE INDEX itself, leaves out a key column's
// collation that is its type's default, so the partition's column's
// applies; before 17 CREATE INDEX copies its statement, COLLATE clauses and
// all. ComputeIndexAttrs takes a column under COLLATE clauses as the column,
// under the outermost clause.
func TestIndexKeyCollations(t *testing.T) {
	const setup = `CREATE TABLE p (b text COLLATE "C", k int) PARTITION BY LIST (k);
CREATE TABLE p2 (b text COLLATE "C") PARTITION BY LIST (b);
CREATE TABLE tt (b text, c text COLLATE "C", i int);
CREATE COLLATION nd (provider = icu, locale = 'und', deterministic = false);`
	const missing = CodeFeatureNotSupported
	tests := []struct {
		name, sql string
		codes     [4]string // 12, 16, 17, 18
	}{
		{"default collation before a partitioned partition", `CREATE UNIQUE INDEX ON p (k, b COLLATE "default"); CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b)`, [4]string{}},
		{"default collation after a partitioned partition", `CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b); CREATE UNIQUE INDEX ON p (k, b COLLATE "default")`, [4]string{missing, missing, "", ""}},
		{"default collation before ATTACH", `CREATE UNIQUE INDEX ON p (k, b COLLATE "default"); CREATE TABLE q (b text COLLATE "C", k int) PARTITION BY LIST (b); ALTER TABLE p ATTACH PARTITION q FOR VALUES IN (1)`, [4]string{}},
		{"qualified default collation", `CREATE UNIQUE INDEX ON p (k, b COLLATE pg_catalog."default"); CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b)`, [4]string{}},
		{"another collation before a partitioned partition", `CREATE UNIQUE INDEX ON p (k, b COLLATE "POSIX"); CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b)`, [4]string{missing, missing, missing, missing}},
		{"default collation against a default key", `CREATE UNIQUE INDEX ON p (k, b COLLATE "default"); CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b COLLATE "default")`, [4]string{missing, missing, missing, missing}},
		{"default key before the index", `CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b COLLATE "default"); CREATE UNIQUE INDEX ON p (k, b COLLATE "default")`, [4]string{"", "", missing, missing}},
		{"column under its own collation", `CREATE UNIQUE INDEX ON p2 ((b COLLATE "C"))`, [4]string{}},
		{"column under another collation", `CREATE UNIQUE INDEX ON p2 ((b COLLATE "POSIX"))`, [4]string{missing, missing, missing, missing}},
		{"column under the default collation", `CREATE UNIQUE INDEX ON p2 ((b COLLATE "default"))`, [4]string{missing, missing, missing, missing}},
		{"column under two clauses", `CREATE UNIQUE INDEX ON p2 (((b COLLATE "POSIX") COLLATE "C"))`, [4]string{}},
		{"element's clause over the column's", `CREATE UNIQUE INDEX ON p2 ((b COLLATE "C") COLLATE "POSIX")`, [4]string{missing, missing, missing, missing}},
		{"element's clause matching", `CREATE UNIQUE INDEX ON p2 ((b COLLATE "POSIX") COLLATE "C")`, [4]string{}},
		{"column under a clause with a class", `CREATE UNIQUE INDEX ON p2 ((b COLLATE "C") text_pattern_ops)`, [4]string{}},
		{"columns under clauses", `CREATE INDEX ix ON tt ((b COLLATE "C"), (c COLLATE "C"), (c COLLATE "POSIX"))`, [4]string{}},
		{"integer under a clause", `CREATE INDEX ix ON tt ((i COLLATE "C"))`, [4]string{CodeDatatypeMismatch, CodeDatatypeMismatch, CodeDatatypeMismatch, CodeDatatypeMismatch}},
		{"system column under a clause", `CREATE INDEX ix ON tt ((xmin COLLATE "C"))`, [4]string{CodeDatatypeMismatch, CodeDatatypeMismatch, CodeDatatypeMismatch, CodeDatatypeMismatch}},
		{"partition with a matching index", `CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b COLLATE "default"); CREATE UNIQUE INDEX ON q (k, b COLLATE "default"); CREATE UNIQUE INDEX ON p (k, b COLLATE "default")`, [4]string{}},
		{"partition without a matching index", `CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b COLLATE "default"); CREATE UNIQUE INDEX ON q (k, b COLLATE "default", b); CREATE UNIQUE INDEX ON p (k, b COLLATE "default")`, [4]string{"", "", missing, missing}},
		{"column under a clause and a cast to its type", `CREATE INDEX ix ON tt (((b COLLATE nd)::text) text_pattern_ops)`, [4]string{CodeFeatureNotSupported, CodeFeatureNotSupported, CodeFeatureNotSupported, CodeFeatureNotSupported}},
		{"partition key column under a clause and a cast", `CREATE UNIQUE INDEX ON p2 (((b COLLATE "C")::text))`, [4]string{}},
		{"partition key column under another clause and a cast", `CREATE UNIQUE INDEX ON p2 (((b COLLATE "POSIX")::text))`, [4]string{missing, missing, missing, missing}},
		{"the index's name before its copies' keys", `CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (b); CREATE TABLE pk (x int); CREATE UNIQUE INDEX pk ON p (k, b COLLATE "POSIX")`, [4]string{CodeDuplicateTable, CodeDuplicateTable, CodeDuplicateTable, CodeDuplicateTable}},
		{"LIKE copy of a default collation", `CREATE TABLE src (b text COLLATE "C"); CREATE UNIQUE INDEX ON src (b COLLATE "default"); CREATE TABLE lp (LIKE src INCLUDING INDEXES) PARTITION BY LIST (b)`, [4]string{}},
		{"LIKE copy of another collation", `CREATE TABLE src (b text COLLATE "C"); CREATE UNIQUE INDEX ON src (b COLLATE "POSIX"); CREATE TABLE lp (LIKE src INCLUDING INDEXES) PARTITION BY LIST (b)`, [4]string{missing, missing, missing, missing}},
		{"LIKE copy of a default collation against a default key", `CREATE TABLE src (b text COLLATE "C"); CREATE UNIQUE INDEX ON src (b COLLATE "default"); CREATE TABLE lp (LIKE src INCLUDING INDEXES) PARTITION BY LIST (b COLLATE "default")`, [4]string{missing, missing, missing, missing}},
		{"nondeterministic column's copy with a pattern class", `CREATE TABLE pn (b text COLLATE nd, k int) PARTITION BY LIST (k); CREATE INDEX ON pn (b COLLATE "default" text_pattern_ops); CREATE TABLE qn PARTITION OF pn FOR VALUES IN (1)`, [4]string{CodeFeatureNotSupported, CodeFeatureNotSupported, CodeFeatureNotSupported, CodeFeatureNotSupported}},
		{"nondeterministic column's copy made by CREATE INDEX", `CREATE TABLE pn (b text COLLATE nd, k int) PARTITION BY LIST (k); CREATE TABLE qn PARTITION OF pn FOR VALUES IN (1); CREATE INDEX ON pn (b COLLATE "default" text_pattern_ops)`, [4]string{"", "", CodeFeatureNotSupported, CodeFeatureNotSupported}},
		{"nondeterministic column's copy made by ATTACH", `CREATE TABLE pn (b text COLLATE nd, k int) PARTITION BY LIST (k); CREATE INDEX ON pn (b COLLATE "default" text_pattern_ops); CREATE TABLE qn (b text COLLATE nd, k int); ALTER TABLE pn ATTACH PARTITION qn FOR VALUES IN (1)`, [4]string{CodeFeatureNotSupported, CodeFeatureNotSupported, CodeFeatureNotSupported, CodeFeatureNotSupported}},
		{"nondeterministic column's LIKE copy", `CREATE TABLE src (b text COLLATE nd); CREATE INDEX ON src (b COLLATE "default" text_pattern_ops); CREATE TABLE l (LIKE src INCLUDING INDEXES)`, [4]string{CodeFeatureNotSupported, CodeFeatureNotSupported, CodeFeatureNotSupported, CodeFeatureNotSupported}},
		{"nondeterministic column's copy with a hash pattern class", `CREATE TABLE pn (b text COLLATE nd, k int) PARTITION BY LIST (k); CREATE INDEX ON pn USING hash (b COLLATE "default" text_pattern_ops); CREATE TABLE qn PARTITION OF pn FOR VALUES IN (1)`, [4]string{}},
		{"partition with a matching index calling a function", `CREATE TABLE pn (b text COLLATE nd, k int) PARTITION BY LIST (k); CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT $1'; CREATE TABLE qn PARTITION OF pn FOR VALUES IN (1); CREATE INDEX ON qn (b COLLATE "default" text_pattern_ops) WHERE f(k) > 0; CREATE INDEX ON pn (b COLLATE "default" text_pattern_ops) WHERE f(k) > 0`, [4]string{}},
		{"partition with an index calling a function otherwise", `CREATE TABLE pn (b text COLLATE nd, k int) PARTITION BY LIST (k); CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT $1'; CREATE TABLE qn PARTITION OF pn FOR VALUES IN (1); CREATE INDEX ON qn (b COLLATE "default" text_pattern_ops) WHERE f(k) > 1; CREATE INDEX ON pn (b COLLATE "default" text_pattern_ops) WHERE f(k) > 0`, [4]string{"", "", CodeFeatureNotSupported, CodeFeatureNotSupported}},
		{"copy on a grandchild", `CREATE TABLE q PARTITION OF p FOR VALUES IN (1) PARTITION BY LIST (k); CREATE TABLE r PARTITION OF q FOR VALUES IN (1) PARTITION BY LIST (b); CREATE UNIQUE INDEX ON p (k, b COLLATE "default")`, [4]string{missing, missing, "", ""}},
	}
	for _, tt := range tests {
		for i, v := range []Version{PG12, PG16, PG17, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if tt.codes[i] == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, tt.codes[i])
			})
		}
	}
}
