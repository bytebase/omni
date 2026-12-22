package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

func TestCreateTableWithPK(t *testing.T) {
	c := NewWithVersion(PG17)

	err := c.DefineRelation(makeCreateTableStmt("", "users", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "users")
	if rel == nil {
		t.Fatal("table not found")
	}

	// PK columns should be NOT NULL.
	if !rel.Columns[0].NotNull {
		t.Error("PK column should be NOT NULL")
	}

	// Constraint should exist.
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cons))
	}
	if cons[0].Type != ConstraintPK {
		t.Errorf("expected PK constraint, got %c", cons[0].Type)
	}
	if cons[0].Name != "users_pkey" {
		t.Errorf("constraint name: got %q, want %q", cons[0].Name, "users_pkey")
	}

	// Backing index should exist.
	idxs := c.IndexesOf(rel.OID)
	if len(idxs) != 1 {
		t.Fatalf("expected 1 index, got %d", len(idxs))
	}
	if !idxs[0].IsPrimary {
		t.Error("index should be primary")
	}
	if !idxs[0].IsUnique {
		t.Error("index should be unique")
	}
}

func TestCreateTableDuplicatePK(t *testing.T) {
	c := New()

	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"a"}},
		{Type: ConstraintPK, Columns: []string{"b"}},
	}, false), 'r')
	assertErrorCode(t, err, CodeDuplicatePKey)

	// Table should have been rolled back.
	if r := c.GetRelation("", "t"); r != nil {
		t.Error("table should have been rolled back after constraint error")
	}
}

func TestCreateTableWithUnique(t *testing.T) {
	c := New()

	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "email", Type: TypeName{Name: "text", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintUnique, Columns: []string{"email"}},
	}, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cons))
	}
	if cons[0].Type != ConstraintUnique {
		t.Errorf("expected UNIQUE constraint, got %c", cons[0].Type)
	}
	if cons[0].Name != "t_email_key" {
		t.Errorf("constraint name: got %q, want %q", cons[0].Name, "t_email_key")
	}

	// Backing index.
	idxs := c.IndexesOf(rel.OID)
	if len(idxs) != 1 {
		t.Fatalf("expected 1 index, got %d", len(idxs))
	}
	if !idxs[0].IsUnique {
		t.Error("index should be unique")
	}
}

func TestCreateTableWithFK(t *testing.T) {
	c := New()

	// Create referenced table with PK.
	c.DefineRelation(makeCreateTableStmt("", "parents", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	// Create table with FK.
	err := c.DefineRelation(makeCreateTableStmt("", "children", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "parent_id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"parent_id"}, RefTable: "parents"},
	}, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "children")
	cons := c.ConstraintsOf(rel.OID)
	var fk *Constraint
	for _, con := range cons {
		if con.Type == ConstraintFK {
			fk = con
		}
	}
	if fk == nil {
		t.Fatal("FK constraint not found")
	}
	if fk.Name != "children_parent_id_fkey" {
		t.Errorf("FK name: got %q, want %q", fk.Name, "children_parent_id_fkey")
	}
}

func TestFKIncompatibleTypes(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "parents", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	err := c.DefineRelation(makeCreateTableStmt("", "children", []ColumnDef{
		{Name: "parent_id", Type: TypeName{Name: "boolean", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"parent_id"}, RefTable: "parents"},
	}, false), 'r')
	assertErrorCode(t, err, CodeDatatypeMismatch)
}

func TestFKNonExistentTable(t *testing.T) {
	c := New()

	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "ref_id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"ref_id"}, RefTable: "nosuch"},
	}, false), 'r')
	assertErrorCode(t, err, CodeUndefinedTable)
}

func TestFKWithoutUniqueConstraint(t *testing.T) {
	c := New()

	// Create referenced table WITHOUT PK/UNIQUE.
	c.DefineRelation(makeCreateTableStmt("", "parents", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.DefineRelation(makeCreateTableStmt("", "children", []ColumnDef{
		{Name: "parent_id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"parent_id"}, RefTable: "parents", RefColumns: []string{"id"}},
	}, false), 'r')
	assertErrorCode(t, err, CodeInvalidFK)
}

func TestFKEmptyRefColumnsUsesPK(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "parents", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	// FK without RefColumns -> should use PK of parents.
	err := c.DefineRelation(makeCreateTableStmt("", "children", []ColumnDef{
		{Name: "parent_id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"parent_id"}, RefTable: "parents"},
	}, false), 'r')
	if err != nil {
		t.Fatal(err)
	}
}

// TestFKReferencesStandaloneUniqueIndex covers the pg_dump pattern: a unique
// index defined as a separate CREATE UNIQUE INDEX statement (not as an inline
// UNIQUE constraint) must be accepted as a FK referential target.
//
// pg: src/backend/commands/tablecmds.c — transformFkeyCheckAttrs
// PostgreSQL accepts a non-partial unique index over the referenced columns
// regardless of whether an explicit UNIQUE constraint exists. pg_dump relies
// on this when emitting CREATE UNIQUE INDEX as a separate statement.
func TestFKReferencesStandaloneUniqueIndex(t *testing.T) {
	c := New()

	// Referenced table has only a PK on a different column.
	c.DefineRelation(makeCreateTableStmt("", "principal", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "email", Type: TypeName{Name: "text", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	// Standalone CREATE UNIQUE INDEX on email — no UNIQUE constraint object.
	if err := c.DefineIndex(makeIndexStmt("", "principal", "idx_principal_email", []string{"email"}, true, false)); err != nil {
		t.Fatal(err)
	}

	// FK references principal(email) — should be accepted because the unique
	// index satisfies the referential target requirement.
	err := c.DefineRelation(makeCreateTableStmt("", "session", []ColumnDef{
		{Name: "user_email", Type: TypeName{Name: "text", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"user_email"}, RefTable: "principal", RefColumns: []string{"email"}},
	}, false), 'r')
	if err != nil {
		t.Fatalf("FK against standalone unique index should be accepted, got: %v", err)
	}
}

// TestFKRejectsNonUniqueIndex confirms that a plain (non-unique) index over
// the referenced columns does NOT satisfy the FK target requirement, matching
// PostgreSQL's behavior.
func TestFKRejectsNonUniqueIndex(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "parents", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "label", Type: TypeName{Name: "text", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	// Non-unique index on label.
	if err := c.DefineIndex(makeIndexStmt("", "parents", "idx_parents_label", []string{"label"}, false, false)); err != nil {
		t.Fatal(err)
	}

	err := c.DefineRelation(makeCreateTableStmt("", "children", []ColumnDef{
		{Name: "parent_label", Type: TypeName{Name: "text", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"parent_label"}, RefTable: "parents", RefColumns: []string{"label"}},
	}, false), 'r')
	assertErrorCode(t, err, CodeInvalidFK)
}

func TestCheckConstraint(t *testing.T) {
	c := New()

	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "age", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintCheck, Columns: []string{"age"}, CheckExpr: "age > 0"},
	}, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cons))
	}
	if cons[0].Type != ConstraintCheck {
		t.Errorf("expected CHECK constraint, got %c", cons[0].Type)
	}
	if cons[0].CheckExpr != "age > 0" {
		t.Errorf("check expression: got %q, want %q", cons[0].CheckExpr, "age > 0")
	}
	if cons[0].Name != "t_age_check" {
		t.Errorf("constraint name: got %q, want %q", cons[0].Name, "t_age_check")
	}
}

func TestDropTableCascadeDropsFK(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "parents", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')
	c.DefineRelation(makeCreateTableStmt("", "children", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "parent_id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"parent_id"}, RefTable: "parents"},
	}, false), 'r')

	// CASCADE should drop the FK constraint from children.
	err := c.RemoveRelations(makeDropTableStmt("", "parents", false, true))
	if err != nil {
		t.Fatal(err)
	}

	// Children table should still exist but FK constraint should be gone.
	childRel := c.GetRelation("", "children")
	if childRel == nil {
		t.Fatal("children table should still exist")
	}
	cons := c.ConstraintsOf(childRel.OID)
	for _, con := range cons {
		if con.Type == ConstraintFK {
			t.Error("FK constraint should have been dropped by CASCADE")
		}
	}
}

func TestDropTableRestrictWithFK(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "parents", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')
	c.DefineRelation(makeCreateTableStmt("", "children", []ColumnDef{
		{Name: "parent_id", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"parent_id"}, RefTable: "parents"},
	}, false), 'r')

	err := c.RemoveRelations(makeDropTableStmt("", "parents", false, false))
	assertErrorCode(t, err, CodeDependentObjects)
}

func TestAutoGeneratedConstraintNames(t *testing.T) {
	c := New()

	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"a"}},
		{Type: ConstraintUnique, Columns: []string{"b"}},
	}, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	cons := c.ConstraintsOf(rel.OID)
	names := make(map[string]bool)
	for _, con := range cons {
		names[con.Name] = true
	}
	if !names["t_pkey"] {
		t.Error("expected constraint name t_pkey")
	}
	if !names["t_b_key"] {
		t.Error("expected constraint name t_b_key")
	}
}

// A foreign key may list a unique key's columns in any order.
func TestForeignKeyReferencesKeyInAnyOrder(t *testing.T) {
	c, err := LoadSQL("CREATE TABLE k (a int, b int, PRIMARY KEY (a, b));")
	if err != nil {
		t.Fatal(err)
	}
	results, err := c.Exec("ALTER TABLE k ADD FOREIGN KEY (b, a) REFERENCES k (b, a);\nALTER TABLE k ADD FOREIGN KEY (a) REFERENCES k (b);", nil)
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Error != nil {
		t.Errorf("reordered key: %v", results[0].Error)
	}
	assertErrorCode(t, results[1].Error, CodeInvalidFK)

	// A unique index that repeats a column matches only those columns.
	c, err = LoadSQL("CREATE TABLE p (a int, b int);\nCREATE UNIQUE INDEX ON p (a, a);")
	if err != nil {
		t.Fatal(err)
	}
	results, err = c.Exec("ALTER TABLE p ADD FOREIGN KEY (a, b) REFERENCES p (a, b);", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertErrorCode(t, results[0].Error, CodeInvalidFK)
}

func TestExcludeConstraintBasic(t *testing.T) {
	c := New()

	// Create a table with an EXCLUDE constraint.
	// gist has no class for int4 without btree_gist, so the room is a range.
	stmt := makeCreateTableStmt("", "reservations", []ColumnDef{
		{Name: "room", Type: TypeName{Name: "int4range", TypeMod: -1}},
		{Name: "during", Type: TypeName{Name: "tsrange", TypeMod: -1}},
	}, nil, false)

	// Add EXCLUDE constraint via Constraints list.
	exclCon := &nodes.Constraint{
		Contype:      nodes.CONSTR_EXCLUSION,
		Conname:      "no_overlap",
		AccessMethod: "gist",
		Exclusions: &nodes.List{Items: []nodes.Node{
			&nodes.IndexElem{Name: "room"},
			&nodes.List{Items: []nodes.Node{&nodes.String{Str: "="}}},
			&nodes.IndexElem{Name: "during"},
			&nodes.List{Items: []nodes.Node{&nodes.String{Str: "&&"}}},
		}},
	}
	stmt.Constraints = &nodes.List{Items: []nodes.Node{exclCon}}

	err := c.DefineRelation(stmt, 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "reservations")
	if rel == nil {
		t.Fatal("table not found")
	}

	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cons))
	}
	if cons[0].Type != ConstraintExclude {
		t.Errorf("expected EXCLUDE constraint, got %c", cons[0].Type)
	}
	if cons[0].Name != "no_overlap" {
		t.Errorf("constraint name: got %q, want %q", cons[0].Name, "no_overlap")
	}
	if len(cons[0].ExclOps) != 2 {
		t.Errorf("expected 2 exclusion operators, got %d", len(cons[0].ExclOps))
	} else {
		if cons[0].ExclOps[0] != "=" {
			t.Errorf("excl op 0: got %q, want %q", cons[0].ExclOps[0], "=")
		}
		if cons[0].ExclOps[1] != "&&" {
			t.Errorf("excl op 1: got %q, want %q", cons[0].ExclOps[1], "&&")
		}
	}

	// Backing index should exist with GiST access method.
	idxs := c.IndexesOf(rel.OID)
	if len(idxs) != 1 {
		t.Fatalf("expected 1 index, got %d", len(idxs))
	}
	if idxs[0].AccessMethod != "gist" {
		t.Errorf("access method: got %q, want %q", idxs[0].AccessMethod, "gist")
	}
	if idxs[0].IsUnique {
		t.Error("EXCLUDE index should not be unique")
	}
}

func TestExcludeConstraintAutoName(t *testing.T) {
	c := New()

	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4range", TypeMod: -1}},
	}, nil, false)

	exclCon := &nodes.Constraint{
		Contype:      nodes.CONSTR_EXCLUSION,
		AccessMethod: "gist",
		Exclusions: &nodes.List{Items: []nodes.Node{
			&nodes.IndexElem{Name: "a"},
			&nodes.List{Items: []nodes.Node{&nodes.String{Str: "="}}},
		}},
	}
	stmt.Constraints = &nodes.List{Items: []nodes.Node{exclCon}}

	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cons))
	}
	if cons[0].Name != "t_a_excl" {
		t.Errorf("auto name: got %q, want %q", cons[0].Name, "t_a_excl")
	}
}

func TestExcludeConstraintWithAccessMethod(t *testing.T) {
	c := New()

	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)

	exclCon := &nodes.Constraint{
		Contype:      nodes.CONSTR_EXCLUSION,
		Conname:      "t_val_excl",
		AccessMethod: "btree",
		Exclusions: &nodes.List{Items: []nodes.Node{
			&nodes.IndexElem{Name: "val"},
			&nodes.List{Items: []nodes.Node{&nodes.String{Str: "="}}},
		}},
	}
	stmt.Constraints = &nodes.List{Items: []nodes.Node{exclCon}}

	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	idxs := c.IndexesOf(rel.OID)
	if len(idxs) != 1 {
		t.Fatalf("expected 1 index, got %d", len(idxs))
	}
	if idxs[0].AccessMethod != "btree" {
		t.Errorf("access method: got %q, want %q", idxs[0].AccessMethod, "btree")
	}
}

func TestAlterConstraintDeferrable(t *testing.T) {
	c := NewWithVersion(PG17)

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Name: "t_pk", Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	// ALTER TABLE t ALTER CONSTRAINT t_pk DEFERRABLE INITIALLY DEFERRED.
	atCmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AlterConstraint),
		Def: &nodes.Constraint{
			Conname:      "t_pk",
			Deferrable:   true,
			Initdeferred: true,
		},
	}
	if err := c.AlterTableStmt(makeAlterTableStmt("", "t", atCmd)); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	cons := c.ConstraintsOf(rel.OID)
	if !cons[0].Deferrable {
		t.Error("expected Deferrable=true")
	}
	if !cons[0].Deferred {
		t.Error("expected Deferred=true")
	}
}

func TestAlterConstraintRevert(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Name: "t_pk", Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	// Set deferrable.
	atCmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AlterConstraint),
		Def: &nodes.Constraint{
			Conname:    "t_pk",
			Deferrable: true,
		},
	}
	c.AlterTableStmt(makeAlterTableStmt("", "t", atCmd))

	// Revert to not deferrable.
	atCmd2 := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AlterConstraint),
		Def: &nodes.Constraint{
			Conname:    "t_pk",
			Deferrable: false,
		},
	}
	if err := c.AlterTableStmt(makeAlterTableStmt("", "t", atCmd2)); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	cons := c.ConstraintsOf(rel.OID)
	if cons[0].Deferrable {
		t.Error("expected Deferrable=false after revert")
	}
}

func TestConstraintConIsLocal(t *testing.T) {
	c := NewWithVersion(PG17)

	c.DefineRelation(makeCreateTableStmt("", "cfl", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Name: "cfl_pk", Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	rel := c.GetRelation("", "cfl")
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cons))
	}
	if !cons[0].ConIsLocal {
		t.Error("ConIsLocal should be true for locally-defined constraint")
	}
}

func TestFKOperatorArrays(t *testing.T) {
	c := New()

	// Create referenced table with PK.
	c.DefineRelation(makeCreateTableStmt("", "fk_ref", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Name: "fk_ref_pk", Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	// Create table with FK.
	c.DefineRelation(makeCreateTableStmt("", "fk_src", []ColumnDef{
		{Name: "ref_id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Name: "fk_src_fkey", Type: ConstraintFK, Columns: []string{"ref_id"}, RefTable: "fk_ref"},
	}, false), 'r')

	rel := c.GetRelation("", "fk_src")
	cons := c.ConstraintsOf(rel.OID)
	var fk *Constraint
	for _, cc := range cons {
		if cc.Type == ConstraintFK {
			fk = cc
			break
		}
	}
	if fk == nil {
		t.Fatal("FK constraint not found")
	}
	if len(fk.PFEqOp) != 1 {
		t.Fatalf("PFEqOp: expected 1 element, got %d", len(fk.PFEqOp))
	}
	if fk.PFEqOp[0] == 0 {
		t.Error("PFEqOp[0] should not be 0")
	}
}

func TestFKPermanentToTempError(t *testing.T) {
	c := New()
	// Create a permanent table.
	c.DefineRelation(makeCreateTableStmt("", "perm", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	// Create a temp table.
	tempStmt := makeCreateTableStmt("", "tmp", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "ref", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	tempStmt.Relation.Relpersistence = 't'
	c.DefineRelation(tempStmt, 'r')

	// Try to add FK from permanent → temp. Should fail.
	stmt := makeAlterTableStmt("", "perm",
		makeATAddConstraint(ConstraintDef{
			Type:       ConstraintFK,
			Columns:    []string{"id"},
			RefTable:   "tmp",
			RefColumns: []string{"id"},
		}),
	)
	err := c.AlterTableStmt(stmt)
	assertErrorCode(t, err, CodeInvalidTableDefinition)
}

func TestPrimaryKeyColumnsSetNotNull(t *testing.T) {
	c := New()
	// Create a table with a nullable column and add PK constraint.
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel == nil {
		t.Fatal("table not found")
	}
	// PK column "id" should be NOT NULL.
	if !rel.Columns[0].NotNull {
		t.Error("PK column 'id' should be NOT NULL")
	}
}

func TestPrimaryKeyAlreadyNotNull(t *testing.T) {
	c := New()
	// Create a table where the PK column is already NOT NULL.
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}, NotNull: true},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel == nil {
		t.Fatal("table not found")
	}
	if !rel.Columns[0].NotNull {
		t.Error("PK column 'id' should remain NOT NULL")
	}
}

func TestExcludeConstraintAMGistOK(t *testing.T) {
	c := New()
	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4range", TypeMod: -1}},
	}, nil, false)
	// Add EXCLUDE constraint with gist AM directly.
	exclCon := &nodes.Constraint{
		Contype:      nodes.CONSTR_EXCLUSION,
		Conname:      "excl_a",
		AccessMethod: "gist",
		Exclusions: &nodes.List{Items: []nodes.Node{
			&nodes.IndexElem{Name: "a"},
			&nodes.List{Items: []nodes.Node{&nodes.String{Str: "="}}},
		}},
	}
	stmt.Constraints = &nodes.List{Items: []nodes.Node{exclCon}}

	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// Verify the constraint exists.
	rel := c.GetRelation("", "t")
	if rel == nil {
		t.Fatal("table not found")
	}
	cons := c.consByRel[rel.OID]
	found := false
	for _, con := range cons {
		if con.Type == ConstraintExclude {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected EXCLUDE constraint to be created")
	}
}

func TestExcludeConstraintAMGinRejected(t *testing.T) {
	c := New()
	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	// Add EXCLUDE constraint with gin AM — should be rejected.
	exclCon := &nodes.Constraint{
		Contype:      nodes.CONSTR_EXCLUSION,
		Conname:      "excl_a",
		AccessMethod: "gin",
		Exclusions: &nodes.List{Items: []nodes.Node{
			&nodes.IndexElem{Name: "a"},
			&nodes.List{Items: []nodes.Node{&nodes.String{Str: "="}}},
		}},
	}
	stmt.Constraints = &nodes.List{Items: []nodes.Node{exclCon}}

	err := c.DefineRelation(stmt, 'r')
	assertCode(t, err, CodeFeatureNotSupported)
	if !strings.Contains(err.Error(), "gin") {
		t.Errorf("expected 'gin' in error message, got: %s", err)
	}
	if !strings.Contains(err.Error(), "exclusion") {
		t.Errorf("expected 'exclusion' in error message, got: %s", err)
	}
}
