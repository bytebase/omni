package analysis

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/catalog"
	"github.com/bytebase/omni/pg/parser"
)

// protoDatabase answers Database lookups from a metadata proto, matching
// names exactly as Bytebase does for PostgreSQL.
type protoDatabase struct {
	metadata *metadatapb.DatabaseSchemaMetadata
}

func (d *protoDatabase) Metadata() *metadatapb.DatabaseSchemaMetadata { return d.metadata }

func (d *protoDatabase) schema(name string) *metadatapb.SchemaMetadata {
	for _, schema := range d.metadata.GetSchemas() {
		if schema.GetName() == name {
			return schema
		}
	}
	return nil
}

func (d *protoDatabase) GetTable(schema, table string) *metadatapb.TableMetadata {
	for _, t := range d.schema(schema).GetTables() {
		if t.GetName() == table || hasPartition(t.GetPartitions(), table) {
			return t
		}
	}
	return nil
}

func hasPartition(partitions []*metadatapb.TablePartitionMetadata, name string) bool {
	for _, partition := range partitions {
		if partition.GetName() == name || hasPartition(partition.GetSubpartitions(), name) {
			return true
		}
	}
	return false
}

func (d *protoDatabase) SearchRelation(searchPath []string, name string) (string, string) {
	for _, schemaName := range searchPath {
		schema := d.schema(schemaName)
		if schema == nil {
			continue
		}
		if d.GetTable(schemaName, name) != nil {
			return schemaName, name
		}
		for _, view := range schema.GetViews() {
			if view.GetName() == name {
				return schemaName, name
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if view.GetName() == name {
				return schemaName, name
			}
		}
		for _, table := range schema.GetExternalTables() {
			if table.GetName() == name {
				return schemaName, name
			}
		}
		for _, sequence := range schema.GetSequences() {
			if sequence.GetName() == name {
				return schemaName, name
			}
		}
	}
	return "", ""
}

func (d *protoDatabase) SearchFunctions(searchPath []string, name string) []*metadatapb.FunctionMetadata {
	var functions []*metadatapb.FunctionMetadata
	for _, schemaName := range searchPath {
		for _, function := range d.schema(schemaName).GetFunctions() {
			if strings.EqualFold(function.GetName(), name) {
				functions = append(functions, function)
			}
		}
	}
	return functions
}

// testCatalog serves the given databases; any other name fails the lookup.
func testCatalog(databases ...*metadatapb.DatabaseSchemaMetadata) Catalog {
	return Catalog{GetDatabase: func(name string) (database, error) {
		for _, database := range databases {
			if database.GetName() == name {
				return &protoDatabase{metadata: database}, nil
			}
		}
		return nil, errors.New("database not found")
	}}
}

func spanFor(t *testing.T, statement string, metadata *metadatapb.DatabaseSchemaMetadata) *analysis.ResolvedSpan {
	t.Helper()
	span, _ := spanWithFunctionTables(t, statement, metadata)
	return span
}

// spanWithFunctionTables returns statement's span and the tables the bodies of
// the functions it calls read, and holds the statement's access to the span.
func spanWithFunctionTables(t *testing.T, statement string, metadata *metadatapb.DatabaseSchemaMetadata) (*analysis.ResolvedSpan, analysis.ColumnSet) {
	t.Helper()
	e := newQuerySpanExtractor(metadata.GetName(), nil, testCatalog(metadata))
	span, err := e.getQuerySpan(context.Background(), statement)
	require.NoError(t, err)
	access, err := newQuerySpanExtractor(metadata.GetName(), nil, testCatalog(metadata)).resolveAccess(statement)
	checkAccess(t, statement, span, access, err)
	return span, e.funcSourceColumns
}

func column(name, typ string) *metadatapb.ColumnMetadata {
	return &metadatapb.ColumnMetadata{Name: name, Type: typ}
}

func healthySchema() *metadatapb.DatabaseSchemaMetadata {
	return &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Name: "public",
			Tables: []*metadatapb.TableMetadata{
				{Name: "t", Columns: []*metadatapb.ColumnMetadata{column("id", "int4"), column("email", "text"), column("ssn", "text")}},
				{Name: "o", Columns: []*metadatapb.ColumnMetadata{column("id", "int4"), column("amt", "numeric")}},
			},
			Views: []*metadatapb.ViewMetadata{{
				Name:       "v",
				Definition: "SELECT id, email FROM public.t",
				Columns:    []*metadatapb.ColumnMetadata{column("id", "int4"), column("email", "text")},
			}},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{{
				Name:       "mv",
				Definition: "SELECT id, ssn FROM public.t",
				DependencyColumns: []*metadatapb.DependencyColumn{
					{Schema: "public", Table: "t", Column: "id"},
					{Schema: "public", Table: "t", Column: "ssn"},
				},
			}},
		}},
	}
}

// A table with no columns models a snapshot from a sync before #20581.
func degradedSchema() *metadatapb.DatabaseSchemaMetadata {
	return &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Name:   "public",
			Tables: []*metadatapb.TableMetadata{{Name: "t"}},
		}},
	}
}

func degradedViewSchema() *metadatapb.DatabaseSchemaMetadata {
	return &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Name:   "public",
			Tables: []*metadatapb.TableMetadata{{Name: "t"}},
			Views:  []*metadatapb.ViewMetadata{{Name: "v", Definition: "SELECT id, email FROM public.t"}},
		}},
	}
}

func partialSchema() *metadatapb.DatabaseSchemaMetadata {
	return &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Name:   "public",
			Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: []*metadatapb.ColumnMetadata{column("email", "text"), column("ssn", "text")}}},
		}},
	}
}

func columnNames(columns analysis.ColumnSet) []string {
	names := []string{}
	for column := range columns {
		names = append(names, column.String())
	}
	slices.Sort(names)
	return names
}

func TestQuerySpanLineage(t *testing.T) {
	span := spanFor(t, "SELECT t.id, upper(t.email) AS e, o.amt FROM t JOIN o ON o.id = t.id WHERE t.ssn = '1'", healthySchema())
	require.Equal(t, analysis.Select, span.Type)
	require.False(t, span.ExplainAnalyze)
	require.Equal(t, []string{"db.public.o", "db.public.t"}, columnNames(span.SourceColumns))
	require.Equal(t, []string{"db.public.o.id", "db.public.t.id", "db.public.t.ssn"}, columnNames(span.PredicateColumns))
	require.Nil(t, span.UnresolvedColumnsError)
	require.Len(t, span.Results, 3)
	want := []struct {
		name    string
		sources []string
		plain   bool
	}{
		{"id", []string{"db.public.t.id"}, true},
		{"e", []string{"db.public.t.email"}, false},
		{"amt", []string{"db.public.o.amt"}, true},
	}
	for i, w := range want {
		require.Equal(t, w.name, span.Results[i].Name)
		require.Equal(t, w.sources, columnNames(span.Results[i].SourceColumns))
		require.Equal(t, w.plain, span.Results[i].IsPlainField, w.name)
	}
}

// Each CTE reads the one before it twice, so the check must not walk a CTE's
// output again for every path that reaches it.
func TestQuerySpanPlainFieldOfChainedCTEs(t *testing.T) {
	ctes := []string{"c0 AS (SELECT id FROM t)"}
	for i := 1; i < 30; i++ {
		ctes = append(ctes, fmt.Sprintf("c%d AS (SELECT id FROM c%d UNION ALL SELECT id FROM c%d)", i, i-1, i-1))
	}
	statement := "WITH " + strings.Join(ctes, ", ") + " SELECT id FROM c29"
	span := spanFor(t, statement, healthySchema())
	require.Len(t, span.Results, 1)
	require.True(t, span.Results[0].IsPlainField)
}

func TestQuerySpanPlainFields(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      []bool
	}{
		{"SELECT *, id AS x FROM t", []bool{true, true, true, true}},
		{"SELECT t.*, t.id AS x FROM t", []bool{true, true, true, true}},
		{"SELECT t.*, t.ssn AS x, t.email FROM t", []bool{true, true, true, true, true}},
		{"SELECT s.*, s.id AS x FROM (SELECT id, ssn FROM t) s", []bool{true, true, true}},
		{"SELECT *, id::text FROM t", []bool{true, true, true, false}},
		{"SELECT s.e FROM (SELECT id::text AS e FROM t) s", []bool{false}},
		{"SELECT e FROM (SELECT email AS e FROM t)", []bool{true}},
		{"SELECT a.e, b.e FROM (SELECT email AS e FROM t) a, (SELECT upper(email) AS e FROM t) b", []bool{true, false}},
		{"WITH c AS (SELECT email FROM t) SELECT email FROM c UNION ALL SELECT email FROM c", []bool{true}},
		{"WITH c AS (SELECT email FROM t) SELECT x.email FROM (SELECT email FROM c) x", []bool{true}},
		{"WITH c AS (SELECT id::text AS email FROM t) SELECT email FROM c", []bool{false}},
		{"SELECT email FROM t EXCEPT SELECT upper(email) FROM t", []bool{false}},
		{"SELECT s.e FROM t, LATERAL (SELECT t.email AS e) s", []bool{true}},
		{"SELECT j.email FROM (t JOIN o ON o.id = t.id) j", []bool{true}},
		{"SELECT id FROM t FULL JOIN o USING (id)", []bool{false}},
		{"SELECT t FROM t", []bool{false}},
		{"WITH RECURSIVE c(x) AS (SELECT email FROM t UNION ALL SELECT x FROM c) SELECT x FROM c", []bool{true}},
		{"WITH RECURSIVE c(x) AS (SELECT email FROM t UNION ALL SELECT upper(x) FROM c) SELECT x FROM c", []bool{false}},
		{"SELECT o.*, t.* FROM t, o", []bool{true, true, true, true, true}},
		{"SELECT a.*, b.* FROM t a JOIN t b ON a.id = b.id", []bool{true, true, true, true, true, true}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			span := spanFor(t, tc.statement, healthySchema())
			var got []bool
			for _, result := range span.Results {
				got = append(got, result.IsPlainField)
			}
			require.Equal(t, tc.want, got)
		})
	}
}

// Without ThroughViews lineage stops at the view, as PostgreSQL's result
// metadata does.
func TestQuerySpanStopsAtViews(t *testing.T) {
	span := spanFor(t, "SELECT email FROM v", healthySchema())
	require.Equal(t, []string{"db.public.v"}, columnNames(span.SourceColumns))
	require.Len(t, span.Results, 1)
	require.Equal(t, []string{"db.public.v.email"}, columnNames(span.Results[0].SourceColumns))

	span = spanFor(t, "SELECT ssn FROM mv", healthySchema())
	require.Len(t, span.Results, 1)
	require.Equal(t, []string{"db.public.mv.ssn"}, columnNames(span.Results[0].SourceColumns))
}

// A view's columns take the names its synced columns have, which
// CockroachDB's stored definition leaves out of CREATE VIEW v (a, b).
func TestQuerySpanViewColumnNames(t *testing.T) {
	meta := healthySchema()
	meta.Schemas[0].Views = append(meta.Schemas[0].Views, &metadatapb.ViewMetadata{
		Name:       "renamed",
		Definition: "SELECT id, email FROM db.public.t",
		Columns:    []*metadatapb.ColumnMetadata{column("cid", "int4"), column("mail", "text")},
	})
	span := spanFor(t, "SELECT * FROM renamed", meta)
	require.Len(t, span.Results, 2)
	require.Equal(t, "cid", span.Results[0].Name)
	require.Equal(t, []string{"db.public.renamed.mail"}, columnNames(span.Results[1].SourceColumns))
}

// An invisible column, as CockroachDB's hidden rowid, is left out of * and
// of a join's columns, and its name still reaches it.
func TestQuerySpanHiddenColumns(t *testing.T) {
	meta := healthySchema()
	meta.Schemas[0].Tables = append(meta.Schemas[0].Tables, &metadatapb.TableMetadata{Name: "h", Columns: []*metadatapb.ColumnMetadata{
		column("a", "int4"),
		{Name: "rowid", Type: "int8", IsInvisible: true},
		column("b", "text"),
	}})
	names := func(span *analysis.ResolvedSpan) []string {
		var out []string
		for _, r := range span.Results {
			out = append(out, r.Name)
		}
		return out
	}
	require.Equal(t, []string{"a", "b"}, names(spanFor(t, "SELECT * FROM h", meta)))
	require.Equal(t, []string{"a", "b", "id", "amt"}, names(spanFor(t, "SELECT * FROM h JOIN o ON o.id = h.a", meta)))
	require.Equal(t, []string{"a", "b", "id", "amt"}, names(spanFor(t, "SELECT * FROM h NATURAL JOIN o", meta)))
	span := spanFor(t, "SELECT x.rowid, b FROM h x", meta)
	require.Len(t, span.Results, 2)
	require.Equal(t, []string{"db.public.h.rowid"}, columnNames(span.Results[0].SourceColumns))
	require.Equal(t, []string{"db.public.h.b"}, columnNames(span.Results[1].SourceColumns))
}

func TestQuerySpanAliasedJoinPlainField(t *testing.T) {
	span := spanFor(t, "SELECT * FROM (t CROSS JOIN o) j", healthySchema())
	require.Len(t, span.Results, 5)
	for _, r := range span.Results {
		require.True(t, r.IsPlainField, "expected IsPlainField=true for %s", r.Name)
	}
}

// A FROM item's alias column list renames its first columns, so a renamed
// column still reads the column beneath it.
func TestQuerySpanColumnAliases(t *testing.T) {
	type result struct {
		name    string
		sources []string
	}
	for _, tc := range []struct {
		statement  string
		fallback   bool
		results    []result
		predicates []string
	}{
		{statement: "SELECT v.x FROM (SELECT ssn FROM t) v(x)", results: []result{{"x", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT x, email FROM (SELECT ssn, email FROM t) v(x)", results: []result{{"x", []string{"db.public.t.ssn"}}, {"email", []string{"db.public.t.email"}}}},
		{statement: "SELECT * FROM (SELECT ssn, email FROM t) v(x)", results: []result{{"x", []string{"db.public.t.ssn"}}, {"email", []string{"db.public.t.email"}}}},
		{statement: "SELECT v.x FROM (SELECT ssn FROM t) v(x) WHERE v.x = '1'", results: []result{{"x", []string{"db.public.t.ssn"}}}, predicates: []string{"db.public.t.ssn"}},
		{statement: "SELECT x FROM t AS v(x)", results: []result{{"x", []string{"db.public.t.id"}}}},
		{statement: "SELECT v.x FROM t AS v(x, y) WHERE y = 'a'", results: []result{{"x", []string{"db.public.t.id"}}}, predicates: []string{"db.public.t.email"}},
		{statement: "WITH c AS (SELECT ssn FROM t) SELECT x FROM c AS v(x)", results: []result{{"x", []string{"db.public.t.ssn"}}}},
		// * over an unknown function sends these to the parse-tree fallback,
		// which expands each star in place, taking the function to return
		// one column.
		{statement: "SELECT *, v.x FROM (SELECT ssn FROM t) v(x) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, x FROM (SELECT ssn FROM t) v(x) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.e FROM (SELECT ssn AS e FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"e", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"e", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.b FROM (SELECT * FROM t) v(a, b) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"a", []string{"db.public.t.id"}}, {"b", []string{"db.public.t.email"}}, {"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"b", []string{"db.public.t.email"}}}},
		{statement: "SELECT *, v.x FROM (SELECT ssn FROM t UNION SELECT email FROM t) v(x) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.t.email", "db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.t.email", "db.public.t.ssn"}}}},
		{statement: "SELECT *, v.x FROM (SELECT o.amt FROM t JOIN o ON o.id = t.id) v(x) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.o.amt"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.o.amt"}}}, predicates: []string{"db.public.o.id", "db.public.t.id"}},
		{statement: "SELECT *, v.x FROM t AS v(x) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.t.id"}}, {"email", []string{"db.public.t.email"}}, {"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.t.id"}}}},
		{statement: "SELECT *, v.x FROM (SELECT ssn FROM t) v(x) CROSS JOIN unknown_rows() u WHERE v.x = '1'", fallback: true, results: []result{{"x", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.t.ssn"}}}, predicates: []string{"db.public.t.ssn"}},
		{statement: "SELECT * FROM (SELECT ssn, email FROM t) v(x) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.t.ssn"}}, {"email", []string{"db.public.t.email"}}, {"unknown_rows", []string{}}}},
		{statement: "SELECT *, v.ssn FROM (SELECT greatest(ssn, '') AS ssn FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.x FROM (SELECT ROW(ssn, email) AS x FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.t.email", "db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.t.email", "db.public.t.ssn"}}}},
		{statement: "SELECT *, v.d FROM (SELECT * FROM o JOIN t USING (id)) v(a, b, c, d) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"a", []string{"db.public.o.id", "db.public.t.id"}}, {"b", []string{"db.public.o.amt"}}, {"c", []string{"db.public.t.email"}}, {"d", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"d", []string{"db.public.t.ssn"}}}, predicates: []string{"db.public.o.id", "db.public.t.id"}},
		{statement: "SELECT *, v.d FROM (SELECT * FROM o NATURAL JOIN t) v(a, b, c, d) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"a", []string{"db.public.o.id", "db.public.t.id"}}, {"b", []string{"db.public.o.amt"}}, {"c", []string{"db.public.t.email"}}, {"d", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"d", []string{"db.public.t.ssn"}}}, predicates: []string{"db.public.o.amt", "db.public.o.id", "db.public.t.email", "db.public.t.id", "db.public.t.ssn"}},
		{statement: "SELECT * FROM o JOIN t USING (id) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"id", []string{"db.public.o.id", "db.public.t.id"}}, {"amt", []string{"db.public.o.amt"}}, {"email", []string{"db.public.t.email"}}, {"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}}, predicates: []string{"db.public.o.id", "db.public.t.id"}},
		{statement: "SELECT *, v.ssn FROM (SELECT j.ssn FROM (t CROSS JOIN (SELECT 1 AS k) x) j) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT j.ssn, j.b FROM (t JOIN o USING (id)) AS j(a, b)", results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"b", []string{"db.public.t.email"}}}, predicates: []string{"db.public.o.id", "db.public.t.id"}},
		{statement: "SELECT *, j.ssn, j.b FROM (t JOIN o USING (id)) AS j(a, b) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"a", []string{"db.public.o.id", "db.public.t.id"}}, {"b", []string{"db.public.t.email"}}, {"ssn", []string{"db.public.t.ssn"}}, {"amt", []string{"db.public.o.amt"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}, {"b", []string{"db.public.t.email"}}}, predicates: []string{"db.public.o.id", "db.public.t.id"}},
		{statement: "SELECT *, v.ssn FROM (SELECT j.* FROM (t CROSS JOIN (SELECT 1 AS k) x) j) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"id", []string{"db.public.t.id"}}, {"email", []string{"db.public.t.email"}}, {"ssn", []string{"db.public.t.ssn"}}, {"k", []string{}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.ssn FROM (SELECT ssn IN (SELECT ''::text) AS ssn FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: `SELECT *, v.ssn FROM (SELECT email AS "SSN", ssn FROM t) v CROSS JOIN unknown_rows() u`, fallback: true, results: []result{{"SSN", []string{"db.public.t.SSN", "db.public.t.email"}}, {"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.j FROM (SELECT json_object(ssn : 1) AS j FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"j", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"j", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT JSON_OBJECT('x': t.email, 'j': JSON_ARRAY(SELECT t.ssn)) AS j FROM t", results: []result{{"j", []string{"db.public.t.email", "db.public.t.ssn"}}}},
		{statement: "SELECT 1 AS n FROM XMLTABLE('/r' PASSING (SELECT '<r/>'::xml FROM t WHERE ssn <> '') COLUMNS x text) AS xt", results: []result{{"n", []string{}}}, predicates: []string{"db.public.t.ssn"}},
		{statement: "SELECT *, v.ssn FROM (SELECT (SELECT ssn FROM t UNION ALL SELECT ssn FROM t LIMIT 1) AS ssn FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.id FROM (SELECT id FROM t) v CROSS JOIN o CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"id", []string{"db.public.t.id"}}, {"id", []string{"db.public.o.id"}}, {"amt", []string{"db.public.o.amt"}}, {"unknown_rows", []string{}}, {"id", []string{"db.public.t.id"}}}},
		{statement: "SELECT *, v.x FROM o CROSS JOIN LATERAL (SELECT amt AS x FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"id", []string{"db.public.o.id"}}, {"amt", []string{"db.public.o.amt"}}, {"x", []string{"db.public.o.amt"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.o.amt"}}}},
		{statement: "WITH c AS (SELECT ssn FROM t) SELECT *, v.ssn FROM (SELECT ssn FROM c) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "WITH c AS (SELECT ssn FROM t) SELECT *, ssn FROM c CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.ssn FROM (SELECT (SELECT * FROM (SELECT ssn FROM t) s LIMIT 1) AS ssn FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.ssn FROM t x(id, email, secret) CROSS JOIN LATERAL (SELECT x.secret AS ssn FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"id", []string{"db.public.t.id"}}, {"email", []string{"db.public.t.email"}}, {"secret", []string{"db.public.t.ssn"}}, {"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.ssn FROM (SELECT ssn FROM t EXCEPT SELECT email FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}, predicates: []string{"db.public.t.email", "db.public.t.ssn"}},
		{statement: "SELECT *, v.x FROM (SELECT (SELECT ssn FROM t EXCEPT SELECT email FROM t) AS x) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.t.ssn"}}}, predicates: []string{"db.public.t.email", "db.public.t.ssn"}},
		{statement: "SELECT *, to_jsonb(v) AS j FROM (SELECT o.amt, t.ssn FROM t JOIN o ON o.id = t.id) v(x) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.o.amt"}}, {"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"j", []string{"db.public.o.amt", "db.public.t.ssn"}}}, predicates: []string{"db.public.o.id", "db.public.t.id"}},
		{statement: "SELECT *, v.ssn FROM (SELECT (SELECT s.ssn FROM (SELECT t.ssn) s) AS ssn FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, (SELECT v.ssn FROM o x LIMIT 1) AS s, v.ssn FROM t x CROSS JOIN LATERAL (SELECT x.ssn FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"id", []string{"db.public.t.id"}}, {"email", []string{"db.public.t.email"}}, {"ssn", []string{"db.public.t.ssn"}}, {"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"s", []string{"db.public.t.ssn"}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.ssn FROM (SELECT public.t.ssn FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.ssn FROM (SELECT ssn::text FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, ssn::text, 1::int4 FROM t CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"id", []string{"db.public.t.id"}}, {"email", []string{"db.public.t.email"}}, {"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}, {"int4", []string{}}}},
		{statement: "SELECT *, v.ssn FROM (SELECT (WITH c AS (SELECT ssn FROM t) SELECT c.ssn FROM c) AS ssn FROM t) v CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"ssn", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT *, v.x FROM (WITH c AS (SELECT ssn FROM t) SELECT * FROM c) v(x) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}, {"x", []string{"db.public.t.ssn"}}}},
		{statement: "SELECT * FROM t AS v(x) CROSS JOIN unknown_rows() u", fallback: true, results: []result{{"x", []string{"db.public.t.id"}}, {"email", []string{"db.public.t.email"}}, {"ssn", []string{"db.public.t.ssn"}}, {"unknown_rows", []string{}}}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			nodes, err := parseNodes(tc.statement)
			require.NoError(t, err)
			_, err = newFallbackTestExtractor(t).analyzeSelect(nodes[0].(*ast.SelectStmt))
			require.Equal(t, tc.fallback, err != nil, "analysis error: %v", err)

			span := spanFor(t, tc.statement, healthySchema())
			var got []result
			for _, r := range span.Results {
				got = append(got, result{r.Name, columnNames(r.SourceColumns)})
			}
			require.Equal(t, tc.results, got)
			if tc.predicates == nil {
				tc.predicates = []string{}
			}
			require.Equal(t, tc.predicates, columnNames(span.PredicateColumns))
		})
	}
}

func TestQuerySpanStatements(t *testing.T) {
	testCases := []struct {
		statement string
		want      analysis.QueryType
		analyze   bool
		sources   []string
	}{
		{"INSERT INTO t (id) SELECT id FROM o", analysis.DML, false, []string{"db.public.o", "db.public.t"}},
		{"CREATE TABLE n (id int)", analysis.DDL, false, []string{}},
		{"EXPLAIN SELECT * FROM t", analysis.Explain, false, []string{"db.public.t"}},
		{"EXPLAIN ANALYZE DELETE FROM t", analysis.DML, true, []string{"db.public.t"}},
		{"SELECT * FROM pg_catalog.pg_class", analysis.SelectInfoSchema, false, []string{"db.pg_catalog.pg_class"}},
		{"SELECT * FROM pg_database", analysis.SelectInfoSchema, false, []string{"db.pg_database"}},
		{"SHOW search_path", analysis.SelectInfoSchema, false, []string{}},
		{"SET search_path TO public", analysis.Select, false, []string{}},
		{"SELECT * FROM missing", analysis.Select, false, []string{}},
	}
	for _, tc := range testCases {
		t.Run(tc.statement, func(t *testing.T) {
			span := spanFor(t, tc.statement, healthySchema())
			require.Equal(t, tc.want, span.Type)
			require.Equal(t, tc.analyze, span.ExplainAnalyze)
			require.Equal(t, tc.sources, columnNames(span.SourceColumns))
		})
	}
}

func TestQuerySpanSearchPath(t *testing.T) {
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{
			{Name: "public", Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: []*metadatapb.ColumnMetadata{column("a", "int4")}}}},
			{Name: "app", Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: []*metadatapb.ColumnMetadata{column("b", "int4")}}}},
		},
	}
	span, err := newQuerySpanExtractor("db", searchPathForSelectedSchema("app", []string{"public"}), testCatalog(metadata)).getQuerySpan(context.Background(), "SELECT * FROM t")
	require.NoError(t, err)
	require.Equal(t, []string{"db.app.t"}, columnNames(span.SourceColumns))
	require.Len(t, span.Results, 1)
	require.Equal(t, "b", span.Results[0].Name)

	require.Equal(t, []string{"public"}, searchPathForSelectedSchema("", []string{"public"}))
	require.Equal(t, []string{"public"}, searchPathForSelectedSchema("public", []string{"x"}))
	require.Equal(t, []string{"app", "public"}, searchPathForSelectedSchema("app", []string{"x"}))
}

func TestQuerySpanErrors(t *testing.T) {
	resolve := func(database, statement string) error {
		_, err := newQuerySpanExtractor(database, nil, testCatalog(healthySchema())).getQuerySpan(context.Background(), statement)
		return err
	}
	var parseErr *parser.ParseError
	require.ErrorAs(t, resolve("db", "SELECT FROM WHERE"), &parseErr)
	require.EqualError(t, resolve("db", "SELECT 1; SELECT 2"), "expected exactly 1 statement, got 2")
	require.ErrorIs(t, resolve("db", "SELECT * FROM t, pg_catalog.pg_class"), errMixUserSystemTables)
	require.EqualError(t, resolve("other", "SELECT 1"), "failed to initialize catalog: failed to get database metadata for catalog init: failed to get database metadata for database: other: database not found")
}

func TestQuerySpanUnsyncedDatabase(t *testing.T) {
	unsynced := Catalog{GetDatabase: func(string) (database, error) { return nil, nil }}
	span, err := newQuerySpanExtractor("db", nil, unsynced).getQuerySpan(context.Background(), "SELECT 1 AS x")
	require.NoError(t, err)
	require.Len(t, span.Results, 1)
	require.Equal(t, "x", span.Results[0].Name)
}

func TestQuerySpanUnresolvedColumns(t *testing.T) {
	span := spanFor(t, "SELECT * FROM public.t", degradedSchema())
	require.NotNil(t, span.UnresolvedColumnsError)
	require.Equal(t, []analysis.ColumnResource{{Database: "db", Schema: "public", Table: "t"}}, span.UnresolvedColumnsError.Relations)
	require.EqualError(t, span.UnresolvedColumnsError, "the synced schema describes no columns for db.public.t")
}

func TestQuerySpanThroughAPartition(t *testing.T) {
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Name: "public",
			Tables: []*metadatapb.TableMetadata{{
				Name:       "orders",
				Columns:    []*metadatapb.ColumnMetadata{column("id", "int4"), column("ssn", "text")},
				Partitions: []*metadatapb.TablePartitionMetadata{{Name: "orders_2024"}},
			}},
		}},
	}
	span := spanFor(t, "SELECT ssn FROM orders_2024", metadata)
	require.Equal(t, []string{"db.public.orders_2024"}, columnNames(span.SourceColumns))
	require.Len(t, span.Results, 1)
}

// TestClassifyQueryTypeExplain pins how EXPLAIN is classified, which decides the
// permission an explain request needs and whether the driver will run it. The
// security-critical case is EXPLAIN ANALYZE of a write: PostgreSQL executes the
// wrapped statement, so it must classify as the write it performs, not as a
// plain EXPLAIN.
func TestClassifyQueryTypeExplain(t *testing.T) {
	testCases := []struct {
		statement string
		wantType  analysis.QueryType
		wantAlyze bool
	}{
		// Plain EXPLAIN only plans; it never executes, whatever it wraps.
		{"EXPLAIN SELECT * FROM t", analysis.Explain, false},
		{"EXPLAIN DELETE FROM t", analysis.Explain, false},
		{"EXPLAIN INSERT INTO t VALUES (1)", analysis.Explain, false},

		// EXPLAIN ANALYZE executes the wrapped statement, so it inherits its type.
		{"EXPLAIN ANALYZE SELECT * FROM t", analysis.Select, true},
		{"EXPLAIN ANALYZE DELETE FROM t", analysis.DML, true},
		{"EXPLAIN ANALYZE INSERT INTO t VALUES (1)", analysis.DML, true},
		{"EXPLAIN ANALYZE UPDATE t SET a = 1", analysis.DML, true},

		// Bare statements keep classifying as before.
		{"SELECT * FROM t", analysis.Select, false},
		{"DELETE FROM t", analysis.DML, false},
	}

	for _, tc := range testCases {
		t.Run(tc.statement, func(t *testing.T) {
			nodes, err := parseNodes(tc.statement)
			require.NoError(t, err)
			require.Len(t, nodes, 1)

			gotType, gotAnalyze := classifyQueryType(nodes[0], false /* allSystems */)
			require.Equal(t, tc.wantType, gotType)
			require.Equal(t, tc.wantAlyze, gotAnalyze)
		})
	}
}

func TestPolarDBSystemSchema(t *testing.T) {
	require.True(t, IsSystemSchema("pg_bitmapindex"))
	require.Contains(t, strings.Split(SystemSchemaWhereClause, ","), "'pg_bitmapindex'")
}

func TestBuiltinFunctions(t *testing.T) {
	functions := BuiltinFunctions()
	require.True(t, slices.IsSorted(functions))
	require.Contains(t, functions, "jsonb_build_object")
	functions[0] = "changed"
	require.NotEqual(t, "changed", BuiltinFunctions()[0], "callers get a copy")
}

func TestAppendQueryDoesNotMutateSharedStack(t *testing.T) {
	outer := &catalog.Query{}
	parent := &catalog.Query{}
	current := &catalog.Query{}
	nested := &catalog.Query{}
	queryStack := []*catalog.Query{outer, parent, current}

	nextStack := appendQuery(queryStack[:2], nested)

	if queryStack[2] != current {
		t.Fatalf("appendQuery mutated caller stack: got %p, want %p", queryStack[2], current)
	}
	if len(nextStack) != 3 || nextStack[2] != nested {
		t.Fatalf("appendQuery returned unexpected stack: %+v", nextStack)
	}
}

func TestWalkExprStopsOnSelfReferentialFunction(t *testing.T) {
	mustNotOverflow(t, func() {
		varExpr := &catalog.VarExpr{RangeIdx: 0, AttNum: 1}
		q := &catalog.Query{
			TargetList: []*catalog.TargetEntry{{
				Expr: varExpr,
			}},
			RangeTable: []*catalog.RangeTableEntry{{
				Kind: catalog.RTEFunction,
				FuncExprs: []catalog.AnalyzedExpr{&catalog.FuncCallExpr{
					Args: []catalog.AnalyzedExpr{&catalog.OpExpr{
						Left: varExpr,
						Right: &catalog.ConstExpr{
							Value: "items",
						},
					}},
				}},
			}},
		}
		extractor := newQuerySpanExtractor(testDB, []string{testSchema}, Catalog{})
		extractor.cat = catalog.New()
		extractor.walkExpr(q, q.TargetList[0].Expr, make(analysis.ColumnSet))
	})
}

func TestIsPlainOutputStopsOnCyclicSubquery(t *testing.T) {
	mustNotOverflow(t, func() {
		q := &catalog.Query{
			TargetList: []*catalog.TargetEntry{{
				Expr: &catalog.VarExpr{RangeIdx: 0, AttNum: 1},
			}},
			RangeTable: []*catalog.RangeTableEntry{{
				Kind: catalog.RTESubquery,
			}},
		}
		q.RangeTable[0].Subquery = q
		newPlainChecker().isPlainOutput([]*catalog.Query{q}, 1)
	})
}

func TestCollectPredicateColumnsStopsOnCyclicQuery(t *testing.T) {
	mustNotOverflow(t, func() {
		q := &catalog.Query{}
		q.CTEList = []*catalog.CommonTableExprQ{{Query: q}}
		extractor := newQuerySpanExtractor(testDB, []string{testSchema}, Catalog{})
		extractor.collectPredicateColumns(q)
	})
}

func TestExtractLineageStopsOnCyclicSetOp(t *testing.T) {
	mustNotOverflow(t, func() {
		q := &catalog.Query{SetOp: catalog.SetOpUnion}
		q.LArg = q
		q.RArg = &catalog.Query{TargetList: []*catalog.TargetEntry{{
			Expr: &catalog.ConstExpr{
				Value: "1",
			},
		}}}
		selStmt := &ast.SelectStmt{}
		selStmt.Larg = selStmt
		selStmt.Rarg = &ast.SelectStmt{}
		extractor := newQuerySpanExtractor(testDB, []string{testSchema}, Catalog{})
		extractor.extractLineage(q, selStmt)
	})
}

func TestResolveThroughCTEStopsOnCyclicCTE(t *testing.T) {
	mustNotOverflow(t, func() {
		cteSel := &ast.SelectStmt{
			TargetList: &ast.List{Items: []ast.Node{&ast.ResTarget{
				Name: "x",
				Val: &ast.ColumnRef{Fields: &ast.List{Items: []ast.Node{
					&ast.String{Str: "c"},
					&ast.String{Str: "x"},
				}}},
			}}},
			FromClause: &ast.List{Items: []ast.Node{&ast.RangeVar{Relname: "c"}}},
		}
		extractor := newQuerySpanExtractor(testDB, []string{testSchema}, Catalog{})
		extractor.cat = catalog.New()
		analyzer := &plpgsqlAnalyzer{
			extractor: extractor,
			scope:     newVariableScope(nil),
			cteMap:    map[string]*ast.SelectStmt{"c": cteSel},
		}
		analyzer.resolveThroughCTE(cteSel, "x", nil, make(analysis.ColumnSet))
	})
}

// ---------- helpers ----------

// testDB / testSchema are the fixed database and schema names these tests use;
// as constants they keep the call sites terse and satisfy the unparam linter.
const (
	testDB     = "db"
	testSchema = "public"
)

// noOverflowEnv marks the subprocess mustNotOverflow spawns.
const noOverflowEnv = "OMNI_TEST_NO_OVERFLOW"

// mustNotOverflow runs fn in a subprocess with a 1 MB stack, so recursion that
// does not terminate fails this test instead of taking the whole run down. The
// subprocess re-runs this same test, which then takes the fn branch.
func mustNotOverflow(t *testing.T, fn func()) {
	t.Helper()
	if os.Getenv(noOverflowEnv) == "1" {
		debug.SetMaxStack(1 << 20)
		fn()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+regexp.QuoteMeta(t.Name())+"$")
	cmd.Env = append(os.Environ(), noOverflowEnv+"=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("recursion did not terminate: %v\n%s", err, output)
	}
}

// TestRangeVarFallbackSkipsCompositeTypes proves the query-span fallback does
// not expand a standalone composite type as a FROM source — PostgreSQL
// rejects composite types as table sources.
func TestRangeVarFallbackSkipsCompositeTypes(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "public",
				CompositeTypes: []*metadatapb.CompositeTypeMetadata{
					{
						Name: "addr",
						Attributes: []*metadatapb.CompositeTypeAttribute{
							{Name: "street", Type: "text"},
						},
					},
				},
				Tables: []*metadatapb.TableMetadata{
					{
						Name: "t",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "integer"},
						},
					},
				},
			},
		},
	}

	cat := catalog.New()
	cat.SetSearchPath([]string{"public"})
	if _, err := cat.LoadMetadata(context.Background(), meta, catalog.LoadMetadataOptions{}); err != nil {
		t.Fatalf("LoadMetadata: %v", err)
	}

	e := &querySpanExtractor{
		cat:             cat,
		searchPath:      []string{"public"},
		defaultDatabase: "db",
	}
	if results := e.extractColumnsFromRangeVar(&ast.RangeVar{Schemaname: "public", Relname: "addr"}); results != nil {
		t.Errorf("composite type must not expand as a FROM source, got %d columns", len(results))
	}
	if results := e.extractColumnsFromRangeVar(&ast.RangeVar{Schemaname: "public", Relname: "t"}); len(results) != 1 {
		t.Errorf("real table must still expand, got %d columns", len(results))
	}
}

// The parse-tree fallback expands each star where it stands, so its results
// line up with the query's output by position, and gives a function in FROM
// the columns PostgreSQL does where the call says how many.
func TestFallbackExpandsStarsInPlace(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      []string
	}{
		// * over an unknown function sends each of these to the fallback.
		{"SELECT *, ssn FROM t CROSS JOIN unknown_rows() u", []string{"id", "email", "ssn", "unknown_rows", "ssn"}},
		{"SELECT ssn, * FROM t CROSS JOIN unknown_rows() u", []string{"ssn", "id", "email", "ssn", "unknown_rows"}},
		{"SELECT id, *, upper(ssn) FROM t CROSS JOIN unknown_rows() u", []string{"id", "id", "email", "ssn", "unknown_rows", "upper"}},
		{"SELECT o.*, upper(t.ssn) AS s, u.*, t.* FROM t JOIN o ON o.id = t.id CROSS JOIN unknown_rows() u", []string{"id", "amt", "s", "unknown_rows", "id", "email", "ssn"}},
		{"SELECT j.*, 1 AS k, u.* FROM (t JOIN o USING (id)) AS j(a, b) CROSS JOIN unknown_rows() u", []string{"a", "b", "ssn", "amt", "k", "unknown_rows"}},
		// A function gives one column unless the call says otherwise.
		// pg: src/backend/parser/parse_clause.c — transformRangeFunction
		{"SELECT *, ssn FROM t, generate_series(1, 2), unknown_rows() u", []string{"id", "email", "ssn", "generate_series", "unknown_rows", "ssn"}},
		{"SELECT *, ssn FROM t, unnest(ARRAY[1], ARRAY[2]) WITH ORDINALITY, unknown_rows() u", []string{"id", "email", "ssn", "unnest", "unnest", "ordinality", "unknown_rows", "ssn"}},
		{"SELECT *, ssn FROM t, ROWS FROM (unknown_rows() AS (x int, y text), unknown_one()) AS r", []string{"id", "email", "ssn", "x", "y", "unknown_one", "ssn"}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			nodes, err := parseNodes(tc.statement)
			require.NoError(t, err)
			_, err = newFallbackTestExtractor(t).analyzeSelect(nodes[0].(*ast.SelectStmt))
			require.Error(t, err, "the statement must fail analysis to reach the fallback")
			var got []string
			for _, r := range spanFor(t, tc.statement, healthySchema()).Results {
				got = append(got, r.Name)
			}
			require.Equal(t, tc.want, got)
		})
	}
}

// A function body that reaches a fallback expands its stars in place too,
// so each of the function's columns reads what its position reads.
func TestFunctionBodyFallbackExpandsStarsInPlace(t *testing.T) {
	schema := healthySchema()
	schema.Schemas[0].Functions = []*metadatapb.FunctionMetadata{
		{Name: "pf", Definition: "CREATE FUNCTION public.pf() RETURNS TABLE(a int, b text, c text, d text, e text) LANGUAGE plpgsql AS $$ BEGIN RETURN QUERY SELECT *, t.email FROM t CROSS JOIN unknown_rows() u; END; $$"},
		{Name: "sf", Definition: "CREATE FUNCTION public.sf() RETURNS TABLE(a int, b text, c text, d text, e text) LANGUAGE sql AS $$ SELECT *, t.email FROM t CROSS JOIN unknown_rows() u $$"},
		// The star over the statement's own CTE expands to its column.
		{Name: "cf", Definition: "CREATE FUNCTION public.cf() RETURNS TABLE(a int, b int, c text) LANGUAGE plpgsql AS $$ BEGIN RETURN QUERY WITH c AS (SELECT 1 AS x) SELECT c.*, u.*, t.ssn FROM t, c, unknown_rows() u; END; $$"},
	}
	byPosition := [][]string{{"db.public.t.id"}, {"db.public.t.email"}, {"db.public.t.ssn"}, {}, {"db.public.t.email"}}
	for _, tc := range []struct {
		statement string
		want      [][]string
	}{
		{"SELECT * FROM pf()", byPosition},
		{"SELECT * FROM sf()", byPosition},
		{"SELECT * FROM cf()", [][]string{{}, {}, {"db.public.t.ssn"}}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			var got [][]string
			for _, r := range spanFor(t, tc.statement, schema).Results {
				got = append(got, columnNames(r.SourceColumns))
			}
			require.Equal(t, tc.want, got)
		})
	}
}

// The ordinality column the fallback adds counts rows and reads none of the
// function's arguments.
func TestFallbackOrdinalityReadsNoArgument(t *testing.T) {
	span := spanFor(t, "SELECT u.*, x.* FROM t CROSS JOIN unnest(ARRAY[t.ssn]) WITH ORDINALITY u CROSS JOIN unknown_rows() x", healthySchema())
	var got [][]string
	for _, r := range span.Results {
		got = append(got, columnNames(r.SourceColumns))
	}
	require.Equal(t, [][]string{{"db.public.t.ssn"}, {}, {}}, got)
}

// The fallback resolves each subquery in FROM once, however many references
// reach it, so nested subqueries cost linear time, not exponential.
func TestFallbackResolvesEachSubqueryOnce(t *testing.T) {
	inner := "SELECT ssn AS a, email AS b, id AS c FROM t"
	for range 30 {
		inner = "SELECT a, b, c FROM (" + inner + ") v1, (SELECT 1 AS z) v2"
	}
	span := spanFor(t, "SELECT *, a FROM ("+inner+") v CROSS JOIN unknown_rows() u", healthySchema())
	require.Len(t, span.Results, 5) // a, b, c, unknown_rows, a
	require.Equal(t, []string{"db.public.t.ssn"}, columnNames(span.Results[0].SourceColumns))
	require.Equal(t, []string{"db.public.t.ssn"}, columnNames(span.Results[4].SourceColumns))
}

// A recursive CTE's reference to itself through an alias column list
// resolves to nothing in the fallback instead of recursing.
func TestFallbackStopsOnARecursiveCTEAliasList(t *testing.T) {
	mustNotOverflow(t, func() {
		spanFor(t, "WITH RECURSIVE c(ssn) AS (SELECT ssn FROM t UNION ALL SELECT v.ssn FROM c AS v(ssn) WHERE false) SELECT * FROM c CROSS JOIN unknown_rows() u", healthySchema())
	})
}

func TestQuerySpanWholeRowVar(t *testing.T) {
	for _, stmt := range []string{
		"SELECT to_jsonb(t1) FROM t t1",
		"SELECT row_to_json(t) FROM t",
		"SELECT to_jsonb(v) FROM (SELECT email, ssn FROM t) v",
	} {
		t.Run(stmt, func(t *testing.T) {
			span := spanFor(t, stmt, healthySchema())
			require.Len(t, span.Results, 1)
			cols := columnNames(span.Results[0].SourceColumns)
			require.Contains(t, cols, "db.public.t.email")
			require.Contains(t, cols, "db.public.t.ssn")
		})
	}

	predSpan := spanFor(t, "SELECT 1 FROM t t1 WHERE to_jsonb(t1) IS NOT NULL", healthySchema())
	require.Equal(t, []string{"db.public.t.email", "db.public.t.id", "db.public.t.ssn"}, columnNames(predSpan.PredicateColumns))
}

// A statement's target is the relation of its name, even where a CTE of the
// same name is in scope; a reference in the query reads the CTE.
func TestQuerySpanKeepsATargetACTEShadows(t *testing.T) {
	for _, statement := range []string{
		"WITH t AS (SELECT 1 AS id) UPDATE t SET email = 'x'",
		"WITH t AS (SELECT 1 AS id) DELETE FROM t",
		"WITH t AS (SELECT 1 AS id) INSERT INTO t (id) SELECT id FROM t",
		"WITH t AS (SELECT 1 AS id) MERGE INTO t USING o ON t.id = o.id WHEN MATCHED THEN DELETE",
	} {
		span := spanFor(t, statement, healthySchema())
		require.Contains(t, columnNames(span.SourceColumns), "db.public.t", statement)
	}
	span := spanFor(t, "WITH t AS (SELECT id FROM o) SELECT * FROM t", healthySchema())
	require.Equal(t, []string{"db.public.o"}, columnNames(span.SourceColumns))
}

// The columns SEARCH and CYCLE add to a recursive query hold the values of the
// columns they name, so masking those must reach them.
func TestQuerySpanSearchAndCycleColumns(t *testing.T) {
	const query = "WITH RECURSIVE x(i, s) AS (SELECT id, ssn FROM t UNION ALL SELECT i, s FROM x) SEARCH DEPTH FIRST BY s SET o CYCLE i SET c USING p SELECT o, c, p, i FROM x"
	span := spanFor(t, query, healthySchema())
	want := []struct {
		name    string
		columns []string
		plain   bool
	}{
		{"o", []string{"db.public.t.ssn"}, false},
		{"c", []string{}, false},
		{"p", []string{"db.public.t.id"}, false},
		{"i", []string{"db.public.t.id"}, true},
	}
	if len(span.Results) != len(want) {
		t.Fatalf("got %d results, want %d: %+v", len(span.Results), len(want), span.Results)
	}
	for i, w := range want {
		got := span.Results[i]
		if got.Name != w.name || got.IsPlainField != w.plain || !slices.Equal(columnNames(got.SourceColumns), w.columns) {
			t.Errorf("result %d: got %s %v plain %v, want %+v", i, got.Name, columnNames(got.SourceColumns), got.IsPlainField, w)
		}
	}
}

// A JSON_TABLE column reads the context item, the PASSING arguments and its
// own DEFAULT values.
func TestQuerySpanJSONTableColumns(t *testing.T) {
	span := spanFor(t, "SELECT jt.* FROM t, JSON_TABLE(to_jsonb(t.email), '$' PASSING t.id AS k COLUMNS (n FOR ORDINALITY, v text PATH '$', d text PATH '$.x' DEFAULT t.ssn ON EMPTY)) AS jt", healthySchema())
	var got [][]string
	var names []string
	for _, r := range span.Results {
		names = append(names, r.Name)
		got = append(got, columnNames(r.SourceColumns))
	}
	require.Equal(t, []string{"n", "v", "d"}, names)
	require.Equal(t, [][]string{{}, {"db.public.t.email", "db.public.t.id"}, {"db.public.t.email", "db.public.t.id", "db.public.t.ssn"}}, got)
}

// In the parse-tree fallback, a qualified star expands the FROM item it
// names, an unaliased function by its name; a qualifier that names none
// leaves every FROM item's columns.
func TestQuerySpanFallbackQualifiedStar(t *testing.T) {
	const jt = "JSON_TABLE('[1]'::jsonb, '$[*]' COLUMNS (v int PATH '$')) jt"
	for statement, want := range map[string][]string{
		"SELECT unnest.*, t.* FROM unnest(ARRAY['x']), t, " + jt: {"unnest", "id", "email", "ssn"},
		"SELECT jt.* FROM t, " + jt:                              {"v"},
		"SELECT nosuch.* FROM t, " + jt:                          {"id", "email", "ssn", "v"},
	} {
		var got []string
		for _, r := range spanFor(t, statement, healthySchema()).Results {
			got = append(got, r.Name)
		}
		require.Equal(t, want, got, statement)
	}
}

// In the fallback, schema.table.* expands the table of that schema, written
// with it or found through the search path.
func TestQuerySpanFallbackSchemaQualifiedStar(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadatapb.SchemaMetadata{
		{Name: "public", Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: []*metadatapb.ColumnMetadata{column("a", "int4")}}}},
		{Name: "private", Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: []*metadatapb.ColumnMetadata{column("ssn", "text")}}}},
	}}
	const jt = "JSON_TABLE('{}'::jsonb, '$' COLUMNS (v int PATH '$.x')) jt"
	for _, statement := range []string{
		"SELECT public.t.*, private.t.* FROM public.t, private.t, " + jt,
		"SELECT public.t.*, private.t.* FROM t, private.t, " + jt,
	} {
		var got []string
		for _, r := range spanFor(t, statement, meta).Results {
			got = append(got, columnNames(r.SourceColumns)...)
		}
		require.Equal(t, []string{"db.public.t.a", "db.private.t.ssn"}, got, statement)
	}
}
