package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// TestContainerMetadataMigration checks the migration between two synced
// snapshots on PostgreSQL: one database starts as the old snapshot and runs
// LoadMetadata, Diff, and GenerateMigration's plan, another is the new
// snapshot as DatabaseDefinition renders it, and their catalogs must match.
func TestContainerMetadataMigration(t *testing.T) {
	public := func(s *metadata.SchemaMetadata) *metadata.DatabaseSchemaMetadata {
		s.Name = "public"
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{s}}
	}
	col := func(name, typ string) *metadata.ColumnMetadata {
		return &metadata.ColumnMetadata{Name: name, Type: typ}
	}
	orders := func(partitions ...*metadata.TablePartitionMetadata) *metadata.DatabaseSchemaMetadata {
		return public(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{
			Name:       "orders",
			Columns:    []*metadata.ColumnMetadata{col("id", "integer"), col("created_at", "date")},
			Partitions: partitions,
		}}})
	}
	partition := func(name, bound string) *metadata.TablePartitionMetadata {
		return &metadata.TablePartitionMetadata{Name: name, Type: metadata.TablePartitionMetadata_RANGE, Expression: "RANGE (created_at)", Value: bound}
	}
	// sales is partitioned with a key and indexes, which each partition
	// holds attached to the parent's, as sync reports them.
	index := func(table, name, columns string, primary bool, parent string) *metadata.IndexMetadata {
		def := "CREATE INDEX " + name + " ON public." + table + " USING btree (" + columns + ");"
		if primary {
			def = "CREATE UNIQUE INDEX " + name + " ON public." + table + " USING btree (" + columns + ");"
		}
		idx := &metadata.IndexMetadata{
			Name: name, Expressions: strings.Split(columns, ", "), Type: "btree", Definition: def,
			Unique: primary, Primary: primary, IsConstraint: primary,
		}
		if parent != "" {
			idx.ParentIndexSchema, idx.ParentIndexName = "public", parent
		}
		return idx
	}
	salesPartition := func(name, bound string) *metadata.TablePartitionMetadata {
		return &metadata.TablePartitionMetadata{
			Name: name, Type: metadata.TablePartitionMetadata_RANGE, Expression: "RANGE (d)", Value: bound,
			Indexes: []*metadata.IndexMetadata{
				index(name, name+"_pkey", "id, d", true, "sales_pkey"),
				index(name, name+"_region_idx", "region", false, "sales_region_idx"),
				index(name, name+"_lower_idx", "lower(region)", false, "sales_lower_idx"),
			},
		}
	}
	sales := func(partitions ...*metadata.TablePartitionMetadata) *metadata.DatabaseSchemaMetadata {
		return public(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{
			Name:    "sales",
			Columns: []*metadata.ColumnMetadata{col("id", "integer"), col("region", "text"), col("d", "date")},
			Indexes: []*metadata.IndexMetadata{
				index("sales", "sales_pkey", "id, d", true, ""),
				index("sales", "sales_region_idx", "region", false, ""),
				index("sales", "sales_lower_idx", "lower(region)", false, ""),
			},
			Partitions: partitions,
		}}})
	}
	orderSeq := func(owner string) *metadata.SequenceMetadata {
		seq := &metadata.SequenceMetadata{Name: "order_seq", DataType: "integer", Start: "1", MinValue: "1", MaxValue: "2147483647", Increment: "1", CacheSize: "1"}
		if owner != "" {
			seq.OwnerTable, seq.OwnerColumn = owner, "id"
		}
		return seq
	}
	trgm := func(version string) *metadata.DatabaseSchemaMetadata {
		m := public(&metadata.SchemaMetadata{})
		if version != "" {
			m.Extensions = []*metadata.ExtensionMetadata{{Name: "pg_trgm", Schema: "public", Version: version}}
		}
		return m
	}
	addr := func(comment string, attrs ...*metadata.CompositeTypeAttribute) *metadata.DatabaseSchemaMetadata {
		return public(&metadata.SchemaMetadata{CompositeTypes: []*metadata.CompositeTypeMetadata{{Name: "addr", Comment: comment, Attributes: attrs}}})
	}
	// plan and issue are cut from Bytebase's own metadata schema, as sync
	// reports them: a column inserted ahead of the key columns renumbers them.
	plan := func(editor bool) *metadata.DatabaseSchemaMetadata {
		columns := []*metadata.ColumnMetadata{col("id", "bigint"), col("creator", "text")}
		if editor {
			columns = append(columns, &metadata.ColumnMetadata{Name: "last_plan_editor", Type: "text", Nullable: true})
		}
		columns = append(columns, col("project", "text"), col("config", "jsonb"))
		return public(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{
			{
				Name:    "plan",
				Columns: columns,
				Indexes: []*metadata.IndexMetadata{
					{
						Name: "plan_pkey", Expressions: []string{"project", "id"}, Descending: []bool{false, false}, Type: "btree", Unique: true, Primary: true, IsConstraint: true,
						Definition:   "CREATE UNIQUE INDEX plan_pkey ON public.plan USING btree (project, id);",
						OpclassNames: []string{"text_ops", "int8_ops"}, OpclassDefaults: []bool{true, true},
					},
					{
						Name: "idx_plan_project", Expressions: []string{"project"}, Descending: []bool{false}, Type: "btree",
						Definition:   "CREATE INDEX idx_plan_project ON public.plan USING btree (project);",
						OpclassNames: []string{"text_ops"}, OpclassDefaults: []bool{true},
					},
					{
						Name: "idx_plan_config_has_rollout", Expressions: []string{"(config ->> 'hasRollout'::text)"}, Descending: []bool{false}, Type: "btree",
						Definition:   "CREATE INDEX idx_plan_config_has_rollout ON public.plan USING btree (((config ->> 'hasRollout'::text)));",
						OpclassNames: []string{"text_ops"}, OpclassDefaults: []bool{true},
					},
					{
						Name: "idx_plan_config", Expressions: []string{"config"}, Descending: []bool{false}, Type: "gin",
						Definition:   "CREATE INDEX idx_plan_config ON public.plan USING gin (config jsonb_path_ops);",
						OpclassNames: []string{"jsonb_path_ops"}, OpclassDefaults: []bool{false},
					},
				},
			},
			{
				Name:    "issue",
				Columns: []*metadata.ColumnMetadata{col("id", "bigint"), col("project", "text"), {Name: "plan_id", Type: "bigint", Nullable: true}},
				ForeignKeys: []*metadata.ForeignKeyMetadata{{
					Name: "issue_project_plan_id_fkey", Columns: []string{"project", "plan_id"},
					ReferencedSchema: "public", ReferencedTable: "plan", ReferencedColumns: []string{"project", "id"},
					OnDelete: "NO ACTION", OnUpdate: "NO ACTION", MatchType: "SIMPLE",
				}},
			},
		}})
	}

	tests := []struct {
		name     string
		from, to *metadata.DatabaseSchemaMetadata
	}{
		{
			name: "partition",
			from: orders(partition("orders_2023", "FOR VALUES FROM ('2023-01-01') TO ('2024-01-01')")),
			to:   orders(partition("orders_2024", "FOR VALUES FROM ('2024-01-01') TO ('2025-01-01')"), partition("orders_other", "DEFAULT")),
		},
		{
			name: "partition_with_indexes",
			from: sales(salesPartition("sales_2024", "FOR VALUES FROM ('2024-01-01') TO ('2025-01-01')")),
			to: sales(salesPartition("sales_2024", "FOR VALUES FROM ('2024-01-01') TO ('2025-01-01')"),
				salesPartition("sales_2025", "FOR VALUES FROM ('2025-01-01') TO ('2026-01-01')")),
		},
		{
			name: "owned_sequence",
			from: public(&metadata.SchemaMetadata{Sequences: []*metadata.SequenceMetadata{orderSeq("")}}),
			to: public(&metadata.SchemaMetadata{
				Tables:    []*metadata.TableMetadata{{Name: "orders", Columns: []*metadata.ColumnMetadata{col("id", "bigint")}}},
				Sequences: []*metadata.SequenceMetadata{orderSeq("orders")},
			}),
		},
		{
			name: "released_sequence",
			from: public(&metadata.SchemaMetadata{
				Tables:    []*metadata.TableMetadata{{Name: "orders", Columns: []*metadata.ColumnMetadata{col("id", "bigint")}}},
				Sequences: []*metadata.SequenceMetadata{orderSeq("orders")},
			}),
			to: public(&metadata.SchemaMetadata{Sequences: []*metadata.SequenceMetadata{orderSeq("")}}),
		},
		{name: "create_extension", from: trgm(""), to: trgm("1.6")},
		{name: "update_extension", from: trgm("1.5"), to: trgm("1.6")},
		{name: "drop_extension", from: trgm("1.6"), to: trgm("")},
		{
			name: "extension_member",
			from: public(&metadata.SchemaMetadata{CompositeTypes: []*metadata.CompositeTypeMetadata{{
				Name: "ext_owned", SkipDump: true, Attributes: []*metadata.CompositeTypeAttribute{{Name: "x", Type: "integer"}},
			}}}),
			to: public(&metadata.SchemaMetadata{}),
		},
		{
			name: "composite_collation",
			from: addr("", &metadata.CompositeTypeAttribute{Name: "street", Type: "text"}),
			to: addr("", &metadata.CompositeTypeAttribute{Name: "street", Type: "text", Collation: `"C"`},
				&metadata.CompositeTypeAttribute{Name: "zip", Type: "text", Collation: `"C"`}),
		},
		{
			name: "composite_comments",
			from: addr("old type comment", &metadata.CompositeTypeAttribute{Name: "street", Type: "text", Comment: "old attr comment"}),
			to:   addr("new type comment", &metadata.CompositeTypeAttribute{Name: "street", Type: "text", Comment: "new attr comment"}),
		},
		{name: "create_with_expression_index", from: public(&metadata.SchemaMetadata{}), to: plan(false)},
		{name: "column_ahead_of_key", from: plan(false), to: plan(true)},
		{name: "column_ahead_of_key_dropped", from: plan(true), to: plan(false)},
	}

	ctx := context.Background()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			migrated := testcontainer.OpenDatabase(t, testcontainer.Default, "metadata_"+tc.name+"_migrated")
			expected := testcontainer.OpenDatabase(t, testcontainer.Default, "metadata_"+tc.name+"_expected")
			execDefinition(ctx, t, migrated, tc.from)
			execDefinition(ctx, t, expected, tc.to)

			load := func(m *metadata.DatabaseSchemaMetadata) *Catalog {
				c := New()
				report, err := c.LoadMetadata(ctx, m, LoadMetadataOptions{Full: true})
				if err != nil {
					t.Fatalf("LoadMetadata: %v", err)
				}
				requireCleanReport(t, report)
				return c
			}
			from, to := load(tc.from), load(tc.to)
			migration := GenerateMigration(from, to, Diff(from, to)).SQL()
			if migration != "" {
				if _, err := migrated.ExecContext(ctx, migration); err != nil {
					t.Fatalf("migration failed: %v\n%s", err, migration)
				}
			}
			if got, want := dumpUserCatalog(ctx, t, migrated), dumpUserCatalog(ctx, t, expected); got != want {
				t.Errorf("migrated database differs from the target\nmigration:\n%s\ngot:\n%s\nwant:\n%s", migration, got, want)
			}
		})
	}
}

func execDefinition(ctx context.Context, t *testing.T, db *sql.DB, meta *metadata.DatabaseSchemaMetadata) {
	t.Helper()
	ddl, err := DatabaseDefinition(meta, DefinitionOptions{})
	if err != nil {
		t.Fatalf("DatabaseDefinition: %v", err)
	}
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		t.Fatalf("restore snapshot: %v\n%s", err, ddl)
	}
}

// dumpUserCatalog lists what a migration can change outside extensions, one
// line per object, sorted: columns by name, since ADD COLUMN appends.
func dumpUserCatalog(ctx context.Context, t *testing.T, db *sql.DB) string {
	t.Helper()
	rows, err := db.QueryContext(ctx, `
WITH ns AS (
  SELECT oid, nspname FROM pg_namespace
  WHERE nspname NOT IN ('pg_catalog', 'information_schema') AND nspname NOT LIKE 'pg_toast%' AND nspname NOT LIKE 'pg_temp%'
), member AS (
  SELECT objid FROM pg_depend WHERE deptype = 'e'
)
SELECT format('schema %s comment=%s', nspname, obj_description(oid, 'pg_namespace')) FROM ns
UNION ALL
SELECT format('extension %s %s in %s', e.extname, e.extversion, n.nspname)
  FROM pg_extension e JOIN pg_namespace n ON n.oid = e.extnamespace WHERE e.extname <> 'plpgsql'
UNION ALL
SELECT format('relation %s.%s kind=%s key=%s bound=%s index=%s comment=%s', ns.nspname, c.relname, c.relkind,
    pg_get_partkeydef(c.oid), pg_get_expr(c.relpartbound, c.oid),
    CASE WHEN c.relkind IN ('i', 'I') THEN pg_get_indexdef(c.oid) END, obj_description(c.oid, 'pg_class'))
  FROM pg_class c JOIN ns ON ns.oid = c.relnamespace
  WHERE c.relkind IN ('r', 'p', 'v', 'm', 'S', 'c', 'i', 'I') AND c.oid NOT IN (SELECT objid FROM member)
UNION ALL
SELECT format('column %s.%s.%s %s collation=%s notnull=%s default=%s comment=%s', ns.nspname, c.relname, a.attname,
    format_type(a.atttypid, a.atttypmod), co.collname, a.attnotnull, pg_get_expr(d.adbin, d.adrelid), col_description(c.oid, a.attnum))
  FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid JOIN ns ON ns.oid = c.relnamespace
  JOIN pg_type ty ON ty.oid = a.atttypid
  LEFT JOIN pg_collation co ON co.oid = a.attcollation AND a.attcollation <> ty.typcollation
  LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
  WHERE a.attnum > 0 AND NOT a.attisdropped AND c.relkind IN ('r', 'p', 'v', 'm', 'c') AND c.oid NOT IN (SELECT objid FROM member)
UNION ALL
SELECT format('constraint %s.%s.%s %s comment=%s', ns.nspname, c.relname, k.conname, pg_get_constraintdef(k.oid), obj_description(k.oid, 'pg_constraint'))
  FROM pg_constraint k JOIN pg_class c ON c.oid = k.conrelid JOIN ns ON ns.oid = c.relnamespace
UNION ALL
SELECT format('sequence %s.%s %s start=%s increment=%s min=%s max=%s cache=%s cycle=%s owner=%s', ns.nspname, c.relname,
    format_type(s.seqtypid, NULL), s.seqstart, s.seqincrement, s.seqmin, s.seqmax, s.seqcache, s.seqcycle,
    (SELECT format('%s.%s', o.relname, a.attname) FROM pg_depend d
       JOIN pg_class o ON o.oid = d.refobjid JOIN pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
       WHERE d.classid = 'pg_class'::regclass AND d.objid = c.oid AND d.refclassid = 'pg_class'::regclass AND d.deptype IN ('a', 'i')))
  FROM pg_sequence s JOIN pg_class c ON c.oid = s.seqrelid JOIN ns ON ns.oid = c.relnamespace
UNION ALL
SELECT format('type %s.%s %s comment=%s', ns.nspname, ty.typname, ty.typtype, obj_description(ty.oid, 'pg_type'))
  FROM pg_type ty JOIN ns ON ns.oid = ty.typnamespace
  WHERE (ty.typtype IN ('e', 'd') OR ty.typtype = 'c' AND (SELECT relkind FROM pg_class WHERE oid = ty.typrelid) = 'c')
    AND ty.oid NOT IN (SELECT objid FROM member)
ORDER BY 1`)
	if err != nil {
		t.Fatalf("dump catalog: %v", err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("dump catalog: %v", err)
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("dump catalog: %v", err)
	}
	return strings.Join(lines, "\n")
}

// TestContainerMigrationFromSQL checks plans between catalogs loaded from SQL
// on PostgreSQL, for what the metadata snapshots above do not reach.
func TestContainerMigrationFromSQL(t *testing.T) {
	ctr := startPGContainer(t)
	partitioned := `CREATE TABLE p (id int) PARTITION BY RANGE (id);
CREATE TABLE child PARTITION OF p FOR VALUES FROM (0) TO (10);
CREATE INDEX pi ON ONLY p (id);
CREATE INDEX ci ON child (id);`
	tests := []struct {
		name, before, after string
	}{
		{
			name:   "attach_partition_index",
			before: partitioned,
			after:  partitioned + "\nALTER INDEX pi ATTACH PARTITION ci;",
		},
		{
			name:   "collation_under_view",
			before: `CREATE TABLE t (x text COLLATE "C"); CREATE VIEW v AS SELECT x FROM t;`,
			after:  `CREATE TABLE t (x text COLLATE "POSIX"); CREATE VIEW v AS SELECT x FROM t;`,
		},
		{
			name:   "attach_new_partition_index",
			before: `CREATE TABLE p (id int) PARTITION BY RANGE (id); CREATE TABLE child PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE INDEX pi ON ONLY p (id);`,
			after:  `CREATE TABLE p (id int) PARTITION BY RANGE (id); CREATE TABLE child PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE INDEX pi ON ONLY p (id); CREATE INDEX ci ON child (id); ALTER INDEX pi ATTACH PARTITION ci;`,
		},
		{name: "partitioned_add_primary_key", before: partitionedSales, after: partitionedSales + "ALTER TABLE p ADD PRIMARY KEY (id, d);"},
		{name: "partitioned_drop_primary_key", before: partitionedSales + "ALTER TABLE p ADD PRIMARY KEY (id, d);", after: partitionedSales},
		{name: "partitioned_add_check", before: partitionedSales, after: partitionedSales + "ALTER TABLE p ADD CONSTRAINT p_id_check CHECK (id > 0);"},
		{name: "partitioned_drop_check", before: partitionedSales + "ALTER TABLE p ADD CONSTRAINT p_id_check CHECK (id > 0);", after: partitionedSales},
		{name: "partitioned_add_unique", before: partitionedSales, after: partitionedSales + "ALTER TABLE p ADD CONSTRAINT p_uq UNIQUE (region, d);"},
		{
			name:   "named_child_index_with_new_parent",
			before: `CREATE TABLE p (id int) PARTITION BY RANGE (id); CREATE TABLE child PARTITION OF p FOR VALUES FROM (0) TO (10);`,
			after:  `CREATE TABLE p (id int) PARTITION BY RANGE (id); CREATE TABLE child PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE INDEX zci ON child (id); CREATE INDEX pi ON ONLY p (id); ALTER INDEX pi ATTACH PARTITION zci; COMMENT ON INDEX zci IS 'application index';`,
		},
		{
			name:   "new_partition_with_parent_trigger",
			before: `CREATE FUNCTION f() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NEW; END$$; CREATE TABLE p (id int) PARTITION BY RANGE (id); CREATE TABLE c1 PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE TRIGGER tg BEFORE INSERT ON p FOR EACH ROW EXECUTE FUNCTION f();`,
			after:  `CREATE FUNCTION f() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NEW; END$$; CREATE TABLE p (id int) PARTITION BY RANGE (id); CREATE TABLE c1 PARTITION OF p FOR VALUES FROM (0) TO (10); CREATE TRIGGER tg BEFORE INSERT ON p FOR EACH ROW EXECUTE FUNCTION f(); CREATE TABLE c2 PARTITION OF p FOR VALUES FROM (10) TO (20);`,
		},
		{
			name:   "owner_rebuilt_drops_sequence",
			before: `CREATE SEQUENCE s; CREATE TABLE t (id int DEFAULT nextval('s')); ALTER SEQUENCE s OWNED BY t.id;`,
			after:  `CREATE TABLE t (id int) PARTITION BY RANGE (id);`,
		},
		{
			name:   "owner_rebuilt_keeps_sequence",
			before: `CREATE SEQUENCE s; CREATE TABLE t (id int DEFAULT nextval('s')); ALTER SEQUENCE s OWNED BY t.id;`,
			after:  `CREATE SEQUENCE s; CREATE TABLE t (id int DEFAULT nextval('s')) PARTITION BY RANGE (id); ALTER SEQUENCE s OWNED BY t.id;`,
		},
		{
			name:   "default_stops_drawing_on_sequence",
			before: `CREATE SEQUENCE s; CREATE TABLE t (id int DEFAULT nextval('s')); ALTER SEQUENCE s OWNED BY t.id;`,
			after:  `CREATE TABLE t (id int);`,
		},
		{
			name:   "sequence_moves_off_dropped_owner",
			before: `CREATE TABLE old (id int); CREATE TABLE kept (id int); CREATE SEQUENCE s OWNED BY old.id;`,
			after:  `CREATE TABLE kept (id int); CREATE SEQUENCE s OWNED BY kept.id;`,
		},
		{
			name:   "owner_takes_its_sequence",
			before: `CREATE SEQUENCE s; CREATE TABLE t (id int DEFAULT nextval('s')); ALTER SEQUENCE s OWNED BY t.id;`,
			after:  ``,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertOracleRoundtrip(t, ctr, tt.before, tt.after)
		})
	}
}

// TestContainerMigrationReachesTarget applies migrations that PostgreSQL
// cannot express with one statement per change, and compares what the common
// schema comparison leaves out: partition keys and bounds, index validity and
// attachment, identity generation, and the rows a rebuilt table keeps.
func TestContainerMigrationReachesTarget(t *testing.T) {
	ctr := startPGContainer(t)
	parted := `CREATE TABLE p (id int, k int) PARTITION BY RANGE (k);
CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (0) TO (10);
CREATE INDEX p_k_idx ON p (k);`
	keyed := `CREATE TABLE pk (id int NOT NULL, v int NOT NULL, PRIMARY KEY (id, v)) PARTITION BY RANGE (id);
CREATE TABLE pk1 PARTITION OF pk FOR VALUES FROM (0) TO (10);
CREATE TABLE pk2 PARTITION OF pk FOR VALUES FROM (10) TO (20) PARTITION BY RANGE (id);
CREATE TABLE pk2a PARTITION OF pk2 FOR VALUES FROM (10) TO (20);
CREATE INDEX pk_v_idx ON pk (v);
CREATE TABLE ref (id int, v int, FOREIGN KEY (id, v) REFERENCES pk);
CREATE VIEW pkv AS SELECT id, v FROM pk;`
	rekeyed := `CREATE TABLE pk (id int NOT NULL, v int NOT NULL, PRIMARY KEY (id, v)) PARTITION BY LIST (v);
CREATE TABLE pk1 PARTITION OF pk FOR VALUES IN (1);
CREATE TABLE pk2 PARTITION OF pk FOR VALUES IN (2) PARTITION BY RANGE (id);
CREATE TABLE pk2a PARTITION OF pk2 FOR VALUES FROM (10) TO (20);
CREATE TABLE pk3 PARTITION OF pk FOR VALUES IN (3);
CREATE INDEX pk_v_idx ON pk (v);
CREATE TABLE ref (id int, v int, FOREIGN KEY (id, v) REFERENCES pk);
CREATE VIEW pkv AS SELECT id, v FROM pk;`
	// setup holds what both schemas share, created once: a foreign server.
	setup := `CREATE FOREIGN DATA WRAPPER reaches_fdw; CREATE SERVER reaches_srv FOREIGN DATA WRAPPER reaches_fdw;`
	ctr.execSQL(t, setup)
	foreign := `CREATE TABLE fp (a int, b int) PARTITION BY RANGE (a);
CREATE TABLE fp1 PARTITION OF fp FOR VALUES FROM (0) TO (10);
CREATE FOREIGN TABLE fp2 PARTITION OF fp FOR VALUES FROM (10) TO (20) SERVER reaches_srv;`
	identities := `CREATE TABLE pi (id int GENERATED ALWAYS AS IDENTITY, k int) PARTITION BY RANGE (k);
CREATE TABLE pi1 PARTITION OF pi FOR VALUES FROM (0) TO (10);`
	tests := []struct {
		name, before, after, data string
	}{
		{
			name:   "new_partitions_under_new_index",
			before: parted,
			after: parted + `
CREATE INDEX p_id_idx ON p (id);
CREATE TABLE p2 PARTITION OF p FOR VALUES FROM (10) TO (20);
CREATE TABLE q (id int, k int, UNIQUE (k, id)) PARTITION BY LIST (k);
CREATE TABLE q1 PARTITION OF q FOR VALUES IN (1) PARTITION BY RANGE (id);
CREATE TABLE q1a PARTITION OF q1 FOR VALUES FROM (0) TO (10);
CREATE INDEX q_k_idx ON q (k);
CREATE INDEX q_lower_idx ON q ((k + 1)) INCLUDE (id);`,
		},
		{
			name:   "identity_generation",
			before: `CREATE TABLE ia (id int GENERATED ALWAYS AS IDENTITY); CREATE TABLE ib (id int GENERATED BY DEFAULT AS IDENTITY);`,
			after:  `CREATE TABLE ia (id int GENERATED BY DEFAULT AS IDENTITY); CREATE TABLE ib (id int GENERATED ALWAYS AS IDENTITY);`,
		},
		{
			name:   "partitioned_identity_generation",
			before: identities,
			after:  strings.Replace(identities, "ALWAYS", "BY DEFAULT", 1),
		},
		{name: "partition_key_change", before: keyed, after: rekeyed, data: "INSERT INTO pk VALUES (1, 1), (11, 2);"},
		{
			name:   "subpartition_key_change",
			before: keyed,
			after:  strings.Replace(strings.Replace(keyed, "(20) PARTITION BY RANGE (id)", "(20) PARTITION BY LIST (id)", 1), "pk2 FOR VALUES FROM (10) TO (20)", "pk2 FOR VALUES IN (11)", 1),
			data:   "INSERT INTO pk VALUES (1, 1), (11, 2);",
		},
		{name: "partition_key_change_keeps_foreign_partition", before: foreign, after: strings.Replace(foreign, "RANGE (a)", "RANGE (b)", 1)},
		{name: "partition_key_change_back", before: rekeyed, after: keyed, data: "INSERT INTO pk VALUES (1, 1), (11, 2);"},
		{
			name:   "values_in_views",
			before: `CREATE TABLE t (id int);`,
			after: `CREATE TABLE t (id int);
CREATE VIEW v1 AS SELECT * FROM (VALUES (1, 'a'), (2, 'b')) AS x(id, name);
CREATE VIEW v2 AS WITH c(n) AS (VALUES (1), (2.5)) SELECT n FROM c;
CREATE VIEW v6 AS SELECT * FROM (VALUES (2), (1) ORDER BY 1 LIMIT 1) AS x(n);
CREATE VIEW v3 AS SELECT t.id FROM t WHERE t.id IN (SELECT * FROM (VALUES (1), (2)) s(i));
CREATE VIEW v4 AS VALUES (1, 'x'::varchar(3)), (2, NULL) ORDER BY 1 LIMIT 1;
CREATE VIEW v5 AS SELECT t.id, x.l FROM t JOIN (VALUES (1, 'one')) x(i, l) ON x.i = t.id;
CREATE MATERIALIZED VIEW mv AS SELECT * FROM (VALUES (1), (2)) AS x(a);`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, err := loadSQL17(setup + tt.before)
			if err != nil {
				t.Fatalf("loadSQL17(before): %v", err)
			}
			to, err := loadSQL17(setup + tt.after)
			if err != nil {
				t.Fatalf("loadSQL17(after): %v", err)
			}
			migration := GenerateMigration(from, to, Diff(from, to)).SQL()
			migration = strings.ReplaceAll(strings.ReplaceAll(migration, `"public".`, ""), "public.", "")
			migrated, expected := ctr.freshSchema(t), ctr.freshSchema(t)
			ctr.execInSchema(t, migrated, tt.before+"\n"+tt.data)
			if migration != "" {
				ctr.execInSchema(t, migrated, migration)
			}
			ctr.execInSchema(t, expected, tt.after)
			ctr.assertSchemasEqual(t, migrated, expected)
			if got, want := partitioningSnapshot(ctr.ctx, t, ctr.db, migrated), partitioningSnapshot(ctr.ctx, t, ctr.db, expected); got != want {
				t.Errorf("migrated schema differs from the target\ngot:\n%s\nwant:\n%s", got, want)
			}
			if tt.data != "" {
				var rows int
				if err := ctr.db.QueryRowContext(ctr.ctx, fmt.Sprintf("SELECT count(*) FROM %q.pk", migrated)).Scan(&rows); err != nil || rows != 2 {
					t.Errorf("migrated table kept %d rows of 2: %v", rows, err)
				}
			}
		})
	}
}

// TestContainerMetadataMigrationReachesTarget runs MetadataMigration between
// snapshots as sync reports them, whose partitioned indexes are defined ON
// ONLY, and compares the catalogs and what dumpUserCatalog leaves out.
func TestContainerMetadataMigrationReachesTarget(t *testing.T) {
	col := func(name, typ string, identity metadata.ColumnMetadata_IdentityGeneration) *metadata.ColumnMetadata {
		return &metadata.ColumnMetadata{Name: name, Type: typ, IdentityGeneration: identity}
	}
	index := func(table, name, def, parent string) *metadata.IndexMetadata {
		idx := &metadata.IndexMetadata{Name: name, Expressions: []string{"k"}, Type: "btree", Definition: def}
		if parent != "" {
			idx.ParentIndexSchema, idx.ParentIndexName = "public", parent
		}
		return idx
	}
	public := func(s *metadata.SchemaMetadata) *metadata.DatabaseSchemaMetadata {
		s.Name = "public"
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{s}}
	}
	// q is partitioned with an index each partition holds attached.
	q := public(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{
		Name:    "q",
		Columns: []*metadata.ColumnMetadata{col("id", "integer", 0), col("k", "integer", 0)},
		Indexes: []*metadata.IndexMetadata{index("q", "q_k_idx", "CREATE INDEX q_k_idx ON ONLY public.q USING btree (k);", "")},
		Partitions: []*metadata.TablePartitionMetadata{{
			Name: "q1", Type: metadata.TablePartitionMetadata_LIST, Expression: "LIST (k)", Value: "FOR VALUES IN (1)",
			Indexes: []*metadata.IndexMetadata{index("q1", "q1_k_idx", "CREATE INDEX q1_k_idx ON public.q1 USING btree (k);", "q_k_idx")},
		}},
	}}})
	// r keeps its partition and index under another partition key.
	r := func(list bool) *metadata.DatabaseSchemaMetadata {
		part := &metadata.TablePartitionMetadata{
			Name: "r1", Type: metadata.TablePartitionMetadata_RANGE, Expression: "RANGE (k)", Value: "FOR VALUES FROM (0) TO (10)",
			Indexes: []*metadata.IndexMetadata{index("r1", "r1_k_idx", "CREATE INDEX r1_k_idx ON public.r1 USING btree (k);", "r_k_idx")},
		}
		if list {
			part.Type, part.Expression, part.Value = metadata.TablePartitionMetadata_LIST, "LIST (k)", "FOR VALUES IN (1)"
		}
		return public(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{
			Name:       "r",
			Columns:    []*metadata.ColumnMetadata{col("id", "integer", 0), col("k", "integer", 0)},
			Indexes:    []*metadata.IndexMetadata{index("r", "r_k_idx", "CREATE INDEX r_k_idx ON ONLY public.r USING btree (k);", "")},
			Partitions: []*metadata.TablePartitionMetadata{part},
		}}})
	}
	identity := func(changed bool) *metadata.DatabaseSchemaMetadata {
		seq := &metadata.SequenceMetadata{Name: "ib_id_seq", DataType: "integer", Start: "10", MinValue: "1", MaxValue: "2147483647", Increment: "2", CacheSize: "1", OwnerTable: "ib", OwnerColumn: "id"}
		generation := metadata.ColumnMetadata_ALWAYS
		if changed {
			seq.Start, seq.MinValue, seq.MaxValue, seq.Increment, seq.CacheSize, seq.Cycle = "7", "0", "1000", "5", "3", true
			generation = metadata.ColumnMetadata_BY_DEFAULT
		}
		return public(&metadata.SchemaMetadata{
			Tables:    []*metadata.TableMetadata{{Name: "ib", Columns: []*metadata.ColumnMetadata{col("id", "integer", generation)}}},
			Sequences: []*metadata.SequenceMetadata{seq},
		})
	}
	tests := []struct {
		name     string
		from, to *metadata.DatabaseSchemaMetadata
	}{
		{name: "new_partitioned_table_with_index", from: public(&metadata.SchemaMetadata{}), to: q},
		{name: "partition_key_change", from: r(false), to: r(true)},
		{name: "identity_options", from: identity(false), to: identity(true)},
		{name: "identity_options_reverted", from: identity(true), to: identity(false)},
	}

	ctx := context.Background()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			migrated := testcontainer.OpenDatabase(t, testcontainer.Default, "reaches_"+tc.name+"_migrated")
			expected := testcontainer.OpenDatabase(t, testcontainer.Default, "reaches_"+tc.name+"_expected")
			execDefinition(ctx, t, migrated, tc.from)
			execDefinition(ctx, t, expected, tc.to)
			migration, err := MetadataMigration(ctx, tc.from, tc.to, MetadataMigrationOptions{})
			if err != nil {
				t.Fatalf("MetadataMigration: %v", err)
			}
			if _, err := migrated.ExecContext(ctx, migration); err != nil {
				t.Fatalf("migration failed: %v\n%s", err, migration)
			}
			got := dumpUserCatalog(ctx, t, migrated) + "\n" + partitioningSnapshot(ctx, t, migrated, "public")
			want := dumpUserCatalog(ctx, t, expected) + "\n" + partitioningSnapshot(ctx, t, expected, "public")
			if got != want {
				t.Errorf("migrated database differs from the target\nmigration:\n%s\ngot:\n%s\nwant:\n%s", migration, got, want)
			}
		})
	}
}

// partitioningSnapshot lists, for a schema, each relation's partition key
// and bound, each index's validity and parent, each identity column's
// generation, and each sequence's cache, one line per object.
func partitioningSnapshot(ctx context.Context, t *testing.T, db *sql.DB, schema string) string {
	t.Helper()
	rows, err := db.QueryContext(ctx, `
SELECT c.relname || ' ' || coalesce(pg_get_partkeydef(c.oid), '') || ' ' || coalesce(pg_get_expr(c.relpartbound, c.oid), '')
FROM pg_class c WHERE c.relnamespace = $1::regnamespace AND c.relkind IN ('r', 'p')
UNION ALL
SELECT c.relname || ' valid=' || i.indisvalid || ' parent=' || coalesce((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '')
FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid WHERE c.relnamespace = $1::regnamespace
UNION ALL
SELECT c.relname || '.' || a.attname || ' identity=' || a.attidentity::text
FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid WHERE c.relnamespace = $1::regnamespace AND a.attidentity <> ''
UNION ALL
SELECT s.sequencename || ' cache=' || s.cache_size FROM pg_sequences s WHERE s.schemaname = $1
ORDER BY 1`, schema)
	if err != nil {
		t.Fatalf("partitioningSnapshot: %v", err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("partitioningSnapshot scan: %v", err)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
