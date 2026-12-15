package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

func TestDefineRangePseudoTypeError(t *testing.T) {
	c := New()
	// "any" is a pseudo-type — cannot be a range subtype.
	stmt := &nodes.CreateRangeStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "anyrange"}}},
		Params: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "subtype",
				Arg: &nodes.TypeName{
					Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "anyelement"}}},
				},
			},
		}},
	}
	err := c.DefineRange(stmt)
	assertCode(t, err, CodeDatatypeMismatch)
	if !strings.Contains(err.Error(), "range subtype cannot be") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestEnumArrayNameCollisionAutoRename(t *testing.T) {
	c := New()
	// First, create an enum called "_myenum" so its array type is "__myenum".
	// Then create an enum called "myenum" — its array type "_myenum" would collide
	// with the first enum. The old "_myenum" should be renamed.
	stmt1 := &nodes.CreateEnumStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "_myenum"}}},
		Vals:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "x"}}},
	}
	if err := c.DefineEnum(stmt1); err != nil {
		t.Fatal(err)
	}

	// Verify "_myenum" type and "__myenum" array type exist.
	oid1, _, err := c.ResolveType(TypeName{Name: "_myenum", TypeMod: -1})
	if err != nil {
		t.Fatal(err)
	}
	bt1 := c.typeByOID[oid1]
	if bt1.Type != 'e' {
		t.Errorf("expected enum type, got %c", bt1.Type)
	}

	// Now create "myenum" — array type "_myenum" collides with enum "_myenum".
	// Since "_myenum" is NOT an auto-generated array type (it's an enum), we should
	// NOT rename it, and the collision should fail.
	// Actually, let me re-read the requirement: the array type of "_myenum" enum is "__myenum".
	// When we create "myenum" enum, its array type would be "_myenum".
	// The existing "_myenum" is the enum type itself (Type='e', Category='E'), NOT an array type.
	// So moveArrayTypeName should return an error because it's not an auto-generated array.
	stmt2 := &nodes.CreateEnumStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myenum"}}},
		Vals:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "a"}}},
	}
	err = c.DefineEnum(stmt2)
	assertCode(t, err, CodeDuplicateObject)
}

func TestEnumArrayNameCollisionAutoArrayRename(t *testing.T) {
	c := New()
	// Create an enum "foo" — this creates array type "_foo".
	stmt1 := &nodes.CreateEnumStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "foo"}}},
		Vals:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "a"}}},
	}
	if err := c.DefineEnum(stmt1); err != nil {
		t.Fatal(err)
	}

	// Drop enum "foo" but keep array type "_foo" around by registering a new type "foo"
	// that has "_foo" as its array (simulating the scenario).
	// Actually, let's test the real scenario:
	// Create domain "foo" to test that when a domain creates array type "_foo",
	// if "_foo" already exists as an auto-generated array (from enum), it gets renamed.

	// The enum created "_foo" array type. Now create domain "foo" — this will
	// try to create "_foo" array type. But "_foo" already exists as an auto-generated
	// array type. moveArrayTypeName should rename it.
	// Wait — we can't create a type named "foo" because the enum already occupies it.

	// Better test: Create an enum "bar", then create a type named "_bar" which is
	// also an auto-generated array. This is a bit contrived, but let's use a
	// more realistic scenario:
	// 1. Create type "x" which gets array "_x"
	// 2. Drop type "x" (but array "_x" stays as orphan in name map)
	// Actually, let's just test that the rename works on the enum scenario properly.

	// The simplest real-world scenario: Create composite type first, then enum.
	// composite type "ct" gets array "_ct", then enum "ct" would fail because
	// "ct" already exists. But we want to test array collision specifically.

	// Let's just directly verify moveArrayTypeName works:
	schema := c.schemaByName["public"]

	// Manually register an array type "_testtype" that looks auto-generated.
	fakeArrayOID := c.oidGen.Next()
	fakeArray := &BuiltinType{
		OID:       fakeArrayOID,
		TypeName:  "_testtype",
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     ',',
		Elem:      999, // points to something
		Align:     'i',
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[fakeArrayOID] = fakeArray
	c.typeByName[typeKey{ns: schema.OID, name: "_testtype"}] = fakeArray

	// Now create enum "testtype" — its array "_testtype" collides with the existing array.
	// moveArrayTypeName should rename the old one to "_testtype_1".
	stmt := &nodes.CreateEnumStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "testtype"}}},
		Vals:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "val1"}}},
	}
	if err := c.DefineEnum(stmt); err != nil {
		t.Fatalf("expected success, got: %v", err)
	}

	// The old array should have been renamed to "_testtype_1".
	renamed := c.typeByOID[fakeArrayOID]
	if renamed.TypeName != "_testtype_1" {
		t.Errorf("expected renamed to _testtype_1, got %q", renamed.TypeName)
	}
	// And the new enum's array should be "_testtype".
	enumOID, _, _ := c.ResolveType(TypeName{Name: "testtype", TypeMod: -1})
	enumBt := c.typeByOID[enumOID]
	newArray := c.typeByOID[enumBt.Array]
	if newArray.TypeName != "_testtype" {
		t.Errorf("expected new array to be _testtype, got %q", newArray.TypeName)
	}
}

func TestRangeArrayNameCollisionAutoArrayRename(t *testing.T) {
	c := New()
	schema := c.schemaByName["public"]

	// Manually register an auto-generated array type "_myrange".
	fakeArrayOID := c.oidGen.Next()
	fakeArray := &BuiltinType{
		OID:       fakeArrayOID,
		TypeName:  "_myrange",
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
	c.typeByName[typeKey{ns: schema.OID, name: "_myrange"}] = fakeArray

	// Create range "myrange" — its array type "_myrange" collides.
	stmt := &nodes.CreateRangeStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myrange"}}},
		Params: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "subtype",
				Arg: &nodes.TypeName{
					Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
				},
			},
		}},
	}
	if err := c.DefineRange(stmt); err != nil {
		t.Fatalf("expected success, got: %v", err)
	}

	// The old array should have been renamed.
	renamed := c.typeByOID[fakeArrayOID]
	if renamed.TypeName != "_myrange_1" {
		t.Errorf("expected renamed to _myrange_1, got %q", renamed.TypeName)
	}
}

func TestArrayNameCollisionNonArrayError(t *testing.T) {
	c := New()
	// Create a non-array type named "_myenum2" (an enum, not an auto-generated array).
	stmt1 := &nodes.CreateEnumStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "_myenum2"}}},
		Vals:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "x"}}},
	}
	if err := c.DefineEnum(stmt1); err != nil {
		t.Fatal(err)
	}

	// Try to create "myenum2" — its array "_myenum2" collides with the enum
	// (which is not an auto-generated array), so it should error.
	stmt2 := &nodes.CreateEnumStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myenum2"}}},
		Vals:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "a"}}},
	}
	err := c.DefineEnum(stmt2)
	assertCode(t, err, CodeDuplicateObject)
}

func TestRangeCollationNonCollatableError(t *testing.T) {
	c := New()
	// CREATE TYPE myrange AS RANGE (subtype = integer, collation = "C")
	// integer is not collatable — should error.
	stmt := &nodes.CreateRangeStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myrange"}}},
		Params: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "subtype",
				Arg: &nodes.TypeName{
					Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
				},
			},
			&nodes.DefElem{
				Defname: "collation",
				Arg:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "C"}}},
			},
		}},
	}
	err := c.DefineRange(stmt)
	assertCode(t, err, CodeDatatypeMismatch)
	if !strings.Contains(err.Error(), "collations are not supported by type") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestRangeCollationOnTextOK(t *testing.T) {
	c := New()
	// CREATE TYPE myrange AS RANGE (subtype = text, collation = "C") — text is collatable.
	stmt := &nodes.CreateRangeStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myrange"}}},
		Params: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "subtype",
				Arg: &nodes.TypeName{
					Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "text"}}},
				},
			},
			&nodes.DefElem{
				Defname: "collation",
				Arg:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "C"}}},
			},
		}},
	}
	err := c.DefineRange(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRangeDuplicateSubtypeError(t *testing.T) {
	c := New()
	// CREATE TYPE myrange AS RANGE (subtype = integer, subtype = text) — duplicate
	stmt := &nodes.CreateRangeStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myrange"}}},
		Params: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "subtype",
				Arg: &nodes.TypeName{
					Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
				},
			},
			&nodes.DefElem{
				Defname: "subtype",
				Arg: &nodes.TypeName{
					Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "text"}}},
				},
			},
		}},
	}
	err := c.DefineRange(stmt)
	assertCode(t, err, CodeInvalidParameterValue)
	if !strings.Contains(err.Error(), "conflicting or redundant") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestRangeDuplicateCollationError(t *testing.T) {
	c := New()
	stmt := &nodes.CreateRangeStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myrange"}}},
		Params: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "subtype",
				Arg: &nodes.TypeName{
					Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "text"}}},
				},
			},
			&nodes.DefElem{
				Defname: "collation",
				Arg:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "C"}}},
			},
			&nodes.DefElem{
				Defname: "collation",
				Arg:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "POSIX"}}},
			},
		}},
	}
	err := c.DefineRange(stmt)
	assertCode(t, err, CodeInvalidParameterValue)
	if !strings.Contains(err.Error(), "conflicting or redundant") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestRangeNoCollationOnIntOK(t *testing.T) {
	c := New()
	stmt := &nodes.CreateRangeStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "intrange"}}},
		Params: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "subtype",
				Arg: &nodes.TypeName{
					Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
				},
			},
		}},
	}
	err := c.DefineRange(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestMultirangeAutoCreation(t *testing.T) {
	c := New()
	stmts := parseStmts(t, `CREATE TYPE intrange AS RANGE (subtype = int4);`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create range: %v", err)
		}
	}

	nsOID := defaultSchemaOID(t, c)

	// The range type should exist.
	rangeType := c.typeByName[typeKey{ns: nsOID, name: "intrange"}]
	if rangeType == nil {
		t.Fatal("range type 'intrange' not found")
	}

	// The multirange type should be auto-created.
	mrType := c.typeByName[typeKey{ns: nsOID, name: "intmultirange"}]
	if mrType == nil {
		t.Fatal("multirange type 'intmultirange' not found")
	}
	if mrType.Type != 'm' {
		t.Errorf("expected multirange type kind 'm', got %c", mrType.Type)
	}

	// The multirange array type should exist.
	mrArrayType := c.typeByName[typeKey{ns: nsOID, name: "_intmultirange"}]
	if mrArrayType == nil {
		t.Fatal("multirange array type '_intmultirange' not found")
	}
	if mrArrayType.Category != 'A' {
		t.Errorf("expected array category 'A', got %c", mrArrayType.Category)
	}

	// RangeType metadata should link to multirange.
	ri := c.RangeInfo(rangeType.OID)
	if ri == nil {
		t.Fatal("RangeInfo not found")
	}
	if ri.MultirangeOID != mrType.OID {
		t.Errorf("expected MultirangeOID=%d, got %d", mrType.OID, ri.MultirangeOID)
	}
}

func TestMultirangeArrayLink(t *testing.T) {
	c := New()
	stmts := parseStmts(t, `CREATE TYPE floatrange AS RANGE (subtype = float8);`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create range: %v", err)
		}
	}

	nsOID := defaultSchemaOID(t, c)
	mrType := c.typeByName[typeKey{ns: nsOID, name: "floatmultirange"}]
	if mrType == nil {
		t.Fatal("multirange type not found")
	}

	// multirange.Array should point to its array type.
	if mrType.Array == 0 {
		t.Error("multirange type has no array OID")
	}
	mrArray := c.typeByOID[mrType.Array]
	if mrArray == nil {
		t.Error("multirange array type not found by OID")
	} else if mrArray.Elem != mrType.OID {
		t.Errorf("multirange array Elem=%d, expected %d", mrArray.Elem, mrType.OID)
	}
}

func TestMultirangeDependency(t *testing.T) {
	c := New()
	stmts := parseStmts(t, `CREATE TYPE textrange AS RANGE (subtype = text);`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create range: %v", err)
		}
	}

	nsOID := defaultSchemaOID(t, c)
	rangeType := c.typeByName[typeKey{ns: nsOID, name: "textrange"}]
	mrType := c.typeByName[typeKey{ns: nsOID, name: "textmultirange"}]
	if rangeType == nil || mrType == nil {
		t.Fatal("types not found")
	}

	// Verify dependency: multirange → range.
	found := false
	for _, dep := range c.deps {
		if dep.ObjOID == mrType.OID && dep.RefOID == rangeType.OID {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected dependency from multirange to range type")
	}
}

func TestExistingRangeStillWorks(t *testing.T) {
	c := New()
	stmts := parseStmts(t, `
		CREATE TYPE numrange2 AS RANGE (subtype = numeric);
		CREATE TABLE t_range (r numrange2);
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	rel := c.GetRelation("", "t_range")
	if rel == nil {
		t.Fatal("table not found")
	}
	if len(rel.Columns) != 1 {
		t.Fatalf("expected 1 column, got %d", len(rel.Columns))
	}

	// Verify the column type is the range type.
	nsOID := defaultSchemaOID(t, c)
	rangeType := c.typeByName[typeKey{ns: nsOID, name: "numrange2"}]
	if rangeType == nil {
		t.Fatal("range type not found")
	}
	if rel.Columns[0].TypeOID != rangeType.OID {
		t.Errorf("expected column type %d, got %d", rangeType.OID, rel.Columns[0].TypeOID)
	}

	// Check that multirange was also created.
	mrType := c.typeByName[typeKey{ns: nsOID, name: "nummultirange2"}]
	if mrType == nil {
		t.Error("multirange type not auto-created for range")
	}
}

func TestDefineType_ShellType(t *testing.T) {
	c := New()

	// CREATE TYPE mytype; — shell type
	stmts := parseStmts(t, `CREATE TYPE mytype`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create shell type: %v", err)
		}
	}

	// Verify shell type exists but is not defined.
	ns := defaultSchemaOID(t, c)
	bt := c.typeByName[typeKey{ns: ns, name: "mytype"}]
	if bt == nil {
		t.Fatal("shell type not found")
	}
	if bt.IsDefined {
		t.Error("shell type should not be IsDefined")
	}
}

func TestDefineType_DuplicateShellType(t *testing.T) {
	c := New()

	stmts := parseStmts(t, `CREATE TYPE mytype`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create shell type: %v", err)
		}
	}

	// Second CREATE TYPE mytype should fail.
	stmts = parseStmts(t, `CREATE TYPE mytype`)
	for _, s := range stmts {
		err := c.ProcessUtility(s)
		if err == nil {
			t.Fatal("expected error for duplicate shell type")
		}
		if !strings.Contains(err.Error(), "already exists") {
			t.Errorf("expected 'already exists' error, got: %v", err)
		}
	}
}

func TestDefineType_FullType(t *testing.T) {
	c := New()

	// Phase 1: create shell type.
	stmts := parseStmts(t, `CREATE TYPE mytype`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create shell type: %v", err)
		}
	}

	// Phase 2: full definition.
	stmts = parseStmts(t, `CREATE TYPE mytype (
		INPUT = int4in,
		OUTPUT = int4out,
		INTERNALLENGTH = 4,
		PASSEDBYVALUE,
		ALIGNMENT = int4,
		STORAGE = plain,
		CATEGORY = 'N'
	)`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create full type: %v", err)
		}
	}

	// Verify full type.
	ns := defaultSchemaOID(t, c)
	bt := c.typeByName[typeKey{ns: ns, name: "mytype"}]
	if bt == nil {
		t.Fatal("type not found")
	}
	if !bt.IsDefined {
		t.Error("type should be IsDefined")
	}
	if bt.Type != 'b' {
		t.Errorf("expected Type='b', got %c", bt.Type)
	}
	if bt.Len != 4 {
		t.Errorf("expected Len=4, got %d", bt.Len)
	}
	if !bt.ByVal {
		t.Error("expected ByVal=true")
	}
	if bt.Align != 'i' {
		t.Errorf("expected Align='i', got %c", bt.Align)
	}
	if bt.Storage != 'p' {
		t.Errorf("expected Storage='p', got %c", bt.Storage)
	}
	if bt.Category != 'N' {
		t.Errorf("expected Category='N', got %c", bt.Category)
	}
	if bt.Input == 0 {
		t.Error("expected Input OID to be set")
	}
	if bt.Output == 0 {
		t.Error("expected Output OID to be set")
	}

	// Verify array type was created.
	arrBt := c.typeByName[typeKey{ns: ns, name: "_mytype"}]
	if arrBt == nil {
		t.Fatal("array type not found")
	}
	if arrBt.Category != 'A' {
		t.Errorf("expected array Category='A', got %c", arrBt.Category)
	}
	if arrBt.Elem != bt.OID {
		t.Errorf("expected array Elem=%d, got %d", bt.OID, arrBt.Elem)
	}
}

func TestDefineType_MissingShellType(t *testing.T) {
	c := New()

	// Full CREATE TYPE without a shell type should fail.
	stmts := parseStmts(t, `CREATE TYPE noexist (
		INPUT = int4in,
		OUTPUT = int4out
	)`)
	for _, s := range stmts {
		err := c.ProcessUtility(s)
		if err == nil {
			t.Fatal("expected error for missing shell type")
		}
		if !strings.Contains(err.Error(), "does not exist") {
			t.Errorf("expected 'does not exist' error, got: %v", err)
		}
	}
}

func TestDefineType_MissingInput(t *testing.T) {
	c := New()

	stmts := parseStmts(t, `CREATE TYPE mytype`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	// Missing INPUT function.
	stmts = parseStmts(t, `CREATE TYPE mytype (OUTPUT = int4out)`)
	for _, s := range stmts {
		err := c.ProcessUtility(s)
		if err == nil {
			t.Fatal("expected error for missing input function")
		}
		if !strings.Contains(err.Error(), "input function must be specified") {
			t.Errorf("expected 'input function must be specified' error, got: %v", err)
		}
	}
}

func TestDefineType_MissingOutput(t *testing.T) {
	c := New()

	stmts := parseStmts(t, `CREATE TYPE mytype`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	// Missing OUTPUT function.
	stmts = parseStmts(t, `CREATE TYPE mytype (INPUT = int4in)`)
	for _, s := range stmts {
		err := c.ProcessUtility(s)
		if err == nil {
			t.Fatal("expected error for missing output function")
		}
		if !strings.Contains(err.Error(), "output function must be specified") {
			t.Errorf("expected 'output function must be specified' error, got: %v", err)
		}
	}
}
