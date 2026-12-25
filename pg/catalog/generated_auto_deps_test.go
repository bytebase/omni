package catalog

import (
	"slices"
	"strings"
	"testing"

	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
)

// TestGeneratedColumnDependsOnColumns holds what a generated column's
// dependency on the columns its expression reads does, its own or one
// CREATE TABLE copied, as PostgreSQL 12.22, 14.20, 15.14 and 18.7 answer
// it. Before 15 the generated column depends automatically on them, so DROP
// COLUMN of one takes it along, unless something depends normally on it,
// and ALTER COLUMN TYPE finds the generated column itself: 42601 on a
// table, XX000 on a partitioned or foreign table. From 15 its expression
// depends normally on them (2BP01, 0A000).
func TestGeneratedColumnDependsOnColumns(t *testing.T) {
	const fdw = `CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w;`
	auto := answers{{PG12, "ok"}, {PG15, "2BP01"}}
	for _, tc := range []struct {
		name, setup, sql string
		want             answers
		table, columns   string // the columns the table keeps where the drop is taken
		check            func(*testing.T, *Catalog, Version)
	}{
		{"drop_column", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED);`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_two_generated", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED, h int GENERATED ALWAYS AS (b + 1) STORED);`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_added_generated", `CREATE TABLE t (a int, b int); ALTER TABLE t ADD COLUMN g text GENERATED ALWAYS AS (b::text) STORED;`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_generated_index", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE INDEX ti ON t (g);`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_generated_check", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED CHECK (g <> 'x'));`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_generated_view", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE INDEX tib ON t (b); CREATE VIEW v AS SELECT g FROM t;`,
			`ALTER TABLE t DROP COLUMN b`, answers{{PG12, "2BP01"}}, "", "", func(t *testing.T, c *Catalog, v Version) {
				if len(c.indexesByRel[c.schemaByName["public"].Relations["t"].OID]) != 1 {
					t.Errorf("on %d: the refused drop took the index on b", v)
				}
			}},
		{"drop_column_inherited", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE TABLE c () INHERITS (p);`,
			`ALTER TABLE p DROP COLUMN b`, auto, "c", "a", nil},
		{"drop_column_partitioned", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (a::text) STORED) PARTITION BY LIST (b); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1);`,
			`ALTER TABLE p DROP COLUMN a`, auto, "p1", "b", nil},
		{"drop_column_like", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE TABLE l (LIKE t INCLUDING GENERATED);`,
			`ALTER TABLE l DROP COLUMN b`, auto, "l", "a", nil},
		{"drop_column_foreign", fdw + `CREATE FOREIGN TABLE ft (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED) SERVER s;`,
			`ALTER FOREIGN TABLE ft DROP COLUMN b`, auto, "ft", "a", nil},
		{"drop_column_no_inherit", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c NO INHERIT p;`,
			`ALTER TABLE c DROP COLUMN b`, auto, "c", "a", nil},
		{"drop_column_detached", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (a::text) STORED) PARTITION BY LIST (b); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1); ALTER TABLE p DETACH PARTITION p1;`,
			`ALTER TABLE p1 DROP COLUMN a`, auto, "p1", "b", nil},
		{"drop_column_merged_parents", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE TABLE q (z int, b int); CREATE TABLE c (x int) INHERITS (q, p); ALTER TABLE c NO INHERIT p; ALTER TABLE c NO INHERIT q; ALTER TABLE c DROP COLUMN z;`,
			`ALTER TABLE c DROP COLUMN b`, auto, "c", "a,x", nil},
		// Read again on today's search path, the copy's text would call s.f,
		// which the copy does not call.
		{"copy_keeps_function", `CREATE SCHEMA s; CREATE FUNCTION public.f(int) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT $1::text'; CREATE TABLE public.t (a int, g text GENERATED ALWAYS AS (f(a)) STORED); CREATE FUNCTION s.f(int) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT $1::text'; SET search_path = s, public; CREATE TABLE public.l (LIKE public.t INCLUDING GENERATED);`,
			`DROP FUNCTION s.f(int)`, answers{{PG12, "ok"}}, "", "", nil},
		{"alter_type_like", `CREATE TABLE t (a int, g text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE l (LIKE t INCLUDING GENERATED);`,
			`ALTER TABLE l ALTER COLUMN a TYPE bigint`, answers{{PG12, "42601"}, {PG15, "0A000"}}, "", "", nil},
		{"alter_type", `CREATE TABLE t (a int, g text GENERATED ALWAYS AS (a::text) STORED);`,
			`ALTER TABLE t ALTER COLUMN a TYPE bigint`, answers{{PG12, "42601"}, {PG15, "0A000"}}, "", "", nil},
		{"alter_type_inherited", `CREATE TABLE p (a int, g text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE c () INHERITS (p);`,
			`ALTER TABLE p ALTER COLUMN a TYPE bigint`, answers{{PG12, "42601"}, {PG15, "0A000"}}, "", "", nil},
		{"alter_type_partitioned", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (a::text) STORED) PARTITION BY LIST (b); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1);`,
			`ALTER TABLE p ALTER COLUMN a TYPE bigint`, answers{{PG12, "XX000"}, {PG15, "0A000"}}, "", "", nil},
		{"alter_type_foreign", fdw + `CREATE FOREIGN TABLE ft (a int, g text GENERATED ALWAYS AS (a::text) STORED) SERVER s;`,
			`ALTER FOREIGN TABLE ft ALTER COLUMN a TYPE bigint`, answers{{PG12, "XX000"}, {PG15, "0A000"}}, "", "", nil},
	} {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, tc.setup)
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if tc.check != nil {
				tc.check(t, c, v)
			}
			if got != "ok" || tc.table == "" {
				continue
			}
			var names []string
			for _, col := range c.schemaByName["public"].Relations[tc.table].Columns {
				names = append(names, col.Name)
			}
			if got := strings.Join(names, ","); got != tc.columns {
				t.Errorf("%s on %d: %s keeps %s, want %s", tc.name, v, tc.table, got, tc.columns)
			}
		}
	}
}

// generationObjects are the objects TestGeneratedColumnDependsOnObjects's
// generated columns use.
const generationObjects = `CREATE SCHEMA x;
CREATE FUNCTION f(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1';
CREATE DOMAIN d AS int;
CREATE TYPE ct AS (x int, y int);
CREATE FUNCTION fop(int, int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1 + $2';
CREATE OPERATOR ## (LEFTARG = int, RIGHTARG = int, FUNCTION = fop);
CREATE COLLATION c1 FROM "C";
CREATE TEXT SEARCH CONFIGURATION tsc (COPY = english);`

// generationState is what TestGeneratedColumnDependsOnObjects compares
// after a drop: the columns of each relation in public (its tables, views,
// indexes and composite types) and its constraints, as
// "cols=<relation>.<column>,... cons=<name>,...", "-" for none.
func generationState(c *Catalog) string {
	s := c.schemaByName["public"]
	var cols []string
	for _, rel := range s.Relations {
		for _, col := range rel.Columns {
			cols = append(cols, rel.Name+"."+col.Name)
		}
		for _, idx := range c.indexesByRel[rel.OID] {
			for _, a := range idx.Columns {
				for _, col := range rel.Columns {
					if col.AttNum == a {
						cols = append(cols, idx.Name+"."+col.Name)
					}
				}
			}
		}
	}
	var cons []string
	for _, con := range c.constraints {
		if con.Namespace == s.OID && con.Type != ConstraintNotNull {
			cons = append(cons, con.Name)
		}
	}
	list := func(xs []string) string {
		if len(xs) == 0 {
			return "-"
		}
		slices.Sort(xs)
		return strings.Join(xs, ",")
	}
	return "cols=" + list(cols) + " cons=" + list(cons)
}

// TestGeneratedColumnDependsOnObjects holds what a generated column's
// dependency on the objects its expression uses does, its own or one
// CREATE TABLE copied from a parent, a partitioned table or a LIKE source,
// as PostgreSQL 12.22, 14.25, 15.20 and 18.7 answer it, with the columns
// and constraints each drop leaves as PostgreSQL leaves them. Before 15 the
// column depends automatically on the functions, operators, types,
// collations and text search configurations the expression uses, and on
// the relations whose row type it names, so a drop of one (DROP of the
// object, of its extension, of what its role owns, or a cascade) takes the
// column along, with its indexes and constraints, unless something depends
// normally on it: a view, a trigger's or a policy's column, a foreign key
// referencing it. From 15 the expression
// depends normally on them (2BP01). A column whose type or collation the
// expression names too is taken along, though the column depends on them
// normally as well.
func TestGeneratedColumnDependsOnObjects(t *testing.T) {
	auto := answers{{PG12, "ok"}, {PG15, "2BP01"}}
	for _, tc := range []struct {
		name, setup, sql string
		want             answers
		state            string // generationState wherever the drop is taken
	}{
		{"drop_fn", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_fn_cascade", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED);`,
			`DROP FUNCTION f(int) CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_fn_index", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE INDEX ti ON t (g); CREATE INDEX ta ON t (a);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a,ta.a cons=-"},
		{"drop_fn_view", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE INDEX ti ON t (g); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_fn_view_cascade", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP FUNCTION f(int) CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_fn_index_named", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE INDEX ti ON t (g); CREATE VIEW v AS SELECT 'ti'::regclass AS r;`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_fn_view_whole_row", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE VIEW v AS SELECT t FROM t;`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a,v.t cons=-"},
		{"drop_fn_check", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED CHECK (g > 0));`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_fn_check_two_cols", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED, CONSTRAINT ck CHECK (g > a));`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_fn_stats", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE STATISTICS st ON a, g FROM t;`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_fn_trigger_of", `CREATE FUNCTION x.tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END'; CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TRIGGER tg AFTER UPDATE OF g ON t FOR EACH ROW EXECUTE FUNCTION x.tf();`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_fn_policy", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE POLICY p ON t USING (g > 0);`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_fn_index_expr_too", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE INDEX ti ON t (f(a));`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_fn_default_too", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED, b int DEFAULT f(1));`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_fn_two_tables", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE u (a int, b int, h int GENERATED ALWAYS AS (f(b) + a) STORED);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a,u.a,u.b cons=-"},
		{"drop_fn_inherit", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE c () INHERITS (t); CREATE INDEX ci ON c (g);`,
			`DROP FUNCTION f(int)`, auto, "cols=c.a,ct.x,ct.y,t.a cons=-"},
		{"drop_fn_inherit_view_child", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE c () INHERITS (t); CREATE VIEW v AS SELECT g FROM c;`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_fn_inherit_view_parent_cascade", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE c () INHERITS (t); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP FUNCTION f(int) CASCADE`, answers{{PG12, "ok"}}, "cols=c.a,ct.x,ct.y,t.a cons=-"},
		{"drop_fn_inherit_attached", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE c (a int, g int GENERATED ALWAYS AS (f(a)) STORED); ALTER TABLE c INHERIT t;`,
			`DROP FUNCTION f(int)`, auto, "cols=c.a,ct.x,ct.y,t.a cons=-"},
		{"drop_fn_partition", `CREATE TABLE p (a int, g int GENERATED ALWAYS AS (f(a)) STORED) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE TABLE p2 (a int, g int GENERATED ALWAYS AS (f(a)) STORED); ALTER TABLE p ATTACH PARTITION p2 FOR VALUES FROM (10) TO (20); CREATE INDEX pi ON p (g);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,p.a,p1.a,p2.a cons=-"},
		{"drop_fn_partition_sub", `CREATE TABLE p (a int, b int, g int GENERATED ALWAYS AS (f(a)) STORED) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10) PARTITION BY LIST (b); CREATE TABLE p11 PARTITION OF p1 FOR VALUES IN (1);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,p.a,p.b,p1.a,p1.b,p11.a,p11.b cons=-"},
		{"drop_fn_like", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE l (LIKE t INCLUDING GENERATED);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,l.a,t.a cons=-"},
		{"drop_fn_like_only", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE l (LIKE t INCLUDING GENERATED); DROP TABLE t;`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,l.a cons=-"},
		{"drop_fn_add_column", `CREATE TABLE t (a int); ALTER TABLE t ADD COLUMN g int GENERATED ALWAYS AS (f(a)) STORED;`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_domain", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (a::d + 1) STORED);`,
			`DROP DOMAIN d`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_type_domain", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (a::d + 1) STORED);`,
			`DROP TYPE d`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_type_composite", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a, a)::ct).x) STORED);`,
			`DROP TYPE ct`, auto, "cols=t.a cons=-"},
		{"drop_operator", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (a ## 1) STORED);`,
			`DROP OPERATOR ## (int, int)`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_operator_fn", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (a ## 1) STORED);`,
			`DROP FUNCTION fop(int, int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_operator_fn_cascade", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (a ## 1) STORED);`,
			`DROP FUNCTION fop(int, int) CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_collation", `CREATE TABLE t (b text, g text GENERATED ALWAYS AS (b COLLATE c1) STORED);`,
			`DROP COLLATION c1`, auto, "cols=ct.x,ct.y,t.b cons=-"},
		{"drop_collation_cmp", `CREATE TABLE t (b text, g bool GENERATED ALWAYS AS (b < 'x' COLLATE c1) STORED);`,
			`DROP COLLATION c1`, auto, "cols=ct.x,ct.y,t.b cons=-"},
		{"drop_ts_config", `CREATE TABLE t (b text, g tsvector GENERATED ALWAYS AS (to_tsvector('tsc'::regconfig, b)) STORED);`,
			`DROP TEXT SEARCH CONFIGURATION tsc`, auto, "cols=ct.x,ct.y,t.b cons=-"},
		{"drop_schema_cascade", `CREATE SCHEMA s; CREATE FUNCTION s.sf(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1'; CREATE TABLE t (a int, g int GENERATED ALWAYS AS (s.sf(a)) STORED);`,
			`DROP SCHEMA s CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_owned", `CREATE ROLE r; CREATE FUNCTION rf(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1'; ALTER FUNCTION rf(int) OWNER TO r; CREATE TABLE t (a int, g int GENERATED ALWAYS AS (rf(a)) STORED);`,
			`DROP OWNED BY r`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_extension", `CREATE EXTENSION hstore; CREATE TABLE t (a int, g text GENERATED ALWAYS AS (hstore('k', a::text)::text) STORED);`,
			`DROP EXTENSION hstore`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_fn_two_gen_cols", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED, h int GENERATED ALWAYS AS (f(a) + 1) STORED, k int GENERATED ALWAYS AS (a + 1) STORED);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a,t.k cons=-"},
		{"drop_fn_foreign", `CREATE FOREIGN DATA WRAPPER w; CREATE SERVER sv FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int, g int GENERATED ALWAYS AS (f(a)) STORED) SERVER sv;`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,ft.a cons=-"},
		{"drop_fn_fk", `CREATE TABLE r (g int PRIMARY KEY); CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED REFERENCES r);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,r.g,r_pkey.g,t.a cons=r_pkey"},
		{"drop_fn_unique", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED UNIQUE);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_fn_unique_fk_ref", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED UNIQUE); CREATE TABLE r (z int REFERENCES t (g));`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"own_type_domain", `CREATE TABLE t (a int, g d GENERATED ALWAYS AS (a::d) STORED);`,
			`DROP DOMAIN d`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"own_type_domain_other", `CREATE TABLE t (a int, g d GENERATED ALWAYS AS (a) STORED);`,
			`DROP DOMAIN d`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"own_collation", `CREATE TABLE t (b text, g text COLLATE c1 GENERATED ALWAYS AS (b COLLATE c1) STORED);`,
			`DROP COLLATION c1`, auto, "cols=ct.x,ct.y,t.b cons=-"},
		{"own_collation_other", `CREATE TABLE t (b text, g text COLLATE c1 GENERATED ALWAYS AS (b) STORED);`,
			`DROP COLLATION c1`, answers{{PG12, "2BP01"}}, ""},
		{"cascade_view_ext_member", `CREATE EXTENSION hstore; CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE VIEW v AS SELECT g FROM t; ALTER EXTENSION hstore ADD VIEW v;`,
			`DROP FUNCTION f(int) CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_extension_view", `CREATE EXTENSION hstore; CREATE TABLE t (a int, g text GENERATED ALWAYS AS (hstore('k', a::text)::text) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP EXTENSION hstore`, answers{{PG12, "2BP01"}}, ""},
		{"drop_extension_view_cascade", `CREATE EXTENSION hstore; CREATE TABLE t (a int, g text GENERATED ALWAYS AS (hstore('k', a::text)::text) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP EXTENSION hstore CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_owned_view", `CREATE ROLE r; CREATE FUNCTION rf(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1'; ALTER FUNCTION rf(int) OWNER TO r; CREATE TABLE t (a int, g int GENERATED ALWAYS AS (rf(a)) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP OWNED BY r`, answers{{PG12, "2BP01"}}, ""},
		{"drop_owned_view_cascade", `CREATE ROLE r; CREATE FUNCTION rf(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1'; ALTER FUNCTION rf(int) OWNER TO r; CREATE TABLE t (a int, g int GENERATED ALWAYS AS (rf(a)) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP OWNED BY r CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.a cons=-"},
		{"no_inherit", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE c () INHERITS (t); ALTER TABLE c NO INHERIT t;`,
			`DROP FUNCTION f(int)`, auto, "cols=c.a,ct.x,ct.y,t.a cons=-"},
		{"detached", `CREATE TABLE p (a int, g int GENERATED ALWAYS AS (f(a)) STORED) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); ALTER TABLE p DETACH PARTITION p1;`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,p.a,p1.a cons=-"},
		{"detached_view_on_parent", `CREATE TABLE p (a int, g int GENERATED ALWAYS AS (f(a)) STORED) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); ALTER TABLE p DETACH PARTITION p1; CREATE VIEW v AS SELECT g FROM p;`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"add_column_inherited", `CREATE TABLE t (a int); CREATE TABLE c () INHERITS (t); ALTER TABLE t ADD COLUMN g int GENERATED ALWAYS AS (f(a)) STORED; ALTER TABLE c NO INHERIT t;`,
			`DROP FUNCTION f(int)`, auto, "cols=c.a,ct.x,ct.y,t.a cons=-"},
		{"two_parents", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE t2 (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE c () INHERITS (t, t2);`,
			`DROP FUNCTION f(int)`, auto, "cols=c.a,ct.x,ct.y,t.a,t2.a cons=-"},
		{"like_view", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE l (LIKE t INCLUDING GENERATED); CREATE VIEW v AS SELECT g FROM l;`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_fn_in_two_stmt_objects", `CREATE FUNCTION f2(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1'; CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a) + f2(a)) STORED);`,
			`DROP FUNCTION f(int), f2(int)`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_fn_and_view", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"partition_view_on_partition", `CREATE TABLE p (a int, g int GENERATED ALWAYS AS (f(a)) STORED) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE VIEW v AS SELECT g FROM p1;`,
			`DROP FUNCTION f(int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_type_cascade_view", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (a::d + 1) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP TYPE d CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.a cons=-"},
		{"drop_type_view", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (a::d + 1) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP TYPE d`, answers{{PG12, "2BP01"}}, ""},
		{"drop_operator_view", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (a ## 1) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP OPERATOR ## (int, int)`, answers{{PG12, "2BP01"}}, ""},
		{"drop_collation_view", `CREATE TABLE t (b text, g text GENERATED ALWAYS AS (b COLLATE c1) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP COLLATION c1`, answers{{PG12, "2BP01"}}, ""},
		{"drop_collation_cascade_view", `CREATE TABLE t (b text, g text GENERATED ALWAYS AS (b COLLATE c1) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP COLLATION c1 CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.b cons=-"},
		{"drop_ts_view", `CREATE TABLE t (b text, g tsvector GENERATED ALWAYS AS (to_tsvector('tsc'::regconfig, b)) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP TEXT SEARCH CONFIGURATION tsc`, answers{{PG12, "2BP01"}}, ""},
		{"drop_type_composite_index", `CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a, a)::ct).x) STORED); CREATE INDEX ti ON t (g);`,
			`DROP TYPE ct`, auto, "cols=t.a cons=-"},
		{"drop_enum_const", `CREATE TYPE e AS ENUM ('x', 'y'); CREATE TABLE t (a int, g bool GENERATED ALWAYS AS ('x'::e < 'y'::e AND a > 0) STORED);`,
			`DROP TYPE e`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"row_type", `CREATE TABLE rt (x int); CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rt).x) STORED);`,
			`DROP TABLE rt`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"row_type_view", `CREATE TABLE rt (x int); CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rt).x) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP TABLE rt`, answers{{PG12, "2BP01"}}, ""},
		{"row_type_view_cascade", `CREATE TABLE rt (x int); CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rt).x) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP TABLE rt CASCADE`, answers{{PG12, "ok"}}, "cols=ct.x,ct.y,t.a cons=-"},
		{"own_row_type", `CREATE TABLE rt (x int); CREATE TABLE t (a int, g rt GENERATED ALWAYS AS (ROW(a)::rt) STORED);`,
			`DROP TABLE rt`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"regclass_view", `CREATE TABLE rt (x int); CREATE TABLE t (a int, g int GENERATED ALWAYS AS (('rt'::regclass)::oid::int + a) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP TABLE rt`, answers{{PG12, "2BP01"}}, ""},
		{"view_row_type", `CREATE VIEW rv AS SELECT 1 AS x; CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rv).x) STORED);`,
			`DROP VIEW rv`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"view_row_type_view", `CREATE VIEW rv AS SELECT 1 AS x; CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rv).x) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP VIEW rv`, answers{{PG12, "2BP01"}}, ""},
		{"row_type_both_dropped", `CREATE TABLE rt (x int); CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rt).x) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP TABLE rt, t`, answers{{PG12, "2BP01"}}, ""},
		{"owned_row_type_view", `CREATE ROLE r2; CREATE TABLE rt (x int); ALTER TABLE rt OWNER TO r2; CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rt).x) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP OWNED BY r2`, answers{{PG12, "2BP01"}}, ""},
		{"owned_row_type", `CREATE ROLE r3; CREATE TABLE rt (x int); ALTER TABLE rt OWNER TO r3; CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rt).x) STORED);`,
			`DROP OWNED BY r3`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"ext_row_type_view", `CREATE EXTENSION hstore; CREATE TABLE rt (x int); ALTER EXTENSION hstore ADD TABLE rt; CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rt).x) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP EXTENSION hstore`, answers{{PG12, "2BP01"}}, ""},
		{"ext_row_type", `CREATE EXTENSION hstore; CREATE TABLE rt (x int); ALTER EXTENSION hstore ADD TABLE rt; CREATE TABLE t (a int, g int GENERATED ALWAYS AS ((ROW(a)::rt).x) STORED);`,
			`DROP EXTENSION hstore`, auto, "cols=ct.x,ct.y,t.a cons=-"},
		{"seq_regclass_view", `CREATE SEQUENCE sq; CREATE TABLE t (a int, g int GENERATED ALWAYS AS (('sq'::regclass)::oid::int + a) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP SEQUENCE sq`, answers{{PG12, "2BP01"}}, ""},
		{"index_regclass_view", `CREATE TABLE u (z int); CREATE INDEX ui ON u (z); CREATE TABLE t (a int, g int GENERATED ALWAYS AS (('ui'::regclass)::oid::int + a) STORED); CREATE VIEW v AS SELECT g FROM t;`,
			`DROP INDEX ui`, answers{{PG12, "2BP01"}}, ""},
	} {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, generationObjects)
			execSQL(t, c, tc.setup)
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if got != "ok" {
				continue
			}
			if state := generationState(c); state != tc.state {
				t.Errorf("%s on %d: leaves %s, want %s", tc.name, v, state, tc.state)
			}
			if tc.name == "cascade_view_ext_member" && c.extByName["hstore"] != nil {
				t.Errorf("%s on %d: keeps extension hstore, which PostgreSQL drops", tc.name, v)
			}
		}
	}
}

// TestGeneratedColumnUnderPlainParent holds a drop that takes a generated
// column a child or partition gives under a plain parent column, which
// PostgreSQL 12 to 15 allow, as 12.22, 14.25 and 15.20 answer it: the
// child's column depends on the object itself, and goes, inherited or not,
// though its parent's stays. From 16 such a child is refused.
func TestGeneratedColumnUnderPlainParent(t *testing.T) {
	const plain = `CREATE TABLE p (a int, g int); `
	auto := answers{{PG12, "ok"}, {PG15, "2BP01"}}
	for _, tc := range []struct {
		name, setup, sql string
		want             answers
		state            string
	}{
		{"inherit", plain + `CREATE TABLE c (a int, g int GENERATED ALWAYS AS (f(a)) STORED); ALTER TABLE c INHERIT p;`,
			`DROP FUNCTION f(int)`, auto, "cols=c.a,ct.x,ct.y,p.a,p.g cons=-"},
		{"inherits", plain + `CREATE TABLE c (a int, g int GENERATED ALWAYS AS (f(a)) STORED) INHERITS (p);`,
			`DROP FUNCTION f(int)`, auto, "cols=c.a,ct.x,ct.y,p.a,p.g cons=-"},
		{"inherits_cascade", plain + `CREATE TABLE c (a int, g int GENERATED ALWAYS AS (f(a)) STORED) INHERITS (p);`,
			`DROP FUNCTION f(int) CASCADE`, answers{{PG12, "ok"}}, "cols=c.a,ct.x,ct.y,p.a,p.g cons=-"},
		{"inherits_parent_view", plain + `CREATE TABLE c (a int, g int GENERATED ALWAYS AS (f(a)) STORED) INHERITS (p); CREATE VIEW v AS SELECT g FROM p;`,
			`DROP FUNCTION f(int)`, auto, "cols=c.a,ct.x,ct.y,p.a,p.g,v.g cons=-"},
		{"partition", `CREATE TABLE p (a int, g int) PARTITION BY RANGE (a); CREATE TABLE p1 (a int, g int GENERATED ALWAYS AS (f(a)) STORED); ALTER TABLE p ATTACH PARTITION p1 FOR VALUES FROM (0) TO (10);`,
			`DROP FUNCTION f(int)`, auto, "cols=ct.x,ct.y,p.a,p.g,p1.a cons=-"},
	} {
		for v := PG12; v <= PG15; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, generationObjects)
			execSQL(t, c, tc.setup)
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if state := generationState(c); got == "ok" && state != tc.state {
				t.Errorf("%s on %d: leaves %s, want %s", tc.name, v, state, tc.state)
			}
		}
	}
}

// TestGeneratedColumnReadBySQLBody holds DROP FUNCTION of what a generated
// column's expression calls where a routine's SQL-standard body (14) reads
// the column, as PostgreSQL 14.25, 15.20 and 18.7 answer it: before 15 the
// drop takes the column, and the body refuses it (2BP01) unless the
// statement drops the routine too.
func TestGeneratedColumnReadBySQLBody(t *testing.T) {
	const setup = `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE FUNCTION readg() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT g FROM t; END;`
	for _, tc := range []struct {
		name, sql string
		want      answers
	}{
		{"with_reader", `DROP FUNCTION f(int), readg()`, answers{{PG14, "ok"}, {PG15, "2BP01"}}},
		{"without_reader", `DROP FUNCTION f(int)`, answers{{PG14, "2BP01"}}},
	} {
		for v := PG14; v <= PG18; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, generationObjects)
			execSQL(t, c, setup)
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if state := generationState(c); got == "ok" && state != "cols=ct.x,ct.y,t.a cons=-" {
				t.Errorf("%s on %d: leaves %s", tc.name, v, state)
			}
		}
	}
}

// TestGeneratedColumnNamesRelation holds a drop of a relation, sequence or
// index a generated column's expression names by a regclass constant, as
// PostgreSQL 12.22, 14.25, 15.20 and 18.7 answer it. Before 15 the column
// depends on it automatically and goes with it, unless something depends
// normally on the column (2BP01); from 15 the expression depends on it
// normally (2BP01). The catalog records it normally on every release
// (recordGenerationDeps), so before 15 it refuses what PostgreSQL takes.
// And it does not check what depends on the index a constraint drop takes,
// or on a table's indexes and sequences when the table goes, so it takes
// those drops and keeps the column. omni records each difference, which
// fails once it closes.
func TestGeneratedColumnNamesRelation(t *testing.T) {
	const view = ` CREATE VIEW v AS SELECT g FROM t;`
	const rt = `CREATE TABLE rt (x int); CREATE TABLE t (a int, g int GENERATED ALWAYS AS (('rt'::regclass)::oid::int + a) STORED);`
	const sq = `CREATE SEQUENCE sq; CREATE TABLE t (a int, g int GENERATED ALWAYS AS (('sq'::regclass)::oid::int + a) STORED);`
	const ui = `CREATE TABLE u (z int); CREATE INDEX ui ON u (z); CREATE TABLE t (a int, g int GENERATED ALWAYS AS (('ui'::regclass)::oid::int + a) STORED);`
	const uq = `CREATE TABLE u (z int CONSTRAINT uq UNIQUE); CREATE TABLE t (a int, g int GENERATED ALWAYS AS (('uq'::regclass)::oid::int + a) STORED);`
	const serial = `CREATE TABLE u (z serial); CREATE TABLE t (a int, g int GENERATED ALWAYS AS (('u_z_seq'::regclass)::oid::int + a) STORED);`
	const identity = `CREATE TABLE u (z int GENERATED ALWAYS AS IDENTITY); CREATE TABLE t (a int, g int GENERATED ALWAYS AS (('u_z_seq'::regclass)::oid::int + a) STORED);`
	// u.h names the index of t.g, which DROP FUNCTION takes along.
	const indexed = `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE INDEX ti ON t (g); CREATE TABLE u (b int, h int GENERATED ALWAYS AS (('ti'::regclass)::oid::int) STORED);`
	auto := answers{{PG12, "ok"}, {PG15, "2BP01"}}
	refused := answers{{PG12, "2BP01"}}
	before15 := answers{{PG12, "2BP01"}, {PG15, ""}} // refuses what 12 to 14 take
	from15 := answers{{PG12, ""}, {PG15, "ok"}}      // takes what 15 refuses
	taken := answers{{PG12, "ok"}}                   // takes what every release refuses
	for _, tc := range []struct {
		name, setup, sql string
		want, omni       answers // omni: the catalog's answer where it differs
	}{
		{"table", rt, `DROP TABLE rt`, auto, before15},
		{"table_view", rt + view, `DROP TABLE rt`, refused, nil},
		{"sequence", sq, `DROP SEQUENCE sq`, auto, before15},
		{"sequence_view", sq + view, `DROP SEQUENCE sq`, refused, nil},
		{"index", ui, `DROP INDEX ui`, auto, before15},
		{"index_view", ui + view, `DROP INDEX ui`, refused, nil},
		{"constraint_index", uq, `ALTER TABLE u DROP CONSTRAINT uq`, auto, from15},
		{"constraint_index_view", uq + view, `ALTER TABLE u DROP CONSTRAINT uq`, refused, taken},
		{"table_index", ui, `DROP TABLE u`, auto, from15},
		{"table_index_view", ui + view, `DROP TABLE u`, refused, taken},
		{"table_serial", serial, `DROP TABLE u`, auto, from15},
		{"table_serial_view", serial + view, `DROP TABLE u`, refused, taken},
		{"table_identity_view", identity + view, `DROP TABLE u`, refused, taken},
		{"index_of_taken_column", indexed, `DROP FUNCTION f(int)`, auto, before15},
		{"index_of_taken_column_view", indexed + ` CREATE VIEW v AS SELECT h FROM u;`, `DROP FUNCTION f(int)`, refused, nil},
	} {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, generationObjects)
			execSQL(t, c, tc.setup)
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			want := tc.want.at(v)
			if o := tc.omni.at(v); o != "" {
				want = o
			}
			if got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
			}
		}
	}
}

// TestGeneratedColumnDropChanges holds the catalog rows a drop that takes a
// generated column along removes, as the DDL corpus reads them
// (changeReadout), to the rows PostgreSQL 12.22 and 18.7 remove: the
// column, its expression and their dependencies, and an index on it.
func TestGeneratedColumnDropChanges(t *testing.T) {
	for _, tc := range []struct {
		name    string
		version Version
		setup   string
		sql     string
		changes []string
	}{
		{"drop_fn", PG12, `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED);`, `DROP FUNCTION f(int)`, []string{
			"- pg_attrdef  default value for public.t.g",
			"- pg_attribute  table public.t column g",
			"- pg_depend  default value for public.t.g → table column public.t.g (a)",
			"- pg_depend  function public.f(integer) → schema public (n)",
			"- pg_depend  table column public.t.g → function public.f(integer) (a)",
			"- pg_depend  table column public.t.g → table column public.t.a (a)",
			"- pg_proc  function public.f(integer)",
		}},
		{"drop_fn_index", PG12, `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE INDEX ti ON t (g); CREATE INDEX ta ON t (a);`, `DROP FUNCTION f(int)`, []string{
			"- pg_attrdef  default value for public.t.g",
			"- pg_attribute  index public.ti column g",
			"- pg_attribute  table public.t column g",
			"- pg_class  index public.ti",
			"- pg_depend  default value for public.t.g → table column public.t.g (a)",
			"- pg_depend  function public.f(integer) → schema public (n)",
			"- pg_depend  index public.ti → table column public.t.g (a)",
			"- pg_depend  table column public.t.g → function public.f(integer) (a)",
			"- pg_depend  table column public.t.g → table column public.t.a (a)",
			"- pg_index  index public.ti",
			"- pg_proc  function public.f(integer)",
		}},
		{"drop_fn_like", PG12, `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED); CREATE TABLE l (LIKE t INCLUDING GENERATED);`, `DROP FUNCTION f(int)`, []string{
			"- pg_attrdef  default value for public.l.g",
			"- pg_attrdef  default value for public.t.g",
			"- pg_attribute  table public.l column g",
			"- pg_attribute  table public.t column g",
			"- pg_depend  default value for public.l.g → table column public.l.g (a)",
			"- pg_depend  default value for public.t.g → table column public.t.g (a)",
			"- pg_depend  function public.f(integer) → schema public (n)",
			"- pg_depend  table column public.l.g → function public.f(integer) (a)",
			"- pg_depend  table column public.l.g → table column public.l.a (a)",
			"- pg_depend  table column public.t.g → function public.f(integer) (a)",
			"- pg_depend  table column public.t.g → table column public.t.a (a)",
			"- pg_proc  function public.f(integer)",
		}},
		{"own_type_domain", PG12, `CREATE TABLE t (a int, g d GENERATED ALWAYS AS (a::d) STORED);`, `DROP DOMAIN d`, []string{
			"- pg_attrdef  default value for public.t.g",
			"- pg_attribute  table public.t column g",
			"- pg_depend  default value for public.t.g → table column public.t.g (a)",
			"- pg_depend  table column public.t.g → table column public.t.a (a)",
			"- pg_depend  table column public.t.g → type public.d (a)",
			"- pg_depend  table column public.t.g → type public.d (n)",
			"- pg_depend  type public.d → schema public (n)",
			"- pg_depend  type public.d[] → type public.d (i)",
			"- pg_type  type public.d",
			"- pg_type  type public.d[]",
		}},
		{"drop_fn_cascade", PG18, `CREATE TABLE t (a int, g int GENERATED ALWAYS AS (f(a)) STORED);`, `DROP FUNCTION f(int) CASCADE`, []string{
			"- pg_attrdef  default value for public.t.g",
			"- pg_attribute  table public.t column g",
			"- pg_depend  default value for public.t.g → function public.f(integer) (n)",
			"- pg_depend  default value for public.t.g → table column public.t.a (n)",
			"- pg_depend  default value for public.t.g → table column public.t.g (i)",
			"- pg_depend  function public.f(integer) → schema public (n)",
			"- pg_proc  function public.f(integer)",
		}},
	} {
		c := NewWithVersion(tc.version)
		execSQL(t, c, generationObjects)
		execSQL(t, c, tc.setup)
		before := c.changeReadout()
		execSQL(t, c, tc.sql)
		lines, err := enginecorpus.Delta(before, c.changeReadout())
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, l := range lines {
			// Rows changed in place, which the DDL corpus does not compare,
			// are left out.
			if strings.HasPrefix(l, "+ ") || strings.HasPrefix(l, "- ") {
				got = append(got, strings.TrimRight(l, "\n"))
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, tc.changes) {
			t.Errorf("%s on %d: changes\n%s\nwant\n%s", tc.name, tc.version, strings.Join(got, "\n"), strings.Join(tc.changes, "\n"))
		}
	}
}
