package parser

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// testParseDataType constructs a Parser from input and calls parseDataType.
func testParseDataType(input string) (*ast.TypeName, error) {
	p := &Parser{lexer: NewLexer(input), input: input}
	p.advance()
	return p.parseDataType()
}

func TestParseDataType_SimpleInt(t *testing.T) {
	for _, kw := range []string{"INT", "INTEGER", "SMALLINT", "TINYINT", "BYTEINT", "BIGINT"} {
		t.Run(kw, func(t *testing.T) {
			dt, err := testParseDataType(kw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != ast.TypeInt {
				t.Errorf("Kind = %v, want TypeInt", dt.Kind)
			}
			if strings.ToUpper(dt.Name) != kw {
				t.Errorf("Name = %q, want %q", dt.Name, kw)
			}
			if dt.Params != nil {
				t.Errorf("Params = %v, want nil", dt.Params)
			}
		})
	}
}

func TestParseDataType_NumberWithParams(t *testing.T) {
	cases := []struct {
		input      string
		wantName   string
		wantParams []int
	}{
		{"NUMBER(38, 0)", "NUMBER", []int{38, 0}},
		{"NUMERIC(10)", "NUMERIC", []int{10}},
		{"DECIMAL(18, 2)", "DECIMAL", []int{18, 2}},
		{"NUMBER", "NUMBER", nil},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			dt, err := testParseDataType(c.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != ast.TypeNumber {
				t.Errorf("Kind = %v, want TypeNumber", dt.Kind)
			}
			if len(dt.Params) != len(c.wantParams) {
				t.Fatalf("Params = %v, want %v", dt.Params, c.wantParams)
			}
			for i, p := range dt.Params {
				if p != c.wantParams[i] {
					t.Errorf("Params[%d] = %d, want %d", i, p, c.wantParams[i])
				}
			}
		})
	}
}

func TestParseDataType_FloatAliases(t *testing.T) {
	for _, kw := range []string{"FLOAT", "FLOAT4", "FLOAT8", "REAL"} {
		t.Run(kw, func(t *testing.T) {
			dt, err := testParseDataType(kw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != ast.TypeFloat {
				t.Errorf("Kind = %v, want TypeFloat", dt.Kind)
			}
		})
	}
}

func TestParseDataType_DoublePrecision(t *testing.T) {
	dt, err := testParseDataType("DOUBLE PRECISION")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeFloat {
		t.Errorf("Kind = %v, want TypeFloat", dt.Kind)
	}
	if dt.Name != "DOUBLE PRECISION" {
		t.Errorf("Name = %q, want 'DOUBLE PRECISION'", dt.Name)
	}
}

func TestParseDataType_DoubleAlone(t *testing.T) {
	dt, err := testParseDataType("DOUBLE")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeFloat || dt.Name != "DOUBLE" {
		t.Errorf("got Kind=%v Name=%q, want TypeFloat DOUBLE", dt.Kind, dt.Name)
	}
}

func TestParseDataType_CharVarying(t *testing.T) {
	for _, input := range []string{"CHAR VARYING", "NCHAR VARYING"} {
		t.Run(input, func(t *testing.T) {
			dt, err := testParseDataType(input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != ast.TypeVarchar {
				t.Errorf("Kind = %v, want TypeVarchar", dt.Kind)
			}
			if dt.Name != input {
				t.Errorf("Name = %q, want %q", dt.Name, input)
			}
		})
	}
}

func TestParseDataType_CharVaryingWithLength(t *testing.T) {
	dt, err := testParseDataType("CHAR VARYING(100)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeVarchar || dt.Name != "CHAR VARYING" {
		t.Errorf("got Kind=%v Name=%q", dt.Kind, dt.Name)
	}
	if len(dt.Params) != 1 || dt.Params[0] != 100 {
		t.Errorf("Params = %v, want [100]", dt.Params)
	}
}

func TestParseDataType_StringTypes(t *testing.T) {
	for _, kw := range []string{"VARCHAR", "NVARCHAR", "NVARCHAR2", "STRING", "TEXT"} {
		t.Run(kw, func(t *testing.T) {
			dt, err := testParseDataType(kw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != ast.TypeVarchar {
				t.Errorf("Kind = %v, want TypeVarchar", dt.Kind)
			}
		})
	}
}

func TestParseDataType_VarcharWithLength(t *testing.T) {
	dt, err := testParseDataType("VARCHAR(100)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeVarchar {
		t.Errorf("Kind = %v, want TypeVarchar", dt.Kind)
	}
	if len(dt.Params) != 1 || dt.Params[0] != 100 {
		t.Errorf("Params = %v, want [100]", dt.Params)
	}
}

func TestParseDataType_CharTypes(t *testing.T) {
	for _, kw := range []string{"CHAR", "NCHAR", "CHARACTER"} {
		t.Run(kw, func(t *testing.T) {
			dt, err := testParseDataType(kw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != ast.TypeChar {
				t.Errorf("Kind = %v, want TypeChar", dt.Kind)
			}
		})
	}
}

func TestParseDataType_CharWithLength(t *testing.T) {
	dt, err := testParseDataType("CHAR(10)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeChar || len(dt.Params) != 1 || dt.Params[0] != 10 {
		t.Errorf("got Kind=%v Params=%v, want TypeChar [10]", dt.Kind, dt.Params)
	}
}

func TestParseDataType_Binary(t *testing.T) {
	for _, tc := range []struct {
		input string
		kind  ast.TypeKind
	}{
		{"BINARY", ast.TypeBinary},
		{"BINARY(16)", ast.TypeBinary},
		{"VARBINARY", ast.TypeVarbinary},
		{"VARBINARY(256)", ast.TypeVarbinary},
	} {
		t.Run(tc.input, func(t *testing.T) {
			dt, err := testParseDataType(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != tc.kind {
				t.Errorf("Kind = %v, want %v", dt.Kind, tc.kind)
			}
		})
	}
}

func TestParseDataType_TimestampVariants(t *testing.T) {
	cases := []struct {
		input    string
		wantKind ast.TypeKind
	}{
		{"TIMESTAMP", ast.TypeTimestamp},
		{"TIMESTAMP(9)", ast.TypeTimestamp},
		{"TIMESTAMP_LTZ", ast.TypeTimestampLTZ},
		{"TIMESTAMP_LTZ(9)", ast.TypeTimestampLTZ},
		{"TIMESTAMPLTZ", ast.TypeTimestampLTZ},
		{"TIMESTAMP_NTZ", ast.TypeTimestampNTZ},
		{"TIMESTAMP_NTZ(6)", ast.TypeTimestampNTZ},
		{"TIMESTAMPNTZ", ast.TypeTimestampNTZ},
		{"TIMESTAMP_TZ", ast.TypeTimestampTZ},
		{"TIMESTAMP_TZ(3)", ast.TypeTimestampTZ},
		{"TIMESTAMPTZ", ast.TypeTimestampTZ},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			dt, err := testParseDataType(c.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != c.wantKind {
				t.Errorf("Kind = %v, want %v", dt.Kind, c.wantKind)
			}
		})
	}
}

func TestParseDataType_TimeWithPrecision(t *testing.T) {
	dt, err := testParseDataType("TIME(9)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeTime || len(dt.Params) != 1 || dt.Params[0] != 9 {
		t.Errorf("got Kind=%v Params=%v, want TypeTime [9]", dt.Kind, dt.Params)
	}
}

func TestParseDataType_DateTime(t *testing.T) {
	dt, err := testParseDataType("DATETIME")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeDateTime {
		t.Errorf("Kind = %v, want TypeDateTime", dt.Kind)
	}
}

func TestParseDataType_Boolean(t *testing.T) {
	dt, err := testParseDataType("BOOLEAN")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeBoolean {
		t.Errorf("Kind = %v, want TypeBoolean", dt.Kind)
	}
}

func TestParseDataType_SemiStructured(t *testing.T) {
	for _, tc := range []struct {
		input string
		kind  ast.TypeKind
	}{
		{"VARIANT", ast.TypeVariant},
		{"OBJECT", ast.TypeObject},
		{"GEOGRAPHY", ast.TypeGeography},
		{"GEOMETRY", ast.TypeGeometry},
	} {
		t.Run(tc.input, func(t *testing.T) {
			dt, err := testParseDataType(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != tc.kind {
				t.Errorf("Kind = %v, want %v", dt.Kind, tc.kind)
			}
		})
	}
}

func TestParseDataType_ArrayUntyped(t *testing.T) {
	dt, err := testParseDataType("ARRAY")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeArray {
		t.Errorf("Kind = %v, want TypeArray", dt.Kind)
	}
	if dt.ElementType != nil {
		t.Errorf("ElementType = %+v, want nil", dt.ElementType)
	}
}

func TestParseDataType_ArrayTyped(t *testing.T) {
	dt, err := testParseDataType("ARRAY(VARCHAR)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeArray {
		t.Errorf("Kind = %v, want TypeArray", dt.Kind)
	}
	if dt.ElementType == nil {
		t.Fatal("ElementType is nil, want *TypeName")
	}
	if dt.ElementType.Kind != ast.TypeVarchar {
		t.Errorf("ElementType.Kind = %v, want TypeVarchar", dt.ElementType.Kind)
	}
}

func TestParseDataType_ArrayNested(t *testing.T) {
	dt, err := testParseDataType("ARRAY(NUMBER(10, 2))")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Kind != ast.TypeArray || dt.ElementType == nil {
		t.Fatalf("got Kind=%v ElementType=%v", dt.Kind, dt.ElementType)
	}
	if dt.ElementType.Kind != ast.TypeNumber {
		t.Errorf("ElementType.Kind = %v, want TypeNumber", dt.ElementType.Kind)
	}
	if len(dt.ElementType.Params) != 2 || dt.ElementType.Params[0] != 10 || dt.ElementType.Params[1] != 2 {
		t.Errorf("ElementType.Params = %v, want [10, 2]", dt.ElementType.Params)
	}
}

func TestParseDataType_Vector(t *testing.T) {
	cases := []struct {
		input    string
		elemKind ast.TypeKind
		dim      int
	}{
		{"VECTOR(INT, 256)", ast.TypeInt, 256},
		{"VECTOR(FLOAT, 768)", ast.TypeFloat, 768},
		{"VECTOR(FLOAT4, 128)", ast.TypeFloat, 128},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			dt, err := testParseDataType(c.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dt.Kind != ast.TypeVector {
				t.Errorf("Kind = %v, want TypeVector", dt.Kind)
			}
			if dt.ElementType == nil || dt.ElementType.Kind != c.elemKind {
				t.Errorf("ElementType = %+v, want Kind=%v", dt.ElementType, c.elemKind)
			}
			if dt.VectorDim != c.dim {
				t.Errorf("VectorDim = %d, want %d", dt.VectorDim, c.dim)
			}
		})
	}
}

func TestParseDataType_Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"reserved word", "SELECT"},
		{"missing close paren", "NUMBER(38"},
		{"vector missing dim", "VECTOR(INT)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := testParseDataType(c.input)
			if err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestParseDataType_Freestanding(t *testing.T) {
	dt, errs := ParseDataType("VARCHAR(100)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	if dt.Kind != ast.TypeVarchar || len(dt.Params) != 1 || dt.Params[0] != 100 {
		t.Errorf("got Kind=%v Params=%v", dt.Kind, dt.Params)
	}
}

func TestParseDataType_FreestandingTrailing(t *testing.T) {
	dt, errs := ParseDataType("INT foo")
	if dt == nil {
		t.Fatal("expected non-nil TypeName")
	}
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "unexpected token") {
		t.Errorf("expected 'unexpected token' error, got %+v", errs)
	}
}

func TestParseDataType_LocSpanning(t *testing.T) {
	// "DOUBLE PRECISION" — Loc should span both words.
	dt, err := testParseDataType("DOUBLE PRECISION")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// "DOUBLE" = 6 chars at 0..5, " " at 6, "PRECISION" at 7..15.
	// Loc should be {0, 16}.
	if dt.Loc.Start != 0 || dt.Loc.End != 16 {
		t.Errorf("Loc = %+v, want {0, 16}", dt.Loc)
	}
}

func TestParseDataType_LocWithParams(t *testing.T) {
	// "VARCHAR(100)" — Loc should span from V to closing ).
	dt, err := testParseDataType("VARCHAR(100)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Loc.Start != 0 || dt.Loc.End != 12 {
		t.Errorf("Loc = %+v, want {0, 12}", dt.Loc)
	}
}

// parseWholeType parses input as one data type and checks that its Loc spans
// the input.
func parseWholeType(t *testing.T, input string) *ast.TypeName {
	t.Helper()
	dt, errs := ParseDataType(input)
	if len(errs) > 0 {
		t.Fatalf("ParseDataType(%q): %v", input, errs)
	}
	if want := (ast.Loc{Start: 0, End: len(input)}); dt.Loc != want {
		t.Errorf("%q: Loc = %+v, want %+v", input, dt.Loc, want)
	}
	return dt
}

func TestParseDataType_NewerBuiltins(t *testing.T) {
	cases := []struct {
		input  string
		kind   ast.TypeKind
		name   string
		params []int
	}{
		{"DECFLOAT", ast.TypeDecfloat, "DECFLOAT", nil},
		{"DECFLOAT(38)", ast.TypeDecfloat, "DECFLOAT", []int{38}},
		{"UUID", ast.TypeUUID, "UUID", nil},
		{"IPADDRESS", ast.TypeIPAddress, "IPADDRESS", nil},
		{"FILE", ast.TypeFile, "FILE", nil},
		{"TIMESTAMP WITH TIME ZONE", ast.TypeTimestampTZ, "TIMESTAMP WITH TIME ZONE", nil},
		{"TIMESTAMP WITH LOCAL TIME ZONE", ast.TypeTimestampLTZ, "TIMESTAMP WITH LOCAL TIME ZONE", nil},
		{"TIMESTAMP WITHOUT TIME ZONE", ast.TypeTimestampNTZ, "TIMESTAMP WITHOUT TIME ZONE", nil},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			dt := parseWholeType(t, c.input)
			if dt.Kind != c.kind || dt.Name != c.name || !slices.Equal(dt.Params, c.params) {
				t.Errorf("got %v %q %v, want %v %q %v", dt.Kind, dt.Name, dt.Params, c.kind, c.name, c.params)
			}
		})
	}
}

func TestParseDataType_Interval(t *testing.T) {
	cases := []struct {
		input string
		want  ast.IntervalQualifier
	}{
		{"INTERVAL YEAR", ast.IntervalQualifier{From: "YEAR", Precision: -1, FractionalPrecision: -1}},
		{"INTERVAL YEAR(2) TO MONTH", ast.IntervalQualifier{From: "YEAR", To: "MONTH", Precision: 2, FractionalPrecision: -1}},
		{"INTERVAL MONTH(2)", ast.IntervalQualifier{From: "MONTH", Precision: 2, FractionalPrecision: -1}},
		{"interval day", ast.IntervalQualifier{From: "DAY", Precision: -1, FractionalPrecision: -1}},
		{"INTERVAL DAY TO HOUR", ast.IntervalQualifier{From: "DAY", To: "HOUR", Precision: -1, FractionalPrecision: -1}},
		{"INTERVAL DAY TO MINUTE", ast.IntervalQualifier{From: "DAY", To: "MINUTE", Precision: -1, FractionalPrecision: -1}},
		{"INTERVAL DAY(3) TO SECOND(6)", ast.IntervalQualifier{From: "DAY", To: "SECOND", Precision: 3, FractionalPrecision: 6}},
		{"INTERVAL HOUR TO MINUTE", ast.IntervalQualifier{From: "HOUR", To: "MINUTE", Precision: -1, FractionalPrecision: -1}},
		{"INTERVAL HOUR(2) TO SECOND(0)", ast.IntervalQualifier{From: "HOUR", To: "SECOND", Precision: 2, FractionalPrecision: 0}},
		{"INTERVAL MINUTE TO SECOND", ast.IntervalQualifier{From: "MINUTE", To: "SECOND", Precision: -1, FractionalPrecision: -1}},
		{"INTERVAL SECOND", ast.IntervalQualifier{From: "SECOND", Precision: -1, FractionalPrecision: -1}},
		{"INTERVAL SECOND(5, 6)", ast.IntervalQualifier{From: "SECOND", Precision: 5, FractionalPrecision: 6}},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			dt := parseWholeType(t, c.input)
			if dt.Kind != ast.TypeInterval || dt.Interval == nil {
				t.Fatalf("got %v, Interval %v", dt.Kind, dt.Interval)
			}
			if *dt.Interval != c.want {
				t.Errorf("Interval = %+v, want %+v", *dt.Interval, c.want)
			}
		})
	}
}

func TestParseDataType_UserDefined(t *testing.T) {
	cases := []struct{ input, database, schema, name string }{
		{"AGE", "", "", "AGE"},
		{`"a b"`, "", "", "a b"},
		{`"DATE"`, "", "", "DATE"},
		{"PUBLIC.T", "", "PUBLIC", "T"},
		{"TEXT.T", "", "TEXT", "T"},
		{`S."a b"`, "", "S", "a b"},
		{`D.S."a b"`, "D", "S", "a b"},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			dt := parseWholeType(t, c.input)
			if dt.Kind != ast.TypeUserDefined || dt.Name != c.input || dt.UserType == nil {
				t.Fatalf("got %v %q, UserType %v", dt.Kind, dt.Name, dt.UserType)
			}
			if u := dt.UserType; u.Database.Name != c.database || u.Schema.Name != c.schema || u.Name.Name != c.name {
				t.Errorf("UserType = %+v", *u)
			}
		})
	}
}

func TestParseDataType_Structured(t *testing.T) {
	if dt := parseWholeType(t, "OBJECT"); dt.Kind != ast.TypeObject || dt.Fields != nil {
		t.Errorf("OBJECT: %v, Fields %v", dt.Kind, dt.Fields)
	}
	if dt := parseWholeType(t, "OBJECT()"); dt.Kind != ast.TypeObject || dt.Fields == nil || len(dt.Fields) != 0 {
		t.Errorf("OBJECT(): %v, Fields %v", dt.Kind, dt.Fields)
	}

	input := `OBJECT(city VARCHAR NOT NULL, "a b" S.T)`
	dt := parseWholeType(t, input)
	if len(dt.Fields) != 2 {
		t.Fatalf("Fields = %v", dt.Fields)
	}
	city, ab := dt.Fields[0], dt.Fields[1]
	if city.Name.Name != "city" || city.Type.Kind != ast.TypeVarchar || !city.NotNull {
		t.Errorf("first field = %+v", *city)
	}
	if got := input[city.Loc.Start:city.Loc.End]; got != "city VARCHAR NOT NULL" {
		t.Errorf("first field's text = %q", got)
	}
	if ab.Name.Name != "a b" || ab.Type.Kind != ast.TypeUserDefined || ab.NotNull {
		t.Errorf("second field = %+v", *ab)
	}

	if dt := parseWholeType(t, "ARRAY(INT NOT NULL)"); dt.ElementType.Kind != ast.TypeInt || !dt.ElementNotNull {
		t.Errorf("ARRAY(INT NOT NULL) = %+v", *dt)
	}
	dt = parseWholeType(t, "MAP(NUMBER(38, 0), ARRAY(INT) NOT NULL)")
	if dt.Kind != ast.TypeMap || dt.KeyType.Kind != ast.TypeNumber || dt.ElementType.Kind != ast.TypeArray || !dt.ElementNotNull {
		t.Errorf("MAP = %+v", *dt)
	}
	if dt := parseWholeType(t, "PERIOD(TIMESTAMP_NTZ(9))"); dt.Kind != ast.TypePeriod || dt.ElementType.Kind != ast.TypeTimestampNTZ {
		t.Errorf("PERIOD = %+v", *dt)
	}
}

func TestParseDataType_Refused(t *testing.T) {
	for _, input := range []string{
		"SELECT", "TABLE", "1", "'INT'", "S.", "D.S.T.X", "AGE(3)", "UUID(1)",
		"DECFLOAT()", "DECFLOAT(10)", "DECFLOAT(38, 0)",
		"INTERVAL", "INTERVAL DAYS", "INTERVAL WEEK", "INTERVAL '1' DAY", "INTERVAL DAY(1, 2)",
		"INTERVAL MONTH TO YEAR", "INTERVAL YEAR TO DAY", "INTERVAL DAY TO", "INTERVAL DAY TO HOUR(2)",
		"MAP", "MAP()", "MAP(INT)", "MAP(FLOAT, INT)", "MAP(NUMBER(10, 2), INT)", "MAP(VARCHAR NOT NULL, INT)",
		"OBJECT(INT)", "OBJECT(a INT,)", "OBJECT(, a INT)", "OBJECT(a INT NOT)", "ARRAY()", "ARRAY(INT NULL)",
		"PERIOD", "PERIOD(INT)", "TIMESTAMP WITH ZONE", "TIMESTAMP WITHOUT LOCAL TIME ZONE",
	} {
		if dt, errs := ParseDataType(input); len(errs) == 0 {
			t.Errorf("ParseDataType(%q) = %+v, want an error", input, *dt)
		}
	}
}

// TestDataTypesInStatements parses the types where statements write them.
func TestDataTypesInStatements(t *testing.T) {
	for _, sql := range []string{
		"SELECT 1::DECFLOAT",
		"SELECT X::PUBLIC.T AS Y FROM Z",
		"SELECT 10::AGE::VARCHAR",
		"SELECT CAST('1' AS INTERVAL DAY), TRY_CAST('1' AS DECFLOAT(38))",
		`CREATE FUNCTION D.S.F(X S."a b") RETURNS INT AS '1'`,
		"CREATE FUNCTION D.S.F(X OBJECT()) RETURNS OBJECT(A INT) AS '1'",
		"DROP FUNCTION F(OBJECT(), S.T, INTERVAL DAY TO SECOND)",
		"GRANT USAGE ON FUNCTION F(UUID, S.T) TO ROLE R",
		"CREATE TABLE T (A DECFLOAT NOT NULL, B UUID, C INTERVAL DAY DEFAULT NULL, D PUBLIC.T NOT NULL, E MAP(VARCHAR, INT))",
		"CREATE TABLE T (A TIMESTAMP WITH TAG (X = 'a'), B TIMESTAMP WITH TIME ZONE)",
		"CREATE TYPE PATH AS OBJECT(RELATIVE BOOLEAN, SEGMENTS ARRAY(STRING))",
		"ALTER TABLE T ALTER COLUMN C SET DATA TYPE S.T",
	} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q): %v", sql, err)
		}
	}
}

// TestMissingDataType checks that the clause after a missing type is not read
// as a user-defined type.
func TestMissingDataType(t *testing.T) {
	for _, sql := range []string{
		"CREATE FUNCTION F() RETURNS LANGUAGE JAVASCRIPT AS 's'",
		"CREATE PROCEDURE P() RETURNS LANGUAGE SQL AS 's'",
		"ALTER TABLE T ALTER C DEFAULT",
		"CREATE TABLE T (A NOT NULL, B S.) ",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) succeeded, want an error", sql)
		}
	}
}

func TestTypedLiteral(t *testing.T) {
	for input, kind := range map[string]ast.TypeKind{
		"DATE '2020-01-01'":                                                  ast.TypeDate,
		"TIME '10:03:56'":                                                    ast.TypeTime,
		"TIMESTAMP '2024-08-15 10:59:43'":                                    ast.TypeTimestamp,
		"DECFLOAT '123e7000'":                                                ast.TypeDecfloat,
		"IPADDRESS '2001:db8::1'":                                            ast.TypeIPAddress,
		"UUID '00000000-0000-0000-0000-0'":                                   ast.TypeUUID,
		"PERIOD(DATE) '[2024-01-01, 2024-12-31)'":                            ast.TypePeriod,
		"PERIOD(TIME(0)) '[09:00:00, 17:00:00)'":                             ast.TypePeriod,
		"PERIOD(TIMESTAMP_NTZ) '[2024-01-01 09:00:00, 2024-01-01 17:00:00)'": ast.TypePeriod,
	} {
		node, errs := ParseExpr(input)
		if len(errs) > 0 {
			t.Errorf("ParseExpr(%q): %v", input, errs)
			continue
		}
		lit, ok := node.(*ast.TypedLiteral)
		if !ok {
			t.Errorf("ParseExpr(%q) = %T", input, node)
			continue
		}
		if lit.Type.Kind != kind || lit.Loc != (ast.Loc{Start: 0, End: len(input)}) ||
			input[lit.Value.Loc.Start:lit.Value.Loc.End] != "'"+lit.Value.Value+"'" {
			t.Errorf("%q: %v %+v %+v", input, lit.Type.Kind, lit.Loc, *lit.Value)
		}
	}

	if node, errs := ParseExpr("F(DATE '2020-01-01')"); len(errs) > 0 {
		t.Errorf("as an argument: %v", errs)
	} else if _, ok := node.(*ast.FuncCallExpr); !ok {
		t.Errorf("as an argument: %T", node)
	}
	for _, sql := range []string{
		"SELECT DATEADD(DAY, 1, DATE '2020-01-01')",
		"SELECT DATE, TIME AS T, DATE('2020-01-01') FROM X WHERE DATE = DATE '2020-01-01'",
	} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q): %v", sql, err)
		}
	}
	// Any word that may name a type starts one, but some built-in types do not.
	mustParseOne(t, "SELECT nope 's' AS a, b 's' || c")
	requireParseErrors(t, `SELECT "nope" 's'`, "SELECT a.b 's'", "SELECT a 's' 't'", "SELECT VARCHAR 's'", "SELECT INTEGER 's'", "SELECT TABLE 's'")
}

func TestKeywordNamesNoType(t *testing.T) {
	for _, sql := range []string{"SELECT 1::foo", `SELECT 1::"ADD"`, "SELECT 1::add.b", "CREATE TABLE t (a data)"} {
		mustParseOne(t, sql)
	}
	requireParseErrors(t, "SELECT 1::add", "CREATE TABLE t (a comment)", "SELECT CAST(1 AS stage)")
}

// TestPeriodCall checks that PERIOD without a string after it stays a call.
func TestPeriodCall(t *testing.T) {
	for _, input := range []string{"PERIOD(DATE)", "PERIOD(A, B)", "PERIOD()", "PERIOD(DATE + 1)"} {
		node, errs := ParseExpr(input)
		if len(errs) > 0 {
			t.Errorf("ParseExpr(%q): %v", input, errs)
		} else if _, ok := node.(*ast.FuncCallExpr); !ok {
			t.Errorf("ParseExpr(%q) = %T, want a call", input, node)
		}
	}
	for _, input := range []string{"PERIOD(INT) '[1, 2)'", "PERIOD '[2024-01-01, 2024-12-31)'"} {
		if node, errs := ParseExpr(input); len(errs) == 0 {
			t.Errorf("ParseExpr(%q) = %T, want an error", input, node)
		}
	}
}

func TestIntervalLiteral(t *testing.T) {
	cases := []struct {
		input string
		want  *ast.IntervalQualifier
	}{
		{"INTERVAL '1 day'", nil},
		{"INTERVAL '1 year, 3 quarters'", nil},
		{"INTERVAL '5' YEAR(2)", &ast.IntervalQualifier{From: "YEAR", Precision: 2, FractionalPrecision: -1}},
		{"INTERVAL '1-08' YEAR(3) TO MONTH", &ast.IntervalQualifier{From: "YEAR", To: "MONTH", Precision: 3, FractionalPrecision: -1}},
		{"INTERVAL '-5' MONTH(2)", &ast.IntervalQualifier{From: "MONTH", Precision: 2, FractionalPrecision: -1}},
		{"INTERVAL '3' DAY", &ast.IntervalQualifier{From: "DAY", Precision: -1, FractionalPrecision: -1}},
		{"INTERVAL '1 day' DAY(2)", &ast.IntervalQualifier{From: "DAY", Precision: 2, FractionalPrecision: -1}},
		{"INTERVAL '3' DAYS", &ast.IntervalQualifier{From: "DAY", Precision: -1, FractionalPrecision: -1}},
		{"INTERVAL '02 23:08:23.275' DAY(2) TO SECOND(3)", &ast.IntervalQualifier{From: "DAY", To: "SECOND", Precision: 2, FractionalPrecision: 3}},
		{"INTERVAL '4.3' SECOND(5, 6)", &ast.IntervalQualifier{From: "SECOND", Precision: 5, FractionalPrecision: 6}},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			node, errs := ParseExpr(c.input)
			if len(errs) > 0 {
				t.Fatal(errs)
			}
			iv, ok := node.(*ast.IntervalExpr)
			if !ok {
				t.Fatalf("got %T", node)
			}
			if !reflect.DeepEqual(iv.Qualifier, c.want) {
				t.Errorf("Qualifier = %+v, want %+v", iv.Qualifier, c.want)
			}
			if want := (ast.Loc{Start: 0, End: len(c.input)}); iv.Loc != want {
				t.Errorf("Loc = %+v, want %+v", iv.Loc, want)
			}
		})
	}
	for _, input := range []string{
		"INTERVAL '1' MONTH TO YEAR", "INTERVAL '1' DAY TO", "INTERVAL '1' DAY(1, 2)", "INTERVAL '1' DAY()",
	} {
		if node, errs := ParseExpr(input); len(errs) == 0 {
			t.Errorf("ParseExpr(%q) = %T, want an error", input, node)
		}
	}
}

func TestIntervalLiteralAlias(t *testing.T) {
	for sql, alias := range map[string]string{
		"SELECT INTERVAL '1' DAY":          "",
		"SELECT INTERVAL '1' DAY D":        "D",
		"SELECT INTERVAL '1' DAY AS DAY":   "DAY",
		"SELECT INTERVAL '1 day' D":        "D",
		"SELECT INTERVAL '1 day' DAY":      "",
		"SELECT INTERVAL '1 day' DAY AS D": "D",
		"SELECT INTERVAL '1 week' WEEK":    "WEEK",
		"SELECT INTERVAL '1 day' AS HOURS": "HOURS",
	} {
		file, err := Parse(sql)
		if err != nil {
			t.Errorf("Parse(%q): %v", sql, err)
			continue
		}
		if got := file.Stmts[0].(*ast.SelectStmt).Targets[0].Alias.Name; got != alias {
			t.Errorf("%q: alias %q, want %q", sql, got, alias)
		}
	}
	for _, sql := range []string{
		"SELECT F(INTERVAL '1' DAY), D + INTERVAL '1-08' YEAR(3) TO MONTH FROM T",
		"SELECT SUM(X) OVER (ORDER BY D RANGE BETWEEN INTERVAL '1' DAY PRECEDING AND CURRENT ROW) FROM T",
		"SELECT INTERVAL FROM T",
		"INSERT INTO T VALUES (1, PERIOD(DATE) '[2020-01-15, 2023-06-30)')",
	} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q): %v", sql, err)
		}
	}
}
