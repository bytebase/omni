package catalog

import (
	"errors"
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

func makeCreateSchemaStmt(name string, ifNotExists bool) *nodes.CreateSchemaStmt {
	return &nodes.CreateSchemaStmt{
		Schemaname:  name,
		IfNotExists: ifNotExists,
	}
}

func TestCreateSchema(t *testing.T) {
	c := New()

	if err := c.CreateSchemaCommand(makeCreateSchemaStmt("myschema", false)); err != nil {
		t.Fatal(err)
	}
	if s := c.GetSchema("myschema"); s == nil {
		t.Fatal("schema not found after CREATE")
	}
}

func TestCreateSchemaDuplicate(t *testing.T) {
	c := New()

	c.CreateSchemaCommand(makeCreateSchemaStmt("dup", false))
	err := c.CreateSchemaCommand(makeCreateSchemaStmt("dup", false))
	assertErrorCode(t, err, CodeDuplicateSchema)
}

func TestCreateSchemaIfNotExists(t *testing.T) {
	c := New()

	c.CreateSchemaCommand(makeCreateSchemaStmt("dup", false))
	if err := c.CreateSchemaCommand(makeCreateSchemaStmt("dup", true)); err != nil {
		t.Fatalf("IF NOT EXISTS should not error, got: %v", err)
	}
}

// --- Table AST helpers ---

func makeTypeNameNode(tn TypeName) *nodes.TypeName {
	var items []nodes.Node
	if tn.Schema != "" {
		items = append(items, &nodes.String{Str: tn.Schema})
	}
	items = append(items, &nodes.String{Str: tn.Name})
	result := &nodes.TypeName{
		Names:   &nodes.List{Items: items},
		Typemod: tn.TypeMod,
	}
	if tn.IsArray {
		result.ArrayBounds = &nodes.List{Items: []nodes.Node{&nodes.Integer{Ival: -1}}}
	}
	return result
}

// ColumnDef is a column of a table a test creates.
type ColumnDef struct {
	Name string
	Type TypeName
}

func makeStringListNode(ss []string) *nodes.List {
	if len(ss) == 0 {
		return nil
	}
	items := make([]nodes.Node, len(ss))
	for i, s := range ss {
		items[i] = &nodes.String{Str: s}
	}
	return &nodes.List{Items: items}
}

func makeCreateTableStmt(schema, name string, cols []ColumnDef, ifNotExists bool) *nodes.CreateStmt {
	stmt := &nodes.CreateStmt{
		Relation:    &nodes.RangeVar{Schemaname: schema, Relname: name},
		TableElts:   &nodes.List{},
		IfNotExists: ifNotExists,
	}
	for _, cd := range cols {
		stmt.TableElts.Items = append(stmt.TableElts.Items, &nodes.ColumnDef{Colname: cd.Name, TypeName: makeTypeNameNode(cd.Type)})
	}
	return stmt
}

// assertErrorCode checks that the error is a catalog.Error with the expected code.
func assertErrorCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with code %s, got nil", code)
	}
	var catErr *Error
	if !errors.As(err, &catErr) {
		t.Fatalf("expected *catalog.Error, got %T: %v", err, err)
	}
	if catErr.Code != code {
		t.Errorf("error code: got %s, want %s (msg: %s)", catErr.Code, code, catErr.Message)
	}
}

func TestCreateSchemaReservedPrefix(t *testing.T) {
	c := New()
	err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "pg_test"})
	assertErrorCode(t, err, CodeReservedName)
}

func TestCreateSchemaPgCatalog(t *testing.T) {
	c := New()
	err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "pg_catalog"})
	assertErrorCode(t, err, CodeReservedName)
}

func TestCreateSchemaNormalName(t *testing.T) {
	c := New()
	err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "my_schema"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateSchemaPgPrefixLong(t *testing.T) {
	c := New()
	err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "pg_temp_123"})
	assertErrorCode(t, err, CodeReservedName)
}
