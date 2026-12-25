CREATE DATABASE rel;
CREATE DATABASE other;
-- latin1_bin is the one latin1 collation TiDB has under its new collation framework.
CREATE DATABASE db_latin1 CHARACTER SET latin1 COLLATE latin1_bin;
CREATE PLACEMENT POLICY p_two FOLLOWERS = 2;
