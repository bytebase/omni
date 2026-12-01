package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
)

// programDefiner is the account a stored program is created with: the one its
// DEFINER clause names, or the session's when it names none or CURRENT_USER.
// The catalog's session is `root`@`%`, as on the servers omni is measured on:
// mariadb:11.8.8 stores CREATE DEFINER = CURRENT_USER PROCEDURE p() as
// DEFINER=`root`@`%`. An account written without a host is the user at any
// host: mariadb:11.8.8 stores CREATE DEFINER = a PROCEDURE p() as
// DEFINER=`a`@`%`, where no role a exists.
func programDefiner(definer string) string {
	switch strings.ToUpper(definer) {
	case "", "CURRENT_USER", "CURRENT_USER()":
		return "`root`@`%`"
	case "CURRENT_ROLE", "CURRENT_ROLE()":
		return definer
	}
	if _, _, hasAt := splitDefinerAccount(definer); !hasAt {
		return definer + "@%"
	}
	return definer
}

func (c *Catalog) createRoutine(stmt *nodes.CreateFunctionStmt) error {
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

	// CREATE OR REPLACE replaces a routine of the name (mariadb:11.8.8).
	if _, exists := routineMap[key]; exists && !stmt.OrReplace {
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
		param := &RoutineParam{
			Direction: p.Direction,
			Name:      p.Name,
			TypeName:  formatRoutineParamType(p),
		}
		if p.Default != nil {
			param.Default = strings.TrimSpace(p.DefaultText)
		}
		params = append(params, param)
	}

	// Build return type -- MySQL shows lowercase with CHARSET for string types.
	var returns string
	switch {
	case stmt.Returns != nil:
		returns = formatReturnType(stmt.Returns, db)
	case stmt.ReturnsAnchor != nil || len(stmt.ReturnsRow) > 0:
		returns = formatAnchoredReturnType(&nodes.FuncParam{Anchor: stmt.ReturnsAnchor, RowFields: stmt.ReturnsRow}, db)
	}

	definer := programDefiner(stmt.Definer)

	// Build characteristics.
	chars := make(map[string]string)
	for _, ch := range stmt.Characteristics {
		chars[ch.Name] = ch.Value
	}

	routine := &Routine{
		Name:            name,
		Database:        db,
		IsProcedure:     stmt.IsProcedure,
		IsAggregate:     stmt.IsAggregate,
		Definer:         definer,
		Params:          params,
		Returns:         returns,
		Body:            strings.TrimSpace(stmt.BodyText),
		Characteristics: chars,
	}

	routineMap[key] = routine
	return nil
}

func (c *Catalog) dropRoutine(stmt *nodes.DropRoutineStmt) error {
	schema := stmt.Name.Schema
	name := stmt.Name.Name
	db, err := c.resolveDatabase(schema)
	if err != nil {
		if stmt.IfExists {
			return nil
		}
		// MariaDB looks up (db, name) in mysql.proc without checking whether
		// the schema exists first, so DROP PROCEDURE/FUNCTION nosuchdb.r
		// answers 1305 rather than 1049 (measured on mariadb:11.8.8).
		if schema != "" {
			if stmt.IsProcedure {
				return errNoSuchProcedure(schema, name)
			}
			return errNoSuchFunction(schema + "." + name)
		}
		return err
	}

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
	schema := stmt.Name.Schema
	name := stmt.Name.Name
	db, err := c.resolveDatabase(schema)
	if err != nil {
		// MariaDB looks up (db, name) in mysql.proc without checking whether
		// the schema exists first, so ALTER PROCEDURE/FUNCTION nosuchdb.r
		// answers 1305 rather than 1049 (measured on mariadb:11.8.8).
		if schema != "" {
			if stmt.IsProcedure {
				return errNoSuchProcedure(schema, name)
			}
			return errNoSuchFunction(schema + "." + name)
		}
		return err
	}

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
	}

	var b strings.Builder
	b.WriteString(name)

	// Length/precision.
	if dt.Length > 0 {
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

// formatRoutineParamType formats a parameter's type for display in a routine parameter
// list, MariaDB's ROW(...), TYPE OF and ROW TYPE OF among them. The names they hold are
// quoted, so a name with a dot or a space reads back as one name.
func formatRoutineParamType(p *nodes.FuncParam) string {
	switch {
	case p.Anchor != nil:
		prefix := "TYPE OF "
		if p.Anchor.Row {
			prefix = "ROW TYPE OF "
		}
		names := make([]string, len(p.Anchor.Names))
		for i, n := range p.Anchor.Names {
			names[i] = backtickIDQ(n)
		}
		return prefix + strings.Join(names, ".")
	case len(p.RowFields) > 0:
		fields := make([]string, len(p.RowFields))
		for i, f := range p.RowFields {
			fields[i] = backtickIDQ(f.Name) + " " + formatParamType(f.TypeName)
		}
		return "ROW(" + strings.Join(fields, ", ") + ")"
	}
	return formatParamType(p.TypeName)
}

// formatParamType formats a DataType for display in a routine parameter list,
// in upper case, with the value list, ZEROFILL, BINARY, CHARSET and COLLATE the
// parameter declares.
func formatParamType(dt *nodes.DataType) string {
	if dt == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(strings.ToUpper(formatDataType(dt)))
	if len(dt.EnumValues) > 0 {
		values := make([]string, len(dt.EnumValues))
		for i, v := range dt.EnumValues {
			values[i] = "'" + escapeEnumValue(v) + "'"
		}
		b.WriteString("(" + strings.Join(values, ",") + ")")
	}
	if dt.Zerofill {
		b.WriteString(" ZEROFILL")
	}
	if dt.Binary {
		b.WriteString(" BINARY")
	}
	if dt.Charset != "" {
		b.WriteString(" CHARSET " + dt.Charset)
	}
	if dt.Collate != "" {
		b.WriteString(" COLLATE " + dt.Collate)
	}
	return b.String()
}

// formatAnchoredReturnType formats a RETURNS clause that is MariaDB's ROW(...),
// TYPE OF a column or ROW TYPE OF a table. A column TYPE OF names without its
// database is printed in the routine's: mariadb:11.8.8 prints RETURNS TYPE OF
// t.c as RETURNS TYPE OF `db`.`t`.`c`.
func formatAnchoredReturnType(p *nodes.FuncParam, db *Database) string {
	if a := p.Anchor; a != nil && !a.Row && len(a.Names) == 2 {
		qualified := *a
		qualified.Names = append([]string{db.Name}, a.Names...)
		p = &nodes.FuncParam{Anchor: &qualified}
	}
	return formatRoutineParamType(p)
}

// formatReturnType formats a DataType for display in the RETURNS clause, which
// MariaDB normalizes where it leaves the parameter list as written:
//
//	FUNCTION `fa`(a INT, b INT) RETURNS int(11)
//	FUNCTION `fb`(x INT) RETURNS varchar(100) CHARSET utf8mb4 COLLATE utf8mb4_uca1400_ai_ci
//
// so an integer type carries its display width and a string type its charset
// and collation. MySQL 8.0 writes neither the width nor the collation.
// Measured on mariadb:11.8.8 through SHOW CREATE FUNCTION.
func formatReturnType(dt *nodes.DataType, db *Database) string {
	dbCharset, dbCollation := db.Charset, db.Collation
	raw := formatDataType(dt)
	name := strings.ToLower(dt.Name)
	if normalizedTypeName(name) == "boolean" {
		// BOOLEAN is TINYINT(1): mariadb:11.8.8 prints RETURNS tinyint(1).
		return "tinyint(1)"
	}
	if normalized := normalizedTypeName(name); isIntegerType(normalized) && dt.Length == 0 {
		raw = fmt.Sprintf("%s(%d)", normalized, defaultIntDisplayWidth(normalized, dt.Unsigned))
		if dt.Unsigned {
			raw += " unsigned"
		}
	}
	if isStringRoutineType(name) {
		charset := dt.Charset
		if charset == "" && dt.Collate != "" && !eqFoldStr(dt.Collate, "DEFAULT") {
			// A RETURNS clause that names a collation and no charset takes
			// that collation's charset, not the database's: measured on
			// mariadb:11.8.8 in a utf8mb4 database,
			// `RETURNS VARCHAR(20) COLLATE latin1_bin` comes back
			// CHARSET latin1 COLLATE latin1_bin, and utf8mb3_bin comes back
			// CHARSET utf8mb3. Pairing the collation with the database's
			// charset instead wrote a combination the server refuses with
			// 1253.
			charset = normalizeCharsetName(charsetForCollation(dt.Collate))
		}
		if charset == "" {
			charset = dbCharset
		}
		if charset == "" {
			charset = "utf8mb4"
		}
		raw += " CHARSET " + charset
		// The collation comes from the RETURNS clause where it names one, and
		// otherwise from the database — not from the charset — because a
		// function with neither attribute takes the database's defaults at
		// creation time. Naming a CHARACTER SET, even the database's own,
		// takes that charset's default collation instead.
		//
		// Measured on mariadb:11.8.8 in a database declared
		// `CHARACTER SET utf8mb4 COLLATE utf8mb4_bin`:
		// `RETURNS VARCHAR(20)` is utf8mb4 COLLATE utf8mb4_bin,
		// `RETURNS VARCHAR(20) CHARACTER SET utf8mb4` is
		// utf8mb4 COLLATE utf8mb4_uca1400_ai_ci, and
		// `RETURNS VARCHAR(20) COLLATE utf8mb4_general_ci` keeps the one it
		// names.
		collation := dt.Collate
		if eqFoldStr(collation, "DEFAULT") {
			collation = versionCollation(db, charset)
		}
		if collation == "" && dt.Charset == "" {
			collation = dbCollation
		}
		if collation == "" {
			collation = versionCollation(db, charset)
		}
		if collation != "" {
			raw += " COLLATE " + collation
		}
	}
	return raw
}

// isStringRoutineType returns true for the types a RETURNS clause carries a
// charset and collation for.
func isStringRoutineType(dt string) bool {
	switch dt {
	case "varchar", "char", "text", "tinytext", "mediumtext", "longtext",
		"enum", "set":
		return true
	}
	return false
}

// ShowCreateFunction produces MariaDB-compatible SHOW CREATE FUNCTION output.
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

	// DEFINER -- MariaDB/MySQL always shows DEFINER with backtick-quoted user@host.
	if r.Definer != "" {
		b.WriteString(fmt.Sprintf(" DEFINER=%s", formatDefiner(r.Definer)))
	}

	switch {
	case r.IsProcedure:
		b.WriteString(fmt.Sprintf(" PROCEDURE `%s`(", r.Name))
	case r.IsAggregate:
		b.WriteString(fmt.Sprintf(" AGGREGATE FUNCTION `%s`(", r.Name))
	default:
		b.WriteString(fmt.Sprintf(" FUNCTION `%s`(", r.Name))
	}

	// Parameters -- MySQL 8.0 separates with ", " (comma space). MariaDB takes a
	// mode and a default on a function's parameters as on a procedure's.
	for i, p := range r.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		if p.Direction != "" {
			b.WriteString(p.Direction + " ")
		}
		b.WriteString(fmt.Sprintf("%s %s", p.Name, p.TypeName))
		if p.Default != "" {
			b.WriteString(" DEFAULT " + p.Default)
		}
	}
	b.WriteString(")")

	// RETURNS (functions only)
	if !r.IsProcedure && r.Returns != "" {
		b.WriteString(fmt.Sprintf(" RETURNS %s", r.Returns))
	}

	// Characteristics -- MySQL 8.0 outputs each on its own line with 4-space indent.
	// Order: DETERMINISTIC, DATA ACCESS, SQL SECURITY, COMMENT
	// NOT DETERMINISTIC is the default, which MariaDB does not print.
	if r.Characteristics["DETERMINISTIC"] == "YES" {
		b.WriteString("\n    DETERMINISTIC")
	}

	if v, ok := r.Characteristics["DATA ACCESS"]; ok && !strings.EqualFold(v, "CONTAINS SQL") {
		b.WriteString(fmt.Sprintf("\n    %s", v))
	}

	if v, ok := r.Characteristics["SQL SECURITY"]; ok && !strings.EqualFold(v, "DEFINER") {
		b.WriteString(fmt.Sprintf("\n    SQL SECURITY %s", strings.ToUpper(v)))
	}

	if v, ok := r.Characteristics["COMMENT"]; ok && v != "" {
		b.WriteString(fmt.Sprintf("\n    COMMENT '%s'", escapeComment(v)))
	}

	// Body -- MySQL 8.0 starts body on its own line with no indent.
	if r.Body != "" {
		b.WriteString(fmt.Sprintf("\n%s", r.Body))
	}

	return b.String()
}
