package driver

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"

	dbxanalysis "github.com/bytebase/omni/databricks/analysis"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

const (
	schemaStmtFmt = "" +
		"--\n" +
		"-- %s structure for %s\n" +
		"--\n" +
		"%s;\n"
)

var (
	sysCatalog = "system"
	infoSchema = "information_schema"
	dftSchema  = "default"
)

// Dump writes every catalog's, schema's and object's DDL as the server states
// it. The metadata is not rendered and does not narrow the dump: omni has no
// databricks catalog that turns a synced schema back into Databricks DDL, so
// SHOW CREATE TABLE states a managed or external table, a view and a
// materialized view. The system catalog and each catalog's information_schema
// are left out, as Bytebase left them out.
func (d *Driver) Dump(ctx context.Context, writer io.Writer, _ *metadatapb.DatabaseSchemaMetadata) error {
	catalogMap, err := d.listCatalogTables(ctx, "")
	if err != nil {
		return err
	}

	catalogNames := make([]string, 0, len(catalogMap))
	for catalogName := range catalogMap {
		catalogNames = append(catalogNames, catalogName)
	}
	sort.Strings(catalogNames)

	for _, catalogName := range catalogNames {
		if catalogName == sysCatalog {
			continue
		}
		if _, err := fmt.Fprintf(writer, "CREATE CATALOG %s;\n", quoteBacktick(catalogName)); err != nil {
			return err
		}
	}

	for _, catalogName := range catalogNames {
		if catalogName == sysCatalog {
			continue
		}
		for _, schemaName := range sortedSchemas(catalogMap[catalogName]) {
			if schemaName == infoSchema || schemaName == dftSchema {
				continue
			}
			if _, err := fmt.Fprintf(writer, "CREATE SCHEMA %s.%s;\n", quoteBacktick(catalogName), quoteBacktick(schemaName)); err != nil {
				return err
			}
		}
	}

	// Base tables first, across every schema, so a view may name one in a
	// schema the dump has not reached yet.
	var tables []dumpObject
	for _, catalogName := range catalogNames {
		if catalogName == sysCatalog {
			continue
		}
		schemaMap := catalogMap[catalogName]
		for _, schemaName := range sortedSchemas(schemaMap) {
			for _, tblUnion := range sortedTables(schemaMap[schemaName]) {
				if tblUnion.typeName != catalogapi.TableTypeManaged && tblUnion.typeName != catalogapi.TableTypeExternal {
					continue
				}
				tables = append(tables, dumpObject{catalog: catalogName, schema: schemaName, name: tblUnion.name, kind: tblUnion.typeName})
			}
		}
	}
	if err := d.dumpDDL(ctx, writer, tables); err != nil {
		return err
	}

	// Views and materialized views after the objects they may read, in
	// dependency order across schemas.
	var objectViews []dumpObject
	var definitions []string
	for _, catalogName := range catalogNames {
		if catalogName == sysCatalog {
			continue
		}
		schemaMap := catalogMap[catalogName]
		for _, schemaName := range sortedSchemas(schemaMap) {
			if schemaName == infoSchema {
				continue
			}
			for _, tblUnion := range sortedTables(schemaMap[schemaName]) {
				if tblUnion.typeName != catalogapi.TableTypeView && tblUnion.typeName != catalogapi.TableTypeMaterializedView {
					continue
				}
				objectViews = append(objectViews, dumpObject{catalog: catalogName, schema: schemaName, name: tblUnion.name, kind: tblUnion.typeName})
				var viewDef string
				if tblUnion.view != nil {
					viewDef = tblUnion.view.Definition
				} else if tblUnion.materialView != nil {
					viewDef = tblUnion.materialView.Definition
				}
				definitions = append(definitions, viewDef)
			}
		}
	}

	reads := make([][]string, len(objectViews))
	if err := driver.ForEach(ctx, len(objectViews), d.parallel, func(ctx context.Context, i int) error {
		var err error
		reads[i], err = d.viewReads(ctx, objectViews[i], definitions[i])
		return err
	}); err != nil {
		return err
	}
	dependencies := map[string][]string{}
	for i, object := range objectViews {
		dependencies[object.key()] = reads[i]
	}
	return d.dumpDDL(ctx, writer, orderViewObjects(objectViews, dependencies))
}

// viewReads returns the full names of what a view reads, as the service states
// them, or as its definition does when the service states none. ListTables does
// not state a view's dependencies, so the object itself is read.
func (d *Driver) viewReads(ctx context.Context, view dumpObject, definition string) ([]string, error) {
	info, err := d.client.Tables.GetByFullName(ctx, view.key())
	if err != nil {
		return nil, fmt.Errorf("failed to read dependencies of %q: %w", view.key(), err)
	}
	var reads []string
	if info.ViewDependencies != nil {
		for _, dependency := range info.ViewDependencies.Dependencies {
			if dependency.Table != nil {
				reads = append(reads, dependency.Table.TableFullName)
			}
		}
	}
	if len(reads) == 0 && definition != "" {
		if extracted, err := dbxanalysis.ExtractViewDependencies(definition, view.catalog, view.schema); err == nil {
			for _, dependency := range extracted {
				reads = append(reads, dependency.FullName())
			}
		}
	}
	return reads, nil
}

// dumpDDL writes the server's own DDL of each object, in the order given.
func (d *Driver) dumpDDL(ctx context.Context, writer io.Writer, objects []dumpObject) error {
	names, ddls := make([]string, len(objects)), make([]string, len(objects))
	if err := driver.ForEach(ctx, len(objects), d.parallel, func(ctx context.Context, i int) error {
		var err error
		if names[i], err = getQualifiedTblName(objects[i].catalog, objects[i].schema, objects[i].name); err != nil {
			return err
		}
		ddls[i], err = d.showCreateTable(ctx, names[i])
		return err
	}); err != nil {
		return err
	}
	for i, object := range objects {
		label, ddl := "MANAGED TABLE", ddls[i]
		switch object.kind {
		case catalogapi.TableTypeExternal:
			label = "EXTERNAL TABLE"
		case catalogapi.TableTypeMaterializedView:
			label = "MATERIALIZED VIEW"
		case catalogapi.TableTypeView:
			label = "VIEW"
			ddl = qualifyViewDDL(ddl, names[i])
		default:
		}
		if _, err := fmt.Fprintf(writer, schemaStmtFmt, label, names[i], ddl); err != nil {
			return err
		}
	}
	return nil
}

// dumpObject is one table, view or materialized view in the order the dump writes it.
type dumpObject struct {
	catalog, schema, name string
	kind                  catalogapi.TableType
}

func (o dumpObject) key() string { return o.catalog + "." + o.schema + "." + o.name }

func sortedSchemas(schemaMap databricksSchemaMap) []string {
	names := make([]string, 0, len(schemaMap))
	for name := range schemaMap {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func sortedTables(tables []*tableUnion) []*tableUnion {
	out := append([]*tableUnion(nil), tables...)
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

// orderViewObjects puts a view after every view it reads. The service states a
// view's dependencies by full table name; a dependency on a base table is
// already created and does not affect the order. Lookups normalize identifiers
// to lowercase to match Databricks' case-insensitive identifier semantics.
func orderViewObjects(objects []dumpObject, dependencies map[string][]string) []dumpObject {
	byKey := make(map[string]dumpObject, len(objects))
	indegree := make(map[string]int, len(objects))
	children := map[string][]string{}
	for _, object := range objects {
		key := strings.ToLower(object.key())
		byKey[key] = object
		indegree[key] = 0
	}
	for rawKey, list := range dependencies {
		key := strings.ToLower(rawKey)
		if _, ok := byKey[key]; !ok {
			continue
		}
		seen := map[string]bool{}
		for _, rawDep := range list {
			dependency := strings.ToLower(rawDep)
			if dependency == key || seen[dependency] {
				continue
			}
			if _, ok := byKey[dependency]; !ok {
				continue
			}
			seen[dependency] = true
			children[dependency] = append(children[dependency], key)
			indegree[key]++
		}
	}
	for key := range children {
		sort.Strings(children[key])
	}

	ready := make([]string, 0, len(objects))
	for key, degree := range indegree {
		if degree == 0 {
			ready = append(ready, key)
		}
	}
	sort.Strings(ready)

	ordered := make([]dumpObject, 0, len(objects))
	for len(ready) > 0 {
		key := ready[0]
		ready = ready[1:]
		ordered = append(ordered, byKey[key])
		for _, child := range children[key] {
			indegree[child]--
			if indegree[child] == 0 {
				ready = append(ready, child)
			}
		}
		sort.Strings(ready)
	}
	if len(ordered) != len(objects) {
		// The service should not state a cycle. Keep the rest in name order
		// rather than dropping it.
		remaining := make([]string, 0, len(objects)-len(ordered))
		for key := range byKey {
			if indegree[key] > 0 {
				remaining = append(remaining, key)
			}
		}
		sort.Strings(remaining)
		for _, key := range remaining {
			ordered = append(ordered, byKey[key])
		}
	}
	return ordered
}

// qualifyViewDDL replaces a view statement's target with the catalog-qualified
// name. The workspace states a view as CREATE VIEW schema.view, which would
// create it in another catalog when the dump is replayed elsewhere.
func qualifyViewDDL(ddl, qualifiedName string) string {
	return dbxanalysis.QualifyViewDDL(ddl, qualifiedName)
}

// showCreateTable asks the server for one object's own DDL.
func (d *Driver) showCreateTable(ctx context.Context, qualifiedTblName string) (string, error) {
	result, err := d.queryStatement(ctx, fmt.Sprintf("SHOW CREATE TABLE %s", qualifiedTblName))
	if err != nil {
		return "", err
	}
	if result == nil || len(result.Rows) != 1 || len(result.Rows[0]) != 1 {
		return "", fmt.Errorf("invalid ddl format")
	}
	return result.Rows[0][0].String, nil
}
