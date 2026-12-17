package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

type Error struct {
	Code     int
	SQLState string
	Message  string
}

func (e *Error) Error() string {
	return fmt.Sprintf("ERROR %d (%s): %s", e.Code, e.SQLState, e.Message)
}

const (
	ErrDupDatabase                       = 1007
	ErrUnknownDatabase                   = 1049
	ErrDupTable                          = 1050
	ErrUnknownTable                      = 1051
	ErrDupColumn                         = 1060
	ErrDupKeyName                        = 1061
	ErrDupEntry                          = 1062
	ErrMultiplePriKey                    = 1068
	ErrInvalidDefault                    = 1067
	ErrIncorrectTableDefinition          = 1075
	ErrNoSuchTable                       = 1146
	ErrNoSuchColumn                      = 1054
	ErrNoDatabaseSelected                = 1046
	ErrCantRemoveAllFields               = 1090
	ErrDupIndex                          = 1831
	ErrFKNoRefTable                      = 1824 // MySQL's: OceanBase answers 1146, and 1215 for the next two
	ErrCantDropKey                       = 1091
	ErrCheckConstraintViolated           = 3819
	ErrFKCannotDropParent                = 3730
	ErrFKMissingIndex                    = 1822
	ErrFKIncompatibleColumns             = 3780
	ErrNoSuchFunction                    = 1305
	ErrNoSuchProcedure                   = 1305
	ErrDupFunction                       = 1304
	ErrDupProcedure                      = 1304
	ErrNoSuchTrigger                     = 1360
	ErrDupTrigger                        = 5734 // OceanBase's own: trigger '<name>' already exist (MySQL answers 1359)
	ErrTriggerInWrongSchema              = 1435
	ErrReferencedTriggerNotFound         = 3011
	ErrNoSuchEvent                       = 1539
	ErrDupEvent                          = 1537
	ErrEventSameName                     = 1551
	ErrWrongValue                        = 1525
	ErrFKCannotUseVirtualColumn          = 3104
	ErrUnsupportedGeneratedStorageChange = 3106
	ErrDependentByGenCol                 = 3108
	ErrWrongArguments                    = 1210
	ErrWrongNameForIndex                 = 1280
	ErrInvalidOnUpdate                   = 1294
	ErrTooBigPrecision                   = 1426
	ErrInvalidYearColumnLength           = 1818
	ErrFKDupName                         = 1826
	ErrDupKey                            = 1022
	ErrCannotAddForeign                  = 1215
	ErrOBColumnNotFound                  = 5031 // OceanBase's own: Column not found
	ErrCheckConstraintNotAllowed         = 3815
	ErrCheckConstraintDupName            = 3822

	// View query and expression semantic error codes (oceanbase-ce 4.3.5.6).
	ErrNoTablesUsed                = 1096
	ErrUnknownTableInFieldList     = 1109
	ErrUnknownCharacterSet         = 1115
	ErrOBSyntaxError               = 1149
	ErrWrongUsage                  = 1234
	ErrNotSupportedYet             = 1235
	ErrUnknownCollation            = 1273
	ErrViewSelectVariable          = 1351
	ErrViewSelectInto              = 1350
	ErrWrongParamCount             = 1582
	ErrWindowRangeFrameNumericType = 3596
	ErrEmptyRowInTVC               = 3942
	ErrDefaultAsValInTVC           = 3943
	ErrOBUnknownHint               = 5063
	ErrOBJSONPathSyntax            = 5454
	ErrOBDistinctNotAllowed        = 5798
	ErrOBRemoteDBNotFound          = 5835
	ErrOBWindowNotDefined          = 5929
)

var sqlStateMap = map[int]string{
	ErrDupDatabase:                       "HY000",
	ErrUnknownDatabase:                   "42000",
	ErrDupTable:                          "42S01",
	ErrUnknownTable:                      "42S02",
	ErrDupColumn:                         "42S21",
	ErrDupKeyName:                        "42000",
	ErrDupEntry:                          "23000",
	ErrDupKey:                            "23000",
	ErrMultiplePriKey:                    "42000",
	ErrInvalidDefault:                    "42000",
	ErrIncorrectTableDefinition:          "42000",
	ErrNoSuchTable:                       "42S02",
	ErrNoSuchColumn:                      "42S22",
	ErrNoDatabaseSelected:                "3D000",
	ErrCantRemoveAllFields:               "42000",
	ErrDupIndex:                          "42000",
	ErrFKNoRefTable:                      "HY000",
	ErrCantDropKey:                       "42000",
	ErrCheckConstraintViolated:           "HY000",
	ErrFKCannotDropParent:                "HY000",
	ErrFKMissingIndex:                    "HY000",
	ErrFKIncompatibleColumns:             "HY000",
	ErrNoSuchFunction:                    "42000",
	ErrDupFunction:                       "HY000",
	ErrNoSuchEvent:                       "HY000",
	ErrDupEvent:                          "HY000",
	ErrFKCannotUseVirtualColumn:          "HY000",
	ErrUnsupportedGeneratedStorageChange: "HY000",
	ErrDependentByGenCol:                 "HY000",
	ErrWrongArguments:                    "HY000",
	ErrWrongNameForIndex:                 "42000",
	ErrInvalidOnUpdate:                   "HY000",
	ErrTooBigPrecision:                   "42000",
	ErrInvalidYearColumnLength:           "HY000",
	ErrFKDupName:                         "HY000",
	ErrCheckConstraintNotAllowed:         "HY000",
	ErrCheckConstraintDupName:            "HY000",
	ErrOBUnknownHint:                     "42000",
}

func sqlState(code int) string {
	if s, ok := sqlStateMap[code]; ok {
		return s
	}
	return "HY000"
}

func errDupDatabase(name string) error {
	return &Error{Code: ErrDupDatabase, SQLState: sqlState(ErrDupDatabase),
		Message: fmt.Sprintf("Can't create database '%s'; database exists", name)}
}

func errUnknownDatabase(name string) error {
	return &Error{Code: ErrUnknownDatabase, SQLState: sqlState(ErrUnknownDatabase),
		Message: fmt.Sprintf("Unknown database '%s'", name)}
}

func errNoDatabaseSelected() error {
	return &Error{Code: ErrNoDatabaseSelected, SQLState: sqlState(ErrNoDatabaseSelected),
		Message: "No database selected"}
}

func errDupTable(name string) error {
	return &Error{Code: ErrDupTable, SQLState: sqlState(ErrDupTable),
		Message: fmt.Sprintf("Table '%s' already exists", name)}
}

func errNoSuchTable(db, name string) error {
	return &Error{Code: ErrNoSuchTable, SQLState: sqlState(ErrNoSuchTable),
		Message: fmt.Sprintf("Table '%s.%s' doesn't exist", db, name)}
}

func errDupColumn(name string) error {
	return &Error{Code: ErrDupColumn, SQLState: sqlState(ErrDupColumn),
		Message: fmt.Sprintf("Duplicate column name '%s'", name)}
}

func errDupKeyName(name string) error {
	return &Error{Code: ErrDupKeyName, SQLState: sqlState(ErrDupKeyName),
		Message: fmt.Sprintf("Duplicate key name '%s'", name)}
}

func errWrongNameForIndex(name string) error {
	return &Error{Code: ErrWrongNameForIndex, SQLState: sqlState(ErrWrongNameForIndex),
		Message: fmt.Sprintf("Incorrect index name '%s'", name)}
}

func errMultiplePriKey() error {
	return &Error{Code: ErrMultiplePriKey, SQLState: sqlState(ErrMultiplePriKey),
		Message: "Multiple primary key defined"}
}

func errInvalidDefault(name string) error {
	return &Error{Code: ErrInvalidDefault, SQLState: sqlState(ErrInvalidDefault),
		Message: fmt.Sprintf("Invalid default value for '%s'", name)}
}

func errIncorrectAutoIncrementDefinition() error {
	return &Error{Code: ErrIncorrectTableDefinition, SQLState: sqlState(ErrIncorrectTableDefinition),
		Message: "Incorrect table definition; there can be only one auto column"}
}

func errInvalidOnUpdate(name string) error {
	return &Error{Code: ErrInvalidOnUpdate, SQLState: sqlState(ErrInvalidOnUpdate),
		Message: fmt.Sprintf("Invalid ON UPDATE clause for '%s' column", name)}
}

func errTooBigPrecision(precision int, typ string) error {
	return &Error{Code: ErrTooBigPrecision, SQLState: sqlState(ErrTooBigPrecision),
		Message: fmt.Sprintf("Too big precision %d specified for '%s'. Maximum is 6.", precision, typ)}
}

func errTooBigFieldLength(column string, max int) error {
	return &Error{Code: 1074, SQLState: "42000",
		Message: fmt.Sprintf("Column length too big for column '%s' (max = %d)", column, max)}
}

func errNoSuchColumn(name, context string) error {
	return &Error{Code: ErrNoSuchColumn, SQLState: sqlState(ErrNoSuchColumn),
		Message: fmt.Sprintf("Unknown column '%s' in '%s'", name, context)}
}

func errUnknownTable(db, name string) error {
	return &Error{Code: ErrUnknownTable, SQLState: sqlState(ErrUnknownTable),
		Message: fmt.Sprintf("Unknown table '%s.%s'", db, name)}
}

func errFKCannotDropParent(table, fkName, refTable string) error {
	return &Error{Code: ErrFKCannotDropParent, SQLState: sqlState(ErrFKCannotDropParent),
		Message: fmt.Sprintf("Cannot drop table '%s' referenced by a foreign key constraint '%s' on table '%s'", table, fkName, refTable)}
}

// errCheckConstraintNotFound is 3821, which DROP CHECK and ALTER CHECK answer
// for a name no check constraint has.
func errCheckConstraintNotFound(name string) error {
	return &Error{Code: 3821, SQLState: "HY000",
		Message: fmt.Sprintf("Check constraint '%s' is not found in the table.", name)}
}

// errConstraintDoesNotExist is 3940, which DROP CONSTRAINT and ALTER CONSTRAINT
// answer for a name no constraint has.
func errConstraintDoesNotExist(name string) error {
	return &Error{Code: 3940, SQLState: "HY000",
		Message: fmt.Sprintf("Constraint '%s' does not exist.", name)}
}

func errCantDropKey(name string) error {
	return &Error{Code: ErrCantDropKey, SQLState: sqlState(ErrCantDropKey),
		Message: fmt.Sprintf("Can't DROP '%s'; check that column/key exists", name)}
}

func errCantRemoveAllFields() error {
	return &Error{Code: ErrCantRemoveAllFields, SQLState: sqlState(ErrCantRemoveAllFields),
		Message: "You can't delete all columns with ALTER TABLE; use DROP TABLE instead"}
}

// The errors of a foreign key OceanBase will not add are its own, and fewer than MySQL's:
// 1146 for a referenced table that is not there, 5031 for a column that is not, and
// ER_CANNOT_ADD_FOREIGN (1215) for the rest, where MySQL 8.0 names each cause (1824, 1822,
// 3780). A name taken by another table's foreign key is 1022. TestOracle_OceanBaseKeyErrors
// holds each to the engine.

func errFKNoRefTable() error {
	return &Error{Code: ErrNoSuchTable, SQLState: sqlState(ErrNoSuchTable), Message: "Table doesn't exist"}
}

func errFKNoSuchColumn() error {
	return &Error{Code: ErrOBColumnNotFound, SQLState: sqlState(ErrOBColumnNotFound), Message: "Column not found"}
}

func errCannotAddForeign() error {
	return &Error{Code: ErrCannotAddForeign, SQLState: sqlState(ErrCannotAddForeign),
		Message: "Cannot add foreign key constraint"}
}

func errFKDupName(table string) error {
	return &Error{Code: ErrDupKey, SQLState: sqlState(ErrDupKey),
		Message: fmt.Sprintf("Can't write; duplicate key in table '%s'", table)}
}

// errDuplicatedPriKey is OceanBase's answer to a PRIMARY KEY constraint on a table whose
// definition already has a primary key. A second column marked PRIMARY KEY, and a key added
// by ALTER TABLE, are ER_MULTIPLE_PRI_KEY (1068) as in MySQL.
func errDuplicatedPriKey() error {
	return &Error{Code: ErrDupEntry, SQLState: sqlState(ErrDupEntry), Message: "Duplicated primary key"}
}

func errCheckConstraintDupName(name string) error {
	return &Error{Code: ErrCheckConstraintDupName, SQLState: sqlState(ErrCheckConstraintDupName),
		Message: fmt.Sprintf("Duplicate check constraint name '%s'.", name)}
}

func errCheckConstraintNotAllowed(name string) error {
	return &Error{Code: ErrCheckConstraintNotAllowed, SQLState: sqlState(ErrCheckConstraintNotAllowed),
		Message: fmt.Sprintf("An expression of a check constraint '%s' contains disallowed function.", name)}
}

func errDupFunction(name string) error {
	return &Error{Code: ErrDupFunction, SQLState: sqlState(ErrDupFunction),
		Message: fmt.Sprintf("FUNCTION %s already exists", name)}
}

func errDupProcedure(name string) error {
	return &Error{Code: ErrDupProcedure, SQLState: sqlState(ErrDupProcedure),
		Message: fmt.Sprintf("PROCEDURE %s already exists", name)}
}

func errNoSuchFunction(name string) error {
	return &Error{Code: ErrNoSuchFunction, SQLState: sqlState(ErrNoSuchFunction),
		Message: fmt.Sprintf("FUNCTION %s does not exist", name)}
}

// errNoSuchCall is errNoSuchFunction for a call. OceanBase names it as written;
// the tree holds it in upper case, and most are written in lower.
func errNoSuchCall(call *nodes.FuncCallExpr) error {
	return errNoSuchFunction(strings.ToLower(call.Name))
}

func errNoSuchProcedure(db, name string) error {
	return &Error{Code: ErrNoSuchProcedure, SQLState: sqlState(ErrNoSuchProcedure),
		Message: fmt.Sprintf("PROCEDURE %s.%s does not exist", db, name)}
}

func errDupTrigger(name string) error {
	return &Error{Code: ErrDupTrigger, SQLState: sqlState(ErrDupTrigger),
		Message: fmt.Sprintf("trigger '%s' already exist", name)}
}

func errNoSuchTrigger(db, name string) error {
	return &Error{Code: ErrNoSuchTrigger, SQLState: sqlState(ErrNoSuchTrigger),
		Message: fmt.Sprintf("Trigger does not exist")}
}

func errTriggerInWrongSchema() error {
	return &Error{Code: ErrTriggerInWrongSchema, SQLState: sqlState(ErrTriggerInWrongSchema), Message: "Trigger in wrong schema"}
}

func errReferencedTriggerNotFound(name string) error {
	return &Error{Code: ErrReferencedTriggerNotFound, SQLState: sqlState(ErrReferencedTriggerNotFound),
		Message: fmt.Sprintf("Referenced trigger '%s' for the given action time and event type does not exist.", name)}
}

func errDupEvent(name string) error {
	return &Error{Code: ErrDupEvent, SQLState: sqlState(ErrDupEvent),
		Message: fmt.Sprintf("Event '%s' already exists", name)}
}

func errNoSuchEvent(db, name string) error {
	return &Error{Code: ErrNoSuchEvent, SQLState: sqlState(ErrNoSuchEvent),
		Message: fmt.Sprintf("Unknown event '%s'", name)}
}

func errEventSameName() error {
	return &Error{Code: ErrEventSameName, SQLState: sqlState(ErrEventSameName),
		Message: "Same old and new event name"}
}

func errEventWrongValue(val string) error {
	return &Error{Code: ErrWrongValue, SQLState: sqlState(ErrWrongValue),
		Message: fmt.Sprintf("Incorrect AT value: '%s'", val)}
}

func errUnsupportedGeneratedStorageChange(col, table string) error {
	return &Error{Code: ErrUnsupportedGeneratedStorageChange, SQLState: sqlState(ErrUnsupportedGeneratedStorageChange),
		Message: fmt.Sprintf("'Changing the STORED status' is not supported for generated columns.")}
}

func errDependentByGeneratedColumn(column string, functionalKey bool) error {
	if functionalKey {
		return &Error{Code: 3837, SQLState: "HY000", Message: fmt.Sprintf("Column '%s' has a functional index dependency and cannot be dropped or renamed.", column)}
	}
	return &Error{Code: ErrDependentByGenCol, SQLState: sqlState(ErrDependentByGenCol), Message: fmt.Sprintf("Column '%s' has a generated column dependency", column)}
}

func errCannotDropColumnFunctionalIndex(column string) error {
	return &Error{Code: ErrDependentByGenCol, SQLState: sqlState(ErrDependentByGenCol),
		Message: fmt.Sprintf("Cannot drop column '%s' because it is used by a functional index.", column)}
}

func errWrongArguments(fn string) error {
	return &Error{Code: ErrWrongArguments, SQLState: sqlState(ErrWrongArguments),
		Message: fmt.Sprintf("Incorrect arguments to %s", fn)}
}

// errNotUniqueTable is 1066: a statement names one table twice.
func errNotUniqueTable(name string) error {
	return &Error{Code: 1066, SQLState: "42000", Message: fmt.Sprintf("Not unique table/alias: '%s'", name)}
}

// errKeyNotExist is 1176: a statement names a key the table does not have.
func errKeyNotExist(key, table string) error {
	return &Error{Code: 1176, SQLState: "42000", Message: fmt.Sprintf("Key '%s' doesn't exist in table '%s'", key, table)}
}

// errKeyColumnNotExist is 1072: a key names a column the table does not have.
func errKeyColumnNotExist(name string) error {
	return &Error{Code: 1072, SQLState: "42000", Message: fmt.Sprintf("Key column '%s' doesn't exist in table", name)}
}

// errNotPartitioned is 1505: a partition command on a table with no partitions.
func errNotPartitioned() error {
	return &Error{Code: 1505, SQLState: "HY000", Message: "Partition management on a not partitioned table is not possible"}
}

// errNotBaseTable is 1347: a table operation targeting a view.
func errNotBaseTable(db, name string) error {
	return &Error{Code: 1347, SQLState: "HY000", Message: fmt.Sprintf("'%s.%s' is not BASE_TABLE", db, name)}
}

// errColumnUsedInFK is OceanBase's 5320: dropping or changing the type of a
// column referenced by a foreign key constraint.
func errColumnUsedInFK(col string) error {
	return &Error{Code: 5320, SQLState: "HY000", Message: fmt.Sprintf("'%s': used in a foreign key constraint", col)}
}

// errAlterConstraintEnforcementNotSupported is 3941: ALTER CONSTRAINT [NOT]
// ENFORCED on a non-CHECK constraint (PRIMARY, UNIQUE, or FOREIGN KEY).
func errAlterConstraintEnforcementNotSupported(name string) error {
	return &Error{Code: 3941, SQLState: "HY000",
		Message: fmt.Sprintf("Altering constraint enforcement is not supported for the constraint '%s'. Enforcement state alter is not supported for the PRIMARY, UNIQUE and FOREIGN KEY type constraints.", name)}
}

// errColumnUsedInPartition is 3855: dropping or renaming a column referenced
// by the table's partitioning function.
func errColumnUsedInPartition(col string) error {
	return &Error{Code: 3855, SQLState: "HY000",
		Message: fmt.Sprintf("Column '%s' has a partitioning function dependency and cannot be dropped or renamed.", col)}
}

// errNotCompositePartitioned is 5875: a subpartition management operation on a
// partitioned table that has no subpartitioning.
func errNotCompositePartitioned() error {
	return &Error{Code: 5875, SQLState: "HY000", Message: "table is not partitioned by composite partition method"}
}

// errDupPartitionName is 1517: duplicate partition name in CREATE/ALTER TABLE.
func errDupPartitionName(name string) error {
	return &Error{Code: 1517, SQLState: "HY000", Message: fmt.Sprintf("Duplicate partition name '%s'", name)}
}

// errDropPartitionNotFound is 1507: DROP/TRUNCATE PARTITION names a partition
// the table does not have.
func errDropPartitionNotFound() error {
	return &Error{Code: 1507, SQLState: "HY000", Message: "Error in list of partitions to DROP"}
}

// errDropAllPartitions is 1508: DROP PARTITION would remove all partitions.
func errDropAllPartitions() error {
	return &Error{Code: 1508, SQLState: "HY000", Message: "Cannot remove all partitions, use DROP TABLE instead"}
}

// errPartitionColumnListInconsistency is 1653: partition bound tuple arity
// does not match the partitioning column list.
func errPartitionColumnListInconsistency() error {
	return &Error{Code: 1653, SQLState: "HY000", Message: "Inconsistency in usage of column lists for partitioning"}
}

func errNoTablesUsed() error {
	return &Error{Code: ErrNoTablesUsed, SQLState: "HY000", Message: "No tables used"}
}

func errUnknownTableInFieldList(name string) error {
	return &Error{Code: ErrUnknownTableInFieldList, SQLState: "42S02", Message: fmt.Sprintf("Unknown table '%s' in field list", name)}
}

func errOBSyntaxError() error {
	return &Error{Code: ErrOBSyntaxError, SQLState: "42000", Message: "You have an error in your SQL syntax; check the manual that corresponds to your OceanBase version for the right syntax to use"}
}

func errWrongUsage(what string) error {
	return &Error{Code: ErrWrongUsage, SQLState: "42000", Message: fmt.Sprintf("Incorrect usage/placement of '%s'", what)}
}

func errViewSelectInto() error {
	return &Error{Code: ErrViewSelectInto, SQLState: "HY000", Message: "View's SELECT contains a 'INTO' clause."}
}

func errViewSelectVariable() error {
	return &Error{Code: ErrViewSelectVariable, SQLState: "HY000", Message: "View's SELECT contains a variable or parameter"}
}

func errWrongParamCount(fn string) error {
	return &Error{Code: ErrWrongParamCount, SQLState: "42000", Message: fmt.Sprintf("Incorrect parameter count in the call to native function '%s'", fn)}
}

func errWindowRangeFrameNumericType() error {
	return &Error{Code: ErrWindowRangeFrameNumericType, SQLState: "HY000", Message: "Window '<unnamed window>': INTERVAL can only be used with RANGE frames."}
}

func errEmptyRowInTVC() error {
	return &Error{Code: ErrEmptyRowInTVC, SQLState: "HY000", Message: "Each row of a VALUES clause must have at least one column, unless when used as source in an INSERT statement."}
}

func errDefaultAsValInTVC() error {
	return &Error{Code: ErrDefaultAsValInTVC, SQLState: "HY000", Message: "A VALUES clause cannot use DEFAULT values, unless used as a source in an INSERT statement."}
}

func errOBJSONPathSyntax(path string) error {
	return &Error{Code: ErrOBJSONPathSyntax, SQLState: "42000", Message: fmt.Sprintf("JSON path expression syntax error ('%s')", path)}
}

func errOBRemoteDBNotFound() error {
	return &Error{Code: ErrOBRemoteDBNotFound, SQLState: "HY000", Message: "connection description for remote database not found"}
}

func errOBWindowNotDefined(name string) error {
	return &Error{Code: ErrOBWindowNotDefined, SQLState: "HY000", Message: fmt.Sprintf("Window name '%s' is not defined.", name)}
}

func errOBUnknownHint() error {
	return &Error{Code: ErrOBUnknownHint, SQLState: sqlState(ErrOBUnknownHint), Message: "Unknown hint"}
}
