package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/tidb/ast"
)

// Checks of generated columns, CHECK constraints and expression keys that the
// ALTER TABLE path lacked, read on v8.5.5 over simulate.tsv's
// features@generated fixture.

// columnInAnyIndex reports whether a key of the table reads the column.
func columnInAnyIndex(tbl *Table, name string) bool {
	for _, idx := range tbl.Indexes {
		for _, ic := range idx.Columns {
			if strings.EqualFold(ic.Name, name) {
				return true
			}
		}
	}
	return false
}

// validateCheckConstraint holds a CHECK a statement adds to what v8.5.5 takes:
// a name no CHECK of the schema holds (3822: CHECK constraint names are the
// schema's, so CREATE TABLE chk3 (..., CONSTRAINT chk_age CHECK (a > 0)) beside
// people's chk_age is refused), columns the table has (noColumn answers for one
// it lacks), no function whose value changes between rows (3814), and no
// AUTO_INCREMENT column (3818). tbl holds the statement's columns.
func validateCheckConstraint(tbl *Table, name string, expr nodes.ExprNode, noColumn func(name, column string) *Error) error {
	if db := tbl.Database; db != nil {
		for _, other := range db.Tables {
			if other == tbl {
				continue
			}
			for _, con := range other.Constraints {
				if con.Type == ConCheck && strings.EqualFold(con.Name, name) {
					return errDupCheckName(name)
				}
			}
		}
	}
	for _, con := range tbl.Constraints {
		if con.Type == ConCheck && strings.EqualFold(con.Name, name) {
			return errDupCheckName(name)
		}
	}
	var refused error
	nodes.Inspect(expr, func(n nodes.Node) bool {
		if refused != nil {
			return false
		}
		switch e := n.(type) {
		case *nodes.ColumnRef:
			if e.Column == "" || e.Star {
				return true
			}
			col := tbl.GetColumn(e.Column)
			switch {
			case col == nil:
				refused = noColumn(name, e.Column)
			case col.AutoIncrement:
				refused = &Error{Code: 3818, SQLState: "HY000",
					Message: fmt.Sprintf("Check constraint '%s' cannot refer to an auto-increment column.", name)}
			}
		case *nodes.FuncCallExpr:
			if disallowedGeneratedColumnFuncs[strings.ToLower(e.Name)] {
				refused = &Error{Code: 3814, SQLState: "HY000",
					Message: fmt.Sprintf("An expression of a check constraint '%s' contains disallowed function: %s.", name, strings.ToLower(e.Name))}
			}
		}
		return refused == nil
	})
	return refused
}

// errCheckUnknownColumn is what an ALTER TABLE answers for a CHECK over a column
// the table lacks, and errCheckMissingColumn what a CREATE TABLE does.
func errCheckUnknownColumn(name, column string) *Error {
	return &Error{Code: ErrNoSuchColumn, SQLState: sqlState(ErrNoSuchColumn),
		Message: fmt.Sprintf("Unknown column '%s' in 'check constraint %s expression'", column, name)}
}

func errCheckMissingColumn(name, column string) *Error {
	return &Error{Code: 3820, SQLState: "HY000", Message: fmt.Sprintf("Check constraint '%s' refers to non-existing column '%s'.", name, column)}
}

// columnCheck is a CHECK written on a column.
type columnCheck struct {
	column string
	*nodes.ColumnConstraint
}

// readsOther reports whether the CHECK names another column, which a CREATE
// TABLE refuses whether or not the table has it.
func (c columnCheck) readsOther() bool {
	other := false
	nodes.Inspect(c.Expr, func(n nodes.Node) bool {
		if ref, ok := n.(*nodes.ColumnRef); ok && !strings.EqualFold(ref.Column, c.column) {
			other = true
		}
		return !other
	})
	return other
}

func errDupCheckName(name string) error {
	return &Error{Code: 3822, SQLState: "HY000", Message: fmt.Sprintf("Duplicate check constraint name '%s'.", name)}
}

// checkGeneratedColumnOrder refuses a CREATE TABLE's generated column that
// reads a generated column defined after it (3107) or an AUTO_INCREMENT
// column (3109), as v8.5.5 does (gc3, gc4). It reads the column references of
// the statement's expressions, so a string literal naming a column reads none.
func checkGeneratedColumnOrder(tbl *Table, stmt *nodes.CreateTableStmt) error {
	position := map[string]int{}
	for i, def := range stmt.Columns {
		if def != nil {
			position[toLower(def.Name)] = i
		}
	}
	for i, def := range stmt.Columns {
		if def == nil || def.Generated == nil || def.Generated.Expr == nil {
			continue
		}
		var refused error
		nodes.Inspect(def.Generated.Expr, func(n nodes.Node) bool {
			ref, ok := n.(*nodes.ColumnRef)
			if !ok || refused != nil || ref.Column == "" {
				return refused == nil
			}
			other := tbl.GetColumn(ref.Column)
			if other == nil || strings.EqualFold(other.Name, def.Name) {
				return true
			}
			switch j := position[toLower(other.Name)]; {
			case other.AutoIncrement:
				refused = &Error{Code: 3109, SQLState: "HY000",
					Message: fmt.Sprintf("Generated column '%s' cannot refer to auto-increment column.", def.Name)}
			case other.Generated != nil && j > i:
				refused = &Error{Code: 3107, SQLState: "HY000",
					Message: "Generated column can refer only to generated columns defined prior to it."}
			}
			return refused == nil
		})
		if refused != nil {
			return refused
		}
	}
	return nil
}

// checkColumnLength refuses a string column longer than its type holds: 1074,
// measured on v8.5.5 under the default sql_mode, for CHAR over 255 characters,
// VARBINARY over 65535 bytes and VARCHAR over 65535 bytes in its character set
// (max = 16383 in utf8mb4). Outside a strict sql_mode a VARCHAR that long is
// made a TEXT instead (promoteDeclaredType), and is not refused.
func (c *Catalog) checkColumnLength(colDef *nodes.ColumnDef, charset string) error {
	dt := colDef.TypeName
	if dt == nil || dt.Length <= 0 {
		return nil
	}
	tooLong := func(max int) error {
		return &Error{Code: 1074, SQLState: "42000",
			Message: fmt.Sprintf("Column length too big for column '%s' (max = %d); use BLOB or TEXT instead", colDef.Name, max)}
	}
	switch strings.ToLower(dt.Name) {
	case "bit":
		if dt.Length > 64 {
			return &Error{Code: 1439, SQLState: "42000", Message: fmt.Sprintf("Display width out of range for column '%s' (max = 64)", colDef.Name)}
		}
	case "char", "character":
		if dt.Length > 255 {
			return tooLong(255)
		}
	case "varbinary":
		if dt.Length > 65535 && !c.nonStrict {
			return tooLong(65535)
		}
	case "varchar", "character varying":
		mb := charsetMaxLen(charset)
		if mb < 1 {
			mb = 1
		}
		if dt.Length*mb > 65535 && !c.nonStrict {
			return tooLong(65535 / mb)
		}
	}
	return nil
}

// alterAlgorithmIs reports whether an ALTER TABLE's last ALGORITHM clause is
// the one named.
func alterAlgorithmIs(cmds []*nodes.AlterTableCmd, name string) bool {
	algorithm := ""
	for _, cmd := range cmds {
		if cmd != nil && cmd.Type == nodes.ATAlgorithm {
			algorithm = cmd.Name
		}
	}
	return strings.EqualFold(strings.TrimSpace(algorithm), name)
}
