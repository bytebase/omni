package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
)

func (c *Catalog) alterTable(stmt *nodes.AlterTableStmt) error {
	if err := c.checkFieldDBs(stmt.FieldDBs); err != nil {
		return err
	}
	defer c.ignoreDescendingKeys(stmt.Table)()
	// Resolve database.
	dbName := ""
	if stmt.Table != nil {
		dbName = stmt.Table.Schema
	}
	tableName := stmt.Table.Name
	db, err := c.openDatabase(dbName, tableName)
	if err != nil {
		return err
	}
	key := toLower(tableName)
	// An ENGINE option naming an engine the pinned server does not ship is
	// 1286, answered before the table is looked up (measured on
	// mariadb:11.8.8: `ALTER TABLE a ENGINE zzz` on no table answers 1286,
	// not 1146).
	if err := validateAlteredStorageEngines(stmt.Commands); err != nil && !c.substitutesEngines() {
		return err
	}
	tbl := db.Tables[key]
	if tbl != nil {
		stmt = withoutAbsentIfExists(tbl, splitAddIfNotExists(tbl, stmt))
	}
	// A column too long for a VARCHAR (1074) is refused once the table is
	// found, before any command runs: mariadb:11.8.8 answers it ahead of a
	// duplicate column (1060) and of a sequence's fixed structure (4086).
	if seq := db.Sequences[key]; tbl != nil || seq != nil {
		charset := db.Charset
		if tbl != nil {
			charset = tbl.Charset
		}
		if err := c.checkOversizeVarchars(alteredColumnDefs(stmt.Commands), charset); err != nil {
			return err
		}
	}
	if tbl == nil {
		if seq := db.Sequences[key]; seq != nil {
			return c.alterSequenceTable(db, seq, key, stmt)
		}
		// A partition maintenance command is not an error on a missing table or
		// a view: OPTIMIZE, ANALYZE, CHECK and REPAIR PARTITION run and report
		// nothing (measured on mariadb:11.8.8), where REBUILD PARTITION and
		// REMOVE [FORCE] PARTITIONING answer 1146 / 1347.
		if onlyPartitionMaintenance(stmt.Commands) {
			return nil
		}
		if db.Views[key] != nil {
			// TRUNCATE PARTITION checks partitioning before table-vs-view,
			// answering 1505 even with IF EXISTS; every other ALTER TABLE on a
			// view answers 1347, IF EXISTS included (measured on mariadb:11.8.8).
			if len(stmt.Commands) == 1 && stmt.Commands[0] != nil && stmt.Commands[0].Type == nodes.ATTruncatePartition {
				return errPartitionMgmtOnNonpartitioned()
			}
			return errWrongObject(db.Name, tableName, "BASE TABLE")
		}
		// IF EXISTS makes a missing table a note (1146 as a warning). So does
		// DROP PARTITION IF EXISTS: alter_commands' action sets the statement's
		// one IF EXISTS flag (sql_yacc.yy, mariadb-11.8.8), and mariadb:11.8.8
		// runs `ALTER TABLE a DROP PARTITION IF EXISTS a` with no table a.
		if stmt.IfExists || dropsPartitionIfExists(stmt.Commands) {
			return nil
		}
		return errNoSuchTable(db.Name, tableName)
	}

	return c.alterTableKeepingOptions(db, tbl, key, stmt)
}

// alterTableKeepingOptions runs the ALTER and then drops PAGE_CHECKSUM unless the
// statement set it or only renamed the table, or the table is Aria's: MariaDB
// 11.8.8 keeps it through a RENAME and through nothing else that rewrites an
// InnoDB or MyISAM table, and Aria's handler carries it over.
func (c *Catalog) alterTableKeepingOptions(db *Database, tbl *Table, key string, stmt *nodes.AlterTableStmt) error {
	// A ROW_FORMAT FIXED or PAGE the statement writes is the engine's to take, and
	// InnoDB refuses it with 1478 — after the statement's other commands, which
	// answer first: `ROW_FORMAT FIXED, ADD KEY(a)` is 1072. MariaDB leaves the
	// table as it found it, so hold a copy to put back when the row format is what
	// the statement fails on.
	// A discarded tablespace leaves nothing to copy the table into, so the ALTERs
	// that need a copy of it are refused (1814) where the in-place ones run:
	// measured on mariadb:11.8.8 over a table whose tablespace was DISCARDed,
	// `ROW_FORMAT=COMPACT`, `ENGINE=MyISAM`, `MODIFY b BIGINT` and
	// `ALGORITHM=COPY, ADD d INT` answer 1814, and `ADD c INT`, `ADD INDEX i (b)`
	// and `RENAME TO u` run.
	if tbl.TablespaceDiscarded {
		if err := refuseCopyAlterOnDiscarded(tbl, stmt.Commands); err != nil {
			return err
		}
	}
	refusesRowFormat := c.session.InnodbStrict && writesFixedRowFormat(tbl, stmt.Commands)
	// MariaDB holds every table an ALTER leaves to the AUTO_INCREMENT rule
	// (1075), so the statement that can unkey the column needs a snapshot to put
	// the table back with when it fails. See validateAutoIncrementKeyed.
	checksAutoIncrement := needsAutoIncrementCheck(tbl, stmt.Commands)
	if err := c.alterMovesForeignKeyTable(tbl, stmt.Commands); err != nil {
		return err
	}
	// A table in a foreign key has its keys' columns judged on the table the
	// statement leaves (checkForeignKeyColumnChanges), and the foreign keys
	// that reference it follow its new name and the columns it renamed once
	// nothing can undo the statement (retargetReferences).
	origDB, origName := db, tbl.Name
	inForeignKey := len(c.referencingForeignKeys(tbl)) > 0 || tableHasForeignKey(tbl)
	beforeColumns := snapshotColumns(tbl)
	existing := make(map[*Constraint]bool, len(tbl.Constraints))
	for _, con := range tbl.Constraints {
		existing[con] = true
	}
	renames := alterColumnRenames(stmt.Commands)
	changesColumns, addsCheck := false, false
	for _, cmd := range stmt.Commands {
		if cmd != nil && isColumnMutation(cmd) {
			changesColumns = true
		}
		if cmd != nil && cmd.Type == nodes.ATAddConstraint && cmd.Constraint != nil && cmd.Constraint.Type == nodes.ConstrCheck {
			addsCheck = true
		}
	}
	columnsBefore := make(map[*Column]bool, len(tbl.Columns))
	for _, col := range tbl.Columns {
		columnsBefore[col] = true
	}
	// The ALGORITHM a statement names is judged on the operations it runs over
	// the table it began with, after everything else (alter_algorithm.go).
	algorithm := alterAlgorithm(stmt.Commands)
	var algoLimits []algoLimit
	copies := c.alterCopies(tbl, stmt.Commands)
	var lockErr error
	if isInnoDB(tbl.Engine) {
		lockErr = lockRefusal(stmt.Commands, algorithm)
	}
	if algorithm != "" && isInnoDB(tbl.Engine) {
		algoLimits = alterAlgorithmLimits(tbl, stmt.Commands, c.foreignKeyChecks)
	}
	hadCheckNameTwice := checkCheckNamesUnique(tbl) != nil
	var snapshot Table
	hasCheck := slices.ContainsFunc(tbl.Constraints, func(con *Constraint) bool { return con.Type == ConCheck })
	if hasCheck || refusesRowFormat || checksAutoIncrement || inForeignKey || changesColumns || addsCheck || len(algoLimits) > 0 || lockErr != nil {
		snapshot = cloneTable(tbl)
	}
	if err := c.alterTableRun(db, tbl, key, stmt); err != nil {
		return err
	}
	if err := cmp.Or(checkAlgorithm(algorithm, algoLimits), lockErr); err != nil {
		undoAlter(db, key, tbl, snapshot)
		return err
	}
	if changesColumns {
		if err := checkInvisibleColumns(tbl, columnsBefore); err != nil {
			undoAlter(db, key, tbl, snapshot)
			return err
		}
	}
	// A CHECK and an AUTO_INCREMENT column are judged on the table the whole
	// statement leaves: ADD CONSTRAINT ck CHECK (id > 0), MODIFY id INT over an
	// AUTO_INCREMENT id runs (mariadb:11.8.8).
	if changesColumns || addsCheck {
		if err := checkAutoIncrementInTableChecks(tbl); err != nil {
			undoAlter(db, key, tbl, snapshot)
			return err
		}
	}
	if c.isStrictSQLMode() {
		for _, col := range tbl.Columns {
			if columnsBefore[col] {
				continue
			}
			if _, err := columnRecordBytes(tbl, col); err != nil {
				undoAlter(db, key, tbl, snapshot)
				return err
			}
		}
	}
	if !hadCheckNameTwice {
		if err := checkCheckNamesUnique(tbl); err != nil {
			undoAlter(db, key, tbl, snapshot)
			return err
		}
	}
	if inForeignKey {
		if err := c.checkForeignKeyColumnChanges(tbl, origDB, origName, beforeColumns, renames, existing, &snapshot, copies); err != nil {
			undoAlter(db, key, tbl, snapshot)
			return err
		}
	}
	if checksAutoIncrement {
		if err := validateAutoIncrementKeyed(tbl); err != nil {
			undoAlter(db, key, tbl, snapshot)
			return err
		}
	}
	if refusesRowFormat {
		if err := validateAlteredRowFormat(tbl); err != nil {
			undoAlter(db, key, tbl, snapshot)
			return err
		}
	}
	rebuilt, setsPageChecksum := false, false
	for _, cmd := range stmt.Commands {
		if cmd.Type != nodes.ATRenameTable {
			rebuilt = true
		}
		if cmd.Type == nodes.ATTableOption && cmd.Option != nil && eqFoldStr(cmd.Option.Name, "PAGE_CHECKSUM") {
			setsPageChecksum = true
		}
	}
	// Aria recovers the checksum it has when the ALTER names none.
	if rebuilt && !setsPageChecksum && !eqFoldStr(tbl.Engine, "Aria") {
		tbl.PageChecksum = ""
	}
	defaultAriaPageChecksum(tbl)
	if !tbl.Temporary && (len(renames) > 0 || tbl.Database != origDB || tbl.Name != origName) {
		c.retargetReferences(tbl, origDB, origName, renames, existing)
	}
	return nil
}

// refuseCopyAlterOnDiscarded refuses an ALTER that asks for a copy of a table
// whose tablespace the statement DISCARDed: 1814, for the commands that name the
// rewrite — FORCE, ORDER BY, ALGORITHM=COPY, and an ENGINE or ROW_FORMAT option.
//
// What else needs the copy is InnoDB's in-place decision, which the catalog does
// not model, and which the statement alone does not say: measured on
// mariadb:11.8.8 over a discarded table, `MODIFY s VARCHAR(20)` and a COLLATE
// change run where a CHARACTER SET change, `MODIFY b INT NULL` and `MODIFY b INT
// DEFAULT 1` answer 1814; and `ADD UNIQUE KEY u (c)` runs over a table with a
// primary key while `ADD c INT UNIQUE` and `CREATE UNIQUE INDEX u ON a (b)`
// answer 1814 over one without. Those ALTERs are left to run.
func refuseCopyAlterOnDiscarded(tbl *Table, cmds []*nodes.AlterTableCmd) error {
	for _, cmd := range cmds {
		if err := refuseCopyAlterOnDiscardedCmd(tbl, cmd); err != nil {
			return err
		}
	}
	return nil
}

func refuseCopyAlterOnDiscardedCmd(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if cmd == nil {
		return nil
	}
	switch cmd.Type {
	case nodes.ATForce, nodes.ATOrderBy:
		return errTablespaceDiscarded(tbl.Name)
	case nodes.ATAlgorithm:
		// ALGORITHM=COPY asks for the copy by name, where INPLACE and DEFAULT
		// leave the choice to the server: measured on mariadb:11.8.8 over a
		// discarded table, COPY is 1814 and the other two run.
		if eqFoldStr(cmd.Name, "COPY") {
			return errTablespaceDiscarded(tbl.Name)
		}
	case nodes.ATTableOption:
		if cmd.Option == nil {
			return nil
		}
		switch toLower(cmd.Option.Name) {
		case "engine", "row_format":
			return errTablespaceDiscarded(tbl.Name)
		}
	}
	return nil
}

// hasSecondaryIndex reports whether the table holds an index that is not its
// primary key, which is what IMPORT TABLESPACE asks to be dropped.
func hasSecondaryIndex(tbl *Table) bool {
	for _, idx := range tbl.Indexes {
		if !idx.Primary {
			return true
		}
	}
	return false
}

// needsAutoIncrementCheck reports whether the ALTER can leave the table with an
// AUTO_INCREMENT column unkeyed or with two: the table has one, a column
// definition may add one, or a command adds or drops a key or a column. Such a
// statement is held to validateAutoIncrementKeyed once its commands have run.
func needsAutoIncrementCheck(tbl *Table, cmds []*nodes.AlterTableCmd) bool {
	for _, col := range tbl.Columns {
		if col.AutoIncrement {
			return true
		}
	}
	for _, cmd := range cmds {
		switch cmd.Type {
		case nodes.ATAddColumn, nodes.ATModifyColumn, nodes.ATChangeColumn,
			nodes.ATDropColumn, nodes.ATAddIndex, nodes.ATAddConstraint,
			nodes.ATDropIndex, nodes.ATDropConstraint:
			return true
		}
	}
	return false
}

// validateAutoIncrementKeyed holds the table an ALTER leaves to MariaDB's
// AUTO_INCREMENT rule: at most one such column, and it the first part of a key
// (1075). Measured on mariadb:11.8.8: `ALTER TABLE a ADD c INT AUTO_INCREMENT`
// answers it over a table whose keys do not lead with c, and `DROP KEY kk` does
// over a table whose only key over the auto column is kk, where the statement
// that drops kk and adds a key over c runs.
func validateAutoIncrementKeyed(tbl *Table) error {
	auto := ""
	for _, col := range tbl.Columns {
		if !col.AutoIncrement {
			continue
		}
		if auto != "" {
			return errIncorrectAutoIncrementDefinition()
		}
		auto = col.Name
	}
	if auto == "" || autoIncrementKeyed(tbl, auto) {
		return nil
	}
	return errIncorrectAutoIncrementDefinition()
}

// autoIncrementKeyed reports whether the table's keys take an AUTO_INCREMENT
// column where its engine needs it: the first part of a key on InnoDB, and
// anywhere in a key on MyISAM and Aria. Measured on mariadb:11.8.8:
// `CREATE TABLE t (g INT, id INT AUTO_INCREMENT, KEY k (g, id))` runs on MyISAM
// and Aria and answers 1075 on InnoDB, and `DROP KEY k` over the MyISAM table
// answers 1075 once no key holds the column at all.
func autoIncrementKeyed(tbl *Table, name string) bool {
	key := toLower(name)
	first, anywhere := false, false
	for _, idx := range tbl.Indexes {
		for i, ic := range idx.Columns {
			if ic == nil || ic.Name == "" || toLower(ic.Name) != key {
				continue
			}
			anywhere = true
			if i == 0 {
				first = true
			}
		}
	}
	// InnoDB and MEMORY want the column first, MyISAM and Aria take it anywhere,
	// measured on mariadb:11.8.8: `CREATE TABLE t (g INT, id INT AUTO_INCREMENT,
	// KEY k (g, id))` answers 1075 on InnoDB and MEMORY and runs on MyISAM and
	// Aria. An engine the catalog does not model keeps the stricter rule.
	switch engine := toLower(tbl.Engine); engine {
	case "myisam", "aria":
		return anywhere
	}
	return first
}

// alterTableRun runs the commands of an ALTER TABLE, checking a partitioned
// table's unique keys after them.
func (c *Catalog) alterTableRun(db *Database, tbl *Table, key string, stmt *nodes.AlterTableStmt) error {
	repartition := alterRepartition(stmt.Commands)
	// Partitioning a table that has or is referenced by a foreign key fails
	// with 1217 before system-versioning (4124) is checked (measured on
	// mariadb:11.8.8).
	if repartition != nil {
		var refChild *Table
		if !tbl.Temporary {
			refChild, _ = c.findFKReference(db.Name, tbl.Name)
		}
		if tableHasForeignKey(tbl) || refChild != nil {
			return errRowIsReferencedOld()
		}
	}
	// Foreign key operations (ADD FOREIGN KEY, column REFERENCES, DROP FOREIGN
	// KEY) on a partitioned table are refused with 1506 before column or
	// constraint lookups (measured on mariadb:11.8.8).
	if tbl.Partitioning != nil && alterTouchesForeignKey(tbl, stmt.Commands) {
		return errForeignKeyOnPartitioned()
	}
	// SYSTEM_TIME partitioning is a versioned table's: measured on
	// mariadb:11.8.8, `ALTER TABLE a PARTITION BY SYSTEM_TIME` over a table
	// that is not system-versioned answers 4124.
	// The table the statement leaves decides it: `ALTER TABLE t ADD SYSTEM
	// VERSIONING PARTITION BY SYSTEM_TIME` runs, measured on mariadb:11.8.8, the
	// other orders being 1064.
	if repartition != nil && repartition.Type == nodes.PartitionSystemTime && !tbl.SystemVersioned &&
		!alterAddsSystemVersioning(stmt.Commands) {
		return errNotSystemVersioned(tbl.Name)
	}
	if repartition != nil && tbl.TablespaceDiscarded {
		return errTablespaceDiscarded(tbl.Name)
	}
	systemTimeRepartition := repartition != nil && repartition.Type == nodes.PartitionSystemTime
	if tbl.Partitioning == nil && repartition == nil {
		return c.alterTableCommands(db, tbl, key, stmt)
	}
	// A unique key on a partitioned table must cover the partitioning columns. MariaDB
	// checks the table the statement leaves, after every other error (1060, 1061 and
	// 1091 come first in ADD UNIQUE (b), ADD COLUMN a ...), and leaves the table as it
	// was: snapshot it to undo the commands when the check fails.
	primary := effectivePrimaryKey(tbl)
	before := make(map[*Index]bool, len(tbl.Indexes))
	for _, idx := range tbl.Indexes {
		before[idx] = true
	}
	snapshot := cloneTable(tbl)
	if err := c.alterTableCommands(db, tbl, key, stmt); err != nil {
		return err
	}
	// The table the statement leaves is the one SYSTEM_TIME partitioning needs
	// versioned: `ALTER TABLE t DROP SYSTEM VERSIONING PARTITION BY SYSTEM_TIME`
	// answers 4124, where the ADD form runs (measured on mariadb:11.8.8).
	if systemTimeRepartition && !tbl.SystemVersioned {
		undoAlter(db, key, tbl, snapshot)
		return errNotSystemVersioned(tbl.Name)
	}
	if pi := tbl.Partitioning; pi != nil && pi.followsPrimaryKey && repartition == nil {
		if effectivePrimaryKey(tbl) == nil {
			undoAlter(db, key, tbl, snapshot)
			return errPartitionFieldNotFound()
		}
		pi.Columns = primaryKeyColumns(tbl)
	}
	// A new partitioning is judged on the table the commands leave, as CREATE
	// TABLE judges its own, unique keys last.
	check := func() error {
		if err := checkPartitionColumnsKept(tbl, tbl.Partitioning); err != nil {
			return err
		}
		return validateAlteredUniqueKeys(tbl, before, primary, repartition)
	}
	if repartition != nil && !systemTimeRepartition {
		check = func() error { return validatePartitionClause(tbl, repartition) }
	}
	if err := check(); err != nil {
		undoAlter(db, key, tbl, snapshot)
		return err
	}
	if repartition != nil && !systemTimeRepartition {
		// The table takes the partitioning the statement wrote, as the engine
		// does (mariadb:11.8.8: PARTITION BY KEY (id) PARTITIONS 8 over a HASH
		// table prints KEY (id) PARTITIONS 8).
		tbl.Partitioning = buildPartitionInfo(tbl, repartition)
	} else if repartition != nil && tbl.Partitioning != nil {
		// The catalog does not apply a SYSTEM_TIME repartition, so the
		// partitioning it keeps no longer says which columns a unique key needs.
		tbl.Partitioning.keyColumns = nil
	}
	return nil
}

// alterTableCommands runs the commands of an ALTER TABLE on tbl, found under key in db.
func (c *Catalog) alterTableCommands(db *Database, tbl *Table, key string, stmt *nodes.AlterTableStmt) error {
	if len(stmt.Commands) == 0 {
		return nil
	}

	// A column-level WITH/WITHOUT SYSTEM VERSIONING is valid only when the table
	// is already system-versioned at the start of the statement — a later
	// ADD SYSTEM VERSIONING in the same ALTER does not retroactively allow it.
	// Checked up front (against the pre-statement state) so command order does
	// not matter.
	if !tbl.SystemVersioned {
		for _, cmd := range stmt.Commands {
			if addsColumnVersioning(cmd) {
				return errNotSystemVersioned(tbl.Name)
			}
		}
		// So is a ROW START or ROW END column, unless the statement makes the
		// table system-versioned too. Measured on mariadb:11.8.8, which answers
		// 4124 for `ALTER TABLE t ADD s TIMESTAMP(6) AS ROW START` and for MODIFY,
		// before it looks at the column's name or keys, and runs the ADD of both
		// columns, the period and SYSTEM VERSIONING in one statement.
		if !alterAddsSystemVersioning(stmt.Commands) {
			for _, cmd := range stmt.Commands {
				if addsRowBoundColumn(cmd) {
					return errNotSystemVersioned(tbl.Name)
				}
			}
		}
	} else {
		// Ordinary column add/drop/modify/change is not allowed on a table that
		// is already system-versioned at statement start (MariaDB default; it
		// requires @@system_versioning_alter_history, which is not modeled).
		for _, cmd := range stmt.Commands {
			if isColumnMutation(cmd) {
				return errAlterColumnOnSystemVersioned(db.Name, tbl.Name)
			}
		}
	}

	if err := checkAddIfNotExistsTwice(tbl, stmt.Commands); err != nil {
		return err
	}

	// The keys IF NOT EXISTS finds are notes whose definitions are never read: a
	// name the table began with, or one an earlier ADD in the same statement
	// already installed.
	skippedKeys := alterSkippedKeys(tbl, stmt.Commands)

	// A key part a statement adds WITHOUT OVERLAPS names a period, and MariaDB
	// judges it before the key's own columns: measured on mariadb:11.8.8,
	// `ALTER TABLE a ADD UNIQUE(a, a WITHOUT OVERLAPS)` over a table with neither
	// a column a nor a period a answers 4156 (the missing period), not 1072.
	// The statement may add the period after the key — `ADD UNIQUE uk (id,
	// app_time WITHOUT OVERLAPS), ADD PERIOD FOR app_time(s,e)` runs — so the
	// periods it adds count too.
	if err := validateAddedWithoutOverlapsParts(tbl, stmt.Commands, skippedKeys); err != nil {
		return err
	}

	skip, err := checkAlterIndexIgnorability(tbl, stmt.Commands)
	if err != nil {
		return err
	}

	charsetPlan, err := c.planAlterCharset(tbl, stmt.Commands)
	if err != nil {
		return err
	}

	origDBName := db.Name
	origTableName := tbl.Name
	// The columns the statement adds are read before any of them is built, so a
	// generated one may not read a generated column the same statement adds after
	// it. That is a check over the whole statement, and it runs before any command
	// changes the table.
	if err := c.validateAddedColumnOrder(tbl, origDBName, origTableName, stmt.Commands, charsetPlan); err != nil {
		return err
	}

	checksGone, err := checksDroppedWithColumns(tbl, stmt.Commands)
	if err != nil {
		return err
	}

	actx := &alterExecCtx{
		checksGone: checksGone,
		copies:     c.alterCopies(tbl, stmt.Commands),
		keptKeys:   keptIndexes(tbl, stmt.Commands, skippedKeys),
		addsColumn: slices.ContainsFunc(stmt.Commands, func(cmd *nodes.AlterTableCmd) bool {
			return len(columnsAdded(cmd)) > 0
		}),
		keepsFKs:       keepsForeignKeys(alterLeavesEngine(tbl, stmt.Commands)),
		origDBName:     origDBName,
		origTableName:  origTableName,
		dropsPK:        alterDropsPrimaryKey(stmt.Commands),
		droppedColumns: alterDroppedColumns(stmt.Commands),
		redefined:      alterRedefinedColumns(stmt.Commands),
		droppedFKs:     alterDroppedFKs(tbl, stmt.Commands),
		fkNumber:       nextFKGeneratedNumber(tbl, tbl.Name),
		droppedKeys:    alterDroppedIndexNames(stmt.Commands),
		declaredChecks: alterDeclaredCheckNames(stmt.Commands),
		skippedKeys:    skippedKeys,
		checkNames:     map[*nodes.Constraint]string{},
		charsetPlan:    charsetPlan,
	}
	addsSystemVersioning := alterAddsSystemVersioning(stmt.Commands)

	if len(stmt.Commands) == 1 {
		cmd := stmt.Commands[0]
		if skip[cmd] {
			return nil
		}
		// A versioned table can be made inconsistent by any column change (a
		// dropped/modified/renamed ROW START/END or period column), so route the
		// command through post-mutation validation when the table is already
		// versioned or the command itself carries versioning metadata. So does
		// a table with an IGNORED index, an implicit FK backing index (which
		// ADD KEY may drop before later validation fails), or a DROP INDEX on
		// a table with FKs (which needs post-drop FK coverage validation).
		if !alterNeedsFinalValidation(tbl, cmd) && !hasIgnoredIndex(tbl) && !hasImplicitFKIndex(tbl) &&
			!(c.foreignKeyChecks && tableHasForeignKey(tbl) && (cmd.Type == nodes.ATDropIndex || cmd.Type == nodes.ATDropConstraint)) &&
			cmd.Type != nodes.ATAlterIndexInvisible && !addNeedsRollback(cmd) {
			return c.execAlterCmd(db, tbl, cmd, actx)
		}
		// Versioning commands need a post-mutation consistency check, so snapshot
		// to roll back an invalid result (e.g. DROP SYSTEM VERSIONING that leaves
		// orphaned period columns -> 4125).
		snapshot := cloneTable(tbl)
		if err := c.execAlterCmd(db, tbl, cmd, actx); err != nil {
			*tbl = snapshot
			return err
		}
		if c.foreignKeyChecks && len(actx.droppedIndexes) > 0 && !checkFKIndexCoverage(tbl) {
			*tbl = snapshot
			return errDropFKIndex(tbl, actx.droppedIndexes[0])
		}
		if charsetPlan.hasConvert {
			if err := c.applyAlterConvertCharset(tbl, charsetPlan); err != nil {
				*tbl = snapshot
				return err
			}
		}
		dropIgnoredSystemTimePeriod(tbl, addsSystemVersioning)
		if err := validateSystemVersioning(tbl); err != nil {
			*tbl = snapshot
			return err
		}
		if err := validateApplicationTimeFinalState(tbl); err != nil {
			*tbl = snapshot
			return err
		}
		if err := validateAlteredColumnExprColumns(tbl, origDBName, origTableName, stmt.Commands, skippedKeys, actx.checkNames); err != nil {
			*tbl = snapshot
			return err
		}
		if err := c.validateAddedKeyEngineOptions(tbl, stmt.Commands, skippedKeys); err != nil {
			*tbl = snapshot
			return err
		}
		if err := validateIgnoredPrimaryKey(tbl, false); err != nil {
			*tbl = snapshot
			return err
		}
		return nil
	}
	// Multi-command ALTER: MySQL treats this as atomic.
	// Snapshot the table so we can rollback on any sub-command failure.
	if err := checkAlterColumnSources(tbl, stmt.Commands); err != nil {
		return err
	}
	snapshot := cloneTable(tbl)
	origKey := key

	rollback := func() { undoAlter(db, origKey, tbl, snapshot) }

	for _, cmd := range vectorKeysLast(alterOrder(tbl, stmt.Commands, actx)) {
		if skip[cmd] {
			continue
		}
		if err := c.execAlterCmd(db, tbl, cmd, actx); err != nil {
			rollback()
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
	if charsetPlan.hasConvert {
		if err := c.applyAlterConvertCharset(tbl, charsetPlan); err != nil {
			rollback()
			return err
		}
	}
	if c.foreignKeyChecks && len(actx.droppedIndexes) > 0 && !checkFKIndexCoverage(tbl) {
		rollback()
		return errDropFKIndex(tbl, actx.droppedIndexes[0])
	}
	// Validate system-versioning consistency across the atomic ALTER as a whole
	// ("ADD PERIOD ..., ADD SYSTEM VERSIONING" is valid; either one alone is not).
	dropIgnoredSystemTimePeriod(tbl, addsSystemVersioning)
	if err := validateSystemVersioning(tbl); err != nil {
		rollback()
		return err
	}
	if err := validateApplicationTimeFinalState(tbl); err != nil {
		rollback()
		return err
	}
	if err := validateAlteredColumnExprColumns(tbl, origDBName, origTableName, stmt.Commands, skippedKeys, actx.checkNames); err != nil {
		rollback()
		return err
	}
	if err := c.validateAddedKeyEngineOptions(tbl, stmt.Commands, skippedKeys); err != nil {
		rollback()
		return err
	}
	if err := validateIgnoredPrimaryKey(tbl, false); err != nil {
		rollback()
		return err
	}
	// Clear transient cleanup tracking after successful multi-command ALTER.
	tbl.droppedByCleanup, tbl.replacedColumns = nil, nil
	return nil
}

// dropIgnoredSystemTimePeriod drops a PERIOD FOR SYSTEM_TIME that sits over
// ordinary columns when the statement does not add SYSTEM VERSIONING. MariaDB's
// ALTER accepts one and stores nothing, whether the table is plain or already
// implicitly versioned: measured on mariadb:11.8.8,
// `ALTER TABLE a ADD PERIOD FOR SYSTEM_TIME(a, a)` over a plain table and
// `ALTER TABLE a ADD PERIOD FOR SYSTEM_TIME(b, b)` over `WITH SYSTEM VERSIONING`
// both run and keep the schema as it was, while `ADD PERIOD FOR SYSTEM_TIME(b,
// b), ADD SYSTEM VERSIONING` answers 4125.
func dropIgnoredSystemTimePeriod(tbl *Table, addsSystemVersioning bool) {
	if tbl.PeriodStartCol == "" {
		return
	}
	if addsSystemVersioning && tbl.SystemVersioned {
		return
	}
	for _, col := range tbl.Columns {
		if col != nil && col.Generated != nil &&
			(col.Generated.RowBound == "ROW START" || col.Generated.RowBound == "ROW END") {
			return
		}
	}
	tbl.PeriodStartCol, tbl.PeriodEndCol = "", ""
}

// addsVectorKey reports whether cmd adds a VECTOR key.
func addsVectorKey(cmd *nodes.AlterTableCmd) bool {
	return (cmd.Type == nodes.ATAddIndex || cmd.Type == nodes.ATAddConstraint) &&
		cmd.Constraint != nil && cmd.Constraint.Type == nodes.ConstrVector
}

// vectorKeysLast returns the commands with the ones adding a VECTOR key after the rest, each
// group in the order written. MariaDB holds a vector key to the table the statement leaves, not
// the one its clause sits in, on 11.8.8: ADD VECTOR i (v), ADD COLUMN v VECTOR(3) NOT NULL runs,
// as does ADD VECTOR i (v), MODIFY v VECTOR(3) NOT NULL and ADD VECTOR j (v), DROP INDEX i, while
// ADD VECTOR i (v), DROP COLUMN v and ADD VECTOR i (w), CHANGE w z ... are 1072.
func vectorKeysLast(cmds []*nodes.AlterTableCmd) []*nodes.AlterTableCmd {
	ordered := make([]*nodes.AlterTableCmd, 0, len(cmds))
	for _, cmd := range cmds {
		if !addsVectorKey(cmd) {
			ordered = append(ordered, cmd)
		}
	}
	for _, cmd := range cmds {
		if addsVectorKey(cmd) {
			ordered = append(ordered, cmd)
		}
	}
	return ordered
}

// undoAlter puts tbl back as snapshot holds it, under key in db. A RENAME TO earlier
// in the statement may have moved the table to another database, under another name,
// so its entry there goes first.
func undoAlter(db *Database, key string, tbl *Table, snapshot Table) {
	if cur := tbl.Database; cur != nil && cur.Tables[toLower(tbl.Name)] == tbl {
		delete(cur.Tables, toLower(tbl.Name))
	}
	*tbl = snapshot
	db.Tables[key] = tbl
}

// execAlterCmd runs one ALTER command. dropsPK says whether another command of
// the same statement drops the primary key and droppedColumns holds every
// column the statement drops, which together decide whether dropping one of a
// composite key's columns would leave a half-built key behind; declaredChecks
// holds the CHECK names the statement gives explicitly, which the unnamed ones
// are named around.
type alterExecCtx struct {
	copies         bool // MariaDB copies the table
	addsColumn     bool
	addedFKs       map[string][]string // lowered name -> columns of the foreign keys added so far
	keptKeys       indexesKept
	keepsFKs       bool // the table the statement leaves keeps foreign keys
	origDBName     string
	origTableName  string
	dropsPK        bool
	droppedColumns map[string]bool
	redefined      map[string]bool // lowered names of the columns the statement drops or defines anew
	droppedFKs     map[string]bool
	fkNumber       int             // the first number a generated foreign key name takes, past those of the keys the statement drops
	droppedKeys    map[string]bool // lowered names of the indexes the statement drops
	checksGone     map[*Constraint]bool
	droppedIndexes []string
	declaredChecks map[string]bool
	skippedKeys    map[*nodes.Constraint]bool
	checkNames     map[*nodes.Constraint]string
	charsetPlan    alterCharsetPlan
}

type alterCharsetPlan struct {
	tableCharset     string
	tableCollation   string
	hasTableOpt      bool
	hasConvert       bool
	convertCharset   string
	convertCollation string
}

func (c *Catalog) execAlterCmd(db *Database, tbl *Table, cmd *nodes.AlterTableCmd, actx *alterExecCtx) error {
	if tbl.TablespaceDiscarded {
		if err := refuseCopyAlterOnDiscardedCmd(tbl, cmd); err != nil {
			return err
		}
	}
	switch cmd.Type {
	case nodes.ATAddColumn:
		return c.alterAddColumn(tbl, cmd, actx)
	case nodes.ATDropColumn:
		if err := c.alterDropColumn(tbl, cmd, actx); err != nil {
			return err
		}
		dropChecks(tbl, actx.checksGone)
		return nil
	case nodes.ATModifyColumn:
		return c.alterModifyColumn(tbl, cmd, actx)
	case nodes.ATChangeColumn:
		return c.alterChangeColumn(tbl, cmd, actx)
	case nodes.ATAddIndex, nodes.ATAddConstraint:
		return c.alterAddConstraint(tbl, cmd, actx.declaredChecks, actx)
	case nodes.ATDropIndex:
		return c.alterDropIndex(tbl, cmd, actx)
	case nodes.ATDropConstraint:
		return c.alterDropConstraint(tbl, cmd, actx)
	case nodes.ATRenameColumn:
		return c.alterRenameColumn(tbl, cmd)
	case nodes.ATRenameIndex:
		return c.alterRenameIndex(tbl, cmd)
	case nodes.ATRenameTable:
		return c.alterRenameTable(db, tbl, cmd)
	case nodes.ATTableOption:
		return c.alterTableOption(tbl, cmd, actx.charsetPlan)
	case nodes.ATAlterColumnDefault:
		return c.alterColumnDefault(tbl, cmd, actx)
	case nodes.ATAlterIndexVisible:
		return c.alterIndexVisibility(tbl, cmd, true)
	case nodes.ATAlterIndexInvisible:
		return c.alterIndexVisibility(tbl, cmd, false)
	case nodes.ATAlterCheckEnforced:
		return c.alterCheckEnforced(tbl, cmd)
	case nodes.ATConvertCharset:
		// Applied across all resulting columns after column mutations finish
		// (applyAlterConvertCharset), so additions, replacements, and drops in
		// the same ALTER participate regardless of command order.
		return nil
	case nodes.ATAddPartition:
		return c.alterAddPartition(tbl, cmd)
	case nodes.ATDropPartition:
		return c.alterDropPartition(tbl, cmd)
	case nodes.ATTruncatePartition:
		return c.alterTruncatePartition(tbl, cmd)
	case nodes.ATCoalescePartition:
		return c.alterCoalescePartition(tbl, cmd)
	case nodes.ATReorganizePartition:
		return c.alterReorganizePartition(tbl, cmd)
	case nodes.ATExchangePartition:
		return c.alterExchangePartition(db, tbl, cmd)
	case nodes.ATConvertPartitionToTable:
		return c.alterConvertPartitionToTable(db, tbl, cmd)
	case nodes.ATConvertTableToPartition:
		return c.alterConvertTableToPartition(db, tbl, cmd)
	case nodes.ATImportTablespace:
		// A tablespace is InnoDB's: measured on mariadb:11.8.8, MyISAM, Aria and
		// MEMORY answer 1031 for both commands. Over an InnoDB table the server
		// gave itself a tablespace, so IMPORT answers 1813 until the statement
		// DISCARDs it, and 1030 from then on (there is no file to import).
		if err := refuseTablespaceEngine(tbl); err != nil {
			return err
		}
		if tbl.TablespaceDiscarded {
			// The import reads the .cfg file DISCARD removed: a table with a
			// secondary index asks for it to be dropped first (1815), and one
			// without reports the tablespace missing (1030). Measured on
			// mariadb:11.8.8.
			if hasSecondaryIndex(tbl) {
				return errImportNeedsIndexesDropped(db.Name, tbl.Name)
			}
			return errTablespaceMissing()
		}
		return errTablespaceExists(db.Name, tbl.Name)
	case nodes.ATDiscardTablespace:
		if err := refuseTablespaceEngine(tbl); err != nil {
			return err
		}
		tbl.TablespaceDiscarded = true
		return nil
	case nodes.ATRemovePartitioning:
		if tbl.Partitioning == nil {
			return errPartitionMgmtOnNonpartitioned()
		}
		tbl.Partitioning = nil
		return nil
	case nodes.ATRebuildPartition, nodes.ATOptimizePartition, nodes.ATAnalyzePartition,
		nodes.ATCheckPartition, nodes.ATRepairPartition:
		// These leave the schema as it is; a table without partitions is
		// still refused (1505, measured on mariadb:11.8.8).
		if tbl.Partitioning == nil {
			return errPartitionMgmtOnNonpartitioned()
		}
		// An unknown partition is 1507 for REBUILD, and a status row for the
		// others.
		if cmd.Type == nodes.ATRebuildPartition && !cmd.AllPartitions && firstUnknownPartition(tbl.Partitioning, cmd.PartitionNames) != "" {
			return errDropPartitionNonExistent()
		}
		return nil
	case nodes.ATAddSystemVersioning:
		if tbl.SystemVersioned {
			return errAlreadySystemVersioned(tbl.Name)
		}
		tbl.SystemVersioned = true
		return nil
	case nodes.ATDropSystemVersioning:
		if !tbl.SystemVersioned {
			return errNotSystemVersioned(tbl.Name)
		}
		tbl.SystemVersioned = false
		return nil
	case nodes.ATAddPeriod:
		if !isSystemTimePeriodName(cmd.PeriodName) {
			return c.alterAddAppPeriod(tbl, cmd)
		}
		if tbl.PeriodStartCol != "" {
			return errAlreadySystemVersioned(tbl.Name)
		}
		tbl.PeriodStartCol = cmd.PeriodStartCol
		tbl.PeriodEndCol = cmd.PeriodEndCol
		return nil
	case nodes.ATDropPeriod:
		// IF EXISTS exists only in the application-time arm, DROP PERIOD
		// [IF EXISTS] FOR ident; DROP PERIOD FOR SYSTEM_TIME takes none, and
		// the parser rejects an unquoted SYSTEM_TIME after IF EXISTS. So
		// IF EXISTS FOR `SYSTEM_TIME` names an application-time period, which
		// MariaDB 11.8.8 skips when absent, even on a system-versioned table.
		if cmd.IfExists || !isSystemTimePeriodName(cmd.PeriodName) {
			return c.alterDropAppPeriod(tbl, cmd)
		}
		// Check period presence first so the result is independent of command
		// order: a DROP SYSTEM VERSIONING earlier in the same statement flips the
		// versioned flag but does not clear the period.
		if tbl.PeriodStartCol != "" {
			// Dropping an existing period orphans the ROW START/END columns;
			// MariaDB requires dropping them too (4125).
			return errMissingSystemVersioning(tbl.Name)
		}
		if !tbl.SystemVersioned {
			return errNotSystemVersioned(tbl.Name)
		}
		return errCantDropKey("PERIOD", "SYSTEM_TIME")
	default:
		// Unsupported alter command; silently ignore.
		return nil
	}
}

// isSystemTimePeriodName reports whether an ADD/DROP PERIOD command targets the
// system-versioning period rather than an application-time period.
func isSystemTimePeriodName(name string) bool {
	return name == "" || strings.EqualFold(name, "SYSTEM_TIME")
}

// alterAddAppPeriod adds an application-time period to an existing table,
// applying the same validations as CREATE (4154/1110/1060/1054/1063) and making
// the period columns NOT NULL. Grounded vs 11.8.8.
func (c *Catalog) alterAddAppPeriod(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.AppPeriodName != "" {
		return errMultipleAppPeriods() // 4154
	}
	if err := validateAppPeriodColumns(tbl, cmd.PeriodName, cmd.PeriodStartCol, cmd.PeriodEndCol); err != nil {
		return err
	}
	tbl.AppPeriodName = cmd.PeriodName
	tbl.AppPeriodStartCol = cmd.PeriodStartCol
	tbl.AppPeriodEndCol = cmd.PeriodEndCol
	// MariaDB makes application-time period columns NOT NULL.
	for _, colName := range []string{cmd.PeriodStartCol, cmd.PeriodEndCol} {
		if col := tbl.GetColumn(colName); col != nil {
			normalizeAppPeriodColumn(col)
		}
	}
	return nil
}

// alterDropAppPeriod removes the application-time period: 1091 if no such period
// exists, or nothing with IF EXISTS (MariaDB leaves note 1091). A WITHOUT
// OVERLAPS key still referencing it is caught by the final-state pass (4156),
// so a later DROP KEY in the same statement can remove the dependency first.
// The period columns keep their NOT NULL. Grounded vs 11.8.8.
func (c *Catalog) alterDropAppPeriod(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.AppPeriodName == "" || !strings.EqualFold(tbl.AppPeriodName, cmd.PeriodName) {
		if cmd.IfExists {
			return nil
		}
		return errCantDropPeriod(cmd.PeriodName) // 1091
	}
	tbl.AppPeriodName = ""
	tbl.AppPeriodStartCol = ""
	tbl.AppPeriodEndCol = ""
	return nil
}

// alterNeedsFinalValidation reports whether an ALTER command requires the
// post-mutation consistency checks (system-versioning + application-time), so the
// no-snapshot fast path is unsafe: the table is already system-versioned or has
// an application-time period (any column change can invalidate it), the command
// adds a key (a WITHOUT OVERLAPS key needs the final-state period check), or the
// command carries versioning / period metadata.
func alterNeedsFinalValidation(tbl *Table, cmd *nodes.AlterTableCmd) bool {
	if tbl.SystemVersioned || tbl.AppPeriodName != "" {
		return true
	}
	switch cmd.Type {
	case nodes.ATAddIndex, nodes.ATAddConstraint, nodes.ATConvertCharset:
		return true
	case nodes.ATAddColumn:
		if len(cmd.Constraints) > 0 {
			return true
		}
	}
	return cmdAffectsVersioning(cmd)
}

// cmdAffectsVersioning reports whether an ALTER command can change a table's
// system-versioning consistency (and so needs a post-ALTER validation). This is
// the four ADD/DROP SYSTEM VERSIONING / PERIOD commands, plus ADD COLUMN whose
// definition carries versioning metadata (ROW START/END or WITH/WITHOUT).
func cmdAffectsVersioning(cmd *nodes.AlterTableCmd) bool {
	switch cmd.Type {
	case nodes.ATAddSystemVersioning, nodes.ATDropSystemVersioning,
		nodes.ATAddPeriod, nodes.ATDropPeriod:
		return true
	case nodes.ATAddColumn, nodes.ATModifyColumn, nodes.ATChangeColumn:
		if colDefHasVersioningMeta(cmd.Column) {
			return true
		}
		for _, c := range cmd.Columns {
			if colDefHasVersioningMeta(c) {
				return true
			}
		}
	}
	return false
}

// isColumnMutation reports whether an ALTER command adds, drops, modifies, or
// changes a column. RENAME COLUMN and index/table-option changes are excluded —
// MariaDB allows those on a system-versioned table.
func isColumnMutation(cmd *nodes.AlterTableCmd) bool {
	switch cmd.Type {
	case nodes.ATAddColumn, nodes.ATDropColumn, nodes.ATModifyColumn, nodes.ATChangeColumn:
		return true
	}
	return false
}

// addsColumnVersioning reports whether an ALTER command introduces a column
// carrying a column-level WITH/WITHOUT SYSTEM VERSIONING attribute (which
// requires the table to already be system-versioned, independent of command
// order). ADD/MODIFY/CHANGE COLUMN all carry a column definition.
func addsColumnVersioning(cmd *nodes.AlterTableCmd) bool {
	switch cmd.Type {
	case nodes.ATAddColumn, nodes.ATModifyColumn, nodes.ATChangeColumn:
	default:
		return false
	}
	if cmd.Column != nil && cmd.Column.SystemVersioning != nodes.ColVersioningNone {
		return true
	}
	for _, c := range cmd.Columns {
		if c != nil && c.SystemVersioning != nodes.ColVersioningNone {
			return true
		}
	}
	return false
}

// alterAddsSystemVersioning reports whether a command of the statement is ADD
// SYSTEM VERSIONING.
func alterAddsSystemVersioning(cmds []*nodes.AlterTableCmd) bool {
	for _, cmd := range cmds {
		if cmd.Type == nodes.ATAddSystemVersioning {
			return true
		}
	}
	return false
}

// addsRowBoundColumn reports whether an ADD, MODIFY or CHANGE gives a column
// GENERATED ALWAYS AS ROW START or ROW END.
func addsRowBoundColumn(cmd *nodes.AlterTableCmd) bool {
	switch cmd.Type {
	case nodes.ATAddColumn, nodes.ATModifyColumn, nodes.ATChangeColumn:
	default:
		return false
	}
	for _, c := range append([]*nodes.ColumnDef{cmd.Column}, cmd.Columns...) {
		if c != nil && c.Generated != nil && c.Generated.RowBound != nodes.RowBoundNone {
			return true
		}
	}
	return false
}

// colDefHasVersioningMeta reports whether a column definition carries
// system-versioning metadata (a ROW START/END bound or WITH/WITHOUT versioning).
func colDefHasVersioningMeta(colDef *nodes.ColumnDef) bool {
	if colDef == nil {
		return false
	}
	if colDef.SystemVersioning != nodes.ColVersioningNone {
		return true
	}
	return colDef.Generated != nil && colDef.Generated.RowBound != nodes.RowBoundNone
}

// alterAddColumn adds a new column to the table.
func (c *Catalog) alterAddColumn(tbl *Table, cmd *nodes.AlterTableCmd, actx *alterExecCtx) error {
	// The parenthesized form reads a table element list, so it carries the
	// constraints written beside the columns:
	// `ADD COLUMN (a1 INT, PRIMARY KEY (a1))` adds both. The columns come
	// first, as the CREATE TABLE path builds them, and MariaDB 11.8.8 makes a1
	// the primary key for exactly that statement.
	for _, colDef := range columnsAdded(cmd) {
		if err := c.addSingleColumn(tbl, colDef, cmd.First, cmd.After, actx); err != nil {
			return err
		}
	}
	// The names these constraints give explicitly are reserved for each
	// other, as a CREATE TABLE's are.
	declared := declaredCheckNames(cmd.Constraints)
	for _, con := range cmd.Constraints {
		if err := c.alterAddConstraint(tbl, &nodes.AlterTableCmd{
			Type:       nodes.ATAddConstraint,
			Constraint: con,
		}, declared, actx); err != nil {
			return err
		}
	}
	return nil
}

// tableHasColumn reports whether the table has a column of the name.
func tableHasColumn(tbl *Table, name string) bool {
	_, ok := tbl.colByName[toLower(name)]
	return ok
}

// addSingleColumn adds one column definition to the table.
func (c *Catalog) addSingleColumn(tbl *Table, colDef *nodes.ColumnDef, first bool, after string, actx *alterExecCtx) error {
	plan := actx.charsetPlan
	// The name is looked up before the definition is read, as MariaDB does:
	// measured on mariadb:11.8.8, `ALTER TABLE a ADD a ENUM('s', 's')` over a
	// table that already has a answers 1060 (the duplicate column), not 1291
	// (the duplicated ENUM value).
	colKey := toLower(colDef.Name)
	if _, exists := tbl.colByName[colKey]; exists {
		return errDupColumn(colDef.Name)
	}
	if err := validateColumnDefSemantics(colDef, indexedColumnsOf(tbl)); err != nil {
		return err
	}
	if !plan.hasConvert {
		if err := c.validateEnumSetValues(colDef, c.effectiveColumnCollation(tbl.Database, colDef, plan.tableCharset, plan.tableCollation)); err != nil {
			return err
		}
	}
	// 4029, after the name is known to be new: the column's own expression may
	// not read it.
	if err := validateColumnSelfReference(actx.origDBName, actx.origTableName, colDef); err != nil {
		return err
	}

	col := buildColumnFromDefInDB(tbl, actx.origDBName, colDef, plan.tableCharset, plan.tableCollation)
	if err := c.applyColumnEngineOptions(tbl, col, colDef); err != nil {
		return err
	}
	if col.AutoIncrement && tableHasOtherAutoIncrementColumn(tbl, "") {
		return errIncorrectAutoIncrementDefinition()
	}
	// A materialized generated column cannot read a non-deterministic one,
	// whichever statement adds it. See nondeterministicDependency.
	if col.Generated != nil && (col.Generated.Stored || columnDefHasKey(colDef)) {
		if dep := nondeterministicDependency(tbl, col, nil); dep != "" {
			return errUnusableInGeneratedColumn(dep, col.Name)
		}
	}
	if err := insertColumn(tbl, col, first, after); err != nil {
		return err
	}
	if err := c.addColumnKeys(tbl, col, colDef, actx); err != nil {
		return err
	}
	for _, cc := range colDef.Constraints {
		if cc.Type != nodes.ColConstrCheck {
			continue
		}
		// A check declared on the added column belongs to it and takes
		// the column's name, as one declared with the table does.
		// Measured on mariadb:11.8.8: `ALTER TABLE t ADD COLUMN b INT
		// CHECK (b > 0)` reports `b` int(11) DEFAULT NULL CHECK (`b` > 0)
		// and holds the check under the name b, even where the table
		// already has a check of that name — it takes no name of its own,
		// so it collides with none. See checkConstraintNameExists.
		conName := cc.Name
		if conName == "" {
			conName = colDef.Name
		}
		if err := validateColumnCheckReferences(colDef.Name, conName, cc.Expr); err != nil {
			return err
		}
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:        conName,
			Type:        ConCheck,
			Table:       tbl,
			Column:      colDef.Name,
			CheckExpr:   nodeToSQL(cc.Expr),
			checkRefs:   checkExprRefs(cc.Expr),
			checkSrc:    newExprSource(cc.Expr),
			NotEnforced: cc.NotEnforced,
		})
	}

	// A JSON column carries json_valid only where it declares no check of its
	// own, so this is decided after the column's constraints are in: measured
	// on mariadb:11.8.8, `ALTER TABLE t ADD COLUMN j JSON CHECK (j IS NOT
	// NULL)` reports that check alone, where `ADD COLUMN j JSON` reports
	// json_valid(`j`).
	if col.IsJSON && !columnOwnsCheck(tbl, col.Name) {
		tbl.Constraints = append(tbl.Constraints, jsonValidConstraint(col))
	}

	return nil
}

// addColumnKeys installs the keys and foreign keys that colDef, the definition
// ADD, MODIFY or CHANGE gives col, declares beside the column. A replaced
// column keeps the keys it had.
func (c *Catalog) addColumnKeys(tbl *Table, col *Column, colDef *nodes.ColumnDef, actx *alterExecCtx) error {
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
				IndexType: longUniqueIndexType(tbl.GetColumn(colDef.Name)),
				Visible:   true,
			})
			tbl.Constraints = append(tbl.Constraints, &Constraint{
				Name:      idxName,
				Type:      ConUniqueKey,
				Table:     tbl,
				Columns:   []string{colDef.Name},
				IndexName: idxName,
			})
		case nodes.ColConstrReferences:
			// MariaDB makes a real foreign key of a column-level REFERENCES
			// the ALTER adds, as it does of the CREATE TABLE path's, and
			// judges it against the table the statement leaves: measured on
			// mariadb:11.8.8, `ALTER TABLE a ADD a INT REFERENCES a` over a
			// table whose keys do not lead with a answers 1005.
			conName := cc.Name
			if conName == "" {
				conName = fmt.Sprintf("%s_ibfk_%d", tbl.Name, max(actx.fkNumber, nextFKGeneratedNumber(tbl, tbl.Name)))
			}
			if err := addedForeignKeyNameFails(tbl, conName, []string{colDef.Name}, actx); err != nil {
				return err
			}
			if actx.keepsFKs && (foreignKeyConstraintNameExists(tbl.Database, nil, conName) || c.foreignKeyChecks && actx.droppedFKs[toLower(conName)]) {
				return errFKNameTaken(tbl.Database.Name, tbl.Name)
			}
			refDB, refTable := "", ""
			if cc.RefTable != nil {
				refDB = cc.RefTable.Schema
				refTable = cc.RefTable.Name
			}
			fkCols := []string{colDef.Name}
			fkCon := &Constraint{
				Name:        conName,
				Type:        ConForeignKey,
				Table:       tbl,
				Columns:     fkCols,
				RefDatabase: refDB,
				RefTable:    refTable,
				RefColumns:  refColumnsOrDefault(cc.RefColumns, fkCols),
				OnDelete:    refActionToString(cc.OnDelete),
				OnUpdate:    refActionToString(cc.OnUpdate),
			}
			if c.foreignKeyChecks && actx.keepsFKs {
				if err := c.validateSingleFK(tbl.Database, tbl, fkCon); err != nil {
					return err
				}
			}
			if actx.keepsFKs {
				tbl.Constraints = append(tbl.Constraints, fkCon)
			}
			// The backing index is named after the constraint only where the
			// statement named one, as the CREATE TABLE path's is, and a name
			// the table's indexes already hold is 1061, measured on
			// mariadb:11.8.8: `ADD a INT CONSTRAINT k REFERENCES p(id)` over
			// a table holding KEY k(b) answers it rather than adding a second
			// index called k.
			if !hasIndexCoveringColumns(tbl, fkCols) && cc.Name != "" && indexNameExists(tbl, cc.Name) {
				return errDupKeyName(cc.Name)
			}
			insertFKBackingIndex(tbl, cc.Name, fkCols, []*IndexColumn{{Name: colDef.Name}}, len(tbl.Indexes))
		}
	}
	return nil
}

// alterDropColumn removes a column from the table.
// alterDropsPrimaryKey reports whether any command of the statement drops the
// primary key. The parser builds `DROP PRIMARY KEY` as a DROP CONSTRAINT named
// PRIMARY.
func alterDropsPrimaryKey(cmds []*nodes.AlterTableCmd) bool {
	for _, cmd := range cmds {
		// The primary key has more than one spelling, and the parser files
		// them under two commands: DROP PRIMARY KEY and the two DROP
		// CONSTRAINT forms are a dropped constraint named PRIMARY, while
		// DROP INDEX `PRIMARY` and DROP KEY `PRIMARY` are a dropped index of
		// that name. Measured on mariadb:11.8.8, every one of them lets the
		// same statement drop the key's columns, whichever order the clauses
		// come in.
		switch cmd.Type {
		case nodes.ATDropConstraint, nodes.ATDropIndex:
			if strings.EqualFold(cmd.Name, "PRIMARY") {
				return true
			}
		}
	}
	return false
}

// alterDroppedIndexNames returns the lowered names of the indexes the
// statement drops with DROP INDEX or DROP KEY.
func alterDroppedIndexNames(cmds []*nodes.AlterTableCmd) map[string]bool {
	names := map[string]bool{}
	for _, cmd := range cmds {
		if cmd != nil && cmd.Type == nodes.ATDropIndex {
			names[toLower(cmd.Name)] = true
		}
	}
	return names
}

// alterDroppedColumns returns the columns the statement drops, which is what
// decides whether a composite primary key survives it.
// alterDeclaredCheckNames collects the names this statement's added CHECK
// constraints give explicitly, lowered, which allocCheckName reserves while it
// names the unnamed ones: measured on mariadb:11.8.8,
// `ALTER TABLE t ADD CHECK (a > 0), ADD CONSTRAINT CONSTRAINT_1 CHECK (a < 9)`
// holds CONSTRAINT_2 and CONSTRAINT_1, where naming them in the order the
// commands come takes CONSTRAINT_1 twice.
func alterDeclaredCheckNames(cmds []*nodes.AlterTableCmd) map[string]bool {
	var declared map[string]bool
	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		for _, con := range append([]*nodes.Constraint{cmd.Constraint}, cmd.Constraints...) {
			if con == nil || con.Type != nodes.ConstrCheck || con.Name == "" {
				continue
			}
			if declared == nil {
				declared = map[string]bool{}
			}
			declared[toLower(con.Name)] = true
		}
	}
	return declared
}

func alterDroppedColumns(cmds []*nodes.AlterTableCmd) map[string]bool {
	out := make(map[string]bool)
	for _, cmd := range cmds {
		if cmd.Type == nodes.ATDropColumn {
			out[toLower(cmd.Name)] = true
		}
	}
	return out
}

// alterRedefinedColumns returns the columns the statement drops, or gives
// another definition, by the lowered names the table has for them.
func alterRedefinedColumns(cmds []*nodes.AlterTableCmd) map[string]bool {
	out := alterDroppedColumns(cmds)
	for _, cmd := range cmds {
		if cmd.Type == nodes.ATModifyColumn || cmd.Type == nodes.ATChangeColumn {
			out[alterSourceColumn(cmd)] = true
		}
	}
	return out
}

// alterSourceColumn returns the lowered name of the column of the table that a
// command gives another definition, name or default, "" for any other command.
func alterSourceColumn(cmd *nodes.AlterTableCmd) string {
	switch cmd.Type {
	case nodes.ATModifyColumn, nodes.ATChangeColumn, nodes.ATRenameColumn, nodes.ATAlterColumnDefault:
		if cmd.Name == "" && cmd.Column != nil {
			return toLower(cmd.Column.Name)
		}
		return toLower(cmd.Name)
	}
	return ""
}

// checkAlterColumnSources refuses a command on a column the table does not
// have (1054): one the statement renames to is not one it can modify, as in
// RENAME COLUMN a TO c, MODIFY c BIGINT. One it adds is, by a MODIFY after the
// ADD or a CHANGE that keeps the name, and by an ALTER ... SET DEFAULT on either side, which in turn cannot
// follow a column the statement also modifies or drops (mariadb:11.8.8).
func checkAlterColumnSources(tbl *Table, cmds []*nodes.AlterTableCmd) error {
	adds := func(cmds []*nodes.AlterTableCmd, name string) bool {
		return slices.ContainsFunc(cmds, func(cmd *nodes.AlterTableCmd) bool {
			return slices.ContainsFunc(columnsAdded(cmd), func(def *nodes.ColumnDef) bool { return toLower(def.Name) == name })
		})
	}
	redefines := func(name string) bool {
		return slices.ContainsFunc(cmds, func(cmd *nodes.AlterTableCmd) bool {
			return cmd.Type == nodes.ATDropColumn && toLower(cmd.Name) == name ||
				(cmd.Type == nodes.ATModifyColumn || cmd.Type == nodes.ATChangeColumn) && alterSourceColumn(cmd) == name
		})
	}
	for i, cmd := range cmds {
		name := alterSourceColumn(cmd)
		missing := name != "" && !tableHasColumn(tbl, name)
		switch cmd.Type {
		case nodes.ATAlterColumnDefault:
			missing = (missing || redefines(name)) && !adds(cmds, name)
		case nodes.ATModifyColumn, nodes.ATChangeColumn:
			missing = missing && !(toLower(cmd.Column.Name) == name && adds(cmds[:i], name))
		}
		if missing {
			if cmd.Name != "" {
				return errNoSuchColumn(cmd.Name, tbl.Name)
			}
			return errNoSuchColumn(cmd.Column.Name, tbl.Name)
		}
	}
	return nil
}

// alterDroppedFKs returns the lower-cased names of tbl's foreign keys that DROP
// FOREIGN KEY or DROP CONSTRAINT drops. A foreign key the same ALTER TABLE adds
// may not take one of them (1005, mariadb:11.8.8).
func alterDroppedFKs(tbl *Table, cmds []*nodes.AlterTableCmd) map[string]bool {
	out := make(map[string]bool)
	for _, cmd := range cmds {
		if cmd != nil && cmd.Type == nodes.ATDropConstraint && foreignKeyNamed(tbl, cmd.Name) {
			out[toLower(cmd.Name)] = true
		}
	}
	return out
}

// alterTouchesForeignKey reports whether any command in an ALTER TABLE adds
// or drops a foreign key (including inline column REFERENCES). A DROP FOREIGN
// KEY IF EXISTS naming no foreign key of tbl is not one: MariaDB removes it
// with a note before the statement runs (handle_if_exists_options,
// sql/sql_table.cc, mariadb-11.8.8), so mariadb:11.8.8 runs `ALTER TABLE a
// DROP FOREIGN KEY IF EXISTS a` on a partitioned table, and answers 1091 for
// `DROP FOREIGN KEY IF EXISTS a, DROP COLUMN zzz` where DROP FOREIGN KEY a
// is 1506.
func alterTouchesForeignKey(tbl *Table, cmds []*nodes.AlterTableCmd) bool {
	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATAddConstraint:
			if cmd.Constraint != nil && cmd.Constraint.Type == nodes.ConstrForeignKey {
				return true
			}
		case nodes.ATDropConstraint:
			if cmd.DropForeignKey && (!cmd.IfExists || foreignKeyNamed(tbl, cmd.Name)) {
				return true
			}
		case nodes.ATAddColumn, nodes.ATModifyColumn, nodes.ATChangeColumn:
			for _, con := range cmd.Constraints {
				if con != nil && con.Type == nodes.ConstrForeignKey {
					return true
				}
			}
			cols := cmd.Columns
			if cmd.Column != nil {
				cols = append([]*nodes.ColumnDef{cmd.Column}, cols...)
			}
			for _, col := range cols {
				if col == nil {
					continue
				}
				for _, cc := range col.Constraints {
					if cc != nil && cc.Type == nodes.ColConstrReferences {
						return true
					}
				}
			}
		}
	}
	return false
}

// addedForeignKeyNameFails refuses a foreign key of a name another the same
// statement adds has: 1061 for the key each brings, over other columns, and
// 1005 over the same (mariadb:11.8.8).
func addedForeignKeyNameFails(tbl *Table, name string, cols []string, actx *alterExecCtx) error {
	added, twice := actx.addedFKs[toLower(name)]
	if actx.addedFKs == nil {
		actx.addedFKs = map[string][]string{}
	}
	actx.addedFKs[toLower(name)] = cols
	switch {
	case !twice:
		return nil
	case !slices.EqualFunc(added, cols, strings.EqualFold):
		return errDupKeyName(name)
	case actx.keepsFKs:
		return errFKIncorrectlyFormed(tbl.Database.Name, tbl.Name)
	}
	return nil
}

// errNoConstraintToDrop is 1091 for a DROP CONSTRAINT, FOREIGN KEY or PRIMARY
// KEY of one the table does not have.
func errNoConstraintToDrop(cmd *nodes.AlterTableCmd) error {
	switch {
	case cmd.DropForeignKey:
		return errCantDropKey("FOREIGN KEY", cmd.Name)
	case strings.EqualFold(cmd.Name, "PRIMARY"):
		return errCantDropKey("INDEX", cmd.Name)
	}
	return errCantDropKey("CONSTRAINT", cmd.Name)
}

// keepsIndexNamed reports whether tbl has an index called name that a new
// foreign key's generated key over cols does not replace.
func keepsIndexNamed(tbl *Table, name string, cols []*IndexColumn) bool {
	for _, idx := range tbl.Indexes {
		if idx == nil || toLower(idx.Name) != toLower(name) {
			continue
		}
		if !idx.Implicit {
			return true
		}
		names := make([]string, 0, len(idx.Columns))
		for _, ic := range idx.Columns {
			if ic != nil && ic.Name != "" {
				names = append(names, ic.Name)
			}
		}
		return len(names) != len(idx.Columns) || !indexColsCover(cols, names)
	}
	return false
}

// foreignKeyNamed reports whether tbl has a foreign key called name.
func foreignKeyNamed(tbl *Table, name string) bool {
	for _, con := range tbl.Constraints {
		if con != nil && con.Type == ConForeignKey && toLower(con.Name) == toLower(name) {
			return true
		}
	}
	return false
}

func (c *Catalog) alterDropColumn(tbl *Table, cmd *nodes.AlterTableCmd, actx *alterExecCtx) error {
	colKey := toLower(cmd.Name)
	if _, exists := tbl.colByName[colKey]; !exists {
		if cmd.IfExists {
			return nil
		}
		return errCantDropKey("COLUMN", cmd.Name)
	}
	idx := tbl.colByName[colKey]
	if tbl.Columns[idx].Hidden == ColumnHiddenSystem {
		return errCannotDropColumnFunctionalIndex(cmd.Name)
	}
	if len(tbl.Columns) == 1 && !actx.addsColumn {
		return errCantRemoveAllFields()
	}

	// A generated column that stays may not read it, unless the statement adds
	// another column of its name.
	for _, col := range tbl.Columns {
		if col.Generated != nil && !actx.redefined[toLower(col.Name)] && !tbl.replacedColumns[colKey] && generatedExprReferencesColumn(col.Generated.Expr, cmd.Name) {
			return errNoSuchColumn(tbl.Columns[idx].Name, "GENERATED ALWAYS AS")
		}
	}

	// Check if column is referenced by a foreign key constraint that is not
	// also dropped in the same ALTER TABLE. In place and with
	// foreign_key_checks=1, MariaDB 11.8.8 rejects dropping the backing index
	// first (1553); otherwise, or when no backing index exists, it reports 1828.
	for _, con := range tbl.Constraints {
		if con.Type == ConForeignKey && !actx.droppedFKs[toLower(con.Name)] {
			for _, col := range con.Columns {
				if toLower(col) == colKey {
					fkName := tbl.Database.Name + "/" + con.Name
					if actx.copies {
						fkName = con.Name
					} else if c.foreignKeyChecks && !tbl.replacedColumns[colKey] {
						if backing := findCoveringIndex(tbl, con.Columns); backing != nil {
							return errDropIndexFK(backing.Name)
						}
					}
					return &Error{
						Code:     1828,
						SQLState: "HY000",
						Message:  fmt.Sprintf("Cannot drop column '%s': needed in a foreign key constraint '%s'", cmd.Name, fkName),
					}
				}
			}
		}
	}

	// A column a composite PRIMARY KEY is built on cannot be dropped while
	// part of that key survives the statement: MariaDB answers 1072, "Key
	// column '<col>' doesn't exist in table", rather than rebuilding the key
	// over the columns that are left. Where the statement drops every part the
	// key goes with them and the drop is accepted — measured on
	// mariadb:11.8.8, `PRIMARY KEY (a,b)` with `DROP COLUMN a, DROP COLUMN b`
	// in either order, and `PRIMARY KEY (a,b,c)` with all three, while
	// dropping two of those three answers 1072 for the first of them. The
	// statement may also drop the key itself, and then the column goes with
	// it: `DROP COLUMN a, DROP PRIMARY KEY` is accepted whichever order the
	// clauses come in. A single-column primary key goes with its column, and a
	// key that is not the primary one is rebuilt over what is left.
	if !actx.dropsPK && !tbl.replacedColumns[colKey] {
		for _, idx := range tbl.Indexes {
			if !idx.Primary || len(idx.Columns) < 2 {
				continue
			}
			covers, survives, last := false, false, ""
			for _, ic := range idx.Columns {
				key := toLower(ic.Name)
				if key == colKey {
					covers = true
				}
				if actx.droppedColumns[key] {
					// The column named is the last part of the key the
					// statement drops, in the key's own order and not the
					// statement's: measured, `PRIMARY KEY (a,b,c,d)` reports
					// 'b' for `DROP COLUMN a, DROP COLUMN b` and 'c' for
					// `DROP COLUMN c, DROP COLUMN a`.
					last = ic.Name
					continue
				}
				survives = true
			}
			if covers && survives {
				return &Error{
					Code:     1072,
					SQLState: "42000",
					Message:  fmt.Sprintf("Key column '%s' doesn't exist in table", last),
				}
			}
		}
	}

	// The check the column carries goes with it; leaving it behind would name
	// a column the table no longer has. Measured on mariadb:11.8.8: after
	// `ALTER TABLE t DROP COLUMN j` the table reports no check.
	dropColumnCheck(tbl, cmd.Name)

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
		// Remove the column from this index, tracking whether any ordinary
		// (non-WITHOUT OVERLAPS) key part remains.
		newCols := make([]*IndexColumn, 0, len(idx.Columns))
		ordinaryRemaining := false
		for _, ic := range idx.Columns {
			if toLower(ic.Name) == colKey {
				continue
			}
			newCols = append(newCols, ic)
			if !ic.WithoutOverlaps {
				ordinaryRemaining = true
			}
		}
		if !ordinaryRemaining {
			// No ordinary key parts left — the index is empty, or only a
			// WITHOUT OVERLAPS period part remains (not a real key column).
			// Remove the index entirely, like MariaDB.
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

	// Clean up constraints that reference removed indexes. Only a constraint
	// an index holds up goes with it; a CHECK merely carrying an index's name
	// has nothing to do with it. Measured on mariadb:11.8.8: after
	// `CREATE TABLE t (a INT, j JSON, KEY j(a)); ALTER TABLE t DROP COLUMN a`
	// the json_valid check column j carries is still there, and so is
	// `CONSTRAINT ck CHECK (b > 0)` beside a `KEY ck(a)`.
	if len(removedIndexNames) > 0 {
		newConstraints := make([]*Constraint, 0, len(tbl.Constraints))
		for _, con := range tbl.Constraints {
			if con.Type != ConCheck &&
				(removedIndexNames[toLower(con.IndexName)] || removedIndexNames[toLower(con.Name)]) {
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
func (c *Catalog) alterModifyColumn(tbl *Table, cmd *nodes.AlterTableCmd, actx *alterExecCtx) error {
	if cmd.Column == nil {
		return nil
	}
	return c.alterReplaceColumn(tbl, cmd.Column.Name, cmd, actx)
}

// alterChangeColumn replaces a column (old name -> new name + new definition).
func (c *Catalog) alterChangeColumn(tbl *Table, cmd *nodes.AlterTableCmd, actx *alterExecCtx) error {
	if cmd.Column == nil {
		return nil
	}
	return c.alterReplaceColumn(tbl, cmd.Name, cmd, actx)
}

// alterReplaceColumn is the shared implementation for MODIFY and CHANGE COLUMN.
// oldName is the existing column to replace; cmd.Column defines the new column.
func (c *Catalog) alterReplaceColumn(tbl *Table, oldName string, cmd *nodes.AlterTableCmd, actx *alterExecCtx) error {
	plan := actx.charsetPlan
	colDef := cmd.Column
	// Whether a key covers the column is a question about the column being
	// replaced, not about the name the replacement carries: a CHANGE renames
	// it and the key follows. Measured on mariadb:11.8.8, after
	// `CREATE TABLE t (a DOUBLE AS (1) VIRTUAL, KEY (a))`:
	// `ALTER TABLE t CHANGE a b DOUBLE AS (RAND()) VIRTUAL` answers 1901,
	// where `CHANGE a b DOUBLE AS (2) VIRTUAL` is accepted and keeps
	// KEY `a` (`b`).
	indexed := indexedColumnsOf(tbl)
	if indexed[toLower(oldName)] {
		indexed[toLower(colDef.Name)] = true
	}
	if err := validateColumnDefSemantics(colDef, indexed); err != nil {
		return err
	}
	oldKey := toLower(oldName)
	idx, exists := tbl.colByName[oldKey]
	if !exists {
		return errNoSuchColumn(oldName, tbl.Name)
	}
	if cmd.After != "" && (toLower(cmd.After) == oldKey || !tableHasColumn(tbl, cmd.After)) {
		return errNoSuchColumn(cmd.After, tbl.Name)
	}

	// Check if new name conflicts with existing column (unless same).
	newKey := toLower(colDef.Name)
	if newKey != oldKey {
		if _, dup := tbl.colByName[newKey]; dup {
			return errDupColumn(colDef.Name)
		}
	}
	if !plan.hasConvert {
		if err := c.validateEnumSetValues(colDef, c.effectiveColumnCollation(tbl.Database, colDef, plan.tableCharset, plan.tableCollation)); err != nil {
			return err
		}
	}

	// A column goes in or out of VIRTUAL only by being dropped and added:
	// measured on mariadb:11.8.8, MODIFY over a VIRTUAL column to PERSISTENT
	// or to a plain column, and over a PERSISTENT or plain one to VIRTUAL,
	// answer 1907, where PERSISTENT and plain columns turn into each other.
	oldCol := tbl.Columns[idx]
	oldVirtual := oldCol.Generated != nil && !oldCol.Generated.Stored
	newVirtual := colDef.Generated != nil && !colDef.Generated.Stored
	if oldVirtual != newVirtual {
		return errGeneratedNotSupported()
	}
	// A replacement expression that reads the column itself is 4029 unless the
	// command turns a plain column into a generated one.
	if oldCol.Generated != nil || colDef.Generated == nil {
		if err := validateColumnSelfReference(actx.origDBName, actx.origTableName, colDef); err != nil {
			return err
		}
	}

	col := buildColumnFromDefInDB(tbl, actx.origDBName, colDef, plan.tableCharset, plan.tableCollation)
	// Every column of a PRIMARY KEY remains NOT NULL across MODIFY/CHANGE
	// unless the same ALTER drops the primary key (measured on mariadb:11.8.8).
	if !actx.dropsPK && columnInPrimaryKey(tbl, oldName) {
		col.Nullable = false
	}
	// The keys over the column hold its new definition to what they take, as
	// they hold a column they are added over: measured on mariadb:11.8.8,
	// MODIFY loc POINT NULL under a SPATIAL key is 1252, and MODIFY name INT
	// under a FULLTEXT one 1283. A key the statement drops, in either order,
	// holds it to nothing: MODIFY name INT, DROP INDEX ft runs.
	for _, idx := range tbl.Indexes {
		if actx.droppedKeys[toLower(idx.Name)] {
			continue
		}
		for _, ic := range idx.Columns {
			if ic == nil || !strings.EqualFold(ic.Name, oldName) {
				continue
			}
			switch {
			case idx.Fulltext && !isFulltextColumnType(col.DataType):
				return errCannotPartOfFulltext(col.Name)
			case idx.Spatial && isSpatialColumnType(col.DataType) && col.Nullable:
				return &Error{Code: 1252, SQLState: "42000", Message: "All parts of a SPATIAL index must be NOT NULL"}
			}
		}
	}
	if err := c.applyColumnEngineOptions(tbl, col, colDef); err != nil {
		return err
	}
	if col.AutoIncrement && tableHasOtherAutoIncrementColumn(tbl, oldName) {
		return errIncorrectAutoIncrementDefinition()
	}
	// The replacement is held to the same rule as a column added outright: a
	// materialized generated column cannot read a non-deterministic one.
	if col.Generated != nil && (col.Generated.Stored || indexed[toLower(col.Name)]) {
		if dep := nondeterministicDependency(tbl, col, nil); dep != "" {
			return errUnusableInGeneratedColumn(dep, col.Name)
		}
	}
	// So are the columns that read this one: replacing an expression can make
	// a materialized dependent invalid, and the table would then hold a schema
	// the server refuses. Measured on mariadb:11.8.8 with
	// `b DOUBLE AS (a) STORED` in place, `ALTER TABLE t MODIFY a DOUBLE AS
	// (RAND()) VIRTUAL` answers 1901 naming a, and so does the same table with
	// b VIRTUAL under a key, while an unmaterialized b takes it.
	//
	// The question is about the table as it would stand, so the column goes in
	// for the length of the check and comes back out. Nothing else has been
	// touched yet, so a refusal leaves the table as it was.
	if col.Generated != nil {
		prev := tbl.Columns[idx]
		tbl.Columns[idx] = col
		depErr := validateMaterializedGeneratedColumns(tbl, indexed)
		tbl.Columns[idx] = prev
		if depErr != nil {
			return depErr
		}
	}
	col.Position = idx + 1
	tbl.Columns[idx] = col

	// MODIFY and CHANGE replace the column's definition, so the check the old
	// definition carried goes with it and the new one's takes its place: the
	// CHECK it declares, or a JSON column's json_valid. Measured on
	// mariadb:11.8.8: `ALTER TABLE t MODIFY COLUMN a INT` against
	// `CREATE TABLE t (a INT CHECK (a > 0))` leaves no check,
	// `ALTER TABLE t MODIFY COLUMN j JSON` against
	// `CREATE TABLE t (j JSON CHECK (j IS NOT NULL))` replaces that check
	// with json_valid(`j`), and MODIFY age INT CHECK (age > 1) prints `age`
	// int(11) DEFAULT NULL CHECK (`age` > 1).
	checkName := func(cc *nodes.ColumnConstraint) string {
		if cc.Name != "" {
			return cc.Name
		}
		return colDef.Name
	}
	for _, cc := range colDef.Constraints {
		if cc == nil || cc.Type != nodes.ColConstrCheck {
			continue
		}
		if err := validateColumnCheckReferences(colDef.Name, checkName(cc), cc.Expr); err != nil {
			tbl.Columns[idx] = oldCol
			return err
		}
	}
	dropColumnCheck(tbl, oldName)
	declared := false
	for _, cc := range colDef.Constraints {
		if cc == nil || cc.Type != nodes.ColConstrCheck {
			continue
		}
		conName := checkName(cc)
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:        conName,
			Type:        ConCheck,
			Table:       tbl,
			Column:      colDef.Name,
			CheckExpr:   nodeToSQL(cc.Expr),
			checkRefs:   checkExprRefs(cc.Expr),
			checkSrc:    newExprSource(cc.Expr),
			NotEnforced: cc.NotEnforced,
		})
		declared = true
	}
	if col.IsJSON && !declared {
		tbl.Constraints = append(tbl.Constraints, jsonValidConstraint(col))
	}

	// Update index/constraint column references if name changed.
	if colDef.Name != oldCol.Name {
		updateColumnRefsInIndexes(tbl, oldCol.Name, colDef.Name)
	}

	rebuildColIndex(tbl)
	dropNeedlessPrefixes(tbl, col)
	if err := c.addColumnKeys(tbl, col, colDef, actx); err != nil {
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
// the column's type takes none (mariadb:11.8.8).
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

// alterAddConstraint adds a constraint or index to the table.
// checkAddIfNotExistsTwice answers for what IF NOT EXISTS does not cover. The clause looks at
// the table as it was when the statement began, so a primary key or CHECK the statement also
// adds is not there to find and the two fail, in either order, where a table that has the key
// makes the clause a note. A second index of a name goes as a note too, but only of its own kind:
// mariadb:11.8.8 answers 1061 for ADD INDEX i (a), ADD UNIQUE IF NOT EXISTS i (a) and for the two
// the other way round, and runs ADD INDEX i (a), ADD KEY IF NOT EXISTS i (a) (read on 2026-11-05).
func checkAddIfNotExistsTwice(tbl *Table, cmds []*nodes.AlterTableCmd) error {
	var primaries int
	checks := make(map[string]bool)
	kinds := make(map[string]nodes.ConstraintType)
	see := func(con *nodes.Constraint) error {
		if con.IfNotExists && addedConstraintExists(tbl, con, extractColumnNames(con)) {
			return nil
		}
		switch con.Type {
		case nodes.ConstrPrimaryKey:
			if primaries++; primaries > 1 {
				return errMultiplePriKey()
			}
		case nodes.ConstrCheck:
			if con.Name == "" {
				return nil
			}
			name := toLower(con.Name)
			if checks[name] {
				return &Error{Code: ErrFKDupName, SQLState: "HY000", Message: fmt.Sprintf("Duplicate CHECK constraint name '%s'", con.Name)}
			}
			checks[name] = true
		case nodes.ConstrForeignKey:
		default:
			name := con.Name
			if name == "" {
				return nil
			}
			key := toLower(name)
			if kind, added := kinds[key]; added && kind != con.Type {
				return errDupKeyName(name)
			}
			kinds[key] = con.Type
		}
		return nil
	}
	for _, cmd := range cmds {
		if cmd.Constraint != nil {
			if err := see(cmd.Constraint); err != nil {
				return err
			}
		}
		for _, con := range cmd.Constraints {
			if err := see(con); err != nil {
				return err
			}
		}
		// A column's own PRIMARY KEY counts too, in ADD, MODIFY and CHANGE: ALTER TABLE t ADD b
		// INT PRIMARY KEY, ADD PRIMARY KEY IF NOT EXISTS (a) is 1068 in either order.
		// A column the table already holds is not read for its keys at all: the
		// duplicate name answers 1060 first, measured on mariadb:11.8.8, where
		// `ALTER TABLE a ADD a INT KEY KEY` over a table that has a answers 1060
		// and the same statement over one that does not answers 1068.
		columns := cmd.Columns
		if cmd.Column != nil {
			columns = append([]*nodes.ColumnDef{cmd.Column}, columns...)
		}
		for _, col := range columns {
			// A plain ADD of a column the table already holds fails 1060 before
			// its keys are read (measured on mariadb:11.8.8), where MODIFY,
			// CHANGE and ADD IF NOT EXISTS — which leaves the column as it is —
			// still count them.
			if col == nil || (cmd.Type == nodes.ATAddColumn && !cmd.IfNotExists && tableHasColumn(tbl, col.Name)) {
				continue
			}
			for _, cc := range col.Constraints {
				if cc.Type == nodes.ColConstrPrimaryKey {
					if primaries++; primaries > 1 {
						return errMultiplePriKey()
					}
				}
			}
		}
	}
	return nil
}

// addedConstraintExists reports whether ADD ... IF NOT EXISTS finds what it would add,
// which makes the clause a note and leaves the table as it was, ahead of every other check:
// mariadb:11.8.8 runs `ADD INDEX IF NOT EXISTS k (nosuch)` where k exists and answers 1072
// where it does not (read on 2026-11-05). What it looks for depends on the kind:
//
//   - a primary key looks for any primary key;
//   - a CHECK looks for a check constraint of the name;
//   - a foreign key looks for a foreign key on this table named after the name that follows
//     FOREIGN KEY, else the symbol, else its first column (see fkIfNotExistsName). The
//     symbol is not looked at when both are written, so `CONSTRAINT fky FOREIGN KEY IF NOT
//     EXISTS fkw` on a table with fky is 1005;
//   - any other key looks for an index of its name, which left out is its first column's:
//     `ADD UNIQUE IF NOT EXISTS (a)` is a note beside `KEY a (a)`.
func addedConstraintExists(tbl *Table, con *nodes.Constraint, cols []string) bool {
	switch con.Type {
	case nodes.ConstrPrimaryKey:
		for _, idx := range tbl.Indexes {
			if idx.Primary {
				return true
			}
		}
		return false
	case nodes.ConstrCheck:
		// A check that belongs to a column does not occupy the name, so
		// IF NOT EXISTS over a JSON column's own name still adds the
		// statement's check. See checkConstraintNameExists.
		for _, existing := range tbl.Constraints {
			if existing.Type == ConCheck && !isColumnCheck(existing) &&
				toLower(existing.Name) == toLower(con.Name) {
				return true
			}
		}
		return false
	case nodes.ConstrForeignKey:
		// A foreign key of the name is what it looks for, on this table. An index of the
		// name is not: with KEY k on t, ADD FOREIGN KEY IF NOT EXISTS k (b) REFERENCES r (id)
		// adds it on 11.8.8.
		name := fkIfNotExistsName(con, cols)
		return name != "" && foreignKeyNamed(tbl, name)
	}
	name := con.Name
	if name == "" && len(cols) > 0 {
		name = cols[0]
	}
	return name != "" && indexNameExists(tbl, name)
}

// fkIfNotExistsName is the name ADD FOREIGN KEY IF NOT EXISTS looks for: the
// name after FOREIGN KEY, else the symbol, else the first column, which
// handle_if_exists_options (sql/sql_table.cc, mariadb-11.8.8) takes for an
// unnamed key of any kind. It is compared with the names of the foreign keys,
// not with their columns: on mariadb:11.8.8, over a table with CONSTRAINT a
// FOREIGN KEY (a), ADD FOREIGN KEY IF NOT EXISTS (a) and (a, d) are notes,
// and ADD FOREIGN KEY IF NOT EXISTS (d) and CONSTRAINT zz FOREIGN KEY IF NOT
// EXISTS (a) add a key.
func fkIfNotExistsName(con *nodes.Constraint, cols []string) string {
	switch {
	case con.IndexName != "":
		return con.IndexName
	case con.Name != "":
		return con.Name
	case len(cols) > 0:
		return cols[0]
	}
	return ""
}

// validateAddedKeyColumns refuses a key part that names a column the table
// does not have: mariadb:11.8.8 answers 1072 for ADD KEY, FULLTEXT, SPATIAL,
// UNIQUE and FOREIGN KEY alike. A functional part is an expression, and a
// WITHOUT OVERLAPS part names the application-time period; neither is a
// column, and the checks that judge them run later.
func validateAddedKeyColumns(tbl *Table, cols []*nodes.IndexColumn) error {
	for _, ic := range cols {
		if ic == nil || ic.Functional || ic.WithoutOverlaps {
			continue
		}
		ref, ok := ic.Expr.(*nodes.ColumnRef)
		if !ok || tbl.GetColumn(ref.Column) != nil {
			continue
		}
		// A part with no position did not come from SQL: LoadMetadata keeps a
		// key expression it could not parse as a name, so that the index still
		// installs, and that name is no column the statement failed to find.
		if ref.Loc.End == 0 {
			continue
		}
		return errKeyColumnDoesNotExist(ref.Column)
	}
	return nil
}

func (c *Catalog) alterAddConstraint(tbl *Table, cmd *nodes.AlterTableCmd, declaredChecks map[string]bool, actx *alterExecCtx) error {
	con := cmd.Constraint
	if con == nil {
		return nil
	}

	cols := extractColumnNames(con)
	if actx.skippedKeys[con] || (con.IfNotExists && addedConstraintExists(tbl, con, cols)) {
		return nil
	}
	if err := validateKeyPartPrefixes(con.IndexColumns, con.Type == nodes.ConstrSpatialIndex); err != nil {
		return err
	}
	// A FULLTEXT key's parser is looked up before its columns: mariadb:11.8.8
	// answers 1128 for `ADD FULLTEXT(a) WITH PARSER a` even where a is not a
	// column, and 1072 only for a key without a parser.
	if con.Type == nodes.ConstrFulltextIndex {
		if err := validateFulltextParser(con.IndexOptions); err != nil {
			return err
		}
	}
	if err := validateAddedKeyColumns(tbl, con.IndexColumns); err != nil {
		return err
	}
	// A type the server answers 1210 for is refused after the key's columns and
	// name and before a repeated column: measured on mariadb:11.8.8,
	// `ADD KEY z USING RTREE(a)` answers 1210 where `ADD KEY z USING
	// RTREE(nosuch)` answers 1072, `ADD KEY z USING RTREE(a(1))` over an INT a
	// 1089, `ADD KEY a USING RTREE(a)` over a table holding key a 1061, and
	// `ADD KEY z USING RTREE(a, a)` 1210.
	typeErr := validateKeyTypeArguments(resolveConstraintIndexType(con))

	switch con.Type {
	case nodes.ConstrPrimaryKey:
		// Check for duplicate PK.
		for _, idx := range tbl.Indexes {
			if idx.Primary {
				return errMultiplePriKey()
			}
		}
		if err := checkNameLength(con.Name); err != nil {
			return err
		}
		idxCols := buildIndexColumns(con)
		if err := validatePrimaryKeyColumns(tbl, cols); err != nil {
			return err
		}
		// The key's parts are held to their types before a repeated name is 1060:
		// measured on mariadb:11.8.8, `PRIMARY KEY (a(1), a)` over an INT column
		// answers 1089 and `PRIMARY KEY (a)` over a TEXT one 1170.
		if err := validateIndexColumns(tbl, idxCols, false, false); err != nil {
			return err
		}
		if typeErr != nil {
			return typeErr
		}
		if err := validateNoRepeatedKeyColumns(idxCols); err != nil {
			return err
		}
		dropImplicitFKIndexesCoveredBy(tbl, idxCols, "", false, false, false)
		// Mark PK columns as NOT NULL.
		for _, colName := range cols {
			col := tbl.GetColumn(colName)
			if col != nil {
				col.Nullable = false
			}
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
		// The ALTER's snapshot puts the columns back: MariaDB 11.8.8 leaves
		// them nullable.
		if !pkIdx.Visible {
			if !actx.keptKeys.added[con] {
				return errPKIndexCantBeIgnored()
			}
			pkIdx.Visible = true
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
		idxCols := buildIndexColumns(con)
		idxName := con.Name
		if idxName != "" {
			if err := validateNonPrimaryIndexName(idxName); err != nil {
				return err
			}
		}
		long, err := validateUniqueIndexColumns(tbl, idxCols)
		if err != nil {
			return err
		}
		resolvedType := resolveConstraintIndexType(con)
		if long {
			resolvedType = "HASH"
		}
		dropImplicitFKIndexesCoveredBy(tbl, idxCols, resolvedType, false, false, false)
		if idxName == "" && len(cols) > 0 {
			idxName = allocIndexName(tbl, cols[0])
		} else if idxName != "" && indexNameExists(tbl, idxName) {
			return errDupKeyName(idxName)
		}
		if typeErr != nil {
			return typeErr
		}
		if err := validateNoRepeatedKeyColumns(idxCols); err != nil {
			return err
		}
		uqIdx := &Index{
			Name:      idxName,
			Table:     tbl,
			Columns:   idxCols,
			Unique:    true,
			IndexType: resolvedType,
			Visible:   true,
		}
		applyIndexOptions(uqIdx, con.IndexOptions)
		tbl.Indexes = append(tbl.Indexes, uqIdx)
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:      idxName,
			Type:      ConUniqueKey,
			Table:     tbl,
			Columns:   cols,
			IndexName: idxName,
		})

	case nodes.ConstrForeignKey:
		if err := checkNameLength(fkName(con)); err != nil {
			return err
		}
		conName := fkName(con)
		if conName == "" {
			conName = fmt.Sprintf("%s_ibfk_%d", tbl.Name, max(actx.fkNumber, nextFKGeneratedNumber(tbl, tbl.Name)))
		}
		if err := addedForeignKeyNameFails(tbl, conName, cols, actx); err != nil {
			return err
		}
		if actx.keepsFKs && (foreignKeyConstraintNameExists(tbl.Database, nil, conName) || c.foreignKeyChecks && actx.droppedFKs[toLower(conName)]) {
			return errFKNameTaken(tbl.Database.Name, tbl.Name)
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
			RefColumns:  refColumnsOrDefault(con.RefColumns, cols),
			OnDelete:    refActionToString(con.OnDelete),
			OnUpdate:    refActionToString(con.OnUpdate),
		}
		// The backing index a foreign key brings with it materializes a
		// VIRTUAL generated column as any other key does, so the column is
		// held to the same rule: measured on mariadb:11.8.8,
		// `ALTER TABLE t ADD CONSTRAINT fk FOREIGN KEY (a) REFERENCES p(a)`
		// over `a DOUBLE AS (RAND()) VIRTUAL` answers 1901, and over a column
		// reading one it names that column. Prefix lengths (1089) and repeated
		// columns (1060) are judged before parent lookup (1005) too.
		fkIdxCols := buildIndexColumns(con)
		if err := validateIndexColumns(tbl, fkIdxCols, false, false); err != nil {
			return err
		}
		if err := validateNoRepeatedKeyColumns(fkIdxCols); err != nil {
			return err
		}
		// The key a foreign key brings is generated, as the one an earlier
		// foreign key left is, and of two generated keys over the same columns
		// MariaDB keeps the later (mysql_prepare_create_table,
		// sql/sql_table.cc, mariadb-11.8.8): over a table whose KEY a (a) came
		// with CONSTRAINT a FOREIGN KEY (a), mariadb:11.8.8 leaves KEY zz (a)
		// alone after ADD CONSTRAINT zz FOREIGN KEY (a). An explicit key over
		// the columns still backs it, and no generated one is ever covered by
		// another, so one that is not over the same columns is longer and kept.
		covering := findCoveringIndex(tbl, cols)
		makesKey := covering == nil || covering.Implicit && len(covering.Columns) == len(cols)
		// A key it makes under a name another key holds is 1061, ahead of the
		// referenced table and behind a column count that does not match it:
		// on mariadb:11.8.8 over a table with KEY idx_d (d), ADD CONSTRAINT
		// idx_d FOREIGN KEY (a) REFERENCES nosuch (b) is 1061, the same over
		// (b, d) REFERENCES parent (b) is 1239, and over (d) it runs.
		if makesKey && len(fkCon.RefColumns) == len(cols) {
			if name := fkName(con); name != "" && keepsIndexNamed(tbl, name, fkIdxCols) {
				return errDupKeyName(name)
			}
		}
		// Validate FK before adding (unless foreign_key_checks=0).
		db := tbl.Database
		if c.foreignKeyChecks && actx.keepsFKs {
			if err := c.validateSingleFK(db, tbl, fkCon); err != nil {
				return err
			}
		}
		if actx.keepsFKs {
			tbl.Constraints = append(tbl.Constraints, fkCon)
		}
		if makesKey {
			dropImplicitFKIndexesCoveredBy(tbl, fkIdxCols, "", false, false, false)
		}
		ensureFKBackingIndex(tbl, fkName(con), cols, fkIdxCols)

	case nodes.ConstrCheck:
		conName := con.Name
		if conName == "" {
			conName = allocCheckName(tbl.Database, tbl, declaredChecks)
		}
		if checkConstraintNameExists(tbl.Database, tbl, conName) {
			return errCheckConstraintDupName(conName)
		}
		if err := checkNameLength(conName); err != nil {
			return err
		}
		if err := validateCheckExpr(conName, con.Expr); err != nil {
			return err
		}
		actx.checkNames[con] = conName
		// Column references in con.Expr are checked against the table the whole
		// atomic ALTER leaves (validateAlteredColumnExprColumns), so `ADD CHECK
		// (e > 0), ADD e INT` runs.
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:        conName,
			Type:        ConCheck,
			Table:       tbl,
			CheckExpr:   nodeToSQL(con.Expr),
			checkRefs:   checkExprRefs(con.Expr),
			checkSrc:    newExprSource(con.Expr),
			NotEnforced: con.NotEnforced,
		})

	case nodes.ConstrIndex:
		idxCols := buildIndexColumns(con)
		idxName := con.Name
		if idxName != "" {
			if err := validateNonPrimaryIndexName(idxName); err != nil {
				return err
			}
		}
		dropImplicitFKIndexesCoveredBy(tbl, idxCols, resolveConstraintIndexType(con), false, false, false)
		if idxName == "" && len(cols) > 0 {
			idxName = allocIndexName(tbl, cols[0])
		} else if idxName != "" && indexNameExists(tbl, idxName) {
			return errDupKeyName(idxName)
		}
		if err := autoPrefixTextKey(tbl, idxCols); err != nil {
			return err
		}
		if err := validateIndexColumns(tbl, idxCols, false, false); err != nil {
			return err
		}
		if typeErr != nil {
			return typeErr
		}
		if err := validateNoRepeatedKeyColumns(idxCols); err != nil {
			return err
		}
		keyIdx := &Index{
			Name:      idxName,
			Table:     tbl,
			Columns:   idxCols,
			IndexType: resolveConstraintIndexType(con),
			Visible:   true,
		}
		// The CREATE TABLE path reads these; this one used to drop them, so an index
		// added by ALTER lost its comment and block size.
		applyIndexOptions(keyIdx, con.IndexOptions)
		tbl.Indexes = append(tbl.Indexes, keyIdx)

	case nodes.ConstrFulltextIndex:
		// The key's columns are checked before its name: mariadb:11.8.8
		// answers 1283 for a FULLTEXT key on an INT column ahead of 1061 for a
		// name another key has.
		idxName := con.Name
		if idxName == "" && len(cols) > 0 {
			idxName = allocIndexName(tbl, cols[0])
		} else if idxName != "" {
			if err := validateNonPrimaryIndexName(idxName); err != nil {
				return err
			}
		}
		idxCols := buildIndexColumns(con)
		if err := validateFulltextParser(con.IndexOptions); err != nil {
			return err
		}
		if err := validateFulltextColumns(tbl, idxCols); err != nil {
			return err
		}
		if con.Name != "" && indexNameExists(tbl, idxName) {
			return errDupKeyName(idxName)
		}
		if err := validateNoRepeatedKeyColumns(idxCols); err != nil {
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

	case nodes.ConstrVector:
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
		idxCols := buildIndexColumns(con)
		if err := validateVectorIndex(tbl, idxCols); err != nil {
			return err
		}
		if err := validateNoRepeatedKeyColumns(idxCols); err != nil {
			return err
		}
		vecIdx := &Index{
			Name:      idxName,
			Table:     tbl,
			Columns:   idxCols,
			Vector:    true,
			IndexType: "VECTOR",
			Visible:   true,
		}
		applyIndexOptions(vecIdx, con.IndexOptions)
		tbl.Indexes = append(tbl.Indexes, vecIdx)

	case nodes.ConstrSpatialIndex:
		// The key's columns are checked before its name, as for FULLTEXT:
		// mariadb:11.8.8 answers 1210 for a SPATIAL key on an INT column ahead
		// of 1061.
		idxName := con.Name
		if idxName == "" && len(cols) > 0 {
			idxName = allocIndexName(tbl, cols[0])
		} else if idxName != "" {
			if err := validateNonPrimaryIndexName(idxName); err != nil {
				return err
			}
		}
		idxCols := buildIndexColumns(con)
		if err := validateIndexColumns(tbl, idxCols, false, true); err != nil {
			return err
		}
		if con.Name != "" && indexNameExists(tbl, idxName) {
			return errDupKeyName(idxName)
		}
		if err := validateNoRepeatedKeyColumns(idxCols); err != nil {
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
func (c *Catalog) alterDropIndex(tbl *Table, cmd *nodes.AlterTableCmd, actx *alterExecCtx) error {
	name := cmd.Name
	key := toLower(name)

	found := false
	droppedName := name
	for i, idx := range tbl.Indexes {
		if toLower(idx.Name) == key {
			droppedName = idx.Name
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
		return errCantDropKey("INDEX", name)
	}
	if actx != nil {
		actx.droppedIndexes = append(actx.droppedIndexes, droppedName)
	}

	// Also remove any constraint that references this index.
	for i, con := range tbl.Constraints {
		if constraintOfIndex(con, key) {
			tbl.Constraints = append(tbl.Constraints[:i], tbl.Constraints[i+1:]...)
			break
		}
	}

	return nil
}

// dropColumnCheck removes the check a column carries, which goes with the
// column: dropped with it, and replaced along with its definition. Measured on
// mariadb:11.8.8: after `ALTER TABLE t DROP COLUMN j` a JSON column's
// json_valid check is gone, and `ALTER TABLE t MODIFY COLUMN a INT` against
// `CREATE TABLE t (a INT CHECK (a > 0))` leaves no check behind — the new
// definition declares none, so the column has none.
//
// It finds the check by the column it belongs to rather than by its name,
// which can have moved on: measured, after `ALTER TABLE t RENAME COLUMN j TO
// z` the check reads json_valid(`z`) while its name stays j.
func dropColumnCheck(tbl *Table, colName string) {
	key := toLower(colName)
	kept := tbl.Constraints[:0]
	for _, con := range tbl.Constraints {
		if isColumnCheck(con) && toLower(con.Column) == key {
			continue
		}
		kept = append(kept, con)
	}
	tbl.Constraints = kept
}

// moveColumnChecks follows a renamed column: the check it carries belongs to
// it, so the ownership moves to the new name. Every check the column carries
// moves, not only the json_valid one the catalog wrote — ownership left behind
// would make the check the next column of that name's, and go with that one
// when it is dropped.
//
// The name stays as it was: measured on mariadb:11.8.8, after
// `CREATE TABLE t (a INT CHECK (a > 0)); ALTER TABLE t RENAME COLUMN a TO z`
// the check is written on z and reads CHECK (`z` > 0), while
// information_schema.CHECK_CONSTRAINTS still calls it a — and still a after
// a second rename to w. A JSON column's check behaves the same way.
//
// The json_valid check, which the catalog wrote itself, is written anew here;
// renameCheckColumnRefs rewrites what a declared check reads, as the server
// turns CHECK (`a` > 0) into CHECK (`z` > 0).
//
// Checks are found by the column they belong to, since another constraint may
// carry the old name.
func moveColumnChecks(tbl *Table, oldName, newName string) {
	key := toLower(oldName)
	for _, con := range tbl.Constraints {
		if !isColumnCheck(con) || toLower(con.Column) != key {
			continue
		}
		con.Column = newName
		if con.Implicit {
			con.CheckExpr = "json_valid(" + quoteIdent(newName) + ")"
		}
	}
}

// indexedColumnsOf returns the lowercased names of the columns the table's
// indexes cover.
func indexedColumnsOf(tbl *Table) map[string]bool {
	out := make(map[string]bool)
	if tbl == nil {
		return out
	}
	for _, idx := range tbl.Indexes {
		for _, ic := range idx.Columns {
			out[toLower(ic.Name)] = true
		}
	}
	return out
}

// alterDropConstraint removes a constraint by name.
func (c *Catalog) alterDropConstraint(tbl *Table, cmd *nodes.AlterTableCmd, actx *alterExecCtx) error {
	name := cmd.Name
	key := toLower(name)

	found := false
	isForeignKey := false
	for i, con := range tbl.Constraints {
		if toLower(con.Name) != key {
			continue
		}
		// A check that belongs to a column carries the column's name but is
		// not a constraint the statement can name: measured on
		// mariadb:11.8.8, the server answers 1091 both for
		// `ALTER TABLE t DROP CONSTRAINT j` on a JSON column `j` and for
		// `ALTER TABLE t DROP CONSTRAINT a` against
		// `CREATE TABLE t (a INT CHECK (a > 0))`. Such a check goes only with
		// its column.
		if isColumnCheck(con) || cmd.DropForeignKey && con.Type != ConForeignKey {
			continue
		}
		isForeignKey = (con.Type == ConForeignKey)
		tbl.Constraints = append(tbl.Constraints[:i], tbl.Constraints[i+1:]...)
		found = true
		break
	}

	if !found {
		if cmd.IfExists {
			return nil
		}
		return errNoConstraintToDrop(cmd)
	}

	// For FK constraints, MySQL keeps the backing index when dropping the FK.
	// For other constraints (e.g., PRIMARY KEY), also remove the corresponding index.
	if !isForeignKey {
		for i, idx := range tbl.Indexes {
			if toLower(idx.Name) == key {
				if actx != nil {
					actx.droppedIndexes = append(actx.droppedIndexes, idx.Name)
				}
				tbl.Indexes = append(tbl.Indexes[:i], tbl.Indexes[i+1:]...)
				break
			}
		}
	}

	return nil
}

// alterRenameColumn changes a column name in-place.
func (c *Catalog) alterRenameColumn(tbl *Table, cmd *nodes.AlterTableCmd) error {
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

	renameColumn(tbl, tbl.Columns[idx], cmd.NewName)
	return nil
}

// renameColumn gives a column of tbl a new name, which its keys, checks,
// generated columns, partitioning and periods follow.
func renameColumn(tbl *Table, col *Column, to string) {
	from := col.Name
	col.Name = to
	updateColumnRefsInIndexes(tbl, from, to)
	for _, name := range []*string{&tbl.PeriodStartCol, &tbl.PeriodEndCol, &tbl.AppPeriodStartCol, &tbl.AppPeriodEndCol} {
		if strings.EqualFold(*name, from) {
			*name = to
		}
	}
	rebuildColIndex(tbl)
}

// alterRenameIndex changes an index name in-place.
func (c *Catalog) alterRenameIndex(tbl *Table, cmd *nodes.AlterTableCmd) error {
	oldKey := toLower(cmd.Name)
	newKey := toLower(cmd.NewName)

	// The key the statement renames is looked up before the name it gives is
	// judged: measured on mariadb:11.8.8, `ALTER TABLE a RENAME KEY a TO idx_d`
	// over a table holding idx_d alone answers 1176, not 1061, so a missing key
	// is the answer whatever the new name holds.
	var found *Index
	for _, idx := range tbl.Indexes {
		if toLower(idx.Name) == oldKey {
			found = idx
			break
		}
	}
	if found == nil {
		return errKeyDoesNotExist(cmd.Name, tbl.Name)
	}

	if newKey != oldKey {
		if err := validateNonPrimaryIndexName(cmd.NewName); err != nil {
			return err
		}
		if indexNameExists(tbl, cmd.NewName) {
			return errDupKeyName(cmd.NewName)
		}
	}

	renameIndex(tbl, found, cmd.NewName)
	// One a foreign key brought with it is the table's own from here.
	found.Implicit = false
	return nil
}

// renameIndex gives an index of tbl a new name, with the constraint it holds up.
func renameIndex(tbl *Table, idx *Index, to string) {
	from := toLower(idx.Name)
	idx.Name = to
	if toLower(to) != from {
		renameFunctionalIndexHiddenColumns(tbl, idx, to)
	}
	for _, con := range tbl.Constraints {
		if toLower(con.IndexName) == from {
			con.IndexName, con.Name = to, to
		}
	}
}

// alterRenameTable moves a table to a new name.
func (c *Catalog) alterRenameTable(db *Database, tbl *Table, cmd *nodes.AlterTableCmd) error {
	newTable := cmd.NewTable
	if newTable == nil {
		newTable = &nodes.TableRef{Name: cmd.NewName}
	}
	resolve := c.resolveDatabase
	if tbl.Temporary {
		resolve = c.temporaryDatabase
	}
	newDB, err := resolve(newTable.Schema)
	if err != nil {
		return err
	}
	newName := newTable.Name
	// The table leaves the database it is in now, which an earlier rename in
	// the same statement may already have changed: db is where the statement
	// started. Deleting from db instead left the intermediate destination's
	// entry behind, so `ALTER TABLE d.t RENAME TO e.u, RENAME TO e.v` would
	// have left both e.u and e.v pointing at the table; MariaDB 11.8.8 runs
	// that statement and ends with e.v alone (read on 2026-11-04).
	oldDB := db
	if tbl.Database != nil {
		oldDB = tbl.Database
	}
	newKey := toLower(newName)
	oldKey := toLower(tbl.Name)

	// Tables, views and sequences share one name space.
	if (newDB != oldDB || newKey != oldKey) && (newDB.Tables[newKey] != nil || newDB.Views[newKey] != nil || newDB.Sequences[newKey] != nil) {
		return errDupTable(newName)
	}

	oldName := tbl.Name
	delete(oldDB.Tables, oldKey)
	tbl.rename(newName)
	tbl.Database = newDB
	newDB.Tables[newKey] = tbl
	if oldDB == newDB {
		renameTableTriggers(oldDB, oldName, newName)
	}
	return nil
}

// alterTableOption applies a table option (ENGINE, CHARSET, etc.).
func (c *Catalog) alterTableOption(tbl *Table, cmd *nodes.AlterTableCmd, plan alterCharsetPlan) error {
	opt := cmd.Option
	if opt == nil {
		return nil
	}

	// An engine-defined option is the engine's by its form, whatever its name.
	if opt.EngineDefined {
		return c.setEngineOption(tbl, opt.Name, opt.Value, opt.StringValue)
	}
	switch toLower(opt.Name) {
	case "engine":
		if shipsEngine(opt.Value) {
			tbl.Engine = canonicalEngineName(opt.Value)
		}
	case "charset", "character set", "default charset", "default character set",
		"collate", "default collate":
		tbl.Charset = plan.tableCharset
		tbl.Collation = plan.tableCollation
	case "comment":
		tbl.Comment = opt.Value
	case "auto_increment":
		fmt.Sscanf(opt.Value, "%d", &tbl.AutoIncrement)
	case "row_format":
		// DEFAULT clears the option: MariaDB prints no ROW_FORMAT for
		// `ALTER TABLE a ROW_FORMAT DEFAULT`, measured on mariadb:11.8.8.
		tbl.RowFormat = canonicalRowFormat(opt.Value)
	case "key_block_size":
		fmt.Sscanf(opt.Value, "%d", &tbl.KeyBlockSize)
	case "compression", "encryption":
		// Options of MySQL's, which are an engine's on MariaDB and no engine of
		// its takes.
		return c.setEngineOption(tbl, opt.Name, opt.Value, true)
	case "stats_persistent":
		tbl.StatsPersistent = opt.Value
	case "stats_auto_recalc":
		tbl.StatsAutoRecalc = opt.Value
	case "stats_sample_pages":
		tbl.StatsSamplePages = opt.Value
	case "min_rows":
		tbl.MinRows = canonicalRows(opt.Value)
	case "max_rows":
		tbl.MaxRows = canonicalRows(opt.Value)
	case "avg_row_length":
		tbl.AvgRowLength = opt.Value
	case "tablespace":
		// MariaDB 11.8.8 accepts the option and prints no TABLESPACE for it,
		// so the catalog keeps none. Measured on `ALTER TABLE a TABLESPACE a`
		// and on a CREATE TABLE with it.
	case "pack_keys":
		tbl.PackKeys = opt.Value
	case "checksum", "table_checksum":
		tbl.Checksum = normalizedChecksum(opt.Value)
	case "delay_key_write":
		tbl.DelayKeyWrite = opt.Value
	case "page_checksum":
		tbl.PageChecksum = choiceValue(opt.Value)
	case "transactional":
		tbl.Transactional = choiceValue(opt.Value)
	case "sequence":
		if opt.Value == "1" {
			if tbl.Partitioning != nil {
				return &Error{Code: 1478, SQLState: "HY000", Message: "Table storage engine 'partition' does not support the create option 'SEQUENCE'"}
			}
			return errTableIsNoSequence(tbl)
		}
	}
	return nil
}

// alterColumnDefault sets or drops the default on an existing column.
func (c *Catalog) alterColumnDefault(tbl *Table, cmd *nodes.AlterTableCmd, actx *alterExecCtx) error {
	colKey := toLower(cmd.Name)
	idx, exists := tbl.colByName[colKey]
	if !exists {
		return errNoSuchColumn(cmd.Name, tbl.Name)
	}

	col := tbl.Columns[idx]
	if cmd.DefaultExpr != nil {
		// A default expression that reads the column it defaults is 4029, after
		// the column is known to exist (1054).
		key := toLower(col.Name)
		for _, ref := range tableColumnRefs(actx.origDBName, actx.origTableName, cmd.DefaultExpr) {
			if toLower(ref) == key {
				return errUninitializedField(col.Name, col.Name)
			}
		}
		if err := validateDefaultExprForExistingColumn(col, cmd.DefaultExpr); err != nil {
			return err
		}
		seqDB := actx.origDBName
		if seqDB == "" && tbl.Database != nil {
			seqDB = tbl.Database.Name
		}
		setColumnDefaultFromExpr(col, qualifySequenceCallsInDB(cmd.DefaultExpr, seqDB))
	} else {
		// DROP DEFAULT — MySQL shows no default at all (not even DEFAULT NULL).
		col.Default = nil
		col.DefaultKind = ColumnDefaultNone
		col.DefaultDropped = true
	}
	return nil
}

// alterIndexVisibility toggles the Visible flag on an index.
// alterIndexVisibility applies ALTER {INDEX | KEY} [IF EXISTS] name [NOT]
// IGNORED. checkAlterIndexIgnorability has held the name to the table the
// statement found and dropped the IF EXISTS commands that name no index of
// it, so an index missing here went with another command of the statement,
// which MariaDB 11.8.8 answers with 1176, IF EXISTS or not.
func (c *Catalog) alterIndexVisibility(tbl *Table, cmd *nodes.AlterTableCmd, visible bool) error {
	key := toLower(cmd.Name)
	for _, idx := range tbl.Indexes {
		if toLower(idx.Name) == key {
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

func buildColumnFromDefInDB(tbl *Table, seqDBName string, colDef *nodes.ColumnDef, defaultCharset, defaultCollation string) *Column {
	if seqDBName == "" && tbl != nil && tbl.Database != nil {
		seqDBName = tbl.Database.Name
	}
	col := &Column{
		Name:     colDef.Name,
		Nullable: true,
	}

	// Type info.
	if colDef.TypeName != nil {
		col.DataType = normalizedColumnDataType(colDef.TypeName)
		// BOOLEAN is TINYINT(1), stored as CREATE TABLE stores it.
		if col.DataType == "boolean" || col.DataType == "bool" {
			col.DataType = "tinyint"
		}
		col.ColumnType = formatColumnType(colDef.TypeName)
		// SERIAL is BIGINT UNSIGNED NOT NULL AUTO_INCREMENT, as it is on the
		// CREATE TABLE path; the caller adds its unique key.
		if strings.EqualFold(colDef.TypeName.Name, "serial") {
			col.DataType = "bigint"
			col.ColumnType = "bigint(20) unsigned"
			col.AutoIncrement = true
			col.Nullable = false
		}
		// A column added or retyped JSON takes the same shape it would in a
		// CREATE TABLE: longtext with the binary collation, and the
		// json_valid check its caller attaches. Measured on mariadb:11.8.8:
		// `ALTER TABLE t ADD COLUMN j JSON` reports
		// `j` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL
		// CHECK (json_valid(`j`)).
		if col.DataType == "json" {
			applyJSONColumn(col, colDef.TypeName.Compressed)
		}
		if tbl != nil && tbl.Database != nil {
			col.ColumnType = releaseColumnType(tbl.Database.version, col.ColumnType)
		}
		if isStringType(col.DataType) {
			if isNationalStringType(colDef.TypeName.Name) {
				col.Charset = "utf8mb3"
			}
			if colDef.TypeName.Charset != "" {
				col.Charset = normalizeCharsetName(colDef.TypeName.Charset)
			}
			if collate := declaredColumnCollate(colDef); collate != "" {
				if eqFoldStr(collate, "DEFAULT") {
					cs := col.Charset
					if cs == "" {
						cs = defaultCharset
					}
					col.Collation = versionCollation(tbl.Database, cs)
				} else {
					col.Collation = collate
					if colDef.TypeName.Charset == "" && !isNationalStringType(colDef.TypeName.Name) {
						if derived := charsetForCollation(col.Collation); derived != "" {
							col.Charset = normalizeCharsetName(derived)
						}
					}
				}
			}
		}
		// A string type with CHARACTER SET binary is the binary type: MariaDB
		// stores `ADD a CHAR BYTE` and `ADD a CHAR COLLATE BINARY` as
		// `a` binary(1), measured on mariadb:11.8.8.
		if strings.EqualFold(col.Charset, "binary") && isStringType(col.DataType) && !isEnumSetType(col.DataType) {
			col = convertToBinaryType(col, colDef.TypeName)
		}
	}

	// Default charset/collation for string types.
	if isStringType(col.DataType) {
		if col.Charset == "" {
			col.Charset = defaultCharset
		}
		if col.Collation == "" {
			// If column charset differs from table charset, use the default
			// collation for the column's charset, not the table's collation.
			if !strings.EqualFold(col.Charset, defaultCharset) {
				if dc := versionCollation(tbl.Database, col.Charset); dc != "" {
					col.Collation = dc
				}
			} else {
				col.Collation = defaultCollation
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
	if colDef.DefaultValue != nil {
		setColumnDefaultFromExpr(col, qualifySequenceCallsInDB(colDef.DefaultValue, seqDBName))
	}
	if colDef.OnUpdate != nil {
		setColumnOnUpdateFromExpr(col, colDef.OnUpdate)
	}
	if colDef.Generated != nil {
		col.Generated = &GeneratedColumnInfo{
			Expr:             nodeToSQL(colDef.Generated.Expr),
			source:           newExprSource(colDef.Generated.Expr),
			Stored:           colDef.Generated.Stored,
			RowBound:         rowBoundSQL(colDef.Generated.RowBound),
			Nondeterministic: nondeterministicIn(colDef.Generated.Expr),
			Refs:             generatedColumnRefs(colDef.Generated.Expr),
		}
	}
	col.SystemVersioning = colVersioningSQL(colDef.SystemVersioning)

	// Process column-level constraints (non-index-producing ones).
	for _, cc := range colDef.Constraints {
		switch cc.Type {
		case nodes.ColConstrNotNull:
			col.Nullable = false
		case nodes.ColConstrNull:
			col.Nullable = true
		case nodes.ColConstrDefault:
			if cc.Expr != nil {
				setColumnDefaultFromExpr(col, qualifySequenceCallsInDB(cc.Expr, seqDBName))
			}
		case nodes.ColConstrAutoIncrement:
			col.AutoIncrement = true
			col.Nullable = false
		case nodes.ColConstrInvisible:
			col.Invisible = true
		case nodes.ColConstrCollate:
			// Handled via declaredColumnCollate above.
		}
	}
	applyCompressedNotNullDefault(col, colDef)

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
		return errNotGeometry()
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
	moveColumnChecks(tbl, oldName, newName)
	renameCheckColumnRefs(tbl, oldName, newName)
	// What a generated expression reads follows the column too, in its text
	// as the server rewrites it (mariadb:11.8.8: RENAME COLUMN first_name TO
	// given_name leaves concat(`given_name`,' ',`last_name`)), and in the
	// names it records, or the dependency goes unseen: measured on mariadb:11.8.8, after
	// `CREATE TABLE t (a DOUBLE AS (1) VIRTUAL, b DOUBLE AS (a) STORED);
	// ALTER TABLE t RENAME COLUMN a TO z`, `ALTER TABLE t MODIFY z DOUBLE AS
	// (RAND()) VIRTUAL` answers 1901 naming z.
	for _, col := range tbl.Columns {
		if col.Generated == nil {
			continue
		}
		// A fresh slice rather than a write through this one, which a
		// snapshot of the table may still be sharing.
		refs := make([]string, len(col.Generated.Refs))
		for i, ref := range col.Generated.Refs {
			if toLower(ref) == oldKey {
				ref = newName
			}
			refs[i] = ref
		}
		gen := *col.Generated
		gen.Refs = refs
		if next, text, ok := gen.source.rename(oldName, newName); ok {
			gen.source, gen.Expr = next, text
		} else if gen.source == nil {
			gen.Expr = renameColumnInExprText(gen.Expr, oldName, newName)
		}
		col.Generated = &gen
	}
}

// alterCheckEnforced refuses `ALTER TABLE ... ALTER CHECK <name> [NOT]
// ENFORCED`, which MariaDB has no grammar for: a CHECK constraint carries no
// enforcement attribute there, and information_schema.TABLE_CONSTRAINTS has no
// ENFORCED column. MySQL 8.0 has both. The parser still accepts the clause —
// one of the MySQL-isms mariadb/parser's divergence inventory pins — so the
// refusal lands here. Measured on mariadb:11.8.8: the server answers 1064.
func (c *Catalog) alterCheckEnforced(tbl *Table, cmd *nodes.AlterTableCmd) error {
	key := toLower(cmd.Name)
	for _, con := range tbl.Constraints {
		if toLower(con.Name) == key && con.Type == ConCheck {
			return &Error{
				Code:     1064,
				SQLState: "42000",
				Message: fmt.Sprintf("You have an error in your SQL syntax; check the manual that "+
					"corresponds to your MariaDB server version for the right syntax to use near "+
					"'CHECK %s %s' at line 1", cmd.Name, cmd.NewName),
			}
		}
	}
	return &Error{
		Code:     3940,
		SQLState: "HY000",
		Message:  fmt.Sprintf("Constraint '%s' does not exist.", cmd.Name),
	}
}

// applyAlterConvertCharset applies CONVERT TO CHARACTER SET across the table
// and columns the statement leaves: existing columns not dropped, replaced
// columns, and newly added columns all convert to plan.convertCharset and
// plan.convertCollation regardless of command order, while any explicit
// table-level CHARSET/COLLATE option keeps plan.tableCharset/plan.tableCollation
// for the table default (measured on mariadb:11.8.8).
func (c *Catalog) applyAlterConvertCharset(tbl *Table, plan alterCharsetPlan) error {
	if tbl.TablespaceDiscarded && convertRewritesDiscardedTable(tbl, plan) {
		return errTablespaceDiscarded(tbl.Name)
	}

	// Converting ENUM or SET columns re-checks their members under the target
	// collation: measured on mariadb:11.8.8, `ENUM('s','S')` under utf8mb4_bin
	// converted to utf8mb4 answers 1291, as does an ENUM added with utf8mb4_bin
	// in the same ALTER.
	for _, col := range tbl.Columns {
		if isEnumSetType(col.DataType) {
			if err := c.validateEnumSetList(col.Name, strings.ToUpper(col.DataType), parseColumnEnumSetValues(col.ColumnType), plan.convertCollation); err != nil {
				return err
			}
		}
	}

	oldTableCharset := tbl.Charset
	tbl.Charset = plan.tableCharset
	tbl.Collation = plan.tableCollation

	toBinary := eqFoldStr(plan.convertCharset, "binary")
	targetMB := charsetMaxBytes(plan.convertCharset)
	for _, col := range tbl.Columns {
		if !isStringType(col.DataType) {
			continue
		}
		if toBinary && !isEnumSetType(col.DataType) {
			convertExistingColumnToBinary(col)
			continue
		}
		// A TEXT column keeps the characters it held: converted to a character
		// set of wider characters it takes the next TEXT type up, as
		// mariadb:11.8.8 makes latin1 TEXT a MEDIUMTEXT under CONVERT TO
		// utf8mb4 or utf8mb3.
		was := col.Charset
		if was == "" {
			was = oldTableCharset
		}
		if !eqFoldStr(was, "binary") && charsetMaxBytes(was) < targetMB {
			_, comment := splitColumnTypeComment(col.ColumnType)
			switch strings.ToLower(col.DataType) {
			case "tinytext":
				col.DataType, col.ColumnType = "text", "text"+comment
			case "text":
				col.DataType, col.ColumnType = "mediumtext", "mediumtext"+comment
			case "mediumtext":
				col.DataType, col.ColumnType = "longtext", "longtext"+comment
			}
		}
		col.Charset = plan.convertCharset
		col.Collation = plan.convertCollation
	}

	return nil
}

func convertRewritesDiscardedTable(tbl *Table, plan alterCharsetPlan) bool {
	if !eqFoldStr(tbl.Charset, plan.convertCharset) || !eqFoldStr(tbl.Collation, plan.convertCollation) {
		return true
	}
	for _, col := range tbl.Columns {
		if isStringType(col.DataType) && (!eqFoldStr(col.Charset, plan.convertCharset) || !eqFoldStr(col.Collation, plan.convertCollation)) {
			return true
		}
	}
	return false
}

func convertExistingColumnToBinary(col *Column) {
	typ, comment := splitColumnTypeComment(col.ColumnType)
	defer func() { col.ColumnType += comment }()
	suffix := ""
	if open := strings.IndexByte(typ, '('); open >= 0 {
		suffix = typ[open:]
	}
	switch col.DataType {
	case "char":
		col.DataType = "binary"
		if suffix == "" {
			suffix = "(1)"
		}
		col.ColumnType = "binary" + suffix
	case "varchar":
		col.DataType = "varbinary"
		col.ColumnType = "varbinary" + suffix
	case "tinytext":
		col.DataType, col.ColumnType = "tinyblob", "tinyblob"
	case "text":
		col.DataType, col.ColumnType = "blob", "blob"
	case "mediumtext":
		col.DataType, col.ColumnType = "mediumblob", "mediumblob"
	case "longtext":
		col.DataType, col.ColumnType = "longblob", "longblob"
	}
	col.Charset = ""
	col.Collation = ""
}

// Ensure strings import is used (for toLower references via strings package).
var _ = strings.ToLower

// alterAddPartition adds partition definitions to a partitioned table.
func (c *Catalog) alterAddPartition(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonpartitioned()
	}
	if strings.HasPrefix(tbl.Partitioning.Type, "RANGE") || strings.HasPrefix(tbl.Partitioning.Type, "LIST") {
		if len(cmd.PartitionDefs) == 0 {
			return errPartitionsMustBeDefined(tbl.Partitioning.Type)
		}
	}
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
		// A table whose partitions were named keeps listing them: measured on
		// mariadb:11.8.8, ADD PARTITION PARTITIONS 2 over HASH (PARTITION a,
		// PARTITION b) prints a, b, p2 and p3.
		if tbl.Partitioning.NumParts > 0 {
			tbl.Partitioning.NumParts = len(tbl.Partitioning.Partitions)
		}
		return nil
	}
	// ADD PARTITION IF NOT EXISTS naming a partition the table has adds none
	// of its partitions: mariadb:11.8.8 runs `ADD PARTITION IF NOT EXISTS
	// (PARTITION p3 ..., PARTITION a ...)` over a table with a partition a and
	// changes nothing, whatever the bounds.
	if cmd.IfNotExists {
		for _, pd := range cmd.PartitionDefs {
			for _, have := range tbl.Partitioning.Partitions {
				if toLower(have.Name) == toLower(pd.Name) {
					return nil
				}
			}
		}
	}
	if err := checkAddedPartitionKinds(tbl.Partitioning, cmd.PartitionDefs); err != nil {
		return err
	}
	if err := checkPartitionNamesUnique(tbl.Partitioning.Partitions, cmd.PartitionDefs); err != nil {
		return err
	}
	if err := checkAddedRangeBounds(tbl, cmd.PartitionDefs); err != nil {
		return err
	}
	for _, pd := range cmd.PartitionDefs {
		pdi := &PartitionDefInfo{
			Name: pd.Name,
		}
		if pd.Values != nil {
			pdi.ValueExpr = partitionValueToString(pd.Values, partitionTypeFromString(tbl.Partitioning.Type))
			pdi.bound = pd.Values
		}
		for _, opt := range pd.Options {
			switch toLower(opt.Name) {
			// STORAGE ENGINE is the other spelling of ENGINE, and names the
			// same engine.
			case "engine", "storage engine":
				pdi.Engine = canonicalEngineName(opt.Value)
			case "comment":
				pdi.Comment = opt.Value
			}
		}
		tbl.Partitioning.Partitions = append(tbl.Partitioning.Partitions, pdi)
	}
	if len(cmd.PartitionDefs) > 0 {
		tbl.Partitioning.NumParts = len(tbl.Partitioning.Partitions)
		// Partitions added by name list a HASH or KEY table's partitions by
		// name from then on (mariadb:11.8.8: ADD PARTITION (PARTITION p4) over
		// PARTITIONS 4 prints p0 to p4).
		if hashOrKeyPartitioned(tbl.Partitioning) {
			tbl.Partitioning.NumParts = 0
		}
	}
	return nil
}

// hashOrKeyPartitioned reports whether a table is partitioned by [LINEAR] HASH
// or KEY, whose partitions hold no bounds.
func hashOrKeyPartitioned(pi *PartitionInfo) bool {
	return pi != nil && (pi.Type == "HASH" || pi.Type == "KEY")
}

// alterDropPartition drops named partitions from a partitioned table.
func (c *Catalog) alterDropPartition(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonpartitioned()
	}
	if !strings.HasPrefix(tbl.Partitioning.Type, "RANGE") && !strings.HasPrefix(tbl.Partitioning.Type, "LIST") && tbl.Partitioning.Type != "SYSTEM_TIME" {
		return errOnlyOnRangeListPartitioning("DROP PARTITION")
	}
	existing := make(map[string]bool, len(tbl.Partitioning.Partitions))
	for _, pd := range tbl.Partitioning.Partitions {
		existing[toLower(pd.Name)] = true
	}
	names := cmd.PartitionNames
	if cmd.IfExists {
		// IF EXISTS leaves out the partitions the table lacks, as notes:
		// mariadb:11.8.8 runs `DROP PARTITION IF EXISTS zzz` and drops p0 alone
		// for `DROP PARTITION IF EXISTS zzz, p0`.
		names = nil
		for _, name := range cmd.PartitionNames {
			if existing[toLower(name)] {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			return nil
		}
	}
	// MariaDB checks whether the requested drop count would remove all
	// partitions before checking for duplicate or missing names (measured on
	// mariadb:11.8.8: DROP PARTITION a, a on a 2-partition table answers 1508,
	// and on a 3-partition table answers 1507).
	if len(names) >= len(tbl.Partitioning.Partitions) {
		return errDropLastPartition()
	}
	dropSet := make(map[string]bool, len(names))
	for _, name := range names {
		k := toLower(name)
		if !existing[k] || dropSet[k] {
			return errDropPartitionNonExistent()
		}
		dropSet[k] = true
	}
	var remaining []*PartitionDefInfo
	for _, pd := range tbl.Partitioning.Partitions {
		if !dropSet[toLower(pd.Name)] {
			remaining = append(remaining, pd)
		}
	}
	tbl.Partitioning.Partitions = remaining
	tbl.Partitioning.NumParts = len(remaining)
	return nil
}

// alterTruncatePartition truncates named partitions (no-op for metadata catalog).
func (c *Catalog) alterTruncatePartition(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonpartitioned()
	}
	// Truncate is a data operation; for DDL catalog purposes, it's a no-op. A
	// name the table has no partition or subpartition of is 1735
	// (mariadb:11.8.8).
	if name := firstUnknownPartition(tbl.Partitioning, cmd.PartitionNames); !cmd.AllPartitions && name != "" {
		return errUnknownPartition(name, tbl.Name)
	}
	return nil
}

// alterCoalescePartition reduces the number of partitions for HASH/KEY partitioned tables.
func (c *Catalog) alterCoalescePartition(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonpartitioned()
	}
	if tbl.Partitioning.Type != "HASH" && tbl.Partitioning.Type != "KEY" {
		return errCoalesceOnlyOnHashPartition()
	}
	// Determine current partition count.
	currentCount := len(tbl.Partitioning.Partitions)
	if currentCount == 0 {
		currentCount = tbl.Partitioning.NumParts
	}
	// Coalescing none is 1515, and every partition 1508 (mariadb:11.8.8).
	if cmd.Number == 0 {
		return errCoalesceNone()
	}
	if cmd.Number >= currentCount {
		return errDropLastPartition()
	}
	newCount := currentCount - cmd.Number
	if len(tbl.Partitioning.Partitions) > 0 {
		tbl.Partitioning.Partitions = tbl.Partitioning.Partitions[:newCount]
	}
	if tbl.Partitioning.NumParts > 0 {
		tbl.Partitioning.NumParts = newCount
	}
	return nil
}

// alterReorganizePartition reorganizes partitions into new definitions.
func (c *Catalog) alterReorganizePartition(tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonpartitioned()
	}
	if len(cmd.PartitionNames) == 0 && len(cmd.PartitionDefs) == 0 {
		if tbl.Partitioning.Type != "HASH" && tbl.Partitioning.Type != "KEY" {
			return errReorgNoParam()
		}
		// MariaDB leaves the first partition alone: measured on mariadb:11.8.8,
		// REORGANIZE PARTITION over HASH PARTITIONS 4 prints PARTITIONS 1, and
		// over (PARTITION a, PARTITION b, PARTITION c) prints a alone.
		if len(tbl.Partitioning.Partitions) > 1 {
			tbl.Partitioning.Partitions = tbl.Partitioning.Partitions[:1]
		}
		if tbl.Partitioning.NumParts > 0 {
			tbl.Partitioning.NumParts = 1
		}
		return nil
	}
	if err := checkAddedPartitionKinds(tbl.Partitioning, cmd.PartitionDefs); err != nil {
		return err
	}
	if len(cmd.PartitionNames) > len(tbl.Partitioning.Partitions) {
		return &Error{Code: 1516, SQLState: "HY000", Message: "More partitions to reorganize than there are partitions"}
	}
	if firstUnknownPartition(tbl.Partitioning, cmd.PartitionNames) != "" {
		return errDropPartitionNonExistent()
	}
	// What mariadb:11.8.8 answers once the definitions fit the method: a HASH
	// or KEY table keeps its number of partitions (1510), a RANGE table
	// reorganizes partitions next to each other (1519), and a new name a
	// partition the statement keeps holds is 1517.
	if hashOrKeyPartitioned(tbl.Partitioning) && len(cmd.PartitionDefs) != len(cmd.PartitionNames) {
		return errReorganizeChangesCount()
	}
	if strings.HasPrefix(tbl.Partitioning.Type, "RANGE") {
		first, last, count := -1, -1, 0
		for i, pd := range tbl.Partitioning.Partitions {
			for _, name := range cmd.PartitionNames {
				if strings.EqualFold(pd.Name, name) {
					if first < 0 {
						first = i
					}
					last = i
					count++
					break
				}
			}
		}
		if count > 0 && last-first+1 != count {
			return errReorganizeNotConsecutive()
		}
	}
	var kept []*PartitionDefInfo
	for _, pd := range tbl.Partitioning.Partitions {
		reorganized := false
		for _, name := range cmd.PartitionNames {
			if strings.EqualFold(pd.Name, name) {
				reorganized = true
			}
		}
		if !reorganized {
			kept = append(kept, pd)
		}
	}
	if err := checkPartitionNamesUnique(kept, cmd.PartitionDefs); err != nil {
		return err
	}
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

	// Build new partitions.
	var newParts []*PartitionDefInfo
	for _, pd := range cmd.PartitionDefs {
		pdi := &PartitionDefInfo{
			Name: pd.Name,
		}
		if pd.Values != nil {
			pdi.ValueExpr = partitionValueToString(pd.Values, partitionTypeFromString(tbl.Partitioning.Type))
			pdi.bound = pd.Values
		}
		for _, opt := range pd.Options {
			switch toLower(opt.Name) {
			// STORAGE ENGINE is the other spelling of ENGINE, and names the
			// same engine.
			case "engine", "storage engine":
				pdi.Engine = canonicalEngineName(opt.Value)
			case "comment":
				pdi.Comment = opt.Value
			}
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
	// The partitions it leaves hold to the bounds and values a new table's do:
	// mariadb:11.8.8 answers 1493 for REORGANIZE PARTITION p2024 INTO
	// (PARTITION p2024 VALUES LESS THAN (2030)) before p2025's 2026.
	if err := checkPartitionSequence(tbl, tbl.Partitioning, result); err != nil {
		return err
	}
	tbl.Partitioning.Partitions = result
	return nil
}

// validateAddedColumnOrder refuses, before any of them is added, a generated column
// the statement adds whose expression reads a generated column the same statement adds
// after it: 4029 naming the field read, as CREATE TABLE answers it. Measured on
// mariadb:11.8.8: `ALTER TABLE t ADD c INT AS(d), ADD d INT AS(c)` is 4029, and
// `ADD c INT AS(d), ADD d INT` runs.
//
// MariaDB reads every column first, so a name the table already holds is 1060 before
// this — `ADD b INT AS(a), ADD a INT AS(b)` over a table that has a and b is 1060 — and
// so is a definition's own semantics, as `ADD a INT AS(a), ADD c INT NOT NULL DEFAULT
// 'x'` answers 1067 for c. The statement's own commands then judge nothing again: what
// a single ADD answers is checked where it is added (see addSingleColumn).
func (c *Catalog) validateAddedColumnOrder(tbl *Table, origDBName, origTableName string, cmds []*nodes.AlterTableCmd, plan alterCharsetPlan) error {
	type addedColumn struct {
		def         *nodes.ColumnDef
		ifNotExists bool
	}
	var added []addedColumn
	for _, cmd := range cmds {
		for _, def := range columnsAdded(cmd) {
			added = append(added, addedColumn{def: def, ifNotExists: cmd.IfNotExists})
		}
	}
	generated := false
	for _, a := range added {
		if a.def.Generated != nil {
			generated = true
			break
		}
	}
	if !generated {
		return nil
	}
	seenNames := make(map[string]bool, len(added))
	for _, a := range added {
		nameKey := toLower(a.def.Name)
		if !a.ifNotExists && (tableHasColumn(tbl, a.def.Name) || seenNames[nameKey]) {
			return errDupColumn(a.def.Name)
		}
		seenNames[nameKey] = true
	}
	indexed := indexedColumnsOf(tbl)
	for _, a := range added {
		if err := validateColumnDefSemantics(a.def, indexed); err != nil {
			return err
		}
		if !plan.hasConvert {
			if err := c.validateEnumSetValues(a.def, c.effectiveColumnCollation(tbl.Database, a.def, plan.tableCharset, plan.tableCollation)); err != nil {
				return err
			}
		}
	}
	for i, a := range added {
		later := make([]*nodes.ColumnDef, 0, len(added)-i-1)
		for _, b := range added[i+1:] {
			later = append(later, b.def)
		}
		if err := validateColumnGeneratedOrder(origDBName, origTableName, a.def, later); err != nil {
			return err
		}
	}
	return nil
}

// resolveCharsetDefault replaces a charset or collation a statement writes as
// DEFAULT with the character set and collation MariaDB resolves it to, so no
// later check sees the word: `CHARSET DEFAULT` resolves to the database's
// character set (or the server's when none is selected) paired with that
// character set's compiled-in default collation (utf8mb4_general_ci for
// utf8mb4, latin1_swedish_ci for latin1, binary for binary, utf16_general_ci
// for utf16 — measured across databases on mariadb:11.8.8), and `COLLATE
// DEFAULT` resolves to the collation the table's charset takes on this release
// (utf8mb4_uca1400_ai_ci for utf8mb4 on 11.8).
func (c *Catalog) resolveCharsetDefault(db *Database, charset, collation string, charsetExplicit, collationExplicit bool) (string, string) {
	if charsetExplicit && eqFoldStr(charset, "DEFAULT") {
		if db != nil && db.Charset != "" {
			charset = db.Charset
		} else {
			charset = c.defaultCharset
		}
		if !collationExplicit {
			return charset, releaseCollation(MariaDB107, charset)
		}
	}
	if collationExplicit && eqFoldStr(collation, "DEFAULT") {
		return charset, versionCollation(db, charset)
	}
	return charset, collation
}

// planAlterCharset resolves the table default charset/collation and any
// CONVERT TO CHARACTER SET conversion across stmt's commands. Measured on
// mariadb:11.8.8:
//   - table-level CHARSET and COLLATE options combine regardless of order
//     (`COLLATE latin1_bin, CHARACTER SET latin1` leaves latin1_bin, and
//     mismatched pairs answer 1253);
//   - CONVERT TO converts every string column the ALTER leaves to its own
//     charset/collation, while explicit table-level CHARSET/COLLATE options in
//     the same ALTER still govern the table default.
func (c *Catalog) planAlterCharset(tbl *Table, cmds []*nodes.AlterTableCmd) (alterCharsetPlan, error) {
	plan := alterCharsetPlan{
		tableCharset:   tbl.Charset,
		tableCollation: tbl.Collation,
	}
	var optCharset, optCollation string
	var optCharsetExplicit, optCollationExplicit bool

	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATTableOption:
			if cmd.Option == nil || cmd.Option.EngineDefined {
				continue
			}
			switch toLower(cmd.Option.Name) {
			case "charset", "character set", "default charset", "default character set":
				optCharset = normalizeCharsetName(cmd.Option.Value)
				optCharsetExplicit = true
			case "collate", "default collate":
				if cmd.Option.Value != "" {
					optCollation = cmd.Option.Value
					optCollationExplicit = true
				}
			}
		case nodes.ATConvertCharset:
			convCS := normalizeCharsetName(cmd.Name)
			// A character set the server does not have is 1115
			// (mariadb:11.8.8: CONVERT TO CHARACTER SET nope).
			if !eqFoldStr(convCS, "DEFAULT") && defaultCollationForCharset[toLower(convCS)] == "" {
				return plan, &Error{Code: 1115, SQLState: "42000", Message: fmt.Sprintf("Unknown character set: '%s'", cmd.Name)}
			}
			convColl := cmd.NewName
			if convColl == "" && !eqFoldStr(convCS, "DEFAULT") {
				if dc := c.charsetCollation(convCS); dc != "" {
					convColl = dc
				}
			}
			convCS, convColl = c.resolveCharsetDefault(tbl.Database, convCS, convColl, true, cmd.NewName != "")
			if convColl == "" {
				convColl = versionCollation(tbl.Database, convCS)
			}
			if cmd.NewName != "" && !charsetMatchesCollation(convCS, convColl) {
				return plan, errCollationCharset(convColl, convCS)
			}
			if plan.hasConvert {
				if !eqFoldStr(plan.convertCharset, convCS) {
					return plan, &Error{Code: 1302, SQLState: "HY000",
						Message: fmt.Sprintf("Conflicting declarations: 'CHARACTER SET %s' and 'CHARACTER SET %s'", plan.convertCharset, convCS)}
				}
				if cmd.NewName != "" && !eqFoldStr(plan.convertCollation, convColl) {
					return plan, &Error{Code: 1302, SQLState: "HY000",
						Message: fmt.Sprintf("Conflicting declarations: 'COLLATE %s' and 'COLLATE %s'", plan.convertCollation, convColl)}
				}
			}
			plan.hasConvert = true
			plan.convertCharset = convCS
			plan.convertCollation = convColl
		}
	}

	if optCharsetExplicit || optCollationExplicit {
		plan.hasTableOpt = true
		cs, coll := tbl.Charset, tbl.Collation
		if optCharsetExplicit {
			cs = optCharset
			if !optCollationExplicit && !eqFoldStr(cs, "DEFAULT") {
				if dc := c.charsetCollation(cs); dc != "" {
					coll = dc
				}
			}
		}
		if optCollationExplicit {
			coll = optCollation
			if !optCharsetExplicit && !eqFoldStr(coll, "DEFAULT") {
				if derived := charsetForCollation(coll); derived != "" {
					cs = normalizeCharsetName(derived)
				}
			}
		}
		cs, coll = c.resolveCharsetDefault(tbl.Database, cs, coll, optCharsetExplicit, optCollationExplicit)
		if optCharsetExplicit && optCollationExplicit && !charsetMatchesCollation(cs, coll) {
			return plan, errCollationCharset(coll, cs)
		}
		plan.tableCharset, plan.tableCollation = cs, coll
	} else if plan.hasConvert {
		plan.tableCharset, plan.tableCollation = plan.convertCharset, plan.convertCollation
	}
	return plan, nil
}

// withoutAbsentIfExists returns stmt without the CHANGE, MODIFY, ALTER
// [COLUMN], RENAME COLUMN and RENAME KEY commands whose IF EXISTS names a
// column or key the table did not begin the statement with. MariaDB drops
// them with a note before the ALTER runs (handle_if_exists_options,
// sql/sql_table.cc, mariadb-11.8.8), so nothing after reads them:
// mariadb:11.8.8 runs `ALTER TABLE a CHANGE IF EXISTS a a INT` over a table
// with no column a and changes nothing.
func withoutAbsentIfExists(tbl *Table, stmt *nodes.AlterTableStmt) *nodes.AlterTableStmt {
	var kept []*nodes.AlterTableCmd
	for i, cmd := range stmt.Commands {
		absent := false
		if cmd != nil && cmd.IfExists {
			switch cmd.Type {
			case nodes.ATChangeColumn, nodes.ATModifyColumn, nodes.ATAlterColumnDefault, nodes.ATRenameColumn:
				name := cmd.Name
				if name == "" && cmd.Column != nil {
					name = cmd.Column.Name
				}
				_, present := tbl.colByName[toLower(name)]
				absent = !present
			case nodes.ATRenameIndex:
				absent = !indexNameExists(tbl, cmd.Name)
			}
		}
		if absent && kept == nil {
			kept = append([]*nodes.AlterTableCmd{}, stmt.Commands[:i]...)
		}
		if !absent && kept != nil {
			kept = append(kept, cmd)
		}
	}
	if kept == nil {
		return stmt
	}
	out := *stmt
	out.Commands = kept
	return &out
}

// dropsPartitionIfExists reports whether an ALTER TABLE holds DROP PARTITION
// IF EXISTS.
func dropsPartitionIfExists(cmds []*nodes.AlterTableCmd) bool {
	for _, cmd := range cmds {
		if cmd != nil && cmd.Type == nodes.ATDropPartition && cmd.IfExists {
			return true
		}
	}
	return false
}

// splitAddIfNotExists returns stmt with each ADD COLUMN IF NOT EXISTS in the
// parts MariaDB judges apart: the columns, without those it finds, which the
// table began the statement with or an earlier ADD adds, and each column's keys
// (SplitInlineKeys), found or not. Over t (a, b), ADD COLUMN IF NOT EXISTS b INT
// UNIQUE adds the key b, and adds nothing the second time (mariadb:11.8.8). What
// is refused whether or not the column is there stays to be refused: any column
// of a system-versioned table (4119), and versioning on a table without it
// (4124).
func splitAddIfNotExists(tbl *Table, stmt *nodes.AlterTableStmt) *nodes.AlterTableStmt {
	if tbl.SystemVersioned {
		return stmt
	}
	addsVersioning := alterAddsSystemVersioning(stmt.Commands)
	seen := make(map[string]bool, len(tbl.Columns))
	for _, col := range tbl.Columns {
		seen[toLower(col.Name)] = true
	}
	out := *stmt
	out.Commands = nil
	for _, cmd := range stmt.Commands {
		defs := columnsAdded(cmd)
		if len(defs) > 0 && cmd.IfNotExists {
			split := *cmd
			split.Column, split.Columns, split.Constraints = nil, nil, nil
			for _, def := range defs {
				col, keys := SplitInlineKeys(def)
				switch {
				case seen[toLower(def.Name)] && (addsVersioning || !colDefHasVersioningMeta(def)):
				case cmd.Column != nil:
					split.Column = col
				default:
					split.Columns = append(split.Columns, col)
				}
				split.Constraints = append(split.Constraints, keys...)
				seen[toLower(def.Name)] = true
			}
			split.Constraints = append(split.Constraints, cmd.Constraints...)
			cmd = &split
			if len(columnsAdded(&split))+len(split.Constraints) == 0 {
				continue
			}
		}
		// A MODIFY or CHANGE before it counts as one that adds its column, even
		// when IF EXISTS makes that a note.
		for _, def := range alteredColumnDefs([]*nodes.AlterTableCmd{cmd}) {
			seen[toLower(def.Name)] = true
		}
		out.Commands = append(out.Commands, cmd)
	}
	return &out
}

// SplitInlineKeys returns the definition ADD COLUMN IF NOT EXISTS gives a
// column without the keys it declares, and those as the constraints MariaDB
// makes of them: each key IF NOT EXISTS too, and a foreign key always added. A
// column keeps the NOT NULL its PRIMARY KEY or SERIAL brings whether or not the
// key is added (mariadb:11.8.8).
func SplitInlineKeys(def *nodes.ColumnDef) (*nodes.ColumnDef, []*nodes.Constraint) {
	col := *def
	col.Constraints = nil
	var keys []*nodes.Constraint
	add := func(con nodes.Constraint) {
		con.Loc, con.Columns = def.Loc, []string{def.Name}
		con.IndexColumns = []*nodes.IndexColumn{{Loc: def.Loc, Expr: &nodes.ColumnRef{Loc: def.Loc, Column: def.Name}}}
		keys = append(keys, &con)
	}
	if def.TypeName != nil && strings.EqualFold(def.TypeName.Name, "serial") {
		col.TypeName = &nodes.DataType{Loc: def.TypeName.Loc, Name: "BIGINT", Unsigned: true}
		col.AutoIncrement = true
		col.Constraints = append(col.Constraints, &nodes.ColumnConstraint{Loc: def.Loc, Type: nodes.ColConstrNotNull})
		add(nodes.Constraint{Type: nodes.ConstrUnique, IfNotExists: true})
	}
	for _, cc := range def.Constraints {
		switch cc.Type {
		case nodes.ColConstrPrimaryKey:
			col.Constraints = append(col.Constraints, &nodes.ColumnConstraint{Loc: cc.Loc, Type: nodes.ColConstrNotNull})
			add(nodes.Constraint{Type: nodes.ConstrPrimaryKey, IfNotExists: true})
		case nodes.ColConstrUnique:
			add(nodes.Constraint{Type: nodes.ConstrUnique, IfNotExists: true})
		case nodes.ColConstrReferences:
			add(nodes.Constraint{Type: nodes.ConstrForeignKey, Name: cc.Name, RefTable: cc.RefTable,
				RefColumns: refColumnsOrDefault(cc.RefColumns, []string{def.Name}), OnDelete: cc.OnDelete, OnUpdate: cc.OnUpdate, Match: cc.Match})
		default:
			col.Constraints = append(col.Constraints, cc)
		}
	}
	return &col, keys
}

// alterSkippedKeys identifies the ADD <key/constraint> IF NOT EXISTS items
// that MariaDB skips as notes: any name
// present in tbl before the statement began (even if an earlier command in the
// same ALTER drops or renames it) or added by an earlier non-skipped ADD in the
// same statement (measured on mariadb:11.8.8).
func alterSkippedKeys(tbl *Table, cmds []*nodes.AlterTableCmd) map[*nodes.Constraint]bool {
	skippedKeys := map[*nodes.Constraint]bool{}
	seenIndexes := make(map[string]bool, len(tbl.Indexes))
	for _, idx := range tbl.Indexes {
		if !idx.Primary {
			seenIndexes[toLower(idx.Name)] = true
		}
	}
	seenFKs := make(map[string]bool, len(tbl.Constraints))
	for _, con := range tbl.Constraints {
		if con.Type == ConForeignKey {
			seenFKs[toLower(con.Name)] = true
		}
	}
	// fkAutoKeys holds the names of the plain keys the statement's foreign keys
	// bring with them. MariaDB's parser appends one after each foreign key, and
	// only a later plain KEY IF NOT EXISTS compares itself with it, a UNIQUE or
	// FULLTEXT one being of another kind (handle_if_exists_options,
	// sql/sql_table.cc, mariadb-11.8.8). Measured on mariadb:11.8.8, with
	// CONSTRAINT zz FOREIGN KEY yy (b) earlier in the statement, ADD KEY IF NOT
	// EXISTS zz (b) is a note and ADD KEY IF NOT EXISTS yy (b) adds yy.
	fkAutoKeys := map[string]bool{}

	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		for _, colDef := range columnsAdded(cmd) {
			_, keys := SplitInlineKeys(colDef)
			for _, key := range keys {
				if key.Type == nodes.ConstrUnique {
					seenIndexes[toLower(colDef.Name)] = true
				}
			}
		}
		cons := cmd.Constraints
		if cmd.Constraint != nil {
			cons = append([]*nodes.Constraint{cmd.Constraint}, cons...)
		}
		for _, con := range cons {
			if con == nil {
				continue
			}
			cols := extractColumnNames(con)
			switch con.Type {
			case nodes.ConstrPrimaryKey, nodes.ConstrCheck:
				if con.IfNotExists && addedConstraintExists(tbl, con, cols) {
					skippedKeys[con] = true
				}
			case nodes.ConstrForeignKey:
				name := fkIfNotExistsName(con, cols)
				if con.IfNotExists && name != "" && seenFKs[toLower(name)] {
					skippedKeys[con] = true
					continue
				}
				if name != "" {
					seenFKs[toLower(name)] = true
				}
				// The plain key MariaDB adds with a foreign key is named after the
				// symbol, else the name after FOREIGN KEY, else the first column, and
				// a later ADD KEY IF NOT EXISTS of that name finds it (see fkAutoKeys).
				autoKey := fkName(con)
				if autoKey == "" && len(cols) > 0 {
					autoKey = cols[0]
				}
				if autoKey != "" {
					fkAutoKeys[toLower(autoKey)] = true
				}
			default:
				name := con.Name
				if name == "" && len(cols) > 0 {
					name = cols[0]
				}
				if con.IfNotExists && name != "" && (seenIndexes[toLower(name)] ||
					con.Type == nodes.ConstrIndex && fkAutoKeys[toLower(name)]) {
					skippedKeys[con] = true
				} else if name != "" {
					seenIndexes[toLower(name)] = true
				}
			}
		}
	}
	return skippedKeys
}

// onlyPartitionMaintenance reports whether every command of an ALTER TABLE is one of
// the partition maintenance commands, which a missing table takes silently.
func onlyPartitionMaintenance(cmds []*nodes.AlterTableCmd) bool {
	if len(cmds) == 0 {
		return false
	}
	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATOptimizePartition, nodes.ATAnalyzePartition, nodes.ATCheckPartition, nodes.ATRepairPartition:
		default:
			return false
		}
	}
	return true
}

// writesFixedRowFormat reports whether the statement writes ROW_FORMAT FIXED or PAGE
// and leaves the table on an engine that does not take it, which is 1478. The engine
// is the one the statement leaves, so `ROW_FORMAT FIXED ENGINE=MyISAM` is taken.
func writesFixedRowFormat(tbl *Table, cmds []*nodes.AlterTableCmd) bool {
	engine, written := tbl.Engine, false
	for _, cmd := range cmds {
		if cmd == nil || cmd.Type != nodes.ATTableOption || cmd.Option == nil {
			continue
		}
		switch {
		case eqFoldStr(cmd.Option.Name, "ENGINE"):
			engine = canonicalEngineName(cmd.Option.Value)
		case eqFoldStr(cmd.Option.Name, "ROW_FORMAT"):
			written = writesFixedRowFormatValue(canonicalRowFormat(cmd.Option.Value))
		}
	}
	return written && !engineTakesFixedRowFormat(engine)
}

func writesFixedRowFormatValue(value string) bool {
	switch strings.ToLower(value) {
	case "fixed", "page":
		return true
	}
	return false
}

// engineTakesFixedRowFormat reports whether an engine takes ROW_FORMAT FIXED and PAGE,
// which MyISAM, Aria, MEMORY, CSV and MRG_MyISAM do on mariadb:11.8.8. A table that
// names no engine is InnoDB's.
func engineTakesFixedRowFormat(engine string) bool {
	if engine == "" {
		return false
	}
	switch strings.ToLower(engine) {
	case "myisam", "aria", "memory", "csv", "mrg_myisam":
		return true
	}
	return false
}

// validateAlteredRowFormat refuses the ROW_FORMAT the table was left with when its engine
// does not take it: InnoDB answers 1478, "Table storage engine 'InnoDB' does not support
// the create option 'ROW_TYPE'" (measured on mariadb:11.8.8), where MyISAM, Aria,
// MEMORY, CSV and MRG_MyISAM take FIXED and PAGE. writesFixedRowFormat decides whether
// the statement wrote one; a row format the table had already and an engine change
// alone are left out, as MariaDB answers 1005 for those and not 1478.
func validateAlteredRowFormat(tbl *Table) error {
	engine := tbl.Engine
	if engine == "" {
		engine = "InnoDB"
	}
	return &Error{Code: 1478, SQLState: "HY000",
		Message: fmt.Sprintf("Table storage engine '%s' does not support the create option 'ROW_TYPE'", engine)}
}

// alterExchangePartition exchanges a partition with a non-partitioned table.
func (c *Catalog) alterExchangePartition(db *Database, tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonpartitioned()
	}
	// For DDL catalog purposes, exchange is primarily a data operation.
	// We just validate both tables exist.
	if cmd.ExchangeTable != nil {
		exchDB := db
		if cmd.ExchangeTable.Schema != "" {
			exchDB = c.GetDatabase(cmd.ExchangeTable.Schema)
			if exchDB == nil {
				return errNoSuchTable(cmd.ExchangeTable.Schema, cmd.ExchangeTable.Name)
			}
		}
		exchTbl := exchDB.GetTable(cmd.ExchangeTable.Name)
		if exchTbl == nil {
			return errNoSuchTable(exchDB.Name, cmd.ExchangeTable.Name)
		}
		// A partitioned table to exchange with is 1732, and a partition the
		// table does not have 1735 (mariadb:11.8.8).
		if exchTbl.Partitioning != nil {
			return errExchangePartitioned(exchTbl.Name)
		}
	}
	if name := firstUnknownPartition(tbl.Partitioning, []string{cmd.Name}); name != "" {
		return errUnknownPartition(name, tbl.Name)
	}
	return nil
}

// alterConvertPartitionToTable runs CONVERT PARTITION p TO TABLE t: the partition
// leaves the table and becomes t, a table of the same definition with no
// partitioning. Measured on mariadb:11.8.8, which answers 1505 on a table with no
// partitions, 1512 on one partitioned other than by RANGE or LIST, 4184 on one
// with subpartitions, 1507 for a
// partition it does not have, 1508 for its last partition and 1050 for a table t
// that exists.
func (c *Catalog) alterConvertPartitionToTable(db *Database, tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonpartitioned()
	}
	if !strings.HasPrefix(tbl.Partitioning.Type, "RANGE") && !strings.HasPrefix(tbl.Partitioning.Type, "LIST") {
		return errOnlyOnRangeListPartitioning("CONVERT PARTITION")
	}
	if tbl.Partitioning.SubType != "" {
		return &Error{Code: 4184, SQLState: "HY000", Message: "Convert partition is not supported for subpartitioned table."}
	}
	at := -1
	for i, pd := range tbl.Partitioning.Partitions {
		if strings.EqualFold(pd.Name, cmd.Name) {
			at = i
		}
	}
	if at < 0 {
		return errDropPartitionNonExistent()
	}
	if len(tbl.Partitioning.Partitions) == 1 {
		return errDropLastPartition()
	}
	target, err := c.resolveDatabase(cmd.ConvertTable.Schema)
	if err != nil {
		return err
	}
	key := toLower(cmd.ConvertTable.Name)
	switch {
	case target.Tables[key] == tbl:
		// The table itself: MariaDB 11.8.8 runs it, and SHOW CREATE TABLE then
		// shows the table without the partition and no other table. The
		// server's files are not right after it (a later DROP TABLE leaves a
		// table behind), so no oracle test pins it.
	case target.Tables[key] != nil || target.Views[key] != nil:
		return errDupTable(cmd.ConvertTable.Name)
	default:
		if err := c.createTableLike(target, cmd.ConvertTable.Name, key, tbl, &nodes.CreateTableStmt{}); err != nil {
			return err
		}
		// The partition becomes a table of its own, with no partitioning
		// (LIKE copies the source's).
		target.Tables[key].Partitioning = nil
	}
	parts := tbl.Partitioning.Partitions
	tbl.Partitioning.Partitions = append(parts[:at:at], parts[at+1:]...)
	tbl.Partitioning.NumParts = len(tbl.Partitioning.Partitions)
	return nil
}

// alterConvertTableToPartition runs CONVERT TABLE t TO PARTITION part_definition:
// t becomes a new partition of the table and is gone. Measured on mariadb:11.8.8,
// which answers 1505 on a table with no partitions, 1734 on one with
// subpartitions, 1146 for a table t that does
// not exist, 1736 for one whose definition is not the table's or that has
// partitions of its own, and 1517 for a partition name the table has.
func (c *Catalog) alterConvertTableToPartition(db *Database, tbl *Table, cmd *nodes.AlterTableCmd) error {
	if tbl.Partitioning == nil {
		return errPartitionMgmtOnNonpartitioned()
	}
	if tbl.Partitioning.SubType != "" {
		return &Error{Code: 1734, SQLState: "HY000", Message: "Subpartitioned table, use subpartition instead of partition"}
	}
	source, err := c.resolveDatabase(cmd.ConvertTable.Schema)
	if err != nil {
		return err
	}
	src := source.GetTable(cmd.ConvertTable.Name)
	if src == nil {
		return errNoSuchTable(source.Name, cmd.ConvertTable.Name)
	}
	// The source is a table of no partitions: a partitioned one is 1736 whatever
	// its columns, and so is a definition other than the table's.
	if src.Partitioning != nil || c.tableDefinitionText(src) != c.tableDefinitionText(tbl) {
		return errTablesDifferentMetadata()
	}
	// The new partition's name is one the table does not have (1517), and its
	// bound comes after the table's last (1493, 1481), checked before either
	// table changes.
	for _, pd := range cmd.PartitionDefs {
		for _, have := range tbl.Partitioning.Partitions {
			if strings.EqualFold(have.Name, pd.Name) {
				return errSameNamePartition(pd.Name)
			}
		}
	}
	// alterAddPartition orders the bound before it adds anything.
	if err := c.alterAddPartition(tbl, &nodes.AlterTableCmd{PartitionDefs: cmd.PartitionDefs}); err != nil {
		return err
	}
	c.dropReplacedTable(source, src)
	return nil
}

// tableDefinitionText is SHOW CREATE TABLE of the table without its name and its
// partitioning, which is what CONVERT TABLE holds the two tables to. The table is
// printed with no partitioning rather than cut at the clause, which a comment can
// spell too, and loses the exact head that names it, which a quoted name can make
// look like anything.
func (c *Catalog) tableDefinitionText(tbl *Table) string {
	partitioning := tbl.Partitioning
	tbl.Partitioning = nil
	text := c.ShowCreateTable(tbl.Database.Name, tbl.Name)
	tbl.Partitioning = partitioning
	text = strings.TrimPrefix(text, "CREATE TABLE "+quoteIdent(tbl.Name))
	return strings.TrimPrefix(text, "CREATE TEMPORARY TABLE "+quoteIdent(tbl.Name))
}

// checkAddedPartitionKinds holds each partition ADD PARTITION and CONVERT TABLE
// add to the bound its table's partitioning takes: VALUES LESS THAN on RANGE,
// VALUES IN or DEFAULT on LIST, HISTORY or CURRENT on SYSTEM_TIME, and none on
// HASH and KEY. Measured on mariadb:11.8.8: VALUES IN or DEFAULT on another is
// 1480, LESS THAN on another is 1480, no bound on RANGE or LIST is 1479, and
// HISTORY or CURRENT on another is 4113.
func checkAddedPartitionKinds(pi *PartitionInfo, defs []*nodes.PartitionDef) error {
	isRange := strings.HasPrefix(pi.Type, "RANGE")
	isList := strings.HasPrefix(pi.Type, "LIST")
	for _, pd := range defs {
		def, _ := pd.Values.(*nodes.String)
		isDefault := def != nil && strings.EqualFold(def.Str, "DEFAULT")
		switch {
		case pd.SystemTime != "":
			if pi.Type != "SYSTEM_TIME" {
				return &Error{Code: 4113, SQLState: "HY000", Message: "Only SYSTEM_TIME PARTITIONING can use HISTORY or CURRENT in partition definition"}
			}
		case pd.ValuesIn || isDefault:
			if !isList {
				return &Error{Code: 1480, SQLState: "HY000", Message: "Only LIST PARTITIONING can use VALUES IN in partition definition"}
			}
		case pd.Values != nil:
			if !isRange {
				return &Error{Code: 1480, SQLState: "HY000", Message: "Only RANGE PARTITIONING can use VALUES LESS THAN in partition definition"}
			}
		case isRange:
			return &Error{Code: 1479, SQLState: "HY000", Message: "Syntax error: RANGE PARTITIONING requires definition of VALUES LESS THAN for each partition"}
		case isList:
			return &Error{Code: 1479, SQLState: "HY000", Message: "Syntax error: LIST PARTITIONING requires definition of VALUES IN for each partition"}
		}
		if !isDefault && pd.Values != nil && !boundFitsColumns(pi, pd) {
			return &Error{Code: 1653, SQLState: "HY000", Message: "Inconsistency in usage of column lists for partitioning"}
		}
	}
	return nil
}

// boundFitsColumns reports whether a partition's bound has the width its table's
// partitioning takes: one value per COLUMNS column, one value with no COLUMNS, and
// for LIST each value of that width. MariaDB 11.8.8 answers 1653 for LESS THAN (20)
// on RANGE COLUMNS (a, b), for LESS THAN (20, 30) on RANGE (a), for IN (3) on LIST
// COLUMNS (a, b) and for IN ((3, 4)) on LIST (a).
func boundFitsColumns(pi *PartitionInfo, pd *nodes.PartitionDef) bool {
	width := len(pi.Columns)
	if width == 0 {
		width = 1
	}
	if !pd.ValuesIn {
		return len(partitionBoundItems(pd.Values)) == width
	}
	for _, item := range partitionBoundItems(pd.Values) {
		if len(partitionBoundItems(item)) != width {
			return false
		}
	}
	return true
}

// checkAddedRangeBounds holds the partitions ADD PARTITION and CONVERT TABLE add
// to a LIST table to values of their own (checkAddedListValues), and to a RANGE or
// RANGE COLUMNS table to bounds that go on rising from the table's
// last: past a MAXVALUE partition is 1481 on RANGE, and a bound not above the one
// before is 1493. Measured on mariadb:11.8.8, which answers 1493 for
// `ADD PARTITION (PARTITION p1 VALUES LESS THAN (5))` after LESS THAN (10), and
// for a bound equal to it. A bound the catalog cannot order passes.
func checkAddedRangeBounds(tbl *Table, defs []*nodes.PartitionDef) error {
	return checkRangeListBounds(tbl, tbl.Partitioning, defs)
}

// checkRangeListBounds holds defs, added after pi's partitions, to the bounds
// and values checkAddedRangeBounds describes.
func checkRangeListBounds(tbl *Table, pi *PartitionInfo, defs []*nodes.PartitionDef) error {
	if pi != nil && (pi.Type == "LIST" || pi.Type == "LIST COLUMNS") {
		return checkAddedListValues(pi, defs)
	}
	if pi == nil || (pi.Type != "RANGE" && pi.Type != "RANGE COLUMNS") {
		return nil
	}
	var prev nodes.Node
	if n := len(pi.Partitions); n > 0 {
		prev = pi.Partitions[n-1].bound
	}
	kinds := rangeColumnsBoundKinds(tbl, pi.Columns)
	for _, pd := range defs {
		cur := pd.Values
		if prev != nil && cur != nil {
			if pi.Type == "RANGE COLUMNS" {
				if rangeColumnsNotIncreasing(prev, cur, kinds) {
					return errRangeNotIncreasing()
				}
			} else {
				p, c := partitionBoundItems(prev), partitionBoundItems(cur)
				if len(p) == 1 && isPartitionMaxvalue(p[0]) {
					return &Error{Code: 1481, SQLState: "HY000", Message: "MAXVALUE can only be used in last partition definition"}
				}
				if len(p) == 1 && len(c) == 1 {
					pv, ok1 := partitionBoundInt(p[0])
					cv, ok2 := partitionBoundInt(c[0])
					if ok1 && ok2 && cv <= pv {
						return errRangeNotIncreasing()
					}
				}
			}
		}
		prev = cur
	}
	return nil
}

// checkAddedListValues holds the partitions added to a LIST or LIST COLUMNS table
// to values no partition holds yet, theirs or each other's: MariaDB 11.8.8 answers
// 1495 for `ADD PARTITION (PARTITION p1 VALUES IN (1))` beside IN (1, 2), for two
// new partitions of one value, for a tuple again and for NULL again. A partition
// whose values the catalog does not hold is passed over.
func checkAddedListValues(pi *PartitionInfo, defs []*nodes.PartitionDef) error {
	seen := make(map[string]bool)
	add := func(bound nodes.Node) bool {
		for _, item := range partitionBoundItems(bound) {
			key := listValueKey(item)
			if key == "" {
				continue
			}
			if seen[key] {
				return false
			}
			seen[key] = true
		}
		return true
	}
	for _, have := range pi.Partitions {
		if have.bound != nil {
			add(have.bound)
		}
	}
	for _, pd := range defs {
		if pd.Values != nil && !add(pd.Values) {
			return &Error{Code: 1495, SQLState: "HY000", Message: "Multiple definition of same constant in list partitioning"}
		}
	}
	return nil
}

// listValueKey is a LIST value as checkAddedListValues compares it: an integer by
// its value, a tuple by its members, a tuple of one as its member, and anything
// else by its text as written; "" for a value it cannot compare. Text is compared
// exactly, since whether 'a' and 'A' are one value is the column's collation's to
// say: a utf8mb4_bin column holds both, and the catalog passes what it cannot
// settle.
func listValueKey(n nodes.Node) string {
	if l, ok := n.(*nodes.List); ok {
		if len(l.Items) == 1 {
			return listValueKey(l.Items[0])
		}
		keys := make([]string, len(l.Items))
		for i, item := range l.Items {
			if keys[i] = listValueKey(item); keys[i] == "" {
				return ""
			}
		}
		return "(" + strings.Join(keys, ", ") + ")"
	}
	if v, ok := partitionBoundInt(n); ok {
		return strconv.FormatInt(v, 10)
	}
	// An integer partitionBoundInt declines is one the lexer clamped, so two of
	// them written apart can read alike: not comparable.
	if _, ok := n.(*nodes.IntLit); ok {
		return ""
	}
	switch v := n.(type) {
	case nodes.ExprNode:
		return nodeToSQL(v)
	case *nodes.String:
		return v.Str
	}
	return ""
}

// errRangeNotIncreasing is 1493, a RANGE bound not above the one before it.
func errRangeNotIncreasing() error {
	return &Error{Code: 1493, SQLState: "HY000", Message: "VALUES LESS THAN value must be strictly increasing for each partition"}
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

// addNeedsRollback reports whether an ADD action can fail after it has begun
// changing the table, so that it needs the rollback a multi-command ALTER
// gets rather than the single-command fast path. Two shapes can:
//
//   - `ADD [COLUMN] ( ... )` carries a table element list, so an element that
//     fails part-way through would leave the earlier ones installed;
//   - a column with constraints has them applied after the column itself is
//     inserted, and those can fail -- a second primary key, a duplicate
//     CHECK name, a CHECK naming another column.
//
// MariaDB 11.8.8 leaves the table untouched for all of them:
// `ADD (b INT, KEY i (b))` against a table that already has i,
// `ADD b INT PRIMARY KEY` against a table that already has one, and
// `ADD b INT CONSTRAINT ck CHECK (b > 0)` against a table that already has ck
// (read on 2026-11-04). Any column constraint counts, rather than the three
// that fail today, so a validation added later cannot reopen this.
func addNeedsRollback(cmd *nodes.AlterTableCmd) bool {
	if cmd == nil {
		return false
	}
	if cmd.Type == nodes.ATAlterColumnDefault {
		return cmd.DefaultExpr != nil
	}
	if cmd.Type == nodes.ATModifyColumn || cmd.Type == nodes.ATChangeColumn {
		return cmd.Column != nil && columnNeedsRollback(cmd.Column)
	}
	if cmd.Type != nodes.ATAddColumn {
		return false
	}
	if len(cmd.Columns)+len(cmd.Constraints) > 1 {
		return true
	}
	if cmd.Column != nil && columnNeedsRollback(cmd.Column) {
		return true
	}
	for _, col := range cmd.Columns {
		if col != nil && columnNeedsRollback(col) {
			return true
		}
	}
	return false
}

// columnNeedsRollback reports whether a column the statement adds carries
// something judged after it is in the table, so the ADD has to be undone when
// that judgement fails: a constraint, a DEFAULT expression, or a GENERATED
// ALWAYS AS expression whose columns are read against the table with the column
// in it.
func columnNeedsRollback(col *nodes.ColumnDef) bool {
	return len(col.Constraints) > 0 || col.DefaultValue != nil ||
		(col.Generated != nil && col.Generated.RowBound == nodes.RowBoundNone)
}

// alteredColumnDefs returns the column definitions an ALTER TABLE's commands
// add, modify or change, in order.
func alteredColumnDefs(cmds []*nodes.AlterTableCmd) []*nodes.ColumnDef {
	var defs []*nodes.ColumnDef
	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		if cmd.Column != nil {
			defs = append(defs, cmd.Column)
		}
		defs = append(defs, cmd.Columns...)
	}
	return defs
}
