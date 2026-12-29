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

// queryTable returns the table a query's text names. A view's body reads the
// database's tables: a view cannot read a temporary table, and the tables of
// a view a statement reads are its base tables even where a temporary table
// shadows one. A CREATE TABLE ... SELECT's own query reads the session's
// (readingSessionQuery), a temporary table before one of the database's
// (openTable).
func (c *Catalog) queryTable(db *Database, name string) *Table {
	if c != nil && c.readingSessionQuery {
		return db.openTable(name)
	}
	return db.GetTable(name)
}

// relationTable returns the table an analyzed query's range table entry
// reads in db: the temporary table the analyzer resolved its name to
// (RangeTableEntryQ.Temporary), else the database's.
func relationTable(db *Database, rte *RangeTableEntryQ) *Table {
	if rte.Temporary {
		if tbl := db.temporary[db.relationKey(rte.TableName)]; tbl != nil {
			return tbl
		}
	}
	return db.GetTable(rte.TableName)
}

// provenanceTable returns the table a target entry of q takes its column from
// (ResOrigTable) in db, read as the range table entry it comes from reads it
// (relationTable).
func provenanceTable(db *Database, q *Query, te *TargetEntryQ) *Table {
	if v, ok := te.Expr.(*VarExprQ); ok && q != nil && v.RangeIdx >= 0 && v.RangeIdx < len(q.RangeTable) {
		if rte := q.RangeTable[v.RangeIdx]; rte.TableName == te.ResOrigTable {
			return relationTable(db, rte)
		}
	}
	return db.GetTable(te.ResOrigTable)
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
