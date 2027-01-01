-- pin: default mcr.microsoft.com/mssql/server:2022-CU27-GDR1-ubuntu-22.04 sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718 16.0.4305.5
-- pin: mssql2019 mcr.microsoft.com/mssql/server:2019-CU32-GDR14-ubuntu-20.04 sha256:e3c2c8911e8f28802fc739927755be889bb28576442a639275f2cf6c4a3dce5e 15.0.4520.7

== TestPortableStatements/2019 mssql2019#1
> query
| SELECT SERVERPROPERTY('productversion'), @@VERSION, CONVERT(int, COLLATIONPROPERTY(CONVERT(nvarchar(128), SERVERPROPERTY('Collation')), 'ComparisonStyle')) & 1
< result
< column "" "SQL_VARIANT"
< column "" "NVARCHAR"
< column "" "INT"
< row
: string
| 15.0.4520.7
: string
| Microsoft SQL Server 2019 (RTM-CU32-GDR) (KB5136060) - 15.0.4520.7 (X64) 
| 	Dec  2 2026 22:38:00 
| 	Copyright (C) 2019 Microsoft Corporation
| 	Developer Edition (64-bit) on Linux (Ubuntu 20.04.6 LTS) <X64>
: int64 1
> query
| SELECT name, collation_name FROM sys.databases WHERE name NOT IN ('master', 'model', 'msdb', 'tempdb', 'rdscore') ORDER BY name
< result
< column "name" "NVARCHAR"
< column "collation_name" "NVARCHAR"
< row
: string
| omni_TestPortableStatements
: string
| SQL_Latin1_General_CP1_CI_AS

== TestPortableStatements/2019 mssql2019#2
> exec
| CREATE SCHEMA app;
< ok 0 -
> exec
| CREATE TABLE app.accounts (
| 	id BIGINT IDENTITY(1, 2) NOT NULL,
| 	email NVARCHAR(190) NOT NULL,
| 	bio NVARCHAR(MAX) NULL,
| 	status VARCHAR(10) NOT NULL CONSTRAINT df_accounts_status DEFAULT 'open',
| 	balance DECIMAL(12, 4) NOT NULL CONSTRAINT df_accounts_balance DEFAULT 0.0000,
| 	flags VARBINARY(16) NULL,
| 	token UNIQUEIDENTIFIER NULL,
| 	created_at DATETIME2(3) NOT NULL CONSTRAINT df_accounts_created DEFAULT SYSUTCDATETIME(),
| 	offset_at DATETIMEOFFSET(0) NULL,
| 	xml_doc XML NULL,
| 	updated_at DATETIME2(3) NULL,
| 	email_lower AS LOWER(email) PERSISTED,
| 	PRIMARY KEY (id),
| 	CONSTRAINT uk_accounts_email UNIQUE (email),
| 	CONSTRAINT chk_accounts_balance CHECK (balance >= 0)
| );
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'customer accounts', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts';
< ok 2 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'owner''s note', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts', @level2type = N'COLUMN', @level2name = N'bio';
< ok 2 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'balance never negative', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts', @level2type = N'CONSTRAINT', @level2name = N'chk_accounts_balance';
< ok 2 -
> exec
| CREATE INDEX idx_accounts_status ON app.accounts (status) INCLUDE (email) WHERE status = 'open';
< ok 0 -
> exec
| CREATE PRIMARY XML INDEX pxml_accounts_doc ON app.accounts (xml_doc);
< ok 0 -
> exec
| CREATE TABLE app.orders (
| 	id BIGINT IDENTITY NOT NULL PRIMARY KEY,
| 	account_id BIGINT NOT NULL CONSTRAINT fk_orders_account REFERENCES app.accounts (id) ON DELETE CASCADE,
| 	total INT NOT NULL,
| 	note NVARCHAR(100) NULL,
| 	row_guid UNIQUEIDENTIFIER ROWGUIDCOL NULL
| );
< ok 0 -
> exec
| ALTER TABLE app.orders WITH NOCHECK ADD CONSTRAINT chk_orders_total CHECK (total >= 0);
< ok 0 -
> exec
| ALTER TABLE app.orders ADD CONSTRAINT chk_orders_note CHECK NOT FOR REPLICATION (note <> N'');
< ok 0 -
> exec
| ALTER TABLE app.orders NOCHECK CONSTRAINT fk_orders_account;
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'an order belongs to an account', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'orders', @level2type = N'CONSTRAINT', @level2name = N'fk_orders_account';
< ok 2 -
> exec
| CREATE TABLE app.metrics (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	CONSTRAINT pk_metrics PRIMARY KEY (ts)
| );
< ok 0 -
> exec
| CREATE NONCLUSTERED COLUMNSTORE INDEX ncc_metrics ON app.metrics (ts, val);
< ok 0 -
> exec
| CREATE SEQUENCE app.seq_orders AS BIGINT START WITH 10 INCREMENT BY 2 MINVALUE 1 MAXVALUE 10000 CYCLE CACHE 50;
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'order sequence', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'SEQUENCE', @level1name = N'seq_orders';
< ok 2 -
> exec
| CREATE VIEW app.v_open_accounts AS
| 	SELECT id AS acct_id, email AS acct_email FROM app.accounts WHERE status = 'open';
< ok 0 -
> exec
| CREATE FUNCTION app.fn_format_tag (@prefix NVARCHAR(16), @id BIGINT) RETURNS NVARCHAR(64) AS
| BEGIN
| 	RETURN @prefix + N'-' + CAST(@id AS NVARCHAR(20));
| END;
< ok 0 -
> exec
| CREATE FUNCTION app.fn_orders_of (@account BIGINT) RETURNS TABLE AS
| 	RETURN (SELECT id, total FROM app.orders WHERE account_id = @account);
< ok 0 -
> exec
| CREATE PROCEDURE app.sp_order_total @id BIGINT, @total INT OUTPUT AS
| BEGIN
| 	SELECT @total = total FROM app.orders WHERE id = @id;
| END;
< ok 0 -
> exec
| CREATE PROCEDURE app.sp_account_orders @account BIGINT AS
| BEGIN
| 	SELECT id, total FROM app.orders WHERE account_id = @account;
| 	SELECT COUNT(*) AS n FROM app.orders WHERE account_id = @account;
| END;
< ok 0 -
> exec
| CREATE TRIGGER app.trg_open_accounts_io ON app.v_open_accounts INSTEAD OF INSERT AS
| BEGIN
| 	SET NOCOUNT ON;
| END;
< ok 0 -
> exec
| CREATE TYPE app.big_id FROM BIGINT NOT NULL;
< ok 0 -
> exec
| CREATE SEQUENCE app.seq_alias AS app.big_id START WITH 1 INCREMENT BY 1;
< ok 0 -
> exec
| CREATE SEQUENCE app.seq_decimal AS DECIMAL(38, 0) START WITH 1 INCREMENT BY 1;
< ok 0 -
> exec
| CREATE TRIGGER app.trg_orders_bi ON app.orders AFTER INSERT AS
| BEGIN
| 	UPDATE app.orders SET total = 0 WHERE total < 0 AND id IN (SELECT id FROM inserted);
| END;
< ok 0 -
> exec
| CREATE SYNONYM app.syn_accounts FOR app.accounts;
< ok 0 -
> exec
| CREATE TABLE app.prices_history (
| 	id INT NOT NULL,
| 	amount DECIMAL(10, 2) NOT NULL,
| 	valid_from DATETIME2(3) NOT NULL,
| 	valid_to DATETIME2(3) NOT NULL
| );
< ok 0 -
> exec
| CREATE CLUSTERED INDEX ix_prices_history ON app.prices_history (valid_to, valid_from) WITH (DATA_COMPRESSION = PAGE);
< ok 0 -
> exec
| CREATE TABLE app.prices (
| 	id INT NOT NULL CONSTRAINT pk_prices PRIMARY KEY CLUSTERED WITH (DATA_COMPRESSION = ROW),
| 	amount DECIMAL(10, 2) NOT NULL,
| 	valid_from DATETIME2(3) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
| 	valid_to DATETIME2(3) GENERATED ALWAYS AS ROW END NOT NULL,
| 	PERIOD FOR SYSTEM_TIME (valid_from, valid_to)
| ) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = app.prices_history, HISTORY_RETENTION_PERIOD = 6 MONTHS));
< ok 0 -
> exec
| CREATE INDEX ix_prices_amount ON app.prices (amount) WITH (DATA_COMPRESSION = PAGE);
< ok 0 -
> exec
| CREATE TABLE app.events (id INT NULL, note VARCHAR(20) SPARSE NULL);
< ok 0 -
> exec
| CREATE TABLE app.event_archive (id INT NULL) WITH (DATA_COMPRESSION = PAGE);
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'application objects', @level0type = N'SCHEMA', @level0name = N'app';
< ok 2 -
> exec
| CREATE TRIGGER app.trg_orders_off ON app.orders AFTER DELETE AS
| BEGIN
| 	SET NOCOUNT ON;
| END;
< ok 0 -
> exec
| DISABLE TRIGGER app.trg_orders_off ON app.orders;
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'kept while disabled', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'orders', @level2type = N'TRIGGER', @level2name = N'trg_orders_off';
< ok 2 -
> exec
| CREATE TYPE app.phone FROM VARCHAR(20) NOT NULL;
< ok 0 -
> exec
| CREATE TYPE app.line_items AS TABLE (
| 	id INT NOT NULL PRIMARY KEY NONCLUSTERED,
| 	phone app.phone,
| 	qty DECIMAL(10, 2) DEFAULT (0) CHECK (qty >= 0),
| 	INDEX ix_line_items_phone (phone)
| );
< ok 0 -
> exec
| CREATE TABLE app.contacts (id INT NOT NULL PRIMARY KEY, phone app.phone, fax app.phone NULL);
< ok 0 -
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
> exec
| -- What mssql/catalog's fidelity cases and this package's spatial index test
| -- hold that testdata/corpus.sql and testdata/dump/corpus.sql do not: functions
| -- a default calls, one bound to a table, an indexed view, temporal tables with
| -- a period read through a view, a clustered columnstore index, foreign keys
| -- across schemas, and spatial indexes. All of it is SQL Server 2019's.
| CREATE SCHEMA [fid_trans_fn];
< ok 0 -
> exec
| CREATE FUNCTION [fid_trans_fn].[inner_value]()
| RETURNS INT
| AS
| BEGIN
|     RETURN 1
| END
< ok 0 -
> exec
| CREATE FUNCTION [fid_trans_fn].[outer_value]()
| RETURNS INT
| AS
| BEGIN
|     RETURN [fid_trans_fn].[inner_value]()
| END
< ok 0 -
> exec
| CREATE TABLE [fid_trans_fn].[items] (
|     [id] INT NOT NULL,
|     [v] INT NOT NULL CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()),
|     CONSTRAINT [PK_items] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE SCHEMA [fid_sb_fn];
< ok 0 -
> exec
| CREATE TABLE [fid_sb_fn].[lookup] (
|     [id] INT NOT NULL,
|     CONSTRAINT [PK_lookup] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE FUNCTION [fid_sb_fn].[lookup_value]()
| RETURNS INT
| WITH SCHEMABINDING
| AS
| BEGIN
|     RETURN (SELECT ISNULL(MAX([id]), 0) FROM [fid_sb_fn].[lookup])
| END
< ok 0 -
> exec
| CREATE TABLE [fid_sb_fn].[items] (
|     [id] INT NOT NULL,
|     [v] INT NOT NULL CONSTRAINT [DF_items_v] DEFAULT ([fid_sb_fn].[lookup_value]()),
|     CONSTRAINT [PK_items] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE SCHEMA [fid_iv];
< ok 0 -
> exec
| CREATE TABLE [fid_iv].[orders] (
|     [id] INT NOT NULL,
|     [customer_id] INT NOT NULL,
|     [total] MONEY NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE VIEW [fid_iv].[customer_totals] WITH SCHEMABINDING AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id];
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_customer_totals] ON [fid_iv].[customer_totals] ([customer_id] ASC);
< ok 0 -
> exec
| CREATE NONCLUSTERED INDEX [IX_customer_totals_count] ON [fid_iv].[customer_totals] ([order_count] DESC) INCLUDE ([total]);
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp_hist];
< ok 0 -
> exec
| CREATE TABLE [fid_tmp].[prices] (
|     [id] INT NOT NULL CONSTRAINT [PK_prices] PRIMARY KEY CLUSTERED WITH (DATA_COMPRESSION = ROW),
|     [amount] DECIMAL(10, 2) NOT NULL,
|     [valid_from] DATETIME2(3) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL CONSTRAINT [DF_prices_from] DEFAULT (SYSUTCDATETIME()),
|     [valid_to] DATETIME2(3) GENERATED ALWAYS AS ROW END NOT NULL CONSTRAINT [DF_prices_to] DEFAULT (CONVERT(DATETIME2(3), '9999-12-31 23:59:59.999')),
|     PERIOD FOR SYSTEM_TIME ([valid_from], [valid_to])
| ) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_tmp_hist].[prices], HISTORY_RETENTION_PERIOD = 6 MONTHS));
< ok 0 -
> exec
| CREATE INDEX [IX_prices_amount] ON [fid_tmp].[prices] ([amount]) WITH (DATA_COMPRESSION = PAGE);
< ok 0 -
> exec
| CREATE VIEW [fid_tmp].[prices_all] AS SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL;
< ok 0 -
> exec
| CREATE TABLE [fid_tmp].[slots] (
|     [id] INT NOT NULL CONSTRAINT [PK_slots] PRIMARY KEY,
|     [s] DATETIME2 GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
|     [e] DATETIME2 GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
|     PERIOD FOR SYSTEM_TIME ([s], [e])
| );
< ok 0 -
> exec
| CREATE TABLE [fid_tmp].[facts] ([id] INT NULL, [v] INT NULL);
< ok 0 -
> exec
| CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_tmp].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE TABLE [fid_a].[parents] (
|     [id] INT NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE TABLE [fid_b].[children] (
|     [id] INT NOT NULL,
|     [parent_id] INT NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY ([id]),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON UPDATE CASCADE
| );
< ok 0 -
> exec
| CREATE SCHEMA [geo];
< ok 0 -
> exec
| CREATE TABLE [geo].[locations] (
|     [id] INT IDENTITY(1, 1) NOT NULL CONSTRAINT [PK_locations] PRIMARY KEY,
|     [name] NVARCHAR(200) NOT NULL,
|     [location_point] GEOMETRY NOT NULL,
|     [geo_location] GEOGRAPHY NOT NULL
| );
< ok 0 -
> exec
| CREATE SPATIAL INDEX [idx_location_point] ON [geo].[locations] ([location_point])
| USING GEOMETRY_GRID
| WITH (
|     BOUNDING_BOX = (-180, -90, 180, 90),
|     GRIDS = (LEVEL_1 = MEDIUM, LEVEL_2 = HIGH, LEVEL_3 = MEDIUM, LEVEL_4 = LOW),
|     CELLS_PER_OBJECT = 32,
|     PAD_INDEX = ON,
|     FILLFACTOR = 90
| );
< ok 0 -
> exec
| CREATE SPATIAL INDEX [idx_geo_location] ON [geo].[locations] ([geo_location])
| USING GEOGRAPHY_GRID
| WITH (
|     GRIDS = (LEVEL_1 = LOW, LEVEL_2 = MEDIUM, LEVEL_3 = HIGH, LEVEL_4 = MEDIUM),
|     CELLS_PER_OBJECT = 16
| );
< ok 0 -
> exec
| INSERT INTO dump.parents (name, status, created_at, balance) VALUES (N'a', 'open', '2026-01-01', 1), (N'b', 'open', '2026-01-02', 2), (N'c', 'held', '2026-01-03', 3);
| INSERT INTO dump.children (id, parent_id, status, note) VALUES (1, 1, 'new', N'x'), (2, 2, 'new', NULL), (3, 2, 'old', N'z');
| INSERT INTO app.accounts (email, status, created_at, balance) VALUES (N'a@x', 'open', '2026-01-01', 1), (N'b@x', 'open', '2026-01-02', 2), (N'c@x', 'shut', '2026-01-03', 3);
| INSERT INTO app.orders (account_id, total, note) VALUES (1, 5, N'n1'), (1, 20, N'n2'), (2, 30, N'n3');
| INSERT INTO app.prices (id, amount) VALUES (1, 1.00), (2, 2.00);
| INSERT INTO fid_a.parents (id) VALUES (1), (2);
| INSERT INTO fid_b.children (id, parent_id) VALUES (1, 1), (2, 2);
< ok 18 -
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
| app
: string
| application objects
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
< row
: string
| fid_a
: null
< row
: string
| fid_b
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_tmp
: null
< row
: string
| fid_tmp_hist
: null
< row
: string
| fid_trans_fn
: null
< row
: string
| geo
: null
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
: int64 581577110
: int64 3
: string
| owner's note
< row
: int64 1189579276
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
: int64 226099846
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 322100188
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
< row
: int64 418100530
: string
| (sysutcdatetime())
: string
| DF_prices_from
< row
: int64 434100587
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
< row
: int64 629577281
: string
| ('open')
: string
| df_accounts_status
< row
: int64 645577338
: string
| ((0.0000))
: string
| df_accounts_balance
< row
: int64 661577395
: string
| (sysutcdatetime())
: string
| df_accounts_created
< row
: int64 1125579048
: string
| ((0))
: string
| DF__TT_line_ite__qty__standin1
< row
: int64 1237579447
: string
| ('open')
: string
| DF_parents_status
< row
: int64 1253579504
: string
| (sysutcdatetime())
: string
| DF_parents_created
< row
: int64 1269579561
: string
| ((0))
: string
| DF_parents_balance
< row
: int64 1397580017
: string
| (newsequentialid())
: string
| DF_audits_row_guid
< row
: int64 1797581442
: string
| ((0))
: string
| DF__TT_lines_68__qty__standin2
< row
: int64 2053582354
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
| 	WHERE s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| app
: string
| accounts
: int64 581577110
: int64 1
: string
| id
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
: bool true
: int64 0
: int64 1
: int64 2
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| accounts
: int64 581577110
: int64 2
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 380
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
| app
: string
| accounts
: int64 581577110
: int64 3
: string
| bio
: string
| nvarchar
: bool false
: null
: null
: int64 -1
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
| app
: string
| accounts
: int64 581577110
: int64 4
: string
| status
: string
| varchar
: bool false
: null
: null
: int64 10
: int64 0
: int64 0
: string
| SQL_Latin1_General_CP1_CI_AS
: bool false
: bool false
: int64 629577281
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
| app
: string
| accounts
: int64 581577110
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
: int64 4
: null
: bool false
: bool false
: int64 645577338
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
| app
: string
| accounts
: int64 581577110
: int64 6
: string
| flags
: string
| varbinary
: bool false
: null
: null
: int64 16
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
| app
: string
| accounts
: int64 581577110
: int64 7
: string
| token
: string
| uniqueidentifier
: bool false
: null
: null
: int64 16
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
| app
: string
| accounts
: int64 581577110
: int64 8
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
: int64 661577395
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
| app
: string
| accounts
: int64 581577110
: int64 9
: string
| offset_at
: string
| datetimeoffset
: bool false
: null
: null
: int64 8
: int64 26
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
| app
: string
| accounts
: int64 581577110
: int64 10
: string
| xml_doc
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
| app
: string
| accounts
: int64 581577110
: int64 11
: string
| updated_at
: string
| datetime2
: bool false
: null
: null
: int64 7
: int64 23
: int64 3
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
| app
: string
| accounts
: int64 581577110
: int64 12
: string
| email_lower
: string
| nvarchar
: bool true
: string
| (lower([email]))
: bool true
: int64 380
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
| app
: string
| orders
: int64 709577566
: int64 1
: string
| id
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
| app
: string
| orders
: int64 709577566
: int64 2
: string
| account_id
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
: bool false
: null
: bool false
: null
< row
: string
| app
: string
| orders
: int64 709577566
: int64 3
: string
| total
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
| app
: string
| orders
: int64 709577566
: int64 4
: string
| note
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
| app
: string
| orders
: int64 709577566
: int64 5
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
: bool true
: bool false
: int64 0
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
| app
: string
| metrics
: int64 789577851
: int64 1
: string
| ts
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
| app
: string
| metrics
: int64 789577851
: int64 2
: string
| val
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
: bool false
: null
: bool false
: null
< row
: string
| app
: string
| v_open_accounts
: int64 837578022
: int64 1
: string
| acct_id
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
| app
: string
| v_open_accounts
: int64 837578022
: int64 2
: string
| acct_email
: string
| nvarchar
: bool false
: null
: null
: int64 380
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
| app
: string
| fn_orders_of
: int64 869578136
: int64 1
: string
| id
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
: bool false
: null
: bool false
: null
< row
: string
| app
: string
| fn_orders_of
: int64 869578136
: int64 2
: string
| total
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
| app
: string
| prices_history
: int64 997578592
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
| app
: string
| prices_history
: int64 997578592
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| app
: string
| prices_history
: int64 997578592
: int64 3
: string
| valid_from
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
| app
: string
| prices_history
: int64 997578592
: int64 4
: string
| valid_to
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
| app
: string
| prices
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
| app
: string
| prices
: int64 1013578649
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| app
: string
| prices
: int64 1013578649
: int64 3
: string
| valid_from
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
| app
: string
| prices
: int64 1013578649
: int64 4
: string
| valid_to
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
| app
: string
| events
: int64 1045578763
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
| app
: string
| events
: int64 1045578763
: int64 2
: string
| note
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
| app
: string
| event_archive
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
| app
: string
| TT_line_items_412EB0B6
: int64 1093578934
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
| app
: string
| TT_line_items_412EB0B6
: int64 1093578934
: int64 2
: string
| phone
: string
| [app].[phone]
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
| app
: string
| TT_line_items_412EB0B6
: int64 1093578934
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
: int64 1125579048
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
| app
: string
| contacts
: int64 1157579162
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
| app
: string
| contacts
: int64 1157579162
: int64 2
: string
| phone
: string
| [app].[phone]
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
| app
: string
| contacts
: int64 1157579162
: int64 3
: string
| fax
: string
| [app].[phone]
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
| graph_b_knows
: int64 2099048
: int64 1
: string
| graph_id_00000000000000000000000000000003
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
: int64 2099048
: int64 2
: string
| $edge_id_00000000000000000000000000000004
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
: int64 2099048
: int64 3
: string
| from_obj_id_00000000000000000000000000000005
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
: int64 2099048
: int64 4
: string
| from_id_00000000000000000000000000000006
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
: int64 2099048
: int64 5
: string
| $from_id_00000000000000000000000000000007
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
: int64 2099048
: int64 6
: string
| to_obj_id_00000000000000000000000000000008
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
: int64 2099048
: int64 7
: string
| to_id_00000000000000000000000000000009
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
: int64 2099048
: int64 8
: string
| $to_id_00000000000000000000000000000010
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
: int64 2099048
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
: int64 50099219
: int64 1
: string
| graph_id_00000000000000000000000000000011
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
: int64 50099219
: int64 2
: string
| $edge_id_00000000000000000000000000000012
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
: int64 50099219
: int64 3
: string
| from_obj_id_00000000000000000000000000000013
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
: int64 50099219
: int64 4
: string
| from_id_00000000000000000000000000000014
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
: int64 50099219
: int64 5
: string
| $from_id_00000000000000000000000000000015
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
: int64 50099219
: int64 6
: string
| to_obj_id_00000000000000000000000000000016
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
: int64 50099219
: int64 7
: string
| to_id_00000000000000000000000000000017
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
: int64 50099219
: int64 8
: string
| $to_id_00000000000000000000000000000018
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
: int64 82099333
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
| parents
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
: int64 1189579276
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
: int64 1189579276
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
: int64 1237579447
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
: int64 1189579276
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
: int64 1253579504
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
: int64 1189579276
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
: int64 1269579561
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
: int64 1189579276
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
: int64 1301579675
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
: int64 1301579675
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
: int64 1301579675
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
: int64 1301579675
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
: int64 1349579846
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
: int64 1349579846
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
: int64 1397580017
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
: int64 1349579846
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
: int64 1349579846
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
: int64 1477580302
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
: int64 1477580302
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
: int64 1477580302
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
: int64 1493580359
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
: int64 1493580359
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
: int64 1493580359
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
| partitioned_view
: int64 1541580530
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
: int64 1557580587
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
: int64 1557580587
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
: int64 1573580644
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
: int64 1573580644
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
| v_parents
: int64 1621580815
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
: int64 1637580872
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
: int64 1637580872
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
| TT_lines_68487DD7
: int64 1749581271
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
| TT_lines_68487DD7
: int64 1749581271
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
| TT_lines_68487DD7
: int64 1749581271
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
: int64 1797581442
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
| TT_lines_68487DD7
: int64 1749581271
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
| TT_lines_68487DD7
: int64 1749581271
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
| TT_lines_68487DD7
: int64 1749581271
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
: int64 1829581556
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
: int64 1829581556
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
: int64 1829581556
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
: int64 1893581784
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
: int64 1909581841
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
| TT_distinct_ids_76969D2E
: int64 1989582126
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
| TT_distinct_ids_76969D2E
: int64 1989582126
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
: int64 2021582240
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
: int64 2021582240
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
: int64 2021582240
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
: int64 2053582354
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
: int64 2021582240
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
: int64 2021582240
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
: int64 2021582240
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
: int64 2085582468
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
: int64 2085582468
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
: int64 2117582582
: int64 1
: string
| graph_id_00000000000000000000000000000019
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
: int64 2117582582
: int64 2
: string
| $node_id_00000000000000000000000000000020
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
: int64 2117582582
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
: int64 2117582582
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
| fid_a
: string
| parents
: int64 530100929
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
| fid_b
: string
| children
: int64 562101043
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
| fid_b
: string
| children
: int64 562101043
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
| fid_iv
: string
| orders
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
| fid_iv
: string
| orders
: int64 338100245
: int64 2
: string
| customer_id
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
| fid_iv
: string
| orders
: int64 338100245
: int64 3
: string
| total
: string
| money
: bool false
: null
: null
: int64 8
: int64 19
: int64 4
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
| fid_iv
: string
| customer_totals
: int64 370100359
: int64 1
: string
| customer_id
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
| fid_iv
: string
| customer_totals
: int64 370100359
: int64 2
: string
| order_count
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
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
| fid_iv
: string
| customer_totals
: int64 370100359
: int64 3
: string
| total
: string
| money
: bool false
: null
: null
: int64 8
: int64 19
: int64 4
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
| fid_sb_fn
: string
| lookup
: int64 242099903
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
| fid_sb_fn
: string
| items
: int64 290100074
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
| fid_sb_fn
: string
| items
: int64 290100074
: int64 2
: string
| v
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
: int64 322100188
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
| fid_tmp
: string
| prices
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
| fid_tmp
: string
| prices
: int64 386100416
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| fid_tmp
: string
| prices
: int64 386100416
: int64 3
: string
| valid_from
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
: int64 418100530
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
| fid_tmp
: string
| prices
: int64 386100416
: int64 4
: string
| valid_to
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
: int64 434100587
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
| fid_tmp
: string
| prices_all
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
| fid_tmp
: string
| prices_all
: int64 466100701
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| fid_tmp
: string
| slots
: int64 482100758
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
| fid_tmp
: string
| slots
: int64 482100758
: int64 2
: string
| s
: string
| datetime2
: bool false
: null
: null
: int64 8
: int64 27
: int64 7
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
| fid_tmp
: string
| slots
: int64 482100758
: int64 3
: string
| e
: string
| datetime2
: bool false
: null
: null
: int64 8
: int64 27
: int64 7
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
| fid_tmp
: string
| facts
: int64 514100872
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
| fid_tmp
: string
| facts
: int64 514100872
: int64 2
: string
| v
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
| fid_tmp_hist
: string
| prices
: int64 450100644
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
| fid_tmp_hist
: string
| prices
: int64 450100644
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| fid_tmp_hist
: string
| prices
: int64 450100644
: int64 3
: string
| valid_from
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
| fid_tmp_hist
: string
| prices
: int64 450100644
: int64 4
: string
| valid_to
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
| fid_trans_fn
: string
| items
: int64 194099732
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
| fid_trans_fn
: string
| items
: int64 194099732
: int64 2
: string
| v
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
: int64 226099846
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
| geo
: string
| locations
: int64 610101214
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
| geo
: string
| locations
: int64 610101214
: int64 2
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 400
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
| geo
: string
| locations
: int64 610101214
: int64 3
: string
| location_point
: string
| geometry
: bool false
: null
: null
: int64 -1
: int64 0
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
| geo
: string
| locations
: int64 610101214
: int64 4
: string
| geo_location
: string
| geography
: bool false
: null
: null
: int64 -1
: int64 0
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| app
: string
| accounts
: string
| PK__accounts__standin21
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
| app
: string
| accounts
: string
| uk_accounts_email
: string
| email
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| app
: string
| contacts
: string
| PK__contacts__standin22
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
| app
: string
| metrics
: string
| pk_metrics
: string
| ts
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| app
: string
| orders
: string
| PK__orders__standin23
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
| app
: string
| prices
: string
| pk_prices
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
| app
: string
| TT_line_items_412EB0B6
: string
| PK__TT_line___standin24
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
| PK__document__standin25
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
| TT_distinct_ids_76969D2E
: string
| PK__TT_disti__standin26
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
| TT_lines_68487DD7
: string
| PK__TT_lines__standin27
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
| TT_lines_68487DD7
: string
| UQ__TT_lines__standin28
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
| TT_lines_68487DD7
: string
| UQ__TT_lines__standin28
: string
| qty
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| fid_a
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
: null
< row
: string
| fid_b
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
| CLUSTERED
: null
< row
: string
| fid_iv
: string
| orders
: string
| PK_orders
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
| fid_sb_fn
: string
| items
: string
| PK_items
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
| fid_sb_fn
: string
| lookup
: string
| PK_lookup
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
| fid_tmp
: string
| prices
: string
| PK_prices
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
| fid_tmp
: string
| slots
: string
| PK_slots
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
| fid_trans_fn
: string
| items
: string
| PK_items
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
| geo
: string
| locations
: string
| PK_locations
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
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
: int64 1301579675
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
| 		AND s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'S', 'V', 'TT')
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
| app
: string
| accounts
: int64 581577110
: int64 3
: string
| idx_accounts_status
: string
| NONCLUSTERED
: bool false
: string
| ([status]='open')
: null
: null
: string
| email
: int64 0
: bool true
: bool false
< row
: string
| app
: string
| accounts
: int64 581577110
: int64 3
: string
| idx_accounts_status
: string
| NONCLUSTERED
: bool false
: string
| ([status]='open')
: null
: null
: string
| status
: int64 1
: bool false
: bool false
< row
: string
| app
: string
| accounts
: int64 581577110
: int64 256000
: string
| pxml_accounts_doc
: string
| XML
: bool false
: null
: null
: null
: string
| xml_doc
: int64 0
: bool false
: bool false
< row
: string
| app
: string
| metrics
: int64 789577851
: int64 2
: string
| ncc_metrics
: string
| NONCLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| ts
: int64 0
: bool true
: bool false
< row
: string
| app
: string
| metrics
: int64 789577851
: int64 2
: string
| ncc_metrics
: string
| NONCLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| val
: int64 0
: bool true
: bool false
< row
: string
| app
: string
| prices
: int64 1013578649
: int64 2
: string
| ix_prices_amount
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| amount
: int64 1
: bool false
: bool false
< row
: string
| app
: string
| prices_history
: int64 997578592
: int64 1
: string
| ix_prices_history
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| valid_to
: int64 1
: bool false
: bool false
< row
: string
| app
: string
| prices_history
: int64 997578592
: int64 1
: string
| ix_prices_history
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| valid_from
: int64 2
: bool false
: bool false
< row
: string
| app
: string
| TT_line_items_412EB0B6
: int64 1093578934
: int64 2
: string
| ix_line_items_phone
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
: bool false
< row
: string
| dump
: string
| children
: int64 1301579675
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
: int64 1301579675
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
: int64 1301579675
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
: int64 1301579675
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
: int64 1301579675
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
: int64 1301579675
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
: int64 1301579675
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
: int64 1573580644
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
: int64 1573580644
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
: int64 1477580302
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
: int64 1477580302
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
: int64 1477580302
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
: int64 1477580302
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
: int64 1477580302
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
: int64 2117582582
: int64 2
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000029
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
: int64 2117582582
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
: int64 2117582582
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
: int64 2099048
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
: int64 2099048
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
: int64 2099048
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
: int64 2099048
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
: int64 2099048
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
: int64 50099219
: int64 2
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000030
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
: int64 1493580359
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
: int64 1493580359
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
: int64 1557580587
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
: int64 1557580587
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
: int64 1541580530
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
: int64 1541580530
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
: int64 1541580530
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
: int64 2021582240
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
: int64 2021582240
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
: int64 2021582240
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
: int64 2021582240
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
: int64 2021582240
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
: int64 2085582468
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
: int64 2085582468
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
| TT_distinct_ids_76969D2E
: int64 1989582126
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
| TT_lines_68487DD7
: int64 1749581271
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 370100359
: int64 1
: string
| UX_customer_totals
: string
| CLUSTERED
: bool true
: null
: null
: null
: string
| customer_id
: int64 1
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 370100359
: int64 2
: string
| IX_customer_totals_count
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| total
: int64 0
: bool true
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 370100359
: int64 2
: string
| IX_customer_totals_count
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| order_count
: int64 1
: bool false
: bool true
< row
: string
| fid_tmp
: string
| facts
: int64 514100872
: int64 1
: string
| CCI_facts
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
| fid_tmp
: string
| facts
: int64 514100872
: int64 1
: string
| CCI_facts
: string
| CLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| v
: int64 0
: bool true
: bool false
< row
: string
| fid_tmp
: string
| prices
: int64 386100416
: int64 2
: string
| IX_prices_amount
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| amount
: int64 1
: bool false
: bool false
< row
: string
| fid_tmp_hist
: string
| prices
: int64 450100644
: int64 1
: string
| ix_prices
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| valid_to
: int64 1
: bool false
: bool false
< row
: string
| fid_tmp_hist
: string
| prices
: int64 450100644
: int64 1
: string
| ix_prices
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| valid_from
: int64 2
: bool false
: bool false
< row
: string
| geo
: string
| locations
: int64 610101214
: int64 384000
: string
| idx_location_point
: string
| SPATIAL
: bool false
: null
: null
: null
: string
| location_point
: int64 0
: bool false
: bool false
< row
: string
| geo
: string
| locations
: int64 610101214
: int64 384001
: string
| idx_geo_location
: string
| SPATIAL
: bool false
: null
: null
: null
: string
| geo_location
: int64 0
: bool false
: bool false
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
< row
: int64 610101214
: int64 384000
: float64 -180
: float64 -90
: float64 180
: float64 90
: string
| MEDIUM
: string
| HIGH
: string
| MEDIUM
: string
| LOW
: int64 32
< row
: int64 610101214
: int64 384001
: float64 0
: float64 0
: float64 0
: float64 0
: string
| LOW
: string
| MEDIUM
: string
| HIGH
: string
| MEDIUM
: int64 16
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
| 	WHERE s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'S', 'V')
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
< row
: string
| geo
: string
| locations
: int64 610101214
: int64 384001
: string
| idx_geo_location
: int64 0
: string
| geo_location
: int64 2
: string
| GEOGRAPHY
: string
| GEOGRAPHY_GRID
: int64 240
: null
: int64 0
: int64 0
: int64 1
: int64 1
< row
: string
| geo
: string
| locations
: int64 610101214
: int64 384000
: string
| idx_location_point
: int64 0
: string
| location_point
: int64 1
: string
| GEOMETRY
: string
| GEOMETRY_GRID
: int64 240
: null
: int64 90
: int64 1
: int64 1
: int64 1
> query
|
| 	SELECT 
| 		s.name AS schema_name,
| 		o.name AS table_name,
| 		i.name AS index_name,
| 		OBJECTPROPERTY(i.object_id, 'ExecIsAnsiNullsOn') AS ansi_nulls,
| 		OBJECTPROPERTY(i.object_id, 'ExecIsQuotedIdentOn') AS quoted_ident
| 	FROM sys.indexes i
| 	INNER JOIN sys.objects o ON i.object_id = o.object_id
| 	INNER JOIN sys.schemas s ON o.schema_id = s.schema_id
| 	INNER JOIN sys.spatial_indexes si ON si.object_id = i.object_id AND si.index_id = i.index_id
| 	WHERE i.type = 4 -- SPATIAL index type
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "index_name" "NVARCHAR"
< column "ansi_nulls" "INT"
< column "quoted_ident" "INT"
< row
: string
| geo
: string
| locations
: string
| idx_location_point
: null
: null
< row
: string
| geo
: string
| locations
: string
| idx_geo_location
: null
: null
> query
|
| 		SELECT s.name, o.name, ISNULL(i.name, ''), MIN(p.data_compression_desc), MAX(p.data_compression_desc)
| 		FROM sys.partitions p
| 		INNER JOIN sys.indexes i ON i.object_id = p.object_id AND i.index_id = p.index_id
| 		INNER JOIN sys.objects o ON o.object_id = p.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		WHERE s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| app
: string
| accounts
: string
| PK__accounts__standin21
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| accounts
: string
| uk_accounts_email
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| accounts
: string
| idx_accounts_status
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| contacts
: string
| PK__contacts__standin22
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| event_archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| app
: string
| events
: string
|
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| metrics
: string
| pk_metrics
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| metrics
: string
| ncc_metrics
: string
| COLUMNSTORE
: string
| COLUMNSTORE
< row
: string
| app
: string
| orders
: string
| PK__orders__standin23
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| prices
: string
| pk_prices
: string
| ROW
: string
| ROW
< row
: string
| app
: string
| prices
: string
| ix_prices_amount
: string
| PAGE
: string
| PAGE
< row
: string
| app
: string
| prices_history
: string
| ix_prices_history
: string
| PAGE
: string
| PAGE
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
| PK__document__standin25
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
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000029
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
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000030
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
< row
: string
| fid_a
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
| fid_b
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
| fid_iv
: string
| customer_totals
: string
| UX_customer_totals
: string
| NONE
: string
| NONE
< row
: string
| fid_iv
: string
| customer_totals
: string
| IX_customer_totals_count
: string
| NONE
: string
| NONE
< row
: string
| fid_iv
: string
| orders
: string
| PK_orders
: string
| NONE
: string
| NONE
< row
: string
| fid_sb_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
< row
: string
| fid_sb_fn
: string
| lookup
: string
| PK_lookup
: string
| NONE
: string
| NONE
< row
: string
| fid_tmp
: string
| facts
: string
| CCI_facts
: string
| COLUMNSTORE_ARCHIVE
: string
| COLUMNSTORE_ARCHIVE
< row
: string
| fid_tmp
: string
| prices
: string
| PK_prices
: string
| ROW
: string
| ROW
< row
: string
| fid_tmp
: string
| prices
: string
| IX_prices_amount
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
: string
| slots
: string
| PK_slots
: string
| NONE
: string
| NONE
< row
: string
| fid_tmp_hist
: string
| prices
: string
| ix_prices
: string
| PAGE
: string
| PAGE
< row
: string
| fid_trans_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
< row
: string
| geo
: string
| locations
: string
| PK_locations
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
| 		WHERE i.index_id > 0 AND s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000030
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
| fid_trans_fn
: string
| items
: string
| PK_items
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
| fid_sb_fn
: string
| lookup
: string
| PK_lookup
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
| fid_sb_fn
: string
| items
: string
| PK_items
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
| fid_iv
: string
| orders
: string
| PK_orders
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
| fid_iv
: string
| customer_totals
: string
| UX_customer_totals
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
| fid_iv
: string
| customer_totals
: string
| IX_customer_totals_count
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
| fid_tmp
: string
| prices
: string
| PK_prices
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
| fid_tmp
: string
| prices
: string
| IX_prices_amount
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
| fid_tmp_hist
: string
| prices
: string
| ix_prices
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
| fid_tmp
: string
| slots
: string
| PK_slots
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
| fid_tmp
: string
| facts
: string
| CCI_facts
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
| fid_a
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
| fid_b
: string
| children
: string
| PK_children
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
| app
: string
| accounts
: string
| PK__accounts__standin21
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
| app
: string
| accounts
: string
| uk_accounts_email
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
| app
: string
| accounts
: string
| idx_accounts_status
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
| app
: string
| accounts
: string
| pxml_accounts_doc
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
| geo
: string
| locations
: string
| PK_locations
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
| geo
: string
| locations
: string
| idx_location_point
: string
| SPATIAL
: bool false
: int64 90
: bool true
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| geo
: string
| locations
: string
| idx_geo_location
: string
| SPATIAL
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
| app
: string
| orders
: string
| PK__orders__standin23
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
| app
: string
| metrics
: string
| pk_metrics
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
| app
: string
| metrics
: string
| ncc_metrics
: string
| NONCLUSTERED COLUMNSTORE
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
| app
: string
| prices_history
: string
| ix_prices_history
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
| app
: string
| prices
: string
| pk_prices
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
| app
: string
| prices
: string
| ix_prices_amount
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
| app
: string
| contacts
: string
| PK__contacts__standin22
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
| PK__document__standin25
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
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000029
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
| app
: string
| TT_line_items_412EB0B6
: string
| ix_line_items_phone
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
| app
: string
| TT_line_items_412EB0B6
: string
| PK__TT_line___standin24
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
| TT_lines_68487DD7
: string
| PK__TT_lines__standin27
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
| TT_lines_68487DD7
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
| TT_lines_68487DD7
: string
| UQ__TT_lines__standin28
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
| TT_distinct_ids_76969D2E
: string
| PK__TT_disti__standin26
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
| TT_distinct_ids_76969D2E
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
| 		WHERE s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| 		WHERE s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'V') AND i.type IN (0, 1, 2, 5, 6)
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
: int64 677577452
: string
| balance never negative
< row
: int64 1285579618
: string
| no debt
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 2099048
: string
| dump
: string
| graph_b_knows
< row
: int64 50099219
: string
| dump
: string
| graph_c_likes
< row
: int64 194099732
: string
| fid_trans_fn
: string
| items
< row
: int64 242099903
: string
| fid_sb_fn
: string
| lookup
< row
: int64 290100074
: string
| fid_sb_fn
: string
| items
< row
: int64 338100245
: string
| fid_iv
: string
| orders
< row
: int64 386100416
: string
| fid_tmp
: string
| prices
< row
: int64 450100644
: string
| fid_tmp_hist
: string
| prices
< row
: int64 482100758
: string
| fid_tmp
: string
| slots
< row
: int64 514100872
: string
| fid_tmp
: string
| facts
< row
: int64 530100929
: string
| fid_a
: string
| parents
< row
: int64 562101043
: string
| fid_b
: string
| children
< row
: int64 581577110
: string
| app
: string
| accounts
< row
: int64 610101214
: string
| geo
: string
| locations
< row
: int64 709577566
: string
| app
: string
| orders
< row
: int64 789577851
: string
| app
: string
| metrics
< row
: int64 997578592
: string
| app
: string
| prices_history
< row
: int64 1013578649
: string
| app
: string
| prices
< row
: int64 1045578763
: string
| app
: string
| events
< row
: int64 1061578820
: string
| app
: string
| event_archive
< row
: int64 1093578934
: string
| app
: string
| TT_line_items_412EB0B6
< row
: int64 1157579162
: string
| app
: string
| contacts
< row
: int64 1189579276
: string
| dump
: string
| parents
< row
: int64 1301579675
: string
| dump
: string
| children
< row
: int64 1349579846
: string
| dump
: string
| audits
< row
: int64 1477580302
: string
| dump
: string
| events
< row
: int64 1493580359
: string
| dump
: string
| partitioned_keys
< row
: int64 1557580587
: string
| dump
: string
| partitioned_store
< row
: int64 1573580644
: string
| dump
: string
| documents
< row
: int64 1749581271
: string
| dump
: string
| TT_lines_68487DD7
< row
: int64 1829581556
: string
| dump
: string
| contacts
< row
: int64 1893581784
: string
| dump
: string
| new_table
< row
: int64 1989582126
: string
| dump
: string
| TT_distinct_ids_76969D2E
< row
: int64 2021582240
: string
| dump
: string
| stated
< row
: int64 2085582468
: string
| dump
: string
| stated_columns
< row
: int64 2117582582
: string
| dump
: string
| graph_a_people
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
: int64 581577110
: string
| chk_accounts_balance
: int64 677577452
: string
| ([balance]>=(0))
: bool false
: bool false
: bool false
< row
: int64 709577566
: string
| chk_orders_note
: int64 773577794
: string
| ([note]<>N'')
: bool false
: bool true
: bool true
< row
: int64 709577566
: string
| chk_orders_total
: int64 757577737
: string
| ([total]>=(0))
: bool false
: bool true
: bool false
< row
: int64 1093578934
: string
| CK__TT_line_ite__qty__standin31
: int64 1141579105
: string
| ([qty]>=(0))
: bool false
: bool false
: bool false
< row
: int64 1189579276
: string
| CK_parents_balance
: int64 1285579618
: string
| ([balance]>=(0))
: bool false
: bool false
: bool false
< row
: int64 1349579846
: string
| CK_audits_child
: int64 1445580188
: string
| ([child_id]>(0))
: bool true
: bool true
: bool false
< row
: int64 1349579846
: string
| CK_audits_nfr
: int64 1381579960
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 1349579846
: string
| CK_audits_parent
: int64 1413580074
: string
| ([parent_id]>(0))
: bool false
: bool true
: bool false
< row
: int64 1749581271
: string
| CK__TT_lines_68__qty__standin32
: int64 1813581499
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
: int64 741577680
: string
| an order belongs to an account
< row
: int64 1333579789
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
| 	WHERE s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| app
: string
| orders
: int64 741577680
: string
| fk_orders_account
: string
| app
: string
| accounts
: int64 1
: int64 0
: bool true
: bool true
: bool false
: string
| account_id
: string
| id
< row
: string
| dump
: string
| children
: int64 1333579789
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
: int64 1429580131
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
: int64 1461580245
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
| fid_b
: string
| children
: int64 594101157
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
: int64 1
: bool false
: bool false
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
: int64 581577110
: string
| app
: string
| accounts
< row
: int64 709577566
: string
| app
: string
| orders
< row
: int64 789577851
: string
| app
: string
| metrics
< row
: int64 997578592
: string
| app
: string
| prices_history
< row
: int64 1013578649
: string
| app
: string
| prices
< row
: int64 1045578763
: string
| app
: string
| events
< row
: int64 1061578820
: string
| app
: string
| event_archive
< row
: int64 1157579162
: string
| app
: string
| contacts
< row
: int64 1189579276
: string
| dump
: string
| parents
< row
: int64 1301579675
: string
| dump
: string
| children
< row
: int64 1349579846
: string
| dump
: string
| audits
< row
: int64 1477580302
: string
| dump
: string
| events
< row
: int64 1493580359
: string
| dump
: string
| partitioned_keys
< row
: int64 1557580587
: string
| dump
: string
| partitioned_store
< row
: int64 1573580644
: string
| dump
: string
| documents
< row
: int64 1829581556
: string
| dump
: string
| contacts
< row
: int64 1893581784
: string
| dump
: string
| new_table
< row
: int64 2021582240
: string
| dump
: string
| stated
< row
: int64 2085582468
: string
| dump
: string
| stated_columns
< row
: int64 2117582582
: string
| dump
: string
| graph_a_people
< row
: int64 2099048
: string
| dump
: string
| graph_b_knows
< row
: int64 50099219
: string
| dump
: string
| graph_c_likes
< row
: int64 194099732
: string
| fid_trans_fn
: string
| items
< row
: int64 242099903
: string
| fid_sb_fn
: string
| lookup
< row
: int64 290100074
: string
| fid_sb_fn
: string
| items
< row
: int64 338100245
: string
| fid_iv
: string
| orders
< row
: int64 386100416
: string
| fid_tmp
: string
| prices
< row
: int64 482100758
: string
| fid_tmp
: string
| slots
< row
: int64 514100872
: string
| fid_tmp
: string
| facts
< row
: int64 450100644
: string
| fid_tmp_hist
: string
| prices
< row
: int64 530100929
: string
| fid_a
: string
| parents
< row
: int64 562101043
: string
| fid_b
: string
| children
< row
: int64 610101214
: string
| geo
: string
| locations
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
< row
: int64 581577110
: string
| customer accounts
< row
: int64 677577452
: string
| balance never negative
< row
: int64 741577680
: string
| an order belongs to an account
< row
: int64 821577965
: string
| order sequence
< row
: int64 1077578877
: string
| kept while disabled
< row
: int64 1189579276
: string
| parent rows
< row
: int64 1205579333
: string
| parent key
< row
: int64 1221579390
: string
| unique name
< row
: int64 1285579618
: string
| no debt
< row
: int64 1333579789
: string
| owned by a parent
< row
: int64 1621580815
: string
| view note
< row
: int64 1653580929
: string
| function note
< row
: int64 1669580986
: string
| procedure note
< row
: int64 1685581043
: string
| insert hook
< row
: int64 1701581100
: string
| sequence note
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 2099048
: int64 0
< row
: int64 50099219
: int64 0
< row
: int64 194099732
: int64 0
< row
: int64 242099903
: int64 0
< row
: int64 290100074
: int64 0
< row
: int64 338100245
: int64 0
< row
: int64 386100416
: int64 0
< row
: int64 450100644
: int64 0
< row
: int64 482100758
: int64 0
< row
: int64 514100872
: int64 0
< row
: int64 530100929
: int64 2
< row
: int64 562101043
: int64 2
< row
: int64 581577110
: int64 3
< row
: int64 610101214
: int64 0
< row
: int64 709577566
: int64 3
< row
: int64 789577851
: int64 0
< row
: int64 997578592
: int64 0
< row
: int64 1013578649
: int64 2
< row
: int64 1045578763
: int64 0
< row
: int64 1061578820
: int64 0
< row
: int64 1157579162
: int64 0
< row
: int64 1189579276
: int64 3
< row
: int64 1301579675
: int64 3
< row
: int64 1349579846
: int64 0
< row
: int64 1477580302
: int64 0
< row
: int64 1493580359
: int64 0
< row
: int64 1557580587
: int64 0
< row
: int64 1573580644
: int64 0
< row
: int64 1829581556
: int64 0
< row
: int64 1893581784
: int64 0
< row
: int64 2021582240
: int64 0
< row
: int64 2085582468
: int64 0
< row
: int64 2117582582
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
< row
: int64 386100416
: string
| valid_from
: string
| valid_to
: int64 2
: string
| fid_tmp_hist
: string
| prices
: int64 6
: string
| MONTH
< row
: int64 482100758
: string
| s
: string
| e
: int64 0
: null
: null
: null
: null
< row
: int64 1013578649
: string
| valid_from
: string
| valid_to
: int64 2
: string
| app
: string
| prices_history
: int64 6
: string
| MONTH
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
: int64 2099048
: string
| [EC_knows]
: bool false
: bool false
: string
| CASCADE
: string
| [dump].[graph_a_people] TO [dump].[graph_a_people]
< row
: int64 50099219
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
: int64 581577110
: string
| app
: string
| accounts
: string
| TABLE
: string
|
< row
: int64 1157579162
: string
| app
: string
| contacts
: string
| TABLE
: string
|
< row
: int64 1061578820
: string
| app
: string
| event_archive
: string
| TABLE
: string
|
< row
: int64 1045578763
: string
| app
: string
| events
: string
| TABLE
: string
|
< row
: int64 789577851
: string
| app
: string
| metrics
: string
| TABLE
: string
|
< row
: int64 709577566
: string
| app
: string
| orders
: string
| TABLE
: string
|
< row
: int64 1013578649
: string
| app
: string
| prices
: string
| TABLE
: string
|
< row
: int64 997578592
: string
| app
: string
| prices_history
: string
| TABLE
: string
|
< row
: int64 1349579846
: string
| dump
: string
| audits
: string
| TABLE
: string
|
< row
: int64 1301579675
: string
| dump
: string
| children
: string
| TABLE
: string
|
< row
: int64 1829581556
: string
| dump
: string
| contacts
: string
| TABLE
: string
|
< row
: int64 1573580644
: string
| dump
: string
| documents
: string
| TABLE
: string
|
< row
: int64 1477580302
: string
| dump
: string
| events
: string
| TABLE
: string
|
< row
: int64 2117582582
: string
| dump
: string
| graph_a_people
: string
| TABLE
: string
| AS NODE
< row
: int64 2099048
: string
| dump
: string
| graph_b_knows
: string
| TABLE
: string
| AS EDGE
< row
: int64 50099219
: string
| dump
: string
| graph_c_likes
: string
| TABLE
: string
| AS EDGE
< row
: int64 1893581784
: string
| dump
: string
| new_table
: string
| TABLE
: string
|
< row
: int64 1189579276
: string
| dump
: string
| parents
: string
| TABLE
: string
|
< row
: int64 1493580359
: string
| dump
: string
| partitioned_keys
: string
| TABLE
: string
|
< row
: int64 1557580587
: string
| dump
: string
| partitioned_store
: string
| TABLE
: string
|
< row
: int64 2021582240
: string
| dump
: string
| stated
: string
| DISABLE
: string
|
< row
: int64 2085582468
: string
| dump
: string
| stated_columns
: string
| TABLE
: string
|
< row
: int64 530100929
: string
| fid_a
: string
| parents
: string
| TABLE
: string
|
< row
: int64 562101043
: string
| fid_b
: string
| children
: string
| TABLE
: string
|
< row
: int64 338100245
: string
| fid_iv
: string
| orders
: string
| TABLE
: string
|
< row
: int64 290100074
: string
| fid_sb_fn
: string
| items
: string
| TABLE
: string
|
< row
: int64 242099903
: string
| fid_sb_fn
: string
| lookup
: string
| TABLE
: string
|
< row
: int64 514100872
: string
| fid_tmp
: string
| facts
: string
| TABLE
: string
|
< row
: int64 386100416
: string
| fid_tmp
: string
| prices
: string
| TABLE
: string
|
< row
: int64 482100758
: string
| fid_tmp
: string
| slots
: string
| TABLE
: string
|
< row
: int64 450100644
: string
| fid_tmp_hist
: string
| prices
: string
| TABLE
: string
|
< row
: int64 194099732
: string
| fid_trans_fn
: string
| items
: string
| TABLE
: string
|
< row
: int64 610101214
: string
| geo
: string
| locations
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| app
: string
| big_id
: bool false
: string
| bigint
: int64 8
: int64 19
: int64 0
: bool false
: null
< row
: string
| app
: string
| line_items
: bool true
: string
| table type
: int64 -1
: int64 0
: int64 0
: bool false
: string
| TT_line_items_412EB0B6
< row
: string
| app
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
| distinct_ids
: bool true
: string
| table type
: int64 -1
: int64 0
: int64 0
: bool false
: string
| TT_distinct_ids_76969D2E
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
| TT_lines_68487DD7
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
: int64 1621580815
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
| app
: string
| v_open_accounts
: int64 837578022
: string
| CREATE VIEW app.v_open_accounts AS
| 	SELECT id AS acct_id, email AS acct_email FROM app.accounts WHERE status = 'open';
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dump
: string
| new_view
: int64 1909581841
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
: int64 1541580530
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
: int64 82099333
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
: int64 1637580872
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
: int64 1621580815
: string
| CREATE VIEW [dump].[v_parents] AS
| 	SELECT [id], [name] FROM [dump].[parents];
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 370100359
: string
| CREATE VIEW [fid_iv].[customer_totals] WITH SCHEMABINDING AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id];
: bool true
: bool false
: bool false
: bool true
: bool true
< row
: string
| fid_tmp
: string
| prices_all
: int64 466100701
: string
| CREATE VIEW [fid_tmp].[prices_all] AS SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL;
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
| app
: string
| seq_alias
: string
| [app].[big_id]
: int64 19
: int64 0
: string
| 1
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
< row
: string
| app
: string
| seq_decimal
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
| app
: string
| seq_orders
: string
| bigint
: int64 19
: int64 0
: string
| 10
: string
| 2
: string
| 1
: string
| 10000
: bool true
: string
| 50
: string
| order sequence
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
| app
: string
| fn_format_tag
: string
| CREATE FUNCTION app.fn_format_tag (@prefix NVARCHAR(16), @id BIGINT) RETURNS NVARCHAR(64) AS
| BEGIN
| 	RETURN @prefix + N'-' + CAST(@id AS NVARCHAR(20));
| END;
: null
: bool true
: bool true
< row
: string
| app
: string
| fn_orders_of
: string
| CREATE FUNCTION app.fn_orders_of (@account BIGINT) RETURNS TABLE AS
| 	RETURN (SELECT id, total FROM app.orders WHERE account_id = @account);
: null
: bool true
: bool true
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
< row
: string
| fid_sb_fn
: string
| lookup_value
: string
| CREATE FUNCTION [fid_sb_fn].[lookup_value]()
| RETURNS INT
| WITH SCHEMABINDING
| AS
| BEGIN
|     RETURN (SELECT ISNULL(MAX([id]), 0) FROM [fid_sb_fn].[lookup])
| END
: null
: bool true
: bool true
< row
: string
| fid_trans_fn
: string
| inner_value
: string
| CREATE FUNCTION [fid_trans_fn].[inner_value]()
| RETURNS INT
| AS
| BEGIN
|     RETURN 1
| END
: null
: bool true
: bool true
< row
: string
| fid_trans_fn
: string
| outer_value
: string
| CREATE FUNCTION [fid_trans_fn].[outer_value]()
| RETURNS INT
| AS
| BEGIN
|     RETURN [fid_trans_fn].[inner_value]()
| END
: null
: bool true
: bool true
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
| app
: string
| sp_account_orders
: string
| CREATE PROCEDURE app.sp_account_orders @account BIGINT AS
| BEGIN
| 	SELECT id, total FROM app.orders WHERE account_id = @account;
| 	SELECT COUNT(*) AS n FROM app.orders WHERE account_id = @account;
| END;
: null
: bool true
: bool true
< row
: string
| app
: string
| sp_order_total
: string
| CREATE PROCEDURE app.sp_order_total @id BIGINT, @total INT OUTPUT AS
| BEGIN
| 	SELECT @total = total FROM app.orders WHERE id = @id;
| END;
: null
: bool true
: bool true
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
: int64 1077578877
: string
| kept while disabled
< row
: int64 1685581043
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
: int64 1973582069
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
: int64 1957582012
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
: int64 130099504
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
: int64 146099561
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
: int64 917578307
: string
| trg_open_accounts_io
: string
| INSERT
: string
| INSTEAD OF
: string
| CREATE TRIGGER app.trg_open_accounts_io ON app.v_open_accounts INSTEAD OF INSERT AS
| BEGIN
| 	SET NOCOUNT ON;
| END;
: string
| v_open_accounts
: string
| app
: string
| V 
: bool false
: bool true
: bool true
: null
< row
: int64 965578478
: string
| trg_orders_bi
: string
| INSERT
: string
| AFTER
: string
| CREATE TRIGGER app.trg_orders_bi ON app.orders AFTER INSERT AS
| BEGIN
| 	UPDATE app.orders SET total = 0 WHERE total < 0 AND id IN (SELECT id FROM inserted);
| END;
: string
| orders
: string
| app
: string
| U 
: bool false
: bool true
: bool true
: null
< row
: int64 1077578877
: string
| trg_orders_off
: string
| DELETE
: string
| AFTER
: string
| CREATE TRIGGER app.trg_orders_off ON app.orders AFTER DELETE AS
| BEGIN
| 	SET NOCOUNT ON;
| END;
: string
| orders
: string
| app
: string
| U 
: bool true
: bool true
: bool true
: null
< row
: int64 1685581043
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
: int64 1733581214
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
< row
: string
| app
: string
| syn_accounts
: null
: null
: string
| app
: string
| accounts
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

== TestPortableStatements/2019 mssql2019#3

== TestPortableStatements/2019/backup/delete mssql2019#1
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z
> exec
| SELECT * INTO [pt_backup].[dbo].[bb1_children_pt_source] FROM (
|   SELECT [pt_source].[dump].[children].* FROM dump.children WHERE parent_id = 2) AS backup_table;
< ok 2 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, dump, children)', 'SCHEMA', 'dbo', 'TABLE', N'bb1_children_pt_source'
< ok 2 -
> exec
| DELETE FROM dump.children WHERE parent_id = 2;
< ok 2 -
> exec
| /*
| Original SQL:
| DELETE FROM dump.children WHERE parent_id = 2;
| */
| INSERT INTO [pt_source].[dump].[children] ([id], [parent_id], [status], [note]) SELECT [id], [parent_id], [status], [note] FROM [pt_backup].[dbo].[bb1_children_pt_source];
< ok 2 -
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z

== TestPortableStatements/2019/backup/delete_identity_with_trigger mssql2019#1
> query
| SELECT * FROM [app].[orders] ORDER BY 1
< result
< column "id" "BIGINT"
< column "account_id" "BIGINT"
< column "total" "INT"
< column "note" "NVARCHAR"
< column "row_guid" "UNIQUEIDENTIFIER"
< row
: int64 1
: int64 1
: int64 5
: string
| n1
: null
< row
: int64 2
: int64 1
: int64 20
: string
| n2
: null
< row
: int64 3
: int64 2
: int64 30
: string
| n3
: null
> exec
| SELECT * INTO [pt_backup].[dbo].[bb3_orders_pt_source] FROM (
|   SELECT [pt_source].[app].[orders].* FROM app.orders WHERE total > 10) AS backup_table;
< ok 2 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, app, orders)', 'SCHEMA', 'dbo', 'TABLE', N'bb3_orders_pt_source'
< ok 2 -
> exec
| DELETE FROM app.orders WHERE total > 10;
< ok 2 -
> exec
| /*
| Original SQL:
| DELETE FROM app.orders WHERE total > 10;
| */
| SET IDENTITY_INSERT [pt_source].[app].[orders] ON;
| INSERT INTO [pt_source].[app].[orders] ([id], [account_id], [total], [note], [row_guid]) SELECT [id], [account_id], [total], [note], [row_guid] FROM [pt_backup].[dbo].[bb3_orders_pt_source];
| SET IDENTITY_INSERT [pt_source].[app].[orders] OFF;
| EXEC('DBCC CHECKIDENT (''[pt_source].[app].[orders]'', RESEED)');
< ok 2 -
> query
| SELECT * FROM [app].[orders] ORDER BY 1
< result
< column "id" "BIGINT"
< column "account_id" "BIGINT"
< column "total" "INT"
< column "note" "NVARCHAR"
< column "row_guid" "UNIQUEIDENTIFIER"
< row
: int64 1
: int64 1
: int64 5
: string
| n1
: null
< row
: int64 2
: int64 1
: int64 20
: string
| n2
: null
< row
: int64 3
: int64 2
: int64 30
: string
| n3
: null

== TestPortableStatements/2019/backup/delete_other_schema mssql2019#1
> query
| SELECT * FROM [fid_b].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| SELECT * INTO [pt_backup].[dbo].[bb7_children_pt_source] FROM (
|   SELECT [pt_source].[fid_b].[children].* FROM fid_b.children WHERE parent_id = 1) AS backup_table;
< ok 1 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, fid_b, children)', 'SCHEMA', 'dbo', 'TABLE', N'bb7_children_pt_source'
< ok 2 -
> exec
| DELETE FROM fid_b.children WHERE parent_id = 1;
< ok 1 -
> exec
| /*
| Original SQL:
| DELETE FROM fid_b.children WHERE parent_id = 1;
| */
| INSERT INTO [pt_source].[fid_b].[children] ([id], [parent_id]) SELECT [id], [parent_id] FROM [pt_backup].[dbo].[bb7_children_pt_source];
< ok 1 -
> query
| SELECT * FROM [fid_b].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2

== TestPortableStatements/2019/backup/two_updates mssql2019#1
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z
> exec
| SELECT * INTO [pt_backup].[dbo].[bb5_children_pt_source] FROM (
|   SELECT [pt_source].[dump].[children].* FROM dump.children WHERE id = 1
|   UNION
|   SELECT [pt_source].[dump].[children].* FROM dump.children WHERE id = 3) AS backup_table;
< ok 2 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, dump, children)', 'SCHEMA', 'dbo', 'TABLE', N'bb5_children_pt_source'
< ok 2 -
> exec
| UPDATE dump.children SET status = 'a' WHERE id = 1;
| UPDATE dump.children SET note = N'q' WHERE id = 3;
< ok 2 -
> exec
| /*
| Original SQL:
| UPDATE dump.children SET status = 'a' WHERE id = 1;
| UPDATE dump.children SET note = N'q' WHERE id = 3;
| */
| MERGE INTO [pt_source].[dump].[children] AS t
| USING [pt_backup].[dbo].[bb5_children_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[status] = b.[status], t.[note] = b.[note]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [parent_id], [status], [note]) VALUES (b.[id], b.[parent_id], b.[status], b.[note]);
< ok 2 -
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z

== TestPortableStatements/2019/backup/update mssql2019#1
> query
| SELECT * FROM [dump].[parents] ORDER BY 1
< result
< column "id" "INT"
< column "name" "NVARCHAR"
< column "status" "VARCHAR"
< column "created_at" "DATETIME2"
< column "balance" "DECIMAL"
< column "computed" "DECIMAL"
< row
: int64 1
: string
| a
: string
| open
: time 2026-01-01T00:00:00Z
: bytes
| 1.00
: bytes
| 2.00
< row
: int64 2
: string
| b
: string
| open
: time 2026-01-02T00:00:00Z
: bytes
| 2.00
: bytes
| 3.00
< row
: int64 3
: string
| c
: string
| held
: time 2026-01-03T00:00:00Z
: bytes
| 3.00
: bytes
| 4.00
> exec
| SELECT * INTO [pt_backup].[dbo].[bb0_parents_pt_source] FROM (
|   SELECT [pt_source].[dump].[parents].* FROM dump.parents WHERE name = N'a') AS backup_table;
< ok 1 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, dump, parents)', 'SCHEMA', 'dbo', 'TABLE', N'bb0_parents_pt_source'
< ok 2 -
> exec
| UPDATE dump.parents SET status = 'closed', balance = balance + 1 WHERE name = N'a';
< ok 1 -
> exec
| /*
| Original SQL:
| UPDATE dump.parents SET status = 'closed', balance = balance + 1 WHERE name = N'a';
| */
| SET IDENTITY_INSERT [pt_source].[dump].[parents] ON;
| MERGE INTO [pt_source].[dump].[parents] AS t
| USING [pt_backup].[dbo].[bb0_parents_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[status] = b.[status], t.[balance] = b.[balance]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [name], [status], [created_at], [balance], [computed]) VALUES (b.[id], b.[name], b.[status], b.[created_at], b.[balance], b.[computed]);
|
| SET IDENTITY_INSERT [pt_source].[dump].[parents] OFF;
| EXEC('DBCC CHECKIDENT (''[pt_source].[dump].[parents]'', RESEED)');
< error
| 271 1 16 6 The column "computed" cannot be modified because it is either a computed column or is the result of a UNION operator.
> query
| SELECT * FROM [dump].[parents] ORDER BY 1
< result
< column "id" "INT"
< column "name" "NVARCHAR"
< column "status" "VARCHAR"
< column "created_at" "DATETIME2"
< column "balance" "DECIMAL"
< column "computed" "DECIMAL"
< row
: int64 1
: string
| a
: string
| closed
: time 2026-01-01T00:00:00Z
: bytes
| 2.00
: bytes
| 3.00
< row
: int64 2
: string
| b
: string
| open
: time 2026-01-02T00:00:00Z
: bytes
| 2.00
: bytes
| 3.00
< row
: int64 3
: string
| c
: string
| held
: time 2026-01-03T00:00:00Z
: bytes
| 3.00
: bytes
| 4.00

== TestPortableStatements/2019/backup/update_computed_and_xml_index mssql2019#1
> query
| SELECT * FROM [app].[accounts] ORDER BY 1
< result
< column "id" "BIGINT"
< column "email" "NVARCHAR"
< column "bio" "NVARCHAR"
< column "status" "VARCHAR"
< column "balance" "DECIMAL"
< column "flags" "VARBINARY"
< column "token" "UNIQUEIDENTIFIER"
< column "created_at" "DATETIME2"
< column "offset_at" "DATETIMEOFFSET"
< column "xml_doc" "XML"
< column "updated_at" "DATETIME2"
< column "email_lower" "NVARCHAR"
< row
: int64 1
: string
| a@x
: null
: string
| open
: bytes
| 1.0000
: null
: null
: time 2026-01-01T00:00:00Z
: null
: null
: null
: string
| a@x
< row
: int64 3
: string
| b@x
: null
: string
| open
: bytes
| 2.0000
: null
: null
: time 2026-01-02T00:00:00Z
: null
: null
: null
: string
| b@x
< row
: int64 5
: string
| c@x
: null
: string
| shut
: bytes
| 3.0000
: null
: null
: time 2026-01-03T00:00:00Z
: null
: null
: null
: string
| c@x
> exec
| SELECT * INTO [pt_backup].[dbo].[bb4_accounts_pt_source] FROM (
|   SELECT [pt_source].[app].[accounts].* FROM app.accounts WHERE status = 'open') AS backup_table;
< ok 2 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, app, accounts)', 'SCHEMA', 'dbo', 'TABLE', N'bb4_accounts_pt_source'
< ok 2 -
> exec
| UPDATE app.accounts SET balance = balance + 1, bio = N'b' WHERE status = 'open';
< ok 2 -
> exec
| /*
| Original SQL:
| UPDATE app.accounts SET balance = balance + 1, bio = N'b' WHERE status = 'open';
| */
| SET IDENTITY_INSERT [pt_source].[app].[accounts] ON;
| MERGE INTO [pt_source].[app].[accounts] AS t
| USING [pt_backup].[dbo].[bb4_accounts_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[balance] = b.[balance], t.[bio] = b.[bio]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [email], [bio], [status], [balance], [flags], [token], [created_at], [offset_at], [xml_doc], [updated_at], [email_lower]) VALUES (b.[id], b.[email], b.[bio], b.[status], b.[balance], b.[flags], b.[token], b.[created_at], b.[offset_at], b.[xml_doc], b.[updated_at], b.[email_lower]);
|
| SET IDENTITY_INSERT [pt_source].[app].[accounts] OFF;
| EXEC('DBCC CHECKIDENT (''[pt_source].[app].[accounts]'', RESEED)');
< error
| 271 1 16 6 The column "email_lower" cannot be modified because it is either a computed column or is the result of a UNION operator.
> query
| SELECT * FROM [app].[accounts] ORDER BY 1
< result
< column "id" "BIGINT"
< column "email" "NVARCHAR"
< column "bio" "NVARCHAR"
< column "status" "VARCHAR"
< column "balance" "DECIMAL"
< column "flags" "VARBINARY"
< column "token" "UNIQUEIDENTIFIER"
< column "created_at" "DATETIME2"
< column "offset_at" "DATETIMEOFFSET"
< column "xml_doc" "XML"
< column "updated_at" "DATETIME2"
< column "email_lower" "NVARCHAR"
< row
: int64 1
: string
| a@x
: string
| b
: string
| open
: bytes
| 2.0000
: null
: null
: time 2026-01-01T00:00:00Z
: null
: null
: null
: string
| a@x
< row
: int64 3
: string
| b@x
: string
| b
: string
| open
: bytes
| 3.0000
: null
: null
: time 2026-01-02T00:00:00Z
: null
: null
: null
: string
| b@x
< row
: int64 5
: string
| c@x
: null
: string
| shut
: bytes
| 3.0000
: null
: null
: time 2026-01-03T00:00:00Z
: null
: null
: null
: string
| c@x

== TestPortableStatements/2019/backup/update_join mssql2019#1
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z
> exec
| SELECT * INTO [pt_backup].[dbo].[bb2_children_pt_source] FROM (
|   SELECT [c].* FROM dump.children AS c JOIN dump.parents AS p ON p.id = c.parent_id WHERE p.name = N'a') AS backup_table;
< ok 1 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, dump, children)', 'SCHEMA', 'dbo', 'TABLE', N'bb2_children_pt_source'
< ok 2 -
> exec
| UPDATE c SET c.status = 'moved' FROM dump.children AS c JOIN dump.parents AS p ON p.id = c.parent_id WHERE p.name = N'a';
< ok 1 -
> exec
| /*
| Original SQL:
| UPDATE c SET c.status = 'moved' FROM dump.children AS c JOIN dump.parents AS p ON p.id = c.parent_id WHERE p.name = N'a';
| */
| MERGE INTO [pt_source].[dump].[children] AS t
| USING [pt_backup].[dbo].[bb2_children_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[status] = b.[status]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [parent_id], [status], [note]) VALUES (b.[id], b.[parent_id], b.[status], b.[note]);
< ok 1 -
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z

== TestPortableStatements/2019/backup/update_temporal mssql2019#1
> query
| SELECT * FROM [app].[prices] ORDER BY 1
< result
< column "id" "INT"
< column "amount" "DECIMAL"
< column "valid_to" "DATETIME2"
< row
: int64 1
: bytes
| 1.00
: time 9999-12-31T23:59:59.999Z
< row
: int64 2
: bytes
| 2.00
: time 9999-12-31T23:59:59.999Z
> exec
| SELECT * INTO [pt_backup].[dbo].[bb6_prices_pt_source] FROM (
|   SELECT [pt_source].[app].[prices].* FROM app.prices WHERE id = 1) AS backup_table;
< ok 1 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, app, prices)', 'SCHEMA', 'dbo', 'TABLE', N'bb6_prices_pt_source'
< ok 2 -
> exec
| UPDATE app.prices SET amount = amount * 2 WHERE id = 1;
< ok 1 -
> exec
| /*
| Original SQL:
| UPDATE app.prices SET amount = amount * 2 WHERE id = 1;
| */
| MERGE INTO [pt_source].[app].[prices] AS t
| USING [pt_backup].[dbo].[bb6_prices_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[amount] = b.[amount]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [amount], [valid_from], [valid_to]) VALUES (b.[id], b.[amount], b.[valid_from], b.[valid_to]);
< error
| 207 1 16 11 Invalid column name 'valid_from'.
> query
| SELECT * FROM [app].[prices] ORDER BY 1
< result
< column "id" "INT"
< column "amount" "DECIMAL"
< column "valid_to" "DATETIME2"
< row
: int64 1
: bytes
| 2.00
: time 9999-12-31T23:59:59.999Z
< row
: int64 2
: bytes
| 2.00
: time 9999-12-31T23:59:59.999Z

== TestPortableStatements/2019/create_database/bracket mssql2019#1
> exec
| CREATE DATABASE "pt]bracket";
< ok 0 -
> query
| SELECT COUNT(*) FROM sys.databases WHERE name = @p1
: string
| pt]bracket
< result
< column "" "INT"
< row
: int64 1

== TestPortableStatements/2019/create_database/double_quote mssql2019#1
> exec
| CREATE DATABASE "pt ""quoted""";
< ok 0 -
> query
| SELECT COUNT(*) FROM sys.databases WHERE name = @p1
: string
| pt "quoted"
< result
< column "" "INT"
< row
: int64 1

== TestPortableStatements/2019/create_database/plain mssql2019#1
> exec
| CREATE DATABASE "pt_created";
< ok 0 -
> query
| SELECT COUNT(*) FROM sys.databases WHERE name = @p1
: string
| pt_created
< result
< column "" "INT"
< row
: int64 1

== TestPortableStatements/2019/create_database/space_and_unicode mssql2019#1
> exec
| CREATE DATABASE "pt ünïcode";
< ok 0 -
> query
| SELECT COUNT(*) FROM sys.databases WHERE name = @p1
: string
| pt ünïcode
< result
< column "" "INT"
< row
: int64 1

== TestPortableStatements/2022 default#1
> query
| SELECT SERVERPROPERTY('productversion'), @@VERSION, CONVERT(int, COLLATIONPROPERTY(CONVERT(nvarchar(128), SERVERPROPERTY('Collation')), 'ComparisonStyle')) & 1
< result
< column "" "SQL_VARIANT"
< column "" "NVARCHAR"
< column "" "INT"
< row
: string
| 16.0.4305.5
: string
| Microsoft SQL Server 2022 (RTM-CU27-GDR) (KB5126934) - 16.0.4305.5 (X64) 
| 	Oct  2 2026 17:28:11 
| 	Copyright (C) 2022 Microsoft Corporation
| 	Developer Edition (64-bit) on Linux (Ubuntu 22.04.5 LTS) <X64>
: int64 1
> query
| SELECT name, collation_name FROM sys.databases WHERE name NOT IN ('master', 'model', 'msdb', 'tempdb', 'rdscore') ORDER BY name
< result
< column "name" "NVARCHAR"
< column "collation_name" "NVARCHAR"
< row
: string
| omni_TestPortableStatements
: string
| SQL_Latin1_General_CP1_CI_AS

== TestPortableStatements/2022 default#2
> exec
| CREATE SCHEMA app;
< ok 0 -
> exec
| CREATE TABLE app.accounts (
| 	id BIGINT IDENTITY(1, 2) NOT NULL,
| 	email NVARCHAR(190) NOT NULL,
| 	bio NVARCHAR(MAX) NULL,
| 	status VARCHAR(10) NOT NULL CONSTRAINT df_accounts_status DEFAULT 'open',
| 	balance DECIMAL(12, 4) NOT NULL CONSTRAINT df_accounts_balance DEFAULT 0.0000,
| 	flags VARBINARY(16) NULL,
| 	token UNIQUEIDENTIFIER NULL,
| 	created_at DATETIME2(3) NOT NULL CONSTRAINT df_accounts_created DEFAULT SYSUTCDATETIME(),
| 	offset_at DATETIMEOFFSET(0) NULL,
| 	xml_doc XML NULL,
| 	updated_at DATETIME2(3) NULL,
| 	email_lower AS LOWER(email) PERSISTED,
| 	PRIMARY KEY (id),
| 	CONSTRAINT uk_accounts_email UNIQUE (email),
| 	CONSTRAINT chk_accounts_balance CHECK (balance >= 0)
| );
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'customer accounts', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts';
< ok 2 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'owner''s note', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts', @level2type = N'COLUMN', @level2name = N'bio';
< ok 2 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'balance never negative', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts', @level2type = N'CONSTRAINT', @level2name = N'chk_accounts_balance';
< ok 2 -
> exec
| CREATE INDEX idx_accounts_status ON app.accounts (status) INCLUDE (email) WHERE status = 'open';
< ok 0 -
> exec
| CREATE PRIMARY XML INDEX pxml_accounts_doc ON app.accounts (xml_doc);
< ok 0 -
> exec
| CREATE TABLE app.orders (
| 	id BIGINT IDENTITY NOT NULL PRIMARY KEY,
| 	account_id BIGINT NOT NULL CONSTRAINT fk_orders_account REFERENCES app.accounts (id) ON DELETE CASCADE,
| 	total INT NOT NULL,
| 	note NVARCHAR(100) NULL,
| 	row_guid UNIQUEIDENTIFIER ROWGUIDCOL NULL
| );
< ok 0 -
> exec
| ALTER TABLE app.orders WITH NOCHECK ADD CONSTRAINT chk_orders_total CHECK (total >= 0);
< ok 0 -
> exec
| ALTER TABLE app.orders ADD CONSTRAINT chk_orders_note CHECK NOT FOR REPLICATION (note <> N'');
< ok 0 -
> exec
| ALTER TABLE app.orders NOCHECK CONSTRAINT fk_orders_account;
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'an order belongs to an account', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'orders', @level2type = N'CONSTRAINT', @level2name = N'fk_orders_account';
< ok 2 -
> exec
| CREATE TABLE app.metrics (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	CONSTRAINT pk_metrics PRIMARY KEY (ts)
| );
< ok 0 -
> exec
| CREATE NONCLUSTERED COLUMNSTORE INDEX ncc_metrics ON app.metrics (ts, val);
< ok 0 -
> exec
| CREATE SEQUENCE app.seq_orders AS BIGINT START WITH 10 INCREMENT BY 2 MINVALUE 1 MAXVALUE 10000 CYCLE CACHE 50;
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'order sequence', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'SEQUENCE', @level1name = N'seq_orders';
< ok 2 -
> exec
| CREATE VIEW app.v_open_accounts AS
| 	SELECT id AS acct_id, email AS acct_email FROM app.accounts WHERE status = 'open';
< ok 0 -
> exec
| CREATE FUNCTION app.fn_format_tag (@prefix NVARCHAR(16), @id BIGINT) RETURNS NVARCHAR(64) AS
| BEGIN
| 	RETURN @prefix + N'-' + CAST(@id AS NVARCHAR(20));
| END;
< ok 0 -
> exec
| CREATE FUNCTION app.fn_orders_of (@account BIGINT) RETURNS TABLE AS
| 	RETURN (SELECT id, total FROM app.orders WHERE account_id = @account);
< ok 0 -
> exec
| CREATE PROCEDURE app.sp_order_total @id BIGINT, @total INT OUTPUT AS
| BEGIN
| 	SELECT @total = total FROM app.orders WHERE id = @id;
| END;
< ok 0 -
> exec
| CREATE PROCEDURE app.sp_account_orders @account BIGINT AS
| BEGIN
| 	SELECT id, total FROM app.orders WHERE account_id = @account;
| 	SELECT COUNT(*) AS n FROM app.orders WHERE account_id = @account;
| END;
< ok 0 -
> exec
| CREATE TRIGGER app.trg_open_accounts_io ON app.v_open_accounts INSTEAD OF INSERT AS
| BEGIN
| 	SET NOCOUNT ON;
| END;
< ok 0 -
> exec
| CREATE TYPE app.big_id FROM BIGINT NOT NULL;
< ok 0 -
> exec
| CREATE SEQUENCE app.seq_alias AS app.big_id START WITH 1 INCREMENT BY 1;
< ok 0 -
> exec
| CREATE SEQUENCE app.seq_decimal AS DECIMAL(38, 0) START WITH 1 INCREMENT BY 1;
< ok 0 -
> exec
| CREATE TRIGGER app.trg_orders_bi ON app.orders AFTER INSERT AS
| BEGIN
| 	UPDATE app.orders SET total = 0 WHERE total < 0 AND id IN (SELECT id FROM inserted);
| END;
< ok 0 -
> exec
| CREATE SYNONYM app.syn_accounts FOR app.accounts;
< ok 0 -
> exec
| CREATE TABLE app.prices_history (
| 	id INT NOT NULL,
| 	amount DECIMAL(10, 2) NOT NULL,
| 	valid_from DATETIME2(3) NOT NULL,
| 	valid_to DATETIME2(3) NOT NULL
| );
< ok 0 -
> exec
| CREATE CLUSTERED INDEX ix_prices_history ON app.prices_history (valid_to, valid_from) WITH (DATA_COMPRESSION = PAGE);
< ok 0 -
> exec
| CREATE TABLE app.prices (
| 	id INT NOT NULL CONSTRAINT pk_prices PRIMARY KEY CLUSTERED WITH (DATA_COMPRESSION = ROW),
| 	amount DECIMAL(10, 2) NOT NULL,
| 	valid_from DATETIME2(3) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
| 	valid_to DATETIME2(3) GENERATED ALWAYS AS ROW END NOT NULL,
| 	PERIOD FOR SYSTEM_TIME (valid_from, valid_to)
| ) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = app.prices_history, HISTORY_RETENTION_PERIOD = 6 MONTHS));
< ok 0 -
> exec
| CREATE INDEX ix_prices_amount ON app.prices (amount) WITH (DATA_COMPRESSION = PAGE);
< ok 0 -
> exec
| CREATE TABLE app.events (id INT NULL, note VARCHAR(20) SPARSE NULL);
< ok 0 -
> exec
| CREATE TABLE app.event_archive (id INT NULL) WITH (DATA_COMPRESSION = PAGE);
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'application objects', @level0type = N'SCHEMA', @level0name = N'app';
< ok 2 -
> exec
| CREATE TRIGGER app.trg_orders_off ON app.orders AFTER DELETE AS
| BEGIN
| 	SET NOCOUNT ON;
| END;
< ok 0 -
> exec
| DISABLE TRIGGER app.trg_orders_off ON app.orders;
< ok 0 -
> exec
| EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'kept while disabled', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'orders', @level2type = N'TRIGGER', @level2name = N'trg_orders_off';
< ok 2 -
> exec
| CREATE TYPE app.phone FROM VARCHAR(20) NOT NULL;
< ok 0 -
> exec
| CREATE TYPE app.line_items AS TABLE (
| 	id INT NOT NULL PRIMARY KEY NONCLUSTERED,
| 	phone app.phone,
| 	qty DECIMAL(10, 2) DEFAULT (0) CHECK (qty >= 0),
| 	INDEX ix_line_items_phone (phone)
| );
< ok 0 -
> exec
| CREATE TABLE app.contacts (id INT NOT NULL PRIMARY KEY, phone app.phone, fax app.phone NULL);
< ok 0 -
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
> exec
| -- What mssql/catalog's fidelity cases and this package's spatial index test
| -- hold that testdata/corpus.sql and testdata/dump/corpus.sql do not: functions
| -- a default calls, one bound to a table, an indexed view, temporal tables with
| -- a period read through a view, a clustered columnstore index, foreign keys
| -- across schemas, and spatial indexes. All of it is SQL Server 2019's.
| CREATE SCHEMA [fid_trans_fn];
< ok 0 -
> exec
| CREATE FUNCTION [fid_trans_fn].[inner_value]()
| RETURNS INT
| AS
| BEGIN
|     RETURN 1
| END
< ok 0 -
> exec
| CREATE FUNCTION [fid_trans_fn].[outer_value]()
| RETURNS INT
| AS
| BEGIN
|     RETURN [fid_trans_fn].[inner_value]()
| END
< ok 0 -
> exec
| CREATE TABLE [fid_trans_fn].[items] (
|     [id] INT NOT NULL,
|     [v] INT NOT NULL CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()),
|     CONSTRAINT [PK_items] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE SCHEMA [fid_sb_fn];
< ok 0 -
> exec
| CREATE TABLE [fid_sb_fn].[lookup] (
|     [id] INT NOT NULL,
|     CONSTRAINT [PK_lookup] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE FUNCTION [fid_sb_fn].[lookup_value]()
| RETURNS INT
| WITH SCHEMABINDING
| AS
| BEGIN
|     RETURN (SELECT ISNULL(MAX([id]), 0) FROM [fid_sb_fn].[lookup])
| END
< ok 0 -
> exec
| CREATE TABLE [fid_sb_fn].[items] (
|     [id] INT NOT NULL,
|     [v] INT NOT NULL CONSTRAINT [DF_items_v] DEFAULT ([fid_sb_fn].[lookup_value]()),
|     CONSTRAINT [PK_items] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE SCHEMA [fid_iv];
< ok 0 -
> exec
| CREATE TABLE [fid_iv].[orders] (
|     [id] INT NOT NULL,
|     [customer_id] INT NOT NULL,
|     [total] MONEY NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE VIEW [fid_iv].[customer_totals] WITH SCHEMABINDING AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id];
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_customer_totals] ON [fid_iv].[customer_totals] ([customer_id] ASC);
< ok 0 -
> exec
| CREATE NONCLUSTERED INDEX [IX_customer_totals_count] ON [fid_iv].[customer_totals] ([order_count] DESC) INCLUDE ([total]);
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp_hist];
< ok 0 -
> exec
| CREATE TABLE [fid_tmp].[prices] (
|     [id] INT NOT NULL CONSTRAINT [PK_prices] PRIMARY KEY CLUSTERED WITH (DATA_COMPRESSION = ROW),
|     [amount] DECIMAL(10, 2) NOT NULL,
|     [valid_from] DATETIME2(3) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL CONSTRAINT [DF_prices_from] DEFAULT (SYSUTCDATETIME()),
|     [valid_to] DATETIME2(3) GENERATED ALWAYS AS ROW END NOT NULL CONSTRAINT [DF_prices_to] DEFAULT (CONVERT(DATETIME2(3), '9999-12-31 23:59:59.999')),
|     PERIOD FOR SYSTEM_TIME ([valid_from], [valid_to])
| ) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_tmp_hist].[prices], HISTORY_RETENTION_PERIOD = 6 MONTHS));
< ok 0 -
> exec
| CREATE INDEX [IX_prices_amount] ON [fid_tmp].[prices] ([amount]) WITH (DATA_COMPRESSION = PAGE);
< ok 0 -
> exec
| CREATE VIEW [fid_tmp].[prices_all] AS SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL;
< ok 0 -
> exec
| CREATE TABLE [fid_tmp].[slots] (
|     [id] INT NOT NULL CONSTRAINT [PK_slots] PRIMARY KEY,
|     [s] DATETIME2 GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
|     [e] DATETIME2 GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
|     PERIOD FOR SYSTEM_TIME ([s], [e])
| );
< ok 0 -
> exec
| CREATE TABLE [fid_tmp].[facts] ([id] INT NULL, [v] INT NULL);
< ok 0 -
> exec
| CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_tmp].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE TABLE [fid_a].[parents] (
|     [id] INT NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE TABLE [fid_b].[children] (
|     [id] INT NOT NULL,
|     [parent_id] INT NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY ([id]),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON UPDATE CASCADE
| );
< ok 0 -
> exec
| CREATE SCHEMA [geo];
< ok 0 -
> exec
| CREATE TABLE [geo].[locations] (
|     [id] INT IDENTITY(1, 1) NOT NULL CONSTRAINT [PK_locations] PRIMARY KEY,
|     [name] NVARCHAR(200) NOT NULL,
|     [location_point] GEOMETRY NOT NULL,
|     [geo_location] GEOGRAPHY NOT NULL
| );
< ok 0 -
> exec
| CREATE SPATIAL INDEX [idx_location_point] ON [geo].[locations] ([location_point])
| USING GEOMETRY_GRID
| WITH (
|     BOUNDING_BOX = (-180, -90, 180, 90),
|     GRIDS = (LEVEL_1 = MEDIUM, LEVEL_2 = HIGH, LEVEL_3 = MEDIUM, LEVEL_4 = LOW),
|     CELLS_PER_OBJECT = 32,
|     PAD_INDEX = ON,
|     FILLFACTOR = 90
| );
< ok 0 -
> exec
| CREATE SPATIAL INDEX [idx_geo_location] ON [geo].[locations] ([geo_location])
| USING GEOGRAPHY_GRID
| WITH (
|     GRIDS = (LEVEL_1 = LOW, LEVEL_2 = MEDIUM, LEVEL_3 = HIGH, LEVEL_4 = MEDIUM),
|     CELLS_PER_OBJECT = 16
| );
< ok 0 -
> exec
| INSERT INTO dump.parents (name, status, created_at, balance) VALUES (N'a', 'open', '2026-01-01', 1), (N'b', 'open', '2026-01-02', 2), (N'c', 'held', '2026-01-03', 3);
| INSERT INTO dump.children (id, parent_id, status, note) VALUES (1, 1, 'new', N'x'), (2, 2, 'new', NULL), (3, 2, 'old', N'z');
| INSERT INTO app.accounts (email, status, created_at, balance) VALUES (N'a@x', 'open', '2026-01-01', 1), (N'b@x', 'open', '2026-01-02', 2), (N'c@x', 'shut', '2026-01-03', 3);
| INSERT INTO app.orders (account_id, total, note) VALUES (1, 5, N'n1'), (1, 20, N'n2'), (2, 30, N'n3');
| INSERT INTO app.prices (id, amount) VALUES (1, 1.00), (2, 2.00);
| INSERT INTO fid_a.parents (id) VALUES (1), (2);
| INSERT INTO fid_b.children (id, parent_id) VALUES (1, 1), (2, 2);
< ok 18 -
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
| app
: string
| application objects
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
< row
: string
| fid_a
: null
< row
: string
| fid_b
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_tmp
: null
< row
: string
| fid_tmp_hist
: null
< row
: string
| fid_trans_fn
: null
< row
: string
| geo
: null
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
: int64 3
: string
| owner's note
< row
: int64 1509580416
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
: int64 226099846
: string
| (N'')
: string
| DF_stated_email
< row
: int64 546100986
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 642101328
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
< row
: int64 738101670
: string
| (sysutcdatetime())
: string
| DF_prices_from
< row
: int64 754101727
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
< row
: int64 949578421
: string
| ('open')
: string
| df_accounts_status
< row
: int64 965578478
: string
| ((0.0000))
: string
| df_accounts_balance
< row
: int64 981578535
: string
| (sysutcdatetime())
: string
| df_accounts_created
< row
: int64 1445580188
: string
| ((0))
: string
| DF__TT_line_ite__qty__standin33
< row
: int64 1557580587
: string
| ('open')
: string
| DF_parents_status
< row
: int64 1573580644
: string
| (sysutcdatetime())
: string
| DF_parents_created
< row
: int64 1589580701
: string
| ((0))
: string
| DF_parents_balance
< row
: int64 1717581157
: string
| (newsequentialid())
: string
| DF_audits_row_guid
< row
: int64 2117582582
: string
| ((0))
: string
| DF__TT_lines_7B__qty__standin34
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
| 	WHERE s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| app
: string
| accounts
: int64 901578250
: int64 1
: string
| id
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
: bool true
: int64 0
: int64 1
: int64 2
: bool false
: bool false
: bool false
: bool false
: bool false
: null
< row
: string
| app
: string
| accounts
: int64 901578250
: int64 2
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 380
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
| app
: string
| accounts
: int64 901578250
: int64 3
: string
| bio
: string
| nvarchar
: bool false
: null
: null
: int64 -1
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
| app
: string
| accounts
: int64 901578250
: int64 4
: string
| status
: string
| varchar
: bool false
: null
: null
: int64 10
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
| app
: string
| accounts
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
: int64 4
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
| app
: string
| accounts
: int64 901578250
: int64 6
: string
| flags
: string
| varbinary
: bool false
: null
: null
: int64 16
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
| app
: string
| accounts
: int64 901578250
: int64 7
: string
| token
: string
| uniqueidentifier
: bool false
: null
: null
: int64 16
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
| app
: string
| accounts
: int64 901578250
: int64 8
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
| app
: string
| accounts
: int64 901578250
: int64 9
: string
| offset_at
: string
| datetimeoffset
: bool false
: null
: null
: int64 8
: int64 26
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
| app
: string
| accounts
: int64 901578250
: int64 10
: string
| xml_doc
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
| app
: string
| accounts
: int64 901578250
: int64 11
: string
| updated_at
: string
| datetime2
: bool false
: null
: null
: int64 7
: int64 23
: int64 3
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
| app
: string
| accounts
: int64 901578250
: int64 12
: string
| email_lower
: string
| nvarchar
: bool true
: string
| (lower([email]))
: bool true
: int64 380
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
| app
: string
| orders
: int64 1029578706
: int64 1
: string
| id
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
| app
: string
| orders
: int64 1029578706
: int64 2
: string
| account_id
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
: bool false
: null
: bool false
: null
< row
: string
| app
: string
| orders
: int64 1029578706
: int64 3
: string
| total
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
| app
: string
| orders
: int64 1029578706
: int64 4
: string
| note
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
| app
: string
| orders
: int64 1029578706
: int64 5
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
: bool true
: bool false
: int64 0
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
| app
: string
| metrics
: int64 1109578991
: int64 1
: string
| ts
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
| app
: string
| metrics
: int64 1109578991
: int64 2
: string
| val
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
: bool false
: null
: bool false
: null
< row
: string
| app
: string
| v_open_accounts
: int64 1157579162
: int64 1
: string
| acct_id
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
| app
: string
| v_open_accounts
: int64 1157579162
: int64 2
: string
| acct_email
: string
| nvarchar
: bool false
: null
: null
: int64 380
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
| app
: string
| fn_orders_of
: int64 1189579276
: int64 1
: string
| id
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
: bool false
: null
: bool false
: null
< row
: string
| app
: string
| fn_orders_of
: int64 1189579276
: int64 2
: string
| total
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
| app
: string
| prices_history
: int64 1317579732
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
| app
: string
| prices_history
: int64 1317579732
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| app
: string
| prices_history
: int64 1317579732
: int64 3
: string
| valid_from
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
| app
: string
| prices_history
: int64 1317579732
: int64 4
: string
| valid_to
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
| app
: string
| prices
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
| app
: string
| prices
: int64 1333579789
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| app
: string
| prices
: int64 1333579789
: int64 3
: string
| valid_from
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
| app
: string
| prices
: int64 1333579789
: int64 4
: string
| valid_to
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
| app
: string
| events
: int64 1365579903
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
| app
: string
| events
: int64 1365579903
: int64 2
: string
| note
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
| app
: string
| event_archive
: int64 1381579960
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
| app
: string
| TT_line_items_5441852A
: int64 1413580074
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
| app
: string
| TT_line_items_5441852A
: int64 1413580074
: int64 2
: string
| phone
: string
| [app].[phone]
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
| app
: string
| TT_line_items_5441852A
: int64 1413580074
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
: int64 1445580188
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
| app
: string
| contacts
: int64 1477580302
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
| app
: string
| contacts
: int64 1477580302
: int64 2
: string
| phone
: string
| [app].[phone]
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
| app
: string
| contacts
: int64 1477580302
: int64 3
: string
| fax
: string
| [app].[phone]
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
| contacts
: int64 2099048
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
: int64 2099048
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
: int64 2099048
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
| new_view
: int64 82099333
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
| TT_distinct_ids_09A971A2
: int64 162099618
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
| TT_distinct_ids_09A971A2
: int64 162099618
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
: int64 194099732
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
: int64 194099732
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
: int64 194099732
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
: int64 194099732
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
: int64 226099846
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
: int64 194099732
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
: int64 194099732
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
: int64 194099732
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
: int64 258099960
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
: int64 258099960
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
: int64 290100074
: int64 1
: string
| graph_id_00000000000000000000000000000035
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
: int64 290100074
: int64 2
: string
| $node_id_00000000000000000000000000000036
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
: int64 290100074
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
: int64 290100074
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
: int64 322100188
: int64 1
: string
| graph_id_00000000000000000000000000000037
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
: int64 322100188
: int64 2
: string
| $edge_id_00000000000000000000000000000038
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
: int64 322100188
: int64 3
: string
| from_obj_id_00000000000000000000000000000039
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
: int64 322100188
: int64 4
: string
| from_id_00000000000000000000000000000040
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
: int64 322100188
: int64 5
: string
| $from_id_00000000000000000000000000000041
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
: int64 322100188
: int64 6
: string
| to_obj_id_00000000000000000000000000000042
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
: int64 322100188
: int64 7
: string
| to_id_00000000000000000000000000000043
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
: int64 322100188
: int64 8
: string
| $to_id_00000000000000000000000000000044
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
: int64 322100188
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
: int64 370100359
: int64 1
: string
| graph_id_00000000000000000000000000000045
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
: int64 370100359
: int64 2
: string
| $edge_id_00000000000000000000000000000046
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
: int64 370100359
: int64 3
: string
| from_obj_id_00000000000000000000000000000047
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
: int64 370100359
: int64 4
: string
| from_id_00000000000000000000000000000048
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
: int64 370100359
: int64 5
: string
| $from_id_00000000000000000000000000000049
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
: int64 370100359
: int64 6
: string
| to_obj_id_00000000000000000000000000000050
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
: int64 370100359
: int64 7
: string
| to_id_00000000000000000000000000000051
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
: int64 370100359
: int64 8
: string
| $to_id_00000000000000000000000000000052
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
: int64 402100473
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
| parents
: int64 1509580416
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
: int64 1509580416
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
: int64 1509580416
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
: int64 1557580587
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
: int64 1509580416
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
: int64 1573580644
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
: int64 1509580416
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
: int64 1589580701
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
: int64 1509580416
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
: int64 1621580815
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
: int64 1621580815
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
: int64 1621580815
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
: int64 1669580986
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
: int64 1669580986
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
: int64 1717581157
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
: int64 1669580986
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
: int64 1669580986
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
| events
: int64 1797581442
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
: int64 1797581442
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
: int64 1813581499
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
: int64 1813581499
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
: int64 1813581499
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
: int64 1861581670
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
: int64 1861581670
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
: int64 1877581727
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
: int64 1877581727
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
: int64 1893581784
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
: int64 1893581784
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
: int64 1941581955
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
: int64 1941581955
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
: int64 1957582012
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
: int64 1957582012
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
| TT_lines_7B5B524B
: int64 2069582411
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
| TT_lines_7B5B524B
: int64 2069582411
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
| TT_lines_7B5B524B
: int64 2069582411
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
: int64 2117582582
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
| TT_lines_7B5B524B
: int64 2069582411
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
| TT_lines_7B5B524B
: int64 2069582411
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
| TT_lines_7B5B524B
: int64 2069582411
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
| fid_a
: string
| parents
: int64 850102069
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
| fid_b
: string
| children
: int64 882102183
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
| fid_b
: string
| children
: int64 882102183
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
| fid_iv
: string
| orders
: int64 658101385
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
| fid_iv
: string
| orders
: int64 658101385
: int64 2
: string
| customer_id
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
| fid_iv
: string
| orders
: int64 658101385
: int64 3
: string
| total
: string
| money
: bool false
: null
: null
: int64 8
: int64 19
: int64 4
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
| fid_iv
: string
| customer_totals
: int64 690101499
: int64 1
: string
| customer_id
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
| fid_iv
: string
| customer_totals
: int64 690101499
: int64 2
: string
| order_count
: string
| bigint
: bool false
: null
: null
: int64 8
: int64 19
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
| fid_iv
: string
| customer_totals
: int64 690101499
: int64 3
: string
| total
: string
| money
: bool false
: null
: null
: int64 8
: int64 19
: int64 4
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
| fid_sb_fn
: string
| lookup
: int64 562101043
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
| fid_sb_fn
: string
| items
: int64 610101214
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
| fid_sb_fn
: string
| items
: int64 610101214
: int64 2
: string
| v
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
: int64 642101328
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
| fid_tmp
: string
| prices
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
| fid_tmp
: string
| prices
: int64 706101556
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| fid_tmp
: string
| prices
: int64 706101556
: int64 3
: string
| valid_from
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
: int64 738101670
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
| fid_tmp
: string
| prices
: int64 706101556
: int64 4
: string
| valid_to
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
: int64 754101727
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
| fid_tmp
: string
| prices_all
: int64 786101841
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
| fid_tmp
: string
| prices_all
: int64 786101841
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| fid_tmp
: string
| slots
: int64 802101898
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
| fid_tmp
: string
| slots
: int64 802101898
: int64 2
: string
| s
: string
| datetime2
: bool false
: null
: null
: int64 8
: int64 27
: int64 7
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
| fid_tmp
: string
| slots
: int64 802101898
: int64 3
: string
| e
: string
| datetime2
: bool false
: null
: null
: int64 8
: int64 27
: int64 7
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
| fid_tmp
: string
| facts
: int64 834102012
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
| fid_tmp
: string
| facts
: int64 834102012
: int64 2
: string
| v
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
| fid_tmp_hist
: string
| prices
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
| fid_tmp_hist
: string
| prices
: int64 770101784
: int64 2
: string
| amount
: string
| decimal
: bool false
: null
: null
: int64 9
: int64 10
: int64 2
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
| fid_tmp_hist
: string
| prices
: int64 770101784
: int64 3
: string
| valid_from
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
| fid_tmp_hist
: string
| prices
: int64 770101784
: int64 4
: string
| valid_to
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
| fid_trans_fn
: string
| items
: int64 514100872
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
| fid_trans_fn
: string
| items
: int64 514100872
: int64 2
: string
| v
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
: int64 546100986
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
| geo
: string
| locations
: int64 930102354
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
| geo
: string
| locations
: int64 930102354
: int64 2
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 400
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
| geo
: string
| locations
: int64 930102354
: int64 3
: string
| location_point
: string
| geometry
: bool false
: null
: null
: int64 -1
: int64 0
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
| geo
: string
| locations
: int64 930102354
: int64 4
: string
| geo_location
: string
| geography
: bool false
: null
: null
: int64 -1
: int64 0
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| app
: string
| accounts
: string
| PK__accounts__standin53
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
| app
: string
| accounts
: string
| uk_accounts_email
: string
| email
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| app
: string
| contacts
: string
| PK__contacts__standin54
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
| app
: string
| metrics
: string
| pk_metrics
: string
| ts
: bool false
: bool true
: bool false
: string
| CLUSTERED
: null
< row
: string
| app
: string
| orders
: string
| PK__orders__standin55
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
| app
: string
| prices
: string
| pk_prices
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
| app
: string
| TT_line_items_5441852A
: string
| PK__TT_line___standin56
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
| PK__document__standin57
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
| TT_distinct_ids_09A971A2
: string
| PK__TT_disti__standin58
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
| TT_lines_7B5B524B
: string
| PK__TT_lines__standin59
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
| TT_lines_7B5B524B
: string
| UQ__TT_lines__standin60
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
| TT_lines_7B5B524B
: string
| UQ__TT_lines__standin60
: string
| qty
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: null
< row
: string
| fid_a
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
: null
< row
: string
| fid_b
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
| CLUSTERED
: null
< row
: string
| fid_iv
: string
| orders
: string
| PK_orders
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
| fid_sb_fn
: string
| items
: string
| PK_items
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
| fid_sb_fn
: string
| lookup
: string
| PK_lookup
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
| fid_tmp
: string
| prices
: string
| PK_prices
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
| fid_tmp
: string
| slots
: string
| PK_slots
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
| fid_trans_fn
: string
| items
: string
| PK_items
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
| geo
: string
| locations
: string
| PK_locations
: string
| id
: bool false
: bool true
: bool false
: string
| CLUSTERED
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
: int64 1621580815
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
| 		AND s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'S', 'V', 'TT')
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
| app
: string
| accounts
: int64 901578250
: int64 3
: string
| idx_accounts_status
: string
| NONCLUSTERED
: bool false
: string
| ([status]='open')
: null
: null
: string
| email
: int64 0
: bool true
: bool false
< row
: string
| app
: string
| accounts
: int64 901578250
: int64 3
: string
| idx_accounts_status
: string
| NONCLUSTERED
: bool false
: string
| ([status]='open')
: null
: null
: string
| status
: int64 1
: bool false
: bool false
< row
: string
| app
: string
| accounts
: int64 901578250
: int64 256000
: string
| pxml_accounts_doc
: string
| XML
: bool false
: null
: null
: null
: string
| xml_doc
: int64 0
: bool false
: bool false
< row
: string
| app
: string
| metrics
: int64 1109578991
: int64 2
: string
| ncc_metrics
: string
| NONCLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| ts
: int64 0
: bool true
: bool false
< row
: string
| app
: string
| metrics
: int64 1109578991
: int64 2
: string
| ncc_metrics
: string
| NONCLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| val
: int64 0
: bool true
: bool false
< row
: string
| app
: string
| prices
: int64 1333579789
: int64 2
: string
| ix_prices_amount
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| amount
: int64 1
: bool false
: bool false
< row
: string
| app
: string
| prices_history
: int64 1317579732
: int64 1
: string
| ix_prices_history
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| valid_to
: int64 1
: bool false
: bool false
< row
: string
| app
: string
| prices_history
: int64 1317579732
: int64 1
: string
| ix_prices_history
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| valid_from
: int64 2
: bool false
: bool false
< row
: string
| app
: string
| TT_line_items_5441852A
: int64 1413580074
: int64 2
: string
| ix_line_items_phone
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
: bool false
< row
: string
| dump
: string
| children
: int64 1621580815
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
: int64 1621580815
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
: int64 1621580815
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
: int64 1621580815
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
: int64 1621580815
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
: int64 1621580815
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
: int64 1621580815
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
: int64 1893581784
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
: int64 1893581784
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
: int64 1797581442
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
: int64 1797581442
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
: int64 1797581442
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
: int64 1797581442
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
: int64 1797581442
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
: int64 290100074
: int64 2
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000061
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
: int64 290100074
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
: int64 290100074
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
: int64 322100188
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
: int64 322100188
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
: int64 322100188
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
: int64 322100188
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
: int64 322100188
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
: int64 370100359
: int64 2
: string
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000062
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
: int64 1813581499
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
: int64 1813581499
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
: int64 1877581727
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
: int64 1877581727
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
: int64 1861581670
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
: int64 1861581670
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
: int64 1861581670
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
: int64 194099732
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
: int64 194099732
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
: int64 194099732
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
: int64 194099732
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
: int64 194099732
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
: int64 258099960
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
: int64 258099960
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
| TT_distinct_ids_09A971A2
: int64 162099618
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
| TT_lines_7B5B524B
: int64 2069582411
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 690101499
: int64 1
: string
| UX_customer_totals
: string
| CLUSTERED
: bool true
: null
: null
: null
: string
| customer_id
: int64 1
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 690101499
: int64 2
: string
| IX_customer_totals_count
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| total
: int64 0
: bool true
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 690101499
: int64 2
: string
| IX_customer_totals_count
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| order_count
: int64 1
: bool false
: bool true
< row
: string
| fid_tmp
: string
| facts
: int64 834102012
: int64 1
: string
| CCI_facts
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
| fid_tmp
: string
| facts
: int64 834102012
: int64 1
: string
| CCI_facts
: string
| CLUSTERED COLUMNSTORE
: bool false
: null
: null
: null
: string
| v
: int64 0
: bool true
: bool false
< row
: string
| fid_tmp
: string
| prices
: int64 706101556
: int64 2
: string
| IX_prices_amount
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| amount
: int64 1
: bool false
: bool false
< row
: string
| fid_tmp_hist
: string
| prices
: int64 770101784
: int64 1
: string
| ix_prices
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| valid_to
: int64 1
: bool false
: bool false
< row
: string
| fid_tmp_hist
: string
| prices
: int64 770101784
: int64 1
: string
| ix_prices
: string
| CLUSTERED
: bool false
: null
: null
: null
: string
| valid_from
: int64 2
: bool false
: bool false
< row
: string
| geo
: string
| locations
: int64 930102354
: int64 384000
: string
| idx_location_point
: string
| SPATIAL
: bool false
: null
: null
: null
: string
| location_point
: int64 0
: bool false
: bool false
< row
: string
| geo
: string
| locations
: int64 930102354
: int64 384001
: string
| idx_geo_location
: string
| SPATIAL
: bool false
: null
: null
: null
: string
| geo_location
: int64 0
: bool false
: bool false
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
< row
: int64 930102354
: int64 384000
: float64 -180
: float64 -90
: float64 180
: float64 90
: string
| MEDIUM
: string
| HIGH
: string
| MEDIUM
: string
| LOW
: int64 32
< row
: int64 930102354
: int64 384001
: float64 0
: float64 0
: float64 0
: float64 0
: string
| LOW
: string
| MEDIUM
: string
| HIGH
: string
| MEDIUM
: int64 16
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
| 	WHERE s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'S', 'V')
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
< row
: string
| geo
: string
| locations
: int64 930102354
: int64 384001
: string
| idx_geo_location
: int64 0
: string
| geo_location
: int64 2
: string
| GEOGRAPHY
: string
| GEOGRAPHY_GRID
: int64 240
: null
: int64 0
: int64 0
: int64 1
: int64 1
< row
: string
| geo
: string
| locations
: int64 930102354
: int64 384000
: string
| idx_location_point
: int64 0
: string
| location_point
: int64 1
: string
| GEOMETRY
: string
| GEOMETRY_GRID
: int64 240
: null
: int64 90
: int64 1
: int64 1
: int64 1
> query
|
| 	SELECT 
| 		s.name AS schema_name,
| 		o.name AS table_name,
| 		i.name AS index_name,
| 		OBJECTPROPERTY(i.object_id, 'ExecIsAnsiNullsOn') AS ansi_nulls,
| 		OBJECTPROPERTY(i.object_id, 'ExecIsQuotedIdentOn') AS quoted_ident
| 	FROM sys.indexes i
| 	INNER JOIN sys.objects o ON i.object_id = o.object_id
| 	INNER JOIN sys.schemas s ON o.schema_id = s.schema_id
| 	INNER JOIN sys.spatial_indexes si ON si.object_id = i.object_id AND si.index_id = i.index_id
| 	WHERE i.type = 4 -- SPATIAL index type
| 	
< result
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< column "index_name" "NVARCHAR"
< column "ansi_nulls" "INT"
< column "quoted_ident" "INT"
< row
: string
| geo
: string
| locations
: string
| idx_location_point
: null
: null
< row
: string
| geo
: string
| locations
: string
| idx_geo_location
: null
: null
> query
|
| 		SELECT s.name, o.name, ISNULL(i.name, ''), MIN(p.data_compression_desc), MAX(p.data_compression_desc)
| 		FROM sys.partitions p
| 		INNER JOIN sys.indexes i ON i.object_id = p.object_id AND i.index_id = p.index_id
| 		INNER JOIN sys.objects o ON o.object_id = p.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = o.schema_id
| 		WHERE s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| app
: string
| accounts
: string
| PK__accounts__standin53
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| accounts
: string
| uk_accounts_email
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| accounts
: string
| idx_accounts_status
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| contacts
: string
| PK__contacts__standin54
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| event_archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| app
: string
| events
: string
|
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| metrics
: string
| pk_metrics
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| metrics
: string
| ncc_metrics
: string
| COLUMNSTORE
: string
| COLUMNSTORE
< row
: string
| app
: string
| orders
: string
| PK__orders__standin55
: string
| NONE
: string
| NONE
< row
: string
| app
: string
| prices
: string
| pk_prices
: string
| ROW
: string
| ROW
< row
: string
| app
: string
| prices
: string
| ix_prices_amount
: string
| PAGE
: string
| PAGE
< row
: string
| app
: string
| prices_history
: string
| ix_prices_history
: string
| PAGE
: string
| PAGE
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
| PK__document__standin57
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
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000061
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
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000062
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
< row
: string
| fid_a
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
| fid_b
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
| fid_iv
: string
| customer_totals
: string
| UX_customer_totals
: string
| NONE
: string
| NONE
< row
: string
| fid_iv
: string
| customer_totals
: string
| IX_customer_totals_count
: string
| NONE
: string
| NONE
< row
: string
| fid_iv
: string
| orders
: string
| PK_orders
: string
| NONE
: string
| NONE
< row
: string
| fid_sb_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
< row
: string
| fid_sb_fn
: string
| lookup
: string
| PK_lookup
: string
| NONE
: string
| NONE
< row
: string
| fid_tmp
: string
| facts
: string
| CCI_facts
: string
| COLUMNSTORE_ARCHIVE
: string
| COLUMNSTORE_ARCHIVE
< row
: string
| fid_tmp
: string
| prices
: string
| PK_prices
: string
| ROW
: string
| ROW
< row
: string
| fid_tmp
: string
| prices
: string
| IX_prices_amount
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
: string
| slots
: string
| PK_slots
: string
| NONE
: string
| NONE
< row
: string
| fid_tmp_hist
: string
| prices
: string
| ix_prices
: string
| PAGE
: string
| PAGE
< row
: string
| fid_trans_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
< row
: string
| geo
: string
| locations
: string
| PK_locations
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
| 		WHERE i.index_id > 0 AND s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000061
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
| GRAPH_UNIQUE_INDEX_00000000000000000000000000000062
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
| fid_trans_fn
: string
| items
: string
| PK_items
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
| fid_sb_fn
: string
| lookup
: string
| PK_lookup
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
| fid_sb_fn
: string
| items
: string
| PK_items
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
| fid_iv
: string
| orders
: string
| PK_orders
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
| fid_iv
: string
| customer_totals
: string
| UX_customer_totals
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
| fid_iv
: string
| customer_totals
: string
| IX_customer_totals_count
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
| fid_tmp
: string
| prices
: string
| PK_prices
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
| fid_tmp
: string
| prices
: string
| IX_prices_amount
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
| fid_tmp_hist
: string
| prices
: string
| ix_prices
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
| fid_tmp
: string
| slots
: string
| PK_slots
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
| fid_tmp
: string
| facts
: string
| CCI_facts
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
| fid_a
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
| fid_b
: string
| children
: string
| PK_children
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
| app
: string
| accounts
: string
| PK__accounts__standin53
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
| app
: string
| accounts
: string
| uk_accounts_email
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
| app
: string
| accounts
: string
| idx_accounts_status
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
| app
: string
| accounts
: string
| pxml_accounts_doc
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
| geo
: string
| locations
: string
| PK_locations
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
| geo
: string
| locations
: string
| idx_location_point
: string
| SPATIAL
: bool false
: int64 90
: bool true
: bool false
: bool false
: bool true
: bool true
: bool false
: null
< row
: string
| geo
: string
| locations
: string
| idx_geo_location
: string
| SPATIAL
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
| app
: string
| orders
: string
| PK__orders__standin55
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
| app
: string
| metrics
: string
| pk_metrics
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
| app
: string
| metrics
: string
| ncc_metrics
: string
| NONCLUSTERED COLUMNSTORE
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
| app
: string
| prices_history
: string
| ix_prices_history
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
| app
: string
| prices
: string
| pk_prices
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
| app
: string
| prices
: string
| ix_prices_amount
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
| app
: string
| contacts
: string
| PK__contacts__standin54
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
| PK__document__standin57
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
| TT_distinct_ids_09A971A2
: string
| PK__TT_disti__standin58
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
| TT_distinct_ids_09A971A2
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
| app
: string
| TT_line_items_5441852A
: string
| ix_line_items_phone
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
| app
: string
| TT_line_items_5441852A
: string
| PK__TT_line___standin56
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
| TT_lines_7B5B524B
: string
| PK__TT_lines__standin59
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
| TT_lines_7B5B524B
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
| TT_lines_7B5B524B
: string
| UQ__TT_lines__standin60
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
| 		WHERE s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| 		WHERE s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'V') AND i.type IN (0, 1, 2, 5, 6)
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
| balance never negative
< row
: int64 1605580758
: string
| no debt
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 2099048
: string
| dump
: string
| contacts
< row
: int64 66099276
: string
| dump
: string
| new_table
< row
: int64 162099618
: string
| dump
: string
| TT_distinct_ids_09A971A2
< row
: int64 194099732
: string
| dump
: string
| stated
< row
: int64 258099960
: string
| dump
: string
| stated_columns
< row
: int64 290100074
: string
| dump
: string
| graph_a_people
< row
: int64 322100188
: string
| dump
: string
| graph_b_knows
< row
: int64 370100359
: string
| dump
: string
| graph_c_likes
< row
: int64 514100872
: string
| fid_trans_fn
: string
| items
< row
: int64 562101043
: string
| fid_sb_fn
: string
| lookup
< row
: int64 610101214
: string
| fid_sb_fn
: string
| items
< row
: int64 658101385
: string
| fid_iv
: string
| orders
< row
: int64 706101556
: string
| fid_tmp
: string
| prices
< row
: int64 770101784
: string
| fid_tmp_hist
: string
| prices
< row
: int64 802101898
: string
| fid_tmp
: string
| slots
< row
: int64 834102012
: string
| fid_tmp
: string
| facts
< row
: int64 850102069
: string
| fid_a
: string
| parents
< row
: int64 882102183
: string
| fid_b
: string
| children
< row
: int64 901578250
: string
| app
: string
| accounts
< row
: int64 930102354
: string
| geo
: string
| locations
< row
: int64 1029578706
: string
| app
: string
| orders
< row
: int64 1109578991
: string
| app
: string
| metrics
< row
: int64 1317579732
: string
| app
: string
| prices_history
< row
: int64 1333579789
: string
| app
: string
| prices
< row
: int64 1365579903
: string
| app
: string
| events
< row
: int64 1381579960
: string
| app
: string
| event_archive
< row
: int64 1413580074
: string
| app
: string
| TT_line_items_5441852A
< row
: int64 1477580302
: string
| app
: string
| contacts
< row
: int64 1509580416
: string
| dump
: string
| parents
< row
: int64 1621580815
: string
| dump
: string
| children
< row
: int64 1669580986
: string
| dump
: string
| audits
< row
: int64 1797581442
: string
| dump
: string
| events
< row
: int64 1813581499
: string
| dump
: string
| partitioned_keys
< row
: int64 1877581727
: string
| dump
: string
| partitioned_store
< row
: int64 1893581784
: string
| dump
: string
| documents
< row
: int64 2069582411
: string
| dump
: string
| TT_lines_7B5B524B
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
| chk_accounts_balance
: int64 997578592
: string
| ([balance]>=(0))
: bool false
: bool false
: bool false
< row
: int64 1029578706
: string
| chk_orders_note
: int64 1093578934
: string
| ([note]<>N'')
: bool false
: bool true
: bool true
< row
: int64 1029578706
: string
| chk_orders_total
: int64 1077578877
: string
| ([total]>=(0))
: bool false
: bool true
: bool false
< row
: int64 1413580074
: string
| CK__TT_line_ite__qty__standin63
: int64 1461580245
: string
| ([qty]>=(0))
: bool false
: bool false
: bool false
< row
: int64 1509580416
: string
| CK_parents_balance
: int64 1605580758
: string
| ([balance]>=(0))
: bool false
: bool false
: bool false
< row
: int64 1669580986
: string
| CK_audits_child
: int64 1765581328
: string
| ([child_id]>(0))
: bool true
: bool true
: bool false
< row
: int64 1669580986
: string
| CK_audits_nfr
: int64 1701581100
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 1669580986
: string
| CK_audits_parent
: int64 1733581214
: string
| ([parent_id]>(0))
: bool false
: bool true
: bool false
< row
: int64 2069582411
: string
| CK__TT_lines_7B__qty__standin64
: int64 2133582639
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
: int64 1061578820
: string
| an order belongs to an account
< row
: int64 1653580929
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
| 	WHERE s.name in (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| app
: string
| orders
: int64 1061578820
: string
| fk_orders_account
: string
| app
: string
| accounts
: int64 1
: int64 0
: bool true
: bool true
: bool false
: string
| account_id
: string
| id
< row
: string
| dump
: string
| children
: int64 1653580929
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
: int64 1749581271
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
: int64 1781581385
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
| fid_b
: string
| children
: int64 914102297
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
: int64 1
: bool false
: bool false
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
: int64 2099048
: string
| dump
: string
| contacts
< row
: int64 66099276
: string
| dump
: string
| new_table
< row
: int64 194099732
: string
| dump
: string
| stated
< row
: int64 258099960
: string
| dump
: string
| stated_columns
< row
: int64 290100074
: string
| dump
: string
| graph_a_people
< row
: int64 322100188
: string
| dump
: string
| graph_b_knows
< row
: int64 370100359
: string
| dump
: string
| graph_c_likes
< row
: int64 514100872
: string
| fid_trans_fn
: string
| items
< row
: int64 562101043
: string
| fid_sb_fn
: string
| lookup
< row
: int64 610101214
: string
| fid_sb_fn
: string
| items
< row
: int64 658101385
: string
| fid_iv
: string
| orders
< row
: int64 706101556
: string
| fid_tmp
: string
| prices
< row
: int64 770101784
: string
| fid_tmp_hist
: string
| prices
< row
: int64 802101898
: string
| fid_tmp
: string
| slots
< row
: int64 834102012
: string
| fid_tmp
: string
| facts
< row
: int64 850102069
: string
| fid_a
: string
| parents
< row
: int64 882102183
: string
| fid_b
: string
| children
< row
: int64 901578250
: string
| app
: string
| accounts
< row
: int64 930102354
: string
| geo
: string
| locations
< row
: int64 1029578706
: string
| app
: string
| orders
< row
: int64 1109578991
: string
| app
: string
| metrics
< row
: int64 1317579732
: string
| app
: string
| prices_history
< row
: int64 1333579789
: string
| app
: string
| prices
< row
: int64 1365579903
: string
| app
: string
| events
< row
: int64 1381579960
: string
| app
: string
| event_archive
< row
: int64 1477580302
: string
| app
: string
| contacts
< row
: int64 1509580416
: string
| dump
: string
| parents
< row
: int64 1621580815
: string
| dump
: string
| children
< row
: int64 1669580986
: string
| dump
: string
| audits
< row
: int64 1797581442
: string
| dump
: string
| events
< row
: int64 1813581499
: string
| dump
: string
| partitioned_keys
< row
: int64 1877581727
: string
| dump
: string
| partitioned_store
< row
: int64 1893581784
: string
| dump
: string
| documents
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
| customer accounts
< row
: int64 997578592
: string
| balance never negative
< row
: int64 1061578820
: string
| an order belongs to an account
< row
: int64 1141579105
: string
| order sequence
< row
: int64 1397580017
: string
| kept while disabled
< row
: int64 1509580416
: string
| parent rows
< row
: int64 1525580473
: string
| parent key
< row
: int64 1541580530
: string
| unique name
< row
: int64 1605580758
: string
| no debt
< row
: int64 1653580929
: string
| owned by a parent
< row
: int64 1941581955
: string
| view note
< row
: int64 1973582069
: string
| function note
< row
: int64 1989582126
: string
| procedure note
< row
: int64 2005582183
: string
| insert hook
< row
: int64 2021582240
: string
| sequence note
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 2099048
: int64 0
< row
: int64 66099276
: int64 0
< row
: int64 194099732
: int64 0
< row
: int64 258099960
: int64 0
< row
: int64 290100074
: int64 0
< row
: int64 322100188
: int64 0
< row
: int64 370100359
: int64 0
< row
: int64 514100872
: int64 0
< row
: int64 562101043
: int64 0
< row
: int64 610101214
: int64 0
< row
: int64 658101385
: int64 0
< row
: int64 706101556
: int64 0
< row
: int64 770101784
: int64 0
< row
: int64 802101898
: int64 0
< row
: int64 834102012
: int64 0
< row
: int64 850102069
: int64 2
< row
: int64 882102183
: int64 2
< row
: int64 901578250
: int64 3
< row
: int64 930102354
: int64 0
< row
: int64 1029578706
: int64 3
< row
: int64 1109578991
: int64 0
< row
: int64 1317579732
: int64 0
< row
: int64 1333579789
: int64 2
< row
: int64 1365579903
: int64 0
< row
: int64 1381579960
: int64 0
< row
: int64 1477580302
: int64 0
< row
: int64 1509580416
: int64 3
< row
: int64 1621580815
: int64 3
< row
: int64 1669580986
: int64 0
< row
: int64 1797581442
: int64 0
< row
: int64 1813581499
: int64 0
< row
: int64 1877581727
: int64 0
< row
: int64 1893581784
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
< row
: int64 706101556
: string
| valid_from
: string
| valid_to
: int64 2
: string
| fid_tmp_hist
: string
| prices
: int64 6
: string
| MONTH
< row
: int64 802101898
: string
| s
: string
| e
: int64 0
: null
: null
: null
: null
< row
: int64 1333579789
: string
| valid_from
: string
| valid_to
: int64 2
: string
| app
: string
| prices_history
: int64 6
: string
| MONTH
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
: int64 322100188
: string
| [EC_knows]
: bool false
: bool false
: string
| CASCADE
: string
| [dump].[graph_a_people] TO [dump].[graph_a_people]
< row
: int64 370100359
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
: int64 901578250
: string
| app
: string
| accounts
: string
| TABLE
: string
|
< row
: int64 1477580302
: string
| app
: string
| contacts
: string
| TABLE
: string
|
< row
: int64 1381579960
: string
| app
: string
| event_archive
: string
| TABLE
: string
|
< row
: int64 1365579903
: string
| app
: string
| events
: string
| TABLE
: string
|
< row
: int64 1109578991
: string
| app
: string
| metrics
: string
| TABLE
: string
|
< row
: int64 1029578706
: string
| app
: string
| orders
: string
| TABLE
: string
|
< row
: int64 1333579789
: string
| app
: string
| prices
: string
| TABLE
: string
|
< row
: int64 1317579732
: string
| app
: string
| prices_history
: string
| TABLE
: string
|
< row
: int64 1669580986
: string
| dump
: string
| audits
: string
| TABLE
: string
|
< row
: int64 1621580815
: string
| dump
: string
| children
: string
| TABLE
: string
|
< row
: int64 2099048
: string
| dump
: string
| contacts
: string
| TABLE
: string
|
< row
: int64 1893581784
: string
| dump
: string
| documents
: string
| TABLE
: string
|
< row
: int64 1797581442
: string
| dump
: string
| events
: string
| TABLE
: string
|
< row
: int64 290100074
: string
| dump
: string
| graph_a_people
: string
| TABLE
: string
| AS NODE
< row
: int64 322100188
: string
| dump
: string
| graph_b_knows
: string
| TABLE
: string
| AS EDGE
< row
: int64 370100359
: string
| dump
: string
| graph_c_likes
: string
| TABLE
: string
| AS EDGE
< row
: int64 66099276
: string
| dump
: string
| new_table
: string
| TABLE
: string
|
< row
: int64 1509580416
: string
| dump
: string
| parents
: string
| TABLE
: string
|
< row
: int64 1813581499
: string
| dump
: string
| partitioned_keys
: string
| TABLE
: string
|
< row
: int64 1877581727
: string
| dump
: string
| partitioned_store
: string
| TABLE
: string
|
< row
: int64 194099732
: string
| dump
: string
| stated
: string
| DISABLE
: string
|
< row
: int64 258099960
: string
| dump
: string
| stated_columns
: string
| TABLE
: string
|
< row
: int64 850102069
: string
| fid_a
: string
| parents
: string
| TABLE
: string
|
< row
: int64 882102183
: string
| fid_b
: string
| children
: string
| TABLE
: string
|
< row
: int64 658101385
: string
| fid_iv
: string
| orders
: string
| TABLE
: string
|
< row
: int64 610101214
: string
| fid_sb_fn
: string
| items
: string
| TABLE
: string
|
< row
: int64 562101043
: string
| fid_sb_fn
: string
| lookup
: string
| TABLE
: string
|
< row
: int64 834102012
: string
| fid_tmp
: string
| facts
: string
| TABLE
: string
|
< row
: int64 706101556
: string
| fid_tmp
: string
| prices
: string
| TABLE
: string
|
< row
: int64 802101898
: string
| fid_tmp
: string
| slots
: string
| TABLE
: string
|
< row
: int64 770101784
: string
| fid_tmp_hist
: string
| prices
: string
| TABLE
: string
|
< row
: int64 514100872
: string
| fid_trans_fn
: string
| items
: string
| TABLE
: string
|
< row
: int64 930102354
: string
| geo
: string
| locations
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'app',N'dbo',N'dump',N'fid_a',N'fid_b',N'fid_iv',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'geo')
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
| app
: string
| big_id
: bool false
: string
| bigint
: int64 8
: int64 19
: int64 0
: bool false
: null
< row
: string
| app
: string
| line_items
: bool true
: string
| table type
: int64 -1
: int64 0
: int64 0
: bool false
: string
| TT_line_items_5441852A
< row
: string
| app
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
| distinct_ids
: bool true
: string
| table type
: int64 -1
: int64 0
: int64 0
: bool false
: string
| TT_distinct_ids_09A971A2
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
| TT_lines_7B5B524B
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
: int64 1941581955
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
| app
: string
| v_open_accounts
: int64 1157579162
: string
| CREATE VIEW app.v_open_accounts AS
| 	SELECT id AS acct_id, email AS acct_email FROM app.accounts WHERE status = 'open';
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dump
: string
| new_view
: int64 82099333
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
: int64 1861581670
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
: int64 402100473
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
: int64 1957582012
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
: int64 1941581955
: string
| CREATE VIEW [dump].[v_parents] AS
| 	SELECT [id], [name] FROM [dump].[parents];
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 690101499
: string
| CREATE VIEW [fid_iv].[customer_totals] WITH SCHEMABINDING AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id];
: bool true
: bool false
: bool false
: bool true
: bool true
< row
: string
| fid_tmp
: string
| prices_all
: int64 786101841
: string
| CREATE VIEW [fid_tmp].[prices_all] AS SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL;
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
| app
: string
| seq_alias
: string
| [app].[big_id]
: int64 19
: int64 0
: string
| 1
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
< row
: string
| app
: string
| seq_decimal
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
| app
: string
| seq_orders
: string
| bigint
: int64 19
: int64 0
: string
| 10
: string
| 2
: string
| 1
: string
| 10000
: bool true
: string
| 50
: string
| order sequence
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
| app
: string
| fn_format_tag
: string
| CREATE FUNCTION app.fn_format_tag (@prefix NVARCHAR(16), @id BIGINT) RETURNS NVARCHAR(64) AS
| BEGIN
| 	RETURN @prefix + N'-' + CAST(@id AS NVARCHAR(20));
| END;
: null
: bool true
: bool true
< row
: string
| app
: string
| fn_orders_of
: string
| CREATE FUNCTION app.fn_orders_of (@account BIGINT) RETURNS TABLE AS
| 	RETURN (SELECT id, total FROM app.orders WHERE account_id = @account);
: null
: bool true
: bool true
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
< row
: string
| fid_sb_fn
: string
| lookup_value
: string
| CREATE FUNCTION [fid_sb_fn].[lookup_value]()
| RETURNS INT
| WITH SCHEMABINDING
| AS
| BEGIN
|     RETURN (SELECT ISNULL(MAX([id]), 0) FROM [fid_sb_fn].[lookup])
| END
: null
: bool true
: bool true
< row
: string
| fid_trans_fn
: string
| inner_value
: string
| CREATE FUNCTION [fid_trans_fn].[inner_value]()
| RETURNS INT
| AS
| BEGIN
|     RETURN 1
| END
: null
: bool true
: bool true
< row
: string
| fid_trans_fn
: string
| outer_value
: string
| CREATE FUNCTION [fid_trans_fn].[outer_value]()
| RETURNS INT
| AS
| BEGIN
|     RETURN [fid_trans_fn].[inner_value]()
| END
: null
: bool true
: bool true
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
| app
: string
| sp_account_orders
: string
| CREATE PROCEDURE app.sp_account_orders @account BIGINT AS
| BEGIN
| 	SELECT id, total FROM app.orders WHERE account_id = @account;
| 	SELECT COUNT(*) AS n FROM app.orders WHERE account_id = @account;
| END;
: null
: bool true
: bool true
< row
: string
| app
: string
| sp_order_total
: string
| CREATE PROCEDURE app.sp_order_total @id BIGINT, @total INT OUTPUT AS
| BEGIN
| 	SELECT @total = total FROM app.orders WHERE id = @id;
| END;
: null
: bool true
: bool true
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
| kept while disabled
< row
: int64 2005582183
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
: int64 146099561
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
: int64 130099504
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
: int64 450100644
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
: int64 466100701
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
: int64 1237579447
: string
| trg_open_accounts_io
: string
| INSERT
: string
| INSTEAD OF
: string
| CREATE TRIGGER app.trg_open_accounts_io ON app.v_open_accounts INSTEAD OF INSERT AS
| BEGIN
| 	SET NOCOUNT ON;
| END;
: string
| v_open_accounts
: string
| app
: string
| V 
: bool false
: bool true
: bool true
: null
< row
: int64 1285579618
: string
| trg_orders_bi
: string
| INSERT
: string
| AFTER
: string
| CREATE TRIGGER app.trg_orders_bi ON app.orders AFTER INSERT AS
| BEGIN
| 	UPDATE app.orders SET total = 0 WHERE total < 0 AND id IN (SELECT id FROM inserted);
| END;
: string
| orders
: string
| app
: string
| U 
: bool false
: bool true
: bool true
: null
< row
: int64 1397580017
: string
| trg_orders_off
: string
| DELETE
: string
| AFTER
: string
| CREATE TRIGGER app.trg_orders_off ON app.orders AFTER DELETE AS
| BEGIN
| 	SET NOCOUNT ON;
| END;
: string
| orders
: string
| app
: string
| U 
: bool true
: bool true
: bool true
: null
< row
: int64 2005582183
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
: int64 2053582354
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
< row
: string
| app
: string
| syn_accounts
: null
: null
: string
| app
: string
| accounts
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

== TestPortableStatements/2022 default#3

== TestPortableStatements/2022/backup/delete default#1
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z
> exec
| SELECT * INTO [pt_backup].[dbo].[bb1_children_pt_source] FROM (
|   SELECT [pt_source].[dump].[children].* FROM dump.children WHERE parent_id = 2) AS backup_table;
< ok 2 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, dump, children)', 'SCHEMA', 'dbo', 'TABLE', N'bb1_children_pt_source'
< ok 2 -
> exec
| DELETE FROM dump.children WHERE parent_id = 2;
< ok 2 -
> exec
| /*
| Original SQL:
| DELETE FROM dump.children WHERE parent_id = 2;
| */
| INSERT INTO [pt_source].[dump].[children] ([id], [parent_id], [status], [note]) SELECT [id], [parent_id], [status], [note] FROM [pt_backup].[dbo].[bb1_children_pt_source];
< ok 2 -
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z

== TestPortableStatements/2022/backup/delete_identity_with_trigger default#1
> query
| SELECT * FROM [app].[orders] ORDER BY 1
< result
< column "id" "BIGINT"
< column "account_id" "BIGINT"
< column "total" "INT"
< column "note" "NVARCHAR"
< column "row_guid" "UNIQUEIDENTIFIER"
< row
: int64 1
: int64 1
: int64 5
: string
| n1
: null
< row
: int64 2
: int64 1
: int64 20
: string
| n2
: null
< row
: int64 3
: int64 2
: int64 30
: string
| n3
: null
> exec
| SELECT * INTO [pt_backup].[dbo].[bb3_orders_pt_source] FROM (
|   SELECT [pt_source].[app].[orders].* FROM app.orders WHERE total > 10) AS backup_table;
< ok 2 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, app, orders)', 'SCHEMA', 'dbo', 'TABLE', N'bb3_orders_pt_source'
< ok 2 -
> exec
| DELETE FROM app.orders WHERE total > 10;
< ok 2 -
> exec
| /*
| Original SQL:
| DELETE FROM app.orders WHERE total > 10;
| */
| SET IDENTITY_INSERT [pt_source].[app].[orders] ON;
| INSERT INTO [pt_source].[app].[orders] ([id], [account_id], [total], [note], [row_guid]) SELECT [id], [account_id], [total], [note], [row_guid] FROM [pt_backup].[dbo].[bb3_orders_pt_source];
| SET IDENTITY_INSERT [pt_source].[app].[orders] OFF;
| EXEC('DBCC CHECKIDENT (''[pt_source].[app].[orders]'', RESEED)');
< ok 2 -
> query
| SELECT * FROM [app].[orders] ORDER BY 1
< result
< column "id" "BIGINT"
< column "account_id" "BIGINT"
< column "total" "INT"
< column "note" "NVARCHAR"
< column "row_guid" "UNIQUEIDENTIFIER"
< row
: int64 1
: int64 1
: int64 5
: string
| n1
: null
< row
: int64 2
: int64 1
: int64 20
: string
| n2
: null
< row
: int64 3
: int64 2
: int64 30
: string
| n3
: null

== TestPortableStatements/2022/backup/delete_other_schema default#1
> query
| SELECT * FROM [fid_b].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| SELECT * INTO [pt_backup].[dbo].[bb7_children_pt_source] FROM (
|   SELECT [pt_source].[fid_b].[children].* FROM fid_b.children WHERE parent_id = 1) AS backup_table;
< ok 1 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, fid_b, children)', 'SCHEMA', 'dbo', 'TABLE', N'bb7_children_pt_source'
< ok 2 -
> exec
| DELETE FROM fid_b.children WHERE parent_id = 1;
< ok 1 -
> exec
| /*
| Original SQL:
| DELETE FROM fid_b.children WHERE parent_id = 1;
| */
| INSERT INTO [pt_source].[fid_b].[children] ([id], [parent_id]) SELECT [id], [parent_id] FROM [pt_backup].[dbo].[bb7_children_pt_source];
< ok 1 -
> query
| SELECT * FROM [fid_b].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2

== TestPortableStatements/2022/backup/two_updates default#1
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z
> exec
| SELECT * INTO [pt_backup].[dbo].[bb5_children_pt_source] FROM (
|   SELECT [pt_source].[dump].[children].* FROM dump.children WHERE id = 1
|   UNION
|   SELECT [pt_source].[dump].[children].* FROM dump.children WHERE id = 3) AS backup_table;
< ok 2 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, dump, children)', 'SCHEMA', 'dbo', 'TABLE', N'bb5_children_pt_source'
< ok 2 -
> exec
| UPDATE dump.children SET status = 'a' WHERE id = 1;
| UPDATE dump.children SET note = N'q' WHERE id = 3;
< ok 2 -
> exec
| /*
| Original SQL:
| UPDATE dump.children SET status = 'a' WHERE id = 1;
| UPDATE dump.children SET note = N'q' WHERE id = 3;
| */
| MERGE INTO [pt_source].[dump].[children] AS t
| USING [pt_backup].[dbo].[bb5_children_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[status] = b.[status], t.[note] = b.[note]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [parent_id], [status], [note]) VALUES (b.[id], b.[parent_id], b.[status], b.[note]);
< ok 2 -
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z

== TestPortableStatements/2022/backup/update default#1
> query
| SELECT * FROM [dump].[parents] ORDER BY 1
< result
< column "id" "INT"
< column "name" "NVARCHAR"
< column "status" "VARCHAR"
< column "created_at" "DATETIME2"
< column "balance" "DECIMAL"
< column "computed" "DECIMAL"
< row
: int64 1
: string
| a
: string
| open
: time 2026-01-01T00:00:00Z
: bytes
| 1.00
: bytes
| 2.00
< row
: int64 2
: string
| b
: string
| open
: time 2026-01-02T00:00:00Z
: bytes
| 2.00
: bytes
| 3.00
< row
: int64 3
: string
| c
: string
| held
: time 2026-01-03T00:00:00Z
: bytes
| 3.00
: bytes
| 4.00
> exec
| SELECT * INTO [pt_backup].[dbo].[bb0_parents_pt_source] FROM (
|   SELECT [pt_source].[dump].[parents].* FROM dump.parents WHERE name = N'a') AS backup_table;
< ok 1 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, dump, parents)', 'SCHEMA', 'dbo', 'TABLE', N'bb0_parents_pt_source'
< ok 2 -
> exec
| UPDATE dump.parents SET status = 'closed', balance = balance + 1 WHERE name = N'a';
< ok 1 -
> exec
| /*
| Original SQL:
| UPDATE dump.parents SET status = 'closed', balance = balance + 1 WHERE name = N'a';
| */
| SET IDENTITY_INSERT [pt_source].[dump].[parents] ON;
| MERGE INTO [pt_source].[dump].[parents] AS t
| USING [pt_backup].[dbo].[bb0_parents_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[status] = b.[status], t.[balance] = b.[balance]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [name], [status], [created_at], [balance], [computed]) VALUES (b.[id], b.[name], b.[status], b.[created_at], b.[balance], b.[computed]);
|
| SET IDENTITY_INSERT [pt_source].[dump].[parents] OFF;
| EXEC('DBCC CHECKIDENT (''[pt_source].[dump].[parents]'', RESEED)');
< error
| 271 1 16 6 The column "computed" cannot be modified because it is either a computed column or is the result of a UNION operator.
> query
| SELECT * FROM [dump].[parents] ORDER BY 1
< result
< column "id" "INT"
< column "name" "NVARCHAR"
< column "status" "VARCHAR"
< column "created_at" "DATETIME2"
< column "balance" "DECIMAL"
< column "computed" "DECIMAL"
< row
: int64 1
: string
| a
: string
| closed
: time 2026-01-01T00:00:00Z
: bytes
| 2.00
: bytes
| 3.00
< row
: int64 2
: string
| b
: string
| open
: time 2026-01-02T00:00:00Z
: bytes
| 2.00
: bytes
| 3.00
< row
: int64 3
: string
| c
: string
| held
: time 2026-01-03T00:00:00Z
: bytes
| 3.00
: bytes
| 4.00

== TestPortableStatements/2022/backup/update_computed_and_xml_index default#1
> query
| SELECT * FROM [app].[accounts] ORDER BY 1
< result
< column "id" "BIGINT"
< column "email" "NVARCHAR"
< column "bio" "NVARCHAR"
< column "status" "VARCHAR"
< column "balance" "DECIMAL"
< column "flags" "VARBINARY"
< column "token" "UNIQUEIDENTIFIER"
< column "created_at" "DATETIME2"
< column "offset_at" "DATETIMEOFFSET"
< column "xml_doc" "XML"
< column "updated_at" "DATETIME2"
< column "email_lower" "NVARCHAR"
< row
: int64 1
: string
| a@x
: null
: string
| open
: bytes
| 1.0000
: null
: null
: time 2026-01-01T00:00:00Z
: null
: null
: null
: string
| a@x
< row
: int64 3
: string
| b@x
: null
: string
| open
: bytes
| 2.0000
: null
: null
: time 2026-01-02T00:00:00Z
: null
: null
: null
: string
| b@x
< row
: int64 5
: string
| c@x
: null
: string
| shut
: bytes
| 3.0000
: null
: null
: time 2026-01-03T00:00:00Z
: null
: null
: null
: string
| c@x
> exec
| SELECT * INTO [pt_backup].[dbo].[bb4_accounts_pt_source] FROM (
|   SELECT [pt_source].[app].[accounts].* FROM app.accounts WHERE status = 'open') AS backup_table;
< ok 2 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, app, accounts)', 'SCHEMA', 'dbo', 'TABLE', N'bb4_accounts_pt_source'
< ok 2 -
> exec
| UPDATE app.accounts SET balance = balance + 1, bio = N'b' WHERE status = 'open';
< ok 2 -
> exec
| /*
| Original SQL:
| UPDATE app.accounts SET balance = balance + 1, bio = N'b' WHERE status = 'open';
| */
| SET IDENTITY_INSERT [pt_source].[app].[accounts] ON;
| MERGE INTO [pt_source].[app].[accounts] AS t
| USING [pt_backup].[dbo].[bb4_accounts_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[balance] = b.[balance], t.[bio] = b.[bio]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [email], [bio], [status], [balance], [flags], [token], [created_at], [offset_at], [xml_doc], [updated_at], [email_lower]) VALUES (b.[id], b.[email], b.[bio], b.[status], b.[balance], b.[flags], b.[token], b.[created_at], b.[offset_at], b.[xml_doc], b.[updated_at], b.[email_lower]);
|
| SET IDENTITY_INSERT [pt_source].[app].[accounts] OFF;
| EXEC('DBCC CHECKIDENT (''[pt_source].[app].[accounts]'', RESEED)');
< error
| 271 1 16 6 The column "email_lower" cannot be modified because it is either a computed column or is the result of a UNION operator.
> query
| SELECT * FROM [app].[accounts] ORDER BY 1
< result
< column "id" "BIGINT"
< column "email" "NVARCHAR"
< column "bio" "NVARCHAR"
< column "status" "VARCHAR"
< column "balance" "DECIMAL"
< column "flags" "VARBINARY"
< column "token" "UNIQUEIDENTIFIER"
< column "created_at" "DATETIME2"
< column "offset_at" "DATETIMEOFFSET"
< column "xml_doc" "XML"
< column "updated_at" "DATETIME2"
< column "email_lower" "NVARCHAR"
< row
: int64 1
: string
| a@x
: string
| b
: string
| open
: bytes
| 2.0000
: null
: null
: time 2026-01-01T00:00:00Z
: null
: null
: null
: string
| a@x
< row
: int64 3
: string
| b@x
: string
| b
: string
| open
: bytes
| 3.0000
: null
: null
: time 2026-01-02T00:00:00Z
: null
: null
: null
: string
| b@x
< row
: int64 5
: string
| c@x
: null
: string
| shut
: bytes
| 3.0000
: null
: null
: time 2026-01-03T00:00:00Z
: null
: null
: null
: string
| c@x

== TestPortableStatements/2022/backup/update_join default#1
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z
> exec
| SELECT * INTO [pt_backup].[dbo].[bb2_children_pt_source] FROM (
|   SELECT [c].* FROM dump.children AS c JOIN dump.parents AS p ON p.id = c.parent_id WHERE p.name = N'a') AS backup_table;
< ok 1 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, dump, children)', 'SCHEMA', 'dbo', 'TABLE', N'bb2_children_pt_source'
< ok 2 -
> exec
| UPDATE c SET c.status = 'moved' FROM dump.children AS c JOIN dump.parents AS p ON p.id = c.parent_id WHERE p.name = N'a';
< ok 1 -
> exec
| /*
| Original SQL:
| UPDATE c SET c.status = 'moved' FROM dump.children AS c JOIN dump.parents AS p ON p.id = c.parent_id WHERE p.name = N'a';
| */
| MERGE INTO [pt_source].[dump].[children] AS t
| USING [pt_backup].[dbo].[bb2_children_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[status] = b.[status]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [parent_id], [status], [note]) VALUES (b.[id], b.[parent_id], b.[status], b.[note]);
< ok 1 -
> query
| SELECT * FROM [dump].[children] ORDER BY 1
< result
< column "id" "INT"
< column "parent_id" "INT"
< column "status" "VARCHAR"
< column "note" "NVARCHAR"
< row
: int64 1
: int64 1
: string
| new
: string
| x
< row
: int64 2
: int64 2
: string
| new
: null
< row
: int64 3
: int64 2
: string
| old
: string
| z

== TestPortableStatements/2022/backup/update_temporal default#1
> query
| SELECT * FROM [app].[prices] ORDER BY 1
< result
< column "id" "INT"
< column "amount" "DECIMAL"
< column "valid_to" "DATETIME2"
< row
: int64 1
: bytes
| 1.00
: time 9999-12-31T23:59:59.999Z
< row
: int64 2
: bytes
| 2.00
: time 9999-12-31T23:59:59.999Z
> exec
| SELECT * INTO [pt_backup].[dbo].[bb6_prices_pt_source] FROM (
|   SELECT [pt_source].[app].[prices].* FROM app.prices WHERE id = 1) AS backup_table;
< ok 1 -
> exec
| EXEC "pt_backup".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (pt_source, app, prices)', 'SCHEMA', 'dbo', 'TABLE', N'bb6_prices_pt_source'
< ok 2 -
> exec
| UPDATE app.prices SET amount = amount * 2 WHERE id = 1;
< ok 1 -
> exec
| /*
| Original SQL:
| UPDATE app.prices SET amount = amount * 2 WHERE id = 1;
| */
| MERGE INTO [pt_source].[app].[prices] AS t
| USING [pt_backup].[dbo].[bb6_prices_pt_source] AS b
|   ON t.[id] = b.[id]
| WHEN MATCHED THEN
|   UPDATE SET t.[amount] = b.[amount]
| WHEN NOT MATCHED THEN
|  INSERT ([id], [amount], [valid_from], [valid_to]) VALUES (b.[id], b.[amount], b.[valid_from], b.[valid_to]);
< error
| 207 1 16 11 Invalid column name 'valid_from'.
> query
| SELECT * FROM [app].[prices] ORDER BY 1
< result
< column "id" "INT"
< column "amount" "DECIMAL"
< column "valid_to" "DATETIME2"
< row
: int64 1
: bytes
| 2.00
: time 9999-12-31T23:59:59.999Z
< row
: int64 2
: bytes
| 2.00
: time 9999-12-31T23:59:59.999Z

== TestPortableStatements/2022/create_database/bracket default#1
> exec
| CREATE DATABASE "pt]bracket";
< ok 0 -
> query
| SELECT COUNT(*) FROM sys.databases WHERE name = @p1
: string
| pt]bracket
< result
< column "" "INT"
< row
: int64 1

== TestPortableStatements/2022/create_database/double_quote default#1
> exec
| CREATE DATABASE "pt ""quoted""";
< ok 0 -
> query
| SELECT COUNT(*) FROM sys.databases WHERE name = @p1
: string
| pt "quoted"
< result
< column "" "INT"
< row
: int64 1

== TestPortableStatements/2022/create_database/plain default#1
> exec
| CREATE DATABASE "pt_created";
< ok 0 -
> query
| SELECT COUNT(*) FROM sys.databases WHERE name = @p1
: string
| pt_created
< result
< column "" "INT"
< row
: int64 1

== TestPortableStatements/2022/create_database/space_and_unicode default#1
> exec
| CREATE DATABASE "pt ünïcode";
< ok 0 -
> query
| SELECT COUNT(*) FROM sys.databases WHERE name = @p1
: string
| pt ünïcode
< result
< column "" "INT"
< row
: int64 1

== TestPortableStatements/explain/2019/TEXT/cte_top mssql2019#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| WITH c AS (SELECT id, name FROM dump.parents) SELECT TOP (5) id FROM c ORDER BY name;
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| WITH c AS (SELECT id, name FROM dump.parents) SELECT TOP (5) id FROM c ORDER BY name;
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 3
: null
: null
: null
: float64 0.0032856001053005457
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Top(TOP EXPRESSION:((5)))
: int64 1
: int64 2
: int64 1
: string
| Top
: string
| Top
: string
| TOP EXPRESSION:((5))
: null
: float64 3
: float64 0
: float64 3.000000106112566e-07
: int64 11
: float64 0.0032856001053005457
: string
| [pt_source].[dump].[parents].[id]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Index Scan(OBJECT:([pt_source].[dump].[parents].[UQ_parents_name]), ORDERED FORWARD)
: int64 1
: int64 3
: int64 2
: string
| Index Scan
: string
| Index Scan
: string
| OBJECT:([pt_source].[dump].[parents].[UQ_parents_name]), ORDERED FORWARD
: string
| [pt_source].[dump].[parents].[id], [pt_source].[dump].[parents].[name]
: float64 3
: float64 0.0031250000465661287
: float64 0.00016029999824240804
: int64 115
: float64 0.003285299986600876
: string
| [pt_source].[dump].[parents].[id], [pt_source].[dump].[parents].[name]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2019/TEXT/indexed_view mssql2019#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| SELECT customer_id, order_count FROM fid_iv.customer_totals WITH (NOEXPAND);
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| SELECT customer_id, order_count FROM fid_iv.customer_totals WITH (NOEXPAND);
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 1
: null
: null
: null
: float64 0.0032830999698489904
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Index Scan(OBJECT:([pt_source].[fid_iv].[customer_totals].[IX_customer_totals_count]))
: int64 1
: int64 2
: int64 1
: string
| Index Scan
: string
| Index Scan
: string
| OBJECT:([pt_source].[fid_iv].[customer_totals].[IX_customer_totals_count])
: string
| [pt_source].[fid_iv].[customer_totals].[customer_id], [pt_source].[fid_iv].[customer_totals].[order_count]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 19
: float64 0.0032830999698489904
: string
| [pt_source].[fid_iv].[customer_totals].[customer_id], [pt_source].[fid_iv].[customer_totals].[order_count]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2019/TEXT/join_group mssql2019#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| SELECT a.id, COUNT(*) AS n FROM app.accounts AS a JOIN app.orders AS o ON o.account_id = a.id GROUP BY a.id;
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| SELECT a.id, COUNT(*) AS n FROM app.accounts AS a JOIN app.orders AS o ON o.account_id = a.id GROUP BY a.id;
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 1.3333333730697632
: null
: null
: null
: float64 0.006776586640626192
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Compute Scalar(DEFINE:([Expr1002]=CONVERT_IMPLICIT(int,[Expr1005],0)))
: int64 1
: int64 2
: int64 1
: string
| Compute Scalar
: string
| Compute Scalar
: string
| DEFINE:([Expr1002]=CONVERT_IMPLICIT(int,[Expr1005],0))
: string
| [Expr1002]=CONVERT_IMPLICIT(int,[Expr1005],0)
: float64 1.3333333730697632
: float64 0
: float64 0
: int64 19
: float64 0.006776586640626192
: string
| [a].[id], [Expr1002]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Stream Aggregate(GROUP BY:([a].[id]) DEFINE:([Expr1005]=Count(*)))
: int64 1
: int64 3
: int64 2
: string
| Stream Aggregate
: string
| Aggregate
: string
| GROUP BY:([a].[id])
: string
| [Expr1005]=Count(*)
: float64 1.3333333730697632
: float64 0
: float64 2.0666666387114674e-06
: int64 19
: float64 0.006776586640626192
: string
| [a].[id], [Expr1005]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|             |--Nested Loops(Inner Join, WHERE:([pt_source].[app].[accounts].[id] as [a].[id]=[pt_source].[app].[orders].[account_id] as [o].[account_id]))
: int64 1
: int64 4
: int64 3
: string
| Nested Loops
: string
| Inner Join
: string
| WHERE:([pt_source].[app].[accounts].[id] as [a].[id]=[pt_source].[app].[orders].[account_id] as [o].[account_id])
: null
: float64 2.3333332538604736
: float64 0
: float64 3.7620000512106344e-05
: int64 15
: float64 0.00677452003583312
: string
| [a].[id]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                  |--Index Scan(OBJECT:([pt_source].[app].[accounts].[uk_accounts_email] AS [a]))
: int64 1
: int64 5
: int64 4
: string
| Index Scan
: string
| Index Scan
: string
| OBJECT:([pt_source].[app].[accounts].[uk_accounts_email] AS [a])
: string
| [a].[id]
: float64 3
: float64 0.0031250000465661287
: float64 0.00016029999824240804
: int64 15
: float64 0.003285299986600876
: string
| [a].[id]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                  |--Clustered Index Scan(OBJECT:([pt_source].[app].[orders].[PK__orders__standin23] AS [o]))
: int64 1
: int64 6
: int64 4
: string
| Clustered Index Scan
: string
| Clustered Index Scan
: string
| OBJECT:([pt_source].[app].[orders].[PK__orders__standin23] AS [o])
: string
| [o].[account_id]
: float64 3
: float64 0.003203500062227249
: float64 8.179999713320285e-05
: int64 15
: float64 0.003448900068178773
: string
| [o].[account_id]
: null
: string
| PLAN_ROW
: bool false
: float64 3
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2019/TEXT/select mssql2019#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| SELECT id, email FROM app.accounts WHERE status = 'open';
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| SELECT id, email FROM app.accounts WHERE status = 'open';
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 2
: null
: null
: null
: float64 0.003284200094640255
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Index Seek(OBJECT:([pt_source].[app].[accounts].[idx_accounts_status]), SEEK:([pt_source].[app].[accounts].[status]='open') ORDERED FORWARD)
: int64 1
: int64 2
: int64 1
: string
| Index Seek
: string
| Index Seek
: string
| OBJECT:([pt_source].[app].[accounts].[idx_accounts_status]), SEEK:([pt_source].[app].[accounts].[status]='open') ORDERED FORWARD
: string
| [pt_source].[app].[accounts].[id], [pt_source].[app].[accounts].[email]
: float64 2
: float64 0.0031250000465661287
: float64 0.00015920000441838056
: int64 209
: float64 0.003284200094640255
: string
| [pt_source].[app].[accounts].[id], [pt_source].[app].[accounts].[email]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2019/TEXT/temporal mssql2019#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| SELECT id, amount FROM fid_tmp.prices FOR SYSTEM_TIME ALL WHERE id = 1;
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| SELECT id, amount FROM fid_tmp.prices FOR SYSTEM_TIME ALL WHERE id = 1;
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 2
: null
: null
: null
: float64 0.006568459793925285
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Concatenation
: int64 1
: int64 2
: int64 1
: string
| Concatenation
: string
| Concatenation
: null
: string
| [Union1005] = ([pt_source].[fid_tmp].[prices].[id], [pt_source].[fid_tmp_hist].[prices].[id]), [Union1006] = ([pt_source].[fid_tmp].[prices].[amount], [pt_source].[fid_tmp_hist].[prices].[amount])
: float64 2
: float64 0
: float64 2.0000000233721948e-07
: int64 20
: float64 0.006568459793925285
: string
| [Union1005], [Union1006]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Clustered Index Seek(OBJECT:([pt_source].[fid_tmp].[prices].[PK_prices]), SEEK:([pt_source].[fid_tmp].[prices].[id]=(1)),  WHERE:([pt_source].[fid_tmp].[prices].[valid_from]<[pt_source].[fid_tmp].[prices].[valid_to] OR [pt_source].[fid_tmp].[prices].[valid_from]>[pt_source].[fid_tmp].[prices].[valid_to]) ORDERED FORWARD)
: int64 1
: int64 3
: int64 2
: string
| Clustered Index Seek
: string
| Clustered Index Seek
: string
| OBJECT:([pt_source].[fid_tmp].[prices].[PK_prices]), SEEK:([pt_source].[fid_tmp].[prices].[id]=(1)),  WHERE:([pt_source].[fid_tmp].[prices].[valid_from]<[pt_source].[fid_tmp].[prices].[valid_to] OR [pt_source].[fid_tmp].[prices].[valid_from]>[pt_source].[fid_tmp].[prices].[valid_to]) ORDERED FORWARD
: string
| [pt_source].[fid_tmp].[prices].[id], [pt_source].[fid_tmp].[prices].[amount]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 34
: float64 0.0032830999698489904
: string
| [pt_source].[fid_tmp].[prices].[id], [pt_source].[fid_tmp].[prices].[amount]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Clustered Index Scan(OBJECT:([pt_source].[fid_tmp_hist].[prices].[ix_prices]), WHERE:([pt_source].[fid_tmp_hist].[prices].[valid_to]>=dateadd(month,(-6),sysutcdatetime()) AND [pt_source].[fid_tmp_hist].[prices].[id]=(1) AND [pt_source].[fid_tmp_hist].[prices].[valid_from]<>[pt_source].[fid_tmp_hist].[prices].[valid_to]))
: int64 1
: int64 4
: int64 2
: string
| Clustered Index Scan
: string
| Clustered Index Scan
: string
| OBJECT:([pt_source].[fid_tmp_hist].[prices].[ix_prices]), WHERE:([pt_source].[fid_tmp_hist].[prices].[valid_to]>=dateadd(month,(-6),sysutcdatetime()) AND [pt_source].[fid_tmp_hist].[prices].[id]=(1) AND [pt_source].[fid_tmp_hist].[prices].[valid_from]<>[pt_source].[fid_tmp_hist].[prices].[valid_to])
: string
| [pt_source].[fid_tmp_hist].[prices].[id], [pt_source].[fid_tmp_hist].[prices].[amount]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 34
: float64 0.0032830999698489904
: string
| [pt_source].[fid_tmp_hist].[prices].[id], [pt_source].[fid_tmp_hist].[prices].[amount]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2019/TEXT/update mssql2019#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| UPDATE dump.children SET status = 'x' WHERE id = 1;
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| UPDATE dump.children SET status = 'x' WHERE id = 1;
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 1
: null
: null
: null
: float64 0.04324091225862503
: null
: null
: string
| UPDATE
: bool false
: null
< row
: string
|   |--Table Update(OBJECT:([pt_source].[dump].[children]), OBJECT:([pt_source].[dump].[children].[IX_children_status]), OBJECT:([pt_source].[dump].[children].[IX_children_status_note]), OBJECT:([pt_source].[dump].[children].[IX_children_open]), SET:([pt_source].[dump].[children].[status] = RaiseIfNullUpdate([Expr1003])))
: int64 1
: int64 3
: int64 1
: string
| Table Update
: string
| Update
: string
| OBJECT:([pt_source].[dump].[children]), OBJECT:([pt_source].[dump].[children].[IX_children_status]), OBJECT:([pt_source].[dump].[children].[IX_children_status_note]), OBJECT:([pt_source].[dump].[children].[IX_children_open]), SET:([pt_source].[dump].[children].[status] = RaiseIfNullUpdate([Expr1003]))
: null
: float64 1
: float64 0.036666665226221085
: float64 3.666666771096061e-06
: int64 9
: float64 0.04324091225862503
: null
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Compute Scalar(DEFINE:([Expr1008]=[Expr1008], [Expr1009]=[Expr1009], [Expr1010]=[Expr1010]))
: int64 1
: int64 4
: int64 3
: string
| Compute Scalar
: string
| Compute Scalar
: string
| DEFINE:([Expr1008]=[Expr1008], [Expr1009]=[Expr1009], [Expr1010]=[Expr1010])
: string
| [Expr1008]=[Expr1008], [Expr1009]=[Expr1009], [Expr1010]=[Expr1010]
: float64 1
: float64 0
: float64 1.0000000116860974e-07
: int64 41
: float64 0.0065705799497663975
: string
| [Bmk1000], [Expr1003], [Expr1008], [Expr1009], [Expr1010]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|             |--Compute Scalar(DEFINE:([Expr1003]=CONVERT_IMPLICIT(varchar(20),[@1],0), [Expr1008]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1009]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1010]=CASE WHEN [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL AND [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL THEN CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END ELSE (0) END))
: int64 1
: int64 5
: int64 4
: string
| Compute Scalar
: string
| Compute Scalar
: string
| DEFINE:([Expr1003]=CONVERT_IMPLICIT(varchar(20),[@1],0), [Expr1008]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1009]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1010]=CASE WHEN [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL AND [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL THEN CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END ELSE (0) END)
: string
| [Expr1003]=CONVERT_IMPLICIT(varchar(20),[@1],0), [Expr1008]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1009]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1010]=CASE WHEN [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL AND [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL THEN CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END ELSE (0) END
: float64 1
: float64 0
: float64 1.0000000116860974e-07
: int64 41
: float64 0.0065705799497663975
: string
| [Bmk1000], [Expr1003], [Expr1008], [Expr1009], [Expr1010]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                  |--Top(TOP EXPRESSION:((1)))
: int64 1
: int64 6
: int64 5
: string
| Top
: string
| Top
: string
| TOP EXPRESSION:((1))
: null
: float64 1
: float64 0
: float64 1.0000000116860974e-07
: int64 85
: float64 0.006570479832589626
: string
| [Bmk1000], [pt_source].[dump].[children].[parent_id], [pt_source].[dump].[children].[status], [pt_source].[dump].[children].[note]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                       |--Nested Loops(Inner Join, OUTER REFERENCES:([Bmk1000]))
: int64 1
: int64 7
: int64 6
: string
| Nested Loops
: string
| Inner Join
: string
| OUTER REFERENCES:([Bmk1000])
: null
: float64 1
: float64 0
: float64 4.179999905318255e-06
: int64 85
: float64 0.0065703801810741425
: string
| [Bmk1000], [pt_source].[dump].[children].[parent_id], [pt_source].[dump].[children].[status], [pt_source].[dump].[children].[note]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                            |--Index Seek(OBJECT:([pt_source].[dump].[children].[PK_children]), SEEK:([pt_source].[dump].[children].[id]=CONVERT_IMPLICIT(int,[@2],0)) ORDERED FORWARD)
: int64 1
: int64 8
: int64 7
: string
| Index Seek
: string
| Index Seek
: string
| OBJECT:([pt_source].[dump].[children].[PK_children]), SEEK:([pt_source].[dump].[children].[id]=CONVERT_IMPLICIT(int,[@2],0)) ORDERED FORWARD
: string
| [Bmk1000]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 15
: float64 0.0032830999698489904
: string
| [Bmk1000]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                            |--RID Lookup(OBJECT:([pt_source].[dump].[children]), SEEK:([Bmk1000]=[Bmk1000]) LOOKUP ORDERED FORWARD)
: int64 1
: int64 10
: int64 7
: string
| RID Lookup
: string
| RID Lookup
: string
| OBJECT:([pt_source].[dump].[children]), SEEK:([Bmk1000]=[Bmk1000]) LOOKUP ORDERED FORWARD
: string
| [pt_source].[dump].[children].[parent_id], [pt_source].[dump].[children].[status], [pt_source].[dump].[children].[note]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 77
: float64 0.0032830999698489904
: string
| [pt_source].[dump].[children].[parent_id], [pt_source].[dump].[children].[status], [pt_source].[dump].[children].[note]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2019/XML/cte_top mssql2019#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| WITH c AS (SELECT id, name FROM dump.parents) SELECT TOP (5) id FROM c ORDER BY name;
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.539" Build="15.0.4520.7"><BatchSequence><Batch><Statements><StmtSimple StatementText="WITH c AS (SELECT id, name FROM dump.parents) SELECT TOP (5) id FROM c ORDER BY name" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032856" StatementEstRows="3" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0xF2F6A0CD17B7F03F" QueryPlanHash="0x076A5E6899A279FA" CardinalityEstimationModelVersion="150"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Top" LogicalOp="Top" EstimateRows="3" EstimateIO="0" EstimateCPU="3e-07" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032856" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="id"></ColumnReference></OutputList><Top RowCount="0" IsPercent="0" WithTies="0"><TopExpression><ScalarOperator ScalarString="(5)"><Const ConstValue="(5)"></Const></ScalarOperator></TopExpression><RelOp NodeId="1" PhysicalOp="Index Scan" LogicalOp="Index Scan" EstimateRows="3" EstimatedRowsRead="3" EstimateIO="0.003125" EstimateCPU="0.0001603" AvgRowSize="115" EstimatedTotalSubtreeCost="0.0032853" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="name"></ColumnReference></OutputList><IndexScan Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="name"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[dump]" Table="[parents]" Index="[UQ_parents_name]" IndexKind="NonClustered" Storage="RowStore"></Object></IndexScan></RelOp></Top></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2019/XML/indexed_view mssql2019#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| SELECT customer_id, order_count FROM fid_iv.customer_totals WITH (NOEXPAND);
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.539" Build="15.0.4520.7"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT customer_id, order_count FROM fid_iv.customer_totals WITH (NOEXPAND)" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032831" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0x4D787A10F44F4B59" QueryPlanHash="0xADF3B7228CD0FA9A" CardinalityEstimationModelVersion="150"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Index Scan" LogicalOp="Index Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="19" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Column="customer_id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Column="order_count"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="1" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Column="customer_id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Column="order_count"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Index="[IX_customer_totals_count]" IndexKind="ViewNonClustered" Storage="RowStore"></Object></IndexScan></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2019/XML/join_group mssql2019#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| SELECT a.id, COUNT(*) AS n FROM app.accounts AS a JOIN app.orders AS o ON o.account_id = a.id GROUP BY a.id;
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.539" Build="15.0.4520.7"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT a.id, COUNT(*) AS n FROM app.accounts AS a JOIN app.orders AS o ON o.account_id = a.id GROUP BY a.id" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.00677659" StatementEstRows="1.33333" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x3C1F56B569096F9E" QueryPlanHash="0xF85815A156C77AED" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="150"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><OptimizerStatsUsage><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[_WA_Sys_00000002_2A4B4B5E]" Table="[orders]" Schema="[app]" Database="[pt_source]"></StatisticsInfo><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[PK__accounts__standin21]" Table="[accounts]" Schema="[app]" Database="[pt_source]"></StatisticsInfo></OptimizerStatsUsage><RelOp NodeId="0" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1.33333" EstimateIO="0" EstimateCPU="0" AvgRowSize="19" EstimatedTotalSubtreeCost="0.00677659" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference><ColumnReference Column="Expr1002"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Column="Expr1002"></ColumnReference><ScalarOperator ScalarString="CONVERT_IMPLICIT(int,[Expr1005],0)"><Convert DataType="int" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="Expr1005"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="1" PhysicalOp="Stream Aggregate" LogicalOp="Aggregate" EstimateRows="1.33333" EstimateIO="0" EstimateCPU="2.06667e-06" AvgRowSize="19" EstimatedTotalSubtreeCost="0.00677659" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference><ColumnReference Column="Expr1005"></ColumnReference></OutputList><StreamAggregate><DefinedValues><DefinedValue><ColumnReference Column="Expr1005"></ColumnReference><ScalarOperator ScalarString="Count(*)"><Aggregate AggType="countstar" Distinct="0"></Aggregate></ScalarOperator></DefinedValue></DefinedValues><GroupBy><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></GroupBy><RelOp NodeId="2" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="2.33333" EstimateIO="0" EstimateCPU="3.762e-05" AvgRowSize="15" EstimatedTotalSubtreeCost="0.00677452" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></OutputList><NestedLoops Optimized="0"><Predicate><ScalarOperator ScalarString="[pt_source].[app].[accounts].[id] as [a].[id]=[pt_source].[app].[orders].[account_id] as [o].[account_id]"><Compare CompareOp="EQ"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[app]" Table="[orders]" Alias="[o]" Column="account_id"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator></Predicate><RelOp NodeId="3" PhysicalOp="Index Scan" LogicalOp="Index Scan" EstimateRows="3" EstimatedRowsRead="3" EstimateIO="0.003125" EstimateCPU="0.0001603" AvgRowSize="15" EstimatedTotalSubtreeCost="0.0032853" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[app]" Table="[accounts]" Index="[uk_accounts_email]" Alias="[a]" IndexKind="NonClustered" Storage="RowStore"></Object></IndexScan></RelOp><RelOp NodeId="4" PhysicalOp="Clustered Index Scan" LogicalOp="Clustered Index Scan" EstimateRows="3" EstimatedRowsRead="3" EstimateIO="0.0032035" EstimateCPU="8.18e-05" AvgRowSize="15" EstimatedTotalSubtreeCost="0.0034489" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="2" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[orders]" Alias="[o]" Column="account_id"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[app]" Table="[orders]" Alias="[o]" Column="account_id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[app]" Table="[orders]" Index="[PK__orders__standin23]" Alias="[o]" IndexKind="Clustered" Storage="RowStore"></Object></IndexScan></RelOp></NestedLoops></RelOp></StreamAggregate></RelOp></ComputeScalar></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2019/XML/select mssql2019#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| SELECT id, email FROM app.accounts WHERE status = 'open';
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.539" Build="15.0.4520.7"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT id, email FROM app.accounts WHERE status = &apos;open&apos;" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032842" StatementEstRows="2" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x64D4D8E43CFA0652" QueryPlanHash="0xA9840AB5AD67F6B9" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="150" ParameterizedText="(@1 varchar(8000))SELECT [id],[email] FROM [app].[accounts] WHERE [status]=@1"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><UnmatchedIndexes><Parameterization><Object Database="[pt_source]" Schema="[app]" Table="[accounts]" Index="[idx_accounts_status]"></Object></Parameterization></UnmatchedIndexes><Warnings UnmatchedIndexes="1"></Warnings><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><OptimizerStatsUsage><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[idx_accounts_status]" Table="[accounts]" Schema="[app]" Database="[pt_source]"></StatisticsInfo></OptimizerStatsUsage><RelOp NodeId="0" PhysicalOp="Index Seek" LogicalOp="Index Seek" EstimateRows="2" EstimatedRowsRead="2" EstimateIO="0.003125" EstimateCPU="0.0001592" AvgRowSize="209" EstimatedTotalSubtreeCost="0.0032842" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="email"></ColumnReference></OutputList><IndexScan Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="email"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[app]" Table="[accounts]" Index="[idx_accounts_status]" Filtered="1" IndexKind="NonClustered" Storage="RowStore"></Object><SeekPredicates><SeekPredicateNew><SeekKeys><Prefix ScanType="EQ"><RangeColumns><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="status"></ColumnReference></RangeColumns><RangeExpressions><ScalarOperator ScalarString="&apos;open&apos;"><Const ConstValue="&apos;open&apos;"></Const></ScalarOperator></RangeExpressions></Prefix></SeekKeys></SeekPredicateNew></SeekPredicates></IndexScan></RelOp><ParameterList><ColumnReference Column="@1" ParameterDataType="varchar(8000)" ParameterCompiledValue="&apos;open&apos;"></ColumnReference></ParameterList></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2019/XML/temporal mssql2019#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| SELECT id, amount FROM fid_tmp.prices FOR SYSTEM_TIME ALL WHERE id = 1;
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.539" Build="15.0.4520.7"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT id, amount FROM fid_tmp.prices FOR SYSTEM_TIME ALL WHERE id = 1" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.00656846" StatementEstRows="2" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0xD8CDD74932B502E1" QueryPlanHash="0x0D562F8A3139F447" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="150"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Concatenation" LogicalOp="Concatenation" EstimateRows="2" EstimateIO="0" EstimateCPU="2e-07" AvgRowSize="20" EstimatedTotalSubtreeCost="0.00656846" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Union1005"></ColumnReference><ColumnReference Column="Union1006"></ColumnReference></OutputList><Concat><DefinedValues><DefinedValue><ColumnReference Column="Union1005"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Column="Union1006"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="amount"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="amount"></ColumnReference></DefinedValue></DefinedValues><RelOp NodeId="1" PhysicalOp="Clustered Index Seek" LogicalOp="Clustered Index Seek" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="34" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="amount"></ColumnReference></OutputList><IndexScan Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="amount"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Index="[PK_prices]" IndexKind="Clustered" Storage="RowStore"></Object><SeekPredicates><SeekPredicateNew><SeekKeys><Prefix ScanType="EQ"><RangeColumns><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="id"></ColumnReference></RangeColumns><RangeExpressions><ScalarOperator ScalarString="(1)"><Const ConstValue="(1)"></Const></ScalarOperator></RangeExpressions></Prefix></SeekKeys></SeekPredicateNew></SeekPredicates><Predicate><ScalarOperator ScalarString="[pt_source].[fid_tmp].[prices].[valid_from]&lt;[pt_source].[fid_tmp].[prices].[valid_to] OR [pt_source].[fid_tmp].[prices].[valid_from]&gt;[pt_source].[fid_tmp].[prices].[valid_to]"><Logical Operation="OR"><ScalarOperator><Compare CompareOp="LT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="valid_from"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="valid_to"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="GT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="valid_from"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="valid_to"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator></Logical></ScalarOperator></Predicate></IndexScan></RelOp><RelOp NodeId="2" PhysicalOp="Clustered Index Scan" LogicalOp="Clustered Index Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="34" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="amount"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="amount"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Index="[ix_prices]" IndexKind="Clustered" Storage="RowStore"></Object><Predicate><ScalarOperator ScalarString="[pt_source].[fid_tmp_hist].[prices].[valid_to]&gt;=dateadd(month,(-6),sysutcdatetime()) AND [pt_source].[fid_tmp_hist].[prices].[id]=(1) AND [pt_source].[fid_tmp_hist].[prices].[valid_from]&lt;&gt;[pt_source].[fid_tmp_hist].[prices].[valid_to]"><Logical Operation="AND"><ScalarOperator><Compare CompareOp="GE"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="valid_to"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Column="ConstExpr1009"><ScalarOperator><Intrinsic FunctionName="dateadd"><ScalarOperator><Const ConstValue="(2)"></Const></ScalarOperator><ScalarOperator><Const ConstValue="(-6)"></Const></ScalarOperator><ScalarOperator><Intrinsic FunctionName="sysutcdatetime"></Intrinsic></ScalarOperator></Intrinsic></ScalarOperator></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="EQ"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="NE"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="valid_from"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="valid_to"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator></Logical></ScalarOperator></Predicate></IndexScan></RelOp></Concat></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2019/XML/update mssql2019#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| UPDATE dump.children SET status = 'x' WHERE id = 1;
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.539" Build="15.0.4520.7"><BatchSequence><Batch><Statements><StmtSimple StatementText="UPDATE dump.children SET status = &apos;x&apos; WHERE id = 1" StatementId="1" StatementCompId="1" StatementType="UPDATE" RetrievedFromCache="false" StatementSubTreeCost="0.0432409" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0xD9D1287F4B7CA30E" QueryPlanHash="0x1960C817A954C44F" CardinalityEstimationModelVersion="150" ParameterizedText="(@1 varchar(8000),@2 tinyint)UPDATE [dump].[children] set [status] = @1  WHERE [id]=@2"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="56" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="1" PhysicalOp="Table Update" LogicalOp="Update" EstimateRows="1" EstimateIO="0.0366667" EstimateCPU="3.66667e-06" AvgRowSize="9" EstimatedTotalSubtreeCost="0.0432409" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList></OutputList><Update DMLRequestSort="0"><Object Database="[pt_source]" Schema="[dump]" Table="[children]" IndexKind="Heap" Storage="RowStore"></Object><Object Database="[pt_source]" Schema="[dump]" Table="[children]" Index="[IX_children_status]" IndexKind="NonClustered" Storage="RowStore"></Object><Object Database="[pt_source]" Schema="[dump]" Table="[children]" Index="[IX_children_status_note]" IndexKind="NonClustered" Storage="RowStore"></Object><Object Database="[pt_source]" Schema="[dump]" Table="[children]" Index="[IX_children_open]" Filtered="1" IndexKind="NonClustered" Storage="RowStore"></Object><SetPredicate><ScalarOperator ScalarString="[pt_source].[dump].[children].[status] = RaiseIfNullUpdate([Expr1003])"><ScalarExpressionList><ScalarOperator><MultipleAssign><Assign><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference><ScalarOperator><Intrinsic FunctionName="RaiseIfNullUpdate"><ScalarOperator><Identifier><ColumnReference Column="Expr1003"></ColumnReference></Identifier></ScalarOperator></Intrinsic></ScalarOperator></Assign></MultipleAssign></ScalarOperator></ScalarExpressionList></ScalarOperator></SetPredicate><RelOp NodeId="2" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="41" EstimatedTotalSubtreeCost="0.00657058" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Column="Expr1003"></ColumnReference><ColumnReference Column="Expr1008"></ColumnReference><ColumnReference Column="Expr1009"></ColumnReference><ColumnReference Column="Expr1010"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Column="Expr1008"></ColumnReference><ScalarOperator ScalarString="[Expr1008]"><Identifier><ColumnReference Column="Expr1008"></ColumnReference></Identifier></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1009"></ColumnReference><ScalarOperator ScalarString="[Expr1009]"><Identifier><ColumnReference Column="Expr1009"></ColumnReference></Identifier></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1010"></ColumnReference><ScalarOperator ScalarString="[Expr1010]"><Identifier><ColumnReference Column="Expr1010"></ColumnReference></Identifier></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="3" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="41" EstimatedTotalSubtreeCost="0.00657058" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Column="Expr1003"></ColumnReference><ColumnReference Column="Expr1008"></ColumnReference><ColumnReference Column="Expr1009"></ColumnReference><ColumnReference Column="Expr1010"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Column="Expr1003"></ColumnReference><ScalarOperator ScalarString="CONVERT_IMPLICIT(varchar(20),[@1],0)"><Convert DataType="varchar" Length="20" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@1"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1008"></ColumnReference><ScalarOperator ScalarString="CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END"><IF><Condition><ScalarOperator><IF><Condition><ScalarOperator><Compare CompareOp="BINARY IS"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Convert DataType="varchar" Length="20" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@1"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></Compare></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Else></IF></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Else></IF></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1009"></ColumnReference><ScalarOperator ScalarString="CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END"><IF><Condition><ScalarOperator><IF><Condition><ScalarOperator><Compare CompareOp="BINARY IS"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Convert DataType="varchar" Length="20" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@1"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></Compare></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Else></IF></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Else></IF></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1010"></ColumnReference><ScalarOperator ScalarString="CASE WHEN [pt_source].[dump].[children].[parent_id]&gt;(0) AND [pt_source].[dump].[children].[note] IS NOT NULL AND [pt_source].[dump].[children].[parent_id]&gt;(0) AND [pt_source].[dump].[children].[note] IS NOT NULL THEN CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END ELSE (0) END"><IF><Condition><ScalarOperator><Logical Operation="AND"><ScalarOperator><Logical Operation="AND"><ScalarOperator><Compare CompareOp="GT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="IS NOT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="NULL"></Const></ScalarOperator></Compare></ScalarOperator></Logical></ScalarOperator><ScalarOperator><Logical Operation="AND"><ScalarOperator><Compare CompareOp="GT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="IS NOT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="NULL"></Const></ScalarOperator></Compare></ScalarOperator></Logical></ScalarOperator></Logical></ScalarOperator></Condition><Then><ScalarOperator><IF><Condition><ScalarOperator><IF><Condition><ScalarOperator><Compare CompareOp="BINARY IS"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Convert DataType="varchar" Length="20" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@1"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></Compare></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Else></IF></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Else></IF></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Else></IF></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="4" PhysicalOp="Top" LogicalOp="Top" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="85" EstimatedTotalSubtreeCost="0.00657048" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></OutputList><Top RowCount="0" IsPercent="0" WithTies="0"><TopExpression><ScalarOperator ScalarString="(1)"><Const ConstValue="(1)"></Const></ScalarOperator></TopExpression><RelOp NodeId="5" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1" EstimateIO="0" EstimateCPU="4.18e-06" AvgRowSize="85" EstimatedTotalSubtreeCost="0.00657038" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></OutputList><NestedLoops Optimized="0"><OuterReferences><ColumnReference Column="Bmk1000"></ColumnReference></OuterReferences><RelOp NodeId="6" PhysicalOp="Index Seek" LogicalOp="Index Seek" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="15" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference></OutputList><IndexScan Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Column="Bmk1000"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[dump]" Table="[children]" Index="[PK_children]" IndexKind="NonClustered" Storage="RowStore"></Object><SeekPredicates><SeekPredicateNew><SeekKeys><Prefix ScanType="EQ"><RangeColumns><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="id"></ColumnReference></RangeColumns><RangeExpressions><ScalarOperator ScalarString="CONVERT_IMPLICIT(int,[@2],0)"><Convert DataType="int" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@2"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></RangeExpressions></Prefix></SeekKeys></SeekPredicateNew></SeekPredicates></IndexScan></RelOp><RelOp NodeId="8" PhysicalOp="RID Lookup" LogicalOp="RID Lookup" EstimateRows="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="77" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></OutputList><IndexScan Lookup="1" Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[dump]" Table="[children]" TableReferenceId="-1" IndexKind="Heap" Storage="RowStore"></Object><SeekPredicates><SeekPredicateNew><SeekKeys><Prefix ScanType="EQ"><RangeColumns><ColumnReference Column="Bmk1000"></ColumnReference></RangeColumns><RangeExpressions><ScalarOperator ScalarString="[Bmk1000]"><Identifier><ColumnReference Column="Bmk1000"></ColumnReference></Identifier></ScalarOperator></RangeExpressions></Prefix></SeekKeys></SeekPredicateNew></SeekPredicates></IndexScan></RelOp></NestedLoops></RelOp></Top></RelOp></ComputeScalar></RelOp></ComputeScalar></RelOp></Update></RelOp><ParameterList><ColumnReference Column="@1" ParameterDataType="varchar(8000)" ParameterCompiledValue="&apos;a&apos;"></ColumnReference><ColumnReference Column="@2" ParameterDataType="tinyint" ParameterCompiledValue="(1)"></ColumnReference></ParameterList></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2022/TEXT/cte_top default#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| WITH c AS (SELECT id, name FROM dump.parents) SELECT TOP (5) id FROM c ORDER BY name;
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| WITH c AS (SELECT id, name FROM dump.parents) SELECT TOP (5) id FROM c ORDER BY name;
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 3
: null
: null
: null
: float64 0.0032856001053005457
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Top(TOP EXPRESSION:((5)))
: int64 1
: int64 2
: int64 1
: string
| Top
: string
| Top
: string
| TOP EXPRESSION:((5))
: null
: float64 3
: float64 0
: float64 3.000000106112566e-07
: int64 11
: float64 0.0032856001053005457
: string
| [pt_source].[dump].[parents].[id]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Index Scan(OBJECT:([pt_source].[dump].[parents].[UQ_parents_name]), ORDERED FORWARD)
: int64 1
: int64 3
: int64 2
: string
| Index Scan
: string
| Index Scan
: string
| OBJECT:([pt_source].[dump].[parents].[UQ_parents_name]), ORDERED FORWARD
: string
| [pt_source].[dump].[parents].[id], [pt_source].[dump].[parents].[name]
: float64 3
: float64 0.0031250000465661287
: float64 0.00016029999824240804
: int64 115
: float64 0.003285299986600876
: string
| [pt_source].[dump].[parents].[id], [pt_source].[dump].[parents].[name]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2022/TEXT/indexed_view default#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| SELECT customer_id, order_count FROM fid_iv.customer_totals WITH (NOEXPAND);
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| SELECT customer_id, order_count FROM fid_iv.customer_totals WITH (NOEXPAND);
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 1
: null
: null
: null
: float64 0.0032830999698489904
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Index Scan(OBJECT:([pt_source].[fid_iv].[customer_totals].[IX_customer_totals_count]))
: int64 1
: int64 2
: int64 1
: string
| Index Scan
: string
| Index Scan
: string
| OBJECT:([pt_source].[fid_iv].[customer_totals].[IX_customer_totals_count])
: string
| [pt_source].[fid_iv].[customer_totals].[customer_id], [pt_source].[fid_iv].[customer_totals].[order_count]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 19
: float64 0.0032830999698489904
: string
| [pt_source].[fid_iv].[customer_totals].[customer_id], [pt_source].[fid_iv].[customer_totals].[order_count]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2022/TEXT/join_group default#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| SELECT a.id, COUNT(*) AS n FROM app.accounts AS a JOIN app.orders AS o ON o.account_id = a.id GROUP BY a.id;
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| SELECT a.id, COUNT(*) AS n FROM app.accounts AS a JOIN app.orders AS o ON o.account_id = a.id GROUP BY a.id;
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 1.3333333730697632
: null
: null
: null
: float64 0.006776586640626192
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Compute Scalar(DEFINE:([Expr1002]=CONVERT_IMPLICIT(int,[Expr1005],0)))
: int64 1
: int64 2
: int64 1
: string
| Compute Scalar
: string
| Compute Scalar
: string
| DEFINE:([Expr1002]=CONVERT_IMPLICIT(int,[Expr1005],0))
: string
| [Expr1002]=CONVERT_IMPLICIT(int,[Expr1005],0)
: float64 1.3333333730697632
: float64 0
: float64 0
: int64 19
: float64 0.006776586640626192
: string
| [a].[id], [Expr1002]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Stream Aggregate(GROUP BY:([a].[id]) DEFINE:([Expr1005]=Count(*)))
: int64 1
: int64 3
: int64 2
: string
| Stream Aggregate
: string
| Aggregate
: string
| GROUP BY:([a].[id])
: string
| [Expr1005]=Count(*)
: float64 1.3333333730697632
: float64 0
: float64 2.0666666387114674e-06
: int64 19
: float64 0.006776586640626192
: string
| [a].[id], [Expr1005]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|             |--Nested Loops(Inner Join, WHERE:([pt_source].[app].[accounts].[id] as [a].[id]=[pt_source].[app].[orders].[account_id] as [o].[account_id]))
: int64 1
: int64 4
: int64 3
: string
| Nested Loops
: string
| Inner Join
: string
| WHERE:([pt_source].[app].[accounts].[id] as [a].[id]=[pt_source].[app].[orders].[account_id] as [o].[account_id])
: null
: float64 2.3333332538604736
: float64 0
: float64 3.7620000512106344e-05
: int64 15
: float64 0.00677452003583312
: string
| [a].[id]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                  |--Index Scan(OBJECT:([pt_source].[app].[accounts].[uk_accounts_email] AS [a]))
: int64 1
: int64 5
: int64 4
: string
| Index Scan
: string
| Index Scan
: string
| OBJECT:([pt_source].[app].[accounts].[uk_accounts_email] AS [a])
: string
| [a].[id]
: float64 3
: float64 0.0031250000465661287
: float64 0.00016029999824240804
: int64 15
: float64 0.003285299986600876
: string
| [a].[id]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                  |--Clustered Index Scan(OBJECT:([pt_source].[app].[orders].[PK__orders__standin55] AS [o]))
: int64 1
: int64 6
: int64 4
: string
| Clustered Index Scan
: string
| Clustered Index Scan
: string
| OBJECT:([pt_source].[app].[orders].[PK__orders__standin55] AS [o])
: string
| [o].[account_id]
: float64 3
: float64 0.003203500062227249
: float64 8.179999713320285e-05
: int64 15
: float64 0.003448900068178773
: string
| [o].[account_id]
: null
: string
| PLAN_ROW
: bool false
: float64 3
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2022/TEXT/select default#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| SELECT id, email FROM app.accounts WHERE status = 'open';
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| SELECT id, email FROM app.accounts WHERE status = 'open';
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 2
: null
: null
: null
: float64 0.003284200094640255
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Index Seek(OBJECT:([pt_source].[app].[accounts].[idx_accounts_status]), SEEK:([pt_source].[app].[accounts].[status]='open') ORDERED FORWARD)
: int64 1
: int64 2
: int64 1
: string
| Index Seek
: string
| Index Seek
: string
| OBJECT:([pt_source].[app].[accounts].[idx_accounts_status]), SEEK:([pt_source].[app].[accounts].[status]='open') ORDERED FORWARD
: string
| [pt_source].[app].[accounts].[id], [pt_source].[app].[accounts].[email]
: float64 2
: float64 0.0031250000465661287
: float64 0.00015920000441838056
: int64 209
: float64 0.003284200094640255
: string
| [pt_source].[app].[accounts].[id], [pt_source].[app].[accounts].[email]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2022/TEXT/temporal default#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| SELECT id, amount FROM fid_tmp.prices FOR SYSTEM_TIME ALL WHERE id = 1;
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| SELECT id, amount FROM fid_tmp.prices FOR SYSTEM_TIME ALL WHERE id = 1;
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 2
: null
: null
: null
: float64 0.006568459793925285
: null
: null
: string
| SELECT
: bool false
: null
< row
: string
|   |--Concatenation
: int64 1
: int64 2
: int64 1
: string
| Concatenation
: string
| Concatenation
: null
: string
| [Union1005] = ([pt_source].[fid_tmp].[prices].[id], [pt_source].[fid_tmp_hist].[prices].[id]), [Union1006] = ([pt_source].[fid_tmp].[prices].[amount], [pt_source].[fid_tmp_hist].[prices].[amount])
: float64 2
: float64 0
: float64 2.0000000233721948e-07
: int64 20
: float64 0.006568459793925285
: string
| [Union1005], [Union1006]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Clustered Index Seek(OBJECT:([pt_source].[fid_tmp].[prices].[PK_prices]), SEEK:([pt_source].[fid_tmp].[prices].[id]=(1)),  WHERE:([pt_source].[fid_tmp].[prices].[valid_from]<[pt_source].[fid_tmp].[prices].[valid_to] OR [pt_source].[fid_tmp].[prices].[valid_from]>[pt_source].[fid_tmp].[prices].[valid_to]) ORDERED FORWARD)
: int64 1
: int64 3
: int64 2
: string
| Clustered Index Seek
: string
| Clustered Index Seek
: string
| OBJECT:([pt_source].[fid_tmp].[prices].[PK_prices]), SEEK:([pt_source].[fid_tmp].[prices].[id]=(1)),  WHERE:([pt_source].[fid_tmp].[prices].[valid_from]<[pt_source].[fid_tmp].[prices].[valid_to] OR [pt_source].[fid_tmp].[prices].[valid_from]>[pt_source].[fid_tmp].[prices].[valid_to]) ORDERED FORWARD
: string
| [pt_source].[fid_tmp].[prices].[id], [pt_source].[fid_tmp].[prices].[amount]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 34
: float64 0.0032830999698489904
: string
| [pt_source].[fid_tmp].[prices].[id], [pt_source].[fid_tmp].[prices].[amount]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Clustered Index Scan(OBJECT:([pt_source].[fid_tmp_hist].[prices].[ix_prices]), WHERE:([pt_source].[fid_tmp_hist].[prices].[valid_to]>=dateadd(month,(-6),sysutcdatetime()) AND [pt_source].[fid_tmp_hist].[prices].[id]=(1) AND [pt_source].[fid_tmp_hist].[prices].[valid_from]<>[pt_source].[fid_tmp_hist].[prices].[valid_to]))
: int64 1
: int64 4
: int64 2
: string
| Clustered Index Scan
: string
| Clustered Index Scan
: string
| OBJECT:([pt_source].[fid_tmp_hist].[prices].[ix_prices]), WHERE:([pt_source].[fid_tmp_hist].[prices].[valid_to]>=dateadd(month,(-6),sysutcdatetime()) AND [pt_source].[fid_tmp_hist].[prices].[id]=(1) AND [pt_source].[fid_tmp_hist].[prices].[valid_from]<>[pt_source].[fid_tmp_hist].[prices].[valid_to])
: string
| [pt_source].[fid_tmp_hist].[prices].[id], [pt_source].[fid_tmp_hist].[prices].[amount]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 34
: float64 0.0032830999698489904
: string
| [pt_source].[fid_tmp_hist].[prices].[id], [pt_source].[fid_tmp_hist].[prices].[amount]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2022/TEXT/update default#1
> exec
| SET SHOWPLAN_ALL ON
< ok 0 -
> query
| UPDATE dump.children SET status = 'x' WHERE id = 1;
< result
< column "StmtText" "NVARCHAR"
< column "StmtId" "INT"
< column "NodeId" "INT"
< column "Parent" "INT"
< column "PhysicalOp" "NVARCHAR"
< column "LogicalOp" "NVARCHAR"
< column "Argument" "NVARCHAR"
< column "DefinedValues" "NVARCHAR"
< column "EstimateRows" "REAL"
< column "EstimateIO" "REAL"
< column "EstimateCPU" "REAL"
< column "AvgRowSize" "INT"
< column "TotalSubtreeCost" "REAL"
< column "OutputList" "NVARCHAR"
< column "Warnings" "NVARCHAR"
< column "Type" "NVARCHAR"
< column "Parallel" "BIT"
< column "EstimateExecutions" "REAL"
< row
: string
| UPDATE dump.children SET status = 'x' WHERE id = 1;
: int64 1
: int64 1
: int64 0
: null
: null
: string
| 1
: null
: float64 1
: null
: null
: null
: float64 0.04324091225862503
: null
: null
: string
| UPDATE
: bool false
: null
< row
: string
|   |--Table Update(OBJECT:([pt_source].[dump].[children]), OBJECT:([pt_source].[dump].[children].[IX_children_status]), OBJECT:([pt_source].[dump].[children].[IX_children_status_note]), OBJECT:([pt_source].[dump].[children].[IX_children_open]), SET:([pt_source].[dump].[children].[status] = RaiseIfNullUpdate([Expr1003])))
: int64 1
: int64 3
: int64 1
: string
| Table Update
: string
| Update
: string
| OBJECT:([pt_source].[dump].[children]), OBJECT:([pt_source].[dump].[children].[IX_children_status]), OBJECT:([pt_source].[dump].[children].[IX_children_status_note]), OBJECT:([pt_source].[dump].[children].[IX_children_open]), SET:([pt_source].[dump].[children].[status] = RaiseIfNullUpdate([Expr1003]))
: null
: float64 1
: float64 0.036666665226221085
: float64 3.666666771096061e-06
: int64 9
: float64 0.04324091225862503
: null
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|        |--Compute Scalar(DEFINE:([Expr1008]=[Expr1008], [Expr1009]=[Expr1009], [Expr1010]=[Expr1010]))
: int64 1
: int64 4
: int64 3
: string
| Compute Scalar
: string
| Compute Scalar
: string
| DEFINE:([Expr1008]=[Expr1008], [Expr1009]=[Expr1009], [Expr1010]=[Expr1010])
: string
| [Expr1008]=[Expr1008], [Expr1009]=[Expr1009], [Expr1010]=[Expr1010]
: float64 1
: float64 0
: float64 1.0000000116860974e-07
: int64 41
: float64 0.0065705799497663975
: string
| [Bmk1000], [Expr1003], [Expr1008], [Expr1009], [Expr1010]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|             |--Compute Scalar(DEFINE:([Expr1003]=CONVERT_IMPLICIT(varchar(20),[@1],0), [Expr1008]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1009]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1010]=CASE WHEN [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL AND [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL THEN CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END ELSE (0) END))
: int64 1
: int64 5
: int64 4
: string
| Compute Scalar
: string
| Compute Scalar
: string
| DEFINE:([Expr1003]=CONVERT_IMPLICIT(varchar(20),[@1],0), [Expr1008]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1009]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1010]=CASE WHEN [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL AND [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL THEN CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END ELSE (0) END)
: string
| [Expr1003]=CONVERT_IMPLICIT(varchar(20),[@1],0), [Expr1008]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1009]=CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END, [Expr1010]=CASE WHEN [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL AND [pt_source].[dump].[children].[parent_id]>(0) AND [pt_source].[dump].[children].[note] IS NOT NULL THEN CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END ELSE (0) END
: float64 1
: float64 0
: float64 1.0000000116860974e-07
: int64 41
: float64 0.0065705799497663975
: string
| [Bmk1000], [Expr1003], [Expr1008], [Expr1009], [Expr1010]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                  |--Top(TOP EXPRESSION:((1)))
: int64 1
: int64 6
: int64 5
: string
| Top
: string
| Top
: string
| TOP EXPRESSION:((1))
: null
: float64 1
: float64 0
: float64 1.0000000116860974e-07
: int64 85
: float64 0.006570479832589626
: string
| [Bmk1000], [pt_source].[dump].[children].[parent_id], [pt_source].[dump].[children].[status], [pt_source].[dump].[children].[note]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                       |--Nested Loops(Inner Join, OUTER REFERENCES:([Bmk1000]))
: int64 1
: int64 7
: int64 6
: string
| Nested Loops
: string
| Inner Join
: string
| OUTER REFERENCES:([Bmk1000])
: null
: float64 1
: float64 0
: float64 4.179999905318255e-06
: int64 85
: float64 0.0065703801810741425
: string
| [Bmk1000], [pt_source].[dump].[children].[parent_id], [pt_source].[dump].[children].[status], [pt_source].[dump].[children].[note]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                            |--Index Seek(OBJECT:([pt_source].[dump].[children].[PK_children]), SEEK:([pt_source].[dump].[children].[id]=CONVERT_IMPLICIT(int,[@2],0)) ORDERED FORWARD)
: int64 1
: int64 8
: int64 7
: string
| Index Seek
: string
| Index Seek
: string
| OBJECT:([pt_source].[dump].[children].[PK_children]), SEEK:([pt_source].[dump].[children].[id]=CONVERT_IMPLICIT(int,[@2],0)) ORDERED FORWARD
: string
| [Bmk1000]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 15
: float64 0.0032830999698489904
: string
| [Bmk1000]
: null
: string
| PLAN_ROW
: bool false
: float64 1
< row
: string
|                            |--RID Lookup(OBJECT:([pt_source].[dump].[children]), SEEK:([Bmk1000]=[Bmk1000]) LOOKUP ORDERED FORWARD)
: int64 1
: int64 10
: int64 7
: string
| RID Lookup
: string
| RID Lookup
: string
| OBJECT:([pt_source].[dump].[children]), SEEK:([Bmk1000]=[Bmk1000]) LOOKUP ORDERED FORWARD
: string
| [pt_source].[dump].[children].[parent_id], [pt_source].[dump].[children].[status], [pt_source].[dump].[children].[note]
: float64 1
: float64 0.0031250000465661287
: float64 0.00015809999604243785
: int64 77
: float64 0.0032830999698489904
: string
| [pt_source].[dump].[children].[parent_id], [pt_source].[dump].[children].[status], [pt_source].[dump].[children].[note]
: null
: string
| PLAN_ROW
: bool false
: float64 1
> exec
| SET SHOWPLAN_ALL OFF
< ok 0 -

== TestPortableStatements/explain/2022/XML/cte_top default#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| WITH c AS (SELECT id, name FROM dump.parents) SELECT TOP (5) id FROM c ORDER BY name;
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="WITH c AS (SELECT id, name FROM dump.parents) SELECT TOP (5) id FROM c ORDER BY name" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032856" StatementEstRows="3" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0xF2F6A0CD17B7F03F" QueryPlanHash="0x076A5E6899A279FA" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Top" LogicalOp="Top" EstimateRows="3" EstimateIO="0" EstimateCPU="3e-07" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032856" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="id"></ColumnReference></OutputList><Top RowCount="0" IsPercent="0" WithTies="0"><TopExpression><ScalarOperator ScalarString="(5)"><Const ConstValue="(5)"></Const></ScalarOperator></TopExpression><RelOp NodeId="1" PhysicalOp="Index Scan" LogicalOp="Index Scan" EstimateRows="3" EstimatedRowsRead="3" EstimateIO="0.003125" EstimateCPU="0.0001603" AvgRowSize="115" EstimatedTotalSubtreeCost="0.0032853" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="name"></ColumnReference></OutputList><IndexScan Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[parents]" Column="name"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[dump]" Table="[parents]" Index="[UQ_parents_name]" IndexKind="NonClustered" Storage="RowStore"></Object></IndexScan></RelOp></Top></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2022/XML/indexed_view default#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| SELECT customer_id, order_count FROM fid_iv.customer_totals WITH (NOEXPAND);
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT customer_id, order_count FROM fid_iv.customer_totals WITH (NOEXPAND)" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032831" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0x4D787A10F44F4B59" QueryPlanHash="0xADF3B7228CD0FA9A" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Index Scan" LogicalOp="Index Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="19" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Column="customer_id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Column="order_count"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="1" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Column="customer_id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Column="order_count"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[fid_iv]" Table="[customer_totals]" Index="[IX_customer_totals_count]" IndexKind="ViewNonClustered" Storage="RowStore"></Object></IndexScan></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2022/XML/join_group default#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| SELECT a.id, COUNT(*) AS n FROM app.accounts AS a JOIN app.orders AS o ON o.account_id = a.id GROUP BY a.id;
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT a.id, COUNT(*) AS n FROM app.accounts AS a JOIN app.orders AS o ON o.account_id = a.id GROUP BY a.id" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.00677659" StatementEstRows="1.33333" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x3C1F56B569096F9E" QueryPlanHash="0xF85815A156C77AED" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><OptimizerStatsUsage><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[PK__accounts__standin53]" Table="[accounts]" Schema="[app]" Database="[pt_source]"></StatisticsInfo><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[_WA_Sys_00000002_3D5E1FD2]" Table="[orders]" Schema="[app]" Database="[pt_source]"></StatisticsInfo></OptimizerStatsUsage><RelOp NodeId="0" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1.33333" EstimateIO="0" EstimateCPU="0" AvgRowSize="19" EstimatedTotalSubtreeCost="0.00677659" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference><ColumnReference Column="Expr1002"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Column="Expr1002"></ColumnReference><ScalarOperator ScalarString="CONVERT_IMPLICIT(int,[Expr1005],0)"><Convert DataType="int" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="Expr1005"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="1" PhysicalOp="Stream Aggregate" LogicalOp="Aggregate" EstimateRows="1.33333" EstimateIO="0" EstimateCPU="2.06667e-06" AvgRowSize="19" EstimatedTotalSubtreeCost="0.00677659" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference><ColumnReference Column="Expr1005"></ColumnReference></OutputList><StreamAggregate><DefinedValues><DefinedValue><ColumnReference Column="Expr1005"></ColumnReference><ScalarOperator ScalarString="Count(*)"><Aggregate AggType="countstar" Distinct="0"></Aggregate></ScalarOperator></DefinedValue></DefinedValues><GroupBy><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></GroupBy><RelOp NodeId="2" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="2.33333" EstimateIO="0" EstimateCPU="3.762e-05" AvgRowSize="15" EstimatedTotalSubtreeCost="0.00677452" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></OutputList><NestedLoops Optimized="0"><Predicate><ScalarOperator ScalarString="[pt_source].[app].[accounts].[id] as [a].[id]=[pt_source].[app].[orders].[account_id] as [o].[account_id]"><Compare CompareOp="EQ"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[app]" Table="[orders]" Alias="[o]" Column="account_id"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator></Predicate><RelOp NodeId="3" PhysicalOp="Index Scan" LogicalOp="Index Scan" EstimateRows="3" EstimatedRowsRead="3" EstimateIO="0.003125" EstimateCPU="0.0001603" AvgRowSize="15" EstimatedTotalSubtreeCost="0.0032853" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Alias="[a]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[app]" Table="[accounts]" Index="[uk_accounts_email]" Alias="[a]" IndexKind="NonClustered" Storage="RowStore"></Object></IndexScan></RelOp><RelOp NodeId="4" PhysicalOp="Clustered Index Scan" LogicalOp="Clustered Index Scan" EstimateRows="3" EstimatedRowsRead="3" EstimateIO="0.0032035" EstimateCPU="8.18e-05" AvgRowSize="15" EstimatedTotalSubtreeCost="0.0034489" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="2" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[orders]" Alias="[o]" Column="account_id"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[app]" Table="[orders]" Alias="[o]" Column="account_id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[app]" Table="[orders]" Index="[PK__orders__standin55]" Alias="[o]" IndexKind="Clustered" Storage="RowStore"></Object></IndexScan></RelOp></NestedLoops></RelOp></StreamAggregate></RelOp></ComputeScalar></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2022/XML/select default#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| SELECT id, email FROM app.accounts WHERE status = 'open';
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT id, email FROM app.accounts WHERE status = &apos;open&apos;" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032842" StatementEstRows="2" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x64D4D8E43CFA0652" QueryPlanHash="0xA9840AB5AD67F6B9" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160" ParameterizedText="(@1 varchar(8000))SELECT [id],[email] FROM [app].[accounts] WHERE [status]=@1"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><UnmatchedIndexes><Parameterization><Object Database="[pt_source]" Schema="[app]" Table="[accounts]" Index="[idx_accounts_status]"></Object></Parameterization></UnmatchedIndexes><Warnings UnmatchedIndexes="1"></Warnings><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><OptimizerStatsUsage><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[idx_accounts_status]" Table="[accounts]" Schema="[app]" Database="[pt_source]"></StatisticsInfo></OptimizerStatsUsage><RelOp NodeId="0" PhysicalOp="Index Seek" LogicalOp="Index Seek" EstimateRows="2" EstimatedRowsRead="2" EstimateIO="0.003125" EstimateCPU="0.0001592" AvgRowSize="209" EstimatedTotalSubtreeCost="0.0032842" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="email"></ColumnReference></OutputList><IndexScan Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="email"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[app]" Table="[accounts]" Index="[idx_accounts_status]" Filtered="1" IndexKind="NonClustered" Storage="RowStore"></Object><SeekPredicates><SeekPredicateNew><SeekKeys><Prefix ScanType="EQ"><RangeColumns><ColumnReference Database="[pt_source]" Schema="[app]" Table="[accounts]" Column="status"></ColumnReference></RangeColumns><RangeExpressions><ScalarOperator ScalarString="&apos;open&apos;"><Const ConstValue="&apos;open&apos;"></Const></ScalarOperator></RangeExpressions></Prefix></SeekKeys></SeekPredicateNew></SeekPredicates></IndexScan></RelOp><ParameterList><ColumnReference Column="@1" ParameterDataType="varchar(8000)" ParameterCompiledValue="&apos;open&apos;"></ColumnReference></ParameterList></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2022/XML/temporal default#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| SELECT id, amount FROM fid_tmp.prices FOR SYSTEM_TIME ALL WHERE id = 1;
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT id, amount FROM fid_tmp.prices FOR SYSTEM_TIME ALL WHERE id = 1" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.00656846" StatementEstRows="2" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0xD8CDD74932B502E1" QueryPlanHash="0x0D562F8A3139F447" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="32" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Concatenation" LogicalOp="Concatenation" EstimateRows="2" EstimateIO="0" EstimateCPU="2e-07" AvgRowSize="20" EstimatedTotalSubtreeCost="0.00656846" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Union1005"></ColumnReference><ColumnReference Column="Union1006"></ColumnReference></OutputList><Concat><DefinedValues><DefinedValue><ColumnReference Column="Union1005"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Column="Union1006"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="amount"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="amount"></ColumnReference></DefinedValue></DefinedValues><RelOp NodeId="1" PhysicalOp="Clustered Index Seek" LogicalOp="Clustered Index Seek" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="34" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="amount"></ColumnReference></OutputList><IndexScan Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="amount"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Index="[PK_prices]" IndexKind="Clustered" Storage="RowStore"></Object><SeekPredicates><SeekPredicateNew><SeekKeys><Prefix ScanType="EQ"><RangeColumns><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="id"></ColumnReference></RangeColumns><RangeExpressions><ScalarOperator ScalarString="(1)"><Const ConstValue="(1)"></Const></ScalarOperator></RangeExpressions></Prefix></SeekKeys></SeekPredicateNew></SeekPredicates><Predicate><ScalarOperator ScalarString="[pt_source].[fid_tmp].[prices].[valid_from]&lt;[pt_source].[fid_tmp].[prices].[valid_to] OR [pt_source].[fid_tmp].[prices].[valid_from]&gt;[pt_source].[fid_tmp].[prices].[valid_to]"><Logical Operation="OR"><ScalarOperator><Compare CompareOp="LT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="valid_from"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="valid_to"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="GT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="valid_from"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp]" Table="[prices]" Column="valid_to"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator></Logical></ScalarOperator></Predicate></IndexScan></RelOp><RelOp NodeId="2" PhysicalOp="Clustered Index Scan" LogicalOp="Clustered Index Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="34" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="amount"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="amount"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Index="[ix_prices]" IndexKind="Clustered" Storage="RowStore"></Object><Predicate><ScalarOperator ScalarString="[pt_source].[fid_tmp_hist].[prices].[valid_to]&gt;=dateadd(month,(-6),sysutcdatetime()) AND [pt_source].[fid_tmp_hist].[prices].[id]=(1) AND [pt_source].[fid_tmp_hist].[prices].[valid_from]&lt;&gt;[pt_source].[fid_tmp_hist].[prices].[valid_to]"><Logical Operation="AND"><ScalarOperator><Compare CompareOp="GE"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="valid_to"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Column="ConstExpr1009"><ScalarOperator><Intrinsic FunctionName="dateadd"><ScalarOperator><Const ConstValue="(2)"></Const></ScalarOperator><ScalarOperator><Const ConstValue="(-6)"></Const></ScalarOperator><ScalarOperator><Intrinsic FunctionName="sysutcdatetime"></Intrinsic></ScalarOperator></Intrinsic></ScalarOperator></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="EQ"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="NE"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="valid_from"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[fid_tmp_hist]" Table="[prices]" Column="valid_to"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator></Logical></ScalarOperator></Predicate></IndexScan></RelOp></Concat></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -

== TestPortableStatements/explain/2022/XML/update default#1
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| UPDATE dump.children SET status = 'x' WHERE id = 1;
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="UPDATE dump.children SET status = &apos;x&apos; WHERE id = 1" StatementId="1" StatementCompId="1" StatementType="UPDATE" RetrievedFromCache="false" StatementSubTreeCost="0.0432409" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0xD9D1287F4B7CA30E" QueryPlanHash="0x1960C817A954C44F" CardinalityEstimationModelVersion="160" ParameterizedText="(@1 varchar(8000),@2 tinyint)UPDATE [dump].[children] set [status] = @1  WHERE [id]=@2"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="64" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><OptimizerStatsUsage><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[PK_children]" Table="[children]" Schema="[dump]" Database="[pt_source]"></StatisticsInfo></OptimizerStatsUsage><RelOp NodeId="1" PhysicalOp="Table Update" LogicalOp="Update" EstimateRows="1" EstimateIO="0.0366667" EstimateCPU="3.66667e-06" AvgRowSize="9" EstimatedTotalSubtreeCost="0.0432409" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList></OutputList><Update DMLRequestSort="0"><Object Database="[pt_source]" Schema="[dump]" Table="[children]" IndexKind="Heap" Storage="RowStore"></Object><Object Database="[pt_source]" Schema="[dump]" Table="[children]" Index="[IX_children_status]" IndexKind="NonClustered" Storage="RowStore"></Object><Object Database="[pt_source]" Schema="[dump]" Table="[children]" Index="[IX_children_status_note]" IndexKind="NonClustered" Storage="RowStore"></Object><Object Database="[pt_source]" Schema="[dump]" Table="[children]" Index="[IX_children_open]" Filtered="1" IndexKind="NonClustered" Storage="RowStore"></Object><SetPredicate><ScalarOperator ScalarString="[pt_source].[dump].[children].[status] = RaiseIfNullUpdate([Expr1003])"><ScalarExpressionList><ScalarOperator><MultipleAssign><Assign><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference><ScalarOperator><Intrinsic FunctionName="RaiseIfNullUpdate"><ScalarOperator><Identifier><ColumnReference Column="Expr1003"></ColumnReference></Identifier></ScalarOperator></Intrinsic></ScalarOperator></Assign></MultipleAssign></ScalarOperator></ScalarExpressionList></ScalarOperator></SetPredicate><RelOp NodeId="2" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="41" EstimatedTotalSubtreeCost="0.00657058" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Column="Expr1003"></ColumnReference><ColumnReference Column="Expr1008"></ColumnReference><ColumnReference Column="Expr1009"></ColumnReference><ColumnReference Column="Expr1010"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Column="Expr1008"></ColumnReference><ScalarOperator ScalarString="[Expr1008]"><Identifier><ColumnReference Column="Expr1008"></ColumnReference></Identifier></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1009"></ColumnReference><ScalarOperator ScalarString="[Expr1009]"><Identifier><ColumnReference Column="Expr1009"></ColumnReference></Identifier></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1010"></ColumnReference><ScalarOperator ScalarString="[Expr1010]"><Identifier><ColumnReference Column="Expr1010"></ColumnReference></Identifier></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="3" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="41" EstimatedTotalSubtreeCost="0.00657058" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Column="Expr1003"></ColumnReference><ColumnReference Column="Expr1008"></ColumnReference><ColumnReference Column="Expr1009"></ColumnReference><ColumnReference Column="Expr1010"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Column="Expr1003"></ColumnReference><ScalarOperator ScalarString="CONVERT_IMPLICIT(varchar(20),[@1],0)"><Convert DataType="varchar" Length="20" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@1"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1008"></ColumnReference><ScalarOperator ScalarString="CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END"><IF><Condition><ScalarOperator><IF><Condition><ScalarOperator><Compare CompareOp="BINARY IS"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Convert DataType="varchar" Length="20" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@1"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></Compare></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Else></IF></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Else></IF></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1009"></ColumnReference><ScalarOperator ScalarString="CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END"><IF><Condition><ScalarOperator><IF><Condition><ScalarOperator><Compare CompareOp="BINARY IS"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Convert DataType="varchar" Length="20" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@1"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></Compare></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Else></IF></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Else></IF></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1010"></ColumnReference><ScalarOperator ScalarString="CASE WHEN [pt_source].[dump].[children].[parent_id]&gt;(0) AND [pt_source].[dump].[children].[note] IS NOT NULL AND [pt_source].[dump].[children].[parent_id]&gt;(0) AND [pt_source].[dump].[children].[note] IS NOT NULL THEN CASE WHEN CASE WHEN [pt_source].[dump].[children].[status] = CONVERT_IMPLICIT(varchar(20),[@1],0) THEN (1) ELSE (0) END THEN (0) ELSE (1) END ELSE (0) END"><IF><Condition><ScalarOperator><Logical Operation="AND"><ScalarOperator><Logical Operation="AND"><ScalarOperator><Compare CompareOp="GT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="IS NOT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="NULL"></Const></ScalarOperator></Compare></ScalarOperator></Logical></ScalarOperator><ScalarOperator><Logical Operation="AND"><ScalarOperator><Compare CompareOp="GT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="IS NOT"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="NULL"></Const></ScalarOperator></Compare></ScalarOperator></Logical></ScalarOperator></Logical></ScalarOperator></Condition><Then><ScalarOperator><IF><Condition><ScalarOperator><IF><Condition><ScalarOperator><Compare CompareOp="BINARY IS"><ScalarOperator><Identifier><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Convert DataType="varchar" Length="20" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@1"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></Compare></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Else></IF></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Else></IF></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Else></IF></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="4" PhysicalOp="Top" LogicalOp="Top" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="85" EstimatedTotalSubtreeCost="0.00657048" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></OutputList><Top RowCount="0" IsPercent="0" WithTies="0"><TopExpression><ScalarOperator ScalarString="(1)"><Const ConstValue="(1)"></Const></ScalarOperator></TopExpression><RelOp NodeId="5" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1" EstimateIO="0" EstimateCPU="4.18e-06" AvgRowSize="85" EstimatedTotalSubtreeCost="0.00657038" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></OutputList><NestedLoops Optimized="0"><OuterReferences><ColumnReference Column="Bmk1000"></ColumnReference></OuterReferences><RelOp NodeId="6" PhysicalOp="Index Seek" LogicalOp="Index Seek" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="15" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference></OutputList><IndexScan Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Column="Bmk1000"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[dump]" Table="[children]" Index="[PK_children]" IndexKind="NonClustered" Storage="RowStore"></Object><SeekPredicates><SeekPredicateNew><SeekKeys><Prefix ScanType="EQ"><RangeColumns><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="id"></ColumnReference></RangeColumns><RangeExpressions><ScalarOperator ScalarString="CONVERT_IMPLICIT(int,[@2],0)"><Convert DataType="int" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="@2"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></RangeExpressions></Prefix></SeekKeys></SeekPredicateNew></SeekPredicates></IndexScan></RelOp><RelOp NodeId="8" PhysicalOp="RID Lookup" LogicalOp="RID Lookup" EstimateRows="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="77" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="3" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></OutputList><IndexScan Lookup="1" Ordered="1" ScanDirection="FORWARD" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="parent_id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="status"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[pt_source]" Schema="[dump]" Table="[children]" Column="note"></ColumnReference></DefinedValue></DefinedValues><Object Database="[pt_source]" Schema="[dump]" Table="[children]" TableReferenceId="-1" IndexKind="Heap" Storage="RowStore"></Object><SeekPredicates><SeekPredicateNew><SeekKeys><Prefix ScanType="EQ"><RangeColumns><ColumnReference Column="Bmk1000"></ColumnReference></RangeColumns><RangeExpressions><ScalarOperator ScalarString="[Bmk1000]"><Identifier><ColumnReference Column="Bmk1000"></ColumnReference></Identifier></ScalarOperator></RangeExpressions></Prefix></SeekKeys></SeekPredicateNew></SeekPredicates></IndexScan></RelOp></NestedLoops></RelOp></Top></RelOp></ComputeScalar></RelOp></ComputeScalar></RelOp></Update></RelOp><ParameterList><ColumnReference Column="@1" ParameterDataType="varchar(8000)" ParameterCompiledValue="&apos;a&apos;"></ColumnReference><ColumnReference Column="@2" ParameterDataType="tinyint" ParameterCompiledValue="(1)"></ColumnReference></ParameterList></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -
