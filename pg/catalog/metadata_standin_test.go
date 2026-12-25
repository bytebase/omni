package catalog

import (
	"context"
	"strings"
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

// execScripts runs each line of sql on c as a script of its own, as Exec
// declares a script's CREATE OR REPLACE FUNCTION ahead of the statements
// before it, and returns the SQLSTATE of the first error, or "".
func execScripts(t *testing.T, c *Catalog, sql string) string {
	t.Helper()
	for _, script := range strings.Split(sql, "\n") {
		if code := execState(t, c, script); code != "" {
			return code
		}
	}
	return ""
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

// signatureStandInFunctions are the functions of signatureStandInSnapshot,
// by name and signature, and how signatureStandInSetup defines each on a
// catalog not loaded from a snapshot: of the wrong result or volatility for
// what the statements of TestLoadMetadataSignatureStandIn use it as.
var signatureStandInFunctions = []struct{ name, signature, definition string }{
	{"fb_cast", "fb_cast(mood)", "CREATE FUNCTION fb_cast(mood) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_eq", "fb_eq(integer, integer)", "CREATE FUNCTION fb_eq(integer, integer) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_restrict", "fb_restrict(internal, oid, internal, integer)", "CREATE FUNCTION fb_restrict(internal, oid, internal, integer) RETURNS text LANGUAGE internal AS 'eqsel'"},
	{"fb_join", "fb_join(internal, oid, internal, smallint, internal)", "CREATE FUNCTION fb_join(internal, oid, internal, smallint, internal) RETURNS text LANGUAGE internal AS 'eqjoinsel'"},
	{"fb_hash", "fb_hash(integer)", "CREATE FUNCTION fb_hash(integer) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_cmp", "fb_cmp(integer, integer)", "CREATE FUNCTION fb_cmp(integer, integer) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_amh", "fb_amh(internal)", "CREATE FUNCTION fb_amh(internal) RETURNS text LANGUAGE internal AS 'bthandler'"},
	{"fb_sfunc", "fb_sfunc(integer, integer)", "CREATE FUNCTION fb_sfunc(integer, integer) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_comb", "fb_comb(integer, integer)", "CREATE FUNCTION fb_comb(integer, integer) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_minv", "fb_minv(integer, integer)", "CREATE FUNCTION fb_minv(integer, integer) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 1'"},
	{"fb_msfunc8", "fb_msfunc8(bigint, integer)", "CREATE FUNCTION fb_msfunc8(bigint, integer) RETURNS bigint LANGUAGE sql IMMUTABLE AS 'SELECT $1'"},
	{"fb_final2", "fb_final2(integer)", "CREATE FUNCTION fb_final2(integer) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_pfinal", "fb_pfinal(anyelement)", "CREATE FUNCTION fb_pfinal(anyelement) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_final", "fb_final(integer)", "CREATE FUNCTION fb_final(integer) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_isfunc", "fb_isfunc(internal, integer)", "CREATE FUNCTION fb_isfunc(internal, integer) RETURNS internal LANGUAGE internal AS 'int4_avg_accum'"},
	{"fb_ifinal", "fb_ifinal(internal)", "CREATE FUNCTION fb_ifinal(internal) RETURNS numeric LANGUAGE internal AS 'numeric_avg'"},
	{"fb_icomb", "fb_icomb(internal, internal)", "CREATE FUNCTION fb_icomb(internal, internal) RETURNS internal LANGUAGE internal AS 'int8_avg_combine'"},
	{"fb_ser", "fb_ser(internal)", "CREATE FUNCTION fb_ser(internal) RETURNS text LANGUAGE internal AS 'int8_avg_serialize'"},
	{"fb_bser", "fb_bser(internal)", "CREATE FUNCTION fb_bser(internal) RETURNS bytea LANGUAGE internal AS 'int8_avg_serialize'"},
	{"fb_deser", "fb_deser(bytea, internal)", "CREATE FUNCTION fb_deser(bytea, internal) RETURNS text LANGUAGE internal AS 'int8_avg_deserialize'"},
	{"fb_from", "fb_from(internal)", "CREATE FUNCTION fb_from(internal) RETURNS text LANGUAGE internal IMMUTABLE AS 'int4in'"},
	{"fb_to", "fb_to(internal)", "CREATE FUNCTION fb_to(internal) RETURNS text LANGUAGE internal IMMUTABLE AS 'int4in'"},
	{"fb_vfrom", "fb_vfrom(internal)", "CREATE FUNCTION fb_vfrom(internal) RETURNS internal LANGUAGE internal VOLATILE AS 'int4in'"},
	{"fb_prsstart", "fb_prsstart(internal, integer)", "CREATE FUNCTION fb_prsstart(internal, integer) RETURNS text LANGUAGE internal AS 'prsd_start'"},
	{"fb_prstoken", "fb_prstoken(internal, internal, internal)", "CREATE FUNCTION fb_prstoken(internal, internal, internal) RETURNS internal LANGUAGE internal AS 'prsd_nexttoken'"},
	{"fb_prsend", "fb_prsend(internal)", "CREATE FUNCTION fb_prsend(internal) RETURNS void LANGUAGE internal AS 'prsd_end'"},
	{"fb_prslextype", "fb_prslextype(internal)", "CREATE FUNCTION fb_prslextype(internal) RETURNS internal LANGUAGE internal AS 'prsd_lextype'"},
	{"fb_lexize", "fb_lexize(internal, internal, internal, internal)", "CREATE FUNCTION fb_lexize(internal, internal, internal, internal) RETURNS text LANGUAGE internal AS 'dsimple_lexize'"},
	{"fb_conv", "fb_conv(integer, integer, cstring, internal, integer)", "CREATE FUNCTION fb_conv(integer, integer, cstring, internal, integer) RETURNS text LANGUAGE internal AS 'int4in'"},
	{"fb_conv", "fb_conv(integer, integer, cstring, internal, integer, boolean)", "CREATE FUNCTION fb_conv(integer, integer, cstring, internal, integer, boolean) RETURNS text LANGUAGE internal AS 'int4in'"},
	{"fb_vol", "fb_vol(integer)", "CREATE FUNCTION fb_vol(integer) RETURNS text LANGUAGE plpgsql AS 'begin return ''x''; end'"},
	{"fb_trg", "fb_trg()", "CREATE FUNCTION fb_trg() RETURNS text LANGUAGE plpgsql AS 'begin return ''x''; end'"},
	{"fb_evt", "fb_evt()", "CREATE FUNCTION fb_evt() RETURNS text LANGUAGE plpgsql AS 'begin return ''x''; end'"},
	{"fb_plh", "fb_plh()", "CREATE FUNCTION fb_plh() RETURNS text LANGUAGE plpgsql AS 'begin return ''x''; end'"},
	{"fb_fdwh", "fb_fdwh()", "CREATE FUNCTION fb_fdwh() RETURNS text LANGUAGE plpgsql AS 'begin return ''x''; end'"},
	{"fb_support", "fb_support(internal)", "CREATE FUNCTION fb_support(internal) RETURNS text LANGUAGE internal AS 'int4in'"},
	{"fb_diff", "fb_diff(double precision, double precision)", "CREATE FUNCTION fb_diff(double precision, double precision) RETURNS double precision LANGUAGE sql VOLATILE AS 'SELECT $1 - $2'"},
	{"fb_tdiff", "fb_tdiff(double precision, double precision)", "CREATE FUNCTION fb_tdiff(double precision, double precision) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_tmin", "fb_tmin(cstring[])", "CREATE FUNCTION fb_tmin(cstring[]) RETURNS text LANGUAGE internal IMMUTABLE STRICT AS 'int4in'"},
	{"fb_tsm", "fb_tsm(internal)", "CREATE FUNCTION fb_tsm(internal) RETURNS text LANGUAGE internal AS 'int4in'"},
	{"fb_moodeq", "fb_moodeq(mood, mood)", "CREATE FUNCTION fb_moodeq(mood, mood) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''"},
	{"fb_rows", "fb_rows()", "CREATE FUNCTION fb_rows() RETURNS text LANGUAGE sql AS 'SELECT ''x'''"},
	{"fb_missing", "fb_missing(integer)", "CREATE FUNCTION fb_missing(integer) RETURNS integer LANGUAGE sql AS 'SELECT 1'"},
}

// signatureStandInSnapshot holds the functions of signatureStandInFunctions
// with definitions LoadMetadata cannot install as declared: sync reports an
// internal function's definition as its prosrc alone, which does not parse,
// and fb_missing, in a language the snapshot does not carry, returns a type
// it lacks, which the declared form needs. Each gets the stand-in
// built from its signature, which returns text and is VOLATILE.
func signatureStandInSnapshot() *metadata.DatabaseSchemaMetadata {
	var fns []*metadata.FunctionMetadata
	for _, f := range signatureStandInFunctions {
		def := f.name
		if f.name == "fb_missing" {
			def = "CREATE OR REPLACE FUNCTION public.fb_missing(integer)\n RETURNS missing_type\n LANGUAGE plv8\nAS $function$ return 1 $function$\n"
		}
		fns = append(fns, &metadata.FunctionMetadata{Name: f.name, Signature: f.signature, Definition: def})
	}
	return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:      "public",
		EnumTypes: []*metadata.EnumTypeMetadata{{Name: "mood", Values: []string{"a", "b"}}},
		Tables:    []*metadata.TableMetadata{{Name: "u", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer", Nullable: true}}}},
		Functions: fns,
	}}}
}

// signatureStandInSetup defines on a catalog not loaded from a snapshot
// what signatureStandInSnapshot holds, each function as
// signatureStandInFunctions says.
func signatureStandInSetup() string {
	var b strings.Builder
	b.WriteString("CREATE TYPE mood AS ENUM ('a', 'b');\nCREATE TABLE u (id integer);\n")
	for _, f := range signatureStandInFunctions {
		b.WriteString(f.definition + ";\n")
	}
	return b.String()
}

// TestLoadMetadataSignatureStandIn pins that a check reading what a
// function returns or how it is marked takes the stand-in LoadMetadata
// builds from a function's signature alone, whose text result and
// attributes are not the server's, unless ALTER FUNCTION has set the
// attribute since, and still refuses the same statement on a function of the
// wrong result or volatility on a catalog not loaded from a snapshot. standIn is the answer on the stand-in; fresh12 and fresh18
// are PostgreSQL 12.22's and 18.7's on signatureStandInSetup.
func TestLoadMetadataSignatureStandIn(t *testing.T) {
	tests := []struct {
		name, sql                 string
		standIn, fresh12, fresh18 string
	}{
		// pg: src/backend/commands/functioncmds.c — CreateCast
		{"cast function", "CREATE CAST (mood AS integer) WITH FUNCTION fb_cast(mood)", "", "42P17", "42P17"},
		// pg: src/backend/catalog/pg_operator.c — OperatorValidateParams
		{"restriction of an operator", "CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = fb_eq, RESTRICT = eqsel)", "", "42P13", "42P13"},
		{"altered restriction of an operator", "CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = fb_eq); ALTER OPERATOR === (integer, integer) SET (RESTRICT = eqsel)", "", "42P13", "42P13"},
		// pg: src/backend/commands/operatorcmds.c — ValidateRestrictionEstimator, ValidateJoinEstimator
		{"operator over a replaced function", "CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = fb_eq)\nCREATE OR REPLACE FUNCTION fb_eq(integer, integer) RETURNS boolean LANGUAGE sql IMMUTABLE AS 'SELECT true'; ALTER OPERATOR === (integer, integer) SET (RESTRICT = eqsel)", "", "42P13", "42P13"},
		{"restriction estimator", "CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq, RESTRICT = fb_restrict)", "", "42P17", "42P17"},
		{"join estimator", "CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq, JOIN = fb_join)", "", "42P17", "42P17"},
		// pg: src/backend/catalog/pg_operator.c — OperatorUpd (12), UpdateOperatorLinks (18)
		{"commutator of another result", "CREATE OPERATOR ==== (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq); CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = fb_eq, COMMUTATOR = ====)", "", "", "42P13"},
		// pg: src/backend/commands/opclasscmds.c — assignOperTypes, assignProcTypes
		{"operator of an operator class", "CREATE OPERATOR === (LEFTARG = integer, RIGHTARG = integer, FUNCTION = fb_eq); CREATE OPERATOR CLASS hc FOR TYPE integer USING hash AS OPERATOR 1 ===", "", "42P17", "42P17"},
		{"hash function of an operator class", "CREATE OPERATOR CLASS hc FOR TYPE integer USING hash AS OPERATOR 1 =, FUNCTION 1 fb_hash(integer)", "", "42P17", "42P17"},
		{"btree comparison function of an operator class", "CREATE OPERATOR CLASS bc FOR TYPE integer USING btree AS OPERATOR 1 <, FUNCTION 1 fb_cmp(integer, integer)", "", "42P17", "42P17"},
		// pg: src/backend/commands/amcmds.c — lookup_am_handler_func
		{"access method handler", "CREATE ACCESS METHOD am TYPE INDEX HANDLER fb_amh", "", "42809", "42809"},
		// pg: src/backend/catalog/pg_aggregate.c — AggregateCreate
		{"transition function", "CREATE AGGREGATE ag(integer) (SFUNC = fb_sfunc, STYPE = integer)", "", "42804", "42804"},
		{"combine function", "CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, COMBINEFUNC = fb_comb)", "", "42804", "42804"},
		{"inverse transition function", "CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, MSFUNC = int4pl, MINVFUNC = fb_minv, MSTYPE = integer)", "", "42P13", "42P13"},
		{"inverse transition function made not strict", "ALTER FUNCTION fb_minv(integer, integer) CALLED ON NULL INPUT; CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, MSFUNC = int4pl, MINVFUNC = fb_minv, MSTYPE = integer)", "42P13", "42P13", "42P13"},
		{"replacement of a final function, then a drop of the result type", "CREATE TYPE mood2 AS ENUM ('a'); CREATE FUNCTION mfin(integer) RETURNS mood2 LANGUAGE sql AS 'SELECT ''a''::mood2'; CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = mfin); CREATE OR REPLACE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = fb_final); DROP FUNCTION mfin(integer); DROP TYPE mood2", "2BP01", "42P13", "42P13"},
		{"forward transition function of a strict inverse", "CREATE FUNCTION inv8(bigint, integer) RETURNS bigint LANGUAGE sql IMMUTABLE STRICT AS 'SELECT $1'; CREATE FUNCTION mfin8(bigint) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 1'; CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, MSFUNC = fb_msfunc8, MINVFUNC = inv8, MSTYPE = bigint, MFINALFUNC = mfin8)", "42P13", "42P13", "42P13"},
		{"final function against the moving one", "CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = fb_final, MSFUNC = int4pl, MINVFUNC = int4mi, MSTYPE = integer)", "", "42P13", "42P13"},
		{"result of the moving implementation", "CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = fb_final, MSFUNC = int4pl, MINVFUNC = int4mi, MSTYPE = integer); CREATE VIEW va AS SELECT ag(id) + 1 AS x FROM u", "", "42P13", "42P13"},
		{"moving result of type internal", "CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = fb_final, MSFUNC = int4_accum, MINVFUNC = int4_accum_inv, MSTYPE = internal)", "42P13", "42P13", "42P13"},
		{"aggregate over a replaced final function", "CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = fb_final)\nCREATE OR REPLACE FUNCTION fb_final(integer) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT $1'; CREATE VIEW va AS SELECT ag(id) + 1 AS x FROM u", "", "42P13", "42P13"},
		{"aggregate over a final function replaced by another stand-in, then defined", "CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = fb_final)\nCREATE OR REPLACE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = fb_final2)\nCREATE OR REPLACE FUNCTION fb_final2(integer) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT $1'; CREATE VIEW va AS SELECT ag(id) + 1 AS x FROM u", "", "42P13", "42P13"},
		{"aggregate over a polymorphic final function, defined", "CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = fb_pfinal)\nCREATE OR REPLACE FUNCTION fb_pfinal(anyelement) RETURNS anyelement LANGUAGE sql IMMUTABLE AS 'SELECT $1'; CREATE VIEW va AS SELECT ag(id) + 1 AS x FROM u", "", "42P13", "42P13"},
		{"replacement of another moving result", "CREATE FUNCTION mtext(integer) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT ''x'''; CREATE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer); CREATE OR REPLACE AGGREGATE ag(integer) (SFUNC = int4pl, STYPE = integer, FINALFUNC = fb_final, MSFUNC = int4pl, MINVFUNC = int4mi, MSTYPE = integer, MFINALFUNC = mtext)", "42P13", "42P13", "42P13"},
		{"serialization function", "CREATE AGGREGATE ag(integer) (SFUNC = fb_isfunc, STYPE = internal, FINALFUNC = fb_ifinal, COMBINEFUNC = fb_icomb, SERIALFUNC = fb_ser, DESERIALFUNC = fb_deser)", "", "42804", "42804"},
		{"deserialization function", "CREATE AGGREGATE ag(integer) (SFUNC = fb_isfunc, STYPE = internal, FINALFUNC = fb_ifinal, COMBINEFUNC = fb_icomb, SERIALFUNC = fb_bser, DESERIALFUNC = fb_deser)", "", "42804", "42804"},
		// pg: src/backend/commands/functioncmds.c — CreateTransform, check_transform_function
		{"FROM SQL function", "CREATE TRANSFORM FOR mood LANGUAGE plpgsql (FROM SQL WITH FUNCTION fb_from(internal))", "", "42P17", "42P17"},
		{"TO SQL function", "CREATE TRANSFORM FOR mood LANGUAGE plpgsql (TO SQL WITH FUNCTION fb_to(internal))", "", "42P17", "42P17"},
		{"volatile transform function", "CREATE TRANSFORM FOR mood LANGUAGE plpgsql (FROM SQL WITH FUNCTION fb_vfrom(internal))", "", "42P17", "42P17"},
		// pg: src/backend/commands/tsearchcmds.c — get_ts_parser_func, get_ts_template_func
		{"text search parser", "CREATE TEXT SEARCH PARSER p (START = fb_prsstart, GETTOKEN = fb_prstoken, END = fb_prsend, LEXTYPES = fb_prslextype)", "", "42P17", "42P17"},
		{"text search template", "CREATE TEXT SEARCH TEMPLATE tt (LEXIZE = fb_lexize)", "", "42P17", "42P17"},
		// pg: src/backend/commands/conversioncmds.c — CreateConversionCommand
		{"conversion function", "CREATE CONVERSION cv FOR 'LATIN1' TO 'UTF8' FROM fb_conv", "", "42P17", "42P17"},
		// pg: src/backend/commands/indexcmds.c — CheckMutability, CheckPredicate
		{"index expression", "CREATE INDEX ON u (fb_vol(id))", "", "42P17", "42P17"},
		{"index expression of a function made stable", "ALTER FUNCTION fb_vol(integer) STABLE; CREATE INDEX ON u (fb_vol(id))", "42P17", "42P17", "42P17"},
		{"index expression of a volatile argument", "CREATE INDEX ON u (fb_vol((random() * 10)::int))", "42P17", "42P17", "42P17"},
		{"index predicate", "CREATE INDEX ON u (id) WHERE fb_vol(id) IS NOT NULL", "", "42P17", "42P17"},
		{"index on a strict SQL function calling it", "CREATE FUNCTION g(x integer) RETURNS text STRICT LANGUAGE sql AS 'SELECT public.fb_vol(x)'; CREATE INDEX ON u (g(id))", "", "42P17", "42P17"},
		// pg: src/backend/catalog/heap.c — cookDefault
		{"generation expression", "ALTER TABLE u ADD COLUMN g text GENERATED ALWAYS AS (fb_vol(id)) STORED", "", "42P17", "42P17"},
		// pg: src/backend/commands/tablecmds.c — ComputePartitionAttrs
		{"partition key", "CREATE TABLE pt (id integer) PARTITION BY RANGE ((fb_vol(id)))", "", "42P17", "42P17"},
		// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
		{"trigger function", "CREATE TRIGGER trg BEFORE INSERT ON u FOR EACH ROW EXECUTE FUNCTION fb_trg()", "", "42P17", "42P17"},
		// pg: src/backend/commands/event_trigger.c — CreateEventTrigger
		{"event trigger function", "CREATE EVENT TRIGGER et ON ddl_command_start EXECUTE FUNCTION fb_evt()", "", "42P17", "42P17"},
		// pg: src/backend/commands/proclang.c — CreateProceduralLanguage
		{"language handler", "CREATE LANGUAGE pl HANDLER fb_plh", "", "42809", "42809"},
		// pg: src/backend/commands/foreigncmds.c — lookup_fdw_handler_func
		{"foreign-data wrapper handler", "CREATE FOREIGN DATA WRAPPER w HANDLER fb_fdwh", "", "42809", "42809"},
		// pg: src/backend/commands/functioncmds.c — interpret_func_support
		{"planner support function", "CREATE FUNCTION sp(x integer) RETURNS integer LANGUAGE sql SUPPORT fb_support AS 'SELECT x'", "", "42P17", "42P17"},
		// pg: src/backend/commands/typecmds.c — findRangeSubtypeDiffFunction
		{"range difference function of another volatility", "CREATE TYPE fr AS RANGE (SUBTYPE = float8, SUBTYPE_DIFF = fb_diff)", "", "42P17", "42P17"},
		{"range difference function made volatile", "ALTER FUNCTION fb_diff(double precision, double precision) VOLATILE; CREATE TYPE fr AS RANGE (SUBTYPE = float8, SUBTYPE_DIFF = fb_diff)", "42P17", "42P17", "42P17"},
		{"range difference function of another result", "CREATE TYPE fr AS RANGE (SUBTYPE = float8, SUBTYPE_DIFF = fb_tdiff)", "", "42P17", "42P17"},
		// pg: src/backend/commands/typecmds.c — findTypeTypmodinFunction
		{"type modifier input function", "CREATE TYPE bt; CREATE FUNCTION bt_in(cstring) RETURNS bt LANGUAGE internal IMMUTABLE STRICT AS 'int4in'; CREATE FUNCTION bt_out(bt) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out'; CREATE TYPE bt (INPUT = bt_in, OUTPUT = bt_out, TYPMOD_IN = fb_tmin, INTERNALLENGTH = 4, PASSEDBYVALUE, ALIGNMENT = int4)", "", "42P17", "42P17"},
		// pg: src/backend/parser/parse_clause.c — transformRangeTableSample
		{"tablesample method", "CREATE VIEW vt AS SELECT * FROM u TABLESAMPLE fb_tsm(10)", "", "42809", "42809"},
		// pg: src/backend/parser/parse_clause.c — transformJoinUsingClause
		{"JOIN USING operator", "CREATE OPERATOR = (LEFTARG = mood, RIGHTARG = mood, FUNCTION = fb_moodeq); CREATE TABLE a (m mood); CREATE TABLE b (m mood); CREATE VIEW vj AS SELECT * FROM a JOIN b USING (m)", "", "42804", "42804"},
		// pg: src/backend/parser/parse_func.c — ParseFuncOrColumn
		{"window call", "CREATE VIEW vw AS SELECT fb_vol(id) OVER () FROM u", "", "42809", "42809"},
		// pg: src/backend/parser/parse_relation.c — addRangeTableEntryForFunction
		{"column definition list", "CREATE VIEW vc AS SELECT * FROM fb_rows() AS t(a integer, b text)", "", "42601", "42601"},
		// pg: src/backend/commands/functioncmds.c — AlterFunction
		{"rows of a function", "ALTER FUNCTION fb_vol(integer) ROWS 10", "", "22023", "22023"},
		{"rows of a function returning a type the snapshot lacks", "ALTER FUNCTION fb_missing(integer) ROWS 10", "", "22023", "22023"},
		// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
		{"replacement of another result", "CREATE OR REPLACE FUNCTION fb_vol(x integer) RETURNS integer LANGUAGE sql AS 'SELECT x'", "", "42P13", "42P13"},
		{"replacement then judged as it is", "CREATE OR REPLACE FUNCTION fb_vol(x integer) RETURNS integer LANGUAGE plpgsql AS 'begin return x; end'; CREATE INDEX ON u (fb_vol(id))", "42P17", "42P13", "42P13"},
	}
	setup := signatureStandInSetup()
	for _, v := range []Version{PG12, PG18} {
		for _, tt := range tests {
			c := NewWithVersion(v)
			c.SetSearchPath([]string{"public"})
			report, err := c.LoadMetadata(context.Background(), signatureStandInSnapshot(), LoadMetadataOptions{Full: true})
			if err != nil {
				t.Fatalf("LoadMetadata: %v", err)
			}
			for _, f := range signatureStandInFunctions {
				key := "func:public." + f.name + "|" + f.signature
				if report.Degraded[key] == nil {
					t.Fatalf("PG%d: %s must be a stand-in, degraded %v, missing %v", v, key, report.Degraded, report.Missing)
				}
			}
			if got := execScripts(t, c, tt.sql); got != tt.standIn {
				t.Errorf("PG%d %s on the stand-in: %s = %q, want %q", v, tt.name, tt.sql, got, tt.standIn)
			}
			fresh := tt.fresh18
			if v == PG12 {
				fresh = tt.fresh12
			}
			defined, err := LoadSQLWithVersion(setup, v)
			if err != nil {
				t.Fatalf("PG%d setup: %v", v, err)
			}
			if got := execScripts(t, defined, tt.sql); got != fresh {
				t.Errorf("PG%d %s on a defined function: %s = %q, want %q", v, tt.name, tt.sql, got, fresh)
			}
		}
	}
}
