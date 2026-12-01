package catalog

import (
	"slices"
	"strings"
	"testing"
)

func TestMigrationIndex(t *testing.T) {
	tests := []struct {
		name    string
		fromSQL string
		toSQL   string
		check   func(t *testing.T, plan *MigrationPlan)
	}{
		{
			name:    "CREATE INDEX for added standalone index",
			fromSQL: `CREATE TABLE t (id int, name text);`,
			toSQL: `CREATE TABLE t (id int, name text);
CREATE INDEX idx_t_name ON t (name);`,
			check: func(t *testing.T, plan *MigrationPlan) {
				ops := filterOps(plan, OpCreateIndex)
				if len(ops) != 1 {
					t.Fatalf("expected 1 CreateIndex op, got %d", len(ops))
				}
				sql := ops[0].SQL
				if !strings.Contains(sql, "CREATE INDEX") {
					t.Errorf("expected CREATE INDEX, got %s", sql)
				}
				if !strings.Contains(sql, "idx_t_name") {
					t.Errorf("expected index name idx_t_name, got %s", sql)
				}
				if !strings.Contains(sql, "(name") {
					t.Errorf("expected column name, got %s", sql)
				}
			},
		},
		{
			name:    "CREATE UNIQUE INDEX for unique indexes",
			fromSQL: `CREATE TABLE t (id int, email text);`,
			toSQL: `CREATE TABLE t (id int, email text);
CREATE UNIQUE INDEX idx_t_email ON t (email);`,
			check: func(t *testing.T, plan *MigrationPlan) {
				ops := filterOps(plan, OpCreateIndex)
				if len(ops) != 1 {
					t.Fatalf("expected 1 CreateIndex op, got %d", len(ops))
				}
				if !strings.Contains(ops[0].SQL, "CREATE UNIQUE INDEX") {
					t.Errorf("expected CREATE UNIQUE INDEX, got %s", ops[0].SQL)
				}
			},
		},
		{
			name:    "CREATE INDEX USING hash/gist/gin for non-btree",
			fromSQL: `CREATE TABLE t (id int, data jsonb);`,
			toSQL: `CREATE TABLE t (id int, data jsonb);
CREATE INDEX idx_t_data ON t USING gin (data);`,
			check: func(t *testing.T, plan *MigrationPlan) {
				ops := filterOps(plan, OpCreateIndex)
				if len(ops) != 1 {
					t.Fatalf("expected 1 CreateIndex op, got %d", len(ops))
				}
				sql := ops[0].SQL
				if !strings.Contains(sql, "USING gin") {
					t.Errorf("expected USING gin, got %s", sql)
				}
				// btree should not appear
				if strings.Contains(sql, "USING btree") {
					t.Errorf("btree is default and should be omitted, got %s", sql)
				}
			},
		},
		{
			name:    "CREATE INDEX with WHERE clause (partial index)",
			fromSQL: `CREATE TABLE t (id int, active boolean);`,
			toSQL: `CREATE TABLE t (id int, active boolean);
CREATE INDEX idx_t_active ON t (id) WHERE active;`,
			check: func(t *testing.T, plan *MigrationPlan) {
				ops := filterOps(plan, OpCreateIndex)
				if len(ops) != 1 {
					t.Fatalf("expected 1 CreateIndex op, got %d", len(ops))
				}
				sql := ops[0].SQL
				if !strings.Contains(sql, "WHERE") {
					t.Errorf("expected WHERE clause, got %s", sql)
				}
			},
		},
		{
			name:    "CREATE INDEX with INCLUDE columns",
			fromSQL: `CREATE TABLE t (id int, name text, email text);`,
			toSQL: `CREATE TABLE t (id int, name text, email text);
CREATE INDEX idx_t_name ON t (name) INCLUDE (email);`,
			check: func(t *testing.T, plan *MigrationPlan) {
				ops := filterOps(plan, OpCreateIndex)
				if len(ops) != 1 {
					t.Fatalf("expected 1 CreateIndex op, got %d", len(ops))
				}
				sql := ops[0].SQL
				if !strings.Contains(sql, "INCLUDE") {
					t.Errorf("expected INCLUDE clause, got %s", sql)
				}
				// Check that email appears after INCLUDE
				includeIdx := strings.Index(sql, "INCLUDE")
				if includeIdx < 0 || !strings.Contains(sql[includeIdx:], "email") {
					t.Errorf("expected email in INCLUDE clause, got %s", sql)
				}
			},
		},
		{
			name:    "CREATE INDEX with expression columns",
			fromSQL: `CREATE TABLE t (id int, name text);`,
			toSQL: `CREATE TABLE t (id int, name text);
CREATE INDEX idx_t_lower ON t (lower(name));`,
			check: func(t *testing.T, plan *MigrationPlan) {
				ops := filterOps(plan, OpCreateIndex)
				if len(ops) != 1 {
					t.Fatalf("expected 1 CreateIndex op, got %d", len(ops))
				}
				sql := ops[0].SQL
				if !strings.Contains(sql, "lower") {
					t.Errorf("expected expression with lower(), got %s", sql)
				}
			},
		},
		{
			name:    "CREATE INDEX with DESC/NULLS FIRST options",
			fromSQL: `CREATE TABLE t (id int, created_at timestamp);`,
			toSQL: `CREATE TABLE t (id int, created_at timestamp);
CREATE INDEX idx_t_created ON t (created_at DESC NULLS FIRST);`,
			check: func(t *testing.T, plan *MigrationPlan) {
				ops := filterOps(plan, OpCreateIndex)
				if len(ops) != 1 {
					t.Fatalf("expected 1 CreateIndex op, got %d", len(ops))
				}
				sql := ops[0].SQL
				if !strings.Contains(sql, "DESC") {
					t.Errorf("expected DESC, got %s", sql)
				}
				if !strings.Contains(sql, "NULLS FIRST") {
					t.Errorf("expected NULLS FIRST, got %s", sql)
				}
			},
		},
		{
			name: "DROP INDEX for removed index",
			fromSQL: `CREATE TABLE t (id int, name text);
CREATE INDEX idx_t_name ON t (name);`,
			toSQL: `CREATE TABLE t (id int, name text);`,
			check: func(t *testing.T, plan *MigrationPlan) {
				ops := filterOps(plan, OpDropIndex)
				if len(ops) != 1 {
					t.Fatalf("expected 1 DropIndex op, got %d", len(ops))
				}
				sql := ops[0].SQL
				if !strings.Contains(sql, "DROP INDEX") {
					t.Errorf("expected DROP INDEX, got %s", sql)
				}
				if !strings.Contains(sql, "idx_t_name") {
					t.Errorf("expected index name idx_t_name, got %s", sql)
				}
			},
		},
		{
			name: "Modified index generated as DROP + CREATE",
			fromSQL: `CREATE TABLE t (id int, name text, email text);
CREATE INDEX idx_t_name ON t (name);`,
			toSQL: `CREATE TABLE t (id int, name text, email text);
CREATE INDEX idx_t_name ON t (name, email);`,
			check: func(t *testing.T, plan *MigrationPlan) {
				drops := filterOps(plan, OpDropIndex)
				creates := filterOps(plan, OpCreateIndex)
				if len(drops) != 1 {
					t.Fatalf("expected 1 DropIndex op, got %d", len(drops))
				}
				if len(creates) != 1 {
					t.Fatalf("expected 1 CreateIndex op, got %d", len(creates))
				}
				// DROP should come before CREATE in the plan.
				dropIdx := -1
				createIdx := -1
				for i, op := range plan.Ops {
					if op.Type == OpDropIndex && dropIdx == -1 {
						dropIdx = i
					}
					if op.Type == OpCreateIndex && createIdx == -1 {
						createIdx = i
					}
				}
				if dropIdx > createIdx {
					t.Errorf("DROP should come before CREATE, drop at %d, create at %d", dropIdx, createIdx)
				}
			},
		},
		{
			name:    "EXCLUDE backing index NOT generated",
			fromSQL: `CREATE TABLE t (id int, r int4range);`,
			toSQL:   `CREATE TABLE t (id int, r int4range, CONSTRAINT t_r_excl EXCLUDE USING gist (r WITH &&));`,
			check: func(t *testing.T, plan *MigrationPlan) {
				// EXCLUDE carries its own index the way PK and UNIQUE do, so the
				// ADD CONSTRAINT is the whole change. A CREATE INDEX beside it
				// would fail on apply: the name is already taken by the
				// constraint's index.
				if ops := filterOps(plan, OpCreateIndex); len(ops) != 0 {
					t.Errorf("expected no CreateIndex op for EXCLUDE backing index, got %d: %s", len(ops), ops[0].SQL)
				}
				ops := filterOps(plan, OpAddConstraint)
				if len(ops) != 1 {
					t.Fatalf("expected 1 AddConstraint op, got %d", len(ops))
				}
				if !strings.Contains(ops[0].SQL, "EXCLUDE") {
					t.Errorf("expected EXCLUDE in constraint DDL, got %s", ops[0].SQL)
				}
			},
		},
		{
			name:    "PK/UNIQUE backing indexes NOT generated",
			fromSQL: `CREATE TABLE t (id int);`,
			toSQL:   `CREATE TABLE t (id int PRIMARY KEY);`,
			check: func(t *testing.T, plan *MigrationPlan) {
				indexOps := filterOps(plan, OpCreateIndex)
				dropIndexOps := filterOps(plan, OpDropIndex)
				if len(indexOps) != 0 {
					t.Errorf("expected no CreateIndex ops for PK backing index, got %d: %s", len(indexOps), indexOps[0].SQL)
				}
				if len(dropIndexOps) != 0 {
					t.Errorf("expected no DropIndex ops for PK backing index, got %d", len(dropIndexOps))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, err := LoadSQL(tt.fromSQL)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQL(tt.toSQL)
			if err != nil {
				t.Fatal(err)
			}
			diff := Diff(from, to)
			plan := GenerateMigration(from, to, diff)
			tt.check(t, plan)
		})
	}
}

func filterOps(plan *MigrationPlan, typ MigrationOpType) []MigrationOp {
	var result []MigrationOp
	for _, op := range plan.Ops {
		if op.Type == typ {
			result = append(result, op)
		}
	}
	return result
}

func TestMigrationIndexElementSyntax(t *testing.T) {
	got := generateMigrationSQL(t,
		`CREATE TABLE t (p jsonb, a int, b int);`,
		`CREATE TABLE t (p jsonb, a int, b int);
CREATE INDEX i ON t ((p ->> 'k'), lower(p::text), (a + b), a DESC NULLS LAST, b NULLS FIRST);`)
	want := `CREATE INDEX i ON public.t ((p ->> 'k'::text), lower(p::text), (a + b), a DESC NULLS LAST, b NULLS FIRST)`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestMigrationAttachesPartitionIndex(t *testing.T) {
	base := `CREATE TABLE p (id int) PARTITION BY RANGE (id);
CREATE TABLE child PARTITION OF p FOR VALUES FROM (0) TO (10);
CREATE INDEX pi ON ONLY p (id);
CREATE INDEX ci ON child (id);`
	got := generateMigrationSQL(t, base, base+"\nALTER INDEX pi ATTACH PARTITION ci;")
	if want := `ALTER INDEX public.pi ATTACH PARTITION public.ci`; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	// pi exists already, so creating ci does not come with it.
	only := `CREATE TABLE p (id int) PARTITION BY RANGE (id);
CREATE TABLE child PARTITION OF p FOR VALUES FROM (0) TO (10);
CREATE INDEX pi ON ONLY p (id);`
	got = generateMigrationSQL(t, only, only+"\nCREATE INDEX ci ON child (id);\nALTER INDEX pi ATTACH PARTITION ci;")
	if want := `CREATE INDEX ci ON public.child (id);
ALTER INDEX public.pi ATTACH PARTITION public.ci`; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	// Both new: zci comes first, though its name sorts last, so creating pi
	// adopts it under its own name.
	bare := `CREATE TABLE p (id int) PARTITION BY RANGE (id);
CREATE TABLE child PARTITION OF p FOR VALUES FROM (0) TO (10);`
	got = generateMigrationSQL(t, bare, bare+"\nCREATE INDEX zci ON child (id);\nCREATE INDEX pi ON ONLY p (id);\nALTER INDEX pi ATTACH PARTITION zci;")
	if want := `CREATE INDEX zci ON public.child (id);
CREATE INDEX pi ON public.p (id);
ALTER INDEX public.pi ATTACH PARTITION public.zci`; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestMigrationIndexStorageParameters sets and resets the storage parameters
// of an index and of a key constraint's index in place, and of a table.
func TestMigrationIndexStorageParameters(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE t (id int PRIMARY KEY, a text) WITH (fillfactor = 70);
		CREATE INDEX t_a ON t (a) WITH (fillfactor = 60, deduplicate_items = off)`)
	if err != nil {
		t.Fatal(err)
	}
	to, err := LoadSQL(`CREATE TABLE t (id int PRIMARY KEY WITH (fillfactor = 80), a text) WITH (toast.autovacuum_enabled = false);
		CREATE INDEX t_a ON t (a) WITH (fillfactor = 50)`)
	if err != nil {
		t.Fatal(err)
	}
	got := opsSQL(GenerateMigration(from, to, Diff(from, to)))
	want := []string{
		`ALTER TABLE "public"."t" RESET (fillfactor)`,
		`ALTER TABLE "public"."t" SET (toast.autovacuum_enabled='false')`,
		"ALTER INDEX public.t_a RESET (deduplicate_items)",
		"ALTER INDEX public.t_a SET (fillfactor='50')",
		"ALTER INDEX public.t_pkey SET (fillfactor='80')",
	}
	if !slices.Equal(got, want) {
		t.Errorf("migration:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestMigrationNewPartitionIndexStorageParameters sets the storage parameters
// of a new partition's copy of its parent's key, which the partition takes
// from the parent's as they are before the parent's own change.
func TestMigrationNewPartitionIndexStorageParameters(t *testing.T) {
	for _, tt := range []struct{ name, to, want string }{
		{"own options", "CREATE TABLE p (id int PRIMARY KEY WITH (fillfactor = 90)) PARTITION BY RANGE (id);" +
			"CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); ALTER INDEX p1_pkey SET (fillfactor = 60)",
			"ALTER INDEX public.p1_pkey SET (fillfactor='60')"},
		{"the parent's new options", "CREATE TABLE p (id int PRIMARY KEY WITH (fillfactor = 80)) PARTITION BY RANGE (id);" +
			"CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10)",
			"ALTER INDEX public.p1_pkey SET (fillfactor='80')"},
		{"a renamed copy", "CREATE TABLE p (id int PRIMARY KEY WITH (fillfactor = 90)) PARTITION BY RANGE (id);" +
			"CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10); ALTER INDEX p1_pkey RENAME TO custom_key; ALTER INDEX custom_key SET (fillfactor = 60)",
			""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			from, err := LoadSQL("CREATE TABLE p (id int PRIMARY KEY WITH (fillfactor = 90)) PARTITION BY RANGE (id)")
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQL(tt.to)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(opsSQL(GenerateMigration(from, to, Diff(from, to))), "\n")
			if tt.want == "" && strings.Contains(got, "ALTER INDEX") || !strings.Contains(got, tt.want) || strings.Contains(got, "ALTER INDEX public.p_pkey") {
				t.Errorf("migration does not set the new partition's key options alone:\n%s", got)
			}
		})
	}
}

// TestMigrationPartitionedIndexStorageParameters leaves a partitioned index's
// storage parameters as they are: PostgreSQL refuses ALTER INDEX ... SET on
// one, and its partitions' indexes are altered on their own.
func TestMigrationPartitionedIndexStorageParameters(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE p (id int) PARTITION BY RANGE (id);
		CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10);
		CREATE INDEX p_id ON p (id) WITH (fillfactor = 90)`)
	if err != nil {
		t.Fatal(err)
	}
	to, err := LoadSQL(`CREATE TABLE p (id int) PARTITION BY RANGE (id);
		CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10);
		CREATE INDEX p_id ON p (id) WITH (fillfactor = 80);
		ALTER INDEX p1_id_idx SET (fillfactor = 70)`)
	if err != nil {
		t.Fatal(err)
	}
	got := opsSQL(GenerateMigration(from, to, Diff(from, to)))
	want := []string{"ALTER INDEX public.p1_id_idx SET (fillfactor='70')"}
	if !slices.Equal(got, want) {
		t.Errorf("migration:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
