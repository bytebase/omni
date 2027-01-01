package driver

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	gomssqldb "github.com/microsoft/go-mssqldb"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/analysis"
	"github.com/bytebase/omni/mssql/catalog"
)

// tableKey identifies a table, or a view, in one schema.
type tableKey struct {
	Schema string
	Table  string
}

// SyncDatabase reads the full schema metadata of the driver's database. A
// database that is not there is driver.ErrNotFound.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	metadata, err := SyncDatabase(ctx, d.db, d.databaseName)
	if err != nil {
		return nil, wrapSyncError(d.databaseName, err)
	}
	return metadata, nil
}

// wrapSyncError reports a database SQL Server says it does not have as
// driver.ErrNotFound: a sync names the database it reads, so its absence is the
// object the call asked for and not a failure of the sync.
//
// 4060 and 911 are the server's answer for a database the login may not open;
// 4063 is what it says when the login may fall back to its default database,
// which go-mssqldb reports as the connect error. A database that is not there
// is refused when the connection opens, so the answer arrives before any
// statement does.
func wrapSyncError(database string, err error) error {
	var engineError gomssqldb.Error
	if errors.As(err, &engineError) {
		switch engineError.Number {
		case 911, 4060, 4063:
			return fmt.Errorf("%w: database %q does not exist", driver.ErrNotFound, database)
		}
	}
	return err
}

// SyncDatabase reads the full schema metadata of database through db, a
// connection the caller opened. The Driver method is this on its own pool; a
// caller that owns a connection, such as a catalog fidelity test, calls this.
func SyncDatabase(ctx context.Context, db *sql.DB, databaseName string) (*metadatapb.DatabaseSchemaMetadata, error) {
	txn, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer txn.Rollback()

	schemaNames, schemaComments, err := getSchemas(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get schemas from database %q: %w", databaseName, err)
	}
	since, err := getServerFeatures(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to read the catalog views of database %q: %w", databaseName, err)
	}
	columnMap, err := getTableColumns(txn, schemaNames, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get table columns from database %q: %w", databaseName, err)
	}
	// Keys and indexes are read once for tables and views alike: an indexed
	// view's indexes are in sys.indexes beside the tables'.
	indexMap, err := getKeyAndIndexes(txn, schemaNames, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get indices from database %q: %w", databaseName, err)
	}
	compression, err := getDataCompression(txn, schemaNames)
	if err != nil {
		return nil, fmt.Errorf("failed to get data compression from database %q: %w", databaseName, err)
	}
	for key, indexes := range indexMap {
		for _, index := range indexes {
			if index.Type != "SPATIAL" {
				index.DataCompression = compression[key][index.Name]
			}
		}
	}
	if err := setIndexOptions(txn, schemaNames, indexMap, since); err != nil {
		return nil, fmt.Errorf("failed to get index options from database %q: %w", databaseName, err)
	}
	if err := setSelectiveXMLPaths(txn, schemaNames, indexMap); err != nil {
		return nil, fmt.Errorf("failed to get selective XML indexes from database %q: %w", databaseName, err)
	}
	partitionObjects, err := getPartitionObjects(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get partition functions and schemes from database %q: %w", databaseName, err)
	}
	partitionBy, err := getPartitionBy(txn, schemaNames, indexMap)
	if err != nil {
		return nil, fmt.Errorf("failed to get partitioned tables from database %q: %w", databaseName, err)
	}
	checkMap, err := getChecks(txn, schemaNames)
	if err != nil {
		return nil, fmt.Errorf("failed to get checks from database %q: %w", databaseName, err)
	}
	tableMap, err := getTables(txn, schemaNames, columnMap, indexMap, checkMap, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get tables from database %q: %w", databaseName, err)
	}
	typeMap, err := getUserDefinedTypes(txn, schemaNames, columnMap, indexMap, checkMap)
	if err != nil {
		return nil, fmt.Errorf("failed to get user-defined types from database %q: %w", databaseName, err)
	}
	for schemaName, tables := range tableMap {
		for _, table := range tables {
			table.DataCompression = compression[tableKey{Schema: schemaName, Table: table.Name}][""]
			table.PartitionBy = partitionBy[tableKey{Schema: schemaName, Table: table.Name}]
		}
	}
	viewMap, err := getViews(txn, columnMap, indexMap)
	if err != nil {
		return nil, fmt.Errorf("failed to get views from database %q: %w", databaseName, err)
	}
	sequenceMap, err := getSequences(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get sequences from database %q: %w", databaseName, err)
	}
	functionMap, err := getFunctions(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get functions from database %q: %w", databaseName, err)
	}
	procedureMap, err := getProcedures(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get procedures from database %q: %w", databaseName, err)
	}
	tableTriggers, viewTriggers, err := getTriggers(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get triggers from database %q: %w", databaseName, err)
	}
	synonymMap, err := getSynonyms(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get synonyms from database %q: %w", databaseName, err)
	}
	// Changes run as the user that syncs, so this is where their unqualified
	// names land. The database's collation is what a character column written
	// without COLLATE takes, so a diff can compare such a column exactly. Names
	// compare by the catalog's collation instead, which on Azure SQL Database is
	// SQL_Latin1_General_CP1_CI_AS by default whatever the database's is.
	var defaultSchema string
	var collation sql.NullString
	var caseInsensitiveNames sql.NullInt32
	if err := txn.QueryRow(`SELECT SCHEMA_NAME(), CONVERT(nvarchar(128), DATABASEPROPERTYEX(DB_NAME(), 'Collation')),
	CONVERT(int, COLLATIONPROPERTY((SELECT collation_name FROM sys.system_columns WHERE object_id = OBJECT_ID('sys.objects') AND name = 'name'), 'ComparisonStyle')) & 1`).Scan(&defaultSchema, &collation, &caseInsensitiveNames); err != nil {
		return nil, fmt.Errorf("failed to get the default schema of database %q: %w", databaseName, err)
	}
	for schemaName, tables := range tableMap {
		for i := range tables {
			table := tables[i]
			if triggers, ok := tableTriggers[tableKey{Schema: schemaName, Table: table.Name}]; ok {
				table.Triggers = append(table.Triggers, triggers...)
			}
		}
	}
	for schemaName, views := range viewMap {
		for i := range views {
			view := views[i]
			if triggers, ok := viewTriggers[tableKey{Schema: schemaName, Table: view.Name}]; ok {
				view.Triggers = append(view.Triggers, triggers...)
			}
		}
	}

	if err := txn.Commit(); err != nil {
		return nil, err
	}
	if err := addEncryptedViewReads(ctx, db, viewMap); err != nil {
		return nil, fmt.Errorf("failed to get what the encrypted views of database %q read: %w", databaseName, err)
	}

	databaseMetadata := &metadatapb.DatabaseSchemaMetadata{
		Name:               databaseName,
		DefaultSchema:      defaultSchema,
		Collation:          collation.String,
		CaseSensitiveNames: caseInsensitiveNames.Valid && caseInsensitiveNames.Int32 == 0,
		OtherObjects:       partitionObjects,
	}
	for _, schemaName := range schemaNames {
		databaseMetadata.Schemas = append(databaseMetadata.Schemas, &metadatapb.SchemaMetadata{
			Name:       schemaName,
			Comment:    schemaComments[schemaName],
			Tables:     tableMap[schemaName],
			Views:      viewMap[schemaName],
			Sequences:  sequenceMap[schemaName],
			Functions:  functionMap[schemaName],
			Procedures: procedureMap[schemaName],
			Synonyms:   synonymMap[schemaName],

			UserDefinedTypes: typeMap[schemaName],
		})
	}
	return databaseMetadata, nil
}

// serverFeatures is which releases of SQL Server the catalog views of the
// server are at least of. Azure SQL has all of them.
type serverFeatures struct {
	// sys.periods, sys.masked_columns, sys.columns.is_hidden and
	// sys.indexes.compression_delay.
	v2016 bool
	// The history retention period and the graph columns.
	v2017 bool
	// sys.edge_constraints and sys.indexes.optimize_for_sequential_key.
	v2019 bool
}

func getServerFeatures(txn *sql.Tx) (serverFeatures, error) {
	var since serverFeatures
	err := txn.QueryRow(`SELECT
		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END,
		CASE WHEN COL_LENGTH('sys.indexes', 'optimize_for_sequential_key') IS NULL THEN 0 ELSE 1 END`).Scan(&since.v2016, &since.v2017, &since.v2019)
	return since, err
}

// getSystemTime reads each table's PERIOD FOR SYSTEM_TIME and system
// versioning, keyed by object id.
func getSystemTime(txn *sql.Tx, since serverFeatures) (map[int]*metadatapb.SystemTimeMetadata, error) {
	systemTime := make(map[int]*metadatapb.SystemTimeMetadata)
	if !since.v2016 {
		return systemTime, nil
	}
	retention := "NULL, NULL"
	if since.v2017 {
		retention = "t.history_retention_period, t.history_retention_period_unit_desc"
	}
	rows, err := txn.Query(fmt.Sprintf(`
		SELECT
			t.object_id,
			COL_NAME(p.object_id, p.start_column_id),
			COL_NAME(p.object_id, p.end_column_id),
			t.temporal_type,
			OBJECT_SCHEMA_NAME(t.history_table_id),
			OBJECT_NAME(t.history_table_id),
			%s
		FROM sys.periods p
		INNER JOIN sys.tables t ON t.object_id = p.object_id`, retention))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var objectID, temporalType int
		var start, end string
		var historySchema, historyTable, retentionUnit sql.NullString
		var retentionPeriod sql.NullInt64
		if err := rows.Scan(&objectID, &start, &end, &temporalType, &historySchema, &historyTable, &retentionPeriod, &retentionUnit); err != nil {
			return nil, err
		}
		period := &metadatapb.SystemTimeMetadata{StartColumn: start, EndColumn: end}
		// temporal_type 2 is SYSTEM_VERSIONED_TEMPORAL_TABLE.
		if temporalType == 2 {
			period.SystemVersioning = true
			period.HistorySchema = historySchema.String
			period.HistoryTable = historyTable.String
			if retentionPeriod.Valid && retentionPeriod.Int64 > 0 && retentionUnit.Valid {
				period.HistoryRetentionPeriod = fmt.Sprintf("%d %s", retentionPeriod.Int64, retentionUnit.String)
			}
		}
		systemTime[objectID] = period
	}
	return systemTime, rows.Err()
}

// getDataCompression reads the DATA_COMPRESSION of each heap and index that
// is not the default, keyed by index name and by "" for a heap. An object
// whose partitions differ is left out: metadata holds one value per object.
func getDataCompression(txn *sql.Tx, schemas []string) (map[tableKey]map[string]string, error) {
	rows, err := txn.Query(fmt.Sprintf(`
		SELECT s.name, o.name, ISNULL(i.name, ''), MIN(p.data_compression_desc), MAX(p.data_compression_desc)
		FROM sys.partitions p
		INNER JOIN sys.indexes i ON i.object_id = p.object_id AND i.index_id = p.index_id
		INNER JOIN sys.objects o ON o.object_id = p.object_id
		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
		WHERE s.name IN (%s) AND o.type IN ('U', 'V')
		GROUP BY s.name, o.name, i.index_id, i.name`, quoteList(schemas)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	compression := make(map[tableKey]map[string]string)
	for rows.Next() {
		var schemaName, objectName, indexName, low, high string
		if err := rows.Scan(&schemaName, &objectName, &indexName, &low, &high); err != nil {
			return nil, err
		}
		if low != high || low == "NONE" || low == "COLUMNSTORE" {
			continue
		}
		key := tableKey{Schema: schemaName, Table: objectName}
		if compression[key] == nil {
			compression[key] = make(map[string]string)
		}
		compression[key][indexName] = low
	}
	return compression, rows.Err()
}

// setIndexOptions reads what the WITH clause of each index states beside
// DATA_COMPRESSION, where it is not the default, and whether the index is
// disabled. A spatial index has its options in its SpatialConfig.
func setIndexOptions(txn *sql.Tx, schemas []string, indexMap map[tableKey][]*metadatapb.IndexMetadata, since serverFeatures) error {
	delay, sequential := "NULL", "CAST(0 AS bit)"
	if since.v2016 {
		delay = "i.compression_delay"
	}
	if since.v2019 {
		sequential = "i.optimize_for_sequential_key"
	}
	rows, err := txn.Query(fmt.Sprintf(`
		SELECT s.name, o.name, i.name, i.type_desc, i.is_disabled, i.fill_factor, i.is_padded, i.ignore_dup_key,
			ISNULL(st.no_recompute, 0), i.allow_row_locks, i.allow_page_locks, %s, %s
		FROM sys.indexes i
		INNER JOIN sys.objects o ON o.object_id = i.object_id
		INNER JOIN (
			SELECT object_id, schema_id FROM sys.objects WHERE type IN ('U', 'V')
			UNION ALL
			SELECT type_table_object_id, schema_id FROM sys.table_types
		) os ON os.object_id = i.object_id
		INNER JOIN sys.schemas s ON s.schema_id = os.schema_id
		LEFT JOIN sys.stats st ON st.object_id = i.object_id AND st.stats_id = i.index_id
		WHERE i.index_id > 0 AND s.name IN (%s)`, sequential, delay, quoteList(schemas)))
	if err != nil {
		return err
	}
	defer rows.Close()
	type indexState struct {
		options  []string
		disabled bool
	}
	states := make(map[tableKey]map[string]indexState)
	for rows.Next() {
		var key tableKey
		var name, kind string
		var state indexState
		var fillFactor int
		var padded, ignoreDuplicates, noRecompute, rowLocks, pageLocks, sequentialKey bool
		var compressionDelay sql.NullInt64
		if err := rows.Scan(&key.Schema, &key.Table, &name, &kind, &state.disabled, &fillFactor, &padded, &ignoreDuplicates,
			&noRecompute, &rowLocks, &pageLocks, &sequentialKey, &compressionDelay); err != nil {
			return err
		}
		add := func(stated bool, option string) {
			if stated {
				state.options = append(state.options, option)
			}
		}
		switch {
		case kind == "SPATIAL":
		case strings.HasSuffix(kind, "COLUMNSTORE"):
			add(compressionDelay.Int64 > 0, fmt.Sprintf("COMPRESSION_DELAY=%d", compressionDelay.Int64))
		default:
			add(padded, "PAD_INDEX=ON")
			add(fillFactor > 0, fmt.Sprintf("FILLFACTOR=%d", fillFactor))
			add(ignoreDuplicates, "IGNORE_DUP_KEY=ON")
			add(noRecompute, "STATISTICS_NORECOMPUTE=ON")
			add(!rowLocks, "ALLOW_ROW_LOCKS=OFF")
			add(!pageLocks, "ALLOW_PAGE_LOCKS=OFF")
			add(sequentialKey, "OPTIMIZE_FOR_SEQUENTIAL_KEY=ON")
		}
		if states[key] == nil {
			states[key] = make(map[string]indexState)
		}
		states[key][name] = state
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for key, indexes := range indexMap {
		for _, index := range indexes {
			state := states[key][index.Name]
			index.Options, index.Disabled = state.options, state.disabled
		}
	}
	return nil
}

// getPartitionObjects reads the partition functions, then the partition
// schemes. Each scheme is written as on the PRIMARY filegroup, since a dump
// makes no filegroups.
func getPartitionObjects(txn *sql.Tx) ([]*metadatapb.ObjectMetadata, error) {
	rows, err := txn.Query(`
		SELECT f.name, f.boundary_value_on_right, t.name, p.max_length, p.precision, p.scale, p.collation_name,
			CASE
				WHEN v.boundary_id IS NULL THEN NULL
				WHEN v.value IS NULL THEN 'NULL'
				WHEN b.type IN ('binary', 'varbinary') THEN CONVERT(nvarchar(max), CONVERT(varbinary(8000), v.value), 1)
				WHEN b.type IN ('float', 'real') THEN CONVERT(nvarchar(max), v.value, 3)
				WHEN b.type IN ('money', 'smallmoney') THEN CONVERT(nvarchar(max), v.value, 2)
				WHEN b.type IN ('bigint', 'int', 'smallint', 'tinyint', 'bit', 'decimal', 'numeric') THEN CONVERT(nvarchar(max), v.value)
				ELSE 'N''' + REPLACE(CONVERT(nvarchar(max), v.value, 126), '''', '''''') + ''''
			END
		FROM sys.partition_functions f
		INNER JOIN sys.partition_parameters p ON p.function_id = f.function_id
		INNER JOIN sys.types t ON t.user_type_id = p.user_type_id
		LEFT JOIN sys.partition_range_values v ON v.function_id = f.function_id
		OUTER APPLY (SELECT CONVERT(nvarchar(128), SQL_VARIANT_PROPERTY(v.value, 'BaseType')) AS type) b
		WHERE f.is_system = 0
		ORDER BY f.name, v.boundary_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var objects []*metadatapb.ObjectMetadata
	var heads []string
	var values [][]string
	for rows.Next() {
		var name string
		var right bool
		var typeName, collation, value sql.NullString
		var maxLength, precision, scale sql.NullInt64
		if err := rows.Scan(&name, &right, &typeName, &maxLength, &precision, &scale, &collation, &value); err != nil {
			return nil, err
		}
		if len(objects) == 0 || objects[len(objects)-1].Name != name {
			parameter, err := getColumnType(sql.NullString{}, typeName, sql.NullBool{}, sql.NullBool{}, precision, scale, maxLength)
			if err != nil {
				return nil, err
			}
			if collation.String != "" {
				parameter += " COLLATE " + collation.String
			}
			side := "LEFT"
			if right {
				side = "RIGHT"
			}
			objects = append(objects, &metadatapb.ObjectMetadata{Type: "PARTITION FUNCTION", Name: name})
			heads = append(heads, fmt.Sprintf("(%s) AS RANGE %s", parameter, side))
			values = append(values, nil)
		}
		if value.Valid {
			values[len(values)-1] = append(values[len(values)-1], value.String)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, object := range objects {
		object.Clauses = []string{heads[i], "FOR VALUES (" + strings.Join(values[i], ", ") + ")"}
	}

	schemes, err := txn.Query(`
		SELECT s.name, f.name
		FROM sys.partition_schemes s
		INNER JOIN sys.partition_functions f ON f.function_id = s.function_id
		WHERE s.is_system = 0
		ORDER BY s.name`)
	if err != nil {
		return nil, err
	}
	defer schemes.Close()
	for schemes.Next() {
		var name, function string
		if err := schemes.Scan(&name, &function); err != nil {
			return nil, err
		}
		objects = append(objects, &metadatapb.ObjectMetadata{Type: "PARTITION SCHEME", Name: name, Clauses: []string{"AS PARTITION " + bracket(function), "ALL TO ([PRIMARY])"}})
	}
	return objects, schemes.Err()
}

// getPartitionBy reads the ON clause of each partitioned table, and sets that
// of each index that is not where its table is, which an index without the
// clause is.
func getPartitionBy(txn *sql.Tx, schemas []string, indexMap map[tableKey][]*metadatapb.IndexMetadata) (map[tableKey]string, error) {
	rows, err := txn.Query(fmt.Sprintf(`
		SELECT s.name, o.name, CONVERT(bit, CASE WHEN o.type = 'V' THEN 1 ELSE 0 END), i.index_id, ISNULL(i.name, ''), ps.name, c.name
		FROM sys.indexes i
		INNER JOIN sys.objects o ON o.object_id = i.object_id
		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
		LEFT JOIN sys.partition_schemes ps ON ps.data_space_id = i.data_space_id
		LEFT JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id AND ic.partition_ordinal = 1
		LEFT JOIN sys.columns c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
		-- Heaps and rowstore and columnstore indexes: no other index states it.
		WHERE s.name IN (%s) AND o.type IN ('U', 'V') AND i.type IN (0, 1, 2, 5, 6)
			AND EXISTS (SELECT 1 FROM sys.indexes pi INNER JOIN sys.partition_schemes pps ON pps.data_space_id = pi.data_space_id WHERE pi.object_id = i.object_id)
		ORDER BY s.name, o.name, i.index_id`, quoteList(schemas)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	partitionBy := make(map[tableKey]string)
	for rows.Next() {
		var key tableKey
		var view bool
		var indexID int
		var indexName string
		var scheme, column sql.NullString
		if err := rows.Scan(&key.Schema, &key.Table, &view, &indexID, &indexName, &scheme, &column); err != nil {
			return nil, err
		}
		on := ""
		if scheme.Valid {
			on = fmt.Sprintf("ON %s(%s)", bracket(scheme.String), bracket(column.String))
		}
		inherited := partitionBy[key]
		if indexID < 2 {
			partitionBy[key] = on
		}
		// The clustered index of a table has the table's, and a view has none.
		if indexID < 2 && !view || on == inherited {
			continue
		}
		if on == "" {
			on = "ON [PRIMARY]"
		}
		for _, index := range indexMap[key] {
			if index.Name == indexName {
				index.Clauses = []string{on}
			}
		}
	}
	return partitionBy, rows.Err()
}

// setSelectiveXMLPaths sets the namespaces and the paths of each selective XML
// index.
func setSelectiveXMLPaths(txn *sql.Tx, schemas []string, indexMap map[tableKey][]*metadatapb.IndexMetadata) error {
	rows, err := txn.Query(fmt.Sprintf(`
		SELECT s.name, o.name, i.name, x.is_path, x.text, x.type_name, x.max_length, x.precision, x.scale, x.is_singleton
		FROM (
			SELECT object_id, index_id, 0 AS is_path, CASE WHEN is_default_uri = 1 THEN 0 ELSE 1 END AS position, prefix COLLATE DATABASE_DEFAULT AS name,
				CASE WHEN is_default_uri = 1 THEN 'DEFAULT ' ELSE '' END + '''' + REPLACE(uri COLLATE DATABASE_DEFAULT, '''', '''''') + '''' + ISNULL(' AS ' + QUOTENAME(prefix), '') AS text,
				NULL AS type_name, NULL AS max_length, NULL AS precision, NULL AS scale, 0 AS is_singleton
			FROM sys.selective_xml_index_namespaces
			UNION ALL
			SELECT p.object_id, p.index_id, 1, p.path_id, p.name COLLATE DATABASE_DEFAULT,
				QUOTENAME(p.name) + ' = ''' + REPLACE(p.path COLLATE DATABASE_DEFAULT, '''', '''''') + '''' + CASE
					WHEN p.path_type_desc = 'SQL' THEN ' AS SQL '
					WHEN p.is_node = 1 THEN ' AS XQUERY ''node()'''
					WHEN p.is_singleton = 1 OR q.type <> '' OR q.length <> '' THEN ' AS XQUERY' + q.type + q.length
					ELSE ''
				END,
				t.name, p.max_length, p.precision, p.scale, p.is_singleton
			FROM sys.selective_xml_index_paths p
			LEFT JOIN sys.types t ON t.user_type_id = p.user_type_id
			CROSS APPLY (SELECT
				CASE WHEN p.is_xquery_type_inferred = 0 THEN ISNULL(' ''' + p.xquery_type_description COLLATE DATABASE_DEFAULT + '''', '') ELSE '' END AS type,
				CASE WHEN p.is_xquery_max_length_inferred = 0 AND p.xquery_max_length > 0 THEN ' MAXLENGTH(' + CONVERT(nvarchar(10), p.xquery_max_length) + ')' ELSE '' END AS length
			) q
		) x
		INNER JOIN sys.indexes i ON i.object_id = x.object_id AND i.index_id = x.index_id
		INNER JOIN sys.objects o ON o.object_id = i.object_id
		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
		WHERE s.name IN (%s)
		ORDER BY s.name, o.name, i.index_id, x.is_path, x.position, x.name`, quoteList(schemas)))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var key tableKey
		var name, text string
		var isPath, singleton bool
		var typeName sql.NullString
		var maxLength, precision, scale sql.NullInt64
		if err := rows.Scan(&key.Schema, &key.Table, &name, &isPath, &text, &typeName, &maxLength, &precision, &scale, &singleton); err != nil {
			return err
		}
		if typeName.Valid {
			sqlType, err := getColumnType(sql.NullString{}, typeName, sql.NullBool{}, sql.NullBool{}, precision, scale, maxLength)
			if err != nil {
				return err
			}
			text += sqlType
		}
		if singleton {
			text += " SINGLETON"
		}
		head := "WITH XMLNAMESPACES ("
		if isPath {
			head = "FOR ("
		}
		for _, index := range indexMap[key] {
			if index.Name != name {
				continue
			}
			if last := len(index.Clauses) - 1; last >= 0 && strings.HasPrefix(index.Clauses[last], head) {
				index.Clauses[last] = strings.TrimSuffix(index.Clauses[last], ")") + ", " + text + ")"
			} else {
				index.Clauses = append(index.Clauses, head+text+")")
			}
		}
	}
	return rows.Err()
}

// indexColumnName is how an index states the column col. The server indexes
// the hidden columns behind the pseudo-columns of a graph table: one behind
// $node_id and $edge_id, and two each behind $from_id and $to_id, the second
// of which has no name here.
func indexColumnName(since serverFeatures, col string) string {
	if !since.v2017 {
		return col + ".name"
	}
	return fmt.Sprintf(`CASE %[1]s.graph_type
			WHEN 1 THEN (SELECT CASE WHEN g.is_edge = 1 THEN N'$edge_id' ELSE N'$node_id' END FROM sys.tables g WHERE g.object_id = %[1]s.object_id)
			WHEN 3 THEN N'$from_id'
			WHEN 4 THEN NULL
			WHEN 6 THEN N'$to_id'
			WHEN 7 THEN NULL
			ELSE %[1]s.name END`, col)
}

// getEdgeConstraints reads the edge constraints as the ALTER TABLE that adds
// each, keyed by the object id of their edge table.
func getEdgeConstraints(txn *sql.Tx, since serverFeatures) (map[int][]string, error) {
	constraints := make(map[int][]string)
	if !since.v2019 {
		return constraints, nil
	}
	rows, err := txn.Query(`
		SELECT ec.parent_object_id, QUOTENAME(ec.name), ec.is_disabled, ec.is_not_trusted, ec.delete_referential_action_desc,
			STUFF((
				SELECT ', ' + QUOTENAME(OBJECT_SCHEMA_NAME(c.from_object_id)) + '.' + QUOTENAME(OBJECT_NAME(c.from_object_id))
					+ ' TO ' + QUOTENAME(OBJECT_SCHEMA_NAME(c.to_object_id)) + '.' + QUOTENAME(OBJECT_NAME(c.to_object_id))
				FROM sys.edge_constraint_clauses c
				WHERE c.object_id = ec.object_id
				ORDER BY c.clause_number
				FOR XML PATH(''), TYPE).value('.', 'nvarchar(max)'), 1, 2, '')
		FROM sys.edge_constraints ec
		ORDER BY ec.parent_object_id, ec.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tableID int
		var name, onDelete, connections string
		var disabled, notTrusted bool
		if err := rows.Scan(&tableID, &name, &disabled, &notTrusted, &onDelete, &connections); err != nil {
			return nil, err
		}
		alter := fmt.Sprintf("ADD CONSTRAINT %s CONNECTION (%s)", name, connections)
		if onDelete == "CASCADE" {
			alter += " ON DELETE CASCADE"
		}
		if disabled || notTrusted {
			alter = "WITH NOCHECK " + alter
		}
		constraints[tableID] = append(constraints[tableID], alter)
		if disabled {
			constraints[tableID] = append(constraints[tableID], "NOCHECK CONSTRAINT "+name)
		}
	}
	return constraints, rows.Err()
}

// sessionSettings returns the settings SET turns off before the CREATE of a
// module, which the server keeps with it.
func sessionSettings(ansiNulls, quotedIdentifier sql.NullBool) string {
	var settings []string
	if ansiNulls.Valid && !ansiNulls.Bool {
		settings = append(settings, "ANSI_NULLS OFF")
	}
	if quotedIdentifier.Valid && !quotedIdentifier.Bool {
		settings = append(settings, "QUOTED_IDENTIFIER OFF")
	}
	return strings.Join(settings, ", ")
}

// getSynonyms gets the synonyms of a database by schema, with the parts of
// the name each stands for.
func getSynonyms(txn *sql.Tx) (map[string][]*metadatapb.SynonymMetadata, error) {
	query := `
		SELECT
			SCHEMA_NAME(schema_id),
			name,
			PARSENAME(base_object_name, 4),
			PARSENAME(base_object_name, 3),
			PARSENAME(base_object_name, 2),
			PARSENAME(base_object_name, 1)
		FROM sys.synonyms
		ORDER BY SCHEMA_NAME(schema_id), name`
	rows, err := txn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()

	synonymMap := make(map[string][]*metadatapb.SynonymMetadata)
	for rows.Next() {
		var schemaName, name string
		var server, database, targetSchema, targetName sql.NullString
		if err := rows.Scan(&schemaName, &name, &server, &database, &targetSchema, &targetName); err != nil {
			return nil, err
		}
		synonymMap[schemaName] = append(synonymMap[schemaName], &metadatapb.SynonymMetadata{
			Name:           name,
			TargetServer:   server.String,
			TargetDatabase: database.String,
			TargetSchema:   targetSchema.String,
			TargetName:     targetName.String,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return synonymMap, nil
}

// getSchemas returns the user schemas and their MS_Description comments.
func getSchemas(txn *sql.Tx) ([]string, map[string]string, error) {
	query := `
		SELECT s.schema_name, CAST(ep.value AS NVARCHAR(MAX)) FROM INFORMATION_SCHEMA.SCHEMATA s
		LEFT JOIN sys.extended_properties ep ON ep.class = 3 AND ep.major_id = SCHEMA_ID(s.schema_name) AND ep.minor_id = 0 AND ep.name = 'MS_Description'
		WHERE s.schema_name NOT IN ('db_owner', 'db_accessadmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_ddladmin', 'db_denydatareader', 'db_denydatawriter', 'db_securityadmin', 'guest', 'INFORMATION_SCHEMA', 'sys');`
	rows, err := txn.Query(query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var result []string
	comments := make(map[string]string)
	for rows.Next() {
		var schemaName string
		var comment sql.NullString
		if err := rows.Scan(&schemaName, &comment); err != nil {
			return nil, nil, err
		}
		result = append(result, schemaName)
		if comment.Valid {
			comments[schemaName] = comment.String
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return result, comments, nil
}

// getTables gets all tables of a database.
func getTables(txn *sql.Tx, schemas []string, columnMap map[tableKey][]*metadatapb.ColumnMetadata, indexMap map[tableKey][]*metadatapb.IndexMetadata, checkMap map[tableKey][]*metadatapb.CheckConstraintMetadata, since serverFeatures) (map[string][]*metadatapb.TableMetadata, error) {
	fkMap, err := getForeignKeys(txn, schemas)
	if err != nil {
		return nil, fmt.Errorf("failed to get foreign keys: %w", err)
	}

	// Get table comments separately
	tableCommentsMap := make(map[tableKey]string)

	// First get object IDs with schema info
	objectSchemaMap := make(map[int]struct{ Schema, Table string })
	objectQuery := `
		SELECT o.object_id, s.name AS schema_name, o.name AS table_name
		FROM sys.all_objects o
		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
		WHERE o.type = 'U'`
	objectRows, err := txn.Query(objectQuery)
	if err == nil {
		defer objectRows.Close()
		for objectRows.Next() {
			var objectID int
			var schemaName, tableName string
			if err := objectRows.Scan(&objectID, &schemaName, &tableName); err != nil {
				continue
			}
			objectSchemaMap[objectID] = struct{ Schema, Table string }{schemaName, tableName}
		}
		if err := objectRows.Err(); err != nil {
			return nil, fmt.Errorf("failed to iterate object schema mapping: %w", err)
		}
	}

	// Then get extended properties
	commentsQuery := `
		SELECT major_id, value
		FROM sys.extended_properties
		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1`
	commentsRows, err := txn.Query(commentsQuery)
	if err == nil {
		defer commentsRows.Close()
		for commentsRows.Next() {
			var objectID int
			var comment string
			if err := commentsRows.Scan(&objectID, &comment); err != nil {
				continue
			}
			// Join in Go
			if obj, ok := objectSchemaMap[objectID]; ok {
				key := tableKey{Schema: obj.Schema, Table: obj.Table}
				tableCommentsMap[key] = comment
			}
		}
		if err := commentsRows.Err(); err != nil {
			// Log error but continue - comments are not critical
			return nil, fmt.Errorf("failed to fetch table comments: %w", err)
		}
	}

	// Get table row counts separately
	rowCountMap := make(map[int]int64)
	// Only a synced schema's user tables contribute a row count. Internal
	// tables such as the plan cache would make the answer depend on what the
	// server has executed.
	rowCountQuery := fmt.Sprintf(`
		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
		FROM sys.dm_db_partition_stats ps
		INNER JOIN sys.tables t ON t.object_id = ps.object_id
		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
		WHERE ps.index_id < 2 AND s.name IN (%s)
		GROUP BY ps.object_id`, quoteList(schemas))
	rowCountRows, err := txn.Query(rowCountQuery)
	if err == nil {
		defer rowCountRows.Close()
		for rowCountRows.Next() {
			var objectID int
			var rowCount int64
			if err := rowCountRows.Scan(&objectID, &rowCount); err != nil {
				continue
			}
			rowCountMap[objectID] = rowCount
		}
		if err := rowCountRows.Err(); err != nil {
			return nil, fmt.Errorf("failed to iterate row counts: %w", err)
		}
	}

	systemTime, err := getSystemTime(txn, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get system-time periods: %w", err)
	}

	edgeConstraints, err := getEdgeConstraints(txn, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get edge constraints: %w", err)
	}

	tableMap := make(map[string][]*metadatapb.TableMetadata)
	graph := "''"
	if since.v2017 {
		graph = "CASE WHEN t.is_node = 1 THEN 'AS NODE' WHEN t.is_edge = 1 THEN 'AS EDGE' ELSE '' END"
	}
	query := fmt.Sprintf(`
		SELECT
			t.object_id,
			SCHEMA_NAME(t.schema_id),
			t.name,
			t.lock_escalation_desc,
			%s
		FROM sys.tables t
		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC`, graph)
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		table := &metadatapb.TableMetadata{}
		var objectID int
		var schemaName, lockEscalation, graphClause string
		if err := rows.Scan(&objectID, &schemaName, &table.Name, &lockEscalation, &graphClause); err != nil {
			return nil, err
		}
		if graphClause != "" {
			table.Clauses = []string{graphClause}
		}
		if lockEscalation != "TABLE" {
			table.Alters = append(table.Alters, fmt.Sprintf("SET (LOCK_ESCALATION = %s)", lockEscalation))
		}
		table.Alters = append(table.Alters, edgeConstraints[objectID]...)
		// Join with row count in Go
		if rowCount, ok := rowCountMap[objectID]; ok {
			table.RowCount = rowCount
		}
		key := tableKey{Schema: schemaName, Table: table.Name}
		table.Columns = columnMap[key]
		table.Indexes = indexMap[key]
		table.ForeignKeys = fkMap[key]
		table.CheckConstraints = checkMap[key]
		table.SystemTime = systemTime[objectID]

		// Join with comments in Go
		if comment, ok := tableCommentsMap[key]; ok {
			table.Comment = comment
		}

		tableMap[schemaName] = append(tableMap[schemaName], table)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tableMap, nil
}

func getChecks(txn *sql.Tx, schemas []string) (map[tableKey][]*metadatapb.CheckConstraintMetadata, error) {
	checkMap := make(map[tableKey][]*metadatapb.CheckConstraintMetadata)

	// Get check constraint comments separately
	checkCommentsMap := make(map[int]string)
	commentsQuery := `
	SELECT 
		p.major_id AS object_id,
		CAST(p.[value] AS nvarchar(4000)) AS comment
	FROM sys.extended_properties p
	WHERE p.minor_id = 0 AND p.name = 'MS_Description'
		AND p.major_id IN (SELECT object_id FROM sys.check_constraints)`
	commentsRows, err := txn.Query(commentsQuery)
	if err == nil {
		defer commentsRows.Close()
		for commentsRows.Next() {
			var objectID int
			var comment sql.NullString
			if err := commentsRows.Scan(&objectID, &comment); err != nil {
				continue
			}
			if comment.Valid {
				checkCommentsMap[objectID] = comment.String
			}
		}
		if err := commentsRows.Err(); err != nil {
			// Log error but continue - comments are not critical
			return nil, fmt.Errorf("failed to fetch check constraint comments: %w", err)
		}
	}

	// Get object schema mapping first
	objectSchemaMap := make(map[int]struct{ Schema, Table string })
	objectQuery := fmt.Sprintf(`
	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
	FROM sys.objects o
	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
	WHERE s.name in (%s) AND o.type IN ('U', 'TT')
	`, quoteList(schemas))
	objectRows, err := txn.Query(objectQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", objectQuery, err)
	}
	defer objectRows.Close()
	for objectRows.Next() {
		var objectID int
		var schemaName, tableName string
		if err := objectRows.Scan(&objectID, &schemaName, &tableName); err != nil {
			continue
		}
		objectSchemaMap[objectID] = struct{ Schema, Table string }{schemaName, tableName}
	}
	if err := objectRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to fetch object schema mapping: %w", err)
	}

	dumpCheckConstraintSQL := `
	SELECT
		ch.parent_object_id,
		ch.name,
		ch.object_id,
		ch.definition,
		ch.is_disabled,
		ch.is_not_trusted,
		ch.is_not_for_replication
	FROM sys.check_constraints ch
	ORDER BY ch.parent_object_id, ch.name`

	rows, err := txn.Query(dumpCheckConstraintSQL)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", dumpCheckConstraintSQL, err)
	}
	defer rows.Close()
	for rows.Next() {
		var parentObjectID int
		var checkName, definition sql.NullString
		var objectID sql.NullInt32
		var state constraintState
		if err := rows.Scan(&parentObjectID, &checkName, &objectID, &definition, &state.disabled, &state.notTrusted, &state.notForReplication); err != nil {
			return nil, err
		}
		if !checkName.Valid || !definition.Valid {
			continue
		}
		// Join with schema mapping in Go
		obj, ok := objectSchemaMap[parentObjectID]
		if !ok {
			continue
		}
		key := tableKey{Schema: obj.Schema, Table: obj.Table}
		check := &metadatapb.CheckConstraintMetadata{
			Name:              checkName.String,
			Expression:        definition.String,
			NotEnforced:       state.disabled,
			NotValidated:      state.notValidated(),
			NotForReplication: state.notForReplication,
		}
		if objectID.Valid {
			check.Comment = checkCommentsMap[int(objectID.Int32)]
		}
		checkMap[key] = append(checkMap[key], check)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return checkMap, nil
}

// constraintState is how SQL Server holds a CHECK or FOREIGN KEY constraint.
type constraintState struct {
	disabled, notTrusted, notForReplication bool
}

// notValidated reports an enabled constraint the server does not trust for
// its own reason: a disabled or NOT FOR REPLICATION constraint is never
// trusted.
func (s constraintState) notValidated() bool {
	return s.notTrusted && !s.disabled && !s.notForReplication
}

func referentialAction(action int) string {
	switch action {
	case 0:
		return "NO ACTION"
	case 1:
		return "CASCADE"
	case 2:
		return "SET NULL"
	case 3:
		return "SET DEFAULT"
	default:
		return "NO ACTION"
	}
}

func getForeignKeys(txn *sql.Tx, schemas []string) (map[tableKey][]*metadatapb.ForeignKeyMetadata, error) {
	fkMap := make(map[tableKey]map[string]*metadatapb.ForeignKeyMetadata)

	// Get foreign key comments separately
	fkCommentsMap := make(map[int]string)
	commentsQuery := `
	SELECT 
		p.major_id AS object_id,
		CAST(p.[value] AS nvarchar(4000)) AS comment
	FROM sys.extended_properties p
	WHERE p.minor_id = 0 AND p.name = 'MS_Description'
		AND p.major_id IN (SELECT object_id FROM sys.foreign_keys)`
	commentsRows, err := txn.Query(commentsQuery)
	if err == nil {
		defer commentsRows.Close()
		for commentsRows.Next() {
			var objectID int
			var comment sql.NullString
			if err := commentsRows.Scan(&objectID, &comment); err != nil {
				continue
			}
			if comment.Valid {
				fkCommentsMap[objectID] = comment.String
			}
		}
		if err := commentsRows.Err(); err != nil {
			// Log error but continue - comments are not critical
			return nil, fmt.Errorf("failed to fetch foreign key comments: %w", err)
		}
	}

	dumpForeignKeySQL := fmt.Sprintf(`
	SELECT
		s.name AS schema_name,
		o.name AS table_name,
		fk.object_id,
		fk.name,
		OBJECT_SCHEMA_NAME(fk.referenced_object_id) AS referenced_schema,
		OBJECT_NAME(fk.referenced_object_id) AS referenced_table,
		fk.delete_referential_action,
		fk.update_referential_action,
		fk.is_disabled,
		fk.is_not_trusted,
		fk.is_not_for_replication,
		pc.name AS parent_column,
		rc.name AS referenced_column
	FROM sys.foreign_keys fk
	INNER JOIN sys.foreign_key_columns fkc ON fkc.constraint_object_id = fk.object_id
	INNER JOIN sys.objects o ON o.object_id = fk.parent_object_id
	INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
	INNER JOIN sys.all_columns pc ON pc.object_id = fkc.parent_object_id AND pc.column_id = fkc.parent_column_id
	INNER JOIN sys.all_columns rc ON rc.object_id = fkc.referenced_object_id AND rc.column_id = fkc.referenced_column_id
	WHERE s.name in (%s)
	ORDER BY s.name ASC, o.object_id ASC, fk.object_id ASC, fkc.constraint_column_id ASC
	`, quoteList(schemas))

	rows, err := txn.Query(dumpForeignKeySQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var schemaName, tableName, fkName, referencedSchemaName, referencedTableName, parentColumnName, referencedColumnName sql.NullString
		var objectID, onDelete, onUpdate sql.NullInt32
		var state constraintState
		if err := rows.Scan(&schemaName, &tableName, &objectID, &fkName, &referencedSchemaName, &referencedTableName, &onDelete, &onUpdate, &state.disabled, &state.notTrusted, &state.notForReplication, &parentColumnName, &referencedColumnName); err != nil {
			return nil, err
		}
		if !schemaName.Valid || !tableName.Valid || !fkName.Valid || !referencedSchemaName.Valid || !referencedTableName.Valid || !parentColumnName.Valid || !referencedColumnName.Valid {
			continue
		}
		outerKey := tableKey{Schema: schemaName.String, Table: tableName.String}
		if _, ok := fkMap[outerKey]; !ok {
			fkMap[outerKey] = make(map[string]*metadatapb.ForeignKeyMetadata)
		}

		if _, ok := fkMap[outerKey][fkName.String]; !ok {
			fk := &metadatapb.ForeignKeyMetadata{
				Name:              fkName.String,
				ReferencedSchema:  referencedSchemaName.String,
				ReferencedTable:   referencedTableName.String,
				NotEnforced:       state.disabled,
				NotValidated:      state.notValidated(),
				NotForReplication: state.notForReplication,
			}
			if objectID.Valid {
				fk.Comment = fkCommentsMap[int(objectID.Int32)]
			}

			if onDelete.Valid {
				fk.OnDelete = referentialAction(int(onDelete.Int32))
			}
			if onUpdate.Valid {
				fk.OnUpdate = referentialAction(int(onUpdate.Int32))
			}

			fkMap[outerKey][fkName.String] = fk
		}

		fkMap[outerKey][fkName.String].Columns = append(fkMap[outerKey][fkName.String].Columns, parentColumnName.String)
		fkMap[outerKey][fkName.String].ReferencedColumns = append(fkMap[outerKey][fkName.String].ReferencedColumns, referencedColumnName.String)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Aggregate the map to a slice.
	result := make(map[tableKey][]*metadatapb.ForeignKeyMetadata)
	for k, m := range fkMap {
		var foreignkeyNames []string
		for _, v := range m {
			foreignkeyNames = append(foreignkeyNames, v.Name)
		}
		slices.Sort(foreignkeyNames)
		for _, fkName := range foreignkeyNames {
			result[k] = append(result[k], m[fkName])
		}
	}

	return result, nil
}

func quote(s string) string {
	return fmt.Sprintf("N'%s'", strings.ReplaceAll(s, "'", "''"))
}

func quoteList(schemas []string) string {
	var quoted []string
	for _, schema := range schemas {
		quoted = append(quoted, quote(schema))
	}
	return strings.Join(quoted, ",")
}

// getTableColumns gets the columns of a table.
func getTableColumns(txn *sql.Tx, schemas []string, since serverFeatures) (map[tableKey][]*metadatapb.ColumnMetadata, error) {
	columnsMap := make(map[tableKey][]*metadatapb.ColumnMetadata)
	hiddenColumn, maskingFunction, maskedColumns := "CAST(0 AS bit)", "NULL", ""
	if since.v2016 {
		hiddenColumn, maskingFunction = "c.is_hidden", "mc.masking_function"
		maskedColumns = "LEFT JOIN sys.masked_columns mc ON mc.object_id = c.object_id AND mc.column_id = c.column_id AND mc.is_masked = 1"
	}

	// Get column comments separately
	columnCommentsMap := make(map[struct{ ObjectID, ColumnID int }]string)
	commentsQuery := `
	SELECT
		p.major_id AS object_id,
		p.minor_id AS column_id,
		CAST(p.[value] AS nvarchar(4000)) AS comment
	FROM sys.extended_properties p
	WHERE p.class = 1 AND p.name = 'MS_Description' AND p.minor_id > 0`
	commentsRows, err := txn.Query(commentsQuery)
	if err == nil {
		defer commentsRows.Close()
		for commentsRows.Next() {
			var objectID, columnID int
			var comment sql.NullString
			if err := commentsRows.Scan(&objectID, &columnID, &comment); err != nil {
				continue
			}
			if comment.Valid {
				columnCommentsMap[struct{ ObjectID, ColumnID int }{objectID, columnID}] = comment.String
			}
		}
		if err := commentsRows.Err(); err != nil {
			// Log error but continue - comments are not critical
			return nil, fmt.Errorf("failed to fetch column comments: %w", err)
		}
	}

	// Get default constraints separately
	defaultsMap := make(map[int]struct{ Definition, Name string })
	defaultsQuery := `
	SELECT 
		so.object_id,
		dc.definition,
		so.name AS default_name
	FROM sys.objects so
	INNER JOIN sys.default_constraints dc ON dc.object_id = so.object_id
	WHERE so.type = 'D'`
	defaultsRows, err := txn.Query(defaultsQuery)
	if err == nil {
		defer defaultsRows.Close()
		for defaultsRows.Next() {
			var objectID int
			var definition, name sql.NullString
			if err := defaultsRows.Scan(&objectID, &definition, &name); err != nil {
				continue
			}
			if definition.Valid && name.Valid {
				defaultsMap[objectID] = struct{ Definition, Name string }{definition.String, name.String}
			}
		}
		if err := defaultsRows.Err(); err != nil {
			// Log error but continue - defaults are not critical
			return nil, fmt.Errorf("failed to fetch default constraints: %w", err)
		}
	}

	getColumnSQL := fmt.Sprintf(`
	SELECT
		s.name AS schema_name,
		OBJECT_NAME(c.object_id) AS table_name,
		c.object_id,
		c.column_id,
		c.name AS column_name,
		CASE WHEN t.is_user_defined = 1 THEN QUOTENAME(SCHEMA_NAME(t.schema_id)) + '.' + QUOTENAME(t.name) ELSE t.name END AS type_name,
		c.is_computed,
		cc.definition,
		cc.is_persisted,
		c.max_length,
		c.precision AS precision,
		c.scale,
		c.collation_name,
		c.is_nullable,
		c.is_identity,
		c.default_object_id,
		id.seed_value AS seed_value,
		id.increment_value AS increment_value,
		c.is_sparse,
		c.is_rowguidcol,
		%s AS is_hidden,
		id.is_not_for_replication,
		c.is_column_set,
		%s AS masking_function
	FROM sys.columns c
		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
		LEFT JOIN sys.objects o ON o.object_id = c.object_id
		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
		%s
	WHERE s.name in (%s)
	ORDER BY s.name ASC, c.object_id ASC, c.column_id ASC
	`, hiddenColumn, maskingFunction, maskedColumns, quoteList(schemas))

	rows, err := txn.Query(getColumnSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Track position counter per table to compute ordinal positions
	// Since results are ordered by object_id and column_id, we can calculate sequential positions
	positionMap := make(map[tableKey]int32)

	for rows.Next() {
		var schemaName, tableName, columnName, typeName, definition, collationName, masking sql.NullString
		var isComputed, isPersisted, isNullable, isIdentity, isSparse, isRowguidcol, isHidden, notForReplication, isColumnSet sql.NullBool
		var objectID, columnID, defaultObjectID sql.NullInt32
		var maxLength, precision, scale, seedValue, incrementValue sql.NullInt64
		if err := rows.Scan(
			&schemaName,
			&tableName,
			&objectID,
			&columnID,
			&columnName,
			&typeName,
			&isComputed,
			&definition,
			&isPersisted,
			&maxLength,
			&precision,
			&scale,
			&collationName,
			&isNullable,
			&isIdentity,
			&defaultObjectID,
			&seedValue,
			&incrementValue,
			&isSparse,
			&isRowguidcol,
			&isHidden,
			&notForReplication,
			&isColumnSet,
			&masking,
		); err != nil {
			return nil, err
		}
		if !schemaName.Valid || !tableName.Valid || !columnName.Valid || !typeName.Valid {
			continue
		}
		column := &metadatapb.ColumnMetadata{
			Name: columnName.String,
		}

		// Calculate ordinal position (1-based sequential position per table)
		// Results are ordered by column_id, so we increment position for each column in the table
		key := tableKey{Schema: schemaName.String, Table: tableName.String}
		positionMap[key]++
		column.Position = positionMap[key]
		column.Type, err = getColumnType(definition, typeName, isComputed, isPersisted, precision, scale, maxLength)
		if err != nil {
			return nil, fmt.Errorf("failed to get column type: %v", err)
		}
		if isIdentity.Valid && isIdentity.Bool && seedValue.Valid && incrementValue.Valid {
			column.IsIdentity = true
			column.IdentitySeed = seedValue.Int64
			column.IdentityIncrement = incrementValue.Int64
			if notForReplication.Bool {
				column.Clauses = append(column.Clauses, "NOT FOR REPLICATION")
			}
		}
		if collationName.Valid {
			column.Collation = collationName.String
		}
		// Join with defaults in Go
		if defaultObjectID.Valid {
			if def, ok := defaultsMap[int(defaultObjectID.Int32)]; ok {
				column.Default = def.Definition
				column.DefaultConstraintName = def.Name
			}
		}
		column.Nullable = true
		if isNullable.Valid && !isNullable.Bool {
			column.Nullable = false
		}
		column.IsSparse = isSparse.Valid && isSparse.Bool
		column.IsRowguidcol = isRowguidcol.Valid && isRowguidcol.Bool
		column.IsInvisible = isHidden.Valid && isHidden.Bool
		if isColumnSet.Bool {
			column.Clauses = append(column.Clauses, "COLUMN_SET FOR ALL_SPARSE_COLUMNS")
		}
		if masking.Valid {
			// The server keeps the function as the string literal states it.
			column.Clauses = append(column.Clauses, "MASKED WITH (FUNCTION = '"+masking.String+"')")
		}
		// Join with comments in Go
		if objectID.Valid && columnID.Valid {
			if comment, ok := columnCommentsMap[struct{ ObjectID, ColumnID int }{int(objectID.Int32), int(columnID.Int32)}]; ok {
				column.Comment = comment
			}
		}
		columnsMap[key] = append(columnsMap[key], column)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return columnsMap, nil
}

func getColumnType(definition, typeName sql.NullString, isComputed, isPersisted sql.NullBool, precision, scale, maxLength sql.NullInt64) (string, error) {
	var buf strings.Builder
	if definition.Valid && isComputed.Valid && isComputed.Bool {
		if _, err := fmt.Fprintf(&buf, "AS %s", definition.String); err != nil {
			return "", err
		}
		if isPersisted.Valid && isPersisted.Bool {
			if _, err := fmt.Fprint(&buf, " PERSISTED"); err != nil {
				return "", err
			}
		}
		return buf.String(), nil
	}

	if !typeName.Valid {
		return "", errors.New("column type name is not valid")
	}

	if _, err := fmt.Fprintf(&buf, "%s", typeName.String); err != nil {
		return "", err
	}

	switch typeName.String {
	case "decimal", "numeric":
		if precision.Valid && scale.Valid {
			if _, err := fmt.Fprintf(&buf, "(%d, %d)", precision.Int64, scale.Int64); err != nil {
				return "", err
			}
		} else if precision.Valid {
			if _, err := fmt.Fprintf(&buf, "(%d)", precision.Int64); err != nil {
				return "", err
			}
		}
	case "float":
		if precision.Valid {
			if _, err := fmt.Fprintf(&buf, "(%d)", precision.Int64); err != nil {
				return "", err
			}
		}
	case "datetimeoffset", "datetime2", "time":
		if scale.Valid {
			if _, err := fmt.Fprintf(&buf, "(%d)", scale.Int64); err != nil {
				return "", err
			}
		}
	case "char", "nchar", "varchar", "nvarchar", "binary", "varbinary":
		if maxLength.Valid {
			if maxLength.Int64 == -1 {
				if _, err := fmt.Fprint(&buf, "(max)"); err != nil {
					return "", err
				}
			} else {
				// For Unicode types (nchar, nvarchar), SQL Server stores byte count in max_length
				// Each Unicode character takes 2 bytes, so we need to divide by 2
				length := maxLength.Int64
				if typeName.String == "nchar" || typeName.String == "nvarchar" {
					length /= 2
				}
				if _, err := fmt.Fprintf(&buf, "(%d)", length); err != nil {
					return "", err
				}
			}
		}
	default:
		// For other types, no additional formatting is needed
		// The type name has already been written to the buffer
	}
	return buf.String(), nil
}

func getIndexes(txn *sql.Tx, schemas []string, since serverFeatures) (map[tableKey][]*metadatapb.IndexMetadata, error) {
	// MSSQL doesn't support function-based indexes.
	indexMap := make(map[tableKey]map[string]*metadatapb.IndexMetadata)

	// Get index comments separately
	indexCommentsMap := make(map[struct{ ObjectID, IndexID int }]string)
	commentsQuery := `
	SELECT 
		ep.major_id AS object_id,
		ep.minor_id AS index_id,
		CAST(ep.value AS NVARCHAR(MAX)) AS comment
	FROM sys.extended_properties ep
	WHERE ep.class = 7 AND ep.name = 'MS_Description' AND ep.minor_id > 0`
	commentsRows, err := txn.Query(commentsQuery)
	if err == nil {
		defer commentsRows.Close()
		for commentsRows.Next() {
			var objectID, indexID int
			var comment sql.NullString
			if err := commentsRows.Scan(&objectID, &indexID, &comment); err != nil {
				continue
			}
			if comment.Valid {
				indexCommentsMap[struct{ ObjectID, IndexID int }{objectID, indexID}] = comment.String
			}
		}
		if err := commentsRows.Err(); err != nil {
			// Log error but continue - comments are not critical
			return nil, fmt.Errorf("failed to fetch index comments: %w", err)
		}
	}

	query := fmt.Sprintf(`
	SELECT
		s.name AS schema_name,
		o.name AS table_name,
		i.object_id,
		i.index_id,
		i.name,
		i.type_desc,
		i.is_unique,
		i.filter_definition,
		-- A secondary index on a selective one is for one of its paths.
		COALESCE(xi.secondary_type_desc, '(' + xp.name COLLATE DATABASE_DEFAULT + ')') AS secondary_type_desc,
		pi.name AS using_index_name,
		%s AS column_name,
		ic.key_ordinal,
		ic.is_included_column,
		ic.is_descending_key
	FROM sys.indexes i
	INNER JOIN sys.all_objects o ON o.object_id = i.object_id
	-- A table type's object is in sys and its type in a schema. Naming the schema
	-- with COALESCE over an outer join takes the server's optimizer from
	-- milliseconds to 20 seconds in a database of 300 schemas.
	INNER JOIN (
		SELECT object_id, schema_id FROM sys.all_objects WHERE type <> 'TT'
		UNION ALL
		SELECT type_table_object_id, schema_id FROM sys.table_types
	) os ON os.object_id = i.object_id
	INNER JOIN sys.schemas s ON s.schema_id = os.schema_id
	LEFT JOIN sys.xml_indexes xi ON xi.object_id = i.object_id AND xi.index_id = i.index_id
	LEFT JOIN sys.indexes pi ON pi.object_id = xi.object_id AND pi.index_id = xi.using_xml_index_id
	LEFT JOIN sys.selective_xml_index_paths xp ON xp.object_id = xi.object_id AND xp.index_id = xi.using_xml_index_id AND xp.path_id = xi.path_id
	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
		AND s.name in (%s) AND o.type IN ('U', 'S', 'V', 'TT')
	ORDER BY s.name, o.name, i.index_id, ic.key_ordinal, ic.index_column_id
	`, indexColumnName(since, "col"), quoteList(schemas))
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var schemaName, tableName, indexName, typeDesc, colName sql.NullString
		var objectID, indexID, keyOrdinal sql.NullInt32
		var isUnique, isIncluded, isDescending sql.NullBool
		var filterDefinition, secondaryTypeDesc, usingIndexName sql.NullString
		if err := rows.Scan(&schemaName, &tableName, &objectID, &indexID, &indexName, &typeDesc, &isUnique,
			&filterDefinition, &secondaryTypeDesc, &usingIndexName, &colName, &keyOrdinal, &isIncluded, &isDescending); err != nil {
			return nil, err
		}

		if !schemaName.Valid || !tableName.Valid || !indexName.Valid || !colName.Valid {
			continue
		}
		// CREATE TABLE AS NODE or AS EDGE makes this index itself.
		if strings.HasPrefix(indexName.String, "GRAPH_UNIQUE_INDEX_") && (colName.String == "$node_id" || colName.String == "$edge_id") {
			continue
		}

		key := tableKey{Schema: schemaName.String, Table: tableName.String}
		if _, ok := indexMap[key]; !ok {
			indexMap[key] = make(map[string]*metadatapb.IndexMetadata)
		}
		if _, ok := indexMap[key][indexName.String]; !ok {
			// This query excludes primary keys and unique constraints, which are
			// reported separately, so is_unique here means a CREATE UNIQUE INDEX.
			index := &metadatapb.IndexMetadata{
				Name:         indexName.String,
				Visible:      true,
				Unique:       isUnique.Valid && isUnique.Bool,
				Primary:      false,
				IsConstraint: false,
			}
			if typeDesc.Valid {
				index.Type = typeDesc.String
				if filterDefinition.Valid && strings.TrimSpace(filterDefinition.String) != "" &&
					typeDesc.String != "XML" && typeDesc.String != "SPATIAL" {
					index.Predicate = strings.TrimSpace(filterDefinition.String)
				}
				if typeDesc.String == "XML" && usingIndexName.Valid {
					index.Clauses = []string{catalog.XMLIndexClause(usingIndexName.String, secondaryTypeDesc.String)}
				}
				// If this is a spatial index, populate basic spatial config
				if typeDesc.String == "SPATIAL" {
					index.SpatialConfig = &metadatapb.SpatialIndexConfig{
						Method: "SPATIAL",
						Tessellation: &metadatapb.TessellationConfig{
							Scheme: "UNKNOWN", // Will be updated by getSpatialIndexes if available
						},
						Storage: &metadatapb.StorageConfig{},
						Dimensional: &metadatapb.DimensionalConfig{
							DataType:   "GEOMETRY", // Default, will be updated if available
							Dimensions: 2,
						},
					}
				}
			}
			// Join with comments in Go
			if objectID.Valid && indexID.Valid {
				if comment, ok := indexCommentsMap[struct{ ObjectID, IndexID int }{int(objectID.Int32), int(indexID.Int32)}]; ok {
					index.Comment = comment
				}
			}
			indexMap[key][indexName.String] = index
		}

		index := indexMap[key][indexName.String]
		// A columnstore or XML index reports every column at key_ordinal 0.
		// A partitioned rowstore index reports a partitioning column left out
		// of its key and INCLUDE list the same way, and that column belongs to
		// neither list.
		columnstoreOrXML := typeDesc.String == "CLUSTERED COLUMNSTORE" || typeDesc.String == "NONCLUSTERED COLUMNSTORE" || typeDesc.String == "XML"
		switch {
		case isIncluded.Valid && isIncluded.Bool && !columnstoreOrXML:
			index.StoringColumns = append(index.StoringColumns, colName.String)
			continue
		case keyOrdinal.Valid && keyOrdinal.Int32 > 0, columnstoreOrXML:
		default:
			continue
		}
		index.Expressions = append(index.Expressions, colName.String)
		index.Descending = append(index.Descending, isDescending.Valid && isDescending.Bool)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tableIndexes := make(map[tableKey][]*metadatapb.IndexMetadata)
	for k, m := range indexMap {
		for _, v := range m {
			tableIndexes[k] = append(tableIndexes[k], v)
		}
		slices.SortFunc(tableIndexes[k], func(a, b *metadatapb.IndexMetadata) int {
			if a.Name < b.Name {
				return -1
			}
			if a.Name > b.Name {
				return 1
			}
			return 0
		})
	}

	// Get spatial indexes separately
	// If sys.spatial_indexes doesn't exist (e.g., SQL Server Express), this will fail
	// In that case, we'll just use the spatial indexes found by the regular index query
	spatialIndexes, err := getSpatialIndexes(txn, schemas)
	if err != nil {
		// Ignore error - spatial indexes might have been found by regular index query
		spatialIndexes = make(map[tableKey][]*metadatapb.IndexMetadata)
	}

	// Merge spatial indexes with regular indexes
	// Need to replace spatial indexes found by regular query with properly configured ones
	// Merge spatial indexes with regular indexes
	for k, spatialIdxs := range spatialIndexes {
		// Process table spatial indexes
		if _, ok := tableIndexes[k]; !ok {
			tableIndexes[k] = make([]*metadatapb.IndexMetadata, 0)
		}

		// Remove any spatial indexes from regular indexes first
		var nonSpatialIndexes []*metadatapb.IndexMetadata
		for _, idx := range tableIndexes[k] {
			if idx.Type != "SPATIAL" {
				nonSpatialIndexes = append(nonSpatialIndexes, idx)
			}
		}

		// Replace with non-spatial indexes and add properly configured spatial indexes
		tableIndexes[k] = nonSpatialIndexes
		tableIndexes[k] = append(tableIndexes[k], spatialIdxs...)
	}

	return tableIndexes, nil
}

func getSpatialIndexes(txn *sql.Tx, schemas []string) (map[tableKey][]*metadatapb.IndexMetadata, error) {
	indexMap := make(map[tableKey]map[string]*metadatapb.IndexMetadata)

	// Get spatial index comments separately
	spatialCommentsMap := make(map[struct{ ObjectID, IndexID int }]string)
	commentsQuery := `
	SELECT 
		ep.major_id AS object_id,
		ep.minor_id AS index_id,
		CAST(ep.value AS NVARCHAR(MAX)) AS comment
	FROM sys.extended_properties ep
	WHERE ep.class = 7 AND ep.name = 'MS_Description' AND ep.minor_id > 0
		AND ep.major_id IN (SELECT object_id FROM sys.spatial_indexes)`
	commentsRows, err := txn.Query(commentsQuery)
	if err == nil {
		defer commentsRows.Close()
		for commentsRows.Next() {
			var objectID, indexID int
			var comment sql.NullString
			if err := commentsRows.Scan(&objectID, &indexID, &comment); err != nil {
				continue
			}
			if comment.Valid {
				spatialCommentsMap[struct{ ObjectID, IndexID int }{objectID, indexID}] = comment.String
			}
		}
		if err := commentsRows.Err(); err != nil {
			return nil, fmt.Errorf("failed to fetch spatial index comments: %w", err)
		}
	}

	// Get tessellation data separately
	tessellationMap := make(map[struct{ ObjectID, IndexID int }]struct {
		BoundingBox    [4]float64
		GridLevels     [4]string
		CellsPerObject int32
	})
	tessellationQuery := `
	SELECT
		object_id,
		index_id,
		COALESCE(bounding_box_xmin, 0),
		COALESCE(bounding_box_ymin, 0),
		COALESCE(bounding_box_xmax, 0),
		COALESCE(bounding_box_ymax, 0),
		COALESCE(level_1_grid_desc, ''),
		COALESCE(level_2_grid_desc, ''),
		COALESCE(level_3_grid_desc, ''),
		COALESCE(level_4_grid_desc, ''),
		COALESCE(cells_per_object, 0)
	FROM sys.spatial_index_tessellations`
	tessRows, err := txn.Query(tessellationQuery)
	if err == nil {
		defer tessRows.Close()
		for tessRows.Next() {
			var objectID, indexID int
			var xmin, ymin, xmax, ymax float64
			var level1, level2, level3, level4 string
			var cellsPerObject int32
			if err := tessRows.Scan(&objectID, &indexID, &xmin, &ymin, &xmax, &ymax,
				&level1, &level2, &level3, &level4, &cellsPerObject); err != nil {
				continue
			}
			key := struct{ ObjectID, IndexID int }{objectID, indexID}
			tessellationMap[key] = struct {
				BoundingBox    [4]float64
				GridLevels     [4]string
				CellsPerObject int32
			}{
				BoundingBox:    [4]float64{xmin, ymin, xmax, ymax},
				GridLevels:     [4]string{level1, level2, level3, level4},
				CellsPerObject: cellsPerObject,
			}
		}
		if err := tessRows.Err(); err != nil {
			return nil, fmt.Errorf("failed to iterate tessellation data: %w", err)
		}
	}

	// Main query for spatial indexes
	query := fmt.Sprintf(`
	SELECT
		s.name AS schema_name,
		o.name AS table_name,
		si.object_id,
		si.index_id,
		i.name AS index_name,
		ic.key_ordinal,
		col.name AS column_name,
		si.spatial_index_type,
		si.spatial_index_type_desc,
		si.tessellation_scheme,
		col.system_type_id,
		i.filter_definition,
		i.fill_factor,
		CASE WHEN i.is_padded = 1 THEN 1 ELSE 0 END AS is_padded,
		CASE WHEN i.allow_row_locks = 1 THEN 1 ELSE 0 END AS allow_row_locks,
		CASE WHEN i.allow_page_locks = 1 THEN 1 ELSE 0 END AS allow_page_locks
	FROM sys.spatial_indexes si
	INNER JOIN sys.indexes i ON si.object_id = i.object_id AND si.index_id = i.index_id
	INNER JOIN sys.objects o ON i.object_id = o.object_id
	INNER JOIN sys.schemas s ON o.schema_id = s.schema_id
	INNER JOIN sys.index_columns ic ON i.object_id = ic.object_id AND i.index_id = ic.index_id
	INNER JOIN sys.columns col ON ic.object_id = col.object_id AND ic.column_id = col.column_id
	WHERE s.name IN (%s) AND o.type IN ('U', 'S', 'V')
	ORDER BY s.name, o.name, i.name, ic.key_ordinal
	`, quoteList(schemas))

	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var schemaName, tableName, indexName, columnName sql.NullString
		var objectID, indexID, keyOrdinal sql.NullInt32
		var spatialIndexType sql.NullInt32
		var spatialIndexTypeDesc, tessellationScheme sql.NullString
		var systemTypeID sql.NullInt32
		var filterDefinition sql.NullString
		var fillFactor sql.NullInt32
		var isPadded, allowRowLocks, allowPageLocks sql.NullInt32

		if err := rows.Scan(&schemaName, &tableName, &objectID, &indexID, &indexName, &keyOrdinal, &columnName,
			&spatialIndexType, &spatialIndexTypeDesc, &tessellationScheme,
			&systemTypeID, &filterDefinition, &fillFactor, &isPadded,
			&allowRowLocks, &allowPageLocks); err != nil {
			return nil, err
		}

		if !schemaName.Valid || !tableName.Valid || !indexName.Valid || !columnName.Valid {
			continue
		}

		key := tableKey{Schema: schemaName.String, Table: tableName.String}
		if _, ok := indexMap[key]; !ok {
			indexMap[key] = make(map[string]*metadatapb.IndexMetadata)
		}

		if _, ok := indexMap[key][indexName.String]; !ok {
			// Create new spatial index metadata
			index := &metadatapb.IndexMetadata{
				Name:    indexName.String,
				Visible: true,
				Type:    "SPATIAL",
				Unique:  false,
				Primary: false,
				SpatialConfig: &metadatapb.SpatialIndexConfig{
					Method: "SPATIAL",
				},
			}

			// Join with comments in Go
			if objectID.Valid && indexID.Valid {
				if comment, ok := spatialCommentsMap[struct{ ObjectID, IndexID int }{int(objectID.Int32), int(indexID.Int32)}]; ok {
					index.Comment = comment
				}
			}

			// Determine data type from spatial_index_type_desc (more reliable)
			dataType := "GEOMETRY"
			if spatialIndexTypeDesc.Valid {
				dataType = spatialIndexTypeDesc.String
			} else if systemTypeID.Valid {
				// Fallback: system_type_id 240 = GEOMETRY, 241 = GEOGRAPHY
				if systemTypeID.Int32 == 241 {
					dataType = "GEOGRAPHY"
				}
			}

			// Configure tessellation with complete metadata
			index.SpatialConfig.Tessellation = &metadatapb.TessellationConfig{}

			if tessellationScheme.Valid {
				index.SpatialConfig.Tessellation.Scheme = tessellationScheme.String
			} else {
				// Fallback based on data type
				index.SpatialConfig.Tessellation.Scheme = fmt.Sprintf("%s_GRID", dataType)
			}

			// Join with tessellation data in Go
			if objectID.Valid && indexID.Valid {
				tessKey := struct{ ObjectID, IndexID int }{int(objectID.Int32), int(indexID.Int32)}
				if tessData, ok := tessellationMap[tessKey]; ok {
					// Add bounding box (for GEOMETRY indexes or when explicitly provided)
					if tessData.BoundingBox[0] != 0 || tessData.BoundingBox[1] != 0 ||
						tessData.BoundingBox[2] != 0 || tessData.BoundingBox[3] != 0 {
						index.SpatialConfig.Tessellation.BoundingBox = &metadatapb.BoundingBox{
							Xmin: tessData.BoundingBox[0],
							Ymin: tessData.BoundingBox[1],
							Xmax: tessData.BoundingBox[2],
							Ymax: tessData.BoundingBox[3],
						}
					}

					// Add grid levels with proper descriptions
					gridLevels := []*metadatapb.GridLevel{}
					for i, level := range tessData.GridLevels {
						if level != "" {
							gridLevels = append(gridLevels, &metadatapb.GridLevel{Level: int32(i + 1), Density: level})
						}
					}
					index.SpatialConfig.Tessellation.GridLevels = gridLevels

					// Add cells per object
					if tessData.CellsPerObject > 0 {
						index.SpatialConfig.Tessellation.CellsPerObject = tessData.CellsPerObject
					}
				}
			}

			// Configure storage options - always create storage config
			index.SpatialConfig.Storage = &metadatapb.StorageConfig{}

			if fillFactor.Valid && fillFactor.Int32 > 0 {
				index.SpatialConfig.Storage.Fillfactor = fillFactor.Int32
			}

			if isPadded.Valid && isPadded.Int32 == 1 {
				index.SpatialConfig.Storage.PadIndex = true
			}

			if allowRowLocks.Valid && allowRowLocks.Int32 == 1 {
				index.SpatialConfig.Storage.AllowRowLocks = true
			}

			if allowPageLocks.Valid && allowPageLocks.Int32 == 1 {
				index.SpatialConfig.Storage.AllowPageLocks = true
			}

			// Configure dimensional properties
			index.SpatialConfig.Dimensional = &metadatapb.DimensionalConfig{
				DataType:   dataType,
				Dimensions: 2, // SQL Server spatial indexes are always 2D
			}

			// Note: Filter definitions for spatial indexes are not currently supported in the proto
			// but we've retrieved the data in case it's needed in the future

			indexMap[key][indexName.String] = index
		}

		// Add column to expressions
		indexMap[key][indexName.String].Expressions = append(indexMap[key][indexName.String].Expressions, columnName.String)
		indexMap[key][indexName.String].Descending = append(indexMap[key][indexName.String].Descending, false) // Spatial indexes don't support descending
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Convert to slice format, by name as the other indexes are, since a
	// map's order differs on every run.
	tableIndexes := make(map[tableKey][]*metadatapb.IndexMetadata)
	for k, m := range indexMap {
		for _, v := range m {
			tableIndexes[k] = append(tableIndexes[k], v)
		}
		slices.SortFunc(tableIndexes[k], func(a, b *metadatapb.IndexMetadata) int {
			return strings.Compare(a.Name, b.Name)
		})
	}

	// Try to get additional spatial index parameters from XML showplan if available
	// This is a best-effort attempt to retrieve MAXDOP, SORT_IN_TEMPDB, and ONLINE options
	if len(tableIndexes) > 0 {
		// Try to enhance spatial indexes with additional properties
		if err := enhanceSpatialIndexesWithXMLPlan(txn, tableIndexes); err != nil {
			return nil, fmt.Errorf("failed to enhance spatial indexes: %w", err)
		}
	}

	return tableIndexes, nil
}

// enhanceSpatialIndexesWithXMLPlan attempts to extract additional spatial index options
// that are not available in system tables but might be visible in execution plans
func enhanceSpatialIndexesWithXMLPlan(txn *sql.Tx, spatialIndexes map[tableKey][]*metadatapb.IndexMetadata) error {
	// This is a best-effort function, so we ignore errors
	// Collect all spatial indexes that need enhancement
	type indexKey struct {
		schema string
		table  string
		index  string
	}
	indexMap := make(map[indexKey]*metadatapb.IndexMetadata)

	for tableKey, indexes := range spatialIndexes {
		for _, index := range indexes {
			if index.Type != "SPATIAL" || index.SpatialConfig == nil {
				continue
			}
			key := indexKey{
				schema: tableKey.Schema,
				table:  tableKey.Table,
				index:  index.Name,
			}
			indexMap[key] = index
		}
	}

	if len(indexMap) == 0 {
		return nil
	}

	// Batch query all spatial index properties in a single roundtrip
	query := `
	SELECT 
		s.name AS schema_name,
		o.name AS table_name,
		i.name AS index_name,
		OBJECTPROPERTY(i.object_id, 'ExecIsAnsiNullsOn') AS ansi_nulls,
		OBJECTPROPERTY(i.object_id, 'ExecIsQuotedIdentOn') AS quoted_ident
	FROM sys.indexes i
	INNER JOIN sys.objects o ON i.object_id = o.object_id
	INNER JOIN sys.schemas s ON o.schema_id = s.schema_id
	INNER JOIN sys.spatial_indexes si ON si.object_id = i.object_id AND si.index_id = i.index_id
	WHERE i.type = 4 -- SPATIAL index type
	`

	rows, err := txn.Query(query)
	if err != nil {
		return fmt.Errorf("failed to query spatial index properties: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var schemaName, tableName, indexName sql.NullString
		var ansiNulls, quotedIdent sql.NullInt32

		if err := rows.Scan(&schemaName, &tableName, &indexName, &ansiNulls, &quotedIdent); err != nil {
			continue
		}

		if !schemaName.Valid || !tableName.Valid || !indexName.Valid {
			continue
		}

		key := indexKey{
			schema: schemaName.String,
			table:  tableName.String,
			index:  indexName.String,
		}

		if index, ok := indexMap[key]; ok {
			// If we don't have storage config yet, create a basic one
			// These properties give us hints about the index creation context
			if (ansiNulls.Valid || quotedIdent.Valid) && index.SpatialConfig.Storage == nil {
				index.SpatialConfig.Storage = &metadatapb.StorageConfig{}
				// These are indirect indicators but better than nothing
				index.SpatialConfig.Storage.AllowRowLocks = true
				index.SpatialConfig.Storage.AllowPageLocks = true
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterating spatial index properties: %w", err)
	}
	return nil
}

func getKeys(txn *sql.Tx, schemas []string, since serverFeatures) (map[tableKey][]*metadatapb.IndexMetadata, error) {
	indexMap := make(map[tableKey]map[string]*metadatapb.IndexMetadata)
	dumpKeySQL := fmt.Sprintf(`
	SELECT
		s.name AS schema_name,
	    o.name AS table_name,
	    i.name,
	    %s AS column_name,
	    ic.is_descending_key,
	    i.is_primary_key,
	    i.is_unique_constraint,
	    i.type_desc,
	    CAST(p.[value] AS nvarchar(4000)) AS comment
	FROM
	    sys.indexes i
	        LEFT JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
	        LEFT JOIN sys.columns c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
	        LEFT JOIN sys.objects co ON co.parent_object_id = i.object_id AND co.name = i.name LEFT JOIN sys.objects o ON o.object_id = i.object_id
	        LEFT JOIN sys.table_types tt ON tt.type_table_object_id = i.object_id
	        LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
	        LEFT JOIN sys.extended_properties p ON p.major_id = co.object_id AND p.class = 1 AND p.name = 'MS_Description'
	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (%s)
	ORDER BY s.name ASC, o.name ASC, i.name ASC, ic.key_ordinal ASC
	`, indexColumnName(since, "c"), quoteList(schemas))

	rows, err := txn.Query(dumpKeySQL)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", dumpKeySQL, err)
	}
	defer rows.Close()

	for rows.Next() {
		var schemaName, tableName, indexName, colName, typeDesc, comment sql.NullString
		var isDescending, isPrimaryKey, isUniqueConstraint sql.NullBool
		if err := rows.Scan(&schemaName, &tableName, &indexName, &colName, &isDescending, &isPrimaryKey, &isUniqueConstraint, &typeDesc, &comment); err != nil {
			return nil, err
		}

		if !schemaName.Valid || !tableName.Valid || !indexName.Valid || !colName.Valid {
			continue
		}
		key := tableKey{Schema: schemaName.String, Table: tableName.String}
		if _, ok := indexMap[key]; !ok {
			indexMap[key] = make(map[string]*metadatapb.IndexMetadata)
		}
		if _, ok := indexMap[key][indexName.String]; !ok {
			index := &metadatapb.IndexMetadata{
				Name:         indexName.String,
				Visible:      true,
				Unique:       false,
				Primary:      false,
				IsConstraint: true,
			}
			if isPrimaryKey.Valid && isPrimaryKey.Bool {
				index.Primary = true
				index.Unique = true
			}
			if isUniqueConstraint.Valid && isUniqueConstraint.Bool {
				index.Unique = true
			}
			if typeDesc.Valid {
				index.Type = typeDesc.String
			}
			if comment.Valid {
				index.Comment = comment.String
			}
			indexMap[key][indexName.String] = index
		}

		indexMap[key][indexName.String].Expressions = append(indexMap[key][indexName.String].Expressions, colName.String)
		if isDescending.Valid && isDescending.Bool {
			indexMap[key][indexName.String].Descending = append(indexMap[key][indexName.String].Descending, true)
		} else {
			indexMap[key][indexName.String].Descending = append(indexMap[key][indexName.String].Descending, false)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tableIndexes := make(map[tableKey][]*metadatapb.IndexMetadata)
	for k, m := range indexMap {
		for _, v := range m {
			tableIndexes[k] = append(tableIndexes[k], v)
		}
		slices.SortFunc(tableIndexes[k], func(a, b *metadatapb.IndexMetadata) int {
			if a.Name < b.Name {
				return -1
			}
			if a.Name > b.Name {
				return 1
			}
			return 0
		})
	}
	return tableIndexes, nil
}

// getIndexes gets all indices of a database.
func getKeyAndIndexes(txn *sql.Tx, schemas []string, since serverFeatures) (map[tableKey][]*metadatapb.IndexMetadata, error) {
	keys, err := getKeys(txn, schemas, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get keys: %w", err)
	}
	indexes, err := getIndexes(txn, schemas, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get indexes: %w", err)
	}
	for k, v := range indexes {
		keys[k] = append(keys[k], v...)
	}
	return keys, nil
}

// encryptedDefinition is what a sync writes where the server withholds an
// encrypted module's body: a comment, so a dump that applies it creates
// nothing. mssql/catalog's hasRestorableDefinition recognizes exactly this
// text, which is why the module's comment is not attached to an object the
// dump never creates; TestDumpKeepsAnEncryptedModuleCommentOut holds the two
// ends together.
func encryptedDefinition(kind, qualifiedName string) string {
	return fmt.Sprintf("/* Definition of %s %s is encrypted. */", kind, qualifiedName)
}

// getViews gets all views of a database.
func getViews(txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata, indexMap map[tableKey][]*metadatapb.IndexMetadata) (map[string][]*metadatapb.ViewMetadata, error) {
	viewMap := make(map[string][]*metadatapb.ViewMetadata)

	// Get view comments separately
	viewCommentsMap := make(map[int]string)
	commentsQuery := `
	SELECT 
		ep.major_id AS object_id,
		CAST(ep.value AS NVARCHAR(MAX)) AS comment
	FROM sys.extended_properties ep
	WHERE ep.minor_id = 0 AND ep.class = 1 AND ep.name = 'MS_Description'
		AND ep.major_id IN (SELECT object_id FROM sys.views)`
	commentsRows, err := txn.Query(commentsQuery)
	if err == nil {
		defer commentsRows.Close()
		for commentsRows.Next() {
			var objectID int
			var comment sql.NullString
			if err := commentsRows.Scan(&objectID, &comment); err != nil {
				continue
			}
			if comment.Valid {
				viewCommentsMap[objectID] = comment.String
			}
		}
		if err := commentsRows.Err(); err != nil {
			// Log error but continue - comments are not critical
			return nil, fmt.Errorf("failed to fetch view comments: %w", err)
		}
	}

	query := `
		SELECT
			SCHEMA_NAME(v.schema_id) AS schema_name,
			v.name AS view_name,
			v.object_id,
			m.definition,
			m.is_schema_bound,
			v.has_opaque_metadata,
			v.with_check_option,
			m.uses_ansi_nulls,
			m.uses_quoted_identifier
		FROM sys.views v
		INNER JOIN sys.sql_modules m ON v.object_id = m.object_id
		ORDER BY schema_name, view_name;`
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		view := &metadatapb.ViewMetadata{}
		var schemaName string
		var objectID sql.NullInt32
		var definition sql.NullString
		var schemaBound, opaqueMetadata, withCheck, ansiNulls, quotedIdentifier sql.NullBool
		if err := rows.Scan(&schemaName, &view.Name, &objectID, &definition, &schemaBound, &opaqueMetadata, &withCheck, &ansiNulls, &quotedIdentifier); err != nil {
			return nil, err
		}
		view.SqlMode = sessionSettings(ansiNulls, quotedIdentifier)

		if parts, ok := analysis.ViewParts(definition.String); ok {
			view.Definition, view.ListsColumns, view.Clauses, view.CheckOption = parts.Definition, parts.ListsColumns, parts.Clauses, parts.CheckOption
		} else {
			// Definition is null if the view is encrypted.
			// https://learn.microsoft.com/en-us/sql/relational-databases/system-catalog-views/sys-all-sql-modules-transact-sql?view=sql-server-ver16
			// https://www.mssqltips.com/sqlservertip/7465/encrypt-stored-procedure-sql-server/
			// We will write a pseudo definition in pure comment.
			view.Definition = encryptedDefinition("view", schemaName+"."+view.Name)
			clause := "WITH ENCRYPTION"
			if schemaBound.Bool {
				clause += ", SCHEMABINDING"
			}
			if opaqueMetadata.Bool {
				clause += ", VIEW_METADATA"
			}
			view.Clauses = []string{clause}
			if withCheck.Bool {
				view.CheckOption = "CASCADED"
			}
		}

		// Join with comments in Go
		if objectID.Valid {
			if comment, ok := viewCommentsMap[int(objectID.Int32)]; ok {
				view.Comment = comment
			}
		}

		key := tableKey{Schema: schemaName, Table: view.Name}
		view.Columns = columnMap[key]
		view.Indexes = indexMap[key]

		viewMap[schemaName] = append(viewMap[schemaName], view)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return viewMap, nil
}

// encryptedViewReadsTimeout bounds addEncryptedViewReads. SQL Server asks the
// other server when it plans a view over one, and waits for a dead one.
const encryptedViewReadsTimeout = 30 * time.Second

// addEncryptedViewReads sets DependencyColumns of the views whose definition
// the server withholds. A view it cannot tell the reads of keeps none, whether
// the login lacks the SHOWPLAN permission, the view does not compile any more,
// or the time is up. It takes a connection of its own, since one that is cut
// off in the middle of a plan does not go on.
func addEncryptedViewReads(ctx context.Context, db *sql.DB, viewMap map[string][]*metadatapb.ViewMetadata) error {
	encrypted := map[string]*metadatapb.ViewMetadata{}
	for schemaName, views := range viewMap {
		for _, view := range views {
			if view.Definition == encryptedDefinition("view", schemaName+"."+view.Name) {
				encrypted[bracket(schemaName)+"."+bracket(view.Name)] = view
			}
		}
	}
	if len(encrypted) == 0 {
		return nil
	}
	planCtx, cancel := context.WithTimeout(ctx, encryptedViewReadsTimeout)
	defer cancel()
	conn, err := db.Conn(planCtx)
	if err != nil {
		return ctx.Err()
	}
	defer conn.Close()
	var database string
	if err := conn.QueryRowContext(planCtx, "SELECT DB_NAME()").Scan(&database); err != nil {
		return ctx.Err()
	}
	// Only this keeps the queries below from running.
	if _, err := conn.ExecContext(planCtx, "SET SHOWPLAN_XML ON"); err != nil {
		return ctx.Err()
	}
	defer func() {
		_, _ = conn.ExecContext(context.WithoutCancel(ctx), "SET SHOWPLAN_XML OFF")
	}()
	for _, name := range slices.Sorted(maps.Keys(encrypted)) {
		var plan string
		if err := conn.QueryRowContext(planCtx, "SELECT * FROM "+name).Scan(&plan); err != nil {
			continue
		}
		encrypted[name].DependencyColumns = planReads(plan, database)
	}
	return ctx.Err()
}

// planReads returns the tables a SHOWPLAN_XML plan reads, or nil when it reads
// anything but tables of database: another database or server, a file, the
// system's tables, or a function the server did not expand. The plan states
// what sys.sql_expression_dependencies leaves out: OPENQUERY, OPENROWSET, and
// the function a computed column calls.
func planReads(plan, database string) []*metadatapb.DependencyColumn {
	reads := map[tableKey]bool{}
	decoder := xml.NewDecoder(strings.NewReader(plan))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		attributes := map[string]string{}
		for _, attribute := range element.Attr {
			attributes[attribute.Name.Local] = attribute.Value
		}
		switch element.Name.Local {
		case "UserDefinedFunction":
			return nil
		case "RelOp":
			if strings.HasPrefix(attributes["PhysicalOp"], "Remote ") {
				return nil
			}
		case "Object":
			if attributes["Database"] != bracket(database) || attributes["Schema"] == "[sys]" {
				return nil
			}
			reads[tableKey{Schema: unbracket(attributes["Schema"]), Table: unbracket(attributes["Table"])}] = true
		}
	}
	var tables []*metadatapb.DependencyColumn
	for read := range reads {
		tables = append(tables, &metadatapb.DependencyColumn{Schema: read.Schema, Table: read.Table})
	}
	slices.SortFunc(tables, func(a, b *metadatapb.DependencyColumn) int {
		return cmp.Or(cmp.Compare(a.Schema, b.Schema), cmp.Compare(a.Table, b.Table))
	})
	return tables
}

// bracket quotes a name as a plan spells it.
func bracket(name string) string { return "[" + strings.ReplaceAll(name, "]", "]]") + "]" }

func unbracket(name string) string {
	return strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(name, "["), "]"), "]]", "]")
}

func getTriggers(txn *sql.Tx) (map[tableKey][]*metadatapb.TriggerMetadata, map[tableKey][]*metadatapb.TriggerMetadata, error) {
	// Get trigger comments separately
	triggerCommentsMap := make(map[int]string)
	commentsQuery := `
	SELECT 
		ep.major_id AS object_id,
		CAST(ep.value AS NVARCHAR(MAX)) AS comment
	FROM sys.extended_properties ep
	WHERE ep.minor_id = 0 AND ep.class = 1 AND ep.name = 'MS_Description'
		AND ep.major_id IN (SELECT object_id FROM sys.triggers WHERE is_ms_shipped = 0)`
	commentsRows, err := txn.Query(commentsQuery)
	if err == nil {
		defer commentsRows.Close()
		for commentsRows.Next() {
			var objectID int
			var comment sql.NullString
			if err := commentsRows.Scan(&objectID, &comment); err != nil {
				continue
			}
			if comment.Valid {
				triggerCommentsMap[objectID] = comment.String
			}
		}
		if err := commentsRows.Err(); err != nil {
			// Log error but continue - comments are not critical
			return nil, nil, fmt.Errorf("failed to fetch trigger comments: %w", err)
		}
	}

	query := `
SELECT
    st.object_id,
    st.name,
    STUFF((
        SELECT ',' + te.type_desc
        FROM sys.trigger_events AS te
        WHERE te.object_id = st.object_id
        FOR XML PATH('')
    ), 1, 1, '') AS events,
    CASE WHEN st.is_instead_of_trigger = 1 THEN 'INSTEAD OF' ELSE 'AFTER' END AS timing,
    ssm.definition AS body,
so.name AS parentName,
ss.name AS schemaName,
so.type AS objectType,
st.is_disabled,
ssm.uses_ansi_nulls,
ssm.uses_quoted_identifier,
STUFF((
    SELECT CASE WHEN te.is_first = 1 THEN ',FIRST ' + te.type_desc ELSE '' END + CASE WHEN te.is_last = 1 THEN ',LAST ' + te.type_desc ELSE '' END
    FROM sys.trigger_events AS te
    WHERE te.object_id = st.object_id
    ORDER BY te.type
    FOR XML PATH('')
), 1, 1, '') AS firing_order
FROM sys.triggers AS st
JOIN sys.sql_modules AS ssm ON st.object_id = ssm.object_id
JOIN sys.objects AS so ON st.parent_id = so.object_id
JOIN sys.schemas AS ss ON so.schema_id = ss.schema_id
WHERE st.is_ms_shipped = 0 AND st.parent_id <> 0 AND so.type IN ('U', 'V')
ORDER BY st.name;
`
	tableTriggers := make(map[tableKey][]*metadatapb.TriggerMetadata)
	viewTriggers := make(map[tableKey][]*metadatapb.TriggerMetadata)
	rows, err := txn.Query(query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var objectID sql.NullInt32
		var name, events, timing, parentName, schemaName, parentType string
		var body, firingOrder sql.NullString
		var disabled bool
		var ansiNulls, quotedIdentifier sql.NullBool
		if err := rows.Scan(&objectID, &name, &events, &timing, &body, &parentName, &schemaName, &parentType, &disabled, &ansiNulls, &quotedIdentifier, &firingOrder); err != nil {
			return nil, nil, err
		}
		// An encrypted trigger has no text to read its parts from.
		trigger := &metadatapb.TriggerMetadata{Event: strings.ReplaceAll(events, ",", " OR "), Timing: timing, Body: encryptedDefinition("trigger", schemaName+"."+parentName+"."+name)}
		if parts, ok := catalog.TriggerParts(body.String); ok {
			trigger = parts
		} else if body.Valid {
			trigger.Body = body.String
		}
		trigger.Name, trigger.Disabled = name, disabled
		trigger.SqlMode = sessionSettings(ansiNulls, quotedIdentifier)
		if firingOrder.String != "" {
			trigger.FiringOrder = strings.Split(firingOrder.String, ",")
		}
		m := tableTriggers
		// sys.objects.type is char(2), so a view's 'V' arrives padded.
		if strings.TrimSpace(parentType) == "V" {
			m = viewTriggers
		}
		// Join with comments in Go
		if objectID.Valid {
			if comment, ok := triggerCommentsMap[int(objectID.Int32)]; ok {
				trigger.Comment = comment
			}
		}
		key := tableKey{Schema: schemaName, Table: parentName}
		m[key] = append(m[key], trigger)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return tableTriggers, viewTriggers, nil
}

// getSequences gets all sequences of a database.
func getSequences(txn *sql.Tx) (map[string][]*metadatapb.SequenceMetadata, error) {
	query := `
	SELECT
		s.name,
		seq.name,
		CASE WHEN tp.is_user_defined = 1 THEN QUOTENAME(SCHEMA_NAME(tp.schema_id)) + '.' + QUOTENAME(tp.name) ELSE tp.name END,
		seq.precision,
		seq.scale,
		CAST(seq.start_value AS NVARCHAR(MAX)) AS start_value,
		CAST(seq.increment AS NVARCHAR(MAX)) AS increment,
		CAST(seq.minimum_value AS NVARCHAR(MAX)) AS minimum_value,
		CAST(seq.maximum_value AS NVARCHAR(MAX)) AS maximum_value,
		seq.is_cycling,
		CASE WHEN seq.is_cached = 0 THEN N'NO CACHE' ELSE CAST(seq.cache_size AS NVARCHAR(MAX)) END AS cache_size,
		CAST(ep.value AS NVARCHAR(MAX)) AS comment
	FROM
		sys.sequences seq
	INNER JOIN
		sys.schemas s ON s.schema_id = seq.schema_id
	INNER JOIN
		sys.types tp ON tp.user_type_id = seq.user_type_id
	LEFT JOIN sys.extended_properties ep ON ep.major_id = seq.object_id 
		AND ep.minor_id = 0 
		AND ep.class = 1 
		AND ep.name = 'MS_Description'
	ORDER BY s.name, seq.name;`
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sequenceMap := make(map[string][]*metadatapb.SequenceMetadata)
	for rows.Next() {
		sequence := &metadatapb.SequenceMetadata{}
		var schemaName string
		var precision, scale sql.NullInt32
		var start, increment, minValue, maxValue, cacheSize, comment sql.NullString
		var isCycling sql.NullBool
		if err := rows.Scan(&schemaName, &sequence.Name, &sequence.DataType, &precision, &scale,
			&start, &increment, &minValue, &maxValue, &isCycling, &cacheSize, &comment); err != nil {
			return nil, err
		}
		if (strings.EqualFold(sequence.DataType, "decimal") || strings.EqualFold(sequence.DataType, "numeric")) &&
			precision.Valid && scale.Valid {
			sequence.DataType = fmt.Sprintf("%s(%d,%d)", sequence.DataType, precision.Int32, scale.Int32)
		}
		sequence.Start = start.String
		sequence.Increment = increment.String
		sequence.MinValue = minValue.String
		sequence.MaxValue = maxValue.String
		sequence.Cycle = isCycling.Valid && isCycling.Bool
		sequence.CacheSize = cacheSize.String
		if comment.Valid {
			sequence.Comment = comment.String
		}
		sequenceMap[schemaName] = append(sequenceMap[schemaName], sequence)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sequenceMap, nil
}

func getProcedures(txn *sql.Tx) (map[string][]*metadatapb.ProcedureMetadata, error) {
	procedureMap := make(map[string][]*metadatapb.ProcedureMetadata)

	query := `
	SELECT
		SCHEMA_NAME(ao.schema_id) AS schema_name,
		ao.name AS procedure_name,
		asm.definition,
		CAST(ep.value AS NVARCHAR(MAX)) AS comment,
		asm.uses_ansi_nulls,
		asm.uses_quoted_identifier
	FROM sys.all_objects ao
        INNER JOIN sys.all_sql_modules asm ON asm.object_id = ao.object_id
		LEFT JOIN sys.extended_properties ep ON ep.major_id = ao.object_id
			AND ep.minor_id = 0
			AND ep.class = 1
			AND ep.name = 'MS_Description'
	WHERE ao.type IN ('P', 'RF')
		AND ao.is_ms_shipped = 0 AND
		(
			SELECT major_id
			FROM sys.extended_properties
			WHERE major_id = ao.object_id
				AND minor_id = 0
				AND class = 1
				AND name = 'microsoft_database_tools_support'
		) IS NULL
	ORDER BY schema_name, procedure_name;`
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		procedure := &metadatapb.ProcedureMetadata{}
		var schemaName string
		var definition, comment sql.NullString
		var ansiNulls, quotedIdentifier sql.NullBool
		if err := rows.Scan(&schemaName, &procedure.Name, &definition, &comment, &ansiNulls, &quotedIdentifier); err != nil {
			return nil, err
		}
		procedure.SqlMode = sessionSettings(ansiNulls, quotedIdentifier)
		var procedureDefinition string
		if !definition.Valid {
			// Definition is null if the procedure is encrypted.
			// https://learn.microsoft.com/en-us/sql/relational-databases/system-catalog-views/sys-all-sql-modules-transact-sql?view=sql-server-ver16
			// https://www.mssqltips.com/sqlservertip/7465/encrypt-stored-procedure-sql-server/
			// We will write a pseudo definition in pure comment.
			procedureDefinition = encryptedDefinition("procedure", schemaName+"."+procedure.Name)
		} else {
			procedureDefinition = catalog.RenamedModule(definition.String, schemaName, procedure.Name)
		}
		procedure.Definition = procedureDefinition
		if comment.Valid {
			procedure.Comment = comment.String
		}
		procedureMap[schemaName] = append(procedureMap[schemaName], procedure)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return procedureMap, nil
}

func getFunctions(txn *sql.Tx) (map[string][]*metadatapb.FunctionMetadata, error) {
	funcMap := make(map[string][]*metadatapb.FunctionMetadata)

	// The CAST(...) = 0 means the function is not a system function.
	query := `
	SELECT
		SCHEMA_NAME(ao.schema_id) AS schema_name,
		ao.name AS func_name,
		asm.definition,
		CAST(ep.value AS NVARCHAR(MAX)) AS comment,
		asm.uses_ansi_nulls,
		asm.uses_quoted_identifier
	FROM sys.all_objects ao
        INNER JOIN sys.all_sql_modules asm ON asm.object_id = ao.object_id
		LEFT JOIN sys.extended_properties ep ON ep.major_id = ao.object_id 
			AND ep.minor_id = 0 
			AND ep.class = 1 
			AND ep.name = 'MS_Description'
	WHERE ao.type IN ('FN', 'IF', 'TF')
		AND ao.is_ms_shipped = 0 AND
		(
			SELECT major_id
			FROM sys.extended_properties
			WHERE major_id = ao.object_id
				AND minor_id = 0
				AND class = 1
				AND name = 'microsoft_database_tools_support'
		) IS NULL
	ORDER BY schema_name, func_name;`
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		function := &metadatapb.FunctionMetadata{}
		var schemaName string
		var definition, comment sql.NullString
		var ansiNulls, quotedIdentifier sql.NullBool
		if err := rows.Scan(&schemaName, &function.Name, &definition, &comment, &ansiNulls, &quotedIdentifier); err != nil {
			return nil, err
		}
		function.SqlMode = sessionSettings(ansiNulls, quotedIdentifier)
		var functionDefinition string
		if !definition.Valid {
			// Definition is null if the function is encrypted.
			// https://learn.microsoft.com/en-us/sql/relational-databases/system-catalog-views/sys-all-sql-modules-transact-sql?view=sql-server-ver16
			// https://www.mssqltips.com/sqlservertip/7465/encrypt-stored-procedure-sql-server/
			// We will write a pseudo definition in pure comment.
			functionDefinition = encryptedDefinition("function", schemaName+"."+function.Name)
		} else {
			functionDefinition = catalog.RenamedModule(definition.String, schemaName, function.Name)
		}
		function.Definition = functionDefinition

		if comment.Valid {
			function.Comment = comment.String
		}

		funcMap[schemaName] = append(funcMap[schemaName], function)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return funcMap, nil
}

// getUserDefinedTypes reads the alias and table types of the schemas. A table
// type's columns, keys, indexes and checks are in the maps under the type's
// schema and the name of the table object behind the type.
func getUserDefinedTypes(txn *sql.Tx, schemas []string, columnMap map[tableKey][]*metadatapb.ColumnMetadata, indexMap map[tableKey][]*metadatapb.IndexMetadata, checkMap map[tableKey][]*metadatapb.CheckConstraintMetadata) (map[string][]*metadatapb.UserDefinedTypeMetadata, error) {
	query := fmt.Sprintf(`
	SELECT
		s.name,
		t.name,
		t.is_table_type,
		TYPE_NAME(t.system_type_id),
		t.max_length,
		t.precision,
		t.scale,
		t.is_nullable,
		OBJECT_NAME(tt.type_table_object_id)
	FROM sys.types t
	INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
	LEFT JOIN sys.table_types tt ON tt.user_type_id = t.user_type_id
	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (%s)
	ORDER BY s.name, t.name`, quoteList(schemas))
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	typeMap := make(map[string][]*metadatapb.UserDefinedTypeMetadata)
	for rows.Next() {
		var schemaName, typeName string
		var isTableType, isNullable bool
		var baseType, tableObject sql.NullString
		var maxLength, precision, scale sql.NullInt64
		if err := rows.Scan(&schemaName, &typeName, &isTableType, &baseType, &maxLength, &precision, &scale, &isNullable, &tableObject); err != nil {
			return nil, err
		}
		userType := &metadatapb.UserDefinedTypeMetadata{Name: typeName}
		if isTableType {
			key := tableKey{Schema: schemaName, Table: tableObject.String}
			setTableType(userType, columnMap[key], indexMap[key], checkMap[key])
		} else {
			userType.Nullable = isNullable
			if userType.BaseType, err = getColumnType(sql.NullString{}, baseType, sql.NullBool{}, sql.NullBool{}, precision, scale, maxLength); err != nil {
				return nil, fmt.Errorf("failed to get the base type of %s.%s: %w", schemaName, typeName, err)
			}
		}
		typeMap[schemaName] = append(typeMap[schemaName], userType)
	}
	return typeMap, rows.Err()
}

// setTableType drops the names SQL Server gave a table type's keys, checks
// and defaults, which CREATE TYPE cannot state, and orders keys and checks by
// what they hold rather than by those names.
func setTableType(userType *metadatapb.UserDefinedTypeMetadata, columns []*metadatapb.ColumnMetadata, indexes []*metadatapb.IndexMetadata, checks []*metadatapb.CheckConstraintMetadata) {
	for _, column := range columns {
		column.DefaultConstraintName = ""
	}
	var keys, others []*metadatapb.IndexMetadata
	for _, index := range indexes {
		if index.IsConstraint {
			index.Name = ""
			keys = append(keys, index)
		} else {
			others = append(others, index)
		}
	}
	slices.SortStableFunc(keys, func(a, b *metadatapb.IndexMetadata) int {
		if a.Primary != b.Primary {
			if a.Primary {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.Join(a.Expressions, "\x00"), strings.Join(b.Expressions, "\x00"))
	})
	for _, check := range checks {
		check.Name = ""
	}
	slices.SortStableFunc(checks, func(a, b *metadatapb.CheckConstraintMetadata) int {
		return strings.Compare(a.Expression, b.Expression)
	})
	userType.Columns, userType.Indexes, userType.CheckConstraints = columns, append(keys, others...), checks
}
