package analysis

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestEngineSplitKeepsEmptySegments(t *testing.T) {
	script := "SELECT 1;\n;"
	segments, err := Engine.Split(script)
	if err != nil {
		t.Fatal(err)
	}
	if len(segments) != 2 || segments[0].Text != "SELECT 1;" || !segments[1].Empty {
		t.Fatalf("Split = %+v", segments)
	}
	for _, s := range segments {
		if script[s.Start:s.End] != s.Text {
			t.Fatalf("segment %+v does not tile the script", s)
		}
	}
}

func TestEngineExplainIgnoresFormat(t *testing.T) {
	for _, format := range []analysis.ExplainFormat{analysis.ExplainFormatDefault, analysis.ExplainFormatJSON} {
		if got, err := Engine.Explain("SELECT 1", format); err != nil || got != "EXPLAIN FORMATTED SELECT 1" {
			t.Fatalf("Explain(%d) = %q, %v", format, got, err)
		}
	}
}

func TestEngineValidateQuery(t *testing.T) {
	var validator analysis.QueryValidator = Engine
	for _, tc := range []struct {
		script      string
		readOnly    bool
		returnsData bool
	}{
		{"SELECT 1", true, true},
		{"SHOW TABLES", true, true},
		{"DROP TABLE t", false, false},
		{"INSERT INTO t VALUES (1)", false, false},
		{"SELECT 1; DELETE FROM t", false, false},
	} {
		readOnly, returnsData, err := validator.ValidateQuery(tc.script)
		if err != nil || readOnly != tc.readOnly || returnsData != tc.returnsData {
			t.Errorf("ValidateQuery(%q) = %v, %v, %v; want %v, %v", tc.script, readOnly, returnsData, err, tc.readOnly, tc.returnsData)
		}
	}
}

func TestEngineValidateQuerySyntaxError(t *testing.T) {
	_, _, err := Engine.ValidateQuery("SELECT 1;\nSELECT * FROM (")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("ValidateQuery error = %T %v, want *analysis.SyntaxError", err, err)
	}
	if syntaxErr.Position.Line != 2 {
		t.Fatalf("ValidateQuery error position = %+v, want line 2", syntaxErr.Position)
	}
}
