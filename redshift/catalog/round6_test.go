package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// =============================================================================
// Phase 1: Function/Procedure Validations (functioncmds.go)
// =============================================================================

func TestFuncSetofParamRejected(t *testing.T) {
	c := New()
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	// Mark first param as SETOF.
	fp := stmt.Parameters.Items[0].(*nodes.FunctionParameter)
	fp.ArgType.Setof = true
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestProcSetofParamRejected(t *testing.T) {
	c := New()
	// Procedure with SETOF param.
	stmt := markCreateFunctionStmtAsProcedure(&nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "p"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}, Setof: true},
				Mode:    nodes.FUNC_PARAM_IN,
			},
		}},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "NULL"}}}},
		}},
	})
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestFuncVariadicMustBeLast(t *testing.T) {
	c := New()
	// VARIADIC param followed by another IN param.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1, IsArray: true}),
				Mode:    nodes.FUNC_PARAM_VARIADIC,
			},
			&nodes.FunctionParameter{
				Name:    "b",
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
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestFuncVariadicMustBeArray(t *testing.T) {
	c := New()
	// VARIADIC param with non-array type.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}), // not an array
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
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestFuncVariadicArrayOK(t *testing.T) {
	c := New()
	// VARIADIC param with array type should succeed.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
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

func TestFuncDuplicateParamName(t *testing.T) {
	c := New()
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "x",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
			},
			&nodes.FunctionParameter{
				Name:    "x",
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
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestFuncDuplicateNameINvsOUT_OK(t *testing.T) {
	c := New()
	// Same name for IN and OUT params is allowed.
	// With a single OUT param of type text, the return type must be text (not record).
	// pg: src/backend/commands/functioncmds.c — single OUT param determines return type
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "x",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
			},
			&nodes.FunctionParameter{
				Name:    "x",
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
}

func TestFuncDefaultParamOrdering(t *testing.T) {
	c := New()
	// Param with default followed by param without default.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
				Defexpr: &nodes.Integer{Ival: 42},
			},
			&nodes.FunctionParameter{
				Name:    "b",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
				// No default
			},
		}},
		ReturnType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT 1"}}}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestFuncDefaultParamOrderingOK(t *testing.T) {
	c := New()
	// Both params with defaults — OK.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
				Defexpr: &nodes.Integer{Ival: 42},
			},
			&nodes.FunctionParameter{
				Name:    "b",
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
				Defexpr: &nodes.Integer{Ival: 0},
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

func TestFuncNoBodyRejected(t *testing.T) {
	c := New()
	// No AS clause and no SqlBody.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				ArgType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				Mode:    nodes.FUNC_PARAM_IN,
			},
		}},
		ReturnType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestProcVolatilityRejected(t *testing.T) {
	c := New()
	// Procedure with IMMUTABLE should be rejected.
	stmt := markCreateFunctionStmtAsProcedure(&nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "p"}}},
		// No ReturnType → procedure
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "plpgsql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "BEGIN NULL; END;"}}}},
			&nodes.DefElem{Defname: "volatility", Arg: &nodes.String{Str: "immutable"}},
		}},
	})
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestProcStrictRejected(t *testing.T) {
	c := New()
	stmt := markCreateFunctionStmtAsProcedure(&nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "p"}}},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "plpgsql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "BEGIN NULL; END;"}}}},
			&nodes.DefElem{Defname: "strict", Arg: &nodes.Integer{Ival: 1}},
		}},
	})
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestProcParallelRejected(t *testing.T) {
	c := New()
	stmt := markCreateFunctionStmtAsProcedure(&nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "p"}}},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "plpgsql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "BEGIN NULL; END;"}}}},
			&nodes.DefElem{Defname: "parallel", Arg: &nodes.String{Str: "safe"}},
		}},
	})
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestProcWindowRejected(t *testing.T) {
	c := New()
	stmt := markCreateFunctionStmtAsProcedure(&nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "p"}}},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "plpgsql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "BEGIN NULL; END;"}}}},
			&nodes.DefElem{Defname: "window", Arg: &nodes.Integer{Ival: 1}},
		}},
	})
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

// =============================================================================
// Phase 3: View SELECT INTO Validation (view.go)
// =============================================================================

func TestViewSelectIntoRejected(t *testing.T) {
	c := New()
	createTestTable(t, c)

	stmt := makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil)

	// Simulate SELECT INTO by setting IntoClause on the underlying SelectStmt.
	selStmt := stmt.Query.(*nodes.SelectStmt)
	selStmt.IntoClause = &nodes.IntoClause{
		Rel: &nodes.RangeVar{Relname: "into_table"},
	}
	err := c.DefineView(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestViewNormalSelectOK(t *testing.T) {
	c := New()
	createTestTable(t, c)

	err := c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))
	if err != nil {
		t.Fatal(err)
	}
}

// =============================================================================
// Phase 10: Index on wrong relkind (indexcmds.go — existing)
// =============================================================================

// seqOptOwnedBy and seqOptStr helpers defined in sequence_test.go / round5_test.go
