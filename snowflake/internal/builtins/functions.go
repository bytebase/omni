// Package builtins holds Snowflake's built-in functions.
package builtins

import (
	_ "embed"
	"strings"
	"sync"
)

// functionsTSV is Snowflake's function index as
// snowflake/completion/cmd/docsfunctions recorded it.
//
//go:embed functions.tsv
var functionsTSV string

// Function is a built-in function.
type Function struct {
	Name    string
	Schema  string // the schema an account needs in the call, usually empty
	Comment string
}

// Functions returns the functions of functionsTSV.
var Functions = sync.OnceValue(func() []Function {
	var out []Function
	for _, line := range strings.Split(functionsTSV, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		row := strings.SplitN(line, "\t", 3)
		out = append(out, Function{Name: row[0], Schema: row[1], Comment: row[2]})
	}
	return out
})
