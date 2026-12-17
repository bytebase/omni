package catalog

// Catalog is the in-memory MariaDB catalog.
type Catalog struct {
	// sqlModes is the session sql_mode as the statements run so far leave it,
	// which the next Exec parses under.
	sqlModes parseSession

	databases          map[string]*Database // lowered name -> Database
	temporary          map[string]*Database // lowered name -> the session's temporary tables and sequences in that database (openDatabase)
	triggersCreated    int
	triggerOrderSynced bool // true when seeded via LoadMetadata, whose trigger lists are in ACTION_ORDER
	currentDB          string
	defaultCharset     string
	defaultCollation   string
	charsetClient      string
	collationConn      string
	foreignKeyChecks   bool // SET foreign_key_checks (default true)
	loadingSDL         bool // true while LoadSDLWithVersion executes statements
	validatingViewBody bool // true while analyzeViewBodyFor validates a view body
	validatingViewDB   *Database
	session            SessionState
}

// SessionState holds the session settings the catalog follows. MariaDB has no
// generated invisible primary key, so no sql_generate_invisible_primary_key or
// show_gipk_in_create_table_and_information_schema: both answer 1193. Measured
// on mariadb:11.8.8.
type SessionState struct {
	ForeignKeyChecks             bool
	CharsetClient                string
	CollationConnection          string
	ExplicitDefaultsForTimestamp bool
	SQLMode                      string
	// InnodbStrict is innodb_strict_mode, which refuses a table option InnoDB
	// does not take rather than leave it out.
	InnodbStrict bool
	// Version is the release whose stored form the diff and the generated
	// migration reproduce.
	Version Version
}

func New() *Catalog {
	session := defaultSessionState()
	return &Catalog{
		databases:        make(map[string]*Database),
		temporary:        make(map[string]*Database),
		defaultCharset:   "utf8mb4",
		defaultCollation: "utf8mb4_uca1400_ai_ci",
		charsetClient:    session.CharsetClient,
		collationConn:    session.CollationConnection,
		foreignKeyChecks: session.ForeignKeyChecks,
		session:          session,
	}
}

func defaultSessionState() SessionState {
	return SessionState{
		ForeignKeyChecks:             true,
		CharsetClient:                "utf8mb4",
		CollationConnection:          "utf8mb4_uca1400_ai_ci",
		ExplicitDefaultsForTimestamp: true,
		SQLMode:                      "DEFAULT",
		InnodbStrict:                 true,
	}
}

// ForeignKeyChecks returns whether FK validation is enabled.
func (c *Catalog) ForeignKeyChecks() bool { return c.session.ForeignKeyChecks }

// SetForeignKeyChecks enables or disables FK validation.
func (c *Catalog) SetForeignKeyChecks(v bool) {
	c.foreignKeyChecks = v
	c.session.ForeignKeyChecks = v
}

func (c *Catalog) SetCurrentDatabase(name string) { c.currentDB = name }
func (c *Catalog) CurrentDatabase() string        { return c.currentDB }

func (c *Catalog) GetDatabase(name string) *Database {
	return c.databases[toLower(name)]
}

func (c *Catalog) Databases() []*Database {
	result := make([]*Database, 0, len(c.databases))
	for _, db := range c.databases {
		result = append(result, db)
	}
	return result
}

// temporaryDatabase returns the session's temporary tables and sequences in a
// database, the current one for "". MariaDB keeps them apart from the
// database's own, which a temporary one of their name hides, and needs no
// database to hold them: they outlive DROP DATABASE (mariadb:11.8.8).
func (c *Catalog) temporaryDatabase(name string) (*Database, error) {
	if name == "" {
		name = c.currentDB
	}
	if name == "" {
		return nil, errNoDatabaseSelected()
	}
	key := toLower(name)
	tmp := c.temporary[key]
	if tmp == nil {
		tmp = newDatabase(name, c.defaultCharset, c.defaultCollation)
		c.temporary[key] = tmp
	}
	if db := c.databases[key]; db != nil {
		tmp.Name, tmp.Charset, tmp.Collation = db.Name, db.Charset, db.Collation
	}
	tmp.version = c.session.Version
	return tmp, nil
}

// openDatabase returns what holds the table or sequence a statement means by a
// name: the session's temporary ones of the database when they have it, or else
// the database.
func (c *Catalog) openDatabase(dbName, name string) (*Database, error) {
	if tmp, err := c.temporaryDatabase(dbName); err == nil && (tmp.Tables[toLower(name)] != nil || tmp.Sequences[toLower(name)] != nil) {
		return tmp, nil
	}
	return c.resolveDatabase(dbName)
}

func (c *Catalog) resolveDatabase(name string) (*Database, error) {
	if name == "" {
		name = c.currentDB
	}
	if name == "" {
		return nil, errNoDatabaseSelected()
	}
	db := c.GetDatabase(name)
	if db == nil {
		return nil, errUnknownDatabase(name)
	}
	return db, nil
}
