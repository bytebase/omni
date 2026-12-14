-- What mssql/catalog's fidelity cases and this package's spatial index test
-- hold that testdata/corpus.sql and testdata/dump/corpus.sql do not: functions
-- a default calls, one bound to a table, an indexed view, temporal tables with
-- a period read through a view, a clustered columnstore index, foreign keys
-- across schemas, and spatial indexes. All of it is SQL Server 2019's.
CREATE SCHEMA [fid_trans_fn];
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
CREATE SCHEMA [fid_sb_fn];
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
CREATE SCHEMA [fid_iv];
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
CREATE SCHEMA [fid_tmp];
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
CREATE TABLE [fid_tmp].[facts] ([id] INT NULL, [v] INT NULL);
GO
CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [fid_tmp].[facts] WITH (DATA_COMPRESSION = COLUMNSTORE_ARCHIVE);
GO
CREATE SCHEMA [fid_a];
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
    CONSTRAINT [FK_children_parents] FOREIGN KEY ([parent_id]) REFERENCES [fid_a].[parents] ([id]) ON UPDATE CASCADE
);
GO
CREATE SCHEMA [geo];
GO
CREATE TABLE [geo].[locations] (
    [id] INT IDENTITY(1, 1) NOT NULL CONSTRAINT [PK_locations] PRIMARY KEY,
    [name] NVARCHAR(200) NOT NULL,
    [location_point] GEOMETRY NOT NULL,
    [geo_location] GEOGRAPHY NOT NULL
);
GO
CREATE SPATIAL INDEX [idx_location_point] ON [geo].[locations] ([location_point])
USING GEOMETRY_GRID
WITH (
    BOUNDING_BOX = (-180, -90, 180, 90),
    GRIDS = (LEVEL_1 = MEDIUM, LEVEL_2 = HIGH, LEVEL_3 = MEDIUM, LEVEL_4 = LOW),
    CELLS_PER_OBJECT = 32,
    PAD_INDEX = ON,
    FILLFACTOR = 90
);
GO
CREATE SPATIAL INDEX [idx_geo_location] ON [geo].[locations] ([geo_location])
USING GEOGRAPHY_GRID
WITH (
    GRIDS = (LEVEL_1 = LOW, LEVEL_2 = MEDIUM, LEVEL_3 = HIGH, LEVEL_4 = MEDIUM),
    CELLS_PER_OBJECT = 16
);
GO
