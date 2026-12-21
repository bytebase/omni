package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// makeCommentStmtTable builds a COMMENT ON TABLE/VIEW statement.
func makeCommentStmtTable(objtype nodes.ObjectType, schema, name string, comment *string) *nodes.CommentStmt {
	stmt := &nodes.CommentStmt{
		Objtype: objtype,
		Object:  makeQualNameList(schema, name),
	}
	if comment != nil {
		stmt.Comment = *comment
	}
	return stmt
}

// makeCommentStmtColumn builds a COMMENT ON COLUMN statement.
func makeCommentStmtColumn(schema, table, column string, comment *string) *nodes.CommentStmt {
	var items []nodes.Node
	if schema != "" {
		items = append(items, &nodes.String{Str: schema})
	}
	items = append(items, &nodes.String{Str: table})
	items = append(items, &nodes.String{Str: column})
	stmt := &nodes.CommentStmt{
		Objtype: nodes.OBJECT_COLUMN,
		Object:  &nodes.List{Items: items},
	}
	if comment != nil {
		stmt.Comment = *comment
	}
	return stmt
}

// makeCommentStmtSchema builds a COMMENT ON SCHEMA statement.
func makeCommentStmtSchema(name string, comment *string) *nodes.CommentStmt {
	stmt := &nodes.CommentStmt{
		Objtype: nodes.OBJECT_SCHEMA,
		Object:  &nodes.String{Str: name},
	}
	if comment != nil {
		stmt.Comment = *comment
	}
	return stmt
}

// makeCommentStmtExtension builds a COMMENT ON EXTENSION statement.
// EXTENSION uses the upstream gram.y `object_type_name name` shape (single ColId),
// so Object is a *nodes.String, not a *nodes.List.
func makeCommentStmtExtension(name string, comment *string) *nodes.CommentStmt {
	stmt := &nodes.CommentStmt{
		Objtype: nodes.OBJECT_EXTENSION,
		Object:  &nodes.String{Str: name},
	}
	if comment != nil {
		stmt.Comment = *comment
	}
	return stmt
}

// makeCommentStmtIndex builds a COMMENT ON INDEX statement.
func makeCommentStmtIndex(schema, name string, comment *string) *nodes.CommentStmt {
	return makeCommentStmtTable(nodes.OBJECT_INDEX, schema, name, comment)
}

// makeCommentStmtSequence builds a COMMENT ON SEQUENCE statement.
func makeCommentStmtSequence(schema, name string, comment *string) *nodes.CommentStmt {
	return makeCommentStmtTable(nodes.OBJECT_SEQUENCE, schema, name, comment)
}

// makeCommentStmtType builds a COMMENT ON TYPE statement.
func makeCommentStmtType(schema, name string, comment *string) *nodes.CommentStmt {
	return makeCommentStmtTable(nodes.OBJECT_TYPE, schema, name, comment)
}

// makeCommentStmtFunction builds a COMMENT ON FUNCTION statement.
func makeCommentStmtFunction(schema, name string, argTypes []TypeName, comment *string) *nodes.CommentStmt {
	var nameItems []nodes.Node
	if schema != "" {
		nameItems = append(nameItems, &nodes.String{Str: schema})
	}
	nameItems = append(nameItems, &nodes.String{Str: name})
	owa := &nodes.ObjectWithArgs{Objname: &nodes.List{Items: nameItems}}
	if len(argTypes) > 0 {
		var args []nodes.Node
		for _, at := range argTypes {
			args = append(args, makeTypeNameNode(at))
		}
		owa.Objargs = &nodes.List{Items: args}
	} else {
		owa.ArgsUnspecified = true
	}
	stmt := &nodes.CommentStmt{
		Objtype: nodes.OBJECT_FUNCTION,
		Object:  owa,
	}
	if comment != nil {
		stmt.Comment = *comment
	}
	return stmt
}

// makeCommentStmtTrigger builds a COMMENT ON TRIGGER statement.
func makeCommentStmtTrigger(schema, table, name string, comment *string) *nodes.CommentStmt {
	var items []nodes.Node
	if schema != "" {
		items = append(items, &nodes.String{Str: schema})
	}
	items = append(items, &nodes.String{Str: table})
	items = append(items, &nodes.String{Str: name})
	stmt := &nodes.CommentStmt{
		Objtype: nodes.OBJECT_TRIGGER,
		Object:  &nodes.List{Items: items},
	}
	if comment != nil {
		stmt.Comment = *comment
	}
	return stmt
}

func makeQualNameList(schema, name string) *nodes.List {
	var items []nodes.Node
	if schema != "" {
		items = append(items, &nodes.String{Str: schema})
	}
	items = append(items, &nodes.String{Str: name})
	return &nodes.List{Items: items}
}

func TestCommentOnTable(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	comment := "my table"
	err := c.CommentObject(makeCommentStmtTable(nodes.OBJECT_TABLE, "", "t", &comment))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	got, ok := c.GetComment('r', rel.OID, 0)
	if !ok || got != "my table" {
		t.Errorf("comment: got %q, ok=%v", got, ok)
	}
}

func TestCommentOnColumn(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "a", Type: TypeName{Name: "int4", TypeMod: -1}},
		{Name: "b", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')

	comment := "second col"
	err := c.CommentObject(makeCommentStmtColumn("", "t", "b", &comment))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	got, ok := c.GetComment('r', rel.OID, 2)
	if !ok || got != "second col" {
		t.Errorf("comment: got %q, ok=%v", got, ok)
	}
}

func TestCommentOnSchema(t *testing.T) {
	c := New()
	comment := "the public schema"
	err := c.CommentObject(makeCommentStmtSchema("public", &comment))
	if err != nil {
		t.Fatal(err)
	}

	got, ok := c.GetComment('n', PublicNamespace, 0)
	if !ok || got != "the public schema" {
		t.Errorf("comment: got %q, ok=%v", got, ok)
	}
}

// TestCommentOnExtension is the catalog-side regression for COMMENT ON EXTENSION.
// pgddl does not track extensions, so the catalog no-ops the comment — what we
// are guarding here is that OBJECT_EXTENSION stays in the no-op switch arm in
// CommentObject and does not start erroring out. The parser-side regression
// (LoadSDL/LoadSQL accepting the syntax) lives in sdl_test.go and
// sdl_integration_test.go.
func TestCommentOnExtension(t *testing.T) {
	c := New()
	comment := "track planning and execution statistics of all SQL statements executed"
	if err := c.CommentObject(makeCommentStmtExtension("pg_stat_statements", &comment)); err != nil {
		t.Fatalf("CommentObject(EXTENSION): %v", err)
	}

	// Removing the comment (nil) should also be a no-op error-wise.
	if err := c.CommentObject(makeCommentStmtExtension("pg_stat_statements", nil)); err != nil {
		t.Fatalf("CommentObject(EXTENSION, remove): %v", err)
	}
}

func TestCommentOnIndex(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')
	c.DefineIndex(makeIndexStmt("", "t", "t_x_idx", []string{"x"}, false, false))

	comment := "my index"
	err := c.CommentObject(makeCommentStmtIndex("", "t_x_idx", &comment))
	if err != nil {
		t.Fatal(err)
	}

	schema := c.GetSchema("public")
	idx := schema.Indexes["t_x_idx"]
	got, ok := c.GetComment('i', idx.OID, 0)
	if !ok || got != "my index" {
		t.Errorf("comment: got %q, ok=%v", got, ok)
	}
}

func TestCommentOnSequence(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))

	comment := "my seq"
	err := c.CommentObject(makeCommentStmtSequence("", "s", &comment))
	if err != nil {
		t.Fatal(err)
	}

	seq, _ := c.findSequence("", "s")
	got, ok := c.GetComment('s', seq.OID, 0)
	if !ok || got != "my seq" {
		t.Errorf("comment: got %q, ok=%v", got, ok)
	}
}

func TestCommentOnFunction(t *testing.T) {
	c := New()
	c.CreateFunctionStmt(makeCreateFuncStmt("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}},
		TypeName{Name: "int4", TypeMod: -1},
		"sql", "SELECT $1", false))

	comment := "my func"
	err := c.CommentObject(makeCommentStmtFunction("", "f",
		[]TypeName{{Name: "int4", TypeMod: -1}}, &comment))
	if err != nil {
		t.Fatal(err)
	}
}

func TestCommentOnType(t *testing.T) {
	c := New()
	c.DefineEnum(makeCreateEnumStmt("", "mood", []string{"happy"}))

	comment := "feelings"
	err := c.CommentObject(makeCommentStmtType("", "mood", &comment))
	if err != nil {
		t.Fatal(err)
	}

	oid, _, _ := c.ResolveType(TypeName{Name: "mood", TypeMod: -1})
	got, ok := c.GetComment('t', oid, 0)
	if !ok || got != "feelings" {
		t.Errorf("comment: got %q, ok=%v", got, ok)
	}
}

func TestCommentRemove(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')

	comment := "temporary"
	c.CommentObject(makeCommentStmtTable(nodes.OBJECT_TABLE, "", "t", &comment))

	// Remove comment by passing nil (empty string in CommentStmt).
	err := c.CommentObject(makeCommentStmtTable(nodes.OBJECT_TABLE, "", "t", nil))
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	_, ok := c.GetComment('r', rel.OID, 0)
	if ok {
		t.Error("comment should be removed")
	}
}

func TestCommentNonexistentTarget(t *testing.T) {
	c := New()
	comment := "nope"
	err := c.CommentObject(makeCommentStmtTable(nodes.OBJECT_TABLE, "", "nope", &comment))
	assertCode(t, err, CodeUndefinedTable)
}

func TestCommentOnView(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	comment := "my view"
	err := c.CommentObject(makeCommentStmtTable(nodes.OBJECT_VIEW, "", "v", &comment))
	if err != nil {
		t.Fatal(err)
	}
}

func TestCommentCleanedOnDropTable(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	// Add comments on table and column.
	tblComment := "the table"
	c.CommentObject(makeCommentStmtTable(nodes.OBJECT_TABLE, "", "t", &tblComment))
	colComment := "the column"
	c.CommentObject(makeCommentStmtColumn("", "t", "x", &colComment))

	c.RemoveRelations(makeDropTableStmt("", "t", false, false))

	if len(c.comments) != 0 {
		t.Errorf("comments should be empty after drop, got %d", len(c.comments))
	}
}

func TestCommentCleanedOnDropSchema(t *testing.T) {
	c := New()
	c.CreateSchemaCommand(makeCreateSchemaStmt("s", false))

	comment := "my schema"
	c.CommentObject(makeCommentStmtSchema("s", &comment))

	c.RemoveSchemas(makeDropSchemaStmt("s", false, false))

	if len(c.comments) != 0 {
		t.Errorf("comments should be empty after drop, got %d", len(c.comments))
	}
}

func TestCommentOnTrigger(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{{Name: "x", Type: TypeName{Name: "int4", TypeMod: -1}}}, nil, false), 'r')
	c.CreateFunctionStmt(makeCreateFuncStmt("", "trig_fn",
		nil, TypeName{Name: "trigger", TypeMod: -1},
		"plpgsql", "BEGIN RETURN NEW; END;", false))
	c.CreateTriggerStmt(makeCreateTrigStmt("", "t", "my_trig", TriggerBefore, TriggerEventInsert, false, "", "trig_fn"))

	comment := "my trigger"
	err := c.CommentObject(makeCommentStmtTrigger("", "t", "my_trig", &comment))
	if err != nil {
		t.Fatal(err)
	}
}

func TestCommentOnMatview(t *testing.T) {
	c := New()

	// Create a matview via DefineRelation with relkind='m'.
	stmt := makeCreateTableStmt("", "mv_c", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	c.DefineRelation(stmt, 'm')

	// Comment on MATERIALIZED VIEW.
	err := c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_MATVIEW,
		Object:  &nodes.List{Items: []nodes.Node{&nodes.String{Str: "mv_c"}}},
		Comment: "my matview",
	})
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "mv_c")
	comment, ok := c.GetComment('r', rel.OID, 0)
	if !ok || comment != "my matview" {
		t.Errorf("comment: got %q, want %q", comment, "my matview")
	}
}

func TestCommentOnForeignTable(t *testing.T) {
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
			Relation: &nodes.RangeVar{Relname: "ft_c"},
			TableElts: &nodes.List{Items: []nodes.Node{
				makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
			}},
		},
		Servername: "srv",
	}); err != nil {
		t.Fatal(err)
	}

	err := c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_FOREIGN_TABLE,
		Object:  &nodes.List{Items: []nodes.Node{&nodes.String{Str: "ft_c"}}},
		Comment: "my foreign table",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCommentOnConstraint(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "cc_t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, []ConstraintDef{
		{Name: "cc_t_pk", Type: ConstraintPK, Columns: []string{"id"}},
	}, false), 'r')

	err := c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_TABCONSTRAINT,
		Object: &nodes.List{Items: []nodes.Node{
			&nodes.String{Str: "cc_t"},
			&nodes.String{Str: "cc_t_pk"},
		}},
		Comment: "pk constraint",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCommentOnPolicy(t *testing.T) {
	c := New()

	c.DefineRelation(makeCreateTableStmt("", "cp_t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	c.CreatePolicy(&nodes.CreatePolicyStmt{
		PolicyName: "cp_pol",
		Table:      &nodes.RangeVar{Relname: "cp_t"},
		CmdName:    "all",
		Permissive: true,
	})

	err := c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_POLICY,
		Object: &nodes.List{Items: []nodes.Node{
			&nodes.String{Str: "cp_t"},
			&nodes.String{Str: "cp_pol"},
		}},
		Comment: "my policy",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCommentOnColumnRelkindValidation(t *testing.T) {
	c := New()

	// Comment on a column of a regular table — should work.
	c.DefineRelation(makeCreateTableStmt("", "cr_t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_COLUMN,
		Object: &nodes.List{Items: []nodes.Node{
			&nodes.String{Str: "cr_t"},
			&nodes.String{Str: "id"},
		}},
		Comment: "col comment",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCommentOnMatviewWrongType(t *testing.T) {
	c := New()

	// Create a regular table, then try COMMENT ON MATERIALIZED VIEW — should fail.
	c.DefineRelation(makeCreateTableStmt("", "not_mv", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')

	err := c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_MATVIEW,
		Object:  &nodes.List{Items: []nodes.Node{&nodes.String{Str: "not_mv"}}},
		Comment: "not a matview",
	})
	assertErrorCode(t, err, CodeWrongObjectType)
}

func TestCommentOnDomainConstraint(t *testing.T) {
	c := New()
	// Create a domain with a CHECK constraint.
	err := c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "posint"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
		Constraints: &nodes.List{Items: []nodes.Node{
			&nodes.Constraint{
				Contype: nodes.CONSTR_CHECK,
				Conname: "posint_check",
				RawExpr: &nodes.A_Const{Val: &nodes.String{Str: "VALUE > 0"}},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// COMMENT ON CONSTRAINT posint_check ON DOMAIN posint
	err = c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_DOMCONSTRAINT,
		Object: &nodes.List{Items: []nodes.Node{
			&nodes.String{Str: "posint"},
			&nodes.String{Str: "posint_check"},
		}},
		Comment: "this is a domain constraint comment",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCommentOnDomainConstraintNotFound(t *testing.T) {
	c := New()
	c.DefineDomain(&nodes.CreateDomainStmt{
		Domainname: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "posint"}}},
		Typname:    makeTypeNameNode(TypeName{Name: "int4", TypeMod: -1}),
	})

	err := c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_DOMCONSTRAINT,
		Object: &nodes.List{Items: []nodes.Node{
			&nodes.String{Str: "posint"},
			&nodes.String{Str: "no_such_constraint"},
		}},
		Comment: "comment",
	})
	assertCode(t, err, CodeUndefinedObject)
}

func TestCommentOnDomainConstraintNotDomain(t *testing.T) {
	c := New()
	// Create an enum type (not a domain).
	c.DefineEnum(&nodes.CreateEnumStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "color"}}},
		Vals:     &nodes.List{Items: []nodes.Node{&nodes.String{Str: "red"}}},
	})

	err := c.CommentObject(&nodes.CommentStmt{
		Objtype: nodes.OBJECT_DOMCONSTRAINT,
		Object: &nodes.List{Items: []nodes.Node{
			&nodes.String{Str: "color"},
			&nodes.String{Str: "some_constraint"},
		}},
		Comment: "comment",
	})
	assertCode(t, err, CodeWrongObjectType)
}

// TestCommentOnProcedure tests COMMENT ON PROCEDURE.
func TestCommentOnProcedure(t *testing.T) {
	c := New()
	// Create a procedure.
	stmt := parseOne(t, "CREATE PROCEDURE test_proc() LANGUAGE plpgsql AS $$ BEGIN NULL; END $$")
	if err := c.ProcessUtility(stmt); err != nil {
		t.Fatalf("setup: %v", err)
	}

	// Comment on it.
	stmt = parseOne(t, "COMMENT ON PROCEDURE test_proc() IS 'test comment'")
	if err := c.ProcessUtility(stmt); err != nil {
		t.Fatalf("COMMENT ON PROCEDURE failed: %v", err)
	}
}

// TestCommentNoOpTypes tests COMMENT ON for no-op object types.
func TestCommentNoOpTypes(t *testing.T) {
	c := New()
	noOpComments := []struct {
		name string
		sql  string
	}{
		{"Collation", "COMMENT ON COLLATION \"C\" IS 'test'"},
		{"Conversion", "COMMENT ON CONVERSION test_conv IS 'test'"},
		{"Database", "COMMENT ON DATABASE test_db IS 'test'"},
		{"Tablespace", "COMMENT ON TABLESPACE pg_default IS 'test'"},
		{"TextSearchConfig", "COMMENT ON TEXT SEARCH CONFIGURATION english IS 'test'"},
		{"TextSearchDict", "COMMENT ON TEXT SEARCH DICTIONARY english_stem IS 'test'"},
		{"TextSearchTemplate", "COMMENT ON TEXT SEARCH TEMPLATE simple IS 'test'"},
	}

	for _, tc := range noOpComments {
		t.Run(tc.name, func(t *testing.T) {
			stmt := parseOne(t, tc.sql)
			err := c.ProcessUtility(stmt)
			if err != nil {
				t.Errorf("expected no error for %s, got: %v", tc.name, err)
			}
		})
	}
}

// TestCommentOnMissingCatalogObject: the catalog keeps no comment on a
// wrapper, a server or a role, but the one named must exist, as on
// PostgreSQL (42704 on 12.22 and 18.7); one created first takes it.
func TestCommentOnMissingCatalogObject(t *testing.T) {
	for _, sql := range []string{
		"COMMENT ON FOREIGN DATA WRAPPER test_fdw IS 'test'",
		"COMMENT ON SERVER test_srv IS 'test'",
		"COMMENT ON ROLE test_role IS 'test'",
	} {
		assertCode(t, New().ProcessUtility(parseOne(t, sql)), CodeUndefinedObject)
	}
	c := New()
	for _, sql := range []string{
		"CREATE FOREIGN DATA WRAPPER test_fdw",
		"CREATE SERVER test_srv FOREIGN DATA WRAPPER test_fdw",
		"CREATE ROLE test_role",
		"COMMENT ON FOREIGN DATA WRAPPER test_fdw IS 'test'",
		"COMMENT ON SERVER test_srv IS 'test'",
		"COMMENT ON ROLE test_role IS 'test'",
	} {
		if err := c.ProcessUtility(parseOne(t, sql)); err != nil {
			t.Errorf("%s: %v", sql, err)
		}
	}
}
