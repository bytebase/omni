package driver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"sort"
	"strings"

	clickhouse "github.com/ClickHouse/clickhouse-go/v2"

	"github.com/bytebase/omni/clickhouse/deparse"
	chparser "github.com/bytebase/omni/clickhouse/parser"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

var (
	systemDatabases = map[string]bool{
		"system":             true,
		"information_schema": true,
		"INFORMATION_SCHEMA": true,
	}
	// storageTable matches the tables the server keeps for an object: a
	// materialized view with its own engine has ".inner_id.<uuid>", a TimeSeries
	// table has one per role, ".inner_id.<role>.<uuid>", and a window view has
	// ".inner.<uuid>" and, with its own engine, ".inner.target.<uuid>". They are
	// the object's storage, so a dump that wrote them would make a second one
	// beside the object's own. The shape is matched as the server writes it
	// rather than by a prefix a user's own name could take.
	storageTable = regexp.MustCompile(`^[.]inner(_id)?[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	// unknownDatabase is ClickHouse's UNKNOWN_DATABASE.
	unknownDatabase int32 = 81
	// systemDatabaseClause is built in sorted order so a recording's query
	// text does not move with Go's map iteration.
	systemDatabaseClause = func() string {
		names := make([]string, 0, len(systemDatabases))
		for name := range systemDatabases {
			names = append(names, name)
		}
		sort.Strings(names)
		quoted := make([]string, 0, len(names))
		for _, name := range names {
			quoted = append(quoted, fmt.Sprintf("'%s'", name))
		}
		return strings.Join(quoted, ", ")
	}()
)

// SyncInstance syncs the instance: the server version, its user databases
// without their tables, and its users and roles, each with the access
// statements the server states for it (getInstanceRoles).
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	version, err := d.getVersion(ctx)
	if err != nil {
		if d.engineVersion == "" {
			return nil, err
		}
		version = d.engineVersion
	}

	instanceRoles, err := d.getInstanceRoles(ctx)
	if err != nil {
		return nil, err
	}

	var databases []*metadatapb.DatabaseSchemaMetadata
	where := fmt.Sprintf("schema_name NOT IN (%s)", systemDatabaseClause)
	query := `
		SELECT
			schema_name
		FROM information_schema.schemata
		WHERE ` + where + `
		ORDER BY schema_name`
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, formatErrorWithQuery(err, query)
	}
	defer rows.Close()
	for rows.Next() {
		database := &metadatapb.DatabaseSchemaMetadata{}
		if err := rows.Scan(&database.Name); err != nil {
			return nil, err
		}
		databases = append(databases, database)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &driver.Instance{
		Version:   version,
		Databases: databases,
		Roles:     instanceRoles,
	}, nil
}

// SyncDatabase syncs the database's schema: one schema holding its tables and
// views, each with its columns, data-skipping indexes, sorting keys and what
// else its CREATE states, and its row policies. A secret in an engine's or a
// source's arguments is the server's [HIDDEN] placeholder, on a release that
// hides one. A database that is not there is driver.ErrNotFound.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	metadata, err := d.syncDatabase(ctx)
	if err != nil {
		return nil, wrapDatabaseNotFound(err)
	}
	return metadata, nil
}

// wrapDatabaseNotFound reports a database ClickHouse says it does not have as
// driver.ErrNotFound: a sync names the database it reads, so its
// absence is the object the call asked for and not a failure of the read. The
// client answers UNKNOWN_DATABASE for the database its connection opens on.
func wrapDatabaseNotFound(err error) error {
	var engineError *clickhouse.Exception
	if errors.As(err, &engineError) && engineError.Code == unknownDatabase {
		return fmt.Errorf("%w: %s", driver.ErrNotFound, engineError.Message)
	}
	return err
}

func (d *Driver) syncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	databaseName, err := d.syncDatabaseName(ctx)
	if err != nil {
		return nil, err
	}
	schemaMetadata := &metadatapb.SchemaMetadata{
		Name: "",
	}

	// tableName -> columns
	columnMap := make(map[string][]*metadatapb.ColumnMetadata)
	columnQuery := `
		SELECT
			table_name,
			column_name,
			ordinal_position,
			column_default,
			is_nullable,
			column_type,
			ifNull(character_set_name, ''),
			ifNull(collation_name, ''),
			column_comment
		FROM information_schema.columns
		WHERE table_schema = $1
		ORDER BY table_name, ordinal_position`
	columnRows, err := d.db.QueryContext(ctx, columnQuery, databaseName)
	if err != nil {
		return nil, formatErrorWithQuery(err, columnQuery)
	}
	defer columnRows.Close()
	for columnRows.Next() {
		column := &metadatapb.ColumnMetadata{}
		// https://clickhouse.com/docs/en/operations/system-tables/information_schema#columns
		// defaultValueExpression is an expression for the default value, or an
		// empty string if it is not defined.
		var tableName, nullable, defaultValueExpression string
		if err := columnRows.Scan(
			&tableName,
			&column.Name,
			&column.Position,
			&defaultValueExpression,
			&nullable,
			&column.Type,
			&column.CharacterSet,
			&column.Collation,
			&column.Comment,
		); err != nil {
			return nil, err
		}
		nullableBool, err := convertYesNo(nullable)
		if err != nil {
			return nil, err
		}
		column.Nullable = nullableBool
		if defaultValueExpression == "" {
			column.Default = "NULL"
		} else {
			column.Default = defaultValueExpression
		}
		columnMap[tableName] = append(columnMap[tableName], column)
	}
	if err := columnRows.Err(); err != nil {
		return nil, formatErrorWithQuery(err, columnQuery)
	}
	if err := columnRows.Close(); err != nil {
		return nil, err
	}
	if err := d.syncComputedColumns(ctx, databaseName, columnMap); err != nil {
		return nil, err
	}

	// system.tables is used rather than information_schema.tables because it
	// carries the engine. metadata_modification_time is not selected: Bytebase
	// read it into a field the metadata never held, and its value would make a
	// recording differ from the next.
	//
	// create_table_query is SHOW CREATE TABLE's statement on one line, whose
	// clauses readLayout reads. as_select is a view's query on one line, and
	// formatting it gives the one SHOW CREATE TABLE writes. A query the server
	// cannot format stays on its line, and so does every one on a release
	// without formatQueryOrNull.
	const tableQueryFormat = `
		SELECT
			name,
			engine,
			ifNull(total_rows, 0),
			ifNull(total_bytes, 0),
			create_table_query,
			%s,
			comment,
			sorting_key,
			primary_key
		FROM system.tables
		WHERE database = $1
		ORDER BY name`
	tableQuery := fmt.Sprintf(tableQueryFormat, "if(as_select = '', '', ifNull(formatQueryOrNull(as_select), as_select))")
	type tableRow struct {
		name, engine, statement, query, comment, sortingKey, primaryKey string
		rowCount, totalBytes                                            int64
	}
	tableRows, err := d.db.QueryContext(ctx, tableQuery, databaseName)
	if isEngineError(err, unknownFunction) {
		tableQuery = fmt.Sprintf(tableQueryFormat, "as_select")
		tableRows, err = d.db.QueryContext(ctx, tableQuery, databaseName)
	}
	if err != nil {
		return nil, formatErrorWithQuery(err, tableQuery)
	}
	var tableList []tableRow
	for tableRows.Next() {
		var row tableRow
		if err := tableRows.Scan(
			&row.name,
			&row.engine,
			&row.rowCount,
			&row.totalBytes,
			&row.statement,
			&row.query,
			&row.comment,
			&row.sortingKey,
			&row.primaryKey,
		); err != nil {
			_ = tableRows.Close()
			return nil, err
		}
		tableList = append(tableList, row)
	}
	if err := tableRows.Err(); err != nil {
		_ = tableRows.Close()
		return nil, formatErrorWithQuery(err, tableQuery)
	}
	if err := tableRows.Close(); err != nil {
		return nil, err
	}
	// tableName -> data skipping indexes. Only a table has them, so a database
	// of views alone is not asked for any, and syncs for a login that may not
	// read system.data_skipping_indices.
	var indexMap map[string][]*metadatapb.IndexMetadata
	if slices.ContainsFunc(tableList, func(row tableRow) bool { return row.engine != "View" }) {
		indexMap, err = d.getDataSkippingIndices(ctx, databaseName)
		if err != nil {
			return nil, err
		}
	}
	for _, row := range tableList {
		// An object whose statement does not read keeps what the system tables
		// state, so the rest of the database syncs. A dump then names it.
		layout, err := readLayout(row.statement)
		if err != nil {
			slog.Warn("cannot read the statement of an object", slog.String("database", databaseName), slog.String("object", row.name), slog.String("error", err.Error()))
		}
		// For a view, the engine is "View".
		if row.engine == "View" {
			view := &metadatapb.ViewMetadata{
				Name:    row.name,
				Columns: columnMap[row.name],
				Comment: row.comment,
			}
			if layout != nil {
				view.Definition = row.query
				view.Clauses, view.SqlSecurity = layout.clauses, layout.sqlSecurity
			}
			schemaMetadata.Views = append(schemaMetadata.Views, view)
			continue
		}
		table := &metadatapb.TableMetadata{
			Name:     row.name,
			Columns:  columnMap[row.name],
			Engine:   row.engine,
			RowCount: row.rowCount,
			DataSize: row.totalBytes,
			Comment:  row.comment,
			SkipDump: storageTable.MatchString(row.name),
			Indexes:  indexMap[row.name],
		}
		if row.primaryKey != "" {
			primaryKeys := splitKeyExpressions(row.primaryKey)
			// ClickHouse keeps primary keys in system.tables rather than in an
			// index, so they are recorded as one to fit the metadata design.
			table.Indexes = append(table.Indexes, &metadatapb.IndexMetadata{
				Primary:     true,
				Visible:     true,
				Expressions: primaryKeys,
			})
		}
		if row.sortingKey != "" {
			table.SortingKeys = splitKeyExpressions(row.sortingKey)
		}
		if layout != nil {
			layout.setTable(table)
			if strings.HasSuffix(table.Kind, "VIEW") {
				table.Query = row.query
			}
		}
		schemaMetadata.Tables = append(schemaMetadata.Tables, table)
	}
	if schemaMetadata.OtherObjects, err = d.getRowPolicies(ctx, databaseName); err != nil {
		return nil, err
	}

	return &metadatapb.DatabaseSchemaMetadata{
		Name:    databaseName,
		Schemas: []*metadatapb.SchemaMetadata{schemaMetadata},
	}, nil
}

// syncComputedColumns records each ALIAS and MATERIALIZED column's kind as
// its Generation: information_schema.columns lists them with the others,
// but SELECT * leaves them out, and an ALIAS column is computed from its
// expression whenever it is read.
func (d *Driver) syncComputedColumns(ctx context.Context, database string, columnMap map[string][]*metadatapb.ColumnMetadata) error {
	const query = `
		SELECT table, name, default_kind, default_expression
		FROM system.columns
		WHERE database = $1 AND default_kind IN ('ALIAS', 'MATERIALIZED')
		ORDER BY table, name`
	rows, err := d.db.QueryContext(ctx, query, database)
	if err != nil {
		return formatErrorWithQuery(err, query)
	}
	defer rows.Close()
	for rows.Next() {
		var table, name, kind, expression string
		if err := rows.Scan(&table, &name, &kind, &expression); err != nil {
			return err
		}
		generation := &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_STORED, Expression: expression}
		if kind == "ALIAS" {
			generation.Type = metadatapb.GenerationMetadata_TYPE_VIRTUAL
		}
		for _, column := range columnMap[table] {
			if column.Name == name {
				column.Generation = generation
			}
		}
	}
	if err := rows.Err(); err != nil {
		return formatErrorWithQuery(err, query)
	}
	return rows.Close()
}

// splitKeyExpressions splits ClickHouse's comma-separated sorting key, primary
// key and index expressions at top-level commas only: a function or tuple keeps
// its own commas.
func splitKeyExpressions(s string) []string {
	l := chparser.NewLexer(s)
	var expressions []string
	start, depth := 0, 0
	for {
		tok := l.NextToken()
		if tok.Type == chparser.TokEOF {
			break
		}
		switch tok.Type {
		case chparser.TokLParen, chparser.TokLBracket, chparser.TokLBrace:
			depth++
		case chparser.TokRParen, chparser.TokRBracket, chparser.TokRBrace:
			if depth > 0 {
				depth--
			}
		case chparser.TokComma:
			if depth == 0 {
				if expr := strings.TrimSpace(s[start:tok.Pos]); expr != "" {
					expressions = append(expressions, expr)
				}
				start = tok.End
			}
		}
	}
	if expr := strings.TrimSpace(s[start:]); expr != "" {
		expressions = append(expressions, expr)
	}
	return expressions
}

// syncDatabaseName is Config.Database, or the connection's own database when
// the caller left it empty, which is the engine's default.
func (d *Driver) syncDatabaseName(ctx context.Context) (string, error) {
	if d.databaseName != "" {
		return d.databaseName, nil
	}
	const query = "SELECT currentDatabase()"
	var name string
	if err := d.db.QueryRowContext(ctx, query).Scan(&name); err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("query %q returned empty row", query)
		}
		return "", formatErrorWithQuery(err, query)
	}
	return name, nil
}

// getDataSkippingIndices reads the data skipping indexes of every table of the
// database, by table name and in name order within a table.
func (d *Driver) getDataSkippingIndices(ctx context.Context, database string) (map[string][]*metadatapb.IndexMetadata, error) {
	query := `
		SELECT
			table,
			name,
			type,
			expr,
			granularity
		FROM system.data_skipping_indices
		WHERE database = $1
		ORDER BY table, name`
	rows, err := d.db.QueryContext(ctx, query, database)
	if err != nil {
		return nil, formatErrorWithQuery(err, query)
	}
	defer rows.Close()

	indexMap := make(map[string][]*metadatapb.IndexMetadata)
	for rows.Next() {
		var table, expr string
		index := &metadatapb.IndexMetadata{Visible: true}
		if err := rows.Scan(
			&table,
			&index.Name,
			&index.Type,
			&expr,
			&index.Granularity,
		); err != nil {
			return nil, err
		}
		index.Expressions = splitKeyExpressions(expr)
		indexMap[table] = append(indexMap[table], index)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return indexMap, nil
}

// getRowPolicies reads the row policies on the database's tables and on the
// database itself (ON db.*), in table and name order. A login that may not read
// them (SHOW ROW POLICIES) syncs the database without them.
func (d *Driver) getRowPolicies(ctx context.Context, database string) ([]*metadatapb.ObjectMetadata, error) {
	const query = `
		SELECT
			short_name,
			table,
			is_restrictive,
			ifNull(select_filter, ''),
			apply_to_all,
			arraySort(apply_to_list),
			arraySort(apply_to_except)
		FROM system.row_policies
		WHERE database = $1
		ORDER BY table, short_name`
	rows, err := d.db.QueryContext(ctx, query, database)
	if isAccessDenied(err) {
		slog.Warn("cannot read row policies, the login lacks SHOW ROW POLICIES", slog.String("database", database))
		return nil, nil
	}
	if err != nil {
		return nil, formatErrorWithQuery(err, query)
	}
	defer rows.Close()
	var policies []*metadatapb.ObjectMetadata
	for rows.Next() {
		var name, table, using string
		var restrictive, applyToAll uint8
		var roles, exceptRoles []string
		if err := rows.Scan(&name, &table, &restrictive, &using, &applyToAll, &roles, &exceptRoles); err != nil {
			return nil, err
		}
		target := "*"
		if table != "" {
			target = deparse.QuoteIdentifier(table)
		}
		clauses := []string{"ON " + deparse.QuoteIdentifier(database) + "." + target}
		if restrictive == 1 {
			clauses = append(clauses, "AS RESTRICTIVE")
		}
		if using != "" {
			clauses = append(clauses, "FOR SELECT USING "+using)
		}
		switch {
		case applyToAll == 1 && len(exceptRoles) > 0:
			clauses = append(clauses, "TO ALL EXCEPT "+quoteIdentifiers(exceptRoles))
		case applyToAll == 1:
			clauses = append(clauses, "TO ALL")
		case len(roles) > 0:
			clauses = append(clauses, "TO "+quoteIdentifiers(roles))
		}
		policies = append(policies, &metadatapb.ObjectMetadata{Type: "ROW POLICY", Name: name, Clauses: clauses})
	}
	if err := rows.Err(); err != nil {
		return nil, formatErrorWithQuery(err, query)
	}
	return policies, rows.Close()
}

func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = deparse.QuoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}

func (d *Driver) getVersion(ctx context.Context) (string, error) {
	const query = "SELECT VERSION()"
	var version string
	if err := d.db.QueryRowContext(ctx, query).Scan(&version); err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("query %q returned empty row", query)
		}
		return "", formatErrorWithQuery(err, query)
	}
	return version, nil
}

// convertYesNo converts ClickHouse's 0/1 and YES/NO spellings to a bool.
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

// formatErrorWithQuery is Bytebase's db/util.FormatErrorWithQuery.
func formatErrorWithQuery(err error, query string) error {
	return fmt.Errorf("failed to execute query %q: %w", query, err)
}
