package catalog

import (
	"context"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// standInFunctionsSnapshot holds functions LoadMetadata cannot install as
// defined: a planner support function the snapshot lacks does not resolve.
// The plv8 ones are in a language the snapshot does not carry, which its
// server has.
func standInFunctionsSnapshot() *metadata.DatabaseSchemaMetadata {
	fn := func(name, signature, definition string) *metadata.FunctionMetadata {
		return &metadata.FunctionMetadata{Name: name, Signature: signature, Definition: definition}
	}
	return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:      "public",
		EnumTypes: []*metadata.EnumTypeMetadata{{Name: "mood", Values: []string{"a", "b"}}},
		Tables:    []*metadata.TableMetadata{{Name: "u", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer", Nullable: true}}}},
		Functions: []*metadata.FunctionMetadata{
			fn("js_eq", "js_eq(a integer, b integer)", "CREATE OR REPLACE FUNCTION public.js_eq(a integer, b integer)\n RETURNS boolean\n LANGUAGE plv8\n SUPPORT not_in_snapshot\n IMMUTABLE STRICT\nAS $function$ return a === b $function$\n"),
			fn("js_text", "js_text(a integer, b integer)", "CREATE OR REPLACE FUNCTION public.js_text(a integer, b integer)\n RETURNS text\n LANGUAGE plv8\n SUPPORT not_in_snapshot\n IMMUTABLE STRICT\nAS $function$ return 'x' $function$\n"),
			fn("js_cast", "js_cast(m mood)", "CREATE OR REPLACE FUNCTION public.js_cast(m mood)\n RETURNS integer\n LANGUAGE plv8\n SUPPORT not_in_snapshot\n IMMUTABLE STRICT\nAS $function$ return 1 $function$\n"),
			fn("plv8_fn", "plv8_fn(x integer)", "CREATE OR REPLACE FUNCTION public.plv8_fn(x integer)\n RETURNS integer\n LANGUAGE plv8\n SUPPORT not_in_snapshot\nAS $function$ return x $function$\n"),
			fn("js_trg", "js_trg()", "CREATE OR REPLACE FUNCTION public.js_trg()\n RETURNS trigger\n LANGUAGE plv8\n SUPPORT not_in_snapshot\nAS $function$ return NEW $function$\n"),
			fn("sql_fn", "sql_fn(x integer)", "CREATE OR REPLACE FUNCTION public.sql_fn(x integer)\n RETURNS integer\n LANGUAGE sql\n SUPPORT not_in_snapshot\nAS $function$select x + 1$function$\n"),
			fn("sd_fn", "sd_fn(x integer)", "CREATE OR REPLACE FUNCTION public.sd_fn(x integer)\n RETURNS integer\n LANGUAGE sql\n SECURITY DEFINER\n SUPPORT not_in_snapshot\nAS $function$select x + 1$function$\n"),
			fn("set_fn", "set_fn(x integer)", "CREATE OR REPLACE FUNCTION public.set_fn(x integer)\n RETURNS integer\n LANGUAGE sql\n SUPPORT not_in_snapshot\n SET work_mem TO '64MB'\nAS $function$select x + 1$function$\n"),
			fn("dflt_fn", "dflt_fn(a integer, b double precision)", "CREATE OR REPLACE FUNCTION public.dflt_fn(a integer, b double precision DEFAULT random())\n RETURNS double precision\n LANGUAGE sql\n SUPPORT not_in_snapshot\nAS $function$SELECT a + b$function$\n"),
			fn("sql_diff", "sql_diff(a double precision, b double precision)", "CREATE OR REPLACE FUNCTION public.sql_diff(a double precision, b double precision)\n RETURNS double precision\n LANGUAGE sql\n SUPPORT not_in_snapshot\nAS $function$select a - b$function$\n"),
		},
	}}}
}

// TestLoadMetadataFunctionStandInKeepsDeclaredSignature pins that a synced
// function LoadMetadata cannot install stands in with its declared result
// type and volatility, so what reads them answers as PostgreSQL does, and
// that a SQL function's stand-in is taken as the body the planner may inline
// where it judges an expression's mutability. Each code is PostgreSQL
// 12.22's and 18.7's answer with the function written in PL/pgSQL, which
// PostgreSQL does not inline either (a SQL function in its own language):
// the snapshot's server has plv8.
func TestLoadMetadataFunctionStandInKeepsDeclaredSignature(t *testing.T) {
	tests := []struct {
		name, sql, code string
	}{
		// pg: src/backend/commands/operatorcmds.c — DefineOperator
		{"operator restriction on a boolean function", "CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = js_eq, RESTRICT = eqsel)", ""},
		{"operator restriction on a text function", "CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = js_text, RESTRICT = eqsel)", CodeInvalidFunctionDefinition},
		// pg: src/backend/commands/functioncmds.c — CreateCast
		{"cast function", "CREATE CAST (mood AS integer) WITH FUNCTION js_cast(mood)", ""},
		{"SELECT INTO over the result", "SELECT plv8_fn(id) + 1 AS x INTO t_p FROM u", ""},
		{"CREATE TABLE AS over the result", "CREATE TABLE t_p AS SELECT plv8_fn(id) + 1 AS x FROM u", ""},
		// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
		{"trigger function", "CREATE TRIGGER trg BEFORE INSERT ON u FOR EACH ROW EXECUTE FUNCTION js_trg()", ""},
		// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
		{"replacement of the same result", "CREATE OR REPLACE FUNCTION plv8_fn(x int) RETURNS integer LANGUAGE sql AS 'SELECT x'", ""},
		// pg: src/backend/commands/indexcmds.c — CheckMutability
		{"index on a volatile function", "CREATE INDEX ON u (plv8_fn(id))", CodeInvalidObjectDefinition},
		{"index on an immutable function", "CREATE INDEX ON u (js_eq(id, id))", ""},
		// pg: src/backend/optimizer/util/clauses.c — inline_function
		{"index on a SQL function", "CREATE INDEX ON u (sql_fn(id))", ""},
		{"index on a SQL function of a volatile argument", "CREATE INDEX ON u (sql_fn((random() * 10)::int))", CodeInvalidObjectDefinition},
		{"index on a SECURITY DEFINER SQL function", "CREATE INDEX ON u (sd_fn(id))", CodeInvalidObjectDefinition},
		{"index on a SQL function with SET", "CREATE INDEX ON u (set_fn(id))", CodeInvalidObjectDefinition},
		{"index on a SQL function given its volatile default", "CREATE INDEX ON u (dflt_fn(id))", CodeInvalidObjectDefinition},
		{"index on a SQL function given an argument for its volatile default", "CREATE INDEX ON u (dflt_fn(id, 1))", ""},
		{"index on a SQL function replaced in PL/pgSQL", "CREATE OR REPLACE FUNCTION sql_fn(x int) RETURNS integer LANGUAGE plpgsql AS 'begin return x; end'; CREATE INDEX ON u (sql_fn(id))", CodeInvalidObjectDefinition},
		// pg: src/backend/commands/typecmds.c — findRangeSubtypeDiffFunction
		{"range difference of a volatile SQL function", "CREATE TYPE r AS RANGE (SUBTYPE = float8, SUBTYPE_DIFF = sql_diff)", CodeInvalidObjectDefinition},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tt := range tests {
			c := NewWithVersion(v)
			c.SetSearchPath([]string{"public"})
			report, err := c.LoadMetadata(context.Background(), standInFunctionsSnapshot(), LoadMetadataOptions{Full: true})
			if err != nil {
				t.Fatalf("LoadMetadata: %v", err)
			}
			for _, key := range []string{"func:public.js_eq|js_eq(a integer, b integer)", "func:public.plv8_fn|plv8_fn(x integer)", "func:public.sql_fn|sql_fn(x integer)", "func:public.sd_fn|sd_fn(x integer)", "func:public.set_fn|set_fn(x integer)", "func:public.dflt_fn|dflt_fn(a integer, b double precision)"} {
				if report.Degraded[key] == nil {
					t.Fatalf("PG%d: %s must be a stand-in, degraded %v, missing %v", v, key, report.Degraded, report.Missing)
				}
			}
			if got := execState(t, c, tt.sql); got != tt.code {
				t.Errorf("PG%d %s: %s = %q, want %q", v, tt.name, tt.sql, got, tt.code)
			}
		}
	}

	c := NewWithVersion(PG18)
	c.SetSearchPath([]string{"public"})
	if _, err := c.LoadMetadata(context.Background(), standInFunctionsSnapshot(), LoadMetadataOptions{}); err != nil {
		t.Fatal(err)
	}
	if got := execState(t, c, "SELECT plv8_fn(id) + 1 AS x INTO t_p FROM u"); got != "" {
		t.Fatalf("SELECT INTO = %q", got)
	}
	if got := columnTypes(c, requireRelation(t, c, "public", "t_p")); got["x"] != "integer" {
		t.Errorf("t_p columns = %v, want x integer", got)
	}
}

// TestFunctionResultChecksWithoutSnapshot pins that the checks the stand-ins
// answer still refuse what PostgreSQL refuses on a catalog not loaded from a
// snapshot, where the functions are defined, and that a language the server
// lacks is refused there.
func TestFunctionResultChecksWithoutSnapshot(t *testing.T) {
	const setup = `CREATE TABLE u (id int);
CREATE TYPE mood AS ENUM ('a', 'b');
CREATE FUNCTION js_text(a int, b int) RETURNS text LANGUAGE plpgsql IMMUTABLE STRICT AS 'begin return ''x''; end';
CREATE FUNCTION js_cast(m mood) RETURNS text LANGUAGE plpgsql IMMUTABLE STRICT AS 'begin return ''x''; end';
CREATE FUNCTION plv8_fn(x int) RETURNS integer LANGUAGE plpgsql AS 'begin return x; end';
CREATE FUNCTION text_trg() RETURNS text LANGUAGE plpgsql AS 'begin return ''x''; end';`
	tests := []struct {
		name, sql, code string
	}{
		{"operator restriction on a text function", "CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = js_text, RESTRICT = eqsel)", CodeInvalidFunctionDefinition},
		{"cast function of another result", "CREATE CAST (mood AS integer) WITH FUNCTION js_cast(mood)", CodeInvalidObjectDefinition},
		{"trigger function of another result", "CREATE TRIGGER trg BEFORE INSERT ON u FOR EACH ROW EXECUTE FUNCTION text_trg()", CodeInvalidObjectDefinition},
		{"index on a volatile function", "CREATE INDEX ON u (plv8_fn(id))", CodeInvalidObjectDefinition},
		{"language the server lacks", "CREATE FUNCTION f() RETURNS int LANGUAGE plv8 AS 'return 1'", CodeUndefinedObject},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tt := range tests {
			if got, _ := execCodeVersion(t, v, setup, tt.sql); got != tt.code {
				t.Errorf("PG%d %s: %s = %q, want %q", v, tt.name, tt.sql, got, tt.code)
			}
		}
	}
}

// execState runs sql on c and returns the SQLSTATE of its first error, or ""
// when every statement succeeds.
func execState(t *testing.T, c *Catalog, sql string) string {
	t.Helper()
	results, err := c.Exec(sql, nil)
	if err != nil {
		return sqlState(t, err)
	}
	for _, r := range results {
		if r.Error != nil {
			return sqlState(t, r.Error)
		}
	}
	return ""
}
