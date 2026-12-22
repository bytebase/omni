package catalog

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	pgparser "github.com/bytebase/omni/pg/parser"
)

// TestPartitionBounds holds partition bounds and the partition commands'
// targets to PostgreSQL 12.22's and 18.7's answers (and the DDL corpus's,
// the ctp.partition_of, at.attach_partition and at.attach_index_partition
// rows): a bound is transformed to the key's type and checked against the
// partitions beside it, and ATTACH and DETACH PARTITION refuse a relation of
// the wrong kind as each release refuses it.
func TestPartitionBounds(t *testing.T) {
	const setup = `CREATE TABLE r (a int, b text, k int) PARTITION BY RANGE (k);
CREATE TABLE r1 PARTITION OF r FOR VALUES FROM (0) TO (100);
CREATE TABLE l (a int, b text COLLATE "C", k int) PARTITION BY LIST (b);
CREATE TABLE l1 PARTITION OF l FOR VALUES IN ('x', NULL);
CREATE TABLE h (a int, k int) PARTITION BY HASH (k);
CREATE TABLE h1 PARTITION OF h FOR VALUES WITH (MODULUS 4, REMAINDER 0);
CREATE TABLE tr (a int, b text COLLATE "C") PARTITION BY RANGE (b);
CREATE TABLE tr1 PARTITION OF tr FOR VALUES FROM ('a') TO ('m');
CREATE TABLE dr (d date) PARTITION BY RANGE (d);
CREATE TABLE dr1 PARTITION OF dr FOR VALUES FROM ('2020-01-01') TO ('2021-01-01');
CREATE TABLE nr (n numeric) PARTITION BY RANGE (n);
CREATE TABLE nr1 PARTITION OF nr FOR VALUES FROM (1.5) TO (2.5);
CREATE TABLE nk (n numeric(3,1)) PARTITION BY RANGE (n);
CREATE TABLE nk1 PARTITION OF nk FOR VALUES FROM (1.0) TO (1.6);
CREATE TABLE vk (v varchar(3) COLLATE "C") PARTITION BY RANGE (v);
CREATE TABLE vk1 PARTITION OF vk FOR VALUES FROM ('a') TO ('abc  ');
CREATE TABLE bl (b bool) PARTITION BY LIST (b);
CREATE TABLE bl1 PARTITION OF bl FOR VALUES IN (true);
CREATE TABLE ck (b text COLLATE "C") PARTITION BY LIST (b COLLATE "POSIX");
CREATE TABLE ck1 PARTITION OF ck FOR VALUES IN ('x');
CREATE TABLE pt (k text) PARTITION BY LIST (k);
CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN ('now');
CREATE TABLE pn (k numeric) PARTITION BY LIST (k);
CREATE TABLE pn1 PARTITION OF pn FOR VALUES IN (1.234::numeric(3,1));
CREATE TABLE pe (k int) PARTITION BY LIST ((k + 1));
CREATE TABLE pe1 PARTITION OF pe FOR VALUES IN (NULL, 1);
CREATE TABLE pr (k int) PARTITION BY RANGE ((k + 1));`
	const ok = "ok"
	tests := []struct {
		name, sql string
		// pg18 and pg12 are each release's SQLSTATE, or ok.
		pg18, pg12 string
	}{
		{name: "adjacent range", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (100) TO (200)", pg18: ok, pg12: ok},
		{name: "range overlapping at its edge", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (99) TO (200)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "bigint bound of an int key", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (50::bigint) TO (150)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "text bound of an int key", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM ('  50') TO (150)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "MINVALUE past the first lower bound", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (MINVALUE) TO (1)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "MINVALUE up to the first lower bound", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (MINVALUE) TO (0)", pg18: ok, pg12: ok},
		{name: "list NULL twice", sql: "CREATE TABLE l2 PARTITION OF l FOR VALUES IN (NULL)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "list value twice", sql: "CREATE TABLE l2 PARTITION OF l FOR VALUES IN ('y', 'x')", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "list value differing in case", sql: "CREATE TABLE l2 PARTITION OF l FOR VALUES IN ('X')", pg18: ok, pg12: ok},
		{name: "text range overlapping under C", sql: "CREATE TABLE tr2 PARTITION OF tr FOR VALUES FROM ('l') TO ('z')", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "text range adjacent under C", sql: "CREATE TABLE tr2 PARTITION OF tr FOR VALUES FROM ('m') TO ('z')", pg18: ok, pg12: ok},
		{name: "date range overlapping", sql: "CREATE TABLE dr2 PARTITION OF dr FOR VALUES FROM ('2020-12-31') TO ('2022-01-01')", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "integer bound of a numeric key overlapping", sql: "CREATE TABLE nr2 PARTITION OF nr FOR VALUES FROM (2) TO (3)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "numeric range adjacent", sql: "CREATE TABLE nr2 PARTITION OF nr FOR VALUES FROM (2.5) TO (3)", pg18: ok, pg12: ok},
		{name: "bound rounded by the key's typmod", sql: "CREATE TABLE nk2 PARTITION OF nk FOR VALUES FROM (1.55) TO (2)", pg18: ok, pg12: ok},
		{name: "bound truncated by the key's typmod", sql: "CREATE TABLE vk2 PARTITION OF vk FOR VALUES FROM ('abc') TO ('z')", pg18: ok, pg12: ok},
		{name: "integer key rounding a numeric bound", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (-50) TO (0.4)", pg18: ok, pg12: ok},
		{name: "boolean list value twice", sql: "CREATE TABLE bl2 PARTITION OF bl FOR VALUES IN ('t')", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "text value of an int key", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM ('99'::text) TO (200)", pg18: CodeDatatypeMismatch, pg12: CodeDatatypeMismatch},
		{name: "hash remainder taken by a larger modulus", sql: "CREATE TABLE h2 PARTITION OF h FOR VALUES WITH (MODULUS 2, REMAINDER 0)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "hash remainder free", sql: "CREATE TABLE h2 PARTITION OF h FOR VALUES WITH (MODULUS 8, REMAINDER 1)", pg18: ok, pg12: ok},
		{name: "hash modulus not a factor", sql: "CREATE TABLE h2 PARTITION OF h FOR VALUES WITH (MODULUS 6, REMAINDER 1)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "hash bound without a remainder", sql: "CREATE TABLE h2 PARTITION OF h FOR VALUES WITH (MODULUS 4)", pg18: CodeSyntaxError, pg12: CodeSyntaxError},
		{name: "hash bound without a modulus", sql: "CREATE TABLE h2 (a int, k int); ALTER TABLE h ATTACH PARTITION h2 FOR VALUES WITH (REMAINDER 1)", pg18: CodeSyntaxError, pg12: CodeSyntaxError},
		{name: "hash modulus given twice", sql: "CREATE TABLE h2 PARTITION OF h FOR VALUES WITH (MODULUS 4, MODULUS 4, REMAINDER 1)", pg18: CodeDuplicateObject, pg12: CodeDuplicateObject},
		{name: "random() inside a partition", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (random()) TO (200)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "empty range", sql: "CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (MAXVALUE) TO (MINVALUE)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "minvalue in a list is a column", sql: "CREATE TABLE l2 PARTITION OF l FOR VALUES IN (minvalue)", pg18: CodeFeatureNotSupported, pg12: CodeFeatureNotSupported},
		{name: "second default", sql: "CREATE TABLE r2 PARTITION OF r DEFAULT; CREATE TABLE r3 PARTITION OF r DEFAULT", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "bound collation other than the key's", sql: `CREATE TABLE l2 PARTITION OF l FOR VALUES IN ('z' COLLATE "POSIX")`, pg18: ok, pg12: CodeDatatypeMismatch},
		{name: "bound collation of the key", sql: `CREATE TABLE l2 PARTITION OF l FOR VALUES IN ('z' COLLATE "C")`, pg18: ok, pg12: ok},
		{name: "bound collation of the key's own COLLATE", sql: `CREATE TABLE ck2 PARTITION OF ck FOR VALUES IN ('z' COLLATE "POSIX")`, pg18: ok, pg12: ok},
		{name: "bound collation of the column under a key COLLATE", sql: `CREATE TABLE ck2 PARTITION OF ck FOR VALUES IN ('z' COLLATE "C")`, pg18: ok, pg12: CodeDatatypeMismatch},
		{name: "list value twice under a key COLLATE", sql: "CREATE TABLE ck2 PARTITION OF ck FOR VALUES IN ('x')", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "text 'now' twice", sql: "CREATE TABLE pt2 PARTITION OF pt FOR VALUES IN ('now')", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "value beside one a typmod cast rounded", sql: "CREATE TABLE pn2 PARTITION OF pn FOR VALUES IN (1.234)", pg18: ok, pg12: ok},
		{name: "expression key NULL twice", sql: "CREATE TABLE pe2 PARTITION OF pe FOR VALUES IN (NULL)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "expression key literal twice", sql: "CREATE TABLE pe2 PARTITION OF pe FOR VALUES IN ('1')", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "expression key other literal", sql: "CREATE TABLE pe2 PARTITION OF pe FOR VALUES IN (2)", pg18: ok, pg12: ok},
		{name: "expression key NULL in a range", sql: "CREATE TABLE pr1 PARTITION OF pr FOR VALUES FROM (NULL) TO (5)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "expression key empty range", sql: "CREATE TABLE pr1 PARTITION OF pr FOR VALUES FROM (5) TO (5)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "bound on a partitioned index", sql: "CREATE INDEX pi ON ONLY r (a); ALTER TABLE pi ATTACH PARTITION r1 FOR VALUES FROM (1) TO (2)", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "detach from a plain index", sql: "CREATE TABLE p (a int); CREATE INDEX pli ON p (a); ALTER TABLE pli DETACH PARTITION p", pg18: CodeWrongObjectType, pg12: CodeInvalidObjectDefinition},
		{name: "attach a partition's index", sql: "CREATE INDEX pi ON ONLY r (a); CREATE INDEX r1a ON r1 (a); ALTER INDEX pi ATTACH PARTITION r1a; ALTER INDEX pi ATTACH PARTITION r1a", pg18: ok, pg12: ok},
		{name: "attach an index attached elsewhere", sql: "CREATE INDEX pi ON ONLY r (a); CREATE INDEX pi2 ON ONLY r (a); CREATE INDEX r1a ON r1 (a); ALTER INDEX pi2 ATTACH PARTITION r1a; ALTER INDEX pi ATTACH PARTITION r1a", pg18: CodeObjectNotInPrerequisiteState, pg12: CodeObjectNotInPrerequisiteState},
		{name: "attach a second index of one partition", sql: "CREATE INDEX pi ON ONLY r (a); CREATE INDEX r1a ON r1 (a); CREATE INDEX r1a2 ON r1 (a); ALTER INDEX pi ATTACH PARTITION r1a; ALTER INDEX pi ATTACH PARTITION r1a2", pg18: CodeObjectNotInPrerequisiteState, pg12: CodeObjectNotInPrerequisiteState},
		{name: "attach an index of another table", sql: "CREATE INDEX pi ON ONLY r (a); CREATE TABLE p (a int); CREATE INDEX pa ON p (a); ALTER INDEX pi ATTACH PARTITION pa", pg18: CodeObjectNotInPrerequisiteState, pg12: CodeObjectNotInPrerequisiteState},
		{name: "attach an index on other columns", sql: "CREATE INDEX pi ON ONLY r (a); CREATE INDEX r1b ON r1 (b); ALTER INDEX pi ATTACH PARTITION r1b", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
		{name: "attach a table as an index", sql: "CREATE INDEX pi ON ONLY r (a); ALTER INDEX pi ATTACH PARTITION r1", pg18: CodeInvalidObjectDefinition, pg12: CodeInvalidObjectDefinition},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				want := tt.pg18
				if v == PG12 {
					want = tt.pg12
				}
				err := execSQLErr(c, tt.sql)
				if want == ok {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				if got := sqlstate(err); got != want {
					t.Fatalf("got %s (%v), want %s", got, err, want)
				}
			})
		}
	}

	// A hash remainder is refused for the partition PostgreSQL meets first.
	t.Run("hash overlap names the partition met first", func(t *testing.T) {
		const hashSetup = `CREATE TABLE hh (a int, k int) PARTITION BY HASH (k);
CREATE TABLE hh1 PARTITION OF hh FOR VALUES WITH (MODULUS 4, REMAINDER 0);
CREATE TABLE hh8b PARTITION OF hh FOR VALUES WITH (MODULUS 8, REMAINDER 5);
CREATE TABLE hh8a PARTITION OF hh FOR VALUES WITH (MODULUS 8, REMAINDER 1);`
		for _, tt := range []struct{ sql, with string }{
			{"CREATE TABLE hh2 PARTITION OF hh FOR VALUES WITH (MODULUS 2, REMAINDER 1)", "hh8a"},
			{"CREATE TABLE hh2 PARTITION OF hh FOR VALUES WITH (MODULUS 16, REMAINDER 13)", "hh8b"},
			{"CREATE TABLE hh2 PARTITION OF hh FOR VALUES WITH (MODULUS 16, REMAINDER 3)", ""},
		} {
			for _, v := range []Version{PG12, PG18} {
				c := NewWithVersion(v)
				execSQL(t, c, hashSetup)
				err := execSQLErr(c, tt.sql)
				if tt.with == "" {
					if err != nil {
						t.Fatalf("%d %s: %v", v, tt.sql, err)
					}
					continue
				}
				assertCode(t, err, CodeInvalidObjectDefinition)
				if want := fmt.Sprintf("would overlap partition %q", tt.with); !strings.Contains(err.Error(), want) {
					t.Errorf("%d %s: %v, want %s", v, tt.sql, err, want)
				}
			}
		}
	})
}

// sqlstate is the SQLSTATE err carries, from the catalog or the parser.
func sqlstate(err error) string {
	var parseErr *pgparser.ParseError
	if errors.As(err, &parseErr) {
		if parseErr.Code == "" {
			return CodeSyntaxError
		}
		return parseErr.Code
	}
	var catalogErr *Error
	if errors.As(err, &catalogErr) {
		return catalogErr.Code
	}
	return ""
}

// TestOidPartitionBounds holds bounds of an oid key to PostgreSQL 12.22's
// and 18.7's answers: oidin reads a minus sign as strtoul does, so '-1' is
// 4294967295, the greatest oid, and '-2147483648' is 2147483648.
func TestOidPartitionBounds(t *testing.T) {
	const setup = `CREATE TABLE o (k oid) PARTITION BY RANGE (k);
CREATE TABLE l (k oid) PARTITION BY LIST (k);`
	tests := []struct {
		name, sql string
		code      string // the SQLSTATE of both releases, or "" when both accept
	}{
		{"range up to minus one", "CREATE TABLE o1 PARTITION OF o FOR VALUES FROM ('0') TO ('-1')", ""},
		{"range below minus one overlapping", "CREATE TABLE o1 PARTITION OF o FOR VALUES FROM ('0') TO ('-1'); CREATE TABLE o2 PARTITION OF o FOR VALUES FROM ('5') TO ('10')", CodeInvalidObjectDefinition},
		{"range from minus one empty", "CREATE TABLE o1 PARTITION OF o FOR VALUES FROM ('-1') TO ('0')", CodeInvalidObjectDefinition},
		{"range of negative bounds", "CREATE TABLE o1 PARTITION OF o FOR VALUES FROM ('-2147483648') TO ('-1')", ""},
		{"range from a value to its negative spelling", "CREATE TABLE o1 PARTITION OF o FOR VALUES FROM ('2147483648') TO ('-2147483648')", CodeInvalidObjectDefinition},
		{"range adjacent at a negative bound", "CREATE TABLE o1 PARTITION OF o FOR VALUES FROM ('0') TO ('2147483648'); CREATE TABLE o2 PARTITION OF o FOR VALUES FROM ('-2147483648') TO (MAXVALUE)", ""},
		{"range overlapping at a negative bound", "CREATE TABLE o1 PARTITION OF o FOR VALUES FROM ('0') TO ('2147483649'); CREATE TABLE o2 PARTITION OF o FOR VALUES FROM ('-2147483648') TO (MAXVALUE)", CodeInvalidObjectDefinition},
		{"list value and its negative spelling", "CREATE TABLE l1 PARTITION OF l FOR VALUES IN ('-1'); CREATE TABLE l2 PARTITION OF l FOR VALUES IN ('4294967295')", CodeInvalidObjectDefinition},
		{"range of integer literals", "CREATE TABLE o1 PARTITION OF o FOR VALUES FROM (0) TO (-1)", ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if tt.code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				if got := sqlstate(err); got != tt.code {
					t.Fatalf("got %s (%v), want %s", got, err, tt.code)
				}
			})
		}
	}
}
