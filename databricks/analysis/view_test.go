package analysis

import (
	"reflect"
	"testing"
)

func TestExtractViewDependencies(t *testing.T) {
	cases := []struct {
		name           string
		sql            string
		defaultCatalog string
		defaultSchema  string
		want           []viewDependency
		wantErr        bool
	}{
		{
			name:           "bare select view definition",
			sql:            "SELECT a.id, b.name FROM orders a JOIN main.dim.customers b ON a.cid = b.id",
			defaultCatalog: "workspace",
			defaultSchema:  "sales",
			want: []viewDependency{
				{Catalog: "workspace", Schema: "sales", Table: "orders"},
				{Catalog: "main", Schema: "dim", Table: "customers"},
			},
		},
		{
			name:           "create view with schema compensation",
			sql:            "CREATE VIEW omni_record.recent (\n  id,\n  lookup_id)\nWITH SCHEMA COMPENSATION\nAS SELECT id, lookup_id FROM workspace.omni_record.facts WHERE id > 0",
			defaultCatalog: "workspace",
			defaultSchema:  "omni_record",
			want: []viewDependency{
				{Catalog: "workspace", Schema: "omni_record", Table: "facts"},
			},
		},
		{
			name:           "create materialized view",
			sql:            "CREATE MATERIALIZED VIEW `workspace`.`omni_record`.`totals` (\n  lookup_id INT,\n  total BIGINT)\nAS SELECT lookup_id, SUM(id) AS total FROM workspace.omni_record.facts GROUP BY lookup_id",
			defaultCatalog: "workspace",
			defaultSchema:  "omni_record",
			want: []viewDependency{
				{Catalog: "workspace", Schema: "omni_record", Table: "facts"},
			},
		},
		{
			name:           "materialized view with Databricks clauses",
			sql:            "CREATE OR REPLACE MATERIALIZED VIEW mv (id INT, CONSTRAINT c EXPECT (id > 0)) CLUSTER BY AUTO SCHEDULE EVERY 1 HOUR AS SELECT id FROM src QUALIFY row_number() OVER (ORDER BY id) = 1",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want:           []viewDependency{{Catalog: "cat", Schema: "sch", Table: "src"}},
		},
		{
			name:           "relations only Databricks has",
			sql:            "SELECT * FROM STREAM a.s JOIN h@v3 APPROX NEAREST BY DISTANCE h.x, m MATCH_RECOGNIZE (ORDER BY x PATTERN (p) DEFINE p AS x > 1)",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "a", Table: "s"},
				{Catalog: "cat", Schema: "sch", Table: "h"},
				{Catalog: "cat", Schema: "sch", Table: "m"},
			},
		},
		{
			name:           "alter view as query",
			sql:            "ALTER VIEW analytics.v_daily AS SELECT * FROM raw.events JOIN dim_users ON raw.events.uid = dim_users.id",
			defaultCatalog: "main",
			defaultSchema:  "analytics",
			want: []viewDependency{
				{Catalog: "main", Schema: "raw", Table: "events"},
				{Catalog: "main", Schema: "analytics", Table: "dim_users"},
			},
		},
		{
			name:           "ctes and recursive ctes are excluded while external tables inside them are kept",
			sql:            "WITH RECURSIVE r(n) AS (SELECT id FROM base_t UNION ALL SELECT n + 1 FROM r WHERE n < 5), c AS (SELECT * FROM r JOIN ext_sch.ext_t ON r.n = ext_t.id) SELECT * FROM c",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "sch", Table: "base_t"},
				{Catalog: "cat", Schema: "ext_sch", Table: "ext_t"},
			},
		},
		{
			name:           "non-recursive cte referencing table with same name extracts external table",
			sql:            "WITH t AS (SELECT * FROM t) SELECT * FROM t",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "sch", Table: "t"},
			},
		},
		{
			name:           "qualified name matching cte name is still an external dependency",
			sql:            "WITH c AS (SELECT 1 AS id) SELECT * FROM c JOIN other_schema.c ON c.id = other_schema.c.id",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "other_schema", Table: "c"},
			},
		},
		{
			name:           "subqueries in where exists and union and table shorthand",
			sql:            "SELECT * FROM a WHERE EXISTS (SELECT 1 FROM b WHERE b.id = a.id) UNION ALL TABLE sch2.c",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "sch", Table: "a"},
				{Catalog: "cat", Schema: "sch", Table: "b"},
				{Catalog: "cat", Schema: "sch2", Table: "c"},
			},
		},
		{
			name:           "from-first pipe query and backtick identifiers",
			sql:            "FROM `my cat`.`my sch`.`my``tbl` |> JOIN ref_tbl ON ref_tbl.id = 1 |> SELECT *",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "my cat", Schema: "my sch", Table: "my`tbl"},
				{Catalog: "cat", Schema: "sch", Table: "ref_tbl"},
			},
		},
		{
			name:           "case-insensitive deduplication",
			sql:            "SELECT * FROM Orders JOIN orders ON Orders.id = orders.id JOIN cat.sch.ORDERS ON Orders.id = ORDERS.id",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "sch", Table: "Orders"},
			},
		},
		{
			name:           "dynamic identifier skipped",
			sql:            "SELECT * FROM IDENTIFIER('main.sch.dyn') JOIN real_t ON true",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "sch", Table: "real_t"},
			},
		},
		{
			name:           "table-valued function direct TABLE argument",
			sql:            "SELECT * FROM my_udtf(TABLE(base_view))",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "sch", Table: "base_view"},
			},
		},
		{
			name:           "table-valued function TABLE argument excludes CTE and dynamic identifier",
			sql:            "WITH c AS (SELECT * FROM ext_base) SELECT * FROM my_udtf(TABLE(c)) JOIN my_udtf2(TABLE(IDENTIFIER('dyn'))) ON true JOIN my_udtf3(TABLE(other_sch.v2)) ON true",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "sch", Table: "ext_base"},
				{Catalog: "cat", Schema: "other_sch", Table: "v2"},
			},
		},
		{
			name:           "table-valued function subquery TABLE argument",
			sql:            "SELECT * FROM my_udtf(TABLE(SELECT * FROM sub_base))",
			defaultCatalog: "cat",
			defaultSchema:  "sch",
			want: []viewDependency{
				{Catalog: "cat", Schema: "sch", Table: "sub_base"},
			},
		},
		{
			name:    "invalid syntax returns error",
			sql:     "SELECT 1 +",
			wantErr: true,
		},
		{
			name:    "unclosed comment returns error",
			sql:     "/* unclosed SELECT * FROM t",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ExtractViewDependencies(tc.sql, tc.defaultCatalog, tc.defaultSchema)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ExtractViewDependencies(%q) = %+v, nil; want error", tc.sql, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ExtractViewDependencies(%q) unexpected error: %v", tc.sql, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ExtractViewDependencies(%q) =\n  %+v\nwant:\n  %+v", tc.sql, got, tc.want)
			}
		})
	}
}

func TestQualifyViewDDL(t *testing.T) {
	const target = "`workspace`.`omni_record`.`recent`"
	for _, tc := range []struct {
		name string
		ddl  string
		want string
	}{
		{
			name: "schema-qualified view gains catalog",
			ddl:  "CREATE VIEW omni_record.recent (\n  id INT)\nAS SELECT 1",
			want: "CREATE VIEW " + target + " (\n  id INT)\nAS SELECT 1",
		},
		{
			name: "create or replace view if not exists style",
			ddl:  "/* header /* nested */ */\nCREATE OR REPLACE VIEW sch.v AS SELECT 1",
			want: "/* header /* nested */ */\nCREATE OR REPLACE VIEW " + target + " AS SELECT 1",
		},
		{
			name: "create view if not exists",
			ddl:  "CREATE VIEW IF NOT EXISTS sch.v AS SELECT 1",
			want: "CREATE VIEW IF NOT EXISTS " + target + " AS SELECT 1",
		},
		{
			name: "backtick identifier containing AS and parens and doubled backticks",
			ddl:  "CREATE VIEW sch.`sales ``AS`` archived (old)` (\n  id INT)\nAS SELECT 1",
			want: "CREATE VIEW " + target + " (\n  id INT)\nAS SELECT 1",
		},
		{
			name: "create materialized view is untouched",
			ddl:  "CREATE MATERIALIZED VIEW `workspace`.`omni_record`.`totals` AS SELECT 1",
			want: "CREATE MATERIALIZED VIEW `workspace`.`omni_record`.`totals` AS SELECT 1",
		},
		{
			name: "view with a policy column list and Databricks clauses",
			ddl:  "CREATE VIEW sch.v (id COMMENT 'x') DEFAULT COLLATION UTF8_LCASE WITH SCHEMA EVOLUTION AS SELECT 1",
			want: "CREATE VIEW " + target + " (id COMMENT 'x') DEFAULT COLLATION UTF8_LCASE WITH SCHEMA EVOLUTION AS SELECT 1",
		},
		{
			name: "metric view",
			ddl:  "CREATE VIEW sch.v WITH METRICS LANGUAGE YAML AS $$\nversion: 1\n$$",
			want: "CREATE VIEW " + target + " WITH METRICS LANGUAGE YAML AS $$\nversion: 1\n$$",
		},
		{
			name: "create table is untouched",
			ddl:  "CREATE TABLE sch.t (id INT)",
			want: "CREATE TABLE sch.t (id INT)",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := QualifyViewDDL(tc.ddl, target); got != tc.want {
				t.Errorf("QualifyViewDDL =\n  %q\nwant:\n  %q", got, tc.want)
			}
		})
	}
}

func TestQualifyViewReads(t *testing.T) {
	reads := []string{"cat.s.t", "cat.other.u", "cat.s.odd-name"}
	for _, tc := range []struct{ name, ddl, want string }{
		{
			name: "one and two part names, and not a column, an alias or a string",
			ddl:  "CREATE VIEW s.v (\n  a)\nWITH SCHEMA COMPENSATION\nAS SELECT t.a, 'FROM t' FROM T JOIN other.u t2 ON t2.a = t.a WHERE EXISTS (SELECT 1 FROM `odd-name`)",
			want: "CREATE VIEW s.v (\n  a)\nWITH SCHEMA COMPENSATION\nAS SELECT t.a, 'FROM t' FROM `cat`.`s`.`T` JOIN `cat`.`other`.`u` t2 ON t2.a = t.a WHERE EXISTS (SELECT 1 FROM `cat`.`s`.`odd-name`)",
		},
		{
			name: "a CTE hides a table",
			ddl:  "CREATE VIEW s.v AS WITH t AS (SELECT * FROM other.u) SELECT * FROM t",
			want: "CREATE VIEW s.v AS WITH t AS (SELECT * FROM `cat`.`other`.`u`) SELECT * FROM t",
		},
		{
			name: "a full name, and one the view is not stated to read",
			ddl:  "CREATE VIEW s.v AS SELECT * FROM cat.s.t, unknown",
			want: "CREATE VIEW s.v AS SELECT * FROM cat.s.t, unknown",
		},
		{
			name: "a statement outside the grammar",
			ddl:  "CREATE VIEW s.v WITH METRICS LANGUAGE YAML AS $$ source: t $$",
			want: "CREATE VIEW s.v WITH METRICS LANGUAGE YAML AS $$ source: t $$",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := QualifyViewReads(tc.ddl, "cat", "s", reads); got != tc.want {
				t.Errorf("QualifyViewReads =\n  %q\nwant:\n  %q", got, tc.want)
			}
		})
	}
}
