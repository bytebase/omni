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
	// ListDatabaseNames lists the instance's databases. Query span does not
	// read it; prior backup does.
	ListDatabaseNames func() ([]string, error)
	// GetDatabase returns a database's metadata, or nil when the database
	// has not been synced. A nil GetDatabase means no metadata is available.
	GetDatabase func(name string) (Database, error)
}

// Database is one database's synced metadata. TiDB keeps its tables and
// views in the database's single unnamed schema, which the list and get
// methods read.
type Database interface {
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
	// GetQuerySpanResult returns the relation's columns. A pseudoTable and a
	// physicalView return their own slice, which callers must copy before
	// modifying.
	GetQuerySpanResult() []analysis.QuerySpanResult
}

// pseudoTable is a derived relation: a CTE, subquery, alias or join.
type pseudoTable struct {
	Name string
	// Database is the database of the table or view an alias names, so
	// db.alias.column resolves; empty for any other relation.
	Database string
	Columns  []analysis.QuerySpanResult
}

func (p *pseudoTable) GetTableName() string                           { return p.Name }
func (p *pseudoTable) GetDatabaseName() string                        { return p.Database }
func (p *pseudoTable) GetQuerySpanResult() []analysis.QuerySpanResult { return p.Columns }

// physicalView is a catalog view with its resolved columns.
type physicalView struct {
	Database string
	Schema   string
	Name     string
	Columns  []analysis.QuerySpanResult
}

func (p *physicalView) GetTableName() string                           { return p.Name }
func (p *physicalView) GetDatabaseName() string                        { return p.Database }
func (p *physicalView) GetQuerySpanResult() []analysis.QuerySpanResult { return p.Columns }

// physicalTable is a catalog table; each column is its own plain source.
type physicalTable struct {
	Database string
	Schema   string
	Name     string
	Columns  []string
}

func (p *physicalTable) GetTableName() string    { return p.Name }
func (p *physicalTable) GetDatabaseName() string { return p.Database }

func (p *physicalTable) GetQuerySpanResult() []analysis.QuerySpanResult {
	result := make([]analysis.QuerySpanResult, 0, len(p.Columns))
	for _, column := range p.Columns {
		sourceColumnSet := make(analysis.ColumnSet, 1)
		sourceColumnSet[analysis.ColumnResource{
			Database: p.Database,
			Schema:   p.Schema,
			Table:    p.Name,
			Column:   column,
		}] = true
		result = append(result, analysis.QuerySpanResult{
			Name:          column,
			SourceColumns: sourceColumnSet,
			IsPlainField:  true,
		})
	}
	return result
}
