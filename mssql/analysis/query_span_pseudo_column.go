package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
)

// pseudoColumnKind classifies T-SQL pseudo-column references the omni parser
// accepts as ColumnRef nodes.
type pseudoColumnKind int

const (
	pseudoColumnNone pseudoColumnKind = iota
	// pseudoColumnIdentity is $IDENTITY / IDENTITYCOL: the engine resolves it
	// to the table's single IDENTITY-property column at bind time.
	pseudoColumnIdentity
	// pseudoColumnRowguid is $ROWGUID / ROWGUIDCOL, the table's single
	// ROWGUIDCOL column.
	pseudoColumnRowguid
	// pseudoColumnGraph is $node_id / $edge_id / $from_id / $to_id on graph
	// tables. The backing engine columns are auto-generated and not present in
	// the synced catalog.
	pseudoColumnGraph
)

func classifyPseudoColumn(name string) pseudoColumnKind {
	switch strings.ToLower(name) {
	case "$identity", "identitycol":
		return pseudoColumnIdentity
	case "$rowguid", "rowguidcol":
		return pseudoColumnRowguid
	case "$node_id", "$edge_id", "$from_id", "$to_id":
		return pseudoColumnGraph
	default:
		return pseudoColumnNone
	}
}

// resolvePseudoColumnRef maps a pseudo-column reference to real column
// lineage. handled is false when v is not a (supported) pseudo-column and the
// ordinary resolution path should run.
//
//   - $IDENTITY / IDENTITYCOL and $ROWGUID / ROWGUIDCOL map precisely to the
//     in-scope table's column with ColumnMetadata.IsIdentity or IsRowguidcol,
//     so masking rules on that column apply to the pseudo-column reference too.
//   - Graph pseudo-columns get table-level lineage (the union of the table's
//     columns): $from_id/$to_id encode the identity of referenced node rows,
//     so empty lineage would fail open in scenarios where relationships
//     themselves are sensitive; over-masking is the safer direction.
//
// Both kinds require the reference to bind to exactly one candidate table in
// scope — the engine reports ambiguity errors itself, so mirroring that is
// fail-closed.
func (q *querySpanExtractor) resolvePseudoColumnRef(v *ast.ColumnRef) (analysis.QuerySpanResult, bool, error) {
	kind := classifyPseudoColumn(v.Column)
	if kind == pseudoColumnNone {
		return analysis.QuerySpanResult{}, false, nil
	}
	// Delimited identifiers are never pseudo-columns in T-SQL: [IDENTITYCOL]
	// and [$node_id] reference real columns with those names. omni strips the
	// delimiters from ColumnRef.Column, so check the source text — a
	// delimited column segment makes the ref end with ']' or '"', which a
	// bare pseudo-column or keyword never does.
	if q.columnSegmentIsDelimited(v) {
		return analysis.QuerySpanResult{}, false, nil
	}

	sources := q.pseudoColumnCandidateSources(v)
	switch kind {
	case pseudoColumnIdentity:
		r, err := q.resolveFlaggedPseudoColumn(v, sources, "identity", (*metadata.ColumnMetadata).GetIsIdentity)
		return r, true, err
	case pseudoColumnRowguid:
		r, err := q.resolveFlaggedPseudoColumn(v, sources, "ROWGUIDCOL", (*metadata.ColumnMetadata).GetIsRowguidcol)
		return r, true, err
	case pseudoColumnGraph:
		r, err := q.resolveGraphPseudoColumn(v, sources)
		return r, true, err
	default:
		return analysis.QuerySpanResult{}, false, nil
	}
}

// columnSegmentIsDelimited reports whether the reference's column segment is
// bracket- or quote-delimited in the original source.
func (q *querySpanExtractor) columnSegmentIsDelimited(v *ast.ColumnRef) bool {
	end := v.Loc.End
	if end <= 0 || end > len(q.source) {
		return false
	}
	last := q.source[end-1]
	return last == ']' || last == '"'
}

// pseudoColumnCandidateSources returns the in-scope table sources the
// reference may bind to, filtered by the optional table qualifier
// (t.$IDENTITY binds within t only). Inner scope is searched before outer,
// matching tsqlIsFieldSensitive.
func (q *querySpanExtractor) pseudoColumnCandidateSources(v *ast.ColumnRef) []tableSource {
	matches := func(ts tableSource) bool {
		if v.Table != "" && !q.isQualifierEqual(v.Table, ts.GetTableName(), ts) {
			return false
		}
		if v.Schema != "" && !q.isQualifierEqual(v.Schema, ts.GetSchemaName(), ts) {
			return false
		}
		if v.Database != "" && !q.isServerNameEqual(v.Database, ts.GetDatabaseName()) {
			return false
		}
		return true
	}
	var result []tableSource
	for _, ts := range q.tableSourcesFrom {
		if matches(ts) {
			result = append(result, ts)
		}
	}
	if len(result) > 0 {
		return result
	}
	for i := len(q.outerTableSources) - 1; i >= 0; i-- {
		if matches(q.outerTableSources[i]) {
			result = append(result, q.outerTableSources[i])
		}
	}
	return result
}

// resolveFlaggedPseudoColumn resolves a pseudo-column to the one column in
// scope whose metadata has flag set; a table has at most one such column.
func (q *querySpanExtractor) resolveFlaggedPseudoColumn(v *ast.ColumnRef, sources []tableSource, kind string, flag func(*metadata.ColumnMetadata) bool) (analysis.QuerySpanResult, error) {
	var matches []analysis.QuerySpanResult
	for _, ts := range sources {
		for _, column := range ts.GetQuerySpanResult() {
			if q.isFlaggedColumnResult(column, flag) {
				matches = append(matches, column)
				break
			}
		}
	}
	switch len(matches) {
	case 0:
		return analysis.QuerySpanResult{}, fmt.Errorf("no %s column found in scope for %q", kind, v.Column)
	case 1:
		r := matches[0]
		r.IsPlainField = true
		return r, nil
	default:
		return analysis.QuerySpanResult{}, fmt.Errorf("ambiguous %q: %d tables in scope have a %s column", v.Column, len(matches), kind)
	}
}

// isFlaggedColumnResult reports whether a table-source column is backed by
// exactly one physical column whose metadata has flag set. The lookup goes
// through the column's source resource rather than the table source itself so
// aliased tables (wrapped as PseudoTable) resolve too.
func (q *querySpanExtractor) isFlaggedColumnResult(column analysis.QuerySpanResult, flag func(*metadata.ColumnMetadata) bool) bool {
	if !column.IsPlainField || len(column.SourceColumns) != 1 {
		return false
	}
	for resource := range column.SourceColumns {
		if resource.Database == "" || resource.Table == "" || resource.Column == "" {
			return false
		}
		databaseMeta, err := q.catalog.GetDatabase(resource.Database)
		if err != nil || databaseMeta == nil {
			return false
		}
		schemaMeta := databaseMeta.GetSchema(resource.Schema)
		if schemaMeta == nil {
			return false
		}
		tableMeta := schemaMeta.GetTable(resource.Table)
		if tableMeta == nil {
			return false
		}
		for _, columnMeta := range tableMeta.GetColumns() {
			if q.isIdentifierEqual(columnMeta.Name, resource.Column) {
				return flag(columnMeta)
			}
		}
	}
	return false
}

func (*querySpanExtractor) resolveGraphPseudoColumn(v *ast.ColumnRef, sources []tableSource) (analysis.QuerySpanResult, error) {
	if len(sources) == 0 {
		return analysis.QuerySpanResult{}, fmt.Errorf("no table in scope for graph pseudo-column %q", v.Column)
	}
	if len(sources) > 1 && v.Table == "" {
		return analysis.QuerySpanResult{}, fmt.Errorf("ambiguous graph pseudo-column %q: qualify it with the table name", v.Column)
	}
	sourceColumns := make(analysis.ColumnSet)
	for _, column := range sources[0].GetQuerySpanResult() {
		sourceColumns, _ = mergeColumnSet(sourceColumns, column.SourceColumns)
	}
	// Attribute-less graph tables (CREATE TABLE ... AS EDGE with no
	// user-defined columns) contribute no catalog columns, so the union is
	// empty — and empty SourceColumns downstream means NoneMasker, the exact
	// fail-open this table-level lineage is meant to prevent. Fail closed: a
	// table-only resource would not match column-level masking rules either.
	if len(sourceColumns) == 0 {
		return analysis.QuerySpanResult{}, fmt.Errorf("cannot derive lineage for graph pseudo-column %q: table has no columns in the catalog", v.Column)
	}
	return analysis.QuerySpanResult{
		Name:          v.Column,
		SourceColumns: sourceColumns,
		IsPlainField:  false,
	}, nil
}
