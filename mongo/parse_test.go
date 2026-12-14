package mongo

import "testing"

func TestParseStatementStart(t *testing.T) {
	statements, err := Parse("show dbs; // é\n  show collections")
	if err != nil || len(statements) != 2 {
		t.Fatalf("Parse = %+v, %v, want two statements", statements, err)
	}
	for i, want := range []Position{{Line: 1, Column: 1}, {Line: 2, Column: 3}} {
		if statements[i].Empty() || statements[i].Start != want {
			t.Errorf("statement %d = %+v, want it at %+v", i, statements[i], want)
		}
	}
}
