package driver

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/hive/deparse"
	metadatapb "github.com/bytebase/omni/metadata"
)

// Hive has no information_schema. DESCRIBE FORMATTED states an object's columns,
// comment, location, file formats and constraints. The rest is read out of SHOW
// CREATE TABLE, whose text is not kept: what readTableStatement returns. A
// statement that cannot be read leaves the object without its Hive metadata,
// which a dump then reports, and does not fail the sync.

// readObject reads the object of a name the server lists, and nil for one that
// is neither a table nor a view: Hive 3 and earlier list the table an index
// keeps its rows in.
func (d *Driver) readObject(ctx context.Context, database, name string) (any, error) {
	info, err := d.getTableInfo(ctx, name, database)
	if err != nil {
		return nil, fmt.Errorf("failed to describe table %s's type: %w", name, err)
	}
	// Hive stores a database's name in lower case, whatever case it is asked for
	// in, so the statements spell it one way.
	if info.database != "" {
		database = info.database
	}
	switch info.tableType {
	case "MANAGED_TABLE", "EXTERNAL_TABLE", "VIRTUAL_VIEW", "MATERIALIZED_VIEW":
	default:
		return nil, nil
	}
	stmt, err := d.getStatement(ctx, database, name)
	if err != nil {
		return nil, err
	}
	if info.tableType == "VIRTUAL_VIEW" {
		reads, err := d.getViewReads(ctx, database, name)
		if err != nil && ctx.Err() != nil {
			return nil, err
		}
		// Hive answers a view whose source is gone with an error here. It still
		// states the view, which is synced without what it reads.
		view := &metadatapb.ViewMetadata{Name: name, Comment: info.comment, Columns: info.colMetadatas, DependencyColumns: reads}
		partitionColumns, query, err := readViewStatement(stmt)
		if err != nil {
			warnUnread(database, name, err)
			view.Definition = info.viewDef
			return view, nil
		}
		view.Definition = query
		view.Layout = &metadatapb.TableLayoutMetadata{PartitionBy: columnList(partitionColumns), Properties: viewProperties(info.params)}
		return view, nil
	}

	stated, err := readTableStatement(stmt)
	var layout *tableLayout
	if err == nil {
		layout, err = info.layout(database, stated)
	}
	partitioned := err == nil && len(stated.partitionColumns) > 0
	if err != nil {
		warnUnread(database, name, err)
		layout = &tableLayout{}
	}
	if info.tableType == "MATERIALIZED_VIEW" {
		view := &metadatapb.MaterializedViewMetadata{Name: name, Comment: info.comment, Columns: info.colMetadatas, Definition: info.viewDef,
			Hive: layout.hive, Layout: layout.shared, SortingKeys: layout.sortingKeys, Location: layout.location}
		if layout.hive != nil {
			view.Definition = deparse.MaterializedViewQuery(info.viewDef, info.expandedViewDef, partitioned)
		}
		return view, nil
	}

	// The statement declares the partitions, which DESCRIBE FORMATTED states only
	// under a setting a session can turn off.
	var partitions []*metadatapb.TablePartitionMetadata
	if partitioned {
		if partitions, err = d.getPartitions(ctx, database, name, info.storage); err != nil {
			return nil, err
		}
	}
	if info.tableType == "EXTERNAL_TABLE" {
		return &metadatapb.ExternalTableMetadata{Name: name, Columns: info.colMetadatas, Comment: info.comment, Partitions: partitions,
			Indexes: layout.indexes, ForeignKeys: layout.foreignKeys, CheckConstraints: layout.checks,
			Hive: layout.hive, Layout: layout.shared, SortingKeys: layout.sortingKeys, Location: layout.location}, nil
	}
	return &metadatapb.TableMetadata{
		Engine:           "HDFS",
		Comment:          info.comment,
		Columns:          info.colMetadatas,
		DataSize:         int64(info.totalSize),
		RowCount:         int64(info.numRows),
		Partitions:       partitions,
		Name:             name,
		Indexes:          layout.indexes,
		ForeignKeys:      layout.foreignKeys,
		CheckConstraints: layout.checks,
		Hive:             layout.hive,
		Layout:           layout.shared,
		SortingKeys:      layout.sortingKeys,
		Location:         layout.location,
	}, nil
}

func warnUnread(database, name string, err error) {
	slog.Warn("cannot read the statement of an object, no dump can write it", slog.String("database", database), slog.String("object", name), slog.String("error", err.Error()))
}

// tableLayout is what an object states beside its columns and partitions.
type tableLayout struct {
	hive        *metadatapb.HiveTableMetadata
	shared      *metadatapb.TableLayoutMetadata
	sortingKeys []string
	location    string
	indexes     []*metadatapb.IndexMetadata
	foreignKeys []*metadatapb.ForeignKeyMetadata
	checks      []*metadatapb.CheckConstraintMetadata
}

// layout joins what the describe states of a table of database with what its
// statement does. It adds to the columns their own constraints.
func (info *TableInfo) layout(database string, stated *tableStatement) (*tableLayout, error) {
	if err := info.setOptions(stated.constraints); err != nil {
		return nil, err
	}
	hive := &metadatapb.HiveTableMetadata{
		SkewedColumns:       stated.skewedColumns,
		SkewedAsDirectories: stated.skewedAsDirectories,
		Serde:               info.storage.serde,
		SerdeProperties:     stated.serdeProperties,
		StorageHandler:      stated.storageHandler,
	}
	if hive.StorageHandler == "" {
		hive.InputFormat, hive.OutputFormat = info.storage.inputFormat, info.storage.outputFormat
	}
	for _, values := range stated.skewedValues {
		hive.SkewedValues = append(hive.SkewedValues, &metadatapb.HiveSkewedValuesMetadata{Values: values})
	}

	layout := &tableLayout{hive: hive, location: info.location}
	shared := &metadatapb.TableLayoutMetadata{PartitionBy: columnList(stated.partitionColumns), Properties: stated.properties}
	if stated.partitionSpec != "" {
		shared.PartitionBy = "SPEC (" + stated.partitionSpec + ")"
	}
	if len(stated.bucketColumns) > 0 {
		shared.Distribution = &metadatapb.DistributionMetadata{Type: "HASH", Columns: stated.bucketColumns, Buckets: stated.buckets}
	}
	if shared.PartitionBy != "" || shared.Distribution != nil || len(shared.Properties) > 0 {
		layout.shared = shared
	}
	for _, column := range stated.sortColumns {
		direction := " ASC"
		if column.descending {
			direction = " DESC"
		}
		layout.sortingKeys = append(layout.sortingKeys, quoteBacktick(column.name)+direction)
	}

	for _, c := range info.constraints {
		switch c.kind {
		case "PRIMARY KEY", "UNIQUE":
			layout.indexes = append(layout.indexes, &metadatapb.IndexMetadata{
				Name: c.name, Primary: c.kind == "PRIMARY KEY", Unique: true, Visible: true, IsConstraint: true, Expressions: c.columns, Rely: c.rely,
			})
		case "FOREIGN KEY":
			key := &metadatapb.ForeignKeyMetadata{
				Name: c.name, Columns: c.columns, ReferencedTable: c.referencedTable, ReferencedColumns: c.referencedColumns, Rely: c.rely,
			}
			if c.referencedDatabase != database {
				key.ReferencedDatabase = c.referencedDatabase
			}
			layout.foreignKeys = append(layout.foreignKeys, key)
		case "CHECK":
			layout.checks = append(layout.checks, &metadatapb.CheckConstraintMetadata{
				Name: c.name, Expression: c.expression, NotEnforced: !c.enabled, Rely: c.rely,
			})
		default:
			// NOT NULL or DEFAULT, of one column.
			i := slices.IndexFunc(info.colMetadatas, func(column *metadatapb.ColumnMetadata) bool { return slices.Equal(c.columns, []string{column.Name}) })
			if i < 0 {
				return nil, fmt.Errorf("constraint %q is on columns %q, which are not one of the table's", c.name, c.columns)
			}
			clause := "CONSTRAINT " + quoteBacktick(c.name) + " " + strings.TrimSpace(c.kind+" "+c.expression) + " " + deparse.ConstraintOptions(c.enabled, c.rely)
			info.colMetadatas[i].Clauses = append(info.colMetadatas[i].Clauses, clause)
		}
	}
	return layout, nil
}

// setOptions records on the constraints what the statement states of each.
//
// Hive states a key or a NOT NULL only while it is RELY, and a DEFAULT or a CHECK
// only while it is enabled. What it says of one it leaves out is taken to be that
// it is neither: enforcing a constraint the source may not enforce would refuse
// rows the source holds.
func (info *TableInfo) setOptions(stated []statedConstraint) error {
	for _, s := range stated {
		i := slices.IndexFunc(info.constraints, func(c *constraint) bool {
			if s.name != "" {
				return c.name == s.name
			}
			return c.kind == "DEFAULT" && slices.Equal(c.columns, []string{s.column})
		})
		if i < 0 {
			return fmt.Errorf("constraint %q of column %q is not described", s.name, s.column)
		}
		info.constraints[i].enabled = strings.HasPrefix(s.options, "ENABLE")
		info.constraints[i].rely = strings.HasSuffix(s.options, " RELY")
	}
	return nil
}

// columnList writes the names of columns as SQL.
func columnList(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteBacktick(name)
	}
	return strings.Join(quoted, ", ")
}

// systemProperties are the properties Hive manages on a view itself.
var systemProperties = map[string]bool{
	"bucketing_version":     true,
	"transient_lastDdlTime": true,
	"last_modified_by":      true,
	"last_modified_time":    true,
	"COLUMN_STATS_ACCURATE": true,
	"numFiles":              true,
	"numRows":               true,
	"rawDataSize":           true,
	"totalSize":             true,
	"numPartitions":         true,
	"comment":               true,
}

// viewProperties returns the properties a view was given.
func viewProperties(params map[string]string) map[string]string {
	properties := map[string]string{}
	for key, value := range params {
		if !systemProperties[key] {
			properties[key] = value
		}
	}
	return properties
}

// getStatement returns the statement SHOW CREATE TABLE states for one object,
// without its terminating semicolon. Hive states it in one row; a server that
// states it a line per row is joined back into one statement.
func (d *Driver) getStatement(ctx context.Context, database, name string) (string, error) {
	query := "SHOW CREATE TABLE " + quoteBacktick(database) + "." + quoteBacktick(name)
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return "", fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line sql.NullString
		if err := rows.Scan(&line); err != nil {
			return "", fmt.Errorf("%s: %w", query, err)
		}
		if line.String != "" {
			lines = append(lines, line.String)
		}
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("%s: %w", query, err)
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("%s: no statement", query)
	}
	return strings.TrimSuffix(strings.TrimSpace(strings.Join(lines, "\n")), ";"), nil
}

// getPartitions reads a partitioned table's partitions: SHOW PARTITIONS lists
// their names, which carry the values, and DESCRIBE FORMATTED states where each
// one lives and how it is stored. table is the table's own storage.
func (d *Driver) getPartitions(ctx context.Context, database, name string, table storage) ([]*metadatapb.TablePartitionMetadata, error) {
	query := "SHOW PARTITIONS " + quoteBacktick(database) + "." + quoteBacktick(name)
	result, err := d.queryStatement(ctx, query, 0)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	partitions := make([]*metadatapb.TablePartitionMetadata, len(result.Rows))
	if err := driver.ForEach(ctx, len(partitions), d.parallel, func(ctx context.Context, i int) error {
		if len(result.Rows[i]) == 0 {
			return fmt.Errorf("%s: a row without a name", query)
		}
		partition := &metadatapb.TablePartitionMetadata{Name: result.Rows[i][0].String}
		partitions[i] = partition
		spec, ok := deparse.PartitionSpec(partition.Name)
		if !ok {
			return nil
		}
		location, storage, err := d.getPartitionStorage(ctx, database, name, spec)
		if err != nil {
			return err
		}
		partition.Hive = partitionMetadata(location, table, storage)
		return nil
	}); err != nil {
		return nil, err
	}
	return partitions, nil
}

// partitionMetadata returns where a partition lives and what of its storage is
// not its table's.
func partitionMetadata(location string, table, partition storage) *metadatapb.HivePartitionMetadata {
	hive := &metadatapb.HivePartitionMetadata{Location: location}
	if partition.serde != table.serde || partition.inputFormat != table.inputFormat || partition.outputFormat != table.outputFormat {
		hive.Serde, hive.InputFormat, hive.OutputFormat = partition.serde, partition.inputFormat, partition.outputFormat
	}
	for _, key := range slices.Sorted(maps.Keys(table.params)) {
		if _, ok := partition.params[key]; !ok {
			hive.UnsetSerdeProperties = append(hive.UnsetSerdeProperties, key)
		}
	}
	for key, value := range partition.params {
		if stated, ok := table.params[key]; !ok || stated != value {
			if hive.SerdeProperties == nil {
				hive.SerdeProperties = map[string]string{}
			}
			hive.SerdeProperties[key] = value
		}
	}
	labels := maps.Clone(table.layout)
	if labels == nil {
		labels = map[string]string{}
	}
	maps.Copy(labels, partition.layout)
	var differ []string
	for _, label := range slices.Sorted(maps.Keys(labels)) {
		if partition.layout[label] != table.layout[label] {
			differ = append(differ, strings.TrimSpace(strings.TrimSuffix(label, ":")+" "+partition.layout[label]))
		}
	}
	hive.OwnLayout = strings.Join(differ, ", ")
	return hive
}

// getPartitionStorage reads the location a partition lives at, which DESCRIBE
// FORMATTED states for the partition and not for the table, and the storage it
// reads its files with.
func (d *Driver) getPartitionStorage(ctx context.Context, database, name, spec string) (string, storage, error) {
	query := "DESCRIBE FORMATTED " + quoteBacktick(database) + "." + quoteBacktick(name) + " PARTITION (" + spec + ")"
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return "", storage{}, fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	var reader storageReader
	location := ""
	// inStorage is whether the rows have reached the section that states how the
	// partition reads its files, which is the last one the describe states.
	inStorage := false
	for rows.Next() {
		var colName, dataType, comment sql.NullString
		if err := rows.Scan(&colName, &dataType, &comment); err != nil {
			return "", storage{}, fmt.Errorf("%s: %w", query, err)
		}
		label := strings.TrimSpace(colName.String)
		if label == "Location:" {
			location = strings.TrimSpace(dataType.String)
			continue
		}
		switch {
		case strings.HasPrefix(label, "# Storage Information"):
			inStorage = true
			continue
		case strings.HasPrefix(label, "#"):
			inStorage = false
			continue
		}
		if !inStorage {
			continue
		}
		reader.read(label, strings.TrimSpace(dataType.String), strings.TrimSpace(comment.String))
	}
	if err := rows.Err(); err != nil {
		return "", storage{}, fmt.Errorf("%s: %w", query, err)
	}
	if location == "" {
		return "", storage{}, fmt.Errorf("%s: no location", query)
	}
	return location, reader.storage, nil
}

// storage is how Hive reads and writes the files of a table or of a partition:
// the classes it uses and the parameters the SerDe takes, such as the delimiter
// a text table splits on.
type storage struct {
	serde        string
	inputFormat  string
	outputFormat string
	// layout is every other value Hive states about how the files sit there,
	// such as whether the table is skewed or bucketed, by the label it states
	// it under.
	layout map[string]string
	params map[string]string
}

// storageReader reads the rows of a DESCRIBE FORMATTED storage section.
type storageReader struct {
	storage storage
	// params is whether the rows have reached the parameters' heading, after
	// which a row whose label is empty states one.
	params bool
}

// read reads one row's cells.
func (r *storageReader) read(label, value, comment string) {
	switch label {
	case "Storage Desc Params:":
		r.params = true
	case "SerDe Library:":
		r.storage.serde = value
	case "InputFormat:":
		r.storage.inputFormat = value
	case "OutputFormat:":
		r.storage.outputFormat = value
	case "":
		if !r.params || value == "" {
			return
		}
		if r.storage.params == nil {
			r.storage.params = map[string]string{}
		}
		r.storage.params[unescapeDescribed(value)] = unescapeDescribed(comment)
	default:
		if r.storage.layout == nil {
			r.storage.layout = map[string]string{}
		}
		r.storage.layout[label] = value
	}
}

// getViewReads returns the tables and views the server resolves when it reads a
// view, which is what EXPLAIN DEPENDENCY names: everything the view's query
// reaches, through a view of another database included. The statement Hive states
// cannot be read for this, since a qualified column of a table aliased with the
// database's name is spelled like a reference to another view.
func (d *Driver) getViewReads(ctx context.Context, database, name string) ([]*metadatapb.DependencyColumn, error) {
	query := "EXPLAIN DEPENDENCY SELECT * FROM " + quoteBacktick(database) + "." + quoteBacktick(name)
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	var dependencies struct {
		InputTables []struct {
			// Name is database@table.
			Name string `json:"tablename"`
		} `json:"input_tables"`
	}
	if rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return nil, fmt.Errorf("%s: %w", query, err)
		}
		if err := json.Unmarshal([]byte(text), &dependencies); err != nil {
			return nil, fmt.Errorf("%s: %w", query, err)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", query, err)
	}
	var reads []*metadatapb.DependencyColumn
	for _, table := range dependencies.InputTables {
		readDatabase, readName, ok := strings.Cut(table.Name, "@")
		if !ok || strings.EqualFold(readDatabase, database) && readName == name {
			continue
		}
		reads = append(reads, &metadatapb.DependencyColumn{Schema: readDatabase, Table: readName})
	}
	slices.SortFunc(reads, func(a, b *metadatapb.DependencyColumn) int {
		return cmp.Or(cmp.Compare(a.Schema, b.Schema), cmp.Compare(a.Table, b.Table))
	})
	return reads, nil
}
