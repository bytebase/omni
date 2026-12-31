package catalog_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/enginetest/tape"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/catalog"
	"github.com/bytebase/omni/mssql/driver"
	"github.com/bytebase/omni/mssql/internal/testcontainer"
)

// TestMain accounts for this package's tapes and removes the SQL Server a
// recording started.
func TestMain(m *testing.M) {
	code := tape.Main(m)
	testcontainer.Terminate()
	os.Exit(code)
}

// fidelityCase is one schema definition that must survive a trip through a real
// SQL Server: the server stores it, the driver syncs it, the catalog renders it,
// the server runs that rendering, and the catalog renders the same definition
// again.
type fidelityCase struct {
	name string
	sql  string
}

func fidelityCases() []fidelityCase {
	return []fidelityCase{
		{
			name: "columns-keys-constraints",
			sql: `CREATE SCHEMA [fid_cols];
GO
CREATE TABLE [fid_cols].[customers] (
    [id] INT NOT NULL,
    [name] NVARCHAR(100) NOT NULL,
    [email] NVARCHAR(255) NULL,
    [created_at] DATETIME2(3) NOT NULL CONSTRAINT [DF_customers_created_at] DEFAULT (SYSUTCDATETIME()),
    [balance] DECIMAL(12,2) NOT NULL CONSTRAINT [DF_customers_balance] DEFAULT (0),
    CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
);
GO
CREATE TABLE [fid_cols].[orders] (
    [id] INT IDENTITY(1,1) NOT NULL,
    [customer_id] INT NOT NULL,
    [status] VARCHAR(20) COLLATE Latin1_General_CS_AS NOT NULL,
    [note] NVARCHAR(50) NULL,
    [total] MONEY NOT NULL CONSTRAINT [DF_orders_total] DEFAULT (0),
    CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
    CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
    CONSTRAINT [CK_orders_total] CHECK ([total] >= 0),
    CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE
);
GO
CREATE NONCLUSTERED INDEX [IX_orders_note] ON [fid_cols].[orders] ([note] DESC, [status] ASC);
GO
CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON [fid_cols].[orders] ([status] ASC, [id] DESC);
GO
`,
		},
		{
			name: "views-functions-procedures-sequences",
			sql: `CREATE SCHEMA [fid_routines];
GO
CREATE TABLE [fid_routines].[items] (
    [id] INT NOT NULL,
    [name] NVARCHAR(100) NOT NULL,
    CONSTRAINT [PK_items] PRIMARY KEY ([id])
);
GO
CREATE VIEW [fid_routines].[v_items] AS
SELECT [id], [name] FROM [fid_routines].[items];
GO
CREATE VIEW [fid_routines].[v_item_names] AS
SELECT [name] FROM [fid_routines].[v_items];
GO
CREATE FUNCTION [fid_routines].[item_name] (@id INT)
RETURNS NVARCHAR(100)
AS
BEGIN
    RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
END
GO
CREATE PROCEDURE [fid_routines].[get_items]
AS
BEGIN
    SELECT [id], [name] FROM [fid_routines].[items];
END
GO
CREATE SEQUENCE [fid_routines].[item_seq] AS BIGINT;
GO
`,
		},
		{
			name: "cross-schema",
			sql: `CREATE SCHEMA [fid_a];
GO
CREATE SCHEMA [fid_b];
GO
CREATE TABLE [fid_a].[parents] (
    [id] INT NOT NULL,
    CONSTRAINT [PK_parents] PRIMARY KEY ([id])
);
GO
CREATE TABLE [fid_b].[children] (
    [id] INT NOT NULL,
    [parent_id] INT NOT NULL,
    CONSTRAINT [PK_children] PRIMARY KEY ([id]),
    CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON UPDATE NO ACTION
);
GO
`,
		},
		{
			name: "transitive-early-functions",
			sql: `CREATE SCHEMA [fid_trans_fn];
GO
CREATE FUNCTION [fid_trans_fn].[inner_value]()
RETURNS INT
AS
BEGIN
    RETURN 1
END
GO
CREATE FUNCTION [fid_trans_fn].[outer_value]()
RETURNS INT
AS
BEGIN
    RETURN [fid_trans_fn].[inner_value]()
END
GO
CREATE TABLE [fid_trans_fn].[items] (
    [id] INT NOT NULL,
    [v] INT NOT NULL CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()),
    CONSTRAINT [PK_items] PRIMARY KEY ([id])
);
GO
`,
		},
		{
			name: "schemabound-function-prerequisite-table",
			sql: `CREATE SCHEMA [fid_sb_fn];
GO
CREATE TABLE [fid_sb_fn].[lookup] (
    [id] INT NOT NULL,
    CONSTRAINT [PK_lookup] PRIMARY KEY ([id])
);
GO
CREATE FUNCTION [fid_sb_fn].[lookup_value]()
RETURNS INT
WITH SCHEMABINDING
AS
BEGIN
    RETURN (SELECT ISNULL(MAX([id]), 0) FROM [fid_sb_fn].[lookup])
END
GO
CREATE TABLE [fid_sb_fn].[items] (
    [id] INT NOT NULL,
    [v] INT NOT NULL CONSTRAINT [DF_items_v] DEFAULT ([fid_sb_fn].[lookup_value]()),
    CONSTRAINT [PK_items] PRIMARY KEY ([id])
);
GO
`,
		},
		{
			name: "indexed-view",
			sql: `CREATE SCHEMA [fid_iv];
GO
CREATE TABLE [fid_iv].[orders] (
    [id] INT NOT NULL,
    [customer_id] INT NOT NULL,
    [total] MONEY NOT NULL,
    CONSTRAINT [PK_orders] PRIMARY KEY ([id])
);
GO
CREATE VIEW [fid_iv].[customer_totals] WITH SCHEMABINDING AS
SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
FROM [fid_iv].[orders]
GROUP BY [customer_id];
GO
CREATE UNIQUE CLUSTERED INDEX [UX_customer_totals] ON [fid_iv].[customer_totals] ([customer_id] ASC);
GO
CREATE NONCLUSTERED INDEX [IX_customer_totals_count] ON [fid_iv].[customer_totals] ([order_count] DESC) INCLUDE ([total]);
GO
`,
		},
		{
			name: "temporal-sparse-compression",
			sql: `CREATE SCHEMA [fid_tmp];
GO
CREATE SCHEMA [fid_tmp_hist];
GO
CREATE TABLE [fid_tmp].[prices] (
    [id] INT NOT NULL CONSTRAINT [PK_prices] PRIMARY KEY CLUSTERED WITH (DATA_COMPRESSION = ROW),
    [amount] DECIMAL(10, 2) NOT NULL,
    [valid_from] DATETIME2(3) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL CONSTRAINT [DF_prices_from] DEFAULT (SYSUTCDATETIME()),
    [valid_to] DATETIME2(3) GENERATED ALWAYS AS ROW END NOT NULL CONSTRAINT [DF_prices_to] DEFAULT (CONVERT(DATETIME2(3), '9999-12-31 23:59:59.999')),
    PERIOD FOR SYSTEM_TIME ([valid_from], [valid_to])
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_tmp_hist].[prices], HISTORY_RETENTION_PERIOD = 6 MONTHS));
GO
CREATE INDEX [IX_prices_amount] ON [fid_tmp].[prices] ([amount]) WITH (DATA_COMPRESSION = PAGE);
GO
CREATE VIEW [fid_tmp].[prices_all] AS SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL;
GO
CREATE TABLE [fid_tmp].[slots] (
    [id] INT NOT NULL CONSTRAINT [PK_slots] PRIMARY KEY,
    [s] DATETIME2 GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
    [e] DATETIME2 GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
    PERIOD FOR SYSTEM_TIME ([s], [e])
);
GO
CREATE TABLE [fid_tmp].[events] ([id] INT NOT NULL, [note] VARCHAR(20) SPARSE NULL, [code] INT SPARSE NULL);
GO
CREATE TABLE [fid_tmp].[archive] ([id] INT NULL, [note] VARCHAR(20) NULL) WITH (DATA_COMPRESSION = PAGE);
GO
CREATE TABLE [fid_tmp].[facts] ([id] INT NULL, [v] INT NULL);
GO
CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_tmp].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
GO
`,
		},
		{
			name: "constraint-state-rowguidcol",
			sql: `CREATE SCHEMA [fid_state];
GO
CREATE TABLE [fid_state].[parents] ([id] INT NOT NULL CONSTRAINT [PK_parents] PRIMARY KEY);
GO
CREATE TABLE [fid_state].[kids] (
    [id] INT NOT NULL CONSTRAINT [PK_kids] PRIMARY KEY CONSTRAINT [CK_kids_nfr] CHECK NOT FOR REPLICATION ([id] > 0),
    [guid] UNIQUEIDENTIFIER ROWGUIDCOL NOT NULL CONSTRAINT [DF_kids_guid] DEFAULT (NEWSEQUENTIALID()),
    [a] INT NULL,
    [b] INT NULL,
    [c] INT NULL CONSTRAINT [FK_kids_nfr] FOREIGN KEY REFERENCES [fid_state].[parents] ([id]) NOT FOR REPLICATION
);
GO
ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_untrusted] CHECK ([a] >= 0), CONSTRAINT [FK_kids_untrusted] FOREIGN KEY ([a]) REFERENCES [fid_state].[parents] ([id]);
GO
ALTER TABLE [fid_state].[kids] ADD CONSTRAINT [CK_kids_disabled] CHECK ([b] < 100), CONSTRAINT [FK_kids_disabled] FOREIGN KEY ([b]) REFERENCES [fid_state].[parents] ([id]);
GO
ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [CK_kids_disabled], [FK_kids_disabled], [FK_kids_nfr];
GO
ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD [d] INT NULL CONSTRAINT [CK_kids_d] CHECK ([d] > 0) CONSTRAINT [FK_kids_d] FOREIGN KEY REFERENCES [fid_state].[parents] ([id]);
GO
`,
		},
		{
			name: "comments-disabled-triggers",
			sql: `CREATE SCHEMA [fid_cmt];
GO
EXEC sp_addextendedproperty 'MS_Description', N'schema''s note', 'SCHEMA', 'fid_cmt';
GO
CREATE TABLE [fid_cmt].[parents] ([id] INT NOT NULL CONSTRAINT [PK_parents] PRIMARY KEY, [code] INT NULL CONSTRAINT [UQ_parents_code] UNIQUE);
GO
CREATE TABLE [fid_cmt].[kids] (
    [id] INT NOT NULL,
    [parent_id] INT NULL CONSTRAINT [FK_kids_parents] FOREIGN KEY REFERENCES [fid_cmt].[parents] ([id]),
    [n] INT NULL CONSTRAINT [CK_kids_n] CHECK ([n] > 0)
);
GO
CREATE INDEX [IX_kids_n] ON [fid_cmt].[kids] ([n]);
GO
CREATE TRIGGER [fid_cmt].[tr_kids_on] ON [fid_cmt].[kids] AFTER INSERT AS BEGIN SET NOCOUNT ON; END;
GO
CREATE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids] AFTER UPDATE AS BEGIN SET NOCOUNT ON; END;
GO
DISABLE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids];
GO
CREATE VIEW [fid_cmt].[v] WITH SCHEMABINDING AS SELECT [id], [code] FROM [fid_cmt].[parents];
GO
CREATE UNIQUE CLUSTERED INDEX [UX_v] ON [fid_cmt].[v] ([id]);
GO
CREATE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v] INSTEAD OF INSERT AS BEGIN SET NOCOUNT ON; END;
GO
DISABLE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v];
GO
EXEC sp_addextendedproperty 'MS_Description', N'pk', 'SCHEMA', 'fid_cmt', 'TABLE', 'parents', 'CONSTRAINT', 'PK_parents';
EXEC sp_addextendedproperty 'MS_Description', N'unique', 'SCHEMA', 'fid_cmt', 'TABLE', 'parents', 'CONSTRAINT', 'UQ_parents_code';
EXEC sp_addextendedproperty 'MS_Description', N'fk', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'CONSTRAINT', 'FK_kids_parents';
EXEC sp_addextendedproperty 'MS_Description', N'check', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'CONSTRAINT', 'CK_kids_n';
EXEC sp_addextendedproperty 'MS_Description', N'index', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'INDEX', 'IX_kids_n';
EXEC sp_addextendedproperty 'MS_Description', N'trigger', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'TRIGGER', 'tr_kids_off';
EXEC sp_addextendedproperty 'MS_Description', N'view index', 'SCHEMA', 'fid_cmt', 'VIEW', 'v', 'INDEX', 'UX_v';
EXEC sp_addextendedproperty 'MS_Description', N'view trigger', 'SCHEMA', 'fid_cmt', 'VIEW', 'v', 'TRIGGER', 'tr_v';
GO
`,
		},
		{
			name: "user-defined-types",
			sql: `CREATE SCHEMA [fid_udt];
GO
CREATE TYPE [fid_udt].[phone] FROM VARCHAR(20) NOT NULL;
GO
CREATE TYPE [fid_udt].[amount] FROM DECIMAL(10, 2) NULL;
GO
CREATE TYPE [fid_udt].[note] FROM NVARCHAR(MAX);
GO
CREATE TYPE [fid_udt].[lines] AS TABLE (
    [id] INT NOT NULL PRIMARY KEY,
    [phone] [fid_udt].[phone],
    [qty] DECIMAL(10, 2) DEFAULT (0) CHECK ([qty] >= 0),
    [label] NVARCHAR(50) COLLATE Latin1_General_BIN NULL,
    [seq] INT IDENTITY(1, 1),
    [twice] AS ([id] * 2),
    UNIQUE ([label], [qty]),
    CHECK ([id] > 0),
    INDEX [IX_lines_phone] NONCLUSTERED ([phone] DESC),
    INDEX [UX_lines_seq] UNIQUE ([seq])
);
GO
CREATE TABLE [fid_udt].[contacts] (
    [id] INT NOT NULL CONSTRAINT [PK_contacts] PRIMARY KEY,
    [phone] [fid_udt].[phone],
    [fax] [fid_udt].[phone] NULL,
    [credit] [fid_udt].[amount],
    [note] fid_udt.note
);
GO
CREATE PROCEDURE [fid_udt].[p_lines] @phone [fid_udt].[phone], @lines [fid_udt].[lines] READONLY AS SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
GO
`,
		},
	}
}

func TestDefinitionFidelity(t *testing.T) {
	db := testcontainer.Open(t)
	ctx := context.Background()
	for _, tc := range fidelityCases() {
		t.Run(tc.name, func(t *testing.T) {
			execScript(t, db, tc.sql)
			stored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
			require.NoError(t, err)
			def, err := catalog.DatabaseDefinition(stored, catalog.DefinitionOptions{})
			require.NoError(t, err)

			execScript(t, db, dropScript(stored))

			execScript(t, db, def)
			restored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
			require.NoError(t, err)
			restoredDef, err := catalog.DatabaseDefinition(filterTo(restored, stored), catalog.DefinitionOptions{})
			require.NoError(t, err)
			require.Equal(t, def, restoredDef)

			// The definition, read back as a desired state, is the snapshot.
			loaded, err := catalog.LoadSQL(def)
			require.NoError(t, err)
			synced := catalog.New()
			require.NoError(t, synced.LoadMetadata(ctx, stored))
			again := catalog.GenerateMigration(synced, loaded, catalog.Diff(synced, loaded))
			require.True(t, again.IsEmpty(), "the definition reads back as a different schema: %s", again.SQL())
		})
	}
}

func TestMigrationFidelity(t *testing.T) {
	db := testcontainer.Open(t)
	ctx := context.Background()
	for _, tc := range fidelityCases() {
		t.Run(tc.name, func(t *testing.T) {
			execScript(t, db, tc.sql)
			stored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
			require.NoError(t, err)
			def, err := catalog.DatabaseDefinition(stored, catalog.DefinitionOptions{})
			require.NoError(t, err)

			from := catalog.New()
			require.NoError(t, from.LoadMetadata(ctx, stored))
			target := mutate(stored, "fid_added_"+strings.ReplaceAll(tc.name, "-", "_"))
			to := catalog.New()
			require.NoError(t, to.LoadMetadata(ctx, target))
			diff := catalog.Diff(from, to)
			plan := catalog.GenerateMigration(from, to, diff)
			require.False(t, plan.IsEmpty())

			execScript(t, db, plan.SQL())
			restored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
			require.NoError(t, err)
			want, err := catalog.DatabaseDefinition(target, catalog.DefinitionOptions{})
			require.NoError(t, err)
			got, err := catalog.DatabaseDefinition(filterTo(restored, target), catalog.DefinitionOptions{})
			require.NoError(t, err)
			require.Equal(t, want, got, "migration %q from\n%s", plan.SQL(), def)
		})
	}
}

// mutate adds a schema and table to the stored snapshot, so every case proves
// the migration creates objects on a server that already holds the source.
func mutate(stored *metadata.DatabaseSchemaMetadata, addedSchema string) *metadata.DatabaseSchemaMetadata {
	target := cloneMetadata(stored)
	target.Schemas = append(target.Schemas, &metadata.SchemaMetadata{
		Name: addedSchema,
		Tables: []*metadata.TableMetadata{{
			Name: "added",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "int", Nullable: false},
				// SQL Server fills the database collation on a character column
				// written without one, so the target holds the stored form.
				{Name: "note", Type: "nvarchar(20)", Nullable: true, Collation: defaultCollation(stored)},
			},
			Indexes: []*metadata.IndexMetadata{
				{Name: "PK_added", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}, Descending: []bool{false}},
				{Name: "IX_added_note", Type: "NONCLUSTERED", Expressions: []string{"note"}, Descending: []bool{false}},
			},
			CheckConstraints: []*metadata.CheckConstraintMetadata{{Name: "CK_added_note", Expression: "([note] IS NULL OR [note]<>'')"}},
		}},
	})
	slices.SortFunc(target.Schemas, func(a, b *metadata.SchemaMetadata) int { return strings.Compare(a.Name, b.Name) })
	return target
}

// defaultCollation returns the collation the server stored on a character
// column, which is the database's default.
func defaultCollation(snapshot *metadata.DatabaseSchemaMetadata) string {
	for _, schema := range snapshot.Schemas {
		for _, table := range schema.Tables {
			for _, column := range table.Columns {
				if column.Collation != "" {
					return column.Collation
				}
			}
		}
	}
	return "SQL_Latin1_General_CP1_CI_AS"
}

func filterTo(synced, wanted *metadata.DatabaseSchemaMetadata) *metadata.DatabaseSchemaMetadata {
	names := make(map[string]bool)
	for _, schema := range wanted.Schemas {
		names[strings.ToLower(schema.Name)] = true
	}
	filtered := &metadata.DatabaseSchemaMetadata{Name: synced.Name, DefaultSchema: synced.DefaultSchema, Collation: synced.Collation}
	for _, schema := range synced.Schemas {
		if names[strings.ToLower(schema.Name)] {
			filtered.Schemas = append(filtered.Schemas, schema)
		}
	}
	return filtered
}

// dropScript empties the schemas a snapshot holds so its definition can be
// replayed, leaving the database itself in place.
func dropScript(snapshot *metadata.DatabaseSchemaMetadata) string {
	var lines []string
	schemas := slices.Clone(snapshot.Schemas)
	slices.SortFunc(schemas, func(a, b *metadata.SchemaMetadata) int { return strings.Compare(a.Name, b.Name) })
	// SQL Server drops neither a system-versioned table nor its history table.
	for _, schema := range schemas {
		for _, table := range schema.Tables {
			if table.GetSystemTime().GetSystemVersioning() {
				lines = append(lines, fmt.Sprintf("ALTER TABLE [%s].[%s] SET (SYSTEM_VERSIONING = OFF);", schema.Name, table.Name))
			}
		}
	}
	hasFunctions := false
	for _, schema := range schemas {
		if len(schema.Functions) > 0 {
			hasFunctions = true
			break
		}
	}
	if hasFunctions {
		// Drop table defaults and check constraints before functions so
		// functions referenced by defaults or checks can be dropped ahead of
		// prerequisite tables (including schema-bound functions).
		for _, schema := range schemas {
			tables := slices.Clone(schema.Tables)
			slices.SortFunc(tables, func(a, b *metadata.TableMetadata) int { return strings.Compare(a.Name, b.Name) })
			for _, table := range tables {
				for _, col := range table.Columns {
					if col.Default != "" && col.DefaultConstraintName != "" {
						lines = append(lines, fmt.Sprintf("ALTER TABLE [%s].[%s] DROP CONSTRAINT IF EXISTS [%s];", schema.Name, table.Name, col.DefaultConstraintName))
					}
				}
				checks := slices.Clone(table.CheckConstraints)
				slices.SortFunc(checks, func(a, b *metadata.CheckConstraintMetadata) int { return strings.Compare(a.Name, b.Name) })
				for _, ck := range checks {
					lines = append(lines, fmt.Sprintf("ALTER TABLE [%s].[%s] DROP CONSTRAINT IF EXISTS [%s];", schema.Name, table.Name, ck.Name))
				}
			}
		}
	}
	for _, schema := range schemas {
		views := slices.Clone(schema.Views)
		slices.SortFunc(views, func(a, b *metadata.ViewMetadata) int { return strings.Compare(b.Name, a.Name) })
		for _, view := range views {
			lines = append(lines, fmt.Sprintf("DROP VIEW IF EXISTS [%s].[%s];", schema.Name, view.Name))
		}
		procedures := slices.Clone(schema.Procedures)
		slices.SortFunc(procedures, func(a, b *metadata.ProcedureMetadata) int { return strings.Compare(a.Name, b.Name) })
		for _, procedure := range procedures {
			lines = append(lines, fmt.Sprintf("DROP PROCEDURE IF EXISTS [%s].[%s];", schema.Name, procedure.Name))
		}
		functions := slices.Clone(schema.Functions)
		slices.SortFunc(functions, func(a, b *metadata.FunctionMetadata) int { return strings.Compare(a.Name, b.Name) })
		for _, function := range functions {
			lines = append(lines, fmt.Sprintf("DROP FUNCTION IF EXISTS [%s].[%s];", schema.Name, function.Name))
		}
		sequences := slices.Clone(schema.Sequences)
		slices.SortFunc(sequences, func(a, b *metadata.SequenceMetadata) int { return strings.Compare(a.Name, b.Name) })
		for _, sequence := range sequences {
			lines = append(lines, fmt.Sprintf("DROP SEQUENCE IF EXISTS [%s].[%s];", schema.Name, sequence.Name))
		}
	}
	// Foreign keys go before any table, because they cross schemas.
	for _, schema := range schemas {
		for _, table := range schema.Tables {
			fks := slices.Clone(table.ForeignKeys)
			slices.SortFunc(fks, func(a, b *metadata.ForeignKeyMetadata) int { return strings.Compare(a.Name, b.Name) })
			for _, fk := range fks {
				lines = append(lines, fmt.Sprintf("ALTER TABLE [%s].[%s] DROP CONSTRAINT IF EXISTS [%s];", schema.Name, table.Name, fk.Name))
			}
		}
	}
	for _, schema := range schemas {
		tables := slices.Clone(schema.Tables)
		slices.SortFunc(tables, func(a, b *metadata.TableMetadata) int { return strings.Compare(a.Name, b.Name) })
		for _, table := range tables {
			lines = append(lines, fmt.Sprintf("DROP TABLE IF EXISTS [%s].[%s];", schema.Name, table.Name))
		}
	}
	// Table types go first, as their columns may be of an alias type.
	for _, tableTypes := range []bool{true, false} {
		for _, schema := range schemas {
			for _, userType := range schema.UserDefinedTypes {
				if (len(userType.Columns) > 0) == tableTypes {
					lines = append(lines, fmt.Sprintf("DROP TYPE IF EXISTS [%s].[%s];", schema.Name, userType.Name))
				}
			}
		}
	}
	for _, schema := range schemas {
		if !strings.EqualFold(schema.Name, "dbo") {
			lines = append(lines, fmt.Sprintf("DROP SCHEMA IF EXISTS [%s];", schema.Name))
		}
	}
	return strings.Join(lines, "\n")
}

func cloneMetadata(in *metadata.DatabaseSchemaMetadata) *metadata.DatabaseSchemaMetadata {
	return proto.Clone(in).(*metadata.DatabaseSchemaMetadata)
}

// execScript sends a GO-separated script as batches.
func execScript(t *testing.T, db *sql.DB, script string) {
	t.Helper()
	// On one connection, since a SET holds for the batches after it.
	conn, err := db.Conn(context.Background())
	require.NoError(t, err)
	defer conn.Close()
	var batch strings.Builder
	flush := func() {
		text := strings.TrimSpace(batch.String())
		batch.Reset()
		if text == "" {
			return
		}
		if _, err := conn.ExecContext(context.Background(), text); err != nil {
			t.Fatalf("%s:\n%v", text, err)
		}
	}
	for _, line := range strings.Split(script, "\n") {
		if strings.EqualFold(strings.TrimSpace(line), "GO") {
			flush()
			continue
		}
		batch.WriteString(line)
		batch.WriteString("\n")
	}
	flush()
}

// TestColumnDefaultChangeFidelity round-trips a column type change that
// keeps its bound default: SQL Server refuses ALTER COLUMN until the default
// is dropped, and the migration restores it afterward.
func TestColumnDefaultChangeFidelity(t *testing.T) {
	columnChangeFidelity(t, `CREATE SCHEMA [fid_default];
GO
CREATE TABLE [fid_default].[t] (
    [id] INT NOT NULL,
    [v] INT NOT NULL CONSTRAINT [DF_t_v] DEFAULT (0),
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
`, `CREATE SCHEMA [fid_default];
GO
CREATE TABLE [fid_default].[t] (
    [id] INT NOT NULL,
    [v] BIGINT NOT NULL CONSTRAINT [DF_t_v] DEFAULT (0),
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
`)
}

// TestComputedNullabilityFidelity round-trips a computed column whose explicit
// NOT NULL changes. ALTER COLUMN cannot express that, so the migration drops
// and recreates the column.
func TestComputedNullabilityFidelity(t *testing.T) {
	columnChangeFidelity(t, `CREATE SCHEMA [fid_computed];
GO
CREATE TABLE [fid_computed].[t] (
    [id] INT NOT NULL,
    [a] INT NULL,
    [c] AS ([a] + 1) PERSISTED,
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
`, `CREATE SCHEMA [fid_computed];
GO
CREATE TABLE [fid_computed].[t] (
    [id] INT NOT NULL,
    [a] INT NULL,
    [c] AS ([a] + 1) PERSISTED NOT NULL,
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
`)
}

// columnChangeFidelity migrates sourceSQL to targetSQL on the server and
// returns what the server then stores.
func columnChangeFidelity(t *testing.T, sourceSQL, targetSQL string) *metadata.DatabaseSchemaMetadata {
	t.Helper()
	db := testcontainer.Open(t)
	ctx := context.Background()
	execScript(t, db, sourceSQL)
	stored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
	require.NoError(t, err)
	from := catalog.New()
	require.NoError(t, from.LoadMetadata(ctx, stored))

	execScript(t, db, dropScript(stored))
	execScript(t, db, targetSQL)
	target, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
	require.NoError(t, err)
	to := catalog.New()
	require.NoError(t, to.LoadMetadata(ctx, target))
	plan := catalog.GenerateMigration(from, to, catalog.Diff(from, to))
	require.False(t, plan.IsEmpty())

	execScript(t, db, dropScript(target))
	execScript(t, db, sourceSQL)
	execScript(t, db, plan.SQL())
	restored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
	require.NoError(t, err)
	want, err := catalog.DatabaseDefinition(target, catalog.DefinitionOptions{})
	require.NoError(t, err)
	got, err := catalog.DatabaseDefinition(filterTo(restored, target), catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Equal(t, want, got, "migration %q", plan.SQL())
	after := catalog.New()
	require.NoError(t, after.LoadMetadata(ctx, filterTo(restored, target)))
	again := catalog.GenerateMigration(after, to, catalog.Diff(after, to))
	require.True(t, again.IsEmpty(), "after %q the server still differs: %s", plan.SQL(), again.SQL())
	return restored
}

// TestUserDefinedTypeMigrationFidelity changes, drops and adds types. SQL
// Server alters no type, so a changed one is dropped and created again: its
// columns move to its base type and back, and a table type over it and the
// procedures and functions that take either are rebuilt around it.
func TestUserDefinedTypeMigrationFidelity(t *testing.T) {
	const tail = `CREATE TYPE [fid_types].[rows] AS TABLE ([id] INT PRIMARY KEY, [phone] [fid_types].[phone]);
GO
CREATE TABLE [fid_types].[k] ([phone] [fid_types].[phone] CONSTRAINT [PK_k] PRIMARY KEY);
GO
CREATE PROCEDURE [fid_types].[p] @phone [fid_types].[phone], @rows [fid_types].[rows] READONLY AS SELECT @phone AS [phone], COUNT(*) AS [n] FROM @rows
GO
CREATE FUNCTION [fid_types].[f] (@phone [fid_types].[phone]) RETURNS INT AS BEGIN RETURN LEN(@phone) END
GO
CREATE PROCEDURE [fid_types].[p_body] AS BEGIN DECLARE @phone [fid_types].[phone] = 'x'; SELECT @phone AS [phone]; END
GO
`
	columnChangeFidelity(t, `CREATE SCHEMA [fid_types];
GO
CREATE TYPE [fid_types].[phone] FROM VARCHAR(20) NOT NULL;
GO
CREATE TYPE [fid_types].[code] FROM CHAR(3) NULL;
GO
CREATE TABLE [fid_types].[t] (
    [id] INT NOT NULL CONSTRAINT [PK_t] PRIMARY KEY,
    [phone] [fid_types].[phone],
    [fax] [fid_types].[phone] NULL CONSTRAINT [DF_t_fax] DEFAULT ('none'),
    [code] [fid_types].[code],
    INDEX [IX_t_phone] ([phone])
);
GO
`+tail, `CREATE SCHEMA [fid_types];
GO
CREATE TYPE [fid_types].[phone] FROM VARCHAR(40) NOT NULL;
GO
CREATE TYPE [fid_types].[amount] FROM DECIMAL(10, 2) NULL;
GO
CREATE TABLE [fid_types].[t] (
    [id] INT NOT NULL CONSTRAINT [PK_t] PRIMARY KEY,
    [phone] [fid_types].[phone],
    [fax] [fid_types].[phone] NULL CONSTRAINT [DF_t_fax] DEFAULT ('none'),
    [code] CHAR(3) NULL,
    [credit] [fid_types].[amount],
    INDEX [IX_t_phone] ([phone])
);
GO
`+tail)
}

// TestModuleMigrationFidelity migrates to new modules, procedure comments, an
// alias-typed column and a schema created after a dropped index. The server
// must store each module's text as the target holds it, or the next diff
// recreates the module.
func TestModuleMigrationFidelity(t *testing.T) {
	const prelude = `IF TYPE_ID('dbo.fid_phone') IS NULL EXEC('CREATE TYPE [dbo].[fid_phone] FROM VARCHAR(20) NOT NULL');
GO
CREATE SCHEMA [fid_mod];
GO
`
	columnChangeFidelity(t, prelude+`CREATE TABLE [fid_mod].[t] ([id] INT NOT NULL, [n] INT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE INDEX [IX_t_n] ON [fid_mod].[t] ([n]);
GO
CREATE PROCEDURE [fid_mod].[p_kept] AS SELECT 2
GO
EXEC sp_addextendedproperty 'MS_Description', N'old note', 'SCHEMA', 'fid_mod', 'PROCEDURE', 'p_kept';
GO
`, prelude+`CREATE TABLE [fid_mod].[t] ([id] INT NOT NULL, [n] INT NULL, [p] [dbo].[fid_phone], CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE VIEW [fid_mod].[v] AS SELECT [id] FROM [fid_mod].[t]
GO
CREATE FUNCTION [fid_mod].[f]() RETURNS INT AS BEGIN RETURN 1 END
GO
CREATE PROCEDURE [fid_mod].[p] AS SELECT 1
GO
EXEC sp_addextendedproperty 'MS_Description', N'procedure note', 'SCHEMA', 'fid_mod', 'PROCEDURE', 'p';
GO
CREATE PROCEDURE [fid_mod].[p_kept] AS SELECT 2
GO
EXEC sp_addextendedproperty 'MS_Description', N'new note', 'SCHEMA', 'fid_mod', 'PROCEDURE', 'p_kept';
GO
CREATE TRIGGER [fid_mod].[tr] ON [fid_mod].[t] AFTER INSERT AS BEGIN SET NOCOUNT ON; END;
GO
CREATE SCHEMA [fid_mod_new];
GO
CREATE TABLE [fid_mod_new].[x] ([id] INT NOT NULL, CONSTRAINT [PK_x] PRIMARY KEY ([id]));
GO
`)
}

// TestChangedFunctionCheckFidelity round-trips replacing a function called by
// a CHECK constraint whose expression also changes on SQL Server 2022.
func TestChangedFunctionCheckFidelity(t *testing.T) {
	columnChangeFidelity(t, `CREATE SCHEMA [fid_fn_ck1];
GO
CREATE FUNCTION [fid_fn_ck1].[f]() RETURNS INT AS BEGIN RETURN 1 END;
GO
CREATE TABLE [fid_fn_ck1].[t] (
    [id] INT NOT NULL,
    [v] INT NOT NULL CONSTRAINT [CK_t_v] CHECK ([fid_fn_ck1].[f]() = 1),
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
`, `CREATE SCHEMA [fid_fn_ck1];
GO
CREATE FUNCTION [fid_fn_ck1].[f]() RETURNS INT AS BEGIN RETURN 2 END;
GO
CREATE TABLE [fid_fn_ck1].[t] (
    [id] INT NOT NULL,
    [v] INT NOT NULL CONSTRAINT [CK_t_v] CHECK ([fid_fn_ck1].[f]() = 2),
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
`)
}

// TestUnchangedFunctionCheckFidelity round-trips replacing a function called
// by an unchanged CHECK constraint on SQL Server 2022.
func TestUnchangedFunctionCheckFidelity(t *testing.T) {
	columnChangeFidelity(t, `CREATE SCHEMA [fid_fn_ck2];
GO
CREATE FUNCTION [fid_fn_ck2].[f]() RETURNS INT AS BEGIN RETURN 1 END;
GO
CREATE TABLE [fid_fn_ck2].[t] (
    [id] INT NOT NULL,
    [v] INT NOT NULL CONSTRAINT [CK_t_v] CHECK ([fid_fn_ck2].[f]() > 0),
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
`, `CREATE SCHEMA [fid_fn_ck2];
GO
CREATE FUNCTION [fid_fn_ck2].[f]() RETURNS INT AS BEGIN RETURN 2 END;
GO
CREATE TABLE [fid_fn_ck2].[t] (
    [id] INT NOT NULL,
    [v] INT NOT NULL CONSTRAINT [CK_t_v] CHECK ([fid_fn_ck2].[f]() > 0),
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
`)
}

// TestSchemaBoundViewReplacedFunctionFidelity round-trips replacing a
// schema-bound function called by nested schema-bound views on SQL Server 2022.
func TestSchemaBoundViewReplacedFunctionFidelity(t *testing.T) {
	columnChangeFidelity(t, `CREATE SCHEMA [fid_sb_view];
GO
CREATE FUNCTION [fid_sb_view].[f]() RETURNS INT WITH SCHEMABINDING AS BEGIN RETURN 1 END;
GO
CREATE VIEW [fid_sb_view].[v1] WITH SCHEMABINDING AS SELECT [fid_sb_view].[f]() AS [n];
GO
CREATE VIEW [fid_sb_view].[v2] WITH SCHEMABINDING AS SELECT [n] FROM [fid_sb_view].[v1];
GO
`, `CREATE SCHEMA [fid_sb_view];
GO
CREATE FUNCTION [fid_sb_view].[f]() RETURNS INT WITH SCHEMABINDING AS BEGIN RETURN 2 END;
GO
CREATE VIEW [fid_sb_view].[v1] WITH SCHEMABINDING AS SELECT [fid_sb_view].[f]() AS [n];
GO
CREATE VIEW [fid_sb_view].[v2] WITH SCHEMABINDING AS SELECT [n] FROM [fid_sb_view].[v1];
GO
`)
}

// TestSchemaBoundFunctionDroppedTableFidelity round-trips dropping a table and
// the schema-bound function that reads it on SQL Server 2022.
func TestSchemaBoundFunctionDroppedTableFidelity(t *testing.T) {
	columnChangeFidelity(t, `CREATE SCHEMA [fid_sb_drop];
GO
CREATE TABLE [fid_sb_drop].[t] (
    [id] INT NOT NULL,
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
CREATE FUNCTION [fid_sb_drop].[f]()
RETURNS INT
WITH SCHEMABINDING
AS
BEGIN
    RETURN (SELECT MAX([id]) FROM [fid_sb_drop].[t])
END;
GO
`, `CREATE SCHEMA [fid_sb_drop];
GO
`)
}

// TestDefaultAndTypeNormalizationFidelity proves that a desired-state script
// using omitted type precision and unparenthesized defaults diffs cleanly
// against the live snapshot SQL Server 2022 stores.
func TestDefaultAndTypeNormalizationFidelity(t *testing.T) {
	db := testcontainer.Open(t)
	ctx := context.Background()
	ddl := `CREATE SCHEMA [fid_norm];
GO
CREATE TABLE [fid_norm].[t] (
    [id] INTEGER NOT NULL,
    [n] INT NOT NULL CONSTRAINT [DF_t_n] DEFAULT (0),
    [neg] INT NOT NULL CONSTRAINT [DF_t_neg] DEFAULT (-1),
    [tag] VARCHAR(20) NOT NULL CONSTRAINT [DF_t_tag] DEFAULT 'active',
    [label] NVARCHAR(20) NOT NULL CONSTRAINT [DF_t_label] DEFAULT N'hi',
    [created_at] DATETIME2 NOT NULL CONSTRAINT [DF_t_created_at] DEFAULT GETDATE(),
    [utc_at] DATETIME2 NOT NULL CONSTRAINT [DF_t_utc_at] DEFAULT (SYSUTCDATETIME()),
    [offset_at] DATETIMEOFFSET NULL,
    [at_time] TIME NULL,
    [amount] DECIMAL NULL,
    [whole] DECIMAL(10) NULL,
    [num_default] NUMERIC NULL,
    [num_prec] NUMERIC(12) NULL,
    [ratio] FLOAT NULL,
    [single_ratio] REAL NULL,
    [flag] VARCHAR NULL,
    [uflag] NVARCHAR NULL,
    [code] CHAR NULL,
    [ucode] NCHAR NULL,
    [raw_b] BINARY NULL,
    [var_b] VARBINARY NULL,
    CONSTRAINT [PK_t] PRIMARY KEY CLUSTERED ([id])
);
GO
`
	execScript(t, db, ddl)
	stored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
	require.NoError(t, err)

	from := catalog.New()
	require.NoError(t, from.LoadMetadata(ctx, filterTo(stored, &metadata.DatabaseSchemaMetadata{
		Schemas: []*metadata.SchemaMetadata{{Name: "fid_norm"}},
	})))
	to, err := catalog.LoadSQL(ddl)
	require.NoError(t, err)

	diff := catalog.Diff(from, to)
	require.True(t, diff.IsEmpty(), "unexpected diff against live SQL Server snapshot: %s", catalog.GenerateMigration(from, to, diff).SQL())
}

// TestWrittenExpressionFidelity diffs CHECK constraints, defaults and computed
// columns written the way people write them against the text SQL Server stores
// for them, which brackets names, parenthesizes operands and rewrites BETWEEN,
// IN, NOT LIKE, CAST, IIF and the niladic functions.
func TestWrittenExpressionFidelity(t *testing.T) {
	db := testcontainer.Open(t)
	ctx := context.Background()
	ddl := `CREATE SCHEMA [fid_expr];
GO
CREATE TABLE [fid_expr].[t] (
    [a] INT NULL,
    [b] VARCHAR(10) NULL,
    [d] DATETIME NULL CONSTRAINT [DF_t_d] DEFAULT CURRENT_TIMESTAMP,
    [who] SYSNAME NULL CONSTRAINT [DF_t_who] DEFAULT SYSTEM_USER,
    [flag] BIT NULL CONSTRAINT [DF_t_flag] DEFAULT CAST(0 AS bit),
    [n] INT NULL CONSTRAINT [DF_t_n] DEFAULT (1 + 2) * -3,
    [twice] AS a * 2,
    CONSTRAINT [ck_gt] CHECK (a > 0),
    CONSTRAINT [ck_between] CHECK (a NOT BETWEEN 100 AND 200),
    CONSTRAINT [ck_in] CHECK (b IN ('x', 'y', 'z')),
    CONSTRAINT [ck_like] CHECK (b NOT LIKE '%[0-9]%' AND len(b) > 0),
    CONSTRAINT [ck_cast] CHECK (CAST(a AS bigint) - -1 < 2147483647),
    CONSTRAINT [ck_iif] CHECK (IIF(a > +1, 1, 0) = 1 OR a IS NULL),
    CONSTRAINT [ck_collate] CHECK (UPPER(b) = b COLLATE Latin1_General_CS_AS)
);
GO
`
	execScript(t, db, ddl)
	stored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
	require.NoError(t, err)

	from := catalog.New()
	require.NoError(t, from.LoadMetadata(ctx, filterTo(stored, &metadata.DatabaseSchemaMetadata{
		Schemas: []*metadata.SchemaMetadata{{Name: "fid_expr"}},
	})))
	to, err := catalog.LoadSQL(ddl)
	require.NoError(t, err)

	diff := catalog.Diff(from, to)
	require.True(t, diff.IsEmpty(), "unexpected diff against live SQL Server snapshot: %s", catalog.GenerateMigration(from, to, diff).SQL())
}

// TestOmittedCollationFidelity migrates a synced table to a desired state
// written as SQL text, where a column without COLLATE takes the database's
// default. The synced database's collation decides which columns change: one
// losing its explicit collation, one gaining another, and none whose explicit
// collation is the default. After the migration runs, the server holds the
// desired state exactly.
func TestOmittedCollationFidelity(t *testing.T) {
	db := testcontainer.Open(t)
	ctx := context.Background()
	execScript(t, db, `CREATE SCHEMA [fid_collate];
GO
CREATE TABLE [fid_collate].[t] (
    [id] INT NOT NULL,
    [a] VARCHAR(20) COLLATE Latin1_General_CS_AS NULL,
    [b] VARCHAR(20) NULL,
    [c] VARCHAR(20) NULL,
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
CREATE INDEX [IX_t_b] ON [fid_collate].[t] ([b]);
GO
`)
	stored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
	require.NoError(t, err)
	require.NotEmpty(t, stored.Collation)
	require.NotEqual(t, "Latin1_General_CI_AS", stored.Collation)

	desired, err := catalog.GetDatabaseMetadata(fmt.Sprintf(`CREATE SCHEMA [fid_collate];
GO
CREATE TABLE [fid_collate].[t] (
    [id] INT NOT NULL,
    [a] VARCHAR(20) NULL,
    [b] VARCHAR(20) COLLATE Latin1_General_CI_AS NULL,
    [c] VARCHAR(20) COLLATE %s NULL,
    CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
GO
CREATE INDEX [IX_t_b] ON [fid_collate].[t] ([b]);
GO
`, stored.Collation))
	require.NoError(t, err)
	to := catalog.New()
	require.NoError(t, to.LoadMetadata(ctx, desired))

	from := catalog.New()
	require.NoError(t, from.LoadMetadata(ctx, filterTo(stored, desired)))
	plan := catalog.GenerateMigration(from, to, catalog.Diff(from, to))
	sql := plan.SQL()
	require.Contains(t, sql, "ALTER COLUMN [a] VARCHAR(20) NULL;")
	require.Contains(t, sql, "ALTER COLUMN [b] VARCHAR(20) COLLATE Latin1_General_CI_AS NULL;")
	require.NotContains(t, sql, "ALTER COLUMN [c]")

	execScript(t, db, sql)
	restored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
	require.NoError(t, err)
	got := catalog.New()
	require.NoError(t, got.LoadMetadata(ctx, filterTo(restored, desired)))
	diff := catalog.Diff(got, to)
	require.True(t, diff.IsEmpty(), "after %q the server still differs: %s", sql, catalog.GenerateMigration(got, to, diff).SQL())
}

// TestIndexedViewMigrationFidelity changes an indexed view's indexes: the
// migration drops and recreates the view, then builds the target's indexes. The
// disabled ones it recreates there, and for a column whose type changes, stay
// disabled.
func TestIndexedViewMigrationFidelity(t *testing.T) {
	db := testcontainer.Open(t)
	ctx := context.Background()
	execScript(t, db, `CREATE SCHEMA [fid_ivm];
GO
CREATE TABLE [fid_ivm].[t] ([id] INT NOT NULL, [v] INT NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
CREATE TABLE [fid_ivm].[u] ([id] INT NOT NULL, [v] INT NOT NULL);
GO
CREATE VIEW [fid_ivm].[v] WITH SCHEMABINDING AS SELECT [id], [v] FROM [fid_ivm].[t];
GO
CREATE UNIQUE CLUSTERED INDEX [UX_v] ON [fid_ivm].[v] ([id]);
CREATE INDEX [IX_v_off] ON [fid_ivm].[v] ([v]);
CREATE INDEX [IX_u_off] ON [fid_ivm].[u] ([v]);
CREATE INDEX [IX_u_kept] ON [fid_ivm].[u] ([id]);
GO
ALTER INDEX [IX_v_off] ON [fid_ivm].[v] DISABLE;
ALTER INDEX [IX_u_off] ON [fid_ivm].[u] DISABLE;
ALTER INDEX [IX_u_kept] ON [fid_ivm].[u] DISABLE;
GO
`)
	stored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
	require.NoError(t, err)
	target := cloneMetadata(stored)
	for _, schema := range target.Schemas {
		for _, table := range schema.Tables {
			if schema.Name == "fid_ivm" && table.Name == "u" {
				table.Columns[1].Type = "bigint"
			}
		}
		for _, view := range schema.Views {
			if schema.Name == "fid_ivm" && view.Name == "v" {
				view.Indexes = append(view.Indexes, &metadata.IndexMetadata{Name: "IX_v_v", Type: "NONCLUSTERED", Expressions: []string{"v"}, Descending: []bool{true}})
			}
		}
	}
	from := catalog.New()
	require.NoError(t, from.LoadMetadata(ctx, stored))
	to := catalog.New()
	require.NoError(t, to.LoadMetadata(ctx, target))
	plan := catalog.GenerateMigration(from, to, catalog.Diff(from, to))
	require.Contains(t, plan.SQL(), "CREATE NONCLUSTERED INDEX [IX_v_v] ON [fid_ivm].[v]")

	execScript(t, db, plan.SQL())
	restored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
	require.NoError(t, err)
	want, err := catalog.DatabaseDefinition(filterTo(target, target), catalog.DefinitionOptions{})
	require.NoError(t, err)
	got, err := catalog.DatabaseDefinition(filterTo(restored, target), catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Equal(t, want, got, "migration %q", plan.SQL())
}

// TestSystemVersioningMigrationFidelity versions a plain table, changes the
// columns of a versioned table and its history table, and unversions a third
// table, keeping its history as a plain table. SQL Server refuses each change
// while versioning is on, so the migration turns it off first and back on
// last.
func TestSystemVersioningMigrationFidelity(t *testing.T) {
	columnChangeFidelity(t, `CREATE SCHEMA [fid_sv];
GO
CREATE TABLE [fid_sv].[plain] ([id] INT NOT NULL CONSTRAINT [PK_plain] PRIMARY KEY, [n] INT NULL);
GO
CREATE TABLE [fid_sv].[changed] (
    [id] INT NOT NULL CONSTRAINT [PK_changed] PRIMARY KEY,
    [n] INT NULL,
    [vf] DATETIME2 GENERATED ALWAYS AS ROW START NOT NULL,
    [vt] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL,
    PERIOD FOR SYSTEM_TIME ([vf], [vt])
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_sv].[changed_history]));
GO
CREATE INDEX [IX_changed_history_n] ON [fid_sv].[changed_history] ([n]);
GO
CREATE TABLE [fid_sv].[ended] (
    [id] INT NOT NULL CONSTRAINT [PK_ended] PRIMARY KEY,
    [vf] DATETIME2 GENERATED ALWAYS AS ROW START NOT NULL,
    [vt] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL,
    PERIOD FOR SYSTEM_TIME ([vf], [vt])
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_sv].[ended_history]));
GO
`, `CREATE SCHEMA [fid_sv];
GO
CREATE TABLE [fid_sv].[plain_history] ([id] INT NOT NULL, [n] INT NULL, [vf] DATETIME2 NOT NULL, [vt] DATETIME2 NOT NULL);
GO
CREATE TABLE [fid_sv].[plain] (
    [id] INT NOT NULL CONSTRAINT [PK_plain] PRIMARY KEY,
    [n] INT NULL,
    [vf] DATETIME2 GENERATED ALWAYS AS ROW START HIDDEN NOT NULL CONSTRAINT [DF_plain_vf] DEFAULT (SYSUTCDATETIME()),
    [vt] DATETIME2 GENERATED ALWAYS AS ROW END HIDDEN NOT NULL CONSTRAINT [DF_plain_vt] DEFAULT (CONVERT(DATETIME2, '9999-12-31 23:59:59.9999999')),
    PERIOD FOR SYSTEM_TIME ([vf], [vt])
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_sv].[plain_history]));
GO
CREATE TABLE [fid_sv].[changed_history] ([id] INT NOT NULL, [n] BIGINT NULL, [vf] DATETIME2 NOT NULL, [vt] DATETIME2 NOT NULL, [note] NVARCHAR(20) NULL);
GO
CREATE CLUSTERED INDEX [IX_changed_history_period] ON [fid_sv].[changed_history] ([vt], [vf]);
GO
CREATE INDEX [IX_changed_history_n] ON [fid_sv].[changed_history] ([n]);
GO
CREATE TABLE [fid_sv].[changed] (
    [id] INT NOT NULL CONSTRAINT [PK_changed] PRIMARY KEY,
    [n] BIGINT NULL,
    [vf] DATETIME2 GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
    [vt] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL,
    [note] NVARCHAR(20) NULL,
    PERIOD FOR SYSTEM_TIME ([vf], [vt])
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_sv].[changed_history], HISTORY_RETENTION_PERIOD = 3 DAYS));
GO
CREATE VIEW [fid_sv].[changed_all] AS SELECT [id], [n] FROM [fid_sv].[changed] FOR SYSTEM_TIME ALL;
GO
CREATE TABLE [fid_sv].[ended] ([id] INT NOT NULL CONSTRAINT [PK_ended] PRIMARY KEY, [vf] DATETIME2 NOT NULL, [vt] DATETIME2 NOT NULL);
GO
CREATE TABLE [fid_sv].[ended_history] ([id] INT NOT NULL, [vf] DATETIME2 NOT NULL, [vt] DATETIME2 NOT NULL);
GO
CREATE CLUSTERED INDEX [ix_ended_history] ON [fid_sv].[ended_history] ([vt], [vf]) WITH (DATA_COMPRESSION = PAGE);
GO
`)
}

// TestPeriodColumnMigrationFidelity changes a period column's precision,
// which SQL Server refuses while the period holds the column, toggles HIDDEN,
// and moves the history to another table.
func TestPeriodColumnMigrationFidelity(t *testing.T) {
	columnChangeFidelity(t, `CREATE SCHEMA [fid_pc];
GO
CREATE TABLE [fid_pc].[t] (
    [id] INT NOT NULL CONSTRAINT [PK_t] PRIMARY KEY,
    [vf] DATETIME2(3) GENERATED ALWAYS AS ROW START NOT NULL,
    [vt] DATETIME2(3) GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
    PERIOD FOR SYSTEM_TIME ([vf], [vt])
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_pc].[t_history]));
GO
CREATE TABLE [fid_pc].[u] (
    [id] INT NOT NULL CONSTRAINT [PK_u] PRIMARY KEY,
    [vf] DATETIME2 GENERATED ALWAYS AS ROW START NOT NULL,
    [vt] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL,
    PERIOD FOR SYSTEM_TIME ([vf], [vt])
);
GO
`, `CREATE SCHEMA [fid_pc];
GO
CREATE TABLE [fid_pc].[t] (
    [id] INT NOT NULL CONSTRAINT [PK_t] PRIMARY KEY,
    [vf] DATETIME2(7) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
    [vt] DATETIME2(7) GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
    PERIOD FOR SYSTEM_TIME ([vf], [vt])
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_pc].[t_archive]));
GO
CREATE TABLE [fid_pc].[u] (
    [id] INT NOT NULL CONSTRAINT [PK_u] PRIMARY KEY,
    [vf] DATETIME2 GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
    [vt] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL,
    PERIOD FOR SYSTEM_TIME ([vf], [vt])
);
GO
`)
}

// TestSparseAndCompressionMigrationFidelity toggles SPARSE, changes a sparse
// column's type, and changes the compression of an index, a primary key, a
// heap and a columnstore index. A heap keeps the compression of the clustered
// index dropped from it, and a clustered index created on a heap takes the
// heap's, so the migration states it.
func TestSparseAndCompressionMigrationFidelity(t *testing.T) {
	columnChangeFidelity(t, `CREATE SCHEMA [fid_sc];
GO
CREATE TABLE [fid_sc].[sparse] ([id] INT NOT NULL CONSTRAINT [PK_sparse] PRIMARY KEY, [a] INT SPARSE NULL, [b] INT NULL, [c] INT SPARSE NULL, [d] INT NULL CONSTRAINT [DF_sparse_d] DEFAULT (0));
GO
CREATE TABLE [fid_sc].[indexed] ([id] INT NOT NULL CONSTRAINT [PK_indexed] PRIMARY KEY WITH (DATA_COMPRESSION = PAGE), [n] INT NULL);
GO
CREATE INDEX [IX_indexed_n] ON [fid_sc].[indexed] ([n]);
GO
CREATE TABLE [fid_sc].[heap] ([id] INT NULL);
GO
CREATE TABLE [fid_sc].[facts] ([id] INT NULL);
GO
CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_sc].[facts];
GO
CREATE TABLE [fid_sc].[to_cluster] ([id] INT NOT NULL, [n] INT NULL, CONSTRAINT [PK_to_cluster] PRIMARY KEY NONCLUSTERED ([id])) WITH (DATA_COMPRESSION = PAGE);
GO
CREATE TABLE [fid_sc].[to_heap] ([id] INT NOT NULL, [n] INT NULL);
GO
CREATE CLUSTERED INDEX [CX_to_heap] ON [fid_sc].[to_heap] ([id]) WITH (DATA_COMPRESSION = PAGE);
GO
CREATE TABLE [fid_sc].[unpack] ([id] INT NULL) WITH (DATA_COMPRESSION = PAGE);
GO
CREATE TABLE [fid_sc].[pack] ([id] INT NULL, [s] INT SPARSE NULL);
GO
CREATE TABLE [fid_sc].[to_columnstore] ([id] INT NULL) WITH (DATA_COMPRESSION = PAGE);
GO
CREATE TABLE [fid_sc].[recluster] ([id] INT NOT NULL, [n] INT NULL);
GO
CREATE CLUSTERED INDEX [CX_recluster_id] ON [fid_sc].[recluster] ([id]) WITH (DATA_COMPRESSION = PAGE);
GO
`, `CREATE SCHEMA [fid_sc];
GO
CREATE TABLE [fid_sc].[sparse] ([id] INT NOT NULL CONSTRAINT [PK_sparse] PRIMARY KEY, [a] INT NULL, [b] INT SPARSE NULL, [c] BIGINT SPARSE NULL, [d] INT SPARSE NULL);
GO
CREATE TABLE [fid_sc].[indexed] ([id] INT NOT NULL CONSTRAINT [PK_indexed] PRIMARY KEY, [n] INT NULL);
GO
CREATE INDEX [IX_indexed_n] ON [fid_sc].[indexed] ([n]) WITH (DATA_COMPRESSION = ROW);
GO
CREATE TABLE [fid_sc].[heap] ([id] INT NULL) WITH (DATA_COMPRESSION = ROW);
GO
CREATE TABLE [fid_sc].[facts] ([id] INT NULL);
GO
CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_sc].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
GO
CREATE TABLE [fid_sc].[to_cluster] ([id] INT NOT NULL, [n] INT NULL, CONSTRAINT [PK_to_cluster] PRIMARY KEY NONCLUSTERED ([id]));
GO
CREATE CLUSTERED INDEX [CX_to_cluster] ON [fid_sc].[to_cluster] ([n]);
GO
CREATE TABLE [fid_sc].[to_heap] ([id] INT NOT NULL, [n] INT NULL);
GO
CREATE TABLE [fid_sc].[unpack] ([id] INT NULL, [s] INT SPARSE NULL);
GO
CREATE TABLE [fid_sc].[pack] ([id] INT NULL, [s] INT NULL) WITH (DATA_COMPRESSION = PAGE);
GO
CREATE TABLE [fid_sc].[to_columnstore] ([id] INT NULL);
GO
CREATE CLUSTERED COLUMNSTORE INDEX [CCI_to_columnstore] ON [fid_sc].[to_columnstore];
GO
CREATE TABLE [fid_sc].[recluster] ([id] INT NOT NULL, [n] INT NULL, [s] INT SPARSE NULL);
GO
CREATE CLUSTERED INDEX [CX_recluster_n] ON [fid_sc].[recluster] ([n]);
GO
`)
}

// TestStatedOptionMigrationFidelity masks columns, one of them indexed,
// changes a mask, the options of indexes and only the session a function is
// created in, disables an index with and without another change, indexes a
// column named as a pseudo-column, and swaps which of two triggers, one
// encrypted, fires first.
func TestStatedOptionMigrationFidelity(t *testing.T) {
	stored := columnChangeFidelity(t, `CREATE SCHEMA [fid_mask];
GO
CREATE TABLE [fid_mask].[t] ([id] INT NOT NULL CONSTRAINT [PK_t] PRIMARY KEY, [a] VARCHAR(20) NULL, [b] VARCHAR(20) NULL CONSTRAINT [DF_t_b] DEFAULT ('b'), [c] VARCHAR(20) MASKED WITH (FUNCTION = 'default()') NOT NULL);
CREATE INDEX [IX_t_a] ON [fid_mask].[t] ([a]);
CREATE INDEX [IX_t_b] ON [fid_mask].[t] ([b]);
CREATE TABLE [fid_mask].[u] ([id] INT NOT NULL CONSTRAINT [PK_u] PRIMARY KEY, [$node_id] INT NULL);
CREATE TABLE [fid_mask].[w] ([id] INT NOT NULL);
CREATE INDEX [IX_w] ON [fid_mask].[w] ([id]);
CREATE UNIQUE INDEX [IX_u] ON [fid_mask].[u] ([id]);
GO
CREATE FUNCTION [fid_mask].[f] () RETURNS INT AS BEGIN RETURN 1; END;
GO
CREATE VIEW [fid_mask].[v] WITH SCHEMABINDING AS SELECT [id] FROM [fid_mask].[t];
GO
CREATE TRIGGER [fid_mask].[one] ON [fid_mask].[u] AFTER INSERT AS SELECT 1;
GO
CREATE TRIGGER [fid_mask].[two] ON [fid_mask].[u] WITH ENCRYPTION AFTER INSERT AS SELECT 2;
GO
EXEC sp_settriggerorder @triggername = N'[fid_mask].[one]', @order = 'FIRST', @stmttype = 'INSERT';
EXEC sp_settriggerorder @triggername = N'[fid_mask].[two]', @order = 'LAST', @stmttype = 'INSERT';
GO
`, `CREATE SCHEMA [fid_mask];
GO
CREATE TABLE [fid_mask].[t] ([id] INT NOT NULL CONSTRAINT [PK_t] PRIMARY KEY, [a] VARCHAR(20) MASKED WITH (FUNCTION = 'default()') NULL, [b] VARCHAR(20) MASKED WITH (FUNCTION = 'email()') NULL CONSTRAINT [DF_t_b] DEFAULT ('b'), [c] VARCHAR(20) MASKED WITH (FUNCTION = 'partial(1, "x", 0)') NOT NULL);
CREATE INDEX [IX_t_a] ON [fid_mask].[t] ([a]);
CREATE INDEX [IX_t_b] ON [fid_mask].[t] ([b]);
CREATE TABLE [fid_mask].[u] ([id] INT NOT NULL CONSTRAINT [PK_u] PRIMARY KEY, [$node_id] INT NULL);
CREATE TABLE [fid_mask].[w] ([id] INT NOT NULL);
CREATE INDEX [IX_w] ON [fid_mask].[w] ([id]);
CREATE UNIQUE INDEX [IX_u] ON [fid_mask].[u] ([id]) WITH (IGNORE_DUP_KEY = ON);
CREATE INDEX [IX_u_node] ON [fid_mask].[u] ([$node_id]);
GO
ALTER INDEX [IX_t_b] ON [fid_mask].[t] DISABLE;
ALTER INDEX [IX_w] ON [fid_mask].[w] DISABLE;
GO
SET ANSI_NULLS OFF;
GO
CREATE FUNCTION [fid_mask].[f] () RETURNS INT AS BEGIN RETURN 1; END;
GO
SET ANSI_NULLS ON;
GO
CREATE VIEW [fid_mask].[v] WITH SCHEMABINDING AS SELECT [id] FROM [fid_mask].[t];
GO
CREATE TRIGGER [fid_mask].[one] ON [fid_mask].[u] AFTER INSERT AS SELECT 1;
GO
CREATE TRIGGER [fid_mask].[two] ON [fid_mask].[u] WITH ENCRYPTION AFTER INSERT AS SELECT 2;
GO
EXEC sp_settriggerorder @triggername = N'[fid_mask].[one]', @order = 'LAST', @stmttype = 'INSERT';
EXEC sp_settriggerorder @triggername = N'[fid_mask].[two]', @order = 'FIRST', @stmttype = 'INSERT';
GO
`)
	for _, schema := range stored.Schemas {
		if schema.Name == "fid_mask" {
			require.Equal(t, "ANSI_NULLS OFF", schema.Functions[0].SqlMode)
			for _, table := range schema.Tables {
				for _, trigger := range table.Triggers {
					require.Equal(t, map[string][]string{"one": {"LAST INSERT"}, "two": {"FIRST INSERT"}}[trigger.Name], trigger.FiringOrder)
				}
			}
		}
	}
}

// TestTemporalAddListFidelity runs ADD lists that name PERIOD before and after
// its columns, and history tables in a schema whose name holds a dot, on the
// server, and requires the catalog to read each period as the server stores
// it.
func TestTemporalAddListFidelity(t *testing.T) {
	const script = `CREATE SCHEMA [fid_tl];
GO
CREATE SCHEMA [fid_tl.h];
GO
CREATE TABLE [fid_tl].[before] ([id] INT NOT NULL CONSTRAINT [PK_before] PRIMARY KEY);
GO
ALTER TABLE [fid_tl].[before] ADD PERIOD FOR SYSTEM_TIME ([s], [e]),
    [s] DATETIME2 GENERATED ALWAYS AS ROW START NOT NULL,
    [e] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL;
GO
ALTER TABLE [fid_tl].[before] SET (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_tl.h].[before_history]));
GO
CREATE TABLE [fid_tl].[after] ([id] INT NOT NULL CONSTRAINT [PK_after] PRIMARY KEY);
GO
ALTER TABLE [fid_tl].[after] ADD [s] DATETIME2 GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
    [e] DATETIME2 GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
    PERIOD FOR SYSTEM_TIME ([s], [e]);
GO
CREATE TABLE [fid_tl].[created] (
    [id] INT NOT NULL CONSTRAINT [PK_created] PRIMARY KEY,
    [s] DATETIME2 GENERATED ALWAYS AS ROW START NOT NULL,
    [e] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL,
    PERIOD FOR SYSTEM_TIME ([s], [e])
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_tl.h].[created_history]));
GO
`
	db := testcontainer.Open(t)
	execScript(t, db, script)
	stored, err := driver.SyncDatabase(context.Background(), db, testcontainer.Database(t))
	require.NoError(t, err)
	synced := catalog.New()
	require.NoError(t, synced.LoadMetadata(context.Background(), stored))
	loaded, err := catalog.LoadSQL(script)
	require.NoError(t, err)
	for _, name := range []string{"before", "after", "created"} {
		want, got := synced.GetTable("fid_tl", name), loaded.GetTable("fid_tl", name)
		require.NotNil(t, want.GetSystemTime(), name)
		require.True(t, proto.Equal(want.GetSystemTime(), got.GetSystemTime()), "%s: the server stores %v, the catalog %v", name, want.GetSystemTime(), got.GetSystemTime())
		for i, column := range want.Columns {
			require.Equal(t, column.IsInvisible, got.Columns[i].IsInvisible, "%s.%s", name, column.Name)
		}
	}
}

// TestConstraintStateMigrationFidelity disables, enables, trusts and
// distrusts CHECK and FOREIGN KEY constraints, adds them to a new table in
// each state, and moves a table's ROWGUIDCOL to another column. The source
// holds rows its untrusted and disabled constraints refuse, so a constraint
// added again in either state, or NOT FOR REPLICATION, must be added WITH
// NOCHECK, and one whose state alone changes keeps its comment.
func TestConstraintStateMigrationFidelity(t *testing.T) {
	const comments = `EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'a note', @level0type = N'SCHEMA', @level0name = N'fid_cs', @level1type = N'TABLE', @level1name = N'kids', @level2type = N'CONSTRAINT', @level2name = N'CK_kids_a';
GO
EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'b note', @level0type = N'SCHEMA', @level0name = N'fid_cs', @level1type = N'TABLE', @level1name = N'kids', @level2type = N'CONSTRAINT', @level2name = N'FK_kids_b';
GO
`
	restored := columnChangeFidelity(t, `CREATE SCHEMA [fid_cs];
GO
CREATE TABLE [fid_cs].[parents] ([id] INT NOT NULL CONSTRAINT [PK_parents] PRIMARY KEY);
GO
CREATE TABLE [fid_cs].[kids] (
    [id] INT NOT NULL CONSTRAINT [PK_kids] PRIMARY KEY,
    [a] INT NULL,
    [b] INT NULL,
    [c] INT NULL,
    [g] UNIQUEIDENTIFIER ROWGUIDCOL NOT NULL CONSTRAINT [DF_kids_g] DEFAULT (NEWID()),
    [h] UNIQUEIDENTIFIER NULL,
    CONSTRAINT [CK_kids_c] CHECK ([c] > 0),
    CONSTRAINT [FK_kids_c] FOREIGN KEY ([c]) REFERENCES [fid_cs].[parents] ([id])
);
GO
ALTER TABLE [fid_cs].[kids] ADD CONSTRAINT [CK_kids_a] CHECK ([a] > 0), CONSTRAINT [FK_kids_a] FOREIGN KEY ([a]) REFERENCES [fid_cs].[parents] ([id]);
GO
ALTER TABLE [fid_cs].[kids] NOCHECK CONSTRAINT [CK_kids_a], [FK_kids_a];
GO
INSERT INTO [fid_cs].[kids] ([id], [a], [b]) VALUES (1, -1, -1);
GO
ALTER TABLE [fid_cs].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_b] CHECK ([b] > 0), CONSTRAINT [FK_kids_b] FOREIGN KEY ([b]) REFERENCES [fid_cs].[parents] ([id]), CONSTRAINT [CK_kids_d] CHECK ([b] < -5);
GO
`+comments, `CREATE SCHEMA [fid_cs];
GO
CREATE TABLE [fid_cs].[parents] ([id] INT NOT NULL CONSTRAINT [PK_parents] PRIMARY KEY);
GO
CREATE TABLE [fid_cs].[kids] (
    [id] INT NOT NULL CONSTRAINT [PK_kids] PRIMARY KEY,
    [a] INT NULL,
    [b] INT NULL,
    [c] INT NULL,
    [g] UNIQUEIDENTIFIER NOT NULL CONSTRAINT [DF_kids_g] DEFAULT (NEWID()),
    [h] UNIQUEIDENTIFIER ROWGUIDCOL NULL,
    CONSTRAINT [CK_kids_c] CHECK NOT FOR REPLICATION ([c] > 0),
    CONSTRAINT [FK_kids_c] FOREIGN KEY ([c]) REFERENCES [fid_cs].[parents] ([id]) NOT FOR REPLICATION
);
GO
ALTER TABLE [fid_cs].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_a] CHECK ([a] > 0), CONSTRAINT [FK_kids_a] FOREIGN KEY ([a]) REFERENCES [fid_cs].[parents] ([id]);
GO
ALTER TABLE [fid_cs].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_b] CHECK ([b] > 0), CONSTRAINT [FK_kids_b] FOREIGN KEY ([b]) REFERENCES [fid_cs].[parents] ([id]);
GO
ALTER TABLE [fid_cs].[kids] NOCHECK CONSTRAINT [CK_kids_b], [FK_kids_b];
GO
ALTER TABLE [fid_cs].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_d] CHECK NOT FOR REPLICATION ([b] < -5);
GO
CREATE TABLE [fid_cs].[fresh] ([id] INT NOT NULL, [p] INT NULL, [g] UNIQUEIDENTIFIER ROWGUIDCOL NULL);
GO
ALTER TABLE [fid_cs].[fresh] WITH NOCHECK ADD CONSTRAINT [CK_fresh_untrusted] CHECK ([id] > 0), CONSTRAINT [FK_fresh_untrusted] FOREIGN KEY ([p]) REFERENCES [fid_cs].[parents] ([id]);
GO
ALTER TABLE [fid_cs].[fresh] ADD CONSTRAINT [CK_fresh_disabled] CHECK ([id] < 10);
GO
ALTER TABLE [fid_cs].[fresh] NOCHECK CONSTRAINT [CK_fresh_disabled];
GO
`+comments)
	comment := map[string]string{}
	for _, schema := range restored.Schemas {
		for _, table := range schema.Tables {
			for _, check := range table.CheckConstraints {
				comment[check.Name] = check.Comment
			}
			for _, fk := range table.ForeignKeys {
				comment[fk.Name] = fk.Comment
			}
		}
	}
	require.Equal(t, "a note", comment["CK_kids_a"])
	require.Equal(t, "b note", comment["FK_kids_b"])
}

// TestCommentAndTriggerStateMigrationFidelity changes comments on schemas,
// keys, indexes, constraints and triggers in place, keeps them on constraints
// and indexes the migration rebuilds, and enables and disables triggers.
func TestCommentAndTriggerStateMigrationFidelity(t *testing.T) {
	const source = `CREATE SCHEMA [fid_ct];
GO
EXEC sp_addextendedproperty 'MS_Description', N'schema', 'SCHEMA', 'fid_ct';
GO
CREATE SCHEMA [fid_ct_b];
GO
EXEC sp_addextendedproperty 'MS_Description', N'schema b', 'SCHEMA', 'fid_ct_b';
GO
CREATE TABLE [fid_ct].[parent] ([id] INT NOT NULL CONSTRAINT [PK_parent] PRIMARY KEY);
GO
CREATE TABLE [fid_ct].[child] ([id] INT NOT NULL CONSTRAINT [PK_child] PRIMARY KEY, [pid] INT NULL CONSTRAINT [FK_child_parent] FOREIGN KEY REFERENCES [fid_ct].[parent] ([id]), [v] INT NULL CONSTRAINT [CK_child_v] CHECK ([v] > 0), [w] INT NULL CONSTRAINT [CK_child_w] CHECK ([w] > 0), [x] INT NULL);
GO
CREATE INDEX [IX_child_x] ON [fid_ct].[child] ([x]);
GO
CREATE INDEX [IX_child_v] ON [fid_ct].[child] ([v]);
GO
CREATE TRIGGER [fid_ct].[tr_on] ON [fid_ct].[child] AFTER INSERT AS BEGIN SET NOCOUNT ON; END;
GO
CREATE TRIGGER [fid_ct].[tr_off] ON [fid_ct].[child] AFTER UPDATE AS BEGIN SET NOCOUNT ON; END;
GO
DISABLE TRIGGER [fid_ct].[tr_off] ON [fid_ct].[child];
GO
CREATE TRIGGER [fid_ct].[tr_body] ON [fid_ct].[child] AFTER DELETE AS BEGIN SET NOCOUNT ON; END;
GO
EXEC sp_addextendedproperty 'MS_Description', N'parent pk', 'SCHEMA', 'fid_ct', 'TABLE', 'parent', 'CONSTRAINT', 'PK_parent';
EXEC sp_addextendedproperty 'MS_Description', N'child pk', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'CONSTRAINT', 'PK_child';
EXEC sp_addextendedproperty 'MS_Description', N'fk', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'CONSTRAINT', 'FK_child_parent';
EXEC sp_addextendedproperty 'MS_Description', N'ck v', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'CONSTRAINT', 'CK_child_v';
EXEC sp_addextendedproperty 'MS_Description', N'ck w', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'CONSTRAINT', 'CK_child_w';
EXEC sp_addextendedproperty 'MS_Description', N'ix x', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'INDEX', 'IX_child_x';
EXEC sp_addextendedproperty 'MS_Description', N'ix v', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'INDEX', 'IX_child_v';
EXEC sp_addextendedproperty 'MS_Description', N'tr on', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'TRIGGER', 'tr_on';
EXEC sp_addextendedproperty 'MS_Description', N'tr body', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'TRIGGER', 'tr_body';
GO
`
	// The parent's key changes type, so the foreign key referencing it is
	// rebuilt; [v] changes type, so its check and index are rebuilt; the body
	// of tr_body changes, so it is recreated.
	columnChangeFidelity(t, source, `CREATE SCHEMA [fid_ct];
GO
EXEC sp_addextendedproperty 'MS_Description', N'schema changed', 'SCHEMA', 'fid_ct';
GO
CREATE SCHEMA [fid_ct_b];
GO
CREATE SCHEMA [fid_ct_c];
GO
EXEC sp_addextendedproperty 'MS_Description', N'schema c', 'SCHEMA', 'fid_ct_c';
GO
CREATE TABLE [fid_ct].[parent] ([id] BIGINT NOT NULL CONSTRAINT [PK_parent] PRIMARY KEY);
GO
CREATE TABLE [fid_ct].[child] ([id] INT NOT NULL CONSTRAINT [PK_child] PRIMARY KEY, [pid] BIGINT NULL CONSTRAINT [FK_child_parent] FOREIGN KEY REFERENCES [fid_ct].[parent] ([id]), [v] BIGINT NULL CONSTRAINT [CK_child_v] CHECK ([v] > 0), [w] INT NULL CONSTRAINT [CK_child_w] CHECK ([w] > 0), [x] INT NULL);
GO
ALTER TABLE [fid_ct].[child] NOCHECK CONSTRAINT [CK_child_w];
GO
CREATE INDEX [IX_child_x] ON [fid_ct].[child] ([x]);
GO
CREATE INDEX [IX_child_v] ON [fid_ct].[child] ([v]);
GO
CREATE TRIGGER [fid_ct].[tr_on] ON [fid_ct].[child] AFTER INSERT AS BEGIN SET NOCOUNT ON; END;
GO
ALTER TABLE [fid_ct].[child] DISABLE TRIGGER [tr_on];
GO
CREATE TRIGGER [fid_ct].[tr_off] ON [fid_ct].[child] AFTER UPDATE AS BEGIN SET NOCOUNT ON; END;
GO
CREATE TRIGGER [fid_ct].[tr_body] ON [fid_ct].[child] AFTER DELETE AS BEGIN SET NOCOUNT ON; SELECT 1; END;
GO
DISABLE TRIGGER [fid_ct].[tr_body] ON [fid_ct].[child];
GO
CREATE TABLE [fid_ct_c].[t] ([id] INT NOT NULL CONSTRAINT [PK_t] PRIMARY KEY, [k] INT NULL CONSTRAINT [CK_t_k] CHECK ([k] > 0));
GO
CREATE INDEX [IX_t_k] ON [fid_ct_c].[t] ([k]);
GO
CREATE TRIGGER [fid_ct_c].[tr_t] ON [fid_ct_c].[t] AFTER INSERT AS BEGIN SET NOCOUNT ON; END;
GO
DISABLE TRIGGER [fid_ct_c].[tr_t] ON [fid_ct_c].[t];
GO
EXEC sp_addextendedproperty 'MS_Description', N'parent pk', 'SCHEMA', 'fid_ct', 'TABLE', 'parent', 'CONSTRAINT', 'PK_parent';
EXEC sp_addextendedproperty 'MS_Description', N'fk', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'CONSTRAINT', 'FK_child_parent';
EXEC sp_addextendedproperty 'MS_Description', N'ck v', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'CONSTRAINT', 'CK_child_v';
EXEC sp_addextendedproperty 'MS_Description', N'ck w changed', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'CONSTRAINT', 'CK_child_w';
EXEC sp_addextendedproperty 'MS_Description', N'ix x changed', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'INDEX', 'IX_child_x';
EXEC sp_addextendedproperty 'MS_Description', N'ix v', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'INDEX', 'IX_child_v';
EXEC sp_addextendedproperty 'MS_Description', N'tr on changed', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'TRIGGER', 'tr_on';
EXEC sp_addextendedproperty 'MS_Description', N'tr off', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'TRIGGER', 'tr_off';
EXEC sp_addextendedproperty 'MS_Description', N'tr body', 'SCHEMA', 'fid_ct', 'TABLE', 'child', 'TRIGGER', 'tr_body';
EXEC sp_addextendedproperty 'MS_Description', N't pk', 'SCHEMA', 'fid_ct_c', 'TABLE', 't', 'CONSTRAINT', 'PK_t';
EXEC sp_addextendedproperty 'MS_Description', N't ck', 'SCHEMA', 'fid_ct_c', 'TABLE', 't', 'CONSTRAINT', 'CK_t_k';
EXEC sp_addextendedproperty 'MS_Description', N't ix', 'SCHEMA', 'fid_ct_c', 'TABLE', 't', 'INDEX', 'IX_t_k';
EXEC sp_addextendedproperty 'MS_Description', N't tr', 'SCHEMA', 'fid_ct_c', 'TABLE', 't', 'TRIGGER', 'tr_t';
GO
`)
}

// TestSequenceRestartFidelity migrates a used sequence to a new START WITH or
// range: it restarts only while behind the new start, so a sequence ahead of
// it is never rewound, and one past a new far bound is the server's to refuse.
func TestSequenceRestartFidelity(t *testing.T) {
	db := testcontainer.Open(t)
	ctx := context.Background()
	for _, tc := range []struct {
		name, before, after string
		next                int64
		refused             string
	}{
		{name: "unused", before: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 1;", after: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 10 MINVALUE 10;", next: 10},
		{name: "behind new start", before: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 1;\nGO\nSELECT NEXT VALUE FOR [dbo].[s];\nGO\nSELECT NEXT VALUE FOR [dbo].[s];", after: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 10;", next: 10},
		{name: "ahead of new start", before: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 1000;\nGO\nSELECT NEXT VALUE FOR [dbo].[s];", after: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 1 INCREMENT BY 2;", next: 1002},
		{name: "descending", before: "CREATE SEQUENCE [dbo].[s] AS int START WITH -1 INCREMENT BY -1 MAXVALUE -1;\nGO\nSELECT NEXT VALUE FOR [dbo].[s];", after: "CREATE SEQUENCE [dbo].[s] AS int START WITH -10 INCREMENT BY -1 MAXVALUE -10;", next: -10},
		{name: "turned around", before: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 1;\nGO\nSELECT NEXT VALUE FOR [dbo].[s];\nGO\nSELECT NEXT VALUE FOR [dbo].[s];", after: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 2000 INCREMENT BY -1;", next: 2000},
		{name: "past new MAXVALUE", before: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 50 MAXVALUE 100;", after: "CREATE SEQUENCE [dbo].[s] AS bigint START WITH 1 MAXVALUE 20;", refused: "must be between the minimum and maximum value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			execScript(t, db, "DROP SEQUENCE IF EXISTS [dbo].[s];\nGO\n"+tc.before+"\nGO\n")
			stored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
			require.NoError(t, err)
			from := catalog.New()
			require.NoError(t, from.LoadMetadata(ctx, stored))
			to, err := catalog.LoadSQL(tc.after)
			require.NoError(t, err)
			plan := catalog.GenerateMigration(from, to, catalog.Diff(from, to)).SQL()
			for _, batch := range strings.Split(plan, "\nGO\n") {
				if strings.TrimSpace(batch) == "" {
					continue
				}
				if _, err = db.ExecContext(ctx, batch); err != nil {
					break
				}
			}
			if tc.refused != "" {
				require.ErrorContains(t, err, tc.refused, plan)
				return
			}
			require.NoError(t, err, plan)
			var next int64
			require.NoError(t, db.QueryRowContext(ctx, "SELECT CAST(NEXT VALUE FOR [dbo].[s] AS bigint)").Scan(&next))
			require.Equal(t, tc.next, next, plan)
		})
	}

	// Between the check and the restart, NEXT VALUE FOR waits for the migration's transaction.
	t.Run("restart holds next value", func(t *testing.T) {
		execScript(t, db, "DROP SEQUENCE IF EXISTS [dbo].[s];\nGO\nCREATE SEQUENCE [dbo].[s] AS bigint START WITH 1;\nGO\n")
		stored, err := driver.SyncDatabase(ctx, db, testcontainer.Database(t))
		require.NoError(t, err)
		from := catalog.New()
		require.NoError(t, from.LoadMetadata(ctx, stored))
		to, err := catalog.LoadSQL("CREATE SEQUENCE [dbo].[s] AS bigint START WITH 10;")
		require.NoError(t, err)
		plan := catalog.GenerateMigration(from, to, catalog.Diff(from, to)).SQL()
		lock, _, ok := strings.Cut(plan, "IF (")
		require.True(t, ok, plan)
		// Each connection of a test's tape is a pool of one session.
		migrating, other := testcontainer.Open(t), testcontainer.Open(t)
		// Resolving the name would itself wait for the lock, so the id is read first.
		var id int64
		require.NoError(t, other.QueryRowContext(ctx, "SELECT OBJECT_ID(N'[dbo].[s]')").Scan(&id))
		_, err = migrating.ExecContext(ctx, lock)
		require.NoError(t, err, lock)
		// NEXT VALUE FOR waits for a schema stability lock, which Sch-M excludes. A
		// partitioned lock holds one row per partition.
		var held int
		err = other.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM sys.dm_tran_locks
WHERE resource_type = 'OBJECT' AND resource_associated_entity_id = %d AND request_mode = 'Sch-M' AND request_status = 'GRANT' AND request_session_id <> @@SPID`, id)).Scan(&held)
		_, rollbackErr := migrating.ExecContext(ctx, "ROLLBACK TRANSACTION")
		require.NoError(t, rollbackErr)
		require.NoError(t, err, lock)
		require.Positive(t, held, lock)
	})
}
