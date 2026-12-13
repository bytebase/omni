package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
)

// Unit tests for the pipe syntax's analysis: the classification and statement
// type a pipe statement carries, and the query span it yields. A read-only
// pipeline is a Select; a pipeline that writes is DML or DDL; a suffix-only
// statement's output columns cannot be resolved (the input table is implicit),
// so its span fails closed while still recording the tables its operators name.

func TestClassifyPipe(t *testing.T) {
	tests := []struct {
		sql  string
		want analysis.QueryType
	}{
		{"SELECT 1 |> WHERE true", analysis.Select},
		{"SELECT x FROM t |> AGGREGATE COUNT(*) GROUP BY x", analysis.Select},
		// A CALL argument that names a table is an access, so a system table
		// beside it does not make the query a system-only read.
		{"SELECT * FROM INFORMATION_SCHEMA.TABLES |> CALL f(TABLE secret)", analysis.Select},
		{"SELECT * FROM INFORMATION_SCHEMA.TABLES |> UNION ALL TABLE f(TABLE secret)", analysis.Select},
		{"|> AGGREGATE", analysis.Select},
		{"|> WHERE x > 1 |> DISTINCT", analysis.Select},
		// DESCRIBE takes no pipe suffix, so the text does not parse.
		{"DESCRIBE t |> AGGREGATE COUNT(*)", analysis.QueryTypeUnknown},
		// A piped statement merges its head's classification with the suffix's:
		// a suffix may read user tables after SHOW, and a piped CALL still runs
		// code.
		{"SHOW TABLES |> WHERE true", analysis.Select},
		{"CALL p() |> WHERE true", analysis.DML},
		{"|> INSERT t", analysis.DML},
		{"SELECT 1 |> INSERT t", analysis.DML},
		{"|> CREATE TABLE t (x INT64)", analysis.DDL},
		{"SELECT 1 |> IF true THEN (|> INSERT t) ELSE (|> DISTINCT)", analysis.DML},
		{"|> TEE (|> INSERT t), (|> DISTINCT)", analysis.DML},
		// A path that changes schema makes the statement DDL even when another
		// path writes rows.
		{"|> IF true THEN (|> INSERT t) ELSE (|> CREATE TABLE u (x INT64))", analysis.DDL},
		{"|> FORK (|> CREATE TABLE u (x INT64)), (|> INSERT t)", analysis.DDL},
		// EXPORT DATA writes outside the database.
		{"|> EXPORT DATA OPTIONS(uri = 'x')", analysis.DML},
		{"SELECT 1 |> EXPORT DATA OPTIONS(uri = 'x')", analysis.DML},
	}
	for _, tc := range tests {
		if got := classifySQL(tc.sql); got != tc.want {
			t.Errorf("ClassifySQL(%q) = %v, want %v", tc.sql, got, tc.want)
		}
	}
}

func TestStatementTypeOfPipe(t *testing.T) {
	tests := []struct {
		sql  string
		want analysis.StatementType
	}{
		{"SELECT 1 |> WHERE true", analysis.StatementTypeUnspecified},
		{"|> AGGREGATE", analysis.StatementTypeUnspecified},
		{"|> INSERT t", analysis.Insert},
		{"SELECT 1 |> INSERT t", analysis.Insert},
		{"|> CREATE TABLE t (x INT64)", analysis.CreateTable},
		{"|> IF true THEN (|> INSERT t) ELSE (|> DISTINCT)", analysis.Insert},
		{"|> IF true THEN (|> INSERT t) ELSE (|> CREATE TABLE u (x INT64))", analysis.StatementTypeUnspecified},
		{"|> IF true THEN (|> INSERT t) ELSEIF false THEN (|> CREATE TABLE u (x INT64)) ELSE (|> INSERT v)", analysis.StatementTypeUnspecified},
	}
	for _, tc := range tests {
		file, err := parseFile(tc.sql)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.sql, err)
		}
		if got := statementTypeOf(file.Stmts[0]); got != tc.want {
			t.Errorf("StatementTypeOf(%q) = %v, want %v", tc.sql, got, tc.want)
		}
	}
}

func TestSyntacticQuerySpanPipe(t *testing.T) {
	t.Run("a row-only suffix keeps the projection", func(t *testing.T) {
		span, err := syntacticQuerySpan("SELECT x FROM t |> WHERE x > 1 |> ORDER BY x |> LIMIT 5")
		if err != nil {
			t.Fatalf("syntacticQuerySpan: %v", err)
		}
		if got := resultNames(span); len(got) != 1 || got[0] != "x" {
			t.Errorf("results = %v, want [x]", got)
		}
		if got := tableNames(span); len(got) != 1 || got[0] != "t" {
			t.Errorf("tables = %v, want [t]", got)
		}
	})

	t.Run("a sample's embedded query is walked", func(t *testing.T) {
		sql := "SELECT * FROM INFORMATION_SCHEMA.TABLES |> TABLESAMPLE SYSTEM (10 PERCENT PARTITION BY (SELECT x FROM secret))"
		span, err := syntacticQuerySpan(sql)
		if err != nil {
			t.Fatalf("syntacticQuerySpan: %v", err)
		}
		found := false
		for _, name := range tableNames(span) {
			if name == "secret" {
				found = true
			}
		}
		if !found {
			t.Errorf("tables = %v, want secret", tableNames(span))
		}
	})

	t.Run("a projection-changing suffix fails closed", func(t *testing.T) {
		for _, sql := range []string{
			"SELECT secret FROM t |> EXTEND secret AS copy",
			"SELECT x FROM t |> JOIN u ON true",
			"SELECT x FROM t |> SELECT x AS y",
			"SELECT x FROM t |> DROP x",
			"SELECT x FROM t |> AGGREGATE COUNT(*)",
		} {
			if _, err := syntacticQuerySpan(sql); err == nil {
				t.Errorf("syntacticQuerySpan(%q) returned a span; want fail closed", sql)
			}
		}
	})

	t.Run("a suffix-only statement fails closed", func(t *testing.T) {
		if _, err := syntacticQuerySpan("|> JOIN u ON true"); err == nil {
			t.Fatalf("syntacticQuerySpan accepted a suffix-only statement; want fail closed")
		}
	})

	t.Run("a statement followed by a suffix fails closed", func(t *testing.T) {
		if _, err := syntacticQuerySpan("DESCRIBE t |> AGGREGATE"); err == nil {
			t.Fatalf("syntacticQuerySpan accepted a piped DESCRIBE; want fail closed")
		}
	})

	t.Run("a pipe INSERT is DML", func(t *testing.T) {
		if got := classifySQL("|> INSERT t (x)"); got != analysis.DML {
			t.Errorf("ClassifySQL = %v, want DML", got)
		}
	})

	t.Run("a piped CALL keeps the head's DML classification", func(t *testing.T) {
		if got := classifySQL("CALL p() |> WHERE true"); got != analysis.DML {
			t.Errorf("ClassifySQL = %v, want DML", got)
		}
		file, err := parseFile("CALL p() |> WHERE true")
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		if got := statementTypeOf(file.Stmts[0]); got != analysis.Execute {
			t.Errorf("StatementTypeOf = %v, want Execute", got)
		}
	})
}
