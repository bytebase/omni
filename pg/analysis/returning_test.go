package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
	omnipg "github.com/bytebase/omni/pg"
)

// TestReturningLineageOfOldAndNew pins the lineage of a RETURNING list that
// reads the target's row before or after the change, as PostgreSQL 18 lets
// it: old and new, or the aliases RETURNING WITH (...) gives them, name the
// target, unless the statement already names a relation so. span.tsv cannot
// hold these: it reads a query's tables from a view over it, and no view
// holds INSERT, UPDATE, DELETE or MERGE.
func TestReturningLineageOfOldAndNew(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      [][]string
	}{
		{"UPDATE t SET ssn = 'x' FROM o RETURNING old.id, new.ssn", [][]string{{"t.id"}, {"t.ssn"}}},
		{"DELETE FROM t USING o RETURNING WITH (OLD AS p) p.email", [][]string{{"t.email"}}},
		{"INSERT INTO t VALUES (1) RETURNING WITH (NEW AS old) old.ssn", [][]string{{"t.ssn"}}},
		{"UPDATE t SET ssn = 'x' RETURNING old", [][]string{{"t.email", "t.id", "t.ssn"}}},
		{"UPDATE t SET ssn = 'x' RETURNING WITH (OLD AS p) p.*", [][]string{{"t.id"}, {"t.email"}, {"t.ssn"}}},
		{"MERGE INTO t USING o ON t.id = o.id WHEN MATCHED THEN DELETE RETURNING old.ssn, o.amt", [][]string{{"t.ssn"}, {"o.amt"}}},
		// A relation the statement names old keeps the name.
		{"UPDATE t SET ssn = 'x' FROM o AS old RETURNING old.id", [][]string{{"o.id"}}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			e := newFallbackTestExtractor(t)
			stmts, err := omnipg.Parse(tc.statement)
			require.NoError(t, err)
			accesses := ColumnSet{
				{Database: "db", Schema: "public", Table: "t"}: true,
				{Database: "db", Schema: "public", Table: "o"}: true,
			}
			var got [][]string
			for _, set := range e.returningLineage(stmts[0].AST, accesses) {
				got = append(got, predicateColumnNames(set))
			}
			require.Equal(t, tc.want, got)
		})
	}
}

// TestGetQuerySpanOldAndNewInFunctionBodies pins the result lineage of a
// function whose RETURNING list reads the target's row before or after the
// change, in a quoted SQL body and in PL/pgSQL.
func TestGetQuerySpanOldAndNewInFunctionBodies(t *testing.T) {
	schema := healthySchema()
	schema.Schemas[0].Functions = []*metadatapb.FunctionMetadata{
		{Name: "old_sql", Definition: "CREATE FUNCTION public.old_sql() RETURNS SETOF text LANGUAGE sql AS $$ UPDATE t SET ssn = email FROM o WHERE o.id = t.id RETURNING old.ssn $$"},
		{Name: "old_pl", Definition: "CREATE FUNCTION public.old_pl() RETURNS text LANGUAGE plpgsql AS $$ DECLARE v text; BEGIN UPDATE t SET ssn = email WHERE id = 1 RETURNING WITH (OLD AS p) p.ssn INTO v; RETURN v; END; $$"},
	}
	for _, tc := range []struct {
		statement string
		want      []string
	}{
		{"SELECT old_sql() AS x", []string{"t.ssn"}},
		{"SELECT old_pl() AS x", []string{"t.ssn"}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			span := spanFor(t, tc.statement, schema)
			require.Len(t, span.Results, 1)
			require.Equal(t, tc.want, predicateColumnNames(span.Results[0].SourceColumns))
		})
	}
}
