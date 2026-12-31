create schema A_APP;
create schema A_SET;
create transient schema Z_BASE;
create schema "mixed Case" with managed access;
create type Z_BASE.Z_AGE
	AS NUMBER(3,0);
create type "mixed Case"."my type"
	AS VARCHAR(5)
	COMMENT='quoted';
create tag Z_BASE.Z_TAG
	ALLOWED_VALUES 'a', 'b'
	COMMENT='a tag';
create file format A_APP.A_JSON
	TYPE='JSON'
	DATE_FORMAT='AUTO'
	TIME_FORMAT='AUTO'
	TIMESTAMP_FORMAT='AUTO'
	BINARY_FORMAT='HEX'
	TRIM_SPACE=FALSE
	NULL_IF=('a\\b', 'c')
	COMPRESSION='AUTO'
	ENABLE_OCTAL=FALSE
	ALLOW_DUPLICATE=FALSE
	STRIP_OUTER_ARRAY=TRUE
	STRIP_NULL_VALUES=FALSE
	IGNORE_UTF8_ERRORS=FALSE
	REPLACE_INVALID_CHARACTERS=FALSE
	SKIP_BYTE_ORDER_MARK=TRUE
	MULTI_LINE=TRUE;
create file format A_APP.A_PARQUET
	TYPE='PARQUET'
	TRIM_SPACE=FALSE
	NULL_IF=()
	COMPRESSION='AUTO'
	BINARY_AS_TEXT=TRUE
	REPLACE_INVALID_CHARACTERS=FALSE
	USE_LOGICAL_TYPE=FALSE
	USE_VECTORIZED_SCANNER=FALSE;
create file format A_APP.A_XML
	TYPE='XML'
	COMPRESSION='AUTO'
	IGNORE_UTF8_ERRORS=FALSE
	PRESERVE_SPACE=FALSE
	STRIP_OUTER_ELEMENT=FALSE
	DISABLE_SNOWFLAKE_DATA=FALSE
	DISABLE_AUTO_CONVERT=FALSE
	REPLACE_INVALID_CHARACTERS=FALSE
	SKIP_BYTE_ORDER_MARK=TRUE;
create file format Z_BASE.Z_CSV
	TYPE='CSV'
	RECORD_DELIMITER='
'
	FIELD_DELIMITER='|'
	SKIP_HEADER=1
	PARSE_HEADER=FALSE
	DATE_FORMAT='AUTO'
	TIME_FORMAT='AUTO'
	TIMESTAMP_FORMAT='AUTO'
	BINARY_FORMAT='HEX'
	ESCAPE='NONE'
	ESCAPE_UNENCLOSED_FIELD='\\'
	TRIM_SPACE=FALSE
	FIELD_OPTIONALLY_ENCLOSED_BY='NONE'
	NULL_IF=('\\N')
	COMPRESSION='AUTO'
	ERROR_ON_COLUMN_COUNT_MISMATCH=TRUE
	VALIDATE_UTF8=TRUE
	SKIP_BLANK_LINES=FALSE
	REPLACE_INVALID_CHARACTERS=FALSE
	EMPTY_FIELD_AS_NULL=TRUE
	SKIP_BYTE_ORDER_MARK=TRUE
	ENCODING='UTF8'
	MULTI_LINE=TRUE
	COMMENT='pipes';
create stage A_APP.A_EMPTY
	FILE_FORMAT=(NULL_IF=(''));
create stage A_APP.A_JSON_FILES
	FILE_FORMAT=(TYPE='JSON' NULL_IF=() STRIP_OUTER_ARRAY=TRUE)
	COPY_OPTIONS=(SIZE_LIMIT=100);
create stage A_APP.A_LISTS
	FILE_FORMAT=(NULL_IF=('a, b', 'c]', '\\N'));
create stage A_APP.A_NAMED
	FILE_FORMAT=(FORMAT_NAME='Z_BASE.Z_CSV');
create stage PUBLIC.Z_BUCKET
	URL='s3://snowflake-docs/'
	COMMENT='a public bucket';
create stage PUBLIC.Z_FILES
	DIRECTORY=(ENABLE=TRUE);
create stage PUBLIC.Z_STAGE
	COMMENT='files';
create stage Z_BASE.A_OPTIONS
	ENCRYPTION=(TYPE='SNOWFLAKE_SSE')
	DIRECTORY=(ENABLE=TRUE)
	FILE_FORMAT=(FIELD_DELIMITER='\t' SKIP_HEADER=2 NULL_IF=('', 'x''y'))
	COPY_OPTIONS=(ON_ERROR='CONTINUE');
create sequence Z_BASE.Z_IDS start with 10 increment by 5 order COMMENT='ids';
create sequence "mixed Case"."my seq" start with 1 increment by 1 noorder;
create authentication policy Z_BASE.Z_AUTHENTICATION AUTHENTICATION_METHODS=('ALL') CLIENT_TYPES=('ALL') CLIENT_POLICY=() SECURITY_INTEGRATIONS=('ALL') MFA_ENROLLMENT=REQUIRED_PASSWORD_ONLY MFA_POLICY=(ENFORCE_MFA_ON_EXTERNAL_AUTHENTICATION='NONE',ALLOWED_METHODS=('ALL')) PAT_POLICY=(DEFAULT_EXPIRY_IN_DAYS=15,REQUIRE_ROLE_RESTRICTION_FOR_PERSON_USERS=false,NETWORK_POLICY_EVALUATION=ENFORCED_REQUIRED,REQUIRE_ROLE_RESTRICTION_FOR_SERVICE_USERS=true,MAX_EXPIRY_IN_DAYS=365,BLOCKED_ROLES_LIST=()) WORKLOAD_IDENTITY_POLICY=(ALLOWED_AWS_PARTITIONS=('ALL'),ALLOWED_OIDC_ISSUERS=('ALL'),ALLOWED_PROVIDERS=('ALL'),ALLOWED_AZURE_ISSUERS=('ALL'),ALLOWED_AWS_ACCOUNTS=('ALL')) COMMENT='any';
create backup policy Z_BASE.Z_BACKUP
	SCHEDULE='1440 MINUTE'
	EXPIRE_AFTER_DAYS=7
	COMMENT='weekly';
create feature policy Z_BASE.Z_FEATURE BLOCKED_OBJECT_TYPES_FOR_CREATION=();
create storage lifecycle policy Z_BASE.Z_LIFECYCLE as (A NUMBER(38,0)) 
returns BOOLEAN ->
A > 1;
create packages policy Z_BASE.Z_PACKAGES
	LANGUAGE PYTHON
	ALLOWLIST=('numpy','pandas==1.2.*')
	BLOCKLIST=('x')
	COMMENT='few';
create password policy Z_BASE.Z_PASSWORD PASSWORD_MIN_LENGTH=12 PASSWORD_MAX_LENGTH=256 PASSWORD_MIN_UPPER_CASE_CHARS=1 PASSWORD_MIN_LOWER_CASE_CHARS=1 PASSWORD_MIN_NUMERIC_CHARS=1 PASSWORD_MIN_SPECIAL_CHARS=0 PASSWORD_MIN_AGE_DAYS=0 PASSWORD_MAX_AGE_DAYS=90 PASSWORD_MAX_RETRIES=5 PASSWORD_LOCKOUT_TIME_MINS=15 PASSWORD_HISTORY=5 COMMENT='long';
create session policy Z_BASE.Z_SESSION SESSION_IDLE_TIMEOUT_MINS=30 SESSION_UI_IDLE_TIMEOUT_MINS=1080 SESSION_MAX_LIFESPAN_MINS=0 SESSION_UI_MAX_LIFESPAN_MINS=0 ALLOWED_SECONDARY_ROLES=('ALL') BLOCKED_SECONDARY_ROLES=() AGENT_RESTRICTED_SESSION_SCOPE=NULL;
CREATE FUNCTION A_APP.A_CHAIN("X" VARCHAR)
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS '1';
CREATE FUNCTION A_APP.A_CHAIN("X" BOOLEAN)
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'A_APP.A_CHAIN(X::VARCHAR)';
CREATE FUNCTION A_APP.A_CHAIN("X" NUMBER(38,0), "Y" BOOLEAN)
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'A_APP.A_CHAIN(TRUE)';
CREATE FUNCTION A_APP.A_CHAIN("X" NUMBER(38,0))
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'SELECT A_APP.A_CHAIN(X, TRUE)';
CREATE FUNCTION A_APP.A_OVERLOAD("X" NUMBER(38,0))
RETURNS VARCHAR
LANGUAGE SQL
AS 'X::VARCHAR';
CREATE FUNCTION A_APP.A_OVERLOAD("X" BOOLEAN)
RETURNS VARCHAR
LANGUAGE SQL
AS 'A_APP.A_OVERLOAD(1)';
create table A_APP.A_CHILD (
	ID NUMBER(38,0) not null default Z_BASE.Z_IDS.NEXTVAL comment 'a column comment',
	PARENT_ID NUMBER(38,0),
	SELF_ID NUMBER(38,0),
	REGION TEXT(20),
	AMOUNT NUMBER(12,2) default 1.5,
	AGE Z_BASE.Z_AGE,
	FLAG BOOLEAN,
	SEEN TIMESTAMP_NTZ(3) default CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3)),
	DATA VARIANT,
	constraint A_CHILD_PK primary key (ID),
	constraint A_CHILD_UK unique (PARENT_ID, REGION)
)
CLUSTER BY (REGION)
CHANGE_TRACKING=TRUE
COMMENT='reads the parent';
create view A_APP.Z_VIEW (
	ID,
	REGION,
	AMOUNT
)
COMMENT='the first view'
as SELECT ID, REGION, AMOUNT FROM A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
;
create view A_APP.A_VIEW (
	ID,
	REGION
)
as SELECT V.ID, A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
CREATE SECURE FUNCTION A_APP.A_ROWS()
RETURNS TABLE ("ID" NUMBER(38,0))
LANGUAGE SQL
AS 'SELECT ID FROM A_APP.A_VIEW';
create view A_APP.A_SHARED (
	N
)
as SELECT 1 AS N;
CREATE FUNCTION A_APP.Z_COUNT()
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'SELECT COUNT(*) FROM A_APP.A_SHARED';
CREATE FUNCTION A_APP.A_SHARED()
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'A_APP.Z_COUNT()';
CREATE AGGREGATE FUNCTION A_APP.A_SUM("X" NUMBER(38,0))
RETURNS NUMBER(38,0)
LANGUAGE PYTHON
RUNTIME_VERSION = '3.11'
HANDLER = 'Sum'
AS '
class Sum:
    """OMNI_DUMP.A_APP.A_CHILD"""
    def __init__(self): self.sum = 0
    @property
    def aggregate_state(self): return self.sum
    def accumulate(self, x): self.sum += x
    def merge(self, other): self.sum += other
    def finish(self): return self.sum
';
CREATE FUNCTION A_APP.Z_ONCE("X" NUMBER(38,0))
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'X';
CREATE FUNCTION A_APP.A_TWICE("X" NUMBER(38,0))
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'A_APP.Z_ONCE(X) * 2';
CREATE FUNCTION A_APP.A_TWICE("X" VARCHAR, "Y" VARCHAR DEFAULT 'y')
RETURNS VARCHAR
LANGUAGE JAVASCRIPT
AS 'return X + Y + "OMNI_DUMP.A_APP";';
create transient table Z_BASE.Z_MAPPING (
	ROLE_NAME TEXT(80),
	REGION TEXT(20)
)
CHANGE_TRACKING=TRUE;
CREATE FUNCTION Z_BASE.Z_ALLOWED("R" VARCHAR)
RETURNS BOOLEAN
LANGUAGE SQL
COMMENT='reads a table'
AS ' EXISTS (SELECT 1 FROM Z_BASE.Z_MAPPING M WHERE M.REGION = R AND ''OMNI_DUMP.Z_BASE.Z_MAPPING'' <> '''') ';
CREATE FUNCTION "mixed Case"."f (n"("p, q" "mixed Case"."my type", "D" DATE DEFAULT '2026-01-01')
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS '1';
CREATE PROCEDURE A_APP.A_CLEAN("DAYS" NUMBER(38,0))
RETURNS VARCHAR
LANGUAGE SQL
EXECUTE AS CALLER
AS '
BEGIN
  -- from OMNI_DUMP.A_APP.A_CHILD;
  DELETE FROM A_APP.A_CHILD WHERE AMOUNT < :DAYS AND REGION <> ''OMNI_DUMP.A_APP.A_CHILD'';
  RETURN ''done'';
END;
';
CREATE PROCEDURE A_APP.A_OUT("X" NUMBER(38,0), "OUT" OUT VARCHAR)
RETURNS VARCHAR
LANGUAGE SQL
EXECUTE AS OWNER
AS 'BEGIN "OUT" := X; RETURN 1; END';
create table A_APP.A_AUTO (
	ID NUMBER(38,0)
)
CLUSTER BY AUTO;
create external table A_APP.A_BARE
LOCATION=@PUBLIC.Z_BUCKET/none/
refresh_on_create=false
auto_refresh=false
file_format=(TYPE=JSON NULL_IF=());
create dynamic table A_APP.A_CLUSTERED (
	"a b" comment 'it''s',
	REGION
)
CLUSTER BY (REGION)
DATA_RETENTION_TIME_IN_DAYS=0
target_lag = '7 days'
refresh_mode = FULL
initialize = ON_SCHEDULE
warehouse = OMNI_WH
COMMENT='x as y'
as WITH Q AS (SELECT ID, REGION FROM A_APP.A_CHILD) SELECT ID, REGION FROM Q -- OMNI_DUMP.A_APP.A_CHILD;
;
create table A_APP.A_COUNTED (
	FLAG BOOLEAN
)
CHANGE_TRACKING=TRUE;
create transient table Z_BASE."Parent" (
	ID NUMBER(38,0) not null autoincrement start 1 increment 1 order,
	BORN DATE,
	"say ""hi""" TEXT(20) collate 'en-ci',
	LAST_CHILD NUMBER(38,0),
	constraint "Parent_PK" primary key (ID)
)
CHANGE_TRACKING=TRUE
COMMENT='it''s OMNI_DUMP.Z_BASE."Parent"; -- not a comment';
create dynamic table A_APP.A_DYNAMIC (
	ID
)
target_lag = '7 days'
refresh_mode = AUTO
initialize = ON_SCHEDULE
warehouse = OMNI_WH
as SELECT ID FROM Z_BASE."Parent";
create dynamic iceberg table A_APP.A_DYNAMIC_ICEBERG (
	ID
)
target_lag = '7 days'
refresh_mode = AUTO
initialize = ON_SCHEDULE
warehouse = OMNI_WH
external_volume = 'SNOWFLAKE_MANAGED'
catalog = 'SNOWFLAKE'
ICEBERG_VERSION = 2
as SELECT ID::INT AS ID FROM Z_BASE."Parent";
create event table A_APP.A_EVENTS
CHANGE_TRACKING=TRUE;
create external table A_APP.A_EXTERNAL (
	C TEXT(16777216) as (CAST(GET(VALUE, 'c1') AS VARCHAR))
)
LOCATION=@PUBLIC.Z_BUCKET/none/
refresh_on_create=false
auto_refresh=false
file_format=Z_BASE.Z_CSV;
create external table A_APP.A_FILED (
	C NUMBER(38,0) as (TO_NUMBER(GET(VALUE, 'c1')))
)
LOCATION=@PUBLIC.Z_BUCKET/none/
refresh_on_create=false
auto_refresh=false
file_format=Z_BASE.Z_CSV;
create transient dynamic table A_APP.A_FROZEN (
	ID
)
target_lag = 'DOWNSTREAM'
refresh_mode = AUTO
initialize = ON_SCHEDULE
warehouse = OMNI_WH
initialization_warehouse = OMNI_WH
FROZEN WHERE (ID < 0)
as SELECT ID FROM Z_BASE."Parent";
create dynamic table A_APP.A_GROUPED (
	REGION,
	N
)
target_lag = '7 days'
refresh_mode = AUTO
initialize = ON_SCHEDULE
warehouse = OMNI_WH
as SELECT REGION, COUNT(*) AS N FROM A_APP.A_CHILD GROUP BY REGION;
create hybrid table A_APP.Z_HYBRID (
	ID NUMBER(38,0) not null,
	NOTE TEXT(10),
	"a, b" NUMBER(38,0),
	C NUMBER(38,0),
	D NUMBER(38,0),
	primary key (ID),
	unique (D),
	index NOTE_IDX (NOTE),
	index "i 2" ("a, b", C) include (D)
);
create hybrid table A_APP.A_HYBRID (
	ID NUMBER(38,0) not null,
	Z_ID NUMBER(38,0),
	primary key (ID),
	foreign key (Z_ID) references A_APP.Z_HYBRID (ID)
);
create iceberg table A_APP.A_ICEBERG (
	ID INT
)
EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
ICEBERG_VERSION = 2
CATALOG = 'SNOWFLAKE';
create interactive table A_APP.A_INTERACTIVE (
	ID NUMBER(38,0)
)
CLUSTER BY (ID);
create table A_APP.A_INTERVALS (
	Y INTERVAL YEAR(9) TO MONTH,
	D INTERVAL DAY(3) TO SECOND(2),
	S INTERVAL SECOND(4,1),
	YE INTERVAL YEAR(3)
);
create table A_APP.A_KEYS (
	A NUMBER(38,0),
	B NUMBER(38,0) not null,
	C NUMBER(38,0),
	"d e" NUMBER(38,0),
	primary key (B) rely,
	constraint A_NAMED unique (B, A) rely comment 'a key',
	unique (A),
	unique (C, "d e"),
	check (B < 10),
	constraint A_CHECK check (A > 0)
);
create iceberg table A_APP.A_LAKE (
	ID INT,
	"o p" OBJECT("a b" INT NOT NULL, "D e" ARRAY(LONG), F OBJECT("g,h" STRING)) not null,
	M MAP(STRING, INT),
	"select" INT default 1
)
CLUSTER BY (ID)
EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
ICEBERG_VERSION = 3
CATALOG = 'SNOWFLAKE';
create table A_APP.A_NESTED (
	O OBJECT("a b" NUMBER(38,0), "it""s, x" VARCHAR(3), LOW ARRAY(NUMBER(5,2))),
	A ARRAY("mixed Case"."my type"),
	M MAP(NUMBER(38,0), OBJECT(X TIME(3), F FLOAT, D DATE)),
	V VECTOR(INT, 4),
	NO_KEYS OBJECT(),
	LISTED ARRAY(OBJECT()),
	ANY_KEYS ARRAY(OBJECT)
);
create table A_APP.A_OPTIONS (
	ID NUMBER(38,0),
	S TEXT(16777216)
)
CLUSTER BY (ID, SUBSTR(S, 1, 2))
DATA_RETENTION_TIME_IN_DAYS=0
CHANGE_TRACKING=TRUE
ENABLE_SCHEMA_EVOLUTION=TRUE
ROW_TIMESTAMP=TRUE
ERROR_LOGGING=TRUE;
create external table A_APP.A_PARTITIONED (
	P TEXT(16777216) as (SPLIT_PART(METADATA$FILENAME, '/', 1)),
	C TEXT(16777216) as (CAST(GET(VALUE, 'c1') AS VARCHAR))
)
PARTITION BY (P)
LOCATION=@PUBLIC.Z_BUCKET/
refresh_on_create=false
auto_refresh=false
pattern='.*[.]csvx'
file_format=(TYPE=CSV SKIP_HEADER=1)
COMMENT='partitioned';
create interactive table A_APP.A_REFRESHED (
	ID comment 'one'
)
CLUSTER BY (ID)
target_lag = '7 days'
warehouse = OMNI_WH
COMMENT='refreshed'
as SELECT ID FROM Z_BASE."Parent";
create table A_APP.A_SELECTED (
	V VECTOR(FLOAT, 3),
	A ARRAY(NUMBER(38,0)),
	M MAP(VARCHAR(16777216), NUMBER(38,0)),
	O OBJECT(X NUMBER(38,0), Y VARCHAR(16777216)),
	SA ARRAY,
	T TIME(3),
	B BINARY(10)
);
create interactive table A_APP.Z_SERVED (
	ID NUMBER(38,0) not null,
	O OBJECT("a b" NUMBER(38,0), X VARCHAR(3)) not null,
	S TEXT(16777216) default 'x' comment 'a letter',
	primary key (ID)
)
CLUSTER BY (ID)
DATA_RETENTION_TIME_IN_DAYS=0
COMMENT='served';
create interactive table A_APP.A_SERVED (
	ID NUMBER(38,0),
	foreign key (ID) references A_APP.Z_SERVED (ID)
)
CLUSTER BY (ID);
create table A_APP.A_TAGGED (
	ONLY_ONE NUMBER(38,0)
);
create transient table A_APP.A_TRANSIENT (
	WORD TEXT(16777216)
)
CHANGE_TRACKING=TRUE;
create dynamic table A_APP.A_TYPED (
	ID NUMBER(5,0) not null comment 'short',
	REGION,
	AMOUNT TEXT(40) collate 'en-ci'
)
target_lag = '7 days'
refresh_mode = AUTO
initialize = ON_SCHEDULE
warehouse = OMNI_WH
REQUIRE USER
as SELECT ID, REGION, AMOUNT::VARCHAR FROM A_APP.A_CHILD;
create dynamic iceberg table A_APP.A_TYPED_LAKE (
	ID INT not null
)
PARTITION BY (ID)
target_lag = '7 days'
refresh_mode = AUTO
initialize = ON_SCHEDULE
warehouse = OMNI_WH
external_volume = 'SNOWFLAKE_MANAGED'
catalog = 'SNOWFLAKE'
ICEBERG_VERSION = 2
as SELECT ID::INT AS ID FROM Z_BASE."Parent";
create interactive table A_APP.A_TYPED_SERVED (
	ID NUMBER(5,0),
	R
)
CLUSTER BY (ID)
target_lag = '7 days'
warehouse = OMNI_WH
as SELECT ID, REGION FROM A_APP.A_CHILD;
create table A_APP.A_TYPES (
	V VECTOR(FLOAT, 3),
	A ARRAY(NUMBER(38,0)),
	M MAP(VARCHAR(16777216), NUMBER(38,0)),
	O OBJECT(X NUMBER(38,0), Y VARCHAR(16777216)),
	SA ARRAY,
	SO OBJECT,
	B BINARY(10),
	T TIME(3),
	C TEXT(3),
	F FLOAT,
	G GEOGRAPHY,
	GM GEOMETRY,
	L TIMESTAMP_LTZ(6),
	TZ TIMESTAMP_TZ,
	D DECFLOAT,
	U UUID,
	S TEXT(16777216) default 'it''s.NEXTVAL',
	N NUMBER(5,0) default -3,
	MINE "mixed Case"."my type",
	VC NUMBER(10,2) as (CAST(F AS NUMBER(10,2))) comment 'virtual',
	Q NUMBER(38,0) default "mixed Case"."my seq".NEXTVAL,
	K NUMBER(38,0) autoincrement start 5 increment 2 noorder
);
create dynamic table A_APP.A_UNSCHEDULED (
	ID
)
refresh_mode = AUTO
initialize = ON_SCHEDULE
warehouse = OMNI_WH
scheduler = DISABLE
as SELECT ID FROM Z_BASE."Parent";
create external table A_APP.A_USER_PARTITIONED (
	P TEXT(16777216) as (CAST(GET(PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION), 'P') AS VARCHAR))
)
PARTITION BY (P)
LOCATION=@PUBLIC.Z_BUCKET/none/
file_format=(TYPE=PARQUET NULL_IF=())
partition_type=USER_SPECIFIED;
create table A_APP.NEXTVAL (
	ID NUMBER(38,0)
)
CHANGE_TRACKING=TRUE;
create external table A_APP.Z_FILED (
	"c d" NUMBER(38,0) as (TO_NUMBER(GET(VALUE, 'c1'))) not null,
	S TEXT(3) as (CAST(GET(VALUE, 'c2') AS VARCHAR(3))),
	constraint Z_FILED_KEY primary key ("c d"),
	unique (S)
)
LOCATION=@PUBLIC.Z_BUCKET/none/
refresh_on_create=false
auto_refresh=false
file_format=(TYPE=CSV FIELD_DELIMITER='\t' NULL_IF=('', 'x''y'));
create iceberg table A_APP.Z_LAKE (
	ID INT not null,
	L LONG,
	D DECIMAL(12, 2),
	S STRING not null comment 'it''s',
	T TIMESTAMP_NTZ(6),
	primary key (ID),
	constraint Z_ONCE unique (S),
	check (ID > 0),
	constraint Z_SOME check (S <> 'x, y)')
)
DATA_RETENTION_TIME_IN_DAYS=0
ENABLE_SCHEMA_EVOLUTION=TRUE
ERROR_LOGGING=TRUE
PARTITION BY (S, BUCKET(4, ID), DAY(T))
EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
ICEBERG_VERSION = 2
CATALOG = 'SNOWFLAKE'
COMMENT='a lake';
create table A_SET.A_COLLATED (
	S TEXT(16777216) collate 'en-ci'
);
create table "mixed Case"."t.1" (
	"a b" NUMBER(38,0)
)
CHANGE_TRACKING=TRUE;
create view A_APP.A_CTE (
	N
)
as WITH Z_CTE AS (SELECT 1 AS N) SELECT Z_CTE.* FROM Z_CTE;
create recursive view A_APP.A_RECURSIVE (
	N
)
as SELECT 1 UNION ALL SELECT N + 1 FROM A_RECURSIVE WHERE N < 3;
create secure view A_APP.A_RENAMED (
	"as"
)
CHANGE_TRACKING=TRUE
COMMENT='x as y'
as WITH Q AS (SELECT ID AS I FROM A_APP."NEXTVAL") SELECT I AS "as" FROM Q;
create secure view A_APP.A_SECURE (
	ONE comment 'first'
)
as SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */
;
create semantic view A_APP.A_SEMANTIC
	tables (
		CHILD as A_APP.A_CHILD primary key (ID)
	)
	facts (
		CHILD.AMT as AMOUNT
	)
	dimensions (
		CHILD.REG as REGION
	)
	metrics (
		CHILD.TOTAL as SUM(CHILD.AMT)
	);
create view A_APP.A_STREAMED (
	FLAG
)
CHANGE_TRACKING=TRUE
as SELECT FLAG FROM A_APP.A_COUNTED;
create view A_APP.Z_CTE (
	N
)
as SELECT * FROM A_APP.A_CTE;
create stream A_APP.A_DYNAMIC_STREAM on dynamic table A_APP.A_DYNAMIC;
create stream A_APP.A_EVENT_STREAM on table A_APP.A_EVENTS append_only = true;
create stream A_APP.A_EXTERNAL_STREAM on external table A_APP.A_EXTERNAL insert_only = true;
create stream A_APP.A_FAR_STREAM on table Z_BASE.Z_MAPPING append_only = true COMMENT='of another schema';
create stream A_APP.A_QUOTED_STREAM on table "mixed Case"."t.1" COMMENT='it''s \\ "quoted"';
create stream A_APP.A_STAGE_STREAM on stage PUBLIC.Z_FILES;
create stream A_APP.A_STREAM on table A_APP.A_TRANSIENT;
create stream A_APP.A_VIEW_STREAM on view A_APP.A_STREAMED;
create agent A_APP.A_AGENT
comment='answers'
from specification
$$
instructions:
  response: "Read OMNI_DUMP.A_APP.A_CHILD"
$$;
create alert A_APP.A_ALERT
	WAREHOUSE=OMNI_WH
	SCHEDULE='60 MINUTE'
	IF (EXISTS (
SELECT 1 FROM A_APP.A_VIEW
))
	THEN
CALL A_APP.A_CLEAN(2);
create pipe A_APP.A_COMMENTED
	COMMENT='patterned'
	AS COPY INTO A_APP.A_TRANSIENT FROM @PUBLIC.Z_STAGE PATTERN = '.*x';
create contact A_APP.A_MAILED
	EMAIL_DISTRIBUTION_LIST='a@example.com';
create pipe A_APP.A_PIPE
	AS COPY INTO Z_BASE.Z_MAPPING FROM @PUBLIC.Z_STAGE/in FILE_FORMAT = (FORMAT_NAME = 'Z_BASE.Z_CSV');
create contact Z_BASE.Z_CONTACT
	COMMENT='a contact';
create task A_APP.Z_ROOT
	warehouse=OMNI_WH
	schedule='60 MINUTE'
	when SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
	as INSERT INTO Z_BASE.Z_MAPPING SELECT 'x', WORD FROM A_APP.A_STREAM;
create task A_APP.A_LEAF
 WITH TAG (Z_BASE.Z_TAG='a')
	warehouse=OMNI_WH
	COMMENT='after the root'
	after A_APP.Z_ROOT
	as BEGIN
  CALL A_APP.A_CLEAN(1);
  INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
END;
create task A_APP.A_JOIN
	warehouse=OMNI_WH
	after A_APP.A_LEAF, A_APP.Z_ROOT
	when SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
	as SELECT 1;
create task A_APP.A_LAST
	warehouse=OMNI_WH
	finalize=A_APP.Z_ROOT
	as SELECT 1;
create task "mixed Case"."a task"
	warehouse=OMNI_WH
	schedule='USING CRON 0 0 * * * UTC'
	config='{"a":1}'
	SUSPEND_TASK_AFTER_NUM_FAILURES=3
	TIMEZONE='UTC'
	USER_TASK_TIMEOUT_MS=100000
	allow_overlapping_execution=true
	COMMENT='it''s \\\\ "quoted"'
	as SELECT 1;
create task "mixed Case"."a leaf"
	warehouse=OMNI_WH
	after "mixed Case"."a task"
	as SELECT 'a;b';
alter table A_APP.A_CLUSTERED add primary key ("a b");
alter schema A_APP set COMMENT='reads Z_BASE; OMNI_DUMP.Z_BASE.PARENT';
alter schema A_APP SET TAG Z_BASE.Z_TAG='a';
alter table A_APP.A_CHILD add constraint A_CHILD_FK foreign key (PARENT_ID) references Z_BASE."Parent" (ID);
alter table A_APP.A_CHILD add constraint A_CHILD_SELF foreign key (SELF_ID) references A_APP.A_CHILD (ID);
alter table A_APP.A_CHILD SET TAG Z_BASE.Z_TAG='b';
alter table A_APP.A_CHILD modify column REGION SET TAG Z_BASE.Z_TAG='a';
alter table A_APP.A_CLUSTERED modify column "a b" SET TAG Z_BASE.Z_TAG='b';
alter table A_APP.A_DYNAMIC SET TAG Z_BASE.Z_TAG='a';
alter table A_APP.A_DYNAMIC_ICEBERG SET TAG Z_BASE.Z_TAG='a';
alter table A_APP.A_KEYS add constraint A_FAR foreign key (A) references Z_BASE."Parent" (ID) rely;
alter table A_APP.A_KEYS add foreign key (C) references A_APP.A_KEYS (B);
alter iceberg table A_APP.A_LAKE add constraint A_LAKE_KEY foreign key (ID) references A_APP.Z_LAKE (ID);
alter table A_APP.A_TAGGED SET TAG Z_BASE.Z_TAG='b';
alter table A_APP.A_TAGGED modify column ONLY_ONE SET TAG Z_BASE.Z_TAG='a';
alter iceberg table A_APP.Z_LAKE SET TAG Z_BASE.Z_TAG='a';
alter iceberg table A_APP.Z_LAKE modify column ID SET TAG Z_BASE.Z_TAG='b';
alter table A_APP.Z_SERVED modify column S SET TAG Z_BASE.Z_TAG='a';
alter table A_APP.A_EXTERNAL SET TAG Z_BASE.Z_TAG='a';
alter table A_APP.A_FILED add foreign key (C) references A_APP.Z_FILED ("c d");
alter table A_APP.Z_FILED modify column S SET TAG Z_BASE.Z_TAG='b';
alter view A_APP.A_RENAMED SET TAG Z_BASE.Z_TAG='a';
alter view A_APP.A_RENAMED modify column "as" SET TAG Z_BASE.Z_TAG='b';
alter function A_APP.A_TWICE(NUMBER) SET TAG Z_BASE.Z_TAG='a';
alter procedure A_APP.A_CLEAN(NUMBER) SET TAG Z_BASE.Z_TAG='a';
alter stream A_APP.A_STREAM SET TAG Z_BASE.Z_TAG='a';
alter alert A_APP.A_ALERT SET TAG Z_BASE.Z_TAG='a';
alter pipe A_APP.A_PIPE SET TAG Z_BASE.Z_TAG='a';
alter schema A_SET set DATA_RETENTION_TIME_IN_DAYS=0 DEFAULT_DDL_COLLATION='en-ci';
alter schema PUBLIC set COMMENT='the default schema';
alter stage PUBLIC.Z_STAGE SET TAG Z_BASE.Z_TAG='a';
alter schema Z_BASE set DATA_RETENTION_TIME_IN_DAYS=0;
alter table Z_BASE."Parent" add constraint "Parent_FK" foreign key (LAST_CHILD) references A_APP.A_CHILD (ID);
alter type Z_BASE.Z_AGE SET TAG Z_BASE.Z_TAG='a';
alter schema "mixed Case" set COMMENT='managed';
alter function "mixed Case"."f (n"("mixed Case"."my type", DATE) SET TAG Z_BASE.Z_TAG='a';
execute immediate 'begin
	let name := ''"'' || replace(current_database(), ''"'', ''""'') || ''"'';
	alter database identifier(:name) SET TAG Z_BASE.Z_TAG=''b'';
end';
