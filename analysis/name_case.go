package analysis

import (
	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
)

// ObjectNamesCaseSensitive reports whether a server of kind compares
// database, schema, table and view names as written. lowerCaseTableNames is
// the server's lower_case_table_names on MySQL, MariaDB, OceanBase and Doris.
func ObjectNamesCaseSensitive(kind engine.Kind, lowerCaseTableNames int32) bool {
	switch kind {
	case engine.TiDB, engine.Spanner:
		// Spanner folds every schema object name; its database IDs are lowercase.
		return false
	case engine.MySQL, engine.MariaDB, engine.OceanBase, engine.Doris:
		// Doris's lower_case_table_names covers table names only, but a
		// database name in another case is one Doris rejects.
		return lowerCaseTableNames == 0
	case engine.MSSQL:
		// The server's default collation, which decides database names, is
		// case-insensitive by default and not synced.
		return false
	default:
		return true
	}
}

// DatabaseNameCase reports whether database compares the names in it as
// written: object names (schemas, tables, views), and detail names (columns,
// indexes, routines, sequences). serverObjects is the object answer the
// caller holds for the server, normally ObjectNamesCaseSensitive's; it stands
// unless the engine decides case per database.
func DatabaseNameCase(kind engine.Kind, serverObjects bool, database *metadata.DatabaseSchemaMetadata) (objects, details bool) {
	switch kind {
	case engine.MSSQL:
		// A SQL Server database compares the names in it by its own catalog
		// collation, which the sync records.
		return database.GetCaseSensitiveNames(), database.GetCaseSensitiveNames()
	case engine.MySQL, engine.MariaDB, engine.TiDB, engine.OceanBase, engine.Doris, engine.StarRocks, engine.Spanner, engine.BigQuery:
		// These fold detail names whatever they do with table names.
		return serverObjects, false
	default:
		return serverObjects, true
	}
}
