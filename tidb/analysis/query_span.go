package analysis

import (
	"github.com/bytebase/omni/analysis"
)

// resolveOptions configures resolveQuerySpan.
type resolveOptions struct {
	// DefaultDatabase qualifies unqualified table names.
	DefaultDatabase string
	Catalog         Catalog
}

// resolveQuerySpan returns the column lineage of one TiDB statement,
// resolving the tables and views it names through opts.Catalog, which it
// reads with GetDatabase only.
//
// A statement that reads user and system tables together returns
// ErrMixUserSystemTables. A table or column missing from the catalog is not
// an error: the span carries it in NotFoundError. Statements that are not
// queries return their QueryType and the tables they access, with no Results.
//
// use is the database a USE statement switches the session to.
func resolveQuerySpan(statement string, opts resolveOptions) (span *analysis.ResolvedSpan, use string, err error) {
	q := newQuerySpanExtractor(opts.DefaultDatabase, opts.Catalog)
	span, err = q.getQuerySpan(statement)
	return span, q.use, err
}
