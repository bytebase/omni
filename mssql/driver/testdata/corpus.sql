CREATE SCHEMA app;
GO

CREATE TABLE app.accounts (
	id BIGINT IDENTITY(1, 2) NOT NULL,
	email NVARCHAR(190) NOT NULL,
	bio NVARCHAR(MAX) NULL,
	status VARCHAR(10) NOT NULL CONSTRAINT df_accounts_status DEFAULT 'open',
	balance DECIMAL(12, 4) NOT NULL CONSTRAINT df_accounts_balance DEFAULT 0.0000,
	flags VARBINARY(16) NULL,
	token UNIQUEIDENTIFIER NULL,
	created_at DATETIME2(3) NOT NULL CONSTRAINT df_accounts_created DEFAULT SYSUTCDATETIME(),
	offset_at DATETIMEOFFSET(0) NULL,
	xml_doc XML NULL,
	updated_at DATETIME2(3) NULL,
	email_lower AS LOWER(email) PERSISTED,
	PRIMARY KEY (id),
	CONSTRAINT uk_accounts_email UNIQUE (email),
	CONSTRAINT chk_accounts_balance CHECK (balance >= 0)
);
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'customer accounts', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts';
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'owner''s note', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts', @level2type = N'COLUMN', @level2name = N'bio';
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'balance never negative', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'accounts', @level2type = N'CONSTRAINT', @level2name = N'chk_accounts_balance';
GO

CREATE INDEX idx_accounts_status ON app.accounts (status) INCLUDE (email) WHERE status = 'open';
GO

CREATE PRIMARY XML INDEX pxml_accounts_doc ON app.accounts (xml_doc);
GO


CREATE TABLE app.orders (
	id BIGINT IDENTITY NOT NULL PRIMARY KEY,
	account_id BIGINT NOT NULL CONSTRAINT fk_orders_account REFERENCES app.accounts (id) ON DELETE CASCADE,
	total INT NOT NULL,
	note NVARCHAR(100) NULL,
	row_guid UNIQUEIDENTIFIER ROWGUIDCOL NULL
);
GO

ALTER TABLE app.orders WITH NOCHECK ADD CONSTRAINT chk_orders_total CHECK (total >= 0);
GO

ALTER TABLE app.orders ADD CONSTRAINT chk_orders_note CHECK NOT FOR REPLICATION (note <> N'');
GO

ALTER TABLE app.orders NOCHECK CONSTRAINT fk_orders_account;
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'an order belongs to an account', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'orders', @level2type = N'CONSTRAINT', @level2name = N'fk_orders_account';
GO

CREATE TABLE app.metrics (
	ts INT NOT NULL,
	val BIGINT NOT NULL,
	CONSTRAINT pk_metrics PRIMARY KEY (ts)
);
GO

CREATE NONCLUSTERED COLUMNSTORE INDEX ncc_metrics ON app.metrics (ts, val);
GO

CREATE SEQUENCE app.seq_orders AS BIGINT START WITH 10 INCREMENT BY 2 MINVALUE 1 MAXVALUE 10000 CYCLE CACHE 50;
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'order sequence', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'SEQUENCE', @level1name = N'seq_orders';
GO

CREATE VIEW app.v_open_accounts AS
	SELECT id AS acct_id, email AS acct_email FROM app.accounts WHERE status = 'open';
GO

CREATE FUNCTION app.fn_format_tag (@prefix NVARCHAR(16), @id BIGINT) RETURNS NVARCHAR(64) AS
BEGIN
	RETURN @prefix + N'-' + CAST(@id AS NVARCHAR(20));
END;
GO

CREATE FUNCTION app.fn_orders_of (@account BIGINT) RETURNS TABLE AS
	RETURN (SELECT id, total FROM app.orders WHERE account_id = @account);
GO

CREATE PROCEDURE app.sp_order_total @id BIGINT, @total INT OUTPUT AS
BEGIN
	SELECT @total = total FROM app.orders WHERE id = @id;
END;
GO

CREATE PROCEDURE app.sp_account_orders @account BIGINT AS
BEGIN
	SELECT id, total FROM app.orders WHERE account_id = @account;
	SELECT COUNT(*) AS n FROM app.orders WHERE account_id = @account;
END;
GO

CREATE TRIGGER app.trg_open_accounts_io ON app.v_open_accounts INSTEAD OF INSERT AS
BEGIN
	SET NOCOUNT ON;
END;
GO

CREATE TYPE app.big_id FROM BIGINT NOT NULL;
GO

CREATE SEQUENCE app.seq_alias AS app.big_id START WITH 1 INCREMENT BY 1;
GO

CREATE SEQUENCE app.seq_decimal AS DECIMAL(38, 0) START WITH 1 INCREMENT BY 1;
GO

CREATE TRIGGER app.trg_orders_bi ON app.orders AFTER INSERT AS
BEGIN
	UPDATE app.orders SET total = 0 WHERE total < 0 AND id IN (SELECT id FROM inserted);
END;
GO

CREATE SYNONYM app.syn_accounts FOR app.accounts;
GO

CREATE TABLE app.prices_history (
	id INT NOT NULL,
	amount DECIMAL(10, 2) NOT NULL,
	valid_from DATETIME2(3) NOT NULL,
	valid_to DATETIME2(3) NOT NULL
);
GO

CREATE CLUSTERED INDEX ix_prices_history ON app.prices_history (valid_to, valid_from) WITH (DATA_COMPRESSION = PAGE);
GO

CREATE TABLE app.prices (
	id INT NOT NULL CONSTRAINT pk_prices PRIMARY KEY CLUSTERED WITH (DATA_COMPRESSION = ROW),
	amount DECIMAL(10, 2) NOT NULL,
	valid_from DATETIME2(3) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
	valid_to DATETIME2(3) GENERATED ALWAYS AS ROW END NOT NULL,
	PERIOD FOR SYSTEM_TIME (valid_from, valid_to)
) WITH (SYSTEM_VERSIONING = ON (HISTORY_TABLE = app.prices_history, HISTORY_RETENTION_PERIOD = 6 MONTHS));
GO

CREATE INDEX ix_prices_amount ON app.prices (amount) WITH (DATA_COMPRESSION = PAGE);
GO

CREATE TABLE app.events (id INT NULL, note VARCHAR(20) SPARSE NULL);
GO

CREATE TABLE app.event_archive (id INT NULL) WITH (DATA_COMPRESSION = PAGE);
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'application objects', @level0type = N'SCHEMA', @level0name = N'app';
GO

CREATE TRIGGER app.trg_orders_off ON app.orders AFTER DELETE AS
BEGIN
	SET NOCOUNT ON;
END;
GO

DISABLE TRIGGER app.trg_orders_off ON app.orders;
GO

EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'kept while disabled', @level0type = N'SCHEMA', @level0name = N'app', @level1type = N'TABLE', @level1name = N'orders', @level2type = N'TRIGGER', @level2name = N'trg_orders_off';
GO

CREATE TYPE app.phone FROM VARCHAR(20) NOT NULL;
GO

CREATE TYPE app.line_items AS TABLE (
	id INT NOT NULL PRIMARY KEY NONCLUSTERED,
	phone app.phone,
	qty DECIMAL(10, 2) DEFAULT (0) CHECK (qty >= 0),
	INDEX ix_line_items_phone (phone)
);
GO

CREATE TABLE app.contacts (id INT NOT NULL PRIMARY KEY, phone app.phone, fax app.phone NULL);
GO
