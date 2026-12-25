package catalog

import (
	"slices"
	"strings"
	"testing"
)

// TestOpaquePseudoType holds opaque to what PostgreSQL 12.22 and 13.23 do
// with it. 12 has the type, and gives a function that takes or returns it
// the type what calls it needs, with a warning: a trigger's function comes
// to return trigger, a type's input function to take cstring and return the
// type, its output function to take the type and return cstring, and a
// language handler to return language_handler. 13 has no opaque.
func TestOpaquePseudoType(t *testing.T) {
	signature := func(c *Catalog, name string) string {
		for _, up := range c.userProcs {
			if up.Name == name {
				var args []string
				for _, a := range up.ArgTypes {
					args = append(args, c.FormatType(a, -1))
				}
				return name + "(" + strings.Join(args, ",") + ") " + c.FormatType(up.RetType, -1)
			}
		}
		return ""
	}
	const shellFns = `CREATE FUNCTION s_in(opaque) RETURNS opaque LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION s_out(opaque) RETURNS opaque LANGUAGE internal IMMUTABLE STRICT AS 'int4out';`
	for _, tc := range []struct {
		name, setup, sql string
		want             answers
		signatures       []string // on 12
		warnings         int      // on 12
	}{
		{"function", "", `CREATE FUNCTION f() RETURNS opaque LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END'`,
			answers{{PG12, "ok"}, {PG13, "42704"}}, []string{"f() opaque"}, 0},
		{"trigger", `CREATE TABLE t (a int); CREATE FUNCTION f() RETURNS opaque LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';`,
			`CREATE TRIGGER tr AFTER INSERT ON t FOR EACH ROW EXECUTE FUNCTION f()`,
			answers{{PG12, "ok"}}, []string{"f() trigger"}, 1},
		{"type_shell", `CREATE TYPE s; ` + shellFns, `CREATE TYPE s (INPUT = s_in, OUTPUT = s_out, LIKE = integer)`,
			answers{{PG12, "ok"}}, []string{"s_in(cstring) s", "s_out(s) cstring"}, 4},
		{"type_no_shell", shellFns, `CREATE TYPE s (INPUT = s_in, OUTPUT = s_out, LIKE = integer)`,
			answers{{PG12, "ok"}}, []string{"s_in(cstring) s", "s_out(s) cstring"}, 4},
		{"type_refused_later", `CREATE TYPE s; ` + shellFns, `CREATE TYPE s (INPUT = s_in, OUTPUT = s_out, RECEIVE = no_such_recv)`,
			answers{{PG12, "42883"}}, []string{"s_in(opaque) opaque", "s_out(opaque) opaque"}, 0},
		{"type_input_ambiguous", `CREATE TYPE s; CREATE FUNCTION s_in(cstring) RETURNS s LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION s_in(opaque) RETURNS opaque LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION s_out(s) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';`,
			`CREATE TYPE s (INPUT = s_in, OUTPUT = s_out, LIKE = integer)`, answers{{PG12, "42725"}}, nil, 0},
		{"type_input_ambiguous_three", `CREATE TYPE s; CREATE FUNCTION s_in(cstring) RETURNS s LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION s_in(cstring, oid, int4) RETURNS s LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION s_in(opaque) RETURNS opaque LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION s_out(s) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';`,
			`CREATE TYPE s (INPUT = s_in, OUTPUT = s_out, LIKE = integer)`, answers{{PG12, "42725"}}, nil, 0},
		{"type_input_ambiguous_opaque_pair", `CREATE TYPE s; CREATE FUNCTION s_in(opaque) RETURNS opaque LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION s_in(opaque, oid, int4) RETURNS opaque LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION s_out(s) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';`,
			`CREATE TYPE s (INPUT = s_in, OUTPUT = s_out, LIKE = integer)`, answers{{PG12, "42725"}}, nil, 0},
		// The input function's lookup makes it take cstring, so the
		// output function's finds none taking opaque.
		{"type_same_io", `CREATE TYPE s; CREATE FUNCTION io(opaque) RETURNS opaque LANGUAGE internal IMMUTABLE STRICT AS 'int4in';`,
			`CREATE TYPE s (INPUT = io, OUTPUT = io, LIKE = integer)`, answers{{PG12, "42883"}}, []string{"io(opaque) opaque"}, 0},
		// The retyped functions depend on the type.
		{"drop_type_of_retyped", `CREATE TYPE s; ` + shellFns + ` CREATE TYPE s (INPUT = s_in, OUTPUT = s_out, LIKE = integer);`,
			`DROP TYPE s`, answers{{PG12, "2BP01"}}, nil, 0},
		{"drop_type_of_retyped_cascade", `CREATE TYPE s; ` + shellFns + ` CREATE TYPE s (INPUT = s_in, OUTPUT = s_out, LIKE = integer);`,
			`DROP TYPE s CASCADE`, answers{{PG12, "ok"}}, nil, 0},
		{"drop_retyped", `CREATE TYPE s; ` + shellFns + ` CREATE TYPE s (INPUT = s_in, OUTPUT = s_out, LIKE = integer);`,
			`DROP FUNCTION s_in(opaque)`, answers{{PG12, "42883"}}, nil, 0},
		{"language_handler", `CREATE FUNCTION h() RETURNS opaque LANGUAGE c AS 'plpgsql', 'plpgsql_call_handler';`,
			`CREATE LANGUAGE pl2 HANDLER h`, answers{{PG12, "ok"}}, []string{"h() language_handler"}, 1},
	} {
		for _, v := range []Version{PG12, PG13, PG18} {
			if tc.setup != "" && v != PG12 {
				continue // the setups make functions of opaque
			}
			c := NewWithVersion(v)
			if tc.setup != "" {
				execSQL(t, c, tc.setup)
			}
			got := "ok"
			res, err := c.Exec(tc.sql, nil)
			if err != nil {
				t.Fatalf("%s on %d: %v", tc.name, v, err)
			}
			if res[0].Error != nil {
				got = errorVerdict(res[0].Error)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if v != PG12 {
				continue
			}
			for _, want := range tc.signatures {
				if got := signature(c, want[:strings.Index(want, "(")]); got != want {
					t.Errorf("%s: function %s, want %s", tc.name, got, want)
				}
			}
			warnings := slices.DeleteFunc(slices.Clone(res[0].Warnings), func(w Warning) bool { return w.Code != CodeWarning })
			if len(warnings) != tc.warnings {
				t.Errorf("%s: warnings %v, want %d", tc.name, warnings, tc.warnings)
			}
		}
	}
}
