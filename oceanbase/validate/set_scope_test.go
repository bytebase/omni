package validate

import (
	"testing"

	"github.com/bytebase/omni/oceanbase/parser"
)

// TestSetAssignmentScope checks which SET targets count as a routine's local variables.
// OceanBase's grammar gives each assignment a scope of its own, so none carries.
func TestSetAssignmentScope(t *testing.T) {
	for _, tc := range []struct {
		body string
		want string // the undeclared variable reported, "" for none
	}{
		{"SET nope = 1", "nope"},
		{"SET @a = 1, nope = 2", "nope"},
		{"SET GLOBAL nope = 1", "nope"},
		{"DECLARE x INT; SET x = 1, SESSION x = 2", "x"},
		{"DECLARE x INT; SET SESSION sql_mode = '', x = 3", ""},
		{"SET SESSION sql_mode = '', nope = 3", "nope"},
		{"DECLARE x INT; SET x = 1, GLOBAL sql_mode = ''", ""},
	} {
		t.Run(tc.body, func(t *testing.T) {
			list, err := parser.Parse("CREATE PROCEDURE p() BEGIN " + tc.body + "; END")
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			if found := Validate(list, Options{}); len(found) > 0 {
				got = found[0].Name
			}
			if got != tc.want {
				t.Errorf("reported %q, want %q", got, tc.want)
			}
		})
	}
}
