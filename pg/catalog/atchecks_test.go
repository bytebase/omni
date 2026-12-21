package catalog

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestAlterTableSubcommandChecks holds the checks ALTER TABLE, ALTER TYPE and
// ALTER DOMAIN run before they change a relation to what PostgreSQL 12.22 and
// 18.7 answered for each script ("" is success).
func TestAlterTableSubcommandChecks(t *testing.T) {
	const trigger = "CREATE FUNCTION f() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NULL; END$$; "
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
		// pg: tablecmds.c — ATExecAlterColumnType
		{"alter_type_same_then_other", "CREATE TABLE t (a int); ALTER TABLE t ALTER COLUMN a TYPE int, ALTER COLUMN a TYPE bigint", "", ""},
		{"alter_type_twice", "CREATE TABLE t (a int); ALTER TABLE t ALTER COLUMN a TYPE bigint, ALTER COLUMN a TYPE numeric", "0A000", "0A000"},
		{"alter_type_twice_typmod", "CREATE TABLE t (a varchar(10)); ALTER TABLE t ALTER COLUMN a TYPE varchar(14), ALTER COLUMN a TYPE varchar(20)", "0A000", "0A000"},
		{"alter_type_twice_numeric_scale", "CREATE TABLE t (a numeric(10,2)); ALTER TABLE t ALTER COLUMN a TYPE numeric(10,3), ALTER COLUMN a TYPE numeric(12,2)", "0A000", "0A000"},
		{"alter_type_same_typmod_then_again", "CREATE TABLE t (a varchar(10)); ALTER TABLE t ALTER COLUMN a TYPE varchar(10), ALTER COLUMN a TYPE varchar(20)", "", ""},
		{"alter_type_same_numeric_then_again", "CREATE TABLE t (a numeric(10,2)); ALTER TABLE t ALTER COLUMN a TYPE numeric(10,2), ALTER COLUMN a TYPE numeric(12,2)", "", ""},
		{"alter_type_same_char_then_again", "CREATE TABLE t (a char(5)); ALTER TABLE t ALTER COLUMN a TYPE char(5), ALTER COLUMN a TYPE char(9)", "", ""},
		{"alter_type_same_timestamp_then_again", "CREATE TABLE t (a timestamp(3)); ALTER TABLE t ALTER COLUMN a TYPE timestamp(3), ALTER COLUMN a TYPE timestamp(5)", "", ""},
		{"alter_type_same_interval_then_again", "CREATE TABLE t (a interval day to second(2)); ALTER TABLE t ALTER COLUMN a TYPE interval day to second(2), ALTER COLUMN a TYPE interval", "", ""},
		{"alter_type_same_bit_then_again", "CREATE TABLE t (a bit(4)); ALTER TABLE t ALTER COLUMN a TYPE bit(4), ALTER COLUMN a TYPE bit varying(8)", "", ""},
		// pg: tablecmds.c — ATPrepCmd (AT_SetLogged, AT_SetUnLogged), ATPrepChangePersistence
		{"persistence_noop_then_change", "CREATE TABLE t (a int); ALTER TABLE t SET LOGGED, SET UNLOGGED", "", ""},
		{"persistence_change_twice", "CREATE UNLOGGED TABLE t (a int); ALTER TABLE t SET LOGGED, SET UNLOGGED", "", "0A000"},
		{"set_logged_references_unlogged", "CREATE UNLOGGED TABLE u (a int PRIMARY KEY); CREATE UNLOGGED TABLE r (a int REFERENCES u); ALTER TABLE r SET LOGGED", "42P16", "42P16"},
		{"set_unlogged_referenced_by_logged", "CREATE TABLE u (a int PRIMARY KEY); CREATE TABLE r (a int REFERENCES u); ALTER TABLE u SET UNLOGGED", "42P16", "42P16"},
		{"set_unlogged_self_reference", "CREATE TABLE u (a int PRIMARY KEY, b int REFERENCES u); ALTER TABLE u SET UNLOGGED", "", ""},
		// pg: tablecmds.c — ATExecAddColumn
		{"add_column_partition", "CREATE TABLE p (a int) PARTITION BY LIST (a); CREATE TABLE c PARTITION OF p FOR VALUES IN (1); ALTER TABLE c ADD COLUMN b int", "42809", "42809"},
		{"add_column_only_children", "CREATE TABLE p (a int); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY p ADD COLUMN b int", "42P16", "42P16"},
		{"add_column_only_if_not_exists", "CREATE TABLE p (a int); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY p ADD COLUMN IF NOT EXISTS a int", "", ""},
		{"add_identity_column_partitioned", "CREATE TABLE p (a int) PARTITION BY LIST (a); CREATE TABLE c PARTITION OF p FOR VALUES IN (1); ALTER TABLE p ADD COLUMN b int GENERATED ALWAYS AS IDENTITY", "42P16", ""},
		// pg: tablecmds.c — ATExecAddIdentity refuses a partition from 17
		{"identity_on_partition", "CREATE TABLE p (a int NOT NULL) PARTITION BY RANGE (a); CREATE TABLE c PARTITION OF p FOR VALUES FROM (1) TO (10); ALTER TABLE c ALTER COLUMN a ADD GENERATED ALWAYS AS IDENTITY", "", "42P16"},
		// pg: tablecmds.c — ATExecDropNotNull, dropconstraint_internal (18)
		{"drop_not_null_identity", "CREATE TABLE t (a int GENERATED ALWAYS AS IDENTITY); ALTER TABLE t ALTER COLUMN a DROP NOT NULL", "42601", "42601"},
		{"drop_not_null_child_identity", "CREATE TABLE p (a int NOT NULL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER COLUMN a ADD GENERATED ALWAYS AS IDENTITY; ALTER TABLE p ALTER COLUMN a DROP NOT NULL", "42601", "55000"},
		{"drop_constraint_identity_not_null", "CREATE TABLE t (a int GENERATED ALWAYS AS IDENTITY); ALTER TABLE t DROP CONSTRAINT t_a_not_null", "42704", "55000"},
		{"drop_not_null_partition_parent", "CREATE TABLE p (a int NOT NULL) PARTITION BY LIST (a); CREATE TABLE c PARTITION OF p FOR VALUES IN (1); ALTER TABLE c ALTER COLUMN a DROP NOT NULL", "42P16", "42P16"},
		{"drop_not_null_partition_recurse", "CREATE TABLE p (a int NOT NULL, b int) PARTITION BY LIST (b); CREATE TABLE c PARTITION OF p FOR VALUES IN (1); ALTER TABLE p ALTER COLUMN a DROP NOT NULL", "", ""},
		// pg: tablecmds.c — ATPrepDropNotNull, ATExecDropConstraint (12-17)
		{"drop_not_null_only_partitioned", "CREATE TABLE p (a int NOT NULL) PARTITION BY LIST (a); CREATE TABLE c PARTITION OF p FOR VALUES IN (1); ALTER TABLE ONLY p ALTER COLUMN a DROP NOT NULL", "42P16", ""},
		{"drop_not_null_only_partitioned_no_parts", "CREATE TABLE p (a int NOT NULL) PARTITION BY LIST (a); ALTER TABLE ONLY p ALTER COLUMN a DROP NOT NULL", "", ""},
		{"drop_check_only_partitioned", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)) PARTITION BY LIST (a); CREATE TABLE c PARTITION OF p FOR VALUES IN (1); ALTER TABLE ONLY p DROP CONSTRAINT ck", "42P16", ""},
		// pg: tablecmds.c — ATExecDropConstraint, dropconstraint_internal (18)
		{"drop_inherited_check", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE c DROP CONSTRAINT ck", "42P16", "42P16"},
		{"drop_partition_check", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)) PARTITION BY LIST (a); CREATE TABLE c PARTITION OF p FOR VALUES IN (1); ALTER TABLE c DROP CONSTRAINT ck", "42P16", "42P16"},
		{"drop_check_local_and_inherited", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)); CREATE TABLE c (a int CONSTRAINT ck CHECK (a > 0)) INHERITS (p); ALTER TABLE c DROP CONSTRAINT ck", "42P16", "42P16"},
		{"drop_check_two_parents", "CREATE TABLE p1 (a int CONSTRAINT ck CHECK (a > 0)); CREATE TABLE p2 (a int CONSTRAINT ck CHECK (a > 0)); CREATE TABLE c () INHERITS (p1, p2); ALTER TABLE p1 DROP CONSTRAINT ck; ALTER TABLE c DROP CONSTRAINT ck", "42P16", "42P16"},
		{"drop_check_after_only", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY p DROP CONSTRAINT ck; ALTER TABLE c DROP CONSTRAINT ck", "", ""},
		{"drop_check_after_parent", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE p DROP CONSTRAINT ck; ALTER TABLE c DROP CONSTRAINT ck", "42704", "42704"},
		{"drop_check_local_and_inherited_after_parent", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)); CREATE TABLE c (a int CONSTRAINT ck CHECK (a > 0)) INHERITS (p); ALTER TABLE p DROP CONSTRAINT ck; ALTER TABLE c DROP CONSTRAINT ck", "", ""},
		{"drop_check_detached_partition", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)) PARTITION BY LIST (a); CREATE TABLE c PARTITION OF p FOR VALUES IN (1); ALTER TABLE p DETACH PARTITION c; ALTER TABLE c DROP CONSTRAINT ck", "", ""},
		{"drop_check_no_inherit_after", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE c NO INHERIT p; ALTER TABLE c DROP CONSTRAINT ck", "", ""},
		// pg: tablecmds.c — ATAddCheckNNConstraint; heap.c — MergeWithExistingConstraint
		{"add_check_only_children", "CREATE TABLE p (a int); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY p ADD CONSTRAINT ck CHECK (a > 0)", "42P16", "42P16"},
		{"add_check_only_partitioned", "CREATE TABLE p (a int) PARTITION BY LIST (a); CREATE TABLE c PARTITION OF p FOR VALUES IN (1); ALTER TABLE ONLY p ADD CONSTRAINT ck CHECK (a > 0)", "42P16", "42P16"},
		{"add_check_only_no_inherit", "CREATE TABLE p (a int); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY p ADD CONSTRAINT ck CHECK (a > 0) NO INHERIT", "", ""},
		{"add_check_only_existing", "CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY p ADD CONSTRAINT ck CHECK (a > 0)", "42710", "42710"},
		// pg: tablecmds.c — MergeAttributes copies a partitioned table's identity from 17
		{"drop_identity_partition", "CREATE TABLE p (a int GENERATED ALWAYS AS IDENTITY, k int) PARTITION BY RANGE (k); CREATE TABLE c PARTITION OF p FOR VALUES FROM (0) TO (10); ALTER TABLE c ALTER COLUMN a DROP IDENTITY", "55000", "42P16"},
		// pg: tablecmds.c — ATExecChangeOwner
		{"partitioned_index_owner", "CREATE ROLE r1; CREATE TABLE p (a int) PARTITION BY LIST (a); CREATE INDEX pi ON p (a); ALTER INDEX pi OWNER TO r1", "42809", "42809"},
		// pg: tablecmds.c — check_for_column_name_collision
		{"rename_to_system_column", "CREATE TABLE t (a int); ALTER TABLE t RENAME COLUMN a TO ctid", "42701", "42701"},
		{"rename_view_to_system_column", "CREATE VIEW v AS SELECT 1 AS a; ALTER TABLE v RENAME COLUMN a TO ctid", "", ""},
		// pg: tablecmds.c — ATExecSetStatistics
		{"set_statistics_too_low", "CREATE TABLE t (a int); ALTER TABLE t ALTER COLUMN a SET STATISTICS -2", "22023", "22023"},
		{"set_statistics_default", "CREATE TABLE t (a int); ALTER TABLE t ALTER COLUMN a SET STATISTICS -1", "", ""},
		// pg: tablecmds.c — ATPrepSetTableSpace
		{"set_tablespace_twice", "CREATE TABLE t (a int); ALTER TABLE t SET TABLESPACE pg_default, SET TABLESPACE pg_default", "42601", "42601"},
		// pg: tablecmds.c — ATExecValidateConstraint, QueueCheckConstraintValidation
		{"validate_only_parent", "CREATE TABLE p (a int); CREATE TABLE c () INHERITS (p); ALTER TABLE p ADD CONSTRAINT ck CHECK (a > 0) NOT VALID; ALTER TABLE ONLY p VALIDATE CONSTRAINT ck", "42P16", "42P16"},
		{"validate_unique", "CREATE TABLE t (a int CONSTRAINT u UNIQUE); ALTER TABLE t VALIDATE CONSTRAINT u", "42809", "42809"},
		// pg: tablecmds.c — ATExecAddInherit, ATExecAttachPartition; trigger.c — FindTriggerIncompatibleWithInheritance
		{"inherit_row_transition_trigger", trigger + "CREATE TABLE p (a int); CREATE TABLE t (a int); CREATE TRIGGER tr AFTER INSERT ON t REFERENCING NEW TABLE AS nt FOR EACH ROW EXECUTE FUNCTION f(); ALTER TABLE t INHERIT p", "0A000", "0A000"},
		{"inherit_statement_transition_trigger", trigger + "CREATE TABLE p (a int); CREATE TABLE t (a int); CREATE TRIGGER tr AFTER INSERT ON t REFERENCING NEW TABLE AS nt FOR EACH STATEMENT EXECUTE FUNCTION f(); ALTER TABLE t INHERIT p", "0A000", ""},
		{"attach_statement_transition_trigger", trigger + "CREATE TABLE p (a int) PARTITION BY LIST (a); CREATE TABLE t (a int); CREATE TRIGGER tr AFTER INSERT ON t REFERENCING NEW TABLE AS nt FOR EACH STATEMENT EXECUTE FUNCTION f(); ALTER TABLE p ATTACH PARTITION t FOR VALUES IN (1)", "0A000", ""},
		// pg: tablecmds.c — ATPrepAlterColumnType, ATParseTransformCmd (13+)
		{"alter_type_whole_row", "CREATE TABLE p (a int, b text); CREATE TABLE c () INHERITS (p); ALTER TABLE p ALTER COLUMN b TYPE int USING length(p::text)", "0A000", "0A000"},
		{"alter_type_whole_row_no_children", "CREATE TABLE p (a int, b text); ALTER TABLE p ALTER COLUMN b TYPE int USING length(p::text)", "", ""},
		{"alter_type_parent_qualified", "CREATE TABLE p (a int, b text); CREATE TABLE c (z int) INHERITS (p); ALTER TABLE p ALTER COLUMN b TYPE int USING length(p.b)", "", "42P01"},
		// pg: tablecmds.c — ATExecAddIndexConstraint
		{"using_index_partitioned", "CREATE TABLE p (k int) PARTITION BY LIST (k); CREATE UNIQUE INDEX pu ON p (k); ALTER TABLE p ADD CONSTRAINT u UNIQUE USING INDEX pu", "0A000", "0A000"},
		// pg: tablecmds.c — ATAddForeignKeyConstraint, transformColumnNameList, transformFkeyGetPrimaryKey
		{"fk_references_view", "CREATE TABLE t (a int); CREATE VIEW v AS SELECT 1 AS a; ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES v (a)", "42809", "42809"},
		{"fk_references_view_missing_column", "CREATE TABLE t (a int); CREATE VIEW v AS SELECT 1 AS a; ALTER TABLE t ADD FOREIGN KEY (zz) REFERENCES v (a)", "42809", "42809"},
		{"fk_references_composite", "CREATE TYPE ct AS (a int); CREATE TABLE t (a int); ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES ct (a)", "42809", "42809"},
		{"fk_no_primary_key", "CREATE TABLE r (a int); CREATE TABLE t (a int); ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES r", "42704", "42704"},
		{"fk_too_many_keys", "CREATE TABLE r (a int PRIMARY KEY); CREATE TABLE t (a int); ALTER TABLE t ADD FOREIGN KEY (a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a) REFERENCES r (a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a)", "54011", "54011"},
		// pg: parse_utilcmd.c — transformTableConstraint
		{"exclude_partitioned", "CREATE TABLE p (k int) PARTITION BY LIST (k); ALTER TABLE p ADD CONSTRAINT ex EXCLUDE (k WITH =)", "0A000", ""},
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
				if r.Index != lastStatement(tc.sql) {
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

// lastStatement is the index of the last statement of sql, a script whose
// only semicolon inside a statement ends RETURN NULL in a function body.
func lastStatement(sql string) int {
	return strings.Count(sql, ";") - strings.Count(sql, "RETURN NULL;")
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

// TestAlterTableChecksSince15 holds checks of syntax PostgreSQL 12 does not
// parse to what PostgreSQL 18.7 answered.
func TestAlterTableChecksSince15(t *testing.T) {
	const detach = "CREATE TABLE p (a int, k int) PARTITION BY %s; CREATE TABLE s PARTITION OF p FOR VALUES %s PARTITION BY LIST (a); CREATE SCHEMA o; CREATE TABLE o.s1 PARTITION OF s FOR VALUES IN (1); ALTER TABLE o.s1 ADD CONSTRAINT s_k_check %s; ALTER TABLE p DETACH PARTITION s CONCURRENTLY"
	cases := []struct {
		name, sql, want string
	}{
		// pg: tablecmds.c — ATPrepCmd (AT_SetAccessMethod), ATPrepSetAccessMethod
		{"access_method_unchanged_twice", "CREATE TABLE t (a int); ALTER TABLE t SET ACCESS METHOD heap, SET ACCESS METHOD heap", ""},
		// pg: tablecmds.c — DetachAddConstraintIfNeeded; heap.c — MergeWithExistingConstraint
		{"detach_merge", fmt.Sprintf(detach, "RANGE (k)", "FROM (1) TO (2)", "CHECK (k IS NOT NULL AND k >= 1 AND k < 2)"), ""},
		{"detach_merge_not_valid", fmt.Sprintf(detach, "RANGE (k)", "FROM (1) TO (2)", "CHECK (k IS NOT NULL AND k >= 1 AND k < 2) NOT VALID"), "42P17"},
		{"detach_list_conflict", fmt.Sprintf(detach, "LIST (k)", "IN (5)", "CHECK (k > 0)"), "42710"},
		{"detach_list_many_not_valid", fmt.Sprintf(detach, "LIST (k)", "IN (5, 6)", "CHECK (k IS NOT NULL AND k = ANY ('{5,6}'::int[])) NOT VALID"), "42P17"},
		// pg: tablecmds.c — ATPrepDropExpression, ATExecDropExpression (13+)
		{"drop_expression_only", "CREATE TABLE p (a int, g int GENERATED ALWAYS AS (a * 2) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY p ALTER COLUMN g DROP EXPRESSION", "0A000"},
		{"drop_expression_inherited", "CREATE TABLE p (a int, g int GENERATED ALWAYS AS (a * 2) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER COLUMN g DROP EXPRESSION", "42P16"},
		{"drop_expression_missing_if_exists", "CREATE TABLE t (a int); ALTER TABLE t ALTER COLUMN z DROP EXPRESSION IF EXISTS", "42703"},
		{"drop_expression_system_column", "CREATE TABLE t (a int); ALTER TABLE t ALTER COLUMN ctid DROP EXPRESSION", "0A000"},
		// pg: tablecmds.c — ATAddForeignKeyConstraint, validateFkOnDeleteSetColumns (15+)
		{"fk_set_null_missing", "CREATE TABLE r (a int PRIMARY KEY); CREATE TABLE t (a int, b int); ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES r (a) ON DELETE SET NULL (z)", "42703"},
		{"fk_set_null_not_in_key", "CREATE TABLE r (a int PRIMARY KEY); CREATE TABLE t (a int, b int); ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES r (a) ON DELETE SET NULL (b)", "42P10"},
		{"fk_set_null_key", "CREATE TABLE r (a int PRIMARY KEY); CREATE TABLE t (a int, b int); ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES r (a) ON DELETE SET NULL (a)", ""},
		// pg: index.c — index_check_primary_key (16+)
		{"primary_key_nulls_not_distinct", "CREATE TABLE t (a int NOT NULL); CREATE UNIQUE INDEX i ON t (a) NULLS NOT DISTINCT; ALTER TABLE t ADD CONSTRAINT pk PRIMARY KEY USING INDEX i", "42P16"},
	}
	for _, tc := range cases {
		c := NewWithVersion(PG18)
		results, err := c.Exec(tc.sql, nil)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		got := ""
		for _, r := range results {
			if r.Error != nil {
				got = errorVerdict(r.Error)
				if r.Index != lastStatement(tc.sql) {
					got = "setup " + got
				}
				break
			}
		}
		if got != tc.want {
			t.Errorf("%s: got %q, want %q (%v)", tc.name, got, tc.want, results)
		}
		// A partition's merged constraint has its one parent.
		if tc.name == "detach_merge" {
			con := c.checkConstraintNamed(c.GetRelation("o", "s1"), "s_k_check")
			if con == nil || con.ConIsLocal || con.ConInhCount != 1 {
				t.Errorf("detach_merge: s_k_check of o.s1 = %+v, want inherited once and not local", con)
			}
		}
	}
}

// TestDetachConcurrentlyAddsConstraint checks the CHECK constraint DETACH
// CONCURRENTLY leaves on the partition, named as PostgreSQL 18.7 named it,
// and where it adds none.
func TestDetachConcurrentlyAddsConstraint(t *testing.T) {
	for _, tc := range []struct {
		name, setup, bound string
		want               []string
	}{
		{"range", "", "FROM (100) TO (200)", []string{"s_k_check"}},
		{"range_minvalue", "", "FROM (MINVALUE) TO (200)", []string{"s_k_check"}},
		{"range_unbounded_nullable", "", "FROM (MINVALUE) TO (MAXVALUE)", []string{"s_k_check"}},
		{"range_unbounded_not_null", "ALTER TABLE p ALTER COLUMN k SET NOT NULL", "FROM (MINVALUE) TO (MAXVALUE)", nil},
		{"name_taken_in_schema", "CREATE TABLE o (k int CONSTRAINT s_k_check CHECK (k > 0))", "FROM (1) TO (2)", []string{"s_k_check1"}},
		{"unrelated_check", "", "FROM (1) TO (2); ALTER TABLE s ADD CONSTRAINT z CHECK (a > 0)", []string{"s_k_check", "z"}},
	} {
		c := NewWithVersion(PG18)
		sql := "CREATE TABLE p (a int, k int) PARTITION BY RANGE (k); " + tc.setup + "; CREATE TABLE s PARTITION OF p FOR VALUES " + tc.bound + "; ALTER TABLE p DETACH PARTITION s CONCURRENTLY"
		if tc.setup == "" {
			sql = strings.Replace(sql, " ; ", " ", 1)
		}
		if _, err := c.Exec(sql, nil); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		var names []string
		for _, con := range c.ConstraintsOf(c.GetRelation("", "s").OID) {
			if con.Type == ConstraintCheck {
				names = append(names, con.Name)
			}
		}
		slices.Sort(names)
		if !slices.Equal(names, tc.want) {
			t.Errorf("%s: CHECK constraints of s = %v, want %v", tc.name, names, tc.want)
		}
	}
	c := NewWithVersion(PG18)
	if _, err := c.Exec("CREATE TABLE p (a int, k int) PARTITION BY HASH (k); CREATE TABLE s PARTITION OF p FOR VALUES WITH (MODULUS 2, REMAINDER 0); ALTER TABLE p DETACH PARTITION s CONCURRENTLY", nil); err != nil {
		t.Fatal(err)
	}
	for _, con := range c.ConstraintsOf(c.GetRelation("", "s").OID) {
		if con.Type == ConstraintCheck {
			t.Errorf("hash: CHECK constraint %s, want none", con.Name)
		}
	}
}

// TestAlterTableCheckEffects checks what a refused ONLY ADD CHECK leaves
// behind (nothing) and that VALIDATE CONSTRAINT validates the children's
// copies of a CHECK, as PostgreSQL 12.22 and 18.7 do.
func TestAlterTableCheckEffects(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		if _, err := c.Exec("CREATE TABLE p (a int); CREATE TABLE c () INHERITS (p)", nil); err != nil {
			t.Fatal(err)
		}
		results, err := c.Exec("ALTER TABLE ONLY p ADD CONSTRAINT ck CHECK (a > 0)", nil)
		if err != nil || len(results) != 1 || results[0].Error == nil {
			t.Fatalf("%d: ONLY ADD CHECK: %v %v", v, results, err)
		}
		if con := c.checkConstraintNamed(c.GetRelation("public", "p"), "ck"); con != nil {
			t.Errorf("%d: refused ONLY ADD CHECK left %+v", v, con)
		}
		if _, err := c.Exec("ALTER TABLE p ADD CONSTRAINT ck CHECK (a > 0) NOT VALID; ALTER TABLE p VALIDATE CONSTRAINT ck", nil); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"p", "c"} {
			if con := c.checkConstraintNamed(c.GetRelation("public", name), "ck"); con == nil || !con.Validated {
				t.Errorf("%d: ck of %s = %+v, want validated", v, name, con)
			}
		}
	}
}
