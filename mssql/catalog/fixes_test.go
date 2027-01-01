package catalog

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/metadata"
)

func TestDefinitionRendersSequenceOptions(t *testing.T) {
	c, err := LoadSQL(`CREATE SEQUENCE [dbo].[s] AS BIGINT START WITH 100 INCREMENT BY 2 MINVALUE 1 MAXVALUE 999 CYCLE CACHE 10;`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	for _, want := range []string{
		"CREATE SEQUENCE [dbo].[s]",
		"    AS BIGINT",
		"    START WITH 100",
		"    INCREMENT BY 2",
		"    MINVALUE 1",
		"    MAXVALUE 999",
		"    CYCLE",
		"    CACHE 10",
	} {
		require.Contains(t, def, want)
	}
}

func TestDefinitionRendersNonTableComments(t *testing.T) {
	c, err := LoadSQL(`
CREATE SEQUENCE [dbo].[s] AS INT;
GO
EXEC sp_addextendedproperty 'MS_Description', N'sequence note', 'SCHEMA', 'dbo', 'SEQUENCE', 's';
GO
CREATE VIEW [dbo].[v] AS SELECT 1 AS n;
GO
EXEC sp_addextendedproperty 'MS_Description', N'view note', 'SCHEMA', 'dbo', 'VIEW', 'v';
GO
CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END;
GO
EXEC sp_addextendedproperty 'MS_Description', N'function note', 'SCHEMA', 'dbo', 'FUNCTION', 'f';
GO
CREATE PROCEDURE [dbo].[p] AS SELECT 1;
GO
EXEC sp_addextendedproperty 'MS_Description', N'procedure note', 'SCHEMA', 'dbo', 'PROCEDURE', 'p';
`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	for _, want := range []string{
		"sp_addextendedproperty 'MS_Description', N'sequence note', 'SCHEMA', 'dbo', 'SEQUENCE', 's'",
		"sp_addextendedproperty 'MS_Description', N'view note', 'SCHEMA', 'dbo', 'VIEW', 'v'",
		"sp_addextendedproperty 'MS_Description', N'function note', 'SCHEMA', 'dbo', 'FUNCTION', 'f'",
		"sp_addextendedproperty 'MS_Description', N'procedure note', 'SCHEMA', 'dbo', 'PROCEDURE', 'p'",
	} {
		require.Contains(t, def, want)
	}
}

func TestDefinitionReplacesDefaultSchemaComment(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{
		{Name: "dbo", Comment: "default note", Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "a", Type: "int", Nullable: true}}}}},
		{Name: "app", Comment: "app note"},
	}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "IF EXISTS (SELECT 1 FROM sys.extended_properties WHERE class = 3 AND major_id = SCHEMA_ID(N'dbo') AND name = N'MS_Description')\n    EXEC sp_dropextendedproperty 'MS_Description', 'SCHEMA', 'dbo';\nGO\n\nEXEC sp_addextendedproperty 'MS_Description', N'default note', 'SCHEMA', 'dbo';")
	require.Equal(t, 1, strings.Count(def, "IF EXISTS"))
	c, err := LoadSQL(def)
	require.NoError(t, err)
	require.Equal(t, "default note", c.GetSchema("dbo").Comment)
	require.Equal(t, "app note", c.GetSchema("app").Comment)
}

func TestDefinitionSkipsCommentsWithoutADefinition(t *testing.T) {
	placeholder := func(kind, name string) string {
		return "/* Definition of " + kind + " dbo." + name + " is encrypted. */"
	}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Views: []*metadata.ViewMetadata{{
			Name:       "v",
			Definition: placeholder("view", "v"),
			Comment:    "view note",
		}},
		Functions: []*metadata.FunctionMetadata{{
			Name:       "f",
			Definition: placeholder("function", "f"),
			Comment:    "function note",
		}},
		Procedures: []*metadata.ProcedureMetadata{{
			Name:       "p",
			Definition: placeholder("procedure", "p"),
			Comment:    "procedure note",
		}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.NotContains(t, def, "sp_addextendedproperty")
}

func TestDefinitionDefersCyclicForeignKeys(t *testing.T) {
	c, err := LoadSQL(`
CREATE TABLE [dbo].[a] (
	[id] int NOT NULL,
	[b_id] int NULL,
	CONSTRAINT [PK_a] PRIMARY KEY ([id]),
	CONSTRAINT [FK_a_b] FOREIGN KEY ([b_id]) REFERENCES [dbo].[b] ([id])
);
CREATE TABLE [dbo].[b] (
	[id] int NOT NULL,
	[a_id] int NULL,
	CONSTRAINT [PK_b] PRIMARY KEY ([id]),
	CONSTRAINT [FK_b_a] FOREIGN KEY ([a_id]) REFERENCES [dbo].[a] ([id])
);
`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "ALTER TABLE [dbo].[a] ADD CONSTRAINT [FK_a_b] FOREIGN KEY")
	require.Contains(t, def, "ALTER TABLE [dbo].[b] ADD CONSTRAINT [FK_b_a] FOREIGN KEY")
}

func TestLoadSQLKeepsComputedColumnsAndFilteredIndexes(t *testing.T) {
	c, err := LoadSQL(`
CREATE TABLE [dbo].[t] (
	[id] int NOT NULL,
	[value] int NULL,
	[doubled] AS ([value] * 2) PERSISTED,
	CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
CREATE UNIQUE NONCLUSTERED INDEX [UX_t_value] ON [dbo].[t] ([value]) WHERE [value] IS NOT NULL;
`)
	require.NoError(t, err)
	table := c.GetTable("dbo", "t")
	require.NotNil(t, table)
	require.Equal(t, "AS ([value] * 2) PERSISTED", table.Columns[2].Type)
	require.Len(t, table.Indexes, 2)
	require.Equal(t, "[value] IS NOT NULL", table.Indexes[1].Predicate)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "[doubled] AS ([value] * 2) PERSISTED")
	require.Contains(t, def, "WHERE [value] IS NOT NULL")
}

func TestMigrationDropsInboundForeignKeyBeforeReplacingKey(t *testing.T) {
	from, err := LoadSQL(`
CREATE TABLE [dbo].[p] ([id] int NOT NULL, CONSTRAINT [PK_p] PRIMARY KEY ([id]));
CREATE TABLE [dbo].[c] (
	[id] int NOT NULL,
	[p_id] int NOT NULL,
	CONSTRAINT [PK_c] PRIMARY KEY ([id]),
	CONSTRAINT [FK_c_p] FOREIGN KEY ([p_id]) REFERENCES [dbo].[p] ([id])
);
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE TABLE [dbo].[p] ([id] int NOT NULL, CONSTRAINT [PK_p_new] PRIMARY KEY ([id]));
CREATE TABLE [dbo].[c] (
	[id] int NOT NULL,
	[p_id] int NOT NULL,
	CONSTRAINT [PK_c] PRIMARY KEY ([id]),
	CONSTRAINT [FK_c_p] FOREIGN KEY ([p_id]) REFERENCES [dbo].[p] ([id])
);
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP CONSTRAINT [FK_c_p]")
	require.Contains(t, sql, "DROP CONSTRAINT [PK_p]")
	require.Contains(t, sql, "ADD CONSTRAINT [FK_c_p]")
	require.Contains(t, sql, "ADD CONSTRAINT [PK_p_new]")
	require.Less(t, strings.Index(sql, "DROP CONSTRAINT [FK_c_p]"), strings.Index(sql, "DROP CONSTRAINT [PK_p]"))
	require.Less(t, strings.Index(sql, "ADD CONSTRAINT [PK_p_new]"), strings.Index(sql, "ADD CONSTRAINT [FK_c_p]"))
}

func TestMigrationDropsAndAltersSequences(t *testing.T) {
	from, err := LoadSQL(`
CREATE SEQUENCE [dbo].[s] AS INT START WITH 1 INCREMENT BY 1;
CREATE SEQUENCE [dbo].[gone] AS INT;
`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE SEQUENCE [dbo].[s] AS INT START WITH 10 INCREMENT BY 2;`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP SEQUENCE [dbo].[gone]")
	require.Contains(t, sql, "ALTER SEQUENCE [dbo].[s] RESTART WITH 10 INCREMENT BY 2")
}

func TestMigrationSequenceRangeReplays(t *testing.T) {
	const fromSQL = `CREATE SEQUENCE [dbo].[s] AS INT START WITH 1 MINVALUE 1;`
	to, err := LoadSQL(`CREATE SEQUENCE [dbo].[s] AS INT START WITH 1 MINVALUE 0;`)
	require.NoError(t, err)
	from, err := LoadSQL(fromSQL)
	require.NoError(t, err)
	plan := GenerateMigration(from, to, Diff(from, to)).SQL()
	replayed, err := LoadSQL(fromSQL)
	require.NoError(t, err)
	_, err = replayed.Exec(plan, nil)
	require.NoError(t, err)
	require.True(t, Diff(replayed, to).IsEmpty(), plan)
}

func TestExpressionComparisonKeepsLiterals(t *testing.T) {
	require.True(t, expressionsEqual("1 = 1", "1  =  1"))
	require.True(t, expressionsEqual("'x' = 'x'", "'x' = 'x'"))
	require.False(t, expressionsEqual("'a  b'", "'a b'"))
	require.False(t, expressionsEqual("'pending'", "'PENDING'"))
	require.False(t, checkExpressionsEqual("'pending'", "'PENDING'"))
	// SQL Server stores N'x' COLLATE c as (N'x') collate c.
	require.True(t, expressionsEqual("((N'x') collate latin1_general_ci_as)", "(N'x' COLLATE latin1_general_ci_as)"))
	require.True(t, expressionsEqual("([c]=(N'x'))", "[c] = N'x'"))
	require.False(t, expressionsEqual("([c]=(N'x'))", "[c] = N'X'"))
	require.False(t, expressionsEqual("([c]=(N'x'))", "[c] = 'x'"))
}

func TestMigrationDropsSchemaObjectsBeforeSchema(t *testing.T) {
	from, err := LoadSQL(`
CREATE SCHEMA [gone];
CREATE TABLE [gone].[t] ([id] int NOT NULL, CONSTRAINT [PK_gone_t] PRIMARY KEY ([id]));
CREATE VIEW [gone].[v] AS SELECT [id] FROM [gone].[t];
CREATE PROCEDURE [gone].[p] AS SELECT 1;
CREATE FUNCTION [gone].[f]() RETURNS int AS BEGIN RETURN 1 END;
CREATE SEQUENCE [gone].[s] AS INT;
`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE SCHEMA [kept];`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	for _, want := range []string{
		"DROP VIEW [gone].[v]",
		"DROP PROCEDURE [gone].[p]",
		"DROP FUNCTION [gone].[f]",
		"DROP SEQUENCE [gone].[s]",
		"DROP TABLE [gone].[t]",
		"DROP SCHEMA [gone]",
	} {
		require.Contains(t, sql, want)
	}
	require.Less(t, strings.Index(sql, "DROP VIEW [gone].[v]"), strings.Index(sql, "DROP TABLE [gone].[t]"))
	require.Less(t, strings.Index(sql, "DROP TABLE [gone].[t]"), strings.Index(sql, "DROP SCHEMA [gone]"))
}

func TestMigrationKeepsSequencePositionWhenOnlyIncrementChanges(t *testing.T) {
	from, err := LoadSQL(`CREATE SEQUENCE [dbo].[s] AS INT START WITH 1 INCREMENT BY 1;`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE SEQUENCE [dbo].[s] AS INT START WITH 1 INCREMENT BY 2;`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "INCREMENT BY 2")
	require.NotContains(t, sql, "RESTART WITH")
}

func TestMigrationRecreatesChangedComputedColumn(t *testing.T) {
	from, err := LoadSQL(`
CREATE TABLE [dbo].[t] (
	[id] int NOT NULL,
	[value] int NULL,
	[doubled] AS ([value] * 2) PERSISTED,
	CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
CREATE INDEX [IX_t_doubled] ON [dbo].[t] ([doubled]);
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE TABLE [dbo].[t] (
	[id] int NOT NULL,
	[value] int NULL,
	[doubled] AS ([value] * 3) PERSISTED,
	CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
CREATE INDEX [IX_t_doubled] ON [dbo].[t] ([doubled]);
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP INDEX [IX_t_doubled]")
	require.Contains(t, sql, "DROP COLUMN [doubled]")
	require.Contains(t, sql, "ADD [doubled] AS ([value] * 3) PERSISTED")
	require.Contains(t, sql, "CREATE INDEX [IX_t_doubled]")
	require.NotContains(t, sql, "ALTER COLUMN [doubled] AS")
}

func TestDefinitionRendersTriggers(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int", Nullable: false}},
			Triggers: []*metadata.TriggerMetadata{{
				Name: "trg", Event: "INSERT", Timing: "AFTER",
				Body: "CREATE TRIGGER [dbo].[trg] ON [dbo].[t] AFTER INSERT AS SELECT 1",
			}},
		}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "CREATE TRIGGER [dbo].[trg] ON [dbo].[t]\nAFTER INSERT\nAS\nSELECT 1")
	require.Contains(t, def, "GO")
}

func TestForeignKeyWithoutReferencedColumnsRendersValidDDL(t *testing.T) {
	c, err := LoadSQL(`
CREATE TABLE [dbo].[parent] ([id] int NOT NULL, CONSTRAINT [PK_parent] PRIMARY KEY ([id]));
CREATE TABLE [dbo].[child] (
	[id] int NOT NULL,
	[parent_id] int NOT NULL,
	CONSTRAINT [PK_child] PRIMARY KEY ([id]),
	CONSTRAINT [FK_child_parent] FOREIGN KEY ([parent_id]) REFERENCES [dbo].[parent]
);
`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "REFERENCES [dbo].[parent]")
	require.NotContains(t, def, "REFERENCES [dbo].[parent] ()")
}

func TestDefinitionEscapesClosingBrackets(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[a]]b] ([c]]d] int NOT NULL, CONSTRAINT [PK_a]]b] PRIMARY KEY ([c]]d]));`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "CREATE TABLE [dbo].[a]]b]")
	require.Contains(t, def, "[c]]d] int")
	require.Contains(t, def, "CONSTRAINT [PK_a]]b]")
}

func TestUnnamedTableConstraintsGetNames(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [code] int NOT NULL, PRIMARY KEY ([id]), UNIQUE ([code]));`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.NotContains(t, def, "CONSTRAINT []")
	require.Contains(t, def, "CONSTRAINT [PK_t_1]")
	require.Contains(t, def, "CONSTRAINT [UQ_t_2]")
}

func TestTableConstraintKeepsDescendingDirections(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [code] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id] DESC), CONSTRAINT [UQ_t] UNIQUE ([code] ASC));`)
	require.NoError(t, err)
	indexes := c.GetTable("dbo", "t").Indexes
	require.True(t, indexes[0].Descending[0])
	require.False(t, indexes[1].Descending[0])
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "PRIMARY KEY ([id] DESC)")
}

func TestDefinitionAndMigrationEncloseCheckExpression(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [CK_t] CHECK ([id] > 0));`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "CONSTRAINT [CK_t] CHECK ([id] > 0)")
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [CK_t] CHECK ([id] > 0), CONSTRAINT [CK_t2] CHECK ([id] < 100));`)
	require.NoError(t, err)
	sql := GenerateMigration(c, to, Diff(c, to)).SQL()
	require.Contains(t, sql, "CHECK ([id] < 100)")
	require.NotContains(t, sql, "CHECK (([id] < 100))")
}

func TestMigrationEmitsTriggerChanges(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	to := fromWithTrigger(t, "CREATE TRIGGER [dbo].[trg] ON [dbo].[t]\nAFTER INSERT\nAS\nSELECT 1")
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "CREATE TRIGGER [dbo].[trg] ON [dbo].[t]\nAFTER INSERT\nAS\nSELECT 1")
	back := GenerateMigration(to, from, Diff(to, from)).SQL()
	require.Contains(t, back, "DROP TRIGGER [dbo].[trg]")
}

func fromWithTrigger(t *testing.T, body string) *Catalog {
	t.Helper()
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	table := c.GetTable("dbo", "t")
	table.Triggers = []*metadata.TriggerMetadata{{Name: "trg", Event: "INSERT", Timing: "AFTER", Body: body}}
	return c
}

func TestDefinitionCreatesViewReferencedFunctionFirst(t *testing.T) {
	c, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
CREATE VIEW [dbo].[v] AS SELECT [dbo].[f]([id]) AS value FROM [dbo].[t];
CREATE FUNCTION [dbo].[f] (@id int) RETURNS int AS BEGIN RETURN @id END;
`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(def, "CREATE FUNCTION [dbo].[f]"), strings.Index(def, "CREATE VIEW [dbo].[v]"))
}

func TestMigrationRebuildsKeyAroundColumnTypeChange(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] bigint NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP CONSTRAINT [PK_t]")
	require.Contains(t, sql, "ALTER COLUMN [id] bigint NOT NULL")
	require.Contains(t, sql, "ADD CONSTRAINT [PK_t] PRIMARY KEY")
	require.Less(t, strings.Index(sql, "DROP CONSTRAINT [PK_t]"), strings.Index(sql, "ALTER COLUMN [id] bigint"))
	require.Less(t, strings.Index(sql, "ALTER COLUMN [id] bigint"), strings.Index(sql, "ADD CONSTRAINT [PK_t]"))
}

func TestDefinitionRendersSynonyms(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Synonyms: []*metadata.SynonymMetadata{{
			Name: "orders_alias", TargetServer: "srv", TargetDatabase: "db", TargetSchema: "sales", TargetName: "orders",
		}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "CREATE SYNONYM [dbo].[orders_alias] FOR [srv].[db].[sales].[orders];")
}

func TestDefinitionNormalizesAlterModules(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int", Nullable: false}},
		}},
		Views:      []*metadata.ViewMetadata{{Name: "v", Definition: "ALTER VIEW [dbo].[v] AS SELECT 1 AS n"}},
		Functions:  []*metadata.FunctionMetadata{{Name: "f", Definition: "ALTER FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END"}},
		Procedures: []*metadata.ProcedureMetadata{{Name: "p", Definition: "ALTER PROCEDURE [dbo].[p] AS SELECT 1"}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "CREATE VIEW [dbo].[v]")
	require.Contains(t, def, "CREATE FUNCTION [dbo].[f]()")
	require.Contains(t, def, "CREATE PROCEDURE [dbo].[p]")
	require.NotContains(t, def, "ALTER VIEW")
	require.NotContains(t, def, "ALTER FUNCTION")
	require.NotContains(t, def, "ALTER PROCEDURE")
}

func TestTriggerComparisonKeepsLiterals(t *testing.T) {
	oldTrigger := &metadata.TriggerMetadata{Name: "trg", Event: "INSERT", Timing: "AFTER", Body: "SELECT 'pending'"}
	newTrigger := &metadata.TriggerMetadata{Name: "trg", Event: "INSERT", Timing: "AFTER", Body: "SELECT 'PENDING'"}
	require.False(t, triggersEqual(oldTrigger, newTrigger))
}

func TestMigrationDeduplicatesCompositeKeyRebuild(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([a] int NOT NULL, [b] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([a], [b]));`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([a] bigint NOT NULL, [b] bigint NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([a], [b]));`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Equal(t, 1, strings.Count(sql, "DROP CONSTRAINT [PK_t]"))
	require.Equal(t, 1, strings.Count(sql, "ADD CONSTRAINT [PK_t]"))
}

func TestLoadSQLExtractsTriggers(t *testing.T) {
	c, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE TRIGGER [dbo].[trg] ON [dbo].[t] AFTER INSERT AS SELECT 1;
`)
	require.NoError(t, err)
	table := c.GetTable("dbo", "t")
	require.Len(t, table.Triggers, 1)
	require.Equal(t, "trg", table.Triggers[0].Name)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "CREATE TRIGGER [dbo].[trg]")
}

func TestDefinitionHonorsSkipDump(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name: "hidden", SkipDump: true,
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}},
		}},
		Views:     []*metadata.ViewMetadata{{Name: "hidden_view", SkipDump: true, Definition: "CREATE VIEW [dbo].[hidden_view] AS SELECT 1 AS n"}},
		Functions: []*metadata.FunctionMetadata{{Name: "hidden_fn", SkipDump: true, Definition: "CREATE FUNCTION [dbo].[hidden_fn]() RETURNS int AS BEGIN RETURN 1 END"}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.NotContains(t, def, "hidden")
}

func TestIndexComparisonIncludesConstraintBacking(t *testing.T) {
	plain := &metadata.IndexMetadata{Name: "ux", Type: "NONCLUSTERED", Unique: true, Expressions: []string{"a"}, Descending: []bool{false}}
	constraint := &metadata.IndexMetadata{Name: "ux", Type: "NONCLUSTERED", Unique: true, IsConstraint: true, Expressions: []string{"a"}, Descending: []bool{false}}
	require.False(t, indexesEqual(plain, constraint))
}

func TestAlterColumnKeepsCollationOnTypeChange(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([v] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([v]));`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([v] varchar(40) COLLATE Latin1_General_CS_AS NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([v]));`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "ALTER COLUMN [v] varchar(40) COLLATE Latin1_General_CS_AS NOT NULL")
}

func TestDropFunctionFollowsSchemaBoundView(t *testing.T) {
	from, err := LoadSQL(`
CREATE SCHEMA [s];
CREATE TABLE [s].[t] ([id] int NOT NULL, CONSTRAINT [PK_s_t] PRIMARY KEY ([id]));
CREATE FUNCTION [s].[f]() RETURNS int AS BEGIN RETURN 1 END;
CREATE VIEW [s].[v] WITH SCHEMABINDING AS SELECT [s].[f]() AS n;
`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE SCHEMA [s];`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Less(t, strings.Index(sql, "DROP VIEW [s].[v]"), strings.Index(sql, "DROP FUNCTION [s].[f]"))
}

func TestIdentityChangeIsExplicitlyUnsupported(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int IDENTITY(1,1) NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int IDENTITY(1,10) NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "UNSUPPORTED: identity property change")
	require.NotContains(t, sql, "DROP COLUMN [id]")
}

func TestDefinitionAndMigrationRenderXMLIndexes(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "doc", Type: "xml", Nullable: true}},
			Indexes: []*metadata.IndexMetadata{
				{Name: "pxml", Type: "XML", Expressions: []string{"doc"}, Definition: "PRIMARY"},
				{Name: "sxml", Type: "XML", Expressions: []string{"doc"}, Definition: "USING XML INDEX pxml FOR PATH"},
			},
		}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "CREATE PRIMARY XML INDEX [pxml] ON [dbo].[t] ([doc]);")
	require.Contains(t, def, "CREATE XML INDEX [sxml] ON [dbo].[t] ([doc])\nUSING XML INDEX [pxml] FOR PATH;")

	from := New()
	require.NoError(t, from.LoadMetadata(t.Context(), &metadata.DatabaseSchemaMetadata{}))
	to := New()
	require.NoError(t, to.LoadMetadata(t.Context(), meta))
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "CREATE PRIMARY XML INDEX [pxml] ON [dbo].[t] ([doc])")
	require.Contains(t, sql, "USING XML INDEX [pxml] FOR PATH")
}

func TestIndexIncludeColumnsSurviveExtractionAndDiff(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [payload] int NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [payload] int NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
CREATE INDEX [IX_t_payload] ON [dbo].[t] ([id]) INCLUDE ([payload]);
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "INCLUDE ([payload])")
}

func TestSequenceNoCacheSurvivesExtraction(t *testing.T) {
	c, err := LoadSQL(`CREATE SEQUENCE [dbo].[s] AS INT START WITH 1 INCREMENT BY 1 NO CACHE;`)
	require.NoError(t, err)
	require.Equal(t, "NO CACHE", c.GetSchema("dbo").Sequences[0].CacheSize)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "NO CACHE")
}

func TestIdentityColumnIsNotNullable(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int IDENTITY(1,1));`)
	require.NoError(t, err)
	require.False(t, c.GetTable("dbo", "t").Columns[0].Nullable)
}

func TestUnnamedDefaultGetsConstraintName(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] int DEFAULT (0), CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] int DEFAULT (1), CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP CONSTRAINT [DF_t_v]")
	require.Contains(t, sql, "ADD CONSTRAINT [DF_t_v] DEFAULT (1) FOR [v]")
}

func TestInboundForeignKeyRebuiltForStandaloneUniqueIndex(t *testing.T) {
	from, err := LoadSQL(`
CREATE TABLE [dbo].[p] ([id] int NOT NULL, CONSTRAINT [PK_p] PRIMARY KEY ([id]));
CREATE UNIQUE INDEX [UX_p_id] ON [dbo].[p] ([id] ASC);
CREATE TABLE [dbo].[c] ([id] int NOT NULL, [p_id] int NOT NULL, CONSTRAINT [PK_c] PRIMARY KEY ([id]), CONSTRAINT [FK_c_p] FOREIGN KEY ([p_id]) REFERENCES [dbo].[p] ([id]));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE TABLE [dbo].[p] ([id] int NOT NULL, CONSTRAINT [PK_p] PRIMARY KEY ([id]));
CREATE UNIQUE INDEX [UX_p_id] ON [dbo].[p] ([id] DESC);
CREATE TABLE [dbo].[c] ([id] int NOT NULL, [p_id] int NOT NULL, CONSTRAINT [PK_c] PRIMARY KEY ([id]), CONSTRAINT [FK_c_p] FOREIGN KEY ([p_id]) REFERENCES [dbo].[p] ([id]));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP CONSTRAINT [FK_c_p]")
	require.Contains(t, sql, "DROP INDEX [UX_p_id]")
	require.Contains(t, sql, "ADD CONSTRAINT [FK_c_p]")
	require.Less(t, strings.Index(sql, "DROP CONSTRAINT [FK_c_p]"), strings.Index(sql, "DROP INDEX [UX_p_id]"))
}

func TestComputedColumnRebuildDropsDependentCheck(t *testing.T) {
	from, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([a] int NOT NULL, [c] AS ([a] + 1) PERSISTED, CONSTRAINT [CK_c] CHECK ([c] > 0));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([a] int NOT NULL, [c] AS ([a] + 2) PERSISTED, CONSTRAINT [CK_c] CHECK ([c] > 0));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP CONSTRAINT [CK_c]")
	require.Contains(t, sql, "DROP COLUMN [c]")
	require.Contains(t, sql, "ADD CONSTRAINT [CK_c] CHECK ([c] > 0)")
	require.Less(t, strings.Index(sql, "DROP CONSTRAINT [CK_c]"), strings.Index(sql, "DROP COLUMN [c]"))
	require.Less(t, strings.Index(sql, "DROP COLUMN [c]"), strings.Index(sql, "ADD CONSTRAINT [CK_c]"))
}

func TestLoadSQLExtractsXMLIndexes(t *testing.T) {
	c, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([doc] xml NULL);
CREATE PRIMARY XML INDEX [pxml] ON [dbo].[t] ([doc]);
CREATE XML INDEX [sxml] ON [dbo].[t] ([doc]) USING XML INDEX [pxml] FOR PATH;
`)
	require.NoError(t, err)
	indexes := c.GetTable("dbo", "t").Indexes
	require.Len(t, indexes, 2)
	require.Empty(t, indexes[0].Clauses)
	require.Equal(t, []string{"USING XML INDEX [pxml] FOR PATH"}, indexes[1].Clauses)
}

func TestSynonymDiffAndMigration(t *testing.T) {
	from := New()
	require.NoError(t, from.LoadMetadata(t.Context(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:     "dbo",
		Synonyms: []*metadata.SynonymMetadata{{Name: "old", TargetSchema: "dbo", TargetName: "a"}},
	}}}))
	to := New()
	require.NoError(t, to.LoadMetadata(t.Context(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:     "dbo",
		Synonyms: []*metadata.SynonymMetadata{{Name: "new", TargetSchema: "dbo", TargetName: "b"}},
	}}}))
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP SYNONYM [dbo].[old]")
	require.Contains(t, sql, "CREATE SYNONYM [dbo].[new] FOR [dbo].[b]")
}

func TestSequenceTypeChangeIsExplicitlyUnsupported(t *testing.T) {
	from, err := LoadSQL(`CREATE SEQUENCE [dbo].[s] AS INT START WITH 1;`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE SEQUENCE [dbo].[s] AS BIGINT START WITH 1;`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "UNSUPPORTED: sequence [dbo].[s] data type change")
	require.NotContains(t, sql, "DROP SEQUENCE")
}

func TestExtendedPropertyEscapesNames(t *testing.T) {
	sql := generateTableCommentSQL("ADD", "dbo", "O'Brien", "it's")
	require.Contains(t, sql, "'TABLE', 'O''Brien'")
	require.Contains(t, sql, "N'it''s'")
}

func TestForeignKeyUnqualifiedTargetUsesDefaultSchema(t *testing.T) {
	c, err := LoadSQL(`
CREATE SCHEMA [app];
CREATE TABLE [dbo].[parent] ([id] int NOT NULL, CONSTRAINT [PK_parent] PRIMARY KEY ([id]));
CREATE TABLE [app].[child] ([id] int NOT NULL, [parent_id] int NULL, CONSTRAINT [PK_child] PRIMARY KEY ([id]), CONSTRAINT [FK_child_parent] FOREIGN KEY ([parent_id]) REFERENCES [parent] ([id]));
`)
	require.NoError(t, err)
	fk := c.GetTable("app", "child").ForeignKeys[0]
	require.Equal(t, "dbo", fk.ReferencedSchema)
}

func TestComputedRebuildDropsCoveringIndex(t *testing.T) {
	from, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([a] int NOT NULL, [c] AS ([a] + 1) PERSISTED);
CREATE INDEX [IX_t] ON [dbo].[t] ([a]) INCLUDE ([c]);
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([a] int NOT NULL, [c] AS ([a] + 2) PERSISTED);
CREATE INDEX [IX_t] ON [dbo].[t] ([a]) INCLUDE ([c]);
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP INDEX [IX_t]")
	require.Contains(t, sql, "DROP COLUMN [c]")
	require.Contains(t, sql, "INCLUDE ([c])")
}

func TestLoadSQLExtractsSynonyms(t *testing.T) {
	c, err := LoadSQL(`CREATE SYNONYM [dbo].[alias] FOR [srv].[db].[sales].[orders];`)
	require.NoError(t, err)
	synonyms := c.GetSchema("dbo").Synonyms
	require.Len(t, synonyms, 1)
	require.Equal(t, "srv", synonyms[0].TargetServer)
	require.Equal(t, "db", synonyms[0].TargetDatabase)
	require.Equal(t, "sales", synonyms[0].TargetSchema)
	require.Equal(t, "orders", synonyms[0].TargetName)
}

func TestSynonymDropsBeforeSchema(t *testing.T) {
	from := New()
	require.NoError(t, from.LoadMetadata(t.Context(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:     "app",
		Synonyms: []*metadata.SynonymMetadata{{Name: "s", TargetSchema: "dbo", TargetName: "t"}},
	}}}))
	to := New()
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Less(t, strings.Index(sql, "DROP SYNONYM [app].[s]"), strings.Index(sql, "DROP SCHEMA [app]"))
}

func TestDefinitionCreatesFunctionBeforeTableDefault(t *testing.T) {
	c, err := LoadSQL(`
CREATE FUNCTION [dbo].[initial_value]() RETURNS int AS BEGIN RETURN 1 END;
CREATE TABLE [dbo].[t] ([id] int NOT NULL CONSTRAINT [DF_t_id] DEFAULT ([dbo].[initial_value]()), CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(def, "CREATE FUNCTION [dbo].[initial_value]"), strings.Index(def, "CREATE TABLE [dbo].[t]"))
}

func TestFilteredColumnstoreIndexRendersPredicate(t *testing.T) {
	c, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([active] bit NOT NULL, [amount] int NULL);
CREATE NONCLUSTERED COLUMNSTORE INDEX [ix] ON [dbo].[t] ([amount]) WHERE [active] = 1;
`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "CREATE NONCLUSTERED COLUMNSTORE INDEX [ix] ON [dbo].[t] (\n    [amount]\n)\nWHERE [active] = 1;")
	empty := New()
	sql := GenerateMigration(empty, c, Diff(empty, c)).SQL()
	require.Contains(t, sql, "WHERE [active] = 1")
}

func TestSynonymKeepsEmptyMultipartComponent(t *testing.T) {
	synonym := &metadata.SynonymMetadata{Name: "s", TargetDatabase: "otherdb", TargetName: "target"}
	require.Equal(t, "[otherdb]..[target]", synonymTarget(synonym))
}

func TestDefinitionOrdersPrimaryXMLBeforeSecondary(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "doc", Type: "xml"}},
			Indexes: []*metadata.IndexMetadata{
				{Name: "A_path", Type: "XML", Expressions: []string{"doc"}, Definition: "USING XML INDEX Z_primary FOR PATH"},
				{Name: "Z_primary", Type: "XML", Expressions: []string{"doc"}, Definition: "PRIMARY"},
			},
		}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(def, "CREATE PRIMARY XML INDEX [Z_primary]"), strings.Index(def, "CREATE XML INDEX [A_path]"))
}

func TestSkipDumpTableIsNotDroppedWithItsSchema(t *testing.T) {
	from := New()
	require.NoError(t, from.LoadMetadata(t.Context(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:   "app",
		Tables: []*metadata.TableMetadata{{Name: "protected", SkipDump: true, Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}}},
	}}}))
	to := New()
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "DROP TABLE [app].[protected]")
	require.NotContains(t, sql, "DROP SCHEMA [app]")
	require.Contains(t, sql, "UNSUPPORTED: schema [app]")
}

func TestCaseDistinctTableNamesCoexist(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[Foo] ([a] int); CREATE TABLE [dbo].[foo] ([b] int);`)
	require.NoError(t, err)
	require.Len(t, c.GetSchema("dbo").Tables, 2)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "[Foo]")
	require.Contains(t, def, "[foo]")
}

func TestIndexIncludeColumnWithComma(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [a,b] int NULL); CREATE INDEX [ix] ON [dbo].[t] ([id]) INCLUDE ([a,b]);`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "INCLUDE ([a,b])")
	require.NotContains(t, def, "INCLUDE ([a], [b])")
}

func TestExtendedPropertyNamedArguments(t *testing.T) {
	c, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL);
EXEC sp_addextendedproperty @value=N'a description', @name=N'MS_Description', @level0type=N'SCHEMA', @level0name=N'dbo', @level1type=N'TABLE', @level1name=N't';
`)
	require.NoError(t, err)
	require.Equal(t, "a description", c.GetTable("dbo", "t").Comment)
}

func TestDefinitionSkipsTriggersOnSkippedObjects(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name: "hidden", SkipDump: true,
			Triggers: []*metadata.TriggerMetadata{{
				Name: "trg_hidden", Body: "CREATE TRIGGER [dbo].[trg_hidden] ON [dbo].[hidden] AFTER INSERT AS SELECT 1",
			}},
		}},
		Views: []*metadata.ViewMetadata{{
			Name: "hidden_view", SkipDump: true,
			Definition: "CREATE VIEW [dbo].[hidden_view] AS SELECT 1 AS n",
			Triggers: []*metadata.TriggerMetadata{{
				Name: "trg_hidden_view", Body: "CREATE TRIGGER [dbo].[trg_hidden_view] ON [dbo].[hidden_view] AFTER INSERT AS SELECT 1",
			}},
		}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.NotContains(t, def, "trg_hidden")
	require.NotContains(t, def, "hidden")
}

func TestMigrationDropsDefaultAroundColumnTypeChange(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] int NOT NULL CONSTRAINT [DF_v] DEFAULT (0), CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] bigint NOT NULL CONSTRAINT [DF_v] DEFAULT (0), CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP CONSTRAINT [DF_v]")
	require.Contains(t, sql, "ALTER COLUMN [v] bigint NOT NULL")
	require.Contains(t, sql, "ADD CONSTRAINT [DF_v] DEFAULT (0) FOR [v]")
	require.Less(t, strings.Index(sql, "DROP CONSTRAINT [DF_v]"), strings.Index(sql, "ALTER COLUMN [v]"))
	require.Less(t, strings.Index(sql, "ALTER COLUMN [v]"), strings.Index(sql, "ADD CONSTRAINT [DF_v]"))
}

func TestMigrationRebuildsComputedColumnForNullability(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([a] int NULL, [c] AS ([a] + 1) PERSISTED, CONSTRAINT [PK_t] PRIMARY KEY ([a]));`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([a] int NULL, [c] AS ([a] + 1) PERSISTED NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([a]));`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP COLUMN [c]")
	require.Contains(t, sql, "ADD [c] AS ([a] + 1) PERSISTED NOT NULL")
	require.NotContains(t, sql, "ALTER COLUMN [c] AS")
}

func TestMigrationDropsFunctionDefaultOnceForRemovedColumn(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END;
GO
CREATE TABLE [dbo].[t] (
	[id] int NOT NULL,
	[v] int NOT NULL CONSTRAINT [DF_v] DEFAULT ([dbo].[f]()),
	CONSTRAINT [PK_t] PRIMARY KEY ([id])
);
`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Equal(t, 1, strings.Count(sql, "DROP CONSTRAINT [DF_v]"), sql)
	require.Contains(t, sql, "DROP COLUMN [v]")
}

func TestMigrationSeparatesTableDropFromRoutineCreation(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE PROCEDURE [dbo].[p] AS SELECT 1;`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	dropAt := strings.Index(sql, "DROP TABLE [dbo].[t]")
	goAt := strings.Index(sql[dropAt:], "GO")
	createAt := strings.Index(sql, "CREATE PROCEDURE [dbo].[p]")
	require.GreaterOrEqual(t, dropAt, 0)
	require.GreaterOrEqual(t, goAt, 0)
	require.GreaterOrEqual(t, createAt, 0)
	require.Less(t, dropAt+goAt, createAt)
}

func TestGetTableResolvesCaseDistinctNames(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[Foo] ([a] int); CREATE TABLE [dbo].[foo] ([b] int);`)
	require.NoError(t, err)
	require.Equal(t, "Foo", c.GetTable("dbo", "Foo").Name)
	require.Equal(t, "foo", c.GetTable("dbo", "foo").Name)
}

func TestMigrationUpdatesViewComments(t *testing.T) {
	from, err := LoadSQL(`
CREATE VIEW [dbo].[v] AS SELECT 1 AS n;
GO
EXEC sp_addextendedproperty 'MS_Description', N'old', 'SCHEMA', 'dbo', 'VIEW', 'v';
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE VIEW [dbo].[v] AS SELECT 1 AS n;
GO
EXEC sp_addextendedproperty 'MS_Description', N'new', 'SCHEMA', 'dbo', 'VIEW', 'v';
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP VIEW [dbo].[v]")
	require.Contains(t, sql, "sp_addextendedproperty")
	require.Contains(t, sql, "N'new'")
}

func TestMigrationKeepsSkippedTrigger(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int", Nullable: false}},
			Triggers: []*metadata.TriggerMetadata{{
				Name: "trg", SkipDump: true, Body: "CREATE TRIGGER [dbo].[trg] ON [dbo].[t] AFTER INSERT AS SELECT 1",
			}},
		}},
	}}}
	from := New()
	require.NoError(t, from.LoadMetadata(context.Background(), meta))
	to := New()
	require.NoError(t, to.LoadMetadata(context.Background(), proto.Clone(meta).(*metadata.DatabaseSchemaMetadata)))
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "DROP TRIGGER")
}

// TestColumnLevelKeyWithColumns checks that a PRIMARY KEY or UNIQUE written
// beside a column and naming its own columns keys those columns, as
// `ALTER TABLE a ADD x a UNIQUE(x)` does: `x int, y int UNIQUE(x)` is a
// unique index on x, and y keeps its nullability.
func TestColumnLevelKeyWithColumns(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([x] int, [y] int UNIQUE([x]), [z] int PRIMARY KEY ([x]));`)
	require.NoError(t, err)
	table := c.GetTable("dbo", "t")
	require.NotNil(t, table)
	byName := map[string]*metadata.IndexMetadata{}
	for _, ix := range table.Indexes {
		byName[ix.Name] = ix
	}
	unique := byName["UQ_t_1"]
	require.NotNil(t, unique)
	require.Equal(t, []string{"x"}, unique.Expressions)
	primary := byName["PK_t_2"]
	require.NotNil(t, primary)
	require.Equal(t, []string{"x"}, primary.Expressions)
	for _, col := range table.Columns {
		if col.Name == "y" {
			require.True(t, col.Nullable, "y is not the key's column")
		}
		if col.Name == "x" {
			require.False(t, col.Nullable, "the primary key holds x")
		}
	}
}

// TestColumnLevelKeyNamesALaterColumn checks the same for a key whose column
// the CREATE TABLE body has not reached yet: the primary key's columns allow
// no NULL once every column exists.
func TestColumnLevelKeyNamesALaterColumn(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([x] int PRIMARY KEY ([y]), [y] int NULL);`)
	require.NoError(t, err)
	table := c.GetTable("dbo", "t")
	require.NotNil(t, table)
	for _, col := range table.Columns {
		if col.Name == "y" {
			require.False(t, col.Nullable, "the primary key holds y")
		}
	}
}

func TestLoadMetadataReloadReplacesPrimaryDatabaseRegistration(t *testing.T) {
	c := New()
	ctx := context.Background()

	require.NoError(t, c.LoadMetadata(ctx, &metadata.DatabaseSchemaMetadata{
		Name: "db_old",
		Schemas: []*metadata.SchemaMetadata{{
			Name:   "dbo",
			Tables: []*metadata.TableMetadata{{Name: "old_tbl"}},
		}},
	}))
	require.Equal(t, []string{"db_old"}, c.Databases())
	require.NotNil(t, c.DatabaseCatalog("db_old"))

	require.NoError(t, c.LoadMetadata(ctx, &metadata.DatabaseSchemaMetadata{
		Name: "db_new",
		Schemas: []*metadata.SchemaMetadata{{
			Name:   "dbo",
			Tables: []*metadata.TableMetadata{{Name: "new_tbl"}},
		}},
	}))
	require.Equal(t, []string{"db_new"}, c.Databases())
	require.Nil(t, c.DatabaseCatalog("db_old"))
	require.NotNil(t, c.DatabaseCatalog("db_new"))
	require.NotNil(t, c.GetTable("dbo", "new_tbl"))
}

func TestGetDatabaseMetadata(t *testing.T) {
	t.Run("empty SQL returns default dbo schema", func(t *testing.T) {
		meta, err := GetDatabaseMetadata("")
		require.NoError(t, err)
		require.Len(t, meta.Schemas, 1)
		require.Equal(t, "dbo", meta.Schemas[0].Name)
		require.Empty(t, meta.Schemas[0].Tables)
	})

	t.Run("invalid syntax returns parse error", func(t *testing.T) {
		_, err := GetDatabaseMetadata("CREATE TABLE [dbo].[t] (")
		require.Error(t, err)
	})

	t.Run("extracts tables, constraints, indexes, and routines", func(t *testing.T) {
		meta, err := GetDatabaseMetadata(`
CREATE SCHEMA [sales];
GO
CREATE TABLE [sales].[orders] (
	[id] INT IDENTITY(1,1) NOT NULL,
	[amount] DECIMAL(10,2) CONSTRAINT [DF_orders_amount] DEFAULT (0),
	[status] INT DEFAULT 1,
	CONSTRAINT [PK_orders] PRIMARY KEY CLUSTERED ([id])
);
GO
CREATE NONCLUSTERED INDEX [IX_orders_amount] ON [sales].[orders] ([amount] DESC) WHERE [amount] > 0;
`)
		require.NoError(t, err)
		require.Len(t, meta.Schemas, 1)
		require.Equal(t, "sales", meta.Schemas[0].Name)
		require.Len(t, meta.Schemas[0].Tables, 1)
		table := meta.Schemas[0].Tables[0]
		require.Equal(t, "orders", table.Name)
		require.Equal(t, "DF_orders_amount", table.Columns[1].DefaultConstraintName)
		require.Equal(t, "", table.Columns[2].DefaultConstraintName)
		require.Len(t, table.Indexes, 2)
		require.Equal(t, "[amount] > 0", table.Indexes[1].Predicate)
	})

	t.Run("preserves case-distinct schema names without merging tables", func(t *testing.T) {
		ddl := `
CREATE TABLE [s].[t] ([a] INT NOT NULL);
CREATE TABLE [S].[t] ([b] INT NOT NULL);
ALTER TABLE [S].[t] ADD CONSTRAINT [PK_S_t] PRIMARY KEY ([b]);
`
		meta, err := GetDatabaseMetadata(ddl)
		require.NoError(t, err)
		require.Len(t, meta.Schemas, 2)
		require.Equal(t, "S", meta.Schemas[0].Name)
		require.Len(t, meta.Schemas[0].Tables, 1)
		require.Len(t, meta.Schemas[0].Tables[0].Columns, 1)
		require.Equal(t, "b", meta.Schemas[0].Tables[0].Columns[0].Name)
		require.Len(t, meta.Schemas[0].Tables[0].Indexes, 1)
		require.Equal(t, "s", meta.Schemas[1].Name)
		require.Len(t, meta.Schemas[1].Tables, 1)
		require.Len(t, meta.Schemas[1].Tables[0].Columns, 1)
		require.Equal(t, "a", meta.Schemas[1].Tables[0].Columns[0].Name)
		require.Empty(t, meta.Schemas[1].Tables[0].Indexes)

		cat, err := LoadSQL(ddl)
		require.NoError(t, err)
		require.NotNil(t, cat.GetTable("s", "t"))
		require.Equal(t, "a", cat.GetTable("s", "t").Columns[0].Name)
		require.NotNil(t, cat.GetTable("s", "T"))
		require.Equal(t, "a", cat.GetTable("s", "T").Columns[0].Name)
		require.NotNil(t, cat.GetTable("S", "t"))
		require.Equal(t, "b", cat.GetTable("S", "t").Columns[0].Name)
		require.NotNil(t, cat.GetTable("S", "T"))
		require.Equal(t, "b", cat.GetTable("S", "T").Columns[0].Name)
		require.True(t, Diff(cat, cat).IsEmpty())
	})

	t.Run("keeps indexes on views", func(t *testing.T) {
		ddl := `
CREATE VIEW [dbo].[v] WITH SCHEMABINDING AS SELECT 1 AS [id];
GO
CREATE UNIQUE CLUSTERED INDEX [ix_v] ON [dbo].[v] ([id]);
GO
CREATE TABLE [dbo].[t] ([id] INT NOT NULL);
`
		meta, err := GetDatabaseMetadata(ddl)
		require.NoError(t, err)
		require.Len(t, meta.Schemas, 1)
		require.Len(t, meta.Schemas[0].Views, 1)
		require.Len(t, meta.Schemas[0].Views[0].Indexes, 1)
		require.Len(t, meta.Schemas[0].Tables, 1)
		require.Equal(t, "t", meta.Schemas[0].Tables[0].Name)

		cat, loadErr := LoadSQL(ddl)
		require.NoError(t, loadErr)
		require.Len(t, cat.GetView("dbo", "v").Indexes, 1)
	})

	t.Run("avoids synthetic DF_ name collisions on unnamed defaults", func(t *testing.T) {
		ddl := `
CREATE TABLE [dbo].[a_b] ([c] INT NOT NULL DEFAULT 0);
CREATE TABLE [dbo].[a] ([b_c] INT NOT NULL DEFAULT 1);
`
		meta, err := GetDatabaseMetadata(ddl)
		require.NoError(t, err)
		require.Len(t, meta.Schemas[0].Tables, 2)
		require.Empty(t, meta.Schemas[0].Tables[0].Columns[0].DefaultConstraintName)
		require.Empty(t, meta.Schemas[0].Tables[1].Columns[0].DefaultConstraintName)
	})
}

func TestGetTableDefinition(t *testing.T) {
	t.Run("nil or SkipDump table returns empty", func(t *testing.T) {
		got, err := GetTableDefinition("dbo", nil, nil)
		require.NoError(t, err)
		require.Empty(t, got)

		got, err = GetTableDefinition("dbo", &metadata.TableMetadata{Name: "t", SkipDump: true}, nil)
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("empty schema falls back to dbo", func(t *testing.T) {
		got, err := GetTableDefinition("", &metadata.TableMetadata{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int", Nullable: false}},
		}, nil)
		require.NoError(t, err)
		require.Equal(t, "CREATE TABLE [dbo].[t] (\n    [id] int NOT NULL\n);\n\n", got)
	})

	t.Run("renders constraints, indexes, and comments", func(t *testing.T) {
		table := &metadata.TableMetadata{
			Name:    "orders",
			Comment: "order records",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "int", IsIdentity: true, IdentitySeed: 1, IdentityIncrement: 1, Nullable: false},
				{Name: "total", Type: "decimal(10,2)", Default: "((0))", DefaultConstraintName: "DF_orders_total", Nullable: false, Comment: "gross total"},
			},
			Indexes: []*metadata.IndexMetadata{
				{Name: "PK_orders", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}},
				{Name: "IX_orders_total", Type: "NONCLUSTERED", Expressions: []string{"total"}, Descending: []bool{true}, Predicate: "[total] > 0"},
			},
			CheckConstraints: []*metadata.CheckConstraintMetadata{
				{Name: "CK_orders_total", Expression: "([total]>=(0))"},
			},
		}
		got, err := GetTableDefinition("sales", table, nil)
		require.NoError(t, err)
		require.Contains(t, got, "CREATE TABLE [sales].[orders] (")
		require.Contains(t, got, "[id] int IDENTITY(1,1) NOT NULL")
		require.Contains(t, got, "[total] decimal(10,2) CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL")
		require.Contains(t, got, "CONSTRAINT [PK_orders] PRIMARY KEY CLUSTERED ([id] ASC)")
		require.Contains(t, got, "CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))")
		require.Contains(t, got, "CREATE NONCLUSTERED INDEX [IX_orders_total] ON\n[sales].[orders] (\n    [total] DESC\n)\nWHERE [total] > 0;")
		require.Contains(t, got, "sp_addextendedproperty")
	})
}

func TestMigrationIgnoresFunctionNameInsideDefaultLiteral(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END;
GO
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] varchar(20) NOT NULL CONSTRAINT [DF_v] DEFAULT ('foo'), CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] varchar(20) NOT NULL CONSTRAINT [DF_v] DEFAULT ('foo'), CONSTRAINT [PK_t] PRIMARY KEY ([id]));`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "DROP CONSTRAINT [DF_v]")
}

func TestMigrationReaddsComputedColumnCommentAfterRebuild(t *testing.T) {
	commentRebuildMetadata := func(computedType string) *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Tables: []*metadata.TableMetadata{{
				Name: "t",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id", Type: "int", Nullable: false},
					{Name: "a", Type: "int", Nullable: true},
					{Name: "c", Type: computedType, Nullable: true, Comment: "note"},
				},
				Indexes: []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
			}},
		}}}
	}
	from := New()
	require.NoError(t, from.LoadMetadata(context.Background(), commentRebuildMetadata("AS ([a] + 1) PERSISTED")))
	to := New()
	require.NoError(t, to.LoadMetadata(context.Background(), commentRebuildMetadata("AS ([a] + 2) PERSISTED")))
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP COLUMN [c]")
	require.Contains(t, sql, "sp_addextendedproperty")
}

func TestMigrationScopesFunctionDefaultCleanupBySchema(t *testing.T) {
	from, err := LoadSQL(`
CREATE SCHEMA [a];
CREATE SCHEMA [b];
GO
CREATE FUNCTION [a].[f]() RETURNS int AS BEGIN RETURN 1 END;
GO
CREATE FUNCTION [b].[f]() RETURNS int AS BEGIN RETURN 2 END;
GO
CREATE TABLE [b].[t] ([id] int NOT NULL, [v] int NOT NULL CONSTRAINT [DF_v] DEFAULT ([b].[f]()), CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE SCHEMA [b];
GO
CREATE FUNCTION [b].[f]() RETURNS int AS BEGIN RETURN 2 END;
GO
CREATE TABLE [b].[t] ([id] int NOT NULL, [v] int NOT NULL CONSTRAINT [DF_v] DEFAULT ([b].[f]()), CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "DROP CONSTRAINT [DF_v]")
}

func TestDefinitionHoistsTransitiveFunctionDependencies(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name: "t",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "int", Nullable: false},
				{Name: "v", Type: "int", Nullable: false, Default: "([dbo].[outer_value]())"},
			},
			Indexes: []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
		}},
		Functions: []*metadata.FunctionMetadata{
			{Name: "outer_value", Definition: "CREATE FUNCTION [dbo].[outer_value]() RETURNS int AS BEGIN RETURN [dbo].[inner_value]() END"},
			{Name: "inner_value", Definition: "CREATE FUNCTION [dbo].[inner_value]() RETURNS int AS BEGIN RETURN 1 END"},
		},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	innerAt := strings.Index(def, "CREATE FUNCTION [dbo].[inner_value]")
	outerAt := strings.Index(def, "CREATE FUNCTION [dbo].[outer_value]")
	tableAt := strings.Index(def, "CREATE TABLE [dbo].[t]")
	require.GreaterOrEqual(t, innerAt, 0)
	require.GreaterOrEqual(t, outerAt, 0)
	require.GreaterOrEqual(t, tableAt, 0)
	require.Less(t, innerAt, outerAt)
	require.Less(t, outerAt, tableAt)
}

func TestDefinitionHoistsCrossSchemaTransitiveFunctionDependencies(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{
		{
			Name: "app",
			Tables: []*metadata.TableMetadata{{
				Name: "t",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id", Type: "int", Nullable: false},
					{Name: "v", Type: "int", Nullable: false, Default: "([app].[outer_value]())"},
				},
			}},
			Functions: []*metadata.FunctionMetadata{{
				Name:       "outer_value",
				Definition: "CREATE FUNCTION [app].[outer_value]() RETURNS int AS BEGIN RETURN [core].[inner_value]() END",
			}},
		},
		{
			Name: "core",
			Functions: []*metadata.FunctionMetadata{{
				Name:       "inner_value",
				Definition: "CREATE FUNCTION [core].[inner_value]() RETURNS int AS BEGIN RETURN 1 END",
			}},
		},
	}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	innerAt := strings.Index(def, "CREATE FUNCTION [core].[inner_value]")
	outerAt := strings.Index(def, "CREATE FUNCTION [app].[outer_value]")
	tableAt := strings.Index(def, "CREATE TABLE [app].[t]")
	require.GreaterOrEqual(t, innerAt, 0)
	require.Less(t, innerAt, outerAt)
	require.Less(t, outerAt, tableAt)
}

func TestDefinitionOrdersSchemaBoundFunctionAfterPrerequisiteTable(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{
			{
				Name:    "lookup",
				Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int", Nullable: false}},
				Indexes: []*metadata.IndexMetadata{{Name: "PK_lookup", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
			},
			{
				Name: "t",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id", Type: "int", Nullable: false},
					{Name: "v", Type: "int", Nullable: false, Default: "([dbo].[lookup_value]())"},
				},
				Indexes: []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
			},
		},
		Functions: []*metadata.FunctionMetadata{{
			Name:       "lookup_value",
			Definition: "CREATE FUNCTION [dbo].[lookup_value]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([id]) FROM [dbo].[lookup]) END",
		}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	lookupAt := strings.Index(def, "CREATE TABLE [dbo].[lookup]")
	functionAt := strings.Index(def, "CREATE FUNCTION [dbo].[lookup_value]")
	tableAt := strings.Index(def, "CREATE TABLE [dbo].[t]")
	require.GreaterOrEqual(t, lookupAt, 0)
	require.Less(t, lookupAt, functionAt)
	require.Less(t, functionAt, tableAt)
	// CREATE FUNCTION must start a new batch after CREATE TABLE.
	require.Contains(t, def[lookupAt:functionAt], "GO")
}

func TestDefinitionDefersCyclicSchemaBoundFunctionDefault(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name: "t",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "int", Nullable: false},
				{Name: "v", Type: "int", Nullable: false, Default: "([dbo].[self_val]())", DefaultConstraintName: "DF_t_v"},
			},
		}},
		Functions: []*metadata.FunctionMetadata{{
			Name:       "self_val",
			Definition: "CREATE FUNCTION [dbo].[self_val]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT ISNULL(MAX([id]), 0) FROM [dbo].[t]) END",
		}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	tableAt := strings.Index(def, "CREATE TABLE [dbo].[t]")
	fnAt := strings.Index(def, "CREATE FUNCTION [dbo].[self_val]")
	alterAt := strings.Index(def, "ALTER TABLE [dbo].[t] ADD CONSTRAINT [DF_t_v] DEFAULT ([dbo].[self_val]()) FOR [v];")
	require.GreaterOrEqual(t, tableAt, 0)
	require.Less(t, tableAt, fnAt)
	require.Less(t, fnAt, alterAt)
}

func TestExpressionsEqualNormalizesDefaultParenthesizationAndCase(t *testing.T) {
	require.True(t, expressionsEqual("(0)", "((0))"))
	require.True(t, expressionsEqual("0", "((0))"))
	require.True(t, expressionsEqual("GETDATE()", "(getdate())"))
	require.True(t, expressionsEqual("(SYSUTCDATETIME())", "(sysutcdatetime())"))
	require.True(t, expressionsEqual("'active'", "('active')"))
	require.True(t, expressionsEqual("N'hi'", "(N'hi')"))
	require.True(t, expressionsEqual("-1", "((-1))"))

	require.False(t, expressionsEqual("(0)", "(1)"))
	require.False(t, expressionsEqual("'pending'", "'PENDING'"))
	require.False(t, expressionsEqual("(1 + 2) * 3", "1 + 2 * 3"))
	require.False(t, expressionsEqual("", "(0)"))
}

func TestTypesEqualNormalizesImplicitParameters(t *testing.T) {
	require.True(t, typesEqual("datetime2", "datetime2(7)"))
	require.True(t, typesEqual("datetimeoffset", "datetimeoffset(7)"))
	require.True(t, typesEqual("time", "time(7)"))
	require.True(t, typesEqual("decimal", "decimal(18, 0)"))
	require.True(t, typesEqual("decimal(10)", "decimal(10,0)"))
	require.True(t, typesEqual("dec(10)", "decimal(10, 0)"))
	require.True(t, typesEqual("numeric", "numeric(18,0)"))
	require.True(t, typesEqual("numeric(12)", "numeric(12, 0)"))
	require.True(t, typesEqual("float", "float(53)"))
	require.True(t, typesEqual("real", "real(24)"))
	require.True(t, typesEqual("varchar", "varchar(1)"))
	require.True(t, typesEqual("nvarchar", "nvarchar(1)"))
	require.True(t, typesEqual("char", "char(1)"))
	require.True(t, typesEqual("nchar", "nchar(1)"))
	require.True(t, typesEqual("binary", "binary(1)"))
	require.True(t, typesEqual("varbinary", "varbinary(1)"))
	require.True(t, typesEqual("integer", "int"))

	require.False(t, typesEqual("datetime2", "datetime2(3)"))
	require.False(t, typesEqual("decimal(10,2)", "decimal(10,0)"))
	require.False(t, typesEqual("varchar(1)", "varchar(20)"))
	require.False(t, typesEqual("real", "float"))

	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([v] datetime2 NULL);`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([v] datetime2(7) NULL);`)
	require.NoError(t, err)
	require.Empty(t, GenerateMigration(from, to, Diff(from, to)).SQL())
}

func TestMigrationReplacesFunctionUsedByChangedCheckConstraint(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END;
GO
CREATE TABLE [dbo].[t] ([v] int NOT NULL CONSTRAINT [CK_t_v] CHECK ([dbo].[f]() = 1));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 2 END;
GO
CREATE TABLE [dbo].[t] ([v] int NOT NULL CONSTRAINT [CK_t_v] CHECK ([dbo].[f]() = 2));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "UNSUPPORTED")
	dropCheck := strings.Index(sql, "DROP CONSTRAINT [CK_t_v]")
	dropFn := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
	createFn := strings.Index(sql, "CREATE FUNCTION [dbo].[f]")
	addCheck := strings.Index(sql, "ADD CONSTRAINT [CK_t_v] CHECK ([dbo].[f]() = 2)")
	require.GreaterOrEqual(t, dropCheck, 0)
	require.Less(t, dropCheck, dropFn)
	require.Less(t, dropFn, createFn)
	require.Less(t, createFn, addCheck)
}

func TestMigrationReplacesFunctionUsedByUnchangedCheckConstraint(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END;
GO
CREATE TABLE [dbo].[t] ([v] int NOT NULL CONSTRAINT [CK_t_v] CHECK ([dbo].[f]() > 0));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 2 END;
GO
CREATE TABLE [dbo].[t] ([v] int NOT NULL CONSTRAINT [CK_t_v] CHECK ([dbo].[f]() > 0));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "UNSUPPORTED")
	dropCheck := strings.Index(sql, "DROP CONSTRAINT [CK_t_v]")
	dropFn := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
	createFn := strings.Index(sql, "CREATE FUNCTION [dbo].[f]")
	addCheck := strings.Index(sql, "ADD CONSTRAINT [CK_t_v] CHECK ([dbo].[f]() > 0)")
	require.GreaterOrEqual(t, dropCheck, 0)
	require.Less(t, dropCheck, dropFn)
	require.Less(t, dropFn, createFn)
	require.Less(t, createFn, addCheck)
}

func TestMigrationRebuildsSchemaBoundViewsCallingReplacedFunction(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS n;
GO
CREATE VIEW [dbo].[v2] WITH SCHEMABINDING AS SELECT [n] FROM [dbo].[v1];
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS n;
GO
CREATE VIEW [dbo].[v2] WITH SCHEMABINDING AS SELECT [n] FROM [dbo].[v1];
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "UNSUPPORTED")
	dropV2 := strings.Index(sql, "DROP VIEW [dbo].[v2]")
	dropV1 := strings.Index(sql, "DROP VIEW [dbo].[v1]")
	dropFn := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
	createFn := strings.Index(sql, "CREATE FUNCTION [dbo].[f]")
	createV1 := strings.Index(sql, "CREATE VIEW [dbo].[v1]")
	createV2 := strings.Index(sql, "CREATE VIEW [dbo].[v2]")
	require.GreaterOrEqual(t, dropV2, 0)
	require.Less(t, dropV2, dropV1)
	require.Less(t, dropV1, dropFn)
	require.Less(t, dropFn, createFn)
	require.Less(t, createFn, createV1)
	require.Less(t, createV1, createV2)
}

func TestMigrationDropsSchemaBoundFunctionBeforeDroppedTable(t *testing.T) {
	t.Run("both function and table dropped", func(t *testing.T) {
		from, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([id]) FROM [dbo].[t]) END;
`)
		require.NoError(t, err)
		to := New()
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.NotContains(t, sql, "UNSUPPORTED")
		dropFn := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
		dropTable := strings.Index(sql, "DROP TABLE [dbo].[t]")
		require.GreaterOrEqual(t, dropFn, 0)
		require.Less(t, dropFn, dropTable)
	})

	t.Run("function kept still blocks table drop", func(t *testing.T) {
		from, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([id]) FROM [dbo].[t]) END;
`)
		require.NoError(t, err)
		to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([id]) FROM [dbo].[t]) END;
`)
		require.NoError(t, err)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.Contains(t, sql, "UNSUPPORTED")
		require.NotContains(t, sql, "DROP TABLE [dbo].[t]")
	})
}

func TestDefinitionHoistsUnicodeFunctionDependencies(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name: "t",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "int", Nullable: false},
				{Name: "v", Type: "int", Nullable: false, Default: "(dbo.外层函数())"},
			},
		}},
		Functions: []*metadata.FunctionMetadata{
			{Name: "外层函数", Definition: "CREATE FUNCTION dbo.外层函数() RETURNS int AS BEGIN RETURN dbo.内层函数() END"},
			{Name: "内层函数", Definition: "CREATE FUNCTION dbo.内层函数() RETURNS int AS BEGIN RETURN 1 END"},
		},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	innerAt := strings.Index(def, "CREATE FUNCTION dbo.内层函数")
	outerAt := strings.Index(def, "CREATE FUNCTION dbo.外层函数")
	tableAt := strings.Index(def, "CREATE TABLE [dbo].[t]")
	require.GreaterOrEqual(t, innerAt, 0)
	require.Less(t, innerAt, outerAt)
	require.Less(t, outerAt, tableAt)
}

func TestMigrationRebuildsMixedSchemaBoundFunctionAndViewGraph(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE VIEW [dbo].[v2] WITH SCHEMABINDING AS SELECT [dbo].[g]() AS [m];
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE VIEW [dbo].[v2] WITH SCHEMABINDING AS SELECT [dbo].[g]() AS [m];
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "UNSUPPORTED")

	dropV2 := strings.Index(sql, "DROP VIEW [dbo].[v2]")
	dropG := strings.Index(sql, "DROP FUNCTION [dbo].[g]")
	dropV1 := strings.Index(sql, "DROP VIEW [dbo].[v1]")
	dropF := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
	createF := strings.Index(sql, "CREATE FUNCTION [dbo].[f]")
	createV1 := strings.Index(sql, "CREATE VIEW [dbo].[v1]")
	createG := strings.Index(sql, "CREATE FUNCTION [dbo].[g]")
	createV2 := strings.Index(sql, "CREATE VIEW [dbo].[v2]")

	require.GreaterOrEqual(t, dropV2, 0)
	require.Less(t, dropV2, dropG)
	require.Less(t, dropG, dropV1)
	require.Less(t, dropV1, dropF)
	require.Less(t, dropF, createF)
	require.Less(t, createF, createV1)
	require.Less(t, createV1, createG)
	require.Less(t, createG, createV2)
}

func TestDefinitionHandlesNestedBlockCommentsInFunctionDependencies(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name: "t",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "int", Nullable: false},
				{Name: "v", Type: "int", Nullable: false, Default: "([dbo].[outer_fn]())"},
			},
		}},
		Functions: []*metadata.FunctionMetadata{
			{
				Name:       "outer_fn",
				Definition: "CREATE FUNCTION [dbo].[outer_fn]() RETURNS int AS BEGIN RETURN /* outer /* inner */ don't remove */ [dbo].[inner_fn]() END",
			},
			{
				Name:       "inner_fn",
				Definition: "CREATE FUNCTION [dbo].[inner_fn]() RETURNS int AS BEGIN RETURN 1 END",
			},
		},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	innerAt := strings.Index(def, "CREATE FUNCTION [dbo].[inner_fn]")
	outerAt := strings.Index(def, "CREATE FUNCTION [dbo].[outer_fn]")
	tableAt := strings.Index(def, "CREATE TABLE [dbo].[t]")
	require.GreaterOrEqual(t, innerAt, 0)
	require.Less(t, innerAt, outerAt)
	require.Less(t, outerAt, tableAt)
}

func TestMigrationDropsScheduledCheckBeforeEarlyFunctionDrop(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE TABLE [dbo].[t] ([v] int NOT NULL CONSTRAINT [CK_t_v] CHECK ([dbo].[g]() = 1));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE TABLE [dbo].[t] ([v] int NOT NULL CONSTRAINT [CK_t_v] CHECK ([dbo].[g]() = 2));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "UNSUPPORTED")
	require.Equal(t, 1, strings.Count(sql, "DROP CONSTRAINT [CK_t_v]"), sql)
	dropCheck := strings.Index(sql, "DROP CONSTRAINT [CK_t_v]")
	dropG := strings.Index(sql, "DROP FUNCTION [dbo].[g]")
	dropV1 := strings.Index(sql, "DROP VIEW [dbo].[v1]")
	dropF := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
	createF := strings.Index(sql, "CREATE FUNCTION [dbo].[f]")
	createV1 := strings.Index(sql, "CREATE VIEW [dbo].[v1]")
	createG := strings.Index(sql, "CREATE FUNCTION [dbo].[g]")
	addCheck := strings.Index(sql, "ADD CONSTRAINT [CK_t_v] CHECK ([dbo].[g]() = 2)")
	require.GreaterOrEqual(t, dropCheck, 0)
	require.Less(t, dropCheck, dropG)
	require.Less(t, dropG, dropV1)
	require.Less(t, dropV1, dropF)
	require.Less(t, dropF, createF)
	require.Less(t, createF, createV1)
	require.Less(t, createV1, createG)
	require.Less(t, createG, addCheck)
}

func TestMigrationGuardsRebuiltFunctionUsedByUnchangedComputedColumn(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END;
GO
CREATE FUNCTION [dbo].[g](@x int) RETURNS int WITH SCHEMABINDING AS BEGIN RETURN @x + [dbo].[f]() END;
GO
CREATE TABLE [dbo].[t] ([a] int NOT NULL, [c] AS ([dbo].[g]([a])) PERSISTED);
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END;
GO
CREATE FUNCTION [dbo].[g](@x int) RETURNS int WITH SCHEMABINDING AS BEGIN RETURN @x + [dbo].[f]() END;
GO
CREATE TABLE [dbo].[t] ([a] int NOT NULL, [c] AS ([dbo].[g]([a])) PERSISTED);
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "UNSUPPORTED")
	require.Contains(t, sql, "computed column")
	require.NotContains(t, sql, "DROP FUNCTION [dbo].[g]")
	require.NotContains(t, sql, "DROP FUNCTION [dbo].[f]")
}

func TestMigrationRebuildsSchemaBoundFunctionReadingAlteredView(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() + 1 AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "UNSUPPORTED")
	require.Equal(t, 1, strings.Count(sql, "DROP VIEW [dbo].[v1]"), sql)
	require.Equal(t, 1, strings.Count(sql, "CREATE VIEW [dbo].[v1]"), sql)
	dropG := strings.Index(sql, "DROP FUNCTION [dbo].[g]")
	dropV1 := strings.Index(sql, "DROP VIEW [dbo].[v1]")
	dropF := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
	createF := strings.Index(sql, "CREATE FUNCTION [dbo].[f]")
	createV1 := strings.Index(sql, "CREATE VIEW [dbo].[v1]")
	createG := strings.Index(sql, "CREATE FUNCTION [dbo].[g]")
	require.GreaterOrEqual(t, dropG, 0)
	require.Less(t, dropG, dropV1)
	require.Less(t, dropV1, dropF)
	require.Less(t, dropF, createF)
	require.Less(t, createF, createV1)
	require.Less(t, createV1, createG)
}

func TestMigrationDefersChangedDefaultCallingViewDependentFunction(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] int NOT NULL CONSTRAINT [DF_t_v] DEFAULT ([dbo].[g]()), CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] int NOT NULL CONSTRAINT [DF_t_v] DEFAULT ([dbo].[g]() + 1), CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "UNSUPPORTED")
	require.Equal(t, 1, strings.Count(sql, "DROP CONSTRAINT [DF_t_v]"), sql)
	require.Equal(t, 1, strings.Count(sql, "ADD CONSTRAINT [DF_t_v]"), sql)
	dropDF := strings.Index(sql, "DROP CONSTRAINT [DF_t_v]")
	dropG := strings.Index(sql, "DROP FUNCTION [dbo].[g]")
	dropV1 := strings.Index(sql, "DROP VIEW [dbo].[v1]")
	dropF := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
	createF := strings.Index(sql, "CREATE FUNCTION [dbo].[f]")
	createV1 := strings.Index(sql, "CREATE VIEW [dbo].[v1]")
	createG := strings.Index(sql, "CREATE FUNCTION [dbo].[g]")
	addDF := strings.Index(sql, "ADD CONSTRAINT [DF_t_v] DEFAULT ([dbo].[g]() + 1) FOR [v]")
	require.GreaterOrEqual(t, dropDF, 0)
	require.Less(t, dropDF, dropG)
	require.Less(t, dropG, dropV1)
	require.Less(t, dropV1, dropF)
	require.Less(t, dropF, createF)
	require.Less(t, createF, createV1)
	require.Less(t, createV1, createG)
	require.Less(t, createG, addDF)
}

func TestMigrationDeduplicatesRestoredAndDeferredViewDependentDefault(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] int NULL CONSTRAINT [DF_t_v] DEFAULT ([dbo].[g]()), CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [v] int NOT NULL CONSTRAINT [DF_t_v] DEFAULT ([dbo].[g]()), CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "UNSUPPORTED")
	require.Equal(t, 1, strings.Count(sql, "DROP CONSTRAINT [DF_t_v]"), sql)
	require.Equal(t, 1, strings.Count(sql, "ADD CONSTRAINT [DF_t_v]"), sql)
	require.Less(t, strings.Index(sql, "CREATE FUNCTION [dbo].[g]"), strings.Index(sql, "ADD CONSTRAINT [DF_t_v]"))
}

func TestDefinitionExcludesCTEReferenceFromTableDependencies(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name: "t",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "int", Nullable: false},
				{Name: "c", Type: "AS ([dbo].[cte_fn]([id])) PERSISTED", Nullable: true},
			},
		}},
		Functions: []*metadata.FunctionMetadata{{
			Name:       "cte_fn",
			Definition: "CREATE FUNCTION [dbo].[cte_fn](@x int) RETURNS int WITH SCHEMABINDING AS BEGIN DECLARE @r int; WITH t AS (SELECT @x + 1 AS n) SELECT @r = n FROM t; RETURN @r END",
		}},
	}}}
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	fnAt := strings.Index(def, "CREATE FUNCTION [dbo].[cte_fn]")
	tableAt := strings.Index(def, "CREATE TABLE [dbo].[t]")
	require.GreaterOrEqual(t, fnAt, 0)
	require.Less(t, fnAt, tableAt)
}

func TestMigrationGuardsNewComputedColumnCallingViewDependentFunction(t *testing.T) {
	from, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END;
GO
CREATE VIEW [dbo].[v1] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n];
GO
CREATE FUNCTION [dbo].[g]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT MAX([n]) FROM [dbo].[v1]) END;
GO
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [c] AS ([dbo].[g]()), CONSTRAINT [PK_t] PRIMARY KEY ([id]));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "UNSUPPORTED")
	require.Contains(t, sql, "computed column")
	require.NotContains(t, sql, "ADD [c] AS")
}

func TestMigrationDropsSchemaBoundFunctionWithComputedConsumerAndPrerequisiteTable(t *testing.T) {
	t.Run("drops consumer table, function, and prerequisite table in order", func(t *testing.T) {
		from, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT COUNT_BIG(*) FROM [dbo].[t]) END;
GO
CREATE TABLE [dbo].[u] ([id] int NOT NULL, [c] AS ([dbo].[f]()), CONSTRAINT [PK_u] PRIMARY KEY ([id]));
`)
		require.NoError(t, err)
		to, err := LoadSQL(``)
		require.NoError(t, err)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.NotContains(t, sql, "UNSUPPORTED")
		dropU := strings.Index(sql, "DROP TABLE [dbo].[u]")
		dropF := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
		dropT := strings.Index(sql, "DROP TABLE [dbo].[t]")
		require.GreaterOrEqual(t, dropU, 0)
		require.Less(t, dropU, dropF)
		require.Less(t, dropF, dropT)
	})

	t.Run("rejects dropping prerequisite table when altered table retains computed column", func(t *testing.T) {
		from, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT COUNT_BIG(*) FROM [dbo].[t]) END;
GO
CREATE TABLE [dbo].[u] ([id] int NOT NULL, [c] AS ([dbo].[f]()), CONSTRAINT [PK_u] PRIMARY KEY ([id]));
`)
		require.NoError(t, err)
		to, err := LoadSQL(`
CREATE TABLE [dbo].[u] ([id] int NOT NULL, [extra] int NULL, [c] AS ([dbo].[f]()), CONSTRAINT [PK_u] PRIMARY KEY ([id]));
`)
		require.NoError(t, err)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.Contains(t, sql, "UNSUPPORTED")
		require.NotContains(t, sql, "DROP TABLE [dbo].[t]")
	})

	t.Run("drops independent consumer table directly in cycle fallback", func(t *testing.T) {
		from := New()
		require.NoError(t, from.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Tables: []*metadata.TableMetadata{
				{
					Name: "t",
					Columns: []*metadata.ColumnMetadata{
						{Name: "id", Type: "int", Nullable: false},
						{Name: "v", Type: "int", Nullable: false, Default: "([dbo].[f]())", DefaultConstraintName: "DF_t_v"},
					},
					Indexes: []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
				},
				{
					Name: "u",
					Columns: []*metadata.ColumnMetadata{
						{Name: "id", Type: "int", Nullable: false},
						{Name: "c", Type: "AS ([dbo].[f]())", Nullable: true},
					},
					CheckConstraints: []*metadata.CheckConstraintMetadata{{Name: "CK_u_c", Expression: "([c]>=(0))"}},
					Indexes:          []*metadata.IndexMetadata{{Name: "PK_u", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
				},
			},
			Functions: []*metadata.FunctionMetadata{{
				Name:       "f",
				Definition: "CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT COUNT_BIG(*) FROM [dbo].[t]) END",
			}},
		}}}))
		to, err := LoadSQL(``)
		require.NoError(t, err)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.NotContains(t, sql, "UNSUPPORTED")
		require.NotContains(t, sql, "ALTER TABLE [dbo].[u] DROP COLUMN [c]")
		dropU := strings.Index(sql, "DROP TABLE [dbo].[u]")
		dropDF := strings.Index(sql, "ALTER TABLE [dbo].[t] DROP CONSTRAINT [DF_t_v]")
		dropF := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
		dropT := strings.Index(sql, "DROP TABLE [dbo].[t]")
		require.GreaterOrEqual(t, dropU, 0)
		require.Less(t, dropU, dropF)
		require.GreaterOrEqual(t, dropDF, 0)
		require.Less(t, dropDF, dropF)
		require.Less(t, dropF, dropT)
	})

	t.Run("drops checks before computed column on bound table in cycle fallback", func(t *testing.T) {
		from := New()
		require.NoError(t, from.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Tables: []*metadata.TableMetadata{{
				Name: "t",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id", Type: "int", Nullable: false},
					{Name: "c", Type: "AS ([dbo].[f]())", Nullable: true},
				},
				CheckConstraints: []*metadata.CheckConstraintMetadata{{Name: "CK_t_c", Expression: "([c]>=(0))"}},
				Indexes:          []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
			}},
			Functions: []*metadata.FunctionMetadata{{
				Name:       "f",
				Definition: "CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT COUNT_BIG(*) FROM [dbo].[t]) END",
			}},
		}}}))
		to, err := LoadSQL(``)
		require.NoError(t, err)
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.NotContains(t, sql, "UNSUPPORTED")
		dropCK := strings.Index(sql, "ALTER TABLE [dbo].[t] DROP CONSTRAINT [CK_t_c]")
		dropCol := strings.Index(sql, "ALTER TABLE [dbo].[t] DROP COLUMN [c]")
		dropF := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
		dropT := strings.Index(sql, "DROP TABLE [dbo].[t]")
		require.GreaterOrEqual(t, dropCK, 0)
		require.Less(t, dropCK, dropCol)
		require.Less(t, dropCol, dropF)
		require.Less(t, dropF, dropT)
	})
}

func TestMigrationGuardsSkipDumpSchemaBoundConsumers(t *testing.T) {
	t.Run("rejects replacing function called by SkipDump schema-bound view", func(t *testing.T) {
		from := New()
		require.NoError(t, from.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Functions: []*metadata.FunctionMetadata{{
				Name:       "f",
				Definition: "CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END",
			}},
			Views: []*metadata.ViewMetadata{{
				Name:       "v_skip",
				Definition: "CREATE VIEW [dbo].[v_skip] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n]",
				SkipDump:   true,
			}},
		}}}))
		to := New()
		require.NoError(t, to.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Functions: []*metadata.FunctionMetadata{{
				Name:       "f",
				Definition: "CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END",
			}},
			Views: []*metadata.ViewMetadata{{
				Name:       "v_skip",
				Definition: "CREATE VIEW [dbo].[v_skip] WITH SCHEMABINDING AS SELECT [dbo].[f]() AS [n]",
				SkipDump:   true,
			}},
		}}}))
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.Contains(t, sql, "UNSUPPORTED")
		require.Contains(t, sql, "SkipDump")
		require.NotContains(t, sql, "DROP FUNCTION [dbo].[f]")
	})

	t.Run("rejects replacing function called by SkipDump schema-bound function", func(t *testing.T) {
		from := New()
		require.NoError(t, from.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Functions: []*metadata.FunctionMetadata{
				{
					Name:       "f",
					Definition: "CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 1 END",
				},
				{
					Name:       "g_skip",
					Definition: "CREATE FUNCTION [dbo].[g_skip]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN [dbo].[f]() END",
					SkipDump:   true,
				},
			},
		}}}))
		to := New()
		require.NoError(t, to.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Functions: []*metadata.FunctionMetadata{
				{
					Name:       "f",
					Definition: "CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN 2 END",
				},
				{
					Name:       "g_skip",
					Definition: "CREATE FUNCTION [dbo].[g_skip]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN [dbo].[f]() END",
					SkipDump:   true,
				},
			},
		}}}))
		sql := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.Contains(t, sql, "UNSUPPORTED")
		require.Contains(t, sql, "SkipDump")
		require.NotContains(t, sql, "DROP FUNCTION [dbo].[f]")
	})
}

func TestMigrationDefersFunctionReadingAlteredTableBeforeDependentCheck(t *testing.T) {
	from, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [a] int NOT NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT COUNT_BIG([a]) FROM [dbo].[t]) END;
GO
CREATE TABLE [dbo].[u] ([id] int NOT NULL, [v] int NOT NULL, CONSTRAINT [PK_u] PRIMARY KEY ([id]), CONSTRAINT [CK_u_v] CHECK ([dbo].[f]() >= 0));
`)
	require.NoError(t, err)
	to, err := LoadSQL(`
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [a] int NOT NULL, [b] int NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE FUNCTION [dbo].[f]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT COUNT_BIG([b]) FROM [dbo].[t]) END;
GO
CREATE TABLE [dbo].[u] ([id] int NOT NULL, [v] int NOT NULL, CONSTRAINT [PK_u] PRIMARY KEY ([id]), CONSTRAINT [CK_u_v] CHECK ([dbo].[f]() >= 1));
`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.NotContains(t, sql, "UNSUPPORTED")
	dropCK := strings.Index(sql, "DROP CONSTRAINT [CK_u_v]")
	dropF := strings.Index(sql, "DROP FUNCTION [dbo].[f]")
	alterT := strings.Index(sql, "ALTER TABLE [dbo].[t] ADD [b] int NULL")
	createF := strings.Index(sql, "CREATE FUNCTION [dbo].[f]")
	addCK := strings.Index(sql, "ADD CONSTRAINT [CK_u_v] CHECK ([dbo].[f]() >= 1)")
	require.GreaterOrEqual(t, dropCK, 0)
	require.Less(t, dropCK, dropF)
	require.Less(t, dropF, alterT)
	require.Less(t, alterT, createF)
	require.Less(t, createF, addCK)
}

func TestGetDatabaseMetadataSequenceUsesExplicitSchema(t *testing.T) {
	meta, err := GetDatabaseMetadata(`
CREATE SCHEMA audit;
CREATE SEQUENCE audit.EventSeq AS BIGINT;
`)
	require.NoError(t, err)
	require.Equal(t, []*metadata.SchemaMetadata{
		{
			Name:   "audit",
			Tables: []*metadata.TableMetadata{},
			Sequences: []*metadata.SequenceMetadata{
				{
					Name:     "EventSeq",
					DataType: "BIGINT",
				},
			},
		},
	}, meta.Schemas)
}

func TestGetDatabaseMetadataColumnForeignKeyUsesDefaultSchemaFallback(t *testing.T) {
	meta, err := GetDatabaseMetadata(`
CREATE SCHEMA sales;
CREATE TABLE sales.customers (
    id INT PRIMARY KEY
);
CREATE TABLE sales.orders (
    id INT PRIMARY KEY,
    customer_id INT REFERENCES customers(id)
);
`)
	require.NoError(t, err)

	var orders *metadata.TableMetadata
	for _, table := range meta.Schemas[0].Tables {
		if table.Name == "orders" {
			orders = table
			break
		}
	}
	require.NotNil(t, orders)
	require.Len(t, orders.ForeignKeys, 1)
	require.Equal(t, "dbo", orders.ForeignKeys[0].ReferencedSchema)
	require.Equal(t, "customers", orders.ForeignKeys[0].ReferencedTable)
	require.Equal(t, []string{"customer_id"}, orders.ForeignKeys[0].Columns)
	require.Equal(t, []string{"id"}, orders.ForeignKeys[0].ReferencedColumns)
}

func TestExtendedPropertyConstraintCommentDoesNotPolluteTableComment(t *testing.T) {
	meta, err := GetDatabaseMetadata(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, CONSTRAINT [CK_t] CHECK ([id] > 0));
EXEC sp_addextendedproperty @name = N'MS_Description', @value = N'ck comment',
  @level0type = N'SCHEMA', @level0name = N'dbo',
  @level1type = N'TABLE', @level1name = N't',
  @level2type = N'CONSTRAINT', @level2name = N'CK_t';`)
	require.NoError(t, err)
	require.Empty(t, meta.Schemas[0].Tables[0].Comment)
}

func TestDefinitionHoistsReferencedFunctionsAndKeepsUnreferencedLast(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name: "t",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "int", Nullable: false},
				{Name: "v", Type: "int", Nullable: false, Default: "([dbo].[f]())"},
			},
			Indexes: []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
		}},
		Views: []*metadata.ViewMetadata{{Name: "v1", Definition: "CREATE VIEW [dbo].[v1] AS SELECT [dbo].[g]() AS x"}},
		Functions: []*metadata.FunctionMetadata{
			{Name: "f", Definition: "CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END"},
			{Name: "g", Definition: "CREATE FUNCTION [dbo].[g]() RETURNS int AS BEGIN RETURN 2 END"},
			{Name: "h", Definition: "CREATE FUNCTION [dbo].[h]() RETURNS int AS BEGIN RETURN 3 END"},
		},
	}}}
	got, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)

	at := func(s string) int {
		i := strings.Index(got, s)
		require.GreaterOrEqual(t, i, 0, "missing %q", s)
		return i
	}
	require.Less(t, at("CREATE FUNCTION [dbo].[f]"), at("CREATE TABLE [dbo].[t]"))
	require.Less(t, at("CREATE FUNCTION [dbo].[g]"), at("CREATE VIEW [dbo].[v1]"))
	require.Less(t, at("CREATE VIEW [dbo].[v1]"), at("CREATE FUNCTION [dbo].[h]"))
}

func TestMigrationSequencesTriggersAndSynonyms(t *testing.T) {
	loadMeta := func(t *testing.T, meta *metadata.DatabaseSchemaMetadata) *Catalog {
		t.Helper()
		c := New()
		require.NoError(t, c.LoadMetadata(t.Context(), meta))
		return c
	}

	sequence := func(increment string) *metadata.DatabaseSchemaMetadata {
		meta := &metadata.DatabaseSchemaMetadata{}
		if increment != "" {
			meta.Schemas = []*metadata.SchemaMetadata{{Name: "dbo", Sequences: []*metadata.SequenceMetadata{{
				Name: "seq", DataType: "bigint", Start: "1", Increment: increment,
			}}}}
		}
		return meta
	}

	triggerBody := "CREATE TRIGGER [dbo].[trg] ON [dbo].[t] AFTER INSERT AS BEGIN SELECT 1 END"
	withTrigger := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:     "t",
			Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "int", Nullable: false}},
			Indexes:  []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
			Triggers: []*metadata.TriggerMetadata{{Name: "trg", Body: triggerBody}},
		}},
	}}}
	withoutTrigger := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int", Nullable: false}},
			Indexes: []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
		}},
	}}}

	synonym := func(synonyms []*metadata.SynonymMetadata) *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo", Synonyms: synonyms,
		}}}
	}

	tests := []struct {
		name string
		old  *metadata.DatabaseSchemaMetadata
		new  *metadata.DatabaseSchemaMetadata
		want string
	}{
		{name: "create sequence keeps the options", old: sequence(""), new: sequence("1"), want: "CREATE SEQUENCE [dbo].[seq] AS bigint START WITH 1 INCREMENT BY 1;\nGO\n"},
		{name: "alter sequence", old: sequence("1"), new: sequence("5"), want: "ALTER SEQUENCE [dbo].[seq] INCREMENT BY 5 NO CYCLE;\nGO\n"},
		{name: "drop sequence", old: sequence("1"), new: sequence(""), want: "DROP SEQUENCE [dbo].[seq];\nGO\n"},
		{name: "create trigger", old: withoutTrigger, new: withTrigger, want: "\nGO\nCREATE TRIGGER [dbo].[trg] ON [dbo].[t]\nAFTER INSERT\nAS\nBEGIN SELECT 1 END\nGO\n"},
		{name: "drop trigger", old: withTrigger, new: withoutTrigger, want: "DROP TRIGGER [dbo].[trg];\nGO\n\n"},
		{name: "create synonym", old: synonym(nil), new: synonym([]*metadata.SynonymMetadata{{Name: "s1", TargetSchema: "dbo", TargetName: "t"}}), want: "CREATE SYNONYM [dbo].[s1] FOR [dbo].[t];\nGO\n"},
		{name: "drop synonym", old: synonym([]*metadata.SynonymMetadata{{Name: "s1", TargetSchema: "dbo", TargetName: "t"}}), new: synonym(nil), want: "DROP SYNONYM [dbo].[s1];\nGO\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			from := loadMeta(t, tc.old)
			to := loadMeta(t, tc.new)
			got := GenerateMigration(from, to, Diff(from, to)).SQL()
			require.Equal(t, tc.want, got)
		})
	}
}

// TestOmittedCollationResolvesToDatabaseDefault holds that a column written
// without COLLATE compares as the database's default collation once the synced
// side carries it, and as no difference while no side does.
func TestOmittedCollationResolvesToDatabaseDefault(t *testing.T) {
	withCollation := func(c *Catalog, collation string) *Catalog {
		meta := c.Metadata()
		meta.Collation = collation
		out := New()
		require.NoError(t, out.LoadMetadata(context.Background(), meta))
		return out
	}
	omitted, err := LoadSQL(`CREATE TABLE [dbo].[t] ([v] varchar(20) NULL);`)
	require.NoError(t, err)
	explicit, err := LoadSQL(`CREATE TABLE [dbo].[t] ([v] varchar(20) COLLATE Latin1_General_CI_AS NULL);`)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		from, to *Catalog
		want     string
	}{
		{"unknown default", omitted, explicit, ""},
		{"explicit added", withCollation(omitted, "SQL_Latin1_General_CP1_CI_AS"), explicit, "ALTER TABLE [dbo].[t] ALTER COLUMN [v] varchar(20) COLLATE Latin1_General_CI_AS NULL;"},
		{"explicit removed", withCollation(explicit, "SQL_Latin1_General_CP1_CI_AS"), omitted, "ALTER TABLE [dbo].[t] ALTER COLUMN [v] varchar(20) NULL;"},
		{"explicit is the default", withCollation(omitted, "latin1_general_ci_as"), explicit, ""},
		{"omitted is the default", withCollation(explicit, "Latin1_General_CI_AS"), omitted, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diff := Diff(tc.from, tc.to)
			if tc.want == "" {
				require.True(t, diff.IsEmpty(), GenerateMigration(tc.from, tc.to, diff).SQL())
				return
			}
			require.Contains(t, GenerateMigration(tc.from, tc.to, diff).SQL(), tc.want)
		})
	}
}

// TestComputedColumnCollationIsNotTheDatabaseDefault holds that a computed
// column, which takes its expression's collation, is not compared against the
// database's default when one side omits it.
func TestComputedColumnCollationIsNotTheDatabaseDefault(t *testing.T) {
	ddl := `CREATE TABLE [dbo].[t] ([a] varchar(20) COLLATE Latin1_General_CS_AS NULL, [c] AS ([a]));`
	synced, err := LoadSQL(ddl)
	require.NoError(t, err)
	meta := synced.Metadata()
	meta.Collation = "SQL_Latin1_General_CP1_CI_AS"
	// SQL Server stores the expression's collation on the computed column.
	meta.Schemas[0].Tables[0].Columns[1].Collation = "Latin1_General_CS_AS"
	from := New()
	require.NoError(t, from.LoadMetadata(context.Background(), meta))
	to, err := LoadSQL(ddl)
	require.NoError(t, err)
	diff := Diff(from, to)
	require.True(t, diff.IsEmpty(), GenerateMigration(from, to, diff).SQL())
}

// TestCollateOperandOfCaseDistinctColumns classifies a COLLATE operand by the
// column of exactly its name: in a case-sensitive database [c] and [C] are two
// columns, and [c] COLLATE ... reads the NVARCHAR one (measured in a
// Latin1_General_CS_AS database).
func TestCollateOperandOfCaseDistinctColumns(t *testing.T) {
	for _, sql := range []string{
		"CREATE TABLE t ([c] NVARCHAR(10), [C] INT, [d] AS ([c] COLLATE Latin1_General_CI_AS))",
		"CREATE TABLE t ([C] INT, [c] NVARCHAR(10), [d] AS ([c] COLLATE Latin1_General_CI_AS))",
	} {
		_, err := LoadSQL(sql)
		require.NoError(t, err, sql)
	}
	c, err := LoadSQL("CREATE TABLE t ([c] NVARCHAR(10), [C] INT)")
	require.NoError(t, err)
	for stmt, code := range map[string]int{
		"ALTER TABLE t ADD [d] AS ([c] COLLATE Latin1_General_CI_AS)": 0,
		"ALTER TABLE t ADD [d] AS ([C] COLLATE Latin1_General_CI_AS)": ErrCollateInvalidType,
		"ALTER TABLE t ADD [d] AS ([c] COLLATE a)":                    ErrInvalidCollation,
	} {
		results, err := c.Exec(stmt, nil)
		require.NoError(t, err)
		got := 0
		var e *Error
		if errors.As(results[0].Error, &e) {
			got = e.Code
		}
		require.Equal(t, code, got, stmt)
		if code == 0 {
			_, err := c.Exec("ALTER TABLE t DROP COLUMN [d]", nil)
			require.NoError(t, err)
		}
	}
}

func TestViewPartitionFunctionMustExist(t *testing.T) {
	c := New()
	view := func() error {
		results, err := c.Exec("CREATE OR ALTER VIEW v AS SELECT $PARTITION.pf(1) AS p", nil)
		require.NoError(t, err)
		return results[0].Error
	}
	require.ErrorContains(t, view(), "Invalid object name '$partition.pf'.")
	_, err := c.Exec("CREATE PARTITION FUNCTION PF (INT) AS RANGE LEFT FOR VALUES (1)", nil)
	require.NoError(t, err)
	require.NoError(t, view())
	_, err = c.Exec("DROP VIEW v; DROP PARTITION FUNCTION pf", nil)
	require.NoError(t, err)
	require.ErrorContains(t, view(), "Invalid object name '$partition.pf'.")
}

func loadMetadata(t *testing.T, meta *metadata.DatabaseSchemaMetadata) *Catalog {
	t.Helper()
	c := New()
	require.NoError(t, c.LoadMetadata(context.Background(), meta))
	return c
}

func TestMigrationOpensBatchForCreateSchema(t *testing.T) {
	from, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [n] int NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
CREATE INDEX [IX_t_n] ON [dbo].[t] ([n]);`)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [n] int NULL, CONSTRAINT [PK_t] PRIMARY KEY ([id]));
GO
CREATE SCHEMA [s];`)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "DROP INDEX [IX_t_n] ON [dbo].[t];\nGO\n")
	require.Contains(t, sql, "GO\n\nCREATE SCHEMA [s];")
}

func TestMigrationKeepsModuleTextVerbatim(t *testing.T) {
	table := &metadata.TableMetadata{
		Name:    "t",
		Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}},
		Triggers: []*metadata.TriggerMetadata{{
			Name: "tr", Event: "INSERT", Timing: "AFTER",
			Body: "CREATE TRIGGER [dbo].[tr] ON [dbo].[t] AFTER INSERT AS BEGIN SET NOCOUNT ON; END;",
		}},
	}
	from := loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "dbo"}}})
	to := loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:       "dbo",
		Tables:     []*metadata.TableMetadata{table},
		Views:      []*metadata.ViewMetadata{{Name: "v", Definition: "CREATE VIEW [dbo].[v] AS SELECT [id] FROM [dbo].[t]"}},
		Functions:  []*metadata.FunctionMetadata{{Name: "f", Definition: "CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END"}},
		Procedures: []*metadata.ProcedureMetadata{{Name: "p", Definition: "CREATE PROCEDURE [dbo].[p] AS SELECT 1"}},
	}}})
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	for _, want := range []string{
		"CREATE TRIGGER [dbo].[tr] ON [dbo].[t]\nAFTER INSERT\nAS\nBEGIN SET NOCOUNT ON; END;\nGO\n",
		"CREATE VIEW [dbo].[v]\nAS\nSELECT [id] FROM [dbo].[t]\nGO\n",
		"CREATE FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END\nGO\n",
		"CREATE PROCEDURE [dbo].[p] AS SELECT 1\nGO\n",
	} {
		require.Contains(t, sql, want)
	}
}

// TestViewComparisonReadsTheWholeStatement compares a view stored as its CREATE
// VIEW, as an older sync did, with one stored by its parts.
func TestViewComparisonReadsTheWholeStatement(t *testing.T) {
	view := func(definition string) *Catalog {
		return loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:  "dbo",
			Views: []*metadata.ViewMetadata{{Name: "v", Definition: definition}},
		}}})
	}
	require.True(t, Diff(view("CREATE VIEW [dbo].[v] AS SELECT 1 AS n"), view("\nCREATE VIEW [dbo].[v] AS SELECT 1 AS n\n")).IsEmpty())
	require.False(t, Diff(view("CREATE VIEW [dbo].[v] AS SELECT 1 AS n"), view("CREATE VIEW [dbo].[v] AS SELECT 2 AS n")).IsEmpty())
	require.True(t, Diff(view("CREATE VIEW [dbo].[v] AS SELECT 1 AS n;"), view("SELECT 1 AS n")).IsEmpty())
	require.False(t, Diff(view("CREATE VIEW [dbo].[v] WITH SCHEMABINDING AS SELECT 1 AS n"), view("SELECT 1 AS n")).IsEmpty())
}

func TestDefinitionTrimsModuleText(t *testing.T) {
	def, err := DatabaseDefinition(&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:       "dbo",
		Views:      []*metadata.ViewMetadata{{Name: "v", Definition: "\nCREATE VIEW [dbo].[v] AS SELECT 1 AS n\n"}},
		Procedures: []*metadata.ProcedureMetadata{{Name: "p", Definition: "\nCREATE PROCEDURE [dbo].[p] AS SELECT 1;\n"}},
	}}}, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "CREATE VIEW [dbo].[v]\nAS\nSELECT 1 AS n\n\nGO\n")
	require.Contains(t, def, "CREATE PROCEDURE [dbo].[p] AS SELECT 1;\n\nGO\n")
	require.NotContains(t, def, "\n\n\nCREATE")
}

func TestMigrationWritesProcedureComments(t *testing.T) {
	procedure := func(comment string) *Catalog {
		return loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:       "dbo",
			Procedures: []*metadata.ProcedureMetadata{{Name: "p", Definition: "CREATE PROCEDURE [dbo].[p] AS SELECT 1", Comment: comment}},
		}}})
	}
	empty := loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "dbo"}}})
	created := GenerateMigration(empty, procedure("it's p"), Diff(empty, procedure("it's p"))).SQL()
	require.Contains(t, created, "EXEC sp_addextendedproperty 'MS_Description', N'it''s p', 'SCHEMA', 'dbo', 'PROCEDURE', 'p';")
	for _, tc := range []struct{ from, to, want string }{
		{"", "note", "EXEC sp_addextendedproperty 'MS_Description', N'note', 'SCHEMA', 'dbo', 'PROCEDURE', 'p';"},
		{"old", "note", "EXEC sp_updateextendedproperty 'MS_Description', N'note', 'SCHEMA', 'dbo', 'PROCEDURE', 'p';"},
		{"old", "", "EXEC sp_dropextendedproperty 'MS_Description', 'SCHEMA', 'dbo', 'PROCEDURE', 'p';"},
	} {
		changed := GenerateMigration(procedure(tc.from), procedure(tc.to), Diff(procedure(tc.from), procedure(tc.to))).SQL()
		require.Contains(t, changed, tc.want)
		require.NotContains(t, changed, "DROP PROCEDURE")
	}
}

func TestAliasTypedColumnHasNoCollate(t *testing.T) {
	column := &metadata.ColumnMetadata{Name: "z", Type: "[s].[zip]", Nullable: true, Collation: "SQL_Latin1_General_CP1_CI_AS"}
	to := loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:   "s",
		Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{column}}},
	}}})
	def, err := to.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "    [z] [s].[zip] NULL\n")
	require.NotContains(t, def, "COLLATE")
	empty := loadMetadata(t, &metadata.DatabaseSchemaMetadata{})
	sql := GenerateMigration(empty, to, Diff(empty, to)).SQL()
	require.Contains(t, sql, "[z] [s].[zip] NULL")
	require.NotContains(t, sql, "COLLATE")
}

func TestTemporalTableReadsIntoMetadata(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] (
    [id] INT NOT NULL CONSTRAINT [PK_t] PRIMARY KEY WITH (DATA_COMPRESSION = ROW),
    [s] DATETIME2 GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
    [e] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL,
    [n] INT SPARSE NULL,
    PERIOD FOR SYSTEM_TIME ([s], [e])
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [h].[t_history], HISTORY_RETENTION_PERIOD = 6 MONTHS));
CREATE TABLE [dbo].[heap] ([id] INT NULL) WITH (DATA_COMPRESSION = PAGE);
CREATE INDEX [IX_heap] ON [dbo].[heap] ([id]) WITH (DATA_COMPRESSION = PAGE);`)
	require.NoError(t, err)
	table := c.GetTable("dbo", "t")
	require.True(t, proto.Equal(&metadata.SystemTimeMetadata{
		StartColumn: "s", EndColumn: "e", SystemVersioning: true,
		HistorySchema: "h", HistoryTable: "t_history", HistoryRetentionPeriod: "6 MONTH",
	}, table.SystemTime), "%v", table.SystemTime)
	require.True(t, table.Columns[1].IsInvisible)
	require.False(t, table.Columns[2].IsInvisible)
	require.True(t, table.Columns[3].IsSparse)
	require.Equal(t, "ROW", table.Indexes[0].DataCompression)
	heap := c.GetTable("dbo", "heap")
	require.Equal(t, "PAGE", heap.DataCompression)
	require.Equal(t, "PAGE", heap.Indexes[0].DataCompression)

	results, err := c.Exec(`ALTER TABLE [dbo].[t] SET (SYSTEM_VERSIONING = OFF);
ALTER TABLE [dbo].[t] ALTER COLUMN [s] DROP HIDDEN;
ALTER TABLE [dbo].[t] ALTER COLUMN [n] DROP SPARSE;
ALTER INDEX [PK_t] ON [dbo].[t] REBUILD WITH (DATA_COMPRESSION = NONE);
ALTER TABLE [dbo].[heap] REBUILD WITH (DATA_COMPRESSION = ROW);
ALTER INDEX [IX_heap] ON [dbo].[heap] REBUILD PARTITION = ALL WITH (DATA_COMPRESSION = ROW);`, nil)
	require.NoError(t, err)
	for _, result := range results {
		require.NoError(t, result.Error, result.SQL)
	}
	table = c.GetTable("dbo", "t")
	require.True(t, proto.Equal(&metadata.SystemTimeMetadata{StartColumn: "s", EndColumn: "e"}, table.SystemTime), "%v", table.SystemTime)
	require.False(t, table.Columns[1].IsInvisible)
	require.False(t, table.Columns[3].IsSparse)
	require.Empty(t, table.Indexes[0].DataCompression)
	require.Equal(t, "ROW", c.GetTable("dbo", "heap").DataCompression)
	require.Equal(t, "ROW", c.GetTable("dbo", "heap").Indexes[0].DataCompression)
}

func TestReadsSystemTime(t *testing.T) {
	for _, definition := range []string{
		"SELECT 1 FROM t FOR SYSTEM_TIME ALL",
		"SELECT 1 FROM t for\n\tsystem_time ALL",
		"SELECT 1 FROM t FOR /* as of */ SYSTEM_TIME ALL",
		"SELECT 1 FROM t FOR -- history\nSYSTEM_TIME ALL",
	} {
		require.True(t, readsSystemTime(definition), definition)
	}
	require.False(t, readsSystemTime("SELECT 1 FROM t FOR XML PATH"))
}

func TestDefinitionVersionsBeforeTemporalFunction(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t_history] ([id] int NOT NULL, [s] datetime2(7) NOT NULL, [e] datetime2(7) NOT NULL);
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [s] datetime2(7) GENERATED ALWAYS AS ROW START NOT NULL, [e] datetime2(7) GENERATED ALWAYS AS ROW END NOT NULL,
    CONSTRAINT [PK_t] PRIMARY KEY CLUSTERED ([id]), PERIOD FOR SYSTEM_TIME ([s], [e])) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [dbo].[t_history]));
GO
CREATE FUNCTION [dbo].[versions]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT COUNT(*) FROM [dbo].[t] FOR SYSTEM_TIME ALL) END
GO
CREATE TABLE [dbo].[u] ([id] int NOT NULL, [v] int NOT NULL CONSTRAINT [DF_u_v] DEFAULT ([dbo].[versions]()));`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	versioning := strings.Index(def, "SET (SYSTEM_VERSIONING = ON")
	require.NotEqual(t, -1, versioning, def)
	require.Less(t, versioning, strings.Index(def, "CREATE FUNCTION [dbo].[versions]"), def)
	require.Equal(t, 1, strings.Count(def, "SYSTEM_VERSIONING = ON"), def)
}

func TestMigrationVersionsBeforeTemporalFunction(t *testing.T) {
	to, err := LoadSQL(`CREATE TABLE [dbo].[t_history] ([id] int NOT NULL, [s] datetime2(7) NOT NULL, [e] datetime2(7) NOT NULL);
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [s] datetime2(7) GENERATED ALWAYS AS ROW START NOT NULL, [e] datetime2(7) GENERATED ALWAYS AS ROW END NOT NULL,
    CONSTRAINT [PK_t] PRIMARY KEY CLUSTERED ([id]), PERIOD FOR SYSTEM_TIME ([s], [e])) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [dbo].[t_history]));
GO
CREATE FUNCTION [dbo].[versions]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT COUNT(*) FROM [dbo].[t] FOR SYSTEM_TIME ALL) END
GO
CREATE TABLE [dbo].[u] ([id] int NOT NULL, [v] int NOT NULL CONSTRAINT [DF_u_v] DEFAULT ([dbo].[versions]()));`)
	require.NoError(t, err)
	from := loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "dbo"}}})
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	versioning := strings.Index(sql, "SET (SYSTEM_VERSIONING = ON")
	require.NotEqual(t, -1, versioning, sql)
	require.Less(t, versioning, strings.Index(sql, "CREATE FUNCTION [dbo].[versions]"), sql)
	require.Equal(t, 1, strings.Count(sql, "SYSTEM_VERSIONING = ON"), sql)

	// An existing table's versioning is off while such a function would be
	// created ahead of the tables.
	from, err = LoadSQL(`CREATE TABLE [dbo].[t_history] ([id] int NOT NULL, [s] datetime2(7) NOT NULL, [e] datetime2(7) NOT NULL);
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [s] datetime2(7) GENERATED ALWAYS AS ROW START NOT NULL, [e] datetime2(7) GENERATED ALWAYS AS ROW END NOT NULL,
    CONSTRAINT [PK_t] PRIMARY KEY CLUSTERED ([id]), PERIOD FOR SYSTEM_TIME ([s], [e])) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [dbo].[t_history]));`)
	require.NoError(t, err)
	to, err = LoadSQL(`CREATE TABLE [dbo].[t_history] ([id] int NOT NULL, [s] datetime2(7) NOT NULL, [e] datetime2(7) NOT NULL);
CREATE TABLE [dbo].[t] ([id] int NOT NULL, [s] datetime2(7) GENERATED ALWAYS AS ROW START NOT NULL, [e] datetime2(7) GENERATED ALWAYS AS ROW END NOT NULL,
    CONSTRAINT [PK_t] PRIMARY KEY CLUSTERED ([id]), PERIOD FOR SYSTEM_TIME ([s], [e])) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [dbo].[t_history]));
CREATE INDEX [IX_t_s] ON [dbo].[t] ([s]);
GO
CREATE FUNCTION [dbo].[versions]() RETURNS int WITH SCHEMABINDING AS BEGIN RETURN (SELECT COUNT(*) FROM [dbo].[t] FOR SYSTEM_TIME ALL) END
GO
CREATE TABLE [dbo].[u] ([id] int NOT NULL, [v] int NOT NULL CONSTRAINT [DF_u_v] DEFAULT ([dbo].[versions]()));`)
	require.NoError(t, err)
	sql = GenerateMigration(from, to, Diff(from, to)).SQL()
	require.True(t, strings.HasPrefix(sql, "-- UNSUPPORTED: function [dbo].[versions] reads a table FOR SYSTEM_TIME"), sql)
}

func TestClusteredIndexTakesHeapCompression(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[inherits] ([id] INT NOT NULL) WITH (DATA_COMPRESSION = PAGE);
CREATE TABLE [dbo].[states] ([id] INT NOT NULL) WITH (DATA_COMPRESSION = PAGE);`)
	require.NoError(t, err)
	results, err := c.Exec(`CREATE CLUSTERED INDEX [CX_inherits] ON [dbo].[inherits] ([id]);
ALTER TABLE [dbo].[states] ADD CONSTRAINT [PK_states] PRIMARY KEY CLUSTERED ([id]) WITH (DATA_COMPRESSION = NONE);`, nil)
	require.NoError(t, err)
	for _, result := range results {
		require.NoError(t, result.Error, result.SQL)
	}
	inherits, states := c.GetTable("dbo", "inherits"), c.GetTable("dbo", "states")
	require.Empty(t, inherits.DataCompression)
	require.Equal(t, "PAGE", inherits.Indexes[0].DataCompression)
	require.Empty(t, states.DataCompression)
	require.Empty(t, states.Indexes[0].DataCompression)

	results, err = c.Exec(`DROP INDEX [CX_inherits] ON [dbo].[inherits];
ALTER INDEX ALL ON [dbo].[states] REBUILD WITH (DATA_COMPRESSION = ROW);`, nil)
	require.NoError(t, err)
	for _, result := range results {
		require.NoError(t, result.Error, result.SQL)
	}
	require.Equal(t, "PAGE", c.GetTable("dbo", "inherits").DataCompression)
	require.Equal(t, "ROW", c.GetTable("dbo", "states").Indexes[0].DataCompression)
}

func TestSystemVersionedTableRefusesDropAndTruncate(t *testing.T) {
	c := loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name: "t",
			Columns: []*metadata.ColumnMetadata{
				{Name: "id", Type: "int"},
				{Name: "s", Type: "datetime2(7)"},
				{Name: "e", Type: "datetime2(7)"},
			},
			Indexes:    []*metadata.IndexMetadata{{Name: "PK_t", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
			SystemTime: &metadata.SystemTimeMetadata{StartColumn: "s", EndColumn: "e", SystemVersioning: true, HistorySchema: "dbo", HistoryTable: "t_history"},
		}},
	}}})
	for _, statement := range []string{"DROP TABLE [dbo].[t];", "TRUNCATE TABLE [dbo].[t];", "ALTER TABLE [dbo].[t] DROP PERIOD FOR SYSTEM_TIME;"} {
		results, err := c.Exec(statement, nil)
		require.NoError(t, err)
		require.Error(t, results[0].Error, statement)
	}
}

func TestMigrationTurnsSystemVersioningOffAroundChanges(t *testing.T) {
	table := func(retention string, columns ...string) *Catalog {
		t.Helper()
		var main, history []*metadata.ColumnMetadata
		for _, name := range append([]string{"id"}, columns...) {
			main = append(main, &metadata.ColumnMetadata{Name: name, Type: "int"})
			history = append(history, &metadata.ColumnMetadata{Name: name, Type: "int"})
		}
		for _, name := range []string{"s", "e"} {
			main = append(main, &metadata.ColumnMetadata{Name: name, Type: "datetime2(7)", IsInvisible: true})
			history = append(history, &metadata.ColumnMetadata{Name: name, Type: "datetime2(7)"})
		}
		return loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Tables: []*metadata.TableMetadata{
				{
					Name:       "t",
					Columns:    main,
					Indexes:    []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
					SystemTime: &metadata.SystemTimeMetadata{StartColumn: "s", EndColumn: "e", SystemVersioning: true, HistorySchema: "dbo", HistoryTable: "t_history", HistoryRetentionPeriod: retention},
				},
				{Name: "t_history", Columns: history},
			},
		}}})
	}
	from, to := table(""), table("", "n")
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Equal(t, `ALTER TABLE [dbo].[t] SET (SYSTEM_VERSIONING = OFF);
GO

ALTER TABLE [dbo].[t] ADD [n] int NOT NULL;

ALTER TABLE [dbo].[t_history] ADD [n] int NOT NULL;

GO
ALTER TABLE [dbo].[t] SET (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [dbo].[t_history]));
GO
`, sql)

	// A target that names no history table keeps the source's.
	unnamed := table("", "n")
	unnamed.GetTable("dbo", "t").SystemTime.HistoryTable = ""
	sql = GenerateMigration(from, unnamed, Diff(from, unnamed)).SQL()
	require.Contains(t, sql, "ALTER TABLE [dbo].[t] SET (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [dbo].[t_history]));")

	from, to = table(""), table("3 DAY")
	sql = GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, sql, "ALTER TABLE [dbo].[t] SET (SYSTEM_VERSIONING = OFF);")
	require.Contains(t, sql, "ALTER TABLE [dbo].[t] SET (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [dbo].[t_history], HISTORY_RETENTION_PERIOD = 3 DAY));")

	sql = GenerateMigration(from, from, Diff(from, from)).SQL()
	require.Empty(t, sql)

	// A desired state that names the history table only in HISTORY_TABLE
	// keeps it.
	declared, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [s] datetime2(7) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL, [e] datetime2(7) GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
    CONSTRAINT [PK_t] PRIMARY KEY CLUSTERED ([id]), PERIOD FOR SYSTEM_TIME ([s], [e])) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [dbo].[t_history]));`)
	require.NoError(t, err)
	require.Empty(t, GenerateMigration(from, declared, Diff(from, declared)).SQL())
	withColumn, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [n] int NOT NULL, [s] datetime2(7) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL, [e] datetime2(7) GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
    CONSTRAINT [PK_t] PRIMARY KEY CLUSTERED ([id]), PERIOD FOR SYSTEM_TIME ([s], [e])) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [dbo].[t_history]));`)
	require.NoError(t, err)
	require.Equal(t, "-- UNSUPPORTED: the columns of [dbo].[t] change, but the target does not state its history table, whose columns must change with them; state the history table in the target.\n",
		GenerateMigration(from, withColumn, Diff(from, withColumn)).SQL())

	// A history table in a schema the target leaves out keeps its schema.
	audited := loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{
		{Name: "audit", Tables: []*metadata.TableMetadata{{Name: "t_history", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "s", Type: "datetime2(7)"}, {Name: "e", Type: "datetime2(7)"}}}}},
		{Name: "dbo", Tables: []*metadata.TableMetadata{{
			Name:       "t",
			Columns:    []*metadata.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "s", Type: "datetime2(7)"}, {Name: "e", Type: "datetime2(7)"}},
			Indexes:    []*metadata.IndexMetadata{{Name: "PK_t", Type: "CLUSTERED", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}}},
			SystemTime: &metadata.SystemTimeMetadata{StartColumn: "s", EndColumn: "e", SystemVersioning: true, HistorySchema: "audit", HistoryTable: "t_history"},
		}}},
	}})
	unnamedHistory, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] int NOT NULL, [s] datetime2(7) GENERATED ALWAYS AS ROW START NOT NULL, [e] datetime2(7) GENERATED ALWAYS AS ROW END NOT NULL,
    CONSTRAINT [PK_t] PRIMARY KEY CLUSTERED ([id]), PERIOD FOR SYSTEM_TIME ([s], [e])) WITH (SYSTEM_VERSIONING = ON);`)
	require.NoError(t, err)
	require.Empty(t, GenerateMigration(audited, unnamedHistory, Diff(audited, unnamedHistory)).SQL())

	// SQL Server refuses to turn versioning off under a schema-bound reader
	// of the table FOR SYSTEM_TIME.
	for _, c := range []*Catalog{from, to} {
		c.GetSchema("dbo").Views = []*metadata.ViewMetadata{{Name: "v", Definition: "CREATE VIEW [dbo].[v] WITH SCHEMABINDING AS SELECT [id] FROM [dbo].[t] FOR SYSTEM_TIME ALL"}}
	}
	sql = GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Equal(t, "-- UNSUPPORTED: schema-bound [dbo].[v] reads a table FOR SYSTEM_TIME whose versioning the migration turns off; drop it first and recreate it after, manually.\n", sql)
}

func TestPeriodInAddListAndDottedHistorySchema(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[a] ([id] INT NOT NULL CONSTRAINT [PK_a] PRIMARY KEY);
ALTER TABLE [dbo].[a] ADD PERIOD FOR SYSTEM_TIME ([s], [e]),
    [s] DATETIME2 GENERATED ALWAYS AS ROW START NOT NULL CONSTRAINT [DF_a_s] DEFAULT (SYSUTCDATETIME()),
    [e] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL CONSTRAINT [DF_a_e] DEFAULT (CONVERT(DATETIME2, '9999-12-31 23:59:59.9999999'));
ALTER TABLE [dbo].[a] SET (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [h.x].[a_history]));
CREATE TABLE [dbo].[b] ([id] INT NOT NULL CONSTRAINT [PK_b] PRIMARY KEY,
    [s] DATETIME2 GENERATED ALWAYS AS ROW START NOT NULL, [e] DATETIME2 GENERATED ALWAYS AS ROW END NOT NULL,
    PERIOD FOR SYSTEM_TIME ([s], [e])) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [h.x].[b_history]));`)
	require.NoError(t, err)
	for _, name := range []string{"a", "b"} {
		require.True(t, proto.Equal(&metadata.SystemTimeMetadata{
			StartColumn: "s", EndColumn: "e", SystemVersioning: true,
			HistorySchema: "h.x", HistoryTable: name + "_history",
		}, c.GetTable("dbo", name).SystemTime), "%s: %v", name, c.GetTable("dbo", name).SystemTime)
	}
}

func TestConstraintStateReadsIntoMetadata(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[p] ([id] INT NOT NULL CONSTRAINT [PK_p] PRIMARY KEY);
CREATE TABLE [dbo].[t] (
    [id] INT NOT NULL CONSTRAINT [CK_t_nfr] CHECK NOT FOR REPLICATION ([id] > 0),
    [p] INT NULL CONSTRAINT [FK_t_nfr] FOREIGN KEY REFERENCES [dbo].[p] ([id]) NOT FOR REPLICATION,
    [q] INT NULL CONSTRAINT [FK_t_q] FOREIGN KEY REFERENCES [dbo].[p] ([id]),
    [g] UNIQUEIDENTIFIER ROWGUIDCOL NOT NULL,
    [h] UNIQUEIDENTIFIER NULL
);
ALTER TABLE [dbo].[t] WITH NOCHECK ADD CONSTRAINT [CK_t_a] CHECK ([id] < 10), CONSTRAINT [CK_t_b] CHECK ([id] < 20);
ALTER TABLE [dbo].[t] ADD CONSTRAINT [CK_t_c] CHECK ([id] < 30);
ALTER TABLE [dbo].[t] NOCHECK CONSTRAINT [CK_t_b], [FK_t_nfr];
ALTER TABLE [dbo].[t] WITH NOCHECK ADD [d] INT NULL CONSTRAINT [CK_t_d] CHECK ([d] > 0);`)
	require.NoError(t, err)
	table := c.GetTable("dbo", "t")
	type state struct{ notEnforced, notValidated, notForReplication bool }
	checks := map[string]state{}
	for _, check := range table.CheckConstraints {
		checks[check.Name] = state{check.NotEnforced, check.NotValidated, check.NotForReplication}
	}
	require.Equal(t, map[string]state{
		"CK_t_nfr": {false, false, true},
		"CK_t_a":   {false, true, false},
		"CK_t_b":   {true, false, false},
		"CK_t_c":   {false, false, false},
		"CK_t_d":   {false, true, false},
	}, checks)
	fks := map[string]state{}
	for _, fk := range table.ForeignKeys {
		fks[fk.Name] = state{fk.NotEnforced, fk.NotValidated, fk.NotForReplication}
	}
	require.Equal(t, map[string]state{"FK_t_nfr": {true, false, true}, "FK_t_q": {false, false, false}}, fks)
	require.True(t, table.Columns[3].IsRowguidcol)

	// Enabling a constraint checks the rows only WITH CHECK, and SQL Server
	// never trusts a NOT FOR REPLICATION one.
	results, err := c.Exec(`ALTER TABLE [dbo].[t] CHECK CONSTRAINT [CK_t_b], [FK_t_nfr];
ALTER TABLE [dbo].[t] WITH CHECK CHECK CONSTRAINT [CK_t_a];
ALTER TABLE [dbo].[t] NOCHECK CONSTRAINT ALL;
ALTER TABLE [dbo].[t] WITH CHECK CHECK CONSTRAINT [CK_t_c];
ALTER TABLE [dbo].[t] ALTER COLUMN [g] DROP ROWGUIDCOL;
ALTER TABLE [dbo].[t] ALTER COLUMN [h] ADD ROWGUIDCOL;`, nil)
	require.NoError(t, err)
	for _, result := range results {
		require.NoError(t, result.Error, result.SQL)
	}
	table = c.GetTable("dbo", "t")
	for _, check := range table.CheckConstraints {
		require.Equal(t, check.Name != "CK_t_c", check.NotEnforced, check.Name)
		require.False(t, check.NotValidated, check.Name)
	}
	require.False(t, table.Columns[3].IsRowguidcol)
	require.True(t, table.Columns[4].IsRowguidcol)

	c, err = LoadSQL(`CREATE TABLE [dbo].[t] ([id] INT NOT NULL CONSTRAINT [CK_t] CHECK ([id] > 0), CONSTRAINT [ALL] CHECK ([id] < 9));
ALTER TABLE [dbo].[t] NOCHECK CONSTRAINT [CK_t];
ALTER TABLE [dbo].[t] CHECK CONSTRAINT [CK_t];
ALTER TABLE [dbo].[t] NOCHECK CONSTRAINT [ALL];`)
	require.NoError(t, err)
	ckList := c.GetTable("dbo", "t").CheckConstraints
	require.False(t, ckList[0].NotEnforced)
	require.True(t, ckList[0].NotValidated)
	// [ALL] names a constraint, not every one.
	require.True(t, ckList[1].NotEnforced)
}

func TestRowguidcolRefusals(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		code int
	}{
		{"ALTER TABLE [dbo].[t] ALTER COLUMN [h] ADD ROWGUIDCOL", ErrRowguidcolExists},
		{"ALTER TABLE [dbo].[t] ALTER COLUMN [h] DROP ROWGUIDCOL", ErrDropRowguidcolOtherColumn},
		{"ALTER TABLE [dbo].[t] ALTER COLUMN [g] UNIQUEIDENTIFIER NULL", ErrAlterComputedColumn},
	} {
		c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([g] UNIQUEIDENTIFIER ROWGUIDCOL NOT NULL, [h] UNIQUEIDENTIFIER NULL);`)
		require.NoError(t, err)
		results, err := c.Exec(tc.sql, nil)
		require.NoError(t, err)
		var refusal *Error
		require.ErrorAs(t, results[0].Error, &refusal, tc.sql)
		require.Equal(t, tc.code, refusal.Code, tc.sql)
	}
}

func TestDefinitionAddsUntrustedConstraintsWithNocheck(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[p] ([id] INT NOT NULL CONSTRAINT [PK_p] PRIMARY KEY);
CREATE TABLE [dbo].[t] ([id] INT NOT NULL, [p] INT NULL, [g] UNIQUEIDENTIFIER ROWGUIDCOL NOT NULL);
ALTER TABLE [dbo].[t] WITH NOCHECK ADD CONSTRAINT [CK_t] CHECK ([id] > 0), CONSTRAINT [FK_t] FOREIGN KEY ([p]) REFERENCES [dbo].[p] ([id]) NOT FOR REPLICATION;
ALTER TABLE [dbo].[t] NOCHECK CONSTRAINT [FK_t];`)
	require.NoError(t, err)
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "[g] UNIQUEIDENTIFIER ROWGUIDCOL NOT NULL")
	require.Contains(t, def, "ALTER TABLE [dbo].[t] WITH NOCHECK ADD CONSTRAINT [CK_t] CHECK ([id] > 0);\n")
	require.Contains(t, def, "ALTER TABLE [dbo].[t] WITH NOCHECK ADD CONSTRAINT [FK_t] FOREIGN KEY ([p]) REFERENCES [dbo].[p] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION NOT FOR REPLICATION;\nALTER TABLE [dbo].[t] NOCHECK CONSTRAINT [FK_t];\n")
	require.NotContains(t, def, "CONSTRAINT [CK_t] CHECK ([id] > 0),")
}

func TestExtendedPropertyCommentsEveryLevel(t *testing.T) {
	c, err := LoadSQL(`CREATE SCHEMA [s];
GO
CREATE TABLE [s].[p] ([id] INT NOT NULL CONSTRAINT [PK_p] PRIMARY KEY, [c] INT NULL CONSTRAINT [CK_p_c] CHECK ([c] > 0));
CREATE TABLE [s].[k] ([id] INT NOT NULL, [pid] INT NULL CONSTRAINT [FK_k_p] FOREIGN KEY REFERENCES [s].[p] ([id]));
CREATE INDEX [IX_p_c] ON [s].[p] ([c]);
GO
CREATE TRIGGER [s].[tr_p] ON [s].[p] AFTER INSERT AS SELECT 1;
GO
CREATE VIEW [s].[v] WITH SCHEMABINDING AS SELECT [id] FROM [s].[p];
GO
CREATE UNIQUE CLUSTERED INDEX [UX_v] ON [s].[v] ([id]);
GO
CREATE TRIGGER [s].[tr_v] ON [s].[v] INSTEAD OF INSERT AS SELECT 1;
GO
EXEC sp_addextendedproperty 'MS_Description', N'schema', 'SCHEMA', 's';
EXEC sp_addextendedproperty 'MS_Description', N'table', 'SCHEMA', 's', 'TABLE', 'p';
EXEC sp_addextendedproperty 'MS_Description', N'column', 'SCHEMA', 's', 'TABLE', 'p', 'COLUMN', 'c';
EXEC sp_addextendedproperty 'MS_Description', N'pk', 'SCHEMA', 's', 'TABLE', 'p', 'CONSTRAINT', 'PK_p';
EXEC sp_addextendedproperty 'MS_Description', N'old', 'SCHEMA', 's', 'TABLE', 'p', 'CONSTRAINT', 'CK_p_c';
EXEC sp_updateextendedproperty 'MS_Description', N'check', 'SCHEMA', 's', 'TABLE', 'p', 'CONSTRAINT', 'CK_p_c';
EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'fk', @level0type = N'SCHEMA', @level0name = N's', @level1type = N'TABLE', @level1name = N'k', @level2type = N'CONSTRAINT', @level2name = N'FK_k_p';
EXEC sp_addextendedproperty @name = N'MS_Description', @value = N'index', @level0type = N'SCHEMA', @level0name = N's', @level1type = N'TABLE', @level1name = N'p', @level2type = N'INDEX', @level2name = N'IX_p_c';
EXEC sp_addextendedproperty 'MS_Description', N'trigger', 'SCHEMA', 's', 'TABLE', 'p', 'TRIGGER', 'tr_p';
EXEC sp_addextendedproperty 'MS_Description', N'view index', 'SCHEMA', 's', 'VIEW', 'v', 'INDEX', 'UX_v';
EXEC sp_addextendedproperty 'MS_Description', N'view trigger', 'SCHEMA', 's', 'VIEW', 'v', 'TRIGGER', 'tr_v';
EXEC sp_addextendedproperty 'MS_Description', N'dropped', 'SCHEMA', 's', 'TABLE', 'k';
EXEC sp_dropextendedproperty 'MS_Description', 'SCHEMA', 's', 'TABLE', 'k';`)
	require.NoError(t, err)
	schema := c.GetSchema("s")
	p, k, v := c.GetTable("s", "p"), c.GetTable("s", "k"), c.GetView("s", "v")
	require.Equal(t, map[string]string{
		"schema": "schema", "table": "table", "column": "column", "pk": "pk", "check": "check", "index": "index",
		"trigger": "trigger", "fk": "fk", "view index": "view index", "view trigger": "view trigger",
	}, map[string]string{
		"schema":       schema.Comment,
		"table":        p.Comment,
		"column":       p.Columns[1].Comment,
		"pk":           p.Indexes[0].Comment,
		"check":        p.CheckConstraints[0].Comment,
		"index":        p.Indexes[1].Comment,
		"trigger":      p.Triggers[0].Comment,
		"fk":           k.ForeignKeys[0].Comment,
		"view index":   v.Indexes[0].Comment,
		"view trigger": v.Triggers[0].Comment,
	})
	require.Empty(t, k.Comment)
	require.Empty(t, k.Columns[1].Comment)
}

func TestTriggerStateReadsIntoMetadata(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE [dbo].[t] ([id] INT NOT NULL);
GO
CREATE TRIGGER [dbo].[a] ON [dbo].[t] AFTER INSERT AS SELECT 1;
GO
CREATE TRIGGER [dbo].[b] ON [dbo].[t] AFTER UPDATE AS SELECT 1;
GO
CREATE TRIGGER [dbo].[c] ON [dbo].[t] AFTER DELETE AS SELECT 1;
GO
DISABLE TRIGGER [dbo].[a] ON [dbo].[t];
ALTER TABLE [dbo].[t] DISABLE TRIGGER [b];
GO
ALTER TRIGGER [dbo].[a] ON [dbo].[t] AFTER INSERT AS SELECT 2;`)
	require.NoError(t, err)
	disabled := func() []bool {
		var out []bool
		for _, trigger := range c.GetTable("dbo", "t").Triggers {
			out = append(out, trigger.Disabled)
		}
		return out
	}
	// ALTER TRIGGER keeps a trigger disabled on SQL Server 2022, whatever the
	// DISABLE TRIGGER page says (measured on the pinned image).
	require.Equal(t, []bool{true, true, false}, disabled())
	exec := func(sql string) {
		results, err := c.Exec(sql, nil)
		require.NoError(t, err)
		for _, result := range results {
			require.NoError(t, result.Error, result.SQL)
		}
	}
	exec(`ENABLE TRIGGER [a], [dbo].[b] ON [dbo].[t];`)
	require.Equal(t, []bool{false, false, false}, disabled())
	exec(`ALTER TABLE [dbo].[t] DISABLE TRIGGER ALL;
ALTER TABLE [dbo].[t] ENABLE TRIGGER [c];`)
	require.Equal(t, []bool{true, true, false}, disabled())

	// A delimited name holding a dot is one trigger name.
	c, err = LoadSQL(`CREATE TABLE [dbo].[t] ([id] INT NOT NULL);
GO
CREATE TRIGGER [dbo].[a.b] ON [dbo].[t] AFTER INSERT AS SELECT 1;
GO
CREATE TRIGGER [dbo].[b] ON [dbo].[t] AFTER UPDATE AS SELECT 1;
GO
CREATE TRIGGER [dbo].[dbo.c] ON [dbo].[t] AFTER DELETE AS SELECT 1;
GO
CREATE TRIGGER [dbo].[c] ON [dbo].[t] AFTER DELETE AS SELECT 1;
GO
DISABLE TRIGGER [a.b], [dbo.c] ON [dbo].[t];`)
	require.NoError(t, err)
	require.Equal(t, []bool{true, false, true, false}, disabled())
}

func TestDefinitionLeavesEncryptedTriggerStateOut(t *testing.T) {
	c := loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "dbo",
		Tables: []*metadata.TableMetadata{{
			Name:     "t",
			Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "int"}},
			Triggers: []*metadata.TriggerMetadata{{Name: "tr", Body: "/* Definition of trigger dbo.t.tr is encrypted. */", Comment: "note", Disabled: true}},
		}},
	}}})
	def, err := c.Definition(DefinitionOptions{})
	require.NoError(t, err)
	require.NotContains(t, def, "DISABLE TRIGGER")
	require.NotContains(t, def, "'TRIGGER', 'tr'")
}

// TestMigrationKeepsEncryptedModules: nothing can create one again, so another
// firing order or session does not drop it.
func TestMigrationKeepsEncryptedModules(t *testing.T) {
	load := func(order, session string) *Catalog {
		return loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "dbo",
			Tables: []*metadata.TableMetadata{{
				Name:     "t",
				Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "int"}},
				Triggers: []*metadata.TriggerMetadata{{Name: "tr", Body: "/* Definition of trigger dbo.t.tr is encrypted. */", FiringOrder: []string{order}}},
			}},
			Functions: []*metadata.FunctionMetadata{{Name: "f", Definition: "/* Definition of function dbo.f is encrypted. */", SqlMode: session}},
		}}})
	}
	from, to := load("FIRST INSERT", ""), load("LAST INSERT", "QUOTED_IDENTIFIER OFF")
	require.True(t, GenerateMigration(from, to, Diff(from, to)).IsEmpty())
}

func TestMigrationKeepsCommentsOfChangedConstraints(t *testing.T) {
	load := func(check, fk string) *Catalog {
		c, err := LoadSQL(`CREATE TABLE [dbo].[p] ([id] INT NOT NULL CONSTRAINT [PK_p] PRIMARY KEY);
CREATE TABLE [dbo].[t] ([id] INT NULL CONSTRAINT [CK_t] ` + check + `, [p] INT NULL CONSTRAINT [FK_t] FOREIGN KEY REFERENCES [dbo].[p] ([id])` + fk + `);
EXEC sp_addextendedproperty 'MS_Description', N'check', 'SCHEMA', 'dbo', 'TABLE', 't', 'CONSTRAINT', 'CK_t';
EXEC sp_addextendedproperty 'MS_Description', N'fk', 'SCHEMA', 'dbo', 'TABLE', 't', 'CONSTRAINT', 'FK_t';`)
		require.NoError(t, err)
		return c
	}
	from, to := load("CHECK ([id] > 0)", ""), load("CHECK ([id] > 1)", " NOT FOR REPLICATION")
	plan := GenerateMigration(from, to, Diff(from, to)).SQL()
	require.Contains(t, plan, "EXEC sp_addextendedproperty 'MS_Description', N'check', 'SCHEMA', 'dbo', 'TABLE', 't', 'CONSTRAINT', 'CK_t';")
	require.Contains(t, plan, "EXEC sp_addextendedproperty 'MS_Description', N'fk', 'SCHEMA', 'dbo', 'TABLE', 't', 'CONSTRAINT', 'FK_t';")
	require.Less(t, strings.Index(plan, "ADD CONSTRAINT [CK_t]"), strings.Index(plan, "N'check'"))
}

func TestMigrationChangesCommentsAndTriggerStateInPlace(t *testing.T) {
	load := func(comment string, disabled bool) *Catalog {
		var trigger, property string
		if disabled {
			trigger = "\nGO\nDISABLE TRIGGER [s].[tr] ON [s].[t];"
		}
		if comment != "" {
			for _, target := range []string{"'SCHEMA', 's'", "'SCHEMA', 's', 'TABLE', 't', 'CONSTRAINT', 'PK_t'", "'SCHEMA', 's', 'TABLE', 't', 'CONSTRAINT', 'CK_t'", "'SCHEMA', 's', 'TABLE', 't', 'CONSTRAINT', 'FK_t'", "'SCHEMA', 's', 'TABLE', 't', 'INDEX', 'IX_t'", "'SCHEMA', 's', 'TABLE', 't', 'TRIGGER', 'tr'"} {
				property += "\nEXEC sp_addextendedproperty 'MS_Description', N'" + comment + "', " + target + ";"
			}
		}
		c, err := LoadSQL(`CREATE SCHEMA [s];
GO
CREATE TABLE [s].[t] ([id] INT NOT NULL CONSTRAINT [PK_t] PRIMARY KEY, [n] INT NULL CONSTRAINT [CK_t] CHECK ([n] > 0) CONSTRAINT [FK_t] FOREIGN KEY REFERENCES [s].[t] ([id]));
CREATE INDEX [IX_t] ON [s].[t] ([n]);
GO
CREATE TRIGGER [s].[tr] ON [s].[t] AFTER INSERT AS SELECT 1;` + trigger + `
GO` + property)
		require.NoError(t, err)
		return c
	}
	for _, tc := range []struct {
		from, to       string
		action         string
		disable, state bool
	}{
		{from: "", to: "note", action: "sp_addextendedproperty", disable: true, state: true},
		{from: "old", to: "note", action: "sp_updateextendedproperty"},
		{from: "old", to: "", action: "sp_dropextendedproperty", state: true},
	} {
		from, to := load(tc.from, !tc.disable && tc.state), load(tc.to, tc.disable)
		plan := GenerateMigration(from, to, Diff(from, to)).SQL()
		require.Equal(t, 6, strings.Count(plan, "EXEC "+tc.action), plan)
		require.NotContains(t, plan, "CHECK CONSTRAINT", plan)
		require.NotContains(t, plan, "DROP TRIGGER", plan)
		require.NotContains(t, plan, "DROP INDEX", plan)
		require.NotContains(t, plan, "DROP CONSTRAINT", plan)
		require.NotContains(t, plan, "REBUILD", plan)
		switch {
		case tc.disable:
			require.Contains(t, plan, "DISABLE TRIGGER [s].[tr] ON [s].[t];\nGO\n")
		case tc.state:
			require.Contains(t, plan, "ENABLE TRIGGER [s].[tr] ON [s].[t];\nGO\n")
		default:
			require.NotContains(t, plan, "ABLE TRIGGER")
		}
	}
}
