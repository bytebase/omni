package catalog

import (
	"fmt"
	"testing"
)

// baseTypeSetup makes the shell bt with its I/O functions, the variable-length
// base type vt with a domain over it, and a composite type.
const baseTypeSetup = `CREATE TYPE bt;
CREATE FUNCTION bt_in(cstring) RETURNS bt LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION bt_out(bt) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';
CREATE FUNCTION bt_recv(internal) RETURNS bt LANGUAGE internal IMMUTABLE STRICT AS 'int4recv';
CREATE FUNCTION bt_send(bt) RETURNS bytea LANGUAGE internal IMMUTABLE STRICT AS 'int4send';
CREATE TYPE vt;
CREATE FUNCTION vt_in(cstring) RETURNS vt LANGUAGE internal IMMUTABLE STRICT AS 'textin';
CREATE FUNCTION vt_out(vt) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'textout';
CREATE TYPE vt (INPUT = vt_in, OUTPUT = vt_out, INTERNALLENGTH = VARIABLE, STORAGE = extended);
CREATE DOMAIN vd AS vt;
CREATE TYPE comp AS (a int);`

// TestBaseTypeDefinition holds CREATE TYPE of a base type to what
// PostgreSQL 12.22 and 18.7 do with its attributes, its support functions and
// the representation they give it. "" is success.
//
// pg: src/backend/commands/typecmds.c — DefineType, findTypeInputFunction etc.
// pg: src/backend/catalog/pg_type.c — TypeCreate
func TestBaseTypeDefinition(t *testing.T) {
	tests := []struct {
		name, sql, pg12, pg18 string
	}{
		{"ok", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, RECEIVE = bt_recv, SEND = bt_send, LIKE = integer)", "", ""},
		{"input wrong result", "CREATE TYPE bt (INPUT = int4in, OUTPUT = bt_out)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		// Before 13 the I/O functions' results are checked once all are found.
		{"input wrong result, receive missing", "CREATE TYPE bt (INPUT = int4in, OUTPUT = bt_out, RECEIVE = nosuch)", CodeUndefinedFunction, CodeInvalidObjectDefinition},
		// Before 13 a missing shell is made, which no output function takes.
		{"no shell", "CREATE TYPE bt2 (INPUT = bt_in, OUTPUT = bt_out)", CodeUndefinedFunction, CodeDuplicateObject},
		{"no shell, input missing", "CREATE TYPE bt2 (INPUT = nosuch, OUTPUT = bt_out)", CodeUndefinedFunction, CodeDuplicateObject},
		{"input in a missing schema", "CREATE TYPE bt (INPUT = nosuchschema.bt_in, OUTPUT = bt_out)", CodeUndefinedFunction, CodeUndefinedFunction},
		// From 14 an ELEMENT needs a fixed-length type passed by reference
		// over a fixed-length element.
		{"element of a varlena", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, ELEMENT = integer)", "", CodeInvalidParameterValue},
		{"element fixed", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, INTERNALLENGTH = 16, ELEMENT = integer)", "", ""},
		{"element of a type passed by value", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, INTERNALLENGTH = 4, PASSEDBYVALUE, ELEMENT = integer)", "", CodeInvalidParameterValue},
		{"element text", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, INTERNALLENGTH = 16, ELEMENT = text)", "", CodeInvalidParameterValue},
		{"by value, misaligned", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, INTERNALLENGTH = 4, PASSEDBYVALUE, ALIGNMENT = char)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"by value, 8 bytes double", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, INTERNALLENGTH = 8, PASSEDBYVALUE, ALIGNMENT = double)", "", ""},
		{"fixed size, extended", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, INTERNALLENGTH = 4, STORAGE = extended)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"empty category", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, CATEGORY = '')", CodeInvalidParameterValue, CodeInvalidParameterValue},
		{"empty delimiter", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, DELIMITER = '')", "", ""},
		{"bare default", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, DEFAULT)", CodeSyntaxError, CodeSyntaxError},
		{"collatable not Boolean", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, COLLATABLE = maybe)", CodeSyntaxError, CodeSyntaxError},
		{"bare passedbyvalue", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, LIKE = integer, PASSEDBYVALUE)", "", ""},
		// LIKE gives way to the length written beside it, wherever it stands.
		{"length over like", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, INTERNALLENGTH = 8, LIKE = integer)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"analyze and analyse", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, ANALYZE = array_typanalyze, ANALYSE = array_typanalyze)", CodeSyntaxError, CodeSyntaxError},
		{"quoted alignment", "CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, LIKE = integer, ALIGNMENT = 'INT4')", "", ""},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			version Version
			want    string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, r.version), func(t *testing.T) {
				c := NewWithVersion(r.version)
				execSQL(t, c, baseTypeSetup)
				err := execSQLErr(c, tt.sql)
				if r.want == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, r.want)
			})
		}
	}
}

// TestAlterBaseType holds ALTER TYPE ... SET to what PostgreSQL 18.7 does:
// it reads the options in order, each checked as it is read, and then
// changes a plain base type alone, along with its implicit array and the
// domains over it.
//
// pg: src/backend/commands/typecmds.c — AlterType, AlterTypeRecurse
func TestAlterBaseType(t *testing.T) {
	tests := []struct{ name, sql, want string }{
		{"analyse", "ALTER TYPE vt SET (ANALYSE = array_typanalyze)", CodeSyntaxError},
		{"quoted name", `ALTER TYPE vt SET ("Storage" = main)`, CodeSyntaxError},
		{"storage", "ALTER TYPE vt SET (STORAGE = main)", ""},
		{"storage back to plain", "ALTER TYPE vt SET (STORAGE = plain)", CodeInvalidObjectDefinition},
		{"domain", "ALTER TYPE vd SET (STORAGE = main)", CodeWrongObjectType},
		{"array", "ALTER TYPE _vt SET (STORAGE = main)", CodeWrongObjectType},
		{"composite", "ALTER TYPE comp SET (SEND = NONE)", CodeWrongObjectType},
		{"composite, receive missing", "ALTER TYPE comp SET (RECEIVE = nosuch)", CodeUndefinedFunction},
		{"built-in", "ALTER TYPE int4 SET (ANALYZE = array_typanalyze)", ""},
		{"subscript", "ALTER TYPE vt SET (SUBSCRIPT = raw_array_subscript_handler)", ""},
		{"subscript none", "ALTER TYPE vt SET (SUBSCRIPT = NONE)", ""},
		{"shell", "CREATE TYPE sh; ALTER TYPE sh SET (STORAGE = main)", CodeUndefinedObject},
		{"send in a missing schema", "ALTER TYPE vt SET (SEND = nosuchschema.f)", CodeUndefinedFunction},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewWithVersion(PG18)
			execSQL(t, c, baseTypeSetup)
			err := execSQLErr(c, tt.sql)
			if tt.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			assertCode(t, err, tt.want)
		})
	}

	// The domain takes the storage, and the array the typmod functions.
	c := NewWithVersion(PG18)
	execSQL(t, c, baseTypeSetup+"ALTER TYPE vt SET (STORAGE = main, TYPMOD_IN = varchartypmodin);")
	ns := defaultSchemaOID(t, c)
	if got := c.typeByName[typeKey{ns: ns, name: "vd"}].Storage; got != 'm' {
		t.Errorf("domain storage %c, want m", got)
	}
	vt := c.typeByName[typeKey{ns: ns, name: "vt"}]
	if got, want := c.typeByOID[vt.Array].ModIn, c.procByName["varchartypmodin"][0].OID; got != want {
		t.Errorf("array typmodin %d, want %d", got, want)
	}

	// A built-in type changes in its own catalog only, with its array.
	c = NewWithVersion(PG18)
	execSQL(t, c, "ALTER TYPE jsonb SET (SUBSCRIPT = NONE, STORAGE = main); ALTER TYPE bpchar SET (TYPMOD_IN = varchartypmodin);")
	if got := c.typeByOID[JSONBOID].Subscript; got != 0 {
		t.Errorf("jsonb subscript %d, want 0", got)
	}
	other := NewWithVersion(PG18)
	if got := other.typeByOID[JSONBOID]; got.Subscript == 0 || got.Storage != 'x' {
		t.Errorf("another catalog's jsonb subscript %d storage %c", got.Subscript, got.Storage)
	}
	if got, changed := other.typeByOID[other.typeByOID[BPCHAROID].Array].ModIn, c.typeByOID[c.typeByOID[BPCHAROID].Array].ModIn; got == changed {
		t.Errorf("another catalog's _bpchar typmodin %d, changed in this one", got)
	}
	execSQL(t, other, "CREATE TABLE j (d jsonb); CREATE VIEW jv AS SELECT d['a'] FROM j;")

	// 13 knows no SUBSCRIPT.
	c = NewWithVersion(PG13)
	execSQL(t, c, baseTypeSetup)
	assertCode(t, execSQLErr(c, "ALTER TYPE vt SET (SUBSCRIPT = raw_array_subscript_handler)"), CodeSyntaxError)
}
