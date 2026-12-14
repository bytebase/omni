package analysis

import (
	"testing"
)

func TestValidateQueryExplainAndViews(t *testing.T) {
	cases := []struct {
		name      string
		statement string
		readOnly  bool
		readsRows bool
	}{
		{name: "explain ast select", statement: "EXPLAIN AST SELECT 1", readOnly: true, readsRows: true},
		{name: "explain ast show", statement: "EXPLAIN AST SHOW TABLES", readOnly: true, readsRows: true},
		{name: "explain table override", statement: "EXPLAIN TABLE OVERRIDE db.t", readOnly: true, readsRows: true},
		{name: "explain current transaction", statement: "EXPLAIN CURRENT TRANSACTION", readOnly: true, readsRows: true},
		{name: "explain ast drop does not execute", statement: "EXPLAIN AST DROP TABLE t", readOnly: true, readsRows: true},
		{name: "explain analyze rejected as executing", statement: "EXPLAIN ANALYZE SELECT 1", readOnly: false, readsRows: true},
		{name: "explain into outfile rejected", statement: "EXPLAIN SELECT 1 INTO OUTFILE '/tmp/plan.txt'", readOnly: false, readsRows: false},
		{name: "describe into outfile rejected", statement: "DESCRIBE TABLE t INTO OUTFILE '/tmp/desc.txt'", readOnly: false, readsRows: false},
		{name: "create materialized view engine order by", statement: "CREATE MATERIALIZED VIEW mv_own ENGINE = MergeTree ORDER BY id AS SELECT id FROM src;", readOnly: false, readsRows: false},
		{name: "create view with comment", statement: "CREATE VIEW v AS SELECT id FROM src COMMENT 'view note';", readOnly: false, readsRows: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ro, rd, err := Engine.ValidateQuery(tc.statement)
			if err != nil {
				t.Fatalf("ValidateQuery(%q) unexpected error: %v", tc.statement, err)
			}
			if ro != tc.readOnly || rd != tc.readOnly {
				t.Errorf("ValidateQuery(%q) = (%v, %v), want (%v, %v)", tc.statement, ro, rd, tc.readOnly, tc.readOnly)
			}
			rows, err := StatementReadsRows(tc.statement)
			if err != nil {
				t.Fatalf("StatementReadsRows(%q) unexpected error: %v", tc.statement, err)
			}
			if rows != tc.readsRows {
				t.Errorf("StatementReadsRows(%q) = %v, want %v", tc.statement, rows, tc.readsRows)
			}
		})
	}
}

func TestPlanFormatAndTrimStatement(t *testing.T) {
	for _, tc := range []struct {
		statement string
		format    string
		ok        bool
	}{
		{"SELECT 1", "", false},
		{"EXPLAIN SELECT 1", "TEXT", true},
		{"EXPLAIN json = 1 SELECT 1", "JSON", true},
		{"EXPLAIN CURRENT TRANSACTION", "TEXT", true},
	} {
		format, ok := planFormat(tc.statement)
		if ok != tc.ok || format != tc.format {
			t.Errorf("PlanFormat(%q) = (%q, %v), want (%q, %v)", tc.statement, format, ok, tc.format, tc.ok)
		}
	}

	for _, tc := range []struct{ in, want string }{
		{"  SELECT 1;  ", "SELECT 1"},
		{"\nSELECT 1;;;\n", "SELECT 1"},
		{"  ", ""},
		{";;", ""},
	} {
		if got := trimStatement(tc.in); got != tc.want {
			t.Errorf("TrimStatement(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
