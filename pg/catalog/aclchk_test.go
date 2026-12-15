package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

func TestGrantWithGrantOptionToPublicError(t *testing.T) {
	c := New()
	// Create table first.
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// GRANT SELECT ON t TO PUBLIC WITH GRANT OPTION — should fail.
	stmt := &nodes.GrantStmt{
		IsGrant:     true,
		GrantOption: true,
		Objtype:     nodes.OBJECT_TABLE,
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "t"},
		}},
		Privileges: &nodes.List{Items: []nodes.Node{
			&nodes.AccessPriv{PrivName: "select"},
		}},
		Grantees: &nodes.List{Items: []nodes.Node{
			&nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_PUBLIC)},
		}},
	}
	err := c.ExecGrantStmt(stmt)
	assertCode(t, err, CodeInvalidGrantOperation)
	if !strings.Contains(err.Error(), "grant options can only be granted to roles") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestGrantWithGrantOptionToRoleOK(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// GRANT SELECT ON t TO some_role WITH GRANT OPTION — should succeed.
	stmt := &nodes.GrantStmt{
		IsGrant:     true,
		GrantOption: true,
		Objtype:     nodes.OBJECT_TABLE,
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "t"},
		}},
		Privileges: &nodes.List{Items: []nodes.Node{
			&nodes.AccessPriv{PrivName: "select"},
		}},
		Grantees: &nodes.List{Items: []nodes.Node{
			&nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_CSTRING), Rolename: "some_role"},
		}},
	}
	err := c.ExecGrantStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestGrantToPublicWithoutGrantOptionOK(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// GRANT SELECT ON t TO PUBLIC (no WITH GRANT OPTION) — should succeed.
	stmt := &nodes.GrantStmt{
		IsGrant: true,
		Objtype: nodes.OBJECT_TABLE,
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "t"},
		}},
		Privileges: &nodes.List{Items: []nodes.Node{
			&nodes.AccessPriv{PrivName: "select"},
		}},
		Grantees: &nodes.List{Items: []nodes.Node{
			&nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_PUBLIC)},
		}},
	}
	err := c.ExecGrantStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestGrantExecuteOnTableError(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// GRANT EXECUTE ON TABLE t TO PUBLIC — EXECUTE is invalid for tables.
	stmt := &nodes.GrantStmt{
		IsGrant: true,
		Objtype: nodes.OBJECT_TABLE,
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "t"},
		}},
		Privileges: &nodes.List{Items: []nodes.Node{
			&nodes.AccessPriv{PrivName: "EXECUTE"},
		}},
		Grantees: &nodes.List{Items: []nodes.Node{
			&nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_PUBLIC)},
		}},
	}
	err := c.ExecGrantStmt(stmt)
	assertCode(t, err, CodeInvalidGrantOperation)
	if !strings.Contains(err.Error(), "EXECUTE") {
		t.Errorf("expected EXECUTE in error message, got: %s", err)
	}
}

func TestGrantSelectOnFunctionError(t *testing.T) {
	c := New()
	// Create a function.
	funcStmt := &nodes.CreateFunctionStmt{
		Funcname:   &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myfunc"}}},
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

	// GRANT SELECT ON FUNCTION myfunc TO PUBLIC — SELECT is invalid for functions.
	grantStmt := &nodes.GrantStmt{
		IsGrant: true,
		Objtype: nodes.OBJECT_FUNCTION,
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.ObjectWithArgs{
				Objname:         &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myfunc"}}},
				ArgsUnspecified: true,
			},
		}},
		Privileges: &nodes.List{Items: []nodes.Node{
			&nodes.AccessPriv{PrivName: "SELECT"},
		}},
		Grantees: &nodes.List{Items: []nodes.Node{
			&nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_PUBLIC)},
		}},
	}
	err := c.ExecGrantStmt(grantStmt)
	assertCode(t, err, CodeInvalidGrantOperation)
	if !strings.Contains(err.Error(), "SELECT") {
		t.Errorf("expected SELECT in error message, got: %s", err)
	}
}

func TestGrantUsageOnSequenceOK(t *testing.T) {
	c := New()
	// Create a sequence.
	seqStmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "myseq"},
	}
	if err := c.DefineSequence(seqStmt); err != nil {
		t.Fatal(err)
	}

	// GRANT USAGE ON SEQUENCE myseq TO PUBLIC — should succeed.
	grantStmt := &nodes.GrantStmt{
		IsGrant: true,
		Objtype: nodes.OBJECT_SEQUENCE,
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "myseq"},
		}},
		Privileges: &nodes.List{Items: []nodes.Node{
			&nodes.AccessPriv{PrivName: "USAGE"},
		}},
		Grantees: &nodes.List{Items: []nodes.Node{
			&nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_PUBLIC)},
		}},
	}
	err := c.ExecGrantStmt(grantStmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestGrantAllOnSchemaOK(t *testing.T) {
	c := New()
	// GRANT ALL PRIVILEGES ON SCHEMA public TO PUBLIC — should succeed.
	grantStmt := &nodes.GrantStmt{
		IsGrant: true,
		Objtype: nodes.OBJECT_SCHEMA,
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.String{Str: "public"},
		}},
		// nil Privileges means ALL PRIVILEGES.
		Grantees: &nodes.List{Items: []nodes.Node{
			&nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_PUBLIC)},
		}},
	}
	err := c.ExecGrantStmt(grantStmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPrivilegeValidationInsertOnSequence(t *testing.T) {
	c := New()
	// Create a sequence.
	seqStmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "myseq"},
	}
	if err := c.DefineSequence(seqStmt); err != nil {
		t.Fatal(err)
	}

	// GRANT INSERT ON SEQUENCE myseq TO PUBLIC — INSERT is invalid for sequences.
	grantStmt := &nodes.GrantStmt{
		IsGrant: true,
		Objtype: nodes.OBJECT_SEQUENCE,
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "myseq"},
		}},
		Privileges: &nodes.List{Items: []nodes.Node{
			&nodes.AccessPriv{PrivName: "INSERT"},
		}},
		Grantees: &nodes.List{Items: []nodes.Node{
			&nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_PUBLIC)},
		}},
	}
	err := c.ExecGrantStmt(grantStmt)
	assertCode(t, err, CodeInvalidGrantOperation)
	if !strings.Contains(err.Error(), "INSERT") {
		t.Errorf("expected INSERT in error message, got: %s", err)
	}
}
