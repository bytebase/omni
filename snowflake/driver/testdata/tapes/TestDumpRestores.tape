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
| -- What TestDumpRestores creates in OMNI_DUMP: every kind of object a dump holds
| -- and a Standard Edition account can create. Names run against dependencies: what
| -- is read sorts after what reads it. A streamlit is not here: Snowflake runs the
| -- statement it states only when the app's files are there.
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
| CREATE STAGE Z_BASE.A_OPTIONS FILE_FORMAT = (TYPE = CSV FIELD_DELIMITER = '\t' SKIP_HEADER = 2 NULL_IF = ('', 'x''y')) COPY_OPTIONS = (ON_ERROR = CONTINUE)
|   ENCRYPTION = (TYPE = 'SNOWFLAKE_SSE') DIRECTORY = (ENABLE = TRUE);
< ok - -
> exec
|
| CREATE STAGE A_APP.A_JSON_FILES FILE_FORMAT = (TYPE = JSON STRIP_OUTER_ARRAY = TRUE) COPY_OPTIONS = (SIZE_LIMIT = 100);
< ok - -
> exec
|
| CREATE STAGE A_APP.A_LISTS FILE_FORMAT = (TYPE = CSV NULL_IF = ('a, b', 'c]', '\\N'));
< ok - -
> exec
|
| CREATE STAGE A_APP.A_EMPTY FILE_FORMAT = (TYPE = CSV NULL_IF = (''));
< ok - -
> exec
|
| CREATE STAGE A_APP.A_NAMED FILE_FORMAT = (FORMAT_NAME = 'Z_BASE.Z_CSV');
< ok - -
> exec
|
| CREATE FILE FORMAT A_APP.A_JSON TYPE = JSON NULL_IF = ('a\\b', 'c') STRIP_OUTER_ARRAY = TRUE;
< ok - -
> exec
|
| CREATE FILE FORMAT A_APP.A_PARQUET TYPE = PARQUET NULL_IF = ();
< ok - -
> exec
|
| CREATE FILE FORMAT A_APP.A_XML TYPE = XML;
< ok - -
> exec
|
| CREATE TYPE "mixed Case"."my type" AS VARCHAR(5) COMMENT = 'quoted';
< ok - -
> exec
|
| CREATE SEQUENCE "mixed Case"."my seq" NOORDER;
< ok - -
> exec
|
| CREATE SCHEMA A_SET DATA_RETENTION_TIME_IN_DAYS = 0 DEFAULT_DDL_COLLATION = 'en-ci';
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
| CREATE TABLE A_SET.A_COLLATED (S VARCHAR);
< ok - -
> exec
|
| CREATE TABLE A_APP.A_TYPES (
|   V VECTOR(FLOAT, 3), A ARRAY(INT), M MAP(VARCHAR, INT), O OBJECT(X INT, Y VARCHAR), SA ARRAY, SO OBJECT, B BINARY(10), T TIME(3), C CHAR(3), F FLOAT,
|   G GEOGRAPHY, GM GEOMETRY, L TIMESTAMP_LTZ(6), TZ TIMESTAMP_TZ, D DECFLOAT, U UUID, S VARCHAR DEFAULT 'it''s.NEXTVAL', N NUMBER(5) DEFAULT -3,
|   MINE "mixed Case"."my type", VC NUMBER(10,2) AS (F::NUMBER(10,2)) COMMENT 'virtual', Q INT DEFAULT "mixed Case"."my seq".NEXTVAL, K INT IDENTITY(5, 2) NOORDER
| );
< ok - -
> exec
|
| CREATE TABLE A_APP.A_INTERVALS (Y INTERVAL YEAR TO MONTH, D INTERVAL DAY(3) TO SECOND(2), S INTERVAL SECOND(4,1), YE INTERVAL YEAR(3));
< ok - -
> exec
|
| CREATE TABLE A_APP.A_SELECTED AS SELECT V, A, M, O, SA, T, B FROM A_APP.A_TYPES;
< ok - -
> exec
|
| CREATE TABLE A_APP.A_NESTED (
|   O OBJECT("a b" INT, "it""s, x" VARCHAR(3), LOW ARRAY(NUMBER(5,2))), A ARRAY("mixed Case"."my type"), M MAP(INT, OBJECT(X TIME(3), F FLOAT, D DATE)), V VECTOR(INT, 4),
|   NO_KEYS OBJECT(), LISTED ARRAY(OBJECT()), ANY_KEYS ARRAY(OBJECT)
| );
< ok - -
> exec
|
| CREATE TABLE A_APP.A_KEYS (
|   A INT, B INT, C INT, "d e" INT,
|   UNIQUE (C, "d e"), UNIQUE (A), PRIMARY KEY (B) RELY, CONSTRAINT A_NAMED UNIQUE (B, A) RELY COMMENT 'a key',
|   CONSTRAINT A_CHECK CHECK (A > 0), CHECK (B < 10),
|   CONSTRAINT A_FAR FOREIGN KEY (A) REFERENCES Z_BASE."Parent" (ID) RELY, FOREIGN KEY (C) REFERENCES A_APP.A_KEYS (B)
| );
< ok - -
> exec
|
| CREATE TABLE A_APP.A_OPTIONS (ID INT, S VARCHAR) CLUSTER BY (ID, SUBSTR(S, 1, 2)) DATA_RETENTION_TIME_IN_DAYS = 0 CHANGE_TRACKING = TRUE ENABLE_SCHEMA_EVOLUTION = TRUE ERROR_LOGGING = TRUE ROW_TIMESTAMP = TRUE;
< ok - -
> exec
|
| CREATE TABLE A_APP.A_AUTO (ID INT) CLUSTER BY AUTO;
< ok - -
> exec
|
| CREATE TABLE A_APP.A_TAGGED (ONLY_ONE INT WITH TAG (Z_BASE.Z_TAG = 'a')) WITH TAG (Z_BASE.Z_TAG = 'b');
< ok - -
> exec
|
| CREATE TABLE A_APP."NEXTVAL" (ID INT);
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
| CREATE RECURSIVE VIEW A_APP.A_RECURSIVE (N) AS SELECT 1 UNION ALL SELECT N + 1 FROM A_RECURSIVE WHERE N < 3;
< ok - -
> exec
|
| CREATE VIEW A_APP.A_CHANGED COMMENT = 'x as y' AS WITH Q AS (SELECT ID AS I FROM OMNI_DUMP.A_APP."NEXTVAL") SELECT I AS "as" FROM Q;
< ok - -
> exec
|
| ALTER VIEW A_APP.A_CHANGED SET SECURE;
< ok - -
> exec
|
| ALTER VIEW A_APP.A_CHANGED SET CHANGE_TRACKING = TRUE;
< ok - -
> exec
|
| ALTER VIEW A_APP.A_CHANGED MODIFY COLUMN "as" SET TAG Z_BASE.Z_TAG = 'b';
< ok - -
> exec
|
| ALTER VIEW A_APP.A_CHANGED SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER VIEW A_APP.A_CHANGED RENAME TO A_APP.A_RENAMED;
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
| CREATE DYNAMIC TABLE A_APP.A_CLUSTERED ("a b" COMMENT 'it''s', REGION) TARGET_LAG = '7 days' WAREHOUSE = OMNI_WH REFRESH_MODE = FULL INITIALIZE = ON_SCHEDULE CLUSTER BY (REGION)
|   DATA_RETENTION_TIME_IN_DAYS = 0 COMMENT = 'x as y' AS WITH Q AS (SELECT ID, REGION FROM OMNI_DUMP.A_APP.A_CHILD) SELECT ID, REGION FROM Q -- OMNI_DUMP.A_APP.A_CHILD;
| ;
< ok - -
> exec
|
| ALTER TABLE A_APP.A_CLUSTERED ADD PRIMARY KEY ("a b");
< ok - -
> exec
|
| -- Snowflake derives a key from its GROUP BY.
| CREATE DYNAMIC TABLE A_APP.A_GROUPED TARGET_LAG = '7 days' WAREHOUSE = OMNI_WH INITIALIZE = ON_SCHEDULE AS SELECT REGION, COUNT(*) AS N FROM A_APP.A_CHILD GROUP BY REGION;
< ok - -
> exec
|
| CREATE TRANSIENT DYNAMIC TABLE A_APP.A_FROZEN TARGET_LAG = DOWNSTREAM WAREHOUSE = OMNI_WH INITIALIZATION_WAREHOUSE = OMNI_WH INITIALIZE = ON_SCHEDULE FROZEN WHERE (ID < 0) AS SELECT ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| CREATE DYNAMIC TABLE A_APP.A_TYPED (ID NUMBER(5,0) NOT NULL COMMENT 'short', REGION, AMOUNT VARCHAR(40) COLLATE 'en-ci') TARGET_LAG = '7 days' WAREHOUSE = OMNI_WH INITIALIZE = ON_SCHEDULE REQUIRE USER AS SELECT ID, REGION, AMOUNT::VARCHAR FROM A_APP.A_CHILD;
< ok - -
> exec
|
| CREATE INTERACTIVE TABLE A_APP.A_TYPED_SERVED (ID NUMBER(5,0), R) CLUSTER BY (ID) TARGET_LAG = '7 days' WAREHOUSE = OMNI_WH AS SELECT ID, REGION FROM A_APP.A_CHILD;
< ok - -
> exec
|
| CREATE DYNAMIC ICEBERG TABLE A_APP.A_TYPED_LAKE (ID INT NOT NULL) PARTITION BY (ID) TARGET_LAG = '7 days' WAREHOUSE = OMNI_WH INITIALIZE = ON_SCHEDULE EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED' CATALOG = 'SNOWFLAKE' AS SELECT ID::INT AS ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| CREATE DYNAMIC TABLE A_APP.A_UNSCHEDULED WAREHOUSE = OMNI_WH SCHEDULER = DISABLE INITIALIZE = ON_SCHEDULE AS SELECT ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| CREATE DYNAMIC ICEBERG TABLE A_APP.A_DYNAMIC_ICEBERG TARGET_LAG = '7 days' WAREHOUSE = OMNI_WH INITIALIZE = ON_SCHEDULE EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED' CATALOG = 'SNOWFLAKE' AS SELECT ID::INT AS ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| CREATE ICEBERG TABLE A_APP.Z_LAKE (ID INT, L LONG, D DECIMAL(12,2), S STRING NOT NULL COMMENT 'it''s', T TIMESTAMP_NTZ(6), PRIMARY KEY (ID), CONSTRAINT Z_ONCE UNIQUE (S), CHECK (ID > 0), CONSTRAINT Z_SOME CHECK (S <> 'x, y)'))
|   PARTITION BY (S, BUCKET(4, ID), DAY(T)) CATALOG = 'SNOWFLAKE' EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED' DATA_RETENTION_TIME_IN_DAYS = 0 ENABLE_SCHEMA_EVOLUTION = TRUE ERROR_LOGGING = TRUE COMMENT = 'a lake';
< ok - -
> exec
|
| CREATE ICEBERG TABLE A_APP.A_LAKE (ID INT, "o p" OBJECT("a b" INT NOT NULL, "D e" ARRAY(LONG), F OBJECT("g,h" STRING)) NOT NULL, M MAP(STRING, INT), "select" INT DEFAULT 1, CONSTRAINT A_LAKE_KEY FOREIGN KEY (ID) REFERENCES A_APP.Z_LAKE (ID))
|   CLUSTER BY (ID) CATALOG = 'SNOWFLAKE' EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED' ICEBERG_VERSION = 3;
< ok - -
> exec
|
| CREATE INTERACTIVE TABLE A_APP.Z_SERVED (ID INT PRIMARY KEY, O OBJECT("a b" INT, X VARCHAR(3)) NOT NULL, S VARCHAR DEFAULT 'x' COMMENT 'a letter') CLUSTER BY (ID) DATA_RETENTION_TIME_IN_DAYS = 0 COMMENT = 'served';
< ok - -
> exec
|
| CREATE INTERACTIVE TABLE A_APP.A_SERVED (ID INT, FOREIGN KEY (ID) REFERENCES A_APP.Z_SERVED (ID)) CLUSTER BY (ID);
< ok - -
> exec
|
| CREATE INTERACTIVE TABLE A_APP.A_REFRESHED (ID COMMENT 'one') CLUSTER BY (ID) TARGET_LAG = '7 days' WAREHOUSE = OMNI_WH COMMENT = 'refreshed' AS SELECT ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| CREATE SEMANTIC VIEW A_APP.A_SEMANTIC TABLES (CHILD AS A_APP.A_CHILD PRIMARY KEY (ID))
|   FACTS (CHILD.AMT AS AMOUNT) DIMENSIONS (CHILD.REG AS REGION) METRICS (CHILD.TOTAL AS SUM(CHILD.AMT));
< ok - -
> exec
|
| CREATE HYBRID TABLE A_APP.Z_HYBRID (ID INT PRIMARY KEY, NOTE VARCHAR(10), "a, b" INT, C INT, D INT UNIQUE, INDEX NOTE_IDX (NOTE), INDEX "i 2" ("a, b", C) INCLUDE (D));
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
| CREATE EXTERNAL TABLE A_APP.A_PARTITIONED (P VARCHAR AS (SPLIT_PART(METADATA$FILENAME, '/', 1)), C VARCHAR AS (VALUE:c1::VARCHAR)) PARTITION BY (P)
|   LOCATION = @PUBLIC.Z_BUCKET PATTERN = '.*[.]csvx' AUTO_REFRESH = FALSE REFRESH_ON_CREATE = FALSE FILE_FORMAT = (TYPE = CSV SKIP_HEADER = 1) COMMENT = 'partitioned';
< ok - -
> exec
|
| CREATE EXTERNAL TABLE A_APP.Z_FILED ("c d" NUMBER(38,0) AS (VALUE:c1::NUMBER) NOT NULL, S VARCHAR(3) AS (VALUE:c2::VARCHAR(3)), CONSTRAINT Z_FILED_KEY PRIMARY KEY ("c d"), UNIQUE (S))
|   LOCATION = @PUBLIC.Z_BUCKET/none/ AUTO_REFRESH = FALSE REFRESH_ON_CREATE = FALSE FILE_FORMAT = (TYPE = CSV FIELD_DELIMITER = '\t' NULL_IF = ('', 'x''y'));
< ok - -
> exec
|
| CREATE EXTERNAL TABLE A_APP.A_FILED (C NUMBER AS (VALUE:c1::NUMBER), FOREIGN KEY (C) REFERENCES A_APP.Z_FILED ("c d"))
|   LOCATION = @PUBLIC.Z_BUCKET/none/ AUTO_REFRESH = FALSE REFRESH_ON_CREATE = FALSE FILE_FORMAT = Z_BASE.Z_CSV;
< ok - -
> exec
|
| CREATE EXTERNAL TABLE A_APP.A_USER_PARTITIONED (P VARCHAR AS (PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION):P::VARCHAR)) PARTITION BY (P) LOCATION = @PUBLIC.Z_BUCKET/none/ PARTITION_TYPE = USER_SPECIFIED FILE_FORMAT = (TYPE = PARQUET);
< ok - -
> exec
|
| CREATE EXTERNAL TABLE A_APP.A_BARE LOCATION = @PUBLIC.Z_BUCKET/none/ AUTO_REFRESH = FALSE REFRESH_ON_CREATE = FALSE FILE_FORMAT = (TYPE = JSON);
< ok - -
> exec
|
|
| CREATE FUNCTION A_APP.Z_ONCE(X NUMBER) RETURNS NUMBER AS 'X';
< ok - -
> exec
|
| CREATE VIEW A_APP.A_CTE AS WITH Z_CTE AS (SELECT 1 AS N) SELECT Z_CTE.* FROM Z_CTE;
< ok - -
> exec
|
| CREATE VIEW A_APP.Z_CTE AS SELECT * FROM A_APP.A_CTE;
< ok - -
> exec
|
| CREATE VIEW A_APP.A_SHARED AS SELECT 1 AS N;
< ok - -
> exec
|
| CREATE FUNCTION A_APP.Z_COUNT() RETURNS NUMBER AS 'SELECT COUNT(*) FROM OMNI_DUMP.A_APP.A_SHARED';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_SHARED() RETURNS NUMBER AS 'OMNI_DUMP.A_APP.Z_COUNT()';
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
| CREATE FUNCTION A_APP.A_OVERLOAD(X NUMBER) RETURNS VARCHAR AS 'X::VARCHAR';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_OVERLOAD(X BOOLEAN) RETURNS VARCHAR AS 'OMNI_DUMP.A_APP.A_OVERLOAD(1)';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_CHAIN(X VARCHAR) RETURNS NUMBER AS '1';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_CHAIN(X BOOLEAN) RETURNS NUMBER AS 'OMNI_DUMP.A_APP.A_CHAIN(X::VARCHAR)';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_CHAIN(X NUMBER, Y BOOLEAN) RETURNS NUMBER AS 'OMNI_DUMP.A_APP.A_CHAIN(TRUE)';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_CHAIN(X NUMBER) RETURNS NUMBER AS 'SELECT OMNI_DUMP.A_APP.A_CHAIN(X, TRUE)';
< ok - -
> exec
|
| CREATE FUNCTION "mixed Case"."f (n"("p, q" "mixed Case"."my type", D DATE DEFAULT '2026-01-01') RETURNS INT AS '1';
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
| CREATE PROCEDURE A_APP.A_OUT(X NUMBER, "OUT" OUT VARCHAR) RETURNS VARCHAR LANGUAGE SQL AS 'BEGIN "OUT" := X; RETURN 1; END';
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
| CREATE PIPE A_APP.A_COMMENTED COMMENT = 'patterned' AS COPY INTO A_APP.A_TRANSIENT FROM @PUBLIC.Z_STAGE PATTERN = '.*x';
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
| CREATE TASK "mixed Case"."a task" SCHEDULE = 'USING CRON 0 0 * * * UTC' WAREHOUSE = OMNI_WH ALLOW_OVERLAPPING_EXECUTION = TRUE USER_TASK_TIMEOUT_MS = 100000
|   SUSPEND_TASK_AFTER_NUM_FAILURES = 3 TIMEZONE = 'UTC' CONFIG = '{"a":1}' COMMENT = 'it''s \\\\ "quoted"' AS SELECT 1;
< ok - -
> exec
|
| CREATE TASK A_APP.A_LAST WAREHOUSE = OMNI_WH FINALIZE = A_APP.Z_ROOT AS SELECT 1;
< ok - -
> exec
|
| CREATE TASK A_APP.A_JOIN WAREHOUSE = OMNI_WH AFTER A_APP.Z_ROOT, A_APP.A_LEAF WHEN SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM') AS SELECT 1;
< ok - -
> exec
|
| CREATE TASK "mixed Case"."a leaf" WAREHOUSE = OMNI_WH AFTER "mixed Case"."a task" AS SELECT 'a;b';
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
| CREATE CONTACT A_APP.A_MAILED EMAIL_DISTRIBUTION_LIST = 'a@example.com';
< ok - -
> exec
|
| CREATE PACKAGES POLICY Z_BASE.Z_PACKAGES LANGUAGE PYTHON ALLOWLIST = ('numpy', 'pandas==1.2.*') BLOCKLIST = ('x') COMMENT = 'few';
< ok - -
> exec
|
| CREATE BACKUP POLICY Z_BASE.Z_BACKUP SCHEDULE = '1440 MINUTE' EXPIRE_AFTER_DAYS = 7 COMMENT = 'weekly';
< ok - -
> exec
|
| CREATE FEATURE POLICY Z_BASE.Z_FEATURE BLOCKED_OBJECT_TYPES_FOR_CREATION = ();
< ok - -
> exec
|
| CREATE STORAGE LIFECYCLE POLICY Z_BASE.Z_LIFECYCLE AS (A INT) RETURNS BOOLEAN -> A > 1;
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
| ALTER TASK A_APP.A_LEAF SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER STREAM A_APP.A_STREAM SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER PIPE A_APP.A_PIPE SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER STAGE PUBLIC.Z_STAGE SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER ALERT A_APP.A_ALERT SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER TYPE Z_BASE.Z_AGE SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER FUNCTION "mixed Case"."f (n"("mixed Case"."my type", DATE) SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER FUNCTION A_APP.A_TWICE(NUMBER) SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER PROCEDURE A_APP.A_CLEAN(NUMBER) SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER DYNAMIC TABLE A_APP.A_DYNAMIC SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER TABLE A_APP.A_EXTERNAL SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER TABLE A_APP.A_CLUSTERED MODIFY COLUMN "a b" SET TAG Z_BASE.Z_TAG = 'b';
< ok - -
> exec
|
| ALTER ICEBERG TABLE A_APP.Z_LAKE SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER ICEBERG TABLE A_APP.Z_LAKE MODIFY COLUMN ID SET TAG Z_BASE.Z_TAG = 'b';
< ok - -
> exec
|
| ALTER TABLE A_APP.A_DYNAMIC_ICEBERG SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER TABLE A_APP.Z_SERVED MODIFY COLUMN S SET TAG Z_BASE.Z_TAG = 'a';
< ok - -
> exec
|
| ALTER TABLE A_APP.Z_FILED MODIFY COLUMN S SET TAG Z_BASE.Z_TAG = 'b';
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
| OMNI_RECORD
< row
: string
| SNOWFLAKE_LEARNING_DB
< row
: string
| SNOWFLAKE_SAMPLE_DATA
> query
| SELECT SCHEMA_NAME, IS_TRANSIENT, IS_MANAGED_ACCESS, RETENTION_TIME, COMMENT FROM "OMNI_DUMP".INFORMATION_SCHEMA.SCHEMATA WHERE LOWER(SCHEMA_NAME) NOT IN ('information_schema') ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "TEXT" "string"
< column "IS_TRANSIENT" "TEXT" "string"
< column "IS_MANAGED_ACCESS" "TEXT" "string"
< column "RETENTION_TIME" "FIXED" "string" precision 38 scale 0
< column "COMMENT" "TEXT" "string"
< row
: string
| A_APP
: string
| NO
: string
| NO
: string
| 1
: string
| reads Z_BASE; OMNI_DUMP.Z_BASE.PARENT
< row
: string
| A_SET
: string
| NO
: string
| NO
: string
| 0
: null
< row
: string
| PUBLIC
: string
| NO
: string
| NO
: string
| 1
: string
| the default schema
< row
: string
| Z_BASE
: string
| YES
: string
| NO
: string
| 0
: null
< row
: string
| mixed Case
: string
| NO
: string
| YES
: string
| 1
: string
| managed
> query
| SHOW PARAMETERS IN SCHEMA "OMNI_DUMP"."A_APP"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 1
: string
| 1
: string
|
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
> query
| SHOW PARAMETERS IN SCHEMA "OMNI_DUMP"."A_SET"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 1
: string
| SCHEMA
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
| en-ci
: string
|
: string
| SCHEMA
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
> query
| SHOW PARAMETERS IN SCHEMA "OMNI_DUMP"."PUBLIC"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 1
: string
| 1
: string
|
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
> query
| SHOW PARAMETERS IN SCHEMA "OMNI_DUMP"."Z_BASE"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 1
: string
| SCHEMA
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
> query
| SHOW PARAMETERS IN SCHEMA "OMNI_DUMP"."mixed Case"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 1
: string
| 1
: string
|
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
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
| 			DATA_TYPE_ALIAS,
| 			DTD_IDENTIFIER,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			IFNULL(COMMENT, ''),
| 			CHARACTER_MAXIMUM_LENGTH,
| 			NUMERIC_PRECISION,
| 			NUMERIC_SCALE,
| 			DATETIME_PRECISION,
| 			IS_IDENTITY,
| 			IDENTITY_START,
| 			IDENTITY_INCREMENT,
| 			IDENTITY_ORDERED,
| 			KIND,
| 			EXPRESSION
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
< column "DATA_TYPE_ALIAS" "TEXT" "string"
< column "DTD_IDENTIFIER" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "TEXT" "string"
< column "IFNULL(COLLATION_NAME, '')" "TEXT" "string"
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< column "CHARACTER_MAXIMUM_LENGTH" "FIXED" "string" precision 38 scale 0
< column "NUMERIC_PRECISION" "FIXED" "string" precision 38 scale 0
< column "NUMERIC_SCALE" "FIXED" "string" precision 38 scale 0
< column "DATETIME_PRECISION" "FIXED" "string" precision 38 scale 0
< column "IS_IDENTITY" "TEXT" "string"
< column "IDENTITY_START" "FIXED" "string" precision 38 scale 0
< column "IDENTITY_INCREMENT" "FIXED" "string" precision 38 scale 0
< column "IDENTITY_ORDERED" "TEXT" "string"
< column "KIND" "TEXT" "string"
< column "EXPRESSION" "TEXT" "string"
< row
: string
| A_APP
: string
| A_AUTO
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_BARE
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| VARCHAR(20)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| NUMBER(12,2)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| Z_BASE.Z_AGE
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| BOOLEAN
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| TIMESTAMP_NTZ(3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 3
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| VARIANT
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_CLUSTERED
: string
| a b
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
| it's
: null
: string
| 38
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_CLUSTERED
: string
| REGION
: string
| 2
: null
: string
| YES
: string
| TEXT
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| BOOLEAN
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_CTE
: string
| N
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
|
: null
: string
| 1
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_DYNAMIC_ICEBERG
: string
| ID
: string
| 1
: null
: string
| YES
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
: null
: null
: string
|
: string
|
: string
| timestamp when event record was added
: null
: null
: null
: string
| 9
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| event period starting timestamp for metrics and spans
: null
: null
: null
: string
| 9
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| used when capturing logs that do not have an accompanying timestamp
: null
: null
: null
: string
| 9
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| tracing context
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| for future use
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| attributes that identify the source of an event
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| scope for signals
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| for future use
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| fixed fields for each signal type
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| variable attributes for each signal type
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| primary event value
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| exemplars for metrics
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| VARCHAR
: null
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
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c1') AS VARCHAR)
< row
: string
| A_APP
: string
| A_FILED
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_FILED
: string
| C
: string
| 2
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER
: null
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
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| TO_NUMBER(GET(VALUE, 'c1'))
< row
: string
| A_APP
: string
| A_FROZEN
: string
| ID
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_GROUPED
: string
| REGION
: string
| 1
: null
: string
| YES
: string
| TEXT
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_GROUPED
: string
| N
: string
| 2
: null
: string
| YES
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
|
: null
: string
| 18
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_INTERVALS
: string
| Y
: string
| 1
: null
: string
| YES
: string
| INTERVAL YEAR TO MONTH
: string
| INTERVAL YEAR TO MONTH
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_INTERVALS
: string
| D
: string
| 2
: null
: string
| YES
: string
| INTERVAL DAY TO SECOND
: string
| INTERVAL DAY(3) TO SECOND(2)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_INTERVALS
: string
| S
: string
| 3
: null
: string
| YES
: string
| INTERVAL SECOND
: string
| INTERVAL SECOND(4,1)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_INTERVALS
: string
| YE
: string
| 4
: null
: string
| YES
: string
| INTERVAL YEAR
: string
| INTERVAL YEAR(3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_KEYS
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_KEYS
: string
| B
: string
| 2
: null
: string
| NO
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_KEYS
: string
| C
: string
| 3
: null
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_KEYS
: string
| d e
: string
| 4
: null
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_LAKE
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_LAKE
: string
| o p
: string
| 2
: null
: string
| NO
: string
| OBJECT
: string
| OBJECT("A B" INT NOT NULL, "D E" ARRAY(LONG), F OBJECT("G,H" STRING))
: string
| $2:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_LAKE
: string
| M
: string
| 3
: null
: string
| YES
: string
| MAP
: string
| MAP(STRING, INT)
: string
| $3:m
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_LAKE
: string
| select
: string
| 4
: string
| 1
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| O
: string
| 1
: null
: string
| YES
: string
| OBJECT
: string
| OBJECT("A B" INT, "IT""S, X" VARCHAR(3), LOW ARRAY(NUMBER(5,2)))
: string
| $1:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| A
: string
| 2
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY("MIXED CASE"."MY TYPE")
: string
| $2:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| M
: string
| 3
: null
: string
| YES
: string
| MAP
: string
| MAP(INT, OBJECT(X TIME(3), F FLOAT, D DATE))
: string
| $3:m
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| V
: string
| 4
: null
: string
| YES
: string
| VECTOR
: string
| VECTOR(INT, 4)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| NO_KEYS
: string
| 5
: null
: string
| YES
: string
| OBJECT
: string
| OBJECT()
: string
|
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| LISTED
: string
| 6
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY(OBJECT())
: string
| $6:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| ANY_KEYS
: string
| 7
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY(OBJECT)
: string
| $7:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_OPTIONS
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_OPTIONS
: string
| S
: string
| 2
: null
: string
| YES
: string
| TEXT
: string
| VARCHAR
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_PARTITIONED
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_PARTITIONED
: string
| P
: string
| 2
: null
: string
| YES
: string
| TEXT
: string
| VARCHAR
: null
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
: null
: string
| NO
: null
: null
: null
: string
| PARTITION_COLUMN
: string
| SPLIT_PART(METADATA$FILENAME, '/', 1)
< row
: string
| A_APP
: string
| A_PARTITIONED
: string
| C
: string
| 3
: null
: string
| YES
: string
| TEXT
: string
| VARCHAR
: null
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
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c1') AS VARCHAR)
< row
: string
| A_APP
: string
| A_RECURSIVE
: string
| N
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_REFRESHED
: string
| ID
: string
| 1
: null
: string
| YES
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
| one
: null
: string
| 38
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_RENAMED
: string
| as
: string
| 1
: null
: string
| YES
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| V
: string
| 1
: null
: string
| YES
: string
| VECTOR
: null
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| A
: string
| 2
: null
: string
| YES
: string
| ARRAY
: null
: string
| $2:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| M
: string
| 3
: null
: string
| YES
: string
| MAP
: null
: string
| $3:m
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| O
: string
| 4
: null
: string
| YES
: string
| OBJECT
: null
: string
| $4:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| SA
: string
| 5
: null
: string
| YES
: string
| ARRAY
: null
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| T
: string
| 6
: null
: string
| YES
: string
| TIME
: null
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 3
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| B
: string
| 7
: null
: string
| YES
: string
| BINARY
: null
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SERVED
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SHARED
: string
| N
: string
| 1
: null
: string
| YES
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
|
: null
: string
| 1
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TAGGED
: string
| ONLY_ONE
: string
| 1
: null
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| VARCHAR
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED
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
| NUMBER(5,0)
: null
: string
|
: string
|
: string
| short
: null
: string
| 5
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED
: string
| REGION
: string
| 2
: null
: string
| YES
: string
| TEXT
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED
: string
| AMOUNT
: string
| 3
: null
: string
| YES
: string
| TEXT
: string
| VARCHAR(40)
: null
: string
|
: string
| en-ci
: string
|
: string
| 40
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED_LAKE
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED_SERVED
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
| NUMBER(5,0)
: null
: string
|
: string
|
: string
|
: null
: string
| 5
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED_SERVED
: string
| R
: string
| 2
: null
: string
| YES
: string
| TEXT
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| V
: string
| 1
: null
: string
| YES
: string
| VECTOR
: string
| VECTOR(FLOAT, 3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| A
: string
| 2
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY(INT)
: string
| $2:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| M
: string
| 3
: null
: string
| YES
: string
| MAP
: string
| MAP(VARCHAR, INT)
: string
| $3:m
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| O
: string
| 4
: null
: string
| YES
: string
| OBJECT
: string
| OBJECT(X INT, Y VARCHAR)
: string
| $4:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| SA
: string
| 5
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| SO
: string
| 6
: null
: string
| YES
: string
| OBJECT
: string
| OBJECT
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| B
: string
| 7
: null
: string
| YES
: string
| BINARY
: string
| BINARY(10)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| T
: string
| 8
: null
: string
| YES
: string
| TIME
: string
| TIME(3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 3
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| C
: string
| 9
: null
: string
| YES
: string
| TEXT
: string
| CHAR(3)
: null
: string
|
: string
|
: string
|
: string
| 3
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| F
: string
| 10
: null
: string
| YES
: string
| FLOAT
: string
| FLOAT
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| G
: string
| 11
: null
: string
| YES
: string
| GEOGRAPHY
: string
| GEOGRAPHY
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| GM
: string
| 12
: null
: string
| YES
: string
| GEOMETRY
: string
| GEOMETRY
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| L
: string
| 13
: null
: string
| YES
: string
| TIMESTAMP_LTZ
: string
| TIMESTAMP_LTZ(6)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 6
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| TZ
: string
| 14
: null
: string
| YES
: string
| TIMESTAMP_TZ
: string
| TIMESTAMP_TZ
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 9
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| D
: string
| 15
: null
: string
| YES
: string
| DECFLOAT
: string
| DECFLOAT
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| U
: string
| 16
: null
: string
| YES
: string
| UUID
: string
| UUID
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| S
: string
| 17
: string
| 'it''s.NEXTVAL'
: string
| YES
: string
| TEXT
: string
| VARCHAR
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| N
: string
| 18
: string
| -3
: string
| YES
: string
| NUMBER
: string
| NUMBER(5)
: null
: string
|
: string
|
: string
|
: null
: string
| 5
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| MINE
: string
| 19
: null
: string
| YES
: string
| OMNI_DUMP."mixed Case"."my type"
: string
| "MIXED CASE"."MY TYPE"
: null
: string
|
: string
|
: string
|
: string
| 5
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| VC
: string
| 20
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(10,2)
: null
: string
|
: string
|
: string
| virtual
: null
: string
| 10
: string
| 2
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| CAST(F AS NUMBER(10,2))
< row
: string
| A_APP
: string
| A_TYPES
: string
| Q
: string
| 21
: string
| OMNI_DUMP.mixed Case.my seq.NEXTVAL
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| K
: string
| 22
: null
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| YES
: string
| 5
: string
| 2
: string
| NO
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_UNSCHEDULED
: string
| ID
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_USER_PARTITIONED
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_USER_PARTITIONED
: string
| P
: string
| 2
: null
: string
| YES
: string
| TEXT
: string
| VARCHAR
: null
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
: null
: string
| NO
: null
: null
: null
: string
| PARTITION_COLUMN
: string
| CAST(GET(PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION), 'P') AS VARCHAR)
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| NEXTVAL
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_CTE
: string
| N
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
|
: null
: string
| 1
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_FILED
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_FILED
: string
| c d
: string
| 2
: null
: string
| NO
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| TO_NUMBER(GET(VALUE, 'c1'))
< row
: string
| A_APP
: string
| Z_FILED
: string
| S
: string
| 3
: null
: string
| YES
: string
| TEXT
: string
| VARCHAR(3)
: null
: string
|
: string
|
: string
|
: string
| 3
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c2') AS VARCHAR(3))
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| VARCHAR(10)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| a, b
: string
| 3
: null
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| C
: string
| 4
: null
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| D
: string
| 5
: null
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
: string
| L
: string
| 2
: null
: string
| YES
: string
| NUMBER
: string
| LONG
: null
: string
|
: string
|
: string
|
: null
: string
| 19
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
: string
| D
: string
| 3
: null
: string
| YES
: string
| NUMBER
: string
| DECIMAL(12,2)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
: string
| S
: string
| 4
: null
: string
| NO
: string
| TEXT
: string
| STRING
: null
: string
|
: string
|
: string
| it's
: string
| 134217728
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
: string
| T
: string
| 5
: null
: string
| YES
: string
| TIMESTAMP_NTZ
: string
| TIMESTAMP_NTZ(6)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 6
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_SERVED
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_SERVED
: string
| O
: string
| 2
: null
: string
| NO
: string
| OBJECT
: string
| OBJECT("A B" INT, X VARCHAR(3))
: string
| $2:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_SERVED
: string
| S
: string
| 3
: string
| 'x'
: string
| YES
: string
| TEXT
: string
| VARCHAR
: null
: string
|
: string
|
: string
| a letter
: string
| 16777216
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_SET
: string
| A_COLLATED
: string
| S
: string
| 1
: null
: string
| YES
: string
| TEXT
: string
| VARCHAR
: null
: string
|
: string
| en-ci
: string
|
: string
| 16777216
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| YES
: string
| 1
: string
| 1
: string
| YES
: string
| COLUMN
: null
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
| DATE
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| VARCHAR(20)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| VARCHAR(80)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| VARCHAR(20)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			TABLE_TYPE,
| 			IS_TRANSIENT,
| 			IS_HYBRID,
| 			IS_DYNAMIC,
| 			IS_ICEBERG,
| 			ROW_COUNT,
| 			BYTES,
| 			IFNULL(COMMENT, '')
| 		FROM "OMNI_DUMP".INFORMATION_SCHEMA.TABLES
| 		WHERE TABLE_TYPE NOT IN ('VIEW', 'MATERIALIZED VIEW') AND LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "TABLE_TYPE" "TEXT" "string"
< column "IS_TRANSIENT" "TEXT" "string"
< column "IS_HYBRID" "TEXT" "string"
< column "IS_DYNAMIC" "TEXT" "string"
< column "IS_ICEBERG" "TEXT" "string"
< column "ROW_COUNT" "FIXED" "string" precision 38 scale 0
< column "BYTES" "FIXED" "string" precision 38 scale 0
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< row
: string
| A_APP
: string
| A_AUTO
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_BARE
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_CHILD
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_CLUSTERED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
: string
| 0
: string
| 0
: string
| x as y
< row
: string
| A_APP
: string
| A_COUNTED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| A_DYNAMIC_ICEBERG
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| YES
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
| A_EVENTS
: string
| EVENT TABLE
: null
: string
| NO
: string
| NO
: string
| NO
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
| A_EXTERNAL
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_FILED
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_FROZEN
: string
| BASE TABLE
: string
| YES
: string
| NO
: string
| YES
: string
| NO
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
| A_GROUPED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| BASE TABLE
: string
| NO
: string
| YES
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| YES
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
| A_INTERACTIVE
: string
| INTERACTIVE TABLE
: null
: string
| NO
: string
| NO
: string
| NO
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
| A_INTERVALS
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_KEYS
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_LAKE
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| YES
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
| A_NESTED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_OPTIONS
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_PARTITIONED
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
| partitioned
< row
: string
| A_APP
: string
| A_REFRESHED
: string
| INTERACTIVE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
: string
| 0
: string
| 0
: string
| refreshed
< row
: string
| A_APP
: string
| A_SELECTED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_SERVED
: string
| INTERACTIVE TABLE
: null
: string
| NO
: string
| NO
: string
| NO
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
| A_TAGGED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| YES
: string
| NO
: string
| NO
: string
| NO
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
| A_TYPED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| A_TYPED_LAKE
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| YES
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
| A_TYPED_SERVED
: string
| INTERACTIVE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| A_TYPES
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_UNSCHEDULED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| A_USER_PARTITIONED
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
|
< row
: string
| A_APP
: string
| NEXTVAL
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| Z_FILED
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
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
| BASE TABLE
: string
| NO
: string
| YES
: string
| NO
: string
| NO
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
| Z_LAKE
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| YES
: string
| 0
: string
| 0
: string
| a lake
< row
: string
| A_APP
: string
| Z_SERVED
: string
| INTERACTIVE TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: string
| 0
: string
| 0
: string
| served
< row
: string
| A_SET
: string
| A_COLLATED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| YES
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| YES
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
: string
| 0
: string
| 0
: string
|
> query
| SHOW TABLES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "cluster_by" "TEXT" "string"
< column "rows" "FIXED" "string" precision 38 scale 0
< column "bytes" "FIXED" "string" precision 38 scale 0
< column "owner" "TEXT" "string"
< column "retention_time" "TEXT" "string"
< column "automatic_clustering" "TEXT" "string"
< column "change_tracking" "TEXT" "string"
< column "is_external" "TEXT" "string"
< column "enable_schema_evolution" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "is_event" "TEXT" "string"
< column "is_hybrid" "TEXT" "string"
< column "is_iceberg" "TEXT" "string"
< column "is_dynamic" "TEXT" "string"
< column "is_immutable" "TEXT" "string"
< column "is_interactive" "TEXT" "string"
< column "row_timestamp" "TEXT" "string"
< column "error_logging" "TEXT" "string"
< column "is_cluster_by_auto" "TEXT" "string"
< row
: time 2026-12-31T07:41:50.817-08:00
: string
| A_AUTO
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
| LINEAR
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| Y
< row
: time 2026-12-31T07:42:15.258-08:00
: string
| A_BARE
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:46.183-08:00
: string
| A_CHILD
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
| reads the parent
: string
| LINEAR(REGION)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:56.331-08:00
: string
| A_CLUSTERED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
| x as y
: string
| LINEAR(REGION)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:47.655-08:00
: string
| A_COUNTED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:54.427-08:00
: string
| A_DYNAMIC
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:01.243-08:00
: string
| A_DYNAMIC_ICEBERG
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:55.095-08:00
: string
| A_EVENTS
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:13.68-08:00
: string
| A_EXTERNAL
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:14.596-08:00
: string
| A_FILED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:57.564-08:00
: string
| A_FROZEN
: string
| OMNI_DUMP
: string
| A_APP
: string
| TRANSIENT
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:57.079-08:00
: string
| A_GROUPED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:12.301-08:00
: string
| A_HYBRID
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: null
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:55.638-08:00
: string
| A_ICEBERG
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:55.354-08:00
: string
| A_INTERACTIVE
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:48.475-08:00
: string
| A_INTERVALS
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:50.151-08:00
: string
| A_KEYS
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:02.627-08:00
: string
| A_LAKE
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
| LINEAR(ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:49.892-08:00
: string
| A_NESTED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:50.475-08:00
: string
| A_OPTIONS
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
| LINEAR(ID, SUBSTR(S, 1, 2))
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| ON
: string
| ON
: string
| N
: string
| Y
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| ON
: string
| ON
: string
| N
< row
: time 2026-12-31T07:42:13.983-08:00
: string
| A_PARTITIONED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
| partitioned
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:03.886-08:00
: string
| A_REFRESHED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
| refreshed
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:48.718-08:00
: string
| A_SELECTED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:03.59-08:00
: string
| A_SERVED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:51.098-08:00
: string
| A_TAGGED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:47.158-08:00
: string
| A_TRANSIENT
: string
| OMNI_DUMP
: string
| A_APP
: string
| TRANSIENT
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:58.134-08:00
: string
| A_TYPED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:59.852-08:00
: string
| A_TYPED_LAKE
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:58.559-08:00
: string
| A_TYPED_SERVED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:48.163-08:00
: string
| A_TYPES
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:00.773-08:00
: string
| A_UNSCHEDULED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:14.981-08:00
: string
| A_USER_PARTITIONED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:51.371-08:00
: string
| NEXTVAL
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:14.294-08:00
: string
| Z_FILED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:05.437-08:00
: string
| Z_HYBRID
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: null
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:42:02.024-08:00
: string
| Z_LAKE
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
| a lake
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| OFF
: string
| ON
: string
| N
: string
| Y
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| ON
: string
| N
< row
: time 2026-12-31T07:42:03.314-08:00
: string
| Z_SERVED
: string
| OMNI_DUMP
: string
| A_APP
: string
| TABLE
: string
| served
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| ON
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:47.905-08:00
: string
| A_COLLATED
: string
| OMNI_DUMP
: string
| A_SET
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:45.846-08:00
: string
| Parent
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| TRANSIENT
: string
| it's OMNI_DUMP.Z_BASE."Parent"; -- not a comment
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:45.422-08:00
: string
| Z_MAPPING
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| TRANSIENT
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:41:47.403-08:00
: string
| t.1
: string
| OMNI_DUMP
: string
| mixed Case
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
> query
| SHOW COLUMNS IN SCHEMA "OMNI_DUMP"."A_APP"
< result
< column "table_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "column_name" "TEXT" "string"
< column "data_type" "TEXT" "string"
< column "null?" "TEXT" "string"
< column "default" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "expression" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "autoincrement" "TEXT" "string"
< column "schema_evolution_record" "TEXT" "string"
< column "write_default" "TEXT" "string"
< row
: string
| A_AUTO
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_BARE
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
| a column comment
: string
| OMNI_DUMP
: string
| OMNI_DUMP.Z_BASE.Z_IDS.NEXTVAL
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| PARENT_ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| SELF_ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| AMOUNT
: string
| {"type":"FIXED","precision":12,"scale":2,"nullable":true}
: string
| true
: string
| 1.5
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| AGE
: string
| {"type":"FIXED","precision":3,"scale":0,"nullable":true,"udtName":"OMNI_DUMP.Z_BASE.Z_AGE"}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| FLAG
: string
| {"type":"BOOLEAN","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| SEEN
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":3,"nullable":true}
: string
| true
: string
| CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3))
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| DATA
: string
| {"type":"VARIANT","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CLUSTERED
: string
| A_APP
: string
| a b
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
| it's
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CLUSTERED
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_COUNTED
: string
| A_APP
: string
| FLAG
: string
| {"type":"BOOLEAN","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_CTE
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":1,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_DYNAMIC
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_DYNAMIC_ICEBERG
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| TIMESTAMP
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| timestamp when event record was added
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| START_TIMESTAMP
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| event period starting timestamp for metrics and spans
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| OBSERVED_TIMESTAMP
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| used when capturing logs that do not have an accompanying timestamp
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| TRACE
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| tracing context
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RESOURCE
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| for future use
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RESOURCE_ATTRIBUTES
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| attributes that identify the source of an event
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| SCOPE
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| scope for signals
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| SCOPE_ATTRIBUTES
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| for future use
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RECORD_TYPE
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| type of the value in the RECORD field
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RECORD
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| fixed fields for each signal type
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RECORD_ATTRIBUTES
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| variable attributes for each signal type
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| primary event value
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| EXEMPLARS
: string
| {"type":"ARRAY","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| exemplars for metrics
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EXTERNAL
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_EXTERNAL
: string
| A_APP
: string
| C
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c1') AS VARCHAR)
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_FILED
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_FILED
: string
| A_APP
: string
| C
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| TO_NUMBER(GET(VALUE, 'c1'))
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_FROZEN
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_GROUPED
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_GROUPED
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":18,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_HYBRID
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_HYBRID
: string
| A_APP
: string
| Z_ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_ICEBERG
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_INTERACTIVE
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_INTERVALS
: string
| A_APP
: string
| Y
: string
| {"type":"INTERVAL YEAR TO MONTH","precision":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_INTERVALS
: string
| A_APP
: string
| D
: string
| {"type":"INTERVAL DAY TO SECOND","precision":3,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_INTERVALS
: string
| A_APP
: string
| S
: string
| {"type":"INTERVAL SECOND","precision":4,"scale":1,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_INTERVALS
: string
| A_APP
: string
| YE
: string
| {"type":"INTERVAL YEAR","precision":3,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_KEYS
: string
| A_APP
: string
| A
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_KEYS
: string
| A_APP
: string
| B
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_KEYS
: string
| A_APP
: string
| C
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_KEYS
: string
| A_APP
: string
| d e
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_LAKE
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_LAKE
: string
| A_APP
: string
| o p
: string
| {"type":"OBJECT","nullable":false,"fields":[{"fieldName":"a b","fieldType":{"type":"FIXED","precision":10,"scale":0,"nullable":false}},{"fieldName":"D e","fieldType":{"type":"ARRAY","nullable":true,"elementType":{"type":"FIXED","precision":19,"scale":0,"nullable":true}}},{"fieldName":"F","fieldType":{"type":"OBJECT","nullable":true,"fields":[{"fieldName":"g,h","fieldType":{"type":"TEXT","length":134217728,"byteLength":134217728,"nullable":true,"fixed":false}}]}}]}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_LAKE
: string
| A_APP
: string
| M
: string
| {"type":"MAP","nullable":true,"keyType":{"type":"TEXT","length":134217728,"byteLength":134217728,"nullable":false,"fixed":false},"valueType":{"type":"FIXED","precision":10,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_LAKE
: string
| A_APP
: string
| select
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":true}
: string
| true
: string
| 1
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: string
| 1
< row
: string
| A_NESTED
: string
| A_APP
: string
| O
: string
| {"type":"OBJECT","nullable":true,"fields":[{"fieldName":"a b","fieldType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}},{"fieldName":"it\"s, x","fieldType":{"type":"TEXT","length":3,"byteLength":12,"nullable":true,"fixed":false}},{"fieldName":"LOW","fieldType":{"type":"ARRAY","nullable":true,"elementType":{"type":"FIXED","precision":5,"scale":2,"nullable":true}}}]}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| A
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"TEXT","length":5,"byteLength":20,"nullable":true,"fixed":false,"udtName":"OMNI_DUMP.\"mixed Case\".\"my type\""}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| M
: string
| {"type":"MAP","nullable":true,"keyType":{"type":"FIXED","precision":38,"scale":0,"nullable":false},"valueType":{"type":"OBJECT","nullable":true,"fields":[{"fieldName":"X","fieldType":{"type":"TIME","precision":0,"scale":3,"nullable":true}},{"fieldName":"F","fieldType":{"type":"REAL","nullable":true}},{"fieldName":"D","fieldType":{"type":"DATE","nullable":true}}]}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| V
: string
| {"type":"VECTOR","nullable":true,"vectorElementType":{"type":"FIXED","precision":38,"scale":0,"nullable":false},"dimension":4}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| NO_KEYS
: string
| {"type":"OBJECT","nullable":true,"fields":[]}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| LISTED
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"OBJECT","nullable":true,"fields":[]}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| ANY_KEYS
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"OBJECT","nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_OPTIONS
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_OPTIONS
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_PARTITIONED
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_PARTITIONED
: string
| A_APP
: string
| P
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| PARTITION_COLUMN
: string
| SPLIT_PART(METADATA$FILENAME, '/', 1)
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_PARTITIONED
: string
| A_APP
: string
| C
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c1') AS VARCHAR)
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_RECURSIVE
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_REFRESHED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| one
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_RENAMED
: string
| A_APP
: string
| as
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SECURE
: string
| A_APP
: string
| ONE
: string
| {"type":"TEXT","length":24,"byteLength":96,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| first
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| V
: string
| {"type":"VECTOR","nullable":true,"vectorElementType":{"type":"REAL","nullable":false},"dimension":3}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| A
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| M
: string
| {"type":"MAP","nullable":true,"keyType":{"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":false,"fixed":false},"valueType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| O
: string
| {"type":"OBJECT","nullable":true,"fields":[{"fieldName":"X","fieldType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}},{"fieldName":"Y","fieldType":{"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}}]}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| SA
: string
| {"type":"ARRAY","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| T
: string
| {"type":"TIME","precision":0,"scale":3,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| B
: string
| {"type":"BINARY","length":10,"byteLength":10,"nullable":true,"fixed":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SERVED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SHARED
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":1,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_STREAMED
: string
| A_APP
: string
| FLAG
: string
| {"type":"BOOLEAN","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TAGGED
: string
| A_APP
: string
| ONLY_ONE
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TRANSIENT
: string
| A_APP
: string
| WORD
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":5,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
| short
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPED
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPED
: string
| A_APP
: string
| AMOUNT
: string
| {"type":"TEXT","length":40,"byteLength":160,"nullable":true,"fixed":false,"collation":"en-ci"}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPED_LAKE
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPED_SERVED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":5,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPED_SERVED
: string
| A_APP
: string
| R
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| V
: string
| {"type":"VECTOR","nullable":true,"vectorElementType":{"type":"REAL","nullable":false},"dimension":3}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| A
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| M
: string
| {"type":"MAP","nullable":true,"keyType":{"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":false,"fixed":false},"valueType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| O
: string
| {"type":"OBJECT","nullable":true,"fields":[{"fieldName":"X","fieldType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}},{"fieldName":"Y","fieldType":{"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}}]}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| SA
: string
| {"type":"ARRAY","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| SO
: string
| {"type":"OBJECT","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| B
: string
| {"type":"BINARY","length":10,"byteLength":10,"nullable":true,"fixed":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| T
: string
| {"type":"TIME","precision":0,"scale":3,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| C
: string
| {"type":"TEXT","length":3,"byteLength":12,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| F
: string
| {"type":"REAL","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| G
: string
| {"type":"GEOGRAPHY","outputType":"OBJECT","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| GM
: string
| {"type":"GEOMETRY","outputType":"OBJECT","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| L
: string
| {"type":"TIMESTAMP_LTZ","precision":0,"scale":6,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| TZ
: string
| {"type":"TIMESTAMP_TZ","precision":0,"scale":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| D
: string
| {"type":"DECFLOAT","precision":38,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| U
: string
| {"type":"UUID","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
| 'it''s.NEXTVAL'
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":5,"scale":0,"nullable":true}
: string
| true
: string
| -3
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| MINE
: string
| {"type":"TEXT","length":5,"byteLength":20,"nullable":true,"fixed":false,"udtName":"OMNI_DUMP.\"mixed Case\".\"my type\""}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| VC
: string
| {"type":"FIXED","precision":10,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| CAST(F AS NUMBER(10,2))
: string
| virtual
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| Q
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
| OMNI_DUMP."mixed Case"."my seq".NEXTVAL
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| K
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
| IDENTITY START 5 INCREMENT 2 NOORDER
: null
: null
< row
: string
| A_UNSCHEDULED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_USER_PARTITIONED
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_USER_PARTITIONED
: string
| A_APP
: string
| P
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| PARTITION_COLUMN
: string
| CAST(GET(PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION), 'P') AS VARCHAR)
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_VIEW
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_VIEW
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| NEXTVAL
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_CTE
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":1,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_FILED
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_FILED
: string
| A_APP
: string
| c d
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| VIRTUAL_COLUMN
: string
| TO_NUMBER(GET(VALUE, 'c1'))
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_FILED
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":3,"byteLength":12,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c2') AS VARCHAR(3))
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| NOTE
: string
| {"type":"TEXT","length":10,"byteLength":40,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| a, b
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| C
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| D
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| L
: string
| {"type":"FIXED","precision":19,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| D
: string
| {"type":"FIXED","precision":12,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":134217728,"byteLength":134217728,"nullable":false,"fixed":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
| it's
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| T
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":6,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_SERVED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_SERVED
: string
| A_APP
: string
| O
: string
| {"type":"OBJECT","nullable":false,"fields":[{"fieldName":"a b","fieldType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}},{"fieldName":"X","fieldType":{"type":"TEXT","length":3,"byteLength":12,"nullable":true,"fixed":false}}]}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_SERVED
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
| 'x'
: string
| COLUMN
: string
|
: string
| a letter
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_VIEW
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_VIEW
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| Z_VIEW
: string
| A_APP
: string
| AMOUNT
: string
| {"type":"FIXED","precision":12,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SEMANTIC
: string
| A_APP
: string
| AMT
: string
| {"type":"FIXED","precision":12,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| FACT
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SEMANTIC
: string
| A_APP
: string
| REG
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| DIMENSION
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
< row
: string
| A_SEMANTIC
: string
| A_APP
: string
| TOTAL
: string
| {"type":"FIXED","precision":24,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| METRIC
: string
|
: string
|
: string
| OMNI_DUMP
: string
|
: null
: null
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			IFNULL(VIEW_DEFINITION, ''),
| 			IFNULL(IS_SECURE, ''),
| 			IFNULL(COMMENT, '')
| 		FROM "OMNI_DUMP".INFORMATION_SCHEMA.VIEWS
| 		WHERE LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "IFNULL(VIEW_DEFINITION, '')" "TEXT" "string"
< column "IFNULL(IS_SECURE, '')" "TEXT" "string"
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< row
: string
| A_APP
: string
| A_CTE
: string
|
| CREATE VIEW A_APP.A_CTE AS WITH Z_CTE AS (SELECT 1 AS N) SELECT Z_CTE.* FROM Z_CTE;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| A_RECURSIVE
: string
|
| CREATE RECURSIVE VIEW A_APP.A_RECURSIVE (N) AS SELECT 1 UNION ALL SELECT N + 1 FROM A_RECURSIVE WHERE N < 3;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| A_RENAMED
: string
|
| CREATE VIEW A_RENAMED AS WITH Q AS (SELECT ID AS I FROM OMNI_DUMP.A_APP."NEXTVAL") SELECT I AS "as" FROM Q;
: string
| YES
: string
| x as y
< row
: string
| A_APP
: string
| A_SECURE
: string
|
| CREATE SECURE VIEW A_APP.A_SECURE (ONE COMMENT 'first') AS SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */;
: string
| YES
: string
|
< row
: string
| A_APP
: string
| A_SHARED
: string
|
| CREATE VIEW A_APP.A_SHARED AS SELECT 1 AS N;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| A_STREAMED
: string
|
| CREATE VIEW A_APP.A_STREAMED AS SELECT FLAG FROM A_APP.A_COUNTED;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| A_VIEW
: string
|
| CREATE VIEW A_APP.A_VIEW AS SELECT V.ID, OMNI_DUMP.A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN OMNI_DUMP.A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| Z_CTE
: string
|
| CREATE VIEW A_APP.Z_CTE AS SELECT * FROM A_APP.A_CTE;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| Z_VIEW
: string
|
|
| CREATE VIEW A_APP.Z_VIEW AS SELECT ID, REGION, AMOUNT FROM OMNI_DUMP.A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
| ;
: string
| NO
: string
| the first view
> query
| SHOW VIEWS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "reserved" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "text" "TEXT" "string"
< column "is_secure" "TEXT" "string"
< column "is_materialized" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "change_tracking" "TEXT" "string"
< row
: time 2026-12-31T07:42:15.723-08:00
: string
| A_CTE
: string
|
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| CREATE VIEW A_APP.A_CTE AS WITH Z_CTE AS (SELECT 1 AS N) SELECT Z_CTE.* FROM Z_CTE;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:41:52.81-08:00
: string
| A_RECURSIVE
: string
|
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| CREATE RECURSIVE VIEW A_APP.A_RECURSIVE (N) AS SELECT 1 UNION ALL SELECT N + 1 FROM A_RECURSIVE WHERE N < 3;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:41:53.031-08:00
: string
| A_RENAMED
: string
|
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| x as y
: string
|
| CREATE VIEW A_RENAMED comment = 'x as y' AS WITH Q AS (SELECT ID AS I FROM OMNI_DUMP.A_APP."NEXTVAL") SELECT I AS "as" FROM Q;
: string
| true
: string
| false
: string
| ROLE
: string
| ON
< row
: time 2026-12-31T07:41:52.503-08:00
: string
| A_SECURE
: string
|
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| CREATE SECURE VIEW A_APP.A_SECURE (ONE COMMENT 'first') AS SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */;
: string
| true
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:42:16.329-08:00
: string
| A_SHARED
: string
|
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| CREATE VIEW A_APP.A_SHARED AS SELECT 1 AS N;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:41:52.212-08:00
: string
| A_STREAMED
: string
|
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| CREATE VIEW A_APP.A_STREAMED AS SELECT FLAG FROM A_APP.A_COUNTED;
: string
| false
: string
| false
: string
| ROLE
: string
| ON
< row
: time 2026-12-31T07:41:51.872-08:00
: string
| A_VIEW
: string
|
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| CREATE VIEW A_APP.A_VIEW AS SELECT V.ID, OMNI_DUMP.A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN OMNI_DUMP.A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:42:15.915-08:00
: string
| Z_CTE
: string
|
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| CREATE VIEW A_APP.Z_CTE AS SELECT * FROM A_APP.A_CTE;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:41:51.622-08:00
: string
| Z_VIEW
: string
|
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| the first view
: string
|
|
| CREATE VIEW A_APP.Z_VIEW comment = 'the first view' AS SELECT ID, REGION, AMOUNT FROM OMNI_DUMP.A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
| ;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| APPLICABLE_ROLES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The roles that can be applied to the current user.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| APPLICATION_CONFIGURATIONS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The configurations currently defined in the current application that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| APPLICATION_SERVICES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The application services in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| APPLICATION_SPECIFICATIONS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The specification requests currently defined in the current application that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| BACKUPS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| All backups within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| BACKUP_POLICIES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| All backup policies within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| BACKUP_SETS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| All backup sets within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CHECK_CONSTRAINTS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| CHECK constraints defined on tables that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CLASSES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The BUNDLE CLASS that the current user has privileges to view.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CLASS_INSTANCES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The BUNDLE INSTANCE that the current user has privileges to view.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CLASS_INSTANCE_FUNCTIONS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The functions defined in a bundle that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CLASS_INSTANCE_PROCEDURES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The procedures defined in a bundle that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| COLUMNS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The columns of tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CORTEX_SEARCH_SERVICES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The Cortex Search Services defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CORTEX_SEARCH_SERVICE_SCORING_PROFILES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The Cortex Search Service scoring profiles defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CURRENT_PACKAGES_POLICY
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The packages policy set on the current account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| DATABASES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The databases that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| ELEMENT_TYPES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The element types of structured array types defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| ENABLED_ROLES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The roles that are enabled to the current user.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| EVENT_TABLES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The event tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| EXTERNAL_TABLES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The external tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| FIELDS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The fields of structured object and map types defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| FILE_FORMATS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The file formats defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| FUNCTIONS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The user-defined functions defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| FUNCTION_INVERSES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The function inverse relationships defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| GIT_REPOSITORIES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Git repositories in this database that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| HYBRID_TABLES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The hybrid tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| INDEXES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The indexes defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| INDEX_COLUMNS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The columns of indexes defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| INFORMATION_SCHEMA_CATALOG_NAME
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Identifies the database (or catalog, in SQL terminology) that contains the information_schema
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| LISTINGS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Listings that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| LOAD_HISTORY
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The loading information of the copy command
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| MODEL_VERSIONS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The MODEL VERSIONS that the current user has privileges to view 
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| NOTEBOOKS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Notebooks in this database that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| OBJECT_PRIVILEGES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The privileges on all objects defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| PACKAGES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Available packages in current account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| PIPES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The pipes defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| PROCEDURES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The stored procedures defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| REFERENTIAL_CONSTRAINTS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Referential Constraints in this database that are accessible to the current user
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| REPLICATION_DATABASES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The databases for replication that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| REPLICATION_GROUPS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The replication groups that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SCHEMATA
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The schemas defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_DIMENSIONS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The dimensions of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_FACTS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The facts of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_METRICS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The metrics of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_RELATIONSHIPS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The relationships of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_TABLES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The tables of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_VARIABLES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The variables of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_VIEWS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_VIEW_IMPORTS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The direct imports of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEQUENCES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The sequences defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SERVICES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The services in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SHARES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Shares that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SNAPSHOTS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| All snapshots within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SNAPSHOT_POLICIES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| All snapshot policies within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SNAPSHOT_SETS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| All snapshot sets within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| STAGES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Stages in this database that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| STREAMLITS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Streamlits in this database that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TABLES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TABLE_CONSTRAINTS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| Constraints defined on the tables in this database that are accessible to the current user
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TABLE_PRIVILEGES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The privileges on tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TABLE_STORAGE_METRICS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| All tables within an account, including expired tables.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TYPES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The user-defined types defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| USAGE_PRIVILEGES
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The usage privileges on sequences defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| VIEWS
: string
|
: string
| OMNI_DUMP
: string
| INFORMATION_SCHEMA
: string
|
: string
| The views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
> query
| SHOW MATERIALIZED VIEWS IN DATABASE "OMNI_DUMP"
< error
| 000002 (0A000) "Unsupported feature 'MATERIALIZED VIEW'."
> query
| SHOW PRIMARY KEYS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "table_name" "TEXT" "string"
< column "column_name" "TEXT" "string"
< column "key_sequence" "FIXED" "int64" precision 9 scale 0
< column "constraint_name" "TEXT" "string"
< column "rely" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: time 2026-12-31T07:41:46.183-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| ID
: string
| 1
: string
| A_CHILD_PK
: string
| false
: null
< row
: time 2026-12-31T07:41:56.941-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CLUSTERED
: string
| a b
: string
| 1
: string
| SYS_CONSTRAINT_0869fdaf-c3c9-4c64-a195-e99be198a72b
: string
| false
: null
< row
: time 2026-12-31T07:42:12.301-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_HYBRID
: string
| ID
: string
| 1
: string
| SYS_CONSTRAINT_f80dff10-3406-4d57-af3c-9eac9601291e
: string
| false
: null
< row
: time 2026-12-31T07:41:50.151-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| B
: string
| 1
: string
| SYS_CONSTRAINT_ddd9e2d6-14c8-4d1f-88ca-4130fbcf27e4
: string
| true
: null
< row
: time 2026-12-31T07:42:14.294-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_FILED
: string
| c d
: string
| 1
: string
| Z_FILED_KEY
: string
| false
: null
< row
: time 2026-12-31T07:42:05.437-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_HYBRID
: string
| ID
: string
| 1
: string
| SYS_CONSTRAINT_7f6e18d6-fa61-45db-b0f1-1cd0635bfcb1
: string
| false
: null
< row
: time 2026-12-31T07:42:02.024-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_LAKE
: string
| ID
: string
| 1
: string
| SYS_CONSTRAINT_cd65f400-efe4-4aae-90c9-ce767edd6bf5
: string
| false
: null
< row
: time 2026-12-31T07:42:03.314-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_SERVED
: string
| ID
: string
| 1
: string
| SYS_CONSTRAINT_29bf18d1-890d-4e70-b7ac-ea1031cd16c2
: string
| false
: null
< row
: time 2026-12-31T07:41:45.846-08:00
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Parent
: string
| ID
: string
| 1
: string
| Parent_PK
: string
| false
: null
> query
| SHOW UNIQUE KEYS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "table_name" "TEXT" "string"
< column "column_name" "TEXT" "string"
< column "key_sequence" "FIXED" "int64" precision 9 scale 0
< column "constraint_name" "TEXT" "string"
< column "rely" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: time 2026-12-31T07:41:46.183-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| PARENT_ID
: string
| 1
: string
| A_CHILD_UK
: string
| false
: null
< row
: time 2026-12-31T07:41:46.183-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| REGION
: string
| 2
: string
| A_CHILD_UK
: string
| false
: null
< row
: time 2026-12-31T07:41:57.079-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_GROUPED
: string
| REGION
: string
| 1
: string
| SYS_CONSTRAINT_DERIVED_PK
: string
| true
: null
< row
: time 2026-12-31T07:41:50.151-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| A
: string
| 1
: string
| SYS_CONSTRAINT_d44f13f8-30fa-4f0f-b05f-9b9d40574307
: string
| false
: null
< row
: time 2026-12-31T07:41:50.151-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| A
: string
| 2
: string
| A_NAMED
: string
| true
: string
| a key
< row
: time 2026-12-31T07:41:50.151-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| B
: string
| 1
: string
| A_NAMED
: string
| true
: string
| a key
< row
: time 2026-12-31T07:41:50.151-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| C
: string
| 1
: string
| SYS_CONSTRAINT_fa29e37e-1042-45f4-8e23-587d2619e582
: string
| false
: null
< row
: time 2026-12-31T07:41:50.151-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| d e
: string
| 2
: string
| SYS_CONSTRAINT_fa29e37e-1042-45f4-8e23-587d2619e582
: string
| false
: null
< row
: time 2026-12-31T07:42:14.294-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_FILED
: string
| S
: string
| 1
: string
| SYS_CONSTRAINT_31a4591a-eff7-484a-b8f0-37458082bdd3
: string
| false
: null
< row
: time 2026-12-31T07:42:05.437-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_HYBRID
: string
| D
: string
| 1
: string
| SYS_CONSTRAINT_a63e26bc-4609-48db-9769-f3161813c4e4
: string
| false
: null
< row
: time 2026-12-31T07:42:02.024-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_LAKE
: string
| S
: string
| 1
: string
| Z_ONCE
: string
| false
: null
> query
| SHOW IMPORTED KEYS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "pk_database_name" "TEXT" "string"
< column "pk_schema_name" "TEXT" "string"
< column "pk_table_name" "TEXT" "string"
< column "pk_column_name" "TEXT" "string"
< column "fk_database_name" "TEXT" "string"
< column "fk_schema_name" "TEXT" "string"
< column "fk_table_name" "TEXT" "string"
< column "fk_column_name" "TEXT" "string"
< column "key_sequence" "FIXED" "int64" precision 9 scale 0
< column "update_rule" "TEXT" "string"
< column "delete_rule" "TEXT" "string"
< column "fk_name" "TEXT" "string"
< column "pk_name" "TEXT" "string"
< column "deferrability" "TEXT" "string"
< column "rely" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: time 2026-12-31T07:41:46.183-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| ID
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| SELF_ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| A_CHILD_SELF
: string
| A_CHILD_PK
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:41:46.961-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| ID
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Parent
: string
| LAST_CHILD
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| Parent_FK
: string
| A_CHILD_PK
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:41:50.151-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| B
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| C
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| SYS_CONSTRAINT_d8a90f01-b8b0-429c-a2d4-22dd79de93a3
: string
| SYS_CONSTRAINT_ddd9e2d6-14c8-4d1f-88ca-4130fbcf27e4
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:42:14.596-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_FILED
: string
| c d
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_FILED
: string
| C
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| SYS_CONSTRAINT_2642553e-aa97-4b66-8a1a-c64ea0771da2
: string
| Z_FILED_KEY
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:42:12.301-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_HYBRID
: string
| ID
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_HYBRID
: string
| Z_ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| SYS_CONSTRAINT_a9859fe7-04d4-46e2-8296-9cda3e5fdad1
: string
| SYS_CONSTRAINT_7f6e18d6-fa61-45db-b0f1-1cd0635bfcb1
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:42:02.627-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_LAKE
: string
| ID
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_LAKE
: string
| ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| A_LAKE_KEY
: string
| SYS_CONSTRAINT_cd65f400-efe4-4aae-90c9-ce767edd6bf5
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:42:03.59-08:00
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_SERVED
: string
| ID
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SERVED
: string
| ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| SYS_CONSTRAINT_574fe41a-b154-4f31-baad-e05500f060d7
: string
| SYS_CONSTRAINT_29bf18d1-890d-4e70-b7ac-ea1031cd16c2
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:41:46.183-08:00
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Parent
: string
| ID
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| PARENT_ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| A_CHILD_FK
: string
| Parent_PK
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:41:50.151-08:00
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Parent
: string
| ID
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| A
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| A_FAR
: string
| Parent_PK
: string
| NOT DEFERRABLE
: string
| true
: null
> query
| SELECT CONSTRAINT_SCHEMA, CONSTRAINT_TABLE, CONSTRAINT_NAME, CHECK_CLAUSE FROM "OMNI_DUMP".INFORMATION_SCHEMA.CHECK_CONSTRAINTS ORDER BY CONSTRAINT_SCHEMA, CONSTRAINT_TABLE, CONSTRAINT_NAME
< result
< column "CONSTRAINT_SCHEMA" "TEXT" "string"
< column "CONSTRAINT_TABLE" "TEXT" "string"
< column "CONSTRAINT_NAME" "TEXT" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: string
| A_APP
: string
| A_KEYS
: string
| A_CHECK
: string
| A > 0
< row
: string
| A_APP
: string
| A_KEYS
: string
| SYS_CONSTRAINT_6f86d099-2f4d-4d85-b553-29255c5b7c16
: string
| B < 10
< row
: string
| A_APP
: string
| A_KEYS
: string
| SYS_CONSTRAINT_b4f43404-d3d9-4833-9ee5-1ea8cf749726
: string
| B < 10
< row
: string
| A_APP
: string
| Z_LAKE
: string
| SYS_CONSTRAINT_79d57326-5399-45fd-a428-22b29c5c23d1
: string
| ID > 0
< row
: string
| A_APP
: string
| Z_LAKE
: string
| SYS_CONSTRAINT_b4d31f97-ecf1-47ad-8e8e-e5ba32c64fcf
: string
| ID > 0
< row
: string
| A_APP
: string
| Z_LAKE
: string
| Z_SOME
: string
| S <> 'x, y)'
> query
| SELECT GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_KEYS"', TRUE)
< result
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_KEYS\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace TABLE OMNI_DUMP.A_APP.A_KEYS (
| 	A NUMBER(38,0),
| 	B NUMBER(38,0) NOT NULL,
| 	C NUMBER(38,0),
| 	"d e" NUMBER(38,0),
| 	unique (C, "d e"),
| 	unique (A),
| 	constraint A_NAMED unique (B, A) rely ,
| 	constraint A_CHECK check (A > 0),
| 	check (B < 10),
| 	primary key (B) rely ,
| 	constraint A_FAR foreign key (A) references OMNI_DUMP.Z_BASE."Parent"(ID) rely ,
| 	foreign key (C) references OMNI_DUMP.A_APP.A_KEYS(B)
| );
> query
| SHOW INDEXES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "is_unique" "TEXT" "string"
< column "table" "TEXT" "string"
< column "columns" "TEXT" "string"
< column "included_columns" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "status" "TEXT" "string"
< column "status_info" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< row
: time 2026-12-31T07:42:12.301-08:00
: string
| SYS_INDEX_A_HYBRID_PRIMARY
: string
| Y
: string
| A_HYBRID
: string
| [ID]
: string
| []
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:42:12.301-08:00
: string
| SYS_INDEX_A_HYBRID_FOREIGN_KEY_Z_ID_Z_HYBRID_ID
: string
| N
: string
| A_HYBRID
: string
| [Z_ID]
: string
| []
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:42:05.437-08:00
: string
| SYS_INDEX_Z_HYBRID_UNIQUE_D
: string
| Y
: string
| Z_HYBRID
: string
| [D]
: string
| []
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:42:05.437-08:00
: string
| SYS_INDEX_Z_HYBRID_PRIMARY
: string
| Y
: string
| Z_HYBRID
: string
| [ID]
: string
| []
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:42:05.437-08:00
: string
| NOTE_IDX
: string
| N
: string
| Z_HYBRID
: string
| [NOTE]
: string
| []
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:42:05.437-08:00
: string
| i 2
: string
| N
: string
| Z_HYBRID
: string
| [a, b, C]
: string
| [D]
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
> query
| SELECT TABLE_SCHEMA, TABLE_NAME, INDEX_NAME, NAME FROM "OMNI_DUMP".INFORMATION_SCHEMA.INDEX_COLUMNS WHERE NOT STARTSWITH(INDEX_NAME, 'SYS_INDEX_') ORDER BY TABLE_SCHEMA, TABLE_NAME, INDEX_NAME, KEY_SEQUENCE
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "INDEX_NAME" "TEXT" "string"
< column "NAME" "TEXT" "string"
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| NOTE_IDX
: string
| NOTE
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| i 2
: string
| a, b
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| i 2
: string
| C
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| i 2
: string
| D
> query
| SELECT SEQUENCE_SCHEMA, SEQUENCE_NAME, START_VALUE, "INCREMENT", ORDERED, COMMENT FROM "OMNI_DUMP".INFORMATION_SCHEMA.SEQUENCES ORDER BY SEQUENCE_SCHEMA, SEQUENCE_NAME
< result
< column "SEQUENCE_SCHEMA" "TEXT" "string"
< column "SEQUENCE_NAME" "TEXT" "string"
< column "START_VALUE" "TEXT" "string"
< column "INCREMENT" "TEXT" "string"
< column "ORDERED" "TEXT" "string"
< column "COMMENT" "TEXT" "string"
< row
: string
| Z_BASE
: string
| Z_IDS
: string
| 10
: string
| 5
: string
| YES
: string
| ids
< row
: string
| mixed Case
: string
| my seq
: string
| 1
: string
| 1
: string
| NO
: null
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
: time 2026-12-31T07:42:24.092-08:00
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
: time 2027-01-14T07:42:24.092-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:42:24.271-08:00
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
: time 2027-01-14T07:42:24.271-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:42:24.67-08:00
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
: time 2027-01-14T07:42:24.67-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:42:23.224-08:00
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
: time 2027-01-14T07:42:23.224-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:42:25.077-08:00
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
: time 2027-01-14T07:42:25.077-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:42:25.471-08:00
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
: time 2027-01-14T07:41:42.769-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:42:22.817-08:00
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
: time 2027-01-14T07:42:22.817-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:42:23.682-08:00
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
: time 2027-01-14T07:42:23.682-08:00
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
: time 2026-12-31T07:42:26.887-08:00
: string
| A_JOIN
: string
| 01c970ee-55ff-4a21-0000-0000000029ca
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
| [
|   "OMNI_DUMP.A_APP.A_LEAF",
|   "OMNI_DUMP.A_APP.Z_ROOT"
| ]
: string
| suspended
: string
| SELECT 1
: string
| SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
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
| {"Predecessors":["OMNI_DUMP.A_APP.A_LEAF","OMNI_DUMP.A_APP.Z_ROOT"]}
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
: time 2026-12-31T07:42:26.729-08:00
: string
| A_LAST
: string
| 01c970ee-776b-d156-0000-000000002950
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
: time 2026-12-31T07:42:26.442-08:00
: string
| A_LEAF
: string
| 01c970ee-f693-3e95-0000-0000000029c8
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
: time 2026-12-31T07:42:26.317-08:00
: string
| Z_ROOT
: string
| 01c970ee-d3ea-865d-0000-000000002a01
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
< row
: time 2026-12-31T07:42:27.063-08:00
: string
| a leaf
: string
| 01c970ee-1375-9d57-0000-0000000028cf
: string
| OMNI_DUMP
: string
| mixed Case
: string
| OMNI_ROLE
: string
|
: string
| OMNI_WH
: null
: string
| [
|   "OMNI_DUMP.\"mixed Case\".\"a task\""
| ]
: string
| suspended
: string
| SELECT 'a;b'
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
| {"Predecessors":["OMNI_DUMP.\"mixed Case\".\"a task\""]}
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
: time 2026-12-31T07:42:26.603-08:00
: string
| a task
: string
| 01c970ee-cd11-7a31-0000-0000000029c9
: string
| OMNI_DUMP
: string
| mixed Case
: string
| OMNI_ROLE
: string
| it's \\ "quoted"
: string
| OMNI_WH
: string
| USING CRON 0 0 * * * UTC
: string
| []
: string
| suspended
: string
| SELECT 1
: null
: string
| true
: string
| null
: null
: null
: string
| ROLE
: string
| {"a":1}
: string
| {"Predecessors":[]}
: null
: string
| null
: null
: null
: null
: string
| ALLOW_CHILD_OVERLAP
: string
| OMNI_RECORD
> query
| SHOW USER FUNCTIONS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "is_builtin" "TEXT" "string"
< column "is_aggregate" "TEXT" "string"
< column "is_ansi" "TEXT" "string"
< column "min_num_arguments" "FIXED" "int64" precision 9 scale 0
< column "max_num_arguments" "FIXED" "int64" precision 9 scale 0
< column "arguments" "TEXT" "string"
< column "description" "TEXT" "string"
< column "catalog_name" "TEXT" "string"
< column "is_table_function" "TEXT" "string"
< column "valid_for_clustering" "TEXT" "string"
< column "is_secure" "TEXT" "string"
< column "secrets" "TEXT" "string"
< column "external_access_integrations" "TEXT" "string"
< column "is_external_function" "TEXT" "string"
< column "language" "TEXT" "string"
< column "is_memoizable" "TEXT" "string"
< column "is_data_metric" "TEXT" "string"
< column "is_ai_function" "TEXT" "string"
< row
: time 2026-12-31T07:42:18.508-08:00
: string
| A_CHAIN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_CHAIN(BOOLEAN) RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:18.989-08:00
: string
| A_CHAIN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_CHAIN(NUMBER) RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:18.708-08:00
: string
| A_CHAIN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 2
: string
| 2
: string
| A_CHAIN(NUMBER, BOOLEAN) RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:18.353-08:00
: string
| A_CHAIN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_CHAIN(VARCHAR) RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:18.178-08:00
: string
| A_OVERLOAD
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_OVERLOAD(BOOLEAN) RETURN VARCHAR
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:18.03-08:00
: string
| A_OVERLOAD
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_OVERLOAD(NUMBER) RETURN VARCHAR
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:22.212-08:00
: string
| A_ROWS
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 0
: string
| 0
: string
| A_ROWS() RETURN TABLE (ID NUMBER)
: string
| user-defined function
: string
| OMNI_DUMP
: string
| Y
: string
| N
: string
| Y
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:16.821-08:00
: string
| A_SHARED
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 0
: string
| 0
: string
| A_SHARED() RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:22.093-08:00
: string
| A_SUM
: string
| A_APP
: string
| N
: string
| Y
: string
| N
: string
| 1
: string
| 1
: string
| A_SUM(NUMBER) RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| PYTHON
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:17.671-08:00
: string
| A_TWICE
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_TWICE(NUMBER) RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:17.881-08:00
: string
| A_TWICE
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 2
: string
| 2
: string
| A_TWICE(VARCHAR, DEFAULT VARCHAR) RETURN VARCHAR
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| JAVASCRIPT
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:41:45.738-08:00
: string
| Z_ALLOWED
: string
| Z_BASE
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| Z_ALLOWED(VARCHAR) RETURN BOOLEAN
: string
| reads a table
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:16.622-08:00
: string
| Z_COUNT
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 0
: string
| 0
: string
| Z_COUNT() RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:15.625-08:00
: string
| Z_ONCE
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| Z_ONCE(NUMBER) RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:42:19.706-08:00
: string
| f (n
: string
| "mixed Case"
: string
| N
: string
| N
: string
| N
: string
| 2
: string
| 2
: string
| f (n(OMNI_DUMP."mixed Case"."my type", DEFAULT DATE) RETURN NUMBER
: string
| user-defined function
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
> query
| SHOW USER PROCEDURES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "is_builtin" "TEXT" "string"
< column "is_aggregate" "TEXT" "string"
< column "is_ansi" "TEXT" "string"
< column "min_num_arguments" "FIXED" "int64" precision 9 scale 0
< column "max_num_arguments" "FIXED" "int64" precision 9 scale 0
< column "arguments" "TEXT" "string"
< column "description" "TEXT" "string"
< column "catalog_name" "TEXT" "string"
< column "is_table_function" "TEXT" "string"
< column "valid_for_clustering" "TEXT" "string"
< column "is_secure" "TEXT" "string"
< column "secrets" "TEXT" "string"
< column "external_access_integrations" "TEXT" "string"
< row
: time 2026-12-31T07:42:22.678-08:00
: string
| A_CLEAN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_CLEAN(NUMBER) RETURN VARCHAR
: string
| user-defined procedure
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
< row
: time 2026-12-31T07:42:22.542-08:00
: string
| A_OUT
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 2
: string
| 2
: string
| A_OUT(NUMBER, OUT VARCHAR) RETURN VARCHAR
: string
| user-defined procedure
: string
| OMNI_DUMP
: string
| N
: string
| N
: string
| N
: string
|
: string
|
> query
| SHOW TAGS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "allowed_values" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "propagate" "TEXT" "string"
< column "on_conflict" "TEXT" "string"
< column "multi_value" "TEXT" "string"
< row
: time 2026-12-31T07:41:41.912-08:00
: string
| Z_TAG
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| OMNI_ROLE
: string
| a tag
: string
| ["a","b"]
: string
| ROLE
: null
: null
: null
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
: time 2026-12-31T07:41:42.198-08:00
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| OMNI_ROLE
: null
< row
: string
| my type
: string
| VARCHAR(5)
: time 2026-12-31T07:41:44.695-08:00
: string
| OMNI_DUMP
: string
| mixed Case
: string
| OMNI_ROLE
: string
| quoted
> query
| SHOW FILE FORMATS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "type" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "format_options" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< row
: time 2026-12-31T07:41:44.298-08:00
: string
| A_JSON
: string
| OMNI_DUMP
: string
| A_APP
: string
| JSON
: string
| OMNI_ROLE
: string
|
: string
| {"TYPE":"JSON","FILE_EXTENSION":null,"DATE_FORMAT":"AUTO","TIME_FORMAT":"AUTO","TIMESTAMP_FORMAT":"AUTO","BINARY_FORMAT":"HEX","TRIM_SPACE":false,"NULL_IF":["a\\b","c"],"COMPRESSION":"AUTO","ENABLE_OCTAL":false,"ALLOW_DUPLICATE":false,"STRIP_OUTER_ARRAY":true,"STRIP_NULL_VALUES":false,"IGNORE_UTF8_ERRORS":false,"REPLACE_INVALID_CHARACTERS":false,"SKIP_BYTE_ORDER_MARK":true,"MULTI_LINE":true}
: string
| ROLE
< row
: time 2026-12-31T07:41:44.439-08:00
: string
| A_PARQUET
: string
| OMNI_DUMP
: string
| A_APP
: string
| PARQUET
: string
| OMNI_ROLE
: string
|
: string
| {"TYPE":"PARQUET","TRIM_SPACE":false,"NULL_IF":[],"COMPRESSION":"AUTO","BINARY_AS_TEXT":true,"REPLACE_INVALID_CHARACTERS":false,"USE_LOGICAL_TYPE":false,"USE_VECTORIZED_SCANNER":false}
: string
| ROLE
< row
: time 2026-12-31T07:41:44.564-08:00
: string
| A_XML
: string
| OMNI_DUMP
: string
| A_APP
: string
| XML
: string
| OMNI_ROLE
: string
|
: string
| {"TYPE":"XML","COMPRESSION":"AUTO","IGNORE_UTF8_ERRORS":false,"PRESERVE_SPACE":false,"STRIP_OUTER_ELEMENT":false,"DISABLE_SNOWFLAKE_DATA":false,"DISABLE_AUTO_CONVERT":false,"REPLACE_INVALID_CHARACTERS":false,"SKIP_BYTE_ORDER_MARK":true}
: string
| ROLE
< row
: time 2026-12-31T07:41:42.336-08:00
: string
| Z_CSV
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| CSV
: string
| OMNI_ROLE
: string
| pipes
: string
| {"TYPE":"CSV","RECORD_DELIMITER":"\n","FIELD_DELIMITER":"|","FILE_EXTENSION":null,"SKIP_HEADER":1,"PARSE_HEADER":false,"DATE_FORMAT":"AUTO","TIME_FORMAT":"AUTO","TIMESTAMP_FORMAT":"AUTO","BINARY_FORMAT":"HEX","ESCAPE":"NONE","ESCAPE_UNENCLOSED_FIELD":"\\","TRIM_SPACE":false,"FIELD_OPTIONALLY_ENCLOSED_BY":"NONE","NULL_IF":["\\N"],"COMPRESSION":"AUTO","ERROR_ON_COLUMN_COUNT_MISMATCH":true,"VALIDATE_UTF8":true,"SKIP_BLANK_LINES":false,"REPLACE_INVALID_CHARACTERS":false,"EMPTY_FIELD_AS_NULL":true,"SKIP_BYTE_ORDER_MARK":true,"ENCODING":"UTF8","MULTI_LINE":true}
: string
| ROLE
> query
| SHOW STAGES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "url" "TEXT" "string"
< column "has_credentials" "TEXT" "string"
< column "has_encryption_key" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "region" "TEXT" "string"
< column "type" "TEXT" "string"
< column "cloud" "TEXT" "string"
< column "notification_channel" "TEXT" "string"
< column "storage_integration" "TEXT" "string"
< column "endpoint" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "directory_enabled" "TEXT" "string"
< row
: time 2026-12-31T07:41:43.998-08:00
: string
| A_EMPTY
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:41:43.669-08:00
: string
| A_JSON_FILES
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:41:43.83-08:00
: string
| A_LISTS
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:41:44.145-08:00
: string
| A_NAMED
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:41:43.069-08:00
: string
| Z_BUCKET
: string
| OMNI_DUMP
: string
| PUBLIC
: string
| s3://snowflake-docs/
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
| a public bucket
: string
| us-east-1
: string
| EXTERNAL
: string
| AWS
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:41:42.672-08:00
: string
| Z_FILES
: string
| OMNI_DUMP
: string
| PUBLIC
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| Y
< row
: time 2026-12-31T07:41:42.487-08:00
: string
| Z_STAGE
: string
| OMNI_DUMP
: string
| PUBLIC
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
| files
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:41:43.253-08:00
: string
| A_OPTIONS
: string
| OMNI_DUMP
: string
| Z_BASE
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL NO CSE
: null
: null
: null
: null
: string
| ROLE
: string
| Y
> query
| DESCRIBE STAGE "OMNI_DUMP"."A_APP"."A_EMPTY"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| []
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE AS RESOURCE STAGE "OMNI_DUMP"."A_APP"."A_EMPTY"
< result
< column "As Resource" "TEXT" "string"
< row
: string
| {"name":"A_EMPTY","kind":"PERMANENT","url":"","endpoint":null,"storage_integration":null,"comment":null,"credentials":null,"encryption":null,"directory_table":{"enable":false,"refresh_on_create":true,"auto_refresh":false,"notification_integration":null,"aws_sns_topic":null},"file_format":{"type":"CSV","compression":"AUTO","record_delimiter":"\n","field_delimiter":",","file_extension":null,"parse_header":false,"skip_header":0,"skip_blank_lines":false,"date_format":"AUTO","time_format":"AUTO","timestamp_format":"AUTO","binary_format":"HEX","escape":"NONE","escape_unenclosed_field":"\\","trim_space":false,"field_optionally_enclosed_by":"NONE","null_if":[""],"error_on_column_count_mismatch":true,"replace_invalid_characters":false,"empty_field_as_null":true,"skip_byte_order_mark":true,"encoding":"UTF8","multi_line":true},"copy_options":{"on_error":"ABORT_STATEMENT","size_limit":null,"purge":false,"return_failed_only":false,"enforce_length":true,"truncatecolumns":false,"force":false},"created_on":"2026-12-31T15:41:43.998+00:00","has_credentials":false,"has_encryption_key":false,"owner":"OMNI_ROLE","owner_role_type":"ROLE","region":null,"cloud":null}
> query
| DESCRIBE STAGE "OMNI_DUMP"."A_APP"."A_JSON_FILES"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| JSON
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| []
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ENABLE_OCTAL
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| ALLOW_DUPLICATE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| STRIP_OUTER_ARRAY
: string
| Boolean
: string
| true
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| STRIP_NULL_VALUES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| IGNORE_UTF8_ERRORS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
| 100
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE AS RESOURCE STAGE "OMNI_DUMP"."A_APP"."A_JSON_FILES"
< result
< column "As Resource" "TEXT" "string"
< row
: string
| {"name":"A_JSON_FILES","kind":"PERMANENT","url":"","endpoint":null,"storage_integration":null,"comment":null,"credentials":null,"encryption":null,"directory_table":{"enable":false,"refresh_on_create":true,"auto_refresh":false,"notification_integration":null,"aws_sns_topic":null},"file_format":{"type":"JSON","compression":"AUTO","date_format":"AUTO","time_format":"AUTO","timestamp_format":"AUTO","binary_format":"HEX","trim_space":false,"null_if":[],"file_extension":null,"enable_octal":false,"allow_duplicate":false,"strip_outer_array":true,"strip_null_values":false,"replace_invalid_characters":false,"ignore_utf8_errors":false,"skip_byte_order_mark":true,"multi_line":true},"copy_options":{"on_error":"ABORT_STATEMENT","size_limit":100,"purge":false,"return_failed_only":false,"enforce_length":true,"truncatecolumns":false,"force":false},"created_on":"2026-12-31T15:41:43.669+00:00","has_credentials":false,"has_encryption_key":false,"owner":"OMNI_ROLE","owner_role_type":"ROLE","region":null,"cloud":null}
> query
| DESCRIBE STAGE "OMNI_DUMP"."A_APP"."A_LISTS"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [a, b, c], \\N]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE AS RESOURCE STAGE "OMNI_DUMP"."A_APP"."A_LISTS"
< result
< column "As Resource" "TEXT" "string"
< row
: string
| {"name":"A_LISTS","kind":"PERMANENT","url":"","endpoint":null,"storage_integration":null,"comment":null,"credentials":null,"encryption":null,"directory_table":{"enable":false,"refresh_on_create":true,"auto_refresh":false,"notification_integration":null,"aws_sns_topic":null},"file_format":{"type":"CSV","compression":"AUTO","record_delimiter":"\n","field_delimiter":",","file_extension":null,"parse_header":false,"skip_header":0,"skip_blank_lines":false,"date_format":"AUTO","time_format":"AUTO","timestamp_format":"AUTO","binary_format":"HEX","escape":"NONE","escape_unenclosed_field":"\\","trim_space":false,"field_optionally_enclosed_by":"NONE","null_if":["a, b","c]","\\N"],"error_on_column_count_mismatch":true,"replace_invalid_characters":false,"empty_field_as_null":true,"skip_byte_order_mark":true,"encoding":"UTF8","multi_line":true},"copy_options":{"on_error":"ABORT_STATEMENT","size_limit":null,"purge":false,"return_failed_only":false,"enforce_length":true,"truncatecolumns":false,"force":false},"created_on":"2026-12-31T15:41:43.830+00:00","has_credentials":false,"has_encryption_key":false,"owner":"OMNI_ROLE","owner_role_type":"ROLE","region":null,"cloud":null}
> query
| DESCRIBE STAGE "OMNI_DUMP"."A_APP"."A_NAMED"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| FORMAT_NAME
: string
| String
: string
| Z_BASE.Z_CSV
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE STAGE "OMNI_DUMP"."PUBLIC"."Z_BUCKET"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [\\N]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
| ["s3://snowflake-docs/"]
: string
|
< row
: string
| STAGE_CREDENTIALS
: string
| AWS_KEY_ID
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
< row
: string
| PRIVATELINK
: string
| USE_PRIVATELINK_ENDPOINT
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE STAGE "OMNI_DUMP"."PUBLIC"."Z_FILES"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [\\N]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| LAST_REFRESHED_ON
: string
| Timestamp
: string
| 2026-12-31 07:41:42.000 -0800
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| true
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE STAGE "OMNI_DUMP"."PUBLIC"."Z_STAGE"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [\\N]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE STAGE "OMNI_DUMP"."Z_BASE"."A_OPTIONS"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| \t
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 2
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [, x'y]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| CONTINUE
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| LAST_REFRESHED_ON
: string
| Timestamp
: string
| 2026-12-31 07:41:43.000 -0800
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| true
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE AS RESOURCE STAGE "OMNI_DUMP"."Z_BASE"."A_OPTIONS"
< result
< column "As Resource" "TEXT" "string"
< row
: string
| {"name":"A_OPTIONS","kind":"PERMANENT","url":"","endpoint":null,"storage_integration":null,"comment":null,"credentials":null,"encryption":null,"directory_table":{"enable":true,"refresh_on_create":true,"auto_refresh":false,"notification_integration":null,"aws_sns_topic":null},"file_format":{"type":"CSV","compression":"AUTO","record_delimiter":"\n","field_delimiter":"\t","file_extension":null,"parse_header":false,"skip_header":2,"skip_blank_lines":false,"date_format":"AUTO","time_format":"AUTO","timestamp_format":"AUTO","binary_format":"HEX","escape":"NONE","escape_unenclosed_field":"\\","trim_space":false,"field_optionally_enclosed_by":"NONE","null_if":["","x'y"],"error_on_column_count_mismatch":true,"replace_invalid_characters":false,"empty_field_as_null":true,"skip_byte_order_mark":true,"encoding":"UTF8","multi_line":true},"copy_options":{"on_error":"CONTINUE","size_limit":null,"purge":false,"return_failed_only":false,"enforce_length":true,"truncatecolumns":false,"force":false},"created_on":"2026-12-31T15:41:43.253+00:00","has_credentials":false,"has_encryption_key":false,"owner":"OMNI_ROLE","owner_role_type":"ROLE","region":null,"cloud":null}
> query
| SHOW PIPES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "definition" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "notification_channel" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "integration" "TEXT" "string"
< column "pattern" "TEXT" "string"
< column "error_integration" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "invalid_reason" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "is_snowflake_managed" "TEXT" "string"
< row
: time 2026-12-31T07:42:26.176-08:00
: string
| A_COMMENTED
: string
| OMNI_DUMP
: string
| A_APP
: string
| COPY INTO A_APP.A_TRANSIENT FROM @PUBLIC.Z_STAGE PATTERN = '.*x'
: string
| OMNI_ROLE
: null
: string
| patterned
: null
: string
| .*x
: null
: string
| ROLE
: null
: string
| STAGE
: string
| false
< row
: time 2026-12-31T07:42:25.902-08:00
: string
| A_PIPE
: string
| OMNI_DUMP
: string
| A_APP
: string
| COPY INTO OMNI_DUMP.Z_BASE.Z_MAPPING FROM @OMNI_DUMP.PUBLIC.Z_STAGE/in FILE_FORMAT = (FORMAT_NAME = 'OMNI_DUMP.Z_BASE.Z_CSV')
: string
| OMNI_ROLE
: null
: string
|
: null
: null
: null
: string
| ROLE
: null
: string
| STAGE
: string
| false
< row
: time 2026-12-31T07:41:55.443-08:00
: string
| A_INTERACTIVE-STREAMING
: string
| OMNI_DUMP
: string
| A_APP
: string
| COPY INTO A_INTERACTIVE FROM TABLE(DATA_SOURCE(TYPE =>'STREAMING')) MATCH_BY_COLUMN_NAME=CASE_INSENSITIVE
: null
: null
: string
| Default pipe for Snowpipe Streaming High Performance ingestion to a table. Created and managed by Snowflake.
: null
: null
: null
: null
: null
: string
| STREAMING
: string
| true
< row
: time 2026-12-31T07:42:03.388-08:00
: string
| Z_SERVED-STREAMING
: string
| OMNI_DUMP
: string
| A_APP
: string
| COPY INTO Z_SERVED FROM TABLE(DATA_SOURCE(TYPE =>'STREAMING')) MATCH_BY_COLUMN_NAME=CASE_INSENSITIVE
: null
: null
: string
| Default pipe for Snowpipe Streaming High Performance ingestion to a table. Created and managed by Snowflake.
: null
: null
: null
: null
: null
: string
| STREAMING
: string
| true
< row
: time 2026-12-31T07:42:03.665-08:00
: string
| A_SERVED-STREAMING
: string
| OMNI_DUMP
: string
| A_APP
: string
| COPY INTO A_SERVED FROM TABLE(DATA_SOURCE(TYPE =>'STREAMING')) MATCH_BY_COLUMN_NAME=CASE_INSENSITIVE
: null
: null
: string
| Default pipe for Snowpipe Streaming High Performance ingestion to a table. Created and managed by Snowflake.
: null
: null
: null
: null
: null
: string
| STREAMING
: string
| true
> query
| SHOW ALERTS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "warehouse" "TEXT" "string"
< column "schedule" "TEXT" "string"
< column "state" "TEXT" "string"
< column "condition" "TEXT" "string"
< column "action" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "runbook" "TEXT" "string"
< column "config" "TEXT" "string"
< column "was_auto_suspended" "TEXT" "string"
< row
: time 2026-12-31T07:42:29.558-08:00
: string
| A_ALERT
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
| suspended
: string
| SELECT 1 FROM A_APP.A_VIEW
: string
| CALL A_APP.A_CLEAN(2)
: string
| ROLE
: null
: null
: null
> query
| SHOW PACKAGES POLICIES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:42:28.675-08:00
: string
| Z_PACKAGES
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| PACKAGES_POLICY
: string
| OMNI_ROLE
: string
| few
: string
| ROLE
: string
|
> query
| DESCRIBE PACKAGES POLICY "OMNI_DUMP"."Z_BASE"."Z_PACKAGES"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "language" "TEXT" "string"
< column "allowlist" "TEXT" "string"
< column "blocklist" "TEXT" "string"
< column "additional_creation_blocklist" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: time 2026-12-31T07:42:28.675-08:00
: string
| Z_PACKAGES
: string
| PYTHON
: string
| ['numpy','pandas==1.2.*']
: string
| ['x']
: null
: string
| few
> query
| SHOW BACKUP POLICIES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "schedule" "TEXT" "string"
< column "expire_after_days" "FIXED" "string" precision 38 scale 0
< column "has_retention_lock" "TEXT" "string"
< row
: time 2026-12-31T07:42:28.803-08:00
: string
| Z_BACKUP
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| OMNI_ROLE
: string
| ROLE
: string
| weekly
: string
| 1440 MINUTE
: string
| 7
: string
| false
> query
| SHOW CONTACTS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "email_distribution_list" "TEXT" "string"
< column "url" "TEXT" "string"
< column "entries_in_users" "FIXED" "int64" precision 9 scale 0
< column "users" "TEXT" "string"
< column "email_list" "TEXT" "string"
< row
: time 2026-12-31T07:42:28.496-08:00
: string
| A_MAILED
: string
| OMNI_DUMP
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
| a@example.com
: null
: string
| 0
: null
: string
| []
< row
: time 2026-12-31T07:42:28.326-08:00
: string
| Z_CONTACT
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| OMNI_ROLE
: string
| a contact
: string
| ROLE
: null
: null
: string
| 0
: null
: string
| []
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
: time 2026-12-31T07:42:05.142-08:00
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
: time 2026-12-31T07:42:05.353-08:00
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
: time 2026-12-31T07:42:27.221-08:00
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
| SHOW STREAMLITS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "title" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "query_warehouse" "TEXT" "string"
< column "url_id" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "idle_auto_shutdown_time_seconds" "FIXED" "string" precision 38 scale 0
< column "scheduled_tasks" "TEXT" "string"
< column "artifact_repositories" "TEXT" "string"
> query
| SHOW NOTEBOOKS IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "query_warehouse" "TEXT" "string"
< column "url_id" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "code_warehouse" "TEXT" "string"
> query
| SHOW DBT PROJECTS IN DATABASE "OMNI_DUMP"
< result
< column "external_access_integrations" "TEXT" "string"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "updated_on" "TIMESTAMP_LTZ" "time.Time"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "dbt_version" "TEXT" "string"
< column "default_version" "TEXT" "string"
< column "default_version_name" "TEXT" "string"
< column "default_version_alias" "TEXT" "string"
< column "default_version_location_uri" "TEXT" "string"
< column "default_version_source_location_uri" "TEXT" "string"
< column "dbt_snowflake_version" "TEXT" "string"
< column "default_target" "TEXT" "string"
< column "default_environment" "TEXT" "string"
< column "default_writeback" "TEXT" "string"
< column "auto_compile" "TEXT" "string"
< column "last_deployed_from" "OBJECT" "string"
> query
| SHOW MASKING POLICIES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
> query
| SHOW ROW ACCESS POLICIES IN DATABASE "OMNI_DUMP"
< error
| 000002 (0A000) "Unsupported feature 'ROW ACCESS POLICY'."
> query
| SHOW AGGREGATION POLICIES IN DATABASE "OMNI_DUMP"
< error
| 000002 (0A000) "Unsupported feature 'TOK_AGGREGATION_POLICIES'."
> query
| SHOW PROJECTION POLICIES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
> query
| SHOW JOIN POLICIES IN DATABASE "OMNI_DUMP"
< error
| 001003 (42000) "SQL compilation error:\nsyntax error line 1 at position 5 unexpected 'JOIN'."
> query
| SHOW PRIVACY POLICIES IN DATABASE "OMNI_DUMP"
< error
| 001003 (42000) "SQL compilation error:\nsyntax error line 1 at position 5 unexpected 'PRIVACY'."
> query
| SHOW STORAGE LIFECYCLE POLICIES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:42:29.066-08:00
: string
| Z_LIFECYCLE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| STORAGE_LIFECYCLE_POLICY
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
| {"ARCHIVE_FOR_DAYS":null,"ARCHIVE_TIER":"NULL"}
> query
| SHOW PASSWORD POLICIES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:42:29.202-08:00
: string
| Z_PASSWORD
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| PASSWORD_POLICY
: string
| OMNI_ROLE
: string
| long
: string
| ROLE
: string
|
> query
| SHOW SESSION POLICIES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:42:29.326-08:00
: string
| Z_SESSION
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| SESSION_POLICY
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
|
> query
| SHOW AUTHENTICATION POLICIES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:42:29.442-08:00
: string
| Z_AUTHENTICATION
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| AUTHENTICATION_POLICY
: string
| OMNI_ROLE
: string
| any
: string
| ROLE
: string
|
> query
| SHOW FEATURE POLICIES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:42:28.933-08:00
: string
| Z_FEATURE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| FEATURE_POLICY
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
|
> query
| SELECT GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_BARE"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_CLUSTERED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_DYNAMIC"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_DYNAMIC_ICEBERG"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_EXTERNAL"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_FILED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_FROZEN"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_GROUPED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_ICEBERG"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_INTERACTIVE"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_LAKE"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_PARTITIONED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_REFRESHED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_SERVED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_TYPED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_TYPED_LAKE"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_TYPED_SERVED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_UNSCHEDULED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."A_USER_PARTITIONED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."Z_FILED"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."Z_LAKE"', TRUE), GET_DDL('TABLE', '"OMNI_DUMP"."A_APP"."Z_SERVED"', TRUE), GET_DDL('TASK', '"OMNI_DUMP"."A_APP"."A_JOIN"', TRUE), GET_DDL('TASK', '"OMNI_DUMP"."A_APP"."A_LAST"', TRUE), GET_DDL('TASK', '"OMNI_DUMP"."A_APP"."A_LEAF"', TRUE), GET_DDL('TASK', '"OMNI_DUMP"."A_APP"."Z_ROOT"', TRUE), GET_DDL('TASK', '"OMNI_DUMP"."mixed Case"."a leaf"', TRUE), GET_DDL('TASK', '"OMNI_DUMP"."mixed Case"."a task"', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_CHAIN"(BOOLEAN)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_CHAIN"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_CHAIN"(NUMBER, BOOLEAN)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_CHAIN"(VARCHAR)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_OVERLOAD"(BOOLEAN)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_OVERLOAD"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_ROWS"()', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_SHARED"()', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_SUM"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_TWICE"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."A_TWICE"(VARCHAR, VARCHAR)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."Z_BASE"."Z_ALLOWED"(VARCHAR)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."Z_COUNT"()', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."A_APP"."Z_ONCE"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"OMNI_DUMP"."mixed Case"."f (n"(OMNI_DUMP."mixed Case"."my type", DATE)', TRUE), GET_DDL('PROCEDURE', '"OMNI_DUMP"."A_APP"."A_CLEAN"(NUMBER)', TRUE), GET_DDL('PROCEDURE', '"OMNI_DUMP"."A_APP"."A_OUT"(NUMBER, VARCHAR)', TRUE), GET_DDL('SEMANTIC_VIEW', '"OMNI_DUMP"."A_APP"."A_SEMANTIC"', TRUE), GET_DDL('CORTEX_AGENT', '"OMNI_DUMP"."A_APP"."A_AGENT"', TRUE), GET_DDL('POLICY', '"OMNI_DUMP"."Z_BASE"."Z_LIFECYCLE"', TRUE), GET_DDL('POLICY', '"OMNI_DUMP"."Z_BASE"."Z_PASSWORD"', TRUE), GET_DDL('POLICY', '"OMNI_DUMP"."Z_BASE"."Z_SESSION"', TRUE)
< result
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_BARE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_CLUSTERED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_DYNAMIC\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_DYNAMIC_ICEBERG\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_EXTERNAL\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_FILED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_FROZEN\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_GROUPED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_ICEBERG\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_INTERACTIVE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_LAKE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_PARTITIONED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_REFRESHED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_SERVED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_TYPED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_TYPED_LAKE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_TYPED_SERVED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_UNSCHEDULED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"A_USER_PARTITIONED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"Z_FILED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"Z_LAKE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI_DUMP\".\"A_APP\".\"Z_SERVED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI_DUMP\".\"A_APP\".\"A_JOIN\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI_DUMP\".\"A_APP\".\"A_LAST\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI_DUMP\".\"A_APP\".\"A_LEAF\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI_DUMP\".\"A_APP\".\"Z_ROOT\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI_DUMP\".\"MIXED CASE\".\"A LEAF\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI_DUMP\".\"MIXED CASE\".\"A TASK\"', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_CHAIN\"(BOOLEAN)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_CHAIN\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_CHAIN\"(NUMBER, BOOLEAN)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_CHAIN\"(VARCHAR)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_OVERLOAD\"(BOOLEAN)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_OVERLOAD\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_ROWS\"()', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_SHARED\"()', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_SUM\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_TWICE\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"A_TWICE\"(VARCHAR, VARCHAR)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"Z_BASE\".\"Z_ALLOWED\"(VARCHAR)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"Z_COUNT\"()', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"A_APP\".\"Z_ONCE\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI_DUMP\".\"MIXED CASE\".\"F (N\"(OMNI_DUMP.\"MIXED CASE\".\"MY TYPE\", DATE)', TRUE)" "TEXT" "string"
< column "GET_DDL('PROCEDURE', '\"OMNI_DUMP\".\"A_APP\".\"A_CLEAN\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('PROCEDURE', '\"OMNI_DUMP\".\"A_APP\".\"A_OUT\"(NUMBER, VARCHAR)', TRUE)" "TEXT" "string"
< column "GET_DDL('SEMANTIC_VIEW', '\"OMNI_DUMP\".\"A_APP\".\"A_SEMANTIC\"', TRUE)" "TEXT" "string"
< column "GET_DDL('CORTEX_AGENT', '\"OMNI_DUMP\".\"A_APP\".\"A_AGENT\"', TRUE)" "TEXT" "string"
< column "GET_DDL('POLICY', '\"OMNI_DUMP\".\"Z_BASE\".\"Z_LIFECYCLE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('POLICY', '\"OMNI_DUMP\".\"Z_BASE\".\"Z_PASSWORD\"', TRUE)" "TEXT" "string"
< column "GET_DDL('POLICY', '\"OMNI_DUMP\".\"Z_BASE\".\"Z_SESSION\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace external table OMNI_DUMP.A_APP.A_BARE
| location=@OMNI_DUMP.PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=(TYPE=JSON NULL_IF=())
| ;
: string
| create or replace dynamic table OMNI_DUMP.A_APP.A_CLUSTERED(
| 	"a b" WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='b') COMMENT 'it''s',
| 	REGION
| ) target_lag = '7 days' refresh_mode = FULL initialize = ON_SCHEDULE warehouse = OMNI_WH
|  COMMENT='x as y'
|  cluster by (REGION) as WITH Q AS (SELECT ID, REGION FROM OMNI_DUMP.A_APP.A_CHILD) SELECT ID, REGION FROM Q -- OMNI_DUMP.A_APP.A_CHILD;
| ;
: string
| create or replace dynamic table OMNI_DUMP.A_APP.A_DYNAMIC(
| 	ID
| ) WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='a')
|  target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
|  as SELECT ID FROM Z_BASE."Parent";
: string
| create or replace dynamic iceberg table OMNI_DUMP.A_APP.A_DYNAMIC_ICEBERG(
| 	ID
| ) WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='a')
|  target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH external_volume = 'SNOWFLAKE_MANAGED'  catalog = 'SNOWFLAKE'  ICEBERG_VERSION = 2 
|  as SELECT ID::INT AS ID FROM Z_BASE."Parent";
: string
| create or replace external table OMNI_DUMP.A_APP.A_EXTERNAL(
| 	C VARCHAR(16777216) AS (CAST(GET(VALUE, 'c1') AS VARCHAR)))
| location=@OMNI_DUMP.PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=Z_BASE.Z_CSV
| ;
: string
| create or replace external table OMNI_DUMP.A_APP.A_FILED(
| 	C NUMBER(38,0) AS (TO_NUMBER(GET(VALUE, 'c1'))),
| 	foreign key (C) references OMNI_DUMP.A_APP.Z_FILED(c d))
| location=@OMNI_DUMP.PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=Z_BASE.Z_CSV
| ;
: string
| create or replace transient dynamic table OMNI_DUMP.A_APP.A_FROZEN(
| 	ID
| ) target_lag = 'DOWNSTREAM' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH initialization_warehouse = OMNI_WH FROZEN WHERE (ID < 0)
|  as SELECT ID FROM Z_BASE."Parent";
: string
| create or replace dynamic table OMNI_DUMP.A_APP.A_GROUPED(
| 	REGION,
| 	N
| ) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
|  as SELECT REGION, COUNT(*) AS N FROM A_APP.A_CHILD GROUP BY REGION;
: string
| create or replace ICEBERG TABLE OMNI_DUMP.A_APP.A_ICEBERG (
| 	ID INT
| )
|  EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
|  ICEBERG_VERSION = 2
|  CATALOG = 'SNOWFLAKE';
: string
| create or replace INTERACTIVE TABLE OMNI_DUMP.A_APP.A_INTERACTIVE cluster by (ID)(
| 	ID NUMBER(38,0)
| );
: string
| create or replace ICEBERG TABLE OMNI_DUMP.A_APP.A_LAKE cluster by (ID)(
| 	ID INT,
| 	"o p" OBJECT(a b INT, D e ARRAY(LONG), F OBJECT(g,h STRING)) NOT NULL,
| 	M MAP(STRING, INT),
| 	"select" INT DEFAULT 1,
| 	constraint A_LAKE_KEY foreign key (ID) references OMNI_DUMP.A_APP.Z_LAKE(ID)
| )
|  EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
|  ICEBERG_VERSION = 3
|  CATALOG = 'SNOWFLAKE';
: string
| create or replace external table OMNI_DUMP.A_APP.A_PARTITIONED(
| 	P VARCHAR(16777216) AS (SPLIT_PART(METADATA$FILENAME, '/', 1)),
| 	C VARCHAR(16777216) AS (CAST(GET(VALUE, 'c1') AS VARCHAR)))
| partition by (P)
| location=@OMNI_DUMP.PUBLIC.Z_BUCKET/
| refresh_on_create=false
| auto_refresh=false
| pattern='.*[.]csvx'
| file_format=(TYPE=CSV SKIP_HEADER=1)
| COMMENT='partitioned'
| ;
: string
| create or replace interactive table OMNI_DUMP.A_APP.A_REFRESHED(
| 	ID COMMENT 'one'
| ) target_lag = '7 days' warehouse = OMNI_WH
|  COMMENT='refreshed'
|  cluster by (ID) as SELECT ID FROM Z_BASE."Parent";
: string
| create or replace INTERACTIVE TABLE OMNI_DUMP.A_APP.A_SERVED cluster by (ID)(
| 	ID NUMBER(38,0),
| 	foreign key (ID) references OMNI_DUMP.A_APP.Z_SERVED(ID)
| );
: string
| create or replace dynamic table OMNI_DUMP.A_APP.A_TYPED(
| 	ID COMMENT 'short',
| 	REGION,
| 	AMOUNT
| ) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
|  as SELECT ID, REGION, AMOUNT::VARCHAR FROM A_APP.A_CHILD;
: string
| create or replace dynamic iceberg table OMNI_DUMP.A_APP.A_TYPED_LAKE(
| 	ID
| )
|  PARTITION BY (ID) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH external_volume = 'SNOWFLAKE_MANAGED'  catalog = 'SNOWFLAKE'  ICEBERG_VERSION = 2 
|  as SELECT ID::INT AS ID FROM Z_BASE."Parent";
: string
| create or replace interactive table OMNI_DUMP.A_APP.A_TYPED_SERVED(
| 	ID,
| 	R
| ) target_lag = '7 days' warehouse = OMNI_WH
|  cluster by (ID) as SELECT ID, REGION FROM A_APP.A_CHILD;
: string
| create or replace dynamic table OMNI_DUMP.A_APP.A_UNSCHEDULED(
| 	ID
| ) refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH scheduler = DISABLE
|  as SELECT ID FROM Z_BASE."Parent";
: string
| create or replace external table OMNI_DUMP.A_APP.A_USER_PARTITIONED(
| 	P VARCHAR(16777216) AS (CAST(GET(PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION), 'P') AS VARCHAR)))
| partition by (P)
| location=@OMNI_DUMP.PUBLIC.Z_BUCKET/none/
| file_format=(TYPE=PARQUET NULL_IF=())
| partition_type=USER_SPECIFIED
| ;
: string
| create or replace external table OMNI_DUMP.A_APP.Z_FILED(
| 	"c d" NUMBER(38,0) AS (TO_NUMBER(GET(VALUE, 'c1'))) NOT NULL,
| 	S VARCHAR(3) AS (CAST(GET(VALUE, 'c2') AS VARCHAR(3))) WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='b'),
| 	unique (S),
| 	constraint Z_FILED_KEY primary key ("c d"))
| location=@OMNI_DUMP.PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=(TYPE=CSV FIELD_DELIMITER='\t' NULL_IF=('', 'x''y'))
| ;
: string
| create or replace ICEBERG TABLE OMNI_DUMP.A_APP.Z_LAKE (
| 	ID INT NOT NULL WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='b'),
| 	L LONG,
| 	D DECIMAL(12, 2),
| 	S STRING NOT NULL COMMENT 'it''s',
| 	T TIMESTAMP_NTZ(6),
| 	constraint Z_ONCE unique (S),
| 	check (ID > 0),
| 	constraint Z_SOME check (S <> 'x, y)'),
| 	primary key (ID)
| )
|  PARTITION BY (S, BUCKET(4, ID), DAY(T)) WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='a')
| COMMENT='a lake'
|  ERROR_LOGGING = true 
|
|  EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
|  ICEBERG_VERSION = 2
|  CATALOG = 'SNOWFLAKE';
: string
| create or replace INTERACTIVE TABLE OMNI_DUMP.A_APP.Z_SERVED cluster by (ID)(
| 	ID NUMBER(38,0) NOT NULL,
| 	O OBJECT(a b NUMBER(38,0), X VARCHAR(3)) NOT NULL,
| 	S VARCHAR(16777216) DEFAULT 'x' WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='a') COMMENT 'a letter',
| 	primary key (ID)
| )COMMENT='served'
| ;
: string
| create or replace task OMNI_DUMP.A_APP.A_JOIN
| 	warehouse=OMNI_WH
| 	after OMNI_DUMP.A_APP.A_LEAF, OMNI_DUMP.A_APP.Z_ROOT
| 	when SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
| 	as SELECT 1;
: string
| create or replace task OMNI_DUMP.A_APP.A_LAST
| 	warehouse=OMNI_WH
| 	finalize=OMNI_DUMP.A_APP.Z_ROOT
| 	as SELECT 1;
: string
| create or replace task OMNI_DUMP.A_APP.A_LEAF
|  WITH TAG (OMNI_DUMP.Z_BASE.Z_TAG='a')
| 	warehouse=OMNI_WH
| 	COMMENT='after the root'
| 	after OMNI_DUMP.A_APP.Z_ROOT
| 	as BEGIN
|   CALL OMNI_DUMP.A_APP.A_CLEAN(1);
|   INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
| END;
: string
| create or replace task OMNI_DUMP.A_APP.Z_ROOT
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	when SYSTEM$STREAM_HAS_DATA('OMNI_DUMP.A_APP.A_STREAM')
| 	as INSERT INTO OMNI_DUMP.Z_BASE.Z_MAPPING SELECT 'x', WORD FROM OMNI_DUMP.A_APP.A_STREAM;
: string
| create or replace task OMNI_DUMP."mixed Case"."a leaf"
| 	warehouse=OMNI_WH
| 	after OMNI_DUMP."mixed Case"."a task"
| 	as SELECT 'a;b';
: string
| create or replace task OMNI_DUMP."mixed Case"."a task"
| 	warehouse=OMNI_WH
| 	schedule='USING CRON 0 0 * * * UTC'
| 	config='{"a":1}'
| 	SUSPEND_TASK_AFTER_NUM_FAILURES=3
| 	TIMEZONE='UTC'
| 	USER_TASK_TIMEOUT_MS=100000
| 	COMMENT='it''s \\\\ \"quoted\"'
| 	allow_overlapping_execution=true
| 	as SELECT 1;
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_CHAIN("X" BOOLEAN)
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'OMNI_DUMP.A_APP.A_CHAIN(X::VARCHAR)';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_CHAIN("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'SELECT OMNI_DUMP.A_APP.A_CHAIN(X, TRUE)';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_CHAIN("X" NUMBER(38,0), "Y" BOOLEAN)
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'OMNI_DUMP.A_APP.A_CHAIN(TRUE)';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_CHAIN("X" VARCHAR)
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS '1';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_OVERLOAD("X" BOOLEAN)
| RETURNS VARCHAR
| LANGUAGE SQL
| AS 'OMNI_DUMP.A_APP.A_OVERLOAD(1)';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_OVERLOAD("X" NUMBER(38,0))
| RETURNS VARCHAR
| LANGUAGE SQL
| AS 'X::VARCHAR';
: string
| CREATE OR REPLACE SECURE FUNCTION OMNI_DUMP.A_APP.A_ROWS()
| RETURNS TABLE ("ID" NUMBER(38,0))
| LANGUAGE SQL
| AS 'SELECT ID FROM OMNI_DUMP.A_APP.A_VIEW';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_SHARED()
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'OMNI_DUMP.A_APP.Z_COUNT()';
: string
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
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_TWICE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'OMNI_DUMP.A_APP.Z_ONCE(X) * 2';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.A_TWICE("X" VARCHAR, "Y" VARCHAR DEFAULT 'y')
| RETURNS VARCHAR
| LANGUAGE JAVASCRIPT
| AS 'return X + Y + "OMNI_DUMP.A_APP";';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.Z_BASE.Z_ALLOWED("R" VARCHAR)
| RETURNS BOOLEAN
| LANGUAGE SQL
| COMMENT='reads a table'
| AS ' EXISTS (SELECT 1 FROM OMNI_DUMP.Z_BASE.Z_MAPPING M WHERE M.REGION = R AND ''OMNI_DUMP.Z_BASE.Z_MAPPING'' <> '''') ';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.Z_COUNT()
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'SELECT COUNT(*) FROM OMNI_DUMP.A_APP.A_SHARED';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP.A_APP.Z_ONCE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'X';
: string
| CREATE OR REPLACE FUNCTION OMNI_DUMP."mixed Case"."f (n"("p, q" OMNI_DUMP."mixed Case"."my type", "D" DATE DEFAULT '2026-01-01')
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS '1';
: string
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
: string
| CREATE OR REPLACE PROCEDURE OMNI_DUMP.A_APP.A_OUT("X" NUMBER(38,0), "OUT" OUT VARCHAR)
| RETURNS VARCHAR
| LANGUAGE SQL
| EXECUTE AS OWNER
| AS 'BEGIN "OUT" := X; RETURN 1; END';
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
: string
| create or replace agent OMNI_DUMP.A_APP.A_AGENT
| comment='answers'
| from specification
| $$
| instructions:
|   response: "Read OMNI_DUMP.A_APP.A_CHILD"
| $$;
: string
| create or replace storage lifecycle policy OMNI_DUMP.Z_BASE.Z_LIFECYCLE as (A NUMBER(38,0)) 
| returns BOOLEAN ->
| A > 1
| ;
: string
| create or replace password policy OMNI_DUMP.Z_BASE.Z_PASSWORD PASSWORD_MIN_LENGTH=12 PASSWORD_MAX_LENGTH=256 PASSWORD_MIN_UPPER_CASE_CHARS=1 PASSWORD_MIN_LOWER_CASE_CHARS=1 PASSWORD_MIN_NUMERIC_CHARS=1 PASSWORD_MIN_SPECIAL_CHARS=0 PASSWORD_MIN_AGE_DAYS=0 PASSWORD_MAX_AGE_DAYS=90 PASSWORD_MAX_RETRIES=5 PASSWORD_LOCKOUT_TIME_MINS=15 PASSWORD_HISTORY=5 COMMENT='long' ;
: string
| create or replace session policy OMNI_DUMP.Z_BASE.Z_SESSION SESSION_IDLE_TIMEOUT_MINS=30 SESSION_UI_IDLE_TIMEOUT_MINS=1080 SESSION_MAX_LIFESPAN_MINS=0 SESSION_UI_MAX_LIFESPAN_MINS=0 ALLOWED_SECONDARY_ROLES=('ALL') BLOCKED_SECONDARY_ROLES=() AGENT_RESTRICTED_SESSION_SCOPE=NULL ;
> query
| SELECT GET_DDL('POLICY', '"OMNI_DUMP"."Z_BASE"."Z_AUTHENTICATION"', TRUE), GET_DDL('POLICY', '"OMNI_DUMP"."Z_BASE"."Z_FEATURE"', TRUE)
< result
< column "GET_DDL('POLICY', '\"OMNI_DUMP\".\"Z_BASE\".\"Z_AUTHENTICATION\"', TRUE)" "TEXT" "string"
< column "GET_DDL('POLICY', '\"OMNI_DUMP\".\"Z_BASE\".\"Z_FEATURE\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace authentication policy OMNI_DUMP.Z_BASE.Z_AUTHENTICATION AUTHENTICATION_METHODS=('ALL') CLIENT_TYPES=('ALL') CLIENT_POLICY=() SECURITY_INTEGRATIONS=('ALL') MFA_ENROLLMENT=REQUIRED_PASSWORD_ONLY MFA_POLICY=(ENFORCE_MFA_ON_EXTERNAL_AUTHENTICATION='NONE',ALLOWED_METHODS=('ALL')) PAT_POLICY=(DEFAULT_EXPIRY_IN_DAYS=15,REQUIRE_ROLE_RESTRICTION_FOR_PERSON_USERS=false,NETWORK_POLICY_EVALUATION=ENFORCED_REQUIRED,REQUIRE_ROLE_RESTRICTION_FOR_SERVICE_USERS=true,MAX_EXPIRY_IN_DAYS=365,BLOCKED_ROLES_LIST=()) WORKLOAD_IDENTITY_POLICY=(ALLOWED_AWS_PARTITIONS=('ALL'),ALLOWED_OIDC_ISSUERS=('ALL'),ALLOWED_PROVIDERS=('ALL'),ALLOWED_AZURE_ISSUERS=('ALL'),ALLOWED_AWS_ACCOUNTS=('ALL')) COMMENT='any' ;
: string
| create or replace feature policy OMNI_DUMP.Z_BASE.Z_FEATURE BLOCKED_OBJECT_TYPES_FOR_CREATION=() ;
> query
| SHOW DYNAMIC TABLES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "cluster_by" "TEXT" "string"
< column "rows" "FIXED" "string" precision 38 scale 0
< column "bytes" "FIXED" "string" precision 38 scale 0
< column "owner" "TEXT" "string"
< column "target_lag" "TEXT" "string"
< column "refresh_mode" "TEXT" "string"
< column "refresh_mode_reason" "TEXT" "string"
< column "warehouse" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "text" "TEXT" "string"
< column "automatic_clustering" "TEXT" "string"
< column "scheduling_state" "TEXT" "string"
< column "last_suspended_on" "TIMESTAMP_LTZ" "time.Time"
< column "is_clone" "TEXT" "string"
< column "is_replica" "TEXT" "string"
< column "is_iceberg" "TEXT" "string"
< column "data_timestamp" "TIMESTAMP_LTZ" "time.Time"
< column "owner_role_type" "TEXT" "string"
< column "execute_as_user" "TEXT" "string"
< column "secondary_role_names" "TEXT" "string"
< column "insert_only_inputs" "TEXT" "string"
< column "immutable_where" "TEXT" "string"
< column "initialization_warehouse" "TEXT" "string"
< column "backfill_from" "TEXT" "string"
< column "scheduler" "TEXT" "string"
< column "frozen_where" "TEXT" "string"
< column "configured_refresh_mode" "TEXT" "string"
< row
: time 2026-12-31T07:41:56.331-08:00
: string
| A_CLUSTERED
: string
| OMNI_DUMP
: string
| A_APP
: string
| LINEAR(REGION)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| FULL
: null
: string
| OMNI_WH
: string
| x as y
: string
|
| CREATE DYNAMIC TABLE A_APP.A_CLUSTERED ("a b" COMMENT 'it''s', REGION) CLUSTER BY (REGION)
|   DATA_RETENTION_TIME_IN_DAYS = 0 COMMENT = 'x as y' lag = '7 days' refresh_mode = 'FULL' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH AS WITH Q AS (SELECT ID, REGION FROM OMNI_DUMP.A_APP.A_CHILD) SELECT ID, REGION FROM Q -- OMNI_DUMP.A_APP.A_CHILD;
| ;
: string
| ON
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| FULL
< row
: time 2026-12-31T07:41:54.427-08:00
: string
| A_DYNAMIC
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| CREATE DYNAMIC TABLE A_APP.A_DYNAMIC lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH AS SELECT ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:42:01.243-08:00
: string
| A_DYNAMIC_ICEBERG
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| CREATE DYNAMIC ICEBERG TABLE A_APP.A_DYNAMIC_ICEBERG EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED' CATALOG = 'SNOWFLAKE' lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH AS SELECT ID::INT AS ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| true
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:41:57.564-08:00
: string
| A_FROZEN
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| DOWNSTREAM
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| CREATE TRANSIENT DYNAMIC TABLE A_APP.A_FROZEN FROZEN WHERE (ID < 0) lag = 'DOWNSTREAM' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH AS SELECT ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: string
| IMMUTABLE WHERE (ID < 0)
: string
| OMNI_WH
: null
: null
: string
| FROZEN WHERE (ID < 0)
: string
| AUTO
< row
: time 2026-12-31T07:41:57.079-08:00
: string
| A_GROUPED
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
| CREATE DYNAMIC TABLE A_APP.A_GROUPED lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH AS SELECT REGION, COUNT(*) AS N FROM A_APP.A_CHILD GROUP BY REGION;
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:41:58.134-08:00
: string
| A_TYPED
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| CREATE DYNAMIC TABLE A_APP.A_TYPED (ID NUMBER(5,0) NOT NULL COMMENT 'short', REGION, AMOUNT VARCHAR(40) COLLATE 'en-ci') REQUIRE USER lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH AS SELECT ID, REGION, AMOUNT::VARCHAR FROM A_APP.A_CHILD;
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:41:59.852-08:00
: string
| A_TYPED_LAKE
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| CREATE DYNAMIC ICEBERG TABLE A_APP.A_TYPED_LAKE (ID INT NOT NULL) PARTITION BY (ID) EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED' CATALOG = 'SNOWFLAKE' lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH AS SELECT ID::INT AS ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| true
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:42:00.773-08:00
: string
| A_UNSCHEDULED
: string
| OMNI_DUMP
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
|
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| CREATE DYNAMIC TABLE A_APP.A_UNSCHEDULED SCHEDULER = DISABLE refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH AS SELECT ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: string
| DISABLE
: null
: string
| AUTO
> query
| SHOW INTERACTIVE TABLES IN DATABASE "OMNI_DUMP"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "cluster_by" "TEXT" "string"
< column "rows" "FIXED" "string" precision 38 scale 0
< column "bytes" "FIXED" "string" precision 38 scale 0
< column "owner" "TEXT" "string"
< column "target_lag" "TEXT" "string"
< column "refresh_warehouse" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "text" "TEXT" "string"
< column "scheduling_state" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "initialization_warehouse" "TEXT" "string"
< column "last_completed_refresh_state" "TEXT" "string"
< column "latest_data_timestamp" "TIMESTAMP_LTZ" "time.Time"
< row
: time 2026-12-31T07:41:55.354-08:00
: string
| A_INTERACTIVE
: string
| OMNI_DUMP
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: null
: null
: string
|
: null
: null
: string
| ROLE
: null
: null
: null
< row
: time 2026-12-31T07:42:03.886-08:00
: string
| A_REFRESHED
: string
| OMNI_DUMP
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| OMNI_WH
: string
| refreshed
: string
|
| create  dynamic table A_APP.A_REFRESHED (ID COMMENT 'one') CLUSTER BY (ID) COMMENT = 'refreshed' lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_CREATE' warehouse = OMNI_WH AS SELECT ID FROM Z_BASE."Parent";
: string
| ACTIVE
: string
| ROLE
: string
|
: string
| SUCCEEDED
: time 2026-12-31T07:42:04.172-08:00
< row
: time 2026-12-31T07:42:03.59-08:00
: string
| A_SERVED
: string
| OMNI_DUMP
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: null
: null
: string
|
: null
: null
: string
| ROLE
: null
: null
: null
< row
: time 2026-12-31T07:41:58.559-08:00
: string
| A_TYPED_SERVED
: string
| OMNI_DUMP
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| OMNI_WH
: string
|
: string
|
| create  dynamic table A_APP.A_TYPED_SERVED (ID NUMBER(5,0), R) CLUSTER BY (ID) lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_CREATE' warehouse = OMNI_WH AS SELECT ID, REGION FROM A_APP.A_CHILD;
: string
| ACTIVE
: string
| ROLE
: string
|
: string
| SUCCEEDED
: time 2026-12-31T07:41:58.958-08:00
< row
: time 2026-12-31T07:42:03.314-08:00
: string
| Z_SERVED
: string
| OMNI_DUMP
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: null
: null
: string
| served
: null
: null
: string
| ROLE
: null
: null
: null
> query
| SHOW TAGS IN ACCOUNT
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "allowed_values" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "propagate" "TEXT" "string"
< column "on_conflict" "TEXT" "string"
< column "multi_value" "TEXT" "string"
< row
: time 2026-12-31T07:41:41.912-08:00
: string
| Z_TAG
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| OMNI_ROLE
: string
| a tag
: string
| ["a","b"]
: string
| ROLE
: null
: null
: null
< row
: time 2026-05-14T00:01:03.078-07:00
: string
| PRODUCT_CATEGORY
: string
| SNOWFLAKE
: string
| ALERT
: string
|
: string
| Product category for an alert (mirrors the alert template product taxonomy: OPENFLOW, DATA_QUALITY, DATA_LOADING, TASKS, DYNAMIC_TABLES, SNOWPIPE, SNOWPIPE_STREAMING, ICEBERG, SNOWPARK, FUNCTIONS, CORTEX_SEARCH, CORTEX_ANALYST, CORTEX_AGENT, WAREHOUSE, BILLING, CORTEX, STORAGE, DATA_TRANSFER, SECURITY, REPLICATION)
: string
| ["OPENFLOW","DATA_QUALITY","DATA_LOADING","TASKS","DYNAMIC_TABLES","SNOWPIPE","SNOWPIPE_STREAMING","ICEBERG","SNOWPARK","FUNCTIONS","CORTEX_SEARCH","CORTEX_ANALYST","CORTEX_AGENT","WAREHOUSE","BILLING","CORTEX","STORAGE","DATA_TRANSFER","SECURITY","REPLICATION"]
: string
|
: null
: null
: null
< row
: time 2026-05-14T00:01:03.994-07:00
: string
| SUBCATEGORY
: string
| SNOWFLAKE
: string
| ALERT
: string
|
: string
| Subcategory for an alert (mirrors the alert template subcategory taxonomy: GENERAL_CONNECTORS, GENERAL_RUNTIME, GENERAL_RUNTIME_GEN2, CHANGE_DATA_CAPTURE, CHANGE_DATA_CAPTURE_GEN2, GENERAL_CONNECTORS_GEN2, REFRESH_STATUS)
: string
| ["GENERAL_CONNECTORS","GENERAL_RUNTIME","GENERAL_RUNTIME_GEN2","CHANGE_DATA_CAPTURE","CHANGE_DATA_CAPTURE_GEN2","GENERAL_CONNECTORS_GEN2","REFRESH_STATUS"]
: string
|
: null
: null
: null
< row
: time 2026-03-24T16:01:15.766-07:00
: string
| CERTIFICATION_STATUS
: string
| SNOWFLAKE
: string
| CORE
: string
|
: string
| Indicates the current validation and readiness level of the data for production use.
: string
| ["DRAFT","TO BE REVIEWED","IN REVIEW","CERTIFIED","REJECTED","DEPRECATED"]
: string
|
: null
: null
: null
< row
: time 2025-06-24T02:08:46.389-07:00
: string
| SKIP_SENSITIVE_DATA_CLASSIFICATION
: string
| SNOWFLAKE
: string
| CORE
: string
|
: string
| Whether or not to exclude the object from sensitive data classification.
: string
| ["TRUE","FALSE"]
: string
|
: null
: null
: null
< row
: time 2026-07-29T15:58:42.507-07:00
: string
| CERTIFICATION_STATUS
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Indicates the current validation and readiness level of the data for production use.
: string
| ["DRAFT","TO BE REVIEWED","IN REVIEW","CERTIFIED","REJECTED","DEPRECATED"]
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-07-29T15:58:42.741-07:00
: string
| CORTEX_EXTENSION_CATEGORIES
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Category label for a Cortex Extension object.
: string
| ["uncategorized"]
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-07-29T15:58:42.403-07:00
: string
| COST_CENTER
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Associates data with a cost center for cost allocation and management.
: null
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-08-04T05:27:48.593-07:00
: string
| ENVIRONMENT
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Identifies the deployment environment an object belongs to (production, staging, test, or development).
: string
| ["PRODUCTION","STAGING","TEST","DEVELOPMENT"]
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-08-04T05:27:48.735-07:00
: string
| PROJECT
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Associates an object with a project for organization and cost tracking.
: null
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-08-04T05:27:48.875-07:00
: string
| SENSITIVITY
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Classifies the sensitivity level of data on an object or column. Allowed values are ordered from most to least sensitive. If you are on Enterprise Edition or higher, a role with APPLY TAG ON ACCOUNT can enable automatic propagation by running ALTER TAG SNOWFLAKE.TAGS.SENSITIVITY SET PROPAGATE = ON_DEPENDENCY_AND_DATA_MOVEMENT ON_CONFLICT = ALLOWED_VALUES_SEQUENCE, which makes the most sensitive value win on conflict.
: string
| ["RESTRICTED","CONFIDENTIAL","INTERNAL","PUBLIC"]
: string
| APPLICATION
: null
: null
: null
> query
| SELECT 0 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_AUTO"', 'table')) UNION ALL SELECT 1 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_CHILD"', 'table')) UNION ALL SELECT 2 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_CLUSTERED"', 'table')) UNION ALL SELECT 3 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_COUNTED"', 'table')) UNION ALL SELECT 4 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_DYNAMIC"', 'table')) UNION ALL SELECT 5 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_DYNAMIC_ICEBERG"', 'table')) UNION ALL SELECT 6 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_EVENTS"', 'table')) UNION ALL SELECT 7 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_FROZEN"', 'table')) UNION ALL SELECT 8 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_GROUPED"', 'table')) UNION ALL SELECT 9 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_HYBRID"', 'table')) UNION ALL SELECT 10 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_ICEBERG"', 'table')) UNION ALL SELECT 11 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_INTERACTIVE"', 'table')) UNION ALL SELECT 12 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_INTERVALS"', 'table')) UNION ALL SELECT 13 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_KEYS"', 'table')) UNION ALL SELECT 14 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_LAKE"', 'table')) UNION ALL SELECT 15 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_NESTED"', 'table')) UNION ALL SELECT 16 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_OPTIONS"', 'table')) UNION ALL SELECT 17 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_REFRESHED"', 'table')) UNION ALL SELECT 18 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_SELECTED"', 'table')) UNION ALL SELECT 19 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_SERVED"', 'table')) UNION ALL SELECT 20 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_TAGGED"', 'table')) UNION ALL SELECT 21 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_TRANSIENT"', 'table')) UNION ALL SELECT 22 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_TYPED"', 'table')) UNION ALL SELECT 23 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_TYPED_LAKE"', 'table')) UNION ALL SELECT 24 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_TYPED_SERVED"', 'table')) UNION ALL SELECT 25 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_TYPES"', 'table')) UNION ALL SELECT 26 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_UNSCHEDULED"', 'table')) UNION ALL SELECT 27 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."NEXTVAL"', 'table')) UNION ALL SELECT 28 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."Z_HYBRID"', 'table')) UNION ALL SELECT 29 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."Z_LAKE"', 'table')) UNION ALL SELECT 30 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."Z_SERVED"', 'table')) UNION ALL SELECT 31 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_BARE"', 'table')) UNION ALL SELECT 32 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_EXTERNAL"', 'table')) UNION ALL SELECT 33 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_FILED"', 'table')) UNION ALL SELECT 34 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_PARTITIONED"', 'table')) UNION ALL SELECT 35 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_USER_PARTITIONED"', 'table')) UNION ALL SELECT 36 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."Z_FILED"', 'table')) UNION ALL SELECT 37 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_CTE"', 'table')) UNION ALL SELECT 38 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_RECURSIVE"', 'table')) UNION ALL SELECT 39 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_RENAMED"', 'table')) UNION ALL SELECT 40 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_SECURE"', 'table')) UNION ALL SELECT 41 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_SHARED"', 'table')) UNION ALL SELECT 42 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_STREAMED"', 'table')) UNION ALL SELECT 43 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."A_VIEW"', 'table')) UNION ALL SELECT 44 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."Z_CTE"', 'table')) UNION ALL SELECT 45 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_APP"."Z_VIEW"', 'table')) UNION ALL SELECT 46 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."A_SET"."A_COLLATED"', 'table')) UNION ALL SELECT 47 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."Z_BASE"."Parent"', 'table')) UNION ALL SELECT 48 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."Z_BASE"."Z_MAPPING"', 'table')) UNION ALL SELECT 49 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"OMNI_DUMP"."mixed Case"."t.1"', 'table'))
< result
< column "N" "FIXED" "int64" precision 2 scale 0
< column "TAG_DATABASE" "TEXT" "string"
< column "TAG_SCHEMA" "TEXT" "string"
< column "TAG_NAME" "TEXT" "string"
< column "TAG_VALUE" "TEXT" "string"
< column "LEVEL" "TEXT" "string"
< column "OBJECT_DATABASE" "TEXT" "string"
< column "OBJECT_SCHEMA" "TEXT" "string"
< column "OBJECT_NAME" "TEXT" "string"
< column "DOMAIN" "TEXT" "string"
< column "COLUMN_NAME" "TEXT" "string"
< column "APPLY_METHOD" "TEXT" "string"
< row
: string
| 0
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_AUTO
: string
| COLUMN
: string
| ID
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| COLUMN
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| ID
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| PARENT_ID
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| SELF_ID
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| AMOUNT
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| AGE
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| FLAG
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| SEEN
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| DATA
: null
< row
: string
| 2
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CLUSTERED
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 2
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| COLUMN
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CLUSTERED
: string
| COLUMN
: string
| a b
: null
< row
: string
| 3
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_COUNTED
: string
| COLUMN
: string
| FLAG
: null
< row
: string
| 4
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_DYNAMIC
: string
| COLUMN
: string
| ID
: null
< row
: string
| 5
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_DYNAMIC_ICEBERG
: string
| COLUMN
: string
| ID
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| TIMESTAMP
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| START_TIMESTAMP
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| OBSERVED_TIMESTAMP
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| TRACE
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RESOURCE
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RESOURCE_ATTRIBUTES
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| SCOPE
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| SCOPE_ATTRIBUTES
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RECORD_TYPE
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RECORD
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RECORD_ATTRIBUTES
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| EXEMPLARS
: null
< row
: string
| 7
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_FROZEN
: string
| COLUMN
: string
| ID
: null
< row
: string
| 8
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_GROUPED
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 8
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_GROUPED
: string
| COLUMN
: string
| N
: null
< row
: string
| 9
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_HYBRID
: string
| COLUMN
: string
| ID
: null
< row
: string
| 9
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_HYBRID
: string
| COLUMN
: string
| Z_ID
: null
< row
: string
| 10
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_ICEBERG
: string
| COLUMN
: string
| ID
: null
< row
: string
| 11
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_INTERACTIVE
: string
| COLUMN
: string
| ID
: null
< row
: string
| 12
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_INTERVALS
: string
| COLUMN
: string
| Y
: null
< row
: string
| 12
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_INTERVALS
: string
| COLUMN
: string
| D
: null
< row
: string
| 12
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_INTERVALS
: string
| COLUMN
: string
| S
: null
< row
: string
| 12
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_INTERVALS
: string
| COLUMN
: string
| YE
: null
< row
: string
| 13
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| COLUMN
: string
| A
: null
< row
: string
| 13
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| COLUMN
: string
| B
: null
< row
: string
| 13
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| COLUMN
: string
| C
: null
< row
: string
| 13
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_KEYS
: string
| COLUMN
: string
| d e
: null
< row
: string
| 14
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_LAKE
: string
| COLUMN
: string
| ID
: null
< row
: string
| 14
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_LAKE
: string
| COLUMN
: string
| o p
: null
< row
: string
| 14
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_LAKE
: string
| COLUMN
: string
| M
: null
< row
: string
| 14
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_LAKE
: string
| COLUMN
: string
| select
: null
< row
: string
| 15
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| O
: null
< row
: string
| 15
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| A
: null
< row
: string
| 15
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| M
: null
< row
: string
| 15
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| V
: null
< row
: string
| 15
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| NO_KEYS
: null
< row
: string
| 15
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| LISTED
: null
< row
: string
| 15
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| ANY_KEYS
: null
< row
: string
| 16
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_OPTIONS
: string
| COLUMN
: string
| ID
: null
< row
: string
| 16
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_OPTIONS
: string
| COLUMN
: string
| S
: null
< row
: string
| 17
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_REFRESHED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 18
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| V
: null
< row
: string
| 18
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| A
: null
< row
: string
| 18
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| M
: null
< row
: string
| 18
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| O
: null
< row
: string
| 18
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| SA
: null
< row
: string
| 18
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| T
: null
< row
: string
| 18
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| B
: null
< row
: string
| 19
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SERVED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 20
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| COLUMN
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TAGGED
: string
| COLUMN
: string
| ONLY_ONE
: null
< row
: string
| 21
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TRANSIENT
: string
| COLUMN
: string
| WORD
: null
< row
: string
| 22
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 22
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPED
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 22
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPED
: string
| COLUMN
: string
| AMOUNT
: null
< row
: string
| 23
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPED_LAKE
: string
| COLUMN
: string
| ID
: null
< row
: string
| 24
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPED_SERVED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 24
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPED_SERVED
: string
| COLUMN
: string
| R
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| V
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| A
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| M
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| O
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| SA
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| SO
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| B
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| T
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| C
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| F
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| G
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| GM
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| L
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| TZ
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| D
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| U
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| S
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| N
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| MINE
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| VC
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| Q
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| K
: null
< row
: string
| 26
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_UNSCHEDULED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 27
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| NEXTVAL
: string
| COLUMN
: string
| ID
: null
< row
: string
| 28
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| ID
: null
< row
: string
| 28
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| NOTE
: null
< row
: string
| 28
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| a, b
: null
< row
: string
| 28
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| C
: null
< row
: string
| 28
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| D
: null
< row
: string
| 29
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| L
: null
< row
: string
| 29
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| D
: null
< row
: string
| 29
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| S
: null
< row
: string
| 29
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| T
: null
< row
: string
| 29
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| COLUMN
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| ID
: null
< row
: string
| 30
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_SERVED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 30
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_SERVED
: string
| COLUMN
: string
| O
: null
< row
: string
| 30
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| COLUMN
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_SERVED
: string
| COLUMN
: string
| S
: null
< row
: string
| 31
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_BARE
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 32
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EXTERNAL
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 32
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EXTERNAL
: string
| COLUMN
: string
| C
: null
< row
: string
| 33
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_FILED
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 33
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_FILED
: string
| COLUMN
: string
| C
: null
< row
: string
| 34
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_PARTITIONED
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 34
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_PARTITIONED
: string
| COLUMN
: string
| P
: null
< row
: string
| 34
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_PARTITIONED
: string
| COLUMN
: string
| C
: null
< row
: string
| 35
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_USER_PARTITIONED
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 35
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_USER_PARTITIONED
: string
| COLUMN
: string
| P
: null
< row
: string
| 36
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_FILED
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 36
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_FILED
: string
| COLUMN
: string
| c d
: null
< row
: string
| 36
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| COLUMN
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_FILED
: string
| COLUMN
: string
| S
: null
< row
: string
| 37
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CTE
: string
| COLUMN
: string
| N
: null
< row
: string
| 38
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_RECURSIVE
: string
| COLUMN
: string
| N
: null
< row
: string
| 39
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| COLUMN
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_RENAMED
: string
| COLUMN
: string
| as
: null
< row
: string
| 40
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SECURE
: string
| COLUMN
: string
| ONE
: null
< row
: string
| 41
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SHARED
: string
| COLUMN
: string
| N
: null
< row
: string
| 42
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_STREAMED
: string
| COLUMN
: string
| FLAG
: null
< row
: string
| 43
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_VIEW
: string
| COLUMN
: string
| ID
: null
< row
: string
| 43
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_VIEW
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 44
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_CTE
: string
| COLUMN
: string
| N
: null
< row
: string
| 45
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_VIEW
: string
| COLUMN
: string
| ID
: null
< row
: string
| 45
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_VIEW
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 45
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_VIEW
: string
| COLUMN
: string
| AMOUNT
: null
< row
: string
| 46
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| A_SET
: string
| A_COLLATED
: string
| COLUMN
: string
| S
: null
< row
: string
| 47
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Parent
: string
| COLUMN
: string
| ID
: null
< row
: string
| 47
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Parent
: string
| COLUMN
: string
| BORN
: null
< row
: string
| 47
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Parent
: string
| COLUMN
: string
| say "hi"
: null
< row
: string
| 47
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Parent
: string
| COLUMN
: string
| LAST_CHILD
: null
< row
: string
| 48
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_MAPPING
: string
| COLUMN
: string
| ROLE_NAME
: null
< row
: string
| 48
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_MAPPING
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 49
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| mixed Case
: string
| t.1
: string
| COLUMN
: string
| a b
: null
> query
| SELECT 0 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"', 'database')) UNION ALL SELECT 1 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"', 'schema')) UNION ALL SELECT 2 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_CHAIN"(BOOLEAN)', 'function')) UNION ALL SELECT 3 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_CHAIN"(NUMBER)', 'function')) UNION ALL SELECT 4 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_CHAIN"(NUMBER, BOOLEAN)', 'function')) UNION ALL SELECT 5 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_CHAIN"(VARCHAR)', 'function')) UNION ALL SELECT 6 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_OVERLOAD"(BOOLEAN)', 'function')) UNION ALL SELECT 7 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_OVERLOAD"(NUMBER)', 'function')) UNION ALL SELECT 8 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_ROWS"()', 'function')) UNION ALL SELECT 9 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_SHARED"()', 'function')) UNION ALL SELECT 10 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_SUM"(NUMBER)', 'function')) UNION ALL SELECT 11 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_TWICE"(NUMBER)', 'function')) UNION ALL SELECT 12 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_TWICE"(VARCHAR, VARCHAR)', 'function')) UNION ALL SELECT 13 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."Z_COUNT"()', 'function')) UNION ALL SELECT 14 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."Z_ONCE"(NUMBER)', 'function')) UNION ALL SELECT 15 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_CLEAN"(NUMBER)', 'procedure')) UNION ALL SELECT 16 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_OUT"(NUMBER, VARCHAR)', 'procedure')) UNION ALL SELECT 17 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_DYNAMIC_STREAM"', 'stream')) UNION ALL SELECT 18 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_EVENT_STREAM"', 'stream')) UNION ALL SELECT 19 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_EXTERNAL_STREAM"', 'stream')) UNION ALL SELECT 20 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_FAR_STREAM"', 'stream')) UNION ALL SELECT 21 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_QUOTED_STREAM"', 'stream')) UNION ALL SELECT 22 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_STAGE_STREAM"', 'stream')) UNION ALL SELECT 23 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_STREAM"', 'stream')) UNION ALL SELECT 24 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_VIEW_STREAM"', 'stream')) UNION ALL SELECT 25 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_ALERT"', 'alert')) UNION ALL SELECT 26 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_COMMENTED"', 'pipe')) UNION ALL SELECT 27 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_PIPE"', 'pipe')) UNION ALL SELECT 28 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_EMPTY"', 'stage')) UNION ALL SELECT 29 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_JSON_FILES"', 'stage')) UNION ALL SELECT 30 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_LISTS"', 'stage')) UNION ALL SELECT 31 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_NAMED"', 'stage')) UNION ALL SELECT 32 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_SET"', 'schema')) UNION ALL SELECT 33 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."PUBLIC"', 'schema')) UNION ALL SELECT 34 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."PUBLIC"."Z_BUCKET"', 'stage')) UNION ALL SELECT 35 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."PUBLIC"."Z_FILES"', 'stage')) UNION ALL SELECT 36 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."PUBLIC"."Z_STAGE"', 'stage')) UNION ALL SELECT 37 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."Z_BASE"', 'schema')) UNION ALL SELECT 38 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."Z_BASE"."Z_ALLOWED"(VARCHAR)', 'function')) UNION ALL SELECT 39 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."Z_BASE"."A_OPTIONS"', 'stage')) UNION ALL SELECT 40 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."Z_BASE"."Z_AGE"', 'type')) UNION ALL SELECT 41 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."mixed Case"', 'schema')) UNION ALL SELECT 42 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."mixed Case"."f (n"(OMNI_DUMP."mixed Case"."my type", DATE)', 'function')) UNION ALL SELECT 43 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."mixed Case"."my type"', 'type')) UNION ALL SELECT 44 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_TAGGED"', 'table')) UNION ALL SELECT 45 AS N, * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.TAG_REFERENCES('"OMNI_DUMP"."A_APP"."A_RENAMED"', 'table'))
< result
< column "N" "FIXED" "int64" precision 2 scale 0
< column "TAG_DATABASE" "TEXT" "string"
< column "TAG_SCHEMA" "TEXT" "string"
< column "TAG_NAME" "TEXT" "string"
< column "TAG_VALUE" "TEXT" "string"
< column "LEVEL" "TEXT" "string"
< column "OBJECT_DATABASE" "TEXT" "string"
< column "OBJECT_SCHEMA" "TEXT" "string"
< column "OBJECT_NAME" "TEXT" "string"
< column "DOMAIN" "TEXT" "string"
< column "COLUMN_NAME" "TEXT" "string"
< column "APPLY_METHOD" "TEXT" "string"
< row
: string
| 0
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: null
: null
: string
| OMNI_DUMP
: string
| DATABASE
: null
: null
< row
: string
| 1
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: null
: string
| A_APP
: string
| SCHEMA
: null
: null
< row
: string
| 2
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHAIN(X BOOLEAN):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 3
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHAIN(X NUMBER):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 4
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHAIN(X NUMBER, Y BOOLEAN):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 5
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CHAIN(X VARCHAR):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 6
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_OVERLOAD(X BOOLEAN):VARCHAR
: string
| FUNCTION
: null
: null
< row
: string
| 7
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_OVERLOAD(X NUMBER):VARCHAR
: string
| FUNCTION
: null
: null
< row
: string
| 8
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_ROWS():TABLE: (ID NUMBER)
: string
| FUNCTION
: null
: null
< row
: string
| 9
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SHARED():NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 10
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_SUM(X NUMBER):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 11
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| FUNCTION
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TWICE(X NUMBER):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 12
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TWICE(X VARCHAR, Y VARCHAR):VARCHAR
: string
| FUNCTION
: null
: null
< row
: string
| 13
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_COUNT():NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 14
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| Z_ONCE(X NUMBER):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 15
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| PROCEDURE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_CLEAN(DAYS NUMBER):VARCHAR
: string
| PROCEDURE
: null
: null
< row
: string
| 16
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_OUT(X NUMBER, OUT VARCHAR):VARCHAR
: string
| PROCEDURE
: null
: null
< row
: string
| 17
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_DYNAMIC_STREAM
: string
| STREAM
: null
: null
< row
: string
| 18
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EVENT_STREAM
: string
| STREAM
: null
: null
< row
: string
| 19
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EXTERNAL_STREAM
: string
| STREAM
: null
: null
< row
: string
| 20
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_FAR_STREAM
: string
| STREAM
: null
: null
< row
: string
| 21
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_QUOTED_STREAM
: string
| STREAM
: null
: null
< row
: string
| 22
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_STAGE_STREAM
: string
| STREAM
: null
: null
< row
: string
| 23
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| STREAM
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_STREAM
: string
| STREAM
: null
: null
< row
: string
| 24
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_VIEW_STREAM
: string
| STREAM
: null
: null
< row
: string
| 25
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| ALERT
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_ALERT
: string
| ALERT
: null
: null
< row
: string
| 26
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_COMMENTED
: string
| PIPE
: null
: null
< row
: string
| 27
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| PIPE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_PIPE
: string
| PIPE
: null
: null
< row
: string
| 28
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_EMPTY
: string
| STAGE
: null
: null
< row
: string
| 29
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_JSON_FILES
: string
| STAGE
: null
: null
< row
: string
| 30
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_LISTS
: string
| STAGE
: null
: null
< row
: string
| 31
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_NAMED
: string
| STAGE
: null
: null
< row
: string
| 32
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: null
: string
| A_SET
: string
| SCHEMA
: null
: null
< row
: string
| 33
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: null
: string
| PUBLIC
: string
| SCHEMA
: null
: null
< row
: string
| 34
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| PUBLIC
: string
| Z_BUCKET
: string
| STAGE
: null
: null
< row
: string
| 35
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| PUBLIC
: string
| Z_FILES
: string
| STAGE
: null
: null
< row
: string
| 36
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| STAGE
: string
| OMNI_DUMP
: string
| PUBLIC
: string
| Z_STAGE
: string
| STAGE
: null
: null
< row
: string
| 37
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: null
: string
| Z_BASE
: string
| SCHEMA
: null
: null
< row
: string
| 38
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_ALLOWED(R VARCHAR):BOOLEAN
: string
| FUNCTION
: null
: null
< row
: string
| 39
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| A_OPTIONS
: string
| STAGE
: null
: null
< row
: string
| 40
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| Type
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_AGE
: string
| Type
: null
: null
< row
: string
| 41
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: null
: string
| mixed Case
: string
| SCHEMA
: null
: null
< row
: string
| 42
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| FUNCTION
: string
| OMNI_DUMP
: string
| mixed Case
: string
| f (n(p, q OMNI_DUMP."mixed Case"."my type", D DATE):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 43
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| OMNI_DUMP
: string
| mixed Case
: string
| my type
: string
| Type
: null
: null
< row
: string
| 44
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_TAGGED
: string
| TABLE
: null
: null
< row
: string
| 45
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| OMNI_DUMP
: string
| A_APP
: string
| A_RENAMED
: string
| TABLE
: null
: null
> query
| SHOW MASKING POLICIES IN ACCOUNT
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
> query
| SHOW PROJECTION POLICIES IN ACCOUNT
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
> query
| SHOW ROW ACCESS POLICIES IN ACCOUNT
< error
| 000002 (0A000) "Unsupported feature 'ROW ACCESS POLICY'."
> query
| SHOW AGGREGATION POLICIES IN ACCOUNT
< error
| 000002 (0A000) "Unsupported feature 'TOK_AGGREGATION_POLICIES'."
> query
| SHOW JOIN POLICIES IN ACCOUNT
< error
| 001003 (42000) "SQL compilation error:\nsyntax error line 1 at position 5 unexpected 'JOIN'."
> query
| SHOW PRIVACY POLICIES IN ACCOUNT
< error
| 001003 (42000) "SQL compilation error:\nsyntax error line 1 at position 5 unexpected 'PRIVACY'."
> query
| SHOW STORAGE LIFECYCLE POLICIES IN ACCOUNT
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:42:29.066-08:00
: string
| Z_LIFECYCLE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| STORAGE_LIFECYCLE_POLICY
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
| {"ARCHIVE_FOR_DAYS":null,"ARCHIVE_TIER":"NULL"}
> query
| SELECT * FROM TABLE("OMNI_DUMP".INFORMATION_SCHEMA.POLICY_REFERENCES(POLICY_NAME => '"OMNI_DUMP"."Z_BASE"."Z_LIFECYCLE"'))
< result
< column "POLICY_DB" "TEXT" "string"
< column "POLICY_SCHEMA" "TEXT" "string"
< column "POLICY_NAME" "TEXT" "string"
< column "POLICY_KIND" "TEXT" "string"
< column "REF_DATABASE_NAME" "TEXT" "string"
< column "REF_SCHEMA_NAME" "TEXT" "string"
< column "REF_ENTITY_NAME" "TEXT" "string"
< column "REF_ENTITY_DOMAIN" "TEXT" "string"
< column "REF_COLUMN_NAME" "TEXT" "string"
< column "REF_ARG_COLUMN_NAMES" "TEXT" "string"
< column "TAG_DATABASE" "TEXT" "string"
< column "TAG_SCHEMA" "TEXT" "string"
< column "TAG_NAME" "TEXT" "string"
< column "POLICY_STATUS" "TEXT" "string"
> exec
| CREATE DATABASE "Omni restored"
< ok - -
> exec
| USE DATABASE "Omni restored";
< ok - -
> exec
|
| create schema A_APP;
< ok - -
> exec
|
| create schema A_SET;
< ok - -
> exec
|
| create transient schema Z_BASE;
< ok - -
> exec
|
| create schema "mixed Case" with managed access;
< ok - -
> exec
|
| create type Z_BASE.Z_AGE
| 	AS NUMBER(3,0);
< ok - -
> exec
|
| create type "mixed Case"."my type"
| 	AS VARCHAR(5)
| 	COMMENT='quoted';
< ok - -
> exec
|
| create tag Z_BASE.Z_TAG
| 	ALLOWED_VALUES 'a', 'b'
| 	COMMENT='a tag';
< ok - -
> exec
|
| create file format A_APP.A_JSON
| 	TYPE='JSON'
| 	DATE_FORMAT='AUTO'
| 	TIME_FORMAT='AUTO'
| 	TIMESTAMP_FORMAT='AUTO'
| 	BINARY_FORMAT='HEX'
| 	TRIM_SPACE=FALSE
| 	NULL_IF=('a\\b', 'c')
| 	COMPRESSION='AUTO'
| 	ENABLE_OCTAL=FALSE
| 	ALLOW_DUPLICATE=FALSE
| 	STRIP_OUTER_ARRAY=TRUE
| 	STRIP_NULL_VALUES=FALSE
| 	IGNORE_UTF8_ERRORS=FALSE
| 	REPLACE_INVALID_CHARACTERS=FALSE
| 	SKIP_BYTE_ORDER_MARK=TRUE
| 	MULTI_LINE=TRUE;
< ok - -
> exec
|
| create file format A_APP.A_PARQUET
| 	TYPE='PARQUET'
| 	TRIM_SPACE=FALSE
| 	NULL_IF=()
| 	COMPRESSION='AUTO'
| 	BINARY_AS_TEXT=TRUE
| 	REPLACE_INVALID_CHARACTERS=FALSE
| 	USE_LOGICAL_TYPE=FALSE
| 	USE_VECTORIZED_SCANNER=FALSE;
< ok - -
> exec
|
| create file format A_APP.A_XML
| 	TYPE='XML'
| 	COMPRESSION='AUTO'
| 	IGNORE_UTF8_ERRORS=FALSE
| 	PRESERVE_SPACE=FALSE
| 	STRIP_OUTER_ELEMENT=FALSE
| 	DISABLE_SNOWFLAKE_DATA=FALSE
| 	DISABLE_AUTO_CONVERT=FALSE
| 	REPLACE_INVALID_CHARACTERS=FALSE
| 	SKIP_BYTE_ORDER_MARK=TRUE;
< ok - -
> exec
|
| create file format Z_BASE.Z_CSV
| 	TYPE='CSV'
| 	RECORD_DELIMITER='
| '
| 	FIELD_DELIMITER='|'
| 	SKIP_HEADER=1
| 	PARSE_HEADER=FALSE
| 	DATE_FORMAT='AUTO'
| 	TIME_FORMAT='AUTO'
| 	TIMESTAMP_FORMAT='AUTO'
| 	BINARY_FORMAT='HEX'
| 	ESCAPE='NONE'
| 	ESCAPE_UNENCLOSED_FIELD='\\'
| 	TRIM_SPACE=FALSE
| 	FIELD_OPTIONALLY_ENCLOSED_BY='NONE'
| 	NULL_IF=('\\N')
| 	COMPRESSION='AUTO'
| 	ERROR_ON_COLUMN_COUNT_MISMATCH=TRUE
| 	VALIDATE_UTF8=TRUE
| 	SKIP_BLANK_LINES=FALSE
| 	REPLACE_INVALID_CHARACTERS=FALSE
| 	EMPTY_FIELD_AS_NULL=TRUE
| 	SKIP_BYTE_ORDER_MARK=TRUE
| 	ENCODING='UTF8'
| 	MULTI_LINE=TRUE
| 	COMMENT='pipes';
< ok - -
> exec
|
| create stage A_APP.A_EMPTY
| 	FILE_FORMAT=(NULL_IF=(''));
< ok - -
> exec
|
| create stage A_APP.A_JSON_FILES
| 	FILE_FORMAT=(TYPE='JSON' NULL_IF=() STRIP_OUTER_ARRAY=TRUE)
| 	COPY_OPTIONS=(SIZE_LIMIT=100);
< ok - -
> exec
|
| create stage A_APP.A_LISTS
| 	FILE_FORMAT=(NULL_IF=('a, b', 'c]', '\\N'));
< ok - -
> exec
|
| create stage A_APP.A_NAMED
| 	FILE_FORMAT=(FORMAT_NAME='Z_BASE.Z_CSV');
< ok - -
> exec
|
| create stage PUBLIC.Z_BUCKET
| 	URL='s3://snowflake-docs/'
| 	COMMENT='a public bucket';
< ok - -
> exec
|
| create stage PUBLIC.Z_FILES
| 	DIRECTORY=(ENABLE=TRUE);
< ok - -
> exec
|
| create stage PUBLIC.Z_STAGE
| 	COMMENT='files';
< ok - -
> exec
|
| create stage Z_BASE.A_OPTIONS
| 	ENCRYPTION=(TYPE='SNOWFLAKE_SSE')
| 	DIRECTORY=(ENABLE=TRUE)
| 	FILE_FORMAT=(FIELD_DELIMITER='\t' SKIP_HEADER=2 NULL_IF=('', 'x''y'))
| 	COPY_OPTIONS=(ON_ERROR='CONTINUE');
< ok - -
> exec
|
| create sequence Z_BASE.Z_IDS start with 10 increment by 5 order COMMENT='ids';
< ok - -
> exec
|
| create sequence "mixed Case"."my seq" start with 1 increment by 1 noorder;
< ok - -
> exec
|
| create authentication policy Z_BASE.Z_AUTHENTICATION AUTHENTICATION_METHODS=('ALL') CLIENT_TYPES=('ALL') CLIENT_POLICY=() SECURITY_INTEGRATIONS=('ALL') MFA_ENROLLMENT=REQUIRED_PASSWORD_ONLY MFA_POLICY=(ENFORCE_MFA_ON_EXTERNAL_AUTHENTICATION='NONE',ALLOWED_METHODS=('ALL')) PAT_POLICY=(DEFAULT_EXPIRY_IN_DAYS=15,REQUIRE_ROLE_RESTRICTION_FOR_PERSON_USERS=false,NETWORK_POLICY_EVALUATION=ENFORCED_REQUIRED,REQUIRE_ROLE_RESTRICTION_FOR_SERVICE_USERS=true,MAX_EXPIRY_IN_DAYS=365,BLOCKED_ROLES_LIST=()) WORKLOAD_IDENTITY_POLICY=(ALLOWED_AWS_PARTITIONS=('ALL'),ALLOWED_OIDC_ISSUERS=('ALL'),ALLOWED_PROVIDERS=('ALL'),ALLOWED_AZURE_ISSUERS=('ALL'),ALLOWED_AWS_ACCOUNTS=('ALL')) COMMENT='any';
< ok - -
> exec
|
| create backup policy Z_BASE.Z_BACKUP
| 	SCHEDULE='1440 MINUTE'
| 	EXPIRE_AFTER_DAYS=7
| 	COMMENT='weekly';
< ok - -
> exec
|
| create feature policy Z_BASE.Z_FEATURE BLOCKED_OBJECT_TYPES_FOR_CREATION=();
< ok - -
> exec
|
| create storage lifecycle policy Z_BASE.Z_LIFECYCLE as (A NUMBER(38,0)) 
| returns BOOLEAN ->
| A > 1;
< ok - -
> exec
|
| create packages policy Z_BASE.Z_PACKAGES
| 	LANGUAGE PYTHON
| 	ALLOWLIST=('numpy','pandas==1.2.*')
| 	BLOCKLIST=('x')
| 	COMMENT='few';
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
| CREATE FUNCTION A_APP.A_CHAIN("X" VARCHAR)
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS '1';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_CHAIN("X" BOOLEAN)
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'A_APP.A_CHAIN(X::VARCHAR)';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_CHAIN("X" NUMBER(38,0), "Y" BOOLEAN)
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'A_APP.A_CHAIN(TRUE)';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_CHAIN("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'SELECT A_APP.A_CHAIN(X, TRUE)';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_OVERLOAD("X" NUMBER(38,0))
| RETURNS VARCHAR
| LANGUAGE SQL
| AS 'X::VARCHAR';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_OVERLOAD("X" BOOLEAN)
| RETURNS VARCHAR
| LANGUAGE SQL
| AS 'A_APP.A_OVERLOAD(1)';
< ok - -
> exec
|
| create table A_APP.A_CHILD (
| 	ID NUMBER(38,0) not null default Z_BASE.Z_IDS.NEXTVAL comment 'a column comment',
| 	PARENT_ID NUMBER(38,0),
| 	SELF_ID NUMBER(38,0),
| 	REGION TEXT(20),
| 	AMOUNT NUMBER(12,2) default 1.5,
| 	AGE Z_BASE.Z_AGE,
| 	FLAG BOOLEAN,
| 	SEEN TIMESTAMP_NTZ(3) default CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3)),
| 	DATA VARIANT,
| 	constraint A_CHILD_PK primary key (ID),
| 	constraint A_CHILD_UK unique (PARENT_ID, REGION)
| )
| CLUSTER BY (REGION)
| CHANGE_TRACKING=TRUE
| COMMENT='reads the parent';
< ok - -
> exec
|
| create view A_APP.Z_VIEW (
| 	ID,
| 	REGION,
| 	AMOUNT
| )
| COMMENT='the first view'
| as SELECT ID, REGION, AMOUNT FROM A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
| ;
< ok - -
> exec
|
| create view A_APP.A_VIEW (
| 	ID,
| 	REGION
| )
| as SELECT V.ID, A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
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
| create view A_APP.A_SHARED (
| 	N
| )
| as SELECT 1 AS N;
< ok - -
> exec
|
| CREATE FUNCTION A_APP.Z_COUNT()
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'SELECT COUNT(*) FROM A_APP.A_SHARED';
< ok - -
> exec
|
| CREATE FUNCTION A_APP.A_SHARED()
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'A_APP.Z_COUNT()';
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
| CREATE FUNCTION A_APP.A_TWICE("X" VARCHAR, "Y" VARCHAR DEFAULT 'y')
| RETURNS VARCHAR
| LANGUAGE JAVASCRIPT
| AS 'return X + Y + "OMNI_DUMP.A_APP";';
< ok - -
> exec
|
| create transient table Z_BASE.Z_MAPPING (
| 	ROLE_NAME TEXT(80),
| 	REGION TEXT(20)
| )
| CHANGE_TRACKING=TRUE;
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
| CREATE FUNCTION "mixed Case"."f (n"("p, q" "mixed Case"."my type", "D" DATE DEFAULT '2026-01-01')
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS '1';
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
| CREATE PROCEDURE A_APP.A_OUT("X" NUMBER(38,0), "OUT" OUT VARCHAR)
| RETURNS VARCHAR
| LANGUAGE SQL
| EXECUTE AS OWNER
| AS 'BEGIN "OUT" := X; RETURN 1; END';
< ok - -
> exec
|
| create table A_APP.A_AUTO (
| 	ID NUMBER(38,0)
| )
| CLUSTER BY AUTO;
< ok - -
> exec
|
| create external table A_APP.A_BARE
| LOCATION=@PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=(TYPE=JSON NULL_IF=());
< ok - -
> exec
|
| create dynamic table A_APP.A_CLUSTERED (
| 	"a b" comment 'it''s',
| 	REGION
| )
| CLUSTER BY (REGION)
| DATA_RETENTION_TIME_IN_DAYS=0
| target_lag = '7 days'
| refresh_mode = FULL
| initialize = ON_SCHEDULE
| warehouse = OMNI_WH
| COMMENT='x as y'
| as WITH Q AS (SELECT ID, REGION FROM A_APP.A_CHILD) SELECT ID, REGION FROM Q -- OMNI_DUMP.A_APP.A_CHILD;
| ;
< ok - -
> exec
|
| create table A_APP.A_COUNTED (
| 	FLAG BOOLEAN
| )
| CHANGE_TRACKING=TRUE;
< ok - -
> exec
|
| create transient table Z_BASE."Parent" (
| 	ID NUMBER(38,0) not null autoincrement start 1 increment 1 order,
| 	BORN DATE,
| 	"say ""hi""" TEXT(20) collate 'en-ci',
| 	LAST_CHILD NUMBER(38,0),
| 	constraint "Parent_PK" primary key (ID)
| )
| CHANGE_TRACKING=TRUE
| COMMENT='it''s OMNI_DUMP.Z_BASE."Parent"; -- not a comment';
< ok - -
> exec
|
| create dynamic table A_APP.A_DYNAMIC (
| 	ID
| )
| target_lag = '7 days'
| refresh_mode = AUTO
| initialize = ON_SCHEDULE
| warehouse = OMNI_WH
| as SELECT ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| create dynamic iceberg table A_APP.A_DYNAMIC_ICEBERG (
| 	ID
| )
| target_lag = '7 days'
| refresh_mode = AUTO
| initialize = ON_SCHEDULE
| warehouse = OMNI_WH
| external_volume = 'SNOWFLAKE_MANAGED'
| catalog = 'SNOWFLAKE'
| ICEBERG_VERSION = 2
| as SELECT ID::INT AS ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| create event table A_APP.A_EVENTS
| CHANGE_TRACKING=TRUE;
< ok - -
> exec
|
| create external table A_APP.A_EXTERNAL (
| 	C TEXT(16777216) as (CAST(GET(VALUE, 'c1') AS VARCHAR))
| )
| LOCATION=@PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=Z_BASE.Z_CSV;
< ok - -
> exec
|
| create external table A_APP.A_FILED (
| 	C NUMBER(38,0) as (TO_NUMBER(GET(VALUE, 'c1')))
| )
| LOCATION=@PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=Z_BASE.Z_CSV;
< ok - -
> exec
|
| create transient dynamic table A_APP.A_FROZEN (
| 	ID
| )
| target_lag = 'DOWNSTREAM'
| refresh_mode = AUTO
| initialize = ON_SCHEDULE
| warehouse = OMNI_WH
| initialization_warehouse = OMNI_WH
| FROZEN WHERE (ID < 0)
| as SELECT ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| create dynamic table A_APP.A_GROUPED (
| 	REGION,
| 	N
| )
| target_lag = '7 days'
| refresh_mode = AUTO
| initialize = ON_SCHEDULE
| warehouse = OMNI_WH
| as SELECT REGION, COUNT(*) AS N FROM A_APP.A_CHILD GROUP BY REGION;
< ok - -
> exec
|
| create hybrid table A_APP.Z_HYBRID (
| 	ID NUMBER(38,0) not null,
| 	NOTE TEXT(10),
| 	"a, b" NUMBER(38,0),
| 	C NUMBER(38,0),
| 	D NUMBER(38,0),
| 	primary key (ID),
| 	unique (D),
| 	index NOTE_IDX (NOTE),
| 	index "i 2" ("a, b", C) include (D)
| );
< ok - -
> exec
|
| create hybrid table A_APP.A_HYBRID (
| 	ID NUMBER(38,0) not null,
| 	Z_ID NUMBER(38,0),
| 	primary key (ID),
| 	foreign key (Z_ID) references A_APP.Z_HYBRID (ID)
| );
< ok - -
> exec
|
| create iceberg table A_APP.A_ICEBERG (
| 	ID INT
| )
| EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
| ICEBERG_VERSION = 2
| CATALOG = 'SNOWFLAKE';
< ok - -
> exec
|
| create interactive table A_APP.A_INTERACTIVE (
| 	ID NUMBER(38,0)
| )
| CLUSTER BY (ID);
< ok - -
> exec
|
| create table A_APP.A_INTERVALS (
| 	Y INTERVAL YEAR(9) TO MONTH,
| 	D INTERVAL DAY(3) TO SECOND(2),
| 	S INTERVAL SECOND(4,1),
| 	YE INTERVAL YEAR(3)
| );
< ok - -
> exec
|
| create table A_APP.A_KEYS (
| 	A NUMBER(38,0),
| 	B NUMBER(38,0) not null,
| 	C NUMBER(38,0),
| 	"d e" NUMBER(38,0),
| 	primary key (B) rely,
| 	constraint A_NAMED unique (B, A) rely comment 'a key',
| 	unique (A),
| 	unique (C, "d e"),
| 	check (B < 10),
| 	constraint A_CHECK check (A > 0)
| );
< ok - -
> exec
|
| create iceberg table A_APP.A_LAKE (
| 	ID INT,
| 	"o p" OBJECT("a b" INT NOT NULL, "D e" ARRAY(LONG), F OBJECT("g,h" STRING)) not null,
| 	M MAP(STRING, INT),
| 	"select" INT default 1
| )
| CLUSTER BY (ID)
| EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
| ICEBERG_VERSION = 3
| CATALOG = 'SNOWFLAKE';
< ok - -
> exec
|
| create table A_APP.A_NESTED (
| 	O OBJECT("a b" NUMBER(38,0), "it""s, x" VARCHAR(3), LOW ARRAY(NUMBER(5,2))),
| 	A ARRAY("mixed Case"."my type"),
| 	M MAP(NUMBER(38,0), OBJECT(X TIME(3), F FLOAT, D DATE)),
| 	V VECTOR(INT, 4),
| 	NO_KEYS OBJECT(),
| 	LISTED ARRAY(OBJECT()),
| 	ANY_KEYS ARRAY(OBJECT)
| );
< ok - -
> exec
|
| create table A_APP.A_OPTIONS (
| 	ID NUMBER(38,0),
| 	S TEXT(16777216)
| )
| CLUSTER BY (ID, SUBSTR(S, 1, 2))
| DATA_RETENTION_TIME_IN_DAYS=0
| CHANGE_TRACKING=TRUE
| ENABLE_SCHEMA_EVOLUTION=TRUE
| ROW_TIMESTAMP=TRUE
| ERROR_LOGGING=TRUE;
< ok - -
> exec
|
| create external table A_APP.A_PARTITIONED (
| 	P TEXT(16777216) as (SPLIT_PART(METADATA$FILENAME, '/', 1)),
| 	C TEXT(16777216) as (CAST(GET(VALUE, 'c1') AS VARCHAR))
| )
| PARTITION BY (P)
| LOCATION=@PUBLIC.Z_BUCKET/
| refresh_on_create=false
| auto_refresh=false
| pattern='.*[.]csvx'
| file_format=(TYPE=CSV SKIP_HEADER=1)
| COMMENT='partitioned';
< ok - -
> exec
|
| create interactive table A_APP.A_REFRESHED (
| 	ID comment 'one'
| )
| CLUSTER BY (ID)
| target_lag = '7 days'
| warehouse = OMNI_WH
| COMMENT='refreshed'
| as SELECT ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| create table A_APP.A_SELECTED (
| 	V VECTOR(FLOAT, 3),
| 	A ARRAY(NUMBER(38,0)),
| 	M MAP(VARCHAR(16777216), NUMBER(38,0)),
| 	O OBJECT(X NUMBER(38,0), Y VARCHAR(16777216)),
| 	SA ARRAY,
| 	T TIME(3),
| 	B BINARY(10)
| );
< ok - -
> exec
|
| create interactive table A_APP.Z_SERVED (
| 	ID NUMBER(38,0) not null,
| 	O OBJECT("a b" NUMBER(38,0), X VARCHAR(3)) not null,
| 	S TEXT(16777216) default 'x' comment 'a letter',
| 	primary key (ID)
| )
| CLUSTER BY (ID)
| DATA_RETENTION_TIME_IN_DAYS=0
| COMMENT='served';
< ok - -
> exec
|
| create interactive table A_APP.A_SERVED (
| 	ID NUMBER(38,0),
| 	foreign key (ID) references A_APP.Z_SERVED (ID)
| )
| CLUSTER BY (ID);
< ok - -
> exec
|
| create table A_APP.A_TAGGED (
| 	ONLY_ONE NUMBER(38,0)
| );
< ok - -
> exec
|
| create transient table A_APP.A_TRANSIENT (
| 	WORD TEXT(16777216)
| )
| CHANGE_TRACKING=TRUE;
< ok - -
> exec
|
| create dynamic table A_APP.A_TYPED (
| 	ID NUMBER(5,0) not null comment 'short',
| 	REGION,
| 	AMOUNT TEXT(40) collate 'en-ci'
| )
| target_lag = '7 days'
| refresh_mode = AUTO
| initialize = ON_SCHEDULE
| warehouse = OMNI_WH
| REQUIRE USER
| as SELECT ID, REGION, AMOUNT::VARCHAR FROM A_APP.A_CHILD;
< ok - -
> exec
|
| create dynamic iceberg table A_APP.A_TYPED_LAKE (
| 	ID INT not null
| )
| PARTITION BY (ID)
| target_lag = '7 days'
| refresh_mode = AUTO
| initialize = ON_SCHEDULE
| warehouse = OMNI_WH
| external_volume = 'SNOWFLAKE_MANAGED'
| catalog = 'SNOWFLAKE'
| ICEBERG_VERSION = 2
| as SELECT ID::INT AS ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| create interactive table A_APP.A_TYPED_SERVED (
| 	ID NUMBER(5,0),
| 	R
| )
| CLUSTER BY (ID)
| target_lag = '7 days'
| warehouse = OMNI_WH
| as SELECT ID, REGION FROM A_APP.A_CHILD;
< ok - -
> exec
|
| create table A_APP.A_TYPES (
| 	V VECTOR(FLOAT, 3),
| 	A ARRAY(NUMBER(38,0)),
| 	M MAP(VARCHAR(16777216), NUMBER(38,0)),
| 	O OBJECT(X NUMBER(38,0), Y VARCHAR(16777216)),
| 	SA ARRAY,
| 	SO OBJECT,
| 	B BINARY(10),
| 	T TIME(3),
| 	C TEXT(3),
| 	F FLOAT,
| 	G GEOGRAPHY,
| 	GM GEOMETRY,
| 	L TIMESTAMP_LTZ(6),
| 	TZ TIMESTAMP_TZ,
| 	D DECFLOAT,
| 	U UUID,
| 	S TEXT(16777216) default 'it''s.NEXTVAL',
| 	N NUMBER(5,0) default -3,
| 	MINE "mixed Case"."my type",
| 	VC NUMBER(10,2) as (CAST(F AS NUMBER(10,2))) comment 'virtual',
| 	Q NUMBER(38,0) default "mixed Case"."my seq".NEXTVAL,
| 	K NUMBER(38,0) autoincrement start 5 increment 2 noorder
| );
< ok - -
> exec
|
| create dynamic table A_APP.A_UNSCHEDULED (
| 	ID
| )
| refresh_mode = AUTO
| initialize = ON_SCHEDULE
| warehouse = OMNI_WH
| scheduler = DISABLE
| as SELECT ID FROM Z_BASE."Parent";
< ok - -
> exec
|
| create external table A_APP.A_USER_PARTITIONED (
| 	P TEXT(16777216) as (CAST(GET(PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION), 'P') AS VARCHAR))
| )
| PARTITION BY (P)
| LOCATION=@PUBLIC.Z_BUCKET/none/
| file_format=(TYPE=PARQUET NULL_IF=())
| partition_type=USER_SPECIFIED;
< ok - -
> exec
|
| create table A_APP.NEXTVAL (
| 	ID NUMBER(38,0)
| )
| CHANGE_TRACKING=TRUE;
< ok - -
> exec
|
| create external table A_APP.Z_FILED (
| 	"c d" NUMBER(38,0) as (TO_NUMBER(GET(VALUE, 'c1'))) not null,
| 	S TEXT(3) as (CAST(GET(VALUE, 'c2') AS VARCHAR(3))),
| 	constraint Z_FILED_KEY primary key ("c d"),
| 	unique (S)
| )
| LOCATION=@PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=(TYPE=CSV FIELD_DELIMITER='\t' NULL_IF=('', 'x''y'));
< ok - -
> exec
|
| create iceberg table A_APP.Z_LAKE (
| 	ID INT not null,
| 	L LONG,
| 	D DECIMAL(12, 2),
| 	S STRING not null comment 'it''s',
| 	T TIMESTAMP_NTZ(6),
| 	primary key (ID),
| 	constraint Z_ONCE unique (S),
| 	check (ID > 0),
| 	constraint Z_SOME check (S <> 'x, y)')
| )
| DATA_RETENTION_TIME_IN_DAYS=0
| ENABLE_SCHEMA_EVOLUTION=TRUE
| ERROR_LOGGING=TRUE
| PARTITION BY (S, BUCKET(4, ID), DAY(T))
| EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
| ICEBERG_VERSION = 2
| CATALOG = 'SNOWFLAKE'
| COMMENT='a lake';
< ok - -
> exec
|
| create table A_SET.A_COLLATED (
| 	S TEXT(16777216) collate 'en-ci'
| );
< ok - -
> exec
|
| create table "mixed Case"."t.1" (
| 	"a b" NUMBER(38,0)
| )
| CHANGE_TRACKING=TRUE;
< ok - -
> exec
|
| create view A_APP.A_CTE (
| 	N
| )
| as WITH Z_CTE AS (SELECT 1 AS N) SELECT Z_CTE.* FROM Z_CTE;
< ok - -
> exec
|
| create recursive view A_APP.A_RECURSIVE (
| 	N
| )
| as SELECT 1 UNION ALL SELECT N + 1 FROM A_RECURSIVE WHERE N < 3;
< ok - -
> exec
|
| create secure view A_APP.A_RENAMED (
| 	"as"
| )
| CHANGE_TRACKING=TRUE
| COMMENT='x as y'
| as WITH Q AS (SELECT ID AS I FROM A_APP."NEXTVAL") SELECT I AS "as" FROM Q;
< ok - -
> exec
|
| create secure view A_APP.A_SECURE (
| 	ONE comment 'first'
| )
| as SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */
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
| create view A_APP.A_STREAMED (
| 	FLAG
| )
| CHANGE_TRACKING=TRUE
| as SELECT FLAG FROM A_APP.A_COUNTED;
< ok - -
> exec
|
| create view A_APP.Z_CTE (
| 	N
| )
| as SELECT * FROM A_APP.A_CTE;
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
| create stream A_APP.A_FAR_STREAM on table Z_BASE.Z_MAPPING append_only = true COMMENT='of another schema';
< ok - -
> exec
|
| create stream A_APP.A_QUOTED_STREAM on table "mixed Case"."t.1" COMMENT='it''s \\ "quoted"';
< ok - -
> exec
|
| create stream A_APP.A_STAGE_STREAM on stage PUBLIC.Z_FILES;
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
| 	WAREHOUSE=OMNI_WH
| 	SCHEDULE='60 MINUTE'
| 	IF (EXISTS (
| SELECT 1 FROM A_APP.A_VIEW
| ))
| 	THEN
| CALL A_APP.A_CLEAN(2);
< ok - -
> exec
|
| create pipe A_APP.A_COMMENTED
| 	COMMENT='patterned'
| 	AS COPY INTO A_APP.A_TRANSIENT FROM @PUBLIC.Z_STAGE PATTERN = '.*x';
< ok - -
> exec
|
| create contact A_APP.A_MAILED
| 	EMAIL_DISTRIBUTION_LIST='a@example.com';
< ok - -
> exec
|
| create pipe A_APP.A_PIPE
| 	AS COPY INTO Z_BASE.Z_MAPPING FROM @PUBLIC.Z_STAGE/in FILE_FORMAT = (FORMAT_NAME = 'Z_BASE.Z_CSV');
< ok - -
> exec
|
| create contact Z_BASE.Z_CONTACT
| 	COMMENT='a contact';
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
| create task A_APP.A_LEAF
|  WITH TAG (Z_BASE.Z_TAG='a')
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
| create task A_APP.A_JOIN
| 	warehouse=OMNI_WH
| 	after A_APP.A_LEAF, A_APP.Z_ROOT
| 	when SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
| 	as SELECT 1;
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
| create task "mixed Case"."a task"
| 	warehouse=OMNI_WH
| 	schedule='USING CRON 0 0 * * * UTC'
| 	config='{"a":1}'
| 	SUSPEND_TASK_AFTER_NUM_FAILURES=3
| 	TIMEZONE='UTC'
| 	USER_TASK_TIMEOUT_MS=100000
| 	allow_overlapping_execution=true
| 	COMMENT='it''s \\\\ "quoted"'
| 	as SELECT 1;
< ok - -
> exec
|
| create task "mixed Case"."a leaf"
| 	warehouse=OMNI_WH
| 	after "mixed Case"."a task"
| 	as SELECT 'a;b';
< ok - -
> exec
|
| alter table A_APP.A_CLUSTERED add primary key ("a b");
< ok - -
> exec
|
| alter schema A_APP set COMMENT='reads Z_BASE; OMNI_DUMP.Z_BASE.PARENT';
< ok - -
> exec
|
| alter schema A_APP SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter table A_APP.A_CHILD add constraint A_CHILD_FK foreign key (PARENT_ID) references Z_BASE."Parent" (ID);
< ok - -
> exec
|
| alter table A_APP.A_CHILD add constraint A_CHILD_SELF foreign key (SELF_ID) references A_APP.A_CHILD (ID);
< ok - -
> exec
|
| alter table A_APP.A_CHILD SET TAG Z_BASE.Z_TAG='b';
< ok - -
> exec
|
| alter table A_APP.A_CHILD modify column REGION SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter table A_APP.A_CLUSTERED modify column "a b" SET TAG Z_BASE.Z_TAG='b';
< ok - -
> exec
|
| alter table A_APP.A_DYNAMIC SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter table A_APP.A_DYNAMIC_ICEBERG SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter table A_APP.A_KEYS add constraint A_FAR foreign key (A) references Z_BASE."Parent" (ID) rely;
< ok - -
> exec
|
| alter table A_APP.A_KEYS add foreign key (C) references A_APP.A_KEYS (B);
< ok - -
> exec
|
| alter iceberg table A_APP.A_LAKE add constraint A_LAKE_KEY foreign key (ID) references A_APP.Z_LAKE (ID);
< ok - -
> exec
|
| alter table A_APP.A_TAGGED SET TAG Z_BASE.Z_TAG='b';
< ok - -
> exec
|
| alter table A_APP.A_TAGGED modify column ONLY_ONE SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter iceberg table A_APP.Z_LAKE SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter iceberg table A_APP.Z_LAKE modify column ID SET TAG Z_BASE.Z_TAG='b';
< ok - -
> exec
|
| alter table A_APP.Z_SERVED modify column S SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter table A_APP.A_EXTERNAL SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter table A_APP.A_FILED add foreign key (C) references A_APP.Z_FILED ("c d");
< ok - -
> exec
|
| alter table A_APP.Z_FILED modify column S SET TAG Z_BASE.Z_TAG='b';
< ok - -
> exec
|
| alter view A_APP.A_RENAMED SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter view A_APP.A_RENAMED modify column "as" SET TAG Z_BASE.Z_TAG='b';
< ok - -
> exec
|
| alter function A_APP.A_TWICE(NUMBER) SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter procedure A_APP.A_CLEAN(NUMBER) SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter stream A_APP.A_STREAM SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter alert A_APP.A_ALERT SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter pipe A_APP.A_PIPE SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter schema A_SET set DATA_RETENTION_TIME_IN_DAYS=0 DEFAULT_DDL_COLLATION='en-ci';
< ok - -
> exec
|
| alter schema PUBLIC set COMMENT='the default schema';
< ok - -
> exec
|
| alter stage PUBLIC.Z_STAGE SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter schema Z_BASE set DATA_RETENTION_TIME_IN_DAYS=0;
< ok - -
> exec
|
| alter table Z_BASE."Parent" add constraint "Parent_FK" foreign key (LAST_CHILD) references A_APP.A_CHILD (ID);
< ok - -
> exec
|
| alter type Z_BASE.Z_AGE SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| alter schema "mixed Case" set COMMENT='managed';
< ok - -
> exec
|
| alter function "mixed Case"."f (n"("mixed Case"."my type", DATE) SET TAG Z_BASE.Z_TAG='a';
< ok - -
> exec
|
| execute immediate 'begin
| 	let name := ''"'' || replace(current_database(), ''"'', ''""'') || ''"'';
| 	alter database identifier(:name) SET TAG Z_BASE.Z_TAG=''b'';
| end';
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
| SELECT SCHEMA_NAME, IS_TRANSIENT, IS_MANAGED_ACCESS, RETENTION_TIME, COMMENT FROM "Omni restored".INFORMATION_SCHEMA.SCHEMATA WHERE LOWER(SCHEMA_NAME) NOT IN ('information_schema') ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "TEXT" "string"
< column "IS_TRANSIENT" "TEXT" "string"
< column "IS_MANAGED_ACCESS" "TEXT" "string"
< column "RETENTION_TIME" "FIXED" "string" precision 38 scale 0
< column "COMMENT" "TEXT" "string"
< row
: string
| A_APP
: string
| NO
: string
| NO
: string
| 1
: string
| reads Z_BASE; OMNI_DUMP.Z_BASE.PARENT
< row
: string
| A_SET
: string
| NO
: string
| NO
: string
| 0
: null
< row
: string
| PUBLIC
: string
| NO
: string
| NO
: string
| 1
: string
| the default schema
< row
: string
| Z_BASE
: string
| YES
: string
| NO
: string
| 0
: null
< row
: string
| mixed Case
: string
| NO
: string
| YES
: string
| 1
: string
| managed
> query
| SHOW PARAMETERS IN SCHEMA "Omni restored"."A_APP"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 1
: string
| 1
: string
|
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
> query
| SHOW PARAMETERS IN SCHEMA "Omni restored"."A_SET"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 1
: string
| SCHEMA
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
| en-ci
: string
|
: string
| SCHEMA
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
> query
| SHOW PARAMETERS IN SCHEMA "Omni restored"."PUBLIC"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 1
: string
| 1
: string
|
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
> query
| SHOW PARAMETERS IN SCHEMA "Omni restored"."Z_BASE"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 1
: string
| SCHEMA
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
> query
| SHOW PARAMETERS IN SCHEMA "Omni restored"."mixed Case"
< result
< column "key" "TEXT" "string"
< column "value" "TEXT" "string"
< column "default" "TEXT" "string"
< column "level" "TEXT" "string"
< column "description" "TEXT" "string"
< column "type" "TEXT" "string"
< row
: string
| AGENT_METRIC_LOOKBACK_SECONDS
: string
| 86400
: string
| 86400
: string
|
: string
| How far back, in seconds, to look when evaluating Cortex Agent data metrics. Default: 86400 (1 day).
: string
| NUMBER
< row
: string
| ALLOW_ROW_TIMESTAMP
: string
| false
: string
| false
: string
|
: string
| Support row timestamp on table. If set on schema level and higher, the callbacks below will not perform table specific validations and not affect existing tables.  New tables will be created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| ALLOW_V3_EXPRESSION_DEFAULTS
: string
| false
: string
| false
: string
|
: string
| When true, allows non-constant expression default values on V3 Iceberg columns. Expression defaults are evaluated by Snowflake at write time only. External engines see no default and must supply values or get NULL.
: string
| BOOLEAN
< row
: string
| BASE_LOCATION_PREFIX
: string
|
: string
|
: string
|
: string
| The base location prefix for managed or converted Iceberg table data relative to the Iceberg tables' external volume active storage location
: string
| STRING
< row
: string
| CATALOG
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to use for iceberg tables
: string
| STRING
< row
: string
| CATALOG_SYNC
: string
|
: string
|
: string
|
: string
| Name of the catalog integration to sync this table
: string
| STRING
< row
: string
| CHANGE_TRACKING_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When true, CREATE TABLE / CTAS that omit the CHANGE_TRACKING clause create the table with change tracking enabled. An explicit CHANGE_TRACKING clause in the DDL still wins.
: string
| BOOLEAN
< row
: string
| DATA_METRIC_SCHEDULE
: string
| 60 MINUTES
: string
| 60 MINUTES
: string
|
: string
| Specify the schedule that data metric functions associated to the table must be executed in order to be used for evaluation.
: string
| STRING
< row
: string
| DATA_RETENTION_TIME_IN_DAYS
: string
| 1
: string
| 1
: string
|
: string
| number of days to retain the old version of deleted/updated data
: string
| NUMBER
< row
: string
| DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all the new columns created by the DDL statements (if not specified)
: string
| STRING
< row
: string
| DEFAULT_METADATA_WRITE_FORMAT
: string
| SNOWFLAKE
: string
| SNOWFLAKE
: string
|
: string
| Default metadata write format for tables created in this database or schema. Valid values: SNOWFLAKE, ICEBERG. Note: catalog-linked databases (CLDs) always promote CREATE TABLE DDLs to Iceberg implicitly, regardless of this parameter's stored value. The parameter cannot be modified on a CLD.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
| SYSTEM_COMPUTE_POOL_CPU
: string
|
: string
| The default CPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_NOTEBOOK_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
| SYSTEM_COMPUTE_POOL_GPU
: string
|
: string
| The default GPU compute pool used to run Notebooks.
: string
| STRING
< row
: string
| DEFAULT_PYTHON_ARTIFACT_REPOSITORY
: string
|
: string
|
: string
|
: string
| Default Python artifact repository for account workloads
: string
| STRING
< row
: string
| DEFAULT_STREAMLIT_NOTEBOOK_WAREHOUSE
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
| SYSTEM$STREAMLIT_NOTEBOOK_WH
: string
|
: string
| The warehouse to run streamlits/notebooks if the WAREHOUSE property is not explicitly specified on the streamlit/notebook objects
: string
| STRING
< row
: string
| ENABLE_CONSOLE_OUTPUT
: string
| false
: string
| false
: string
|
: string
| Enable stdout/stderr fast path logging for anonyous stored procs. This is a public parameter (similar to LOG_LEVEL).
: string
| BOOLEAN
< row
: string
| ENABLE_DATA_COMPACTION
: string
| true
: string
| true
: string
|
: string
| User-visible parameter that controls table storage optimization for managed Iceberg tables.
: string
| BOOLEAN
< row
: string
| ENABLE_ICEBERG_MERGE_ON_READ
: string
| true
: string
| true
: string
|
: string
| Deprecated. Use ICEBERG_MERGE_ON_READ_BEHAVIOR to control merge-on-read on Iceberg tables.
: string
| BOOLEAN
< row
: string
| EXTERNAL_VOLUME
: string
|
: string
|
: string
|
: string
| Name of an external volume that will be used for persisted Iceberg metadata and data files.
: string
| STRING
< row
: string
| ICEBERG_DEFAULT_DDL_COLLATION
: string
|
: string
|
: string
|
: string
| Collation that is used for all new columns created by DDL statements on Snowflake-managed Iceberg tables (if not specified).
: string
| STRING
< row
: string
| ICEBERG_MERGE_ON_READ_BEHAVIOR
: string
| auto
: string
| auto
: string
|
: string
| Controls merge-on-read behavior on Iceberg tables. Valid values are auto, enabled, and disabled. For 'auto' setting, MoR is enabled by default EXCEPT for v2 managed tables.
: string
| STRING
< row
: string
| ICEBERG_VERSION_DEFAULT
: string
| 2
: string
| 2
: string
|
: string
| Default Iceberg version for new managed Iceberg table creation. Overridden by table-level ICEBERG_VERSION property if specified. Note: the default value must be synced with the default value of ICEBERG_VERSION
: string
| NUMBER
< row
: string
| LOG_EVENT_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_EVENT_LEVEL to use when filtering log events
: string
| STRING
< row
: string
| LOG_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| LOG_LEVEL to use when filtering events
: string
| STRING
< row
: string
| MAX_DATA_EXTENSION_TIME_IN_DAYS
: string
| 14
: string
| 14
: string
|
: string
| Maximum number of days to extend data retention beyond the retention period to prevent a stream becoming stale.
: string
| NUMBER
< row
: string
| METRIC_LEVEL
: string
| NONE
: string
| NONE
: string
|
: string
| METRIC_LEVEL value to control whether to emit metrics to Event Table
: string
| STRING
< row
: string
| OAUTH_AUTHORIZATION_SERVER
: string
|
: string
|
: string
|
: string
| Name of the External OAuth security integration whose issuer authenticates bearer tokens for API resources in this scope. When unset, Snowflake OAuth is used.
: string
| STRING
< row
: string
| OAUTH_SCOPES_SUPPORTED
: string
|
: string
|
: string
|
: string
| Comma-separated list of OAuth scopes clients should request when authenticating to API resources in this scope. When unset, Snowflake OAuth defaults to session:role:all.
: string
| STRING
< row
: string
| OPTIMIZE_DATA_LAYOUT
: string
| true
: string
| true
: string
|
: string
| Enable writing Iceberg data files with random subpaths in the data directory for an Iceberg table
: string
| BOOLEAN
< row
: string
| PIPE_EXECUTION_PAUSED
: string
| false
: string
| false
: string
|
: string
| Pause processing of files for a pipe
: string
| BOOLEAN
< row
: string
| PURGE_ON_DROP_TABLE
: string
| false
: string
| false
: string
|
: string
| When set to TRUE on a table, schema, or database in a catalog-linked database, DROP TABLE automatically purges the table's data and metadata files from the external Iceberg catalog.
: string
| BOOLEAN
< row
: string
| QUOTED_IDENTIFIERS_IGNORE_CASE
: string
| false
: string
| false
: string
|
: string
| If true, the case of quoted identifiers is ignored
: string
| BOOLEAN
< row
: string
| REPLACE_INVALID_CHARACTERS
: string
| false
: string
| false
: string
|
: string
| Replace invalid UTF-8 characters found in Iceberg table external data files with the Unicode replacement character
: string
| BOOLEAN
< row
: string
| REPLICABLE_WITH_FAILOVER_GROUPS
: string
| UNSET
: string
| UNSET
: string
|
: string
| Indicates whether the current object is replicable with a failover group. Default behavior is UNSET. Accepted values are 'YES' and 'NO'(case-insensitive).
: string
| STRING
< row
: string
| ROW_TIMESTAMP_DEFAULT
: string
| false
: string
| false
: string
|
: string
| When set to true, new tables are created with row timestamp enabled.
: string
| BOOLEAN
< row
: string
| SERVERLESS_TASK_MAX_STATEMENT_SIZE
: string
| X2Large
: string
| X2Large
: string
|
: string
| The maximum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVERLESS_TASK_MIN_STATEMENT_SIZE
: string
| XSMALL
: string
| XSMALL
: string
|
: string
| The minimum warehouse size to use for a serverless Task
: string
| STRING
< row
: string
| SERVICE_CALLER_TOKEN_VALIDITY_SECS
: string
| 120
: string
| 120
: string
|
: string
| Maximum validity period in seconds for service caller tokens. Can be set at the service, schema, database, or account level.
: string
| NUMBER
< row
: string
| STAGE_UNDROP_RETENTION_TIME_IN_DAYS
: string
| 0
: string
| 0
: string
|
: string
| Number of days a dropped stage can be restored with UNDROP STAGE
: string
| NUMBER
< row
: string
| STORAGE_SERIALIZATION_POLICY
: string
| OPTIMIZED
: string
| OPTIMIZED
: string
|
: string
| Storage serialization policy used for managed Iceberg table. This include encodings and compressions
: string
| STRING
< row
: string
| SUSPEND_ALERT_AFTER_NUM_FAILURES
: string
| 0
: string
| 0
: string
|
: string
| Customer-configurable threshold for the number of consecutive failures before auto-suspending an alert. Can be set at ACCOUNT, DATABASE, or SCHEMA level.
: string
| NUMBER
< row
: string
| SUSPEND_TASK_AFTER_NUM_FAILURES
: string
| 10
: string
| 10
: string
|
: string
| How many times a task must fail in a row before it is automatically suspended. 0 disables auto-suspending.
: string
| NUMBER
< row
: string
| TARGET_FILE_SIZE
: string
| AUTO
: string
| AUTO
: string
|
: string
| Target file size for iceberg tables.
: string
| STRING
< row
: string
| TASK_AUTO_RETRY_ATTEMPTS
: string
| 0
: string
| 0
: string
|
: string
| Maximum Automatic Retries Allowed For A User Task
: string
| NUMBER
< row
: string
| TRACE_LEVEL
: string
| OFF
: string
| OFF
: string
|
: string
| Trace level value to use when generating/filtering trace events
: string
| STRING
< row
: string
| USER_TASK_MANAGED_INITIAL_WAREHOUSE_SIZE
: string
| Medium
: string
| Medium
: string
|
: string
| The initial size of warehouse to use for managed warehouses in the absence of history
: string
| STRING
< row
: string
| USER_TASK_MINIMUM_TRIGGER_INTERVAL_IN_SECONDS
: string
| 30
: string
| 30
: string
|
: string
| Minimum amount of time between Triggered Task executions in seconds
: string
| NUMBER
< row
: string
| USER_TASK_TIMEOUT_MS
: string
| 3600000
: string
| 3600000
: string
|
: string
| User task execution timeout in milliseconds
: string
| NUMBER
< row
: string
| VENDED_CREDENTIAL_STORAGE_REGION
: string
|
: string
|
: string
|
: string
| GCS region for credential-vended Iceberg tables; bypasses getBucketLocation()
: string
| STRING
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
| 			DATA_TYPE_ALIAS,
| 			DTD_IDENTIFIER,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			IFNULL(COMMENT, ''),
| 			CHARACTER_MAXIMUM_LENGTH,
| 			NUMERIC_PRECISION,
| 			NUMERIC_SCALE,
| 			DATETIME_PRECISION,
| 			IS_IDENTITY,
| 			IDENTITY_START,
| 			IDENTITY_INCREMENT,
| 			IDENTITY_ORDERED,
| 			KIND,
| 			EXPRESSION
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
< column "DATA_TYPE_ALIAS" "TEXT" "string"
< column "DTD_IDENTIFIER" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "TEXT" "string"
< column "IFNULL(COLLATION_NAME, '')" "TEXT" "string"
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< column "CHARACTER_MAXIMUM_LENGTH" "FIXED" "string" precision 38 scale 0
< column "NUMERIC_PRECISION" "FIXED" "string" precision 38 scale 0
< column "NUMERIC_SCALE" "FIXED" "string" precision 38 scale 0
< column "DATETIME_PRECISION" "FIXED" "string" precision 38 scale 0
< column "IS_IDENTITY" "TEXT" "string"
< column "IDENTITY_START" "FIXED" "string" precision 38 scale 0
< column "IDENTITY_INCREMENT" "FIXED" "string" precision 38 scale 0
< column "IDENTITY_ORDERED" "TEXT" "string"
< column "KIND" "TEXT" "string"
< column "EXPRESSION" "TEXT" "string"
< row
: string
| A_APP
: string
| A_AUTO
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_BARE
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| TEXT(20)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| NUMBER(12,2)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| Z_BASE.Z_AGE
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| BOOLEAN
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| TIMESTAMP_NTZ(3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 3
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| VARIANT
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_CLUSTERED
: string
| a b
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
| it's
: null
: string
| 38
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_CLUSTERED
: string
| REGION
: string
| 2
: null
: string
| YES
: string
| TEXT
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| BOOLEAN
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_CTE
: string
| N
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
|
: null
: string
| 1
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_DYNAMIC_ICEBERG
: string
| ID
: string
| 1
: null
: string
| YES
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
: null
: null
: string
|
: string
|
: string
| timestamp when event record was added
: null
: null
: null
: string
| 9
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| event period starting timestamp for metrics and spans
: null
: null
: null
: string
| 9
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| used when capturing logs that do not have an accompanying timestamp
: null
: null
: null
: string
| 9
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| tracing context
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| for future use
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| attributes that identify the source of an event
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| scope for signals
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| for future use
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| fixed fields for each signal type
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| variable attributes for each signal type
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| primary event value
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| exemplars for metrics
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| TEXT(16777216)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c1') AS VARCHAR)
< row
: string
| A_APP
: string
| A_FILED
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_FILED
: string
| C
: string
| 2
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| TO_NUMBER(GET(VALUE, 'c1'))
< row
: string
| A_APP
: string
| A_FROZEN
: string
| ID
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_GROUPED
: string
| REGION
: string
| 1
: null
: string
| YES
: string
| TEXT
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_GROUPED
: string
| N
: string
| 2
: null
: string
| YES
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
|
: null
: string
| 18
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_INTERVALS
: string
| Y
: string
| 1
: null
: string
| YES
: string
| INTERVAL YEAR TO MONTH
: string
| INTERVAL YEAR(9) TO MONTH
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_INTERVALS
: string
| D
: string
| 2
: null
: string
| YES
: string
| INTERVAL DAY TO SECOND
: string
| INTERVAL DAY(3) TO SECOND(2)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_INTERVALS
: string
| S
: string
| 3
: null
: string
| YES
: string
| INTERVAL SECOND
: string
| INTERVAL SECOND(4,1)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_INTERVALS
: string
| YE
: string
| 4
: null
: string
| YES
: string
| INTERVAL YEAR
: string
| INTERVAL YEAR(3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_KEYS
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_KEYS
: string
| B
: string
| 2
: null
: string
| NO
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_KEYS
: string
| C
: string
| 3
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_KEYS
: string
| d e
: string
| 4
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_LAKE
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_LAKE
: string
| o p
: string
| 2
: null
: string
| NO
: string
| OBJECT
: string
| OBJECT("A B" INT NOT NULL, "D E" ARRAY(LONG), F OBJECT("G,H" STRING))
: string
| $2:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_LAKE
: string
| M
: string
| 3
: null
: string
| YES
: string
| MAP
: string
| MAP(STRING, INT)
: string
| $3:m
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_LAKE
: string
| select
: string
| 4
: string
| 1
: string
| YES
: string
| NUMBER
: string
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| O
: string
| 1
: null
: string
| YES
: string
| OBJECT
: string
| OBJECT("A B" NUMBER(38,0), "IT""S, X" VARCHAR(3), LOW ARRAY(NUMBER(5,2)))
: string
| $1:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| A
: string
| 2
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY("MIXED CASE"."MY TYPE")
: string
| $2:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| M
: string
| 3
: null
: string
| YES
: string
| MAP
: string
| MAP(NUMBER(38,0), OBJECT(X TIME(3), F FLOAT, D DATE))
: string
| $3:m
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| V
: string
| 4
: null
: string
| YES
: string
| VECTOR
: string
| VECTOR(INT, 4)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| NO_KEYS
: string
| 5
: null
: string
| YES
: string
| OBJECT
: string
| OBJECT()
: string
|
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| LISTED
: string
| 6
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY(OBJECT())
: string
| $6:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_NESTED
: string
| ANY_KEYS
: string
| 7
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY(OBJECT)
: string
| $7:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_OPTIONS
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_OPTIONS
: string
| S
: string
| 2
: null
: string
| YES
: string
| TEXT
: string
| TEXT(16777216)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_PARTITIONED
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_PARTITIONED
: string
| P
: string
| 2
: null
: string
| YES
: string
| TEXT
: string
| TEXT(16777216)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| PARTITION_COLUMN
: string
| SPLIT_PART(METADATA$FILENAME, '/', 1)
< row
: string
| A_APP
: string
| A_PARTITIONED
: string
| C
: string
| 3
: null
: string
| YES
: string
| TEXT
: string
| TEXT(16777216)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c1') AS VARCHAR)
< row
: string
| A_APP
: string
| A_RECURSIVE
: string
| N
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_REFRESHED
: string
| ID
: string
| 1
: null
: string
| YES
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
| one
: null
: string
| 38
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_RENAMED
: string
| as
: string
| 1
: null
: string
| YES
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| V
: string
| 1
: null
: string
| YES
: string
| VECTOR
: string
| VECTOR(FLOAT, 3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| A
: string
| 2
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY(NUMBER(38,0))
: string
| $2:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| M
: string
| 3
: null
: string
| YES
: string
| MAP
: string
| MAP(VARCHAR(16777216), NUMBER(38,0))
: string
| $3:m
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| O
: string
| 4
: null
: string
| YES
: string
| OBJECT
: string
| OBJECT(X NUMBER(38,0), Y VARCHAR(16777216))
: string
| $4:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| SA
: string
| 5
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| T
: string
| 6
: null
: string
| YES
: string
| TIME
: string
| TIME(3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 3
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SELECTED
: string
| B
: string
| 7
: null
: string
| YES
: string
| BINARY
: string
| BINARY(10)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SERVED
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_SHARED
: string
| N
: string
| 1
: null
: string
| YES
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
|
: null
: string
| 1
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TAGGED
: string
| ONLY_ONE
: string
| 1
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| TEXT(16777216)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED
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
| NUMBER(5,0)
: null
: string
|
: string
|
: string
| short
: null
: string
| 5
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED
: string
| REGION
: string
| 2
: null
: string
| YES
: string
| TEXT
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED
: string
| AMOUNT
: string
| 3
: null
: string
| YES
: string
| TEXT
: string
| TEXT(40)
: null
: string
|
: string
| en-ci
: string
|
: string
| 40
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED_LAKE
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED_SERVED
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
| NUMBER(5,0)
: null
: string
|
: string
|
: string
|
: null
: string
| 5
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPED_SERVED
: string
| R
: string
| 2
: null
: string
| YES
: string
| TEXT
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| V
: string
| 1
: null
: string
| YES
: string
| VECTOR
: string
| VECTOR(FLOAT, 3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| A
: string
| 2
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY(NUMBER(38,0))
: string
| $2:e
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| M
: string
| 3
: null
: string
| YES
: string
| MAP
: string
| MAP(VARCHAR(16777216), NUMBER(38,0))
: string
| $3:m
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| O
: string
| 4
: null
: string
| YES
: string
| OBJECT
: string
| OBJECT(X NUMBER(38,0), Y VARCHAR(16777216))
: string
| $4:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| SA
: string
| 5
: null
: string
| YES
: string
| ARRAY
: string
| ARRAY
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| SO
: string
| 6
: null
: string
| YES
: string
| OBJECT
: string
| OBJECT
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| B
: string
| 7
: null
: string
| YES
: string
| BINARY
: string
| BINARY(10)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| T
: string
| 8
: null
: string
| YES
: string
| TIME
: string
| TIME(3)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 3
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| C
: string
| 9
: null
: string
| YES
: string
| TEXT
: string
| TEXT(3)
: null
: string
|
: string
|
: string
|
: string
| 3
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| F
: string
| 10
: null
: string
| YES
: string
| FLOAT
: string
| FLOAT
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| G
: string
| 11
: null
: string
| YES
: string
| GEOGRAPHY
: string
| GEOGRAPHY
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| GM
: string
| 12
: null
: string
| YES
: string
| GEOMETRY
: string
| GEOMETRY
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| L
: string
| 13
: null
: string
| YES
: string
| TIMESTAMP_LTZ
: string
| TIMESTAMP_LTZ(6)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 6
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| TZ
: string
| 14
: null
: string
| YES
: string
| TIMESTAMP_TZ
: string
| TIMESTAMP_TZ
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 9
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| D
: string
| 15
: null
: string
| YES
: string
| DECFLOAT
: string
| DECFLOAT
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| U
: string
| 16
: null
: string
| YES
: string
| UUID
: string
| UUID
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| S
: string
| 17
: string
| 'it''s.NEXTVAL'
: string
| YES
: string
| TEXT
: string
| TEXT(16777216)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| N
: string
| 18
: string
| -3
: string
| YES
: string
| NUMBER
: string
| NUMBER(5,0)
: null
: string
|
: string
|
: string
|
: null
: string
| 5
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| MINE
: string
| 19
: null
: string
| YES
: string
| "Omni restored"."mixed Case"."my type"
: string
| "MIXED CASE"."MY TYPE"
: null
: string
|
: string
|
: string
|
: string
| 5
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| VC
: string
| 20
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(10,2)
: null
: string
|
: string
|
: string
| virtual
: null
: string
| 10
: string
| 2
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| CAST(F AS NUMBER(10,2))
< row
: string
| A_APP
: string
| A_TYPES
: string
| Q
: string
| 21
: string
| Omni restored.mixed Case.my seq.NEXTVAL
: string
| YES
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_TYPES
: string
| K
: string
| 22
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| YES
: string
| 5
: string
| 2
: string
| NO
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_UNSCHEDULED
: string
| ID
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_USER_PARTITIONED
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| A_USER_PARTITIONED
: string
| P
: string
| 2
: null
: string
| YES
: string
| TEXT
: string
| TEXT(16777216)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| PARTITION_COLUMN
: string
| CAST(GET(PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION), 'P') AS VARCHAR)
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| NEXTVAL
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_CTE
: string
| N
: string
| 1
: null
: string
| NO
: string
| NUMBER
: null
: null
: string
|
: string
|
: string
|
: null
: string
| 1
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_FILED
: string
| VALUE
: string
| 1
: null
: string
| YES
: string
| VARIANT
: null
: null
: string
|
: string
|
: string
| The value of this row
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_FILED
: string
| c d
: string
| 2
: null
: string
| NO
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| TO_NUMBER(GET(VALUE, 'c1'))
< row
: string
| A_APP
: string
| Z_FILED
: string
| S
: string
| 3
: null
: string
| YES
: string
| TEXT
: string
| TEXT(3)
: null
: string
|
: string
|
: string
|
: string
| 3
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c2') AS VARCHAR(3))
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| TEXT(10)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| a, b
: string
| 3
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| C
: string
| 4
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| D
: string
| 5
: null
: string
| YES
: string
| NUMBER
: string
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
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
| INT
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
: string
| L
: string
| 2
: null
: string
| YES
: string
| NUMBER
: string
| LONG
: null
: string
|
: string
|
: string
|
: null
: string
| 19
: string
| 0
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
: string
| D
: string
| 3
: null
: string
| YES
: string
| NUMBER
: string
| DECIMAL(12, 2)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
: string
| S
: string
| 4
: null
: string
| NO
: string
| TEXT
: string
| STRING
: null
: string
|
: string
|
: string
| it's
: string
| 134217728
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_LAKE
: string
| T
: string
| 5
: null
: string
| YES
: string
| TIMESTAMP_NTZ
: string
| TIMESTAMP_NTZ(6)
: null
: string
|
: string
|
: string
|
: null
: null
: null
: string
| 6
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_SERVED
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_SERVED
: string
| O
: string
| 2
: null
: string
| NO
: string
| OBJECT
: string
| OBJECT("A B" NUMBER(38,0), X VARCHAR(3))
: string
| $2:s
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_APP
: string
| Z_SERVED
: string
| S
: string
| 3
: string
| 'x'
: string
| YES
: string
| TEXT
: string
| TEXT(16777216)
: null
: string
|
: string
|
: string
| a letter
: string
| 16777216
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
: null
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
< row
: string
| A_SET
: string
| A_COLLATED
: string
| S
: string
| 1
: null
: string
| YES
: string
| TEXT
: string
| TEXT(16777216)
: null
: string
|
: string
| en-ci
: string
|
: string
| 16777216
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| NUMBER(38,0)
: null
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
: null
: string
| YES
: string
| 1
: string
| 1
: string
| YES
: string
| COLUMN
: null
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
| DATE
: null
: string
|
: string
|
: string
|
: null
: null
: null
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| TEXT(20)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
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
| TEXT(80)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| TEXT(20)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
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
| NUMBER(38,0)
: null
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
: null
: string
| NO
: null
: null
: null
: string
| COLUMN
: null
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			TABLE_TYPE,
| 			IS_TRANSIENT,
| 			IS_HYBRID,
| 			IS_DYNAMIC,
| 			IS_ICEBERG,
| 			ROW_COUNT,
| 			BYTES,
| 			IFNULL(COMMENT, '')
| 		FROM "Omni restored".INFORMATION_SCHEMA.TABLES
| 		WHERE TABLE_TYPE NOT IN ('VIEW', 'MATERIALIZED VIEW') AND LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "TABLE_TYPE" "TEXT" "string"
< column "IS_TRANSIENT" "TEXT" "string"
< column "IS_HYBRID" "TEXT" "string"
< column "IS_DYNAMIC" "TEXT" "string"
< column "IS_ICEBERG" "TEXT" "string"
< column "ROW_COUNT" "FIXED" "string" precision 38 scale 0
< column "BYTES" "FIXED" "string" precision 38 scale 0
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< row
: string
| A_APP
: string
| A_AUTO
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_BARE
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_CHILD
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_CLUSTERED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
: string
| 0
: string
| 0
: string
| x as y
< row
: string
| A_APP
: string
| A_COUNTED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| A_DYNAMIC_ICEBERG
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| YES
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
| A_EVENTS
: string
| EVENT TABLE
: null
: string
| NO
: string
| NO
: string
| NO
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
| A_EXTERNAL
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_FILED
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
|
< row
: string
| A_APP
: string
| A_FROZEN
: string
| BASE TABLE
: string
| YES
: string
| NO
: string
| YES
: string
| NO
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
| A_GROUPED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| BASE TABLE
: string
| NO
: string
| YES
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| YES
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
| A_INTERACTIVE
: string
| INTERACTIVE TABLE
: null
: string
| NO
: string
| NO
: string
| NO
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
| A_INTERVALS
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_KEYS
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_LAKE
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| YES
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
| A_NESTED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_OPTIONS
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_PARTITIONED
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
| partitioned
< row
: string
| A_APP
: string
| A_REFRESHED
: string
| INTERACTIVE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
: string
| 0
: string
| 0
: string
| refreshed
< row
: string
| A_APP
: string
| A_SELECTED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_SERVED
: string
| INTERACTIVE TABLE
: null
: string
| NO
: string
| NO
: string
| NO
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
| A_TAGGED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| YES
: string
| NO
: string
| NO
: string
| NO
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
| A_TYPED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| A_TYPED_LAKE
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| YES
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
| A_TYPED_SERVED
: string
| INTERACTIVE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| A_TYPES
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| A_UNSCHEDULED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| YES
: string
| NO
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
| A_USER_PARTITIONED
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
: string
| 0
: string
|
< row
: string
| A_APP
: string
| NEXTVAL
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| Z_FILED
: string
| EXTERNAL TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: null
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
| BASE TABLE
: string
| NO
: string
| YES
: string
| NO
: string
| NO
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
| Z_LAKE
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| YES
: string
| 0
: string
| 0
: string
| a lake
< row
: string
| A_APP
: string
| Z_SERVED
: string
| INTERACTIVE TABLE
: null
: string
| NO
: string
| NO
: string
| NO
: string
| 0
: string
| 0
: string
| served
< row
: string
| A_SET
: string
| A_COLLATED
: string
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| YES
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| YES
: string
| NO
: string
| NO
: string
| NO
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
| BASE TABLE
: string
| NO
: string
| NO
: string
| NO
: string
| NO
: string
| 0
: string
| 0
: string
|
> query
| SHOW TABLES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "cluster_by" "TEXT" "string"
< column "rows" "FIXED" "string" precision 38 scale 0
< column "bytes" "FIXED" "string" precision 38 scale 0
< column "owner" "TEXT" "string"
< column "retention_time" "TEXT" "string"
< column "automatic_clustering" "TEXT" "string"
< column "change_tracking" "TEXT" "string"
< column "is_external" "TEXT" "string"
< column "enable_schema_evolution" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "is_event" "TEXT" "string"
< column "is_hybrid" "TEXT" "string"
< column "is_iceberg" "TEXT" "string"
< column "is_dynamic" "TEXT" "string"
< column "is_immutable" "TEXT" "string"
< column "is_interactive" "TEXT" "string"
< column "row_timestamp" "TEXT" "string"
< column "error_logging" "TEXT" "string"
< column "is_cluster_by_auto" "TEXT" "string"
< row
: time 2026-12-31T07:43:23.186-08:00
: string
| A_AUTO
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
| LINEAR
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| Y
< row
: time 2026-12-31T07:43:23.451-08:00
: string
| A_BARE
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:19.134-08:00
: string
| A_CHILD
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
| reads the parent
: string
| LINEAR(REGION)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:23.667-08:00
: string
| A_CLUSTERED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
| x as y
: string
| LINEAR(REGION)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:24.137-08:00
: string
| A_COUNTED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:24.68-08:00
: string
| A_DYNAMIC
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:25.148-08:00
: string
| A_DYNAMIC_ICEBERG
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:25.762-08:00
: string
| A_EVENTS
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:26.071-08:00
: string
| A_EXTERNAL
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:26.352-08:00
: string
| A_FILED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:26.613-08:00
: string
| A_FROZEN
: string
| Omni restored
: string
| A_APP
: string
| TRANSIENT
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:27.13-08:00
: string
| A_GROUPED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:34.329-08:00
: string
| A_HYBRID
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: null
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:35.104-08:00
: string
| A_ICEBERG
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:35.856-08:00
: string
| A_INTERACTIVE
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:36.118-08:00
: string
| A_INTERVALS
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:36.371-08:00
: string
| A_KEYS
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:36.681-08:00
: string
| A_LAKE
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
| LINEAR(ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:37.252-08:00
: string
| A_NESTED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:37.515-08:00
: string
| A_OPTIONS
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
| LINEAR(ID, SUBSTR(S, 1, 2))
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| ON
: string
| ON
: string
| N
: string
| Y
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| ON
: string
| ON
: string
| N
< row
: time 2026-12-31T07:43:37.837-08:00
: string
| A_PARTITIONED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
| partitioned
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:38.11-08:00
: string
| A_REFRESHED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
| refreshed
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:39.149-08:00
: string
| A_SELECTED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:39.747-08:00
: string
| A_SERVED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:40.164-08:00
: string
| A_TAGGED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:40.408-08:00
: string
| A_TRANSIENT
: string
| Omni restored
: string
| A_APP
: string
| TRANSIENT
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:40.664-08:00
: string
| A_TYPED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:41.158-08:00
: string
| A_TYPED_LAKE
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:41.994-08:00
: string
| A_TYPED_SERVED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| ON
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:43.051-08:00
: string
| A_TYPES
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:43.395-08:00
: string
| A_UNSCHEDULED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:43.871-08:00
: string
| A_USER_PARTITIONED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:44.104-08:00
: string
| NEXTVAL
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:44.348-08:00
: string
| Z_FILED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| Y
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:27.661-08:00
: string
| Z_HYBRID
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
|
: string
|
: null
: null
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:44.638-08:00
: string
| Z_LAKE
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
| a lake
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| OFF
: string
| ON
: string
| N
: string
| Y
: string
| ROLE
: string
| N
: string
| N
: string
| Y
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| ON
: string
| N
< row
: time 2026-12-31T07:43:39.428-08:00
: string
| Z_SERVED
: string
| Omni restored
: string
| A_APP
: string
| TABLE
: string
| served
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| ON
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| Y
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:45.345-08:00
: string
| A_COLLATED
: string
| Omni restored
: string
| A_SET
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| OFF
: string
| OFF
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:24.395-08:00
: string
| Parent
: string
| Omni restored
: string
| Z_BASE
: string
| TRANSIENT
: string
| it's OMNI_DUMP.Z_BASE."Parent"; -- not a comment
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:22.413-08:00
: string
| Z_MAPPING
: string
| Omni restored
: string
| Z_BASE
: string
| TRANSIENT
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 0
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
< row
: time 2026-12-31T07:43:45.578-08:00
: string
| t.1
: string
| Omni restored
: string
| mixed Case
: string
| TABLE
: string
|
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 1
: string
| OFF
: string
| ON
: string
| N
: string
| N
: string
| ROLE
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| N
: string
| OFF
: string
| OFF
: string
| N
> query
| SHOW COLUMNS IN SCHEMA "Omni restored"."A_APP"
< result
< column "table_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "column_name" "TEXT" "string"
< column "data_type" "TEXT" "string"
< column "null?" "TEXT" "string"
< column "default" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "expression" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "autoincrement" "TEXT" "string"
< column "schema_evolution_record" "TEXT" "string"
< column "write_default" "TEXT" "string"
< row
: string
| A_AUTO
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_BARE
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
| a column comment
: string
| Omni restored
: string
| "Omni restored".Z_BASE.Z_IDS.NEXTVAL
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| PARENT_ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| SELF_ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| AMOUNT
: string
| {"type":"FIXED","precision":12,"scale":2,"nullable":true}
: string
| true
: string
| 1.5
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| AGE
: string
| {"type":"FIXED","precision":3,"scale":0,"nullable":true,"udtName":"\"Omni restored\".Z_BASE.Z_AGE"}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| FLAG
: string
| {"type":"BOOLEAN","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| SEEN
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":3,"nullable":true}
: string
| true
: string
| CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3))
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CHILD
: string
| A_APP
: string
| DATA
: string
| {"type":"VARIANT","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CLUSTERED
: string
| A_APP
: string
| a b
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
| it's
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CLUSTERED
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_COUNTED
: string
| A_APP
: string
| FLAG
: string
| {"type":"BOOLEAN","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_CTE
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":1,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_DYNAMIC
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_DYNAMIC_ICEBERG
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| TIMESTAMP
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| timestamp when event record was added
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| START_TIMESTAMP
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| event period starting timestamp for metrics and spans
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| OBSERVED_TIMESTAMP
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| used when capturing logs that do not have an accompanying timestamp
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| TRACE
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| tracing context
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RESOURCE
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| for future use
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RESOURCE_ATTRIBUTES
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| attributes that identify the source of an event
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| SCOPE
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| scope for signals
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| SCOPE_ATTRIBUTES
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| for future use
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RECORD_TYPE
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| type of the value in the RECORD field
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RECORD
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| fixed fields for each signal type
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| RECORD_ATTRIBUTES
: string
| {"type":"OBJECT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| variable attributes for each signal type
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| primary event value
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EVENTS
: string
| A_APP
: string
| EXEMPLARS
: string
| {"type":"ARRAY","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| exemplars for metrics
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EXTERNAL
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_EXTERNAL
: string
| A_APP
: string
| C
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c1') AS VARCHAR)
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_FILED
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_FILED
: string
| A_APP
: string
| C
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| TO_NUMBER(GET(VALUE, 'c1'))
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_FROZEN
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_GROUPED
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_GROUPED
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":18,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_HYBRID
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_HYBRID
: string
| A_APP
: string
| Z_ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_ICEBERG
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_INTERACTIVE
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_INTERVALS
: string
| A_APP
: string
| Y
: string
| {"type":"INTERVAL YEAR TO MONTH","precision":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_INTERVALS
: string
| A_APP
: string
| D
: string
| {"type":"INTERVAL DAY TO SECOND","precision":3,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_INTERVALS
: string
| A_APP
: string
| S
: string
| {"type":"INTERVAL SECOND","precision":4,"scale":1,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_INTERVALS
: string
| A_APP
: string
| YE
: string
| {"type":"INTERVAL YEAR","precision":3,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_KEYS
: string
| A_APP
: string
| A
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_KEYS
: string
| A_APP
: string
| B
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_KEYS
: string
| A_APP
: string
| C
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_KEYS
: string
| A_APP
: string
| d e
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_LAKE
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_LAKE
: string
| A_APP
: string
| o p
: string
| {"type":"OBJECT","nullable":false,"fields":[{"fieldName":"a b","fieldType":{"type":"FIXED","precision":10,"scale":0,"nullable":false}},{"fieldName":"D e","fieldType":{"type":"ARRAY","nullable":true,"elementType":{"type":"FIXED","precision":19,"scale":0,"nullable":true}}},{"fieldName":"F","fieldType":{"type":"OBJECT","nullable":true,"fields":[{"fieldName":"g,h","fieldType":{"type":"TEXT","length":134217728,"byteLength":134217728,"nullable":true,"fixed":false}}]}}]}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_LAKE
: string
| A_APP
: string
| M
: string
| {"type":"MAP","nullable":true,"keyType":{"type":"TEXT","length":134217728,"byteLength":134217728,"nullable":false,"fixed":false},"valueType":{"type":"FIXED","precision":10,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_LAKE
: string
| A_APP
: string
| select
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":true}
: string
| true
: string
| 1
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: string
| 1
< row
: string
| A_NESTED
: string
| A_APP
: string
| O
: string
| {"type":"OBJECT","nullable":true,"fields":[{"fieldName":"a b","fieldType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}},{"fieldName":"it\"s, x","fieldType":{"type":"TEXT","length":3,"byteLength":12,"nullable":true,"fixed":false}},{"fieldName":"LOW","fieldType":{"type":"ARRAY","nullable":true,"elementType":{"type":"FIXED","precision":5,"scale":2,"nullable":true}}}]}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| A
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"TEXT","length":5,"byteLength":20,"nullable":true,"fixed":false,"udtName":"\"Omni restored\".\"mixed Case\".\"my type\""}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| M
: string
| {"type":"MAP","nullable":true,"keyType":{"type":"FIXED","precision":38,"scale":0,"nullable":false},"valueType":{"type":"OBJECT","nullable":true,"fields":[{"fieldName":"X","fieldType":{"type":"TIME","precision":0,"scale":3,"nullable":true}},{"fieldName":"F","fieldType":{"type":"REAL","nullable":true}},{"fieldName":"D","fieldType":{"type":"DATE","nullable":true}}]}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| V
: string
| {"type":"VECTOR","nullable":true,"vectorElementType":{"type":"FIXED","precision":38,"scale":0,"nullable":false},"dimension":4}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| NO_KEYS
: string
| {"type":"OBJECT","nullable":true,"fields":[]}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| LISTED
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"OBJECT","nullable":true,"fields":[]}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_NESTED
: string
| A_APP
: string
| ANY_KEYS
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"OBJECT","nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_OPTIONS
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_OPTIONS
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_PARTITIONED
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_PARTITIONED
: string
| A_APP
: string
| P
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| PARTITION_COLUMN
: string
| SPLIT_PART(METADATA$FILENAME, '/', 1)
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_PARTITIONED
: string
| A_APP
: string
| C
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c1') AS VARCHAR)
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_RECURSIVE
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_REFRESHED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| one
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_RENAMED
: string
| A_APP
: string
| as
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SECURE
: string
| A_APP
: string
| ONE
: string
| {"type":"TEXT","length":24,"byteLength":96,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| first
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| V
: string
| {"type":"VECTOR","nullable":true,"vectorElementType":{"type":"REAL","nullable":false},"dimension":3}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| A
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| M
: string
| {"type":"MAP","nullable":true,"keyType":{"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":false,"fixed":false},"valueType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| O
: string
| {"type":"OBJECT","nullable":true,"fields":[{"fieldName":"X","fieldType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}},{"fieldName":"Y","fieldType":{"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}}]}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| SA
: string
| {"type":"ARRAY","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| T
: string
| {"type":"TIME","precision":0,"scale":3,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SELECTED
: string
| A_APP
: string
| B
: string
| {"type":"BINARY","length":10,"byteLength":10,"nullable":true,"fixed":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SERVED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SHARED
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":1,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_STREAMED
: string
| A_APP
: string
| FLAG
: string
| {"type":"BOOLEAN","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TAGGED
: string
| A_APP
: string
| ONLY_ONE
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TRANSIENT
: string
| A_APP
: string
| WORD
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":5,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
| short
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPED
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPED
: string
| A_APP
: string
| AMOUNT
: string
| {"type":"TEXT","length":40,"byteLength":160,"nullable":true,"fixed":false,"collation":"en-ci"}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPED_LAKE
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPED_SERVED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":5,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPED_SERVED
: string
| A_APP
: string
| R
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| V
: string
| {"type":"VECTOR","nullable":true,"vectorElementType":{"type":"REAL","nullable":false},"dimension":3}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| A
: string
| {"type":"ARRAY","nullable":true,"elementType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| M
: string
| {"type":"MAP","nullable":true,"keyType":{"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":false,"fixed":false},"valueType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| O
: string
| {"type":"OBJECT","nullable":true,"fields":[{"fieldName":"X","fieldType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}},{"fieldName":"Y","fieldType":{"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}}]}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| SA
: string
| {"type":"ARRAY","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| SO
: string
| {"type":"OBJECT","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| B
: string
| {"type":"BINARY","length":10,"byteLength":10,"nullable":true,"fixed":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| T
: string
| {"type":"TIME","precision":0,"scale":3,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| C
: string
| {"type":"TEXT","length":3,"byteLength":12,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| F
: string
| {"type":"REAL","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| G
: string
| {"type":"GEOGRAPHY","outputType":"OBJECT","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| GM
: string
| {"type":"GEOMETRY","outputType":"OBJECT","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| L
: string
| {"type":"TIMESTAMP_LTZ","precision":0,"scale":6,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| TZ
: string
| {"type":"TIMESTAMP_TZ","precision":0,"scale":9,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| D
: string
| {"type":"DECFLOAT","precision":38,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| U
: string
| {"type":"UUID","nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
| 'it''s.NEXTVAL'
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":5,"scale":0,"nullable":true}
: string
| true
: string
| -3
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| MINE
: string
| {"type":"TEXT","length":5,"byteLength":20,"nullable":true,"fixed":false,"udtName":"\"Omni restored\".\"mixed Case\".\"my type\""}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| VC
: string
| {"type":"FIXED","precision":10,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| CAST(F AS NUMBER(10,2))
: string
| virtual
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| Q
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
| "Omni restored"."mixed Case"."my seq".NEXTVAL
: null
: null
< row
: string
| A_TYPES
: string
| A_APP
: string
| K
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
| IDENTITY START 5 INCREMENT 2 NOORDER
: null
: null
< row
: string
| A_UNSCHEDULED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_USER_PARTITIONED
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_USER_PARTITIONED
: string
| A_APP
: string
| P
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| PARTITION_COLUMN
: string
| CAST(GET(PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION), 'P') AS VARCHAR)
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_VIEW
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_VIEW
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| NEXTVAL
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_CTE
: string
| A_APP
: string
| N
: string
| {"type":"FIXED","precision":1,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_FILED
: string
| A_APP
: string
| VALUE
: string
| {"type":"VARIANT","nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
| The value of this row
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_FILED
: string
| A_APP
: string
| c d
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| VIRTUAL_COLUMN
: string
| TO_NUMBER(GET(VALUE, 'c1'))
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_FILED
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":3,"byteLength":12,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| VIRTUAL_COLUMN
: string
| CAST(GET(VALUE, 'c2') AS VARCHAR(3))
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| NOTE
: string
| {"type":"TEXT","length":10,"byteLength":40,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| a, b
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| C
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_HYBRID
: string
| A_APP
: string
| D
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":10,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| L
: string
| {"type":"FIXED","precision":19,"scale":0,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| D
: string
| {"type":"FIXED","precision":12,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":134217728,"byteLength":134217728,"nullable":false,"fixed":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
| it's
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_LAKE
: string
| A_APP
: string
| T
: string
| {"type":"TIMESTAMP_NTZ","precision":0,"scale":6,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_SERVED
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_SERVED
: string
| A_APP
: string
| O
: string
| {"type":"OBJECT","nullable":false,"fields":[{"fieldName":"a b","fieldType":{"type":"FIXED","precision":38,"scale":0,"nullable":true}},{"fieldName":"X","fieldType":{"type":"TEXT","length":3,"byteLength":12,"nullable":true,"fixed":false}}]}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_SERVED
: string
| A_APP
: string
| S
: string
| {"type":"TEXT","length":16777216,"byteLength":67108864,"nullable":true,"fixed":false}
: string
| true
: string
| 'x'
: string
| COLUMN
: string
|
: string
| a letter
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_VIEW
: string
| A_APP
: string
| ID
: string
| {"type":"FIXED","precision":38,"scale":0,"nullable":false}
: string
| NOT_NULL
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_VIEW
: string
| A_APP
: string
| REGION
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| Z_VIEW
: string
| A_APP
: string
| AMOUNT
: string
| {"type":"FIXED","precision":12,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| COLUMN
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SEMANTIC
: string
| A_APP
: string
| AMT
: string
| {"type":"FIXED","precision":12,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| FACT
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SEMANTIC
: string
| A_APP
: string
| REG
: string
| {"type":"TEXT","length":20,"byteLength":80,"nullable":true,"fixed":false}
: string
| true
: string
|
: string
| DIMENSION
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
< row
: string
| A_SEMANTIC
: string
| A_APP
: string
| TOTAL
: string
| {"type":"FIXED","precision":24,"scale":2,"nullable":true}
: string
| true
: string
|
: string
| METRIC
: string
|
: string
|
: string
| Omni restored
: string
|
: null
: null
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			IFNULL(VIEW_DEFINITION, ''),
| 			IFNULL(IS_SECURE, ''),
| 			IFNULL(COMMENT, '')
| 		FROM "Omni restored".INFORMATION_SCHEMA.VIEWS
| 		WHERE LOWER(TABLE_SCHEMA) NOT IN ('information_schema')
| 		ORDER BY TABLE_SCHEMA, TABLE_NAME
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "IFNULL(VIEW_DEFINITION, '')" "TEXT" "string"
< column "IFNULL(IS_SECURE, '')" "TEXT" "string"
< column "IFNULL(COMMENT, '')" "TEXT" "string"
< row
: string
| A_APP
: string
| A_CTE
: string
|
| create view A_APP.A_CTE (
| 	N
| )
| as WITH Z_CTE AS (SELECT 1 AS N) SELECT Z_CTE.* FROM Z_CTE;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| A_RECURSIVE
: string
|
| create recursive view A_APP.A_RECURSIVE (
| 	N
| )
| as SELECT 1 UNION ALL SELECT N + 1 FROM A_RECURSIVE WHERE N < 3;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| A_RENAMED
: string
|
| create secure view A_APP.A_RENAMED (
| 	"as"
| )
| CHANGE_TRACKING=TRUE
|
| as WITH Q AS (SELECT ID AS I FROM A_APP."NEXTVAL") SELECT I AS "as" FROM Q;
: string
| YES
: string
| x as y
< row
: string
| A_APP
: string
| A_SECURE
: string
|
| create secure view A_APP.A_SECURE (
| 	ONE comment 'first'
| )
| as SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */
| ;
: string
| YES
: string
|
< row
: string
| A_APP
: string
| A_SHARED
: string
|
| create view A_APP.A_SHARED (
| 	N
| )
| as SELECT 1 AS N;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| A_STREAMED
: string
|
| create view A_APP.A_STREAMED (
| 	FLAG
| )
| CHANGE_TRACKING=TRUE
| as SELECT FLAG FROM A_APP.A_COUNTED;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| A_VIEW
: string
|
| create view A_APP.A_VIEW (
| 	ID,
| 	REGION
| )
| as SELECT V.ID, A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| Z_CTE
: string
|
| create view A_APP.Z_CTE (
| 	N
| )
| as SELECT * FROM A_APP.A_CTE;
: string
| NO
: string
|
< row
: string
| A_APP
: string
| Z_VIEW
: string
|
| create view A_APP.Z_VIEW (
| 	ID,
| 	REGION,
| 	AMOUNT
| )
|
| as SELECT ID, REGION, AMOUNT FROM A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
| ;
: string
| NO
: string
| the first view
> query
| SHOW VIEWS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "reserved" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "text" "TEXT" "string"
< column "is_secure" "TEXT" "string"
< column "is_materialized" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "change_tracking" "TEXT" "string"
< row
: time 2026-12-31T07:43:45.807-08:00
: string
| A_CTE
: string
|
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| create view A_APP.A_CTE (
| 	N
| )
| as WITH Z_CTE AS (SELECT 1 AS N) SELECT Z_CTE.* FROM Z_CTE;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:43:46.008-08:00
: string
| A_RECURSIVE
: string
|
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| create recursive view A_APP.A_RECURSIVE (
| 	N
| )
| as SELECT 1 UNION ALL SELECT N + 1 FROM A_RECURSIVE WHERE N < 3;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:43:46.245-08:00
: string
| A_RENAMED
: string
|
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| x as y
: string
|
| create secure view A_APP.A_RENAMED (
| 	"as"
| )
| CHANGE_TRACKING=TRUE
| comment = 'x as y' 
| as WITH Q AS (SELECT ID AS I FROM A_APP."NEXTVAL") SELECT I AS "as" FROM Q;
: string
| true
: string
| false
: string
| ROLE
: string
| ON
< row
: time 2026-12-31T07:43:46.527-08:00
: string
| A_SECURE
: string
|
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| create secure view A_APP.A_SECURE (
| 	ONE comment 'first'
| )
| as SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */
| ;
: string
| true
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:43:20.398-08:00
: string
| A_SHARED
: string
|
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| create view A_APP.A_SHARED (
| 	N
| )
| as SELECT 1 AS N;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:43:47.048-08:00
: string
| A_STREAMED
: string
|
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| create view A_APP.A_STREAMED (
| 	FLAG
| )
| CHANGE_TRACKING=TRUE
| as SELECT FLAG FROM A_APP.A_COUNTED;
: string
| false
: string
| false
: string
| ROLE
: string
| ON
< row
: time 2026-12-31T07:43:19.743-08:00
: string
| A_VIEW
: string
|
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| create view A_APP.A_VIEW (
| 	ID,
| 	REGION
| )
| as SELECT V.ID, A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:43:47.314-08:00
: string
| Z_CTE
: string
|
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
|
| create view A_APP.Z_CTE (
| 	N
| )
| as SELECT * FROM A_APP.A_CTE;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 2026-12-31T07:43:19.448-08:00
: string
| Z_VIEW
: string
|
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| the first view
: string
|
| create view A_APP.Z_VIEW (
| 	ID,
| 	REGION,
| 	AMOUNT
| )
| comment = 'the first view' 
| as SELECT ID, REGION, AMOUNT FROM A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
| ;
: string
| false
: string
| false
: string
| ROLE
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| APPLICABLE_ROLES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The roles that can be applied to the current user.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| APPLICATION_CONFIGURATIONS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The configurations currently defined in the current application that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| APPLICATION_SERVICES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The application services in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| APPLICATION_SPECIFICATIONS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The specification requests currently defined in the current application that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| BACKUPS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| All backups within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| BACKUP_POLICIES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| All backup policies within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| BACKUP_SETS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| All backup sets within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CHECK_CONSTRAINTS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| CHECK constraints defined on tables that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CLASSES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The BUNDLE CLASS that the current user has privileges to view.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CLASS_INSTANCES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The BUNDLE INSTANCE that the current user has privileges to view.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CLASS_INSTANCE_FUNCTIONS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The functions defined in a bundle that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CLASS_INSTANCE_PROCEDURES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The procedures defined in a bundle that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| COLUMNS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The columns of tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CORTEX_SEARCH_SERVICES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The Cortex Search Services defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CORTEX_SEARCH_SERVICE_SCORING_PROFILES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The Cortex Search Service scoring profiles defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| CURRENT_PACKAGES_POLICY
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The packages policy set on the current account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| DATABASES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The databases that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| ELEMENT_TYPES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The element types of structured array types defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| ENABLED_ROLES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The roles that are enabled to the current user.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| EVENT_TABLES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The event tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| EXTERNAL_TABLES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The external tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| FIELDS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The fields of structured object and map types defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| FILE_FORMATS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The file formats defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| FUNCTIONS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The user-defined functions defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| FUNCTION_INVERSES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The function inverse relationships defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| GIT_REPOSITORIES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Git repositories in this database that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| HYBRID_TABLES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The hybrid tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| INDEXES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The indexes defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| INDEX_COLUMNS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The columns of indexes defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| INFORMATION_SCHEMA_CATALOG_NAME
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Identifies the database (or catalog, in SQL terminology) that contains the information_schema
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| LISTINGS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Listings that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| LOAD_HISTORY
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The loading information of the copy command
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| MODEL_VERSIONS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The MODEL VERSIONS that the current user has privileges to view 
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| NOTEBOOKS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Notebooks in this database that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| OBJECT_PRIVILEGES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The privileges on all objects defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| PACKAGES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Available packages in current account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| PIPES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The pipes defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| PROCEDURES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The stored procedures defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| REFERENTIAL_CONSTRAINTS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Referential Constraints in this database that are accessible to the current user
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| REPLICATION_DATABASES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The databases for replication that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| REPLICATION_GROUPS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The replication groups that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SCHEMATA
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The schemas defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_DIMENSIONS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The dimensions of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_FACTS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The facts of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_METRICS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The metrics of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_RELATIONSHIPS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The relationships of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_TABLES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The tables of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_VARIABLES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The variables of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_VIEWS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEMANTIC_VIEW_IMPORTS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The direct imports of Semantic Views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SEQUENCES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The sequences defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SERVICES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The services in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SHARES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Shares that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SNAPSHOTS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| All snapshots within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SNAPSHOT_POLICIES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| All snapshot policies within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| SNAPSHOT_SETS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| All snapshot sets within an account
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| STAGES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Stages in this database that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| STREAMLITS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Streamlits in this database that are accessible by the current user's role
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TABLES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TABLE_CONSTRAINTS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| Constraints defined on the tables in this database that are accessible to the current user
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TABLE_PRIVILEGES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The privileges on tables defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TABLE_STORAGE_METRICS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| All tables within an account, including expired tables.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| TYPES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The user-defined types defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| USAGE_PRIVILEGES
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The usage privileges on sequences defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
< row
: time 1969-12-31T16:00:00-08:00
: string
| VIEWS
: string
|
: string
| Omni restored
: string
| INFORMATION_SCHEMA
: string
|
: string
| The views defined in this database that are accessible to the current user's role.
: string
|
: string
| false
: string
| false
: string
|
: string
| OFF
> query
| SHOW MATERIALIZED VIEWS IN DATABASE "Omni restored"
< error
| 000002 (0A000) "Unsupported feature 'MATERIALIZED VIEW'."
> query
| SHOW PRIMARY KEYS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "table_name" "TEXT" "string"
< column "column_name" "TEXT" "string"
< column "key_sequence" "FIXED" "int64" precision 9 scale 0
< column "constraint_name" "TEXT" "string"
< column "rely" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: time 2026-12-31T07:43:19.134-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| ID
: string
| 1
: string
| A_CHILD_PK
: string
| false
: null
< row
: time 2026-12-31T07:43:52.382-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_CLUSTERED
: string
| a b
: string
| 1
: string
| SYS_CONSTRAINT_f428ea4c-cde8-45a6-9e4c-653e041d2133
: string
| false
: null
< row
: time 2026-12-31T07:43:34.329-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_HYBRID
: string
| ID
: string
| 1
: string
| SYS_CONSTRAINT_4ef61a49-c4b6-4a10-a6c3-b0cc170f4803
: string
| false
: null
< row
: time 2026-12-31T07:43:36.371-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| B
: string
| 1
: string
| SYS_CONSTRAINT_a4da0fca-1d27-463f-8327-85a0c06daa51
: string
| true
: null
< row
: time 2026-12-31T07:43:44.348-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_FILED
: string
| c d
: string
| 1
: string
| Z_FILED_KEY
: string
| false
: null
< row
: time 2026-12-31T07:43:27.661-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_HYBRID
: string
| ID
: string
| 1
: string
| SYS_CONSTRAINT_703f1504-7b69-40ea-ac38-1da9826d261a
: string
| false
: null
< row
: time 2026-12-31T07:43:44.638-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_LAKE
: string
| ID
: string
| 1
: string
| SYS_CONSTRAINT_473d4268-b745-463c-91b5-9fae9e339ae0
: string
| false
: null
< row
: time 2026-12-31T07:43:39.428-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_SERVED
: string
| ID
: string
| 1
: string
| SYS_CONSTRAINT_564abff4-48ef-41e7-8e6f-7de00c028024
: string
| false
: null
< row
: time 2026-12-31T07:43:24.395-08:00
: string
| Omni restored
: string
| Z_BASE
: string
| Parent
: string
| ID
: string
| 1
: string
| Parent_PK
: string
| false
: null
> query
| SHOW UNIQUE KEYS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "table_name" "TEXT" "string"
< column "column_name" "TEXT" "string"
< column "key_sequence" "FIXED" "int64" precision 9 scale 0
< column "constraint_name" "TEXT" "string"
< column "rely" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: time 2026-12-31T07:43:19.134-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| PARENT_ID
: string
| 1
: string
| A_CHILD_UK
: string
| false
: null
< row
: time 2026-12-31T07:43:19.134-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| REGION
: string
| 2
: string
| A_CHILD_UK
: string
| false
: null
< row
: time 2026-12-31T07:43:27.13-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_GROUPED
: string
| REGION
: string
| 1
: string
| SYS_CONSTRAINT_DERIVED_PK
: string
| true
: null
< row
: time 2026-12-31T07:43:36.371-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| A
: string
| 1
: string
| SYS_CONSTRAINT_95918510-0249-4c7f-8da9-473ed1c38757
: string
| false
: null
< row
: time 2026-12-31T07:43:36.371-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| A
: string
| 2
: string
| A_NAMED
: string
| true
: string
| a key
< row
: time 2026-12-31T07:43:36.371-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| B
: string
| 1
: string
| A_NAMED
: string
| true
: string
| a key
< row
: time 2026-12-31T07:43:36.371-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| C
: string
| 1
: string
| SYS_CONSTRAINT_975ec151-b2a9-4aa6-8944-26955cfccda3
: string
| false
: null
< row
: time 2026-12-31T07:43:36.371-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| d e
: string
| 2
: string
| SYS_CONSTRAINT_975ec151-b2a9-4aa6-8944-26955cfccda3
: string
| false
: null
< row
: time 2026-12-31T07:43:44.348-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_FILED
: string
| S
: string
| 1
: string
| SYS_CONSTRAINT_b3ae78af-1f7c-473e-b15c-bbc84113653f
: string
| false
: null
< row
: time 2026-12-31T07:43:27.661-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_HYBRID
: string
| D
: string
| 1
: string
| SYS_CONSTRAINT_b0080171-d65f-4676-b360-653c01c60f7e
: string
| false
: null
< row
: time 2026-12-31T07:43:44.638-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_LAKE
: string
| S
: string
| 1
: string
| Z_ONCE
: string
| false
: null
> query
| SHOW IMPORTED KEYS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "pk_database_name" "TEXT" "string"
< column "pk_schema_name" "TEXT" "string"
< column "pk_table_name" "TEXT" "string"
< column "pk_column_name" "TEXT" "string"
< column "fk_database_name" "TEXT" "string"
< column "fk_schema_name" "TEXT" "string"
< column "fk_table_name" "TEXT" "string"
< column "fk_column_name" "TEXT" "string"
< column "key_sequence" "FIXED" "int64" precision 9 scale 0
< column "update_rule" "TEXT" "string"
< column "delete_rule" "TEXT" "string"
< column "fk_name" "TEXT" "string"
< column "pk_name" "TEXT" "string"
< column "deferrability" "TEXT" "string"
< column "rely" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: time 2026-12-31T07:43:52.944-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| ID
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| SELF_ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| A_CHILD_SELF
: string
| A_CHILD_PK
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:43:57.301-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| ID
: string
| Omni restored
: string
| Z_BASE
: string
| Parent
: string
| LAST_CHILD
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| Parent_FK
: string
| A_CHILD_PK
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:43:54.132-08:00
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| B
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| C
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| SYS_CONSTRAINT_9dc2f9f2-615c-479e-b02f-fb3e2aa1bc45
: string
| SYS_CONSTRAINT_a4da0fca-1d27-463f-8327-85a0c06daa51
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:43:55.453-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_FILED
: string
| c d
: string
| Omni restored
: string
| A_APP
: string
| A_FILED
: string
| C
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| SYS_CONSTRAINT_0770f596-3e10-4496-a7a8-7fe1eb23a8c6
: string
| Z_FILED_KEY
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:43:34.329-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_HYBRID
: string
| ID
: string
| Omni restored
: string
| A_APP
: string
| A_HYBRID
: string
| Z_ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| SYS_CONSTRAINT_40ee5c0a-4eb8-46c1-b246-b615f92fb60e
: string
| SYS_CONSTRAINT_703f1504-7b69-40ea-ac38-1da9826d261a
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:43:54.287-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_LAKE
: string
| ID
: string
| Omni restored
: string
| A_APP
: string
| A_LAKE
: string
| ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| A_LAKE_KEY
: string
| SYS_CONSTRAINT_473d4268-b745-463c-91b5-9fae9e339ae0
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:43:39.747-08:00
: string
| Omni restored
: string
| A_APP
: string
| Z_SERVED
: string
| ID
: string
| Omni restored
: string
| A_APP
: string
| A_SERVED
: string
| ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| SYS_CONSTRAINT_321b53a1-dc2d-47cf-a7d6-0e6175ac000c
: string
| SYS_CONSTRAINT_564abff4-48ef-41e7-8e6f-7de00c028024
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:43:52.81-08:00
: string
| Omni restored
: string
| Z_BASE
: string
| Parent
: string
| ID
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| PARENT_ID
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| A_CHILD_FK
: string
| Parent_PK
: string
| NOT DEFERRABLE
: string
| false
: null
< row
: time 2026-12-31T07:43:53.917-08:00
: string
| Omni restored
: string
| Z_BASE
: string
| Parent
: string
| ID
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| A
: string
| 1
: string
| NO ACTION
: string
| NO ACTION
: string
| A_FAR
: string
| Parent_PK
: string
| NOT DEFERRABLE
: string
| true
: null
> query
| SELECT CONSTRAINT_SCHEMA, CONSTRAINT_TABLE, CONSTRAINT_NAME, CHECK_CLAUSE FROM "Omni restored".INFORMATION_SCHEMA.CHECK_CONSTRAINTS ORDER BY CONSTRAINT_SCHEMA, CONSTRAINT_TABLE, CONSTRAINT_NAME
< result
< column "CONSTRAINT_SCHEMA" "TEXT" "string"
< column "CONSTRAINT_TABLE" "TEXT" "string"
< column "CONSTRAINT_NAME" "TEXT" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: string
| A_APP
: string
| A_KEYS
: string
| A_CHECK
: string
| A > 0
< row
: string
| A_APP
: string
| A_KEYS
: string
| SYS_CONSTRAINT_bf72e4f1-c396-404f-bf62-54a56c79fdfe
: string
| B < 10
< row
: string
| A_APP
: string
| A_KEYS
: string
| SYS_CONSTRAINT_c791489a-a719-44ca-8b60-a46fd78631ef
: string
| B < 10
< row
: string
| A_APP
: string
| Z_LAKE
: string
| SYS_CONSTRAINT_3f288e70-31d5-4768-a816-4b2075c95e83
: string
| ID > 0
< row
: string
| A_APP
: string
| Z_LAKE
: string
| SYS_CONSTRAINT_b159faa4-07a1-4171-a1f6-daa7d2ca43f4
: string
| ID > 0
< row
: string
| A_APP
: string
| Z_LAKE
: string
| Z_SOME
: string
| S <> 'x, y)'
> query
| SELECT GET_DDL('TABLE', '"Omni restored"."A_APP"."A_KEYS"', TRUE)
< result
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_KEYS\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace TABLE "Omni restored".A_APP.A_KEYS (
| 	A NUMBER(38,0),
| 	B NUMBER(38,0) NOT NULL,
| 	C NUMBER(38,0),
| 	"d e" NUMBER(38,0),
| 	constraint A_NAMED unique (B, A) rely ,
| 	unique (A),
| 	unique (C, "d e"),
| 	check (B < 10),
| 	constraint A_CHECK check (A > 0),
| 	primary key (B) rely ,
| 	constraint A_FAR foreign key (A) references "Omni restored".Z_BASE."Parent"(ID) rely ,
| 	foreign key (C) references "Omni restored".A_APP.A_KEYS(B)
| );
> query
| SHOW INDEXES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "is_unique" "TEXT" "string"
< column "table" "TEXT" "string"
< column "columns" "TEXT" "string"
< column "included_columns" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "status" "TEXT" "string"
< column "status_info" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< row
: time 2026-12-31T07:43:34.329-08:00
: string
| SYS_INDEX_A_HYBRID_PRIMARY
: string
| Y
: string
| A_HYBRID
: string
| [ID]
: string
| []
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:43:34.329-08:00
: string
| SYS_INDEX_A_HYBRID_FOREIGN_KEY_Z_ID_Z_HYBRID_ID
: string
| N
: string
| A_HYBRID
: string
| [Z_ID]
: string
| []
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:43:27.661-08:00
: string
| SYS_INDEX_Z_HYBRID_UNIQUE_D
: string
| Y
: string
| Z_HYBRID
: string
| [D]
: string
| []
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:43:27.661-08:00
: string
| SYS_INDEX_Z_HYBRID_PRIMARY
: string
| Y
: string
| Z_HYBRID
: string
| [ID]
: string
| []
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:43:27.661-08:00
: string
| NOTE_IDX
: string
| N
: string
| Z_HYBRID
: string
| [NOTE]
: string
| []
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
< row
: time 2026-12-31T07:43:27.661-08:00
: string
| i 2
: string
| N
: string
| Z_HYBRID
: string
| [a, b, C]
: string
| [D]
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
| ACTIVE
: string
|
: string
| ROLE
> query
| SELECT TABLE_SCHEMA, TABLE_NAME, INDEX_NAME, NAME FROM "Omni restored".INFORMATION_SCHEMA.INDEX_COLUMNS WHERE NOT STARTSWITH(INDEX_NAME, 'SYS_INDEX_') ORDER BY TABLE_SCHEMA, TABLE_NAME, INDEX_NAME, KEY_SEQUENCE
< result
< column "TABLE_SCHEMA" "TEXT" "string"
< column "TABLE_NAME" "TEXT" "string"
< column "INDEX_NAME" "TEXT" "string"
< column "NAME" "TEXT" "string"
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| NOTE_IDX
: string
| NOTE
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| i 2
: string
| a, b
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| i 2
: string
| C
< row
: string
| A_APP
: string
| Z_HYBRID
: string
| i 2
: string
| D
> query
| SELECT SEQUENCE_SCHEMA, SEQUENCE_NAME, START_VALUE, "INCREMENT", ORDERED, COMMENT FROM "Omni restored".INFORMATION_SCHEMA.SEQUENCES ORDER BY SEQUENCE_SCHEMA, SEQUENCE_NAME
< result
< column "SEQUENCE_SCHEMA" "TEXT" "string"
< column "SEQUENCE_NAME" "TEXT" "string"
< column "START_VALUE" "TEXT" "string"
< column "INCREMENT" "TEXT" "string"
< column "ORDERED" "TEXT" "string"
< column "COMMENT" "TEXT" "string"
< row
: string
| Z_BASE
: string
| Z_IDS
: string
| 10
: string
| 5
: string
| YES
: string
| ids
< row
: string
| mixed Case
: string
| my seq
: string
| 1
: string
| 1
: string
| NO
: null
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
: time 2026-12-31T07:43:47.614-08:00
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
: time 2027-01-14T07:43:47.614-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:43:47.804-08:00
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
: time 2027-01-14T07:43:47.804-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:43:47.985-08:00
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
: time 2027-01-14T07:43:47.985-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:43:48.426-08:00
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
: time 2027-01-14T07:43:48.426-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:43:48.653-08:00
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
: time 2027-01-14T07:43:48.653-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:43:48.826-08:00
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
: time 2027-01-14T07:43:15.649-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:43:49.15-08:00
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
: time 2027-01-14T07:43:49.15-08:00
: string
| N/A
: string
| ROLE
< row
: time 2026-12-31T07:43:49.373-08:00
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
: time 2027-01-14T07:43:49.373-08:00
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
: time 2026-12-31T07:43:51.785-08:00
: string
| A_JOIN
: string
| 01c970ef-d3bc-d449-0000-000000002a43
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
| [
|   "\"Omni restored\".A_APP.A_LEAF",
|   "\"Omni restored\".A_APP.Z_ROOT"
| ]
: string
| suspended
: string
| SELECT 1
: string
| SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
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
| {"Predecessors":["\"Omni restored\".A_APP.Z_ROOT","\"Omni restored\".A_APP.A_LEAF"]}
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
: time 2026-12-31T07:43:51.963-08:00
: string
| A_LAST
: string
| 01c970ef-4b10-1f5f-0000-000000002a44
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
: time 2026-12-31T07:43:51.616-08:00
: string
| A_LEAF
: string
| 01c970ef-1d81-85fd-0000-000000002a42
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
: time 2026-12-31T07:43:51.471-08:00
: string
| Z_ROOT
: string
| 01c970ef-fae8-ff72-0000-000000002a41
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
< row
: time 2026-12-31T07:43:52.262-08:00
: string
| a leaf
: string
| 01c970ef-7212-0404-0000-0000000029cb
: string
| Omni restored
: string
| mixed Case
: string
| OMNI_ROLE
: string
|
: string
| OMNI_WH
: null
: string
| [
|   "\"Omni restored\".\"mixed Case\".\"a task\""
| ]
: string
| suspended
: string
| SELECT 'a;b'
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
| {"Predecessors":["\"Omni restored\".\"mixed Case\".\"a task\""]}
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
: time 2026-12-31T07:43:52.129-08:00
: string
| a task
: string
| 01c970ef-c49c-b4ab-0000-000000002a45
: string
| Omni restored
: string
| mixed Case
: string
| OMNI_ROLE
: string
| it's \\ "quoted"
: string
| OMNI_WH
: string
| USING CRON 0 0 * * * UTC
: string
| []
: string
| suspended
: string
| SELECT 1
: null
: string
| true
: string
| null
: null
: null
: string
| ROLE
: string
| {"a":1}
: string
| {"Predecessors":[]}
: null
: string
| null
: null
: null
: null
: string
| ALLOW_CHILD_OVERLAP
: string
| OMNI_RECORD
> query
| SHOW USER FUNCTIONS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "is_builtin" "TEXT" "string"
< column "is_aggregate" "TEXT" "string"
< column "is_ansi" "TEXT" "string"
< column "min_num_arguments" "FIXED" "int64" precision 9 scale 0
< column "max_num_arguments" "FIXED" "int64" precision 9 scale 0
< column "arguments" "TEXT" "string"
< column "description" "TEXT" "string"
< column "catalog_name" "TEXT" "string"
< column "is_table_function" "TEXT" "string"
< column "valid_for_clustering" "TEXT" "string"
< column "is_secure" "TEXT" "string"
< column "secrets" "TEXT" "string"
< column "external_access_integrations" "TEXT" "string"
< column "is_external_function" "TEXT" "string"
< column "language" "TEXT" "string"
< column "is_memoizable" "TEXT" "string"
< column "is_data_metric" "TEXT" "string"
< column "is_ai_function" "TEXT" "string"
< row
: time 2026-12-31T07:43:17.972-08:00
: string
| A_CHAIN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_CHAIN(BOOLEAN) RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:18.433-08:00
: string
| A_CHAIN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_CHAIN(NUMBER) RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:18.154-08:00
: string
| A_CHAIN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 2
: string
| 2
: string
| A_CHAIN(NUMBER, BOOLEAN) RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:17.848-08:00
: string
| A_CHAIN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_CHAIN(VARCHAR) RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:18.966-08:00
: string
| A_OVERLOAD
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_OVERLOAD(BOOLEAN) RETURN VARCHAR
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:18.837-08:00
: string
| A_OVERLOAD
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_OVERLOAD(NUMBER) RETURN VARCHAR
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:20.094-08:00
: string
| A_ROWS
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 0
: string
| 0
: string
| A_ROWS() RETURN TABLE (ID NUMBER)
: string
| user-defined function
: string
| "Omni restored"
: string
| Y
: string
| N
: string
| Y
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:20.825-08:00
: string
| A_SHARED
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 0
: string
| 0
: string
| A_SHARED() RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:21.842-08:00
: string
| A_SUM
: string
| A_APP
: string
| N
: string
| Y
: string
| N
: string
| 1
: string
| 1
: string
| A_SUM(NUMBER) RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| PYTHON
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:22.112-08:00
: string
| A_TWICE
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_TWICE(NUMBER) RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:22.315-08:00
: string
| A_TWICE
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 2
: string
| 2
: string
| A_TWICE(VARCHAR, DEFAULT VARCHAR) RETURN VARCHAR
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| JAVASCRIPT
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:22.698-08:00
: string
| Z_ALLOWED
: string
| Z_BASE
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| Z_ALLOWED(VARCHAR) RETURN BOOLEAN
: string
| reads a table
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:20.636-08:00
: string
| Z_COUNT
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 0
: string
| 0
: string
| Z_COUNT() RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:21.972-08:00
: string
| Z_ONCE
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| Z_ONCE(NUMBER) RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
< row
: time 2026-12-31T07:43:22.852-08:00
: string
| f (n
: string
| "mixed Case"
: string
| N
: string
| N
: string
| N
: string
| 2
: string
| 2
: string
| f (n("Omni restored"."mixed Case"."my type", DEFAULT DATE) RETURN NUMBER
: string
| user-defined function
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
: string
| N
: string
| SQL
: string
| N
: string
| N
: string
| N
> query
| SHOW USER PROCEDURES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "is_builtin" "TEXT" "string"
< column "is_aggregate" "TEXT" "string"
< column "is_ansi" "TEXT" "string"
< column "min_num_arguments" "FIXED" "int64" precision 9 scale 0
< column "max_num_arguments" "FIXED" "int64" precision 9 scale 0
< column "arguments" "TEXT" "string"
< column "description" "TEXT" "string"
< column "catalog_name" "TEXT" "string"
< column "is_table_function" "TEXT" "string"
< column "valid_for_clustering" "TEXT" "string"
< column "is_secure" "TEXT" "string"
< column "secrets" "TEXT" "string"
< column "external_access_integrations" "TEXT" "string"
< row
: time 2026-12-31T07:43:22.98-08:00
: string
| A_CLEAN
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 1
: string
| 1
: string
| A_CLEAN(NUMBER) RETURN VARCHAR
: string
| user-defined procedure
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
< row
: time 2026-12-31T07:43:23.1-08:00
: string
| A_OUT
: string
| A_APP
: string
| N
: string
| N
: string
| N
: string
| 2
: string
| 2
: string
| A_OUT(NUMBER, OUT VARCHAR) RETURN VARCHAR
: string
| user-defined procedure
: string
| "Omni restored"
: string
| N
: string
| N
: string
| N
: string
|
: string
|
> query
| SHOW TAGS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "allowed_values" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "propagate" "TEXT" "string"
< column "on_conflict" "TEXT" "string"
< column "multi_value" "TEXT" "string"
< row
: time 2026-12-31T07:43:13.755-08:00
: string
| Z_TAG
: string
| Omni restored
: string
| Z_BASE
: string
| OMNI_ROLE
: string
| a tag
: string
| ["a","b"]
: string
| ROLE
: null
: null
: null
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
: time 2026-12-31T07:43:13.412-08:00
: string
| Omni restored
: string
| Z_BASE
: string
| OMNI_ROLE
: null
< row
: string
| my type
: string
| VARCHAR(5)
: time 2026-12-31T07:43:13.598-08:00
: string
| Omni restored
: string
| mixed Case
: string
| OMNI_ROLE
: string
| quoted
> query
| SHOW FILE FORMATS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "type" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "format_options" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< row
: time 2026-12-31T07:43:13.935-08:00
: string
| A_JSON
: string
| Omni restored
: string
| A_APP
: string
| JSON
: string
| OMNI_ROLE
: string
|
: string
| {"TYPE":"JSON","FILE_EXTENSION":null,"DATE_FORMAT":"AUTO","TIME_FORMAT":"AUTO","TIMESTAMP_FORMAT":"AUTO","BINARY_FORMAT":"HEX","TRIM_SPACE":false,"NULL_IF":["a\\b","c"],"COMPRESSION":"AUTO","ENABLE_OCTAL":false,"ALLOW_DUPLICATE":false,"STRIP_OUTER_ARRAY":true,"STRIP_NULL_VALUES":false,"IGNORE_UTF8_ERRORS":false,"REPLACE_INVALID_CHARACTERS":false,"SKIP_BYTE_ORDER_MARK":true,"MULTI_LINE":true}
: string
| ROLE
< row
: time 2026-12-31T07:43:14.105-08:00
: string
| A_PARQUET
: string
| Omni restored
: string
| A_APP
: string
| PARQUET
: string
| OMNI_ROLE
: string
|
: string
| {"TYPE":"PARQUET","TRIM_SPACE":false,"NULL_IF":[],"COMPRESSION":"AUTO","BINARY_AS_TEXT":true,"REPLACE_INVALID_CHARACTERS":false,"USE_LOGICAL_TYPE":false,"USE_VECTORIZED_SCANNER":false}
: string
| ROLE
< row
: time 2026-12-31T07:43:14.242-08:00
: string
| A_XML
: string
| Omni restored
: string
| A_APP
: string
| XML
: string
| OMNI_ROLE
: string
|
: string
| {"TYPE":"XML","COMPRESSION":"AUTO","IGNORE_UTF8_ERRORS":false,"PRESERVE_SPACE":false,"STRIP_OUTER_ELEMENT":false,"DISABLE_SNOWFLAKE_DATA":false,"DISABLE_AUTO_CONVERT":false,"REPLACE_INVALID_CHARACTERS":false,"SKIP_BYTE_ORDER_MARK":true}
: string
| ROLE
< row
: time 2026-12-31T07:43:14.375-08:00
: string
| Z_CSV
: string
| Omni restored
: string
| Z_BASE
: string
| CSV
: string
| OMNI_ROLE
: string
| pipes
: string
| {"TYPE":"CSV","RECORD_DELIMITER":"\n","FIELD_DELIMITER":"|","FILE_EXTENSION":null,"SKIP_HEADER":1,"PARSE_HEADER":false,"DATE_FORMAT":"AUTO","TIME_FORMAT":"AUTO","TIMESTAMP_FORMAT":"AUTO","BINARY_FORMAT":"HEX","ESCAPE":"NONE","ESCAPE_UNENCLOSED_FIELD":"\\","TRIM_SPACE":false,"FIELD_OPTIONALLY_ENCLOSED_BY":"NONE","NULL_IF":["\\N"],"COMPRESSION":"AUTO","ERROR_ON_COLUMN_COUNT_MISMATCH":true,"VALIDATE_UTF8":true,"SKIP_BLANK_LINES":false,"REPLACE_INVALID_CHARACTERS":false,"EMPTY_FIELD_AS_NULL":true,"SKIP_BYTE_ORDER_MARK":true,"ENCODING":"UTF8","MULTI_LINE":true}
: string
| ROLE
> query
| SHOW STAGES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "url" "TEXT" "string"
< column "has_credentials" "TEXT" "string"
< column "has_encryption_key" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "region" "TEXT" "string"
< column "type" "TEXT" "string"
< column "cloud" "TEXT" "string"
< column "notification_channel" "TEXT" "string"
< column "storage_integration" "TEXT" "string"
< column "endpoint" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "directory_enabled" "TEXT" "string"
< row
: time 2026-12-31T07:43:14.567-08:00
: string
| A_EMPTY
: string
| Omni restored
: string
| A_APP
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:43:14.776-08:00
: string
| A_JSON_FILES
: string
| Omni restored
: string
| A_APP
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:43:14.947-08:00
: string
| A_LISTS
: string
| Omni restored
: string
| A_APP
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:43:15.151-08:00
: string
| A_NAMED
: string
| Omni restored
: string
| A_APP
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:43:15.313-08:00
: string
| Z_BUCKET
: string
| Omni restored
: string
| PUBLIC
: string
| s3://snowflake-docs/
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
| a public bucket
: string
| us-east-1
: string
| EXTERNAL
: string
| AWS
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:43:15.494-08:00
: string
| Z_FILES
: string
| Omni restored
: string
| PUBLIC
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| Y
< row
: time 2026-12-31T07:43:15.976-08:00
: string
| Z_STAGE
: string
| Omni restored
: string
| PUBLIC
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
| files
: null
: string
| INTERNAL
: null
: null
: null
: null
: string
| ROLE
: string
| N
< row
: time 2026-12-31T07:43:16.133-08:00
: string
| A_OPTIONS
: string
| Omni restored
: string
| Z_BASE
: string
|
: string
| N
: string
| N
: string
| OMNI_ROLE
: string
|
: null
: string
| INTERNAL NO CSE
: null
: null
: null
: null
: string
| ROLE
: string
| Y
> query
| DESCRIBE STAGE "Omni restored"."A_APP"."A_EMPTY"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| []
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE AS RESOURCE STAGE "Omni restored"."A_APP"."A_EMPTY"
< result
< column "As Resource" "TEXT" "string"
< row
: string
| {"name":"A_EMPTY","kind":"PERMANENT","url":"","endpoint":null,"storage_integration":null,"comment":null,"credentials":null,"encryption":null,"directory_table":{"enable":false,"refresh_on_create":true,"auto_refresh":false,"notification_integration":null,"aws_sns_topic":null},"file_format":{"type":"CSV","compression":"AUTO","record_delimiter":"\n","field_delimiter":",","file_extension":null,"parse_header":false,"skip_header":0,"skip_blank_lines":false,"date_format":"AUTO","time_format":"AUTO","timestamp_format":"AUTO","binary_format":"HEX","escape":"NONE","escape_unenclosed_field":"\\","trim_space":false,"field_optionally_enclosed_by":"NONE","null_if":[""],"error_on_column_count_mismatch":true,"replace_invalid_characters":false,"empty_field_as_null":true,"skip_byte_order_mark":true,"encoding":"UTF8","multi_line":true},"copy_options":{"on_error":"ABORT_STATEMENT","size_limit":null,"purge":false,"return_failed_only":false,"enforce_length":true,"truncatecolumns":false,"force":false},"created_on":"2026-12-31T15:43:14.567+00:00","has_credentials":false,"has_encryption_key":false,"owner":"OMNI_ROLE","owner_role_type":"ROLE","region":null,"cloud":null}
> query
| DESCRIBE STAGE "Omni restored"."A_APP"."A_JSON_FILES"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| JSON
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| []
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ENABLE_OCTAL
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| ALLOW_DUPLICATE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| STRIP_OUTER_ARRAY
: string
| Boolean
: string
| true
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| STRIP_NULL_VALUES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| IGNORE_UTF8_ERRORS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
| 100
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE AS RESOURCE STAGE "Omni restored"."A_APP"."A_JSON_FILES"
< result
< column "As Resource" "TEXT" "string"
< row
: string
| {"name":"A_JSON_FILES","kind":"PERMANENT","url":"","endpoint":null,"storage_integration":null,"comment":null,"credentials":null,"encryption":null,"directory_table":{"enable":false,"refresh_on_create":true,"auto_refresh":false,"notification_integration":null,"aws_sns_topic":null},"file_format":{"type":"JSON","compression":"AUTO","date_format":"AUTO","time_format":"AUTO","timestamp_format":"AUTO","binary_format":"HEX","trim_space":false,"null_if":[],"file_extension":null,"enable_octal":false,"allow_duplicate":false,"strip_outer_array":true,"strip_null_values":false,"replace_invalid_characters":false,"ignore_utf8_errors":false,"skip_byte_order_mark":true,"multi_line":true},"copy_options":{"on_error":"ABORT_STATEMENT","size_limit":100,"purge":false,"return_failed_only":false,"enforce_length":true,"truncatecolumns":false,"force":false},"created_on":"2026-12-31T15:43:14.776+00:00","has_credentials":false,"has_encryption_key":false,"owner":"OMNI_ROLE","owner_role_type":"ROLE","region":null,"cloud":null}
> query
| DESCRIBE STAGE "Omni restored"."A_APP"."A_LISTS"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [a, b, c], \\N]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE AS RESOURCE STAGE "Omni restored"."A_APP"."A_LISTS"
< result
< column "As Resource" "TEXT" "string"
< row
: string
| {"name":"A_LISTS","kind":"PERMANENT","url":"","endpoint":null,"storage_integration":null,"comment":null,"credentials":null,"encryption":null,"directory_table":{"enable":false,"refresh_on_create":true,"auto_refresh":false,"notification_integration":null,"aws_sns_topic":null},"file_format":{"type":"CSV","compression":"AUTO","record_delimiter":"\n","field_delimiter":",","file_extension":null,"parse_header":false,"skip_header":0,"skip_blank_lines":false,"date_format":"AUTO","time_format":"AUTO","timestamp_format":"AUTO","binary_format":"HEX","escape":"NONE","escape_unenclosed_field":"\\","trim_space":false,"field_optionally_enclosed_by":"NONE","null_if":["a, b","c]","\\N"],"error_on_column_count_mismatch":true,"replace_invalid_characters":false,"empty_field_as_null":true,"skip_byte_order_mark":true,"encoding":"UTF8","multi_line":true},"copy_options":{"on_error":"ABORT_STATEMENT","size_limit":null,"purge":false,"return_failed_only":false,"enforce_length":true,"truncatecolumns":false,"force":false},"created_on":"2026-12-31T15:43:14.947+00:00","has_credentials":false,"has_encryption_key":false,"owner":"OMNI_ROLE","owner_role_type":"ROLE","region":null,"cloud":null}
> query
| DESCRIBE STAGE "Omni restored"."A_APP"."A_NAMED"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| FORMAT_NAME
: string
| String
: string
| Z_BASE.Z_CSV
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE STAGE "Omni restored"."PUBLIC"."Z_BUCKET"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [\\N]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
| ["s3://snowflake-docs/"]
: string
|
< row
: string
| STAGE_CREDENTIALS
: string
| AWS_KEY_ID
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
< row
: string
| PRIVATELINK
: string
| USE_PRIVATELINK_ENDPOINT
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE STAGE "Omni restored"."PUBLIC"."Z_FILES"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [\\N]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| LAST_REFRESHED_ON
: string
| Timestamp
: string
| 2026-12-31 07:43:15.000 -0800
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| true
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE STAGE "Omni restored"."PUBLIC"."Z_STAGE"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| ,
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 0
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [\\N]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| ABORT_STATEMENT
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE STAGE "Omni restored"."Z_BASE"."A_OPTIONS"
< result
< column "parent_property" "TEXT" "string"
< column "property" "TEXT" "string"
< column "property_type" "TEXT" "string"
< column "property_value" "TEXT" "string"
< column "property_default" "TEXT" "string"
< row
: string
| STAGE_FILE_FORMAT
: string
| TYPE
: string
| String
: string
| CSV
: string
| CSV
< row
: string
| STAGE_FILE_FORMAT
: string
| RECORD_DELIMITER
: string
| String
: string
| \n
: string
| \n
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_DELIMITER
: string
| String
: string
| \t
: string
| ,
< row
: string
| STAGE_FILE_FORMAT
: string
| FILE_EXTENSION
: string
| String
: string
|
: string
|
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_HEADER
: string
| Integer
: string
| 2
: string
| 0
< row
: string
| STAGE_FILE_FORMAT
: string
| PARSE_HEADER
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| DATE_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIME_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| TIMESTAMP_FORMAT
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| BINARY_FORMAT
: string
| String
: string
| HEX
: string
| HEX
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| ESCAPE_UNENCLOSED_FIELD
: string
| String
: string
| \\
: string
| \\
< row
: string
| STAGE_FILE_FORMAT
: string
| TRIM_SPACE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| FIELD_OPTIONALLY_ENCLOSED_BY
: string
| String
: string
| NONE
: string
| NONE
< row
: string
| STAGE_FILE_FORMAT
: string
| NULL_IF
: string
| List
: string
| [, x'y]
: string
| [\\N]
< row
: string
| STAGE_FILE_FORMAT
: string
| COMPRESSION
: string
| String
: string
| AUTO
: string
| AUTO
< row
: string
| STAGE_FILE_FORMAT
: string
| ERROR_ON_COLUMN_COUNT_MISMATCH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| VALIDATE_UTF8
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BLANK_LINES
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| REPLACE_INVALID_CHARACTERS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_FILE_FORMAT
: string
| EMPTY_FIELD_AS_NULL
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| SKIP_BYTE_ORDER_MARK
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_FILE_FORMAT
: string
| ENCODING
: string
| String
: string
| UTF8
: string
| UTF8
< row
: string
| STAGE_FILE_FORMAT
: string
| MULTI_LINE
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| ON_ERROR
: string
| String
: string
| CONTINUE
: string
| ABORT_STATEMENT
< row
: string
| STAGE_COPY_OPTIONS
: string
| SIZE_LIMIT
: string
| Long
: string
|
: string
|
< row
: string
| STAGE_COPY_OPTIONS
: string
| PURGE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| RETURN_FAILED_ONLY
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| ENFORCE_LENGTH
: string
| Boolean
: string
| true
: string
| true
< row
: string
| STAGE_COPY_OPTIONS
: string
| TRUNCATECOLUMNS
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_COPY_OPTIONS
: string
| FORCE
: string
| Boolean
: string
| false
: string
| false
< row
: string
| STAGE_LOCATION
: string
| URL
: string
| String
: string
|
: string
|
< row
: string
| DIRECTORY
: string
| LAST_REFRESHED_ON
: string
| Timestamp
: string
| 2026-12-31 07:43:16.000 -0800
: string
|
< row
: string
| DIRECTORY
: string
| ENABLE
: string
| Boolean
: string
| true
: string
| false
< row
: string
| DIRECTORY
: string
| AUTO_REFRESH
: string
| Boolean
: string
| false
: string
| false
> query
| DESCRIBE AS RESOURCE STAGE "Omni restored"."Z_BASE"."A_OPTIONS"
< result
< column "As Resource" "TEXT" "string"
< row
: string
| {"name":"A_OPTIONS","kind":"PERMANENT","url":"","endpoint":null,"storage_integration":null,"comment":null,"credentials":null,"encryption":null,"directory_table":{"enable":true,"refresh_on_create":true,"auto_refresh":false,"notification_integration":null,"aws_sns_topic":null},"file_format":{"type":"CSV","compression":"AUTO","record_delimiter":"\n","field_delimiter":"\t","file_extension":null,"parse_header":false,"skip_header":2,"skip_blank_lines":false,"date_format":"AUTO","time_format":"AUTO","timestamp_format":"AUTO","binary_format":"HEX","escape":"NONE","escape_unenclosed_field":"\\","trim_space":false,"field_optionally_enclosed_by":"NONE","null_if":["","x'y"],"error_on_column_count_mismatch":true,"replace_invalid_characters":false,"empty_field_as_null":true,"skip_byte_order_mark":true,"encoding":"UTF8","multi_line":true},"copy_options":{"on_error":"CONTINUE","size_limit":null,"purge":false,"return_failed_only":false,"enforce_length":true,"truncatecolumns":false,"force":false},"created_on":"2026-12-31T15:43:16.133+00:00","has_credentials":false,"has_encryption_key":false,"owner":"OMNI_ROLE","owner_role_type":"ROLE","region":null,"cloud":null}
> query
| SHOW PIPES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "definition" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "notification_channel" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "integration" "TEXT" "string"
< column "pattern" "TEXT" "string"
< column "error_integration" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "invalid_reason" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "is_snowflake_managed" "TEXT" "string"
< row
: time 2026-12-31T07:43:50.75-08:00
: string
| A_COMMENTED
: string
| Omni restored
: string
| A_APP
: string
| COPY INTO A_APP.A_TRANSIENT FROM @PUBLIC.Z_STAGE PATTERN = '.*x'
: string
| OMNI_ROLE
: null
: string
| patterned
: null
: string
| .*x
: null
: string
| ROLE
: null
: string
| STAGE
: string
| false
< row
: time 2026-12-31T07:43:51.166-08:00
: string
| A_PIPE
: string
| Omni restored
: string
| A_APP
: string
| COPY INTO Z_BASE.Z_MAPPING FROM @PUBLIC.Z_STAGE/in FILE_FORMAT = (FORMAT_NAME = 'Z_BASE.Z_CSV')
: string
| OMNI_ROLE
: null
: string
|
: null
: null
: null
: string
| ROLE
: null
: string
| STAGE
: string
| false
< row
: time 2026-12-31T07:43:35.915-08:00
: string
| A_INTERACTIVE-STREAMING
: string
| Omni restored
: string
| A_APP
: string
| COPY INTO A_INTERACTIVE FROM TABLE(DATA_SOURCE(TYPE =>'STREAMING')) MATCH_BY_COLUMN_NAME=CASE_INSENSITIVE
: null
: null
: string
| Default pipe for Snowpipe Streaming High Performance ingestion to a table. Created and managed by Snowflake.
: null
: null
: null
: null
: null
: string
| STREAMING
: string
| true
< row
: time 2026-12-31T07:43:39.514-08:00
: string
| Z_SERVED-STREAMING
: string
| Omni restored
: string
| A_APP
: string
| COPY INTO Z_SERVED FROM TABLE(DATA_SOURCE(TYPE =>'STREAMING')) MATCH_BY_COLUMN_NAME=CASE_INSENSITIVE
: null
: null
: string
| Default pipe for Snowpipe Streaming High Performance ingestion to a table. Created and managed by Snowflake.
: null
: null
: null
: null
: null
: string
| STREAMING
: string
| true
< row
: time 2026-12-31T07:43:39.844-08:00
: string
| A_SERVED-STREAMING
: string
| Omni restored
: string
| A_APP
: string
| COPY INTO A_SERVED FROM TABLE(DATA_SOURCE(TYPE =>'STREAMING')) MATCH_BY_COLUMN_NAME=CASE_INSENSITIVE
: null
: null
: string
| Default pipe for Snowpipe Streaming High Performance ingestion to a table. Created and managed by Snowflake.
: null
: null
: null
: null
: null
: string
| STREAMING
: string
| true
> query
| SHOW ALERTS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "warehouse" "TEXT" "string"
< column "schedule" "TEXT" "string"
< column "state" "TEXT" "string"
< column "condition" "TEXT" "string"
< column "action" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "runbook" "TEXT" "string"
< column "config" "TEXT" "string"
< column "was_auto_suspended" "TEXT" "string"
< row
: time 2026-12-31T07:43:50.488-08:00
: string
| A_ALERT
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
| suspended
: string
| SELECT 1 FROM A_APP.A_VIEW
: string
| CALL A_APP.A_CLEAN(2)
: string
| ROLE
: null
: null
: null
> query
| SHOW PACKAGES POLICIES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:43:17.465-08:00
: string
| Z_PACKAGES
: string
| Omni restored
: string
| Z_BASE
: string
| PACKAGES_POLICY
: string
| OMNI_ROLE
: string
| few
: string
| ROLE
: string
|
> query
| DESCRIBE PACKAGES POLICY "Omni restored"."Z_BASE"."Z_PACKAGES"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "language" "TEXT" "string"
< column "allowlist" "TEXT" "string"
< column "blocklist" "TEXT" "string"
< column "additional_creation_blocklist" "TEXT" "string"
< column "comment" "TEXT" "string"
< row
: time 2026-12-31T07:43:17.465-08:00
: string
| Z_PACKAGES
: string
| PYTHON
: string
| ['numpy','pandas==1.2.*']
: string
| ['x']
: null
: string
| few
> query
| SHOW BACKUP POLICIES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "schedule" "TEXT" "string"
< column "expire_after_days" "FIXED" "string" precision 38 scale 0
< column "has_retention_lock" "TEXT" "string"
< row
: time 2026-12-31T07:43:17.013-08:00
: string
| Z_BACKUP
: string
| Omni restored
: string
| Z_BASE
: string
| OMNI_ROLE
: string
| ROLE
: string
| weekly
: string
| 1440 MINUTE
: string
| 7
: string
| false
> query
| SHOW CONTACTS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "email_distribution_list" "TEXT" "string"
< column "url" "TEXT" "string"
< column "entries_in_users" "FIXED" "int64" precision 9 scale 0
< column "users" "TEXT" "string"
< column "email_list" "TEXT" "string"
< row
: time 2026-12-31T07:43:50.891-08:00
: string
| A_MAILED
: string
| Omni restored
: string
| A_APP
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
| a@example.com
: null
: string
| 0
: null
: string
| []
< row
: time 2026-12-31T07:43:51.3-08:00
: string
| Z_CONTACT
: string
| Omni restored
: string
| Z_BASE
: string
| OMNI_ROLE
: string
| a contact
: string
| ROLE
: null
: null
: string
| 0
: null
: string
| []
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
: time 2026-12-31T07:43:46.812-08:00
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
: time 2026-12-31T07:43:46.958-08:00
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
: time 2026-12-31T07:43:49.537-08:00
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
| SHOW STREAMLITS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "title" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "query_warehouse" "TEXT" "string"
< column "url_id" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "idle_auto_shutdown_time_seconds" "FIXED" "string" precision 38 scale 0
< column "scheduled_tasks" "TEXT" "string"
< column "artifact_repositories" "TEXT" "string"
> query
| SHOW NOTEBOOKS IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "query_warehouse" "TEXT" "string"
< column "url_id" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "code_warehouse" "TEXT" "string"
> query
| SHOW DBT PROJECTS IN DATABASE "Omni restored"
< result
< column "external_access_integrations" "TEXT" "string"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "updated_on" "TIMESTAMP_LTZ" "time.Time"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "dbt_version" "TEXT" "string"
< column "default_version" "TEXT" "string"
< column "default_version_name" "TEXT" "string"
< column "default_version_alias" "TEXT" "string"
< column "default_version_location_uri" "TEXT" "string"
< column "default_version_source_location_uri" "TEXT" "string"
< column "dbt_snowflake_version" "TEXT" "string"
< column "default_target" "TEXT" "string"
< column "default_environment" "TEXT" "string"
< column "default_writeback" "TEXT" "string"
< column "auto_compile" "TEXT" "string"
< column "last_deployed_from" "OBJECT" "string"
> query
| SHOW MASKING POLICIES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
> query
| SHOW ROW ACCESS POLICIES IN DATABASE "Omni restored"
< error
| 000002 (0A000) "Unsupported feature 'ROW ACCESS POLICY'."
> query
| SHOW AGGREGATION POLICIES IN DATABASE "Omni restored"
< error
| 000002 (0A000) "Unsupported feature 'TOK_AGGREGATION_POLICIES'."
> query
| SHOW PROJECTION POLICIES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
> query
| SHOW JOIN POLICIES IN DATABASE "Omni restored"
< error
| 001003 (42000) "SQL compilation error:\nsyntax error line 1 at position 5 unexpected 'JOIN'."
> query
| SHOW PRIVACY POLICIES IN DATABASE "Omni restored"
< error
| 001003 (42000) "SQL compilation error:\nsyntax error line 1 at position 5 unexpected 'PRIVACY'."
> query
| SHOW STORAGE LIFECYCLE POLICIES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:43:17.337-08:00
: string
| Z_LIFECYCLE
: string
| Omni restored
: string
| Z_BASE
: string
| STORAGE_LIFECYCLE_POLICY
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
| {"ARCHIVE_FOR_DAYS":null,"ARCHIVE_TIER":"NULL"}
> query
| SHOW PASSWORD POLICIES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:43:17.601-08:00
: string
| Z_PASSWORD
: string
| Omni restored
: string
| Z_BASE
: string
| PASSWORD_POLICY
: string
| OMNI_ROLE
: string
| long
: string
| ROLE
: string
|
> query
| SHOW SESSION POLICIES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:43:17.722-08:00
: string
| Z_SESSION
: string
| Omni restored
: string
| Z_BASE
: string
| SESSION_POLICY
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
|
> query
| SHOW AUTHENTICATION POLICIES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:43:16.884-08:00
: string
| Z_AUTHENTICATION
: string
| Omni restored
: string
| Z_BASE
: string
| AUTHENTICATION_POLICY
: string
| OMNI_ROLE
: string
| any
: string
| ROLE
: string
|
> query
| SHOW FEATURE POLICIES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:43:17.171-08:00
: string
| Z_FEATURE
: string
| Omni restored
: string
| Z_BASE
: string
| FEATURE_POLICY
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
|
> query
| SELECT GET_DDL('TABLE', '"Omni restored"."A_APP"."A_BARE"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_CLUSTERED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_DYNAMIC"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_DYNAMIC_ICEBERG"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_EXTERNAL"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_FILED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_FROZEN"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_GROUPED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_ICEBERG"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_INTERACTIVE"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_LAKE"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_PARTITIONED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_REFRESHED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_SERVED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_TYPED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_TYPED_LAKE"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_TYPED_SERVED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_UNSCHEDULED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."A_USER_PARTITIONED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."Z_FILED"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."Z_LAKE"', TRUE), GET_DDL('TABLE', '"Omni restored"."A_APP"."Z_SERVED"', TRUE), GET_DDL('TASK', '"Omni restored"."A_APP"."A_JOIN"', TRUE), GET_DDL('TASK', '"Omni restored"."A_APP"."A_LAST"', TRUE), GET_DDL('TASK', '"Omni restored"."A_APP"."A_LEAF"', TRUE), GET_DDL('TASK', '"Omni restored"."A_APP"."Z_ROOT"', TRUE), GET_DDL('TASK', '"Omni restored"."mixed Case"."a leaf"', TRUE), GET_DDL('TASK', '"Omni restored"."mixed Case"."a task"', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_CHAIN"(BOOLEAN)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_CHAIN"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_CHAIN"(NUMBER, BOOLEAN)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_CHAIN"(VARCHAR)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_OVERLOAD"(BOOLEAN)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_OVERLOAD"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_ROWS"()', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_SHARED"()', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_SUM"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_TWICE"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."A_TWICE"(VARCHAR, VARCHAR)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."Z_BASE"."Z_ALLOWED"(VARCHAR)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."Z_COUNT"()', TRUE), GET_DDL('FUNCTION', '"Omni restored"."A_APP"."Z_ONCE"(NUMBER)', TRUE), GET_DDL('FUNCTION', '"Omni restored"."mixed Case"."f (n"("Omni restored"."mixed Case"."my type", DATE)', TRUE), GET_DDL('PROCEDURE', '"Omni restored"."A_APP"."A_CLEAN"(NUMBER)', TRUE), GET_DDL('PROCEDURE', '"Omni restored"."A_APP"."A_OUT"(NUMBER, VARCHAR)', TRUE), GET_DDL('SEMANTIC_VIEW', '"Omni restored"."A_APP"."A_SEMANTIC"', TRUE), GET_DDL('CORTEX_AGENT', '"Omni restored"."A_APP"."A_AGENT"', TRUE), GET_DDL('POLICY', '"Omni restored"."Z_BASE"."Z_LIFECYCLE"', TRUE), GET_DDL('POLICY', '"Omni restored"."Z_BASE"."Z_PASSWORD"', TRUE), GET_DDL('POLICY', '"Omni restored"."Z_BASE"."Z_SESSION"', TRUE)
< result
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_BARE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_CLUSTERED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_DYNAMIC\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_DYNAMIC_ICEBERG\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_EXTERNAL\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_FILED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_FROZEN\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_GROUPED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_ICEBERG\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_INTERACTIVE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_LAKE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_PARTITIONED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_REFRESHED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_SERVED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_TYPED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_TYPED_LAKE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_TYPED_SERVED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_UNSCHEDULED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"A_USER_PARTITIONED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"Z_FILED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"Z_LAKE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TABLE', '\"OMNI RESTORED\".\"A_APP\".\"Z_SERVED\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI RESTORED\".\"A_APP\".\"A_JOIN\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI RESTORED\".\"A_APP\".\"A_LAST\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI RESTORED\".\"A_APP\".\"A_LEAF\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI RESTORED\".\"A_APP\".\"Z_ROOT\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI RESTORED\".\"MIXED CASE\".\"A LEAF\"', TRUE)" "TEXT" "string"
< column "GET_DDL('TASK', '\"OMNI RESTORED\".\"MIXED CASE\".\"A TASK\"', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_CHAIN\"(BOOLEAN)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_CHAIN\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_CHAIN\"(NUMBER, BOOLEAN)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_CHAIN\"(VARCHAR)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_OVERLOAD\"(BOOLEAN)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_OVERLOAD\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_ROWS\"()', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_SHARED\"()', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_SUM\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_TWICE\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"A_TWICE\"(VARCHAR, VARCHAR)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"Z_BASE\".\"Z_ALLOWED\"(VARCHAR)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"Z_COUNT\"()', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"A_APP\".\"Z_ONCE\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('FUNCTION', '\"OMNI RESTORED\".\"MIXED CASE\".\"F (N\"(\"OMNI RESTORED\".\"MIXED CASE\".\"MY TYPE\", DATE)', TRUE)" "TEXT" "string"
< column "GET_DDL('PROCEDURE', '\"OMNI RESTORED\".\"A_APP\".\"A_CLEAN\"(NUMBER)', TRUE)" "TEXT" "string"
< column "GET_DDL('PROCEDURE', '\"OMNI RESTORED\".\"A_APP\".\"A_OUT\"(NUMBER, VARCHAR)', TRUE)" "TEXT" "string"
< column "GET_DDL('SEMANTIC_VIEW', '\"OMNI RESTORED\".\"A_APP\".\"A_SEMANTIC\"', TRUE)" "TEXT" "string"
< column "GET_DDL('CORTEX_AGENT', '\"OMNI RESTORED\".\"A_APP\".\"A_AGENT\"', TRUE)" "TEXT" "string"
< column "GET_DDL('POLICY', '\"OMNI RESTORED\".\"Z_BASE\".\"Z_LIFECYCLE\"', TRUE)" "TEXT" "string"
< column "GET_DDL('POLICY', '\"OMNI RESTORED\".\"Z_BASE\".\"Z_PASSWORD\"', TRUE)" "TEXT" "string"
< column "GET_DDL('POLICY', '\"OMNI RESTORED\".\"Z_BASE\".\"Z_SESSION\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace external table "Omni restored".A_APP.A_BARE
| location=@"Omni restored".PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=(TYPE=JSON NULL_IF=())
| ;
: string
| create or replace dynamic table "Omni restored".A_APP.A_CLUSTERED(
| 	"a b" WITH TAG ("Omni restored".Z_BASE.Z_TAG='b') COMMENT 'it''s',
| 	REGION
| ) target_lag = '7 days' refresh_mode = FULL initialize = ON_SCHEDULE warehouse = OMNI_WH
|  COMMENT='x as y'
|  cluster by (REGION) as WITH Q AS (SELECT ID, REGION FROM A_APP.A_CHILD) SELECT ID, REGION FROM Q -- OMNI_DUMP.A_APP.A_CHILD;
| ;
: string
| create or replace dynamic table "Omni restored".A_APP.A_DYNAMIC(
| 	ID
| ) WITH TAG ("Omni restored".Z_BASE.Z_TAG='a')
|  target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
|  as SELECT ID FROM Z_BASE."Parent";
: string
| create or replace dynamic iceberg table "Omni restored".A_APP.A_DYNAMIC_ICEBERG(
| 	ID
| ) WITH TAG ("Omni restored".Z_BASE.Z_TAG='a')
|  target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH external_volume = 'SNOWFLAKE_MANAGED'  catalog = 'SNOWFLAKE'  ICEBERG_VERSION = 2 
|  as SELECT ID::INT AS ID FROM Z_BASE."Parent";
: string
| create or replace external table "Omni restored".A_APP.A_EXTERNAL(
| 	C VARCHAR(16777216) AS (CAST(GET(VALUE, 'c1') AS VARCHAR)))
| location=@"Omni restored".PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=Z_BASE.Z_CSV
| ;
: string
| create or replace external table "Omni restored".A_APP.A_FILED(
| 	C NUMBER(38,0) AS (TO_NUMBER(GET(VALUE, 'c1'))),
| 	foreign key (C) references "Omni restored".A_APP.Z_FILED(c d))
| location=@"Omni restored".PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=Z_BASE.Z_CSV
| ;
: string
| create or replace transient dynamic table "Omni restored".A_APP.A_FROZEN(
| 	ID
| ) target_lag = 'DOWNSTREAM' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH initialization_warehouse = OMNI_WH FROZEN WHERE (ID < 0)
|  as SELECT ID FROM Z_BASE."Parent";
: string
| create or replace dynamic table "Omni restored".A_APP.A_GROUPED(
| 	REGION,
| 	N
| ) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
|  as SELECT REGION, COUNT(*) AS N FROM A_APP.A_CHILD GROUP BY REGION;
: string
| create or replace ICEBERG TABLE "Omni restored".A_APP.A_ICEBERG (
| 	ID INT
| )
|  EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
|  ICEBERG_VERSION = 2
|  CATALOG = 'SNOWFLAKE';
: string
| create or replace INTERACTIVE TABLE "Omni restored".A_APP.A_INTERACTIVE cluster by (ID)(
| 	ID NUMBER(38,0)
| );
: string
| create or replace ICEBERG TABLE "Omni restored".A_APP.A_LAKE cluster by (ID)(
| 	ID INT,
| 	"o p" OBJECT(a b INT, D e ARRAY(LONG), F OBJECT(g,h STRING)) NOT NULL,
| 	M MAP(STRING, INT),
| 	"select" INT DEFAULT 1,
| 	constraint A_LAKE_KEY foreign key (ID) references "Omni restored".A_APP.Z_LAKE(ID)
| )
|  EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
|  ICEBERG_VERSION = 3
|  CATALOG = 'SNOWFLAKE';
: string
| create or replace external table "Omni restored".A_APP.A_PARTITIONED(
| 	P VARCHAR(16777216) AS (SPLIT_PART(METADATA$FILENAME, '/', 1)),
| 	C VARCHAR(16777216) AS (CAST(GET(VALUE, 'c1') AS VARCHAR)))
| partition by (P)
| location=@"Omni restored".PUBLIC.Z_BUCKET/
| refresh_on_create=false
| auto_refresh=false
| pattern='.*[.]csvx'
| file_format=(TYPE=CSV SKIP_HEADER=1)
| COMMENT='partitioned'
| ;
: string
| create or replace interactive table "Omni restored".A_APP.A_REFRESHED(
| 	ID COMMENT 'one'
| ) target_lag = '7 days' warehouse = OMNI_WH
|  COMMENT='refreshed'
|  cluster by (ID) as SELECT ID FROM Z_BASE."Parent";
: string
| create or replace INTERACTIVE TABLE "Omni restored".A_APP.A_SERVED cluster by (ID)(
| 	ID NUMBER(38,0),
| 	foreign key (ID) references "Omni restored".A_APP.Z_SERVED(ID)
| );
: string
| create or replace dynamic table "Omni restored".A_APP.A_TYPED(
| 	ID COMMENT 'short',
| 	REGION,
| 	AMOUNT
| ) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
|  as SELECT ID, REGION, AMOUNT::VARCHAR FROM A_APP.A_CHILD;
: string
| create or replace dynamic iceberg table "Omni restored".A_APP.A_TYPED_LAKE(
| 	ID
| )
|  PARTITION BY (ID) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH external_volume = 'SNOWFLAKE_MANAGED'  catalog = 'SNOWFLAKE'  ICEBERG_VERSION = 2 
|  as SELECT ID::INT AS ID FROM Z_BASE."Parent";
: string
| create or replace interactive table "Omni restored".A_APP.A_TYPED_SERVED(
| 	ID,
| 	R
| ) target_lag = '7 days' warehouse = OMNI_WH
|  cluster by (ID) as SELECT ID, REGION FROM A_APP.A_CHILD;
: string
| create or replace dynamic table "Omni restored".A_APP.A_UNSCHEDULED(
| 	ID
| ) refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH scheduler = DISABLE
|  as SELECT ID FROM Z_BASE."Parent";
: string
| create or replace external table "Omni restored".A_APP.A_USER_PARTITIONED(
| 	P VARCHAR(16777216) AS (CAST(GET(PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION), 'P') AS VARCHAR)))
| partition by (P)
| location=@"Omni restored".PUBLIC.Z_BUCKET/none/
| file_format=(TYPE=PARQUET NULL_IF=())
| partition_type=USER_SPECIFIED
| ;
: string
| create or replace external table "Omni restored".A_APP.Z_FILED(
| 	"c d" NUMBER(38,0) AS (TO_NUMBER(GET(VALUE, 'c1'))) NOT NULL,
| 	S VARCHAR(3) AS (CAST(GET(VALUE, 'c2') AS VARCHAR(3))) WITH TAG ("Omni restored".Z_BASE.Z_TAG='b'),
| 	unique (S),
| 	constraint Z_FILED_KEY primary key ("c d"))
| location=@"Omni restored".PUBLIC.Z_BUCKET/none/
| refresh_on_create=false
| auto_refresh=false
| file_format=(TYPE=CSV FIELD_DELIMITER='\t' NULL_IF=('', 'x''y'))
| ;
: string
| create or replace ICEBERG TABLE "Omni restored".A_APP.Z_LAKE (
| 	ID INT NOT NULL WITH TAG ("Omni restored".Z_BASE.Z_TAG='b'),
| 	L LONG,
| 	D DECIMAL(12, 2),
| 	S STRING NOT NULL COMMENT 'it''s',
| 	T TIMESTAMP_NTZ(6),
| 	constraint Z_ONCE unique (S),
| 	check (ID > 0),
| 	constraint Z_SOME check (S <> 'x, y)'),
| 	primary key (ID)
| )
|  PARTITION BY (S, BUCKET(4, ID), DAY(T)) WITH TAG ("Omni restored".Z_BASE.Z_TAG='a')
| COMMENT='a lake'
|  ERROR_LOGGING = true 
|
|  EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
|  ICEBERG_VERSION = 2
|  CATALOG = 'SNOWFLAKE';
: string
| create or replace INTERACTIVE TABLE "Omni restored".A_APP.Z_SERVED cluster by (ID)(
| 	ID NUMBER(38,0) NOT NULL,
| 	O OBJECT(a b NUMBER(38,0), X VARCHAR(3)) NOT NULL,
| 	S VARCHAR(16777216) DEFAULT 'x' WITH TAG ("Omni restored".Z_BASE.Z_TAG='a') COMMENT 'a letter',
| 	primary key (ID)
| )COMMENT='served'
| ;
: string
| create or replace task "Omni restored".A_APP.A_JOIN
| 	warehouse=OMNI_WH
| 	after "Omni restored".A_APP.A_LEAF, "Omni restored".A_APP.Z_ROOT
| 	when SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
| 	as SELECT 1;
: string
| create or replace task "Omni restored".A_APP.A_LAST
| 	warehouse=OMNI_WH
| 	finalize="Omni restored".A_APP.Z_ROOT
| 	as SELECT 1;
: string
| create or replace task "Omni restored".A_APP.A_LEAF
|  WITH TAG ("Omni restored".Z_BASE.Z_TAG='a')
| 	warehouse=OMNI_WH
| 	COMMENT='after the root'
| 	after "Omni restored".A_APP.Z_ROOT
| 	as BEGIN
|   CALL A_APP.A_CLEAN(1);
|   INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
| END;
: string
| create or replace task "Omni restored".A_APP.Z_ROOT
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	when SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
| 	as INSERT INTO Z_BASE.Z_MAPPING SELECT 'x', WORD FROM A_APP.A_STREAM;
: string
| create or replace task "Omni restored"."mixed Case"."a leaf"
| 	warehouse=OMNI_WH
| 	after "Omni restored"."mixed Case"."a task"
| 	as SELECT 'a;b';
: string
| create or replace task "Omni restored"."mixed Case"."a task"
| 	warehouse=OMNI_WH
| 	schedule='USING CRON 0 0 * * * UTC'
| 	config='{"a":1}'
| 	SUSPEND_TASK_AFTER_NUM_FAILURES=3
| 	TIMEZONE='UTC'
| 	USER_TASK_TIMEOUT_MS=100000
| 	COMMENT='it''s \\\\ \"quoted\"'
| 	allow_overlapping_execution=true
| 	as SELECT 1;
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_CHAIN("X" BOOLEAN)
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'A_APP.A_CHAIN(X::VARCHAR)';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_CHAIN("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'SELECT A_APP.A_CHAIN(X, TRUE)';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_CHAIN("X" NUMBER(38,0), "Y" BOOLEAN)
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'A_APP.A_CHAIN(TRUE)';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_CHAIN("X" VARCHAR)
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS '1';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_OVERLOAD("X" BOOLEAN)
| RETURNS VARCHAR
| LANGUAGE SQL
| AS 'A_APP.A_OVERLOAD(1)';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_OVERLOAD("X" NUMBER(38,0))
| RETURNS VARCHAR
| LANGUAGE SQL
| AS 'X::VARCHAR';
: string
| CREATE OR REPLACE SECURE FUNCTION "Omni restored".A_APP.A_ROWS()
| RETURNS TABLE ("ID" NUMBER(38,0))
| LANGUAGE SQL
| AS 'SELECT ID FROM A_APP.A_VIEW';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_SHARED()
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'A_APP.Z_COUNT()';
: string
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
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_TWICE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'A_APP.Z_ONCE(X) * 2';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.A_TWICE("X" VARCHAR, "Y" VARCHAR DEFAULT 'y')
| RETURNS VARCHAR
| LANGUAGE JAVASCRIPT
| AS 'return X + Y + "OMNI_DUMP.A_APP";';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".Z_BASE.Z_ALLOWED("R" VARCHAR)
| RETURNS BOOLEAN
| LANGUAGE SQL
| COMMENT='reads a table'
| AS ' EXISTS (SELECT 1 FROM Z_BASE.Z_MAPPING M WHERE M.REGION = R AND ''OMNI_DUMP.Z_BASE.Z_MAPPING'' <> '''') ';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.Z_COUNT()
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'SELECT COUNT(*) FROM A_APP.A_SHARED';
: string
| CREATE OR REPLACE FUNCTION "Omni restored".A_APP.Z_ONCE("X" NUMBER(38,0))
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS 'X';
: string
| CREATE OR REPLACE FUNCTION "Omni restored"."mixed Case"."f (n"("p, q" "Omni restored"."mixed Case"."my type", "D" DATE DEFAULT '2026-01-01')
| RETURNS NUMBER(38,0)
| LANGUAGE SQL
| AS '1';
: string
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
: string
| CREATE OR REPLACE PROCEDURE "Omni restored".A_APP.A_OUT("X" NUMBER(38,0), "OUT" OUT VARCHAR)
| RETURNS VARCHAR
| LANGUAGE SQL
| EXECUTE AS OWNER
| AS 'BEGIN "OUT" := X; RETURN 1; END';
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
: string
| create or replace agent "Omni restored".A_APP.A_AGENT
| comment='answers'
| from specification
| $$
| instructions:
|   response: "Read OMNI_DUMP.A_APP.A_CHILD"
| $$;
: string
| create or replace storage lifecycle policy "Omni restored".Z_BASE.Z_LIFECYCLE as (A NUMBER(38,0)) 
| returns BOOLEAN ->
| A > 1
| ;
: string
| create or replace password policy "Omni restored".Z_BASE.Z_PASSWORD PASSWORD_MIN_LENGTH=12 PASSWORD_MAX_LENGTH=256 PASSWORD_MIN_UPPER_CASE_CHARS=1 PASSWORD_MIN_LOWER_CASE_CHARS=1 PASSWORD_MIN_NUMERIC_CHARS=1 PASSWORD_MIN_SPECIAL_CHARS=0 PASSWORD_MIN_AGE_DAYS=0 PASSWORD_MAX_AGE_DAYS=90 PASSWORD_MAX_RETRIES=5 PASSWORD_LOCKOUT_TIME_MINS=15 PASSWORD_HISTORY=5 COMMENT='long' ;
: string
| create or replace session policy "Omni restored".Z_BASE.Z_SESSION SESSION_IDLE_TIMEOUT_MINS=30 SESSION_UI_IDLE_TIMEOUT_MINS=1080 SESSION_MAX_LIFESPAN_MINS=0 SESSION_UI_MAX_LIFESPAN_MINS=0 ALLOWED_SECONDARY_ROLES=('ALL') BLOCKED_SECONDARY_ROLES=() AGENT_RESTRICTED_SESSION_SCOPE=NULL ;
> query
| SELECT GET_DDL('POLICY', '"Omni restored"."Z_BASE"."Z_AUTHENTICATION"', TRUE), GET_DDL('POLICY', '"Omni restored"."Z_BASE"."Z_FEATURE"', TRUE)
< result
< column "GET_DDL('POLICY', '\"OMNI RESTORED\".\"Z_BASE\".\"Z_AUTHENTICATION\"', TRUE)" "TEXT" "string"
< column "GET_DDL('POLICY', '\"OMNI RESTORED\".\"Z_BASE\".\"Z_FEATURE\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace authentication policy "Omni restored".Z_BASE.Z_AUTHENTICATION AUTHENTICATION_METHODS=('ALL') CLIENT_TYPES=('ALL') CLIENT_POLICY=() SECURITY_INTEGRATIONS=('ALL') MFA_ENROLLMENT=REQUIRED_PASSWORD_ONLY MFA_POLICY=(ENFORCE_MFA_ON_EXTERNAL_AUTHENTICATION='NONE',ALLOWED_METHODS=('ALL')) PAT_POLICY=(DEFAULT_EXPIRY_IN_DAYS=15,REQUIRE_ROLE_RESTRICTION_FOR_PERSON_USERS=false,NETWORK_POLICY_EVALUATION=ENFORCED_REQUIRED,REQUIRE_ROLE_RESTRICTION_FOR_SERVICE_USERS=true,MAX_EXPIRY_IN_DAYS=365,BLOCKED_ROLES_LIST=()) WORKLOAD_IDENTITY_POLICY=(ALLOWED_AWS_PARTITIONS=('ALL'),ALLOWED_OIDC_ISSUERS=('ALL'),ALLOWED_PROVIDERS=('ALL'),ALLOWED_AZURE_ISSUERS=('ALL'),ALLOWED_AWS_ACCOUNTS=('ALL')) COMMENT='any' ;
: string
| create or replace feature policy "Omni restored".Z_BASE.Z_FEATURE BLOCKED_OBJECT_TYPES_FOR_CREATION=() ;
> query
| SHOW DYNAMIC TABLES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "cluster_by" "TEXT" "string"
< column "rows" "FIXED" "string" precision 38 scale 0
< column "bytes" "FIXED" "string" precision 38 scale 0
< column "owner" "TEXT" "string"
< column "target_lag" "TEXT" "string"
< column "refresh_mode" "TEXT" "string"
< column "refresh_mode_reason" "TEXT" "string"
< column "warehouse" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "text" "TEXT" "string"
< column "automatic_clustering" "TEXT" "string"
< column "scheduling_state" "TEXT" "string"
< column "last_suspended_on" "TIMESTAMP_LTZ" "time.Time"
< column "is_clone" "TEXT" "string"
< column "is_replica" "TEXT" "string"
< column "is_iceberg" "TEXT" "string"
< column "data_timestamp" "TIMESTAMP_LTZ" "time.Time"
< column "owner_role_type" "TEXT" "string"
< column "execute_as_user" "TEXT" "string"
< column "secondary_role_names" "TEXT" "string"
< column "insert_only_inputs" "TEXT" "string"
< column "immutable_where" "TEXT" "string"
< column "initialization_warehouse" "TEXT" "string"
< column "backfill_from" "TEXT" "string"
< column "scheduler" "TEXT" "string"
< column "frozen_where" "TEXT" "string"
< column "configured_refresh_mode" "TEXT" "string"
< row
: time 2026-12-31T07:43:23.667-08:00
: string
| A_CLUSTERED
: string
| Omni restored
: string
| A_APP
: string
| LINEAR(REGION)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| FULL
: null
: string
| OMNI_WH
: string
| x as y
: string
|
| create dynamic table A_APP.A_CLUSTERED (
| 	"a b" comment 'it''s',
| 	REGION
| )
| CLUSTER BY (REGION)
| DATA_RETENTION_TIME_IN_DAYS=0
|
|
|
|
| COMMENT='x as y' lag = '7 days' refresh_mode = 'FULL' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH
| as WITH Q AS (SELECT ID, REGION FROM A_APP.A_CHILD) SELECT ID, REGION FROM Q -- OMNI_DUMP.A_APP.A_CHILD;
| ;
: string
| ON
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| FULL
< row
: time 2026-12-31T07:43:24.68-08:00
: string
| A_DYNAMIC
: string
| Omni restored
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| create dynamic table A_APP.A_DYNAMIC (
| 	ID
| )
|
|
|
|  lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH
| as SELECT ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:43:25.148-08:00
: string
| A_DYNAMIC_ICEBERG
: string
| Omni restored
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| create dynamic iceberg table A_APP.A_DYNAMIC_ICEBERG (
| 	ID
| )
|
|
|
|
| external_volume = 'SNOWFLAKE_MANAGED'
| catalog = 'SNOWFLAKE'
| ICEBERG_VERSION = 2 lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH
| as SELECT ID::INT AS ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| true
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:43:26.613-08:00
: string
| A_FROZEN
: string
| Omni restored
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| DOWNSTREAM
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| create transient dynamic table A_APP.A_FROZEN (
| 	ID
| )
|
|
|
|
|
| FROZEN WHERE (ID < 0) lag = 'DOWNSTREAM' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH
| as SELECT ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: string
| IMMUTABLE WHERE (ID < 0)
: string
| OMNI_WH
: null
: null
: string
| FROZEN WHERE (ID < 0)
: string
| AUTO
< row
: time 2026-12-31T07:43:27.13-08:00
: string
| A_GROUPED
: string
| Omni restored
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| create dynamic table A_APP.A_GROUPED (
| 	REGION,
| 	N
| )
|
|
|
|  lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH
| as SELECT REGION, COUNT(*) AS N FROM A_APP.A_CHILD GROUP BY REGION;
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:43:40.664-08:00
: string
| A_TYPED
: string
| Omni restored
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| create dynamic table A_APP.A_TYPED (
| 	ID NUMBER(5,0) not null comment 'short',
| 	REGION,
| 	AMOUNT TEXT(40) collate 'en-ci'
| )
|
|
|
|
| REQUIRE USER lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH
| as SELECT ID, REGION, AMOUNT::VARCHAR FROM A_APP.A_CHILD;
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:43:41.158-08:00
: string
| A_TYPED_LAKE
: string
| Omni restored
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| create dynamic iceberg table A_APP.A_TYPED_LAKE (
| 	ID INT not null
| )
| PARTITION BY (ID)
|
|
|
|
| external_volume = 'SNOWFLAKE_MANAGED'
| catalog = 'SNOWFLAKE'
| ICEBERG_VERSION = 2 lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH
| as SELECT ID::INT AS ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| true
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: null
: null
: string
| AUTO
< row
: time 2026-12-31T07:43:43.395-08:00
: string
| A_UNSCHEDULED
: string
| Omni restored
: string
| A_APP
: string
|
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
|
: string
| ADAPTIVE
: null
: string
| OMNI_WH
: string
|
: string
|
| create dynamic table A_APP.A_UNSCHEDULED (
| 	ID
| )
|
|
|
|  SCHEDULER = DISABLE refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH
| as SELECT ID FROM Z_BASE."Parent";
: string
| OFF
: string
| ACTIVE
: null
: string
| false
: string
| false
: string
| false
: null
: string
| ROLE
: null
: null
: string
| false
: null
: string
|
: null
: string
| DISABLE
: null
: string
| AUTO
> query
| SHOW INTERACTIVE TABLES IN DATABASE "Omni restored"
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "cluster_by" "TEXT" "string"
< column "rows" "FIXED" "string" precision 38 scale 0
< column "bytes" "FIXED" "string" precision 38 scale 0
< column "owner" "TEXT" "string"
< column "target_lag" "TEXT" "string"
< column "refresh_warehouse" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "text" "TEXT" "string"
< column "scheduling_state" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "initialization_warehouse" "TEXT" "string"
< column "last_completed_refresh_state" "TEXT" "string"
< column "latest_data_timestamp" "TIMESTAMP_LTZ" "time.Time"
< row
: time 2026-12-31T07:43:35.856-08:00
: string
| A_INTERACTIVE
: string
| Omni restored
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: null
: null
: string
|
: null
: null
: string
| ROLE
: null
: null
: null
< row
: time 2026-12-31T07:43:38.11-08:00
: string
| A_REFRESHED
: string
| Omni restored
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| OMNI_WH
: string
| refreshed
: string
|
| create  dynamic table A_APP.A_REFRESHED (
| 	ID comment 'one'
| )
| CLUSTER BY (ID)
|
|
| COMMENT='refreshed' lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_CREATE' warehouse = OMNI_WH
| as SELECT ID FROM Z_BASE."Parent";
: string
| ACTIVE
: string
| ROLE
: string
|
: string
| SUCCEEDED
: time 2026-12-31T07:43:38.376-08:00
< row
: time 2026-12-31T07:43:39.747-08:00
: string
| A_SERVED
: string
| Omni restored
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: null
: null
: string
|
: null
: null
: string
| ROLE
: null
: null
: null
< row
: time 2026-12-31T07:43:41.994-08:00
: string
| A_TYPED_SERVED
: string
| Omni restored
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: string
| 7 days
: string
| OMNI_WH
: string
|
: string
|
| create  dynamic table A_APP.A_TYPED_SERVED (
| 	ID NUMBER(5,0),
| 	R
| )
| CLUSTER BY (ID)
|
|  lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_CREATE' warehouse = OMNI_WH
| as SELECT ID, REGION FROM A_APP.A_CHILD;
: string
| ACTIVE
: string
| ROLE
: string
|
: string
| SUCCEEDED
: time 2026-12-31T07:43:42.309-08:00
< row
: time 2026-12-31T07:43:39.428-08:00
: string
| Z_SERVED
: string
| Omni restored
: string
| A_APP
: string
| (ID)
: string
| 0
: string
| 0
: string
| OMNI_ROLE
: null
: null
: string
| served
: null
: null
: string
| ROLE
: null
: null
: null
> query
| SHOW TAGS IN ACCOUNT
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "allowed_values" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "propagate" "TEXT" "string"
< column "on_conflict" "TEXT" "string"
< column "multi_value" "TEXT" "string"
< row
: time 2026-12-31T07:41:41.912-08:00
: string
| Z_TAG
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| OMNI_ROLE
: string
| a tag
: string
| ["a","b"]
: string
| ROLE
: null
: null
: null
< row
: time 2026-12-31T07:43:13.755-08:00
: string
| Z_TAG
: string
| Omni restored
: string
| Z_BASE
: string
| OMNI_ROLE
: string
| a tag
: string
| ["a","b"]
: string
| ROLE
: null
: null
: null
< row
: time 2026-05-14T00:01:03.078-07:00
: string
| PRODUCT_CATEGORY
: string
| SNOWFLAKE
: string
| ALERT
: string
|
: string
| Product category for an alert (mirrors the alert template product taxonomy: OPENFLOW, DATA_QUALITY, DATA_LOADING, TASKS, DYNAMIC_TABLES, SNOWPIPE, SNOWPIPE_STREAMING, ICEBERG, SNOWPARK, FUNCTIONS, CORTEX_SEARCH, CORTEX_ANALYST, CORTEX_AGENT, WAREHOUSE, BILLING, CORTEX, STORAGE, DATA_TRANSFER, SECURITY, REPLICATION)
: string
| ["OPENFLOW","DATA_QUALITY","DATA_LOADING","TASKS","DYNAMIC_TABLES","SNOWPIPE","SNOWPIPE_STREAMING","ICEBERG","SNOWPARK","FUNCTIONS","CORTEX_SEARCH","CORTEX_ANALYST","CORTEX_AGENT","WAREHOUSE","BILLING","CORTEX","STORAGE","DATA_TRANSFER","SECURITY","REPLICATION"]
: string
|
: null
: null
: null
< row
: time 2026-05-14T00:01:03.994-07:00
: string
| SUBCATEGORY
: string
| SNOWFLAKE
: string
| ALERT
: string
|
: string
| Subcategory for an alert (mirrors the alert template subcategory taxonomy: GENERAL_CONNECTORS, GENERAL_RUNTIME, GENERAL_RUNTIME_GEN2, CHANGE_DATA_CAPTURE, CHANGE_DATA_CAPTURE_GEN2, GENERAL_CONNECTORS_GEN2, REFRESH_STATUS)
: string
| ["GENERAL_CONNECTORS","GENERAL_RUNTIME","GENERAL_RUNTIME_GEN2","CHANGE_DATA_CAPTURE","CHANGE_DATA_CAPTURE_GEN2","GENERAL_CONNECTORS_GEN2","REFRESH_STATUS"]
: string
|
: null
: null
: null
< row
: time 2026-03-24T16:01:15.766-07:00
: string
| CERTIFICATION_STATUS
: string
| SNOWFLAKE
: string
| CORE
: string
|
: string
| Indicates the current validation and readiness level of the data for production use.
: string
| ["DRAFT","TO BE REVIEWED","IN REVIEW","CERTIFIED","REJECTED","DEPRECATED"]
: string
|
: null
: null
: null
< row
: time 2025-06-24T02:08:46.389-07:00
: string
| SKIP_SENSITIVE_DATA_CLASSIFICATION
: string
| SNOWFLAKE
: string
| CORE
: string
|
: string
| Whether or not to exclude the object from sensitive data classification.
: string
| ["TRUE","FALSE"]
: string
|
: null
: null
: null
< row
: time 2026-07-29T15:58:42.507-07:00
: string
| CERTIFICATION_STATUS
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Indicates the current validation and readiness level of the data for production use.
: string
| ["DRAFT","TO BE REVIEWED","IN REVIEW","CERTIFIED","REJECTED","DEPRECATED"]
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-07-29T15:58:42.741-07:00
: string
| CORTEX_EXTENSION_CATEGORIES
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Category label for a Cortex Extension object.
: string
| ["uncategorized"]
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-07-29T15:58:42.403-07:00
: string
| COST_CENTER
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Associates data with a cost center for cost allocation and management.
: null
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-08-04T05:27:48.593-07:00
: string
| ENVIRONMENT
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Identifies the deployment environment an object belongs to (production, staging, test, or development).
: string
| ["PRODUCTION","STAGING","TEST","DEVELOPMENT"]
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-08-04T05:27:48.735-07:00
: string
| PROJECT
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Associates an object with a project for organization and cost tracking.
: null
: string
| APPLICATION
: null
: null
: null
< row
: time 2026-08-04T05:27:48.875-07:00
: string
| SENSITIVITY
: string
| SNOWFLAKE
: string
| TAGS
: string
| SNOWFLAKE
: string
| Classifies the sensitivity level of data on an object or column. Allowed values are ordered from most to least sensitive. If you are on Enterprise Edition or higher, a role with APPLY TAG ON ACCOUNT can enable automatic propagation by running ALTER TAG SNOWFLAKE.TAGS.SENSITIVITY SET PROPAGATE = ON_DEPENDENCY_AND_DATA_MOVEMENT ON_CONFLICT = ALLOWED_VALUES_SEQUENCE, which makes the most sensitive value win on conflict.
: string
| ["RESTRICTED","CONFIDENTIAL","INTERNAL","PUBLIC"]
: string
| APPLICATION
: null
: null
: null
> query
| SELECT 0 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_AUTO"', 'table')) UNION ALL SELECT 1 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_CHILD"', 'table')) UNION ALL SELECT 2 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_CLUSTERED"', 'table')) UNION ALL SELECT 3 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_COUNTED"', 'table')) UNION ALL SELECT 4 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_DYNAMIC"', 'table')) UNION ALL SELECT 5 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_DYNAMIC_ICEBERG"', 'table')) UNION ALL SELECT 6 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_EVENTS"', 'table')) UNION ALL SELECT 7 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_FROZEN"', 'table')) UNION ALL SELECT 8 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_GROUPED"', 'table')) UNION ALL SELECT 9 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_HYBRID"', 'table')) UNION ALL SELECT 10 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_ICEBERG"', 'table')) UNION ALL SELECT 11 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_INTERACTIVE"', 'table')) UNION ALL SELECT 12 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_INTERVALS"', 'table')) UNION ALL SELECT 13 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_KEYS"', 'table')) UNION ALL SELECT 14 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_LAKE"', 'table')) UNION ALL SELECT 15 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_NESTED"', 'table')) UNION ALL SELECT 16 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_OPTIONS"', 'table')) UNION ALL SELECT 17 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_REFRESHED"', 'table')) UNION ALL SELECT 18 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_SELECTED"', 'table')) UNION ALL SELECT 19 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_SERVED"', 'table')) UNION ALL SELECT 20 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_TAGGED"', 'table')) UNION ALL SELECT 21 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_TRANSIENT"', 'table')) UNION ALL SELECT 22 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_TYPED"', 'table')) UNION ALL SELECT 23 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_TYPED_LAKE"', 'table')) UNION ALL SELECT 24 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_TYPED_SERVED"', 'table')) UNION ALL SELECT 25 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_TYPES"', 'table')) UNION ALL SELECT 26 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_UNSCHEDULED"', 'table')) UNION ALL SELECT 27 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."NEXTVAL"', 'table')) UNION ALL SELECT 28 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."Z_HYBRID"', 'table')) UNION ALL SELECT 29 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."Z_LAKE"', 'table')) UNION ALL SELECT 30 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."Z_SERVED"', 'table')) UNION ALL SELECT 31 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_BARE"', 'table')) UNION ALL SELECT 32 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_EXTERNAL"', 'table')) UNION ALL SELECT 33 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_FILED"', 'table')) UNION ALL SELECT 34 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_PARTITIONED"', 'table')) UNION ALL SELECT 35 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_USER_PARTITIONED"', 'table')) UNION ALL SELECT 36 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."Z_FILED"', 'table')) UNION ALL SELECT 37 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_CTE"', 'table')) UNION ALL SELECT 38 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_RECURSIVE"', 'table')) UNION ALL SELECT 39 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_RENAMED"', 'table')) UNION ALL SELECT 40 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_SECURE"', 'table')) UNION ALL SELECT 41 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_SHARED"', 'table')) UNION ALL SELECT 42 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_STREAMED"', 'table')) UNION ALL SELECT 43 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."A_VIEW"', 'table')) UNION ALL SELECT 44 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."Z_CTE"', 'table')) UNION ALL SELECT 45 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_APP"."Z_VIEW"', 'table')) UNION ALL SELECT 46 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."A_SET"."A_COLLATED"', 'table')) UNION ALL SELECT 47 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."Z_BASE"."Parent"', 'table')) UNION ALL SELECT 48 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."Z_BASE"."Z_MAPPING"', 'table')) UNION ALL SELECT 49 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES_ALL_COLUMNS('"Omni restored"."mixed Case"."t.1"', 'table'))
< result
< column "N" "FIXED" "int64" precision 2 scale 0
< column "TAG_DATABASE" "TEXT" "string"
< column "TAG_SCHEMA" "TEXT" "string"
< column "TAG_NAME" "TEXT" "string"
< column "TAG_VALUE" "TEXT" "string"
< column "LEVEL" "TEXT" "string"
< column "OBJECT_DATABASE" "TEXT" "string"
< column "OBJECT_SCHEMA" "TEXT" "string"
< column "OBJECT_NAME" "TEXT" "string"
< column "DOMAIN" "TEXT" "string"
< column "COLUMN_NAME" "TEXT" "string"
< column "APPLY_METHOD" "TEXT" "string"
< row
: string
| 0
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_AUTO
: string
| COLUMN
: string
| ID
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| COLUMN
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| ID
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| PARENT_ID
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| SELF_ID
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| AMOUNT
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| AGE
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| FLAG
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| SEEN
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_CHILD
: string
| COLUMN
: string
| DATA
: null
< row
: string
| 2
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_CLUSTERED
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 2
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| COLUMN
: string
| Omni restored
: string
| A_APP
: string
| A_CLUSTERED
: string
| COLUMN
: string
| a b
: null
< row
: string
| 3
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_COUNTED
: string
| COLUMN
: string
| FLAG
: null
< row
: string
| 4
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_DYNAMIC
: string
| COLUMN
: string
| ID
: null
< row
: string
| 5
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_DYNAMIC_ICEBERG
: string
| COLUMN
: string
| ID
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| TIMESTAMP
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| START_TIMESTAMP
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| OBSERVED_TIMESTAMP
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| TRACE
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RESOURCE
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RESOURCE_ATTRIBUTES
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| SCOPE
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| SCOPE_ATTRIBUTES
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RECORD_TYPE
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RECORD
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| RECORD_ATTRIBUTES
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENTS
: string
| COLUMN
: string
| EXEMPLARS
: null
< row
: string
| 7
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_FROZEN
: string
| COLUMN
: string
| ID
: null
< row
: string
| 8
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_GROUPED
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 8
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_GROUPED
: string
| COLUMN
: string
| N
: null
< row
: string
| 9
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_HYBRID
: string
| COLUMN
: string
| ID
: null
< row
: string
| 9
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_HYBRID
: string
| COLUMN
: string
| Z_ID
: null
< row
: string
| 10
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_ICEBERG
: string
| COLUMN
: string
| ID
: null
< row
: string
| 11
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_INTERACTIVE
: string
| COLUMN
: string
| ID
: null
< row
: string
| 12
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_INTERVALS
: string
| COLUMN
: string
| Y
: null
< row
: string
| 12
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_INTERVALS
: string
| COLUMN
: string
| D
: null
< row
: string
| 12
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_INTERVALS
: string
| COLUMN
: string
| S
: null
< row
: string
| 12
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_INTERVALS
: string
| COLUMN
: string
| YE
: null
< row
: string
| 13
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| COLUMN
: string
| A
: null
< row
: string
| 13
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| COLUMN
: string
| B
: null
< row
: string
| 13
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| COLUMN
: string
| C
: null
< row
: string
| 13
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_KEYS
: string
| COLUMN
: string
| d e
: null
< row
: string
| 14
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_LAKE
: string
| COLUMN
: string
| ID
: null
< row
: string
| 14
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_LAKE
: string
| COLUMN
: string
| o p
: null
< row
: string
| 14
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_LAKE
: string
| COLUMN
: string
| M
: null
< row
: string
| 14
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_LAKE
: string
| COLUMN
: string
| select
: null
< row
: string
| 15
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| O
: null
< row
: string
| 15
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| A
: null
< row
: string
| 15
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| M
: null
< row
: string
| 15
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| V
: null
< row
: string
| 15
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| NO_KEYS
: null
< row
: string
| 15
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| LISTED
: null
< row
: string
| 15
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_NESTED
: string
| COLUMN
: string
| ANY_KEYS
: null
< row
: string
| 16
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_OPTIONS
: string
| COLUMN
: string
| ID
: null
< row
: string
| 16
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_OPTIONS
: string
| COLUMN
: string
| S
: null
< row
: string
| 17
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_REFRESHED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 18
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| V
: null
< row
: string
| 18
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| A
: null
< row
: string
| 18
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| M
: null
< row
: string
| 18
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| O
: null
< row
: string
| 18
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| SA
: null
< row
: string
| 18
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| T
: null
< row
: string
| 18
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SELECTED
: string
| COLUMN
: string
| B
: null
< row
: string
| 19
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SERVED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 20
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| COLUMN
: string
| Omni restored
: string
| A_APP
: string
| A_TAGGED
: string
| COLUMN
: string
| ONLY_ONE
: null
< row
: string
| 21
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TRANSIENT
: string
| COLUMN
: string
| WORD
: null
< row
: string
| 22
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 22
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPED
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 22
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPED
: string
| COLUMN
: string
| AMOUNT
: null
< row
: string
| 23
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPED_LAKE
: string
| COLUMN
: string
| ID
: null
< row
: string
| 24
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPED_SERVED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 24
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPED_SERVED
: string
| COLUMN
: string
| R
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| V
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| A
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| M
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| O
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| SA
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| SO
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| B
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| T
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| C
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| F
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| G
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| GM
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| L
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| TZ
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| D
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| U
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| S
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| N
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| MINE
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| VC
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| Q
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TYPES
: string
| COLUMN
: string
| K
: null
< row
: string
| 26
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_UNSCHEDULED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 27
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| NEXTVAL
: string
| COLUMN
: string
| ID
: null
< row
: string
| 28
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| ID
: null
< row
: string
| 28
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| NOTE
: null
< row
: string
| 28
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| a, b
: null
< row
: string
| 28
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| C
: null
< row
: string
| 28
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_HYBRID
: string
| COLUMN
: string
| D
: null
< row
: string
| 29
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| L
: null
< row
: string
| 29
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| D
: null
< row
: string
| 29
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| S
: null
< row
: string
| 29
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| T
: null
< row
: string
| 29
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| COLUMN
: string
| Omni restored
: string
| A_APP
: string
| Z_LAKE
: string
| COLUMN
: string
| ID
: null
< row
: string
| 30
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_SERVED
: string
| COLUMN
: string
| ID
: null
< row
: string
| 30
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_SERVED
: string
| COLUMN
: string
| O
: null
< row
: string
| 30
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| COLUMN
: string
| Omni restored
: string
| A_APP
: string
| Z_SERVED
: string
| COLUMN
: string
| S
: null
< row
: string
| 31
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_BARE
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 32
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_EXTERNAL
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 32
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_EXTERNAL
: string
| COLUMN
: string
| C
: null
< row
: string
| 33
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_FILED
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 33
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_FILED
: string
| COLUMN
: string
| C
: null
< row
: string
| 34
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_PARTITIONED
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 34
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_PARTITIONED
: string
| COLUMN
: string
| P
: null
< row
: string
| 34
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_PARTITIONED
: string
| COLUMN
: string
| C
: null
< row
: string
| 35
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_USER_PARTITIONED
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 35
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_USER_PARTITIONED
: string
| COLUMN
: string
| P
: null
< row
: string
| 36
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_FILED
: string
| COLUMN
: string
| VALUE
: null
< row
: string
| 36
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_FILED
: string
| COLUMN
: string
| c d
: null
< row
: string
| 36
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| COLUMN
: string
| Omni restored
: string
| A_APP
: string
| Z_FILED
: string
| COLUMN
: string
| S
: null
< row
: string
| 37
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_CTE
: string
| COLUMN
: string
| N
: null
< row
: string
| 38
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_RECURSIVE
: string
| COLUMN
: string
| N
: null
< row
: string
| 39
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| COLUMN
: string
| Omni restored
: string
| A_APP
: string
| A_RENAMED
: string
| COLUMN
: string
| as
: null
< row
: string
| 40
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SECURE
: string
| COLUMN
: string
| ONE
: null
< row
: string
| 41
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SHARED
: string
| COLUMN
: string
| N
: null
< row
: string
| 42
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_STREAMED
: string
| COLUMN
: string
| FLAG
: null
< row
: string
| 43
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_VIEW
: string
| COLUMN
: string
| ID
: null
< row
: string
| 43
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_VIEW
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 44
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_CTE
: string
| COLUMN
: string
| N
: null
< row
: string
| 45
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_VIEW
: string
| COLUMN
: string
| ID
: null
< row
: string
| 45
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_VIEW
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 45
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_VIEW
: string
| COLUMN
: string
| AMOUNT
: null
< row
: string
| 46
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| A_SET
: string
| A_COLLATED
: string
| COLUMN
: string
| S
: null
< row
: string
| 47
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| Z_BASE
: string
| Parent
: string
| COLUMN
: string
| ID
: null
< row
: string
| 47
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| Z_BASE
: string
| Parent
: string
| COLUMN
: string
| BORN
: null
< row
: string
| 47
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| Z_BASE
: string
| Parent
: string
| COLUMN
: string
| say "hi"
: null
< row
: string
| 47
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| Z_BASE
: string
| Parent
: string
| COLUMN
: string
| LAST_CHILD
: null
< row
: string
| 48
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| Z_BASE
: string
| Z_MAPPING
: string
| COLUMN
: string
| ROLE_NAME
: null
< row
: string
| 48
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| Z_BASE
: string
| Z_MAPPING
: string
| COLUMN
: string
| REGION
: null
< row
: string
| 49
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| mixed Case
: string
| t.1
: string
| COLUMN
: string
| a b
: null
> query
| SELECT 0 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"', 'database')) UNION ALL SELECT 1 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"', 'schema')) UNION ALL SELECT 2 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_CHAIN"(BOOLEAN)', 'function')) UNION ALL SELECT 3 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_CHAIN"(NUMBER)', 'function')) UNION ALL SELECT 4 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_CHAIN"(NUMBER, BOOLEAN)', 'function')) UNION ALL SELECT 5 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_CHAIN"(VARCHAR)', 'function')) UNION ALL SELECT 6 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_OVERLOAD"(BOOLEAN)', 'function')) UNION ALL SELECT 7 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_OVERLOAD"(NUMBER)', 'function')) UNION ALL SELECT 8 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_ROWS"()', 'function')) UNION ALL SELECT 9 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_SHARED"()', 'function')) UNION ALL SELECT 10 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_SUM"(NUMBER)', 'function')) UNION ALL SELECT 11 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_TWICE"(NUMBER)', 'function')) UNION ALL SELECT 12 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_TWICE"(VARCHAR, VARCHAR)', 'function')) UNION ALL SELECT 13 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."Z_COUNT"()', 'function')) UNION ALL SELECT 14 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."Z_ONCE"(NUMBER)', 'function')) UNION ALL SELECT 15 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_CLEAN"(NUMBER)', 'procedure')) UNION ALL SELECT 16 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_OUT"(NUMBER, VARCHAR)', 'procedure')) UNION ALL SELECT 17 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_DYNAMIC_STREAM"', 'stream')) UNION ALL SELECT 18 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_EVENT_STREAM"', 'stream')) UNION ALL SELECT 19 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_EXTERNAL_STREAM"', 'stream')) UNION ALL SELECT 20 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_FAR_STREAM"', 'stream')) UNION ALL SELECT 21 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_QUOTED_STREAM"', 'stream')) UNION ALL SELECT 22 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_STAGE_STREAM"', 'stream')) UNION ALL SELECT 23 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_STREAM"', 'stream')) UNION ALL SELECT 24 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_VIEW_STREAM"', 'stream')) UNION ALL SELECT 25 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_ALERT"', 'alert')) UNION ALL SELECT 26 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_COMMENTED"', 'pipe')) UNION ALL SELECT 27 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_PIPE"', 'pipe')) UNION ALL SELECT 28 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_EMPTY"', 'stage')) UNION ALL SELECT 29 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_JSON_FILES"', 'stage')) UNION ALL SELECT 30 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_LISTS"', 'stage')) UNION ALL SELECT 31 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_NAMED"', 'stage')) UNION ALL SELECT 32 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_SET"', 'schema')) UNION ALL SELECT 33 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."PUBLIC"', 'schema')) UNION ALL SELECT 34 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."PUBLIC"."Z_BUCKET"', 'stage')) UNION ALL SELECT 35 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."PUBLIC"."Z_FILES"', 'stage')) UNION ALL SELECT 36 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."PUBLIC"."Z_STAGE"', 'stage')) UNION ALL SELECT 37 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."Z_BASE"', 'schema')) UNION ALL SELECT 38 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."Z_BASE"."Z_ALLOWED"(VARCHAR)', 'function')) UNION ALL SELECT 39 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."Z_BASE"."A_OPTIONS"', 'stage')) UNION ALL SELECT 40 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."Z_BASE"."Z_AGE"', 'type')) UNION ALL SELECT 41 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."mixed Case"', 'schema')) UNION ALL SELECT 42 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."mixed Case"."f (n"("Omni restored"."mixed Case"."my type", DATE)', 'function')) UNION ALL SELECT 43 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."mixed Case"."my type"', 'type')) UNION ALL SELECT 44 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_TAGGED"', 'table')) UNION ALL SELECT 45 AS N, * FROM TABLE("Omni restored".INFORMATION_SCHEMA.TAG_REFERENCES('"Omni restored"."A_APP"."A_RENAMED"', 'table'))
< result
< column "N" "FIXED" "int64" precision 2 scale 0
< column "TAG_DATABASE" "TEXT" "string"
< column "TAG_SCHEMA" "TEXT" "string"
< column "TAG_NAME" "TEXT" "string"
< column "TAG_VALUE" "TEXT" "string"
< column "LEVEL" "TEXT" "string"
< column "OBJECT_DATABASE" "TEXT" "string"
< column "OBJECT_SCHEMA" "TEXT" "string"
< column "OBJECT_NAME" "TEXT" "string"
< column "DOMAIN" "TEXT" "string"
< column "COLUMN_NAME" "TEXT" "string"
< column "APPLY_METHOD" "TEXT" "string"
< row
: string
| 0
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: null
: null
: string
| Omni restored
: string
| DATABASE
: null
: null
< row
: string
| 1
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: null
: string
| A_APP
: string
| SCHEMA
: null
: null
< row
: string
| 2
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_CHAIN(X BOOLEAN):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 3
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_CHAIN(X NUMBER):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 4
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_CHAIN(X NUMBER, Y BOOLEAN):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 5
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_CHAIN(X VARCHAR):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 6
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_OVERLOAD(X BOOLEAN):VARCHAR
: string
| FUNCTION
: null
: null
< row
: string
| 7
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_OVERLOAD(X NUMBER):VARCHAR
: string
| FUNCTION
: null
: null
< row
: string
| 8
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_ROWS():TABLE: (ID NUMBER)
: string
| FUNCTION
: null
: null
< row
: string
| 9
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SHARED():NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 10
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_SUM(X NUMBER):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 11
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| FUNCTION
: string
| Omni restored
: string
| A_APP
: string
| A_TWICE(X NUMBER):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 12
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_TWICE(X VARCHAR, Y VARCHAR):VARCHAR
: string
| FUNCTION
: null
: null
< row
: string
| 13
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_COUNT():NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 14
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| Z_ONCE(X NUMBER):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 15
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| PROCEDURE
: string
| Omni restored
: string
| A_APP
: string
| A_CLEAN(DAYS NUMBER):VARCHAR
: string
| PROCEDURE
: null
: null
< row
: string
| 16
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_OUT(X NUMBER, OUT VARCHAR):VARCHAR
: string
| PROCEDURE
: null
: null
< row
: string
| 17
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_DYNAMIC_STREAM
: string
| STREAM
: null
: null
< row
: string
| 18
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EVENT_STREAM
: string
| STREAM
: null
: null
< row
: string
| 19
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EXTERNAL_STREAM
: string
| STREAM
: null
: null
< row
: string
| 20
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_FAR_STREAM
: string
| STREAM
: null
: null
< row
: string
| 21
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_QUOTED_STREAM
: string
| STREAM
: null
: null
< row
: string
| 22
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_STAGE_STREAM
: string
| STREAM
: null
: null
< row
: string
| 23
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| STREAM
: string
| Omni restored
: string
| A_APP
: string
| A_STREAM
: string
| STREAM
: null
: null
< row
: string
| 24
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_VIEW_STREAM
: string
| STREAM
: null
: null
< row
: string
| 25
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| ALERT
: string
| Omni restored
: string
| A_APP
: string
| A_ALERT
: string
| ALERT
: null
: null
< row
: string
| 26
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_COMMENTED
: string
| PIPE
: null
: null
< row
: string
| 27
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| PIPE
: string
| Omni restored
: string
| A_APP
: string
| A_PIPE
: string
| PIPE
: null
: null
< row
: string
| 28
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_EMPTY
: string
| STAGE
: null
: null
< row
: string
| 29
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_JSON_FILES
: string
| STAGE
: null
: null
< row
: string
| 30
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_LISTS
: string
| STAGE
: null
: null
< row
: string
| 31
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| SCHEMA
: string
| Omni restored
: string
| A_APP
: string
| A_NAMED
: string
| STAGE
: null
: null
< row
: string
| 32
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: null
: string
| A_SET
: string
| SCHEMA
: null
: null
< row
: string
| 33
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: null
: string
| PUBLIC
: string
| SCHEMA
: null
: null
< row
: string
| 34
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| PUBLIC
: string
| Z_BUCKET
: string
| STAGE
: null
: null
< row
: string
| 35
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| PUBLIC
: string
| Z_FILES
: string
| STAGE
: null
: null
< row
: string
| 36
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| STAGE
: string
| Omni restored
: string
| PUBLIC
: string
| Z_STAGE
: string
| STAGE
: null
: null
< row
: string
| 37
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: null
: string
| Z_BASE
: string
| SCHEMA
: null
: null
< row
: string
| 38
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| Z_BASE
: string
| Z_ALLOWED(R VARCHAR):BOOLEAN
: string
| FUNCTION
: null
: null
< row
: string
| 39
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| Z_BASE
: string
| A_OPTIONS
: string
| STAGE
: null
: null
< row
: string
| 40
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| Type
: string
| Omni restored
: string
| Z_BASE
: string
| Z_AGE
: string
| Type
: null
: null
< row
: string
| 41
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: null
: string
| mixed Case
: string
| SCHEMA
: null
: null
< row
: string
| 42
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| FUNCTION
: string
| Omni restored
: string
| mixed Case
: string
| f (n(p, q "Omni restored"."mixed Case"."my type", D DATE):NUMBER(38,0)
: string
| FUNCTION
: null
: null
< row
: string
| 43
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| DATABASE
: string
| Omni restored
: string
| mixed Case
: string
| my type
: string
| Type
: null
: null
< row
: string
| 44
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| b
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_TAGGED
: string
| TABLE
: null
: null
< row
: string
| 45
: string
| Omni restored
: string
| Z_BASE
: string
| Z_TAG
: string
| a
: string
| TABLE
: string
| Omni restored
: string
| A_APP
: string
| A_RENAMED
: string
| TABLE
: null
: null
> query
| SHOW MASKING POLICIES IN ACCOUNT
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
> query
| SHOW PROJECTION POLICIES IN ACCOUNT
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
> query
| SHOW ROW ACCESS POLICIES IN ACCOUNT
< error
| 000002 (0A000) "Unsupported feature 'ROW ACCESS POLICY'."
> query
| SHOW AGGREGATION POLICIES IN ACCOUNT
< error
| 000002 (0A000) "Unsupported feature 'TOK_AGGREGATION_POLICIES'."
> query
| SHOW JOIN POLICIES IN ACCOUNT
< error
| 001003 (42000) "SQL compilation error:\nsyntax error line 1 at position 5 unexpected 'JOIN'."
> query
| SHOW PRIVACY POLICIES IN ACCOUNT
< error
| 001003 (42000) "SQL compilation error:\nsyntax error line 1 at position 5 unexpected 'PRIVACY'."
> query
| SHOW STORAGE LIFECYCLE POLICIES IN ACCOUNT
< result
< column "created_on" "TIMESTAMP_LTZ" "time.Time"
< column "name" "TEXT" "string"
< column "database_name" "TEXT" "string"
< column "schema_name" "TEXT" "string"
< column "kind" "TEXT" "string"
< column "owner" "TEXT" "string"
< column "comment" "TEXT" "string"
< column "owner_role_type" "TEXT" "string"
< column "options" "TEXT" "string"
< row
: time 2026-12-31T07:42:29.066-08:00
: string
| Z_LIFECYCLE
: string
| OMNI_DUMP
: string
| Z_BASE
: string
| STORAGE_LIFECYCLE_POLICY
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
| {"ARCHIVE_FOR_DAYS":null,"ARCHIVE_TIER":"NULL"}
< row
: time 2026-12-31T07:43:17.337-08:00
: string
| Z_LIFECYCLE
: string
| Omni restored
: string
| Z_BASE
: string
| STORAGE_LIFECYCLE_POLICY
: string
| OMNI_ROLE
: string
|
: string
| ROLE
: string
| {"ARCHIVE_FOR_DAYS":null,"ARCHIVE_TIER":"NULL"}
> query
| SELECT * FROM TABLE("Omni restored".INFORMATION_SCHEMA.POLICY_REFERENCES(POLICY_NAME => '"OMNI_DUMP"."Z_BASE"."Z_LIFECYCLE"')) UNION ALL SELECT * FROM TABLE("Omni restored".INFORMATION_SCHEMA.POLICY_REFERENCES(POLICY_NAME => '"Omni restored"."Z_BASE"."Z_LIFECYCLE"'))
< result
< column "POLICY_DB" "TEXT" "string"
< column "POLICY_SCHEMA" "TEXT" "string"
< column "POLICY_NAME" "TEXT" "string"
< column "POLICY_KIND" "TEXT" "string"
< column "REF_DATABASE_NAME" "TEXT" "string"
< column "REF_SCHEMA_NAME" "TEXT" "string"
< column "REF_ENTITY_NAME" "TEXT" "string"
< column "REF_ENTITY_DOMAIN" "TEXT" "string"
< column "REF_COLUMN_NAME" "TEXT" "string"
< column "REF_ARG_COLUMN_NAMES" "TEXT" "string"
< column "TAG_DATABASE" "TEXT" "string"
< column "TAG_SCHEMA" "TEXT" "string"
< column "TAG_NAME" "TEXT" "string"
< column "POLICY_STATUS" "TEXT" "string"
> exec
| DROP DATABASE "Omni restored"
< ok - -
> exec
| DROP DATABASE "OMNI_DUMP"
< ok - -
