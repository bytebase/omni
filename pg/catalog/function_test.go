package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// --- Function AST helpers ---

func makeCreateFuncStmt(schema, name string, argTypes []TypeName, retType TypeName, language, body string, orReplace bool) *nodes.CreateFunctionStmt {
	var nameItems []nodes.Node
	if schema != "" {
		nameItems = append(nameItems, &nodes.String{Str: schema})
	}
	nameItems = append(nameItems, &nodes.String{Str: name})

	var params []nodes.Node
	for _, at := range argTypes {
		fp := &nodes.FunctionParameter{
			ArgType: makeTypeNameNode(at),
			Mode:    nodes.FUNC_PARAM_IN,
		}
		params = append(params, fp)
	}

	stmt := &nodes.CreateFunctionStmt{
		Funcname:    &nodes.List{Items: nameItems},
		IsOrReplace: orReplace,
	}
	if retType.Name != "" {
		stmt.ReturnType = makeTypeNameNode(retType)
	}
	if len(params) > 0 {
		stmt.Parameters = &nodes.List{Items: params}
	}

	var opts []nodes.Node
	if language != "" {
		opts = append(opts, &nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: language}})
	}
	if body != "" {
		opts = append(opts, &nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: body}}}})
	}
	if retType.Name == "" {
		opts = append(opts, &nodes.DefElem{Defname: "isProcedure", Arg: &nodes.Integer{Ival: 1}})
	}
	if len(opts) > 0 {
		stmt.Options = &nodes.List{Items: opts}
	}

	return stmt
}

func markCreateFunctionStmtAsProcedure(stmt *nodes.CreateFunctionStmt) *nodes.CreateFunctionStmt {
	procDef := &nodes.DefElem{Defname: "isProcedure", Arg: &nodes.Integer{Ival: 1}}
	if stmt.Options == nil {
		stmt.Options = &nodes.List{Items: []nodes.Node{procDef}}
	} else {
		stmt.Options.Items = append(stmt.Options.Items, procDef)
	}
	return stmt
}

func makeDropFuncStmt(schema, name string, argTypes []TypeName, ifExists, cascade bool) *nodes.DropStmt {
	behavior := int(nodes.DROP_RESTRICT)
	if cascade {
		behavior = int(nodes.DROP_CASCADE)
	}

	var nameItems []nodes.Node
	if schema != "" {
		nameItems = append(nameItems, &nodes.String{Str: schema})
	}
	nameItems = append(nameItems, &nodes.String{Str: name})

	owa := &nodes.ObjectWithArgs{
		Objname: &nodes.List{Items: nameItems},
	}
	if len(argTypes) > 0 {
		var args []nodes.Node
		for _, at := range argTypes {
			args = append(args, makeTypeNameNode(at))
		}
		owa.Objargs = &nodes.List{Items: args}
	} else {
		owa.ArgsUnspecified = true
	}

	return &nodes.DropStmt{
		Objects:    &nodes.List{Items: []nodes.Node{owa}},
		RemoveType: int(nodes.OBJECT_FUNCTION),
		Behavior:   behavior,
		Missing_ok: ifExists,
	}
}

func makeDropProcStmt(schema, name string, argTypes []TypeName, ifExists, cascade bool) *nodes.DropStmt {
	stmt := makeDropFuncStmt(schema, name, argTypes, ifExists, cascade)
	stmt.RemoveType = int(nodes.OBJECT_PROCEDURE)
	return stmt
}

// --- Tests ---

func TestCreateFunction(t *testing.T) {
	c := New()
	err := c.CreateFunctionStmt(makeCreateFuncStmt("", "add_one",
		[]TypeName{{Name: "integer", TypeMod: -1}},
		TypeName{Name: "integer", TypeMod: -1},
		"plpgsql", "BEGIN RETURN x + 1; END;", false))
	if err != nil {
		t.Fatal(err)
	}

	// Should be registered as a BuiltinProc.
	procs := c.LookupProcByName("add_one")
	if len(procs) != 1 {
		t.Fatalf("procs: got %d, want 1", len(procs))
	}
	if procs[0].RetType != INT4OID {
		t.Errorf("ret type: got %d, want %d", procs[0].RetType, INT4OID)
	}
}

func TestCreateFunctionOverload(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "myfunc",
		[]TypeName{{Name: "integer", TypeMod: -1}},
		TypeName{Name: "integer", TypeMod: -1},
		"sql", "SELECT $1", false))
	err := c.CreateFunctionStmt(makeCreateFuncStmt("", "myfunc",
		[]TypeName{{Name: "text", TypeMod: -1}},
		TypeName{Name: "text", TypeMod: -1},
		"sql", "SELECT $1", false))
	if err != nil {
		t.Fatal(err)
	}

	procs := c.LookupProcByName("myfunc")
	if len(procs) < 2 {
		t.Fatalf("overloads: got %d, want >= 2", len(procs))
	}
}

func TestCreateFunctionDuplicate(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))
	err := c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))
	assertCode(t, err, CodeDuplicateFunction)
}

func TestCreateFunctionOrReplace(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))
	err := c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1 + 1", true))
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateFunctionOrReplaceWrongReturnType(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))
	err := c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "text", TypeMod: -1},
		"sql", "SELECT $1::text", true))
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestCreateFunctionOrReplaceWrongRetSet(t *testing.T) {
	c := New()
	// Create function returning a single int4.
	c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))
	// Try OR REPLACE with SETOF int4 (same type OID but different retset).
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", true)
	stmt.ReturnType.Setof = true
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
}

func TestDropFunction(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))
	err := c.RemoveObjects(makeDropFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}}, false, false))
	if err != nil {
		t.Fatal(err)
	}

	procs := c.LookupProcByName("f")
	found := false
	for _, p := range procs {
		if c.userProcs[p.OID] != nil {
			found = true
		}
	}
	if found {
		t.Error("function should be removed")
	}
}

func TestDropFunctionNoArgs(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))
	// Drop without specifying args -- should find the single overload.
	err := c.RemoveObjects(makeDropFuncStmt("", "f", nil, false, false))
	if err != nil {
		t.Fatal(err)
	}
}

func TestDropFunctionAmbiguous(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))
	c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "text", TypeMod: -1}},
		TypeName{Name: "text", TypeMod: -1},
		"sql", "SELECT $1", false))
	err := c.RemoveObjects(makeDropFuncStmt("", "f", nil, false, false))
	assertCode(t, err, CodeAmbiguousFunction)
}

func TestDropFunctionIfExists(t *testing.T) {
	c := New()
	err := c.RemoveObjects(makeDropFuncStmt("", "nope", nil, true, false))
	if err != nil {
		t.Fatal(err)
	}
}

func TestDropFunctionNonexistent(t *testing.T) {
	c := New()
	err := c.RemoveObjects(makeDropFuncStmt("", "nope", nil, false, false))
	assertCode(t, err, CodeUndefinedFunction)
}

func TestCreateProcedure(t *testing.T) {
	c := New()
	// Procedure: no ReturnType (pass empty TypeName so stmt.ReturnType == nil).
	err := c.CreateFunctionStmt(makeCreateFuncStmt("", "myproc",
		nil, TypeName{}, "plpgsql", "BEGIN NULL; END;", false))
	if err != nil {
		t.Fatal(err)
	}

	procs := c.LookupProcByName("myproc")
	if len(procs) != 1 {
		t.Fatalf("procs: got %d, want 1", len(procs))
	}
	if procs[0].Kind != 'p' {
		t.Errorf("kind: got %c, want 'p'", procs[0].Kind)
	}
	if procs[0].RetType != VOIDOID {
		t.Errorf("ret type: got %d, want %d (void)", procs[0].RetType, VOIDOID)
	}
}

func TestDropProcedure(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "myproc",
		nil, TypeName{}, "plpgsql", "BEGIN NULL; END;", false))
	err := c.RemoveObjects(makeDropProcStmt("", "myproc", nil, false, false))
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserFunctionResolvableInInfer(t *testing.T) {
	c := New()
	// Create a table.
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	// Create a user function.
	c.CreateFunctionStmt(makeCreateFuncStmt("", "double_it",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1 * 2", false))

	// Use in a view.
	err := c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From: []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{
				{
					Name: "doubled",
					Val: &Expr{
						Kind:     ExprFuncCall,
						FuncName: "double_it",
						FuncArgs: []*Expr{
							{Kind: ExprColumnRef, ColumnName: "x"},
						},
					},
				},
			},
		}, nil))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "v")
	if rel == nil {
		t.Fatal("view not found")
	}
	if rel.Columns[0].TypeOID != INT4OID {
		t.Errorf("type: got %d, want %d", rel.Columns[0].TypeOID, INT4OID)
	}
}

func TestDropFunctionCascadeDropsTrigger(t *testing.T) {
	c := New()
	// Create trigger function.
	c.CreateFunctionStmt(makeCreateFuncStmt("", "trig_fn",
		nil, TypeName{Name: "trigger", TypeMod: -1},
		"plpgsql", "BEGIN RETURN NEW; END;", false))
	// Create table.
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')
	// Create trigger.
	c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))

	// Drop function without cascade -> should fail.
	err := c.RemoveObjects(makeDropFuncStmt("", "trig_fn", nil, false, false))
	assertCode(t, err, CodeDependentObjects)

	// Drop function with cascade -> should succeed and remove trigger.
	err = c.RemoveObjects(makeDropFuncStmt("", "trig_fn", nil, false, true))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 0 {
		t.Errorf("triggers after cascade: got %d, want 0", len(trigs))
	}
}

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

func TestFuncCostZeroError(t *testing.T) {
	c := New()
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	stmt.Options.Items = append(stmt.Options.Items,
		&nodes.DefElem{Defname: "cost", Arg: &nodes.Integer{Ival: 0}})
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidParameterValue)
	if !strings.Contains(err.Error(), "COST must be positive") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestFuncCostNegativeError(t *testing.T) {
	c := New()
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	stmt.Options.Items = append(stmt.Options.Items,
		&nodes.DefElem{Defname: "cost", Arg: &nodes.Integer{Ival: -5}})
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestFuncRowsZeroError(t *testing.T) {
	c := New()
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	stmt.Options.Items = append(stmt.Options.Items,
		&nodes.DefElem{Defname: "rows", Arg: &nodes.Integer{Ival: 0}})
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidParameterValue)
	if !strings.Contains(err.Error(), "ROWS must be positive") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestFuncCostPositiveOK(t *testing.T) {
	c := New()
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	stmt.Options.Items = append(stmt.Options.Items,
		&nodes.DefElem{Defname: "cost", Arg: &nodes.Integer{Ival: 100}})
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFuncInvalidLanguageError(t *testing.T) {
	c := New()
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"nonexistent_lang", "SELECT $1", false)
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeUndefinedObject)
	if !strings.Contains(err.Error(), "language") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestFuncPlpgsqlLanguageOK(t *testing.T) {
	c := New()
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"plpgsql", "BEGIN RETURN $1; END;", false)
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAlterFuncCostZeroError(t *testing.T) {
	c := New()
	// Create function first.
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	if err := c.CreateFunctionStmt(stmt); err != nil {
		t.Fatal(err)
	}
	// Alter with COST 0.
	alter := &nodes.AlterFunctionStmt{
		Objtype: nodes.OBJECT_FUNCTION,
		Func: &nodes.ObjectWithArgs{
			Objname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
			Objargs: &nodes.List{Items: []nodes.Node{
				makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
			}},
		},
		Actions: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "cost", Arg: &nodes.Integer{Ival: 0}},
		}},
	}
	err := c.AlterFunction(alter)
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestAlterFuncRowsNegativeError(t *testing.T) {
	c := New()
	stmt := makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	if err := c.CreateFunctionStmt(stmt); err != nil {
		t.Fatal(err)
	}
	alter := &nodes.AlterFunctionStmt{
		Objtype: nodes.OBJECT_FUNCTION,
		Func: &nodes.ObjectWithArgs{
			Objname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f"}}},
			Objargs: &nodes.List{Items: []nodes.Node{
				makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
			}},
		},
		Actions: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "rows", Arg: &nodes.Integer{Ival: -1}},
		}},
	}
	err := c.AlterFunction(alter)
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestRowsOnNonSetReturningFunction(t *testing.T) {
	c := New()
	// Function with ROWS specified but not returning SETOF — should error.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f_rows"}}},
		ReturnType: &nodes.TypeName{
			Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
		},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT 1"}}}},
			&nodes.DefElem{Defname: "rows", Arg: &nodes.Integer{Ival: 100}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidParameterValue)
	if !strings.Contains(err.Error(), "ROWS is not applicable when function does not return a set") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestRowsOnSetReturningFunctionOK(t *testing.T) {
	c := New()
	// Function with ROWS specified and SETOF return — should succeed.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f_setof"}}},
		ReturnType: &nodes.TypeName{
			Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
			Setof: true,
		},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT 1"}}}},
			&nodes.DefElem{Defname: "rows", Arg: &nodes.Integer{Ival: 500}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
	// Verify the function was created with RetSet=true.
	procs := c.LookupProcByName("f_setof")
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	if !procs[0].RetSet {
		t.Error("expected RetSet=true")
	}
}

func TestReturnTypeFromSingleOutParam(t *testing.T) {
	c := New()
	// Function with no RETURNS clause but 1 OUT param — infer return type.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f_out"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
				Mode:    nodes.FUNC_PARAM_IN,
			},
			&nodes.FunctionParameter{
				Name:    "b",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "text"}}}},
				Mode:    nodes.FUNC_PARAM_OUT,
			},
		}},
		ReturnType: &nodes.TypeName{
			Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "text"}}},
		},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "plpgsql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "BEGIN b := 'hello'; END;"}}}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
	procs := c.LookupProcByName("f_out")
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	if procs[0].RetType != TEXTOID {
		t.Errorf("ret type: got %d, want %d (text)", procs[0].RetType, TEXTOID)
	}
}

func TestReturnTypeFromMultipleOutParams(t *testing.T) {
	c := New()
	// Function with no RETURNS clause but multiple OUT params — return RECORDOID.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f_multi_out"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
				Mode:    nodes.FUNC_PARAM_IN,
			},
			&nodes.FunctionParameter{
				Name:    "x",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
				Mode:    nodes.FUNC_PARAM_OUT,
			},
			&nodes.FunctionParameter{
				Name:    "y",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "text"}}}},
				Mode:    nodes.FUNC_PARAM_OUT,
			},
		}},
		ReturnType: &nodes.TypeName{
			Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "record"}}},
		},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "plpgsql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "BEGIN x := 1; y := 'hi'; END;"}}}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
	procs := c.LookupProcByName("f_multi_out")
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	if procs[0].RetType != RECORDOID {
		t.Errorf("ret type: got %d, want %d (record)", procs[0].RetType, RECORDOID)
	}
}

func TestShellTypeRejectedInSqlFunction(t *testing.T) {
	c := New()
	// Register a shell type (IsDefined=false).
	schema := c.schemaByName["public"]
	shellOID := c.oidGen.Next()
	c.typeByOID[shellOID] = &BuiltinType{
		OID:       shellOID,
		TypeName:  "shelltype",
		Namespace: schema.OID,
		Type:      'p',
		Category:  'P',
		IsDefined: false,
	}
	c.typeByName[typeKey{ns: schema.OID, name: "shelltype"}] = c.typeByOID[shellOID]

	// SQL function with shell type param — should error.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f_shell"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "shelltype"}}}},
				Mode:    nodes.FUNC_PARAM_IN,
			},
		}},
		ReturnType: &nodes.TypeName{
			Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
		},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT 1"}}}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidFunctionDefinition)
	if !strings.Contains(err.Error(), "SQL function cannot accept shell type") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestLeakProofStorage(t *testing.T) {
	c := New()
	// Create a function with LEAKPROOF.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f_leakproof"}}},
		ReturnType: &nodes.TypeName{
			Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
		},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT 1"}}}},
			&nodes.DefElem{Defname: "leakproof", Arg: &nodes.Boolean{Boolval: true}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	// Verify LeakProof is stored on BuiltinProc.
	procs := c.LookupProcByName("f_leakproof")
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	if !procs[0].LeakProof {
		t.Error("expected LeakProof=true on BuiltinProc")
	}

	// Verify LeakProof is stored on UserProc.
	up := c.userProcs[procs[0].OID]
	if up == nil {
		t.Fatal("UserProc not found")
	}
	if !up.LeakProof {
		t.Error("expected LeakProof=true on UserProc")
	}
}

func TestProcedureWithOutParamsRettype(t *testing.T) {
	c := New()
	// Procedure with OUT parameters — return type should be RECORDOID, not VOIDOID.
	stmt := markCreateFunctionStmtAsProcedure(&nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "proc_out"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "a",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
				Mode:    nodes.FUNC_PARAM_IN,
			},
			&nodes.FunctionParameter{
				Name:    "result",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "text"}}}},
				Mode:    nodes.FUNC_PARAM_OUT,
			},
		}},
		// No ReturnType → procedure.
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "plpgsql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "BEGIN result := 'ok'; END;"}}}},
		}},
	})
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	procs := c.LookupProcByName("proc_out")
	if len(procs) == 0 {
		t.Fatal("procedure not found")
	}
	if procs[0].Kind != 'p' {
		t.Errorf("kind: got %c, want 'p'", procs[0].Kind)
	}
	if procs[0].RetType != RECORDOID {
		t.Errorf("ret type: got %d, want %d (RECORDOID)", procs[0].RetType, RECORDOID)
	}
}

func TestSqlBodyDefaultsToSqlLanguage(t *testing.T) {
	c := New()
	// Function with sql_body present and no explicit language — should default to "sql".
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f_sqlbody"}}},
		ReturnType: &nodes.TypeName{
			Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
		},
		// Use SqlBody (not AS clause) and no language option.
		SqlBody: &nodes.ReturnStmt{Returnval: &nodes.A_Const{Val: &nodes.Integer{Ival: 1}}},
		Options: &nodes.List{Items: []nodes.Node{
			// Deliberately no "language" option.
			// No "as" clause either — sql_body substitutes.
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	procs := c.LookupProcByName("f_sqlbody")
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	up := c.userProcs[procs[0].OID]
	if up == nil {
		t.Fatal("UserProc not found")
	}
	if up.Language != "sql" {
		t.Errorf("language: got %q, want %q", up.Language, "sql")
	}
}

func TestAlterFunctionRowsNonSetReturning(t *testing.T) {
	c := New()
	// Create a non-set-returning function.
	createStmt := makeCreateFuncStmt("", "f_alter_rows",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	err := c.CreateFunctionStmt(createStmt)
	if err != nil {
		t.Fatal(err)
	}

	// ALTER FUNCTION with ROWS — should error.
	alterStmt := &nodes.AlterFunctionStmt{
		Func: &nodes.ObjectWithArgs{
			Objname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f_alter_rows"}}},
			Objargs: &nodes.List{Items: []nodes.Node{
				&nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
			}},
		},
		Actions: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "rows", Arg: &nodes.Integer{Ival: 100}},
		}},
	}
	err = c.AlterFunction(alterStmt)
	assertCode(t, err, CodeInvalidParameterValue)
	if !strings.Contains(err.Error(), "ROWS is not applicable when function does not return a set") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestReturnTypeFromOutParamIgnoresTableParam(t *testing.T) {
	c := New()
	// Function with one OUT param and one TABLE param.
	// TABLE params count as output, so 2 OUT params → RECORDOID.
	stmt := &nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "f_table_out"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "x",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
				Mode:    nodes.FUNC_PARAM_OUT,
			},
			&nodes.FunctionParameter{
				Name:    "y",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "text"}}}},
				Mode:    nodes.FUNC_PARAM_TABLE,
			},
		}},
		ReturnType: &nodes.TypeName{
			Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "record"}}},
		},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "plpgsql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "BEGIN x := 1; END;"}}}},
		}},
	}
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
	procs := c.LookupProcByName("f_table_out")
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	// With 2 output params (OUT + TABLE), requiredResultType = RECORDOID.
	if procs[0].RetType != RECORDOID {
		t.Errorf("ret type: got %d, want %d (RECORDOID)", procs[0].RetType, RECORDOID)
	}
}

func TestCostDefault(t *testing.T) {
	c := New()
	// Create function without explicit COST — should succeed (default applied).
	stmt := makeCreateFuncStmt("", "f_cost_default",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	err := c.CreateFunctionStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRowsNotApplicableProcedure(t *testing.T) {
	c := New()
	// Procedure with ROWS specified — should error (procedures don't return sets).
	stmt := markCreateFunctionStmtAsProcedure(&nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "proc_rows"}}},
		// No ReturnType → procedure.
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "plpgsql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "BEGIN NULL; END;"}}}},
			&nodes.DefElem{Defname: "rows", Arg: &nodes.Integer{Ival: 100}},
		}},
	})
	err := c.CreateFunctionStmt(stmt)
	assertCode(t, err, CodeInvalidParameterValue)
	if !strings.Contains(err.Error(), "ROWS is not applicable when function does not return a set") {
		t.Errorf("unexpected message: %s", err)
	}
}
