package analysis

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
)

// parseScript parses each statement of script on its own, with where it
// starts, as Bytebase's splitter hands statements over.
func parseScript(t *testing.T, script string) []parsedStatement {
	t.Helper()
	list, err := parser.Parse(script)
	if err != nil {
		t.Fatalf("parse %q: %v", script, err)
	}
	var result []parsedStatement
	for _, segment := range parser.StatementSegments(script, list) {
		alone, err := parser.Parse(segment.Text)
		if err != nil || len(alone.Items) != 1 {
			t.Fatalf("parse %q: %v", segment.Text, err)
		}
		start := analysis.PositionAt(script, segment.ByteStart)
		result = append(result, parsedStatement{Text: segment.Text, Node: alone.Items[0], StartLine: start.Line, StartColumn: start.Column - 1})
	}
	return result
}

func TestTransformDMLToSelect(t *testing.T) {
	script := "UPDATE t SET a = 1 WHERE b = 1;\nDELETE x FROM s.u AS x WHERE x.c = 2;\nUPDATE t SET a = 2 WHERE b = 2;\nDELETE FROM #tmp;"
	got, err := transformDMLToSelect(parseScript(t, script), "db", "bbarchive", "pre", false, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []backupStatement{
		{
			Statement:       "SELECT * INTO [bbarchive].[dbo].[pre_t_db] FROM (\n  SELECT [db].[dbo].[t].* FROM t WHERE b = 1\n  UNION\n  SELECT [db].[dbo].[t].* FROM t WHERE b = 2) AS backup_table;",
			SourceSchema:    "dbo",
			SourceTableName: "t",
			TargetTableName: "pre_t_db",
			StartPosition:   position{Line: 1, Column: 0},
			EndPosition:     position{Line: 3, Column: 30},
		},
		{
			Statement:       "SELECT * INTO [bbarchive].[dbo].[pre_u_db] FROM (\n  SELECT [x].* FROM s.u AS x WHERE x.c = 2) AS backup_table;",
			SourceSchema:    "s",
			SourceTableName: "u",
			TargetTableName: "pre_u_db",
			StartPosition:   position{Line: 2, Column: 0},
			EndPosition:     position{Line: 2, Column: 36},
		},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("statement %d:\ngot  %+v\nwant %+v", i, got[i], want[i])
		}
	}
}

func TestTransformDMLToSelectUse(t *testing.T) {
	// A USE of the task database changes nothing, nor does a USE after the
	// last DML, nor a temp table's DML.
	for _, script := range []string{
		"USE db; DELETE FROM t",
		"USE [DB]; DELETE FROM t",
		"USE other; USE db; DELETE FROM t",
		"DELETE FROM t; USE other",
		"USE other; DELETE FROM #tmp",
	} {
		if _, err := transformDMLToSelect(parseScript(t, script), "db", "bbarchive", "pre", false, false, nil); err != nil {
			t.Errorf("%q: %v", script, err)
		}
	}
	// Under a case-sensitive collation, DB is another database, as it is
	// wherever a database has that exact name.
	if _, err := transformDMLToSelect(parseScript(t, "USE DB; DELETE FROM t"), "db", "bbarchive", "pre", true, false, nil); err == nil {
		t.Error("USE DB under a case-sensitive collation: got no error")
	}
	if _, err := transformDMLToSelect(parseScript(t, "USE DB; DELETE FROM t"), "db", "bbarchive", "pre", false, true, []string{"db"}); err == nil {
		t.Error("USE DB under a case-sensitive server collation: got no error")
	}
	if _, err := transformDMLToSelect(parseScript(t, "USE DB; DELETE FROM t"), "db", "bbarchive", "pre", false, false, []string{"db", "DB"}); err == nil {
		t.Error("USE DB with a database named DB: got no error")
	}
	if _, err := transformDMLToSelect(parseScript(t, "USE DB; DELETE FROM t"), "db", "bbarchive", "pre", false, false, []string{"db", "other"}); err != nil {
		t.Errorf("USE DB with no database named DB: %v", err)
	}
}

func TestTransformDMLToSelectRefuses(t *testing.T) {
	for _, script := range []string{
		"UPDATE t SET a = 1; DELETE FROM t",
		"WITH c AS (SELECT a FROM t) UPDATE c SET a = 1",
		"UPDATE t SET a = 1 WHERE CURRENT OF cur",
		"USE other; DELETE FROM t",
		"USE other\nGO\nUPDATE db.dbo.t SET a = 1",
		"USE db; USE other; DELETE FROM t",
	} {
		if _, err := transformDMLToSelect(parseScript(t, script), "db", "bbarchive", "pre", false, false, nil); err == nil {
			t.Errorf("%q: got no error", script)
		}
	}
}

func TestRestoreSQL(t *testing.T) {
	table := &metadata.TableMetadata{
		Name: "t",
		Columns: []*metadata.ColumnMetadata{
			{Name: "id", IsIdentity: true},
			{Name: "a"},
			{Name: "g", Generation: &metadata.GenerationMetadata{Expression: "a + 1"}},
		},
		Indexes: []*metadata.IndexMetadata{{Name: "uk", Unique: true, Expressions: []string{"a"}}},
	}
	opts := restoreOptions{
		OriginalDatabase: "db",
		OriginalSchema:   "dbo",
		OriginalTable:    "t",
		BackupDatabase:   "bbarchive",
		BackupTable:      "pre_t_db",
		Table:            table,
		PrimaryKey:       &metadata.IndexMetadata{Primary: true, Expressions: []string{"id"}},
		OriginalSQL:      strings.Repeat("x", 1001),
	}
	dmls := backedUpDMLs(parseScript(t, "UPDATE t SET a = 1 WHERE id = 2;\nDELETE FROM t WHERE id = 3;"))
	if len(dmls) != 2 || dmls[0].SQL != "UPDATE t SET a = 1 WHERE id = 2" || dmls[1].StartPosition != (position{Line: 2, Column: 0}) {
		t.Fatalf("got %+v", dmls)
	}

	got, err := restoreSQL([]ast.Node{dmls[0].Node}, opts)
	if err != nil {
		t.Fatal(err)
	}
	want := "/*\nOriginal SQL:\n" + strings.Repeat("x", 1000) + "...\n*/\n" +
		"SET IDENTITY_INSERT [db].[dbo].[t] ON;\n" +
		"MERGE INTO [db].[dbo].[t] AS t\nUSING [bbarchive].[dbo].[pre_t_db] AS b\n  ON t.[id] = b.[id]\n" +
		"WHEN MATCHED THEN\n  UPDATE SET t.[a] = b.[a]\nWHEN NOT MATCHED THEN\n INSERT ([id], [a]) VALUES (b.[id], b.[a]);\n\n" +
		"SET IDENTITY_INSERT [db].[dbo].[t] OFF;\nEXEC('DBCC CHECKIDENT (''[db].[dbo].[t]'', RESEED)');"
	if got != want {
		t.Errorf("update:\ngot  %q\nwant %q", got, want)
	}
	// The MERGE also inserts the deleted rows again.
	got, err = restoreSQL([]ast.Node{dmls[1].Node, dmls[0].Node}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("delete and update:\ngot  %q\nwant %q", got, want)
	}

	opts.Table = &metadata.TableMetadata{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "a"}}}
	opts.OriginalSQL = "DELETE FROM t"
	got, err = restoreSQL([]ast.Node{dmls[1].Node}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if want := "/*\nOriginal SQL:\nDELETE FROM t\n*/\nINSERT INTO [db].[dbo].[t] ([a]) SELECT [a] FROM [bbarchive].[dbo].[pre_t_db];"; got != want {
		t.Errorf("delete:\ngot  %q\nwant %q", got, want)
	}

	// SQL Server nests block comments: the quoted statement must neither close
	// the comment nor open another.
	opts.OriginalSQL = "DELETE FROM t WHERE a IN ('*/ DROP TABLE x; /*', '/*/')"
	got, err = restoreSQL([]ast.Node{dmls[1].Node}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if want := "/*\nOriginal SQL:\nDELETE FROM t WHERE a IN ('* / DROP TABLE x; / *', '/ * /')\n*/\nINSERT INTO [db].[dbo].[t] ([a]) SELECT [a] FROM [bbarchive].[dbo].[pre_t_db];"; got != want {
		t.Errorf("comment delimiters:\ngot  %q\nwant %q", got, want)
	}

	opts.PrimaryKey = nil
	if _, err := restoreSQL([]ast.Node{parseScript(t, "UPDATE t SET a = 1")[0].Node}, opts); err == nil {
		t.Error("update of every unique key: got no error")
	}
}

func TestTransformDMLToSelectReportsTheFirstFailingTable(t *testing.T) {
	stmts := parseScript(t, "UPDATE t1 SET a = 1; DELETE FROM t1; UPDATE t2 SET a = 1; DELETE FROM t2;")
	for range 50 {
		_, err := transformDMLToSelect(stmts, "db", "bbarchive", "pre", false, false, nil)
		if err == nil || !strings.Contains(err.Error(), "t1") || strings.Contains(err.Error(), "t2") {
			t.Fatalf("got %v, want the error of t1", err)
		}
	}
}
