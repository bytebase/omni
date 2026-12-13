package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/trino/parser"
)

// ResolveOptions carries the facts the caller resolves from its metadata store.
// GetDatabaseMetadata returns nil for a database that is not synced.
type ResolveOptions struct {
	DefaultDatabase string
	DefaultSchema   string
	// IgnoreCaseSensitive is read by no Trino resolution: Trino matches every
	// catalog, schema, table and column name case-insensitively, quoted or
	// not, and so does resolveQuerySpan.
	IgnoreCaseSensitive bool
	ListDatabases       func() ([]string, error)
	GetDatabaseMetadata func(database string) (*metadata.DatabaseSchemaMetadata, error)
}

// Column identifies a physical column resource. Database is a Trino catalog.
type Column = analysis.ColumnResource

// ColumnSet is a set of physical column resources.
type ColumnSet = analysis.ColumnSet

// ResourceNotFoundError reports a resource missing from the synced metadata.
type ResourceNotFoundError = analysis.ResourceNotFoundError

// resolveQuerySpan resolves a single Trino statement against the metadata the
// caller supplies and returns the physical columns it reads, the predicate
// columns, its output columns and lineage, and its statement classification.
// It also returns the statement when it is a USE, which switches the session's
// catalog and schema.
func resolveQuerySpan(statement string, opts ResolveOptions) (*analysis.ResolvedSpan, *parser.UseStmt, error) {
	q := newResolver(opts.DefaultDatabase, opts.DefaultSchema, opts)
	span, err := q.getQuerySpan(statement)
	return span, q.use, err
}
