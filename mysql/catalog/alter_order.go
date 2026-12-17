package catalog

import (
	"slices"
	"strconv"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// alterOrder returns the commands of an ALTER TABLE in an order that, run one
// by one, does what MySQL does with them together: what drops or renames a
// column or index names it as the table has it, and what adds one comes after.
// So RENAME COLUMN a TO b, RENAME COLUMN b TO a swaps two columns, and ADD KEY
// k (b), DROP KEY k replaces a key (mysql:8.0.46). A key or constraint comes
// last, since it is over the columns the statement leaves: ADD KEY k (a(3)),
// MODIFY a VARCHAR(20) runs over an INT a. Only the table's own new name comes
// after, since a foreign key to the table names it as it was. The keys written
// in ADD COLUMN (a INT, KEY (b)) are keys like any other.
//
// The others move only when one brings a name that another takes away. Such a
// name's column or index is first given a stand-in name on tbl, which the
// command that renames it then names. partitioned is true when tbl keeps its
// partitioning, whose columns no command takes away (3855).
func alterOrder(tbl *Table, commands []*nodes.AlterTableCmd, partitioned bool) ([]*nodes.AlterTableCmd, error) {
	type name struct {
		column bool
		key    string
	}
	brought := map[name]bool{}
	added := map[string]bool{}
	// takes returns the column or index a command takes away and the name it
	// gives it, "" for a drop.
	takes := func(cmd *nodes.AlterTableCmd) (from name, to string, ok bool) {
		switch cmd.Type {
		case nodes.ATDropColumn:
			return name{true, toLower(cmd.Name)}, "", true
		case nodes.ATRenameColumn:
			return name{true, toLower(cmd.Name)}, toLower(cmd.NewName), true
		case nodes.ATChangeColumn:
			if cmd.Column != nil {
				return name{true, toLower(cmd.Name)}, toLower(cmd.Column.Name), true
			}
		case nodes.ATDropIndex:
			return name{false, toLower(cmd.Name)}, "", true
		case nodes.ATDropConstraint:
			if cmd.ConstraintKeyword == nodes.ConstraintKeywordConstraint || cmd.ConstraintKeyword == nodes.ConstraintKeywordPrimaryKey {
				return name{false, toLower(cmd.Name)}, "", true
			}
		case nodes.ATRenameIndex:
			return name{false, toLower(cmd.Name)}, toLower(cmd.NewName), true
		}
		return name{}, "", false
	}
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		if from, to, ok := takes(cmd); ok && to != from.key {
			brought[name{from.column, to}] = true
		}
		if cmd.Type == nodes.ATAddColumn {
			for _, def := range alterColumnDefs(cmd) {
				if def != nil {
					brought[name{true, toLower(def.Name)}] = true
					added[toLower(def.Name)] = true
				}
			}
		}
		for _, con := range alterConstraints(cmd) {
			switch {
			case con == nil || con.Type == nodes.ConstrForeignKey || con.Type == nodes.ConstrCheck:
			case con.Type == nodes.ConstrPrimaryKey:
				brought[name{false, "primary"}] = true
			case con.Name != "":
				brought[name{false, toLower(con.Name)}] = true
			}
		}
	}
	var drops, renames, rest, keys, tableRenames []*nodes.AlterTableCmd
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		if cmd.Type == nodes.ATAddColumn && len(cmd.Constraints) > 0 {
			for _, con := range cmd.Constraints {
				keys = append(keys, &nodes.AlterTableCmd{Loc: cmd.Loc, Type: nodes.ATAddConstraint, Constraint: con})
			}
			columns := *cmd
			columns.Constraints = nil
			cmd = &columns
		}
		from, to, ok := takes(cmd)
		switch {
		case cmd.Constraint != nil:
			keys = append(keys, cmd)
		case cmd.Type == nodes.ATRenameTable:
			tableRenames = append(tableRenames, cmd)
		case !ok || to == from.key || !brought[from]:
			rest = append(rest, cmd)
		case to == "":
			drops = append(drops, cmd)
			if from.column && added[from.key] {
				if tbl.replacedColumns == nil {
					tbl.replacedColumns = map[string]bool{}
				}
				tbl.replacedColumns[from.key] = true
			}
		case from.column && partitioned && partitionUsesColumn(tbl, cmd.Name):
			return nil, errDependentByPartitionFunc(cmd.Name)
		default:
			standIn := "\x00" + strconv.Itoa(len(renames))
			if !setName(tbl, from.column, from.key, standIn) {
				rest = append(rest, cmd)
				continue
			}
			moved := *cmd
			moved.Name = standIn
			renames = append(renames, &moved)
		}
	}
	return slices.Concat(drops, renames, rest, keys, tableRenames), nil
}

// setName renames a column or index of tbl with everything in the table that
// names it, and reports whether the table has it.
func setName(tbl *Table, column bool, key, to string) bool {
	if column {
		i, ok := tbl.colByName[key]
		if !ok {
			return false
		}
		tbl.Columns[i].Name = to
		updateColumnRefsInIndexes(tbl, key, to)
		rebuildColIndex(tbl)
		return true
	}
	for _, idx := range tbl.Indexes {
		if toLower(idx.Name) == key {
			idx.Name = to
			for _, con := range tbl.Constraints {
				if toLower(con.IndexName) == key {
					con.IndexName, con.Name = to, to
				}
			}
			return true
		}
	}
	return false
}
