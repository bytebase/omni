package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	nodes "github.com/bytebase/omni/tidb/ast"
)

// alterActions returns the actions TiDB reads in an ALTER TABLE, each the
// commands it is made of (ResolveAlterTableSpec in pkg/ddl/executor.go): a run
// of table options without commas is one, ADD COLUMN (...) is one for each
// column and constraint, and ALGORITHM and LOCK are none.
func alterActions(cmds []*nodes.AlterTableCmd) [][]*nodes.AlterTableCmd {
	var actions [][]*nodes.AlterTableCmd
	for _, cmd := range cmds {
		switch {
		case cmd == nil || cmd.Type == nodes.ATAlgorithm || cmd.Type == nodes.ATLock:
		case cmd.SameAction && len(actions) > 0:
			last := len(actions) - 1
			actions[last] = append(actions[last], cmd)
		case cmd.Type == nodes.ATAddColumn && cmd.Column == nil:
			for _, def := range cmd.Columns {
				one := *cmd
				one.Column, one.Columns, one.Constraints = def, nil, nil
				actions = append(actions, []*nodes.AlterTableCmd{&one})
			}
			for _, con := range cmd.Constraints {
				actions = append(actions, []*nodes.AlterTableCmd{{Loc: cmd.Loc, Type: nodes.ATAddConstraint, Constraint: con, IfNotExists: cmd.IfNotExists}})
			}
		default:
			actions = append(actions, []*nodes.AlterTableCmd{cmd})
		}
	}
	return actions
}

// execAlterAction runs one action on the table.
func (c *Catalog) execAlterAction(db *Database, tbl *Table, action []*nodes.AlterTableCmd) error {
	if action[0].Type == nodes.ATTableOption {
		return c.execAlterTableOptionRun(tbl, action)
	}
	return c.execAlterCmd(db, tbl, action[0])
}

// checkActions refuses what TiDB does of an ALTER TABLE of several actions
// before it changes the table. Each action is judged against the table as it
// is, then whether it may run beside others, and then whether two of them work
// on one column or index (checkMultiSchemaInfo in
// pkg/ddl/multi_schema_change.go). It returns the actions without those their
// IF [NOT] EXISTS makes a note.
func (c *Catalog) checkActions(db *Database, tbl *Table, actions [][]*nodes.AlterTableCmd) ([][]*nodes.AlterTableCmd, error) {
	var run [][]*nodes.AlterTableCmd
	var info multiSchemaInfo
	foreignKeyID := tbl.maxForeignKeyID
	for _, action := range actions {
		if c.actionSkips(tbl, action[0]) {
			continue
		}
		if con := action[0].Constraint; con != nil && con.Type == nodes.ConstrForeignKey && fkName(con) == "" {
			// TiDB names the statement's unnamed foreign keys first.
			foreignKeyID++
			cmd, named := *action[0], *con
			named.Name = fmt.Sprintf("fk_%d", foreignKeyID)
			cmd.Constraint = &named
			action = []*nodes.AlterTableCmd{&cmd}
		}
		// The trial runs on a copy, so the table keeps its own constraints,
		// which alterExisting holds.
		before := *tbl
		*tbl = cloneTable(tbl)
		err := c.execAlterAction(db, tbl, action)
		undoAlter(db, toLower(before.Name), tbl, before)
		c.pendingRetargets = nil
		if err != nil {
			return nil, err
		}
		for _, cmd := range action {
			if job := c.jobOfItsOwn(tbl, cmd); job != "" {
				return nil, errMultiSchemaChange(job)
			}
			info.add(tbl, cmd)
		}
		run = append(run, action)
	}
	return run, info.check(tbl)
}

// actionSkips reports whether IF [NOT] EXISTS, or a name that stays the same,
// leaves an action nothing to do.
func (c *Catalog) actionSkips(tbl *Table, cmd *nodes.AlterTableCmd) bool {
	switch cmd.Type {
	case nodes.ATAddColumn:
		return cmd.IfNotExists && cmd.Column != nil && tbl.GetColumn(cmd.Column.Name) != nil
	case nodes.ATDropColumn, nodes.ATChangeColumn:
		return cmd.IfExists && tbl.GetColumn(cmd.Name) == nil
	case nodes.ATModifyColumn:
		return cmd.IfExists && cmd.Column != nil && tbl.GetColumn(cmd.Column.Name) == nil
	case nodes.ATDropIndex:
		return cmd.IfExists && findIndexByName(tbl, cmd.Name) == nil
	case nodes.ATAddIndex, nodes.ATAddConstraint:
		con := cmd.Constraint
		return con != nil && con.IfNotExists && con.Type == nodes.ConstrIndex && con.Name != "" && findIndexByName(tbl, con.Name) != nil
	case nodes.ATRenameIndex:
		return cmd.Name == cmd.NewName && findIndexByName(tbl, cmd.Name) != nil
	case nodes.ATRenameTable:
		return cmd.NewTable != nil && eqFoldStr(cmp.Or(cmd.NewTable.Schema, c.currentDB), tbl.Database.Name) && eqFoldStr(cmd.NewTable.Name, tbl.Name)
	}
	return false
}

// jobOfItsOwn returns the job, as TiDB names it, of an action that only runs
// alone (fillMultiSchemaInfo), and "" for any other.
func (c *Catalog) jobOfItsOwn(tbl *Table, cmd *nodes.AlterTableCmd) string {
	switch cmd.Type {
	case nodes.ATRenameTable:
		return "rename table"
	case nodes.ATAddPartition, nodes.ATAddLastPartition:
		return "add partition"
	case nodes.ATDropPartition, nodes.ATDropFirstPartition:
		return "drop partition"
	case nodes.ATTruncatePartition:
		return "truncate partition"
	case nodes.ATCoalescePartition, nodes.ATReorganizePartition:
		return "alter table reorganize partition"
	case nodes.ATExchangePartition:
		return "exchange partition"
	case nodes.ATPartitionBy:
		return "alter table partition by"
	case nodes.ATRemovePartitioning:
		return "alter table remove partitioning"
	case nodes.ATSetTiFlashReplica:
		return "set tiflash replica"
	case nodes.ATCache:
		return "alter table cache"
	case nodes.ATAttributes:
		return "alter table attributes"
	case nodes.ATPartitionAttributes:
		return "alter table partition attributes"
	case nodes.ATPartitionOptions:
		return "alter table partition placement"
	case nodes.ATRemoveTTL:
		return "alter table no_ttl"
	case nodes.ATDropConstraint:
		if c.checkConstraints && isDropOfCheck(tbl, cmd) {
			return "drop check constraint"
		}
	case nodes.ATAddConstraint:
		if c.checkConstraints && cmd.Constraint != nil && cmd.Constraint.Type == nodes.ConstrCheck {
			return "add check constraint"
		}
	case nodes.ATTableOption:
		switch toLower(cmd.Option.Name) {
		case "shard_row_id_bits":
			if cmd.Option.Value != strconv.Itoa(tbl.ShardRowIDBits) {
				return "shard row ID"
			}
		case "auto_id_cache":
			return "modify auto id cache"
		case "auto_random_base":
			return "rebase auto_random ID"
		case "placement policy":
			return "alter table placement"
		case "affinity":
			return "alter table affinity"
		case "ttl", "ttl_enable", "ttl_job_interval":
			return "alter table ttl"
		}
	}
	return ""
}

// multiSchemaInfo lists, lowered and in order, what the actions of an ALTER
// TABLE work on, as TiDB's MultiSchemaInfo does.
type multiSchemaInfo struct {
	addColumns, dropColumns, positionColumns, modifyColumns, relativeColumns []string
	addIndexes, dropIndexes, alterIndexes                                    []string
	foreignKeys                                                              [][]string
}

func (m *multiSchemaInfo) add(tbl *Table, cmd *nodes.AlterTableCmd) {
	to := func(list *[]string, names ...string) {
		for _, name := range names {
			if name != "" {
				*list = append(*list, toLower(name))
			}
		}
	}
	switch cmd.Type {
	case nodes.ATAddColumn:
		if cmd.Column != nil {
			to(&m.addColumns, cmd.Column.Name)
			if cmd.Column.Generated != nil {
				to(&m.relativeColumns, exprColumnNames(cmd.Column.Generated.Expr)...)
			}
		}
		to(&m.positionColumns, cmd.After)
	case nodes.ATDropColumn:
		to(&m.dropColumns, cmd.Name)
	case nodes.ATModifyColumn, nodes.ATChangeColumn, nodes.ATRenameColumn:
		from, name := cmd.Name, cmd.NewName
		if cmd.Column != nil {
			name = cmd.Column.Name
		}
		if from == "" || eqFoldStr(from, name) {
			to(&m.modifyColumns, name)
		} else {
			to(&m.addColumns, name)
			to(&m.dropColumns, from)
		}
		to(&m.positionColumns, cmd.After)
	case nodes.ATAlterColumnDefault:
		to(&m.modifyColumns, cmd.Name)
	case nodes.ATDropIndex:
		to(&m.dropIndexes, cmd.Name)
	case nodes.ATDropConstraint:
		if cmd.PrimaryKey {
			to(&m.dropIndexes, "primary")
		}
	case nodes.ATRenameIndex:
		to(&m.addIndexes, cmd.Name)
		to(&m.dropIndexes, cmd.NewName)
	case nodes.ATAlterIndexVisible, nodes.ATAlterIndexInvisible:
		to(&m.alterIndexes, cmd.Name)
	case nodes.ATAddIndex, nodes.ATAddConstraint:
		con := cmd.Constraint
		if con == nil {
			return
		}
		cols := extractColumnNames(con)
		switch con.Type {
		case nodes.ConstrPrimaryKey:
			to(&m.addIndexes, "primary")
		case nodes.ConstrForeignKey:
			m.foreignKeys = append(m.foreignKeys, cols)
			if servesForeignKey(tbl, cols) {
				return
			}
			to(&m.addIndexes, fkName(con))
		case nodes.ConstrIndex, nodes.ConstrUnique:
			name := con.Name
			if name == "" && len(cols) > 0 {
				name = allocIndexName(tbl, cols[0])
			}
			to(&m.addIndexes, name)
			for _, part := range con.IndexColumns {
				if part.Functional {
					to(&m.relativeColumns, exprColumnNames(part.Expr)...)
				}
			}
		default:
			return
		}
		to(&m.relativeColumns, cols...)
	}
}

// check refuses two actions on one column or index (8200), dropping every
// column (1090), and dropping the only index a foreign key the statement adds
// has (1553).
func (m *multiSchemaInfo) check(tbl *Table) error {
	seen := map[string]bool{}
	twice := func(kind string, names []string, add bool) error {
		for _, name := range names {
			if seen[name] {
				return &Error{Code: ErrUnsupportedDDL, SQLState: sqlState(ErrUnsupportedDDL), Message: fmt.Sprintf("Unsupported operate same %s '%s'", kind, name)}
			}
			if add {
				seen[name] = true
			}
		}
		return nil
	}
	for _, columns := range []struct {
		names []string
		add   bool
	}{{m.addColumns, true}, {m.dropColumns, true}, {m.positionColumns, false}, {m.modifyColumns, true}, {m.relativeColumns, false}} {
		if err := twice("column", columns.names, columns.add); err != nil {
			return err
		}
	}
	clear(seen)
	for _, indexes := range [][]string{m.addIndexes, m.dropIndexes, m.alterIndexes} {
		if err := twice("index", indexes, true); err != nil {
			return err
		}
	}
	if len(tbl.Columns)+len(m.addColumns) <= len(m.dropColumns) {
		return &Error{Code: 1090, SQLState: "42000", Message: "You can't delete all columns with ALTER TABLE; use DROP TABLE instead"}
	}
	for _, cols := range m.foreignKeys {
		dropped := ""
		for _, idx := range tbl.Indexes {
			if !indexCoversColumns(idx, cols) {
				continue
			}
			if !slices.Contains(m.dropIndexes, toLower(idx.Name)) {
				dropped = ""
				break
			}
			if dropped == "" {
				dropped = idx.Name
			}
		}
		if dropped != "" {
			return errDropIndexNeededInFK(dropped)
		}
	}
	return nil
}

// checkColumnReaders refuses dropping or renaming a column that a generated
// column (3108) or an expression index (3837) reads.
func checkColumnReaders(tbl *Table, col *Column) error {
	for _, gc := range tbl.Columns {
		if gc.Generated != nil && gc != col && generatedExprReferencesColumn(gc.Generated.Expr, col.Name) {
			return errDependentByGeneratedColumn(col.Name)
		}
	}
	for _, idx := range tbl.Indexes {
		for _, part := range idx.Columns {
			if part.Expr != "" && generatedExprReferencesColumn(part.Expr, col.Name) {
				return errDependentByExpressionIndex(col.Name)
			}
		}
	}
	return nil
}

// checkModifyColumnKeys refuses a MODIFY or CHANGE whose definition declares a
// key or a reference, or AUTO_INCREMENT over a column without it (8200).
func checkModifyColumnKeys(col *Column, def *nodes.ColumnDef) error {
	autoIncrement := def.AutoIncrement
	for _, cc := range def.Constraints {
		message := ""
		switch cc.Type {
		case nodes.ColConstrPrimaryKey:
			message = "can't change column constraint (PRIMARY KEY)"
		case nodes.ColConstrUnique:
			message = "can't change column constraint (UNIQUE KEY)"
		case nodes.ColConstrReferences:
			message = "Unsupported modify column: can't modify with references"
		case nodes.ColConstrAutoIncrement:
			autoIncrement = true
		}
		if message != "" {
			return &Error{Code: ErrUnsupportedDDL, SQLState: sqlState(ErrUnsupportedDDL), Message: message}
		}
	}
	if autoIncrement && !col.AutoIncrement {
		return &Error{Code: ErrUnsupportedDDL, SQLState: sqlState(ErrUnsupportedDDL), Message: "Unsupported modify column: can't set auto_increment"}
	}
	return nil
}

// checkForeignKeyColumns refuses a foreign key over a column the table does not
// have (1072).
func checkForeignKeyColumns(tbl *Table, cols []string) error {
	for _, name := range cols {
		if tbl.GetColumn(name) == nil {
			return errCreateTablePKColumnDoesNotExist(name)
		}
	}
	return nil
}

// dropNeedlessPrefixes makes a key over col, a column a MODIFY or CHANGE defines
// anew, cover all of it where the key's prefix is no shorter than the column, or
// the column's type takes none.
func dropNeedlessPrefixes(tbl *Table, col *Column) {
	if isBlobOrTextKeyType(col.DataType) {
		return
	}
	for _, idx := range tbl.Indexes {
		for _, part := range idx.Columns {
			if eqFoldStr(part.Name, col.Name) && part.Length >= columnCharLength(col) {
				part.Length = 0
			}
		}
	}
}

// isNumericOrTemporalType reports whether a type is a number or a time, over
// which a key takes no prefix.
func isNumericOrTemporalType(dataType string) bool {
	switch toLower(dataType) {
	case "tinyint", "smallint", "mediumint", "int", "bigint", "decimal", "float", "double", "bit",
		"date", "datetime", "timestamp", "time", "year":
		return true
	}
	return false
}

// checkModifyGenerated refuses a MODIFY or CHANGE (3106) that makes a VIRTUAL
// column one the table stores or the reverse, that gives a stored column another
// expression, or that redefines a VIRTUAL column a key reads.
func checkModifyGenerated(tbl *Table, col *Column, def *nodes.ColumnDef) error {
	unsupported := func(what string) error {
		return &Error{Code: ErrUnsupportedGeneratedStorageChange, SQLState: sqlState(ErrUnsupportedGeneratedStorageChange),
			Message: "'" + what + "' is not supported for generated columns."}
	}
	wasStored, stored := col.Generated == nil || col.Generated.Stored, def.Generated == nil || def.Generated.Stored
	switch {
	case wasStored != stored:
		return unsupported("Changing the STORED status")
	case def.Generated == nil:
	case stored && (col.Generated == nil || col.Generated.Expr != generationExpr(def.Generated.Expr)):
		return unsupported("modifying a stored column")
	case !stored && columnInAnyIndex(tbl, col.Name):
		return unsupported("modifying an indexed column")
	}
	return nil
}
