package driver

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/stdlib"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/redshift/parser"
)

// notSystemSchema is the predicate that leaves out the schemas a sync does not
// report: information_schema, and every schema Redshift reserves for itself.
// The reservation is the literal prefix "pg_", which the server refuses in
// CREATE SCHEMA; a name such as pgdata is a user's. A LIKE cannot express it
// here, because this Redshift does not take a backslash as its escape.
func notSystemSchema(column string) string {
	return fmt.Sprintf("substr(%s, 1, 3) <> 'pg_' AND %s <> 'information_schema'", column, column)
}

// tableKey names a table or a view inside one schema, which is how a sync
// gathers the columns, indexes and foreign keys read by separate queries.
type tableKey struct {
	Schema string
	Table  string
}

// SyncInstance reads the server version, its databases other than the ones the
// cloud provider and PostgreSQL keep for themselves, and its roles.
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

	var userDatabases []*metadatapb.DatabaseSchemaMetadata
	for _, database := range databases {
		if excludedDatabaseList[database.Name] {
			continue
		}
		userDatabases = append(userDatabases, database)
	}
	return &driver.Instance{
		Version:   version,
		Databases: userDatabases,
		Roles:     roles,
	}, nil
}

// SyncDatabase reads the schema of the database the driver is connected to: its
// schemas, and inside each the tables with their columns, indexes and foreign
// keys, the views and materialized views with their columns, and the functions and
// procedures. A datashare database is read through the SVV_ALL_* views, because it
// publishes no pg_catalog entries.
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

	txn, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = txn.Rollback() }()

	schemaList, err := d.getSchemas(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get schemas from database %q: %w", d.databaseName, err)
	}
	var tableMap map[string][]*metadatapb.TableMetadata
	// The views, functions and procedures of each schema.
	objects := make(map[string]*metadatapb.SchemaMetadata)
	if d.datashare {
		tableMap, err = d.getDatashareTables(txn)
		if err != nil {
			return nil, fmt.Errorf("failed to get tables from datashare database %q: %w", d.databaseName, err)
		}
	} else {
		columnMap, err := getTableColumns(txn)
		if err != nil {
			return nil, fmt.Errorf("failed to get table columns: %w", err)
		}
		tableMap, err = getTables(txn, columnMap)
		if err != nil {
			return nil, fmt.Errorf("failed to get tables from database %q: %w", d.databaseName, err)
		}
		if err := d.getViews(ctx, txn, columnMap, objects); err != nil {
			return nil, fmt.Errorf("failed to get views from database %q: %w", d.databaseName, err)
		}
		if err := d.getRoutines(ctx, txn, objects); err != nil {
			return nil, fmt.Errorf("failed to get functions and procedures from database %q: %w", d.databaseName, err)
		}
	}
	if err := txn.Commit(); err != nil {
		return nil, err
	}
	for _, schema := range schemaList {
		schema.Tables = tableMap[schema.Name]
		if o := objects[schema.Name]; o != nil {
			schema.Views, schema.MaterializedViews = o.Views, o.MaterializedViews
			schema.Functions, schema.Procedures = o.Functions, o.Procedures
		}
		databaseMetadata.Schemas = append(databaseMetadata.Schemas, schema)
	}
	return databaseMetadata, nil
}

// schemaOf returns the entry of a schema in objects, which it adds if missing.
func schemaOf(objects map[string]*metadatapb.SchemaMetadata, name string) *metadatapb.SchemaMetadata {
	if objects[name] == nil {
		objects[name] = &metadatapb.SchemaMetadata{}
	}
	return objects[name]
}

// getSchemas reads the database's schemas in name order. A dump leaves out an
// external one, which another database holds.
func (d *Driver) getSchemas(txn *sql.Tx) ([]*metadatapb.SchemaMetadata, error) {
	query := fmt.Sprintf(`
		SELECT
			schema_name,
			schema_type = 'external'
		FROM
			SVV_ALL_SCHEMAS
		WHERE
			database_name = $1
			AND %s
		ORDER BY
			schema_name;
	`, notSystemSchema("schema_name"))
	rows, err := txn.Query(query, d.databaseName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*metadatapb.SchemaMetadata
	for rows.Next() {
		schema := &metadatapb.SchemaMetadata{}
		if err := rows.Scan(&schema.Name, &schema.SkipDump); err != nil {
			return nil, err
		}
		result = append(result, schema)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// getTables reads the database's tables with their row estimate and comment,
// and gathers the columns, indexes and foreign keys read by other queries.
func getTables(txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata) (map[string][]*metadatapb.TableMetadata, error) {
	indexMap, err := getIndexes(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get indexes: %w", err)
	}
	foreignKeysMap, err := getForeignKeys(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get foreign keys: %w", err)
	}
	clauseMap, err := getStorage(txn, columnMap)
	if err != nil {
		return nil, fmt.Errorf("failed to get storage attributes: %w", err)
	}

	tableMap := make(map[string][]*metadatapb.TableMetadata)
	query := fmt.Sprintf(`
	SELECT
		ptbl.schemaname,
		ptbl.tablename,
		0, -- data size
		0, -- index size
		GREATEST(pc.reltuples::bigint, 0::bigint) AS estimate,
		obj_description(pc.oid) AS comment
	FROM pg_catalog.pg_tables AS ptbl
	JOIN pg_namespace AS pns ON pns.nspname = ptbl.schemaname
	LEFT JOIN pg_class AS pc ON pc.relname = ptbl.tablename AND pns.oid = pc.relnamespace
	WHERE %s
	ORDER BY ptbl.schemaname, ptbl.tablename;`, notSystemSchema("ptbl.schemaname"))
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		table := &metadatapb.TableMetadata{}
		var schemaName string
		var comment sql.NullString
		if err := rows.Scan(&schemaName, &table.Name, &table.DataSize, &table.IndexSize, &table.RowCount, &comment); err != nil {
			return nil, err
		}
		if comment.Valid {
			table.Comment = comment.String
		}
		key := tableKey{Schema: schemaName, Table: table.Name}
		table.Columns = columnMap[key]
		table.Indexes = indexMap[key]
		table.ForeignKeys = foreignKeysMap[key]
		table.Clauses = clauseMap[key]
		tableMap[schemaName] = append(tableMap[schemaName], table)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tableMap, nil
}

// getStorage reads how each table is distributed and sorted, as the clauses of its
// CREATE, and sets what INFORMATION_SCHEMA does not state of its columns: the
// encoding, the collation, and the length of a VARBYTE or the fields of an
// INTERVAL. A style or key that Redshift chooses by itself is not stated.
func getStorage(txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata) (map[tableKey][]string, error) {
	rows, err := txn.Query(fmt.Sprintf(`
	SELECT
		n.nspname,
		c.relname,
		c.reldiststyle,
		a.attname,
		format_type(a.atttypid, a.atttypmod),
		format_encoding(a.attencodingtype::integer),
		a.attencrypttype,
		a.attisdistkey,
		a.attsortkeyord
	FROM pg_class AS c
	JOIN pg_namespace AS n ON n.oid = c.relnamespace
	JOIN pg_attribute AS a ON a.attrelid = c.oid
	WHERE c.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped AND %s
	ORDER BY n.nspname, c.relname, abs(a.attsortkeyord), a.attnum;`, notSystemSchema("n.nspname")))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	clauses := make(map[tableKey][]string)
	sortKeys := make(map[tableKey][]string)
	interleaved := make(map[tableKey]bool)
	for rows.Next() {
		var key tableKey
		var distStyle, collation, sortOrder int
		var name, typ, encoding string
		var isDistKey bool
		if err := rows.Scan(&key.Schema, &key.Table, &distStyle, &name, &typ, &encoding, &collation, &isDistKey, &sortOrder); err != nil {
			return nil, err
		}
		if _, ok := clauses[key]; !ok {
			clauses[key] = nil
			switch distStyle {
			case 0:
				clauses[key] = []string{"DISTSTYLE EVEN"}
			case 8:
				clauses[key] = []string{"DISTSTYLE ALL"}
			}
		}
		if distStyle == 1 && isDistKey {
			clauses[key] = []string{"DISTSTYLE KEY", "DISTKEY (" + quoteIdent(name) + ")"}
		}
		if sortOrder != 0 {
			sortKeys[key] = append(sortKeys[key], quoteIdent(name))
			interleaved[key] = interleaved[key] || sortOrder < 0
		}
		i := slices.IndexFunc(columnMap[key], func(column *metadatapb.ColumnMetadata) bool { return column.Name == name })
		if i < 0 {
			continue
		}
		column := columnMap[key][i]
		column.Type = typ
		if encoding == "none" {
			encoding = "raw"
		}
		column.Clauses = []string{"ENCODE " + encoding}
		switch collation {
		case 1:
			column.Collation = "case_sensitive"
		case 2:
			column.Collation = "case_insensitive"
		}
	}
	for key, columns := range sortKeys {
		sortKey := "SORTKEY (" + strings.Join(columns, ", ") + ")"
		if interleaved[key] {
			sortKey = "INTERLEAVED " + sortKey
		}
		clauses[key] = append(clauses[key], sortKey)
	}
	return clauses, rows.Err()
}

// identityDefault is the default of an identity column, with its seed and step.
var identityDefault = regexp.MustCompile(`^(?:"identity"|(default_identity))\(\d+, \d+, '(-?\d+),(-?\d+)'::text\)$`)

// backslashEscape is an escape of a string literal, which the catalog writes for a
// quote where SQL has two.
var backslashEscape = regexp.MustCompile(`(?s)\\.`)

// setDefault sets the default of a column, or the identity that the catalog states
// as one. CURRENT_DATE is the one function that the catalog states in another form.
func setDefault(column *metadatapb.ColumnMetadata, value string) error {
	if value == "('now'::text)::date" {
		value = "CURRENT_DATE"
	}
	match := identityDefault.FindStringSubmatch(value)
	if match == nil {
		column.Default = backslashEscape.ReplaceAllStringFunc(value, func(escape string) string {
			if escape == `\'` {
				return "''"
			}
			return escape
		})
		return nil
	}
	column.IsIdentity = true
	column.IdentityGeneration = metadatapb.ColumnMetadata_ALWAYS
	if match[1] != "" {
		column.IdentityGeneration = metadatapb.ColumnMetadata_BY_DEFAULT
	}
	var err error
	if column.IdentitySeed, err = strconv.ParseInt(match[2], 10, 64); err != nil {
		return err
	}
	column.IdentityIncrement, err = strconv.ParseInt(match[3], 10, 64)
	return err
}

// getTableColumns reads every column of every table and view, in schema, table
// and position order.
func getTableColumns(txn *sql.Tx) (map[tableKey][]*metadatapb.ColumnMetadata, error) {
	columnsMap := make(map[tableKey][]*metadatapb.ColumnMetadata)

	query := fmt.Sprintf(`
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
		pg_catalog.col_description(pc.oid, cols.ordinal_position::int) as column_comment
	FROM 
		INFORMATION_SCHEMA.COLUMNS AS cols
		JOIN pg_namespace AS pns ON pns.nspname = cols.table_schema
		LEFT JOIN pg_class AS pc ON pc.relname = cols.table_name AND pns.oid = pc.relnamespace
	WHERE %s
	ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;`, notSystemSchema("cols.table_schema"))
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		column := &metadatapb.ColumnMetadata{}
		var schemaName, tableName, nullable string
		var defaultStr, collation, udtSchema, udtName, comment sql.NullString
		var characterMaxLength, numericPrecision, numericScale sql.NullInt64
		if err := rows.Scan(&schemaName, &tableName, &column.Name, &column.Type, &characterMaxLength, &numericPrecision, &numericScale, &column.Position, &defaultStr, &nullable, &collation, &udtSchema, &udtName, &comment); err != nil {
			return nil, err
		}
		if defaultStr.Valid {
			if err := setDefault(column, defaultStr.String); err != nil {
				return nil, err
			}
		}
		isNullBool, err := convertYesNo(nullable)
		if err != nil {
			return nil, err
		}
		column.Nullable = isNullBool
		switch column.Type {
		case "USER-DEFINED":
			column.Type = fmt.Sprintf("%s.%s", udtSchema.String, udtName.String)
		case "ARRAY":
			column.Type = udtName.String
		default:
			column.Type = columnType(column.Type, characterMaxLength, numericPrecision, numericScale)
		}
		column.Collation = collation.String
		column.Comment = comment.String

		key := tableKey{Schema: schemaName, Table: tableName}
		columnsMap[key] = append(columnsMap[key], column)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return columnsMap, nil
}

// getDatashareTables reads the tables inside a datashare database.
func (d *Driver) getDatashareTables(txn *sql.Tx) (map[string][]*metadatapb.TableMetadata, error) {
	columnMap, err := d.getDatashareTableColumns(txn)
	if err != nil {
		return nil, fmt.Errorf("failed to get table columns: %w", err)
	}

	tableMap := make(map[string][]*metadatapb.TableMetadata)
	const query = `
	SELECT
		schema_name,
		table_name,
		table_type
	FROM SVV_ALL_TABLES
	WHERE database_name = $1
	ORDER BY schema_name, table_name;`
	rows, err := txn.Query(query, d.databaseName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		table := &metadatapb.TableMetadata{}
		var schemaName, tableType string
		if err := rows.Scan(&schemaName, &table.Name, &tableType); err != nil {
			return nil, err
		}
		if strings.EqualFold(tableType, "VIEW") {
			// A shared view is listed here too, and it is not a table: the sync
			// has no view definition for a datashare, so VERIFY.md says what a
			// recording has to settle before one is reported.
			continue
		}
		key := tableKey{Schema: schemaName, Table: table.Name}
		table.Columns = columnMap[key]
		tableMap[schemaName] = append(tableMap[schemaName], table)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tableMap, nil
}

// getDatashareTableColumns reads the columns of the tables inside a datashare
// database.
func (d *Driver) getDatashareTableColumns(txn *sql.Tx) (map[tableKey][]*metadatapb.ColumnMetadata, error) {
	columnsMap := make(map[tableKey][]*metadatapb.ColumnMetadata)

	const query = `
	SELECT
		schema_name,
		table_name,
		column_name,
		data_type,
		ordinal_position,
		column_default,
		is_nullable,
		character_maximum_length,
		numeric_precision,
		numeric_scale
	FROM SVV_ALL_COLUMNS
	WHERE database_name = $1
	ORDER BY schema_name, table_name, ordinal_position;`
	rows, err := txn.Query(query, d.databaseName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		column := &metadatapb.ColumnMetadata{}
		var schemaName, tableName, nullable string
		var defaultStr sql.NullString
		var varcharMaxLength, numericPrecision, numericScale sql.NullInt32
		if err := rows.Scan(&schemaName, &tableName, &column.Name, &column.Type, &column.Position, &defaultStr, &nullable, &varcharMaxLength, &numericPrecision, &numericScale); err != nil {
			return nil, err
		}
		if defaultStr.Valid {
			column.Default = defaultStr.String
		}
		isNullBool, err := convertYesNo(nullable)
		if err != nil {
			return nil, err
		}
		column.Nullable = isNullBool
		if column.Type == "character varying" && varcharMaxLength.Valid {
			column.Type = fmt.Sprintf("varchar(%d)", varcharMaxLength.Int32)
		}
		if column.Type == "numeric" && numericPrecision.Valid && numericScale.Valid {
			column.Type = fmt.Sprintf("numeric(%d,%d)", numericPrecision.Int32, numericScale.Int32)
		}
		key := tableKey{Schema: schemaName, Table: tableName}
		columnsMap[key] = append(columnsMap[key], column)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return columnsMap, nil
}

// getViews reads the database's views and materialized views into objects, with
// their definitions and comments.
func (d *Driver) getViews(ctx context.Context, txn *sql.Tx, columnMap map[tableKey][]*metadatapb.ColumnMetadata, objects map[string]*metadatapb.SchemaMetadata) error {
	query := fmt.Sprintf(`
SELECT
	pgv.schemaname,
	pgv.viewname,
	obj_description(pc.oid) AS comment
FROM pg_catalog.pg_views AS pgv
JOIN pg_namespace AS pns ON pns.nspname = pgv.schemaname
JOIN pg_class AS pc ON pc.relname = pgv.viewname AND pns.oid = pc.relnamespace
WHERE %s
ORDER BY pgv.schemaname, pgv.viewname;`, notSystemSchema("pgv.schemaname"))
	rows, err := txn.Query(query)
	if err != nil {
		return err
	}
	var views []*metadatapb.ViewMetadata
	var shown []shownObject
	for rows.Next() {
		view := &metadatapb.ViewMetadata{}
		var schemaName string
		var comment sql.NullString
		if err := rows.Scan(&schemaName, &view.Name, &comment); err != nil {
			rows.Close()
			return err
		}
		if comment.Valid {
			view.Comment = comment.String
		}
		views = append(views, view)
		shown = append(shown, shownObject{schemaName: schemaName, name: view.Name, definition: &view.Definition,
			statement: "SHOW VIEW " + quoteIdent(schemaName) + "." + quoteIdent(view.Name)})
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}

	// PG_VIEWS states a definition in a varchar(256), so a long view's text is
	// cut short there; SHOW VIEW states it whole, for one view at a time.
	if err := d.show(ctx, txn, shown); err != nil {
		return err
	}
	for i, view := range views {
		schema := schemaOf(objects, shown[i].schemaName)
		columns := columnMap[tableKey{Schema: shown[i].schemaName, Table: view.Name}]
		materialized, names, clauses, query := splitView(view.Definition)
		if materialized {
			schema.MaterializedViews = append(schema.MaterializedViews, &metadatapb.MaterializedViewMetadata{
				Name: view.Name, Definition: query, Columns: columns, Clauses: clauses,
			})
			continue
		}
		view.Columns, view.Clauses, view.Definition = columns, clauses, query
		if len(names) > 0 {
			view.ListsColumns, view.Columns = true, nil
			for i, name := range names {
				view.Columns = append(view.Columns, &metadatapb.ColumnMetadata{Name: name, Position: int32(i + 1), Nullable: true})
			}
		}
		schema.Views = append(schema.Views, view)
	}
	return nil
}

const noSchemaBinding = "WITH NO SCHEMA BINDING"

var endsInNoSchemaBinding = regexp.MustCompile(`(?i)\s+WITH\s+NO\s+SCHEMA\s+BINDING$`)

// splitView splits the statement of a view. Redshift states the query of an
// ordinary view, and the whole CREATE of a materialized or a late-binding one. Only
// the latter can have the names of its columns here.
func splitView(definition string) (materialized bool, columns, clauses []string, query string) {
	query = strings.TrimRight(definition, "; \t\r\n")
	tokens := parser.Tokenize(definition)
	word := func(i int) string {
		if i >= len(tokens) {
			return ""
		}
		return strings.ToUpper(definition[tokens[i].Loc:tokens[i].End])
	}
	if word(0) != "CREATE" {
		return false, nil, nil, query
	}
	i := 1
	for ; i < len(tokens) && word(i) != "VIEW"; i++ {
		materialized = materialized || word(i) == "MATERIALIZED"
	}
	// VIEW and the name.
	for i += 2; word(i) == "."; i += 2 {
	}
	if word(i) == "(" {
		for i++; i < len(tokens) && word(i-1) != ")"; i++ {
			if word(i) != "," && word(i) != ")" {
				columns = append(columns, tokens[i].Str)
			}
		}
	}
	start := i
	for ; i < len(tokens) && word(i) != "AS"; i++ {
		switch word(i + 1) {
		case "SORTKEY":
			if word(i) == "COMPOUND" || word(i) == "INTERLEAVED" {
				continue
			}
		case "AS", "BACKUP", "DISTSTYLE", "DISTKEY", "COMPOUND", "INTERLEAVED", "AUTO":
		default:
			continue
		}
		clauses = append(clauses, definition[tokens[start].Loc:tokens[i].End])
		start = i + 1
	}
	if i < len(tokens) {
		query = strings.TrimSpace(query[tokens[i].End:])
	}
	if late := endsInNoSchemaBinding.FindString(query); late != "" {
		query, clauses = strings.TrimSuffix(query, late), append(clauses, noSchemaBinding)
	}
	return materialized, columns, clauses, query
}

// getRoutines reads the database's functions and procedures into objects. Redshift
// states no definition of a Lambda function, so a dump leaves it out.
func (d *Driver) getRoutines(ctx context.Context, txn *sql.Tx, objects map[string]*metadatapb.SchemaMetadata) error {
	rows, err := txn.Query(fmt.Sprintf(`
	SELECT
		n.nspname,
		p.proname,
		p.prokind = 'p',
		l.lanname,
		oidvectortypes(p.proargtypes),
		format_type(p.prorettype, NULL),
		CASE p.provolatile WHEN 'i' THEN 'IMMUTABLE' WHEN 's' THEN 'STABLE' ELSE 'VOLATILE' END,
		p.prosrc
	FROM pg_proc_info AS p
	JOIN pg_namespace AS n ON n.oid = p.pronamespace
	JOIN pg_language AS l ON l.oid = p.prolang
	WHERE has_schema_privilege(n.nspname, 'USAGE') AND %s
	ORDER BY n.nspname, p.proname, oidvectortypes(p.proargtypes);`, notSystemSchema("n.nspname")))
	if err != nil {
		return err
	}
	defer rows.Close()

	var shown []shownObject
	for rows.Next() {
		var schemaName, name, language, arguments, returns, volatility, body string
		var isProcedure bool
		if err := rows.Scan(&schemaName, &name, &isProcedure, &language, &arguments, &returns, &volatility, &body); err != nil {
			return err
		}
		schema := schemaOf(objects, schemaName)
		signature := quoteIdent(name) + "(" + arguments + ")"
		if isProcedure {
			procedure := &metadatapb.ProcedureMetadata{Name: name, Signature: signature}
			schema.Procedures = append(schema.Procedures, procedure)
			shown = append(shown, shownObject{schemaName: schemaName, name: signature, definition: &procedure.Definition,
				statement: "SHOW PROCEDURE " + quoteIdent(schemaName) + "." + signature})
			continue
		}
		function := &metadatapb.FunctionMetadata{Name: name, Signature: signature}
		if language == "sql" {
			quote := "$$"
			for strings.Contains(body, quote) {
				quote = "$_" + quote[1:]
			}
			function.Definition = fmt.Sprintf("CREATE OR REPLACE FUNCTION %s.%s\n RETURNS %s\n %s\nAS %s%s%s LANGUAGE sql", quoteIdent(schemaName), signature, returns, volatility, quote, body, quote)
		} else {
			function.SkipDump = true
		}
		schema.Functions = append(schema.Functions, function)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	// The transaction answers one request at a time.
	if err := rows.Close(); err != nil {
		return err
	}
	return d.show(ctx, txn, shown)
}

// queryer is what sql.Tx and sql.DB share.
type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// shownObject is a view or procedure, whose definition a SHOW statement states.
type shownObject struct {
	schemaName, name, statement string
	definition                  *string
}

// showsPerRead is how many definitions one request asks for.
const showsPerRead = 100

// show reads the definition of each object. A transaction answers one request at a
// time, so a parallel read leaves it.
func (d *Driver) show(ctx context.Context, txn *sql.Tx, objects []shownObject) error {
	var q queryer = txn
	if d.parallel > 1 {
		q = d.db
	}
	batches := slices.Collect(slices.Chunk(objects, showsPerRead))
	return driver.ForEach(ctx, len(batches), d.parallel, func(ctx context.Context, i int) error {
		if d.parallel > 1 && d.showBatch(ctx, batches[i]) == nil {
			return nil
		}
		// One object the account cannot read fails its whole request, so they are
		// asked for again one at a time, which names it.
		for _, object := range batches[i] {
			if err := showOne(ctx, q, object); err != nil {
				return err
			}
		}
		return nil
	})
}

// showBatch reads the definition of each object as showOne does, with every SHOW
// in one request of the simple query protocol.
func (d *Driver) showBatch(ctx context.Context, objects []shownObject) error {
	var statements strings.Builder
	for _, object := range objects {
		statements.WriteString(object.statement + ";")
	}
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return conn.Raw(func(driverConn any) error {
		pgxConn, ok := driverConn.(*stdlib.Conn)
		if !ok {
			return fmt.Errorf("unexpected connection %T", driverConn)
		}
		results, err := pgxConn.Conn().PgConn().Exec(ctx, statements.String()).ReadAll()
		if err != nil {
			return err
		}
		if len(results) != len(objects) {
			return fmt.Errorf("%d answers for %d objects", len(results), len(objects))
		}
		for i, result := range results {
			if len(result.Rows) == 0 {
				return objects[i].errEmptyDefinition()
			}
			definition := slices.IndexFunc(result.Rows[0], func(value []byte) bool { return len(value) > 0 })
			if definition < 0 {
				return objects[i].errEmptyDefinition()
			}
			*objects[i].definition = strings.TrimSpace(string(result.Rows[0][definition]))
		}
		return nil
	})
}

func (o shownObject) errEmptyDefinition() error {
	return fmt.Errorf("schema %q object %q has empty definition; please check whether proper privileges have been granted to Bytebase", o.schemaName, o.name)
}

// showOne reads an object's whole definition, which is what a synced one needs to
// be recreated. An object the account cannot read states none: the sync refuses
// rather than record an object it cannot recreate.
func showOne(ctx context.Context, q queryer, object shownObject) error {
	rows, err := q.QueryContext(ctx, object.statement+";")
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		return object.errEmptyDefinition()
	}
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	values := make([]any, len(columns))
	dest := make([]any, len(columns))
	for i := range values {
		dest[i] = &values[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return err
	}
	for _, value := range values {
		switch text := value.(type) {
		case string:
			*object.definition = strings.TrimSpace(text)
		case []byte:
			*object.definition = strings.TrimSpace(string(text))
		}
		if *object.definition != "" {
			return nil
		}
	}
	return object.errEmptyDefinition()
}

// getIndexes reads the database's indexes with their key expressions. Redshift
// stores a key column's expression in the index definition, and
// generate_series stands in for PostgreSQL's generate_subscripts to read one
// column's definition at a time.
func getIndexes(txn *sql.Tx) (map[tableKey][]*metadatapb.IndexMetadata, error) {
	query := fmt.Sprintf(`
	WITH index_positions AS (
		SELECT generate_series(0, 31) as pos
	)
	SELECT 
		pgidx.schemaname,
		pgidx.tablename, 
		pgidx.indexname,
		pgidx.indexdef,
		ix.indisunique,
		ix.indisprimary,
		p.pos + 1 as position,
		pg_get_indexdef(pc.oid, p.pos + 1, true) as column_expression,
		obj_description(pc.oid) AS comment
	FROM
		pg_indexes AS pgidx 
		JOIN pg_namespace AS pns ON pns.nspname = pgidx.schemaname
		JOIN pg_class AS pc ON pc.relname = pgidx.indexname AND pns.oid = pc.relnamespace
		JOIN pg_index AS ix ON ix.indexrelid = pc.oid
		CROSS JOIN index_positions p
	WHERE 
		%s
		AND ix.indkey[p.pos] > 0  -- Only process positions that have actual columns
	ORDER BY
		pgidx.schemaname, pgidx.tablename, pgidx.indexname, p.pos;`, notSystemSchema("pgidx.schemaname"))

	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	indexData := make(map[indexKey]*metadatapb.IndexMetadata)
	indexColumns := make(map[indexKey][]string)

	for rows.Next() {
		var schemaName, tableName, indexName, indexDef string
		var isUnique, isPrimary bool
		var position int
		var columnExpression, comment sql.NullString
		if err := rows.Scan(&schemaName, &tableName, &indexName, &indexDef,
			&isUnique, &isPrimary, &position, &columnExpression, &comment); err != nil {
			return nil, err
		}

		key := indexKey{schema: schemaName, table: tableName, index: indexName}
		// One row per key position: the index itself is read from the first.
		if _, exists := indexData[key]; !exists {
			indexData[key] = &metadatapb.IndexMetadata{
				Name:    indexName,
				Visible: true,
				Type:    getIndexMethodType(indexDef),
				Unique:  isUnique,
				Primary: isPrimary,
			}
			if comment.Valid {
				indexData[key].Comment = comment.String
			}
		}
		if columnExpression.Valid {
			indexColumns[key] = append(indexColumns[key], columnExpression.String)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for key, columns := range indexColumns {
		if index, ok := indexData[key]; ok {
			index.Expressions = columns
		}
	}
	return groupIndexes(indexData), nil
}

// indexKey names one index inside one schema's table, which is how a table's
// indexes are gathered from a row per key position.
type indexKey struct {
	schema string
	table  string
	index  string
}

// groupIndexes files each index under the table that holds it, in name order.
// A Go map's iteration order changes from run to run, and a table's indexes are
// a list the catalog consumes in order, so the grouping must not depend on it.
func groupIndexes(indexData map[indexKey]*metadatapb.IndexMetadata) map[tableKey][]*metadatapb.IndexMetadata {
	keys := make([]indexKey, 0, len(indexData))
	for key := range indexData {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b indexKey) int {
		return cmp.Or(
			cmp.Compare(a.schema, b.schema),
			cmp.Compare(a.table, b.table),
			cmp.Compare(a.index, b.index),
		)
	})
	indexMap := make(map[tableKey][]*metadatapb.IndexMetadata)
	for _, key := range keys {
		tableKey := tableKey{Schema: key.schema, Table: key.table}
		indexMap[tableKey] = append(indexMap[tableKey], indexData[key])
	}
	return indexMap
}

// getIndexMethodType reads the access method an index definition names.
func getIndexMethodType(stmt string) string {
	matches := indexMethodRegexp.FindStringSubmatch(stmt)
	if len(matches) > 1 {
		return matches[1]
	}
	// Redshift's default.
	return "btree"
}

var indexMethodRegexp = regexp.MustCompile(`USING (\w+)`)

// getForeignKeys reads the database's foreign keys, keyed by the table that
// holds each.
func getForeignKeys(txn *sql.Tx) (map[tableKey][]*metadatapb.ForeignKeyMetadata, error) {
	query := fmt.Sprintf(`
	SELECT
		n.nspname AS fk_schema,
		fk_cls.relname AS fk_table,
		conname AS fk_name,
		ref_nsp.nspname AS fk_ref_schema,
		ref_cls.relname AS fk_ref_table,
		confdeltype AS delete_option,
		confupdtype AS update_option,
		confmatchtype AS match_option,
		pg_get_constraintdef(c.oid) AS fk_def
	FROM
		pg_constraint c
		JOIN pg_namespace n ON n.oid = c.connamespace
		JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
		JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
		JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
		JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
	WHERE
		%s
		AND c.contype = 'f'
	ORDER BY fk_schema, fk_table, fk_name;
	`, notSystemSchema("n.nspname"))
	foreignKeysMap := make(map[tableKey][]*metadatapb.ForeignKeyMetadata)
	rows, err := txn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var fkMetadata metadatapb.ForeignKeyMetadata
		var fkSchema, fkTable, fkDefinition string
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
		); err != nil {
			return nil, err
		}

		fkMetadata.OnDelete = convertForeignKeyActionCode(fkMetadata.OnDelete)
		fkMetadata.OnUpdate = convertForeignKeyActionCode(fkMetadata.OnUpdate)
		fkMetadata.MatchType = convertForeignKeyMatchType(fkMetadata.MatchType)

		var err error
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

// convertForeignKeyMatchType spells out the match option pg_constraint writes
// as one character.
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

// convertForeignKeyActionCode spells out the delete and update action
// pg_constraint writes as one character.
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

// getForeignKeyColumnsAndReferencedColumns reads the two column lists out of a
// constraint definition such as
// "FOREIGN KEY (a, b) REFERENCES s.t(x, y)". The lists are found by their
// parentheses rather than by a pattern, because a quoted identifier may hold a
// parenthesis or a comma.
func getForeignKeyColumnsAndReferencedColumns(definition string) ([]string, []string, error) {
	columnList, rest, err := parenthesizedList(definition, "FOREIGN KEY")
	if err != nil {
		return nil, nil, err
	}
	const references = "REFERENCES"
	rest = strings.TrimSpace(rest)
	if len(rest) < len(references) || !strings.EqualFold(rest[:len(references)], references) {
		return nil, nil, fmt.Errorf("invalid foreign key definition: %q", definition)
	}
	rest = rest[len(references):]
	open := indexOutsideQuotes(rest, '(')
	if open < 0 {
		return nil, nil, fmt.Errorf("invalid foreign key definition: %q", definition)
	}
	referencedList, _, err := parentheses(rest[open:])
	if err != nil {
		return nil, nil, fmt.Errorf("invalid foreign key definition %q: %w", definition, err)
	}

	columns, err := getColumnList(columnList)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid foreign key definition %q: %w", definition, err)
	}
	referencedColumns, err := getColumnList(referencedList)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid foreign key definition %q: %w", definition, err)
	}
	return columns, referencedColumns, nil
}

// parenthesizedList reads the parenthesis group a definition opens with after
// prefix.
func parenthesizedList(definition, prefix string) (string, string, error) {
	trimmed := strings.TrimSpace(definition)
	if len(trimmed) < len(prefix) || !strings.EqualFold(trimmed[:len(prefix)], prefix) {
		return "", "", fmt.Errorf("invalid foreign key definition: %q", definition)
	}
	inner, rest, err := parentheses(trimmed[len(prefix):])
	if err != nil {
		return "", "", fmt.Errorf("invalid foreign key definition: %q", definition)
	}
	return inner, rest, nil
}

// parentheses reads a balanced parenthesis group and returns what it holds and
// what follows it, skipping the bytes a quoted identifier holds.
func parentheses(s string) (string, string, error) {
	s = strings.TrimSpace(s)
	if s == "" || s[0] != '(' {
		return "", "", fmt.Errorf("no parenthesized list: %q", s)
	}
	depth := 0
	quoted := false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"':
			if quoted && i+1 < len(s) && s[i+1] == '"' {
				i++
				continue
			}
			quoted = !quoted
		case quoted:
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return s[1:i], s[i+1:], nil
			}
		}
	}
	return "", "", fmt.Errorf("unbalanced parenthesis: %q", s)
}

// indexOutsideQuotes returns the offset of target in s, skipping the bytes a
// quoted identifier holds, or -1 when it is not there.
func indexOutsideQuotes(s string, target byte) int {
	quoted := false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"':
			if quoted && i+1 < len(s) && s[i+1] == '"' {
				i++
				continue
			}
			quoted = !quoted
		case quoted:
		case c == target:
			return i
		}
	}
	return -1
}

// getColumnList splits a comma-separated column list, where a name may be
// quoted and a quoted name may hold a comma or a doubled quote.
func getColumnList(definition string) ([]string, error) {
	var result []string
	var name strings.Builder
	quoted := false
	for i := 0; i < len(definition); i++ {
		switch c := definition[i]; {
		case c == '"':
			if quoted && i+1 < len(definition) && definition[i+1] == '"' {
				name.WriteByte('"')
				i++
				continue
			}
			quoted = !quoted
		case c == ',' && !quoted:
			result = append(result, name.String())
			name.Reset()
		case !quoted && isSpaceByte(c):
			// The spaces between names are separators; a space inside a quoted
			// name is part of it.
		default:
			name.WriteByte(c)
		}
	}
	if quoted {
		return nil, fmt.Errorf("invalid column list definition: %q", definition)
	}
	result = append(result, name.String())
	return result, nil
}

// isSpaceByte reports whether c separates one name from another.
func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

// convertYesNo reads the is_nullable answers Redshift's INFORMATION_SCHEMA and
// SVV_ALL_COLUMNS give.
func convertYesNo(s string) (bool, error) {
	switch s {
	case "YES", "Y", "1":
		return true, nil
	case "NO", "N", "0":
		return false, nil
	default:
		return false, fmt.Errorf("unrecognized isNullable type %q", s)
	}
}

// columnType spells the type INFORMATION_SCHEMA.COLUMNS reports, whose data_type
// names the base type and whose other columns carry its modifiers: a character
// or bit type's length, and a numeric type's precision and scale.
func columnType(dataType string, characterMaxLength, numericPrecision, numericScale sql.NullInt64) string {
	switch dataType {
	case "character", "character varying", "bit", "bit varying":
		// For character varying(n), the character maximum length is n. For
		// character without a length, character_maximum_length is null and no
		// length is appended.
		if characterMaxLength.Valid {
			return fmt.Sprintf("%s(%d)", dataType, characterMaxLength.Int64)
		}
	case "numeric":
		// numeric and decimal have no modifier in data_type, so the precision
		// and scale are what tells numeric(12,2) apart.
		if numericPrecision.Valid && numericScale.Valid {
			return fmt.Sprintf("%s(%d,%d)", dataType, numericPrecision.Int64, numericScale.Int64)
		}
	}
	return dataType
}
