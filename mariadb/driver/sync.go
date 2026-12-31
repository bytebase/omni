package driver

import (
	"context"
	"database/sql"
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
	mariadbast "github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/mariadb/catalog"
	"github.com/bytebase/omni/mariadb/deparse"
	mariadbparser "github.com/bytebase/omni/mariadb/parser"
	metadatapb "github.com/bytebase/omni/metadata"
	gomysql "github.com/go-sql-driver/mysql"
)

const (
	baseTableType                   = "BASE TABLE"
	viewTableType                   = "VIEW"
	mariaDBSystemVersionedTableType = "SYSTEM VERSIONED"
	mariaDBSequenceTableType        = "SEQUENCE"
	autoIncrement                   = "AUTO_INCREMENT"
	virtualGenToken                 = "VIRTUAL GENERATED"
	storedGenToken                  = "STORED GENERATED"
	erBadDBError                    = 1049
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

	displayWidthRegexp       = regexp.MustCompile(`\(\d+\)`)
	temporalKeywordDefaultRe = regexp.MustCompile(`^(?i)CURRENT_(?:TIMESTAMP|DATE|TIME)(?:\(\d*\))?$`)
	onUpdateCurrentTSRe      = regexp.MustCompile(`(?i)on update CURRENT_TIMESTAMP(?:\((\d+)\))?`)
)

func wrapSyncDatabaseErr(err error) error {
	var mysqlErr *gomysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == erBadDBError {
		return fmt.Errorf("%w: %w", driver.ErrNotFound, err)
	}
	return err
}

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

	version, _, err := d.getVersion(ctx)
	if err != nil {
		if d.engineVersion == "" {
			return nil, err
		}
		version, _, err = parseVersion(d.engineVersion)
		if err != nil {
			return nil, err
		}
	}

	sv, err := parseSemver(version)
	if err != nil {
		return nil, fmt.Errorf("failed to parse MariaDB version %s to semantic version: %w", version, err)
	}
	atLeast1021 := sv.atLeast(10, 2, 1)

	// information_schema.STATISTICS has IGNORED from 10.6.0.
	ignoredColumn := "'NO'"
	if sv.atLeast(10, 6, 0) {
		ignoredColumn = "IGNORED"
	}
	indexMap := make(map[string]map[string]*metadatapb.IndexMetadata)
	indexQuery := `
		SELECT
			TABLE_NAME,
			INDEX_NAME,
			COLUMN_NAME,
			COLLATION,
			IFNULL(SUB_PART, -1),
			SEQ_IN_INDEX,
			INDEX_TYPE,
			NON_UNIQUE,
			INDEX_COMMENT,
			` + ignoredColumn + `
		FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = ?
		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX`
	indexRows, err := d.q.QueryContext(ctx, indexQuery, d.databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", indexQuery, err)
	}
	defer indexRows.Close()
	for indexRows.Next() {
		var tableName, indexName, indexType, comment, expression, ignored string
		var columnName, collation sql.NullString
		var position int
		var subPart int64
		var nonUnique bool
		if err := indexRows.Scan(
			&tableName,
			&indexName,
			&columnName,
			&collation,
			&subPart,
			&position,
			&indexType,
			&nonUnique,
			&comment,
			&ignored,
		); err != nil {
			return nil, err
		}
		if columnName.Valid {
			expression = columnName.String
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
				Visible: ignored != "YES",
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
	const columnQuery = `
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
			convert(GENERATION_EXPRESSION using BINARY),
			EXTRA
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = ?
		ORDER BY TABLE_NAME, ORDINAL_POSITION`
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
		setColumnMetadataDefault(column, defaultStr, nullableBool, extra)
		if isInvisibleColumnExtra(extra) {
			column.IsInvisible = true
		}
		column.WithoutSystemVersioning = strings.Contains(strings.ToUpper(extra), "WITHOUT SYSTEM VERSIONING")
		columnMap[tableName] = append(columnMap[tableName], column)

		text := string(generationExpr)
		if containsInvisibleChars(generationExpr) {
			if iso, err := utf8ToISO88591(text); err == nil {
				text = iso
			}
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
	if atLeast1021 {
		const checkQuery = `
			SELECT
				TABLE_NAME,
				CONSTRAINT_NAME,
				CHECK_CLAUSE
			FROM information_schema.CHECK_CONSTRAINTS
			WHERE CONSTRAINT_SCHEMA = ?
			ORDER BY TABLE_NAME, CONSTRAINT_NAME
		`
		checkRows, err := d.q.QueryContext(ctx, checkQuery, d.databaseName)
		if err != nil {
			return nil, fmt.Errorf("failed to execute query %q: %w", checkQuery, err)
		}
		defer checkRows.Close()
		for checkRows.Next() {
			check := &metadatapb.CheckConstraintMetadata{}
			var tableName string
			// CHECK_CLAUSE is the SQL text SHOW CREATE TABLE writes, unlike MySQL's.
			if err := checkRows.Scan(&tableName, &check.Name, &check.Expression); err != nil {
				return nil, err
			}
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
		view.Definition, view.CheckOption = catalog.CutViewCheckOption(view.Definition)
		view.Columns = columnMap[view.Name]
		viewMap[view.Name] = view
		viewNames = append(viewNames, view.Name)
	}
	if err := viewRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", viewQuery, err)
	}
	_ = viewRows.Close()

	if err := d.showCreate(ctx, "VIEW", viewNames, func(i int, createView string) {
		reconcileViewDefinition(viewMap[viewNames[i]], createView)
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

	functions, procedures, packages, err := d.syncRoutines(ctx, d.databaseName)
	if err != nil {
		return nil, err
	}
	schemaMetadata.Functions = functions
	schemaMetadata.Procedures = procedures
	schemaMetadata.Packages = packages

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

	var sequences []*metadatapb.SequenceMetadata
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
		case baseTableType, mariaDBSystemVersionedTableType:
			if tableType == mariaDBSystemVersionedTableType {
				createOptions = strings.TrimSpace(createOptions + " WITH SYSTEM VERSIONING")
			}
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
		case mariaDBSequenceTableType:
			sequences = append(sequences, &metadatapb.SequenceMetadata{
				Name:     tableName,
				DataType: mariaDBSequenceDataType(columnMap[tableName]),
				Comment:  comment,
			})
		}
	}
	if err := tableRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", tableQuery, err)
	}
	_ = tableRows.Close()

	if err := d.readMariaDBSequenceAttributes(ctx, d.databaseName, sequences); err != nil {
		return nil, err
	}
	if err := d.syncTableDetails(ctx, d.databaseName, schemaMetadata.Tables); err != nil {
		return nil, err
	}
	schemaMetadata.Sequences = sequences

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

func mariaDBSequenceDataType(columns []*metadatapb.ColumnMetadata) string {
	for _, column := range columns {
		if column.Name == "start_value" {
			return displayWidthRegexp.ReplaceAllString(column.Type, "")
		}
	}
	return ""
}

func (d *Driver) readMariaDBSequenceAttributes(ctx context.Context, databaseName string, sequences []*metadatapb.SequenceMetadata) error {
	queries := make([]string, len(sequences))
	for i, sequence := range sequences {
		queries[i] = fmt.Sprintf(
			"SELECT start_value, minimum_value, maximum_value, increment, cache_size, cycle_option FROM %s.%s",
			quoteBacktick(databaseName),
			quoteBacktick(sequence.Name),
		)
	}
	// A sequence that cannot be read keeps no attributes, and the run resumes
	// after it.
	for next := 0; next < len(sequences); next++ {
		first := next
		done, _ := d.queryEach(ctx, queries[first:], func(i int, rows *sql.Rows) error {
			var start, minValue, maxValue, increment, cacheSize string
			var cycle bool
			for rows.Next() {
				if err := rows.Scan(&start, &minValue, &maxValue, &increment, &cacheSize, &cycle); err != nil {
					return err
				}
			}
			sequence := sequences[first+i]
			sequence.Start = start
			sequence.MinValue = minValue
			sequence.MaxValue = maxValue
			sequence.Increment = increment
			sequence.CacheSize = cacheSize
			sequence.Cycle = cycle
			return nil
		})
		if ctx.Err() != nil {
			return ctx.Err()
		}
		next += done
	}
	return nil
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
// is SLAVESIDE_DISABLED.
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
		// ACTION_STATEMENT unescapes the body's string literals: 'a\\b' reads
		// back as 'a\b' (mariadb:11.4.13). SHOW CREATE TRIGGER keeps the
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
	list, err := mariadbparser.Parse(statement)
	if err != nil || list == nil || len(list.Items) != 1 {
		return ""
	}
	stmt, ok := list.Items[0].(*mariadbast.CreateTriggerStmt)
	if !ok {
		return ""
	}
	return strings.TrimSpace(stmt.BodyText)
}

func (d *Driver) syncRoutines(ctx context.Context, databaseName string) ([]*metadatapb.FunctionMetadata, []*metadatapb.ProcedureMetadata, []*metadatapb.PackageMetadata, error) {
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
		WHERE ROUTINE_SCHEMA = ?
		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
	`
	rows, err := d.q.QueryContext(ctx, routinesQuery, databaseName)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to execute query %q: %w", routinesQuery, err)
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
			return nil, nil, nil, err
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
		return nil, nil, nil, fmt.Errorf("failed to execute query %q: %w", routinesQuery, err)
	}
	_ = rows.Close()

	var functions []*metadatapb.FunctionMetadata
	var procedures []*metadatapb.ProcedureMetadata
	var functionNames, procedureNames, packageNames, bodyNames []string
	var packages []*metadatapb.PackageMetadata
	// PACKAGE sorts before PACKAGE BODY, so a body finds its specification.
	packageIndex := make(map[string]*metadatapb.PackageMetadata)
	for _, r := range rawRoutines {
		switch strings.ToUpper(r.routineType) {
		case "PACKAGE":
			packageNames = append(packageNames, r.name)
			pkg := &metadatapb.PackageMetadata{
				Name:                r.name,
				SqlMode:             r.sqlMode,
				CharacterSetClient:  r.charsetClient,
				CollationConnection: r.collationConn,
				DatabaseCollation:   r.databaseCollate,
			}
			packageIndex[r.name] = pkg
			packages = append(packages, pkg)
		case "PACKAGE BODY":
			pkg, ok := packageIndex[r.name]
			if !ok {
				continue
			}
			bodyNames = append(bodyNames, r.name)
			pkg.Body = &metadatapb.PackageBodyMetadata{
				CharacterSetClient:  r.charsetClient,
				CollationConnection: r.collationConn,
				SqlMode:             r.sqlMode,
			}
		case "PROCEDURE":
			procedureNames = append(procedureNames, r.name)
			procedures = append(procedures, &metadatapb.ProcedureMetadata{
				Name:                r.name,
				SqlMode:             r.sqlMode,
				CharacterSetClient:  r.charsetClient,
				CollationConnection: r.collationConn,
				DatabaseCollation:   r.databaseCollate,
				Comment:             r.comment,
			})
		case "FUNCTION":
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
		functions[i].Definition = stripReturnsCharset(withoutDefiner(f), functions[i].DatabaseCollation)
	}); err != nil {
		return nil, nil, nil, err
	}
	if err := d.showCreate(ctx, "PROCEDURE", procedureNames, func(i int, p string) {
		procedures[i].Definition = withoutDefiner(p)
	}); err != nil {
		return nil, nil, nil, err
	}
	if err := d.showCreate(ctx, "PACKAGE", packageNames, func(i int, p string) {
		packages[i].Definition = withoutDefiner(p)
	}); err != nil {
		return nil, nil, nil, err
	}
	if err := d.showCreate(ctx, "PACKAGE BODY", bodyNames, func(i int, p string) {
		packageIndex[bodyNames[i]].Body.Definition = withoutDefiner(p)
	}); err != nil {
		return nil, nil, nil, err
	}
	return functions, procedures, packages, nil
}

// withoutDefiner drops the DEFINER = user@host that SHOW CREATE writes after
// CREATE, reading past its quoted parts, which may hold any text.
func withoutDefiner(stmt string) string {
	rest, ok := strings.CutPrefix(stmt, "CREATE DEFINER=")
	if !ok {
		return stmt
	}
	i := skipDefinerPart(rest, 0)
	if i < len(rest) && rest[i] == '@' {
		i = skipDefinerPart(rest, i+1)
	}
	if i > len(rest) || !strings.HasPrefix(rest[i:], " ") {
		return stmt
	}
	return "CREATE" + rest[i:]
}

// skipDefinerPart returns the index past the user or host at s[i], quoted with
// a backtick, a double quote under ANSI_QUOTES, or a single quote, where a
// doubled quote stands for one; or unquoted, up to '@' or a space.
func skipDefinerPart(s string, i int) int {
	if i >= len(s) {
		return len(s) + 1
	}
	q := s[i]
	if q != '`' && q != '"' && q != '\'' {
		for i < len(s) && s[i] != '@' && s[i] != ' ' {
			i++
		}
		return i
	}
	for i++; i < len(s); i++ {
		if s[i] != q {
			continue
		}
		if i+1 < len(s) && s[i+1] == q {
			i++
			continue
		}
		return i + 1
	}
	return len(s) + 1
}

// reconcileViewDefinition fills the view's body, check option, ALGORITHM and SQL
// SECURITY from SHOW CREATE VIEW. The last two are kept only when they are not the
// defaults, UNDEFINED and DEFINER, which an empty field stands for.
func reconcileViewDefinition(view *metadatapb.ViewMetadata, createView string) {
	matches := viewDefMatcher.FindStringSubmatch(createView)
	if matches == nil {
		return
	}
	view.Definition, view.CheckOption = catalog.CutViewCheckOption(matches[viewDefMatcher.SubexpIndex("def")])
	if algorithm := matches[1]; algorithm != "UNDEFINED" {
		view.Algorithm = algorithm
	}
	if security := matches[4]; security != "DEFINER" {
		view.SqlSecurity = security
	}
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
				Expression:    partitionExpression.String,
				Value:         partitionDescription.String,
				Comment:       partitionComment.String,
				Subpartitions: []*metadatapb.TablePartitionMetadata{},
			}
			if tp == metadatapb.TablePartitionMetadata_SYSTEM_TIME {
				// The description is CURRENT or a history partition's computed
				// INTERVAL bound, which no definition states.
				partition.Value = "HISTORY"
				if partitionDescription.String == "CURRENT" {
					partition.Value = "CURRENT"
				}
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
				Expression:    subpartitionExpression.String,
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
		stmt := parseShowCreateTable(createTable)
		if stmt == nil || stmt.Partitions == nil {
			return
		}
		clause := stmt.Partitions
		// information_schema.PARTITIONS reports a LIST partitioning's
		// DEFAULT partition as the value 0.
		defaults := make(map[string]bool)
		options := make(map[string][]string)
		for _, def := range clause.Partitions {
			options[def.Name] = partitionRowCounts(createTable, def.Options)
			for _, sub := range def.SubPartitions {
				options[sub.Name] = partitionRowCounts(createTable, sub.Options)
			}
			if v, ok := def.Values.(*mariadbast.String); ok && v.Str == "DEFAULT" {
				defaults[def.Name] = true
			}
		}
		for _, p := range partitions {
			if clause.NumParts != 0 {
				p.UseDefault = strconv.Itoa(clause.NumParts)
			}
			if defaults[p.Name] {
				p.Value = "DEFAULT"
			}
			p.Algorithm = int32(clause.Algorithm)
			p.Clauses = options[p.Name]
			if p.Type == metadatapb.TablePartitionMetadata_SYSTEM_TIME {
				p.Expression = systemTimePartitionSpec(createTable, clause)
			}
			for _, sp := range p.Subpartitions {
				if clause.NumSubParts != 0 {
					sp.UseDefault = strconv.Itoa(clause.NumSubParts)
				}
				sp.Algorithm = int32(clause.SubPartAlgo)
				sp.Clauses = options[sp.Name]
			}
		}
	}); err != nil {
		return nil, err
	}
	return result, nil
}

// partitionRowCounts is a partition's MAX_ROWS and MIN_ROWS as SHOW CREATE
// TABLE states them, which information_schema.PARTITIONS does not.
func partitionRowCounts(createTable string, options []*mariadbast.TableOption) []string {
	var clauses []string
	for _, opt := range options {
		if strings.EqualFold(opt.Name, "MAX_ROWS") || strings.EqualFold(opt.Name, "MIN_ROWS") {
			clauses = append(clauses, createTable[opt.Loc.Start:opt.Loc.End])
		}
	}
	return clauses
}

// systemTimePartitionSpec is what follows PARTITION BY SYSTEM_TIME on its
// line of SHOW CREATE TABLE, which writes the PARTITIONS count or the
// partition list on the next.
func systemTimePartitionSpec(createTable string, clause *mariadbast.PartitionClause) string {
	text := createTable[clause.Loc.Start:]
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = text[:i]
	}
	_, spec, _ := strings.Cut(text, "SYSTEM_TIME")
	return strings.TrimSpace(spec)
}

// periodCheckRe matches the CHECK MariaDB adds for an application-time period,
// named after it, whose clause is start < end. A table with one is read from
// SHOW CREATE TABLE, which alone tells the period from such a check of the
// user's and a key WITHOUT OVERLAPS from one over the period's columns.
var periodCheckRe = regexp.MustCompile("^`(?:[^`]|``)+` < `(?:[^`]|``)+`$")

// syncTableDetails reads what only SHOW CREATE TABLE states of a table: a vector
// index's options and an application-time period. It records the period and
// drops the CHECK MariaDB keeps for it, which the period declares again, and
// marks the keys that end in the period WITHOUT OVERLAPS.
func (d *Driver) syncTableDetails(ctx context.Context, databaseName string, tables []*metadatapb.TableMetadata) error {
	var candidates []*metadatapb.TableMetadata
	var names []string
	for _, table := range tables {
		if slices.ContainsFunc(table.CheckConstraints, func(c *metadatapb.CheckConstraintMetadata) bool {
			return periodCheckRe.MatchString(c.Expression)
		}) || slices.ContainsFunc(table.Indexes, func(index *metadatapb.IndexMetadata) bool {
			return index.Type == "VECTOR"
		}) {
			candidates = append(candidates, table)
			names = append(names, table.Name)
		}
	}
	return d.showCreate(ctx, "TABLE", names, func(i int, createTable string) {
		table := candidates[i]
		stmt := parseShowCreateTable(createTable)
		if stmt == nil {
			return
		}
		for _, con := range stmt.Constraints {
			for _, index := range table.Indexes {
				if con.Type != mariadbast.ConstrVector || con.Name != index.Name {
					continue
				}
				for _, opt := range con.IndexOptions {
					if opt.Engine {
						index.VectorParams = append(index.VectorParams, createTable[opt.Loc.Start:opt.Loc.End])
					}
				}
			}
		}
		if stmt.AppPeriodName == "" {
			return
		}
		table.ApplicationPeriod = &metadatapb.PeriodMetadata{
			Name:        stmt.AppPeriodName,
			StartColumn: stmt.AppPeriodStartCol,
			EndColumn:   stmt.AppPeriodEndCol,
		}
		table.CheckConstraints = slices.DeleteFunc(table.CheckConstraints, func(c *metadatapb.CheckConstraintMetadata) bool {
			return strings.EqualFold(c.Name, stmt.AppPeriodName)
		})
		overlapKeys := make(map[string]bool)
		for _, con := range stmt.Constraints {
			if n := len(con.IndexColumns); n > 0 && con.IndexColumns[n-1].WithoutOverlaps {
				name := con.Name
				if con.Type == mariadbast.ConstrPrimaryKey {
					name = "PRIMARY"
				}
				overlapKeys[strings.ToLower(name)] = true
			}
		}
		for _, index := range table.Indexes {
			index.WithoutOverlaps = overlapKeys[strings.ToLower(index.Name)]
		}
	})
}

// subpartitionedComment returns the comment of a partition. Each row of
// information_schema.PARTITIONS is a subpartition of a subpartitioned table,
// and MariaDB keeps a partition's COMMENT only as the comment of each of its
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

// parseShowCreateTable reads a SHOW CREATE TABLE definition the server
// already accepted; one the parser cannot read is nil, and the table keeps
// what information_schema reported.
func parseShowCreateTable(createTable string) *mariadbast.CreateTableStmt {
	list, err := mariadbparser.Parse(createTable)
	if err != nil || list == nil || len(list.Items) != 1 {
		return nil
	}
	stmt, _ := list.Items[0].(*mariadbast.CreateTableStmt)
	return stmt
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
	case "SYSTEM_TIME":
		return metadatapb.TablePartitionMetadata_SYSTEM_TIME
	default:
		return metadatapb.TablePartitionMetadata_TYPE_UNSPECIFIED
	}
}

// isInvisibleColumnExtra reads EXTRA, which separates attributes by commas:
// "INVISIBLE, WITHOUT SYSTEM VERSIONING".
func isInvisibleColumnExtra(extra string) bool {
	for _, tok := range strings.FieldsFunc(extra, func(r rune) bool { return r == ' ' || r == ',' }) {
		if strings.EqualFold(tok, "INVISIBLE") {
			return true
		}
	}
	return false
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
	// The attribute reads "CHARSET cs COLLATE coll" (mariadb:11.4.13), or
	// "CHARSET cs" when the collation is the character set's default.
	attr := strings.Fields(def[returnsIdx+charsetIdx : returnsIdx+lineEnd])
	collation := deparse.DefaultCollations[strings.ToLower(attr[1])]
	if len(attr) >= 4 && strings.EqualFold(attr[2], "COLLATE") {
		collation = attr[3]
	}
	if collation == "" || !strings.EqualFold(collation, databaseCollation) {
		return def
	}
	return def[:returnsIdx+charsetIdx] + def[returnsIdx+lineEnd:]
}

func setColumnMetadataDefault(column *metadatapb.ColumnMetadata, defaultStr sql.NullString, nullableBool bool, extra string) {
	if defaultStr.Valid {
		unquotedDefault := unquoteMySQLString(defaultStr.String)
		switch {
		case isTemporalColumnType(column.Type) && temporalKeywordDefaultRe.MatchString(unquotedDefault):
			column.Default = unquotedDefault
		case strings.Contains(extra, "DEFAULT_GENERATED"):
			column.Default = fmt.Sprintf("(%s)", unescapeExpressionDefault(unquotedDefault))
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

func isTemporalColumnType(columnType string) bool {
	lower := strings.ToLower(strings.TrimSpace(columnType))
	for _, prefix := range []string{"timestamp", "datetime", "date", "time"} {
		if lower == prefix || strings.HasPrefix(lower, prefix+"(") {
			return true
		}
	}
	return false
}

func unescapeExpressionDefault(s string) string {
	s = strings.ReplaceAll(s, `\'`, `'`)
	s = strings.ReplaceAll(s, `\\`, `\`)
	return s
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
