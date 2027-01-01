package driver

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	pganalysis "github.com/bytebase/omni/pg/analysis"
	"github.com/bytebase/omni/pg/catalog"
)

// SyncInstance reads the server version, its databases other than the
// system ones, and its roles other than PostgreSQL's own.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	version, err := d.getVersion(ctx)
	if err != nil {
		return nil, err
	}
	roles, err := d.getInstanceRoles(ctx)
	if err != nil {
		return nil, err
	}
	databases, err := d.getDatabases(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get databases: %w", err)
	}
	return &driver.Instance{
		Version:   version,
		Databases: userDatabases(databases, d.neon),
		Roles:     roles,
	}, nil
}

// userDatabases leaves out the system databases, and on Neon the postgres
// database, which other servers commonly hold application schemas in.
func userDatabases(databases []*metadatapb.DatabaseSchemaMetadata, neon bool) []*metadatapb.DatabaseSchemaMetadata {
	var user []*metadatapb.DatabaseSchemaMetadata
	for _, database := range databases {
		if pganalysis.IsSystemDatabase(database.Name) || (neon && database.Name == "postgres") {
			continue
		}
		user = append(user, database)
	}
	return user
}

// SyncDatabase reads the schema of the database the driver is connected to.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	databases, err := d.getDatabases(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get databases: %w", err)
	}

	var databaseMetadata *metadatapb.DatabaseSchemaMetadata
	for _, database := range databases {
		if database.Name == d.databaseName {
			databaseMetadata = database
			break
		}
	}
	if databaseMetadata == nil {
		return nil, fmt.Errorf("database %q: %w", d.databaseName, driver.ErrNotFound)
	}
	// The recorded version can be empty or stale, and the checks below take an
	// unreadable version to be new enough, which would break the sync on an old
	// server; the server's own answer comes first.
	engineVersion := d.engineVersion
	if version, err := d.getVersion(ctx); err == nil {
		engineVersion = version
	}
	isAtLeastPG10 := isAtLeastMajorVersion(engineVersion, 10)
	isAtLeastPG12 := isAtLeastMajorVersion(engineVersion, 12)
	isAtLeastPG13 := isAtLeastMajorVersion(engineVersion, 13)
	isAtLeastPG14 := isAtLeastMajorVersion(engineVersion, 14)
	isAtLeastPG15 := isAtLeastMajorVersion(engineVersion, 15)
	isAtLeastPG18 := isAtLeastMajorVersion(engineVersion, 18)
	searchPath, err := d.SearchPath(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get search path for database %q: %w", d.databaseName, err)
	}
	databaseMetadata.SearchPath = searchPath

	txn, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer txn.Rollback()

	// We set the search path to empty before the column sync.
	// The reason is that we can get the expression with default schema name.
	if err := setTxSearchPath(txn, ""); err != nil {
		return nil, fmt.Errorf("failed to set search path: %w", err)
	}

	extensionDepend, err := getExtensionDepend(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get extension dependencies from database %q: %w", d.databaseName, err)
	}
	schemas, schemaOwners, schemaComments, skipDumps, err := getSchemas(txn, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get schemas from database %q: %w", d.databaseName, err)
	}
	columnMap, err := getTableColumns(txn, isAtLeastPG12)
	if err != nil {
		return nil, fmt.Errorf("failed to get columns from database %q: %w", d.databaseName, err)
	}
	var partitionNotNulls map[tableKey][]*metadatapb.NotNullConstraintMetadata
	if isAtLeastPG18 {
		if partitionNotNulls, err = setNotNullConstraints(txn, columnMap); err != nil {
			return nil, fmt.Errorf("failed to get not-null constraints from database %q: %w", d.databaseName, err)
		}
	}
	var indexInheritanceMap map[indexKey]*indexKey
	if isAtLeastPG10 {
		indexInheritanceMap, err = getIndexInheritance(txn)
		if err != nil {
			return nil, fmt.Errorf("failed to get index inheritance from database %q: %w", d.databaseName, err)
		}
	}
	indexMap, err := getIndexes(txn, indexInheritanceMap, isAtLeastPG18)
	if err != nil {
		return nil, fmt.Errorf("failed to get indexes from database %q: %w", d.databaseName, err)
	}
	triggerMap, err := getTriggers(txn, isAtLeastPG13, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get triggers from database %q: %w", d.databaseName, err)
	}
	checksMap, err := getChecks(txn, isAtLeastPG18)
	if err != nil {
		return nil, fmt.Errorf("failed to get checks from database %q: %w", d.databaseName, err)
	}
	excludesMap, err := getExcludeConstraints(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get exclude constraints from database %q: %w", d.databaseName, err)
	}
	tableMap, externalTableMap, tableOidMap, err := getTables(txn, isAtLeastPG10, isAtLeastPG15, isAtLeastPG18, columnMap, indexMap, triggerMap, checksMap, excludesMap, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get tables from database %q: %w", d.databaseName, err)
	}
	var tablePartitionMap map[tableKey][]*metadatapb.TablePartitionMetadata
	if isAtLeastPG10 {
		tablePartitionMap, err = getTablePartitions(txn, indexMap, checksMap, excludesMap, partitionNotNulls)
		if err != nil {
			return nil, fmt.Errorf("failed to get table partitions from database %q: %w", d.databaseName, err)
		}
	}
	alters, err := getTableAlters(txn, isAtLeastPG12, isAtLeastPG13, isAtLeastPG14)
	if err != nil {
		return nil, fmt.Errorf("failed to get table attributes from database %q: %w", d.databaseName, err)
	}
	for _, partitions := range tablePartitionMap {
		for _, partition := range partitions {
			partition.Alters = alters[tableKey{Schema: partition.Schema, Table: partition.Name}]
		}
	}
	viewMap, viewOidMap, err := getViews(txn, columnMap, triggerMap, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get views from database %q: %w", d.databaseName, err)
	}
	ruleMap, err := getRules(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get rules from database %q: %w", d.databaseName, err)
	}
	materializedViewMap, materializedViewOidMap, err := getMaterializedViews(txn, columnMap, indexMap, triggerMap, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get materialized views from database %q: %w", d.databaseName, err)
	}
	// A database with no view sends no query.
	var viewDependencies map[tableKey][]*metadatapb.DependencyColumn
	if len(viewMap) > 0 || len(materializedViewMap) > 0 {
		viewDependencies, err = getAllViewDependencies(txn)
		if err != nil {
			return nil, fmt.Errorf("failed to get view dependencies from database %q: %w", d.databaseName, err)
		}
	}
	functionDependencyTables, err := getFunctionDependencyTables(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get function dependency tables from database %q: %w", d.databaseName, err)
	}
	functionMap, err := getFunctions(txn, isAtLeastPG14, functionDependencyTables, tableOidMap, viewOidMap, materializedViewOidMap, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get functions from database %q: %w", d.databaseName, err)
	}
	sequenceMap, err := getSequences(txn, tableOidMap, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get sequences from database %q: %w", d.databaseName, err)
	}

	extensions, err := getExtensions(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get extensions from database %q: %w", d.databaseName, err)
	}

	enumTypes, err := getEnumTypes(txn, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get enum types from database %q: %w", d.databaseName, err)
	}

	compositeTypes, err := getCompositeTypes(txn, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get composite types from database %q: %w", d.databaseName, err)
	}

	collations, err := getCollations(txn, engineVersion, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get collations from database %q: %w", d.databaseName, err)
	}

	rangeTypes, err := getRangeTypes(txn, isAtLeastPG14, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get range types from database %q: %w", d.databaseName, err)
	}

	domains, err := getDomains(txn, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get domains from database %q: %w", d.databaseName, err)
	}

	eventTriggers, err := getEventTriggers(txn, extensionDepend)
	if err != nil {
		return nil, fmt.Errorf("failed to get event triggers from database %q: %w", d.databaseName, err)
	}

	foreignDataWrappers, err := getForeignDataWrappers(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get foreign data wrappers from database %q: %w", d.databaseName, err)
	}

	foreignServers, err := getForeignServers(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get foreign servers from database %q: %w", d.databaseName, err)
	}

	if err := txn.Commit(); err != nil {
		return nil, err
	}

	for i, schemaName := range schemas {
		tables := tableMap[schemaName]
		for _, table := range tables {
			if isAtLeastPG10 {
				table.Partitions = warpTablePartitions(tablePartitionMap, schemaName, table.Name)
			}
			// Add rules to table
			key := tableKey{Schema: schemaName, Table: table.Name}
			table.Rules = ruleMap[key]
			table.Alters = alters[key]
		}
		// Add rules and dependencies to views
		views := viewMap[schemaName]
		for _, view := range views {
			key := tableKey{Schema: schemaName, Table: view.Name}
			view.Rules = ruleMap[key]
			view.DependencyColumns = viewDependencies[key]
		}
		for _, matview := range materializedViewMap[schemaName] {
			matview.DependencyColumns = viewDependencies[tableKey{Schema: schemaName, Table: matview.Name}]
		}
		databaseMetadata.Schemas = append(databaseMetadata.Schemas, &metadatapb.SchemaMetadata{
			Name:              schemaName,
			Tables:            tables,
			ExternalTables:    externalTableMap[schemaName],
			Views:             views,
			Functions:         functionMap[schemaName],
			Sequences:         sequenceMap[schemaName],
			MaterializedViews: materializedViewMap[schemaName],
			Owner:             schemaOwners[i],
			Comment:           schemaComments[i],
			EnumTypes:         enumTypes[schemaName],
			CompositeTypes:    compositeTypes[schemaName],
			Collations:        collations[schemaName],
			RangeTypes:        rangeTypes[schemaName],
			Domains:           domains[schemaName],
			SkipDump:          skipDumps[i],
		})
	}
	databaseMetadata.Extensions = extensions
	databaseMetadata.EventTriggers = eventTriggers
	databaseMetadata.ForeignDataWrappers = foreignDataWrappers
	databaseMetadata.ForeignServers = foreignServers

	return databaseMetadata, err
}

func warpTablePartitions(m map[tableKey][]*metadatapb.TablePartitionMetadata, schemaName, tableName string) []*metadatapb.TablePartitionMetadata {
	key := tableKey{Schema: schemaName, Table: tableName}
	if partitions, exists := m[key]; exists {
		defer delete(m, key)
		for _, partition := range partitions {
			partition.Subpartitions = warpTablePartitions(m, partition.Schema, partition.Name)
		}
		return partitions
	}
	return []*metadatapb.TablePartitionMetadata{}
}

// listExtensionDependQuery is ordered because its OIDs are numbered in the
// order the rows arrive (testcontainer.OpenRoleNumberingOIDs): the same data
// read in another order records different stand-ins, and every OID the sync
// reads after it with them.
var listExtensionDependQuery = `
SELECT
	objid
FROM
	pg_depend
WHERE
	deptype = 'e'
ORDER BY objid
`

func getExtensionDepend(txn *sql.Tx) (map[int]bool, error) {
	extensionDepend := make(map[int]bool)
	rows, err := txn.Query(listExtensionDependQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var objid int
		if err := rows.Scan(&objid); err != nil {
			return nil, err
		}
		extensionDepend[objid] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return extensionDepend, nil
}

// listCheckQuery reads every table's CHECK constraints. On PostgreSQL 18
// and later it also reads conenforced, which no earlier release has.
func listCheckQuery(isAtLeastPG18 bool) string {
	notEnforced := ""
	if isAtLeastPG18 {
		notEnforced = ", NOT con.conenforced"
	}
	return `
SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
    pg_catalog.obj_description(con.oid, 'pg_constraint'),
    NOT con.conislocal AND rel.relkind = 'r' AND NOT rel.relispartition` + notEnforced + `
    FROM pg_catalog.pg_constraint con
        INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
        INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
        WHERE contype = 'c' and ` + fmt.Sprintf(`nsp.nspname NOT IN (%s)
        AND nsp.nspname NOT LIKE 'pg_temp%%'
        AND nsp.nspname NOT LIKE 'pg_toast%%'
        ORDER BY nsp.nspname, rel.relname, con.conname`, pganalysis.SystemSchemaWhereClause)
}

// setCheck sets what pg_get_constraintdef states of a CHECK constraint. The
// expression ends in NO INHERIT where the constraint has it.
func setCheck(check *metadatapb.CheckConstraintMetadata, definition string) {
	check.Expression = strings.TrimPrefix(definition, "CHECK ")
	check.Expression, check.NotEnforced = strings.CutSuffix(check.Expression, " NOT ENFORCED")
	check.Expression, check.NotValidated = strings.CutSuffix(check.Expression, " NOT VALID")
}

// getChecks reads every table's CHECK constraints.
func getChecks(txn *sql.Tx, isAtLeastPG18 bool) (map[tableKey][]*metadatapb.CheckConstraintMetadata, error) {
	checksMap := make(map[tableKey][]*metadatapb.CheckConstraintMetadata)
	rows, err := txn.Query(listCheckQuery(isAtLeastPG18))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var checkMetadata metadatapb.CheckConstraintMetadata
		var schemaName, tableName, checkDefinition string
		var comment sql.NullString
		dest := []any{&schemaName, &tableName, &checkMetadata.Name, &checkDefinition, &comment, &checkMetadata.Inherited}
		if isAtLeastPG18 {
			dest = append(dest, &checkMetadata.NotEnforced)
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		setCheck(&checkMetadata, checkDefinition)
		// COMMENT ON CONSTRAINT's text lives in pg_description, beside the
		// constraint rather than in it.
		if comment.Valid {
			checkMetadata.Comment = comment.String
		}

		key := tableKey{Schema: schemaName, Table: tableName}
		checksMap[key] = append(checksMap[key], &checkMetadata)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return checksMap, nil
}

var listExcludeConstraintsQuery = `
SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid, true),
	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
    FROM pg_catalog.pg_constraint con
        INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
        INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
        WHERE contype = 'x' and ` + fmt.Sprintf(`nsp.nspname NOT IN (%s)
        AND nsp.nspname NOT LIKE 'pg_temp%%'
        AND nsp.nspname NOT LIKE 'pg_toast%%'
        ORDER BY nsp.nspname, rel.relname, con.conname`, pganalysis.SystemSchemaWhereClause)

func getExcludeConstraints(txn *sql.Tx) (map[tableKey][]*metadatapb.ExcludeConstraintMetadata, error) {
	excludesMap := make(map[tableKey][]*metadatapb.ExcludeConstraintMetadata)
	rows, err := txn.Query(listExcludeConstraintsQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var excludeMetadata metadatapb.ExcludeConstraintMetadata
		var schemaName, tableName string
		if err := rows.Scan(&schemaName, &tableName, &excludeMetadata.Name, &excludeMetadata.Expression, &excludeMetadata.Comment); err != nil {
			return nil, err
		}
		// Expression keeps full definition including "EXCLUDE" keyword

		key := tableKey{Schema: schemaName, Table: tableName}
		excludesMap[key] = append(excludesMap[key], &excludeMetadata)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return excludesMap, nil
}

// listForeignKeyQuery reads every table's foreign keys. On PostgreSQL 18
// and later it also reads conenforced and conperiod, which no earlier release
// has.
func listForeignKeyQuery(isAtLeastPG15, isAtLeastPG18 bool) string {
	deleteColumns := "''"
	if isAtLeastPG15 {
		deleteColumns = `(SELECT ' (' || pg_catalog.string_agg(pg_catalog.quote_ident(a.attname), ', ' ORDER BY k.ord) || ')'
		FROM pg_catalog.unnest(c.confdelsetcols) WITH ORDINALITY AS k(attnum, ord)
		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum)`
	}
	notEnforced := ""
	if isAtLeastPG18 {
		notEnforced = ",\n\tNOT c.conenforced,\n\tc.conperiod"
	}
	return `
SELECT
	n.nspname AS fk_schema,
	fk_cls.relname AS fk_table,
	conname AS fk_name,
	ref_nsp.nspname AS fk_ref_schema,
	ref_cls.relname AS fk_ref_table,
	confdeltype AS delete_option,
	confupdtype AS update_option,
	confmatchtype AS match_option,
	pg_catalog.array_to_json(ARRAY(
		SELECT a.attname FROM pg_catalog.unnest(c.conkey) WITH ORDINALITY AS k(attnum, ord)
		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_columns,
	pg_catalog.array_to_json(ARRAY(
		SELECT a.attname FROM pg_catalog.unnest(c.confkey) WITH ORDINALITY AS k(attnum, ord)
		JOIN pg_catalog.pg_attribute a ON a.attrelid = c.confrelid AND a.attnum = k.attnum ORDER BY k.ord))::text AS fk_ref_columns,
	pg_catalog.obj_description(c.oid, 'pg_constraint') AS fk_comment,
	c.condeferrable,
	c.condeferred,
	NOT c.convalidated,
	COALESCE(` + deleteColumns + `, '') AS delete_columns` + notEnforced + `
FROM
	pg_constraint c
	JOIN pg_namespace n ON n.oid = c.connamespace
	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace` + fmt.Sprintf(`
WHERE
	n.nspname NOT IN(%s)
	AND n.nspname NOT LIKE 'pg_temp%%'
	AND n.nspname NOT LIKE 'pg_toast%%'
	AND c.contype = 'f'
	AND c.conparentid = 0
ORDER BY fk_schema, fk_table, fk_name;`, pganalysis.SystemSchemaWhereClause)
}

// getForeignKeys reads every table's foreign keys, NOT ENFORCED and PERIOD
// (PostgreSQL 18) among their attributes.
func getForeignKeys(txn *sql.Tx, isAtLeastPG15, isAtLeastPG18 bool) (map[tableKey][]*metadatapb.ForeignKeyMetadata, error) {
	foreignKeysMap := make(map[tableKey][]*metadatapb.ForeignKeyMetadata)
	rows, err := txn.Query(listForeignKeyQuery(isAtLeastPG15, isAtLeastPG18))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var fkMetadata metadatapb.ForeignKeyMetadata
		var fkSchema, fkTable, columns, referencedColumns, deleteColumns string
		var fkRefSchema, fkComment sql.NullString
		dest := []any{
			&fkSchema,
			&fkTable,
			&fkMetadata.Name,
			&fkRefSchema,
			&fkMetadata.ReferencedTable,
			&fkMetadata.OnDelete,
			&fkMetadata.OnUpdate,
			&fkMetadata.MatchType,
			&columns,
			&referencedColumns,
			&fkComment,
			&fkMetadata.Deferrable,
			&fkMetadata.InitiallyDeferred,
			&fkMetadata.NotValidated,
			&deleteColumns,
		}
		if isAtLeastPG18 {
			dest = append(dest, &fkMetadata.NotEnforced, &fkMetadata.Period)
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}

		if !fkRefSchema.Valid {
			continue
		}
		fkMetadata.ReferencedSchema = fkRefSchema.String
		// COMMENT ON CONSTRAINT's text lives in pg_description, beside the
		// constraint rather than in it.
		if fkComment.Valid {
			fkMetadata.Comment = fkComment.String
		}

		// NOT ENFORCED, whose key is never validated, says it already.
		fkMetadata.NotValidated = fkMetadata.NotValidated && !fkMetadata.NotEnforced
		fkMetadata.OnDelete = convertForeignKeyActionCode(fkMetadata.OnDelete) + deleteColumns
		fkMetadata.OnUpdate = convertForeignKeyActionCode(fkMetadata.OnUpdate)
		fkMetadata.MatchType = convertForeignKeyMatchType(fkMetadata.MatchType)
		if err := json.Unmarshal([]byte(columns), &fkMetadata.Columns); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(referencedColumns), &fkMetadata.ReferencedColumns); err != nil {
			return nil, err
		}
		key := tableKey{Schema: fkSchema, Table: fkTable}
		foreignKeysMap[key] = append(foreignKeysMap[key], &fkMetadata)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return foreignKeysMap, nil
}

func convertForeignKeyMatchType(in string) string {
	switch in {
	case "f":
		return "FULL"
	case "p":
		return "PARTIAL"
	case "s":
		return "SIMPLE"
	default:
		return in
	}
}

func convertForeignKeyActionCode(in string) string {
	switch in {
	case "a":
		return "NO ACTION"
	case "r":
		return "RESTRICT"
	case "c":
		return "CASCADE"
	case "n":
		return "SET NULL"
	case "d":
		return "SET DEFAULT"
	default:
		return in
	}
}

var listSchemaQuery = fmt.Sprintf(`
SELECT oid, nspname, pg_catalog.pg_get_userbyid(nspowner) as schema_owner,
       obj_description(oid, 'pg_namespace') as schema_comment
FROM pg_catalog.pg_namespace
WHERE nspname NOT IN (%s)
  AND nspname NOT LIKE 'pg_temp%%'
  AND nspname NOT LIKE 'pg_toast%%'
ORDER BY nspname;
`, pganalysis.SystemSchemaWhereClause)

func getSchemas(txn *sql.Tx, extensionDepend map[int]bool) ([]string, []string, []string, []bool, error) {
	rows, err := txn.Query(listSchemaQuery)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer rows.Close()

	var schemaNames, schemaOwners, schemaComments []string
	var skipDump []bool
	for rows.Next() {
		var oid int
		var schemaName, schemaOwner string
		var comment sql.NullString
		if err := rows.Scan(&oid, &schemaName, &schemaOwner, &comment); err != nil {
			return nil, nil, nil, nil, err
		}
		if pganalysis.IsSystemSchema(schemaName) {
			continue
		}
		skipDump = append(skipDump, extensionDepend[oid])
		schemaNames = append(schemaNames, schemaName)
		schemaOwners = append(schemaOwners, schemaOwner)
		if comment.Valid {
			schemaComments = append(schemaComments, comment.String)
		} else {
			schemaComments = append(schemaComments, "")
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, nil, err
	}
	return schemaNames, schemaOwners, schemaComments, skipDump, nil
}

// getListForeignTableQuery returns the foreign table query against pg_catalog directly.
// information_schema.foreign_tables hides foreign tables the current user has no privilege
// on (pg_has_role(c.relowner, 'USAGE') OR has_table_privilege(...) OR
// has_any_column_privilege(...)), silently omitting them from the synced metadata. The
// expressions are copied from the information_schema._pg_foreign_tables view definition
// minus the privilege predicate (and minus its pg_authid join, which only feeds a column
// we do not output and is not readable by non-superusers anyway).
func getListForeignTableQuery() string {
	return `SELECT
		n.nspname AS foreign_table_schema,
		c.relname AS foreign_table_name,
		current_database() AS foreign_server_catalog,
		s.srvname AS foreign_server_name
	FROM pg_catalog.pg_foreign_table t
		JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_catalog.pg_foreign_server s ON s.oid = t.ftserver
	WHERE c.relkind = 'f'
	ORDER BY n.nspname, c.relname;`
}

// listForeignDataWrapperQuery reads the wrappers the database declares itself,
// leaving out the ones an extension provides; the extension creates those.
var listForeignDataWrapperQuery = `
SELECT w.fdwname,
	COALESCE(CASE WHEN w.fdwhandler = 0 THEN '' ELSE w.fdwhandler::regproc::text END, ''),
	COALESCE(CASE WHEN w.fdwvalidator = 0 THEN '' ELSE w.fdwvalidator::regproc::text END, ''),
	COALESCE(array_to_json(w.fdwoptions)::text, '[]')
FROM pg_catalog.pg_foreign_data_wrapper w
WHERE NOT EXISTS (
	SELECT 1 FROM pg_catalog.pg_depend d
	WHERE d.classid = 'pg_catalog.pg_foreign_data_wrapper'::regclass
		AND d.objid = w.oid AND d.deptype = 'e'
)
ORDER BY w.fdwname;`

func getForeignDataWrappers(txn *sql.Tx) ([]*metadatapb.ForeignDataWrapperMetadata, error) {
	rows, err := txn.Query(listForeignDataWrapperQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wrappers []*metadatapb.ForeignDataWrapperMetadata
	for rows.Next() {
		var name, handler, validator, optionsJSON string
		if err := rows.Scan(&name, &handler, &validator, &optionsJSON); err != nil {
			return nil, err
		}
		options, err := decodeOptionList(optionsJSON)
		if err != nil {
			return nil, fmt.Errorf("foreign data wrapper %q options: %w", name, err)
		}
		wrappers = append(wrappers, &metadatapb.ForeignDataWrapperMetadata{
			Name:      name,
			Handler:   handler,
			Validator: validator,
			Options:   options,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return wrappers, nil
}

// listForeignServerQuery reads a server's name, the wrapper it uses and its
// options. array_to_json keeps an option's quotes and commas intact, so a
// value that holds either still arrives as one entry; pg_foreign_server.srvoptions
// is already ordered as the server writes it.
var listForeignServerQuery = `
SELECT s.srvname, w.fdwname, COALESCE(array_to_json(s.srvoptions)::text, '[]'), s.srvtype, s.srvversion
FROM pg_catalog.pg_foreign_server s
	JOIN pg_catalog.pg_foreign_data_wrapper w ON w.oid = s.srvfdw
WHERE NOT EXISTS (
	SELECT 1 FROM pg_catalog.pg_depend d
	WHERE d.classid = 'pg_catalog.pg_foreign_server'::regclass
		AND d.objid = s.oid AND d.deptype = 'e'
)
ORDER BY s.srvname;`

// listForeignTableOptionsQuery reads the options a foreign table states itself,
// apart from the server's, and its comment; array_to_json has the same reason
// as above.
var listForeignTableOptionsQuery = `
SELECT n.nspname, c.relname, COALESCE(array_to_json(t.ftoptions)::text, '[]'), c.oid,
	COALESCE(pg_catalog.obj_description(c.oid, 'pg_class'), '')
FROM pg_catalog.pg_foreign_table t
	JOIN pg_catalog.pg_class c ON c.oid = t.ftrelid
	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE c.relkind = 'f'
ORDER BY n.nspname, c.relname;`

func getForeignServers(txn *sql.Tx) ([]*metadatapb.ForeignServerMetadata, error) {
	rows, err := txn.Query(listForeignServerQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var servers []*metadatapb.ForeignServerMetadata
	for rows.Next() {
		var name, fdw, optionsJSON string
		var serverType, serverVersion sql.NullString
		if err := rows.Scan(&name, &fdw, &optionsJSON, &serverType, &serverVersion); err != nil {
			return nil, err
		}
		options, err := decodeOptionList(optionsJSON)
		if err != nil {
			return nil, fmt.Errorf("server %q options: %w", name, err)
		}
		server := &metadatapb.ForeignServerMetadata{
			Name:    name,
			Fdw:     fdw,
			Options: options,
		}
		if serverType.Valid {
			server.Type = &serverType.String
		}
		if serverVersion.Valid {
			server.Version = &serverVersion.String
		}
		servers = append(servers, server)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return servers, nil
}

type foreignTableOptions struct {
	options []string
	oid     int
	comment string
}

func getForeignTableOptions(txn *sql.Tx) (map[tableKey]foreignTableOptions, error) {
	rows, err := txn.Query(listForeignTableOptionsQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	optionsMap := make(map[tableKey]foreignTableOptions)
	for rows.Next() {
		var schemaName, tableName, optionsJSON, comment string
		var oid int
		if err := rows.Scan(&schemaName, &tableName, &optionsJSON, &oid, &comment); err != nil {
			return nil, err
		}
		options, err := decodeOptionList(optionsJSON)
		if err != nil {
			return nil, fmt.Errorf("foreign table %q.%q options: %w", schemaName, tableName, err)
		}
		optionsMap[tableKey{Schema: schemaName, Table: tableName}] = foreignTableOptions{options: options, oid: oid, comment: comment}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return optionsMap, nil
}

// decodeOptionList reads one text[] of "key=value" entries, as array_to_json
// writes it.
func decodeOptionList(encoded string) ([]string, error) {
	if encoded == "" {
		return nil, nil
	}
	var options []string
	if err := json.Unmarshal([]byte(encoded), &options); err != nil {
		return nil, err
	}
	return options, nil
}

func getListTableQuery(isAtLeastPG10 bool) string {
	relisPartition := ""
	if isAtLeastPG10 {
		relisPartition = " AND pc.relispartition IS FALSE"
	}
	return `
	SELECT pc.oid, tbl.schemaname, tbl.tablename,
		pg_table_size(pc.oid),
		pg_indexes_size(pc.oid),
		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
		obj_description(pc.oid) AS comment,
		tbl.tableowner,
		pc.relpersistence = 'u',
		pc.relrowsecurity,
		pc.relforcerowsecurity,
		` + storageParametersColumn("pc") + `
	FROM pg_catalog.pg_tables tbl
	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')` + fmt.Sprintf(`
	WHERE tbl.schemaname NOT IN (%s)
	  AND tbl.schemaname NOT LIKE 'pg_temp%%'
	  AND tbl.schemaname NOT LIKE 'pg_toast%%'%s
	ORDER BY tbl.schemaname, tbl.tablename;`, pganalysis.SystemSchemaWhereClause, relisPartition)
}

// getTables gets all tables of a database.
func getTables(
	txn *sql.Tx,
	isAtLeastPG10 bool,
	isAtLeastPG15 bool,
	isAtLeastPG18 bool,
	columnMap map[tableKey][]*metadatapb.ColumnMetadata,
	indexMap map[tableKey][]*metadatapb.IndexMetadata,
	triggerMap map[tableKey][]*metadatapb.TriggerMetadata,
	checksMap map[tableKey][]*metadatapb.CheckConstraintMetadata,
	excludesMap map[tableKey][]*metadatapb.ExcludeConstraintMetadata,
	extensionDepend map[int]bool,
) (map[string][]*metadatapb.TableMetadata, map[string][]*metadatapb.ExternalTableMetadata, map[int]*tableKeyWithColumns, error) {
	foreignKeysMap, err := getForeignKeys(txn, isAtLeastPG15, isAtLeastPG18)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get foreign keys: %w", err)
	}
	foreignTablesMap, foreignTableOidMap, err := getForeignTables(txn, columnMap, checksMap, triggerMap, extensionDepend)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get foreign tables: %w", err)
	}
	policiesMap, err := getPolicies(txn)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get policies: %w", err)
	}
	inheritsMap, err := getTableInherits(txn)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get table inheritance: %w", err)
	}

	tableMap := make(map[string][]*metadatapb.TableMetadata)
	tableOidMap := make(map[int]*tableKeyWithColumns)
	for oid, table := range foreignTableOidMap {
		tableOidMap[oid] = table
	}
	query := getListTableQuery(isAtLeastPG10)
	rows, err := txn.Query(query)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rows.Close()

	for rows.Next() {
		table := &metadatapb.TableMetadata{}
		var oid int
		var schemaName string
		var dataSize, indexSize sql.NullInt64
		var comment sql.NullString
		var storageParameters string
		if err := rows.Scan(&oid, &schemaName, &table.Name, &dataSize, &indexSize, &table.RowCount, &comment, &table.Owner, &table.Unlogged, &table.RowLevelSecurity, &table.ForceRowLevelSecurity, &storageParameters); err != nil {
			return nil, nil, nil, err
		}
		if err := json.Unmarshal([]byte(storageParameters), &table.StorageParameters); err != nil {
			return nil, nil, nil, fmt.Errorf("table %q.%q storage parameters: %w", schemaName, table.Name, err)
		}
		if !dataSize.Valid || !indexSize.Valid {
			return nil, nil, nil, fmt.Errorf("pg_table_size or pg_indexes_size returned NULL for table %q.%q — this typically means the database user lacks permission; grant the pg_read_all_stats role to fix this", schemaName, table.Name)
		}
		table.DataSize = dataSize.Int64
		table.IndexSize = indexSize.Int64
		if pganalysis.IsSystemTable(table.Name) {
			continue
		}
		if extensionDepend[oid] {
			table.SkipDump = true
		}
		if comment.Valid {
			table.Comment = comment.String
		}
		key := tableKey{Schema: schemaName, Table: table.Name}
		table.Columns = columnMap[key]
		table.Indexes = indexMap[key]
		table.ForeignKeys = foreignKeysMap[key]
		table.Triggers = triggerMap[key]
		table.CheckConstraints = checksMap[key]
		table.ExcludeConstraints = excludesMap[key]
		table.Policies = policiesMap[key]
		table.Inherits = inheritsMap[key]

		tableMap[schemaName] = append(tableMap[schemaName], table)
		tableOidMap[oid] = &tableKeyWithColumns{Schema: schemaName, Table: table.Name, Columns: table.Columns}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, err
	}

	return tableMap, foreignTablesMap, tableOidMap, nil
}

// listTableInheritsQuery reads each table's INHERITS parents in the order the
// table names them. A partition's parent is read with the partitions.
var listTableInheritsQuery = `
SELECT cn.nspname, c.relname, pn.nspname, p.relname
FROM pg_catalog.pg_inherits i
	JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid
	JOIN pg_catalog.pg_namespace cn ON cn.oid = c.relnamespace
	JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
	JOIN pg_catalog.pg_namespace pn ON pn.oid = p.relnamespace` + fmt.Sprintf(`
WHERE c.relkind = 'r' AND NOT c.relispartition
	AND cn.nspname NOT IN (%s)
	AND cn.nspname NOT LIKE 'pg_temp%%'
	AND cn.nspname NOT LIKE 'pg_toast%%'
ORDER BY cn.nspname, c.relname, i.inhseqno;`, pganalysis.SystemSchemaWhereClause)

func getTableInherits(txn *sql.Tx) (map[tableKey][]*metadatapb.DependencyTable, error) {
	rows, err := txn.Query(listTableInheritsQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	inherits := make(map[tableKey][]*metadatapb.DependencyTable)
	for rows.Next() {
		var schemaName, tableName string
		parent := &metadatapb.DependencyTable{}
		if err := rows.Scan(&schemaName, &tableName, &parent.Schema, &parent.Table); err != nil {
			return nil, err
		}
		key := tableKey{Schema: schemaName, Table: tableName}
		inherits[key] = append(inherits[key], parent)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return inherits, nil
}

var listPolicyQuery = `
SELECT n.nspname, c.relname, pol.polname, NOT pol.polpermissive,
	CASE pol.polcmd WHEN 'r' THEN 'SELECT' WHEN 'a' THEN 'INSERT' WHEN 'w' THEN 'UPDATE' WHEN 'd' THEN 'DELETE' ELSE 'ALL' END,
	pg_catalog.array_to_json(ARRAY(
		SELECT CASE WHEN r.oid = 0 THEN 'public' ELSE pg_catalog.pg_get_userbyid(r.oid)::text END
		FROM pg_catalog.unnest(pol.polroles) WITH ORDINALITY AS r(oid, ord) ORDER BY r.ord))::text,
	COALESCE(pg_catalog.pg_get_expr(pol.polqual, pol.polrelid), ''),
	COALESCE(pg_catalog.pg_get_expr(pol.polwithcheck, pol.polrelid), ''),
	COALESCE(pg_catalog.obj_description(pol.oid, 'pg_policy'), '')
FROM pg_catalog.pg_policy pol
	JOIN pg_catalog.pg_class c ON c.oid = pol.polrelid
	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace` + fmt.Sprintf(`
WHERE n.nspname NOT IN (%s)
	AND n.nspname NOT LIKE 'pg_temp%%'
	AND n.nspname NOT LIKE 'pg_toast%%'
ORDER BY n.nspname, c.relname, pol.polname;`, pganalysis.SystemSchemaWhereClause)

// getPolicies reads the row-level security policies of every table.
// storageParametersColumn reads, as a JSON array, the storage parameters of
// the relation alias names and then its TOAST table's, named "toast.name".
func storageParametersColumn(alias string) string {
	return fmt.Sprintf(`pg_catalog.array_to_json(pg_catalog.array_cat(COALESCE(%[1]s.reloptions, '{}'),
		ARRAY(SELECT 'toast.' || u.o FROM pg_catalog.pg_class toast, pg_catalog.unnest(toast.reloptions) WITH ORDINALITY AS u(o, n)
			WHERE toast.oid = %[1]s.reltoastrelid ORDER BY u.n)))::text`, alias)
}

func getPolicies(txn *sql.Tx) (map[tableKey][]*metadatapb.PolicyMetadata, error) {
	rows, err := txn.Query(listPolicyQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	policies := make(map[tableKey][]*metadatapb.PolicyMetadata)
	for rows.Next() {
		var schemaName, tableName, rolesJSON string
		policy := &metadatapb.PolicyMetadata{}
		if err := rows.Scan(&schemaName, &tableName, &policy.Name, &policy.Restrictive, &policy.Command, &rolesJSON, &policy.UsingExpression, &policy.CheckExpression, &policy.Comment); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(rolesJSON), &policy.Roles); err != nil {
			return nil, fmt.Errorf("policy %q on %q.%q roles: %w", policy.Name, schemaName, tableName, err)
		}
		key := tableKey{Schema: schemaName, Table: tableName}
		policies[key] = append(policies[key], policy)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return policies, nil
}

func getForeignTables(txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata, checksMap map[tableKey][]*metadatapb.CheckConstraintMetadata, triggerMap map[tableKey][]*metadatapb.TriggerMetadata, extensionDepend map[int]bool) (map[string][]*metadatapb.ExternalTableMetadata, map[int]*tableKeyWithColumns, error) {
	query := getListForeignTableQuery()
	rows, err := txn.Query(query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	type foreignTable struct {
		schema, table, server string
	}
	var foreignTables []foreignTable
	for rows.Next() {
		var schemaName, tableName, foreignServerCatalog, foreignServerName string
		if err := rows.Scan(&schemaName, &tableName, &foreignServerCatalog, &foreignServerName); err != nil {
			return nil, nil, err
		}
		foreignTables = append(foreignTables, foreignTable{schema: schemaName, table: tableName, server: foreignServerName})
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, nil, err
	}

	// Read the options after closing the table rows: a transaction runs one
	// statement at a time.
	optionsMap, err := getForeignTableOptions(txn)
	if err != nil {
		return nil, nil, err
	}

	foreignTablesMap := make(map[string][]*metadatapb.ExternalTableMetadata)
	tableOidMap := make(map[int]*tableKeyWithColumns)
	for _, table := range foreignTables {
		key := tableKey{Schema: table.schema, Table: table.table}
		facts := optionsMap[key]
		foreignTablesMap[table.schema] = append(foreignTablesMap[table.schema], &metadatapb.ExternalTableMetadata{
			Name:               table.table,
			ExternalServerName: table.server,
			Columns:            columnMap[key],
			Options:            facts.options,
			SkipDump:           extensionDepend[facts.oid],
			CheckConstraints:   checksMap[key],
			Triggers:           triggerMap[key],
			Comment:            facts.comment,
		})
		tableOidMap[facts.oid] = &tableKeyWithColumns{Schema: table.schema, Table: table.table, Columns: columnMap[key]}
	}

	return foreignTablesMap, tableOidMap, nil
}

// getTableAlters reads what only ALTER TABLE sets on a table or partition, each
// as it writes it after the name, and how a partition's defaults and triggers
// differ from its table's.
func getTableAlters(txn *sql.Tx, isAtLeastPG12, isAtLeastPG13, isAtLeastPG14 bool) (map[tableKey][]string, error) {
	alters := []string{
		`SELECT c.oid, 0, 0, 'OF ' || c.reloftype::pg_catalog.regtype::text FROM pg_catalog.pg_class c WHERE c.reloftype <> 0`,
		`SELECT a.attrelid, 2, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STORAGE '
			|| CASE a.attstorage WHEN 'p' THEN 'PLAIN' WHEN 'e' THEN 'EXTERNAL' WHEN 'm' THEN 'MAIN' ELSE 'EXTENDED' END
		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid = a.atttypid
		WHERE a.attnum > 0 AND a.attstorage <> t.typstorage`,
		`SELECT a.attrelid, 3, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET STATISTICS ' || a.attstattarget
		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attstattarget >= 0`,
		// n_distinct and n_distinct_inherited are the options a user sets; the
		// server keeps its own beside them.
		`SELECT a.attrelid, 4, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET (' || o || ')'
		FROM pg_catalog.pg_attribute a, pg_catalog.unnest(a.attoptions) o WHERE a.attnum > 0 AND NOT a.attisdropped AND o LIKE 'n_distinct%'`,
		`SELECT i.indrelid, 6, 0, 'CLUSTER ON ' || pg_catalog.quote_ident(ic.relname)
		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisclustered`,
		`SELECT c.oid, 7, 0, 'REPLICA IDENTITY ' || CASE c.relreplident WHEN 'f' THEN 'FULL' ELSE 'NOTHING' END
		FROM pg_catalog.pg_class c WHERE c.relreplident IN ('f', 'n')`,
		`SELECT i.indrelid, 7, 0, 'REPLICA IDENTITY USING INDEX ' || pg_catalog.quote_ident(ic.relname)
		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ic ON ic.oid = i.indexrelid WHERE i.indisreplident`,
	}
	// A partition is created with the defaults and triggers of the outermost
	// table, so it is that table's it is compared with.
	if isAtLeastPG12 {
		alters = append(alters, `SELECT a.attrelid, 1, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname)
			|| COALESCE(' SET DEFAULT ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), ' DROP DEFAULT')
		FROM pg_catalog.pg_class c
			JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped AND a.attidentity = '' AND a.attgenerated = ''
			JOIN pg_catalog.pg_attribute ra ON ra.attrelid = pg_catalog.pg_partition_root(c.oid) AND ra.attname = a.attname AND (a.atthasdef OR ra.atthasdef)
			LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
			LEFT JOIN pg_catalog.pg_attrdef rd ON rd.adrelid = ra.attrelid AND rd.adnum = ra.attnum
		WHERE c.relispartition AND pg_catalog.pg_get_expr(d.adbin, d.adrelid) IS DISTINCT FROM pg_catalog.pg_get_expr(rd.adbin, rd.adrelid)`)
	}
	if isAtLeastPG13 {
		alters = append(alters, `SELECT t.tgrelid, 8, 0, CASE t.tgenabled WHEN 'D' THEN 'DISABLE' WHEN 'R' THEN 'ENABLE REPLICA' WHEN 'A' THEN 'ENABLE ALWAYS' ELSE 'ENABLE' END
			|| ' TRIGGER ' || pg_catalog.quote_ident(t.tgname)
		FROM pg_catalog.pg_trigger t
			JOIN pg_catalog.pg_trigger o ON o.tgname = t.tgname AND o.tgparentid = 0
				AND o.tgrelid IN (SELECT pg_catalog.pg_partition_ancestors(t.tgrelid))
		WHERE t.tgparentid <> 0 AND NOT t.tgisinternal AND t.tgenabled <> o.tgenabled`)
	}
	if isAtLeastPG14 {
		alters = append(alters, `SELECT a.attrelid, 5, a.attnum, 'ALTER COLUMN ' || pg_catalog.quote_ident(a.attname) || ' SET COMPRESSION '
			|| CASE a.attcompression WHEN 'p' THEN 'pglz' ELSE 'lz4' END
		FROM pg_catalog.pg_attribute a WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attcompression <> ''`)
	}
	rows, err := txn.Query(fmt.Sprintf(`
SELECT n.nspname, c.relname, x.alter
FROM (%s) AS x(relid, kind, attnum, alter)
	JOIN pg_catalog.pg_class c ON c.oid = x.relid AND c.relkind IN ('r', 'p')
	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname NOT IN (%s)
	AND n.nspname NOT LIKE 'pg_temp%%'
	AND n.nspname NOT LIKE 'pg_toast%%'
ORDER BY n.nspname, c.relname, x.kind, x.attnum, x.alter;`, strings.Join(alters, "\nUNION ALL\n"), pganalysis.SystemSchemaWhereClause))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[tableKey][]string)
	for rows.Next() {
		var key tableKey
		var alter string
		if err := rows.Scan(&key.Schema, &key.Table, &alter); err != nil {
			return nil, err
		}
		result[key] = append(result[key], alter)
	}
	return result, rows.Err()
}

var listTablePartitionQuery = `
SELECT
	n.nspname AS schema_name,
	c.relname AS table_name,
	i2.nspname AS inh_schema_name,
	i2.relname AS inh_table_name,
	i2.partstrat AS partition_type,
	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound,
	pg_get_partkeydef(i2.inhparent) AS part_key_def,
	pg_catalog.obj_description(c.oid, 'pg_class') AS partition_comment,
	` + storageParametersColumn("c") + `
FROM
	pg_catalog.pg_class c
	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
    LEFT JOIN (
		pg_inherits i 
		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
	) i2 ON i2.inhrelid = c.oid 
WHERE
	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
	AND c.relispartition IS TRUE ` + fmt.Sprintf(`
	AND n.nspname NOT IN (%s)
	AND n.nspname NOT LIKE 'pg_temp%%'
	AND n.nspname NOT LIKE 'pg_toast%%'
ORDER BY c.oid;`, pganalysis.SystemSchemaWhereClause)

func getTablePartitions(txn *sql.Tx, indexMap map[tableKey][]*metadatapb.IndexMetadata, checksMap map[tableKey][]*metadatapb.CheckConstraintMetadata, excludesMap map[tableKey][]*metadatapb.ExcludeConstraintMetadata, notNullsMap map[tableKey][]*metadatapb.NotNullConstraintMetadata) (map[tableKey][]*metadatapb.TablePartitionMetadata, error) {
	result := make(map[tableKey][]*metadatapb.TablePartitionMetadata)
	rows, err := txn.Query(listTablePartitionQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var schemaName, tableName, inhSchemaName, inhTableName, partitionType, relPartBound, partKeyDef, storageParameters string
		var comment sql.NullString
		if err := rows.Scan(&schemaName, &tableName, &inhSchemaName, &inhTableName, &partitionType, &relPartBound, &partKeyDef, &comment, &storageParameters); err != nil {
			return nil, err
		}
		if pganalysis.IsSystemTable(tableName) || pganalysis.IsSystemTable(inhTableName) {
			continue
		}
		key := tableKey{Schema: schemaName, Table: tableName}
		inhKey := tableKey{Schema: inhSchemaName, Table: inhTableName}
		metadata := &metadatapb.TablePartitionMetadata{
			Name:               tableName,
			Schema:             schemaName,
			Comment:            comment.String,
			Expression:         partKeyDef,
			Value:              relPartBound,
			Indexes:            indexMap[key],
			CheckConstraints:   checksMap[key],
			ExcludeConstraints: excludesMap[key],
			NotNullConstraints: notNullsMap[key],
		}
		if err := json.Unmarshal([]byte(storageParameters), &metadata.StorageParameters); err != nil {
			return nil, fmt.Errorf("partition %q.%q storage parameters: %w", schemaName, tableName, err)
		}
		switch strings.ToLower(partitionType) {
		case "l":
			metadata.Type = metadatapb.TablePartitionMetadata_LIST
		case "r":
			metadata.Type = metadatapb.TablePartitionMetadata_RANGE
		case "h":
			metadata.Type = metadatapb.TablePartitionMetadata_HASH
		default:
			return nil, fmt.Errorf("invalid partition type %q", partitionType)
		}
		result[inhKey] = append(result[inhKey], metadata)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

var listIndexInheritanceQuery = `
SELECT
  sc.nspname,
  cc.relname,
  sp.nspname,
  cp.relname
FROM
  pg_catalog.pg_inherits i
  left JOIN pg_catalog.pg_class cp ON cp.oid = i.inhparent
  left join pg_catalog.pg_class cc ON cc.oid = i.inhrelid
  left join pg_catalog.pg_namespace sp on cp.relnamespace = sp.oid
  left join pg_catalog.pg_namespace sc on cc.relnamespace = sc.oid
WHERE (cp.relkind = 'i' or cp.relkind = 'I') and (cc.relkind = 'i' or cc.relkind = 'I')
ORDER BY sc.nspname, cc.relname, sp.nspname, cp.relname
`

func getIndexInheritance(txn *sql.Tx) (map[indexKey]*indexKey, error) {
	result := make(map[indexKey]*indexKey)
	rows, err := txn.Query(listIndexInheritanceQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var schemaName, indexName, parentSchemaName, parentIndexName string
		if err := rows.Scan(&schemaName, &indexName, &parentSchemaName, &parentIndexName); err != nil {
			return nil, err
		}
		key := indexKey{Schema: schemaName, Index: indexName}
		parentKey := indexKey{Schema: parentSchemaName, Index: parentIndexName}
		result[key] = &parentKey
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func setTxSearchPath(txn *sql.Tx, searchPath string) error {
	// The new value of the search_path will only apply during the current transaction.
	const setSearchPathQuery = `SELECT pg_catalog.set_config('search_path', $1, true);`
	if _, err := txn.Exec(setSearchPathQuery, searchPath); err != nil {
		return err
	}
	return nil
}

// getListColumnQuery returns the column query against pg_catalog directly.
// information_schema.columns hides columns of tables the current user has no privilege
// on (its WHERE clause checks pg_has_role(c.relowner, 'USAGE') OR has_column_privilege(...)),
// while indexes and constraints are synced from pg_catalog without such filtering. A sync
// user lacking table privileges would thus get table metadata with constraints but zero
// columns. Querying pg_catalog directly keeps column metadata complete regardless of
// privileges. The expressions are copied verbatim from the information_schema.columns
// view definition (minus the privilege predicate) so all produced values stay identical,
// except for a column typed by a domain: it names the domain rather than the base type,
// its nullability and collation are its own rather than folded in from the domain, and
// the dump writes them on top of the domain.
func getListColumnQuery(isAtLeastPG12 bool) string {
	// pg_attribute.attgenerated only exists on PostgreSQL >= 12. On older versions
	// information_schema.columns.column_default has no generated-column exclusion either,
	// so this matches the per-version information_schema behavior. generation_kind is
	// pg_attribute.attgenerated ('s' STORED, 'v' PG18 VIRTUAL, '' not generated), kept
	// apart from generation_expression so the stored and virtual forms are not merged;
	// information_schema.columns gives the expression but not the kind.
	columnDefault := "pg_catalog.pg_get_expr(ad.adbin, ad.adrelid)"
	generationKind := "''"
	generationExpression := "NULL"
	if isAtLeastPG12 {
		columnDefault = "CASE WHEN a.attgenerated = '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END"
		generationKind = "a.attgenerated"
		generationExpression = "CASE WHEN a.attgenerated <> '' THEN pg_catalog.pg_get_expr(ad.adbin, ad.adrelid) END"
	}
	return fmt.Sprintf(`
SELECT
	nc.nspname AS table_schema,
	c.relname AS table_name,
	a.attname AS column_name,
	CASE
		WHEN t.typtype = 'd' THEN 'USER-DEFINED'
		WHEN t.typelem <> 0 AND t.typlen = -1 THEN 'ARRAY'
		WHEN nt.nspname = 'pg_catalog' THEN pg_catalog.format_type(a.atttypid, NULL)
		ELSE 'USER-DEFINED'
	END AS data_type,
	information_schema._pg_char_max_length(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS character_maximum_length,
	information_schema._pg_numeric_precision(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) AS numeric_precision,
	-- The view reads the scale's 11 bits as unsigned; a negative one (15) has the top bit set.
	(information_schema._pg_numeric_scale(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) + 1024) %% 2048 - 1024 AS numeric_scale,
	CASE WHEN information_schema._pg_truetypid(a.*, t.*) IN ('pg_catalog.time'::pg_catalog.regtype, 'pg_catalog.timetz'::pg_catalog.regtype,
			'pg_catalog.timestamp'::pg_catalog.regtype, 'pg_catalog.timestamptz'::pg_catalog.regtype, 'pg_catalog.interval'::pg_catalog.regtype)
		THEN pg_catalog.format_type(information_schema._pg_truetypid(a.*, t.*), information_schema._pg_truetypmod(a.*, t.*)) END AS datetime_type,
	CASE WHEN a.atttypmod >= 0 THEN pg_catalog.format_type(a.atttypid, a.atttypmod) END AS modified_type,
	a.attnum AS ordinal_position,
	%s AS column_default,
	%s AS generation_kind,
	%s AS generation_expression,
	CASE WHEN a.attnotnull THEN 'NO' ELSE 'YES' END AS is_nullable,
	co.collname AS collation_name,
	NULLIF(nco.nspname, 'pg_catalog') AS collation_schema,
	quote_ident(nt.nspname) AS udt_schema,
	quote_ident(t.typname) AS udt_name,
	CASE a.attidentity WHEN 'a' THEN 'ALWAYS' WHEN 'd' THEN 'BY DEFAULT' END AS identity_generation,
	pg_catalog.col_description(c.oid, a.attnum) AS column_comment,
	COALESCE(array_to_json(a.attfdwoptions)::text, '[]') AS column_options,
	NOT a.attislocal AND c.relkind = 'r' AND NOT c.relispartition AS inherited
FROM pg_catalog.pg_attribute a
	LEFT JOIN pg_catalog.pg_attrdef ad ON a.attrelid = ad.adrelid AND a.attnum = ad.adnum
	JOIN pg_catalog.pg_class c ON a.attrelid = c.oid
	JOIN pg_catalog.pg_namespace nc ON c.relnamespace = nc.oid
	JOIN pg_catalog.pg_type t ON a.atttypid = t.oid
	JOIN pg_catalog.pg_namespace nt ON t.typnamespace = nt.oid
	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
		ON a.attcollation = co.oid
		AND CASE WHEN t.typtype = 'd' THEN a.attcollation <> t.typcollation
			ELSE nco.nspname <> 'pg_catalog' OR co.collname <> 'default' END
WHERE a.attnum > 0
	AND NOT a.attisdropped
	AND c.relkind IN ('r', 'v', 'f', 'p', 'm')
	AND nc.nspname NOT IN (%s)
	AND nc.nspname NOT LIKE 'pg_temp%%'
	AND nc.nspname NOT LIKE 'pg_toast%%'
ORDER BY nc.nspname, c.relname, a.attnum;`, columnDefault, generationKind, generationExpression, pganalysis.SystemSchemaWhereClause)
}

// getTableColumns gets the columns of a table.
func getTableColumns(txn *sql.Tx, isAtLeastPG12 bool) (map[tableKey][]*metadatapb.ColumnMetadata, error) {
	columnsMap := make(map[tableKey][]*metadatapb.ColumnMetadata)
	rows, err := txn.Query(getListColumnQuery(isAtLeastPG12))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		column := &metadatapb.ColumnMetadata{}
		var schemaName, tableName, nullable, generationKind string
		var characterMaxLength, numericPrecision, numericScale, datetimeType, modifiedType, defaultStr, generationExpression, collation, collationSchema, udtSchema, udtName, identityGeneration, comment sql.NullString
		var columnOptions string
		if err := rows.Scan(&schemaName, &tableName, &column.Name, &column.Type, &characterMaxLength, &numericPrecision, &numericScale, &datetimeType, &modifiedType, &column.Position, &defaultStr, &generationKind, &generationExpression, &nullable, &collation, &collationSchema, &udtSchema, &udtName, &identityGeneration, &comment, &columnOptions, &column.Inherited); err != nil {
			return nil, err
		}
		options, err := decodeOptionList(columnOptions)
		if err != nil {
			return nil, fmt.Errorf("column %q.%q.%q options: %w", schemaName, tableName, column.Name, err)
		}
		column.Options = options
		// A generated column carries its expression instead of a default, and
		// attgenerated gives its storage: 's' STORED or 'v' PG18 VIRTUAL.
		if generationExpression.Valid {
			switch generationKind {
			case "s":
				column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_STORED, Expression: generationExpression.String}
			case "v":
				column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_VIRTUAL, Expression: generationExpression.String}
			}
		}
		// Store schema-qualified default in the Default field for Step 4 of column default migration
		if defaultStr.Valid {
			column.Default = defaultStr.String
		} else {
			column.Default = "" // Handle NULL case (no default or DEFAULT NULL)
		}
		isNullBool, err := convertYesNo(nullable)
		if err != nil {
			return nil, err
		}
		column.Nullable = isNullBool
		switch column.Type {
		case "USER-DEFINED":
			column.Type = fmt.Sprintf("%s.%s", udtSchema.String, udtName.String)
			if modifiedType.Valid {
				column.Type = modifiedType.String
			}
		case "ARRAY":
			// The array type's own name, such as _int4. A user type's array
			// lives in that type's schema, which a dump's empty search_path
			// needs written. That name has no place for the element's
			// modifier, so numeric(10,2)[] is written out.
			switch {
			case modifiedType.Valid:
				column.Type = modifiedType.String
			case udtSchema.String != "pg_catalog":
				column.Type = fmt.Sprintf("%s.%s", udtSchema.String, udtName.String)
			default:
				column.Type = udtName.String
			}
		case "character", "character varying", "bit", "bit varying":
			if characterMaxLength.Valid {
				// For character varying(n), the character maximum length is n.
				// For character without length specifier, key character_maximum_length is null,
				// we don't need to append the length.
				// https://www.postgresql.org/docs/current/infoschema-columns.html.
				column.Type = fmt.Sprintf("%s(%s)", column.Type, characterMaxLength.String)
			}
		case "numeric", "decimal":
			// Handle numeric/decimal precision and scale
			if numericPrecision.Valid && numericScale.Valid {
				// If scale is 0, only show precision (NUMERIC(8) not NUMERIC(8,0))
				if numericScale.String == "0" {
					column.Type = fmt.Sprintf("%s(%s)", column.Type, numericPrecision.String)
				} else {
					column.Type = fmt.Sprintf("%s(%s,%s)", column.Type, numericPrecision.String, numericScale.String)
				}
			} else if numericPrecision.Valid {
				column.Type = fmt.Sprintf("%s(%s)", column.Type, numericPrecision.String)
			}
		case "time", "time without time zone", "time with time zone",
			"timestamp", "timestamp without time zone", "timestamp with time zone", "interval":
			// The precision only when the column names one: information_schema
			// reports an unnamed time precision as 6, which is a different typmod.
			if datetimeType.Valid {
				column.Type = datetimeType.String
			}
		default:
			// Keep the type as is
		}
		column.Collation = collation.String
		column.CollationSchema = collationSchema.String
		column.Comment = comment.String
		if identityGeneration.Valid {
			column.IsIdentity = true
			switch strings.ToUpper(identityGeneration.String) {
			case "ALWAYS":
				column.IdentityGeneration = metadatapb.ColumnMetadata_ALWAYS
			case "BY DEFAULT":
				column.IdentityGeneration = metadatapb.ColumnMetadata_BY_DEFAULT
			default:
				// Keep the default value
			}
		}

		key := tableKey{Schema: schemaName, Table: tableName}
		columnsMap[key] = append(columnsMap[key], column)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return columnsMap, nil
}

// listNotNullConstraintQuery reads the NOT NULL constraint of each column
// that has one, which PostgreSQL 18 and later catalog in pg_constraint
// (contype 'n', conkey the one column), with its comment. Earlier releases
// keep NOT NULL in pg_attribute.attnotnull alone, with no name. inherited is
// read as it is for a column and a CHECK: only an ordinary table's definition
// leaves out what it inherits. partition marks a partition's, other than a
// foreign partition's, which the sync records with the columns of its foreign
// table.
var listNotNullConstraintQuery = `
SELECT nsp.nspname, rel.relname, att.attname, con.conname, con.connoinherit, NOT con.convalidated,
    NOT con.conislocal AND rel.relkind = 'r' AND NOT rel.relispartition,
    rel.relispartition AND rel.relkind IN ('r', 'p'),
    pg_catalog.obj_description(con.oid, 'pg_constraint')
    FROM pg_catalog.pg_constraint con
        INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
        INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = rel.relnamespace
        INNER JOIN pg_catalog.pg_attribute att ON att.attrelid = con.conrelid AND att.attnum = con.conkey[1]
        WHERE con.contype = 'n' AND ` + fmt.Sprintf(`nsp.nspname NOT IN (%s)
        AND nsp.nspname NOT LIKE 'pg_temp%%'
        AND nsp.nspname NOT LIKE 'pg_toast%%'
        ORDER BY nsp.nspname, rel.relname, att.attnum`, pganalysis.SystemSchemaWhereClause)

// setNotNullConstraints gives each column columnMap holds the name, NO
// INHERIT, validity, inheritance and comment of its NOT NULL constraint
// (PostgreSQL 18 and later). A NOT VALID one leaves the column's nullable
// false, as pg_attribute.attnotnull is true for it. A partition's constraints
// are returned instead, keyed by the partition, since the metadata records no
// partition columns.
func setNotNullConstraints(txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata) (map[tableKey][]*metadatapb.NotNullConstraintMetadata, error) {
	rows, err := txn.Query(listNotNullConstraintQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	partitions := make(map[tableKey][]*metadatapb.NotNullConstraintMetadata)
	// The rows come table by table, so each table's columns are indexed by
	// name once.
	var current tableKey
	var byName map[string]*metadatapb.ColumnMetadata
	for rows.Next() {
		var schemaName, tableName, columnName, name string
		var noInherit, notValidated, inherited, partition bool
		var comment sql.NullString
		if err := rows.Scan(&schemaName, &tableName, &columnName, &name, &noInherit, &notValidated, &inherited, &partition, &comment); err != nil {
			return nil, err
		}
		key := tableKey{Schema: schemaName, Table: tableName}
		if partition {
			partitions[key] = append(partitions[key], &metadatapb.NotNullConstraintMetadata{
				Column:       columnName,
				Name:         name,
				NoInherit:    noInherit,
				NotValidated: notValidated,
				Comment:      comment.String,
			})
			continue
		}
		if byName == nil || key != current {
			current, byName = key, make(map[string]*metadatapb.ColumnMetadata)
			for _, column := range columnMap[key] {
				byName[column.Name] = column
			}
		}
		if column, ok := byName[columnName]; ok {
			column.NotNullConstraintName = name
			column.NotNullNoInherit = noInherit
			column.NotNullNotValidated = notValidated
			column.NotNullInherited = inherited
			column.NotNullConstraintComment = comment.String
		}
	}
	return partitions, rows.Err()
}

var listMaterializedViewQuery = `
SELECT pc.oid, m.schemaname, m.matviewname, m.definition, obj_description(pc.oid),
	` + storageParametersColumn("pc") + `
FROM pg_catalog.pg_matviews m
	LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
	LEFT JOIN pg_class pc ON pc.relname = m.matviewname AND pc.relnamespace = n.oid AND pc.relkind = 'm'` + fmt.Sprintf(`
WHERE m.schemaname NOT IN (%s)
  AND m.schemaname NOT LIKE 'pg_temp%%'
  AND m.schemaname NOT LIKE 'pg_toast%%'
ORDER BY m.schemaname, m.matviewname;`, pganalysis.SystemSchemaWhereClause)

func getMaterializedViews(txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata, indexMap map[tableKey][]*metadatapb.IndexMetadata, triggerMap map[tableKey][]*metadatapb.TriggerMetadata, extensionDepend map[int]bool) (map[string][]*metadatapb.MaterializedViewMetadata, map[int]*tableKey, error) {
	matviewMap := make(map[string][]*metadatapb.MaterializedViewMetadata)
	materializedViewOidMap := make(map[int]*tableKey)

	rows, err := txn.Query(listMaterializedViewQuery)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		matview := &metadatapb.MaterializedViewMetadata{}
		var oid int
		var schemaName string
		var def, comment sql.NullString
		var storageParameters string
		if err := rows.Scan(&oid, &schemaName, &matview.Name, &def, &comment, &storageParameters); err != nil {
			return nil, nil, err
		}
		if err := json.Unmarshal([]byte(storageParameters), &matview.StorageParameters); err != nil {
			return nil, nil, fmt.Errorf("materialized view %q.%q storage parameters: %w", schemaName, matview.Name, err)
		}
		// Skip system views.
		if pganalysis.IsSystemView(matview.Name) {
			continue
		}
		if extensionDepend[oid] {
			matview.SkipDump = true
		}

		// Return error on NULL view definition.
		if !def.Valid {
			return nil, nil, fmt.Errorf("schema %q materialized view %q has empty definition; please check whether proper privileges have been granted to Bytebase", schemaName, matview.Name)
		}
		matview.Definition = def.String
		if comment.Valid {
			matview.Comment = comment.String
		}
		viewKey := tableKey{Schema: schemaName, Table: matview.Name}
		matview.Columns = columnMap[viewKey]
		matview.Indexes = indexMap[viewKey]
		matview.Triggers = triggerMap[viewKey]

		matviewMap[schemaName] = append(matviewMap[schemaName], matview)
		materializedViewOidMap[oid] = &viewKey
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return matviewMap, materializedViewOidMap, nil
}

var listViewQuery = `
SELECT pc.oid, v.schemaname, v.viewname, v.definition, obj_description(pc.oid),
	(SELECT upper(option_value) FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'check_option'),
	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_invoker'), false),
	COALESCE((SELECT option_value::boolean FROM pg_catalog.pg_options_to_table(pc.reloptions) WHERE option_name = 'security_barrier'), false)
FROM pg_catalog.pg_views v
	LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
	LEFT JOIN pg_class pc ON pc.relname = v.viewname AND pc.relnamespace = n.oid AND pc.relkind = 'v'` + fmt.Sprintf(`
WHERE v.schemaname NOT IN (%s)
  AND v.schemaname NOT LIKE 'pg_temp%%'
  AND v.schemaname NOT LIKE 'pg_toast%%'
ORDER BY v.schemaname, v.viewname;`, pganalysis.SystemSchemaWhereClause)

// getViews gets all views of a database.
func getViews(txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata, triggerMap map[tableKey][]*metadatapb.TriggerMetadata, extensionDepend map[int]bool) (map[string][]*metadatapb.ViewMetadata, map[int]*tableKey, error) {
	viewMap := make(map[string][]*metadatapb.ViewMetadata)
	viewOidMap := make(map[int]*tableKey)

	rows, err := txn.Query(listViewQuery)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		view := &metadatapb.ViewMetadata{}
		var oid int
		var schemaName string
		var def, comment, checkOption sql.NullString
		var invoker, barrier bool
		if err := rows.Scan(&oid, &schemaName, &view.Name, &def, &comment, &checkOption, &invoker, &barrier); err != nil {
			return nil, nil, err
		}
		view.CheckOption = checkOption.String
		if invoker {
			view.SqlSecurity = "INVOKER"
		}
		if barrier {
			view.Clauses = []string{"WITH (security_barrier=true)"}
		}
		// Skip system views.
		if pganalysis.IsSystemView(view.Name) {
			continue
		}
		if extensionDepend[oid] {
			view.SkipDump = true
		}

		// Return error on NULL view definition.
		// https://github.com/bytebase/bytebase/issues/343
		if !def.Valid {
			return nil, nil, fmt.Errorf("schema %q view %q has empty definition; please check whether proper privileges have been granted to Bytebase", schemaName, view.Name)
		}
		view.Definition = def.String
		if comment.Valid {
			view.Comment = comment.String
		}

		key := tableKey{Schema: schemaName, Table: view.Name}
		view.Columns = columnMap[key]
		view.Triggers = triggerMap[key]

		viewMap[schemaName] = append(viewMap[schemaName], view)
		viewOidMap[oid] = &key
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return viewMap, viewOidMap, nil
}

// listViewDependencyQuery reads what every view and materialized view depends
// on: a column it reads, or a relation as a whole where it reads no column of
// it (SELECT count(*) FROM t), which has an empty column name. The view's own
// rule depends on the view, which is left out.
var listViewDependencyQuery = `
SELECT dependency_ns.nspname as view_schema,
	dependency_view.relname as view_name,
	source_ns.nspname as source_schema,
	source_table.relname as source_table,
	COALESCE(pg_attribute.attname, '') as column_name
FROM pg_depend
	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
	LEFT JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
		AND pg_depend.refobjsubid = pg_attribute.attnum
		AND pg_attribute.attnum > 0
	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
WHERE (pg_depend.refobjsubid = 0 OR pg_attribute.attnum IS NOT NULL)
	AND source_table.oid <> dependency_view.oid
	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
	AND pg_rewrite.ev_type = '1'` + fmt.Sprintf(`
	AND dependency_ns.nspname NOT IN (%s)
	AND dependency_ns.nspname NOT LIKE 'pg_temp%%'
	AND dependency_ns.nspname NOT LIKE 'pg_toast%%'
ORDER BY 1,2,3,4,5;`, pganalysis.SystemSchemaWhereClause)

// getAllViewDependencies gets the dependencies of every view and materialized
// view of a database in a single query.
func getAllViewDependencies(txn *sql.Tx) (map[tableKey][]*metadatapb.DependencyColumn, error) {
	dependenciesMap := make(map[tableKey][]*metadatapb.DependencyColumn)
	rows, err := txn.Query(listViewDependencyQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var schemaName, viewName string
		dependencyColumn := &metadatapb.DependencyColumn{}
		if err := rows.Scan(&schemaName, &viewName, &dependencyColumn.Schema, &dependencyColumn.Table, &dependencyColumn.Column); err != nil {
			return nil, err
		}
		key := tableKey{Schema: schemaName, Table: viewName}
		dependenciesMap[key] = append(dependenciesMap[key], dependencyColumn)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return dependenciesMap, nil
}

// getRules gets all rules for tables and views in a database.
func getRules(txn *sql.Tx) (map[tableKey][]*metadatapb.RuleMetadata, error) {
	ruleMap := make(map[tableKey][]*metadatapb.RuleMetadata)

	query := `
		SELECT
			n.nspname,
			c.relname,
			r.rulename,
			r.ev_enabled,
			pg_get_ruledef(r.oid, true)
		FROM pg_rewrite r
		JOIN pg_class c ON c.oid = r.ev_class
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE r.rulename NOT IN ('_RETURN', '_NOTHING')
			AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
		ORDER BY n.nspname, c.relname, r.rulename;`

	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var schemaName, tableName, name, state, statement string
		if err := rows.Scan(&schemaName, &tableName, &name, &state, &statement); err != nil {
			return nil, err
		}
		rule, ok := catalog.RuleParts(statement)
		if !ok {
			slog.Warn("cannot read the statement of a rule, no dump can write it", slog.String("schema", schemaName), slog.String("table", tableName), slog.String("rule", name))
			rule = &metadatapb.RuleMetadata{}
		}
		rule.Name = name
		rule.IsEnabled, rule.EnableMode = catalog.FiringState(state[0])

		key := tableKey{Schema: schemaName, Table: tableName}
		ruleMap[key] = append(ruleMap[key], rule)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return ruleMap, nil
}

// getExtensions gets all extensions of a database.
func getExtensions(txn *sql.Tx) ([]*metadatapb.ExtensionMetadata, error) {
	var extensions []*metadatapb.ExtensionMetadata

	query := `
		SELECT e.extname, e.extversion, n.nspname, c.description
		FROM pg_catalog.pg_extension e
		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
		WHERE n.nspname != 'pg_catalog'
		ORDER BY e.extname;`
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &metadatapb.ExtensionMetadata{}
		var description sql.NullString
		if err := rows.Scan(&e.Name, &e.Version, &e.Schema, &description); err != nil {
			return nil, err
		}
		if description.Valid {
			e.Description = description.String
		}
		extensions = append(extensions, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return extensions, nil
}

// listCollationQuery lists the collations a schema defines. PostgreSQL ships
// its own in pg_catalog and information_schema, which an unqualified name
// reaches; a column elsewhere names a collation this query lists.
//
// A collation applies to one encoding or, with -1, to every encoding, and
// pg_import_system_collations makes one row per encoding, so the query keeps
// the rows this database can use and leaves out the rest: a database restores
// into one of its own encoding.
var listCollationQuery = `
SELECT
	c.oid,
	n.nspname AS collation_schema,
	c.collname AS collation_name,
	c.collprovider AS provider,
	c.collcollate AS lc_collate,
	c.collctype AS lc_ctype,
	%s AS locale,
	%s AS deterministic,
	%s AS rules,
	pg_catalog.obj_description(c.oid, 'pg_collation') AS comment
FROM pg_catalog.pg_collation c
	JOIN pg_catalog.pg_namespace n ON n.oid = c.collnamespace
WHERE n.nspname NOT IN (%s)
	AND n.nspname NOT LIKE 'pg_temp%%'
	AND n.nspname NOT LIKE 'pg_toast%%'
	AND (c.collencoding = -1
		OR c.collencoding = (SELECT d.encoding FROM pg_catalog.pg_database d WHERE d.datname = pg_catalog.current_database()))
ORDER BY n.nspname, c.collname;`

// getCollations reads the schema's user-defined collations. PostgreSQL states
// an ICU provider's locale in colliculocale from 15, renamed colllocale in 17,
// and in collcollate before 15; ICU rules arrive as collicurules in 16, and
// collisdeterministic in 12.
func getCollations(txn *sql.Tx, engineVersion string, extensionDepend map[int]bool) (map[string][]*metadatapb.CollationMetadata, error) {
	locale := "CASE WHEN c.collprovider = 'i' THEN c.collcollate END"
	if isAtLeastMajorVersion(engineVersion, 15) {
		locale = "c.colliculocale"
	}
	if isAtLeastMajorVersion(engineVersion, 17) {
		locale = "c.colllocale"
	}
	rules := "NULL"
	if isAtLeastMajorVersion(engineVersion, 16) {
		rules = "c.collicurules"
	}
	// collisdeterministic arrived in 12; before that every collation is
	// deterministic, and the field stays unset.
	deterministic := "NULL"
	if isAtLeastMajorVersion(engineVersion, 12) {
		deterministic = "c.collisdeterministic"
	}
	rows, err := txn.Query(fmt.Sprintf(listCollationQuery, locale, deterministic, rules, pganalysis.SystemSchemaWhereClause))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	collations := make(map[string][]*metadatapb.CollationMetadata)
	for rows.Next() {
		collation := &metadatapb.CollationMetadata{}
		var oid int
		var schemaName, lcCollate, lcCtype, locale, rules sql.NullString
		var deterministic sql.NullBool
		var comment sql.NullString
		if err := rows.Scan(&oid, &schemaName, &collation.Name, &collation.Provider, &lcCollate, &lcCtype, &locale, &deterministic, &rules, &comment); err != nil {
			return nil, err
		}
		collation.LcCollate = lcCollate.String
		collation.LcCtype = lcCtype.String
		collation.Locale = locale.String
		collation.Rules = rules.String
		if deterministic.Valid && !deterministic.Bool {
			collation.Deterministic = &deterministic.Bool
		}
		collation.Comment = comment.String
		collation.SkipDump = extensionDepend[oid]
		collations[schemaName.String] = append(collations[schemaName.String], collation)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return collations, nil
}

func getEnumTypes(txn *sql.Tx, extensionDepend map[int]bool) (map[string][]*metadatapb.EnumTypeMetadata, error) {
	query := `
	SELECT
		pt.oid,
		pn.nspname as schema_name,
		pt.typname as enum_name,
		pe.enumlabel as enum_value,
		pg_catalog.obj_description(pt.oid) as enum_comment
	FROM pg_type as pt
		JOIN pg_namespace as pn ON pt.typnamespace = pn.oid
		LEFT JOIN pg_enum as pe ON pe.enumtypid = pt.oid
	WHERE pt.typtype = 'e'
	  AND pn.nspname NOT IN (%s)
	  AND pn.nspname NOT LIKE 'pg_temp%%'
	  AND pn.nspname NOT LIKE 'pg_toast%%'
	ORDER BY pn.nspname, pt.typname, pe.enumsortorder;`
	rows, err := txn.Query(fmt.Sprintf(query, pganalysis.SystemSchemaWhereClause))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	enumTypes := make(map[string][]*metadatapb.EnumTypeMetadata)
	currentEnumSchema := ""
	currentEnumNmae := ""
	currentEnumComment := ""
	currentSkipDump := false
	var currentEnumValues []string
	for rows.Next() {
		var oid int
		var schemaName, enumName string
		var enumValue, comment sql.NullString
		if err := rows.Scan(&oid, &schemaName, &enumName, &enumValue, &comment); err != nil {
			return nil, err
		}

		if currentEnumSchema != schemaName || currentEnumNmae != enumName {
			if currentEnumSchema != "" {
				enumTypes[currentEnumSchema] = append(enumTypes[currentEnumSchema], &metadatapb.EnumTypeMetadata{
					Name:     currentEnumNmae,
					Values:   currentEnumValues,
					Comment:  currentEnumComment,
					SkipDump: currentSkipDump,
				})
			}
			currentEnumSchema = schemaName
			currentEnumNmae = enumName
			currentEnumValues = []string{}
			if comment.Valid {
				currentEnumComment = comment.String
			} else {
				currentEnumComment = ""
			}
			currentSkipDump = extensionDepend[oid]
		}
		// An enum created with no labels has none to read.
		if enumValue.Valid {
			currentEnumValues = append(currentEnumValues, enumValue.String)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if currentEnumSchema != "" {
		enumTypes[currentEnumSchema] = append(enumTypes[currentEnumSchema], &metadatapb.EnumTypeMetadata{
			Name:     currentEnumNmae,
			Values:   currentEnumValues,
			Comment:  currentEnumComment,
			SkipDump: currentSkipDump,
		})
	}

	return enumTypes, nil
}

// listCompositeTypeQuery lists standalone composite types only (relkind =
// 'c'): table/view row types have their own relkind and are excluded.
// Attribute types are rendered by format_type and schema-qualified when the
// (element) type is user-defined, so stored type strings are deterministic
// regardless of search_path. System schemas are filtered on the Go side, so
// the query stays a pure constant.
const listCompositeTypeQuery = `
	SELECT
		pt.oid,
		pc.oid,
		pn.nspname AS schema_name,
		pt.typname AS type_name,
		pg_catalog.obj_description(pt.oid) AS type_comment,
		a.attname AS attribute_name,
		CASE
			WHEN en.nspname IS NOT NULL
				AND en.nspname NOT IN ('pg_catalog', 'information_schema')
				AND position(quote_ident(en.nspname) || '.' IN pg_catalog.format_type(a.atttypid, a.atttypmod)) <> 1
			THEN quote_ident(en.nspname) || '.' || pg_catalog.format_type(a.atttypid, a.atttypmod)
			ELSE pg_catalog.format_type(a.atttypid, a.atttypmod)
		END AS attribute_type,
		CASE
			WHEN co.collname IS NULL THEN NULL
			WHEN nco.nspname <> 'pg_catalog' THEN quote_ident(nco.nspname) || '.' || quote_ident(co.collname)
			ELSE quote_ident(co.collname)
		END AS attribute_collation,
		pg_catalog.col_description(pc.oid, a.attnum) AS attribute_comment
	FROM pg_type pt
		JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
		JOIN pg_namespace pn ON pn.oid = pt.typnamespace
		LEFT JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
		LEFT JOIN pg_type at ON at.oid = a.atttypid
		LEFT JOIN pg_type et ON et.oid = CASE WHEN at.typlen = -1 AND at.typelem <> 0 THEN at.typelem ELSE at.oid END
		LEFT JOIN pg_namespace en ON en.oid = et.typnamespace
		LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace nco ON co.collnamespace = nco.oid)
			ON a.attcollation = co.oid AND (nco.nspname <> 'pg_catalog' OR co.collname <> 'default')
	WHERE pn.nspname NOT LIKE 'pg_temp%'
	  AND pn.nspname NOT LIKE 'pg_toast%'
	ORDER BY pn.nspname, pt.typname, a.attnum;`

// getListRangeTypeQuery builds the query over pg_range. The subtype and the
// multirange type are format_type names, and the canonical and difference
// functions are regproc names, all schema-qualified outside pg_catalog, so a
// dump writes them as the server states them. The operator class is empty when
// the subtype's default one is the one in use, and the collation when the
// subtype's own collation is.
func getListRangeTypeQuery(isAtLeastPG14 bool) string {
	multirange := "NULL"
	if isAtLeastPG14 {
		multirange = "CASE WHEN r.rngmultitypid <> 0 THEN pg_catalog.format_type(r.rngmultitypid, NULL) END"
	}
	return fmt.Sprintf(`
SELECT
	r.rngtypid AS oid,
	n.nspname AS schema_name,
	t.typname AS type_name,
	pg_catalog.format_type(r.rngsubtype, NULL) AS subtype,
	CASE WHEN o.opcdefault THEN NULL ELSE quote_ident(opc_n.nspname) || '.' || quote_ident(o.opcname) END AS subtype_opclass,
	CASE WHEN r.rngcollation <> 0 AND r.rngcollation <> st.typcollation
		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END AS collation,
	NULLIF(r.rngcanonical, 0)::regproc::text AS canonical,
	NULLIF(r.rngsubdiff, 0)::regproc::text AS subtype_diff,
	%s AS multirange_name,
	pg_catalog.obj_description(r.rngtypid, 'pg_type') AS comment
FROM pg_catalog.pg_range r
	JOIN pg_catalog.pg_type t ON t.oid = r.rngtypid
	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
	JOIN pg_catalog.pg_type st ON st.oid = r.rngsubtype
	LEFT JOIN pg_catalog.pg_opclass o ON o.oid = r.rngsubopc
	LEFT JOIN pg_catalog.pg_namespace opc_n ON opc_n.oid = o.opcnamespace
	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
		ON co.oid = r.rngcollation
WHERE n.nspname NOT IN (%s)
	AND n.nspname NOT LIKE 'pg_temp%%'
	AND n.nspname NOT LIKE 'pg_toast%%'
ORDER BY n.nspname, t.typname;`, multirange, pganalysis.SystemSchemaWhereClause)
}

func getRangeTypes(txn *sql.Tx, isAtLeastPG14 bool, extensionDepend map[int]bool) (map[string][]*metadatapb.RangeTypeMetadata, error) {
	rows, err := txn.Query(getListRangeTypeQuery(isAtLeastPG14))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rangeTypes := make(map[string][]*metadatapb.RangeTypeMetadata)
	for rows.Next() {
		rangeType := &metadatapb.RangeTypeMetadata{}
		var oid int
		var schemaName, subtypeOpclass, collation, canonical, subtypeDiff, multirangeName, comment sql.NullString
		if err := rows.Scan(&oid, &schemaName, &rangeType.Name, &rangeType.Subtype, &subtypeOpclass, &collation, &canonical, &subtypeDiff, &multirangeName, &comment); err != nil {
			return nil, err
		}
		rangeType.SubtypeOpclass = subtypeOpclass.String
		rangeType.Collation = collation.String
		rangeType.Canonical = canonical.String
		rangeType.SubtypeDiff = subtypeDiff.String
		rangeType.MultirangeName = multirangeName.String
		rangeType.Comment = comment.String
		rangeType.SkipDump = extensionDepend[oid]
		rangeTypes[schemaName.String] = append(rangeTypes[schemaName.String], rangeType)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rangeTypes, nil
}

// listDomainQuery reads each domain with its base type as format_type names it,
// schema-qualified outside pg_catalog, and its collation when that is not the
// base type's.
var listDomainQuery = `
SELECT
	t.oid,
	n.nspname,
	t.typname,
	pg_catalog.format_type(t.typbasetype, t.typtypmod),
	CASE WHEN t.typcollation <> 0 AND t.typcollation <> bt.typcollation
		THEN quote_ident(co_n.nspname) || '.' || quote_ident(co.collname) END,
	COALESCE(pg_catalog.pg_get_expr(t.typdefaultbin, 0), ''),
	t.typnotnull,
	COALESCE(pg_catalog.obj_description(t.oid, 'pg_type'), '')
FROM pg_catalog.pg_type t
	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
	JOIN pg_catalog.pg_type bt ON bt.oid = t.typbasetype
	LEFT JOIN (pg_catalog.pg_collation co JOIN pg_catalog.pg_namespace co_n ON co_n.oid = co.collnamespace)
		ON co.oid = t.typcollation` + fmt.Sprintf(`
WHERE t.typtype = 'd'
	AND n.nspname NOT IN (%s)
	AND n.nspname NOT LIKE 'pg_temp%%'
	AND n.nspname NOT LIKE 'pg_toast%%'
ORDER BY n.nspname, t.typname;`, pganalysis.SystemSchemaWhereClause)

// listDomainCheckQuery reads the domains' check constraints. A NOT NULL is the
// domain's typnotnull, which PostgreSQL 17 also keeps as a constraint row.
var listDomainCheckQuery = `
SELECT n.nspname, t.typname, con.conname, pg_catalog.pg_get_constraintdef(con.oid, true),
	COALESCE(pg_catalog.obj_description(con.oid, 'pg_constraint'), '')
FROM pg_catalog.pg_constraint con
	JOIN pg_catalog.pg_type t ON t.oid = con.contypid
	JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace` + fmt.Sprintf(`
WHERE con.contype = 'c'
	AND n.nspname NOT IN (%s)
	AND n.nspname NOT LIKE 'pg_temp%%'
	AND n.nspname NOT LIKE 'pg_toast%%'
ORDER BY n.nspname, t.typname, con.conname;`, pganalysis.SystemSchemaWhereClause)

func getDomains(txn *sql.Tx, extensionDepend map[int]bool) (map[string][]*metadatapb.DomainMetadata, error) {
	checks := make(map[tableKey][]*metadatapb.CheckConstraintMetadata)
	checkRows, err := txn.Query(listDomainCheckQuery)
	if err != nil {
		return nil, err
	}
	defer checkRows.Close()
	for checkRows.Next() {
		var schemaName, domainName, definition string
		check := &metadatapb.CheckConstraintMetadata{}
		if err := checkRows.Scan(&schemaName, &domainName, &check.Name, &definition, &check.Comment); err != nil {
			return nil, err
		}
		setCheck(check, definition)
		key := tableKey{Schema: schemaName, Table: domainName}
		checks[key] = append(checks[key], check)
	}
	if err := checkRows.Err(); err != nil {
		return nil, err
	}

	rows, err := txn.Query(listDomainQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	domains := make(map[string][]*metadatapb.DomainMetadata)
	for rows.Next() {
		var oid int
		var schemaName string
		var collation sql.NullString
		domain := &metadatapb.DomainMetadata{}
		if err := rows.Scan(&oid, &schemaName, &domain.Name, &domain.BaseType, &collation, &domain.Default, &domain.NotNull, &domain.Comment); err != nil {
			return nil, err
		}
		domain.Collation = collation.String
		domain.CheckConstraints = checks[tableKey{Schema: schemaName, Table: domain.Name}]
		domain.SkipDump = extensionDepend[oid]
		domains[schemaName] = append(domains[schemaName], domain)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return domains, nil
}

func getCompositeTypes(txn *sql.Tx, extensionDepend map[int]bool) (map[string][]*metadatapb.CompositeTypeMetadata, error) {
	rows, err := txn.Query(listCompositeTypeQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	compositeTypes := make(map[string][]*metadatapb.CompositeTypeMetadata)
	var current *metadatapb.CompositeTypeMetadata
	currentSchema := ""
	for rows.Next() {
		var typeOid, classOid int
		var schemaName, typeName string
		var typeComment, attributeName, attributeType, attributeCollation, attributeComment sql.NullString
		if err := rows.Scan(&typeOid, &classOid, &schemaName, &typeName, &typeComment, &attributeName, &attributeType, &attributeCollation, &attributeComment); err != nil {
			return nil, err
		}
		if pganalysis.IsSystemSchema(schemaName) {
			continue
		}

		if current == nil || currentSchema != schemaName || current.Name != typeName {
			current = &metadatapb.CompositeTypeMetadata{
				Name:     typeName,
				Comment:  typeComment.String,
				SkipDump: extensionDepend[typeOid] || extensionDepend[classOid],
			}
			currentSchema = schemaName
			compositeTypes[schemaName] = append(compositeTypes[schemaName], current)
		}
		// A composite type can have zero live attributes (CREATE TYPE x AS (),
		// or all attributes dropped); the LEFT JOIN yields a NULL attribute row.
		if !attributeName.Valid {
			continue
		}
		current.Attributes = append(current.Attributes, &metadatapb.CompositeTypeAttribute{
			Name:      attributeName.String,
			Type:      attributeType.String,
			Collation: attributeCollation.String,
			Comment:   attributeComment.String,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return compositeTypes, nil
}

// getSequences gets all sequences of a database.
func getSequences(txn *sql.Tx, tableOidMap map[int]*tableKeyWithColumns, extensionDepend map[int]bool) (map[string][]*metadatapb.SequenceMetadata, error) {
	sequenceOwnerMap, err := getSequenceOwners(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get sequence owners: %w", err)
	}

	query := fmt.Sprintf(`
	SELECT
		pc.oid,
		s.schemaname,
		s.sequencename,
		s.data_type,
		s.start_value,
		s.min_value,
		s.max_value,
		s.increment_by,
		s.cycle,
		s.cache_size,
		s.last_value,
		pg_catalog.obj_description(pc.oid) as sequence_comment,
		pc.relpersistence = 'u'
	FROM pg_sequences s
		LEFT JOIN pg_namespace n ON n.nspname = s.schemaname
		LEFT JOIN pg_class pc ON pc.relname = s.sequencename AND pc.relnamespace = n.oid AND pc.relkind = 'S'
	WHERE s.schemaname NOT IN (%s)
	  AND s.schemaname NOT LIKE 'pg_temp%%%%'
	  AND s.schemaname NOT LIKE 'pg_toast%%%%'
	ORDER BY s.schemaname, s.sequencename;`, pganalysis.SystemSchemaWhereClause)
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sequenceMap := make(map[string][]*metadatapb.SequenceMetadata)
	for rows.Next() {
		var oid int
		var schemaName, sequenceName, dataType string
		var startValue, minValue, maxValue, incrementBy, cacheSize int64
		var comment sql.NullString
		var cycle, unlogged bool
		var lastValue sql.NullInt64
		if err := rows.Scan(&oid, &schemaName, &sequenceName, &dataType, &startValue, &minValue, &maxValue, &incrementBy, &cycle, &cacheSize, &lastValue, &comment, &unlogged); err != nil {
			return nil, err
		}
		skipDump := false
		if extensionDepend[oid] {
			skipDump = true
		}
		lastValueStr := ""
		if lastValue.Valid {
			lastValueStr = strconv.FormatInt(lastValue.Int64, 10)
		}
		sequenceComment := ""
		if comment.Valid {
			sequenceComment = comment.String
		}
		sequence := &metadatapb.SequenceMetadata{
			Name:      sequenceName,
			DataType:  dataType,
			Start:     strconv.FormatInt(startValue, 10),
			MinValue:  strconv.FormatInt(minValue, 10),
			MaxValue:  strconv.FormatInt(maxValue, 10),
			Increment: strconv.FormatInt(incrementBy, 10),
			Cycle:     cycle,
			CacheSize: strconv.FormatInt(cacheSize, 10),
			LastValue: lastValueStr,
			Comment:   sequenceComment,
			SkipDump:  skipDump,
			Unlogged:  unlogged,
		}
		if columnOidKey, ok := sequenceOwnerMap[oid]; ok {
			if tableKey, ok := tableOidMap[columnOidKey.TableOid]; ok {
				sequence.OwnerTable = tableKey.Table
				// ColumnID is the column's attnum: a dropped column before it
				// leaves a gap, so it is not the column's index in Columns.
				for _, column := range tableKey.Columns {
					if int(column.Position) == columnOidKey.ColumnID {
						sequence.OwnerColumn = column.Name
						break
					}
				}
			}
		}

		sequenceMap[schemaName] = append(sequenceMap[schemaName], sequence)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sequenceMap, nil
}

type ColumnOidKey struct {
	TableOid int
	ColumnID int
}

func getSequenceOwners(txn *sql.Tx) (map[int]ColumnOidKey, error) {
	query := `
	SELECT
		c.oid,
		refobjid AS owning_tab,
		refobjsubid AS owning_col
	FROM pg_class c
  		LEFT JOIN pg_depend d ON
  			(c.relkind =  'S' AND
                d.classid = 'pg_class'::regclass AND d.objid = c.oid AND
                d.objsubid = 0 AND
                d.refclassid = 'pg_class'::regclass AND d.deptype IN ('a', 'i'))
	WHERE refobjid is NOT NULL and refobjsubid is NOT NULL
	ORDER BY c.oid;`

	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sequenceOwnerMap := make(map[int]ColumnOidKey)
	for rows.Next() {
		var oid, tableOid, columnID int
		if err := rows.Scan(&oid, &tableOid, &columnID); err != nil {
			return nil, err
		}
		sequenceOwnerMap[oid] = ColumnOidKey{TableOid: tableOid, ColumnID: columnID}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return sequenceOwnerMap, nil
}

func getTriggers(txn *sql.Tx, isAtLeastPG13 bool, extensionDepend map[int]bool) (map[tableKey][]*metadatapb.TriggerMetadata, error) {
	// tgparentid names the trigger a partition's clone was made from, which it
	// exists from PostgreSQL 13; before that a partition holds no clone.
	cloneFilter := ""
	if isAtLeastPG13 {
		cloneFilter = " AND pt.tgparentid = 0"
	}
	query := `
	SELECT
		pt.oid,
		pn.nspname as schema_name,
		pc.relname as table_name,
		pt.tgname as trigger_name,
		pg_get_triggerdef(pt.oid) as trigger_def,
		pt.tgenabled as enabled,
		obj_description(pt.oid) as trigger_comment
	FROM pg_trigger as pt
		LEFT JOIN pg_class as pc ON pc.oid = pt.tgrelid
		LEFT JOIN pg_namespace as pn ON pn.oid = pc.relnamespace
	WHERE pn.nspname NOT IN (%s) AND pt.tgisinternal = false%s
	ORDER BY pn.nspname, pc.relname, pt.tgname;`
	rows, err := txn.Query(fmt.Sprintf(query, pganalysis.SystemSchemaWhereClause, cloneFilter))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	triggersMap := make(map[tableKey][]*metadatapb.TriggerMetadata)
	for rows.Next() {
		var oid int
		var schemaName, tableName, name, statement string
		var state string
		var comment sql.NullString
		if err := rows.Scan(&oid, &schemaName, &tableName, &name, &statement, &state, &comment); err != nil {
			return nil, err
		}
		trigger, ok := catalog.TriggerParts(statement)
		if !ok {
			trigger = &metadatapb.TriggerMetadata{Body: statement}
		}
		enabled, mode := catalog.FiringState(state[0])
		trigger.Name, trigger.Disabled, trigger.EnableMode = name, !enabled, mode
		if extensionDepend[oid] {
			trigger.SkipDump = true
		}
		if comment.Valid {
			trigger.Comment = comment.String
		}
		tableKey := tableKey{Schema: schemaName, Table: tableName}
		triggersMap[tableKey] = append(triggersMap[tableKey], trigger)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return triggersMap, nil
}

func getEventTriggers(txn *sql.Tx, extensionDepend map[int]bool) ([]*metadatapb.EventTriggerMetadata, error) {
	types := pgtype.NewMap()
	query := `
	SELECT
		et.oid,
		et.evtname AS trigger_name,
		et.evtevent AS event_type,
		et.evttags AS tags,
		n.nspname AS function_schema,
		p.proname AS function_name,
		et.evtenabled AS enabled,
		obj_description(et.oid, 'pg_event_trigger') AS comment
	FROM pg_event_trigger et
	JOIN pg_proc p ON et.evtfoid = p.oid
	JOIN pg_namespace n ON p.pronamespace = n.oid
	ORDER BY et.evtname;`

	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var eventTriggers []*metadatapb.EventTriggerMetadata
	for rows.Next() {
		var oid int
		var name, eventType, functionSchema, functionName, state string
		var tags []string
		var comment sql.NullString

		if err := rows.Scan(&oid, &name, &eventType, types.SQLScanner(&tags), &functionSchema,
			&functionName, &state, &comment); err != nil {
			return nil, err
		}

		eventTrigger := &metadatapb.EventTriggerMetadata{
			Name:           name,
			Event:          eventType,
			Tags:           tags,
			FunctionSchema: functionSchema,
			FunctionName:   functionName,
		}
		eventTrigger.Enabled, eventTrigger.EnableMode = catalog.FiringState(state[0])

		if comment.Valid {
			eventTrigger.Comment = comment.String
		}
		if extensionDepend[oid] {
			eventTrigger.SkipDump = true
		}

		eventTriggers = append(eventTriggers, eventTrigger)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return eventTriggers, nil
}

// getUniqueConstraints is no longer needed - we get constraint info directly from pg_constraint in the main query

// listIndexQuery reads every index. On PostgreSQL 18 and later it also reads
// whether the primary key or unique constraint an index backs is temporal
// (conperiod), which no earlier release has.
func listIndexQuery(isAtLeastPG18 bool) string {
	withoutOverlaps := ""
	if isAtLeastPG18 {
		withoutOverlaps = ",\n    COALESCE(kc.conperiod, false)"
	}
	return `
SELECT 
    n.nspname as schema_name,
    t.relname as table_name,
    i.relname as index_name,
    am.amname as index_method,
    ix.indisunique as is_unique,
    ix.indisprimary as is_primary,
    pg_get_indexdef(i.oid) as index_definition,
    -- Get array of key expressions
    (SELECT array_agg(pg_get_indexdef(i.oid, k + 1, true) ORDER BY k)
     FROM generate_subscripts(ix.indkey, 1) as k
     WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
    ) as key_expressions,
    (SELECT array_agg(op.opcname ORDER BY k)
     FROM generate_subscripts(ix.indkey, 1) as k
     JOIN pg_opclass op ON ix.indclass[k] = op.oid
     WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
    ) as key_opclass_names,
    (SELECT array_agg(op.opcdefault ORDER BY k)
     FROM generate_subscripts(ix.indkey, 1) as k
     JOIN pg_opclass op ON ix.indclass[k] = op.oid
     WHERE k < ix.indnkeyatts  -- Only key columns, not included columns
    ) as key_opclass_defaults,
    -- Check if it's a constraint (primary key, unique, or exclude constraint)
    CASE
        WHEN ix.indisprimary THEN true
        WHEN EXISTS (
            SELECT 1 FROM pg_constraint c
            -- conrelid has an index and conindid has none.
            WHERE c.conrelid = ix.indrelid AND c.conindid = i.oid AND c.contype IN ('u', 'p', 'x')
        ) THEN true
        ELSE false
    END as is_constraint,
    -- A primary key's or unique constraint's comment is the constraint's.
    COALESCE(
        (SELECT obj_description(c.oid, 'pg_constraint') FROM pg_constraint c
         WHERE c.conindid = i.oid AND c.conrelid = t.oid AND c.contype IN ('u', 'p')),
        obj_description(i.oid)) as comment,
    -- Extract indoption array for sort order information (ASC/DESC, NULLS FIRST/LAST)
    ix.indoption as index_options,
    -- A primary key's or unique constraint's DEFERRABLE and INITIALLY DEFERRED.
    COALESCE(kc.condeferrable, false),
    COALESCE(kc.condeferred, false)` + withoutOverlaps + `
FROM pg_class i
JOIN pg_index ix ON i.oid = ix.indexrelid
JOIN pg_class t ON ix.indrelid = t.oid
JOIN pg_namespace n ON t.relnamespace = n.oid
JOIN pg_am am ON i.relam = am.oid
LEFT JOIN pg_constraint kc ON kc.conindid = i.oid AND kc.conrelid = t.oid AND kc.contype IN ('u', 'p')` + fmt.Sprintf(`
WHERE n.nspname NOT IN (%s)
  AND n.nspname NOT LIKE 'pg_temp%%'
  AND n.nspname NOT LIKE 'pg_toast%%'
ORDER BY n.nspname, t.relname, i.relname;`, pganalysis.SystemSchemaWhereClause)
}

// parseIndexOptions parses PostgreSQL indoption int2vector to extract sort order information
// indoption is a space-separated string of integers where each integer is a bitmask:
// - Bit 0: DESC (1 = DESC, 0 = ASC)
// - Bit 1: NULLS FIRST (1 = NULLS FIRST, 0 = NULLS LAST)
func parseIndexOptions(optionsStr string, keyCount int) ([]bool, []bool) {
	descending := make([]bool, keyCount)
	nullsFirst := make([]bool, keyCount)

	if optionsStr == "" {
		return descending, nullsFirst
	}

	// Parse space-separated int2vector
	optionStrs := strings.Fields(optionsStr)

	for i := 0; i < keyCount && i < len(optionStrs); i++ {
		option, err := strconv.ParseInt(optionStrs[i], 10, 16)
		if err != nil {
			continue // Skip invalid options, keep defaults (false, false)
		}

		// Bit 0: DESC flag
		descending[i] = (option & 1) != 0
		// Bit 1: NULLS FIRST flag
		nullsFirst[i] = (option & 2) != 0
	}

	return descending, nullsFirst
}

// getIndexes gets all indices of a database, with a temporal key's WITHOUT
// OVERLAPS (PostgreSQL 18).
func getIndexes(txn *sql.Tx, indexInheritanceMap map[indexKey]*indexKey, isAtLeastPG18 bool) (map[tableKey][]*metadatapb.IndexMetadata, error) {
	indexMap := make(map[tableKey][]*metadatapb.IndexMetadata)
	types := pgtype.NewMap()

	rows, err := txn.Query(listIndexQuery(isAtLeastPG18))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		index := &metadatapb.IndexMetadata{Visible: true}
		var schemaName, tableName, indexMethod, indexDefinition string
		var isUnique, isPrimary, isConstraint bool
		var keyExpressions []string
		var opclassNames []string
		var opclassDefaults []bool
		var indexOptions string // indoption as string (int2vector)
		var comment sql.NullString

		dest := []any{
			&schemaName,
			&tableName,
			&index.Name,
			&indexMethod,
			&isUnique,
			&isPrimary,
			&indexDefinition,
			types.SQLScanner(&keyExpressions),
			types.SQLScanner(&opclassNames),
			types.SQLScanner(&opclassDefaults),
			&isConstraint,
			&comment,
			&indexOptions, // scan indoption string
			&index.Deferrable,
			&index.InitiallyDeferred,
		}
		if isAtLeastPG18 {
			dest = append(dest, &index.WithoutOverlaps)
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}

		// Set index properties from query results
		index.Type = indexMethod
		index.Unique = isUnique
		index.Primary = isPrimary
		index.IsConstraint = isConstraint
		index.Expressions = []string(keyExpressions)
		index.OpclassNames = opclassNames
		index.OpclassDefaults = opclassDefaults

		// Parse sort order information from indoption string
		keyCount := len(keyExpressions)
		if keyCount > 0 {
			index.Descending, _ = parseIndexOptions(indexOptions, keyCount)
		}

		catalog.SetIndexClauses(index, indexDefinition)

		if comment.Valid {
			index.Comment = comment.String
		}

		// Handle index inheritance
		if parentKey, ok := indexInheritanceMap[indexKey{Schema: schemaName, Index: index.Name}]; ok && parentKey != nil {
			index.ParentIndexSchema = parentKey.Schema
			index.ParentIndexName = parentKey.Index
		}

		key := tableKey{Schema: schemaName, Table: tableName}
		indexMap[key] = append(indexMap[key], index)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return indexMap, nil
}

var listFunctionDependencyTablesQuery = `
select
	p.oid as function_oid,
	pt.typrelid as table_oid
from pg_proc p
	left join pg_depend d on p.oid = d.objid
	left join pg_type pt on d.refobjid = pt.oid
	left join pg_namespace n on p.pronamespace = n.oid` + fmt.Sprintf(`
where n.nspname not in (%s)
  AND n.nspname NOT LIKE 'pg_temp%%'
  AND n.nspname NOT LIKE 'pg_toast%%'
  AND p.prokind <> 'a'
  AND pt.typrelid IS NOT NULL
order by function_oid, table_oid
`, pganalysis.SystemSchemaWhereClause)

func getFunctionDependencyTables(txn *sql.Tx) (map[int][]int, error) {
	dependencyTableMap := make(map[int][]int)

	rows, err := txn.Query(listFunctionDependencyTablesQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var functionOid, tableOid int
		if err := rows.Scan(&functionOid, &tableOid); err != nil {
			return nil, err
		}
		dependencyTableMap[functionOid] = append(dependencyTableMap[functionOid], tableOid)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return dependencyTableMap, nil
}

// getListFunctionQuery builds the function query. A range type's CREATE makes
// the functions that build and merge its values, and their prosrc names an
// internal C function no CREATE FUNCTION replays, so the query leaves them out:
// the range type's own CREATE makes them again. PostgreSQL 14 added the
// multirange type beside the range type, whose functions depend on it.
func getListFunctionQuery(isAtLeastPG14 bool) string {
	multirange := ""
	if isAtLeastPG14 {
		multirange = "\n\t\t\tUNION SELECT rngmultitypid FROM pg_catalog.pg_range WHERE rngmultitypid <> 0"
	}
	return fmt.Sprintf(`
select p.oid, n.nspname as function_schema,
	p.proname as function_name,
	pg_catalog.pg_get_function_identity_arguments(p.oid) as arguments,
	case when l.lanname = 'internal' then p.prosrc
			else pg_get_functiondef(p.oid)
			end as definition,
	pg_catalog.obj_description(p.oid) as comment
from pg_proc p
left join pg_namespace n on p.pronamespace = n.oid
left join pg_language l on p.prolang = l.oid
left join pg_type t on t.oid = p.prorettype
where n.nspname not in (%s)
  AND n.nspname NOT LIKE 'pg_temp%%'
  AND n.nspname NOT LIKE 'pg_toast%%'
  AND p.prokind <> 'a'
  AND p.oid NOT IN (
	SELECT d.objid
	FROM pg_catalog.pg_depend d
	WHERE d.classid = 'pg_proc'::regclass
		AND d.refclassid = 'pg_type'::regclass
		AND d.deptype = 'i'
		AND d.refobjid IN (
			SELECT rngtypid FROM pg_catalog.pg_range%s
		)
  )
order by function_schema, function_name, arguments;`, pganalysis.SystemSchemaWhereClause, multirange)
}

// getFunctions gets all functions of a database.
func getFunctions(
	txn *sql.Tx,
	isAtLeastPG14 bool,
	functionDependencyTables map[int][]int,
	tableOidMap map[int]*tableKeyWithColumns,
	viewOidMap, materializedViewOidMap map[int]*tableKey,
	extensionDepend map[int]bool,
) (map[string][]*metadatapb.FunctionMetadata, error) {
	functionMap := make(map[string][]*metadatapb.FunctionMetadata)

	rows, err := txn.Query(getListFunctionQuery(isAtLeastPG14))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		function := &metadatapb.FunctionMetadata{}
		var oid int
		var schemaName, arguments string
		var comment sql.NullString
		if err := rows.Scan(&oid, &schemaName, &function.Name, &arguments, &function.Definition, &comment); err != nil {
			return nil, err
		}
		// Skip internal functions.
		if pganalysis.IsSystemFunction(function.Name, function.Definition) {
			continue
		}
		if extensionDepend[oid] {
			function.SkipDump = true
		}
		if comment.Valid {
			function.Comment = comment.String
		}

		function.Signature = fmt.Sprintf("%s(%s)", function.Name, arguments)
		for _, tableOid := range functionDependencyTables[oid] {
			if table, ok := tableOidMap[tableOid]; ok {
				function.DependencyTables = append(function.DependencyTables, &metadatapb.DependencyTable{
					Schema: table.Schema,
					Table:  table.Table,
				})
			} else if view, ok := viewOidMap[tableOid]; ok {
				function.DependencyTables = append(function.DependencyTables, &metadatapb.DependencyTable{
					Schema: view.Schema,
					Table:  view.Table,
				})
			} else if matview, ok := materializedViewOidMap[tableOid]; ok {
				function.DependencyTables = append(function.DependencyTables, &metadatapb.DependencyTable{
					Schema: matview.Schema,
					Table:  matview.Table,
				})
			}
		}

		functionMap[schemaName] = append(functionMap[schemaName], function)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return functionMap, nil
}

// isAtLeastMajorVersion reports whether version, such as 17.0.12, is of
// major or later. An unreadable version counts as new enough.
func isAtLeastMajorVersion(version string, major int) bool {
	v, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(version), "v"), ".")
	n, err := strconv.Atoi(v)
	if err != nil {
		return true
	}
	return n >= major
}

func convertYesNo(s string) (bool, error) {
	switch s {
	case "YES", "Y", "1":
		return true, nil
	case "NO", "N", "0":
		return false, nil
	default:
		return false, fmt.Errorf("unrecognized is_nullable %q", s)
	}
}

type tableKey struct {
	Schema string
	Table  string
}

type tableKeyWithColumns struct {
	Schema  string
	Table   string
	Columns []*metadatapb.ColumnMetadata
}

type indexKey struct {
	Schema string
	Index  string
}
