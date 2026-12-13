package analysis

import (
	"reflect"
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestEngineStatementTypes(t *testing.T) {
	parsed, err := Engine.Parse("CREATE TABLE t (a INT); CREATE MATERIALIZED VIEW mv AS SELECT 1; SELECT 1;")
	if err != nil {
		t.Fatal(err)
	}
	var got [][]analysis.StatementType
	for _, statement := range parsed {
		got = append(got, Engine.StatementTypes(statement))
	}
	want := [][]analysis.StatementType{{analysis.CreateTable}, {analysis.CreateView}, {analysis.StatementTypeUnspecified}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("StatementTypes = %v, want %v", got, want)
	}
	if got := Engine.StatementTypes(analysis.ParsedStatement{}); !reflect.DeepEqual(got, []analysis.StatementType{analysis.StatementTypeUnspecified}) {
		t.Fatalf("StatementTypes of no node = %v", got)
	}
}
