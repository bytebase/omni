package catalog

import "strings"

type Database struct {
	Name       string
	Charset    string
	Collation  string
	Tables     map[string]*Table   // relationKey -> Table
	temporary  map[string]*Table   // the session's temporary tables, which hide a table or view of their name
	Views      map[string]*View    // relationKey -> View
	Functions  map[string]*Routine // lowered name -> stored function
	Procedures map[string]*Routine // lowered name -> stored procedure
	Triggers   map[string]*Trigger // lowered name -> trigger
	Events     map[string]*Event   // lowered name -> event
	// exactNames is lower_case_table_names 0: table and view names are keyed
	// as written (names.go).
	exactNames bool
}

func newDatabase(name, charset, collation string) *Database {
	return &Database{
		Name:       name,
		Charset:    charset,
		Collation:  collation,
		Tables:     make(map[string]*Table),
		temporary:  make(map[string]*Table),
		Views:      make(map[string]*View),
		Functions:  make(map[string]*Routine),
		Procedures: make(map[string]*Routine),
		Triggers:   make(map[string]*Trigger),
		Events:     make(map[string]*Event),
	}
}

// GetTable returns the database's table of a name, which is what a foreign key
// or a view names.
func (db *Database) GetTable(name string) *Table {
	return db.Tables[db.relationKey(name)]
}

// openTable returns the table a statement means by a name: a temporary table
// before one of the database's.
func (db *Database) openTable(name string) *Table {
	if tbl := db.temporary[db.relationKey(name)]; tbl != nil {
		return tbl
	}
	return db.GetTable(name)
}

// tables returns the map that holds the database's temporary tables or the
// others.
func (db *Database) tables(temporary bool) map[string]*Table {
	if temporary {
		return db.temporary
	}
	return db.Tables
}

func toLower(s string) string {
	return strings.ToLower(s)
}
