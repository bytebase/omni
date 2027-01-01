CREATE SCHEMA [dump];
GO

CREATE TABLE [dump].[parents] (
	[id] INT IDENTITY(1, 1) NOT NULL,
	[name] NVARCHAR(100) NOT NULL,
	[status] VARCHAR(20) NOT NULL CONSTRAINT [DF_parents_status] DEFAULT ('open'),
	[created_at] DATETIME2(3) NOT NULL CONSTRAINT [DF_parents_created] DEFAULT (SYSUTCDATETIME()),
	[balance] DECIMAL(12, 2) NOT NULL CONSTRAINT [DF_parents_balance] DEFAULT (0),
	[computed] AS ([balance] + 1) PERSISTED,
	CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC),
	CONSTRAINT [UQ_parents_name] UNIQUE NONCLUSTERED ([name] ASC),
	CONSTRAINT [CK_parents_balance] CHECK ([balance] >= 0)
);
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'parent rows', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents';
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'the display name', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'COLUMN', @level2name = N'name';
GO

CREATE TABLE [dump].[children] (
	[id] INT NOT NULL,
	[parent_id] INT NOT NULL,
	[status] VARCHAR(20) NOT NULL,
	[note] NVARCHAR(50) NULL,
	CONSTRAINT [PK_children] PRIMARY KEY NONCLUSTERED ([id] ASC),
	CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [dump].[parents] ([id]) ON DELETE CASCADE
);
GO

CREATE NONCLUSTERED INDEX [IX_children_status] ON [dump].[children] ([status] DESC, [id] ASC);
GO

-- Constraints the server does not trust or enforce, and NOT FOR REPLICATION
-- ones, which it never trusts, restore in the same state.
CREATE TABLE [dump].[audits] (
	[id] INT NOT NULL CONSTRAINT [PK_audits] PRIMARY KEY CONSTRAINT [CK_audits_nfr] CHECK NOT FOR REPLICATION ([id] > 0),
	[row_guid] UNIQUEIDENTIFIER ROWGUIDCOL NOT NULL CONSTRAINT [DF_audits_row_guid] DEFAULT (NEWSEQUENTIALID()),
	[parent_id] INT NULL,
	[child_id] INT NULL
);
GO

ALTER TABLE [dump].[audits] WITH NOCHECK ADD CONSTRAINT [CK_audits_parent] CHECK ([parent_id] > 0), CONSTRAINT [FK_audits_parents] FOREIGN KEY ([parent_id]) REFERENCES [dump].[parents] ([id]);
GO

ALTER TABLE [dump].[audits] ADD CONSTRAINT [CK_audits_child] CHECK ([child_id] > 0), CONSTRAINT [FK_audits_children] FOREIGN KEY ([child_id]) REFERENCES [dump].[children] ([id]) NOT FOR REPLICATION;
GO

ALTER TABLE [dump].[audits] NOCHECK CONSTRAINT [CK_audits_child], [FK_audits_children];
GO

CREATE UNIQUE INDEX [UX_children_note] ON [dump].[children] ([note]) WHERE [note] IS NOT NULL;
GO

CREATE INDEX [IX_children_status_note] ON [dump].[children] ([status]) INCLUDE ([note]);
GO

-- A filtered index renders its own predicate after its INCLUDE list, and the
-- predicate is the text SQL Server reports, brackets and term order kept.
CREATE INDEX [IX_children_open] ON [dump].[children] ([parent_id]) INCLUDE ([status]) WHERE [parent_id] > 0 AND [note] IS NOT NULL;
GO

-- A partitioned rowstore index reports the partitioning column it does not
-- key at key_ordinal 0 with is_included_column 0, which is not a key.
CREATE PARTITION FUNCTION [dump_pf] (INT) AS RANGE RIGHT FOR VALUES (100, 200);
GO

CREATE PARTITION SCHEME [dump_ps] AS PARTITION [dump_pf] TO ([PRIMARY], [PRIMARY], [PRIMARY]);
GO

CREATE TABLE [dump].[events] (
	[id] INT NOT NULL,
	[tenant] INT NOT NULL,
	[payload] NVARCHAR(50) NULL
) ON [dump_ps] ([tenant]);
GO

CREATE CLUSTERED INDEX [IX_events_id] ON [dump].[events] ([id] ASC) ON [dump_ps] ([tenant]);
GO

-- An index is where its table is unless it states otherwise.
CREATE INDEX [IX_events_aligned] ON [dump].[events] ([payload]);
CREATE INDEX [IX_events_primary] ON [dump].[events] ([payload]) WITH (FILLFACTOR = 80) ON [PRIMARY];
GO

CREATE TABLE [dump].[partitioned_keys] (
	[id] INT NOT NULL,
	[at] DATETIME NOT NULL,
	[tenant] INT NOT NULL CONSTRAINT [UQ_partitioned_keys] UNIQUE ON [PRIMARY],
	CONSTRAINT [PK_partitioned_keys] PRIMARY KEY CLUSTERED ([id], [at])
);
CREATE INDEX [IX_partitioned_keys] ON [dump].[partitioned_keys] ([id]) ON [dump_ps] ([tenant]);
GO

CREATE VIEW [dump].[partitioned_view] WITH SCHEMABINDING AS SELECT [id], [tenant] FROM [dump].[partitioned_keys];
GO
CREATE UNIQUE CLUSTERED INDEX [IX_partitioned_view] ON [dump].[partitioned_view] ([id], [tenant]) ON [dump_ps] ([tenant]);
CREATE INDEX [IX_partitioned_view_tenant] ON [dump].[partitioned_view] ([tenant]);
GO

-- Each way a boundary is written.
CREATE PARTITION FUNCTION [dump_pf_empty] (INT) AS RANGE LEFT FOR VALUES ();
CREATE PARTITION FUNCTION [dump_pf_null] (DATETIME) AS RANGE LEFT FOR VALUES (NULL, '2020-01-02T03:04:05.007');
CREATE PARTITION FUNCTION [dump_pf_date] (DATE) AS RANGE RIGHT FOR VALUES ('2020-01-02');
CREATE PARTITION FUNCTION [dump_pf_offset] (DATETIMEOFFSET(7)) AS RANGE RIGHT FOR VALUES ('2020-01-02T03:04:05.1234567+08:00');
CREATE PARTITION FUNCTION [dump_pf_text] (NVARCHAR(20)) AS RANGE RIGHT FOR VALUES (N'a''b', N'é');
CREATE PARTITION FUNCTION [dump_pf_collated] (VARCHAR(20) COLLATE Latin1_General_BIN2) AS RANGE RIGHT FOR VALUES ('a');
CREATE PARTITION FUNCTION [dump_pf_float] (FLOAT) AS RANGE RIGHT FOR VALUES (0.1, 1e300);
CREATE PARTITION FUNCTION [dump_pf_money] (MONEY) AS RANGE RIGHT FOR VALUES (1234567.8912);
CREATE PARTITION FUNCTION [dump_pf_decimal] (DECIMAL(20, 5)) AS RANGE RIGHT FOR VALUES (-1234567.89123);
CREATE PARTITION FUNCTION [dump_pf_binary] (BINARY(4)) AS RANGE RIGHT FOR VALUES (0x0102);
CREATE PARTITION FUNCTION [dump_pf_guid] (UNIQUEIDENTIFIER) AS RANGE RIGHT FOR VALUES ('6F9619FF-8B86-D011-B42D-00C04FC964FF');
GO

CREATE PARTITION SCHEME [dump_ps_date] AS PARTITION [dump_pf_date] ALL TO ([PRIMARY]);
GO
CREATE TABLE [dump].[partitioned_store] ([id] INT NOT NULL, [at] DATE NOT NULL) ON [dump_ps_date] ([at]);
CREATE CLUSTERED COLUMNSTORE INDEX [CCI_partitioned_store] ON [dump].[partitioned_store];
GO

CREATE TABLE [dump].[documents] ([id] INT NOT NULL PRIMARY KEY, [body] XML NULL);
CREATE SELECTIVE XML INDEX [SXI_documents] ON [dump].[documents] ([body])
WITH XMLNAMESPACES (DEFAULT 'urn:d', 'urn:a''q' AS [ns])
FOR (
	[text] = '/a/b' AS XQUERY 'xs:string' MAXLENGTH(20) SINGLETON,
	[number] = '/a/c' AS XQUERY 'xs:double',
	[node] = '/a/d' AS XQUERY 'node()',
	[sql] = '/a/ns:e' AS SQL NVARCHAR(30) SINGLETON,
	[amount] = '/a/f' AS SQL DECIMAL(10, 2),
	[plain path] = '/a/@g'
);
GO
CREATE XML INDEX [SXI_documents_text] ON [dump].[documents] ([body]) USING XML INDEX [SXI_documents] FOR ([text]);
GO

CREATE VIEW [dump].[v_parents] AS
	SELECT [id], [name] FROM [dump].[parents];
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'view note', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'VIEW', @level1name = N'v_parents';
GO

CREATE VIEW [dump].[v_clauses] ([parent id], [as]) WITH SCHEMABINDING, VIEW_METADATA AS
-- only the named
SELECT [id], [name] FROM [dump].[parents] WHERE [name] IS NOT NULL WITH CHECK OPTION;
GO

CREATE FUNCTION [dump].[fn_name] (@id INT) RETURNS NVARCHAR(100) AS
BEGIN
	RETURN (SELECT [name] FROM [dump].[parents] WHERE [id] = @id);
END;
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'function note', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'FUNCTION', @level1name = N'fn_name';
GO

CREATE PROCEDURE [dump].[sp_parents] AS
BEGIN
	SELECT [id], [name] FROM [dump].[parents];
END;
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'procedure note', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'PROCEDURE', @level1name = N'sp_parents';
GO

CREATE TRIGGER [dump].[trg_parents] ON [dump].[parents] AFTER INSERT AS
BEGIN
	SET NOCOUNT ON;
END
GO

CREATE SEQUENCE [dump].[s] AS INT START WITH 10 INCREMENT BY 5 MINVALUE 1 MAXVALUE 1000 CACHE 20;
GO

CREATE SEQUENCE [dump].[decimal_s] AS DECIMAL(38, 0) START WITH 1 INCREMENT BY 1;
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'sequence note', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'SEQUENCE', @level1name = N's';
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'dump''s objects', @level0type = N'SCHEMA', @level0name = N'dump';
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'the default schema', @level0type = N'SCHEMA', @level0name = N'dbo';
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'parent key', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'CONSTRAINT', @level2name = N'PK_parents';
EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'unique name', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'CONSTRAINT', @level2name = N'UQ_parents_name';
EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'no debt', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'CONSTRAINT', @level2name = N'CK_parents_balance';
EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'owned by a parent', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'children', @level2type = N'CONSTRAINT', @level2name = N'FK_children_parents';
EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'insert hook', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'TRIGGER', @level2name = N'trg_parents';
GO

CREATE TRIGGER [dump].[trg_parents_off] ON [dump].[parents] AFTER UPDATE AS
BEGIN
	SET NOCOUNT ON;
END
GO

DISABLE TRIGGER [dump].[trg_parents_off] ON [dump].[parents];
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'by status', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'children', @level2type = N'INDEX', @level2name = N'IX_children_status';
GO

-- User-defined types are created before the tables, sequences and routines
-- that use them, and a table type's keys, checks and defaults restore
-- without the names SQL Server gave them.
CREATE TYPE [dump].[phone] FROM VARCHAR(20) NOT NULL;
GO

CREATE TYPE [dump].[ticket] FROM INT NULL;
GO

CREATE TYPE [dump].[lines] AS TABLE (
	[id] INT NOT NULL PRIMARY KEY,
	[phone] [dump].[phone],
	[qty] DECIMAL(10, 2) DEFAULT (0) CHECK ([qty] >= 0),
	[label] NVARCHAR(50) COLLATE Latin1_General_BIN NULL,
	[seq] INT IDENTITY(1, 1),
	[twice] AS ([id] * 2),
	UNIQUE ([label], [qty]),
	INDEX [IX_lines_phone] NONCLUSTERED ([phone] DESC)
);
GO

-- A column of a NOT NULL alias type that states NULL stays nullable.
CREATE TABLE [dump].[contacts] (
	[id] INT NOT NULL CONSTRAINT [PK_contacts] PRIMARY KEY,
	[phone] [dump].[phone],
	[fax] [dump].[phone] NULL
);
GO

CREATE SEQUENCE [dump].[ticket_s] AS [dump].[ticket] START WITH 1 INCREMENT BY 1;
GO

CREATE PROCEDURE [dump].[sp_lines] @phone [dump].[phone], @lines [dump].[lines] READONLY AS
SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
GO

-- SQL Server keeps the text a module had before a rename, with its old name.
CREATE TABLE [dump].[old_table] ([id] INT NOT NULL);
GO

CREATE VIEW [dump].[old_view] AS SELECT [id] FROM [dump].[parents]
GO

CREATE PROC [dump].[old_proc] AS SELECT 1;
GO

/* the old_function VIEW */ CREATE FUNCTION [dump].[old_function] () RETURNS INT AS BEGIN RETURN 1; END;
GO

CREATE TRIGGER [dump].[old_trigger] ON [dump].[old_table] WITH EXECUTE AS OWNER FOR UPDATE, DELETE NOT FOR REPLICATION AS SET NOCOUNT ON;
GO

CREATE TRIGGER [dump].[old_view_trigger] ON [dump].[old_view] INSTEAD OF INSERT AS SET NOCOUNT ON;
GO

EXEC sp_rename 'dump.old_trigger', 'new_trigger';
GO

EXEC sp_rename 'dump.old_view_trigger', 'new view trigger';
GO

EXEC sp_rename 'dump.old_table', 'new_table';
GO

EXEC sp_rename 'dump.old_view', 'new_view';
GO

EXEC sp_rename 'dump.old_proc', 'new_proc';
GO

EXEC sp_rename 'dump.old_function', 'new_function';
GO

-- What a table, its columns and its indexes state beside their names and types.
CREATE TYPE [dump].[ratio] FROM REAL NULL;
GO

CREATE TYPE [dump].[distinct_ids] AS TABLE ([id] INT NOT NULL PRIMARY KEY WITH (IGNORE_DUP_KEY = ON), [n] INT NOT NULL, INDEX [ix_n] ([n]));
GO

CREATE TABLE [dump].[stated] (
    [id] INT IDENTITY(5, 2) NOT FOR REPLICATION NOT NULL,
    [single] FLOAT(24) NULL,
    [ratio] [dump].[ratio],
    [email] NVARCHAR(50) COLLATE Latin1_General_BIN MASKED WITH (FUNCTION = 'partial(1,"x''x",0)') NOT NULL CONSTRAINT [DF_stated_email] DEFAULT N'',
    [rare] INT SPARSE NULL,
    [rares] XML COLUMN_SET FOR ALL_SPARSE_COLUMNS,
    [body] XML NULL,
    CONSTRAINT [PK_stated] PRIMARY KEY CLUSTERED ([id]) WITH (FILLFACTOR = 70, PAD_INDEX = ON, IGNORE_DUP_KEY = ON, ALLOW_ROW_LOCKS = OFF)
);
GO

CREATE UNIQUE INDEX [IX_stated_options] ON [dump].[stated] ([single] DESC) INCLUDE ([ratio]) WHERE [single] IS NOT NULL
WITH (FILLFACTOR = 50, STATISTICS_NORECOMPUTE = ON, ALLOW_PAGE_LOCKS = OFF, OPTIMIZE_FOR_SEQUENTIAL_KEY = ON);
GO

CREATE INDEX [IX_stated_disabled] ON [dump].[stated] ([ratio]);
GO

ALTER INDEX [IX_stated_disabled] ON [dump].[stated] DISABLE;
GO

CREATE PRIMARY XML INDEX [XML_stated] ON [dump].[stated] ([body]) WITH (FILLFACTOR = 60);
GO

CREATE XML INDEX [XML_stated_path] ON [dump].[stated] ([body]) USING XML INDEX [XML_stated] FOR PATH WITH (ALLOW_ROW_LOCKS = OFF);
GO

ALTER TABLE [dump].[stated] SET (LOCK_ESCALATION = DISABLE);
GO

CREATE TABLE [dump].[stated_columns] ([id] INT NOT NULL CONSTRAINT [PK_stated_columns] PRIMARY KEY, [n] INT NULL, INDEX [IX_stated_columns_n] ([n]));
GO

CREATE NONCLUSTERED COLUMNSTORE INDEX [NCCI_stated_columns] ON [dump].[stated_columns] ([n]) WITH (COMPRESSION_DELAY = 10);
GO

-- Takes the table's other indexes with it.
ALTER INDEX [PK_stated_columns] ON [dump].[stated_columns] DISABLE;
GO

-- Graph tables: the server adds columns and an index to each.
CREATE TABLE [dump].[graph_a_people] ([id] INT NOT NULL CONSTRAINT [PK_graph_a_people] PRIMARY KEY, [name] NVARCHAR(20) NULL, INDEX [IX_people_node] ([id]) INCLUDE ($node_id)) AS NODE;
GO

CREATE TABLE [dump].[graph_b_knows] (
    [since] DATE NULL,
    CONSTRAINT [UQ_knows] UNIQUE ($edge_id),
    INDEX [IX_knows] ($to_id, $from_id, [since]),
    CONSTRAINT [EC_knows] CONNECTION ([dump].[graph_a_people] TO [dump].[graph_a_people]) ON DELETE CASCADE
) AS EDGE;
GO

CREATE TABLE [dump].[graph_c_likes] AS EDGE;
GO

ALTER TABLE [dump].[graph_c_likes] ADD CONSTRAINT [EC_likes] CONNECTION ([dump].[graph_a_people] TO [dump].[graph_a_people]);
GO

ALTER TABLE [dump].[graph_c_likes] NOCHECK CONSTRAINT [EC_likes];
GO

-- Modules made with ANSI_NULLS and QUOTED_IDENTIFIER off, which the server
-- keeps with them: "a b" is a string there.
SET ANSI_NULLS OFF;
GO

SET QUOTED_IDENTIFIER OFF;
GO

CREATE VIEW [dump].[quoted_view] AS SELECT "a b" AS [x];
GO

CREATE FUNCTION [dump].[quoted_function] () RETURNS VARCHAR(10) AS BEGIN RETURN "it's"; END;
GO

CREATE PROCEDURE [dump].[quoted_procedure] @x INT AS IF @x = NULL SELECT "a;b" AS [x];
GO

CREATE TRIGGER [dump].[quoted_trigger] ON [dump].[stated] AFTER INSERT, UPDATE AS PRINT "x";
GO

SET ANSI_NULLS ON;
GO

SET QUOTED_IDENTIFIER ON;
GO

CREATE TRIGGER [dump].[stated_last] ON [dump].[stated] AFTER UPDATE AS SET NOCOUNT ON;
GO

EXEC sp_settriggerorder @triggername = 'dump.quoted_trigger', @order = 'First', @stmttype = 'UPDATE';
GO

EXEC sp_settriggerorder @triggername = 'dump.stated_last', @order = 'Last', @stmttype = 'UPDATE';
GO
