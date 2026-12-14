package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// -----------------------------------------------------------------------------
// Array dimension limit (max 6)
// -----------------------------------------------------------------------------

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
