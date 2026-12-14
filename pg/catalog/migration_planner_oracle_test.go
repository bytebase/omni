package catalog

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/pg/internal/testcontainer"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// migrationPlannerCases are schema changes whose migration PostgreSQL refused,
// or ran into another schema than the target, before the planner learned
// them: a generated column around the columns it reads, a column rebuilt for
// its generation under the descendants that set their own copy, the
// sequence a SERIAL column leaves standing, and PostgreSQL 18's not-null
// constraints across inheritance and foreign tables. pg17 marks a case
// whose forms PostgreSQL 17 has too.
var migrationPlannerCases = []struct {
	name, from, to string
	pg17           bool
}{
	// ALTER COLUMN TYPE is refused on a column a generated column reads
	// (0A000), and DROP COLUMN of one (2BP01): the reader is rebuilt.
	{"retype_read_stored", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)", "CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED)", true},
	{"retype_read_stored_both", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED)", "CREATE TABLE t (a bigint, b bigint GENERATED ALWAYS AS (a + 1) STORED)", true},
	{"retype_read_virtual", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)", "CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)", false},
	{"retype_read_virtual_expression", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL)", "CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 2) VIRTUAL)", false},
	{"retype_read_index_child_comment",
		"CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE INDEX t_b ON t (b); CREATE TABLE c () INHERITS (t); COMMENT ON COLUMN c.b IS 'cb'",
		"CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE INDEX t_b ON t (b); CREATE TABLE c () INHERITS (t); COMMENT ON COLUMN c.b IS 'cb'", true},
	{"recollate_read", "CREATE TABLE t (a text, b text GENERATED ALWAYS AS (a || 'x') STORED)", `CREATE TABLE t (a text COLLATE "C", b text GENERATED ALWAYS AS (a || 'x') STORED)`, true},
	{"retype_read_by_child_column", "CREATE TABLE p (a int); CREATE TABLE c (g int GENERATED ALWAYS AS (a * 2) STORED) INHERITS (p)", "CREATE TABLE p (a bigint); CREATE TABLE c (g int GENERATED ALWAYS AS (a * 2) STORED) INHERITS (p)", true},
	{"drop_read", "CREATE TABLE t (a int, c int, b int GENERATED ALWAYS AS (a + 1) STORED)", "CREATE TABLE t (c int, b int GENERATED ALWAYS AS (c + 1) STORED)", true},
	{"drop_read_and_reader", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED, z int)", "CREATE TABLE t (z int)", true},
	{"rebuilt_read_stops_reading", "CREATE TABLE t (a int, b int, c int GENERATED ALWAYS AS (b + 1) STORED)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED, c int GENERATED ALWAYS AS (a + 2) STORED)", true},
	{"rebuilt_read_stops_reading_virtual", "CREATE TABLE t (a int, b int, c int GENERATED ALWAYS AS (b + 1) VIRTUAL)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, c int GENERATED ALWAYS AS (a + 2) VIRTUAL)", false},
	{"rebuilt_read_reads_new_column", "CREATE TABLE t (a int, b int, c int GENERATED ALWAYS AS (b + 1) STORED)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED, c int GENERATED ALWAYS AS (d + 2) STORED, d int)", true},
	{"retype_read_sequence_owner", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE SEQUENCE s OWNED BY t.b", "CREATE TABLE t (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE SEQUENCE s OWNED BY t.b", true},
	{"retype_read_child_sequence_owner", "CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE SEQUENCE s OWNED BY c.b",
		"CREATE TABLE p (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE SEQUENCE s OWNED BY c.b", true},
	{"stored_to_virtual_child_sequence_owner", "CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE SEQUENCE s OWNED BY c.b",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); CREATE SEQUENCE s OWNED BY c.b", false},
	{"foreign_retype_read_and_expression", foreignServer + "CREATE FOREIGN TABLE ft (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a bigint, b int GENERATED ALWAYS AS (a + 2) VIRTUAL) SERVER s", false},
	{"foreign_retype_read_and_expression_stored", foreignServer + "CREATE FOREIGN TABLE ft (a int, b int GENERATED ALWAYS AS (a + 1) STORED) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a bigint, b int GENERATED ALWAYS AS (a + 2) STORED) SERVER s", true},
	{"foreign_retype_read_options", foreignServer + "CREATE FOREIGN TABLE ft (a int, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) STORED) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a bigint, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) STORED) SERVER s", true},
	{"foreign_retype_read_new_options", foreignServer + "CREATE FOREIGN TABLE ft (a int, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) STORED) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a bigint, b int OPTIONS (column_name 'rb2') GENERATED ALWAYS AS (a + 1) STORED) SERVER s", true},
	{"foreign_stored_to_virtual_options", foreignServer + "CREATE FOREIGN TABLE ft (a int, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) STORED) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a int, b int OPTIONS (column_name 'remote_b') GENERATED ALWAYS AS (a + 1) VIRTUAL) SERVER s", false},
	{"rebuilt_three_levels_declared", "CREATE TABLE p (a int, b int); CREATE TABLE c (b int) INHERITS (p); CREATE TABLE gc (b int) INHERITS (c)",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c (b int GENERATED ALWAYS AS (a + 1) STORED) INHERITS (p); CREATE TABLE gc (b int GENERATED ALWAYS AS (a + 1) STORED) INHERITS (c)", true},
	// A STORED column that becomes plain keeps its values through DROP
	// EXPRESSION, before what it reads changes (migrationPlannerData).
	{"stored_to_plain_retype_read", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); INSERT INTO t (a) VALUES (1)", "CREATE TABLE t (a bigint, b int); INSERT INTO t VALUES (1, 2)", true},
	{"stored_to_plain_drop_read", "CREATE TABLE t (a int, c int, b int GENERATED ALWAYS AS (a + 1) STORED); INSERT INTO t (a, c) VALUES (1, 5)", "CREATE TABLE t (c int, b int); INSERT INTO t VALUES (5, 2)", true},
	// A SERIAL column rebuilt as generated drops its sequence with it; one
	// the target keeps under the name is released first.
	{"serial_to_generated_keeps_sequence", "CREATE TABLE t (a int, b serial)", "CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE SEQUENCE t_b_seq", true},
	// A descendant's own NOT NULL, storage and expression on a column its
	// parent's DROP and ADD COLUMN rebuild.
	{"child_not_null",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL", false},
	{"child_not_null_named",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT cn NOT NULL b",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT cn NOT NULL b", false},
	{"child_not_null_parent_too",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED NOT NULL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL NOT NULL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL", false},
	{"child_not_null_other_name",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT cn NOT NULL b; ALTER TABLE p ADD CONSTRAINT pn NOT NULL b; COMMENT ON CONSTRAINT cn ON c IS 'k'",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT cn NOT NULL b; ALTER TABLE p ADD CONSTRAINT pn NOT NULL b; COMMENT ON CONSTRAINT cn ON c IS 'k'", false},
	{"grandchild_not_null_other_names",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE TABLE gc () INHERITS (c); ALTER TABLE gc ADD CONSTRAINT gn NOT NULL b; ALTER TABLE c ADD CONSTRAINT cn NOT NULL b; ALTER TABLE p ADD CONSTRAINT pn NOT NULL b",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); CREATE TABLE gc () INHERITS (c); ALTER TABLE gc ADD CONSTRAINT gn NOT NULL b; ALTER TABLE c ADD CONSTRAINT cn NOT NULL b; ALTER TABLE p ADD CONSTRAINT pn NOT NULL b", false},
	{"child_validated_not_null",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL b NOT VALID; ALTER TABLE c VALIDATE CONSTRAINT nn",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL b NOT VALID; ALTER TABLE c VALIDATE CONSTRAINT nn", false},
	{"child_storage",
		"CREATE TABLE p (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET STORAGE EXTERNAL",
		"CREATE TABLE p (a int, b text GENERATED ALWAYS AS (a::text) VIRTUAL); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET STORAGE EXTERNAL", false},
	{"child_not_null_plain_to_stored",
		"CREATE TABLE p (a int, b int); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL", true},
	{"grandchild_storage",
		"CREATE TABLE p (a int, b text); CREATE TABLE c () INHERITS (p); CREATE TABLE gc () INHERITS (c); ALTER TABLE ONLY gc ALTER b SET STORAGE MAIN",
		"CREATE TABLE p (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE c () INHERITS (p); CREATE TABLE gc () INHERITS (c); ALTER TABLE ONLY gc ALTER b SET STORAGE MAIN", true},
	{"child_expression_kind_change",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (p)",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL) INHERITS (p)", false},
	// A descendant of several rebuilt tables is rebuilt once: dropped after
	// the last of them, added before the first.
	{"two_parents_child_declares",
		"CREATE TABLE p1 (a int, b int); CREATE TABLE p2 (a int, b int); CREATE TABLE ch (b int) INHERITS (p1, p2)",
		"CREATE TABLE p1 (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE p2 (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE ch (b int GENERATED ALWAYS AS (a + 1) STORED) INHERITS (p1, p2)", true},
	{"two_parents_child_inherits_storage",
		"CREATE TABLE p1 (a int, b text); CREATE TABLE p2 (a int, b text); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ONLY ch ALTER b SET STORAGE EXTERNAL",
		"CREATE TABLE p1 (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE p2 (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ONLY ch ALTER b SET STORAGE EXTERNAL", true},
	{"two_parents_child_declares_grandchild_storage",
		"CREATE TABLE p1 (a int, b text); CREATE TABLE p2 (a int, b text); CREATE TABLE ch (b text) INHERITS (p1, p2); CREATE TABLE gc () INHERITS (ch); ALTER TABLE ONLY gc ALTER b SET STORAGE MAIN",
		"CREATE TABLE p1 (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE p2 (a int, b text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE ch (b text GENERATED ALWAYS AS (a::text) STORED) INHERITS (p1, p2); CREATE TABLE gc () INHERITS (ch); ALTER TABLE ONLY gc ALTER b SET STORAGE MAIN", true},
	{"child_expression_parent_expression",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (p)",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 3) STORED); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (p)", true},
	{"grandchild_expression",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); CREATE TABLE gc (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (c)",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 3) STORED); CREATE TABLE c () INHERITS (p); CREATE TABLE gc (a int, b int GENERATED ALWAYS AS (a + 2) STORED) INHERITS (c)", true},
	{"child_expression_virtual_check",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2), CHECK (a > 0)) INHERITS (p)",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 3)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2), CHECK (a > 0)) INHERITS (p)", false},
	// VIRTUAL SET EXPRESSION is refused while the table has a CHECK
	// constraint, one it inherits too, which only its parent can drop.
	{"child_virtual_expression_inherited_check",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL CHECK (b > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL) INHERITS (p)",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL CHECK (b > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 3) VIRTUAL) INHERITS (p)", false},
	{"child_virtual_expression_inherited_and_local_check",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL, CONSTRAINT k CHECK (a > 0)) INHERITS (p)",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 3) VIRTUAL, CONSTRAINT k CHECK (a > 0)) INHERITS (p)", false},
	{"child_virtual_expression_parent_other_check",
		"CREATE TABLE p (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2)) INHERITS (p)",
		"CREATE TABLE p (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 3)) INHERITS (p)", false},
	// The drop of a CHECK a table declares takes its descendants' copies,
	// and their comments, which come back after the add.
	{"child_virtual_expression_inherited_check_comments",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL) INHERITS (p); CREATE TABLE s () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'; COMMENT ON CONSTRAINT k ON s IS 'sk'",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c (a int, b int GENERATED ALWAYS AS (a + 3) VIRTUAL) INHERITS (p); CREATE TABLE s () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'; COMMENT ON CONSTRAINT k ON s IS 'sk'", false},
	{"parent_virtual_expression_check_child_comment",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 2) VIRTUAL, CONSTRAINT k CHECK (a > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'", false},
	{"rebuilt_check_child_comment",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED, CONSTRAINT k CHECK (b > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) VIRTUAL, CONSTRAINT k CHECK (b > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'", false},
	{"retype_read_check_child_comment",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED, CONSTRAINT k CHECK (b > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'",
		"CREATE TABLE p (a bigint, b int GENERATED ALWAYS AS (a + 1) STORED, CONSTRAINT k CHECK (b > 0)); CREATE TABLE c () INHERITS (p); COMMENT ON CONSTRAINT k ON c IS 'ck'", true},
	{"partition_virtual_expression_check",
		"CREATE TABLE p (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 1)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE p (a int CHECK (a > 0), b int GENERATED ALWAYS AS (a + 2)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10)", false},

	// PostgreSQL 18's not-null constraints. A child's copy survives while
	// any parent holds the constraint, so parents sharing it replace theirs
	// together.
	{"not_valid_two_parents",
		"CREATE TABLE p1 (a int CONSTRAINT nn NOT NULL); CREATE TABLE p2 (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p1, p2)",
		"CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE p1 ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"not_valid_two_parents_local_child",
		"CREATE TABLE p1 (a int CONSTRAINT nn NOT NULL); CREATE TABLE p2 (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch (a int CONSTRAINT nn NOT NULL) INHERITS (p1, p2)",
		"CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch (a int) INHERITS (p1, p2); ALTER TABLE ch ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p1 ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"not_valid_two_parents_grandchild",
		"CREATE TABLE p1 (a int CONSTRAINT nn NOT NULL); CREATE TABLE p2 (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p1, p2); CREATE TABLE gc () INHERITS (ch)",
		"CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p1 ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	// ALTER CONSTRAINT refuses a foreign table (42809).
	{"foreign_no_inherit", foreignServer + "CREATE FOREIGN TABLE ft (a int NOT NULL) SERVER s", foreignServer + "CREATE FOREIGN TABLE ft (a int NOT NULL NO INHERIT) SERVER s", false},
	{"foreign_inherit", foreignServer + "CREATE FOREIGN TABLE ft (a int NOT NULL NO INHERIT) SERVER s", foreignServer + "CREATE FOREIGN TABLE ft (a int NOT NULL) SERVER s", false},
	{"foreign_not_valid", foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT nn NOT NULL) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"foreign_validate", foreignServer + "CREATE FOREIGN TABLE ft (a int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT nn NOT NULL a NOT VALID",
		foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT nn NOT NULL) SERVER s", false},
	{"foreign_comment", foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT nn NOT NULL) SERVER s; COMMENT ON CONSTRAINT nn ON ft IS 'k'",
		foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT nn NOT NULL NO INHERIT) SERVER s; COMMENT ON CONSTRAINT nn ON ft IS 'k'", false},
	{"foreign_becomes_not_valid", foreignServer + "CREATE FOREIGN TABLE ft (a int) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"foreign_becomes_no_inherit", foreignServer + "CREATE FOREIGN TABLE ft (a int) SERVER s", foreignServer + "CREATE FOREIGN TABLE ft (a int NOT NULL NO INHERIT) SERVER s", false},
	{"foreign_create", foreignServer, foreignServer + "CREATE FOREIGN TABLE ft (a int NOT NULL NO INHERIT, b int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT bn NOT NULL b NOT VALID", false},
	// A child's own constraint is added before its parent's, which merges
	// with it; the other way the child's is refused (55000) or takes the
	// parent's name.
	{"parent_and_child_not_valid",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a NOT VALID; ALTER TABLE p ADD CONSTRAINT pn NOT NULL a NOT VALID", false},
	{"parent_and_child_not_valid_names_reversed",
		"CREATE TABLE a (x int); CREATE TABLE b () INHERITS (a)",
		"CREATE TABLE a (x int); CREATE TABLE b () INHERITS (a); ALTER TABLE b ADD CONSTRAINT bn NOT NULL x NOT VALID; ALTER TABLE a ADD CONSTRAINT an NOT NULL x NOT VALID", false},
	{"parent_not_valid_child_valid",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a; ALTER TABLE p ADD CONSTRAINT pn NOT NULL a NOT VALID", false},
	{"two_parents_and_child_not_valid",
		"CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2)",
		"CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ch ADD CONSTRAINT cn NOT NULL a NOT VALID; ALTER TABLE p1 ADD CONSTRAINT n1 NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT n2 NOT NULL a NOT VALID", false},
	{"two_parents_and_child_valid",
		"CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2)",
		"CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ch ADD CONSTRAINT cn NOT NULL a; ALTER TABLE p1 ALTER a SET NOT NULL; ALTER TABLE p2 ALTER a SET NOT NULL", false},
	{"parent_valid_child_named",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a; ALTER TABLE p ALTER a SET NOT NULL", false},
	{"parent_valid_child_default_name",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ALTER a SET NOT NULL; ALTER TABLE p ALTER a SET NOT NULL", false},
	// A child's override of a column its parent's ADD COLUMN brings.
	{"child_override_not_valid", "CREATE TABLE p (x int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (x int, a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a NOT VALID", false},
	{"child_override_no_inherit", "CREATE TABLE p (x int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (x int, a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a NO INHERIT", false},
	{"child_override_named", "CREATE TABLE p (x int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (x int, a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT chn NOT NULL a", false},
	// A parent's NO INHERIT leaves each child its copy as its own, which a
	// child the target holds NOT VALID then replaces.
	{"parent_no_inherit_not_valid_child_not_valid", "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID; ALTER TABLE ch ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"parent_no_inherit_not_valid_child_renamed", "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID; ALTER TABLE ch ADD CONSTRAINT cn NOT NULL a NOT VALID", false},
	{"parent_no_inherit_not_valid_grandchild", "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID; ALTER TABLE ch ADD CONSTRAINT cn NOT NULL a NOT VALID", false},
	// An identity column needs its NOT NULL, so a descendant's DROP
	// IDENTITY goes before its parent drops the constraint.
	{"child_identity_not_valid", "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ALTER a ADD GENERATED ALWAYS AS IDENTITY",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"two_parents_child_identity_not_valid", "CREATE TABLE p1 (a int CONSTRAINT nn NOT NULL); CREATE TABLE p2 (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ch ALTER a ADD GENERATED ALWAYS AS IDENTITY",
		"CREATE TABLE p1 (a int); CREATE TABLE p2 (a int); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE p1 ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p2 ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"grandchild_identity_not_valid", "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ALTER a ADD GENERATED ALWAYS AS IDENTITY",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"child_identity_not_valid_own", "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ALTER a ADD GENERATED ALWAYS AS IDENTITY",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE ch ALTER a SET NOT NULL", false},
	// A child the migration creates takes a NOT VALID copy when its parent
	// adds the constraint after it.
	{"new_child_not_valid", "CREATE TABLE p (a int)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"new_grandchild_not_valid", "CREATE TABLE p (a int)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE ch2 () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID", false},
	{"new_children_not_valid_and_valid", "CREATE TABLE p (a int)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; CREATE TABLE ch2 () INHERITS (p)", false},
	{"kept_children_not_valid_and_valid", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE gc VALIDATE CONSTRAINT nn", false},
	// A constraint a primary key needs inheritable until NO INHERIT gives
	// each child its copy, which a child the target holds nullable drops.
	{"key_no_inherit_child_nullable", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL", false},
	{"key_no_inherit_new_child", "CREATE TABLE p (a int)",
		"CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL", false},
	{"key_no_inherit_added_column", "CREATE TABLE p (x int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (x int, a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL", false},
	{"key_over_no_inherit_child_nullable", "CREATE TABLE p (a int NOT NULL NO INHERIT); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL", false},
	{"key_kept_constraint_no_inherit_child_nullable", "CREATE TABLE p (a int NOT NULL); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER a DROP NOT NULL", false},
	{"key_no_inherit_child_keeps_copy", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT", false},
	// A kept not-null constraint whose name changes is renamed before the
	// table's other changes, which then name it as the target does; the
	// rename recurses to the copies the descendants inherit.
	{"rename_not_null", "CREATE TABLE t (a int CONSTRAINT x NOT NULL)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL)", false},
	{"rename_not_null_default_name", "CREATE TABLE t (a int NOT NULL)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL)", false},
	{"rename_not_null_inherited", "CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)", false},
	{"rename_not_null_partitioned", "CREATE TABLE pt (a int CONSTRAINT x NOT NULL) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1)",
		"CREATE TABLE pt (a int CONSTRAINT y NOT NULL) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1)", false},
	{"rename_not_null_no_inherit", "CREATE TABLE p (a int CONSTRAINT x NOT NULL NO INHERIT); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL NO INHERIT); CREATE TABLE ch () INHERITS (p)", false},
	{"rename_not_null_and_no_inherit", "CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE p RENAME CONSTRAINT x TO y; ALTER TABLE p ALTER CONSTRAINT y NO INHERIT", false},
	{"rename_not_null_and_inherit", "CREATE TABLE t (a int CONSTRAINT x NOT NULL NO INHERIT)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL)", false},
	{"rename_not_null_and_validate", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT x NOT NULL a NOT VALID",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p)", false},
	{"rename_not_null_not_valid", "CREATE TABLE t (a int CONSTRAINT x NOT NULL)", "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT y NOT NULL a NOT VALID", false},
	{"rename_not_null_key", "CREATE TABLE t (a int CONSTRAINT x NOT NULL PRIMARY KEY)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL PRIMARY KEY)", false},
	{"rename_not_null_key_no_inherit", "CREATE TABLE t (a int CONSTRAINT x NOT NULL)",
		"CREATE TABLE t (a int CONSTRAINT y NOT NULL PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT y NO INHERIT", false},
	{"rename_not_null_freed_by_check", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, CONSTRAINT y CHECK (a > 0))", "CREATE TABLE t (a int CONSTRAINT y NOT NULL)", false},
	{"rename_not_null_freed_by_column", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL)", false},
	{"rename_not_null_old_name_taken", "CREATE TABLE t (a int CONSTRAINT x NOT NULL)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL, CONSTRAINT x CHECK (a > 0))", false},
	{"rename_not_null_foreign", foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT x NOT NULL) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT y NOT NULL) SERVER s", false},
	{"rename_not_null_foreign_validate", foreignServer + "CREATE FOREIGN TABLE ft (a int) SERVER s; ALTER FOREIGN TABLE ft ADD CONSTRAINT x NOT NULL a NOT VALID",
		foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT y NOT NULL) SERVER s", false},
	// Renames run in an order that frees each name before another takes
	// it: around a cycle through a temporary name, and after a DROP NOT NULL
	// that frees one, which runs before them.
	{"rename_not_null_swap", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int CONSTRAINT x NOT NULL)", false},
	{"rename_not_null_chain", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int CONSTRAINT z NOT NULL)", false},
	{"rename_not_null_cycle", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL, c int CONSTRAINT z NOT NULL)",
		"CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int CONSTRAINT z NOT NULL, c int CONSTRAINT x NOT NULL)", false},
	{"rename_not_null_swap_default_name", "CREATE TABLE t (a int NOT NULL, b int CONSTRAINT y NOT NULL)",
		"CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int CONSTRAINT t_a_not_null NOT NULL)", false},
	{"rename_not_null_swap_inherited", "CREATE TABLE p (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL, b int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)", false},
	{"rename_not_null_swap_partitioned", "CREATE TABLE pt (k int, a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL) PARTITION BY LIST (k); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1)",
		"CREATE TABLE pt (k int, a int CONSTRAINT y NOT NULL, b int CONSTRAINT x NOT NULL) PARTITION BY LIST (k); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1)", false},
	{"rename_not_null_swap_no_inherit", "CREATE TABLE p (a int CONSTRAINT x NOT NULL NO INHERIT, b int CONSTRAINT y NOT NULL NO INHERIT); CREATE TABLE ch (a int CONSTRAINT y NOT NULL) INHERITS (p)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL NO INHERIT, b int CONSTRAINT x NOT NULL NO INHERIT); CREATE TABLE ch (a int CONSTRAINT y NOT NULL) INHERITS (p)", false},
	{"rename_not_null_swap_comment", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL); COMMENT ON CONSTRAINT x ON t IS 'k'",
		"CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int CONSTRAINT x NOT NULL); COMMENT ON CONSTRAINT y ON t IS 'k'", false},
	{"rename_not_null_swap_validate", "CREATE TABLE p (a int, b int CONSTRAINT y NOT NULL); ALTER TABLE p ADD CONSTRAINT x NOT NULL a NOT VALID; CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL, b int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p)", false},
	{"rename_not_null_swap_no_inherit_after", "CREATE TABLE p (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL, b int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT y NO INHERIT", false},
	{"rename_not_null_swap_foreign", foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT y NOT NULL, b int CONSTRAINT x NOT NULL) SERVER s", false},
	{"rename_not_null_frees_default_name", "CREATE TABLE t (a int CONSTRAINT t_c_not_null NOT NULL, b int CONSTRAINT y NOT NULL, c int)",
		"CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int CONSTRAINT x NOT NULL, c int NOT NULL)", false},
	{"rename_not_null_freed_by_drop_not_null", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int)", false},
	{"rename_not_null_freed_by_drop_not_null_inherited", "CREATE TABLE p (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL, b int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)", false},
	{"rename_not_null_freed_by_drop_not_null_retyped", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)", "CREATE TABLE t (a int CONSTRAINT y NOT NULL, b bigint)", false},
	{"rename_not_null_freed_by_drop_not_null_reused", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)",
		"CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int, c int CONSTRAINT x NOT NULL)", false},
	{"rename_not_null_freed_by_drop_not_null_foreign", foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL) SERVER s",
		foreignServer + "CREATE FOREIGN TABLE ft (a int CONSTRAINT y NOT NULL, b int) SERVER s", false},
	{"rename_not_null_comment_rebuilt", "CREATE TABLE t (a int CONSTRAINT x NOT NULL)",
		"CREATE TABLE t (a int GENERATED ALWAYS AS (1) STORED CONSTRAINT y NOT NULL); COMMENT ON CONSTRAINT y ON t IS 'k'", false},
	// A table that gains a named not-null constraint while a descendant
	// holds or gains its own adds it under its name: a RENAME after SET NOT
	// NULL would not find the descendant's under the default name (42704).
	{"not_null_named_over_child_own", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE ch ADD CONSTRAINT x NOT NULL a",
		"CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE ch ALTER a SET NOT NULL", false},
	{"not_null_named_over_grandchild_own", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ADD CONSTRAINT x NOT NULL a",
		"CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ALTER a SET NOT NULL", false},
	{"not_null_named_over_child_other_name", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE ch ADD CONSTRAINT c NOT NULL a",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE ch ADD CONSTRAINT c NOT NULL a; ALTER TABLE p ADD CONSTRAINT x NOT NULL a", false},
	{"not_null_named_over_child_gaining_own", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ADD CONSTRAINT c NOT NULL a; ALTER TABLE p ADD CONSTRAINT x NOT NULL a", false},
	{"not_null_named_middle_over_grandchild_own", "CREATE TABLE p (z int); CREATE TABLE ch (a int) INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ADD CONSTRAINT x NOT NULL a",
		"CREATE TABLE p (z int); CREATE TABLE ch (a int CONSTRAINT x NOT NULL) INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ALTER a SET NOT NULL", false},
	// A table takes as its own a not-null constraint it inherits, at any
	// depth, through SET NOT NULL, which keeps its name and validity.
	{"not_null_child_becomes_local", "CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p)",
		"CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ALTER a SET NOT NULL", false},
	{"not_null_grandchild_becomes_local", "CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)",
		"CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ALTER a SET NOT NULL", false},
	{"not_null_child_becomes_local_renamed", "CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE ch ALTER a SET NOT NULL", false},
	{"not_null_child_becomes_local_not_valid", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT x NOT NULL a NOT VALID",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT x NOT NULL a NOT VALID; ALTER TABLE ch ALTER a SET NOT NULL", false},
	{"not_null_child_becomes_local_validated", "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT x NOT NULL a NOT VALID",
		"CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT x NOT NULL a NOT VALID; ALTER TABLE ch VALIDATE CONSTRAINT x; ALTER TABLE ch ALTER a SET NOT NULL", false},
	{"not_null_two_parents_child_becomes_local", "CREATE TABLE p1 (a int CONSTRAINT x NOT NULL); CREATE TABLE p2 (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p1, p2)",
		"CREATE TABLE p1 (a int CONSTRAINT x NOT NULL); CREATE TABLE p2 (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p1, p2); ALTER TABLE ch ALTER a SET NOT NULL", false},
	// A new partition takes its parent's not-null constraints under the
	// parent's names; CREATE TABLE ... PARTITION OF states the ones it holds
	// otherwise, a NOT VALID one is added after it, and a partition's
	// constraints change and take comments as a table's do.
	{"new_partition_not_null_facts", "CREATE TABLE pt (a int NOT NULL, b int, c int, d int) PARTITION BY LIST (a); ALTER TABLE pt ADD CONSTRAINT pt_d_nv NOT NULL d NOT VALID",
		"CREATE TABLE pt (a int NOT NULL, b int, c int, d int) PARTITION BY LIST (a); ALTER TABLE pt ADD CONSTRAINT pt_d_nv NOT NULL d NOT VALID; " +
			"CREATE TABLE pt1 PARTITION OF pt (b CONSTRAINT pt1_b_own NOT NULL, d CONSTRAINT pt_d_nv NOT NULL) FOR VALUES IN (1); " +
			"CREATE TABLE pt2 PARTITION OF pt (a CONSTRAINT pt2_a_own NOT NULL, c NOT NULL NO INHERIT) FOR VALUES IN (2); " +
			"CREATE TABLE pt4 PARTITION OF pt FOR VALUES IN (4); ALTER TABLE pt4 ADD CONSTRAINT pt4_c_nv NOT NULL c NOT VALID; " +
			"COMMENT ON CONSTRAINT pt_a_not_null ON pt1 IS 'copy'; COMMENT ON CONSTRAINT pt2_a_own ON pt2 IS 'own'; COMMENT ON CONSTRAINT pt4_c_nv ON pt4 IS 'not valid'", false},
	{"new_partition_validated_copy", "CREATE TABLE pt (k int NOT NULL, x int) PARTITION BY LIST (k)",
		"CREATE TABLE pt (k int NOT NULL, x int) PARTITION BY LIST (k); CREATE TABLE pa PARTITION OF pt FOR VALUES IN (1); CREATE TABLE pb PARTITION OF pt FOR VALUES IN (2); " +
			"ALTER TABLE pt ADD CONSTRAINT pt_x_nv NOT NULL x NOT VALID; ALTER TABLE pb VALIDATE CONSTRAINT pt_x_nv", false},
	{"new_partition_own_not_null", "CREATE TABLE pt (a int NOT NULL, b int) PARTITION BY LIST (a)",
		"CREATE TABLE pt (a int NOT NULL, b int) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt (b NOT NULL) FOR VALUES IN (1)", true},
	{"partition_not_null_facts_change", "CREATE TABLE pt (a int NOT NULL, b int, c int, d int) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1); ALTER TABLE pt ADD CONSTRAINT pt_d_nv NOT NULL d NOT VALID",
		"CREATE TABLE pt (a int NOT NULL, b int, c int, d int) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1); ALTER TABLE pt ADD CONSTRAINT pt_d_nv NOT NULL d NOT VALID; " +
			"ALTER TABLE pt1 ADD CONSTRAINT pt1_b_own NOT NULL b; ALTER TABLE pt1 ADD CONSTRAINT pt1_c_ni NOT NULL c NO INHERIT; ALTER TABLE pt1 VALIDATE CONSTRAINT pt_d_nv; " +
			"COMMENT ON CONSTRAINT pt_a_not_null ON pt1 IS 'copy'; COMMENT ON CONSTRAINT pt1_b_own ON pt1 IS 'own'", false},

	// Recorded as gaps (migrationPlannerGaps).
	{"new_partition_attached_not_null_name", "CREATE TABLE pt (a int NOT NULL, b int) PARTITION BY LIST (a)",
		"CREATE TABLE pt (a int NOT NULL, b int) PARTITION BY LIST (a); CREATE TABLE pt2 (a int CONSTRAINT pt2_a_own NOT NULL, b int); ALTER TABLE pt ATTACH PARTITION pt2 FOR VALUES IN (2)", false},
	{"new_partition_not_valid_copy", "CREATE TABLE pt (a int NOT NULL, d int) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1); ALTER TABLE pt ADD CONSTRAINT pt_d_nv NOT NULL d NOT VALID",
		"CREATE TABLE pt (a int NOT NULL, d int) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt FOR VALUES IN (1); CREATE TABLE pt2 PARTITION OF pt FOR VALUES IN (2); ALTER TABLE pt ADD CONSTRAINT pt_d_nv NOT NULL d NOT VALID", false},
	{"publication_virtual_expression",
		"CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 1)); DROP PUBLICATION IF EXISTS pub; CREATE PUBLICATION pub FOR TABLE t",
		"CREATE TABLE t (a int, b int GENERATED ALWAYS AS (a + 2)); DROP PUBLICATION IF EXISTS pub; CREATE PUBLICATION pub FOR TABLE t", false},
	{"rename_not_null_to_unnamed", "CREATE TABLE t (a int CONSTRAINT x NOT NULL)", "CREATE TABLE t (a int NOT NULL)", false},
	{"rename_not_null_child_own_name", "CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch (a int CONSTRAINT c NOT NULL) INHERITS (p)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL); CREATE TABLE ch (a int CONSTRAINT c NOT NULL) INHERITS (p)", false},
	{"rename_not_null_grandchild_own_name", "CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc (a int CONSTRAINT g NOT NULL) INHERITS (ch)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc (a int CONSTRAINT g NOT NULL) INHERITS (ch)", false},
	{"rename_not_null_partition_own_name", "CREATE TABLE pt (a int CONSTRAINT x NOT NULL) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt (CONSTRAINT c NOT NULL a) FOR VALUES IN (1)",
		"CREATE TABLE pt (a int CONSTRAINT y NOT NULL) PARTITION BY LIST (a); CREATE TABLE pt1 PARTITION OF pt (CONSTRAINT c NOT NULL a) FOR VALUES IN (1)", false},
	{"rename_not_null_two_parents", "CREATE TABLE p1 (a int CONSTRAINT x NOT NULL); CREATE TABLE p2 (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p1, p2)",
		"CREATE TABLE p1 (a int CONSTRAINT y NOT NULL); CREATE TABLE p2 (a int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p1, p2)", false},
	{"rename_not_null_freed_by_not_valid", "CREATE TABLE t (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL)",
		"CREATE TABLE t (a int CONSTRAINT y NOT NULL, b int); ALTER TABLE t ADD CONSTRAINT z NOT NULL b NOT VALID", false},
	{"rename_not_null_freed_by_other_parent", "CREATE TABLE p (a int CONSTRAINT x NOT NULL, b int CONSTRAINT y NOT NULL NO INHERIT); CREATE TABLE q (b int CONSTRAINT y NOT NULL); CREATE TABLE ch () INHERITS (p, q)",
		"CREATE TABLE p (a int CONSTRAINT y NOT NULL, b int); CREATE TABLE q (b int); CREATE TABLE ch () INHERITS (p, q)", false},
	{"not_null_child_becomes_inherited_only", "CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE ch ALTER a SET NOT NULL",
		"CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p)", false},
	{"not_null_grandchild_becomes_inherited_only", "CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ALTER a SET NOT NULL",
		"CREATE TABLE p (a int CONSTRAINT x NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch)", false},
	// A table's own NOT NULL on a column it only inherits: SET NOT NULL
	// states it where it makes the constraint, without ONLY on a table with
	// children; under another name than the one it inherits, CREATE TABLE
	// declares it, and a kept child that takes its parent's new one as its
	// own makes it so after the parent's.
	{"new_child_not_null_with_children", "CREATE TABLE p (a int, b int)",
		"CREATE TABLE p (a int, b int); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL; CREATE TABLE g () INHERITS (c)", true},
	{"new_child_takes_inherited_not_null", "CREATE TABLE p (a int, b int NOT NULL)",
		"CREATE TABLE p (a int, b int NOT NULL); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY c ALTER b SET NOT NULL", true},
	{"new_child_not_null_over_inherited", "CREATE TABLE p (a int, b int NOT NULL)",
		"CREATE TABLE p (a int, b int NOT NULL); CREATE TABLE c (NOT NULL b) INHERITS (p)", false},
	{"kept_child_takes_new_parent_not_null", "CREATE TABLE p (a int, b int); CREATE TABLE c () INHERITS (p); CREATE TABLE g () INHERITS (c)",
		"CREATE TABLE p (a int, b int NOT NULL); CREATE TABLE c () INHERITS (p); CREATE TABLE g () INHERITS (c); ALTER TABLE ONLY c ALTER b SET NOT NULL", true},
	{"kept_child_own_not_null_with_parent", "CREATE TABLE p (a int, b int); CREATE TABLE c () INHERITS (p)",
		"CREATE TABLE p (a int, b int); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL; ALTER TABLE p ALTER b SET NOT NULL", true},
	// SET NOT NULL numbers the default name another constraint of the
	// schema holds, which ADD CONSTRAINT keeps.
	{"child_not_null_restored_name_taken",
		"CREATE TABLE p (a int, b int); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL; CREATE TABLE q (x int CONSTRAINT c_b_not_null CHECK (x > 0))",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL; CREATE TABLE q (x int CONSTRAINT c_b_not_null CHECK (x > 0))", false},
	{"rebuilt_root_not_null_name_restored_below",
		"CREATE TABLE p (a int, b int); CREATE TABLE c1 () INHERITS (p); CREATE TABLE c2 () INHERITS (p)",
		"CREATE TABLE p (a int, b int GENERATED ALWAYS AS (a + 1) STORED); CREATE TABLE c1 () INHERITS (p); CREATE TABLE c2 () INHERITS (p); ALTER TABLE c2 ADD CONSTRAINT custom_nn NOT NULL b; ALTER TABLE p ALTER b SET NOT NULL; ALTER TABLE ONLY c1 ALTER b SET NOT NULL", false},
	{"new_child_not_null_name_taken", "CREATE TABLE p (a int, b int); CREATE TABLE q (x int CONSTRAINT c_b_not_null CHECK (x > 0))",
		"CREATE TABLE p (a int, b int); CREATE TABLE c () INHERITS (p); ALTER TABLE c ALTER b SET NOT NULL; CREATE TABLE q (x int CONSTRAINT c_b_not_null CHECK (x > 0))", false},
}

// migrationPlannerData are the queries whose rows a case's migration keeps:
// they read the same after the migration as in its to schema.
var migrationPlannerData = map[string]string{
	"stored_to_plain_retype_read": "SELECT a, b FROM t",
	"stored_to_plain_drop_read":   "SELECT c, b FROM t",
}

// foreignServer is the wrapper and server the foreign table cases use.
const foreignServer = "CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; "

// migrationPlannerGaps are the cases whose migration the planner cannot make
// PostgreSQL's yet, with what PostgreSQL does with it: the SQLSTATE it
// refuses it with, or "differs" for a schema other than the target. An entry
// fails once that changes.
var migrationPlannerGaps = map[string]string{
	// The catalog does not model publications, and PostgreSQL 18 refuses a
	// VIRTUAL column's SET EXPRESSION in a table one publishes.
	"publication_virtual_expression": "0A000",
	// A target statement that names no not-null constraint keeps the
	// source's name: an SDL written before the sync read these names states
	// none, and a migration does not rename what it leaves unstated.
	"rename_not_null_to_unnamed": "differs",
	// A descendant holding the column's constraint under another name
	// refuses the parent's rename (42704), and ALTER TABLE ONLY refuses one
	// with descendants (42P16), at any depth and for a partition too; one
	// inheriting it from a second parent refuses it as well (42P16), and
	// renaming that copy is refused for it being inherited (42P16). Only
	// dropping and adding the constraint again would reach these targets.
	"rename_not_null_child_own_name":      "differs",
	"rename_not_null_grandchild_own_name": "differs",
	"rename_not_null_partition_own_name":  "differs",
	"rename_not_null_two_parents":         "differs",
	// The name the rename takes is freed by the drop that replaces the other
	// constraint with a NOT VALID one, which runs after the renames.
	"rename_not_null_freed_by_not_valid": "differs",
	// The name the rename takes in a descendant is freed by another
	// parent's DROP NOT NULL; the renames of a table wait only for its own
	// drops, and the parent's NO INHERIT drop frees nothing below it.
	"rename_not_null_freed_by_other_parent": "differs",
	// No ALTER makes a table's own not-null constraint one it only inherits:
	// DROP NOT NULL and DROP CONSTRAINT refuse an inherited one (42P16).
	"not_null_child_becomes_inherited_only":      "differs",
	"not_null_grandchild_becomes_inherited_only": "differs",
	// CREATE TABLE ... PARTITION OF makes a not-null constraint a column
	// element names the partition's own (conislocal), where ATTACH PARTITION
	// of a table holding it leaves it inherited only, and makes valid the
	// copy of a parent's NOT VALID constraint, which a partition that
	// existed when the parent added it holds NOT VALID. Only a CREATE TABLE
	// and ATTACH PARTITION would reach these targets. A synced snapshot
	// records no locality for a partition's constraints; it records the
	// NOT VALID copy (TablePartitionMetadata.not_null_constraints), which a
	// migration creating the partition makes valid.
	"new_partition_attached_not_null_name": "differs",
	"new_partition_not_valid_copy":         "differs",
}

// TestMigrationPlannerMatchesPostgres runs each migrationPlannerCases
// migration GenerateMigration writes at PG18 on the pg18 pin, after its from
// schema, and holds what it leaves to what its to schema makes there
// (migrationPlannerState); the catalog the migration leaves holds no
// difference from the target either.
func TestMigrationPlannerMatchesPostgres(t *testing.T) {
	testMigrationPlanner(t, testcontainer.PG18, PG18)
}

// TestMigrationPlannerMatchesPostgres17 is TestMigrationPlannerMatchesPostgres
// at PG17 on the default pin, for the cases whose forms PostgreSQL 17 has.
func TestMigrationPlannerMatchesPostgres17(t *testing.T) {
	testMigrationPlanner(t, testcontainer.Default, PG17)
}

func testMigrationPlanner(t *testing.T, role string, version Version) {
	o := newGeneratedOracle(t, role)
	t.Cleanup(func() {
		if _, err := o.conn.ExecContext(o.ctx, "DROP PUBLICATION IF EXISTS pub"); err != nil {
			t.Error(err)
		}
	})
	for _, tc := range migrationPlannerCases {
		if version == PG17 && !tc.pg17 {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			if err := o.run(t, tc.to); err != nil {
				t.Fatal(err)
			}
			want := append(migrationPlannerState(t, o), migrationPlannerRows(t, o, migrationPlannerData[tc.name])...)
			from, err := LoadSQLWithVersion(tc.from, version)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQLWithVersion(tc.to, version)
			if err != nil {
				t.Fatal(err)
			}
			plan := GenerateMigration(from, to, Diff(from, to))
			migration := plan.SQL()
			if version >= PG18 && tc.pg17 {
				// A change PostgreSQL 17 can make is written in the syntax it
				// takes.
				if err := pg17SyntaxRefusal(plan); err != nil {
					t.Errorf("the migration writes syntax PostgreSQL 18 added for a change PostgreSQL 17 can make: %v\n%s", err, migration)
				}
			}
			if err := o.run(t, tc.from); err != nil {
				t.Fatal(err)
			}
			outcome := "ok"
			var refusal error
			if _, err := o.conn.ExecContext(o.ctx, migration); err != nil {
				var pgErr *pgconn.PgError
				if !errors.As(err, &pgErr) {
					t.Fatal(err)
				}
				outcome, refusal = pgErr.Code, err
			}
			var got []string
			if outcome == "ok" {
				if got = append(migrationPlannerState(t, o), migrationPlannerRows(t, o, migrationPlannerData[tc.name])...); !slices.Equal(got, want) {
					outcome = "differs"
				}
			}
			if gap, ok := migrationPlannerGaps[tc.name]; ok {
				switch {
				case outcome == "ok":
					t.Errorf("migrationPlannerGaps lists %s, and PostgreSQL now reaches the target with its migration: remove the entry\n%s", tc.name, migration)
				case outcome != gap:
					t.Errorf("migrationPlannerGaps records %s for %s, and PostgreSQL answers %s\n%s", gap, tc.name, outcome, migration)
				}
				return
			}
			switch outcome {
			case "ok":
			case "differs":
				t.Fatalf("after the migration:\ngot:  %q\nwant: %q\n%s", got, want, migration)
			default:
				t.Fatalf("PostgreSQL refuses the migration: %v\n%s", refusal, migration)
			}
			after, err := LoadSQLWithVersion(tc.from+";\n"+migration, version)
			if err != nil {
				t.Fatalf("the catalog refuses the migration: %v\n%s", err, migration)
			}
			if again := Diff(after, to); !again.IsEmpty() {
				t.Errorf("the migrated catalog differs from the target:\n%s", GenerateMigration(after, to, again).SQL())
			}
		})
	}
}

// pg17SyntaxRefusal returns why PostgreSQL 17's grammar refuses a statement
// of the plan, or nil.
func pg17SyntaxRefusal(plan *MigrationPlan) error {
	for _, op := range plan.Ops {
		list, err := pgparser.ParseRelease(op.SQL, int(PG17))
		if err != nil {
			return fmt.Errorf("%q: %w", op.SQL, err)
		}
		if list == nil {
			continue
		}
		for _, item := range list.Items {
			if err := refusePG18Syntax(unwrapRawStmt(item)); err != nil {
				return fmt.Errorf("%q: %w", op.SQL, err)
			}
		}
	}
	return nil
}

// migrationPlannerRows reads the rows query returns, each a line, or none
// for no query.
func migrationPlannerRows(t *testing.T, o *generatedOracle, query string) []string {
	t.Helper()
	if query == "" {
		return nil
	}
	rows, err := o.conn.QueryContext(o.ctx, "SELECT row_to_json(q)::text FROM ("+query+") q")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out = append(out, "row "+line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// migrationPlannerState reads schema public as the migrations change it,
// each object a line, in order: every column with its type, NOT NULL,
// generation, identity, default or expression, storage, compression,
// collation, foreign options and inheritance counts; every constraint with its definition,
// inheritance counts, NO INHERIT and validity; indexes, views, sequences and
// their owners, triggers, inheritance, and column and constraint comments.
func migrationPlannerState(t *testing.T, o *generatedOracle) []string {
	t.Helper()
	rows, err := o.conn.QueryContext(o.ctx, `
SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
  || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END
  || CASE WHEN a.attgenerated <> '' THEN ' generated ' || a.attgenerated::text ELSE '' END
  || CASE WHEN a.attidentity <> '' THEN ' identity ' || a.attidentity::text ELSE '' END
  || coalesce(' expr ' || pg_catalog.pg_get_expr(d.adbin, d.adrelid), '')
  || ' storage ' || a.attstorage::text
  || CASE WHEN a.attcompression <> '' THEN ' compression ' || a.attcompression::text ELSE '' END
  || coalesce(' collate ' || nullif(a.attcollation, 0)::regcollation::text, '')
  || coalesce(' options ' || pg_catalog.array_to_string(a.attfdwoptions, ','), '')
  || ' local ' || a.attislocal || ' inherited ' || a.attinhcount
FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'f', 'v', 'm') AND a.attnum > 0 AND NOT a.attisdropped
UNION ALL
SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || pg_catalog.pg_get_constraintdef(k.oid)
  || ' local ' || k.conislocal || ' inherited ' || k.coninhcount || ' no inherit ' || k.connoinherit || ' valid ' || k.convalidated
FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
WHERE c.relnamespace = 'public'::regnamespace
UNION ALL
SELECT 'index ' || pg_catalog.pg_get_indexdef(i.indexrelid) FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
WHERE c.relnamespace = 'public'::regnamespace
UNION ALL
SELECT 'view ' || c.relname || ' ' || pg_catalog.pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
UNION ALL
SELECT 'sequence ' || c.relname || ' ' || pg_catalog.format_type(s.seqtypid, NULL) || ' ' || s.seqstart || ' ' || s.seqincrement || ' ' || s.seqmin || ' ' || s.seqmax
  || coalesce(' owned by ' || (SELECT oc.relname || '.' || oa.attname FROM pg_catalog.pg_depend dep
     JOIN pg_catalog.pg_class oc ON oc.oid = dep.refobjid
     JOIN pg_catalog.pg_attribute oa ON oa.attrelid = dep.refobjid AND oa.attnum = dep.refobjsubid
     WHERE dep.classid = 'pg_catalog.pg_class'::regclass AND dep.objid = c.oid AND dep.refclassid = 'pg_catalog.pg_class'::regclass AND dep.deptype IN ('a', 'i')), '')
FROM pg_catalog.pg_class c JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid WHERE c.relnamespace = 'public'::regnamespace
UNION ALL
SELECT 'trigger ' || pg_catalog.pg_get_triggerdef(g.oid) FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid
WHERE c.relnamespace = 'public'::regnamespace AND NOT g.tgisinternal
UNION ALL
SELECT 'inherits ' || c.relname || ' ' || p.relname || ' ' || i.inhseqno FROM pg_catalog.pg_inherits i
JOIN pg_catalog.pg_class c ON c.oid = i.inhrelid JOIN pg_catalog.pg_class p ON p.oid = i.inhparent
WHERE c.relnamespace = 'public'::regnamespace
UNION ALL
SELECT 'comment ' || c.relname || '.' || a.attname || ' ' || pg_catalog.col_description(c.oid, a.attnum)
FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
WHERE c.relnamespace = 'public'::regnamespace AND a.attnum > 0 AND pg_catalog.col_description(c.oid, a.attnum) IS NOT NULL
UNION ALL
SELECT 'constraint comment ' || c.relname || '.' || k.conname || ' ' || pg_catalog.obj_description(k.oid, 'pg_constraint')
FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
WHERE c.relnamespace = 'public'::regnamespace AND pg_catalog.obj_description(k.oid, 'pg_constraint') IS NOT NULL
ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out = append(out, strings.TrimSpace(line))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
