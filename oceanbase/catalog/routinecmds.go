package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/deparse"
	obparser "github.com/bytebase/omni/oceanbase/parser"
	"github.com/bytebase/omni/oceanbase/validate"
)

// checkStoredProgram returns the error OceanBase's PL resolver refuses a CREATE PROCEDURE,
// FUNCTION or TRIGGER with, nil when it takes the body. It runs on a statement Exec applies,
// not on a definition a synced schema holds, which its server took.
func checkStoredProgram(stmt nodes.Node) error {
	found := validate.Validate(&nodes.List{Items: []nodes.Node{stmt}}, validate.Options{})
	if len(found) == 0 {
		return nil
	}
	message := found[0].Message
	if found[0].Name != "" {
		message += ": " + found[0].Name
	}
	return &Error{Code: found[0].Errno, SQLState: "42000", Message: message}
}

// createRoutine creates a procedure or function, with check as OceanBase does, which reads
// the body before it looks for a routine of the name, IF NOT EXISTS or not.
func (c *Catalog) createRoutine(stmt *nodes.CreateFunctionStmt, check bool) error {
	db, err := c.resolveDatabase(stmt.Name.Schema)
	if err != nil {
		return err
	}
	if check {
		if err := checkStoredProgram(stmt); err != nil {
			return err
		}
	}

	name := stmt.Name.Name
	key := toLower(name)

	routineMap := db.Functions
	if stmt.IsProcedure {
		routineMap = db.Procedures
	}

	if _, exists := routineMap[key]; exists {
		if !stmt.IfNotExists {
			if stmt.IsProcedure {
				return errDupProcedure(name)
			}
			return errDupFunction(name)
		}
		return nil
	}

	// Build params.
	params := make([]*RoutineParam, 0, len(stmt.Params))
	for _, p := range stmt.Params {
		params = append(params, &RoutineParam{
			Direction: p.Direction,
			Name:      p.Name,
			TypeName:  formatParamType(p.TypeName),
		})
	}

	// Build return type -- MySQL shows lowercase with CHARSET for string types.
	var returns string
	if stmt.Returns != nil {
		returns = formatReturnType(stmt.Returns, db.Charset)
	}

	// MySQL always sets a definer. Default to `root`@`%` when not specified.
	definer := stmt.Definer
	if definer == "" {
		definer = "`root`@`%`"
	}

	// Build characteristics.
	chars := make(map[string]string)
	for _, ch := range stmt.Characteristics {
		chars[ch.Name] = ch.Value
	}
	// OceanBase 4.3.5.6's PL compiler tags stored procedures whose body
	// executes transaction control (COMMIT / ROLLBACK) as MODIFIES SQL DATA
	// regardless of any declared DATA ACCESS characteristic.
	if stmt.IsProcedure && routineBodyHasTxnControl(stmt.Body) {
		chars["DATA ACCESS"] = "MODIFIES SQL DATA"
	}

	routine := &Routine{
		Name:            name,
		Database:        db,
		IsProcedure:     stmt.IsProcedure,
		Definer:         definer,
		Params:          params,
		Returns:         returns,
		Body:            strings.TrimSpace(stmt.BodyText),
		Characteristics: chars,
	}

	routineMap[key] = routine
	return nil
}

func routineBodyHasTxnControl(n nodes.Node) bool {
	if n == nil {
		return false
	}
	switch s := n.(type) {
	case *nodes.CommitStmt, *nodes.RollbackStmt:
		return true
	case *nodes.BeginEndBlock:
		for _, child := range s.Stmts {
			if routineBodyHasTxnControl(child) {
				return true
			}
		}
	case *nodes.IfStmt:
		for _, child := range s.ThenList {
			if routineBodyHasTxnControl(child) {
				return true
			}
		}
		for _, ei := range s.ElseIfs {
			for _, child := range ei.ThenList {
				if routineBodyHasTxnControl(child) {
					return true
				}
			}
		}
		for _, child := range s.ElseList {
			if routineBodyHasTxnControl(child) {
				return true
			}
		}
	case *nodes.CaseStmtNode:
		for _, w := range s.Whens {
			for _, child := range w.ThenList {
				if routineBodyHasTxnControl(child) {
					return true
				}
			}
		}
		for _, child := range s.ElseList {
			if routineBodyHasTxnControl(child) {
				return true
			}
		}
	case *nodes.LoopStmt:
		for _, child := range s.Stmts {
			if routineBodyHasTxnControl(child) {
				return true
			}
		}
	case *nodes.WhileStmt:
		for _, child := range s.Stmts {
			if routineBodyHasTxnControl(child) {
				return true
			}
		}
	case *nodes.RepeatStmt:
		for _, child := range s.Stmts {
			if routineBodyHasTxnControl(child) {
				return true
			}
		}
	case *nodes.DeclareHandlerStmt:
		return routineBodyHasTxnControl(s.Stmt)
	}
	return false
}

func (c *Catalog) dropRoutine(stmt *nodes.DropRoutineStmt) error {
	db, err := c.resolveDatabase(stmt.Name.Schema)
	if err != nil {
		// OceanBase 4.3.5.6 answers 1049 for DROP PROCEDURE/FUNCTION IF EXISTS
		// naming an unknown database, whereas an unqualified IF EXISTS with no
		// database selected succeeds.
		if stmt.IfExists && stmt.Name.Schema == "" {
			return nil
		}
		return err
	}

	name := stmt.Name.Name
	key := toLower(name)

	routineMap := db.Functions
	if stmt.IsProcedure {
		routineMap = db.Procedures
	}

	if _, exists := routineMap[key]; !exists {
		if stmt.IfExists {
			return nil
		}
		if stmt.IsProcedure {
			return errNoSuchProcedure(db.Name, name)
		}
		return errNoSuchFunction(name)
	}

	delete(routineMap, key)
	return nil
}

func (c *Catalog) alterRoutine(stmt *nodes.AlterRoutineStmt) error {
	db, err := c.resolveDatabase(stmt.Name.Schema)
	if err != nil {
		return err
	}

	name := stmt.Name.Name
	key := toLower(name)

	routineMap := db.Functions
	if stmt.IsProcedure {
		routineMap = db.Procedures
	}

	routine, exists := routineMap[key]
	if !exists {
		if stmt.IsProcedure {
			return errNoSuchProcedure(db.Name, name)
		}
		return errNoSuchFunction(name)
	}

	// Update characteristics.
	for _, ch := range stmt.Characteristics {
		routine.Characteristics[ch.Name] = ch.Value
	}

	return nil
}

// formatDataType formats a DataType node into a display string for routine parameters/returns.
func formatDataType(dt *nodes.DataType) string {
	if dt == nil {
		return ""
	}

	name := strings.ToLower(dt.Name)
	// An ARRAY or MAP parameter or return keeps its elements, written as a column's
	// are, so SHOW CREATE PROCEDURE reads back.
	if name == "array" || name == "map" {
		return deparse.CollectionType(canonicalCollection(dt))
	}

	switch name {
	case "int", "integer":
		name = "int"
	case "tinyint":
		name = "tinyint"
	case "smallint":
		name = "smallint"
	case "mediumint":
		name = "mediumint"
	case "bigint":
		name = "bigint"
	case "float":
		name = "float"
	case "double", "real":
		name = "double"
	case "decimal", "numeric", "dec", "fixed":
		name = "decimal"
	case "varchar":
		name = "varchar"
	case "char":
		name = "char"
	case "text", "tinytext", "mediumtext", "longtext":
		// keep as-is
	case "blob", "tinyblob", "mediumblob", "longblob":
		// keep as-is
	case "date", "time", "datetime", "timestamp", "year":
		// keep as-is
	case "json":
		name = "json"
	case "bool", "boolean":
		name = "tinyint"
	case "enum", "set":
		// keep as-is; the member list is rendered below.
	}

	var b strings.Builder
	b.WriteString(name)

	// ENUM/SET carry a quoted member list, not a numeric length. MySQL stores and echoes the
	// member list verbatim in a routine's parameter/return type (e.g. RETURNS enum('a','b')), so
	// it must be rendered or the type is invalid DDL and loses identity. Mirrors the column
	// renderer (tablecmds.go normalizedColumnDataType).
	if len(dt.EnumValues) > 0 {
		b.WriteString("(")
		for i, v := range dt.EnumValues {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("'" + escapeEnumValue(v) + "'")
		}
		b.WriteString(")")
	} else if dt.Length > 0 {
		// Length/precision (non-ENUM/SET types).
		if dt.Scale > 0 {
			b.WriteString(fmt.Sprintf("(%d,%d)", dt.Length, dt.Scale))
		} else {
			b.WriteString(fmt.Sprintf("(%d)", dt.Length))
		}
	}

	if dt.Unsigned {
		b.WriteString(" unsigned")
	}

	return b.String()
}

// formatParamType formats a DataType for display in a routine parameter list.
// MySQL 8.0 shows parameter types in UPPERCASE (INT, VARCHAR(100), etc.), but ENUM/SET member
// VALUES are case-significant and must be preserved verbatim — upper-casing the whole rendered
// string would corrupt 'Lower' into 'LOWER' and change the column domain on apply. So only the
// portion up to the first '(' (the type keyword) is upper-cased; the parenthesized argument/member
// list (and any trailing modifier) is kept as formatDataType rendered it.
func formatParamType(dt *nodes.DataType) string {
	raw := formatDataType(dt)
	if open := strings.IndexByte(raw, '('); open >= 0 {
		return strings.ToUpper(raw[:open]) + raw[open:]
	}
	return strings.ToUpper(raw)
}

// formatReturnType formats a DataType for display in the RETURNS clause.
// MySQL 8.0 shows return types in lowercase but adds CHARSET for string types.
func formatReturnType(dt *nodes.DataType, dbCharset string) string {
	raw := formatDataType(dt)
	// MySQL 8.0 appends CHARSET for string return types.
	name := strings.ToLower(dt.Name)
	if isStringRoutineType(name) {
		charset := dt.Charset
		if charset == "" {
			charset = dbCharset
		}
		if charset == "" {
			charset = "utf8mb4"
		}
		raw += " CHARSET " + charset
	}
	return raw
}

// isStringRoutineType returns true for types where MySQL shows CHARSET in routine RETURNS.
func isStringRoutineType(dt string) bool {
	switch dt {
	case "varchar", "char", "text", "tinytext", "mediumtext", "longtext",
		"enum", "set":
		return true
	}
	return false
}

// ShowCreateFunction produces MySQL 8.0-compatible SHOW CREATE FUNCTION output.
func (c *Catalog) ShowCreateFunction(database, name string) string {
	db := c.GetDatabase(database)
	if db == nil {
		return ""
	}
	routine := db.Functions[toLower(name)]
	if routine == nil {
		return ""
	}
	return showCreateRoutine(routine)
}

// ShowCreateProcedure produces MySQL 8.0-compatible SHOW CREATE PROCEDURE output.
func (c *Catalog) ShowCreateProcedure(database, name string) string {
	db := c.GetDatabase(database)
	if db == nil {
		return ""
	}
	routine := db.Procedures[toLower(name)]
	if routine == nil {
		return ""
	}
	return showCreateRoutine(routine)
}

// showCreateRoutine produces the SHOW CREATE output for a stored routine.
// MySQL 8.0 format:
//
//	CREATE DEFINER=`root`@`%` FUNCTION `name`(a INT, b INT) RETURNS int
//	    DETERMINISTIC
//	RETURN a + b
func showCreateRoutine(r *Routine) string {
	if r.Definition != "" {
		return r.Definition
	}
	var b strings.Builder

	b.WriteString("CREATE")

	// DEFINER -- MySQL 8.0 always shows DEFINER.
	if r.Definer != "" {
		b.WriteString(fmt.Sprintf(" DEFINER=%s", r.Definer))
	}

	if r.IsProcedure {
		b.WriteString(fmt.Sprintf(" PROCEDURE %s(", quoteIdent(r.Name)))
	} else {
		b.WriteString(fmt.Sprintf(" FUNCTION %s(", quoteIdent(r.Name)))
	}

	// Parameters -- MySQL 8.0 separates with ", " (comma space).
	for i, p := range r.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		paramName := formatRoutineParamName(p.Name)
		if r.IsProcedure && p.Direction != "" {
			b.WriteString(fmt.Sprintf("%s %s %s", p.Direction, paramName, p.TypeName))
		} else {
			b.WriteString(fmt.Sprintf("%s %s", paramName, p.TypeName))
		}
	}
	b.WriteString(")")

	// RETURNS (functions only)
	if !r.IsProcedure && r.Returns != "" {
		b.WriteString(fmt.Sprintf(" RETURNS %s", r.Returns))
	}

	// Characteristics -- MySQL 8.0 outputs each on its own line with 4-space indent.
	// Order: DETERMINISTIC, DATA ACCESS, SQL SECURITY, COMMENT
	if v, ok := r.Characteristics["DETERMINISTIC"]; ok {
		if v == "YES" {
			b.WriteString("\n    DETERMINISTIC")
		} else {
			b.WriteString("\n    NOT DETERMINISTIC")
		}
	}

	if v, ok := r.Characteristics["DATA ACCESS"]; ok {
		b.WriteString(fmt.Sprintf("\n    %s", v))
	}

	if v, ok := r.Characteristics["SQL SECURITY"]; ok {
		b.WriteString(fmt.Sprintf("\n    SQL SECURITY %s", strings.ToUpper(v)))
	}

	if v, ok := r.Characteristics["COMMENT"]; ok {
		b.WriteString(fmt.Sprintf("\n    COMMENT '%s'", escapeComment(v)))
	}

	// Body -- MySQL 8.0 starts body on its own line with no indent.
	if r.Body != "" {
		b.WriteString(fmt.Sprintf("\n%s", r.Body))
	}

	return b.String()
}

func formatRoutineParamName(name string) string {
	if isPlainRoutineIdent(name) && !obparser.IsReservedKeyword(name) {
		return name
	}
	return quoteIdent(name)
}

func isPlainRoutineIdent(name string) bool {
	if name == "" {
		return false
	}
	allDigits := true
	for i := 0; i < len(name); i++ {
		c := name[i]
		isDigit := c >= '0' && c <= '9'
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '$'
		if !isDigit && !isAlpha {
			return false
		}
		if !isDigit {
			allDigits = false
		}
	}
	return !allDigits
}
