package driver

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"

	"github.com/blang/semver/v4"
	metadatapb "github.com/bytebase/omni/metadata"
	crparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"

	crrawanalysis "github.com/bytebase/omni/cockroachdb/analysis"
	"github.com/bytebase/omni/driver"
)

type tableKey struct {
	Schema string
	Table  string
}

type columnKey struct {
	tableKey
	column string
}

// calledSequences returns the sequences, as schema\x00name unquoted, that the
// nextval, currval and setval calls of an expression name.
func calledSequences(expr string) []string {
	parsed, err := crparser.ParseExpr(expr)
	if err != nil {
		return nil
	}
	return calledSequencesIn(parsed)
}

// calledSequencesIn is calledSequences on a parsed expression.
func calledSequencesIn(expr tree.Expr) []string {
	var names []string
	_, _ = tree.WalkExpr(sequenceVisitor(func(name string) { names = append(names, name) }), expr)
	return names
}

type sequenceVisitor func(name string)

func (v sequenceVisitor) VisitPre(expr tree.Expr) (bool, tree.Expr) {
	call, ok := expr.(*tree.FuncExpr)
	if !ok || len(call.Exprs) == 0 {
		return true, expr
	}
	function, ok := call.Func.FunctionReference.(*tree.UnresolvedName)
	if !ok || function.NumParts != 1 || function.Parts[0] != "nextval" && function.Parts[0] != "currval" && function.Parts[0] != "setval" {
		return true, expr
	}
	arg := call.Exprs[0]
	for {
		switch a := arg.(type) {
		case *tree.ParenExpr:
			arg = a.Expr
			continue
		case *tree.CastExpr:
			arg = a.Expr
			continue
		case *tree.AnnotateTypeExpr:
			arg = a.Expr
			continue
		}
		break
	}
	if literal, ok := arg.(*tree.StrVal); ok {
		if name, err := crparser.ParseQualifiedTableName(literal.RawString()); err == nil {
			schema := "public"
			if name.ExplicitSchema {
				schema = string(name.SchemaName)
			}
			v(schema + "\x00" + string(name.ObjectName))
		}
	}
	return true, expr
}

func (sequenceVisitor) VisitPost(expr tree.Expr) tree.Expr { return expr }

// SyncInstance reads the server version, its databases other than the
// system ones, and its roles.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	version, err := d.getVersion(ctx)
	if err != nil {
		return nil, err
	}

	instanceRoles, err := d.getInstanceRoles(ctx)
	if err != nil {
		return nil, err
	}

	databases, err := d.getDatabases(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get databases: %w", err)
	}

	var filteredDatabases []*metadatapb.DatabaseSchemaMetadata
	for _, database := range databases {
		if crrawanalysis.IsSystemDatabase(database.Name) {
			continue
		}
		filteredDatabases = append(filteredDatabases, database)
	}

	return &driver.Instance{
		Version:   version,
		Databases: filteredDatabases,
		Roles:     instanceRoles,
	}, nil
}

// SyncDatabase reads the schema of the database the driver is connected to.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	// The recorded version can be empty, or older than the server since an
	// upgrade, and the version chooses the queries: the server's own comes first.
	version, err := d.getVersion(ctx)
	if err != nil {
		if d.engineVersion == "" {
			return nil, err
		}
		version = d.engineVersion
	}
	return d.syncDatabase(ctx, version)
}

func (d *Driver) syncDatabase(ctx context.Context, version string) (*metadatapb.DatabaseSchemaMetadata, error) {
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
	if err := d.db.QueryRowContext(ctx, "SHOW search_path").Scan(&databaseMetadata.SearchPath); err != nil {
		return nil, fmt.Errorf("failed to get search path for database %q: %w", d.databaseName, err)
	}
	isAtLeastPG10 := isAtLeastPG10(version)

	txn, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer txn.Rollback()

	blocked, err := internalsBlocked(txn, version)
	if err != nil {
		return nil, fmt.Errorf("failed to read whether the server allows crdb_internal: %w", err)
	}
	schemas, schemaComments, err := getSchemas(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get schemas from database %q: %w", d.databaseName, err)
	}
	columnMap, identityDefaults, err := getTableColumns(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get columns from database %q: %w", d.databaseName, err)
	}
	indexMap, err := getIndexes(txn, blocked)
	if err != nil {
		return nil, fmt.Errorf("failed to get indexes from database %q: %w", d.databaseName, err)
	}
	uniqueMap, err := getUniqueConstraints(txn, indexMap)
	if err != nil {
		return nil, fmt.Errorf("failed to get unique constraints from database %q: %w", d.databaseName, err)
	}
	clauses, err := getCreateClauses(txn, blocked, columnMap, indexMap, uniqueMap)
	if err != nil {
		return nil, fmt.Errorf("failed to get what only CREATE statements state from database %q: %w", d.databaseName, err)
	}
	checksMap, err := getChecks(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get check constraints from database %q: %w", d.databaseName, err)
	}
	tableMap, externalTableMap, err := getTables(txn, isAtLeastPG10, columnMap, indexMap, checksMap)
	if err != nil {
		return nil, fmt.Errorf("failed to get tables from database %q: %w", d.databaseName, err)
	}
	policyMap, err := getPolicies(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get row-level security policies from database %q: %w", d.databaseName, err)
	}
	var tablePartitionMap map[tableKey][]*metadatapb.TablePartitionMetadata
	if isAtLeastPG10 {
		tablePartitionMap, err = getTablePartitions(txn)
		if err != nil {
			return nil, fmt.Errorf("failed to get table partitions from database %q: %w", d.databaseName, err)
		}
	}
	viewMap, err := getViews(txn, columnMap)
	if err != nil {
		return nil, fmt.Errorf("failed to get views from database %q: %w", d.databaseName, err)
	}
	materializedViewMap, err := getMaterializedViews(txn, indexMap, columnMap)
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
	functionMap, err := getFunctions(txn, blocked)
	if err != nil {
		return nil, fmt.Errorf("failed to get functions from database %q: %w", d.databaseName, err)
	}
	// A database with no trigger function has no trigger and sends no query.
	var triggerMap map[tableKey][]*metadatapb.TriggerMetadata
	if hasTriggerFunction(functionMap) {
		if releaseAtLeast(version, 26, 2) {
			triggerMap, err = getCatalogTriggers(txn)
		} else {
			triggerMap, err = getTriggers(txn, blocked)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to get triggers from database %q: %w", d.databaseName, err)
		}
	}
	statesIdentityOwner := releaseAtLeast(version, 25, 4)
	sequenceMap, err := getSequences(txn, statesIdentityOwner, clauses.sequences)
	if err != nil {
		return nil, fmt.Errorf("failed to get sequences from database %q: %w", d.databaseName, err)
	}
	// Another sequence OWNED BY an identity column is no identity's, and the
	// metadata cannot tell it from the identity's, so it is synced unowned;
	// CockroachDB's SHOW CREATE ALL TABLES leaves its OWNED BY out too. A
	// release that states the identity's own has getSequences leave it out.
	if !statesIdentityOwner {
		for schemaName, sequences := range sequenceMap {
			for _, sequence := range sequences {
				columnDefault, ok := identityDefaults[columnKey{tableKey{Schema: schemaName, Table: sequence.OwnerTable}, sequence.OwnerColumn}]
				if ok && !slices.Contains(calledSequences(columnDefault), schemaName+"\x00"+sequence.Name) {
					sequence.OwnerTable, sequence.OwnerColumn = "", ""
				}
			}
		}
	}
	enumMap, err := getEnumTypes(txn, blocked)
	if err != nil {
		return nil, fmt.Errorf("failed to get enum types from database %q: %w", d.databaseName, err)
	}
	compositeMap, err := getCompositeTypes(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get composite types from database %q: %w", d.databaseName, err)
	}

	extensions, err := getExtensions(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get extensions from database %q: %w", d.databaseName, err)
	}

	if err := txn.Commit(); err != nil {
		return nil, err
	}

	for _, schemaName := range schemas {
		tables := tableMap[schemaName]
		for _, table := range tables {
			key := tableKey{Schema: schemaName, Table: table.Name}
			table.ColumnFamilies = clauses.families[key]
			table.Locality = clauses.localities[key]
			table.PartitionAllBy = clauses.partitionAllBy[key]
			table.UniqueConstraints = uniqueMap[key]
			table.Policies = policyMap[key]
			table.Triggers = triggerMap[key]
			if isAtLeastPG10 {
				table.Partitions = warpTablePartitions(tablePartitionMap, schemaName, table.Name)
			}
		}
		for _, view := range viewMap[schemaName] {
			view.DependencyColumns = viewDependencies[tableKey{Schema: schemaName, Table: view.Name}]
		}
		for _, matview := range materializedViewMap[schemaName] {
			matview.DependencyColumns = viewDependencies[tableKey{Schema: schemaName, Table: matview.Name}]
		}
		databaseMetadata.Schemas = append(databaseMetadata.Schemas, &metadatapb.SchemaMetadata{
			Name:              schemaName,
			Comment:           schemaComments[schemaName],
			Tables:            tables,
			ExternalTables:    externalTableMap[schemaName],
			Views:             viewMap[schemaName],
			Functions:         functionMap[schemaName],
			Sequences:         sequenceMap[schemaName],
			MaterializedViews: materializedViewMap[schemaName],
			EnumTypes:         enumMap[schemaName],
			CompositeTypes:    compositeMap[schemaName],
		})
	}
	databaseMetadata.Extensions = extensions

	return databaseMetadata, err
}

func warpTablePartitions(m map[tableKey][]*metadatapb.TablePartitionMetadata, schemaName, tableName string) []*metadatapb.TablePartitionMetadata {
	key := tableKey{Schema: schemaName, Table: tableName}
	if partitions, exists := m[key]; exists {
		defer delete(m, key)
		for _, partition := range partitions {
			partition.Subpartitions = warpTablePartitions(m, schemaName, partition.Name)
		}
		return partitions
	}
	return []*metadatapb.TablePartitionMetadata{}
}

var listForeignKeyQuery = `
SELECT
	n.nspname AS fk_schema,
	fk_cls.relname AS fk_table,
	conname AS fk_name,
	ref_nsp.nspname AS fk_ref_schema,
	ref_cls.relname AS fk_ref_table,
	confdeltype AS delete_option,
	confupdtype AS update_option,
	confmatchtype AS match_option,
	pg_get_constraintdef(c.oid) AS fk_def,
	NOT c.convalidated AS not_validated,
	obj_description(c.oid, 'pg_constraint') AS fk_comment
FROM
	pg_constraint c
	JOIN pg_namespace n ON n.oid = c.connamespace
	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace` + fmt.Sprintf(`
WHERE
	n.nspname NOT IN(%s)
	AND c.contype = 'f'
ORDER BY fk_schema, fk_table, fk_name;`, crrawanalysis.SystemSchemaWhereClause)

func getForeignKeys(txn *sql.Tx) (map[tableKey][]*metadatapb.ForeignKeyMetadata, error) {
	foreignKeysMap := make(map[tableKey][]*metadatapb.ForeignKeyMetadata)
	rows, err := txn.Query(listForeignKeyQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var fkMetadata metadatapb.ForeignKeyMetadata
		var fkSchema, fkTable, fkDefinition string
		var comment sql.NullString
		if err := rows.Scan(
			&fkSchema,
			&fkTable,
			&fkMetadata.Name,
			&fkMetadata.ReferencedSchema,
			&fkMetadata.ReferencedTable,
			&fkMetadata.OnDelete,
			&fkMetadata.OnUpdate,
			&fkMetadata.MatchType,
			&fkDefinition,
			&fkMetadata.NotValidated,
			&comment,
		); err != nil {
			return nil, err
		}

		fkMetadata.OnDelete = convertForeignKeyActionCode(fkMetadata.OnDelete)
		fkMetadata.OnUpdate = convertForeignKeyActionCode(fkMetadata.OnUpdate)
		fkMetadata.MatchType = convertForeignKeyMatchType(fkMetadata.MatchType)
		fkMetadata.Comment = comment.String

		if fkMetadata.Columns, fkMetadata.ReferencedColumns, err = getForeignKeyColumnsAndReferencedColumns(fkDefinition); err != nil {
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

func getForeignKeyColumnsAndReferencedColumns(definition string) ([]string, []string, error) {
	keyIndex := keywordOutsideQuotes(definition, "FOREIGN KEY", 0)
	if keyIndex < 0 {
		return nil, nil, fmt.Errorf("invalid foreign key definition: %q", definition)
	}
	columns, next, ok := parenthesized(definition, keyIndex+len("FOREIGN KEY"))
	if !ok {
		return nil, nil, fmt.Errorf("invalid foreign key definition: %q", definition)
	}
	referencesIndex := keywordOutsideQuotes(definition, "REFERENCES", next)
	if referencesIndex < 0 {
		return nil, nil, fmt.Errorf("invalid foreign key definition: %q", definition)
	}
	referencedColumns, _, ok := parenthesized(definition, referencesIndex+len("REFERENCES"))
	if !ok {
		return nil, nil, fmt.Errorf("invalid foreign key definition: %q", definition)
	}
	columnList, err := getColumnList(columns)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid foreign key definition %q: %w", definition, err)
	}
	referencedColumnList, err := getColumnList(referencedColumns)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid foreign key definition %q: %w", definition, err)
	}
	return columnList, referencedColumnList, nil
}

// keywordOutsideQuotes finds keyword in s at or after start, skipping quoted
// identifiers so a name such as "references" is not mistaken for the keyword.
func keywordOutsideQuotes(s, keyword string, start int) int {
	for i := start; i+len(keyword) <= len(s); i++ {
		if s[i] == '"' {
			i++
			for i < len(s) {
				if s[i] == '"' {
					if i+1 < len(s) && s[i+1] == '"' {
						i++
					} else {
						break
					}
				}
				i++
			}
			continue
		}
		if strings.EqualFold(s[i:i+len(keyword)], keyword) {
			return i
		}
	}
	return -1
}

// parenthesized returns the text inside the first parenthesis at or after
// start, honoring quoted identifiers so a parenthesis inside a name does not
// close the list, and the offset just past the closing parenthesis.
func parenthesized(s string, start int) (string, int, bool) {
	i := start
	for i < len(s) && s[i] != '(' {
		if s[i] == '"' {
			i++
			for i < len(s) {
				if s[i] == '"' {
					if i+1 < len(s) && s[i+1] == '"' {
						i += 2
						continue
					}
					break
				}
				i++
			}
		}
		i++
	}
	if i >= len(s) {
		return "", start, false
	}
	begin := i + 1
	depth := 1
	i = begin
	for i < len(s) {
		switch s[i] {
		case '"':
			i++
			for i < len(s) {
				if s[i] == '"' {
					if i+1 < len(s) && s[i+1] == '"' {
						i += 2
						continue
					}
					break
				}
				i++
			}
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[begin:i], i + 1, true
			}
		}
		i++
	}
	return "", start, false
}

func getColumnList(definition string) ([]string, error) {
	var result []string
	for i := 0; i < len(definition); {
		for i < len(definition) && (definition[i] == ',' || definition[i] == ' ' || definition[i] == '\t' || definition[i] == '\n' || definition[i] == '\r') {
			i++
		}
		if i >= len(definition) {
			break
		}
		if definition[i] == '"' {
			i++
			var name strings.Builder
			for i < len(definition) {
				if definition[i] != '"' {
					name.WriteByte(definition[i])
					i++
					continue
				}
				if i+1 < len(definition) && definition[i+1] == '"' {
					name.WriteByte('"')
					i += 2
					continue
				}
				i++
				break
			}
			result = append(result, name.String())
			continue
		}
		start := i
		for i < len(definition) && definition[i] != ',' {
			i++
		}
		result = append(result, strings.TrimSpace(definition[start:i]))
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("invalid column list definition: %q", definition)
	}
	return result, nil
}

var listSchemaQuery = fmt.Sprintf(`
SELECT nspname, obj_description(oid, 'pg_namespace')
FROM pg_catalog.pg_namespace
WHERE nspname NOT IN (%s)
ORDER BY nspname;
`, crrawanalysis.SystemSchemaWhereClause)

// getSchemas returns the database's schemas and their comments.
func getSchemas(txn *sql.Tx) ([]string, map[string]string, error) {
	rows, err := txn.Query(listSchemaQuery)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var schemaNames []string
	comments := make(map[string]string)
	for rows.Next() {
		var schemaName string
		var comment sql.NullString
		if err := rows.Scan(&schemaName, &comment); err != nil {
			return nil, nil, err
		}
		if crrawanalysis.IsSystemSchema(schemaName) {
			continue
		}
		schemaNames = append(schemaNames, schemaName)
		comments[schemaName] = comment.String
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return schemaNames, comments, nil
}

func getListForeignTableQuery() string {
	return `SELECT
		foreign_table.foreign_table_schema,
		foreign_table.foreign_table_name,
		foreign_table.foreign_server_catalog,
		foreign_table.foreign_server_name
	FROM information_schema.foreign_tables AS foreign_table
	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;`
}

func getListTableQuery(isAtLeastPG10 bool) string {
	relisPartition := ""
	if isAtLeastPG10 {
		relisPartition = " AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)"
	}
	// CockroachDB does not support pg_table_size and pg_indexes_size now.
	return `
	SELECT tbl.schemaname, tbl.tablename,
		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
		obj_description(pc.oid, 'pg_class') AS comment,
		array_to_string(pc.reloptions, ', ') AS options,
		COALESCE(pc.relrowsecurity, false) AS row_security,
		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
	FROM pg_catalog.pg_tables tbl
	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')` + fmt.Sprintf(`
	WHERE tbl.schemaname NOT IN (%s)%s
	ORDER BY tbl.schemaname, tbl.tablename;`, crrawanalysis.SystemSchemaWhereClause, relisPartition)
}

// getTables gets all tables of a database.
func getTables(txn *sql.Tx, isAtLeastPG10 bool, columnMap map[tableKey][]*metadatapb.ColumnMetadata, indexMap map[tableKey][]*metadatapb.IndexMetadata, checksMap map[tableKey][]*metadatapb.CheckConstraintMetadata) (map[string][]*metadatapb.TableMetadata, map[string][]*metadatapb.ExternalTableMetadata, error) {
	foreignKeysMap, err := getForeignKeys(txn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get foreign keys: %w", err)
	}
	foreignTablesMap, err := getForeignTables(txn, columnMap)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get foreign tables: %w", err)
	}

	tableMap := make(map[string][]*metadatapb.TableMetadata)
	query := getListTableQuery(isAtLeastPG10)
	rows, err := txn.Query(query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	for rows.Next() {
		table := &metadatapb.TableMetadata{}
		var schemaName string
		var comment, options sql.NullString
		if err := rows.Scan(&schemaName, &table.Name, &table.RowCount, &comment, &options, &table.RowLevelSecurity, &table.ForceRowLevelSecurity); err != nil {
			return nil, nil, err
		}
		// The storage parameters, row-level TTL among them, as CREATE
		// TABLE's WITH lists them.
		table.CreateOptions = options.String
		if comment.Valid {
			table.Comment = comment.String
		}
		key := tableKey{Schema: schemaName, Table: table.Name}
		table.Columns = columnMap[key]
		table.Indexes = indexMap[key]
		table.ForeignKeys = foreignKeysMap[key]
		table.CheckConstraints = checksMap[key]

		tableMap[schemaName] = append(tableMap[schemaName], table)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return tableMap, foreignTablesMap, nil
}

func getForeignTables(txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata) (map[string][]*metadatapb.ExternalTableMetadata, error) {
	query := getListForeignTableQuery()
	rows, err := txn.Query(query)
	if err != nil {
		// Experimental feature, log error and return.
		slog.Error("failed to query foreign table", "error", err)
		return nil, nil
	}
	defer rows.Close()

	foreignTablesMap := make(map[string][]*metadatapb.ExternalTableMetadata)

	for rows.Next() {
		var schemaName, tableName, foreignServerCatalog, foreignServerName string
		if err := rows.Scan(&schemaName, &tableName, &foreignServerCatalog, &foreignServerName); err != nil {
			slog.Error("failed to scan foreign table", "error", err)
			return nil, nil
		}
		externalTable := &metadatapb.ExternalTableMetadata{
			Name:                 tableName,
			ExternalServerName:   foreignServerName,
			ExternalDatabaseName: foreignServerCatalog,
		}
		key := tableKey{Schema: schemaName, Table: externalTable.Name}
		externalTable.Columns = columnMap[key]

		foreignTablesMap[schemaName] = append(foreignTablesMap[schemaName], externalTable)
	}

	if err := rows.Err(); err != nil {
		slog.Error("failed to scan foreign table", "error", err)
		return nil, nil
	}

	return foreignTablesMap, nil
}

var listTablePartitionQuery = `
SELECT
	n.nspname AS schema_name,
	c.relname AS table_name,
	i2.nspname AS inh_schema_name,
	i2.relname AS inh_table_name,
	i2.partstrat AS partition_type,
	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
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
ORDER BY c.oid;`, crrawanalysis.SystemSchemaWhereClause)

func getTablePartitions(txn *sql.Tx) (map[tableKey][]*metadatapb.TablePartitionMetadata, error) {
	result := make(map[tableKey][]*metadatapb.TablePartitionMetadata)
	rows, err := txn.Query(listTablePartitionQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var schemaName, tableName, inhSchemaName, inhTableName, partitionType, relPartBound string
		if err := rows.Scan(&schemaName, &tableName, &inhSchemaName, &inhTableName, &partitionType, &relPartBound); err != nil {
			return nil, err
		}
		key := tableKey{Schema: inhSchemaName, Table: inhTableName}
		metadata := &metadatapb.TablePartitionMetadata{
			Name:       tableName,
			Expression: relPartBound,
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
		result[key] = append(result[key], metadata)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

var listColumnQuery = `
SELECT
	cols.table_schema,
	cols.table_name,
	cols.column_name,
	cols.data_type,
	cols.character_maximum_length,
	cols.numeric_precision,
	cols.numeric_scale,
	cols.ordinal_position,
	cols.column_default,
	cols.is_nullable,
	cols.collation_name,
	cols.udt_schema,
	cols.udt_name,
	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
	cols.is_hidden,
	cols.generation_expression,
	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
FROM INFORMATION_SCHEMA.COLUMNS AS cols
LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')` + fmt.Sprintf(`
WHERE cols.table_schema NOT IN (%s)
ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;`, crrawanalysis.SystemSchemaWhereClause)

// getTableColumns gets the columns of a table.
func getTableColumns(txn *sql.Tx) (map[tableKey][]*metadatapb.ColumnMetadata, map[columnKey]string, error) {
	columnsMap := make(map[tableKey][]*metadatapb.ColumnMetadata)
	identityDefaults := make(map[columnKey]string)
	rows, err := txn.Query(listColumnQuery)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		column := &metadatapb.ColumnMetadata{}
		var schemaName, tableName, nullable string
		var characterMaxLength, defaultStr, collation, udtSchema, udtName, comment sql.NullString
		var numericPrecision, numericScale sql.NullInt64
		var hidden string
		var generation, generated, identity sql.NullString
		if err := rows.Scan(&schemaName, &tableName, &column.Name, &column.Type, &characterMaxLength, &numericPrecision, &numericScale, &column.Position, &defaultStr, &nullable, &collation, &udtSchema, &udtName, &comment, &hidden, &generation, &generated, &identity); err != nil {
			return nil, nil, err
		}
		// A computed column states its expression apart from its default;
		// pg_attribute.attgenerated tells a stored one ('s') from a virtual
		// one ('v').
		if generation.String != "" {
			column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_STORED, Expression: generation.String}
			if generated.String == "v" {
				column.Generation.Type = metadatapb.GenerationMetadata_TYPE_VIRTUAL
			}
		}
		// A hidden column, such as the rowid CockroachDB adds to a table with
		// no primary key, is one * leaves out.
		column.IsInvisible = hidden == "YES"
		// An identity column states its sequence's nextval as its default;
		// the identity, with its owned sequence, stands for it.
		switch identity.String {
		case "a", "d":
			column.IdentityGeneration = metadatapb.ColumnMetadata_BY_DEFAULT
			if identity.String == "a" {
				column.IdentityGeneration = metadatapb.ColumnMetadata_ALWAYS
			}
			identityDefaults[columnKey{tableKey{Schema: schemaName, Table: tableName}, column.Name}] = defaultStr.String
		default:
			if defaultStr.Valid {
				column.Default = defaultStr.String
			}
		}
		isNullBool, err := convertYesNo(nullable)
		if err != nil {
			return nil, nil, err
		}
		column.Nullable = isNullBool
		switch column.Type {
		case "USER-DEFINED":
			column.Type = fmt.Sprintf("%s.%s", udtSchema.String, udtName.String)
		case "ARRAY":
			column.Type = udtName.String
		case "character", "character varying", "bit", "bit varying":
			if characterMaxLength.Valid {
				// For character varying(n), the character maximum length is n.
				// For character without length specifier, key character_maximum_length is null,
				// we don't need to append the length.
				// https://www.postgresql.org/docs/current/infoschema-columns.html.
				column.Type = fmt.Sprintf("%s(%s)", column.Type, characterMaxLength.String)
			}
		case "numeric", "decimal":
			if numericPrecision.Valid {
				if numericScale.Valid && numericScale.Int64 != 0 {
					column.Type = fmt.Sprintf("%s(%d,%d)", column.Type, numericPrecision.Int64, numericScale.Int64)
				} else {
					column.Type = fmt.Sprintf("%s(%d)", column.Type, numericPrecision.Int64)
				}
			}
		default:
			// Keep the type as is
		}
		column.Collation = collation.String
		column.Comment = comment.String

		key := tableKey{Schema: schemaName, Table: tableName}
		columnsMap[key] = append(columnsMap[key], column)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return columnsMap, identityDefaults, nil
}

// ownCreateStatements is crdb_internal.create_statements for the database's own
// tables and sequences. Reading the table itself has the server write the
// statements of its 300 or more virtual tables too, about half a second
// whatever the database holds; a lookup by descriptor_id writes only the ones
// asked for. The ids come from pg_class because crdb_internal.tables leaves out
// the tables the login has no privilege on.
var ownCreateStatements = fmt.Sprintf(`(
	SELECT c.oid::INT8 AS id
	FROM pg_catalog.pg_class c
	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN (%s)
) own
INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id`, crrawanalysis.SystemSchemaWhereClause)

// listCreateClausesQuery reads the CREATE TABLE of each table, and the CREATE
// SEQUENCE of each sequence that may be cached or VIRTUAL. create_nofks leaves out
// foreign keys, whose ON UPDATE is an action.
var listCreateClausesQuery = `
SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
FROM ` + ownCreateStatements + `
WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
ORDER BY schema_name, descriptor_name;`

// getCreatedRelations reads the CREATE statements from crdb_internal.
func getCreatedRelations(txn *sql.Tx) ([]statedRelation, error) {
	rows, err := txn.Query(listCreateClausesQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var relations []statedRelation
	for rows.Next() {
		var relation statedRelation
		var kind string
		if err := rows.Scan(&relation.key.Schema, &relation.key.Table, &kind, &relation.statement); err != nil {
			return nil, err
		}
		relation.sequence = kind == "sequence"
		relations = append(relations, relation)
	}
	return relations, rows.Err()
}

// createClauses is what the CREATE statements state and no catalog table does.
type createClauses struct {
	families map[tableKey][]*metadatapb.ColumnFamilyMetadata
	// localities holds each table's LOCALITY, but for the default.
	localities map[tableKey]string
	// partitionAllBy holds the PARTITION ALL BY of each table with one.
	partitionAllBy map[tableKey]string
	sequences      map[tableKey]sequenceOptions
}

// sequenceOptions are the options of a sequence its catalog row leaves out.
type sequenceOptions struct {
	cache, nodeCache string
	virtual          bool
}

// getCreateClauses reads what no catalog table states. It sets each column's
// ON UPDATE expression and the modifiers of its type, and each index's storage
// parameters and partitions, from its table's CREATE TABLE, and returns the
// rest. uniques holds the unique constraints no index backs.
func getCreateClauses(txn *sql.Tx, blocked bool, columnMap map[tableKey][]*metadatapb.ColumnMetadata, indexMap map[tableKey][]*metadatapb.IndexMetadata, uniques map[tableKey][]*metadatapb.UniqueConstraintMetadata) (*createClauses, error) {
	getRelations := getCreatedRelations
	if blocked {
		getRelations = getShownRelations
	}
	relations, err := getRelations(txn)
	if err != nil {
		return nil, err
	}
	clauses := &createClauses{
		families:       make(map[tableKey][]*metadatapb.ColumnFamilyMetadata),
		localities:     make(map[tableKey]string),
		partitionAllBy: make(map[tableKey]string),
		sequences:      make(map[tableKey]sequenceOptions),
	}
	for _, relation := range relations {
		key := relation.key
		if relation.sequence {
			if options := statedSequenceOptions(relation.statement); options != (sequenceOptions{}) {
				clauses.sequences[key] = options
			}
			continue
		}
		statement, empty := withoutEmptyFamily(quoteUniqueColumns(relation.statement, uniques[key]))
		stmts, err := crparser.Parse(statement)
		if err != nil {
			// A server newer than the parser may state a clause it does not
			// know. The catalogs have the table but for what is read here, so
			// it is synced as they state it, unless that would lose a clause
			// a migration then drops.
			if !unsyncedClause.MatchString(statement) {
				continue
			}
			return nil, fmt.Errorf("table %s.%s: %w", key.Schema, key.Table, err)
		}
		if empty != "" {
			clauses.families[key] = append(clauses.families[key], &metadatapb.ColumnFamilyMetadata{Name: empty})
		}
		for _, stmt := range stmts {
			create, ok := stmt.AST.(*tree.CreateTable)
			if !ok {
				continue
			}
			if locality := create.Locality; locality != nil {
				if text := tree.AsString(locality); text != defaultLocality {
					clauses.localities[key] = strings.TrimPrefix(text, "LOCALITY ")
				}
			}
			if create.PartitionByTable.ContainsPartitions() && create.PartitionByTable.All {
				clauses.partitionAllBy[key] = strings.TrimSpace(tree.AsString(create.PartitionByTable))
			}
			columns := make(map[string]*metadatapb.ColumnMetadata)
			for _, column := range columnMap[key] {
				columns[column.Name] = column
			}
			indexes := make(map[string]*metadatapb.IndexMetadata)
			for _, index := range indexMap[key] {
				indexes[index.Name] = index
			}
			for _, def := range create.Defs {
				switch d := def.(type) {
				case *tree.FamilyTableDef:
					family := &metadatapb.ColumnFamilyMetadata{Name: string(d.Name)}
					for _, column := range d.Columns {
						family.Columns = append(family.Columns, string(column))
					}
					clauses.families[key] = append(clauses.families[key], family)
				case *tree.ColumnTableDef:
					column := columns[string(d.Name)]
					if column == nil {
						continue
					}
					column.Type = statedType(column.Type, d.Type)
					if d.OnUpdateExpr.Expr != nil {
						column.OnUpdate = tree.AsString(d.OnUpdateExpr.Expr)
					}
				case *tree.IndexTableDef:
					if err := completeIndex(indexes[string(d.Name)], d.StorageParams, d.PartitionByIndex); err != nil {
						return nil, err
					}
				case *tree.UniqueConstraintTableDef:
					partition := d.PartitionByIndex
					if d.PrimaryKey && create.PartitionByTable.ContainsPartitions() && !create.PartitionByTable.All {
						// A table's partitions are its primary key's.
						partition = &tree.PartitionByIndex{PartitionBy: create.PartitionByTable.PartitionBy}
					}
					if err := completeIndex(indexes[string(d.Name)], d.StorageParams, partition); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return clauses, nil
}

// defaultLocality is the locality a table of a multi-region database has when
// it states none. It is synced as none, so the table's definition reads in a
// database without regions too.
const defaultLocality = "LOCALITY REGIONAL BY TABLE IN PRIMARY REGION"

// unsyncedClause matches the clauses of a CREATE TABLE that no catalog table
// states and a migration would drop. The server quotes a region's name that
// begins with a capital, so an unquoted P is the primary region's.
var unsyncedClause = regexp.MustCompile(`ON UPDATE|FAMILY|PARTITION|LOCALITY (?:GLOBAL|REGIONAL BY ROW|REGIONAL BY TABLE IN [^P])`)

// statedType returns a column's type as its CREATE TABLE states it where the
// catalogs leave out a modifier: the precision of a time, timestamp or
// interval, the length of a collated string, the dimensions of a vector, and
// any modifier of an array's element, or the schema of a user-defined type an
// array holds. Any other type stays as the catalogs spell it.
func statedType(catalogType string, ref tree.ResolvableTypeReference) string {
	if array, ok := ref.(*tree.ArrayTypeReference); ok {
		if element, ok := array.ElementType.(*tree.UnresolvedObjectName); ok && element.HasExplicitSchema() {
			return element.Schema() + "." + element.Object() + "[]"
		}
	}
	stated, ok := tree.GetStaticallyKnownType(ref)
	if !ok {
		return catalogType
	}
	// A collation is a field of its own.
	text, _, _ := strings.Cut(stated.SQLString(), " COLLATE ")
	if !typeModifiers.MatchString(text) || typeModifiers.MatchString(catalogType) {
		return catalogType
	}
	return text
}

// typeModifiers matches what follows a type's name to narrow it: (10,2), or an
// interval's fields.
var typeModifiers = regexp.MustCompile(`\([^)]*\)|^INTERVAL (?:YEAR|MONTH|DAY|HOUR|MINUTE|SECOND)\b.*`)

// completeIndex adds the storage parameters and partitions its table states to
// an index's definition, which the catalogs state without them.
func completeIndex(index *metadatapb.IndexMetadata, params tree.StorageParams, partition *tree.PartitionByIndex) error {
	if index == nil || len(params) == 0 && !partition.ContainsPartitions() {
		return nil
	}
	stmt, err := crparser.ParseOne(index.Definition)
	if err != nil {
		return fmt.Errorf("index %s: %w", index.Name, err)
	}
	create, ok := stmt.AST.(*tree.CreateIndex)
	if !ok {
		return fmt.Errorf("index %s: %s is not an index definition", index.Name, index.Definition)
	}
	if len(create.StorageParams) > 0 && !partition.ContainsPartitions() {
		// The catalogs state a hash-sharded index's bucket_count.
		return nil
	}
	create.StorageParams = params
	create.PartitionByIndex = partition
	index.Definition = tree.AsString(create)
	return nil
}

// emptyFamily matches the clause SHOW CREATE states for a table's first
// family once it has lost its last column, which CockroachDB keeps but does not
// parse: FAMILY f0 (). Only the first family outlives its columns.
var emptyFamily = regexp.MustCompile(`,\n\tFAMILY ("(?:[^"]|"")*"|[^\s"(]+) \(\)`)

// withoutEmptyFamily returns a SHOW CREATE TABLE answer without its empty
// family's clause, and that family's name.
func withoutEmptyFamily(statement string) (string, string) {
	var match []int
	for _, m := range emptyFamily.FindAllStringSubmatchIndex(statement, -1) {
		if unquoted(statement, m[0]) {
			match = m
			break
		}
	}
	if match == nil {
		return statement, ""
	}
	name := statement[match[2]:match[3]]
	if unquoted, ok := strings.CutPrefix(name, `"`); ok {
		name = strings.ReplaceAll(strings.TrimSuffix(unquoted, `"`), `""`, `"`)
	}
	return statement[:match[0]] + statement[match[1]:], name
}

// unquoted reports whether offset end of sql lies outside a quoted identifier
// and a string literal, as SHOW CREATE writes them: 'x', e'x' with backslash
// escapes, and "x".
func unquoted(sql string, end int) bool {
	var quote byte
	escapes := false
	for i := 0; i < end; i++ {
		c := sql[i]
		switch {
		case quote == 0 && (c == '"' || c == '\''):
			quote = c
			escapes = c == '\'' && i > 0 && (sql[i-1] == 'e' || sql[i-1] == 'E')
		case quote != 0 && escapes && c == '\\':
			i++
		case c == quote:
			quote = 0
		}
	}
	return quote == 0
}

var listMaterializedViewQuery = `
SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
FROM pg_catalog.pg_matviews m
LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'` + fmt.Sprintf(`
WHERE m.schemaname NOT IN (%s)
ORDER BY m.schemaname, m.matviewname;`, crrawanalysis.SystemSchemaWhereClause)

func getMaterializedViews(txn *sql.Tx, indexMap map[tableKey][]*metadatapb.IndexMetadata, columnMap map[tableKey][]*metadatapb.ColumnMetadata) (map[string][]*metadatapb.MaterializedViewMetadata, error) {
	matviewMap := make(map[string][]*metadatapb.MaterializedViewMetadata)

	rows, err := txn.Query(listMaterializedViewQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		matview := &metadatapb.MaterializedViewMetadata{}
		var schemaName string
		var def, comment sql.NullString
		if err := rows.Scan(&schemaName, &matview.Name, &def, &comment); err != nil {
			return nil, err
		}
		// Return error on NULL view definition.
		if !def.Valid {
			return nil, fmt.Errorf("schema %q materialized view %q has empty definition; please check whether proper privileges have been granted to Bytebase", schemaName, matview.Name)
		}
		matview.Definition = def.String
		if comment.Valid {
			matview.Comment = comment.String
		}

		matview.Indexes = indexMap[tableKey{Schema: schemaName, Table: matview.Name}]
		// The output names, which pg_matviews.definition leaves out when
		// CREATE MATERIALIZED VIEW names them.
		matview.Columns = columnMap[tableKey{Schema: schemaName, Table: matview.Name}]
		matviewMap[schemaName] = append(matviewMap[schemaName], matview)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return matviewMap, nil
}

var listViewQuery = `
SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
FROM pg_catalog.pg_views v
LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'` + fmt.Sprintf(`
WHERE v.schemaname NOT IN (%s)
ORDER BY v.schemaname, v.viewname;`, crrawanalysis.SystemSchemaWhereClause)

// getViews gets all views of a database.
func getViews(txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata) (map[string][]*metadatapb.ViewMetadata, error) {
	viewMap := make(map[string][]*metadatapb.ViewMetadata)

	rows, err := txn.Query(listViewQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		view := &metadatapb.ViewMetadata{}
		var schemaName string
		var def, comment sql.NullString
		if err := rows.Scan(&schemaName, &view.Name, &def, &comment); err != nil {
			return nil, err
		}
		// Return error on NULL view definition.
		// https://github.com/bytebase/bytebase/issues/343
		if !def.Valid {
			return nil, fmt.Errorf("schema %q view %q has empty definition; please check whether proper privileges have been granted to Bytebase", schemaName, view.Name)
		}
		view.Definition = def.String
		if comment.Valid {
			view.Comment = comment.String
		}

		key := tableKey{Schema: schemaName, Table: view.Name}
		view.Columns = columnMap[key]

		viewMap[schemaName] = append(viewMap[schemaName], view)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return viewMap, nil
}

// listViewDependencyQuery reads the columns every view and materialized view
// depends on.
var listViewDependencyQuery = `
SELECT dependency_ns.nspname as view_schema,
	dependency_view.relname as view_name,
	source_ns.nspname as source_schema,
	source_table.relname as source_table,
	pg_attribute.attname as column_name
FROM pg_depend
	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
	JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
		AND pg_depend.refobjsubid = pg_attribute.attnum
	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
WHERE pg_attribute.attnum > 0
	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
	AND pg_rewrite.ev_type = '1'` + fmt.Sprintf(`
	AND dependency_ns.nspname NOT IN (%s)
ORDER BY 1,2,3,4,5;`, crrawanalysis.SystemSchemaWhereClause)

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

var listCheckConstraintQuery = `
SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
FROM pg_catalog.pg_constraint con
JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace` + fmt.Sprintf(`
WHERE con.contype = 'c'
	AND nsp.nspname NOT IN (%s)
ORDER BY nsp.nspname, rel.relname, con.conname;`, crrawanalysis.SystemSchemaWhereClause)

func getChecks(txn *sql.Tx) (map[tableKey][]*metadatapb.CheckConstraintMetadata, error) {
	checksMap := make(map[tableKey][]*metadatapb.CheckConstraintMetadata)
	rows, err := txn.Query(listCheckConstraintQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		check := &metadatapb.CheckConstraintMetadata{}
		var schemaName, tableName, definition string
		var validated bool
		var comment sql.NullString
		if err := rows.Scan(&schemaName, &tableName, &check.Name, &definition, &validated, &comment); err != nil {
			return nil, err
		}
		check.Expression = strings.TrimSuffix(strings.TrimPrefix(definition, "CHECK "), " NOT VALID")
		check.NotValidated = !validated
		if comment.Valid {
			check.Comment = comment.String
		}
		key := tableKey{Schema: schemaName, Table: tableName}
		checksMap[key] = append(checksMap[key], check)
	}
	return checksMap, rows.Err()
}

// listEnumTypeQuery reads each enum's comment by its descriptor ID, which is
// its pg_type oid less 100000; obj_description does not find it by the oid. A
// multi-region database's crdb_internal_region holds its regions: the database
// creates it and no statement may change it. Any other database may hold a type
// of that name.
func listEnumTypeQuery(blocked bool) string {
	regions := "SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL"
	if blocked {
		regions = "SELECT 1 FROM [SHOW DATABASES] WHERE database_name = current_database() AND primary_region IS NOT NULL"
	}
	return `
SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
		` + regions + `)
FROM pg_type pt
JOIN pg_namespace pn ON pt.typnamespace = pn.oid
LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid` + fmt.Sprintf(`
WHERE pt.typtype = 'e' AND pn.nspname NOT IN (%s)
ORDER BY pn.nspname, pt.typname, pe.enumsortorder;`, crrawanalysis.SystemSchemaWhereClause)
}

func getEnumTypes(txn *sql.Tx, blocked bool) (map[string][]*metadatapb.EnumTypeMetadata, error) {
	enumMap := make(map[string][]*metadatapb.EnumTypeMetadata)
	rows, err := txn.Query(listEnumTypeQuery(blocked))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var currentSchema, currentName, currentComment string
	var currentRegions bool
	var values []string
	flush := func() {
		if currentSchema == "" {
			return
		}
		enumMap[currentSchema] = append(enumMap[currentSchema], &metadatapb.EnumTypeMetadata{Name: currentName, Values: values, Comment: currentComment, SkipDump: currentRegions})
	}
	for rows.Next() {
		var schemaName, typeName string
		// An enum may have no value.
		var value, comment sql.NullString
		var regions bool
		if err := rows.Scan(&schemaName, &typeName, &value, &comment, &regions); err != nil {
			return nil, err
		}
		if currentSchema != schemaName || currentName != typeName {
			flush()
			currentSchema, currentName, currentComment, currentRegions, values = schemaName, typeName, comment.String, regions, nil
		}
		if value.Valid {
			values = append(values, value.String)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	flush()
	return enumMap, nil
}

// listCompositeTypeQuery reads each composite type's comment as
// listEnumTypeQuery reads an enum's.
var listCompositeTypeQuery = `
SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
FROM pg_type pt
JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
JOIN pg_namespace pn ON pn.oid = pt.typnamespace
JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped` + fmt.Sprintf(`
WHERE pn.nspname NOT IN (%s)
ORDER BY pn.nspname, pt.typname, a.attnum;`, crrawanalysis.SystemSchemaWhereClause)

func getCompositeTypes(txn *sql.Tx) (map[string][]*metadatapb.CompositeTypeMetadata, error) {
	compositeMap := make(map[string][]*metadatapb.CompositeTypeMetadata)
	rows, err := txn.Query(listCompositeTypeQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var currentSchema, currentName string
	var current *metadatapb.CompositeTypeMetadata
	for rows.Next() {
		var schemaName, typeName, attributeName, attributeType string
		var comment sql.NullString
		if err := rows.Scan(&schemaName, &typeName, &attributeName, &attributeType, &comment); err != nil {
			return nil, err
		}
		if current == nil || currentSchema != schemaName || currentName != typeName {
			current = &metadatapb.CompositeTypeMetadata{Name: typeName, Comment: comment.String}
			compositeMap[schemaName] = append(compositeMap[schemaName], current)
			currentSchema, currentName = schemaName, typeName
		}
		current.Attributes = append(current.Attributes, &metadatapb.CompositeTypeAttribute{Name: attributeName, Type: attributeType})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return compositeMap, nil
}

// sequenceCache reads CACHE n from the CREATE SEQUENCE the server writes
// (crdb_internal.create_statements), which states its options in one form;
// PER NODE CACHE is another option.
var sequenceCache = regexp.MustCompile(`(?:^|[^E]) CACHE (\d+)`)

var sequenceNodeCache = regexp.MustCompile(` PER NODE CACHE (\d+)`)

var sequenceVirtual = regexp.MustCompile(` VIRTUAL\b`)

// quotedName matches a quoted identifier, which the cache match skips so a
// name holding "CACHE 4" supplies no option.
var quotedName = regexp.MustCompile(`"(?:[^"]|"")*"`)

// statedSequenceOptions reads the options a CREATE SEQUENCE the server writes
// states.
func statedSequenceOptions(statement string) sequenceOptions {
	statement = quotedName.ReplaceAllString(statement, `""`)
	var options sequenceOptions
	if m := sequenceCache.FindStringSubmatch(statement); m != nil {
		options.cache = m[1]
	}
	if m := sequenceNodeCache.FindStringSubmatch(statement); m != nil {
		options.nodeCache = m[1]
	}
	options.virtual = sequenceVirtual.MatchString(statement)
	return options
}

// getSequences gets all sequences of a database. stated holds the options of
// each that CockroachDB states only in its CREATE statement:
// pg_sequence.seqcache reads 1 whatever the CACHE is.
func getSequences(txn *sql.Tx, statesIdentityOwner bool, stated map[tableKey]sequenceOptions) (map[string][]*metadatapb.SequenceMetadata, error) {
	// A sequence's OWNED BY column is its pg_depend row of type 'a': the
	// owning table and, as refobjsubid, the column's attnum.
	query := `
		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
		FROM information_schema.sequences s
		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
		ORDER BY s.sequence_schema, s.sequence_name;`
	if statesIdentityOwner {
		query = listOwnedSequenceQuery
	}
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sequenceMap := make(map[string][]*metadatapb.SequenceMetadata)
	for rows.Next() {
		sequence := &metadatapb.SequenceMetadata{}
		var schemaName, cycleOption string
		var ownerTable, ownerColumn sql.NullString
		if err := rows.Scan(&schemaName, &sequence.Name, &sequence.DataType, &sequence.Start, &sequence.MinValue, &sequence.MaxValue, &sequence.Increment, &cycleOption, &ownerTable, &ownerColumn); err != nil {
			return nil, err
		}
		options := stated[tableKey{Schema: schemaName, Table: sequence.Name}]
		sequence.CacheSize, sequence.NodeCacheSize, sequence.Virtual = options.cache, options.nodeCache, options.virtual
		sequence.OwnerTable, sequence.OwnerColumn = ownerTable.String, ownerColumn.String
		sequence.Cycle = strings.EqualFold(cycleOption, "YES")
		sequenceMap[schemaName] = append(sequenceMap[schemaName], sequence)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sequenceMap, nil
}

// listIndexQuery joins each index to its table by oid, not by name and
// schema: an index name is scoped to its table, so two tables of a schema can
// each have an index of one name.
func listIndexQuery(blocked bool) string {
	statement, from := "ti.create_statement", "\nLEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname"
	if blocked {
		statement, from = "NULL::STRING", ""
	}
	return `
SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ` + statement + `, (SELECT constraint_type
	FROM information_schema.table_constraints
	WHERE constraint_schema = idx.schemaname
	AND constraint_name = idx.indexname
	AND table_schema = idx.schemaname
	AND table_name = idx.tablename
	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
	obj_description(idx.crdb_oid, 'pg_class') AS comment
FROM pg_indexes AS idx
JOIN pg_namespace n ON n.nspname = idx.schemaname
JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')` + from + fmt.Sprintf(`
WHERE idx.schemaname NOT IN (%s)
ORDER BY idx.schemaname, idx.tablename, idx.indexname;`, crrawanalysis.SystemSchemaWhereClause)
}

// getIndexes gets all indices of a database.
func getIndexes(txn *sql.Tx, blocked bool) (map[tableKey][]*metadatapb.IndexMetadata, error) {
	indexMap := make(map[tableKey][]*metadatapb.IndexMetadata)

	rows, err := txn.Query(listIndexQuery(blocked))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type indexRow struct {
		table                                    tableKey
		name, statement                          string
		createStatement, constraintType, comment sql.NullString
	}
	var listed []indexRow
	for rows.Next() {
		var row indexRow
		if err := rows.Scan(&row.table.Schema, &row.table.Table, &row.name, &row.statement, &row.createStatement, &row.constraintType, &row.comment); err != nil {
			return nil, err
		}
		listed = append(listed, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for _, row := range listed {
		index := &metadatapb.IndexMetadata{Name: row.name}
		statement, constraintType, comment := row.statement, row.constraintType, row.comment

		// FIXME(zp): Get expression.
		index.Type = getIndexMethodType(statement)
		indexDef, err := crrawanalysis.ParseIndexDefinition(statement)
		if err != nil && (row.createStatement.Valid || blocked) {
			// Until 26.2 pg_indexes writes a hash-sharded index's STORING after
			// its WITH, which CockroachDB's parser rejects; the CREATE INDEX of
			// crdb_internal and of SHOW CREATE INDEXES states it in order.
			statement = row.createStatement.String
			if blocked {
				if statement, err = getShownIndex(txn, row.table, row.name); err != nil {
					return nil, fmt.Errorf("index %s of %s.%s: %w", row.name, row.table.Schema, row.table.Table, err)
				}
			}
			indexDef, err = crrawanalysis.ParseIndexDefinition(statement)
		}
		if err != nil {
			return nil, err
		}
		index.Expressions = indexDef.Expressions
		index.Descending = indexDef.Descending
		index.Definition = statement
		index.Unique = indexDef.Unique
		if constraintType.Valid {
			switch constraintType.String {
			case "PRIMARY KEY":
				index.Primary = true
				index.Unique = true
			case "UNIQUE":
				index.Unique = true
			default:
				// Other constraint types
			}
		}
		if comment.Valid {
			index.Comment = comment.String
		}

		indexMap[row.table] = append(indexMap[row.table], index)
	}

	return indexMap, nil
}

func getIndexMethodType(stmt string) string {
	re := regexp.MustCompile(`USING (\w+) `)
	matches := re.FindStringSubmatch(stmt)
	if len(matches) == 0 {
		return ""
	}
	return matches[1]
}

// listFunctionQuery reads each routine's CREATE statement. CockroachDB's
// pg_get_functiondef returns only the body of a procedure, so a procedure is
// read from crdb_internal.create_procedure_statements, whose procedure_id is
// its pg_proc oid less 100000, on a release that allows it: a later one
// answers with the whole statement.
func listFunctionQuery(blocked bool) string {
	procedure := `
			when p.prokind = 'p' then (
				select s.create_statement from crdb_internal.create_procedure_statements as s
				where s.procedure_id + 100000 = p.oid::INT8)`
	if blocked {
		procedure = ""
	}
	return `
select n.nspname as function_schema,
	p.proname as function_name,
	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
	case when l.lanname = 'internal' then p.prosrc` + procedure + `
			else pg_get_functiondef(p.oid)
			end as definition
from pg_proc p
left join pg_namespace n on p.pronamespace = n.oid
left join pg_language l on p.prolang = l.oid
left join pg_type t on t.oid = p.prorettype ` + fmt.Sprintf(`
where n.nspname not in (%s)
order by function_schema, function_name, function_signature;`, crrawanalysis.SystemSchemaWhereClause)
}

// getFunctions gets all functions of a database.
func getFunctions(txn *sql.Tx, blocked bool) (map[string][]*metadatapb.FunctionMetadata, error) {
	functionMap := make(map[string][]*metadatapb.FunctionMetadata)

	rows, err := txn.Query(listFunctionQuery(blocked))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		function := &metadatapb.FunctionMetadata{}
		var schemaName string
		if err := rows.Scan(&schemaName, &function.Name, &function.Signature, &function.Definition); err != nil {
			return nil, err
		}
		functionMap[schemaName] = append(functionMap[schemaName], function)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return functionMap, nil
}

// hasTriggerFunction reports whether a routine returns TRIGGER.
func hasTriggerFunction(functions map[string][]*metadatapb.FunctionMetadata) bool {
	for _, schema := range functions {
		for _, function := range schema {
			if triggerFunction.MatchString(function.Definition) {
				return true
			}
		}
	}
	return false
}

var triggerFunction = regexp.MustCompile(`(?i)\bRETURNS\s+TRIGGER\b`)

func isAtLeastPG10(version string) bool {
	v, err := semver.ParseTolerant(version)
	if err != nil {
		slog.Error("invalid postgres version", slog.String("version", version))
		// Assume the version is at least 10.0 for any error.
		return true
	}
	return v.Major >= 10
}
