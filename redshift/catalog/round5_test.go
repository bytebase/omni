package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// =============================================================================
// Phase 1: Schema reserved name validation
// =============================================================================

func TestCreateSchemaReservedPrefix(t *testing.T) {
	c := New()
	err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "pg_test"})
	assertErrorCode(t, err, CodeReservedName)
}

func TestCreateSchemaPgCatalog(t *testing.T) {
	c := New()
	err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "pg_catalog"})
	assertErrorCode(t, err, CodeReservedName)
}

func TestCreateSchemaNormalName(t *testing.T) {
	c := New()
	err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "my_schema"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateSchemaPgPrefixLong(t *testing.T) {
	c := New()
	err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "pg_temp_123"})
	assertErrorCode(t, err, CodeReservedName)
}

// =============================================================================
// Phase 2: View validations
// =============================================================================

func TestDefineViewNormalPersistence(t *testing.T) {
	c := New()
	createTestTable(t, c)

	stmt := makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil)
	err := c.DefineView(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

// =============================================================================
// Phase 7: Function parameter mode filtering
// =============================================================================

func TestFunctionOutParamNotInSignature(t *testing.T) {
	c := New()

	// Create function with IN + OUT params: f(IN int4, OUT text).
	// The signature should only include int4.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
			},
			&nodes.FunctionParameter{
				Name:    "b",
				ArgType: makeTypeNameNode(TypeName{Name: "text", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_OUT,
			},
		}},
		ReturnType: makeTypeNameNode(TypeName{Name: "text", TypeMod: -1}),
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT 'x'"}}}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	// Now create another function f(int4, text) with IN, IN — different signature.
	stmt2 := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
			},
			&nodes.FunctionParameter{
				Name:    "b",
				ArgType: makeTypeNameNode(TypeName{Name: "text", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
			},
		}},
		ReturnType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT 1"}}}},
		}},
	}
	err = c.CreateFunctionStmt(stmt2)
	if err != nil {
		t.Fatal("should not conflict: OUT param excluded from signature")
	}

	// But creating f(int4) IN should conflict with f(IN int4, OUT text).
	stmt3 := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
			},
		}},
		ReturnType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT 1"}}}},
		}},
	}
	err = c.CreateFunctionStmt(stmt3)
	assertErrorCode(t, err, CodeDuplicateFunction)
}

func TestFunctionVariadicIncludedInSignature(t *testing.T) {
	c := New()

	// VARIADIC param IS included in signature.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "g"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1, IsArray: true}),
				Mode:    nodes.FUNC_PARAM_VARIADIC,
			},
		}},
		ReturnType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT 1"}}}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

// =============================================================================
// Helper
// =============================================================================
