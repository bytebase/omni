package analysis

import (
	"reflect"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/tidb/parser"
)

func TestEngineStatementTypes(t *testing.T) {
	list, err := parser.Parse("CREATE TABLE t (a INT); SELECT 1;")
	if err != nil {
		t.Fatal(err)
	}
	var got [][]analysis.StatementType
	for _, node := range list.Items {
		got = append(got, Engine.StatementTypes(analysis.ParsedStatement{Node: node}))
	}
	want := [][]analysis.StatementType{{analysis.CreateTable}, {analysis.StatementTypeUnspecified}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("StatementTypes = %v, want %v", got, want)
	}
	if got := Engine.StatementTypes(analysis.ParsedStatement{}); !reflect.DeepEqual(got, []analysis.StatementType{analysis.StatementTypeUnspecified}) {
		t.Fatalf("StatementTypes of no node = %v", got)
	}
}
