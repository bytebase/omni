package catalog

import (
	"fmt"
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// makeCreateTrigStmt builds a CreateTrigStmt from test parameters.
func makeCreateTrigStmt(schema, table, name string, timing TriggerTiming, events TriggerEvent, forEachRow bool, funcSchema, funcName string) *nodes.CreateTrigStmt {
	var tm int16
	switch timing {
	case TriggerBefore:
		tm = nodes.TRIGGER_TYPE_BEFORE
	case TriggerInsteadOf:
		tm = nodes.TRIGGER_TYPE_INSTEAD
	default:
		tm = nodes.TRIGGER_TYPE_AFTER
	}

	var ev int16
	if events&TriggerEventInsert != 0 {
		ev |= nodes.TRIGGER_TYPE_INSERT
	}
	if events&TriggerEventUpdate != 0 {
		ev |= nodes.TRIGGER_TYPE_UPDATE
	}
	if events&TriggerEventDelete != 0 {
		ev |= nodes.TRIGGER_TYPE_DELETE
	}
	if events&TriggerEventTruncate != 0 {
		ev |= nodes.TRIGGER_TYPE_TRUNCATE
	}

	var fnItems []nodes.Node
	if funcSchema != "" {
		fnItems = append(fnItems, &nodes.String{Str: funcSchema})
	}
	fnItems = append(fnItems, &nodes.String{Str: funcName})

	return &nodes.CreateTrigStmt{
		Trigname: name,
		Relation: &nodes.RangeVar{Schemaname: schema, Relname: table},
		Funcname: &nodes.List{Items: fnItems},
		Row:      forEachRow,
		Timing:   tm,
		Events:   ev,
	}
}

// makeCreateTrigStmtReplace builds a CreateTrigStmt with Replace=true.
func makeCreateTrigStmtReplace(schema, table, name string, timing TriggerTiming, events TriggerEvent, forEachRow bool, funcSchema, funcName string) *nodes.CreateTrigStmt {
	stmt := makeCreateTrigStmt(schema, table, name, timing, events, forEachRow, funcSchema, funcName)
	stmt.Replace = true
	return stmt
}

// makeCreateTrigStmtWithColumns builds a CreateTrigStmt with UPDATE OF columns.
func makeCreateTrigStmtWithColumns(schema, table, name string, timing TriggerTiming, events TriggerEvent, forEachRow bool, funcSchema, funcName string, columns []string) *nodes.CreateTrigStmt {
	stmt := makeCreateTrigStmt(schema, table, name, timing, events, forEachRow, funcSchema, funcName)
	if len(columns) > 0 {
		var items []nodes.Node
		for _, col := range columns {
			items = append(items, &nodes.String{Str: col})
		}
		stmt.Columns = &nodes.List{Items: items}
	}
	return stmt
}

// makeDropTrigStmt builds a DropStmt for DROP TRIGGER.
func makeDropTrigStmt(schema, table, name string, ifExists, cascade bool) *nodes.DropStmt {
	behavior := int(nodes.DROP_RESTRICT)
	if cascade {
		behavior = int(nodes.DROP_CASCADE)
	}

	var items []nodes.Node
	if schema != "" {
		items = []nodes.Node{&nodes.String{Str: schema}, &nodes.String{Str: table}, &nodes.String{Str: name}}
	} else {
		items = []nodes.Node{&nodes.String{Str: table}, &nodes.String{Str: name}}
	}

	return &nodes.DropStmt{
		Objects:    &nodes.List{Items: []nodes.Node{&nodes.List{Items: items}}},
		RemoveType: int(nodes.OBJECT_TRIGGER),
		Behavior:   behavior,
		Missing_ok: ifExists,
	}
}

// makeTriggerFuncStmt builds a CreateFunctionStmt for a trigger function.
func makeTriggerFuncStmt(schema, name string, language, body string) *nodes.CreateFunctionStmt {
	var nameItems []nodes.Node
	if schema != "" {
		nameItems = append(nameItems, &nodes.String{Str: schema})
	}
	nameItems = append(nameItems, &nodes.String{Str: name})

	var opts []nodes.Node
	opts = append(opts, &nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: language}})
	opts = append(opts, &nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: body}}}})

	return &nodes.CreateFunctionStmt{
		Funcname:   &nodes.List{Items: nameItems},
		ReturnType: makeTypeNameNode(TypeName{Name: "trigger", TypeMod: -1}),
		Options:    &nodes.List{Items: opts},
	}
}

// makeNonTriggerFuncStmt builds a CreateFunctionStmt for a function with a custom return type.
func makeNonTriggerFuncStmt(schema, name string, retType TypeName, language, body string) *nodes.CreateFunctionStmt {
	var nameItems []nodes.Node
	if schema != "" {
		nameItems = append(nameItems, &nodes.String{Str: schema})
	}
	nameItems = append(nameItems, &nodes.String{Str: name})

	var opts []nodes.Node
	opts = append(opts, &nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: language}})
	opts = append(opts, &nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: body}}}})

	return &nodes.CreateFunctionStmt{
		Funcname:   &nodes.List{Items: nameItems},
		ReturnType: makeTypeNameNode(retType),
		Options:    &nodes.List{Items: opts},
	}
}

func createTriggerFunc(t *testing.T, c *Catalog) {
	t.Helper()
	err := c.CreateFunctionStmt(makeTriggerFuncStmt("", "trig_fn", "plpgsql", "BEGIN RETURN NEW; END;"))
	if err != nil {
		t.Fatal(err)
	}
}

func createTestTable(t *testing.T, c *Catalog) {
	t.Helper()
	err := c.DefineRelation(makeCreateTableStmt("", "t",
		[]ColumnDef{{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}},
		nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateTriggerBeforeInsert(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, true, "", "trig_fn"))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("triggers: got %d, want 1", len(trigs))
	}
	if trigs[0].Timing != TriggerBefore {
		t.Errorf("timing: got %c, want %c", trigs[0].Timing, TriggerBefore)
	}
	if trigs[0].Events != TriggerEventInsert {
		t.Errorf("events: got %d, want %d", trigs[0].Events, TriggerEventInsert)
	}
	if !trigs[0].ForEachRow {
		t.Error("should be FOR EACH ROW")
	}
}

func TestCreateTriggerAfterUpdate(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerAfter, TriggerEventUpdate, false, "", "trig_fn"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateTriggerMultipleEvents(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert|TriggerEventUpdate|TriggerEventDelete, false, "", "trig_fn"))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	expected := TriggerEventInsert | TriggerEventUpdate | TriggerEventDelete
	if trigs[0].Events != expected {
		t.Errorf("events: got %d, want %d", trigs[0].Events, expected)
	}
}

func TestCreateTriggerDuplicate(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))
	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))
	assertCode(t, err, CodeDuplicateObject)
}

func TestCreateTriggerOrReplace(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))
	err := c.CreateTriggerStmt(makeCreateTrigStmtReplace("", "t", "my_trig", TriggerAfter, TriggerEventUpdate, false, "", "trig_fn"))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("triggers: got %d, want 1", len(trigs))
	}
	if trigs[0].Timing != TriggerAfter {
		t.Errorf("timing: got %c, want %c", trigs[0].Timing, TriggerAfter)
	}
}

func TestCreateTriggerNoFunction(t *testing.T) {
	c := New()
	createTestTable(t, c)

	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "nope"))
	assertCode(t, err, CodeUndefinedFunction)
}

func TestCreateTriggerWrongReturnType(t *testing.T) {
	c := New()
	createTestTable(t, c)

	// Create a function that returns int4 (not trigger).
	c.CreateFunctionStmt(makeNonTriggerFuncStmt("", "bad_fn", TypeName{Name: "int4", TypeMod: -1}, "sql", "SELECT 1"))

	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "bad_fn"))
	assertCode(t, err, CodeInvalidObjectDefinition)
}

func TestCreateTriggerInsteadOfOnTable(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerInsteadOf, TriggerEventInsert, false, "", "trig_fn"))
	assertCode(t, err, CodeWrongObjectType)
}

func TestCreateTriggerBeforeOnView(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	// ROW-level BEFORE triggers are rejected on views; STATEMENT-level is OK.
	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "v", "my_trig", TriggerBefore, TriggerEventInsert, true, "", "trig_fn"))
	assertCode(t, err, CodeWrongObjectType)
}

func TestCreateTriggerInsteadOfOnView(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	// INSTEAD OF triggers must be FOR EACH ROW (PG requirement).
	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "v", "my_trig", TriggerInsteadOf, TriggerEventInsert, true, "", "trig_fn"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestDropTrigger(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))

	err := c.RemoveObjects(makeDropTrigStmt("", "t", "my_trig", false, false))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if len(c.TriggersOf(rel.OID)) != 0 {
		t.Error("trigger should be removed")
	}
}

func TestDropTriggerIfExists(t *testing.T) {
	c := New()
	createTestTable(t, c)

	err := c.RemoveObjects(makeDropTrigStmt("", "t", "nope", true, false))
	if err != nil {
		t.Fatal(err)
	}
}

func TestDropTriggerNonexistent(t *testing.T) {
	c := New()
	createTestTable(t, c)

	err := c.RemoveObjects(makeDropTrigStmt("", "t", "nope", false, false))
	assertCode(t, err, CodeUndefinedObject)
}

func TestDropTableCascadeDropsTriggers(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))

	err := c.RemoveRelations(makeDropTableStmt("", "t", false, true))
	if err != nil {
		t.Fatal(err)
	}

	// Trigger should no longer be in the catalog.
	if len(c.triggers) != 0 {
		t.Errorf("triggers in catalog: got %d, want 0", len(c.triggers))
	}
}

func TestCreateTriggerUpdateOfColumns(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t",
		[]ColumnDef{
			{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
			{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
		},
		nil, false), 'r')
	createTriggerFunc(t, c)

	err := c.CreateTriggerStmt(makeCreateTrigStmtWithColumns("", "t", "my_trig", TriggerBefore, TriggerEventUpdate, false, "", "trig_fn", []string{"b"}))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs[0].Columns) != 1 {
		t.Fatalf("trigger columns: got %d, want 1", len(trigs[0].Columns))
	}
	if trigs[0].Columns[0] != 2 {
		t.Errorf("trigger column attnum: got %d, want 2", trigs[0].Columns[0])
	}
}

func TestTriggerOldTransitionTable(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "tr_t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Create trigger function.
	c.CreateFunctionStmt(makeCreateFuncStmt("", "tr_fn",
		nil, TypeName{Name: "trigger", TypeMod: -1}, "plpgsql", "BEGIN END;", false))

	stmt := makeCreateTrigStmt("", "tr_t", "my_trig", TriggerAfter, TriggerEventDelete, true, "", "tr_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "old_rows", IsNew: false, IsTable: true},
	}}
	if err := c.CreateTriggerStmt(stmt); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "tr_t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("expected 1 trigger, got %d", len(trigs))
	}
	if trigs[0].OldTransitionName != "old_rows" {
		t.Errorf("OldTransitionName: got %q, want %q", trigs[0].OldTransitionName, "old_rows")
	}
	if trigs[0].NewTransitionName != "" {
		t.Errorf("NewTransitionName should be empty, got %q", trigs[0].NewTransitionName)
	}
}

func TestTriggerNewTransitionTable(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "tr_t2", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	c.CreateFunctionStmt(makeCreateFuncStmt("", "tr_fn2",
		nil, TypeName{Name: "trigger", TypeMod: -1}, "plpgsql", "BEGIN END;", false))

	stmt := makeCreateTrigStmt("", "tr_t2", "my_trig2", TriggerAfter, TriggerEventInsert, true, "", "tr_fn2")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "new_rows", IsNew: true, IsTable: true},
	}}
	if err := c.CreateTriggerStmt(stmt); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "tr_t2")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("expected 1 trigger, got %d", len(trigs))
	}
	if trigs[0].NewTransitionName != "new_rows" {
		t.Errorf("NewTransitionName: got %q, want %q", trigs[0].NewTransitionName, "new_rows")
	}
}

func TestTriggerRowTruncateRejected(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventTruncate, true, "", "trig_fn"))
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestTriggerInsteadOfMustBeRow(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	// INSTEAD OF with forEachRow=false should fail.
	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "v", "my_trig", TriggerInsteadOf, TriggerEventInsert, false, "", "trig_fn"))
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestTriggerInsteadOfNoWhen(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	// Build INSTEAD OF with WHEN clause.
	stmt := makeCreateTrigStmt("", "v", "my_trig", TriggerInsteadOf, TriggerEventInsert, true, "", "trig_fn")
	stmt.WhenClause = &nodes.String{Str: "true"}
	err := c.CreateTriggerStmt(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestTriggerInsteadOfNoColumns(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	// Build INSTEAD OF with column list.
	stmt := makeCreateTrigStmtWithColumns("", "v", "my_trig", TriggerInsteadOf,
		TriggerEventUpdate, true, "", "trig_fn", []string{"x"})
	err := c.CreateTriggerStmt(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestTriggerTransitionTableAfterOnly(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{IsNew: true, IsTable: true, Name: "new_t"},
	}}
	err := c.CreateTriggerStmt(stmt)
	assertCode(t, err, CodeInvalidObjectDefinition)
}

func TestTriggerTransitionTableMultiEventError(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "my_trig", TriggerAfter, TriggerEventInsert|TriggerEventUpdate, false, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{IsNew: true, IsTable: true, Name: "new_t"},
	}}
	err := c.CreateTriggerStmt(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestTriggerTransitionTableOK(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "my_trig", TriggerAfter, TriggerEventInsert, false, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{IsNew: true, IsTable: true, Name: "new_t"},
	}}
	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	// Verify transition table name stored.
	trigs := c.TriggersOf(c.GetRelation("", "t").OID)
	if len(trigs) == 0 {
		t.Fatal("expected trigger")
	}
	if trigs[0].NewTransitionName != "new_t" {
		t.Errorf("new transition name: got %q, want %q", trigs[0].NewTransitionName, "new_t")
	}
}

func TestTriggerStatementBeforeOnViewOK(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	// STATEMENT-level BEFORE triggers are OK on views.
	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "v", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestTruncateTriggerOnView(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	// TRUNCATE trigger on a view should be rejected.
	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "v", "trig", TriggerAfter, TriggerEventTruncate, false, "", "trig_fn"))
	assertCode(t, err, CodeWrongObjectType)
}

func TestTruncateTriggerOnTableOK(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	// TRUNCATE trigger on table (STATEMENT level) should work.
	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "trig", TriggerAfter, TriggerEventTruncate, false, "", "trig_fn"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestTriggerOldTableOnInsertOnlyError(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "trig1", TriggerAfter, TriggerEventInsert, true, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "old_tbl", IsNew: false, IsTable: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	assertCode(t, err, CodeInvalidObjectDefinition)
	if !strings.Contains(err.Error(), "OLD TABLE") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestTriggerNewTableOnDeleteOnlyError(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "trig1", TriggerAfter, TriggerEventDelete, true, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "new_tbl", IsNew: true, IsTable: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	assertCode(t, err, CodeInvalidObjectDefinition)
	if !strings.Contains(err.Error(), "NEW TABLE") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestTriggerOldTableOnUpdateOK(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "trig1", TriggerAfter, TriggerEventUpdate, true, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "old_tbl", IsNew: false, IsTable: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTriggerNewTableOnInsertOK(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "trig2", TriggerAfter, TriggerEventInsert, true, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "new_tbl", IsNew: true, IsTable: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTriggerDuplicateTransitionNames(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "trig1", TriggerAfter, TriggerEventUpdate, true, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "tbl", IsNew: false, IsTable: true},
		&nodes.TriggerTransition{Name: "tbl", IsNew: true, IsTable: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	assertCode(t, err, CodeInvalidObjectDefinition)
	if !strings.Contains(err.Error(), "OLD TABLE name and NEW TABLE name cannot be the same") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestTriggerDifferentTransitionNamesOK(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "trig1", TriggerAfter, TriggerEventUpdate, true, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "old_tbl", IsNew: false, IsTable: true},
		&nodes.TriggerTransition{Name: "new_tbl", IsNew: true, IsTable: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTriggerPartitionedRowTransitionError(t *testing.T) {
	c := New()
	createTriggerFunc(t, c)
	// Create partitioned table.
	pt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "pt"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "range",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "x"},
			}},
		},
	}
	if err := c.DefineRelation(pt, 'r'); err != nil {
		t.Fatal(err)
	}

	stmt := makeCreateTrigStmt("", "pt", "trig1", TriggerAfter, TriggerEventInsert, true, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "new_tbl", IsNew: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
	if !strings.Contains(err.Error(), "partitioned table") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestConstraintTriggerCreation(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	// Create a second table as the constraint's referenced relation.
	if err := c.DefineRelation(makeCreateTableStmt("", "ref_t",
		[]ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}},
		nil, false), 'r'); err != nil {
		t.Fatal(err)
	}

	stmt := makeCreateTrigStmt("", "t", "constr_trig", TriggerAfter, TriggerEventInsert, true, "", "trig_fn")
	stmt.IsConstraint = true
	stmt.Constrrel = &nodes.RangeVar{Relname: "ref_t"}
	stmt.Deferrable = true
	stmt.Initdeferred = true

	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	// Verify trigger was created with constraint fields.
	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("triggers: got %d, want 1", len(trigs))
	}
	if !trigs[0].IsConstraint {
		t.Error("expected IsConstraint to be true")
	}
	if trigs[0].ConstraintRelOID == 0 {
		t.Error("expected ConstraintRelOID to be set")
	}
}

func TestConstraintTriggerNoConstrrel(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	// Constraint trigger without Constrrel — should succeed with ConstraintRelOID=0.
	stmt := makeCreateTrigStmt("", "t", "constr_trig2", TriggerAfter, TriggerEventInsert, true, "", "trig_fn")
	stmt.IsConstraint = true

	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("triggers: got %d, want 1", len(trigs))
	}
	if !trigs[0].IsConstraint {
		t.Error("expected IsConstraint to be true")
	}
	if trigs[0].ConstraintRelOID != 0 {
		t.Errorf("expected ConstraintRelOID=0, got %d", trigs[0].ConstraintRelOID)
	}
}

func TestOrReplaceConstraintTriggerError(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	// Create a constraint trigger first.
	stmt := makeCreateTrigStmt("", "t", "constr_trig", TriggerAfter, TriggerEventInsert, true, "", "trig_fn")
	stmt.IsConstraint = true
	if err := c.CreateTriggerStmt(stmt); err != nil {
		t.Fatal(err)
	}

	// Try to OR REPLACE it — should fail.
	replaceStmt := makeCreateTrigStmtReplace("", "t", "constr_trig", TriggerAfter, TriggerEventUpdate, true, "", "trig_fn")
	err := c.CreateTriggerStmt(replaceStmt)
	assertCode(t, err, CodeDuplicateObject)
	if !strings.Contains(err.Error(), `trigger "constr_trig" for relation "t" is a constraint trigger`) {
		t.Errorf("unexpected message: %s", err)
	}
	if !strings.Contains(err.Error(), "constraint trigger") {
		t.Errorf("expected 'constraint trigger' in message: %s", err)
	}
}

func TestOrReplaceNonConstraintTriggerOK(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	// Create a regular (non-constraint) trigger.
	stmt := makeCreateTrigStmt("", "t", "reg_trig", TriggerBefore, TriggerEventInsert, true, "", "trig_fn")
	if err := c.CreateTriggerStmt(stmt); err != nil {
		t.Fatal(err)
	}

	// OR REPLACE on non-constraint trigger — should succeed.
	replaceStmt := makeCreateTrigStmtReplace("", "t", "reg_trig", TriggerAfter, TriggerEventUpdate, true, "", "trig_fn")
	err := c.CreateTriggerStmt(replaceStmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTriggerWithArgs(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "arg_trig", TriggerBefore, TriggerEventInsert, true, "", "trig_fn")
	stmt.Args = &nodes.List{Items: []nodes.Node{
		&nodes.String{Str: "arg1"},
		&nodes.String{Str: "arg2"},
		&nodes.String{Str: "arg3"},
	}}

	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("triggers: got %d, want 1", len(trigs))
	}
	if len(trigs[0].Args) != 3 {
		t.Fatalf("trigger args: got %d, want 3", len(trigs[0].Args))
	}
	if trigs[0].Args[0] != "arg1" || trigs[0].Args[1] != "arg2" || trigs[0].Args[2] != "arg3" {
		t.Errorf("trigger args: got %v, want [arg1 arg2 arg3]", trigs[0].Args)
	}
}

func TestTriggerNoArgs(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	stmt := makeCreateTrigStmt("", "t", "noarg_trig", TriggerBefore, TriggerEventInsert, true, "", "trig_fn")
	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs[0].Args) != 0 {
		t.Errorf("trigger args: got %d, want 0", len(trigs[0].Args))
	}
}

func TestInheritanceChildRowTransitionTablesError(t *testing.T) {
	c := New()
	createTriggerFunc(t, c)

	// Create parent table.
	parent := makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// Create child table that inherits from parent (non-partition).
	child := makeCreateTableStmt("", "child", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	child.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent"},
	}}
	if err := c.DefineRelation(child, 'r'); err != nil {
		t.Fatal(err)
	}

	// Verify child has InhCount > 0 and is not a partition.
	childRel := c.GetRelation("", "child")
	if childRel.InhCount == 0 {
		t.Fatal("expected child InhCount > 0")
	}
	if childRel.PartitionOf != 0 {
		t.Fatal("expected child to not be a partition")
	}

	// Create AFTER ROW trigger with transition tables on child — should fail.
	stmt := makeCreateTrigStmt("", "child", "trig1", TriggerAfter, TriggerEventInsert, true, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "new_tbl", IsNew: true, IsTable: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
	if !strings.Contains(err.Error(), "inheritance children") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestNonInheritanceTableRowTransitionTablesOK(t *testing.T) {
	c := New()
	createTestTable(t, c)
	createTriggerFunc(t, c)

	// Regular table (no inheritance) with ROW trigger + transition tables — should succeed.
	stmt := makeCreateTrigStmt("", "t", "trig1", TriggerAfter, TriggerEventInsert, true, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "new_tbl", IsNew: true, IsTable: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestInheritanceChildStatementTransitionTablesOK(t *testing.T) {
	c := New()
	createTriggerFunc(t, c)

	// Create parent and child.
	parent := makeCreateTableStmt("", "parent2", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	child := makeCreateTableStmt("", "child2", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	child.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent2"},
	}}
	if err := c.DefineRelation(child, 'r'); err != nil {
		t.Fatal(err)
	}

	// Statement-level AFTER trigger with transition tables on child — should succeed.
	// (The inheritance child check only applies to FOR EACH ROW triggers.)
	stmt := makeCreateTrigStmt("", "child2", "trig1", TriggerAfter, TriggerEventInsert, false, "", "trig_fn")
	stmt.TransitionRels = &nodes.List{Items: []nodes.Node{
		&nodes.TriggerTransition{Name: "new_tbl", IsNew: true, IsTable: true},
	}}
	err := c.CreateTriggerStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTriggerFuncReturnTypeMessage(t *testing.T) {
	c := New()
	createTestTable(t, c)

	// Create a function that returns int4 (not trigger).
	c.CreateFunctionStmt(makeNonTriggerFuncStmt("", "bad_fn2", TypeName{Name: "int4", TypeMod: -1}, "sql", "SELECT 1"))

	err := c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "trig1", TriggerBefore, TriggerEventInsert, false, "", "bad_fn2"))
	assertCode(t, err, CodeInvalidObjectDefinition)
	if !strings.Contains(err.Error(), "must return type trigger") {
		t.Errorf("expected 'must return type trigger' in message: %s", err)
	}
}

// TestCreateTriggerFiringOnChecks checks the order and codes of
// CreateTriggerFiringOn's checks, as postgres:12.22-alpine and
// postgres:18.7-alpine answer them.
func TestCreateTriggerFiringOnChecks(t *testing.T) {
	const setup = `CREATE FUNCTION tf() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NULL; END$$;
		CREATE TABLE t (a int, b int, g int GENERATED ALWAYS AS (a * 2) STORED);
		CREATE TABLE pt (a int, b int) PARTITION BY RANGE (a);
		CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (0) TO (10);
		CREATE TABLE pe (a int, b int) PARTITION BY RANGE (a);
		CREATE FOREIGN DATA WRAPPER w;
		CREATE SERVER s FOREIGN DATA WRAPPER w;
		CREATE FOREIGN TABLE ft (a int) SERVER s;
		CREATE VIEW v AS SELECT a, b FROM t;
		CREATE TABLE ip (a int); CREATE TABLE ic () INHERITS (ip)`
	cases := []struct {
		name, sql  string
		pg12, pg18 string // "" is success
	}{
		{"foreign truncate row", `CREATE TRIGGER x AFTER TRUNCATE ON ft FOR EACH ROW EXECUTE FUNCTION tf()`, "42809", "0A000"},
		{"foreign truncate", `CREATE TRIGGER x AFTER TRUNCATE ON ft EXECUTE FUNCTION tf()`, "42809", ""},
		{"relation before constraint relation", `CREATE CONSTRAINT TRIGGER x AFTER INSERT ON nosuch FROM nosuch2 FOR EACH ROW EXECUTE FUNCTION tf()`, "42P01", "42P01"},
		{"relation kind before constraint relation", `CREATE CONSTRAINT TRIGGER x AFTER INSERT ON v FROM nosuch2 FOR EACH ROW EXECUTE FUNCTION tf()`, "42809", "42809"},
		{"partitioned before row", `CREATE TRIGGER x BEFORE UPDATE ON pt FOR EACH ROW EXECUTE FUNCTION tf()`, "42809", ""},
		{"partitioned before statement", `CREATE TRIGGER x BEFORE UPDATE ON pt FOR EACH STATEMENT EXECUTE FUNCTION tf()`, "", ""},
		{"partitioned whole row", `CREATE TRIGGER x AFTER UPDATE ON pt FOR EACH ROW WHEN (OLD IS DISTINCT FROM NEW) EXECUTE FUNCTION tf()`, "XX000", ""},
		{"partitioned constraint whole row", `CREATE CONSTRAINT TRIGGER x AFTER UPDATE ON pt FOR EACH ROW WHEN (NEW IS NOT NULL) EXECUTE FUNCTION tf()`, "XX000", ""},
		{"partitioned without partitions whole row", `CREATE TRIGGER x AFTER UPDATE ON pe FOR EACH ROW WHEN (NEW IS NOT NULL) EXECUTE FUNCTION tf()`, "", ""},
		{"instead of when", `CREATE TRIGGER x INSTEAD OF UPDATE ON v FOR EACH ROW WHEN (NEW.a > 0) EXECUTE FUNCTION tf()`, "0A000", "0A000"},
		{"instead of columns", `CREATE TRIGGER x INSTEAD OF UPDATE OF a ON v FOR EACH ROW EXECUTE FUNCTION tf()`, "0A000", "0A000"},
		{"view truncate", `CREATE TRIGGER x AFTER TRUNCATE ON v EXECUTE FUNCTION tf()`, "42809", "42809"},
		{"transition then row variable", `CREATE TRIGGER x AFTER INSERT ON t REFERENCING NEW TABLE AS n NEW ROW AS r FOR EACH STATEMENT EXECUTE FUNCTION tf()`, "0A000", "0A000"},
		{"transition item checked before the next", `CREATE TRIGGER x BEFORE INSERT ON t REFERENCING NEW TABLE AS n OLD ROW AS r FOR EACH STATEMENT EXECUTE FUNCTION tf()`, "42P17", "42P17"},
		{"transition on partition", `CREATE TRIGGER x AFTER INSERT ON pt1 REFERENCING NEW TABLE AS n FOR EACH ROW EXECUTE FUNCTION tf()`, "0A000", "0A000"},
		{"transition on inheritance child", `CREATE TRIGGER x AFTER INSERT ON ic REFERENCING NEW TABLE AS n FOR EACH ROW EXECUTE FUNCTION tf()`, "0A000", "0A000"},
		{"transition statement on inheritance child", `CREATE TRIGGER x AFTER INSERT ON ic REFERENCING NEW TABLE AS n FOR EACH STATEMENT EXECUTE FUNCTION tf()`, "", ""},
		{"transition row on inheritance parent", `CREATE TRIGGER x AFTER INSERT ON ip REFERENCING NEW TABLE AS n FOR EACH ROW EXECUTE FUNCTION tf()`, "", ""},
		{"transition truncate", `CREATE TRIGGER x AFTER TRUNCATE ON t REFERENCING NEW TABLE AS n EXECUTE FUNCTION tf()`, "0A000", "0A000"},
		{"transition events", `CREATE TRIGGER x AFTER INSERT OR UPDATE ON t REFERENCING NEW TABLE AS n EXECUTE FUNCTION tf()`, "0A000", "0A000"},
		{"transition columns", `CREATE TRIGGER x AFTER UPDATE OF a ON t REFERENCING NEW TABLE AS n EXECUTE FUNCTION tf()`, "0A000", "0A000"},
		{"new table twice", `CREATE TRIGGER x AFTER INSERT ON t REFERENCING NEW TABLE AS n NEW TABLE AS m EXECUTE FUNCTION tf()`, "42P17", "42P17"},
		{"old table twice", `CREATE TRIGGER x AFTER DELETE ON t REFERENCING OLD TABLE AS o OLD TABLE AS m EXECUTE FUNCTION tf()`, "42P17", "42P17"},
		{"column twice before a missing one", `CREATE TRIGGER x AFTER UPDATE OF a, a, nosuch ON t FOR EACH ROW EXECUTE FUNCTION tf()`, "42701", "42701"},
		{"existing name before column twice", `CREATE TRIGGER x AFTER UPDATE ON t FOR EACH ROW EXECUTE FUNCTION tf(); CREATE TRIGGER x AFTER UPDATE OF a, a ON t FOR EACH ROW EXECUTE FUNCTION tf()`, "42710", "42710"},
		{"before when new generated column", `CREATE TRIGGER x BEFORE UPDATE ON t FOR EACH ROW WHEN (NEW.g > 0) EXECUTE FUNCTION tf()`, "42P17", "42P17"},
		{"before when new whole row with generated column", `CREATE TRIGGER x BEFORE UPDATE ON t FOR EACH ROW WHEN (NEW IS NOT NULL) EXECUTE FUNCTION tf()`, "42P17", "42P17"},
		{"before when old whole row with generated column", `CREATE TRIGGER x BEFORE UPDATE ON t FOR EACH ROW WHEN (OLD IS NOT NULL) EXECUTE FUNCTION tf()`, "", ""},
		{"before when new plain column", `CREATE TRIGGER x BEFORE UPDATE ON t FOR EACH ROW WHEN (NEW.a > 0) EXECUTE FUNCTION tf()`, "", ""},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG18} {
			want := tc.pg18
			if v == PG12 {
				want = tc.pg12
			}
			t.Run(fmt.Sprintf("%s/%d", tc.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tc.sql)
				if want == "" {
					if err != nil {
						t.Fatalf("%s: %v", tc.sql, err)
					}
					return
				}
				assertCode(t, err, want)
			})
		}
	}
}

// TestCloneWholeRowTriggerWhen checks that PostgreSQL 12 refuses to clone a
// row trigger whose WHEN condition reads a whole row onto a new or attached
// partition (XX000), and 13 and later clone it, as postgres:12.22-alpine and
// postgres:18.7-alpine do.
func TestCloneWholeRowTriggerWhen(t *testing.T) {
	const setup = `CREATE FUNCTION tf() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NULL; END$$;
		CREATE TABLE p (a int, b text) PARTITION BY RANGE (a);
		CREATE TRIGGER x AFTER UPDATE ON p FOR EACH ROW WHEN (OLD IS DISTINCT FROM NEW) EXECUTE FUNCTION tf();
		CREATE TABLE q (a int, b text)`
	for _, sql := range []string{
		`CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10)`,
		`ALTER TABLE p ATTACH PARTITION q FOR VALUES FROM (0) TO (10)`,
	} {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", sql, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, sql)
				if v == PG12 {
					assertCode(t, err, CodeInternalError)
					return
				}
				if err != nil {
					t.Fatalf("%s: %v", sql, err)
				}
			})
		}
	}
}
