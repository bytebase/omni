package analysis

import "context"

// QuerySpanRequest is the session a script's query spans are resolved in.
type QuerySpanRequest struct {
	// Instance names the connected instance to the catalog's per-instance
	// lookups.
	Instance        string
	DefaultDatabase string
	DefaultSchema   string
	// IgnoreCaseSensitive compares identifiers case-insensitively whatever the
	// database's own rule.
	IgnoreCaseSensitive bool
	// CaseSensitiveDatabaseNames is the instance's
	// driver.Instance.CaseSensitiveDatabaseNames: database names match as
	// written even under IgnoreCaseSensitive. Only SQL Server reads it.
	CaseSensitiveDatabaseNames bool
	Catalog                    Catalog
}

// QuerySpanStatement is one non-empty statement of a script.
type QuerySpanStatement struct {
	Text string
	// Start is where the statement begins in its script (1-based line and
	// column), for positioning a syntax error.
	Start Position
}

// QuerySpanResolver resolves the query spans of a script. An engine's
// analysis Engine implements it.
type QuerySpanResolver interface {
	// QuerySpans resolves the statements in order and returns one span each.
	// What a statement leaves for the next, such as a temporary table a batch
	// creates, carries between them. So does a change of the session's
	// default database or schema (USE, SET search_path), as the engine's
	// driver runs the script: one statement after another on one session,
	// setting driver.QueryOptions.Schema, the request's DefaultSchema, before
	// each. A statement that changes them in a way the resolver cannot follow
	// is QueryTypeUnknown. A statement that cannot be resolved returns its
	// error and ends the script: a *SyntaxError positioned from the
	// statement's Start for one the engine rejects, and any other error
	// without the statement's text, which the caller has.
	QuerySpans(ctx context.Context, request QuerySpanRequest, statements []QuerySpanStatement) ([]*ResolvedSpan, error)
}
