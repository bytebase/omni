package driver

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// SyncInstance reads the server version and its databases. Hive has no role a
// sync reads, so Instance.Roles stays empty.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	var instanceMetadata driver.Instance

	// version.
	version, err := d.getVersion(ctx)
	if err != nil {
		return nil, err
	}

	// databases.
	databaseNames, err := d.getDatabaseNames(ctx)
	if err != nil {
		return nil, err
	}

	for _, v := range databaseNames {
		instanceMetadata.Databases = append(instanceMetadata.Databases, &metadatapb.DatabaseSchemaMetadata{
			Name: v,
		})
	}

	instanceMetadata.Version = version
	return &instanceMetadata, nil
}

// databaseNameOrDefault is the database a sync reads: the one the
// driver was opened on, or Hive's own default.
func (d *Driver) databaseNameOrDefault() string {
	if d.databaseName != "" {
		return d.databaseName
	}
	return "default"
}

// SyncDatabase reads the full schema of the database the driver reads.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	dbName := d.databaseNameOrDefault()

	schemaMetadata, err := d.getDatabaseInfoByName(ctx, dbName)
	if err != nil {
		return nil, fmt.Errorf("failed to get info from database %s: %w", dbName, err)
	}
	return &metadatapb.DatabaseSchemaMetadata{
		Name:    dbName,
		Schemas: []*metadatapb.SchemaMetadata{schemaMetadata},
	}, nil
}

func (d *Driver) getVersion(ctx context.Context) (string, error) {
	result, err := d.queryStatement(ctx, "SELECT VERSION()", 0)
	if err != nil {
		return "", fmt.Errorf("failed to get version from instance: %w", err)
	}

	if len(result.Rows) == 0 || len(result.Rows[0]) == 0 {
		return "", errors.New("invalid version result")
	}
	// rawVersion has the format of "1.2.3 commitID".
	rawVersion := result.Rows[0][0].String
	tokens := strings.Split(rawVersion, " ")
	if len(tokens) == 0 {
		return "", fmt.Errorf("invalid version %q", rawVersion)
	}
	return tokens[0], nil
}

func (d *Driver) getDatabaseNames(ctx context.Context) ([]string, error) {
	var databaseNames []string
	result, err := d.queryStatement(ctx, "SHOW DATABASES", 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get database names from instance: %w", err)
	}
	for _, row := range result.Rows {
		if len(row) == 0 {
			return nil, errors.New("row values have zero length")
		}
		databaseNames = append(databaseNames, row[0].String)
	}
	return databaseNames, nil
}

func (d *Driver) listTablesNames(ctx context.Context, databaseName string) ([]string, error) {
	result, err := d.queryStatement(ctx, fmt.Sprintf("SHOW TABLES FROM %s", quoteBacktick(databaseName)), 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get tables from database %s: %w", databaseName, err)
	}

	var tableNames []string
	for _, row := range result.Rows {
		if len(row) == 0 {
			return nil, errors.New("row values have zero length")
		}
		tableNames = append(tableNames, row[0].String)
	}
	return tableNames, nil
}

// getDatabaseInfoByName reads every table and view of a database.
func (d *Driver) getDatabaseInfoByName(ctx context.Context, databaseName string) (*metadatapb.SchemaMetadata, error) {
	names, err := d.listTablesNames(ctx, databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}
	objects := make([]any, len(names))
	if err := driver.ForEach(ctx, len(names), d.parallel, func(ctx context.Context, i int) error {
		var err error
		objects[i], err = d.readObject(ctx, databaseName, names[i])
		return err
	}); err != nil {
		return nil, err
	}
	schema := &metadatapb.SchemaMetadata{Name: databaseName}
	for _, object := range objects {
		switch object := object.(type) {
		case *metadatapb.TableMetadata:
			schema.Tables = append(schema.Tables, object)
		case *metadatapb.ExternalTableMetadata:
			schema.ExternalTables = append(schema.ExternalTables, object)
		case *metadatapb.ViewMetadata:
			schema.Views = append(schema.Views, object)
		case *metadatapb.MaterializedViewMetadata:
			schema.MaterializedViews = append(schema.MaterializedViews, object)
		}
	}
	return schema, nil
}

// TableInfo is what one DESCRIBE FORMATTED answer says about a table.
type TableInfo struct {
	database string
	// tableType is the type DESCRIBE FORMATTED states, such as MANAGED_TABLE.
	tableType    string
	colMetadatas []*metadatapb.ColumnMetadata
	numRows      int
	// viewDef is the query a view or materialized view was created with.
	viewDef string
	// expandedViewDef is the query as the server renders it, with every
	// identifier quoted.
	expandedViewDef string
	totalSize       int
	comment         string
	// storage is what DESCRIBE FORMATTED states about how the table reads its
	// files, which each partition's is compared against.
	storage     storage
	location    string
	constraints []*constraint
	// params is the Table Parameters section DESCRIBE FORMATTED states,
	// unescaped from the formatter's rendering.
	params map[string]string
}

const (
	columnSection = iota
	tableInfoSection
	storageSection
	viewSection
	constraintSection
	otherSection
)

func (d *Driver) getTableInfo(ctx context.Context, tableName string, databaseName string) (
	*TableInfo,
	error,
) {
	tableInfo := &TableInfo{}

	query := fmt.Sprintf("DESCRIBE FORMATTED `%s`.`%s`", databaseName, tableName)
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to describe table %s: %w", tableName, err)
	}
	defer rows.Close()

	section := columnSection
	inTableParams := false
	var storage storageReader
	var constraints constraintReader
	// transforms is whether the rows state how an Iceberg table partitions, a
	// column each, beside the columns themselves.
	transforms := false
	// reading is the field the view section states over several rows.
	var reading *string
	for rows.Next() {
		// DESCRIBE FORMATTED answers NULL for the cells a section's headings and
		// blank separator rows do not fill, so each cell is read as a value that
		// may be absent.
		var (
			colName, dataType, comment sql.NullString
		)
		if err := rows.Scan(&colName, &dataType, &comment); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		colNameValue, dataTypeValue, commentValue := colName.String, dataType.String, comment.String

		// The first rows are column metadata, followed by "# Detailed Table Information" and "# Storage Information"
		switch {
		case strings.HasPrefix(colNameValue, "# col_name"):
			continue
		case strings.HasPrefix(colNameValue, "# Detailed Table Information"):
			section = tableInfoSection
			inTableParams = false
		case strings.HasPrefix(colNameValue, "# Storage Information"):
			section = storageSection
		case strings.HasPrefix(colNameValue, "# View Information"):
			section = viewSection
			reading = nil
		case strings.HasPrefix(colNameValue, "# Materialized View Information"):
			// A materialized view states its query under its own heading, which
			// is where the definition of the view comes from.
			section = viewSection
			reading = nil
		case strings.HasPrefix(colNameValue, "# Constraints"):
			section = constraintSection
			reading = nil
		case strings.HasPrefix(colNameValue, "#") && section == constraintSection && constraints.heading(trimField(colNameValue)):
			reading = nil
			continue
		case strings.HasPrefix(colNameValue, "# Partition Transform Information"):
			transforms = true
		case strings.HasPrefix(colNameValue, "#") && section != columnSection:
			// Headings after Storage or View (such as # Constraints or
			// # Materialized View Source table information) end the section so
			// their rows do not leak into storage or query text.
			section = otherSection
			reading = nil
		default:
			// No action needed for other cases
		}
		switch section {
		case columnSection:
			if colNameValue != "" && dataTypeValue != "" && !transforms {
				// Column metadata.
				position := len(tableInfo.colMetadatas) + 1
				tableInfo.colMetadatas = append(tableInfo.colMetadatas, &metadatapb.ColumnMetadata{
					Name:     colNameValue,
					Type:     dataTypeValue,
					Comment:  unescapeDescribed(commentValue),
					Position: int32(position),
				})
			}
		case tableInfoSection:
			label := trimField(colNameValue)
			switch {
			case label == "Table Parameters:":
				inTableParams = true
				continue
			case label != "":
				inTableParams = false
			}
			switch {
			case label == "Database:":
				// The database as the server stores its name, which a statement
				// a definition qualifies with.
				tableInfo.database = trimField(dataTypeValue)
			case label == "Location:":
				tableInfo.location = trimField(dataTypeValue)
			case label == "Table Type:":
				tableInfo.tableType = trimField(dataTypeValue)
			case inTableParams && label == "" && trimField(dataTypeValue) != "":
				key := unescapeDescribed(trimField(dataTypeValue))
				val := unescapeDescribed(trimField(commentValue))
				if tableInfo.params == nil {
					tableInfo.params = map[string]string{}
				}
				tableInfo.params[key] = val
				switch key {
				case "numRows":
					n, err := strconv.Atoi(val)
					if err != nil {
						return nil, fmt.Errorf("failed to parse row count: %w", err)
					}
					tableInfo.numRows = n
				case "totalSize":
					n, err := strconv.Atoi(val)
					if err != nil {
						return nil, fmt.Errorf("failed to parse row count: %w", err)
					}
					tableInfo.totalSize = n
				case "comment":
					// The formatter renders a parameter escaped, so a backslash in
					// the comment is the one it escaped rather than the one stored.
					tableInfo.comment = val
				}
			default:
				// No action needed for other table info fields
			}
		case storageSection:
			storage.read(trimField(colNameValue), trimField(dataTypeValue), trimField(commentValue))
		case constraintSection:
			if reading != nil {
				if line, ok := queryRow(colNameValue, dataType, comment); ok {
					*reading += "\n" + line
					continue
				}
			}
			reading = constraints.read(trimField(colNameValue), trimField(dataTypeValue), trimField(commentValue))
		case viewSection:
			switch {
			case strings.HasPrefix(colNameValue, "View Original Text:"):
				tableInfo.viewDef = trimField(dataTypeValue)
				reading = &tableInfo.viewDef
			case strings.HasPrefix(colNameValue, "Original Query:"):
				tableInfo.viewDef = trimField(dataTypeValue)
				reading = &tableInfo.viewDef
			case strings.HasPrefix(colNameValue, "Expanded Query:"):
				tableInfo.expandedViewDef = trimField(dataTypeValue)
				reading = &tableInfo.expandedViewDef
			case reading != nil:
				line, ok := queryRow(colNameValue, dataType, comment)
				if !ok {
					reading = nil
					continue
				}
				*reading += "\n" + line
			default:
				// No action needed for other view fields
			}
		default:
			// No action needed for other sections
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}
	tableInfo.storage = storage.storage
	tableInfo.constraints = constraints.sorted()

	return tableInfo, nil
}

// constraintKinds are the kinds of constraint by the headings DESCRIBE FORMATTED
// lists them under, in the order the metadata does.
var constraintKinds = []struct{ heading, kind string }{
	{"# Primary Key", "PRIMARY KEY"},
	{"# Unique Constraints", "UNIQUE"},
	{"# Not Null Constraints", "NOT NULL"},
	{"# Default Constraints", "DEFAULT"},
	{"# Check Constraints", "CHECK"},
	{"# Foreign Keys", "FOREIGN KEY"},
}

// constraint is one constraint DESCRIBE FORMATTED states.
type constraint struct {
	// kind is PRIMARY KEY, UNIQUE, FOREIGN KEY, NOT NULL, DEFAULT or CHECK.
	kind, name string
	// columns is empty for a CHECK of the table.
	columns []string
	// expression is a DEFAULT's value or a CHECK's condition.
	expression string
	// What a FOREIGN KEY references.
	referencedDatabase, referencedTable string
	referencedColumns                   []string
	// enabled is whether Hive enforces the constraint, and rely whether its
	// optimizer relies on it. setOptions sets both.
	enabled, rely bool
}

// constraintReader reads the rows of a DESCRIBE FORMATTED constraints section.
type constraintReader struct {
	kind        string
	constraints []*constraint
}

// heading reads a heading, and reports whether it is of a kind of constraint.
func (r *constraintReader) heading(label string) bool {
	for _, k := range constraintKinds {
		if label == k.heading {
			r.kind = k.kind
			return true
		}
	}
	return false
}

// read reads one row's cells, and returns the expression the rows after it may
// continue, if the row states one.
func (r *constraintReader) read(label, value, extra string) *string {
	if label == "Constraint Name:" {
		r.constraints = append(r.constraints, &constraint{kind: r.kind, name: value})
		return nil
	}
	if len(r.constraints) == 0 {
		return nil
	}
	c := r.constraints[len(r.constraints)-1]
	if parent, ok := strings.CutPrefix(label, "Parent Column Name:"); ok {
		if parts := strings.SplitN(parent, ".", 3); len(parts) == 3 {
			c.referencedDatabase, c.referencedTable = parts[0], parts[1]
			c.referencedColumns = append(c.referencedColumns, parts[2])
		}
		c.columns = append(c.columns, strings.TrimPrefix(value, "Column Name:"))
		return nil
	}
	column, ok := strings.CutPrefix(label, "Column Name:")
	if !ok {
		return nil
	}
	if column == "" {
		column = value
	}
	// A CHECK of the table names no column.
	if c.kind != "CHECK" || column != "null" {
		c.columns = append(c.columns, column)
	}
	for _, prefix := range []string{"Default Value:", "Check Value:"} {
		if expression, ok := strings.CutPrefix(value, prefix); ok {
			c.expression = expression
			return &c.expression
		}
	}
	return nil
}

// sorted returns the constraints by kind and name: Hive lists them in no order.
func (r *constraintReader) sorted() []*constraint {
	order := func(c *constraint) int {
		return slices.IndexFunc(constraintKinds, func(k struct{ heading, kind string }) bool { return k.kind == c.kind })
	}
	slices.SortFunc(r.constraints, func(a, b *constraint) int {
		return cmp.Or(order(a)-order(b), strings.Compare(a.name, b.name))
	})
	return r.constraints
}

// queryRow reads one row of a DESCRIBE FORMATTED view section as a line of
// the query being read, and false for a row that states none of it: the query
// continues in rows whose label is empty, and the rows that end the section
// leave every cell absent where a line the query holds empty states blank ones.
// The layout pads a line on the right, so the line's own indent stands.
func queryRow(label string, dataType, comment sql.NullString) (string, bool) {
	if trimField(label) != "" {
		return "", false
	}
	if !dataType.Valid && !comment.Valid {
		return "", false
	}
	return strings.TrimRight(dataType.String, " ") + strings.TrimRight(comment.String, " "), true
}

func trimField(field string) string {
	return strings.Trim(field, " ")
}
