package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// --- Phase 3 validation improvements and error path tests ---

func TestSetDefaultOnIdentityColumn(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Manually mark column as identity (ALWAYS).
	rel := c.GetRelation("", "t")
	rel.Columns[0].Identity = 'a'

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATSetDefault("id", "42"),
	))
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestSetDefaultOnGeneratedColumn(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Manually mark column as generated (stored).
	rel := c.GetRelation("", "t")
	rel.Columns[0].Generated = 's'

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATSetDefault("val", "1"),
	))
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestDropDefaultOnIdentityColumn(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Manually mark column as identity (ALWAYS).
	rel := c.GetRelation("", "t")
	rel.Columns[0].Identity = 'a'

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropDefault("id"),
	))
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestDropDefaultOnGeneratedColumn(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Manually mark column as generated (stored).
	rel := c.GetRelation("", "t")
	rel.Columns[0].Generated = 's'

	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATDropDefault("val"),
	))
	assertErrorCode(t, err, CodeSyntaxError)
}

func TestAddColumnDefaultTypeMismatchRollsBackColumn(t *testing.T) {
	c := New()
	results, err := c.Exec("CREATE TABLE t(id int)", nil)
	if err != nil {
		t.Fatalf("setup parse error: %v", err)
	}
	if len(results) != 1 || results[0].Error != nil {
		t.Fatalf("setup error: %v", results)
	}

	results, err = c.Exec("ALTER TABLE t ADD COLUMN a int DEFAULT true", nil)
	if err != nil {
		t.Fatalf("alter parse error: %v", err)
	}
	if len(results) != 1 || results[0].Error == nil {
		t.Fatalf("expected ALTER TABLE error, got results=%v", results)
	}
	assertErrorCode(t, results[0].Error, CodeDatatypeMismatch)

	rel := c.GetRelation("", "t")
	if rel == nil {
		t.Fatal("relation t not found")
	}
	if _, exists := rel.colByName["a"]; exists {
		t.Fatal("column a should not be added after default type mismatch")
	}
	if len(rel.Columns) != 1 {
		t.Fatalf("columns length: got %d, want 1", len(rel.Columns))
	}
}

// An identity column takes another integer type, and its sequence with it;
// programs/simulate.tsv's programs@identity rows hold this to PostgreSQL.
func TestAlterColumnTypeOnIdentityColumn(t *testing.T) {
	c, err := LoadSQL("CREATE TABLE t (id int GENERATED ALWAYS AS IDENTITY);\nCREATE SEQUENCE extra AS int OWNED BY t.id;")
	if err != nil {
		t.Fatal(err)
	}
	results, err := c.Exec("ALTER TABLE t ALTER COLUMN id TYPE bigint;\nALTER TABLE t ALTER COLUMN id TYPE numeric;", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d, want 2", len(results))
	}
	if results[0].Error != nil {
		t.Errorf("bigint: %v", results[0].Error)
	}
	rel := c.GetRelation("", "t")
	seq, err := c.findIdentitySequence(rel, rel.Columns[0].AttNum)
	if err != nil {
		t.Fatal(err)
	}
	if seq.Name != "t_id_seq" || seq.TypeOID != INT8OID {
		t.Errorf("identity sequence %s type = %d, want t_id_seq bigint", seq.Name, seq.TypeOID)
	}
	if extra, err := c.findSequence("", "extra"); err != nil || extra.TypeOID != INT4OID {
		t.Errorf("sequence OWNED BY the column: %v, %+v; want it left integer", err, extra)
	}
	assertErrorCode(t, results[1].Error, CodeInvalidParameterValue)
	if rel.Columns[0].TypeOID != INT8OID {
		t.Errorf("column type after the refused change = %d, want bigint", rel.Columns[0].TypeOID)
	}

	// The sequence refuses a type its bounds do not fit, after the column
	// has changed: the change is undone.
	c, err = LoadSQL("CREATE TABLE t (id int GENERATED ALWAYS AS IDENTITY (MAXVALUE 100000));")
	if err != nil {
		t.Fatal(err)
	}
	results, err = c.Exec("ALTER TABLE t ALTER COLUMN id TYPE smallint;", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertErrorCode(t, results[0].Error, CodeInvalidParameterValue)
	if rel := c.GetRelation("", "t"); rel.Columns[0].TypeOID != INT4OID {
		t.Errorf("column type after the refused narrowing = %d, want integer", rel.Columns[0].TypeOID)
	}
}

func TestAlterColumnTypeWithDependentView(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')

	// Create a view depending on the table.
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
		}, nil))

	// Attempt to change column type on the base table.
	err := c.AlterTableStmt(makeAlterTableStmt("", "t",
		makeATAlterColumnType("id", TypeName{Name: "int8", TypeMod: -1}),
	))
	assertErrorCode(t, err, CodeFeatureNotSupported)
}

func TestDropInheritedColumn(t *testing.T) {
	c := New()

	// Create parent table.
	c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Create child table with column "a".
	c.DefineRelation(makeCreateTableStmt("", "child", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Set up inheritance: mark column as inherited (not locally defined).
	child := c.GetRelation("", "child")
	child.Columns[0].InhCount = 1
	child.Columns[0].IsLocal = false

	// Try to drop inherited column from child -- should error.
	// pg: src/backend/commands/tablecmds.c — ATExecDropColumn
	// (ERRCODE_INVALID_TABLE_DEFINITION)
	err := c.AlterTableStmt(makeAlterTableStmt("", "child",
		makeATDropColumn("a", false, false),
	))
	assertErrorCode(t, err, CodeInvalidTableDefinition)
}

func TestExecuteTruncateOnView(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Create a view.
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
		}, nil))

	// Try to TRUNCATE the view -- should error with wrong object type.
	truncStmt := &nodes.TruncateStmt{
		Relations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "v"},
		}},
	}
	err := c.ExecuteTruncate(truncStmt)
	assertErrorCode(t, err, CodeWrongObjectType)
}

func TestPersistenceTracking(t *testing.T) {
	c := New()

	cols := []ColumnDef{{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}}
	stmt := makeCreateTableStmt("", "t", cols, nil, false)
	stmt.Relation.Relpersistence = 'u' // UNLOGGED
	c.DefineRelation(stmt, 'r')

	rel := c.GetRelation("", "t")
	if rel.Persistence != 'u' {
		t.Errorf("persistence: got %c, want 'u'", rel.Persistence)
	}
}

func TestRenameTriggerDuplicate(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Create a trigger function.
	c.CreateFunctionStmt(makeTriggerFuncStmt("", "trig_fn", "plpgsql", "BEGIN RETURN NEW; END;"))

	// Create two triggers.
	c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "trig1", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))
	c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "trig2", TriggerBefore, TriggerEventUpdate, false, "", "trig_fn"))

	// Try to rename trig1 to trig2 -- should error with duplicate.
	err := c.ExecRenameStmt(makeRenameTriggerStmt("", "t", "trig1", "trig2"))
	assertErrorCode(t, err, CodeDuplicateObject)
}

func TestRenameConstraintDuplicateValidation(t *testing.T) {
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

	// Try to rename the first constraint to the second constraint's name.
	err := c.ExecRenameStmt(makeRenameConstraintStmt("", "t", cons[0].Name, cons[1].Name))
	// The PK is renamed through its index, and the unique constraint's index
	// already holds the name: PostgreSQL reports the relation (42P07).
	// pg: src/backend/commands/tablecmds.c — rename_constraint_internal
	assertErrorCode(t, err, CodeDuplicateTable)
}
