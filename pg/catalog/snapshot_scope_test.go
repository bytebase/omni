package catalog

import (
	"context"
	"fmt"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// snapshotScopeMeta is a synced database with a table, a schema, a bundled
// extension (hstore) and one the catalog does not bundle (mysql_fdw),
// whose wrapper the sync leaves out with every other wrapper an extension
// owns.
func snapshotScopeMeta(extensions ...string) *metadata.DatabaseSchemaMetadata {
	meta := &metadata.DatabaseSchemaMetadata{
		Name: "postgres",
		Schemas: []*metadata.SchemaMetadata{{
			Name: "public",
			Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{
				{Name: "a", Type: "integer", Position: 1},
				{Name: "b", Type: "text", Position: 2},
			}}},
		}, {Name: "s2"}},
	}
	for _, name := range extensions {
		meta.Extensions = append(meta.Extensions, &metadata.ExtensionMetadata{Name: name, Schema: "public"})
	}
	return meta
}

func loadScopeSnapshot(t *testing.T, v Version, extensions ...string) *Catalog {
	t.Helper()
	c := NewWithVersion(v)
	c.SetSearchPath([]string{"public"})
	if _, err := c.LoadMetadata(context.Background(), snapshotScopeMeta(extensions...), LoadMetadataOptions{Full: true}); err != nil {
		t.Fatal(err)
	}
	return c
}

// TestSnapshotTakesObjectsItDoesNotHold holds a catalog loaded from a
// snapshot to what PostgreSQL 12.22 and 18.7 do when the object a statement
// names exists: a snapshot holds no aggregate, operator, operator class or
// family, event trigger, rule or collation, no wrapper an extension made,
// and no schema the sync leaves out, so a statement naming one is taken.
// The same statement on a catalog that is no snapshot, where the object is
// missing, is refused as PostgreSQL refuses it then.
func TestSnapshotTakesObjectsItDoesNotHold(t *testing.T) {
	tests := []struct {
		name, sql string
		code      string // PostgreSQL's code for the statement when the object is missing
		from      Version
	}{
		{"comment on aggregate", "COMMENT ON AGGREGATE myagg(int) IS 'x'", CodeUndefinedFunction, PG12},
		{"drop aggregate", "DROP AGGREGATE myagg(int)", CodeUndefinedFunction, PG12},
		{"alter aggregate owner", "ALTER AGGREGATE myagg(int) OWNER TO CURRENT_USER", CodeUndefinedFunction, PG12},
		{"alter aggregate rename", "ALTER AGGREGATE myagg(int) RENAME TO myagg2", CodeUndefinedFunction, PG12},
		{"alter aggregate set schema", "ALTER AGGREGATE myagg(int) SET SCHEMA s2", CodeUndefinedFunction, PG12},
		{"alter extension add aggregate", "ALTER EXTENSION hstore ADD AGGREGATE myagg(int)", CodeUndefinedFunction, PG12},
		{"create aggregate sortop", "CREATE AGGREGATE a2(int) (SFUNC = int4pl, STYPE = int, SORTOP = ===)", CodeUndefinedFunction, PG12},
		{"comment on operator", "COMMENT ON OPERATOR === (int, int) IS 'x'", CodeUndefinedFunction, PG12},
		{"alter operator owner", "ALTER OPERATOR === (int, int) OWNER TO CURRENT_USER", CodeUndefinedFunction, PG12},
		{"alter operator set schema", "ALTER OPERATOR === (int, int) SET SCHEMA s2", CodeUndefinedFunction, PG12},
		{"comment on operator class", "COMMENT ON OPERATOR CLASS myopc USING btree IS 'x'", CodeUndefinedObject, PG12},
		{"comment on operator family", "COMMENT ON OPERATOR FAMILY myopf USING btree IS 'x'", CodeUndefinedObject, PG12},
		{"alter operator class owner", "ALTER OPERATOR CLASS myopc USING btree OWNER TO CURRENT_USER", CodeUndefinedObject, PG12},
		{"alter operator class rename", "ALTER OPERATOR CLASS myopc USING btree RENAME TO myopc2", CodeUndefinedObject, PG12},
		{"alter operator class set schema", "ALTER OPERATOR CLASS myopc USING btree SET SCHEMA s2", CodeUndefinedObject, PG12},
		{"alter operator family owner", "ALTER OPERATOR FAMILY myopf USING btree OWNER TO CURRENT_USER", CodeUndefinedObject, PG12},
		{"alter operator family rename", "ALTER OPERATOR FAMILY myopf USING btree RENAME TO myopf2", CodeUndefinedObject, PG12},
		{"alter operator family set schema", "ALTER OPERATOR FAMILY myopf USING btree SET SCHEMA s2", CodeUndefinedObject, PG12},
		{"comment on event trigger", "COMMENT ON EVENT TRIGGER et IS 'x'", CodeUndefinedObject, PG12},
		{"alter event trigger owner", "ALTER EVENT TRIGGER et OWNER TO CURRENT_USER", CodeUndefinedObject, PG12},
		{"alter event trigger rename", "ALTER EVENT TRIGGER et RENAME TO et2", CodeUndefinedObject, PG12},
		{"alter event trigger disable", "ALTER EVENT TRIGGER et DISABLE", CodeUndefinedObject, PG12},
		{"drop event trigger", "DROP EVENT TRIGGER et", CodeUndefinedObject, PG12},
		{"alter collation set schema", "ALTER COLLATION mycoll SET SCHEMA s2", CodeUndefinedObject, PG12},
		{"comment on rule", "COMMENT ON RULE r ON t IS 'x'", CodeUndefinedObject, PG12},
		{"comment on wrapper", "COMMENT ON FOREIGN DATA WRAPPER mysql_fdw IS 'x'", CodeUndefinedObject, PG12},
		{"create server", "CREATE SERVER srv FOREIGN DATA WRAPPER mysql_fdw OPTIONS (host 'x')", CodeUndefinedObject, PG12},
		{"alter wrapper owner", "ALTER FOREIGN DATA WRAPPER mysql_fdw OWNER TO CURRENT_USER", CodeUndefinedObject, PG12},
		{"alter wrapper rename", "ALTER FOREIGN DATA WRAPPER mysql_fdw RENAME TO pf2", CodeUndefinedObject, PG12},
		{"alter wrapper handler", "ALTER FOREIGN DATA WRAPPER mysql_fdw NO HANDLER", CodeUndefinedObject, PG12},
		{"publication tables in schema", "CREATE PUBLICATION p FOR TABLES IN SCHEMA _timescaledb_internal", CodeUndefinedSchema, PG15},
		{"alter publication add tables in schema", "ALTER PUBLICATION p ADD TABLES IN SCHEMA _timescaledb_internal", CodeUndefinedSchema, PG15},
		{"comment on schema", "COMMENT ON SCHEMA _timescaledb_internal IS 'x'", CodeUndefinedSchema, PG12},
		{"alter schema owner", "ALTER SCHEMA _timescaledb_internal OWNER TO CURRENT_USER", CodeUndefinedSchema, PG12},
		{"alter schema rename", "ALTER SCHEMA cron RENAME TO cron2", CodeUndefinedSchema, PG12},
		{"grant on schema", "GRANT USAGE ON SCHEMA cron TO PUBLIC", CodeUndefinedSchema, PG12},
		{"revoke on schema", "REVOKE USAGE ON SCHEMA cron FROM PUBLIC", CodeUndefinedSchema, PG12},
		{"default privileges in schema", "ALTER DEFAULT PRIVILEGES IN SCHEMA _timescaledb_internal GRANT SELECT ON TABLES TO PUBLIC", CodeUndefinedSchema, PG12},
		{"alter extension add schema", "ALTER EXTENSION hstore ADD SCHEMA cron", CodeUndefinedSchema, PG12},
		{"drop schema", "DROP SCHEMA cron", CodeUndefinedSchema, PG12},
	}
	for _, v := range []Version{PG12, PG18} {
		snap := loadScopeSnapshot(t, v, "hstore", "mysql_fdw")
		for _, tc := range tests {
			if v < tc.from {
				continue
			}
			t.Run(fmt.Sprintf("%s/%d", tc.name, v), func(t *testing.T) {
				if err := execAll(snap.Clone(), tc.sql); err != nil {
					t.Errorf("snapshot: %v", err)
				}
				c := NewWithVersion(v)
				if err := execAll(c, "CREATE EXTENSION hstore; CREATE EXTENSION mysql_fdw; CREATE TABLE t (a int, b text); CREATE SCHEMA s2"); err != nil {
					t.Fatal(err)
				}
				assertErrorCode(t, execAll(c, tc.sql), tc.code)
			})
		}
	}
}

// TestSnapshotTakesTypesItDoesNotHold checks that an aggregate is taken on a
// snapshot when an argument type it names is one the snapshot does not hold:
// LoadMetadata installs no range type, so a range type the sync read is
// missing from the catalog. PostgreSQL 12.22 and 18.7 take the statement
// when the aggregate and its type exist.
func TestSnapshotTakesTypesItDoesNotHold(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		meta := snapshotScopeMeta()
		meta.Schemas[0].RangeTypes = []*metadata.RangeTypeMetadata{{Name: "myrange", Subtype: "integer"}}
		c := NewWithVersion(v)
		c.SetSearchPath([]string{"public"})
		if _, err := c.LoadMetadata(context.Background(), meta, LoadMetadataOptions{Full: true}); err != nil {
			t.Fatal(err)
		}
		if err := execAll(c, "DROP AGGREGATE myagg(myrange)"); err != nil {
			t.Errorf("%d: %v", v, err)
		}
	}
}

// TestSnapshotRefusesObjectsItHolds checks that a snapshot refuses what it
// would hold if it existed, as PostgreSQL 12.22 and 18.7 do when it does
// not: a schema the sync reads, a wrapper when every extension's objects are
// known, and a wrapper statement PostgreSQL refuses on an extension's own.
func TestSnapshotRefusesObjectsItHolds(t *testing.T) {
	tests := []struct {
		name, sql  string
		extensions []string
		code       string
	}{
		{"publication on a schema the sync reads", "CREATE PUBLICATION p FOR TABLES IN SCHEMA nosuch", nil, CodeUndefinedSchema},
		{"comment on a schema the sync reads", "COMMENT ON SCHEMA nosuch IS 'x'", nil, CodeUndefinedSchema},
		{"grant on a schema the sync reads", "GRANT USAGE ON SCHEMA nosuch TO PUBLIC", nil, CodeUndefinedSchema},
		{"drop a schema the sync reads", "DROP SCHEMA nosuch", nil, CodeUndefinedSchema},
		{"rename onto a schema that exists", "ALTER SCHEMA cron RENAME TO s2", nil, CodeDuplicateSchema},
		{"wrapper with only bundled extensions", "COMMENT ON FOREIGN DATA WRAPPER mysql_fdw IS 'x'", []string{"hstore"}, CodeUndefinedObject},
		{"server on a wrapper with only bundled extensions", "CREATE SERVER srv FOREIGN DATA WRAPPER mysql_fdw", []string{"hstore"}, CodeUndefinedObject},
		// PostgreSQL refuses these on an extension's wrapper (2BP01, 55000)
		// as on a missing one.
		{"drop an extension's wrapper", "DROP FOREIGN DATA WRAPPER mysql_fdw", []string{"mysql_fdw"}, CodeUndefinedObject},
		{"add an extension's wrapper", "ALTER EXTENSION hstore ADD FOREIGN DATA WRAPPER mysql_fdw", []string{"hstore", "mysql_fdw"}, CodeUndefinedObject},
		// A bundled extension's script makes its wrapper, which the
		// snapshot then holds.
		{"drop a bundled extension's wrapper", "DROP FOREIGN DATA WRAPPER postgres_fdw", []string{"postgres_fdw"}, CodeDependentObjects},
		{"add a bundled extension's wrapper", "ALTER EXTENSION hstore ADD FOREIGN DATA WRAPPER postgres_fdw", []string{"hstore", "postgres_fdw"}, CodeObjectNotInPrerequisiteState},
		{"server a snapshot holds", "COMMENT ON SERVER nosuch IS 'x'", []string{"mysql_fdw"}, CodeUndefinedObject},
		// A schema the sync reads that the snapshot lacks holds nothing.
		{"aggregate in a schema the sync reads", "COMMENT ON AGGREGATE nosuch.myagg(int) IS 'x'", nil, CodeUndefinedSchema},
		{"operator in a schema the sync reads", "COMMENT ON OPERATOR nosuch.=== (int, int) IS 'x'", nil, CodeUndefinedFunction},
		{"operator class in a schema the sync reads", "COMMENT ON OPERATOR CLASS nosuch.myopc USING btree IS 'x'", nil, CodeUndefinedSchema},
		// A new name the catalog holds is taken whatever the old one names.
		{"rename onto an event trigger the catalog holds", `CREATE FUNCTION etf() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END';
CREATE EVENT TRIGGER et2 ON ddl_command_start EXECUTE FUNCTION etf();
ALTER EVENT TRIGGER et RENAME TO et2`, nil, CodeDuplicateObject},
		{"rename onto a wrapper the catalog holds", "CREATE FOREIGN DATA WRAPPER w2; ALTER FOREIGN DATA WRAPPER mysql_fdw RENAME TO w2", []string{"mysql_fdw"}, CodeDuplicateObject},
		{"rename onto an operator family the catalog holds", "CREATE OPERATOR FAMILY public.dest USING btree; ALTER OPERATOR FAMILY public.src USING btree RENAME TO dest", nil, CodeDuplicateObject},
		{"rename onto an operator class the catalog holds", "CREATE OPERATOR CLASS public.dest FOR TYPE int USING btree AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int, int); ALTER OPERATOR CLASS public.src USING btree RENAME TO dest", nil, CodeDuplicateObject},
		// The new owner is looked up before the object.
		{"owner that is no role", "CREATE ROLE gone; DROP ROLE gone; ALTER OPERATOR CLASS public.src USING btree OWNER TO gone", nil, CodeUndefinedObject},
		// Two changes of one option refuse each other whatever the wrapper holds.
		{"option added twice to an extension's wrapper", "ALTER FOREIGN DATA WRAPPER mysql_fdw OPTIONS (ADD a '1', ADD a '2')", []string{"mysql_fdw"}, CodeDuplicateObject},
		{"option dropped twice from an extension's wrapper", "ALTER FOREIGN DATA WRAPPER mysql_fdw OPTIONS (DROP a, DROP a)", []string{"mysql_fdw"}, CodeUndefinedObject},
		// The schema an object moves to is checked whatever the object, and
		// so is one of its name there.
		{"collation moved into the temporary schema", "ALTER COLLATION public.mycoll SET SCHEMA pg_temp", nil, CodeFeatureNotSupported},
		{"collation moved onto one the catalog holds", "CREATE COLLATION s2.mycoll (provider = libc, locale = 'C'); ALTER COLLATION public.mycoll SET SCHEMA s2", nil, CodeDuplicateObject},
		{"operator family moved onto one the catalog holds", "CREATE OPERATOR FAMILY s2.dest USING btree; ALTER OPERATOR FAMILY public.dest USING btree SET SCHEMA s2", nil, CodeDuplicateObject},
		{"operator class moved onto one the catalog holds", "CREATE OPERATOR CLASS s2.dest FOR TYPE int USING btree AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int, int); ALTER OPERATOR CLASS public.dest USING btree SET SCHEMA s2", nil, CodeDuplicateObject},
		{"operator moved onto one the catalog holds", "CREATE FUNCTION eqf(int, int) RETURNS bool LANGUAGE sql IMMUTABLE AS 'SELECT $1 = $2'; CREATE OPERATOR s2.=== (LEFTARG = int, RIGHTARG = int, FUNCTION = eqf); ALTER OPERATOR public.=== (int, int) SET SCHEMA s2", nil, CodeUniqueViolation},
		{"aggregate moved onto one the catalog holds", "CREATE AGGREGATE s2.myagg(int) (SFUNC = int4pl, STYPE = int); ALTER AGGREGATE public.myagg(int) SET SCHEMA s2", nil, CodeDuplicateFunction},
		{"collation renamed onto one the catalog holds", "CREATE COLLATION public.mycoll2 (provider = libc, locale = 'C'); ALTER COLLATION public.mycoll RENAME TO mycoll2", nil, CodeDuplicateObject},
		{"collation owner that is no role", "CREATE ROLE gone; DROP ROLE gone; ALTER COLLATION public.mycoll OWNER TO gone", nil, CodeUndefinedObject},
		{"aggregate renamed onto one the catalog holds", "CREATE AGGREGATE public.myagg2(int) (SFUNC = int4pl, STYPE = int); ALTER AGGREGATE public.myagg(int) RENAME TO myagg2", nil, CodeDuplicateFunction},
		// An access method a snapshot lacks holds nothing in a schema the
		// sync reads that the snapshot lacks.
		{"operator class of an unknown access method in a schema the sync reads", "COMMENT ON OPERATOR CLASS nosuch.foo USING unknown_am IS 'x'", nil, CodeUndefinedObject},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range tests {
			if v < PG15 && tc.name == "publication on a schema the sync reads" {
				continue
			}
			t.Run(fmt.Sprintf("%s/%d", tc.name, v), func(t *testing.T) {
				snap := loadScopeSnapshot(t, v, tc.extensions...)
				assertErrorCode(t, execAll(snap, tc.sql), tc.code)
			})
		}
	}
}
