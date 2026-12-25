package catalog

import (
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// applyKeptTableOption sets a table option the table keeps until a statement
// names it again, as CREATE TABLE and ALTER TABLE both take it: an ALTER TABLE
// that does not name the option keeps the table's (mysql: sql/handler.cc,
// HA_CREATE_INFO::init_create_options_from_share, and
// storage/myisammrg/ha_myisammrg.cc, ha_myisammrg::update_create_info, for a
// MERGE table's INSERT_METHOD and UNION).
func (c *Catalog) applyKeptTableOption(tbl *Table, opt *nodes.TableOption) {
	switch toLower(opt.Name) {
	case "storage":
		tbl.StorageMedia = strings.ToUpper(opt.Value)
	case "tablespace":
		// TABLESPACE ts STORAGE DISK names both; a TABLESPACE alone keeps the
		// table's STORAGE.
		if opt.Storage != "" {
			tbl.StorageMedia = strings.ToUpper(opt.Storage)
		}
	case "connection":
		tbl.Connection = opt.Value
	case "secondary_engine_attribute":
		tbl.SecondaryEngineAttribute = opt.Value
	case "insert_method":
		tbl.InsertMethod = strings.ToUpper(opt.Value)
	case "union":
		tbl.MergeTables = c.mergeTables(opt.Value)
	}
}

// mergeTables reads the tables of a UNION option, which the parser writes as
// a list of names joined by commas, each with its database before a dot where
// the statement names one. A table without a database is in the session's
// current database, as MySQL resolves any table a statement lists; the names
// are stored as the server stores them.
func (c *Catalog) mergeTables(value string) []MergeTable {
	if value == "" {
		return nil
	}
	var tables []MergeTable
	for _, name := range strings.Split(value, ",") {
		db, table, ok := strings.Cut(name, ".")
		if !ok {
			db, table = c.currentDB, name
		}
		tables = append(tables, MergeTable{Database: c.storedName(db), Name: c.storedName(table)})
	}
	return tables
}

// isMergeEngine reports whether engine is the MERGE engine, MRG_MyISAM.
func isMergeEngine(engine string) bool {
	return eqFoldStr(engine, "MRG_MyISAM") || eqFoldStr(engine, "MERGE")
}

// dropMergeOptions forgets a MERGE table's INSERT_METHOD and UNION on a table
// of another engine, which keeps neither: only the MERGE engine's handler
// stores and writes them (ha_myisammrg::append_create_info), and a table that
// becomes a MERGE table later has no tables of its own.
func dropMergeOptions(tbl *Table) {
	if !isMergeEngine(tbl.Engine) {
		tbl.InsertMethod, tbl.MergeTables = "", nil
	}
}
