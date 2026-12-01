package catalog

import (
	"strings"

	"github.com/bytebase/omni/metadata"
)

// System versioning is written as plain syntax, as SHOW CREATE TABLE writes it.

// systemVersioningOption is what the MariaDB sync appends to
// TableMetadata.CreateOptions for a system-versioned table. information_schema
// reports versioning only as a TABLE_TYPE, which TableMetadata has no field for.
const systemVersioningOption = "WITH SYSTEM VERSIONING"

func isSystemVersioned(table *metadata.TableMetadata) bool {
	return strings.Contains(table.CreateOptions, systemVersioningOption)
}

func writeSystemVersioningOption(buf *strings.Builder, table *metadata.TableMetadata) {
	if isSystemVersioned(table) {
		_, _ = buf.WriteString(" " + systemVersioningOption)
	}
}

// isSystemTimeColumn reports a MariaDB column declared GENERATED ALWAYS AS ROW START
// or ROW END, which information_schema reports as a stored generated column with that
// text as its expression.
func isSystemTimeColumn(column *metadata.ColumnMetadata) bool {
	generation := column.GetGeneration()
	if generation == nil || generation.Type != metadata.GenerationMetadata_TYPE_STORED {
		return false
	}
	return generation.Expression == "ROW START" || generation.Expression == "ROW END"
}

// writeSystemTimeColumnAttribute writes the attribute without the parentheses and
// storage kind of an ordinary generated column, which MariaDB rejects here.
func writeSystemTimeColumnAttribute(buf *strings.Builder, column *metadata.ColumnMetadata) {
	_, _ = buf.WriteString(" GENERATED ALWAYS AS " + column.Generation.Expression)
}

// writeSystemTimePeriod writes the PERIOD FOR SYSTEM_TIME table element that MariaDB
// requires alongside explicit ROW START and ROW END columns.
func writeSystemTimePeriod(buf *strings.Builder, table *metadata.TableMetadata) {
	var start, end string
	for _, column := range table.Columns {
		if !isSystemTimeColumn(column) {
			continue
		}
		if column.Generation.Expression == "ROW START" {
			start = column.Name
		} else {
			end = column.Name
		}
	}
	if start == "" || end == "" {
		return
	}
	_, _ = buf.WriteString(",\n  PERIOD FOR SYSTEM_TIME (" + quoteIdent(start) + ", " + quoteIdent(end) + ")")
}

// writeApplicationPeriod writes the table's PERIOD FOR name (start, end), which
// the keys WITHOUT OVERLAPS that follow it name.
func writeApplicationPeriod(buf *strings.Builder, table *metadata.TableMetadata) {
	if p := table.GetApplicationPeriod(); p.GetName() != "" {
		_, _ = buf.WriteString(",\n  PERIOD FOR " + quoteIdent(p.Name) + " (" + quoteIdent(p.StartColumn) + ", " + quoteIdent(p.EndColumn) + ")")
	}
}

// keyColumnParts are the key parts an index names as columns: all but the
// application-time period's end and start columns of a key WITHOUT OVERLAPS.
func keyColumnParts(index *metadata.IndexMetadata) []string {
	if n := len(index.Expressions); index.WithoutOverlaps && n >= 2 {
		return index.Expressions[:n-2]
	}
	return index.Expressions
}

// writeWithoutOverlaps writes the period part of a key WITHOUT OVERLAPS, after
// its keyColumnParts.
func writeWithoutOverlaps(buf *strings.Builder, index *metadata.IndexMetadata, table *metadata.TableMetadata) {
	if !index.WithoutOverlaps || len(index.Expressions) < 2 {
		return
	}
	if len(index.Expressions) > 2 {
		_, _ = buf.WriteString(", ")
	}
	_, _ = buf.WriteString(quoteIdent(table.GetApplicationPeriod().GetName()) + " WITHOUT OVERLAPS")
}
