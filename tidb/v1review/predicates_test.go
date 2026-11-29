package v1review

import (
	"testing"

	"github.com/bytebase/omni/tidb/ast"
)

func TestPredicates(t *testing.T) {
	type preds struct{ defines, readsType, drops, alter bool }
	table := &ast.TableRef{Name: "t"}
	typed := &ast.ColumnDef{Name: "a", TypeName: &ast.DataType{Name: "INT"}}
	tests := []struct {
		name string
		sql  string
		node ast.Node
		want preds
	}{
		{name: "create table", sql: "CREATE TABLE t (a INT)", want: preds{defines: true}},
		{name: "create table like", sql: "CREATE TABLE t LIKE s"},
		{name: "add column", sql: "ALTER TABLE t ADD COLUMN a INT", want: preds{defines: true, alter: true}},
		{name: "add parenthesized columns", sql: "ALTER TABLE t ADD COLUMN (a INT, b INT)", want: preds{defines: true, alter: true}},
		{name: "change column", sql: "ALTER TABLE t CHANGE COLUMN a b BIGINT", want: preds{defines: true, readsType: true, alter: true}},
		{name: "modify column", sql: "ALTER TABLE t MODIFY COLUMN a BIGINT", want: preds{readsType: true, alter: true}},
		{name: "drop column among others", sql: "ALTER TABLE t ADD INDEX i (a), DROP COLUMN b", want: preds{drops: true, alter: true}},
		{name: "rename column", sql: "ALTER TABLE t RENAME COLUMN a TO b", want: preds{alter: true}},
		{name: "select", sql: "SELECT 1"},
		{name: "nil table", node: &ast.AlterTableStmt{Commands: []*ast.AlterTableCmd{{Type: ast.ATDropColumn}, {Type: ast.ATModifyColumn, Column: typed}}}, want: preds{alter: true}},
		{name: "nil command", node: &ast.AlterTableStmt{Table: table, Commands: []*ast.AlterTableCmd{nil}}, want: preds{alter: true}},
		{name: "add nil column entry", node: &ast.AlterTableStmt{Table: table, Commands: []*ast.AlterTableCmd{{Type: ast.ATAddColumn, Columns: []*ast.ColumnDef{nil}}}}, want: preds{alter: true}},
		{name: "modify without type", node: &ast.AlterTableStmt{Table: table, Commands: []*ast.AlterTableCmd{{Type: ast.ATModifyColumn, Column: &ast.ColumnDef{Name: "a"}}}}, want: preds{alter: true}},
		{name: "modify without column name", node: &ast.AlterTableStmt{Table: table, Commands: []*ast.AlterTableCmd{{Type: ast.ATModifyColumn, Column: &ast.ColumnDef{TypeName: typed.TypeName}}}}, want: preds{alter: true}},
		{name: "change without old name", node: &ast.AlterTableStmt{Table: table, Commands: []*ast.AlterTableCmd{{Type: ast.ATChangeColumn, Column: typed}}}, want: preds{defines: true, alter: true}},
		{name: "create table without table", node: &ast.CreateTableStmt{Columns: []*ast.ColumnDef{typed}}},
		{name: "create table with nil column", node: &ast.CreateTableStmt{Table: table, Columns: []*ast.ColumnDef{nil}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := tt.node
			if node == nil {
				node = parse(t, tt.sql)[0]
			}
			got := preds{DefinesColumn(node), ReadsColumnType(node), DropsColumn(node), IsAlterTable(node)}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCreateTableLocStart(t *testing.T) {
	nodes := parse(t, "SELECT 1;  CREATE TABLE t (a INT)")
	if start, ok := CreateTableLocStart(nodes[0]); ok || start != 0 {
		t.Errorf("SELECT: got (%d, %v), want (0, false)", start, ok)
	}
	if start, ok := CreateTableLocStart(nodes[1]); !ok || start != 11 {
		t.Errorf("CREATE TABLE: got (%d, %v), want (11, true)", start, ok)
	}
}
