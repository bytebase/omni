package catalog

import (
	"fmt"
	"strings"
	"unicode/utf8"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// The checks MySQL makes of the names a statement gives. A database, table or
// partition name is held to check_table_name (sql/table.cc), a column's to
// check_column_name, and every one of these, an index's and a constraint's to
// 64 characters. The names mysql/parser refuses while it reads a statement (a
// view, routine, trigger or event, and what RENAME TABLE and DROP name) do not
// reach the catalog.
//
// Two names are left alone, since the releases the catalog judges as 8.0 differ
// on them: a CHECK constraint's, which 5.7 and 8.0 before 8.0.16 read and drop,
// and one in a view's column list, which 5.7 takes at any length.

const (
	// maxNameChars is NAME_CHAR_LEN, the characters a name takes.
	maxNameChars = 64
	// maxNameBytes is NAME_LEN, past which a database, table or partition name
	// is wrong rather than too long.
	maxNameBytes = 3 * maxNameChars
)

func nameTooLong(name string) bool { return utf8.RuneCountInString(name) > maxNameChars }

func checkNameLength(name string) error {
	if nameTooLong(name) {
		return errTooLongIdent(name)
	}
	return nil
}

// checkTableNameRules is check_table_name: a name that is empty, ends in a
// space or runs past maxNameBytes is wrong, for which the caller names the
// error, and one past 64 characters is 1059.
func checkTableNameRules(name string, wrong error) error {
	if name == "" || len(name) > maxNameBytes || endsInSpace(name) {
		return wrong
	}
	return checkNameLength(name)
}

func endsInSpace(name string) bool {
	return name != "" && strings.IndexByte(" \t\n\v\f\r", name[len(name)-1]) >= 0
}

func checkDatabaseName(name string) error {
	return checkTableNameRules(name, &Error{Code: ErrWrongDBName, SQLState: sqlState(ErrWrongDBName),
		Message: fmt.Sprintf("Incorrect database name '%s'", name)})
}

func checkTableName(name string) error { return checkTableNameRules(name, errWrongTableName(name)) }

// checkTableRefNames is what add_table_to_list checks of a table a statement
// names. A database written as an empty name reads as none written.
func checkTableRefNames(ref *nodes.TableRef) error {
	if ref == nil {
		return nil
	}
	if err := checkTableName(ref.Name); err != nil {
		return err
	}
	if ref.Schema == "" {
		return nil
	}
	return checkDatabaseName(ref.Schema)
}

// checkColumnName refuses a name a table's column cannot take (1166). A column
// ADD, CHANGE or CREATE TABLE defines with a name past 64 characters is 1059
// before it comes here; RENAME COLUMN and a view's alias answer 1166 for it.
func checkColumnName(name string) error {
	if name == "" || endsInSpace(name) || nameTooLong(name) {
		return &Error{Code: 1166, SQLState: "42000", Message: fmt.Sprintf("Incorrect column name '%s'", name)}
	}
	return nil
}

// checkPartitionNames holds the names of a statement's partitions, and those
// the server gives the subpartitions it makes, <partition>sp<n>, to
// check_partition_info. subparts is how many it makes in each partition.
func checkPartitionNames(defs []*nodes.PartitionDef, subparts int) error {
	check := func(name string) error {
		return checkTableNameRules(name, &Error{Code: 1567, SQLState: "HY000", Message: "Incorrect partition name"})
	}
	for _, def := range defs {
		switch {
		case def == nil:
		case len(def.SubPartitions) > 0:
			for _, sub := range def.SubPartitions {
				if err := check(sub.Name); err != nil {
					return err
				}
			}
		case subparts > 0:
			if err := check(fmt.Sprintf("%ssp%d", def.Name, subparts-1)); err != nil {
				return err
			}
		default:
			if err := check(def.Name); err != nil {
				return err
			}
		}
	}
	return nil
}

// defaultSubpartitions is how many subpartitions the server makes in a
// partition of pi that defines none.
func defaultSubpartitions(pi *PartitionInfo) int {
	if pi.SubType == "" {
		return 0
	}
	return max(pi.NumSubParts, 1)
}

// checkStatementNames makes the checks MySQL makes while it resolves a
// statement's parse tree, so before it looks up anything the statement names:
// CREATE TABLE in a database of a 65-character name is 1059, not 1049. The
// names of its indexes and check constraints and the ones the server makes are
// checked as each is added.
func checkStatementNames(stmt nodes.Node) error {
	switch s := stmt.(type) {
	case *nodes.CreateDatabaseStmt:
		return checkDatabaseName(s.Name)
	case *nodes.DropDatabaseStmt:
		return checkDatabaseName(s.Name)
	case *nodes.AlterDatabaseStmt:
		// No name is the current database.
		if s.Name != "" {
			return checkDatabaseName(s.Name)
		}
	case *nodes.UseStmt:
		return checkDatabaseName(s.Database)
	case *nodes.CreateTableStmt:
		if err := checkTableRefNames(s.Table); err != nil {
			return err
		}
		if err := checkTableRefNames(s.Like); err != nil {
			return err
		}
		if err := checkDefinitionNames(s.Columns, s.Constraints); err != nil {
			return err
		}
		if s.Partitions != nil {
			return checkPartitionNameLengths(s.Partitions.Partitions)
		}
	case *nodes.AlterTableStmt:
		if err := checkTableRefNames(s.Table); err != nil {
			return err
		}
		for _, cmd := range s.Commands {
			if err := checkCommandNames(cmd); err != nil {
				return err
			}
		}
	case *nodes.CreateIndexStmt:
		return checkTableRefNames(s.Table)
	case *nodes.DropIndexStmt:
		return checkTableRefNames(s.Table)
	case *nodes.TruncateStmt:
		for _, ref := range s.Tables {
			if err := checkTableRefNames(ref); err != nil {
				return err
			}
		}
	case *nodes.CreateViewStmt:
		return checkViewAliases(s.Select)
	case *nodes.AlterViewStmt:
		return checkViewAliases(s.Select)
	}
	return nil
}

func checkCommandNames(cmd *nodes.AlterTableCmd) error {
	if cmd == nil {
		return nil
	}
	if err := checkDefinitionNames(alterColumnDefs(cmd), alterConstraints(cmd)); err != nil {
		return err
	}
	switch cmd.Type {
	case nodes.ATRenameTable:
		// The database is checked before the table here.
		if ref := cmd.NewTable; ref != nil {
			if ref.Schema != "" {
				if err := checkDatabaseName(ref.Schema); err != nil {
					return err
				}
			}
			return checkTableName(ref.Name)
		}
	case nodes.ATExchangePartition:
		return checkTableRefNames(cmd.ExchangeTable)
	}
	if cmd.PartitionBy != nil {
		return checkPartitionNameLengths(cmd.PartitionBy.Partitions)
	}
	return checkPartitionNameLengths(cmd.PartitionDefs)
}

func checkDefinitionNames(columns []*nodes.ColumnDef, constraints []*nodes.Constraint) error {
	for _, def := range columns {
		if err := checkNameLength(def.Name); err != nil {
			return err
		}
	}
	for _, con := range constraints {
		if con == nil || con.Type != nodes.ConstrForeignKey {
			continue
		}
		if ref := con.RefTable; ref != nil {
			if ref.Schema != "" {
				if err := checkDatabaseName(ref.Schema); err != nil {
					return err
				}
			}
			// A parent's name of any fault is 1103, one too long as well.
			if checkTableName(ref.Name) != nil {
				return errWrongTableName(ref.Name)
			}
		}
		if err := checkNameLength(fkIndexName(con)); err != nil {
			return err
		}
	}
	return nil
}

func checkPartitionNameLengths(defs []*nodes.PartitionDef) error {
	for _, def := range defs {
		if def == nil {
			continue
		}
		if err := checkNameLength(def.Name); err != nil {
			return err
		}
		for _, sub := range def.SubPartitions {
			if err := checkNameLength(sub.Name); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkViewAliases checks the aliases a view's query gives, at any depth.
func checkViewAliases(query *nodes.SelectStmt) error {
	if query == nil {
		return nil
	}
	var refused error
	nodes.Inspect(query, func(n nodes.Node) bool {
		if target, ok := n.(*nodes.ResTarget); ok && target.Name != "" && refused == nil {
			refused = checkColumnName(target.Name)
		}
		return refused == nil
	})
	return refused
}
