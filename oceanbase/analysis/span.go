package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// ErrMixUserSystemTables reports a statement that reads user and system
// tables together.
var ErrMixUserSystemTables = analysis.ErrMixUserSystemTables

// Catalog is the synced metadata of the instance a statement runs on.
type Catalog struct {
	// ListDatabaseNames lists the instance's databases.
	ListDatabaseNames func() ([]string, error)
	// GetDatabase returns a database's metadata, or nil when the database
	// has not been synced. A nil GetDatabase means no metadata is available.
	GetDatabase func(name string) (database, error)
}

// database is one database's synced metadata. OceanBase keeps its tables and
// views in the database's single unnamed schema, which the list and get
// methods read.
type database interface {
	// Name is the database's name as the metadata spells it.
	Name() string
	// HasSchema reports whether the metadata has the unnamed schema.
	HasSchema() bool
	ListTableNames() []string
	// GetTable returns the named table, or nil.
	GetTable(name string) *metadata.TableMetadata
	ListViewNames() []string
	// GetView returns the named view, or nil.
	GetView(name string) *metadata.ViewMetadata
}

// mergeColumnSet returns the union of m and n, and whether it is larger than m.
func mergeColumnSet(m, n analysis.ColumnSet) (analysis.ColumnSet, bool) {
	r := make(analysis.ColumnSet)
	for k := range m {
		r[k] = true
	}
	for k := range n {
		if _, ok := r[k]; !ok {
			r[k] = true
		}
	}
	return r, len(r) != len(m)
}

// tableSource is a relation in scope.
type tableSource interface {
	GetTableName() string
	GetDatabaseName() string
	// GetCatalogName returns the catalog a relation of another catalog names,
	// and "" for a relation of the database the catalog models.
	GetCatalogName() string
	// GetEffectiveName returns the name a reference writes for the relation:
	// its alias when one is written, else its table name.
	GetEffectiveName() string
	// HasAlias reports whether the relation is written with an alias, which no
	// catalog qualifier can be written with.
	HasAlias() bool
	// GetQuerySpanResult returns the columns a star over the relation lists. A
	// pseudoTable and a physicalView return their own slice, which callers must
	// copy before modifying.
	GetQuerySpanResult() []analysis.QuerySpanResult
	// columns returns every column a name can resolve to, INVISIBLE ones
	// included. Callers must copy it before modifying.
	columns() []spanColumn
}

// spanColumn is one column of a relation in FROM.
type spanColumn struct {
	analysis.QuerySpanResult
	// invisible is set for a column declared INVISIBLE. A star does not list
	// it, but a NATURAL join joins on it.
	invisible bool
}

// listedColumns returns the columns a star lists.
func listedColumns(columns []spanColumn) []analysis.QuerySpanResult {
	result := make([]analysis.QuerySpanResult, 0, len(columns))
	for _, column := range columns {
		if !column.invisible {
			result = append(result, column.QuerySpanResult)
		}
	}
	return result
}

// visibleColumns returns the columns of a relation that has no INVISIBLE one.
func visibleColumns(results []analysis.QuerySpanResult) []spanColumn {
	columns := make([]spanColumn, 0, len(results))
	for _, result := range results {
		columns = append(columns, spanColumn{QuerySpanResult: result})
	}
	return columns
}

// pseudoTable is a derived relation: a CTE, a subquery or a table function.
type pseudoTable struct {
	Name string
	// DBName is the database a relation of another catalog or a database link
	// names, which a column reference to it is qualified with.
	DBName string
	// CatalogName is the catalog of a relation this catalog does not model, so
	// a reference qualified with it never binds to a local table of that name.
	CatalogName string
	// Aliased records that Name is the relation's alias, which no catalog
	// qualifier travels with.
	Aliased bool
	Columns []analysis.QuerySpanResult
}

func (p *pseudoTable) GetEffectiveName() string                       { return p.Name }
func (p *pseudoTable) HasAlias() bool                                 { return p.Aliased }
func (p *pseudoTable) GetTableName() string                           { return p.Name }
func (p *pseudoTable) GetDatabaseName() string                        { return p.DBName }
func (p *pseudoTable) GetCatalogName() string                         { return p.CatalogName }
func (p *pseudoTable) GetQuerySpanResult() []analysis.QuerySpanResult { return p.Columns }
func (p *pseudoTable) columns() []spanColumn                          { return visibleColumns(p.Columns) }

// fromTable is a relation read through an alias, or a join, which keeps the
// INVISIBLE columns of its tables.
type fromTable struct {
	// Database is the database of a table or view read through an alias,
	// which OceanBase still matches in db.alias.column; empty otherwise.
	Database string
	// Alias is empty for a join.
	Alias   string
	Columns []spanColumn
}

func (f *fromTable) GetTableName() string                           { return f.Alias }
func (f *fromTable) GetDatabaseName() string                        { return f.Database }
func (f *fromTable) GetCatalogName() string                         { return "" }
func (f *fromTable) GetEffectiveName() string                       { return f.Alias }
func (f *fromTable) HasAlias() bool                                 { return f.Alias != "" }
func (f *fromTable) GetQuerySpanResult() []analysis.QuerySpanResult { return listedColumns(f.Columns) }
func (f *fromTable) columns() []spanColumn                          { return f.Columns }

// unknownColumnsTable is a relation whose columns are known only when the query
// runs: a table read from an external location, or an expression-backed table
// collection/function without explicit output column names. A column reference
// to it resolves and inherits SourceColumns when its argument reads local columns.
type unknownColumnsTable struct {
	pseudoTable
	SourceColumns analysis.ColumnSet
	// Local marks a table-function / collection source in the local query
	// (TABLE(...), UNNEST, RB_ITERATE) whose runtime columns shadow outer query
	// tables, unlike remote/external tables which defer to known local tables.
	Local bool
}

// physicalView is a catalog view with its resolved columns.
type physicalView struct {
	Database string
	Schema   string
	Name     string
	Columns  []analysis.QuerySpanResult
}

func (p *physicalView) GetTableName() string                           { return p.Name }
func (p *physicalView) GetDatabaseName() string                        { return p.Database }
func (p *physicalView) GetCatalogName() string                         { return "" }
func (p *physicalView) GetEffectiveName() string                       { return p.Name }
func (p *physicalView) HasAlias() bool                                 { return false }
func (p *physicalView) GetQuerySpanResult() []analysis.QuerySpanResult { return p.Columns }
func (p *physicalView) columns() []spanColumn                          { return visibleColumns(p.Columns) }

// physicalTable is a catalog table; each column is its own plain source.
type physicalTable struct {
	Database string
	Schema   string
	Name     string
	Columns  []*metadata.ColumnMetadata
}

func (p *physicalTable) GetTableName() string     { return p.Name }
func (p *physicalTable) GetDatabaseName() string  { return p.Database }
func (p *physicalTable) GetCatalogName() string   { return "" }
func (p *physicalTable) GetEffectiveName() string { return p.Name }
func (p *physicalTable) HasAlias() bool           { return false }

func (p *physicalTable) GetQuerySpanResult() []analysis.QuerySpanResult {
	return listedColumns(p.columns())
}

func (p *physicalTable) columns() []spanColumn {
	result := make([]spanColumn, 0, len(p.Columns))
	for _, column := range p.Columns {
		sourceColumnSet := make(analysis.ColumnSet, 1)
		sourceColumnSet[analysis.ColumnResource{
			Database: p.Database,
			Schema:   p.Schema,
			Table:    p.Name,
			Column:   column.GetName(),
		}] = true
		result = append(result, spanColumn{
			QuerySpanResult: analysis.QuerySpanResult{
				Name:          column.GetName(),
				SourceColumns: sourceColumnSet,
				IsPlainField:  true,
			},
			invisible: column.GetIsInvisible(),
		})
	}
	return result
}
