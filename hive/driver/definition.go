package driver

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/hive/deparse"
	metadatapb "github.com/bytebase/omni/metadata"
)

// DESCRIBE FORMATTED reports a table's type, columns, row count and partitions
// but not its row format, storage handler, skew, buckets or properties, and SHOW
// CREATE TABLE states all of those and leaves out a materialized view's query, a
// view's comments and properties, and each partition's location and storage. So
// each object is synced with the statement hive/deparse completes from both,
// which is what a dump writes.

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
	switch info.tableType {
	case "VIRTUAL_VIEW":
		definition, err := deparse.ViewDefinition(stmt, info.comment, info.params, info.colMetadatas)
		if err != nil {
			return nil, fmt.Errorf("view %s: %w", name, err)
		}
		reads, err := d.getViewReads(ctx, database, name)
		if err != nil && ctx.Err() != nil {
			return nil, err
		}
		// Hive answers a view whose source is gone with an error here. It still
		// states the view, which is synced without what it reads.
		return &metadatapb.ViewMetadata{Name: name, Definition: definition, Comment: info.comment, DependencyColumns: reads}, nil
	case "MATERIALIZED_VIEW":
		definition, err := deparse.MaterializedViewDefinition(database, name, stmt, info.viewDef, info.expandedViewDef)
		if err != nil {
			return nil, fmt.Errorf("materialized view %s: %w", name, err)
		}
		return &metadatapb.MaterializedViewMetadata{Name: name, Definition: definition, Comment: info.comment}, nil
	}

	// The statement declares the partitions, which DESCRIBE FORMATTED states only
	// under a setting a session can turn off.
	var partitions []*metadatapb.TablePartitionMetadata
	if deparse.StatesPartitions(stmt) {
		if partitions, err = d.getPartitions(ctx, database, name, info.storage); err != nil {
			return nil, err
		}
	}
	if info.tableType == "EXTERNAL_TABLE" {
		return &metadatapb.ExternalTableMetadata{Name: name, Columns: info.colMetadatas, Comment: info.comment, CreateOptions: stmt, Partitions: partitions}, nil
	}
	return &metadatapb.TableMetadata{
		Engine:        "HDFS",
		Comment:       info.comment,
		Columns:       info.colMetadatas,
		DataSize:      int64(info.totalSize),
		RowCount:      int64(info.numRows),
		CreateOptions: stmt,
		Partitions:    partitions,
		Name:          name,
	}, nil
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
func (d *Driver) getPartitions(ctx context.Context, database, name string, table deparse.Storage) ([]*metadatapb.TablePartitionMetadata, error) {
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
		partition.Definition, err = deparse.PartitionDefinition(database, name, partition.Name, location, table, storage)
		return err
	}); err != nil {
		return nil, err
	}
	return partitions, nil
}

// getPartitionStorage reads the location a partition lives at, which DESCRIBE
// FORMATTED states for the partition and not for the table, and the storage it
// reads its files with.
func (d *Driver) getPartitionStorage(ctx context.Context, database, name, spec string) (string, deparse.Storage, error) {
	query := "DESCRIBE FORMATTED " + quoteBacktick(database) + "." + quoteBacktick(name) + " PARTITION (" + spec + ")"
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return "", deparse.Storage{}, fmt.Errorf("%s: %w", query, err)
	}
	defer rows.Close()
	var reader storageReader
	location := ""
	// storage is whether the rows have reached the section that states how the
	// partition reads its files, which is the last one the describe states.
	storage := false
	for rows.Next() {
		var colName, dataType, comment sql.NullString
		if err := rows.Scan(&colName, &dataType, &comment); err != nil {
			return "", deparse.Storage{}, fmt.Errorf("%s: %w", query, err)
		}
		label := strings.TrimSpace(colName.String)
		if label == "Location:" {
			location = strings.TrimSpace(dataType.String)
			continue
		}
		switch {
		case strings.HasPrefix(label, "# Storage Information"):
			storage = true
			continue
		case strings.HasPrefix(label, "#"):
			storage = false
			continue
		}
		if !storage {
			continue
		}
		reader.read(label, strings.TrimSpace(dataType.String), strings.TrimSpace(comment.String))
	}
	if err := rows.Err(); err != nil {
		return "", deparse.Storage{}, fmt.Errorf("%s: %w", query, err)
	}
	if location == "" {
		return "", deparse.Storage{}, fmt.Errorf("%s: no location", query)
	}
	return location, reader.storage, nil
}

// storageReader reads the rows of a DESCRIBE FORMATTED storage section.
type storageReader struct {
	storage deparse.Storage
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
		r.storage.SerDe = value
	case "InputFormat:":
		r.storage.InputFormat = value
	case "OutputFormat:":
		r.storage.OutputFormat = value
	case "":
		if !r.params || value == "" {
			return
		}
		if r.storage.Params == nil {
			r.storage.Params = map[string]string{}
		}
		r.storage.Params[unescapeDescribed(value)] = unescapeDescribed(comment)
	default:
		if r.storage.Layout == nil {
			r.storage.Layout = map[string]string{}
		}
		r.storage.Layout[label] = value
	}
}

// unescapeDescribed reads a value DESCRIBE FORMATTED renders: the formatter
// escapes a parameter Java's way, so a quote comes back as \" and a backslash
// as \\, which is not the value that was stored.
func unescapeDescribed(value string) string {
	if !strings.Contains(value, `\`) {
		return value
	}
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] != '\\' || i+1 == len(value) {
			b.WriteByte(value[i])
			continue
		}
		i++
		switch value[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case '\\', '\'', '"':
			b.WriteByte(value[i])
		default:
			b.WriteByte('\\')
			b.WriteByte(value[i])
		}
	}
	return b.String()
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
