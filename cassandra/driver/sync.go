package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	gocql "github.com/apache/cassandra-gocql-driver/v2"

	"github.com/bytebase/omni/cassandra/deparse"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// versionStatement is the query that answers a cluster's release version, used
// by Ping and by SyncInstance.
const versionStatement = "SELECT release_version FROM system.local"

// getVersion returns the release version the cluster reports.
func (d *Driver) getVersion(ctx context.Context) (string, error) {
	c, err := d.conn()
	if err != nil {
		return "", err
	}
	columns, rows, _, err := c.Query(ctx, versionStatement, 0, nil)
	if err != nil {
		return "", fmt.Errorf("failed to query: %w", err)
	}
	if len(columns) == 0 || len(rows) == 0 || len(rows[0].Values) == 0 {
		return "", fmt.Errorf("failed to query: %s answered no version", versionStatement)
	}
	version, ok := rows[0].Values[0].(*string)
	if !ok || version == nil {
		return "", fmt.Errorf("failed to query: %s answered a version that is not a string", versionStatement)
	}
	return *version, nil
}

// https://docs.datastax.com/en/cql/hcd/reference/system-virtual-tables/system-keyspace-tables.html
func isSystemDatabase(database string) bool {
	switch database {
	case
		"HiveMetaStore",
		"dse_analytics",
		"dse_insights",
		"dse_insights_local",
		"dse_leases",
		"dse_perf",
		"dse_security",
		"dse_system",
		"dse_system_local",
		"dsefs",
		"solr_admin",
		"system_traces",
		"system_auth",
		"system_distributed",
		"system_schema",
		"system":
		return true
	default:
		return false
	}
}

// SyncInstance reads the server version and its user keyspaces, without their
// tables. Cassandra has no roles this driver reads, so Instance.Roles is empty.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	version, err := d.getVersion(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get version: %w", err)
	}
	databases, err := d.getDatabases(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get databases: %w", err)
	}

	var filteredDatabases []*metadatapb.DatabaseSchemaMetadata
	for _, database := range databases {
		if isSystemDatabase(database.Name) {
			continue
		}
		filteredDatabases = append(filteredDatabases, database)
	}

	return &driver.Instance{
		Version:   version,
		Databases: filteredDatabases,
	}, nil
}

type primaryKey struct {
	name            string
	clusteringOrder string
	kind            string
	position        int
}

type columnOrderInfo struct {
	column   *metadatapb.ColumnMetadata
	kind     string // "partition_key", "clustering", "static", or "regular"
	position int    // Position within partition/clustering keys
}

// SyncDatabase reads the full schema of Config.Database: its tables with their
// columns in the order Cassandra reads them, the primary key and any secondary
// indexes. A keyspace the server no longer has is driver.ErrNotFound: the
// driver asks the catalog whether the keyspace exists before reading it, so a
// keyspace dropped after the driver opened is reported as gone rather than as
// an empty schema. A driver opened on a keyspace the server never had fails
// earlier, when gocql builds the session.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	c, err := d.conn()
	if err != nil {
		return nil, err
	}
	exists, err := d.keyspaceExists(ctx, c)
	if err != nil {
		if isMissingKeyspace(err) {
			return nil, fmt.Errorf("%w: keyspace %s does not exist", driver.ErrNotFound, d.config.Database)
		}
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("%w: keyspace %s does not exist", driver.ErrNotFound, d.config.Database)
	}
	schemaMetadata := &metadatapb.SchemaMetadata{
		Name: "",
	}

	tablePKMap := map[string][]primaryKey{}
	columnOrderMap := map[string][]columnOrderInfo{}
	_, columnRows, _, err := c.Query(ctx, fmt.Sprintf(`
		SELECT
			table_name,
			column_name,
			kind,
			position,
			clustering_order,
			type
		FROM system_schema.columns
		WHERE keyspace_name = %s
	`, sqlLiteral(d.config.Database)), 0, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to scan column: %w", err)
	}
	for _, row := range columnRows {
		if len(row.Values) != 6 {
			return nil, fmt.Errorf("failed to scan column: want 6 values, got %d", len(row.Values))
		}
		tableName := stringValue(row.Values[0])
		columnName := stringValue(row.Values[1])
		kind := stringValue(row.Values[2])
		position := intValue(row.Values[3])
		clusteringOrder := stringValue(row.Values[4])
		columnType := stringValue(row.Values[5])
		column := &metadatapb.ColumnMetadata{Name: columnName, Type: columnType, Nullable: true}
		columnOrderMap[tableName] = append(columnOrderMap[tableName], columnOrderInfo{
			column:   column,
			kind:     kind,
			position: position,
		})
		if kind == "static" {
			column.Clauses = []string{"STATIC"}
		}
		// A static column is not a key column: only the partition and
		// clustering keys take part in the primary key's expressions and
		// descending flags.
		if kind == "partition_key" || kind == "clustering" {
			tablePKMap[tableName] = append(tablePKMap[tableName], primaryKey{
				name:            columnName,
				kind:            kind,
				clusteringOrder: clusteringOrder,
				position:        position,
			})
		}
	}

	// Sort columns to match Cassandra's SELECT * order: the partition key
	// columns by position, the clustering columns by position, then the static
	// columns and last the regular columns, each by name. A masking policy is
	// applied by position, so this order is what keeps it on its column.
	kindRank := func(kind string) int {
		switch kind {
		case "partition_key":
			return 0
		case "clustering":
			return 1
		case "static":
			return 2
		}
		return 3
	}
	for _, columns := range columnOrderMap {
		slices.SortFunc(columns, func(a, b columnOrderInfo) int {
			if ra, rb := kindRank(a.kind), kindRank(b.kind); ra != rb {
				return ra - rb
			}
			if a.kind == "partition_key" || a.kind == "clustering" {
				return a.position - b.position
			}
			return strings.Compare(a.column.Name, b.column.Name)
		})
	}

	indexMap := map[string][]*metadatapb.IndexMetadata{}
	_, indexRows, _, err := c.Query(ctx, fmt.Sprintf(`
		SELECT
			table_name,
			index_name,
			kind,
			toJson(options)
		FROM system_schema.indexes
		WHERE keyspace_name = %s
		ORDER BY table_name, index_name
	`, sqlLiteral(d.config.Database)), 0, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to scan index: %w", err)
	}
	for _, row := range indexRows {
		if len(row.Values) != 4 {
			return nil, fmt.Errorf("failed to scan index: want 4 values, got %d", len(row.Values))
		}
		tableName := stringValue(row.Values[0])
		indexName := stringValue(row.Values[1])
		kind := stringValue(row.Values[2])
		// The options hold the column, or the expression on it such as
		// values(tags), as target, and class_name and what the class takes for a
		// custom index.
		var options map[string]string
		if err := json.Unmarshal([]byte(stringValue(row.Values[3])), &options); err != nil {
			return nil, fmt.Errorf("failed to read the options of index %s: %w", indexName, err)
		}
		index := &metadatapb.IndexMetadata{Name: indexName, Visible: true, Type: kind}
		if target, ok := options["target"]; ok {
			index.Expressions = []string{target}
			delete(options, "target")
		}
		for _, name := range slices.Sorted(maps.Keys(options)) {
			index.Options = append(index.Options, name+"="+options[name])
		}
		indexMap[tableName] = append(indexMap[tableName], index)
	}

	tableRows, err := d.readJSON(ctx, c, "tables")
	if err != nil {
		return nil, err
	}
	for _, row := range tableRows {
		name := row.text("table_name")
		table := &metadatapb.TableMetadata{
			Name:    name,
			Comment: row.text("comment"),
			Clauses: row.properties(),
			Indexes: append([]*metadatapb.IndexMetadata{primaryKeyOf(tablePKMap[name])}, indexMap[name]...),
		}
		for _, colInfo := range columnOrderMap[name] {
			table.Columns = append(table.Columns, colInfo.column)
		}
		schemaMetadata.Tables = append(schemaMetadata.Tables, table)
	}

	// A materialized view is listed in system_schema.views, never in
	// system_schema.tables, and its columns are in system_schema.columns under
	// its own name. It can only select columns of its base table, under their
	// own names, so each of its columns depends on the base-table column of
	// the same name: what a query of the view reads.
	viewRows, err := d.readJSON(ctx, c, "views")
	if err != nil {
		return nil, err
	}
	for _, row := range viewRows {
		name, baseTable := row.text("view_name"), row.text("base_table_name")
		// Cassandra refuses a default_time_to_live on a view, and states a 0.
		delete(row, "default_time_to_live")
		view := &metadatapb.MaterializedViewMetadata{
			Name:    name,
			Comment: row.text("comment"),
			Clauses: row.properties(),
			Indexes: []*metadatapb.IndexMetadata{primaryKeyOf(tablePKMap[name])},
		}
		var columns []string
		for _, colInfo := range columnOrderMap[name] {
			columns = append(columns, deparse.QuoteIdentifier(colInfo.column.Name))
			view.Columns = append(view.Columns, colInfo.column)
			view.DependencyColumns = append(view.DependencyColumns, &metadatapb.DependencyColumn{
				Table:  baseTable,
				Column: colInfo.column.Name,
			})
		}
		if row["include_all_columns"] == true {
			columns = []string{"*"}
		}
		view.Definition = fmt.Sprintf("SELECT %s FROM %s WHERE %s", strings.Join(columns, ", "), deparse.QuoteIdentifier(baseTable), row.text("where_clause"))
		schemaMetadata.MaterializedViews = append(schemaMetadata.MaterializedViews, view)
	}

	typeRows, err := d.readJSON(ctx, c, "types")
	if err != nil {
		return nil, err
	}
	for _, row := range typeRows {
		composite := &metadatapb.CompositeTypeMetadata{Name: row.text("type_name")}
		types := row.texts("field_types")
		for i, name := range row.texts("field_names") {
			composite.Attributes = append(composite.Attributes, &metadatapb.CompositeTypeAttribute{Name: name, Type: types[i]})
		}
		schemaMetadata.CompositeTypes = append(schemaMetadata.CompositeTypes, composite)
	}

	// An aggregate comes after the functions it calls.
	functionRows, err := d.readJSON(ctx, c, "functions")
	if err != nil {
		return nil, err
	}
	for _, row := range functionRows {
		schemaMetadata.Functions = append(schemaMetadata.Functions, functionOf(row))
	}
	aggregateRows, err := d.readJSON(ctx, c, "aggregates")
	if err != nil {
		return nil, err
	}
	for _, row := range aggregateRows {
		schemaMetadata.Functions = append(schemaMetadata.Functions, aggregateOf(row))
	}

	return &metadatapb.DatabaseSchemaMetadata{
		Name:    d.config.Database,
		Schemas: []*metadatapb.SchemaMetadata{schemaMetadata},
	}, nil
}

// isMissingKeyspace reports whether the server answered that the session's
// keyspace does not exist. A session outlives its keyspace: gocql refuses a
// query with either no keyspaces or a message naming the one that is gone.
func isMissingKeyspace(err error) bool {
	var requestErr gocql.RequestError
	if !errors.As(err, &requestErr) {
		return false
	}
	message := requestErr.Message()
	return strings.Contains(message, "does not exist") || strings.Contains(message, "Keyspace")
}

// keyspaceExists reports whether the server has the driver's keyspace, so a
// dropped keyspace is reported as gone rather than as an empty schema.
func (d *Driver) keyspaceExists(ctx context.Context, c client) (bool, error) {
	_, rows, _, err := c.Query(ctx, fmt.Sprintf(
		"SELECT keyspace_name FROM system_schema.keyspaces WHERE keyspace_name = %s", sqlLiteral(d.config.Database)), 0, nil)
	if err != nil {
		return false, fmt.Errorf("failed to query keyspace: %w", err)
	}
	return len(rows) > 0, nil
}

// getDatabases reads the cluster's keyspace names, system ones included;
// SyncInstance filters them.
func (d *Driver) getDatabases(ctx context.Context) ([]*metadatapb.DatabaseSchemaMetadata, error) {
	c, err := d.conn()
	if err != nil {
		return nil, err
	}
	columns, rows, _, err := c.Query(ctx, "SELECT keyspace_name FROM system_schema.keyspaces", 0, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to scan: %w", err)
	}
	if len(columns) != 1 {
		return nil, fmt.Errorf("failed to scan: want 1 column, got %d", len(columns))
	}
	databases := make([]*metadatapb.DatabaseSchemaMetadata, 0, len(rows))
	for _, row := range rows {
		databases = append(databases, &metadatapb.DatabaseSchemaMetadata{Name: stringValue(row.Values[0])})
	}
	return databases, nil
}

// sqlLiteral writes a value as a CQL string literal, so the sync queries name
// the keyspace in their own text rather than in a bound parameter.
func sqlLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

// stringValue reads a text cell the way the sync queries hand it back.
func stringValue(v any) string {
	if s, ok := v.(*string); ok && s != nil {
		return *s
	}
	return fmt.Sprintf("%v", v)
}

// intValue reads an integer cell the way the sync queries hand it back.
func intValue(v any) int {
	switch v := v.(type) {
	case *int:
		if v != nil {
			return *v
		}
	case *int32:
		if v != nil {
			return int(*v)
		}
	case *int64:
		if v != nil {
			return int(*v)
		}
	}
	return 0
}

// primaryKeyOf returns the primary key of a table or a view.
func primaryKeyOf(pks []primaryKey) *metadatapb.IndexMetadata {
	slices.SortFunc(pks, func(a, b primaryKey) int {
		if a.kind == "partition_key" && b.kind == "clustering" {
			return -1
		}
		if a.kind == "clustering" && b.kind == "partition_key" {
			return 1
		}
		return a.position - b.position
	})
	return &metadatapb.IndexMetadata{
		Name:        "PRIMARY KEY",
		Visible:     true,
		Expressions: getPKExpressions(pks),
		Descending:  getPKDescending(pks),
		Primary:     true,
	}
}

func getPKExpressions(pks []primaryKey) []string {
	var partition, clustering []string
	for _, k := range pks {
		switch k.kind {
		case "partition_key":
			partition = append(partition, k.name)
		case "clustering":
			clustering = append(clustering, k.name)
		default:
			// Ignore other key types
		}
	}

	res := []string{strings.Join(partition, ",")}
	if len(partition) > 1 {
		for i, name := range partition {
			partition[i] = deparse.QuoteIdentifier(name)
		}
		res[0] = "(" + strings.Join(partition, ",") + ")"
	}
	res = append(res, clustering...)
	return res
}

func getPKDescending(pks []primaryKey) []bool {
	res := []bool{false}
	for _, pk := range pks {
		if pk.kind == "partition_key" {
			continue
		}
		res = append(res, pk.clusteringOrder == "desc")
	}
	return res
}
