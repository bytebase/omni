package catalog

import (
	"fmt"
	"unicode/utf8"

	nodes "github.com/bytebase/omni/tidb/ast"
)

// maxNameLength is the most characters TiDB takes in the name of a database,
// table, view, sequence, partition, column, index or foreign key a statement
// makes (MaxTableNameLength and its siblings in parser/mysql/const.go), and the
// most bytes in a check constraint's (checkTooLongConstraint in
// ddl/constraint.go). RENAME COLUMN, CHANGE COLUMN and RENAME INDEX check none,
// nor do the partitions of a HASH or KEY table, and CREATE TABLE ignores the
// name written on a primary key.
const maxNameLength = 64

func checkNameLength(name string) error {
	if utf8.RuneCountInString(name) > maxNameLength {
		return errTooLongIdent(name)
	}
	return nil
}

// checkConstraintNameLength checks the name of a check constraint, the one
// TiDB makes for an unnamed one too: a table of a 64-character name takes no
// unnamed CHECK.
func checkConstraintNameLength(name string) error {
	if len(toLower(name)) > maxNameLength {
		return errTooLongIdent(name)
	}
	return nil
}

// checkIndexNameLength checks an index's name, and those of the hidden columns
// its expressions are kept in, _V$_<index>_<part>, which make the limit shorter.
func checkIndexNameLength(name string, parts []*nodes.IndexColumn) error {
	if err := checkNameLength(name); err != nil {
		return err
	}
	for i, part := range parts {
		if part.Functional && utf8.RuneCountInString(fmt.Sprintf("_V$_%s_%d", name, i)) > maxNameLength {
			return errTooLongIdent("hidden column")
		}
	}
	return nil
}

// checkForeignKeyNameLengths checks a foreign key's name and those of the
// parent it references, before anything is looked up.
func checkForeignKeyNameLengths(name string, con *nodes.Constraint) error {
	names := []string{name}
	if con.RefTable != nil {
		names = append(names, con.RefTable.Schema, con.RefTable.Name)
	}
	return checkNameLengths(append(names, con.RefColumns...))
}

func checkNameLengths(names []string) error {
	for _, name := range names {
		if err := checkNameLength(name); err != nil {
			return err
		}
	}
	return nil
}

// checkPartitionNameLengths checks the partitions a statement defines on a
// RANGE or LIST table.
func checkPartitionNameLengths(partitioning string, defs []*nodes.PartitionDef) error {
	if partitioning == "HASH" || partitioning == "KEY" {
		return nil
	}
	for _, def := range defs {
		if err := checkNameLength(def.Name); err != nil {
			return err
		}
	}
	return nil
}
