package catalog

import (
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
)

// The ALGORITHM clause of ALTER TABLE and CREATE INDEX on InnoDB. MariaDB
// orders the algorithms COPY < INPLACE < NOCOPY < INSTANT and runs a statement
// under the one it names only when each of its operations can run so: one
// that cannot is 1846 with the reason InnoDB gives, or 1845 where it gives
// none, naming the best algorithm the statement can have (the least of its
// operations'). It judges this after everything else about the statement. Each
// classification below was read on mariadb:11.8.8 over CREATE TABLE t (b INT
// PRIMARY KEY, c INT, d INT, KEY idx_d (d)):
//
//   - ADD INDEX and CREATE INDEX, NOCOPY ("ADD INDEX"), and of a FULLTEXT
//     one, INPLACE;
//   - DROP INDEX, and DROP COLUMN of an indexed column, NOCOPY ("DROP INDEX"),
//     but INSTANT when the statement adds an index or primary key like it;
//   - MODIFY c BIGINT, COPY ("Cannot change column type");
//   - MODIFY c INT NOT NULL, INPLACE;
//   - DROP PRIMARY KEY, COPY ("Dropping a primary key is not allowed without
//     also adding a new primary key"), and with ADD PRIMARY KEY INPLACE;
//   - ENGINE = InnoDB and FORCE, INPLACE, and another engine, COPY;
//   - ROW_FORMAT, INPLACE ("Changing table options requires the table to be
//     rebuilt");
//   - ADD CONSTRAINT ... CHECK, and a STORED generated column, COPY;
//   - ADD FOREIGN KEY, COPY while foreign_key_checks is on ("Adding foreign
//     keys needs foreign_key_checks=OFF").
//
// ADD COLUMN (FIRST too), DROP COLUMN of a column no key reads, RENAME COLUMN,
// SET DEFAULT, RENAME INDEX and ALTER INDEX ... IGNORED run INSTANT. An
// operation the catalog does not classify is taken to run under any
// algorithm, so the catalog refuses only what MariaDB certainly refuses.
// MariaDB copies a table online, and takes LOCK = NONE beside every operation
// above; ADD COLUMN ... AUTO_INCREMENT is the one it does not (1846).

// Algorithm levels, from the one any operation runs under up.
const (
	algoCopy = iota
	algoInplace
	algoNocopy
	algoInstant
)

var algoNames = [...]string{"COPY", "INPLACE", "NOCOPY", "INSTANT"}

// algoLimit is the best algorithm one operation runs under, and the reason
// InnoDB gives for refusing a better one ("" for none).
type algoLimit struct {
	best   int
	reason string
}

func algoLevel(name string) (int, bool) {
	for i, n := range algoNames {
		if strings.EqualFold(strings.TrimSpace(name), n) {
			return i, true
		}
	}
	return 0, false
}

// alterAlgorithmLimits classifies the operations of an ALTER TABLE over old,
// the table before it.
func alterAlgorithmLimits(old *Table, commands []*nodes.AlterTableCmd, foreignKeyChecks bool) []algoLimit {
	// An IF [NOT] EXISTS clause that finds what it looks for is a note, and
	// runs no operation: over a table holding key k, ADD INDEX IF NOT EXISTS k
	// (c), ADD COLUMN d INT, ALGORITHM = INSTANT runs (mariadb:11.8.8).
	skippedKeys := alterSkippedKeys(old, commands)
	addsPrimary := slices.ContainsFunc(commands, func(cmd *nodes.AlterTableCmd) bool {
		return cmd != nil && cmd.Constraint != nil && cmd.Constraint.Type == nodes.ConstrPrimaryKey && !skippedKeys[cmd.Constraint]
	})
	kept := keptIndexes(old, commands, skippedKeys)
	var limits []algoLimit
	for _, cmd := range commands {
		if cmd == nil {
			continue
		}
		switch cmd.Type {
		case nodes.ATAddConstraint, nodes.ATAddIndex:
			if cmd.Constraint == nil || skippedKeys[cmd.Constraint] || kept.added[cmd.Constraint] {
				continue
			}
			switch cmd.Constraint.Type {
			case nodes.ConstrIndex, nodes.ConstrUnique:
				limits = append(limits, algoLimit{algoNocopy, "ADD INDEX"})
			case nodes.ConstrFulltextIndex:
				limits = append(limits, algoLimit{algoInplace, ""})
			case nodes.ConstrForeignKey:
				if foreignKeyChecks {
					limits = append(limits, algoLimit{algoCopy, "Adding foreign keys needs foreign_key_checks=OFF"})
				}
			case nodes.ConstrCheck:
				limits = append(limits, algoLimit{algoCopy, ""})
			}
		case nodes.ATDropIndex, nodes.ATDropConstraint:
			// DROP PRIMARY KEY is a dropped constraint or index named PRIMARY
			// (alterDropsPrimaryKey).
			switch {
			case kept.dropped[toLower(cmd.Name)]:
			case strings.EqualFold(cmd.Name, "PRIMARY") && addsPrimary:
				limits = append(limits, algoLimit{algoInplace, ""})
			case strings.EqualFold(cmd.Name, "PRIMARY"):
				limits = append(limits, algoLimit{algoCopy, "Dropping a primary key is not allowed without also adding a new primary key"})
			case cmd.Type == nodes.ATDropIndex && !(cmd.IfExists && !indexNameExists(old, cmd.Name)):
				limits = append(limits, algoLimit{algoNocopy, "DROP INDEX"})
			}
		case nodes.ATDropColumn:
			if columnIndexed(old, cmd.Name) {
				limits = append(limits, algoLimit{algoNocopy, "DROP INDEX"})
			}
		case nodes.ATAddColumn:
			for _, def := range columnsAdded(cmd) {
				if def.Generated != nil && def.Generated.Stored {
					limits = append(limits, algoLimit{algoCopy, ""})
				}
				if columnDefAutoIncrement(def) {
					limits = append(limits, algoLimit{algoInplace, ""})
				}
			}
		case nodes.ATForce:
			limits = append(limits, algoLimit{algoInplace, ""})
		case nodes.ATModifyColumn, nodes.ATChangeColumn:
			if cmd.Column == nil || cmd.Column.Generated != nil {
				continue
			}
			was := old.GetColumn(cmd.Name)
			if was == nil || was.Generated != nil || cmd.Column.TypeName == nil {
				continue
			}
			is := normalizedColumnDataType(cmd.Column.TypeName)
			switch {
			case fixedTypes[toLower(was.DataType)] && fixedTypes[toLower(is)] && !strings.EqualFold(was.DataType, is):
				limits = append(limits, algoLimit{algoCopy, "Cannot change column type"})
			// A definition with more than its type and nullability (a default,
			// a key, a check) is left unclassified.
			case !onlyNullability(cmd.Column):
			case strings.EqualFold(was.ColumnType, formatColumnType(cmd.Column.TypeName)) && was.Nullable && columnDefNotNull(cmd.Column):
				limits = append(limits, algoLimit{algoInplace, ""})
			}
		case nodes.ATTableOption:
			switch {
			case cmd.Option == nil:
			case eqFoldStr(cmd.Option.Name, "ROW_FORMAT"):
				limits = append(limits, algoLimit{algoInplace, "Changing table options requires the table to be rebuilt"})
			case !eqFoldStr(cmd.Option.Name, "ENGINE") && !eqFoldStr(cmd.Option.Name, "STORAGE ENGINE") || !shipsEngine(cmd.Option.Value):
			case isInnoDB(canonicalEngineName(cmd.Option.Value)):
				limits = append(limits, algoLimit{algoInplace, ""})
			default:
				limits = append(limits, algoLimit{algoCopy, ""})
			}
		}
	}
	return limits
}

// columnsAdded returns the columns an ADD COLUMN adds, and none for another
// command.
func columnsAdded(cmd *nodes.AlterTableCmd) []*nodes.ColumnDef {
	if cmd == nil || cmd.Type != nodes.ATAddColumn {
		return nil
	}
	return slices.DeleteFunc(append([]*nodes.ColumnDef{cmd.Column}, cmd.Columns...), func(def *nodes.ColumnDef) bool {
		return def == nil
	})
}

// fixedTypes are the types a change between two of which copies the table.
// FLOAT and DOUBLE are left out, since FLOAT(p) is DOUBLE for p over 24.
var fixedTypes = map[string]bool{
	"tinyint": true, "smallint": true, "mediumint": true, "int": true, "bigint": true, "decimal": true,
	"bit": true, "char": true, "varchar": true, "binary": true, "varbinary": true,
	"tinytext": true, "text": true, "mediumtext": true, "longtext": true,
	"tinyblob": true, "blob": true, "mediumblob": true, "longblob": true,
	"date": true, "time": true, "datetime": true, "timestamp": true, "year": true,
	"enum": true, "set": true, "json": true,
}

// indexesKept are the indexes an ALTER TABLE drops and the keys it adds that
// leave an index as it was, or only rename it.
type indexesKept struct {
	dropped map[string]bool
	added   map[*nodes.Constraint]bool
}

func keptIndexes(old *Table, commands []*nodes.AlterTableCmd, skippedKeys map[*nodes.Constraint]bool) indexesKept {
	kept := indexesKept{map[string]bool{}, map[*nodes.Constraint]bool{}}
	for _, drop := range commands {
		if drop == nil || drop.Type != nodes.ATDropIndex && drop.Type != nodes.ATDropConstraint {
			continue
		}
		for _, idx := range old.Indexes {
			if toLower(idx.Name) != toLower(drop.Name) || idx.Fulltext || idx.Spatial || idx.Vector {
				continue
			}
			for _, add := range commands {
				if add == nil || add.Constraint == nil || skippedKeys[add.Constraint] || kept.added[add.Constraint] || kept.dropped[toLower(drop.Name)] {
					continue
				}
				con := add.Constraint
				same := idx.Primary == (con.Type == nodes.ConstrPrimaryKey) &&
					(idx.Primary || idx.Unique == (con.Type == nodes.ConstrUnique) && (idx.Unique || con.Type == nodes.ConstrIndex))
				if same && slices.EqualFunc(idx.Columns, buildIndexColumns(con), func(a, b *IndexColumn) bool {
					return strings.EqualFold(a.Name, b.Name) && a.Length == b.Length && a.Descending == b.Descending
				}) {
					kept.dropped[toLower(drop.Name)], kept.added[con] = true, true
				}
			}
		}
	}
	return kept
}

// lockRefusal is 1846 for a statement that names LOCK = NONE and adds an
// AUTO_INCREMENT column, which no algorithm does without a lock.
func lockRefusal(commands []*nodes.AlterTableCmd, algorithm string) error {
	none, adds := false, false
	for _, cmd := range commands {
		switch {
		case cmd == nil:
		case cmd.Type == nodes.ATLock:
			none = strings.EqualFold(cmd.Name, "NONE")
		default:
			adds = adds || slices.ContainsFunc(columnsAdded(cmd), columnDefAutoIncrement)
		}
	}
	if !none || !adds {
		return nil
	}
	reason := "ADD COLUMN ... AUTO_INCREMENT"
	if level, ok := algoLevel(algorithm); ok && level != algoCopy {
		reason = "Adding an auto-increment column requires a lock"
	}
	return &Error{Code: 1846, SQLState: "0A000", Message: "LOCK=NONE is not supported. Reason: " + reason + ". Try LOCK=SHARED"}
}

// alterCopies reports whether MariaDB copies an InnoDB table to alter it: the
// statement asks it to, an operation needs it, or the primary key goes with its
// columns and no key takes its place.
func (c *Catalog) alterCopies(old *Table, commands []*nodes.AlterTableCmd) bool {
	if strings.EqualFold(strings.TrimSpace(alterAlgorithm(commands)), algoNames[algoCopy]) {
		return true
	}
	for _, l := range alterAlgorithmLimits(old, commands, c.foreignKeyChecks) {
		if l.best == algoCopy {
			return true
		}
	}
	pk := effectivePrimaryKey(old)
	if pk == nil {
		return false
	}
	dropped := alterDroppedColumns(commands)
	survives := func(idx *Index) bool {
		return !slices.ContainsFunc(idx.Columns, func(ic *IndexColumn) bool { return dropped[toLower(ic.Name)] })
	}
	if survives(pk) {
		return false
	}
	left := &Table{Columns: old.Columns, colByName: old.colByName}
	for _, idx := range old.Indexes {
		if survives(idx) {
			left.Indexes = append(left.Indexes, idx)
		}
	}
	return effectivePrimaryKey(left) == nil
}

func columnDefAutoIncrement(def *nodes.ColumnDef) bool {
	return def.AutoIncrement || slices.ContainsFunc(def.Constraints, func(cc *nodes.ColumnConstraint) bool {
		return cc != nil && cc.Type == nodes.ColConstrAutoIncrement
	})
}

func isIntegerTypeName(dt string) bool {
	switch strings.ToLower(dt) {
	case "tinyint", "smallint", "mediumint", "int", "integer", "bigint":
		return true
	}
	return false
}

func onlyNullability(def *nodes.ColumnDef) bool {
	for _, cc := range def.Constraints {
		if cc != nil && cc.Type != nodes.ColConstrNotNull && cc.Type != nodes.ColConstrNull {
			return false
		}
	}
	return def.Generated == nil && !def.AutoIncrement
}

func columnDefNotNull(def *nodes.ColumnDef) bool {
	for _, cc := range def.Constraints {
		if cc != nil && cc.Type == nodes.ColConstrNotNull {
			return true
		}
	}
	return false
}

func columnIndexed(tbl *Table, name string) bool {
	for _, idx := range tbl.Indexes {
		for _, ic := range idx.Columns {
			if strings.EqualFold(ic.Name, name) {
				return true
			}
		}
	}
	return false
}

// checkAlgorithm holds a statement's operations to the ALGORITHM it names.
func checkAlgorithm(algorithm string, limits []algoLimit) error {
	want, ok := algoLevel(algorithm)
	if !ok || len(limits) == 0 {
		return nil
	}
	worst := limits[0]
	for _, l := range limits[1:] {
		if l.best < worst.best || l.best == worst.best && l.reason == "ADD INDEX" {
			worst = l
		}
	}
	if want <= worst.best {
		return nil
	}
	if worst.reason == "" {
		return &Error{Code: 1845, SQLState: "0A000", Message: fmt.Sprintf(
			"ALGORITHM=%s is not supported for this operation. Try ALGORITHM=%s", algoNames[want], algoNames[worst.best])}
	}
	return &Error{Code: 1846, SQLState: "0A000", Message: fmt.Sprintf(
		"ALGORITHM=%s is not supported. Reason: %s. Try ALGORITHM=%s", algoNames[want], worst.reason, algoNames[worst.best])}
}

// alterAlgorithm returns the ALGORITHM an ALTER TABLE names, the last one.
func alterAlgorithm(commands []*nodes.AlterTableCmd) string {
	algorithm := ""
	for _, cmd := range commands {
		if cmd != nil && cmd.Type == nodes.ATAlgorithm {
			algorithm = cmd.Name
		}
	}
	return algorithm
}
