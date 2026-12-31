package driver

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"
	"google.golang.org/protobuf/proto"

	dbxanalysis "github.com/bytebase/omni/databricks/analysis"
	"github.com/bytebase/omni/databricks/deparse"
	"github.com/bytebase/omni/databricks/parser"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// SyncInstance reads the SQL version and the workspace's catalog names. A
// catalog is the unit a caller syncs, so the databases are names only:
// SyncDatabase reads one catalog's schemas and tables. Roles stay empty because
// Unity Catalog exposes no role a sync reads, which is where Bytebase's TODO
// left it.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	result, err := d.queryStatement(ctx, "SELECT VERSION()")
	if err != nil {
		return nil, wrapError("failed to read the instance version", err)
	}
	version, err := versionFromResult(result)
	if err != nil {
		return nil, err
	}
	catalogNames, err := d.listCatalogs(ctx)
	if err != nil {
		return nil, wrapError("failed to list catalogs", err)
	}

	instance := &driver.Instance{Version: version}
	for _, name := range catalogNames {
		instance.Databases = append(instance.Databases, &metadatapb.DatabaseSchemaMetadata{Name: name})
	}
	return instance, nil
}

// SyncDatabase reads the catalog the driver was opened on: its schemas, tables,
// views, functions and procedures. An empty catalog answers nothing, as
// Bytebase's sync did.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	if d.catalog == "" {
		return nil, nil
	}
	catalogs, err := d.listCatalogs(ctx)
	if err != nil {
		return nil, wrapError("failed to list catalogs", err)
	}
	if !slices.Contains(catalogs, d.catalog) {
		return nil, fmt.Errorf("%w: catalog %q", driver.ErrNotFound, d.catalog)
	}
	schemasInfo, err := d.client.Schemas.ListAll(ctx, catalogapi.ListSchemasRequest{CatalogName: d.catalog})
	if err != nil {
		return nil, wrapError("failed to list schemas", err)
	}
	slices.SortFunc(schemasInfo, func(a, b catalogapi.SchemaInfo) int { return cmp.Compare(a.Name, b.Name) })

	schemas := make([]*metadatapb.SchemaMetadata, len(schemasInfo))
	tables := make([][]catalogapi.TableInfo, len(schemasInfo))
	routines := make([][]catalogapi.FunctionInfo, len(schemasInfo))
	if err := driver.ForEach(ctx, len(schemasInfo), d.parallel, func(ctx context.Context, i int) error {
		schemas[i] = &metadatapb.SchemaMetadata{Name: schemasInfo[i].Name}
		var err error
		tables[i], err = d.client.Tables.ListAll(ctx, catalogapi.ListTablesRequest{
			CatalogName: d.catalog,
			SchemaName:  schemasInfo[i].Name,
		})
		slices.SortFunc(tables[i], func(a, b catalogapi.TableInfo) int { return cmp.Compare(a.Name, b.Name) })
		return err
	}); err != nil {
		return nil, wrapError("failed to list tables", err)
	}
	if err := driver.ForEach(ctx, len(schemasInfo), d.parallel, func(ctx context.Context, i int) error {
		if !deparse.HasStatements(d.catalog, schemasInfo[i].Name) {
			return nil
		}
		var err error
		routines[i], err = d.client.Functions.ListAll(ctx, catalogapi.ListFunctionsRequest{
			CatalogName: d.catalog,
			SchemaName:  schemasInfo[i].Name,
		})
		slices.SortFunc(routines[i], func(a, b catalogapi.FunctionInfo) int { return cmp.Compare(a.Name, b.Name) })
		return err
	}); err != nil {
		return nil, wrapError("failed to list functions", err)
	}

	tablesInfo := slices.Concat(tables...)
	listed, err := d.readConstraints(ctx, tablesInfo)
	if err != nil {
		return nil, err
	}
	routinesInfo := slices.Concat(routines...)
	if err := d.readRoutineNames(ctx, routinesInfo, listed); err != nil {
		return nil, err
	}
	objects := make([]proto.Message, len(tablesInfo)+len(routinesInfo))
	if err := driver.ForEach(ctx, len(objects), d.parallel, func(ctx context.Context, i int) error {
		var err error
		if i < len(tablesInfo) {
			objects[i], err = d.readObject(ctx, &tablesInfo[i], listed)
		} else {
			objects[i], err = d.readRoutine(ctx, &routinesInfo[i-len(tablesInfo)], listed)
		}
		return err
	}); err != nil {
		return nil, err
	}
	routineObjects := objects[len(tablesInfo):]
	for i, schema := range schemas {
		appendObjects(schema, objects[:len(tables[i])])
		appendObjects(schema, routineObjects[:len(routines[i])])
		objects, routineObjects = objects[len(tables[i]):], routineObjects[len(routines[i]):]
	}
	return &metadatapb.DatabaseSchemaMetadata{Name: d.catalog, Schemas: schemas}, nil
}

// listCatalogs returns the workspace's catalog names in name order.
func (d *Driver) listCatalogs(ctx context.Context) ([]string, error) {
	catalogs, err := d.client.Catalogs.ListAll(ctx, catalogapi.ListCatalogsRequest{})
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(catalogs))
	for _, catalogInfo := range catalogs {
		names = append(names, catalogInfo.Name)
	}
	sort.Strings(names)
	return names, nil
}

// readObject reads one object of a listing: what the listing states of it, what
// the statement that creates it does and the listing does not, and what a view
// reads. An object of a kind a sync does not keep, a foreign table, is nil. The
// objects Databricks owns state no more than the listing: nothing dumps them. Nor
// does one whose definition this package cannot read whole, which a dump refuses.
func (d *Driver) readObject(ctx context.Context, info *catalogapi.TableInfo, listed *listedCatalog) (proto.Message, error) {
	if !isKept(info.TableType) {
		return nil, nil
	}
	columns := convertToColumnMetadata(info.Columns)
	query := info.ViewDefinition
	var layout *objectLayout
	var reads []string
	if deparse.HasStatements(info.CatalogName, info.SchemaName) {
		var err error
		if layout, err = listed.layoutOf(info, columns); errors.Is(err, errNotListed) {
			var stmt string
			if stmt, err = d.showCreateTable(ctx, info); err != nil {
				return nil, err
			}
			if layout, err = readLayout(stmt, info.Columns); err == nil {
				err = layout.complete(info, columns)
			}
			if err == nil {
				query = cmp.Or(query, layout.query)
			}
		}
		if err != nil {
			slog.Warn("cannot read the definition of an object, no dump can write it", slog.String("object", deparse.QualifiedName(info.CatalogName, info.SchemaName, info.Name)), slog.String("error", err.Error()))
			layout = nil
			// That says it is not read, as the query, which masking reads, stays.
			for _, column := range columns {
				column.DeclaredType = ""
			}
		}
		if info.TableType == catalogapi.TableTypeMetricView {
			reads = metricViewReads(info)
		} else {
			query, reads = dbxanalysis.QualifyReads(query, listed.resolver(info))
		}
	}
	if layout == nil {
		layout = &objectLayout{}
	}
	switch info.TableType {
	case catalogapi.TableTypeView, catalogapi.TableTypeMetricView:
		return &metadatapb.ViewMetadata{
			Name:              info.Name,
			Definition:        query,
			Comment:           info.Comment,
			Columns:           columns,
			DependencyColumns: convertToDependencyColumns(info.CatalogName, reads),
			Clauses:           layout.clauses(),
		}, nil
	case catalogapi.TableTypeMaterializedView, catalogapi.TableTypeStreamingTable:
		// Both are tables the service keeps filled from a query, and restore
		// after what the query reads.
		return &metadatapb.MaterializedViewMetadata{
			Name:              info.Name,
			Definition:        query,
			Comment:           info.Comment,
			Columns:           columns,
			DependencyColumns: convertToDependencyColumns(info.CatalogName, reads),
			Refresh:           layout.refresh,
			Kind:              layout.kind,
			Elements:          layout.expectations,
			Indexes:           layout.keys.indexes,
			ForeignKeys:       layout.keys.foreignKeys,
			SortingKeys:       layout.sortingKeys,
			PartitionBy:       layout.partitionBy,
			Clauses:           layout.clauses(),
		}, nil
	case catalogapi.TableTypeExternal, catalogapi.TableTypeExternalShallowClone:
		return &metadatapb.ExternalTableMetadata{
			Name:        info.Name,
			Columns:     columns,
			Comment:     info.Comment,
			Indexes:     layout.keys.indexes,
			ForeignKeys: layout.keys.foreignKeys,
			SortingKeys: layout.sortingKeys,
			PartitionBy: layout.partitionBy,
			Location:    layout.location,
			Clauses:     layout.clauses(),
		}, nil
	default:
		return &metadatapb.TableMetadata{
			Name:        info.Name,
			Columns:     columns,
			Comment:     info.Comment,
			RowCount:    statistic(info, "numRows"),
			DataSize:    statistic(info, "totalSize"),
			Indexes:     layout.keys.indexes,
			ForeignKeys: layout.keys.foreignKeys,
			SortingKeys: layout.sortingKeys,
			PartitionBy: layout.partitionBy,
			Clauses:     layout.clauses(),
		}, nil
	}
}

// statistic returns a number the service keeps of a table, which its listing
// states: 0 for a table without statistics. The service brings them up to date
// some seconds after a write, and ANALYZE TABLE does at once.
func statistic(info *catalogapi.TableInfo, name string) int64 {
	number, err := strconv.ParseInt(info.Properties["spark.sql.statistics."+name], 10, 64)
	if err != nil {
		return 0
	}
	return number
}

// layoutOf returns what the listings state of an object that only Databricks
// does, and adds to a table's columns what its statement needs of them.
func (l *listedCatalog) layoutOf(info *catalogapi.TableInfo, columns []*metadatapb.ColumnMetadata) (*objectLayout, error) {
	var columnsErr error
	// A view's columns take their types from its query.
	if info.TableType != catalogapi.TableTypeView && info.TableType != catalogapi.TableTypeMetricView {
		sorted := sortedColumns(info.Columns)
		for i := range sorted {
			columnsErr = errors.Join(columnsErr, stateColumn(columns[i], &sorted[i], sorted))
		}
	}
	keys, err := l.keysOf(info)
	if err != nil {
		return nil, err
	}
	layout, err := listedLayout(info, keys)
	return layout, cmp.Or(err, columnsErr)
}

// isMaterialized reports whether an object is a table the service keeps filled
// from a query.
func isMaterialized(info *catalogapi.TableInfo) bool {
	return info.TableType == catalogapi.TableTypeMaterializedView || info.TableType == catalogapi.TableTypeStreamingTable
}

// isKept reports whether a sync keeps the tables of a type.
func isKept(tableType catalogapi.TableType) bool {
	switch tableType {
	case catalogapi.TableTypeManaged, catalogapi.TableTypeManagedShallowClone,
		catalogapi.TableTypeExternal, catalogapi.TableTypeExternalShallowClone,
		catalogapi.TableTypeView, catalogapi.TableTypeMetricView,
		catalogapi.TableTypeMaterializedView, catalogapi.TableTypeStreamingTable:
		return true
	default:
		return false
	}
}

// constraintsPerStatement is how many tables one statement reads the
// constraints of. The service takes some 40 ms for each.
const constraintsPerStatement = 200

// listedCatalog is what a sync knows of a whole catalog when it reads one of its
// objects.
type listedCatalog struct {
	// keys are the keys of the tables that have any, by table. A table
	// whose keys could not be read has none here.
	keys map[string]*tableKeys
	// schemas are the schemas that have an object of a name, and routineSchemas
	// the ones that have a function or procedure of one.
	schemas, routineSchemas map[string][]string
	// parameters are the routines' own, by routine.
	parameters map[string]*parameterList
	// builtins are the names a call alone reaches before a schema's functions.
	builtins map[string]bool
}

func tableKey(schema, name string) string { return strings.ToLower(schema + "." + name) }

// readConstraints reads the primary and foreign keys of every table, which the
// listings leave out. information_schema names them in one statement, without
// RELY and TIMESERIES; SHOW TABLE EXTENDED states them whole, for many tables of
// a schema at a time.
func (d *Driver) readConstraints(ctx context.Context, tablesInfo []catalogapi.TableInfo) (*listedCatalog, error) {
	listed := &listedCatalog{keys: map[string]*tableKeys{}, schemas: map[string][]string{}, routineSchemas: map[string][]string{}}
	// Only Delta has them.
	hasTables := false
	for i := range tablesInfo {
		info := &tablesInfo[i]
		if !deparse.HasStatements(info.CatalogName, info.SchemaName) {
			continue
		}
		name := strings.ToLower(info.Name)
		listed.schemas[name] = append(listed.schemas[name], info.SchemaName)
		hasTables = hasTables || info.DataSourceFormat == catalogapi.DataSourceFormatDelta
	}
	if !hasTables {
		return listed, nil
	}
	result, err := d.queryStatement(ctx, "SELECT table_schema, table_name, constraint_name FROM "+deparse.QualifiedName(d.catalog, "information_schema", "table_constraints")+
		" WHERE constraint_type IN ('PRIMARY KEY', 'FOREIGN KEY') ORDER BY ALL")
	if err != nil {
		return nil, fmt.Errorf("failed to list constraints: %w", err)
	}
	// The names of each table's constraints, and its tables by schema.
	names, bySchema := map[string][]string{}, map[string][]string{}
	for _, row := range result.Rows {
		schema, table := row[0].String, row[1].String
		key := tableKey(schema, table)
		if names[key] == nil {
			bySchema[schema] = append(bySchema[schema], table)
			listed.keys[key] = nil
		}
		names[key] = append(names[key], row[2].String)
	}
	var statements []string
	for _, schema := range slices.Sorted(maps.Keys(bySchema)) {
		for tables := range slices.Chunk(bySchema[schema], constraintsPerStatement) {
			statements = append(statements, "SHOW TABLE EXTENDED IN "+deparse.QualifiedName(d.catalog, schema)+" LIKE "+deparse.QuoteString(strings.Join(tables, "|")))
		}
	}
	answers := make([]*driver.Result, len(statements))
	if err := driver.ForEach(ctx, len(statements), d.parallel, func(ctx context.Context, i int) error {
		var err error
		answers[i], err = d.queryStatement(ctx, statements[i])
		return err
	}); err != nil {
		return nil, fmt.Errorf("failed to read constraints: %w", err)
	}
	for _, answer := range answers {
		for _, row := range answer.Rows {
			if len(row) != 4 {
				return nil, fmt.Errorf("invalid SHOW TABLE EXTENDED result: %d columns", len(row))
			}
			// A name with a wildcard matches other tables too.
			if key := tableKey(row[0].String, row[1].String); names[key] != nil {
				listed.keys[key] = parseConstraints(row[3].String, names[key])
			}
		}
	}
	return listed, nil
}

// keysOf returns the keys of a table. One known to have keys that were
// not read is asked of the server, so that none is lost.
func (l *listedCatalog) keysOf(info *catalogapi.TableInfo) (tableKeys, error) {
	keys, ok := l.keys[tableKey(info.SchemaName, info.Name)]
	switch {
	case !ok:
		return tableKeys{}, nil
	case keys == nil:
		return tableKeys{}, errNotListed
	default:
		keys.setReferences(info)
		return *keys, nil
	}
}

// resolver returns how the names in a view's query resolve. A view's record
// names the catalog and schema of the session that wrote it. A materialized
// view's does not, nor does a streaming table's: their record names the schema
// default whichever it was, so a name alone is completed only where one schema
// of the catalog has an object of that name.
func (l *listedCatalog) resolver(info *catalogapi.TableInfo) resolver {
	catalog, schema := info.Properties["view.catalogAndNamespace.part.0"], info.Properties["view.catalogAndNamespace.part.1"]
	materialized := isMaterialized(info)
	if materialized {
		catalog = info.CatalogName
	}
	return func(parts []string, kind parser.NameKind) []string {
		if kind != parser.NameTable {
			return l.routineName(info.CatalogName, catalog, schema, materialized, kind, parts)
		}
		if catalog == "" {
			return nil
		}
		if len(parts) == 2 {
			return []string{catalog, parts[0], parts[1]}
		}
		if materialized {
			schemas := l.schemas[strings.ToLower(parts[0])]
			if len(schemas) != 1 {
				return nil
			}
			return []string{catalog, schemas[0], parts[0]}
		}
		if schema == "" {
			return nil
		}
		return []string{catalog, schema, parts[0]}
	}
}

// parseConstraints reads the constraints out of what SHOW TABLE EXTENDED states
// of a table, on a line such as
//
//	Table Constraints: [(a_pk,PRIMARY KEY (`id`) RELY), (a_fk,FOREIGN KEY ...)]
//
// names are the constraints' own, which are not quoted there and may hold a
// comma. It returns none unless it read each of them.
func parseConstraints(information string, names []string) *tableKeys {
	const label = "\nTable Constraints: ["
	// The last: a comment comes before it and may hold such a line.
	start := strings.LastIndex(information, label)
	if start < 0 {
		return nil
	}
	rest := information[start+len(label):]
	keys := &tableKeys{}
	for range names {
		rest = strings.TrimLeft(rest, ", ")
		name := ""
		for _, candidate := range names {
			if strings.HasPrefix(rest, "("+candidate+",") && len(candidate) > len(name) {
				name = candidate
			}
		}
		if name == "" {
			return nil
		}
		text := rest[len(name)+2:]
		end := closingParenthesis(text)
		if end < 0 {
			return nil
		}
		if err := readKey(name, text[:end], keys); err != nil {
			return nil
		}
		rest = text[end+1:]
	}
	if !strings.HasPrefix(rest, "]") {
		return nil
	}
	return keys
}

// closingParenthesis returns the index of the parenthesis that closes the one
// before text, skipping quoted names, or -1.
func closingParenthesis(text string) int {
	depth, quoted := 0, false
	for i := range len(text) {
		switch c := text[i]; {
		case c == '`':
			quoted = !quoted
		case quoted:
		case c == '(':
			depth++
		case c == ')':
			if depth == 0 {
				return i
			}
			depth--
		default:
		}
	}
	return -1
}

// showCreateTable asks the server for the statement that creates an object.
func (d *Driver) showCreateTable(ctx context.Context, info *catalogapi.TableInfo) (string, error) {
	name := deparse.QualifiedName(info.CatalogName, info.SchemaName, info.Name)
	result, err := d.queryStatement(ctx, "SHOW CREATE TABLE "+name)
	if err != nil {
		return "", fmt.Errorf("failed to read the statement of %s: %w", name, err)
	}
	if len(result.Rows) != 1 || len(result.Rows[0]) != 1 {
		return "", fmt.Errorf("invalid SHOW CREATE TABLE result for %s: expected one row with one value", name)
	}
	stmt := strings.TrimSpace(result.Rows[0][0].String)
	if stmt == "" {
		return "", fmt.Errorf("invalid SHOW CREATE TABLE result for %s: no statement", name)
	}
	return stmt, nil
}

// metricViewReads returns the full names a metric view reads: its source, which
// the listing states, and its joins', which only its YAML does.
func metricViewReads(info *catalogapi.TableInfo) []string {
	catalog, schema := info.Properties["view.catalogAndNamespace.part.0"], info.Properties["view.catalogAndNamespace.part.1"]
	resolve := func(parts []string, _ parser.NameKind) []string {
		return slices.Concat([]string{catalog, schema}[:3-len(parts)], parts)
	}
	var reads []string
	for _, source := range append(metricViewSources(info.ViewDefinition), info.Properties["metric_view.from.name"], info.Properties["metric_view.from.sql"]) {
		if source == "" {
			continue
		}
		_, read := dbxanalysis.QualifyReads(source, resolve)
		if len(read) == 0 {
			_, read = dbxanalysis.QualifyReads("SELECT * FROM "+source, resolve)
		}
		reads = append(reads, read...)
	}
	return reads
}

const (
	yamlSourceKey = `(?:source|"source"|'source')[ \t]*:[ \t]+`
	yamlQuoted    = `"(?:[^"\\]|\\.)*"|'(?:[^']|'')*'`
)

// A source in the YAML of a metric view, on a line of its own or in a flow
// mapping, {name: n, source: t}.
var (
	yamlBlockSource = regexp.MustCompile(`^([ \t]*(?:-[ \t]+)*)` + yamlSourceKey + `(` + yamlQuoted + `|.*)`)
	yamlFlowSource  = regexp.MustCompile(`[{,][ \t]*` + yamlSourceKey + `(` + yamlQuoted + `|[^,}\]]*)`)
	yamlComment     = regexp.MustCompile(`(?:^|[ \t])#.*`)
)

// metricViewSources returns what each source in the YAML of a metric view is: a
// name or a query. It reads no more YAML than that takes, since only the order of
// a dump rests on it.
func metricViewSources(yaml string) []string {
	var sources []string
	lines := strings.Split(strings.ReplaceAll(yaml, "\r\n", "\n"), "\n")
	for i, line := range lines {
		for _, match := range yamlFlowSource.FindAllStringSubmatch(line, -1) {
			sources = append(sources, yamlText(match[1]))
		}
		match := yamlBlockSource.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		value := match[2]
		if !strings.HasPrefix(value, `"`) && !strings.HasPrefix(value, "'") {
			// The lines indented under the key are the value's too.
			value = yamlComment.ReplaceAllString(value, "")
			isBlock := strings.HasPrefix(value, "|") || strings.HasPrefix(value, ">")
			if isBlock {
				value = ""
			}
			for _, next := range lines[i+1:] {
				text := strings.TrimLeft(next, " \t")
				if text != "" && len(next)-len(text) <= len(match[1]) {
					break
				}
				if !isBlock {
					text = yamlComment.ReplaceAllString(text, "")
				}
				value += "\n" + text
			}
		}
		sources = append(sources, yamlText(value))
	}
	return sources
}

func yamlText(value string) string {
	value = strings.TrimSpace(value)
	switch {
	case len(value) > 1 && value[0] == '"' && value[len(value)-1] == '"':
		return strings.NewReplacer(`\"`, `"`, `\\`, `\`, `\n`, "\n").Replace(value[1 : len(value)-1])
	case len(value) > 1 && value[0] == '\'' && value[len(value)-1] == '\'':
		return strings.ReplaceAll(value[1:len(value)-1], "''", "'")
	default:
		return value
	}
}

// convertToDependencyColumns keeps the full names that are in a catalog, in name
// order. Unity Catalog stores a name in lower case and allows no dot in one.
func convertToDependencyColumns(catalog string, names []string) []*metadatapb.DependencyColumn {
	for i, name := range names {
		names[i] = strings.ToLower(name)
	}
	slices.Sort(names)
	var reads []*metadatapb.DependencyColumn
	for _, name := range slices.Compact(names) {
		parts := strings.Split(name, ".")
		if len(parts) != 3 || parts[0] != strings.ToLower(catalog) {
			continue
		}
		reads = append(reads, &metadatapb.DependencyColumn{Schema: parts[1], Table: parts[2]})
	}
	return reads
}

// appendObjects adds objects to the lists of a schema that hold their kinds.
func appendObjects(schema *metadatapb.SchemaMetadata, objects []proto.Message) {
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
		case *metadatapb.FunctionMetadata:
			schema.Functions = append(schema.Functions, object)
		case *metadatapb.ProcedureMetadata:
			schema.Procedures = append(schema.Procedures, object)
		default:
		}
	}
}

// convertToColumnMetadata reads a table's columns in position order.
func convertToColumnMetadata(columnInfo []catalogapi.ColumnInfo) []*metadatapb.ColumnMetadata {
	columns := make([]*metadatapb.ColumnMetadata, 0, len(columnInfo))
	for _, col := range sortedColumns(columnInfo) {
		columns = append(columns, &metadatapb.ColumnMetadata{
			Name:     col.Name,
			Position: int32(col.Position),
			Nullable: col.Nullable,
			Type:     columnType(&col),
			Default:  columnDefault(&col),
			Comment:  col.Comment,
		})
	}
	return columns
}

func sortedColumns(columns []catalogapi.ColumnInfo) []catalogapi.ColumnInfo {
	return slices.SortedStableFunc(slices.Values(columns), func(a, b catalogapi.ColumnInfo) int {
		return cmp.Or(cmp.Compare(a.Position, b.Position), cmp.Compare(a.Name, b.Name))
	})
}

// columnType writes a column's type as SQL, such as DECIMAL(12,2). The API's own
// name for it, DECIMAL, is what remains of a type this package does not know.
func columnType(column *catalogapi.ColumnInfo) string {
	field, err := parseField(column.Name, column.TypeJson)
	if err != nil {
		return string(column.TypeName)
	}
	text, err := field.typeText(false)
	if err != nil {
		return string(column.TypeName)
	}
	return text
}

func columnDefault(column *catalogapi.ColumnInfo) string {
	field, err := parseField(column.Name, column.TypeJson)
	if err != nil {
		return ""
	}
	return field.Metadata.Default
}

// versionFromResult reads the release out of SELECT VERSION(). Databricks
// answers two words, the SQL release and its build, and Bytebase kept the
// first.
func versionFromResult(result *driver.Result) (string, error) {
	if result == nil || len(result.Rows) != 1 || len(result.Rows[0]) != 1 {
		return "", fmt.Errorf("invalid version result: expected one row with one value")
	}
	value := result.Rows[0][0]
	if value.Kind != driver.String {
		return "", fmt.Errorf("invalid version result: kind %s", value.Kind)
	}
	fields := strings.Fields(value.String)
	if len(fields) == 0 {
		return "", fmt.Errorf("invalid version result %q", value.String)
	}
	return fields[0], nil
}
