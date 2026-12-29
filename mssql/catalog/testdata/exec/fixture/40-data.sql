-- Rows, and the states only an ALTER gives.
INSERT dbo.par (id, a, b, code, n) VALUES (1, 1, 'x', 'one', 1), (2, 1, 'y', 'two', NULL)
GO
INSERT dbo.plain (id, a, b, c, d) VALUES (1, 1, 'x', 'c', 1.25), (2, 1, '12', 'c', 100000), (3, NULL, NULL, 'd', NULL)
GO
INSERT dbo.cons (id, a, b, u, pid, v, w) VALUES (1, 5, 'v', 1, 1, 1, 1), (2, 6, 'w', 2, 2, -1, 9)
GO
INSERT dbo.child (id, a, pid) VALUES (1, 1, 1)
GO
INSERT dbo.ix (id, a, b, k, g, h) VALUES (1, 1, 'x', 1, 1, 1), (2, 2, 'y', 1, 9, 2)
GO
ALTER TABLE dbo.cons WITH NOCHECK ADD CONSTRAINT ck_untrusted CHECK (v > 0)
GO
ALTER TABLE dbo.cons WITH NOCHECK ADD CONSTRAINT fk_off FOREIGN KEY (w) REFERENCES dbo.par(id)
GO
ALTER TABLE dbo.cons NOCHECK CONSTRAINT fk_off
GO
ALTER INDEX ix_off ON dbo.ix DISABLE
GO
DISABLE TRIGGER dbo.tr_off ON dbo.trig
GO
EXEC sp_addextendedproperty 'MS_Description', 'a table', 'SCHEMA', 'dbo', 'TABLE', 'cons'
GO
EXEC sp_addextendedproperty 'MS_Description', 'a column', 'SCHEMA', 'dbo', 'TABLE', 'cons', 'COLUMN', 'u'
GO
EXEC sp_addextendedproperty 'MS_Description', 'a constraint', 'SCHEMA', 'dbo', 'TABLE', 'cons', 'CONSTRAINT', 'ck_b'
GO
