package analysis

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// sqlBodyOracleSchema holds functions with SQL-standard bodies, BEGIN ATOMIC
// and RETURN, that read t and o in their results, their conditions and a
// statement before the last.
const sqlBodyOracleSchema = `
CREATE TABLE t (id int, email text, ssn text);
CREATE TABLE o (id int, amt numeric);
CREATE FUNCTION atomic_select() RETURNS TABLE(a int, b text) LANGUAGE sql
    BEGIN ATOMIC SELECT id, email FROM t WHERE ssn <> ''; END;
CREATE FUNCTION atomic_two(x int) RETURNS TABLE(a numeric) LANGUAGE sql
    BEGIN ATOMIC INSERT INTO o (id) VALUES (x); SELECT o.amt FROM o JOIN t USING (id); END;
CREATE FUNCTION atomic_return() RETURNS text LANGUAGE sql
    BEGIN ATOMIC RETURN (SELECT email FROM t WHERE id = 1); END;
CREATE FUNCTION return_scalar() RETURNS text LANGUAGE sql
    RETURN (SELECT ssn FROM t LIMIT 1);
`

// TestSQLStandardBodyLineageMatchesPostgres resolves calls of functions whose
// bodies are SQL-standard ones, defined as a sync reads them from PostgreSQL
// 18 (pg_get_functiondef under an empty search_path). PostgreSQL states no
// origin for a function's result columns, but it records each relation and
// column such a body reads in pg_depend: the relations the span reads are
// those, and every column it names in a result or a condition is one of
// them. Each result's lineage is the body's last statement's.
func TestSQLStandardBodyLineageMatchesPostgres(t *testing.T) {
	ctx := context.Background()
	conn, err := testcontainer.OpenRole(t, testcontainer.PG18).Conn(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	_, err = conn.ExecContext(ctx, sqlBodyOracleSchema)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, "SET search_path = ''")
	require.NoError(t, err)

	rows, err := conn.QueryContext(ctx, `SELECT p.proname, pg_catalog.pg_get_functiondef(p.oid)
		FROM pg_catalog.pg_proc p WHERE p.pronamespace = 'public'::pg_catalog.regnamespace ORDER BY 1`)
	require.NoError(t, err)
	var functions []*metadatapb.FunctionMetadata
	for rows.Next() {
		var name, definition string
		require.NoError(t, rows.Scan(&name, &definition))
		functions = append(functions, &metadatapb.FunctionMetadata{Name: name, Definition: definition})
	}
	require.NoError(t, rows.Err())
	rows.Close()

	rows, err = conn.QueryContext(ctx, `SELECT p.proname, c.relname, a.attname
		FROM pg_catalog.pg_depend d
		JOIN pg_catalog.pg_proc p ON p.oid = d.objid
		JOIN pg_catalog.pg_class c ON c.oid = d.refobjid
		JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
		WHERE d.classid = 'pg_catalog.pg_proc'::pg_catalog.regclass AND d.refclassid = 'pg_catalog.pg_class'::pg_catalog.regclass
			AND p.pronamespace = 'public'::pg_catalog.regnamespace`)
	require.NoError(t, err)
	tablesRead := map[string][]string{}
	columnsRead := map[string][]string{}
	for rows.Next() {
		var fn, table, column string
		require.NoError(t, rows.Scan(&fn, &table, &column))
		if !slices.Contains(tablesRead[fn], "db.public."+table) {
			tablesRead[fn] = append(tablesRead[fn], "db.public."+table)
		}
		columnsRead[fn] = append(columnsRead[fn], "db.public."+table+"."+column)
	}
	require.NoError(t, rows.Err())
	rows.Close()

	schema := &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Name: "public",
			Tables: []*metadatapb.TableMetadata{
				{Name: "t", Columns: []*metadatapb.ColumnMetadata{column("id", "integer"), column("email", "text"), column("ssn", "text")}},
				{Name: "o", Columns: []*metadatapb.ColumnMetadata{column("id", "integer"), column("amt", "numeric")}},
			},
			Functions: functions,
		}},
	}
	for _, tc := range []struct {
		statement, function string
		lineage             [][]string
	}{
		{"SELECT * FROM atomic_select()", "atomic_select", [][]string{{"db.public.t.id"}, {"db.public.t.email"}}},
		{"SELECT * FROM atomic_two(1)", "atomic_two", [][]string{{"db.public.o.amt"}}},
		{"SELECT atomic_return()", "atomic_return", [][]string{{"db.public.t.email"}}},
		{"SELECT return_scalar()", "return_scalar", [][]string{{"db.public.t.ssn"}}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			span, functionTables := spanWithFunctionTables(t, tc.statement, schema)
			var lineage [][]string
			named := columnNames(span.PredicateColumns)
			for _, r := range span.Results {
				lineage = append(lineage, columnNames(r.SourceColumns))
				named = append(named, columnNames(r.SourceColumns)...)
			}
			require.Equal(t, tc.lineage, lineage)
			require.ElementsMatch(t, tablesRead[tc.function], columnNames(functionTables), "the relations PostgreSQL records the body reading")
			for _, col := range named {
				require.Contains(t, columnsRead[tc.function], col, "a column PostgreSQL records the body reading")
			}
		})
	}
}
