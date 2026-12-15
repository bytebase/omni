package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// ---------------------------------------------------------------------------
// domain_test helpers
// ---------------------------------------------------------------------------

func makeCreateDomainStmt(schema, name string, baseType TypeName, notNull bool, defaultExpr, checkName, checkExpr string) *nodes.CreateDomainStmt {
	var nameItems []nodes.Node
	if schema != "" {
		nameItems = []nodes.Node{&nodes.String{Str: schema}, &nodes.String{Str: name}}
	} else {
		nameItems = []nodes.Node{&nodes.String{Str: name}}
	}
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: nameItems},
		Typname:    makeTypeNameNode(baseType),
	}
	var cons []nodes.Node
	if notNull {
		cons = append(cons, &nodes.Constraint{Contype: nodes.CONSTR_NOTNULL})
	}
	if defaultExpr != "" {
		cons = append(cons, &nodes.Constraint{Contype: nodes.CONSTR_DEFAULT, CookedExpr: defaultExpr})
	}
	if checkExpr != "" {
		cons = append(cons, &nodes.Constraint{Contype: nodes.CONSTR_CHECK, Conname: checkName, CookedExpr: checkExpr})
	}
	if len(cons) > 0 {
		stmt.Constraints = &nodes.List{Items: cons}
	}
	return stmt
}

func makeDomainTypname(schema, name string) *nodes.List {
	var items []nodes.Node
	if schema != "" {
		items = []nodes.Node{&nodes.String{Str: schema}, &nodes.String{Str: name}}
	} else {
		items = []nodes.Node{&nodes.String{Str: name}}
	}
	return &nodes.List{Items: items}
}

func makeAlterDomainSetNotNull(schema, name string) *nodes.AlterDomainStmt {
	return &nodes.AlterDomainStmt{Subtype: 'O', Typname: makeDomainTypname(schema, name)}
}

func makeAlterDomainDropNotNull(schema, name string) *nodes.AlterDomainStmt {
	return &nodes.AlterDomainStmt{Subtype: 'N', Typname: makeDomainTypname(schema, name)}
}

func makeAlterDomainSetDefault(schema, name, defaultExpr string) *nodes.AlterDomainStmt {
	return &nodes.AlterDomainStmt{
		Subtype: 'T',
		Typname: makeDomainTypname(schema, name),
		Def:     &nodes.Constraint{Contype: nodes.CONSTR_DEFAULT, CookedExpr: defaultExpr},
	}
}

func makeAlterDomainDropDefault(schema, name string) *nodes.AlterDomainStmt {
	return &nodes.AlterDomainStmt{Subtype: 'T', Typname: makeDomainTypname(schema, name)}
}

func makeAlterDomainAddCheck(schema, name, checkName, checkExpr string) *nodes.AlterDomainStmt {
	return &nodes.AlterDomainStmt{
		Subtype: 'C',
		Typname: makeDomainTypname(schema, name),
		Def:     &nodes.Constraint{Contype: nodes.CONSTR_CHECK, Conname: checkName, CookedExpr: checkExpr},
	}
}

func makeAlterDomainDropConstraint(schema, name, constraintName string, cascade bool) *nodes.AlterDomainStmt {
	behavior := nodes.DROP_RESTRICT
	if cascade {
		behavior = nodes.DROP_CASCADE
	}
	return &nodes.AlterDomainStmt{
		Subtype:  'X',
		Typname:  makeDomainTypname(schema, name),
		Name:     constraintName,
		Behavior: behavior,
	}
}

// makeDropTypeStmt is defined in enum_test.go (shared by both).

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestCreateDomain(t *testing.T) {
	c := New()
	err := c.DefineDomain(makeCreateDomainStmt("", "posint", TypeName{Name: "integer", TypeMod: -1}, false, "", "", ""))
	if err != nil {
		t.Fatal(err)
	}

	oid, _, err := c.ResolveType(TypeName{Name: "posint", TypeMod: -1})
	if err != nil {
		t.Fatal(err)
	}
	bt := c.typeByOID[oid]
	if bt.Type != 'd' {
		t.Errorf("type kind: got %c, want 'd'", bt.Type)
	}
	if bt.BaseType != INT4OID {
		t.Errorf("base type: got %d, want %d", bt.BaseType, INT4OID)
	}
}

func TestCreateDomainNotNull(t *testing.T) {
	c := New()
	err := c.DefineDomain(makeCreateDomainStmt("", "nn_text", TypeName{Name: "text", TypeMod: -1}, true, "", "", ""))
	if err != nil {
		t.Fatal(err)
	}

	oid, _, _ := c.ResolveType(TypeName{Name: "nn_text", TypeMod: -1})
	dt := c.DomainInfo(oid)
	if !dt.NotNull {
		t.Error("domain should be NOT NULL")
	}
}

func TestCreateDomainWithCheck(t *testing.T) {
	c := New()
	err := c.DefineDomain(makeCreateDomainStmt("", "posint", TypeName{Name: "integer", TypeMod: -1}, false, "", "", "VALUE > 0"))
	if err != nil {
		t.Fatal(err)
	}

	oid, _, _ := c.ResolveType(TypeName{Name: "posint", TypeMod: -1})
	dt := c.DomainInfo(oid)
	if len(dt.Constraints) != 1 {
		t.Fatalf("constraints: got %d, want 1", len(dt.Constraints))
	}
	if dt.Constraints[0].Name != "posint_check" {
		t.Errorf("constraint name: got %q, want %q", dt.Constraints[0].Name, "posint_check")
	}
}

func TestCreateDomainWithDefault(t *testing.T) {
	c := New()
	err := c.DefineDomain(makeCreateDomainStmt("", "myint", TypeName{Name: "integer", TypeMod: -1}, false, "42", "", ""))
	if err != nil {
		t.Fatal(err)
	}

	oid, _, _ := c.ResolveType(TypeName{Name: "myint", TypeMod: -1})
	dt := c.DomainInfo(oid)
	if dt.Default != "42" {
		t.Errorf("default: got %q, want %q", dt.Default, "42")
	}
}

func TestCreateDomainDuplicate(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", ""))
	err := c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", ""))
	assertCode(t, err, CodeDuplicateObject)
}

func TestDomainAsColumnType(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "posint", TypeName{Name: "integer", TypeMod: -1}, false, "", "", ""))
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "posint", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}
}

func TestAlterDomainSetNotNull(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", ""))

	err := c.AlterDomainStmt(makeAlterDomainSetNotNull("", "d"))
	if err != nil {
		t.Fatal(err)
	}

	oid, _, _ := c.ResolveType(TypeName{Name: "d", TypeMod: -1})
	dt := c.DomainInfo(oid)
	if !dt.NotNull {
		t.Error("should be NOT NULL")
	}
}

func TestAlterDomainDropNotNull(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, true, "", "", ""))

	err := c.AlterDomainStmt(makeAlterDomainDropNotNull("", "d"))
	if err != nil {
		t.Fatal(err)
	}

	oid, _, _ := c.ResolveType(TypeName{Name: "d", TypeMod: -1})
	dt := c.DomainInfo(oid)
	if dt.NotNull {
		t.Error("should not be NOT NULL")
	}
}

func TestAlterDomainSetDropDefault(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", ""))

	c.AlterDomainStmt(makeAlterDomainSetDefault("", "d", "42"))
	oid, _, _ := c.ResolveType(TypeName{Name: "d", TypeMod: -1})
	dt := c.DomainInfo(oid)
	if dt.Default != "42" {
		t.Errorf("default: got %q, want %q", dt.Default, "42")
	}

	c.AlterDomainStmt(makeAlterDomainDropDefault("", "d"))
	if dt.Default != "" {
		t.Errorf("default: got %q, want empty", dt.Default)
	}
}

func TestAlterDomainAddDropConstraint(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", ""))

	err := c.AlterDomainStmt(makeAlterDomainAddCheck("", "d", "d_pos", "VALUE > 0"))
	if err != nil {
		t.Fatal(err)
	}

	oid, _, _ := c.ResolveType(TypeName{Name: "d", TypeMod: -1})
	dt := c.DomainInfo(oid)
	if len(dt.Constraints) != 1 {
		t.Fatalf("constraints: got %d, want 1", len(dt.Constraints))
	}

	err = c.AlterDomainStmt(makeAlterDomainDropConstraint("", "d", "d_pos", false))
	if err != nil {
		t.Fatal(err)
	}
	if len(dt.Constraints) != 0 {
		t.Fatalf("constraints after drop: got %d, want 0", len(dt.Constraints))
	}
}

func TestAlterDomainDropConstraintNotFound(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", ""))
	err := c.AlterDomainStmt(makeAlterDomainDropConstraint("", "d", "nope", false))
	assertCode(t, err, CodeUndefinedObject)
}

func TestDropTypeDomain(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", ""))
	err := c.RemoveObjects(makeDropTypeStmt("", "d", false, false))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = c.ResolveType(TypeName{Name: "d", TypeMod: -1})
	assertCode(t, err, CodeUndefinedObject)
}

func TestDropTypeDomainCascade(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", ""))
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "d", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.RemoveObjects(makeDropTypeStmt("", "d", false, false))
	assertCode(t, err, CodeDependentObjects)

	err = c.RemoveObjects(makeDropTypeStmt("", "d", false, true))
	if err != nil {
		t.Fatal(err)
	}
	if rel := c.GetRelation("", "t"); rel == nil || len(rel.Columns) != 0 {
		t.Error("CASCADE should drop the dependent column and keep its table")
	}
}

func TestDomainArrayType(t *testing.T) {
	c := New()
	c.DefineDomain(makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", ""))

	oid, _, err := c.ResolveType(TypeName{Name: "d", TypeMod: -1, IsArray: true})
	if err != nil {
		t.Fatal(err)
	}
	at := c.typeByOID[oid]
	if at.Category != 'A' {
		t.Errorf("array category: got %c, want 'A'", at.Category)
	}
}

func TestDefineDomainMultipleChecks(t *testing.T) {
	c := New()
	err := c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "posint"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_CHECK, Conname: "check_pos", CookedExpr: "VALUE > 0"},
			&nodes.Constraint{Contype: nodes.CONSTR_CHECK, Conname: "check_lt100", CookedExpr: "VALUE < 100"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	dt := c.domainTypes[c.typeByName[typeKey{ns: PublicNamespace, name: "posint"}].OID]
	if len(dt.Constraints) != 2 {
		t.Fatalf("expected 2 constraints, got %d", len(dt.Constraints))
	}
	if dt.Constraints[0].Name != "check_pos" || dt.Constraints[1].Name != "check_lt100" {
		t.Errorf("constraint names mismatch: %q, %q", dt.Constraints[0].Name, dt.Constraints[1].Name)
	}
}

func TestDefineDomainRejectsUnique(t *testing.T) {
	c := New()
	err := c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_UNIQUE},
		}},
	})
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestDefineDomainRejectsPrimary(t *testing.T) {
	c := New()
	err := c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_PRIMARY},
		}},
	})
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestAlterDomainAddNonCheckError(t *testing.T) {
	c := New()
	c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
	})

	err := c.AlterDomainStmt(&nodes.AlterDomainStmt{
		Typname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Subtype: 'C',
		Def:     &nodes.Constraint{Contype: nodes.CONSTR_UNIQUE},
	})
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestDomainBaseTypeOK(t *testing.T) {
	c := New()
	// Domain over int4 (base type) should work.
	err := c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "posint"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDomainOverEnumOK(t *testing.T) {
	c := New()
	// Create enum first.
	c.DefineEnum(&nodes.CreateEnumStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "color"}}},
		Vals:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "red"}}},
	})
	// Domain over enum should work.
	err := c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "mycolor"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "color", TypeMod: -1}),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDomainOverDomainOK(t *testing.T) {
	c := New()
	// Create base domain.
	c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "posint"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
	})
	// Domain over domain should work.
	err := c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "posint2"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "posint", TypeMod: -1}),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDomainConflictNullNotNull(t *testing.T) {
	c := New()
	// CREATE DOMAIN d AS int NOT NULL NULL — conflicting
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_NOTNULL},
			&nodes.Constraint{Contype: nodes.CONSTR_NULL},
		}},
	}
	err := c.DefineDomain(stmt)
	assertCode(t, err, CodeSyntaxError)
	if !strings.Contains(err.Error(), "conflicting NULL/NOT NULL") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestDomainConflictNullNotNullReverse(t *testing.T) {
	c := New()
	// CREATE DOMAIN d AS int NULL NOT NULL — conflicting (reversed order)
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_NULL},
			&nodes.Constraint{Contype: nodes.CONSTR_NOTNULL},
		}},
	}
	err := c.DefineDomain(stmt)
	assertCode(t, err, CodeSyntaxError)
}

func TestDomainNotNullOK(t *testing.T) {
	c := New()
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_NOTNULL},
		}},
	}
	err := c.DefineDomain(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestDomainMultipleDefaultError(t *testing.T) {
	c := New()
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_DEFAULT, CookedExpr: "1"},
			&nodes.Constraint{Contype: nodes.CONSTR_DEFAULT, CookedExpr: "2"},
		}},
	}
	err := c.DefineDomain(stmt)
	assertCode(t, err, CodeSyntaxError)
	if !strings.Contains(err.Error(), "multiple default") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestDomainCheckNoInheritError(t *testing.T) {
	c := New()
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{
				Contype:     nodes.CONSTR_CHECK,
				Conname:     "chk",
				CookedExpr:  "VALUE > 0",
				IsNoInherit: true,
			},
		}},
	}
	err := c.DefineDomain(stmt)
	assertCode(t, err, CodeInvalidObjectDefinition)
	if !strings.Contains(err.Error(), "NO INHERIT") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestDomainDeferrableError(t *testing.T) {
	c := New()
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_ATTR_DEFERRABLE},
		}},
	}
	err := c.DefineDomain(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
	if !strings.Contains(err.Error(), "deferrability") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestDomainNotDeferrableError(t *testing.T) {
	c := New()
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_ATTR_NOT_DEFERRABLE},
		}},
	}
	err := c.DefineDomain(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestDomainDeferredError(t *testing.T) {
	c := New()
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_ATTR_DEFERRED},
		}},
	}
	err := c.DefineDomain(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestDomainImmediateError(t *testing.T) {
	c := New()
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{Contype: nodes.CONSTR_ATTR_IMMEDIATE},
		}},
	}
	err := c.DefineDomain(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestDomainArrayNameCollisionAutoArrayRename(t *testing.T) {
	c := New()
	schema := c.schemaByName["public"]

	// Manually register an auto-generated array type "_mydom".
	fakeArrayOID := c.oidGen.Next()
	fakeArray := &BuiltinType{
		OID:       fakeArrayOID,
		TypeName:  "_mydom",
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     ',',
		Elem:      999,
		Align:     'i',
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[fakeArrayOID] = fakeArray
	c.typeByName[typeKey{ns: schema.OID, name: "_mydom"}] = fakeArray

	// Create domain "mydom" — its array type "_mydom" collides.
	stmt := makeCreateDomainStmt("", "mydom", TypeName{Name: "int4", TypeMod: -1}, false, "", "", "")
	if err := c.DefineDomain(stmt); err != nil {
		t.Fatalf("expected success, got: %v", err)
	}

	// The old array should have been renamed.
	renamed := c.typeByOID[fakeArrayOID]
	if renamed.TypeName != "_mydom_1" {
		t.Errorf("expected renamed to _mydom_1, got %q", renamed.TypeName)
	}
}

func TestDomainCollateNonCollatableError(t *testing.T) {
	c := New()
	// CREATE DOMAIN d AS integer COLLATE "C" — int4 is not collatable.
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		CollClause: &nodes.CollateClause{
			Collname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "C"}}},
		},
	}
	err := c.DefineDomain(stmt)
	assertCode(t, err, CodeDatatypeMismatch)
	if !strings.Contains(err.Error(), "collations are not supported by type") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestDomainCollateOnTextOK(t *testing.T) {
	c := New()
	// CREATE DOMAIN d AS text COLLATE "C" — text is collatable.
	stmt := &nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "d"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "text", TypeMod: -1}),
		CollClause: &nodes.CollateClause{
			Collname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "C"}}},
		},
	}
	err := c.DefineDomain(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAlterDomainValidateConstraint(t *testing.T) {
	c := New()
	// Create domain with CHECK constraint.
	stmt := makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "d_check", "VALUE > 0")
	if err := c.DefineDomain(stmt); err != nil {
		t.Fatal(err)
	}

	oid, _, _ := c.ResolveType(TypeName{Name: "d", TypeMod: -1})
	dt := c.DomainInfo(oid)
	// pg: CREATE DOMAIN always creates constraints with convalidated = true
	if !dt.Constraints[0].ConValidated {
		t.Error("constraint should be validated at creation time (PG behavior)")
	}

	// ALTER DOMAIN d VALIDATE CONSTRAINT d_check (no-op when already validated)
	alter := &nodes.AlterDomainStmt{
		Subtype: 'V',
		Typname: makeDomainTypname("", "d"),
		Name:    "d_check",
	}
	if err := c.AlterDomainStmt(alter); err != nil {
		t.Fatal(err)
	}

	if !dt.Constraints[0].ConValidated {
		t.Error("constraint should still be validated after ALTER DOMAIN VALIDATE CONSTRAINT")
	}
}

func TestAlterDomainValidateConstraintNotFound(t *testing.T) {
	c := New()
	stmt := makeCreateDomainStmt("", "d", TypeName{Name: "int4", TypeMod: -1}, false, "", "", "")
	if err := c.DefineDomain(stmt); err != nil {
		t.Fatal(err)
	}

	alter := &nodes.AlterDomainStmt{
		Subtype: 'V',
		Typname: makeDomainTypname("", "d"),
		Name:    "nonexistent",
	}
	err := c.AlterDomainStmt(alter)
	assertCode(t, err, CodeUndefinedObject)
	if !strings.Contains(err.Error(), "nonexistent") {
		t.Errorf("unexpected message: %s", err)
	}
}
