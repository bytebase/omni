package catalog

import (
	"fmt"
	"math"
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// ---------------------------------------------------------------------------
// Test helpers for sequence statements
// ---------------------------------------------------------------------------

func makeCreateSeqStmt(schema, name string, ifNotExists bool, opts ...*nodes.DefElem) *nodes.CreateSeqStmt {
	stmt := &nodes.CreateSeqStmt{
		Sequence:    &nodes.RangeVar{Schemaname: schema, Relname: name},
		IfNotExists: ifNotExists,
	}
	if len(opts) > 0 {
		items := make([]nodes.Node, len(opts))
		for i, o := range opts {
			items[i] = o
		}
		stmt.Options = &nodes.List{Items: items}
	}
	return stmt
}

func seqOptInt(name string, val int64) *nodes.DefElem {
	return &nodes.DefElem{Defname: name, Arg: &nodes.Integer{Ival: val}}
}

// seqOptType is AS typeName, the SQL-standard integer names written as
// the grammar writes them.
func seqOptType(typeName string) *nodes.DefElem {
	names := &nodes.List{Items: []nodes.Node{&nodes.String{Str: typeName}}}
	if internal, ok := map[string]string{"smallint": "int2", "integer": "int4", "bigint": "int8"}[typeName]; ok {
		names = qualifiedNameList("pg_catalog", internal)
	}
	return &nodes.DefElem{Defname: "as", Arg: &nodes.TypeName{Names: names}}
}

func seqOptCycle() *nodes.DefElem {
	return &nodes.DefElem{Defname: "cycle", Arg: &nodes.Boolean{Boolval: true}}
}

func seqOptOwnedBy(ref string) *nodes.DefElem {
	parts := strings.SplitN(ref, ".", 2)
	items := make([]nodes.Node, len(parts))
	for i, p := range parts {
		items[i] = &nodes.String{Str: p}
	}
	return &nodes.DefElem{Defname: "owned_by", Arg: &nodes.List{Items: items}}
}

func makeAlterSeqStmt(schema, name string, opts ...*nodes.DefElem) *nodes.AlterSeqStmt {
	stmt := &nodes.AlterSeqStmt{
		Sequence: &nodes.RangeVar{Schemaname: schema, Relname: name},
	}
	if len(opts) > 0 {
		items := make([]nodes.Node, len(opts))
		for i, o := range opts {
			items[i] = o
		}
		stmt.Options = &nodes.List{Items: items}
	}
	return stmt
}

func makeDropSeqStmt(schema, name string, ifExists, cascade bool) *nodes.DropStmt {
	behavior := int(nodes.DROP_RESTRICT)
	if cascade {
		behavior = int(nodes.DROP_CASCADE)
	}
	var items []nodes.Node
	if schema != "" {
		items = []nodes.Node{&nodes.String{Str: schema}, &nodes.String{Str: name}}
	} else {
		items = []nodes.Node{&nodes.String{Str: name}}
	}
	return &nodes.DropStmt{
		Objects:    &nodes.List{Items: []nodes.Node{&nodes.List{Items: items}}},
		RemoveType: int(nodes.OBJECT_SEQUENCE),
		Behavior:   behavior,
		Missing_ok: ifExists,
	}
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestCreateSequenceBasic(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "my_seq", false))
	if err != nil {
		t.Fatal(err)
	}

	seq, err := c.findSequence("", "my_seq")
	if err != nil {
		t.Fatal(err)
	}
	if seq.TypeOID != INT8OID {
		t.Errorf("type: got %d, want %d", seq.TypeOID, INT8OID)
	}
	if seq.Increment != 1 {
		t.Errorf("increment: got %d, want 1", seq.Increment)
	}
	if seq.MinValue != 1 {
		t.Errorf("min: got %d, want 1", seq.MinValue)
	}
	if seq.MaxValue != math.MaxInt64 {
		t.Errorf("max: got %d, want MaxInt64", seq.MaxValue)
	}
	if seq.Start != 1 {
		t.Errorf("start: got %d, want 1", seq.Start)
	}
	if seq.CacheValue != 1 {
		t.Errorf("cache: got %d, want 1", seq.CacheValue)
	}
}

func TestCreateSequenceSmallint(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false, seqOptType("smallint")))
	if err != nil {
		t.Fatal(err)
	}
	seq, _ := c.findSequence("", "s")
	if seq.TypeOID != INT2OID {
		t.Errorf("type: got %d, want %d", seq.TypeOID, INT2OID)
	}
	if seq.MaxValue != math.MaxInt16 {
		t.Errorf("max: got %d, want %d", seq.MaxValue, math.MaxInt16)
	}
}

func TestCreateSequenceInteger(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false, seqOptType("integer")))
	if err != nil {
		t.Fatal(err)
	}
	seq, _ := c.findSequence("", "s")
	if seq.TypeOID != INT4OID {
		t.Errorf("type: got %d, want %d", seq.TypeOID, INT4OID)
	}
	if seq.MaxValue != math.MaxInt32 {
		t.Errorf("max: got %d, want %d", seq.MaxValue, math.MaxInt32)
	}
}

func TestCreateSequenceDescending(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false, seqOptInt("increment", -1)))
	if err != nil {
		t.Fatal(err)
	}
	seq, _ := c.findSequence("", "s")
	if seq.MinValue != math.MinInt64 {
		t.Errorf("min: got %d, want MinInt64", seq.MinValue)
	}
	if seq.MaxValue != -1 {
		t.Errorf("max: got %d, want -1", seq.MaxValue)
	}
	if seq.Start != -1 {
		t.Errorf("start: got %d, want -1", seq.Start)
	}
}

func TestCreateSequenceDuplicate(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false))
	assertCode(t, err, CodeDuplicateTable)
}

func TestCreateSequenceIfNotExists(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))
	err := c.DefineSequence(makeCreateSeqStmt("", "s", true))
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateSequenceZeroIncrement(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false, seqOptInt("increment", 0)))
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestDropSequence(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))
	err := c.RemoveObjects(makeDropSeqStmt("", "s", false, false))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.findSequence("", "s")
	assertCode(t, err, CodeUndefinedTable)
}

func TestDropSequenceIfExists(t *testing.T) {
	c := New()
	err := c.RemoveObjects(makeDropSeqStmt("", "nope", true, false))
	if err != nil {
		t.Fatal(err)
	}
}

func TestDropSequenceNonexistent(t *testing.T) {
	c := New()
	err := c.RemoveObjects(makeDropSeqStmt("", "nope", false, false))
	assertCode(t, err, CodeUndefinedTable)
}

func TestAlterSequence(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))

	err := c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		seqOptInt("increment", 5),
		seqOptCycle(),
	))
	if err != nil {
		t.Fatal(err)
	}

	seq, _ := c.findSequence("", "s")
	if seq.Increment != 5 {
		t.Errorf("increment: got %d, want 5", seq.Increment)
	}
	if !seq.Cycle {
		t.Error("cycle should be true")
	}
}

func TestSerialColumn(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", IsSerial: 4},
		{Name: "name", Type: TypeName{Name: "text", TypeMod: -1}},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel == nil {
		t.Fatal("table not found")
	}

	// Column should be int4, NOT NULL, with default.
	idCol := rel.Columns[0]
	if idCol.TypeOID != INT4OID {
		t.Errorf("type: got %d, want %d", idCol.TypeOID, INT4OID)
	}
	if !idCol.NotNull {
		t.Error("serial column should be NOT NULL")
	}
	if !idCol.HasDefault {
		t.Error("serial column should have default")
	}

	// Sequence should exist.
	seq, err := c.findSequence("", "t_id_seq")
	if err != nil {
		t.Fatal(err)
	}
	if seq.TypeOID != INT4OID {
		t.Errorf("seq type: got %d, want %d", seq.TypeOID, INT4OID)
	}
	if seq.OwnerRelOID != rel.OID {
		t.Error("sequence should be owned by the table")
	}
}

func TestBigserialColumn(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", IsSerial: 8},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.Columns[0].TypeOID != INT8OID {
		t.Errorf("type: got %d, want %d", rel.Columns[0].TypeOID, INT8OID)
	}

	seq, err := c.findSequence("", "t_id_seq")
	if err != nil {
		t.Fatal(err)
	}
	if seq.TypeOID != INT8OID {
		t.Errorf("seq type: got %d, want %d", seq.TypeOID, INT8OID)
	}
}

func TestSmallserialColumn(t *testing.T) {
	c := New()
	err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", IsSerial: 2},
	}, nil, false), 'r')
	if err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "t")
	if rel.Columns[0].TypeOID != INT2OID {
		t.Errorf("type: got %d, want %d", rel.Columns[0].TypeOID, INT2OID)
	}
}

func TestDropTableCascadeDropsOwnedSequence(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", IsSerial: 4},
	}, nil, false), 'r')
	err := c.RemoveRelations(makeDropTableStmt("", "t", false, true))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.findSequence("", "t_id_seq")
	assertCode(t, err, CodeUndefinedTable)
}

func TestSequenceConflictsWithRelation(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	err := c.DefineSequence(makeCreateSeqStmt("", "t", false))
	assertCode(t, err, CodeDuplicateTable)
}

func TestSequenceOwnedBy(t *testing.T) {
	c := New()
	c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r')
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false, seqOptOwnedBy("t.id")))
	if err != nil {
		t.Fatal(err)
	}

	seq, _ := c.findSequence("", "s")
	rel := c.GetRelation("", "t")
	if seq.OwnerRelOID != rel.OID {
		t.Error("sequence should be owned by the table")
	}
}

func assertCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with code %s, got nil", code)
	}
	pgErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T: %v", err, err)
	}
	if pgErr.Code != code {
		t.Errorf("code: got %s, want %s (msg: %s)", pgErr.Code, code, pgErr.Message)
	}
}

func TestSequenceCacheZeroError(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		&nodes.DefElem{Defname: "cache", Arg: &nodes.Integer{Ival: 0}},
	))
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestSequenceCacheNegativeError(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		&nodes.DefElem{Defname: "cache", Arg: &nodes.Integer{Ival: -1}},
	))
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestAlterSequenceRestart(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))

	err := c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		&nodes.DefElem{Defname: "restart", Arg: &nodes.Integer{Ival: 42}},
	))
	if err != nil {
		t.Fatal(err)
	}

	// RESTART moves the current value only, as PostgreSQL's seqstart shows.
	seq, _ := c.findSequence("", "s")
	if seq.Start != 1 {
		t.Errorf("sequence start: got %d, want 1", seq.Start)
	}

	err = c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		&nodes.DefElem{Defname: "restart", Arg: &nodes.Integer{Ival: 0}},
	))
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestAlterSequenceCacheZeroError(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))

	err := c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		&nodes.DefElem{Defname: "cache", Arg: &nodes.Integer{Ival: 0}},
	))
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestSequenceSmallintMaxOutOfRange(t *testing.T) {
	c := New()
	// AS smallint with MAXVALUE beyond int16 range.
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptStr("as", "smallint"),
		seqOptInt("maxvalue", math.MaxInt32),
	))
	assertErrorCode(t, err, CodeInvalidParameterValue)
}

func TestSequenceSmallintMinOutOfRange(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptStr("as", "smallint"),
		seqOptInt("minvalue", math.MinInt32),
	))
	assertErrorCode(t, err, CodeInvalidParameterValue)
}

func TestSequenceIntegerMaxOutOfRange(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptStr("as", "integer"),
		seqOptInt("maxvalue", math.MaxInt64),
	))
	assertErrorCode(t, err, CodeInvalidParameterValue)
}

func TestSequenceBigintMaxOK(t *testing.T) {
	c := New()
	// Bigint allows full range — no error.
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptStr("as", "bigint"),
		seqOptInt("maxvalue", math.MaxInt64),
	))
	if err != nil {
		t.Fatal(err)
	}
}

func TestSequenceSmallintBoundsOK(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptStr("as", "smallint"),
		seqOptInt("minvalue", 1),
		seqOptInt("maxvalue", 100),
	))
	if err != nil {
		t.Fatal(err)
	}
}

func TestAlterSequenceBoundsOutOfRange(t *testing.T) {
	c := New()
	// Create smallint sequence first.
	c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptStr("as", "smallint"),
	))
	// Try to set maxvalue beyond range.
	err := c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		seqOptInt("maxvalue", math.MaxInt32),
	))
	assertErrorCode(t, err, CodeInvalidParameterValue)
}

func TestAlterSequenceMinGteMax(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))
	err := c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		seqOptInt("minvalue", 100),
		seqOptInt("maxvalue", 50),
	))
	assertErrorCode(t, err, CodeInvalidParameterValue)
}

func seqOptStr(name, val string) *nodes.DefElem {
	return &nodes.DefElem{Defname: name, Arg: &nodes.String{Str: val}}
}

func TestSeqDuplicateIncrementRejected(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptInt("increment", 1),
		seqOptInt("increment", 2),
	))
	assertCode(t, err, CodeSyntaxError)
}

func TestSeqDuplicateMaxvalueRejected(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptInt("maxvalue", 100),
		seqOptInt("maxvalue", 200),
	))
	assertCode(t, err, CodeSyntaxError)
}

func TestSeqDuplicateMinvalueRejected(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptInt("minvalue", 1),
		seqOptInt("minvalue", 2),
	))
	assertCode(t, err, CodeSyntaxError)
}

func TestSeqDuplicateCacheRejected(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptInt("cache", 1),
		seqOptInt("cache", 2),
	))
	assertCode(t, err, CodeSyntaxError)
}

func TestSeqDuplicateStartRejected(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptInt("start", 1),
		seqOptInt("start", 2),
	))
	assertCode(t, err, CodeSyntaxError)
}

func TestSeqDuplicateAsRejected(t *testing.T) {
	c := New()
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptStr("as", "smallint"),
		seqOptStr("as", "integer"),
	))
	assertCode(t, err, CodeSyntaxError)
}

func TestAlterSeqDuplicateOptionRejected(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))

	err := c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		seqOptInt("increment", 1),
		seqOptInt("increment", 2),
	))
	assertCode(t, err, CodeSyntaxError)
}

func TestAlterSeqRestartDuplicate(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false))

	err := c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		seqOptInt("restart", 1),
		seqOptInt("restart", 2),
	))
	assertCode(t, err, CodeSyntaxError)
}

func TestAlterSeqStartOutOfRange(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptInt("minvalue", 1),
		seqOptInt("maxvalue", 100),
	))

	// Set start beyond maxvalue.
	err := c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		seqOptInt("start", 200),
	))
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestAlterSeqRestartOutOfRange(t *testing.T) {
	c := New()
	c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptInt("minvalue", 1),
		seqOptInt("maxvalue", 100),
	))

	// Restart beyond maxvalue.
	err := c.AlterSequenceStmt(makeAlterSeqStmt("", "s",
		seqOptInt("restart", 200),
	))
	assertCode(t, err, CodeInvalidParameterValue)
}

func TestSeqOwnedByViewAllowed(t *testing.T) {
	c := New()
	createTestTable(t, c)
	c.DefineView(makeViewStmt("", "v",
		&SelectStmt{
			From:       []*FromItem{{Kind: FromTable, Table: "t"}},
			TargetList: []*ResTarget{{Val: &Expr{Kind: ExprStar}}},
		}, nil))

	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptOwnedBy("v.x"),
	))
	// Views can own sequences (PG allows this).
	if err != nil {
		t.Fatal(err)
	}
}

func TestSeqOwnedByTableOK(t *testing.T) {
	c := New()
	createTestTable(t, c)
	err := c.DefineSequence(makeCreateSeqStmt("", "s", false,
		seqOptOwnedBy("t.x"),
	))
	if err != nil {
		t.Fatal(err)
	}
}

func TestSequenceOwnedByDifferentSchemaError(t *testing.T) {
	c := New()
	// Create schema s1.
	c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: "s1"})

	// Create table in s1 (so lookup succeeds).
	tblStmt := makeCreateTableStmt("s1", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false)
	if err := c.DefineRelation(tblStmt, 'r'); err != nil {
		t.Fatal(err)
	}

	// Create sequence in public schema (different from s1).
	seqStmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
	}
	if err := c.DefineSequence(seqStmt); err != nil {
		t.Fatal(err)
	}

	// The sequence is in public, the table is in s1 — should fail.
	seq, _ := c.findSequence("", "seq1")
	err := c.processOwnedBy(seq, []string{"s1", "t", "id"}, false)
	assertCode(t, err, CodeObjectNotInPrerequisiteState)
	if !strings.Contains(err.Error(), "same schema") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestSequenceOwnedBySameSchemaOK(t *testing.T) {
	c := New()
	// Create table and sequence in same schema (public).
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	seqStmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
	}
	if err := c.DefineSequence(seqStmt); err != nil {
		t.Fatal(err)
	}
	alterStmt := &nodes.AlterSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "owned_by",
				Arg: &nodes.List{Items: []nodes.Node{
					&nodes.String{Str: "t"},
					&nodes.String{Str: "id"},
				}},
			},
		}},
	}
	err := c.AlterSequenceStmt(alterStmt)
	if err != nil {
		t.Fatal(err)
	}
}

func TestSequenceInvalidTypeError(t *testing.T) {
	c := New()
	stmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "as",
				Arg:     &nodes.String{Str: "text"},
			},
		}},
	}
	err := c.DefineSequence(stmt)
	assertCode(t, err, CodeInvalidParameterValue)
	if !strings.Contains(err.Error(), "sequence type must be smallint, integer, or bigint") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestSequenceInvalidTypeFloat(t *testing.T) {
	c := New()
	stmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "as",
				Arg:     &nodes.String{Str: "float8"},
			},
		}},
	}
	err := c.DefineSequence(stmt)
	assertCode(t, err, CodeInvalidParameterValue)
	if !strings.Contains(err.Error(), "sequence type must be smallint, integer, or bigint") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestSequenceValidTypeSmallint(t *testing.T) {
	c := New()
	stmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "as",
				Arg:     &nodes.String{Str: "smallint"},
			},
		}},
	}
	err := c.DefineSequence(stmt)
	if err != nil {
		t.Fatal(err)
	}
	seq, _ := c.findSequence("", "seq1")
	if seq.TypeOID != INT2OID {
		t.Errorf("expected INT2OID, got %d", seq.TypeOID)
	}
}

func TestSequenceValidTypeInteger(t *testing.T) {
	c := New()
	stmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "as",
				Arg:     &nodes.String{Str: "integer"},
			},
		}},
	}
	err := c.DefineSequence(stmt)
	if err != nil {
		t.Fatal(err)
	}
	seq, _ := c.findSequence("", "seq1")
	if seq.TypeOID != INT4OID {
		t.Errorf("expected INT4OID, got %d", seq.TypeOID)
	}
}

func TestSequenceValidTypeBigint(t *testing.T) {
	c := New()
	stmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "as",
				Arg:     &nodes.String{Str: "bigint"},
			},
		}},
	}
	err := c.DefineSequence(stmt)
	if err != nil {
		t.Fatal(err)
	}
	seq, _ := c.findSequence("", "seq1")
	if seq.TypeOID != INT8OID {
		t.Errorf("expected INT8OID, got %d", seq.TypeOID)
	}
}

func TestSequenceNameOptionError(t *testing.T) {
	c := New()
	stmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "sequence_name",
				Arg:     &nodes.String{Str: "myseq"},
			},
		}},
	}
	err := c.DefineSequence(stmt)
	assertCode(t, err, CodeSyntaxError)
	if !strings.Contains(err.Error(), "invalid sequence option SEQUENCE NAME") {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestSequenceOwnedByViewOK(t *testing.T) {
	c := New()
	// Create a table first (needed for the view).
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// Create a view.
	viewStmt := &nodes.ViewStmt{
		View: &nodes.RangeVar{Relname: "v"},
		Query: &nodes.SelectStmt{
			TargetList: &nodes.List{Items: []nodes.Node{
				&nodes.ResTarget{
					Name: "id",
					Val:  &nodes.ColumnRef{Fields: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "id"}}}},
				},
			}},
			FromClause: &nodes.List{Items: []nodes.Node{
				&nodes.RangeVar{Relname: "t"},
			}},
		},
	}
	if err := c.DefineView(viewStmt); err != nil {
		t.Fatal(err)
	}
	// Create a sequence and set OWNED BY on the view's column.
	seqStmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "owned_by",
				Arg: &nodes.List{Items: []nodes.Node{
					&nodes.String{Str: "v"},
					&nodes.String{Str: "id"},
				}},
			},
		}},
	}
	err := c.DefineSequence(seqStmt)
	if err != nil {
		t.Fatal(err)
	}
	seq, _ := c.findSequence("", "seq1")
	if seq.OwnerRelOID == 0 {
		t.Error("expected sequence to have owner relation OID set")
	}
}

func TestSequenceOwnedByMatviewError(t *testing.T) {
	// Materialized views (relkind 'm') should still be rejected by setSequenceOwner.
	c := New()
	// Create a table.
	if err := c.DefineRelation(makeCreateTableStmt("", "t", []ColumnDef{
		{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}},
	}, nil, false), 'r'); err != nil {
		t.Fatal(err)
	}
	// Create a materialized view.
	matviewStmt := &nodes.CreateTableAsStmt{
		Into: &nodes.IntoClause{
			Rel: &nodes.RangeVar{Relname: "mv"},
		},
		Query: &nodes.SelectStmt{
			TargetList: &nodes.List{Items: []nodes.Node{
				&nodes.ResTarget{
					Name: "id",
					Val:  &nodes.ColumnRef{Fields: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "id"}}}},
				},
			}},
			FromClause: &nodes.List{Items: []nodes.Node{
				&nodes.RangeVar{Relname: "t"},
			}},
		},
		Objtype: nodes.OBJECT_MATVIEW,
	}
	if err := c.ExecCreateTableAs(matviewStmt); err != nil {
		t.Fatal(err)
	}
	// Create sequence with OWNED BY on the matview's column — should fail.
	seqStmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Relname: "seq1"},
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{
				Defname: "owned_by",
				Arg: &nodes.List{Items: []nodes.Node{
					&nodes.String{Str: "mv"},
					&nodes.String{Str: "id"},
				}},
			},
		}},
	}
	err := c.DefineSequence(seqStmt)
	assertCode(t, err, CodeWrongObjectType)
	if !strings.Contains(err.Error(), `sequence cannot be owned by relation "mv"`) {
		t.Errorf("unexpected message: %s", err)
	}
}

// TestSequenceInitParamsAndOwnedBy checks CREATE and ALTER SEQUENCE's
// options and OWNED BY in init_params's and process_owned_by's order, with
// their codes, as postgres:12.22-alpine and postgres:18.7-alpine answer
// them: the same on both.
func TestSequenceInitParamsAndOwnedBy(t *testing.T) {
	const setup = `CREATE SCHEMA o;
		CREATE TABLE t (a int, b int);
		CREATE VIEW v AS SELECT a FROM t;
		CREATE TABLE o.t (a int);
		CREATE SEQUENCE s;
		CREATE SEQUENCE sd INCREMENT -1;
		CREATE SEQUENCE sm MAXVALUE 100000;
		CREATE TABLE ti (a int GENERATED ALWAYS AS IDENTITY, b int)`
	cases := []struct {
		name, sql string
		code      string // "" is success
	}{
		{"owned by itself", `CREATE SEQUENCE s2 OWNED BY s2.last_value`, "42809"},
		{"owned by a system column", `CREATE SEQUENCE s2 OWNED BY t.ctid`, ""},
		{"owned by a view's system column", `CREATE SEQUENCE s2 OWNED BY v.ctid`, "42703"},
		{"owned by quoted NONE", `CREATE SEQUENCE s2 OWNED BY "NONE"`, "42601"},
		{"owned by a missing schema's table", `CREATE SEQUENCE s2 OWNED BY nosuch.t.a`, "3F000"},
		{"owned by a missing table", `CREATE SEQUENCE s2 OWNED BY public.nosuch.a`, "42P01"},
		{"owned by a system view", `CREATE SEQUENCE s2 OWNED BY information_schema.tables.table_name`, "55000"},
		{"owned by a system catalog", `CREATE SEQUENCE s2 OWNED BY pg_class.oid`, "55000"},
		{"owned by another schema's table", `CREATE SEQUENCE s2 OWNED BY o.t.a`, "55000"},
		{"owned by an index", `CREATE INDEX i ON t (a); CREATE SEQUENCE s2 OWNED BY i.a`, "42809"},
		{"owned by a table of the search path", `SET search_path = o, public; CREATE SEQUENCE public.s2 OWNED BY t.a`, "55000"},
		{"if not exists before the options", `CREATE SEQUENCE IF NOT EXISTS s AS text`, ""},
		{"options before the name", `CREATE SEQUENCE s AS text`, "22023"},
		{"options before the schema", `CREATE SEQUENCE nosuch.s2 AS text`, "22023"},
		{"name before owned by", `CREATE SEQUENCE s OWNED BY nosuch.a`, "42P07"},
		{"restart", `CREATE SEQUENCE s2 RESTART 5`, ""},
		{"restart at start", `CREATE SEQUENCE s2 START 5 RESTART`, ""},
		{"restart below minvalue", `CREATE SEQUENCE s2 MINVALUE 5 RESTART 1`, "22023"},
		{"restart twice", `CREATE SEQUENCE s2 RESTART 1 RESTART 2`, "42601"},
		{"cache zero", `CREATE SEQUENCE s2 CACHE 0`, "22023"},
		{"type before increment", `CREATE SEQUENCE s2 INCREMENT 0 AS text`, "22023"},
		{"type modifier", `CREATE SEQUENCE s2 AS pg_catalog.int4(5)`, "42601"},
		{"domain type", `CREATE DOMAIN d AS int; CREATE SEQUENCE s2 AS d`, "22023"},
		{"pseudo-type", `CREATE SEQUENCE s2 AS anyelement`, "22023"},
		{"integer under a shadowing type", `CREATE DOMAIN public.int4 AS integer; SET search_path = public, pg_catalog; CREATE SEQUENCE s2 AS integer`, ""},
		{"pg_catalog.int4 under a shadowing type", `CREATE DOMAIN public.int4 AS integer; SET search_path = public, pg_catalog; CREATE SEQUENCE s2 AS pg_catalog.int4`, ""},
		{"int4 under a shadowing type", `CREATE DOMAIN public.int4 AS integer; SET search_path = public, pg_catalog; CREATE SEQUENCE s2 AS int4`, "22023"},
		{"alter to integer under a shadowing type", `CREATE DOMAIN public.int4 AS integer; SET search_path = public, pg_catalog; ALTER SEQUENCE s AS integer`, ""},
		{"bigserial under a shadowing type", `CREATE DOMAIN public.int8 AS bigint; SET search_path = public, pg_catalog; CREATE TABLE t7 (a bigserial)`, ""},
		{"minvalue equal to maxvalue", `CREATE SEQUENCE s2 MINVALUE 10 MAXVALUE 10`, "22023"},
		{"descending minvalue", `CREATE SEQUENCE s2 INCREMENT -1 MINVALUE -10`, ""},
		{"descending maxvalue", `CREATE SEQUENCE s2 INCREMENT -1 MAXVALUE 5`, ""},
		{"alter type resets the type's maxvalue", `ALTER SEQUENCE s AS smallint`, ""},
		{"alter type keeps an explicit maxvalue", `ALTER SEQUENCE sm AS smallint`, "22023"},
		{"alter descending type", `ALTER SEQUENCE sd AS int`, ""},
		{"alter type and increment", `ALTER SEQUENCE s AS int INCREMENT -1`, ""},
		{"alter descending type ascending", `ALTER SEQUENCE sd AS int INCREMENT 1`, ""},
		{"alter increment", `ALTER SEQUENCE s INCREMENT -1`, ""},
		{"alter increment no minvalue", `ALTER SEQUENCE s INCREMENT -1 NO MINVALUE`, ""},
		{"alter increment no maxvalue", `ALTER SEQUENCE s INCREMENT -1 NO MAXVALUE`, "22023"},
		{"alter restart at start below minvalue", `ALTER SEQUENCE s MINVALUE 10 RESTART`, "22023"},
		{"alter restart above maxvalue", `ALTER SEQUENCE s MAXVALUE 10 RESTART 20`, "22023"},
		{"alter type text", `ALTER SEQUENCE s AS text`, "22023"},
		{"alter identity sequence options before owned by", `ALTER SEQUENCE ti_a_seq INCREMENT 0 OWNED BY NONE`, "22023"},
		{"alter identity sequence owned by none", `ALTER SEQUENCE ti_a_seq OWNED BY NONE`, "0A000"},
		{"alter identity sequence owned by its column", `ALTER SEQUENCE ti_a_seq OWNED BY ti.a`, "0A000"},
		{"alter identity column type text", `ALTER TABLE ti ALTER COLUMN a TYPE text`, "22023"},
		{"alter identity column type bigint", `ALTER TABLE ti ALTER COLUMN a TYPE bigint`, ""},
		{"identity owned by a sequence", `CREATE TABLE t2 (a int GENERATED ALWAYS AS IDENTITY (OWNED BY s.last_value))`, "42809"},
		{"identity owned by another schema's table", `CREATE TABLE t2 (a int GENERATED ALWAYS AS IDENTITY (OWNED BY o.t.a))`, "55000"},
		{"identity restart twice", `ALTER TABLE t ADD COLUMN c int GENERATED ALWAYS AS IDENTITY (RESTART 5 RESTART 6)`, "42601"},
		{"identity sequence named into a schema without the table", `CREATE TABLE t3 (b int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME o.s3))`, "42P01"},
		{"identity sequence named into a schema with the table", `CREATE TABLE o.t5 (b int); CREATE TABLE t5 (b int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME o.s5))`, ""},
		{"identity sequence named into a schema with the table without the column", `CREATE TABLE o.t6 (x int); CREATE TABLE t6 (b int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME o.s6))`, "42703"},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := execSQLErr(c, tc.sql)
				if tc.code == "" {
					if err != nil {
						t.Fatalf("%s: %v", tc.sql, err)
					}
					return
				}
				assertCode(t, err, tc.code)
			})
		}
	}
}

// TestSequenceAlterTypeBounds checks the bounds ALTER SEQUENCE ... AS leaves,
// as postgres:12.22-alpine and postgres:18.7-alpine store them in
// pg_sequence: a bound that was the old type's becomes the new type's, an
// explicit one stays.
// TestIdentitySequenceNamedIntoAnotherSchema follows an identity sequence
// named into another schema that holds a table of the identity column's
// table's name: PostgreSQL 12.22 and 18.7 link the sequence, as an identity
// sequence, to that table's column, and leave the identity column with none.
func TestIdentitySequenceNamedIntoAnotherSchema(t *testing.T) {
	const setup = `CREATE SCHEMA o; CREATE TABLE o.t (b int, c int)`
	cases := []struct {
		name, create, sql string
		code              string // "" is success
		kept              bool   // o.s exists after sql
	}{
		{"drop the identity column's table", "", `DROP TABLE public.t`, "", true},
		{"drop the other table", "", `DROP TABLE o.t`, "", false},
		{"drop the other table's column", "", `ALTER TABLE o.t DROP COLUMN b`, "", false},
		{"restart the identity column", "", `ALTER TABLE public.t ALTER COLUMN b RESTART`, "", true},
		{"drop the identity", "", `ALTER TABLE public.t ALTER COLUMN b DROP IDENTITY`, "XX000", true},
		{"owned by none", "", `ALTER SEQUENCE o.s OWNED BY NONE`, "0A000", true},
		{"add column", `CREATE TABLE public.t (a int); ALTER TABLE public.t ADD COLUMN b int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME o.s)`, `DROP TABLE o.t`, "", false},
		{"add identity", `CREATE TABLE public.t (b int NOT NULL); ALTER TABLE public.t ALTER COLUMN b ADD GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME o.s)`, `DROP TABLE o.t`, "", false},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				create := tc.create
				if create == "" {
					create = `CREATE TABLE public.t (b int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME o.s))`
				}
				execSQL(t, c, create)
				seq, err := c.findSequence("o", "s")
				if err != nil {
					t.Fatal(err)
				}
				owner := c.GetRelation("o", "t")
				if seq.OwnerRelOID != owner.OID || seq.OwnerAttNum != 1 || !seq.Identity {
					t.Fatalf("o.s linked to %d.%d (identity %v), want o.t.b", seq.OwnerRelOID, seq.OwnerAttNum, seq.Identity)
				}
				err = execSQLErr(c, tc.sql)
				if tc.code == "" {
					if err != nil {
						t.Fatalf("%s: %v", tc.sql, err)
					}
				} else {
					assertCode(t, err, tc.code)
				}
				if _, err := c.findSequence("o", "s"); (err == nil) != tc.kept {
					t.Errorf("o.s kept: got %v, want %v", err == nil, tc.kept)
				}
			})
		}
	}
}

func TestSequenceAlterTypeBounds(t *testing.T) {
	cases := []struct {
		setup, sql string
		min, max   int64
	}{
		{`CREATE SEQUENCE s`, `ALTER SEQUENCE s AS smallint`, 1, math.MaxInt16},
		{`CREATE SEQUENCE s INCREMENT -1`, `ALTER SEQUENCE s AS int`, math.MinInt32, -1},
		{`CREATE SEQUENCE s`, `ALTER SEQUENCE s AS int INCREMENT -1`, 1, math.MaxInt32},
		{`CREATE SEQUENCE s INCREMENT -1`, `ALTER SEQUENCE s AS int INCREMENT 1`, math.MinInt32, -1},
		{`CREATE SEQUENCE s MAXVALUE 1000`, `ALTER SEQUENCE s AS smallint`, 1, 1000},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tc.sql, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, tc.setup)
				execSQL(t, c, tc.sql)
				seq, err := c.findSequence("", "s")
				if err != nil {
					t.Fatal(err)
				}
				if seq.MinValue != tc.min || seq.MaxValue != tc.max {
					t.Errorf("bounds: got %d, %d; want %d, %d", seq.MinValue, seq.MaxValue, tc.min, tc.max)
				}
			})
		}
	}
}
