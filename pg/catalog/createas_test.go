package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

func TestCreateAsColumnCountErrorCode(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "src", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// CREATE MATERIALIZED VIEW mv (x, y, z) AS SELECT a, b FROM src
	// 3 column names but query produces 2 columns — should get CodeSyntaxError,
	// as PostgreSQL's create_ctas_nodata and intorel_startup refuse it.
	stmt := &nodes.CreateTableAsStmt{
		Objtype: nodes.OBJECT_MATVIEW,
		Into: &nodes.IntoClause{
			Rel: &nodes.RangeVar{Relname: "mv"},
			ColNames: &nodes.List{Items: []nodes.Node{
				&nodes.String{Str: "x"},
				&nodes.String{Str: "y"},
				&nodes.String{Str: "z"},
			}},
		},
		Query: &nodes.SelectStmt{
			TargetList: &nodes.List{Items: []nodes.Node{
				&nodes.ResTarget{
					Val: &nodes.ColumnRef{Fields: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "a"}}}},
				},
				&nodes.ResTarget{
					Val: &nodes.ColumnRef{Fields: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "b"}}}},
				},
			}},
			FromClause: &nodes.List{Items: []nodes.Node{
				&nodes.RangeVar{Relname: "src"},
			}},
		},
	}
	err := c.ExecCreateTableAs(stmt)
	assertCode(t, err, CodeSyntaxError)
	if !strings.Contains(err.Error(), "too many column names were specified") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestCreateAsColumnCountMatchOK(t *testing.T) {
	c := New()
	if err := c.DefineRelation(makeCreateTableStmt("", "src", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// CREATE MATERIALIZED VIEW mv (x, y) AS SELECT a, b FROM src — 2 = 2, OK.
	stmt := &nodes.CreateTableAsStmt{
		Objtype: nodes.OBJECT_MATVIEW,
		Into: &nodes.IntoClause{
			Rel: &nodes.RangeVar{Relname: "mv"},
			ColNames: &nodes.List{Items: []nodes.Node{
				&nodes.String{Str: "x"},
				&nodes.String{Str: "y"},
			}},
		},
		Query: &nodes.SelectStmt{
			TargetList: &nodes.List{Items: []nodes.Node{
				&nodes.ResTarget{
					Val: &nodes.ColumnRef{Fields: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "a"}}}},
				},
				&nodes.ResTarget{
					Val: &nodes.ColumnRef{Fields: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "b"}}}},
				},
			}},
			FromClause: &nodes.List{Items: []nodes.Node{
				&nodes.RangeVar{Relname: "src"},
			}},
		},
	}
	err := c.ExecCreateTableAs(stmt)
	if err != nil {
		t.Fatal(err)
	}
}
