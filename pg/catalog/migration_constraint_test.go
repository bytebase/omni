package catalog

import (
	"slices"
	"strings"
	"testing"
)

func TestMigrationConstraint(t *testing.T) {
	t.Run("ADD CONSTRAINT PRIMARY KEY", func(t *testing.T) {
		fromSQL := `CREATE TABLE t (id int, name text);`
		toSQL := `CREATE TABLE t (id int PRIMARY KEY, name text);`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpAddConstraint && strings.Contains(op.SQL, "PRIMARY KEY") {
				found = true
				if !strings.Contains(op.SQL, "ALTER TABLE") {
					t.Errorf("expected ALTER TABLE, got: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "ADD CONSTRAINT") {
					t.Errorf("expected ADD CONSTRAINT, got: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "(\"id\")") && !strings.Contains(op.SQL, "(id)") {
					t.Errorf("expected column id in PRIMARY KEY, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no ADD CONSTRAINT PRIMARY KEY op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("ADD CONSTRAINT UNIQUE", func(t *testing.T) {
		fromSQL := `CREATE TABLE t (id int, email text);`
		toSQL := `CREATE TABLE t (id int, email text, CONSTRAINT t_email_key UNIQUE (email));`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpAddConstraint && strings.Contains(op.SQL, "UNIQUE") {
				found = true
				if !strings.Contains(op.SQL, "ADD CONSTRAINT") {
					t.Errorf("expected ADD CONSTRAINT, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no ADD CONSTRAINT UNIQUE op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("ADD CONSTRAINT CHECK", func(t *testing.T) {
		fromSQL := `CREATE TABLE t (id int, age int);`
		toSQL := `CREATE TABLE t (id int, age int, CONSTRAINT t_age_check CHECK (age > 0));`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpAddConstraint && strings.Contains(op.SQL, "CHECK") {
				found = true
				if !strings.Contains(op.SQL, "age > 0") && !strings.Contains(op.SQL, "(age > 0)") {
					t.Errorf("expected CHECK expression, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no ADD CONSTRAINT CHECK op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("ADD CONSTRAINT FOREIGN KEY", func(t *testing.T) {
		fromSQL := `
			CREATE TABLE parent (id int PRIMARY KEY);
			CREATE TABLE child (id int, parent_id int);
		`
		toSQL := `
			CREATE TABLE parent (id int PRIMARY KEY);
			CREATE TABLE child (id int, parent_id int,
				CONSTRAINT child_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES parent (id));
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpAddConstraint && strings.Contains(op.SQL, "FOREIGN KEY") {
				found = true
				if !strings.Contains(op.SQL, "REFERENCES") {
					t.Errorf("expected REFERENCES, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no ADD CONSTRAINT FOREIGN KEY op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("FK with ON DELETE/UPDATE actions", func(t *testing.T) {
		fromSQL := `
			CREATE TABLE parent (id int PRIMARY KEY);
			CREATE TABLE child (id int, parent_id int);
		`
		toSQL := `
			CREATE TABLE parent (id int PRIMARY KEY);
			CREATE TABLE child (id int, parent_id int,
				CONSTRAINT child_parent_fk FOREIGN KEY (parent_id) REFERENCES parent (id)
				ON DELETE CASCADE ON UPDATE SET NULL);
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpAddConstraint && strings.Contains(op.SQL, "FOREIGN KEY") {
				found = true
				if !strings.Contains(op.SQL, "ON DELETE CASCADE") {
					t.Errorf("expected ON DELETE CASCADE, got: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "ON UPDATE SET NULL") {
					t.Errorf("expected ON UPDATE SET NULL, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no FK with actions op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("FK with DEFERRABLE INITIALLY DEFERRED", func(t *testing.T) {
		fromSQL := `
			CREATE TABLE parent (id int PRIMARY KEY);
			CREATE TABLE child (id int, parent_id int);
		`
		toSQL := `
			CREATE TABLE parent (id int PRIMARY KEY);
			CREATE TABLE child (id int, parent_id int,
				CONSTRAINT child_parent_fk FOREIGN KEY (parent_id) REFERENCES parent (id)
				DEFERRABLE INITIALLY DEFERRED);
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpAddConstraint && strings.Contains(op.SQL, "FOREIGN KEY") {
				found = true
				if !strings.Contains(op.SQL, "DEFERRABLE INITIALLY DEFERRED") {
					t.Errorf("expected DEFERRABLE INITIALLY DEFERRED, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no FK with DEFERRABLE op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("Constraint with NOT VALID", func(t *testing.T) {
		fromSQL := `
			CREATE TABLE parent (id int PRIMARY KEY);
			CREATE TABLE child (id int, parent_id int);
		`
		// CREATE TABLE makes its foreign keys valid, NOT VALID or not;
		// ALTER TABLE adds one NOT VALID.
		toSQL := `
			CREATE TABLE parent (id int PRIMARY KEY);
			CREATE TABLE child (id int, parent_id int);
			ALTER TABLE child ADD CONSTRAINT child_parent_fk FOREIGN KEY (parent_id) REFERENCES parent (id)
				NOT VALID;
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpAddConstraint && strings.Contains(op.SQL, "FOREIGN KEY") {
				found = true
				if !strings.Contains(op.SQL, "NOT VALID") {
					t.Errorf("expected NOT VALID, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no NOT VALID constraint op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("DROP CONSTRAINT for removed constraints", func(t *testing.T) {
		fromSQL := `CREATE TABLE t (id int, age int, CONSTRAINT t_age_check CHECK (age > 0));`
		toSQL := `CREATE TABLE t (id int, age int);`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpDropConstraint && strings.Contains(op.SQL, "DROP CONSTRAINT") {
				found = true
				if !strings.Contains(op.SQL, "t_age_check") {
					t.Errorf("expected constraint name t_age_check, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no DROP CONSTRAINT op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("Modified constraint as DROP + ADD", func(t *testing.T) {
		fromSQL := `CREATE TABLE t (id int, age int, CONSTRAINT t_age_check CHECK (age > 0));`
		toSQL := `CREATE TABLE t (id int, age int, CONSTRAINT t_age_check CHECK (age > 10));`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		var dropFound, addFound bool
		for _, op := range plan.Ops {
			if op.Type == OpDropConstraint && strings.Contains(op.SQL, "t_age_check") {
				dropFound = true
			}
			if op.Type == OpAddConstraint && strings.Contains(op.SQL, "t_age_check") && strings.Contains(op.SQL, "age > 10") {
				addFound = true
			}
		}
		if !dropFound {
			t.Errorf("no DROP for modified constraint; ops: %v", opsSQL(plan))
		}
		if !addFound {
			t.Errorf("no ADD for modified constraint; ops: %v", opsSQL(plan))
		}
	})

	t.Run("EXCLUDE constraint ADD/DROP", func(t *testing.T) {
		fromSQL := `CREATE TABLE t (id int, r int4range, CONSTRAINT t_r_excl EXCLUDE USING gist (r WITH &&));`
		toSQL := `CREATE TABLE t (id int, r int4range);`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		dropFound := false
		for _, op := range plan.Ops {
			if op.Type == OpDropConstraint && strings.Contains(op.SQL, "t_r_excl") {
				dropFound = true
			}
		}
		if !dropFound {
			t.Errorf("no DROP for EXCLUDE constraint; ops: %v", opsSQL(plan))
		}

		// Now test ADD direction.
		diff2 := Diff(to, from)
		plan2 := GenerateMigration(to, from, diff2)
		addFound := false
		for _, op := range plan2.Ops {
			if op.Type == OpAddConstraint && strings.Contains(op.SQL, "EXCLUDE") {
				addFound = true
				if !strings.Contains(op.SQL, "t_r_excl") {
					t.Errorf("expected constraint name t_r_excl in EXCLUDE, got: %s", op.SQL)
				}
			}
		}
		if !addFound {
			t.Errorf("no ADD for EXCLUDE constraint; ops: %v", opsSQL(plan2))
		}
	})
}

// opsSQL is a test helper that returns all SQL statements from a plan.
func opsSQL(plan *MigrationPlan) []string {
	var ss []string
	for _, op := range plan.Ops {
		ss = append(ss, op.SQL)
	}
	return ss
}

func TestMigrationDropsForeignKeysFirst(t *testing.T) {
	got := generateMigrationSQL(t,
		`CREATE TABLE p (a int PRIMARY KEY);
CREATE TABLE c (x int CONSTRAINT c_x_fkey REFERENCES p (a));`,
		`CREATE TABLE p (a int);
CREATE TABLE c (x int);`)
	want := `ALTER TABLE public.c DROP CONSTRAINT c_x_fkey;
ALTER TABLE public.p DROP CONSTRAINT p_pkey;
ALTER TABLE public.p ALTER COLUMN a DROP NOT NULL`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// partitionedSales is a partitioned table with one partition, for the
// constraints a partition takes from its parent.
const partitionedSales = `CREATE TABLE p (id int NOT NULL, region text, d date NOT NULL) PARTITION BY RANGE (d);
CREATE TABLE p1 PARTITION OF p FOR VALUES FROM ('2024-01-01') TO ('2025-01-01');
`

func TestMigrationLeavesPartitionCopiesToParent(t *testing.T) {
	tests := []struct {
		name, from, to, want string
	}{
		{"add primary key", partitionedSales, partitionedSales + "ALTER TABLE p ADD PRIMARY KEY (id, d);", `ALTER TABLE public.p ADD CONSTRAINT p_pkey PRIMARY KEY (id, d)`},
		{"drop primary key", partitionedSales + "ALTER TABLE p ADD PRIMARY KEY (id, d);", partitionedSales, `ALTER TABLE public.p DROP CONSTRAINT p_pkey`},
		{"add check", partitionedSales, partitionedSales + "ALTER TABLE p ADD CONSTRAINT p_id_check CHECK (id > 0);", `ALTER TABLE public.p ADD CONSTRAINT p_id_check CHECK ((id > 0))`},
		{"drop check", partitionedSales + "ALTER TABLE p ADD CONSTRAINT p_id_check CHECK (id > 0);", partitionedSales, `ALTER TABLE public.p DROP CONSTRAINT p_id_check`},
		{"add unique", partitionedSales, partitionedSales + "ALTER TABLE p ADD CONSTRAINT p_uq UNIQUE (region, d);", `ALTER TABLE public.p ADD CONSTRAINT p_uq UNIQUE (region, d)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := generateMigrationSQL(t, tt.from, tt.to); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

// TestMigrationConstraintDeferral alters a foreign key's deferral in place,
// and drops and adds a key whose deferral changes, which ALTER CONSTRAINT
// refuses.
func TestMigrationConstraintDeferral(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE p (id int PRIMARY KEY, u int UNIQUE);
		CREATE TABLE c (pid int REFERENCES p DEFERRABLE)`)
	if err != nil {
		t.Fatal(err)
	}
	to, err := LoadSQL(`CREATE TABLE p (id int PRIMARY KEY, u int UNIQUE DEFERRABLE);
		CREATE TABLE c (pid int REFERENCES p DEFERRABLE INITIALLY DEFERRED)`)
	if err != nil {
		t.Fatal(err)
	}
	got := opsSQL(GenerateMigration(from, to, Diff(from, to)))
	want := []string{
		"ALTER TABLE public.p DROP CONSTRAINT p_u_key",
		`ALTER TABLE "public"."c" ALTER CONSTRAINT c_pid_fkey DEFERRABLE INITIALLY DEFERRED`,
		"ALTER TABLE public.p ADD CONSTRAINT p_u_key UNIQUE (u) DEFERRABLE",
	}
	if !slices.Equal(got, want) {
		t.Errorf("migration:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestMigrationConstraintDeferralAcrossRebuiltKey drops and adds a foreign key
// whose referenced key or unique index the migration rebuilds, which it could
// not keep in place across the key's drop.
func TestMigrationConstraintDeferralAcrossRebuiltKey(t *testing.T) {
	for _, tt := range []struct{ name, from, to string }{
		{"primary key",
			`CREATE TABLE p (id int PRIMARY KEY, payload int)`,
			`CREATE TABLE p (id int, payload int, PRIMARY KEY (id) INCLUDE (payload))`},
		{"unique index",
			`CREATE TABLE p (id int, payload int); CREATE UNIQUE INDEX p_id ON p (id)`,
			`CREATE TABLE p (id int, payload int); CREATE UNIQUE INDEX p_id ON p (id) INCLUDE (payload)`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			from, err := LoadSQL(tt.from + `; CREATE TABLE c (pid int REFERENCES p (id))`)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQL(tt.to + `; CREATE TABLE c (pid int REFERENCES p (id) DEFERRABLE)`)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(opsSQL(GenerateMigration(from, to, Diff(from, to))), "\n")
			if strings.Contains(got, "ALTER CONSTRAINT") || !strings.Contains(got, "DROP CONSTRAINT c_pid_fkey") {
				t.Errorf("migration keeps the foreign key across its key's rebuild:\n%s", got)
			}
		})
	}
}
