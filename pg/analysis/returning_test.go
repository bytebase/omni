package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	omnipg "github.com/bytebase/omni/pg"
)

// TestReturningLineageOfOldAndNew pins the lineage of a RETURNING list that
// reads the target's row before or after the change, as PostgreSQL 18 lets
// it: old and new, or the aliases RETURNING WITH (...) gives them, name the
// target, unless the statement already names a relation so. A * expands the
// relation it names, and with none the relations PostgreSQL expands, in its
// order (checked on 18.7): an UPDATE's or DELETE's target and then its FROM
// or USING items, a MERGE's source and then its target. span.tsv cannot hold
// these: it reads a query's tables from a view over it, and no view holds
// INSERT, UPDATE, DELETE or MERGE.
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
		// So does a function, by its name when it has no alias.
		{"UPDATE o SET amt = 0 FROM old() RETURNING old.ssn, new.amt", [][]string{{"t.ssn"}, {"o.amt"}}},
		// So does a sampled table, by its alias.
		{"UPDATE o SET amt = 0 FROM t AS old TABLESAMPLE SYSTEM (10) RETURNING old.id, new.amt", [][]string{{"t.id"}, {"o.amt"}}},
		// And a JOIN's USING alias, whose * outputs the USING columns.
		{"UPDATE o SET amt = 0 FROM t a JOIN t b USING (ssn) AS old RETURNING old.ssn, new.amt", [][]string{{"t.ssn"}, {"o.amt"}}},
		{"UPDATE o SET amt = 0 FROM t a JOIN t b USING (ssn) AS old RETURNING old.*", [][]string{{"t.ssn"}}},
		{"MERGE INTO t USING o AS old ON t.id = old.id WHEN MATCHED THEN DELETE RETURNING old.amt, new.ssn", [][]string{{"o.amt"}, {"t.ssn"}}},
		{"MERGE INTO t USING o ON t.id = o.id WHEN MATCHED THEN DELETE RETURNING o.*", [][]string{{"o.id"}, {"o.amt"}}},
		{"MERGE INTO t USING o ON t.id = o.id WHEN MATCHED THEN DELETE RETURNING *", [][]string{{"o.id"}, {"o.amt"}, {"t.id"}, {"t.email"}, {"t.ssn"}}},
		{"MERGE INTO t USING o AS s ON t.id = s.id WHEN MATCHED THEN DELETE RETURNING s.*, old.*", [][]string{{"o.id"}, {"o.amt"}, {"t.id"}, {"t.email"}, {"t.ssn"}}},
		{"UPDATE t SET ssn = 'x' FROM o RETURNING *", [][]string{{"t.id"}, {"t.email"}, {"t.ssn"}, {"o.id"}, {"o.amt"}}},
		{"DELETE FROM t USING o RETURNING o.*", [][]string{{"o.id"}, {"o.amt"}}},
		{"INSERT INTO t VALUES (1) RETURNING *", [][]string{{"t.id"}, {"t.email"}, {"t.ssn"}}},
		// A subquery's or CTE's star outputs one column per column it has.
		{"UPDATE t SET ssn = 'x' FROM (SELECT id, amt FROM o) s RETURNING s.*, t.ssn", [][]string{{"o.id"}, {"o.amt"}, {"t.ssn"}}},
		{"WITH c AS (SELECT amt, id FROM o) UPDATE t SET ssn = 'x' FROM c RETURNING c.*", [][]string{{"o.amt"}, {"o.id"}}},
		{"DELETE FROM t USING (SELECT amt FROM o UNION SELECT ssn::numeric FROM t) s RETURNING *", [][]string{{"t.id"}, {"t.email"}, {"t.ssn"}, {"o.amt", "t.ssn"}}},
		// A join's * merges its USING columns; a data-modifying CTE's outputs
		// are its RETURNING list's.
		{"UPDATE t SET ssn = 'x' FROM o JOIN o AS o2 USING (id) RETURNING *", [][]string{{"t.id"}, {"t.email"}, {"t.ssn"}, {"o.id"}, {"o.amt"}, {"o.amt"}}},
		{"MERGE INTO t USING (o a JOIN o b USING (id)) ON t.id = a.id WHEN MATCHED THEN DELETE RETURNING *", [][]string{{"o.id"}, {"o.amt"}, {"o.amt"}, {"t.id"}, {"t.email"}, {"t.ssn"}}},
		{"WITH d AS (DELETE FROM o RETURNING o.amt, o.id) UPDATE t SET ssn = 'x' FROM d RETURNING d.*", [][]string{{"o.amt"}, {"o.id"}}},
		// The target is a table, whatever CTE shares its name.
		{"WITH t AS (SELECT id FROM o) UPDATE t SET email = email RETURNING *", [][]string{{"t.id"}, {"t.email"}, {"t.ssn"}}},
		{"WITH t AS (SELECT id FROM o) MERGE INTO t USING o ON t.id = o.id WHEN MATCHED THEN DELETE RETURNING t.*", [][]string{{"t.id"}, {"t.email"}, {"t.ssn"}}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			e := newFallbackTestExtractor(t)
			stmts, err := omnipg.Parse(tc.statement)
			require.NoError(t, err)
			accesses := analysis.ColumnSet{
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
// change, in a quoted SQL body and in PL/pgSQL, and of one whose MERGE
// returns its source's row.
func TestGetQuerySpanOldAndNewInFunctionBodies(t *testing.T) {
	schema := healthySchema()
	schema.Schemas[0].Functions = []*metadatapb.FunctionMetadata{
		{Name: "old_sql", Definition: "CREATE FUNCTION public.old_sql() RETURNS SETOF text LANGUAGE sql AS $$ UPDATE t SET ssn = email FROM o WHERE o.id = t.id RETURNING old.ssn $$"},
		{Name: "merge_source", Definition: "CREATE FUNCTION public.merge_source() RETURNS TABLE(i int, a numeric) LANGUAGE sql AS $$ MERGE INTO t USING o ON t.id = o.id WHEN MATCHED THEN DELETE RETURNING o.* $$"},
		{Name: "subquery_star", Definition: "CREATE FUNCTION public.subquery_star() RETURNS TABLE(i int, a numeric, secret text) LANGUAGE sql AS $$ UPDATE t SET email = t.email FROM (SELECT id, amt FROM o) s RETURNING s.*, t.ssn $$"},
		{Name: "merge_join", Definition: "CREATE FUNCTION public.merge_join() RETURNS TABLE(i int, a1 numeric, a2 numeric, ti int, te text, ts text) LANGUAGE sql AS $$ MERGE INTO t USING (o a JOIN o b USING (id)) ON t.id = a.id WHEN MATCHED THEN DELETE RETURNING * $$"},
		{Name: "cte_named_target", Definition: "CREATE FUNCTION public.cte_named_target() RETURNS TABLE(i int, e text, s text) LANGUAGE sql AS $$ WITH t AS (SELECT id FROM o) UPDATE t SET email = email RETURNING * $$"},
		{Name: "old_pl", Definition: "CREATE FUNCTION public.old_pl() RETURNS text LANGUAGE plpgsql AS $$ DECLARE v text; BEGIN UPDATE t SET ssn = email WHERE id = 1 RETURNING WITH (OLD AS p) p.ssn INTO v; RETURN v; END; $$"},
	}
	for _, tc := range []struct {
		statement string
		want      []string
	}{
		{"SELECT old_sql() AS x", []string{"t.ssn"}},
		{"SELECT old_pl() AS x", []string{"t.ssn"}},
		{"SELECT r.a FROM merge_source() r", []string{"o.amt"}},
		{"SELECT r.secret FROM subquery_star() r", []string{"t.ssn"}},
		{"SELECT r.ts FROM merge_join() r", []string{"t.ssn"}},
		{"SELECT r.s FROM cte_named_target() r", []string{"t.ssn"}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			span := spanFor(t, tc.statement, schema)
			require.Len(t, span.Results, 1)
			require.Equal(t, tc.want, predicateColumnNames(span.Results[0].SourceColumns))
		})
	}
}
