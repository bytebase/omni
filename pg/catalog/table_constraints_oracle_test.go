package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// tableConstraintScripts are the scripts the table constraint oracles run,
// each on an empty schema public and one statement at a time: what renaming,
// retyping and INHERIT do to an inheritance tree, which constraints a parent
// passes on, the names constraints take and refuse, what USING INDEX takes,
// exclusion columns, and the order the passes of ALTER TABLE run in.
var tableConstraintScripts = []struct {
	name  string
	steps []string
}{
	{"inherited_rename", []string{
		// renameatt_internal: a column is renamed in every descendant, partitions
		// too, first; ONLY refuses a table with children, a column inherited from
		// a parent outside the tree is refused, and so is a typed table's.
		"CREATE TABLE p (a int, b int, c text)",
		"CREATE TABLE c () INHERITS (p)",
		"CREATE TABLE g (d int) INHERITS (c)",
		"ALTER TABLE p RENAME COLUMN b TO bb",
		"ALTER TABLE p DROP COLUMN bb",
		"ALTER TABLE ONLY p RENAME COLUMN a TO aa",
		"ALTER TABLE c RENAME COLUMN a TO aa",
		"ALTER TABLE ONLY p RENAME COLUMN nosuch TO z",
		"ALTER TABLE p RENAME COLUMN nosuch TO z",
		"ALTER TABLE p RENAME COLUMN a TO d",
		"ALTER TABLE p RENAME COLUMN c TO cc",
		"CREATE TABLE p2 (a int)",
		"CREATE TABLE p3 (a int)",
		"CREATE TABLE m (a int) INHERITS (p2, p3)",
		"ALTER TABLE p2 RENAME COLUMN a TO x",
		"CREATE TABLE r (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE r1 PARTITION OF r FOR VALUES FROM (0) TO (10)",
		"ALTER TABLE r RENAME COLUMN b TO bb",
		"ALTER TABLE r1 RENAME COLUMN bb TO x",
		"ALTER TABLE ONLY r RENAME COLUMN bb TO x",
		"CREATE TYPE ty AS (a int, b int)",
		"CREATE TABLE typed OF ty",
		"ALTER TABLE typed RENAME COLUMN a TO z",
		// The catalog keeps a typed table's columns not local (attislocal),
		// which PostgreSQL makes local: not this test's concern.
		"DROP TABLE typed",
	}},
	{"inherited_retype", []string{
		// ATPrepAlterColumnType: ALTER COLUMN TYPE reaches every descendant, each
		// reading USING against itself; ONLY refuses a table with children, an
		// inherited column or one a parent outside the tree passes on is refused,
		// and so are a typed table's and a descendant's partition key column.
		"CREATE TABLE p (a int, b text)",
		"CREATE TABLE c (d int) INHERITS (p)",
		"CREATE TABLE g () INHERITS (c)",
		"ALTER TABLE p ALTER COLUMN a TYPE bigint",
		"ALTER TABLE ONLY p ALTER COLUMN a TYPE int",
		"ALTER TABLE c ALTER COLUMN a TYPE int",
		"ALTER TABLE p ALTER COLUMN b TYPE int USING length(b)",
		"ALTER TABLE p ALTER COLUMN a TYPE text USING a::text || 'x', ALTER COLUMN b TYPE text",
		"CREATE VIEW gv AS SELECT a FROM g",
		"ALTER TABLE p ALTER COLUMN a TYPE varchar(10)",
		"DROP VIEW gv",
		"ALTER TABLE p ALTER COLUMN a TYPE varchar(10)",
		"CREATE TABLE p2 (a int)",
		"CREATE TABLE p3 (a int)",
		"CREATE TABLE m () INHERITS (p2, p3)",
		"ALTER TABLE p2 ALTER COLUMN a TYPE bigint",
		"CREATE TABLE r (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE r1 PARTITION OF r FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE r2 PARTITION OF r FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (b)",
		"CREATE TABLE r21 PARTITION OF r2 FOR VALUES FROM (0) TO (10)",
		"ALTER TABLE r ALTER COLUMN b TYPE bigint",
		"CREATE TABLE s (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE s1 PARTITION OF s FOR VALUES FROM (0) TO (10)",
		"ALTER TABLE s ALTER COLUMN b TYPE bigint",
		"ALTER TABLE s1 ALTER COLUMN b TYPE int",
		"ALTER TABLE ONLY s ALTER COLUMN b TYPE int",
		"CREATE TYPE ty AS (a int, b int)",
		"CREATE TABLE typed OF ty",
		"ALTER TABLE typed ALTER COLUMN a TYPE bigint",
		// The catalog keeps a typed table's columns not local (attislocal),
		// which PostgreSQL makes local: not this test's concern.
		"DROP TABLE typed",
	}},
	{"inherit", []string{
		// ATPrepAddInherit, ATExecAddInherit and CreateInheritance: a table
		// inherits a parent once, not a partitioned table or a partition, and a
		// typed table, a partition or a partitioned table does not change its
		// parents; a foreign table can be a parent.
		"CREATE TABLE p (a int NOT NULL, b int)",
		"CREATE TABLE c (a int NOT NULL, b int, x int)",
		"ALTER TABLE c INHERIT p",
		"ALTER TABLE c INHERIT p",
		"CREATE TABLE c2 () INHERITS (p)",
		"ALTER TABLE c2 INHERIT p",
		"ALTER TABLE p INHERIT c",
		"ALTER TABLE p INHERIT p",
		"CREATE TABLE c3 (b int)",
		"ALTER TABLE c3 INHERIT p",
		"CREATE TABLE c4 (a int, b int)",
		"ALTER TABLE c4 INHERIT p",
		"CREATE TABLE q (a int, b int)",
		"ALTER TABLE c NO INHERIT q",
		"ALTER TABLE c INHERIT q",
		"ALTER TABLE c NO INHERIT q",
		"CREATE TABLE pt (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (0) TO (10)",
		"CREATE TABLE x (a int, b int)",
		"ALTER TABLE x INHERIT pt",
		"ALTER TABLE x INHERIT pt1",
		"ALTER TABLE pt INHERIT q",
		"ALTER TABLE pt1 INHERIT q",
		"ALTER TABLE pt1 NO INHERIT pt",
		"CREATE TYPE ty AS (a int, b int)",
		"CREATE TABLE typed OF ty",
		"ALTER TABLE typed INHERIT q",
		"CREATE FOREIGN DATA WRAPPER w",
		"CREATE SERVER sv FOREIGN DATA WRAPPER w",
		"CREATE FOREIGN TABLE ft (a int, b int) SERVER sv",
		"CREATE TABLE fc (a int, b int)",
		"ALTER TABLE fc INHERIT ft",
		// The catalog keeps a typed table's columns not local (attislocal),
		// which PostgreSQL makes local: not this test's concern.
		"DROP TABLE typed",
	}},
	{"inherited_constraints", []string{
		// A key, unique, exclusion or foreign key constraint added to a parent
		// reaches partitions only (DefineIndex, addFkRecurseReferencing), while a
		// primary key's columns become not-null in the children too; ONLY with
		// children needs their columns not-null first (ATPrepAddPrimaryKey), and
		// ONLY or (at 17) NOT VALID foreign keys on a partitioned table are refused
		// (ATAddForeignKeyConstraint).
		"CREATE TABLE r (id int PRIMARY KEY)",
		"CREATE TABLE p (a int, b int, c int)",
		"CREATE TABLE ch () INHERITS (p)",
		"ALTER TABLE p ADD PRIMARY KEY (a)",
		"ALTER TABLE p ADD UNIQUE (b)",
		"ALTER TABLE p ADD CONSTRAINT p_fk FOREIGN KEY (c) REFERENCES r",
		"ALTER TABLE p ADD EXCLUDE USING btree (c WITH =)",
		"ALTER TABLE p ADD CONSTRAINT p_chk CHECK (a > 0)",
		"ALTER TABLE ch ADD PRIMARY KEY (a)",
		"ALTER TABLE ch ADD CONSTRAINT p_fk FOREIGN KEY (c) REFERENCES r",
		"CREATE TABLE p2 (a int PRIMARY KEY, b int UNIQUE, c int REFERENCES r, CHECK (b > 0))",
		"CREATE TABLE ch2 () INHERITS (p2)",
		"CREATE TABLE q (a int, b int)",
		"CREATE TABLE qc () INHERITS (q)",
		"ALTER TABLE ONLY q ADD PRIMARY KEY (a)",
		"ALTER TABLE qc ALTER COLUMN a SET NOT NULL",
		"ALTER TABLE ONLY q ADD PRIMARY KEY (a)",
		"CREATE TABLE u (a int, b int)",
		"CREATE TABLE uc () INHERITS (u)",
		"CREATE UNIQUE INDEX u_a ON u (a)",
		"ALTER TABLE ONLY u ADD PRIMARY KEY USING INDEX u_a",
		"ALTER TABLE u ADD PRIMARY KEY USING INDEX u_a",
		"CREATE TABLE pt (a int, b int) PARTITION BY RANGE (a)",
		"CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (0) TO (10)",
		"ALTER TABLE ONLY pt ADD PRIMARY KEY (a)",
		"ALTER TABLE ONLY pt ALTER COLUMN b SET NOT NULL",
		"ALTER TABLE ONLY pt ADD FOREIGN KEY (b) REFERENCES r",
		"ALTER TABLE ONLY pt ADD FOREIGN KEY (b) REFERENCES nosuch",
		"ALTER TABLE ONLY pt ADD CONSTRAINT r_pkey FOREIGN KEY (b) REFERENCES r",
		"ALTER TABLE pt ADD FOREIGN KEY (b) REFERENCES r NOT VALID",
	}},
	{"constraint_names", []string{
		// A table holds one constraint of a name. CREATE TABLE stores the CHECK
		// constraints, then the not-null ones, where pg_constraint's unique index
		// refuses a name already stored (23505 at 18), then the keys as indexes,
		// the primary key's first, then the foreign keys; ALTER TABLE refuses a
		// name held by another constraint (42710) or relation (42P07).
		"CREATE TABLE t1 (a int, CONSTRAINT x1 CHECK (a > 0), CONSTRAINT x1 NOT NULL a)",
		"CREATE TABLE t2 (a int CONSTRAINT x2 NOT NULL CONSTRAINT x2 CHECK (a > 0))",
		"CREATE TABLE t3 (a int CONSTRAINT x3 NOT NULL, b int CONSTRAINT x3 NOT NULL)",
		"CREATE TABLE t4 (a int CONSTRAINT x4 CHECK (a > 0), b int CONSTRAINT x4 CHECK (b > 0))",
		"CREATE TABLE t5 (a int CONSTRAINT x5 CHECK (a > 0), CONSTRAINT x5 UNIQUE (a))",
		"CREATE TABLE t6 (a int CONSTRAINT x6 PRIMARY KEY, CONSTRAINT x6 CHECK (a > 0))",
		"CREATE TABLE t7 (a int NOT NULL, b int CONSTRAINT t7_a_not_null NOT NULL)",
		"CREATE TABLE t8 (a int PRIMARY KEY, b int, CONSTRAINT t8_a_not_null UNIQUE (b))",
		"CREATE TABLE t9 (a int CONSTRAINT t9_a_not_null PRIMARY KEY)",
		"CREATE TABLE t10 (a int NOT NULL, CONSTRAINT t10_a_not_null CHECK (a > 0))",
		"CREATE TABLE t11 (a int UNIQUE, CONSTRAINT t11_a_key CHECK (a > 0))",
		"CREATE TABLE t12 (a int CONSTRAINT t12_a_check UNIQUE, CHECK (a > 0))",
		"CREATE TABLE t13 (a int UNIQUE, b int, CONSTRAINT t13_a_key PRIMARY KEY (b))",
		"CREATE TABLE t14 (a int, b int, UNIQUE (b), CONSTRAINT t14_b_key UNIQUE (a))",
		"CREATE TABLE t15 (a int, CONSTRAINT t15 UNIQUE (a))",
		"CREATE TABLE t16 (a int CONSTRAINT t16_a_not_null CHECK (a > 0) NOT NULL)",
		"CREATE TABLE t17 (a int CONSTRAINT x17 CHECK (a > 0), CONSTRAINT x17 CHECK (a > 0))",
		"CREATE TABLE ip (a int CONSTRAINT ipx CHECK (a > 0))",
		"CREATE TABLE ic (a int CONSTRAINT ipx NOT NULL) INHERITS (ip)",
		"CREATE TABLE ic2 (a int CONSTRAINT ipx CHECK (a > 0)) INHERITS (ip)",
		"CREATE TABLE u (a int UNIQUE, b int)",
		"ALTER TABLE u ADD CONSTRAINT w CHECK (a > 0)",
		"ALTER TABLE u ADD CONSTRAINT w CHECK (a > 0)",
		"ALTER TABLE u ADD CONSTRAINT w UNIQUE (b)",
		"ALTER TABLE u ADD CONSTRAINT w PRIMARY KEY (b)",
		"ALTER TABLE u ADD CONSTRAINT w EXCLUDE USING btree (b WITH =)",
		"ALTER TABLE u ADD CONSTRAINT w FOREIGN KEY (b) REFERENCES u (a)",
		"ALTER TABLE u ADD CONSTRAINT u_a_key UNIQUE (b)",
		"ALTER TABLE u ADD CONSTRAINT s CHECK (a > 0), ADD CONSTRAINT s CHECK (a < 9)",
		"ALTER TABLE u ADD CONSTRAINT v NOT NULL b",
		"ALTER TABLE u ADD CONSTRAINT v CHECK (a > 0)",
		"CREATE UNIQUE INDEX u_b ON u (b)",
		"ALTER TABLE u ADD CONSTRAINT w UNIQUE USING INDEX u_b",
		"CREATE TABLE ch () INHERITS (u)",
		"ALTER TABLE ch ADD CONSTRAINT w CHECK (a > 0)",
		"ALTER TABLE ch ADD CONSTRAINT w CHECK (a > 0)",
		"CREATE TABLE f (a int NOT NULL, b int, CONSTRAINT f_a_not_null FOREIGN KEY (b) REFERENCES u (a))",
	}},
	{"using_index", []string{
		// transformIndexConstraint: USING INDEX takes this table's unique, plain
		// btree index that backs no constraint and sorts, collates and compares
		// each key column the default way; a primary key's columns become
		// not-null where the index is read (18) or in the next pass (17).
		"CREATE TABLE t (a int, b int, c text)",
		"CREATE TABLE o (a int)",
		"CREATE INDEX t_a ON t (a)",
		"CREATE UNIQUE INDEX o_a ON o (a)",
		"ALTER TABLE t ADD PRIMARY KEY USING INDEX t_a",
		"ALTER TABLE t ADD UNIQUE USING INDEX t_a",
		"ALTER TABLE t ADD UNIQUE USING INDEX o_a",
		"ALTER TABLE t ADD UNIQUE USING INDEX nosuch",
		"ALTER TABLE t ADD UNIQUE USING INDEX o",
		"CREATE UNIQUE INDEX t_p ON t (a) WHERE a > 0",
		"ALTER TABLE t ADD UNIQUE USING INDEX t_p",
		"CREATE UNIQUE INDEX t_e ON t ((a + 1))",
		"ALTER TABLE t ADD UNIQUE USING INDEX t_e",
		"CREATE UNIQUE INDEX t_d ON t (a DESC)",
		"ALTER TABLE t ADD UNIQUE USING INDEX t_d",
		"CREATE UNIQUE INDEX t_cc ON t (c COLLATE \"C\")",
		"ALTER TABLE t ADD UNIQUE USING INDEX t_cc",
		"CREATE UNIQUE INDEX t_co ON t (c text_pattern_ops)",
		"ALTER TABLE t ADD UNIQUE USING INDEX t_co",
		"CREATE UNIQUE INDEX t_ci ON t (c COLLATE \"default\")",
		"ALTER TABLE t ADD UNIQUE USING INDEX t_ci",
		"CREATE UNIQUE INDEX t_oi ON t (a int4_ops)",
		"ALTER TABLE t ADD CONSTRAINT t_oi_c UNIQUE USING INDEX t_oi",
		"CREATE UNIQUE INDEX t_bi ON t (b) INCLUDE (a)",
		"ALTER TABLE t ADD PRIMARY KEY USING INDEX t_bi",
		"CREATE TABLE ex (a int, EXCLUDE USING btree (a WITH =))",
		"ALTER TABLE ex ADD UNIQUE USING INDEX ex_a_excl",
		"CREATE TABLE r (a int, b int)",
		"CREATE UNIQUE INDEX r_a ON r (a)",
		"ALTER TABLE r ADD CONSTRAINT r_a_not_null CHECK (a > 0), ADD PRIMARY KEY USING INDEX r_a",
		"CREATE TABLE r2 (a int)",
		"CREATE UNIQUE INDEX r2_a ON r2 (a)",
		"ALTER TABLE r2 ADD CONSTRAINT nn2 NOT NULL a, ADD PRIMARY KEY USING INDEX r2_a",
		"CREATE TABLE r3 (a int)",
		"CREATE UNIQUE INDEX r3_a ON r3 (a)",
		"ALTER TABLE r3 ADD PRIMARY KEY USING INDEX r3_a, ADD CONSTRAINT nn3 NOT NULL a",
	}},
	{"exclusion_columns", []string{
		// ComputeIndexAttrs: an exclusion element written as a column in
		// parentheses is that column.
		"CREATE TABLE e1 (id int, r int4range, EXCLUDE USING gist ((r) WITH &&))",
		"CREATE TABLE e2 (id int, EXCLUDE ((id) WITH =))",
		"CREATE TABLE e3 (id int, EXCLUDE (((id)) WITH =))",
		"CREATE TABLE e4 (id int, EXCLUDE ((id) DESC WITH =))",
		"CREATE TABLE e5 (id int, r int4range)",
		"ALTER TABLE e5 ADD EXCLUDE ((id) WITH =)",
		"ALTER TABLE e5 ADD CONSTRAINT e5x EXCLUDE USING gist ((r) WITH &&) WHERE (id > 0)",
		"CREATE TABLE e6 (id int, EXCLUDE ((nosuch) WITH =))",
		"CREATE TABLE e7 (id int, n int, EXCLUDE USING btree ((id) WITH =) INCLUDE (n))",
	}},
	{"pass_order", []string{
		// ATPrepCmd and ATParseTransformCmd: ALTER TABLE runs drops first, then
		// type changes, new columns, not-null attributes and constraints (a primary
		// key's after the named ones), keys, then CHECK and foreign keys and
		// defaults, each kind taking its name in that order.
		"CREATE TABLE t1 (a int, b int)",
		"ALTER TABLE t1 ADD PRIMARY KEY (a), ADD CONSTRAINT nn1 NOT NULL a",
		"CREATE TABLE t2 (a int, b int)",
		"ALTER TABLE t2 ADD CONSTRAINT nn2 NOT NULL a, ADD PRIMARY KEY (a)",
		"CREATE TABLE t3 (a int, b int)",
		"ALTER TABLE t3 ADD CONSTRAINT t3_a_not_null CHECK (a > 0), ADD PRIMARY KEY (a)",
		"CREATE TABLE t4 (a int, b int)",
		"ALTER TABLE t4 ADD UNIQUE (a), ADD CONSTRAINT t4_a_key NOT NULL a",
		"CREATE TABLE t5 (a int, b int)",
		"ALTER TABLE t5 ADD CONSTRAINT t5_a_not_null UNIQUE (b), ADD PRIMARY KEY (a)",
		"CREATE TABLE t6 (a int, b int)",
		"ALTER TABLE t6 ADD CONSTRAINT t6_pkey NOT NULL b, ADD PRIMARY KEY (a)",
		"CREATE TABLE t7 (a int, b int)",
		"ALTER TABLE t7 ADD PRIMARY KEY (a), ADD CONSTRAINT nn7 NOT NULL a NO INHERIT",
		"CREATE TABLE t8 (a int, b int)",
		"ALTER TABLE t8 ADD CONSTRAINT t8_a_key CHECK (a > 0), ADD UNIQUE (a)",
		"CREATE TABLE t9 (a int, b int)",
		"ALTER TABLE t9 ADD FOREIGN KEY (b) REFERENCES t9 (a), ADD UNIQUE (a)",
		"CREATE TABLE t10 (a int, b int)",
		"ALTER TABLE t10 ADD CHECK (a > 0), ADD CONSTRAINT t10_a_check UNIQUE (a)",
		"CREATE TABLE t11 (a int, b int)",
		"ALTER TABLE t11 ADD PRIMARY KEY (a), ALTER COLUMN a DROP NOT NULL",
		"CREATE TABLE t12 (a int, b int)",
		"ALTER TABLE t12 ALTER COLUMN a SET NOT NULL, ALTER COLUMN a DROP NOT NULL",
		"CREATE TABLE t13 (a int, b int)",
		"ALTER TABLE t13 ADD UNIQUE (c), ADD COLUMN c int",
		"CREATE TABLE t14 (a int NOT NULL)",
		"ALTER TABLE t14 ALTER COLUMN a ADD GENERATED ALWAYS AS IDENTITY, ALTER COLUMN a DROP IDENTITY",
		"CREATE TABLE t15 (a int GENERATED ALWAYS AS IDENTITY)",
		"ALTER TABLE t15 ALTER COLUMN a DROP IDENTITY, ALTER COLUMN a ADD GENERATED BY DEFAULT AS IDENTITY",
		"CREATE TABLE t16 (a int, b int)",
		"ALTER TABLE t16 ADD CONSTRAINT t16_pkey CHECK (a > 0), ADD PRIMARY KEY (a)",
		"CREATE TABLE t17 (a int, b int)",
		"ALTER TABLE t17 ADD PRIMARY KEY (a), ADD PRIMARY KEY (b)",
		"CREATE TABLE p (a int, b int)",
		"CREATE TABLE pc () INHERITS (p)",
		"ALTER TABLE p ADD PRIMARY KEY (a), ADD CONSTRAINT p_nn NOT NULL b",
	}},
}

// TestTableConstraintsMatchPostgres holds the catalog at PG18 to the pg18
// pin: each statement of each tableConstraintScripts script is refused with
// PostgreSQL's SQLSTATE or taken, and afterwards schema public holds the
// constraints, indexes and columns PostgreSQL stores (tableConstraintState).
func TestTableConstraintsMatchPostgres(t *testing.T) {
	testTableConstraintsMatchPostgres(t, testcontainer.PG18, PG18)
}

// TestTableConstraintsMatchPostgres17 holds the catalog at PG17 to the same
// scripts on the default pin, PostgreSQL 17.
func TestTableConstraintsMatchPostgres17(t *testing.T) {
	testTableConstraintsMatchPostgres(t, testcontainer.Default, PG17)
}

func testTableConstraintsMatchPostgres(t *testing.T, role string, v Version) {
	o := newGeneratedOracle(t, role)
	for _, tc := range tableConstraintScripts {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := o.conn.ExecContext(o.ctx, "DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public"); err != nil {
				t.Fatal(err)
			}
			c := NewWithVersion(v)
			for _, step := range tc.steps {
				_, pgErr := o.conn.ExecContext(o.ctx, step)
				omniErr := execAll(c, step)
				if want, got := o.state(t, pgErr), omniState(t, omniErr); got != want {
					t.Errorf("%s\nomni: %s (%v)\npostgres: %s (%v)", step, got, omniErr, want, pgErr)
				}
			}
			want := tableConstraintState(t, o.ctx, o.conn)
			if got := catalogTableConstraintState(c); !slices.Equal(got, want) {
				t.Errorf("schema public:\nomni:\n  %s\npostgres:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
			}
		})
	}
}

// tableConstraintState reads, in byte order, each constraint of schema
// public's tables (type, conislocal, coninhcount, a CHECK or not-null
// constraint's connoinherit, the constraint it is a partition's copy of,
// the columns of any but a CHECK, and a foreign key's referenced table),
// each index (indisprimary, indisunique and its columns, "expr" for an
// expression) and each table column (type, NOT NULL, attislocal and
// attinhcount). The rows PostgreSQL keeps for a foreign key's referenced
// partitions are left out: the catalog does not keep them.
func tableConstraintState(t *testing.T, ctx context.Context, conn *sql.Conn) []string {
	t.Helper()
	rows, err := conn.QueryContext(ctx, `SELECT line FROM (SELECT 'constraint ' || c.relname || '.' || k.conname || ' ' || k.contype::text
			|| ' local=' || k.conislocal || ' inh=' || k.coninhcount
			|| CASE WHEN k.contype IN ('c', 'n') THEN ' noinherit=' || k.connoinherit ELSE '' END
			|| coalesce(' parent=' || (SELECT pc.relname || '.' || pk.conname FROM pg_catalog.pg_constraint pk
				JOIN pg_catalog.pg_class pc ON pc.oid = pk.conrelid WHERE pk.oid = k.conparentid), '')
			|| CASE WHEN k.contype <> 'c' THEN ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT a.attname FROM pg_catalog.unnest(k.conkey) WITH ORDINALITY u(n, o)
				JOIN pg_catalog.pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = u.n ORDER BY u.o), ',') ELSE '' END
			|| CASE WHEN k.contype = 'f' THEN ' references=' || (SELECT f.relname FROM pg_catalog.pg_class f WHERE f.oid = k.confrelid) ELSE '' END
		FROM pg_catalog.pg_constraint k JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace
			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint pk WHERE pk.oid = k.conparentid AND pk.conrelid = k.conrelid)
		UNION ALL
		SELECT 'index ' || t.relname || '.' || i.relname || ' primary=' || x.indisprimary || ' unique=' || x.indisunique
			|| ' columns=' || pg_catalog.array_to_string(ARRAY(SELECT coalesce(a.attname, 'expr') FROM pg_catalog.unnest(x.indkey::pg_catalog.int2[]) WITH ORDINALITY u(n, o)
				LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = x.indrelid AND a.attnum = u.n ORDER BY u.o), ',')
		FROM pg_catalog.pg_index x JOIN pg_catalog.pg_class i ON i.oid = x.indexrelid JOIN pg_catalog.pg_class t ON t.oid = x.indrelid
		WHERE t.relnamespace = 'public'::pg_catalog.regnamespace
		UNION ALL
		SELECT 'column ' || c.relname || '.' || a.attname || ' ' || pg_catalog.format_type(a.atttypid, a.atttypmod)
			|| ' notnull=' || a.attnotnull || ' local=' || a.attislocal || ' inh=' || a.attinhcount
		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND c.relkind IN ('r', 'p', 'f') AND a.attnum > 0 AND NOT a.attisdropped
		) s(line) ORDER BY line COLLATE "C"`)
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
		out = append(out, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// catalogTableConstraintState is tableConstraintState's reading of the
// catalog's schema public.
func catalogTableConstraintState(c *Catalog) []string {
	names := func(rel *Relation, attnums []int16) string {
		parts := make([]string, len(attnums))
		for i, attnum := range attnums {
			parts[i] = "expr"
			if ci := indexOfAttNum(rel, attnum); ci >= 0 {
				parts[i] = rel.Columns[ci].Name
			}
		}
		return strings.Join(parts, ",")
	}
	var out []string
	for _, rel := range c.GetSchema("public").Relations {
		if rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'f' {
			continue
		}
		for _, con := range c.consByRel[rel.OID] {
			line := fmt.Sprintf("constraint %s.%s %c local=%t inh=%d", rel.Name, con.Name, con.Type, con.ConIsLocal, con.ConInhCount)
			if con.Type == ConstraintCheck || con.Type == ConstraintNotNull {
				line += fmt.Sprintf(" noinherit=%t", con.ConNoInherit)
			}
			if parent := c.constraints[con.ConParentID]; parent != nil {
				line += fmt.Sprintf(" parent=%s.%s", c.relationByOID[parent.RelOID].Name, parent.Name)
			}
			if con.Type != ConstraintCheck {
				line += " columns=" + names(rel, con.Columns)
			}
			if con.Type == ConstraintFK {
				line += " references=" + c.relationByOID[con.FRelOID].Name
			}
			out = append(out, line)
		}
		for _, idx := range c.indexesByRel[rel.OID] {
			out = append(out, fmt.Sprintf("index %s.%s primary=%t unique=%t columns=%s", rel.Name, idx.Name, idx.IsPrimary, idx.IsUnique, names(rel, idx.Columns)))
		}
		for _, col := range rel.Columns {
			out = append(out, fmt.Sprintf("column %s.%s %s notnull=%t local=%t inh=%d", rel.Name, col.Name, c.formatType(col.TypeOID, col.TypeMod), col.NotNull, col.IsLocal, col.InhCount))
		}
	}
	slices.Sort(out)
	return out
}
