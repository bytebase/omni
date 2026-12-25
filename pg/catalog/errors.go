package catalog

import (
	"errors"
	"fmt"
	"strings"
)

// Warning represents a non-fatal notice emitted during DDL processing,
// analogous to PostgreSQL's NOTICE/WARNING messages.
type Warning struct {
	Code    string // SQLSTATE code
	Message string
}

// SQLSTATE warning codes matching PostgreSQL.
const (
	CodeWarning     = "01000" // generic warning
	CodeWarningSkip = "00000" // IF NOT EXISTS / IF EXISTS skipped
)

// codeNotice is the SQLSTATE of a NOTICE that names no condition.
const codeNotice = "00000"

// SQLSTATE error codes matching PostgreSQL.
const (
	CodeDuplicateSchema              = "42P06"
	CodeDuplicateTable               = "42P07"
	CodeDuplicateColumn              = "42701"
	CodeDuplicateObject              = "42710"
	CodeUndefinedSchema              = "3F000"
	CodeUndefinedTable               = "42P01"
	CodeUndefinedColumn              = "42703"
	CodeUndefinedObject              = "42704"
	CodeSchemaNotEmpty               = "2BP01"
	CodeDependentObjects             = "2BP01"
	CodeWrongObjectType              = "42809"
	CodeInvalidTextRepresentation    = "22P02"
	CodeInvalidDatetimeFormat        = "22007"
	CodeNumericValueOutOfRange       = "22003"
	CodeInvalidParameterValue        = "22023"
	CodeInvalidFK                    = "42830"
	CodeInvalidTableDefinition       = "42P16"
	CodeDuplicatePKey                = "42P16" // same SQLSTATE as InvalidTableDefinition
	CodeDatatypeMismatch             = "42804"
	CodeErrorInAssignment            = "22005"
	CodeCannotCoerce                 = "42846"
	CodeUndefinedFunction            = "42883"
	CodeAmbiguousColumn              = "42702"
	CodeAmbiguousFunction            = "42725"
	CodeAmbiguousAlias               = "42P09"
	CodeGroupingError                = "42803"
	CodeWindowingError               = "42P20"
	CodeInvalidRecursion             = "42P19"
	CodeInvalidColumnDefinition      = "42611"
	CodeTooManyColumns               = "54011"
	CodeFeatureNotSupported          = "0A000"
	CodeDuplicateFunction            = "42723"
	CodeInvalidObjectDefinition      = "42P17"
	CodeInvalidName                  = "42602"
	CodeNameTooLong                  = "42622"
	CodeSyntaxError                  = "42601"
	CodeInvalidFunctionDefinition    = "42P13"
	CodeCheckViolation               = "23514"
	CodeNotNullViolation             = "23502"
	CodeForeignKeyViolation          = "23503"
	CodeUniqueViolation              = "23505"
	CodeIndeterminateDatatype        = "42P18"
	CodeIndeterminateCollation       = "42P22"
	CodeCollationMismatch            = "42P21"
	CodeInvalidColumnReference       = "42P10"
	CodeObjectNotInPrerequisiteState = "55000"
	CodeInvalidSchemaDefinition      = "42P15"
	CodeFDWNoSchemas                 = "HV00P"
	CodeCantChangeRuntimeParam       = "55P02"
	CodeGeneratedAlways              = "428C9"
	CodeInsufficientPrivilege        = "42501"
	CodeInternalError                = "XX000"
	CodeInvalidGrantOperation        = "0LP01"
	CodeProgramLimitExceeded         = "54000"
	CodeStatementTooComplex          = "54001"
	CodeTooManyArguments             = "54023"
	CodeReservedName                 = "42939"
	CodeRaiseException               = "P0001"
	CodeActiveSQLTransaction         = "25001"
	CodeInvalidCatalogName           = "3D000"
	CodeInvalidSQLStatementName      = "26000"
	CodeDuplicatePstatement          = "42P05"
	CodeDuplicateAlias               = "42712"
	CodeUndefinedParameter           = "42P02"
	CodeAmbiguousParameter           = "42P08"
)

// Error represents a PostgreSQL-compatible error with an SQLSTATE code.
type Error struct {
	Code    string
	Message string
	// InCall marks a refusal of a statement a CALL's procedure body runs,
	// rather than of the CALL itself.
	InCall bool
	// notFound marks a refusal that a lookup PostgreSQL makes with
	// missing_ok answers with nothing found instead, as it answers a %TYPE
	// reference to a column the relation lacks (missingObject).
	notFound bool
	// schema is the schema a 3F000 refusal names.
	schema string
	// shell marks a refusal of a shell type or operator the catalog holds,
	// which a statement made, not one a snapshot may lack.
	shell bool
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

// errColumnAlreadyExists is the ALTER TABLE ADD COLUMN / RENAME COLUMN
// collision against a column the relation already has.
// pg: src/backend/commands/tablecmds.c — check_for_column_name_collision
func errColumnAlreadyExists(colName, relName string) error {
	return &Error{Code: CodeDuplicateColumn, Message: fmt.Sprintf("column %q of relation %q already exists", colName, relName)}
}

func errUndefinedSchema(name string) error {
	return &Error{Code: CodeUndefinedSchema, Message: fmt.Sprintf("schema %q does not exist", name), schema: name}
}

func errUndefinedTable(name string) error {
	return &Error{Code: CodeUndefinedTable, Message: fmt.Sprintf("relation %q does not exist", name)}
}

func errUndefinedType(name string) error {
	return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type %q does not exist", name)}
}

func errSchemaNotEmpty(name string) error {
	return &Error{Code: CodeSchemaNotEmpty, Message: fmt.Sprintf("cannot drop schema %q because other objects depend on it", name)}
}

func errInvalidParameterValue(msg string) error {
	return &Error{Code: CodeInvalidParameterValue, Message: msg}
}

func errDuplicateObject(kind, name string) error {
	return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("%s %q already exists", kind, name)}
}

func errUndefinedColumn(name string) error {
	return &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q does not exist", name)}
}

func errInvalidFK(msg string) error {
	return &Error{Code: CodeInvalidFK, Message: msg}
}

func errDuplicatePKey(table string) error {
	return &Error{Code: CodeDuplicatePKey, Message: fmt.Sprintf("multiple primary keys for table %q are not allowed", table)}
}

func errDatatypeMismatch(msg string) error {
	return &Error{Code: CodeDatatypeMismatch, Message: msg}
}

func errDependentObjects(kind, name string) error {
	return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop %s %q because other objects depend on it", kind, name)}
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

func errAmbiguousFunction(name string) error {
	return &Error{Code: CodeAmbiguousFunction, Message: fmt.Sprintf("function %q is not unique", name)}
}

func errDuplicateFunction(name string) error {
	return &Error{Code: CodeDuplicateFunction, Message: fmt.Sprintf("function %q already exists", name)}
}

func errInvalidObjectDefinition(msg string) error {
	return &Error{Code: CodeInvalidObjectDefinition, Message: msg}
}

func errUndefinedObject(kind, name string) error {
	return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("%s %q does not exist", kind, name)}
}

// errInvalidCatalogName reports a database this catalog does not hold.
//
// pg: src/backend/utils/cache/lsyscache.c — get_database_oid
func errInvalidCatalogName(name string) error {
	return &Error{Code: CodeInvalidCatalogName, Message: fmt.Sprintf("database %q does not exist", name)}
}

func errWrongObjectType(name, expected string) error {
	return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not %s", name, expected)}
}

func errInvalidFunctionDefinition(msg string) *Error {
	return &Error{Code: CodeInvalidFunctionDefinition, Message: msg}
}

// missingObject reports whether err is a lookup failure an IF EXISTS form
// skips: no such relation, index, object or schema. A name that holds another
// kind of object is not missing, and PostgreSQL refuses it even with IF
// EXISTS.
func missingObject(err error) bool {
	var e *Error
	if !errors.As(err, &e) {
		return false
	}
	switch e.Code {
	case CodeUndefinedTable, CodeUndefinedObject, CodeUndefinedSchema, CodeUndefinedFunction:
		return true
	}
	return e.notFound
}
func errUndefinedTrigger(trigName, tableName string) error {
	return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("trigger %q on relation %q does not exist", trigName, tableName)}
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
