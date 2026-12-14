package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// -----------------------------------------------------------------------------
// functioncmds.go: COST/ROWS validation
// -----------------------------------------------------------------------------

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

// -----------------------------------------------------------------------------
// functioncmds.go: Language validation
// -----------------------------------------------------------------------------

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
