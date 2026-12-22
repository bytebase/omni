package catalog

import (
	"fmt"
	"testing"
)

// TestIndexSystemColumns holds a system column an index names, plainly or
// in parentheses, to PostgreSQL 12.22's and 18.7's answers: ComputeIndexAttrs
// resolves it as any other column, its operator class and ordering too, and
// DefineIndex refuses it only once every column is resolved.
func TestIndexSystemColumns(t *testing.T) {
	const setup = `CREATE TABLE t (a int, b text);`
	const systemColumn = "index creation on system columns is not supported"
	tests := []struct {
		name, sql, code, message string
	}{
		{"parenthesized xmin", "CREATE INDEX ON t ((xmin))", CodeUndefinedObject, `data type xid has no default operator class for access method "btree"`},
		{"xmin", "CREATE INDEX ON t (xmin)", CodeUndefinedObject, `data type xid has no default operator class for access method "btree"`},
		{"parenthesized ctid", "CREATE INDEX ON t ((ctid))", CodeFeatureNotSupported, systemColumn},
		{"parenthesized tableoid", "CREATE INDEX ON t ((tableoid))", CodeFeatureNotSupported, systemColumn},
		{"hash xmin", "CREATE INDEX ON t USING hash ((xmin))", CodeFeatureNotSupported, systemColumn},
		{"class that does not take xid", "CREATE INDEX ON t ((xmin) int4_ops)", CodeDatatypeMismatch, `operator class "int4_ops" does not accept data type xid`},
		{"before a missing column", "CREATE INDEX ON t ((xmin), nosuch)", CodeUndefinedObject, `data type xid has no default operator class for access method "btree"`},
		{"ordering hash refuses first", "CREATE INDEX ON t USING hash ((xmin) DESC)", CodeFeatureNotSupported, `access method "hash" does not support ASC/DESC options`},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				assertCode(t, err, tt.code)
				if e, ok := err.(*Error); ok && e.Message != tt.message {
					t.Fatalf("message: got %q, want %q", e.Message, tt.message)
				}
			})
		}
	}
}
