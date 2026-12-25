package catalog

import (
	"fmt"
	"strings"
)

// SQLSTATE error codes matching PostgreSQL.
const (
	CodeDuplicateSchema           = "42P06"
	CodeDuplicateTable            = "42P07"
	CodeDuplicateColumn           = "42701"
	CodeUndefinedSchema           = "3F000"
	CodeUndefinedTable            = "42P01"
	CodeUndefinedColumn           = "42703"
	CodeUndefinedObject           = "42704"
	CodeWrongObjectType           = "42809"
	CodeInvalidParameterValue     = "22023"
	CodeInvalidTableDefinition    = "42P16"
	CodeDatatypeMismatch          = "42804"
	CodeUndefinedFunction         = "42883"
	CodeAmbiguousColumn           = "42702"
	CodeGroupingError             = "42803"
	CodeWindowingError            = "42P20"
	CodeInvalidColumnDefinition   = "42611"
	CodeTooManyColumns            = "54011"
	CodeFeatureNotSupported       = "0A000"
	CodeDuplicateFunction         = "42723"
	CodeInvalidObjectDefinition   = "42P17"
	CodeSyntaxError               = "42601"
	CodeInvalidFunctionDefinition = "42P13"
	CodeIndeterminateCollation    = "42P22"
	CodeCollationMismatch         = "42P21"
	CodeInvalidColumnReference    = "42P10"
	CodeReservedName              = "42939"
)

// Error represents a PostgreSQL-compatible error with an SQLSTATE code.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("ERROR: %s (SQLSTATE %s)", e.Message, e.Code)
}

func errDuplicateSchema(name string) error {
	return &Error{Code: CodeDuplicateSchema, Message: fmt.Sprintf("schema %q already exists", name)}
}

func errDuplicateTable(name string) error {
	return &Error{Code: CodeDuplicateTable, Message: fmt.Sprintf("relation %q already exists", name)}
}

func errDuplicateColumn(name string) error {
	return &Error{Code: CodeDuplicateColumn, Message: fmt.Sprintf("column %q specified more than once", name)}
}

func errUndefinedSchema(name string) error {
	return &Error{Code: CodeUndefinedSchema, Message: fmt.Sprintf("schema %q does not exist", name)}
}

func errUndefinedTable(name string) error {
	return &Error{Code: CodeUndefinedTable, Message: fmt.Sprintf("relation %q does not exist", name)}
}

func errUndefinedType(name string) error {
	return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type %q does not exist", name)}
}

func errInvalidParameterValue(msg string) error {
	return &Error{Code: CodeInvalidParameterValue, Message: msg}
}

func errUndefinedColumn(name string) error {
	return &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q does not exist", name)}
}

func errDatatypeMismatch(msg string) error {
	return &Error{Code: CodeDatatypeMismatch, Message: msg}
}

// errUndefinedFunction refuses a function of a name and argument types that
// does not exist, naming the types as func_signature_string does.
//
// pg: src/backend/parser/parse_func.c — func_signature_string
func (c *Catalog) errUndefinedFunction(name string, argTypes []uint32) error {
	names := make([]string, len(argTypes))
	for i, t := range argTypes {
		names[i] = c.formatType(t, -1)
	}
	return &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("function %s(%s) does not exist", name, strings.Join(names, ", "))}
}

func errAmbiguousColumn(name string) error {
	return &Error{Code: CodeAmbiguousColumn, Message: fmt.Sprintf("column reference %q is ambiguous", name)}
}

func errDuplicateFunction(name string) error {
	return &Error{Code: CodeDuplicateFunction, Message: fmt.Sprintf("function %q already exists", name)}
}

func errInvalidObjectDefinition(msg string) error {
	return &Error{Code: CodeInvalidObjectDefinition, Message: msg}
}

func errInvalidFunctionDefinition(msg string) *Error {
	return &Error{Code: CodeInvalidFunctionDefinition, Message: msg}
}
func oidListString(oids []uint32) string {
	s := ""
	for i, o := range oids {
		if i > 0 {
			s += ", "
		}
		s += fmt.Sprintf("%d", o)
	}
	return s
}
