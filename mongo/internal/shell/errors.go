package shell

import "fmt"

// ParseError represents a syntax error during parsing.
type ParseError struct {
	Line    int
	Column  int
	Message string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("parse error at line %d, column %d: %s", e.Line, e.Column, e.Message)
}

// UnsupportedOperationError represents an operation this package does not run.
type UnsupportedOperationError struct {
	Operation string
}

func (e *UnsupportedOperationError) Error() string {
	return fmt.Sprintf("unsupported operation: %s", e.Operation)
}

// UnsupportedOptionError represents an unsupported option in a supported method.
type UnsupportedOptionError struct {
	Method string
	Option string
}

func (e *UnsupportedOptionError) Error() string {
	return fmt.Sprintf("unsupported option '%s' in %s", e.Option, e.Method)
}
