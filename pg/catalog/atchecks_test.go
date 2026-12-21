package catalog

import (
	"slices"
	"strings"
	"testing"
)

// TestAlterTableSubcommandChecks holds the checks ALTER TABLE, ALTER TYPE and
// ALTER DOMAIN run before they change a relation to what PostgreSQL 12.22 and
// 18.7 answered for each script ("" is success).
func TestAlterTableSubcommandChecks(t *testing.T) {
	const fdw = "CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; "
	cases := []struct {
		name       string
		sql        string
		pg12, pg18 string
	}{
		// pg: tablecmds.c — find_typed_table_dependencies
		{"typed_add_attribute", "CREATE TYPE ct AS (a int); CREATE TABLE tt OF ct; ALTER TYPE ct ADD ATTRIBUTE b int", "2BP01", "2BP01"},
		{"typed_add_attribute_cascade", "CREATE TYPE ct AS (a int); CREATE TABLE tt OF ct; ALTER TYPE ct ADD ATTRIBUTE b int CASCADE", "", ""},
		{"typed_rename_attribute", "CREATE TYPE ct AS (a int); CREATE TABLE tt OF ct; ALTER TYPE ct RENAME ATTRIBUTE a TO z", "2BP01", "2BP01"},
		{"typed_rename_attribute_cascade", "CREATE TYPE ct AS (a int); CREATE TABLE tt OF ct; ALTER TYPE ct RENAME ATTRIBUTE a TO z CASCADE", "", ""},
		// pg: tablecmds.c — ATPrepDropColumn
		{"typed_drop_column", "CREATE TYPE ct AS (a int, b int); CREATE TABLE tt OF ct; ALTER TABLE tt DROP COLUMN b", "42809", "42809"},
		// pg: heap.c — CheckAttributeNamesTypes (via ATExecAddColumn)
		{"add_column_system_name", "CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN ctid int", "42701", "42701"},
		// pg: parse_type.c — typenameType
		{"add_column_shell_type", "CREATE TYPE sh; CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b sh", "42704", "42704"},
		// pg: heap.c — CheckAttributeType
		{"add_column_pseudo_type", "CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN b anyelement", "42P16", "42P16"},
		{"alter_column_pseudo_type", "CREATE TABLE t (a int); ALTER TABLE t ALTER COLUMN a TYPE record", "42P16", "42P16"},
		// pg: tablecmds.c — ATPrepAlterColumnType casts only a table's rows
		{"alter_attribute_no_cast", "CREATE TYPE ct AS (a int); ALTER TYPE ct ALTER ATTRIBUTE a TYPE date", "", ""},
		{"alter_foreign_column_no_cast", fdw + "CREATE FOREIGN TABLE f (a int) SERVER s; ALTER FOREIGN TABLE f ALTER COLUMN a TYPE date", "", ""},
		// pg: heap.c — MergeWithExistingConstraint
		{"check_merge_local_no_inherit", "CREATE TABLE t (a int, CONSTRAINT c CHECK (a > 0) NO INHERIT); ALTER TABLE t ADD CONSTRAINT c CHECK (a > 0)", "42710", "42710"},
		// pg: heap.c — StoreRelCheck
		{"check_no_inherit_partitioned", "CREATE TABLE p (a int) PARTITION BY RANGE (a); ALTER TABLE p ADD CONSTRAINT c CHECK (a > 0) NO INHERIT", "42P16", "42P16"},
		// pg: tablecmds.c — find_composite_type_dependencies
		{"rowtype_add_column_default", "CREATE TABLE r (a int); CREATE TABLE u (x r); ALTER TABLE r ADD COLUMN b int DEFAULT 1", "0A000", "0A000"},
		{"rowtype_add_column", "CREATE TABLE r (a int); CREATE TABLE u (x r); ALTER TABLE r ADD COLUMN b int", "", ""},
		{"rowtype_alter_column_type", "CREATE TABLE r (a int); CREATE TABLE u (x r); ALTER TABLE r ALTER COLUMN a TYPE bigint", "0A000", "0A000"},
		{"rowtype_set_unlogged", "CREATE TABLE r (a int); CREATE TABLE u (x r); ALTER TABLE r SET UNLOGGED", "0A000", ""},
		{"rowtype_array_column", "CREATE TABLE r (a int); CREATE TABLE u (x r[]); ALTER TABLE r ALTER COLUMN a TYPE bigint", "0A000", "0A000"},
		{"rowtype_foreign_column", fdw + "CREATE TABLE r (a int); CREATE FOREIGN TABLE f (x r) SERVER s; ALTER TABLE r ALTER COLUMN a TYPE bigint", "", "0A000"},
		{"rowtype_index_expression", "CREATE TABLE r (a int); CREATE TABLE u (y int); CREATE INDEX ON u ((row(y)::r)); ALTER TABLE r ALTER COLUMN a TYPE bigint", "0A000", "0A000"},
		{"rowtype_index_predicate", "CREATE TABLE r (a int); CREATE TABLE u (y int); CREATE INDEX ON u (y) WHERE row(y)::r IS NOT NULL; ALTER TABLE r ALTER COLUMN a TYPE bigint", "", "0A000"},
		{"rowtype_index_field", "CREATE TABLE r (a int); CREATE TABLE u (y int); CREATE INDEX ON u (((row(y)::r).a)); ALTER TABLE r ALTER COLUMN a TYPE bigint", "", "0A000"},
		{"rowtype_partition_key_function", "CREATE TABLE r (a int); CREATE FUNCTION f(int) RETURNS r IMMUTABLE LANGUAGE sql AS 'select row($1)::r'; CREATE TABLE p (y int) PARTITION BY LIST ((f(y))); ALTER TABLE r ALTER COLUMN a TYPE bigint", "", "0A000"},
		{"rowtype_domain_default", "CREATE TABLE r (a int); CREATE DOMAIN dr AS r DEFAULT '(1)'; ALTER TABLE r ALTER COLUMN a TYPE bigint", "", "0A000"},
		{"composite_alter_attribute_used", "CREATE TYPE ct AS (a int); CREATE TABLE u (x ct); ALTER TYPE ct ALTER ATTRIBUTE a TYPE bigint", "0A000", "0A000"},
		// pg: typecmds.c — get_rels_with_domain
		{"domain_set_not_null_used", "CREATE DOMAIN d AS int; CREATE TYPE ct AS (a d); CREATE TABLE u (x ct); ALTER DOMAIN d SET NOT NULL", "0A000", "0A000"},
		{"domain_add_check_used", "CREATE DOMAIN d AS int; CREATE TYPE ct AS (a d); CREATE TABLE u (x ct); ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0)", "0A000", "0A000"},
		{"domain_add_check_not_valid", "CREATE DOMAIN d AS int; CREATE TYPE ct AS (a d); CREATE TABLE u (x ct); ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) NOT VALID", "", ""},
		{"domain_array_default", "CREATE DOMAIN d AS int; CREATE DOMAIN da AS d[] DEFAULT '{1}'; ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0)", "", "0A000"},
		{"domain_array_no_default", "CREATE DOMAIN d AS int; CREATE DOMAIN da AS d[]; ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0)", "", ""},
		{"domain_array_set_default", "CREATE DOMAIN d AS int; CREATE DOMAIN da AS d[]; ALTER DOMAIN da SET DEFAULT '{2}'; ALTER DOMAIN d SET NOT NULL", "", "0A000"},
		// pg: parse_type.c — typenameType
		{"domain_shell", "CREATE TYPE sh; ALTER DOMAIN sh SET NOT NULL", "42704", "42704"},
		// pg: typecmds.c — AlterDomainDropConstraint
		{"domain_drop_constraint_if_exists", "CREATE DOMAIN d AS int; ALTER DOMAIN d DROP CONSTRAINT IF EXISTS nope", "", ""},
		// pg: tablecmds.c — ATSimplePermissions
		{"column_options_not_foreign", "CREATE TABLE t (a int); ALTER TABLE t ALTER COLUMN a OPTIONS (x 'y')", "42809", "42809"},
		{"view_add_constraint", "CREATE VIEW v AS SELECT 1 AS a; ALTER TABLE v ADD CONSTRAINT c CHECK (a > 0)", "42809", "42809"},
		{"sequence_set_unlogged", "CREATE SEQUENCE s; ALTER TABLE s SET UNLOGGED", "42809", ""},
		// pg: tablecmds.c — ATSimplePermissions on 12; index.c — index_check_primary_key from 13
		{"foreign_add_primary_key", fdw + "CREATE FOREIGN TABLE f (a int) SERVER s; ALTER TABLE f ADD PRIMARY KEY (a)", "42809", "0A000"},
		// pg: cluster.c — check_index_is_clusterable
		{"cluster_on_partial_index", "CREATE TABLE t (a int); CREATE INDEX i ON t (a) WHERE a > 0; ALTER TABLE t CLUSTER ON i", "0A000", "0A000"},
		{"cluster_on_hash_index", "CREATE TABLE t (a int); CREATE INDEX i ON t USING hash (a); ALTER TABLE t CLUSTER ON i", "0A000", "0A000"},
		// pg: parse_utilcmd.c — transformColumnType keeps any number of bounds
		{"array_dimensions", "CREATE TABLE t (a int[][][][][][][][])", "", ""},
		// pg: tablecmds.c — ATExecAddIdentity refuses a partition from 17
		{"identity_on_partition", "CREATE TABLE p (a int NOT NULL) PARTITION BY RANGE (a); CREATE TABLE c PARTITION OF p FOR VALUES FROM (1) TO (10); ALTER TABLE c ALTER COLUMN a ADD GENERATED ALWAYS AS IDENTITY", "", "42P16"},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range cases {
			want := tc.pg18
			if v == PG12 {
				want = tc.pg12
			}
			got := ""
			c := NewWithVersion(v)
			results, err := c.Exec(tc.sql, nil)
			if err != nil {
				t.Fatalf("%d %s: %v", v, tc.name, err)
			}
			for _, r := range results {
				if r.Error == nil {
					continue
				}
				got = errorVerdict(r.Error)
				if r.Index != strings.Count(tc.sql, ";") {
					got = "setup " + got
				}
				break
			}
			if got != want {
				t.Errorf("%d %s: got %q, want %q (%v)", v, tc.name, got, want, results)
			}
		}
	}
}

// TestAlterTypeCascadesToTypedTables checks that ALTER TYPE ... CASCADE
// changes each table of the type, as ATTypedTableRecursion and
// renameatt_internal do.
func TestAlterTypeCascadesToTypedTables(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		if _, err := c.Exec("CREATE TYPE ct AS (a int); CREATE TABLE tt OF ct; ALTER TYPE ct ADD ATTRIBUTE b int CASCADE; ALTER TYPE ct RENAME ATTRIBUTE a TO z CASCADE", nil); err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, col := range c.GetRelation("", "tt").Columns {
			names = append(names, col.Name)
		}
		if want := []string{"z", "b"}; !slices.Equal(names, want) {
			t.Errorf("%d: columns of tt = %v, want %v", v, names, want)
		}
	}
}
