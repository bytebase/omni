package parser

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/mssql/ast"
)

// alterAction parses one ALTER TABLE statement and returns its first action.
func alterAction(t *testing.T, sql string) *ast.AlterTableAction {
	t.Helper()
	stmt, ok := ParseAndCheck(t, sql).Items[0].(*ast.AlterTableStmt)
	if !ok || stmt.Actions == nil {
		t.Fatalf("Parse(%q): no ALTER TABLE action", sql)
	}
	return stmt.Actions.Items[0].(*ast.AlterTableAction)
}

// nodeSource is the text a node's Loc covers.
func nodeSource(sql string, n ast.Node) string {
	loc := ast.NodeLoc(n)
	if loc.Start < 0 || loc.End < loc.Start || loc.End > len(sql) {
		return ""
	}
	return sql[loc.Start:loc.End]
}

func TestDefaultWithValues(t *testing.T) {
	sql := "ALTER TABLE a ADD b INT DEFAULT 0 WITH VALUES NOT NULL"
	col := alterAction(t, sql).Column
	if !col.WithValues || nodeSource(sql, col.DefaultExpr) != "0" || col.Nullable == nil {
		t.Errorf("%s: WithValues %v, default %q, nullable %v", sql, col.WithValues, nodeSource(sql, col.DefaultExpr), col.Nullable)
	}
	if got := nodeSource(sql, col); got != "b INT DEFAULT 0 WITH VALUES NOT NULL" {
		t.Errorf("%s: the column covers %q", sql, got)
	}

	sql = "ALTER TABLE a ADD b INT CONSTRAINT c DEFAULT 0 WITH VALUES, d INT DEFAULT 1"
	action := alterAction(t, sql)
	def := action.Column.Constraints.Items[0].(*ast.ConstraintDef)
	if !def.WithValues || def.Name != "c" || nodeSource(sql, def) != "DEFAULT 0 WITH VALUES" {
		t.Errorf("%s: constraint %q, WithValues %v, covers %q", sql, def.Name, def.WithValues, nodeSource(sql, def))
	}

	sql = "ALTER TABLE a ADD CONSTRAINT c DEFAULT 0 FOR a WITH VALUES"
	if def := alterAction(t, sql).Constraint; !def.WithValues {
		t.Errorf("%s: WithValues is false", sql)
	}
	sql = "ALTER TABLE a ADD DEFAULT 0 FOR a"
	if def := alterAction(t, sql).Constraint; def.WithValues {
		t.Errorf("%s: WithValues is true", sql)
	}
}

func TestIdentitySeedAndIncrement(t *testing.T) {
	for _, tc := range []struct{ spec, seed, increment string }{
		{"IDENTITY", "", ""},
		{"IDENTITY(1, 1)", "1", "1"},
		{"IDENTITY(100,-5)", "100", "-5"},
		{"IDENTITY( - 1 , +1 )", "- 1", "+1"},
		{"IDENTITY(99999999999999999999, 1.0)", "99999999999999999999", "1.0"},
	} {
		sql := "ALTER TABLE a ADD b INT " + tc.spec
		id := alterAction(t, sql).Column.Identity
		var seed, increment string
		if id.Seed != nil {
			seed = nodeSource(sql, id.Seed)
		}
		if id.Increment != nil {
			increment = nodeSource(sql, id.Increment)
		}
		if seed != tc.seed || increment != tc.increment || nodeSource(sql, id) != tc.spec {
			t.Errorf("%s: seed %q, increment %q, covers %q", sql, seed, increment, nodeSource(sql, id))
		}
	}
}

func TestXMLSchemaCollectionType(t *testing.T) {
	for _, tc := range []struct {
		typ, schema, name string
		document          bool
	}{
		{"XML", "", "", false},
		{"XML(xs)", "", "xs", false},
		{"XML(dbo.xs)", "dbo", "xs", false},
		{"XML(CONTENT dbo.xs)", "dbo", "xs", false},
		{"XML(DOCUMENT [dbo].[xs])", "dbo", "xs", true},
		{"[xml](document xs)", "", "xs", true},
		{"sys.XML(xs)", "", "xs", false},
	} {
		sql := "ALTER TABLE a ALTER COLUMN b " + tc.typ + " NULL"
		dt := alterAction(t, sql).DataType
		if dt.XMLCollectionSchema != tc.schema || dt.XMLCollection != tc.name || dt.XMLDocument != tc.document || nodeSource(sql, dt) != tc.typ {
			t.Errorf("%s: %q.%q, document %v, covers %q", sql, dt.XMLCollectionSchema, dt.XMLCollection, dt.XMLDocument, nodeSource(sql, dt))
		}
	}
}

func TestDropConstraintCompression(t *testing.T) {
	sql := "ALTER TABLE a DROP CONSTRAINT b WITH (MAXDOP = 1, DATA_COMPRESSION = PAGE ON PARTITIONS (1, 3 TO 4), XML_COMPRESSION = OFF)"
	var got []string
	for _, item := range alterAction(t, sql).Options.Items {
		got = append(got, item.(*ast.String).Str)
	}
	want := []string{"MAXDOP", "1", "DATA_COMPRESSION", "PAGE", "XML_COMPRESSION", "OFF"}
	if len(got) != len(want) {
		t.Fatalf("%s: options %q, want %q", sql, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: options %q, want %q", sql, got, want)
		}
	}
}

func TestKeyFilestreamOn(t *testing.T) {
	for sql, want := range map[string][2]string{
		"ALTER TABLE a ADD CONSTRAINT c PRIMARY KEY (a) ON [PRIMARY] FILESTREAM_ON fs": {"PRIMARY", "fs"},
		"ALTER TABLE a ADD UNIQUE (a) FILESTREAM_ON \"NULL\"":                          {"", "NULL"},
		"ALTER TABLE a ADD UNIQUE (a) ON ps(a) FILESTREAM_ON 'fs'":                     {"ps(a)", "fs"},
	} {
		if c := alterAction(t, sql).Constraint; c.OnFilegroup != want[0] || c.FilestreamOn != want[1] {
			t.Errorf("%s: ON %q FILESTREAM_ON %q, want %q", sql, c.OnFilegroup, c.FilestreamOn, want)
		}
	}
	sql := "ALTER TABLE a ADD b INT PRIMARY KEY ON fg FILESTREAM_ON fs NOT NULL"
	col := alterAction(t, sql).Column
	if c := col.Constraints.Items[0].(*ast.ConstraintDef); c.FilestreamOn != "fs" || nodeSource(sql, c) != "PRIMARY KEY ON fg FILESTREAM_ON fs" {
		t.Errorf("%s: FILESTREAM_ON %q, covers %q", sql, c.FilestreamOn, nodeSource(sql, c))
	}
}

func TestComputedColumnForeignKey(t *testing.T) {
	sql := "ALTER TABLE a ADD b AS a * 2 PERSISTED NOT NULL CONSTRAINT c FOREIGN KEY REFERENCES d (e) ON DELETE CASCADE"
	col := alterAction(t, sql).Column
	if !col.Computed.Persisted || !col.Computed.NotNull || col.Constraints == nil {
		t.Fatalf("%s: computed %+v, constraints %v", sql, col.Computed, col.Constraints)
	}
	c := col.Constraints.Items[0].(*ast.ConstraintDef)
	if c.Type != ast.ConstraintForeignKey || c.Name != "c" || c.RefTable.Object != "d" || c.OnDelete != ast.RefActCascade {
		t.Errorf("%s: constraint %+v", sql, c)
	}
}

// TestTableFormsRefusedAt holds where the forms beside the ones above are
// refused.
func TestTableFormsRefusedAt(t *testing.T) {
	for _, tc := range []struct {
		sql string
		at  int
	}{
		{"ALTER TABLE a ADD b INT IDENTITY()", 33},
		{"ALTER TABLE a ADD b INT IDENTITY(1)", 34},
		{"ALTER TABLE a ADD b INT IDENTITY(1,)", 35},
		{"ALTER TABLE a ADD b INT IDENTITY(,1)", 33},
		{"ALTER TABLE a ADD b XML()", 24},
		{"ALTER TABLE a ADD b XML(p.dbo.xs)", 29},
		{"ALTER TABLE a ADD b XML(xs) COLUMN_SET FOR ALL_SPARSE_COLUMNS", 28},
		{"CREATE TABLE a (b INT DEFAULT 0 WITH VALUES)", 32},
		{"ALTER TABLE a ADD COLUMN b INT", 18},
		{"ALTER TABLE a ADD b INT CONSTRAINT c", 36},
		{"ALTER TABLE a ADD b INT CONSTRAINT c IDENTITY", 37},
		{"ALTER TABLE a ADD b AS a REFERENCES c (c)", 25},
		{"ALTER TABLE a ADD b AS a CHECK (b > 0)", 25},
		{"ALTER TABLE a ADD b AS a NOT NULL", 25},
		{"ALTER TABLE a ADD b AS a PERSISTED CONSTRAINT c DEFAULT 0", 48},
		{"ALTER TABLE a ADD b INT UNIQUE CLUSTERED FILESTREAM_ON c", 41},
		{"ALTER TABLE a ADD UNIQUE (a) WITH FILLFACTOR = 80 FILESTREAM_ON c", 50},
		{"CREATE TYPE a AS TABLE (b INT PRIMARY KEY ON c)", 42},
		{"ALTER TABLE a DROP CONSTRAINT b WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (1 + c))", 81},
		{"ALTER TABLE a DROP CONSTRAINT b WITH (XML_COMPRESSION = ON ON PARTITIONS (1 TO @c))", 79},
		{"CREATE INDEX b ON a (a) WITH (DATA_COMPRESSION = PAGE ON PARTITIONS ((SELECT 1)))", 69},
		{"ALTER TABLE a REBUILD WITH (DATA_COMPRESSION = PAGE ON PARTITIONS (1))", 52},
		{"ALTER TABLE a DROP CONSTRAINT b WITH (DATA_COMPRESSION = b)", 57},
		{"ALTER TABLE a ADD PRIMARY KEY (a) FILESTREAM_ON", 47},
	} {
		_, err := Parse(tc.sql)
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Errorf("Parse(%q): error = %v, want a ParseError", tc.sql, err)
			continue
		}
		if pe.Position != tc.at {
			t.Errorf("Parse(%q): refused at %d (%s), want %d", tc.sql, pe.Position, pe.Message, tc.at)
		}
	}
}
