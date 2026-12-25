package catalog

import (
	"errors"
	"math"
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

func TestColumnConstraintAttributes(t *testing.T) {
	tests := []struct {
		column               string
		deferrable, deferred bool
		err                  string
	}{
		{column: "a int PRIMARY KEY DEFERRABLE", deferrable: true},
		{column: "a int UNIQUE DEFERRABLE INITIALLY DEFERRED", deferrable: true, deferred: true},
		{column: "a int UNIQUE INITIALLY DEFERRED", deferrable: true, deferred: true},
		{column: "a int PRIMARY KEY NOT DEFERRABLE INITIALLY IMMEDIATE"},
		{column: "a int UNIQUE DEFERRABLE NOT NULL", deferrable: true},
		{column: "a int NOT NULL DEFERRABLE", err: "misplaced DEFERRABLE clause"},
		{column: "a int UNIQUE NOT NULL INITIALLY DEFERRED", err: "misplaced INITIALLY DEFERRED clause"},
		{column: "a int UNIQUE DEFERRABLE NOT DEFERRABLE", err: "multiple DEFERRABLE/NOT DEFERRABLE clauses not allowed"},
		{column: "a int UNIQUE INITIALLY DEFERRED INITIALLY IMMEDIATE", err: "multiple INITIALLY IMMEDIATE/DEFERRED clauses not allowed"},
		{column: "a int UNIQUE NOT DEFERRABLE INITIALLY DEFERRED", err: "constraint declared INITIALLY DEFERRED must be DEFERRABLE"},
		{column: "a int UNIQUE INITIALLY DEFERRED NOT DEFERRABLE", err: "constraint declared INITIALLY DEFERRED must be DEFERRABLE"},
	}
	for _, tt := range tests {
		t.Run(tt.column, func(t *testing.T) {
			c, err := LoadSQL("CREATE TABLE t (" + tt.column + ")")
			if tt.err != "" {
				var catErr *Error
				if !errors.As(err, &catErr) || catErr.Code != CodeSyntaxError || catErr.Message != tt.err {
					t.Errorf("error %v, want %s %q", err, CodeSyntaxError, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, con := range c.ConstraintsOf(c.GetRelation("public", "t").OID) {
				if con.Type == ConstraintNotNull {
					continue
				}
				if con.Deferrable != tt.deferrable || con.Deferred != tt.deferred {
					t.Errorf("%s: DEFERRABLE %v, INITIALLY DEFERRED %v; want %v, %v", con.Name, con.Deferrable, con.Deferred, tt.deferrable, tt.deferred)
				}
			}
		})
	}
}

func TestPartitionKeyMissingColumn(t *testing.T) {
	c := New()

	stmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "t"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "l",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "nonexistent"},
			}},
		},
	}

	err := c.DefineRelation(stmt, 'r')
	assertErrorCode(t, err, CodeUndefinedColumn)
}

func TestPartitionBoundListOverlap(t *testing.T) {
	c := New()

	// Create partitioned parent.
	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "sales"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "region", Type: TypeName{Name: "text", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "amount", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "l",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "region"},
			}},
		},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// First partition: 'us', 'ca'.
	p1 := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "sales_americas"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "sales"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "region", Type: TypeName{Name: "text", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "amount", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy: 'l',
			Listdatums: &nodes.List{Items: []nodes.Node{
				&nodes.A_Const{Val: &nodes.String{Str: "us"}},
				&nodes.A_Const{Val: &nodes.String{Str: "ca"}},
			}},
		},
	}
	if err := c.DefineRelation(p1, 'r'); err != nil {
		t.Fatal(err)
	}

	// Second partition overlapping with 'us'.
	p2 := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "sales_overlap"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "sales"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "region", Type: TypeName{Name: "text", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "amount", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy: 'l',
			Listdatums: &nodes.List{Items: []nodes.Node{
				&nodes.A_Const{Val: &nodes.String{Str: "us"}},
				&nodes.A_Const{Val: &nodes.String{Str: "uk"}},
			}},
		},
	}
	err := c.DefineRelation(p2, 'r')
	assertErrorCode(t, err, CodeInvalidObjectDefinition)
}

func TestPartitionBoundMultipleDefault(t *testing.T) {
	c := New()

	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "logs"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "level", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "l",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "level"},
			}},
		},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// First default partition.
	d1 := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "logs_default1"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "logs"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "level", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy:  'l',
			IsDefault: true,
		},
	}
	if err := c.DefineRelation(d1, 'r'); err != nil {
		t.Fatal(err)
	}

	// Second default partition — should fail.
	d2 := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "logs_default2"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "logs"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "level", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy:  'l',
			IsDefault: true,
		},
	}
	err := c.DefineRelation(d2, 'r')
	assertErrorCode(t, err, CodeInvalidObjectDefinition)
}

func TestPartitionBoundHashConflict(t *testing.T) {
	c := New()

	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "ht"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "h",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "id"},
			}},
		},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// First hash partition: modulus 4, remainder 0.
	h1 := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "ht_0"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "ht"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy:  'h',
			Modulus:   4,
			Remainder: 0,
		},
	}
	if err := c.DefineRelation(h1, 'r'); err != nil {
		t.Fatal(err)
	}

	// Same hash partition: modulus 4, remainder 0 — should fail.
	h2 := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "ht_conflict"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "ht"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy:  'h',
			Modulus:   4,
			Remainder: 0,
		},
	}
	err := c.DefineRelation(h2, 'r')
	assertErrorCode(t, err, CodeInvalidObjectDefinition)
}

func TestPartitionBoundRangeOverlap(t *testing.T) {
	c := New()

	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "rt"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "r",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "val"},
			}},
		},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// First range: [1, 100).
	r1 := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "rt_1"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "rt"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy: 'r',
			Lowerdatums: &nodes.List{Items: []nodes.Node{
				&nodes.A_Const{Val: &nodes.Integer{Ival: 1}},
			}},
			Upperdatums: &nodes.List{Items: []nodes.Node{
				&nodes.A_Const{Val: &nodes.Integer{Ival: 100}},
			}},
		},
	}
	if err := c.DefineRelation(r1, 'r'); err != nil {
		t.Fatal(err)
	}

	// Overlapping range: [50, 200).
	r2 := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "rt_overlap"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "rt"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy: 'r',
			Lowerdatums: &nodes.List{Items: []nodes.Node{
				&nodes.A_Const{Val: &nodes.Integer{Ival: 50}},
			}},
			Upperdatums: &nodes.List{Items: []nodes.Node{
				&nodes.A_Const{Val: &nodes.Integer{Ival: 200}},
			}},
		},
	}
	err := c.DefineRelation(r2, 'r')
	assertErrorCode(t, err, CodeInvalidObjectDefinition)
}

func TestLikeBasic(t *testing.T) {
	c := New()

	// Create source table.
	c.DefineRelation(makeCreateTableStmt("", "src", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}, NotNull: true},
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')

	// Create table with LIKE.
	likeStmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "dst"},
		TableElts: &nodes.List{Items: []nodes.Node{
			&nodes.TableLikeClause{
				Relation: &nodes.RangeVar{Relname: "src"},
				Options:  0, // no options = columns only
			},
		}},
	}
	if err := c.DefineRelation(likeStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "dst")
	if rel == nil {
		t.Fatal("table not found")
	}
	if len(rel.Columns) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(rel.Columns))
	}
	if rel.Columns[0].Name != "id" {
		t.Errorf("col 0 name: got %q, want %q", rel.Columns[0].Name, "id")
	}
	if rel.Columns[0].TypeOID != INT4OID {
		t.Errorf("col 0 type: got %d, want %d", rel.Columns[0].TypeOID, INT4OID)
	}
}

func TestLikeIncludingDefaults(t *testing.T) {
	c := New()

	// Source with default.
	c.DefineRelation(makeCreateTableStmt("", "src", []ColumnDef{
		{Name: "status", Type: TypeName{Name: "text", TypeMod: -1}, Default: "'active'"},
	}, nil, false), 'r')

	// LIKE with INCLUDING DEFAULTS.
	likeStmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "dst"},
		TableElts: &nodes.List{Items: []nodes.Node{
			&nodes.TableLikeClause{
				Relation: &nodes.RangeVar{Relname: "src"},
				Options:  tableLikeDefaults,
			},
		}},
	}
	if err := c.DefineRelation(likeStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "dst")
	if !rel.Columns[0].HasDefault {
		t.Error("expected default to be copied")
	}
	if rel.Columns[0].Default != "'active'" {
		t.Errorf("default: got %q, want %q", rel.Columns[0].Default, "'active'")
	}
}

func TestLikeIncludingConstraints(t *testing.T) {
	c := New()

	// Source with CHECK constraint.
	c.DefineRelation(makeCreateTableStmt("", "src", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Name: "val_positive", Type: ConstraintCheck, CheckExpr: "(val > 0)"},
	}, false), 'r')

	// LIKE with INCLUDING CONSTRAINTS.
	likeStmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "dst"},
		TableElts: &nodes.List{Items: []nodes.Node{
			&nodes.TableLikeClause{
				Relation: &nodes.RangeVar{Relname: "src"},
				Options:  tableLikeConstraints,
			},
		}},
	}
	if err := c.DefineRelation(likeStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "dst")
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cons))
	}
	if cons[0].Type != ConstraintCheck {
		t.Errorf("expected CHECK, got %c", cons[0].Type)
	}
}

func TestLikeNonexistentTable(t *testing.T) {
	c := New()

	likeStmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "dst"},
		TableElts: &nodes.List{Items: []nodes.Node{
			&nodes.TableLikeClause{
				Relation: &nodes.RangeVar{Relname: "nosuch"},
				Options:  0,
			},
		}},
	}
	err := c.DefineRelation(likeStmt, 'r')
	assertErrorCode(t, err, CodeUndefinedTable)
}

func TestLikePlusOwnColumns(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "src", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// LIKE + additional column.
	likeStmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "dst"},
		TableElts: &nodes.List{Items: []nodes.Node{
			&nodes.TableLikeClause{
				Relation: &nodes.RangeVar{Relname: "src"},
				Options:  0,
			},
			makeColumnDefNode(ColumnDef{Name: "extra", Type: TypeName{Name: "text", TypeMod: -1}}),
		}},
	}
	if err := c.DefineRelation(likeStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "dst")
	if len(rel.Columns) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(rel.Columns))
	}
	if rel.Columns[1].Name != "extra" {
		t.Errorf("col 1 name: got %q, want %q", rel.Columns[1].Name, "extra")
	}
}

func TestLikeMultipleSources(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "a", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	c.DefineRelation(makeCreateTableStmt("", "b", []ColumnDef{
		{Name: "y", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')

	likeStmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "dst"},
		TableElts: &nodes.List{Items: []nodes.Node{
			&nodes.TableLikeClause{Relation: &nodes.RangeVar{Relname: "a"}, Options: 0},
			&nodes.TableLikeClause{Relation: &nodes.RangeVar{Relname: "b"}, Options: 0},
		}},
	}
	if err := c.DefineRelation(likeStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "dst")
	if len(rel.Columns) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(rel.Columns))
	}
}

func TestLikeIncludingAll(t *testing.T) {
	c := NewWithVersion(PG17)

	c.DefineRelation(makeCreateTableStmt("", "src", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}, NotNull: true, Default: "42"},
	}, []ConstraintDef{
		{Name: "src_check", Type: ConstraintCheck, CheckExpr: "(id > 0)"},
	}, false), 'r')

	// INCLUDING ALL = 0x7FFFFFFF.
	likeStmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "dst"},
		TableElts: &nodes.List{Items: []nodes.Node{
			&nodes.TableLikeClause{
				Relation: &nodes.RangeVar{Relname: "src"},
				Options:  0x7FFFFFFF,
			},
		}},
	}
	if err := c.DefineRelation(likeStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "dst")
	if !rel.Columns[0].HasDefault {
		t.Error("expected default copied with INCLUDING ALL")
	}
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cons))
	}
}

func TestOnCommitDeleteRows(t *testing.T) {
	c := New()

	stmt := makeCreateTableStmt("", "temp_t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	stmt.Relation.Relpersistence = 't' // temp table
	stmt.OnCommit = nodes.ONCOMMIT_DELETE_ROWS

	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "temp_t")
	if rel.OnCommit != 'd' {
		t.Errorf("OnCommit: got %c, want 'd'", rel.OnCommit)
	}
	if rel.Persistence != 't' {
		t.Errorf("Persistence: got %c, want 't'", rel.Persistence)
	}
}

func TestOnCommitDrop(t *testing.T) {
	c := New()

	stmt := makeCreateTableStmt("", "temp_t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	stmt.Relation.Relpersistence = 't'
	stmt.OnCommit = nodes.ONCOMMIT_DROP

	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "temp_t")
	if rel.OnCommit != 'D' {
		t.Errorf("OnCommit: got %c, want 'D'", rel.OnCommit)
	}
}

func TestColumnCollationExplicit(t *testing.T) {
	c := New()

	cd := makeColumnDefNode(ColumnDef{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}})
	cd.CollClause = &nodes.CollateClause{
		Collname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "C"}}},
	}

	stmt := &nodes.CreateStmt{
		Relation:  &nodes.RangeVar{Relname: "t"},
		TableElts: &nodes.List{Items: []nodes.Node{cd}},
	}
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.Columns[0].CollationName != "C" {
		t.Errorf("CollationName: got %q, want %q", rel.Columns[0].CollationName, "C")
	}
}

func TestColumnCollationInherited(t *testing.T) {
	c := New()

	// Without explicit COLLATE, CollationName should be empty (type default).
	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false)
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.Columns[0].CollationName != "" {
		t.Errorf("CollationName: got %q, want empty", rel.Columns[0].CollationName)
	}
}

func TestSetofColumnRejected(t *testing.T) {
	c := New()

	cd := makeColumnDefNode(ColumnDef{Name: "vals", Type: TypeName{Name: "int4", TypeMod: -1}})
	cd.TypeName.Setof = true

	stmt := &nodes.CreateStmt{
		Relation:  &nodes.RangeVar{Relname: "t"},
		TableElts: &nodes.List{Items: []nodes.Node{cd}},
	}
	err := c.DefineRelation(stmt, 'r')
	assertErrorCode(t, err, CodeInvalidTableDefinition)
}

func TestNonSetofColumnOK(t *testing.T) {
	c := New()

	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}
}

func TestColumnCountAtLimit(t *testing.T) {
	c := New()

	// Build a table with exactly MaxHeapAttributeNumber columns.
	cols := make([]ColumnDef, MaxHeapAttributeNumber)
	for i := range cols {
		cols[i] = ColumnDef{Name: colName(i), Type: TypeName{Name: "int4", TypeMod: -1}}
	}
	stmt := makeCreateTableStmt("", "t", cols, nil, false)
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}
}

func TestColumnCountOverLimit(t *testing.T) {
	c := New()

	cols := make([]ColumnDef, MaxHeapAttributeNumber+1)
	for i := range cols {
		cols[i] = ColumnDef{Name: colName(i), Type: TypeName{Name: "int4", TypeMod: -1}}
	}
	stmt := makeCreateTableStmt("", "t", cols, nil, false)
	err := c.DefineRelation(stmt, 'r')
	assertErrorCode(t, err, CodeTooManyColumns)
}

func colName(i int) string {
	return "c" + string(rune('a'+i/26)) + string(rune('a'+i%26))
}

func TestTempPartitionOfPermanentParent(t *testing.T) {
	c := New()

	// Permanent partitioned parent.
	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "parent"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy:   "l",
			PartParams: &nodes.List{Items: []nodes.Node{&nodes.PartitionElem{Name: "id"}}},
		},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// Temp partition — should fail.
	child := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "child", Relpersistence: 't'},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "parent", Relpersistence: 't'},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy:   'l',
			Listdatums: &nodes.List{Items: []nodes.Node{&nodes.A_Const{Val: &nodes.Integer{Ival: 1}}}},
		},
	}
	err := c.DefineRelation(child, 'r')
	assertErrorCode(t, err, CodeWrongObjectType)
}

func TestPermanentChildOfTempParent(t *testing.T) {
	c := New()

	// Temp parent.
	parent := makeCreateTableStmt("", "tmp_parent", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	parent.Relation.Relpersistence = 't'
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// Permanent child inheriting from temp parent — should fail.
	child := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "perm_child"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "tmp_parent"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
	}
	err := c.DefineRelation(child, 'r')
	assertErrorCode(t, err, CodeWrongObjectType)
}

func TestPermanentPartitionOfPermanentOK(t *testing.T) {
	c := New()

	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "pp"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy:   "l",
			PartParams: &nodes.List{Items: []nodes.Node{&nodes.PartitionElem{Name: "id"}}},
		},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	child := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "pp_child"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "pp"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy:   'l',
			Listdatums: &nodes.List{Items: []nodes.Node{&nodes.A_Const{Val: &nodes.Integer{Ival: 1}}}},
		},
	}
	if err := c.DefineRelation(child, 'r'); err != nil {
		t.Fatal(err)
	}
}

func TestTempChildOfTempParentOK(t *testing.T) {
	c := New()

	parent := makeCreateTableStmt("", "tp", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	parent.Relation.Relpersistence = 't'
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	child := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "tc", Relpersistence: 't'},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "tp", Relpersistence: 't'},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
	}
	if err := c.DefineRelation(child, 'r'); err != nil {
		t.Fatal(err)
	}
}

func TestPartitionInheritsIdentity(t *testing.T) {
	c := New()

	// Parent with identity column.
	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "idp"},
		TableElts: &nodes.List{Items: []nodes.Node{
			func() *nodes.ColumnDef {
				cd := makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}})
				cd.Identity = 'a'
				return cd
			}(),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy:   "l",
			PartParams: &nodes.List{Items: []nodes.Node{&nodes.PartitionElem{Name: "id"}}},
		},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// Partition should inherit identity.
	child := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "idp_child"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "idp"},
		}},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy:   'l',
			Listdatums: &nodes.List{Items: []nodes.Node{&nodes.A_Const{Val: &nodes.Integer{Ival: 1}}}},
		},
	}
	if err := c.DefineRelation(child, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "idp_child")
	if rel == nil {
		t.Fatal("partition not found")
	}
	if rel.Columns[0].Identity != 'a' {
		t.Errorf("identity: got %c, want 'a'", rel.Columns[0].Identity)
	}
}

func TestRegularInheritDoesNotInheritIdentity(t *testing.T) {
	c := New()

	// Parent with identity column (non-partitioned).
	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "id_base"},
		TableElts: &nodes.List{Items: []nodes.Node{
			func() *nodes.ColumnDef {
				cd := makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}})
				cd.Identity = 'a'
				return cd
			}(),
		}},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// Regular inheriting child should NOT get identity.
	child := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "id_child"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "id_base"},
		}},
	}
	if err := c.DefineRelation(child, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "id_child")
	if rel.Columns[0].Identity != 0 {
		t.Errorf("regular inherit should not copy identity, got %c", rel.Columns[0].Identity)
	}
}

func TestConflictingDefaultsError(t *testing.T) {
	c := New()

	// Two parents with same column but different defaults.
	c.DefineRelation(makeCreateTableStmt("", "p1", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}, Default: "1"},
	}, nil, false), 'r')
	c.DefineRelation(makeCreateTableStmt("", "p2", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}, Default: "2"},
	}, nil, false), 'r')

	// Child inherits from both — conflicting defaults.
	child := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "ch"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "p1"},
			&nodes.RangeVar{Relname: "p2"},
		}},
	}
	err := c.DefineRelation(child, 'r')
	assertErrorCode(t, err, CodeInvalidColumnDefinition)
}

func TestConflictingDefaultsChildOverrideOK(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "cp1", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}, Default: "1"},
	}, nil, false), 'r')
	c.DefineRelation(makeCreateTableStmt("", "cp2", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}, Default: "2"},
	}, nil, false), 'r')

	// Child locally defines the same column — overrides conflict.
	child := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "cch"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "cp1"},
			&nodes.RangeVar{Relname: "cp2"},
		}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}, Default: "3"}),
		}},
	}
	if err := c.DefineRelation(child, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "cch")
	if rel.Columns[0].Default != "3" {
		t.Errorf("default: got %q, want %q", rel.Columns[0].Default, "3")
	}
}

func TestSameDefaultsOK(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "sp1", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}, Default: "42"},
	}, nil, false), 'r')
	c.DefineRelation(makeCreateTableStmt("", "sp2", []ColumnDef{
		{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}, Default: "42"},
	}, nil, false), 'r')

	// Same default from both parents — should not error.
	child := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "sch"},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "sp1"},
			&nodes.RangeVar{Relname: "sp2"},
		}},
	}
	if err := c.DefineRelation(child, 'r'); err != nil {
		t.Fatal(err)
	}
}

func TestOfTypeBasic(t *testing.T) {
	c := New()

	// Create a composite type.
	c.ProcessUtility(&nodes.CompositeTypeStmt{
		Typevar: &nodes.RangeVar{Relname: "mytype"},
		Coldeflist: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "y", Type: TypeName{Name: "text", TypeMod: -1}}),
		}},
	})

	// Create table OF TYPE.
	stmt := &nodes.CreateStmt{
		Relation:   &nodes.RangeVar{Relname: "typed_tbl"},
		OfTypename: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "mytype"}}}},
	}
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "typed_tbl")
	if rel == nil {
		t.Fatal("table not found")
	}
	if len(rel.Columns) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(rel.Columns))
	}
	if rel.Columns[0].Name != "x" || rel.Columns[1].Name != "y" {
		t.Errorf("column names: got %q, %q", rel.Columns[0].Name, rel.Columns[1].Name)
	}
	if rel.OfTypeOID == 0 {
		t.Error("expected OfTypeOID to be set")
	}
}

func TestOfTypeNonCompositeError(t *testing.T) {
	c := New()

	// Try to create table OF a non-composite type (e.g. int4).
	stmt := &nodes.CreateStmt{
		Relation:   &nodes.RangeVar{Relname: "bad_typed"},
		OfTypename: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}}},
	}
	err := c.DefineRelation(stmt, 'r')
	assertErrorCode(t, err, CodeWrongObjectType)
}

func TestOfTypeWithExtraColumns(t *testing.T) {
	c := New()

	// Create composite type.
	c.ProcessUtility(&nodes.CompositeTypeStmt{
		Typevar: &nodes.RangeVar{Relname: "extype"},
		Coldeflist: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
	})

	// In PG, typed tables only allow column options (NOT NULL, DEFAULT) for
	// existing type columns, not new column definitions. Specifying a column
	// that doesn't exist in the type should fail.
	// pg: src/backend/commands/tablecmds.c — MergeAttributes (line 2516-2527)
	stmt := &nodes.CreateStmt{
		Relation:   &nodes.RangeVar{Relname: "ext_tbl"},
		OfTypename: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "extype"}}}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}}),
		}},
	}
	err := c.DefineRelation(stmt, 'r')
	assertErrorCode(t, err, CodeUndefinedColumn)

	// Specifying options for an existing type column should succeed.
	stmt2 := &nodes.CreateStmt{
		Relation:   &nodes.RangeVar{Relname: "ext_tbl2"},
		OfTypename: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "extype"}}}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}, NotNull: true}),
		}},
	}
	if err := c.DefineRelation(stmt2, 'r'); err != nil {
		t.Fatal(err)
	}
	rel := c.GetRelation("", "ext_tbl2")
	if len(rel.Columns) != 1 {
		t.Fatalf("expected 1 column, got %d", len(rel.Columns))
	}
	if !rel.Columns[0].NotNull {
		t.Error("expected column a to be NOT NULL after merge")
	}
}

func TestOnCommitNonTempError(t *testing.T) {
	c := New()
	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	stmt.OnCommit = nodes.ONCOMMIT_DELETE_ROWS
	err := c.DefineRelation(stmt, 'r')
	assertErrorCode(t, err, CodeInvalidTableDefinition)
}

func TestOnCommitTempOK(t *testing.T) {
	c := New()
	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	stmt.OnCommit = nodes.ONCOMMIT_DELETE_ROWS
	stmt.Relation.Relpersistence = 't'
	err := c.DefineRelation(stmt, 'r')
	if err != nil {
		t.Fatal(err)
	}
}

func TestDuplicateParentInherits(t *testing.T) {
	c := New()
	// Create parent.
	c.DefineRelation(makeCreateTableStmt("", "p", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Create child inheriting from same parent twice.
	child := makeCreateTableStmt("", "ch", nil, nil, false)
	child.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "p"},
		&nodes.RangeVar{Relname: "p"},
	}}
	err := c.DefineRelation(child, 'r')
	// PostgreSQL 17 raises ERRCODE_DUPLICATE_TABLE here.
	// pg: src/backend/commands/tablecmds.c:815 (REL_17_12) — DefineRelation
	assertErrorCode(t, err, CodeDuplicateTable)
}

func TestListPartitionMultiColumn(t *testing.T) {
	c := New()

	stmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "t"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "list",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "a"},
				&nodes.PartitionElem{Name: "b"},
			}},
		},
	}
	err := c.DefineRelation(stmt, 'r')
	assertErrorCode(t, err, CodeInvalidObjectDefinition)
}

func TestListPartitionSingleColumnOK(t *testing.T) {
	c := New()

	stmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "t"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "list",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "a"},
			}},
		},
	}
	err := c.DefineRelation(stmt, 'r')
	if err != nil {
		t.Fatal(err)
	}
}

func TestInheritFromPartitionError(t *testing.T) {
	c := New()
	// Create partitioned parent.
	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "parent"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "range",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "id"},
			}},
		},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}
	// Create partition of parent.
	part := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "part"},
		Partbound: &nodes.PartitionBoundSpec{
			Strategy:    'r',
			Lowerdatums: &nodes.List{Items: []nodes.Node{&nodes.Integer{Ival: 1}}},
			Upperdatums: &nodes.List{Items: []nodes.Node{&nodes.Integer{Ival: 100}}},
		},
		InhRelations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "parent"},
		}},
	}
	if err := c.DefineRelation(part, 'r'); err != nil {
		t.Fatal(err)
	}
	// Now try to inherit from the partition using regular INHERITS — should fail.
	child := makeCreateTableStmt("", "child", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	child.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "part"},
	}}
	err := c.DefineRelation(child, 'r')
	assertCode(t, err, CodeWrongObjectType)
	if !strings.Contains(err.Error(), "cannot inherit from partition") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestInheritFromPartitionedTableError(t *testing.T) {
	c := New()
	// Create partitioned table.
	parent := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "ptable"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "range",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "id"},
			}},
		},
	}
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}
	// Try to inherit from it using regular INHERITS (not PARTITION OF) — should fail.
	child := makeCreateTableStmt("", "child", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	child.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "ptable"},
	}}
	err := c.DefineRelation(child, 'r')
	assertCode(t, err, CodeWrongObjectType)
	if !strings.Contains(err.Error(), "cannot inherit from partitioned table") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestPartitionMaxKeysLimit(t *testing.T) {
	c := New()
	// Create a table with many columns.
	var colDefs []ColumnDef
	for i := 0; i < 40; i++ {
		colDefs = append(colDefs, ColumnDef{
			Name: "c" + string(rune('a'+i%26)) + string(rune('0'+i/26)),
			Type: TypeName{Name: "int4", TypeMod: -1},
		})
	}
	stmt := makeCreateTableStmt("", "too_many_keys", colDefs, nil, false)

	// Build a partition spec with > 32 columns.
	var partElts []nodes.Node
	for i := 0; i < 33; i++ {
		partElts = append(partElts, &nodes.PartitionElem{
			Name: colDefs[i].Name,
		})
	}
	stmt.Partspec = &nodes.PartitionSpec{
		Strategy:   "r",
		PartParams: &nodes.List{Items: partElts},
	}

	err := c.DefineRelation(stmt, 'r')
	assertErrorCode(t, err, CodeTooManyColumns)
	if !strings.Contains(err.Error(), "cannot partition using more than") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestPartitionWithinKeysLimit(t *testing.T) {
	c := New()
	colDefs := []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}
	stmt := makeCreateTableStmt("", "ok_keys", colDefs, nil, false)
	stmt.Partspec = &nodes.PartitionSpec{
		Strategy: "r",
		PartParams: &nodes.List{Items: []nodes.Node{
			&nodes.PartitionElem{Name: "a"},
			&nodes.PartitionElem{Name: "b"},
		}},
	}
	err := c.DefineRelation(stmt, 'r')
	if err != nil {
		t.Fatal(err)
	}
}

// TestArrayDimensionLimit holds a column type's array bounds to what
// attndims holds from 16, and to nothing before: six dimensions limit array
// values, not types (PostgreSQL 12.22 and 18.7 take int[][][][][][][][]).
//
// pg: src/backend/commands/tablecmds.c — BuildDescForRelation
func TestArrayDimensionLimit(t *testing.T) {
	for _, tc := range []struct {
		v    Version
		dims int
		want string
	}{
		{PG18, 8, ""},
		{PG18, math.MaxInt16, ""},
		{PG18, math.MaxInt16 + 1, CodeProgramLimitExceeded},
		{PG15, math.MaxInt16 + 1, ""},
	} {
		c := NewWithVersion(tc.v)
		bounds := make([]nodes.Node, tc.dims)
		for i := range bounds {
			bounds[i] = &nodes.Integer{Ival: -1}
		}
		stmt := &nodes.CreateStmt{
			Relation: &nodes.RangeVar{Relname: "arr_tbl"},
			TableElts: &nodes.List{Items: []nodes.Node{
				&nodes.ColumnDef{
					Colname: "arr",
					TypeName: &nodes.TypeName{
						Names:       &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
						ArrayBounds: &nodes.List{Items: bounds},
					},
				},
			}},
		}
		err := c.DefineRelation(stmt, 'r')
		if tc.want == "" {
			if err != nil {
				t.Errorf("%d, %d dimensions: %v", tc.v, tc.dims, err)
			}
			continue
		}
		assertErrorCode(t, err, tc.want)
	}
}

func TestArrayDimensionWithinLimit(t *testing.T) {
	c := New()
	// 6 dimensions — should succeed.
	var bounds []nodes.Node
	for i := 0; i < 6; i++ {
		bounds = append(bounds, &nodes.Integer{Ival: -1})
	}
	stmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "arr_tbl6"},
		TableElts: &nodes.List{Items: []nodes.Node{
			&nodes.ColumnDef{
				Colname: "arr",
				TypeName: &nodes.TypeName{
					Names:       &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
					ArrayBounds: &nodes.List{Items: bounds},
				},
			},
		}},
	}
	err := c.DefineRelation(stmt, 'r')
	if err != nil {
		t.Fatal(err)
	}
}

func TestInheritFromForeignTable(t *testing.T) {
	c := New()
	// Create a foreign table.
	ftStmt := makeCreateTableStmt("", "ft_parent", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	if err := c.DefineRelation(ftStmt, 'f'); err != nil {
		t.Fatal(err)
	}

	// Inherit from foreign table — should succeed per PG.
	childStmt := makeCreateTableStmt("", "ft_child", []ColumnDef{}, nil, false)
	childStmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "ft_parent"},
	}}
	if err := c.DefineRelation(childStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "ft_child")
	if len(rel.Columns) != 1 || rel.Columns[0].Name != "id" {
		t.Errorf("expected inherited column id, got %v", rel.Columns)
	}
}

func TestTypedTableUnknownColumn(t *testing.T) {
	c := New()
	// Create composite type with column 'x'.
	c.ProcessUtility(&nodes.CompositeTypeStmt{
		Typevar: &nodes.RangeVar{Relname: "mytype"},
		Coldeflist: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
	})

	// Specify column 'y' which doesn't exist in the type.
	stmt := &nodes.CreateStmt{
		Relation:   &nodes.RangeVar{Relname: "typed_tbl"},
		OfTypename: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "mytype"}}}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "y", Type: TypeName{Name: "text", TypeMod: -1}}),
		}},
	}
	err := c.DefineRelation(stmt, 'r')
	assertErrorCode(t, err, CodeUndefinedColumn)
}

func TestTypedTableMergeNotNull(t *testing.T) {
	c := New()
	c.ProcessUtility(&nodes.CompositeTypeStmt{
		Typevar: &nodes.RangeVar{Relname: "mytype2"},
		Coldeflist: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}}),
		}},
	})

	// Merge NOT NULL into type column 'a'.
	stmt := &nodes.CreateStmt{
		Relation:   &nodes.RangeVar{Relname: "typed_tbl2"},
		OfTypename: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "mytype2"}}}},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}, NotNull: true}),
		}},
	}
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "typed_tbl2")
	if len(rel.Columns) != 2 {
		t.Fatalf("expected 2 columns from type, got %d", len(rel.Columns))
	}
	if !rel.Columns[0].NotNull {
		t.Error("expected column a to be NOT NULL after merge")
	}
	if rel.Columns[1].NotNull {
		t.Error("expected column b to NOT be NOT NULL")
	}
}

func TestTypedTableMergeDefault(t *testing.T) {
	c := New()
	c.ProcessUtility(&nodes.CompositeTypeStmt{
		Typevar: &nodes.RangeVar{Relname: "dtype"},
		Coldeflist: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "val", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
	})

	// Merge default into type column 'val'.
	stmt := &nodes.CreateStmt{
		Relation:   &nodes.RangeVar{Relname: "dtbl"},
		OfTypename: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "dtype"}}}},
		TableElts: &nodes.List{Items: []nodes.Node{
			&nodes.ColumnDef{
				Colname: "val",
				TypeName: &nodes.TypeName{
					Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "int4"}}},
				},
				RawDefault: &nodes.Integer{Ival: 42},
			},
		}},
	}
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "dtbl")
	if !rel.Columns[0].HasDefault {
		t.Error("expected column val to have a default after merge")
	}
}

func TestTypedTableNoExtraCols(t *testing.T) {
	c := New()
	c.ProcessUtility(&nodes.CompositeTypeStmt{
		Typevar: &nodes.RangeVar{Relname: "notype"},
		Coldeflist: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
	})

	// No extra column specs — should succeed with just type columns.
	stmt := &nodes.CreateStmt{
		Relation:   &nodes.RangeVar{Relname: "notbl"},
		OfTypename: &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "notype"}}}},
	}
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "notbl")
	if len(rel.Columns) != 1 {
		t.Fatalf("expected 1 column from type, got %d", len(rel.Columns))
	}
	if rel.OfTypeOID == 0 {
		t.Error("expected OfTypeOID to be set")
	}
}

func TestPartitionBoundDefaultDuplicate(t *testing.T) {
	c := New()
	// Create partitioned parent.
	parentStmt := makeCreateTableStmt("", "pt", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	parentStmt.Partspec = &nodes.PartitionSpec{
		Strategy: "l",
		PartParams: &nodes.List{Items: []nodes.Node{
			&nodes.PartitionElem{Name: "id"},
		}},
	}
	if err := c.DefineRelation(parentStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// First default partition — OK.
	p1Stmt := makeCreateTableStmt("", "pt_def1", []ColumnDef{}, nil, false)
	p1Stmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "pt"},
	}}
	p1Stmt.Partbound = &nodes.PartitionBoundSpec{IsDefault: true}
	if err := c.DefineRelation(p1Stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// Second default partition — should fail.
	p2Stmt := makeCreateTableStmt("", "pt_def2", []ColumnDef{}, nil, false)
	p2Stmt.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "pt"},
	}}
	p2Stmt.Partbound = &nodes.PartitionBoundSpec{IsDefault: true}
	err := c.DefineRelation(p2Stmt, 'r')
	assertErrorCode(t, err, CodeInvalidObjectDefinition)
}

func TestTruncateCascadeOK(t *testing.T) {
	c := New()
	// Create two tables with FK relationship.
	if err := c.DefineRelation(makeCreateTableStmt("", "parent", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r'); err != nil {
		t.Fatal(err)
	}
	if err := c.DefineRelation(makeCreateTableStmt("", "child", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "pid", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintFK, Columns: []string{"pid"}, RefTable: "parent", RefColumns: []string{"id"}},
	}, false), 'r'); err != nil {
		t.Fatal(err)
	}

	// TRUNCATE parent CASCADE — should succeed.
	stmt := &nodes.TruncateStmt{
		Relations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "parent"},
		}},
		Behavior: nodes.DROP_CASCADE,
	}
	err := c.ExecuteTruncate(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTruncateForeignTableRejected(t *testing.T) {
	c := New()
	if err := c.CreateFdwStmt(&nodes.CreateFdwStmt{Fdwname: "dummy"}); err != nil {
		t.Fatal(err)
	}
	if err := c.CreateForeignServerStmt(&nodes.CreateForeignServerStmt{Servername: "srv", Fdwname: "dummy"}); err != nil {
		t.Fatal(err)
	}
	// Create a foreign table.
	if err := c.ProcessUtility(&nodes.CreateForeignTableStmt{
		Base: nodes.CreateStmt{
			Relation: &nodes.RangeVar{Relname: "ft"},
			TableElts: &nodes.List{Items: []nodes.Node{
				makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
			}},
		},
		Servername: "srv",
	}); err != nil {
		t.Fatal(err)
	}

	// TRUNCATE ft — should fail because foreign tables cannot be truncated.
	stmt := &nodes.TruncateStmt{
		Relations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "ft"},
		}},
	}
	err := c.ExecuteTruncate(stmt)
	assertCode(t, err, CodeWrongObjectType)
}

func TestTruncatePartitionedTableOK(t *testing.T) {
	c := New()
	// Create a partitioned table.
	if err := c.DefineRelation(&nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "pt"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "range",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "id"},
			}},
		},
	}, 'p'); err != nil {
		t.Fatal(err)
	}

	// TRUNCATE pt — should succeed for partitioned tables.
	stmt := &nodes.TruncateStmt{
		Relations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "pt", Inh: true},
		}},
	}
	err := c.ExecuteTruncate(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

// TestMergeAttributesTypmodMismatch tests that inheriting with a type
// modifier conflict is rejected.
func TestMergeAttributesTypmodMismatch(t *testing.T) {
	c := New()
	// Create parent with varchar(10).
	parent := makeCreateTableStmt("", "p", []ColumnDef{
		{Name: "name", Type: TypeName{Name: "varchar", TypeMod: 14}}, // 10+4=14 (VARHDRSZ)
	}, nil, false)
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	// Create child with same column but different typmod.
	child := makeCreateTableStmt("", "ch", []ColumnDef{
		{Name: "name", Type: TypeName{Name: "varchar", TypeMod: 24}}, // 20+4=24
	}, nil, false)
	child.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "p"},
	}}
	err := c.DefineRelation(child, 'r')
	assertErrorCode(t, err, CodeDatatypeMismatch)
}

// TestMergeAttributesTypmodMatch tests that matching typmods work.
func TestMergeAttributesTypmodMatch(t *testing.T) {
	c := New()
	parent := makeCreateTableStmt("", "p", []ColumnDef{
		{Name: "name", Type: TypeName{Name: "varchar", TypeMod: 14}},
	}, nil, false)
	if err := c.DefineRelation(parent, 'r'); err != nil {
		t.Fatal(err)
	}

	child := makeCreateTableStmt("", "ch", []ColumnDef{
		{Name: "name", Type: TypeName{Name: "varchar", TypeMod: 14}},
	}, nil, false)
	child.InhRelations = &nodes.List{Items: []nodes.Node{
		&nodes.RangeVar{Relname: "p"},
	}}
	err := c.DefineRelation(child, 'r')
	if err != nil {
		t.Fatalf("expected no error for matching typmod, got: %v", err)
	}
}

// TestMergeAttributesCollationMismatch tests collation conflict detection.
func TestMergeAttributesCollationMismatch(t *testing.T) {
	c := New()
	// Use parser to properly set CollClause on the columns.
	stmts := parseStmts(t, `CREATE TABLE p (name text COLLATE "C")`)
	if err := c.ProcessUtility(stmts[0]); err != nil {
		t.Fatal(err)
	}

	// postgres:12.22 and postgres:18.7 answer 42P21 (ERRCODE_COLLATION_MISMATCH).
	stmts = parseStmts(t, `CREATE TABLE ch (name text COLLATE "POSIX") INHERITS (p)`)
	err := c.ProcessUtility(stmts[0])
	assertErrorCode(t, err, CodeCollationMismatch)
}

// TestDropNotNullIdentityColumn tests that dropping NOT NULL on identity
// columns is rejected.
func TestDropNotNullIdentityColumn(t *testing.T) {
	c := New()
	stmts := parseStmts(t, "CREATE TABLE t (id int GENERATED ALWAYS AS IDENTITY)")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatal(err)
		}
	}

	stmts = parseStmts(t, "ALTER TABLE t ALTER COLUMN id DROP NOT NULL")
	err := c.ProcessUtility(stmts[0])
	// 42601 on 12-18 (at.drop_not_null.identity).
	assertErrorCode(t, err, CodeSyntaxError)
}

// TestDropColumnPartitionKey tests that dropping a partition key column
// is rejected.
func TestDropColumnPartitionKey(t *testing.T) {
	c := New()
	stmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "t"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "val", Type: TypeName{Name: "text"}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy:   "list",
			PartParams: &nodes.List{Items: []nodes.Node{&nodes.PartitionElem{Name: "id"}}},
		},
	}
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	alterStmts := parseStmts(t, "ALTER TABLE t DROP COLUMN id")
	err := c.ProcessUtility(alterStmts[0])
	// pg: src/backend/commands/tablecmds.c — ATExecDropColumn
	// (ERRCODE_INVALID_TABLE_DEFINITION)
	assertErrorCode(t, err, CodeInvalidTableDefinition)
}

// TestTruncateOnlyPartitioned tests TRUNCATE ONLY on partitioned table.
func TestTruncateOnlyPartitioned(t *testing.T) {
	c := New()
	stmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "t"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy:   "list",
			PartParams: &nodes.List{Items: []nodes.Node{&nodes.PartitionElem{Name: "id"}}},
		},
	}
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	truncStmt := &nodes.TruncateStmt{
		Relations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "t", Inh: false},
		}},
	}
	err := c.ExecuteTruncate(truncStmt)
	assertErrorCode(t, err, CodeWrongObjectType)
}

// TestTruncatePartitionedWithInh tests TRUNCATE on partitioned table
// WITH inheritance (default) succeeds.
func TestTruncatePartitionedWithInh(t *testing.T) {
	c := New()
	stmt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "t"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy:   "list",
			PartParams: &nodes.List{Items: []nodes.Node{&nodes.PartitionElem{Name: "id"}}},
		},
	}
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	truncStmt := &nodes.TruncateStmt{
		Relations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "t", Inh: true},
		}},
	}
	err := c.ExecuteTruncate(truncStmt)
	if err != nil {
		t.Fatalf("TRUNCATE with inheritance should succeed: %v", err)
	}
}

// TestTruncateRestrictFK tests TRUNCATE RESTRICT with FK references.
func TestTruncateRestrictFK(t *testing.T) {
	c := New()
	// Create referenced table.
	stmts := parseStmts(t, "CREATE TABLE parent (id int PRIMARY KEY)")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatal(err)
		}
	}

	// Create referencing table.
	stmts = parseStmts(t, "CREATE TABLE child (id int, pid int REFERENCES parent(id))")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatal(err)
		}
	}

	// TRUNCATE parent with RESTRICT should fail.
	truncStmt := &nodes.TruncateStmt{
		Relations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "parent", Inh: true},
		}},
		Behavior: nodes.DROP_RESTRICT,
	}
	err := c.ExecuteTruncate(truncStmt)
	assertErrorCode(t, err, CodeFeatureNotSupported)
}

// TestTruncateCascadeFK tests TRUNCATE CASCADE with FK references succeeds.
func TestTruncateCascadeFK(t *testing.T) {
	c := New()
	stmts := parseStmts(t, "CREATE TABLE parent (id int PRIMARY KEY)")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatal(err)
		}
	}
	stmts = parseStmts(t, "CREATE TABLE child (id int, pid int REFERENCES parent(id))")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatal(err)
		}
	}

	truncStmt := &nodes.TruncateStmt{
		Relations: &nodes.List{Items: []nodes.Node{
			&nodes.RangeVar{Relname: "parent", Inh: true},
		}},
		Behavior: nodes.DROP_CASCADE,
	}
	err := c.ExecuteTruncate(truncStmt)
	if err != nil {
		t.Fatalf("TRUNCATE CASCADE should succeed: %v", err)
	}
}

// setupPartitioned creates a partitioned parent table and returns the catalog.
func setupPartitioned(t *testing.T, extraSQL ...string) *Catalog {
	t.Helper()
	c := New()
	sql := `CREATE TABLE parent (id int, name text, val int) PARTITION BY LIST (id)`
	list, err := pgparser.Parse(sql)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, item := range list.Items {
		if raw, ok := item.(*nodes.RawStmt); ok {
			item = raw.Stmt
		}
		if err := c.ProcessUtility(item); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	for _, s := range extraSQL {
		list, err := pgparser.Parse(s)
		if err != nil {
			t.Fatalf("parse extra: %v", err)
		}
		for _, item := range list.Items {
			if raw, ok := item.(*nodes.RawStmt); ok {
				item = raw.Stmt
			}
			if err := c.ProcessUtility(item); err != nil {
				t.Fatalf("extra setup: %v", err)
			}
		}
	}
	return c
}

// TestPKIndexCloned tests that PK index is cloned to partition.
func TestPKIndexCloned(t *testing.T) {
	c := setupPartitioned(t,
		"ALTER TABLE parent ADD CONSTRAINT parent_pkey PRIMARY KEY (id)",
		"CREATE TABLE child PARTITION OF parent FOR VALUES IN (1)",
	)

	schema := c.schemaByName["public"]

	// Child should have a cloned PK index.
	var found bool
	for _, idx := range c.indexesByRel[schema.Relations["child"].OID] {
		if idx.IsPrimary {
			found = true
			break
		}
	}
	if !found {
		t.Error("partition should have a cloned primary key index")
	}
}

// TestPKNotNullPropagated tests NOT NULL is set on PK columns in partition.
func TestPKNotNullPropagated(t *testing.T) {
	c := setupPartitioned(t,
		"ALTER TABLE parent ADD CONSTRAINT parent_pkey PRIMARY KEY (id)",
		"CREATE TABLE child PARTITION OF parent FOR VALUES IN (1)",
	)

	_, rel, err := c.findRelation("", "child")
	if err != nil {
		t.Fatal(err)
	}
	idx, ok := rel.colByName["id"]
	if !ok {
		t.Fatal("id column not found")
	}
	if !rel.Columns[idx].NotNull {
		t.Error("PK column 'id' should be NOT NULL in partition")
	}
}

// TestUniqueIndexCloned tests that UNIQUE index is cloned to partition.
func TestUniqueIndexCloned(t *testing.T) {
	c := setupPartitioned(t,
		"CREATE UNIQUE INDEX parent_unique_idx ON parent (id, name)",
		"CREATE TABLE child PARTITION OF parent FOR VALUES IN (1)",
	)

	schema := c.schemaByName["public"]
	var found bool
	for _, idx := range c.indexesByRel[schema.Relations["child"].OID] {
		if idx.IsUnique {
			found = true
			break
		}
	}
	if !found {
		t.Error("partition should have a cloned unique index")
	}
}

// TestRegularIndexCloned tests that a regular (non-unique) index is cloned.
func TestRegularIndexCloned(t *testing.T) {
	c := setupPartitioned(t,
		"CREATE INDEX parent_name_idx ON parent (name)",
		"CREATE TABLE child PARTITION OF parent FOR VALUES IN (1)",
	)

	schema := c.schemaByName["public"]
	childRel := schema.Relations["child"]
	var found bool
	for _, idx := range c.indexesByRel[childRel.OID] {
		if !idx.IsUnique && !idx.IsPrimary {
			found = true
			break
		}
	}
	if !found {
		t.Error("partition should have a cloned regular index")
	}
}

// TestTriggerClonedForEachRow tests that FOR EACH ROW trigger is cloned.
func TestTriggerClonedForEachRow(t *testing.T) {
	c := setupPartitioned(t,
		"CREATE FUNCTION trig_fn() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$",
		"CREATE TRIGGER parent_trg BEFORE INSERT ON parent FOR EACH ROW EXECUTE FUNCTION trig_fn()",
		"CREATE TABLE child PARTITION OF parent FOR VALUES IN (1)",
	)

	_, child, err := c.findRelation("", "child")
	if err != nil {
		t.Fatal(err)
	}

	trigs := c.triggersByRel[child.OID]
	var found bool
	for _, trig := range trigs {
		if trig.Name == "parent_trg" && trig.ForEachRow {
			found = true
			break
		}
	}
	if !found {
		t.Error("partition should have cloned FOR EACH ROW trigger")
	}
}

// TestTriggerStatementNotCloned tests that FOR EACH STATEMENT trigger is NOT cloned.
func TestTriggerStatementNotCloned(t *testing.T) {
	c := setupPartitioned(t,
		"CREATE FUNCTION trig_fn() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$",
		"CREATE TRIGGER parent_stmt_trg AFTER INSERT ON parent FOR EACH STATEMENT EXECUTE FUNCTION trig_fn()",
		"CREATE TABLE child PARTITION OF parent FOR VALUES IN (1)",
	)

	_, child, err := c.findRelation("", "child")
	if err != nil {
		t.Fatal(err)
	}

	trigs := c.triggersByRel[child.OID]
	for _, trig := range trigs {
		if trig.Name == "parent_stmt_trg" {
			t.Error("FOR EACH STATEMENT trigger should NOT be cloned to partition")
		}
	}
}

// TestFKCloned tests that FK constraint is cloned to partition.
func TestFKCloned(t *testing.T) {
	c := New()
	stmts := parseStmts(t, `
		CREATE TABLE ref (id int PRIMARY KEY);
		CREATE TABLE parent (id int, ref_id int) PARTITION BY LIST (id);
		ALTER TABLE parent ADD CONSTRAINT parent_fk FOREIGN KEY (ref_id) REFERENCES ref(id);
		CREATE TABLE child PARTITION OF parent FOR VALUES IN (1);
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	_, child, err := c.findRelation("", "child")
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, con := range c.consByRel[child.OID] {
		if con.Type == ConstraintFK {
			found = true
			break
		}
	}
	if !found {
		t.Error("partition should have cloned FK constraint")
	}
}

// TestAttachPartitionClonesIndexes tests that ATTACH PARTITION clones indexes.
func TestAttachPartitionClonesIndexes(t *testing.T) {
	c := setupPartitioned(t,
		"CREATE INDEX parent_name_idx ON parent (name)",
	)

	// Create a standalone table and attach it.
	stmts := parseStmts(t, "CREATE TABLE standalone (id int, name text, val int)")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatal(err)
		}
	}

	stmts = parseStmts(t, "ALTER TABLE parent ATTACH PARTITION standalone FOR VALUES IN (42)")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatal(err)
		}
	}

	schema := c.schemaByName["public"]
	standalonRel := schema.Relations["standalone"]
	idxes := c.indexesByRel[standalonRel.OID]
	if len(idxes) == 0 {
		t.Error("ATTACH PARTITION should clone parent indexes to the attached table")
	}
}

// TestAttachPartitionClonesTriggers tests that ATTACH PARTITION clones triggers.
func TestAttachPartitionClonesTriggers(t *testing.T) {
	c := setupPartitioned(t,
		"CREATE FUNCTION trig_fn() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$",
		"CREATE TRIGGER parent_trg BEFORE INSERT ON parent FOR EACH ROW EXECUTE FUNCTION trig_fn()",
	)

	stmts := parseStmts(t, "CREATE TABLE standalone (id int, name text, val int)")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatal(err)
		}
	}

	stmts = parseStmts(t, "ALTER TABLE parent ATTACH PARTITION standalone FOR VALUES IN (42)")
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatal(err)
		}
	}

	_, standalone, err := c.findRelation("", "standalone")
	if err != nil {
		t.Fatal(err)
	}

	trigs := c.triggersByRel[standalone.OID]
	var found bool
	for _, trig := range trigs {
		if trig.Name == "parent_trg" {
			found = true
			break
		}
	}
	if !found {
		t.Error("ATTACH PARTITION should clone parent triggers")
	}
}

// TestAttachPartitionClonesFK tests ATTACH PARTITION clones FK constraints.
func TestAttachPartitionClonesFK(t *testing.T) {
	c := New()
	stmts := parseStmts(t, `
		CREATE TABLE ref (id int PRIMARY KEY);
		CREATE TABLE parent (id int, ref_id int) PARTITION BY LIST (id);
		ALTER TABLE parent ADD CONSTRAINT parent_fk FOREIGN KEY (ref_id) REFERENCES ref(id);
		CREATE TABLE standalone (id int, ref_id int);
		ALTER TABLE parent ATTACH PARTITION standalone FOR VALUES IN (42);
	`)
	for _, s := range stmts {
		if err := c.ProcessUtility(s); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	_, standalone, err := c.findRelation("", "standalone")
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, con := range c.consByRel[standalone.OID] {
		if con.Type == ConstraintFK {
			found = true
			break
		}
	}
	if !found {
		t.Error("ATTACH PARTITION should clone FK constraints")
	}
}

// TestConstraintClonedWithParentRef tests that cloned constraint has ConParentID set.
func TestConstraintClonedWithParentRef(t *testing.T) {
	c := setupPartitioned(t,
		"ALTER TABLE parent ADD CONSTRAINT parent_pkey PRIMARY KEY (id)",
		"CREATE TABLE child PARTITION OF parent FOR VALUES IN (1)",
	)

	_, child, err := c.findRelation("", "child")
	if err != nil {
		t.Fatal(err)
	}

	for _, con := range c.consByRel[child.OID] {
		if con.Type == 'p' {
			if con.ConParentID == 0 {
				t.Error("cloned PK constraint should have ConParentID set")
			}
			return
		}
	}
	t.Error("child should have PK constraint")
}
