-- pin: default mcr.microsoft.com/mssql/server:2022-CU27-GDR1-ubuntu-22.04 sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718 16.0.4305.5

== TestSyncDatabase default#1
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
| DF__TT_line_ite__qty__standin1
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
| 	WHERE s.name in (N'app',N'dbo')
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'app',N'dbo')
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
| PK__accounts__standin2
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
| PK__contacts__standin3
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
| PK__orders__standin4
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
| PK__TT_line___standin5
: string
| id
: bool false
: bool true
: bool false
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
| 		AND s.name in (N'app',N'dbo') AND o.type IN ('U', 'S', 'V', 'TT')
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
| 	WHERE s.name IN (N'app',N'dbo') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'app',N'dbo') AND o.type IN ('U', 'V')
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
| PK__accounts__standin2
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
| PK__contacts__standin3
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
| PK__orders__standin4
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
| 		WHERE i.index_id > 0 AND s.name IN (N'app',N'dbo')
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
| app
: string
| accounts
: string
| PK__accounts__standin2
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
| app
: string
| orders
: string
| PK__orders__standin4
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
| PK__contacts__standin3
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
| PK__TT_line___standin5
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
| 		WHERE s.name IN (N'app',N'dbo')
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
| 		WHERE s.name IN (N'app',N'dbo') AND o.type IN ('U', 'V') AND i.type IN (0, 1, 2, 5, 6)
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'app',N'dbo') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 901578250
: string
| app
: string
| accounts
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
| CK__TT_line_ite__qty__standin6
: int64 1461580245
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
| 	WHERE s.name in (N'app',N'dbo')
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
| app
: string
| accounts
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
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'app',N'dbo')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 901578250
: int64 0
< row
: int64 1029578706
: int64 0
< row
: int64 1109578991
: int64 0
< row
: int64 1317579732
: int64 0
< row
: int64 1333579789
: int64 0
< row
: int64 1365579903
: int64 0
< row
: int64 1381579960
: int64 0
< row
: int64 1477580302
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'app',N'dbo')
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
