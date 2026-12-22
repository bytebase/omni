package catalog

import (
	"fmt"
	"testing"
)

// TestRelOptionValues holds storage and operator class parameter values to
// PostgreSQL 13.23's and 18.7's answers (12.22's too for storage
// parameters): parse_one_reloption reads an integer as parse_int does and a
// real as parse_real does, from the value's text, and holds it to its
// bounds; an operator class's parameters are read only once index_create
// has made the index, after its name is found free, and a class without an
// options function takes none.
func TestRelOptionValues(t *testing.T) {
	const setup = `CREATE TABLE t (a int, b text, v tsvector, r int4range);`
	const bad = CodeInvalidParameterValue
	tests := []struct {
		name, sql, code, message string
		from                     Version // the first release the case runs on
	}{
		{"siglen 0", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 0))", bad, `value 0 out of bounds for option "siglen"`, PG13},
		{"siglen at its maximum", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 2024))", "", "", PG13},
		{"siglen past its maximum", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 2025))", bad, `value 2025 out of bounds for option "siglen"`, PG13},
		{"siglen not a number", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 'many'))", bad, `invalid value for integer option "siglen": many`, PG13},
		{"siglen a word", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = many))", bad, `invalid value for integer option "siglen": many`, PG13},
		{"siglen rounded", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 1.5))", "", "", PG13},
		{"siglen rounded to 0", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 0.4))", bad, `value 0.4 out of bounds for option "siglen"`, PG13},
		{"siglen with an exponent", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 1e2))", "", "", PG13},
		{"siglen octal", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = '010'))", "", "", PG13},
		{"siglen hexadecimal", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = '0x10'))", "", "", PG13},
		{"siglen in spaces", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = ' 12 '))", "", "", PG13},
		{"siglen a fraction", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = '.5'))", bad, `value .5 out of bounds for option "siglen"`, PG13},
		{"siglen without a value", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen))", bad, `invalid value for integer option "siglen": true`, PG13},
		{"siglen past int", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 1e100))", bad, `invalid value for integer option "siglen": 1e100`, PG13},
		{"the name before the parameters", "CREATE TABLE ix (x int); CREATE INDEX ix ON t USING gist (v tsvector_ops (bogus = 1))", CodeDuplicateTable, "", PG13},
		{"a missing column before the parameters", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 0), nosuch)", CodeUndefinedColumn, "", PG13},
		{"twice", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 1, siglen = 2))", bad, `parameter "siglen" specified more than once`, PG13},
		{"unknown before a bad value", "CREATE INDEX ON t USING gist (v tsvector_ops (bogus = 1, siglen = 0))", bad, `unrecognized parameter "bogus"`, PG13},
		{"bad value before unknown", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 0, bogus = 1))", bad, `value 0 out of bounds for option "siglen"`, PG13},
		{"bad value before twice", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 0, siglen = 1))", bad, `value 0 out of bounds for option "siglen"`, PG13},
		{"btree class without options", "CREATE INDEX ON t (a int4_ops (x = 1))", bad, "operator class int4_ops has no options", PG13},
		{"gist class without options", "CREATE INDEX ON t USING gist (r range_ops (x = 1))", bad, "operator class range_ops has no options", PG13},
		{"namespace before a missing column", "CREATE INDEX ON t USING gist (v tsvector_ops (foo.siglen = 1), nosuch)", bad, `unrecognized parameter namespace "foo"`, PG13},
		{"next column's class before the parameters", "CREATE INDEX ON t USING gist (v tsvector_ops (siglen = 0), r nosuch_ops)", CodeUndefinedObject, "", PG13},
		{"false_positive_rate past its maximum", "CREATE INDEX ON t USING brin (b text_bloom_ops (false_positive_rate = 0.5))", bad, `value 0.5 out of bounds for option "false_positive_rate"`, PG14},
		{"false_positive_rate not a number", "CREATE INDEX ON t USING brin (b text_bloom_ops (false_positive_rate = 'low'))", bad, `invalid value for floating point option "false_positive_rate": low`, PG14},
		{"false_positive_rate at its minimum", "CREATE INDEX ON t USING brin (b text_bloom_ops (false_positive_rate = 0.0001))", "", "", PG14},
		{"false_positive_rate at its maximum", "CREATE INDEX ON t USING brin (b text_bloom_ops (false_positive_rate = 0.25))", "", "", PG14},
		{"n_distinct_per_range -1", "CREATE INDEX ON t USING brin (b text_bloom_ops (n_distinct_per_range = -1))", "", "", PG14},
		{"n_distinct_per_range below -1", "CREATE INDEX ON t USING brin (b text_bloom_ops (n_distinct_per_range = -1.5))", bad, `value -1.5 out of bounds for option "n_distinct_per_range"`, PG14},
		{"n_distinct_per_range past int", "CREATE INDEX ON t USING brin (b text_bloom_ops (n_distinct_per_range = 2147483648))", bad, `value 2147483648 out of bounds for option "n_distinct_per_range"`, PG14},
		{"n_distinct_per_range infinite", "CREATE INDEX ON t USING brin (b text_bloom_ops (n_distinct_per_range = 'inf'))", bad, `value inf out of bounds for option "n_distinct_per_range"`, PG14},
		{"n_distinct_per_range NaN", "CREATE INDEX ON t USING brin (b text_bloom_ops (n_distinct_per_range = 'nan'))", bad, `invalid value for floating point option "n_distinct_per_range": nan`, PG14},
		{"values_per_range below its minimum", "CREATE INDEX ON t USING brin (a int4_minmax_multi_ops (values_per_range = 7))", bad, `value 7 out of bounds for option "values_per_range"`, PG14},
		{"values_per_range at its maximum", "CREATE INDEX ON t USING brin (a int4_minmax_multi_ops (values_per_range = 256))", "", "", PG14},
		{"values_per_range past its maximum", "CREATE INDEX ON t USING brin (a int4_minmax_multi_ops (values_per_range = 257))", bad, `value 257 out of bounds for option "values_per_range"`, PG14},
		{"exclusion class without options", "ALTER TABLE t ADD EXCLUDE USING gist (r range_ops (x = 1) WITH &&)", bad, "operator class range_ops has no options", PG13},
		{"exclusion name before the parameters", "ALTER TABLE t ADD CONSTRAINT ex EXCLUDE USING gist (r WITH &&); ALTER TABLE t ADD CONSTRAINT ex EXCLUDE USING gist (r range_ops (x = 1) WITH &&)", CodeDuplicateTable, "", PG13},
		{"fillfactor with an exponent", "CREATE TABLE f (a int) WITH (fillfactor = 1e2)", "", "", PG12},
		{"fillfactor rounded", "CREATE TABLE f (a int) WITH (fillfactor = 50.5)", "", "", PG12},
		{"fillfactor octal", "CREATE TABLE f (a int) WITH (fillfactor = '010')", bad, `value 010 out of bounds for option "fillfactor"`, PG12},
		{"fillfactor hexadecimal", "CREATE TABLE f (a int) WITH (fillfactor = '0x20')", "", "", PG12},
		{"fillfactor infinite", "CREATE TABLE f (a int) WITH (fillfactor = 'inf')", bad, `invalid value for integer option "fillfactor": inf`, PG12},
		{"fillfactor past int", "CREATE TABLE f (a int) WITH (fillfactor = 1e100)", bad, `invalid value for integer option "fillfactor": 1e100`, PG12},
		{"fillfactor without a value", "CREATE TABLE f (a int) WITH (fillfactor)", bad, `invalid value for integer option "fillfactor": true`, PG12},
		{"index real past its maximum", "CREATE INDEX ON t (a) WITH (vacuum_cleanup_index_scale_factor = 1e11)", bad, `value 1e11 out of bounds for option "vacuum_cleanup_index_scale_factor"`, PG12},
		{"index real at its maximum", "CREATE INDEX ON t (a) WITH (vacuum_cleanup_index_scale_factor = 1e10)", "", "", PG12},
		{"index real infinite", "CREATE INDEX ON t (a) WITH (vacuum_cleanup_index_scale_factor = 'inf')", bad, `value inf out of bounds for option "vacuum_cleanup_index_scale_factor"`, PG12},
		{"index real NaN", "CREATE INDEX ON t (a) WITH (vacuum_cleanup_index_scale_factor = 'nan')", bad, `invalid value for floating point option "vacuum_cleanup_index_scale_factor": nan`, PG12},
		{"index real overflowing", "CREATE INDEX ON t (a) WITH (vacuum_cleanup_index_scale_factor = '1e400')", bad, `invalid value for floating point option "vacuum_cleanup_index_scale_factor": 1e400`, PG12},
		{"table real hexadecimal", "CREATE TABLE f (a int) WITH (autovacuum_vacuum_scale_factor = '0x10')", "", "", PG12},
		{"table real trailing text", "CREATE TABLE f (a int) WITH (autovacuum_vacuum_scale_factor = '1x')", bad, `invalid value for floating point option "autovacuum_vacuum_scale_factor": 1x`, PG12},
		{"column real with an exponent", "CREATE TABLE f (a int); ALTER TABLE f ALTER COLUMN a SET (n_distinct = 1e2)", "", "", PG12},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG13, PG18} {
			if v < tt.from {
				continue
			}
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
