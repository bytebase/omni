package catalog

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	pgparser "github.com/bytebase/omni/pg/parser"
)

// notNullStep is one statement and the SQLSTATE PostgreSQL 18.7 answers it
// with, "" when it takes it.
type notNullStep struct {
	sql, code string
}

// TestNotNullConstraintTree holds what PostgreSQL 18's not-null constraints
// are after each script: every statement's answer, and each constraint as
// pg_constraint holds it (table|name|column|connoinherit|conislocal|
// coninhcount|convalidated|attnotnull). Each script was run on
// postgres:18.7-alpine, which gave the answers and rows below.
func TestNotNullConstraintTree(t *testing.T) {
	for _, tc := range []struct {
		name  string
		steps []notNullStep
		want  []string
	}{
		{
			name: "create_merge",
			// CREATE TABLE merges a column's, a table's, a key's and a LIKE's not-null constraints into one per column (AddRelationNotNullConstraints).
			steps: []notNullStep{
				{"create table t1(a int, b int, not null a)", ""},
				{"create table t2(a int, constraint x not null a no inherit, not null b)", "42703"},
				{"create table t3(a int not null, constraint y not null a)", ""},
				{"create table t4(a int constraint z not null, constraint y not null a)", "42601"},
				{"create table t5(a int not null no inherit, not null a)", "42601"},
				{"create table t7(a int, not null a not valid)", ""},
				{"create table t10(a int primary key, not null a no inherit)", "42601"},
				{"create table t11(a int, constraint t11_a_not_null check (a > 0), not null a)", ""},
				{"create table t12(a int, not null b)", "42703"},
				{"create table tc(b int) inherits (t1)", ""},
				{"create table tc2(not null a) inherits (t1)", ""},
				{"create table tc3(a int, not null a no inherit) inherits (t1)", "42804"},
				{"create table tc5(a int not null) inherits (t1)", ""},
				{"create table l1(like t1)", ""},
				{"create table pt(a int not null, b int) partition by list (a)", ""},
				{"create table pt2 partition of pt (constraint ptb not null b no inherit) for values in (2)", ""},
				{"create table pt3 partition of pt (not null a no inherit) for values in (3)", "42804"},
			},
			want: []string{
				"l1|t1_a_not_null|a|f|t|0|t|t",
				"pt2|pt_a_not_null|a|f|f|1|t|t",
				"pt2|ptb|b|t|t|0|t|t",
				"pt|pt_a_not_null|a|f|t|0|t|t",
				"t11|t11_a_not_null1|a|f|t|0|t|t",
				"t1|t1_a_not_null|a|f|t|0|t|t",
				"t3|y|a|f|t|0|t|t",
				"t7|t7_a_not_null|a|f|t|0|t|t",
				"tc2|tc2_a_not_null|a|f|t|1|t|t",
				"tc5|tc5_a_not_null|a|f|t|1|t|t",
				"tc|t1_a_not_null|a|f|f|1|t|t",
			},
		},
		{
			name: "add_tree",
			// ALTER TABLE ADD NOT NULL merges with a column's constraint or makes one every child takes (ATAddCheckNNConstraint, AdjustNotNullInheritance).
			steps: []notNullStep{
				{"create table p(a int, b int, c int)", ""},
				{"create table ch(d int) inherits (p)", ""},
				{"create table gc() inherits (ch)", ""},
				{"alter table p add not null a", ""},
				{"alter table p add constraint pb not null b no inherit", ""},
				{"alter table only p add not null c", "42P16"},
				{"alter table p add constraint other not null a", "55000"},
				{"alter table p add constraint p_a_not_null not null a", ""},
				{"alter table p add not null b", "55000"},
				{"alter table ch add not null a no inherit", "55000"},
				{"alter table ch add constraint chd not null d not valid", ""},
				{"alter table p add not null zz", "42703"},
				{"create table q(a int, b int)", ""},
				{"create table qc(b int constraint qcb not null) inherits (q)", ""},
				{"alter table q add not null b", ""},
				{"create table t(a int)", ""},
				{"create table tc() inherits (t)", ""},
				{"alter table t add column x int not null no inherit", ""},
			},
			want: []string{
				"ch|chd|d|f|t|0|f|t",
				"ch|p_a_not_null|a|f|f|1|t|t",
				"gc|chd|d|f|f|1|f|t",
				"gc|p_a_not_null|a|f|f|1|t|t",
				"p|p_a_not_null|a|f|t|0|t|t",
				"p|pb|b|t|t|0|t|t",
				"qc|qcb|b|f|t|1|t|t",
				"q|q_b_not_null|b|f|t|0|t|t",
				"t|t_x_not_null|x|t|t|0|t|t",
			},
		},
		{
			name: "alter_inherit",
			// ALTER CONSTRAINT [NO] INHERIT reaches the direct children (ATExecAlterConstrInheritability).
			steps: []notNullStep{
				{"create table p(a int, b int)", ""},
				{"create table ch(e int) inherits (p)", ""},
				{"create table gc() inherits (ch)", ""},
				{"alter table p add constraint pa not null a", ""},
				{"alter table p add constraint pb not null b no inherit", ""},
				{"alter table p alter constraint pa no inherit", ""},
				{"alter table p alter constraint pb inherit", ""},
				{"alter table ch alter constraint pb no inherit", "55000"},
				{"alter table p alter constraint pa inherit", ""},
				{"alter table ch alter column a drop not null", "42P16"},
				{"create table x(a int not null)", ""},
				{"create table xc() inherits (x)", ""},
				{"alter table x alter constraint x_a_not_null no inherit", ""},
				{"alter table xc alter column a drop not null", ""},
				{"create table y(a int not null no inherit)", ""},
				{"create table yc(a int)", ""},
				{"alter table yc inherit y", ""},
				{"create table z(a int, b int)", ""},
				{"create table zc() inherits (z)", ""},
				{"alter table z add not null a no inherit", ""},
			},
			want: []string{
				"ch|pa|a|f|t|1|t|t",
				"ch|pb|b|f|f|1|t|t",
				"gc|pa|a|f|f|1|t|t",
				"gc|pb|b|f|f|1|t|t",
				"p|pa|a|f|t|0|t|t",
				"p|pb|b|f|t|0|t|t",
				"x|x_a_not_null|a|t|t|0|t|t",
				"y|y_a_not_null|a|t|t|0|t|t",
				"z|z_a_not_null|a|t|t|0|t|t",
			},
		},
		{
			name: "validate",
			// VALIDATE CONSTRAINT and SET NOT NULL validate a NOT VALID constraint, which a primary key refuses.
			steps: []notNullStep{
				{"create table y(a int, b int)", ""},
				{"create table yc() inherits (y)", ""},
				{"create table ygc() inherits (yc)", ""},
				{"alter table y add constraint ya not null a not valid", ""},
				{"alter table only y validate constraint ya", "42P16"},
				{"alter table y validate constraint ya", ""},
				{"alter table y add constraint yb not null b not valid", ""},
				{"alter table yc validate constraint yb", ""},
				{"alter table y alter column b set not null", ""},
				{"create table s(a int)", ""},
				{"alter table s add constraint sa not null a not valid", ""},
				{"alter table s add primary key (a)", "55000"},
				{"alter table s add not null a", "55000"},
				{"alter table s alter column a set not null", ""},
				{"alter table s add primary key (a)", ""},
			},
			want: []string{
				"s|sa|a|f|t|0|t|t",
				"yc|ya|a|f|f|1|t|t",
				"yc|yb|b|f|f|1|t|t",
				"ygc|ya|a|f|f|1|t|t",
				"ygc|yb|b|f|f|1|t|t",
				"y|ya|a|f|t|0|t|t",
				"y|yb|b|f|t|0|t|t",
			},
		},
		{
			name: "only_inherit_rolls_back",
			// ALTER CONSTRAINT ... INHERIT reaches the children under ONLY
			// too; a child's NO INHERIT constraint refuses it, and the
			// statement changes nothing.
			steps: []notNullStep{
				{"CREATE TABLE p (a int NOT NULL NO INHERIT)", ""},
				{"CREATE TABLE ch (a int NOT NULL NO INHERIT) INHERITS (p)", ""},
				{"ALTER TABLE ONLY p ALTER CONSTRAINT p_a_not_null INHERIT", "0A000"},
				{"CREATE TABLE g (b int)", ""},
				{"CREATE TABLE c1 () INHERITS (g)", ""},
				{"CREATE TABLE c2 (b int NOT NULL NO INHERIT) INHERITS (g)", ""},
				{"ALTER TABLE g ADD CONSTRAINT gb NOT NULL b NO INHERIT", ""},
				{"ALTER TABLE ONLY g ALTER CONSTRAINT gb INHERIT", "0A000"},
			},
			want: []string{
				"c2|c2_b_not_null|b|t|t|0|t|t",
				"ch|ch_a_not_null|a|t|t|0|t|t",
				"g|gb|b|t|t|0|t|t",
				"p|p_a_not_null|a|t|t|0|t|t",
			},
		},
		{
			name: "identity_refuses_not_valid",
			// ADD IDENTITY refuses a NOT VALID not-null constraint
			// (ATExecAddIdentity) and takes a validated one.
			steps: []notNullStep{
				{"create table t(a int)", ""},
				{"alter table t add constraint x not null a not valid", ""},
				{"alter table t alter column a add generated always as identity", "55000"},
				{"alter table t validate constraint x", ""},
				{"alter table t alter column a add generated always as identity", ""},
			},
			want: []string{"t|x|a|f|t|0|t|t"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewWithVersion(PG18)
			for _, step := range tc.steps {
				if got := notNullStepCode(t, c, step.sql); got != step.code {
					t.Errorf("%s: got %q, want %q", step.sql, got, step.code)
				}
			}
			if got := notNullRows(c); !slices.Equal(got, tc.want) {
				t.Errorf("not-null constraints:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// notNullStepCode runs sql and returns the SQLSTATE the catalog or the
// parser refuses it with, or "".
func notNullStepCode(t *testing.T, c *Catalog, sql string) string {
	t.Helper()
	results, err := c.Exec(sql, nil)
	var syntax *pgparser.ParseError
	if errors.As(err, &syntax) {
		if syntax.Code == "" {
			return CodeSyntaxError
		}
		return syntax.Code
	}
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	for _, r := range results {
		var refusal *Error
		if errors.As(r.Error, &refusal) {
			return refusal.Code
		}
		if r.Error != nil {
			t.Fatalf("%s: %v", sql, r.Error)
		}
	}
	return ""
}

// notNullRows writes each not-null constraint of the public schema's
// tables as the scripts' rows do, sorted.
func notNullRows(c *Catalog) []string {
	b := func(x bool) string {
		if x {
			return "t"
		}
		return "f"
	}
	var rows []string
	for _, rel := range c.schemaByName["public"].Relations {
		for _, con := range c.consByRel[rel.OID] {
			if con.Type != ConstraintNotNull {
				continue
			}
			col := rel.Columns[con.Columns[0]-1]
			rows = append(rows, fmt.Sprintf("%s|%s|%s|%s|%s|%d|%s|%s", rel.Name, con.Name, col.Name,
				b(con.ConNoInherit), b(con.ConIsLocal), con.ConInhCount, b(con.Validated), b(col.NotNull)))
		}
	}
	slices.Sort(rows)
	return rows
}

// TestNotNullConstraintVersions holds each PostgreSQL 18 form of the family
// to the answer PostgreSQL 17.12 and 18.7 give it, in one script per
// release: 17's grammar refuses them with 42601, except ALTER CONSTRAINT ...
// NO INHERIT, which its processCASbits refuses as a foreign key's (0A000),
// and 18 takes them, refusing a domain's NO INHERIT or second NOT NULL.
func TestNotNullConstraintVersions(t *testing.T) {
	steps := []struct {
		sql            string
		want17, want18 string
	}{
		{"CREATE TABLE p (a int, b int)", "", ""},
		{"CREATE TYPE ty AS (a int)", "", ""},
		{"CREATE TABLE x1 (a int, NOT NULL a)", CodeSyntaxError, ""},
		{"CREATE TABLE x2 (a int NOT NULL NO INHERIT)", CodeSyntaxError, ""},
		{"CREATE TABLE x3 OF ty (NOT NULL a)", CodeSyntaxError, ""},
		{"ALTER TABLE p ADD NOT NULL a", CodeSyntaxError, ""},
		{"ALTER TABLE p ADD CONSTRAINT pb NOT NULL b NO INHERIT", CodeSyntaxError, ""},
		{"ALTER TABLE p ADD COLUMN c int NOT NULL NO INHERIT", CodeSyntaxError, ""},
		{"ALTER TABLE p ALTER CONSTRAINT p_a_not_null INHERIT", CodeSyntaxError, ""},
		{"ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT", CodeFeatureNotSupported, ""},
		{"ALTER TABLE p ALTER CONSTRAINT p_a_not_null DEFERRABLE NO INHERIT", CodeFeatureNotSupported, CodeWrongObjectType},
		{"CREATE DOMAIN d1 AS int NOT NULL NO INHERIT", CodeSyntaxError, CodeInvalidObjectDefinition},
		{"CREATE DOMAIN d2 AS int NOT NULL NOT NULL", "", CodeInvalidObjectDefinition},
		{"CREATE FOREIGN DATA WRAPPER w", "", ""},
		{"CREATE SERVER sv FOREIGN DATA WRAPPER w", "", ""},
		{"CREATE FOREIGN TABLE f (a int, NOT NULL a) SERVER sv", CodeSyntaxError, ""},
		// PostgreSQL 17 takes a domain's NOT NULL NO INHERIT; 18's grammar
		// refuses it.
		{"CREATE DOMAIN d3 AS int", "", ""},
		{"ALTER DOMAIN d3 ADD NOT NULL NO INHERIT", "", CodeFeatureNotSupported},
	}
	for _, v := range []Version{PG17, PG18} {
		c := NewWithVersion(v)
		for _, step := range steps {
			want := step.want18
			if v == PG17 {
				want = step.want17
			}
			if got := notNullStepCode(t, c, step.sql); got != want {
				t.Errorf("PG%d %s: got %q, want %q", v, step.sql, got, want)
			}
		}
	}
	c := NewWithVersion(PG18)
	for _, step := range steps {
		notNullStepCode(t, c, step.sql)
	}
	want := []string{
		"f|f_a_not_null|a|f|t|0|t|t",
		"p|p_a_not_null|a|t|t|0|t|t",
		"p|p_c_not_null|c|t|t|0|t|t",
		"p|pb|b|t|t|0|t|t",
		"x1|x1_a_not_null|a|f|t|0|t|t",
		"x2|x2_a_not_null|a|t|t|0|t|t",
		"x3|x3_a_not_null|a|f|t|0|t|t",
	}
	if got := notNullRows(c); !slices.Equal(got, want) {
		t.Errorf("not-null constraints:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestNotNullMigration holds the DDL a PostgreSQL 18 catalog writes for a
// not-null constraint's NO INHERIT and validity: a column clause writes NO
// INHERIT, a NOT VALID constraint is added after its column exists, SET NOT
// NULL gives way to ADD CONSTRAINT for either, and a kept constraint changes
// in place with ALTER CONSTRAINT ... [NO] INHERIT or VALIDATE CONSTRAINT, or
// is dropped and added again to become NOT VALID, with its comment and its
// descendants' own constraints in the order PostgreSQL allows. Each migration was run on
// postgres:18.7-alpine after the source schema, and left its not-null
// constraints and columns as the target schema has them.
func TestNotNullMigration(t *testing.T) {
	for _, tc := range []struct {
		name, from, to string
		want, notWant  []string
	}{
		{
			name:    "create_table",
			to:      "CREATE TABLE t (a int, b int, CONSTRAINT tb NOT NULL b NO INHERIT); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a NOT VALID;",
			want:    []string{`"b" integer CONSTRAINT tb NOT NULL NO INHERIT`, "ALTER TABLE public.t ADD CONSTRAINT ta NOT NULL a NOT VALID"},
			notWant: []string{`"a" integer NOT NULL`},
		},
		{
			name: "add_column",
			from: "CREATE TABLE t (x int);",
			to:   "CREATE TABLE t (x int, a int, b int NOT NULL NO INHERIT); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a NOT VALID;",
			want: []string{"ADD COLUMN b integer NOT NULL NO INHERIT", "ADD COLUMN a integer;", "ALTER TABLE public.t ADD CONSTRAINT ta NOT NULL a NOT VALID"},
		},
		{
			name:    "set_not_null",
			from:    "CREATE TABLE t (a int, b int); CREATE TABLE c () INHERITS (t);",
			to:      "CREATE TABLE t (a int, b int); CREATE TABLE c () INHERITS (t); ALTER TABLE t ADD CONSTRAINT tb NOT NULL b NO INHERIT; ALTER TABLE t ADD CONSTRAINT ta NOT NULL a NOT VALID;",
			want:    []string{"ALTER TABLE public.t ADD CONSTRAINT tb NOT NULL b NO INHERIT", "ALTER TABLE public.t ADD CONSTRAINT ta NOT NULL a NOT VALID"},
			notWant: []string{"SET NOT NULL"},
		},
		{
			name: "no_inherit",
			from: "CREATE TABLE t (a int NOT NULL); CREATE TABLE c () INHERITS (t); CREATE TABLE gc () INHERITS (c);",
			to:   "CREATE TABLE t (a int NOT NULL NO INHERIT); CREATE TABLE c () INHERITS (t); CREATE TABLE gc () INHERITS (c);",
			want: []string{"ALTER TABLE public.t ALTER CONSTRAINT t_a_not_null NO INHERIT;\nALTER TABLE public.c ALTER COLUMN a DROP NOT NULL"},
		},
		{
			name:    "inherit",
			from:    "CREATE TABLE t (a int NOT NULL NO INHERIT); CREATE TABLE c () INHERITS (t);",
			to:      "CREATE TABLE t (a int NOT NULL); CREATE TABLE c () INHERITS (t);",
			want:    []string{"ALTER TABLE public.t ALTER CONSTRAINT t_a_not_null INHERIT"},
			notWant: []string{"SET NOT NULL"},
		},
		{
			name: "validate",
			from: "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a NOT VALID;",
			to:   "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a;",
			want: []string{"ALTER TABLE public.t VALIDATE CONSTRAINT ta"},
		},
		{
			name: "not_valid",
			from: "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a;",
			to:   "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a NOT VALID;",
			want: []string{"ALTER TABLE public.t DROP CONSTRAINT ta;\nALTER TABLE public.t ADD CONSTRAINT ta NOT NULL a NOT VALID"},
		},
		{
			name:    "parent_adds_not_valid",
			from:    "CREATE TABLE t (a int); CREATE TABLE c () INHERITS (t);",
			to:      "CREATE TABLE t (a int); CREATE TABLE c () INHERITS (t); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a NOT VALID;",
			want:    []string{"ALTER TABLE public.t ADD CONSTRAINT ta NOT NULL a NOT VALID"},
			notWant: []string{"public.c"},
		},
		{
			name: "not_valid_keeps_comment",
			from: "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a; COMMENT ON CONSTRAINT ta ON t IS 'keep me';",
			to:   "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a NOT VALID; COMMENT ON CONSTRAINT ta ON t IS 'keep me';",
			want: []string{"ALTER TABLE public.t ADD CONSTRAINT ta NOT NULL a NOT VALID;\nCOMMENT ON CONSTRAINT ta ON public.t IS 'keep me'"},
		},
		{
			name:    "child_validates_alone",
			from:    "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID;",
			to:      "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE ch VALIDATE CONSTRAINT nn;",
			want:    []string{"ALTER TABLE public.ch VALIDATE CONSTRAINT nn"},
			notWant: []string{"public.p "},
		},
		{
			name:    "parent_validates_children",
			from:    "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID;",
			to:      "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p VALIDATE CONSTRAINT nn;",
			want:    []string{"ALTER TABLE public.p VALIDATE CONSTRAINT nn"},
			notWant: []string{"public.ch", "public.gc"},
		},
		{
			// The ADD takes the name SET NOT NULL on t2 would have taken,
			// so PostgreSQL gives t2's the next one, as the target has it.
			name:    "replacement_takes_a_name",
			from:    "CREATE TABLE t1 (a int CONSTRAINT old NOT NULL); CREATE TABLE t2 (a int);",
			to:      "CREATE TABLE t1 (a int); ALTER TABLE t1 ADD CONSTRAINT t2_a_not_null NOT NULL a NOT VALID; CREATE TABLE t2 (a int NOT NULL);",
			want:    []string{"ALTER TABLE public.t1 ADD CONSTRAINT t2_a_not_null NOT NULL a NOT VALID;\nALTER TABLE public.t2 ALTER COLUMN a SET NOT NULL"},
			notWant: []string{"RENAME CONSTRAINT"},
		},
		{
			name:    "not_valid_renamed",
			from:    "CREATE TABLE t (a int CONSTRAINT old NOT NULL);",
			to:      "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT nn NOT NULL a NOT VALID; COMMENT ON CONSTRAINT nn ON t IS 'c';",
			want:    []string{"ALTER TABLE public.t DROP CONSTRAINT old;\nALTER TABLE public.t ADD CONSTRAINT nn NOT NULL a NOT VALID", `COMMENT ON CONSTRAINT "nn" ON "public"."t" IS 'c'`},
			notWant: []string{"RENAME CONSTRAINT"},
		},
		{
			name: "not_valid_serial",
			to:   "CREATE TABLE t (a serial); ALTER TABLE t ALTER COLUMN a DROP NOT NULL; ALTER TABLE t ADD CONSTRAINT nn NOT NULL a NOT VALID;",
			want: []string{`"a" serial`, "ALTER TABLE public.t ALTER COLUMN a DROP NOT NULL, ADD CONSTRAINT nn NOT NULL a NOT VALID"},
		},
		{
			// A child's own constraint that is also inherited is dropped
			// once the parent's is gone, and added before the parent's.
			name: "not_valid_local_child",
			from: "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ADD CONSTRAINT nn NOT NULL a; ALTER TABLE ch ADD CONSTRAINT nn NOT NULL a; ALTER TABLE p ADD CONSTRAINT nn NOT NULL a;",
			to:   "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); ALTER TABLE gc ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE ch ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID;",
			want: []string{"ALTER TABLE public.p DROP CONSTRAINT nn;\nALTER TABLE public.ch DROP CONSTRAINT nn;\nALTER TABLE public.gc DROP CONSTRAINT nn;\nALTER TABLE public.gc ADD CONSTRAINT nn NOT NULL a NOT VALID;\nALTER TABLE public.ch ADD CONSTRAINT nn NOT NULL a NOT VALID;\nALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID"},
		},
		{
			// The child, created after the parent's NOT VALID constraint, holds
			// it valid; the migration adds the parent's after the tables.
			name: "new_child_valid",
			to:   "CREATE TABLE p (a int); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; CREATE TABLE ch () INHERITS (p);",
			want: []string{"ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID;\nALTER TABLE public.ch VALIDATE CONSTRAINT nn"},
		},
		{
			name: "not_valid_child_stays_valid",
			from: "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p);",
			to:   "CREATE TABLE p (a int); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; CREATE TABLE ch () INHERITS (p);",
			want: []string{"ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID;\nALTER TABLE public.ch VALIDATE CONSTRAINT nn"},
		},
		{
			// p's NO INHERIT constraint's VALIDATE reaches no child, so ch
			// validates the one it inherits from q itself.
			name: "validate_no_inherit_parent",
			from: "CREATE TABLE p (a int); CREATE TABLE q (a int); CREATE TABLE ch () INHERITS (p, q); ALTER TABLE p ADD CONSTRAINT pn NOT NULL a NO INHERIT NOT VALID; ALTER TABLE q ADD CONSTRAINT qn NOT NULL a NOT VALID;",
			to:   "CREATE TABLE p (a int); CREATE TABLE q (a int); CREATE TABLE ch () INHERITS (p, q); ALTER TABLE p ADD CONSTRAINT pn NOT NULL a NO INHERIT; ALTER TABLE q ADD CONSTRAINT qn NOT NULL a NOT VALID; ALTER TABLE ch VALIDATE CONSTRAINT qn;",
			want: []string{"ALTER TABLE public.p VALIDATE CONSTRAINT pn", "ALTER TABLE public.ch VALIDATE CONSTRAINT qn"},
		},
		{
			name:    "no_inherit_serial_identity_key",
			to:      "CREATE TABLE t (a serial, b int GENERATED ALWAYS AS IDENTITY, c int PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT t_a_not_null NO INHERIT; ALTER TABLE t ALTER CONSTRAINT t_b_not_null NO INHERIT; ALTER TABLE t ALTER CONSTRAINT t_c_not_null NO INHERIT;",
			want:    []string{"ALTER TABLE public.t ALTER CONSTRAINT t_a_not_null NO INHERIT", "ALTER TABLE public.t ALTER CONSTRAINT t_b_not_null NO INHERIT", "ALTER TABLE public.t ALTER CONSTRAINT t_c_not_null NO INHERIT"},
			notWant: []string{"NOT NULL NO INHERIT"},
		},
		{
			name:    "no_inherit_identity_add_column",
			from:    "CREATE TABLE t (x int);",
			to:      "CREATE TABLE t (x int, a int GENERATED ALWAYS AS IDENTITY); ALTER TABLE t ALTER CONSTRAINT t_a_not_null NO INHERIT;",
			want:    []string{"ADD COLUMN a integer NOT NULL GENERATED ALWAYS AS IDENTITY;\nALTER TABLE public.t ALTER CONSTRAINT t_a_not_null NO INHERIT"},
			notWant: []string{"NOT NULL NO INHERIT"},
		},
		{
			// The parent is NO INHERIT before the child that inherits from it
			// is created.
			name: "no_inherit_key_before_children",
			to:   "CREATE TABLE p (a int PRIMARY KEY); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; CREATE TABLE ch () INHERITS (p);",
			want: []string{"ALTER TABLE public.p ALTER CONSTRAINT p_a_not_null NO INHERIT;\nCREATE TABLE \"public\".\"ch\""},
		},
		{
			name: "not_valid_keeps_child_comment",
			from: "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); COMMENT ON CONSTRAINT nn ON ch IS 'child';",
			to:   "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; COMMENT ON CONSTRAINT nn ON ch IS 'child';",
			want: []string{"ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID;\nCOMMENT ON CONSTRAINT nn ON public.ch IS 'child'"},
		},
		{
			// A primary key refuses a NO INHERIT not-null constraint, so the
			// column's is added inheritable and made NO INHERIT after it.
			name: "no_inherit_new_key",
			from: "CREATE TABLE t (a int);",
			to:   "CREATE TABLE t (a int PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT t_a_not_null NO INHERIT;",
			want: []string{"ALTER TABLE public.t ADD CONSTRAINT t_a_not_null NOT NULL a;\nALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (a);\nALTER TABLE public.t ALTER CONSTRAINT t_a_not_null NO INHERIT"},
		},
		{
			// The parent's NO INHERIT makes the child's constraint its own
			// before the child's NO INHERIT.
			name: "no_inherit_parent_then_child",
			from: "CREATE TABLE p (a int NOT NULL); CREATE TABLE ch () INHERITS (p);",
			to:   "CREATE TABLE p (a int NOT NULL); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT p_a_not_null NO INHERIT; ALTER TABLE ch ALTER CONSTRAINT p_a_not_null NO INHERIT;",
			want: []string{"ALTER TABLE public.p ALTER CONSTRAINT p_a_not_null NO INHERIT;\nALTER TABLE public.ch ALTER CONSTRAINT p_a_not_null NO INHERIT"},
		},
		{
			name: "new_not_valid_parent_valid_child",
			from: "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p);",
			to:   "CREATE TABLE p (a int); CREATE TABLE ch () INHERITS (p); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; ALTER TABLE ch VALIDATE CONSTRAINT nn;",
			want: []string{"ALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID;\nALTER TABLE public.ch VALIDATE CONSTRAINT nn"},
		},
		{
			// A column rebuilt as generated takes its constraint with the
			// ADD COLUMN that brings it back.
			name:    "rebuilt_generated_column",
			from:    "CREATE TABLE t (b int, a int NOT NULL);",
			to:      "CREATE TABLE t (b int, a int GENERATED ALWAYS AS (b + 1) STORED NOT NULL NO INHERIT);",
			want:    []string{"ADD COLUMN a integer NOT NULL NO INHERIT GENERATED ALWAYS AS ((b + 1)) STORED"},
			notWant: []string{"ALTER CONSTRAINT"},
		},
		{
			// NO INHERIT before the drop leaves the children their copies as
			// their own; the drop and add touch only the parent.
			name: "not_valid_no_inherit_keeps_children",
			from: "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE ch2 () INHERITS (p);",
			to:   "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE ch2 () INHERITS (p); ALTER TABLE p ALTER CONSTRAINT nn NO INHERIT; ALTER TABLE ch2 ALTER COLUMN a DROP NOT NULL; ALTER TABLE p DROP CONSTRAINT nn; ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID;",
			want: []string{"ALTER TABLE public.p ALTER CONSTRAINT nn NO INHERIT;\nALTER TABLE public.p DROP CONSTRAINT nn;\nALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NO INHERIT NOT VALID", "ALTER TABLE public.ch2 ALTER COLUMN a DROP NOT NULL"},
		},
		{
			name: "no_inherit_kept_column_new_key",
			from: "CREATE TABLE t (a int NOT NULL);",
			to:   "CREATE TABLE t (a int PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT t_a_not_null NO INHERIT;",
			want: []string{"ALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (a);\nALTER TABLE public.t ALTER CONSTRAINT t_a_not_null NO INHERIT"},
		},
		{
			// The constraint is renamed first, so the deferred NO INHERIT
			// names it as the target does.
			name: "no_inherit_new_key_renamed",
			from: "CREATE TABLE t (a int NOT NULL);",
			to:   "CREATE TABLE t (a int CONSTRAINT nn NOT NULL PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT nn NO INHERIT;",
			want: []string{"ALTER TABLE public.t RENAME CONSTRAINT t_a_not_null TO nn;\nALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (a);\nALTER TABLE public.t ALTER CONSTRAINT nn NO INHERIT"},
		},
		{
			// ADD IDENTITY refuses a NOT VALID constraint, so VALIDATE goes
			// first.
			name: "validate_before_identity",
			from: "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT t_a_not_null NOT NULL a NOT VALID;",
			to:   "CREATE TABLE t (a int GENERATED ALWAYS AS IDENTITY);",
			want: []string{"ALTER TABLE public.t VALIDATE CONSTRAINT t_a_not_null;\nALTER TABLE public.t ALTER COLUMN a ADD GENERATED ALWAYS AS IDENTITY"},
		},
		{
			// DROP IDENTITY comes before the replacement's drop.
			name: "identity_to_not_valid",
			from: "CREATE TABLE t (a int GENERATED ALWAYS AS IDENTITY);",
			to:   "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT t_a_not_null NOT NULL a NOT VALID;",
			want: []string{"ALTER TABLE public.t ALTER COLUMN a DROP IDENTITY;\nALTER TABLE public.t DROP CONSTRAINT t_a_not_null;\nALTER TABLE public.t ADD CONSTRAINT t_a_not_null NOT NULL a NOT VALID"},
		},
		{
			// The comment renames the constraint first, so the deferred NO
			// INHERIT names it as the target does.
			name: "no_inherit_new_key_renamed_comment",
			from: "CREATE TABLE t (a int NOT NULL);",
			to:   "CREATE TABLE t (a int CONSTRAINT nn NOT NULL PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT nn NO INHERIT; COMMENT ON CONSTRAINT nn ON t IS 'c';",
			want: []string{"ALTER TABLE public.t RENAME CONSTRAINT t_a_not_null TO nn", "ALTER TABLE public.t ALTER CONSTRAINT nn NO INHERIT"},
		},
		{
			name: "not_valid_keeps_grandchild_comment",
			from: "CREATE TABLE p (a int CONSTRAINT nn NOT NULL); CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); COMMENT ON CONSTRAINT nn ON gc IS 'g';",
			to:   "CREATE TABLE p (a int); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; CREATE TABLE ch () INHERITS (p); CREATE TABLE gc () INHERITS (ch); COMMENT ON CONSTRAINT nn ON gc IS 'g';",
			want: []string{"ALTER TABLE public.ch VALIDATE CONSTRAINT nn;\nCOMMENT ON CONSTRAINT nn ON public.gc IS 'g'"},
		},
		{
			name:    "not_valid_renamed_child_comment",
			from:    "CREATE TABLE p (a int CONSTRAINT old NOT NULL); CREATE TABLE ch () INHERITS (p);",
			to:      "CREATE TABLE p (a int); ALTER TABLE p ADD CONSTRAINT nn NOT NULL a NOT VALID; CREATE TABLE ch () INHERITS (p); COMMENT ON CONSTRAINT nn ON ch IS 'c';",
			want:    []string{"ALTER TABLE public.p DROP CONSTRAINT old;\nALTER TABLE public.p ADD CONSTRAINT nn NOT NULL a NOT VALID;\nALTER TABLE public.ch VALIDATE CONSTRAINT nn"},
			notWant: []string{"RENAME CONSTRAINT"},
		},
		{
			// The rebuilt column's clause cannot write NO INHERIT under its
			// key, so it follows the key.
			name: "no_inherit_rebuilt_generated_key",
			from: "CREATE TABLE t (b int, a int PRIMARY KEY);",
			to:   "CREATE TABLE t (b int, a int GENERATED ALWAYS AS (b + 1) STORED PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT t_a_not_null NO INHERIT;",
			want: []string{"ALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (a);\nALTER TABLE public.t ALTER CONSTRAINT t_a_not_null NO INHERIT"},
		},
		{
			// The key refuses a NO INHERIT constraint, so it is made
			// inheritable before the key and NO INHERIT again after it.
			name: "new_key_over_no_inherit",
			from: "CREATE TABLE t (a int NOT NULL NO INHERIT);",
			to:   "CREATE TABLE t (a int PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT t_a_not_null NO INHERIT;",
			want: []string{"ALTER TABLE public.t ALTER CONSTRAINT t_a_not_null INHERIT;\nALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (a);\nALTER TABLE public.t ALTER CONSTRAINT t_a_not_null NO INHERIT"},
		},
		{
			name: "replaced_key_over_no_inherit",
			from: "CREATE TABLE t (a int PRIMARY KEY, b int NOT NULL NO INHERIT);",
			to:   "CREATE TABLE t (a int, b int, PRIMARY KEY (a, b)); ALTER TABLE t ALTER CONSTRAINT t_b_not_null NO INHERIT;",
			want: []string{"ALTER TABLE public.t ALTER CONSTRAINT t_b_not_null INHERIT;\nALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (a, b);\nALTER TABLE public.t ALTER CONSTRAINT t_b_not_null NO INHERIT"},
		},
		{
			// The constraint is renamed first; INHERIT and NO INHERIT
			// around the key name it as the target does.
			name:    "new_key_over_no_inherit_renamed",
			from:    "CREATE TABLE t (a int NOT NULL NO INHERIT);",
			to:      "CREATE TABLE t (a int CONSTRAINT nn NOT NULL PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT nn NO INHERIT;",
			want:    []string{"ALTER TABLE public.t RENAME CONSTRAINT t_a_not_null TO nn;\nALTER TABLE public.t ALTER CONSTRAINT nn INHERIT;\nALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (a);\nALTER TABLE public.t ALTER CONSTRAINT nn NO INHERIT"},
			notWant: []string{"CONSTRAINT t_a_not_null INHERIT", "CONSTRAINT t_a_not_null NO INHERIT"},
		},
		{
			// The rebuilt column's constraint is inheritable until the key
			// is added.
			name:    "new_key_over_no_inherit_rebuilt_generated",
			from:    "CREATE TABLE t (b int, a int NOT NULL NO INHERIT);",
			to:      "CREATE TABLE t (b int, a int GENERATED ALWAYS AS (b + 1) STORED PRIMARY KEY); ALTER TABLE t ALTER CONSTRAINT t_a_not_null NO INHERIT;",
			want:    []string{"ALTER TABLE public.t ADD CONSTRAINT t_pkey PRIMARY KEY (a);\nALTER TABLE public.t ALTER CONSTRAINT t_a_not_null NO INHERIT"},
			notWant: []string{"ALTER CONSTRAINT t_a_not_null INHERIT", "NO INHERIT;\nALTER TABLE public.t ALTER CONSTRAINT t_a_not_null NO INHERIT"},
		},
		{
			name: "no_inherit_and_validate",
			from: "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a NOT VALID;",
			to:   "CREATE TABLE t (a int); ALTER TABLE t ADD CONSTRAINT ta NOT NULL a NO INHERIT;",
			want: []string{"ALTER TABLE public.t ALTER CONSTRAINT ta NO INHERIT;\nALTER TABLE public.t VALIDATE CONSTRAINT ta"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, err := LoadSQLWithVersion(tc.from, PG18)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQLWithVersion(tc.to, PG18)
			if err != nil {
				t.Fatal(err)
			}
			sql := GenerateMigration(from, to, Diff(from, to)).SQL()
			for _, want := range tc.want {
				if !strings.Contains(sql, want) {
					t.Errorf("the migration has no %q:\n%s", want, sql)
				}
			}
			for _, notWant := range tc.notWant {
				if strings.Contains(sql, notWant) {
					t.Errorf("the migration has %q:\n%s", notWant, sql)
				}
			}
			after, err := LoadSQLWithVersion(tc.from+"\n"+sql, PG18)
			if err != nil {
				t.Fatalf("the migration does not run: %v\n%s", err, sql)
			}
			if again := Diff(after, to); !again.IsEmpty() {
				t.Errorf("the migrated catalog differs from the target:\n%s", GenerateMigration(after, to, again).SQL())
			}
			if again := Diff(to, to); !again.IsEmpty() {
				t.Errorf("a catalog differs from itself")
			}
		})
	}
}
