package catalog

import (
	"slices"
	"strconv"

	nodes "github.com/bytebase/omni/mariadb/ast"
)

// alterOrder returns the commands of an ALTER TABLE in an order that, run one
// by one, does what MariaDB does with them together: what drops or renames a
// column, index or CHECK names it as the table has it, and what adds one comes
// after. So RENAME COLUMN a TO b, RENAME COLUMN b TO a swaps two columns, and
// ADD KEY k (b), DROP KEY k replaces a key (mariadb:11.8.8). A key or constraint
// comes last, since it names the columns the statement leaves: ADD KEY k (c),
// ADD COLUMN c INT runs. So does the default of a column the statement adds.
// Only the table's own new name comes after, since a foreign key to the table
// names it as it was. The keys written in ADD COLUMN (a INT, KEY (b)) are keys
// like any other.
//
// The others move only when one brings a name that another takes away. Such a
// name's column or index is first given a stand-in name on tbl, which the
// command that renames it then names.
func alterOrder(tbl *Table, commands []*nodes.AlterTableCmd, actx *alterExecCtx) []*nodes.AlterTableCmd {
	type name struct {
		column bool
		key    string
	}
	brought := map[name]bool{}
	added := map[string]bool{}
	// takes returns the column or key a command takes away and the name it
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
			if !cmd.DropForeignKey {
				return name{false, toLower(cmd.Name)}, "", true
			}
		case nodes.ATRenameIndex:
			return name{false, toLower(cmd.Name)}, toLower(cmd.NewName), true
		}
		return name{}, "", false
	}
	for _, cmd := range commands {
		if from, to, ok := takes(cmd); ok && to != from.key {
			brought[name{from.column, to}] = true
		}
		for _, def := range columnsAdded(cmd) {
			brought[name{true, toLower(def.Name)}] = true
			added[toLower(def.Name)] = true
		}
		for _, con := range append([]*nodes.Constraint{cmd.Constraint}, cmd.Constraints...) {
			switch {
			case con == nil || con.Type == nodes.ConstrForeignKey || actx.skippedKeys[con]:
			case con.Type == nodes.ConstrPrimaryKey:
				brought[name{false, "primary"}] = true
			case con.Name != "":
				brought[name{false, toLower(con.Name)}] = true
			}
		}
	}
	var drops, renames, rest, defaults, keys, tableRenames []*nodes.AlterTableCmd
	for _, cmd := range commands {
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
		case cmd.Type == nodes.ATAlterColumnDefault && added[toLower(cmd.Name)]:
			defaults = append(defaults, cmd)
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
	return slices.Concat(drops, renames, rest, defaults, keys, tableRenames)
}

// setName renames a column or index of tbl with everything in the table that
// names it, and reports whether the table has it.
func setName(tbl *Table, column bool, key, to string) bool {
	if column {
		i, ok := tbl.colByName[key]
		if !ok {
			return false
		}
		renameColumn(tbl, tbl.Columns[i], to)
		return true
	}
	for _, idx := range tbl.Indexes {
		if toLower(idx.Name) == key {
			renameIndex(tbl, idx, to)
			return true
		}
	}
	return false
}
