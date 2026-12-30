package parser

import (
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// TestAlterSemanticViewMaterialization covers ALTER SEMANTIC VIEW's
// materialization actions.
// https://docs.snowflake.com/en/sql-reference/sql/alter-semantic-view
func TestAlterSemanticViewMaterialization(t *testing.T) {
	sql := `ALTER SEMANTIC VIEW revenue_analysis ADD MATERIALIZATION revenue_by_customer
  WAREHOUSE = my_wh
  REFRESH_MODE = INCREMENTAL
  IMMUTABLE WHERE (order_date < '2024-01-01')
  AS
    DIMENSIONS customers.customer_name, region
    METRICS orders.total_revenue
    WHERE (amount > 0)`
	file, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	s := file.Stmts[0].(*ast.AlterSemanticViewStmt)
	if s.Action != ast.AlterSemanticViewAddMaterialization || s.Materialization.Normalize() != "REVENUE_BY_CUSTOMER" ||
		len(s.Options) != 2 || s.Options[0].Words != "MY_WH" || s.Options[1].Words != "INCREMENTAL" ||
		s.ImmutableWhere == nil || len(s.Dimensions) != 2 || len(s.Metrics) != 1 ||
		s.Where == nil || s.Loc.End != len(sql) {
		t.Fatalf("ADD: %+v", s)
	}

	for verb, action := range map[string]ast.AlterSemanticViewAction{
		"DROP":    ast.AlterSemanticViewDropMaterialization,
		"SUSPEND": ast.AlterSemanticViewSuspendMaterialization,
		"RESUME":  ast.AlterSemanticViewResumeMaterialization,
		"REFRESH": ast.AlterSemanticViewRefreshMaterialization,
	} {
		sql := "ALTER SEMANTIC VIEW db.s.sv " + verb + " MATERIALIZATION m1"
		file, err := Parse(sql)
		if err != nil {
			t.Fatalf("Parse(%q): %v", sql, err)
		}
		s := file.Stmts[0].(*ast.AlterSemanticViewStmt)
		if s.Action != action || s.Materialization.Normalize() != "M1" || s.Loc.End != len(sql) {
			t.Errorf("%q: %+v", sql, s)
		}
	}

	for _, sql := range []string{
		// A property and AS DIMENSIONS ... METRICS are required, in order.
		"ALTER SEMANTIC VIEW sv ADD MATERIALIZATION m AS DIMENSIONS d METRICS x",
		"ALTER SEMANTIC VIEW sv ADD MATERIALIZATION m WAREHOUSE = wh AS METRICS x",
		"ALTER SEMANTIC VIEW sv ADD MATERIALIZATION m WAREHOUSE = wh AS DIMENSIONS d",
		"ALTER SEMANTIC VIEW sv ADD MATERIALIZATION m WAREHOUSE = wh IMMUTABLE WHERE (a) REFRESH_MODE = AUTO AS DIMENSIONS d METRICS x",
		// The conditions are parenthesized.
		"ALTER SEMANTIC VIEW sv ADD MATERIALIZATION m WAREHOUSE = wh AS DIMENSIONS d METRICS x WHERE a > 0",
		// A materialization's name has one part.
		"ALTER SEMANTIC VIEW sv DROP MATERIALIZATION s.m",
		"ALTER SEMANTIC VIEW sv ADD MATERIALIZATION m WAREHOUSE = wh AS DIMENSIONS d, METRICS x",
		// Quoted words are not the keywords.
		`ALTER SEMANTIC VIEW sv "DROP" MATERIALIZATION m`,
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) accepted", sql)
		}
	}
}

// The forms below are the answers of a real account.
func TestSemanticView_AsServer(t *testing.T) {
	const view = "CREATE SEMANTIC VIEW a TABLES (t) "
	for _, sql := range []string{
		"CREATE SEMANTIC VIEW a",
		"CREATE OR ALTER SEMANTIC VIEW a TABLES (b AS (SELECT 1), c AS IDENTIFIER('d'), x.e PRIMARY KEY (f) UNIQUE (g) UNIQUE (h, i))",
		"CREATE SEMANTIC VIEW a TABLES (b CONSTRAINT r DISTINCT RANGE BETWEEN c AND d EXCLUSIVE WITH SYNONYMS = ('s') TAG (e = 'f') COMMENT = 'g')",
		"CREATE SEMANTIC VIEW a RELATIONSHIPS (r AS b (c) REFERENCES d (ASOF e), f REFERENCES g, h (i) REFERENCES j (BETWEEN k AND l EXCLUSIVE))",
		"CREATE SEMANTIC VIEW a VARIABLES (v, w INT DEFAULT 1 COMMENT = 's', x := 2)",
		view + "FACTS (PRIVATE t.b LABELS = (FILTER) AS c > 1, PUBLIC d AS e)",
		view + "DIMENSIONS (t.b AS c WITH SYNONYMS ('d', 'e') COMMENT = 'f' WITH CORTEX SEARCH SERVICE g.h USING i)",
		view + "METRICS (PRIVATE AS sum(b), t.c USING (r) NON ADDITIVE BY (d DESC NULLS LAST) AS sum(e))",
		view + "METRICS (b AS c OVER (), d AS sum(e) OVER (PARTITION BY EXCLUDING f ORDER BY g))",
		view + "COMMENT = 'c' AI_SQL_GENERATION 'd' AI_QUESTION_CATEGORIZATION 'e' AI_VERIFIED_QUERIES (q AS (SQL 's' VERIFIED_AT 1)) WITH EXTENSION (CA = 'x') TAG (f = 'g') COPY GRANTS",
		"ALTER SEMANTIC VIEW IF EXISTS a ADD MATERIALIZATION m z = 1, y = 2 AS DIMENSIONS b + 1 METRICS sum(c)",
		"ALTER SEMANTIC VIEW a ALTER MATERIALIZATION m SET WAREHOUSE = w",
		"ALTER SEMANTIC VIEW a ALTER MATERIALIZATION m UNSET WAREHOUSE, b",
	} {
		if loc := ast.NodeLoc(mustParseOne(t, sql)); loc.End != len(sql) {
			t.Errorf("%q: Loc = %+v", sql, loc)
		}
	}
	requireParseErrors(t,
		"CREATE SEMANTIC VIEW a TABLES ()",
		"CREATE SEMANTIC VIEW a TABLES (t,)",
		"CREATE SEMANTIC VIEW a TABLES (x.t AS b)",
		"CREATE SEMANTIC VIEW a METRICS (b AS c) TABLES (t)",
		"CREATE SEMANTIC VIEW a TABLES (t) TABLES (u)",
		view+"RELATIONSHIPS (x.b REFERENCES c)",
		view+"FACTS (b.c.d AS e)",
		view+"FACTS (b)",
		view+"METRICS (b LABELS = (FILTER) AS c)",
		view+"DIMENSIONS (b NON ADDITIVE BY (c) AS d)",
		view+"METRICS (b AS c WITH CORTEX SEARCH SERVICE d)",
		view+"COMMENT = $x",
		view+"AI_SQL_GENERATION = 's'",
		view+"AI_VERIFIED_QUERIES (q AS ())",
		view+"COPY GRANTS COMMENT = 's'",
		"SELECT sum(a) OVER (PARTITION BY EXCLUDING b) FROM c",
		"ALTER SEMANTIC VIEW a ALTER MATERIALIZATION m RENAME TO b",
	)
}
