-- What only SQL Server 2022 holds, created on it at compatibility level 160:
-- expressions in its new syntax and functions (GREATEST and LEAST, IS [NOT]
-- DISTINCT FROM, DATETRUNC, a WINDOW clause, JSON_OBJECT, GENERATE_SERIES)
-- in a computed column, a CHECK, a default, views and a function, and the
-- table options it added: a ledger table, XML compression and an ordered
-- clustered columnstore index.
CREATE SCHEMA [only2022];
GO
CREATE TABLE [only2022].[scores] (
    [id] INT NOT NULL CONSTRAINT [PK_scores] PRIMARY KEY,
    [a] INT NULL,
    [b] INT NULL,
    [day] DATETIME2(0) NOT NULL CONSTRAINT [DF_scores_day] DEFAULT (DATETRUNC(day, SYSUTCDATETIME())),
    [top_score] AS (GREATEST([a], [b])),
    CONSTRAINT [CK_scores_changed] CHECK ([a] IS DISTINCT FROM [b])
);
GO
CREATE VIEW [only2022].[running] AS
SELECT [id], SUM([a]) OVER w AS [running_a] FROM [only2022].[scores] WINDOW w AS (ORDER BY [id]);
GO
CREATE VIEW [only2022].[series] AS
SELECT [value] FROM GENERATE_SERIES(1, 10);
GO
CREATE FUNCTION [only2022].[as_json] (@id INT) RETURNS NVARCHAR(200) AS
BEGIN
    RETURN JSON_OBJECT('id': @id, 'capped': LEAST(@id, 10));
END;
GO
CREATE TABLE [only2022].[events] (
    [id] INT NOT NULL,
    [note] NVARCHAR(50) NULL
) WITH (LEDGER = ON (APPEND_ONLY = ON));
GO
CREATE TABLE [only2022].[docs] (
    [id] INT NOT NULL CONSTRAINT [PK_docs] PRIMARY KEY,
    [body] XML NULL
) WITH (XML_COMPRESSION = ON);
GO
CREATE TABLE [only2022].[facts] ([id] INT NULL, [v] INT NULL);
GO
CREATE CLUSTERED COLUMNSTORE INDEX [CCI_facts] ON [only2022].[facts] ORDER ([id]);
GO
