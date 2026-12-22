package catalog

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// makeIndexStmt builds an IndexStmt for DefineIndex.
func makeIndexStmt(schema, table, name string, columns []string, isUnique, ifNotExists bool) *nodes.IndexStmt {
	var params []nodes.Node
	for _, col := range columns {
		params = append(params, &nodes.IndexElem{Name: col})
	}
	stmt := &nodes.IndexStmt{
		Idxname:     name,
		Relation:    &nodes.RangeVar{Schemaname: schema, Relname: table},
		Unique:      isUnique,
		IfNotExists: ifNotExists,
	}
	if len(params) > 0 {
		stmt.IndexParams = &nodes.List{Items: params}
	}
	return stmt
}

// makeDropIndexStmt builds a DropStmt for RemoveObjects (OBJECT_INDEX).
func makeDropIndexStmt(schema, name string, ifExists bool) *nodes.DropStmt {
	var items []nodes.Node
	if schema != "" {
		items = []nodes.Node{&nodes.String{Str: schema}, &nodes.String{Str: name}}
	} else {
		items = []nodes.Node{&nodes.String{Str: name}}
	}
	return &nodes.DropStmt{
		Objects:    &nodes.List{Items: []nodes.Node{&nodes.List{Items: items}}},
		RemoveType: int(nodes.OBJECT_INDEX),
		Missing_ok: ifExists,
	}
}

func TestCreateIndex(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.DefineIndex(makeIndexStmt("", "t", "", []string{"a", "b"}, false, false))
	if err != nil {
		t.Fatal(err)
	}

	schema := c.GetSchema("public")
	idx := schema.Indexes["t_a_b_idx"]
	if idx == nil {
		t.Fatal("index not found in schema")
	}
	if idx.IsUnique {
		t.Error("index should not be unique")
	}
	if len(idx.Columns) != 2 {
		t.Errorf("expected 2 columns, got %d", len(idx.Columns))
	}
}

func TestCreateIndexDuplicateName(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, nil, false), 'r')

	c.DefineIndex(makeIndexStmt("", "t", "myidx", []string{"a"}, false, false))
	err := c.DefineIndex(makeIndexStmt("", "t", "myidx", []string{"a"}, false, false))
	// index_create refuses a taken relation name, an index's too, with
	// 42P07 on 12-18 (the DDL corpus's ix.create_index/collision rows).
	assertErrorCode(t, err, CodeDuplicateTable)
}

func TestCreateIndexConflictsWithTable(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, nil, false), 'r')

	// Index name same as table name.
	err := c.DefineIndex(makeIndexStmt("", "t", "t", []string{"a"}, false, false))
	assertErrorCode(t, err, CodeDuplicateTable)
}

func TestCreateIndexIfNotExists(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, nil, false), 'r')

	c.DefineIndex(makeIndexStmt("", "t", "myidx", []string{"a"}, false, false))
	err := c.DefineIndex(makeIndexStmt("", "t", "myidx", []string{"a"}, false, true))
	if err != nil {
		t.Fatalf("IF NOT EXISTS should not error, got: %v", err)
	}
}

func TestDropIndexStandalone(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, nil, false), 'r')
	c.DefineIndex(makeIndexStmt("", "t", "myidx", []string{"a"}, false, false))

	err := c.RemoveObjects(makeDropIndexStmt("", "myidx", false))
	if err != nil {
		t.Fatal(err)
	}

	schema := c.GetSchema("public")
	if schema.Indexes["myidx"] != nil {
		t.Error("index should be removed from schema")
	}
}

func TestDropIndexBackingConstraint(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, []ConstraintDef{
		{Type: ConstraintPK, Columns: []string{"a"}},
	}, false), 'r')

	// Try to drop the PK's backing index directly.
	err := c.RemoveObjects(makeDropIndexStmt("", "t_pkey", false))
	assertErrorCode(t, err, CodeDependentObjects)
}

func TestDropIndexIfExists(t *testing.T) {
	c := New()

	err := c.RemoveObjects(makeDropIndexStmt("", "nosuch", true))
	if err != nil {
		t.Fatalf("IF EXISTS should not error, got: %v", err)
	}
}

func TestCreateIndexAccessMethod(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "myidx", []string{"a"}, false, false)
	stmt.AccessMethod = "hash"
	err := c.DefineIndex(stmt)
	if err != nil {
		t.Fatal(err)
	}

	schema := c.GetSchema("public")
	idx := schema.Indexes["myidx"]
	if idx.AccessMethod != "hash" {
		t.Errorf("access method: got %q, want %q", idx.AccessMethod, "hash")
	}
}

func TestCreateIndexDefaultAccessMethod(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.DefineIndex(makeIndexStmt("", "t", "myidx", []string{"a"}, false, false))
	if err != nil {
		t.Fatal(err)
	}

	schema := c.GetSchema("public")
	idx := schema.Indexes["myidx"]
	if idx.AccessMethod != "btree" {
		t.Errorf("access method: got %q, want %q", idx.AccessMethod, "btree")
	}
}

func TestCreateIndexWithInclude(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
		{Name: "c", Type: TypeName{Name: "boolean", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "myidx", []string{"a"}, true, false)
	// Add INCLUDE columns.
	stmt.IndexIncludingParams = &nodes.List{Items: []nodes.Node{
		&nodes.IndexElem{Name: "b"},
		&nodes.IndexElem{Name: "c"},
	}}
	err := c.DefineIndex(stmt)
	if err != nil {
		t.Fatal(err)
	}

	schema := c.GetSchema("public")
	idx := schema.Indexes["myidx"]
	if len(idx.Columns) != 3 {
		t.Fatalf("columns: got %d, want 3", len(idx.Columns))
	}
	if idx.NKeyColumns != 1 {
		t.Errorf("NKeyColumns: got %d, want 1", idx.NKeyColumns)
	}
}

func TestCreateIndexWithWhere(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "myidx", []string{"a"}, false, false)
	stmt.WhereClause = &nodes.A_Expr{
		Kind:  nodes.AEXPR_OP,
		Name:  &nodes.List{Items: []nodes.Node{&nodes.String{Str: ">"}}},
		Lexpr: &nodes.ColumnRef{Fields: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "a"}}}},
		Rexpr: &nodes.A_Const{Val: &nodes.Integer{Ival: 0}},
	}
	err := c.DefineIndex(stmt)
	if err != nil {
		t.Fatal(err)
	}

	schema := c.GetSchema("public")
	idx := schema.Indexes["myidx"]
	if idx.WhereClause == "" {
		t.Error("WhereClause should not be empty")
	}
}

func TestCreateIndexExpressionElement(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
	}, nil, false), 'r')

	// Index with an expression element (Name="") and a regular column.
	stmt := &nodes.IndexStmt{
		Idxname:  "expr_idx",
		Relation: &nodes.RangeVar{Relname: "t"},
		IndexParams: &nodes.List{Items: []nodes.Node{
			&nodes.IndexElem{Name: ""},  // expression
			&nodes.IndexElem{Name: "a"}, // column
		}},
	}
	err := c.DefineIndex(stmt)
	if err != nil {
		t.Fatal(err)
	}

	schema := c.GetSchema("public")
	idx := schema.Indexes["expr_idx"]
	if len(idx.Columns) != 2 {
		t.Fatalf("columns: got %d, want 2", len(idx.Columns))
	}
	// Expression column should have attnum 0.
	if idx.Columns[0] != 0 {
		t.Errorf("expression attnum: got %d, want 0", idx.Columns[0])
	}
	if idx.Columns[1] != 1 {
		t.Errorf("column attnum: got %d, want 1", idx.Columns[1])
	}
}

func TestIndexColumnsResolve(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "integer", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
		{Name: "c", Type: TypeName{Name: "boolean", TypeMod: -1}},
	}, nil, false), 'r')

	c.DefineIndex(makeIndexStmt("", "t", "", []string{"b", "c"}, false, false))

	rel := c.GetRelation("", "t")
	idxs := c.IndexesOf(rel.OID)
	if len(idxs) != 1 {
		t.Fatalf("expected 1 index, got %d", len(idxs))
	}
	// b is attnum 2, c is attnum 3.
	if idxs[0].Columns[0] != 2 || idxs[0].Columns[1] != 3 {
		t.Errorf("columns: got %v, want [2 3]", idxs[0].Columns)
	}
}

func TestIndexOnViewBlocked(t *testing.T) {
	c := New()

	// Create a simple view.
	c.DefineRelation(makeCreateTableStmt("", "src", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	c.DefineView(makeViewStmt("", "v", &SelectStmt{
		TargetList: []*ResTarget{{Name: "id", Val: &Expr{Kind: ExprColumnRef, ColumnName: "id"}}},
		From:       []*FromItem{{Kind: FromTable, Table: "src"}},
	}, nil))

	// Try to create index on view — should fail.
	err := c.DefineIndex(makeIndexStmt("", "v", "v_idx", []string{"id"}, false, false))
	assertErrorCode(t, err, CodeWrongObjectType)
}

func TestIndexOnMatviewAllowed(t *testing.T) {
	c := New()

	// Create a matview via DefineRelation with relkind='m'.
	stmt := makeCreateTableStmt("", "mv", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	if err := c.DefineRelation(stmt, 'm'); err != nil {
		t.Fatal(err)
	}

	// Create index on matview — should succeed.
	if err := c.DefineIndex(makeIndexStmt("", "mv", "mv_idx", []string{"id"}, false, false)); err != nil {
		t.Fatal(err)
	}
}

func TestATAddIndexConstraint(t *testing.T) {
	c := NewWithVersion(PG17)

	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')

	// AT_AddIndexConstraint with an IndexStmt for a PK.
	idxStmt := &nodes.IndexStmt{
		Idxname: "t_pkey",
		Primary: true,
		IndexParams: &nodes.List{Items: []nodes.Node{
			&nodes.IndexElem{Name: "id"},
		}},
	}
	atCmd := &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AddIndexConstraint),
		Def:     idxStmt,
	}
	err := c.AlterTableStmt(makeAlterTableStmt("", "t", atCmd))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	cons := c.ConstraintsOf(rel.OID)
	if len(cons) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cons))
	}
	if cons[0].Type != ConstraintPK {
		t.Errorf("expected PK, got %c", cons[0].Type)
	}
	if cons[0].Name != "t_pkey" {
		t.Errorf("name: got %q, want %q", cons[0].Name, "t_pkey")
	}
}

// TestIndexUniqueOnHashRejected: hash's handler answers amcanunique false.
func TestIndexUniqueOnHashRejected(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "idx1", []string{"a"}, true, false)
	stmt.AccessMethod = "hash"
	err := c.DefineIndex(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestIndexUniqueOnBtreeOK(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "idx1", []string{"a"}, true, false)
	stmt.AccessMethod = "btree"
	err := c.DefineIndex(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIndexUniqueOnGistRejected(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "idx1", []string{"a"}, true, false)
	stmt.AccessMethod = "gist"
	err := c.DefineIndex(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestIndexUniqueOnGinRejected(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "idx1", []string{"a"}, true, false)
	stmt.AccessMethod = "gin"
	err := c.DefineIndex(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestIndexIncludeOnGinRejected(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "idx1", []string{"a"}, false, false)
	stmt.AccessMethod = "gin"
	stmt.IndexIncludingParams = &nodes.List{Items: []nodes.Node{
		&nodes.IndexElem{Name: "b"},
	}}
	err := c.DefineIndex(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestIndexIncludeOnBtreeOK(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "idx1", []string{"a"}, false, false)
	stmt.AccessMethod = "btree"
	stmt.IndexIncludingParams = &nodes.List{Items: []nodes.Node{
		&nodes.IndexElem{Name: "b"},
	}}
	err := c.DefineIndex(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIndexIncludeOnGistOK(t *testing.T) {
	c := New()
	// The key column is a point, which gist takes with no extension.
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "point", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "idx1", []string{"a"}, false, false)
	stmt.AccessMethod = "gist"
	stmt.IndexIncludingParams = &nodes.List{Items: []nodes.Node{
		&nodes.IndexElem{Name: "b"},
	}}
	err := c.DefineIndex(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIndexHashMultiColumnRejected(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "idx1", []string{"a", "b"}, false, false)
	stmt.AccessMethod = "hash"
	err := c.DefineIndex(stmt)
	assertCode(t, err, CodeFeatureNotSupported)
}

func TestIndexHashSingleColumnOK(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	stmt := makeIndexStmt("", "t", "idx1", []string{"a"}, false, false)
	stmt.AccessMethod = "hash"
	err := c.DefineIndex(stmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIndexOnViewRejected(t *testing.T) {
	c := New()
	createTestTable(t, c)
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	err := c.DefineIndex(makeIndexStmt("", "v", "vidx", []string{"id"}, false, false))
	assertCode(t, err, CodeWrongObjectType)
}

func TestIndexOnMatviewOK(t *testing.T) {
	c := New()
	createTestTable(t, c)

	// Create a matview.
	c.ExecCreateTableAs(&nodes.CreateTableAsStmt{
		Query: &nodes.SelectStmt{
			TargetList: &nodes.List{Items: []nodes.Node{
				&nodes.ResTarget{Val: &nodes.ColumnRef{Fields: &nodes.List{Items: []nodes.Node{&nodes.A_Star{}}}}},
			}},
			FromClause: &nodes.List{Items: []nodes.Node{
				&nodes.RangeVar{Relname: "t"},
			}},
		},
		Into: &nodes.IntoClause{
			Rel: &nodes.RangeVar{Relname: "mv"},
		},
		Objtype: nodes.OBJECT_MATVIEW,
	})

	err := c.DefineIndex(makeIndexStmt("", "mv", "mvidx", []string{"x"}, false, false))
	if err != nil {
		t.Fatal(err)
	}
}

func TestUniqueIndexPartitionedMissingKeyError(t *testing.T) {
	c := New()
	// Create partitioned table with partition key on 'b'.
	pt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "pt"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "range",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "b"},
			}},
		},
	}
	if err := c.DefineRelation(pt, 'r'); err != nil {
		t.Fatal(err)
	}
	// CREATE UNIQUE INDEX on only column 'a' — should fail because 'b' is partition key.
	idxStmt := &nodes.IndexStmt{
		Relation: &nodes.RangeVar{Relname: "pt"},
		Idxname:  "pt_a_idx",
		Unique:   true,
		IndexParams: &nodes.List{Items: []nodes.Node{
			&nodes.IndexElem{Name: "a"},
		}},
	}
	err := c.DefineIndex(idxStmt)
	assertCode(t, err, CodeFeatureNotSupported)
	if !strings.Contains(err.Error(), "partitioning columns") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestUniqueIndexPartitionedIncludesKeyOK(t *testing.T) {
	c := New()
	pt := &nodes.CreateStmt{
		Relation: &nodes.RangeVar{Relname: "pt"},
		TableElts: &nodes.List{Items: []nodes.Node{
			makeColumnDefNode(ColumnDef{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}}),
			makeColumnDefNode(ColumnDef{Name: "b", Type: TypeName{Name: "int4", TypeMod: -1}}),
		}},
		Partspec: &nodes.PartitionSpec{
			Strategy: "range",
			PartParams: &nodes.List{Items: []nodes.Node{
				&nodes.PartitionElem{Name: "b"},
			}},
		},
	}
	if err := c.DefineRelation(pt, 'r'); err != nil {
		t.Fatal(err)
	}
	// CREATE UNIQUE INDEX on (a, b) — includes partition key 'b', should succeed.
	idxStmt := &nodes.IndexStmt{
		Relation: &nodes.RangeVar{Relname: "pt"},
		Idxname:  "pt_ab_idx",
		Unique:   true,
		IndexParams: &nodes.List{Items: []nodes.Node{
			&nodes.IndexElem{Name: "a"},
			&nodes.IndexElem{Name: "b"},
		}},
	}
	err := c.DefineIndex(idxStmt)
	if err != nil {
		t.Fatal(err)
	}
}

// TestIndexMaxKeys tests the INDEX_MAX_KEYS limit.
func TestIndexMaxKeys(t *testing.T) {
	c := New()
	// Create table with 33 columns.
	var cols []ColumnDef
	var params []nodes.Node
	for i := 0; i < 33; i++ {
		name := string(rune('a'+i/26)) + string(rune('a'+i%26))
		cols = append(cols, ColumnDef{Name: name, Type: TypeName{Name: "int4", TypeMod: -1}})
		params = append(params, &nodes.IndexElem{Name: name})
	}
	stmt := makeCreateTableStmt("", "t", cols, nil, false)
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	idxStmt := &nodes.IndexStmt{
		Relation:    &nodes.RangeVar{Relname: "t"},
		IndexParams: &nodes.List{Items: params},
	}
	err := c.DefineIndex(idxStmt)
	assertErrorCode(t, err, CodeTooManyColumns)
}

// TestIndexMaxKeysOK tests that 32 columns is within the limit.
func TestIndexMaxKeysOK(t *testing.T) {
	c := New()
	var cols []ColumnDef
	var params []nodes.Node
	for i := 0; i < 32; i++ {
		name := string(rune('a'+i/26)) + string(rune('a'+i%26))
		cols = append(cols, ColumnDef{Name: name, Type: TypeName{Name: "int4", TypeMod: -1}})
		params = append(params, &nodes.IndexElem{Name: name})
	}
	stmt := makeCreateTableStmt("", "t", cols, nil, false)
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	idxStmt := &nodes.IndexStmt{
		Idxname:     "t_idx",
		Relation:    &nodes.RangeVar{Relname: "t"},
		IndexParams: &nodes.List{Items: params},
	}
	err := c.DefineIndex(idxStmt)
	if err != nil {
		t.Fatalf("expected no error for 32 columns, got: %v", err)
	}
}

// TestNullsNotDistinct tests that the NullsNotDistinct field is stored.
func TestNullsNotDistinct(t *testing.T) {
	c := New()
	stmt := makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	if err := c.DefineRelation(stmt, 'r'); err != nil {
		t.Fatal(err)
	}

	idxStmt := &nodes.IndexStmt{
		Idxname:            "t_idx",
		Relation:           &nodes.RangeVar{Relname: "t"},
		IndexParams:        &nodes.List{Items: []nodes.Node{&nodes.IndexElem{Name: "id"}}},
		Unique:             true,
		Nulls_not_distinct: true,
	}
	if err := c.DefineIndex(idxStmt); err != nil {
		t.Fatal(err)
	}

	schema := c.schemaByName["public"]
	idx := schema.Indexes["t_idx"]
	if idx == nil {
		t.Fatal("index not found")
	}
	if !idx.NullsNotDistinct {
		t.Error("expected NullsNotDistinct to be true")
	}
}
