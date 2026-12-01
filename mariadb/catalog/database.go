package catalog

import "strings"

type Database struct {
	Name       string
	Charset    string
	Collation  string
	Tables     map[string]*Table // lowered name -> Table
	Views      map[string]*View
	Functions  map[string]*Routine  // lowered name -> stored function
	Procedures map[string]*Routine  // lowered name -> stored procedure
	Triggers   map[string]*Trigger  // lowered name -> trigger
	Events     map[string]*Event    // lowered name -> event
	Sequences  map[string]*Sequence // lowered name -> sequence
	Packages   map[string]*Package  // lowered name -> package
	// version is the release of the catalog that holds the database.
	version Version
}

func newDatabase(name, charset, collation string) *Database {
	return &Database{
		Name:       name,
		Charset:    charset,
		Collation:  collation,
		Tables:     make(map[string]*Table),
		Views:      make(map[string]*View),
		Functions:  make(map[string]*Routine),
		Procedures: make(map[string]*Routine),
		Triggers:   make(map[string]*Trigger),
		Events:     make(map[string]*Event),
		Packages:   make(map[string]*Package),
		Sequences:  make(map[string]*Sequence),
	}
}

func (db *Database) GetTable(name string) *Table {
	return db.Tables[toLower(name)]
}

func toLower(s string) string {
	return strings.ToLower(s)
}
