package catalog

// lower_case_table_names decides how a MySQL server compares and stores the
// names of databases, tables and views, temporary tables among them, and the
// aliases a query gives its tables:
//
//   - 0: stored and compared as written.
//   - 1: stored in lower case and compared without case.
//   - 2: stored as written and compared without case.
//
// Every other name (a column, index, constraint, partition, routine, trigger
// or event) compares without case on every setting.
// https://dev.mysql.com/doc/refman/8.0/en/identifier-case-sensitivity.html

// SetLowerCaseTableNames sets the server's lower_case_table_names, 0, 1 or 2;
// any other value is taken as 2. A catalog that is not set behaves as 2: it
// takes a database, table or view name in another case for the same object,
// as a server on 1 or 2 does, and keeps the name as written. Set it before
// the catalog holds anything: the names it holds keep the case they were
// stored in. Diff and the migrations it generates compare names without
// case whatever the setting.
func (c *Catalog) SetLowerCaseTableNames(n int) {
	if n != 0 && n != 1 {
		n = 2
	}
	c.lowerCaseTableNames = n
	old := c.databases
	c.databases = make(map[string]*Database, len(old))
	for _, db := range old {
		db.exactNames = n == 0
		db.Tables = rekeyed(db, db.Tables)
		db.temporary = rekeyed(db, db.temporary)
		db.Views = rekeyed(db, db.Views)
		c.databases[c.databaseKey(db.Name)] = db
	}
	orphaned := c.orphanedTemporary
	c.orphanedTemporary = nil
	for _, tables := range orphaned {
		for _, tbl := range tables {
			if c.orphanedTemporary == nil {
				c.orphanedTemporary = make(map[string]map[string]*Table)
			}
			key := c.databaseKey(tbl.Database.Name)
			if c.orphanedTemporary[key] == nil {
				c.orphanedTemporary[key] = make(map[string]*Table)
			}
			c.orphanedTemporary[key][c.relationKey(tbl.Name)] = tbl
		}
	}
}

// LowerCaseTableNames returns the lower_case_table_names the catalog follows.
func (c *Catalog) LowerCaseTableNames() int { return c.lowerCaseTableNames }

type named interface{ objectName() string }

func (t *Table) objectName() string { return t.Name }
func (v *View) objectName() string  { return v.Name }

func rekeyed[T named](db *Database, m map[string]T) map[string]T {
	out := make(map[string]T, len(m))
	for _, o := range m {
		out[db.relationKey(o.objectName())] = o
	}
	return out
}

// databaseKey is the key of a database name in the catalog.
func (c *Catalog) databaseKey(name string) string { return c.relationKey(name) }

// relationKey is the key of a table or view name: the name as written when
// the server compares such names with case, else in lower case.
func (c *Catalog) relationKey(name string) string {
	if c.lowerCaseTableNames == 0 {
		return name
	}
	return toLower(name)
}

// sameDatabase reports whether two database names name one database.
func (c *Catalog) sameDatabase(a, b string) bool { return c.databaseKey(a) == c.databaseKey(b) }

// sameRelation reports whether two table or view names, or table aliases,
// name one relation of a database.
func (c *Catalog) sameRelation(a, b string) bool { return c.relationKey(a) == c.relationKey(b) }

// storedName is a database, table or view name as the server stores it: in
// lower case under lower_case_table_names 1, else as written.
func (c *Catalog) storedName(name string) string {
	if c.lowerCaseTableNames == 1 {
		return toLower(name)
	}
	return name
}

// relationKey is the key of a table or view name in db (Catalog.relationKey).
func (db *Database) relationKey(name string) string {
	if db.exactNames {
		return name
	}
	return toLower(name)
}
