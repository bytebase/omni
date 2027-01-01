-- pin: default mcr.microsoft.com/mssql/server:2022-CU27-GDR1-ubuntu-22.04 sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718 16.0.4305.5

== TestDumpRestores default#1
> exec
| CREATE SCHEMA [dump];
< ok 0 -
> exec
| CREATE TABLE [dump].[parents] (
| 	[id] INT IDENTITY(1, 1) NOT NULL,
| 	[name] NVARCHAR(100) NOT NULL,
| 	[status] VARCHAR(20) NOT NULL CONSTRAINT [DF_parents_status] DEFAULT ('open'),
| 	[created_at] DATETIME2(3) NOT NULL CONSTRAINT [DF_parents_created] DEFAULT (SYSUTCDATETIME()),
| 	[balance] DECIMAL(12, 2) NOT NULL CONSTRAINT [DF_parents_balance] DEFAULT (0),
| 	[computed] AS ([balance] + 1) PERSISTED,
| 	CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC),
| 	CONSTRAINT [UQ_parents_name] UNIQUE NONCLUSTERED ([name] ASC),
| 	CONSTRAINT [CK_parents_balance] CHECK ([balance] >= 0)
| );
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'parent rows', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents';
< ok 2 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'the display name', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'COLUMN', @level2name = N'name';
< ok 2 -
> exec
| CREATE TABLE [dump].[children] (
| 	[id] INT NOT NULL,
| 	[parent_id] INT NOT NULL,
| 	[status] VARCHAR(20) NOT NULL,
| 	[note] NVARCHAR(50) NULL,
| 	CONSTRAINT [PK_children] PRIMARY KEY NONCLUSTERED ([id] ASC),
| 	CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [dump].[parents] ([id]) ON DELETE CASCADE
| );
< ok 0 -
> exec
| CREATE NONCLUSTERED INDEX [IX_children_status] ON [dump].[children] ([status] DESC, [id] ASC);
< ok 0 -
> exec
| -- Constraints the server does not trust or enforce, and NOT FOR REPLICATION
| -- ones, which it never trusts, restore in the same state.
| CREATE TABLE [dump].[audits] (
| 	[id] INT NOT NULL CONSTRAINT [PK_audits] PRIMARY KEY CONSTRAINT [CK_audits_nfr] CHECK NOT FOR REPLICATION ([id] > 0),
| 	[row_guid] UNIQUEIDENTIFIER ROWGUIDCOL NOT NULL CONSTRAINT [DF_audits_row_guid] DEFAULT (NEWSEQUENTIALID()),
| 	[parent_id] INT NULL,
| 	[child_id] INT NULL
| );
< ok 0 -
> exec
| ALTER TABLE [dump].[audits] WITH NOCHECK ADD CONSTRAINT [CK_audits_parent] CHECK ([parent_id] > 0), CONSTRAINT [FK_audits_parents] FOREIGN KEY ([parent_id]) REFERENCES [dump].[parents] ([id]);
< ok 0 -
> exec
| ALTER TABLE [dump].[audits] ADD CONSTRAINT [CK_audits_child] CHECK ([child_id] > 0), CONSTRAINT [FK_audits_children] FOREIGN KEY ([child_id]) REFERENCES [dump].[children] ([id]) NOT FOR REPLICATION;
< ok 0 -
> exec
| ALTER TABLE [dump].[audits] NOCHECK CONSTRAINT [CK_audits_child], [FK_audits_children];
< ok 0 -
> exec
| CREATE UNIQUE INDEX [UX_children_note] ON [dump].[children] ([note]) WHERE [note] IS NOT NULL;
< ok 0 -
> exec
| CREATE INDEX [IX_children_status_note] ON [dump].[children] ([status]) INCLUDE ([note]);
< ok 0 -
> exec
| -- A filtered index renders its own predicate after its INCLUDE list, and the
| -- predicate is the text SQL Server reports, brackets and term order kept.
| CREATE INDEX [IX_children_open] ON [dump].[children] ([parent_id]) INCLUDE ([status]) WHERE [parent_id] > 0 AND [note] IS NOT NULL;
< ok 0 -
> exec
| -- A partitioned rowstore index reports the partitioning column it does not
| -- key at key_ordinal 0 with is_included_column 0, which is not a key.
| CREATE PARTITION FUNCTION [dump_pf] (INT) AS RANGE RIGHT FOR VALUES (100, 200);
< ok 0 -
> exec
| CREATE PARTITION SCHEME [dump_ps] AS PARTITION [dump_pf] TO ([PRIMARY], [PRIMARY], [PRIMARY]);
< ok 0 -
> exec
| CREATE TABLE [dump].[events] (
| 	[id] INT NOT NULL,
| 	[tenant] INT NOT NULL,
| 	[payload] NVARCHAR(50) NULL
| ) ON [dump_ps] ([tenant]);
< ok 0 -
> exec
| CREATE CLUSTERED INDEX [IX_events_id] ON [dump].[events] ([id] ASC) ON [dump_ps] ([tenant]);
< ok 0 -
> exec
| -- An index is where its table is unless it states otherwise.
| CREATE INDEX [IX_events_aligned] ON [dump].[events] ([payload]);
| CREATE INDEX [IX_events_primary] ON [dump].[events] ([payload]) WITH (FILLFACTOR = 80) ON [PRIMARY];
< ok 0 -
> exec
| CREATE TABLE [dump].[partitioned_keys] (
| 	[id] INT NOT NULL,
| 	[at] DATETIME NOT NULL,
| 	[tenant] INT NOT NULL CONSTRAINT [UQ_partitioned_keys] UNIQUE ON [PRIMARY],
| 	CONSTRAINT [PK_partitioned_keys] PRIMARY KEY CLUSTERED ([id], [at])
| );
| CREATE INDEX [IX_partitioned_keys] ON [dump].[partitioned_keys] ([id]) ON [dump_ps] ([tenant]);
< ok 0 -
> exec
| CREATE VIEW [dump].[partitioned_view] WITH SCHEMABINDING AS SELECT [id], [tenant] FROM [dump].[partitioned_keys];
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [IX_partitioned_view] ON [dump].[partitioned_view] ([id], [tenant]) ON [dump_ps] ([tenant]);
| CREATE INDEX [IX_partitioned_view_tenant] ON [dump].[partitioned_view] ([tenant]);
< ok 0 -
> exec
| -- Each way a boundary is written.
| CREATE PARTITION FUNCTION [dump_pf_empty] (INT) AS RANGE LEFT FOR VALUES ();
| CREATE PARTITION FUNCTION [dump_pf_null] (DATETIME) AS RANGE LEFT FOR VALUES (NULL, '2020-01-02T03:04:05.007');
| CREATE PARTITION FUNCTION [dump_pf_date] (DATE) AS RANGE RIGHT FOR VALUES ('2020-01-02');
| CREATE PARTITION FUNCTION [dump_pf_offset] (DATETIMEOFFSET(7)) AS RANGE RIGHT FOR VALUES ('2020-01-02T03:04:05.1234567+08:00');
| CREATE PARTITION FUNCTION [dump_pf_text] (NVARCHAR(20)) AS RANGE RIGHT FOR VALUES (N'a''b', N'é');
| CREATE PARTITION FUNCTION [dump_pf_collated] (VARCHAR(20) COLLATE Latin1_General_BIN2) AS RANGE RIGHT FOR VALUES ('a');
| CREATE PARTITION FUNCTION [dump_pf_float] (FLOAT) AS RANGE RIGHT FOR VALUES (0.1, 1e300);
| CREATE PARTITION FUNCTION [dump_pf_money] (MONEY) AS RANGE RIGHT FOR VALUES (1234567.8912);
| CREATE PARTITION FUNCTION [dump_pf_decimal] (DECIMAL(20, 5)) AS RANGE RIGHT FOR VALUES (-1234567.89123);
| CREATE PARTITION FUNCTION [dump_pf_binary] (BINARY(4)) AS RANGE RIGHT FOR VALUES (0x0102);
| CREATE PARTITION FUNCTION [dump_pf_guid] (UNIQUEIDENTIFIER) AS RANGE RIGHT FOR VALUES ('6F9619FF-8B86-D011-B42D-00C04FC964FF');
< ok 0 -
> exec
| CREATE PARTITION SCHEME [dump_ps_date] AS PARTITION [dump_pf_date] ALL TO ([PRIMARY]);
< ok 0 -
> exec
| CREATE TABLE [dump].[partitioned_store] ([id] INT NOT NULL, [at] DATE NOT NULL) ON [dump_ps_date] ([at]);
| CREATE CLUSTERED COLUMNSTORE INDEX [CCI_partitioned_store] ON [dump].[partitioned_store];
< ok 0 -
> exec
| CREATE TABLE [dump].[documents] ([id] INT NOT NULL PRIMARY KEY, [body] XML NULL);
| CREATE SELECTIVE XML INDEX [SXI_documents] ON [dump].[documents] ([body])
| WITH XMLNAMESPACES (DEFAULT 'urn:d', 'urn:a''q' AS [ns])
| FOR (
| 	[text] = '/a/b' AS XQUERY 'xs:string' MAXLENGTH(20) SINGLETON,
| 	[number] = '/a/c' AS XQUERY 'xs:double',
| 	[node] = '/a/d' AS XQUERY 'node()',
| 	[sql] = '/a/ns:e' AS SQL NVARCHAR(30) SINGLETON,
| 	[amount] = '/a/f' AS SQL DECIMAL(10, 2),
| 	[plain path] = '/a/@g'
| );
< ok 0 -
> exec
| CREATE XML INDEX [SXI_documents_text] ON [dump].[documents] ([body]) USING XML INDEX [SXI_documents] FOR ([text]);
< ok 0 -
> exec
| CREATE VIEW [dump].[v_parents] AS
| 	SELECT [id], [name] FROM [dump].[parents];
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'view note', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'VIEW', @level1name = N'v_parents';
< ok 2 -
> exec
| CREATE VIEW [dump].[v_clauses] ([parent id], [as]) WITH SCHEMABINDING, VIEW_METADATA AS
| -- only the named
| SELECT [id], [name] FROM [dump].[parents] WHERE [name] IS NOT NULL WITH CHECK OPTION;
< ok 0 -
> exec
| CREATE FUNCTION [dump].[fn_name] (@id INT) RETURNS NVARCHAR(100) AS
| BEGIN
| 	RETURN (SELECT [name] FROM [dump].[parents] WHERE [id] = @id);
| END;
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'function note', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'FUNCTION', @level1name = N'fn_name';
< ok 2 -
> exec
| CREATE PROCEDURE [dump].[sp_parents] AS
| BEGIN
| 	SELECT [id], [name] FROM [dump].[parents];
| END;
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'procedure note', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'PROCEDURE', @level1name = N'sp_parents';
< ok 2 -
> exec
| CREATE TRIGGER [dump].[trg_parents] ON [dump].[parents] AFTER INSERT AS
| BEGIN
| 	SET NOCOUNT ON;
| END
< ok 0 -
> exec
| CREATE SEQUENCE [dump].[s] AS INT START WITH 10 INCREMENT BY 5 MINVALUE 1 MAXVALUE 1000 CACHE 20;
< ok 0 -
> exec
| CREATE SEQUENCE [dump].[decimal_s] AS DECIMAL(38, 0) START WITH 1 INCREMENT BY 1;
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'sequence note', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'SEQUENCE', @level1name = N's';
< ok 2 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'dump''s objects', @level0type = N'SCHEMA', @level0name = N'dump';
< ok 2 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'the default schema', @level0type = N'SCHEMA', @level0name = N'dbo';
< ok 2 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'parent key', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'CONSTRAINT', @level2name = N'PK_parents';
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'unique name', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'CONSTRAINT', @level2name = N'UQ_parents_name';
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'no debt', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'CONSTRAINT', @level2name = N'CK_parents_balance';
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'owned by a parent', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'children', @level2type = N'CONSTRAINT', @level2name = N'FK_children_parents';
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'insert hook', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'TRIGGER', @level2name = N'trg_parents';
< ok 10 -
> exec
| CREATE TRIGGER [dump].[trg_parents_off] ON [dump].[parents] AFTER UPDATE AS
| BEGIN
| 	SET NOCOUNT ON;
| END
< ok 0 -
> exec
| DISABLE TRIGGER [dump].[trg_parents_off] ON [dump].[parents];
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'by status', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'children', @level2type = N'INDEX', @level2name = N'IX_children_status';
< ok 2 -
> exec
| -- User-defined types are created before the tables, sequences and routines
| -- that use them, and a table type's keys, checks and defaults restore
| -- without the names SQL Server gave them.
| CREATE TYPE [dump].[phone] FROM VARCHAR(20) NOT NULL;
< ok 0 -
> exec
| CREATE TYPE [dump].[ticket] FROM INT NULL;
< ok 0 -
> exec
| CREATE TYPE [dump].[lines] AS TABLE (
| 	[id] INT NOT NULL PRIMARY KEY,
| 	[phone] [dump].[phone],
| 	[qty] DECIMAL(10, 2) DEFAULT (0) CHECK ([qty] >= 0),
| 	[label] NVARCHAR(50) COLLATE Latin1_General_BIN NULL,
| 	[seq] INT IDENTITY(1, 1),
| 	[twice] AS ([id] * 2),
| 	UNIQUE ([label], [qty]),
| 	INDEX [IX_lines_phone] NONCLUSTERED ([phone] DESC)
| );
< ok 0 -
> exec
| -- A column of a NOT NULL alias type that states NULL stays nullable.
| CREATE TABLE [dump].[contacts] (
| 	[id] INT NOT NULL CONSTRAINT [PK_contacts] PRIMARY KEY,
| 	[phone] [dump].[phone],
| 	[fax] [dump].[phone] NULL
| );
< ok 0 -
> exec
| CREATE SEQUENCE [dump].[ticket_s] AS [dump].[ticket] START WITH 1 INCREMENT BY 1;
< ok 0 -
> exec
| CREATE PROCEDURE [dump].[sp_lines] @phone [dump].[phone], @lines [dump].[lines] READONLY AS
| SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
< ok 0 -
> exec
| -- SQL Server keeps the text a module had before a rename, with its old name.
| CREATE TABLE [dump].[old_table] ([id] INT NOT NULL);
< ok 0 -
> exec
| CREATE VIEW [dump].[old_view] AS SELECT [id] FROM [dump].[parents]
< ok 0 -
> exec
| CREATE PROC [dump].[old_proc] AS SELECT 1;
< ok 0 -
> exec
| /* the old_function VIEW */ CREATE FUNCTION [dump].[old_function] () RETURNS INT AS BEGIN RETURN 1; END;
< ok 0 -
> exec
| CREATE TRIGGER [dump].[old_trigger] ON [dump].[old_table] WITH EXECUTE AS OWNER FOR UPDATE, DELETE NOT FOR REPLICATION AS SET NOCOUNT ON;
< ok 0 -
> exec
| CREATE TRIGGER [dump].[old_view_trigger] ON [dump].[old_view] INSTEAD OF INSERT AS SET NOCOUNT ON;
< ok 0 -
> exec
| EXEC sp_rename 'dump.old_trigger', 'new_trigger';
< ok 0 -
> exec
| EXEC sp_rename 'dump.old_view_trigger', 'new view trigger';
< ok 0 -
> exec
| EXEC sp_rename 'dump.old_table', 'new_table';
< ok 0 -
> exec
| EXEC sp_rename 'dump.old_view', 'new_view';
< ok 0 -
> exec
| EXEC sp_rename 'dump.old_proc', 'new_proc';
< ok 0 -
> exec
| EXEC sp_rename 'dump.old_function', 'new_function';
< ok 0 -
> exec
| -- What a table, its columns and its indexes state beside their names and types.
| CREATE TYPE [dump].[ratio] FROM REAL NULL;
< ok 0 -
> exec
| CREATE TYPE [dump].[distinct_ids] AS TABLE ([id] INT NOT NULL PRIMARY KEY WITH (IGNORE_DUP_KEY = ON), [n] INT NOT NULL, INDEX [ix_n] ([n]));
< ok 0 -
> exec
| CREATE TABLE [dump].[stated] (
|     [id] INT IDENTITY(5, 2) NOT FOR REPLICATION NOT NULL,
|     [single] FLOAT(24) NULL,
|     [ratio] [dump].[ratio],
|     [email] NVARCHAR(50) COLLATE Latin1_General_BIN MASKED WITH (FUNCTION = 'partial(1,"x''x",0)') NOT NULL CONSTRAINT [DF_stated_email] DEFAULT N'',
|     [rare] INT SPARSE NULL,
|     [rares] XML COLUMN_SET FOR ALL_SPARSE_COLUMNS,
|     [body] XML NULL,
|     CONSTRAINT [PK_stated] PRIMARY KEY CLUSTERED ([id]) WITH (FILLFACTOR = 70, PAD_INDEX = ON, IGNORE_DUP_KEY = ON, ALLOW_ROW_LOCKS = OFF)
| );
< ok 0 -
> exec
| CREATE UNIQUE INDEX [IX_stated_options] ON [dump].[stated] ([single] DESC) INCLUDE ([ratio]) WHERE [single] IS NOT NULL
| WITH (FILLFACTOR = 50, STATISTICS_NORECOMPUTE = ON, ALLOW_PAGE_LOCKS = OFF, OPTIMIZE_FOR_SEQUENTIAL_KEY = ON);
< ok 0 -
> exec
| CREATE INDEX [IX_stated_disabled] ON [dump].[stated] ([ratio]);
< ok 0 -
> exec
| ALTER INDEX [IX_stated_disabled] ON [dump].[stated] DISABLE;
< ok 0 -
> exec
| CREATE PRIMARY XML INDEX [XML_stated] ON [dump].[stated] ([body]) WITH (FILLFACTOR = 60);
< ok 0 -
> exec
| CREATE XML INDEX [XML_stated_path] ON [dump].[stated] ([body]) USING XML INDEX [XML_stated] FOR PATH WITH (ALLOW_ROW_LOCKS = OFF);
< ok 0 -
> exec
| ALTER TABLE [dump].[stated] SET (LOCK_ESCALATION = DISABLE);
< ok 0 -
> exec
| CREATE TABLE [dump].[stated_columns] ([id] INT NOT NULL CONSTRAINT [PK_stated_columns] PRIMARY KEY, [n] INT NULL, INDEX [IX_stated_columns_n] ([n]));
< ok 0 -
> exec
| CREATE NONCLUSTERED COLUMNSTORE INDEX [NCCI_stated_columns] ON [dump].[stated_columns] ([n]) WITH (COMPRESSION_DELAY = 10);
< ok 0 -
> exec
| -- Takes the table's other indexes with it.
| ALTER INDEX [PK_stated_columns] ON [dump].[stated_columns] DISABLE;
< ok 0 -
> exec
| -- Graph tables: the server adds columns and an index to each.
| CREATE TABLE [dump].[graph_a_people] ([id] INT NOT NULL CONSTRAINT [PK_graph_a_people] PRIMARY KEY, [name] NVARCHAR(20) NULL, INDEX [IX_people_node] ([id]) INCLUDE ($node_id)) AS NODE;
< ok 0 -
> exec
| CREATE TABLE [dump].[graph_b_knows] (
|     [since] DATE NULL,
|     CONSTRAINT [UQ_knows] UNIQUE ($edge_id),
|     INDEX [IX_knows] ($to_id, $from_id, [since]),
|     CONSTRAINT [EC_knows] CONNECTION ([dump].[graph_a_people] TO [dump].[graph_a_people]) ON DELETE CASCADE
| ) AS EDGE;
< ok 0 -
> exec
| CREATE TABLE [dump].[graph_c_likes] AS EDGE;
< ok 0 -
> exec
| ALTER TABLE [dump].[graph_c_likes] ADD CONSTRAINT [EC_likes] CONNECTION ([dump].[graph_a_people] TO [dump].[graph_a_people]);
< ok 0 -
> exec
| ALTER TABLE [dump].[graph_c_likes] NOCHECK CONSTRAINT [EC_likes];
< ok 0 -
> exec
| -- Modules made with ANSI_NULLS and QUOTED_IDENTIFIER off, which the server
| -- keeps with them: "a b" is a string there.
| SET ANSI_NULLS OFF;
< ok 0 -
> exec
| SET QUOTED_IDENTIFIER OFF;
< ok 0 -
> exec
| CREATE VIEW [dump].[quoted_view] AS SELECT "a b" AS [x];
< ok 0 -
> exec
| CREATE FUNCTION [dump].[quoted_function] () RETURNS VARCHAR(10) AS BEGIN RETURN "it's"; END;
< ok 0 -
> exec
| CREATE PROCEDURE [dump].[quoted_procedure] @x INT AS IF @x = NULL SELECT "a;b" AS [x];
< ok 0 -
> exec
| CREATE TRIGGER [dump].[quoted_trigger] ON [dump].[stated] AFTER INSERT, UPDATE AS PRINT "x";
< ok 0 -
> exec
| SET ANSI_NULLS ON;
< ok 0 -
> exec
| SET QUOTED_IDENTIFIER ON;
< ok 0 -
> exec
| CREATE TRIGGER [dump].[stated_last] ON [dump].[stated] AFTER UPDATE AS SET NOCOUNT ON;
< ok 0 -
> exec
| EXEC sp_settriggerorder @triggername = 'dump.quoted_trigger', @order = 'First', @stmttype = 'UPDATE';
< ok 0 -
> exec
| EXEC sp_settriggerorder @triggername = 'dump.stated_last', @order = 'Last', @stmttype = 'UPDATE';
< ok 0 -
> begin
< ok
> query
|
| 		SELECT s.schema_name, CAST(ep.value AS NVARCHAR(MAX)) FROM INFORMATION_SCHEMA.SCHEMATA s
| 		LEFT JOIN sys.extended_properties ep ON ep.class = 3 AND ep.major_id = SCHEMA_ID(s.schema_name) AND ep.minor_id = 0 AND ep.name = 'MS_Description'
| 		WHERE s.schema_name NOT IN ('db_owner', 'db_accessadmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_ddladmin', 'db_denydatareader', 'db_denydatawriter', 'db_securityadmin', 'guest', 'INFORMATION_SCHEMA', 'sys');
< result
< column "schema_name" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| dbo
: string
| the default schema
< row
: string
| dump
: string
| dump's objects
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.indexes', 'optimize_for_sequential_key') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< column "" "INT"
< row
: int64 1
: int64 1
: int64 1
> query
|
| 	SELECT
| 		p.major_id AS object_id,
| 		p.minor_id AS column_id,
| 		CAST(p.[value] AS nvarchar(4000)) AS comment
| 	FROM sys.extended_properties p
| 	WHERE p.class = 1 AND p.name = 'MS_Description' AND p.minor_id > 0
< result
< column "object_id" "INT"
< column "column_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 901578250
: int64 2
: string
| the display name
> query
|
| 	SELECT 
| 		so.object_id,
| 		dc.definition,
| 		so.name AS default_name
| 	FROM sys.objects so
| 	INNER JOIN sys.default_constraints dc ON dc.object_id = so.object_id
| 	WHERE so.type = 'D'
< result
< column "object_id" "INT"
< column "definition" "NVARCHAR"
< column "default_name" "NVARCHAR"
< row
: int64 949578421
: string
| ('open')
: string
| DF_parents_status
< row
: int64 965578478
: string
| (sysutcdatetime())
: string
| DF_parents_created
< row
: int64 981578535
: string
| ((0))
: string
| DF_parents_balance
< row
: int64 1109578991
: string
| (newsequentialid())
: string
| DF_audits_row_guid
< row
: int64 1509580416
: string
| ((0))
: string
| DF__TT_lines_57__qty__standin1
< row
: int64 1765581328
: string
| (N'')
: string
| DF_stated_email
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 		OBJECT_NAME(c.object_id) AS table_name,
| 		c.object_id,
| 		c.column_id,
| 		c.name AS column_name,
| 		CASE WHEN t.is_user_defined = 1 THEN QUOTENAME(SCHEMA_NAME(t.schema_id)) + '.' + QUOTENAME(t.name) ELSE t.name END AS type_name,
| 		c.is_computed,
| 		cc.definition,
| 		cc.is_persisted,
| 		c.max_length,
| 		c.precision AS precision,
| 		c.scale,
| 		c.collation_name,
| 		c.is_nullable,
| 		c.is_identity,
| 		c.default_object_id,
| 		id.seed_value AS seed_value,
| 		id.increment_value AS increment_value,
| 		c.is_sparse,
| 		c.is_rowguidcol,
| 		c.is_hidden AS is_hidden,
| 		id.is_not_for_replication,
| 		c.is_column_set,
| 		mc.masking_function AS masking_function
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 		LEFT JOIN sys.masked_columns mc ON mc.object_id = c.object_id AND mc.column_id = c.column_id AND mc.is_masked = 1
| 	WHERE s.name in (N'dbo',N'dump')
| 	ORDER BY s.name ASC, c.object_id ASC, c.column_id ASC
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "object_id" "INT"
< column "column_id" "INT"
< column "column_name" "NVARCHAR"
< column "type_name" "NVARCHAR"
< column "is_computed" "BIT"
< column "definition" "NVARCHAR"
< column "is_persisted" "BIT"
< column "max_length" "SMALLINT"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "collation_name" "NVARCHAR"
< column "is_nullable" "BIT"
< column "is_identity" "BIT"
< column "default_object_id" "INT"
< column "seed_value" "SQL_VARIANT"
< column "increment_value" "SQL_VARIANT"
< column "is_sparse" "BIT"
< column "is_rowguidcol" "BIT"
< column "is_hidden" "BIT"
< column "is_not_for_replication" "BIT"
< column "is_column_set" "BIT"
< column "masking_function" "NVARCHAR"
< row
: string
| dump
: string
| parents
: int64 901578250
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: int64 1
: int64 1
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 901578250
: int64 2
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 200
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 901578250
: int64 3
: string
| status
: string
| varchar
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 949578421
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 901578250
: int64 4
: string
| created_at
: string
| datetime2
: bool false
: null
: null
: int64 7
: int64 23
: int64 3
: null
: bool false
: bool false
: int64 965578478
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 901578250
: int64 5
: string
| balance
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 12
: int64 2
: null
: bool false
: bool false
: int64 981578535
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 901578250
: int64 6
: string
| computed
: string
| decimal
: bool true
: string
| ([balance]+(1))
: bool true
: int64 9
: int64 13
: int64 2
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 2
: string
| parent_id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 3
: string
| status
: string
| varchar
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 4
: string
| note
: string
| nvarchar
: bool false
: null
: null
: int64 100
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| audits
: int64 1061578820
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| audits
: int64 1061578820
: int64 2
: string
| row_guid
: string
| uniqueidentifier
: bool false
: null
: null
: int64 16
: int64 0
: int64 0
: null
: bool false
: bool false
: int64 1109578991
: null
: null
: bool false
: bool true
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| audits
: int64 1061578820
: int64 3
: string
| parent_id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| audits
: int64 1061578820
: int64 4
: string
| child_id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| events
: int64 1189579276
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| events
: int64 1189579276
: int64 2
: string
| tenant
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| events
: int64 1189579276
: int64 3
: string
| payload
: string
| nvarchar
: bool false
: null
: null
: int64 100
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: int64 1205579333
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: int64 1205579333
: int64 2
: string
| at
: string
| datetime
: bool false
: null
: null
: int64 8
: int64 23
: int64 3
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: int64 1205579333
: int64 3
: string
| tenant
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_view
: int64 1253579504
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_view
: int64 1253579504
: int64 2
: string
| tenant
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_store
: int64 1269579561
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_store
: int64 1269579561
: int64 2
: string
| at
: string
| date
: bool false
: null
: null
: int64 3
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| documents
: int64 1285579618
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| documents
: int64 1285579618
: int64 2
: string
| body
: string
| xml
: bool false
: null
: null
: int64 -1
: int64 0
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| v_parents
: int64 1333579789
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: null
: null
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| v_parents
: int64 1333579789
: int64 2
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 200
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| v_clauses
: int64 1349579846
: int64 1
: string
| parent id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: null
: null
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| v_clauses
: int64 1349579846
: int64 2
: string
| as
: string
| nvarchar
: bool false
: null
: null
: int64 200
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: int64 1461580245
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: int64 1461580245
: int64 2
: string
| phone
: string
| [dump].[phone]
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: int64 1461580245
: int64 3
: string
| qty
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
: null
: bool true
: bool false
: int64 1509580416
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: int64 1461580245
: int64 4
: string
| label
: string
| nvarchar
: bool false
: null
: null
: int64 100
: int64 0
: int64 0
: string
| Latin1_General_BIN
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: int64 1461580245
: int64 5
: string
| seq
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: int64 1
: int64 1
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: int64 1461580245
: int64 6
: string
| twice
: string
| int
: bool true
: string
| ([id]*(2))
: bool false
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| contacts
: int64 1541580530
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| contacts
: int64 1541580530
: int64 2
: string
| phone
: string
| [dump].[phone]
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| contacts
: int64 1541580530
: int64 3
: string
| fax
: string
| [dump].[phone]
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| new_table
: int64 1605580758
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| new_view
: int64 1621580815
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: null
: null
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| TT_distinct_ids_656C112C
: int64 1701581100
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_distinct_ids_656C112C
: int64 1701581100
: int64 2
: string
| n
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: int64 5
: int64 2
: bool false
: bool false
: bool false
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 2
: string
| single
: string
| real
: bool false
: null
: null
: int64 4
: int64 24
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 3
: string
| ratio
: string
| [dump].[ratio]
: bool false
: null
: null
: int64 4
: int64 24
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 4
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 100
: int64 0
: int64 0
: string
| Latin1_General_BIN
: bool false
: bool false
: int64 1765581328
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: string
| partial(1, "x''x", 0)
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 5
: string
| rare
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool true
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 6
: string
| rares
: string
| xml
: bool false
: null
: null
: int64 -1
: int64 0
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool true
: null
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 7
: string
| body
: string
| xml
: bool false
: null
: null
: int64 -1
: int64 0
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: int64 1797581442
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: int64 1797581442
: int64 2
: string
| n
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: int64 1829581556
: int64 1
: string
| graph_id_00000000000000000000000000000002
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: int64 1829581556
: int64 2
: string
| $node_id_00000000000000000000000000000003
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: int64 1829581556
: int64 3
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: int64 1829581556
: int64 4
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 40
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 1
: string
| graph_id_00000000000000000000000000000004
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 2
: string
| $edge_id_00000000000000000000000000000005
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 3
: string
| from_obj_id_00000000000000000000000000000006
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 4
: string
| from_id_00000000000000000000000000000007
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 5
: string
| $from_id_00000000000000000000000000000008
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 6
: string
| to_obj_id_00000000000000000000000000000009
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 7
: string
| to_id_00000000000000000000000000000010
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 8
: string
| $to_id_00000000000000000000000000000011
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 9
: string
| since
: string
| date
: bool false
: null
: null
: int64 3
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 1909581841
: int64 1
: string
| graph_id_00000000000000000000000000000012
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 1909581841
: int64 2
: string
| $edge_id_00000000000000000000000000000013
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 1909581841
: int64 3
: string
| from_obj_id_00000000000000000000000000000014
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 1909581841
: int64 4
: string
| from_id_00000000000000000000000000000015
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 1909581841
: int64 5
: string
| $from_id_00000000000000000000000000000016
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 1909581841
: int64 6
: string
| to_obj_id_00000000000000000000000000000017
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 1909581841
: int64 7
: string
| to_id_00000000000000000000000000000018
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 1909581841
: int64 8
: string
| $to_id_00000000000000000000000000000019
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| quoted_view
: int64 1941581955
: int64 1
: string
| x
: string
| varchar
: bool false
: null
: null
: int64 3
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    CASE c.graph_type
| 			WHEN 1 THEN (SELECT CASE WHEN g.is_edge = 1 THEN N'$edge_id' ELSE N'$node_id' END FROM sys.tables g WHERE g.object_id = c.object_id)
| 			WHEN 3 THEN N'$from_id'
| 			WHEN 4 THEN NULL
| 			WHEN 6 THEN N'$to_id'
| 			WHEN 7 THEN NULL
| 			ELSE c.name END AS column_name,
| 	    ic.is_descending_key,
| 	    i.is_primary_key,
| 	    i.is_unique_constraint,
| 	    i.type_desc,
| 	    CAST(p.[value] AS nvarchar(4000)) AS comment
| 	FROM
| 	    sys.indexes i
| 	        LEFT JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	        LEFT JOIN sys.columns c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
| 	        LEFT JOIN sys.objects co ON co.parent_object_id = i.object_id AND co.name = i.name LEFT JOIN sys.objects o ON o.object_id = i.object_id
| 	        LEFT JOIN sys.table_types tt ON tt.type_table_object_id = i.object_id
| 	        LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	        LEFT JOIN sys.extended_properties p ON p.major_id = co.object_id AND p.class = 1 AND p.name = 'MS_Description'
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'dump')
| 	ORDER BY s.name ASC, o.name ASC, i.name ASC, ic.key_ordinal ASC
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "column_name" "NVARCHAR"
< column "is_descending_key" "BIT"
< column "is_primary_key" "BIT"
< column "is_unique_constraint" "BIT"
< column "type_desc" "NVARCHAR"
< column "comment" "NVARCHAR"
< row
: string
| dump
: string
| audits
: string
| PK_audits
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| children
: string
| PK_children
: string
| id
: bool false
: bool true
: bool false
: string
| NONCLUSTERED
: null
< row
: string
| dump
: string
| contacts
: string
| PK_contacts
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| documents
: string
| PK__document__standin20
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| graph_a_people
: string
| PK_graph_a_people
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| graph_b_knows
: string
| UQ_knows
: string
| $edge_id
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| dump
: string
| parents
: string
| PK_parents
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: string
| parent key
< row
: string
| dump
: string
| parents
: string
| UQ_parents_name
: string
| name
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: string
| unique name
< row
: string
| dump
: string
| partitioned_keys
: string
| PK_partitioned_keys
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| PK_partitioned_keys
: string
| at
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| UQ_partitioned_keys
: string
| tenant
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| dump
: string
| stated
: string
| PK_stated
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| stated_columns
: string
| PK_stated_columns
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| TT_distinct_ids_656C112C
: string
| PK__TT_disti__standin21
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: string
| PK__TT_lines__standin22
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: string
| UQ__TT_lines__standin23
: string
| label
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: string
| UQ__TT_lines__standin23
: string
| qty
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
> query
|
| 	SELECT 
| 		ep.major_id AS object_id,
| 		ep.minor_id AS index_id,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM sys.extended_properties ep
| 	WHERE ep.class = 7 AND ep.name = 'MS_Description' AND ep.minor_id > 0
< result
< column "object_id" "INT"
< column "index_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 1013578649
: int64 3
: string
| by status
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 		o.name AS table_name,
| 		i.object_id,
| 		i.index_id,
| 		i.name,
| 		i.type_desc,
| 		i.is_unique,
| 		i.filter_definition,
| 		-- A secondary index on a selective one is for one of its paths.
| 		COALESCE(xi.secondary_type_desc, '(' + xp.name COLLATE DATABASE_DEFAULT + ')') AS secondary_type_desc,
| 		pi.name AS using_index_name,
| 		CASE col.graph_type
| 			WHEN 1 THEN (SELECT CASE WHEN g.is_edge = 1 THEN N'$edge_id' ELSE N'$node_id' END FROM sys.tables g WHERE g.object_id = col.object_id)
| 			WHEN 3 THEN N'$from_id'
| 			WHEN 4 THEN NULL
| 			WHEN 6 THEN N'$to_id'
| 			WHEN 7 THEN NULL
| 			ELSE col.name END AS column_name,
| 		ic.key_ordinal,
| 		ic.is_included_column,
| 		ic.is_descending_key
| 	FROM sys.indexes i
| 	INNER JOIN sys.all_objects o ON o.object_id = i.object_id
| 	-- A table type's object is in sys and its type in a schema. Naming the schema
| 	-- with COALESCE over an outer join takes the server's optimizer from
| 	-- milliseconds to 20 seconds in a database of 300 schemas.
| 	INNER JOIN (
| 		SELECT object_id, schema_id FROM sys.all_objects WHERE type <> 'TT'
| 		UNION ALL
| 		SELECT type_table_object_id, schema_id FROM sys.table_types
| 	) os ON os.object_id = i.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = os.schema_id
| 	LEFT JOIN sys.xml_indexes xi ON xi.object_id = i.object_id AND xi.index_id = i.index_id
| 	LEFT JOIN sys.indexes pi ON pi.object_id = xi.object_id AND pi.index_id = xi.using_xml_index_id
| 	LEFT JOIN sys.selective_xml_index_paths xp ON xp.object_id = xi.object_id AND xp.index_id = xi.using_xml_index_id AND xp.path_id = xi.path_id
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'dump') AND o.type IN ('U', 'S', 'V', 'TT')
| 	ORDER BY s.name, o.name, i.index_id, ic.key_ordinal, ic.index_column_id
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "object_id" "INT"
< column "index_id" "INT"
< column "name" "NVARCHAR"
< column "type_desc" "NVARCHAR"
< column "is_unique" "BIT"
< column "filter_definition" "NVARCHAR"
< column "secondary_type_desc" "NVARCHAR"
< column "using_index_name" "NVARCHAR"
< column "column_name" "NVARCHAR"
< column "key_ordinal" "TINYINT"
< column "is_included_column" "BIT"
< column "is_descending_key" "BIT"
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 3
: string
| IX_children_status
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 1
: bool false
: bool true
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 3
: string
| IX_children_status
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool false
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 4
: string
| UX_children_note
: string
| NONCLUSTERED
: bool true
: string
| ([note] IS NOT NULL)
: null
: null
: string
| note
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 5
: string
| IX_children_status_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 5
: string
| IX_children_status_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 6
: string
| IX_children_open
: string
| NONCLUSTERED
: bool false
: string
| ([parent_id]>(0) AND [note] IS NOT NULL)
: null
: null
: string
| status
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| children
: int64 1013578649
: int64 6
: string
| IX_children_open
: string
| NONCLUSTERED
: bool false
: string
| ([parent_id]>(0) AND [note] IS NOT NULL)
: null
: null
: string
| parent_id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| documents
: int64 1285579618
: int64 256000
: string
| SXI_documents
: string
| XML
: bool false
: null
: null
: null
: string
| body
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| documents
: int64 1285579618
: int64 256001
: string
| SXI_documents_text
: string
| XML
: bool false
: null
: string
| (text)
: string
| SXI_documents
: string
| body
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 1189579276
: int64 1
: string
| IX_events_id
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| tenant
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 1189579276
: int64 1
: string
| IX_events_id
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 1189579276
: int64 2
: string
| IX_events_aligned
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| tenant
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 1189579276
: int64 2
: string
| IX_events_aligned
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| payload
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 1189579276
: int64 3
: string
| IX_events_primary
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| payload
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| graph_a_people
: int64 1829581556
: int64 2
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000024
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| $node_id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| graph_a_people
: int64 1829581556
: int64 3
: string
| IX_people_node
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| $node_id
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| graph_a_people
: int64 1829581556
: int64 3
: string
| IX_people_node
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 2
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: null
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 2
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| $to_id
: int64 2
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 2
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: null
: int64 3
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 2
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| $from_id
: int64 4
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 1861581670
: int64 2
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| since
: int64 5
: bool false
: bool false
< row
: string
| dump
: string
| graph_c_likes
: int64 1909581841
: int64 2
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000025
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| $edge_id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_keys
: int64 1205579333
: int64 3
: string
| IX_partitioned_keys
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| tenant
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_keys
: int64 1205579333
: int64 3
: string
| IX_partitioned_keys
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_store
: int64 1269579561
: int64 1
: string
| CCI_partitioned_store
: string
| CLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| id
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| partitioned_store
: int64 1269579561
: int64 1
: string
| CCI_partitioned_store
: string
| CLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| at
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| partitioned_view
: int64 1253579504
: int64 1
: string
| IX_partitioned_view
: string
| CLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_view
: int64 1253579504
: int64 1
: string
| IX_partitioned_view
: string
| CLUSTERED
: bool true
: null
: null
: null
: string
| tenant
: int64 2
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_view
: int64 1253579504
: int64 2
: string
| IX_partitioned_view_tenant
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| tenant
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 2
: string
| IX_stated_options
: string
| NONCLUSTERED
: bool true
: string
| ([single] IS NOT NULL)
: null
: null
: string
| ratio
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 2
: string
| IX_stated_options
: string
| NONCLUSTERED
: bool true
: string
| ([single] IS NOT NULL)
: null
: null
: string
| single
: int64 1
: bool false
: bool true
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 3
: string
| IX_stated_disabled
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| ratio
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 256000
: string
| XML_stated
: string
| XML
: bool false
: null
: null
: null
: string
| body
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| stated
: int64 1733581214
: int64 256001
: string
| XML_stated_path
: string
| XML
: bool false
: null
: string
| PATH
: string
| XML_stated
: string
| body
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| stated_columns
: int64 1797581442
: int64 2
: string
| IX_stated_columns_n
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| n
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| stated_columns
: int64 1797581442
: int64 3
: string
| NCCI_stated_columns
: string
| NONCLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| n
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| TT_distinct_ids_656C112C
: int64 1701581100
: int64 2
: string
| ix_n
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| n
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| TT_lines_571DF1D5
: int64 1461580245
: int64 2
: string
| IX_lines_phone
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| phone
: int64 1
: bool false
: bool true
> query
|
| 	SELECT 
| 		ep.major_id AS object_id,
| 		ep.minor_id AS index_id,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM sys.extended_properties ep
| 	WHERE ep.class = 7 AND ep.name = 'MS_Description' AND ep.minor_id > 0
| 		AND ep.major_id IN (SELECT object_id FROM sys.spatial_indexes)
< result
< column "object_id" "INT"
< column "index_id" "INT"
< column "comment" "NVARCHAR"
> query
|
| 	SELECT
| 		object_id,
| 		index_id,
| 		COALESCE(bounding_box_xmin, 0),
| 		COALESCE(bounding_box_ymin, 0),
| 		COALESCE(bounding_box_xmax, 0),
| 		COALESCE(bounding_box_ymax, 0),
| 		COALESCE(level_1_grid_desc, ''),
| 		COALESCE(level_2_grid_desc, ''),
| 		COALESCE(level_3_grid_desc, ''),
| 		COALESCE(level_4_grid_desc, ''),
| 		COALESCE(cells_per_object, 0)
| 	FROM sys.spatial_index_tessellations
< result
< column "object_id" "INT"
< column "index_id" "INT"
< column "" "FLOAT"
< column "" "FLOAT"
< column "" "FLOAT"
< column "" "FLOAT"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "INT"
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 		o.name AS table_name,
| 		si.object_id,
| 		si.index_id,
| 		i.name AS index_name,
| 		ic.key_ordinal,
| 		col.name AS column_name,
| 		si.spatial_index_type,
| 		si.spatial_index_type_desc,
| 		si.tessellation_scheme,
| 		col.system_type_id,
| 		i.filter_definition,
| 		i.fill_factor,
| 		CASE WHEN i.is_padded = 1 THEN 1 ELSE 0 END AS is_padded,
| 		CASE WHEN i.allow_row_locks = 1 THEN 1 ELSE 0 END AS allow_row_locks,
| 		CASE WHEN i.allow_page_locks = 1 THEN 1 ELSE 0 END AS allow_page_locks
| 	FROM sys.spatial_indexes si
| 	INNER JOIN sys.indexes i ON si.object_id = i.object_id AND si.index_id = i.index_id
| 	INNER JOIN sys.objects o ON i.object_id = o.object_id
| 	INNER JOIN sys.schemas s ON o.schema_id = s.schema_id
| 	INNER JOIN sys.index_columns ic ON i.object_id = ic.object_id AND i.index_id = ic.index_id
| 	INNER JOIN sys.columns col ON ic.object_id = col.object_id AND ic.column_id = col.column_id
| 	WHERE s.name IN (N'dbo',N'dump') AND o.type IN ('U', 'S', 'V')
| 	ORDER BY s.name, o.name, i.name, ic.key_ordinal
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "object_id" "INT"
< column "index_id" "INT"
< column "index_name" "NVARCHAR"
< column "key_ordinal" "TINYINT"
< column "column_name" "NVARCHAR"
< column "spatial_index_type" "INT"
< column "spatial_index_type_desc" "NVARCHAR"
< column "tessellation_scheme" "NVARCHAR"
< column "system_type_id" "TINYINT"
< column "filter_definition" "NVARCHAR"
< column "fill_factor" "TINYINT"
< column "is_padded" "INT"
< column "allow_row_locks" "INT"
< column "allow_page_locks" "INT"
> query
|
| 		SELECT s.name, o.name, ISNULL(i.name, ''), MIN(p.data_compression_desc), MAX(p.data_compression_desc)
| 		FROM sys.partitions p
| 		INNER JOIN sys.indexes i ON i.object_id = p.object_id AND i.index_id = p.index_id
| 		INNER JOIN sys.objects o ON o.object_id = p.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		WHERE s.name IN (N'dbo',N'dump') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| dump
: string
| audits
: string
| PK_audits
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| PK_children
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| IX_children_status
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| UX_children_note
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| IX_children_status_note
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| IX_children_open
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| contacts
: string
| PK_contacts
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| documents
: string
| PK__document__standin20
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| events
: string
| IX_events_id
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| events
: string
| IX_events_aligned
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| events
: string
| IX_events_primary
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_a_people
: string
| PK_graph_a_people
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_a_people
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000024
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_a_people
: string
| IX_people_node
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_b_knows
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_b_knows
: string
| IX_knows
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_b_knows
: string
| UQ_knows
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_c_likes
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_c_likes
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000025
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| new_table
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| parents
: string
| PK_parents
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| parents
: string
| UQ_parents_name
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_keys
: string
| PK_partitioned_keys
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_keys
: string
| UQ_partitioned_keys
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_keys
: string
| IX_partitioned_keys
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_store
: string
| CCI_partitioned_store
: string
| COLUMNSTORE
: string
| COLUMNSTORE
< row
: string
| dump
: string
| partitioned_view
: string
| IX_partitioned_view
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_view
: string
| IX_partitioned_view_tenant
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| stated
: string
| PK_stated
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| stated
: string
| IX_stated_options
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| stated_columns
: string
| PK_stated_columns
: string
| NONE
: string
| NONE
> query
|
| 		SELECT s.name, o.name, i.name, i.type_desc, i.is_disabled, i.fill_factor, i.is_padded, i.ignore_dup_key,
| 			ISNULL(st.no_recompute, 0), i.allow_row_locks, i.allow_page_locks, i.optimize_for_sequential_key, i.compression_delay
| 		FROM sys.indexes i
| 		INNER JOIN sys.objects o ON o.object_id = i.object_id
| 		INNER JOIN (
| 			SELECT object_id, schema_id FROM sys.objects WHERE type IN ('U', 'V')
| 			UNION ALL
| 			SELECT type_table_object_id, schema_id FROM sys.table_types
| 		) os ON os.object_id = i.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = os.schema_id
| 		LEFT JOIN sys.stats st ON st.object_id = i.object_id AND st.stats_id = i.index_id
| 		WHERE i.index_id > 0 AND s.name IN (N'dbo',N'dump')
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "type_desc" "NVARCHAR"
< column "is_disabled" "BIT"
< column "fill_factor" "TINYINT"
< column "is_padded" "BIT"
< column "ignore_dup_key" "BIT"
< column "" "BIT"
< column "allow_row_locks" "BIT"
< column "allow_page_locks" "BIT"
< column "optimize_for_sequential_key" "BIT"
< column "compression_delay" "INT"
< row
: string
| dump
: string
| parents
: string
| PK_parents
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| parents
: string
| UQ_parents_name
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| children
: string
| PK_children
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| children
: string
| IX_children_status
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| children
: string
| UX_children_note
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| children
: string
| IX_children_status_note
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| children
: string
| IX_children_open
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| audits
: string
| PK_audits
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| events
: string
| IX_events_id
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| events
: string
| IX_events_aligned
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| events
: string
| IX_events_primary
: string
| NONCLUSTERED
: bool false
: int64 80
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| PK_partitioned_keys
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| UQ_partitioned_keys
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| IX_partitioned_keys
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_view
: string
| IX_partitioned_view
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_view
: string
| IX_partitioned_view_tenant
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_store
: string
| CCI_partitioned_store
: string
| CLUSTERED COLUMNSTORE
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool false
: bool false
: bool false
: int64 0
< row
: string
| dump
: string
| documents
: string
| PK__document__standin20
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: string
| XML
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| documents
: string
| SXI_documents_text
: string
| XML
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| contacts
: string
| PK_contacts
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated
: string
| PK_stated
: string
| CLUSTERED
: bool false
: int64 70
: bool true
: bool true
: bool false
: bool false
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated
: string
| IX_stated_options
: string
| NONCLUSTERED
: bool false
: int64 50
: bool false
: bool false
: bool true
: bool true
: bool false
: bool true
: null
< row
: string
| dump
: string
| stated
: string
| IX_stated_disabled
: string
| NONCLUSTERED
: bool true
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated
: string
| XML_stated
: string
| XML
: bool false
: int64 60
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated
: string
| XML_stated_path
: string
| XML
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool false
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: string
| PK_stated_columns
: string
| CLUSTERED
: bool true
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: string
| IX_stated_columns_n
: string
| NONCLUSTERED
: bool true
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: string
| NCCI_stated_columns
: string
| NONCLUSTERED COLUMNSTORE
: bool true
: int64 0
: bool false
: bool false
: bool false
: bool false
: bool false
: bool false
: int64 10
< row
: string
| dump
: string
| graph_a_people
: string
| PK_graph_a_people
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000024
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: string
| IX_people_node
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: string
| UQ_knows
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000025
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: string
| PK__TT_lines__standin22
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: string
| IX_lines_phone
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_lines_571DF1D5
: string
| UQ__TT_lines__standin23
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_distinct_ids_656C112C
: string
| PK__TT_disti__standin21
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool true
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_distinct_ids_656C112C
: string
| ix_n
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
> query
|
| 		SELECT s.name, o.name, i.name, x.is_path, x.text, x.type_name, x.max_length, x.precision, x.scale, x.is_singleton
| 		FROM (
| 			SELECT object_id, index_id, 0 AS is_path, CASE WHEN is_default_uri = 1 THEN 0 ELSE 1 END AS position, prefix COLLATE DATABASE_DEFAULT AS name,
| 				CASE WHEN is_default_uri = 1 THEN 'DEFAULT ' ELSE '' END + '''' + REPLACE(uri COLLATE DATABASE_DEFAULT, '''', '''''') + '''' + ISNULL(' AS ' + QUOTENAME(prefix), '') AS text,
| 				NULL AS type_name, NULL AS max_length, NULL AS precision, NULL AS scale, 0 AS is_singleton
| 			FROM sys.selective_xml_index_namespaces
| 			UNION ALL
| 			SELECT p.object_id, p.index_id, 1, p.path_id, p.name COLLATE DATABASE_DEFAULT,
| 				QUOTENAME(p.name) + ' = ''' + REPLACE(p.path COLLATE DATABASE_DEFAULT, '''', '''''') + '''' + CASE
| 					WHEN p.path_type_desc = 'SQL' THEN ' AS SQL '
| 					WHEN p.is_node = 1 THEN ' AS XQUERY ''node()'''
| 					WHEN p.is_singleton = 1 OR q.type <> '' OR q.length <> '' THEN ' AS XQUERY' + q.type + q.length
| 					ELSE ''
| 				END,
| 				t.name, p.max_length, p.precision, p.scale, p.is_singleton
| 			FROM sys.selective_xml_index_paths p
| 			LEFT JOIN sys.types t ON t.user_type_id = p.user_type_id
| 			CROSS APPLY (SELECT
| 				CASE WHEN p.is_xquery_type_inferred = 0 THEN ISNULL(' ''' + p.xquery_type_description COLLATE DATABASE_DEFAULT + '''', '') ELSE '' END AS type,
| 				CASE WHEN p.is_xquery_max_length_inferred = 0 AND p.xquery_max_length > 0 THEN ' MAXLENGTH(' + CONVERT(nvarchar(10), p.xquery_max_length) + ')' ELSE '' END AS length
| 			) q
| 		) x
| 		INNER JOIN sys.indexes i ON i.object_id = x.object_id AND i.index_id = x.index_id
| 		INNER JOIN sys.objects o ON o.object_id = i.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		WHERE s.name IN (N'dbo',N'dump')
| 		ORDER BY s.name, o.name, i.index_id, x.is_path, x.position, x.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "is_path" "INT"
< column "text" "NVARCHAR"
< column "type_name" "NVARCHAR"
< column "max_length" "SMALLINT"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "is_singleton" "INT"
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 0
: string
| DEFAULT 'urn:d'
: null
: null
: null
: null
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 0
: string
| 'urn:a''q' AS [ns]
: null
: null
: null
: null
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [text] = '/a/b' AS XQUERY 'xs:string' MAXLENGTH(20)
: null
: null
: null
: null
: int64 1
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [number] = '/a/c' AS XQUERY 'xs:double'
: null
: null
: null
: null
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [node] = '/a/d' AS XQUERY 'node()'
: null
: null
: null
: null
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [sql] = '/a/ns:e' AS SQL 
: string
| nvarchar
: int64 60
: int64 0
: int64 0
: int64 1
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [amount] = '/a/f' AS SQL 
: string
| decimal
: int64 9
: int64 10
: int64 2
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [plain path] = '/a/@g'
: null
: null
: null
: null
: int64 0
> query
|
| 		SELECT f.name, f.boundary_value_on_right, t.name, p.max_length, p.precision, p.scale, p.collation_name,
| 			CASE
| 				WHEN v.boundary_id IS NULL THEN NULL
| 				WHEN v.value IS NULL THEN 'NULL'
| 				WHEN b.type IN ('binary', 'varbinary') THEN CONVERT(nvarchar(max), CONVERT(varbinary(8000), v.value), 1)
| 				WHEN b.type IN ('float', 'real') THEN CONVERT(nvarchar(max), v.value, 3)
| 				WHEN b.type IN ('money', 'smallmoney') THEN CONVERT(nvarchar(max), v.value, 2)
| 				WHEN b.type IN ('bigint', 'int', 'smallint', 'tinyint', 'bit', 'decimal', 'numeric') THEN CONVERT(nvarchar(max), v.value)
| 				ELSE 'N''' + REPLACE(CONVERT(nvarchar(max), v.value, 126), '''', '''''') + ''''
| 			END
| 		FROM sys.partition_functions f
| 		INNER JOIN sys.partition_parameters p ON p.function_id = f.function_id
| 		INNER JOIN sys.types t ON t.user_type_id = p.user_type_id
| 		LEFT JOIN sys.partition_range_values v ON v.function_id = f.function_id
| 		OUTER APPLY (SELECT CONVERT(nvarchar(128), SQL_VARIANT_PROPERTY(v.value, 'BaseType')) AS type) b
| 		WHERE f.is_system = 0
| 		ORDER BY f.name, v.boundary_id
< result
< column "name" "NVARCHAR"
< column "boundary_value_on_right" "BIT"
< column "name" "NVARCHAR"
< column "max_length" "SMALLINT"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "collation_name" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| dump_pf
: bool true
: string
| int
: int64 4
: int64 10
: int64 0
: null
: string
| 100
< row
: string
| dump_pf
: bool true
: string
| int
: int64 4
: int64 10
: int64 0
: null
: string
| 200
< row
: string
| dump_pf_binary
: bool true
: string
| binary
: int64 4
: int64 0
: int64 0
: null
: string
| 0x01020000
< row
: string
| dump_pf_collated
: bool true
: string
| varchar
: int64 20
: int64 0
: int64 0
: string
| Latin1_General_BIN2
: string
| N'a'
< row
: string
| dump_pf_date
: bool true
: string
| date
: int64 3
: int64 10
: int64 0
: null
: string
| N'2020-01-02'
< row
: string
| dump_pf_decimal
: bool true
: string
| decimal
: int64 13
: int64 20
: int64 5
: null
: string
| -1234567.89123
< row
: string
| dump_pf_empty
: bool false
: string
| int
: int64 4
: int64 10
: int64 0
: null
: null
< row
: string
| dump_pf_float
: bool true
: string
| float
: int64 8
: int64 53
: int64 0
: null
: string
| 1.0000000000000001e-001
< row
: string
| dump_pf_float
: bool true
: string
| float
: int64 8
: int64 53
: int64 0
: null
: string
| 1.0000000000000001e+300
< row
: string
| dump_pf_guid
: bool true
: string
| uniqueidentifier
: int64 16
: int64 0
: int64 0
: null
: string
| N'6F9619FF-8B86-D011-B42D-00C04FC964FF'
< row
: string
| dump_pf_money
: bool true
: string
| money
: int64 8
: int64 19
: int64 4
: null
: string
| 1234567.8912
< row
: string
| dump_pf_null
: bool false
: string
| datetime
: int64 8
: int64 23
: int64 3
: null
: string
| NULL
< row
: string
| dump_pf_null
: bool false
: string
| datetime
: int64 8
: int64 23
: int64 3
: null
: string
| N'2020-01-02T03:04:05.007'
< row
: string
| dump_pf_offset
: bool true
: string
| datetimeoffset
: int64 10
: int64 34
: int64 7
: null
: string
| N'2020-01-02T03:04:05.1234567+08:00'
< row
: string
| dump_pf_text
: bool true
: string
| nvarchar
: int64 40
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: string
| N'a''b'
< row
: string
| dump_pf_text
: bool true
: string
| nvarchar
: int64 40
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: string
| N'é'
> query
|
| 		SELECT s.name, f.name
| 		FROM sys.partition_schemes s
| 		INNER JOIN sys.partition_functions f ON f.function_id = s.function_id
| 		WHERE s.is_system = 0
| 		ORDER BY s.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: string
| dump_ps
: string
| dump_pf
< row
: string
| dump_ps_date
: string
| dump_pf_date
> query
|
| 		SELECT s.name, o.name, CONVERT(bit, CASE WHEN o.type = 'V' THEN 1 ELSE 0 END), i.index_id, ISNULL(i.name, ''), ps.name, c.name
| 		FROM sys.indexes i
| 		INNER JOIN sys.objects o ON o.object_id = i.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		LEFT JOIN sys.partition_schemes ps ON ps.data_space_id = i.data_space_id
| 		LEFT JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id AND ic.partition_ordinal = 1
| 		LEFT JOIN sys.columns c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
| 		-- Heaps and rowstore and columnstore indexes: no other index states it.
| 		WHERE s.name IN (N'dbo',N'dump') AND o.type IN ('U', 'V') AND i.type IN (0, 1, 2, 5, 6)
| 			AND EXISTS (SELECT 1 FROM sys.indexes pi INNER JOIN sys.partition_schemes pps ON pps.data_space_id = pi.data_space_id WHERE pi.object_id = i.object_id)
| 		ORDER BY s.name, o.name, i.index_id
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "BIT"
< column "index_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: string
| dump
: string
| events
: bool false
: int64 1
: string
| IX_events_id
: string
| dump_ps
: string
| tenant
< row
: string
| dump
: string
| events
: bool false
: int64 2
: string
| IX_events_aligned
: string
| dump_ps
: string
| tenant
< row
: string
| dump
: string
| events
: bool false
: int64 3
: string
| IX_events_primary
: null
: null
< row
: string
| dump
: string
| partitioned_keys
: bool false
: int64 1
: string
| PK_partitioned_keys
: null
: null
< row
: string
| dump
: string
| partitioned_keys
: bool false
: int64 2
: string
| UQ_partitioned_keys
: null
: null
< row
: string
| dump
: string
| partitioned_keys
: bool false
: int64 3
: string
| IX_partitioned_keys
: string
| dump_ps
: string
| tenant
< row
: string
| dump
: string
| partitioned_store
: bool false
: int64 1
: string
| CCI_partitioned_store
: string
| dump_ps_date
: string
| at
< row
: string
| dump
: string
| partitioned_view
: bool true
: int64 1
: string
| IX_partitioned_view
: string
| dump_ps
: string
| tenant
< row
: string
| dump
: string
| partitioned_view
: bool true
: int64 2
: string
| IX_partitioned_view_tenant
: string
| dump_ps
: string
| tenant
> query
|
| 	SELECT 
| 		p.major_id AS object_id,
| 		CAST(p.[value] AS nvarchar(4000)) AS comment
| 	FROM sys.extended_properties p
| 	WHERE p.minor_id = 0 AND p.name = 'MS_Description'
| 		AND p.major_id IN (SELECT object_id FROM sys.check_constraints)
< result
< column "object_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 997578592
: string
| no debt
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'dump') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 901578250
: string
| dump
: string
| parents
< row
: int64 1013578649
: string
| dump
: string
| children
< row
: int64 1061578820
: string
| dump
: string
| audits
< row
: int64 1189579276
: string
| dump
: string
| events
< row
: int64 1205579333
: string
| dump
: string
| partitioned_keys
< row
: int64 1269579561
: string
| dump
: string
| partitioned_store
< row
: int64 1285579618
: string
| dump
: string
| documents
< row
: int64 1461580245
: string
| dump
: string
| TT_lines_571DF1D5
< row
: int64 1541580530
: string
| dump
: string
| contacts
< row
: int64 1605580758
: string
| dump
: string
| new_table
< row
: int64 1701581100
: string
| dump
: string
| TT_distinct_ids_656C112C
< row
: int64 1733581214
: string
| dump
: string
| stated
< row
: int64 1797581442
: string
| dump
: string
| stated_columns
< row
: int64 1829581556
: string
| dump
: string
| graph_a_people
< row
: int64 1861581670
: string
| dump
: string
| graph_b_knows
< row
: int64 1909581841
: string
| dump
: string
| graph_c_likes
> query
|
| 	SELECT
| 		ch.parent_object_id,
| 		ch.name,
| 		ch.object_id,
| 		ch.definition,
| 		ch.is_disabled,
| 		ch.is_not_trusted,
| 		ch.is_not_for_replication
| 	FROM sys.check_constraints ch
| 	ORDER BY ch.parent_object_id, ch.name
< result
< column "parent_object_id" "INT"
< column "name" "NVARCHAR"
< column "object_id" "INT"
< column "definition" "NVARCHAR"
< column "is_disabled" "BIT"
< column "is_not_trusted" "BIT"
< column "is_not_for_replication" "BIT"
< row
: int64 901578250
: string
| CK_parents_balance
: int64 997578592
: string
| ([balance]>=(0))
: bool false
: bool false
: bool false
< row
: int64 1061578820
: string
| CK_audits_child
: int64 1157579162
: string
| ([child_id]>(0))
: bool true
: bool true
: bool false
< row
: int64 1061578820
: string
| CK_audits_nfr
: int64 1093578934
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 1061578820
: string
| CK_audits_parent
: int64 1125579048
: string
| ([parent_id]>(0))
: bool false
: bool true
: bool false
< row
: int64 1461580245
: string
| CK__TT_lines_57__qty__standin26
: int64 1525580473
: string
| ([qty]>=(0))
: bool false
: bool false
: bool false
> query
|
| 	SELECT 
| 		p.major_id AS object_id,
| 		CAST(p.[value] AS nvarchar(4000)) AS comment
| 	FROM sys.extended_properties p
| 	WHERE p.minor_id = 0 AND p.name = 'MS_Description'
| 		AND p.major_id IN (SELECT object_id FROM sys.foreign_keys)
< result
< column "object_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 1045578763
: string
| owned by a parent
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 		o.name AS table_name,
| 		fk.object_id,
| 		fk.name,
| 		OBJECT_SCHEMA_NAME(fk.referenced_object_id) AS referenced_schema,
| 		OBJECT_NAME(fk.referenced_object_id) AS referenced_table,
| 		fk.delete_referential_action,
| 		fk.update_referential_action,
| 		fk.is_disabled,
| 		fk.is_not_trusted,
| 		fk.is_not_for_replication,
| 		pc.name AS parent_column,
| 		rc.name AS referenced_column
| 	FROM sys.foreign_keys fk
| 	INNER JOIN sys.foreign_key_columns fkc ON fkc.constraint_object_id = fk.object_id
| 	INNER JOIN sys.objects o ON o.object_id = fk.parent_object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 	INNER JOIN sys.all_columns pc ON pc.object_id = fkc.parent_object_id AND pc.column_id = fkc.parent_column_id
| 	INNER JOIN sys.all_columns rc ON rc.object_id = fkc.referenced_object_id AND rc.column_id = fkc.referenced_column_id
| 	WHERE s.name in (N'dbo',N'dump')
| 	ORDER BY s.name ASC, o.object_id ASC, fk.object_id ASC, fkc.constraint_column_id ASC
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "object_id" "INT"
< column "name" "NVARCHAR"
< column "referenced_schema" "NVARCHAR"
< column "referenced_table" "NVARCHAR"
< column "delete_referential_action" "TINYINT"
< column "update_referential_action" "TINYINT"
< column "is_disabled" "BIT"
< column "is_not_trusted" "BIT"
< column "is_not_for_replication" "BIT"
< column "parent_column" "NVARCHAR"
< column "referenced_column" "NVARCHAR"
< row
: string
| dump
: string
| children
: int64 1045578763
: string
| FK_children_parents
: string
| dump
: string
| parents
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| parent_id
: string
| id
< row
: string
| dump
: string
| audits
: int64 1141579105
: string
| FK_audits_parents
: string
| dump
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| parent_id
: string
| id
< row
: string
| dump
: string
| audits
: int64 1173579219
: string
| FK_audits_children
: string
| dump
: string
| children
: int64 0
: int64 0
: bool true
: bool true
: bool true
: string
| child_id
: string
| id
> query
|
| 		SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 		FROM sys.all_objects o
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		WHERE o.type = 'U'
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 -463397375
: string
| sys
: string
| trace_xe_action_map
< row
: int64 -319884821
: string
| sys
: string
| trace_xe_event_map
< row
: int64 901578250
: string
| dump
: string
| parents
< row
: int64 1013578649
: string
| dump
: string
| children
< row
: int64 1061578820
: string
| dump
: string
| audits
< row
: int64 1189579276
: string
| dump
: string
| events
< row
: int64 1205579333
: string
| dump
: string
| partitioned_keys
< row
: int64 1269579561
: string
| dump
: string
| partitioned_store
< row
: int64 1285579618
: string
| dump
: string
| documents
< row
: int64 1541580530
: string
| dump
: string
| contacts
< row
: int64 1605580758
: string
| dump
: string
| new_table
< row
: int64 1733581214
: string
| dump
: string
| stated
< row
: int64 1797581442
: string
| dump
: string
| stated_columns
< row
: int64 1829581556
: string
| dump
: string
| graph_a_people
< row
: int64 1861581670
: string
| dump
: string
| graph_b_knows
< row
: int64 1909581841
: string
| dump
: string
| graph_c_likes
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
< row
: int64 901578250
: string
| parent rows
< row
: int64 917578307
: string
| parent key
< row
: int64 933578364
: string
| unique name
< row
: int64 997578592
: string
| no debt
< row
: int64 1045578763
: string
| owned by a parent
< row
: int64 1333579789
: string
| view note
< row
: int64 1365579903
: string
| function note
< row
: int64 1381579960
: string
| procedure note
< row
: int64 1397580017
: string
| insert hook
< row
: int64 1413580074
: string
| sequence note
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'dump')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 901578250
: int64 0
< row
: int64 1013578649
: int64 0
< row
: int64 1061578820
: int64 0
< row
: int64 1189579276
: int64 0
< row
: int64 1205579333
: int64 0
< row
: int64 1269579561
: int64 0
< row
: int64 1285579618
: int64 0
< row
: int64 1541580530
: int64 0
< row
: int64 1605580758
: int64 0
< row
: int64 1733581214
: int64 0
< row
: int64 1797581442
: int64 0
< row
: int64 1829581556
: int64 0
< row
: int64 1861581670
: int64 0
< row
: int64 1909581841
: int64 0
> query
|
| 		SELECT
| 			t.object_id,
| 			COL_NAME(p.object_id, p.start_column_id),
| 			COL_NAME(p.object_id, p.end_column_id),
| 			t.temporal_type,
| 			OBJECT_SCHEMA_NAME(t.history_table_id),
| 			OBJECT_NAME(t.history_table_id),
| 			t.history_retention_period, t.history_retention_period_unit_desc
| 		FROM sys.periods p
| 		INNER JOIN sys.tables t ON t.object_id = p.object_id
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "temporal_type" "TINYINT"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "history_retention_period" "INT"
< column "history_retention_period_unit_desc" "NVARCHAR"
> query
|
| 		SELECT ec.parent_object_id, QUOTENAME(ec.name), ec.is_disabled, ec.is_not_trusted, ec.delete_referential_action_desc,
| 			STUFF((
| 				SELECT ', ' + QUOTENAME(OBJECT_SCHEMA_NAME(c.from_object_id)) + '.' + QUOTENAME(OBJECT_NAME(c.from_object_id))
| 					+ ' TO ' + QUOTENAME(OBJECT_SCHEMA_NAME(c.to_object_id)) + '.' + QUOTENAME(OBJECT_NAME(c.to_object_id))
| 				FROM sys.edge_constraint_clauses c
| 				WHERE c.object_id = ec.object_id
| 				ORDER BY c.clause_number
| 				FOR XML PATH(''), TYPE).value('.', 'nvarchar(max)'), 1, 2, '')
| 		FROM sys.edge_constraints ec
| 		ORDER BY ec.parent_object_id, ec.name
< result
< column "parent_object_id" "INT"
< column "" "NVARCHAR"
< column "is_disabled" "BIT"
< column "is_not_trusted" "BIT"
< column "delete_referential_action_desc" "NVARCHAR"
< column "" "NVARCHAR"
< row
: int64 1861581670
: string
| [EC_knows]
: bool false
: bool false
: string
| CASCADE
: string
| [dump].[graph_a_people] TO [dump].[graph_a_people]
< row
: int64 1909581841
: string
| [EC_likes]
: bool true
: bool true
: string
| NO_ACTION
: string
| [dump].[graph_a_people] TO [dump].[graph_a_people]
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name,
| 			t.lock_escalation_desc,
| 			CASE WHEN t.is_node = 1 THEN 'AS NODE' WHEN t.is_edge = 1 THEN 'AS EDGE' ELSE '' END
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< column "lock_escalation_desc" "NVARCHAR"
< column "" "VARCHAR"
< row
: int64 1061578820
: string
| dump
: string
| audits
: string
| TABLE
: string
|
< row
: int64 1013578649
: string
| dump
: string
| children
: string
| TABLE
: string
|
< row
: int64 1541580530
: string
| dump
: string
| contacts
: string
| TABLE
: string
|
< row
: int64 1285579618
: string
| dump
: string
| documents
: string
| TABLE
: string
|
< row
: int64 1189579276
: string
| dump
: string
| events
: string
| TABLE
: string
|
< row
: int64 1829581556
: string
| dump
: string
| graph_a_people
: string
| TABLE
: string
| AS NODE
< row
: int64 1861581670
: string
| dump
: string
| graph_b_knows
: string
| TABLE
: string
| AS EDGE
< row
: int64 1909581841
: string
| dump
: string
| graph_c_likes
: string
| TABLE
: string
| AS EDGE
< row
: int64 1605580758
: string
| dump
: string
| new_table
: string
| TABLE
: string
|
< row
: int64 901578250
: string
| dump
: string
| parents
: string
| TABLE
: string
|
< row
: int64 1205579333
: string
| dump
: string
| partitioned_keys
: string
| TABLE
: string
|
< row
: int64 1269579561
: string
| dump
: string
| partitioned_store
: string
| TABLE
: string
|
< row
: int64 1733581214
: string
| dump
: string
| stated
: string
| DISABLE
: string
|
< row
: int64 1797581442
: string
| dump
: string
| stated_columns
: string
| TABLE
: string
|
> query
|
| 	SELECT
| 		s.name,
| 		t.name,
| 		t.is_table_type,
| 		TYPE_NAME(t.system_type_id),
| 		t.max_length,
| 		t.precision,
| 		t.scale,
| 		t.is_nullable,
| 		OBJECT_NAME(tt.type_table_object_id)
| 	FROM sys.types t
| 	INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 	LEFT JOIN sys.table_types tt ON tt.user_type_id = t.user_type_id
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'dump')
| 	ORDER BY s.name, t.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "is_table_type" "BIT"
< column "" "NVARCHAR"
< column "max_length" "SMALLINT"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "is_nullable" "BIT"
< column "" "NVARCHAR"
< row
: string
| dump
: string
| distinct_ids
: bool true
: string
| table type
: int64 -1
: int64 0
: int64 0
: bool false
: string
| TT_distinct_ids_656C112C
< row
: string
| dump
: string
| lines
: bool true
: string
| table type
: int64 -1
: int64 0
: int64 0
: bool false
: string
| TT_lines_571DF1D5
< row
: string
| dump
: string
| phone
: bool false
: string
| varchar
: int64 20
: int64 0
: int64 0
: bool false
: null
< row
: string
| dump
: string
| ratio
: bool false
: string
| real
: int64 4
: int64 24
: int64 0
: bool true
: null
< row
: string
| dump
: string
| ticket
: bool false
: string
| int
: int64 4
: int64 10
: int64 0
: bool true
: null
> query
|
| 	SELECT 
| 		ep.major_id AS object_id,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM sys.extended_properties ep
| 	WHERE ep.minor_id = 0 AND ep.class = 1 AND ep.name = 'MS_Description'
| 		AND ep.major_id IN (SELECT object_id FROM sys.views)
< result
< column "object_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 1333579789
: string
| view note
> query
|
| 		SELECT
| 			SCHEMA_NAME(v.schema_id) AS schema_name,
| 			v.name AS view_name,
| 			v.object_id,
| 			m.definition,
| 			m.is_schema_bound,
| 			v.has_opaque_metadata,
| 			v.with_check_option,
| 			m.uses_ansi_nulls,
| 			m.uses_quoted_identifier
| 		FROM sys.views v
| 		INNER JOIN sys.sql_modules m ON v.object_id = m.object_id
| 		ORDER BY schema_name, view_name;
< result
< column "schema_name" "NVARCHAR"
< column "view_name" "NVARCHAR"
< column "object_id" "INT"
< column "definition" "NVARCHAR"
< column "is_schema_bound" "BIT"
< column "has_opaque_metadata" "BIT"
< column "with_check_option" "BIT"
< column "uses_ansi_nulls" "BIT"
< column "uses_quoted_identifier" "BIT"
< row
: string
| dump
: string
| new_view
: int64 1621580815
: string
| CREATE VIEW [dump].[old_view] AS SELECT [id] FROM [dump].[parents]
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dump
: string
| partitioned_view
: int64 1253579504
: string
| CREATE VIEW [dump].[partitioned_view] WITH SCHEMABINDING AS SELECT [id], [tenant] FROM [dump].[partitioned_keys];
: bool true
: bool false
: bool false
: bool true
: bool true
< row
: string
| dump
: string
| quoted_view
: int64 1941581955
: string
| CREATE VIEW [dump].[quoted_view] AS SELECT "a b" AS [x];
: bool false
: bool false
: bool false
: bool false
: bool false
< row
: string
| dump
: string
| v_clauses
: int64 1349579846
: string
| CREATE VIEW [dump].[v_clauses] ([parent id], [as]) WITH SCHEMABINDING, VIEW_METADATA AS
| -- only the named
| SELECT [id], [name] FROM [dump].[parents] WHERE [name] IS NOT NULL WITH CHECK OPTION;
: bool true
: bool true
: bool true
: bool true
: bool true
< row
: string
| dump
: string
| v_parents
: int64 1333579789
: string
| CREATE VIEW [dump].[v_parents] AS
| 	SELECT [id], [name] FROM [dump].[parents];
: bool false
: bool false
: bool false
: bool true
: bool true
> query
|
| 	SELECT
| 		s.name,
| 		seq.name,
| 		CASE WHEN tp.is_user_defined = 1 THEN QUOTENAME(SCHEMA_NAME(tp.schema_id)) + '.' + QUOTENAME(tp.name) ELSE tp.name END,
| 		seq.precision,
| 		seq.scale,
| 		CAST(seq.start_value AS NVARCHAR(MAX)) AS start_value,
| 		CAST(seq.increment AS NVARCHAR(MAX)) AS increment,
| 		CAST(seq.minimum_value AS NVARCHAR(MAX)) AS minimum_value,
| 		CAST(seq.maximum_value AS NVARCHAR(MAX)) AS maximum_value,
| 		seq.is_cycling,
| 		CASE WHEN seq.is_cached = 0 THEN N'NO CACHE' ELSE CAST(seq.cache_size AS NVARCHAR(MAX)) END AS cache_size,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM
| 		sys.sequences seq
| 	INNER JOIN
| 		sys.schemas s ON s.schema_id = seq.schema_id
| 	INNER JOIN
| 		sys.types tp ON tp.user_type_id = seq.user_type_id
| 	LEFT JOIN sys.extended_properties ep ON ep.major_id = seq.object_id 
| 		AND ep.minor_id = 0 
| 		AND ep.class = 1 
| 		AND ep.name = 'MS_Description'
| 	ORDER BY s.name, seq.name;
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "start_value" "NVARCHAR"
< column "increment" "NVARCHAR"
< column "minimum_value" "NVARCHAR"
< column "maximum_value" "NVARCHAR"
< column "is_cycling" "BIT"
< column "cache_size" "NVARCHAR"
< column "comment" "NVARCHAR"
< row
: string
| dump
: string
| decimal_s
: string
| decimal
: int64 38
: int64 0
: string
| 1
: string
| 1
: string
| -99999999999999999999999999999999999999
: string
| 99999999999999999999999999999999999999
: bool false
: null
: null
< row
: string
| dump
: string
| s
: string
| int
: int64 10
: int64 0
: string
| 10
: string
| 5
: string
| 1
: string
| 1000
: bool false
: string
| 20
: string
| sequence note
< row
: string
| dump
: string
| ticket_s
: string
| [dump].[ticket]
: int64 10
: int64 0
: string
| 1
: string
| 1
: string
| -2147483648
: string
| 2147483647
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment,
| 		asm.uses_ansi_nulls,
| 		asm.uses_quoted_identifier
| 	FROM sys.all_objects ao
|         INNER JOIN sys.all_sql_modules asm ON asm.object_id = ao.object_id
| 		LEFT JOIN sys.extended_properties ep ON ep.major_id = ao.object_id 
| 			AND ep.minor_id = 0 
| 			AND ep.class = 1 
| 			AND ep.name = 'MS_Description'
| 	WHERE ao.type IN ('FN', 'IF', 'TF')
| 		AND ao.is_ms_shipped = 0 AND
| 		(
| 			SELECT major_id
| 			FROM sys.extended_properties
| 			WHERE major_id = ao.object_id
| 				AND minor_id = 0
| 				AND class = 1
| 				AND name = 'microsoft_database_tools_support'
| 		) IS NULL
| 	ORDER BY schema_name, func_name;
< result
< column "schema_name" "NVARCHAR"
< column "func_name" "NVARCHAR"
< column "definition" "NVARCHAR"
< column "comment" "NVARCHAR"
< column "uses_ansi_nulls" "BIT"
< column "uses_quoted_identifier" "BIT"
< row
: string
| dump
: string
| fn_name
: string
| CREATE FUNCTION [dump].[fn_name] (@id INT) RETURNS NVARCHAR(100) AS
| BEGIN
| 	RETURN (SELECT [name] FROM [dump].[parents] WHERE [id] = @id);
| END;
: string
| function note
: bool true
: bool true
< row
: string
| dump
: string
| new_function
: string
| /* the old_function VIEW */ CREATE FUNCTION [dump].[old_function] () RETURNS INT AS BEGIN RETURN 1; END;
: null
: bool true
: bool true
< row
: string
| dump
: string
| quoted_function
: string
| CREATE FUNCTION [dump].[quoted_function] () RETURNS VARCHAR(10) AS BEGIN RETURN "it's"; END;
: null
: bool false
: bool false
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment,
| 		asm.uses_ansi_nulls,
| 		asm.uses_quoted_identifier
| 	FROM sys.all_objects ao
|         INNER JOIN sys.all_sql_modules asm ON asm.object_id = ao.object_id
| 		LEFT JOIN sys.extended_properties ep ON ep.major_id = ao.object_id
| 			AND ep.minor_id = 0
| 			AND ep.class = 1
| 			AND ep.name = 'MS_Description'
| 	WHERE ao.type IN ('P', 'RF')
| 		AND ao.is_ms_shipped = 0 AND
| 		(
| 			SELECT major_id
| 			FROM sys.extended_properties
| 			WHERE major_id = ao.object_id
| 				AND minor_id = 0
| 				AND class = 1
| 				AND name = 'microsoft_database_tools_support'
| 		) IS NULL
| 	ORDER BY schema_name, procedure_name;
< result
< column "schema_name" "NVARCHAR"
< column "procedure_name" "NVARCHAR"
< column "definition" "NVARCHAR"
< column "comment" "NVARCHAR"
< column "uses_ansi_nulls" "BIT"
< column "uses_quoted_identifier" "BIT"
< row
: string
| dump
: string
| new_proc
: string
| CREATE PROC [dump].[old_proc] AS SELECT 1;
: null
: bool true
: bool true
< row
: string
| dump
: string
| quoted_procedure
: string
| CREATE PROCEDURE [dump].[quoted_procedure] @x INT AS IF @x = NULL SELECT "a;b" AS [x];
: null
: bool false
: bool false
< row
: string
| dump
: string
| sp_lines
: string
| CREATE PROCEDURE [dump].[sp_lines] @phone [dump].[phone], @lines [dump].[lines] READONLY AS
| SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
: null
: bool true
: bool true
< row
: string
| dump
: string
| sp_parents
: string
| CREATE PROCEDURE [dump].[sp_parents] AS
| BEGIN
| 	SELECT [id], [name] FROM [dump].[parents];
| END;
: string
| procedure note
: bool true
: bool true
> query
|
| 	SELECT 
| 		ep.major_id AS object_id,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM sys.extended_properties ep
| 	WHERE ep.minor_id = 0 AND ep.class = 1 AND ep.name = 'MS_Description'
| 		AND ep.major_id IN (SELECT object_id FROM sys.triggers WHERE is_ms_shipped = 0)
< result
< column "object_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 1397580017
: string
| insert hook
> query
|
| SELECT
|     st.object_id,
|     st.name,
|     STUFF((
|         SELECT ',' + te.type_desc
|         FROM sys.trigger_events AS te
|         WHERE te.object_id = st.object_id
|         FOR XML PATH('')
|     ), 1, 1, '') AS events,
|     CASE WHEN st.is_instead_of_trigger = 1 THEN 'INSTEAD OF' ELSE 'AFTER' END AS timing,
|     ssm.definition AS body,
| so.name AS parentName,
| ss.name AS schemaName,
| so.type AS objectType,
| st.is_disabled,
| ssm.uses_ansi_nulls,
| ssm.uses_quoted_identifier,
| STUFF((
|     SELECT CASE WHEN te.is_first = 1 THEN ',FIRST ' + te.type_desc ELSE '' END + CASE WHEN te.is_last = 1 THEN ',LAST ' + te.type_desc ELSE '' END
|     FROM sys.trigger_events AS te
|     WHERE te.object_id = st.object_id
|     ORDER BY te.type
|     FOR XML PATH('')
| ), 1, 1, '') AS firing_order
| FROM sys.triggers AS st
| JOIN sys.sql_modules AS ssm ON st.object_id = ssm.object_id
| JOIN sys.objects AS so ON st.parent_id = so.object_id
| JOIN sys.schemas AS ss ON so.schema_id = ss.schema_id
| WHERE st.is_ms_shipped = 0 AND st.parent_id <> 0 AND so.type IN ('U', 'V')
| ORDER BY st.name;
|
< result
< column "object_id" "INT"
< column "name" "NVARCHAR"
< column "events" "NVARCHAR"
< column "timing" "VARCHAR"
< column "body" "NVARCHAR"
< column "parentName" "NVARCHAR"
< column "schemaName" "NVARCHAR"
< column "objectType" "CHAR"
< column "is_disabled" "BIT"
< column "uses_ansi_nulls" "BIT"
< column "uses_quoted_identifier" "BIT"
< column "firing_order" "NVARCHAR"
< row
: int64 1685581043
: string
| new view trigger
: string
| INSERT
: string
| INSTEAD OF
: string
| CREATE TRIGGER [dump].[old_view_trigger] ON [dump].[old_view] INSTEAD OF INSERT AS SET NOCOUNT ON;
: string
| new_view
: string
| dump
: string
| V 
: bool false
: bool true
: bool true
: null
< row
: int64 1669580986
: string
| new_trigger
: string
| UPDATE,DELETE
: string
| AFTER
: string
| CREATE TRIGGER [dump].[old_trigger] ON [dump].[old_table] WITH EXECUTE AS OWNER FOR UPDATE, DELETE NOT FOR REPLICATION AS SET NOCOUNT ON;
: string
| new_table
: string
| dump
: string
| U 
: bool false
: bool true
: bool true
: null
< row
: int64 1989582126
: string
| quoted_trigger
: string
| INSERT,UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [dump].[quoted_trigger] ON [dump].[stated] AFTER INSERT, UPDATE AS PRINT "x";
: string
| stated
: string
| dump
: string
| U 
: bool false
: bool false
: bool false
: string
| FIRST UPDATE
< row
: int64 2005582183
: string
| stated_last
: string
| UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [dump].[stated_last] ON [dump].[stated] AFTER UPDATE AS SET NOCOUNT ON;
: string
| stated
: string
| dump
: string
| U 
: bool false
: bool true
: bool true
: string
| LAST UPDATE
< row
: int64 1397580017
: string
| trg_parents
: string
| INSERT
: string
| AFTER
: string
| CREATE TRIGGER [dump].[trg_parents] ON [dump].[parents] AFTER INSERT AS
| BEGIN
| 	SET NOCOUNT ON;
| END
: string
| parents
: string
| dump
: string
| U 
: bool false
: bool true
: bool true
: null
< row
: int64 1445580188
: string
| trg_parents_off
: string
| UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [dump].[trg_parents_off] ON [dump].[parents] AFTER UPDATE AS
| BEGIN
| 	SET NOCOUNT ON;
| END
: string
| parents
: string
| dump
: string
| U 
: bool true
: bool true
: bool true
: null
> query
|
| 		SELECT
| 			SCHEMA_NAME(schema_id),
| 			name,
| 			PARSENAME(base_object_name, 4),
| 			PARSENAME(base_object_name, 3),
| 			PARSENAME(base_object_name, 2),
| 			PARSENAME(base_object_name, 1)
| 		FROM sys.synonyms
| 		ORDER BY SCHEMA_NAME(schema_id), name
< result
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
> query
| SELECT SCHEMA_NAME(), CONVERT(nvarchar(128), DATABASEPROPERTYEX(DB_NAME(), 'Collation')),
| 	CONVERT(int, COLLATIONPROPERTY((SELECT collation_name FROM sys.system_columns WHERE object_id = OBJECT_ID('sys.objects') AND name = 'name'), 'ComparisonStyle')) & 1
< result
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "INT"
< row
: string
| dbo
: string
| SQL_Latin1_General_CP1_CI_AS
: int64 1
> commit
< ok
> exec
| DROP VIEW IF EXISTS [dump].[new_view];
| DROP VIEW IF EXISTS [dump].[partitioned_view];
| DROP VIEW IF EXISTS [dump].[quoted_view];
| DROP VIEW IF EXISTS [dump].[v_clauses];
| DROP VIEW IF EXISTS [dump].[v_parents];
| DROP PROCEDURE IF EXISTS [dump].[new_proc];
| DROP PROCEDURE IF EXISTS [dump].[quoted_procedure];
| DROP PROCEDURE IF EXISTS [dump].[sp_lines];
| DROP PROCEDURE IF EXISTS [dump].[sp_parents];
| DROP FUNCTION IF EXISTS [dump].[fn_name];
| DROP FUNCTION IF EXISTS [dump].[new_function];
| DROP FUNCTION IF EXISTS [dump].[quoted_function];
| DROP SEQUENCE IF EXISTS [dump].[decimal_s];
| DROP SEQUENCE IF EXISTS [dump].[s];
| DROP SEQUENCE IF EXISTS [dump].[ticket_s];
| ALTER TABLE [dump].[audits] DROP CONSTRAINT IF EXISTS [FK_audits_children];
| ALTER TABLE [dump].[audits] DROP CONSTRAINT IF EXISTS [FK_audits_parents];
| ALTER TABLE [dump].[children] DROP CONSTRAINT IF EXISTS [FK_children_parents];
| DROP TABLE IF EXISTS [dump].[graph_b_knows];
| DROP TABLE IF EXISTS [dump].[graph_c_likes];
| DROP TABLE IF EXISTS [dump].[audits];
| DROP TABLE IF EXISTS [dump].[children];
| DROP TABLE IF EXISTS [dump].[contacts];
| DROP TABLE IF EXISTS [dump].[documents];
| DROP TABLE IF EXISTS [dump].[events];
| DROP TABLE IF EXISTS [dump].[graph_a_people];
| DROP TABLE IF EXISTS [dump].[new_table];
| DROP TABLE IF EXISTS [dump].[parents];
| DROP TABLE IF EXISTS [dump].[partitioned_keys];
| DROP TABLE IF EXISTS [dump].[partitioned_store];
| DROP TABLE IF EXISTS [dump].[stated];
| DROP TABLE IF EXISTS [dump].[stated_columns];
| DROP TYPE IF EXISTS [dump].[distinct_ids];
| DROP TYPE IF EXISTS [dump].[lines];
| DROP TYPE IF EXISTS [dump].[phone];
| DROP TYPE IF EXISTS [dump].[ratio];
| DROP TYPE IF EXISTS [dump].[ticket];
| DROP SCHEMA IF EXISTS [dump];
| DROP PARTITION SCHEME [dump_ps_date];
| DROP PARTITION SCHEME [dump_ps];
| DROP PARTITION FUNCTION [dump_pf_text];
| DROP PARTITION FUNCTION [dump_pf_offset];
| DROP PARTITION FUNCTION [dump_pf_null];
| DROP PARTITION FUNCTION [dump_pf_money];
| DROP PARTITION FUNCTION [dump_pf_guid];
| DROP PARTITION FUNCTION [dump_pf_float];
| DROP PARTITION FUNCTION [dump_pf_empty];
| DROP PARTITION FUNCTION [dump_pf_decimal];
| DROP PARTITION FUNCTION [dump_pf_date];
| DROP PARTITION FUNCTION [dump_pf_collated];
| DROP PARTITION FUNCTION [dump_pf_binary];
| DROP PARTITION FUNCTION [dump_pf];
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf] (int) AS RANGE RIGHT FOR VALUES (100, 200);
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_binary] (binary(4)) AS RANGE RIGHT FOR VALUES (0x01020000);
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_collated] (varchar(20) COLLATE Latin1_General_BIN2) AS RANGE RIGHT FOR VALUES (N'a');
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_date] (date) AS RANGE RIGHT FOR VALUES (N'2020-01-02');
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_decimal] (decimal(20, 5)) AS RANGE RIGHT FOR VALUES (-1234567.89123);
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_empty] (int) AS RANGE LEFT FOR VALUES ();
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_float] (float(53)) AS RANGE RIGHT FOR VALUES (1.0000000000000001e-001, 1.0000000000000001e+300);
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_guid] (uniqueidentifier) AS RANGE RIGHT FOR VALUES (N'6F9619FF-8B86-D011-B42D-00C04FC964FF');
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_money] (money) AS RANGE RIGHT FOR VALUES (1234567.8912);
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_null] (datetime) AS RANGE LEFT FOR VALUES (NULL, N'2020-01-02T03:04:05.007');
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_offset] (datetimeoffset(7)) AS RANGE RIGHT FOR VALUES (N'2020-01-02T03:04:05.1234567+08:00');
< ok 0 -
> exec
| CREATE PARTITION FUNCTION [dump_pf_text] (nvarchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS) AS RANGE RIGHT FOR VALUES (N'a''b', N'é');
< ok 0 -
> exec
| CREATE PARTITION SCHEME [dump_ps] AS PARTITION [dump_pf] ALL TO ([PRIMARY]);
< ok 0 -
> exec
| CREATE PARTITION SCHEME [dump_ps_date] AS PARTITION [dump_pf_date] ALL TO ([PRIMARY]);
< ok 0 -
> exec
| IF EXISTS (SELECT 1 FROM sys.extended_properties WHERE class = 3 AND major_id = SCHEMA_ID(N'dbo') AND name = N'MS_Description')
|     EXEC sp_dropextendedproperty 'MS_Description', 'SCHEMA', 'dbo';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'the default schema', 'SCHEMA', 'dbo';
< ok 2 -
> exec
| CREATE SCHEMA [dump];
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'dump''s objects', 'SCHEMA', 'dump';
< ok 2 -
> exec
| CREATE TYPE [dump].[phone] FROM varchar(20) NOT NULL;
< ok 0 -
> exec
| CREATE TYPE [dump].[ratio] FROM real NULL;
< ok 0 -
> exec
| CREATE TYPE [dump].[ticket] FROM int NULL;
< ok 0 -
> exec
| CREATE TYPE [dump].[distinct_ids] AS TABLE (
|     [id] int NOT NULL,
|     [n] int NOT NULL,
|     PRIMARY KEY CLUSTERED ([id] ASC) WITH (IGNORE_DUP_KEY = ON),
|     INDEX [ix_n] NONCLUSTERED ([n] ASC)
| );
< ok 0 -
> exec
| CREATE TYPE [dump].[lines] AS TABLE (
|     [id] int NOT NULL,
|     [phone] [dump].[phone] NOT NULL,
|     [qty] decimal(10, 2) DEFAULT ((0)),
|     [label] nvarchar(50) COLLATE Latin1_General_BIN,
|     [seq] int IDENTITY(1,1) NOT NULL,
|     [twice] AS ([id]*(2)),
|     PRIMARY KEY CLUSTERED ([id] ASC),
|     UNIQUE NONCLUSTERED ([label] ASC, [qty] ASC),
|     CHECK ([qty]>=(0)),
|     INDEX [IX_lines_phone] NONCLUSTERED ([phone] DESC)
| );
< ok 0 -
> exec
| CREATE SEQUENCE [dump].[decimal_s]
|     AS decimal(38,0)
|     START WITH 1
|     INCREMENT BY 1
|     MINVALUE -99999999999999999999999999999999999999
|     MAXVALUE 99999999999999999999999999999999999999;
|
| CREATE SEQUENCE [dump].[s]
|     AS int
|     START WITH 10
|     INCREMENT BY 5
|     MINVALUE 1
|     MAXVALUE 1000
|     CACHE 20;
|
| EXEC sp_addextendedproperty 'MS_Description', N'sequence note', 'SCHEMA', 'dump', 'SEQUENCE', 's';
< ok 2 -
> exec
| CREATE SEQUENCE [dump].[ticket_s]
|     AS [dump].[ticket]
|     START WITH 1
|     INCREMENT BY 1
|     MINVALUE -2147483648
|     MAXVALUE 2147483647;
|
| CREATE TABLE [dump].[contacts] (
|     [id] int NOT NULL,
|     [phone] [dump].[phone] NOT NULL,
|     [fax] [dump].[phone] NULL,
|     CONSTRAINT [PK_contacts] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [dump].[documents] (
|     [id] int NOT NULL,
|     [body] xml,
|     CONSTRAINT [PK__document__standin20] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE SELECTIVE XML INDEX [SXI_documents] ON [dump].[documents] ([body])
| WITH XMLNAMESPACES (DEFAULT 'urn:d', 'urn:a''q' AS [ns])
| FOR ([text] = '/a/b' AS XQUERY 'xs:string' MAXLENGTH(20) SINGLETON, [number] = '/a/c' AS XQUERY 'xs:double', [node] = '/a/d' AS XQUERY 'node()', [sql] = '/a/ns:e' AS SQL nvarchar(30) SINGLETON, [amount] = '/a/f' AS SQL decimal(10, 2), [plain path] = '/a/@g');
|
| CREATE XML INDEX [SXI_documents_text] ON [dump].[documents] ([body])
| USING XML INDEX [SXI_documents] FOR ([text]);
|
| CREATE TABLE [dump].[events] (
|     [id] int NOT NULL,
|     [tenant] int NOT NULL,
|     [payload] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS
| ) ON [dump_ps]([tenant]);
|
| CREATE NONCLUSTERED INDEX [IX_events_aligned] ON
| [dump].[events] (
|     [payload] ASC
| );
|
| CREATE CLUSTERED INDEX [IX_events_id] ON
| [dump].[events] (
|     [id] ASC
| );
|
| CREATE NONCLUSTERED INDEX [IX_events_primary] ON
| [dump].[events] (
|     [payload] ASC
| ) WITH (FILLFACTOR = 80) ON [PRIMARY];
|
| CREATE TABLE [dump].[graph_a_people] (
|     [id] int NOT NULL,
|     [name] nvarchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     CONSTRAINT [PK_graph_a_people] PRIMARY KEY CLUSTERED ([id] ASC)
| ) AS NODE;
|
| CREATE NONCLUSTERED INDEX [IX_people_node] ON
| [dump].[graph_a_people] (
|     [id] ASC
| ) INCLUDE ($node_id);
|
| CREATE TABLE [dump].[graph_b_knows] (
|     [since] date,
|     CONSTRAINT [UQ_knows] UNIQUE NONCLUSTERED ($edge_id ASC)
| ) AS EDGE;
|
| CREATE NONCLUSTERED INDEX [IX_knows] ON
| [dump].[graph_b_knows] (
|     $to_id ASC,
|     $from_id ASC,
|     [since] ASC
| );
|
| CREATE TABLE [dump].[graph_c_likes] AS EDGE;
|
| CREATE TABLE [dump].[new_table] (
|     [id] int NOT NULL
| );
|
| CREATE TABLE [dump].[parents] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [status] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS CONSTRAINT [DF_parents_status] DEFAULT ('open') NOT NULL,
|     [created_at] datetime2(3) CONSTRAINT [DF_parents_created] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_parents_balance] DEFAULT ((0)) NOT NULL,
|     [computed] AS ([balance]+(1)) PERSISTED,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_parents_name] UNIQUE NONCLUSTERED ([name] ASC),
|     CONSTRAINT [CK_parents_balance] CHECK ([balance]>=(0))
| );
|
| EXEC sp_addextendedproperty 'MS_Description', N'parent rows', 'SCHEMA', 'dump', 'TABLE', 'parents';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'the display name', 'SCHEMA', 'dump', 'TABLE', 'parents', 'COLUMN', 'name';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'parent key', 'SCHEMA', 'dump', 'TABLE', 'parents', 'CONSTRAINT', 'PK_parents';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'unique name', 'SCHEMA', 'dump', 'TABLE', 'parents', 'CONSTRAINT', 'UQ_parents_name';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'no debt', 'SCHEMA', 'dump', 'TABLE', 'parents', 'CONSTRAINT', 'CK_parents_balance';
< ok 2 -
> exec
| CREATE TABLE [dump].[partitioned_keys] (
|     [id] int NOT NULL,
|     [at] datetime NOT NULL,
|     [tenant] int NOT NULL,
|     CONSTRAINT [PK_partitioned_keys] PRIMARY KEY CLUSTERED ([id] ASC, [at] ASC),
|     CONSTRAINT [UQ_partitioned_keys] UNIQUE NONCLUSTERED ([tenant] ASC)
| );
|
| CREATE NONCLUSTERED INDEX [IX_partitioned_keys] ON
| [dump].[partitioned_keys] (
|     [id] ASC
| ) ON [dump_ps]([tenant]);
|
| CREATE TABLE [dump].[partitioned_store] (
|     [id] int NOT NULL,
|     [at] date NOT NULL
| ) ON [dump_ps_date]([at]);
|
| CREATE CLUSTERED COLUMNSTORE INDEX [CCI_partitioned_store] ON [dump].[partitioned_store];
|
| CREATE TABLE [dump].[stated] (
|     [id] int IDENTITY(5,2) NOT FOR REPLICATION NOT NULL,
|     [single] real,
|     [ratio] [dump].[ratio] NULL,
|     [email] nvarchar(50) COLLATE Latin1_General_BIN MASKED WITH (FUNCTION = 'partial(1, "x''x", 0)') CONSTRAINT [DF_stated_email] DEFAULT (N'') NOT NULL,
|     [rare] int SPARSE,
|     [rares] xml COLUMN_SET FOR ALL_SPARSE_COLUMNS,
|     [body] xml,
|     CONSTRAINT [PK_stated] PRIMARY KEY CLUSTERED ([id] ASC) WITH (PAD_INDEX = ON, FILLFACTOR = 70, IGNORE_DUP_KEY = ON, ALLOW_ROW_LOCKS = OFF)
| );
|
| CREATE PRIMARY XML INDEX [XML_stated] ON [dump].[stated] ([body])
| WITH (FILLFACTOR = 60);
|
| CREATE NONCLUSTERED INDEX [IX_stated_disabled] ON
| [dump].[stated] (
|     [ratio] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [IX_stated_options] ON
| [dump].[stated] (
|     [single] DESC
| ) INCLUDE ([ratio])
| WHERE ([single] IS NOT NULL) WITH (FILLFACTOR = 50, STATISTICS_NORECOMPUTE = ON, ALLOW_PAGE_LOCKS = OFF, OPTIMIZE_FOR_SEQUENTIAL_KEY = ON);
|
| CREATE XML INDEX [XML_stated_path] ON [dump].[stated] ([body])
| USING XML INDEX [XML_stated] FOR PATH
| WITH (ALLOW_ROW_LOCKS = OFF);
|
| CREATE TABLE [dump].[stated_columns] (
|     [id] int NOT NULL,
|     [n] int,
|     CONSTRAINT [PK_stated_columns] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE NONCLUSTERED INDEX [IX_stated_columns_n] ON
| [dump].[stated_columns] (
|     [n] ASC
| );
|
| CREATE NONCLUSTERED COLUMNSTORE INDEX [NCCI_stated_columns] ON [dump].[stated_columns] (
|     [n]
| ) WITH (COMPRESSION_DELAY = 10);
|
| CREATE TABLE [dump].[children] (
|     [id] int NOT NULL,
|     [parent_id] int NOT NULL,
|     [status] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     CONSTRAINT [PK_children] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [dump].[parents] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION
| );
|
| CREATE NONCLUSTERED INDEX [IX_children_open] ON
| [dump].[children] (
|     [parent_id] ASC
| ) INCLUDE ([status])
| WHERE ([parent_id]>(0) AND [note] IS NOT NULL);
|
| CREATE NONCLUSTERED INDEX [IX_children_status] ON
| [dump].[children] (
|     [status] DESC,
|     [id] ASC
| );
|
| CREATE NONCLUSTERED INDEX [IX_children_status_note] ON
| [dump].[children] (
|     [status] ASC
| ) INCLUDE ([note]);
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_children_note] ON
| [dump].[children] (
|     [note] ASC
| )
| WHERE ([note] IS NOT NULL);
|
| EXEC sp_addextendedproperty 'MS_Description', N'by status', 'SCHEMA', 'dump', 'TABLE', 'children', 'INDEX', 'IX_children_status';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'owned by a parent', 'SCHEMA', 'dump', 'TABLE', 'children', 'CONSTRAINT', 'FK_children_parents';
< ok 2 -
> exec
| CREATE TABLE [dump].[audits] (
|     [id] int NOT NULL,
|     [row_guid] uniqueidentifier ROWGUIDCOL CONSTRAINT [DF_audits_row_guid] DEFAULT (newsequentialid()) NOT NULL,
|     [parent_id] int,
|     [child_id] int,
|     CONSTRAINT [PK_audits] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [CK_audits_nfr] CHECK NOT FOR REPLICATION ([id]>(0))
| );
|
| ALTER TABLE [dump].[audits] WITH NOCHECK ADD CONSTRAINT [FK_audits_children] FOREIGN KEY ([child_id]) REFERENCES [dump].[children] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION NOT FOR REPLICATION;
| ALTER TABLE [dump].[audits] NOCHECK CONSTRAINT [FK_audits_children];
|
| ALTER TABLE [dump].[audits] WITH NOCHECK ADD CONSTRAINT [FK_audits_parents] FOREIGN KEY ([parent_id]) REFERENCES [dump].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
|
| ALTER TABLE [dump].[audits] WITH NOCHECK ADD CONSTRAINT [CK_audits_child] CHECK ([child_id]>(0));
| ALTER TABLE [dump].[audits] NOCHECK CONSTRAINT [CK_audits_child];
|
| ALTER TABLE [dump].[audits] WITH NOCHECK ADD CONSTRAINT [CK_audits_parent] CHECK ([parent_id]>(0));
|
| ALTER TABLE [dump].[graph_b_knows] ADD CONSTRAINT [EC_knows] CONNECTION ([dump].[graph_a_people] TO [dump].[graph_a_people]) ON DELETE CASCADE;
| ALTER TABLE [dump].[graph_c_likes] WITH NOCHECK ADD CONSTRAINT [EC_likes] CONNECTION ([dump].[graph_a_people] TO [dump].[graph_a_people]);
| ALTER TABLE [dump].[graph_c_likes] NOCHECK CONSTRAINT [EC_likes];
| ALTER TABLE [dump].[stated] SET (LOCK_ESCALATION = DISABLE);
< ok 0 -
> exec
| CREATE VIEW [dump].[new_view]
| AS
| SELECT [id] FROM [dump].[parents]
< ok 0 -
> exec
| CREATE VIEW [dump].[partitioned_view]
| WITH SCHEMABINDING
| AS
| SELECT [id], [tenant] FROM [dump].[partitioned_keys]
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [IX_partitioned_view] ON
| [dump].[partitioned_view] (
|     [id] ASC,
|     [tenant] ASC
| ) ON [dump_ps]([tenant]);
|
| CREATE NONCLUSTERED INDEX [IX_partitioned_view_tenant] ON
| [dump].[partitioned_view] (
|     [tenant] ASC
| );
< ok 0 -
> exec
| SET ANSI_NULLS OFF;
| SET QUOTED_IDENTIFIER OFF;
< ok 0 -
> exec
| CREATE VIEW [dump].[quoted_view]
| AS
| SELECT "a b" AS [x]
< ok 0 -
> exec
| SET ANSI_NULLS ON;
| SET QUOTED_IDENTIFIER ON;
< ok 0 -
> exec
| CREATE VIEW [dump].[v_clauses] ([parent id], [as])
| WITH SCHEMABINDING, VIEW_METADATA
| AS
| -- only the named
| SELECT [id], [name] FROM [dump].[parents] WHERE [name] IS NOT NULL
| WITH CHECK OPTION
< ok 0 -
> exec
| CREATE VIEW [dump].[v_parents]
| AS
| SELECT [id], [name] FROM [dump].[parents]
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'view note', 'SCHEMA', 'dump', 'VIEW', 'v_parents';
< ok 2 -
> exec
| CREATE TRIGGER [dump].[new_trigger] ON [dump].[new_table]
| WITH EXECUTE AS OWNER
| AFTER UPDATE, DELETE
| NOT FOR REPLICATION
| AS
| SET NOCOUNT ON;
< ok 0 -
> exec
| CREATE TRIGGER [dump].[trg_parents] ON [dump].[parents]
| AFTER INSERT
| AS
| BEGIN
| 	SET NOCOUNT ON;
| END
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'insert hook', 'SCHEMA', 'dump', 'TABLE', 'parents', 'TRIGGER', 'trg_parents';
< ok 2 -
> exec
| CREATE TRIGGER [dump].[trg_parents_off] ON [dump].[parents]
| AFTER UPDATE
| AS
| BEGIN
| 	SET NOCOUNT ON;
| END
< ok 0 -
> exec
| DISABLE TRIGGER [dump].[trg_parents_off] ON [dump].[parents];
< ok 0 -
> exec
| SET ANSI_NULLS OFF;
| SET QUOTED_IDENTIFIER OFF;
< ok 0 -
> exec
| CREATE TRIGGER [dump].[quoted_trigger] ON [dump].[stated]
| AFTER INSERT, UPDATE
| AS
| PRINT "x";
< ok 0 -
> exec
| SET ANSI_NULLS ON;
| SET QUOTED_IDENTIFIER ON;
< ok 0 -
> exec
| EXEC sp_settriggerorder @triggername = N'[dump].[quoted_trigger]', @order = 'FIRST', @stmttype = 'UPDATE';
< ok 0 -
> exec
| CREATE TRIGGER [dump].[stated_last] ON [dump].[stated]
| AFTER UPDATE
| AS
| SET NOCOUNT ON;
< ok 0 -
> exec
| EXEC sp_settriggerorder @triggername = N'[dump].[stated_last]', @order = 'LAST', @stmttype = 'UPDATE';
< ok 0 -
> exec
| CREATE TRIGGER [dump].[new view trigger] ON [dump].[new_view]
| INSTEAD OF INSERT
| AS
| SET NOCOUNT ON;
< ok 0 -
> exec
| CREATE FUNCTION [dump].[fn_name] (@id INT) RETURNS NVARCHAR(100) AS
| BEGIN
| 	RETURN (SELECT [name] FROM [dump].[parents] WHERE [id] = @id);
| END;
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'function note', 'SCHEMA', 'dump', 'FUNCTION', 'fn_name';
< ok 2 -
> exec
| /* the old_function VIEW */ CREATE FUNCTION [dump].[new_function] () RETURNS INT AS BEGIN RETURN 1; END;
< ok 0 -
> exec
| SET ANSI_NULLS OFF;
| SET QUOTED_IDENTIFIER OFF;
< ok 0 -
> exec
| CREATE FUNCTION [dump].[quoted_function] () RETURNS VARCHAR(10) AS BEGIN RETURN "it's"; END;
< ok 0 -
> exec
| SET ANSI_NULLS ON;
| SET QUOTED_IDENTIFIER ON;
< ok 0 -
> exec
| CREATE PROC [dump].[new_proc] AS SELECT 1;
< ok 0 -
> exec
| SET ANSI_NULLS OFF;
| SET QUOTED_IDENTIFIER OFF;
< ok 0 -
> exec
| CREATE PROCEDURE [dump].[quoted_procedure] @x INT AS IF @x = NULL SELECT "a;b" AS [x];
< ok 0 -
> exec
| SET ANSI_NULLS ON;
| SET QUOTED_IDENTIFIER ON;
< ok 0 -
> exec
| CREATE PROCEDURE [dump].[sp_lines] @phone [dump].[phone], @lines [dump].[lines] READONLY AS
| SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
< ok 0 -
> exec
| CREATE PROCEDURE [dump].[sp_parents] AS
| BEGIN
| 	SELECT [id], [name] FROM [dump].[parents];
| END;
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'procedure note', 'SCHEMA', 'dump', 'PROCEDURE', 'sp_parents';
< ok 2 -
> exec
| ALTER INDEX [IX_stated_disabled] ON [dump].[stated] DISABLE;
| ALTER INDEX [IX_stated_columns_n] ON [dump].[stated_columns] DISABLE;
| ALTER INDEX [NCCI_stated_columns] ON [dump].[stated_columns] DISABLE;
| ALTER INDEX [PK_stated_columns] ON [dump].[stated_columns] DISABLE;
< ok 0 -
> begin
< ok
> query
|
| 		SELECT s.schema_name, CAST(ep.value AS NVARCHAR(MAX)) FROM INFORMATION_SCHEMA.SCHEMATA s
| 		LEFT JOIN sys.extended_properties ep ON ep.class = 3 AND ep.major_id = SCHEMA_ID(s.schema_name) AND ep.minor_id = 0 AND ep.name = 'MS_Description'
| 		WHERE s.schema_name NOT IN ('db_owner', 'db_accessadmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_ddladmin', 'db_denydatareader', 'db_denydatawriter', 'db_securityadmin', 'guest', 'INFORMATION_SCHEMA', 'sys');
< result
< column "schema_name" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| dbo
: string
| the default schema
< row
: string
| dump
: string
| dump's objects
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.indexes', 'optimize_for_sequential_key') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< column "" "INT"
< row
: int64 1
: int64 1
: int64 1
> query
|
| 	SELECT
| 		p.major_id AS object_id,
| 		p.minor_id AS column_id,
| 		CAST(p.[value] AS nvarchar(4000)) AS comment
| 	FROM sys.extended_properties p
| 	WHERE p.class = 1 AND p.name = 'MS_Description' AND p.minor_id > 0
< result
< column "object_id" "INT"
< column "column_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 226099846
: int64 2
: string
| the display name
> query
|
| 	SELECT 
| 		so.object_id,
| 		dc.definition,
| 		so.name AS default_name
| 	FROM sys.objects so
| 	INNER JOIN sys.default_constraints dc ON dc.object_id = so.object_id
| 	WHERE so.type = 'D'
< result
< column "object_id" "INT"
< column "definition" "NVARCHAR"
< column "default_name" "NVARCHAR"
< row
: int64 274100017
: string
| ('open')
: string
| DF_parents_status
< row
: int64 290100074
: string
| (sysutcdatetime())
: string
| DF_parents_created
< row
: int64 306100131
: string
| ((0))
: string
| DF_parents_balance
< row
: int64 434100587
: string
| (N'')
: string
| DF_stated_email
< row
: int64 578101100
: string
| (newsequentialid())
: string
| DF_audits_row_guid
< row
: int64 2101582525
: string
| ((0))
: string
| DF__TT_lines_7A__qty__standin27
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 		OBJECT_NAME(c.object_id) AS table_name,
| 		c.object_id,
| 		c.column_id,
| 		c.name AS column_name,
| 		CASE WHEN t.is_user_defined = 1 THEN QUOTENAME(SCHEMA_NAME(t.schema_id)) + '.' + QUOTENAME(t.name) ELSE t.name END AS type_name,
| 		c.is_computed,
| 		cc.definition,
| 		cc.is_persisted,
| 		c.max_length,
| 		c.precision AS precision,
| 		c.scale,
| 		c.collation_name,
| 		c.is_nullable,
| 		c.is_identity,
| 		c.default_object_id,
| 		id.seed_value AS seed_value,
| 		id.increment_value AS increment_value,
| 		c.is_sparse,
| 		c.is_rowguidcol,
| 		c.is_hidden AS is_hidden,
| 		id.is_not_for_replication,
| 		c.is_column_set,
| 		mc.masking_function AS masking_function
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 		LEFT JOIN sys.masked_columns mc ON mc.object_id = c.object_id AND mc.column_id = c.column_id AND mc.is_masked = 1
| 	WHERE s.name in (N'dbo',N'dump')
| 	ORDER BY s.name ASC, c.object_id ASC, c.column_id ASC
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "object_id" "INT"
< column "column_id" "INT"
< column "column_name" "NVARCHAR"
< column "type_name" "NVARCHAR"
< column "is_computed" "BIT"
< column "definition" "NVARCHAR"
< column "is_persisted" "BIT"
< column "max_length" "SMALLINT"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "collation_name" "NVARCHAR"
< column "is_nullable" "BIT"
< column "is_identity" "BIT"
< column "default_object_id" "INT"
< column "seed_value" "SQL_VARIANT"
< column "increment_value" "SQL_VARIANT"
< column "is_sparse" "BIT"
< column "is_rowguidcol" "BIT"
< column "is_hidden" "BIT"
< column "is_not_for_replication" "BIT"
< column "is_column_set" "BIT"
< column "masking_function" "NVARCHAR"
< row
: string
| dump
: string
| contacts
: int64 34099162
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| contacts
: int64 34099162
: int64 2
: string
| phone
: string
| [dump].[phone]
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| contacts
: int64 34099162
: int64 3
: string
| fax
: string
| [dump].[phone]
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| documents
: int64 66099276
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| documents
: int64 66099276
: int64 2
: string
| body
: string
| xml
: bool false
: null
: null
: int64 -1
: int64 0
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| events
: int64 114099447
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| events
: int64 114099447
: int64 2
: string
| tenant
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| events
: int64 114099447
: int64 3
: string
| payload
: string
| nvarchar
: bool false
: null
: null
: int64 100
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: int64 130099504
: int64 1
: string
| graph_id_00000000000000000000000000000028
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: int64 130099504
: int64 2
: string
| $node_id_00000000000000000000000000000029
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: int64 130099504
: int64 3
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: int64 130099504
: int64 4
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 40
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 1
: string
| graph_id_00000000000000000000000000000030
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 2
: string
| $edge_id_00000000000000000000000000000031
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 3
: string
| from_obj_id_00000000000000000000000000000032
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 4
: string
| from_id_00000000000000000000000000000033
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 5
: string
| $from_id_00000000000000000000000000000034
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 6
: string
| to_obj_id_00000000000000000000000000000035
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 7
: string
| to_id_00000000000000000000000000000036
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 8
: string
| $to_id_00000000000000000000000000000037
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 9
: string
| since
: string
| date
: bool false
: null
: null
: int64 3
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 194099732
: int64 1
: string
| graph_id_00000000000000000000000000000038
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 194099732
: int64 2
: string
| $edge_id_00000000000000000000000000000039
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 194099732
: int64 3
: string
| from_obj_id_00000000000000000000000000000040
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 194099732
: int64 4
: string
| from_id_00000000000000000000000000000041
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 194099732
: int64 5
: string
| $from_id_00000000000000000000000000000042
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 194099732
: int64 6
: string
| to_obj_id_00000000000000000000000000000043
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 194099732
: int64 7
: string
| to_id_00000000000000000000000000000044
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool true
: null
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: int64 194099732
: int64 8
: string
| $to_id_00000000000000000000000000000045
: string
| nvarchar
: bool false
: null
: null
: int64 2000
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| new_table
: int64 210099789
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 226099846
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: int64 1
: int64 1
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 226099846
: int64 2
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 200
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 226099846
: int64 3
: string
| status
: string
| varchar
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 274100017
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 226099846
: int64 4
: string
| created_at
: string
| datetime2
: bool false
: null
: null
: int64 7
: int64 23
: int64 3
: null
: bool false
: bool false
: int64 290100074
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 226099846
: int64 5
: string
| balance
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 12
: int64 2
: null
: bool false
: bool false
: int64 306100131
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| parents
: int64 226099846
: int64 6
: string
| computed
: string
| decimal
: bool true
: string
| ([balance]+(1))
: bool true
: int64 9
: int64 13
: int64 2
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: int64 338100245
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: int64 338100245
: int64 2
: string
| at
: string
| datetime
: bool false
: null
: null
: int64 8
: int64 23
: int64 3
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: int64 338100245
: int64 3
: string
| tenant
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_store
: int64 386100416
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_store
: int64 386100416
: int64 2
: string
| at
: string
| date
: bool false
: null
: null
: int64 3
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: int64 5
: int64 2
: bool false
: bool false
: bool false
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 2
: string
| single
: string
| real
: bool false
: null
: null
: int64 4
: int64 24
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 3
: string
| ratio
: string
| [dump].[ratio]
: bool false
: null
: null
: int64 4
: int64 24
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 4
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 100
: int64 0
: int64 0
: string
| Latin1_General_BIN
: bool false
: bool false
: int64 434100587
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: string
| partial(1, "x''x", 0)
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 5
: string
| rare
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool true
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 6
: string
| rares
: string
| xml
: bool false
: null
: null
: int64 -1
: int64 0
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool true
: null
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 7
: string
| body
: string
| xml
: bool false
: null
: null
: int64 -1
: int64 0
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: int64 466100701
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: int64 466100701
: int64 2
: string
| n
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| children
: int64 498100815
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| children
: int64 498100815
: int64 2
: string
| parent_id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| children
: int64 498100815
: int64 3
: string
| status
: string
| varchar
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| children
: int64 498100815
: int64 4
: string
| note
: string
| nvarchar
: bool false
: null
: null
: int64 100
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| audits
: int64 546100986
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| audits
: int64 546100986
: int64 2
: string
| row_guid
: string
| uniqueidentifier
: bool false
: null
: null
: int64 16
: int64 0
: int64 0
: null
: bool false
: bool false
: int64 578101100
: null
: null
: bool false
: bool true
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| audits
: int64 546100986
: int64 3
: string
| parent_id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| audits
: int64 546100986
: int64 4
: string
| child_id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| new_view
: int64 706101556
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: null
: null
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| partitioned_view
: int64 722101613
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| partitioned_view
: int64 722101613
: int64 2
: string
| tenant
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| quoted_view
: int64 738101670
: int64 1
: string
| x
: string
| varchar
: bool false
: null
: null
: int64 3
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| v_clauses
: int64 754101727
: int64 1
: string
| parent id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: null
: null
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| v_clauses
: int64 754101727
: int64 2
: string
| as
: string
| nvarchar
: bool false
: null
: null
: int64 200
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| v_parents
: int64 770101784
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: null
: null
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| v_parents
: int64 770101784
: int64 2
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 200
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_distinct_ids_787EE5A0
: int64 2021582240
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_distinct_ids_787EE5A0
: int64 2021582240
: int64 2
: string
| n
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: int64 2053582354
: int64 1
: string
| id
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: int64 2053582354
: int64 2
: string
| phone
: string
| [dump].[phone]
: bool false
: null
: null
: int64 20
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: int64 2053582354
: int64 3
: string
| qty
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
: null
: bool true
: bool false
: int64 2101582525
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: int64 2053582354
: int64 4
: string
| label
: string
| nvarchar
: bool false
: null
: null
: int64 100
: int64 0
: int64 0
: string
| Latin1_General_BIN
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: int64 2053582354
: int64 5
: string
| seq
: string
| int
: bool false
: null
: null
: int64 4
: int64 10
: int64 0
: null
: bool false
: bool true
: int64 0
: int64 1
: int64 1
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: int64 2053582354
: int64 6
: string
| twice
: string
| int
: bool true
: string
| ([id]*(2))
: bool false
: int64 4
: int64 10
: int64 0
: null
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
: null
: bool false
: null
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    CASE c.graph_type
| 			WHEN 1 THEN (SELECT CASE WHEN g.is_edge = 1 THEN N'$edge_id' ELSE N'$node_id' END FROM sys.tables g WHERE g.object_id = c.object_id)
| 			WHEN 3 THEN N'$from_id'
| 			WHEN 4 THEN NULL
| 			WHEN 6 THEN N'$to_id'
| 			WHEN 7 THEN NULL
| 			ELSE c.name END AS column_name,
| 	    ic.is_descending_key,
| 	    i.is_primary_key,
| 	    i.is_unique_constraint,
| 	    i.type_desc,
| 	    CAST(p.[value] AS nvarchar(4000)) AS comment
| 	FROM
| 	    sys.indexes i
| 	        LEFT JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	        LEFT JOIN sys.columns c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
| 	        LEFT JOIN sys.objects co ON co.parent_object_id = i.object_id AND co.name = i.name LEFT JOIN sys.objects o ON o.object_id = i.object_id
| 	        LEFT JOIN sys.table_types tt ON tt.type_table_object_id = i.object_id
| 	        LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	        LEFT JOIN sys.extended_properties p ON p.major_id = co.object_id AND p.class = 1 AND p.name = 'MS_Description'
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'dump')
| 	ORDER BY s.name ASC, o.name ASC, i.name ASC, ic.key_ordinal ASC
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "column_name" "NVARCHAR"
< column "is_descending_key" "BIT"
< column "is_primary_key" "BIT"
< column "is_unique_constraint" "BIT"
< column "type_desc" "NVARCHAR"
< column "comment" "NVARCHAR"
< row
: string
| dump
: string
| audits
: string
| PK_audits
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| children
: string
| PK_children
: string
| id
: bool false
: bool true
: bool false
: string
| NONCLUSTERED
: null
< row
: string
| dump
: string
| contacts
: string
| PK_contacts
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| documents
: string
| PK__document__standin20
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| graph_a_people
: string
| PK_graph_a_people
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| graph_b_knows
: string
| UQ_knows
: string
| $edge_id
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| dump
: string
| parents
: string
| PK_parents
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: string
| parent key
< row
: string
| dump
: string
| parents
: string
| UQ_parents_name
: string
| name
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: string
| unique name
< row
: string
| dump
: string
| partitioned_keys
: string
| PK_partitioned_keys
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| PK_partitioned_keys
: string
| at
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| UQ_partitioned_keys
: string
| tenant
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| dump
: string
| stated
: string
| PK_stated
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| stated_columns
: string
| PK_stated_columns
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| TT_distinct_ids_787EE5A0
: string
| PK__TT_disti__standin46
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: string
| PK__TT_lines__standin47
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: string
| UQ__TT_lines__standin48
: string
| label
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: string
| UQ__TT_lines__standin48
: string
| qty
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
> query
|
| 	SELECT 
| 		ep.major_id AS object_id,
| 		ep.minor_id AS index_id,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM sys.extended_properties ep
| 	WHERE ep.class = 7 AND ep.name = 'MS_Description' AND ep.minor_id > 0
< result
< column "object_id" "INT"
< column "index_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 498100815
: int64 4
: string
| by status
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 		o.name AS table_name,
| 		i.object_id,
| 		i.index_id,
| 		i.name,
| 		i.type_desc,
| 		i.is_unique,
| 		i.filter_definition,
| 		-- A secondary index on a selective one is for one of its paths.
| 		COALESCE(xi.secondary_type_desc, '(' + xp.name COLLATE DATABASE_DEFAULT + ')') AS secondary_type_desc,
| 		pi.name AS using_index_name,
| 		CASE col.graph_type
| 			WHEN 1 THEN (SELECT CASE WHEN g.is_edge = 1 THEN N'$edge_id' ELSE N'$node_id' END FROM sys.tables g WHERE g.object_id = col.object_id)
| 			WHEN 3 THEN N'$from_id'
| 			WHEN 4 THEN NULL
| 			WHEN 6 THEN N'$to_id'
| 			WHEN 7 THEN NULL
| 			ELSE col.name END AS column_name,
| 		ic.key_ordinal,
| 		ic.is_included_column,
| 		ic.is_descending_key
| 	FROM sys.indexes i
| 	INNER JOIN sys.all_objects o ON o.object_id = i.object_id
| 	-- A table type's object is in sys and its type in a schema. Naming the schema
| 	-- with COALESCE over an outer join takes the server's optimizer from
| 	-- milliseconds to 20 seconds in a database of 300 schemas.
| 	INNER JOIN (
| 		SELECT object_id, schema_id FROM sys.all_objects WHERE type <> 'TT'
| 		UNION ALL
| 		SELECT type_table_object_id, schema_id FROM sys.table_types
| 	) os ON os.object_id = i.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = os.schema_id
| 	LEFT JOIN sys.xml_indexes xi ON xi.object_id = i.object_id AND xi.index_id = i.index_id
| 	LEFT JOIN sys.indexes pi ON pi.object_id = xi.object_id AND pi.index_id = xi.using_xml_index_id
| 	LEFT JOIN sys.selective_xml_index_paths xp ON xp.object_id = xi.object_id AND xp.index_id = xi.using_xml_index_id AND xp.path_id = xi.path_id
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'dump') AND o.type IN ('U', 'S', 'V', 'TT')
| 	ORDER BY s.name, o.name, i.index_id, ic.key_ordinal, ic.index_column_id
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "object_id" "INT"
< column "index_id" "INT"
< column "name" "NVARCHAR"
< column "type_desc" "NVARCHAR"
< column "is_unique" "BIT"
< column "filter_definition" "NVARCHAR"
< column "secondary_type_desc" "NVARCHAR"
< column "using_index_name" "NVARCHAR"
< column "column_name" "NVARCHAR"
< column "key_ordinal" "TINYINT"
< column "is_included_column" "BIT"
< column "is_descending_key" "BIT"
< row
: string
| dump
: string
| children
: int64 498100815
: int64 3
: string
| IX_children_open
: string
| NONCLUSTERED
: bool false
: string
| ([parent_id]>(0) AND [note] IS NOT NULL)
: null
: null
: string
| status
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| children
: int64 498100815
: int64 3
: string
| IX_children_open
: string
| NONCLUSTERED
: bool false
: string
| ([parent_id]>(0) AND [note] IS NOT NULL)
: null
: null
: string
| parent_id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| children
: int64 498100815
: int64 4
: string
| IX_children_status
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 1
: bool false
: bool true
< row
: string
| dump
: string
| children
: int64 498100815
: int64 4
: string
| IX_children_status
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool false
< row
: string
| dump
: string
| children
: int64 498100815
: int64 5
: string
| IX_children_status_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| children
: int64 498100815
: int64 5
: string
| IX_children_status_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| children
: int64 498100815
: int64 6
: string
| UX_children_note
: string
| NONCLUSTERED
: bool true
: string
| ([note] IS NOT NULL)
: null
: null
: string
| note
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| documents
: int64 66099276
: int64 256000
: string
| SXI_documents
: string
| XML
: bool false
: null
: null
: null
: string
| body
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| documents
: int64 66099276
: int64 256001
: string
| SXI_documents_text
: string
| XML
: bool false
: null
: string
| (text)
: string
| SXI_documents
: string
| body
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 114099447
: int64 1
: string
| IX_events_id
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| tenant
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 114099447
: int64 1
: string
| IX_events_id
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 114099447
: int64 2
: string
| IX_events_aligned
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| tenant
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 114099447
: int64 2
: string
| IX_events_aligned
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| payload
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| events
: int64 114099447
: int64 3
: string
| IX_events_primary
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| payload
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| graph_a_people
: int64 130099504
: int64 2
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000049
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| $node_id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| graph_a_people
: int64 130099504
: int64 3
: string
| IX_people_node
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| $node_id
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| graph_a_people
: int64 130099504
: int64 3
: string
| IX_people_node
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 3
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: null
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 3
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| $to_id
: int64 2
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 3
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: null
: int64 3
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 3
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| $from_id
: int64 4
: bool false
: bool false
< row
: string
| dump
: string
| graph_b_knows
: int64 162099618
: int64 3
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| since
: int64 5
: bool false
: bool false
< row
: string
| dump
: string
| graph_c_likes
: int64 194099732
: int64 2
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000050
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| $edge_id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_keys
: int64 338100245
: int64 3
: string
| IX_partitioned_keys
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| tenant
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_keys
: int64 338100245
: int64 3
: string
| IX_partitioned_keys
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_store
: int64 386100416
: int64 1
: string
| CCI_partitioned_store
: string
| CLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| id
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| partitioned_store
: int64 386100416
: int64 1
: string
| CCI_partitioned_store
: string
| CLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| at
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| partitioned_view
: int64 722101613
: int64 1
: string
| IX_partitioned_view
: string
| CLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_view
: int64 722101613
: int64 1
: string
| IX_partitioned_view
: string
| CLUSTERED
: bool true
: null
: null
: null
: string
| tenant
: int64 2
: bool false
: bool false
< row
: string
| dump
: string
| partitioned_view
: int64 722101613
: int64 2
: string
| IX_partitioned_view_tenant
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| tenant
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 2
: string
| IX_stated_disabled
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| ratio
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 3
: string
| IX_stated_options
: string
| NONCLUSTERED
: bool true
: string
| ([single] IS NOT NULL)
: null
: null
: string
| ratio
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 3
: string
| IX_stated_options
: string
| NONCLUSTERED
: bool true
: string
| ([single] IS NOT NULL)
: null
: null
: string
| single
: int64 1
: bool false
: bool true
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 256000
: string
| XML_stated
: string
| XML
: bool false
: null
: null
: null
: string
| body
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| stated
: int64 402100473
: int64 256001
: string
| XML_stated_path
: string
| XML
: bool false
: null
: string
| PATH
: string
| XML_stated
: string
| body
: int64 0
: bool false
: bool false
< row
: string
| dump
: string
| stated_columns
: int64 466100701
: int64 2
: string
| IX_stated_columns_n
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| n
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| stated_columns
: int64 466100701
: int64 3
: string
| NCCI_stated_columns
: string
| NONCLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| n
: int64 0
: bool true
: bool false
< row
: string
| dump
: string
| TT_distinct_ids_787EE5A0
: int64 2021582240
: int64 2
: string
| ix_n
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| n
: int64 1
: bool false
: bool false
< row
: string
| dump
: string
| TT_lines_7A672E12
: int64 2053582354
: int64 2
: string
| IX_lines_phone
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| phone
: int64 1
: bool false
: bool true
> query
|
| 	SELECT 
| 		ep.major_id AS object_id,
| 		ep.minor_id AS index_id,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM sys.extended_properties ep
| 	WHERE ep.class = 7 AND ep.name = 'MS_Description' AND ep.minor_id > 0
| 		AND ep.major_id IN (SELECT object_id FROM sys.spatial_indexes)
< result
< column "object_id" "INT"
< column "index_id" "INT"
< column "comment" "NVARCHAR"
> query
|
| 	SELECT
| 		object_id,
| 		index_id,
| 		COALESCE(bounding_box_xmin, 0),
| 		COALESCE(bounding_box_ymin, 0),
| 		COALESCE(bounding_box_xmax, 0),
| 		COALESCE(bounding_box_ymax, 0),
| 		COALESCE(level_1_grid_desc, ''),
| 		COALESCE(level_2_grid_desc, ''),
| 		COALESCE(level_3_grid_desc, ''),
| 		COALESCE(level_4_grid_desc, ''),
| 		COALESCE(cells_per_object, 0)
| 	FROM sys.spatial_index_tessellations
< result
< column "object_id" "INT"
< column "index_id" "INT"
< column "" "FLOAT"
< column "" "FLOAT"
< column "" "FLOAT"
< column "" "FLOAT"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "INT"
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 		o.name AS table_name,
| 		si.object_id,
| 		si.index_id,
| 		i.name AS index_name,
| 		ic.key_ordinal,
| 		col.name AS column_name,
| 		si.spatial_index_type,
| 		si.spatial_index_type_desc,
| 		si.tessellation_scheme,
| 		col.system_type_id,
| 		i.filter_definition,
| 		i.fill_factor,
| 		CASE WHEN i.is_padded = 1 THEN 1 ELSE 0 END AS is_padded,
| 		CASE WHEN i.allow_row_locks = 1 THEN 1 ELSE 0 END AS allow_row_locks,
| 		CASE WHEN i.allow_page_locks = 1 THEN 1 ELSE 0 END AS allow_page_locks
| 	FROM sys.spatial_indexes si
| 	INNER JOIN sys.indexes i ON si.object_id = i.object_id AND si.index_id = i.index_id
| 	INNER JOIN sys.objects o ON i.object_id = o.object_id
| 	INNER JOIN sys.schemas s ON o.schema_id = s.schema_id
| 	INNER JOIN sys.index_columns ic ON i.object_id = ic.object_id AND i.index_id = ic.index_id
| 	INNER JOIN sys.columns col ON ic.object_id = col.object_id AND ic.column_id = col.column_id
| 	WHERE s.name IN (N'dbo',N'dump') AND o.type IN ('U', 'S', 'V')
| 	ORDER BY s.name, o.name, i.name, ic.key_ordinal
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "object_id" "INT"
< column "index_id" "INT"
< column "index_name" "NVARCHAR"
< column "key_ordinal" "TINYINT"
< column "column_name" "NVARCHAR"
< column "spatial_index_type" "INT"
< column "spatial_index_type_desc" "NVARCHAR"
< column "tessellation_scheme" "NVARCHAR"
< column "system_type_id" "TINYINT"
< column "filter_definition" "NVARCHAR"
< column "fill_factor" "TINYINT"
< column "is_padded" "INT"
< column "allow_row_locks" "INT"
< column "allow_page_locks" "INT"
> query
|
| 		SELECT s.name, o.name, ISNULL(i.name, ''), MIN(p.data_compression_desc), MAX(p.data_compression_desc)
| 		FROM sys.partitions p
| 		INNER JOIN sys.indexes i ON i.object_id = p.object_id AND i.index_id = p.index_id
| 		INNER JOIN sys.objects o ON o.object_id = p.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		WHERE s.name IN (N'dbo',N'dump') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| dump
: string
| audits
: string
| PK_audits
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| PK_children
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| IX_children_open
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| IX_children_status
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| IX_children_status_note
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| children
: string
| UX_children_note
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| contacts
: string
| PK_contacts
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| documents
: string
| PK__document__standin20
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| events
: string
| IX_events_id
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| events
: string
| IX_events_aligned
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| events
: string
| IX_events_primary
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_a_people
: string
| PK_graph_a_people
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_a_people
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000049
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_a_people
: string
| IX_people_node
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_b_knows
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_b_knows
: string
| UQ_knows
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_b_knows
: string
| IX_knows
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_c_likes
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| graph_c_likes
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000050
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| new_table
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| parents
: string
| PK_parents
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| parents
: string
| UQ_parents_name
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_keys
: string
| PK_partitioned_keys
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_keys
: string
| UQ_partitioned_keys
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_keys
: string
| IX_partitioned_keys
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_store
: string
| CCI_partitioned_store
: string
| COLUMNSTORE
: string
| COLUMNSTORE
< row
: string
| dump
: string
| partitioned_view
: string
| IX_partitioned_view
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| partitioned_view
: string
| IX_partitioned_view_tenant
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| stated
: string
| PK_stated
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| stated
: string
| IX_stated_options
: string
| NONE
: string
| NONE
< row
: string
| dump
: string
| stated_columns
: string
| PK_stated_columns
: string
| NONE
: string
| NONE
> query
|
| 		SELECT s.name, o.name, i.name, i.type_desc, i.is_disabled, i.fill_factor, i.is_padded, i.ignore_dup_key,
| 			ISNULL(st.no_recompute, 0), i.allow_row_locks, i.allow_page_locks, i.optimize_for_sequential_key, i.compression_delay
| 		FROM sys.indexes i
| 		INNER JOIN sys.objects o ON o.object_id = i.object_id
| 		INNER JOIN (
| 			SELECT object_id, schema_id FROM sys.objects WHERE type IN ('U', 'V')
| 			UNION ALL
| 			SELECT type_table_object_id, schema_id FROM sys.table_types
| 		) os ON os.object_id = i.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = os.schema_id
| 		LEFT JOIN sys.stats st ON st.object_id = i.object_id AND st.stats_id = i.index_id
| 		WHERE i.index_id > 0 AND s.name IN (N'dbo',N'dump')
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "type_desc" "NVARCHAR"
< column "is_disabled" "BIT"
< column "fill_factor" "TINYINT"
< column "is_padded" "BIT"
< column "ignore_dup_key" "BIT"
< column "" "BIT"
< column "allow_row_locks" "BIT"
< column "allow_page_locks" "BIT"
< column "optimize_for_sequential_key" "BIT"
< column "compression_delay" "INT"
< row
: string
| dump
: string
| contacts
: string
| PK_contacts
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| documents
: string
| PK__document__standin20
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: string
| XML
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| documents
: string
| SXI_documents_text
: string
| XML
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| events
: string
| IX_events_id
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| events
: string
| IX_events_aligned
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| events
: string
| IX_events_primary
: string
| NONCLUSTERED
: bool false
: int64 80
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: string
| PK_graph_a_people
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000049
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_a_people
: string
| IX_people_node
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: string
| UQ_knows
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_b_knows
: string
| IX_knows
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| graph_c_likes
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000050
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| parents
: string
| PK_parents
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| parents
: string
| UQ_parents_name
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| PK_partitioned_keys
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| UQ_partitioned_keys
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_keys
: string
| IX_partitioned_keys
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_store
: string
| CCI_partitioned_store
: string
| CLUSTERED COLUMNSTORE
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool false
: bool false
: bool false
: int64 0
< row
: string
| dump
: string
| stated
: string
| PK_stated
: string
| CLUSTERED
: bool false
: int64 70
: bool true
: bool true
: bool false
: bool false
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated
: string
| IX_stated_disabled
: string
| NONCLUSTERED
: bool true
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated
: string
| IX_stated_options
: string
| NONCLUSTERED
: bool false
: int64 50
: bool false
: bool false
: bool true
: bool true
: bool false
: bool true
: null
< row
: string
| dump
: string
| stated
: string
| XML_stated
: string
| XML
: bool false
: int64 60
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated
: string
| XML_stated_path
: string
| XML
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool false
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: string
| PK_stated_columns
: string
| CLUSTERED
: bool true
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: string
| IX_stated_columns_n
: string
| NONCLUSTERED
: bool true
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| stated_columns
: string
| NCCI_stated_columns
: string
| NONCLUSTERED COLUMNSTORE
: bool true
: int64 0
: bool false
: bool false
: bool false
: bool false
: bool false
: bool false
: int64 10
< row
: string
| dump
: string
| children
: string
| PK_children
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| children
: string
| IX_children_open
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| children
: string
| IX_children_status
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| children
: string
| IX_children_status_note
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| children
: string
| UX_children_note
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| audits
: string
| PK_audits
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_view
: string
| IX_partitioned_view
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| partitioned_view
: string
| IX_partitioned_view_tenant
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_distinct_ids_787EE5A0
: string
| PK__TT_disti__standin46
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool true
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_distinct_ids_787EE5A0
: string
| ix_n
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: string
| PK__TT_lines__standin47
: string
| CLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: string
| IX_lines_phone
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| dump
: string
| TT_lines_7A672E12
: string
| UQ__TT_lines__standin48
: string
| NONCLUSTERED
: bool false
: int64 0
: bool false
: bool false
: bool false
: bool true
: bool true
: bool false
: null
> query
|
| 		SELECT s.name, o.name, i.name, x.is_path, x.text, x.type_name, x.max_length, x.precision, x.scale, x.is_singleton
| 		FROM (
| 			SELECT object_id, index_id, 0 AS is_path, CASE WHEN is_default_uri = 1 THEN 0 ELSE 1 END AS position, prefix COLLATE DATABASE_DEFAULT AS name,
| 				CASE WHEN is_default_uri = 1 THEN 'DEFAULT ' ELSE '' END + '''' + REPLACE(uri COLLATE DATABASE_DEFAULT, '''', '''''') + '''' + ISNULL(' AS ' + QUOTENAME(prefix), '') AS text,
| 				NULL AS type_name, NULL AS max_length, NULL AS precision, NULL AS scale, 0 AS is_singleton
| 			FROM sys.selective_xml_index_namespaces
| 			UNION ALL
| 			SELECT p.object_id, p.index_id, 1, p.path_id, p.name COLLATE DATABASE_DEFAULT,
| 				QUOTENAME(p.name) + ' = ''' + REPLACE(p.path COLLATE DATABASE_DEFAULT, '''', '''''') + '''' + CASE
| 					WHEN p.path_type_desc = 'SQL' THEN ' AS SQL '
| 					WHEN p.is_node = 1 THEN ' AS XQUERY ''node()'''
| 					WHEN p.is_singleton = 1 OR q.type <> '' OR q.length <> '' THEN ' AS XQUERY' + q.type + q.length
| 					ELSE ''
| 				END,
| 				t.name, p.max_length, p.precision, p.scale, p.is_singleton
| 			FROM sys.selective_xml_index_paths p
| 			LEFT JOIN sys.types t ON t.user_type_id = p.user_type_id
| 			CROSS APPLY (SELECT
| 				CASE WHEN p.is_xquery_type_inferred = 0 THEN ISNULL(' ''' + p.xquery_type_description COLLATE DATABASE_DEFAULT + '''', '') ELSE '' END AS type,
| 				CASE WHEN p.is_xquery_max_length_inferred = 0 AND p.xquery_max_length > 0 THEN ' MAXLENGTH(' + CONVERT(nvarchar(10), p.xquery_max_length) + ')' ELSE '' END AS length
| 			) q
| 		) x
| 		INNER JOIN sys.indexes i ON i.object_id = x.object_id AND i.index_id = x.index_id
| 		INNER JOIN sys.objects o ON o.object_id = i.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		WHERE s.name IN (N'dbo',N'dump')
| 		ORDER BY s.name, o.name, i.index_id, x.is_path, x.position, x.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "is_path" "INT"
< column "text" "NVARCHAR"
< column "type_name" "NVARCHAR"
< column "max_length" "SMALLINT"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "is_singleton" "INT"
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 0
: string
| DEFAULT 'urn:d'
: null
: null
: null
: null
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 0
: string
| 'urn:a''q' AS [ns]
: null
: null
: null
: null
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [text] = '/a/b' AS XQUERY 'xs:string' MAXLENGTH(20)
: null
: null
: null
: null
: int64 1
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [number] = '/a/c' AS XQUERY 'xs:double'
: null
: null
: null
: null
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [node] = '/a/d' AS XQUERY 'node()'
: null
: null
: null
: null
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [sql] = '/a/ns:e' AS SQL 
: string
| nvarchar
: int64 60
: int64 0
: int64 0
: int64 1
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [amount] = '/a/f' AS SQL 
: string
| decimal
: int64 9
: int64 10
: int64 2
: int64 0
< row
: string
| dump
: string
| documents
: string
| SXI_documents
: int64 1
: string
| [plain path] = '/a/@g'
: null
: null
: null
: null
: int64 0
> query
|
| 		SELECT f.name, f.boundary_value_on_right, t.name, p.max_length, p.precision, p.scale, p.collation_name,
| 			CASE
| 				WHEN v.boundary_id IS NULL THEN NULL
| 				WHEN v.value IS NULL THEN 'NULL'
| 				WHEN b.type IN ('binary', 'varbinary') THEN CONVERT(nvarchar(max), CONVERT(varbinary(8000), v.value), 1)
| 				WHEN b.type IN ('float', 'real') THEN CONVERT(nvarchar(max), v.value, 3)
| 				WHEN b.type IN ('money', 'smallmoney') THEN CONVERT(nvarchar(max), v.value, 2)
| 				WHEN b.type IN ('bigint', 'int', 'smallint', 'tinyint', 'bit', 'decimal', 'numeric') THEN CONVERT(nvarchar(max), v.value)
| 				ELSE 'N''' + REPLACE(CONVERT(nvarchar(max), v.value, 126), '''', '''''') + ''''
| 			END
| 		FROM sys.partition_functions f
| 		INNER JOIN sys.partition_parameters p ON p.function_id = f.function_id
| 		INNER JOIN sys.types t ON t.user_type_id = p.user_type_id
| 		LEFT JOIN sys.partition_range_values v ON v.function_id = f.function_id
| 		OUTER APPLY (SELECT CONVERT(nvarchar(128), SQL_VARIANT_PROPERTY(v.value, 'BaseType')) AS type) b
| 		WHERE f.is_system = 0
| 		ORDER BY f.name, v.boundary_id
< result
< column "name" "NVARCHAR"
< column "boundary_value_on_right" "BIT"
< column "name" "NVARCHAR"
< column "max_length" "SMALLINT"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "collation_name" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| dump_pf
: bool true
: string
| int
: int64 4
: int64 10
: int64 0
: null
: string
| 100
< row
: string
| dump_pf
: bool true
: string
| int
: int64 4
: int64 10
: int64 0
: null
: string
| 200
< row
: string
| dump_pf_binary
: bool true
: string
| binary
: int64 4
: int64 0
: int64 0
: null
: string
| 0x01020000
< row
: string
| dump_pf_collated
: bool true
: string
| varchar
: int64 20
: int64 0
: int64 0
: string
| Latin1_General_BIN2
: string
| N'a'
< row
: string
| dump_pf_date
: bool true
: string
| date
: int64 3
: int64 10
: int64 0
: null
: string
| N'2020-01-02'
< row
: string
| dump_pf_decimal
: bool true
: string
| decimal
: int64 13
: int64 20
: int64 5
: null
: string
| -1234567.89123
< row
: string
| dump_pf_empty
: bool false
: string
| int
: int64 4
: int64 10
: int64 0
: null
: null
< row
: string
| dump_pf_float
: bool true
: string
| float
: int64 8
: int64 53
: int64 0
: null
: string
| 1.0000000000000001e-001
< row
: string
| dump_pf_float
: bool true
: string
| float
: int64 8
: int64 53
: int64 0
: null
: string
| 1.0000000000000001e+300
< row
: string
| dump_pf_guid
: bool true
: string
| uniqueidentifier
: int64 16
: int64 0
: int64 0
: null
: string
| N'6F9619FF-8B86-D011-B42D-00C04FC964FF'
< row
: string
| dump_pf_money
: bool true
: string
| money
: int64 8
: int64 19
: int64 4
: null
: string
| 1234567.8912
< row
: string
| dump_pf_null
: bool false
: string
| datetime
: int64 8
: int64 23
: int64 3
: null
: string
| NULL
< row
: string
| dump_pf_null
: bool false
: string
| datetime
: int64 8
: int64 23
: int64 3
: null
: string
| N'2020-01-02T03:04:05.007'
< row
: string
| dump_pf_offset
: bool true
: string
| datetimeoffset
: int64 10
: int64 34
: int64 7
: null
: string
| N'2020-01-02T03:04:05.1234567+08:00'
< row
: string
| dump_pf_text
: bool true
: string
| nvarchar
: int64 40
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: string
| N'a''b'
< row
: string
| dump_pf_text
: bool true
: string
| nvarchar
: int64 40
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: string
| N'é'
> query
|
| 		SELECT s.name, f.name
| 		FROM sys.partition_schemes s
| 		INNER JOIN sys.partition_functions f ON f.function_id = s.function_id
| 		WHERE s.is_system = 0
| 		ORDER BY s.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: string
| dump_ps
: string
| dump_pf
< row
: string
| dump_ps_date
: string
| dump_pf_date
> query
|
| 		SELECT s.name, o.name, CONVERT(bit, CASE WHEN o.type = 'V' THEN 1 ELSE 0 END), i.index_id, ISNULL(i.name, ''), ps.name, c.name
| 		FROM sys.indexes i
| 		INNER JOIN sys.objects o ON o.object_id = i.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		LEFT JOIN sys.partition_schemes ps ON ps.data_space_id = i.data_space_id
| 		LEFT JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id AND ic.partition_ordinal = 1
| 		LEFT JOIN sys.columns c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
| 		-- Heaps and rowstore and columnstore indexes: no other index states it.
| 		WHERE s.name IN (N'dbo',N'dump') AND o.type IN ('U', 'V') AND i.type IN (0, 1, 2, 5, 6)
| 			AND EXISTS (SELECT 1 FROM sys.indexes pi INNER JOIN sys.partition_schemes pps ON pps.data_space_id = pi.data_space_id WHERE pi.object_id = i.object_id)
| 		ORDER BY s.name, o.name, i.index_id
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "BIT"
< column "index_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: string
| dump
: string
| events
: bool false
: int64 1
: string
| IX_events_id
: string
| dump_ps
: string
| tenant
< row
: string
| dump
: string
| events
: bool false
: int64 2
: string
| IX_events_aligned
: string
| dump_ps
: string
| tenant
< row
: string
| dump
: string
| events
: bool false
: int64 3
: string
| IX_events_primary
: null
: null
< row
: string
| dump
: string
| partitioned_keys
: bool false
: int64 1
: string
| PK_partitioned_keys
: null
: null
< row
: string
| dump
: string
| partitioned_keys
: bool false
: int64 2
: string
| UQ_partitioned_keys
: null
: null
< row
: string
| dump
: string
| partitioned_keys
: bool false
: int64 3
: string
| IX_partitioned_keys
: string
| dump_ps
: string
| tenant
< row
: string
| dump
: string
| partitioned_store
: bool false
: int64 1
: string
| CCI_partitioned_store
: string
| dump_ps_date
: string
| at
< row
: string
| dump
: string
| partitioned_view
: bool true
: int64 1
: string
| IX_partitioned_view
: string
| dump_ps
: string
| tenant
< row
: string
| dump
: string
| partitioned_view
: bool true
: int64 2
: string
| IX_partitioned_view_tenant
: string
| dump_ps
: string
| tenant
> query
|
| 	SELECT 
| 		p.major_id AS object_id,
| 		CAST(p.[value] AS nvarchar(4000)) AS comment
| 	FROM sys.extended_properties p
| 	WHERE p.minor_id = 0 AND p.name = 'MS_Description'
| 		AND p.major_id IN (SELECT object_id FROM sys.check_constraints)
< result
< column "object_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 322100188
: string
| no debt
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'dump') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 34099162
: string
| dump
: string
| contacts
< row
: int64 66099276
: string
| dump
: string
| documents
< row
: int64 114099447
: string
| dump
: string
| events
< row
: int64 130099504
: string
| dump
: string
| graph_a_people
< row
: int64 162099618
: string
| dump
: string
| graph_b_knows
< row
: int64 194099732
: string
| dump
: string
| graph_c_likes
< row
: int64 210099789
: string
| dump
: string
| new_table
< row
: int64 226099846
: string
| dump
: string
| parents
< row
: int64 338100245
: string
| dump
: string
| partitioned_keys
< row
: int64 386100416
: string
| dump
: string
| partitioned_store
< row
: int64 402100473
: string
| dump
: string
| stated
< row
: int64 466100701
: string
| dump
: string
| stated_columns
< row
: int64 498100815
: string
| dump
: string
| children
< row
: int64 546100986
: string
| dump
: string
| audits
< row
: int64 2021582240
: string
| dump
: string
| TT_distinct_ids_787EE5A0
< row
: int64 2053582354
: string
| dump
: string
| TT_lines_7A672E12
> query
|
| 	SELECT
| 		ch.parent_object_id,
| 		ch.name,
| 		ch.object_id,
| 		ch.definition,
| 		ch.is_disabled,
| 		ch.is_not_trusted,
| 		ch.is_not_for_replication
| 	FROM sys.check_constraints ch
| 	ORDER BY ch.parent_object_id, ch.name
< result
< column "parent_object_id" "INT"
< column "name" "NVARCHAR"
< column "object_id" "INT"
< column "definition" "NVARCHAR"
< column "is_disabled" "BIT"
< column "is_not_trusted" "BIT"
< column "is_not_for_replication" "BIT"
< row
: int64 226099846
: string
| CK_parents_balance
: int64 322100188
: string
| ([balance]>=(0))
: bool false
: bool false
: bool false
< row
: int64 546100986
: string
| CK_audits_child
: int64 642101328
: string
| ([child_id]>(0))
: bool true
: bool true
: bool false
< row
: int64 546100986
: string
| CK_audits_nfr
: int64 594101157
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 546100986
: string
| CK_audits_parent
: int64 658101385
: string
| ([parent_id]>(0))
: bool false
: bool true
: bool false
< row
: int64 2053582354
: string
| CK__TT_lines_7A__qty__standin51
: int64 2117582582
: string
| ([qty]>=(0))
: bool false
: bool false
: bool false
> query
|
| 	SELECT 
| 		p.major_id AS object_id,
| 		CAST(p.[value] AS nvarchar(4000)) AS comment
| 	FROM sys.extended_properties p
| 	WHERE p.minor_id = 0 AND p.name = 'MS_Description'
| 		AND p.major_id IN (SELECT object_id FROM sys.foreign_keys)
< result
< column "object_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 530100929
: string
| owned by a parent
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 		o.name AS table_name,
| 		fk.object_id,
| 		fk.name,
| 		OBJECT_SCHEMA_NAME(fk.referenced_object_id) AS referenced_schema,
| 		OBJECT_NAME(fk.referenced_object_id) AS referenced_table,
| 		fk.delete_referential_action,
| 		fk.update_referential_action,
| 		fk.is_disabled,
| 		fk.is_not_trusted,
| 		fk.is_not_for_replication,
| 		pc.name AS parent_column,
| 		rc.name AS referenced_column
| 	FROM sys.foreign_keys fk
| 	INNER JOIN sys.foreign_key_columns fkc ON fkc.constraint_object_id = fk.object_id
| 	INNER JOIN sys.objects o ON o.object_id = fk.parent_object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 	INNER JOIN sys.all_columns pc ON pc.object_id = fkc.parent_object_id AND pc.column_id = fkc.parent_column_id
| 	INNER JOIN sys.all_columns rc ON rc.object_id = fkc.referenced_object_id AND rc.column_id = fkc.referenced_column_id
| 	WHERE s.name in (N'dbo',N'dump')
| 	ORDER BY s.name ASC, o.object_id ASC, fk.object_id ASC, fkc.constraint_column_id ASC
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "object_id" "INT"
< column "name" "NVARCHAR"
< column "referenced_schema" "NVARCHAR"
< column "referenced_table" "NVARCHAR"
< column "delete_referential_action" "TINYINT"
< column "update_referential_action" "TINYINT"
< column "is_disabled" "BIT"
< column "is_not_trusted" "BIT"
< column "is_not_for_replication" "BIT"
< column "parent_column" "NVARCHAR"
< column "referenced_column" "NVARCHAR"
< row
: string
| dump
: string
| children
: int64 530100929
: string
| FK_children_parents
: string
| dump
: string
| parents
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| parent_id
: string
| id
< row
: string
| dump
: string
| audits
: int64 610101214
: string
| FK_audits_children
: string
| dump
: string
| children
: int64 0
: int64 0
: bool true
: bool true
: bool true
: string
| child_id
: string
| id
< row
: string
| dump
: string
| audits
: int64 626101271
: string
| FK_audits_parents
: string
| dump
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| parent_id
: string
| id
> query
|
| 		SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 		FROM sys.all_objects o
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		WHERE o.type = 'U'
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 -463397375
: string
| sys
: string
| trace_xe_action_map
< row
: int64 -319884821
: string
| sys
: string
| trace_xe_event_map
< row
: int64 34099162
: string
| dump
: string
| contacts
< row
: int64 66099276
: string
| dump
: string
| documents
< row
: int64 114099447
: string
| dump
: string
| events
< row
: int64 130099504
: string
| dump
: string
| graph_a_people
< row
: int64 162099618
: string
| dump
: string
| graph_b_knows
< row
: int64 194099732
: string
| dump
: string
| graph_c_likes
< row
: int64 210099789
: string
| dump
: string
| new_table
< row
: int64 226099846
: string
| dump
: string
| parents
< row
: int64 338100245
: string
| dump
: string
| partitioned_keys
< row
: int64 386100416
: string
| dump
: string
| partitioned_store
< row
: int64 402100473
: string
| dump
: string
| stated
< row
: int64 466100701
: string
| dump
: string
| stated_columns
< row
: int64 498100815
: string
| dump
: string
| children
< row
: int64 546100986
: string
| dump
: string
| audits
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
< row
: int64 2099048
: string
| sequence note
< row
: int64 226099846
: string
| parent rows
< row
: int64 242099903
: string
| parent key
< row
: int64 258099960
: string
| unique name
< row
: int64 322100188
: string
| no debt
< row
: int64 530100929
: string
| owned by a parent
< row
: int64 770101784
: string
| view note
< row
: int64 802101898
: string
| insert hook
< row
: int64 882102183
: string
| function note
< row
: int64 978102525
: string
| procedure note
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'dump')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 34099162
: int64 0
< row
: int64 66099276
: int64 0
< row
: int64 114099447
: int64 0
< row
: int64 130099504
: int64 0
< row
: int64 162099618
: int64 0
< row
: int64 194099732
: int64 0
< row
: int64 210099789
: int64 0
< row
: int64 226099846
: int64 0
< row
: int64 338100245
: int64 0
< row
: int64 386100416
: int64 0
< row
: int64 402100473
: int64 0
< row
: int64 466100701
: int64 0
< row
: int64 498100815
: int64 0
< row
: int64 546100986
: int64 0
> query
|
| 		SELECT
| 			t.object_id,
| 			COL_NAME(p.object_id, p.start_column_id),
| 			COL_NAME(p.object_id, p.end_column_id),
| 			t.temporal_type,
| 			OBJECT_SCHEMA_NAME(t.history_table_id),
| 			OBJECT_NAME(t.history_table_id),
| 			t.history_retention_period, t.history_retention_period_unit_desc
| 		FROM sys.periods p
| 		INNER JOIN sys.tables t ON t.object_id = p.object_id
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "temporal_type" "TINYINT"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "history_retention_period" "INT"
< column "history_retention_period_unit_desc" "NVARCHAR"
> query
|
| 		SELECT ec.parent_object_id, QUOTENAME(ec.name), ec.is_disabled, ec.is_not_trusted, ec.delete_referential_action_desc,
| 			STUFF((
| 				SELECT ', ' + QUOTENAME(OBJECT_SCHEMA_NAME(c.from_object_id)) + '.' + QUOTENAME(OBJECT_NAME(c.from_object_id))
| 					+ ' TO ' + QUOTENAME(OBJECT_SCHEMA_NAME(c.to_object_id)) + '.' + QUOTENAME(OBJECT_NAME(c.to_object_id))
| 				FROM sys.edge_constraint_clauses c
| 				WHERE c.object_id = ec.object_id
| 				ORDER BY c.clause_number
| 				FOR XML PATH(''), TYPE).value('.', 'nvarchar(max)'), 1, 2, '')
| 		FROM sys.edge_constraints ec
| 		ORDER BY ec.parent_object_id, ec.name
< result
< column "parent_object_id" "INT"
< column "" "NVARCHAR"
< column "is_disabled" "BIT"
< column "is_not_trusted" "BIT"
< column "delete_referential_action_desc" "NVARCHAR"
< column "" "NVARCHAR"
< row
: int64 162099618
: string
| [EC_knows]
: bool false
: bool false
: string
| CASCADE
: string
| [dump].[graph_a_people] TO [dump].[graph_a_people]
< row
: int64 194099732
: string
| [EC_likes]
: bool true
: bool true
: string
| NO_ACTION
: string
| [dump].[graph_a_people] TO [dump].[graph_a_people]
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name,
| 			t.lock_escalation_desc,
| 			CASE WHEN t.is_node = 1 THEN 'AS NODE' WHEN t.is_edge = 1 THEN 'AS EDGE' ELSE '' END
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< column "lock_escalation_desc" "NVARCHAR"
< column "" "VARCHAR"
< row
: int64 546100986
: string
| dump
: string
| audits
: string
| TABLE
: string
|
< row
: int64 498100815
: string
| dump
: string
| children
: string
| TABLE
: string
|
< row
: int64 34099162
: string
| dump
: string
| contacts
: string
| TABLE
: string
|
< row
: int64 66099276
: string
| dump
: string
| documents
: string
| TABLE
: string
|
< row
: int64 114099447
: string
| dump
: string
| events
: string
| TABLE
: string
|
< row
: int64 130099504
: string
| dump
: string
| graph_a_people
: string
| TABLE
: string
| AS NODE
< row
: int64 162099618
: string
| dump
: string
| graph_b_knows
: string
| TABLE
: string
| AS EDGE
< row
: int64 194099732
: string
| dump
: string
| graph_c_likes
: string
| TABLE
: string
| AS EDGE
< row
: int64 210099789
: string
| dump
: string
| new_table
: string
| TABLE
: string
|
< row
: int64 226099846
: string
| dump
: string
| parents
: string
| TABLE
: string
|
< row
: int64 338100245
: string
| dump
: string
| partitioned_keys
: string
| TABLE
: string
|
< row
: int64 386100416
: string
| dump
: string
| partitioned_store
: string
| TABLE
: string
|
< row
: int64 402100473
: string
| dump
: string
| stated
: string
| DISABLE
: string
|
< row
: int64 466100701
: string
| dump
: string
| stated_columns
: string
| TABLE
: string
|
> query
|
| 	SELECT
| 		s.name,
| 		t.name,
| 		t.is_table_type,
| 		TYPE_NAME(t.system_type_id),
| 		t.max_length,
| 		t.precision,
| 		t.scale,
| 		t.is_nullable,
| 		OBJECT_NAME(tt.type_table_object_id)
| 	FROM sys.types t
| 	INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 	LEFT JOIN sys.table_types tt ON tt.user_type_id = t.user_type_id
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'dump')
| 	ORDER BY s.name, t.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "is_table_type" "BIT"
< column "" "NVARCHAR"
< column "max_length" "SMALLINT"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "is_nullable" "BIT"
< column "" "NVARCHAR"
< row
: string
| dump
: string
| distinct_ids
: bool true
: string
| table type
: int64 -1
: int64 0
: int64 0
: bool false
: string
| TT_distinct_ids_787EE5A0
< row
: string
| dump
: string
| lines
: bool true
: string
| table type
: int64 -1
: int64 0
: int64 0
: bool false
: string
| TT_lines_7A672E12
< row
: string
| dump
: string
| phone
: bool false
: string
| varchar
: int64 20
: int64 0
: int64 0
: bool false
: null
< row
: string
| dump
: string
| ratio
: bool false
: string
| real
: int64 4
: int64 24
: int64 0
: bool true
: null
< row
: string
| dump
: string
| ticket
: bool false
: string
| int
: int64 4
: int64 10
: int64 0
: bool true
: null
> query
|
| 	SELECT 
| 		ep.major_id AS object_id,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM sys.extended_properties ep
| 	WHERE ep.minor_id = 0 AND ep.class = 1 AND ep.name = 'MS_Description'
| 		AND ep.major_id IN (SELECT object_id FROM sys.views)
< result
< column "object_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 770101784
: string
| view note
> query
|
| 		SELECT
| 			SCHEMA_NAME(v.schema_id) AS schema_name,
| 			v.name AS view_name,
| 			v.object_id,
| 			m.definition,
| 			m.is_schema_bound,
| 			v.has_opaque_metadata,
| 			v.with_check_option,
| 			m.uses_ansi_nulls,
| 			m.uses_quoted_identifier
| 		FROM sys.views v
| 		INNER JOIN sys.sql_modules m ON v.object_id = m.object_id
| 		ORDER BY schema_name, view_name;
< result
< column "schema_name" "NVARCHAR"
< column "view_name" "NVARCHAR"
< column "object_id" "INT"
< column "definition" "NVARCHAR"
< column "is_schema_bound" "BIT"
< column "has_opaque_metadata" "BIT"
< column "with_check_option" "BIT"
< column "uses_ansi_nulls" "BIT"
< column "uses_quoted_identifier" "BIT"
< row
: string
| dump
: string
| new_view
: int64 706101556
: string
| CREATE VIEW [dump].[new_view]
| AS
| SELECT [id] FROM [dump].[parents]
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dump
: string
| partitioned_view
: int64 722101613
: string
| CREATE VIEW [dump].[partitioned_view]
| WITH SCHEMABINDING
| AS
| SELECT [id], [tenant] FROM [dump].[partitioned_keys]
: bool true
: bool false
: bool false
: bool true
: bool true
< row
: string
| dump
: string
| quoted_view
: int64 738101670
: string
| CREATE VIEW [dump].[quoted_view]
| AS
| SELECT "a b" AS [x]
: bool false
: bool false
: bool false
: bool false
: bool false
< row
: string
| dump
: string
| v_clauses
: int64 754101727
: string
| CREATE VIEW [dump].[v_clauses] ([parent id], [as])
| WITH SCHEMABINDING, VIEW_METADATA
| AS
| -- only the named
| SELECT [id], [name] FROM [dump].[parents] WHERE [name] IS NOT NULL
| WITH CHECK OPTION
: bool true
: bool true
: bool true
: bool true
: bool true
< row
: string
| dump
: string
| v_parents
: int64 770101784
: string
| CREATE VIEW [dump].[v_parents]
| AS
| SELECT [id], [name] FROM [dump].[parents]
: bool false
: bool false
: bool false
: bool true
: bool true
> query
|
| 	SELECT
| 		s.name,
| 		seq.name,
| 		CASE WHEN tp.is_user_defined = 1 THEN QUOTENAME(SCHEMA_NAME(tp.schema_id)) + '.' + QUOTENAME(tp.name) ELSE tp.name END,
| 		seq.precision,
| 		seq.scale,
| 		CAST(seq.start_value AS NVARCHAR(MAX)) AS start_value,
| 		CAST(seq.increment AS NVARCHAR(MAX)) AS increment,
| 		CAST(seq.minimum_value AS NVARCHAR(MAX)) AS minimum_value,
| 		CAST(seq.maximum_value AS NVARCHAR(MAX)) AS maximum_value,
| 		seq.is_cycling,
| 		CASE WHEN seq.is_cached = 0 THEN N'NO CACHE' ELSE CAST(seq.cache_size AS NVARCHAR(MAX)) END AS cache_size,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM
| 		sys.sequences seq
| 	INNER JOIN
| 		sys.schemas s ON s.schema_id = seq.schema_id
| 	INNER JOIN
| 		sys.types tp ON tp.user_type_id = seq.user_type_id
| 	LEFT JOIN sys.extended_properties ep ON ep.major_id = seq.object_id 
| 		AND ep.minor_id = 0 
| 		AND ep.class = 1 
| 		AND ep.name = 'MS_Description'
| 	ORDER BY s.name, seq.name;
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "precision" "TINYINT"
< column "scale" "TINYINT"
< column "start_value" "NVARCHAR"
< column "increment" "NVARCHAR"
< column "minimum_value" "NVARCHAR"
< column "maximum_value" "NVARCHAR"
< column "is_cycling" "BIT"
< column "cache_size" "NVARCHAR"
< column "comment" "NVARCHAR"
< row
: string
| dump
: string
| decimal_s
: string
| decimal
: int64 38
: int64 0
: string
| 1
: string
| 1
: string
| -99999999999999999999999999999999999999
: string
| 99999999999999999999999999999999999999
: bool false
: null
: null
< row
: string
| dump
: string
| s
: string
| int
: int64 10
: int64 0
: string
| 10
: string
| 5
: string
| 1
: string
| 1000
: bool false
: string
| 20
: string
| sequence note
< row
: string
| dump
: string
| ticket_s
: string
| [dump].[ticket]
: int64 10
: int64 0
: string
| 1
: string
| 1
: string
| -2147483648
: string
| 2147483647
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment,
| 		asm.uses_ansi_nulls,
| 		asm.uses_quoted_identifier
| 	FROM sys.all_objects ao
|         INNER JOIN sys.all_sql_modules asm ON asm.object_id = ao.object_id
| 		LEFT JOIN sys.extended_properties ep ON ep.major_id = ao.object_id 
| 			AND ep.minor_id = 0 
| 			AND ep.class = 1 
| 			AND ep.name = 'MS_Description'
| 	WHERE ao.type IN ('FN', 'IF', 'TF')
| 		AND ao.is_ms_shipped = 0 AND
| 		(
| 			SELECT major_id
| 			FROM sys.extended_properties
| 			WHERE major_id = ao.object_id
| 				AND minor_id = 0
| 				AND class = 1
| 				AND name = 'microsoft_database_tools_support'
| 		) IS NULL
| 	ORDER BY schema_name, func_name;
< result
< column "schema_name" "NVARCHAR"
< column "func_name" "NVARCHAR"
< column "definition" "NVARCHAR"
< column "comment" "NVARCHAR"
< column "uses_ansi_nulls" "BIT"
< column "uses_quoted_identifier" "BIT"
< row
: string
| dump
: string
| fn_name
: string
| CREATE FUNCTION [dump].[fn_name] (@id INT) RETURNS NVARCHAR(100) AS
| BEGIN
| 	RETURN (SELECT [name] FROM [dump].[parents] WHERE [id] = @id);
| END;
: string
| function note
: bool true
: bool true
< row
: string
| dump
: string
| new_function
: string
| /* the old_function VIEW */ CREATE FUNCTION [dump].[new_function] () RETURNS INT AS BEGIN RETURN 1; END;
: null
: bool true
: bool true
< row
: string
| dump
: string
| quoted_function
: string
| CREATE FUNCTION [dump].[quoted_function] () RETURNS VARCHAR(10) AS BEGIN RETURN "it's"; END;
: null
: bool false
: bool false
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment,
| 		asm.uses_ansi_nulls,
| 		asm.uses_quoted_identifier
| 	FROM sys.all_objects ao
|         INNER JOIN sys.all_sql_modules asm ON asm.object_id = ao.object_id
| 		LEFT JOIN sys.extended_properties ep ON ep.major_id = ao.object_id
| 			AND ep.minor_id = 0
| 			AND ep.class = 1
| 			AND ep.name = 'MS_Description'
| 	WHERE ao.type IN ('P', 'RF')
| 		AND ao.is_ms_shipped = 0 AND
| 		(
| 			SELECT major_id
| 			FROM sys.extended_properties
| 			WHERE major_id = ao.object_id
| 				AND minor_id = 0
| 				AND class = 1
| 				AND name = 'microsoft_database_tools_support'
| 		) IS NULL
| 	ORDER BY schema_name, procedure_name;
< result
< column "schema_name" "NVARCHAR"
< column "procedure_name" "NVARCHAR"
< column "definition" "NVARCHAR"
< column "comment" "NVARCHAR"
< column "uses_ansi_nulls" "BIT"
< column "uses_quoted_identifier" "BIT"
< row
: string
| dump
: string
| new_proc
: string
| CREATE PROC [dump].[new_proc] AS SELECT 1;
: null
: bool true
: bool true
< row
: string
| dump
: string
| quoted_procedure
: string
| CREATE PROCEDURE [dump].[quoted_procedure] @x INT AS IF @x = NULL SELECT "a;b" AS [x];
: null
: bool false
: bool false
< row
: string
| dump
: string
| sp_lines
: string
| CREATE PROCEDURE [dump].[sp_lines] @phone [dump].[phone], @lines [dump].[lines] READONLY AS
| SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
: null
: bool true
: bool true
< row
: string
| dump
: string
| sp_parents
: string
| CREATE PROCEDURE [dump].[sp_parents] AS
| BEGIN
| 	SELECT [id], [name] FROM [dump].[parents];
| END;
: string
| procedure note
: bool true
: bool true
> query
|
| 	SELECT 
| 		ep.major_id AS object_id,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
| 	FROM sys.extended_properties ep
| 	WHERE ep.minor_id = 0 AND ep.class = 1 AND ep.name = 'MS_Description'
| 		AND ep.major_id IN (SELECT object_id FROM sys.triggers WHERE is_ms_shipped = 0)
< result
< column "object_id" "INT"
< column "comment" "NVARCHAR"
< row
: int64 802101898
: string
| insert hook
> query
|
| SELECT
|     st.object_id,
|     st.name,
|     STUFF((
|         SELECT ',' + te.type_desc
|         FROM sys.trigger_events AS te
|         WHERE te.object_id = st.object_id
|         FOR XML PATH('')
|     ), 1, 1, '') AS events,
|     CASE WHEN st.is_instead_of_trigger = 1 THEN 'INSTEAD OF' ELSE 'AFTER' END AS timing,
|     ssm.definition AS body,
| so.name AS parentName,
| ss.name AS schemaName,
| so.type AS objectType,
| st.is_disabled,
| ssm.uses_ansi_nulls,
| ssm.uses_quoted_identifier,
| STUFF((
|     SELECT CASE WHEN te.is_first = 1 THEN ',FIRST ' + te.type_desc ELSE '' END + CASE WHEN te.is_last = 1 THEN ',LAST ' + te.type_desc ELSE '' END
|     FROM sys.trigger_events AS te
|     WHERE te.object_id = st.object_id
|     ORDER BY te.type
|     FOR XML PATH('')
| ), 1, 1, '') AS firing_order
| FROM sys.triggers AS st
| JOIN sys.sql_modules AS ssm ON st.object_id = ssm.object_id
| JOIN sys.objects AS so ON st.parent_id = so.object_id
| JOIN sys.schemas AS ss ON so.schema_id = ss.schema_id
| WHERE st.is_ms_shipped = 0 AND st.parent_id <> 0 AND so.type IN ('U', 'V')
| ORDER BY st.name;
|
< result
< column "object_id" "INT"
< column "name" "NVARCHAR"
< column "events" "NVARCHAR"
< column "timing" "VARCHAR"
< column "body" "NVARCHAR"
< column "parentName" "NVARCHAR"
< column "schemaName" "NVARCHAR"
< column "objectType" "CHAR"
< column "is_disabled" "BIT"
< column "uses_ansi_nulls" "BIT"
< column "uses_quoted_identifier" "BIT"
< column "firing_order" "NVARCHAR"
< row
: int64 866102126
: string
| new view trigger
: string
| INSERT
: string
| INSTEAD OF
: string
| CREATE TRIGGER [dump].[new view trigger] ON [dump].[new_view]
| INSTEAD OF INSERT
| AS
| SET NOCOUNT ON;
: string
| new_view
: string
| dump
: string
| V 
: bool false
: bool true
: bool true
: null
< row
: int64 786101841
: string
| new_trigger
: string
| UPDATE,DELETE
: string
| AFTER
: string
| CREATE TRIGGER [dump].[new_trigger] ON [dump].[new_table]
| WITH EXECUTE AS OWNER
| AFTER UPDATE, DELETE
| NOT FOR REPLICATION
| AS
| SET NOCOUNT ON;
: string
| new_table
: string
| dump
: string
| U 
: bool false
: bool true
: bool true
: null
< row
: int64 834102012
: string
| quoted_trigger
: string
| INSERT,UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [dump].[quoted_trigger] ON [dump].[stated]
| AFTER INSERT, UPDATE
| AS
| PRINT "x";
: string
| stated
: string
| dump
: string
| U 
: bool false
: bool false
: bool false
: string
| FIRST UPDATE
< row
: int64 850102069
: string
| stated_last
: string
| UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [dump].[stated_last] ON [dump].[stated]
| AFTER UPDATE
| AS
| SET NOCOUNT ON;
: string
| stated
: string
| dump
: string
| U 
: bool false
: bool true
: bool true
: string
| LAST UPDATE
< row
: int64 802101898
: string
| trg_parents
: string
| INSERT
: string
| AFTER
: string
| CREATE TRIGGER [dump].[trg_parents] ON [dump].[parents]
| AFTER INSERT
| AS
| BEGIN
| 	SET NOCOUNT ON;
| END
: string
| parents
: string
| dump
: string
| U 
: bool false
: bool true
: bool true
: null
< row
: int64 818101955
: string
| trg_parents_off
: string
| UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [dump].[trg_parents_off] ON [dump].[parents]
| AFTER UPDATE
| AS
| BEGIN
| 	SET NOCOUNT ON;
| END
: string
| parents
: string
| dump
: string
| U 
: bool true
: bool true
: bool true
: null
> query
|
| 		SELECT
| 			SCHEMA_NAME(schema_id),
| 			name,
| 			PARSENAME(base_object_name, 4),
| 			PARSENAME(base_object_name, 3),
| 			PARSENAME(base_object_name, 2),
| 			PARSENAME(base_object_name, 1)
| 		FROM sys.synonyms
| 		ORDER BY SCHEMA_NAME(schema_id), name
< result
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
> query
| SELECT SCHEMA_NAME(), CONVERT(nvarchar(128), DATABASEPROPERTYEX(DB_NAME(), 'Collation')),
| 	CONVERT(int, COLLATIONPROPERTY((SELECT collation_name FROM sys.system_columns WHERE object_id = OBJECT_ID('sys.objects') AND name = 'name'), 'ComparisonStyle')) & 1
< result
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "INT"
< row
: string
| dbo
: string
| SQL_Latin1_General_CP1_CI_AS
: int64 1
> commit
< ok
