package parser

import (
	"testing"

	"github.com/bytebase/omni/oracle/ast"
)

func TestParseScript(t *testing.T) {
	sql := "SELECT 1 FROM dual;\nBEGIN NULL; END;\n/\nSELECT 2 FROM dual;"

	stmts, err := ParseScript(sql)
	if err != nil {
		t.Fatalf("ParseScript() error = %v", err)
	}
	if len(stmts) != 3 {
		t.Fatalf("got %d statements, want 3", len(stmts))
	}

	if stmts[0].Text != "SELECT 1 FROM dual" {
		t.Fatalf("stmt[0].Text = %q", stmts[0].Text)
	}
	if _, ok := stmts[0].Node.(*ast.SelectStmt); !ok {
		t.Fatalf("stmt[0].Node = %T, want SelectStmt", stmts[0].Node)
	}
	if stmts[0].ByteStart != 0 || stmts[0].ByteEnd != len("SELECT 1 FROM dual") {
		t.Fatalf("stmt[0] range = [%d,%d]", stmts[0].ByteStart, stmts[0].ByteEnd)
	}

	if stmts[1].Text != "\nBEGIN NULL; END;" {
		t.Fatalf("stmt[1].Text = %q", stmts[1].Text)
	}
	if _, ok := stmts[1].Node.(*ast.PLSQLBlock); !ok {
		t.Fatalf("stmt[1].Node = %T, want PLSQLBlock", stmts[1].Node)
	}
	if ast.NodeLoc(stmts[1].Node).Start != stmts[1].ByteStart+1 {
		t.Fatalf("stmt[1] AST Loc.Start = %d, want %d", ast.NodeLoc(stmts[1].Node).Start, stmts[1].ByteStart+1)
	}

	if stmts[2].Text != "\nSELECT 2 FROM dual" {
		t.Fatalf("stmt[2].Text = %q", stmts[2].Text)
	}
}

func TestParseScriptWrappedProcedure(t *testing.T) {
	sql := "CREATE OR REPLACE PROCEDURE wrapped_proc WRAPPED\n" +
		"a000000\n" +
		"abcd\n" +
		"/\n" +
		"SELECT 1 FROM dual;"

	stmts, err := ParseScript(sql)
	if err != nil {
		t.Fatalf("ParseScript() error = %v", err)
	}
	if len(stmts) != 2 {
		t.Fatalf("got %d statements, want 2", len(stmts))
	}
	if stmts[0].Text != "CREATE OR REPLACE PROCEDURE wrapped_proc WRAPPED\na000000\nabcd" {
		t.Fatalf("stmt[0].Text = %q", stmts[0].Text)
	}
	proc, ok := stmts[0].Node.(*ast.CreateProcedureStmt)
	if !ok {
		t.Fatalf("stmt[0].Node = %T, want CreateProcedureStmt", stmts[0].Node)
	}
	if !proc.Wrapped {
		t.Fatal("stmt[0].Node.Wrapped = false, want true")
	}
	if proc.Body != nil {
		t.Fatalf("stmt[0].Node.Body = %T, want nil", proc.Body)
	}
}

func TestParseScriptWrappedProcedureWithOperatorPayload(t *testing.T) {
	sql := "CREATE OR REPLACE procedure\n" +
		"--++WRAP_VERSION:1\n" +
		"         wrapped_proc wrapped\n" +
		"a000000\n" +
		"abc=\n" +
		"/\n" +
		"SELECT 1 FROM dual;"

	stmts, err := ParseScript(sql)
	if err != nil {
		t.Fatalf("ParseScript() error = %v", err)
	}
	if len(stmts) != 2 {
		t.Fatalf("got %d statements, want 2", len(stmts))
	}
	proc, ok := stmts[0].Node.(*ast.CreateProcedureStmt)
	if !ok {
		t.Fatalf("stmt[0].Node = %T, want CreateProcedureStmt", stmts[0].Node)
	}
	if !proc.Wrapped {
		t.Fatal("stmt[0].Node.Wrapped = false, want true")
	}
	if proc.Body != nil {
		t.Fatalf("stmt[0].Node.Body = %T, want nil", proc.Body)
	}
}

func TestParseScriptCreateTableWithRemarkColumn(t *testing.T) {
	sql := `create table NCF_DI_PO_SOURCE_TEMP
(
    data_id             number not null
        constraint NC_DI_pk
            primary key,
    purchase_receive_id number,
    po_number           varchar2(60),
    sku_code            varchar2(100),
    qty                 number,
    receive_number      varchar2(100),
    ETD                 date,
    ETA                 date,
    ATD                 date,
    SO_NUMBER           varchar2(100),
    SO_line_amount      number(10,2),
    source              varchar2(100),
    remark              varchar2(100),
    prompt              varchar2(100),
    spool               varchar2(100),
    attribute1          varchar2(100),
    attribute2          varchar2(100)
)`

	stmts, err := ParseScript(sql)
	if err != nil {
		t.Fatalf("ParseScript() error = %v", err)
	}
	if len(stmts) != 1 {
		t.Fatalf("got %d statements, want 1", len(stmts))
	}
	if _, ok := stmts[0].Node.(*ast.CreateTableStmt); !ok {
		t.Fatalf("stmt[0].Node = %T, want CreateTableStmt", stmts[0].Node)
	}
}

func TestParseScriptReturnsErrorForSQLPlusCommands(t *testing.T) {
	sql := "SET DEFINE OFF\n" +
		"PROMPT setup\n" +
		"SELECT 1 FROM dual;\n" +
		"SPOOL out.log\n" +
		"SELECT 2 FROM dual;\n" +
		"EXIT SUCCESS\n"

	if _, err := ParseScript(sql); err == nil {
		t.Fatal("ParseScript() error = nil, want SQL*Plus command parse error")
	}
}

// TestParseScriptSkipsEmptySegments: ParseScript returns statements only, though Split
// returns the segments that hold none.
func TestParseScriptSkipsEmptySegments(t *testing.T) {
	sql := ";\n-- c\n;SELECT 1 FROM dual;;\nBEGIN NULL; END;\n/\n;\n"
	stmts, err := ParseScript(sql)
	if err != nil {
		t.Fatalf("ParseScript() error = %v", err)
	}
	if len(stmts) != 2 {
		t.Fatalf("got %d statements %#v, want 2", len(stmts), stmts)
	}
	if stmts[0].Text != "SELECT 1 FROM dual" || stmts[1].Text != "\nBEGIN NULL; END;" {
		t.Fatalf("statements = %q, %q", stmts[0].Text, stmts[1].Text)
	}
}
