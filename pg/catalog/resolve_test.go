package catalog

import (
	"errors"
	"slices"
	"testing"
)

func TestResolveBasicType(t *testing.T) {
	c := New()

	oid, typmod, err := c.ResolveType(TypeName{Name: "int4", TypeMod: -1})
	if err != nil {
		t.Fatal(err)
	}
	if oid != INT4OID {
		t.Errorf("got OID %d, want %d", oid, INT4OID)
	}
	if typmod != -1 {
		t.Errorf("got typmod %d, want -1", typmod)
	}
}

// TestResolveTypeAsWritten holds ResolveType to the catalog name: the
// grammar maps an unquoted SQL-standard name (integer) to int4, and a quoted
// "integer" names no type.
func TestResolveTypeAsWritten(t *testing.T) {
	c := New()

	tests := []struct {
		name    string
		wantOID uint32
	}{
		{"int4", INT4OID},
		{"bool", BOOLOID},
		{"int8", INT8OID},
		{"text", TEXTOID},
		{"integer", 0},
		{"boolean", 0},
		{"double precision", 0},
	}
	for _, tt := range tests {
		oid, _, err := c.ResolveType(TypeName{Name: tt.name, TypeMod: -1})
		if tt.wantOID == 0 {
			assertErrorCode(t, err, CodeUndefinedObject)
			continue
		}
		if err != nil {
			t.Errorf("ResolveType(%q): %v", tt.name, err)
			continue
		}
		if oid != tt.wantOID {
			t.Errorf("ResolveType(%q): got OID %d, want %d", tt.name, oid, tt.wantOID)
		}
	}
}

func TestResolveSchemaQualified(t *testing.T) {
	c := New()

	oid, _, err := c.ResolveType(TypeName{Schema: "pg_catalog", Name: "int4", TypeMod: -1})
	if err != nil {
		t.Fatal(err)
	}
	if oid != INT4OID {
		t.Errorf("got OID %d, want %d", oid, INT4OID)
	}
}

func TestResolveArrayType(t *testing.T) {
	c := New()

	oid, _, err := c.ResolveType(TypeName{Name: "int4", TypeMod: -1, IsArray: true})
	if err != nil {
		t.Fatal(err)
	}
	if oid != INT4ARRAYOID {
		t.Errorf("got OID %d, want %d (int4[])", oid, INT4ARRAYOID)
	}
}

func TestResolveVarcharWithTypmod(t *testing.T) {
	c := New()

	oid, typmod, err := c.ResolveType(TypeName{Name: "varchar", TypeMod: 100})
	if err != nil {
		t.Fatal(err)
	}
	if oid != VARCHAROID {
		t.Errorf("got OID %d, want %d", oid, VARCHAROID)
	}
	if typmod != 100 {
		t.Errorf("got typmod %d, want 100", typmod)
	}
}

func TestResolveTypmodRejected(t *testing.T) {
	c := New()

	// int4 does not accept type modifiers.
	_, _, err := c.ResolveType(TypeName{Name: "integer", TypeMod: 42})
	if err == nil {
		t.Fatal("expected error for typmod on integer")
	}
}

func TestResolveUndefinedType(t *testing.T) {
	c := New()

	_, _, err := c.ResolveType(TypeName{Name: "nosuchtype", TypeMod: -1})
	assertErrorCode(t, err, CodeUndefinedObject)
}

// TestPctType holds a %TYPE reference to what PostgreSQL 18.7 made of each
// statement: the type of the column it names, found on any kind of
// relation, or the refusal LookupTypeNameExtended raises.
func TestPctType(t *testing.T) {
	base := New()
	base.databaseName = "app"
	if _, err := base.Exec(`CREATE SCHEMA rel;
CREATE TABLE rel.t (a integer, b text, v varchar(10), arr integer[], dropme integer);
ALTER TABLE rel.t DROP COLUMN dropme;
CREATE VIEW rel.vw AS SELECT a, b FROM rel.t;
CREATE TYPE rel.ct AS (x bigint, y text);
CREATE MATERIALIZED VIEW rel.mv AS SELECT a FROM rel.t;
CREATE SEQUENCE rel.sq;
CREATE INDEX ti ON rel.t (a);
CREATE INDEX tei ON rel.t ((a + 1), lower(b));
CREATE TABLE public.pt (a bigint);
CREATE FUNCTION public.fd(integer) RETURNS integer LANGUAGE sql AS 'SELECT 1';`, nil); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		sql string
		// args and ret are the signature of function public.f the
		// statement creates, when code is empty.
		args    []uint32
		ret     uint32
		code    string
		message string
	}{
		{sql: "CREATE FUNCTION public.f(x rel.t.a%TYPE, y rel.t.v%TYPE, z rel.t.arr%TYPE) RETURNS SETOF rel.t.b%TYPE LANGUAGE sql AS 'SELECT NULL::text'",
			args: []uint32{INT4OID, VARCHAROID, INT4ARRAYOID}, ret: TEXTOID},
		{sql: "CREATE FUNCTION public.f(x rel.vw.b%TYPE, y rel.ct.x%TYPE, z rel.mv.a%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'",
			args: []uint32{TEXTOID, INT8OID, INT4OID}, ret: INT4OID},
		{sql: "CREATE FUNCTION public.f(x rel.ti.a%TYPE, y rel.tei.expr%TYPE, z rel.tei.lower%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'",
			args: []uint32{INT4OID, INT4OID, TEXTOID}, ret: INT4OID},
		{sql: "CREATE FUNCTION public.f(x rel.sq.last_value%TYPE, y rel.sq.is_called%TYPE, z rel.sq.ctid%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'",
			args: []uint32{INT8OID, BOOLOID, TIDOID}, ret: INT4OID},
		{sql: "CREATE FUNCTION public.f(x rel.t.ctid%TYPE, y rel.t.xmin%TYPE, z rel.t.tableoid%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'",
			args: []uint32{TIDOID, XIDOID, OIDOID}, ret: INT4OID},
		{sql: "CREATE FUNCTION public.f(x pg_class.relname%TYPE, y pg_catalog.pg_class.oid%TYPE, z pt.a%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'",
			args: []uint32{NAMEOID, OIDOID, INT8OID}, ret: INT4OID},
		{sql: "CREATE FUNCTION public.f(x app.rel.t.a%TYPE) RETURNS TABLE (c rel.t.a%TYPE, d rel.sq.last_value%TYPE) LANGUAGE sql AS 'SELECT 1, 2::bigint'",
			args: []uint32{INT4OID}, ret: RECORDOID},
		{sql: "CREATE FUNCTION public.f(x rel.vw.ctid%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'",
			code: CodeUndefinedColumn, message: `column "ctid" of relation "vw" does not exist`},
		{sql: "CREATE FUNCTION public.f(x rel.ct.ctid%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'", code: CodeUndefinedColumn},
		{sql: "CREATE FUNCTION public.f(x rel.t.dropme%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'", code: CodeUndefinedColumn},
		{sql: "CREATE FUNCTION public.f(x rel.nosuch.a%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'",
			code: CodeUndefinedTable, message: `relation "rel.nosuch" does not exist`},
		{sql: "CREATE FUNCTION public.f(x nosuch.a%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'",
			code: CodeUndefinedTable, message: `relation "nosuch" does not exist`},
		{sql: "CREATE FUNCTION public.f(x nosch.t.a%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'", code: CodeUndefinedSchema},
		{sql: "CREATE FUNCTION public.f(x other.rel.t.a%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'", code: CodeFeatureNotSupported},
		{sql: "CREATE FUNCTION public.f(x a.b.c.d.e%TYPE) RETURNS integer LANGUAGE sql AS 'SELECT 1'",
			code: CodeSyntaxError, message: "improper %TYPE reference (too many dotted names): a.b.c.d.e"},
		// A C function's result type that is not found becomes a shell
		// type; a %TYPE reference that fails is refused.
		{sql: "CREATE FUNCTION public.f() RETURNS rel.t.nosuch%TYPE LANGUAGE c AS 'x', 'y'", code: CodeUndefinedColumn},
		{sql: "CREATE FUNCTION public.f() RETURNS rel.nosuch.a%TYPE LANGUAGE internal AS 'int4in'", code: CodeUndefinedTable},
		{sql: "DROP FUNCTION public.fd(rel.t.a%TYPE)"},
		{sql: "DROP FUNCTION public.fd(y rel.t.a%TYPE)"},
		{sql: "DROP FUNCTION public.fd(rel.t.nosuch%TYPE)", code: CodeUndefinedColumn},
		// IF EXISTS skips a reference that finds no type, as a lookup
		// with missing_ok does.
		{sql: "DROP FUNCTION IF EXISTS public.fd(rel.t.nosuch%TYPE)"},
		{sql: "DROP FUNCTION IF EXISTS public.fd(rel.nosuch.a%TYPE)"},
		{sql: "DROP FUNCTION IF EXISTS public.fd(nosch.nosuch.a%TYPE)"},
		{sql: "DROP FUNCTION IF EXISTS public.fd(other.rel.t.a%TYPE)", code: CodeFeatureNotSupported},
		{sql: "DROP FUNCTION IF EXISTS public.fd(a.b.c.d.e%TYPE)", code: CodeSyntaxError},
		{sql: "ALTER FUNCTION public.fd(rel.t.a%TYPE) STABLE"},
		{sql: "ALTER FUNCTION public.fd(rel.t.b%TYPE) STABLE", code: CodeUndefinedFunction},
		{sql: "COMMENT ON FUNCTION public.fd(rel.t.a%TYPE) IS 'c'"},
		{sql: "GRANT EXECUTE ON FUNCTION public.fd(rel.t.a%TYPE) TO public"},
	} {
		c := base.Clone()
		results, err := c.Exec(tc.sql, &ExecOptions{ContinueOnError: true})
		if err != nil {
			t.Fatalf("%s: %v", tc.sql, err)
		}
		got := results[0].Error
		var e *Error
		switch {
		case tc.code == "" && got != nil:
			t.Errorf("%s: %v, want success", tc.sql, got)
			continue
		case tc.code == "":
		case !errors.As(got, &e) || e.Code != tc.code:
			t.Errorf("%s: %v, want %s", tc.sql, got, tc.code)
			continue
		case tc.message != "" && e.Message != tc.message:
			t.Errorf("%s: %q, want %q", tc.sql, e.Message, tc.message)
			continue
		default:
			continue
		}
		if tc.args == nil {
			continue
		}
		procs := c.procByName["f"]
		if len(procs) != 1 {
			t.Errorf("%s: %d functions f, want 1", tc.sql, len(procs))
			continue
		}
		if !slices.Equal(procs[0].ArgTypes, tc.args) || procs[0].RetType != tc.ret {
			t.Errorf("%s: f(%v) returns %d, want f(%v) returns %d", tc.sql, procs[0].ArgTypes, procs[0].RetType, tc.args, tc.ret)
		}
	}
}

// TestPctTypeNotice checks the notices PostgreSQL 18.7 gives: one for each
// %TYPE reference it resolves, so one for a routine that SET SCHEMA moves.
func TestPctTypeNotice(t *testing.T) {
	c := New()
	results, err := c.Exec(`CREATE SCHEMA dest;
CREATE TABLE public.t (a integer, b text);
CREATE FUNCTION public.f(x t.a%TYPE) RETURNS public.t.b%TYPE LANGUAGE sql AS 'SELECT NULL::text';
ALTER FUNCTION public.f(t.a%TYPE) SET SCHEMA dest;
CREATE AGGREGATE public.agg (t.a%TYPE) (SFUNC = int4pl, STYPE = t.a%TYPE);`, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range [][]string{
		2: {"type reference t.a%TYPE converted to integer", "type reference public.t.b%TYPE converted to text"},
		3: {"type reference t.a%TYPE converted to integer"},
		4: {"type reference t.a%TYPE converted to integer", "type reference t.a%TYPE converted to integer"},
	} {
		if want == nil {
			continue
		}
		var got []string
		for _, w := range results[i].Warnings {
			got = append(got, w.Message)
		}
		if results[i].Error != nil || !slices.Equal(got, want) {
			t.Errorf("%s: notices %q, error %v; want %q", results[i].SQL, got, results[i].Error, want)
		}
	}
}

// TestPctTypeDefinitions checks the other definitions a %TYPE reference
// may give a type to: an aggregate's argument and state, a range's
// subtype, and an operator's arguments.
func TestPctTypeDefinitions(t *testing.T) {
	c := New()
	if _, err := c.Exec(`CREATE TABLE public.t (a integer, n numeric(5,2));
CREATE AGGREGATE public.agg (t.a%TYPE) (SFUNC = int4pl, STYPE = t.a%TYPE);
CREATE AGGREGATE public.agg2 (BASETYPE = t.a%TYPE, SFUNC = int4pl, STYPE = integer);
CREATE TYPE public.rr AS RANGE (SUBTYPE = t.n%TYPE);
CREATE OPERATOR public.=== (LEFTARG = t.a%TYPE, RIGHTARG = t.a%TYPE, FUNCTION = int4eq);`, nil); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"agg", "agg2"} {
		procs := c.procByName[name]
		if len(procs) != 1 || !slices.Equal(procs[0].ArgTypes, []uint32{INT4OID}) {
			t.Errorf("%s: %v, want one aggregate of integer", name, procs)
		}
	}
	var subtype uint32
	for _, r := range c.rangeTypes {
		if r.Name == "rr" {
			subtype = r.SubTypeOID
		}
	}
	if subtype != NUMERICOID {
		t.Errorf("range subtype %d, want numeric", subtype)
	}
	if ops := c.operByKey[operKey{name: "===", left: INT4OID, right: INT4OID}]; len(ops) != 1 {
		t.Errorf("operator === (integer, integer): %d, want 1", len(ops))
	}
}
