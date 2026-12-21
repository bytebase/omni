package parsertest

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// =============================================================================
// CREATE AGGREGATE tests
// =============================================================================

// TestCreateAggregateNewStyle tests: CREATE AGGREGATE myagg(integer) (SFUNC = int4_avg_accum, STYPE = _int8)
func TestCreateAggregateNewStyle(t *testing.T) {
	input := "CREATE AGGREGATE myagg(integer) (SFUNC = int4_avg_accum, STYPE = _int8)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	if result == nil || len(result.Items) != 1 {
		t.Fatal("expected 1 statement")
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Kind != nodes.OBJECT_AGGREGATE {
		t.Errorf("expected OBJECT_AGGREGATE, got %d", stmt.Kind)
	}
	if stmt.Oldstyle {
		t.Error("expected Oldstyle=false")
	}
	if stmt.Defnames == nil || len(stmt.Defnames.Items) != 1 {
		t.Fatal("expected 1 name component")
	}
	if stmt.Defnames.Items[0].(*nodes.String).Str != "myagg" {
		t.Errorf("expected 'myagg', got %q", stmt.Defnames.Items[0].(*nodes.String).Str)
	}
	if stmt.Args == nil || len(stmt.Args.Items) == 0 {
		t.Fatal("expected aggregate args")
	}
	if stmt.Definition == nil || len(stmt.Definition.Items) < 2 {
		t.Fatal("expected at least 2 definition elements")
	}
}

// TestCreateAggregateMultiArg tests: CREATE AGGREGATE myagg(integer, integer) (SFUNC = f, STYPE = int8)
func TestCreateAggregateMultiArg(t *testing.T) {
	input := "CREATE AGGREGATE myagg(integer, integer) (SFUNC = f, STYPE = int8)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Kind != nodes.OBJECT_AGGREGATE {
		t.Errorf("expected OBJECT_AGGREGATE, got %d", stmt.Kind)
	}
	if stmt.Args == nil || len(stmt.Args.Items) < 2 {
		t.Fatal("expected at least 2 aggregate args")
	}
}

// TestCreateAggregateStar tests: CREATE AGGREGATE myagg(*) (SFUNC = f, STYPE = int8)
func TestCreateAggregateStar(t *testing.T) {
	input := "CREATE AGGREGATE myagg(*) (SFUNC = f, STYPE = int8)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Kind != nodes.OBJECT_AGGREGATE {
		t.Errorf("expected OBJECT_AGGREGATE, got %d", stmt.Kind)
	}
	// Args should have marker for star
	if stmt.Args == nil {
		t.Fatal("expected aggregate args (star marker)")
	}
}

// TestCreateAggregateOldStyle tests: CREATE AGGREGATE myagg(basetype = integer, sfunc = f, stype = int8)
func TestCreateAggregateOldStyle(t *testing.T) {
	input := "CREATE AGGREGATE myagg(basetype = integer, sfunc = f, stype = int8)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Kind != nodes.OBJECT_AGGREGATE {
		t.Errorf("expected OBJECT_AGGREGATE, got %d", stmt.Kind)
	}
	if !stmt.Oldstyle {
		t.Error("expected Oldstyle=true")
	}
	if stmt.Definition == nil || len(stmt.Definition.Items) < 3 {
		t.Fatal("expected at least 3 definition elements")
	}
}

// TestCreateAggregateOrReplace tests: CREATE OR REPLACE AGGREGATE myagg(integer) (SFUNC = f, STYPE = int8)
func TestCreateAggregateOrReplace(t *testing.T) {
	input := "CREATE OR REPLACE AGGREGATE myagg(integer) (SFUNC = f, STYPE = int8)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if !stmt.Replace {
		t.Error("expected Replace=true")
	}
}

// TestCreateAggregateOrderedSetArgs holds the one place Redshift's aggr_args
// follows PostgreSQL's makeOrderedSetArgs: one VARIADIC argument closing
// both of an ordered-set aggregate's lists stands for both. The lists
// PostgreSQL refuses after a VARIADIC direct argument, and output
// arguments, stay accepted, as Redshift documents no ordered-set aggregate.
func TestCreateAggregateOrderedSetArgs(t *testing.T) {
	for _, tc := range []struct {
		sql       string
		nargs     int
		numDirect int64
	}{
		{`CREATE AGGREGATE a (VARIADIC "any" ORDER BY VARIADIC "any") (SFUNC = f, STYPE = internal)`, 1, 1},
		{`CREATE AGGREGATE a (float8 ORDER BY anyelement) (SFUNC = f, STYPE = internal)`, 2, 1},
		{`CREATE AGGREGATE a (VARIADIC int[] ORDER BY int) (SFUNC = f, STYPE = int)`, 2, 1},
		{`CREATE AGGREGATE a (VARIADIC "any" ORDER BY VARIADIC int[]) (SFUNC = f, STYPE = internal)`, 2, 1},
		{`CREATE AGGREGATE a (OUT x integer) (SFUNC = f, STYPE = integer)`, 1, -1},
	} {
		result, err := parse(tc.sql)
		if err != nil {
			t.Fatalf("%s: %v", tc.sql, err)
		}
		args := result.Items[0].(*nodes.DefineStmt).Args
		list := args.Items[0].(*nodes.List)
		direct := args.Items[1].(*nodes.Integer).Ival
		if len(list.Items) != tc.nargs || direct != tc.numDirect {
			t.Errorf("%s: %d arguments, %d direct; want %d, %d", tc.sql, len(list.Items), direct, tc.nargs, tc.numDirect)
		}
	}
}

// =============================================================================
// CREATE OPERATOR tests
// =============================================================================

// TestCreateOperatorBasic tests: CREATE OPERATOR === (leftarg = text, rightarg = text, procedure = texteq)
func TestCreateOperatorBasic(t *testing.T) {
	input := "CREATE OPERATOR === (leftarg = text, rightarg = text, procedure = texteq)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Kind != nodes.OBJECT_OPERATOR {
		t.Errorf("expected OBJECT_OPERATOR, got %d", stmt.Kind)
	}
	if stmt.Defnames == nil || len(stmt.Defnames.Items) != 1 {
		t.Fatal("expected 1 name component for operator")
	}
	if stmt.Defnames.Items[0].(*nodes.String).Str != "===" {
		t.Errorf("expected '===', got %q", stmt.Defnames.Items[0].(*nodes.String).Str)
	}
	if stmt.Definition == nil || len(stmt.Definition.Items) < 3 {
		t.Fatal("expected at least 3 definition elements")
	}
}

// TestCreateOperatorPlus tests: CREATE OPERATOR + (leftarg = integer, rightarg = integer, procedure = int4pl)
func TestCreateOperatorPlus(t *testing.T) {
	input := "CREATE OPERATOR + (leftarg = integer, rightarg = integer, procedure = int4pl)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Kind != nodes.OBJECT_OPERATOR {
		t.Errorf("expected OBJECT_OPERATOR, got %d", stmt.Kind)
	}
	if stmt.Defnames.Items[0].(*nodes.String).Str != "+" {
		t.Errorf("expected '+', got %q", stmt.Defnames.Items[0].(*nodes.String).Str)
	}
}

// TestCreateOperatorSchemaQualified tests: CREATE OPERATOR myschema.+ (leftarg = integer, rightarg = integer, procedure = int4pl)
func TestCreateOperatorSchemaQualified(t *testing.T) {
	input := "CREATE OPERATOR myschema.+ (leftarg = integer, rightarg = integer, procedure = int4pl)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Kind != nodes.OBJECT_OPERATOR {
		t.Errorf("expected OBJECT_OPERATOR, got %d", stmt.Kind)
	}
	if stmt.Defnames == nil || len(stmt.Defnames.Items) != 2 {
		t.Fatalf("expected 2 name components, got %d", stmt.Defnames.Len())
	}
	if stmt.Defnames.Items[0].(*nodes.String).Str != "myschema" {
		t.Errorf("expected 'myschema', got %q", stmt.Defnames.Items[0].(*nodes.String).Str)
	}
	if stmt.Defnames.Items[1].(*nodes.String).Str != "+" {
		t.Errorf("expected '+', got %q", stmt.Defnames.Items[1].(*nodes.String).Str)
	}
}

// =============================================================================
// CREATE TYPE tests
// =============================================================================

// =============================================================================
// CREATE TEXT SEARCH tests
// =============================================================================

// =============================================================================
// CREATE COLLATION tests
// =============================================================================

// =============================================================================
// Additional edge case tests
// =============================================================================

// TestDefElemNoValue tests that def_elem without '=' works: CREATE TYPE t (PASSEDBYVALUE)
func TestDefElemNoValue(t *testing.T) {
	input := "CREATE AGGREGATE myagg (int) (PASSEDBYVALUE)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Definition == nil || len(stmt.Definition.Items) != 1 {
		t.Fatal("expected 1 definition element")
	}
	defElem := stmt.Definition.Items[0].(*nodes.DefElem)
	if defElem.Defname != "passedbyvalue" {
		t.Errorf("expected 'passedbyvalue', got %q", defElem.Defname)
	}
	if defElem.Arg != nil {
		t.Error("expected nil Arg for key-only def_elem")
	}
}

// TestDefElemNumericValue tests: CREATE AGGREGATE myagg (int) (INTERNALLENGTH = 16)
func TestDefElemNumericValue(t *testing.T) {
	input := "CREATE AGGREGATE myagg (int) (INTERNALLENGTH = 16)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Definition == nil || len(stmt.Definition.Items) != 1 {
		t.Fatal("expected 1 definition element")
	}
	defElem := stmt.Definition.Items[0].(*nodes.DefElem)
	if defElem.Defname != "internallength" {
		t.Errorf("expected 'internallength', got %q", defElem.Defname)
	}
}

// TestDefElemStringValue tests: CREATE AGGREGATE myagg (int) (SFUNC = simple, INITCOND = 'english')
func TestDefElemStringValue(t *testing.T) {
	input := "CREATE AGGREGATE myagg (int) (SFUNC = simple, INITCOND = 'english')"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.DefineStmt)
	if !ok {
		t.Fatalf("expected *nodes.DefineStmt, got %T", result.Items[0])
	}

	if stmt.Definition == nil || len(stmt.Definition.Items) != 2 {
		t.Fatal("expected 2 definition elements")
	}
	// Check second elem has string value
	defElem := stmt.Definition.Items[1].(*nodes.DefElem)
	if defElem.Defname != "initcond" {
		t.Errorf("expected 'initcond', got %q", defElem.Defname)
	}
	str, ok := defElem.Arg.(*nodes.String)
	if !ok {
		t.Fatalf("expected *nodes.String arg, got %T", defElem.Arg)
	}
	if str.Str != "english" {
		t.Errorf("expected 'english', got %q", str.Str)
	}
}
