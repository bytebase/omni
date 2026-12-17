package catalog

import (
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

// checkTogether refuses the clauses OceanBase does not take beside another in
// one ALTER TABLE: a CHECK constraint, a foreign key, and DROP PRIMARY KEY but
// with the ADD PRIMARY KEY that replaces it.
func checkTogether(tbl *Table, commands []*nodes.AlterTableCmd) error {
	dropsPrimary, addsPrimary, foreignKey := false, false, (*nodes.Constraint)(nil)
	commands = slices.DeleteFunc(slices.Clone(commands), doesNothing)
	if len(commands) < 2 {
		return nil
	}
	for _, cmd := range commands {
		check := cmd.Type == nodes.ATAlterCheckEnforced
		for _, col := range append([]*nodes.ColumnDef{cmd.Column}, cmd.Columns...) {
			check = check || col != nil && slices.ContainsFunc(col.Constraints, func(con *nodes.ColumnConstraint) bool {
				return con.Type == nodes.ColConstrCheck
			})
		}
		if con := cmd.Constraint; con != nil {
			switch con.Type {
			case nodes.ConstrCheck:
				check = true
			case nodes.ConstrForeignKey:
				if foreignKey != nil && foreignKey.Name != "" && strings.EqualFold(foreignKey.Name, con.Name) {
					return errCannotAddForeign()
				}
				foreignKey = con
			case nodes.ConstrPrimaryKey:
				addsPrimary = true
			}
		}
		if check {
			return errNotSupported("Add/modify constraint together with other DDLs")
		}
		dropsPrimary = dropsPrimary || dropsPrimaryKey(cmd)
	}
	switch {
	case foreignKey != nil:
		for _, name := range foreignKey.Columns {
			if tbl.GetColumn(name) == nil {
				return errFKNoSuchColumn()
			}
		}
		return errNotSupported("Add/modify foreign key together with other DDLs")
	case dropsPrimary && !(addsPrimary && len(commands) == 2):
		return errNotSupported("Multiple complex DDLs about primary in single stmt")
	case addsPrimary && !dropsPrimary && tableHasIndex(tbl, "PRIMARY"):
		return errMultiplePriKey()
	}
	return nil
}

// doesNothing reports whether OceanBase reads a clause and does nothing with
// it: ALGORITHM, LOCK, and the table options it only parses.
func doesNothing(cmd *nodes.AlterTableCmd) bool {
	if cmd.Type == nodes.ATTableOption && cmd.Option != nil {
		switch toLower(cmd.Option.Name) {
		case "connection", "insert_method", "key_block_size", "max_rows", "min_rows", "pack_keys",
			"stats_auto_recalc", "stats_persistent", "stats_sample_pages":
			return true
		}
	}
	return cmd.Type == nodes.ATAlgorithm || cmd.Type == nodes.ATLock
}

func dropsPrimaryKey(cmd *nodes.AlterTableCmd) bool {
	return cmd.Type == nodes.ATDropConstraint && cmd.ConstraintKeyword == nodes.ConstraintKeywordPrimaryKey
}

// standIn starts the name alterOrder stands in for another, and is in no name.
const standIn = "\x00"

// alterOrder returns the commands of an ALTER TABLE in an order that, run one
// by one, does what OceanBase does with them together. A command names a column
// or key as the table has it, and a column it changes or renames no other
// command may (1054). What the statement renames gives up its name at once, so
// RENAME COLUMN a TO b, RENAME COLUMN b TO a swaps two columns, but a column it
// drops keeps its own: DROP a, ADD a INT is 1060 and DROP a, ADD b INT AFTER a
// runs. A key is renamed to no name the table has, though a key the statement
// adds may take the old one. A key comes after the columns it may name, and the
// table's new name last.
//
// A renamed column or key whose name another command takes is first given a
// stand-in name on tbl, its own after standIn, which the commands then use for
// it.
func alterOrder(tbl *Table, commands []*nodes.AlterTableCmd) ([]*nodes.AlterTableCmd, error) {
	type name struct {
		column bool
		key    string
	}
	if IgnoresKeys(commands) {
		commands = slices.DeleteFunc(slices.Clone(commands), touchesKey)
	}
	taken := map[name]bool{}
	changed := map[string]bool{}
	renamed := map[name]bool{}
	rename := func(column bool, from, to string) {
		taken[name{column, toLower(to)}] = true
		if toLower(from) != toLower(to) {
			renamed[name{column, toLower(from)}] = true
		}
	}
	for _, cmd := range commands {
		switch cmd.Type {
		case nodes.ATAddColumn:
			for _, col := range append([]*nodes.ColumnDef{cmd.Column}, cmd.Columns...) {
				if col != nil {
					taken[name{true, toLower(col.Name)}] = true
				}
			}
		case nodes.ATModifyColumn, nodes.ATChangeColumn, nodes.ATRenameColumn, nodes.ATAlterColumnDefault:
			from := cmd.Name
			if cmd.Type == nodes.ATModifyColumn {
				from = cmd.Column.Name
			}
			if tbl.GetColumn(from) == nil || changed[toLower(from)] {
				return nil, errNoSuchColumn(from, tbl.Name)
			}
			changed[toLower(from)] = true
			switch cmd.Type {
			case nodes.ATChangeColumn:
				rename(true, from, cmd.Column.Name)
			case nodes.ATRenameColumn:
				if err := checkRenamedColumn(tbl, from); err != nil {
					return nil, err
				}
				rename(true, from, cmd.NewName)
			}
		case nodes.ATRenameIndex:
			if err := checkRenamedIndex(tbl, cmd); err != nil {
				return nil, err
			}
			rename(false, cmd.Name, cmd.NewName)
		}
		if con := cmd.Constraint; con != nil && con.Name != "" {
			taken[name{false, toLower(con.Name)}] = true
		}
	}
	addsKey, dropsKey := false, false
	for _, cmd := range commands {
		addsKey = addsKey || touchesKey(cmd) && cmd.Constraint != nil
		dropsKey = dropsKey || cmd.Type == nodes.ATDropIndex
		switch {
		case cmd.IfExists:
		case cmd.Type == nodes.ATDropColumn && (tbl.GetColumn(cmd.Name) == nil || renamed[name{true, toLower(cmd.Name)}]),
			cmd.Type == nodes.ATDropIndex && !tableHasIndex(tbl, cmd.Name):
			return nil, errCantDropKey(cmd.Name)
		}
	}
	if addsKey && dropsKey {
		return nil, &Error{Code: 4179, SQLState: "HY000", Message: "Dropping and adding indexes at the same time is a high-risk operation, which is not supported"}
	}

	standIns := map[name]string{}
	for from := range renamed {
		if taken[from] {
			standIns[from] = standIn + from.key
			setName(tbl, from.column, from.key, standIns[from])
		}
	}
	current := func(column bool, n string) string {
		if s, ok := standIns[name{column, toLower(n)}]; ok {
			return s
		}
		return n
	}
	var first, keys, drops, tableRenames []*nodes.AlterTableCmd
	foreignKeys := map[string]bool{}
	for _, cmd := range commands {
		moved := *cmd
		moved.After, moved.Before = current(true, cmd.After), current(true, cmd.Before)
		switch cmd.Type {
		case nodes.ATChangeColumn, nodes.ATRenameColumn:
			moved.Name = current(true, cmd.Name)
			delete(standIns, name{true, toLower(cmd.Name)})
			first = append(first, &moved)
		case nodes.ATRenameIndex:
			moved.Name = current(false, cmd.Name)
			first = append(first, &moved)
		case nodes.ATDropConstraint:
			if cmd.ConstraintKeyword == nodes.ConstraintKeywordForeignKey {
				// Dropping one twice is dropping it once.
				if foreignKeys[toLower(cmd.Name)] {
					continue
				}
				foreignKeys[toLower(cmd.Name)] = true
			}
			first = append(first, cmd)
		case nodes.ATDropColumn:
			drops = append(drops, cmd)
		case nodes.ATAddConstraint, nodes.ATAddIndex:
			keys = append(keys, cmd)
		case nodes.ATRenameTable:
			tableRenames = append(tableRenames, cmd)
		default:
			first = append(first, &moved)
		}
	}
	return slices.Concat(first, drops, keys, tableRenames), nil
}

// IgnoresKeys reports whether an ALTER TABLE adds, drops or renames a key other
// than the primary one beside a PARTITION BY or a CONVERT TO CHARACTER SET:
// OceanBase runs the statement and leaves the keys as they are.
func IgnoresKeys(commands []*nodes.AlterTableCmd) bool {
	return slices.ContainsFunc(commands, touchesKey) && slices.ContainsFunc(commands, func(cmd *nodes.AlterTableCmd) bool {
		return cmd.Type == nodes.ATPartitionBy || cmd.Type == nodes.ATConvertCharset
	})
}

// touchesKey reports whether a command adds, drops or renames a key other than
// the primary one.
func touchesKey(cmd *nodes.AlterTableCmd) bool {
	if con := cmd.Constraint; con != nil {
		_, ok := constraintKeyKind(con)
		return ok && con.Type != nodes.ConstrPrimaryKey
	}
	return cmd.Type == nodes.ATDropIndex || cmd.Type == nodes.ATRenameIndex
}

// setName renames a column or key of tbl with everything in the table that
// names it.
func setName(tbl *Table, column bool, key, to string) {
	if column {
		tbl.Columns[tbl.colByName[key]].Name = to
		updateColumnRefsInIndexes(tbl, key, to)
		rebuildColIndex(tbl)
		return
	}
	for _, idx := range tbl.Indexes {
		if toLower(idx.Name) == key {
			idx.Name = to
		}
	}
	for _, con := range tbl.Constraints {
		if toLower(con.IndexName) == key {
			con.IndexName, con.Name = to, to
		}
	}
}
