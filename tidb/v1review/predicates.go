package v1review

import (
	"slices"

	"github.com/bytebase/omni/tidb/ast"
)

// DefinesColumn reports whether a statement defines a column the way the V1
// column rules read one: a CREATE TABLE with a table and a non-nil column, or
// an ALTER TABLE with a table whose ADD COLUMN carries a column or a non-nil
// entry of a parenthesized list, or whose CHANGE COLUMN carries a column.
func DefinesColumn(node ast.Node) bool {
	if n, ok := node.(*ast.CreateTableStmt); ok {
		return n.Table != nil && slices.ContainsFunc(n.Columns, func(col *ast.ColumnDef) bool { return col != nil })
	}
	return hasAlterCmd(node, func(cmd *ast.AlterTableCmd) bool {
		return (cmd.Type == ast.ATAddColumn && (cmd.Column != nil || slices.ContainsFunc(cmd.Columns, func(col *ast.ColumnDef) bool { return col != nil }))) ||
			(cmd.Type == ast.ATChangeColumn && cmd.Column != nil)
	})
}

// ReadsColumnType reports whether a statement is an ALTER TABLE with a table
// whose CHANGE COLUMN with an old name, or MODIFY COLUMN with a column name,
// carries a column with a type, which V1 compares against the original
// column's type.
func ReadsColumnType(node ast.Node) bool {
	return hasAlterCmd(node, func(cmd *ast.AlterTableCmd) bool {
		if cmd.Column == nil || cmd.Column.TypeName == nil {
			return false
		}
		switch cmd.Type {
		case ast.ATChangeColumn:
			return cmd.Name != ""
		case ast.ATModifyColumn:
			return cmd.Column.Name != ""
		default:
			return false
		}
	})
}

// DropsColumn reports whether a statement is an ALTER TABLE with a table and
// a DROP COLUMN.
func DropsColumn(node ast.Node) bool {
	return hasAlterCmd(node, func(cmd *ast.AlterTableCmd) bool { return cmd.Type == ast.ATDropColumn })
}

// IsAlterTable reports whether a statement is an ALTER TABLE.
func IsAlterTable(node ast.Node) bool {
	_, ok := node.(*ast.AlterTableStmt)
	return ok
}

// CreateTableLocStart returns where a CREATE TABLE starts, and false for any
// other statement.
func CreateTableLocStart(node ast.Node) (int, bool) {
	if n, ok := node.(*ast.CreateTableStmt); ok {
		return n.Loc.Start, true
	}
	return 0, false
}

// hasAlterCmd reports whether node is an ALTER TABLE with a table and a
// non-nil command that match accepts.
func hasAlterCmd(node ast.Node, match func(*ast.AlterTableCmd) bool) bool {
	alter, ok := node.(*ast.AlterTableStmt)
	if !ok || alter.Table == nil {
		return false
	}
	return slices.ContainsFunc(alter.Commands, func(cmd *ast.AlterTableCmd) bool {
		return cmd != nil && match(cmd)
	})
}
