package driver

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/deparse"
)

// systemSchemas are the schemas every database holds and no user owns.
var systemSchemas = map[string]bool{
	"information_schema": true,
}

// tableKey names a table or a view of one schema, which a sync reads columns
// for before it reads the object itself.
type tableKey struct {
	schema string
	table  string
}

// SyncInstance reads the account's version, databases and users.
//
// The user list is SNOWFLAKE.ACCOUNT_USAGE.USERS with GRANTS_TO_USERS beside it,
// so the login needs a role that can read ACCOUNT_USAGE — Bytebase's instance
// sync read the same two views and failed without one — and the view lags the
// account by up to an hour, so a user created just now may not be listed.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	version, err := d.getVersion(ctx)
	if err != nil {
		return nil, err
	}
	roles, err := d.getInstanceRoles(ctx)
	if err != nil {
		return nil, err
	}
	databases, err := d.getDatabaseNames(ctx)
	if err != nil {
		return nil, err
	}

	metadata := make([]*metadatapb.DatabaseSchemaMetadata, 0, len(databases))
	for _, database := range databases {
		metadata = append(metadata, &metadatapb.DatabaseSchemaMetadata{Name: database})
	}
	return &driver.Instance{
		Version:   version,
		Databases: metadata,
		Roles:     roles,
	}, nil
}

// SyncDatabase reads the schema of the database the driver is open on, with
// what a dump of it writes: the parts of each object as the account's catalog
// states them, read out of the statement GET_DDL states where the catalog does
// not. A routine, a task and a few other kinds keep that statement whole.
//
// The database is looked up in the account's database list first, so a database
// that is not there is driver.ErrNotFound. A client that validates the
// configured database when it connects refuses a database that does not exist
// before this runs, so that check answers for a database dropped or unshared
// after the driver connected.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	databases, err := d.getDatabaseNames(ctx)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(databases, d.databaseName) {
		return nil, fmt.Errorf("database %q: %w", d.databaseName, driver.ErrNotFound)
	}

	s := &databaseSync{
		Driver:         d,
		db:             &metadatapb.DatabaseSchemaMetadata{Name: d.databaseName},
		schemas:        map[string]*metadatapb.SchemaMetadata{},
		tables:         map[tableKey]*metadatapb.TableMetadata{},
		externalTables: map[tableKey]*metadatapb.ExternalTableMetadata{},
		stated:         map[tableKey]*statedTable{},
		retention:      map[string]string{},
	}
	for _, read := range []func(context.Context) error{
		s.readSchemas,
		s.readColumns,
		s.readTables,
		s.readTableOptions,
		s.readViews,
		s.readMaterializedViews,
		s.readKeys,
		s.readForeignKeys,
		s.readCheckConstraints,
		s.readIndexes,
		s.readSequences,
		s.readStreams,
		s.readTasks,
		s.readRoutines,
		s.readOtherObjects,
		s.readDefinitions,
		s.readTags,
		s.readPolicies,
	} {
		if err := read(ctx); err != nil {
			return nil, err
		}
	}
	return s.db, nil
}

// databaseSync is the sync of one database: what it has read, by name.
type databaseSync struct {
	*Driver
	db      *metadatapb.DatabaseSchemaMetadata
	schemas map[string]*metadatapb.SchemaMetadata
	tables  map[tableKey]*metadatapb.TableMetadata
	// externalTables are apart from tables: the catalog lists fewer facts of one.
	externalTables map[tableKey]*metadatapb.ExternalTableMetadata
	// stated are the tables with clauses that only their CREATE states.
	stated map[tableKey]*statedTable
	// columns are those of every table and view.
	columns map[tableKey][]*metadatapb.ColumnMetadata
	// unspelled are the tables with a column whose type INFORMATION_SCHEMA does
	// not state whole.
	unspelled map[tableKey]bool
	// retention is the DATA_RETENTION_TIME_IN_DAYS of each schema.
	retention map[string]string
	// defined are the objects whose statement readDefinitions reads.
	defined []definedObject
	// tags are the account's tags the role sees.
	tags []row
}

// excludedSchemaPredicate writes the WHERE clause that leaves the system
// schemas out of a read of column columnName.
func excludedSchemaPredicate(columnName string) string {
	excluded := make([]string, 0, len(systemSchemas))
	for name := range systemSchemas {
		excluded = append(excluded, sqlLiteral(name))
	}
	slices.Sort(excluded)
	return fmt.Sprintf("LOWER(%s) NOT IN (%s)", columnName, strings.Join(excluded, ", "))
}

// readTables reads the database's tables of every kind.
func (s *databaseSync) readTables(ctx context.Context) error {
	query := fmt.Sprintf(`
		SELECT
			TABLE_SCHEMA,
			TABLE_NAME,
			TABLE_TYPE,
			IS_TRANSIENT,
			IS_HYBRID,
			IS_DYNAMIC,
			IS_ICEBERG,
			ROW_COUNT,
			BYTES,
			IFNULL(COMMENT, '')
		FROM %s.TABLES
		WHERE TABLE_TYPE NOT IN ('VIEW', 'MATERIALIZED VIEW') AND %s
		ORDER BY TABLE_SCHEMA, TABLE_NAME`, informationSchema(s.databaseName), excludedSchemaPredicate("TABLE_SCHEMA"))
	rows, err := s.Driver.db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()
	for rows.Next() {
		var schemaName, tableType string
		var transient, hybrid, dynamic, iceberg sql.NullString
		// A table the account has never scanned states no row count and no size.
		var rowCount, dataSize sql.NullInt64
		table := &metadatapb.TableMetadata{}
		if err := rows.Scan(&schemaName, &table.Name, &tableType, &transient, &hybrid, &dynamic, &iceberg, &rowCount, &dataSize, &table.Comment); err != nil {
			return fmt.Errorf("failed to execute query %q: %w", query, err)
		}
		schema := s.schemas[schemaName]
		if schema == nil {
			continue
		}
		key := tableKey{schema: schemaName, table: table.Name}
		if tableType == "EXTERNAL TABLE" {
			external := &metadatapb.ExternalTableMetadata{Name: table.Name, Comment: table.Comment, Columns: s.columns[key], Snowflake: &metadatapb.SnowflakeMetadata{}}
			schema.ExternalTables = append(schema.ExternalTables, external)
			s.externalTables[key] = external
			s.state(key, external.Snowflake, external.Columns, &external.ForeignKeys, nil)
			continue
		}
		table.RowCount = rowCount.Int64
		table.DataSize = dataSize.Int64
		table.Columns = s.columns[key]
		var kind []string
		for _, word := range []struct {
			name string
			set  bool
		}{
			{"TRANSIENT", transient.String == "YES"},
			{"EVENT", tableType == "EVENT TABLE"},
			{"HYBRID", hybrid.String == "YES"},
			// An interactive table with a query is a dynamic one to the catalog.
			{"DYNAMIC", dynamic.String == "YES" && tableType != "INTERACTIVE TABLE"},
			{"ICEBERG", iceberg.String == "YES"},
			{"INTERACTIVE", tableType == "INTERACTIVE TABLE"},
		} {
			if word.set {
				kind = append(kind, word.name)
			}
		}
		table.Snowflake = &metadatapb.SnowflakeMetadata{Kind: strings.Join(kind, " ")}
		if dynamic.String == "YES" || iceberg.String == "YES" || tableType == "INTERACTIVE TABLE" {
			s.state(key, table.Snowflake, table.Columns, &table.ForeignKeys, &table.CheckConstraints)
		}
		schema.Tables = append(schema.Tables, table)
		s.tables[key] = table
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return nil
}

// readViews reads the database's views with the columns they read.
func (s *databaseSync) readViews(ctx context.Context) error {
	query := fmt.Sprintf(`
		SELECT
			TABLE_SCHEMA,
			TABLE_NAME,
			IFNULL(VIEW_DEFINITION, ''),
			IFNULL(IS_SECURE, ''),
			IFNULL(COMMENT, '')
		FROM %s.VIEWS
		WHERE %s
		ORDER BY TABLE_SCHEMA, TABLE_NAME`, informationSchema(s.databaseName), excludedSchemaPredicate("TABLE_SCHEMA"))
	rows, err := s.Driver.db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()
	views := map[tableKey]*metadatapb.ViewMetadata{}
	for rows.Next() {
		view := &metadatapb.ViewMetadata{Snowflake: &metadatapb.SnowflakeMetadata{}}
		var schemaName, statement, secure string
		if err := rows.Scan(&schemaName, &view.Name, &statement, &secure, &view.Comment); err != nil {
			return fmt.Errorf("failed to execute query %q: %w", query, err)
		}
		schema := s.schemas[schemaName]
		if schema == nil {
			continue
		}
		if secure == "YES" {
			view.Snowflake.Kind = "SECURE"
		}
		view.Definition = readQuery(statement, view.Snowflake)
		key := tableKey{schema: schemaName, table: view.Name}
		view.Columns = s.columns[key]
		view.DependencyColumns = dependencyColumns(key, view.Columns)
		schema.Views = append(schema.Views, view)
		views[key] = view
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	tracked, err := s.show(ctx, "VIEWS")
	for _, r := range tracked {
		if view := views[r.key()]; view != nil && r["change_tracking"] == "ON" {
			view.Snowflake.Options = []string{"CHANGE_TRACKING=TRUE"}
		}
	}
	return err
}

// readQuery returns the query of a view, and adds to the view's kind what else
// only its CREATE states. The catalog holds the CREATE as its author wrote it;
// all but its query and RECURSIVE can have changed since.
func readQuery(statement string, view *metadatapb.SnowflakeMetadata) string {
	if statement == "" {
		// Snowflake states it to the view's owner only.
		view.Missing = metadatapb.SnowflakeMetadata_MISSING_NOT_VISIBLE
		return ""
	}
	query, recursive := deparse.ViewQuery(statement)
	if query == "" {
		view.Missing = metadatapb.SnowflakeMetadata_MISSING_NOT_READ
	}
	if recursive {
		view.Kind = strings.TrimSpace(view.Kind + " RECURSIVE")
	}
	return query
}

// dependencyColumns are the columns of a view as the ones it depends on.
// INFORMATION_SCHEMA.COLUMNS states a view's columns without the database they
// came from, and one view column may read another database's, so a dependency
// column names the view itself.
func dependencyColumns(view tableKey, columns []*metadatapb.ColumnMetadata) []*metadatapb.DependencyColumn {
	var dependencies []*metadatapb.DependencyColumn
	for _, column := range columns {
		dependencies = append(dependencies, &metadatapb.DependencyColumn{Schema: view.schema, Table: view.table, Column: column.Name})
	}
	return dependencies
}

// readColumns reads every column of the database, by table.
func (s *databaseSync) readColumns(ctx context.Context) error {
	query := fmt.Sprintf(`
		SELECT
			TABLE_SCHEMA,
			TABLE_NAME,
			IFNULL(COLUMN_NAME, ''),
			ORDINAL_POSITION,
			COLUMN_DEFAULT,
			IS_NULLABLE,
			DATA_TYPE,
			DATA_TYPE_ALIAS,
			IFNULL(CHARACTER_SET_NAME, ''),
			IFNULL(COLLATION_NAME, ''),
			IFNULL(COMMENT, ''),
			CHARACTER_MAXIMUM_LENGTH,
			NUMERIC_PRECISION,
			NUMERIC_SCALE,
			DATETIME_PRECISION,
			IS_IDENTITY,
			IDENTITY_START,
			IDENTITY_INCREMENT,
			IDENTITY_ORDERED,
			KIND,
			EXPRESSION
		FROM %s.COLUMNS
		WHERE %s
		ORDER BY TABLE_SCHEMA, TABLE_NAME, ORDINAL_POSITION`, informationSchema(s.databaseName), excludedSchemaPredicate("TABLE_SCHEMA"))
	rows, err := s.Driver.db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()

	s.columns, s.unspelled = map[tableKey][]*metadatapb.ColumnMetadata{}, map[tableKey]bool{}
	for rows.Next() {
		var key tableKey
		var nullable, dataType string
		var defaultStr, alias, identity, ordered, kind, expression sql.NullString
		var size typeSize
		var start, increment sql.NullInt64
		column := &metadatapb.ColumnMetadata{}
		if err := rows.Scan(
			&key.schema, &key.table, &column.Name, &column.Position, &defaultStr, &nullable,
			&dataType, &alias, &column.CharacterSet, &column.Collation, &column.Comment,
			&size.length, &size.precision, &size.scale, &size.datetime,
			&identity, &start, &increment, &ordered, &kind, &expression,
		); err != nil {
			return fmt.Errorf("failed to execute query %q: %w", query, err)
		}
		column.Type = columnType(dataType, size)
		// The alias is the type as it was declared, in upper case, names within it
		// included. A view and a table created from a query declare none.
		if modified(dataType) && (!alias.Valid || strings.Contains(alias.String, "(")) {
			s.unspelled[key] = true
		}
		column.Default = defaultStr.String
		if column.Nullable, err = convertYesNo(nullable); err != nil {
			return err
		}
		if identity.String == "YES" {
			column.IsIdentity = true
			column.IdentitySeed, column.IdentityIncrement = start.Int64, increment.Int64
			column.IdentityOrder = ordered.String == "YES"
		}
		if kind.String == "VIRTUAL_COLUMN" || kind.String == "PARTITION_COLUMN" {
			column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_VIRTUAL, Expression: expression.String}
		}
		s.columns[key] = append(s.columns[key], column)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return nil
}

// readStreams reads the database's streams. SHOW STREAMS states more of one than
// GET_DDL does.
func (s *databaseSync) readStreams(ctx context.Context) error {
	streams, err := s.getStreamSchema(ctx, s.databaseName)
	for _, schema := range s.db.Schemas {
		schema.Streams = streams[schema.Name]
	}
	return err
}

// readTasks reads the database's tasks. A dump writes the statement of a task:
// SHOW TASKS leaves out the parameters set on it.
func (s *databaseSync) readTasks(ctx context.Context) error {
	tasks, err := s.getTaskSchema(ctx, s.databaseName)
	for _, schema := range s.db.Schemas {
		schema.Tasks = tasks[schema.Name]
		for _, task := range schema.Tasks {
			s.define("TASK", "TASK", schema.Name, task.Name, "", &task.Definition)
		}
	}
	return err
}

// getStreamSchema reads a database's streams.
func (d *Driver) getStreamSchema(ctx context.Context, database string) (map[string][]*metadatapb.StreamMetadata, error) {
	streamMap := make(map[string][]*metadatapb.StreamMetadata)

	streamQuery := fmt.Sprintf(`SHOW STREAMS IN DATABASE %s`, quoteIdent(database))
	streamRows, err := d.db.QueryContext(ctx, streamQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", streamQuery, err)
	}
	defer streamRows.Close()

	columns, err := streamRows.Columns()
	if err != nil {
		return nil, fmt.Errorf("cannot get streams from %q query: %w", streamQuery, err)
	}
	// https://docs.snowflake.com/en/sql-reference/sql/show-streams#output
	streamNameIndex := columnIndex(columns, "name")
	schemaNameIndex := columnIndex(columns, "schema_name")
	ownerIndex := columnIndex(columns, "owner")
	commentIndex := columnIndex(columns, "comment")
	tableNameIndex := columnIndex(columns, "table_name")
	typeIndex := columnIndex(columns, "type")
	staleIndex := columnIndex(columns, "stale")
	modeIndex := columnIndex(columns, "mode")
	sourceTypeIndex := columnIndex(columns, "source_type")
	for streamRows.Next() {
		// Every column is read as nullable: a stream states no comment, and a
		// server may leave a column this does not know empty.
		var streamName, schemaName, owner, comment, tableName, streamType, mode, sourceType sql.NullString
		var stale sql.NullBool
		var unused any
		cols := make([]any, len(columns))
		for i := range cols {
			cols[i] = &unused
		}
		setColumn(cols, streamNameIndex, &streamName)
		setColumn(cols, schemaNameIndex, &schemaName)
		setColumn(cols, ownerIndex, &owner)
		setColumn(cols, commentIndex, &comment)
		setColumn(cols, tableNameIndex, &tableName)
		setColumn(cols, typeIndex, &streamType)
		setColumn(cols, staleIndex, &stale)
		setColumn(cols, modeIndex, &mode)
		setColumn(cols, sourceTypeIndex, &sourceType)
		if err := streamRows.Scan(cols...); err != nil {
			return nil, err
		}
		streamMap[schemaName.String] = append(streamMap[schemaName.String], &metadatapb.StreamMetadata{
			Name:       streamName.String,
			TableName:  tableName.String,
			Owner:      owner.String,
			Comment:    comment.String,
			Type:       streamTypeOf(streamType.String),
			Stale:      stale.Bool,
			Mode:       streamModeOf(mode.String),
			SourceType: sourceType.String,
			Snowflake:  &metadatapb.SnowflakeMetadata{},
		})
	}
	if err := streamRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", streamQuery, err)
	}

	for _, streams := range streamMap {
		slices.SortFunc(streams, func(a, b *metadatapb.StreamMetadata) int {
			return strings.Compare(a.Name, b.Name)
		})
	}
	return streamMap, nil
}

// setColumn points the scan at index at dest, and leaves it unread when the
// server's answer states no such column: a value read off the wrong column is
// worse than a field left empty.
func setColumn(cols []any, index int, dest any) {
	if index >= 0 && index < len(cols) {
		cols[index] = dest
	}
}

// streamTypeOf maps what SHOW STREAMS states into the metadata's type.
func streamTypeOf(streamType string) metadatapb.StreamMetadata_Type {
	if streamType == "DELTA" {
		return metadatapb.StreamMetadata_TYPE_DELTA
	}
	return metadatapb.StreamMetadata_TYPE_UNSPECIFIED
}

// streamModeOf maps what SHOW STREAMS states into the metadata's mode.
func streamModeOf(mode string) metadatapb.StreamMetadata_Mode {
	switch mode {
	case "DEFAULT":
		return metadatapb.StreamMetadata_MODE_DEFAULT
	case "APPEND_ONLY":
		return metadatapb.StreamMetadata_MODE_APPEND_ONLY
	case "INSERT_ONLY":
		return metadatapb.StreamMetadata_MODE_INSERT_ONLY
	default:
		return metadatapb.StreamMetadata_MODE_UNSPECIFIED
	}
}

// getTaskSchema reads a database's tasks.
func (d *Driver) getTaskSchema(ctx context.Context, database string) (map[string][]*metadatapb.TaskMetadata, error) {
	taskMap := make(map[string][]*metadatapb.TaskMetadata)

	taskQuery := fmt.Sprintf(`SHOW TASKS IN DATABASE %s`, quoteIdent(database))
	taskRows, err := d.db.QueryContext(ctx, taskQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", taskQuery, err)
	}
	defer taskRows.Close()

	columns, err := taskRows.Columns()
	if err != nil {
		return nil, fmt.Errorf("cannot get tasks from %q query: %w", taskQuery, err)
	}
	// https://docs.snowflake.com/en/sql-reference/sql/show-tasks#output
	taskNameIndex := columnIndex(columns, "name")
	taskIDIndex := columnIndex(columns, "id")
	schemaNameIndex := columnIndex(columns, "schema_name")
	ownerIndex := columnIndex(columns, "owner")
	commentIndex := columnIndex(columns, "comment")
	warehouseIndex := columnIndex(columns, "warehouse")
	scheduleIndex := columnIndex(columns, "schedule")
	predecessorsIndex := columnIndex(columns, "predecessors")
	stateIndex := columnIndex(columns, "state")
	conditionIndex := columnIndex(columns, "condition")
	for taskRows.Next() {
		// A task states no warehouse, schedule or condition when it uses the
		// session's, is manually triggered or runs unconditionally, so every
		// column is read as nullable.
		var taskName, taskID, schemaName, owner, comment, state sql.NullString
		var warehouse, schedule, condition sql.NullString
		var predecessors ArrayString
		var unused any
		cols := make([]any, len(columns))
		for i := range cols {
			cols[i] = &unused
		}
		setColumn(cols, taskNameIndex, &taskName)
		setColumn(cols, taskIDIndex, &taskID)
		setColumn(cols, schemaNameIndex, &schemaName)
		setColumn(cols, ownerIndex, &owner)
		setColumn(cols, commentIndex, &comment)
		setColumn(cols, warehouseIndex, &warehouse)
		setColumn(cols, scheduleIndex, &schedule)
		setColumn(cols, predecessorsIndex, &predecessors)
		setColumn(cols, stateIndex, &state)
		setColumn(cols, conditionIndex, &condition)
		if err := taskRows.Scan(cols...); err != nil {
			return nil, err
		}
		taskMap[schemaName.String] = append(taskMap[schemaName.String], &metadatapb.TaskMetadata{
			Name:         taskName.String,
			Id:           taskID.String,
			Owner:        owner.String,
			Comment:      comment.String,
			Warehouse:    warehouse.String,
			Schedule:     schedule.String,
			Predecessors: predecessors,
			State:        taskStateOf(state.String),
			Condition:    condition.String,
		})
	}
	if err := taskRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", taskQuery, err)
	}

	for _, tasks := range taskMap {
		slices.SortFunc(tasks, func(a, b *metadatapb.TaskMetadata) int {
			return strings.Compare(a.Name, b.Name)
		})
	}
	return taskMap, nil
}

// taskStateOf maps what SHOW TASKS states into the metadata's state.
func taskStateOf(state string) metadatapb.TaskMetadata_State {
	switch state {
	case "started":
		return metadatapb.TaskMetadata_STATE_STARTED
	case "suspended":
		return metadatapb.TaskMetadata_STATE_SUSPENDED
	default:
		return metadatapb.TaskMetadata_STATE_UNSPECIFIED
	}
}

// ArrayString scans the JSON array of strings a SHOW TASKS answer writes a
// task's predecessors as.
type ArrayString []string

// Scan implements the sql.Scanner interface.
func (a *ArrayString) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		// A task that is no other task's predecessor states an empty array, and
		// one the server left NULL has none.
		*a = nil
		return nil
	case string:
		return json.Unmarshal([]byte(v), a)
	case []byte:
		return json.Unmarshal(v, a)
	default:
		return errors.New("invalid type")
	}
}

// convertYesNo reads the YES/NO answer INFORMATION_SCHEMA.COLUMNS gives for a
// column's nullability.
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

// informationSchema is the database's INFORMATION_SCHEMA as a path: the
// database as one quoted identifier and the schema's own name, which is what a
// query names. Quoting it here keeps the caller's name one identifier and does
// not quote it twice.
func informationSchema(database string) string {
	return quoteIdent(database) + ".INFORMATION_SCHEMA"
}

// typeSize is what INFORMATION_SCHEMA.COLUMNS states of a type beside its name.
type typeSize struct {
	length, precision, scale, datetime sql.NullInt64
}

// columnType spells the type INFORMATION_SCHEMA.COLUMNS reports, whose DATA_TYPE
// names the base type and whose other columns carry its modifiers. Without them
// a synced NUMBER(12,2) and NUMBER(38,0) read alike.
func columnType(dataType string, size typeSize) string {
	switch strings.ToUpper(dataType) {
	case "NUMBER", "DECIMAL", "NUMERIC":
		if size.precision.Valid && size.scale.Valid {
			return fmt.Sprintf("%s(%d,%d)", dataType, size.precision.Int64, size.scale.Int64)
		}
	case "TEXT", "VARCHAR", "CHAR", "CHARACTER", "STRING", "BINARY", "VARBINARY":
		if size.length.Valid {
			return fmt.Sprintf("%s(%d)", dataType, size.length.Int64)
		}
	case "TIME", "TIMESTAMP_NTZ", "TIMESTAMP_LTZ", "TIMESTAMP_TZ":
		// 9 is what the type has when it states none.
		if size.datetime.Valid && size.datetime.Int64 != 9 {
			return fmt.Sprintf("%s(%d)", dataType, size.datetime.Int64)
		}
	}
	return dataType
}

// modified reports whether INFORMATION_SCHEMA.COLUMNS has no column for the
// modifiers of a type.
func modified(dataType string) bool {
	return slices.Contains([]string{"ARRAY", "OBJECT", "MAP", "VECTOR", "BINARY"}, dataType) || strings.HasPrefix(dataType, "INTERVAL ")
}
