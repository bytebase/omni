package parser

import (
	"testing"

	"github.com/bytebase/omni/tidb/ast"
)

// What LOAD DATA and IMPORT INTO parse into, option by option.
//
// The corpus records only whether a statement parsed, so it would stay green
// on a reader that walked past every option it found. These cases pin the
// value each option carries instead: the bytes a hex or bit literal stands
// for, the string DEFINED NULL BY holds and the OPTIONALLY ENCLOSED that may
// follow it, FORMAT's name, each WITH option's name and value, and -- the
// one a corpus can never see -- that a user variable in a column list is a
// variable and not a column whose name begins with '@'.

func TestLoadDataTreeFieldTerminators(t *testing.T) {
	// X'6B6B' and B'110101101101011' are both the two bytes "kk": a bit
	// literal is padded on the left to fill whole bytes.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS TERMINATED BY X'6B6B'",
		`{LoadDataStmt 0-67 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsTerminatedBy "kk"}`)
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS TERMINATED BY B'110101101101011'",
		`{LoadDataStmt 0-78 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsTerminatedBy "kk"}`)
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS TERMINATED BY 0x6B6B",
		`{LoadDataStmt 0-66 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsTerminatedBy "kk"}`)
	// Every option of a FIELDS and a LINES clause takes the same value.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS TERMINATED BY X'09' ENCLOSED BY X'22' ESCAPED BY X'5C' LINES STARTING BY X'3E' TERMINATED BY X'0A'",
		`{LoadDataStmt 0-144 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :LinesStartingBy ">" :LinesTerminatedBy "\n" :FieldsTerminatedBy "\t" :FieldsEnclosedBy "\"" :FieldsEscapedBy "\\"}`)
	// OPTIONALLY sets the flag as well as the value, and a plain ENCLOSED
	// item after it clears the flag again: v8.5.5 writes `"7"` for `INTO
	// OUTFILE ... FIELDS OPTIONALLY ENCLOSED BY '"' ENCLOSED BY '"'` and
	// `7` with the OPTIONALLY item alone. MySQL and MariaDB keep the flag,
	// which their own copy of this test records.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS OPTIONALLY ENCLOSED BY B'100010'",
		`{LoadDataStmt 0-78 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsEnclosedBy "\"" :FieldsOptionalEncl true}`)
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS OPTIONALLY ENCLOSED BY 'a' ENCLOSED BY 'b'",
		`{LoadDataStmt 0-88 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsEnclosedBy "b"}`)
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS ENCLOSED BY 'a' OPTIONALLY ENCLOSED BY 'b'",
		`{LoadDataStmt 0-88 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsEnclosedBy "b" :FieldsOptionalEncl true}`)
}

func TestLoadDataTreeDefinedNullBy(t *testing.T) {
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS DEFINED NULL BY 'nil'",
		`{LoadDataStmt 0-67 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsDefinedNullBy "nil" :HasDefinedNullBy true}`)
	// A hex value is decoded here too: X'00' is one NUL byte.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS DEFINED NULL BY X'00'",
		`{LoadDataStmt 0-67 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsDefinedNullBy "\x00" :HasDefinedNullBy true}`)
	// DEFINED NULL BY '' is a written item, which is why the node carries a
	// flag beside the string.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS DEFINED NULL BY ''",
		`{LoadDataStmt 0-64 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :HasDefinedNullBy true}`)
	// The OPTIONALLY ENCLOSED tail belongs to this item and sets no
	// enclosing character.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS DEFINED NULL BY 'NULL' OPTIONALLY ENCLOSED",
		`{LoadDataStmt 0-88 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsDefinedNullBy "NULL" :HasDefinedNullBy true :DefinedNullOptEnclosed true}`)
	// With a BY after it, the same words are the next item instead: the
	// tail is unset and ENCLOSED BY carries 'b'.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS DEFINED NULL BY 'a' OPTIONALLY ENCLOSED BY 'b'",
		`{LoadDataStmt 0-92 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsEnclosedBy "b" :FieldsOptionalEncl true :FieldsDefinedNullBy "a" :HasDefinedNullBy true}`)
	// A repeat leaves the last value, which is what the engine's own AST
	// keeps.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS DEFINED NULL BY 'a' DEFINED NULL BY 'b'",
		`{LoadDataStmt 0-85 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsDefinedNullBy "b" :HasDefinedNullBy true}`)
	// The tail belongs to its own item, so a repeat without it clears it.
	// Measured by loading a file on v8.5.5: with the tail an enclosed
	// `"a"` reads as NULL, and after this repeat it reads as the string.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t FIELDS DEFINED NULL BY 'a' OPTIONALLY ENCLOSED DEFINED NULL BY 'b'",
		`{LoadDataStmt 0-105 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :FieldsDefinedNullBy "b" :HasDefinedNullBy true}`)
}

func TestLoadDataTreeFormat(t *testing.T) {
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' FORMAT 'delimited data' INTO TABLE t",
		`{LoadDataStmt 0-62 :Infile "/x.csv" :Format "delimited data" :HasFormat true :Table {TableRef 61-62 :Name "t"}}`)
	ParseAndCompare(t, "LOAD DATA INFILE '/x.sql' FORMAT 'sql file' REPLACE INTO TABLE t",
		`{LoadDataStmt 0-64 :Infile "/x.sql" :Format "sql file" :HasFormat true :Replace true :Table {TableRef 63-64 :Name "t"}}`)
	// FORMAT '' is a written clause, which is why the node carries a flag.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' FORMAT '' INTO TABLE t",
		`{LoadDataStmt 0-48 :Infile "/x.csv" :HasFormat true :Table {TableRef 47-48 :Name "t"}}`)
}

func TestLoadDataTreeWithOptions(t *testing.T) {
	// A bare option has a name and no value; the name is kept as written.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t WITH detached",
		`{LoadDataStmt 0-52 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :Options ({LoadDataOption 44-52 :Name "detached"})}`)
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t WITH threads=10, detached",
		`{LoadDataStmt 0-64 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :Options ({LoadDataOption 44-54 :Name "threads" :Value {IntLit 52-54 :Value 10}} {LoadDataOption 56-64 :Name "detached"})}`)
	// A signed value keeps its sign, and a string, a byte literal and NULL
	// each reach the node as themselves.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t WITH threads=-1",
		`{LoadDataStmt 0-54 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :Options ({LoadDataOption 44-54 :Name "threads" :Value {UnaryExpr 52-54 :Op UnaryMinus :Operand {IntLit 53-54 :Value 1} :OriginalOp "-"}})}`)
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t WITH character_set='utf8', threads=NULL",
		`{LoadDataStmt 0-78 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :Options ({LoadDataOption 44-64 :Name "character_set" :Value {StringLit 58-64 :Value "utf8"}} {LoadDataOption 66-78 :Name "threads" :Value {NullLit 74-78}})}`)
}

func TestLoadDataTreeUserVariables(t *testing.T) {
	// @var1 is a variable, not a column named "@var1". A corpus that
	// records only whether this parsed cannot tell the two apart.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t (column1, @var1) SET column2 = @var1/100",
		`{LoadDataStmt 0-79 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :Columns ({ColumnRef 40-47 :Column "column1"} {VariableRef 49-54 :Name "var1"}) :SetList ({Assignment 60-79 :Column {ColumnRef 60-67 :Column "column2"} :Value {BinaryExpr 70-79 :Op BinOpDiv :Left {VariableRef 70-75 :Name "var1"} :Right {IntLit 76-79 :Value 100}}})}`)
	ParseAndCompare(t, "IMPORT INTO t (a,@1) FROM '/file.csv'",
		`{ImportIntoStmt 0-37 :Table {TableRef 12-13 :Name "t"} :Columns ({ColumnRef 15-16 :Column "a"} {VariableRef 17-19 :Name "1"}) :Path "/file.csv"}`)
	// A backquoted name is a column, even one spelled with an '@'. The
	// lexer strips the quotes, so only the source text tells the two
	// apart -- and getting it wrong would also reject the IMPORT INTO
	// below, which v8.5.5 takes.
	ParseAndCompare(t, "LOAD DATA INFILE '/x.csv' INTO TABLE t (`@v`)",
		`{LoadDataStmt 0-45 :Infile "/x.csv" :Table {TableRef 37-38 :Name "t"} :Columns ({ColumnRef 40-44 :Column "@v"})}`)
	ParseAndCompare(t, "IMPORT INTO t (`@v`) FROM SELECT 1",
		`{ImportIntoStmt 0-34 :Table {TableRef 12-13 :Name "t"} :Columns ({ColumnRef 15-19 :Column "@v"}) :Select {SelectStmt 26-34 :TargetList ({IntLit 33-34 :Value 1})}}`)
}

func TestImportIntoTree(t *testing.T) {
	ParseAndCompare(t, "IMPORT INTO t FROM '/file.csv'",
		`{ImportIntoStmt 0-30 :Table {TableRef 12-13 :Name "t"} :Path "/file.csv"}`)
	ParseAndCompare(t, "IMPORT INTO d.t FROM '/file.csv' FORMAT 'sql file' WITH thread=1, detached",
		`{ImportIntoStmt 0-74 :Table {TableRef 12-15 :Schema "d" :Name "t"} :Path "/file.csv" :Format "sql file" :HasFormat true :Options ({LoadDataOption 56-64 :Name "thread" :Value {IntLit 63-64 :Value 1}} {LoadDataOption 66-74 :Name "detached"})}`)
	// An empty pair of parentheses is a written list with no entries, so the
	// deparse shows no :columns.
	ParseAndCompare(t, "IMPORT INTO t () FROM '/file.csv'",
		`{ImportIntoStmt 0-33 :Table {TableRef 12-13 :Name "t"} :Path "/file.csv"}`)
	ParseAndCompare(t, "IMPORT INTO t (a,b) SET c=1 FROM '/file.csv'",
		`{ImportIntoStmt 0-44 :Table {TableRef 12-13 :Name "t"} :Columns ({ColumnRef 15-16 :Column "a"} {ColumnRef 17-18 :Column "b"}) :SetList ({Assignment 24-27 :Column {ColumnRef 24-25 :Column "c"} :Value {IntLit 26-27 :Value 1}}) :Path "/file.csv"}`)
}

// TestImportIntoTreeQuerySource pins that the query source lands on the node
// as a query and not as a path, which is what tells the two forms apart.
func TestImportIntoTreeQuerySource(t *testing.T) {
	for _, sql := range []string{
		"IMPORT INTO t FROM SELECT * FROM s",
		"IMPORT INTO t FROM (SELECT * FROM s)",
		"IMPORT INTO t FROM WITH cte AS (SELECT 1) SELECT * FROM cte",
	} {
		t.Run(sql, func(t *testing.T) {
			stmt := parseImportInto(t, sql)
			if stmt.Select == nil {
				t.Fatalf("Select is unset for %q", sql)
			}
			if stmt.Path != "" {
				t.Errorf("Path = %q, want empty: the source is a query", stmt.Path)
			}
		})
	}
	stmt := parseImportInto(t, "IMPORT INTO t FROM TABLE s WITH thread=2")
	if stmt.Select == nil || stmt.Select.TableSource == nil {
		t.Fatal("Select.TableSource is unset for FROM TABLE s")
	}
	if stmt.Path != "" {
		t.Errorf("Path = %q, want empty: the source is a query", stmt.Path)
	}
	if len(stmt.Options) != 1 || stmt.Options[0].Name != "thread" {
		t.Errorf("Options = %v, want one named thread", stmt.Options)
	}
}

// TestImportIntoQueryPrimarySourcesKeepTheirTails pins that a TABLE or VALUES
// source is read as a full query primary, tails included. v8.5.5 runs
// `IMPORT INTO t FROM TABLE s ORDER BY a LIMIT 1` and answers 1064 only for a
// VALUES spelling without ROW, so reading the primary without its ORDER BY and
// LIMIT would silently import a different set of rows.
func TestImportIntoQueryPrimarySourcesKeepTheirTails(t *testing.T) {
	for _, c := range []struct {
		sql     string
		table   bool
		values  bool
		orderBy int
		limit   bool
	}{
		{sql: "IMPORT INTO t FROM TABLE s", table: true},
		{sql: "IMPORT INTO t FROM TABLE s ORDER BY a", table: true, orderBy: 1},
		{sql: "IMPORT INTO t FROM TABLE s LIMIT 1", table: true, limit: true},
		{sql: "IMPORT INTO t FROM TABLE s ORDER BY a LIMIT 1", table: true, orderBy: 1, limit: true},
		{sql: "IMPORT INTO t FROM TABLE s ORDER BY a, b LIMIT 1 WITH thread=2", table: true, orderBy: 2, limit: true},
		{sql: "IMPORT INTO t FROM VALUES ROW(1,1)", values: true},
		{sql: "IMPORT INTO t FROM VALUES ROW(1,1), ROW(2,2) ORDER BY 1 LIMIT 1", values: true, orderBy: 1, limit: true},
	} {
		t.Run(c.sql, func(t *testing.T) {
			stmt := parseImportInto(t, c.sql)
			if stmt.Select == nil {
				t.Fatalf("Select is unset for %q", c.sql)
			}
			if got := stmt.Select.TableSource != nil; got != c.table {
				t.Errorf("Select.TableSource set = %v, want %v", got, c.table)
			}
			if got := stmt.Select.ValuesSource != nil; got != c.values {
				t.Errorf("Select.ValuesSource set = %v, want %v", got, c.values)
			}
			if got := len(stmt.Select.OrderBy); got != c.orderBy {
				t.Errorf("len(Select.OrderBy) = %d, want %d", got, c.orderBy)
			}
			if got := stmt.Select.Limit != nil; got != c.limit {
				t.Errorf("Select.Limit set = %v, want %v", got, c.limit)
			}
			if stmt.Path != "" {
				t.Errorf("Path = %q, want empty: the source is a query", stmt.Path)
			}
		})
	}
}

// TestImportIntoSourceIsAWholeQueryExpression pins that the FROM slot reads a
// set operation whichever primary comes first. v8.5.5 accepts all of these
// (measured by PREPARE and by execution, which agree), so reading only the
// first primary would take a union after SELECT and refuse one after TABLE.
func TestImportIntoSourceIsAWholeQueryExpression(t *testing.T) {
	for _, sql := range []string{
		"IMPORT INTO t FROM SELECT 1 UNION SELECT 2",
		"IMPORT INTO t FROM TABLE t1 UNION TABLE t2",
		"IMPORT INTO t FROM TABLE t1 UNION SELECT 1",
		"IMPORT INTO t FROM TABLE t1 INTERSECT TABLE t2",
		"IMPORT INTO t FROM TABLE t1 EXCEPT TABLE t2",
		"IMPORT INTO t FROM VALUES ROW(1) UNION SELECT 1",
		"IMPORT INTO t FROM VALUES ROW(1) UNION TABLE t2",
	} {
		stmt := parseImportInto(t, sql)
		if stmt.Select == nil {
			t.Errorf("Select is unset for %q", sql)
		}
	}
}

// TestImportIntoRejectsIncompleteSource pins that the query expression still
// has to be complete: v8.5.5 answers 1064 for each of these.
func TestImportIntoRejectsIncompleteSource(t *testing.T) {
	for _, sql := range []string{
		"IMPORT INTO t FROM TABLE t1 UNION",
		"IMPORT INTO t FROM TABLE t1 UNION TABLE",
		"IMPORT INTO t FROM TABLE t1 ORDER BY",
		"IMPORT INTO t FROM TABLE t1 garbage",
		"IMPORT INTO t FROM TABLE",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) = nil error, want a syntax error", sql)
		}
	}
}

// TestImportIntoRejectsValuesWithoutRow pins the one VALUES spelling v8.5.5
// answers 1064 for, which is what makes VALUES ROW(...) worth reading.
func TestImportIntoRejectsValuesWithoutRow(t *testing.T) {
	for _, sql := range []string{
		"IMPORT INTO t FROM VALUES (1)",
		"IMPORT INTO t FROM VALUES (1,1)",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) = nil error, want a syntax error", sql)
		}
	}
}

// parseImportInto parses sql and asserts it is one IMPORT INTO.
func parseImportInto(t *testing.T, sql string) *ast.ImportIntoStmt {
	t.Helper()
	result := ParseAndCheck(t, sql)
	if result.Len() != 1 {
		t.Fatalf("Parse(%q) returned %d statements, want 1", sql, result.Len())
	}
	stmt, ok := result.Items[0].(*ast.ImportIntoStmt)
	if !ok {
		t.Fatalf("Parse(%q) returned %T, want *ast.ImportIntoStmt", sql, result.Items[0])
	}
	return stmt
}
