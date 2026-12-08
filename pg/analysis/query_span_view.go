package analysis

import (
	"maps"

	"github.com/bytebase/omni/pg/catalog"
)

// throughViews adds, to every result and predicate column of span that a view
// or a materialized view holds, the columns its definition reads for it. The
// tables span accesses stay the ones the statement names.
func (e *querySpanExtractor) throughViews(span *ResolvedSpan) *ResolvedSpan {
	if span == nil || e.cat == nil {
		return span
	}
	// Walking a definition records the conditions of the functions it calls,
	// which are the view's, in e.predicateColumns, which span shares.
	predicates := maps.Clone(span.PredicateColumns)
	outputs := make(map[*catalog.Relation][]QuerySpanResult)
	for i := range span.Results {
		if span.Results[i].IsPlainField {
			span.Results[i].IsPlainField = e.plainBehindViews(span.Results[i].SourceColumns, outputs, make(map[ColumnResource]bool))
		}
		span.Results[i].SourceColumns = e.behindViews(span.Results[i].SourceColumns, outputs)
	}
	span.PredicateColumns = e.behindViews(predicates, outputs)
	return span
}

// behindViews returns set with, for each view column in it, the columns behind
// that column, following views of views. outputs caches each view's lineage.
func (e *querySpanExtractor) behindViews(set ColumnSet, outputs map[*catalog.Relation][]QuerySpanResult) ColumnSet {
	if len(set) == 0 {
		return set
	}
	result := make(ColumnSet, len(set))
	pending := make([]ColumnResource, 0, len(set))
	add := func(sources ColumnSet) {
		for resource := range sources {
			if !result[resource] {
				result[resource] = true
				pending = append(pending, resource)
			}
		}
	}
	add(set)
	for len(pending) > 0 {
		resource := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		add(e.viewColumnSources(resource, outputs))
	}
	return result
}

// plainBehindViews reports whether each view column among the sources of a
// plain result is, following views of views, a plain column of its definition.
func (e *querySpanExtractor) plainBehindViews(sources ColumnSet, outputs map[*catalog.Relation][]QuerySpanResult, seen map[ColumnResource]bool) bool {
	for resource := range sources {
		column, isView := e.viewColumn(resource, outputs)
		if !isView {
			continue
		}
		if !column.IsPlainField || seen[resource] {
			return false
		}
		seen[resource] = true
		if !e.plainBehindViews(column.SourceColumns, outputs, seen) {
			return false
		}
	}
	return true
}

// viewColumnSources returns the columns the definition of the view resource
// names reads for resource's column, or nil when resource is not a view's
// column.
func (e *querySpanExtractor) viewColumnSources(resource ColumnResource, outputs map[*catalog.Relation][]QuerySpanResult) ColumnSet {
	column, _ := e.viewColumn(resource, outputs)
	return column.SourceColumns
}

// viewColumn returns the result of the definition of the view resource names
// for resource's column, and whether resource is a view's column. A column
// whose definition cannot be read has the view's recorded dependencies as its
// sources and is not plain.
func (e *querySpanExtractor) viewColumn(resource ColumnResource, outputs map[*catalog.Relation][]QuerySpanResult) (QuerySpanResult, bool) {
	if resource.Database != e.defaultDatabase || resource.Column == "" {
		return QuerySpanResult{}, false
	}
	rel := e.cat.GetRelation(resource.Schema, resource.Table)
	if rel == nil || (rel.RelKind != 'v' && rel.RelKind != 'm') {
		return QuerySpanResult{}, false
	}
	if rel.AnalyzedQuery == nil || e.standInRelations[resource.Schema+"."+resource.Table] {
		return QuerySpanResult{SourceColumns: e.viewDependencies(resource.Schema, resource.Table)}, true
	}
	lineage, ok := outputs[rel]
	if !ok {
		lineage = e.extractLineage(rel.AnalyzedQuery, nil)
		outputs[rel] = lineage
	}
	for i, column := range rel.Columns {
		if column.Name != resource.Column {
			continue
		}
		if i >= len(lineage) {
			return QuerySpanResult{SourceColumns: e.viewDependencies(resource.Schema, resource.Table)}, true
		}
		return lineage[i], true
	}
	return QuerySpanResult{}, true
}

// viewDependencies returns the columns the sync recorded that a view or a
// materialized view depends on.
func (e *querySpanExtractor) viewDependencies(schema, name string) ColumnSet {
	meta, err := e.getDatabaseMetadata(e.defaultDatabase)
	if err != nil || meta == nil {
		return nil
	}
	result := make(ColumnSet)
	for _, s := range meta.Metadata().GetSchemas() {
		if s.GetName() != schema {
			continue
		}
		for _, v := range s.GetViews() {
			if v.GetName() == name {
				for _, dep := range v.GetDependencyColumns() {
					result[ColumnResource{Database: e.defaultDatabase, Schema: dep.GetSchema(), Table: dep.GetTable(), Column: dep.GetColumn()}] = true
				}
			}
		}
		for _, v := range s.GetMaterializedViews() {
			if v.GetName() == name {
				for _, dep := range v.GetDependencyColumns() {
					result[ColumnResource{Database: e.defaultDatabase, Schema: dep.GetSchema(), Table: dep.GetTable(), Column: dep.GetColumn()}] = true
				}
			}
		}
	}
	return result
}
