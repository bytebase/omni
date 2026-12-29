package driver

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"
	"google.golang.org/protobuf/proto"

	dbxanalysis "github.com/bytebase/omni/databricks/analysis"
	"github.com/bytebase/omni/databricks/deparse"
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

// SyncDatabase reads the catalog the driver was opened on. An empty catalog
// answers nothing, as Bytebase's sync did.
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

	tablesInfo := slices.Concat(tables...)
	objects := make([]proto.Message, len(tablesInfo))
	if err := driver.ForEach(ctx, len(tablesInfo), d.parallel, func(ctx context.Context, i int) error {
		var err error
		objects[i], err = d.readObject(ctx, &tablesInfo[i])
		return err
	}); err != nil {
		return nil, err
	}
	for i, schema := range schemas {
		appendObjects(schema, objects[:len(tables[i])])
		objects = objects[len(tables[i]):]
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

// readObject reads one object of a listing: what the listing states of it, the
// statement that creates it, and what a view reads. An object of a type a sync
// does not keep, such as a streaming table, is nil. The objects Databricks owns
// have no statement: nothing dumps them.
func (d *Driver) readObject(ctx context.Context, info *catalogapi.TableInfo) (proto.Message, error) {
	switch info.TableType {
	case catalogapi.TableTypeManaged, catalogapi.TableTypeExternal, catalogapi.TableTypeView, catalogapi.TableTypeMaterializedView:
	default:
		return nil, nil
	}
	var stmt string
	var reads []*metadatapb.DependencyColumn
	if deparse.HasStatements(info.CatalogName, info.SchemaName) {
		var err error
		if stmt, err = d.showCreateTable(ctx, info); err != nil {
			return nil, err
		}
		switch info.TableType {
		case catalogapi.TableTypeView:
			if stmt, reads, err = d.completeView(ctx, info, stmt); err != nil {
				return nil, err
			}
		case catalogapi.TableTypeMaterializedView:
			// The service states the view's own storage as what it reads.
			reads = convertToDependencyColumns(info.CatalogName, queryReads(info))
		default:
		}
	}
	switch info.TableType {
	case catalogapi.TableTypeView:
		return &metadatapb.ViewMetadata{
			Name:              info.Name,
			Definition:        cmp.Or(stmt, info.ViewDefinition),
			Comment:           info.Comment,
			Columns:           convertToColumnMetadata(info.Columns),
			DependencyColumns: reads,
		}, nil
	case catalogapi.TableTypeMaterializedView:
		return &metadatapb.MaterializedViewMetadata{
			Name:              info.Name,
			Definition:        cmp.Or(stmt, info.ViewDefinition),
			Comment:           info.Comment,
			DependencyColumns: reads,
		}, nil
	case catalogapi.TableTypeExternal:
		return &metadatapb.ExternalTableMetadata{Name: info.Name, CreateOptions: stmt}, nil
	default:
		return &metadatapb.TableMetadata{
			Name:          info.Name,
			Columns:       convertToColumnMetadata(info.Columns),
			Comment:       info.Comment,
			CreateOptions: stmt,
		}, nil
	}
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

// completeView qualifies the names in a view's statement, which the server
// states as schema.view and with the query as it was written, and returns what
// the view reads. Both are in the view's own record and not in a listing.
func (d *Driver) completeView(ctx context.Context, view *catalogapi.TableInfo, stmt string) (string, []*metadatapb.DependencyColumn, error) {
	name := view.CatalogName + "." + view.SchemaName + "." + view.Name
	info, err := d.client.Tables.GetByFullName(ctx, name)
	if err != nil {
		return "", nil, fmt.Errorf("failed to read view %s: %w", name, err)
	}
	var reads []string
	if info.ViewDependencies != nil {
		for _, dependency := range info.ViewDependencies.Dependencies {
			if dependency.Table != nil {
				reads = append(reads, dependency.Table.TableFullName)
			}
		}
	}
	stmt = dbxanalysis.QualifyViewDDL(stmt, deparse.QualifiedName(view.CatalogName, view.SchemaName, view.Name))
	// The catalog and schema of the session that wrote the query.
	catalog, schema := info.Properties["view.catalogAndNamespace.part.0"], info.Properties["view.catalogAndNamespace.part.1"]
	if catalog != "" && schema != "" {
		stmt = dbxanalysis.QualifyViewReads(stmt, catalog, schema, reads)
	}
	if len(reads) == 0 {
		reads = queryReads(view)
	}
	return stmt, convertToDependencyColumns(view.CatalogName, reads), nil
}

// queryReads returns the full names a view's query reads, or none when Spark's
// grammar does not hold the query. A name that states no schema is taken to be
// in the view's.
func queryReads(view *catalogapi.TableInfo) []string {
	dependencies, err := dbxanalysis.ExtractViewDependencies(view.ViewDefinition, view.CatalogName, view.SchemaName)
	if err != nil {
		return nil
	}
	var reads []string
	for _, dependency := range dependencies {
		reads = append(reads, dependency.FullName())
	}
	return reads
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
		default:
		}
	}
}

// convertToColumnMetadata reads a table's columns in position order.
func convertToColumnMetadata(columnInfo []catalogapi.ColumnInfo) []*metadatapb.ColumnMetadata {
	columns := make([]*metadatapb.ColumnMetadata, 0, len(columnInfo))
	for _, col := range columnInfo {
		columns = append(columns, &metadatapb.ColumnMetadata{
			Name:     col.Name,
			Position: int32(col.Position),
			Nullable: col.Nullable,
			Type:     string(col.TypeName),
			Comment:  col.Comment,
		})
	}
	sort.SliceStable(columns, func(i, j int) bool {
		if columns[i].Position != columns[j].Position {
			return columns[i].Position < columns[j].Position
		}
		return columns[i].Name < columns[j].Name
	})
	return columns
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
