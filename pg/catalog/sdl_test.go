package catalog

import (
	"slices"
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

func TestSDLValidation(t *testing.T) {
	tests := []struct {
		name    string
		sql     string
		wantErr string // if non-empty, expect error containing this
	}{
		// ---- Accepted statements ----
		{
			name: "empty string returns empty catalog",
			sql:  "",
		},
		{
			name: "valid CREATE TABLE",
			sql:  "CREATE TABLE t (id int);",
		},
		{
			name: "valid CREATE VIEW",
			sql:  "CREATE TABLE t (id int); CREATE VIEW v AS SELECT id FROM t;",
		},
		{
			name: "valid CREATE FUNCTION",
			sql:  "CREATE FUNCTION f() RETURNS void AS $$ BEGIN END; $$ LANGUAGE plpgsql;",
		},
		{
			name: "valid CREATE INDEX",
			sql:  "CREATE TABLE t (id int); CREATE INDEX idx ON t (id);",
		},
		{
			name: "valid CREATE SEQUENCE",
			sql:  "CREATE SEQUENCE s;",
		},
		{
			name: "valid CREATE SCHEMA",
			sql:  "CREATE SCHEMA myschema;",
		},
		{
			name: "valid CREATE TYPE enum",
			sql:  "CREATE TYPE mood AS ENUM ('sad', 'happy');",
		},
		{
			name: "valid CREATE DOMAIN",
			sql:  "CREATE DOMAIN posint AS integer CHECK (VALUE > 0);",
		},
		{
			name: "valid CREATE TYPE composite",
			sql:  "CREATE TYPE pair AS (x int, y int);",
		},
		{
			name: "valid CREATE TYPE range",
			sql:  "CREATE TYPE floatrange AS RANGE (subtype = float8);",
		},
		{
			name: "valid CREATE EXTENSION",
			sql:  "CREATE EXTENSION IF NOT EXISTS pgcrypto;",
		},
		{
			name: "valid CREATE TRIGGER",
			sql: `CREATE TABLE t (id int);
CREATE FUNCTION trg_fn() RETURNS trigger AS $$ BEGIN RETURN NEW; END; $$ LANGUAGE plpgsql;
CREATE TRIGGER trg BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION trg_fn();`,
		},
		{
			name: "valid CREATE POLICY",
			sql:  "CREATE TABLE t (id int); ALTER TABLE t ENABLE ROW LEVEL SECURITY; CREATE POLICY p ON t USING (true);",
		},
		{
			name: "valid CREATE MATERIALIZED VIEW",
			sql:  "CREATE TABLE t (id int); CREATE MATERIALIZED VIEW mv AS SELECT id FROM t;",
		},
		{
			name: "valid CREATE CAST",
			sql:  "CREATE FUNCTION int4_to_text(integer) RETURNS text AS $$ SELECT $1::text; $$ LANGUAGE SQL; CREATE CAST (integer AS text) WITH FUNCTION int4_to_text(integer);",
		},
		{
			name: "valid CREATE FOREIGN TABLE",
			sql:  "CREATE FOREIGN TABLE ft (id int) SERVER myserver;",
		},
		{
			name: "valid COMMENT ON",
			sql:  "CREATE TABLE t (id int); COMMENT ON TABLE t IS 'my table';",
		},
		{
			// Parser-side regression for COMMENT ON EXTENSION. The catalog
			// no-ops OBJECT_EXTENSION (pgddl does not track extensions); the
			// only thing being asserted here is that the parser accepts the
			// upstream `COMMENT ON object_type_name name` shape for EXTENSION,
			// which it did not before — it would error with
			// `syntax error at or near "pg_stat_statements"`.
			name: "valid COMMENT ON EXTENSION (no preceding CREATE EXTENSION)",
			sql:  `COMMENT ON EXTENSION "pg_stat_statements" IS 'track planning and execution statistics of all SQL statements executed';`,
		},
		{
			name: "valid GRANT",
			sql:  "CREATE TABLE t (id int); GRANT SELECT ON t TO PUBLIC;",
		},
		{
			name: "ALTER SEQUENCE OWNED BY",
			sql:  "CREATE TABLE t (id int); CREATE SEQUENCE s; ALTER SEQUENCE s OWNED BY t.id;",
		},
		{
			name: "ALTER TABLE ENABLE ROW LEVEL SECURITY",
			sql:  "CREATE TABLE t (id int); ALTER TABLE t ENABLE ROW LEVEL SECURITY;",
		},
		{
			name: "ALTER TYPE ADD VALUE",
			sql:  "CREATE TYPE mood AS ENUM ('sad'); ALTER TYPE mood ADD VALUE 'happy';",
		},
		{
			// A partitioned index is one index per partition, and SDL declares
			// each of them and attaches it to the parent's.
			name: "ALTER INDEX ATTACH PARTITION",
			sql: `CREATE TABLE m (d date NOT NULL) PARTITION BY RANGE (d);
				CREATE TABLE m1 PARTITION OF m FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
				CREATE INDEX m_d ON ONLY m (d);
				CREATE INDEX m1_d_idx ON m1 (d);
				ALTER INDEX m_d ATTACH PARTITION m1_d_idx;`,
		},

		// ---- Rejected statements ----
		{
			name:    "INSERT rejected",
			sql:     "INSERT INTO t VALUES (1);",
			wantErr: "SDL does not allow INSERT statements",
		},
		{
			name:    "UPDATE rejected",
			sql:     "UPDATE t SET x = 1;",
			wantErr: "SDL does not allow UPDATE statements",
		},
		{
			name:    "DELETE rejected",
			sql:     "DELETE FROM t;",
			wantErr: "SDL does not allow DELETE statements",
		},
		{
			name:    "DROP TABLE rejected",
			sql:     "DROP TABLE t;",
			wantErr: "SDL does not allow DROP statements",
		},
		{
			name:    "ALTER TABLE ADD COLUMN rejected",
			sql:     "ALTER TABLE t ADD COLUMN x int;",
			wantErr: "SDL does not allow ALTER TABLE ADD/DROP COLUMN",
		},
		{
			name:    "ALTER TABLE DROP COLUMN rejected",
			sql:     "ALTER TABLE t DROP COLUMN x;",
			wantErr: "SDL does not allow ALTER TABLE ADD/DROP COLUMN",
		},
		{
			name:    "ALTER TABLE ATTACH PARTITION rejected",
			sql:     "CREATE TABLE m (d date NOT NULL) PARTITION BY RANGE (d); ALTER TABLE m ATTACH PARTITION m1 FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');",
			wantErr: "SDL does not allow ALTER TABLE ATTACH PARTITION",
		},
		{
			name:    "TRUNCATE rejected",
			sql:     "TRUNCATE t;",
			wantErr: "SDL does not allow TRUNCATE statements",
		},
		{
			name:    "DO block rejected",
			sql:     "DO $$ BEGIN END; $$;",
			wantErr: "SDL does not allow DO statements",
		},
		{
			name:    "parse error returns error",
			sql:     "CREATE TABL t (id int);",
			wantErr: "", // non-empty error from parser, tested separately below
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Special case: parse error test
			if tt.name == "parse error returns error" {
				c, err := LoadSDL(tt.sql)
				if err == nil {
					t.Fatal("expected parse error, got nil")
				}
				_ = c
				return
			}

			c, err := LoadSDL(tt.sql)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if c == nil {
				t.Fatal("expected non-nil catalog")
			}
		})
	}
}

// TestSDLNameResolution tests section 1.3: declared object collection and name resolution.
func TestSDLNameResolution(t *testing.T) {
	// Helper: parse SQL into bare statements.
	parseStmts := func(t *testing.T, sql string) []nodes.Node {
		t.Helper()
		list, err := pgparser.Parse(sql)
		if err != nil {
			t.Fatal(err)
		}
		stmts := make([]nodes.Node, 0, len(list.Items))
		for _, item := range list.Items {
			if raw, ok := item.(*nodes.RawStmt); ok {
				stmts = append(stmts, raw.Stmt)
			} else {
				stmts = append(stmts, item)
			}
		}
		return stmts
	}

	t.Run("unqualified names default to public schema", func(t *testing.T) {
		stmts := parseStmts(t, "CREATE TABLE users (id int);")
		declared := collectDeclaredObjects(stmts)
		if !declared["public.users"] {
			t.Fatalf("expected public.users in declared set, got %v", declared)
		}
	})

	t.Run("schema-qualified names preserved", func(t *testing.T) {
		stmts := parseStmts(t, "CREATE SCHEMA myapp; CREATE TABLE myapp.users (id int);")
		declared := collectDeclaredObjects(stmts)
		if !declared["myapp.users"] {
			t.Fatalf("expected myapp.users in declared set, got %v", declared)
		}
	})

	t.Run("same name in different schemas treated as distinct", func(t *testing.T) {
		stmts := parseStmts(t, `
			CREATE SCHEMA a;
			CREATE SCHEMA b;
			CREATE TABLE a.t (id int);
			CREATE TABLE b.t (id int);
		`)
		declared := collectDeclaredObjects(stmts)
		if !declared["a.t"] {
			t.Fatalf("expected a.t in declared set, got %v", declared)
		}
		if !declared["b.t"] {
			t.Fatalf("expected b.t in declared set, got %v", declared)
		}
		// They should be distinct entries.
		if declared["a.t"] == declared["b.t"] {
			// Both true, which is correct — they are different keys.
		}
	})

	t.Run("function identity includes argument types", func(t *testing.T) {
		stmts := parseStmts(t, `
			CREATE FUNCTION myfunc(integer, text) RETURNS void AS $$ BEGIN END; $$ LANGUAGE plpgsql;
			CREATE FUNCTION myfunc(text) RETURNS void AS $$ BEGIN END; $$ LANGUAGE plpgsql;
		`)
		declared := collectDeclaredObjects(stmts)
		if !declared["public.myfunc(int4,text)"] {
			t.Fatalf("expected public.myfunc(int4,text) in declared set, got %v", declared)
		}
		if !declared["public.myfunc(text)"] {
			t.Fatalf("expected public.myfunc(text) in declared set, got %v", declared)
		}
	})

	t.Run("built-in function not in declared set", func(t *testing.T) {
		// now() and count() are built-in functions — they should NOT appear in declared set.
		stmts := parseStmts(t, "CREATE TABLE t (id int, created_at timestamptz DEFAULT now());")
		declared := collectDeclaredObjects(stmts)
		for k := range declared {
			if strings.Contains(k, "now") || strings.Contains(k, "count") {
				t.Fatalf("built-in function should not be in declared set: %s", k)
			}
		}
	})

	t.Run("built-in type not in declared set", func(t *testing.T) {
		// integer, text are built-in types — should NOT appear in declared set.
		stmts := parseStmts(t, "CREATE TABLE t (id integer, name text);")
		declared := collectDeclaredObjects(stmts)
		for k := range declared {
			if k == "pg_catalog.int4" || k == "pg_catalog.text" || k == "public.integer" || k == "public.text" {
				t.Fatalf("built-in type should not be in declared set: %s", k)
			}
		}
	})

	t.Run("undeclared reference passes through to ProcessUtility", func(t *testing.T) {
		// A table references an undeclared type — should not error in collectDeclaredObjects.
		// The error should come from ProcessUtility if the type doesn't exist.
		stmts := parseStmts(t, `
			CREATE TABLE t (id integer, status mood);
		`)
		declared := collectDeclaredObjects(stmts)
		// "mood" is not declared, so it should not be in the set.
		if declared["public.mood"] {
			t.Fatalf("undeclared type 'mood' should not be in declared set")
		}
		// Only the table should be declared.
		if !declared["public.t"] {
			t.Fatalf("expected public.t in declared set")
		}
	})
}

func TestLoadSDLTakesPolicyRolesAsGiven(t *testing.T) {
	c, err := LoadSDL(`CREATE TABLE public.t (id int);
CREATE POLICY p ON public.t TO app_reader, "Mixed ""Role""" USING (id > 0);`)
	if err != nil {
		t.Fatal(err)
	}
	rel := c.GetRelation("public", "t")
	if got := c.policiesByRel[rel.OID]; len(got) != 1 || !slices.Equal(got[0].Roles, []string{"app_reader", `Mixed "Role"`}) {
		t.Fatalf("policies = %+v", got)
	}
	// A comment on a role names one SDL cannot declare either.
	if _, err := LoadSDL(`COMMENT ON ROLE app_reader IS 'reads';`); err != nil {
		t.Fatal(err)
	}
}

// TestLoadSDLSchemaObjects loads collations, range types, foreign data
// wrappers, servers and foreign tables written in an order that names each
// before it is declared, with a server on a wrapper, and a wrapper on a
// handler, that an extension the catalog does not bundle provides. A comment
// on a collation or a foreign key must load and be planned like any other.
func TestLoadSDLSchemaObjects(t *testing.T) {
	sdl := `
COMMENT ON CONSTRAINT c_t ON app.c IS 'to t';
COMMENT ON COLLATION app.ci IS 'case-insensitive';
CREATE TABLE app.c (tid int CONSTRAINT c_t REFERENCES app.t, during app.timerange);
CREATE TABLE app.m (spans app.timemultirange);
CREATE FOREIGN TABLE app.ft (id int, name text COLLATE app.ci DEFAULT app.token(), CONSTRAINT ft_id CHECK (app.positive(id))) SERVER remote OPTIONS (table_name 't');
CREATE SERVER remote FOREIGN DATA WRAPPER postgres_fdw OPTIONS (host 'localhost');
CREATE SERVER local FOREIGN DATA WRAPPER plain;
CREATE FOREIGN DATA WRAPPER plain OPTIONS (debug 'true');
CREATE FOREIGN DATA WRAPPER checked VALIDATOR app.check_options;
CREATE FOREIGN DATA WRAPPER handled HANDLER postgres_fdw_handler;
CREATE FUNCTION app.check_options(text[], oid) RETURNS void LANGUAGE plpgsql AS 'BEGIN END';
CREATE FUNCTION app.check_options(app.checked_rows) RETURNS void LANGUAGE plpgsql AS 'BEGIN END';
CREATE FOREIGN TABLE app.checked_rows (id int) SERVER checked_srv;
CREATE SERVER checked_srv FOREIGN DATA WRAPPER checked;
CREATE FUNCTION app.token() RETURNS text LANGUAGE sql AS $$ SELECT 'x'::text $$;
CREATE FUNCTION app.positive(n int) RETURNS boolean LANGUAGE sql AS $$ SELECT n > 0 $$;
CREATE TYPE app.timerange AS RANGE (subtype = time, subtype_diff = app.time_diff);
CREATE TYPE app.textrange AS RANGE (subtype = text, collation = app.c);
CREATE TABLE app.t (id int PRIMARY KEY, n text COLLATE app.ci);
CREATE FUNCTION app.time_diff(x time, y time) RETURNS float8 LANGUAGE sql STRICT IMMUTABLE AS 'SELECT EXTRACT(EPOCH FROM (x - y))';
CREATE FUNCTION app.time_diff(x app.timerange, y app.timerange) RETURNS float8 LANGUAGE sql STRICT IMMUTABLE AS 'SELECT 0';
CREATE COLLATION app.ci (provider = icu, locale = 'und-u-ks-level2', deterministic = false);
CREATE COLLATION app.c (provider = libc, locale = 'C');
CREATE EXTENSION postgres_fdw;
CREATE SCHEMA app;
`
	c, err := LoadSDL(sdl)
	if err != nil {
		t.Fatal(err)
	}
	if c.fdws["checked"].ValidatorOID == 0 {
		t.Error("the wrapper was created before its validator")
	}
	plan, err := BuildSDLMigrationPlan(sdl, sdl, SDLMigrationOptions{})
	if err != nil || plan != nil {
		t.Fatalf("an SDL against itself: plan %v, err %v", plan, err)
	}
	plan, err = BuildSDLMigrationPlan("", sdl, SDLMigrationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`CREATE COLLATION "app"."ci"`,
		`COMMENT ON COLLATION "app"."ci" IS 'case-insensitive'`,
		`CREATE FOREIGN DATA WRAPPER plain`,
		`CREATE FOREIGN DATA WRAPPER checked VALIDATOR app.check_options`,
		`CREATE SERVER remote FOREIGN DATA WRAPPER postgres_fdw`,
		`SUBTYPE_DIFF = app.time_diff`,
		`COMMENT ON CONSTRAINT "c_t" ON "app"."c" IS 'to t'`,
	} {
		if !strings.Contains(plan.SQL(), want) {
			t.Errorf("the plan from nothing lacks %q:\n%s", want, plan.SQL())
		}
	}
	// The target declares one object of each kind, so the SDL manages them.
	plan, err = BuildSDLMigrationPlan(sdl, `CREATE FOREIGN DATA WRAPPER x;
CREATE SERVER xs FOREIGN DATA WRAPPER x;
CREATE FOREIGN TABLE public.xt (id int) SERVER xs;
CREATE COLLATION public.xc (provider = libc, locale = 'C');
CREATE TYPE public.xr AS RANGE (subtype = int4);`, SDLMigrationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plan.SQL(), "COMMENT ON") {
		t.Errorf("the plan to nothing comments on dropped objects:\n%s", plan.SQL())
	}
	recreated := strings.Replace(sdl, "locale = 'und-u-ks-level2'", "locale = 'und-u-ks-level1'", 1)
	plan, err = BuildSDLMigrationPlan(sdl, recreated, SDLMigrationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan.SQL(), `COMMENT ON COLLATION "app"."ci" IS 'case-insensitive'`) {
		t.Errorf("a recreated collation loses its comment:\n%s", plan.SQL())
	}
	changed := strings.Replace(sdl, "'case-insensitive'", "'ci'", 1)
	plan, err = BuildSDLMigrationPlan(sdl, changed, SDLMigrationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if plan == nil || strings.TrimSpace(plan.SQL()) != `COMMENT ON COLLATION "app"."ci" IS 'ci'` {
		t.Errorf("a changed collation comment plans %v", plan)
	}
}
