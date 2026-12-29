-- The stages of the corpus, which TestDumpRestores creates in both databases:
-- Snowflake states no DDL for a stage, so a dump holds none. They are in PUBLIC,
-- the one schema a dump does not create.
CREATE STAGE PUBLIC.Z_STAGE COMMENT = 'files';
CREATE STAGE PUBLIC.Z_FILES DIRECTORY = (ENABLE = TRUE);
CREATE STAGE PUBLIC.Z_BUCKET URL = 's3://snowflake-docs/' COMMENT = 'a public bucket';
