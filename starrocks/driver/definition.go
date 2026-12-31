package driver

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// syncDefinitions fills in what information_schema does not state of schema's
// tables, views and materialized views, from what the server's SHOW CREATE
// statements say. A statement is read and dropped: what it states goes into
// fields of its own, which starrocks/deparse writes a dump from. An object whose
// statement cannot be read keeps what information_schema states of
// it: the dump names it as one it cannot write, and the rest of the database
// syncs.
func (d *Driver) syncDefinitions(ctx context.Context, schema *metadatapb.SchemaMetadata) error {
	storage, err := d.getStorageClauses(ctx)
	if err != nil {
		return err
	}
	var queries []string
	var reads []func(text string) error
	show := func(form, name string, read func(text string) error) {
		queries = append(queries, "SHOW CREATE "+form+" "+quoteBacktick(d.databaseName)+"."+quoteBacktick(name))
		reads = append(reads, read)
	}
	for _, table := range schema.Tables {
		show("TABLE", table.Name, func(text string) error {
			err := setTableParts(table, storage[table.Name], text)
			if err != nil {
				table.Kind, table.Clauses, table.PartitionBy = "", nil, ""
			}
			return err
		})
	}
	for _, view := range schema.Views {
		show("VIEW", view.Name, func(text string) error { return setViewParts(view, text) })
	}
	for _, view := range schema.MaterializedViews {
		show("MATERIALIZED VIEW", view.Name, func(text string) error { return setMaterializedViewParts(view, text) })
	}
	return d.queryEach(ctx, queries, func(i int, rows *sql.Rows) error {
		text, err := readStatement(rows)
		if err != nil {
			return err
		}
		if err := reads[i](text); err != nil {
			slog.Warn("cannot read the statement of an object, no dump can write it", slog.String("query", queries[i]), slog.String("error", err.Error()))
		}
		return nil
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
