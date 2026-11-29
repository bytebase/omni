package analysis

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/cosmosdb/parser"
)

func TestEngineSplitStrict(t *testing.T) {
	if segments, err := Engine.SplitStrict(" \n\t"); segments != nil || err != nil {
		t.Fatalf("SplitStrict(blank) = %#v, %v", segments, err)
	}
	segments, err := Engine.SplitStrict("\n  SELECT 1 \n")
	want := []analysis.Statement{{Text: "SELECT 1", Start: 3, End: 11}}
	if err != nil || len(segments) != 1 || segments[0] != want[0] {
		t.Fatalf("SplitStrict = %+v, %v", segments, err)
	}
	var parseErr *parser.ParseError
	if _, err := Engine.SplitStrict("SELECT 1; SELECT 2"); !errors.As(err, &parseErr) {
		t.Fatalf("SplitStrict(two queries) error = %v", err)
	}
}

func TestEngineValidateQuery(t *testing.T) {
	for _, script := range []string{"", "SELECT * FROM c", "SELECT c.id FROM c WHERE c.a = 1"} {
		if readOnly, returnsData, err := Engine.ValidateQuery(script); err != nil || !readOnly || !returnsData {
			t.Fatalf("ValidateQuery(%q) = %v %v %v", script, readOnly, returnsData, err)
		}
	}
	readOnly, returnsData, err := Engine.ValidateQuery("SELECT FROM")
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) || readOnly || returnsData {
		t.Fatalf("ValidateQuery(invalid) = %v %v %v", readOnly, returnsData, err)
	}
}
