-- From 14: a column compression and an expression statistics object, which
-- LIKE ... INCLUDING COMPRESSION and INCLUDING STATISTICS copy.
ALTER TABLE rel.t_ct_like ALTER COLUMN d SET COMPRESSION pglz;
CREATE STATISTICS rel.st_ct_like_expr ON (a + 1), b FROM rel.t_ct_like;
COMMENT ON STATISTICS rel.st_ct_like_expr IS 'expression statistics';
