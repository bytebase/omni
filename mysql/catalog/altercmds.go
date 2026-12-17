package catalog

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/deparse"
)

func (c *Catalog) alterTable(stmt *nodes.AlterTableStmt) error {
	// The checks MySQL makes while preparing the statement answer ahead of the
	// table it names and of the database: mysql:8.0.46 answers 1439 for
	// `ALTER TABLE nosuchdb.a ADD a INT(256)`.
	if err := c.alterDefinitions(stmt.Commands); err != nil {
		return err
	}
	// Resolve database.
	dbName := ""
	if stmt.Table != nil {
		dbName = stmt.Table.Schema
	}
	db, err := c.resolveDatabase(dbName)
	if err != nil {
		return err
	}
	// EXCHANGE PARTITION naming the table being altered as the table to swap with
	// is 1066, "Not unique table/alias", which MySQL answers before it looks
	// either table up: mysql:8.0.46 answers it for a table that exists and for
	// one that does not.
	if err := alterExchangeSelf(c, db, stmt); err != nil {
		return err
	}

	tableName := stmt.Table.Name
	key := toLower(tableName)
	tbl := db.openTable(tableName)
	if tbl == nil {
		// ANALYZE, CHECK, OPTIMIZE and REPAIR PARTITION do not open the table
		// when it is the statement's only action: mysql:8.0.46 takes each on a
		// table that is not there, naming ALL or a partition alike. A view of
		// the name is taken too: the server answers no SQL error for these four
		// and reports an operation-failed status row instead, so the statement
		// leaves the view as it was.
		if alterIsPartitionMaintenanceOnly(stmt.Commands) {
			return nil
		}
		if db.Views[key] != nil {
			// TRUNCATE PARTITION on a view answers 1505 rather than 1347 on mysql:8.0.46.
			if alterIsTruncatePartitionOnly(stmt.Commands) {
				return errPartitionMgmtOnNonPartitioned()
			}
			return errWrongObject(db.Name, tableName, "BASE TABLE")
		}
		return errNoSuchTable(db.Name, tableName)
	}
	// PERFORMANCE_SCHEMA holds the performance schema's own tables: on a table
	// that exists MySQL answers 1031 for it, after the prepare-time checks and
	// before the commands (mysql:8.0.46).
	if err := validateTableEngineReplaceable(tbl, stmt.Commands); err != nil {
		return err
	}
	// A column the statement adds is not one it can drop, rename or change:
	// MySQL resolves those against the table the statement found, so
	// `ALTER TABLE a ADD COLUMN x INT, DROP COLUMN x` answers 1091 and
	// `ADD COLUMN x INT, CHANGE x y INT` 1054 (mysql:8.0.46). Both answers come
	// before the key checks the commands make.
	if err := validateAlterColumnSources(tbl, stmt.Commands); err != nil {
		return err
	}
	if err := alterCharsetCollationPair(stmt.Commands); err != nil {
		return err
	}
	if err := c.alterChangesEngineUnderForeignKey(tbl, stmt.Commands); err != nil {
		return err
	}
	repartition := alterRepartition(stmt.Commands)
	// redefines is true when the statement also gives the table columns the
	// partitioning may read, which are judged once it has them.
	redefines := slices.ContainsFunc(stmt.Commands, func(cmd *nodes.AlterTableCmd) bool {
		return cmd != nil && (cmd.Type == nodes.ATRenameColumn || len(alterColumnDefs(cmd)) > 0)
	})
	if err := c.validateAlterTablespaceOptions(tbl, stmt.Commands, repartition); err != nil {
		return err
	}

	if repartition != nil {
		// MySQL checks empty RANGE/LIST (1492), subpartition mix (1500), and
		// duplicate partition fields (1652) before checking whether the table
		// participates in foreign keys (1506), and checks 1506 ahead of column
		// existence (1488, 1054) and unique-key coverage (1503) (mysql:8.0.46).
		if err := validatePartitionClausePreFK(repartition); err != nil {
			return err
		}
		if c.tableHasFKAfterAlter(db, tbl, stmt.Commands) {
			return errForeignKeyOnPartitioned()
		}
		// What the clause says about the table's columns is judged here, in the order
		// MySQL judges it (1492, 1500, 1652, 1488, 1054). The unique keys that must
		// cover it are judged after the commands, by validateAlteredUniqueKeys, since
		// they are the keys the statement leaves: a statement that drops one of them
		// leaves a table the clause covers.
		if !redefines {
			if err := validatePartitionClauseShape(tbl, repartition); err != nil {
				return err
			}
		}
		if err := c.validatePartitionTablespaces(tbl.Name, tbl.Temporary, alterTargetEngine(tbl, stmt.Commands), repartition.Partitions); err != nil {
			return err
		}
	}
	if ((tbl.Partitioning != nil && !alterRemovesPartitioning(stmt.Commands)) || repartition != nil) &&
		isInnoDBEngine(alterTargetEngine(tbl, stmt.Commands)) {
		if err := validateInnoDBPartitionedSharedTablespace(alterTargetTablespace(tbl, stmt.Commands)); err != nil {
			return err
		}
	}
	// A ROW_FORMAT FIXED, COMPRESSION, or AUTOEXTEND_SIZE the statement writes is
	// the engine's to take, and InnoDB refuses it — after the statement's other
	// commands, which answer first: `ROW_FORMAT FIXED, ADD KEY(zzz)` is 1072.
	// MySQL leaves the table as it found it, so hold a copy to put back when the
	// option is what the statement fails on.
	origEngine := tbl.Engine
	rowOption := ""
	if c.session.InnoDBStrictMode {
		rowOption = refusedRowOption(tbl, stmt.Commands)
	}
	autoextendBytes, hasAutoextendOpt, autoextendErr := c.resolveAlterAutoextendSize(tbl, stmt.Commands)
	var optionSnapshot Table
	if rowOption != "" || autoextendErr != nil {
		optionSnapshot = cloneTable(tbl)
	}
	afterCommands := func(err error) error {
		if err != nil {
			return err
		}
		if autoextendErr != nil {
			undoAlter(db, key, tbl, optionSnapshot)
			return autoextendErr
		}
		if rowOption != "" {
			undoAlter(db, key, tbl, optionSnapshot)
			return errUnsupportedRowOption(rowOption)
		}
		applyAlteredAutoextendSize(tbl, origEngine, hasAutoextendOpt, autoextendBytes)
		return nil
	}
	// The foreign keys that reference the table follow its new name and the
	// columns the statement renamed, once nothing can undo the statement; a
	// key the statement adds already names the columns as they end.
	origDB, origName := db, tbl.Name
	existing := make(map[*Constraint]bool, len(tbl.Constraints))
	for _, con := range tbl.Constraints {
		existing[con] = true
	}
	retarget := func() {
		if tbl.Temporary {
			return
		}
		if renames := alterColumnRenames(stmt.Commands); len(renames) > 0 || tbl.Database != origDB || tbl.Name != origName {
			c.retargetReferences(tbl, origDB, origName, renames, existing)
		}
	}
	if tbl.Partitioning == nil && repartition == nil {
		if err := afterCommands(c.alterTableCommands(db, tbl, key, stmt)); err != nil {
			return err
		}
		retarget()
		return nil
	}
	// A unique key on a partitioned table must cover the partitioning columns. MySQL
	// checks the table the statement leaves, after every other error (1060, 1061 and
	// 1091 come first in ADD UNIQUE (b), ADD COLUMN a ...), and leaves the table as it
	// was: snapshot it to undo the commands when the check fails.
	primary := effectivePrimaryKey(tbl)
	before := make(map[*Index]bool, len(tbl.Indexes))
	for _, idx := range tbl.Indexes {
		before[idx] = true
	}
	snapshot := cloneTable(tbl)
	if err := afterCommands(c.alterTableCommands(db, tbl, key, stmt)); err != nil {
		return err
	}
	if pi := tbl.Partitioning; pi != nil && pi.followsPrimaryKey && repartition == nil {
		if effectivePrimaryKey(tbl) == nil && effectivePrimaryKey(&snapshot) != nil {
			undoAlter(db, key, tbl, snapshot)
			return errPartitionFieldNotFound()
		}
		pi.Columns = primaryKeyColumns(tbl)
	}
	if repartition != nil && redefines {
		if err := validatePartitionClauseShape(tbl, repartition); err != nil {
			undoAlter(db, key, tbl, snapshot)
			return err
		}
	}
	if err := validateAlteredUniqueKeys(tbl, before, primary, repartition); err != nil {
		undoAlter(db, key, tbl, snapshot)
		return err
	}
	if repartition != nil {
		// The catalog applies the partitioning the statement wrote, as the engine
		// does: MySQL keeps a table partitioned once ALTER TABLE ... PARTITION BY
		// has run, so the table a later statement reads is the partitioned one. true
		// is what an executed CREATE TABLE passes: the clause is authored input, not
		// a snapshot's.
		tbl.Partitioning = buildPartitionInfo(tbl, repartition, true)
	}
	retarget()
	return nil
}

// refusedRowOption names the option the statement writes that the engine it
// leaves does not take: InnoDB answers 1478, "Table storage engine 'InnoDB' does
// not support the create option 'ROW_TYPE'" for ROW_FORMAT FIXED and "... does
// not support the create option 'COMPRESSION'" for a COMPRESSION value it does
// not take (mysql:8.0.46). The engine is the one the statement leaves, so
// `ROW_FORMAT FIXED ENGINE=MyISAM` runs, and a statement writing both is refused
// for COMPRESSION whichever order it writes them in.
func refusedRowOption(tbl *Table, commands []*nodes.AlterTableCmd) string {
	engine, rowFormat, compression := tbl.Engine, "", ""
	for _, cmd := range commands {
		if cmd == nil || cmd.Type != nodes.ATTableOption || cmd.Option == nil {
			continue
		}
		switch {
		case engineOptionName(cmd.Option.Name):
			engine = alterEngineName(tbl, cmd.Option.Value)
		case eqFoldStr(cmd.Option.Name, "ROW_FORMAT"):
			rowFormat = cmd.Option.Value
		case eqFoldStr(cmd.Option.Name, "COMPRESSION"):
			compression = cmd.Option.Value
		}
	}
	if !engineRefusesRowOptions(engine) {
		return ""
	}
	if compression != "" && !innodbCompressionValue(compression) {
		return "COMPRESSION"
	}
	if strings.EqualFold(strings.TrimSpace(rowFormat), "FIXED") {
		return "ROW_TYPE"
	}
	return ""
}

// innodbCompressionValue reports whether a COMPRESSION value is one InnoDB
// takes. It takes ZLIB, LZ4 and NONE in any case, which are page compression and
// its off switch, and the empty string, which is the option written with no
// value; `COMPRESSION='y'`, `='n'` and `='s'` are all 1478 (mysql:8.0.46).
func innodbCompressionValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "zlib", "lz4", "none":
		return true
	}
	return false
}

// engineRefusesRowOptions reports whether the engine refuses the two options
// above. Only InnoDB does on mysql:8.0.46: MyISAM, MEMORY, CSV, ARCHIVE and
// MRG_MyISAM take both, and a table that names no engine is InnoDB's. An engine
// the pin was not asked about is left alone rather than refused unmeasured.
func engineRefusesRowOptions(engine string) bool {
	return engine == "" || strings.EqualFold(engine, "InnoDB")
}

// errUnsupportedRowOption is the 1478 an engine that does not take a row option
// answers with; option is the word MySQL names, ROW_TYPE or COMPRESSION.
func errUnsupportedRowOption(option string) error {
	return &Error{Code: 1478, SQLState: "HY000",
		Message: fmt.Sprintf("Table storage engine 'InnoDB' does not support the create option '%s'", option)}
}

func alterTargetEngine(tbl *Table, commands []*nodes.AlterTableCmd) string {
	engine := tbl.Engine
	for _, cmd := range commands {
		if cmd != nil && cmd.Type == nodes.ATTableOption && cmd.Option != nil && engineOptionName(cmd.Option.Name) {
			engine = alterEngineName(tbl, cmd.Option.Value)
		}
	}
	return engine
}

// alterEngineName is the engine ALTER TABLE ... ENGINE leaves the table in: the
// table's own for a name MySQL substitutes (see engineSubstituted).
func alterEngineName(tbl *Table, name string) string {
	if engineSubstituted(name) {
		return tbl.Engine
	}
	return storedEngineName(name)
}

func alterTargetTablespace(tbl *Table, commands []*nodes.AlterTableCmd) string {
	ts := tbl.Tablespace
	for _, cmd := range commands {
		if cmd != nil && cmd.Type == nodes.ATTableOption && cmd.Option != nil && strings.EqualFold(cmd.Option.Name, "tablespace") {
			ts = cmd.Option.Value
		}
	}
	return ts
}

func alterRemovesPartitioning(commands []*nodes.AlterTableCmd) bool {
	for _, cmd := range commands {
		if cmd != nil && cmd.Type == nodes.ATRemovePartitioning {
			return true
		}
	}
	return false
}

func (c *Catalog) validateAlterTablespaceOptions(tbl *Table, commands []*nodes.AlterTableCmd, repartition *nodes.PartitionClause) error {
	engine := alterTargetEngine(tbl, commands)
	if !isInnoDBEngine(engine) {
		return nil
	}
	sawExplicit := false
	effTS := tbl.Tablespace
	effEncryption := tbl.Encryption
	effRowFormat := tbl.RowFormat
	effKeyBlockSize := tbl.KeyBlockSize
	droppedParts := make(map[string]bool)
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		if cmd.Type == nodes.ATTableOption && cmd.Option != nil {
			switch toLower(cmd.Option.Name) {
			case "tablespace":
				sawExplicit = true
				effTS = cmd.Option.Value
				if err := c.validateInnoDBTablespace(tbl.Name, tbl.Temporary, cmd.Option.Value); err != nil {
					return err
				}
			case "encryption":
				effEncryption = cmd.Option.Value
			case "row_format":
				effRowFormat = cmd.Option.Value
			case "key_block_size":
				if n, err := strconv.Atoi(strings.TrimSpace(cmd.Option.Value)); err == nil {
					effKeyBlockSize = n
				}
			}
		}
		if cmd.Type == nodes.ATDropPartition || cmd.Type == nodes.ATReorganizePartition {
			for _, name := range cmd.PartitionNames {
				droppedParts[toLower(name)] = true
			}
		}
	}
	// If a non-InnoDB table (which retained syntactic TABLESPACE clauses on the
	// table, partitions, or subpartitions) is converted to InnoDB without
	// overriding them, InnoDB validates every surviving tablespace on rebuild.
	if !isInnoDBEngine(tbl.Engine) {
		if !sawExplicit && tbl.Tablespace != "" {
			if err := c.validateInnoDBTablespace(tbl.Name, tbl.Temporary, tbl.Tablespace); err != nil {
				return err
			}
		}
		if tbl.Partitioning != nil && repartition == nil && !alterRemovesPartitioning(commands) {
			for _, pd := range tbl.Partitioning.Partitions {
				if pd == nil || droppedParts[toLower(pd.Name)] {
					continue
				}
				// A whole-table ENGINE conversion rebuilds every partition in
				// the target engine, whatever engine a loaded partition records.
				if pd.Tablespace != "" {
					if err := c.validateInnoDBTablespace(tbl.Name, tbl.Temporary, pd.Tablespace); err != nil {
						return err
					}
					if err := validateInnoDBPartitionedSharedTablespace(pd.Tablespace); err != nil {
						return err
					}
				}
				for _, spd := range pd.SubPartitions {
					if spd == nil {
						continue
					}
					if spd.Tablespace != "" {
						if err := c.validateInnoDBTablespace(tbl.Name, tbl.Temporary, spd.Tablespace); err != nil {
							return err
						}
						if err := validateInnoDBPartitionedSharedTablespace(spd.Tablespace); err != nil {
							return err
						}
					}
				}
			}
		}
	}
	if err := c.validateInnoDBCompressedTableOption(tbl.Name, effTS, effRowFormat, effKeyBlockSize, true); err != nil {
		return err
	}
	if effTS != "" {
		if err := c.validateInnoDBTableBlockSize(effTS, effRowFormat, effKeyBlockSize); err != nil {
			return err
		}
		if err := c.validateInnoDBTablespaceEncryption(effTS, effEncryption); err != nil {
			return err
		}
	}
	return nil
}

func (c *Catalog) resolveAlterAutoextendSize(tbl *Table, commands []*nodes.AlterTableCmd) (uint64, bool, error) {
	hasOpt := false
	rawVal := ""
	for _, cmd := range commands {
		if cmd == nil || cmd.Type != nodes.ATTableOption || cmd.Option == nil {
			continue
		}
		if strings.EqualFold(cmd.Option.Name, "autoextend_size") {
			hasOpt = true
			rawVal = cmd.Option.Value
		}
	}
	engine := alterTargetEngine(tbl, commands)
	if !isInnoDBEngine(engine) || !hasOpt {
		return 0, hasOpt, nil
	}
	targetTS := alterTargetTablespace(tbl, commands)
	bytes, err := c.parseTableAutoextendSize(rawVal, tbl.Temporary, targetTS)
	return bytes, true, err
}

func applyAlteredAutoextendSize(tbl *Table, origEngine string, hasOpt bool, optBytes uint64) {
	if !isInnoDBEngine(tbl.Engine) {
		tbl.AutoExtendSize = 0
		return
	}
	if hasOpt {
		tbl.AutoExtendSize = optBytes
		return
	}
	if !isInnoDBEngine(origEngine) {
		tbl.AutoExtendSize = 0
		return
	}
	ts := strings.TrimSpace(tbl.Tablespace)
	if ts != "" && ts != "innodb_file_per_table" {
		tbl.AutoExtendSize = 0
	}
}

// validateTableEngineReplaceable refuses an ENGINE the table cannot take:
// PERFORMANCE_SCHEMA, which holds the performance schema's own tables (1031).
func validateTableEngineReplaceable(tbl *Table, commands []*nodes.AlterTableCmd) error {
	for _, cmd := range commands {
		if cmd == nil || cmd.Type != nodes.ATTableOption || cmd.Option == nil || !engineOptionName(cmd.Option.Name) {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(cmd.Option.Value), performanceSchemaEngine) {
			return errTableStorageEngineOption(tbl.Name)
		}
	}
	return nil
}

// validateAlterColumnSources refuses a command naming a column the table the
// statement found does not hold, in the statement's order: a DROP COLUMN is
// 1091 "Can't DROP 'x'"; the column a MODIFY, CHANGE or RENAME starts from is
// 1054 "Unknown column 'x' in 'tbl'". A column an earlier command of the same
// statement adds is not one of them: MySQL resolves these against the table the
// statement found.
func validateAlterColumnSources(tbl *Table, commands []*nodes.AlterTableCmd) error {
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATDropColumn:
			if cmd.IfExists {
				continue
			}
			if tbl.GetColumn(cmd.Name) == nil {
				return errCantDropKey(cmd.Name)
			}
		case nodes.ATModifyColumn, nodes.ATRenameColumn, nodes.ATChangeColumn:
			if cmd.Name != "" && tbl.GetColumn(cmd.Name) == nil {
				return errNoSuchColumn(cmd.Name, tbl.Name)
			}
		}
	}
	return nil
}

// alterFinalColumns is the set of columns the statement leaves, which MySQL
// judges the keys it adds against: `ALTER TABLE a ADD KEY(c2), ADD c2 INT` is
// taken, and a key on a column the statement drops answers 1072
// (mysql:8.0.46).
func alterFinalColumns(tbl *Table, commands []*nodes.AlterTableCmd) map[string]bool {
	cols := make(map[string]bool, len(tbl.Columns))
	for _, col := range tbl.Columns {
		cols[toLower(col.Name)] = true
	}
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATDropColumn, nodes.ATRenameColumn, nodes.ATChangeColumn:
			delete(cols, toLower(cmd.Name))
		}
	}
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		if cmd.Type == nodes.ATRenameColumn {
			cols[toLower(cmd.NewName)] = true
		}
		for _, colDef := range alterColumnDefs(cmd) {
			if colDef != nil {
				cols[toLower(colDef.Name)] = true
			}
		}
	}
	return cols
}

// alterTableCommands runs the commands of an ALTER TABLE on tbl, found under key in db.
func (c *Catalog) alterTableCommands(db *Database, tbl *Table, key string, stmt *nodes.AlterTableStmt) error {
	if len(stmt.Commands) == 0 {
		return nil
	}
	leaves := alterFinalColumns(tbl, stmt.Commands)
	// MySQL treats ALTER TABLE as atomic. Snapshot the table so any command or
	// final-table invariant failure rolls back all mutations cleanly.
	snapshot := cloneTable(tbl)
	origKey := key
	origTableName := tbl.Name
	preExprs := make(map[nodes.ExprNode]bool)
	for _, col := range tbl.Columns {
		if col != nil && col.DefaultIsExpr && col.DefaultExprNode != nil {
			preExprs[col.DefaultExprNode] = true
		}
	}
	droppedOrRenamed := collectDroppedOrRenamedColumns(tbl, stmt.Commands)
	beforeConstraints := make(map[*Constraint]bool, len(tbl.Constraints))
	for _, con := range tbl.Constraints {
		beforeConstraints[con] = true
	}
	beforeIndexes := make(map[*Index]bool, len(tbl.Indexes))
	for _, idx := range tbl.Indexes {
		beforeIndexes[idx] = true
	}

	if tableHasDiscardedTablespace(tbl) && alterUsesAlgorithmCopy(stmt.Commands) {
		undoAlter(db, origKey, tbl, snapshot)
		return errTablespaceDiscarded(db.Name, tbl.Name)
	}
	// When ALTER TABLE adds an index, MySQL allows the new index to reuse the
	// name of an implicitly generated FK backing index (HA_GENERATED_KEY), then
	// drops any generated index covered by another index at the end of the
	// ALTER. Keeping preGen indexes in tbl.Indexes while marking them ignored
	// for name collision checks lets column drops/renames and self-referencing
	// FK validation see them normally during command execution.
	var preGen map[*Index]bool
	if alterAddsIndex(stmt.Commands) {
		preGen = collectGeneratedFKIndexes(tbl, alterExplicitIndexTargets(stmt.Commands))
		tbl.ignoredGeneratedIndexes = preGen
		defer func() { tbl.ignoredGeneratedIndexes = nil }()
	}
	removesPartitioning := alterRemovesPartitioning(stmt.Commands)
	hasRepartition := alterRepartition(stmt.Commands) != nil
	keepsOldPartitioning := tbl.Partitioning != nil && !removesPartitioning && !hasRepartition
	willBePartitioned := (tbl.Partitioning != nil && !removesPartitioning) || hasRepartition
	deferKeyWidths := alterChangesIndexCapacity(stmt.Commands)
	targetEngine := alterTargetEngine(tbl, stmt.Commands)
	if err := checkConstraintColumnDeps(tbl, stmt.Commands); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	tbl.foreignKeysBefore = foreignKeyNames(tbl)
	defer func() { tbl.foreignKeysBefore = nil }()
	var droppedIndexes []*Index
	beforeColumns := make(map[*Column]bool, len(tbl.Columns))
	for _, col := range tbl.Columns {
		beforeColumns[col] = true
	}
	commands, err := alterOrder(tbl, stmt.Commands, keepsOldPartitioning)
	if err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	for _, cmd := range commands {
		if err := c.execAlterCmd(db, tbl, cmd, leaves, targetEngine, !deferKeyWidths, keepsOldPartitioning, willBePartitioned, preExprs, &droppedIndexes); err != nil {
			undoAlter(db, origKey, tbl, snapshot)
			return err
		}
	}
	for _, idx := range tbl.Indexes {
		for _, part := range idx.Columns {
			if col := tbl.GetColumn(part.Name); idx.Primary && tbl.replacedColumns[toLower(part.Name)] && col != nil {
				col.Nullable = false
			}
		}
	}
	dropChecksOfDroppedColumns(tbl, stmt.Commands, beforeConstraints)
	if err := c.checkRedefinedForeignKeyColumns(tbl, db, origTableName, beforeColumns, alterColumnRenames(stmt.Commands), beforeConstraints); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	if err := checkExprReferences(tbl, alterExprRefs(tbl, stmt.Commands, beforeConstraints)); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	var defs []*nodes.ColumnDef
	for _, cmd := range stmt.Commands {
		defs = append(defs, alterColumnDefs(cmd)...)
	}
	if err := c.checkColumnSRIDs(defs); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	if err := c.checkOversizeVarchars(defs, tbl.Charset); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	if err := c.checkKeysOverRedefinedColumns(tbl, beforeColumns); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	spatialKeysForGeometry(tbl)
	tbl.ignoredGeneratedIndexes = nil
	droppedIndexes = append(droppedIndexes, reconcileGeneratedFKIndexes(tbl, preGen)...)
	if err := c.validateDroppedIndexesForFK(tbl, &snapshot, droppedIndexes); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	for _, name := range droppedOrRenamed {
		for _, col := range tbl.Columns {
			if beforeColumns[col] && col.Hidden != ColumnHiddenSystem && col.Generated != nil && generatedExprReferencesColumn(col.Generated.Expr, name) {
				undoAlter(db, origKey, tbl, snapshot)
				return errDependentByGeneratedColumn(name)
			}
		}
	}
	if err := validateDroppedOrRenamedDefaultExprDeps(tbl, origTableName, droppedOrRenamed, preExprs); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	if err := validateDroppedOrRenamedFunctionalIndexDeps(tbl, origTableName, droppedOrRenamed, beforeIndexes); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	// A table must keep a visible column, judged over the table the statement
	// leaves (mysql:8.0.46).
	if !tableHasVisibleColumn(tbl) {
		undoAlter(db, origKey, tbl, snapshot)
		return errTableMustHaveColumns()
	}
	if err := c.checkKeysOnFinalTable(tbl, stmt.Commands, beforeIndexes, beforeConstraints); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	if err := c.checkRowLengths(tbl); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	if err := validateAutoIncrementTypes(tbl, c.session.Version); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	if err := validateAutoIncrementKeyed(tbl); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	if err := c.validateTableDefaultExpressions(tbl); err != nil {
		undoAlter(db, origKey, tbl, snapshot)
		return err
	}
	// The ALGORITHM and LOCK the statement asks for are judged last, over
	// what its operations did to the table.
	if isInnoDBEngine(snapshot.Engine) && isInnoDBEngine(tbl.Engine) {
		algorithm, lock := alterClauses(stmt.Commands)
		if algorithm != "" || lock != "" {
			limits, serverCopy := alterDDLLimits(&snapshot, tbl, stmt.Commands)
			if err := checkDDLClauses(algorithm, lock, limits, serverCopy); err != nil {
				undoAlter(db, origKey, tbl, snapshot)
				return err
			}
		}
	}
	// Clear transient cleanup tracking after successful ALTER.
	tbl.droppedByCleanup, tbl.replacedColumns = nil, nil
	return nil
}

func alterChangesRowFormatOrEngine(commands []*nodes.AlterTableCmd) bool {
	for _, cmd := range commands {
		if cmd == nil || cmd.Type != nodes.ATTableOption || cmd.Option == nil {
			continue
		}
		if eqFoldStr(cmd.Option.Name, "ROW_FORMAT") || engineOptionName(cmd.Option.Name) {
			return true
		}
	}
	return false
}

func alterChangesIndexCapacity(commands []*nodes.AlterTableCmd) bool {
	if alterChangesRowFormatOrEngine(commands) {
		return true
	}
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATModifyColumn, nodes.ATChangeColumn, nodes.ATConvertCharset:
			return true
		}
	}
	return false
}

func collectDroppedOrRenamedColumns(tbl *Table, commands []*nodes.AlterTableCmd) []string {
	var out []string
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATDropColumn:
			if tbl.GetColumn(cmd.Name) != nil {
				out = append(out, cmd.Name)
			}
		case nodes.ATRenameColumn:
			if tbl.GetColumn(cmd.Name) != nil && !strings.EqualFold(cmd.Name, cmd.NewName) {
				out = append(out, cmd.Name)
			}
		case nodes.ATChangeColumn:
			if cmd.Column != nil && tbl.GetColumn(cmd.Name) != nil && !strings.EqualFold(cmd.Name, cmd.Column.Name) {
				out = append(out, cmd.Name)
			}
		}
	}
	return out
}

// checkKeysOnFinalTable re-checks the keys a statement added once every command
// has run. MySQL judges a key against the table the statement leaves, where a
// column a later command adds carries the definition the check needs: a TEXT
// part without a length is 1170, a prefix longer than the column 1089, and a
// SPATIAL key's part must be NOT NULL (1252). A primary key also makes the
// columns it names NOT NULL, which its own command could not do while a later
// column was still missing (measured on mysql:8.0.46).
func (c *Catalog) checkKeysOnFinalTable(tbl *Table, commands []*nodes.AlterTableCmd, beforeIndexes map[*Index]bool, before map[*Constraint]bool) error {
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		for _, con := range alterConstraints(cmd) {
			if con == nil {
				continue
			}
			switch con.Type {
			case nodes.ConstrPrimaryKey:
				cols := extractColumnNames(con)
				if err := validatePrimaryKeyColumns(tbl, cols); err != nil {
					return err
				}
				pkCols := buildIndexColumns(con)
				if err := validateUniqueOrPrimaryNotSpatial(tbl, pkCols, resolveConstraintIndexType(con)); err != nil {
					return err
				}
				if err := c.validateIndexColumns(tbl, pkCols, false, false, true); err != nil {
					return err
				}
				if name := duplicateKeyColumnName(con); name != "" {
					return errDupColumn(name)
				}
				for _, name := range cols {
					if col := tbl.GetColumn(name); col != nil {
						col.Nullable = false
					}
				}
			case nodes.ConstrUnique:
				uqCols := buildIndexColumns(con)
				if err := validateUniqueOrPrimaryNotSpatial(tbl, uqCols, resolveConstraintIndexType(con)); err != nil {
					return err
				}
				if err := c.validateIndexColumns(tbl, uqCols, false, false, true); err != nil {
					return err
				}
			case nodes.ConstrIndex:
				if err := c.validateIndexColumns(tbl, buildIndexColumns(con), false, isSpatialIndexType(resolveConstraintIndexType(con)), false); err != nil {
					return err
				}
			case nodes.ConstrFulltextIndex:
				if err := c.validateIndexColumns(tbl, buildIndexColumns(con), true, false, false); err != nil {
					return err
				}
			case nodes.ConstrSpatialIndex:
				if err := c.validateIndexColumns(tbl, buildIndexColumns(con), false, true, false); err != nil {
					return err
				}
			case nodes.ConstrForeignKey:
				if err := c.validateIndexColumns(tbl, buildIndexColumns(con), false, false, false); err != nil {
					return err
				}
			}
		}
	}
	var addedIndexes []*Index
	for _, idx := range tbl.Indexes {
		if !beforeIndexes[idx] {
			addedIndexes = append(addedIndexes, idx)
		}
	}
	recheckTargets := addedIndexes
	if alterChangesIndexCapacity(commands) {
		recheckTargets = tbl.Indexes
	}
	if err := recheckFunctionalIndexesOnFinalTable(tbl, recheckTargets, c.isIgnoreSpaceSQLMode()); err != nil {
		return err
	}
	checkAllIndexes := alterChangesIndexCapacity(commands)
	for _, idx := range tbl.Indexes {
		if idx == nil || idx.Fulltext || isSpatialIndexType(idx.IndexType) {
			continue
		}
		if !checkAllIndexes && beforeIndexes[idx] {
			continue
		}
		if err := c.validateIndexColumns(tbl, idx.Columns, false, false, idx.Unique); err != nil {
			return err
		}
	}
	// A foreign key is judged on the table the statement leaves too: a local
	// column a later command adds is what 3780 compares, and 1830 needs the
	// NOT NULL that command writes (measured on mysql:8.0.46).
	if c.foreignKeyChecks {
		for _, con := range tbl.Constraints {
			if before[con] || con.Type != ConForeignKey {
				continue
			}
			if err := c.validateSingleFK(tbl.Database, tbl, con); err != nil {
				return err
			}
		}
	}
	return nil
}

// alterIsPartitionMaintenanceOnly reports whether every command is one of the
// partition-maintenance actions MySQL runs without opening the table.
func alterIsPartitionMaintenanceOnly(commands []*nodes.AlterTableCmd) bool {
	if len(commands) == 0 {
		return false
	}
	for _, cmd := range commands {
		if cmd == nil {
			return false
		}
		switch cmd.Type {
		case nodes.ATAnalyzePartition, nodes.ATCheckPartition, nodes.ATOptimizePartition, nodes.ATRepairPartition:
		default:
			return false
		}
	}
	return true
}

// alterIsTruncatePartitionOnly reports whether every command is TRUNCATE PARTITION.
func alterIsTruncatePartitionOnly(commands []*nodes.AlterTableCmd) bool {
	if len(commands) == 0 {
		return false
	}
	for _, cmd := range commands {
		if cmd == nil || cmd.Type != nodes.ATTruncatePartition {
			return false
		}
	}
	return true
}

// alterAddsIndex reports whether commands add any index or unique/primary key.
func alterAddsIndex(commands []*nodes.AlterTableCmd) bool {
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		for _, con := range alterConstraints(cmd) {
			if con == nil {
				continue
			}
			switch con.Type {
			case nodes.ConstrPrimaryKey, nodes.ConstrUnique, nodes.ConstrIndex,
				nodes.ConstrFulltextIndex, nodes.ConstrSpatialIndex:
				return true
			}
		}
		for _, colDef := range alterColumnDefs(cmd) {
			if colDef == nil {
				continue
			}
			if colDef.TypeName != nil && strings.EqualFold(colDef.TypeName.Name, "serial") {
				return true
			}
			for _, cc := range colDef.Constraints {
				if cc.Type == nodes.ColConstrPrimaryKey || cc.Type == nodes.ColConstrUnique {
					return true
				}
			}
		}
	}
	return false
}

// alterExplicitIndexTargets returns lower-cased index names explicitly targeted
// by DROP/RENAME/ALTER visibility commands in the same ALTER TABLE.
func alterExplicitIndexTargets(commands []*nodes.AlterTableCmd) map[string]bool {
	targets := make(map[string]bool)
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATDropIndex, nodes.ATAlterIndexVisible, nodes.ATAlterIndexInvisible:
			if cmd.Name != "" {
				targets[toLower(cmd.Name)] = true
			}
		case nodes.ATRenameIndex:
			if cmd.Name != "" {
				targets[toLower(cmd.Name)] = true
			}
			if cmd.NewName != "" {
				targets[toLower(cmd.NewName)] = true
			}
		}
	}
	return targets
}

// tableHasFKAfterAlter reports whether tbl participates in any foreign key
// (either as a child table whose FK is not dropped by commands, or as a parent
// table referenced by another table's FK).
func (c *Catalog) tableHasFKAfterAlter(db *Database, tbl *Table, commands []*nodes.AlterTableCmd) bool {
	droppedFKs := make(map[string]bool)
	for _, cmd := range commands {
		if cmd == nil || cmd.Type != nodes.ATDropConstraint {
			continue
		}
		if cmd.ConstraintKeyword == nodes.ConstraintKeywordForeignKey || cmd.ConstraintKeyword == nodes.ConstraintKeywordConstraint {
			droppedFKs[toLower(cmd.Name)] = true
		}
	}
	for _, con := range tbl.Constraints {
		if con != nil && con.Type == ConForeignKey && !droppedFKs[toLower(con.Name)] {
			return true
		}
	}
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		for _, con := range alterConstraints(cmd) {
			if con != nil && con.Type == nodes.ConstrForeignKey {
				return true
			}
		}
	}
	if tbl.Temporary {
		return false
	}
	_, _, referenced := c.findReferencingFK(db.Name, tbl.Name)
	return referenced
}

func isRangeOrListPartitioning(pi *PartitionInfo) bool {
	if pi == nil {
		return false
	}
	switch pi.Type {
	case "RANGE", "RANGE COLUMNS", "LIST", "LIST COLUMNS":
		return true
	}
	return false
}

func isHashOrKeyPartitioning(pi *PartitionInfo) bool {
	if pi == nil {
		return false
	}
	return pi.Type == "HASH" || pi.Type == "KEY"
}

func partitionUsesColumn(tbl *Table, colName string) bool {
	pi := tbl.Partitioning
	return pi != nil && containsFold(pi.keyColumns, colName)
}

// alterExchangeSelf refuses an EXCHANGE PARTITION that names the table being
// altered as the table to swap with: 1066 "Not unique table/alias", answered
// before either table is looked up (measured on mysql:8.0.46). A name in another
// database is a different table, and that database is looked up with the table.
func alterExchangeSelf(c *Catalog, db *Database, stmt *nodes.AlterTableStmt) error {
	if stmt.Table == nil {
		return nil
	}
	for _, cmd := range stmt.Commands {
		if cmd == nil || cmd.Type != nodes.ATExchangePartition || cmd.ExchangeTable == nil {
			continue
		}
		exchDB := db
		if cmd.ExchangeTable.Schema != "" {
			exchDB = c.GetDatabase(cmd.ExchangeTable.Schema)
			if exchDB == nil {
				continue
			}
		}
		if exchDB == db && strings.EqualFold(cmd.ExchangeTable.Name, stmt.Table.Name) {
			return errNonUniqueTable(cmd.ExchangeTable.Name)
		}
	}
	return nil
}

// alterDefinitions runs the checks MySQL makes before it opens the table an
// ALTER TABLE names, so each answers ahead of 1146: a FULLTEXT key's parser
// (1128), which its parser looks up, then, in the statement's order, a column's
// display width (1439) and an ENGINE the server does not ship (1286). Measured
// on mysql:8.0.46: `ALTER TABLE a ADD e INT(256), ENGINE = nosuch` answers 1439
// where `ALTER TABLE a ENGINE = nosuch, ADD e INT(256)` answers 1286.
func (c *Catalog) alterDefinitions(commands []*nodes.AlterTableCmd) error {
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		for _, con := range alterConstraints(cmd) {
			if err := validateFulltextParser(con); err != nil {
				return err
			}
		}
	}
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		for _, colDef := range alterColumnDefs(cmd) {
			if err := validateColumnDisplayWidth(colDef); err != nil {
				return err
			}
			// A SRID clause belongs to a geometry column, and MySQL judges it
			// while preparing the statement: `ALTER TABLE missing ADD a INT
			// SRID 1` is 1221, not 1146, and a duplicate column follows it.
			if colDef.TypeName != nil && colDef.TypeName.HasSRID && !isGeometryColumnType(colDef.TypeName.Name) {
				return errIncorrectSRIDUsage()
			}
			// A bare NOW()-family DEFAULT the column's type cannot hold is
			// 1067 here, with the other prepare-time answers.
			if err := validateBareNowDefault(colDef); err != nil {
				return err
			}
			if err := validateColumnOnUpdate(colDef); err != nil {
				return err
			}
		}
		// START TRANSACTION is not an ALTER TABLE option the server takes; it
		// answers 3979 while preparing the statement, before the table lookup.
		if cmd.Type == nodes.ATTableOption && cmd.Option != nil && strings.EqualFold(cmd.Option.Name, "START TRANSACTION") {
			return errStartTransactionInAlter()
		}
		// WITH VALIDATION and WITHOUT VALIDATION belong to EXCHANGE PARTITION.
		// A bare one is 1221 while the statement is prepared, before the table
		// it names is looked up: `ALTER TABLE missing WITH VALIDATION` is 1221.
		if cmd.Type == nodes.ATWithValidation || cmd.Type == nodes.ATWithoutValidation {
			return errIncorrectValidationUsage()
		}
		if cmd.Type == nodes.ATTableOption && cmd.Option != nil && engineOptionName(cmd.Option.Name) {
			if err := validateStorageEngine(cmd.Option.Value, c.noEngineSubstitution()); err != nil {
				return err
			}
		}
		// A partition definition's own errors answer ahead of the table it would
		// be added to, as ADD's do: `ALTER TABLE missing ADD PARTITION (PARTITION
		// p0 VALUES LESS THAN (b))` is 1054, not 1146 (mysql:8.0.46).
		if cmd.Type == nodes.ATAddPartition || cmd.Type == nodes.ATReorganizePartition {
			if err := validatePartitionDefinitions(cmd.PartitionDefs, c.noEngineSubstitution()); err != nil {
				return err
			}
		}
		// A RANGE or LIST PARTITION BY that defines no partition answers 1492 the
		// same way: `ALTER TABLE missing PARTITION BY RANGE(b)` is 1492, not 1146,
		// while the forms that read a column answer 1146 first (mysql:8.0.46).
		if cmd.Type == nodes.ATPartitionBy && cmd.PartitionBy != nil {
			pc := cmd.PartitionBy
			if (pc.Type == nodes.PartitionRange || pc.Type == nodes.PartitionList) && len(pc.Partitions) == 0 {
				return errPartitionsMustBeDefined(pc.Type == nodes.PartitionList)
			}
		}
	}
	return nil
}

// validatePartitionDefinitions runs the checks MySQL makes on an ADD PARTITION's
// definitions before it judges the table they are added to: a name its bound
// reads as a column (1054), then an engine it does not ship (1286). Measured on
// mysql:8.0.46, both answer ahead of 1505.
func validatePartitionDefinitions(defs []*nodes.PartitionDef, refuseUnknownEngine bool) error {
	for _, pd := range defs {
		if pd == nil {
			continue
		}
		if name, ok := partitionBoundColumn(pd.Values); ok {
			return errNoSuchColumn(name, "partition function")
		}
		if err := validatePartitionEngines(pd.Options, pd.SubPartitions, refuseUnknownEngine); err != nil {
			return err
		}
	}
	return nil
}

// validatePartitionEngines refuses an ENGINE a partition or subpartition names
// and the server does not ship: 1286. Every one of them carries an engine, so a
// valid parent engine does not stop its subpartitions from being judged.
func validatePartitionEngines(opts []*nodes.TableOption, subs []*nodes.SubPartitionDef, refuseUnknownEngine bool) error {
	for _, opt := range opts {
		if opt == nil || !engineOptionName(opt.Name) {
			continue
		}
		if err := validateStorageEngine(opt.Value, refuseUnknownEngine); err != nil {
			return err
		}
	}
	for _, sub := range subs {
		if sub == nil {
			continue
		}
		if err := validatePartitionEngines(sub.Options, nil, refuseUnknownEngine); err != nil {
			return err
		}
	}
	return nil
}

// alterColumnDefs returns the column definitions a command carries.
func alterColumnDefs(cmd *nodes.AlterTableCmd) []*nodes.ColumnDef {
	switch cmd.Type {
	case nodes.ATAddColumn:
		defs := make([]*nodes.ColumnDef, 0, len(cmd.Columns)+1)
		if cmd.Column != nil {
			defs = append(defs, cmd.Column)
		}
		return append(defs, cmd.Columns...)
	case nodes.ATModifyColumn, nodes.ATChangeColumn:
		if cmd.Column != nil {
			return []*nodes.ColumnDef{cmd.Column}
		}
	}
	return nil
}

// alterConstraints returns the constraints a command carries, from ADD
// CONSTRAINT and from the table element list `ADD (col, CONSTRAINT, ...)`.
func alterConstraints(cmd *nodes.AlterTableCmd) []*nodes.Constraint {
	cons := make([]*nodes.Constraint, 0, len(cmd.Constraints)+1)
	if cmd.Constraint != nil {
		cons = append(cons, cmd.Constraint)
	}
	return append(cons, cmd.Constraints...)
}

// undoAlter puts tbl back as snapshot holds it, under key in db. A RENAME TO earlier
// in the statement may have moved the table to another database, under another name,
// so its entry there goes first.
func undoAlter(db *Database, key string, tbl *Table, snapshot Table) {
	if cur := tbl.Database; cur != nil && cur.tables(tbl.Temporary)[toLower(tbl.Name)] == tbl {
		delete(cur.tables(tbl.Temporary), toLower(tbl.Name))
	}
	*tbl = snapshot
	db.tables(tbl.Temporary)[key] = tbl
}

func (c *Catalog) execAlterCmd(db *Database, tbl *Table, cmd *nodes.AlterTableCmd, leaves map[string]bool, targetEngine string, checkIndexWidths, keepsOldPartitioning, willBePartitioned bool, preExprs map[nodes.ExprNode]bool, droppedIndexes *[]*Index) error {
	if tableHasDiscardedTablespace(tbl) && alterCmdRequiresTablespace(cmd) &&
		!(cmd.Type == nodes.ATDropPartition && tbl.Partitioning != nil && !tbl.TablespaceDiscarded) {
		return errTablespaceDiscarded(db.Name, tbl.Name)
	}
	switch cmd.Type {
	case nodes.ATAddColumn:
		return c.alterAddColumn(tbl, cmd, leaves, willBePartitioned)
	case nodes.ATDropColumn:
		return c.alterDropColumn(tbl, cmd, keepsOldPartitioning)
	case nodes.ATModifyColumn:
		return c.alterModifyColumn(tbl, cmd, keepsOldPartitioning)
	case nodes.ATChangeColumn:
		return c.alterChangeColumn(tbl, cmd, keepsOldPartitioning)
	case nodes.ATAddIndex, nodes.ATAddConstraint:
		return c.alterAddConstraint(tbl, cmd, leaves, checkIndexWidths, willBePartitioned)
	case nodes.ATDropIndex:
		return c.alterDropIndex(tbl, cmd, droppedIndexes)
	case nodes.ATDropConstraint:
		return c.alterDropConstraint(tbl, cmd, droppedIndexes)
	case nodes.ATRenameColumn:
		return c.alterRenameColumn(tbl, cmd, keepsOldPartitioning)
	case nodes.ATRenameIndex:
		return c.alterRenameIndex(tbl, cmd)
	case nodes.ATRenameTable:
		return c.alterRenameTable(db, tbl, cmd, preExprs)
	case nodes.ATTableOption:
		return c.alterTableOption(tbl, cmd)
	case nodes.ATAlterColumnDefault:
		return c.alterColumnDefault(tbl, cmd)
	case nodes.ATAlterColumnVisible:
		return c.alterColumnVisibility(tbl, cmd, false)
	case nodes.ATAlterColumnInvisible:
		return c.alterColumnVisibility(tbl, cmd, true)
	case nodes.ATAlterIndexVisible:
		return c.alterIndexVisibility(tbl, cmd, true)
	case nodes.ATAlterIndexInvisible:
		return c.alterIndexVisibility(tbl, cmd, false)
	case nodes.ATAlterCheckEnforced:
		return c.alterCheckEnforced(tbl, cmd)
	case nodes.ATConvertCharset:
		return c.alterConvertCharset(tbl, cmd)
	case nodes.ATAddPartition:
		return c.alterAddPartition(tbl, cmd, targetEngine)
	case nodes.ATDropPartition:
		return c.alterDropPartition(tbl, cmd)
	case nodes.ATTruncatePartition:
		return c.alterTruncatePartition(tbl, cmd)
	case nodes.ATCoalescePartition:
		return c.alterCoalescePartition(tbl, cmd)
	case nodes.ATReorganizePartition:
		return c.alterReorganizePartition(tbl, cmd, targetEngine)
	case nodes.ATExchangePartition:
		return c.alterExchangePartition(db, tbl, cmd)
	case nodes.ATRemovePartitioning:
		if tbl.Partitioning == nil {
			return errPartitionMgmtOnNonPartitioned()
		}
		tbl.Partitioning = nil
		return nil
	case nodes.ATRebuildPartition:
		if tbl.Partitioning == nil {
			return errPartitionMgmtOnNonPartitioned()
		}
		if cmd.AllPartitions || len(cmd.PartitionNames) == 1 && strings.EqualFold(cmd.PartitionNames[0], "ALL") {
			return nil
		}
		return checkPartitionNamesKnown(tbl.Partitioning, cmd.PartitionNames, "REBUILD")
	case nodes.ATDiscardPartitionTablespace:
		if tbl.Partitioning == nil {
			return errPartitionMgmtOnNonPartitioned()
		}
		return c.alterDiscardImportTablespace(tbl, cmd.PartitionNames, false)
	case nodes.ATImportPartitionTablespace:
		if tbl.Partitioning == nil {
			return errPartitionMgmtOnNonPartitioned()
		}
		return c.alterDiscardImportTablespace(tbl, cmd.PartitionNames, true)
	case nodes.ATSecondaryLoad, nodes.ATSecondaryUnload:
		if tbl.SecondaryEngine == "" {
			return errSecondaryEngineNotDefined()
		}
		return nil
	case nodes.ATDiscardTablespace:
		return c.alterDiscardImportTablespace(tbl, nil, false)
	case nodes.ATImportTablespace:
		return c.alterDiscardImportTablespace(tbl, nil, true)
	default:
		// Unsupported alter command; silently ignore.
		return nil
	}
}

func alterUsesAlgorithmCopy(commands []*nodes.AlterTableCmd) bool {
	for _, cmd := range commands {
		if cmd != nil && cmd.Type == nodes.ATAlgorithm && strings.EqualFold(strings.TrimSpace(cmd.Name), "COPY") {
			return true
		}
	}
	return false
}

func alterCmdRequiresTablespace(cmd *nodes.AlterTableCmd) bool {
	if cmd == nil {
		return false
	}
	switch cmd.Type {
	case nodes.ATAddColumn, nodes.ATDropColumn, nodes.ATModifyColumn, nodes.ATChangeColumn,
		nodes.ATDropConstraint, nodes.ATAlterCheckEnforced,
		nodes.ATForce, nodes.ATOrderBy, nodes.ATPartitionBy,
		nodes.ATConvertCharset, nodes.ATAddPartition, nodes.ATDropPartition,
		nodes.ATCoalescePartition, nodes.ATReorganizePartition,
		nodes.ATExchangePartition, nodes.ATRebuildPartition, nodes.ATRemovePartitioning:
		return true
	case nodes.ATAlgorithm:
		return strings.EqualFold(strings.TrimSpace(cmd.Name), "COPY")
	case nodes.ATAddIndex, nodes.ATAddConstraint:
		if cmd.Constraint == nil {
			return false
		}
		switch cmd.Constraint.Type {
		case nodes.ConstrIndex, nodes.ConstrUnique, nodes.ConstrFulltextIndex, nodes.ConstrSpatialIndex:
			return false
		default:
			return true
		}
	case nodes.ATTableOption:
		return cmd.Option != nil && !strings.EqualFold(cmd.Option.Name, "comment")
	default:
		return false
	}
}

// alterAddColumn adds a new column to the table.
func (c *Catalog) alterAddColumn(tbl *Table, cmd *nodes.AlterTableCmd, leaves map[string]bool, willBePartitioned bool) error {
	// The parenthesized form reads a table element list, so it carries the
	// constraints written beside the columns:
	// `ADD COLUMN (a1 INT, PRIMARY KEY (a1))` adds both. The columns come
	// first, as the CREATE TABLE path builds them, and MySQL 8.0.46 makes a1
	// the primary key for exactly that statement.
	if len(cmd.Columns) > 0 || len(cmd.Constraints) > 0 {
		for _, colDef := range cmd.Columns {
			if err := c.addSingleColumn(tbl, colDef, false, ""); err != nil {
				return err
			}
		}
		for _, con := range cmd.Constraints {
			if err := c.alterAddConstraint(tbl, &nodes.AlterTableCmd{
				Type:       nodes.ATAddConstraint,
				Constraint: con,
			}, leaves, true, willBePartitioned); err != nil {
				return err
			}
		}
		return nil
	}

	colDef := cmd.Column
	if colDef == nil {
		return nil
	}

	return c.addSingleColumn(tbl, colDef, cmd.First, cmd.After)
}

// addSingleColumn adds one column definition to the table.
func (c *Catalog) addSingleColumn(tbl *Table, colDef *nodes.ColumnDef, first bool, after string) error {
	if err := validateColumnDefSemantics(colDef, c.isIgnoreSpaceSQLMode()); err != nil {
		return err
	}
	// A column-level CHECK's expression is judged while the statement is
	// prepared, so a non-boolean one is 3812 before the duplicate-column check:
	// mysql:8.0.46 answers 3812 for `ADD a INT CHECK(a)` even when a already
	// exists (1060 would follow).
	for _, cc := range colDef.Constraints {
		if cc.Type != nodes.ColConstrCheck || cc.Expr == nil || checkExprIsBoolean(cc.Expr) {
			continue
		}
		conName := cc.Name
		if conName == "" {
			conName = fmt.Sprintf("%s_chk_%d", tbl.Name, nextCheckNumber(tbl))
		}
		return errCheckNotBoolean(conName)
	}
	colKey := toLower(colDef.Name)
	if _, exists := tbl.colByName[colKey]; exists {
		return errDupColumn(colDef.Name)
	}
	if err := validateGeneratedColumnSelfReference(colDef); err != nil {
		return err
	}

	col := c.buildColumnFromDef(tbl, colDef)
	if col.CharsetExplicit && col.CollationExplicit && !charsetMatchesCollation(col.Charset, col.Collation) {
		return errCollationCharsetMismatch(col.Collation, col.Charset)
	}
	if colDef.TypeName != nil {
		if err := validateEnumSetDuplicates(col.Name, col.DataType, col.Collation, col.Charset, colDef.TypeName.EnumValues, c.isStrictSQLMode()); err != nil {
			return err
		}
	}
	if err := c.validateColumnLiteralDefault(col, columnDefEffectiveDefaultExpr(colDef)); err != nil {
		return err
	}
	if col.AutoIncrement && tableHasOtherAutoIncrementColumn(tbl, "") {
		return errIncorrectAutoIncrementDefinition()
	}
	if err := insertColumn(tbl, col, first, after); err != nil {
		return err
	}
	return c.addColumnKeys(tbl, col, colDef)
}

// addColumnKeys installs the keys and CHECK constraints that colDef, the
// definition ADD, MODIFY or CHANGE gives col, declares beside the column. A
// replaced column keeps the keys it had.
func (c *Catalog) addColumnKeys(tbl *Table, col *Column, colDef *nodes.ColumnDef) error {
	// SERIAL implies a unique key, as it does on the CREATE TABLE path.
	if colDef.TypeName != nil && strings.EqualFold(colDef.TypeName.Name, "serial") {
		idxName := allocIndexName(tbl, col.Name)
		tbl.Indexes = append(tbl.Indexes, &Index{
			Name:    idxName,
			Table:   tbl,
			Columns: []*IndexColumn{{Name: col.Name}},
			Unique:  true,
			Visible: true,
		})
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:      idxName,
			Type:      ConUniqueKey,
			Table:     tbl,
			Columns:   []string{col.Name},
			IndexName: idxName,
		})
	}

	// Process column-level constraints that produce indexes/constraints.
	for _, cc := range colDef.Constraints {
		switch cc.Type {
		case nodes.ColConstrPrimaryKey:
			// Check for duplicate PK.
			for _, idx := range tbl.Indexes {
				if idx.Primary {
					return errMultiplePriKey()
				}
			}
			if err := validatePrimaryKeyColumns(tbl, []string{colDef.Name}); err != nil {
				return err
			}
			col.Nullable = false
			tbl.Indexes = append(tbl.Indexes, &Index{
				Name:      "PRIMARY",
				Table:     tbl,
				Columns:   []*IndexColumn{{Name: colDef.Name}},
				Unique:    true,
				Primary:   true,
				IndexType: "",
				Visible:   true,
			})
			tbl.Constraints = append(tbl.Constraints, &Constraint{
				Name:      "PRIMARY",
				Type:      ConPrimaryKey,
				Table:     tbl,
				Columns:   []string{colDef.Name},
				IndexName: "PRIMARY",
			})
		case nodes.ColConstrUnique:
			idxName := allocIndexName(tbl, colDef.Name)
			tbl.Indexes = append(tbl.Indexes, &Index{
				Name:      idxName,
				Table:     tbl,
				Columns:   []*IndexColumn{{Name: colDef.Name}},
				Unique:    true,
				IndexType: "",
				Visible:   true,
			})
			tbl.Constraints = append(tbl.Constraints, &Constraint{
				Name:      idxName,
				Type:      ConUniqueKey,
				Table:     tbl,
				Columns:   []string{colDef.Name},
				IndexName: idxName,
			})

		case nodes.ColConstrCheck:
			if err := c.addColumnCheck(tbl, colDef.Name, cc); err != nil {
				return err
			}
		}
	}

	return nil
}

// addColumnCheck installs a column's CHECK as the table constraint it is. A
// column's CHECK is a table constraint like any other, and the CREATE TABLE
// path has always built one; ADD, MODIFY and CHANGE install it too: MySQL
// 8.0.46 reads back `CONSTRAINT positive_b CHECK ((b > 0))` after `ADD b INT
// CONSTRAINT positive_b CHECK (b > 0)` and `people_chk_1` after `MODIFY age
// INT CHECK (age > 1)`, naming an unnamed one <table>_chk_<n>, continuing the
// table's run (read on 2026-11-04 and 2026-11-23).
func (c *Catalog) addColumnCheck(tbl *Table, column string, cc *nodes.ColumnConstraint) error {
	if cc.Expr == nil {
		return nil
	}
	conName := cc.Name
	if conName == "" {
		conName = fmt.Sprintf("%s_chk_%d", tbl.Name, nextCheckNumber(tbl))
	}
	if checkConstraintNameExists(tbl.Database, nil, conName) {
		return errCheckConstraintDupName(conName)
	}
	if err := validateColumnCheckReferences(column, conName, cc.Expr); err != nil {
		return err
	}
	tbl.Constraints = append(tbl.Constraints, &Constraint{
		Name:        conName,
		Type:        ConCheck,
		Table:       tbl,
		CheckExpr:   nodeToSQL(cc.Expr),
		NotEnforced: cc.NotEnforced,
	})
	return nil
}

// alterDropColumn removes a column from the table.
func (c *Catalog) alterDropColumn(tbl *Table, cmd *nodes.AlterTableCmd, keepsOldPartitioning bool) error {
	colKey := toLower(cmd.Name)
	if _, exists := tbl.colByName[colKey]; !exists {
		if cmd.IfExists {
			return nil
		}
		// MySQL 8.0 returns error 1091 for DROP COLUMN on nonexistent column,
		// same as DROP INDEX: "Can't DROP 'x'; check that column/key exists".
		return errCantDropKey(cmd.Name)
	}
	idx := tbl.colByName[colKey]
	if tbl.Columns[idx].Hidden == ColumnHiddenSystem {
		return errCannotDropColumnFunctionalIndex(cmd.Name)
	}
	if len(tbl.Columns) == 1 {
		return errCantRemoveAllFields()
	}
	if keepsOldPartitioning && partitionUsesColumn(tbl, cmd.Name) {
		return errDependentByPartitionFunc(cmd.Name)
	}

	// Check if column is referenced by a foreign key constraint.
	for _, con := range tbl.Constraints {
		if con.Type == ConForeignKey {
			for _, col := range con.Columns {
				if toLower(col) == colKey {
					return &Error{
						Code:     1828,
						SQLState: "HY000",
						Message:  fmt.Sprintf("Cannot drop column '%s': needed in a foreign key constraint '%s'", cmd.Name, con.Name),
					}
				}
			}
		}
	}

	// A column another table's foreign key references is kept (1829), whatever
	// foreign_key_checks says (mysql:8.0.46).
	for _, ref := range c.referencingForeignKeys(tbl) {
		if ref.child == tbl {
			continue
		}
		for _, col := range ref.con.RefColumns {
			if toLower(col) == colKey {
				return &Error{Code: 1829, SQLState: "HY000", Message: fmt.Sprintf(
					"Cannot drop column '%s': needed in a foreign key constraint '%s' of table '%s'", cmd.Name, ref.con.Name, ref.child.Name)}
			}
		}
	}

	// Remove column from indexes; if index becomes empty, remove it entirely.
	cleanupIndexesForDroppedColumn(tbl, cmd.Name)

	tbl.Columns = append(tbl.Columns[:idx], tbl.Columns[idx+1:]...)
	rebuildColIndex(tbl)
	return nil
}

// cleanupIndexesForDroppedColumn removes references to a dropped column from
// all indexes. If an index loses all columns, it is removed entirely.
// Associated constraints are also cleaned up.
func cleanupIndexesForDroppedColumn(tbl *Table, colName string) {
	colKey := toLower(colName)
	if tbl.replacedColumns[colKey] {
		return
	}

	// Clean up indexes.
	newIndexes := make([]*Index, 0, len(tbl.Indexes))
	removedIndexNames := make(map[string]bool)
	for _, idx := range tbl.Indexes {
		// Remove the column from this index.
		newCols := make([]*IndexColumn, 0, len(idx.Columns))
		for _, ic := range idx.Columns {
			if toLower(ic.Name) != colKey {
				newCols = append(newCols, ic)
			}
		}
		if len(newCols) == 0 {
			// Index has no columns left — remove it.
			nameKey := toLower(idx.Name)
			removedIndexNames[nameKey] = true
			// Track for multi-command ALTER so explicit DROP INDEX succeeds.
			if tbl.droppedByCleanup == nil {
				tbl.droppedByCleanup = make(map[string]bool)
			}
			tbl.droppedByCleanup[nameKey] = true
			continue
		}
		idx.Columns = newCols
		newIndexes = append(newIndexes, idx)
	}
	tbl.Indexes = newIndexes

	// Clean up constraints that reference removed indexes.
	if len(removedIndexNames) > 0 {
		newConstraints := make([]*Constraint, 0, len(tbl.Constraints))
		for _, con := range tbl.Constraints {
			if removedIndexNames[toLower(con.IndexName)] || removedIndexNames[toLower(con.Name)] {
				continue
			}
			newConstraints = append(newConstraints, con)
		}
		tbl.Constraints = newConstraints
	}

	// Also update constraint column lists for remaining constraints.
	for _, con := range tbl.Constraints {
		newCols := make([]string, 0, len(con.Columns))
		for _, col := range con.Columns {
			if toLower(col) != colKey {
				newCols = append(newCols, col)
			}
		}
		con.Columns = newCols
	}
}

// alterModifyColumn replaces a column definition in-place (same name).
func (c *Catalog) alterModifyColumn(tbl *Table, cmd *nodes.AlterTableCmd, keepsOldPartitioning bool) error {
	if cmd.Column == nil {
		return nil
	}
	return c.alterReplaceColumn(tbl, cmd.Column.Name, cmd, keepsOldPartitioning)
}

// alterChangeColumn replaces a column (old name -> new name + new definition).
func (c *Catalog) alterChangeColumn(tbl *Table, cmd *nodes.AlterTableCmd, keepsOldPartitioning bool) error {
	if cmd.Column == nil {
		return nil
	}
	return c.alterReplaceColumn(tbl, cmd.Name, cmd, keepsOldPartitioning)
}

// alterReplaceColumn is the shared implementation for MODIFY and CHANGE COLUMN.
// oldName is the existing column to replace; cmd.Column defines the new column.
func (c *Catalog) alterReplaceColumn(tbl *Table, oldName string, cmd *nodes.AlterTableCmd, keepsOldPartitioning bool) error {
	colDef := cmd.Column
	if err := validateColumnDefSemantics(colDef, c.isIgnoreSpaceSQLMode()); err != nil {
		return err
	}
	oldKey := toLower(oldName)
	idx, exists := tbl.colByName[oldKey]
	if !exists {
		return errNoSuchColumn(oldName, tbl.Name)
	}

	// Check if new name conflicts with existing column (unless same).
	newKey := toLower(colDef.Name)
	if newKey != oldKey {
		if _, dup := tbl.colByName[newKey]; dup {
			return errDupColumn(colDef.Name)
		}
		if keepsOldPartitioning && partitionUsesColumn(tbl, oldName) {
			return errDependentByPartitionFunc(oldName)
		}
	}

	// Check for VIRTUAL<->STORED storage type change (MySQL 8.0 error 3106).
	oldCol := tbl.Columns[idx]
	if oldCol.Generated != nil && colDef.Generated != nil {
		if oldCol.Generated.Stored != colDef.Generated.Stored {
			return errUnsupportedGeneratedStorageChange(colDef.Name, tbl.Name)
		}
	}
	// The SRID of a column a SPATIAL key reads stays as it is (3644), the
	// clause's presence included: MODIFY loc POINT NOT NULL on a POINT SRID
	// 4326 column with a SPATIAL key is refused (mysql:8.0.46).
	if colDef.TypeName != nil && (colDef.TypeName.HasSRID != oldCol.HasSRID || (colDef.TypeName.HasSRID && colDef.TypeName.SRID != oldCol.SRID)) {
		for _, index := range tbl.Indexes {
			if index.Spatial && len(index.Columns) == 1 && toLower(index.Columns[0].Name) == oldKey {
				return &Error{Code: 3644, SQLState: "HY000", Message: fmt.Sprintf(
					"The SRID specification on the column '%s' cannot be changed because there is a spatial index on the column. Please remove the spatial index before altering the SRID specification.", oldCol.Name)}
			}
		}
	}
	// A VIRTUAL column does not become a stored one by losing its expression
	// either: MODIFY v VARCHAR(10) on a virtual v is 3106, where a STORED one
	// becomes an ordinary column; nor does an ordinary column become virtual
	// (mysql:8.0.46).
	if oldCol.Generated != nil && !oldCol.Generated.Stored && colDef.Generated == nil ||
		oldCol.Generated == nil && colDef.Generated != nil && !colDef.Generated.Stored {
		return errUnsupportedGeneratedStorageChange(colDef.Name, tbl.Name)
	}

	col := c.buildColumnFromDef(tbl, colDef)
	if col.CharsetExplicit && col.CollationExplicit && !charsetMatchesCollation(col.Charset, col.Collation) {
		return errCollationCharsetMismatch(col.Collation, col.Charset)
	}
	if colDef.TypeName != nil {
		if err := validateEnumSetDuplicates(col.Name, col.DataType, col.Collation, col.Charset, colDef.TypeName.EnumValues, c.isStrictSQLMode()); err != nil {
			return err
		}
	}
	if err := c.validateColumnLiteralDefault(col, columnDefEffectiveDefaultExpr(colDef)); err != nil {
		return err
	}
	if col.AutoIncrement && tableHasOtherAutoIncrementColumn(tbl, oldName) {
		return errIncorrectAutoIncrementDefinition()
	}
	col.Position = idx + 1
	tbl.Columns[idx] = col

	// Update index/constraint column references if name changed.
	if newKey != oldKey {
		updateColumnRefsInIndexes(tbl, oldName, colDef.Name)
	}
	rebuildColIndex(tbl)
	dropNeedlessPrefixes(tbl, col)
	if err := c.addColumnKeys(tbl, col, colDef); err != nil {
		return err
	}

	// Handle repositioning.
	if cmd.First || cmd.After != "" {
		tbl.Columns = append(tbl.Columns[:idx], tbl.Columns[idx+1:]...)
		rebuildColIndex(tbl)
		if err := insertColumn(tbl, col, cmd.First, cmd.After); err != nil {
			return err
		}
	} else {
		rebuildColIndex(tbl)
	}

	return nil
}

// dropNeedlessPrefixes makes a key over col, a column a MODIFY or CHANGE defines
// anew, cover all of it where the key's prefix is no shorter than the column, or
// the column's type takes none (mysql:8.4.13).
func dropNeedlessPrefixes(tbl *Table, col *Column) {
	if isTextBlobType(col.DataType) {
		return
	}
	limit, _ := fixedLengthStringColumnLimit(col)
	for _, idx := range tbl.Indexes {
		for _, part := range idx.Columns {
			if strings.EqualFold(part.Name, col.Name) && part.Length >= limit {
				part.Length = 0
			}
		}
	}
}

// duplicateKeyColumnName names the second spelling of a column a key lists
// twice, or "". MySQL answers 1060 "Duplicate column name" for it after the key's
// columns exist (1072 first) and after a prefix's own check (1089 first).
func duplicateKeyColumnName(con *nodes.Constraint) string {
	seen := make(map[string]bool, len(con.IndexColumns)+len(con.Columns))
	for _, name := range extractColumnNames(con) {
		key := toLower(name)
		if seen[key] {
			return name
		}
		seen[key] = true
	}
	return ""
}

// alterAddConstraint adds a constraint or index to the table.
func (c *Catalog) alterAddConstraint(tbl *Table, cmd *nodes.AlterTableCmd, leaves map[string]bool, checkWidths, willBePartitioned bool) error {
	con := cmd.Constraint
	if con == nil {
		return nil
	}

	cols := extractColumnNames(con)

	switch con.Type {
	case nodes.ConstrPrimaryKey:
		if constraintHasFunctionalKeyPart(con) {
			return errFunctionalIndexPrimaryKey()
		}
		// An invisible primary key is refused before the one the table has:
		// ADD PRIMARY KEY (id) INVISIBLE on a keyed table is 3522, not 1068
		// (mysql:8.0.46).
		probe := &Index{Visible: true}
		applyIndexOptions(probe, con.IndexOptions)
		if !probe.Visible {
			return &Error{Code: 3522, SQLState: "HY000", Message: "A primary key index cannot be invisible"}
		}
		// Check for duplicate PK.
		for _, idx := range tbl.Indexes {
			if idx.Primary {
				return errMultiplePriKey()
			}
		}
		if err := validateKeyColumnsExist(tbl, leaves, con); err != nil {
			return err
		}
		if err := validatePrimaryKeyColumns(tbl, cols); err != nil {
			return err
		}
		idxCols := buildIndexColumns(con)
		if err := c.validateIndexColumnsOpts(tbl, idxCols, false, false, true, checkWidths); err != nil {
			return err
		}
		if name := duplicateKeyColumnName(con); name != "" {
			return errDupColumn(name)
		}
		pkIdx := &Index{
			Name:      "PRIMARY",
			Table:     tbl,
			Columns:   idxCols,
			Unique:    true,
			Primary:   true,
			IndexType: "",
			Visible:   true,
		}
		applyIndexOptions(pkIdx, con.IndexOptions)
		// Refused before the columns change: MySQL 8.0 leaves them nullable.
		if !pkIdx.Visible {
			return &Error{Code: 3522, SQLState: "HY000", Message: "A primary key index cannot be invisible"}
		}
		// Mark PK columns as NOT NULL.
		for _, colName := range cols {
			col := tbl.GetColumn(colName)
			if col != nil {
				col.Nullable = false
			}
		}
		tbl.Indexes = append(tbl.Indexes, pkIdx)
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:      "PRIMARY",
			Type:      ConPrimaryKey,
			Table:     tbl,
			Columns:   cols,
			IndexName: "PRIMARY",
		})

	case nodes.ConstrUnique:
		if err := validateNoColumnFunctionalParts(con.IndexColumns); err != nil {
			return err
		}
		idxCols := buildIndexColumns(con)
		idxName := con.Name
		if idxName == "" {
			idxName = defaultIndexName(tbl, cols, idxCols)
		} else if idxName != "" {
			if err := validateNonPrimaryIndexName(idxName); err != nil {
				return err
			}
			if indexNameExists(tbl, idxName) {
				return errDupKeyName(idxName)
			}
		}
		if err := validateKeyColumnsExist(tbl, leaves, con); err != nil {
			return err
		}
		if err := c.validateIndexColumnsOpts(tbl, idxCols, false, false, true, checkWidths); err != nil {
			return err
		}
		if name := duplicateKeyColumnName(con); name != "" {
			return errDupColumn(name)
		}
		uqIdx := &Index{
			Name:      idxName,
			Table:     tbl,
			Columns:   idxCols,
			Unique:    true,
			IndexType: resolveConstraintIndexType(con),
			Visible:   true,
		}
		applyIndexOptions(uqIdx, con.IndexOptions)
		coerceInnoDBHashIndex(tbl, uqIdx)
		if err := synthesizeFunctionalIndexColumnsForStmt(tbl, uqIdx, leaves, true, c.isIgnoreSpaceSQLMode()); err != nil {
			return err
		}
		if checkWidths && hasFunctionalIndexColumns(uqIdx.Columns) {
			if err := c.validateIndexTotalKeyWidth(tbl, uqIdx.Columns); err != nil {
				return err
			}
		}
		tbl.Indexes = append(tbl.Indexes, uqIdx)
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:      idxName,
			Type:      ConUniqueKey,
			Table:     tbl,
			Columns:   cols,
			IndexName: idxName,
		})

	case nodes.ConstrForeignKey:
		if err := validateKeyColumnsExist(tbl, leaves, con); err != nil {
			return err
		}
		fkIdxCols := buildIndexColumns(con)
		if err := c.validateIndexColumns(tbl, fkIdxCols, false, false, false); err != nil {
			return err
		}
		if name := duplicateKeyColumnName(con); name != "" {
			return errDupColumn(name)
		}
		if len(con.RefColumns) == 0 || len(cols) != len(con.RefColumns) {
			return errWrongFkDef(con, "Key reference and table reference don't match")
		}
		if willBePartitioned {
			return errForeignKeyOnPartitioned()
		}
		if !isInnoDBEngine(tbl.Engine) {
			// Another engine keeps the index alone, as CREATE TABLE's does.
			ensureFKBackingIndex(tbl, fkIndexName(con), cols, fkIdxCols)
			return nil
		}
		conName := con.Name
		if conName == "" {
			conName = fmt.Sprintf("%s_ibfk_%d", tbl.Name, nextFKGeneratedNumber(tbl, tbl.Name))
		}
		if foreignKeyConstraintNameExists(tbl.Database, nil, conName) || containsFold(tbl.foreignKeysBefore, conName) {
			return errFKDupName(conName)
		}
		refDBName := ""
		refTable := ""
		if con.RefTable != nil {
			refDBName = con.RefTable.Schema
			refTable = con.RefTable.Name
		}
		fkCon := &Constraint{
			Name:        conName,
			Type:        ConForeignKey,
			Table:       tbl,
			Columns:     cols,
			RefDatabase: refDBName,
			RefTable:    refTable,
			RefColumns:  con.RefColumns,
			OnDelete:    refActionToString(con.OnDelete),
			OnUpdate:    refActionToString(con.OnUpdate),
		}
		// Validate FK before adding (unless foreign_key_checks=0).
		// On MySQL 8.4, restrict_fk_on_non_standard_key still checks existing
		// parent tables even when foreign_key_checks=0.
		db := tbl.Database
		if c.foreignKeyChecks {
			if err := c.validateSingleFK(db, tbl, fkCon); err != nil {
				return err
			}
		} else if !c.loadingSDL && c.session.RestrictFKOnNonStandardKey && isInnoDBEngine(tbl.Engine) {
			if err := c.validateSingleFKNonStandardOnly(db, tbl, fkCon); err != nil {
				return err
			}
		}
		tbl.Constraints = append(tbl.Constraints, fkCon)
		// Add implicit backing index for FK if needed.
		ensureFKBackingIndex(tbl, fkIndexName(con), cols, fkIdxCols)

	case nodes.ConstrCheck:
		conName := con.Name
		if conName == "" {
			conName = fmt.Sprintf("%s_chk_%d", tbl.Name, nextCheckNumber(tbl))
		}
		if checkConstraintNameExists(tbl.Database, nil, conName) {
			return errCheckConstraintDupName(conName)
		}
		if err := validateCheckExpr(conName, con.Expr); err != nil {
			return err
		}
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:        conName,
			Type:        ConCheck,
			Table:       tbl,
			CheckExpr:   nodeToSQL(con.Expr),
			NotEnforced: con.NotEnforced,
		})

	case nodes.ConstrIndex:
		if err := validateNoColumnFunctionalParts(con.IndexColumns); err != nil {
			return err
		}
		idxCols := buildIndexColumns(con)
		idxName := con.Name
		if idxName == "" {
			idxName = defaultIndexName(tbl, cols, idxCols)
		} else if idxName != "" {
			if err := validateNonPrimaryIndexName(idxName); err != nil {
				return err
			}
			if indexNameExists(tbl, idxName) {
				return errDupKeyName(idxName)
			}
		}
		if err := validateKeyColumnsExist(tbl, leaves, con); err != nil {
			return err
		}
		spatial := isSpatialIndexType(resolveConstraintIndexType(con))
		if err := c.validateIndexColumnsOpts(tbl, idxCols, false, spatial, false, checkWidths); err != nil {
			return err
		}
		if name := duplicateKeyColumnName(con); name != "" {
			return errDupColumn(name)
		}
		keyIdx := &Index{
			Name:      idxName,
			Table:     tbl,
			Columns:   idxCols,
			Spatial:   spatial,
			IndexType: storedIndexType(resolveConstraintIndexType(con)),
			Visible:   true,
		}
		// The CREATE TABLE path reads these; this one used to drop them, so an index
		// added by ALTER lost its comment, visibility and block size.
		applyIndexOptions(keyIdx, con.IndexOptions)
		coerceInnoDBHashIndex(tbl, keyIdx)
		if err := synthesizeFunctionalIndexColumnsForStmt(tbl, keyIdx, leaves, true, c.isIgnoreSpaceSQLMode()); err != nil {
			return err
		}
		if checkWidths && !spatial && hasFunctionalIndexColumns(keyIdx.Columns) {
			if err := c.validateIndexTotalKeyWidth(tbl, keyIdx.Columns); err != nil {
				return err
			}
		}
		tbl.Indexes = append(tbl.Indexes, keyIdx)

	case nodes.ConstrFulltextIndex:
		if err := validateNoColumnFunctionalParts(con.IndexColumns); err != nil {
			return err
		}
		idxName := con.Name
		if idxName == "" && len(cols) > 0 {
			idxName = allocIndexName(tbl, cols[0])
		} else if idxName != "" {
			if err := validateNonPrimaryIndexName(idxName); err != nil {
				return err
			}
			if indexNameExists(tbl, idxName) {
				return errDupKeyName(idxName)
			}
		}
		if err := validateKeyColumnsExist(tbl, leaves, con); err != nil {
			return err
		}
		if willBePartitioned {
			return errTableCantHandleFt()
		}
		idxCols := buildIndexColumns(con)
		if err := c.validateIndexColumns(tbl, idxCols, true, false, false); err != nil {
			return err
		}
		if err := validateFulltextSpatialFunctionalParts(tbl, leaves, true, idxName, idxCols, false, c.isIgnoreSpaceSQLMode()); err != nil {
			return err
		}
		ftIdx := &Index{
			Name:      idxName,
			Table:     tbl,
			Columns:   idxCols,
			Fulltext:  true,
			IndexType: "FULLTEXT",
			Visible:   true,
		}
		applyIndexOptions(ftIdx, con.IndexOptions)
		tbl.Indexes = append(tbl.Indexes, ftIdx)

	case nodes.ConstrSpatialIndex:
		if err := validateNoColumnFunctionalParts(con.IndexColumns); err != nil {
			return err
		}
		idxName := con.Name
		if idxName == "" && len(cols) > 0 {
			idxName = allocIndexName(tbl, cols[0])
		} else if idxName != "" {
			if err := validateNonPrimaryIndexName(idxName); err != nil {
				return err
			}
			if indexNameExists(tbl, idxName) {
				return errDupKeyName(idxName)
			}
		}
		if err := validateKeyColumnsExist(tbl, leaves, con); err != nil {
			return err
		}
		idxCols := buildIndexColumns(con)
		if err := c.validateIndexColumns(tbl, idxCols, false, true, false); err != nil {
			return err
		}
		if err := validateFulltextSpatialFunctionalParts(tbl, leaves, true, idxName, idxCols, true, c.isIgnoreSpaceSQLMode()); err != nil {
			return err
		}
		if strings.EqualFold(resolveConstraintIndexType(con), "BTREE") {
			return &Error{Code: 3500, SQLState: "HY000", Message: "Index type not supported for spatial index"}
		}
		spIdx := &Index{
			Name:      idxName,
			Table:     tbl,
			Columns:   idxCols,
			Spatial:   true,
			IndexType: "SPATIAL",
			Visible:   true,
		}
		applyIndexOptions(spIdx, con.IndexOptions)
		tbl.Indexes = append(tbl.Indexes, spIdx)
	}

	return nil
}

// alterDropIndex removes an index (and any associated constraint) by name.
func (c *Catalog) alterDropIndex(tbl *Table, cmd *nodes.AlterTableCmd, droppedIndexes *[]*Index) error {
	name := cmd.Name
	key := toLower(name)

	found := false
	var dropped *Index
	for i, idx := range tbl.Indexes {
		if toLower(idx.Name) == key {
			dropped = idx
			tbl.Indexes = append(tbl.Indexes[:i], tbl.Indexes[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		if cmd.IfExists {
			return nil
		}
		// If the index was auto-removed by DROP COLUMN cleanup in this
		// multi-command ALTER, treat as success (matches MySQL 8.0 behavior).
		if tbl.droppedByCleanup[key] {
			return nil
		}
		return errCantDropKey(name)
	}
	*droppedIndexes = append(*droppedIndexes, dropped)
	removeFunctionalIndexHiddenColumns(tbl, dropped)

	// Also remove any constraint that references this index.
	for i, con := range tbl.Constraints {
		if constraintOfIndex(con, key) {
			tbl.Constraints = append(tbl.Constraints[:i], tbl.Constraints[i+1:]...)
			break
		}
	}

	return nil
}

// alterDropConstraint removes a constraint by name.
func (c *Catalog) alterDropConstraint(tbl *Table, cmd *nodes.AlterTableCmd, droppedIndexes *[]*Index) error {
	name := cmd.Name
	key := toLower(name)

	// Each keyword names one kind of object, measured on mysql:8.0.46: DROP
	// CHECK of an index, a column or a foreign key's name answers 3821 and
	// leaves the table as it was, and DROP FOREIGN KEY of a check's name
	// answers 1091 and leaves the check. DROP CONSTRAINT takes any constraint
	// of that name, a foreign key, a unique key or a check.
	checkOnly := cmd.ConstraintKeyword == nodes.ConstraintKeywordCheck
	foreignOnly := cmd.ConstraintKeyword == nodes.ConstraintKeywordForeignKey

	found := false
	isForeignKey := false
	for i, con := range tbl.Constraints {
		if toLower(con.Name) != key {
			continue
		}
		if (checkOnly && con.Type != ConCheck) || (foreignOnly && con.Type != ConForeignKey) {
			continue
		}
		isForeignKey = (con.Type == ConForeignKey)
		tbl.Constraints = append(tbl.Constraints[:i], tbl.Constraints[i+1:]...)
		found = true
		break
	}

	if !found {
		if cmd.IfExists || foreignOnly && !isInnoDBEngine(tbl.Engine) {
			return nil
		}
		// The engine names the spelling it was given, so a name no
		// constraint has reports a check constraint for DROP CHECK and a
		// constraint for DROP CONSTRAINT (measured on mysql:8.0.46).
		switch cmd.ConstraintKeyword {
		case nodes.ConstraintKeywordCheck:
			return errCheckConstraintNotFound(name)
		case nodes.ConstraintKeywordConstraint:
			return errConstraintDoesNotExist(name)
		}
		return errCantDropKey(name)
	}

	// Dropping a foreign key leaves its index, which one that covers it still
	// replaces. Any other constraint goes with its index.
	if !isForeignKey {
		for i, idx := range tbl.Indexes {
			if toLower(idx.Name) == key {
				dropped := idx
				tbl.Indexes = append(tbl.Indexes[:i], tbl.Indexes[i+1:]...)
				*droppedIndexes = append(*droppedIndexes, dropped)
				removeFunctionalIndexHiddenColumns(tbl, dropped)
				break
			}
		}
	}

	return nil
}

// alterRenameColumn changes a column name in-place.
func (c *Catalog) alterRenameColumn(tbl *Table, cmd *nodes.AlterTableCmd, keepsOldPartitioning bool) error {
	oldKey := toLower(cmd.Name)
	idx, exists := tbl.colByName[oldKey]
	if !exists {
		return errNoSuchColumn(cmd.Name, tbl.Name)
	}

	newKey := toLower(cmd.NewName)
	if newKey != oldKey {
		if _, dup := tbl.colByName[newKey]; dup {
			return errDupColumn(cmd.NewName)
		}
	}
	if keepsOldPartitioning && partitionUsesColumn(tbl, cmd.Name) {
		return errDependentByPartitionFunc(cmd.Name)
	}

	tbl.Columns[idx].Name = cmd.NewName
	updateColumnRefsInIndexes(tbl, cmd.Name, cmd.NewName)
	rebuildColIndex(tbl)
	return nil
}

// alterRenameIndex changes an index name in-place.
func (c *Catalog) alterRenameIndex(tbl *Table, cmd *nodes.AlterTableCmd) error {
	oldKey := toLower(cmd.Name)
	newKey := toLower(cmd.NewName)

	if newKey != oldKey {
		if err := validateNonPrimaryIndexName(cmd.NewName); err != nil {
			return err
		}
	}
	if newKey != oldKey && indexNameExists(tbl, cmd.NewName) {
		return errDupKeyName(cmd.NewName)
	}

	for _, idx := range tbl.Indexes {
		if toLower(idx.Name) == oldKey {
			idx.Name = cmd.NewName
			idx.Generated = false
			if newKey != oldKey {
				renameFunctionalIndexHiddenColumns(tbl, idx, cmd.NewName)
			}
			// Also update any constraint that references this index.
			for _, con := range tbl.Constraints {
				if toLower(con.IndexName) == oldKey {
					con.IndexName = cmd.NewName
					con.Name = cmd.NewName
				}
			}
			return nil
		}
	}

	return errKeyDoesNotExist(cmd.Name, tbl.Name)
}

// alterRenameTable moves a table to a new name.
func (c *Catalog) alterRenameTable(db *Database, tbl *Table, cmd *nodes.AlterTableCmd, preExprs map[nodes.ExprNode]bool) error {
	newTable := cmd.NewTable
	if newTable == nil {
		newTable = &nodes.TableRef{Name: cmd.NewName}
	}
	newDB, err := c.resolveDatabase(newTable.Schema)
	if err != nil {
		return err
	}
	newName := newTable.Name
	// The table leaves the database it is in now, which an earlier rename in
	// the same statement may already have changed: db is where the statement
	// started. Deleting from db instead left the intermediate destination's
	// entry behind, so `ALTER TABLE d.t RENAME TO e.u, RENAME TO e.v` would
	// have left both e.u and e.v pointing at the table; MySQL 8.0.46 runs
	// that statement and ends with e.v alone (read on 2026-11-04).
	oldDB := db
	if tbl.Database != nil {
		oldDB = tbl.Database
	}
	newKey := toLower(newName)
	oldKey := toLower(tbl.Name)

	if (newDB != oldDB || newKey != oldKey) && (newDB.tables(tbl.Temporary)[newKey] != nil || !tbl.Temporary && newDB.Views[newKey] != nil) {
		return errDupTable(newName)
	}

	oldDBName := oldDB.Name
	oldTableName := tbl.Name
	delete(oldDB.tables(tbl.Temporary), oldKey)
	tbl.rename(newName)
	tbl.Database = newDB
	newDB.tables(tbl.Temporary)[newKey] = tbl
	stripTableQualifiersFromTableExprs(tbl, oldDBName, oldTableName, true, preExprs)
	return nil
}

// alterExprRefs returns the expressions an ALTER TABLE defined: its columns'
// generated expressions and the CHECK constraints it added, named as the
// table now names them.
func alterExprRefs(tbl *Table, commands []*nodes.AlterTableCmd, before map[*Constraint]bool) []exprRef {
	var refs []exprRef
	var checks []nodes.ExprNode
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		generated, columnChecks := columnExprRefs(alterColumnDefs(cmd))
		refs = append(refs, generated...)
		checks = append(checks, columnChecks...)
		if cmd.Type == nodes.ATAddConstraint && cmd.Constraint != nil && cmd.Constraint.Type == nodes.ConstrCheck && cmd.Constraint.Expr != nil {
			checks = append(checks, cmd.Constraint.Expr)
		}
	}
	var made []*Constraint
	for _, con := range tbl.Constraints {
		if con.Type == ConCheck && !before[con] {
			made = append(made, con)
		}
	}
	return append(refs, namedChecks(checks, made)...)
}

// dropChecksOfDroppedColumns drops, once every command has run, the CHECK
// constraints that read a column the statement dropped: one that reads
// another column was refused before the statement ran
// (checkConstraintColumnDeps), and one a later command drops by name is gone
// already, so DROP COLUMN a, DROP CHECK ck runs whatever the order. A CHECK
// the statement adds (before holds the constraints the table had) is judged
// by checkExprReferences instead: DROP COLUMN a, ADD CHECK (a > 1) is 1054.
func dropChecksOfDroppedColumns(tbl *Table, commands []*nodes.AlterTableCmd, before map[*Constraint]bool) {
	var dropped []string
	for _, cmd := range commands {
		if cmd != nil && cmd.Type == nodes.ATDropColumn && tbl.GetColumn(cmd.Name) == nil {
			dropped = append(dropped, cmd.Name)
		}
	}
	if len(dropped) == 0 {
		return
	}
	kept := tbl.Constraints[:0]
	for _, con := range tbl.Constraints {
		if con.Type == ConCheck && before[con] && slices.ContainsFunc(dropped, func(col string) bool { return checkExprReadsColumn(con.CheckExpr, col) }) {
			continue
		}
		kept = append(kept, con)
	}
	tbl.Constraints = kept
}

// checkConstraintColumnDeps refuses dropping or renaming a column a CHECK
// constraint the statement keeps reads (3959). MySQL judges it before the
// statement runs and before a generated column's dependency on the column
// (3108), and lets a constraint go with its column only when that column is
// the one it reads: on CHECK (age >= 0), DROP COLUMN age drops the
// constraint too, RENAME COLUMN age TO years is 3959, and DROP CHECK chk,
// RENAME COLUMN age TO years runs. A constraint that reads two columns keeps
// both, even when the statement drops both: on CHECK (starts <= ends), DROP
// COLUMN starts, DROP COLUMN ends is 3959 (mysql:8.0.46, mysql:8.4.13).
func checkConstraintColumnDeps(tbl *Table, commands []*nodes.AlterTableCmd) error {
	droppedChecks := map[string]bool{}
	for _, cmd := range commands {
		if cmd != nil && cmd.Type == nodes.ATDropConstraint {
			droppedChecks[toLower(cmd.Name)] = true
		}
	}
	reads := func(con *Constraint) []string {
		var cols []string
		for _, col := range tbl.Columns {
			if checkExprReadsColumn(con.CheckExpr, col.Name) {
				cols = append(cols, toLower(col.Name))
			}
		}
		return cols
	}
	judge := func(cmd *nodes.AlterTableCmd) error {
		var column string
		renames := false
		switch cmd.Type {
		case nodes.ATDropColumn:
			column = cmd.Name
		case nodes.ATRenameColumn:
			column, renames = cmd.Name, !strings.EqualFold(cmd.Name, cmd.NewName)
		case nodes.ATChangeColumn:
			column, renames = cmd.Name, cmd.Column != nil && !strings.EqualFold(cmd.Name, cmd.Column.Name)
		}
		if column == "" || (cmd.Type != nodes.ATDropColumn && !renames) || tbl.GetColumn(column) == nil {
			return nil
		}
		for _, con := range tbl.Constraints {
			if con.Type != ConCheck || droppedChecks[toLower(con.Name)] {
				continue
			}
			cols := reads(con)
			if !slices.Contains(cols, toLower(column)) {
				continue
			}
			if !renames && len(cols) == 1 {
				continue
			}
			return &Error{Code: 3959, SQLState: "HY000", Message: fmt.Sprintf(
				"Check constraint '%s' uses column '%s', hence column cannot be dropped or renamed.", con.Name, column)}
		}
		return nil
	}
	// The columns the statement drops answer before those it renames.
	for _, drops := range []bool{true, false} {
		for _, cmd := range commands {
			if cmd == nil || (cmd.Type == nodes.ATDropColumn) != drops {
				continue
			}
			if err := judge(cmd); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkRedefinedForeignKeyColumns holds a column an ALTER TABLE defined anew
// (MODIFY, CHANGE, ADD) to the foreign keys it is in, on either side: its type
// must still compare with the column at the other end (3780), and a column a
// SET NULL action writes stays nullable (1830). MySQL answers both whatever
// foreign_key_checks says, except that with it off two string columns may
// differ in character set, so each can be converted on its own
// (mysql:8.0.46). before holds the table's columns
// before the statement; a column that is not one of them was defined anew.
// The table was oldName in oldDB, and its columns had the names renames maps,
// which its references and the ones to it still name: they follow a rename once
// the statement ends. A foreign key not in existing is the statement's own and
// names the columns as they end.
func (c *Catalog) checkRedefinedForeignKeyColumns(tbl *Table, oldDB *Database, oldName string, before map[*Column]bool, renames map[string]string, existing map[*Constraint]bool) error {
	referenced := func(con *Constraint, name string) *Column {
		if to, ok := renames[toLower(name)]; ok && (con.Table != tbl || existing[con]) {
			name = to
		}
		return tbl.GetColumn(name)
	}
	redefined := func(col *Column) bool { return col != nil && !before[col] }
	for _, con := range tbl.Constraints {
		if con.Type != ConForeignKey {
			continue
		}
		refDB := oldDB
		if con.RefDatabase != "" {
			refDB = c.GetDatabase(con.RefDatabase)
		}
		var parent *Table
		switch {
		case refDB == oldDB && toLower(con.RefTable) == toLower(oldName):
			parent = tbl
		case refDB != nil:
			parent = refDB.GetTable(con.RefTable)
		}
		for i, name := range con.Columns {
			col := tbl.GetColumn(name)
			var refCol *Column
			if parent != nil && i < len(con.RefColumns) {
				refCol = parent.GetColumn(con.RefColumns[i])
				if parent == tbl {
					refCol = referenced(con, con.RefColumns[i])
				}
			}
			if col == nil || refCol == nil || (!redefined(col) && !(parent == tbl && redefined(refCol))) {
				continue
			}
			if err := fkColumnPairError(con, col, refCol, !c.foreignKeyChecks); err != nil {
				return err
			}
		}
	}
	if tbl.Temporary {
		return nil
	}
	for _, ref := range c.referencingForeignKeysOf(oldDB.Name, oldName) {
		if ref.child == tbl {
			continue
		}
		for i, name := range ref.con.RefColumns {
			refCol := referenced(ref.con, name)
			if !redefined(refCol) || i >= len(ref.con.Columns) {
				continue
			}
			if col := ref.child.GetColumn(ref.con.Columns[i]); col != nil && !fkTypesCompatibleUnless(col, refCol, !c.foreignKeyChecks) {
				return errFKIncompatibleColumns(col.Name, refCol.Name, ref.con.Name)
			}
		}
	}
	return nil
}

// alterChangesEngineUnderForeignKey refuses moving a table that has a foreign
// key, or that one references, to an engine without them (3776), whatever
// foreign_key_checks says (mysql:8.0.46).
func (c *Catalog) alterChangesEngineUnderForeignKey(tbl *Table, commands []*nodes.AlterTableCmd) error {
	if !isInnoDBEngine(tbl.Engine) || isInnoDBEngine(alterTargetEngine(tbl, commands)) {
		return nil
	}
	participates := len(c.referencingForeignKeys(tbl)) > 0
	for _, con := range tbl.Constraints {
		if con.Type == ConForeignKey {
			participates = true
		}
	}
	if participates {
		return &Error{Code: 3776, SQLState: "HY000", Message: "Cannot change table's storage engine because the table participates in a foreign key constraint."}
	}
	return nil
}

// alterCharsetCollationPair refuses table options that name a character set
// and a collation of another one (1253): ALTER TABLE t CHARACTER SET = latin1
// COLLATE = utf8mb4_bin (mysql:8.0.46), as CREATE TABLE refuses them.
func alterCharsetCollationPair(commands []*nodes.AlterTableCmd) error {
	var charset, collation string
	for _, cmd := range commands {
		if cmd == nil || cmd.Type != nodes.ATTableOption || cmd.Option == nil {
			continue
		}
		switch toLower(cmd.Option.Name) {
		case "charset", "character set", "default charset", "default character set":
			charset = cmd.Option.Value
		case "collate", "default collate":
			collation = cmd.Option.Value
		}
	}
	if charset != "" && collation != "" && !strings.EqualFold(charset, "DEFAULT") && !charsetMatchesCollation(charset, collation) {
		return errCollationCharsetMismatch(collation, charset)
	}
	return nil
}

// alterTableOption applies a table option (ENGINE, CHARSET, etc.).
func (c *Catalog) alterTableOption(tbl *Table, cmd *nodes.AlterTableCmd) error {
	opt := cmd.Option
	if opt == nil {
		return nil
	}

	switch toLower(opt.Name) {
	case "engine":
		// `ENGINE = 'DEFAULT'` names the server's configured default engine,
		// which is the catalog's empty engine, and MySQL switches the table to
		// it: a MyISAM table reads back InnoDB (measured on mysql:8.0.46). A
		// name the server substitutes leaves the table's engine as it was.
		tbl.Engine = alterEngineName(tbl, opt.Value)
		// The partitions are rebuilt in the new engine too; a partition that
		// records its engine records the new one.
		if tbl.Partitioning != nil {
			for _, pd := range tbl.Partitioning.Partitions {
				if pd == nil {
					continue
				}
				if pd.Engine != "" {
					pd.Engine = tbl.Engine
				}
				for _, spd := range pd.SubPartitions {
					if spd != nil && spd.Engine != "" {
						spd.Engine = tbl.Engine
					}
				}
			}
		}
	case "charset", "character set", "default charset", "default character set":
		tbl.Charset = normalizeCharsetName(opt.Value)
		// Update collation to the default for this charset.
		if defColl, ok := defaultCollationForCharset[toLower(tbl.Charset)]; ok {
			tbl.Collation = defColl
		}
		pinInheritedColumnCharsets(tbl)
	case "collate", "default collate":
		tbl.Collation = opt.Value
		pinInheritedColumnCharsets(tbl)
	case "comment":
		tbl.Comment = opt.Value
	case "auto_increment":
		fmt.Sscanf(opt.Value, "%d", &tbl.AutoIncrement)
	case "row_format":
		tbl.RowFormat = opt.Value
	case "key_block_size":
		fmt.Sscanf(opt.Value, "%d", &tbl.KeyBlockSize)
	case "compression":
		tbl.Compression = opt.Value
	case "encryption":
		if !strings.EqualFold(opt.Value, "Y") && !strings.EqualFold(opt.Value, "N") {
			return errInvalidEncryptionOption()
		}
		tbl.Encryption = opt.Value
	case "stats_persistent":
		tbl.StatsPersistent = opt.Value
	case "stats_auto_recalc":
		tbl.StatsAutoRecalc = opt.Value
	case "stats_sample_pages":
		tbl.StatsSamplePages = opt.Value
	case "min_rows":
		tbl.MinRows = opt.Value
	case "max_rows":
		tbl.MaxRows = storedMaxRows(opt.Value)
	case "avg_row_length":
		tbl.AvgRowLength = opt.Value
	case "tablespace":
		tbl.Tablespace = opt.Value
	case "pack_keys":
		tbl.PackKeys = opt.Value
	case "checksum", "table_checksum":
		tbl.Checksum = normalizedChecksum(opt.Value)
	case "delay_key_write":
		tbl.DelayKeyWrite = opt.Value
	case "secondary_engine":
		if strings.EqualFold(opt.Value, "NULL") {
			tbl.SecondaryEngine = ""
		} else {
			tbl.SecondaryEngine = opt.Value
		}
	}
	return nil
}

// alterColumnDefault sets or drops the default on an existing column.
func (c *Catalog) alterColumnDefault(tbl *Table, cmd *nodes.AlterTableCmd) error {
	colKey := toLower(cmd.Name)
	idx, exists := tbl.colByName[colKey]
	if !exists {
		return errNoSuchColumn(cmd.Name, tbl.Name)
	}

	col := tbl.Columns[idx]
	// A generated column takes no default (1221); dropping the one it does
	// not have is no error (mysql:8.0.46).
	if cmd.DefaultExpr != nil && col.Generated != nil {
		return &Error{Code: 1221, SQLState: "HY000", Message: "Incorrect usage of DEFAULT and generated column"}
	}
	if cmd.DefaultExpr != nil {
		if err := validateDefaultExprFuncs(cmd.DefaultExpr, col.Name, c.isIgnoreSpaceSQLMode()); err != nil {
			return err
		}
		if err := validateDefaultExprForExistingColumn(col, cmd.DefaultExpr); err != nil {
			return err
		}
		if err := c.validateColumnLiteralDefault(col, cmd.DefaultExpr); err != nil {
			return err
		}
		c.setColumnDefaultFromExpr(col, cmd.DefaultExpr)
		c.normalizeColumnStoredDefault(col, cmd.DefaultExpr, c.isStrictSQLMode(), c.isTimeTruncateFractionalSQLMode())
	} else {
		// DROP DEFAULT — MySQL shows no default at all (not even DEFAULT NULL).
		col.Default = nil
		col.DefaultTimestampUTC = nil
		col.DefaultKind = ColumnDefaultNone
		col.DefaultIsExpr = false
		col.DefaultExprNode = nil
		col.DefaultDropped = true
	}
	return nil
}

// alterColumnVisibility toggles the INVISIBLE flag on a column. Whether the
// statement leaves a visible column is judged over the whole ALTER, once every
// command has run: `ALTER COLUMN a SET INVISIBLE, ADD COLUMN b INT` is a table
// MySQL takes (mysql:8.0.46).
func (c *Catalog) alterColumnVisibility(tbl *Table, cmd *nodes.AlterTableCmd, invisible bool) error {
	colKey := toLower(cmd.Name)
	idx, exists := tbl.colByName[colKey]
	if !exists {
		return errNoSuchColumn(cmd.Name, tbl.Name)
	}
	tbl.Columns[idx].Invisible = invisible
	return nil
}

// alterIndexVisibility toggles the Visible flag on an index.
func (c *Catalog) alterIndexVisibility(tbl *Table, cmd *nodes.AlterTableCmd, visible bool) error {
	key := toLower(cmd.Name)
	for _, idx := range tbl.Indexes {
		if toLower(idx.Name) == key {
			if idx.Primary && !visible {
				return &Error{Code: 3522, SQLState: "HY000", Message: "A primary key index cannot be invisible"}
			}
			idx.Visible = visible
			return nil
		}
	}
	return errKeyDoesNotExist(cmd.Name, tbl.Name)
}

// insertColumn inserts col into tbl at the position specified by first/after.
// If neither first nor after is set, appends at end. Always rebuilds the column index.
func insertColumn(tbl *Table, col *Column, first bool, after string) error {
	if first {
		tbl.Columns = append([]*Column{col}, tbl.Columns...)
	} else if after != "" {
		afterIdx, ok := tbl.colByName[toLower(after)]
		if !ok {
			return errNoSuchColumn(after, tbl.Name)
		}
		pos := afterIdx + 1
		tbl.Columns = append(tbl.Columns, nil)
		copy(tbl.Columns[pos+1:], tbl.Columns[pos:])
		tbl.Columns[pos] = col
	} else {
		tbl.Columns = append(tbl.Columns, col)
	}
	rebuildColIndex(tbl)
	return nil
}

// rebuildColIndex rebuilds tbl.colByName and updates Position fields.
func rebuildColIndex(tbl *Table) {
	tbl.colByName = make(map[string]int, len(tbl.Columns))
	for i, col := range tbl.Columns {
		col.Position = i + 1
		tbl.colByName[toLower(col.Name)] = i
	}
}

// buildColumnFromDef builds a catalog Column from an AST ColumnDef.
func (c *Catalog) buildColumnFromDef(tbl *Table, colDef *nodes.ColumnDef) *Column {
	col := &Column{
		Name:     colDef.Name,
		Nullable: true,
	}

	// Type info.
	if colDef.TypeName != nil {
		col.DataType = normalizedColumnDataType(colDef.TypeName)
		col.ColumnType = formatColumnType(colDef.TypeName)
		// SERIAL is BIGINT UNSIGNED NOT NULL AUTO_INCREMENT, as it is on the
		// CREATE TABLE path; addSingleColumn and alterReplaceColumn both add
		// its unique key. An explicit NULL
		// modifier stays: mysql:8.0.46 stores `ADD a SERIAL NULL` as a
		// nullable auto_increment column (IS_NULLABLE YES), unlike
		// `INT NULL AUTO_INCREMENT`.
		if strings.EqualFold(colDef.TypeName.Name, "serial") {
			col.DataType = "bigint"
			col.ColumnType = "bigint unsigned"
			col.AutoIncrement = true
			col.Nullable = false
		}
		if isNationalStringType(colDef.TypeName.Name) {
			col.Charset = "utf8mb3"
		}
		if colDef.TypeName.Charset != "" {
			col.Charset = normalizeCharsetName(colDef.TypeName.Charset)
			col.CharsetExplicit = true
		}
		if colDef.TypeName.Collate != "" {
			col.Collation = colDef.TypeName.Collate
			col.CollationExplicit = true
			if col.Charset == "" {
				col.Charset = normalizeCharsetName(charsetForCollation(col.Collation))
			}
		}
		// A string type with CHARACTER SET binary is the binary type: MySQL
		// stores `ADD a CHAR BYTE` and `ADD a CHAR COLLATE BINARY` as
		// `a` binary(1), measured on mysql:8.0.46.
		if strings.EqualFold(col.Charset, "binary") && isStringType(col.DataType) && !isEnumSetType(col.DataType) {
			col = convertToBinaryType(col, colDef.TypeName)
		}
	}

	// Default charset/collation for string types.
	if isStringType(col.DataType) {
		if col.Charset == "" {
			col.Charset = tbl.Charset
		}
		if col.Collation == "" {
			// If column charset differs from table charset, use the default
			// collation for the column's charset, not the table's collation.
			if !strings.EqualFold(col.Charset, tbl.Charset) {
				if dc, ok := defaultCollationForCharset[toLower(col.Charset)]; ok {
					col.Collation = dc
				}
			} else {
				col.Collation = tbl.Collation
			}
		}
		applyBinaryModifierCollation(col, colDef.TypeName)
	}

	// Top-level column properties.
	if colDef.AutoIncrement {
		col.AutoIncrement = true
		col.Nullable = false
	}
	if colDef.Comment != "" {
		col.Comment = colDef.Comment
	}
	// SRID, copied by PRESENCE (HasSRID) so an explicit `SRID 0` on an ALTER ADD/MODIFY
	// COLUMN is preserved and distinct from a no-SRID column (mirrors tablecmds.go).
	if colDef.TypeName != nil && colDef.TypeName.HasSRID {
		col.SRID = colDef.TypeName.SRID
		col.HasSRID = true
	}
	if colDef.DefaultValue != nil {
		c.setColumnDefaultFromExpr(col, colDef.DefaultValue)
	}
	if colDef.OnUpdate != nil {
		setColumnOnUpdateFromExpr(col, colDef.OnUpdate)
	}
	if colDef.Generated != nil {
		// Generated expressions are stored by the engine in resolver-rewritten
		// form — TIMESTAMPADD/DATE_ADD fold to interval arithmetic, NOT folds
		// to inverted comparisons — identical to view bodies (oracle 8.0.32:
		// AS (TIMESTAMPADD(HOUR,1,a)) stores as ((`a` + interval 1 hour)),
		// AS (NOT a) as ((0 = `a`))). Apply the same rewrite pass before
		// rendering so user-declared SDL canonicalizes to the stored form.
		col.Generated = &GeneratedColumnInfo{
			Expr:   nodeToSQLGenerated(deparse.RewriteExpr(colDef.Generated.Expr), tbl.Charset),
			Stored: colDef.Generated.Stored,
		}
	}

	// Process column-level constraints (non-index-producing ones).
	for _, cc := range colDef.Constraints {
		switch cc.Type {
		case nodes.ColConstrNotNull:
			col.Nullable = false
			col.NullExplicit = true
		case nodes.ColConstrNull:
			col.Nullable = true
			col.NullExplicit = true
		case nodes.ColConstrDefault:
			if cc.Expr != nil {
				c.setColumnDefaultFromExpr(col, cc.Expr)
			}
		case nodes.ColConstrAutoIncrement:
			col.AutoIncrement = true
			col.Nullable = false
		case nodes.ColConstrVisible:
			col.Invisible = false
		case nodes.ColConstrInvisible:
			col.Invisible = true
		case nodes.ColConstrNotSecondary:
			col.NotSecondary = true
		case nodes.ColConstrCollate:
			collName := cc.Name
			if collName == "" && cc.Expr != nil {
				if s, ok := cc.Expr.(*nodes.StringLit); ok {
					collName = s.Value
				}
			}
			if collName != "" {
				col.Collation = collName
				col.CollationExplicit = true
				if !col.CharsetExplicit {
					if cs := charsetForCollation(collName); cs != "" {
						col.Charset = normalizeCharsetName(cs)
					}
				}
				if strings.EqualFold(col.Charset, "binary") && isStringType(col.DataType) && !isEnumSetType(col.DataType) && colDef.TypeName != nil {
					col = convertToBinaryType(col, colDef.TypeName)
				}
			}
		}
	}

	return col
}

func tableHasOtherAutoIncrementColumn(tbl *Table, exceptName string) bool {
	exceptKey := toLower(exceptName)
	for _, col := range tbl.Columns {
		if col.AutoIncrement && (exceptKey == "" || toLower(col.Name) != exceptKey) {
			return true
		}
	}
	return false
}

func validateDefaultExprForExistingColumn(col *Column, expr nodes.ExprNode) error {
	if isNullDefault(expr) && !col.Nullable {
		return errInvalidDefault(col.Name)
	}
	if isLiteralDefaultForbiddenType(col.DataType) && isLiteralDefault(expr) {
		return &Error{Code: 1101, SQLState: "42000", Message: fmtCantHaveDefault(col.Name)}
	}
	return validateTemporalExprForColumn(col.Name, col.DataType, columnTemporalFSP(col), expr, true)
}

func columnTemporalFSP(col *Column) int {
	if col == nil || (col.DataType != "datetime" && col.DataType != "timestamp" && col.DataType != "time") {
		return 0
	}
	open := strings.IndexByte(col.ColumnType, '(')
	close := strings.IndexByte(col.ColumnType, ')')
	if open < 0 || close <= open+1 {
		return 0
	}
	n := 0
	for _, ch := range col.ColumnType[open+1 : close] {
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}
	return n
}

// updateColumnRefsInIndexes updates index and constraint column references
// when a column is renamed.
func updateColumnRefsInIndexes(tbl *Table, oldName, newName string) {
	oldKey := toLower(oldName)
	for _, idx := range tbl.Indexes {
		for _, ic := range idx.Columns {
			if toLower(ic.Name) == oldKey {
				ic.Name = newName
			}
		}
	}
	for _, con := range tbl.Constraints {
		for i, col := range con.Columns {
			if toLower(col) == oldKey {
				con.Columns[i] = newName
			}
		}
	}
	renamePartitionKeyColumn(tbl, oldName, newName)
}

// alterCheckEnforced toggles the ENFORCED / NOT ENFORCED flag on a CHECK constraint.
func (c *Catalog) alterCheckEnforced(tbl *Table, cmd *nodes.AlterTableCmd) error {
	key := toLower(cmd.Name)
	var nonCheck *Constraint
	for _, con := range tbl.Constraints {
		if toLower(con.Name) == key {
			if con.Type == ConCheck {
				con.NotEnforced = (cmd.NewName == "NOT ENFORCED")
				return nil
			}
			nonCheck = con
		}
	}
	// ALTER CHECK reports a missing check constraint (3821); ALTER CONSTRAINT
	// reports 3941 when a non-CHECK constraint of that name exists on the table
	// and 3940 when no constraint of that name exists (measured on mysql:8.0.46).
	if cmd.ConstraintKeyword == nodes.ConstraintKeywordCheck {
		return errCheckConstraintNotFound(cmd.Name)
	}
	if nonCheck != nil {
		return errAlterConstraintNotSupported(cmd.Name)
	}
	return errConstraintDoesNotExist(cmd.Name)
}

// alterConvertCharset handles CONVERT TO CHARACTER SET charset [COLLATE collation].
// This changes the table's default charset/collation AND converts all existing
// string columns to the new charset/collation.
func (c *Catalog) alterConvertCharset(tbl *Table, cmd *nodes.AlterTableCmd) error {
	var charset, collation string
	if strings.EqualFold(cmd.Name, "DEFAULT") {
		if tbl.Database != nil && tbl.Database.Charset != "" {
			charset = normalizeCharsetName(tbl.Database.Charset)
		} else {
			charset = c.defaultCharset
		}
		if cmd.NewName != "" {
			collation = cmd.NewName
			if !charsetMatchesCollation(charset, collation) {
				return errCollationCharsetMismatch(collation, charset)
			}
		} else if tbl.Database != nil && tbl.Database.Collation != "" {
			collation = tbl.Database.Collation
		} else if defColl, ok := defaultCollationForCharset[toLower(charset)]; ok {
			collation = defColl
		}
	} else {
		charset = normalizeCharsetName(cmd.Name)
		if _, known := defaultCollationForCharset[charset]; !known {
			return errUnknownCharacterSet(cmd.Name)
		}
		collation = cmd.NewName
		if collation != "" {
			if !charsetMatchesCollation(charset, collation) {
				return errCollationCharsetMismatch(collation, charset)
			}
		} else if defColl, ok := defaultCollationForCharset[toLower(charset)]; ok {
			collation = defColl
		}
	}

	if c.isStrictSQLMode() && !strings.EqualFold(charset, "binary") {
		for _, col := range tbl.Columns {
			if col != nil && isEnumSetType(col.DataType) {
				members := enumMembersFromColumnType(col.ColumnType)
				if err := validateEnumSetDuplicates(col.Name, col.DataType, collation, charset, members, true); err != nil {
					return err
				}
			}
		}
	}

	tbl.Charset = charset
	tbl.Collation = collation

	// Convert all string-type columns to the new charset/collation.
	targetMB := charsetMaxBytes(charset)
	for _, col := range tbl.Columns {
		// CHARACTER SET binary makes a character column its binary type:
		// mysql:8.0.46 converts CHAR(10), VARCHAR(20) and TEXT to BINARY(10),
		// VARBINARY(20) and BLOB, and leaves ENUM and SET as they are.
		if strings.EqualFold(charset, "binary") && isStringType(col.DataType) && !isEnumSetType(col.DataType) {
			convertToBinaryType(col, &nodes.DataType{Length: columnTypeLength(col.ColumnType)})
			col.CharsetExplicit = false
			col.CollationExplicit = false
			continue
		}
		if isStringType(col.DataType) {
			if !strings.EqualFold(col.Charset, "binary") && charsetMaxBytes(col.Charset) < targetMB {
				switch strings.ToLower(col.DataType) {
				case "tinytext":
					col.DataType = "text"
					col.ColumnType = "text"
				case "text":
					col.DataType = "mediumtext"
					col.ColumnType = "mediumtext"
				case "mediumtext":
					col.DataType = "longtext"
					col.ColumnType = "longtext"
				}
			}
			col.Charset = charset
			col.Collation = collation
			col.CharsetExplicit = false
			col.CollationExplicit = false
		}
	}

	return nil
}

// Ensure strings import is used (for toLower references via strings package).
var _ = strings.ToLower

// alterAddPartition adds partition definitions to a partitioned table.
func (c *Catalog) alterAddPartition(tbl *Table, cmd *nodes.AlterTableCmd, targetEngine string) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonPartitioned()
	}
	if isRangeOrListPartitioning(tbl.Partitioning) {
		if len(cmd.PartitionDefs) == 0 {
			return errPartitionsMustBeDefined(strings.HasPrefix(tbl.Partitioning.Type, "LIST"))
		}
		// MySQL checks that each RANGE/LIST partition definition provides
		// VALUES LESS THAN / VALUES IN (1479) ahead of tablespace checks (3510).
		for _, pd := range cmd.PartitionDefs {
			if pd != nil && pd.Values == nil {
				return errPartitionRequiresValues(tbl.Partitioning.Type)
			}
		}
	}
	if err := checkPartitionDefsKind(tbl.Partitioning, cmd.PartitionDefs); err != nil {
		return err
	}
	if err := c.validatePartitionTablespaces(tbl.Name, tbl.Temporary, targetEngine, cmd.PartitionDefs); err != nil {
		return err
	}
	// A HASH or KEY table lists its partitions by name once one was named
	// (NumParts 0) and counts them otherwise. Naming one it adds lists them
	// all, and partitions added by number to a named list are named after
	// their position: ADD PARTITION (PARTITION x) on PARTITIONS 3 stores p0,
	// p1, p2 and x, and ADD PARTITION PARTITIONS 2 on a and d stores a, d, p2
	// and p3 (mysql:8.0.46).
	named := isHashOrKeyPartitioning(tbl.Partitioning) && tbl.Partitioning.NumParts == 0 && len(tbl.Partitioning.Partitions) > 0
	if cmd.Number > 0 && len(cmd.PartitionDefs) == 0 {
		start := len(tbl.Partitioning.Partitions)
		if start == 0 {
			start = tbl.Partitioning.NumParts
		}
		for i := 0; i < cmd.Number; i++ {
			tbl.Partitioning.Partitions = append(tbl.Partitioning.Partitions, &PartitionDefInfo{
				Name: fmt.Sprintf("p%d", start+i),
			})
		}
		tbl.Partitioning.NumParts = len(tbl.Partitioning.Partitions)
		if named {
			tbl.Partitioning.NumParts = 0
		}
		return nil
	}
	existingNames := make(map[string]bool, len(tbl.Partitioning.Partitions))
	for _, pd := range tbl.Partitioning.Partitions {
		if pd != nil && pd.Name != "" {
			existingNames[toLower(pd.Name)] = true
		}
	}
	for _, pd := range cmd.PartitionDefs {
		if pd != nil && pd.Name != "" {
			key := toLower(pd.Name)
			if existingNames[key] {
				return errSameNamePartition(pd.Name)
			}
			existingNames[key] = true
		}
	}
	for _, pd := range cmd.PartitionDefs {
		pdi := &PartitionDefInfo{
			Name: pd.Name,
		}
		if pd.Values != nil {
			pdi.ValueExpr = partitionValueToString(pd.Values, partitionTypeFromString(tbl.Partitioning.Type))
		}
		for _, opt := range pd.Options {
			switch toLower(opt.Name) {
			// STORAGE ENGINE is the other spelling of ENGINE, and names the
			// same engine.
			case "engine", "storage engine":
				pdi.Engine = storedEngineName(opt.Value)
			case "tablespace":
				pdi.Tablespace = opt.Value
			case "comment":
				pdi.Comment = opt.Value
			}
		}
		for _, spd := range pd.SubPartitions {
			spdi := &SubPartitionDefInfo{
				Name:       spd.Name,
				Engine:     pdi.Engine,
				Tablespace: pdi.Tablespace,
				Comment:    pdi.Comment,
			}
			for _, opt := range spd.Options {
				switch toLower(opt.Name) {
				case "engine", "storage engine":
					spdi.Engine = storedEngineName(opt.Value)
				case "tablespace":
					spdi.Tablespace = opt.Value
				case "comment":
					spdi.Comment = opt.Value
				}
			}
			pdi.SubPartitions = append(pdi.SubPartitions, spdi)
		}
		tbl.Partitioning.Partitions = append(tbl.Partitioning.Partitions, pdi)
	}
	if len(cmd.PartitionDefs) > 0 {
		tbl.Partitioning.NumParts = len(tbl.Partitioning.Partitions)
		if isHashOrKeyPartitioning(tbl.Partitioning) {
			tbl.Partitioning.NumParts = 0
		}
	}
	return checkPartitionBounds(tbl, tbl.Partitioning)
}

// checkPartitionDefsKind holds the definitions ADD or REORGANIZE PARTITION
// writes to the VALUES clause of the table's method (1480).
func checkPartitionDefsKind(pi *PartitionInfo, defs []*nodes.PartitionDef) error {
	for _, pd := range defs {
		if pd == nil {
			continue
		}
		if err := checkPartitionValuesKind(partitionTypeFromString(pi.Type), len(pi.Columns), pd.Values); err != nil {
			return err
		}
	}
	return nil
}

// alterDropPartition drops named partitions from a partitioned table.
func (c *Catalog) alterDropPartition(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonPartitioned()
	}
	if isHashOrKeyPartitioning(tbl.Partitioning) {
		return errDropOnlyRangeList()
	}
	// MySQL counts every name listed in DROP PARTITION against the table's
	// partition count and answers 1508 when the count would drop all partitions
	// (including duplicates like `DROP PARTITION p1, p1` on a 2-partition table).
	if len(tbl.Partitioning.Partitions) > 0 && len(cmd.PartitionNames) >= len(tbl.Partitioning.Partitions) {
		return errDropLastPartition()
	}
	if err := checkPartitionNamesKnown(tbl.Partitioning, cmd.PartitionNames, "DROP"); err != nil {
		return err
	}
	dropSet := make(map[string]bool)
	for _, name := range cmd.PartitionNames {
		dropSet[toLower(name)] = true
	}
	var remaining []*PartitionDefInfo
	for _, pd := range tbl.Partitioning.Partitions {
		if !dropSet[toLower(pd.Name)] {
			remaining = append(remaining, pd)
		}
	}
	if len(tbl.Partitioning.Partitions) > 0 && len(remaining) == 0 {
		return errDropLastPartition()
	}
	tbl.Partitioning.Partitions = remaining
	return nil
}

// alterTruncatePartition truncates named partitions (no-op for metadata catalog).
func (c *Catalog) alterTruncatePartition(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonPartitioned()
	}
	dbName := ""
	if tbl.Database != nil {
		dbName = tbl.Database.Name
	}
	if tbl.TablespaceDiscarded {
		return errTablespaceDiscarded(dbName, tbl.Name)
	}
	targetAll := len(cmd.PartitionNames) == 0 || (len(cmd.PartitionNames) == 1 && strings.EqualFold(cmd.PartitionNames[0], "ALL"))
	if name := firstUnknownPartition(tbl.Partitioning, cmd.PartitionNames); !targetAll && !cmd.AllPartitions && name != "" {
		return errUnknownPartition(name, tbl.Name)
	}
	if targetAll {
		if tableHasDiscardedTablespace(tbl) {
			return errTablespaceDiscarded(dbName, tbl.Name)
		}
		return nil
	}
	for _, name := range cmd.PartitionNames {
		for _, pd := range tbl.Partitioning.Partitions {
			if pd != nil && strings.EqualFold(pd.Name, name) && pd.Discarded {
				return errTablespaceDiscarded(dbName, tbl.Name)
			}
		}
	}
	return nil
}

// alterCoalescePartition reduces the number of partitions for HASH/KEY partitioned tables.
func (c *Catalog) alterCoalescePartition(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonPartitioned()
	}
	if !isHashOrKeyPartitioning(tbl.Partitioning) {
		return errCoalesceOnlyOnHashPartition()
	}
	if cmd.Number == 0 {
		return errCoalesceNone()
	}
	// Determine current partition count.
	currentCount := len(tbl.Partitioning.Partitions)
	if currentCount == 0 {
		currentCount = tbl.Partitioning.NumParts
	}
	if cmd.Number >= currentCount {
		return errDropLastPartition()
	}
	newCount := currentCount - cmd.Number
	if newCount < 1 {
		newCount = 1
	}
	named := tbl.Partitioning.NumParts == 0
	if len(tbl.Partitioning.Partitions) > 0 {
		tbl.Partitioning.Partitions = tbl.Partitioning.Partitions[:newCount]
	}
	if !named {
		tbl.Partitioning.NumParts = newCount
	}
	return nil
}

// alterReorganizePartition reorganizes partitions into new definitions.
func (c *Catalog) alterReorganizePartition(tbl *Table, cmd *nodes.AlterTableCmd, targetEngine string) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonPartitioned()
	}
	if len(cmd.PartitionNames) == 0 && len(cmd.PartitionDefs) == 0 && !isHashOrKeyPartitioning(tbl.Partitioning) {
		return errReorgNoParam()
	}
	// REORGANIZE PARTITION with no names rebuilds a HASH or KEY table into its
	// first partition: PARTITIONS 4 is stored as PARTITIONS 1, and partitions
	// a, b and c as a alone (mysql:8.0.46).
	if len(cmd.PartitionNames) == 0 && len(cmd.PartitionDefs) == 0 {
		if len(tbl.Partitioning.Partitions) > 0 {
			tbl.Partitioning.Partitions = tbl.Partitioning.Partitions[:1]
		}
		if tbl.Partitioning.NumParts > 0 {
			tbl.Partitioning.NumParts = 1
		}
		return nil
	}
	if isRangeOrListPartitioning(tbl.Partitioning) {
		for _, pd := range cmd.PartitionDefs {
			if pd != nil && pd.Values == nil {
				return errPartitionRequiresValues(tbl.Partitioning.Type)
			}
		}
	}
	if err := checkPartitionDefsKind(tbl.Partitioning, cmd.PartitionDefs); err != nil {
		return err
	}
	if err := checkPartitionNamesKnown(tbl.Partitioning, cmd.PartitionNames, "REORGANIZE"); err != nil {
		return err
	}
	// The partitions of a HASH or KEY table are reorganized into as many
	// (1510), and those of a RANGE or LIST table must stand next to each other
	// (1519).
	if isHashOrKeyPartitioning(tbl.Partitioning) && len(cmd.PartitionDefs) != len(cmd.PartitionNames) {
		return errReorganizeChangesCount()
	}
	first, last := reorganizedSpan(tbl.Partitioning, cmd.PartitionNames)
	if isRangeOrListPartitioning(tbl.Partitioning) && last-first+1 != len(cmd.PartitionNames) {
		return errReorganizeNotConsecutive()
	}
	if err := c.validatePartitionTablespaces(tbl.Name, tbl.Temporary, targetEngine, cmd.PartitionDefs); err != nil {
		return err
	}
	var oldBound string
	if last >= 0 {
		oldBound = tbl.Partitioning.Partitions[last].ValueExpr
	}
	extendsLast := last == len(tbl.Partitioning.Partitions)-1
	// Remove the old partitions.
	dropSet := make(map[string]bool)
	for _, name := range cmd.PartitionNames {
		dropSet[toLower(name)] = true
	}
	var remaining []*PartitionDefInfo
	insertPos := -1
	for i, pd := range tbl.Partitioning.Partitions {
		if dropSet[toLower(pd.Name)] {
			if insertPos < 0 {
				insertPos = i
			}
			continue
		}
		remaining = append(remaining, pd)
	}
	if insertPos < 0 {
		insertPos = len(remaining)
	}
	existingNames := make(map[string]bool, len(remaining))
	for _, pd := range remaining {
		if pd != nil && pd.Name != "" {
			existingNames[toLower(pd.Name)] = true
		}
	}
	for _, pd := range cmd.PartitionDefs {
		if pd != nil && pd.Name != "" {
			key := toLower(pd.Name)
			if existingNames[key] {
				return errSameNamePartition(pd.Name)
			}
			existingNames[key] = true
		}
	}

	// Build new partitions.
	var newParts []*PartitionDefInfo
	for _, pd := range cmd.PartitionDefs {
		pdi := &PartitionDefInfo{
			Name: pd.Name,
		}
		if pd.Values != nil {
			pdi.ValueExpr = partitionValueToString(pd.Values, partitionTypeFromString(tbl.Partitioning.Type))
		}
		for _, opt := range pd.Options {
			switch toLower(opt.Name) {
			// STORAGE ENGINE is the other spelling of ENGINE, and names the
			// same engine.
			case "engine", "storage engine":
				pdi.Engine = storedEngineName(opt.Value)
			case "tablespace":
				pdi.Tablespace = opt.Value
			case "comment":
				pdi.Comment = opt.Value
			}
		}
		for _, spd := range pd.SubPartitions {
			spdi := &SubPartitionDefInfo{
				Name:       spd.Name,
				Engine:     pdi.Engine,
				Tablespace: pdi.Tablespace,
				Comment:    pdi.Comment,
			}
			for _, opt := range spd.Options {
				switch toLower(opt.Name) {
				case "engine", "storage engine":
					spdi.Engine = storedEngineName(opt.Value)
				case "tablespace":
					spdi.Tablespace = opt.Value
				case "comment":
					spdi.Comment = opt.Value
				}
			}
			pdi.SubPartitions = append(pdi.SubPartitions, spdi)
		}
		newParts = append(newParts, pdi)
	}

	// Insert new partitions at the position of the first removed partition.
	result := make([]*PartitionDefInfo, 0, len(remaining)+len(newParts))
	for i, pd := range remaining {
		if i == insertPos {
			result = append(result, newParts...)
		}
		result = append(result, pd)
	}
	if insertPos >= len(remaining) {
		result = append(result, newParts...)
	}
	tbl.Partitioning.Partitions = result
	if err := checkPartitionBounds(tbl, tbl.Partitioning); err != nil {
		return err
	}
	// The new RANGE partitions cover what the old ones did, up to the same
	// bound, or past it when they include the table's last partition (1520).
	if strings.HasPrefix(tbl.Partitioning.Type, "RANGE") && len(newParts) > 0 && oldBound != "" {
		order, known := rangeBoundOrder(tbl, tbl.Partitioning, newParts[len(newParts)-1].ValueExpr, oldBound)
		if known && (order < 0 || (order > 0 && !extendsLast)) {
			return errReorganizeRange()
		}
	}
	return nil
}

// reorganizedSpan returns the positions of the first and last partitions a
// REORGANIZE names, or -1 and -1 when it names none the table has.
func reorganizedSpan(pi *PartitionInfo, names []string) (first, last int) {
	first, last = -1, -1
	named := map[string]bool{}
	for _, name := range names {
		named[toLower(name)] = true
	}
	for i, pd := range pi.Partitions {
		if named[toLower(pd.Name)] {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	return first, last
}

// alterExchangePartition exchanges a partition with a non-partitioned table.
func (c *Catalog) alterExchangePartition(db *Database, tbl *Table, cmd *nodes.AlterTableCmd) error {
	// For DDL catalog purposes, exchange is primarily a data operation.
	// We just validate both tables exist. The exchange table is looked up before
	// the table being altered is judged: mysql:8.0.46 answers 1146 for
	// `ALTER TABLE a EXCHANGE PARTITION p0 WITH TABLE missing` on a table with no
	// partitions, and 1505 only when that table exists.
	var exchTbl *Table
	if cmd.ExchangeTable != nil {
		exchDB := db
		if cmd.ExchangeTable.Schema != "" {
			exchDB = c.GetDatabase(cmd.ExchangeTable.Schema)
			if exchDB == nil {
				return errNoSuchTable(cmd.ExchangeTable.Schema, cmd.ExchangeTable.Name)
			}
		}
		exchTbl = exchDB.GetTable(cmd.ExchangeTable.Name)
		if exchTbl == nil {
			return errNoSuchTable(exchDB.Name, cmd.ExchangeTable.Name)
		}
	}
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonPartitioned()
	}
	// The table a partition is exchanged with has none (1732), and the
	// partition is one the table has (1735).
	if exchTbl != nil && exchTbl.Partitioning != nil {
		return errExchangePartitioned(exchTbl.Name)
	}
	if name := firstUnknownPartition(tbl.Partitioning, []string{cmd.Name}); name != "" {
		return errUnknownPartition(name, tbl.Name)
	}
	return nil
}

// partitionTypeFromString converts a string partition type to AST PartitionType.
func partitionTypeFromString(t string) nodes.PartitionType {
	switch t {
	case "RANGE", "RANGE COLUMNS":
		return nodes.PartitionRange
	case "LIST", "LIST COLUMNS":
		return nodes.PartitionList
	case "HASH":
		return nodes.PartitionHash
	case "KEY":
		return nodes.PartitionKey
	default:
		return nodes.PartitionRange
	}
}

// generatedExprReferencesColumn checks if a generated column expression
// references a column by name. The expression uses backtick-quoted identifiers
// (e.g., `col_name`), so we search for the backtick-quoted form.
func generatedExprReferencesColumn(expr, colName string) bool {
	target := "`" + strings.ToLower(colName) + "`"
	return strings.Contains(strings.ToLower(expr), target)
}

// pinInheritedColumnCharsets makes a column's charset and collation its own
// once the table's default no longer gives them: ALTER TABLE ... DEFAULT
// CHARACTER SET or COLLATE changes no existing column, so a column that
// inherited utf8mb4 keeps it, and mysql:8.0.46 shows it with its own
// CHARACTER SET (and COLLATE) from then on.
func pinInheritedColumnCharsets(tbl *Table) {
	for _, col := range tbl.Columns {
		if col == nil || col.Charset == "" {
			continue
		}
		if !col.CharsetExplicit && !strings.EqualFold(col.Charset, tbl.Charset) {
			col.CharsetExplicit = true
		}
		if !col.CollationExplicit && col.Collation != "" && !strings.EqualFold(col.Collation, tbl.Collation) {
			col.CollationExplicit = true
		}
	}
}

// checkExprReadsColumn reports whether a stored CHECK expression names the
// column, outside its string literals: CHECK (b <> '`a`') reads b alone.
func checkExprReadsColumn(expr, colName string) bool {
	var b strings.Builder
	var quote byte
	for i := 0; i < len(expr); i++ {
		ch := expr[i]
		switch {
		case quote != 0:
			if ch == '\\' {
				i++
			} else if ch == quote {
				if i+1 < len(expr) && expr[i+1] == quote {
					i++
				} else {
					quote = 0
				}
			}
		case ch == '\'' || ch == '"':
			quote = ch
		default:
			b.WriteByte(ch)
		}
	}
	return generatedExprReferencesColumn(b.String(), colName)
}

// storedMaxRows is the MAX_ROWS MySQL keeps for value: the integer its
// leading digits spell, at most 4294967295. mysql:8.0.46 stores MAX_ROWS 1.5
// as 1 and MAX_ROWS 18446744073709551615 as 4294967295.
func storedMaxRows(value string) string {
	value = strings.TrimSpace(value)
	end := 0
	for end < len(value) && value[end] >= '0' && value[end] <= '9' {
		end++
	}
	if end == 0 {
		return value
	}
	n, err := strconv.ParseUint(value[:end], 10, 64)
	if err != nil || n > math.MaxUint32 {
		return strconv.FormatUint(math.MaxUint32, 10)
	}
	return strconv.FormatUint(n, 10)
}
