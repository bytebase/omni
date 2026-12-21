package catalog

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// buildRichCatalog creates a catalog with a variety of objects for clone testing.
func buildRichCatalog(t *testing.T) *Catalog {
	t.Helper()
	c := New()

	// Schema.
	if err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "myschema"}); err != nil {
		t.Fatal(err)
	}

	// Table with columns + PK + CHECK.
	if err := c.DefineRelation(makeCreateTableStmt("", "users", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}, NotNull: true},
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
		{Name: "email", Type: TypeName{Name: "text", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
		{Type: ConstraintCheck, Columns: []string{"name"}, CheckExpr: "name IS NOT NULL"},
	}, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// Second table with FK to users.
	if err := c.DefineRelation(makeCreateTableStmt("", "orders", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}, NotNull: true},
		{Name: "user_id", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "amount", Type: TypeName{Name: "numeric", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
		{Type: ConstraintFK, Columns: []string{"user_id"}, RefTable: "users", RefColumns: []string{"id"}},
	}, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// Index on orders.
	if err := c.DefineIndex(makeIndexStmt("", "orders", "orders_amount_idx", []string{"amount"}, false, false)); err != nil {
		t.Fatal(err)
	}

	// Sequence.
	if err := c.DefineSequence(&nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "my_seq"},
	}); err != nil {
		t.Fatal(err)
	}

	// Enum type.
	if err := c.DefineEnum(makeCreateEnumStmt("", "color", []string{"red", "green", "blue"})); err != nil {
		t.Fatal(err)
	}

	// Domain type.
	if err := c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "posint"}}},
		Typname:    &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
	}); err != nil {
		t.Fatal(err)
	}

	// Regular function (int -> int).
	if err := c.CreateFunctionStmt(&nodes.CreateFunctionStmt{
		Funcname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "add_one"}}},
		Parameters: &nodes.List{Items: []nodes.Node{
			&nodes.FunctionParameter{
				Name:    "x",
				ArgType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
				Mode:    nodes.FUNC_PARAM_IN,
			},
		}},
		ReturnType: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "sql"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "SELECT x + 1"}}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}

	// Trigger function (returns trigger, 0 args).
	if err := c.CreateFunctionStmt(makeTriggerFuncStmt("", "trig_fn", "plpgsql", "BEGIN RETURN NEW; END;")); err != nil {
		t.Fatal(err)
	}

	// Comment on table.
	if err := c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_TABLE,
		Object:  &nodes.List{Items: []nodes.Node{&nodes.String{Str: "users"}}},
		Comment: "Users table",
	}); err != nil {
		t.Fatal(err)
	}

	// Trigger on users.
	if err := c.CreateTriggerStmt(makeCreateTrigStmt(
		"", "users", "users_trg",
		TriggerBefore, TriggerEventInsert, true,
		"", "trig_fn",
	)); err != nil {
		t.Fatal(err)
	}

	return c
}

func TestClonePreservesState(t *testing.T) {
	orig := buildRichCatalog(t)
	clone := orig.Clone()

	// Verify schemas.
	if s := clone.GetSchema("myschema"); s == nil {
		t.Fatal("clone missing schema myschema")
	}
	if s := clone.GetSchema("public"); s == nil {
		t.Fatal("clone missing schema public")
	}

	// Verify relations.
	users := clone.GetRelation("", "users")
	if users == nil {
		t.Fatal("clone missing users table")
	}
	if len(users.Columns) != 3 {
		t.Errorf("users columns: got %d, want 3", len(users.Columns))
	}

	orders := clone.GetRelation("", "orders")
	if orders == nil {
		t.Fatal("clone missing orders table")
	}

	// Verify constraints.
	usersCons := clone.ConstraintsOf(users.OID)
	if len(usersCons) < 2 {
		t.Errorf("users constraints: got %d, want >= 2", len(usersCons))
	}

	// Verify index.
	orderIdxs := clone.IndexesOf(orders.OID)
	foundAmountIdx := false
	for _, idx := range orderIdxs {
		if idx.Name == "orders_amount_idx" {
			foundAmountIdx = true
		}
	}
	if !foundAmountIdx {
		t.Error("clone missing orders_amount_idx")
	}

	// Verify sequence exists by checking internal map.
	foundSeq := false
	for _, seq := range clone.sequenceByOID {
		if seq.Name == "my_seq" {
			foundSeq = true
		}
	}
	if !foundSeq {
		t.Error("clone missing my_seq sequence")
	}

	// Verify enum type.
	enumRows := clone.QueryPgType("public")
	foundEnum := false
	for _, r := range enumRows {
		if r.TypName == "color" {
			foundEnum = true
		}
	}
	if !foundEnum {
		t.Error("clone missing color enum type")
	}

	// Verify function.
	procRows := clone.QueryPgProc("public")
	foundFunc := false
	for _, r := range procRows {
		if r.ProName == "add_one" {
			foundFunc = true
		}
	}
	if !foundFunc {
		t.Error("clone missing add_one function")
	}

	// Verify trigger.
	foundTrig := false
	for _, r := range clone.triggersByRel[users.OID] {
		if r.Name == "users_trg" {
			foundTrig = true
		}
	}
	if !foundTrig {
		t.Error("clone missing users_trg trigger")
	}

	// Verify comment.
	foundComment := false
	for key, text := range clone.comments {
		if key.ObjOID == users.OID && text == "Users table" {
			foundComment = true
		}
	}
	if !foundComment {
		t.Error("clone missing comment on users table")
	}
}

func TestCloneIsolation_ModifyClone(t *testing.T) {
	orig := buildRichCatalog(t)
	clone := orig.Clone()

	// Add a table to the clone.
	err := clone.DefineRelation(makeCreateTableStmt("", "extra", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// Clone should have it.
	if r := clone.GetRelation("", "extra"); r == nil {
		t.Fatal("clone should have 'extra' table")
	}

	// Original should NOT have it.
	if r := orig.GetRelation("", "extra"); r != nil {
		t.Fatal("original should NOT have 'extra' table")
	}
}

func TestCloneIsolation_ModifyOriginal(t *testing.T) {
	orig := buildRichCatalog(t)
	clone := orig.Clone()

	// Add a table to the original.
	err := orig.DefineRelation(makeCreateTableStmt("", "extra2", []ColumnDef{
		{Name: "y", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// Original should have it.
	if r := orig.GetRelation("", "extra2"); r == nil {
		t.Fatal("original should have 'extra2' table")
	}

	// Clone should NOT have it.
	if r := clone.GetRelation("", "extra2"); r != nil {
		t.Fatal("clone should NOT have 'extra2' table")
	}
}

func TestCloneSchemaPointerIntegrity(t *testing.T) {
	orig := buildRichCatalog(t)
	clone := orig.Clone()

	// Verify that Schema pointers on cloned relations point to cloned schemas, not original.
	users := clone.GetRelation("", "users")
	if users == nil {
		t.Fatal("clone missing users")
	}
	clonePublic := clone.GetSchema("public")
	if users.Schema != clonePublic {
		t.Error("cloned relation's Schema pointer does not match cloned schema")
	}

	// Same for indexes.
	for _, idx := range clone.IndexesOf(users.OID) {
		if idx.Schema != clonePublic {
			t.Errorf("cloned index %s Schema pointer mismatch", idx.Name)
		}
	}

	// Same for sequences.
	for _, seq := range clone.sequenceByOID {
		if seq.Schema.OID == PublicNamespace && seq.Schema != clonePublic {
			t.Errorf("cloned sequence %s Schema pointer mismatch", seq.Name)
		}
	}
}

func TestCloneOIDGeneratorIsolation(t *testing.T) {
	orig := buildRichCatalog(t)
	clone := orig.Clone()

	// Get OID generators.
	origNext := orig.oidGen.Next()
	cloneNext := clone.oidGen.Next()

	if origNext != cloneNext {
		t.Errorf("oid generators should start at same value: orig=%d, clone=%d", origNext, cloneNext)
	}

	// Advance clone further.
	clone.oidGen.Next()
	clone.oidGen.Next()

	// Original should not be affected.
	origNext2 := orig.oidGen.Next()
	if origNext2 != origNext+1 {
		t.Errorf("original oid generator affected by clone: got %d, want %d", origNext2, origNext+1)
	}
}

func TestCloneBuiltinTypesShared(t *testing.T) {
	orig := New()
	clone := orig.Clone()

	// Builtin types should be the same pointer.
	origBool := orig.TypeByOID(BOOLOID)
	cloneBool := clone.TypeByOID(BOOLOID)
	if origBool != cloneBool {
		t.Error("builtin type BOOL should be shared between original and clone")
	}
}

func TestCloneSessionUserIsolation(t *testing.T) {
	orig := New()
	orig.SetSessionUser("alice")
	orig.SetRole("bob")

	clone := orig.Clone()

	if clone.SessionUser() != "alice" {
		t.Errorf("clone sessionUser=%q, want %q", clone.SessionUser(), "alice")
	}
	if clone.CurrentUser() != "bob" {
		t.Errorf("clone currentUser=%q, want %q", clone.CurrentUser(), "bob")
	}

	clone.SetRole("charlie")
	if orig.CurrentUser() != "bob" {
		t.Errorf("original currentUser changed to %q after clone SetRole", orig.CurrentUser())
	}
}

func TestCloneIndexExprsIsolation(t *testing.T) {
	orig := New()

	_, err := orig.Exec(`
		CREATE TABLE t1 (data jsonb);
		CREATE INDEX t1_expr_idx ON t1 ((data->>'name'));
	`, nil)
	if err != nil {
		t.Fatal(err)
	}

	rel := orig.GetRelation("", "t1")
	if rel == nil {
		t.Fatal("missing t1")
	}

	var origIdx *Index
	for _, idx := range orig.IndexesOf(rel.OID) {
		if idx.Name == "t1_expr_idx" {
			origIdx = idx
			break
		}
	}
	if origIdx == nil {
		t.Fatal("missing t1_expr_idx")
	}
	if len(origIdx.Exprs) == 0 {
		t.Fatal("expected expression index to have Exprs")
	}
	origExpr := origIdx.Exprs[0]

	clone := orig.Clone()
	cloneRel := clone.GetRelation("", "t1")
	var cloneIdx *Index
	for _, idx := range clone.IndexesOf(cloneRel.OID) {
		if idx.Name == "t1_expr_idx" {
			cloneIdx = idx
			break
		}
	}
	if cloneIdx == nil {
		t.Fatal("clone missing t1_expr_idx")
	}

	// Mutate clone's Exprs.
	cloneIdx.Exprs[0] = "MUTATED"

	// Original must be unchanged.
	if origIdx.Exprs[0] != origExpr {
		t.Errorf("original index Exprs[0] changed to %q after clone mutation", origIdx.Exprs[0])
	}
}

func TestCloneUserProcSliceIsolation(t *testing.T) {
	orig := New()

	_, err := orig.Exec(`
		CREATE FUNCTION myfunc(IN a integer, OUT b text, OUT c integer)
		RETURNS record
		LANGUAGE sql AS 'SELECT a::text, a';
	`, nil)
	if err != nil {
		t.Fatal(err)
	}

	var origProc *UserProc
	for _, up := range orig.userProcs {
		if up.Name == "myfunc" {
			origProc = up
			break
		}
	}
	if origProc == nil {
		t.Fatal("missing myfunc")
	}
	if len(origProc.ArgNames) < 2 {
		t.Fatalf("expected 2 arg names, got %d", len(origProc.ArgNames))
	}
	origName := origProc.ArgNames[0]

	clone := orig.Clone()

	var cloneProc *UserProc
	for _, up := range clone.userProcs {
		if up.Name == "myfunc" {
			cloneProc = up
			break
		}
	}
	if cloneProc == nil {
		t.Fatal("clone missing myfunc")
	}

	// Mutate clone's ArgNames.
	cloneProc.ArgNames[0] = "MUTATED"

	// Original must be unchanged.
	if origProc.ArgNames[0] != origName {
		t.Errorf("original proc ArgNames[0] changed to %q after clone mutation", origProc.ArgNames[0])
	}

	origBP := orig.procByOID[origProc.OID]
	cloneBP := clone.procByOID[cloneProc.OID]
	if origBP == nil || cloneBP == nil {
		t.Fatal("missing procByOID entry")
	}
	if len(origBP.ArgNames) < 2 || len(origBP.ArgModes) < 2 {
		t.Fatalf("expected builtin proc arg metadata, got names=%v modes=%v", origBP.ArgNames, origBP.ArgModes)
	}
	origBPName := origBP.ArgNames[0]
	origBPMode := origBP.ArgModes[0]

	// Mutate clone's BuiltinProc argument metadata.
	cloneBP.ArgNames[0] = "MUTATED"
	cloneBP.ArgModes[0] = 'o'

	// Original BuiltinProc metadata must be unchanged.
	if origBP.ArgNames[0] != origBPName {
		t.Errorf("original BuiltinProc ArgNames[0] changed to %q after clone mutation", origBP.ArgNames[0])
	}
	if origBP.ArgModes[0] != origBPMode {
		t.Errorf("original BuiltinProc ArgModes[0] changed to %q after clone mutation", origBP.ArgModes[0])
	}
}

func TestCloneExecIsolation(t *testing.T) {
	orig := New()

	_, err := orig.Exec(`
		CREATE TABLE parent (id integer PRIMARY KEY);
		CREATE TABLE child (
			id integer PRIMARY KEY,
			parent_id integer REFERENCES parent(id)
		);
	`, nil)
	if err != nil {
		t.Fatal(err)
	}

	origParent := orig.GetRelation("", "parent")
	origChild := orig.GetRelation("", "child")
	origChildConCount := len(orig.ConstraintsOf(origChild.OID))

	clone := orig.Clone()

	// DROP parent CASCADE on clone — should remove FK from child too.
	results, err := clone.Exec("DROP TABLE parent CASCADE;", nil)
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Error != nil {
		t.Fatal(results[0].Error)
	}

	// Clone: parent gone, child FK removed.
	if clone.GetRelation("", "parent") != nil {
		t.Error("clone should not have parent after DROP CASCADE")
	}

	// Original: parent still exists, child constraints unchanged.
	if orig.GetRelation("", "parent") == nil {
		t.Error("original parent should still exist")
	}
	if origParent.Name != "parent" {
		t.Error("original parent relation corrupted")
	}
	if len(orig.ConstraintsOf(origChild.OID)) != origChildConCount {
		t.Errorf("original child constraints changed: got %d, want %d",
			len(orig.ConstraintsOf(origChild.OID)), origChildConCount)
	}
}

func TestClonePreservesObjectOrder(t *testing.T) {
	var sql strings.Builder
	sql.WriteString("CREATE TABLE t (c integer);\nCREATE FUNCTION trg() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';\n")
	for i := range 12 {
		fmt.Fprintf(&sql, "ALTER TABLE t ADD CONSTRAINT k%d CHECK (c > %d);\n", i, i)
		fmt.Fprintf(&sql, "CREATE INDEX i%d ON t (c);\n", i)
		fmt.Fprintf(&sql, "CREATE TRIGGER g%d BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION trg();\n", i)
		fmt.Fprintf(&sql, "CREATE POLICY p%d ON t USING (c > %d);\n", i, i)
		fmt.Fprintf(&sql, "CREATE FUNCTION f(%s) RETURNS integer LANGUAGE sql AS 'SELECT 1';\n", strings.TrimSuffix(strings.Repeat("integer,", i+1), ","))
	}
	orig := New()
	results, err := orig.Exec(sql.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Error != nil {
			t.Fatalf("%s: %v", r.SQL, r.Error)
		}
	}
	rel := orig.GetRelation("", "t").OID

	clone := orig.Clone()
	assertSameOrder(t, orig.consByRel[rel], clone.consByRel[rel], func(c *Constraint) string { return c.Name })
	assertSameOrder(t, orig.indexesByRel[rel], clone.indexesByRel[rel], func(i *Index) string { return i.Name })
	assertSameOrder(t, orig.triggersByRel[rel], clone.triggersByRel[rel], func(g *Trigger) string { return g.Name })
	assertSameOrder(t, orig.policiesByRel[rel], clone.policiesByRel[rel], func(p *Policy) string { return p.Name })
	assertSameOrder(t, orig.procByName["f"], clone.procByName["f"], func(p *BuiltinProc) string { return fmt.Sprint(p.OID) })
}

func assertSameOrder[T any](t *testing.T, orig, clone []*T, name func(*T) string) {
	t.Helper()
	want, got := make([]string, len(orig)), make([]string, len(clone))
	for i, o := range orig {
		want[i] = name(o)
	}
	for i, o := range clone {
		got[i] = name(o)
	}
	if len(want) < 12 || !slices.Equal(want, got) {
		t.Errorf("clone order = %v, want %v", got, want)
	}
}

// A statement that renames or moves a built-in type changes the catalog it
// runs on alone: every catalog in the process shares BuiltinTypes, and a
// clone shares its parent's types.
func TestBuiltinTypeWriteStaysInItsCatalog(t *testing.T) {
	builtins := BuiltinTypes
	in := func(c *Catalog, ns uint32, name string) *BuiltinType {
		return c.typeByName[typeKey{ns: ns, name: name}]
	}
	exec := func(c *Catalog, sql string) {
		t.Helper()
		res, err := c.Exec(sql, nil)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		for _, r := range res {
			if r.Error != nil {
				t.Fatalf("%s: %v", r.SQL, r.Error)
			}
		}
	}
	untouched := func(c *Catalog, who string) {
		t.Helper()
		for oid, name := range map[uint32]string{INT4RANGEOID: "int4range", INT4RANGEARRAYOID: "_int4range"} {
			if typ := in(c, PGCatalogNamespace, name); typ != c.typeByOID[oid] || typ == nil || typ.TypeName != name || typ.Namespace != PGCatalogNamespace {
				t.Errorf("%s: pg_catalog.%s is not as built in", who, name)
			}
		}
	}

	parent := New()
	other := New()
	renamed := parent.Clone()
	exec(renamed, "ALTER TYPE pg_catalog.int4range RENAME TO r")
	if typ := in(renamed, PGCatalogNamespace, "r"); typ == nil || typ.OID != INT4RANGEOID {
		t.Errorf("the renaming catalog has no pg_catalog.r")
	}
	if typ := in(renamed, PGCatalogNamespace, "_r"); typ == nil || typ.OID != INT4RANGEARRAYOID {
		t.Errorf("the renaming catalog has no pg_catalog._r")
	}
	moved := renamed.Clone()
	exec(moved, "CREATE SCHEMA s; ALTER TYPE pg_catalog.r SET SCHEMA s")
	s := moved.schemaByName["s"]
	if typ := in(moved, s.OID, "r"); typ == nil || typ.OID != INT4RANGEOID {
		t.Errorf("the moving catalog has no s.r")
	}
	if typ := in(moved, s.OID, "_r"); typ == nil || typ.OID != INT4RANGEARRAYOID {
		t.Errorf("the moving catalog has no s._r")
	}
	if typ := in(renamed, PGCatalogNamespace, "r"); typ == nil || typ.Namespace != PGCatalogNamespace {
		t.Errorf("moving the clone's type moved its parent's")
	}
	untouched(parent, "the parent")
	untouched(other, "another catalog")
	untouched(New(), "a new catalog")
	if BuiltinTypes != builtins {
		t.Errorf("BuiltinTypes changed")
	}
}
