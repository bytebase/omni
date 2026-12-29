package catalog

import nodes "github.com/bytebase/omni/tidb/ast"

// Catalog is the in-memory TiDB catalog.
type Catalog struct {
	// sqlModes is the session sql_mode as the statements run so far leave it,
	// which the next Exec parses under and a stored TTL expression is read
	// again under.
	sqlModes parseSession

	databases         map[string]*Database        // lowered name -> Database
	placementPolicies map[string]*PlacementPolicy // lowered name -> PlacementPolicy (TiDB)
	// orphanedTemporary holds the temporary tables of the databases the session
	// dropped, which outlive them (v8.5.5).
	orphanedTemporary map[string]map[string]*Table
	rangePolicies     map[string]string // lowered range name -> policy ALTER RANGE set (TiDB)
	currentDB         string
	defaultCharset    string
	defaultCollation  string
	foreignKeyChecks  bool // SET foreign_key_checks (default true)
	// alterBefore is the table as an ALTER TABLE of several actions found it,
	// while the actions run: TiDB has judged the foreign keys they add against
	// it, and whether each needs an index (nil otherwise).
	alterBefore *Table
	// checkConstraints is tidb_enable_check_constraint, OFF by default. While it
	// is off, v8.5.5 parses CHECK and keeps nothing: a CHECK clause in CREATE or
	// ALTER TABLE adds no constraint, and DROP CHECK, DROP CONSTRAINT and ALTER
	// CHECK succeed whatever they name (read on 2026-11-06).
	checkConstraints bool
	// nonStrict records a session sql_mode with neither STRICT_TRANS_TABLES nor
	// STRICT_ALL_TABLES nor TRADITIONAL. The server's default is strict, which
	// the zero value stands for.
	nonStrict bool
	// droppingTables holds, while DROP TABLE runs, the "db.table" keys of the
	// tables it drops, whose foreign keys hold no parent back.
	droppingTables map[string]bool
	// pendingRetargets holds the foreign key retargeting the renames of the
	// running ALTER TABLE queued, applied once the statement holds.
	pendingRetargets []func()
	// loadingMetadata is true while LoadMetadata runs. A snapshot lists every
	// index its tables have, the ones TiDB made for a foreign key too, which a
	// release before v6.6 did not.
	loadingMetadata bool
	// alterExisting holds the constraints the table the running ALTER TABLE
	// changes began with: a column rename moves the references of those, not
	// of a key the statement adds, which names its columns as they end.
	alterExisting map[*Constraint]bool
	// extendedStats is tidb_enable_extended_stats, OFF by default in TiDB v8.5.5.
	extendedStats bool
	// tiflashServerCount models the cluster's available TiFlash store count for
	// SET TIFLASH REPLICA validation. -1 (the default) leaves replica counts
	// unconstrained for offline schema modeling; >= 0 enforces TiDB's check that
	// replica count <= server count (1105).
	tiflashServerCount int
	// following is the views whose columns are being resolved, set on the
	// copies of the catalog that followView makes and nil on the catalog itself.
	following *followedView
}

func New() *Catalog {
	return &Catalog{
		databases:          make(map[string]*Database),
		placementPolicies:  make(map[string]*PlacementPolicy),
		orphanedTemporary:  make(map[string]map[string]*Table),
		rangePolicies:      make(map[string]string),
		defaultCharset:     "utf8mb4",
		defaultCollation:   "utf8mb4_bin", // TiDB v8.5 default (MySQL 8.0 uses utf8mb4_0900_ai_ci)
		foreignKeyChecks:   true,
		tiflashServerCount: -1,
	}
}

// CheckConstraints reports whether tidb_enable_check_constraint is on.
func (c *Catalog) CheckConstraints() bool { return c.checkConstraints }

// SetCheckConstraints sets tidb_enable_check_constraint.
func (c *Catalog) SetCheckConstraints(v bool) { c.checkConstraints = v }

// ExtendedStats reports whether tidb_enable_extended_stats is on.
func (c *Catalog) ExtendedStats() bool { return c.extendedStats }

// SetExtendedStats sets tidb_enable_extended_stats.
func (c *Catalog) SetExtendedStats(v bool) { c.extendedStats = v }

// TiFlashServerCount returns the configured TiFlash server count (-1 means unconstrained).
func (c *Catalog) TiFlashServerCount() int { return c.tiflashServerCount }

// SetTiFlashServerCount sets the TiFlash server count used to validate SET TIFLASH REPLICA.
func (c *Catalog) SetTiFlashServerCount(n int) { c.tiflashServerCount = n }

// ForeignKeyChecks returns whether FK validation is enabled.
func (c *Catalog) ForeignKeyChecks() bool { return c.foreignKeyChecks }

// SetForeignKeyChecks enables or disables FK validation.
func (c *Catalog) SetForeignKeyChecks(v bool) { c.foreignKeyChecks = v }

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

// databaseFor resolves the database a statement creates ref in, which needs
// the privilege there. A database TiDB keeps in memory gives no user any but
// SELECT, so CREATE TABLE information_schema.t is 1142 (RequestVerification in
// privilege/privileges/privileges.go).
func (c *Catalog) databaseFor(privilege string, ref *nodes.TableRef) (*Database, error) {
	if isMemoryDatabase(c.schemaOf(ref)) {
		return nil, errTableAccessDenied(privilege, ref.Name)
	}
	return c.resolveDatabase(ref.Schema)
}

// databaseOf is databaseFor for a statement that changes an object that is
// there already.
func (c *Catalog) databaseOf(privilege string, ref *nodes.TableRef) (*Database, error) {
	if isMemoryDatabase(c.schemaOf(ref)) {
		return nil, errTableAccessDenied(privilege, ref.Name)
	}
	return c.databaseHolding(ref)
}

// databaseHolding resolves the database of an object that has to be there
// already. TiDB looks the object up and not its database, so a database that
// does not exist is one that holds nothing: ALTER TABLE nodb.t is 1146 and DROP
// TABLE nodb.t is 1051, where CREATE TABLE nodb.t is 1049. The session's
// temporary tables outlive their database.
func (c *Catalog) databaseHolding(ref *nodes.TableRef) (*Database, error) {
	name := c.schemaOf(ref)
	if name == "" {
		return nil, errNoDatabaseSelected()
	}
	if db := c.GetDatabase(name); db != nil {
		return db, nil
	}
	return &Database{Name: name, TempTables: c.orphanedTemporary[toLower(name)]}, nil
}

// schemaOf returns the database ref names, the session's when it names none.
func (c *Catalog) schemaOf(ref *nodes.TableRef) string {
	if ref.Schema != "" {
		return ref.Schema
	}
	return c.currentDB
}

// isMemoryDatabase reports whether name is a database TiDB keeps in memory
// (IsMemDB in util/misc.go).
func isMemoryDatabase(name string) bool {
	switch toLower(name) {
	case "information_schema", "performance_schema", "metrics_schema":
		return true
	}
	return false
}

// isSystemDatabase reports whether name is a database TiDB creates and stores
// (IsSysDB in util/misc.go).
func isSystemDatabase(name string) bool {
	switch toLower(name) {
	case "mysql", "sys":
		return true
	}
	return false
}

// checkDroppable refuses the tables of mysql TiDB runs on, which no DROP takes
// (isUndroppableTable in ddl/executor.go).
func checkDroppable(db *Database, name string) error {
	if toLower(db.Name) != "mysql" {
		return nil
	}
	switch toLower(name) {
	case "tidb", "gc_delete_range", "gc_delete_range_done":
		return errDropSystemTable(name)
	}
	return nil
}
