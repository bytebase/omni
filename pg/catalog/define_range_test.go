package catalog

import "testing"

// TestDefineRangeOptions holds CREATE TYPE AS RANGE to PostgreSQL 12.22's and
// 18.7's answers (and the DDL corpus's range.create rows) on the options
// DefineRange reads: an option given twice and a missing SUBTYPE are syntax
// errors (42601); the operator class is looked up before the collation; a
// COLLATION on a subtype that is not collatable is refused before it is
// looked up (42809); and from 13 a CANONICAL function needs a shell type
// (42P17), where before the missing function is reported (42883).
func TestDefineRangeOptions(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE DOMAIN s.d_text AS text;`
	const ok, skip = "ok", "skip"
	tests := []struct {
		sql string
		// pg18 and pg12 are each release's SQLSTATE, ok, or skip where the
		// statement names what the release does not have.
		pg18, pg12 string
	}{
		{"CREATE TYPE s.r AS RANGE (SUBTYPE = integer, SUBTYPE = integer)", CodeSyntaxError, CodeSyntaxError},
		{"CREATE TYPE s.r AS RANGE (SUBTYPE = integer, SUBTYPE = no_such_type)", CodeSyntaxError, CodeSyntaxError},
		{"CREATE TYPE s.r AS RANGE (SUBTYPE = no_such_type, SUBTYPE = integer)", CodeUndefinedObject, CodeUndefinedObject},
		{"CREATE TYPE s.r AS RANGE (SUBTYPE = integer, SUBTYPE_OPCLASS = int4_ops, SUBTYPE_OPCLASS = int4_ops)", CodeSyntaxError, CodeSyntaxError},
		{`CREATE TYPE s.r AS RANGE (SUBTYPE = text, COLLATION = "C", COLLATION = "C")`, CodeSyntaxError, CodeSyntaxError},
		{"CREATE TYPE s.r AS RANGE (SUBTYPE = float8, SUBTYPE_DIFF = float8mi, SUBTYPE_DIFF = float8mi)", CodeSyntaxError, CodeSyntaxError},
		{"CREATE TYPE s.r AS RANGE (SUBTYPE = integer, MULTIRANGE_TYPE_NAME = s.mr, MULTIRANGE_TYPE_NAME = s.mr)", CodeSyntaxError, skip},
		{"CREATE TYPE s.r AS RANGE (SUBTYPE_DIFF = float8mi)", CodeSyntaxError, CodeSyntaxError},
		{"CREATE TYPE s.r AS RANGE (FOO = 1)", CodeSyntaxError, CodeSyntaxError},
		{"CREATE TYPE s.r AS RANGE (CANONICAL = no_such_fn)", CodeSyntaxError, CodeSyntaxError},
		{`CREATE TYPE s.r AS RANGE (SUBTYPE = integer, COLLATION = "C")`, CodeWrongObjectType, CodeWrongObjectType},
		{"CREATE TYPE s.r AS RANGE (SUBTYPE = integer, COLLATION = no_such_coll)", CodeWrongObjectType, CodeWrongObjectType},
		{"CREATE TYPE s.r AS RANGE (SUBTYPE = text, COLLATION = no_such_coll)", CodeUndefinedObject, CodeUndefinedObject},
		{`CREATE TYPE s.r AS RANGE (SUBTYPE = s.d_text, COLLATION = "C")`, ok, ok},
		{`CREATE TYPE s.r AS RANGE (SUBTYPE = integer, SUBTYPE_OPCLASS = no_such_ops, COLLATION = "C")`, CodeUndefinedObject, CodeUndefinedObject},
		{"CREATE TYPE s.r AS RANGE (SUBTYPE = integer, CANONICAL = no_such_fn, SUBTYPE_DIFF = no_such_fn2)", CodeInvalidObjectDefinition, CodeUndefinedFunction},
		{`CREATE TYPE s.r AS RANGE (SUBTYPE = integer, CANONICAL = no_such_fn, COLLATION = "C")`, CodeWrongObjectType, CodeWrongObjectType},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			v    Version
			want string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
			if r.want == skip {
				continue
			}
			c := NewWithVersion(r.v)
			execSQL(t, c, setup)
			err := execSQLErr(c, tt.sql)
			got := sqlstate(err)
			switch {
			case err == nil:
				got = ok
			case got == "":
				got = err.Error()
			}
			if got != r.want {
				t.Errorf("%d %s: got %s, want %s", r.v, tt.sql, got, r.want)
			}
		}
	}
}
