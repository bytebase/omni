package analysis

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
)

// untracedError reports the values a statement reads that this package cannot
// trace to a column of a table the synced metadata describes, so a masking
// caller must withhold the rows the statement returns. ResolveQuerySpan sees
// one statement and the batch's temp tables as the caller carries them, which
// is why the batch's own writes and variable assignments are out of reach; see
// the package doc.
type untracedError struct {
	// Relations are the temp tables and table variables the statement reads,
	// each with an empty Column field. The batch's own statements wrote their
	// rows.
	Relations []analysis.ColumnResource
	// Variables are the local variables the statement reads, with their
	// leading @. A statement of the same batch assigned each value, from a
	// column this package did not see.
	Variables []string
}

// Error names what the statement reads that has no column lineage.
func (e *untracedError) Error() string {
	parts := make([]string, 0, 2)
	if len(e.Relations) > 0 {
		names := make([]string, 0, len(e.Relations))
		for _, relation := range e.Relations {
			names = append(names, relation.String())
		}
		slices.Sort(names)
		parts = append(parts, fmt.Sprintf("%s (whose rows the batch's own statements wrote)", strings.Join(names, ", ")))
	}
	if len(e.Variables) > 0 {
		variables := slices.Clone(e.Variables)
		slices.Sort(variables)
		parts = append(parts, fmt.Sprintf("%s (whose value a statement of the batch assigned)", strings.Join(variables, ", ")))
	}
	return "the statement's rows cannot be traced to columns: it reads " + strings.Join(parts, " and ")
}

// linkedServerError reports a statement that reads a relation on a linked
// server, or through an ad-hoc provider, whose columns the connected
// instance's metadata does not describe. It is returned as an error rather
// than carried on the span: the server, not the connected instance, resolves
// the relation, so a span without its columns would read as a statement that
// touches nothing sensitive and a masking caller would return the rows.
type linkedServerError struct {
	// Server is the linked server as written; empty for an ad-hoc provider
	// (OPENROWSET, OPENDATASOURCE).
	Server string
	// Table is the relation as written after the server, when the statement
	// names one: a four-part name's database, schema and table.
	Table string
	// PassThrough marks a call whose query text the remote server runs
	// (OPENQUERY), so the statement spells none of the columns even when it
	// names no server.
	PassThrough bool
}

// Error names the server the read goes through and why it has no lineage.
func (e *linkedServerError) Error() string {
	switch {
	case e.Table != "":
		return fmt.Sprintf("linked server %q: the connected instance's metadata does not describe %q, so the columns it returns cannot be traced", e.Server, e.Table)
	case e.Server != "":
		return fmt.Sprintf("linked server %q: a pass-through query's columns are the remote server's, so they cannot be traced", e.Server)
	case e.PassThrough:
		return "a pass-through query's columns are the remote server's, so they cannot be traced"
	default:
		return "an ad-hoc provider read's columns are the provider's, not the connected instance's, so they cannot be traced"
	}
}

// linkedTableError reports a read of server's table, named by the parts
// written after the server.
func linkedTableError(server, database, schema, table string) *linkedServerError {
	parts := slices.DeleteFunc([]string{database, schema, table}, func(part string) bool { return part == "" })
	return &linkedServerError{Server: server, Table: strings.Join(parts, ".")}
}

// linkedFunctionError reports a table function another server answers, or
// returns nil for one the connected instance does. A qualified call, such as
// dbo.[OPENROWSET](1), names a user's function.
func linkedFunctionError(fn *ast.FuncCallExpr) error {
	if fn.Name == nil || fn.Name.Schema != "" || fn.Name.Database != "" {
		return nil
	}
	switch strings.ToUpper(fn.Name.Object) {
	case "OPENQUERY":
		// A pass-through query: the columns are the remote server's, and the
		// statement spells none of them.
		return &linkedServerError{Server: rowsetServerArgument(fn), PassThrough: true}
	case "OPENROWSET":
		// An ad-hoc provider read, with no linked server to name.
		return &linkedServerError{}
	default:
		return nil
	}
}

// errMixUserSystemTables reports a statement that reads user and system
// tables together.
var errMixUserSystemTables = analysis.ErrMixUserSystemTables

// Catalog is the synced metadata of the instance a statement runs on.
type Catalog struct {
	// ListDatabaseNames lists the instance's databases.
	ListDatabaseNames func() ([]string, error)
	// GetDatabase returns a database's metadata, or nil when the database
	// has not been synced.
	GetDatabase func(name string) (Database, error)
}

// Database is one database's synced metadata.
type Database interface {
	ListSchemaNames() []string
	// GetSchema returns the named schema, or nil.
	GetSchema(name string) Schema
}

// Schema is one schema's synced metadata.
type Schema interface {
	ListTableNames() []string
	// GetTable returns the named table, or nil.
	GetTable(name string) *metadata.TableMetadata
	ListViewNames() []string
	// GetView returns the named view, or nil.
	GetView(name string) *metadata.ViewMetadata
}

// tempTable is a temp table or table variable a batch declared, keyed in
// ResolveOptions.TempTables by its name as written, such as "#t" or "@t".
type tempTable struct {
	Server   string
	Database string
	Schema   string
	Name     string
	Columns  []string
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
	GetSchemaName() string
	GetDatabaseName() string
	// GetQuerySpanResult returns the relation's columns. A pseudoTable and a
	// physicalView return their own slice, which callers must copy before
	// modifying.
	GetQuerySpanResult() []analysis.QuerySpanResult
}

// pseudoTable is a derived relation: a CTE, subquery, alias or join.
type pseudoTable struct {
	Name    string
	Columns []analysis.QuerySpanResult
}

func (p *pseudoTable) GetTableName() string                           { return p.Name }
func (*pseudoTable) GetSchemaName() string                            { return "" }
func (*pseudoTable) GetDatabaseName() string                          { return "" }
func (p *pseudoTable) GetQuerySpanResult() []analysis.QuerySpanResult { return p.Columns }

// physicalView is a catalog view with its resolved columns.
type physicalView struct {
	Database string
	Schema   string
	Name     string
	Columns  []analysis.QuerySpanResult
}

func (p *physicalView) GetTableName() string                           { return p.Name }
func (p *physicalView) GetSchemaName() string                          { return p.Schema }
func (p *physicalView) GetDatabaseName() string                        { return p.Database }
func (p *physicalView) GetQuerySpanResult() []analysis.QuerySpanResult { return p.Columns }

// physicalTable is a catalog or temp table; each column is its own plain
// source.
type physicalTable struct {
	Server   string
	Database string
	Schema   string
	Name     string
	Columns  []string
}

func (p *physicalTable) GetTableName() string    { return p.Name }
func (p *physicalTable) GetSchemaName() string   { return p.Schema }
func (p *physicalTable) GetDatabaseName() string { return p.Database }

func (p *physicalTable) GetQuerySpanResult() []analysis.QuerySpanResult {
	result := make([]analysis.QuerySpanResult, 0, len(p.Columns))
	for _, column := range p.Columns {
		sourceColumnSet := make(analysis.ColumnSet, 1)
		sourceColumnSet[analysis.ColumnResource{
			Server:   p.Server,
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
