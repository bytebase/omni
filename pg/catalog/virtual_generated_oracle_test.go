package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/pg/internal/testcontainer"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// virtualGeneratedScripts are the scripts the virtual generated column
// oracles run, each on an empty schema public: the forms PostgreSQL 18
// stores, and those it refuses for a virtual column.
var virtualGeneratedScripts = []struct{ name, sql string }{
	{"omitted", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))"},
	{"virtual", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)"},
	{"stored", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)"},
	{"both_kinds", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1), c int GENERATED ALWAYS AS (a * 2) STORED)"},
	{"not_null", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL NOT NULL)"},
	{"check", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0))"},
	{"user_function_stored", "CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (f(a)) STORED)"},
	{"add_column", "CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b int GENERATED ALWAYS AS (a * 2)"},
	{"set_expression", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET EXPRESSION AS (a + 2)"},
	{"alter_type", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b TYPE bigint"},
	{"like_including_generated", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE t2 (LIKE t INCLUDING GENERATED)"},
	{"like", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE t2 (LIKE t)"},
	{"partition", "CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (1) TO (10)"},
	{"inherits", "CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c () INHERITS (p)"},
	{"foreign_table", "CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, b int GENERATED ALWAYS AS (a + 1)) SERVER s"},
	{"domain_type", "CREATE DOMAIN dm AS int; CREATE TABLE t (a int, b dm GENERATED ALWAYS AS (a::dm))"},
	{"domain_array_type", "CREATE DOMAIN dm AS int; CREATE TABLE t (a int, b dm[] GENERATED ALWAYS AS (ARRAY[a]::dm[]))"},
	{"enum_type", "CREATE TYPE en AS ENUM ('x'); CREATE TABLE t (a int, b en GENERATED ALWAYS AS ('x'::en))"},
	{"expression_user_type", "CREATE TYPE ty AS (x int); CREATE TABLE t (a ty, b int GENERATED ALWAYS AS ((a).x))"},
	{"user_function", "CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (f(a)))"},
	{"user_operator", "CREATE FUNCTION f2(int, int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE OPERATOR ## (leftarg = int, rightarg = int, function = f2); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a ## 1))"},
	{"add_column_domain_type", "CREATE DOMAIN dm AS int; CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b dm GENERATED ALWAYS AS (a::dm) VIRTUAL"},
	{"add_column_user_function", "CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b int GENERATED ALWAYS AS (f(a))"},
	{"alter_type_domain", "CREATE DOMAIN dm AS int; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b TYPE dm"},
	{"index", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t (b)"},
	{"index_expression", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t ((b * 2))"},
	{"index_predicate", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t (a) WHERE b > 0"},
	{"index_include", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE INDEX ON t (a) INCLUDE (b)"},
	{"unique_index", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE UNIQUE INDEX ON t (b)"},
	{"primary_key", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) PRIMARY KEY)"},
	{"unique", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) UNIQUE)"},
	{"add_primary_key", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD PRIMARY KEY (b)"},
	{"add_unique_include", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD UNIQUE (a) INCLUDE (b)"},
	{"exclude", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD EXCLUDE USING btree (b WITH =)"},
	{"foreign_key", "CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id)"},
	{"foreign_key_inline", "CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) REFERENCES p)"},
	{"foreign_key_set_null", "CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id) ON DELETE SET NULL"},
	{"foreign_key_stored_set_null", "CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id) ON DELETE SET NULL"},
	{"foreign_key_stored_update_cascade", "CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id) ON UPDATE CASCADE"},
	{"foreign_key_stored", "CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id)"},
	{"drop_expression", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b DROP EXPRESSION"},
	{"drop_expression_if_exists", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b DROP EXPRESSION IF EXISTS"},
	{"set_expression_check", "CREATE TABLE t (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET EXPRESSION AS (a + 2)"},
	{"set_expression_user_function", "CREATE FUNCTION f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'select $1'; CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET EXPRESSION AS (f(a))"},
	{"set_statistics", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET STATISTICS 100"},
	{"set_default", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); ALTER TABLE t ALTER b SET DEFAULT 1"},
	{"domain", "CREATE DOMAIN d AS int GENERATED ALWAYS AS (1) VIRTUAL"},
	{"domain_omitted", "CREATE DOMAIN d AS int GENERATED ALWAYS AS (1)"},
	{"by_default", "CREATE TABLE t (a int, b int GENERATED BY DEFAULT AS (a + 1))"},
	{"virtual_then_stored", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL STORED)"},
	{"keyword_as_name", "CREATE TABLE virtual (virtual int)"},
	{"partition_key", "CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (b)"},
	{"nested_generated", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1), c int GENERATED ALWAYS AS (b + 1))"},
	{"typed_table", "CREATE TYPE ty AS (x int, y int); CREATE TABLE t OF ty (y WITH OPTIONS GENERATED ALWAYS AS (x + 1))"},
	{"statistics", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE STATISTICS s ON a, b FROM t"},
}

// virtualGeneratedGaps are the scripts where the catalog does not yet
// refuse what PostgreSQL 18 refuses, with the catalog's answer. Each is a
// check stored and virtual columns share, which the catalog has not modelled
// for either. An entry fails once the catalog answers otherwise.
var virtualGeneratedGaps = map[string]string{
	"partition_key":    "ok", // 42P17: cannot use generated column in partition key
	"nested_generated": "ok", // 42P17: cannot use generated column "b" in column generation expression
	"typed_table":      "ok", // 0A000: generated columns are not supported on typed tables
	"statistics":       "ok", // 0A000: statistics creation on virtual generated columns is not supported (CREATE STATISTICS is a no-op)
}

// virtualGeneratedMigrations are schema changes whose migration the oracle
// runs on PostgreSQL 18: a generated column's kind, expression, or being
// generated at all, alone and under the objects that depend on the column or
// on the table: a CHECK constraint, an index, a view, a comment, a column
// privilege, and a child or partition with its own of those.
var virtualGeneratedMigrations = []struct{ name, from, to string }{
	{"add_virtual_column", "CREATE TABLE t (a int)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))"},
	{"virtual_expression", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 2))"},
	{"stored_expression", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 2) STORED)"},
	{"stored_to_virtual", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))"},
	{"virtual_to_stored", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)"},
	{"virtual_to_plain", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))", "CREATE TABLE t (a int, b int)"},
	{"stored_to_plain", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)", "CREATE TABLE t (a int, b int)"},
	{"plain_to_virtual", "CREATE TABLE t (a int, b int)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))"},
	{"serial_to_virtual", "CREATE TABLE t (a int, b serial)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))"},
	{"stored_to_virtual_check", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED CHECK (b > 0))", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0))"},
	{"virtual_to_stored_view", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE VIEW v AS SELECT b FROM t", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE VIEW v AS SELECT b FROM t"},
	{"virtual_expression_check", "CREATE TABLE t (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1))", "CREATE TABLE t (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 2))"},
	{"virtual_type_check", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0))", "CREATE TABLE t (a int, b bigint GENERATED ALWAYS AS (a + 1) CHECK (b > 0))"},
	{"virtual_type_and_expression_check", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0))", "CREATE TABLE t (a int, b bigint GENERATED ALWAYS AS (a + 2) CHECK (b > 0))"},
	{"plain_indexed_to_virtual", "CREATE TABLE t (a int, b int); CREATE INDEX t_b ON t (b)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1))"},
	{"stored_to_virtual_comment", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); COMMENT ON COLUMN t.b IS 'kept'", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); COMMENT ON COLUMN t.b IS 'kept'"},
	{"stored_to_virtual_grant", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); GRANT SELECT (a, b) ON t TO PUBLIC", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); GRANT SELECT (a, b) ON t TO PUBLIC"},
	{"stored_to_virtual_inherited", "CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p)", "CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c () INHERITS (p)"},
	{"stored_to_virtual_child_dependents",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED CHECK (b > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT c_b CHECK (b < 100); COMMENT ON COLUMN c.b IS 'kept'; GRANT SELECT (b) ON c TO PUBLIC; CREATE VIEW v AS SELECT b FROM c",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) CHECK (b > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT c_b CHECK (b < 100); COMMENT ON COLUMN c.b IS 'kept'; GRANT SELECT (b) ON c TO PUBLIC; CREATE VIEW v AS SELECT b FROM c"},
	{"stored_to_virtual_partition_dependents",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); COMMENT ON COLUMN p1.b IS 'kept'",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); COMMENT ON COLUMN p1.b IS 'kept'"},
	{"virtual_expression_other_column_type_check", "CREATE TABLE t (a int, c int CHECK (c > 0), b int GENERATED ALWAYS AS (a + 1))", "CREATE TABLE t (a int, c bigint CHECK (c > 0), b int GENERATED ALWAYS AS (a + 2))"},
}

// TestVirtualGeneratedColumnsMatchPostgres holds the catalog at PG18 to the
// pg18 pin. Each script is refused with PostgreSQL's SQLSTATE, or leaves the
// generated columns PostgreSQL stores, by kind and expression; the DDL
// GenerateMigration writes for that schema, run on an empty one, leaves them
// too. Each migration of virtualGeneratedMigrations, run after its from
// schema, leaves the generated columns, constraints, indexes, views, column
// comments and column privileges its to schema does.
func TestVirtualGeneratedColumnsMatchPostgres(t *testing.T) {
	o := newGeneratedOracle(t, testcontainer.PG18)
	for _, tc := range virtualGeneratedScripts {
		t.Run(tc.name, func(t *testing.T) {
			pgErr := o.run(t, tc.sql)
			c := NewWithVersion(PG18)
			omniErr := execAll(c, tc.sql)
			want, got := o.state(t, pgErr), omniState(t, omniErr)
			if gap, ok := virtualGeneratedGaps[tc.name]; ok {
				switch {
				case got == want:
					t.Errorf("virtualGeneratedGaps lists %s, and the catalog now answers %s, as PostgreSQL does: remove the entry", tc.name, got)
				case got != gap:
					t.Errorf("virtualGeneratedGaps records the catalog answering %s, and it answers %s; PostgreSQL answers %s", gap, got, want)
				}
				return
			}
			if got != want {
				t.Fatalf("omni: %s (%v), postgres: %s (%v)", got, omniErr, want, pgErr)
			}
			if want != "ok" {
				return
			}
			stored := o.generated(t)
			if omni := catalogGenerated(c); !slices.Equal(omni, stored) {
				t.Errorf("generated columns:\nomni:     %q\npostgres: %q", omni, stored)
			}
			migration := GenerateMigration(NewWithVersion(PG18), c, Diff(NewWithVersion(PG18), c)).SQL()
			if err := o.run(t, migration); err != nil {
				t.Fatalf("PostgreSQL refuses the catalog's DDL: %v\n%s", err, migration)
			}
			if again := o.generated(t); !slices.Equal(again, stored) {
				t.Errorf("after the catalog's DDL:\nrebuilt:  %q\npostgres: %q\n%s", again, stored, migration)
			}
		})
	}
	for _, tc := range virtualGeneratedMigrations {
		t.Run("migration/"+tc.name, func(t *testing.T) {
			if err := o.run(t, tc.to); err != nil {
				t.Fatal(err)
			}
			want := o.schema(t)
			from, err := LoadSQLWithVersion(tc.from, PG18)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQLWithVersion(tc.to, PG18)
			if err != nil {
				t.Fatal(err)
			}
			if omni, stored := catalogGenerated(to), o.generated(t); !slices.Equal(omni, stored) {
				t.Errorf("generated columns:\nomni:     %q\npostgres: %q", omni, stored)
			}
			if err := o.run(t, tc.from); err != nil {
				t.Fatal(err)
			}
			migration := GenerateMigration(from, to, Diff(from, to)).SQL()
			if _, err := o.conn.ExecContext(o.ctx, migration); err != nil {
				t.Fatalf("PostgreSQL refuses the migration: %v\n%s", err, migration)
			}
			if got := o.schema(t); !slices.Equal(got, want) {
				t.Errorf("after the migration:\ngot:  %q\nwant: %q\n%s", got, want, migration)
			}
		})
	}
}

// TestVirtualGeneratedColumnsMatchPostgres17 holds the catalog at PG17 to the
// default pin, PostgreSQL 17, whose grammar has no virtual generated column:
// each script is refused with PostgreSQL 17's SQLSTATE, or leaves the
// generated columns it stores.
func TestVirtualGeneratedColumnsMatchPostgres17(t *testing.T) {
	o := newGeneratedOracle(t, testcontainer.Default)
	for _, tc := range virtualGeneratedScripts {
		t.Run(tc.name, func(t *testing.T) {
			pgErr := o.run(t, tc.sql)
			c := NewWithVersion(PG17)
			omniErr := execAll(c, tc.sql)
			want, got := o.state(t, pgErr), omniState(t, omniErr)
			if got != want {
				t.Fatalf("omni: %s (%v), postgres: %s (%v)", got, omniErr, want, pgErr)
			}
			if want != "ok" {
				return
			}
			if omni, stored := catalogGenerated(c), o.generated(t); !slices.Equal(omni, stored) {
				t.Errorf("generated columns:\nomni:     %q\npostgres: %q", omni, stored)
			}
		})
	}
}

// generatedOracle is a connection to one pin's PostgreSQL, a replay of its
// tape or the server in a recording, that runs each script on an empty
// schema public.
type generatedOracle struct {
	conn *sql.Conn
	ctx  context.Context
}

func newGeneratedOracle(t *testing.T, role string) *generatedOracle {
	t.Helper()
	ctx := context.Background()
	conn, err := testcontainer.OpenRole(t, role).Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return &generatedOracle{conn: conn, ctx: ctx}
}

// run empties schema public, and the wrapper the foreign table scripts
// make, and runs script there, returning PostgreSQL's refusal.
func (o *generatedOracle) run(t *testing.T, script string) error {
	t.Helper()
	if _, err := o.conn.ExecContext(o.ctx, "DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	_, err := o.conn.ExecContext(o.ctx, script)
	return err
}

// state is "ok", or the SQLSTATE PostgreSQL refused a script with.
func (o *generatedOracle) state(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return "ok"
	}
	var refusal *pgconn.PgError
	if !errors.As(err, &refusal) {
		t.Fatal(err)
	}
	return refusal.Code
}

// generated reads every generated column of schema public, as relation,
// column, attgenerated and expression, in name order.
func (o *generatedOracle) generated(t *testing.T) []string {
	t.Helper()
	rows, err := o.conn.QueryContext(o.ctx, `SELECT c.relname, a.attname, a.attgenerated, pg_catalog.pg_get_expr(d.adbin, d.adrelid)
		FROM pg_catalog.pg_attribute a
		JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
		JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attgenerated <> '' AND NOT a.attisdropped
		ORDER BY 1, 2`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var rel, col, kind, expr string
		if err := rows.Scan(&rel, &col, &kind, &expr); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%s.%s %s %s", rel, col, kind, expr))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// schema is generated with every constraint, view, index, column comment and
// column privilege of schema public, each a line, in name order.
func (o *generatedOracle) schema(t *testing.T) []string {
	t.Helper()
	out := o.generated(t)
	rows, err := o.conn.QueryContext(o.ctx, `SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
		UNION ALL
		SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid)
		FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'v'
		UNION ALL
		SELECT 'index ' || c.relname FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind = 'i'
		UNION ALL
		SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
		UNION ALL
		SELECT 'privilege ' || c.relname || '.' || a.attname || ' ' || pg_catalog.array_to_string(a.attacl, ',')
		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out = append(out, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// execAll runs script in c and returns its first refusal.
func execAll(c *Catalog, script string) error {
	results, err := c.Exec(script, nil)
	if err != nil {
		return err
	}
	for _, r := range results {
		if r.Error != nil {
			return r.Error
		}
	}
	return nil
}

// omniState is "ok", or the SQLSTATE the catalog refused a script with.
func omniState(t *testing.T, err error) string {
	t.Helper()
	var syntax *pgparser.ParseError
	if errors.As(err, &syntax) {
		if syntax.Code != "" {
			return syntax.Code
		}
		return "42601"
	}
	if err == nil {
		return "ok"
	}
	return sqlState(t, err)
}

// catalogGenerated is generated's reading of the catalog's schema public.
func catalogGenerated(c *Catalog) []string {
	var out []string
	for _, rel := range c.GetSchema("public").Relations {
		for _, col := range rel.Columns {
			if col.Generated != 0 {
				out = append(out, fmt.Sprintf("%s.%s %c %s", rel.Name, col.Name, col.Generated, col.GenerationExpr))
			}
		}
	}
	slices.SortFunc(out, func(a, b string) int {
		return strings.Compare(strings.SplitN(a, " ", 2)[0], strings.SplitN(b, " ", 2)[0])
	})
	return out
}
