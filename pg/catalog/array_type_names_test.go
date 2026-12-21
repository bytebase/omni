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
	}
	for _, tt := range tests {
		for _, r := range []struct {
			version Version
			want    []string
		}{{PG15, tt.pg15}, {PG16, tt.pg16}} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, r.version), func(t *testing.T) {
				c := NewWithVersion(r.version)
				execSQL(t, c, tt.setup)
				err := execSQLErr(c, tt.sql)
				if r.want == nil {
					assertCode(t, err, tt.code)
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
