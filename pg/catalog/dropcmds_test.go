package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestDropAggregateAsFunction: DROP AGGREGATE drops an aggregate and
// refuses a plain function (42809 "function myagg(integer) is not an
// aggregate" on 12.22 and 18.7).
//
// pg: src/backend/parser/parse_func.c — LookupFuncWithArgs
func TestDropAggregateAsFunction(t *testing.T) {
	c := New()
	execSQL(t, c, "CREATE FUNCTION myagg(int) RETURNS int LANGUAGE sql AS 'SELECT $1';"+
		"CREATE AGGREGATE realagg(int) (SFUNC = int4pl, STYPE = int)")
	assertCode(t, execSQLErr(c, "DROP AGGREGATE myagg(int)"), CodeWrongObjectType)
	execSQL(t, c, "DROP AGGREGATE realagg(int)")
	for _, name := range []string{"myagg", "realagg"} {
		found := false
		for _, p := range c.LookupProcByName(name) {
			if c.userProcs[p.OID] != nil {
				found = true
			}
		}
		if found != (name == "myagg") {
			t.Errorf("%s: kept %v", name, found)
		}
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
