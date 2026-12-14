-- The second version of the portable corpus: what these batches change on
-- top of testdata/corpus.sql, testdata/dump/corpus.sql and corpus.sql here.
-- A metadata migration between the two versions, either way, takes a column
-- added, a computed one dropped (the last, so that adding it back keeps its
-- place), one retyped under its indexes, defaults and checks changed,
-- keys and indexes dropped and added, a foreign key's action, a trigger
-- enabled and rewritten, a sequence, modules changed, a table and a synonym
-- dropped and added, retention and compression, comments, a schema with a
-- table, a type and a view, and an indexed view's index.
ALTER TABLE app.accounts DROP COLUMN email_lower;
GO
ALTER TABLE app.accounts ADD nickname NVARCHAR(50) NULL;
GO
ALTER TABLE app.accounts ADD CONSTRAINT chk_accounts_balance_cap CHECK (balance < 1000000);
GO
ALTER TABLE app.accounts DROP CONSTRAINT df_accounts_status;
GO
ALTER TABLE app.accounts ADD CONSTRAINT df_accounts_status DEFAULT 'active' FOR status;
GO
ALTER TABLE app.accounts ALTER COLUMN bio NVARCHAR(4000) NULL;
GO
DROP INDEX idx_accounts_status ON app.accounts;
GO
CREATE INDEX idx_accounts_status ON app.accounts (status, created_at) WHERE status <> 'closed';
GO
EXEC sys.sp_updateextendedproperty @name = N'MS_Description', @value = N'customer accounts, second version', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts';
GO
ALTER TABLE app.orders DROP CONSTRAINT fk_orders_account;
GO
ALTER TABLE app.orders ADD CONSTRAINT fk_orders_account FOREIGN KEY (account_id) REFERENCES app.accounts (id) ON DELETE NO ACTION;
GO
ENABLE TRIGGER app.trg_orders_off ON app.orders;
GO
DROP INDEX ncc_metrics ON app.metrics;
GO
CREATE INDEX ix_metrics_val ON app.metrics (val) WITH (DATA_COMPRESSION = ROW);
GO
ALTER SEQUENCE app.seq_orders INCREMENT BY 5 NO CYCLE CACHE 10;
GO
ALTER VIEW app.v_open_accounts AS
	SELECT id AS acct_id, email AS acct_email, nickname FROM app.accounts WHERE status = 'active';
GO
ALTER FUNCTION app.fn_format_tag (@prefix NVARCHAR(16), @id BIGINT) RETURNS NVARCHAR(64) AS
BEGIN
	RETURN @prefix + N':' + CAST(@id AS NVARCHAR(20));
END;
GO
ALTER PROCEDURE app.sp_order_total @id BIGINT, @total INT OUTPUT AS
BEGIN
	SELECT @total = ISNULL(total, 0) FROM app.orders WHERE id = @id;
END;
GO
DROP TABLE app.events;
GO
ALTER TABLE app.prices SET (SYSTEM_VERSIONING = ON (HISTORY_RETENTION_PERIOD = 1 YEAR));
GO
ALTER TABLE app.event_archive REBUILD WITH (DATA_COMPRESSION = ROW);
GO
DROP SYNONYM app.syn_accounts;
GO
CREATE SYNONYM app.syn_orders FOR app.orders;
GO
DROP INDEX UX_children_note ON dump.children;
DROP INDEX IX_children_status_note ON dump.children;
DROP INDEX IX_children_open ON dump.children;
GO
ALTER TABLE dump.children ALTER COLUMN [note] NVARCHAR(80) NULL;
GO
CREATE INDEX [IX_children_status_note] ON [dump].[children] ([status]) INCLUDE ([note]);
GO
ALTER TABLE [dump].[parents] ADD [region] CHAR(2) NOT NULL CONSTRAINT [DF_parents_region] DEFAULT ('US');
GO
ALTER TABLE [dump].[parents] DROP CONSTRAINT [CK_parents_balance];
GO
ALTER TABLE [dump].[parents] ADD CONSTRAINT [CK_parents_balance] CHECK ([balance] >= -100);
GO
ALTER TRIGGER [dump].[trg_parents] ON [dump].[parents] AFTER INSERT, UPDATE AS
BEGIN
	SET NOCOUNT ON;
END
GO
EXEC sys.sp_dropextendedproperty @name = N'MS_Description', @level0type = N'SCHEMA', @level0name = N'dump', @level1type = N'TABLE', @level1name = N'parents', @level2type = N'COLUMN', @level2name = N'name';
GO
EXEC sys.sp_updateextendedproperty @name = N'MS_Description', @value = N'the default schema, second version', @level0type = N'SCHEMA', @level0name = N'dbo';
GO
CREATE SCHEMA [v2];
GO
CREATE TYPE [v2].[code] FROM CHAR(4) NULL;
GO
CREATE TABLE [v2].[tags] (
	[id] INT NOT NULL CONSTRAINT [PK_tags] PRIMARY KEY,
	[name] NVARCHAR(40) NOT NULL CONSTRAINT [UQ_tags_name] UNIQUE,
	[code] [v2].[code],
	[account_id] BIGINT NULL CONSTRAINT [FK_tags_accounts] REFERENCES [app].[accounts] ([id])
);
GO
CREATE VIEW [v2].[v_tags] AS SELECT [id], [name] FROM [v2].[tags];
GO
DROP INDEX [IX_customer_totals_count] ON [fid_iv].[customer_totals];
GO
DROP INDEX [idx_geo_location] ON [geo].[locations];
GO
