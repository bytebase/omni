package completion

import (
	_ "embed"
	"strings"
	"sync"
)

// functionsTSV lists the functions of a SQL warehouse, as
// TestFunctionsMatchTheServer records them.
//
//go:embed functions.tsv
var functionsTSV string

type builtin struct {
	name string
	// scalar and table say where the function is called: in an expression, in a
	// FROM clause, or both.
	scalar, table bool
}

// operators are the names the warehouse lists that a query writes as operators.
var operators = map[string]bool{
	"and": true, "or": true, "not": true, "in": true, "between": true, "case": true, "when": true, "div": true,
}

var builtins = sync.OnceValue(func() []builtin {
	var out []builtin
	for line := range strings.Lines(functionsTSV) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		name, use, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if operators[name] {
			continue
		}
		out = append(out, builtin{name: name, scalar: use == "scalar" || use == "both", table: use == "table" || use == "both"})
	}
	return out
})
