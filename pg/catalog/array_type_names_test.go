package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestArrayTypeNames holds the names the array types of new and renamed
// types take to makeArrayTypeName's: 12 to 15 prepend underscores until a
// name is free and give up after 62, 16 and later append _1, _2, .... A
// statement that takes the name of an array type its element made moves that
// array out of the way; one whose own array's name is taken leaves the type
// holding it alone. The DDL corpus's ct.create.array_type_name_exhausted
// and dom.create.array_name_taken are these on PostgreSQL.
func TestArrayTypeNames(t *testing.T) {
	u63 := strings.Repeat("_", 63)
	u62one := strings.Repeat("_", 62) + "1"
	var exhausted []string
	for i := 1; i <= 62; i++ {
		exhausted = append(exhausted, fmt.Sprintf("CREATE TYPE %s;", strings.Repeat("_", i)+"x"))
	}
	tests := []struct {
		name  string
		setup string
		sql   string
		// The array types to read, each "type=array" on 15 and on 16.
		pg15, pg16 []string
		code       string
	}{
		{
			name:  "an enum holds the array's name",
			setup: "CREATE TYPE _e AS ENUM ('x');",
			sql:   "CREATE TYPE e AS ENUM ('a')",
			pg15:  []string{"_e=__e", "e=___e"},
			pg16:  []string{"_e=__e", "e=_e_1"},
		},
		{
			name:  "a range takes the next name",
			setup: "CREATE TYPE _r AS ENUM ('x');",
			sql:   "CREATE TYPE r AS RANGE (SUBTYPE = int4)",
			pg15:  []string{"r=___r"},
			pg16:  []string{"r=_r_1"},
		},
		{
			name:  "a domain takes the next name",
			setup: "CREATE TYPE _d AS ENUM ('x');",
			sql:   "CREATE DOMAIN d AS int4",
			pg15:  []string{"d=___d"},
			pg16:  []string{"d=_d_1"},
		},
		{
			name:  "a type takes the name of another's array",
			setup: "CREATE TYPE e AS ENUM ('a');",
			sql:   "CREATE TYPE _e AS ENUM ('x')",
			pg15:  []string{"e=__e", "_e=___e"},
			pg16:  []string{"e=__e", "_e=__e_1"},
		},
		{
			name:  "a table takes the name of another's array",
			setup: "CREATE TABLE t (a int);",
			sql:   "CREATE TABLE _t (a int)",
			pg15:  []string{"t=__t", "_t=___t"},
			pg16:  []string{"t=__t", "_t=__t_1"},
		},
		{
			name:  "a renamed table renames its array",
			setup: "CREATE TABLE t (a int); CREATE TYPE _u AS ENUM ('x');",
			sql:   "ALTER TABLE t RENAME TO u",
			pg15:  []string{"u=___u"},
			pg16:  []string{"u=_u_1"},
		},
		{
			name:  "a rename takes the name of another's array",
			setup: "CREATE TYPE e AS ENUM ('a'); CREATE TYPE f AS ENUM ('b');",
			sql:   "ALTER TYPE f RENAME TO _e",
			pg15:  []string{"e=__e", "_e=___e"},
			pg16:  []string{"e=__e", "_e=__e_1"},
		},
		{
			name:  "62 names taken",
			setup: strings.Join(exhausted, " "),
			sql:   "CREATE TYPE x AS ENUM ('a')",
			pg16:  []string{"x=_x_1"},
			code:  CodeDuplicateObject,
		},
		// A statement's lookups do not find the types it created itself
		// until moveArrayTypeName makes its changes visible, so an array
		// may be named as one of them is, which pg_type's unique index
		// refuses. A shell the statement fills keeps its name visible.
		{
			name: "a table named with 63 underscores",
			sql:  "CREATE TABLE " + u63 + " (a int)",
			code: CodeUniqueViolation,
		},
		{
			name: "a view named with 63 underscores",
			sql:  "CREATE VIEW " + u63 + " AS SELECT 1 AS a",
			code: CodeUniqueViolation,
		},
		{
			name: "an enum named with 63 underscores",
			sql:  "CREATE TYPE " + u63 + " AS ENUM ('a')",
			code: CodeUniqueViolation,
		},
		{
			name: "a domain named with 63 underscores",
			sql:  "CREATE DOMAIN " + u63 + " AS int4",
			code: CodeUniqueViolation,
		},
		{
			name: "a range named with 63 underscores",
			sql:  "CREATE TYPE " + u63 + " AS RANGE (SUBTYPE = int4)",
			code: CodeUniqueViolation,
		},
		{
			name:  "a domain fills a shell named with 63 underscores",
			setup: "CREATE TYPE " + u63 + ";",
			sql:   "CREATE DOMAIN " + u63 + " AS int4",
			pg16:  []string{u63 + "=" + u62one},
			code:  CodeDuplicateObject,
		},
		{
			name:  "a table fills a shell named with 63 underscores",
			setup: "CREATE TYPE " + u63 + ";",
			sql:   "CREATE TABLE " + u63 + " (a int)",
			pg16:  []string{u63 + "=" + u62one},
			code:  CodeDuplicateObject,
		},
		{
			name: "a multirange named as its range",
			sql:  "CREATE TYPE r AS RANGE (SUBTYPE = int4, MULTIRANGE_TYPE_NAME = r)",
			code: CodeUniqueViolation,
		},
		{
			name:  "a multirange named as its range's shell",
			setup: "CREATE TYPE r;",
			sql:   "CREATE TYPE r AS RANGE (SUBTYPE = int4, MULTIRANGE_TYPE_NAME = r)",
			code:  CodeInternalError,
		},
		{
			name: "a multirange named as its range's array",
			sql:  "CREATE TYPE r AS RANGE (SUBTYPE = int4, MULTIRANGE_TYPE_NAME = _r)",
			code: CodeUniqueViolation,
		},
		{
			name: "a multirange's array named as its range",
			sql:  "CREATE TYPE _x AS RANGE (SUBTYPE = int4, MULTIRANGE_TYPE_NAME = x)",
			code: CodeUniqueViolation,
		},
		{
			name:  "a multirange moves an array to its range's name",
			setup: "CREATE TYPE y AS ENUM ('a');",
			sql:   "CREATE TYPE __y AS RANGE (SUBTYPE = int4, MULTIRANGE_TYPE_NAME = _y)",
			code:  CodeUniqueViolation,
		},
		{
			name:  "a multirange that moves an array makes its range visible",
			setup: "CREATE TYPE y AS ENUM ('a');",
			sql:   "CREATE TYPE " + u63 + " AS RANGE (SUBTYPE = int4, MULTIRANGE_TYPE_NAME = _y)",
			pg16:  []string{u63 + "=" + u62one, "_y=__y_1", "y=__y"},
			code:  CodeDuplicateObject,
		},
		{
			name:  "a rename to 63 underscores",
			setup: "CREATE TYPE x AS ENUM ('a');",
			sql:   "ALTER TYPE x RENAME TO " + u63,
			code:  CodeUniqueViolation,
		},
		{
			name:  "a renamed type's old name stays taken",
			setup: "CREATE TYPE _n AS ENUM ('a');",
			sql:   "ALTER TYPE _n RENAME TO n",
			pg15:  []string{"n=___n"},
			pg16:  []string{"n=_n_1"},
		},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			version Version
			want    []string
		}{{PG15, tt.pg15}, {PG16, tt.pg16}} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, r.version), func(t *testing.T) {
				c := NewWithVersion(r.version)
				if tt.setup != "" {
					execSQL(t, c, tt.setup)
				}
				err := execSQLErr(c, tt.sql)
				if r.want == nil {
					assertCode(t, err, tt.code)
					// A refused statement leaves nothing behind, so it is
					// refused again the same way.
					assertCode(t, execSQLErr(c, tt.sql), tt.code)
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				ns := c.schemaByName["public"].OID
				for _, w := range r.want {
					typ, array, _ := strings.Cut(w, "=")
					bt := c.typeByName[typeKey{ns: ns, name: typ}]
					if bt == nil {
						t.Fatalf("no type %s", typ)
					}
					if at := c.typeByOID[bt.Array]; at == nil || at.TypeName != array {
						t.Errorf("array of %s: got %v, want %s", typ, at, array)
					}
				}
			})
		}
	}
}

// TestRefusedStatementRenamesArraysBack holds a statement PostgreSQL
// refuses after moving an array type out of a new type's way to leaving the
// array its name, as the statement's rollback does.
func TestRefusedStatementRenamesArraysBack(t *testing.T) {
	tests := []struct {
		name, sql, code string
	}{
		{"an enum with a label twice", "CREATE TYPE _e AS ENUM ('b', 'b')", CodeUniqueViolation},
		{"a range whose multirange takes its name", "CREATE TYPE _e AS RANGE (SUBTYPE = int4, MULTIRANGE_TYPE_NAME = _e)", CodeUniqueViolation},
		{"a table checking a column it lacks", "CREATE TABLE _e (a int, CHECK (b > 0))", CodeUndefinedColumn},
	}
	// A table that fills a shell and is refused leaves the shell.
	for _, v := range []Version{PG15, PG16} {
		t.Run(fmt.Sprintf("a table that fills a shell/%d", v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, "CREATE TYPE s;")
			shell := c.typeByName[typeKey{ns: c.schemaByName["public"].OID, name: "s"}]
			assertCode(t, execSQLErr(c, "CREATE TABLE s (a int, CHECK (b > 0))"), CodeUndefinedColumn)
			if got := c.typeByName[typeKey{ns: shell.Namespace, name: "s"}]; got != shell || c.typeByOID[shell.OID] != shell {
				t.Fatalf("shell s: got %v", got)
			}
			execSQL(t, c, "CREATE TABLE s (a int);")
		})
	}
	for _, tt := range tests {
		for _, v := range []Version{PG15, PG16} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, "CREATE TYPE e AS ENUM ('a');")
				assertCode(t, execSQLErr(c, tt.sql), tt.code)
				ns := c.schemaByName["public"].OID
				e := c.typeByName[typeKey{ns: ns, name: "e"}]
				if at := c.typeByOID[e.Array]; at == nil || at.TypeName != "_e" {
					t.Fatalf("array of e: got %v, want _e", at)
				}
				if c.typeByName[typeKey{ns: ns, name: "__e"}] != nil {
					t.Error("__e still names a type")
				}
				execSQL(t, c, "CREATE TABLE t (x _e);")
			})
		}
	}
}
