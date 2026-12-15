package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

func TestDropAggregateAsFunction(t *testing.T) {
	c := New()
	// Create a function to act as our "aggregate".
	c.CreateFunctionStmt(makeCreateFuncStmt("", "myagg",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))

	// DROP AGGREGATE dispatches to removeFunctionObjects.
	err := c.RemoveObjects(&nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_AGGREGATE),
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.ObjectWithArgs{
				Objname:         &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myagg"}}},
				ArgsUnspecified: true,
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Verify it was removed.
	procs := c.LookupProcByName("myagg")
	found := false
	for _, p := range procs {
		if c.userProcs[p.OID] != nil {
			found = true
		}
	}
	if found {
		t.Error("aggregate/function should be removed")
	}
}

func TestDropFunctionOnProcedureError(t *testing.T) {
	c := New()
	// Create procedure (no return type).
	stmt := markCreateFunctionStmtAsProcedure(&nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myproc"}}},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT NULL"}}}},
		}},
	})
	if err := c.CreateFunctionStmt(stmt); err != nil {
		t.Fatal(err)
	}
	// DROP FUNCTION should fail for a procedure.
	drop := &nodes.DropStmt{
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.ObjectWithArgs{
				Objname:         &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myproc"}}},
				ArgsUnspecified: true,
			},
		}},
		RemoveType: int(nodes.OBJECT_FUNCTION),
		Behavior:   int(nodes.DROP_RESTRICT),
	}
	err := c.RemoveObjects(drop)
	assertCode(t, err, CodeUndefinedFunction)
	if !strings.Contains(err.Error(), "could not find a function") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestDropProcedureOnFunctionError(t *testing.T) {
	c := New()
	// Create function.
	stmt := makeCreateFuncStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false)
	if err := c.CreateFunctionStmt(stmt); err != nil {
		t.Fatal(err)
	}
	// DROP PROCEDURE should fail for a function.
	drop := &nodes.DropStmt{
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.ObjectWithArgs{
				Objname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myfunc"}}},
				Objargs: &nodes.List{Items: []nodes.Node{
					makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
				}},
			},
		}},
		RemoveType: int(nodes.OBJECT_PROCEDURE),
		Behavior:   int(nodes.DROP_RESTRICT),
	}
	err := c.RemoveObjects(drop)
	assertCode(t, err, CodeWrongObjectType)
	if !strings.Contains(err.Error(), "not a procedure") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestDropFunctionOnAggregateHint(t *testing.T) {
	c := New()
	// Create a function and manually set its Kind to 'a' (aggregate).
	funcStmt := &nodes.CreateFunctionStmt{
		Funcname:   &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myagg"}}},
		ReturnType: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{
				&nodes.String{Str: "SELECT 1"},
			}}},
		}},
	}
	if err := c.CreateFunctionStmt(funcStmt); err != nil {
		t.Fatal(err)
	}

	// Find the proc and change its kind to 'a' (aggregate).
	schema, _ := c.resolveTargetSchema("")
	candidates := c.findUserProcsByName(schema, "myagg")
	if len(candidates) == 0 {
		t.Fatal("function not found")
	}
	bp := c.procByOID[candidates[0].OID]
	bp.Kind = 'a'

	// DROP FUNCTION myagg — should error with hint about DROP AGGREGATE.
	dropStmt := &nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_FUNCTION),
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.ObjectWithArgs{
				Objname:         &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myagg"}}},
				ArgsUnspecified: true,
			},
		}},
	}
	err := c.removeFunctionObjects(dropStmt)
	assertCode(t, err, CodeWrongObjectType)
	if !strings.Contains(err.Error(), "aggregate") {
		t.Errorf("expected 'aggregate' in error message, got: %s", err)
	}
	if !strings.Contains(err.Error(), "DROP AGGREGATE") {
		t.Errorf("expected 'DROP AGGREGATE' hint in error message, got: %s", err)
	}
}
