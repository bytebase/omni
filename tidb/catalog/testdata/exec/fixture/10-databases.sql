CREATE DATABASE rel;
CREATE DATABASE other;
-- latin1_bin is the one latin1 collation TiDB has under its new collation framework.
CREATE DATABASE db_latin1 CHARACTER SET latin1 COLLATE latin1_bin;
CREATE PLACEMENT POLICY p_two FOLLOWERS = 2;
-- p_opts: a policy nothing uses, which DROP takes.
CREATE PLACEMENT POLICY p_opts PRIMARY_REGION = 'r1' REGIONS = 'r1,r2' FOLLOWERS = 4;
