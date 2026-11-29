package v1review

import (
	"testing"

	"github.com/bytebase/omni/mysql/ast"
)

func TestPredicates(t *testing.T) {
	type preds struct{ defines, readsType, drops, create bool }
	table := &ast.TableRef{Name: "t"}
	typed := &ast.ColumnDef{Name: "a", TypeName: &ast.DataType{Name: "INT"}}
	tests := []struct {
		name string
		sql  string
		node ast.Node
		want preds
	}{
		{name: "create table", sql: "CREATE TABLE t (a INT)", want: preds{defines: true, create: true}},
		{name: "create table like", sql: "CREATE TABLE t LIKE s", want: preds{create: true}},
		{name: "add column", sql: "ALTER TABLE t ADD COLUMN a INT", want: preds{defines: true}},
		{name: "add parenthesized columns", sql: "ALTER TABLE t ADD COLUMN (a INT, b INT)", want: preds{defines: true}},
		{name: "change column", sql: "ALTER TABLE t CHANGE COLUMN a b BIGINT", want: preds{defines: true, readsType: true}},
		{name: "modify column", sql: "ALTER TABLE t MODIFY COLUMN a BIGINT", want: preds{readsType: true}},
		{name: "drop column among others", sql: "ALTER TABLE t ADD INDEX i (a), DROP COLUMN b", want: preds{drops: true}},
		{name: "rename column", sql: "ALTER TABLE t RENAME COLUMN a TO b"},
		{name: "select", sql: "SELECT 1"},
		{name: "nil table", node: &ast.AlterTableStmt{Commands: []*ast.AlterTableCmd{{Type: ast.ATDropColumn}, {Type: ast.ATModifyColumn, Column: typed}}}},
		{name: "nil command", node: &ast.AlterTableStmt{Table: table, Commands: []*ast.AlterTableCmd{nil}}},
		{name: "add nil column entry", node: &ast.AlterTableStmt{Table: table, Commands: []*ast.AlterTableCmd{{Type: ast.ATAddColumn, Columns: []*ast.ColumnDef{nil}}}}, want: preds{defines: true}},
		{name: "modify without type", node: &ast.AlterTableStmt{Table: table, Commands: []*ast.AlterTableCmd{{Type: ast.ATModifyColumn, Column: &ast.ColumnDef{Name: "a"}}}}},
		{name: "create table without table", node: &ast.CreateTableStmt{Columns: []*ast.ColumnDef{typed}}, want: preds{create: true}},
		{name: "create table with nil column", node: &ast.CreateTableStmt{Table: table, Columns: []*ast.ColumnDef{nil}}, want: preds{create: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := tt.node
			if node == nil {
				node = parse(t, tt.sql)[0]
			}
			got := preds{DefinesColumn(node), ReadsColumnType(node), DropsColumn(node), IsCreateTable(node)}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
