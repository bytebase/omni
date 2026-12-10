package analysis

// ChangedResource is a database object a statement writes.
type ChangedResource struct {
	Database string
	Schema   string
	// Table is the changed table, empty for a database-only change or when
	// TableID identifies the table instead.
	Table string
	// DatabaseOnly marks a non-table object (such as a view or routine) whose
	// name carries a database qualifier and has no table to scope.
	DatabaseOnly bool
	// AffectsData marks a change that touches existing rows or the table's
	// definition, such as ALTER, DROP, or TRUNCATE.
	AffectsData bool
	// TableID is an engine-internal table identifier (for example, Doris
	// DORIS_INTERNAL_TABLE_ID) when the statement does not name a table.
	TableID int64
}

// StatementChanges summarizes the objects a statement or script writes and its
// DML counts.
type StatementChanges struct {
	// Resources holds each written resource in statement order, duplicates
	// included.
	Resources []ChangedResource
	// DMLStatements holds the DML statements eligible for affected-row
	// estimation.
	DMLStatements []string
	// DMLCount counts all DML statements, including those omitted from
	// DMLStatements.
	DMLCount int
	// InsertCount counts rows written by INSERT ... VALUES statements.
	InsertCount int
}

// DMLStatement is a DML statement whose affected rows the caller estimates.
type DMLStatement struct {
	// Text is the statement as the caller runs it. A statement that runs
	// after an earlier one changed the search path starts with the
	// WithSearchPath statement that restores it.
	Text string
	// Shape is Text with literals, spacing, and comments normalized under the
	// engine's lexical rules, so statements with one Shape differ only in
	// those.
	Shape string
}

// Changes is what a script changes.
type Changes struct {
	// Resources holds the objects the statements write, in the order they name
	// them, duplicates included.
	Resources []ChangedResource
	// DMLStatements holds the DML statements to estimate, in order.
	DMLStatements []DMLStatement
	// DMLCount counts the DML statements, including those DMLStatements omits.
	DMLCount int
	// InsertCount counts the rows of INSERT ... VALUES statements.
	InsertCount int
}

// ChangeRequest is a script whose changes are extracted.
type ChangeRequest struct {
	DefaultDatabase string
	// DefaultSchema pins the schema unqualified names resolve in; empty leaves
	// it to the engine: the synced search path (PostgreSQL, CockroachDB), public
	// (Redshift), or dbo (SQL Server). Oracle resolves them in the default
	// database, its schema, and the MySQL family has no schemas.
	DefaultSchema string
	// Database is the default database's synced metadata, or nil when it is
	// not synced.
	Database *Database
	// Script is the whole script the statements were parsed from.
	Script string
}

// ChangeExtractor reports what a script's parsed statements write.
type ChangeExtractor interface {
	// ExtractChanges reads a request whose Database is nil as one for a
	// database not yet synced, resolving names without its metadata.
	ExtractChanges(request ChangeRequest, statements []ParsedStatement) (*Changes, error)
}

// ByteRange is a half-open byte range [Start, End) in a SQL script.
type ByteRange struct {
	Start int
	End   int
}

// Statement is one segment of a split SQL script.
type Statement struct {
	// Text is the segment's source text, typically script[Start:End].
	Text string
	// Empty reports whether the segment holds no SQL statement (whitespace,
	// comments, or a lone delimiter).
	Empty bool
	// Start and End are the half-open byte offsets [Start, End) in the script.
	Start int
	End   int
}
