-- The second database, which every worker of a server shares: three-part names
-- and synonyms reach it, and no case may leave a change in it.
CREATE TABLE dbo.plain (id INT NOT NULL CONSTRAINT pk_plain PRIMARY KEY, a INT NULL, b VARCHAR(20) NULL)
GO
CREATE TYPE dbo.oty FROM INT
GO
