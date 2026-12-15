package parser

import (
	"strings"
	"testing"
)

func TestControlFlowTruncations(t *testing.T) {
	// Error cases: truncated control flow / declaration statements
	errorTests := []struct {
		name string
		sql  string
	}{
		{"IF_no_condition", "IF"},
		{"WHILE_no_condition", "WHILE"},
		{"DECLARE_no_type", "DECLARE @v"},
		{"SET_var_eq_no_value", "SET @v ="},
		{"EXEC_no_proc", "EXEC"},
		{"PRINT_no_expr", "PRINT"},
	}
	for _, tt := range errorTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q) expected error, got nil", tt.sql)
			}
		})
	}

	// Valid cases (should NOT error)
	validTests := []struct {
		name string
		sql  string
	}{
		{"RETURN_no_value", "RETURN"},
		{"BEGIN_TRANSACTION", "BEGIN TRANSACTION"},
		{"THROW_rethrow", "BEGIN TRY SELECT 1 END TRY BEGIN CATCH THROW END CATCH"},
	}
	for _, tt := range validTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err != nil {
				t.Errorf("Parse(%q) unexpected error: %v", tt.sql, err)
			}
		})
	}

	// IF 1=1 with no body — this should error because there's no statement body
	t.Run("IF_condition_no_body", func(t *testing.T) {
		_, err := Parse("IF 1=1")
		if err == nil {
			t.Errorf("Parse(%q) expected error, got nil", "IF 1=1")
		}
	})
}

func TestBinaryOperatorTruncations(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"SELECT_1_OR_truncated", "SELECT 1 OR"},
		{"SELECT_1_AND_truncated", "SELECT 1 AND"},
		{"SELECT_1_LT_truncated", "SELECT 1 <"},
		{"SELECT_1_GT_truncated", "SELECT 1 >"},
		{"SELECT_1_EQ_truncated", "SELECT 1 ="},
		{"SELECT_1_LE_truncated", "SELECT 1 <="},
		{"SELECT_1_GE_truncated", "SELECT 1 >="},
		{"SELECT_1_NE_truncated", "SELECT 1 <>"},
		{"SELECT_1_PLUS_truncated", "SELECT 1 +"},
		{"SELECT_1_MINUS_truncated", "SELECT 1 -"},
		{"SELECT_1_MUL_truncated", "SELECT 1 *"},
		{"SELECT_1_DIV_truncated", "SELECT 1 /"},
		{"SELECT_1_MOD_truncated", "SELECT 1 %"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q) expected error, got nil", tt.sql)
			}
		})
	}
}

func TestPatternMatchTruncations(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"SELECT_1_BETWEEN_truncated", "SELECT 1 BETWEEN"},
		{"SELECT_1_BETWEEN_0_AND_truncated", "SELECT 1 BETWEEN 0 AND"},
		{"SELECT_1_NOT_BETWEEN_truncated", "SELECT 1 NOT BETWEEN"},
		{"SELECT_a_LIKE_truncated", "SELECT 'a' LIKE"},
		{"SELECT_a_NOT_LIKE_truncated", "SELECT 'a' NOT LIKE"},
		{"SELECT_1_IN_LPAREN_truncated", "SELECT 1 IN ("},
		{"SELECT_1_NOT_IN_LPAREN_truncated", "SELECT 1 NOT IN ("},
		{"SELECT_NOT_truncated", "SELECT NOT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q) expected error, got nil", tt.sql)
			}
		})
	}
}

func TestCastAndFunctionCallTruncations(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"CAST_open_paren", "SELECT CAST("},
		{"CAST_AS_no_type", "SELECT CAST(1 AS"},
		{"TRY_CAST_open_paren", "SELECT TRY_CAST("},
		{"CONVERT_open_paren", "SELECT CONVERT("},
		{"TRY_CONVERT_open_paren", "SELECT TRY_CONVERT("},
		{"COALESCE_open_paren", "SELECT COALESCE("},
		{"NULLIF_open_paren", "SELECT NULLIF("},
		{"IIF_open_paren", "SELECT IIF("},
		{"CASE_WHEN_no_condition", "SELECT CASE WHEN"},
		{"CASE_WHEN_THEN_no_result", "SELECT CASE WHEN 1=1 THEN"},
		{"EXISTS_open_paren", "SELECT EXISTS ("},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q) expected error, got nil", tt.sql)
			}
		})
	}
}

func TestCollateAndUnaryTruncations(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"COLLATE_no_collation", "SELECT 'a' COLLATE"},
		{"AT_TIME_ZONE_no_zone", "SELECT GETDATE() AT TIME ZONE"},
		{"unary_minus_no_operand", "SELECT -"},
		{"unary_plus_no_operand", "SELECT +"},
		{"bitwise_not_no_operand", "SELECT ~"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q) expected error, got nil", tt.sql)
			}
		})
	}
}

// TestSelectClauseTruncations tests soft-fail error detection for truncated SELECT
// clauses: FROM, JOIN, WHERE, GROUP BY, HAVING, ORDER BY, TOP.
func TestSelectClauseTruncations(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"FROM no table", "SELECT * FROM"},
		{"JOIN no right table", "SELECT * FROM t JOIN"},
		{"LEFT JOIN no right table", "SELECT * FROM t LEFT JOIN"},
		{"CROSS JOIN no right table", "SELECT * FROM t CROSS JOIN"},
		{"JOIN ON no condition", "SELECT * FROM t JOIN t2 ON"},
		{"WHERE no condition", "SELECT * FROM t WHERE"},
		{"GROUP BY no expressions", "SELECT * FROM t GROUP BY"},
		{"HAVING no condition", "SELECT * FROM t HAVING"},
		{"ORDER BY no sort expressions", "SELECT * FROM t ORDER BY"},
		{"TOP no count", "SELECT TOP"},
		{"TOP paren no expression", "SELECT TOP ("},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q): expected error, got nil", tt.sql)
			}
		})
	}
}

// TestSubqueryAndSetOpTruncations tests soft-fail error detection for truncated subquery,
// CTE, and set operation (UNION/EXCEPT/INTERSECT) scenarios.
func TestSubqueryAndSetOpTruncations(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"subquery FROM no content", "SELECT * FROM ("},
		{"CTE AS no query", "WITH cte AS ("},
		{"UNION no right query", "WITH cte AS (SELECT 1) SELECT 1 UNION"},
		{"EXCEPT no right query", "WITH cte AS (SELECT 1) SELECT 1 EXCEPT"},
		{"INTERSECT no right query", "WITH cte AS (SELECT 1) SELECT 1 INTERSECT"},
		{"UNION ALL no right query", "SELECT 1 UNION ALL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q): expected error, got nil", tt.sql)
			}
		})
	}
}

func TestDMLTruncations(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"INSERT_INTO_no_table", "INSERT INTO"},
		{"INSERT_INTO_VALUES_open_paren", "INSERT INTO t VALUES ("},
		{"INSERT_INTO_col_list_open_paren", "INSERT INTO t ("},
		{"UPDATE_no_table", "UPDATE"},
		{"UPDATE_SET_no_assignments", "UPDATE t SET"},
		{"UPDATE_SET_eq_no_value", "UPDATE t SET a ="},
		{"DELETE_FROM_no_table", "DELETE FROM"},
		{"MERGE_INTO_no_target", "MERGE INTO"},
		{"MERGE_USING_no_source", "MERGE INTO t USING"},
		{"MERGE_USING_ON_no_condition", "MERGE INTO t USING s ON"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q) expected error, got nil", tt.sql)
			}
		})
	}
}

// TestCreateTableTruncations tests that truncated CREATE TABLE statements
// return errors instead of silently succeeding (section 2.8).
func TestCreateTableTruncations(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{
			name: "CREATE TABLE with no name",
			sql:  "CREATE TABLE",
		},
		{
			name: "CREATE TABLE open paren no columns",
			sql:  "CREATE TABLE t (",
		},
		{
			name: "CREATE TABLE column name no type",
			sql:  "CREATE TABLE t (a",
		},
		{
			name: "CREATE TABLE trailing comma no next column",
			sql:  "CREATE TABLE t (a INT,",
		},
		{
			name: "CREATE TABLE CONSTRAINT consumed no name",
			sql:  "CREATE TABLE t (a INT CONSTRAINT",
		},
		{
			name: "CREATE TABLE PRIMARY consumed no KEY",
			sql:  "CREATE TABLE t (a INT PRIMARY",
		},
		{
			name: "CREATE TABLE REFERENCES consumed no table",
			sql:  "CREATE TABLE t (a INT REFERENCES",
		},
		{
			name: "CREATE TABLE DEFAULT consumed no value",
			sql:  "CREATE TABLE t (a INT DEFAULT",
		},
		{
			name: "CREATE TABLE CHECK open paren no condition",
			sql:  "CREATE TABLE t (a INT CHECK (",
		},
		{
			name: "CREATE TABLE PK open paren no columns",
			sql:  "CREATE TABLE t (CONSTRAINT pk PRIMARY KEY (",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q): expected error for truncated input, got nil", tt.sql)
			}
		})
	}
}

func TestAlterTableAndIndexTruncations(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"ALTER_TABLE_no_name", "ALTER TABLE"},
		{"ALTER_TABLE_ADD_no_col", "ALTER TABLE t ADD"},
		{"ALTER_TABLE_DROP_COLUMN_no_name", "ALTER TABLE t DROP COLUMN"},
		{"ALTER_TABLE_ALTER_COLUMN_no_name", "ALTER TABLE t ALTER COLUMN"},
		{"ALTER_TABLE_ALTER_COLUMN_no_type", "ALTER TABLE t ALTER COLUMN a"},
		{"CREATE_INDEX_no_name", "CREATE INDEX"},
		{"CREATE_INDEX_ON_no_table", "CREATE INDEX ix ON"},
		{"CREATE_INDEX_open_paren_no_cols", "CREATE INDEX ix ON t ("},
		{"CREATE_UNIQUE_INDEX_no_name", "CREATE UNIQUE INDEX"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Errorf("Parse(%q) expected error, got nil", tt.sql)
			}
		})
	}
}

// TestParseErrorEndOfInput verifies that truncated SQL produces
// "at end of input" error messages.
func TestParseErrorEndOfInput(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"SELECT_1_PLUS_truncated", "SELECT 1 +"},
		{"SELECT_star_FROM_truncated", "SELECT * FROM"},
		{"SELECT_star_FROM_t_WHERE_truncated", "SELECT * FROM t WHERE"},
		{"CREATE_TABLE_truncated", "CREATE TABLE"},
		{"IF_truncated", "IF"},
		{"SELECT_star_FROM_t_WHERE_truncated_or", "SELECT * FROM t WHERE 1 OR"},
		{"SELECT_star_FROM_t_WHERE_truncated_and", "SELECT * FROM t WHERE 1 AND"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Fatalf("Parse(%q): expected error, got nil", tt.sql)
			}
			msg := err.Error()
			if !strings.Contains(msg, "at end of input") {
				t.Errorf("Parse(%q): expected error containing %q, got %q", tt.sql, "at end of input", msg)
			}
		})
	}
}

// TestParseErrorAtOrNear verifies that invalid tokens mid-statement
// produce "at or near" error messages with the token text.
func TestParseErrorAtOrNear(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		nearText string // expected token text in the "at or near" message
	}{
		{"unexpected_paren_after_from", "SELECT 1 FROM )", ")"},
		{"unexpected_paren", "SELECT 1 ) 2", ")"},
		{"bad_token_after_table", "SELECT * FROM t WHERE )", ")"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Fatalf("Parse(%q): expected error, got nil", tt.sql)
			}
			msg := err.Error()
			expected := `at or near "` + tt.nearText + `"`
			if !strings.Contains(msg, expected) {
				t.Errorf("Parse(%q): expected error containing %q, got %q", tt.sql, expected, msg)
			}
		})
	}
}

// TestParseErrorMultiLine verifies that position information is accurate
// for multi-line SQL and error messages still contain proper context.
func TestParseErrorMultiLine(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want string // substring expected in error
	}{
		{
			// AND and OR are a search condition's, so the error is the OR
			// itself rather than the end of the text.
			"multiline_truncated",
			"SELECT\n  1\n  OR",
			`at or near "OR"`,
		},
		{
			"multiline_truncated_in_condition",
			"SELECT\n  *\nFROM t\nWHERE 1 = 1 AND",
			"at end of input",
		},
		{
			"multiline_invalid_token",
			"SELECT\n  *\nFROM t\nWHERE )",
			`at or near ")"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if err == nil {
				t.Fatalf("Parse(%q): expected error, got nil", tt.sql)
			}
			msg := err.Error()
			if !strings.Contains(msg, tt.want) {
				t.Errorf("Parse(%q): expected error containing %q, got %q", tt.sql, tt.want, msg)
			}
		})
	}
}

// TestParseErrorFields verifies the ParseError struct
// has Source field populated and Error() behaves correctly.
func TestParseErrorFields(t *testing.T) {
	// Test with Source set, position at end
	e := &ParseError{
		Message:  "syntax error at end of input",
		Position: 10,
		Source:   "SELECT 1 +",
	}
	if got := e.Error(); got != "syntax error at end of input" {
		t.Errorf("ParseError.Error() with pos at end: got %q, want %q", got, "syntax error at end of input")
	}

	// Test with Source set, position mid-input
	e2 := &ParseError{
		Message:  "syntax error",
		Position: 7,
		Source:   "SELECT ) FROM t",
	}
	got := e2.Error()
	if !strings.Contains(got, `at or near ")"`) {
		t.Errorf("ParseError.Error() with pos mid-input: got %q, want containing %q", got, `at or near ")"`)
	}

	// Test backward compatibility: no Source falls back to Message
	e3 := &ParseError{
		Message:  "some custom error",
		Position: 0,
	}
	if got := e3.Error(); got != "some custom error" {
		t.Errorf("ParseError.Error() without Source: got %q, want %q", got, "some custom error")
	}
}

// TestParseErrorExpectEnhanced verifies that expect() produces
// enhanced error messages with "at or near" context.
func TestParseErrorExpectEnhanced(t *testing.T) {
	// This SQL will fail because expect() is called for a missing token.
	// "SELECT 1 )" — the closing paren is unexpected.
	_, err := Parse("SELECT 1 )")
	if err == nil {
		t.Fatal("expected error for 'SELECT 1 )', got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "at or near") && !strings.Contains(msg, "at end of input") {
		t.Errorf("expect() error should contain 'at or near' or 'at end of input', got %q", msg)
	}
}
