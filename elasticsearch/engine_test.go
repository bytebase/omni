package elasticsearch

import (
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestEngineStatementRanges(t *testing.T) {
	for _, script := range []string{"", "# comment\n"} {
		if ranges := Engine.StatementRanges(script); ranges == nil || len(ranges) != 0 {
			t.Fatalf("StatementRanges(%q) = %#v", script, ranges)
		}
	}
	ranges := Engine.StatementRanges("GET /a/_search\n{}\n\nGET /😀/_search\n")
	want := analysis.LSPRange{Start: analysis.LSPPosition{Line: 3}, End: analysis.LSPPosition{Line: 3, Character: 15}}
	if len(ranges) != 2 || ranges[1] != want {
		t.Fatalf("StatementRanges = %+v", ranges)
	}
}

func TestEngineSplitStrict(t *testing.T) {
	for _, script := range []string{"", " \n", "# comment\n"} {
		if segments, err := Engine.SplitStrict(script); segments != nil || err != nil {
			t.Fatalf("SplitStrict(%q) = %#v, %v", script, segments, err)
		}
	}
	segments, err := Engine.SplitStrict("GET /a/_search\n{}\n\nGET /b/_doc/1")
	want := []analysis.Statement{{Text: "GET /a/_search\n{}", Start: 0, End: 17}, {Text: "GET /b/_doc/1", Start: 19, End: 32}}
	if err != nil || len(segments) != 2 || segments[0] != want[0] || segments[1] != want[1] {
		t.Fatalf("SplitStrict = %+v, %v", segments, err)
	}
	if _, err := Engine.SplitStrict("\xffGET /"); err == nil {
		t.Fatal("SplitStrict(invalid UTF-8) succeeded")
	}
}

func TestEngineDiagnose(t *testing.T) {
	if diagnostics := Engine.Diagnose("GET /a/_search\n{}"); diagnostics != nil {
		t.Fatalf("Diagnose of a valid script = %#v", diagnostics)
	}
	diagnostics := Engine.Diagnose("GET /a\n{\"a\": }\n")
	want := analysis.Diagnostic{Start: analysis.Position{Line: 2, Column: 9}, Severity: analysis.SeverityError, Message: "unexpected '}'"}
	if len(diagnostics) != 2 || diagnostics[0] != want {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
}
