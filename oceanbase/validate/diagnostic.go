package validate

import nodes "github.com/bytebase/omni/oceanbase/ast"

// Diagnostic is one error OceanBase refuses a stored program with.
type Diagnostic struct {
	Code    string    // stable machine-readable code, e.g. "undeclared_variable"
	Errno   int       // the error number OceanBase answers, whose SQLSTATE is 42000
	Message string    // what is wrong
	Name    string    // the name it is wrong with, "" for an error that names none
	Loc     nodes.Loc // what the error is about, within the parsed text
}
