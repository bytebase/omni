-- pin: driver snowflake:10.44.101 sha256:cf1763077b9417053bf6b822532d55eaff4ff21199cb3d89c5801ed0883ece12 2026-12-17

== TestSyncDatabase driver#1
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
| 		FROM "OMNI_RECORD".INFORMATION_SCHEMA.SCHEMATA
| 		WHERE LOWER(SCHEMA_NAME) NOT IN ('information_schema')
| 		ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "TEXT" "string"
< row
: string
| APP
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
| 		FROM "OMNI_RECORD".INFORMATION_SCHEMA.COLUMNS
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
| APP
: string
| FACTS
: string
| ID
: string
| 1
: null
: string
| NO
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
| APP
: string
| FACTS
: string
| LOOKUP_ID
: string
| 2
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
| APP
: string
| FACTS
: string
| AMOUNT
: string
| 3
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
| 12
: string
| 2
< row
: string
| APP
: string
| FACTS
: string
| FLAG
: string
| 4
: null
: string
| YES
: string
| BOOLEAN
: string
|
: string
|
: string
|
: null
: null
: null
< row
: string
| APP
: string
| FACTS
: string
| SEEN
: string
| 5
: null
: string
| YES
: string
| TIMESTAMP_NTZ
: string
|
: string
|
: string
|
: null
: null
: null
< row
: string
| APP
: string
| FACTS
: string
| NOTES
: string
| 6
: null
: string
| YES
: string
| TEXT
: string
|
: string
|
: string
|
: string
| 80
: null
: null
< row
: string
| APP
: string
| RECENT
: string
| ID
: string
| 1
: null
: string
| NO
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
| APP
: string
| RECENT
: string
| AMOUNT
: string
| 2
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
| 12
: string
| 2
< row
: string
| PUBLIC
: string
| LOOKUP
: string
| ID
: string
| 1
: null
: string
| NO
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
| LOOKUP
: string
| LABEL
: string
| 2
: string
| 'x'
: string
| NO
: string
| TEXT
: string
|
: string
|
: string
| a column comment
: string
| 20
: null
: null
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			ROW_COUNT,
| 			BYTES,
| 			IFNULL(COMMENT, '')
| 		FROM "OMNI_RECORD".INFORMATION_SCHEMA.TABLES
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
| APP
: string
| FACTS
: string
| 0
: string
| 0
: string
|
< row
: string
| PUBLIC
: string
| LOOKUP
: string
| 0
: string
| 0
: string
| a synced comment
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			IFNULL(VIEW_DEFINITION, ''),
| 			IFNULL(COMMENT, '')
| 		FROM "OMNI_RECORD".INFORMATION_SCHEMA.VIEWS
| 		WHERE LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "IFNULL(VIEW_DEFINITION, '')" "TEXT" "string"
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< row
: string
| APP
: string
| RECENT
: string
|
|
| CREATE VIEW APP.RECENT AS SELECT ID, AMOUNT FROM APP.FACTS WHERE SEEN > '2026-01-01';
: string
|
> query
| SHOW STREAMS IN DATABASE "OMNI_RECORD"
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
< row
: time 2026-12-16T21:53:10.508-08:00
: string
| FACTS_STREAM
: string
| OMNI_RECORD
: string
| APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_RECORD.APP.FACTS
: string
| Table
: string
| OMNI_RECORD.APP.FACTS
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2026-12-30T21:53:10.508-08:00
: string
| N/A
: string
| ROLE
> query
| SELECT GET_DDL('STREAM', '"OMNI_RECORD"."APP"."FACTS_STREAM"', TRUE)
< result
< column "GET_DDL('STREAM', '\"OMNI_RECORD\".\"APP\".\"FACTS_STREAM\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace stream OMNI_RECORD.APP.FACTS_STREAM on table FACTS;
> query
| SHOW TASKS IN DATABASE "OMNI_RECORD"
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
< row
: time 2026-12-16T21:53:10.899-08:00
: string
| FACTS_TASK
: string
| 01c91fe1-cec9-af5c-0000-00000000263e
: string
| OMNI_RECORD
: string
| APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_WH
: string
| 60 MINUTE
: string
| []
: string
| suspended
: string
| INSERT INTO APP.FACTS (ID) SELECT 1
: null
: string
| false
: string
| null
: null
: null
: string
| ROLE
: null
: string
| {"Predecessors":[]}
: null
: string
| null
: null
: null
: null
: string
| NO_OVERLAP
: string
| OMNI_RECORD
> query
| SELECT GET_DDL('TASK', '"OMNI_RECORD"."APP"."FACTS_TASK"', TRUE)
< result
< column "GET_DDL('TASK', '\"OMNI_RECORD\".\"APP\".\"FACTS_TASK\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace task OMNI_RECORD.APP.FACTS_TASK
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	as INSERT INTO APP.FACTS (ID) SELECT 1;
