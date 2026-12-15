package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

func TestNonSetofColumnOK(t *testing.T) {
	c := New()

	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, false)
	if err := c.DefineRelation(stmt); err != nil {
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
	stmt := makeCreateTableStmt("", "t", cols, false)
	if err := c.DefineRelation(stmt); err != nil {
		t.Fatal(err)
	}
}

func TestColumnCountOverLimit(t *testing.T) {
	c := New()

	cols := make([]ColumnDef, MaxHeapAttributeNumber+1)
	for i := range cols {
		cols[i] = ColumnDef{Name: colName(i), Type: TypeName{Name: "int4", TypeMod: -1}}
	}
	stmt := makeCreateTableStmt("", "t", cols, false)
	err := c.DefineRelation(stmt)
	assertErrorCode(t, err, CodeTooManyColumns)
}

func colName(i int) string {
	return "c" + string(rune('a'+i/26)) + string(rune('a'+i%26))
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
	err := c.DefineRelation(stmt)
	if err != nil {
		t.Fatal(err)
	}
}
