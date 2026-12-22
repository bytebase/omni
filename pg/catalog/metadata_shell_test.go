package catalog

import (
	"context"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// extensionTypesSnapshot is a snapshot of a database with PostGIS and isn.
// Bytebase syncs their functions but not their base types, so geometry and
// isbn13 exist only as the shells their C input functions make.
func extensionTypesSnapshot() *metadata.DatabaseSchemaMetadata {
	cFunc := func(name, signature, result, symbol string) *metadata.FunctionMetadata {
		return &metadata.FunctionMetadata{
			Name:       name,
			Signature:  signature,
			SkipDump:   true,
			Definition: "CREATE OR REPLACE FUNCTION public." + signature + "\n RETURNS " + result + "\n LANGUAGE c\n IMMUTABLE PARALLEL SAFE STRICT\nAS '$libdir/postgis-3', $function$" + symbol + "$function$\n",
		}
	}
	column := func(name, typ string) *metadata.ColumnMetadata {
		return &metadata.ColumnMetadata{Name: name, Type: typ, Nullable: true}
	}
	return &metadata.DatabaseSchemaMetadata{
		ForeignDataWrappers: []*metadata.ForeignDataWrapperMetadata{{Name: "fdw"}},
		ForeignServers:      []*metadata.ForeignServerMetadata{{Name: "srv", Fdw: "fdw"}},
		Extensions: []*metadata.ExtensionMetadata{
			{Name: "postgis", Schema: "public", Version: "3.5.2"},
			{Name: "isn", Schema: "public", Version: "1.2"},
		},
		Schemas: []*metadata.SchemaMetadata{{
			Name: "public",
			Functions: []*metadata.FunctionMetadata{
				cFunc("geometry_in", "geometry_in(cstring)", "geometry", "LWGEOM_in"),
				cFunc("geometry_out", "geometry_out(geometry)", "cstring", "LWGEOM_out"),
				cFunc("st_geomfromtext", "st_geomfromtext(text)", "geometry", "LWGEOM_from_text"),
				cFunc("st_astext", "st_astext(geometry)", "text", "LWGEOM_asText"),
				cFunc("isbn13_in", "isbn13_in(cstring)", "isbn13", "isbn_in"),
				cFunc("isbn13_out", "isbn13_out(isbn13)", "cstring", "isn_out"),
			},
			Tables: []*metadata.TableMetadata{
				{Name: "t", Columns: []*metadata.ColumnMetadata{column("id", "integer"), column("g", "geometry"), column("b", "text"), column("i", "isbn13")}},
				{Name: "tp", Columns: []*metadata.ColumnMetadata{column("id", "integer"), column("g", "geometry(Point,4326)")}},
				{Name: "ta", Columns: []*metadata.ColumnMetadata{column("id", "integer"), column("g", "geometry[]"), column("i", "public.isbn13[]")}},
				{Name: "u", Columns: []*metadata.ColumnMetadata{column("id", "integer")}},
			},
			ExternalTables: []*metadata.ExternalTableMetadata{{
				Name:               "ft",
				ExternalServerName: "srv",
				Columns:            []*metadata.ColumnMetadata{column("id", "integer"), column("g", "geometry(Point,4326)")},
			}},
		}},
	}
}

func loadExtensionTypesSnapshot(t *testing.T, v Version) (*Catalog, *LoadMetadataReport) {
	t.Helper()
	c := NewWithVersion(v)
	c.SetSearchPath([]string{"public"})
	report, err := c.LoadMetadata(context.Background(), extensionTypesSnapshot(), LoadMetadataOptions{Full: true})
	if err != nil {
		t.Fatalf("LoadMetadata: %v", err)
	}
	return c, report
}

// TestLoadMetadataExtensionBaseTypes pins that a type a snapshot's server
// defines but the snapshot carries only as a shell (an extension's base type)
// is not refused as a shell: a statement using it answers as on the server,
// and a table with a column of it installs as defined. Each code is
// PostgreSQL 12.22's and 18.7's answer (from the release a row names) with
// isn's isbn13, citext's citext for a varlena layout (geometry's is varlena
// with MAIN storage), and a base type with a modifier input function
// (geometry(Point,4326) has one).
func TestLoadMetadataExtensionBaseTypes(t *testing.T) {
	tests := []struct {
		name, sql, code string
		from            Version // the first release with the statement's syntax
	}{
		// pg: src/backend/parser/parse_type.c — typenameType
		{"add column", "ALTER TABLE t ADD COLUMN h geometry", "", 0},
		{"add column of isbn13", "ALTER TABLE t ADD COLUMN i2 isbn13", "", 0},
		// pg: src/backend/parser/parse_type.c — typenameTypeMod
		{"add column with modifiers", "ALTER TABLE t ADD COLUMN h geometry(Point,4326)", "", 0},
		{"alter column type", "ALTER TABLE t ALTER COLUMN b TYPE geometry USING st_geomfromtext(b)", "", 0},
		{"alter column type with modifiers", "ALTER TABLE tp ALTER COLUMN g TYPE geometry(Point,3857)", "", 0},
		{"default cast", "ALTER TABLE t ALTER COLUMN g SET DEFAULT 'POINT(0 0)'::geometry", "", 0},
		{"create table", "CREATE TABLE t2 (i isbn13, g geometry(Point,4326) DEFAULT 'POINT(0 0)'::geometry)", "", 0},
		{"array column", "CREATE TABLE t3 (g geometry[], i isbn13[])", "", 0},
		// pg: src/backend/commands/functioncmds.c — interpret_function_parameter_list, compute_return_type
		{"SQL function argument and result", "CREATE FUNCTION f(g geometry) RETURNS geometry LANGUAGE sql AS 'SELECT g'", "", 0},
		// pg: src/backend/commands/operatorcmds.c — DefineOperator
		{"operator", "CREATE FUNCTION gg(a geometry, b geometry) RETURNS boolean LANGUAGE sql AS 'SELECT true'; CREATE OPERATOR ### (LEFTARG = geometry, RIGHTARG = geometry, FUNCTION = gg)", "", 0},
		// pg: src/backend/commands/aggregatecmds.c — DefineAggregate
		{"aggregate", "CREATE FUNCTION gsf(s geometry, v geometry) RETURNS geometry LANGUAGE sql AS 'SELECT v'; CREATE AGGREGATE my_last(geometry) (SFUNC = gsf, STYPE = geometry)", "", 0},
		{"domain and composite", "CREATE DOMAIN d AS geometry; CREATE TYPE comp AS (g geometry)", "", 0},
		{"SELECT INTO", "SELECT id, g, st_astext(g) AS wkt INTO t_wkt FROM t", "", 0},
		// pg: src/backend/catalog/heap.c — CheckAttributeType
		{"stored generated column", "ALTER TABLE t ADD COLUMN h geometry GENERATED ALWAYS AS (st_geomfromtext(b)) STORED", "", 0},
		{"virtual generated column", "ALTER TABLE t ADD COLUMN h geometry GENERATED ALWAYS AS (NULL) VIRTUAL", CodeFeatureNotSupported, PG18},
		// pg: src/backend/commands/tablecmds.c — ATExecSetStorage, GetAttributeCompression
		{"storage", "ALTER TABLE tp ALTER COLUMN g SET STORAGE EXTERNAL", "", 0},
		{"compression", "ALTER TABLE tp ALTER COLUMN g SET COMPRESSION pglz", "", PG14},
		// pg: src/backend/commands/sequence.c — init_params
		{"sequence of the type", "CREATE SEQUENCE sq AS isbn13", CodeInvalidParameterValue, 0},
		// A table with a column of the type installed as defined.
		{"alter a table with modifiers", "ALTER TABLE tp ALTER COLUMN g TYPE geometry", "", 0},
		{"alter a foreign table", "ALTER FOREIGN TABLE ft ALTER COLUMN g SET DEFAULT NULL", "", 0},
		// A shell made after the load is one.
		{"shell the statement makes", "CREATE TYPE sh; ALTER TABLE u ADD COLUMN s sh", CodeUndefinedObject, 0},
		{"shell a C function makes", "CREATE FUNCTION newt_in(cstring) RETURNS newt LANGUAGE internal IMMUTABLE STRICT AS 'int4in'; ALTER TABLE u ADD COLUMN n newt", CodeUndefinedObject, 0},
	}
	for _, v := range []Version{PG12, PG18} {
		c, report := loadExtensionTypesSnapshot(t, v)
		if len(report.Degraded) != 0 || len(report.Missing) != 0 {
			t.Fatalf("PG%d: want every object installed as defined, degraded %v, missing %v", v, report.Degraded, report.Missing)
		}
		if got := columnTypes(c, requireRelation(t, c, "public", "tp")); got["g"] != "geometry" {
			t.Errorf("PG%d: tp columns = %v, want g geometry", v, got)
		}
		if got := columnTypes(c, requireRelation(t, c, "public", "ta")); got["g"] != "geometry[]" || got["i"] != "isbn13[]" {
			t.Errorf("PG%d: ta columns = %v, want geometry[] and isbn13[]", v, got)
		}
		if ft := requireRelation(t, c, "public", "ft"); ft.RelKind != 'f' {
			t.Errorf("PG%d: ft relkind = %q, want a foreign table", v, ft.RelKind)
		}
		for _, tt := range tests {
			if v < tt.from {
				continue
			}
			c, _ := loadExtensionTypesSnapshot(t, v)
			if got := stmtState(t, c, tt.sql); got != tt.code {
				t.Errorf("PG%d %s: %s = %q, want %q", v, tt.name, tt.sql, got, tt.code)
			}
		}
	}
}

// TestShellTypeRefusedWithoutSnapshot pins that a shell type is refused as
// PostgreSQL 12.22 and 18.7 refuse it on a catalog not loaded from a
// snapshot, the shell a C function's result makes among them.
func TestShellTypeRefusedWithoutSnapshot(t *testing.T) {
	const setup = `CREATE TABLE u (id int, s text);
CREATE FUNCTION geometry_in(cstring) RETURNS geometry LANGUAGE internal IMMUTABLE STRICT AS 'int4in';`
	tests := []struct {
		name, sql, code string
	}{
		{"add column", "ALTER TABLE u ADD COLUMN g geometry", CodeUndefinedObject},
		{"default cast", "ALTER TABLE u ALTER COLUMN s SET DEFAULT 'x'::geometry", CodeUndefinedObject},
		{"modifiers", "ALTER TABLE u ADD COLUMN g geometry(5)", CodeSyntaxError},
		{"array", "ALTER TABLE u ADD COLUMN g geometry[]", CodeUndefinedObject},
		{"SQL function argument", "CREATE FUNCTION f(g geometry) RETURNS int LANGUAGE sql AS 'SELECT 1'", CodeInvalidFunctionDefinition},
		{"shell the statement makes", "CREATE TYPE sh; ALTER TABLE u ADD COLUMN x sh", CodeUndefinedObject},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tt := range tests {
			if got, _ := execCodeVersion(t, v, setup, tt.sql); got != tt.code {
				t.Errorf("PG%d %s: %s = %q, want %q", v, tt.name, tt.sql, got, tt.code)
			}
		}
	}
}

// stmtState runs sql on c and returns the SQLSTATE of its first error, or ""
// when every statement succeeds.
func stmtState(t *testing.T, c *Catalog, sql string) string {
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
