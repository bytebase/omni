package driver

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// syncDefinitions fills in the statement of every table, view and materialized
// view of schema. information_schema holds no table's key model, DISTRIBUTED BY
// with its buckets, PROPERTIES, partitions or inline indexes, and states no
// view's SECURITY, so each object is synced with the statement its SHOW CREATE
// form states, which is what starrocks/deparse writes a dump from.
func (d *Driver) syncDefinitions(ctx context.Context, schema *metadatapb.SchemaMetadata) error {
	var queries []string
	var definitions []*string
	show := func(form, name string, definition *string) {
		queries = append(queries, "SHOW CREATE "+form+" "+quoteBacktick(d.databaseName)+"."+quoteBacktick(name))
		definitions = append(definitions, definition)
	}
	for _, table := range schema.Tables {
		show("TABLE", table.Name, &table.CreateOptions)
	}
	for _, view := range schema.Views {
		show("VIEW", view.Name, &view.Definition)
	}
	for _, view := range schema.MaterializedViews {
		show("MATERIALIZED VIEW", view.Name, &view.Definition)
	}
	return d.queryEach(ctx, queries, func(i int, rows *sql.Rows) error {
		stmt, err := readStatement(rows)
		*definitions[i] = stmt
		return err
	})
}

// readStatement reads the answer of a SHOW CREATE form, without the statement's
// terminating semicolon: the object's name first and its statement second, and a
// view adds session columns after them.
func readStatement(rows *sql.Rows) (string, error) {
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return "", err
		}
		return "", errors.New("no row")
	}
	columns, err := rows.Columns()
	if err != nil {
		return "", err
	}
	if len(columns) < 2 {
		return "", fmt.Errorf("%d columns, want the statement at 1", len(columns))
	}
	values := make([]sql.NullString, len(columns))
	dest := make([]any, len(columns))
	for i := range values {
		dest[i] = &values[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSpace(values[1].String), ";"), nil
}

// queryBatch is how many statements one request of queryEach holds.
const queryBatch = 1000

// queryEach runs queries, queryBatch to a request, since a sync asks about
// every object and every account, and a round trip for each takes
// minutes across regions. read takes the answer of queries[i].
func (d *Driver) queryEach(ctx context.Context, queries []string, read func(i int, rows *sql.Rows) error) error {
	done := 0
	for batch := range slices.Chunk(queries, queryBatch) {
		rows, err := d.db.QueryContext(ctx, strings.Join(batch, ";\n"))
		if err != nil {
			return fmt.Errorf("%s: %w", batch[0], err)
		}
		for i, query := range batch {
			if i > 0 && !rows.NextResultSet() {
				err = cmp.Or(rows.Err(), io.ErrUnexpectedEOF)
			} else if err = read(done, rows); err == nil {
				err = rows.Err()
			}
			if err != nil {
				_ = rows.Close()
				return fmt.Errorf("%s: %w", query, err)
			}
			done++
		}
		if err := rows.Close(); err != nil {
			return err
		}
	}
	return nil
}
