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
	assertCode(t, err, CodeWrongObjectType)
	if !strings.Contains(err.Error(), "range collation specified but subtype does not support collation") {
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
	assertCode(t, err, CodeSyntaxError)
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
	assertCode(t, err, CodeSyntaxError)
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

	// Phase 1: create the shell type and the I/O functions that name it.
	stmts := parseStmts(t, `CREATE TYPE mytype;
		CREATE FUNCTION mytype_in(cstring) RETURNS mytype LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
		CREATE FUNCTION mytype_out(mytype) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out'`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("create shell type: %v", err)
		}
	}

	// Phase 2: full definition.
	stmts = parseStmts(t, `CREATE TYPE mytype (
		INPUT = mytype_in,
		OUTPUT = mytype_out,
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
