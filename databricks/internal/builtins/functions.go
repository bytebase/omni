// Package builtins holds the built-in functions of a SQL warehouse.
package builtins

import (
	_ "embed"
	"strings"
	"sync"
)

// functionsTSV lists the functions of a SQL warehouse, as
// databricks/completion's TestFunctionsMatchTheServer records them.
//
//go:embed functions.tsv
var functionsTSV string

// Function is a built-in function.
type Function struct {
	Name string
	// Scalar and Table say where the function is called: in an expression, in a
	// FROM clause, or both.
	Scalar, Table bool
}

// operators are the names the warehouse lists that a query writes as operators.
var operators = map[string]bool{
	"and": true, "or": true, "not": true, "in": true, "between": true, "case": true, "when": true, "div": true,
}

// Functions returns the functions the warehouse lists.
var Functions = sync.OnceValue(func() []Function {
	var out []Function
	for line := range strings.Lines(functionsTSV) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		name, use, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if operators[name] {
			continue
		}
		out = append(out, Function{Name: name, Scalar: use == "scalar" || use == "both", Table: use == "table" || use == "both"})
	}
	return out
})

var names = sync.OnceValue(func() map[string]bool {
	// The grammar has these, which the warehouse does not list (SqlBaseParser.g4,
	// primaryExpression and relationPrimary).
	set := map[string]bool{
		"timestampadd": true, "timestampdiff": true, "timediff": true, "json_value": true, "json_exists": true,
		"json_query": true, "json_array": true, "json_table": true, "unnest": true,
		// It is an operator that can be called as a function too.
		"div": true,
	}
	for _, f := range Functions() {
		if f.Scalar || f.Table { // the warehouse lists some that no query can call
			set[f.Name] = true
		}
	}
	return set
})

// Has reports whether name, in lower case, is a built-in function.
func Has(name string) bool { return names()[name] }
