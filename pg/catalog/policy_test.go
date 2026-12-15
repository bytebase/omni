package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

func TestPolicySelectWithUsingOK(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "pol_t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := &nodes.CreatePolicyStmt{
		PolicyName: "sel_pol",
		Table:      &nodes.RangeVar{Relname: "pol_t"},
		CmdName:    "select",
		Qual:       &nodes.A_Const{Val: &nodes.String{Str: "true"}},
		Permissive: true,
	}
	if err := c.CreatePolicy(stmt); err != nil {
		t.Fatal(err)
	}
}

func TestPolicySelectWithCheckError(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "pol_t2", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := &nodes.CreatePolicyStmt{
		PolicyName: "sel_pol2",
		Table:      &nodes.RangeVar{Relname: "pol_t2"},
		CmdName:    "select",
		WithCheck:  &nodes.A_Const{Val: &nodes.String{Str: "true"}},
		Permissive: true,
	}
	err := c.CreatePolicy(stmt)
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestPolicyInsertWithUsingError(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "pol_t3", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := &nodes.CreatePolicyStmt{
		PolicyName: "ins_pol",
		Table:      &nodes.RangeVar{Relname: "pol_t3"},
		CmdName:    "insert",
		Qual:       &nodes.A_Const{Val: &nodes.String{Str: "true"}},
		Permissive: true,
	}
	err := c.CreatePolicy(stmt)
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestPolicyInsertWithCheckOK(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "pol_t4", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := &nodes.CreatePolicyStmt{
		PolicyName: "ins_pol2",
		Table:      &nodes.RangeVar{Relname: "pol_t4"},
		CmdName:    "insert",
		WithCheck:  &nodes.A_Const{Val: &nodes.String{Str: "true"}},
		Permissive: true,
	}
	if err := c.CreatePolicy(stmt); err != nil {
		t.Fatal(err)
	}
}

func TestPolicyDeleteWithCheckError(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "pol_t5", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := &nodes.CreatePolicyStmt{
		PolicyName: "del_pol",
		Table:      &nodes.RangeVar{Relname: "pol_t5"},
		CmdName:    "delete",
		WithCheck:  &nodes.A_Const{Val: &nodes.String{Str: "true"}},
		Permissive: true,
	}
	err := c.CreatePolicy(stmt)
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestPolicyEmptyRolesIsPublic(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "pol_t6", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Policy with no roles specified.
	stmt := &nodes.CreatePolicyStmt{
		PolicyName: "pub_pol",
		Table:      &nodes.RangeVar{Relname: "pol_t6"},
		CmdName:    "all",
		Permissive: true,
	}
	if err := c.CreatePolicy(stmt); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "pol_t6")
	policies := c.policiesByRel[rel.OID]
	if len(policies) != 1 {
		t.Fatalf("expected 1 policy, got %d", len(policies))
	}
	if len(policies[0].Roles) != 1 || policies[0].Roles[0] != "public" {
		t.Errorf("roles: got %v, want [\"public\"]", policies[0].Roles)
	}
}

func TestCreatePolicyOnViewError(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	err := c.CreatePolicy(&nodes.CreatePolicyStmt{
		Table:      &nodes.RangeVar{Relname: "v"},
		PolicyName: "pol",
	})
	assertErrorCode(t, err, CodeWrongObjectType)
}

func TestCreatePolicyOnTableOK(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.CreatePolicy(&nodes.CreatePolicyStmt{
		Table:      &nodes.RangeVar{Relname: "t"},
		PolicyName: "pol",
		Permissive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDropPolicy(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	c.CreatePolicy(&nodes.CreatePolicyStmt{
		Table: &nodes.RangeVar{Relname: "t"}, PolicyName: "pol", Permissive: true,
	})

	err := c.RemoveObjects(&nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_POLICY),
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.List{Items: []nodes.Node{&nodes.String{Str: "t"}, &nodes.String{Str: "pol"}}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Verify policy is gone.
	rel := c.GetRelation("", "t")
	if len(c.policiesByRel[rel.OID]) != 0 {
		t.Error("expected policy to be removed")
	}
}

func TestDropPolicyIfExistsNotFound(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.RemoveObjects(&nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_POLICY),
		Missing_ok: true,
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.List{Items: []nodes.Node{&nodes.String{Str: "t"}, &nodes.String{Str: "nope"}}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDropPolicyNotFoundError(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.RemoveObjects(&nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_POLICY),
		Objects: &nodes.List{Items: []nodes.Node{
			&nodes.List{Items: []nodes.Node{&nodes.String{Str: "t"}, &nodes.String{Str: "nope"}}},
		}},
	})
	assertErrorCode(t, err, CodeUndefinedObject)
}
