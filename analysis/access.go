package analysis

import "context"

// StatementAccess is what authorizing a statement needs. It is read from the
// statement's text and the catalog's names, never from column lineage, so a
// statement has one where it has no ResolvedSpan: over a view whose definition
// cannot be read, or a construct whose lineage is not modeled.
type StatementAccess struct {
	Type QueryType
	// Database is as on ResolvedSpan.
	Database string
	// ExplainAnalyze is as on ResolvedSpan.
	ExplainAnalyze bool
	// Tables holds the tables and views the statement names, as table-level
	// resources (Column empty), whether or not the catalog has them. It never
	// holds what a view or a function reads: a reader granted a view reads it
	// whatever the view reads. A table function a statement reads rows from is
	// named here like a view. A SelectInfoSchema statement's system tables may
	// be left out. For a statement whose tables the catalog has, it is
	// ResolvedSpan.SourceColumns. A file that a query reads by its path, and a
	// source outside the instance, are named here in no database, on an engine
	// whose queries read them, as Databricks' do.
	Tables ColumnSet
	// TablesBehindViews holds the tables and views that the views in Tables
	// read, through nested views, and that Tables does not hold. It authorizes
	// nothing.
	TablesBehindViews ColumnSet
	// Unexpanded holds each name, in the statement or behind its views, whose
	// own reads are unknown, so TablesBehindViews may lack some: a name the
	// catalog does not have, which may be a view's, a view whose definition
	// cannot be read, and a table function. A system table is never one. A
	// built-in table function that reads what its arguments select, as
	// Snowflake's RESULT_SCAN does, is here by its name alone and not in Tables.
	Unexpanded ColumnSet
	// ReadsKnown is set when all that a query returns comes from the tables in
	// Tables and TablesBehindViews: Unexpanded is empty, and neither the query
	// nor a view behind it reads the system's tables, another server, a file, a
	// variable or a temporary table, or calls a function that is not built in,
	// itself or through a column of a table that computes one. What a policy of
	// the server makes of a table's rows, as a masking policy does, counts as the
	// table's. It is never set for a statement that is not a query, nor by an
	// engine that does not tell.
	ReadsKnown bool
	// HasConditions is set when a query has a clause whose columns
	// ResolvedSpan.PredicateColumns holds, unless the clause holds constants
	// alone, as LIMIT 10 does. It is syntactic, so it also covers a statement
	// that has no span. A condition in the definition of a view the statement
	// reads does not set it.
	HasConditions bool
}

// AccessResolver reports what the statements of a script access. An engine's
// analysis Engine implements it beside QuerySpanResolver, or alone where omni
// does not resolve the engine's lineage; an engine without it states a
// statement's access on its span alone.
type AccessResolver interface {
	// Accesses returns one StatementAccess for each statement, in order,
	// following the session between them as QuerySpans does. A statement whose
	// lineage cannot be resolved is no error. A statement is refused with
	//   - a *SyntaxError positioned from its Start, for one the engine rejects;
	//   - ErrMixUserSystemTables, for one naming user and system tables, on an
	//     engine whose QuerySpans returns it, which one naming a view over both
	//     does not do;
	//   - another error, for one that computes the name of a table it reads, or
	//     for a query that reads another server, where
	//     QuerySpans refuses it too, as over a linked server of SQL Server, or
	//     whose SELECT ... INTO sends its rows to a file or, unless it reads
	//     system tables alone, to a variable, as QuerySpans has no lineage for
	//     those rows.
	// A query that QuerySpans answers is not refused for reading another
	// server, as one that calls PostgreSQL's dblink: Tables holds the names in
	// its text alone.
	// What an expression or a SET leaves in a variable is not followed, as in
	// QuerySpans.
	// The error ends the script.
	Accesses(ctx context.Context, request QuerySpanRequest, statements []QuerySpanStatement) ([]*StatementAccess, error)
}
