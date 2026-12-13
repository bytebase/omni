package analysis

import "github.com/bytebase/omni/analysis"

// QueryType classifies a Redshift statement. The values mirror Bytebase's
// base.QueryType.
type QueryType = analysis.QueryType

const (
	QueryTypeUnknown = analysis.QueryTypeUnknown
	Select           = analysis.Select
	Explain          = analysis.Explain
	SelectInfoSchema = analysis.SelectInfoSchema
	DDL              = analysis.DDL
	DML              = analysis.DML
)

// ColumnSet is a set of physical column resources.
type ColumnSet = analysis.ColumnSet

// ResolvedQuerySpanResult describes one output column of a resolved span.
type ResolvedQuerySpanResult = analysis.QuerySpanResult

// ResourceNotFoundError reports a resource missing from the synced metadata.
type ResourceNotFoundError = analysis.ResourceNotFoundError

// FunctionNotSupportedError reports a user function whose body cannot be
// analyzed for lineage.
type FunctionNotSupportedError = analysis.FunctionNotSupportedError

// ErrMixUserSystemTables reports a statement that reads user and system tables
// together.
var ErrMixUserSystemTables = analysis.ErrMixUserSystemTables
