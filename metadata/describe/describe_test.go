package describe

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/engines"
	"github.com/bytebase/omni/metadata"
)

// renderers are the engine's own. An engine without them gets the plain
// listing.
func renderers(e engine.Kind) analysis.Definitions {
	if definer, ok := engines.Capability[analysis.Definer](e); ok {
		return definer.Definitions()
	}
	return analysis.Definitions{}
}

// definitions returns the text of every object by its schema, name, and
// signature.
func definitions(e engine.Kind, database *metadata.DatabaseSchemaMetadata) map[string]string {
	text := make(map[string]string)
	for _, object := range Objects(e, database, renderers(e)) {
		text[object.Schema+"."+object.Name+object.Signature] = object.Definition()
	}
	return text
}

func TestWithoutARenderer(t *testing.T) {
	t.Parallel()

	text := definitions(engine.Snowflake, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "PUBLIC",
		Tables: []*metadata.TableMetadata{{
			Name: "orders",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "bigint"},
				{Name: "legacy_status", Type: "text", Nullable: true, Comment: "replaced by status"},
			},
			Indexes:     []*metadata.IndexMetadata{{Name: "orders_pkey", Expressions: []string{"id"}, Type: "btree", Unique: true, Primary: true, Visible: true}},
			ForeignKeys: []*metadata.ForeignKeyMetadata{{Name: "orders_customer_fk", Columns: []string{"customer_id"}, ReferencedSchema: "PUBLIC", ReferencedTable: "customers", ReferencedColumns: []string{"id"}}},
			Comment:     "one row per order",
		}},
		Views: []*metadata.ViewMetadata{{Name: "revenue_by_status", Definition: "SELECT count(*) FROM orders"}},
		Sequences: []*metadata.SequenceMetadata{{
			Name: "orders_id_seq", DataType: "bigint", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", CacheSize: "1",
			OwnerTable: "orders", OwnerColumn: "id",
		}},
		EnumTypes: []*metadata.EnumTypeMetadata{{Name: "payment_state", Values: []string{"pending", "paid"}}},
	}}})
	require.Equal(t, strings.Join([]string{
		"TABLE PUBLIC.orders (",
		"  id bigint NOT NULL",
		"  legacy_status text",
		")",
		"",
		"PRIMARY KEY orders_pkey USING btree (id)",
		"",
		"FOREIGN KEY orders_customer_fk (customer_id) REFERENCES PUBLIC.customers (id)",
		"",
		"COMMENT: one row per order",
		"",
		"COMMENT ON COLUMN legacy_status: replaced by status",
	}, "\n"), text["PUBLIC.orders"])
	require.Equal(t, "VIEW PUBLIC.revenue_by_status AS\nSELECT count(*) FROM orders", text["PUBLIC.revenue_by_status"])
	require.Equal(t, "SEQUENCE PUBLIC.orders_id_seq AS bigint START 1 INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 CACHE 1 OWNED BY orders.id", text["PUBLIC.orders_id_seq"])
	require.Equal(t, "ENUM TYPE PUBLIC.payment_state: 'pending', 'paid'", text["PUBLIC.payment_state"])
}

func TestShowsEveryComment(t *testing.T) {
	t.Parallel()

	database := func() *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{
			Schemas: []*metadata.SchemaMetadata{{
				Name: "public",
				Tables: []*metadata.TableMetadata{{
					Name:     "orders",
					Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", Comment: "comment of the column"}},
					Indexes:  []*metadata.IndexMetadata{{Name: "idx_orders", Expressions: []string{"id"}, Type: "btree", Visible: true, Comment: "comment of the index"}},
					Triggers: []*metadata.TriggerMetadata{{Name: "audit", Timing: "AFTER", Event: "UPDATE", Body: "CREATE TRIGGER audit AFTER UPDATE ON public.orders FOR EACH ROW EXECUTE FUNCTION audit()", Comment: "comment of the trigger"}},
					Comment:  "comment of the table",
				}},
				Views:             []*metadata.ViewMetadata{{Name: "v", Definition: "SELECT 1", Comment: "comment of the view"}},
				MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "mv", Definition: "SELECT 1", Comment: "comment of the materialized view"}},
				Functions:         []*metadata.FunctionMetadata{{Name: "f", Definition: "CREATE FUNCTION f() RETURNS int AS $$ SELECT 1 $$", Comment: "comment of the function"}},
				Procedures:        []*metadata.ProcedureMetadata{{Name: "p", Definition: "CREATE PROCEDURE p() AS $$ SELECT 1 $$", Comment: "comment of the procedure"}},
				Sequences:         []*metadata.SequenceMetadata{{Name: "s", DataType: "bigint", Start: "1", Increment: "1", MinValue: "1", MaxValue: "10", CacheSize: "1", Comment: "comment of the sequence"}},
				Events:            []*metadata.EventMetadata{{Name: "e", ExecuteAt: "2030-01-01 00:00:00", Body: "SELECT 1", Comment: "comment of the scheduled event"}},
				Streams:           []*metadata.StreamMetadata{{Name: "st", Definition: "CREATE STREAM st", Comment: "comment of the stream"}},
				Tasks:             []*metadata.TaskMetadata{{Name: "t", Definition: "CREATE TASK t", Comment: "comment of the task"}},
				EnumTypes:         []*metadata.EnumTypeMetadata{{Name: "en", Values: []string{"a"}, Comment: "comment of the enum type"}},
				CompositeTypes: []*metadata.CompositeTypeMetadata{{
					Name:       "ct",
					Attributes: []*metadata.CompositeTypeAttribute{{Name: "a", Type: "int", Comment: "comment of the attribute"}},
					Comment:    "comment of the composite type",
				}},
			}},
			EventTriggers: []*metadata.EventTriggerMetadata{{Name: "et", Event: "sql_drop", Enabled: true, FunctionName: "refuse", Comment: "comment of the event trigger"}},
		}
	}
	comments := []string{
		"column", "index", "trigger", "table", "view", "materialized view", "function", "procedure", "sequence",
		"scheduled event", "stream", "task", "enum type", "attribute", "composite type", "event trigger",
	}
	for _, e := range []engine.Kind{engine.Postgres, engine.MySQL, engine.Snowflake} {
		text := definitions(e, database())
		for _, comment := range comments {
			comment = "comment of the " + comment
			var found []string
			for _, definition := range text {
				if strings.Contains(definition, comment) {
					found = append(found, definition)
				}
			}
			require.Len(t, found, 1, "%s: %s", e, comment)
			require.Regexp(t, "COMMENT[^\n]*"+comment, found[0], "%s: the text is marked as a comment", e)
			require.Equal(t, 1, strings.Count(found[0], comment), "%s: %s is written once", e, comment)
		}
	}
}

func TestMarksACommentThatRepeatsAName(t *testing.T) {
	t.Parallel()

	// Each comment is a text the definition holds for another reason.
	database := func() *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{
			Schemas: []*metadata.SchemaMetadata{{
				Name: "public",
				Tables: []*metadata.TableMetadata{{
					Name:    "orders",
					Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}},
					Indexes: []*metadata.IndexMetadata{{Name: "idx_orders", Expressions: []string{"id"}, Type: "btree", Visible: true, Comment: "id"}},
					Comment: "orders",
				}},
			}},
			EventTriggers: []*metadata.EventTriggerMetadata{{Name: "block_drop", Event: "sql_drop", Enabled: true, FunctionName: "refuse", Comment: "sql_drop"}},
		}
	}
	tests := []struct {
		engine engine.Kind
		object string
		want   []string
	}{
		{engine: engine.Postgres, object: "public.orders", want: []string{`COMMENT ON TABLE "public"."orders" IS 'orders';`, `COMMENT ON INDEX "public"."idx_orders" IS 'id';`}},
		{engine: engine.MySQL, object: "public.orders", want: []string{"COMMENT='orders'", "COMMENT 'id'"}},
		{engine: engine.Snowflake, object: "public.orders", want: []string{"COMMENT: orders", "COMMENT ON INDEX idx_orders: id"}},
		{engine: engine.Postgres, object: ".block_drop", want: []string{"COMMENT: sql_drop"}},
	}
	for _, test := range tests {
		definition := definitions(test.engine, database())[test.object]
		for _, want := range test.want {
			require.Equal(t, 1, strings.Count(definition, want), "%s %s: %q in\n%s", test.engine, test.object, want, definition)
		}
		require.Equal(t, len(test.want), strings.Count(definition, "COMMENT"), "%s %s: no comment twice in\n%s", test.engine, test.object, definition)
	}
}

func TestAddsWhatADumpLeavesOut(t *testing.T) {
	t.Parallel()

	trigger := func(name string, skipDump bool) *metadata.TriggerMetadata {
		return &metadata.TriggerMetadata{
			Name:     name,
			Body:     fmt.Sprintf("CREATE TRIGGER %s AFTER UPDATE ON public.orders FOR EACH ROW EXECUTE FUNCTION %s()", name, name),
			Comment:  "comment of " + name,
			SkipDump: skipDump,
		}
	}
	text := definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "public",
		Tables: []*metadata.TableMetadata{
			{
				// An extension owns the second trigger, so a dump skips it.
				Name:     "orders",
				Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}},
				Triggers: []*metadata.TriggerMetadata{trigger("audit", false), trigger("ts_insert_blocker", true)},
			},
			{
				// The sync user cannot see the columns, and the renderer writes
				// a bare table for it.
				Name:             "payments",
				Indexes:          []*metadata.IndexMetadata{{Name: "idx_payments_order", Expressions: []string{"order_id"}, Type: "btree", Definition: "CREATE INDEX idx_payments_order ON public.payments USING btree (order_id)", Comment: "comment of the index"}},
				ForeignKeys:      []*metadata.ForeignKeyMetadata{{Name: "payments_order_fk", Columns: []string{"order_id"}, ReferencedSchema: "public", ReferencedTable: "orders", ReferencedColumns: []string{"id"}}},
				CheckConstraints: []*metadata.CheckConstraintMetadata{{Name: "payments_amount_check", Expression: "(amount > 0)"}},
				Rules:            []*metadata.RuleMetadata{{Name: "keep_payments", Definition: "CREATE RULE keep_payments AS ON DELETE TO public.payments DO INSTEAD NOTHING"}},
				Triggers:         []*metadata.TriggerMetadata{trigger("audit_payments", false)},
				Partitions: []*metadata.TablePartitionMetadata{{
					Name:       "payments_2026",
					Type:       metadata.TablePartitionMetadata_RANGE,
					Expression: "paid_at",
					Value:      "FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')",
					Indexes:    []*metadata.IndexMetadata{{Name: "payments_2026_order_idx", Expressions: []string{"order_id"}, Type: "btree", Comment: "comment of the partition index"}},
					Subpartitions: []*metadata.TablePartitionMetadata{{
						Name:             "payments_2026_eu",
						Type:             metadata.TablePartitionMetadata_LIST,
						Expression:       "region",
						Value:            "FOR VALUES IN ('eu')",
						CheckConstraints: []*metadata.CheckConstraintMetadata{{Name: "payments_2026_eu_check", Expression: "(region = 'eu')"}},
					}},
				}},
			},
		},
	}}})

	orders := text["public.orders"]
	for _, want := range []string{
		"CREATE TRIGGER audit AFTER UPDATE",
		`COMMENT ON TRIGGER "audit" ON "public"."orders" IS 'comment of audit'`,
		"CREATE TRIGGER ts_insert_blocker AFTER UPDATE",
		"COMMENT ON TRIGGER ts_insert_blocker: comment of ts_insert_blocker",
	} {
		require.Equal(t, 1, strings.Count(orders, want), "%q in\n%s", want, orders)
	}

	payments := text["public.payments"]
	for _, want := range []string{
		"CREATE INDEX idx_payments_order ON public.payments USING btree (order_id)",
		"COMMENT ON INDEX idx_payments_order: comment of the index",
		"FOREIGN KEY payments_order_fk (order_id) REFERENCES public.orders (id)",
		"payments_amount_check",
		"CREATE RULE keep_payments",
		"CREATE TRIGGER audit_payments AFTER UPDATE",
		"comment of audit_payments",
		"PARTITION payments_2026 BY RANGE (paid_at) VALUES FOR VALUES FROM ('2026-01-01') TO ('2027-01-01')",
		"  PARTITION payments_2026_eu BY LIST (region) VALUES FOR VALUES IN ('eu')",
		"ON PARTITION payments_2026:\n  INDEX payments_2026_order_idx USING btree (order_id)",
		"ON PARTITION payments_2026:\n  COMMENT ON INDEX payments_2026_order_idx: comment of the partition index",
		"ON PARTITION payments_2026_eu:\n  CHECK payments_2026_eu_check (region = 'eu')",
	} {
		require.Equal(t, 1, strings.Count(payments, want), "%q in\n%s", want, payments)
	}
}

func TestAddsTheTriggersARendererLeavesOut(t *testing.T) {
	t.Parallel()

	// The trigger body also appears in the table comment, so finding the body
	// in the rendered table does not mean the renderer wrote the trigger.
	text := definitions(engine.MySQL, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:     "orders",
			Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}},
			Comment:  "SET NEW.audit_flag = 1",
			Triggers: []*metadata.TriggerMetadata{{Name: "flag_orders", Timing: "BEFORE", Event: "INSERT", Body: "SET NEW.audit_flag = 1"}},
		}},
	}}})
	definition := text[".orders"]
	require.Contains(t, definition, "COMMENT='SET NEW.audit_flag = 1'")
	require.Contains(t, definition, "TRIGGER flag_orders BEFORE INSERT ON orders\nSET NEW.audit_flag = 1")

	// PostgreSQL writes the indexes of a materialized view, the fallback lists them.
	view := &metadata.MaterializedViewMetadata{
		Name:       "orders_daily",
		Definition: "SELECT 1 AS day",
		Indexes:    []*metadata.IndexMetadata{{Name: "day", Expressions: []string{"day"}, Type: "btree"}},
	}
	for e, want := range map[engine.Kind]string{
		engine.Postgres:  "CREATE INDEX \"day\" ON \"public\".\"orders_daily\" (day);",
		engine.Snowflake: "SELECT 1 AS day\n\nINDEX day USING btree (day)",
	} {
		definition := definitions(e, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:              "public",
			MaterializedViews: []*metadata.MaterializedViewMetadata{view},
		}}})["public.orders_daily"]
		require.Contains(t, definition, want)
		require.Equal(t, 1, strings.Count(definition, "(day)"), "the index is written once: %s", definition)
	}
}

func TestHoldsTheObjectsOfTheDatabase(t *testing.T) {
	t.Parallel()

	text := definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{
		Schemas: []*metadata.SchemaMetadata{{Name: "public"}},
		EventTriggers: []*metadata.EventTriggerMetadata{
			{Name: "block_drop", Event: "sql_drop", Enabled: true, FunctionSchema: "public", FunctionName: "refuse_drop"},
			{Name: "log_ddl", Event: "ddl_command_end", Tags: []string{"CREATE TABLE", "DROP TABLE"}, FunctionSchema: "public", FunctionName: "log_ddl"},
		},
		Extensions: []*metadata.ExtensionMetadata{{Name: "pg_partman", Schema: "partman", Version: "5.0.1", Description: "Manage partitioned tables by time or ID"}},
	})

	require.Equal(t, map[string]string{
		".block_drop":        "EVENT TRIGGER block_drop ON sql_drop EXECUTE FUNCTION public.refuse_drop()",
		".log_ddl":           "EVENT TRIGGER log_ddl ON ddl_command_end WHEN TAG IN (CREATE TABLE, DROP TABLE) EXECUTE FUNCTION public.log_ddl()\nDISABLED",
		"partman.pg_partman": "EXTENSION partman.pg_partman VERSION 5.0.1\n\nCOMMENT: Manage partitioned tables by time or ID",
	}, text)
}

func TestWritesOnlyTheSequenceAttributesSynced(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		engine   engine.Kind
		schema   string
		sequence *metadata.SequenceMetadata
		want     string
	}{
		{
			name:     "a sync that holds no attribute",
			engine:   engine.Oracle,
			schema:   "SHOP",
			sequence: &metadata.SequenceMetadata{Name: "ORDER_SEQ"},
			want:     "SEQUENCE SHOP.ORDER_SEQ\n-- not synced: start, increment",
		},
		{
			name:     "a sync that holds some",
			engine:   engine.Oracle,
			schema:   "SHOP",
			sequence: &metadata.SequenceMetadata{Name: "INVOICE_SEQ", Increment: "10"},
			want:     "SEQUENCE SHOP.INVOICE_SEQ INCREMENT 10\n-- not synced: start",
		},
		{
			name:     "a sync that holds bounds and cycling",
			engine:   engine.TiDB,
			sequence: &metadata.SequenceMetadata{Name: "ticket_seq", Start: "1", Increment: "1", MinValue: "1", MaxValue: "1000", CacheSize: "20", Cycle: true},
			want:     "SEQUENCE ticket_seq START 1 INCREMENT 1 MINVALUE 1 MAXVALUE 1000 CACHE 20 CYCLE",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			text := definitions(tc.engine, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
				Name:      tc.schema,
				Sequences: []*metadata.SequenceMetadata{tc.sequence},
			}}})
			require.Equal(t, map[string]string{tc.schema + "." + tc.sequence.GetName(): tc.want}, text)
		})
	}
}

func TestWritesWhatOnlySnowflakeStates(t *testing.T) {
	t.Parallel()

	require.Equal(t, map[string]string{
		"APP.LOG":  "TABLE APP.LOG (\n  ID NUMBER(38,0)\n)\n\nKIND: TRANSIENT\n\nCHANGE_TRACKING=TRUE\n\nSET TAG APP.T='v'",
		"APP.EXT":  "EXTERNAL TABLE APP.EXT (\n  C VARCHAR\n)\n\nLOCATION=@S/\n\nINCOMPLETE: the sync could not read the definition",
		"APP.DYN":  "TABLE APP.DYN (\n)\n\nKIND: DYNAMIC\n\nQUERY: select 1",
		"APP.CHG":  "STREAM APP.CHG ON EXTERNAL TABLE D.APP.EXT INSERT_ONLY",
		"APP.CSV":  "FILE FORMAT APP.CSV\nTYPE='CSV'",
		"APP.MASK": "create or replace masking policy D.APP.MASK as ()",
	}, definitions(engine.Snowflake, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "APP",
		Tables: []*metadata.TableMetadata{{
			Name:      "LOG",
			Columns:   []*metadata.ColumnMetadata{{Name: "ID", Type: "NUMBER(38,0)", Nullable: true}},
			Snowflake: &metadata.SnowflakeMetadata{Kind: "TRANSIENT", Clauses: []string{"CHANGE_TRACKING=TRUE"}, Attachments: []string{"SET TAG APP.T='v'"}},
		}, {
			Name: "DYN", Snowflake: &metadata.SnowflakeMetadata{Kind: "DYNAMIC", Query: "select 1"},
		}},
		ExternalTables: []*metadata.ExternalTableMetadata{{
			Name: "EXT", Columns: []*metadata.ColumnMetadata{{Name: "C", Type: "VARCHAR", Nullable: true}},
			Snowflake: &metadata.SnowflakeMetadata{Clauses: []string{"LOCATION=@S/"}, Missing: metadata.SnowflakeMetadata_MISSING_NOT_READ},
		}},
		Streams: []*metadata.StreamMetadata{{Name: "CHG", TableName: "D.APP.EXT", SourceType: "External Table", Mode: metadata.StreamMetadata_MODE_INSERT_ONLY}},
		OtherObjects: []*metadata.ObjectMetadata{
			{Type: "FILE FORMAT", Name: "CSV", Clauses: []string{"TYPE='CSV'"}},
			{Type: "MASKING POLICY", Name: "MASK", Definition: "create or replace masking policy D.APP.MASK as ()"},
		},
	}}}))
}

func TestWritesTheClausesSyncedWithoutARenderer(t *testing.T) {
	t.Parallel()

	require.Equal(t, map[string]string{
		".mv":     "MATERIALIZED VIEW mv (\n  k UInt32 NOT NULL\n)\n\nPROJECTION p (SELECT k ORDER BY k)\n\nPARTITION BY k\nTO db.t\n\nQUERY: SELECT 1 AS k",
		".tenant": "ROW POLICY tenant\nON db.t\nTO ALL",
	}, definitions(engine.Snowflake, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name: "mv", Kind: "MATERIALIZED VIEW", Columns: []*metadata.ColumnMetadata{{Name: "k", Type: "UInt32"}},
			Elements: []string{"PROJECTION p (SELECT k ORDER BY k)"}, PartitionBy: "PARTITION BY k", Clauses: []string{"TO db.t"}, Query: "SELECT 1 AS k",
		}},
		OtherObjects: []*metadata.ObjectMetadata{{Type: "ROW POLICY", Name: "tenant", Clauses: []string{"ON db.t", "TO ALL"}}},
	}}}))
}

func TestWritesTheTableFactsSyncedWithoutARenderer(t *testing.T) {
	t.Parallel()

	text := definitions(engine.Snowflake, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:      "orders",
			Engine:    "Aria",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "bigint", IsIdentity: true},
				{Name: "note", Type: "varchar(64)", Nullable: true, CharacterSet: "utf8mb4", Collation: "utf8mb4_bin"},
				{Name: "total_cents", Type: "bigint", Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_STORED, Expression: "total * 100"}},
				{Name: "updated_at", Type: "timestamp", Default: "CURRENT_TIMESTAMP", OnUpdate: "CURRENT_TIMESTAMP"},
				{Name: "shard", Type: "int", Nullable: true, IsInvisible: true},
			},
			Indexes: []*metadata.IndexMetadata{
				{Name: "idx_orders_recent", Expressions: []string{"updated_at", "id"}, Descending: []bool{true, false}, Type: "BTREE"},
				{Name: "idx_orders_note", Expressions: []string{"note"}, KeyLength: []int64{10}, Type: "BTREE"},
			},
			ForeignKeys: []*metadata.ForeignKeyMetadata{{
				Name: "orders_customer_fk", Columns: []string{"customer_id"},
				ReferencedTable: "customers", ReferencedColumns: []string{"id"},
				MatchType: "SIMPLE", OnDelete: "CASCADE", OnUpdate: "RESTRICT",
			}},
		}},
	}}})

	require.Equal(t, strings.Join([]string{
		"TABLE orders (",
		"  id bigint IDENTITY NOT NULL",
		"  note varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin",
		"  total_cents bigint GENERATED ALWAYS AS (total * 100) STORED NOT NULL",
		"  updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP",
		"  shard int INVISIBLE",
		") ENGINE=Aria DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin",
		"",
		"INDEX idx_orders_recent USING BTREE (updated_at DESC, id)",
		"INDEX idx_orders_note USING BTREE (note(10))",
		"",
		"FOREIGN KEY orders_customer_fk (customer_id) REFERENCES customers (id) MATCH SIMPLE ON DELETE CASCADE ON UPDATE RESTRICT",
	}, "\n"), text[".orders"])
}

func TestAMySQLFamilyTableWithoutARenderer(t *testing.T) {
	t.Parallel()

	// The shape the MySQL-family sync gives a table: AUTO_INCREMENT and a NULL
	// default kept in the default, FULLTEXT and SPATIAL as the index type, -1
	// for a part with no prefix, and NONE for the match type. StarRocks has no
	// renderer, so the listing writes it, as it does when a renderer fails.
	text := definitions(engine.StarRocks, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:      "orders",
			Engine:    "InnoDB",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_general_ci",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "bigint", Default: "AUTO_INCREMENT"},
				{Name: "note", Type: "text", Nullable: true, Default: "NULL"},
				{Name: "spot", Type: "point"},
				{Name: "customer_id", Type: "bigint"},
			},
			Indexes: []*metadata.IndexMetadata{
				{Name: "PRIMARY", Expressions: []string{"id"}, KeyLength: []int64{-1}, Type: "BTREE", Unique: true, Primary: true, Visible: true},
				{Name: "ft_note", Expressions: []string{"note"}, KeyLength: []int64{-1}, Type: "FULLTEXT", Visible: true},
				{Name: "sp_spot", Expressions: []string{"spot"}, KeyLength: []int64{32}, Type: "SPATIAL", Visible: true},
				{Name: "idx_note", Expressions: []string{"note"}, KeyLength: []int64{10}, Type: "BTREE", Visible: true},
			},
			ForeignKeys: []*metadata.ForeignKeyMetadata{{
				Name: "orders_customer_fk", Columns: []string{"customer_id"},
				ReferencedTable: "customers", ReferencedColumns: []string{"id"},
				OnDelete: "CASCADE", OnUpdate: "RESTRICT", MatchType: "NONE",
			}},
			Triggers: []*metadata.TriggerMetadata{{Name: "stamp", Timing: "BEFORE", Event: "INSERT", Body: "SET NEW.note = 'new'", SqlMode: "PIPES_AS_CONCAT"}},
		}},
		Functions: []*metadata.FunctionMetadata{{
			Name:              "order_total",
			Definition:        "CREATE FUNCTION order_total(id bigint) RETURNS bigint RETURN id || 0",
			SqlMode:           "PIPES_AS_CONCAT",
			DatabaseCollation: "utf8mb4_general_ci",
		}},
	}}})

	require.Equal(t, strings.Join([]string{
		"TABLE orders (",
		"  id bigint NOT NULL AUTO_INCREMENT",
		"  note text",
		"  spot point NOT NULL",
		"  customer_id bigint NOT NULL",
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci",
		"",
		"PRIMARY KEY PRIMARY USING BTREE (id)",
		"FULLTEXT INDEX ft_note (note)",
		"SPATIAL INDEX sp_spot (spot)",
		"INDEX idx_note USING BTREE (note(10))",
		"",
		"FOREIGN KEY orders_customer_fk (customer_id) REFERENCES customers (id) ON DELETE CASCADE ON UPDATE RESTRICT",
		"",
		"TRIGGER stamp BEFORE INSERT ON orders",
		"SET NEW.note = 'new'",
		"",
		"-- created with sql_mode=PIPES_AS_CONCAT",
	}, "\n"), text[".orders"])
	require.Equal(t, "CREATE FUNCTION order_total(id bigint) RETURNS bigint RETURN id || 0\n\n-- created with sql_mode=PIPES_AS_CONCAT\n\n-- created with database_collation=utf8mb4_general_ci", text[".order_total"])
}

func TestSkipsWhatASyncLeavesEmpty(t *testing.T) {
	t.Parallel()

	// DynamoDB syncs an empty range index for a table with no range key.
	text := definitions(engine.DynamoDB, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:    "sessions",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "S"}},
			Indexes: []*metadata.IndexMetadata{{Name: "id", Expressions: []string{"id"}, Type: "HASH"}, {Type: "RANGE"}},
		}},
	}}})

	require.Equal(t, "TABLE sessions (\n  id S\n)\n\nINDEX id USING HASH (id)", text[".sessions"])
}

func TestNamesTheDisabledRules(t *testing.T) {
	t.Parallel()

	rules := func() []*metadata.RuleMetadata {
		return []*metadata.RuleMetadata{
			{Name: "keep", Event: "DELETE", Action: "NOTHING", IsInstead: true, IsEnabled: true},
			{Name: "paused", Event: "UPDATE", Action: "NOTHING", IsInstead: true},
		}
	}
	for e, disabled := range map[engine.Kind]string{engine.Postgres: `DISABLE RULE "paused";`, engine.Snowflake: "RULE paused DISABLED"} {
		text := definitions(e, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:   "public",
			Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer"}}, Rules: rules()}},
			Views:  []*metadata.ViewMetadata{{Name: "v", Definition: "SELECT 1 AS one", Rules: rules()}},
		}}})
		for _, name := range []string{"public.t", "public.v"} {
			require.Equal(t, 1, strings.Count(text[name], disabled), "%s on %s:\n%s", name, e, text[name])
			require.NotContains(t, text[name], "RULE keep DISABLED", "%s on %s", name, e)
			require.NotContains(t, text[name], `DISABLE RULE "keep"`, "%s on %s", name, e)
		}
	}
}

func TestClaimsNothingAHiveSyncDoesNotRead(t *testing.T) {
	t.Parallel()

	text := definitions(engine.Hive, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:       "events",
			Engine:     "HDFS",
			Columns:    []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}},
			Partitions: []*metadata.TablePartitionMetadata{{Name: "day=2026-10-15"}},
		}},
		ExternalTables: []*metadata.ExternalTableMetadata{{
			Name:        "raw_events",
			Columns:     []*metadata.ColumnMetadata{{Name: "payload", Type: "string"}},
			Hive:        &metadata.HiveTableMetadata{SerdeProperties: map[string]string{"b": "2", "a": "1"}, SkewedAsDirectories: true},
			Layout:      &metadata.TableLayoutMetadata{Distribution: &metadata.DistributionMetadata{Type: "HASH", Columns: []string{"payload"}, Buckets: 2}},
			Location:    "file:/raw",
			SortingKeys: []string{"`payload` DESC"},
			Partitions:  []*metadata.TablePartitionMetadata{{Name: "day=2026-10-15"}},
		}},
	}}})

	require.Equal(t, "TABLE events (\n  id bigint\n)\n\nPARTITION \"day=2026-10-15\"", text[".events"])
	require.Equal(t, "EXTERNAL TABLE raw_events (\n  payload string\n)\n\nLOCATION: file:/raw\nDISTRIBUTION: (TYPE: HASH, COLUMNS: payload, BUCKETS: 2)\nSKEWED AS DIRECTORIES\nSERDE PROPERTIES: 'a'='1', 'b'='2'\n\nSORTING KEY: `payload` DESC\n\nPARTITION \"day=2026-10-15\"", text[".raw_events"])
}

func TestWritesThePartsOfAnEngineWithoutARenderer(t *testing.T) {
	t.Parallel()

	text := definitions(engine.StarRocks, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:        "totals",
			Columns:     []*metadata.ColumnMetadata{{Name: "v", Type: "bigint", Nullable: true, Clauses: []string{"SUM"}}},
			Indexes:     []*metadata.IndexMetadata{{Name: "g", Type: "NGRAMBF", Expressions: []string{"v"}, Options: []string{"gram_num=4"}}},
			Clauses:     []string{"AGGREGATE KEY(`k`)", "DISTRIBUTED BY HASH(`k`)"},
			PartitionBy: "PARTITION BY RANGE(`k`)",
		}},
		Views:             []*metadata.ViewMetadata{{Name: "v", Definition: "SELECT 1", SqlSecurity: "INVOKER", SecurityBarrier: true}},
		MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "mv", Definition: "SELECT 1", Refresh: "ASYNC"}},
	}}})

	require.Equal(t, "TABLE totals (\n  v bigint SUM\n)\n\nPARTITION BY RANGE(`k`)\nAGGREGATE KEY(`k`)\nDISTRIBUTED BY HASH(`k`)\n\nINDEX g USING NGRAMBF (v) OPTIONS: gram_num=4", text[".totals"])
	require.Equal(t, "VIEW v AS\nSELECT 1\n\nSQL SECURITY: INVOKER\nSECURITY BARRIER", text[".v"])
	require.Equal(t, "MATERIALIZED VIEW mv AS\nSELECT 1\n\nREFRESH: ASYNC", text[".mv"])
}

func TestReadsHowEachSyncStoresAFact(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		engine engine.Kind
		table  *metadata.TableMetadata
		want   string
	}{
		{
			name:   "NULL stored for a column without a default",
			engine: engine.BigQuery,
			table:  &metadata.TableMetadata{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "note", Type: "STRING", Nullable: true, Default: "NULL"}}},
			want:   "TABLE t (\n  note STRING\n)",
		},
		{
			name:   "index options an older sync kept as the definition",
			engine: engine.Cassandra,
			table: &metadata.TableMetadata{
				Name:    "t",
				Columns: []*metadata.ColumnMetadata{{Name: "email", Type: "text", Nullable: true}},
				Indexes: []*metadata.IndexMetadata{{Name: "t_email_idx", Type: "COMPOSITES", Definition: `{"target": "email"}`}},
			},
			want: "TABLE t (\n  email text\n)\n\nINDEX t_email_idx USING COMPOSITES OPTIONS {\"target\": \"email\"}",
		},
		{
			name:   "index clauses",
			engine: engine.Cassandra,
			table: &metadata.TableMetadata{
				Name:    "t",
				Columns: []*metadata.ColumnMetadata{{Name: "email", Type: "text", Nullable: true}},
				Indexes: []*metadata.IndexMetadata{{Name: "i", Type: "btree", Expressions: []string{"email"}, StoringColumns: []string{"a", "b"}, Clauses: []string{"NULLS NOT DISTINCT"}, Options: []string{"fillfactor=70"}, Predicate: "a > 0"}},
			},
			want: "TABLE t (\n  email text\n)\n\nINDEX i USING btree (email) STORING COLUMNS: a, b, CLAUSES: NULLS NOT DISTINCT, OPTIONS: fillfactor=70, PREDICATE: a > 0",
		},
		{
			name:   "synchronous materialized view",
			engine: engine.Doris,
			table: &metadata.TableMetadata{
				Name:    "t",
				Columns: []*metadata.ColumnMetadata{{Name: "k", Type: "int", Nullable: true}},
				Indexes: []*metadata.IndexMetadata{{Name: "mv", Type: "MATERIALIZED VIEW", Clauses: []string{"AS SELECT k FROM t"}}},
			},
			want: "TABLE t (\n  k int\n)\n\nINDEX mv USING MATERIALIZED VIEW CLAUSES: AS SELECT k FROM t",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			text := definitions(tc.engine, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
				Tables: []*metadata.TableMetadata{tc.table},
			}}})
			require.Equal(t, tc.want, text[".t"])
		})
	}
}

func TestTheSchemaTaskAndAttributeFactsSynced(t *testing.T) {
	t.Parallel()

	text := definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{
		{
			Name:    "billing",
			Owner:   "billing_owner",
			Comment: "invoices and payments",
			CompositeTypes: []*metadata.CompositeTypeMetadata{{
				Name:       "address",
				Attributes: []*metadata.CompositeTypeAttribute{{Name: "city", Type: "text", Collation: `"C"`}, {Name: "zip", Type: "text"}},
			}},
		},
		{Name: "plain"},
	}})

	require.Equal(t, "SCHEMA billing OWNER billing_owner\n\nCOMMENT: invoices and payments", text[".billing"])
	require.Contains(t, text["billing.address"], `city text COLLATE "C", zip text`)

	require.NotContains(t, text, ".plain", "a schema with no owner or comment is not an object")

	text = definitions(engine.Snowflake, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "PUBLIC",
		Tasks: []*metadata.TaskMetadata{
			{Name: "refresh", Schedule: "5 MINUTE", Clauses: []string{"USER_TASK_TIMEOUT_MS=1000"}, Body: "CALL refresh()", State: metadata.TaskMetadata_STATE_SUSPENDED},
			{Name: "unknown", Definition: "CREATE TASK unknown AS SELECT 1"},
		},
	}}})
	require.Equal(t, "TASK PUBLIC.refresh\n\nSCHEDULE: 5 MINUTE\n\nUSER_TASK_TIMEOUT_MS=1000\n\nAS CALL refresh()\n\nSTATE: suspended", text["PUBLIC.refresh"])
	require.Equal(t, "CREATE TASK unknown AS SELECT 1", text["PUBLIC.unknown"])

	text = definitions(engine.MongoDB, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Views: []*metadata.ViewMetadata{{Name: "adults", Mongodb: &metadata.MongoDBViewMetadata{ViewOn: "users", Pipeline: `[{"$match":{}}]`}}},
	}}})
	require.Equal(t, "VIEW adults ON users\n\nPIPELINE: [{\"$match\":{}}]", text[".adults"])
}

func TestTheFactsOutsideTheDefinition(t *testing.T) {
	t.Parallel()

	owned := func() *metadata.TableMetadata {
		return &metadata.TableMetadata{
			Name:           "orders",
			Owner:          "app_owner",
			SortingKeys:    []string{"created_at", "id"},
			ShardingInfo:   "SHARD_ROW_ID_BITS=4",
			PrimaryKeyType: "CLUSTERED",
			Columns:        []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}},
		}
	}
	// A renderer that writes the owner writes it once; otherwise it is a line of its own.
	text := definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: []*metadata.TableMetadata{owned()}}}})
	require.Equal(t, 1, strings.Count(text["public.orders"], "app_owner"), text["public.orders"])

	text = definitions(engine.Snowflake, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:   "PUBLIC",
		Tables: []*metadata.TableMetadata{owned()},
		Streams: []*metadata.StreamMetadata{
			{Name: "order_changes", Definition: "CREATE STREAM order_changes ON TABLE orders", Owner: "etl", Stale: true},
			{Name: "fresh_changes", Definition: "CREATE STREAM fresh_changes ON TABLE orders"},
		},
		Tasks:          []*metadata.TaskMetadata{{Name: "refresh", Definition: "CREATE TASK refresh AS SELECT 1", Owner: "etl"}},
		ExternalTables: []*metadata.ExternalTableMetadata{{Name: "raw", ExternalServerName: "lake", ExternalDatabaseName: "landing", Columns: []*metadata.ColumnMetadata{{Name: "payload", Type: "variant", Nullable: true}}}},
	}}})
	for _, want := range []string{"OWNER: app_owner", "SORTING KEY: created_at, id", "SHARDING: SHARD_ROW_ID_BITS=4", "PRIMARY KEY TYPE: CLUSTERED"} {
		require.Contains(t, text["PUBLIC.orders"], want)
	}
	require.Equal(t, "CREATE STREAM order_changes ON TABLE orders\n\nOWNER: etl\n\nSTALE: the stream can no longer return the changes since its offset", text["PUBLIC.order_changes"])
	require.Equal(t, "CREATE STREAM fresh_changes ON TABLE orders", text["PUBLIC.fresh_changes"])
	require.Equal(t, "CREATE TASK refresh AS SELECT 1\n\nOWNER: etl", text["PUBLIC.refresh"])
	require.Equal(t, "EXTERNAL TABLE PUBLIC.raw ON SERVER lake DATABASE landing (\n  payload variant\n)", text["PUBLIC.raw"])

	text = definitions(engine.MySQL, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Events: []*metadata.EventMetadata{{
			Name:                 "purge",
			Definer:              "root@%",
			IntervalValue:        "1:30",
			IntervalField:        "HOUR_MINUTE",
			Starts:               "2026-10-15 00:00:00",
			Ends:                 "2027-10-15 00:00:00",
			OnCompletionPreserve: true,
			Status:               metadata.EventMetadata_STATUS_DISABLED,
			Body:                 "DELETE FROM logs",
			TimeZone:             "+08:00",
			SqlMode:              "ANSI_QUOTES",
		}},
	}}})
	require.Equal(t, "EVENT purge EVERY 1:30 HOUR_MINUTE STARTS 2026-10-15 00:00:00 ENDS 2027-10-15 00:00:00 ON COMPLETION PRESERVE DISABLED\nDELETE FROM logs\n\nDEFINER: root@%\n\n-- created with sql_mode=ANSI_QUOTES, time_zone=+08:00", text[".purge"])
}

func TestTheFactsARendererLeavesOut(t *testing.T) {
	t.Parallel()

	read := func(e engine.Kind, schema *metadata.SchemaMetadata, name string) string {
		t.Helper()
		text := definitions(e, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{schema}})
		require.Len(t, text, 1)
		for _, definition := range text {
			return definition
		}
		return ""
	}

	// MySQL's routine renderer writes the session settings but not the database collation.
	routine := read(engine.MySQL, &metadata.SchemaMetadata{Functions: []*metadata.FunctionMetadata{{
		Name: "total", Definition: "CREATE FUNCTION total() RETURNS int RETURN 1", SqlMode: "ANSI_QUOTES", DatabaseCollation: "utf8mb4_bin",
	}}}, "total")
	require.Equal(t, 1, strings.Count(routine, "utf8mb4_bin"), routine)
	require.Equal(t, 1, strings.Count(routine, "ANSI_QUOTES"), routine)

	// An invisible index is named where the sync reads visibility, and never elsewhere.
	indexed := func() *metadata.SchemaMetadata {
		return &metadata.SchemaMetadata{Name: "APP", Tables: []*metadata.TableMetadata{{
			Name:    "ORDERS",
			Columns: []*metadata.ColumnMetadata{{Name: "ID", Type: "NUMBER"}},
			Indexes: []*metadata.IndexMetadata{
				{Name: "ORDERS_ID", Expressions: []string{"ID"}, Type: "NORMAL", Visible: true},
				{Name: "ORDERS_HIDDEN", Expressions: []string{"ID"}, Type: "NORMAL"},
			},
		}}}
	}
	oracle := read(engine.Oracle, indexed(), "ORDERS")
	require.Contains(t, oracle, "CREATE TABLE", "rendered by the Oracle renderer")
	require.Contains(t, oracle, `"ORDERS_HIDDEN" ON "ORDERS" ("ID" ASC) INVISIBLE`)
	require.Equal(t, 1, strings.Count(oracle, "INVISIBLE"), oracle)
	require.NotContains(t, read(engine.Postgres, indexed(), "ORDERS"), "INVISIBLE")

	// SQL Server holds a column default in a constraint a change drops by name.
	mssql := read(engine.MSSQL, &metadata.SchemaMetadata{Name: "dbo", Tables: []*metadata.TableMetadata{{
		Name:    "orders",
		Columns: []*metadata.ColumnMetadata{{Name: "status", Type: "int", Default: "((0))", DefaultConstraintName: "DF_orders_status"}},
	}}}, "orders")
	require.Contains(t, mssql, "CREATE TABLE", "rendered by the SQL Server renderer")
	require.Equal(t, 1, strings.Count(mssql, "DF_orders_status"), mssql)
}

func TestTheSequencePositionAtSync(t *testing.T) {
	t.Parallel()

	for _, e := range []engine.Kind{engine.Postgres, engine.Oracle} {
		text := definitions(e, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:      "app",
			Sequences: []*metadata.SequenceMetadata{{Name: "order_id_seq", DataType: "integer", Start: "1", Increment: "1", MaxValue: "2147483647", LastValue: "2147483000"}},
		}}})
		require.Equal(t, 1, strings.Count(text["app.order_id_seq"], "LAST VALUE AT SYNC: 2147483000"), "%s: %s", e, text["app.order_id_seq"])
	}
}

func TestShowsOnlyTheStatisticsTheSyncReads(t *testing.T) {
	t.Parallel()

	table := func(rows int64) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: "t", RowCount: rows, Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}}
	}
	statisticsOn := func(e engine.Kind, database *metadata.DatabaseSchemaMetadata) *Statistics {
		return Objects(e, database, analysis.Definitions{})[0].Statistics
	}
	database := func(rows int64) *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "s", Tables: []*metadata.TableMetadata{table(rows)}}}}
	}
	rows := int64(100)
	// SQL Server syncs the row count alone, so its sizes are not shown as 0.
	require.Equal(t, &Statistics{Rows: &rows}, statisticsOn(engine.MSSQL, database(100)))
	// An engine whose sync reads no statistics shows a value only when it is not 0.
	require.Nil(t, statisticsOn(engine.Cassandra, database(0)))
	require.Equal(t, &Statistics{Rows: &rows}, statisticsOn(engine.Cassandra, database(100)))
	// Hive syncs the row count and the data size.
	zero := int64(0)
	require.Equal(t, &Statistics{Rows: &zero, DataBytes: &zero}, statisticsOn(engine.Hive, database(0)))
	// Redshift writes 0 for the sizes, and a datashare database reads nothing.
	require.Equal(t, &Statistics{Rows: &zero}, statisticsOn(engine.Redshift, database(0)))
	datashare := &metadata.DatabaseSchemaMetadata{Datashare: true, Schemas: []*metadata.SchemaMetadata{{Name: "s", Tables: []*metadata.TableMetadata{table(0)}}}}
	require.Nil(t, statisticsOn(engine.Redshift, datashare))
}

func TestMarksTheObjectsAnExtensionOwns(t *testing.T) {
	t.Parallel()

	text := definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "public",
		Tables: []*metadata.TableMetadata{
			{Name: "spatial_ref_sys", SkipDump: true, Columns: []*metadata.ColumnMetadata{{Name: "srid", Type: "integer"}}},
			{Name: "orders", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "integer"}}},
		},
		Views:     []*metadata.ViewMetadata{{Name: "geometry_columns", Definition: "SELECT 1", SkipDump: true}},
		Functions: []*metadata.FunctionMetadata{{Name: "postgis_version", Signature: "postgis_version()", Definition: "CREATE FUNCTION public.postgis_version() RETURNS text LANGUAGE c AS '$libdir/postgis'", SkipDump: true}},
	}}})
	const mark = "MEMBER OF AN EXTENSION"
	for _, name := range []string{"public.spatial_ref_sys", "public.geometry_columns", "public.postgis_versionpostgis_version()"} {
		require.Equal(t, 1, strings.Count(text[name], mark), "%s:\n%s", name, text[name])
	}
	require.NotContains(t, text["public.orders"], mark)

	// The database-level and table-level objects an extension owns are marked too.
	text = definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{
		EventTriggers: []*metadata.EventTriggerMetadata{{Name: "ddl_guard", Event: "ddl_command_end", FunctionSchema: "public", FunctionName: "guard", Enabled: true, SkipDump: true}},
		Schemas: []*metadata.SchemaMetadata{{
			Name:     "topology",
			SkipDump: true,
			Tables: []*metadata.TableMetadata{{
				Name:     "layer",
				Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "integer"}},
				Triggers: []*metadata.TriggerMetadata{{Name: "layer_integrity", Body: "CREATE TRIGGER layer_integrity BEFORE UPDATE ON topology.layer FOR EACH ROW EXECUTE FUNCTION topology.check()", SkipDump: true}},
			}},
		}},
	})
	for _, name := range []string{".ddl_guard", ".topology", "topology.layer"} {
		require.Equal(t, 1, strings.Count(text[name], mark), "%s:\n%s", name, text[name])
	}
}

func TestKeepsEachEnumLabelWhole(t *testing.T) {
	t.Parallel()

	text := definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:      "public",
		EnumTypes: []*metadata.EnumTypeMetadata{{Name: "state", Values: []string{"pending,review", "done", "it's done"}}},
	}}})
	require.Equal(t, "ENUM TYPE public.state: 'pending,review', 'done', 'it''s done'", text["public.state"])
}

func TestKeepsEachNameInAListWhole(t *testing.T) {
	t.Parallel()

	require.Equal(t, "order_id", ident("order_id"))
	require.Equal(t, "订单", ident("订单"))
	require.Equal(t, `"a, b"`, ident("a, b"))
	require.Equal(t, `"say ""hi"""`, ident(`say "hi"`))
	require.Equal(t, `"2fa"`, ident("2fa"))

	text := definitions(engine.Snowflake, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "a, b", Type: "int"}},
			ForeignKeys: []*metadata.ForeignKeyMetadata{{
				Name: "fk", Columns: []string{"a, b"}, ReferencedTable: "u", ReferencedColumns: []string{"id", "x, y"},
			}},
		}},
	}}})
	require.Contains(t, text[".t"], "TABLE t (\n  \"a, b\" int NOT NULL\n)")
	require.Contains(t, text[".t"], `FOREIGN KEY fk ("a, b") REFERENCES u (id, "x, y")`)
}

func TestWritesPeriodForATemporalForeignKey(t *testing.T) {
	t.Parallel()

	// A PostgreSQL 18 foreign key that uses PERIOD, onto a table the schema
	// does not hold: the renderer writes PERIOD from the key's own field, and
	// so does the plain listing a renderer's failure falls back to.
	key := &metadata.ForeignKeyMetadata{
		Name: "r_fk", Columns: []string{"id", "valid_at"},
		ReferencedSchema: "public", ReferencedTable: "t", ReferencedColumns: []string{"id", "valid_at"},
		MatchType: "SIMPLE", OnDelete: "NO ACTION", OnUpdate: "NO ACTION", Period: true,
	}
	text := definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "public",
		Tables: []*metadata.TableMetadata{{
			Name:        "r",
			Columns:     []*metadata.ColumnMetadata{{Name: "id", Type: "int4range"}, {Name: "valid_at", Type: "daterange"}},
			ForeignKeys: []*metadata.ForeignKeyMetadata{key},
		}},
	}}})
	require.Contains(t, text["public.r"], `FOREIGN KEY ("id", PERIOD "valid_at")`)
	require.Contains(t, text["public.r"], `REFERENCES "public"."t" ("id", PERIOD "valid_at")`)
	require.Equal(t, "FOREIGN KEY r_fk (id, PERIOD valid_at) REFERENCES public.t (id, PERIOD valid_at) MATCH SIMPLE ON DELETE NO ACTION ON UPDATE NO ACTION",
		plainForeignKeys([]*metadata.ForeignKeyMetadata{key}))
}

func TestQuotesAnIndexedColumnButNotAnExpression(t *testing.T) {
	t.Parallel()

	text := definitions(engine.StarRocks, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "a, b", Type: "int"}, {Name: "email", Type: "varchar(64)"}},
			Indexes: []*metadata.IndexMetadata{
				{Name: "by_ab", Expressions: []string{"a, b"}, KeyLength: []int64{-1}, Type: "BTREE", Visible: true},
				{Name: "by_email", Expressions: []string{"lower(email)"}, KeyLength: []int64{-1}, Type: "BTREE", Visible: true},
			},
		}},
	}}})
	require.Contains(t, text[".t"], `INDEX by_ab USING BTREE ("a, b")`)
	require.Contains(t, text[".t"], "INDEX by_email USING BTREE (lower(email))")
}

func TestListsTheColumnsOfAViewWithAHiddenDefinition(t *testing.T) {
	t.Parallel()

	columns := func() []*metadata.ColumnMetadata {
		return []*metadata.ColumnMetadata{{Name: "order_id", Type: "int"}, {Name: "total", Type: "decimal(10,2)"}}
	}
	for e, definition := range map[engine.Kind]string{
		engine.MSSQL:     "-- The definition of this view is encrypted.",
		engine.Snowflake: "",
	} {
		text := definitions(e, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:  "app",
			Views: []*metadata.ViewMetadata{{Name: "order_totals", Definition: definition, Columns: columns()}},
		}}})
		require.Equal(t, 1, strings.Count(text["app.order_totals"], "COLUMNS:\n  order_id int\n  total decimal(10,2)"), "%s:\n%s", e, text["app.order_totals"])
	}
}

func TestTheDatabaseLinks(t *testing.T) {
	t.Parallel()

	text := definitions(engine.Oracle, &metadata.DatabaseSchemaMetadata{
		Name:            "ORCL",
		LinkedDatabases: []*metadata.LinkedDatabaseMetadata{{Name: "REPORTING.EXAMPLE.COM", Username: "REPORTER", Host: "reporting-db:1521/RPT"}},
		Schemas:         []*metadata.SchemaMetadata{{Name: "APP"}},
	})
	require.Equal(t, `DATABASE LINK "REPORTING.EXAMPLE.COM" CONNECT TO REPORTER USING 'reporting-db:1521/RPT'`, text[".REPORTING.EXAMPLE.COM"])
}

func TestObjects(t *testing.T) {
	t.Parallel()

	rendered := 0
	objects := Objects(engine.Postgres, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:  "app",
		Owner: "app_owner",
		Functions: []*metadata.FunctionMetadata{
			{Name: "total", Signature: "total(int)", Definition: "CREATE FUNCTION total(int)"},
			{Name: "total", Signature: "total(text)", Definition: "CREATE FUNCTION total(text)"},
		},
	}}}, analysis.Definitions{Function: func(_ string, function *metadata.FunctionMetadata) (string, error) {
		rendered++
		return function.GetDefinition(), nil
	}})
	require.Len(t, objects, 3)
	require.Equal(t, "app", objects[0].SchemaName(), "a schema is in itself")
	require.Empty(t, objects[0].Schema)
	require.Equal(t, "app", objects[1].SchemaName())
	require.Equal(t, "total(int)", objects[1].Signature)
	require.Zero(t, rendered, "a definition is built on its first use")
	require.Equal(t, "CREATE FUNCTION total(text)", objects[2].Definition())
	require.Equal(t, objects[2].Definition(), objects[2].Definition())
	require.Equal(t, 1, rendered)
}

func TestWritesNotNullConstraints(t *testing.T) {
	t.Parallel()

	// PostgreSQL 18's NOT NULL constraints: the renderer writes a name other
	// than the default, NO INHERIT and NOT VALID itself, and the plain
	// listing a renderer's failure falls back to states the same, leaving
	// out the default name and a constraint the table only inherits.
	columns := []*metadata.ColumnMetadata{
		{Name: "a", Type: "integer", NotNullConstraintName: "t_a_not_null"},
		{Name: "b", Type: "integer", NotNullConstraintName: "b_nn"},
		{Name: "c", Type: "integer", NotNullConstraintName: "t_c_not_null", NotNullNoInherit: true},
		{Name: "d", Type: "integer", NotNullConstraintName: "d_nn", NotNullNotValidated: true},
		{Name: "e", Type: "integer", NotNullConstraintName: "p_e_not_null", NotNullInherited: true},
	}
	text := definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:   "public",
		Tables: []*metadata.TableMetadata{{Name: "t", Columns: columns}},
	}}})
	require.Contains(t, text["public.t"], `"a" integer NOT NULL,`)
	require.Contains(t, text["public.t"], `"b" integer CONSTRAINT "b_nn" NOT NULL,`)
	require.Contains(t, text["public.t"], `"c" integer NOT NULL NO INHERIT,`)
	require.Contains(t, text["public.t"], `ADD CONSTRAINT "d_nn" NOT NULL "d" NOT VALID`)
	require.NotContains(t, text["public.t"], "ON COLUMN")
	require.Equal(t, "NOT NULL CONSTRAINT b_nn ON COLUMN b\nNOT NULL CONSTRAINT t_c_not_null ON COLUMN c NO INHERIT\nNOT NULL CONSTRAINT d_nn ON COLUMN d NOT VALID",
		notNullConstraints("t", columns))

	// A comment on a NOT NULL constraint, and a partition's NOT NULL
	// constraints, which TablePartitionMetadata lists apart from its table's
	// columns: the renderer writes them, and the plain listing states the
	// comments and the constraints a partition does not take from its table
	// as they are.
	parted := []*metadata.ColumnMetadata{
		{Name: "a", Type: "integer", NotNullConstraintName: "p_a_not_null", NotNullConstraintComment: "parent"},
		{Name: "b", Type: "integer", Nullable: true},
		{Name: "d", Type: "integer", NotNullConstraintName: "p_d_nv", NotNullNotValidated: true},
	}
	partition := &metadata.TablePartitionMetadata{
		Name: "p1", Type: metadata.TablePartitionMetadata_LIST, Expression: "LIST (a)", Value: "FOR VALUES IN (1)",
		NotNullConstraints: []*metadata.NotNullConstraintMetadata{
			{Column: "a", Name: "p_a_not_null", Comment: "copy"},
			{Column: "b", Name: "p1_b_own", NoInherit: true},
			{Column: "d", Name: "p_d_nv"},
		},
	}
	text = definitions(engine.Postgres, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:   "public",
		Tables: []*metadata.TableMetadata{{Name: "p", Columns: parted, Partitions: []*metadata.TablePartitionMetadata{partition}}},
	}}})
	require.Contains(t, text["public.p"], `COMMENT ON CONSTRAINT "p_a_not_null" ON "public"."p" IS 'parent';`)
	require.Contains(t, text["public.p"], `COMMENT ON CONSTRAINT "p_a_not_null" ON "public"."p1" IS 'copy';`)
	require.Contains(t, text["public.p"], `"b" integer CONSTRAINT "p1_b_own" NOT NULL NO INHERIT`)
	require.Contains(t, text["public.p"], `"d" integer CONSTRAINT "p_d_nv" NOT NULL`)
	require.NotContains(t, text["public.p"], "ON PARTITION")
	require.Equal(t, "COMMENT ON CONSTRAINT p_a_not_null: parent", notNullConstraintComments(parted))
	require.Equal(t, "NOT NULL CONSTRAINT p1_b_own ON COLUMN b NO INHERIT\nNOT NULL CONSTRAINT p_d_nv ON COLUMN d",
		partitionNotNullConstraints(partition.GetNotNullConstraints(), parted))
	require.Equal(t, "COMMENT ON CONSTRAINT p_a_not_null: copy", partitionNotNullComments(partition.GetNotNullConstraints()))
}
