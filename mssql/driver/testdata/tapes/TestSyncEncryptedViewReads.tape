-- pin: default mcr.microsoft.com/mssql/server:2022-CU27-GDR1-ubuntu-22.04 sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718 16.0.4305.5

== TestSyncEncryptedViewReads default#1
> exec
| CREATE SCHEMA [enc]];x];
< ok 0 -
> exec
| CREATE TABLE dbo.users (id int, ssn varchar(20));
| CREATE TABLE dbo.products (id int, title varchar(20), doc xml);
| CREATE TABLE [enc]];x].[pro.ducts] (id int);
< ok 0 -
> exec
| CREATE FUNCTION dbo.inlined(@id int) RETURNS varchar(20) AS BEGIN RETURN (SELECT ssn FROM dbo.users WHERE id = @id) END;
< ok 0 -
> exec
| CREATE FUNCTION dbo.called(@id int) RETURNS varchar(20) AS BEGIN DECLARE @s varchar(20); WHILE @s IS NULL SELECT @s = MAX(ssn) FROM dbo.users; RETURN @s END;
< ok 0 -
> exec
| CREATE FUNCTION dbo.rows_inlined() RETURNS TABLE AS RETURN (SELECT ssn FROM dbo.users);
< ok 0 -
> exec
| CREATE FUNCTION dbo.rows_called() RETURNS @t TABLE (ssn varchar(20)) AS BEGIN INSERT INTO @t SELECT ssn FROM dbo.users; RETURN END;
< ok 0 -
> exec
| CREATE TABLE dbo.computed (id int, ssn AS dbo.called(id));
| CREATE SYNONYM dbo.people FOR dbo.users;
| EXEC sp_addlinkedserver @server = N'omni_loop', @srvproduct = N'', @provider = N'MSOLEDBSQL', @datasrc = N'localhost';
< ok 6 -
> exec
| CREATE VIEW dbo.plain AS SELECT id, title FROM dbo.products;
< ok 0 -
> exec
| CREATE VIEW dbo.one WITH ENCRYPTION AS SELECT id, title FROM products;
< ok 0 -
> exec
| CREATE VIEW dbo.nested WITH ENCRYPTION AS SELECT o.id, p.title FROM dbo.one o JOIN dbo.plain p ON p.id = o.id WHERE EXISTS (SELECT 1 FROM dbo.users u WHERE u.id = o.id);
< ok 0 -
> exec
| CREATE VIEW [enc]];x].[v]]'w] WITH ENCRYPTION AS SELECT id FROM [enc]];x].[pro.ducts];
< ok 0 -
> exec
| CREATE VIEW dbo.by_synonym WITH ENCRYPTION AS SELECT id FROM dbo.people;
< ok 0 -
> exec
| CREATE VIEW dbo.by_inlined WITH ENCRYPTION AS SELECT id, dbo.inlined(id) AS s FROM dbo.products;
< ok 0 -
> exec
| CREATE VIEW dbo.by_rows_inlined WITH ENCRYPTION AS SELECT p.id, r.ssn FROM dbo.products p CROSS JOIN dbo.rows_inlined() r;
< ok 0 -
> exec
| CREATE VIEW dbo.by_called WITH ENCRYPTION AS SELECT id, dbo.called(id) AS s FROM dbo.products;
< ok 0 -
> exec
| CREATE VIEW dbo.by_rows_called WITH ENCRYPTION AS SELECT p.id, r.ssn FROM dbo.products p CROSS JOIN dbo.rows_called() r;
< ok 0 -
> exec
| CREATE VIEW dbo.by_computed WITH ENCRYPTION AS SELECT * FROM dbo.computed;
< ok 0 -
> exec
| CREATE VIEW dbo.by_query WITH ENCRYPTION AS SELECT p.id, q.name FROM dbo.products p CROSS JOIN OPENQUERY(omni_loop, 'SELECT name FROM master.dbo.spt_values') q;
< ok 0 -
> exec
| CREATE VIEW dbo.by_server WITH ENCRYPTION AS SELECT p.id, q.name FROM dbo.products p CROSS JOIN omni_loop.master.dbo.spt_values q;
< ok 0 -
> exec
| CREATE VIEW dbo.by_file WITH ENCRYPTION AS SELECT p.id, f.BulkColumn FROM dbo.products p CROSS JOIN OPENROWSET(BULK '/etc/hostname', SINGLE_CLOB) f;
< ok 0 -
> exec
| CREATE VIEW dbo.by_database WITH ENCRYPTION AS SELECT p.id, s.name FROM dbo.products p CROSS JOIN msdb.dbo.sysjobs s;
< ok 0 -
> exec
| CREATE VIEW dbo.by_system WITH ENCRYPTION AS SELECT p.id, o.name FROM dbo.products p CROSS JOIN sys.objects o;
< ok 0 -
> exec
| CREATE VIEW dbo.by_server_state WITH ENCRYPTION AS SELECT p.id, t.text FROM dbo.products p CROSS JOIN sys.dm_exec_query_stats s CROSS APPLY sys.dm_exec_sql_text(s.sql_handle) t;
< ok 0 -
> exec
| CREATE VIEW dbo.nothing WITH ENCRYPTION AS SELECT 1 AS n;
< ok 0 -
> exec
| CREATE TABLE dbo.dropped (id int);
< ok 0 -
> exec
| CREATE VIEW dbo.broken WITH ENCRYPTION AS SELECT id FROM dbo.dropped;
< ok 0 -
> exec
| DROP TABLE dbo.dropped;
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
| enc];x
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
| 	WHERE s.name in (N'dbo',N'enc];x')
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
| dbo
: string
| users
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
| dbo
: string
| users
: int64 901578250
: int64 2
: string
| ssn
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
: null
: bool false
: null
< row
: string
| dbo
: string
| products
: int64 917578307
: int64 1
: string
| id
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
| dbo
: string
| products
: int64 917578307
: int64 2
: string
| title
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
: null
: bool false
: null
< row
: string
| dbo
: string
| products
: int64 917578307
: int64 3
: string
| doc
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
| dbo
: string
| rows_inlined
: int64 981578535
: int64 1
: string
| ssn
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
: null
: bool false
: null
< row
: string
| dbo
: string
| rows_called
: int64 997578592
: int64 1
: string
| ssn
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
: null
: bool false
: null
< row
: string
| dbo
: string
| computed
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
| dbo
: string
| computed
: int64 1013578649
: int64 2
: string
| ssn
: string
| varchar
: bool true
: string
| ([dbo].[called]([id]))
: bool false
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
| dbo
: string
| plain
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
| dbo
: string
| plain
: int64 1045578763
: int64 2
: string
| title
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
: null
: bool false
: null
< row
: string
| dbo
: string
| one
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
| dbo
: string
| one
: int64 1061578820
: int64 2
: string
| title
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
: null
: bool false
: null
< row
: string
| dbo
: string
| nested
: int64 1077578877
: int64 1
: string
| id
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
| dbo
: string
| nested
: int64 1077578877
: int64 2
: string
| title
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
: null
: bool false
: null
< row
: string
| dbo
: string
| by_synonym
: int64 1109578991
: int64 1
: string
| id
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
| dbo
: string
| by_inlined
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
| dbo
: string
| by_inlined
: int64 1125579048
: int64 2
: string
| s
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
: null
: bool false
: null
< row
: string
| dbo
: string
| by_rows_inlined
: int64 1141579105
: int64 1
: string
| id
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
| dbo
: string
| by_rows_inlined
: int64 1141579105
: int64 2
: string
| ssn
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
: null
: bool false
: null
< row
: string
| dbo
: string
| by_called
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
| dbo
: string
| by_called
: int64 1157579162
: int64 2
: string
| s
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
: null
: bool false
: null
< row
: string
| dbo
: string
| by_rows_called
: int64 1173579219
: int64 1
: string
| id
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
| dbo
: string
| by_rows_called
: int64 1173579219
: int64 2
: string
| ssn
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
: null
: bool false
: null
< row
: string
| dbo
: string
| by_computed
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
| dbo
: string
| by_computed
: int64 1189579276
: int64 2
: string
| ssn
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
: null
: bool false
: null
< row
: string
| dbo
: string
| by_query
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
| dbo
: string
| by_query
: int64 1205579333
: int64 2
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 70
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
| dbo
: string
| by_server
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
| dbo
: string
| by_server
: int64 1221579390
: int64 2
: string
| name
: string
| nvarchar
: bool false
: null
: null
: int64 70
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
| dbo
: string
| by_file
: int64 1237579447
: int64 1
: string
| id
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
| dbo
: string
| by_file
: int64 1237579447
: int64 2
: string
| BulkColumn
: string
| varchar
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
| dbo
: string
| by_database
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
| dbo
: string
| by_database
: int64 1253579504
: int64 2
: string
| name
: string
| sysname
: bool false
: null
: null
: int64 256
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
| dbo
: string
| by_system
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
| dbo
: string
| by_system
: int64 1269579561
: int64 2
: string
| name
: string
| sysname
: bool false
: null
: null
: int64 256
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
| dbo
: string
| by_server_state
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
| dbo
: string
| by_server_state
: int64 1285579618
: int64 2
: string
| text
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
| dbo
: string
| nothing
: int64 1301579675
: int64 1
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
| dbo
: string
| broken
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
| enc];x
: string
| pro.ducts
: int64 933578364
: int64 1
: string
| id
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
| enc];x
: string
| v]'w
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
| 	WHERE i.index_id > 0 AND (i.is_primary_key = 1 OR i.is_unique_constraint = 1) AND o.type IN ('U', 'V', 'TT') AND s.name in (N'dbo',N'enc];x')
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
| 		AND s.name in (N'dbo',N'enc];x') AND o.type IN ('U', 'S', 'V', 'TT')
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
| 	WHERE s.name IN (N'dbo',N'enc];x') AND o.type IN ('U', 'S', 'V')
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
| 		WHERE s.name IN (N'dbo',N'enc];x') AND o.type IN ('U', 'V')
| 		GROUP BY s.name, o.name, i.index_id, i.name
< result
< column "name" "NVARCHAR"
< column "name" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< column "" "NVARCHAR"
< row
: string
| dbo
: string
| computed
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dbo
: string
| products
: string
|
: string
| NONE
: string
| NONE
< row
: string
| dbo
: string
| users
: string
|
: string
| NONE
: string
| NONE
< row
: string
| enc];x
: string
| pro.ducts
: string
|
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
| 		WHERE i.index_id > 0 AND s.name IN (N'dbo',N'enc];x')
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
| 		WHERE s.name IN (N'dbo',N'enc];x')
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
| 		WHERE s.name IN (N'dbo',N'enc];x') AND o.type IN ('U', 'V') AND i.type IN (0, 1, 2, 5, 6)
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
> query
|
| 	SELECT o.object_id, s.name AS schema_name, o.name AS table_name
| 	FROM sys.objects o
| 	LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
| 	INNER JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
| 	WHERE s.name in (N'dbo',N'enc];x') AND o.type IN ('U', 'TT')
| 	
< result
< column "object_id" "INT"
< column "schema_name" "NVARCHAR"
< column "table_name" "NVARCHAR"
< row
: int64 901578250
: string
| dbo
: string
| users
< row
: int64 917578307
: string
| dbo
: string
| products
< row
: int64 933578364
: string
| enc];x
: string
| pro.ducts
< row
: int64 1013578649
: string
| dbo
: string
| computed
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
| 	WHERE s.name in (N'dbo',N'enc];x')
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
| dbo
: string
| users
< row
: int64 917578307
: string
| dbo
: string
| products
< row
: int64 933578364
: string
| enc];x
: string
| pro.ducts
< row
: int64 1013578649
: string
| dbo
: string
| computed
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
| 		WHERE ps.index_id < 2 AND s.name IN (N'dbo',N'enc];x')
| 		GROUP BY ps.object_id
< result
< column "object_id" "INT"
< column "total_rows" "BIGINT"
< row
: int64 901578250
: int64 0
< row
: int64 917578307
: int64 0
< row
: int64 933578364
: int64 0
< row
: int64 1013578649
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
: int64 1013578649
: string
| dbo
: string
| computed
: string
| TABLE
: string
|
< row
: int64 917578307
: string
| dbo
: string
| products
: string
| TABLE
: string
|
< row
: int64 901578250
: string
| dbo
: string
| users
: string
| TABLE
: string
|
< row
: int64 933578364
: string
| enc];x
: string
| pro.ducts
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
| 	WHERE t.is_user_defined = 1 AND t.is_assembly_type = 0 AND s.name IN (N'dbo',N'enc];x')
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
| dbo
: string
| broken
: int64 1333579789
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_called
: int64 1157579162
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_computed
: int64 1189579276
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_database
: int64 1253579504
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_file
: int64 1237579447
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_inlined
: int64 1125579048
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_query
: int64 1205579333
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_rows_called
: int64 1173579219
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_rows_inlined
: int64 1141579105
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_server
: int64 1221579390
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_server_state
: int64 1285579618
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_synonym
: int64 1109578991
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| by_system
: int64 1269579561
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| nested
: int64 1077578877
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| nothing
: int64 1301579675
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| one
: int64 1061578820
: null
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| dbo
: string
| plain
: int64 1045578763
: string
| CREATE VIEW dbo.plain AS SELECT id, title FROM dbo.products;
: bool false
: bool false
: bool false
: bool true
: bool true
< row
: string
| enc];x
: string
| v]'w
: int64 1093578934
: null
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
| dbo
: string
| called
: string
| CREATE FUNCTION dbo.called(@id int) RETURNS varchar(20) AS BEGIN DECLARE @s varchar(20); WHILE @s IS NULL SELECT @s = MAX(ssn) FROM dbo.users; RETURN @s END;
: null
: bool true
: bool true
< row
: string
| dbo
: string
| inlined
: string
| CREATE FUNCTION dbo.inlined(@id int) RETURNS varchar(20) AS BEGIN RETURN (SELECT ssn FROM dbo.users WHERE id = @id) END;
: null
: bool true
: bool true
< row
: string
| dbo
: string
| rows_called
: string
| CREATE FUNCTION dbo.rows_called() RETURNS @t TABLE (ssn varchar(20)) AS BEGIN INSERT INTO @t SELECT ssn FROM dbo.users; RETURN END;
: null
: bool true
: bool true
< row
: string
| dbo
: string
| rows_inlined
: string
| CREATE FUNCTION dbo.rows_inlined() RETURNS TABLE AS RETURN (SELECT ssn FROM dbo.users);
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
| dbo
: string
| people
: null
: null
: string
| dbo
: string
| users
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
> query
| SELECT DB_NAME()
< result
< column "" "NVARCHAR"
< row
: string
| omni_TestSyncEncryptedViewReads
> exec
| SET SHOWPLAN_XML ON
< ok 0 -
> query
| SELECT * FROM [dbo].[broken]
< error
| 208 1 16 1 proc=broken Invalid object name 'dbo.dropped'.
| 4413 1 16 1 Could not use view or function 'dbo.broken' because of binding errors.
> query
| SELECT * FROM [dbo].[by_called]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_called]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032832" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0xCF84281D25C4ADDD" QueryPlanHash="0x6012C7835C791EB2" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan NonParallelPlanReason="TSQLUserDefinedFunctionsNotParallelizable" CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="25" EstimatedTotalSubtreeCost="0.0032832" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference><ColumnReference Column="Expr1003"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Column="Expr1003"></ColumnReference><ScalarOperator ScalarString="[omni_TestSyncEncryptedViewReads].[dbo].[called]([omni_TestSyncEncryptedViewReads].[dbo].[products].[id])"><UserDefinedFunction FunctionName="[omni_TestSyncEncryptedViewReads].[dbo].[called]"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></Identifier></ScalarOperator></UserDefinedFunction></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="1" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.0032035" EstimateCPU="7.96e-05" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></ComputeScalar></RelOp></QueryPlan><UDF ProcName="[omni_TestSyncEncryptedViewReads].[dbo].[called]"><Statements><StmtCond StatementText="CREATE FUNCTION dbo.called(@id int) RETURNS varchar(20) AS BEGIN DECLARE @s varchar(20); WHILE @s IS NULL" StatementId="2" StatementCompId="3" StatementType="COND" RetrievedFromCache="false"><Condition></Condition><Then><Statements><StmtSimple StatementText=" SELECT @s = MAX(ssn) FROM dbo.users" StatementId="3" StatementCompId="4" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032842" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x0C3C94128FA9CC32" QueryPlanHash="0x1915957630C8A30F" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Stream Aggregate" LogicalOp="Aggregate" EstimateRows="1" EstimateIO="0" EstimateCPU="1.1e-06" AvgRowSize="21" EstimatedTotalSubtreeCost="0.0032842" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Expr1003"></ColumnReference></OutputList><StreamAggregate><DefinedValues><DefinedValue><ColumnReference Column="Expr1003"></ColumnReference><ScalarOperator ScalarString="MAX([omni_TestSyncEncryptedViewReads].[dbo].[users].[ssn])"><Aggregate Distinct="0" AggType="MAX"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></Identifier></ScalarOperator></Aggregate></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="1" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="21" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></StreamAggregate></RelOp></QueryPlan></StmtSimple></Statements></Then></StmtCond><StmtSimple StatementText="; RETURN @s" StatementId="4" StatementCompId="7" StatementType="RETURN" RetrievedFromCache="false"></StmtSimple></Statements></UDF></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_computed]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_computed]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032833" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0xCAE441AA35E579B6" QueryPlanHash="0xD14AAFA3A6D39628" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan NonParallelPlanReason="TSQLUserDefinedFunctionsNotParallelizable" CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="25" EstimatedTotalSubtreeCost="0.0032833" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="ssn" ComputedColumn="1"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="ssn" ComputedColumn="1"></ColumnReference><ScalarOperator ScalarString="[omni_TestSyncEncryptedViewReads].[dbo].[computed].[ssn]"><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="ssn" ComputedColumn="1"></ColumnReference></Identifier></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="1" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="25" EstimatedTotalSubtreeCost="0.0032832" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="ssn" ComputedColumn="1"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="ssn" ComputedColumn="1"></ColumnReference><ScalarOperator ScalarString="[omni_TestSyncEncryptedViewReads].[dbo].[called]([omni_TestSyncEncryptedViewReads].[dbo].[computed].[id])"><UserDefinedFunction FunctionName="[omni_TestSyncEncryptedViewReads].[dbo].[called]"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="id"></ColumnReference></Identifier></ScalarOperator></UserDefinedFunction></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="2" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.0032035" EstimateCPU="7.96e-05" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[computed]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></ComputeScalar></RelOp></ComputeScalar></RelOp></QueryPlan><UDF ProcName="[omni_TestSyncEncryptedViewReads].[dbo].[called]"><Statements><StmtCond StatementText="CREATE FUNCTION dbo.called(@id int) RETURNS varchar(20) AS BEGIN DECLARE @s varchar(20); WHILE @s IS NULL" StatementId="2" StatementCompId="3" StatementType="COND" RetrievedFromCache="false"><Condition></Condition><Then><Statements><StmtSimple StatementText=" SELECT @s = MAX(ssn) FROM dbo.users" StatementId="3" StatementCompId="4" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032842" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x0C3C94128FA9CC32" QueryPlanHash="0x1915957630C8A30F" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Stream Aggregate" LogicalOp="Aggregate" EstimateRows="1" EstimateIO="0" EstimateCPU="1.1e-06" AvgRowSize="21" EstimatedTotalSubtreeCost="0.0032842" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Expr1003"></ColumnReference></OutputList><StreamAggregate><DefinedValues><DefinedValue><ColumnReference Column="Expr1003"></ColumnReference><ScalarOperator ScalarString="MAX([omni_TestSyncEncryptedViewReads].[dbo].[users].[ssn])"><Aggregate Distinct="0" AggType="MAX"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></Identifier></ScalarOperator></Aggregate></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="1" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="21" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></StreamAggregate></RelOp></QueryPlan></StmtSimple></Statements></Then></StmtCond><StmtSimple StatementText="; RETURN @s" StatementId="4" StatementCompId="7" StatementType="RETURN" RetrievedFromCache="false"></StmtSimple></Statements></UDF></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_database]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_database]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.00657038" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x1A447AB37FBB5999" QueryPlanHash="0xA8389D18C1AC060D" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1" EstimateIO="0" EstimateCPU="4.18e-06" AvgRowSize="143" EstimatedTotalSubtreeCost="0.00657038" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference><ColumnReference Database="[msdb]" Schema="[dbo]" Table="[sysjobs]" Alias="[s]" Column="name"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="1" PhysicalOp="Index Scan" LogicalOp="Index Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="139" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[msdb]" Schema="[dbo]" Table="[sysjobs]" Alias="[s]" Column="name"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceSeek="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[msdb]" Schema="[dbo]" Table="[sysjobs]" Alias="[s]" Column="name"></ColumnReference></DefinedValue></DefinedValues><Object Database="[msdb]" Schema="[dbo]" Table="[sysjobs]" Index="[nc1]" Alias="[s]" IndexKind="NonClustered" Storage="RowStore"></Object></IndexScan></RelOp><RelOp NodeId="2" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></NestedLoops></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_file]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_file]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0336206" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x128FC1033E643100" QueryPlanHash="0x0CE92E0FA2D7CDF3" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan NonParallelPlanReason="CouldNotGenerateValidParallelPlan" CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1" EstimateIO="0" EstimateCPU="4.18e-06" AvgRowSize="4039" EstimatedTotalSubtreeCost="0.0336206" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference><ColumnReference Table="[BULK]" Alias="[f]" Column="BulkColumn"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="1" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp><RelOp NodeId="2" PhysicalOp="Remote Scan" LogicalOp="Remote Scan" EstimateRows="1" EstimateIO="0" EstimateCPU="0.0303333" AvgRowSize="4035" EstimatedTotalSubtreeCost="0.0303333" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Table="[BULK]" Alias="[f]" Column="BulkColumn"></ColumnReference></OutputList><RemoteScan RemoteObject="STREAM"></RemoteScan></RelOp></NestedLoops></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_inlined]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_inlined]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.00657788" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x490DE8B60D0F8E66" QueryPlanHash="0x2BC481223A58F1AB" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="32" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-07" AvgRowSize="25" EstimatedTotalSubtreeCost="0.00657788" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference><ColumnReference Column="Expr1008"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Column="Expr1008"></ColumnReference><ScalarOperator ScalarString="CONVERT_IMPLICIT(varchar(20),[Expr1010],0)"><Convert DataType="varchar" Length="20" Style="0" Implicit="1"><ScalarOperator><Identifier><ColumnReference Column="Expr1010"></ColumnReference></Identifier></ScalarOperator></Convert></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="1" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1" EstimateIO="0" EstimateCPU="4.18e-06" AvgRowSize="25" EstimatedTotalSubtreeCost="0.00657778" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference><ColumnReference Column="Expr1010"></ColumnReference></OutputList><NestedLoops Optimized="0"><OuterReferences><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></OuterReferences><RelOp NodeId="2" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp><RelOp NodeId="3" PhysicalOp="Nested Loops" LogicalOp="Left Outer Join" EstimateRows="1" EstimateIO="0" EstimateCPU="4.18e-06" AvgRowSize="21" EstimatedTotalSubtreeCost="0.0032905" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Expr1010"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="4" PhysicalOp="Constant Scan" LogicalOp="Constant Scan" EstimateRows="1" EstimateIO="0" EstimateCPU="1.157e-06" AvgRowSize="9" EstimatedTotalSubtreeCost="1.157e-06" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList></OutputList><ConstantScan></ConstantScan></RelOp><RelOp NodeId="5" PhysicalOp="Assert" LogicalOp="Assert" EstimateRows="1" EstimateIO="0" EstimateCPU="4.8e-07" AvgRowSize="21" EstimatedTotalSubtreeCost="0.00328516" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Expr1010"></ColumnReference></OutputList><Assert StartupExpression="0"><RelOp NodeId="6" PhysicalOp="Stream Aggregate" LogicalOp="Aggregate" EstimateRows="1" EstimateIO="0" EstimateCPU="1.1e-06" AvgRowSize="29" EstimatedTotalSubtreeCost="0.00328468" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Expr1009"></ColumnReference><ColumnReference Column="Expr1010"></ColumnReference></OutputList><StreamAggregate><DefinedValues><DefinedValue><ColumnReference Column="Expr1009"></ColumnReference><ScalarOperator ScalarString="Count(*)"><Aggregate AggType="countstar" Distinct="0"></Aggregate></ScalarOperator></DefinedValue><DefinedValue><ColumnReference Column="Expr1010"></ColumnReference><ScalarOperator ScalarString="ANY([omni_TestSyncEncryptedViewReads].[dbo].[users].[ssn])"><Aggregate Distinct="0" AggType="ANY"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></Identifier></ScalarOperator></Aggregate></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="7" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="25" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" IndexKind="Heap" Storage="RowStore"></Object><Predicate><ScalarOperator ScalarString="[omni_TestSyncEncryptedViewReads].[dbo].[users].[id]=[omni_TestSyncEncryptedViewReads].[dbo].[products].[id]"><Compare CompareOp="EQ"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator></Predicate></TableScan></RelOp></StreamAggregate></RelOp><Predicate><ScalarOperator ScalarString="CASE WHEN [Expr1009]&gt;(1) THEN (0) ELSE NULL END"><IF><Condition><ScalarOperator><Compare CompareOp="GT"><ScalarOperator><Identifier><ColumnReference Column="Expr1009"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Compare></ScalarOperator></Condition><Then><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Then><Else><ScalarOperator><Const ConstValue="NULL"></Const></ScalarOperator></Else></IF></ScalarOperator></Predicate></Assert></RelOp></NestedLoops></RelOp></NestedLoops></RelOp></ComputeScalar></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_query]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_query]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="3.40842" StatementEstRows="10000" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0xD2E45B058818B601" QueryPlanHash="0xD432CEFD8844929F" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan NonParallelPlanReason="CouldNotGenerateValidParallelPlan" CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="10000" EstimateIO="0" EstimateCPU="0.0418" AvgRowSize="50" EstimatedTotalSubtreeCost="3.40842" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference><ColumnReference Table="[MSOLEDBSQL]" Alias="[q]" Column="name"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="1" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp><RelOp NodeId="2" PhysicalOp="Remote Scan" LogicalOp="Remote Scan" EstimateRows="10000" EstimateIO="0" EstimateCPU="3.36333" AvgRowSize="46" EstimatedTotalSubtreeCost="3.36333" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Table="[MSOLEDBSQL]" Alias="[q]" Column="name"></ColumnReference></OutputList><RemoteScan RemoteSource="localhost" RemoteObject="SELECT name FROM master.dbo.spt_values"></RemoteScan></RelOp></NestedLoops></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_rows_called]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_rows_called]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.00739326" StatementEstRows="100" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0xA020EF385D6AF897" QueryPlanHash="0xA7D9872C4DB85B10" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0" ContainsInterleavedExecutionCandidates="1"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Sequence" LogicalOp="Sequence" EstimateRows="100" EstimateIO="0" EstimateCPU="0.0002" AvgRowSize="25" EstimatedTotalSubtreeCost="0.00739326" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[rows_called]" Alias="[r]" Column="ssn"></ColumnReference></OutputList><Sequence><RelOp NodeId="1" PhysicalOp="Table-valued function" LogicalOp="Table-valued function" EstimateRows="100" EstimateIO="0" EstimateCPU="0.000100157" AvgRowSize="9" EstimatedTotalSubtreeCost="0.000100157" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList></OutputList><TableValuedFunction><DefinedValues></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[rows_called]" Alias="[r]" Storage="RowStore"></Object></TableValuedFunction></RelOp><RelOp NodeId="2" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="100" EstimateIO="0" EstimateCPU="0.000418" AvgRowSize="25" EstimatedTotalSubtreeCost="0.0070931" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[rows_called]" Alias="[r]" Column="ssn"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="3" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp><RelOp NodeId="4" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="100" EstimatedRowsRead="100" EstimateIO="0.003125" EstimateCPU="0.000267" AvgRowSize="21" EstimatedTotalSubtreeCost="0.003392" TableCardinality="100" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[rows_called]" Alias="[r]" Column="ssn"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[rows_called]" Alias="[r]" Column="ssn"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[rows_called]" Alias="[r]" Storage="RowStore"></Object></TableScan></RelOp></NestedLoops></RelOp></Sequence></RelOp></QueryPlan><UDF ProcName="[omni_TestSyncEncryptedViewReads].[dbo].[rows_called]"><Statements><StmtSimple StatementText="CREATE FUNCTION dbo.rows_called() RETURNS @t TABLE (ssn varchar(20)) AS BEGIN INSERT INTO @t SELECT ssn FROM dbo.users" StatementId="2" StatementCompId="4" StatementType="INSERT" RetrievedFromCache="false" StatementSubTreeCost="0.0132841" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0x0FAE06E6FDD75237" QueryPlanHash="0x39E4A31FD5D9727A" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan NonParallelPlanReason="TableVariableTransactionsDoNotSupportParallelNestedTransaction" CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Table Insert" LogicalOp="Insert" EstimateRows="1" EstimateIO="0.01" EstimateCPU="1e-06" AvgRowSize="9" EstimatedTotalSubtreeCost="0.0132841" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList></OutputList><Update DMLRequestSort="0"><Object Table="[@t]" Storage="RowStore"></Object><SetPredicate><ScalarOperator ScalarString="[ssn] = [omni_TestSyncEncryptedViewReads].[dbo].[users].[ssn]"><ScalarExpressionList><ScalarOperator><MultipleAssign><Assign><ColumnReference Column="ssn"></ColumnReference><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></Identifier></ScalarOperator></Assign></MultipleAssign></ScalarOperator></ScalarExpressionList></ScalarOperator></SetPredicate><RelOp NodeId="1" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.0032035" EstimateCPU="7.96e-05" AvgRowSize="21" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></Update></RelOp></QueryPlan></StmtSimple><StmtSimple StatementText="; RETURN" StatementId="3" StatementCompId="5" StatementType="RETURN NONE" RetrievedFromCache="false"></StmtSimple></Statements></UDF></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_rows_inlined]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_rows_inlined]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.00657038" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0xF2050EBD686DE523" QueryPlanHash="0x880263881C56F709" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1" EstimateIO="0" EstimateCPU="4.18e-06" AvgRowSize="25" EstimatedTotalSubtreeCost="0.00657038" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="1" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="21" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="ssn"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp><RelOp NodeId="2" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></NestedLoops></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_server]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_server]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="3.38842" StatementEstRows="10000" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x8759E0A91672BBA1" QueryPlanHash="0x0B1CA414D761DF19" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan NonParallelPlanReason="CouldNotGenerateValidParallelPlan" CachedPlanSize="24" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="10000" EstimateIO="0" EstimateCPU="0.0418" AvgRowSize="50" EstimatedTotalSubtreeCost="3.38842" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference><ColumnReference Server="[omni_loop]" Database="[master]" Schema="[dbo]" Table="[spt_values]" Alias="[q]" Column="name"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="1" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp><RelOp NodeId="2" PhysicalOp="Compute Scalar" LogicalOp="Compute Scalar" EstimateRows="10000" EstimateIO="0" EstimateCPU="3.34333" AvgRowSize="46" EstimatedTotalSubtreeCost="3.34333" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Server="[omni_loop]" Database="[master]" Schema="[dbo]" Table="[spt_values]" Alias="[q]" Column="name"></ColumnReference></OutputList><ComputeScalar><DefinedValues><DefinedValue><ColumnReference Server="[omni_loop]" Database="[master]" Schema="[dbo]" Table="[spt_values]" Alias="[q]" Column="name"></ColumnReference><ScalarOperator ScalarString="[omni_loop].[master].[dbo].[spt_values].[name] as [q].[name]"><Identifier><ColumnReference Server="[omni_loop]" Database="[master]" Schema="[dbo]" Table="[spt_values]" Alias="[q]" Column="name"></ColumnReference></Identifier></ScalarOperator></DefinedValue></DefinedValues><RelOp NodeId="3" PhysicalOp="Remote Query" LogicalOp="Remote Query" EstimateRows="10000" EstimateIO="0" EstimateCPU="3.34333" AvgRowSize="46" EstimatedTotalSubtreeCost="3.34333" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Server="[omni_loop]" Database="[master]" Schema="[dbo]" Table="[spt_values]" Alias="[q]" Column="name"></ColumnReference></OutputList><RemoteQuery RemoteQuery="SELECT &quot;Tbl1003&quot;.&quot;name&quot; &quot;Col1006&quot; FROM &quot;master&quot;.&quot;dbo&quot;.&quot;spt_values&quot; &quot;Tbl1003&quot;" RemoteSource="omni_loop"></RemoteQuery></RelOp></ComputeScalar></RelOp></NestedLoops></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_server_state]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_server_state]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.113437" StatementEstRows="1224" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x88D90D9B5AB2FBD2" QueryPlanHash="0x904D8D2B7131D038" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan NonParallelPlanReason="CouldNotGenerateValidParallelPlan" CachedPlanSize="32" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1224" EstimateIO="0" EstimateCPU="0.00511632" AvgRowSize="4039" EstimatedTotalSubtreeCost="0.113437" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference><ColumnReference Table="[FNGETSQL]" Column="text"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="1" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1224" EstimateIO="0" EstimateCPU="0.00511632" AvgRowSize="4035" EstimatedTotalSubtreeCost="0.00768719" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Table="[FNGETSQL]" Column="text"></ColumnReference></OutputList><NestedLoops Optimized="0"><OuterReferences><ColumnReference Column="Union1075"></ColumnReference></OuterReferences><RelOp NodeId="2" PhysicalOp="Concatenation" LogicalOp="Concatenation" EstimateRows="1224" EstimateIO="0" EstimateCPU="0.0001224" AvgRowSize="43" EstimatedTotalSubtreeCost="0.00134671" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Union1075"></ColumnReference></OutputList><Concat><DefinedValues><DefinedValue><ColumnReference Column="Union1075"></ColumnReference><ColumnReference Table="[QUERY_STATS]" Column="sql_handle"></ColumnReference><ColumnReference Table="[XTP_STMT_STATS]" Column="sql_handle"></ColumnReference></DefinedValue></DefinedValues><RelOp NodeId="3" PhysicalOp="Table-valued function" LogicalOp="Table-valued function" EstimateRows="224" EstimateIO="0" EstimateCPU="0.000224157" AvgRowSize="43" EstimatedTotalSubtreeCost="0.000224157" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Table="[QUERY_STATS]" Column="sql_handle"></ColumnReference></OutputList><TableValuedFunction><DefinedValues><DefinedValue><ColumnReference Table="[QUERY_STATS]" Column="sql_handle"></ColumnReference></DefinedValue></DefinedValues><Object Table="[QUERY_STATS]"></Object><ParameterList><ScalarOperator ScalarString="(0)"><Const ConstValue="(0)"></Const></ScalarOperator><ScalarOperator ScalarString="NULL"><Const ConstValue="NULL"></Const></ScalarOperator></ParameterList></TableValuedFunction></RelOp><RelOp NodeId="4" PhysicalOp="Table-valued function" LogicalOp="Table-valued function" EstimateRows="1000" EstimateIO="0" EstimateCPU="0.00100016" AvgRowSize="43" EstimatedTotalSubtreeCost="0.00100016" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Table="[XTP_STMT_STATS]" Column="sql_handle"></ColumnReference></OutputList><TableValuedFunction><DefinedValues><DefinedValue><ColumnReference Table="[XTP_STMT_STATS]" Column="sql_handle"></ColumnReference></DefinedValue></DefinedValues><Object Table="[XTP_STMT_STATS]"></Object></TableValuedFunction></RelOp></Concat></RelOp><RelOp NodeId="5" PhysicalOp="Table-valued function" LogicalOp="Table-valued function" EstimateRows="1" EstimateIO="0" EstimateCPU="1.157e-06" AvgRowSize="4035" EstimatedTotalSubtreeCost="0.00122416" Parallel="0" EstimateRebinds="1192.7" EstimateRewinds="30.2995" EstimatedExecutionMode="Row"><OutputList><ColumnReference Table="[FNGETSQL]" Column="text"></ColumnReference></OutputList><TableValuedFunction><DefinedValues><DefinedValue><ColumnReference Table="[FNGETSQL]" Column="text"></ColumnReference></DefinedValue></DefinedValues><Object Table="[FNGETSQL]"></Object><ParameterList><ScalarOperator ScalarString="[Union1075]"><Identifier><ColumnReference Column="Union1075"></ColumnReference></Identifier></ScalarOperator></ParameterList></TableValuedFunction></RelOp></NestedLoops></RelOp><RelOp NodeId="6" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.0032035" EstimateCPU="7.96e-05" AvgRowSize="11" EstimatedTotalSubtreeCost="0.100634" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="1223" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></NestedLoops></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_synonym]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_synonym]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032831" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0xE5C50902C37FF890" QueryPlanHash="0xF28EE547514A49C3" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.0032035" EstimateCPU="7.96e-05" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[by_system]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[by_system]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0539487" StatementEstRows="2804" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x89A162287DDEAC09" QueryPlanHash="0x92D08916DEBB3D40" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan NonParallelPlanReason="NonParallelizableIntrinsicFunction" CachedPlanSize="32" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><OptimizerStatsUsage><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[nc1]" Table="[sysschobjs]" Schema="[sys]" Database="[omni_TestSyncEncryptedViewReads]"></StatisticsInfo><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[_WA_Sys_00000008_00000022]" Table="[sysschobjs]" Schema="[sys]" Database="[omni_TestSyncEncryptedViewReads]"></StatisticsInfo><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[nc2]" Table="[sysschobjs]" Schema="[sys]" Database="[omni_TestSyncEncryptedViewReads]"></StatisticsInfo><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[nc3]" Table="[sysschobjs]" Schema="[sys]" Database="[omni_TestSyncEncryptedViewReads]"></StatisticsInfo><StatisticsInfo LastUpdate="2026-01-01T00:00:00" ModificationCount="0" SamplingPercent="100" Statistics="[clst]" Table="[sysschobjs]" Schema="[sys]" Database="[omni_TestSyncEncryptedViewReads]"></StatisticsInfo></OptimizerStatsUsage><RelOp NodeId="0" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="2804" EstimateIO="0" EstimateCPU="0.0117207" AvgRowSize="143" EstimatedTotalSubtreeCost="0.0539487" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Alias="[o]" Column="name"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="1" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Alias="[p]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp><RelOp NodeId="2" PhysicalOp="Filter" LogicalOp="Filter" EstimateRows="2804" EstimateIO="0" EstimateCPU="0.00443032" AvgRowSize="139" EstimatedTotalSubtreeCost="0.0389449" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Alias="[o]" Column="name"></ColumnReference></OutputList><Filter StartupExpression="0"><RelOp NodeId="3" PhysicalOp="Clustered Index Scan" LogicalOp="Clustered Index Scan" EstimateRows="2804" EstimatedRowsRead="2804" EstimateIO="0.0312731" EstimateCPU="0.0032414" AvgRowSize="145" EstimatedTotalSubtreeCost="0.0345145" TableCardinality="2804" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Alias="[o]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Alias="[o]" Column="name"></ColumnReference></OutputList><IndexScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Alias="[o]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Alias="[o]" Column="name"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Index="[clst]" Alias="[o]" IndexKind="Clustered" Storage="RowStore"></Object><Predicate><ScalarOperator ScalarString="[omni_TestSyncEncryptedViewReads].[sys].[sysschobjs].[nsclass] as [o].[nsclass]=(0) AND [omni_TestSyncEncryptedViewReads].[sys].[sysschobjs].[pclass] as [o].[pclass]=(1)"><Logical Operation="AND"><ScalarOperator><Compare CompareOp="EQ"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Alias="[o]" Column="nsclass"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="(0)"></Const></ScalarOperator></Compare></ScalarOperator><ScalarOperator><Compare CompareOp="EQ"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Alias="[o]" Column="pclass"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Compare></ScalarOperator></Logical></ScalarOperator></Predicate></IndexScan></RelOp><Predicate><ScalarOperator ScalarString="has_access(&apos;CO&apos;,[omni_TestSyncEncryptedViewReads].[sys].[sysschobjs].[id] as [o].[id])=(1)"><Compare CompareOp="EQ"><ScalarOperator><Intrinsic FunctionName="has_access"><ScalarOperator><Const ConstValue="&apos;CO&apos;"></Const></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[sys]" Table="[sysschobjs]" Alias="[o]" Column="id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Const ConstValue=""></Const></ScalarOperator><ScalarOperator><Const ConstValue=""></Const></ScalarOperator></Intrinsic></ScalarOperator><ScalarOperator><Const ConstValue="(1)"></Const></ScalarOperator></Compare></ScalarOperator></Predicate></Filter></RelOp></NestedLoops></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[nested]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[nested]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.00985962" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="FULL" QueryHash="0x7F345CE00F3EC86B" QueryPlanHash="0x603648D0EFFCCC7A" StatementOptmEarlyAbortReason="GoodEnoughPlanFound" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="32" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="1" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1" EstimateIO="0" EstimateCPU="4.18e-06" AvgRowSize="25" EstimatedTotalSubtreeCost="0.00985962" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="title"></ColumnReference></OutputList><NestedLoops Optimized="0"><OuterReferences><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></OuterReferences><RelOp NodeId="2" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="25" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="title"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="title"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" TableReferenceId="2" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp><RelOp NodeId="3" PhysicalOp="Stream Aggregate" LogicalOp="Aggregate" EstimateRows="1" EstimateIO="0" EstimateCPU="1e-06" AvgRowSize="11" EstimatedTotalSubtreeCost="0.00657234" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></OutputList><StreamAggregate><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference><ScalarOperator ScalarString="ANY([omni_TestSyncEncryptedViewReads].[dbo].[products].[id])"><Aggregate Distinct="0" AggType="ANY"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></Identifier></ScalarOperator></Aggregate></ScalarOperator></DefinedValue></DefinedValues><GroupBy><ColumnReference Column="Bmk1000"></ColumnReference></GroupBy><RelOp NodeId="4" PhysicalOp="Nested Loops" LogicalOp="Inner Join" EstimateRows="1" EstimateIO="0" EstimateCPU="4.18e-06" AvgRowSize="19" EstimatedTotalSubtreeCost="0.00657134" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></OutputList><NestedLoops Optimized="0"><RelOp NodeId="5" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="19" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Bmk1000"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Column="Bmk1000"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" TableReferenceId="1" IndexKind="Heap" Storage="RowStore"></Object><Predicate><ScalarOperator ScalarString="[omni_TestSyncEncryptedViewReads].[dbo].[products].[id]=[omni_TestSyncEncryptedViewReads].[dbo].[products].[id]"><Compare CompareOp="EQ"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator></Predicate></TableScan></RelOp><RelOp NodeId="6" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.003125" EstimateCPU="0.0001581" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Alias="[u]" IndexKind="Heap" Storage="RowStore"></Object><Predicate><ScalarOperator ScalarString="[omni_TestSyncEncryptedViewReads].[dbo].[users].[id] as [u].[id]=[omni_TestSyncEncryptedViewReads].[dbo].[products].[id]"><Compare CompareOp="EQ"><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[users]" Alias="[u]" Column="id"></ColumnReference></Identifier></ScalarOperator><ScalarOperator><Identifier><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></Identifier></ScalarOperator></Compare></ScalarOperator></Predicate></TableScan></RelOp></NestedLoops></RelOp></StreamAggregate></RelOp></NestedLoops></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[nothing]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[nothing]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="1.157e-06" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0x5B9EFAC0E976CA06" QueryPlanHash="0xD3F9F22C1BAD3015" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Constant Scan" LogicalOp="Constant Scan" EstimateRows="1" EstimateIO="0" EstimateCPU="1.157e-06" AvgRowSize="11" EstimatedTotalSubtreeCost="1.157e-06" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Column="Expr1000"></ColumnReference></OutputList><ConstantScan><Values><Row><ScalarOperator ScalarString="(1)"><Const ConstValue="(1)"></Const></ScalarOperator></Row></Values></ConstantScan></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [dbo].[one]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [dbo].[one]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032831" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0xC64169298F0DF062" QueryPlanHash="0xFA4818BE39808759" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.0032035" EstimateCPU="7.96e-05" AvgRowSize="25" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="title"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="id"></ColumnReference></DefinedValue><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" Column="title"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[dbo]" Table="[products]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> query
| SELECT * FROM [enc]];x].[v]]'w]
< result
< column "Microsoft SQL Server 2005 XML Showplan" "NVARCHAR"
< row
: string
| <ShowPlanXML xmlns="http://schemas.microsoft.com/sqlserver/2004/07/showplan" Version="1.564" Build="16.0.4305.5"><BatchSequence><Batch><Statements><StmtSimple StatementText="SELECT * FROM [enc]];x].[v]]&apos;w]" StatementId="1" StatementCompId="1" StatementType="SELECT" RetrievedFromCache="false" StatementSubTreeCost="0.0032831" StatementEstRows="1" SecurityPolicyApplied="false" StatementOptmLevel="TRIVIAL" QueryHash="0xE827535409B243B8" QueryPlanHash="0xA10D5F8D0EC00DE5" CardinalityEstimationModelVersion="160"><StatementSetOptions QUOTED_IDENTIFIER="true" ARITHABORT="false" CONCAT_NULL_YIELDS_NULL="true" ANSI_NULLS="true" ANSI_PADDING="true" ANSI_WARNINGS="true" NUMERIC_ROUNDABORT="false"></StatementSetOptions><QueryPlan CachedPlanSize="16" CompileTime="0" CompileCPU="0" CompileMemory="0"><MemoryGrantInfo SerialRequiredMemory="0" SerialDesiredMemory="0" GrantedMemory="0" MaxUsedMemory="0"></MemoryGrantInfo><OptimizerHardwareDependentProperties EstimatedAvailableMemoryGrant="0" EstimatedPagesCached="0" EstimatedAvailableDegreeOfParallelism="0" MaxCompileMemory="0"></OptimizerHardwareDependentProperties><RelOp NodeId="0" PhysicalOp="Table Scan" LogicalOp="Table Scan" EstimateRows="1" EstimatedRowsRead="1" EstimateIO="0.0032035" EstimateCPU="7.96e-05" AvgRowSize="11" EstimatedTotalSubtreeCost="0.0032831" TableCardinality="0" Parallel="0" EstimateRebinds="0" EstimateRewinds="0" EstimatedExecutionMode="Row"><OutputList><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[enc]];x]" Table="[pro.ducts]" Column="id"></ColumnReference></OutputList><TableScan Ordered="0" ForcedIndex="0" ForceScan="0" NoExpandHint="0" Storage="RowStore"><DefinedValues><DefinedValue><ColumnReference Database="[omni_TestSyncEncryptedViewReads]" Schema="[enc]];x]" Table="[pro.ducts]" Column="id"></ColumnReference></DefinedValue></DefinedValues><Object Database="[omni_TestSyncEncryptedViewReads]" Schema="[enc]];x]" Table="[pro.ducts]" IndexKind="Heap" Storage="RowStore"></Object></TableScan></RelOp></QueryPlan></StmtSimple></Statements></Batch></BatchSequence></ShowPlanXML>
> exec
| SET SHOWPLAN_XML OFF
< ok 0 -
> exec
| EXEC sp_dropserver N'omni_loop', 'droplogins'
< ok 5 -
