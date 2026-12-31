package driver

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	mysqlast "github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/catalog"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
	gomysql "github.com/go-sql-driver/mysql"
	"google.golang.org/protobuf/proto"
)

const erBadDBError = 1049

func wrapSyncDatabaseErr(err error) error {
	var mysqlErr *gomysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == erBadDBError {
		return fmt.Errorf("%w: %w", driver.ErrNotFound, err)
	}
	return err
}

const (
	baseTableType   = "BASE TABLE"
	viewTableType   = "VIEW"
	autoIncrement   = "AUTO_INCREMENT"
	virtualGenToken = "VIRTUAL GENERATED"
	storedGenToken  = "STORED GENERATED"
)

var (
	systemDatabases = []string{
		"LBACSYS",
		"ORAAUDITOR",
		"SYS",
		"__public",
		"information_schema",
		"mysql",
		"oceanbase",
		"performance_schema",
		"sys",
	}

	systemDatabaseClause = func() string {
		names := slices.Clone(systemDatabases)
		slices.Sort(names)
		quoted := make([]string, len(names))
		for i, k := range names {
			quoted[i] = fmt.Sprintf("'%s'", k)
		}
		return strings.Join(quoted, ", ")
	}()

	viewDefMatcher = regexp.MustCompile("CREATE ALGORITHM=(UNDEFINED|MERGE|TEMPTABLE) DEFINER=`((?:[^`]|``)+)`@`((?:[^`]|``)+)` SQL SECURITY (DEFINER|INVOKER) VIEW `((?:[^`]|``)+)`(?:\\.`((?:[^`]|``)+)`)?( \\(`(?:[^`]|``)+`(?:, ?`(?:[^`]|``)+`)*\\))? AS (?P<def>.+)")

	columnTypeCanonicalSynonyms = map[string]string{
		"tinyint(4)":     "tinyint",
		"smallint(6)":    "smallint",
		"mediumint(9)":   "mediumint",
		"int(11)":        "int",
		"bigint(20)":     "bigint",
		"char(1)":        "char",
		"integer":        "int",
		"boolean":        "tinyint(1)",
		"decimal(10, 0)": "decimal",
		"dec":            "decimal",
	}

	temporalKeywordDefaultRe = regexp.MustCompile(`^(?i)CURRENT_(?:TIMESTAMP|DATE|TIME)(?:\(\d+\))?$`)
	onUpdateCurrentTSRe      = regexp.MustCompile(`(?i)on update CURRENT_TIMESTAMP(?:\((\d+)\))?`)
)

type semverTriple struct {
	major, minor, patch int
}

func parseSemver(v string) (semverTriple, error) {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return semverTriple{}, fmt.Errorf("invalid semantic version %q", v)
	}
	maj, err := strconv.Atoi(parts[0])
	if err != nil {
		return semverTriple{}, err
	}
	min, err := strconv.Atoi(parts[1])
	if err != nil {
		return semverTriple{}, err
	}
	pat, err := strconv.Atoi(parts[2])
	if err != nil {
		return semverTriple{}, err
	}
	return semverTriple{maj, min, pat}, nil
}

func (s semverTriple) atLeast(maj, min, pat int) bool {
	if s.major != maj {
		return s.major > maj
	}
	if s.minor != min {
		return s.minor > min
	}
	return s.patch >= pat
}

func isStockMySQL(versionSuffix string) bool {
	return !strings.Contains(versionSuffix, "MariaDB") &&
		!strings.Contains(versionSuffix, "OceanBase") &&
		!strings.Contains(versionSuffix, "TiDB")
}

// SyncInstance reads the server version, lower_case_table_names, user accounts
// with their global grants, and non-system databases.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	return syncSession(ctx, d, (*Driver).syncInstance)
}

func (d *Driver) syncInstance(ctx context.Context) (*driver.Instance, error) {
	version, _, err := d.getVersion(ctx)
	if err != nil {
		return nil, err
	}

	var lowerCaseTableNames int32
	if text, err := d.getServerVariable(ctx, "lower_case_table_names"); err == nil {
		if v, err := strconv.ParseInt(text, 10, 32); err == nil {
			lowerCaseTableNames = int32(v)
		}
	}

	roles := d.getInstanceRoles(ctx)

	query := `
		SELECT
			SCHEMA_NAME,
			DEFAULT_CHARACTER_SET_NAME,
			DEFAULT_COLLATION_NAME
		FROM information_schema.SCHEMATA
		WHERE LOWER(SCHEMA_NAME) NOT IN (` + systemDatabaseClause + `)
		ORDER BY SCHEMA_NAME`
	rows, err := d.q.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()

	var databases []*metadatapb.DatabaseSchemaMetadata
	for rows.Next() {
		database := &metadatapb.DatabaseSchemaMetadata{}
		if err := rows.Scan(&database.Name, &database.CharacterSet, &database.Collation); err != nil {
			return nil, err
		}
		databases = append(databases, database)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &driver.Instance{
		Version:             version,
		Databases:           databases,
		Roles:               roles,
		LowerCaseTableNames: lowerCaseTableNames,
		ForeignKeyChecks:    d.foreignKeyChecks(ctx),
	}, nil
}

// foreignKeyChecks reads foreign_key_checks on the syncing connection, nil
// when the server does not report it.
func (d *Driver) foreignKeyChecks(ctx context.Context) *bool {
	text, err := d.getServerVariable(ctx, "foreign_key_checks")
	if err != nil {
		return nil
	}
	on := strings.EqualFold(text, "ON") || text == "1"
	return &on
}

// SyncDatabase reads the full schema metadata of Config.Database, returning
// driver.ErrNotFound when that database does not exist on the server.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	meta, err := syncSession(ctx, d, (*Driver).syncDatabase)
	if err != nil {
		return nil, wrapSyncDatabaseErr(err)
	}
	return meta, nil
}

func (d *Driver) syncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	schemaMetadata := &metadatapb.SchemaMetadata{Name: ""}

	version, rest, err := d.getVersion(ctx)
	if err != nil {
		if d.engineVersion == "" {
			return nil, err
		}
		version, rest, err = parseVersion(d.engineVersion)
		if err != nil {
			return nil, err
		}
	}

	sv, err := parseSemver(version)
	if err != nil {
		return nil, fmt.Errorf("failed to parse MySQL version %s to semantic version: %w", version, err)
	}
	atLeast800 := sv.atLeast(8, 0, 0)
	atLeast803 := sv.atLeast(8, 0, 3)
	atLeast8013 := sv.atLeast(8, 0, 13)
	atLeast8016 := sv.atLeast(8, 0, 16)
	atLeast570 := sv.atLeast(5, 7, 0)
	isMariaDB := strings.Contains(rest, "MariaDB")
	stockMySQL := isStockMySQL(rest)

	binaryDefaultFmt := binaryDefaultVerbatim
	binaryDefaults := make(map[string]bool)
	if stockMySQL {
		if atLeast800 {
			binaryDefaultFmt = binaryDefaultHexNotation
		} else {
			binaryDefaultFmt = binaryDefaultRawBytes
		}
	}

	indexMap := make(map[string]map[string]*metadatapb.IndexMetadata)
	indexQuery := `
		SELECT
			TABLE_NAME,
			INDEX_NAME,
			COLUMN_NAME,
			COLLATION,
			IFNULL(SUB_PART, -1),
			'',
			SEQ_IN_INDEX,
			INDEX_TYPE,
			NON_UNIQUE,
			1,
			INDEX_COMMENT
		FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = ?
		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX`
	if atLeast8013 && !isMariaDB {
		indexQuery = `
			SELECT
				TABLE_NAME,
				INDEX_NAME,
				COLUMN_NAME,
				COLLATION,
				IFNULL(SUB_PART, -1),
				EXPRESSION,
				SEQ_IN_INDEX,
				INDEX_TYPE,
				NON_UNIQUE,
				CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END,
				INDEX_COMMENT
			FROM information_schema.STATISTICS
			WHERE TABLE_SCHEMA = ?
			ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX`
	}
	indexRows, err := d.q.QueryContext(ctx, indexQuery, d.databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", indexQuery, err)
	}
	defer indexRows.Close()
	for indexRows.Next() {
		var tableName, indexName, indexType, comment, expression string
		var columnName, expressionName, collation sql.NullString
		var position int
		var subPart int64
		var nonUnique, visible bool
		if err := indexRows.Scan(
			&tableName,
			&indexName,
			&columnName,
			&collation,
			&subPart,
			&expressionName,
			&position,
			&indexType,
			&nonUnique,
			&visible,
			&comment,
		); err != nil {
			return nil, err
		}
		if columnName.Valid {
			expression = columnName.String
		} else if expressionName.Valid {
			expression = fmt.Sprintf("(%s)", expressionName.String)
		}
		desc := collation.Valid && collation.String == "D"
		if _, ok := indexMap[tableName]; !ok {
			indexMap[tableName] = make(map[string]*metadatapb.IndexMetadata)
		}
		if _, ok := indexMap[tableName][indexName]; !ok {
			indexMap[tableName][indexName] = &metadatapb.IndexMetadata{
				Name:    indexName,
				Type:    indexType,
				Unique:  !nonUnique,
				Primary: indexName == "PRIMARY",
				Visible: visible,
				Comment: comment,
			}
		}
		idx := indexMap[tableName][indexName]
		idx.Expressions = append(idx.Expressions, expression)
		idx.KeyLength = append(idx.KeyLength, subPart)
		idx.Descending = append(idx.Descending, desc)
	}
	if err := indexRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", indexQuery, err)
	}

	columnMap := make(map[string][]*metadatapb.ColumnMetadata)
	sridSelect := "NULL"
	if atLeast803 && stockMySQL {
		sridSelect = "SRS_ID"
	}
	genSelect := "convert(GENERATION_EXPRESSION using BINARY)"
	if !atLeast570 {
		genSelect = "NULL"
	}
	columnQuery := fmt.Sprintf(`
		SELECT
			TABLE_NAME,
			IFNULL(COLUMN_NAME, ''),
			ORDINAL_POSITION,
			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
			IS_NULLABLE,
			COLUMN_TYPE,
			IFNULL(CHARACTER_SET_NAME, ''),
			IFNULL(COLLATION_NAME, ''),
			QUOTE(COLUMN_COMMENT),
			%s,
			EXTRA,
			%s
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = ?
		ORDER BY TABLE_NAME, ORDINAL_POSITION`, genSelect, sridSelect)
	columnRows, err := d.q.QueryContext(ctx, columnQuery, d.databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", columnQuery, err)
	}
	defer columnRows.Close()
	for columnRows.Next() {
		column := &metadatapb.ColumnMetadata{}
		var tableName, nullable, extra, tp string
		var defaultStr sql.NullString
		var generationExpr []byte
		var srid sql.NullInt64
		if err := columnRows.Scan(
			&tableName,
			&column.Name,
			&column.Position,
			&defaultStr,
			&nullable,
			&tp,
			&column.CharacterSet,
			&column.Collation,
			&column.Comment,
			&generationExpr,
			&extra,
			&srid,
		); err != nil {
			return nil, err
		}
		column.Comment = stripSingleQuote(column.Comment)
		nullableBool, err := convertYesNo(nullable)
		if err != nil {
			return nil, err
		}
		column.Type = canonicalColumnTypeSynonym(tp)
		column.Nullable = nullableBool
		setColumnMetadataDefault(column, defaultStr, nullableBool, extra, binaryDefaultFmt)
		if binaryDefaultFmt == binaryDefaultHexNotation && isBinaryFamilyColumnType(column.Type) && strings.HasPrefix(unquoteMySQLString(defaultStr.String), "0x") {
			binaryDefaults[tableName] = true
		}
		if srid.Valid {
			v := uint32(srid.Int64)
			column.Srid = &v
		}
		if stockMySQL && isInvisibleColumnExtra(extra) {
			column.IsInvisible = true
		}
		if stockMySQL && isNotSecondaryColumnExtra(extra) {
			column.NotSecondary = true
		}
		columnMap[tableName] = append(columnMap[tableName], column)

		text := string(generationExpr)
		if containsInvisibleChars(generationExpr) {
			if iso, err := utf8ToISO88591(text); err == nil {
				text = iso
			}
		}
		// MySQL 8.0 states the expression escaped as it does a CHECK_CLAUSE,
		// and 5.7 as the SQL text itself.
		if stockMySQL && atLeast800 {
			text = unescapeCheckClause(text)
		}
		upperExtra := strings.ToUpper(extra)
		if extra != "" && strings.Contains(upperExtra, virtualGenToken) && len(generationExpr) != 0 {
			column.Generation = &metadatapb.GenerationMetadata{
				Type:       metadatapb.GenerationMetadata_TYPE_VIRTUAL,
				Expression: text,
			}
		} else if extra != "" && strings.Contains(upperExtra, storedGenToken) && len(generationExpr) != 0 {
			column.Generation = &metadatapb.GenerationMetadata{
				Type:       metadatapb.GenerationMetadata_TYPE_STORED,
				Expression: text,
			}
		}
	}
	if err := columnRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", columnQuery, err)
	}

	checkMap := make(map[string][]*metadatapb.CheckConstraintMetadata)
	if atLeast8016 {
		checkQuery := getCheckConstraintQuery(isMariaDB)
		checkRows, err := d.q.QueryContext(ctx, checkQuery, d.databaseName)
		if err != nil {
			return nil, fmt.Errorf("failed to execute query %q: %w", checkQuery, err)
		}
		defer checkRows.Close()
		for checkRows.Next() {
			check := &metadatapb.CheckConstraintMetadata{}
			var tableName, enforced string
			if err := checkRows.Scan(&tableName, &check.Name, &check.Expression, &enforced); err != nil {
				return nil, err
			}
			check.Expression = unescapeCheckClause(check.Expression)
			check.NotEnforced = strings.EqualFold(enforced, "NO")
			checkMap[tableName] = append(checkMap[tableName], check)
		}
		if err := checkRows.Err(); err != nil {
			return nil, fmt.Errorf("failed to execute query %q: %w", checkQuery, err)
		}
	}

	viewMap := make(map[string]*metadatapb.ViewMetadata)
	var viewNames []string
	const viewQuery = `
		SELECT
			TABLE_NAME,
			VIEW_DEFINITION
		FROM information_schema.VIEWS
		WHERE TABLE_SCHEMA = ?
		ORDER BY TABLE_NAME`
	viewRows, err := d.q.QueryContext(ctx, viewQuery, d.databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", viewQuery, err)
	}
	defer viewRows.Close()
	for viewRows.Next() {
		view := &metadatapb.ViewMetadata{}
		if err := viewRows.Scan(&view.Name, &view.Definition); err != nil {
			return nil, err
		}
		view.Columns = columnMap[view.Name]
		viewMap[view.Name] = view
		viewNames = append(viewNames, view.Name)
	}
	if err := viewRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", viewQuery, err)
	}
	if err := d.showCreate(ctx, "VIEW", viewNames, func(i int, createView string) {
		def, algorithm, sqlSecurity, checkOption := parseShowCreateView(createView)
		v := viewMap[viewNames[i]]
		if def != "" {
			v.Definition = def
		}
		if algorithm != "" {
			v.Algorithm = algorithm
		}
		if sqlSecurity != "" {
			v.SqlSecurity = sqlSecurity
		}
		if checkOption != "" {
			v.CheckOption = checkOption
		}
	}); err != nil {
		return nil, err
	}

	triggerMap, err := d.getTriggerList(ctx, d.databaseName)
	if err != nil {
		return nil, err
	}

	events, err := d.getEventList(ctx, d.databaseName)
	if err != nil {
		return nil, err
	}
	schemaMetadata.Events = events

	foreignKeysMap, err := d.getForeignKeyList(ctx, d.databaseName)
	if err != nil {
		return nil, err
	}

	partitionTables, err := d.listPartitionTables(ctx, d.databaseName)
	if err != nil {
		return nil, err
	}

	functions, procedures, err := d.syncRoutines(ctx, d.databaseName)
	if err != nil {
		return nil, err
	}
	schemaMetadata.Functions = functions
	schemaMetadata.Procedures = procedures

	const tableQuery = `
		SELECT
			TABLES.TABLE_NAME,
			TABLES.TABLE_TYPE,
			IFNULL(TABLES.ENGINE, ''),
			IFNULL(TABLES.TABLE_COLLATION, ''),
			IFNULL(TABLES.TABLE_ROWS, 0),
			IFNULL(TABLES.DATA_LENGTH, 0),
			IFNULL(TABLES.INDEX_LENGTH, 0),
			IFNULL(TABLES.DATA_FREE, 0),
			IFNULL(TABLES.CREATE_OPTIONS, ''),
			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
			IFNULL(CCSA.CHARACTER_SET_NAME, '')
		FROM information_schema.TABLES TABLES
		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
		WHERE TABLE_SCHEMA = ?
		ORDER BY TABLE_NAME`
	tableRows, err := d.q.QueryContext(ctx, tableQuery, d.databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", tableQuery, err)
	}
	defer tableRows.Close()
	for tableRows.Next() {
		var tableName, tableType, engine, collation, createOptions, comment, charset string
		var rowCount, dataSize, indexSize, dataFree int64
		if err := tableRows.Scan(
			&tableName,
			&tableType,
			&engine,
			&collation,
			&rowCount,
			&dataSize,
			&indexSize,
			&dataFree,
			&createOptions,
			&comment,
			&charset,
		); err != nil {
			return nil, err
		}
		comment = stripSingleQuote(comment)

		switch tableType {
		case baseTableType:
			tableMetadata := &metadatapb.TableMetadata{
				Name:             tableName,
				Columns:          columnMap[tableName],
				ForeignKeys:      foreignKeysMap[tableName],
				Engine:           engine,
				Collation:        collation,
				RowCount:         rowCount,
				DataSize:         dataSize,
				IndexSize:        indexSize,
				DataFree:         dataFree,
				CreateOptions:    createOptions,
				Comment:          comment,
				Partitions:       partitionTables[tableName],
				CheckConstraints: checkMap[tableName],
				Charset:          charset,
				Triggers:         triggerMap[tableName],
			}
			if indexes, ok := indexMap[tableName]; ok {
				indexNames := make([]string, 0, len(indexes))
				for indexName := range indexes {
					indexNames = append(indexNames, indexName)
				}
				slices.Sort(indexNames)
				for _, indexName := range indexNames {
					tableMetadata.Indexes = append(tableMetadata.Indexes, indexes[indexName])
				}
			}
			schemaMetadata.Tables = append(schemaMetadata.Tables, tableMetadata)
		case viewTableType:
			if view, ok := viewMap[tableName]; ok {
				schemaMetadata.Views = append(schemaMetadata.Views, view)
			}
		}
	}
	if err := tableRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", tableQuery, err)
	}
	_ = tableRows.Close()
	if err := d.reconcileTablesFromShowCreate(ctx, d.databaseName, schemaMetadata.Tables, atLeast803 && !isMariaDB, binaryDefaults); err != nil {
		return nil, err
	}

	databaseMetadata := &metadatapb.DatabaseSchemaMetadata{
		Name:    d.databaseName,
		Schemas: []*metadatapb.SchemaMetadata{schemaMetadata},
	}
	const databaseQuery = `
		SELECT
			DEFAULT_CHARACTER_SET_NAME,
			DEFAULT_COLLATION_NAME
		FROM information_schema.SCHEMATA
		WHERE SCHEMA_NAME = ?`
	if err := d.q.QueryRowContext(ctx, databaseQuery, d.databaseName).Scan(
		&databaseMetadata.CharacterSet,
		&databaseMetadata.Collation,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("database %q: %w", d.databaseName, driver.ErrNotFound)
		}
		return nil, err
	}
	return databaseMetadata, nil
}

// getEventList reads events from information_schema.EVENTS, except the body:
// EVENT_DEFINITION unescapes the body's string literals (mysql:8.0.46,
// mariadb:11.4.13), and SHOW CREATE EVENT keeps it as written.
func (d *Driver) getEventList(ctx context.Context, databaseName string) ([]*metadatapb.EventMetadata, error) {
	// A caller may open its connection with parseTime, which returns a temporal
	// column as a time.Time; the cast keeps the scan on a string.
	const listEventsQuery = `
	SELECT
		EVENT_NAME,
		DEFINER,
		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
		IFNULL(INTERVAL_VALUE, ''),
		IFNULL(INTERVAL_FIELD, ''),
		IFNULL(CAST(STARTS AS CHAR), ''),
		IFNULL(CAST(ENDS AS CHAR), ''),
		STATUS,
		ON_COMPLETION,
		EVENT_COMMENT,
		TIME_ZONE,
		SQL_MODE,
		CHARACTER_SET_CLIENT,
		COLLATION_CONNECTION
	FROM INFORMATION_SCHEMA.EVENTS
	WHERE EVENT_SCHEMA = ?
	ORDER BY EVENT_NAME ASC;
	`
	rows, err := d.q.QueryContext(ctx, listEventsQuery, databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", listEventsQuery, err)
	}
	defer rows.Close()

	var listed []*metadatapb.EventMetadata
	var names []string
	for rows.Next() {
		event := &metadatapb.EventMetadata{}
		var status, onCompletion string
		if err := rows.Scan(
			&event.Name,
			&event.Definer,
			&event.ExecuteAt,
			&event.IntervalValue,
			&event.IntervalField,
			&event.Starts,
			&event.Ends,
			&status,
			&onCompletion,
			&event.Comment,
			&event.TimeZone,
			&event.SqlMode,
			&event.CharacterSetClient,
			&event.CollationConnection,
		); err != nil {
			return nil, err
		}
		// The value of a compound unit is stated with its quotes: '1:30'.
		event.IntervalValue = strings.Trim(event.IntervalValue, "'")
		event.Status = eventStatus(status)
		event.OnCompletionPreserve = onCompletion == "PRESERVE"
		listed = append(listed, event)
		names = append(names, event.Name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", listEventsQuery, err)
	}
	_ = rows.Close()

	var events []*metadatapb.EventMetadata
	if err := d.showCreate(ctx, "EVENT", names, func(i int, statement string) {
		event := listed[i]
		var unread string
		if event.Body, unread = catalog.EventBody(statement); unread != "" {
			slog.Warn("cannot read a clause of an event, no dump can write it", slog.String("database", databaseName), slog.String("event", event.Name), slog.String("clause", unread))
		}
		events = append(events, event)
	}); err != nil {
		return nil, err
	}
	return events, nil
}

// eventStatus reads the STATUS of information_schema.EVENTS, whose third value
// is SLAVESIDE_DISABLED, or REPLICA_SIDE_DISABLED from MySQL 8.4.
func eventStatus(status string) metadatapb.EventMetadata_Status {
	switch {
	case status == "ENABLED":
		return metadatapb.EventMetadata_STATUS_ENABLED
	case strings.HasSuffix(status, "SIDE_DISABLED"):
		return metadatapb.EventMetadata_STATUS_REPLICA_DISABLED
	default:
		// A status of a newer release: an event left off does less harm than one
		// turned on.
		return metadatapb.EventMetadata_STATUS_DISABLED
	}
}

func (d *Driver) getTriggerList(ctx context.Context, databaseName string) (map[string][]*metadatapb.TriggerMetadata, error) {
	const triggersQuery = `
	SELECT
		TRIGGER_NAME,
		EVENT_OBJECT_TABLE,
		EVENT_MANIPULATION,
		ACTION_TIMING,
		ACTION_STATEMENT,
		SQL_MODE,
		CHARACTER_SET_CLIENT,
		COLLATION_CONNECTION
	FROM INFORMATION_SCHEMA.TRIGGERS
	WHERE EVENT_OBJECT_SCHEMA = ?
	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
	`
	rows, err := d.q.QueryContext(ctx, triggersQuery, databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", triggersQuery, err)
	}
	defer rows.Close()

	triggerMap := make(map[string][]*metadatapb.TriggerMetadata)
	var quoted []*metadatapb.TriggerMetadata
	var quotedNames []string
	for rows.Next() {
		var name, table, event, timing, statement, sqlMode, charsetClient, collationConnection string
		if err := rows.Scan(&name, &table, &event, &timing, &statement, &sqlMode, &charsetClient, &collationConnection); err != nil {
			return nil, err
		}
		trigger := &metadatapb.TriggerMetadata{
			Name:                name,
			Event:               event,
			Timing:              timing,
			Body:                statement,
			SqlMode:             sqlMode,
			CharacterSetClient:  charsetClient,
			CollationConnection: collationConnection,
		}
		triggerMap[table] = append(triggerMap[table], trigger)
		// ACTION_STATEMENT unescapes the body's string literals: ' it''s'
		// reads back as ' it's' (mysql:8.0.46). SHOW CREATE TRIGGER keeps the
		// statement as written, so a body that can hold a literal is read there.
		if strings.ContainsAny(statement, `'"\`) {
			quoted = append(quoted, trigger)
			quotedNames = append(quotedNames, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", triggersQuery, err)
	}
	_ = rows.Close()
	if err := d.showCreate(ctx, "TRIGGER", quotedNames, func(i int, statement string) {
		if body := triggerBody(statement); body != "" {
			quoted[i].Body = body
		}
	}); err != nil {
		return nil, err
	}
	return triggerMap, nil
}

// triggerBody returns the body of a trigger's original statement, or "" when
// that statement does not parse.
func triggerBody(statement string) string {
	list, err := mysqlparser.Parse(statement)
	if err != nil || list == nil || len(list.Items) != 1 {
		return ""
	}
	stmt, ok := list.Items[0].(*mysqlast.CreateTriggerStmt)
	if !ok {
		return ""
	}
	return strings.TrimSpace(stmt.BodyText)
}

func (d *Driver) syncRoutines(ctx context.Context, databaseName string) ([]*metadatapb.FunctionMetadata, []*metadatapb.ProcedureMetadata, error) {
	const routinesQuery = `
		SELECT
			ROUTINE_NAME,
			ROUTINE_TYPE,
			SQL_MODE,
			CHARACTER_SET_CLIENT,
			COLLATION_CONNECTION,
			DATABASE_COLLATION,
			IFNULL(ROUTINE_COMMENT, '')
		FROM
			INFORMATION_SCHEMA.ROUTINES
		WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE IN ('FUNCTION', 'PROCEDURE')
		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
	`
	rows, err := d.q.QueryContext(ctx, routinesQuery, databaseName)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to execute query %q: %w", routinesQuery, err)
	}
	defer rows.Close()

	type routineRow struct {
		name, routineType, comment                             string
		sqlMode, charsetClient, collationConn, databaseCollate string
	}
	var rawRoutines []routineRow
	for rows.Next() {
		var name, routineType, comment string
		var sqlMode, charsetClient, collationConn, databaseCollate sql.NullString
		if err := rows.Scan(&name, &routineType, &sqlMode, &charsetClient, &collationConn, &databaseCollate, &comment); err != nil {
			return nil, nil, err
		}
		rawRoutines = append(rawRoutines, routineRow{
			name:            name,
			routineType:     routineType,
			comment:         comment,
			sqlMode:         sqlMode.String,
			charsetClient:   charsetClient.String,
			collationConn:   collationConn.String,
			databaseCollate: databaseCollate.String,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("failed to execute query %q: %w", routinesQuery, err)
	}
	// Close routineRows before running SHOW CREATE on a 1-connection pool (tape).
	_ = rows.Close()

	var functions []*metadatapb.FunctionMetadata
	var procedures []*metadatapb.ProcedureMetadata
	var functionNames, procedureNames []string
	for _, r := range rawRoutines {
		if strings.EqualFold(r.routineType, "PROCEDURE") {
			procedureNames = append(procedureNames, r.name)
			procedures = append(procedures, &metadatapb.ProcedureMetadata{
				Name:                r.name,
				SqlMode:             r.sqlMode,
				CharacterSetClient:  r.charsetClient,
				CollationConnection: r.collationConn,
				DatabaseCollation:   r.databaseCollate,
				Comment:             r.comment,
			})
		} else {
			functionNames = append(functionNames, r.name)
			functions = append(functions, &metadatapb.FunctionMetadata{
				Name:                r.name,
				SqlMode:             r.sqlMode,
				CharacterSetClient:  r.charsetClient,
				CollationConnection: r.collationConn,
				DatabaseCollation:   r.databaseCollate,
				Comment:             r.comment,
			})
		}
	}
	if err := d.showCreate(ctx, "FUNCTION", functionNames, func(i int, f string) {
		functions[i].Definition = stripReturnsCharset(routineDefinition(f, " FUNCTION "), functions[i].DatabaseCollation)
	}); err != nil {
		return nil, nil, err
	}
	if err := d.showCreate(ctx, "PROCEDURE", procedureNames, func(i int, p string) {
		procedures[i].Definition = routineDefinition(p, " PROCEDURE ")
	}); err != nil {
		return nil, nil, err
	}
	return functions, procedures, nil
}

// routineDefinition drops what SHOW CREATE writes between CREATE and the
// routine's kind, its DEFINER.
func routineDefinition(statement, kind string) string {
	if idx := strings.Index(statement, kind); idx >= 0 {
		return "CREATE" + statement[idx:]
	}
	return statement
}

// parseShowCreateView reads a view's query and options from its SHOW CREATE
// VIEW statement.
func parseShowCreateView(createView string) (def, algorithm, sqlSecurity, checkOption string) {
	def, _ = getViewDefFromCreateView(createView)
	if list, parseErr := mysqlparser.Parse(createView); parseErr == nil && list != nil && len(list.Items) == 1 {
		if stmt, ok := list.Items[0].(*mysqlast.CreateViewStmt); ok {
			algorithm = strings.ToUpper(stmt.Algorithm)
			sqlSecurity = strings.ToUpper(stmt.SqlSecurity)
			// The server states its defaults too.
			if algorithm == "UNDEFINED" {
				algorithm = ""
			}
			if sqlSecurity == "DEFINER" {
				sqlSecurity = ""
			}
			checkOption = strings.ToUpper(stmt.CheckOption)
			if def != "" && checkOption != "" {
				def = stripViewCheckOptionSuffix(def)
			}
		}
	}
	return def, algorithm, sqlSecurity, checkOption
}

func stripViewCheckOptionSuffix(def string) string {
	trimmed := strings.TrimSpace(def)
	upper := strings.ToUpper(trimmed)
	for _, suffix := range []string{
		" WITH CASCADED CHECK OPTION",
		" WITH LOCAL CHECK OPTION",
		" WITH CHECK OPTION",
	} {
		if strings.HasSuffix(upper, suffix) {
			return strings.TrimSpace(trimmed[:len(trimmed)-len(suffix)])
		}
	}
	return def
}

func getViewDefFromCreateView(createView string) (string, error) {
	matches := viewDefMatcher.FindStringSubmatch(createView)
	if len(matches) == 0 {
		return "", fmt.Errorf("failed to match view definition, %s", createView)
	}
	for i, name := range viewDefMatcher.SubexpNames() {
		if name == "def" && i < len(matches) {
			return matches[i], nil
		}
	}
	return "", fmt.Errorf("failed to match view definition, %s", createView)
}

func (d *Driver) listPartitionTables(ctx context.Context, databaseName string) (map[string][]*metadatapb.TablePartitionMetadata, error) {
	const query = `
		SELECT
			TABLE_NAME,
			PARTITION_NAME,
			SUBPARTITION_NAME,
			PARTITION_METHOD,
			SUBPARTITION_METHOD,
			PARTITION_EXPRESSION,
			SUBPARTITION_EXPRESSION,
			PARTITION_DESCRIPTION,
			PARTITION_COMMENT
		FROM INFORMATION_SCHEMA.PARTITIONS
		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
	`
	rows, err := d.q.QueryContext(ctx, query, databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()

	type partitionKey struct {
		tableName     string
		partitionName string
	}
	partitionMap := make(map[partitionKey]int)
	result := make(map[string][]*metadatapb.TablePartitionMetadata)

	for rows.Next() {
		var tableName, partitionName, partitionMethod string
		var subpartitionName, subpartitionMethod, subpartitionExpression, partitionExpression, partitionDescription, partitionComment sql.NullString
		if err := rows.Scan(
			&tableName,
			&partitionName,
			&subpartitionName,
			&partitionMethod,
			&subpartitionMethod,
			&partitionExpression,
			&subpartitionExpression,
			&partitionDescription,
			&partitionComment,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		pk := partitionKey{tableName: tableName, partitionName: partitionName}
		if _, ok := partitionMap[pk]; !ok {
			tp := convertPartitionType(partitionMethod)
			if tp == metadatapb.TablePartitionMetadata_TYPE_UNSPECIFIED {
				continue
			}
			partition := &metadatapb.TablePartitionMetadata{
				Name:          partitionName,
				Type:          tp,
				Expression:    backtickColumnList(partitionMethod, partitionExpression.String),
				Value:         partitionDescription.String,
				Comment:       partitionComment.String,
				Subpartitions: []*metadatapb.TablePartitionMetadata{},
			}
			partitionMap[pk] = len(result[tableName])
			result[tableName] = append(result[tableName], partition)
		}
		if subpartitionName.Valid {
			tp := convertPartitionType(subpartitionMethod.String)
			if tp == metadatapb.TablePartitionMetadata_TYPE_UNSPECIFIED {
				continue
			}
			sub := &metadatapb.TablePartitionMetadata{
				Name:          subpartitionName.String,
				Type:          tp,
				Expression:    backtickColumnList(subpartitionMethod.String, subpartitionExpression.String),
				Comment:       partitionComment.String,
				Subpartitions: []*metadatapb.TablePartitionMetadata{},
			}
			if idx, ok := partitionMap[pk]; ok {
				result[tableName][idx].Subpartitions = append(result[tableName][idx].Subpartitions, sub)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan row: %w", err)
	}
	_ = rows.Close()
	for _, partitions := range result {
		for _, p := range partitions {
			p.Comment = subpartitionedComment(p)
		}
	}

	tableNames := make([]string, 0, len(result))
	for tbl, parts := range result {
		if len(parts) > 0 {
			tableNames = append(tableNames, tbl)
		}
	}
	slices.Sort(tableNames)

	if err := d.showCreate(ctx, "TABLE", tableNames, func(i int, createTable string) {
		partitions := result[tableNames[i]]
		details := parsePartitionDetails(createTable)
		partitionNum, subPartitionNum, partTablespaces, subPartTablespaces := details.partitions, details.subpartitions, details.partTablespaces, details.subPartTablespaces
		for _, p := range partitions {
			if partitionNum != 0 {
				p.UseDefault = strconv.Itoa(partitionNum)
			}
			// KEY partitioning's ALGORITHM is only in SHOW CREATE TABLE:
			// PARTITION BY KEY ALGORITHM=1 maps rows as MySQL 5.1 did.
			p.Algorithm = int32(details.algorithm)
			p.Clauses = details.partClauses[strings.ToLower(p.Name)]
			if ts := partTablespaces[strings.ToLower(p.Name)]; ts != "" {
				p.Tablespace = proto.String(ts)
			}
			for _, sp := range p.Subpartitions {
				if subPartitionNum != 0 {
					sp.UseDefault = strconv.Itoa(subPartitionNum)
				}
				sp.Algorithm = int32(details.subAlgorithm)
				sp.Clauses = details.subPartClauses[strings.ToLower(sp.Name)]
				if ts := subPartTablespaces[strings.ToLower(sp.Name)]; ts != "" {
					sp.Tablespace = proto.String(ts)
				}
			}
		}
	}); err != nil {
		return nil, err
	}
	return result, nil
}

// backtickColumnList quotes the columns of a KEY or COLUMNS partitioning in
// backticks. The server stores that list as the creating session quoted it,
// so a table created under ANSI_QUOTES reads back as "a","b".
func backtickColumnList(method, list string) string {
	if !strings.Contains(method, "KEY") && !strings.Contains(method, "COLUMNS") {
		return list
	}
	var b strings.Builder
	for i := 0; i < len(list); i++ {
		q := list[i]
		if q != '"' && q != '`' {
			b.WriteByte(q)
			continue
		}
		var name strings.Builder
		for i++; i < len(list); i++ {
			if list[i] == q {
				if i+1 < len(list) && list[i+1] == q {
					i++
				} else {
					break
				}
			}
			name.WriteByte(list[i])
		}
		b.WriteString(quoteBacktick(name.String()))
	}
	return b.String()
}

// subpartitionedComment returns the comment of a partition. Each row of
// information_schema.PARTITIONS is a subpartition of a subpartitioned table,
// and MySQL keeps a partition's COMMENT only as the comment of each of its
// subpartitions that names none, so a partition has a comment of its own
// only when all its subpartitions share one.
func subpartitionedComment(p *metadatapb.TablePartitionMetadata) string {
	if len(p.Subpartitions) == 0 {
		return p.Comment
	}
	for _, sp := range p.Subpartitions[1:] {
		if sp.Comment != p.Subpartitions[0].Comment {
			return ""
		}
	}
	return p.Subpartitions[0].Comment
}

func parsePartitionCounts(createTable string) (partitions, subpartitions int) {
	d := parsePartitionDetails(createTable)
	return d.partitions, d.subpartitions
}

// partitionDetails is what SHOW CREATE TABLE states about partitioning that
// information_schema.PARTITIONS does not: the PARTITIONS and SUBPARTITIONS
// counts, KEY partitioning's ALGORITHM, and each partition's TABLESPACE, MAX_ROWS
// and MIN_ROWS.
type partitionDetails struct {
	partitions, subpartitions int
	algorithm, subAlgorithm   int
	partTablespaces           map[string]string
	subPartTablespaces        map[string]string
	partClauses               map[string][]string
	subPartClauses            map[string][]string
}

// parsePartitionDetails extracts partitionDetails from SHOW CREATE TABLE.
func parsePartitionDetails(createTable string) partitionDetails {
	list, err := mysqlparser.Parse(createTable)
	if err != nil || list == nil || len(list.Items) != 1 {
		return partitionDetails{}
	}
	stmt, ok := list.Items[0].(*mysqlast.CreateTableStmt)
	if !ok || stmt.Partitions == nil {
		return partitionDetails{}
	}
	partTablespaces := make(map[string]string)
	subPartTablespaces := make(map[string]string)
	partClauses := make(map[string][]string)
	subPartClauses := make(map[string][]string)
	for _, pd := range stmt.Partitions.Partitions {
		if pd == nil {
			continue
		}
		partClauses[strings.ToLower(pd.Name)] = partitionRowCounts(createTable, pd.Options)
		for _, opt := range pd.Options {
			if strings.EqualFold(opt.Name, "TABLESPACE") && opt.Value != "" {
				partTablespaces[strings.ToLower(pd.Name)] = opt.Value
			}
		}
		for _, spd := range pd.SubPartitions {
			if spd == nil {
				continue
			}
			subPartClauses[strings.ToLower(spd.Name)] = partitionRowCounts(createTable, spd.Options)
			for _, opt := range spd.Options {
				if strings.EqualFold(opt.Name, "TABLESPACE") && opt.Value != "" {
					subPartTablespaces[strings.ToLower(spd.Name)] = opt.Value
				}
			}
		}
	}
	return partitionDetails{
		partitions:         stmt.Partitions.NumParts,
		subpartitions:      stmt.Partitions.NumSubParts,
		algorithm:          stmt.Partitions.Algorithm,
		subAlgorithm:       stmt.Partitions.SubPartAlgo,
		partTablespaces:    partTablespaces,
		subPartTablespaces: subPartTablespaces,
		partClauses:        partClauses,
		subPartClauses:     subPartClauses,
	}
}

// partitionRowCounts is a partition's MAX_ROWS and MIN_ROWS as SHOW CREATE
// TABLE states them.
func partitionRowCounts(createTable string, options []*mysqlast.TableOption) []string {
	var clauses []string
	for _, opt := range options {
		if strings.EqualFold(opt.Name, "MAX_ROWS") || strings.EqualFold(opt.Name, "MIN_ROWS") {
			clauses = append(clauses, createTable[opt.Loc.Start:opt.Loc.End])
		}
	}
	return clauses
}

// reconcileTablesFromShowCreate reads what only SHOW CREATE TABLE states
// about a table: the general tablespace it was put in, each index's
// KEY_BLOCK_SIZE, each FULLTEXT key's WITH PARSER plugin. binaryDefaults are
// the tables with a binary default that is not empty, whose COLUMN_DEFAULT
// MySQL 8.0 cuts at the first NUL byte. A query per table is a lot on a large
// database, so it asks only for the tables that can carry them. On
// mysql:8.0.46 an index shows KEY_BLOCK_SIZE only on a non-InnoDB table or
// one whose own KEY_BLOCK_SIZE is in CREATE_OPTIONS, and a table shows
// TABLESPACE when InnoDB keeps it in a general tablespace or innodb_system.
// TABLESPACE innodb_file_per_table, which SHOW CREATE TABLE also shows, puts
// the table where InnoDB puts it anyway, and is not looked for.
//
// Before MySQL 8.0.3 the tables in a shared tablespace are not looked up.
func (d *Driver) reconcileTablesFromShowCreate(ctx context.Context, databaseName string, tables []*metadatapb.TableMetadata, hasInnoDBTablesView bool, binaryDefaults map[string]bool) error {
	var own map[string]bool
	if hasInnoDBTablesView {
		var err error
		if own, err = d.tablesWithOwnTablespace(ctx, databaseName); err != nil {
			return err
		}
	}
	var candidates []*metadatapb.TableMetadata
	var names []string
	for _, t := range tables {
		if showCreateCandidate(t, own) || binaryDefaults[t.Name] {
			candidates = append(candidates, t)
			names = append(names, t.Name)
		}
	}
	return d.showCreate(ctx, "TABLE", names, func(i int, createTable string) {
		t := candidates[i]
		list, err := mysqlparser.Parse(createTable)
		if err != nil || list == nil || len(list.Items) != 1 {
			return
		}
		stmt, ok := list.Items[0].(*mysqlast.CreateTableStmt)
		if !ok {
			return
		}
		for _, opt := range stmt.Options {
			if opt != nil && strings.EqualFold(opt.Name, "TABLESPACE") {
				t.Tablespace = opt.Value
			}
		}
		if binaryDefaults[t.Name] {
			setBinaryDefaults(t, stmt.Columns)
		}
		byName := make(map[string]*metadatapb.IndexMetadata, len(t.Indexes))
		for _, idx := range t.Indexes {
			byName[strings.ToLower(idx.Name)] = idx
		}
		for _, con := range stmt.Constraints {
			if con == nil {
				continue
			}
			name := con.Name
			if con.Type == mysqlast.ConstrPrimaryKey {
				name = "PRIMARY"
			}
			idx := byName[strings.ToLower(name)]
			if idx == nil {
				continue
			}
			for _, opt := range con.IndexOptions {
				switch {
				case opt == nil:
				case strings.EqualFold(opt.Name, "KEY_BLOCK_SIZE"):
					switch n := opt.Value.(type) {
					case *mysqlast.IntLit:
						idx.KeyBlockSize = n.Value
					}
				case strings.EqualFold(opt.Name, "PARSER"):
					if n, ok := opt.Value.(*mysqlast.StringLit); ok {
						idx.Parser = n.Value
					}
				}
			}
		}
	})
}

// tablesWithOwnTablespace is the names of the database's tables InnoDB keeps in
// a file-per-table tablespace, which is named db/table: an InnoDB table that is
// not among them is in a general tablespace or in innodb_system. FILES is read
// by its index on the tablespace's name, where INNODB_TABLES opens every table
// of the server to answer for one database. The range is that of the names
// starting with the database's: LIKE would read a _ in it as any character, and
// so its sibling databases too. A name InnoDB spells in another case than the
// table's is not matched, and the table is looked up for nothing. Reading FILES
// needs the PROCESS privilege; without it the set is nil, and no table is
// looked up for its tablespace.
func (d *Driver) tablesWithOwnTablespace(ctx context.Context, databaseName string) (map[string]bool, error) {
	const query = `
		SELECT TABLESPACE_NAME
		FROM information_schema.FILES
		WHERE TABLESPACE_NAME >= CONCAT(?, '/') AND TABLESPACE_NAME < CONCAT(?, '0')`
	rows, err := d.q.QueryContext(ctx, query, databaseName, databaseName)
	if err != nil {
		var mysqlErr *gomysql.MySQLError
		if errors.As(err, &mysqlErr) && (mysqlErr.Number == 1227 || mysqlErr.Number == 1142) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()
	own := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		if table, ok := strings.CutPrefix(name, databaseName+"/"); ok {
			own[table] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return own, nil
}

// setBinaryDefaults takes each binary column's default from defs, the columns
// SHOW CREATE TABLE states: 'ab\0c', or 0xFF00 where it is not text.
func setBinaryDefaults(t *metadatapb.TableMetadata, defs []*mysqlast.ColumnDef) {
	for _, def := range defs {
		i := slices.IndexFunc(t.Columns, func(c *metadatapb.ColumnMetadata) bool { return c.Name == def.Name })
		if i < 0 || !isBinaryFamilyColumnType(t.Columns[i].Type) {
			continue
		}
		var value string
		format := binaryDefaultRawBytes
		switch lit := def.DefaultValue.(type) {
		case *mysqlast.StringLit:
			value = lit.Value
		case *mysqlast.HexLit:
			value, format = lit.Value, binaryDefaultHexNotation
		default:
			continue
		}
		if text, ok := canonicalBinaryDefault(value, t.Columns[i].Type, format); ok {
			t.Columns[i].Default = text
		}
	}
}

// showCreateCandidate reports whether SHOW CREATE TABLE may state a
// tablespace or an index KEY_BLOCK_SIZE the sync otherwise misses.
func showCreateCandidate(t *metadatapb.TableMetadata, own map[string]bool) bool {
	if strings.Contains(strings.ToLower(t.CreateOptions), "key_block_size") {
		return true
	}
	if t.Engine != "" && !strings.EqualFold(t.Engine, "InnoDB") && len(t.Indexes) > 0 {
		return true
	}
	// Only SHOW CREATE TABLE names a FULLTEXT key's WITH PARSER plugin.
	for _, idx := range t.Indexes {
		if strings.EqualFold(idx.Type, "FULLTEXT") {
			return true
		}
	}
	// Each partition has a tablespace of its own, named after it.
	return own != nil && strings.EqualFold(t.Engine, "InnoDB") && len(t.Partitions) == 0 && !own[t.Name]
}

func convertPartitionType(tp string) metadatapb.TablePartitionMetadata_Type {
	switch strings.ToUpper(tp) {
	case "RANGE":
		return metadatapb.TablePartitionMetadata_RANGE
	case "RANGE COLUMNS":
		return metadatapb.TablePartitionMetadata_RANGE_COLUMNS
	case "LIST":
		return metadatapb.TablePartitionMetadata_LIST
	case "LIST COLUMNS":
		return metadatapb.TablePartitionMetadata_LIST_COLUMNS
	case "HASH":
		return metadatapb.TablePartitionMetadata_HASH
	case "KEY":
		return metadatapb.TablePartitionMetadata_KEY
	case "LINEAR HASH":
		return metadatapb.TablePartitionMetadata_LINEAR_HASH
	case "LINEAR KEY":
		return metadatapb.TablePartitionMetadata_LINEAR_KEY
	default:
		return metadatapb.TablePartitionMetadata_TYPE_UNSPECIFIED
	}
}

func (d *Driver) getForeignKeyList(ctx context.Context, databaseName string) (map[string][]*metadatapb.ForeignKeyMetadata, error) {
	const fkQuery = `
		SELECT
			TABLE_NAME,
			CONSTRAINT_NAME,
			REFERENCED_TABLE_NAME,
			DELETE_RULE,
			UPDATE_RULE,
			MATCH_OPTION
		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
		WHERE CONSTRAINT_SCHEMA = ?;
	`
	const kcuQuery = `
		SELECT
			TABLE_SCHEMA,
			TABLE_NAME,
			CONSTRAINT_NAME,
			COLUMN_NAME,
			REFERENCED_TABLE_SCHEMA,
			REFERENCED_COLUMN_NAME
		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
	`

	type fkKey struct{ table, name string }
	fkRows, err := d.q.QueryContext(ctx, fkQuery, databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", fkQuery, err)
	}
	defer fkRows.Close()
	fkMap := make(map[fkKey]*metadatapb.ForeignKeyMetadata)
	for fkRows.Next() {
		var tableName string
		var fk metadatapb.ForeignKeyMetadata
		if err := fkRows.Scan(&tableName, &fk.Name, &fk.ReferencedTable, &fk.OnDelete, &fk.OnUpdate, &fk.MatchType); err != nil {
			return nil, err
		}
		fkMap[fkKey{tableName, fk.Name}] = &fk
	}
	if err := fkRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", fkQuery, err)
	}

	kcuRows, err := d.q.QueryContext(ctx, kcuQuery, databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", kcuQuery, err)
	}
	defer kcuRows.Close()
	for kcuRows.Next() {
		var tableSchema, tableName, fkName, column, referencedSchema, referencedColumn string
		if err := kcuRows.Scan(&tableSchema, &tableName, &fkName, &column, &referencedSchema, &referencedColumn); err != nil {
			return nil, err
		}
		if fk, ok := fkMap[fkKey{tableName, fkName}]; ok {
			if referencedSchema != tableSchema {
				fk.ReferencedSchema = referencedSchema
			}
			fk.Columns = append(fk.Columns, column)
			fk.ReferencedColumns = append(fk.ReferencedColumns, referencedColumn)
		}
	}
	if err := kcuRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", kcuQuery, err)
	}

	result := make(map[string][]*metadatapb.ForeignKeyMetadata)
	for key, fk := range fkMap {
		result[key.table] = append(result[key.table], fk)
	}
	for tbl := range result {
		slices.SortFunc(result[tbl], func(a, b *metadatapb.ForeignKeyMetadata) int {
			return strings.Compare(a.Name, b.Name)
		})
	}
	return result, nil
}

func canonicalColumnTypeSynonym(columnType string) string {
	if canonical, ok := columnTypeCanonicalSynonyms[strings.ToLower(columnType)]; ok {
		return canonical
	}
	return columnType
}

// unescapeCheckClause undoes the backslash escaping information_schema puts on
// CHECK_CLAUSE: mysql:8.0.46 reports CHECK (k <> 'it”s') as
// (`k` <> _utf8mb4\'it\\\'s\'), where SHOW CREATE TABLE has _utf8mb4'it\'s'.
func unescapeCheckClause(clause string) string {
	var b strings.Builder
	for i := 0; i < len(clause); i++ {
		if clause[i] == '\\' && i+1 < len(clause) {
			i++
		}
		b.WriteByte(clause[i])
	}
	return b.String()
}

func getCheckConstraintQuery(isMariaDB bool) string {
	if isMariaDB {
		return `
			SELECT
				TABLE_NAME,
				CONSTRAINT_NAME,
				CHECK_CLAUSE,
				'YES'
			FROM information_schema.CHECK_CONSTRAINTS
			WHERE CONSTRAINT_SCHEMA = ?
			ORDER BY TABLE_NAME, CONSTRAINT_NAME
		`
	}
	return `
			SELECT
				tc.TABLE_NAME,
				cc.CONSTRAINT_NAME,
				cc.CHECK_CLAUSE,
				tc.ENFORCED
			FROM information_schema.CHECK_CONSTRAINTS cc
				JOIN information_schema.TABLE_CONSTRAINTS tc
					ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
					AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
			WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ?
			ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
		`
}

// stripReturnsCharset drops the character set SHOW CREATE FUNCTION states for
// a string return type, where the database's own collation gives it back: a
// function created in the database without one returns the database's.
func stripReturnsCharset(def, databaseCollation string) string {
	returnsIdx := strings.Index(def, " RETURNS ")
	if returnsIdx == -1 {
		return def
	}
	lineEnd := strings.Index(def[returnsIdx:], "\n")
	if lineEnd == -1 {
		return def
	}
	charsetIdx := strings.Index(def[returnsIdx:returnsIdx+lineEnd], " CHARSET ")
	if charsetIdx == -1 {
		return def
	}
	// The attribute reads "CHARSET cs", or "CHARSET cs COLLATE coll" when the
	// collation is not the character set's default.
	attr := strings.Fields(def[returnsIdx+charsetIdx : returnsIdx+lineEnd])
	collation := catalog.DefaultCollation(attr[1])
	if len(attr) >= 4 && strings.EqualFold(attr[2], "COLLATE") {
		collation = attr[3]
	}
	if collation == "" || !strings.EqualFold(collation, databaseCollation) {
		return def
	}
	return def[:returnsIdx+charsetIdx] + def[returnsIdx+lineEnd:]
}

type binaryDefaultFormat int

const (
	binaryDefaultVerbatim binaryDefaultFormat = iota
	binaryDefaultRawBytes
	binaryDefaultHexNotation
)

func setColumnMetadataDefault(column *metadatapb.ColumnMetadata, defaultStr sql.NullString, nullableBool bool, extra string, binaryFormat binaryDefaultFormat) {
	if defaultStr.Valid {
		unquotedDefault := unquoteMySQLString(defaultStr.String)
		isBinaryDefault := binaryFormat != binaryDefaultVerbatim && isBinaryFamilyColumnType(column.Type)
		switch {
		case isTemporalColumnType(column.Type) && temporalKeywordDefaultRe.MatchString(unquotedDefault):
			column.Default = unquotedDefault
		case strings.Contains(extra, "DEFAULT_GENERATED"):
			column.Default = fmt.Sprintf("(%s)", unescapeExpressionDefault(unquotedDefault))
		case isBinaryDefault:
			if canonical, ok := canonicalBinaryDefault(unquotedDefault, column.Type, binaryFormat); ok {
				column.Default = canonical
			} else {
				column.Default = defaultStr.String
			}
		default:
			column.Default = defaultStr.String
		}
	} else if strings.Contains(strings.ToUpper(extra), autoIncrement) {
		column.Default = autoIncrement
	} else if nullableBool {
		column.Default = "NULL"
	}

	if match := onUpdateCurrentTSRe.FindStringSubmatch(extra); len(match) > 0 {
		if match[1] != "" {
			column.OnUpdate = fmt.Sprintf("CURRENT_TIMESTAMP(%s)", match[1])
		} else {
			column.OnUpdate = "CURRENT_TIMESTAMP"
		}
	}
}

func isBinaryFamilyColumnType(columnType string) bool {
	lower := strings.ToLower(strings.TrimSpace(columnType))
	switch {
	case lower == "binary" || strings.HasPrefix(lower, "binary("):
		return true
	case lower == "varbinary" || strings.HasPrefix(lower, "varbinary("):
		return true
	case lower == "tinyblob" || lower == "mediumblob" || lower == "longblob":
		return true
	case lower == "blob" || strings.HasPrefix(lower, "blob("):
		return true
	default:
		return false
	}
}

func isFixedBinaryColumnType(columnType string) bool {
	lower := strings.ToLower(strings.TrimSpace(columnType))
	return lower == "binary" || strings.HasPrefix(lower, "binary(")
}

func canonicalBinaryDefault(unquoted, columnType string, format binaryDefaultFormat) (string, bool) {
	var value []byte
	switch {
	case format == binaryDefaultHexNotation && unquoted == "":
		value = nil
	case format == binaryDefaultHexNotation:
		if len(unquoted) < 2 || unquoted[0] != '0' || (unquoted[1] != 'x' && unquoted[1] != 'X') {
			return "", false
		}
		decoded, err := hex.DecodeString(unquoted[2:])
		if err != nil {
			return "", false
		}
		value = decoded
	default:
		value = []byte(unquoted)
	}
	if isFixedBinaryColumnType(columnType) {
		value = bytes.TrimRight(value, "\x00")
	}
	if len(value) == 0 {
		return "''", true
	}
	if isCleanDefaultText(value) {
		escaped := strings.ReplaceAll(string(value), `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `'`, `\'`)
		return "'" + escaped + "'", true
	}
	return "0x" + hex.EncodeToString(value), true
}

func isCleanDefaultText(value []byte) bool {
	if !utf8.Valid(value) {
		return false
	}
	for _, b := range value {
		if b < 0x20 || b == 0x7F {
			return false
		}
	}
	return true
}

func isInvisibleColumnExtra(extra string) bool {
	for _, tok := range strings.Fields(extra) {
		if strings.EqualFold(tok, "INVISIBLE") {
			return true
		}
	}
	return false
}

func isNotSecondaryColumnExtra(extra string) bool {
	return strings.Contains(strings.ToUpper(extra), "NOT SECONDARY")
}

func unescapeExpressionDefault(s string) string {
	s = strings.ReplaceAll(s, `\'`, `'`)
	s = strings.ReplaceAll(s, `\\`, `\`)
	return s
}

func isTemporalColumnType(columnType string) bool {
	lower := strings.ToLower(strings.TrimSpace(columnType))
	for _, prefix := range []string{"timestamp", "datetime", "date", "time"} {
		if lower == prefix || strings.HasPrefix(lower, prefix+"(") {
			return true
		}
	}
	return false
}

func containsInvisibleChars(data []byte) bool {
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if r == utf8.RuneError && size == 1 {
			return true
		}
		if !unicode.IsPrint(r) {
			return true
		}
		data = data[size:]
	}
	return false
}

func utf8ToISO88591(utf8Str string) (string, error) {
	out := make([]byte, 0, len(utf8Str))
	for i := 0; i < len(utf8Str); {
		r, size := utf8.DecodeRuneInString(utf8Str[i:])
		if r == utf8.RuneError && size == 1 {
			return "", errors.New("invalid UTF-8 sequence")
		}
		if r > 0xFF {
			return "", errors.New("rune out of ISO-8859-1 range")
		}
		out = append(out, byte(r))
		i += size
	}
	return string(out), nil
}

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

func stripSingleQuote(s string) string {
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}
	return s
}

func unquoteMySQLString(s string) string {
	if len(s) == 0 {
		return s
	}
	s = stripSingleQuote(s)
	result := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case '\\':
				result = append(result, '\\')
				i++
			case '\'':
				result = append(result, '\'')
				i++
			case '0':
				result = append(result, 0)
				i++
			case 'Z':
				result = append(result, 0x1A)
				i++
			case 'n':
				result = append(result, '\n')
				i++
			case 't':
				result = append(result, '\t')
				i++
			case 'r':
				result = append(result, '\r')
				i++
			case 'b':
				result = append(result, '\b')
				i++
			default:
				result = append(result, s[i])
			}
		} else {
			result = append(result, s[i])
		}
	}
	return string(result)
}
