-- pin: driver snowflake:10.44.109 sha256:a5227a98d20b6fee41e18d53026b6f745d7476271f629040882bd51f6e3b87ec 2026-12-29

== TestDumpRestores driver#1
> exec
| CREATE DATABASE "OMNI_DUMP"
< ok - -
> exec
| USE DATABASE "OMNI_DUMP";
< ok - -
> exec
|
| -- The stages of the corpus, which TestDumpRestores creates in both databases:
| -- Snowflake states no DDL for a stage, so a dump holds none. They are in PUBLIC,
| -- the one schema a dump does not create.
| CREATE STAGE PUBLIC.Z_STAGE COMMENT = 'files';
< ok - -
> exec
|
| CREATE STAGE PUBLIC.Z_FILES DIRECTORY = (ENABLE = TRUE);
< ok - -
> exec
|
| CREATE STAGE PUBLIC.Z_BUCKET URL = 's3://snowflake-docs/' COMMENT = 'a public bucket';
< ok - -
> exec
|
| -- What TestDumpRestores creates in OMNI_DUMP after stages.sql: every kind of
| -- object GET_DDL states and a Standard Edition account can create. Names run
| -- against dependencies: what is read sorts after what reads it. A streamlit is not
| -- here: Snowflake runs the statement it states only when the app's files are there.
| CREATE SCHEMA A_APP COMMENT = 'reads Z_BASE; OMNI_DUMP.Z_BASE.PARENT';
< ok - -
> exec
|
| CREATE TRANSIENT SCHEMA Z_BASE DATA_RETENTION_TIME_IN_DAYS = 0;
< ok - -
> exec
|
| CREATE SCHEMA "mixed Case" WITH MANAGED ACCESS COMMENT = 'managed';
< ok - -
> exec
|
| ALTER SCHEMA PUBLIC SET COMMENT = 'the default schema';
< ok - -
> exec
|
|
| CREATE TAG Z_BASE.Z_TAG ALLOWED_VALUES 'a', 'b' COMMENT = 'a tag';
< ok - -
> exec
|
| CREATE SEQUENCE Z_BASE.Z_IDS START = 10 INCREMENT = 5 ORDER COMMENT = 'ids';
< ok - -
> exec
|
| CREATE TYPE Z_BASE.Z_AGE AS NUMBER(3,0);
< ok - -
> exec
|
| CREATE FILE FORMAT Z_BASE.Z_CSV TYPE = CSV FIELD_DELIMITER = '|' SKIP_HEADER = 1 COMMENT = 'pipes';
< ok - -
> exec
|
|
| CREATE TABLE Z_BASE.Z_MAPPING (ROLE_NAME VARCHAR(80), REGION VARCHAR(20));
< ok - -
> exec
|
| CREATE FUNCTION Z_BASE.Z_ALLOWED(R VARCHAR) RETURNS BOOLEAN COMMENT = 'reads a table'
|   AS $$ EXISTS (SELECT 1 FROM OMNI_DUMP.Z_BASE.Z_MAPPING M WHERE M.REGION = R AND 'OMNI_DUMP.Z_BASE.Z_MAPPING' <> '') $$;
< ok - -
> exec
|
|
| CREATE TABLE Z_BASE."Parent" (
|   ID NUMBER(38,0) NOT NULL AUTOINCREMENT START 1 INCREMENT 1 ORDER,
|   BORN DATE,
|   "say ""hi""" VARCHAR(20) COLLATE 'en-ci',
|   constraint "Parent_PK" primary key (ID)
| ) DATA_RETENTION_TIME_IN_DAYS = 0 COMMENT = 'it''s OMNI_DUMP.Z_BASE."Parent"; -- not a comment';
< ok - -
> exec
|
| CREATE TABLE A_APP.A_CHILD (
|   ID NUMBER(38,0) NOT NULL DEFAULT Z_BASE.Z_IDS.NEXTVAL COMMENT 'a column comment',
|   PARENT_ID NUMBER(38,0),
|   SELF_ID NUMBER(38,0),
|   REGION VARCHAR(20) WITH TAG (Z_BASE.Z_TAG = 'a'),
|   AMOUNT NUMBER(12,2) DEFAULT 1.5,
|   AGE Z_BASE.Z_AGE,
|   FLAG BOOLEAN,
|   SEEN TIMESTAMP_NTZ(3) DEFAULT CURRENT_TIMESTAMP()::TIMESTAMP_NTZ(3),
|   DATA VARIANT,
|   constraint A_CHILD_PK primary key (ID),
|   constraint A_CHILD_UK unique (PARENT_ID, REGION),
|   constraint A_CHILD_FK foreign key (PARENT_ID) references Z_BASE."Parent" (ID),
|   constraint A_CHILD_SELF foreign key (SELF_ID) references A_APP.A_CHILD (ID)
| ) CLUSTER BY (REGION) COMMENT = 'reads the parent';
< ok - -
> exec
|
| ALTER TABLE A_APP.A_CHILD SET TAG Z_BASE.Z_TAG = 'b';
< ok - -
> exec
|
| ALTER TABLE Z_BASE."Parent" ADD COLUMN LAST_CHILD NUMBER(38,0);
< ok - -
> exec
|
| ALTER TABLE Z_BASE."Parent" ADD CONSTRAINT "Parent_FK" FOREIGN KEY (LAST_CHILD) REFERENCES A_APP.A_CHILD (ID);
< ok - -
> exec
|
| CREATE TRANSIENT TABLE A_APP.A_TRANSIENT (WORD VARCHAR);
< ok - -
> exec
|
| CREATE TABLE "mixed Case"."t.1" ("a b" INT);
< ok - -
> exec
|
| CREATE TABLE A_APP.A_COUNTED (FLAG BOOLEAN);
< ok - -
> exec
|
|
| CREATE VIEW A_APP.Z_VIEW COMMENT = 'the first view' AS SELECT ID, REGION, AMOUNT FROM OMNI_DUMP.A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
| ;
< ok - -
> exec
|
| CREATE VIEW A_APP.A_VIEW AS SELECT V.ID, OMNI_DUMP.A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN OMNI_DUMP.A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
< ok - -
> exec
|
| CREATE VIEW A_APP.A_STREAMED AS SELECT FLAG FROM A_APP.A_COUNTED;
< ok - -
> exec
|
| CREATE SECURE VIEW A_APP.A_SECURE (ONE COMMENT 'first') AS SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */;
< ok - -
> exec
|
| CREATE DYNAMIC TABLE A_APP.A_DYNAMIC TARGET_LAG = '7 days' WAREHOUSE = OMNI_WH INITIALIZE = ON_SCHEDULE AS SELECT ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| CREATE EVENT TABLE A_APP.A_EVENTS;
< ok - -
> exec
|
| CREATE INTERACTIVE TABLE A_APP.A_INTERACTIVE (ID INT) CLUSTER BY (ID);
< ok - -
> exec
|
| CREATE ICEBERG TABLE A_APP.A_ICEBERG (ID INT) CATALOG = 'SNOWFLAKE' EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED';
< ok - -
> exec
|
| CREATE SEMANTIC VIEW A_APP.A_SEMANTIC TABLES (CHILD AS A_APP.A_CHILD PRIMARY KEY (ID))
|   FACTS (CHILD.AMT AS AMOUNT) DIMENSIONS (CHILD.REG AS REGION) METRICS (CHILD.TOTAL AS SUM(CHILD.AMT));
< ok - -
> exec
|
| CREATE HYBRID TABLE A_APP.Z_HYBRID (ID INT PRIMARY KEY, NOTE VARCHAR(10), INDEX NOTE_IDX (NOTE));
< ok - -
> exec
|
| CREATE HYBRID TABLE A_APP.A_HYBRID (ID INT PRIMARY KEY, Z_ID INT, FOREIGN KEY (Z_ID) REFERENCES A_APP.Z_HYBRID (ID));
< ok - -
> exec
|
| CREATE EXTERNAL TABLE A_APP.A_EXTERNAL (C VARCHAR AS (VALUE:c1::VARCHAR)) LOCATION = @PUBLIC.Z_BUCKET/none AUTO_REFRESH = FALSE REFRESH_ON_CREATE = FALSE FILE_FORMAT = (FORMAT_NAME = 'Z_BASE.Z_CSV');
< ok - -
> exec
|
|
| CREATE FUNCTION A_APP.Z_ONCE(X NUMBER) RETURNS NUMBER AS 'X';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_TWICE(X NUMBER) RETURNS NUMBER AS 'OMNI_DUMP.A_APP.Z_ONCE(X) * 2';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_TWICE(X VARCHAR, Y VARCHAR DEFAULT 'y') RETURNS VARCHAR LANGUAGE JAVASCRIPT AS 'return X + Y + "OMNI_DUMP.A_APP";';
< ok - -
> exec
|
| CREATE AGGREGATE FUNCTION A_APP.A_SUM(X INT) RETURNS INT LANGUAGE PYTHON RUNTIME_VERSION = 3.11 HANDLER = 'Sum' AS $$
| class Sum:
|     """OMNI_DUMP.A_APP.A_CHILD"""
|     def __init__(self): self.sum = 0
|     @property
|     def aggregate_state(self): return self.sum
|     def accumulate(self, x): self.sum += x
|     def merge(self, other): self.sum += other
|     def finish(self): return self.sum
| $$;
< ok - -
> exec
|
| CREATE SECURE FUNCTION A_APP.A_ROWS() RETURNS TABLE (ID NUMBER) AS 'SELECT ID FROM OMNI_DUMP.A_APP.A_VIEW';
< ok - -
> exec
|
| CREATE PROCEDURE A_APP.A_CLEAN(DAYS NUMBER) RETURNS VARCHAR LANGUAGE SQL EXECUTE AS CALLER AS
| $$
| BEGIN
|   -- from OMNI_DUMP.A_APP.A_CHILD;
|   DELETE FROM OMNI_DUMP.A_APP.A_CHILD WHERE AMOUNT < :DAYS AND REGION <> 'OMNI_DUMP.A_APP.A_CHILD';
|   RETURN 'done';
| END;
| $$;
< ok - -
> exec
|
|
| CREATE STREAM A_APP.A_STREAM ON TABLE A_APP.A_TRANSIENT;
< ok - -
> exec
|
| CREATE STREAM A_APP.A_FAR_STREAM ON TABLE Z_BASE.Z_MAPPING APPEND_ONLY = TRUE COMMENT = 'of another schema';
< ok - -
> exec
|
| CREATE STREAM A_APP.A_VIEW_STREAM ON VIEW A_APP.A_STREAMED;
< ok - -
> exec
|
| CREATE STREAM A_APP.A_DYNAMIC_STREAM ON DYNAMIC TABLE A_APP.A_DYNAMIC;
< ok - -
> exec
|
| CREATE STREAM A_APP.A_EVENT_STREAM ON EVENT TABLE A_APP.A_EVENTS APPEND_ONLY = TRUE;
< ok - -
> exec
|
| CREATE STREAM A_APP.A_EXTERNAL_STREAM ON EXTERNAL TABLE A_APP.A_EXTERNAL INSERT_ONLY = TRUE;
< ok - -
> exec
|
| CREATE STREAM A_APP.A_QUOTED_STREAM ON TABLE "mixed Case"."t.1" COMMENT = 'it''s \\ "quoted"';
< ok - -
> exec
|
| CREATE STREAM A_APP.A_STAGE_STREAM ON STAGE PUBLIC.Z_FILES;
< ok - -
> exec
|
| CREATE PIPE A_APP.A_PIPE AS COPY INTO OMNI_DUMP.Z_BASE.Z_MAPPING FROM @OMNI_DUMP.PUBLIC.Z_STAGE/in FILE_FORMAT = (FORMAT_NAME = 'OMNI_DUMP.Z_BASE.Z_CSV');
< ok - -
> exec
|
| CREATE TASK A_APP.Z_ROOT WAREHOUSE = OMNI_WH SCHEDULE = '60 MINUTE' WHEN SYSTEM$STREAM_HAS_DATA('OMNI_DUMP.A_APP.A_STREAM')
|   AS INSERT INTO OMNI_DUMP.Z_BASE.Z_MAPPING SELECT 'x', WORD FROM OMNI_DUMP.A_APP.A_STREAM;
< ok - -
> exec
|
| CREATE TASK A_APP.A_LEAF WAREHOUSE = OMNI_WH COMMENT = 'after the root' AFTER A_APP.Z_ROOT AS
| BEGIN
|   CALL OMNI_DUMP.A_APP.A_CLEAN(1);
|   INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
| END;
< ok - -
> exec
|
| CREATE TASK A_APP.A_LAST WAREHOUSE = OMNI_WH FINALIZE = A_APP.Z_ROOT AS SELECT 1;
< ok - -
> exec
|
| CREATE AGENT A_APP.A_AGENT COMMENT = 'answers' FROM SPECIFICATION $$
| instructions:
|   response: "Read OMNI_DUMP.A_APP.A_CHILD"
| $$;
< ok - -
> exec
|
| CREATE CONTACT Z_BASE.Z_CONTACT COMMENT = 'a contact';
< ok - -
> exec
|
| CREATE PASSWORD POLICY Z_BASE.Z_PASSWORD PASSWORD_MIN_LENGTH = 12 COMMENT = 'long';
< ok - -
> exec
|
| CREATE SESSION POLICY Z_BASE.Z_SESSION SESSION_IDLE_TIMEOUT_MINS = 30;
< ok - -
> exec
|
| CREATE AUTHENTICATION POLICY Z_BASE.Z_AUTHENTICATION COMMENT = 'any';
< ok - -
> exec
|
| CREATE ALERT A_APP.A_ALERT WAREHOUSE = OMNI_WH SCHEDULE = '60 MINUTE' IF (EXISTS (SELECT 1 FROM A_APP.A_VIEW)) THEN CALL A_APP.A_CLEAN(2);
< ok - -
> exec
|
| ALTER SCHEMA A_APP SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER DATABASE OMNI_DUMP SET TAG Z_BASE.Z_TAG = 'b';
< ok - -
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
| 		FROM "OMNI_DUMP".INFORMATION_SCHEMA.SCHEMATA
| 		WHERE LOWER(SCHEMA_NAME) NOT IN ('information_schema')
| 		ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "TEXT" "string"
< row
: string
| A_APP
< row
: string
| PUBLIC
< row
: string
| Z_BASE
< row
: string
| mixed Case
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
| 		FROM "OMNI_DUMP".INFORMATION_SCHEMA.COLUMNS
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
| A_APP
: string
| A_CHILD
: string
| ID
: string
| 1
: string
| OMNI_DUMP.Z_BASE.Z_IDS.NEXTVAL
: string
| NO
: string
| NUMBER
: string
|
: string
|
: string
| a column comment
: null
: string
| 38
: string
| 0
< row
: string
| A_APP
: string
| A_CHILD
: string
| PARENT_ID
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
| A_APP
: string
| A_CHILD
: string
| SELF_ID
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
| 38
: string
| 0
< row
: string
| A_APP
: string
| A_CHILD
: string
| REGION
: string
| 4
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
| 20
: null
: null
< row
: string
| A_APP
: string
| A_CHILD
: string
| AMOUNT
: string
| 5
: string
| 1.5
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
| A_APP
: string
| A_CHILD
: string
| AGE
: string
| 6
: null
: string
| YES
: string
| OMNI_DUMP.Z_BASE.Z_AGE
: string
|
: string
|
: string
|
: null
: string
| 3
: string
| 0
< row
: string
| A_APP
: string
| A_CHILD
: string
| FLAG
: string
| 7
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
| A_APP
: string
| A_CHILD
: string
| SEEN
: string
| 8
: string
| CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3))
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
| A_APP
: string
| A_CHILD
: string
| DATA
: string
| 9
: null
: string
| YES
: string
| VARIANT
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
| A_APP
: string
| A_COUNTED
: string
| FLAG
: string
| 1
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
| A_APP
: string
| A_DYNAMIC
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
| A_APP
: string
| A_EVENTS
: string
| TIMESTAMP
: string
| 1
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
| timestamp when event record was added
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| START_TIMESTAMP
: string
| 2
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
| event period starting timestamp for metrics and spans
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| OBSERVED_TIMESTAMP
: string
| 3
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
| used when capturing logs that do not have an accompanying timestamp
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| TRACE
: string
| 4
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| tracing context
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RESOURCE
: string
| 5
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| for future use
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RESOURCE_ATTRIBUTES
: string
| 6
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| attributes that identify the source of an event
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| SCOPE
: string
| 7
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| scope for signals
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| SCOPE_ATTRIBUTES
: string
| 8
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| for future use
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RECORD_TYPE
: string
| 9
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
| type of the value in the RECORD field
: string
| 16777216
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RECORD
: string
| 10
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| fixed fields for each signal type
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RECORD_ATTRIBUTES
: string
| 11
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| variable attributes for each signal type
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| VALUE
: string
| 12
: null
: string
| YES
: string
| VARIANT
: string
|
: string
|
: string
| primary event value
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| EXEMPLARS
: string
| 13
: null
: string
| YES
: string
| ARRAY
: string
|
: string
|
: string
| exemplars for metrics
: null
: null
: null
< row
: string
| A_APP
: string
| A_EXTERNAL
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
< row
: string
| A_APP
: string
| A_EXTERNAL
: string
| C
: string
| 2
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
| 16777216
: null
: null
< row
: string
| A_APP
: string
| A_HYBRID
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
| A_APP
: string
| A_HYBRID
: string
| Z_ID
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
| A_APP
: string
| A_ICEBERG
: string
| ID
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
| 10
: string
| 0
< row
: string
| A_APP
: string
| A_INTERACTIVE
: string
| ID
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
| A_APP
: string
| A_SECURE
: string
| ONE
: string
| 1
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
| first
: string
| 24
: null
: null
< row
: string
| A_APP
: string
| A_STREAMED
: string
| FLAG
: string
| 1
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
| A_APP
: string
| A_TRANSIENT
: string
| WORD
: string
| 1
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
| 16777216
: null
: null
< row
: string
| A_APP
: string
| A_VIEW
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
| A_APP
: string
| A_VIEW
: string
| REGION
: string
| 2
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
| 20
: null
: null
< row
: string
| A_APP
: string
| Z_HYBRID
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
| A_APP
: string
| Z_HYBRID
: string
| NOTE
: string
| 2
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
| 10
: null
: null
< row
: string
| A_APP
: string
| Z_VIEW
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
| A_APP
: string
| Z_VIEW
: string
| REGION
: string
| 2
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
| 20
: null
: null
< row
: string
| A_APP
: string
| Z_VIEW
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
| Z_BASE
: string
| Parent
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
| Z_BASE
: string
| Parent
: string
| BORN
: string
| 2
: null
: string
| YES
: string
| DATE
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
| Z_BASE
: string
| Parent
: string
| say "hi"
: string
| 3
: null
: string
| YES
: string
| TEXT
: string
|
: string
| en-ci
: string
|
: string
| 20
: null
: null
< row
: string
| Z_BASE
: string
| Parent
: string
| LAST_CHILD
: string
| 4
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
| Z_BASE
: string
| Z_MAPPING
: string
| ROLE_NAME
: string
| 1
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
| Z_BASE
: string
| Z_MAPPING
: string
| REGION
: string
| 2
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
| 20
: null
: null
< row
: string
| mixed Case
: string
| t.1
: string
| a b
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
| 		FROM "OMNI_DUMP".INFORMATION_SCHEMA.TABLES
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
| A_APP
: string
| A_CHILD
: string
| 0
: string
| 0
: string
| reads the parent
< row
: string
| A_APP
: string
| A_COUNTED
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_DYNAMIC
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_HYBRID
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_ICEBERG
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_TRANSIENT
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| 0
: string
| 0
: string
|
< row
: string
| Z_BASE
: string
| Parent
: string
| 0
: string
| 0
: string
| it's OMNI_DUMP.Z_BASE."Parent"; -- not a comment
< row
: string
| Z_BASE
: string
| Z_MAPPING
: string
| 0
: string
| 0
: string
|
< row
: string
| mixed Case
: string
| t.1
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
| 		FROM "OMNI_DUMP".INFORMATION_SCHEMA.VIEWS
| 		WHERE LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< row
: string
| A_APP
: string
| A_SECURE
: string
|
< row
: string
| A_APP
: string
| A_STREAMED
: string
|
< row
: string
| A_APP
: string
| A_VIEW
: string
|
< row
: string
| A_APP
: string
| Z_VIEW
: string
| the first view
> query
| SHOW STREAMS IN DATABASE "OMNI_DUMP"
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
: time 2026-12-29T05:01:51.98-08:00
: string
| A_DYNAMIC_STREAM
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_DUMP.A_APP.A_DYNAMIC
: string
| Dynamic Table
: string
| OMNI_DUMP.A_APP.A_DYNAMIC
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:01:51.98-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:01:52.419-08:00
: string
| A_EVENT_STREAM
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_DUMP.A_APP.A_EVENTS
: string
| Table
: string
| OMNI_DUMP.A_APP.A_EVENTS
: string
| DELTA
: string
| false
: string
| APPEND_ONLY
: time 2027-01-12T05:01:52.419-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:01:53.199-08:00
: string
| A_EXTERNAL_STREAM
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_DUMP.A_APP.A_EXTERNAL
: string
| External Table
: string
| OMNI_DUMP.A_APP.A_EXTERNAL
: string
| DELTA
: string
| false
: string
| INSERT_ONLY
: time 2027-01-12T05:01:53.199-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:01:50.826-08:00
: string
| A_FAR_STREAM
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| of another schema
: string
| OMNI_DUMP.Z_BASE.Z_MAPPING
: string
| Table
: string
| OMNI_DUMP.Z_BASE.Z_MAPPING
: string
| DELTA
: string
| false
: string
| APPEND_ONLY
: time 2027-01-12T05:01:50.826-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:01:53.677-08:00
: string
| A_QUOTED_STREAM
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| it's \ "quoted"
: string
| OMNI_DUMP."mixed Case"."t.1"
: string
| Table
: string
| OMNI_DUMP."mixed Case"."t.1"
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:01:53.677-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:01:54.226-08:00
: string
| A_STAGE_STREAM
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_DUMP.PUBLIC.Z_FILES
: string
| Stage
: string
| OMNI_DUMP.PUBLIC.Z_FILES
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:01:26.875-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:01:50.287-08:00
: string
| A_STREAM
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_DUMP.A_APP.A_TRANSIENT
: string
| Table
: string
| OMNI_DUMP.A_APP.A_TRANSIENT
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:01:50.287-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:01:51.357-08:00
: string
| A_VIEW_STREAM
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_DUMP.A_APP.A_STREAMED
: string
| View
: string
| OMNI_DUMP.A_APP.A_COUNTED
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:01:51.357-08:00
: string
| N/A
: string
| ROLE
> query
| SHOW TASKS IN DATABASE "OMNI_DUMP"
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
: time 2026-12-29T05:01:55.718-08:00
: string
| A_LAST
: string
| 01c9650d-ecf4-4412-0000-000000002687
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_WH
: null
: string
| []
: string
| suspended
: string
| SELECT 1
: null
: string
| null
: string
| null
: null
: null
: string
| ROLE
: null
: string
| {"FinalizedRootTask":"OMNI_DUMP.A_APP.Z_ROOT","Predecessors":[]}
: null
: string
| null
: null
: null
: null
: null
: string
| OMNI_RECORD
< row
: time 2026-12-29T05:01:55.29-08:00
: string
| A_LEAF
: string
| 01c9650d-649e-d091-0000-0000000026c7
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| after the root
: string
| OMNI_WH
: null
: string
| [
|   "OMNI_DUMP.A_APP.Z_ROOT"
| ]
: string
| suspended
: string
| BEGIN
|   CALL OMNI_DUMP.A_APP.A_CLEAN(1);
|   INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
| END
: null
: string
| null
: string
| null
: null
: null
: string
| ROLE
: null
: string
| {"Predecessors":["OMNI_DUMP.A_APP.Z_ROOT"]}
: null
: string
| null
: null
: null
: null
: null
: string
| OMNI_RECORD
< row
: time 2026-12-29T05:01:55.119-08:00
: string
| Z_ROOT
: string
| 01c9650d-0704-5cda-0000-000000002749
: string
| OMNI_DUMP
: string
| A_APP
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
| INSERT INTO OMNI_DUMP.Z_BASE.Z_MAPPING SELECT 'x', WORD FROM OMNI_DUMP.A_APP.A_STREAM
: string
| SYSTEM$STREAM_HAS_DATA('OMNI_DUMP.A_APP.A_STREAM')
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
| {"Predecessors":[],"FinalizerTask":"OMNI_DUMP.A_APP.A_LAST"}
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
| SELECT GET_DDL('DATABASE', '"OMNI_DUMP"', TRUE)
< result
< column "GET_DDL('DATABASE', '\"OMNI_DUMP\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace database OMNI_DUMP;
|
| create or replace schema OMNI_DUMP.A_APP COMMENT='reads Z_BASE; OMNI_DUMP.Z_BASE.PARENT';
|
| create or replace TABLE OMNI_DUMP.A_APP.A_CHILD cluster by (REGION)(
| 	ID NUMBER(38,0) NOT NULL DEFAULT OMNI_DUMP.Z_BASE.Z_IDS.NEXTVAL COMMENT 'a column comment',
| 	PARENT_ID NUMBER(38,0),
| 	SELF_ID NUMBER(38,0),
| 	REGION VARCHAR(20) WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='a'),
| 	AMOUNT NUMBER(12,2) DEFAULT 1.5,
| 	AGE OMNI_DUMP.Z_BASE.Z_AGE,
| 	FLAG BOOLEAN,
| 	SEEN TIMESTAMP_NTZ(3) DEFAULT CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3)),
| 	DATA VARIANT,
| 	constraint A_CHILD_UK unique (PARENT_ID, REGION),
| 	constraint A_CHILD_PK primary key (ID),
| 	constraint A_CHILD_FK foreign key (PARENT_ID) references OMNI_DUMP.Z_BASE."Parent"(ID),
| 	constraint A_CHILD_SELF foreign key (SELF_ID) references OMNI_DUMP.A_APP.A_CHILD(ID)
| ) WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='b')
| COMMENT='reads the parent'
| ;
| create or replace TABLE OMNI_DUMP.A_APP.A_COUNTED (
| 	FLAG BOOLEAN
| );
| create or replace dynamic table OMNI_DUMP.A_APP.A_DYNAMIC(
| 	ID
| ) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
|  as SELECT ID FROM Z_BASE."Parent";
| create or replace event table OMNI_DUMP.A_APP.A_EVENTS;
| create or replace HYBRID TABLE OMNI_DUMP.A_APP.A_HYBRID (
| 	ID NUMBER(38,0) NOT NULL,
| 	Z_ID NUMBER(38,0),
| 	primary key (ID),
| 	foreign key (Z_ID) references OMNI_DUMP.A_APP.Z_HYBRID(ID)
| );
| create or replace ICEBERG TABLE OMNI_DUMP.A_APP.A_ICEBERG (
| 	ID INT
| )
|  EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
|  ICEBERG_VERSION = 2
|  CATALOG = 'SNOWFLAKE';
| create or replace INTERACTIVE TABLE OMNI_DUMP.A_APP.A_INTERACTIVE cluster by (ID)(
| 	ID NUMBER(38,0)
| );
| create or replace TRANSIENT TABLE OMNI_DUMP.A_APP.A_TRANSIENT (
| 	WORD VARCHAR(16777216)
| );
| create or replace HYBRID TABLE OMNI_DUMP.A_APP.Z_HYBRID (
| 	ID NUMBER(38,0) NOT NULL,
| 	NOTE VARCHAR(10),
| 	primary key (ID),
| 	index NOTE_IDX(NOTE)
| );
| create or replace secure view OMNI_DUMP.A_APP.A_SECURE(
| 	ONE COMMENT 'first'
| ) as SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */;
| create or replace view OMNI_DUMP.A_APP.A_STREAMED(
| 	FLAG
| ) as SELECT FLAG FROM A_APP.A_COUNTED;
| create or replace view OMNI_DUMP.A_APP.A_VIEW(
| 	ID,
| 	REGION
| ) as SELECT V.ID, OMNI_DUMP.A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN OMNI_DUMP.A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
| create or replace view OMNI_DUMP.A_APP.Z_VIEW(
| 	ID,
| 	REGION,
| 	AMOUNT
| ) COMMENT='the first view'
|  as SELECT ID, REGION, AMOUNT FROM OMNI_DUMP.A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
| ;
| CREATE OR REPLACE PROCEDURE OMNI_DUMP.A_APP.A_CLEAN("DAYS" NUMBER(38,0))
| RETURNS VARCHAR
| LANGUAGE SQL
| EXECUTE AS CALLER
| AS '
| BEGIN
|   -- from OMNI_DUMP.A_APP.A_CHILD;
|   DELETE FROM OMNI_DUMP.A_APP.A_CHILD WHERE AMOUNT < :DAYS AND REGION <> ''OMNI_DUMP.A_APP.A_CHILD'';
|   RETURN ''done'';
| END;
| ';
| CREATE OR REPLACE SECURE FUNCTION OMNI_DUMP.A_APP.A_ROWS()
| RETURNS TABLE ("ID" NUMBER(38,0))
| LANGUAGE SQL
| AS 'SELECT ID FROM OMNI_DUMP.A_APP.A_VIEW';
| CREATE OR REPLACE AGGREGATE FUNCTION OMNI_DUMP.A_APP.A_SUM("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE PYTHON
| RUNTIME_VERSION = '3.11'
| HANDLER = 'Sum'
| AS '
| class Sum:
|     """OMNI_DUMP.A_APP.A_CHILD"""
|     def __init__(self): self.sum = 0
|     @property
|     def aggregate_state(self): return self.sum
|     def accumulate(self, x): self.sum += x
|     def merge(self, other): self.sum += other
|     def finish(self): return self.sum
| ';
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_TWICE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'OMNI_DUMP.A_APP.Z_ONCE(X) * 2';
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_TWICE("X" VARCHAR, "Y" VARCHAR DEFAULT 'y')
| RETURNS VARCHAR
| LANGUAGE JAVASCRIPT
| AS 'return X + Y + "OMNI_DUMP.A_APP";';
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.Z_ONCE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'X';
| create or replace stream OMNI_DUMP.A_APP.A_DYNAMIC_STREAM on dynamic table A_DYNAMIC;
| create or replace stream OMNI_DUMP.A_APP.A_EVENT_STREAM on table A_EVENTS append_only = true;
| create or replace stream OMNI_DUMP.A_APP.A_EXTERNAL_STREAM on external table A_EXTERNAL insert_only = true;
| create or replace stream OMNI_DUMP.A_APP.A_FAR_STREAM on table Z_MAPPING append_only = true;
| create or replace stream OMNI_DUMP.A_APP.A_QUOTED_STREAM on table "t.1";
| create or replace stream OMNI_DUMP.A_APP.A_STAGE_STREAM on directory(@Z_FILES);
| create or replace stream OMNI_DUMP.A_APP.A_STREAM on table A_TRANSIENT;
| create or replace stream OMNI_DUMP.A_APP.A_VIEW_STREAM on view A_STREAMED;
| create or replace pipe OMNI_DUMP.A_APP.A_PIPE auto_ingest=false as COPY INTO OMNI_DUMP.Z_BASE.Z_MAPPING FROM @OMNI_DUMP.PUBLIC.Z_STAGE/in FILE_FORMAT = (FORMAT_NAME = 'OMNI_DUMP.Z_BASE.Z_CSV');
| create or replace task OMNI_DUMP.A_APP.A_LAST
| 	warehouse=OMNI_WH
| 	finalize=OMNI_DUMP.A_APP.Z_ROOT
| 	as SELECT 1;
| create or replace task OMNI_DUMP.A_APP.A_LEAF
| 	warehouse=OMNI_WH
| 	COMMENT='after the root'
| 	after OMNI_DUMP.A_APP.Z_ROOT
| 	as BEGIN
|   CALL OMNI_DUMP.A_APP.A_CLEAN(1);
|   INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
| END;
| create or replace task OMNI_DUMP.A_APP.Z_ROOT
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	when SYSTEM$STREAM_HAS_DATA('OMNI_DUMP.A_APP.A_STREAM')
| 	as INSERT INTO OMNI_DUMP.Z_BASE.Z_MAPPING SELECT 'x', WORD FROM OMNI_DUMP.A_APP.A_STREAM;
| create or replace alert OMNI_DUMP.A_APP.A_ALERT
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	if (exists(
| 		SELECT 1 FROM A_APP.A_VIEW
| 	))
| 	then
| 	CALL A_APP.A_CLEAN(2);
| alter schema OMNI_DUMP.A_APP set tag OMNI_DUMP.Z_BASE.Z_TAG='a';
|
| create or replace schema OMNI_DUMP.PUBLIC COMMENT='the default schema';
|
| create or replace transient schema OMNI_DUMP.Z_BASE;
|
| create or replace tag OMNI_DUMP.Z_BASE.Z_TAG  allowed_values  'a' , 'b' COMMENT='a tag'
| ;
| create or replace sequence OMNI_DUMP.Z_BASE.Z_IDS start with 10 increment by 5 order;
| create or replace TRANSIENT TABLE OMNI_DUMP.Z_BASE."Parent" (
| 	ID NUMBER(38,0) NOT NULL autoincrement start 1 increment 1 order,
| 	BORN DATE,
| 	"say ""hi""" VARCHAR(20) COLLATE 'en-ci',
| 	LAST_CHILD NUMBER(38,0),
| 	constraint "Parent_PK" primary key (ID),
| 	constraint "Parent_FK" foreign key (LAST_CHILD) references OMNI_DUMP.A_APP.A_CHILD(ID)
| )COMMENT='it''s OMNI_DUMP.Z_BASE.\"Parent\"; -- not a comment'
| ;
| create or replace TRANSIENT TABLE OMNI_DUMP.Z_BASE.Z_MAPPING (
| 	ROLE_NAME VARCHAR(80),
| 	REGION VARCHAR(20)
| );
| CREATE OR REPLACE FILE FORMAT OMNI_DUMP.Z_BASE.Z_CSV
| 	FIELD_DELIMITER = '|'
| 	SKIP_HEADER = 1
| COMMENT='pipes'
| ;
| CREATE OR REPLACE FUNCTION OMNI_DUMP.Z_BASE.Z_ALLOWED("R" VARCHAR)
| RETURNS BOOLEAN
| LANGUAGE SQL
| COMMENT='reads a table'
| AS ' EXISTS (SELECT 1 FROM OMNI_DUMP.Z_BASE.Z_MAPPING M WHERE M.REGION = R AND ''OMNI_DUMP.Z_BASE.Z_MAPPING'' <> '''') ';
| create or replace authentication policy OMNI_DUMP.Z_BASE.Z_AUTHENTICATION AUTHENTICATION_METHODS=('ALL') CLIENT_TYPES=('ALL') CLIENT_POLICY=() SECURITY_INTEGRATIONS=('ALL') MFA_ENROLLMENT=REQUIRED_PASSWORD_ONLY MFA_POLICY=(ENFORCE_MFA_ON_EXTERNAL_AUTHENTICATION='NONE',ALLOWED_METHODS=('ALL')) PAT_POLICY=(DEFAULT_EXPIRY_IN_DAYS=15,REQUIRE_ROLE_RESTRICTION_FOR_PERSON_USERS=false,NETWORK_POLICY_EVALUATION=ENFORCED_REQUIRED,REQUIRE_ROLE_RESTRICTION_FOR_SERVICE_USERS=true,MAX_EXPIRY_IN_DAYS=365,BLOCKED_ROLES_LIST=()) WORKLOAD_IDENTITY_POLICY=(ALLOWED_AWS_PARTITIONS=('ALL'),ALLOWED_OIDC_ISSUERS=('ALL'),ALLOWED_PROVIDERS=('ALL'),ALLOWED_AZURE_ISSUERS=('ALL'),ALLOWED_AWS_ACCOUNTS=('ALL')) COMMENT='any' ;
| create or replace password policy OMNI_DUMP.Z_BASE.Z_PASSWORD PASSWORD_MIN_LENGTH=12 PASSWORD_MAX_LENGTH=256 PASSWORD_MIN_UPPER_CASE_CHARS=1 PASSWORD_MIN_LOWER_CASE_CHARS=1 PASSWORD_MIN_NUMERIC_CHARS=1 PASSWORD_MIN_SPECIAL_CHARS=0 PASSWORD_MIN_AGE_DAYS=0 PASSWORD_MAX_AGE_DAYS=90 PASSWORD_MAX_RETRIES=5 PASSWORD_LOCKOUT_TIME_MINS=15 PASSWORD_HISTORY=5 COMMENT='long' ;
| create or replace session policy OMNI_DUMP.Z_BASE.Z_SESSION SESSION_IDLE_TIMEOUT_MINS=30 SESSION_UI_IDLE_TIMEOUT_MINS=1080 SESSION_MAX_LIFESPAN_MINS=0 SESSION_UI_MAX_LIFESPAN_MINS=0 ALLOWED_SECONDARY_ROLES=('ALL') BLOCKED_SECONDARY_ROLES=() AGENT_RESTRICTED_SESSION_SCOPE=NULL ;
| create or replace contact OMNI_DUMP.Z_BASE.Z_CONTACT COMMENT='a contact'
| ;
| create or replace schema OMNI_DUMP."mixed Case" with managed access COMMENT='managed';
|
| create or replace TABLE OMNI_DUMP."mixed Case"."t.1" (
| 	"a b" NUMBER(38,0)
| );alter database OMNI_DUMP set tag OMNI_DUMP.Z_BASE.Z_TAG='b';
|
> query
| SELECT TABLE_SCHEMA AS "schema_name", TABLE_NAME AS "name" FROM "OMNI_DUMP".INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE = 'EXTERNAL TABLE' ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "schema_name" "TEXT" "string"
< column "name" "TEXT" "string"
< row
: string
| A_APP
: string
| A_EXTERNAL
> query
| SELECT GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_EXTERNAL"', TRUE)
< result
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_EXTERNAL\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace external table OMNI_DUMP.A_APP.A_EXTERNAL(
| 	C VARCHAR(16777216) AS (CAST(GET(VALUE, 'c1') AS VARCHAR)))
| location=@OMNI_DUMP.PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=Z_BASE.Z_CSV
| ;
> query
| SELECT TABLE_SCHEMA AS "schema_name", TABLE_NAME AS "name" FROM "OMNI_DUMP".INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE = 'MATERIALIZED VIEW' ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "schema_name" "TEXT" "string"
< column "name" "TEXT" "string"
> query
| SHOW TYPES IN DATABASE "OMNI_DUMP"
< result
< column "name" "TEXT" "string"
< column "type" "TEXT" "string"
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: string
| Z_AGE
: string
| NUMBER(3,0)
: time 2026-12-29T05:01:28.622-08:00
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| OMNI_ROLE
: null
> query
| SELECT GET_DDL('TYPE', '"OMNI_DUMP"."Z_BASE"."Z_AGE"', TRUE)
< result
< column "GET_DDL('TYPE', '\"OMNI_DUMP\".\"Z_BASE\".\"Z_AGE\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace TYPE OMNI_DUMP.Z_BASE.Z_AGE as NUMBER(3,0);
> query
| SHOW SEMANTIC VIEWS IN DATABASE "OMNI_DUMP"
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
< row
: time 2026-12-29T05:01:35.956-08:00
: string
| A_SEMANTIC
: string
| OMNI_DUMP
: string
| A_APP
: null
: string
| OMNI_ROLE
: string
| ROLE
: null
: null
: string
| []
: time 2026-12-29T05:01:36.156-08:00
> query
| SELECT GET_DDL('SEMANTIC_VIEW', '"OMNI_DUMP"."A_APP"."A_SEMANTIC"', TRUE)
< result
< column "GET_DDL('SEMANTIC_VIEW', '\"OMNI_DUMP\".\"A_APP\".\"A_SEMANTIC\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace semantic view OMNI_DUMP.A_APP.A_SEMANTIC
| 	tables (
| 		CHILD as OMNI_DUMP.A_APP.A_CHILD primary key (ID)
| 	)
| 	facts (
| 		CHILD.AMT as AMOUNT
| 	)
| 	dimensions (
| 		CHILD.REG as REGION
| 	)
| 	metrics (
| 		CHILD.TOTAL as SUM(CHILD.AMT)
| 	);
> query
| SHOW CORTEX SEARCH SERVICES IN DATABASE "OMNI_DUMP"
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
| SHOW AGENTS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "profile" "TEXT" "string"
< column "is_secure" "TEXT" "string"
< row
: time 2026-12-29T05:01:55.905-08:00
: string
| A_AGENT
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| answers
: null
: string
| false
> query
| SELECT GET_DDL('CORTEX_AGENT', '"OMNI_DUMP"."A_APP"."A_AGENT"', TRUE)
< result
< column "GET_DDL('CORTEX_AGENT', '\"OMNI_DUMP\".\"A_APP\".\"A_AGENT\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace agent OMNI_DUMP.A_APP.A_AGENT
| comment='answers'
| from specification
| $$
| instructions:
|   response: "Read OMNI_DUMP.A_APP.A_CHILD"
| $$;
> exec
| CREATE DATABASE "Omni restored"
< ok - -
> exec
| USE DATABASE "Omni restored";
< ok - -
> exec
|
| -- The stages of the corpus, which TestDumpRestores creates in both databases:
| -- Snowflake states no DDL for a stage, so a dump holds none. They are in PUBLIC,
| -- the one schema a dump does not create.
| CREATE STAGE PUBLIC.Z_STAGE COMMENT = 'files';
< ok - -
> exec
|
| CREATE STAGE PUBLIC.Z_FILES DIRECTORY = (ENABLE = TRUE);
< ok - -
> exec
|
| CREATE STAGE PUBLIC.Z_BUCKET URL = 's3://snowflake-docs/' COMMENT = 'a public bucket';
< ok - -
> exec
|
| create schema A_APP COMMENT='reads Z_BASE; OMNI_DUMP.Z_BASE.PARENT';
< ok - -
> exec
|
| alter schema PUBLIC set COMMENT='the default schema';
< ok - -
> exec
|
| create transient schema Z_BASE;
< ok - -
> exec
|
| create schema "mixed Case" with managed access COMMENT='managed';
< ok - -
> exec
|
| create TYPE Z_BASE.Z_AGE as NUMBER(3,0);
< ok - -
> exec
|
| create tag Z_BASE.Z_TAG  allowed_values  'a' , 'b' COMMENT='a tag';
< ok - -
> exec
|
| CREATE FILE FORMAT Z_BASE.Z_CSV
| 	FIELD_DELIMITER = '|'
| 	SKIP_HEADER = 1
| COMMENT='pipes';
< ok - -
> exec
|
| create sequence Z_BASE.Z_IDS start with 10 increment by 5 order;
< ok - -
> exec
|
| create authentication policy Z_BASE.Z_AUTHENTICATION AUTHENTICATION_METHODS=('ALL') CLIENT_TYPES=('ALL') CLIENT_POLICY=() SECURITY_INTEGRATIONS=('ALL') MFA_ENROLLMENT=REQUIRED_PASSWORD_ONLY MFA_POLICY=(ENFORCE_MFA_ON_EXTERNAL_AUTHENTICATION='NONE',ALLOWED_METHODS=('ALL')) PAT_POLICY=(DEFAULT_EXPIRY_IN_DAYS=15,REQUIRE_ROLE_RESTRICTION_FOR_PERSON_USERS=false,NETWORK_POLICY_EVALUATION=ENFORCED_REQUIRED,REQUIRE_ROLE_RESTRICTION_FOR_SERVICE_USERS=true,MAX_EXPIRY_IN_DAYS=365,BLOCKED_ROLES_LIST=()) WORKLOAD_IDENTITY_POLICY=(ALLOWED_AWS_PARTITIONS=('ALL'),ALLOWED_OIDC_ISSUERS=('ALL'),ALLOWED_PROVIDERS=('ALL'),ALLOWED_AZURE_ISSUERS=('ALL'),ALLOWED_AWS_ACCOUNTS=('ALL')) COMMENT='any';
< ok - -
> exec
|
| create password policy Z_BASE.Z_PASSWORD PASSWORD_MIN_LENGTH=12 PASSWORD_MAX_LENGTH=256 PASSWORD_MIN_UPPER_CASE_CHARS=1 PASSWORD_MIN_LOWER_CASE_CHARS=1 PASSWORD_MIN_NUMERIC_CHARS=1 PASSWORD_MIN_SPECIAL_CHARS=0 PASSWORD_MIN_AGE_DAYS=0 PASSWORD_MAX_AGE_DAYS=90 PASSWORD_MAX_RETRIES=5 PASSWORD_LOCKOUT_TIME_MINS=15 PASSWORD_HISTORY=5 COMMENT='long';
< ok - -
> exec
|
| create session policy Z_BASE.Z_SESSION SESSION_IDLE_TIMEOUT_MINS=30 SESSION_UI_IDLE_TIMEOUT_MINS=1080 SESSION_MAX_LIFESPAN_MINS=0 SESSION_UI_MAX_LIFESPAN_MINS=0 ALLOWED_SECONDARY_ROLES=('ALL') BLOCKED_SECONDARY_ROLES=() AGENT_RESTRICTED_SESSION_SCOPE=NULL;
< ok - -
> exec
|
| create TABLE A_APP.A_CHILD cluster by (REGION)(
| 	ID NUMBER(38,0) NOT NULL DEFAULT Z_BASE.Z_IDS.NEXTVAL COMMENT 'a column comment',
| 	PARENT_ID NUMBER(38,0),
| 	SELF_ID NUMBER(38,0),
| 	REGION VARCHAR(20) WITH TAG (Z_BASE.Z_TAG='a'),
| 	AMOUNT NUMBER(12,2) DEFAULT 1.5,
| 	AGE Z_BASE.Z_AGE,
| 	FLAG BOOLEAN,
| 	SEEN TIMESTAMP_NTZ(3) DEFAULT CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3)),
| 	DATA VARIANT,
| 	constraint A_CHILD_UK unique (PARENT_ID, REGION),
| 	constraint A_CHILD_PK primary key (ID)
| ) WITH TAG (Z_BASE.Z_TAG='b')
| COMMENT='reads the parent';
< ok - -
> exec
|
| create view A_APP.Z_VIEW(
| 	ID,
| 	REGION,
| 	AMOUNT
| ) COMMENT='the first view'
|  as SELECT ID, REGION, AMOUNT FROM A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
| ;
< ok - -
> exec
|
| create view A_APP.A_VIEW(
| 	ID,
| 	REGION
| ) as SELECT V.ID, A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
< ok - -
> exec
|
| CREATE SECURE FUNCTION A_APP.A_ROWS()
| RETURNS TABLE ("ID" NUMBER(38,0))
| LANGUAGE SQL
| AS 'SELECT ID FROM A_APP.A_VIEW';
< ok - -
> exec
|
| CREATE AGGREGATE FUNCTION A_APP.A_SUM("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE PYTHON
| RUNTIME_VERSION = '3.11'
| HANDLER = 'Sum'
| AS '
| class Sum:
|     """OMNI_DUMP.A_APP.A_CHILD"""
|     def __init__(self): self.sum = 0
|     @property
|     def aggregate_state(self): return self.sum
|     def accumulate(self, x): self.sum += x
|     def merge(self, other): self.sum += other
|     def finish(self): return self.sum
| ';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_TWICE("X" VARCHAR, "Y" VARCHAR DEFAULT 'y')
| RETURNS VARCHAR
| LANGUAGE JAVASCRIPT
| AS 'return X + Y + "OMNI_DUMP.A_APP";';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.Z_ONCE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'X';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_TWICE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'A_APP.Z_ONCE(X) * 2';
< ok - -
> exec
|
| create TRANSIENT TABLE Z_BASE.Z_MAPPING (
| 	ROLE_NAME VARCHAR(80),
| 	REGION VARCHAR(20)
| );
< ok - -
> exec
|
| CREATE FUNCTION Z_BASE.Z_ALLOWED("R" VARCHAR)
| RETURNS BOOLEAN
| LANGUAGE SQL
| COMMENT='reads a table'
| AS ' EXISTS (SELECT 1 FROM Z_BASE.Z_MAPPING M WHERE M.REGION = R AND ''OMNI_DUMP.Z_BASE.Z_MAPPING'' <> '''') ';
< ok - -
> exec
|
| CREATE PROCEDURE A_APP.A_CLEAN("DAYS" NUMBER(38,0))
| RETURNS VARCHAR
| LANGUAGE SQL
| EXECUTE AS CALLER
| AS '
| BEGIN
|   -- from OMNI_DUMP.A_APP.A_CHILD;
|   DELETE FROM A_APP.A_CHILD WHERE AMOUNT < :DAYS AND REGION <> ''OMNI_DUMP.A_APP.A_CHILD'';
|   RETURN ''done'';
| END;
| ';
< ok - -
> exec
|
| create TABLE A_APP.A_COUNTED (
| 	FLAG BOOLEAN
| );
< ok - -
> exec
|
| create TRANSIENT TABLE Z_BASE."Parent" (
| 	ID NUMBER(38,0) NOT NULL autoincrement start 1 increment 1 order,
| 	BORN DATE,
| 	"say ""hi""" VARCHAR(20) COLLATE 'en-ci',
| 	LAST_CHILD NUMBER(38,0),
| 	constraint "Parent_PK" primary key (ID)
| )COMMENT='it''s OMNI_DUMP.Z_BASE.\"Parent\"; -- not a comment';
< ok - -
> exec
|
| create dynamic table A_APP.A_DYNAMIC(
| 	ID
| ) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
|  as SELECT ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| create event table A_APP.A_EVENTS;
< ok - -
> exec
|
| create external table A_APP.A_EXTERNAL(
| 	C VARCHAR(16777216) AS (CAST(GET(VALUE, 'c1') AS VARCHAR)))
| location=@PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=Z_BASE.Z_CSV;
< ok - -
> exec
|
| create HYBRID TABLE A_APP.Z_HYBRID (
| 	ID NUMBER(38,0) NOT NULL,
| 	NOTE VARCHAR(10),
| 	primary key (ID),
| 	index NOTE_IDX(NOTE)
| );
< ok - -
> exec
|
| create HYBRID TABLE A_APP.A_HYBRID (
| 	ID NUMBER(38,0) NOT NULL,
| 	Z_ID NUMBER(38,0),
| 	primary key (ID),
| 	foreign key (Z_ID) references A_APP.Z_HYBRID(ID)
| );
< ok - -
> exec
|
| create ICEBERG TABLE A_APP.A_ICEBERG (
| 	ID INT
| )
|  EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
|  ICEBERG_VERSION = 2
|  CATALOG = 'SNOWFLAKE';
< ok - -
> exec
|
| create INTERACTIVE TABLE A_APP.A_INTERACTIVE cluster by (ID)(
| 	ID NUMBER(38,0)
| );
< ok - -
> exec
|
| create TRANSIENT TABLE A_APP.A_TRANSIENT (
| 	WORD VARCHAR(16777216)
| );
< ok - -
> exec
|
| create TABLE "mixed Case"."t.1" (
| 	"a b" NUMBER(38,0)
| );
< ok - -
> exec
|
| create secure view A_APP.A_SECURE(
| 	ONE COMMENT 'first'
| ) as SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */
| ;
< ok - -
> exec
|
| create semantic view A_APP.A_SEMANTIC
| 	tables (
| 		CHILD as A_APP.A_CHILD primary key (ID)
| 	)
| 	facts (
| 		CHILD.AMT as AMOUNT
| 	)
| 	dimensions (
| 		CHILD.REG as REGION
| 	)
| 	metrics (
| 		CHILD.TOTAL as SUM(CHILD.AMT)
| 	);
< ok - -
> exec
|
| create view A_APP.A_STREAMED(
| 	FLAG
| ) as SELECT FLAG FROM A_APP.A_COUNTED;
< ok - -
> exec
|
| create stream A_APP.A_DYNAMIC_STREAM on dynamic table A_APP.A_DYNAMIC;
< ok - -
> exec
|
| create stream A_APP.A_EVENT_STREAM on table A_APP.A_EVENTS append_only = true;
< ok - -
> exec
|
| create stream A_APP.A_EXTERNAL_STREAM on external table A_APP.A_EXTERNAL insert_only = true;
< ok - -
> exec
|
| create stream A_APP.A_FAR_STREAM on table Z_BASE.Z_MAPPING append_only = true comment = 'of another schema';
< ok - -
> exec
|
| create stream A_APP.A_QUOTED_STREAM on table "mixed Case"."t.1" comment = 'it''s \\ "quoted"';
< ok - -
> exec
|
| create stream A_APP.A_STAGE_STREAM on directory(@PUBLIC.Z_FILES);
< ok - -
> exec
|
| create stream A_APP.A_STREAM on table A_APP.A_TRANSIENT;
< ok - -
> exec
|
| create stream A_APP.A_VIEW_STREAM on view A_APP.A_STREAMED;
< ok - -
> exec
|
| execute immediate 'begin
| 	let name := ''"'' || replace(current_database(), ''"'', ''""'') || ''"'';
| 	alter database identifier(:name) set tag Z_BASE.Z_TAG=''b'';
| end';
< ok - -
> exec
|
| alter schema A_APP set tag Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| create agent A_APP.A_AGENT
| comment='answers'
| from specification
| $$
| instructions:
|   response: "Read OMNI_DUMP.A_APP.A_CHILD"
| $$;
< ok - -
> exec
|
| create alert A_APP.A_ALERT
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	if (exists(
| 		SELECT 1 FROM A_APP.A_VIEW
| 	))
| 	then
| 	CALL A_APP.A_CLEAN(2);
< ok - -
> exec
|
| create pipe A_APP.A_PIPE auto_ingest=false as COPY INTO Z_BASE.Z_MAPPING FROM @PUBLIC.Z_STAGE/in FILE_FORMAT = (FORMAT_NAME = 'Z_BASE.Z_CSV');
< ok - -
> exec
|
| create contact Z_BASE.Z_CONTACT COMMENT='a contact';
< ok - -
> exec
|
| create task A_APP.Z_ROOT
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	when SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
| 	as INSERT INTO Z_BASE.Z_MAPPING SELECT 'x', WORD FROM A_APP.A_STREAM;
< ok - -
> exec
|
| create task A_APP.A_LAST
| 	warehouse=OMNI_WH
| 	finalize=A_APP.Z_ROOT
| 	as SELECT 1;
< ok - -
> exec
|
| create task A_APP.A_LEAF
| 	warehouse=OMNI_WH
| 	COMMENT='after the root'
| 	after A_APP.Z_ROOT
| 	as BEGIN
|   CALL A_APP.A_CLEAN(1);
|   INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
| END;
< ok - -
> exec
|
| alter table A_APP.A_CHILD add constraint A_CHILD_FK foreign key (PARENT_ID) references Z_BASE."Parent"(ID);
< ok - -
> exec
|
| alter table A_APP.A_CHILD add constraint A_CHILD_SELF foreign key (SELF_ID) references A_APP.A_CHILD(ID);
< ok - -
> exec
|
| alter table Z_BASE."Parent" add constraint "Parent_FK" foreign key (LAST_CHILD) references A_APP.A_CHILD(ID);
< ok - -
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
| Omni restored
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
| 		FROM "Omni restored".INFORMATION_SCHEMA.SCHEMATA
| 		WHERE LOWER(SCHEMA_NAME) NOT IN ('information_schema')
| 		ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "TEXT" "string"
< row
: string
| A_APP
< row
: string
| PUBLIC
< row
: string
| Z_BASE
< row
: string
| mixed Case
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
| 		FROM "Omni restored".INFORMATION_SCHEMA.COLUMNS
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
| A_APP
: string
| A_CHILD
: string
| ID
: string
| 1
: string
| Omni restored.Z_BASE.Z_IDS.NEXTVAL
: string
| NO
: string
| NUMBER
: string
|
: string
|
: string
| a column comment
: null
: string
| 38
: string
| 0
< row
: string
| A_APP
: string
| A_CHILD
: string
| PARENT_ID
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
| A_APP
: string
| A_CHILD
: string
| SELF_ID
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
| 38
: string
| 0
< row
: string
| A_APP
: string
| A_CHILD
: string
| REGION
: string
| 4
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
| 20
: null
: null
< row
: string
| A_APP
: string
| A_CHILD
: string
| AMOUNT
: string
| 5
: string
| 1.5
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
| A_APP
: string
| A_CHILD
: string
| AGE
: string
| 6
: null
: string
| YES
: string
| "Omni restored".Z_BASE.Z_AGE
: string
|
: string
|
: string
|
: null
: string
| 3
: string
| 0
< row
: string
| A_APP
: string
| A_CHILD
: string
| FLAG
: string
| 7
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
| A_APP
: string
| A_CHILD
: string
| SEEN
: string
| 8
: string
| CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3))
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
| A_APP
: string
| A_CHILD
: string
| DATA
: string
| 9
: null
: string
| YES
: string
| VARIANT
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
| A_APP
: string
| A_COUNTED
: string
| FLAG
: string
| 1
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
| A_APP
: string
| A_DYNAMIC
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
| A_APP
: string
| A_EVENTS
: string
| TIMESTAMP
: string
| 1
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
| timestamp when event record was added
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| START_TIMESTAMP
: string
| 2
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
| event period starting timestamp for metrics and spans
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| OBSERVED_TIMESTAMP
: string
| 3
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
| used when capturing logs that do not have an accompanying timestamp
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| TRACE
: string
| 4
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| tracing context
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RESOURCE
: string
| 5
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| for future use
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RESOURCE_ATTRIBUTES
: string
| 6
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| attributes that identify the source of an event
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| SCOPE
: string
| 7
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| scope for signals
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| SCOPE_ATTRIBUTES
: string
| 8
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| for future use
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RECORD_TYPE
: string
| 9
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
| type of the value in the RECORD field
: string
| 16777216
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RECORD
: string
| 10
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| fixed fields for each signal type
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| RECORD_ATTRIBUTES
: string
| 11
: null
: string
| YES
: string
| OBJECT
: string
|
: string
|
: string
| variable attributes for each signal type
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| VALUE
: string
| 12
: null
: string
| YES
: string
| VARIANT
: string
|
: string
|
: string
| primary event value
: null
: null
: null
< row
: string
| A_APP
: string
| A_EVENTS
: string
| EXEMPLARS
: string
| 13
: null
: string
| YES
: string
| ARRAY
: string
|
: string
|
: string
| exemplars for metrics
: null
: null
: null
< row
: string
| A_APP
: string
| A_EXTERNAL
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
< row
: string
| A_APP
: string
| A_EXTERNAL
: string
| C
: string
| 2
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
| 16777216
: null
: null
< row
: string
| A_APP
: string
| A_HYBRID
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
| A_APP
: string
| A_HYBRID
: string
| Z_ID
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
| A_APP
: string
| A_ICEBERG
: string
| ID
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
| 10
: string
| 0
< row
: string
| A_APP
: string
| A_INTERACTIVE
: string
| ID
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
| A_APP
: string
| A_SECURE
: string
| ONE
: string
| 1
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
| first
: string
| 24
: null
: null
< row
: string
| A_APP
: string
| A_STREAMED
: string
| FLAG
: string
| 1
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
| A_APP
: string
| A_TRANSIENT
: string
| WORD
: string
| 1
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
| 16777216
: null
: null
< row
: string
| A_APP
: string
| A_VIEW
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
| A_APP
: string
| A_VIEW
: string
| REGION
: string
| 2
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
| 20
: null
: null
< row
: string
| A_APP
: string
| Z_HYBRID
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
| A_APP
: string
| Z_HYBRID
: string
| NOTE
: string
| 2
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
| 10
: null
: null
< row
: string
| A_APP
: string
| Z_VIEW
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
| A_APP
: string
| Z_VIEW
: string
| REGION
: string
| 2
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
| 20
: null
: null
< row
: string
| A_APP
: string
| Z_VIEW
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
| Z_BASE
: string
| Parent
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
| Z_BASE
: string
| Parent
: string
| BORN
: string
| 2
: null
: string
| YES
: string
| DATE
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
| Z_BASE
: string
| Parent
: string
| say "hi"
: string
| 3
: null
: string
| YES
: string
| TEXT
: string
|
: string
| en-ci
: string
|
: string
| 20
: null
: null
< row
: string
| Z_BASE
: string
| Parent
: string
| LAST_CHILD
: string
| 4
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
| Z_BASE
: string
| Z_MAPPING
: string
| ROLE_NAME
: string
| 1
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
| Z_BASE
: string
| Z_MAPPING
: string
| REGION
: string
| 2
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
| 20
: null
: null
< row
: string
| mixed Case
: string
| t.1
: string
| a b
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
| 		FROM "Omni restored".INFORMATION_SCHEMA.TABLES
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
| A_APP
: string
| A_CHILD
: string
| 0
: string
| 0
: string
| reads the parent
< row
: string
| A_APP
: string
| A_COUNTED
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_DYNAMIC
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_HYBRID
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_ICEBERG
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_TRANSIENT
: string
| 0
: string
| 0
: string
|
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| 0
: string
| 0
: string
|
< row
: string
| Z_BASE
: string
| Parent
: string
| 0
: string
| 0
: string
| it's OMNI_DUMP.Z_BASE."Parent"; -- not a comment
< row
: string
| Z_BASE
: string
| Z_MAPPING
: string
| 0
: string
| 0
: string
|
< row
: string
| mixed Case
: string
| t.1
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
| 		FROM "Omni restored".INFORMATION_SCHEMA.VIEWS
| 		WHERE LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< row
: string
| A_APP
: string
| A_SECURE
: string
|
< row
: string
| A_APP
: string
| A_STREAMED
: string
|
< row
: string
| A_APP
: string
| A_VIEW
: string
|
< row
: string
| A_APP
: string
| Z_VIEW
: string
| the first view
> query
| SHOW STREAMS IN DATABASE "Omni restored"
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
: time 2026-12-29T05:02:26.364-08:00
: string
| A_DYNAMIC_STREAM
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| "Omni restored".A_APP.A_DYNAMIC
: string
| Dynamic Table
: string
| "Omni restored".A_APP.A_DYNAMIC
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:02:26.364-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:02:26.594-08:00
: string
| A_EVENT_STREAM
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| "Omni restored".A_APP.A_EVENTS
: string
| Table
: string
| "Omni restored".A_APP.A_EVENTS
: string
| DELTA
: string
| false
: string
| APPEND_ONLY
: time 2027-01-12T05:02:26.594-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:02:26.984-08:00
: string
| A_EXTERNAL_STREAM
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| "Omni restored".A_APP.A_EXTERNAL
: string
| External Table
: string
| "Omni restored".A_APP.A_EXTERNAL
: string
| DELTA
: string
| false
: string
| INSERT_ONLY
: time 2027-01-12T05:02:26.984-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:02:27.43-08:00
: string
| A_FAR_STREAM
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| of another schema
: string
| "Omni restored".Z_BASE.Z_MAPPING
: string
| Table
: string
| "Omni restored".Z_BASE.Z_MAPPING
: string
| DELTA
: string
| false
: string
| APPEND_ONLY
: time 2027-01-12T05:02:27.43-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:02:27.922-08:00
: string
| A_QUOTED_STREAM
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| it's \ "quoted"
: string
| "Omni restored"."mixed Case"."t.1"
: string
| Table
: string
| "Omni restored"."mixed Case"."t.1"
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:02:27.922-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:02:28.367-08:00
: string
| A_STAGE_STREAM
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| "Omni restored".PUBLIC.Z_FILES
: string
| Stage
: string
| "Omni restored".PUBLIC.Z_FILES
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:02:08.276-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:02:28.806-08:00
: string
| A_STREAM
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| "Omni restored".A_APP.A_TRANSIENT
: string
| Table
: string
| "Omni restored".A_APP.A_TRANSIENT
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:02:28.806-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-29T05:02:29.723-08:00
: string
| A_VIEW_STREAM
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| "Omni restored".A_APP.A_STREAMED
: string
| View
: string
| "Omni restored".A_APP.A_COUNTED
: string
| DELTA
: string
| false
: string
| DEFAULT
: time 2027-01-12T05:02:29.723-08:00
: string
| N/A
: string
| ROLE
> query
| SHOW TASKS IN DATABASE "Omni restored"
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
: time 2026-12-29T05:02:32.591-08:00
: string
| A_LAST
: string
| 01c9650e-21f1-2f40-0000-00000000274a
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| OMNI_WH
: null
: string
| []
: string
| suspended
: string
| SELECT 1
: null
: string
| null
: string
| null
: null
: null
: string
| ROLE
: null
: string
| {"FinalizedRootTask":"\"Omni restored\".A_APP.Z_ROOT","Predecessors":[]}
: null
: string
| null
: null
: null
: null
: null
: string
| OMNI_RECORD
< row
: time 2026-12-29T05:02:32.753-08:00
: string
| A_LEAF
: string
| 01c9650e-2815-c3e6-0000-000000002709
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| after the root
: string
| OMNI_WH
: null
: string
| [
|   "\"Omni restored\".A_APP.Z_ROOT"
| ]
: string
| suspended
: string
| BEGIN
|   CALL A_APP.A_CLEAN(1);
|   INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
| END
: null
: string
| null
: string
| null
: null
: null
: string
| ROLE
: null
: string
| {"Predecessors":["\"Omni restored\".A_APP.Z_ROOT"]}
: null
: string
| null
: null
: null
: null
: null
: string
| OMNI_RECORD
< row
: time 2026-12-29T05:02:32.456-08:00
: string
| Z_ROOT
: string
| 01c9650e-dde2-459e-0000-000000002689
: string
| Omni restored
: string
| A_APP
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
| INSERT INTO Z_BASE.Z_MAPPING SELECT 'x', WORD FROM A_APP.A_STREAM
: string
| SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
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
| {"Predecessors":[],"FinalizerTask":"\"Omni restored\".A_APP.A_LAST"}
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
| SELECT GET_DDL('DATABASE', '"Omni restored"', TRUE)
< result
< column "GET_DDL('DATABASE', '\"OMNI RESTORED\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace database "Omni restored";
|
| create or replace schema "Omni restored".A_APP COMMENT='reads Z_BASE; OMNI_DUMP.Z_BASE.PARENT';
|
| create or replace TABLE "Omni restored".A_APP.A_CHILD cluster by (REGION)(
| 	ID NUMBER(38,0) NOT NULL DEFAULT "Omni restored".Z_BASE.Z_IDS.NEXTVAL COMMENT 'a column comment',
| 	PARENT_ID NUMBER(38,0),
| 	SELF_ID NUMBER(38,0),
| 	REGION VARCHAR(20) WITH TAG ("Omni restored".Z_BASE.Z_TAG='a'),
| 	AMOUNT NUMBER(12,2) DEFAULT 1.5,
| 	AGE "Omni restored".Z_BASE.Z_AGE,
| 	FLAG BOOLEAN,
| 	SEEN TIMESTAMP_NTZ(3) DEFAULT CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3)),
| 	DATA VARIANT,
| 	constraint A_CHILD_UK unique (PARENT_ID, REGION),
| 	constraint A_CHILD_PK primary key (ID),
| 	constraint A_CHILD_FK foreign key (PARENT_ID) references "Omni restored".Z_BASE."Parent"(ID),
| 	constraint A_CHILD_SELF foreign key (SELF_ID) references "Omni restored".A_APP.A_CHILD(ID)
| ) WITH TAG ("Omni restored".Z_BASE.Z_TAG='b')
| COMMENT='reads the parent'
| ;
| create or replace TABLE "Omni restored".A_APP.A_COUNTED (
| 	FLAG BOOLEAN
| );
| create or replace dynamic table "Omni restored".A_APP.A_DYNAMIC(
| 	ID
| ) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
|  as SELECT ID FROM Z_BASE."Parent";
| create or replace event table "Omni restored".A_APP.A_EVENTS;
| create or replace HYBRID TABLE "Omni restored".A_APP.A_HYBRID (
| 	ID NUMBER(38,0) NOT NULL,
| 	Z_ID NUMBER(38,0),
| 	primary key (ID),
| 	foreign key (Z_ID) references "Omni restored".A_APP.Z_HYBRID(ID)
| );
| create or replace ICEBERG TABLE "Omni restored".A_APP.A_ICEBERG (
| 	ID INT
| )
|  EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
|  ICEBERG_VERSION = 2
|  CATALOG = 'SNOWFLAKE';
| create or replace INTERACTIVE TABLE "Omni restored".A_APP.A_INTERACTIVE cluster by (ID)(
| 	ID NUMBER(38,0)
| );
| create or replace TRANSIENT TABLE "Omni restored".A_APP.A_TRANSIENT (
| 	WORD VARCHAR(16777216)
| );
| create or replace HYBRID TABLE "Omni restored".A_APP.Z_HYBRID (
| 	ID NUMBER(38,0) NOT NULL,
| 	NOTE VARCHAR(10),
| 	primary key (ID),
| 	index NOTE_IDX(NOTE)
| );
| create or replace secure view "Omni restored".A_APP.A_SECURE(
| 	ONE COMMENT 'first'
| ) as SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */
| ;
| create or replace view "Omni restored".A_APP.A_STREAMED(
| 	FLAG
| ) as SELECT FLAG FROM A_APP.A_COUNTED;
| create or replace view "Omni restored".A_APP.A_VIEW(
| 	ID,
| 	REGION
| ) as SELECT V.ID, A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
| create or replace view "Omni restored".A_APP.Z_VIEW(
| 	ID,
| 	REGION,
| 	AMOUNT
| ) COMMENT='the first view'
|  as SELECT ID, REGION, AMOUNT FROM A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
| ;
| CREATE OR REPLACE PROCEDURE "Omni restored".A_APP.A_CLEAN("DAYS" NUMBER(38,0))
| RETURNS VARCHAR
| LANGUAGE SQL
| EXECUTE AS CALLER
| AS '
| BEGIN
|   -- from OMNI_DUMP.A_APP.A_CHILD;
|   DELETE FROM A_APP.A_CHILD WHERE AMOUNT < :DAYS AND REGION <> ''OMNI_DUMP.A_APP.A_CHILD'';
|   RETURN ''done'';
| END;
| ';
| CREATE OR REPLACE SECURE FUNCTION "Omni restored".A_APP.A_ROWS()
| RETURNS TABLE ("ID" NUMBER(38,0))
| LANGUAGE SQL
| AS 'SELECT ID FROM A_APP.A_VIEW';
| CREATE OR REPLACE AGGREGATE FUNCTION "Omni restored".A_APP.A_SUM("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE PYTHON
| RUNTIME_VERSION = '3.11'
| HANDLER = 'Sum'
| AS '
| class Sum:
|     """OMNI_DUMP.A_APP.A_CHILD"""
|     def __init__(self): self.sum = 0
|     @property
|     def aggregate_state(self): return self.sum
|     def accumulate(self, x): self.sum += x
|     def merge(self, other): self.sum += other
|     def finish(self): return self.sum
| ';
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_TWICE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'A_APP.Z_ONCE(X) * 2';
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_TWICE("X" VARCHAR, "Y" VARCHAR DEFAULT 'y')
| RETURNS VARCHAR
| LANGUAGE JAVASCRIPT
| AS 'return X + Y + "OMNI_DUMP.A_APP";';
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.Z_ONCE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'X';
| create or replace stream "Omni restored".A_APP.A_DYNAMIC_STREAM on dynamic table A_DYNAMIC;
| create or replace stream "Omni restored".A_APP.A_EVENT_STREAM on table A_EVENTS append_only = true;
| create or replace stream "Omni restored".A_APP.A_EXTERNAL_STREAM on external table A_EXTERNAL insert_only = true;
| create or replace stream "Omni restored".A_APP.A_FAR_STREAM on table Z_MAPPING append_only = true;
| create or replace stream "Omni restored".A_APP.A_QUOTED_STREAM on table "t.1";
| create or replace stream "Omni restored".A_APP.A_STAGE_STREAM on directory(@Z_FILES);
| create or replace stream "Omni restored".A_APP.A_STREAM on table A_TRANSIENT;
| create or replace stream "Omni restored".A_APP.A_VIEW_STREAM on view A_STREAMED;
| create or replace pipe "Omni restored".A_APP.A_PIPE auto_ingest=false as COPY INTO Z_BASE.Z_MAPPING FROM @PUBLIC.Z_STAGE/in FILE_FORMAT = (FORMAT_NAME = 'Z_BASE.Z_CSV');
| create or replace task "Omni restored".A_APP.A_LAST
| 	warehouse=OMNI_WH
| 	finalize="Omni restored".A_APP.Z_ROOT
| 	as SELECT 1;
| create or replace task "Omni restored".A_APP.A_LEAF
| 	warehouse=OMNI_WH
| 	COMMENT='after the root'
| 	after "Omni restored".A_APP.Z_ROOT
| 	as BEGIN
|   CALL A_APP.A_CLEAN(1);
|   INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
| END;
| create or replace task "Omni restored".A_APP.Z_ROOT
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	when SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
| 	as INSERT INTO Z_BASE.Z_MAPPING SELECT 'x', WORD FROM A_APP.A_STREAM;
| create or replace alert "Omni restored".A_APP.A_ALERT
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	if (exists(
| 		SELECT 1 FROM A_APP.A_VIEW
| 	))
| 	then
| 	CALL A_APP.A_CLEAN(2);
| alter schema "Omni restored".A_APP set tag "Omni restored".Z_BASE.Z_TAG='a';
|
| create or replace schema "Omni restored".PUBLIC COMMENT='the default schema';
|
| create or replace transient schema "Omni restored".Z_BASE;
|
| create or replace tag "Omni restored".Z_BASE.Z_TAG  allowed_values  'a' , 'b' COMMENT='a tag'
| ;
| create or replace sequence "Omni restored".Z_BASE.Z_IDS start with 10 increment by 5 order;
| create or replace TRANSIENT TABLE "Omni restored".Z_BASE."Parent" (
| 	ID NUMBER(38,0) NOT NULL autoincrement start 1 increment 1 order,
| 	BORN DATE,
| 	"say ""hi""" VARCHAR(20) COLLATE 'en-ci',
| 	LAST_CHILD NUMBER(38,0),
| 	constraint "Parent_PK" primary key (ID),
| 	constraint "Parent_FK" foreign key (LAST_CHILD) references "Omni restored".A_APP.A_CHILD(ID)
| )COMMENT='it''s OMNI_DUMP.Z_BASE.\"Parent\"; -- not a comment'
| ;
| create or replace TRANSIENT TABLE "Omni restored".Z_BASE.Z_MAPPING (
| 	ROLE_NAME VARCHAR(80),
| 	REGION VARCHAR(20)
| );
| CREATE OR REPLACE FILE FORMAT "Omni restored".Z_BASE.Z_CSV
| 	FIELD_DELIMITER = '|'
| 	SKIP_HEADER = 1
| COMMENT='pipes'
| ;
| CREATE OR REPLACE FUNCTION "Omni restored".Z_BASE.Z_ALLOWED("R" VARCHAR)
| RETURNS BOOLEAN
| LANGUAGE SQL
| COMMENT='reads a table'
| AS ' EXISTS (SELECT 1 FROM Z_BASE.Z_MAPPING M WHERE M.REGION = R AND ''OMNI_DUMP.Z_BASE.Z_MAPPING'' <> '''') ';
| create or replace authentication policy "Omni restored".Z_BASE.Z_AUTHENTICATION AUTHENTICATION_METHODS=('ALL') CLIENT_TYPES=('ALL') CLIENT_POLICY=() SECURITY_INTEGRATIONS=('ALL') MFA_ENROLLMENT=REQUIRED_PASSWORD_ONLY MFA_POLICY=(ENFORCE_MFA_ON_EXTERNAL_AUTHENTICATION='NONE',ALLOWED_METHODS=('ALL')) PAT_POLICY=(DEFAULT_EXPIRY_IN_DAYS=15,REQUIRE_ROLE_RESTRICTION_FOR_PERSON_USERS=false,NETWORK_POLICY_EVALUATION=ENFORCED_REQUIRED,REQUIRE_ROLE_RESTRICTION_FOR_SERVICE_USERS=true,MAX_EXPIRY_IN_DAYS=365,BLOCKED_ROLES_LIST=()) WORKLOAD_IDENTITY_POLICY=(ALLOWED_AWS_PARTITIONS=('ALL'),ALLOWED_OIDC_ISSUERS=('ALL'),ALLOWED_PROVIDERS=('ALL'),ALLOWED_AZURE_ISSUERS=('ALL'),ALLOWED_AWS_ACCOUNTS=('ALL')) COMMENT='any' ;
| create or replace password policy "Omni restored".Z_BASE.Z_PASSWORD PASSWORD_MIN_LENGTH=12 PASSWORD_MAX_LENGTH=256 PASSWORD_MIN_UPPER_CASE_CHARS=1 PASSWORD_MIN_LOWER_CASE_CHARS=1 PASSWORD_MIN_NUMERIC_CHARS=1 PASSWORD_MIN_SPECIAL_CHARS=0 PASSWORD_MIN_AGE_DAYS=0 PASSWORD_MAX_AGE_DAYS=90 PASSWORD_MAX_RETRIES=5 PASSWORD_LOCKOUT_TIME_MINS=15 PASSWORD_HISTORY=5 COMMENT='long' ;
| create or replace session policy "Omni restored".Z_BASE.Z_SESSION SESSION_IDLE_TIMEOUT_MINS=30 SESSION_UI_IDLE_TIMEOUT_MINS=1080 SESSION_MAX_LIFESPAN_MINS=0 SESSION_UI_MAX_LIFESPAN_MINS=0 ALLOWED_SECONDARY_ROLES=('ALL') BLOCKED_SECONDARY_ROLES=() AGENT_RESTRICTED_SESSION_SCOPE=NULL ;
| create or replace contact "Omni restored".Z_BASE.Z_CONTACT COMMENT='a contact'
| ;
| create or replace schema "Omni restored"."mixed Case" with managed access COMMENT='managed';
|
| create or replace TABLE "Omni restored"."mixed Case"."t.1" (
| 	"a b" NUMBER(38,0)
| );alter database "Omni restored" set tag "Omni restored".Z_BASE.Z_TAG='b';
|
> query
| SELECT TABLE_SCHEMA AS "schema_name", TABLE_NAME AS "name" FROM "Omni restored".INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE = 'EXTERNAL TABLE' ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "schema_name" "TEXT" "string"
< column "name" "TEXT" "string"
< row
: string
| A_APP
: string
| A_EXTERNAL
> query
| SELECT GET_DDL('TABLE', '"Omni restored"."A_APP"."A_EXTERNAL"', TRUE)
< result
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_EXTERNAL\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace external table "Omni restored".A_APP.A_EXTERNAL(
| 	C VARCHAR(16777216) AS (CAST(GET(VALUE, 'c1') AS VARCHAR)))
| location=@"Omni restored".PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=Z_BASE.Z_CSV
| ;
> query
| SELECT TABLE_SCHEMA AS "schema_name", TABLE_NAME AS "name" FROM "Omni restored".INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE = 'MATERIALIZED VIEW' ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "schema_name" "TEXT" "string"
< column "name" "TEXT" "string"
> query
| SHOW TYPES IN DATABASE "Omni restored"
< result
< column "name" "TEXT" "string"
< column "type" "TEXT" "string"
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: string
| Z_AGE
: string
| NUMBER(3,0)
: time 2026-12-29T05:02:09.666-08:00
: string
| Omni restored
: string
| Z_BASE
: string
| OMNI_ROLE
: null
> query
| SELECT GET_DDL('TYPE', '"Omni restored"."Z_BASE"."Z_AGE"', TRUE)
< result
< column "GET_DDL('TYPE', '\"OMNI RESTORED\".\"Z_BASE\".\"Z_AGE\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace TYPE "Omni restored".Z_BASE.Z_AGE as NUMBER(3,0);
> query
| SHOW SEMANTIC VIEWS IN DATABASE "Omni restored"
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
< row
: time 2026-12-29T05:02:25.137-08:00
: string
| A_SEMANTIC
: string
| Omni restored
: string
| A_APP
: null
: string
| OMNI_ROLE
: string
| ROLE
: null
: null
: string
| []
: time 2026-12-29T05:02:25.949-08:00
> query
| SELECT GET_DDL('SEMANTIC_VIEW', '"Omni restored"."A_APP"."A_SEMANTIC"', TRUE)
< result
< column "GET_DDL('SEMANTIC_VIEW', '\"OMNI RESTORED\".\"A_APP\".\"A_SEMANTIC\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace semantic view "Omni restored".A_APP.A_SEMANTIC
| 	tables (
| 		CHILD as "Omni restored".A_APP.A_CHILD primary key (ID)
| 	)
| 	facts (
| 		CHILD.AMT as AMOUNT
| 	)
| 	dimensions (
| 		CHILD.REG as REGION
| 	)
| 	metrics (
| 		CHILD.TOTAL as SUM(CHILD.AMT)
| 	);
> query
| SHOW CORTEX SEARCH SERVICES IN DATABASE "Omni restored"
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
| SHOW AGENTS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "profile" "TEXT" "string"
< column "is_secure" "TEXT" "string"
< row
: time 2026-12-29T05:02:30.876-08:00
: string
| A_AGENT
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| answers
: null
: string
| false
> query
| SELECT GET_DDL('CORTEX_AGENT', '"Omni restored"."A_APP"."A_AGENT"', TRUE)
< result
< column "GET_DDL('CORTEX_AGENT', '\"OMNI RESTORED\".\"A_APP\".\"A_AGENT\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace agent "Omni restored".A_APP.A_AGENT
| comment='answers'
| from specification
| $$
| instructions:
|   response: "Read OMNI_DUMP.A_APP.A_CHILD"
| $$;
> exec
| DROP DATABASE "Omni restored"
< ok - -
> exec
| DROP DATABASE "OMNI_DUMP"
< ok - -
