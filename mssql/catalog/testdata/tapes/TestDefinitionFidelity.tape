-- pin: default mcr.microsoft.com/mssql/server:2022-CU27-GDR1-ubuntu-22.04 sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718 16.0.4305.5

== TestDefinitionFidelity default#1
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE TABLE [fid_cols].[customers] (
|     [id] INT NOT NULL,
|     [name] NVARCHAR(100) NOT NULL,
|     [email] NVARCHAR(255) NULL,
|     [created_at] DATETIME2(3) NOT NULL CONSTRAINT [DF_customers_created_at] DEFAULT (SYSUTCDATETIME()),
|     [balance] DECIMAL(12,2) NOT NULL CONSTRAINT [DF_customers_balance] DEFAULT (0),
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
< ok 0 -
> exec
| CREATE TABLE [fid_cols].[orders] (
|     [id] INT IDENTITY(1,1) NOT NULL,
|     [customer_id] INT NOT NULL,
|     [status] VARCHAR(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] NVARCHAR(50) NULL,
|     [total] MONEY NOT NULL CONSTRAINT [DF_orders_total] DEFAULT (0),
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [CK_orders_total] CHECK ([total] >= 0),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE
| );
< ok 0 -
> exec
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON [fid_cols].[orders] ([note] DESC, [status] ASC);
< ok 0 -
> exec
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON [fid_cols].[orders] ([status] ASC, [id] DESC);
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
: null
< row
: string
| fid_cols
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 933578364
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 949578421
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1013578649
: string
| ((0))
: string
| DF_orders_total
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_cols')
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
< row
: string
| fid_cols
: string
| customers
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
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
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
< row
: string
| fid_cols
: string
| customers
: int64 901578250
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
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
: int64 933578364
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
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
: int64 949578421
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 965578478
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
< row
: string
| fid_cols
: string
| orders
: int64 965578478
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
< row
: string
| fid_cols
: string
| orders
: int64 965578478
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 965578478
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
< row
: string
| fid_cols
: string
| orders
: int64 965578478
: int64 5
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
: int64 1013578649
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_cols')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_cols') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 965578478
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 965578478
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 965578478
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 965578478
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_cols') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_cols') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_cols') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 901578250
: string
| fid_cols
: string
| customers
< row
: int64 965578478
: string
| fid_cols
: string
| orders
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
: int64 965578478
: string
| CK_orders_total
: int64 1029578706
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_cols')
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
| fid_cols
: string
| orders
: int64 1045578763
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
| fid_cols
: string
| customers
< row
: int64 965578478
: string
| fid_cols
: string
| orders
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_cols')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 901578250
: int64 0
< row
: int64 965578478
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 901578250
: string
| fid_cols
: string
| customers
< row
: int64 965578478
: string
| fid_cols
: string
| orders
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_cols')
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
| 			v.with_check_option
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
| st.is_disabled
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
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP SCHEMA IF EXISTS [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
| );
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
: null
< row
: string
| fid_cols
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 1093578934
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1109578991
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1173579219
: string
| ((0))
: string
| DF_orders_total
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_cols')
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
< row
: string
| fid_cols
: string
| customers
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
< row
: string
| fid_cols
: string
| customers
: int64 1061578820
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
< row
: string
| fid_cols
: string
| customers
: int64 1061578820
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1061578820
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
: int64 1093578934
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1061578820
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
: int64 1109578991
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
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
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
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
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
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
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
: int64 5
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
: int64 1173579219
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_cols')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_cols') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 1125579048
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1125579048
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_cols') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_cols') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_cols') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 1061578820
: string
| fid_cols
: string
| customers
< row
: int64 1125579048
: string
| fid_cols
: string
| orders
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
: int64 1125579048
: string
| CK_orders_total
: int64 1205579333
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_cols')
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
| fid_cols
: string
| orders
: int64 1189579276
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 1061578820
: string
| fid_cols
: string
| customers
< row
: int64 1125579048
: string
| fid_cols
: string
| orders
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_cols')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 1061578820
: int64 0
< row
: int64 1125579048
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1061578820
: string
| fid_cols
: string
| customers
< row
: int64 1125579048
: string
| fid_cols
: string
| orders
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_cols')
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
| 			v.with_check_option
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
| st.is_disabled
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
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE TABLE [fid_routines].[items] (
|     [id] INT NOT NULL,
|     [name] NVARCHAR(100) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY ([id])
| );
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items] AS
| SELECT [id], [name] FROM [fid_routines].[items];
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names] AS
| SELECT [name] FROM [fid_routines].[v_items];
< ok 0 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq] AS BIGINT;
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
: null
< row
: string
| fid_cols
: null
< row
: string
| fid_routines
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 1093578934
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1109578991
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1173579219
: string
| ((0))
: string
| DF_orders_total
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_cols',N'fid_routines')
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
< row
: string
| fid_cols
: string
| customers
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
< row
: string
| fid_cols
: string
| customers
: int64 1061578820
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
< row
: string
| fid_cols
: string
| customers
: int64 1061578820
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1061578820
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
: int64 1093578934
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1061578820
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
: int64 1109578991
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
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
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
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
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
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
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
: int64 5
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
: int64 1173579219
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| items
: int64 1221579390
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
< row
: string
| fid_routines
: string
| items
: int64 1221579390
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
< row
: string
| fid_routines
: string
| v_items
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
< row
: string
| fid_routines
: string
| v_items
: int64 1253579504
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1269579561
: int64 1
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
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_cols',N'fid_routines')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 1125579048
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1125579048
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1125579048
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
< row
: string
| fid_routines
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 1061578820
: string
| fid_cols
: string
| customers
< row
: int64 1125579048
: string
| fid_cols
: string
| orders
< row
: int64 1221579390
: string
| fid_routines
: string
| items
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
: int64 1125579048
: string
| CK_orders_total
: int64 1205579333
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_cols',N'fid_routines')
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
| fid_cols
: string
| orders
: int64 1189579276
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 1061578820
: string
| fid_cols
: string
| customers
< row
: int64 1125579048
: string
| fid_cols
: string
| orders
< row
: int64 1221579390
: string
| fid_routines
: string
| items
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_cols',N'fid_routines')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 1061578820
: int64 0
< row
: int64 1125579048
: int64 0
< row
: int64 1221579390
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1061578820
: string
| fid_cols
: string
| customers
< row
: int64 1125579048
: string
| fid_cols
: string
| orders
< row
: int64 1221579390
: string
| fid_routines
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_cols',N'fid_routines')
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
| 			v.with_check_option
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1269579561
: string
| CREATE VIEW [fid_routines].[v_item_names] AS
| SELECT [name] FROM [fid_routines].[v_items];
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1253579504
: string
| CREATE VIEW [fid_routines].[v_items] AS
| SELECT [id], [name] FROM [fid_routines].[items];
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_created_at];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_balance];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [DF_orders_total];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [CK_orders_total];
| DROP VIEW IF EXISTS [fid_routines].[v_items];
| DROP VIEW IF EXISTS [fid_routines].[v_item_names];
| DROP PROCEDURE IF EXISTS [fid_routines].[get_items];
| DROP FUNCTION IF EXISTS [fid_routines].[item_name];
| DROP SEQUENCE IF EXISTS [fid_routines].[item_seq];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP TABLE IF EXISTS [fid_routines].[items];
| DROP SCHEMA IF EXISTS [fid_cols];
| DROP SCHEMA IF EXISTS [fid_routines];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq]
|     AS bigint
|     START WITH -9223372036854775808
|     INCREMENT BY 1
|     MINVALUE -9223372036854775808
|     MAXVALUE 9223372036854775807;
|
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_routines].[items] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
| );
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
< ok 0 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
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
: null
< row
: string
| fid_cols
: null
< row
: string
| fid_routines
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 1381579960
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1397580017
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1493580359
: string
| ((0))
: string
| DF_orders_total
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_cols',N'fid_routines')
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
< row
: string
| fid_cols
: string
| customers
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
< row
: string
| fid_cols
: string
| customers
: int64 1349579846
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
< row
: string
| fid_cols
: string
| customers
: int64 1349579846
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1349579846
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
: int64 1381579960
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1349579846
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
: int64 1397580017
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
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
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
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
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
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
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
: int64 5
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
: int64 1493580359
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| items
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
< row
: string
| fid_routines
: string
| items
: int64 1413580074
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
< row
: string
| fid_routines
: string
| v_items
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
< row
: string
| fid_routines
: string
| v_items
: int64 1541580530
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1557580587
: int64 1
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
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_cols',N'fid_routines')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 1445580188
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1445580188
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
< row
: string
| fid_routines
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 1349579846
: string
| fid_cols
: string
| customers
< row
: int64 1413580074
: string
| fid_routines
: string
| items
< row
: int64 1445580188
: string
| fid_cols
: string
| orders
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
: int64 1445580188
: string
| CK_orders_total
: int64 1525580473
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_cols',N'fid_routines')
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
| fid_cols
: string
| orders
: int64 1509580416
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 1349579846
: string
| fid_cols
: string
| customers
< row
: int64 1413580074
: string
| fid_routines
: string
| items
< row
: int64 1445580188
: string
| fid_cols
: string
| orders
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_cols',N'fid_routines')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 1349579846
: int64 0
< row
: int64 1413580074
: int64 0
< row
: int64 1445580188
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1349579846
: string
| fid_cols
: string
| customers
< row
: int64 1445580188
: string
| fid_cols
: string
| orders
< row
: int64 1413580074
: string
| fid_routines
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_cols',N'fid_routines')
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
| 			v.with_check_option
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1557580587
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1541580530
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON UPDATE NO ACTION
| );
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
: null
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
| fid_cols
: null
< row
: string
| fid_routines
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 1381579960
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1397580017
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1493580359
: string
| ((0))
: string
| DF_orders_total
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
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
< row
: string
| fid_a
: string
| parents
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
< row
: string
| fid_b
: string
| children
: int64 1637580872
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
< row
: string
| fid_b
: string
| children
: int64 1637580872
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
< row
: string
| fid_cols
: string
| customers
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
< row
: string
| fid_cols
: string
| customers
: int64 1349579846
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
< row
: string
| fid_cols
: string
| customers
: int64 1349579846
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1349579846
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
: int64 1381579960
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1349579846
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
: int64 1397580017
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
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
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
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
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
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
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
: int64 5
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
: int64 1493580359
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| items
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
< row
: string
| fid_routines
: string
| items
: int64 1413580074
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
< row
: string
| fid_routines
: string
| v_items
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
< row
: string
| fid_routines
: string
| v_items
: int64 1541580530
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1557580587
: int64 1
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
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 1445580188
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1445580188
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1445580188
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
< row
: string
| fid_routines
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 1349579846
: string
| fid_cols
: string
| customers
< row
: int64 1413580074
: string
| fid_routines
: string
| items
< row
: int64 1445580188
: string
| fid_cols
: string
| orders
< row
: int64 1605580758
: string
| fid_a
: string
| parents
< row
: int64 1637580872
: string
| fid_b
: string
| children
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
: int64 1445580188
: string
| CK_orders_total
: int64 1525580473
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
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
| fid_b
: string
| children
: int64 1669580986
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 1509580416
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 1349579846
: string
| fid_cols
: string
| customers
< row
: int64 1413580074
: string
| fid_routines
: string
| items
< row
: int64 1445580188
: string
| fid_cols
: string
| orders
< row
: int64 1605580758
: string
| fid_a
: string
| parents
< row
: int64 1637580872
: string
| fid_b
: string
| children
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 1349579846
: int64 0
< row
: int64 1413580074
: int64 0
< row
: int64 1445580188
: int64 0
< row
: int64 1605580758
: int64 0
< row
: int64 1637580872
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1605580758
: string
| fid_a
: string
| parents
< row
: int64 1637580872
: string
| fid_b
: string
| children
< row
: int64 1349579846
: string
| fid_cols
: string
| customers
< row
: int64 1445580188
: string
| fid_cols
: string
| orders
< row
: int64 1413580074
: string
| fid_routines
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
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
| 			v.with_check_option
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1557580587
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1541580530
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_created_at];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_balance];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [DF_orders_total];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [CK_orders_total];
| DROP VIEW IF EXISTS [fid_routines].[v_items];
| DROP VIEW IF EXISTS [fid_routines].[v_item_names];
| DROP PROCEDURE IF EXISTS [fid_routines].[get_items];
| DROP FUNCTION IF EXISTS [fid_routines].[item_name];
| DROP SEQUENCE IF EXISTS [fid_routines].[item_seq];
| ALTER TABLE [fid_b].[children] DROP CONSTRAINT IF EXISTS [FK_children_parents];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| DROP TABLE IF EXISTS [fid_a].[parents];
| DROP TABLE IF EXISTS [fid_b].[children];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP TABLE IF EXISTS [fid_routines].[items];
| DROP SCHEMA IF EXISTS [fid_a];
| DROP SCHEMA IF EXISTS [fid_b];
| DROP SCHEMA IF EXISTS [fid_cols];
| DROP SCHEMA IF EXISTS [fid_routines];
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq]
|     AS bigint
|     START WITH -9223372036854775808
|     INCREMENT BY 1
|     MINVALUE -9223372036854775808
|     MAXVALUE 9223372036854775807;
|
| CREATE TABLE [fid_a].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_routines].[items] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_b].[children] (
|     [id] int NOT NULL,
|     [parent_id] int NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION
| );
|
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
| );
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
< ok 0 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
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
: null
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
| fid_cols
: null
< row
: string
| fid_routines
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 1765581328
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1781581385
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1925581898
: string
| ((0))
: string
| DF_orders_total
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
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
< row
: string
| fid_a
: string
| parents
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
< row
: string
| fid_b
: string
| children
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
< row
: string
| fid_b
: string
| children
: int64 1829581556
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
< row
: string
| fid_cols
: string
| customers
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
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1733581214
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
< row
: string
| fid_cols
: string
| customers
: int64 1733581214
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1733581214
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
: int64 1765581328
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1733581214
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
: int64 1781581385
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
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
: bool true
: int64 0
: int64 1
: int64 1
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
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
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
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
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
: int64 5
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
: int64 1925581898
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| items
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
< row
: string
| fid_routines
: string
| items
: int64 1797581442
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
< row
: string
| fid_routines
: string
| v_items
: int64 1973582069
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
< row
: string
| fid_routines
: string
| v_items
: int64 1973582069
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1989582126
: int64 1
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
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 1877581727
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1877581727
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
< row
: string
| fid_routines
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 1701581100
: string
| fid_a
: string
| parents
< row
: int64 1733581214
: string
| fid_cols
: string
| customers
< row
: int64 1797581442
: string
| fid_routines
: string
| items
< row
: int64 1829581556
: string
| fid_b
: string
| children
< row
: int64 1877581727
: string
| fid_cols
: string
| orders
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
: int64 1877581727
: string
| CK_orders_total
: int64 1957582012
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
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
| fid_b
: string
| children
: int64 1861581670
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 1941581955
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 1701581100
: string
| fid_a
: string
| parents
< row
: int64 1733581214
: string
| fid_cols
: string
| customers
< row
: int64 1797581442
: string
| fid_routines
: string
| items
< row
: int64 1829581556
: string
| fid_b
: string
| children
< row
: int64 1877581727
: string
| fid_cols
: string
| orders
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 1701581100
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
: int64 1877581727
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1701581100
: string
| fid_a
: string
| parents
< row
: int64 1829581556
: string
| fid_b
: string
| children
< row
: int64 1733581214
: string
| fid_cols
: string
| customers
< row
: int64 1877581727
: string
| fid_cols
: string
| orders
< row
: int64 1797581442
: string
| fid_routines
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines')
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
| 			v.with_check_option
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1989582126
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1973582069
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
: null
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
| fid_cols
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_trans_fn
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 1765581328
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1781581385
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1925581898
: string
| ((0))
: string
| DF_orders_total
< row
: int64 2101582525
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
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
< row
: string
| fid_b
: string
| children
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
< row
: string
| fid_b
: string
| children
: int64 1829581556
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
< row
: string
| fid_cols
: string
| customers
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
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1733581214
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
< row
: string
| fid_cols
: string
| customers
: int64 1733581214
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1733581214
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
: int64 1765581328
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1733581214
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
: int64 1781581385
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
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
: bool true
: int64 0
: int64 1
: int64 1
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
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
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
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
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
: int64 5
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
: int64 1925581898
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| items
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
< row
: string
| fid_routines
: string
| items
: int64 1797581442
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
< row
: string
| fid_routines
: string
| v_items
: int64 1973582069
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
< row
: string
| fid_routines
: string
| v_items
: int64 1973582069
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1989582126
: int64 1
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
< row
: string
| fid_trans_fn
: string
| items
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
< row
: string
| fid_trans_fn
: string
| items
: int64 2069582411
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
: int64 2101582525
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 1877581727
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1877581727
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1877581727
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
< row
: string
| fid_routines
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
| fid_trans_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 1701581100
: string
| fid_a
: string
| parents
< row
: int64 1733581214
: string
| fid_cols
: string
| customers
< row
: int64 1797581442
: string
| fid_routines
: string
| items
< row
: int64 1829581556
: string
| fid_b
: string
| children
< row
: int64 1877581727
: string
| fid_cols
: string
| orders
< row
: int64 2069582411
: string
| fid_trans_fn
: string
| items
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
: int64 1877581727
: string
| CK_orders_total
: int64 1957582012
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 1861581670
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 1941581955
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 1701581100
: string
| fid_a
: string
| parents
< row
: int64 1733581214
: string
| fid_cols
: string
| customers
< row
: int64 1797581442
: string
| fid_routines
: string
| items
< row
: int64 1829581556
: string
| fid_b
: string
| children
< row
: int64 1877581727
: string
| fid_cols
: string
| orders
< row
: int64 2069582411
: string
| fid_trans_fn
: string
| items
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 1701581100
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
: int64 1877581727
: int64 0
< row
: int64 2069582411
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1701581100
: string
| fid_a
: string
| parents
< row
: int64 1829581556
: string
| fid_b
: string
| children
< row
: int64 1733581214
: string
| fid_cols
: string
| customers
< row
: int64 1877581727
: string
| fid_cols
: string
| orders
< row
: int64 1797581442
: string
| fid_routines
: string
| items
< row
: int64 2069582411
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1989582126
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1973582069
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_created_at];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_balance];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [DF_orders_total];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [CK_orders_total];
| ALTER TABLE [fid_trans_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| DROP VIEW IF EXISTS [fid_routines].[v_items];
| DROP VIEW IF EXISTS [fid_routines].[v_item_names];
| DROP PROCEDURE IF EXISTS [fid_routines].[get_items];
| DROP FUNCTION IF EXISTS [fid_routines].[item_name];
| DROP SEQUENCE IF EXISTS [fid_routines].[item_seq];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[inner_value];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[outer_value];
| ALTER TABLE [fid_b].[children] DROP CONSTRAINT IF EXISTS [FK_children_parents];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| DROP TABLE IF EXISTS [fid_a].[parents];
| DROP TABLE IF EXISTS [fid_b].[children];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP TABLE IF EXISTS [fid_routines].[items];
| DROP TABLE IF EXISTS [fid_trans_fn].[items];
| DROP SCHEMA IF EXISTS [fid_a];
| DROP SCHEMA IF EXISTS [fid_b];
| DROP SCHEMA IF EXISTS [fid_cols];
| DROP SCHEMA IF EXISTS [fid_routines];
| DROP SCHEMA IF EXISTS [fid_trans_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE SCHEMA [fid_trans_fn];
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq]
|     AS bigint
|     START WITH -9223372036854775808
|     INCREMENT BY 1
|     MINVALUE -9223372036854775808
|     MAXVALUE 9223372036854775807;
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
| CREATE TABLE [fid_a].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_routines].[items] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_trans_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_b].[children] (
|     [id] int NOT NULL,
|     [parent_id] int NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION
| );
|
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
| );
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
< ok 0 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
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
: null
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
| fid_cols
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_trans_fn
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 82099333
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 98099390
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 178099675
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 290100074
: string
| ((0))
: string
| DF_orders_total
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
: int64 18099105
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
< row
: string
| fid_b
: string
| children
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
< row
: string
| fid_b
: string
| children
: int64 194099732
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
< row
: string
| fid_cols
: string
| customers
: int64 50099219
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
< row
: string
| fid_cols
: string
| customers
: int64 50099219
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
< row
: string
| fid_cols
: string
| customers
: int64 50099219
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 50099219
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
: int64 82099333
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 50099219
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
: int64 98099390
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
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
: bool true
: int64 0
: int64 1
: int64 1
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 242099903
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
< row
: string
| fid_cols
: string
| orders
: int64 242099903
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 242099903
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
< row
: string
| fid_cols
: string
| orders
: int64 242099903
: int64 5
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
: int64 290100074
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| items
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
< row
: string
| fid_routines
: string
| items
: int64 114099447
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
< row
: string
| fid_routines
: string
| v_items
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
< row
: string
| fid_routines
: string
| v_items
: int64 338100245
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 354100302
: int64 1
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
< row
: string
| fid_trans_fn
: string
| items
: int64 146099561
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
< row
: string
| fid_trans_fn
: string
| items
: int64 146099561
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
: int64 178099675
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 242099903
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 242099903
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 242099903
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 242099903
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
< row
: string
| fid_routines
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
| fid_trans_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 18099105
: string
| fid_a
: string
| parents
< row
: int64 50099219
: string
| fid_cols
: string
| customers
< row
: int64 114099447
: string
| fid_routines
: string
| items
< row
: int64 146099561
: string
| fid_trans_fn
: string
| items
< row
: int64 194099732
: string
| fid_b
: string
| children
< row
: int64 242099903
: string
| fid_cols
: string
| orders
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
: int64 242099903
: string
| CK_orders_total
: int64 322100188
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 226099846
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 306100131
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 18099105
: string
| fid_a
: string
| parents
< row
: int64 50099219
: string
| fid_cols
: string
| customers
< row
: int64 114099447
: string
| fid_routines
: string
| items
< row
: int64 146099561
: string
| fid_trans_fn
: string
| items
< row
: int64 194099732
: string
| fid_b
: string
| children
< row
: int64 242099903
: string
| fid_cols
: string
| orders
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 18099105
: int64 0
< row
: int64 50099219
: int64 0
< row
: int64 114099447
: int64 0
< row
: int64 146099561
: int64 0
< row
: int64 194099732
: int64 0
< row
: int64 242099903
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 18099105
: string
| fid_a
: string
| parents
< row
: int64 194099732
: string
| fid_b
: string
| children
< row
: int64 50099219
: string
| fid_cols
: string
| customers
< row
: int64 242099903
: string
| fid_cols
: string
| orders
< row
: int64 114099447
: string
| fid_routines
: string
| items
< row
: int64 146099561
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 354100302
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 338100245
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
: null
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
| fid_cols
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_trans_fn
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 82099333
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 98099390
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 178099675
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 290100074
: string
| ((0))
: string
| DF_orders_total
< row
: int64 482100758
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
: int64 18099105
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
< row
: string
| fid_b
: string
| children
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
< row
: string
| fid_b
: string
| children
: int64 194099732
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
< row
: string
| fid_cols
: string
| customers
: int64 50099219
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
< row
: string
| fid_cols
: string
| customers
: int64 50099219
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
< row
: string
| fid_cols
: string
| customers
: int64 50099219
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 50099219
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
: int64 82099333
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 50099219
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
: int64 98099390
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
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
: bool true
: int64 0
: int64 1
: int64 1
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 242099903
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
< row
: string
| fid_cols
: string
| orders
: int64 242099903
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 242099903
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
< row
: string
| fid_cols
: string
| orders
: int64 242099903
: int64 5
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
: int64 290100074
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| items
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
< row
: string
| fid_routines
: string
| items
: int64 114099447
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
< row
: string
| fid_routines
: string
| v_items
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
< row
: string
| fid_routines
: string
| v_items
: int64 338100245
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 354100302
: int64 1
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
< row
: string
| fid_sb_fn
: string
| lookup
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
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_sb_fn
: string
| items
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
< row
: string
| fid_sb_fn
: string
| items
: int64 450100644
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
: int64 482100758
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_trans_fn
: string
| items
: int64 146099561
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
< row
: string
| fid_trans_fn
: string
| items
: int64 146099561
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
: int64 178099675
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 242099903
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 242099903
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 242099903
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 242099903
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
< row
: string
| fid_routines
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
| fid_trans_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 18099105
: string
| fid_a
: string
| parents
< row
: int64 50099219
: string
| fid_cols
: string
| customers
< row
: int64 114099447
: string
| fid_routines
: string
| items
< row
: int64 146099561
: string
| fid_trans_fn
: string
| items
< row
: int64 194099732
: string
| fid_b
: string
| children
< row
: int64 242099903
: string
| fid_cols
: string
| orders
< row
: int64 402100473
: string
| fid_sb_fn
: string
| lookup
< row
: int64 450100644
: string
| fid_sb_fn
: string
| items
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
: int64 242099903
: string
| CK_orders_total
: int64 322100188
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 226099846
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 306100131
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 18099105
: string
| fid_a
: string
| parents
< row
: int64 50099219
: string
| fid_cols
: string
| customers
< row
: int64 114099447
: string
| fid_routines
: string
| items
< row
: int64 146099561
: string
| fid_trans_fn
: string
| items
< row
: int64 194099732
: string
| fid_b
: string
| children
< row
: int64 242099903
: string
| fid_cols
: string
| orders
< row
: int64 402100473
: string
| fid_sb_fn
: string
| lookup
< row
: int64 450100644
: string
| fid_sb_fn
: string
| items
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 18099105
: int64 0
< row
: int64 50099219
: int64 0
< row
: int64 114099447
: int64 0
< row
: int64 146099561
: int64 0
< row
: int64 194099732
: int64 0
< row
: int64 242099903
: int64 0
< row
: int64 402100473
: int64 0
< row
: int64 450100644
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 18099105
: string
| fid_a
: string
| parents
< row
: int64 194099732
: string
| fid_b
: string
| children
< row
: int64 50099219
: string
| fid_cols
: string
| customers
< row
: int64 242099903
: string
| fid_cols
: string
| orders
< row
: int64 114099447
: string
| fid_routines
: string
| items
< row
: int64 450100644
: string
| fid_sb_fn
: string
| items
< row
: int64 402100473
: string
| fid_sb_fn
: string
| lookup
< row
: int64 146099561
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 354100302
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 338100245
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_created_at];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_balance];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [DF_orders_total];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [CK_orders_total];
| ALTER TABLE [fid_sb_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| ALTER TABLE [fid_trans_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| DROP VIEW IF EXISTS [fid_routines].[v_items];
| DROP VIEW IF EXISTS [fid_routines].[v_item_names];
| DROP PROCEDURE IF EXISTS [fid_routines].[get_items];
| DROP FUNCTION IF EXISTS [fid_routines].[item_name];
| DROP SEQUENCE IF EXISTS [fid_routines].[item_seq];
| DROP FUNCTION IF EXISTS [fid_sb_fn].[lookup_value];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[inner_value];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[outer_value];
| ALTER TABLE [fid_b].[children] DROP CONSTRAINT IF EXISTS [FK_children_parents];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| DROP TABLE IF EXISTS [fid_a].[parents];
| DROP TABLE IF EXISTS [fid_b].[children];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP TABLE IF EXISTS [fid_routines].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[lookup];
| DROP TABLE IF EXISTS [fid_trans_fn].[items];
| DROP SCHEMA IF EXISTS [fid_a];
| DROP SCHEMA IF EXISTS [fid_b];
| DROP SCHEMA IF EXISTS [fid_cols];
| DROP SCHEMA IF EXISTS [fid_routines];
| DROP SCHEMA IF EXISTS [fid_sb_fn];
| DROP SCHEMA IF EXISTS [fid_trans_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE SCHEMA [fid_sb_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_trans_fn];
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq]
|     AS bigint
|     START WITH -9223372036854775808
|     INCREMENT BY 1
|     MINVALUE -9223372036854775808
|     MAXVALUE 9223372036854775807;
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
| CREATE TABLE [fid_a].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_routines].[items] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[lookup] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_lookup] PRIMARY KEY CLUSTERED ([id] ASC)
| );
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
| CREATE TABLE [fid_b].[children] (
|     [id] int NOT NULL,
|     [parent_id] int NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION
| );
|
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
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
| CREATE TABLE [fid_trans_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_sb_fn].[lookup_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
< ok 0 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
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
: null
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
| fid_cols
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_trans_fn
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 594101157
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 610101214
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 802101898
: string
| ((0))
: string
| DF_orders_total
< row
: int64 898102240
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 946102411
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
< row
: string
| fid_b
: string
| children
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
< row
: string
| fid_b
: string
| children
: int64 706101556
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
< row
: string
| fid_cols
: string
| customers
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
< row
: string
| fid_cols
: string
| customers
: int64 562101043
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
< row
: string
| fid_cols
: string
| customers
: int64 562101043
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 562101043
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
: int64 594101157
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 562101043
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
: int64 610101214
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 754101727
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
< row
: string
| fid_cols
: string
| orders
: int64 754101727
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
< row
: string
| fid_cols
: string
| orders
: int64 754101727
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 754101727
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
< row
: string
| fid_cols
: string
| orders
: int64 754101727
: int64 5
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
: int64 802101898
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| items
: int64 626101271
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
< row
: string
| fid_routines
: string
| items
: int64 626101271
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
< row
: string
| fid_routines
: string
| v_items
: int64 962102468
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
< row
: string
| fid_routines
: string
| v_items
: int64 962102468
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 978102525
: int64 1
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
< row
: string
| fid_sb_fn
: string
| lookup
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
< row
: string
| fid_sb_fn
: string
| items
: int64 914102297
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
< row
: string
| fid_sb_fn
: string
| items
: int64 914102297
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
: int64 946102411
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_trans_fn
: string
| items
: int64 866102126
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
< row
: string
| fid_trans_fn
: string
| items
: int64 866102126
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
: int64 898102240
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 754101727
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 754101727
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 754101727
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 754101727
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
: string
| NONE
: string
| NONE
< row
: string
| fid_routines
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
| fid_trans_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 530100929
: string
| fid_a
: string
| parents
< row
: int64 562101043
: string
| fid_cols
: string
| customers
< row
: int64 626101271
: string
| fid_routines
: string
| items
< row
: int64 658101385
: string
| fid_sb_fn
: string
| lookup
< row
: int64 706101556
: string
| fid_b
: string
| children
< row
: int64 754101727
: string
| fid_cols
: string
| orders
< row
: int64 866102126
: string
| fid_trans_fn
: string
| items
< row
: int64 914102297
: string
| fid_sb_fn
: string
| items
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
: int64 754101727
: string
| CK_orders_total
: int64 834102012
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 738101670
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 818101955
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 530100929
: string
| fid_a
: string
| parents
< row
: int64 562101043
: string
| fid_cols
: string
| customers
< row
: int64 626101271
: string
| fid_routines
: string
| items
< row
: int64 658101385
: string
| fid_sb_fn
: string
| lookup
< row
: int64 706101556
: string
| fid_b
: string
| children
< row
: int64 754101727
: string
| fid_cols
: string
| orders
< row
: int64 866102126
: string
| fid_trans_fn
: string
| items
< row
: int64 914102297
: string
| fid_sb_fn
: string
| items
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 530100929
: int64 0
< row
: int64 562101043
: int64 0
< row
: int64 626101271
: int64 0
< row
: int64 658101385
: int64 0
< row
: int64 706101556
: int64 0
< row
: int64 754101727
: int64 0
< row
: int64 866102126
: int64 0
< row
: int64 914102297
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 530100929
: string
| fid_a
: string
| parents
< row
: int64 706101556
: string
| fid_b
: string
| children
< row
: int64 562101043
: string
| fid_cols
: string
| customers
< row
: int64 754101727
: string
| fid_cols
: string
| orders
< row
: int64 626101271
: string
| fid_routines
: string
| items
< row
: int64 914102297
: string
| fid_sb_fn
: string
| items
< row
: int64 658101385
: string
| fid_sb_fn
: string
| lookup
< row
: int64 866102126
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 978102525
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 962102468
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
: null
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
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_trans_fn
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 594101157
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 610101214
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 802101898
: string
| ((0))
: string
| DF_orders_total
< row
: int64 898102240
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 946102411
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
< row
: string
| fid_b
: string
| children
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
< row
: string
| fid_b
: string
| children
: int64 706101556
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
< row
: string
| fid_cols
: string
| customers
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
< row
: string
| fid_cols
: string
| customers
: int64 562101043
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
< row
: string
| fid_cols
: string
| customers
: int64 562101043
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 562101043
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
: int64 594101157
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 562101043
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
: int64 610101214
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 754101727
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
< row
: string
| fid_cols
: string
| orders
: int64 754101727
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
< row
: string
| fid_cols
: string
| orders
: int64 754101727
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 754101727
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
< row
: string
| fid_cols
: string
| orders
: int64 754101727
: int64 5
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
: int64 802101898
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| orders
: int64 1026102696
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
< row
: string
| fid_iv
: string
| orders
: int64 1026102696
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
< row
: string
| fid_iv
: string
| orders
: int64 1026102696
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1058102810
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1058102810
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1058102810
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
< row
: string
| fid_routines
: string
| items
: int64 626101271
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
< row
: string
| fid_routines
: string
| items
: int64 626101271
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
< row
: string
| fid_routines
: string
| v_items
: int64 962102468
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
< row
: string
| fid_routines
: string
| v_items
: int64 962102468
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 978102525
: int64 1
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
< row
: string
| fid_sb_fn
: string
| lookup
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
< row
: string
| fid_sb_fn
: string
| items
: int64 914102297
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
< row
: string
| fid_sb_fn
: string
| items
: int64 914102297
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
: int64 946102411
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_trans_fn
: string
| items
: int64 866102126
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
< row
: string
| fid_trans_fn
: string
| items
: int64 866102126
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
: int64 898102240
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 754101727
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 754101727
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 754101727
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 754101727
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 1058102810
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
: int64 1058102810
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
: int64 1058102810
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| fid_trans_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 530100929
: string
| fid_a
: string
| parents
< row
: int64 562101043
: string
| fid_cols
: string
| customers
< row
: int64 626101271
: string
| fid_routines
: string
| items
< row
: int64 658101385
: string
| fid_sb_fn
: string
| lookup
< row
: int64 706101556
: string
| fid_b
: string
| children
< row
: int64 754101727
: string
| fid_cols
: string
| orders
< row
: int64 866102126
: string
| fid_trans_fn
: string
| items
< row
: int64 914102297
: string
| fid_sb_fn
: string
| items
< row
: int64 1026102696
: string
| fid_iv
: string
| orders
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
: int64 754101727
: string
| CK_orders_total
: int64 834102012
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 738101670
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 818101955
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 530100929
: string
| fid_a
: string
| parents
< row
: int64 562101043
: string
| fid_cols
: string
| customers
< row
: int64 626101271
: string
| fid_routines
: string
| items
< row
: int64 658101385
: string
| fid_sb_fn
: string
| lookup
< row
: int64 706101556
: string
| fid_b
: string
| children
< row
: int64 754101727
: string
| fid_cols
: string
| orders
< row
: int64 866102126
: string
| fid_trans_fn
: string
| items
< row
: int64 914102297
: string
| fid_sb_fn
: string
| items
< row
: int64 1026102696
: string
| fid_iv
: string
| orders
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 530100929
: int64 0
< row
: int64 562101043
: int64 0
< row
: int64 626101271
: int64 0
< row
: int64 658101385
: int64 0
< row
: int64 706101556
: int64 0
< row
: int64 754101727
: int64 0
< row
: int64 866102126
: int64 0
< row
: int64 914102297
: int64 0
< row
: int64 1026102696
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 530100929
: string
| fid_a
: string
| parents
< row
: int64 706101556
: string
| fid_b
: string
| children
< row
: int64 562101043
: string
| fid_cols
: string
| customers
< row
: int64 754101727
: string
| fid_cols
: string
| orders
< row
: int64 1026102696
: string
| fid_iv
: string
| orders
< row
: int64 626101271
: string
| fid_routines
: string
| items
< row
: int64 914102297
: string
| fid_sb_fn
: string
| items
< row
: int64 658101385
: string
| fid_sb_fn
: string
| lookup
< row
: int64 866102126
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1058102810
: string
| CREATE VIEW [fid_iv].[customer_totals] WITH SCHEMABINDING AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id];
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 978102525
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 962102468
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_created_at];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_balance];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [DF_orders_total];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [CK_orders_total];
| ALTER TABLE [fid_sb_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| ALTER TABLE [fid_trans_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| DROP VIEW IF EXISTS [fid_iv].[customer_totals];
| DROP VIEW IF EXISTS [fid_routines].[v_items];
| DROP VIEW IF EXISTS [fid_routines].[v_item_names];
| DROP PROCEDURE IF EXISTS [fid_routines].[get_items];
| DROP FUNCTION IF EXISTS [fid_routines].[item_name];
| DROP SEQUENCE IF EXISTS [fid_routines].[item_seq];
| DROP FUNCTION IF EXISTS [fid_sb_fn].[lookup_value];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[inner_value];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[outer_value];
| ALTER TABLE [fid_b].[children] DROP CONSTRAINT IF EXISTS [FK_children_parents];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| DROP TABLE IF EXISTS [fid_a].[parents];
| DROP TABLE IF EXISTS [fid_b].[children];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP TABLE IF EXISTS [fid_iv].[orders];
| DROP TABLE IF EXISTS [fid_routines].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[lookup];
| DROP TABLE IF EXISTS [fid_trans_fn].[items];
| DROP SCHEMA IF EXISTS [fid_a];
| DROP SCHEMA IF EXISTS [fid_b];
| DROP SCHEMA IF EXISTS [fid_cols];
| DROP SCHEMA IF EXISTS [fid_iv];
| DROP SCHEMA IF EXISTS [fid_routines];
| DROP SCHEMA IF EXISTS [fid_sb_fn];
| DROP SCHEMA IF EXISTS [fid_trans_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_iv];
< ok 0 -
> exec
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE SCHEMA [fid_sb_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_trans_fn];
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq]
|     AS bigint
|     START WITH -9223372036854775808
|     INCREMENT BY 1
|     MINVALUE -9223372036854775808
|     MAXVALUE 9223372036854775807;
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
| CREATE TABLE [fid_a].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_iv].[orders] (
|     [id] int NOT NULL,
|     [customer_id] int NOT NULL,
|     [total] money NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_routines].[items] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[lookup] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_lookup] PRIMARY KEY CLUSTERED ([id] ASC)
| );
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
| CREATE TABLE [fid_b].[children] (
|     [id] int NOT NULL,
|     [parent_id] int NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION
| );
|
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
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
| CREATE TABLE [fid_trans_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_sb_fn].[lookup_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
< ok 0 -
> exec
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_customer_totals] ON
| [fid_iv].[customer_totals] (
|     [customer_id] ASC
| );
|
| CREATE NONCLUSTERED INDEX [IX_customer_totals_count] ON
| [fid_iv].[customer_totals] (
|     [order_count] DESC
| ) INCLUDE ([total]);
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
< ok 0 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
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
: null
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
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_trans_fn
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 1170103209
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1186103266
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1410104064
: string
| ((0))
: string
| DF_orders_total
< row
: int64 1506104406
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 1554104577
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
: int64 1106102981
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
< row
: string
| fid_b
: string
| children
: int64 1314103722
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
< row
: string
| fid_b
: string
| children
: int64 1314103722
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
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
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
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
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
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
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
: int64 1170103209
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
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
: int64 1186103266
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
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
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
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
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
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
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
: int64 5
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
: int64 1410104064
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| orders
: int64 1202103323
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
< row
: string
| fid_iv
: string
| orders
: int64 1202103323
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
< row
: string
| fid_iv
: string
| orders
: int64 1202103323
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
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
< row
: string
| fid_routines
: string
| items
: int64 1234103437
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
< row
: string
| fid_routines
: string
| items
: int64 1234103437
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
< row
: string
| fid_routines
: string
| v_items
: int64 1586104691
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
< row
: string
| fid_routines
: string
| v_items
: int64 1586104691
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1602104748
: int64 1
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
< row
: string
| fid_sb_fn
: string
| lookup
: int64 1266103551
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1522104463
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1522104463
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
: int64 1554104577
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_trans_fn
: string
| items
: int64 1474104292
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
< row
: string
| fid_trans_fn
: string
| items
: int64 1474104292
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
: int64 1506104406
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 1362103893
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1362103893
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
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
: int64 1570104634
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
: int64 1570104634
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| fid_trans_fn
: string
| items
: string
| PK_items
: string
| NONE
: string
| NONE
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 1106102981
: string
| fid_a
: string
| parents
< row
: int64 1138103095
: string
| fid_cols
: string
| customers
< row
: int64 1202103323
: string
| fid_iv
: string
| orders
< row
: int64 1234103437
: string
| fid_routines
: string
| items
< row
: int64 1266103551
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1314103722
: string
| fid_b
: string
| children
< row
: int64 1362103893
: string
| fid_cols
: string
| orders
< row
: int64 1474104292
: string
| fid_trans_fn
: string
| items
< row
: int64 1522104463
: string
| fid_sb_fn
: string
| items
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
: int64 1362103893
: string
| CK_orders_total
: int64 1442104178
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 1346103836
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 1426104121
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 1106102981
: string
| fid_a
: string
| parents
< row
: int64 1138103095
: string
| fid_cols
: string
| customers
< row
: int64 1202103323
: string
| fid_iv
: string
| orders
< row
: int64 1234103437
: string
| fid_routines
: string
| items
< row
: int64 1266103551
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1314103722
: string
| fid_b
: string
| children
< row
: int64 1362103893
: string
| fid_cols
: string
| orders
< row
: int64 1474104292
: string
| fid_trans_fn
: string
| items
< row
: int64 1522104463
: string
| fid_sb_fn
: string
| items
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 1106102981
: int64 0
< row
: int64 1138103095
: int64 0
< row
: int64 1202103323
: int64 0
< row
: int64 1234103437
: int64 0
< row
: int64 1266103551
: int64 0
< row
: int64 1314103722
: int64 0
< row
: int64 1362103893
: int64 0
< row
: int64 1474104292
: int64 0
< row
: int64 1522104463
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
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1106102981
: string
| fid_a
: string
| parents
< row
: int64 1314103722
: string
| fid_b
: string
| children
< row
: int64 1138103095
: string
| fid_cols
: string
| customers
< row
: int64 1362103893
: string
| fid_cols
: string
| orders
< row
: int64 1202103323
: string
| fid_iv
: string
| orders
< row
: int64 1234103437
: string
| fid_routines
: string
| items
< row
: int64 1522104463
: string
| fid_sb_fn
: string
| items
< row
: int64 1266103551
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1474104292
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
: string
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 1602104748
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1586104691
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| CREATE TABLE [fid_tmp].[events] ([id] INT NOT NULL, [note] VARCHAR(20) SPARSE NULL, [code] INT SPARSE NULL);
< ok 0 -
> exec
| CREATE TABLE [fid_tmp].[archive] ([id] INT NULL, [note] VARCHAR(20) NULL) WITH (DATA_COMPRESSION = PAGE);
< ok 0 -
> exec
| CREATE TABLE [fid_tmp].[facts] ([id] INT NULL, [v] INT NULL);
< ok 0 -
> exec
| CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_tmp].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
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
: null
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
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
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
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 1170103209
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1186103266
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1410104064
: string
| ((0))
: string
| DF_orders_total
< row
: int64 1506104406
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 1554104577
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
< row
: int64 1682105033
: string
| (sysutcdatetime())
: string
| DF_prices_from
< row
: int64 1698105090
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
: int64 1106102981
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
< row
: string
| fid_b
: string
| children
: int64 1314103722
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
< row
: string
| fid_b
: string
| children
: int64 1314103722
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
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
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
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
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
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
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
: int64 1170103209
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1138103095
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
: int64 1186103266
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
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
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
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
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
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
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
: int64 5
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
: int64 1410104064
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| orders
: int64 1202103323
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
< row
: string
| fid_iv
: string
| orders
: int64 1202103323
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
< row
: string
| fid_iv
: string
| orders
: int64 1202103323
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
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
< row
: string
| fid_routines
: string
| items
: int64 1234103437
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
< row
: string
| fid_routines
: string
| items
: int64 1234103437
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
< row
: string
| fid_routines
: string
| v_items
: int64 1586104691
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
< row
: string
| fid_routines
: string
| v_items
: int64 1586104691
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1602104748
: int64 1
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
< row
: string
| fid_sb_fn
: string
| lookup
: int64 1266103551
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1522104463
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1522104463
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
: int64 1554104577
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices
: int64 1650104919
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
< row
: string
| fid_tmp
: string
| prices
: int64 1650104919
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
< row
: string
| fid_tmp
: string
| prices
: int64 1650104919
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
: int64 1682105033
: null
: null
: bool false
: bool false
: bool true
< row
: string
| fid_tmp
: string
| prices
: int64 1650104919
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
: int64 1698105090
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices_all
: int64 1730105204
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 1730105204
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
< row
: string
| fid_tmp
: string
| slots
: int64 1746105261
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
< row
: string
| fid_tmp
: string
| slots
: int64 1746105261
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
< row
: string
| fid_tmp
: string
| slots
: int64 1746105261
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
< row
: string
| fid_tmp
: string
| events
: int64 1778105375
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
< row
: string
| fid_tmp
: string
| events
: int64 1778105375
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
< row
: string
| fid_tmp
: string
| events
: int64 1778105375
: int64 3
: string
| code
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
< row
: string
| fid_tmp
: string
| archive
: int64 1794105432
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
< row
: string
| fid_tmp
: string
| archive
: int64 1794105432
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
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| facts
: int64 1810105489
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
< row
: string
| fid_tmp
: string
| facts
: int64 1810105489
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1714105147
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1714105147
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1714105147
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1714105147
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
< row
: string
| fid_trans_fn
: string
| items
: int64 1474104292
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
< row
: string
| fid_trans_fn
: string
| items
: int64 1474104292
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
: int64 1506104406
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 1362103893
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1362103893
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1362103893
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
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
: int64 1570104634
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
: int64 1570104634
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
: int64 1810105489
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
: int64 1810105489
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
: int64 1650104919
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
: int64 1714105147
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
: int64 1714105147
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 1106102981
: string
| fid_a
: string
| parents
< row
: int64 1138103095
: string
| fid_cols
: string
| customers
< row
: int64 1202103323
: string
| fid_iv
: string
| orders
< row
: int64 1234103437
: string
| fid_routines
: string
| items
< row
: int64 1266103551
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1314103722
: string
| fid_b
: string
| children
< row
: int64 1362103893
: string
| fid_cols
: string
| orders
< row
: int64 1474104292
: string
| fid_trans_fn
: string
| items
< row
: int64 1522104463
: string
| fid_sb_fn
: string
| items
< row
: int64 1650104919
: string
| fid_tmp
: string
| prices
< row
: int64 1714105147
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1746105261
: string
| fid_tmp
: string
| slots
< row
: int64 1778105375
: string
| fid_tmp
: string
| events
< row
: int64 1794105432
: string
| fid_tmp
: string
| archive
< row
: int64 1810105489
: string
| fid_tmp
: string
| facts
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
: int64 1362103893
: string
| CK_orders_total
: int64 1442104178
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 1346103836
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 1426104121
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 1106102981
: string
| fid_a
: string
| parents
< row
: int64 1138103095
: string
| fid_cols
: string
| customers
< row
: int64 1202103323
: string
| fid_iv
: string
| orders
< row
: int64 1234103437
: string
| fid_routines
: string
| items
< row
: int64 1266103551
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1314103722
: string
| fid_b
: string
| children
< row
: int64 1362103893
: string
| fid_cols
: string
| orders
< row
: int64 1474104292
: string
| fid_trans_fn
: string
| items
< row
: int64 1522104463
: string
| fid_sb_fn
: string
| items
< row
: int64 1650104919
: string
| fid_tmp
: string
| prices
< row
: int64 1714105147
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1746105261
: string
| fid_tmp
: string
| slots
< row
: int64 1778105375
: string
| fid_tmp
: string
| events
< row
: int64 1794105432
: string
| fid_tmp
: string
| archive
< row
: int64 1810105489
: string
| fid_tmp
: string
| facts
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 1106102981
: int64 0
< row
: int64 1138103095
: int64 0
< row
: int64 1202103323
: int64 0
< row
: int64 1234103437
: int64 0
< row
: int64 1266103551
: int64 0
< row
: int64 1314103722
: int64 0
< row
: int64 1362103893
: int64 0
< row
: int64 1474104292
: int64 0
< row
: int64 1522104463
: int64 0
< row
: int64 1650104919
: int64 0
< row
: int64 1714105147
: int64 0
< row
: int64 1746105261
: int64 0
< row
: int64 1778105375
: int64 0
< row
: int64 1794105432
: int64 0
< row
: int64 1810105489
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
: int64 1650104919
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
: int64 1746105261
: string
| s
: string
| e
: int64 0
: null
: null
: null
: null
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1106102981
: string
| fid_a
: string
| parents
< row
: int64 1314103722
: string
| fid_b
: string
| children
< row
: int64 1138103095
: string
| fid_cols
: string
| customers
< row
: int64 1362103893
: string
| fid_cols
: string
| orders
< row
: int64 1202103323
: string
| fid_iv
: string
| orders
< row
: int64 1234103437
: string
| fid_routines
: string
| items
< row
: int64 1522104463
: string
| fid_sb_fn
: string
| items
< row
: int64 1266103551
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1794105432
: string
| fid_tmp
: string
| archive
< row
: int64 1778105375
: string
| fid_tmp
: string
| events
< row
: int64 1810105489
: string
| fid_tmp
: string
| facts
< row
: int64 1650104919
: string
| fid_tmp
: string
| prices
< row
: int64 1746105261
: string
| fid_tmp
: string
| slots
< row
: int64 1714105147
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1474104292
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1570104634
: string
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 1602104748
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1586104691
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices_all
: int64 1730105204
: string
| CREATE VIEW [fid_tmp].[prices_all] AS SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL;
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| ALTER TABLE [fid_tmp].[prices] SET (SYSTEM_VERSIONING = OFF);
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_created_at];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_balance];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [DF_orders_total];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [CK_orders_total];
| ALTER TABLE [fid_sb_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| ALTER TABLE [fid_tmp].[prices] DROP CONSTRAINT IF EXISTS [DF_prices_from];
| ALTER TABLE [fid_tmp].[prices] DROP CONSTRAINT IF EXISTS [DF_prices_to];
| ALTER TABLE [fid_trans_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| DROP VIEW IF EXISTS [fid_iv].[customer_totals];
| DROP VIEW IF EXISTS [fid_routines].[v_items];
| DROP VIEW IF EXISTS [fid_routines].[v_item_names];
| DROP PROCEDURE IF EXISTS [fid_routines].[get_items];
| DROP FUNCTION IF EXISTS [fid_routines].[item_name];
| DROP SEQUENCE IF EXISTS [fid_routines].[item_seq];
| DROP FUNCTION IF EXISTS [fid_sb_fn].[lookup_value];
| DROP VIEW IF EXISTS [fid_tmp].[prices_all];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[inner_value];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[outer_value];
| ALTER TABLE [fid_b].[children] DROP CONSTRAINT IF EXISTS [FK_children_parents];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| DROP TABLE IF EXISTS [fid_a].[parents];
| DROP TABLE IF EXISTS [fid_b].[children];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP TABLE IF EXISTS [fid_iv].[orders];
| DROP TABLE IF EXISTS [fid_routines].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[lookup];
| DROP TABLE IF EXISTS [fid_tmp].[archive];
| DROP TABLE IF EXISTS [fid_tmp].[events];
| DROP TABLE IF EXISTS [fid_tmp].[facts];
| DROP TABLE IF EXISTS [fid_tmp].[prices];
| DROP TABLE IF EXISTS [fid_tmp].[slots];
| DROP TABLE IF EXISTS [fid_tmp_hist].[prices];
| DROP TABLE IF EXISTS [fid_trans_fn].[items];
| DROP SCHEMA IF EXISTS [fid_a];
| DROP SCHEMA IF EXISTS [fid_b];
| DROP SCHEMA IF EXISTS [fid_cols];
| DROP SCHEMA IF EXISTS [fid_iv];
| DROP SCHEMA IF EXISTS [fid_routines];
| DROP SCHEMA IF EXISTS [fid_sb_fn];
| DROP SCHEMA IF EXISTS [fid_tmp];
| DROP SCHEMA IF EXISTS [fid_tmp_hist];
| DROP SCHEMA IF EXISTS [fid_trans_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_iv];
< ok 0 -
> exec
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE SCHEMA [fid_sb_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp_hist];
< ok 0 -
> exec
| CREATE SCHEMA [fid_trans_fn];
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq]
|     AS bigint
|     START WITH -9223372036854775808
|     INCREMENT BY 1
|     MINVALUE -9223372036854775808
|     MAXVALUE 9223372036854775807;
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
| CREATE TABLE [fid_a].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_iv].[orders] (
|     [id] int NOT NULL,
|     [customer_id] int NOT NULL,
|     [total] money NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_routines].[items] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[lookup] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_lookup] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_tmp].[archive] (
|     [id] int,
|     [note] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS
| ) WITH (DATA_COMPRESSION = PAGE);
|
| CREATE TABLE [fid_tmp].[events] (
|     [id] int NOT NULL,
|     [note] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS SPARSE,
|     [code] int SPARSE
| );
|
| CREATE TABLE [fid_tmp].[facts] (
|     [id] int,
|     [v] int
| );
|
| CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_tmp].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
|
| CREATE TABLE [fid_tmp].[prices] (
|     [id] int NOT NULL,
|     [amount] decimal(10, 2) NOT NULL,
|     [valid_from] datetime2(3) GENERATED ALWAYS AS ROW START HIDDEN CONSTRAINT [DF_prices_from] DEFAULT (sysutcdatetime()) NOT NULL,
|     [valid_to] datetime2(3) GENERATED ALWAYS AS ROW END CONSTRAINT [DF_prices_to] DEFAULT (CONVERT([datetime2](3),'9999-12-31 23:59:59.999')) NOT NULL,
|     CONSTRAINT [PK_prices] PRIMARY KEY CLUSTERED ([id] ASC) WITH (DATA_COMPRESSION = ROW),
|     PERIOD FOR SYSTEM_TIME ([valid_from], [valid_to])
| );
|
| CREATE NONCLUSTERED INDEX [IX_prices_amount] ON
| [fid_tmp].[prices] (
|     [amount] ASC
| ) WITH (DATA_COMPRESSION = PAGE);
|
| CREATE TABLE [fid_tmp].[slots] (
|     [id] int NOT NULL,
|     [s] datetime2(7) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
|     [e] datetime2(7) GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
|     CONSTRAINT [PK_slots] PRIMARY KEY CLUSTERED ([id] ASC),
|     PERIOD FOR SYSTEM_TIME ([s], [e])
| );
|
| CREATE TABLE [fid_tmp_hist].[prices] (
|     [id] int NOT NULL,
|     [amount] decimal(10, 2) NOT NULL,
|     [valid_from] datetime2(3) NOT NULL,
|     [valid_to] datetime2(3) NOT NULL
| );
|
| CREATE CLUSTERED INDEX [ix_prices] ON
| [fid_tmp_hist].[prices] (
|     [valid_to] ASC,
|     [valid_from] ASC
| ) WITH (DATA_COMPRESSION = PAGE);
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
| CREATE TABLE [fid_b].[children] (
|     [id] int NOT NULL,
|     [parent_id] int NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION
| );
|
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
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
| CREATE TABLE [fid_trans_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_sb_fn].[lookup_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
< ok 0 -
> exec
| ALTER TABLE [fid_tmp].[prices] SET (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_tmp_hist].[prices], HISTORY_RETENTION_PERIOD = 6 MONTH));
< ok 0 -
> exec
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_customer_totals] ON
| [fid_iv].[customer_totals] (
|     [customer_id] ASC
| );
|
| CREATE NONCLUSTERED INDEX [IX_customer_totals_count] ON
| [fid_iv].[customer_totals] (
|     [order_count] DESC
| ) INCLUDE ([total]);
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
< ok 0 -
> exec
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
< ok 0 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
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
: null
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
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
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
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 174623665
: string
| ((0))
: string
| DF_orders_total
< row
: int64 270624007
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 318624178
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
< row
: int64 1922105888
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1938105945
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 2130106629
: string
| (sysutcdatetime())
: string
| DF_prices_from
< row
: int64 2146106686
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
: int64 1858105660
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
< row
: string
| fid_b
: string
| children
: int64 78623323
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
< row
: string
| fid_b
: string
| children
: int64 78623323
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
< row
: string
| fid_cols
: string
| orders
: int64 126623494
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
< row
: string
| fid_cols
: string
| orders
: int64 126623494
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
< row
: string
| fid_cols
: string
| orders
: int64 126623494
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 126623494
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
< row
: string
| fid_cols
: string
| orders
: int64 126623494
: int64 5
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
: int64 174623665
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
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
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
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
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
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
: int64 1922105888
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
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
: int64 1938105945
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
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
< row
: string
| fid_iv
: string
| orders
: int64 1954106002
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
< row
: string
| fid_iv
: string
| orders
: int64 1954106002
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
< row
: string
| fid_iv
: string
| orders
: int64 1954106002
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
< row
: string
| fid_routines
: string
| v_items
: int64 350624292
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
< row
: string
| fid_routines
: string
| v_items
: int64 350624292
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 382624406
: int64 1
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
< row
: string
| fid_routines
: string
| items
: int64 1986106116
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
< row
: string
| fid_routines
: string
| items
: int64 1986106116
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
< row
: string
| fid_sb_fn
: string
| items
: int64 286624064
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
< row
: string
| fid_sb_fn
: string
| items
: int64 286624064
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
: int64 318624178
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_sb_fn
: string
| lookup
: int64 2018106230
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
< row
: string
| fid_tmp
: string
| slots
: int64 14623095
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
< row
: string
| fid_tmp
: string
| slots
: int64 14623095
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
< row
: string
| fid_tmp
: string
| slots
: int64 14623095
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 366624349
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 366624349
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
< row
: string
| fid_tmp
: string
| archive
: int64 2050106344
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
< row
: string
| fid_tmp
: string
| archive
: int64 2050106344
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
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| events
: int64 2066106401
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
< row
: string
| fid_tmp
: string
| events
: int64 2066106401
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
< row
: string
| fid_tmp
: string
| events
: int64 2066106401
: int64 3
: string
| code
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
< row
: string
| fid_tmp
: string
| facts
: int64 2082106458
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
< row
: string
| fid_tmp
: string
| facts
: int64 2082106458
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
< row
: string
| fid_tmp
: string
| prices
: int64 2098106515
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
< row
: string
| fid_tmp
: string
| prices
: int64 2098106515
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
< row
: string
| fid_tmp
: string
| prices
: int64 2098106515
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
: int64 2130106629
: null
: null
: bool false
: bool false
: bool true
< row
: string
| fid_tmp
: string
| prices
: int64 2098106515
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
: int64 2146106686
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_tmp_hist
: string
| prices
: int64 46623209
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 46623209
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 46623209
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 46623209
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
< row
: string
| fid_trans_fn
: string
| items
: int64 238623893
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
< row
: string
| fid_trans_fn
: string
| items
: int64 238623893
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
: int64 270624007
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 126623494
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 126623494
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 126623494
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 126623494
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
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
: int64 334624235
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
: int64 334624235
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
: int64 2082106458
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
: int64 2082106458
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
: int64 2098106515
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
: int64 46623209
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
: int64 46623209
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 14623095
: string
| fid_tmp
: string
| slots
< row
: int64 46623209
: string
| fid_tmp_hist
: string
| prices
< row
: int64 78623323
: string
| fid_b
: string
| children
< row
: int64 126623494
: string
| fid_cols
: string
| orders
< row
: int64 238623893
: string
| fid_trans_fn
: string
| items
< row
: int64 286624064
: string
| fid_sb_fn
: string
| items
< row
: int64 1858105660
: string
| fid_a
: string
| parents
< row
: int64 1890105774
: string
| fid_cols
: string
| customers
< row
: int64 1954106002
: string
| fid_iv
: string
| orders
< row
: int64 1986106116
: string
| fid_routines
: string
| items
< row
: int64 2018106230
: string
| fid_sb_fn
: string
| lookup
< row
: int64 2050106344
: string
| fid_tmp
: string
| archive
< row
: int64 2066106401
: string
| fid_tmp
: string
| events
< row
: int64 2082106458
: string
| fid_tmp
: string
| facts
< row
: int64 2098106515
: string
| fid_tmp
: string
| prices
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
: int64 126623494
: string
| CK_orders_total
: int64 206623779
: string
| ([total]>=(0))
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 110623437
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 190623722
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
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
: int64 14623095
: string
| fid_tmp
: string
| slots
< row
: int64 46623209
: string
| fid_tmp_hist
: string
| prices
< row
: int64 78623323
: string
| fid_b
: string
| children
< row
: int64 126623494
: string
| fid_cols
: string
| orders
< row
: int64 238623893
: string
| fid_trans_fn
: string
| items
< row
: int64 286624064
: string
| fid_sb_fn
: string
| items
< row
: int64 1858105660
: string
| fid_a
: string
| parents
< row
: int64 1890105774
: string
| fid_cols
: string
| customers
< row
: int64 1954106002
: string
| fid_iv
: string
| orders
< row
: int64 1986106116
: string
| fid_routines
: string
| items
< row
: int64 2018106230
: string
| fid_sb_fn
: string
| lookup
< row
: int64 2050106344
: string
| fid_tmp
: string
| archive
< row
: int64 2066106401
: string
| fid_tmp
: string
| events
< row
: int64 2082106458
: string
| fid_tmp
: string
| facts
< row
: int64 2098106515
: string
| fid_tmp
: string
| prices
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 14623095
: int64 0
< row
: int64 46623209
: int64 0
< row
: int64 78623323
: int64 0
< row
: int64 126623494
: int64 0
< row
: int64 238623893
: int64 0
< row
: int64 286624064
: int64 0
< row
: int64 1858105660
: int64 0
< row
: int64 1890105774
: int64 0
< row
: int64 1954106002
: int64 0
< row
: int64 1986106116
: int64 0
< row
: int64 2018106230
: int64 0
< row
: int64 2050106344
: int64 0
< row
: int64 2066106401
: int64 0
< row
: int64 2082106458
: int64 0
< row
: int64 2098106515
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
: int64 14623095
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
: int64 2098106515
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
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1858105660
: string
| fid_a
: string
| parents
< row
: int64 78623323
: string
| fid_b
: string
| children
< row
: int64 1890105774
: string
| fid_cols
: string
| customers
< row
: int64 126623494
: string
| fid_cols
: string
| orders
< row
: int64 1954106002
: string
| fid_iv
: string
| orders
< row
: int64 1986106116
: string
| fid_routines
: string
| items
< row
: int64 286624064
: string
| fid_sb_fn
: string
| items
< row
: int64 2018106230
: string
| fid_sb_fn
: string
| lookup
< row
: int64 2050106344
: string
| fid_tmp
: string
| archive
< row
: int64 2066106401
: string
| fid_tmp
: string
| events
< row
: int64 2082106458
: string
| fid_tmp
: string
| facts
< row
: int64 2098106515
: string
| fid_tmp
: string
| prices
< row
: int64 14623095
: string
| fid_tmp
: string
| slots
< row
: int64 46623209
: string
| fid_tmp_hist
: string
| prices
< row
: int64 238623893
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
: string
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 382624406
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 350624292
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices_all
: int64 366624349
: string
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| CREATE SCHEMA [fid_state];
< ok 0 -
> exec
| CREATE TABLE [fid_state].[parents] ([id] INT NOT NULL CONSTRAINT [PK_parents] PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE [fid_state].[kids] (
|     [id] INT NOT NULL CONSTRAINT [PK_kids] PRIMARY KEY CONSTRAINT [CK_kids_nfr] CHECK NOT FOR REPLICATION ([id] > 0),
|     [guid] UNIQUEIDENTIFIER ROWGUIDCOL NOT NULL CONSTRAINT [DF_kids_guid] DEFAULT (NEWSEQUENTIALID()),
|     [a] INT NULL,
|     [b] INT NULL,
|     [c] INT NULL CONSTRAINT [FK_kids_nfr] FOREIGN KEY REFERENCES [fid_state].[parents] ([id]) NOT FOR REPLICATION
| );
< ok 0 -
> exec
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_untrusted] CHECK ([a] >= 0), CONSTRAINT [FK_kids_untrusted] FOREIGN KEY ([a]) REFERENCES [fid_state].[parents] ([id]);
< ok 0 -
> exec
| ALTER TABLE [fid_state].[kids] ADD CONSTRAINT [CK_kids_disabled] CHECK ([b] < 100), CONSTRAINT [FK_kids_disabled] FOREIGN KEY ([b]) REFERENCES [fid_state].[parents] ([id]);
< ok 0 -
> exec
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [CK_kids_disabled], [FK_kids_disabled], [FK_kids_nfr];
< ok 0 -
> exec
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD [d] INT NULL CONSTRAINT [CK_kids_d] CHECK ([d] > 0) CONSTRAINT [FK_kids_d] FOREIGN KEY REFERENCES [fid_state].[parents] ([id]);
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
: null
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
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_state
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
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 174623665
: string
| ((0))
: string
| DF_orders_total
< row
: int64 270624007
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 318624178
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
< row
: int64 510624862
: string
| (newsequentialid())
: string
| DF_kids_guid
< row
: int64 1922105888
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1938105945
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 2130106629
: string
| (sysutcdatetime())
: string
| DF_prices_from
< row
: int64 2146106686
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
: int64 1858105660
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
< row
: string
| fid_b
: string
| children
: int64 78623323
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
< row
: string
| fid_b
: string
| children
: int64 78623323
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
< row
: string
| fid_cols
: string
| orders
: int64 126623494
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
< row
: string
| fid_cols
: string
| orders
: int64 126623494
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
< row
: string
| fid_cols
: string
| orders
: int64 126623494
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 126623494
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
< row
: string
| fid_cols
: string
| orders
: int64 126623494
: int64 5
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
: int64 174623665
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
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
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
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
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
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
: int64 1922105888
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1890105774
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
: int64 1938105945
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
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
< row
: string
| fid_iv
: string
| orders
: int64 1954106002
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
< row
: string
| fid_iv
: string
| orders
: int64 1954106002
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
< row
: string
| fid_iv
: string
| orders
: int64 1954106002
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
< row
: string
| fid_routines
: string
| v_items
: int64 350624292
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
< row
: string
| fid_routines
: string
| v_items
: int64 350624292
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 382624406
: int64 1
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
< row
: string
| fid_routines
: string
| items
: int64 1986106116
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
< row
: string
| fid_routines
: string
| items
: int64 1986106116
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
< row
: string
| fid_sb_fn
: string
| items
: int64 286624064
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
< row
: string
| fid_sb_fn
: string
| items
: int64 286624064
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
: int64 318624178
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_sb_fn
: string
| lookup
: int64 2018106230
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
< row
: string
| fid_state
: string
| parents
: int64 430624577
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
< row
: string
| fid_state
: string
| kids
: int64 462624691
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
< row
: string
| fid_state
: string
| kids
: int64 462624691
: int64 2
: string
| guid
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
: int64 510624862
: null
: null
: bool false
: bool true
: bool false
< row
: string
| fid_state
: string
| kids
: int64 462624691
: int64 3
: string
| a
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
< row
: string
| fid_state
: string
| kids
: int64 462624691
: int64 4
: string
| b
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
< row
: string
| fid_state
: string
| kids
: int64 462624691
: int64 5
: string
| c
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
< row
: string
| fid_state
: string
| kids
: int64 462624691
: int64 6
: string
| d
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
< row
: string
| fid_tmp
: string
| slots
: int64 14623095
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
< row
: string
| fid_tmp
: string
| slots
: int64 14623095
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
< row
: string
| fid_tmp
: string
| slots
: int64 14623095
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 366624349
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 366624349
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
< row
: string
| fid_tmp
: string
| archive
: int64 2050106344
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
< row
: string
| fid_tmp
: string
| archive
: int64 2050106344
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
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| events
: int64 2066106401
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
< row
: string
| fid_tmp
: string
| events
: int64 2066106401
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
< row
: string
| fid_tmp
: string
| events
: int64 2066106401
: int64 3
: string
| code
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
< row
: string
| fid_tmp
: string
| facts
: int64 2082106458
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
< row
: string
| fid_tmp
: string
| facts
: int64 2082106458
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
< row
: string
| fid_tmp
: string
| prices
: int64 2098106515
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
< row
: string
| fid_tmp
: string
| prices
: int64 2098106515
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
< row
: string
| fid_tmp
: string
| prices
: int64 2098106515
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
: int64 2130106629
: null
: null
: bool false
: bool false
: bool true
< row
: string
| fid_tmp
: string
| prices
: int64 2098106515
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
: int64 2146106686
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_tmp_hist
: string
| prices
: int64 46623209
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 46623209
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 46623209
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 46623209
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
< row
: string
| fid_trans_fn
: string
| items
: int64 238623893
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
< row
: string
| fid_trans_fn
: string
| items
: int64 238623893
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
: int64 270624007
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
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
| fid_state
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 126623494
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 126623494
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 126623494
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 126623494
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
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
: int64 334624235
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
: int64 334624235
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
: int64 2082106458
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
: int64 2082106458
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
: int64 2098106515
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
: int64 46623209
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
: int64 46623209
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
: string
| NONE
: string
| NONE
< row
: string
| fid_state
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
| fid_tmp
: string
| archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 14623095
: string
| fid_tmp
: string
| slots
< row
: int64 46623209
: string
| fid_tmp_hist
: string
| prices
< row
: int64 78623323
: string
| fid_b
: string
| children
< row
: int64 126623494
: string
| fid_cols
: string
| orders
< row
: int64 238623893
: string
| fid_trans_fn
: string
| items
< row
: int64 286624064
: string
| fid_sb_fn
: string
| items
< row
: int64 430624577
: string
| fid_state
: string
| parents
< row
: int64 462624691
: string
| fid_state
: string
| kids
< row
: int64 1858105660
: string
| fid_a
: string
| parents
< row
: int64 1890105774
: string
| fid_cols
: string
| customers
< row
: int64 1954106002
: string
| fid_iv
: string
| orders
< row
: int64 1986106116
: string
| fid_routines
: string
| items
< row
: int64 2018106230
: string
| fid_sb_fn
: string
| lookup
< row
: int64 2050106344
: string
| fid_tmp
: string
| archive
< row
: int64 2066106401
: string
| fid_tmp
: string
| events
< row
: int64 2082106458
: string
| fid_tmp
: string
| facts
< row
: int64 2098106515
: string
| fid_tmp
: string
| prices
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
: int64 126623494
: string
| CK_orders_total
: int64 206623779
: string
| ([total]>=(0))
: bool false
: bool false
: bool false
< row
: int64 462624691
: string
| CK_kids_d
: int64 606625204
: string
| ([d]>(0))
: bool false
: bool true
: bool false
< row
: int64 462624691
: string
| CK_kids_disabled
: int64 574625090
: string
| ([b]<(100))
: bool true
: bool true
: bool false
< row
: int64 462624691
: string
| CK_kids_nfr
: int64 494624805
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 462624691
: string
| CK_kids_untrusted
: int64 542624976
: string
| ([a]>=(0))
: bool false
: bool true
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 110623437
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 190623722
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 526624919
: string
| FK_kids_nfr
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool true
: string
| c
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 558625033
: string
| FK_kids_untrusted
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| a
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 590625147
: string
| FK_kids_disabled
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool false
: string
| b
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 622625261
: string
| FK_kids_d
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| d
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
: int64 14623095
: string
| fid_tmp
: string
| slots
< row
: int64 46623209
: string
| fid_tmp_hist
: string
| prices
< row
: int64 78623323
: string
| fid_b
: string
| children
< row
: int64 126623494
: string
| fid_cols
: string
| orders
< row
: int64 238623893
: string
| fid_trans_fn
: string
| items
< row
: int64 286624064
: string
| fid_sb_fn
: string
| items
< row
: int64 430624577
: string
| fid_state
: string
| parents
< row
: int64 462624691
: string
| fid_state
: string
| kids
< row
: int64 1858105660
: string
| fid_a
: string
| parents
< row
: int64 1890105774
: string
| fid_cols
: string
| customers
< row
: int64 1954106002
: string
| fid_iv
: string
| orders
< row
: int64 1986106116
: string
| fid_routines
: string
| items
< row
: int64 2018106230
: string
| fid_sb_fn
: string
| lookup
< row
: int64 2050106344
: string
| fid_tmp
: string
| archive
< row
: int64 2066106401
: string
| fid_tmp
: string
| events
< row
: int64 2082106458
: string
| fid_tmp
: string
| facts
< row
: int64 2098106515
: string
| fid_tmp
: string
| prices
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 14623095
: int64 0
< row
: int64 46623209
: int64 0
< row
: int64 78623323
: int64 0
< row
: int64 126623494
: int64 0
< row
: int64 238623893
: int64 0
< row
: int64 286624064
: int64 0
< row
: int64 430624577
: int64 0
< row
: int64 462624691
: int64 0
< row
: int64 1858105660
: int64 0
< row
: int64 1890105774
: int64 0
< row
: int64 1954106002
: int64 0
< row
: int64 1986106116
: int64 0
< row
: int64 2018106230
: int64 0
< row
: int64 2050106344
: int64 0
< row
: int64 2066106401
: int64 0
< row
: int64 2082106458
: int64 0
< row
: int64 2098106515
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
: int64 14623095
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
: int64 2098106515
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
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1858105660
: string
| fid_a
: string
| parents
< row
: int64 78623323
: string
| fid_b
: string
| children
< row
: int64 1890105774
: string
| fid_cols
: string
| customers
< row
: int64 126623494
: string
| fid_cols
: string
| orders
< row
: int64 1954106002
: string
| fid_iv
: string
| orders
< row
: int64 1986106116
: string
| fid_routines
: string
| items
< row
: int64 286624064
: string
| fid_sb_fn
: string
| items
< row
: int64 2018106230
: string
| fid_sb_fn
: string
| lookup
< row
: int64 462624691
: string
| fid_state
: string
| kids
< row
: int64 430624577
: string
| fid_state
: string
| parents
< row
: int64 2050106344
: string
| fid_tmp
: string
| archive
< row
: int64 2066106401
: string
| fid_tmp
: string
| events
< row
: int64 2082106458
: string
| fid_tmp
: string
| facts
< row
: int64 2098106515
: string
| fid_tmp
: string
| prices
< row
: int64 14623095
: string
| fid_tmp
: string
| slots
< row
: int64 46623209
: string
| fid_tmp_hist
: string
| prices
< row
: int64 238623893
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 334624235
: string
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 382624406
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 350624292
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices_all
: int64 366624349
: string
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| ALTER TABLE [fid_tmp].[prices] SET (SYSTEM_VERSIONING = OFF);
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_created_at];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_balance];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [DF_orders_total];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [CK_orders_total];
| ALTER TABLE [fid_sb_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [DF_kids_guid];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_d];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_disabled];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_nfr];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_untrusted];
| ALTER TABLE [fid_tmp].[prices] DROP CONSTRAINT IF EXISTS [DF_prices_from];
| ALTER TABLE [fid_tmp].[prices] DROP CONSTRAINT IF EXISTS [DF_prices_to];
| ALTER TABLE [fid_trans_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| DROP VIEW IF EXISTS [fid_iv].[customer_totals];
| DROP VIEW IF EXISTS [fid_routines].[v_items];
| DROP VIEW IF EXISTS [fid_routines].[v_item_names];
| DROP PROCEDURE IF EXISTS [fid_routines].[get_items];
| DROP FUNCTION IF EXISTS [fid_routines].[item_name];
| DROP SEQUENCE IF EXISTS [fid_routines].[item_seq];
| DROP FUNCTION IF EXISTS [fid_sb_fn].[lookup_value];
| DROP VIEW IF EXISTS [fid_tmp].[prices_all];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[inner_value];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[outer_value];
| ALTER TABLE [fid_b].[children] DROP CONSTRAINT IF EXISTS [FK_children_parents];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_d];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_disabled];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_nfr];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_untrusted];
| DROP TABLE IF EXISTS [fid_a].[parents];
| DROP TABLE IF EXISTS [fid_b].[children];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP TABLE IF EXISTS [fid_iv].[orders];
| DROP TABLE IF EXISTS [fid_routines].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[lookup];
| DROP TABLE IF EXISTS [fid_state].[kids];
| DROP TABLE IF EXISTS [fid_state].[parents];
| DROP TABLE IF EXISTS [fid_tmp].[archive];
| DROP TABLE IF EXISTS [fid_tmp].[events];
| DROP TABLE IF EXISTS [fid_tmp].[facts];
| DROP TABLE IF EXISTS [fid_tmp].[prices];
| DROP TABLE IF EXISTS [fid_tmp].[slots];
| DROP TABLE IF EXISTS [fid_tmp_hist].[prices];
| DROP TABLE IF EXISTS [fid_trans_fn].[items];
| DROP SCHEMA IF EXISTS [fid_a];
| DROP SCHEMA IF EXISTS [fid_b];
| DROP SCHEMA IF EXISTS [fid_cols];
| DROP SCHEMA IF EXISTS [fid_iv];
| DROP SCHEMA IF EXISTS [fid_routines];
| DROP SCHEMA IF EXISTS [fid_sb_fn];
| DROP SCHEMA IF EXISTS [fid_state];
| DROP SCHEMA IF EXISTS [fid_tmp];
| DROP SCHEMA IF EXISTS [fid_tmp_hist];
| DROP SCHEMA IF EXISTS [fid_trans_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_iv];
< ok 0 -
> exec
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE SCHEMA [fid_sb_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_state];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp_hist];
< ok 0 -
> exec
| CREATE SCHEMA [fid_trans_fn];
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq]
|     AS bigint
|     START WITH -9223372036854775808
|     INCREMENT BY 1
|     MINVALUE -9223372036854775808
|     MAXVALUE 9223372036854775807;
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
| CREATE TABLE [fid_a].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_iv].[orders] (
|     [id] int NOT NULL,
|     [customer_id] int NOT NULL,
|     [total] money NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_routines].[items] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[lookup] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_lookup] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_state].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_tmp].[archive] (
|     [id] int,
|     [note] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS
| ) WITH (DATA_COMPRESSION = PAGE);
|
| CREATE TABLE [fid_tmp].[events] (
|     [id] int NOT NULL,
|     [note] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS SPARSE,
|     [code] int SPARSE
| );
|
| CREATE TABLE [fid_tmp].[facts] (
|     [id] int,
|     [v] int
| );
|
| CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_tmp].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
|
| CREATE TABLE [fid_tmp].[prices] (
|     [id] int NOT NULL,
|     [amount] decimal(10, 2) NOT NULL,
|     [valid_from] datetime2(3) GENERATED ALWAYS AS ROW START HIDDEN CONSTRAINT [DF_prices_from] DEFAULT (sysutcdatetime()) NOT NULL,
|     [valid_to] datetime2(3) GENERATED ALWAYS AS ROW END CONSTRAINT [DF_prices_to] DEFAULT (CONVERT([datetime2](3),'9999-12-31 23:59:59.999')) NOT NULL,
|     CONSTRAINT [PK_prices] PRIMARY KEY CLUSTERED ([id] ASC) WITH (DATA_COMPRESSION = ROW),
|     PERIOD FOR SYSTEM_TIME ([valid_from], [valid_to])
| );
|
| CREATE NONCLUSTERED INDEX [IX_prices_amount] ON
| [fid_tmp].[prices] (
|     [amount] ASC
| ) WITH (DATA_COMPRESSION = PAGE);
|
| CREATE TABLE [fid_tmp].[slots] (
|     [id] int NOT NULL,
|     [s] datetime2(7) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
|     [e] datetime2(7) GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
|     CONSTRAINT [PK_slots] PRIMARY KEY CLUSTERED ([id] ASC),
|     PERIOD FOR SYSTEM_TIME ([s], [e])
| );
|
| CREATE TABLE [fid_tmp_hist].[prices] (
|     [id] int NOT NULL,
|     [amount] decimal(10, 2) NOT NULL,
|     [valid_from] datetime2(3) NOT NULL,
|     [valid_to] datetime2(3) NOT NULL
| );
|
| CREATE CLUSTERED INDEX [ix_prices] ON
| [fid_tmp_hist].[prices] (
|     [valid_to] ASC,
|     [valid_from] ASC
| ) WITH (DATA_COMPRESSION = PAGE);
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
| CREATE TABLE [fid_b].[children] (
|     [id] int NOT NULL,
|     [parent_id] int NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION
| );
|
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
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
| CREATE TABLE [fid_state].[kids] (
|     [id] int NOT NULL,
|     [guid] uniqueidentifier ROWGUIDCOL CONSTRAINT [DF_kids_guid] DEFAULT (newsequentialid()) NOT NULL,
|     [a] int,
|     [b] int,
|     [c] int,
|     [d] int,
|     CONSTRAINT [PK_kids] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [CK_kids_nfr] CHECK NOT FOR REPLICATION ([id]>(0))
| );
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_d] FOREIGN KEY ([d]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_disabled] FOREIGN KEY ([b]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [FK_kids_disabled];
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_nfr] FOREIGN KEY ([c]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION NOT FOR REPLICATION;
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [FK_kids_nfr];
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_untrusted] FOREIGN KEY ([a]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_d] CHECK ([d]>(0));
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_disabled] CHECK ([b]<(100));
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [CK_kids_disabled];
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_untrusted] CHECK ([a]>=(0));
|
| CREATE TABLE [fid_trans_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_sb_fn].[lookup_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
< ok 0 -
> exec
| ALTER TABLE [fid_tmp].[prices] SET (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_tmp_hist].[prices], HISTORY_RETENTION_PERIOD = 6 MONTH));
< ok 0 -
> exec
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_customer_totals] ON
| [fid_iv].[customer_totals] (
|     [customer_id] ASC
| );
|
| CREATE NONCLUSTERED INDEX [IX_customer_totals_count] ON
| [fid_iv].[customer_totals] (
|     [order_count] DESC
| ) INCLUDE ([total]);
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
< ok 0 -
> exec
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
< ok 0 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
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
: null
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
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_state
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
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 734625660
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 750625717
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 974626515
: string
| (sysutcdatetime())
: string
| DF_prices_from
< row
: int64 990626572
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
< row
: int64 1166627199
: string
| ((0))
: string
| DF_orders_total
< row
: int64 1262627541
: string
| (newsequentialid())
: string
| DF_kids_guid
< row
: int64 1438628168
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 1486628339
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
: int64 670625432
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
< row
: string
| fid_b
: string
| children
: int64 1070626857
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
< row
: string
| fid_b
: string
| children
: int64 1070626857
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
< row
: string
| fid_cols
: string
| customers
: int64 702625546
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
< row
: string
| fid_cols
: string
| customers
: int64 702625546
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
< row
: string
| fid_cols
: string
| customers
: int64 702625546
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 702625546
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
: int64 734625660
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 702625546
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
: int64 750625717
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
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
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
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
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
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
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
: int64 5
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
: int64 1166627199
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| orders
: int64 766625774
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
< row
: string
| fid_iv
: string
| orders
: int64 766625774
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
< row
: string
| fid_iv
: string
| orders
: int64 766625774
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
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
< row
: string
| fid_routines
: string
| items
: int64 798625888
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
< row
: string
| fid_routines
: string
| items
: int64 798625888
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
< row
: string
| fid_routines
: string
| v_items
: int64 1518628453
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
< row
: string
| fid_routines
: string
| v_items
: int64 1518628453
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1550628567
: int64 1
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
< row
: string
| fid_sb_fn
: string
| lookup
: int64 830626002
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1454628225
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1454628225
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
: int64 1486628339
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_state
: string
| parents
: int64 862626116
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 2
: string
| guid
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
: int64 1262627541
: null
: null
: bool false
: bool true
: bool false
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 3
: string
| a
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 4
: string
| b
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 5
: string
| c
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 6
: string
| d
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
< row
: string
| fid_tmp
: string
| archive
: int64 894626230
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
< row
: string
| fid_tmp
: string
| archive
: int64 894626230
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
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| events
: int64 910626287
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
< row
: string
| fid_tmp
: string
| events
: int64 910626287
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
< row
: string
| fid_tmp
: string
| events
: int64 910626287
: int64 3
: string
| code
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
< row
: string
| fid_tmp
: string
| facts
: int64 926626344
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
< row
: string
| fid_tmp
: string
| facts
: int64 926626344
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
< row
: string
| fid_tmp
: string
| prices
: int64 942626401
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
< row
: string
| fid_tmp
: string
| prices
: int64 942626401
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
< row
: string
| fid_tmp
: string
| prices
: int64 942626401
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
: int64 974626515
: null
: null
: bool false
: bool false
: bool true
< row
: string
| fid_tmp
: string
| prices
: int64 942626401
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
: int64 990626572
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| slots
: int64 1006626629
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
< row
: string
| fid_tmp
: string
| slots
: int64 1006626629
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
< row
: string
| fid_tmp
: string
| slots
: int64 1006626629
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 1534628510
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 1534628510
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1038626743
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1038626743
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1038626743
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1038626743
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
< row
: string
| fid_trans_fn
: string
| items
: int64 1406628054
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
< row
: string
| fid_trans_fn
: string
| items
: int64 1406628054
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
: int64 1438628168
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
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
| fid_state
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cols
: string
| orders
: int64 1118627028
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1118627028
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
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
: int64 1502628396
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
: int64 1502628396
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
: int64 926626344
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
: int64 926626344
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
: int64 942626401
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
: int64 1038626743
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
: int64 1038626743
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
: string
| NONE
: string
| NONE
< row
: string
| fid_state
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
| fid_tmp
: string
| archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 670625432
: string
| fid_a
: string
| parents
< row
: int64 702625546
: string
| fid_cols
: string
| customers
< row
: int64 766625774
: string
| fid_iv
: string
| orders
< row
: int64 798625888
: string
| fid_routines
: string
| items
< row
: int64 830626002
: string
| fid_sb_fn
: string
| lookup
< row
: int64 862626116
: string
| fid_state
: string
| parents
< row
: int64 894626230
: string
| fid_tmp
: string
| archive
< row
: int64 910626287
: string
| fid_tmp
: string
| events
< row
: int64 926626344
: string
| fid_tmp
: string
| facts
< row
: int64 942626401
: string
| fid_tmp
: string
| prices
< row
: int64 1006626629
: string
| fid_tmp
: string
| slots
< row
: int64 1038626743
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1070626857
: string
| fid_b
: string
| children
< row
: int64 1118627028
: string
| fid_cols
: string
| orders
< row
: int64 1230627427
: string
| fid_state
: string
| kids
< row
: int64 1406628054
: string
| fid_trans_fn
: string
| items
< row
: int64 1454628225
: string
| fid_sb_fn
: string
| items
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
: int64 1118627028
: string
| CK_orders_total
: int64 1198627313
: string
| ([total]>=(0))
: bool false
: bool false
: bool false
< row
: int64 1230627427
: string
| CK_kids_d
: int64 1358627883
: string
| ([d]>(0))
: bool false
: bool true
: bool false
< row
: int64 1230627427
: string
| CK_kids_disabled
: int64 1374627940
: string
| ([b]<(100))
: bool true
: bool true
: bool false
< row
: int64 1230627427
: string
| CK_kids_nfr
: int64 1278627598
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 1230627427
: string
| CK_kids_untrusted
: int64 1390627997
: string
| ([a]>=(0))
: bool false
: bool true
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 1102626971
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 1182627256
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1294627655
: string
| FK_kids_d
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| d
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1310627712
: string
| FK_kids_disabled
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool false
: string
| b
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1326627769
: string
| FK_kids_nfr
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool true
: string
| c
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1342627826
: string
| FK_kids_untrusted
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| a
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
: int64 670625432
: string
| fid_a
: string
| parents
< row
: int64 702625546
: string
| fid_cols
: string
| customers
< row
: int64 766625774
: string
| fid_iv
: string
| orders
< row
: int64 798625888
: string
| fid_routines
: string
| items
< row
: int64 830626002
: string
| fid_sb_fn
: string
| lookup
< row
: int64 862626116
: string
| fid_state
: string
| parents
< row
: int64 894626230
: string
| fid_tmp
: string
| archive
< row
: int64 910626287
: string
| fid_tmp
: string
| events
< row
: int64 926626344
: string
| fid_tmp
: string
| facts
< row
: int64 942626401
: string
| fid_tmp
: string
| prices
< row
: int64 1006626629
: string
| fid_tmp
: string
| slots
< row
: int64 1038626743
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1070626857
: string
| fid_b
: string
| children
< row
: int64 1118627028
: string
| fid_cols
: string
| orders
< row
: int64 1230627427
: string
| fid_state
: string
| kids
< row
: int64 1406628054
: string
| fid_trans_fn
: string
| items
< row
: int64 1454628225
: string
| fid_sb_fn
: string
| items
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 670625432
: int64 0
< row
: int64 702625546
: int64 0
< row
: int64 766625774
: int64 0
< row
: int64 798625888
: int64 0
< row
: int64 830626002
: int64 0
< row
: int64 862626116
: int64 0
< row
: int64 894626230
: int64 0
< row
: int64 910626287
: int64 0
< row
: int64 926626344
: int64 0
< row
: int64 942626401
: int64 0
< row
: int64 1006626629
: int64 0
< row
: int64 1038626743
: int64 0
< row
: int64 1070626857
: int64 0
< row
: int64 1118627028
: int64 0
< row
: int64 1230627427
: int64 0
< row
: int64 1406628054
: int64 0
< row
: int64 1454628225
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
: int64 942626401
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
: int64 1006626629
: string
| s
: string
| e
: int64 0
: null
: null
: null
: null
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 670625432
: string
| fid_a
: string
| parents
< row
: int64 1070626857
: string
| fid_b
: string
| children
< row
: int64 702625546
: string
| fid_cols
: string
| customers
< row
: int64 1118627028
: string
| fid_cols
: string
| orders
< row
: int64 766625774
: string
| fid_iv
: string
| orders
< row
: int64 798625888
: string
| fid_routines
: string
| items
< row
: int64 1454628225
: string
| fid_sb_fn
: string
| items
< row
: int64 830626002
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1230627427
: string
| fid_state
: string
| kids
< row
: int64 862626116
: string
| fid_state
: string
| parents
< row
: int64 894626230
: string
| fid_tmp
: string
| archive
< row
: int64 910626287
: string
| fid_tmp
: string
| events
< row
: int64 926626344
: string
| fid_tmp
: string
| facts
< row
: int64 942626401
: string
| fid_tmp
: string
| prices
< row
: int64 1006626629
: string
| fid_tmp
: string
| slots
< row
: int64 1038626743
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1406628054
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
: string
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 1550628567
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1518628453
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices_all
: int64 1534628510
: string
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
| st.is_disabled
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
| CREATE SCHEMA [fid_cmt];
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'schema''s note', 'SCHEMA', 'fid_cmt';
< ok 2 -
> exec
| CREATE TABLE [fid_cmt].[parents] ([id] INT NOT NULL CONSTRAINT [PK_parents] PRIMARY KEY, [code] INT NULL CONSTRAINT [UQ_parents_code] UNIQUE);
< ok 0 -
> exec
| CREATE TABLE [fid_cmt].[kids] (
|     [id] INT NOT NULL,
|     [parent_id] INT NULL CONSTRAINT [FK_kids_parents] FOREIGN KEY REFERENCES [fid_cmt].[parents] ([id]),
|     [n] INT NULL CONSTRAINT [CK_kids_n] CHECK ([n] > 0)
| );
< ok 0 -
> exec
| CREATE INDEX [IX_kids_n] ON [fid_cmt].[kids] ([n]);
< ok 0 -
> exec
| CREATE TRIGGER [fid_cmt].[tr_kids_on] ON [fid_cmt].[kids] AFTER INSERT AS BEGIN SET NOCOUNT ON; END;
< ok 0 -
> exec
| CREATE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids] AFTER UPDATE AS BEGIN SET NOCOUNT ON; END;
< ok 0 -
> exec
| DISABLE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids];
< ok 0 -
> exec
| CREATE VIEW [fid_cmt].[v] WITH SCHEMABINDING AS SELECT [id], [code] FROM [fid_cmt].[parents];
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_v] ON [fid_cmt].[v] ([id]);
< ok 0 -
> exec
| CREATE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v] INSTEAD OF INSERT AS BEGIN SET NOCOUNT ON; END;
< ok 0 -
> exec
| DISABLE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v];
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'pk', 'SCHEMA', 'fid_cmt', 'TABLE', 'parents', 'CONSTRAINT', 'PK_parents';
| EXEC sp_addextendedproperty 'MS_Description', N'unique', 'SCHEMA', 'fid_cmt', 'TABLE', 'parents', 'CONSTRAINT', 'UQ_parents_code';
| EXEC sp_addextendedproperty 'MS_Description', N'fk', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'CONSTRAINT', 'FK_kids_parents';
| EXEC sp_addextendedproperty 'MS_Description', N'check', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'CONSTRAINT', 'CK_kids_n';
| EXEC sp_addextendedproperty 'MS_Description', N'index', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'INDEX', 'IX_kids_n';
| EXEC sp_addextendedproperty 'MS_Description', N'trigger', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'TRIGGER', 'tr_kids_off';
| EXEC sp_addextendedproperty 'MS_Description', N'view index', 'SCHEMA', 'fid_cmt', 'VIEW', 'v', 'INDEX', 'UX_v';
| EXEC sp_addextendedproperty 'MS_Description', N'view trigger', 'SCHEMA', 'fid_cmt', 'VIEW', 'v', 'TRIGGER', 'tr_v';
< ok 16 -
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
: null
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
| fid_cmt
: string
| schema's note
< row
: string
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_state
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
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 734625660
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 750625717
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 974626515
: string
| (sysutcdatetime())
: string
| DF_prices_from
< row
: int64 990626572
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
< row
: int64 1166627199
: string
| ((0))
: string
| DF_orders_total
< row
: int64 1262627541
: string
| (newsequentialid())
: string
| DF_kids_guid
< row
: int64 1438628168
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 1486628339
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
: int64 670625432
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
< row
: string
| fid_b
: string
| children
: int64 1070626857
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
< row
: string
| fid_b
: string
| children
: int64 1070626857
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
< row
: string
| fid_cmt
: string
| parents
: int64 1598628738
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
< row
: string
| fid_cmt
: string
| parents
: int64 1598628738
: int64 2
: string
| code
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
< row
: string
| fid_cmt
: string
| kids
: int64 1646628909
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
< row
: string
| fid_cmt
: string
| kids
: int64 1646628909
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
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cmt
: string
| kids
: int64 1646628909
: int64 3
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
< row
: string
| fid_cmt
: string
| v
: int64 1726629194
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
< row
: string
| fid_cmt
: string
| v
: int64 1726629194
: int64 2
: string
| code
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
< row
: string
| fid_cols
: string
| customers
: int64 702625546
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
< row
: string
| fid_cols
: string
| customers
: int64 702625546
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
< row
: string
| fid_cols
: string
| customers
: int64 702625546
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 702625546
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
: int64 734625660
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 702625546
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
: int64 750625717
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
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
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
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
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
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
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
: int64 5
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
: int64 1166627199
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| orders
: int64 766625774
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
< row
: string
| fid_iv
: string
| orders
: int64 766625774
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
< row
: string
| fid_iv
: string
| orders
: int64 766625774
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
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
< row
: string
| fid_routines
: string
| items
: int64 798625888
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
< row
: string
| fid_routines
: string
| items
: int64 798625888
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
< row
: string
| fid_routines
: string
| v_items
: int64 1518628453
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
< row
: string
| fid_routines
: string
| v_items
: int64 1518628453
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 1550628567
: int64 1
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
< row
: string
| fid_sb_fn
: string
| lookup
: int64 830626002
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1454628225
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1454628225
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
: int64 1486628339
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_state
: string
| parents
: int64 862626116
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 2
: string
| guid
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
: int64 1262627541
: null
: null
: bool false
: bool true
: bool false
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 3
: string
| a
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 4
: string
| b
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 5
: string
| c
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
< row
: string
| fid_state
: string
| kids
: int64 1230627427
: int64 6
: string
| d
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
< row
: string
| fid_tmp
: string
| archive
: int64 894626230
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
< row
: string
| fid_tmp
: string
| archive
: int64 894626230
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
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| events
: int64 910626287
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
< row
: string
| fid_tmp
: string
| events
: int64 910626287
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
< row
: string
| fid_tmp
: string
| events
: int64 910626287
: int64 3
: string
| code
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
< row
: string
| fid_tmp
: string
| facts
: int64 926626344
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
< row
: string
| fid_tmp
: string
| facts
: int64 926626344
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
< row
: string
| fid_tmp
: string
| prices
: int64 942626401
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
< row
: string
| fid_tmp
: string
| prices
: int64 942626401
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
< row
: string
| fid_tmp
: string
| prices
: int64 942626401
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
: int64 974626515
: null
: null
: bool false
: bool false
: bool true
< row
: string
| fid_tmp
: string
| prices
: int64 942626401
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
: int64 990626572
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| slots
: int64 1006626629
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
< row
: string
| fid_tmp
: string
| slots
: int64 1006626629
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
< row
: string
| fid_tmp
: string
| slots
: int64 1006626629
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 1534628510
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 1534628510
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1038626743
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1038626743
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1038626743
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1038626743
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
< row
: string
| fid_trans_fn
: string
| items
: int64 1406628054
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
< row
: string
| fid_trans_fn
: string
| items
: int64 1406628054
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
: int64 1438628168
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_cmt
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
| pk
< row
: string
| fid_cmt
: string
| parents
: string
| UQ_parents_code
: string
| code
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: string
| unique
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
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
| fid_state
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
: int64 1646628909
: int64 2
: string
| index
< row
: int64 1726629194
: int64 1
: string
| view index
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cmt
: string
| kids
: int64 1646628909
: int64 2
: string
| IX_kids_n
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
| fid_cmt
: string
| v
: int64 1726629194
: int64 1
: string
| UX_v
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
| fid_cols
: string
| orders
: int64 1118627028
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1118627028
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1118627028
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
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
: int64 1502628396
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
: int64 1502628396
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
: int64 926626344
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
: int64 926626344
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
: int64 942626401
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
: int64 1038626743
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
: int64 1038626743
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cmt
: string
| kids
: string
|
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
: string
| kids
: string
| IX_kids_n
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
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
| fid_cmt
: string
| parents
: string
| UQ_parents_code
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
: string
| v
: string
| UX_v
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
: string
| NONE
: string
| NONE
< row
: string
| fid_state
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
| fid_tmp
: string
| archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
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
: int64 1678629023
: string
| check
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 670625432
: string
| fid_a
: string
| parents
< row
: int64 702625546
: string
| fid_cols
: string
| customers
< row
: int64 766625774
: string
| fid_iv
: string
| orders
< row
: int64 798625888
: string
| fid_routines
: string
| items
< row
: int64 830626002
: string
| fid_sb_fn
: string
| lookup
< row
: int64 862626116
: string
| fid_state
: string
| parents
< row
: int64 894626230
: string
| fid_tmp
: string
| archive
< row
: int64 910626287
: string
| fid_tmp
: string
| events
< row
: int64 926626344
: string
| fid_tmp
: string
| facts
< row
: int64 942626401
: string
| fid_tmp
: string
| prices
< row
: int64 1006626629
: string
| fid_tmp
: string
| slots
< row
: int64 1038626743
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1070626857
: string
| fid_b
: string
| children
< row
: int64 1118627028
: string
| fid_cols
: string
| orders
< row
: int64 1230627427
: string
| fid_state
: string
| kids
< row
: int64 1406628054
: string
| fid_trans_fn
: string
| items
< row
: int64 1454628225
: string
| fid_sb_fn
: string
| items
< row
: int64 1598628738
: string
| fid_cmt
: string
| parents
< row
: int64 1646628909
: string
| fid_cmt
: string
| kids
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
: int64 1118627028
: string
| CK_orders_total
: int64 1198627313
: string
| ([total]>=(0))
: bool false
: bool false
: bool false
< row
: int64 1230627427
: string
| CK_kids_d
: int64 1358627883
: string
| ([d]>(0))
: bool false
: bool true
: bool false
< row
: int64 1230627427
: string
| CK_kids_disabled
: int64 1374627940
: string
| ([b]<(100))
: bool true
: bool true
: bool false
< row
: int64 1230627427
: string
| CK_kids_nfr
: int64 1278627598
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 1230627427
: string
| CK_kids_untrusted
: int64 1390627997
: string
| ([a]>=(0))
: bool false
: bool true
: bool false
< row
: int64 1646628909
: string
| CK_kids_n
: int64 1678629023
: string
| ([n]>(0))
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
: int64 1662628966
: string
| fk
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 1102626971
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cmt
: string
| kids
: int64 1662628966
: string
| FK_kids_parents
: string
| fid_cmt
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 1182627256
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1294627655
: string
| FK_kids_d
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| d
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1310627712
: string
| FK_kids_disabled
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool false
: string
| b
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1326627769
: string
| FK_kids_nfr
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool true
: string
| c
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1342627826
: string
| FK_kids_untrusted
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| a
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
: int64 670625432
: string
| fid_a
: string
| parents
< row
: int64 702625546
: string
| fid_cols
: string
| customers
< row
: int64 766625774
: string
| fid_iv
: string
| orders
< row
: int64 798625888
: string
| fid_routines
: string
| items
< row
: int64 830626002
: string
| fid_sb_fn
: string
| lookup
< row
: int64 862626116
: string
| fid_state
: string
| parents
< row
: int64 894626230
: string
| fid_tmp
: string
| archive
< row
: int64 910626287
: string
| fid_tmp
: string
| events
< row
: int64 926626344
: string
| fid_tmp
: string
| facts
< row
: int64 942626401
: string
| fid_tmp
: string
| prices
< row
: int64 1006626629
: string
| fid_tmp
: string
| slots
< row
: int64 1038626743
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1070626857
: string
| fid_b
: string
| children
< row
: int64 1118627028
: string
| fid_cols
: string
| orders
< row
: int64 1230627427
: string
| fid_state
: string
| kids
< row
: int64 1406628054
: string
| fid_trans_fn
: string
| items
< row
: int64 1454628225
: string
| fid_sb_fn
: string
| items
< row
: int64 1598628738
: string
| fid_cmt
: string
| parents
< row
: int64 1646628909
: string
| fid_cmt
: string
| kids
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
< row
: int64 1614628795
: string
| pk
< row
: int64 1630628852
: string
| unique
< row
: int64 1662628966
: string
| fk
< row
: int64 1678629023
: string
| check
< row
: int64 1710629137
: string
| trigger
< row
: int64 1742629251
: string
| view trigger
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 670625432
: int64 0
< row
: int64 702625546
: int64 0
< row
: int64 766625774
: int64 0
< row
: int64 798625888
: int64 0
< row
: int64 830626002
: int64 0
< row
: int64 862626116
: int64 0
< row
: int64 894626230
: int64 0
< row
: int64 910626287
: int64 0
< row
: int64 926626344
: int64 0
< row
: int64 942626401
: int64 0
< row
: int64 1006626629
: int64 0
< row
: int64 1038626743
: int64 0
< row
: int64 1070626857
: int64 0
< row
: int64 1118627028
: int64 0
< row
: int64 1230627427
: int64 0
< row
: int64 1406628054
: int64 0
< row
: int64 1454628225
: int64 0
< row
: int64 1598628738
: int64 0
< row
: int64 1646628909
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
: int64 942626401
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
: int64 1006626629
: string
| s
: string
| e
: int64 0
: null
: null
: null
: null
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 670625432
: string
| fid_a
: string
| parents
< row
: int64 1070626857
: string
| fid_b
: string
| children
< row
: int64 1646628909
: string
| fid_cmt
: string
| kids
< row
: int64 1598628738
: string
| fid_cmt
: string
| parents
< row
: int64 702625546
: string
| fid_cols
: string
| customers
< row
: int64 1118627028
: string
| fid_cols
: string
| orders
< row
: int64 766625774
: string
| fid_iv
: string
| orders
< row
: int64 798625888
: string
| fid_routines
: string
| items
< row
: int64 1454628225
: string
| fid_sb_fn
: string
| items
< row
: int64 830626002
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1230627427
: string
| fid_state
: string
| kids
< row
: int64 862626116
: string
| fid_state
: string
| parents
< row
: int64 894626230
: string
| fid_tmp
: string
| archive
< row
: int64 910626287
: string
| fid_tmp
: string
| events
< row
: int64 926626344
: string
| fid_tmp
: string
| facts
< row
: int64 942626401
: string
| fid_tmp
: string
| prices
< row
: int64 1006626629
: string
| fid_tmp
: string
| slots
< row
: int64 1038626743
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1406628054
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_cmt
: string
| v
: int64 1726629194
: string
| CREATE VIEW [fid_cmt].[v] WITH SCHEMABINDING AS SELECT [id], [code] FROM [fid_cmt].[parents];
: bool true
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 1502628396
: string
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 1550628567
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1518628453
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices_all
: int64 1534628510
: string
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
: int64 1710629137
: string
| trigger
< row
: int64 1742629251
: string
| view trigger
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
| st.is_disabled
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
< row
: int64 1710629137
: string
| tr_kids_off
: string
| UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids] AFTER UPDATE AS BEGIN SET NOCOUNT ON; END;
: string
| kids
: string
| fid_cmt
: string
| U 
: bool true
< row
: int64 1694629080
: string
| tr_kids_on
: string
| INSERT
: string
| AFTER
: string
| CREATE TRIGGER [fid_cmt].[tr_kids_on] ON [fid_cmt].[kids] AFTER INSERT AS BEGIN SET NOCOUNT ON; END;
: string
| kids
: string
| fid_cmt
: string
| U 
: bool false
< row
: int64 1742629251
: string
| tr_v
: string
| INSERT
: string
| INSTEAD OF
: string
| CREATE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v] INSTEAD OF INSERT AS BEGIN SET NOCOUNT ON; END;
: string
| v
: string
| fid_cmt
: string
| V 
: bool true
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
| ALTER TABLE [fid_tmp].[prices] SET (SYSTEM_VERSIONING = OFF);
| ALTER TABLE [fid_cmt].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_n];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_created_at];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_balance];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [DF_orders_total];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [CK_orders_total];
| ALTER TABLE [fid_sb_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [DF_kids_guid];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_d];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_disabled];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_nfr];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_untrusted];
| ALTER TABLE [fid_tmp].[prices] DROP CONSTRAINT IF EXISTS [DF_prices_from];
| ALTER TABLE [fid_tmp].[prices] DROP CONSTRAINT IF EXISTS [DF_prices_to];
| ALTER TABLE [fid_trans_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| DROP VIEW IF EXISTS [fid_cmt].[v];
| DROP VIEW IF EXISTS [fid_iv].[customer_totals];
| DROP VIEW IF EXISTS [fid_routines].[v_items];
| DROP VIEW IF EXISTS [fid_routines].[v_item_names];
| DROP PROCEDURE IF EXISTS [fid_routines].[get_items];
| DROP FUNCTION IF EXISTS [fid_routines].[item_name];
| DROP SEQUENCE IF EXISTS [fid_routines].[item_seq];
| DROP FUNCTION IF EXISTS [fid_sb_fn].[lookup_value];
| DROP VIEW IF EXISTS [fid_tmp].[prices_all];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[inner_value];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[outer_value];
| ALTER TABLE [fid_b].[children] DROP CONSTRAINT IF EXISTS [FK_children_parents];
| ALTER TABLE [fid_cmt].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_parents];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_d];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_disabled];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_nfr];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_untrusted];
| DROP TABLE IF EXISTS [fid_a].[parents];
| DROP TABLE IF EXISTS [fid_b].[children];
| DROP TABLE IF EXISTS [fid_cmt].[kids];
| DROP TABLE IF EXISTS [fid_cmt].[parents];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP TABLE IF EXISTS [fid_iv].[orders];
| DROP TABLE IF EXISTS [fid_routines].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[lookup];
| DROP TABLE IF EXISTS [fid_state].[kids];
| DROP TABLE IF EXISTS [fid_state].[parents];
| DROP TABLE IF EXISTS [fid_tmp].[archive];
| DROP TABLE IF EXISTS [fid_tmp].[events];
| DROP TABLE IF EXISTS [fid_tmp].[facts];
| DROP TABLE IF EXISTS [fid_tmp].[prices];
| DROP TABLE IF EXISTS [fid_tmp].[slots];
| DROP TABLE IF EXISTS [fid_tmp_hist].[prices];
| DROP TABLE IF EXISTS [fid_trans_fn].[items];
| DROP SCHEMA IF EXISTS [fid_a];
| DROP SCHEMA IF EXISTS [fid_b];
| DROP SCHEMA IF EXISTS [fid_cmt];
| DROP SCHEMA IF EXISTS [fid_cols];
| DROP SCHEMA IF EXISTS [fid_iv];
| DROP SCHEMA IF EXISTS [fid_routines];
| DROP SCHEMA IF EXISTS [fid_sb_fn];
| DROP SCHEMA IF EXISTS [fid_state];
| DROP SCHEMA IF EXISTS [fid_tmp];
| DROP SCHEMA IF EXISTS [fid_tmp_hist];
| DROP SCHEMA IF EXISTS [fid_trans_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cmt];
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'schema''s note', 'SCHEMA', 'fid_cmt';
< ok 2 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_iv];
< ok 0 -
> exec
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE SCHEMA [fid_sb_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_state];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp_hist];
< ok 0 -
> exec
| CREATE SCHEMA [fid_trans_fn];
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq]
|     AS bigint
|     START WITH -9223372036854775808
|     INCREMENT BY 1
|     MINVALUE -9223372036854775808
|     MAXVALUE 9223372036854775807;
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
| CREATE TABLE [fid_a].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cmt].[parents] (
|     [id] int NOT NULL,
|     [code] int,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_parents_code] UNIQUE NONCLUSTERED ([code] ASC)
| );
|
| EXEC sp_addextendedproperty 'MS_Description', N'pk', 'SCHEMA', 'fid_cmt', 'TABLE', 'parents', 'CONSTRAINT', 'PK_parents';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'unique', 'SCHEMA', 'fid_cmt', 'TABLE', 'parents', 'CONSTRAINT', 'UQ_parents_code';
< ok 2 -
> exec
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_iv].[orders] (
|     [id] int NOT NULL,
|     [customer_id] int NOT NULL,
|     [total] money NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_routines].[items] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[lookup] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_lookup] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_state].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_tmp].[archive] (
|     [id] int,
|     [note] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS
| ) WITH (DATA_COMPRESSION = PAGE);
|
| CREATE TABLE [fid_tmp].[events] (
|     [id] int NOT NULL,
|     [note] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS SPARSE,
|     [code] int SPARSE
| );
|
| CREATE TABLE [fid_tmp].[facts] (
|     [id] int,
|     [v] int
| );
|
| CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_tmp].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
|
| CREATE TABLE [fid_tmp].[prices] (
|     [id] int NOT NULL,
|     [amount] decimal(10, 2) NOT NULL,
|     [valid_from] datetime2(3) GENERATED ALWAYS AS ROW START HIDDEN CONSTRAINT [DF_prices_from] DEFAULT (sysutcdatetime()) NOT NULL,
|     [valid_to] datetime2(3) GENERATED ALWAYS AS ROW END CONSTRAINT [DF_prices_to] DEFAULT (CONVERT([datetime2](3),'9999-12-31 23:59:59.999')) NOT NULL,
|     CONSTRAINT [PK_prices] PRIMARY KEY CLUSTERED ([id] ASC) WITH (DATA_COMPRESSION = ROW),
|     PERIOD FOR SYSTEM_TIME ([valid_from], [valid_to])
| );
|
| CREATE NONCLUSTERED INDEX [IX_prices_amount] ON
| [fid_tmp].[prices] (
|     [amount] ASC
| ) WITH (DATA_COMPRESSION = PAGE);
|
| CREATE TABLE [fid_tmp].[slots] (
|     [id] int NOT NULL,
|     [s] datetime2(7) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
|     [e] datetime2(7) GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
|     CONSTRAINT [PK_slots] PRIMARY KEY CLUSTERED ([id] ASC),
|     PERIOD FOR SYSTEM_TIME ([s], [e])
| );
|
| CREATE TABLE [fid_tmp_hist].[prices] (
|     [id] int NOT NULL,
|     [amount] decimal(10, 2) NOT NULL,
|     [valid_from] datetime2(3) NOT NULL,
|     [valid_to] datetime2(3) NOT NULL
| );
|
| CREATE CLUSTERED INDEX [ix_prices] ON
| [fid_tmp_hist].[prices] (
|     [valid_to] ASC,
|     [valid_from] ASC
| ) WITH (DATA_COMPRESSION = PAGE);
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
| CREATE TABLE [fid_b].[children] (
|     [id] int NOT NULL,
|     [parent_id] int NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION
| );
|
| CREATE TABLE [fid_cmt].[kids] (
|     [id] int NOT NULL,
|     [parent_id] int,
|     [n] int,
|     CONSTRAINT [FK_kids_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_cmt].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION,
|     CONSTRAINT [CK_kids_n] CHECK ([n]>(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_kids_n] ON
| [fid_cmt].[kids] (
|     [n] ASC
| );
|
| EXEC sp_addextendedproperty 'MS_Description', N'index', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'INDEX', 'IX_kids_n';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'check', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'CONSTRAINT', 'CK_kids_n';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'fk', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'CONSTRAINT', 'FK_kids_parents';
< ok 2 -
> exec
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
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
| CREATE TABLE [fid_state].[kids] (
|     [id] int NOT NULL,
|     [guid] uniqueidentifier ROWGUIDCOL CONSTRAINT [DF_kids_guid] DEFAULT (newsequentialid()) NOT NULL,
|     [a] int,
|     [b] int,
|     [c] int,
|     [d] int,
|     CONSTRAINT [PK_kids] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [CK_kids_nfr] CHECK NOT FOR REPLICATION ([id]>(0))
| );
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_d] FOREIGN KEY ([d]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_disabled] FOREIGN KEY ([b]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [FK_kids_disabled];
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_nfr] FOREIGN KEY ([c]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION NOT FOR REPLICATION;
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [FK_kids_nfr];
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_untrusted] FOREIGN KEY ([a]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_d] CHECK ([d]>(0));
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_disabled] CHECK ([b]<(100));
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [CK_kids_disabled];
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_untrusted] CHECK ([a]>=(0));
|
| CREATE TABLE [fid_trans_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_sb_fn].[lookup_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
< ok 0 -
> exec
| ALTER TABLE [fid_tmp].[prices] SET (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_tmp_hist].[prices], HISTORY_RETENTION_PERIOD = 6 MONTH));
< ok 0 -
> exec
| CREATE VIEW [fid_cmt].[v]
| WITH SCHEMABINDING
| AS
| SELECT [id], [code] FROM [fid_cmt].[parents]
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_v] ON
| [fid_cmt].[v] (
|     [id] ASC
| );
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'view index', 'SCHEMA', 'fid_cmt', 'VIEW', 'v', 'INDEX', 'UX_v';
< ok 2 -
> exec
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_customer_totals] ON
| [fid_iv].[customer_totals] (
|     [customer_id] ASC
| );
|
| CREATE NONCLUSTERED INDEX [IX_customer_totals_count] ON
| [fid_iv].[customer_totals] (
|     [order_count] DESC
| ) INCLUDE ([total]);
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
< ok 0 -
> exec
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
< ok 0 -
> exec
| CREATE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids]
| AFTER UPDATE
| AS
| BEGIN SET NOCOUNT ON; END;
< ok 0 -
> exec
| DISABLE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids];
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'trigger', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'TRIGGER', 'tr_kids_off';
< ok 2 -
> exec
| CREATE TRIGGER [fid_cmt].[tr_kids_on] ON [fid_cmt].[kids]
| AFTER INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
< ok 0 -
> exec
| CREATE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v]
| INSTEAD OF INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
< ok 0 -
> exec
| DISABLE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v];
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'view trigger', 'SCHEMA', 'fid_cmt', 'VIEW', 'v', 'TRIGGER', 'tr_v';
< ok 2 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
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
: null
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
| fid_cmt
: string
| schema's note
< row
: string
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_state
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
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 11147085
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
< row
: int64 235147883
: string
| ((0))
: string
| DF_orders_total
< row
: int64 331148225
: string
| (newsequentialid())
: string
| DF_kids_guid
< row
: int64 507148852
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 555149023
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
< row
: int64 1902629821
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1918629878
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 2142630676
: string
| (sysutcdatetime())
: string
| DF_prices_from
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
< row
: string
| fid_a
: string
| parents
: int64 1790629422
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
< row
: string
| fid_b
: string
| children
: int64 91147370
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
< row
: string
| fid_b
: string
| children
: int64 91147370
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
< row
: string
| fid_cmt
: string
| kids
: int64 139147541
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
< row
: string
| fid_cmt
: string
| kids
: int64 139147541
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
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cmt
: string
| kids
: int64 139147541
: int64 3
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
< row
: string
| fid_cmt
: string
| v
: int64 571149080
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
< row
: string
| fid_cmt
: string
| v
: int64 571149080
: int64 2
: string
| code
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
< row
: string
| fid_cmt
: string
| parents
: int64 1822629536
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
< row
: string
| fid_cmt
: string
| parents
: int64 1822629536
: int64 2
: string
| code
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
< row
: string
| fid_cols
: string
| orders
: int64 187147712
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
< row
: string
| fid_cols
: string
| orders
: int64 187147712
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
< row
: string
| fid_cols
: string
| orders
: int64 187147712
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 187147712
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
< row
: string
| fid_cols
: string
| orders
: int64 187147712
: int64 5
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
: int64 235147883
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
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
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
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
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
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
: int64 1902629821
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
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
: int64 1918629878
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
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
< row
: string
| fid_iv
: string
| orders
: int64 1934629935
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
< row
: string
| fid_iv
: string
| orders
: int64 1934629935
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
< row
: string
| fid_iv
: string
| orders
: int64 1934629935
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
< row
: string
| fid_routines
: string
| v_items
: int64 603149194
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
< row
: string
| fid_routines
: string
| v_items
: int64 603149194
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 635149308
: int64 1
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
< row
: string
| fid_routines
: string
| items
: int64 1966630049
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
< row
: string
| fid_routines
: string
| items
: int64 1966630049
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
< row
: string
| fid_sb_fn
: string
| items
: int64 523148909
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
< row
: string
| fid_sb_fn
: string
| items
: int64 523148909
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
: int64 555149023
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_sb_fn
: string
| lookup
: int64 1998630163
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 2
: string
| guid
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
: int64 331148225
: null
: null
: bool false
: bool true
: bool false
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 3
: string
| a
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 4
: string
| b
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 5
: string
| c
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 6
: string
| d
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
< row
: string
| fid_state
: string
| parents
: int64 2030630277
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
< row
: string
| fid_tmp
: string
| slots
: int64 27147142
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
< row
: string
| fid_tmp
: string
| slots
: int64 27147142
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
< row
: string
| fid_tmp
: string
| slots
: int64 27147142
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 619149251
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 619149251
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
< row
: string
| fid_tmp
: string
| archive
: int64 2062630391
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
< row
: string
| fid_tmp
: string
| archive
: int64 2062630391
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
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| events
: int64 2078630448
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
< row
: string
| fid_tmp
: string
| events
: int64 2078630448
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
< row
: string
| fid_tmp
: string
| events
: int64 2078630448
: int64 3
: string
| code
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
< row
: string
| fid_tmp
: string
| facts
: int64 2094630505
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
< row
: string
| fid_tmp
: string
| facts
: int64 2094630505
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
< row
: string
| fid_tmp
: string
| prices
: int64 2110630562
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
< row
: string
| fid_tmp
: string
| prices
: int64 2110630562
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
< row
: string
| fid_tmp
: string
| prices
: int64 2110630562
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
: int64 2142630676
: null
: null
: bool false
: bool false
: bool true
< row
: string
| fid_tmp
: string
| prices
: int64 2110630562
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
: int64 11147085
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_tmp_hist
: string
| prices
: int64 59147256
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 59147256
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 59147256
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 59147256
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
< row
: string
| fid_trans_fn
: string
| items
: int64 475148738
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
< row
: string
| fid_trans_fn
: string
| items
: int64 475148738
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
: int64 507148852
: null
: null
: bool false
: bool false
: bool false
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_cmt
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
| pk
< row
: string
| fid_cmt
: string
| parents
: string
| UQ_parents_code
: string
| code
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: string
| unique
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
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
| fid_state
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
: int64 139147541
: int64 2
: string
| index
< row
: int64 571149080
: int64 1
: string
| view index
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cmt
: string
| kids
: int64 139147541
: int64 2
: string
| IX_kids_n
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
| fid_cmt
: string
| v
: int64 571149080
: int64 1
: string
| UX_v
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
| fid_cols
: string
| orders
: int64 187147712
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 187147712
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 187147712
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 187147712
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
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
: int64 587149137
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
: int64 587149137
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
: int64 2094630505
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
: int64 2094630505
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
: int64 2110630562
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
: int64 59147256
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
: int64 59147256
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cmt
: string
| kids
: string
|
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
: string
| kids
: string
| IX_kids_n
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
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
| fid_cmt
: string
| parents
: string
| UQ_parents_code
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
: string
| v
: string
| UX_v
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
: string
| NONE
: string
| NONE
< row
: string
| fid_state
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
| fid_tmp
: string
| archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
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
: int64 171147655
: string
| check
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 27147142
: string
| fid_tmp
: string
| slots
< row
: int64 59147256
: string
| fid_tmp_hist
: string
| prices
< row
: int64 91147370
: string
| fid_b
: string
| children
< row
: int64 139147541
: string
| fid_cmt
: string
| kids
< row
: int64 187147712
: string
| fid_cols
: string
| orders
< row
: int64 299148111
: string
| fid_state
: string
| kids
< row
: int64 475148738
: string
| fid_trans_fn
: string
| items
< row
: int64 523148909
: string
| fid_sb_fn
: string
| items
< row
: int64 1790629422
: string
| fid_a
: string
| parents
< row
: int64 1822629536
: string
| fid_cmt
: string
| parents
< row
: int64 1870629707
: string
| fid_cols
: string
| customers
< row
: int64 1934629935
: string
| fid_iv
: string
| orders
< row
: int64 1966630049
: string
| fid_routines
: string
| items
< row
: int64 1998630163
: string
| fid_sb_fn
: string
| lookup
< row
: int64 2030630277
: string
| fid_state
: string
| parents
< row
: int64 2062630391
: string
| fid_tmp
: string
| archive
< row
: int64 2078630448
: string
| fid_tmp
: string
| events
< row
: int64 2094630505
: string
| fid_tmp
: string
| facts
< row
: int64 2110630562
: string
| fid_tmp
: string
| prices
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
: int64 139147541
: string
| CK_kids_n
: int64 171147655
: string
| ([n]>(0))
: bool false
: bool false
: bool false
< row
: int64 187147712
: string
| CK_orders_total
: int64 267147997
: string
| ([total]>=(0))
: bool false
: bool false
: bool false
< row
: int64 299148111
: string
| CK_kids_d
: int64 427148567
: string
| ([d]>(0))
: bool false
: bool true
: bool false
< row
: int64 299148111
: string
| CK_kids_disabled
: int64 443148624
: string
| ([b]<(100))
: bool true
: bool true
: bool false
< row
: int64 299148111
: string
| CK_kids_nfr
: int64 347148282
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 299148111
: string
| CK_kids_untrusted
: int64 459148681
: string
| ([a]>=(0))
: bool false
: bool true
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
: int64 155147598
: string
| fk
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| fid_b
: string
| children
: int64 123147484
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cmt
: string
| kids
: int64 155147598
: string
| FK_kids_parents
: string
| fid_cmt
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 251147940
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 363148339
: string
| FK_kids_d
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| d
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 379148396
: string
| FK_kids_disabled
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool false
: string
| b
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 395148453
: string
| FK_kids_nfr
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool true
: string
| c
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 411148510
: string
| FK_kids_untrusted
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| a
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
: int64 27147142
: string
| fid_tmp
: string
| slots
< row
: int64 59147256
: string
| fid_tmp_hist
: string
| prices
< row
: int64 91147370
: string
| fid_b
: string
| children
< row
: int64 139147541
: string
| fid_cmt
: string
| kids
< row
: int64 187147712
: string
| fid_cols
: string
| orders
< row
: int64 299148111
: string
| fid_state
: string
| kids
< row
: int64 475148738
: string
| fid_trans_fn
: string
| items
< row
: int64 523148909
: string
| fid_sb_fn
: string
| items
< row
: int64 1790629422
: string
| fid_a
: string
| parents
< row
: int64 1822629536
: string
| fid_cmt
: string
| parents
< row
: int64 1870629707
: string
| fid_cols
: string
| customers
< row
: int64 1934629935
: string
| fid_iv
: string
| orders
< row
: int64 1966630049
: string
| fid_routines
: string
| items
< row
: int64 1998630163
: string
| fid_sb_fn
: string
| lookup
< row
: int64 2030630277
: string
| fid_state
: string
| parents
< row
: int64 2062630391
: string
| fid_tmp
: string
| archive
< row
: int64 2078630448
: string
| fid_tmp
: string
| events
< row
: int64 2094630505
: string
| fid_tmp
: string
| facts
< row
: int64 2110630562
: string
| fid_tmp
: string
| prices
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
< row
: int64 155147598
: string
| fk
< row
: int64 171147655
: string
| check
< row
: int64 651149365
: string
| trigger
< row
: int64 683149479
: string
| view trigger
< row
: int64 1838629593
: string
| pk
< row
: int64 1854629650
: string
| unique
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 27147142
: int64 0
< row
: int64 59147256
: int64 0
< row
: int64 91147370
: int64 0
< row
: int64 139147541
: int64 0
< row
: int64 187147712
: int64 0
< row
: int64 299148111
: int64 0
< row
: int64 475148738
: int64 0
< row
: int64 523148909
: int64 0
< row
: int64 1790629422
: int64 0
< row
: int64 1822629536
: int64 0
< row
: int64 1870629707
: int64 0
< row
: int64 1934629935
: int64 0
< row
: int64 1966630049
: int64 0
< row
: int64 1998630163
: int64 0
< row
: int64 2030630277
: int64 0
< row
: int64 2062630391
: int64 0
< row
: int64 2078630448
: int64 0
< row
: int64 2094630505
: int64 0
< row
: int64 2110630562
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
: int64 27147142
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
: int64 2110630562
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
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1790629422
: string
| fid_a
: string
| parents
< row
: int64 91147370
: string
| fid_b
: string
| children
< row
: int64 139147541
: string
| fid_cmt
: string
| kids
< row
: int64 1822629536
: string
| fid_cmt
: string
| parents
< row
: int64 1870629707
: string
| fid_cols
: string
| customers
< row
: int64 187147712
: string
| fid_cols
: string
| orders
< row
: int64 1934629935
: string
| fid_iv
: string
| orders
< row
: int64 1966630049
: string
| fid_routines
: string
| items
< row
: int64 523148909
: string
| fid_sb_fn
: string
| items
< row
: int64 1998630163
: string
| fid_sb_fn
: string
| lookup
< row
: int64 299148111
: string
| fid_state
: string
| kids
< row
: int64 2030630277
: string
| fid_state
: string
| parents
< row
: int64 2062630391
: string
| fid_tmp
: string
| archive
< row
: int64 2078630448
: string
| fid_tmp
: string
| events
< row
: int64 2094630505
: string
| fid_tmp
: string
| facts
< row
: int64 2110630562
: string
| fid_tmp
: string
| prices
< row
: int64 27147142
: string
| fid_tmp
: string
| slots
< row
: int64 59147256
: string
| fid_tmp_hist
: string
| prices
< row
: int64 475148738
: string
| fid_trans_fn
: string
| items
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn')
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
| 			v.with_check_option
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
< row
: string
| fid_cmt
: string
| v
: int64 571149080
: string
| CREATE VIEW [fid_cmt].[v]
| WITH SCHEMABINDING
| AS
| SELECT [id], [code] FROM [fid_cmt].[parents]
: bool true
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
: string
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 635149308
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 603149194
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices_all
: int64 619149251
: string
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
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
: int64 651149365
: string
| trigger
< row
: int64 683149479
: string
| view trigger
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
| st.is_disabled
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
< row
: int64 651149365
: string
| tr_kids_off
: string
| UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids]
| AFTER UPDATE
| AS
| BEGIN SET NOCOUNT ON; END;
: string
| kids
: string
| fid_cmt
: string
| U 
: bool true
< row
: int64 667149422
: string
| tr_kids_on
: string
| INSERT
: string
| AFTER
: string
| CREATE TRIGGER [fid_cmt].[tr_kids_on] ON [fid_cmt].[kids]
| AFTER INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
: string
| kids
: string
| fid_cmt
: string
| U 
: bool false
< row
: int64 683149479
: string
| tr_v
: string
| INSERT
: string
| INSTEAD OF
: string
| CREATE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v]
| INSTEAD OF INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
: string
| v
: string
| fid_cmt
: string
| V 
: bool true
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
| CREATE SCHEMA [fid_udt];
< ok 0 -
> exec
| CREATE TYPE [fid_udt].[phone] FROM VARCHAR(20) NOT NULL;
< ok 0 -
> exec
| CREATE TYPE [fid_udt].[amount] FROM DECIMAL(10, 2) NULL;
< ok 0 -
> exec
| CREATE TYPE [fid_udt].[note] FROM NVARCHAR(MAX);
< ok 0 -
> exec
| CREATE TYPE [fid_udt].[lines] AS TABLE (
|     [id] INT NOT NULL PRIMARY KEY,
|     [phone] [fid_udt].[phone],
|     [qty] DECIMAL(10, 2) DEFAULT (0) CHECK ([qty] >= 0),
|     [label] NVARCHAR(50) COLLATE Latin1_General_BIN NULL,
|     [seq] INT IDENTITY(1, 1),
|     [twice] AS ([id] * 2),
|     UNIQUE ([label], [qty]),
|     CHECK ([id] > 0),
|     INDEX [IX_lines_phone] NONCLUSTERED ([phone] DESC),
|     INDEX [UX_lines_seq] UNIQUE ([seq])
| );
< ok 0 -
> exec
| CREATE TABLE [fid_udt].[contacts] (
|     [id] INT NOT NULL CONSTRAINT [PK_contacts] PRIMARY KEY,
|     [phone] [fid_udt].[phone],
|     [fax] [fid_udt].[phone] NULL,
|     [credit] [fid_udt].[amount],
|     [note] fid_udt.note
| );
< ok 0 -
> exec
| CREATE PROCEDURE [fid_udt].[p_lines] @phone [fid_udt].[phone], @lines [fid_udt].[lines] READONLY AS SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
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
: null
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
| fid_cmt
: string
| schema's note
< row
: string
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_state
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
| fid_udt
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 11147085
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
< row
: int64 235147883
: string
| ((0))
: string
| DF_orders_total
< row
: int64 331148225
: string
| (newsequentialid())
: string
| DF_kids_guid
< row
: int64 507148852
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 555149023
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
< row
: int64 779149821
: string
| ((0))
: string
| DF__TT_lines_2B__qty__standin1
< row
: int64 1902629821
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1918629878
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 2142630676
: string
| (sysutcdatetime())
: string
| DF_prices_from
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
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
< row
: string
| fid_a
: string
| parents
: int64 1790629422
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
< row
: string
| fid_b
: string
| children
: int64 91147370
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
< row
: string
| fid_b
: string
| children
: int64 91147370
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
< row
: string
| fid_cmt
: string
| kids
: int64 139147541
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
< row
: string
| fid_cmt
: string
| kids
: int64 139147541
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
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cmt
: string
| kids
: int64 139147541
: int64 3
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
< row
: string
| fid_cmt
: string
| v
: int64 571149080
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
< row
: string
| fid_cmt
: string
| v
: int64 571149080
: int64 2
: string
| code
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
< row
: string
| fid_cmt
: string
| parents
: int64 1822629536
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
< row
: string
| fid_cmt
: string
| parents
: int64 1822629536
: int64 2
: string
| code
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
< row
: string
| fid_cols
: string
| orders
: int64 187147712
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
< row
: string
| fid_cols
: string
| orders
: int64 187147712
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
< row
: string
| fid_cols
: string
| orders
: int64 187147712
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 187147712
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
< row
: string
| fid_cols
: string
| orders
: int64 187147712
: int64 5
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
: int64 235147883
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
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
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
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
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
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
: int64 1902629821
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1870629707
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
: int64 1918629878
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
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
< row
: string
| fid_iv
: string
| orders
: int64 1934629935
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
< row
: string
| fid_iv
: string
| orders
: int64 1934629935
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
< row
: string
| fid_iv
: string
| orders
: int64 1934629935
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
< row
: string
| fid_routines
: string
| v_items
: int64 603149194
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
< row
: string
| fid_routines
: string
| v_items
: int64 603149194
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 635149308
: int64 1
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
< row
: string
| fid_routines
: string
| items
: int64 1966630049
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
< row
: string
| fid_routines
: string
| items
: int64 1966630049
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
< row
: string
| fid_sb_fn
: string
| items
: int64 523148909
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
< row
: string
| fid_sb_fn
: string
| items
: int64 523148909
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
: int64 555149023
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_sb_fn
: string
| lookup
: int64 1998630163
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 2
: string
| guid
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
: int64 331148225
: null
: null
: bool false
: bool true
: bool false
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 3
: string
| a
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 4
: string
| b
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 5
: string
| c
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
< row
: string
| fid_state
: string
| kids
: int64 299148111
: int64 6
: string
| d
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
< row
: string
| fid_state
: string
| parents
: int64 2030630277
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
< row
: string
| fid_tmp
: string
| slots
: int64 27147142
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
< row
: string
| fid_tmp
: string
| slots
: int64 27147142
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
< row
: string
| fid_tmp
: string
| slots
: int64 27147142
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 619149251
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 619149251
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
< row
: string
| fid_tmp
: string
| archive
: int64 2062630391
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
< row
: string
| fid_tmp
: string
| archive
: int64 2062630391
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
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| events
: int64 2078630448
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
< row
: string
| fid_tmp
: string
| events
: int64 2078630448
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
< row
: string
| fid_tmp
: string
| events
: int64 2078630448
: int64 3
: string
| code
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
< row
: string
| fid_tmp
: string
| facts
: int64 2094630505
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
< row
: string
| fid_tmp
: string
| facts
: int64 2094630505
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
< row
: string
| fid_tmp
: string
| prices
: int64 2110630562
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
< row
: string
| fid_tmp
: string
| prices
: int64 2110630562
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
< row
: string
| fid_tmp
: string
| prices
: int64 2110630562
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
: int64 2142630676
: null
: null
: bool false
: bool false
: bool true
< row
: string
| fid_tmp
: string
| prices
: int64 2110630562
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
: int64 11147085
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_tmp_hist
: string
| prices
: int64 59147256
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 59147256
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 59147256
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 59147256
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
< row
: string
| fid_trans_fn
: string
| items
: int64 475148738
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
< row
: string
| fid_trans_fn
: string
| items
: int64 475148738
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
: int64 507148852
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_udt
: string
| TT_lines_2B947552
: int64 731149650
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
< row
: string
| fid_udt
: string
| TT_lines_2B947552
: int64 731149650
: int64 2
: string
| phone
: string
| [fid_udt].[phone]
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
< row
: string
| fid_udt
: string
| TT_lines_2B947552
: int64 731149650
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
: int64 779149821
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_udt
: string
| TT_lines_2B947552
: int64 731149650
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
< row
: string
| fid_udt
: string
| TT_lines_2B947552
: int64 731149650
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
< row
: string
| fid_udt
: string
| TT_lines_2B947552
: int64 731149650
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
< row
: string
| fid_udt
: string
| contacts
: int64 827149992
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
< row
: string
| fid_udt
: string
| contacts
: int64 827149992
: int64 2
: string
| phone
: string
| [fid_udt].[phone]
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
< row
: string
| fid_udt
: string
| contacts
: int64 827149992
: int64 3
: string
| fax
: string
| [fid_udt].[phone]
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
< row
: string
| fid_udt
: string
| contacts
: int64 827149992
: int64 4
: string
| credit
: string
| [fid_udt].[amount]
: bool false
: null
: null
: int64 9
: int64 10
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
< row
: string
| fid_udt
: string
| contacts
: int64 827149992
: int64 5
: string
| note
: string
| [fid_udt].[note]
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
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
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
| fid_cmt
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
| pk
< row
: string
| fid_cmt
: string
| parents
: string
| UQ_parents_code
: string
| code
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: string
| unique
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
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
| fid_state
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
| fid_udt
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
| fid_udt
: string
| TT_lines_2B947552
: string
| PK__TT_lines__standin2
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
| fid_udt
: string
| TT_lines_2B947552
: string
| UQ__TT_lines__standin3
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
| fid_udt
: string
| TT_lines_2B947552
: string
| UQ__TT_lines__standin3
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
: int64 139147541
: int64 2
: string
| index
< row
: int64 571149080
: int64 1
: string
| view index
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cmt
: string
| kids
: int64 139147541
: int64 2
: string
| IX_kids_n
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
| fid_cmt
: string
| v
: int64 571149080
: int64 1
: string
| UX_v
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
| fid_cols
: string
| orders
: int64 187147712
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 187147712
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 187147712
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 187147712
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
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
: int64 587149137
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
: int64 587149137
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
: int64 2094630505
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
: int64 2094630505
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
: int64 2110630562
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
: int64 59147256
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
: int64 59147256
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
| fid_udt
: string
| TT_lines_2B947552
: int64 731149650
: int64 2
: string
| UX_lines_seq
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| seq
: int64 1
: bool false
: bool false
< row
: string
| fid_udt
: string
| TT_lines_2B947552
: int64 731149650
: int64 3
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cmt
: string
| kids
: string
|
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
: string
| kids
: string
| IX_kids_n
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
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
| fid_cmt
: string
| parents
: string
| UQ_parents_code
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
: string
| v
: string
| UX_v
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
: string
| NONE
: string
| NONE
< row
: string
| fid_state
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
| fid_tmp
: string
| archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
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
| fid_udt
: string
| contacts
: string
| PK_contacts
: string
| NONE
: string
| NONE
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
: int64 171147655
: string
| check
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 27147142
: string
| fid_tmp
: string
| slots
< row
: int64 59147256
: string
| fid_tmp_hist
: string
| prices
< row
: int64 91147370
: string
| fid_b
: string
| children
< row
: int64 139147541
: string
| fid_cmt
: string
| kids
< row
: int64 187147712
: string
| fid_cols
: string
| orders
< row
: int64 299148111
: string
| fid_state
: string
| kids
< row
: int64 475148738
: string
| fid_trans_fn
: string
| items
< row
: int64 523148909
: string
| fid_sb_fn
: string
| items
< row
: int64 731149650
: string
| fid_udt
: string
| TT_lines_2B947552
< row
: int64 827149992
: string
| fid_udt
: string
| contacts
< row
: int64 1790629422
: string
| fid_a
: string
| parents
< row
: int64 1822629536
: string
| fid_cmt
: string
| parents
< row
: int64 1870629707
: string
| fid_cols
: string
| customers
< row
: int64 1934629935
: string
| fid_iv
: string
| orders
< row
: int64 1966630049
: string
| fid_routines
: string
| items
< row
: int64 1998630163
: string
| fid_sb_fn
: string
| lookup
< row
: int64 2030630277
: string
| fid_state
: string
| parents
< row
: int64 2062630391
: string
| fid_tmp
: string
| archive
< row
: int64 2078630448
: string
| fid_tmp
: string
| events
< row
: int64 2094630505
: string
| fid_tmp
: string
| facts
< row
: int64 2110630562
: string
| fid_tmp
: string
| prices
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
: int64 139147541
: string
| CK_kids_n
: int64 171147655
: string
| ([n]>(0))
: bool false
: bool false
: bool false
< row
: int64 187147712
: string
| CK_orders_total
: int64 267147997
: string
| ([total]>=(0))
: bool false
: bool false
: bool false
< row
: int64 299148111
: string
| CK_kids_d
: int64 427148567
: string
| ([d]>(0))
: bool false
: bool true
: bool false
< row
: int64 299148111
: string
| CK_kids_disabled
: int64 443148624
: string
| ([b]<(100))
: bool true
: bool true
: bool false
< row
: int64 299148111
: string
| CK_kids_nfr
: int64 347148282
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 299148111
: string
| CK_kids_untrusted
: int64 459148681
: string
| ([a]>=(0))
: bool false
: bool true
: bool false
< row
: int64 731149650
: string
| CK__TT_lines_2B__qty__standin4
: int64 795149878
: string
| ([qty]>=(0))
: bool false
: bool false
: bool false
< row
: int64 731149650
: string
| CK__TT_lines_2B9__id__standin5
: int64 811149935
: string
| ([id]>(0))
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
: int64 155147598
: string
| fk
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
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
| fid_b
: string
| children
: int64 123147484
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cmt
: string
| kids
: int64 155147598
: string
| FK_kids_parents
: string
| fid_cmt
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 251147940
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 363148339
: string
| FK_kids_d
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| d
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 379148396
: string
| FK_kids_disabled
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool false
: string
| b
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 395148453
: string
| FK_kids_nfr
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool true
: string
| c
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 411148510
: string
| FK_kids_untrusted
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| a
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
: int64 27147142
: string
| fid_tmp
: string
| slots
< row
: int64 59147256
: string
| fid_tmp_hist
: string
| prices
< row
: int64 91147370
: string
| fid_b
: string
| children
< row
: int64 139147541
: string
| fid_cmt
: string
| kids
< row
: int64 187147712
: string
| fid_cols
: string
| orders
< row
: int64 299148111
: string
| fid_state
: string
| kids
< row
: int64 475148738
: string
| fid_trans_fn
: string
| items
< row
: int64 523148909
: string
| fid_sb_fn
: string
| items
< row
: int64 827149992
: string
| fid_udt
: string
| contacts
< row
: int64 1790629422
: string
| fid_a
: string
| parents
< row
: int64 1822629536
: string
| fid_cmt
: string
| parents
< row
: int64 1870629707
: string
| fid_cols
: string
| customers
< row
: int64 1934629935
: string
| fid_iv
: string
| orders
< row
: int64 1966630049
: string
| fid_routines
: string
| items
< row
: int64 1998630163
: string
| fid_sb_fn
: string
| lookup
< row
: int64 2030630277
: string
| fid_state
: string
| parents
< row
: int64 2062630391
: string
| fid_tmp
: string
| archive
< row
: int64 2078630448
: string
| fid_tmp
: string
| events
< row
: int64 2094630505
: string
| fid_tmp
: string
| facts
< row
: int64 2110630562
: string
| fid_tmp
: string
| prices
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
< row
: int64 155147598
: string
| fk
< row
: int64 171147655
: string
| check
< row
: int64 651149365
: string
| trigger
< row
: int64 683149479
: string
| view trigger
< row
: int64 1838629593
: string
| pk
< row
: int64 1854629650
: string
| unique
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 27147142
: int64 0
< row
: int64 59147256
: int64 0
< row
: int64 91147370
: int64 0
< row
: int64 139147541
: int64 0
< row
: int64 187147712
: int64 0
< row
: int64 299148111
: int64 0
< row
: int64 475148738
: int64 0
< row
: int64 523148909
: int64 0
< row
: int64 827149992
: int64 0
< row
: int64 1790629422
: int64 0
< row
: int64 1822629536
: int64 0
< row
: int64 1870629707
: int64 0
< row
: int64 1934629935
: int64 0
< row
: int64 1966630049
: int64 0
< row
: int64 1998630163
: int64 0
< row
: int64 2030630277
: int64 0
< row
: int64 2062630391
: int64 0
< row
: int64 2078630448
: int64 0
< row
: int64 2094630505
: int64 0
< row
: int64 2110630562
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
: int64 27147142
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
: int64 2110630562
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
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1790629422
: string
| fid_a
: string
| parents
< row
: int64 91147370
: string
| fid_b
: string
| children
< row
: int64 139147541
: string
| fid_cmt
: string
| kids
< row
: int64 1822629536
: string
| fid_cmt
: string
| parents
< row
: int64 1870629707
: string
| fid_cols
: string
| customers
< row
: int64 187147712
: string
| fid_cols
: string
| orders
< row
: int64 1934629935
: string
| fid_iv
: string
| orders
< row
: int64 1966630049
: string
| fid_routines
: string
| items
< row
: int64 523148909
: string
| fid_sb_fn
: string
| items
< row
: int64 1998630163
: string
| fid_sb_fn
: string
| lookup
< row
: int64 299148111
: string
| fid_state
: string
| kids
< row
: int64 2030630277
: string
| fid_state
: string
| parents
< row
: int64 2062630391
: string
| fid_tmp
: string
| archive
< row
: int64 2078630448
: string
| fid_tmp
: string
| events
< row
: int64 2094630505
: string
| fid_tmp
: string
| facts
< row
: int64 2110630562
: string
| fid_tmp
: string
| prices
< row
: int64 27147142
: string
| fid_tmp
: string
| slots
< row
: int64 59147256
: string
| fid_tmp_hist
: string
| prices
< row
: int64 475148738
: string
| fid_trans_fn
: string
| items
< row
: int64 827149992
: string
| fid_udt
: string
| contacts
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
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
| fid_udt
: string
| amount
: bool false
: string
| decimal
: int64 9
: int64 10
: int64 2
: bool true
: null
< row
: string
| fid_udt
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
| TT_lines_2B947552
< row
: string
| fid_udt
: string
| note
: bool false
: string
| nvarchar
: int64 -1
: int64 0
: int64 0
: bool true
: null
< row
: string
| fid_udt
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
| 			v.with_check_option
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
< row
: string
| fid_cmt
: string
| v
: int64 571149080
: string
| CREATE VIEW [fid_cmt].[v]
| WITH SCHEMABINDING
| AS
| SELECT [id], [code] FROM [fid_cmt].[parents]
: bool true
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 587149137
: string
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 635149308
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 603149194
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices_all
: int64 619149251
: string
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
< row
: string
| fid_udt
: string
| p_lines
: string
| CREATE PROCEDURE [fid_udt].[p_lines] @phone [fid_udt].[phone], @lines [fid_udt].[lines] READONLY AS SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
: null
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
: int64 651149365
: string
| trigger
< row
: int64 683149479
: string
| view trigger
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
| st.is_disabled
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
< row
: int64 651149365
: string
| tr_kids_off
: string
| UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids]
| AFTER UPDATE
| AS
| BEGIN SET NOCOUNT ON; END;
: string
| kids
: string
| fid_cmt
: string
| U 
: bool true
< row
: int64 667149422
: string
| tr_kids_on
: string
| INSERT
: string
| AFTER
: string
| CREATE TRIGGER [fid_cmt].[tr_kids_on] ON [fid_cmt].[kids]
| AFTER INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
: string
| kids
: string
| fid_cmt
: string
| U 
: bool false
< row
: int64 683149479
: string
| tr_v
: string
| INSERT
: string
| INSTEAD OF
: string
| CREATE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v]
| INSTEAD OF INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
: string
| v
: string
| fid_cmt
: string
| V 
: bool true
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
| ALTER TABLE [fid_tmp].[prices] SET (SYSTEM_VERSIONING = OFF);
| ALTER TABLE [fid_cmt].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_n];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_created_at];
| ALTER TABLE [fid_cols].[customers] DROP CONSTRAINT IF EXISTS [DF_customers_balance];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [DF_orders_total];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [CK_orders_total];
| ALTER TABLE [fid_sb_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [DF_kids_guid];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_d];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_disabled];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_nfr];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [CK_kids_untrusted];
| ALTER TABLE [fid_tmp].[prices] DROP CONSTRAINT IF EXISTS [DF_prices_from];
| ALTER TABLE [fid_tmp].[prices] DROP CONSTRAINT IF EXISTS [DF_prices_to];
| ALTER TABLE [fid_trans_fn].[items] DROP CONSTRAINT IF EXISTS [DF_items_v];
| DROP VIEW IF EXISTS [fid_cmt].[v];
| DROP VIEW IF EXISTS [fid_iv].[customer_totals];
| DROP VIEW IF EXISTS [fid_routines].[v_items];
| DROP VIEW IF EXISTS [fid_routines].[v_item_names];
| DROP PROCEDURE IF EXISTS [fid_routines].[get_items];
| DROP FUNCTION IF EXISTS [fid_routines].[item_name];
| DROP SEQUENCE IF EXISTS [fid_routines].[item_seq];
| DROP FUNCTION IF EXISTS [fid_sb_fn].[lookup_value];
| DROP VIEW IF EXISTS [fid_tmp].[prices_all];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[inner_value];
| DROP FUNCTION IF EXISTS [fid_trans_fn].[outer_value];
| DROP PROCEDURE IF EXISTS [fid_udt].[p_lines];
| ALTER TABLE [fid_b].[children] DROP CONSTRAINT IF EXISTS [FK_children_parents];
| ALTER TABLE [fid_cmt].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_parents];
| ALTER TABLE [fid_cols].[orders] DROP CONSTRAINT IF EXISTS [FK_orders_customers];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_d];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_disabled];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_nfr];
| ALTER TABLE [fid_state].[kids] DROP CONSTRAINT IF EXISTS [FK_kids_untrusted];
| DROP TABLE IF EXISTS [fid_a].[parents];
| DROP TABLE IF EXISTS [fid_b].[children];
| DROP TABLE IF EXISTS [fid_cmt].[kids];
| DROP TABLE IF EXISTS [fid_cmt].[parents];
| DROP TABLE IF EXISTS [fid_cols].[customers];
| DROP TABLE IF EXISTS [fid_cols].[orders];
| DROP TABLE IF EXISTS [fid_iv].[orders];
| DROP TABLE IF EXISTS [fid_routines].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[items];
| DROP TABLE IF EXISTS [fid_sb_fn].[lookup];
| DROP TABLE IF EXISTS [fid_state].[kids];
| DROP TABLE IF EXISTS [fid_state].[parents];
| DROP TABLE IF EXISTS [fid_tmp].[archive];
| DROP TABLE IF EXISTS [fid_tmp].[events];
| DROP TABLE IF EXISTS [fid_tmp].[facts];
| DROP TABLE IF EXISTS [fid_tmp].[prices];
| DROP TABLE IF EXISTS [fid_tmp].[slots];
| DROP TABLE IF EXISTS [fid_tmp_hist].[prices];
| DROP TABLE IF EXISTS [fid_trans_fn].[items];
| DROP TABLE IF EXISTS [fid_udt].[contacts];
| DROP TYPE IF EXISTS [fid_udt].[lines];
| DROP TYPE IF EXISTS [fid_udt].[amount];
| DROP TYPE IF EXISTS [fid_udt].[note];
| DROP TYPE IF EXISTS [fid_udt].[phone];
| DROP SCHEMA IF EXISTS [fid_a];
| DROP SCHEMA IF EXISTS [fid_b];
| DROP SCHEMA IF EXISTS [fid_cmt];
| DROP SCHEMA IF EXISTS [fid_cols];
| DROP SCHEMA IF EXISTS [fid_iv];
| DROP SCHEMA IF EXISTS [fid_routines];
| DROP SCHEMA IF EXISTS [fid_sb_fn];
| DROP SCHEMA IF EXISTS [fid_state];
| DROP SCHEMA IF EXISTS [fid_tmp];
| DROP SCHEMA IF EXISTS [fid_tmp_hist];
| DROP SCHEMA IF EXISTS [fid_trans_fn];
| DROP SCHEMA IF EXISTS [fid_udt];
< ok 0 -
> exec
| CREATE SCHEMA [fid_a];
< ok 0 -
> exec
| CREATE SCHEMA [fid_b];
< ok 0 -
> exec
| CREATE SCHEMA [fid_cmt];
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'schema''s note', 'SCHEMA', 'fid_cmt';
< ok 2 -
> exec
| CREATE SCHEMA [fid_cols];
< ok 0 -
> exec
| CREATE SCHEMA [fid_iv];
< ok 0 -
> exec
| CREATE SCHEMA [fid_routines];
< ok 0 -
> exec
| CREATE SCHEMA [fid_sb_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_state];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp];
< ok 0 -
> exec
| CREATE SCHEMA [fid_tmp_hist];
< ok 0 -
> exec
| CREATE SCHEMA [fid_trans_fn];
< ok 0 -
> exec
| CREATE SCHEMA [fid_udt];
< ok 0 -
> exec
| CREATE TYPE [fid_udt].[amount] FROM decimal(10, 2) NULL;
< ok 0 -
> exec
| CREATE TYPE [fid_udt].[note] FROM nvarchar(max) NULL;
< ok 0 -
> exec
| CREATE TYPE [fid_udt].[phone] FROM varchar(20) NOT NULL;
< ok 0 -
> exec
| CREATE TYPE [fid_udt].[lines] AS TABLE (
|     [id] int NOT NULL,
|     [phone] [fid_udt].[phone] NOT NULL,
|     [qty] decimal(10, 2) DEFAULT ((0)),
|     [label] nvarchar(50) COLLATE Latin1_General_BIN,
|     [seq] int IDENTITY(1,1) NOT NULL,
|     [twice] AS ([id]*(2)),
|     PRIMARY KEY CLUSTERED ([id] ASC),
|     UNIQUE NONCLUSTERED ([label] ASC, [qty] ASC),
|     CHECK ([id]>(0)),
|     CHECK ([qty]>=(0)),
|     INDEX [IX_lines_phone] NONCLUSTERED ([phone] DESC),
|     INDEX [UX_lines_seq] UNIQUE NONCLUSTERED ([seq] ASC)
| );
< ok 0 -
> exec
| CREATE SEQUENCE [fid_routines].[item_seq]
|     AS bigint
|     START WITH -9223372036854775808
|     INCREMENT BY 1
|     MINVALUE -9223372036854775808
|     MAXVALUE 9223372036854775807;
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
| CREATE TABLE [fid_a].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_cmt].[parents] (
|     [id] int NOT NULL,
|     [code] int,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_parents_code] UNIQUE NONCLUSTERED ([code] ASC)
| );
|
| EXEC sp_addextendedproperty 'MS_Description', N'pk', 'SCHEMA', 'fid_cmt', 'TABLE', 'parents', 'CONSTRAINT', 'PK_parents';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'unique', 'SCHEMA', 'fid_cmt', 'TABLE', 'parents', 'CONSTRAINT', 'UQ_parents_code';
< ok 2 -
> exec
| CREATE TABLE [fid_cols].[customers] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     [email] nvarchar(255) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [created_at] datetime2(3) CONSTRAINT [DF_customers_created_at] DEFAULT (sysutcdatetime()) NOT NULL,
|     [balance] decimal(12, 2) CONSTRAINT [DF_customers_balance] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_customers] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_iv].[orders] (
|     [id] int NOT NULL,
|     [customer_id] int NOT NULL,
|     [total] money NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_routines].[items] (
|     [id] int NOT NULL,
|     [name] nvarchar(100) COLLATE SQL_Latin1_General_CP1_CI_AS NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[lookup] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_lookup] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_state].[parents] (
|     [id] int NOT NULL,
|     CONSTRAINT [PK_parents] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_tmp].[archive] (
|     [id] int,
|     [note] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS
| ) WITH (DATA_COMPRESSION = PAGE);
|
| CREATE TABLE [fid_tmp].[events] (
|     [id] int NOT NULL,
|     [note] varchar(20) COLLATE SQL_Latin1_General_CP1_CI_AS SPARSE,
|     [code] int SPARSE
| );
|
| CREATE TABLE [fid_tmp].[facts] (
|     [id] int,
|     [v] int
| );
|
| CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_tmp].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
|
| CREATE TABLE [fid_tmp].[prices] (
|     [id] int NOT NULL,
|     [amount] decimal(10, 2) NOT NULL,
|     [valid_from] datetime2(3) GENERATED ALWAYS AS ROW START HIDDEN CONSTRAINT [DF_prices_from] DEFAULT (sysutcdatetime()) NOT NULL,
|     [valid_to] datetime2(3) GENERATED ALWAYS AS ROW END CONSTRAINT [DF_prices_to] DEFAULT (CONVERT([datetime2](3),'9999-12-31 23:59:59.999')) NOT NULL,
|     CONSTRAINT [PK_prices] PRIMARY KEY CLUSTERED ([id] ASC) WITH (DATA_COMPRESSION = ROW),
|     PERIOD FOR SYSTEM_TIME ([valid_from], [valid_to])
| );
|
| CREATE NONCLUSTERED INDEX [IX_prices_amount] ON
| [fid_tmp].[prices] (
|     [amount] ASC
| ) WITH (DATA_COMPRESSION = PAGE);
|
| CREATE TABLE [fid_tmp].[slots] (
|     [id] int NOT NULL,
|     [s] datetime2(7) GENERATED ALWAYS AS ROW START HIDDEN NOT NULL,
|     [e] datetime2(7) GENERATED ALWAYS AS ROW END HIDDEN NOT NULL,
|     CONSTRAINT [PK_slots] PRIMARY KEY CLUSTERED ([id] ASC),
|     PERIOD FOR SYSTEM_TIME ([s], [e])
| );
|
| CREATE TABLE [fid_tmp_hist].[prices] (
|     [id] int NOT NULL,
|     [amount] decimal(10, 2) NOT NULL,
|     [valid_from] datetime2(3) NOT NULL,
|     [valid_to] datetime2(3) NOT NULL
| );
|
| CREATE CLUSTERED INDEX [ix_prices] ON
| [fid_tmp_hist].[prices] (
|     [valid_to] ASC,
|     [valid_from] ASC
| ) WITH (DATA_COMPRESSION = PAGE);
|
| CREATE TABLE [fid_udt].[contacts] (
|     [id] int NOT NULL,
|     [phone] [fid_udt].[phone] NOT NULL,
|     [fax] [fid_udt].[phone] NULL,
|     [credit] [fid_udt].[amount] NULL,
|     [note] [fid_udt].[note] NULL,
|     CONSTRAINT [PK_contacts] PRIMARY KEY CLUSTERED ([id] ASC)
| );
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
| CREATE TABLE [fid_b].[children] (
|     [id] int NOT NULL,
|     [parent_id] int NOT NULL,
|     CONSTRAINT [PK_children] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION
| );
|
| CREATE TABLE [fid_cmt].[kids] (
|     [id] int NOT NULL,
|     [parent_id] int,
|     [n] int,
|     CONSTRAINT [FK_kids_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_cmt].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION,
|     CONSTRAINT [CK_kids_n] CHECK ([n]>(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_kids_n] ON
| [fid_cmt].[kids] (
|     [n] ASC
| );
|
| EXEC sp_addextendedproperty 'MS_Description', N'index', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'INDEX', 'IX_kids_n';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'check', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'CONSTRAINT', 'CK_kids_n';
< ok 2 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'fk', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'CONSTRAINT', 'FK_kids_parents';
< ok 2 -
> exec
| CREATE TABLE [fid_cols].[orders] (
|     [id] int IDENTITY(1,1) NOT NULL,
|     [customer_id] int NOT NULL,
|     [status] varchar(20) COLLATE Latin1_General_CS_AS NOT NULL,
|     [note] nvarchar(50) COLLATE SQL_Latin1_General_CP1_CI_AS,
|     [total] money CONSTRAINT [DF_orders_total] DEFAULT ((0)) NOT NULL,
|     CONSTRAINT [PK_orders] PRIMARY KEY NONCLUSTERED ([id] ASC),
|     CONSTRAINT [UQ_orders_customer_status] UNIQUE CLUSTERED ([customer_id] ASC, [status] ASC),
|     CONSTRAINT [FK_orders_customers] FOREIGN KEY ([customer_id]) REFERENCES [fid_cols].[customers] ([id]) ON DELETE CASCADE ON UPDATE NO ACTION,
|     CONSTRAINT [CK_orders_total] CHECK ([total]>=(0))
| );
|
| CREATE NONCLUSTERED INDEX [IX_orders_note] ON
| [fid_cols].[orders] (
|     [note] DESC,
|     [status] ASC
| );
|
| CREATE UNIQUE NONCLUSTERED INDEX [UX_orders_status_id] ON
| [fid_cols].[orders] (
|     [status] ASC,
|     [id] DESC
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
| CREATE TABLE [fid_state].[kids] (
|     [id] int NOT NULL,
|     [guid] uniqueidentifier ROWGUIDCOL CONSTRAINT [DF_kids_guid] DEFAULT (newsequentialid()) NOT NULL,
|     [a] int,
|     [b] int,
|     [c] int,
|     [d] int,
|     CONSTRAINT [PK_kids] PRIMARY KEY CLUSTERED ([id] ASC),
|     CONSTRAINT [CK_kids_nfr] CHECK NOT FOR REPLICATION ([id]>(0))
| );
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_d] FOREIGN KEY ([d]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_disabled] FOREIGN KEY ([b]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [FK_kids_disabled];
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_nfr] FOREIGN KEY ([c]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION NOT FOR REPLICATION;
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [FK_kids_nfr];
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [FK_kids_untrusted] FOREIGN KEY ([a]) REFERENCES [fid_state].[parents] ([id]) ON DELETE NO ACTION ON UPDATE NO ACTION;
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_d] CHECK ([d]>(0));
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_disabled] CHECK ([b]<(100));
| ALTER TABLE [fid_state].[kids] NOCHECK CONSTRAINT [CK_kids_disabled];
|
| ALTER TABLE [fid_state].[kids] WITH NOCHECK ADD CONSTRAINT [CK_kids_untrusted] CHECK ([a]>=(0));
|
| CREATE TABLE [fid_trans_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_trans_fn].[outer_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
|
| CREATE TABLE [fid_sb_fn].[items] (
|     [id] int NOT NULL,
|     [v] int CONSTRAINT [DF_items_v] DEFAULT ([fid_sb_fn].[lookup_value]()) NOT NULL,
|     CONSTRAINT [PK_items] PRIMARY KEY CLUSTERED ([id] ASC)
| );
< ok 0 -
> exec
| ALTER TABLE [fid_tmp].[prices] SET (SYSTEM_VERSIONING = ON (HISTORY_TABLE = [fid_tmp_hist].[prices], HISTORY_RETENTION_PERIOD = 6 MONTH));
< ok 0 -
> exec
| CREATE VIEW [fid_cmt].[v]
| WITH SCHEMABINDING
| AS
| SELECT [id], [code] FROM [fid_cmt].[parents]
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_v] ON
| [fid_cmt].[v] (
|     [id] ASC
| );
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'view index', 'SCHEMA', 'fid_cmt', 'VIEW', 'v', 'INDEX', 'UX_v';
< ok 2 -
> exec
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
< ok 0 -
> exec
| CREATE UNIQUE CLUSTERED INDEX [UX_customer_totals] ON
| [fid_iv].[customer_totals] (
|     [customer_id] ASC
| );
|
| CREATE NONCLUSTERED INDEX [IX_customer_totals_count] ON
| [fid_iv].[customer_totals] (
|     [order_count] DESC
| ) INCLUDE ([total]);
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
< ok 0 -
> exec
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
< ok 0 -
> exec
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
< ok 0 -
> exec
| CREATE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids]
| AFTER UPDATE
| AS
| BEGIN SET NOCOUNT ON; END;
< ok 0 -
> exec
| DISABLE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids];
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'trigger', 'SCHEMA', 'fid_cmt', 'TABLE', 'kids', 'TRIGGER', 'tr_kids_off';
< ok 2 -
> exec
| CREATE TRIGGER [fid_cmt].[tr_kids_on] ON [fid_cmt].[kids]
| AFTER INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
< ok 0 -
> exec
| CREATE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v]
| INSTEAD OF INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
< ok 0 -
> exec
| DISABLE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v];
< ok 0 -
> exec
| EXEC sp_addextendedproperty 'MS_Description', N'view trigger', 'SCHEMA', 'fid_cmt', 'VIEW', 'v', 'TRIGGER', 'tr_v';
< ok 2 -
> exec
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
< ok 0 -
> exec
| CREATE PROCEDURE [fid_udt].[p_lines] @phone [fid_udt].[phone], @lines [fid_udt].[lines] READONLY AS SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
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
: null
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
| fid_cmt
: string
| schema's note
< row
: string
| fid_cols
: null
< row
: string
| fid_iv
: null
< row
: string
| fid_routines
: null
< row
: string
| fid_sb_fn
: null
< row
: string
| fid_state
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
| fid_udt
: null
> query
| SELECT
| 		CASE WHEN OBJECT_ID('sys.periods') IS NULL THEN 0 ELSE 1 END,
| 		CASE WHEN COL_LENGTH('sys.tables', 'history_retention_period') IS NULL THEN 0 ELSE 1 END
< result
< column "" "INT"
< column "" "INT"
< row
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
: int64 923150334
: string
| ((0))
: string
| DF__TT_lines_34__qty__standin6
< row
: int64 1115151018
: string
| (sysutcdatetime())
: string
| DF_customers_created_at
< row
: int64 1131151075
: string
| ((0))
: string
| DF_customers_balance
< row
: int64 1355151873
: string
| (sysutcdatetime())
: string
| DF_prices_from
< row
: int64 1371151930
: string
| (CONVERT([datetime2](3),'9999-12-31 23:59:59.999'))
: string
| DF_prices_to
< row
: int64 1627152842
: string
| ((0))
: string
| DF_orders_total
< row
: int64 1723153184
: string
| (newsequentialid())
: string
| DF_kids_guid
< row
: int64 1899153811
: string
| ([fid_trans_fn].[outer_value]())
: string
| DF_items_v
< row
: int64 1947153982
: string
| ([fid_sb_fn].[lookup_value]())
: string
| DF_items_v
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
| 		c.is_hidden AS is_hidden
| 	FROM sys.columns c
| 		LEFT JOIN sys.computed_columns cc ON cc.object_id = c.object_id AND cc.column_id = c.column_id
| 		LEFT JOIN sys.types t ON c.user_type_id = t.user_type_id
| 		LEFT JOIN sys.objects o ON o.object_id = c.object_id
| 		LEFT JOIN sys.table_types tt ON tt.type_table_object_id = c.object_id
| 		LEFT JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 		LEFT JOIN sys.identity_columns id ON c.object_id = id.object_id AND c.column_id = id.column_id
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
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
< row
: string
| fid_a
: string
| parents
: int64 1003150619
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
< row
: string
| fid_b
: string
| children
: int64 1483152329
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
< row
: string
| fid_b
: string
| children
: int64 1483152329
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
< row
: string
| fid_cmt
: string
| parents
: int64 1035150733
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
< row
: string
| fid_cmt
: string
| parents
: int64 1035150733
: int64 2
: string
| code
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
< row
: string
| fid_cmt
: string
| kids
: int64 1531152500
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
< row
: string
| fid_cmt
: string
| kids
: int64 1531152500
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
: bool true
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cmt
: string
| kids
: int64 1531152500
: int64 3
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
< row
: string
| fid_cmt
: string
| v
: int64 1963154039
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
< row
: string
| fid_cmt
: string
| v
: int64 1963154039
: int64 2
: string
| code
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
< row
: string
| fid_cols
: string
| customers
: int64 1083150904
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
< row
: string
| fid_cols
: string
| customers
: int64 1083150904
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
< row
: string
| fid_cols
: string
| customers
: int64 1083150904
: int64 3
: string
| email
: string
| nvarchar
: bool false
: null
: null
: int64 510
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
< row
: string
| fid_cols
: string
| customers
: int64 1083150904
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
: int64 1115151018
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 1083150904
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
: int64 1131151075
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1579152671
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
< row
: string
| fid_cols
: string
| orders
: int64 1579152671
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
< row
: string
| fid_cols
: string
| orders
: int64 1579152671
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
| Latin1_General_CS_AS
: bool false
: bool false
: int64 0
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1579152671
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
< row
: string
| fid_cols
: string
| orders
: int64 1579152671
: int64 5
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
: int64 1627152842
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_iv
: string
| orders
: int64 1147151132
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
< row
: string
| fid_iv
: string
| orders
: int64 1147151132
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
< row
: string
| fid_iv
: string
| orders
: int64 1147151132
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1979154096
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1979154096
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
< row
: string
| fid_iv
: string
| customer_totals
: int64 1979154096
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
< row
: string
| fid_routines
: string
| items
: int64 1179151246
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
< row
: string
| fid_routines
: string
| items
: int64 1179151246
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
< row
: string
| fid_routines
: string
| v_items
: int64 1995154153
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
< row
: string
| fid_routines
: string
| v_items
: int64 1995154153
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
< row
: string
| fid_routines
: string
| v_item_names
: int64 2027154267
: int64 1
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
< row
: string
| fid_sb_fn
: string
| lookup
: int64 1211151360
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1915153868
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
< row
: string
| fid_sb_fn
: string
| items
: int64 1915153868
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
: int64 1947153982
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_state
: string
| parents
: int64 1243151474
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
< row
: string
| fid_state
: string
| kids
: int64 1691153070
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
< row
: string
| fid_state
: string
| kids
: int64 1691153070
: int64 2
: string
| guid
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
: int64 1723153184
: null
: null
: bool false
: bool true
: bool false
< row
: string
| fid_state
: string
| kids
: int64 1691153070
: int64 3
: string
| a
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
< row
: string
| fid_state
: string
| kids
: int64 1691153070
: int64 4
: string
| b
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
< row
: string
| fid_state
: string
| kids
: int64 1691153070
: int64 5
: string
| c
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
< row
: string
| fid_state
: string
| kids
: int64 1691153070
: int64 6
: string
| d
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
< row
: string
| fid_tmp
: string
| archive
: int64 1275151588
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
< row
: string
| fid_tmp
: string
| archive
: int64 1275151588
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
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| events
: int64 1291151645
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
< row
: string
| fid_tmp
: string
| events
: int64 1291151645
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
< row
: string
| fid_tmp
: string
| events
: int64 1291151645
: int64 3
: string
| code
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
< row
: string
| fid_tmp
: string
| facts
: int64 1307151702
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
< row
: string
| fid_tmp
: string
| facts
: int64 1307151702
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
< row
: string
| fid_tmp
: string
| prices
: int64 1323151759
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
< row
: string
| fid_tmp
: string
| prices
: int64 1323151759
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
< row
: string
| fid_tmp
: string
| prices
: int64 1323151759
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
: int64 1355151873
: null
: null
: bool false
: bool false
: bool true
< row
: string
| fid_tmp
: string
| prices
: int64 1323151759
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
: int64 1371151930
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| slots
: int64 1387151987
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
< row
: string
| fid_tmp
: string
| slots
: int64 1387151987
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
< row
: string
| fid_tmp
: string
| slots
: int64 1387151987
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 2011154210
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
< row
: string
| fid_tmp
: string
| prices_all
: int64 2011154210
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1419152101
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1419152101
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1419152101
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
< row
: string
| fid_tmp_hist
: string
| prices
: int64 1419152101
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
< row
: string
| fid_trans_fn
: string
| items
: int64 1867153697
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
< row
: string
| fid_trans_fn
: string
| items
: int64 1867153697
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
: int64 1899153811
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_udt
: string
| TT_lines_3429BB53
: int64 875150163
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
< row
: string
| fid_udt
: string
| TT_lines_3429BB53
: int64 875150163
: int64 2
: string
| phone
: string
| [fid_udt].[phone]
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
< row
: string
| fid_udt
: string
| TT_lines_3429BB53
: int64 875150163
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
: int64 923150334
: null
: null
: bool false
: bool false
: bool false
< row
: string
| fid_udt
: string
| TT_lines_3429BB53
: int64 875150163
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
< row
: string
| fid_udt
: string
| TT_lines_3429BB53
: int64 875150163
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
< row
: string
| fid_udt
: string
| TT_lines_3429BB53
: int64 875150163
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
< row
: string
| fid_udt
: string
| contacts
: int64 1435152158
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
< row
: string
| fid_udt
: string
| contacts
: int64 1435152158
: int64 2
: string
| phone
: string
| [fid_udt].[phone]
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
< row
: string
| fid_udt
: string
| contacts
: int64 1435152158
: int64 3
: string
| fax
: string
| [fid_udt].[phone]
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
< row
: string
| fid_udt
: string
| contacts
: int64 1435152158
: int64 4
: string
| credit
: string
| [fid_udt].[amount]
: bool false
: null
: null
: int64 9
: int64 10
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
< row
: string
| fid_udt
: string
| contacts
: int64 1435152158
: int64 5
: string
| note
: string
| [fid_udt].[note]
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
> query
|
| 	SELECT
| 		s.name AS schema_name,
| 	    o.name AS table_name,
| 	    i.name,
| 	    c.name AS column_name,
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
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
| fid_cmt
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
| pk
< row
: string
| fid_cmt
: string
| parents
: string
| UQ_parents_code
: string
| code
: bool false
: bool false
: bool true
: string
| NONCLUSTERED
: string
| unique
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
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
| fid_cols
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
| NONCLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| customer_id
: bool false
: bool false
: bool true
: string
| CLUSTERED
: null
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| status
: bool false
: bool false
: bool true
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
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
| fid_state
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
| fid_udt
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
| fid_udt
: string
| TT_lines_3429BB53
: string
| PK__TT_lines__standin7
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
| fid_udt
: string
| TT_lines_3429BB53
: string
| UQ__TT_lines__standin8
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
| fid_udt
: string
| TT_lines_3429BB53
: string
| UQ__TT_lines__standin8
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
: int64 1531152500
: int64 2
: string
| index
< row
: int64 1963154039
: int64 1
: string
| view index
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
| 		xi.secondary_type_desc,
| 		pi.name AS using_index_name,
| 		col.name AS column_name,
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
| 	INNER JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
| 	INNER JOIN sys.all_columns col ON ic.column_id = col.column_id AND ic.object_id = col.object_id
| 	WHERE i.index_id > 0 AND i.is_primary_key = 0 AND i.is_unique_constraint = 0
| 		AND s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt') AND o.type IN ('U', 'S', 'V', 'TT')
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
| fid_cmt
: string
| kids
: int64 1531152500
: int64 2
: string
| IX_kids_n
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
| fid_cmt
: string
| v
: int64 1963154039
: int64 1
: string
| UX_v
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
| fid_cols
: string
| orders
: int64 1579152671
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| note
: int64 1
: bool false
: bool true
< row
: string
| fid_cols
: string
| orders
: int64 1579152671
: int64 3
: string
| IX_orders_note
: string
| NONCLUSTERED
: bool false
: null
: null
: null
: string
| status
: int64 2
: bool false
: bool false
< row
: string
| fid_cols
: string
| orders
: int64 1579152671
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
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
| fid_cols
: string
| orders
: int64 1579152671
: int64 4
: string
| UX_orders_status_id
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| id
: int64 2
: bool false
: bool true
< row
: string
| fid_iv
: string
| customer_totals
: int64 1979154096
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
: int64 1979154096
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
: int64 1979154096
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
: int64 1307151702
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
: int64 1307151702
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
: int64 1323151759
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
: int64 1419152101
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
: int64 1419152101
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
| fid_udt
: string
| TT_lines_3429BB53
: int64 875150163
: int64 2
: string
| UX_lines_seq
: string
| NONCLUSTERED
: bool true
: null
: null
: null
: string
| seq
: int64 1
: bool false
: bool false
< row
: string
| fid_udt
: string
| TT_lines_3429BB53
: int64 875150163
: int64 3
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
| 	WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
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
| fid_cmt
: string
| kids
: string
|
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
: string
| kids
: string
| IX_kids_n
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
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
| fid_cmt
: string
| parents
: string
| UQ_parents_code
: string
| NONE
: string
| NONE
< row
: string
| fid_cmt
: string
| v
: string
| UX_v
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| customers
: string
| PK_customers
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UQ_orders_customer_status
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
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
| fid_cols
: string
| orders
: string
| IX_orders_note
: string
| NONE
: string
| NONE
< row
: string
| fid_cols
: string
| orders
: string
| UX_orders_status_id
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
| fid_routines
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
| fid_state
: string
| kids
: string
| PK_kids
: string
| NONE
: string
| NONE
< row
: string
| fid_state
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
| fid_tmp
: string
| archive
: string
|
: string
| PAGE
: string
| PAGE
< row
: string
| fid_tmp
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
| fid_udt
: string
| contacts
: string
| PK_contacts
: string
| NONE
: string
| NONE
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
: int64 1563152614
: string
| check
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 875150163
: string
| fid_udt
: string
| TT_lines_3429BB53
< row
: int64 1003150619
: string
| fid_a
: string
| parents
< row
: int64 1035150733
: string
| fid_cmt
: string
| parents
< row
: int64 1083150904
: string
| fid_cols
: string
| customers
< row
: int64 1147151132
: string
| fid_iv
: string
| orders
< row
: int64 1179151246
: string
| fid_routines
: string
| items
< row
: int64 1211151360
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1243151474
: string
| fid_state
: string
| parents
< row
: int64 1275151588
: string
| fid_tmp
: string
| archive
< row
: int64 1291151645
: string
| fid_tmp
: string
| events
< row
: int64 1307151702
: string
| fid_tmp
: string
| facts
< row
: int64 1323151759
: string
| fid_tmp
: string
| prices
< row
: int64 1387151987
: string
| fid_tmp
: string
| slots
< row
: int64 1419152101
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1435152158
: string
| fid_udt
: string
| contacts
< row
: int64 1483152329
: string
| fid_b
: string
| children
< row
: int64 1531152500
: string
| fid_cmt
: string
| kids
< row
: int64 1579152671
: string
| fid_cols
: string
| orders
< row
: int64 1691153070
: string
| fid_state
: string
| kids
< row
: int64 1867153697
: string
| fid_trans_fn
: string
| items
< row
: int64 1915153868
: string
| fid_sb_fn
: string
| items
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
: int64 875150163
: string
| CK__TT_lines_34__qty__standin9
: int64 955150448
: string
| ([qty]>=(0))
: bool false
: bool false
: bool false
< row
: int64 875150163
: string
| CK__TT_lines_342__id__standin10
: int64 939150391
: string
| ([id]>(0))
: bool false
: bool false
: bool false
< row
: int64 1531152500
: string
| CK_kids_n
: int64 1563152614
: string
| ([n]>(0))
: bool false
: bool false
: bool false
< row
: int64 1579152671
: string
| CK_orders_total
: int64 1659152956
: string
| ([total]>=(0))
: bool false
: bool false
: bool false
< row
: int64 1691153070
: string
| CK_kids_d
: int64 1819153526
: string
| ([d]>(0))
: bool false
: bool true
: bool false
< row
: int64 1691153070
: string
| CK_kids_disabled
: int64 1835153583
: string
| ([b]<(100))
: bool true
: bool true
: bool false
< row
: int64 1691153070
: string
| CK_kids_nfr
: int64 1739153241
: string
| ([id]>(0))
: bool false
: bool true
: bool true
< row
: int64 1691153070
: string
| CK_kids_untrusted
: int64 1851153640
: string
| ([a]>=(0))
: bool false
: bool true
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
: int64 1547152557
: string
| fk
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
| 	WHERE s.name in (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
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
| fid_b
: string
| children
: int64 1515152443
: string
| FK_children_parents
: string
| fid_a
: string
| parents
: int64 0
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
| fid_cmt
: string
| kids
: int64 1547152557
: string
| FK_kids_parents
: string
| fid_cmt
: string
| parents
: int64 0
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
| fid_cols
: string
| orders
: int64 1643152899
: string
| FK_orders_customers
: string
| fid_cols
: string
| customers
: int64 1
: int64 0
: bool false
: bool false
: bool false
: string
| customer_id
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1755153298
: string
| FK_kids_d
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| d
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1771153355
: string
| FK_kids_disabled
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool false
: string
| b
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1787153412
: string
| FK_kids_nfr
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool true
: bool true
: bool true
: string
| c
: string
| id
< row
: string
| fid_state
: string
| kids
: int64 1803153469
: string
| FK_kids_untrusted
: string
| fid_state
: string
| parents
: int64 0
: int64 0
: bool false
: bool true
: bool false
: string
| a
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
: int64 1003150619
: string
| fid_a
: string
| parents
< row
: int64 1035150733
: string
| fid_cmt
: string
| parents
< row
: int64 1083150904
: string
| fid_cols
: string
| customers
< row
: int64 1147151132
: string
| fid_iv
: string
| orders
< row
: int64 1179151246
: string
| fid_routines
: string
| items
< row
: int64 1211151360
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1243151474
: string
| fid_state
: string
| parents
< row
: int64 1275151588
: string
| fid_tmp
: string
| archive
< row
: int64 1291151645
: string
| fid_tmp
: string
| events
< row
: int64 1307151702
: string
| fid_tmp
: string
| facts
< row
: int64 1323151759
: string
| fid_tmp
: string
| prices
< row
: int64 1387151987
: string
| fid_tmp
: string
| slots
< row
: int64 1419152101
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1435152158
: string
| fid_udt
: string
| contacts
< row
: int64 1483152329
: string
| fid_b
: string
| children
< row
: int64 1531152500
: string
| fid_cmt
: string
| kids
< row
: int64 1579152671
: string
| fid_cols
: string
| orders
< row
: int64 1691153070
: string
| fid_state
: string
| kids
< row
: int64 1867153697
: string
| fid_trans_fn
: string
| items
< row
: int64 1915153868
: string
| fid_sb_fn
: string
| items
> query
|
| 		SELECT major_id, value
| 		FROM sys.extended_properties
| 		WHERE name = 'MS_Description' AND minor_id = 0 AND class = 1
< result
< column "major_id" "INT"
< column "value" "SQL_VARIANT"
< row
: int64 1051150790
: string
| pk
< row
: int64 1067150847
: string
| unique
< row
: int64 1547152557
: string
| fk
< row
: int64 1563152614
: string
| check
< row
: int64 2043154324
: string
| trigger
< row
: int64 2075154438
: string
| view trigger
> query
|
| 		SELECT ps.object_id, SUM(ps.row_count) AS total_rows
| 		FROM sys.dm_db_partition_stats ps
| 		INNER JOIN sys.tables t ON t.object_id = ps.object_id
| 		INNER JOIN sys.schemas s ON s.schema_id = t.schema_id
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 1003150619
: int64 0
< row
: int64 1035150733
: int64 0
< row
: int64 1083150904
: int64 0
< row
: int64 1147151132
: int64 0
< row
: int64 1179151246
: int64 0
< row
: int64 1211151360
: int64 0
< row
: int64 1243151474
: int64 0
< row
: int64 1275151588
: int64 0
< row
: int64 1291151645
: int64 0
< row
: int64 1307151702
: int64 0
< row
: int64 1323151759
: int64 0
< row
: int64 1387151987
: int64 0
< row
: int64 1419152101
: int64 0
< row
: int64 1435152158
: int64 0
< row
: int64 1483152329
: int64 0
< row
: int64 1531152500
: int64 0
< row
: int64 1579152671
: int64 0
< row
: int64 1691153070
: int64 0
< row
: int64 1867153697
: int64 0
< row
: int64 1915153868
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
: int64 1323151759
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
: int64 1387151987
: string
| s
: string
| e
: int64 0
: null
: null
: null
: null
> query
|
| 		SELECT
| 			t.object_id,
| 			SCHEMA_NAME(t.schema_id),
| 			t.name
| 		FROM sys.tables t
| 		ORDER BY SCHEMA_NAME(t.schema_id), t.name ASC
< result
< column "object_id" "INT"
< column "" "NVARCHAR"
< column "name" "NVARCHAR"
< row
: int64 1003150619
: string
| fid_a
: string
| parents
< row
: int64 1483152329
: string
| fid_b
: string
| children
< row
: int64 1531152500
: string
| fid_cmt
: string
| kids
< row
: int64 1035150733
: string
| fid_cmt
: string
| parents
< row
: int64 1083150904
: string
| fid_cols
: string
| customers
< row
: int64 1579152671
: string
| fid_cols
: string
| orders
< row
: int64 1147151132
: string
| fid_iv
: string
| orders
< row
: int64 1179151246
: string
| fid_routines
: string
| items
< row
: int64 1915153868
: string
| fid_sb_fn
: string
| items
< row
: int64 1211151360
: string
| fid_sb_fn
: string
| lookup
< row
: int64 1691153070
: string
| fid_state
: string
| kids
< row
: int64 1243151474
: string
| fid_state
: string
| parents
< row
: int64 1275151588
: string
| fid_tmp
: string
| archive
< row
: int64 1291151645
: string
| fid_tmp
: string
| events
< row
: int64 1307151702
: string
| fid_tmp
: string
| facts
< row
: int64 1323151759
: string
| fid_tmp
: string
| prices
< row
: int64 1387151987
: string
| fid_tmp
: string
| slots
< row
: int64 1419152101
: string
| fid_tmp_hist
: string
| prices
< row
: int64 1867153697
: string
| fid_trans_fn
: string
| items
< row
: int64 1435152158
: string
| fid_udt
: string
| contacts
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'fid_a',N'fid_b',N'fid_cmt',N'fid_cols',N'fid_iv',N'fid_routines',N'fid_sb_fn',N'fid_state',N'fid_tmp',N'fid_tmp_hist',N'fid_trans_fn',N'fid_udt')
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
| fid_udt
: string
| amount
: bool false
: string
| decimal
: int64 9
: int64 10
: int64 2
: bool true
: null
< row
: string
| fid_udt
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
| TT_lines_3429BB53
< row
: string
| fid_udt
: string
| note
: bool false
: string
| nvarchar
: int64 -1
: int64 0
: int64 0
: bool true
: null
< row
: string
| fid_udt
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
| 			v.with_check_option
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
< row
: string
| fid_cmt
: string
| v
: int64 1963154039
: string
| CREATE VIEW [fid_cmt].[v]
| WITH SCHEMABINDING
| AS
| SELECT [id], [code] FROM [fid_cmt].[parents]
: bool true
: bool false
: bool false
< row
: string
| fid_iv
: string
| customer_totals
: int64 1979154096
: string
| CREATE VIEW [fid_iv].[customer_totals]
| WITH SCHEMABINDING
| AS
| SELECT [customer_id], COUNT_BIG(*) AS [order_count], SUM([total]) AS [total]
| FROM [fid_iv].[orders]
| GROUP BY [customer_id]
: bool true
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_item_names
: int64 2027154267
: string
| CREATE VIEW [fid_routines].[v_item_names]
| AS
| SELECT [name] FROM [fid_routines].[v_items]
: bool false
: bool false
: bool false
< row
: string
| fid_routines
: string
| v_items
: int64 1995154153
: string
| CREATE VIEW [fid_routines].[v_items]
| AS
| SELECT [id], [name] FROM [fid_routines].[items]
: bool false
: bool false
: bool false
< row
: string
| fid_tmp
: string
| prices_all
: int64 2011154210
: string
| CREATE VIEW [fid_tmp].[prices_all]
| AS
| SELECT [id], [amount] FROM [fid_tmp].[prices] FOR SYSTEM_TIME ALL
: bool false
: bool false
: bool false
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
| fid_routines
: string
| item_seq
: string
| bigint
: int64 19
: int64 0
: string
| -9223372036854775808
: string
| 1
: string
| -9223372036854775808
: string
| 9223372036854775807
: bool false
: null
: null
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS func_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| item_name
: string
| CREATE FUNCTION [fid_routines].[item_name] (@id INT)
| RETURNS NVARCHAR(100)
| AS
| BEGIN
|     RETURN (SELECT [name] FROM [fid_routines].[items] WHERE [id] = @id)
| END
: null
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
> query
|
| 	SELECT
| 		SCHEMA_NAME(ao.schema_id) AS schema_name,
| 		ao.name AS procedure_name,
| 		asm.definition,
| 		CAST(ep.value AS NVARCHAR(MAX)) AS comment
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
< row
: string
| fid_routines
: string
| get_items
: string
| CREATE PROCEDURE [fid_routines].[get_items]
| AS
| BEGIN
|     SELECT [id], [name] FROM [fid_routines].[items];
| END
: null
< row
: string
| fid_udt
: string
| p_lines
: string
| CREATE PROCEDURE [fid_udt].[p_lines] @phone [fid_udt].[phone], @lines [fid_udt].[lines] READONLY AS SELECT @phone AS [phone], COUNT(*) AS [n] FROM @lines;
: null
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
: int64 2043154324
: string
| trigger
< row
: int64 2075154438
: string
| view trigger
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
| st.is_disabled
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
< row
: int64 2043154324
: string
| tr_kids_off
: string
| UPDATE
: string
| AFTER
: string
| CREATE TRIGGER [fid_cmt].[tr_kids_off] ON [fid_cmt].[kids]
| AFTER UPDATE
| AS
| BEGIN SET NOCOUNT ON; END;
: string
| kids
: string
| fid_cmt
: string
| U 
: bool true
< row
: int64 2059154381
: string
| tr_kids_on
: string
| INSERT
: string
| AFTER
: string
| CREATE TRIGGER [fid_cmt].[tr_kids_on] ON [fid_cmt].[kids]
| AFTER INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
: string
| kids
: string
| fid_cmt
: string
| U 
: bool false
< row
: int64 2075154438
: string
| tr_v
: string
| INSERT
: string
| INSTEAD OF
: string
| CREATE TRIGGER [fid_cmt].[tr_v] ON [fid_cmt].[v]
| INSTEAD OF INSERT
| AS
| BEGIN SET NOCOUNT ON; END;
: string
| v
: string
| fid_cmt
: string
| V 
: bool true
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
