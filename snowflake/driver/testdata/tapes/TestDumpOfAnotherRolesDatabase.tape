-- pin: driver snowflake:10.44.109 sha256:a5227a98d20b6fee41e18d53026b6f745d7476271f629040882bd51f6e3b87ec 2026-12-29

== TestDumpOfAnotherRolesDatabase driver#1
> query
| SHOW SHARES
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "kind" "TEXT" "string"
< column "owner_account" "TEXT" "string"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "to" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "listing_global_name" "TEXT" "string"
< column "secure_objects_only" "TEXT" "string"
> query
|
| 		SELECT
| 			DATABASE_NAME
| 		FROM SNOWFLAKE.INFORMATION_SCHEMA.DATABASES
| 		ORDER BY DATABASE_NAME
< result
< column "DATABASE_NAME" "TEXT" "string"
< row
: string
| OMNI_DUMP
< row
: string
| OMNI_OWNED
< row
: string
| OMNI_RECORD
< row
: string
| SNOWFLAKE_LEARNING_DB
< row
: string
| SNOWFLAKE_SAMPLE_DATA
> query
|
| 		SELECT
| 			SCHEMA_NAME
| 		FROM "OMNI_OWNED".INFORMATION_SCHEMA.SCHEMATA
| 		WHERE LOWER(SCHEMA_NAME) NOT IN ('information_schema')
| 		ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "TEXT" "string"
< row
: string
| PUBLIC
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			COLUMN_DEFAULT,
| 			IS_NULLABLE,
| 			DATA_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			IFNULL(COMMENT, ''),
| 			CHARACTER_MAXIMUM_LENGTH,
| 			NUMERIC_PRECISION,
| 			NUMERIC_SCALE
| 		FROM "OMNI_OWNED".INFORMATION_SCHEMA.COLUMNS
| 		WHERE LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME, ORDINAL_POSITION
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "IFNULL(COLUMN_NAME, '')" "TEXT" "string"
< column "ORDINAL_POSITION" "FIXED" "string" precision 38 scale 0
< column "COLUMN_DEFAULT" "TEXT" "string"
< column "IS_NULLABLE" "TEXT" "string"
< column "DATA_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "TEXT" "string"
< column "IFNULL(COLLATION_NAME, '')" "TEXT" "string"
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< column "CHARACTER_MAXIMUM_LENGTH" "FIXED" "string" precision 38 scale 0
< column "NUMERIC_PRECISION" "FIXED" "string" precision 38 scale 0
< column "NUMERIC_SCALE" "FIXED" "string" precision 38 scale 0
< row
: string
| PUBLIC
: string
| SV
: string
| A
: string
| 1
: null
: string
| YES
: string
| NUMBER
: string
|
: string
|
: string
|
: null
: string
| 38
: string
| 0
< row
: string
| PUBLIC
: string
| T
: string
| A
: string
| 1
: null
: string
| YES
: string
| NUMBER
: string
|
: string
|
: string
|
: null
: string
| 38
: string
| 0
< row
: string
| PUBLIC
: string
| V
: string
| A
: string
| 1
: null
: string
| YES
: string
| NUMBER
: string
|
: string
|
: string
|
: null
: string
| 38
: string
| 0
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			ROW_COUNT,
| 			BYTES,
| 			IFNULL(COMMENT, '')
| 		FROM "OMNI_OWNED".INFORMATION_SCHEMA.TABLES
| 		WHERE TABLE_TYPE = 'BASE TABLE' AND LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "ROW_COUNT" "FIXED" "string" precision 38 scale 0
< column "BYTES" "FIXED" "string" precision 38 scale 0
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< row
: string
| PUBLIC
: string
| T
: string
| 0
: string
| 0
: string
|
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			IFNULL(COMMENT, '')
| 		FROM "OMNI_OWNED".INFORMATION_SCHEMA.VIEWS
| 		WHERE LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< row
: string
| PUBLIC
: string
| SV
: string
|
< row
: string
| PUBLIC
: string
| V
: string
|
> query
| SHOW STREAMS IN DATABASE "OMNI_OWNED"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "table_name" "TEXT" "string"
< column "source_type" "TEXT" "string"
< column "base_tables" "TEXT" "string"
< column "type" "TEXT" "string"
< column "stale" "TEXT" "string"
< column "mode" "TEXT" "string"
< column "stale_after" "TIMESTAMP_LTZ" "time.Time"
< column "invalid_reason" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
> query
| SHOW TASKS IN DATABASE "OMNI_OWNED"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "id" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "warehouse" "TEXT" "string"
< column "schedule" "TEXT" "string"
< column "predecessors" "ARRAY" "string"
< column "state" "TEXT" "string"
< column "definition" "TEXT" "string"
< column "condition" "TEXT" "string"
< column "allow_overlapping_execution" "TEXT" "string"
< column "error_integration" "TEXT" "string"
< column "last_committed_on" "TIMESTAMP_LTZ" "time.Time"
< column "last_suspended_on" "TIMESTAMP_LTZ" "time.Time"
< column "owner_role_type" "TEXT" "string"
< column "config" "TEXT" "string"
< column "task_relations" "TEXT" "string"
< column "last_suspended_reason" "TEXT" "string"
< column "success_integration" "TEXT" "string"
< column "scheduling_mode" "TEXT" "string"
< column "target_completion_interval" "TEXT" "string"
< column "execute_as_user" "TEXT" "string"
< column "overlap_policy" "TEXT" "string"
< column "created_by_user" "TEXT" "string"
> query
| SELECT GET_DDL('DATABASE', '"OMNI_OWNED"', TRUE)
< result
< column "GET_DDL('DATABASE', '\"OMNI_OWNED\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace database OMNI_OWNED;
|
| create or replace schema OMNI_OWNED.PUBLIC;
|
| create or replace TABLE OMNI_OWNED.PUBLIC.T (
| 	A NUMBER(38,0)
| );
| create or replace view OMNI_OWNED.PUBLIC.V(
| 	A
| ) as SELECT A FROM OMNI_OWNED.PUBLIC.T;
> query
| SELECT GET_DDL('VIEW', '"OMNI_OWNED"."PUBLIC"."SV"', TRUE)
< error
| 002043 (02000) "SQL compilation error:\nObject does not exist, or operation cannot be performed."
> query
| SELECT TABLE_SCHEMA AS "schema_name", TABLE_NAME AS "name" FROM "OMNI_OWNED".INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE = 'EXTERNAL TABLE' ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "schema_name" "TEXT" "string"
< column "name" "TEXT" "string"
> query
| SELECT TABLE_SCHEMA AS "schema_name", TABLE_NAME AS "name" FROM "OMNI_OWNED".INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE = 'MATERIALIZED VIEW' ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "schema_name" "TEXT" "string"
< column "name" "TEXT" "string"
> query
| SHOW TYPES IN DATABASE "OMNI_OWNED"
< result
< column "name" "TEXT" "string"
< column "type" "TEXT" "string"
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
> query
| SHOW SEMANTIC VIEWS IN DATABASE "OMNI_OWNED"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "extension" "TEXT" "string"
< column "max_staleness" "TEXT" "string"
< column "imports" "ARRAY" "string"
< column "updated_on" "TIMESTAMP_LTZ" "time.Time"
> query
| SHOW CORTEX SEARCH SERVICES IN DATABASE "OMNI_OWNED"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "target_lag" "TEXT" "string"
< column "warehouse" "TEXT" "string"
< column "search_column" "TEXT" "string"
< column "attribute_columns" "TEXT" "string"
< column "columns" "TEXT" "string"
< column "definition" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "embedding_model" "TEXT" "string"
< column "indexing_state" "TEXT" "string"
< column "serving_state" "TEXT" "string"
< column "source_data_num_rows" "FIXED" "string" precision 38 scale 0
< column "primary_key_columns" "TEXT" "string"
< column "scoring_profile_count" "FIXED" "int64" precision 9 scale 0
< column "auto_suspend" "FIXED" "int64" precision 9 scale 0
< column "refresh_mode" "TEXT" "string"
< column "vector_indexes" "TEXT" "string"
< column "inherit_data_governance_policies" "TEXT" "string"
> query
| SHOW AGENTS IN DATABASE "OMNI_OWNED"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "profile" "TEXT" "string"
< column "is_secure" "TEXT" "string"
