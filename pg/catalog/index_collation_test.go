package catalog

import (
	"fmt"
	"testing"
)

// TestIndexColumnCollations holds the collation an index key column is
// built under to PostgreSQL 12.22's and 18.7's answers: an expression whose
// inputs' collations conflict derives none, which ComputeIndexAttrs refuses
// unless COLLATE names one (42P22) before it looks up the operator class,
// and index_create refuses btree's pattern operator classes under a
// nondeterministic collation (0A000) before it finds the name taken.
func TestIndexColumnCollations(t *testing.T) {
	const setup = `CREATE TABLE t (x text COLLATE "C", y text COLLATE "POSIX", z text, i int);
CREATE COLLATION nd (provider = icu, locale = 'und', deterministic = false);
CREATE TABLE tn (b text COLLATE nd, v varchar(10) COLLATE nd, c char(3) COLLATE nd, i int);`
	const indeterminate = "could not determine which collation to use for index expression"
	tests := []struct {
		name, sql, code, message string
	}{
		{"concatenation of conflicting collations", "CREATE INDEX ix ON t ((x || y))", CodeIndeterminateCollation, indeterminate},
		{"concatenation with the default collation", "CREATE INDEX ix ON t ((x || z))", "", ""},
		{"concatenation with a constant", "CREATE INDEX ix ON t ((x || 'a'))", "", ""},
		{"COLLATE on the element", `CREATE INDEX ix ON t ((x || y) COLLATE "C")`, "", ""},
		{"COLLATE inside the expression", `CREATE INDEX ix ON t ((x || y COLLATE "C"))`, "", ""},
		{"function of a conflict", "CREATE INDEX ix ON t ((lower(x || y)))", CodeIndeterminateCollation, indeterminate},
		{"comparison of a conflict", "CREATE INDEX ix ON t ((x < y))", "", ""},
		{"CASE of a conflict", "CREATE INDEX ix ON t ((CASE WHEN i > 0 THEN x ELSE y END))", CodeIndeterminateCollation, indeterminate},
		{"COALESCE of a conflict", "CREATE INDEX ix ON t ((coalesce(x, y)))", CodeIndeterminateCollation, indeterminate},
		{"cast to varchar", "CREATE INDEX ix ON t ((x::varchar || y))", CodeIndeterminateCollation, indeterminate},
		{"cast of a conflict", "CREATE INDEX ix ON t (((x || y)::varchar))", CodeIndeterminateCollation, indeterminate},
		{"cast of a conflict to name", "CREATE INDEX ix ON t (((x || y)::name))", CodeIndeterminateCollation, indeterminate},
		{"text and integer", "CREATE INDEX ix ON t ((x || i))", "", ""},
		{"before the operator class", "CREATE INDEX ix ON t ((x || y) nosuch_ops)", CodeIndeterminateCollation, indeterminate},
		{"first column before the second's operator class", "CREATE INDEX ix ON t ((x || y), i nosuch_ops)", CodeIndeterminateCollation, indeterminate},
		{"second column", "CREATE INDEX ix ON t (z, (x || y))", CodeIndeterminateCollation, indeterminate},
		{"hash", "CREATE INDEX ix ON t USING hash ((x || y))", CodeIndeterminateCollation, indeterminate},
		{"before the ordering hash refuses", "CREATE INDEX ix ON t USING hash ((x || y) DESC)", CodeIndeterminateCollation, indeterminate},
		{"unique", "CREATE UNIQUE INDEX ix ON t ((x || y))", CodeIndeterminateCollation, indeterminate},
		{"substring", "CREATE INDEX ix ON t ((substr(x || y, 1, 2)))", CodeIndeterminateCollation, indeterminate},
		{"array", "CREATE INDEX ix ON t ((ARRAY[x, y]))", CodeIndeterminateCollation, indeterminate},
		{"GREATEST", "CREATE INDEX ix ON t ((greatest(x, y)))", CodeIndeterminateCollation, indeterminate},
		{"NULLIF", "CREATE INDEX ix ON t ((nullif(x, y)))", CodeIndeterminateCollation, indeterminate},
		{"before the name is found taken", "CREATE INDEX ix ON t (i); CREATE INDEX ix ON t ((x || y))", CodeIndeterminateCollation, indeterminate},
		{"before IF NOT EXISTS finds the name taken", "CREATE INDEX ix ON t (i); CREATE INDEX IF NOT EXISTS ix ON t ((x || y))", CodeIndeterminateCollation, indeterminate},
		{"included column", "CREATE INDEX ix ON t (i) INCLUDE (x)", "", ""},
		{"COLLATE on an integer", `CREATE INDEX ix ON t (i COLLATE "C")`, CodeDatatypeMismatch, "collations are not supported by type integer"},
		{"parenthesized column", "CREATE INDEX ix ON t ((x))", "", ""},
		{"conflict in the predicate", "CREATE INDEX ix ON t (i) WHERE (x || y) = 'a'", "", ""},

		{"text_pattern_ops under a nondeterministic COLLATE", "CREATE INDEX ix ON t (z COLLATE nd text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"default class under a nondeterministic COLLATE", "CREATE INDEX ix ON t (z COLLATE nd)", "", ""},
		{"text_pattern_ops on a nondeterministic column", "CREATE INDEX ix ON tn (b text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"qualified text_pattern_ops", "CREATE INDEX ix ON tn (b pg_catalog.text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"varchar_pattern_ops", "CREATE INDEX ix ON tn (v varchar_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "varchar_pattern_ops"`},
		{"bpchar_pattern_ops", "CREATE INDEX ix ON tn (c bpchar_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "bpchar_pattern_ops"`},
		{"varchar_pattern_ops on text", "CREATE INDEX ix ON tn (b varchar_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "varchar_pattern_ops"`},
		{"hash text_pattern_ops", "CREATE INDEX ix ON tn USING hash (b text_pattern_ops)", "", ""},
		{"brin", "CREATE INDEX ix ON tn USING brin (b text_minmax_ops)", "", ""},
		{"expression of a nondeterministic column", "CREATE INDEX ix ON tn ((b || 'x') text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"collation copied FROM a nondeterministic one", "CREATE COLLATION nd2 FROM nd; CREATE INDEX ix ON t (z COLLATE nd2 text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"included nondeterministic column", "CREATE INDEX ix ON tn (i) INCLUDE (b)", "", ""},
		{"second key column", "CREATE INDEX ix ON tn (v, b text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"before IF NOT EXISTS finds the name taken by an index", "CREATE INDEX ix ON tn (v); CREATE INDEX IF NOT EXISTS ix ON tn (b text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"before the name is found taken by an index", "CREATE INDEX ix ON tn (v); CREATE INDEX ix ON tn (b text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"unique constraint", "ALTER TABLE tn ADD UNIQUE (b)", "", ""},
		{"primary key", "ALTER TABLE tn ADD PRIMARY KEY (b)", "", ""},
		{"partitioned table", "CREATE TABLE tpn (b text COLLATE nd, k int) PARTITION BY RANGE (k); CREATE INDEX ix ON tpn (b text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"partitioned table with a partition", "CREATE TABLE tpn (b text COLLATE nd, k int) PARTITION BY RANGE (k); CREATE TABLE tpn1 PARTITION OF tpn FOR VALUES FROM (1) TO (2); CREATE INDEX ix ON tpn (b text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
		{"type the class does not accept first", "CREATE TABLE tnm (n name); CREATE INDEX ix ON tnm (n COLLATE nd text_pattern_ops)", CodeDatatypeMismatch, `operator class "text_pattern_ops" does not accept data type name`},
		{"domain of a nondeterministic collation", "CREATE DOMAIN dnd AS text COLLATE nd; CREATE TABLE td (d dnd); CREATE INDEX ix ON td (d text_pattern_ops)", CodeFeatureNotSupported, `nondeterministic collations are not supported for operator class "text_pattern_ops"`},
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
				assertCode(t, err, tt.code)
				if e, ok := err.(*Error); tt.message != "" && ok && e.Message != tt.message {
					t.Fatalf("message: got %q, want %q", e.Message, tt.message)
				}
			})
		}
	}
}
