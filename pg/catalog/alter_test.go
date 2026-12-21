package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// --- ALTER TABLE AST helpers ---

func makeAlterTableStmt(schema, name string, cmds ...*nodes.AlterTableCmd) *nodes.AlterTableStmt {
	items := make([]nodes.Node, len(cmds))
	for i, cmd := range cmds {
		items[i] = cmd
	}
	return &nodes.AlterTableStmt{
		Relation: &nodes.RangeVar{Schemaname: schema, Relname: name},
		Cmds:     &nodes.List{Items: items},
	}
}

func makeATAddColumn(cd ColumnDef, ifNotExists bool) *nodes.AlterTableCmd {
	return &nodes.AlterTableCmd{
		Subtype:    int(nodes.AT_AddColumn),
		Def:        makeColumnDefNode(cd),
		Missing_ok: ifNotExists,
	}
}

func makeATDropColumn(name string, cascade, ifExists bool) *nodes.AlterTableCmd {
	behavior := int(nodes.DROP_RESTRICT)
	if cascade {
		behavior = int(nodes.DROP_CASCADE)
	}
	return &nodes.AlterTableCmd{
		Subtype:    int(nodes.AT_DropColumn),
		Name:       name,
		Behavior:   behavior,
		Missing_ok: ifExists,
	}
}

func makeATAddConstraint(cd ConstraintDef) *nodes.AlterTableCmd {
	return &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AddConstraint),
		Def:     makeConstraintNode(cd),
	}
}

func makeATDropConstraint(name string, cascade, ifExists bool) *nodes.AlterTableCmd {
	behavior := int(nodes.DROP_RESTRICT)
	if cascade {
		behavior = int(nodes.DROP_CASCADE)
	}
	return &nodes.AlterTableCmd{
		Subtype:    int(nodes.AT_DropConstraint),
		Name:       name,
		Behavior:   behavior,
		Missing_ok: ifExists,
	}
}

func makeATSetNotNull(col string) *nodes.AlterTableCmd {
	return &nodes.AlterTableCmd{Subtype: int(nodes.AT_SetNotNull), Name: col}
}

func makeATDropNotNull(col string) *nodes.AlterTableCmd {
	return &nodes.AlterTableCmd{Subtype: int(nodes.AT_DropNotNull), Name: col}
}

func makeATSetDefault(col, defaultExpr string) *nodes.AlterTableCmd {
	return &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_ColumnDefault),
		Name:    col,
		Def:     &nodes.Constraint{Contype: nodes.CONSTR_DEFAULT, CookedExpr: defaultExpr},
	}
}

func makeATDropDefault(col string) *nodes.AlterTableCmd {
	return &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_ColumnDefault),
		Name:    col,
		// Def is nil -> means drop default
	}
}

func makeATAlterColumnType(col string, tn TypeName) *nodes.AlterTableCmd {
	return &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AlterColumnType),
		Name:    col,
		Def:     &nodes.ColumnDef{TypeName: makeTypeNameNode(tn)},
	}
}

func makeRenameColumnStmt(schema, table, oldName, newName string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_COLUMN,
		Relation:   &nodes.RangeVar{Schemaname: schema, Relname: table},
		Subname:    oldName,
		Newname:    newName,
	}
}

func makeRenameTableStmt(schema, oldName, newName string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_TABLE,
		Relation:   &nodes.RangeVar{Schemaname: schema, Relname: oldName},
		Newname:    newName,
	}
}

// --- Tests ---

func TestAlterTableAddColumn(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATAddColumn(ColumnDef{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}}, false),
	))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if len(r.Columns) != 2 {
		t.Fatalf("columns: got %d, want 2", len(r.Columns))
	}
	if r.Columns[1].Name != "name" {
		t.Errorf("column name: got %q, want %q", r.Columns[1].Name, "name")
	}
	if r.Columns[1].TypeOID != TEXTOID {
		t.Errorf("column type: got %d, want %d", r.Columns[1].TypeOID, TEXTOID)
	}
	if r.Columns[1].AttNum != 2 {
		t.Errorf("attnum: got %d, want 2", r.Columns[1].AttNum)
	}
}

func TestAlterTableAddColumnDuplicate(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATAddColumn(ColumnDef{Name: "id", Type: TypeName{Name: "text", TypeMod: -1}}, false),
	))
	assertErrorCode(t, err, CodeDuplicateColumn)
}

func TestAlterTableAddColumnIfNotExistsOnExisting(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	// ADD COLUMN IF NOT EXISTS on a column that already exists must be a no-op, not an error.
	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATAddColumn(ColumnDef{Name: "id", Type: TypeName{Name: "text", TypeMod: -1}}, true),
	))
	if err != nil {
		t.Fatalf("ADD COLUMN IF NOT EXISTS on existing column should be a no-op, got: %v", err)
	}

	r := c.GetRelation("", "t")
	if len(r.Columns) != 1 {
		t.Fatalf("columns: got %d, want 1 (no-op must not add a duplicate)", len(r.Columns))
	}
	if r.Columns[0].TypeOID != INT4OID {
		t.Errorf("existing column type: got %d, want INT4OID (original column must be unchanged)", r.Columns[0].TypeOID)
	}
}

func TestAlterTableAddColumnIfNotExistsOnNew(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	// ADD COLUMN IF NOT EXISTS on a column that does not exist still adds it.
	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATAddColumn(ColumnDef{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}}, true),
	))
	if err != nil {
		t.Fatalf("ADD COLUMN IF NOT EXISTS on new column should add it, got: %v", err)
	}

	r := c.GetRelation("", "t")
	if len(r.Columns) != 2 {
		t.Fatalf("columns: got %d, want 2 (new column should be added)", len(r.Columns))
	}
	if r.Columns[1].Name != "name" || r.Columns[1].TypeOID != TEXTOID {
		t.Errorf("added column: got (%q, %d), want (name, TEXTOID)", r.Columns[1].Name, r.Columns[1].TypeOID)
	}
}

func TestAddColumnIfNotExistsExistingDoesNotCorruptLastColumn(t *testing.T) {
	c := New()
	if _, err := c.Exec("CREATE TABLE t (id int, counter int)", nil); err != nil {
		t.Fatalf("setup: %v", err)
	}

	// 'id' already exists, so ADD COLUMN IF NOT EXISTS is a no-op. The DEFAULT meant
	// for the not-added column must not leak onto the table's last column ('counter').
	results, err := c.Exec("ALTER TABLE t ADD COLUMN IF NOT EXISTS id int DEFAULT 99", nil)
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if len(results) != 1 || results[0].Error != nil {
		t.Fatalf("ADD COLUMN IF NOT EXISTS on existing column should be a no-op, got %+v", results)
	}

	r := c.GetRelation("", "t")
	if r == nil || len(r.Columns) != 2 {
		t.Fatalf("want 2 columns intact, got %+v", r)
	}
	if last := r.Columns[1]; last.Name != "counter" || last.HasDefault || last.Default != "" {
		t.Errorf("no-op must not mutate last column: name=%q HasDefault=%v Default=%q", last.Name, last.HasDefault, last.Default)
	}
}

func TestAlterTableDropColumn(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
		{Name: "c", Type: TypeName{Name: "int8", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropColumn("b", false, false),
	))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if len(r.Columns) != 2 {
		t.Fatalf("columns: got %d, want 2", len(r.Columns))
	}
	if r.Columns[0].Name != "a" || r.Columns[1].Name != "c" {
		t.Errorf("remaining columns: %q, %q", r.Columns[0].Name, r.Columns[1].Name)
	}
	// Attnums should be renumbered.
	if r.Columns[0].AttNum != 1 || r.Columns[1].AttNum != 2 {
		t.Errorf("attnums: %d, %d — want 1, 2", r.Columns[0].AttNum, r.Columns[1].AttNum)
	}
	// colByName should be updated.
	if _, ok := r.colByName["b"]; ok {
		t.Error("dropped column still in colByName")
	}
}

func TestAlterTableDropColumnIfExists(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropColumn("nosuch", false, true),
	))
	if err != nil {
		t.Fatalf("IF EXISTS should not error, got: %v", err)
	}
}

func TestAlterTableDropColumnNonexistent(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropColumn("nosuch", false, false),
	))
	assertErrorCode(t, err, CodeUndefinedColumn)
}

func TestAlterTableAddConstraint(t *testing.T) {
	c := NewWithVersion(PG17)
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATAddConstraint(ConstraintDef{Type: ConstraintPK, Columns: []string{"id"}}),
	))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	cons := c.ConstraintsOf(r.OID)
	if len(cons) != 1 {
		t.Fatalf("constraints: got %d, want 1", len(cons))
	}
	if cons[0].Type != ConstraintPK {
		t.Errorf("constraint type: got %c, want %c", cons[0].Type, ConstraintPK)
	}
}

func TestAlterTableDropConstraint(t *testing.T) {
	c := NewWithVersion(PG17)
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{{Type: ConstraintPK, Columns: []string{"id"}}}, false), 'r')

	r := c.GetRelation("", "t")
	if len(c.ConstraintsOf(r.OID)) != 1 {
		t.Fatal("expected 1 constraint before DROP")
	}

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropConstraint("t_pkey", false, false),
	))
	if err != nil {
		t.Fatal(err)
	}

	if len(c.ConstraintsOf(r.OID)) != 0 {
		t.Error("constraint still exists after DROP")
	}
	// Backing index should also be removed.
	if len(c.IndexesOf(r.OID)) != 0 {
		t.Error("backing index still exists after DROP CONSTRAINT")
	}
}

// A foreign key depends on the index of the key it references, so
// dropping that key needs CASCADE, which drops the foreign key too.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropConstraint
func TestAlterTableDropConstraintReferencedByForeignKey(t *testing.T) {
	for _, key := range []string{"PRIMARY KEY", "UNIQUE"} {
		c := NewWithVersion(PG17)
		if _, err := c.Exec("CREATE TABLE p (id int CONSTRAINT p_key "+key+"); CREATE TABLE f (p_id int CONSTRAINT f_fk REFERENCES p (id));", nil); err != nil {
			t.Fatal(err)
		}
		results, err := c.Exec("ALTER TABLE p DROP CONSTRAINT p_key;", nil)
		if err != nil {
			t.Fatal(err)
		}
		if results[0].Error == nil {
			t.Fatalf("%s: DROP CONSTRAINT without CASCADE succeeded while a foreign key references it", key)
		}
		results, err = c.Exec("ALTER TABLE p DROP CONSTRAINT p_key CASCADE;", nil)
		if err != nil {
			t.Fatal(err)
		}
		if results[0].Error != nil {
			t.Fatalf("%s: DROP CONSTRAINT CASCADE: %v", key, results[0].Error)
		}
		if cons := c.ConstraintsOf(c.GetRelation("", "f").OID); len(cons) != 0 {
			t.Errorf("%s: the foreign key survived DROP CONSTRAINT CASCADE: %v", key, cons[0].Name)
		}
		if cons := c.ConstraintsOf(c.GetRelation("", "p").OID); len(cons) != 0 {
			t.Errorf("%s: the key survived DROP CONSTRAINT CASCADE", key)
		}
	}
}

func TestAlterTableDropConstraintIfExists(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropConstraint("nosuch", false, true),
	))
	if err != nil {
		t.Fatalf("IF EXISTS should not error, got: %v", err)
	}
}

func TestAlterTableRenameColumn(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "old_name", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.ExecRenameStmt(makeRenameColumnStmt("", "t", "old_name", "new_name"))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if r.Columns[0].Name != "new_name" {
		t.Errorf("column name: got %q, want %q", r.Columns[0].Name, "new_name")
	}
	if _, ok := r.colByName["old_name"]; ok {
		t.Error("old name still in colByName")
	}
	if _, ok := r.colByName["new_name"]; !ok {
		t.Error("new name not in colByName")
	}
}

func TestAlterTableRenameColumnNonexistent(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.ExecRenameStmt(makeRenameColumnStmt("", "t", "nosuch", "x"))
	assertErrorCode(t, err, CodeUndefinedColumn)
}

func TestAlterTableRenameTable(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "old_t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.ExecRenameStmt(makeRenameTableStmt("", "old_t", "new_t"))
	if err != nil {
		t.Fatal(err)
	}

	if r := c.GetRelation("", "old_t"); r != nil {
		t.Error("old name still resolves")
	}
	r := c.GetRelation("", "new_t")
	if r == nil {
		t.Fatal("new name does not resolve")
	}

	// Row type name should be updated.
	oid, _, err := c.ResolveType(TypeName{Name: "new_t", TypeMod: -1})
	if err != nil {
		t.Fatalf("row type not resolvable: %v", err)
	}
	typ := c.TypeByOID(oid)
	if typ.TypeName != "new_t" {
		t.Errorf("row type name: got %q, want %q", typ.TypeName, "new_t")
	}

	// Old row type should not resolve.
	_, _, err = c.ResolveType(TypeName{Name: "old_t", TypeMod: -1})
	if err == nil {
		t.Error("old row type name should not resolve")
	}
}

func TestAlterTableRenameTableDuplicate(t *testing.T) {
	c := New()
	cols := []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}
	c.DefineRelation(makeCreateTableStmt("", "t1", cols, nil, false), 'r')
	c.DefineRelation(makeCreateTableStmt("", "t2", cols, nil, false), 'r')

	err := c.ExecRenameStmt(makeRenameTableStmt("", "t1", "t2"))
	assertErrorCode(t, err, CodeDuplicateTable)
}

func TestAlterTableSetNotNull(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATSetNotNull("id"),
	))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if !r.Columns[0].NotNull {
		t.Error("column should be NOT NULL")
	}
}

func TestAlterTableDropNotNull(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}, NotNull: true}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropNotNull("id"),
	))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if r.Columns[0].NotNull {
		t.Error("column should not be NOT NULL")
	}
}

func TestAlterTableDropNotNullOnPK(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, []ConstraintDef{{Type: ConstraintPK, Columns: []string{"id"}}}, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropNotNull("id"),
	))
	assertErrorCode(t, err, CodeInvalidTableDefinition)
}

func TestAlterTableSetDefault(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATSetDefault("id", "42"),
	))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if !r.Columns[0].HasDefault {
		t.Error("column should have default")
	}
	if r.Columns[0].Default != "42" {
		t.Errorf("default: got %q, want %q", r.Columns[0].Default, "42")
	}
}

func TestAlterTableDropDefault(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}, Default: "1"},
	}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropDefault("id"),
	))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if r.Columns[0].HasDefault {
		t.Error("column should not have default")
	}
}

func TestAlterTableAlterColumnType(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATAlterColumnType("id", TypeName{Name: "int8", TypeMod: -1}),
	))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if r.Columns[0].TypeOID != INT8OID {
		t.Errorf("column type: got %d, want %d", r.Columns[0].TypeOID, INT8OID)
	}
}

func TestAlterTableAlterColumnTypeIncompatible(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "ts", Type: TypeName{Name: "timestamp", TypeMod: -1}}}, nil, false), 'r')

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATAlterColumnType("ts", TypeName{Name: "int4", TypeMod: -1}),
	))
	assertErrorCode(t, err, CodeDatatypeMismatch)
}

func TestAlterTableOnView(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
		}, nil))

	err := c.AlterTableStmt(makeAlterTableStmt("", "v",
		makeATSetNotNull("id"),
	))
	assertErrorCode(t, err, CodeWrongObjectType)
}

// --- ALTER TABLE pass ordering tests ---

func TestAlterTablePassOrdering(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')

	// Issue DROP COLUMN b and ADD COLUMN c in statement order.
	// Pass ordering should execute DROP first (pass 0), then ADD (pass 2).
	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATAddColumn(ColumnDef{Name: "c", Type: TypeName{Name: "int8", TypeMod: -1}}, false),
		makeATDropColumn("b", false, false),
	))
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if len(r.Columns) != 2 {
		t.Fatalf("columns: got %d, want 2", len(r.Columns))
	}
	if r.Columns[0].Name != "a" || r.Columns[1].Name != "c" {
		t.Errorf("columns: got %q, %q — want a, c", r.Columns[0].Name, r.Columns[1].Name)
	}
}

// --- Rename tests for expanded ExecRenameStmt ---

func makeRenameViewStmt(schema, oldName, newName string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_VIEW,
		Relation:   &nodes.RangeVar{Schemaname: schema, Relname: oldName},
		Newname:    newName,
	}
}

func makeRenameIndexStmt(schema, oldName, newName string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_INDEX,
		Relation:   &nodes.RangeVar{Schemaname: schema, Relname: oldName},
		Newname:    newName,
	}
}

func makeRenameSequenceStmt(schema, oldName, newName string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_SEQUENCE,
		Relation:   &nodes.RangeVar{Schemaname: schema, Relname: oldName},
		Newname:    newName,
	}
}

func makeRenameSchemaStmt(oldName, newName string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_SCHEMA,
		Object:     &nodes.String{Str: oldName},
		Newname:    newName,
	}
}

func makeRenameTypeStmt(schema, oldName, newName string) *nodes.RenameStmt {
	var items []nodes.Node
	if schema != "" {
		items = append(items, &nodes.String{Str: schema})
	}
	items = append(items, &nodes.String{Str: oldName})
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_TYPE,
		Object:     &nodes.List{Items: items},
		Newname:    newName,
	}
}

func makeRenameTriggerStmt(schema, table, oldName, newName string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_TRIGGER,
		Relation:   &nodes.RangeVar{Schemaname: schema, Relname: table},
		Subname:    oldName,
		Newname:    newName,
	}
}

func makeRenameConstraintStmt(schema, table, oldName, newName string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_TABCONSTRAINT,
		Relation:   &nodes.RangeVar{Schemaname: schema, Relname: table},
		Subname:    oldName,
		Newname:    newName,
	}
}

func TestRenameView(t *testing.T) {
	c := newTestCatalogWithTable()
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
		}, nil))

	err := c.ExecRenameStmt(makeRenameViewStmt("", "v", "v2"))
	if err != nil {
		t.Fatal(err)
	}
	if c.GetRelation("", "v") != nil {
		t.Error("old name still resolves")
	}
	r := c.GetRelation("", "v2")
	if r == nil {
		t.Fatal("new name does not resolve")
	}
	if r.RelKind != 'v' {
		t.Errorf("relkind: got %c, want v", r.RelKind)
	}
}

func TestRenameIndex(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	c.DefineIndex(makeIndexStmt("", "t", "myidx", []string{"a"}, false, false))

	err := c.ExecRenameStmt(makeRenameIndexStmt("", "myidx", "new_idx"))
	if err != nil {
		t.Fatal(err)
	}

	schema := c.GetSchema("public")
	if schema.Indexes["myidx"] != nil {
		t.Error("old index name still in schema")
	}
	if schema.Indexes["new_idx"] == nil {
		t.Error("new index name not in schema")
	}
}

func TestRenameSequence(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "myseq", false))

	err := c.ExecRenameStmt(makeRenameSequenceStmt("", "myseq", "new_seq"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.findSequence("", "myseq")
	if err == nil {
		t.Error("old sequence name still resolves")
	}
	_, err = c.findSequence("", "new_seq")
	if err != nil {
		t.Fatalf("new sequence name not found: %v", err)
	}
}

func TestRenameSchema(t *testing.T) {
	c := New()
	c.CreateSchemaCommand(makeCreateSchemaStmt("old_s", false))

	err := c.ExecRenameStmt(makeRenameSchemaStmt("old_s", "new_s"))
	if err != nil {
		t.Fatal(err)
	}

	if c.GetSchema("old_s") != nil {
		t.Error("old schema name still resolves")
	}
	if c.GetSchema("new_s") == nil {
		t.Error("new schema name not found")
	}
}

func TestRenameSchemaDuplicate(t *testing.T) {
	c := New()
	c.CreateSchemaCommand(makeCreateSchemaStmt("s1", false))
	c.CreateSchemaCommand(makeCreateSchemaStmt("s2", false))

	err := c.ExecRenameStmt(makeRenameSchemaStmt("s1", "s2"))
	assertErrorCode(t, err, CodeDuplicateSchema)
}

func TestRenameSchemaBuiltinFails(t *testing.T) {
	c := New()
	err := c.ExecRenameStmt(makeRenameSchemaStmt("pg_catalog", "new_pg"))
	if err == nil {
		t.Fatal("expected error renaming pg_catalog")
	}
}

func TestRenameType(t *testing.T) {
	c := New()
	c.DefineEnum(makeCreateEnumStmt("", "mood", []string{"happy", "sad"}))

	err := c.ExecRenameStmt(makeRenameTypeStmt("", "mood", "feeling"))
	if err != nil {
		t.Fatal(err)
	}

	// Old name should not resolve.
	_, _, err = c.ResolveType(TypeName{Name: "mood", TypeMod: -1})
	if err == nil {
		t.Error("old type name still resolves")
	}
	// New name should resolve.
	oid, _, err := c.ResolveType(TypeName{Name: "feeling", TypeMod: -1})
	if err != nil {
		t.Fatalf("new type name not found: %v", err)
	}
	bt := c.TypeByOID(oid)
	if bt.TypeName != "feeling" {
		t.Errorf("type name: got %q, want %q", bt.TypeName, "feeling")
	}
	// Array type should also be updated.
	_, _, err = c.ResolveType(TypeName{Name: "_feeling", TypeMod: -1})
	if err != nil {
		t.Fatalf("array type not found: %v", err)
	}
}

func TestRenameTrigger(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')
	c.CreateFunctionStmt(makeCreateFuncStmt("", "trig_fn",
		nil, TypeName{Name: "trigger", TypeMod: -1},
		"plpgsql", "BEGIN RETURN NEW; END;", false))
	c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))

	err := c.ExecRenameStmt(makeRenameTriggerStmt("", "t", "my_trig", "new_trig"))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("triggers: got %d, want 1", len(trigs))
	}
	if trigs[0].Name != "new_trig" {
		t.Errorf("trigger name: got %q, want %q", trigs[0].Name, "new_trig")
	}
}

func TestRenameTriggerNonexistent(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	err := c.ExecRenameStmt(makeRenameTriggerStmt("", "t", "nosuch", "x"))
	assertErrorCode(t, err, CodeUndefinedObject)
}

func TestRenameConstraint(t *testing.T) {
	c := NewWithVersion(PG17)
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{{Type: ConstraintPK, Columns: []string{"id"}}}, false), 'r')

	err := c.ExecRenameStmt(makeRenameConstraintStmt("", "t", "t_pkey", "t_pk_new"))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("constraints: got %d, want 1", len(cons))
	}
	if cons[0].Name != "t_pk_new" {
		t.Errorf("constraint name: got %q, want %q", cons[0].Name, "t_pk_new")
	}
}

func TestRenameConstraintDuplicate(t *testing.T) {
	c := NewWithVersion(PG17)
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
		{Type: ConstraintUnique, Columns: []string{"name"}},
	}, false), 'r')

	rel := c.GetRelation("", "t")
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) < 2 {
		t.Fatalf("expected >= 2 constraints, got %d", len(cons))
	}

	// Try to rename PK to the unique constraint's name.
	err := c.ExecRenameStmt(makeRenameConstraintStmt("", "t", cons[0].Name, cons[1].Name))
	// The PK is renamed through its index, and the unique constraint's index
	// already holds the name: PostgreSQL reports the relation (42P07).
	// pg: src/backend/commands/tablecmds.c — rename_constraint_internal
	assertErrorCode(t, err, CodeDuplicateTable)
}

// --- Phase 1 new DDL statement tests ---

// --- AlterFunction AST helpers ---

func makeAlterFunctionStmt(schema, name string, argTypes []TypeName, actions ...*nodes.DefElem) *nodes.AlterFunctionStmt {
	var argItems []nodes.Node
	for _, at := range argTypes {
		argItems = append(argItems, makeTypeNameNode(at))
	}
	var objargs *nodes.List
	if len(argItems) > 0 {
		objargs = &nodes.List{Items: argItems}
	}
	items := make([]nodes.Node, len(actions))
	for i, a := range actions {
		items[i] = a
	}
	return &nodes.AlterFunctionStmt{
		Func: &nodes.ObjectWithArgs{
			Objname: makeQualNameList(schema, name),
			Objargs: objargs,
		},
		Actions: &nodes.List{Items: items},
	}
}

// --- AlterFunction tests ---

func TestAlterFunctionVolatility(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))

	err := c.AlterFunction(makeAlterFunctionStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		&nodes.DefElem{Defname: "volatility", Arg: &nodes.String{Str: "immutable"}},
	))
	if err != nil {
		t.Fatal(err)
	}

	procs := c.procByName["myfunc"]
	if len(procs) == 0 {
		t.Fatal("function not found in procByName")
	}
	bp := procs[0]
	if bp.Volatile != 'i' {
		t.Errorf("volatile: got %c, want 'i'", bp.Volatile)
	}

	// Also check UserProc.
	up := c.userProcs[bp.OID]
	if up == nil {
		t.Fatal("user proc not found")
	}
	if up.Volatile != 'i' {
		t.Errorf("user proc volatile: got %c, want 'i'", up.Volatile)
	}
}

func TestAlterFunctionStrict(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))

	err := c.AlterFunction(makeAlterFunctionStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		&nodes.DefElem{Defname: "strict", Arg: nil}, // nil Arg means true
	))
	if err != nil {
		t.Fatal(err)
	}

	procs := c.procByName["myfunc"]
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	if !procs[0].IsStrict {
		t.Error("expected IsStrict=true")
	}
	up := c.userProcs[procs[0].OID]
	if up == nil {
		t.Fatal("user proc not found")
	}
	if !up.IsStrict {
		t.Error("user proc: expected IsStrict=true")
	}
}

func TestAlterFunctionSecurityDefiner(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))

	err := c.AlterFunction(makeAlterFunctionStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		&nodes.DefElem{Defname: "security", Arg: &nodes.String{Str: "definer"}},
	))
	if err != nil {
		t.Fatal(err)
	}

	procs := c.procByName["myfunc"]
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	if !procs[0].SecDef {
		t.Error("expected SecDef=true")
	}
	up := c.userProcs[procs[0].OID]
	if up == nil {
		t.Fatal("user proc not found")
	}
	if !up.SecDef {
		t.Error("user proc: expected SecDef=true")
	}
}

func TestAlterFunctionParallelSafe(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))

	err := c.AlterFunction(makeAlterFunctionStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		&nodes.DefElem{Defname: "parallel", Arg: &nodes.String{Str: "safe"}},
	))
	if err != nil {
		t.Fatal(err)
	}

	procs := c.procByName["myfunc"]
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	if procs[0].Parallel != 's' {
		t.Errorf("parallel: got %c, want 's'", procs[0].Parallel)
	}
	up := c.userProcs[procs[0].OID]
	if up == nil {
		t.Fatal("user proc not found")
	}
	if up.Parallel != 's' {
		t.Errorf("user proc parallel: got %c, want 's'", up.Parallel)
	}
}

func TestAlterFunctionMultipleActions(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))

	err := c.AlterFunction(makeAlterFunctionStmt("", "myfunc",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		&nodes.DefElem{Defname: "volatility", Arg: &nodes.String{Str: "stable"}},
		&nodes.DefElem{Defname: "strict", Arg: nil},
		&nodes.DefElem{Defname: "parallel", Arg: &nodes.String{Str: "restricted"}},
	))
	if err != nil {
		t.Fatal(err)
	}

	procs := c.procByName["myfunc"]
	if len(procs) == 0 {
		t.Fatal("function not found")
	}
	bp := procs[0]
	if bp.Volatile != 's' {
		t.Errorf("volatile: got %c, want 's'", bp.Volatile)
	}
	if !bp.IsStrict {
		t.Error("expected IsStrict=true")
	}
	if bp.Parallel != 'r' {
		t.Errorf("parallel: got %c, want 'r'", bp.Parallel)
	}
}

func TestAlterFunctionNonexistent(t *testing.T) {
	c := New()
	err := c.AlterFunction(makeAlterFunctionStmt("", "nosuch",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		&nodes.DefElem{Defname: "volatility", Arg: &nodes.String{Str: "immutable"}},
	))
	assertErrorCode(t, err, CodeUndefinedFunction)
}

// --- ExecAlterObjectSchemaStmt (SET SCHEMA) helpers ---

func makeAlterObjectSchemaStmt(objType nodes.ObjectType, schema, name, newSchema string) *nodes.AlterObjectSchemaStmt {
	stmt := &nodes.AlterObjectSchemaStmt{
		ObjectType: objType,
		Newschema:  newSchema,
	}
	if objType == nodes.OBJECT_TABLE || objType == nodes.OBJECT_VIEW || objType == nodes.OBJECT_MATVIEW || objType == nodes.OBJECT_SEQUENCE {
		stmt.Relation = &nodes.RangeVar{Schemaname: schema, Relname: name}
	} else {
		var items []nodes.Node
		if schema != "" {
			items = append(items, &nodes.String{Str: schema})
		}
		items = append(items, &nodes.String{Str: name})
		stmt.Object = &nodes.List{Items: items}
	}
	return stmt
}

// --- ExecAlterObjectSchemaStmt (SET SCHEMA) tests ---

func TestSetSchemaTable(t *testing.T) {
	c := New()
	c.CreateSchemaCommand(makeCreateSchemaStmt("s2", false))
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.ExecAlterObjectSchemaStmt(makeAlterObjectSchemaStmt(
		nodes.OBJECT_TABLE, "", "t", "s2"))
	if err != nil {
		t.Fatal(err)
	}

	// Old schema should not have the table.
	if r := c.GetRelation("public", "t"); r != nil {
		t.Error("table still in old schema")
	}
	// New schema should have the table.
	r := c.GetRelation("s2", "t")
	if r == nil {
		t.Fatal("table not found in new schema")
	}
	if r.Schema.Name != "s2" {
		t.Errorf("schema: got %q, want %q", r.Schema.Name, "s2")
	}

	// Row type should resolve in new namespace.
	oid, _, err := c.ResolveType(TypeName{Schema: "s2", Name: "t", TypeMod: -1})
	if err != nil {
		t.Fatalf("row type not resolvable in new schema: %v", err)
	}
	typ := c.TypeByOID(oid)
	if typ == nil {
		t.Fatal("row type not found by OID")
	}
}

func TestSetSchemaTableDuplicate(t *testing.T) {
	c := New()
	c.CreateSchemaCommand(makeCreateSchemaStmt("s2", false))
	// Create tables with the same name in different schemas.
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	c.DefineRelation(makeCreateTableStmt("s2", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.ExecAlterObjectSchemaStmt(makeAlterObjectSchemaStmt(
		nodes.OBJECT_TABLE, "", "t", "s2"))
	assertErrorCode(t, err, CodeDuplicateTable)
}

func TestSetSchemaEnum(t *testing.T) {
	c := New()
	c.CreateSchemaCommand(makeCreateSchemaStmt("s2", false))
	c.DefineEnum(makeCreateEnumStmt("", "mood", []string{"happy", "sad"}))

	err := c.ExecAlterObjectSchemaStmt(makeAlterObjectSchemaStmt(
		nodes.OBJECT_TYPE, "", "mood", "s2"))
	if err != nil {
		t.Fatal(err)
	}

	// Should resolve in new schema.
	oid, _, err := c.ResolveType(TypeName{Schema: "s2", Name: "mood", TypeMod: -1})
	if err != nil {
		t.Fatalf("type not found in new schema: %v", err)
	}
	bt := c.TypeByOID(oid)
	if bt == nil || bt.TypeName != "mood" {
		t.Error("type metadata mismatch after SET SCHEMA")
	}

	// Array type should also be moved.
	_, _, err = c.ResolveType(TypeName{Schema: "s2", Name: "_mood", TypeMod: -1})
	if err != nil {
		t.Fatalf("array type not found in new schema: %v", err)
	}
}

func TestSetSchemaTargetNotFound(t *testing.T) {
	c := New()
	// The object is resolved before the target schema, so it must exist for
	// the missing schema to be the error.
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	err := c.ExecAlterObjectSchemaStmt(makeAlterObjectSchemaStmt(
		nodes.OBJECT_TABLE, "", "t", "nosuch"))
	assertErrorCode(t, err, CodeUndefinedSchema)

	// A relation that does not exist is 42P01 before the target schema is read.
	err = c.ExecAlterObjectSchemaStmt(makeAlterObjectSchemaStmt(
		nodes.OBJECT_TABLE, "", "nosuch", "nosuch2"))
	assertErrorCode(t, err, CodeUndefinedTable)
}

// --- ExecuteTruncate helpers ---

func makeTruncateStmt(tables ...*nodes.RangeVar) *nodes.TruncateStmt {
	items := make([]nodes.Node, len(tables))
	for i, rv := range tables {
		items[i] = rv
	}
	return &nodes.TruncateStmt{
		Relations: &nodes.List{Items: items},
	}
}

// --- ExecuteTruncate tests ---

func TestTruncateTable(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.ExecuteTruncate(makeTruncateStmt(
		&nodes.RangeVar{Relname: "t"},
	))
	if err != nil {
		t.Fatal(err)
	}
}

func TestTruncateView(t *testing.T) {
	c := newTestCatalogWithTable()
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
		}, nil))

	err := c.ExecuteTruncate(makeTruncateStmt(
		&nodes.RangeVar{Relname: "v"},
	))
	assertErrorCode(t, err, CodeWrongObjectType)
}

func TestTruncateNonexistent(t *testing.T) {
	c := New()
	err := c.ExecuteTruncate(makeTruncateStmt(
		&nodes.RangeVar{Relname: "nosuch"},
	))
	assertErrorCode(t, err, CodeUndefinedTable)
}

func TestTruncateMultipleTables(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t1", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	c.DefineRelation(makeCreateTableStmt("", "t2", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.ExecuteTruncate(makeTruncateStmt(
		&nodes.RangeVar{Relname: "t1"},
		&nodes.RangeVar{Relname: "t2"},
	))
	if err != nil {
		t.Fatal(err)
	}
}

// --- Rename function tests ---

func makeRenameFunctionStmt(schema, oldName, newName string) *nodes.RenameStmt {
	var items []nodes.Node
	if schema != "" {
		items = append(items, &nodes.String{Str: schema})
	}
	items = append(items, &nodes.String{Str: oldName})
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_FUNCTION,
		Object:     &nodes.List{Items: items},
		Newname:    newName,
	}
}

func TestRenameFunction(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "oldfn",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))

	err := c.ExecRenameStmt(makeRenameFunctionStmt("", "oldfn", "newfn"))
	if err != nil {
		t.Fatal(err)
	}

	// Old name should not resolve.
	oldProcs := c.LookupProcByName("oldfn")
	for _, p := range oldProcs {
		if c.userProcs[p.OID] != nil {
			t.Error("old function name still has user procs")
		}
	}

	// New name should resolve.
	newProcs := c.LookupProcByName("newfn")
	found := false
	for _, p := range newProcs {
		if c.userProcs[p.OID] != nil {
			found = true
		}
	}
	if !found {
		t.Error("renamed function not found under new name")
	}
}

func TestRenameFunctionNonexistent(t *testing.T) {
	c := New()
	err := c.ExecRenameStmt(makeRenameFunctionStmt("", "nosuch", "newfn"))
	assertErrorCode(t, err, CodeUndefinedFunction)
}

// --- Rename policy tests ---

func makeRenamePolicyStmt(schema, table, oldName, newName string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_POLICY,
		Relation:   &nodes.RangeVar{Schemaname: schema, Relname: table},
		Subname:    oldName,
		Newname:    newName,
	}
}

func TestRenamePolicy(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	c.CreatePolicy(&nodes.CreatePolicyStmt{
		PolicyName: "mypol",
		Table:      &nodes.RangeVar{Relname: "t"},
		CmdName:    "all",
	})

	err := c.ExecRenameStmt(makeRenamePolicyStmt("", "t", "mypol", "newpol"))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	policies := c.policiesByRel[rel.OID]
	if len(policies) != 1 {
		t.Fatalf("policies: got %d, want 1", len(policies))
	}
	if policies[0].Name != "newpol" {
		t.Errorf("policy name: got %q, want %q", policies[0].Name, "newpol")
	}
}

func TestRenamePolicyNonexistent(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.ExecRenameStmt(makeRenamePolicyStmt("", "t", "nosuch", "newpol"))
	assertErrorCode(t, err, CodeUndefinedObject)
}

func TestRenamePolicyDuplicate(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	c.CreatePolicy(&nodes.CreatePolicyStmt{
		PolicyName: "pol1",
		Table:      &nodes.RangeVar{Relname: "t"},
		CmdName:    "all",
	})
	c.CreatePolicy(&nodes.CreatePolicyStmt{
		PolicyName: "pol2",
		Table:      &nodes.RangeVar{Relname: "t"},
		CmdName:    "select",
	})

	err := c.ExecRenameStmt(makeRenamePolicyStmt("", "t", "pol1", "pol2"))
	assertErrorCode(t, err, CodeDuplicateObject)
}

// --- Rename attribute (composite type) tests ---

func makeRenameAttributeStmt(schema, typeName, oldAttr, newAttr string) *nodes.RenameStmt {
	return &nodes.RenameStmt{
		RenameType: nodes.OBJECT_ATTRIBUTE,
		Relation:   &nodes.RangeVar{Schemaname: schema, Relname: typeName},
		Subname:    oldAttr,
		Newname:    newAttr,
	}
}

func TestRenameAttribute(t *testing.T) {
	c := New()
	c.DefineCompositeType(&nodes.CompositeTypeStmt{
		Typevar: &nodes.RangeVar{Relname: "mytype"},
		Coldeflist: &nodes.List{Items: []nodes.Node{
			&nodes.ColumnDef{
				Colname:  "x",
				TypeName: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
			},
			&nodes.ColumnDef{
				Colname:  "y",
				TypeName: makeTypeNameNode(TypeName{Name: "text", TypeMod: -1}),
			},
		}},
	})

	err := c.ExecRenameStmt(makeRenameAttributeStmt("", "mytype", "x", "z"))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "mytype")
	if rel == nil {
		t.Fatal("composite type relation not found")
	}
	if _, ok := rel.colByName["z"]; !ok {
		t.Error("renamed attribute 'z' not found")
	}
	if _, ok := rel.colByName["x"]; ok {
		t.Error("old attribute 'x' still exists")
	}
	if rel.Columns[0].Name != "z" {
		t.Errorf("column name: got %q, want %q", rel.Columns[0].Name, "z")
	}
}

func TestRenameAttributeOnNonComposite(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// PostgreSQL allows ALTER TYPE ... RENAME ATTRIBUTE on table/view row types.
	if err := c.ExecRenameStmt(makeRenameAttributeStmt("", "t", "id", "new_id")); err != nil {
		t.Fatalf("unexpected error renaming table attribute: %v", err)
	}
	if _, ok := c.GetRelation("", "t").colByName["new_id"]; !ok {
		t.Error("expected column to be renamed to new_id")
	}
}

func TestRenameAttributeNonexistent(t *testing.T) {
	c := New()
	c.DefineCompositeType(&nodes.CompositeTypeStmt{
		Typevar: &nodes.RangeVar{Relname: "mytype"},
		Coldeflist: &nodes.List{Items: []nodes.Node{
			&nodes.ColumnDef{
				Colname:  "x",
				TypeName: makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
			},
		}},
	})

	err := c.ExecRenameStmt(makeRenameAttributeStmt("", "mytype", "nosuch", "z"))
	assertErrorCode(t, err, CodeUndefinedColumn)
}

// Renaming an index renames the constraint it backs, and renaming such a
// constraint renames its index. Verified against PostgreSQL 17 by
// TestDependencyPG17Oracle.
//
// pg: src/backend/commands/tablecmds.c — RenameRelationInternal,
// rename_constraint_internal
func TestRenameIndexAndItsConstraint(t *testing.T) {
	c := New()
	execSQL(t, c, `CREATE TABLE t (id int PRIMARY KEY, code text CONSTRAINT t_code_key UNIQUE)`)
	execSQL(t, c, `ALTER INDEX t_code_key RENAME TO t_code_uk`)
	execSQL(t, c, `ALTER TABLE t DROP CONSTRAINT t_code_uk`)

	execSQL(t, c, `ALTER TABLE t RENAME CONSTRAINT t_pkey TO t_pk`)
	assertErrorCode(t, execSQLErr(c, `DROP INDEX t_pkey`), CodeUndefinedObject)
	execSQL(t, c, `ALTER INDEX t_pk RENAME TO t_pk2`)
	execSQL(t, c, `ALTER TABLE t DROP CONSTRAINT t_pk2`)
}

func TestATAddColumnOverLimit(t *testing.T) {
	c := New()

	// Create table with exactly MaxHeapAttributeNumber columns.
	cols := make([]ColumnDef, MaxHeapAttributeNumber)
	for i := range cols {
		cols[i] = ColumnDef{Name: colName(i), Type: TypeName{Name: "int4", TypeMod: -1}}
	}
	stmt := makeCreateTableStmt("", "big_t", cols, nil, false)
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// Try to add one more column — should fail.
	err := c.AlterTableStmt(makeAlterTableStmt("", "big_t",
		makeATAddColumn(ColumnDef{Name: "extra", Type: TypeName{Name: "int4", TypeMod: -1}}, false)))
	assertErrorCode(t, err, CodeTooManyColumns)
}

func TestAlterTableOnForeignTable(t *testing.T) {
	c := New()
	// Create foreign table.
	c.DefineRelation(makeCreateTableStmt("", "ft", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'f')

	// ALTER TABLE with OBJECT_TABLE objtype should work on foreign tables.
	stmt := makeAlterTableStmt("", "ft",
		makeATSetNotNull("id"),
	)
	stmt.ObjType = int(nodes.OBJECT_TABLE)
	err := c.AlterTableStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAlterViewOnViewOK(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	// ALTER VIEW on a view should work for view-supported actions (e.g. SET DEFAULT).
	stmt := makeAlterTableStmt("", "v",
		makeATSetDefault("id", "0"),
	)
	stmt.ObjType = int(nodes.OBJECT_VIEW)
	err := c.AlterTableStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAlterTableObjTypeMismatch(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// ALTER VIEW on a regular table should fail.
	stmt := makeAlterTableStmt("", "t",
		makeATSetNotNull("id"),
	)
	stmt.ObjType = int(nodes.OBJECT_VIEW)
	err := c.AlterTableStmt(stmt)
	assertErrorCode(t, err, CodeWrongObjectType)
}

func TestRenameForeignTable(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "ft", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'f')

	err := c.ExecRenameStmt(&nodes.RenameStmt{
		RenameType: nodes.OBJECT_FOREIGN_TABLE,
		Relation:   &nodes.RangeVar{Relname: "ft"},
		Newname:    "ft2",
	})
	if err != nil {
		t.Fatal(err)
	}

	if r := c.GetRelation("", "ft2"); r == nil {
		t.Error("expected foreign table ft2 to exist")
	}
}

func TestAlterForeignTableSchema(t *testing.T) {
	c := New()
	c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "s2"})
	c.DefineRelation(makeCreateTableStmt("", "ft", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'f')

	err := c.ExecAlterObjectSchemaStmt(&nodes.AlterObjectSchemaStmt{
		ObjectType: nodes.OBJECT_FOREIGN_TABLE,
		Relation:   &nodes.RangeVar{Relname: "ft"},
		Newschema:  "s2",
	})
	if err != nil {
		t.Fatal(err)
	}

	if r := c.GetRelation("s2", "ft"); r == nil {
		t.Error("expected foreign table in s2")
	}
}

func TestAlterTypeSameColumnTwiceError(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// ALTER TABLE t ALTER COLUMN a TYPE int8, ALTER COLUMN a TYPE text — same column twice.
	stmt := makeAlterTableStmt("", "t",
		makeATAlterColumnType("a", TypeName{Name: "int8", TypeMod: -1}),
		makeATAlterColumnType("a", TypeName{Name: "text", TypeMod: -1}),
	)
	err := c.AlterTableStmt(stmt)
	// 0A000 on 12-18 (at.alter_column_type.twice).
	assertErrorCode(t, err, CodeFeatureNotSupported)
	if !strings.Contains(err.Error(), "cannot alter type of column \"a\" twice") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestAlterTypeDifferentColumnsOK(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// ALTER TABLE t ALTER COLUMN a TYPE int8, ALTER COLUMN b TYPE int8 — different columns, OK.
	stmt := makeAlterTableStmt("", "t",
		makeATAlterColumnType("a", TypeName{Name: "int8", TypeMod: -1}),
		makeATAlterColumnType("b", TypeName{Name: "int8", TypeMod: -1}),
	)
	err := c.AlterTableStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if r.Columns[0].TypeOID != INT8OID {
		t.Errorf("column a type: got %d, want %d", r.Columns[0].TypeOID, INT8OID)
	}
	if r.Columns[1].TypeOID != INT8OID {
		t.Errorf("column b type: got %d, want %d", r.Columns[1].TypeOID, INT8OID)
	}
}

func TestAlterTypeWithExistingDefault(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}, Default: "42"},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// int4 -> int8 is a valid coercion, should succeed even with default.
	stmt := makeAlterTableStmt("", "t",
		makeATAlterColumnType("a", TypeName{Name: "int8", TypeMod: -1}),
	)
	err := c.AlterTableStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if r.Columns[0].TypeOID != INT8OID {
		t.Errorf("column type: got %d, want %d", r.Columns[0].TypeOID, INT8OID)
	}
}

func TestAlterTypeWithIncompatibleDefault(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "ts", Type: TypeName{Name: "timestamp", TypeMod: -1}, Default: "now()"},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// timestamp -> int4 is not a valid coercion.
	stmt := makeAlterTableStmt("", "t",
		makeATAlterColumnType("ts", TypeName{Name: "int4", TypeMod: -1}),
	)
	err := c.AlterTableStmt(stmt)
	assertErrorCode(t, err, CodeDatatypeMismatch)
}

func TestRecursiveSetNotNull(t *testing.T) {
	c := New()
	// Create parent with nullable column.
	if err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// Create child inheriting from parent.
	childStmt := makeCreateTableStmt("", "child", nil, nil, false)
	childStmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent"},
	}}
	if err := c.DefineRelation(childStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// SET NOT NULL on parent should propagate to child.
	err := c.AlterTableStmt(makeAlterTableStmt("", "parent",
		makeATSetNotNull("a"),
	))
	if err != nil {
		t.Fatal(err)
	}

	parentRel := c.GetRelation("", "parent")
	if !parentRel.Columns[0].NotNull {
		t.Error("parent column 'a' should be NOT NULL")
	}
	childRel := c.GetRelation("", "child")
	if !childRel.Columns[0].NotNull {
		t.Error("child column 'a' should be NOT NULL (propagated from parent)")
	}
}

func TestRecursiveDropNotNull(t *testing.T) {
	c := New()
	// Create parent with NOT NULL column.
	if err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}, NotNull: true},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// Create child inheriting from parent.
	childStmt := makeCreateTableStmt("", "child", nil, nil, false)
	childStmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent"},
	}}
	if err := c.DefineRelation(childStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// DROP NOT NULL on parent should propagate to child.
	err := c.AlterTableStmt(makeAlterTableStmt("", "parent",
		makeATDropNotNull("a"),
	))
	if err != nil {
		t.Fatal(err)
	}

	parentRel := c.GetRelation("", "parent")
	if parentRel.Columns[0].NotNull {
		t.Error("parent column 'a' should not be NOT NULL")
	}
	childRel := c.GetRelation("", "child")
	if childRel.Columns[0].NotNull {
		t.Error("child column 'a' should not be NOT NULL (propagated from parent)")
	}
}

func TestRecursiveAddColumn(t *testing.T) {
	c := New()
	// Create parent.
	if err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// Create child inheriting from parent.
	childStmt := makeCreateTableStmt("", "child", nil, nil, false)
	childStmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent"},
	}}
	if err := c.DefineRelation(childStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// ADD COLUMN on parent should propagate to child.
	err := c.AlterTableStmt(makeAlterTableStmt("", "parent",
		makeATAddColumn(ColumnDef{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}}, false),
	))
	if err != nil {
		t.Fatal(err)
	}

	parentRel := c.GetRelation("", "parent")
	if len(parentRel.Columns) != 2 {
		t.Fatalf("parent columns: got %d, want 2", len(parentRel.Columns))
	}
	childRel := c.GetRelation("", "child")
	if len(childRel.Columns) != 2 {
		t.Fatalf("child columns: got %d, want 2 (propagated from parent)", len(childRel.Columns))
	}
	if childRel.Columns[1].Name != "b" {
		t.Errorf("child column name: got %q, want %q", childRel.Columns[1].Name, "b")
	}
}

func TestRecursiveDropColumn(t *testing.T) {
	c := New()
	// Create parent with two columns.
	if err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// Create child inheriting from parent.
	childStmt := makeCreateTableStmt("", "child", nil, nil, false)
	childStmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent"},
	}}
	if err := c.DefineRelation(childStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// Verify child has both inherited columns.
	childRel := c.GetRelation("", "child")
	if len(childRel.Columns) != 2 {
		t.Fatalf("child columns before drop: got %d, want 2", len(childRel.Columns))
	}

	// DROP COLUMN b CASCADE on parent should propagate to child.
	// CASCADE is needed because the child relation depends on the parent.
	err := c.AlterTableStmt(makeAlterTableStmt("", "parent",
		makeATDropColumn("b", true, false),
	))
	if err != nil {
		t.Fatal(err)
	}

	parentRel := c.GetRelation("", "parent")
	if len(parentRel.Columns) != 1 {
		t.Fatalf("parent columns after drop: got %d, want 1", len(parentRel.Columns))
	}
}

func TestExpandedPassOrdering(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// Issue commands in reverse order: ADD CONSTRAINT, ALTER TYPE, DROP.
	// Expected execution order: DROP (pass 0), ALTER TYPE (pass 1), ADD CONSTRAINT (pass 5).
	// The DROP removes column 'b', then ALTER TYPE changes 'a' to int8,
	// then ADD CONSTRAINT adds a CHECK on column 'a'.
	stmt := makeAlterTableStmt("", "t",
		makeATAddConstraint(ConstraintDef{Type: ConstraintCheck, Name: "chk", CheckExpr: "a > 0"}),
		makeATAlterColumnType("a", TypeName{Name: "int8", TypeMod: -1}),
		makeATDropColumn("b", false, false),
	)
	err := c.AlterTableStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if len(r.Columns) != 1 {
		t.Fatalf("columns: got %d, want 1", len(r.Columns))
	}
	if r.Columns[0].TypeOID != INT8OID {
		t.Errorf("column type: got %d, want %d", r.Columns[0].TypeOID, INT8OID)
	}
	cons := c.ConstraintsOf(r.OID)
	found := false
	for _, con := range cons {
		if con.Name == "chk" {
			found = true
		}
	}
	if !found {
		t.Error("CHECK constraint 'chk' not found after pass-ordered execution")
	}
}

func TestPassOrderDropBeforeAdd(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// ADD COLUMN 'c', then DROP COLUMN 'b' in statement order.
	// Pass ordering: DROP (pass 0) before ADD (pass 3).
	stmt := makeAlterTableStmt("", "t",
		makeATAddColumn(ColumnDef{Name: "c", Type: TypeName{Name: "int8", TypeMod: -1}}, false),
		makeATDropColumn("b", false, false),
	)
	err := c.AlterTableStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if len(r.Columns) != 2 {
		t.Fatalf("columns: got %d, want 2", len(r.Columns))
	}
	if r.Columns[0].Name != "a" || r.Columns[1].Name != "c" {
		t.Errorf("columns: got %q, %q — want a, c", r.Columns[0].Name, r.Columns[1].Name)
	}
}

func TestPassOrderTypeBeforeConstraint(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// ADD CONSTRAINT first in statement, ALTER TYPE second.
	// Pass ordering: ALTER TYPE (pass 1) before ADD CONSTRAINT (pass 5).
	stmt := makeAlterTableStmt("", "t",
		makeATAddConstraint(ConstraintDef{Type: ConstraintCheck, Name: "chk", CheckExpr: "a > 0"}),
		makeATAlterColumnType("a", TypeName{Name: "int8", TypeMod: -1}),
	)
	err := c.AlterTableStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	r := c.GetRelation("", "t")
	if r.Columns[0].TypeOID != INT8OID {
		t.Errorf("column type: got %d, want %d", r.Columns[0].TypeOID, INT8OID)
	}
}

func TestFindChildRelations(t *testing.T) {
	c := New()
	// Create parent.
	if err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	parentRel := c.GetRelation("", "parent")

	// Create two children inheriting from parent.
	child1Stmt := makeCreateTableStmt("", "child1", nil, nil, false)
	child1Stmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent"},
	}}
	if err := c.DefineRelation(child1Stmt, 'r'); err != nil {
		t.Fatal(err)
	}
	child2Stmt := makeCreateTableStmt("", "child2", nil, nil, false)
	child2Stmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent"},
	}}
	if err := c.DefineRelation(child2Stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	children := c.findChildRelations(parentRel.OID)
	if len(children) != 2 {
		t.Fatalf("children: got %d, want 2", len(children))
	}

	child1 := c.GetRelation("", "child1")
	child2 := c.GetRelation("", "child2")
	childOIDs := map[uint32]bool{child1.OID: true, child2.OID: true}
	for _, oid := range children {
		if !childOIDs[oid] {
			t.Errorf("unexpected child OID: %d", oid)
		}
	}
}

func TestAlterTablePartitionedRecurse(t *testing.T) {
	c := New()
	// Create partitioned table.
	pt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "pt"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "range",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "a"},
			}},
		},
	}
	if err := c.DefineRelation(pt, 'r'); err != nil {
		t.Fatal(err)
	}
	// Create partition child.
	partChild := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "pt_child"},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy:    'r',
			Lowerdatums: &nodes.List{Items: []nodes.Node{&nodes.Integer{Ival: 1}}},
			Upperdatums: &nodes.List{Items: []nodes.Node{&nodes.Integer{Ival: 100}}},
		},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "pt"},
		}},
	}
	if err := c.DefineRelation(partChild, 'r'); err != nil {
		t.Fatal(err)
	}

	// SET NOT NULL on partitioned table should propagate to partition child.
	err := c.AlterTableStmt(makeAlterTableStmt("", "pt",
		makeATSetNotNull("b"),
	))
	if err != nil {
		t.Fatal(err)
	}

	ptRel := c.GetRelation("", "pt")
	if !ptRel.Columns[1].NotNull {
		t.Error("partitioned table column 'b' should be NOT NULL")
	}
	childRel := c.GetRelation("", "pt_child")
	if !childRel.Columns[1].NotNull {
		t.Error("partition child column 'b' should be NOT NULL (propagated)")
	}
}

func TestAlterTableNoRecurseForNonApplicable(t *testing.T) {
	c := New()
	// Create parent.
	if err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// Create child inheriting from parent.
	childStmt := makeCreateTableStmt("", "child", nil, nil, false)
	childStmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent"},
	}}
	if err := c.DefineRelation(childStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// SET STORAGE is a no-op and should not recurse.
	// Just verify it doesn't error.
	stmt := makeAlterTableStmt("", "parent",
		&nodes.AlterTableCmd{Subtype: int(nodes.AT_SetStorage), Name: "a"},
	)
	err := c.AlterTableStmt(stmt)
	if err != nil {
		t.Fatal(err)
	}

	// Verify shouldRecurse returns false for AT_SetStorage.
	if shouldRecurse(nodes.AT_SetStorage) {
		t.Error("AT_SetStorage should not recurse")
	}
}

func TestAlterTableInheritedColumnNotNull(t *testing.T) {
	c := New()
	// Create parent with NOT NULL column.
	if err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}, NotNull: true},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// Create child inheriting from parent.
	childStmt := makeCreateTableStmt("", "child", nil, nil, false)
	childStmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "parent"},
	}}
	if err := c.DefineRelation(childStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// The inherited column should already have NOT NULL.
	childRel := c.GetRelation("", "child")
	if !childRel.Columns[0].NotNull {
		t.Error("inherited column should be NOT NULL from parent")
	}

	// SET NOT NULL on already NOT NULL inherited column should be idempotent.
	err := c.AlterTableStmt(makeAlterTableStmt("", "child",
		makeATSetNotNull("id"),
	))
	if err != nil {
		t.Fatal(err)
	}
	if !childRel.Columns[0].NotNull {
		t.Error("column should still be NOT NULL")
	}
}

// makeCompositeTypeStmt builds a CompositeTypeStmt for DefineCompositeType.
func makeCompositeTypeStmt(schema, name string, cols []ColumnDef) *nodes.CompositeTypeStmt {
	var elts []nodes.Node
	for _, cd := range cols {
		elts = append(elts, makeColumnDefNode(cd))
	}
	stmt := &nodes.CompositeTypeStmt{
		Typevar: &nodes.RangeVar{Schemaname: schema, Relname: name},
	}
	if len(elts) > 0 {
		stmt.Coldeflist = &nodes.List{Items: elts}
	}
	return stmt
}

// setupTriggerOnTable creates a trigger function and a trigger on a table.
// The table must already exist. Returns the trigger name.
func setupTriggerOnTable(t *testing.T, c *Catalog, tableName, trigName string) {
	t.Helper()
	err := c.CreateFunctionStmt(makeCreateFuncStmt("", "trig_fn",
		nil, TypeName{Name: "trigger", TypeMod: -1},
		"plpgsql", "BEGIN RETURN NEW; END;", false))
	if err != nil {
		t.Fatalf("create trigger function: %v", err)
	}
	err = c.CreateTriggerStmt(makeCreateTrigStmt("", tableName, trigName, TriggerBefore, TriggerEventInsert, true, "", "trig_fn"))
	if err != nil {
		t.Fatalf("create trigger: %v", err)
	}
}

func TestATAddInherit(t *testing.T) {
	c := New()

	// Create parent with columns (a int4, b text).
	err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// A child with column (a int4) only lacks b: MergeAttributesIntoExisting
	// refuses it (42804) and adds no column.
	err = c.DefineRelation(makeCreateTableStmt("", "partial", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}
	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AddInherit),
		Def:     &nodes.RangeVar{Relname: "parent"},
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "partial", cmd))
	assertErrorCode(t, err, CodeDatatypeMismatch)
	if partial := c.GetRelation("", "partial"); len(partial.Columns) != 1 || partial.InhCount != 0 {
		t.Fatalf("refused INHERIT changed partial: %d columns, InhCount %d", len(partial.Columns), partial.InhCount)
	}

	// Create child with both of the parent's columns.
	err = c.DefineRelation(makeCreateTableStmt("", "child", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// ALTER TABLE child INHERIT parent.
	err = c.AlterTableStmt(makeAlterTableStmt("", "child", cmd))
	if err != nil {
		t.Fatal(err)
	}

	child := c.GetRelation("", "child")
	if child == nil {
		t.Fatal("child relation not found")
	}

	// Each column stays the child's own and is inherited once.
	if len(child.Columns) != 2 {
		t.Fatalf("child columns: got %d, want 2", len(child.Columns))
	}
	for i, name := range []string{"a", "b"} {
		col := child.Columns[i]
		if col.Name != name || col.InhCount != 1 || !col.IsLocal {
			t.Errorf("child column %d: got %q InhCount %d IsLocal %t, want %q InhCount 1 IsLocal true", i, col.Name, col.InhCount, col.IsLocal, name)
		}
	}

	// InhCount on the relation should be incremented.
	if child.InhCount != 1 {
		t.Errorf("child InhCount: got %d, want 1", child.InhCount)
	}
	if len(child.InhParents) != 1 {
		t.Fatalf("child InhParents: got %d, want 1", len(child.InhParents))
	}
	parent := c.GetRelation("", "parent")
	if child.InhParents[0] != parent.OID {
		t.Errorf("child InhParents[0]: got %d, want %d", child.InhParents[0], parent.OID)
	}
}

func TestATAddInheritTypeMismatch(t *testing.T) {
	c := New()

	err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	err = c.DefineRelation(makeCreateTableStmt("", "child", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AddInherit),
		Def:     &nodes.RangeVar{Relname: "parent"},
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "child", cmd))
	assertErrorCode(t, err, CodeDatatypeMismatch)
}

func TestATDropInherit(t *testing.T) {
	c := New()

	err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	err = c.DefineRelation(makeCreateTableStmt("", "child", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// First, INHERIT.
	addCmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AddInherit),
		Def:     &nodes.RangeVar{Relname: "parent"},
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "child", addCmd))
	if err != nil {
		t.Fatal(err)
	}

	child := c.GetRelation("", "child")
	if child.InhCount != 1 {
		t.Fatalf("pre-condition: InhCount=%d, want 1", child.InhCount)
	}

	// Now, DROP INHERIT.
	dropCmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_DropInherit),
		Def:     &nodes.RangeVar{Relname: "parent"},
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "child", dropCmd))
	if err != nil {
		t.Fatal(err)
	}

	if child.InhCount != 0 {
		t.Errorf("child InhCount after drop: got %d, want 0", child.InhCount)
	}
	if len(child.InhParents) != 0 {
		t.Errorf("child InhParents after drop: got %d, want 0", len(child.InhParents))
	}

	// Column "a" should have InhCount decremented and IsLocal set to true.
	colA := child.Columns[0]
	if colA.InhCount != 0 {
		t.Errorf("column 'a' InhCount after drop: got %d, want 0", colA.InhCount)
	}
	if !colA.IsLocal {
		t.Error("column 'a' should be IsLocal after dropping inheritance")
	}

	// Column "b" (was inherited) should also have InhCount=0 and IsLocal=true.
	colB := child.Columns[1]
	if colB.InhCount != 0 {
		t.Errorf("column 'b' InhCount after drop: got %d, want 0", colB.InhCount)
	}
	if !colB.IsLocal {
		t.Error("column 'b' should be IsLocal after dropping inheritance")
	}
}

func TestATDropInheritNotAParent(t *testing.T) {
	c := New()

	err := c.DefineRelation(makeCreateTableStmt("", "t1", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	err = c.DefineRelation(makeCreateTableStmt("", "t2", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_DropInherit),
		Def:     &nodes.RangeVar{Relname: "t1"},
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t2", cmd))
	assertErrorCode(t, err, CodeUndefinedTable)
}

func TestATSetLoggedUnLogged(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	// Default persistence should be 'p' (permanent).
	if rel.Persistence != 'p' {
		t.Fatalf("initial persistence: got %c, want p", rel.Persistence)
	}

	// SET UNLOGGED.
	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_SetUnLogged)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	if rel.Persistence != 'u' {
		t.Errorf("after SET UNLOGGED: got %c, want u", rel.Persistence)
	}

	// SET LOGGED.
	cmd = &nodes.AlterTableCmd{Subtype: int(nodes.AT_SetLogged)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	if rel.Persistence != 'p' {
		t.Errorf("after SET LOGGED: got %c, want p", rel.Persistence)
	}
}

func TestATClusterOn(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}
	err = c.DefineIndex(makeIndexStmt("", "t", "myidx", []string{"a"}, false, false))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")

	// CLUSTER ON myidx.
	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_ClusterOn), Name: "myidx"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	indexes := c.IndexesOf(rel.OID)
	if len(indexes) != 1 {
		t.Fatalf("indexes: got %d, want 1", len(indexes))
	}
	if !indexes[0].IsClustered {
		t.Error("index should be clustered after CLUSTER ON")
	}
}

func TestATClusterOnNonexistentIndex(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_ClusterOn), Name: "nosuch"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	assertErrorCode(t, err, CodeUndefinedObject)
}

func TestATDropCluster(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}
	err = c.DefineIndex(makeIndexStmt("", "t", "myidx", []string{"a"}, false, false))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")

	// CLUSTER ON first.
	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_ClusterOn), Name: "myidx"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	// DROP CLUSTER.
	dropCmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_DropCluster)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", dropCmd))
	if err != nil {
		t.Fatal(err)
	}

	indexes := c.IndexesOf(rel.OID)
	for _, idx := range indexes {
		if idx.IsClustered {
			t.Errorf("index %q should not be clustered after DROP CLUSTER", idx.Name)
		}
	}
}

func TestATClusterOnSwitchesIndex(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}
	err = c.DefineIndex(makeIndexStmt("", "t", "idx_a", []string{"a"}, false, false))
	if err != nil {
		t.Fatal(err)
	}
	err = c.DefineIndex(makeIndexStmt("", "t", "idx_b", []string{"b"}, false, false))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")

	// Cluster on idx_a.
	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_ClusterOn), Name: "idx_a"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	// Switch to idx_b.
	cmd = &nodes.AlterTableCmd{Subtype: int(nodes.AT_ClusterOn), Name: "idx_b"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	// idx_a should no longer be clustered, idx_b should be.
	indexes := c.IndexesOf(rel.OID)
	for _, idx := range indexes {
		if idx.Name == "idx_a" && idx.IsClustered {
			t.Error("idx_a should not be clustered after switching to idx_b")
		}
		if idx.Name == "idx_b" && !idx.IsClustered {
			t.Error("idx_b should be clustered")
		}
	}
}

func TestATSetCompression(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "col", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_SetCompression),
		Name:    "col",
		Def:     &nodes.String{Str: "pglz"},
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.Columns[0].Compression != 'p' {
		t.Errorf("compression: got %c, want 'p'", rel.Columns[0].Compression)
	}
}

func TestATSetCompressionLZ4(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "col", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_SetCompression),
		Name:    "col",
		Def:     &nodes.String{Str: "lz4"},
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.Columns[0].Compression != 'l' {
		t.Errorf("compression: got %c, want 'l'", rel.Columns[0].Compression)
	}
}

func TestATSetCompressionOnFixedLenColumn(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "col", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_SetCompression),
		Name:    "col",
		Def:     &nodes.String{Str: "pglz"},
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	assertErrorCode(t, err, CodeFeatureNotSupported)
}

func TestATAddOf(t *testing.T) {
	c := New()

	// Create composite type with (x int4, y text).
	err := c.DefineCompositeType(makeCompositeTypeStmt("", "mytype", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "y", Type: TypeName{Name: "text", TypeMod: -1}},
	}))
	if err != nil {
		t.Fatal(err)
	}

	// Create table with same columns.
	err = c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "y", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// ALTER TABLE t OF mytype.
	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AddOf),
		Def:     makeTypeNameNode(TypeName{Name: "mytype", TypeMod: -1}),
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.OfTypeOID == 0 {
		t.Error("OfTypeOID should be set after OF type")
	}
}

func TestATAddOfColumnMismatch(t *testing.T) {
	c := New()

	err := c.DefineCompositeType(makeCompositeTypeStmt("", "mytype", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "y", Type: TypeName{Name: "text", TypeMod: -1}},
	}))
	if err != nil {
		t.Fatal(err)
	}

	// Create table with different columns.
	err = c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AddOf),
		Def:     makeTypeNameNode(TypeName{Name: "mytype", TypeMod: -1}),
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	assertErrorCode(t, err, CodeDatatypeMismatch)
}

func TestATDropOf(t *testing.T) {
	c := New()

	err := c.DefineCompositeType(makeCompositeTypeStmt("", "mytype", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "y", Type: TypeName{Name: "text", TypeMod: -1}},
	}))
	if err != nil {
		t.Fatal(err)
	}

	err = c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "y", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// Add OF type.
	addCmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AddOf),
		Def:     makeTypeNameNode(TypeName{Name: "mytype", TypeMod: -1}),
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", addCmd))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.OfTypeOID == 0 {
		t.Fatal("pre-condition: OfTypeOID should be set")
	}

	// NOT OF (drop of).
	dropCmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_DropOf)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", dropCmd))
	if err != nil {
		t.Fatal(err)
	}

	if rel.OfTypeOID != 0 {
		t.Error("OfTypeOID should be 0 after NOT OF")
	}
}

func TestATEnableAlwaysTrigger(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	setupTriggerOnTable(t, c, "t", "mytrig")

	// ENABLE ALWAYS mytrig.
	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_EnableAlwaysTrig),
		Name:    "mytrig",
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("triggers: got %d, want 1", len(trigs))
	}
	if trigs[0].Enabled != 'A' {
		t.Errorf("trigger Enabled: got %c, want A", trigs[0].Enabled)
	}
}

func TestATEnableReplicaTrigger(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	setupTriggerOnTable(t, c, "t", "mytrig")

	// ENABLE REPLICA mytrig.
	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_EnableReplicaTrig),
		Name:    "mytrig",
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	trigs := c.TriggersOf(rel.OID)
	if len(trigs) != 1 {
		t.Fatalf("triggers: got %d, want 1", len(trigs))
	}
	if trigs[0].Enabled != 'R' {
		t.Errorf("trigger Enabled: got %c, want R", trigs[0].Enabled)
	}
}

func TestATEnableTriggerSequence(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	setupTriggerOnTable(t, c, "t", "mytrig")
	rel := c.GetRelation("", "t")

	// ENABLE ALWAYS.
	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_EnableAlwaysTrig), Name: "mytrig"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	trigs := c.TriggersOf(rel.OID)
	if trigs[0].Enabled != 'A' {
		t.Fatalf("after ALWAYS: got %c, want A", trigs[0].Enabled)
	}

	// ENABLE REPLICA.
	cmd = &nodes.AlterTableCmd{Subtype: int(nodes.AT_EnableReplicaTrig), Name: "mytrig"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	trigs = c.TriggersOf(rel.OID)
	if trigs[0].Enabled != 'R' {
		t.Fatalf("after REPLICA: got %c, want R", trigs[0].Enabled)
	}

	// DISABLE.
	cmd = &nodes.AlterTableCmd{Subtype: int(nodes.AT_DisableTrig), Name: "mytrig"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	trigs = c.TriggersOf(rel.OID)
	if trigs[0].Enabled != 'D' {
		t.Fatalf("after DISABLE: got %c, want D", trigs[0].Enabled)
	}

	// ENABLE (back to origin).
	cmd = &nodes.AlterTableCmd{Subtype: int(nodes.AT_EnableTrig), Name: "mytrig"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	trigs = c.TriggersOf(rel.OID)
	if trigs[0].Enabled != 'O' {
		t.Fatalf("after ENABLE: got %c, want O", trigs[0].Enabled)
	}
}

func TestATEnableTriggerNonexistent(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_EnableAlwaysTrig), Name: "nosuch"}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	assertErrorCode(t, err, CodeUndefinedObject)
}

func TestATDropExpression(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// Manually set column "b" as a generated column.
	rel := c.GetRelation("", "t")
	colIdx := rel.colByName["b"]
	col := rel.Columns[colIdx]
	col.Generated = 's'
	col.GenerationExpr = "a + 1"
	col.HasDefault = true
	col.Default = "a + 1"

	// DROP EXPRESSION on column "b".
	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_DropExpression),
		Name:    "b",
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	if col.Generated != 0 {
		t.Errorf("Generated: got %c, want 0", col.Generated)
	}
	if col.GenerationExpr != "" {
		t.Errorf("GenerationExpr: got %q, want empty", col.GenerationExpr)
	}
	if col.HasDefault {
		t.Error("HasDefault should be false after DROP EXPRESSION")
	}
	if col.Default != "" {
		t.Errorf("Default: got %q, want empty", col.Default)
	}
}

func TestATDropExpressionNotGenerated(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// Column "a" is not generated.
	cmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_DropExpression),
		Name:    "a",
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	assertErrorCode(t, err, CodeObjectNotInPrerequisiteState)
}

func TestATDropExpressionIfExists(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// Column "a" is not generated, but IF EXISTS should not error.
	cmd := &nodes.AlterTableCmd{
		Subtype:    int(nodes.AT_DropExpression),
		Name:       "a",
		Missing_ok: true,
	}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatalf("IF EXISTS should not error, got: %v", err)
	}
}

func TestATEnableDisableAllTriggers(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	// Create trigger function.
	err = c.CreateFunctionStmt(makeCreateFuncStmt("", "trig_fn",
		nil, TypeName{Name: "trigger", TypeMod: -1},
		"plpgsql", "BEGIN RETURN NEW; END;", false))
	if err != nil {
		t.Fatal(err)
	}

	// Create two triggers.
	err = c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "trig1", TriggerBefore, TriggerEventInsert, true, "", "trig_fn"))
	if err != nil {
		t.Fatal(err)
	}
	err = c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "trig2", TriggerAfter, TriggerEventUpdate, true, "", "trig_fn"))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")

	// DISABLE ALL.
	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_DisableTrigAll)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	trigs := c.TriggersOf(rel.OID)
	for _, trig := range trigs {
		if trig.Enabled != 'D' {
			t.Errorf("trigger %q: Enabled got %c, want D after DISABLE ALL", trig.Name, trig.Enabled)
		}
	}

	// ENABLE ALL.
	cmd = &nodes.AlterTableCmd{Subtype: int(nodes.AT_EnableTrigAll)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}

	trigs = c.TriggersOf(rel.OID)
	for _, trig := range trigs {
		if trig.Enabled != 'O' {
			t.Errorf("trigger %q: Enabled got %c, want O after ENABLE ALL", trig.Name, trig.Enabled)
		}
	}
}

func TestATRowSecurity(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.RowSecurity {
		t.Fatal("row security should be disabled by default")
	}

	// ENABLE ROW LEVEL SECURITY.
	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_EnableRowSecurity)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	if !rel.RowSecurity {
		t.Error("row security should be enabled")
	}

	// DISABLE ROW LEVEL SECURITY.
	cmd = &nodes.AlterTableCmd{Subtype: int(nodes.AT_DisableRowSecurity)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	if rel.RowSecurity {
		t.Error("row security should be disabled")
	}
}

func TestATForceRowSecurity(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.ForceRowSecurity {
		t.Fatal("force row security should be disabled by default")
	}

	// FORCE ROW LEVEL SECURITY.
	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_ForceRowSecurity)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	if !rel.ForceRowSecurity {
		t.Error("force row security should be enabled")
	}

	// NO FORCE ROW LEVEL SECURITY.
	cmd = &nodes.AlterTableCmd{Subtype: int(nodes.AT_NoForceRowSecurity)}
	err = c.AlterTableStmt(makeAlterTableStmt("", "t", cmd))
	if err != nil {
		t.Fatal(err)
	}
	if rel.ForceRowSecurity {
		t.Error("force row security should be disabled")
	}
}
