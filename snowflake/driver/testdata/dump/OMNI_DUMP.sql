create schema A_APP COMMENT='reads Z_BASE; OMNI_DUMP.Z_BASE.PARENT';
alter schema PUBLIC set COMMENT='the default schema';
create transient schema Z_BASE;
create schema "mixed Case" with managed access COMMENT='managed';
create TYPE Z_BASE.Z_AGE as NUMBER(3,0);
create tag Z_BASE.Z_TAG  allowed_values  'a' , 'b' COMMENT='a tag';
CREATE FILE FORMAT Z_BASE.Z_CSV
	FIELD_DELIMITER = '|'
	SKIP_HEADER = 1
COMMENT='pipes';
create sequence Z_BASE.Z_IDS start with 10 increment by 5 order;
create authentication policy Z_BASE.Z_AUTHENTICATION AUTHENTICATION_METHODS=('ALL') CLIENT_TYPES=('ALL') CLIENT_POLICY=() SECURITY_INTEGRATIONS=('ALL') MFA_ENROLLMENT=REQUIRED_PASSWORD_ONLY MFA_POLICY=(ENFORCE_MFA_ON_EXTERNAL_AUTHENTICATION='NONE',ALLOWED_METHODS=('ALL')) PAT_POLICY=(DEFAULT_EXPIRY_IN_DAYS=15,REQUIRE_ROLE_RESTRICTION_FOR_PERSON_USERS=false,NETWORK_POLICY_EVALUATION=ENFORCED_REQUIRED,REQUIRE_ROLE_RESTRICTION_FOR_SERVICE_USERS=true,MAX_EXPIRY_IN_DAYS=365,BLOCKED_ROLES_LIST=()) WORKLOAD_IDENTITY_POLICY=(ALLOWED_AWS_PARTITIONS=('ALL'),ALLOWED_OIDC_ISSUERS=('ALL'),ALLOWED_PROVIDERS=('ALL'),ALLOWED_AZURE_ISSUERS=('ALL'),ALLOWED_AWS_ACCOUNTS=('ALL')) COMMENT='any';
create password policy Z_BASE.Z_PASSWORD PASSWORD_MIN_LENGTH=12 PASSWORD_MAX_LENGTH=256 PASSWORD_MIN_UPPER_CASE_CHARS=1 PASSWORD_MIN_LOWER_CASE_CHARS=1 PASSWORD_MIN_NUMERIC_CHARS=1 PASSWORD_MIN_SPECIAL_CHARS=0 PASSWORD_MIN_AGE_DAYS=0 PASSWORD_MAX_AGE_DAYS=90 PASSWORD_MAX_RETRIES=5 PASSWORD_LOCKOUT_TIME_MINS=15 PASSWORD_HISTORY=5 COMMENT='long';
create session policy Z_BASE.Z_SESSION SESSION_IDLE_TIMEOUT_MINS=30 SESSION_UI_IDLE_TIMEOUT_MINS=1080 SESSION_MAX_LIFESPAN_MINS=0 SESSION_UI_MAX_LIFESPAN_MINS=0 ALLOWED_SECONDARY_ROLES=('ALL') BLOCKED_SECONDARY_ROLES=() AGENT_RESTRICTED_SESSION_SCOPE=NULL;
create TABLE A_APP.A_CHILD cluster by (REGION)(
	ID NUMBER(38,0) NOT NULL DEFAULT Z_BASE.Z_IDS.NEXTVAL COMMENT 'a column comment',
	PARENT_ID NUMBER(38,0),
	SELF_ID NUMBER(38,0),
	REGION VARCHAR(20) WITH TAG (Z_BASE.Z_TAG='a'),
	AMOUNT NUMBER(12,2) DEFAULT 1.5,
	AGE Z_BASE.Z_AGE,
	FLAG BOOLEAN,
	SEEN TIMESTAMP_NTZ(3) DEFAULT CAST(CURRENT_TIMESTAMP() AS TIMESTAMP_NTZ(3)),
	DATA VARIANT,
	constraint A_CHILD_UK unique (PARENT_ID, REGION),
	constraint A_CHILD_PK primary key (ID)
) WITH TAG (Z_BASE.Z_TAG='b')
COMMENT='reads the parent';
create view A_APP.Z_VIEW(
	ID,
	REGION,
	AMOUNT
) COMMENT='the first view'
 as SELECT ID, REGION, AMOUNT FROM A_APP.A_CHILD WHERE SEEN > '2026-01-01' -- OMNI_DUMP.A_APP.A_CHILD;
;
create view A_APP.A_VIEW(
	ID,
	REGION
) as SELECT V.ID, A_APP.Z_VIEW.REGION FROM Z_VIEW V JOIN A_APP.Z_VIEW ON V.ID = Z_VIEW.ID;
CREATE SECURE FUNCTION A_APP.A_ROWS()
RETURNS TABLE ("ID" NUMBER(38,0))
LANGUAGE SQL
AS 'SELECT ID FROM A_APP.A_VIEW';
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
CREATE FUNCTION A_APP.A_TWICE("X" VARCHAR, "Y" VARCHAR DEFAULT 'y')
RETURNS VARCHAR
LANGUAGE JAVASCRIPT
AS 'return X + Y + "OMNI_DUMP.A_APP";';
CREATE FUNCTION A_APP.Z_ONCE("X" NUMBER(38,0))
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'X';
CREATE FUNCTION A_APP.A_TWICE("X" NUMBER(38,0))
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'A_APP.Z_ONCE(X) * 2';
create TRANSIENT TABLE Z_BASE.Z_MAPPING (
	ROLE_NAME VARCHAR(80),
	REGION VARCHAR(20)
);
CREATE FUNCTION Z_BASE.Z_ALLOWED("R" VARCHAR)
RETURNS BOOLEAN
LANGUAGE SQL
COMMENT='reads a table'
AS ' EXISTS (SELECT 1 FROM Z_BASE.Z_MAPPING M WHERE M.REGION = R AND ''OMNI_DUMP.Z_BASE.Z_MAPPING'' <> '''') ';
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
create TABLE A_APP.A_COUNTED (
	FLAG BOOLEAN
);
create TRANSIENT TABLE Z_BASE."Parent" (
	ID NUMBER(38,0) NOT NULL autoincrement start 1 increment 1 order,
	BORN DATE,
	"say ""hi""" VARCHAR(20) COLLATE 'en-ci',
	LAST_CHILD NUMBER(38,0),
	constraint "Parent_PK" primary key (ID)
)COMMENT='it''s OMNI_DUMP.Z_BASE.\"Parent\"; -- not a comment';
create dynamic table A_APP.A_DYNAMIC(
	ID
) target_lag = '7 days' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH
 as SELECT ID FROM Z_BASE."Parent";
create event table A_APP.A_EVENTS;
create external table A_APP.A_EXTERNAL(
	C VARCHAR(16777216) AS (CAST(GET(VALUE, 'c1') AS VARCHAR)))
location=@PUBLIC.Z_BUCKET/none/
refresh_on_create=false
auto_refresh=false
file_format=Z_BASE.Z_CSV;
create HYBRID TABLE A_APP.Z_HYBRID (
	ID NUMBER(38,0) NOT NULL,
	NOTE VARCHAR(10),
	primary key (ID),
	index NOTE_IDX(NOTE)
);
create HYBRID TABLE A_APP.A_HYBRID (
	ID NUMBER(38,0) NOT NULL,
	Z_ID NUMBER(38,0),
	primary key (ID),
	foreign key (Z_ID) references A_APP.Z_HYBRID(ID)
);
create ICEBERG TABLE A_APP.A_ICEBERG (
	ID INT
)
 EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
 ICEBERG_VERSION = 2
 CATALOG = 'SNOWFLAKE';
create INTERACTIVE TABLE A_APP.A_INTERACTIVE cluster by (ID)(
	ID NUMBER(38,0)
);
create TRANSIENT TABLE A_APP.A_TRANSIENT (
	WORD VARCHAR(16777216)
);
create TABLE "mixed Case"."t.1" (
	"a b" NUMBER(38,0)
);
create secure view A_APP.A_SECURE(
	ONE COMMENT 'first'
) as SELECT 'OMNI_DUMP.A_APP.A_VIEW; ' FROM A_APP.A_VIEW /* OMNI_DUMP.A_APP.A_VIEW; */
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
create view A_APP.A_STREAMED(
	FLAG
) as SELECT FLAG FROM A_APP.A_COUNTED;
create stream A_APP.A_DYNAMIC_STREAM on dynamic table A_APP.A_DYNAMIC;
create stream A_APP.A_EVENT_STREAM on table A_APP.A_EVENTS append_only = true;
create stream A_APP.A_EXTERNAL_STREAM on external table A_APP.A_EXTERNAL insert_only = true;
create stream A_APP.A_FAR_STREAM on table Z_BASE.Z_MAPPING append_only = true comment = 'of another schema';
create stream A_APP.A_QUOTED_STREAM on table "mixed Case"."t.1" comment = 'it''s \\ "quoted"';
create stream A_APP.A_STAGE_STREAM on directory(@PUBLIC.Z_FILES);
create stream A_APP.A_STREAM on table A_APP.A_TRANSIENT;
create stream A_APP.A_VIEW_STREAM on view A_APP.A_STREAMED;
execute immediate 'begin
	let name := ''"'' || replace(current_database(), ''"'', ''""'') || ''"'';
	alter database identifier(:name) set tag Z_BASE.Z_TAG=''b'';
end';
alter schema A_APP set tag Z_BASE.Z_TAG='a';
create agent A_APP.A_AGENT
comment='answers'
from specification
$$
instructions:
  response: "Read OMNI_DUMP.A_APP.A_CHILD"
$$;
create alert A_APP.A_ALERT
	warehouse=OMNI_WH
	schedule='60 MINUTE'
	if (exists(
		SELECT 1 FROM A_APP.A_VIEW
	))
	then
	CALL A_APP.A_CLEAN(2);
create pipe A_APP.A_PIPE auto_ingest=false as COPY INTO Z_BASE.Z_MAPPING FROM @PUBLIC.Z_STAGE/in FILE_FORMAT = (FORMAT_NAME = 'Z_BASE.Z_CSV');
create contact Z_BASE.Z_CONTACT COMMENT='a contact';
create task A_APP.Z_ROOT
	warehouse=OMNI_WH
	schedule='60 MINUTE'
	when SYSTEM$STREAM_HAS_DATA('A_APP.A_STREAM')
	as INSERT INTO Z_BASE.Z_MAPPING SELECT 'x', WORD FROM A_APP.A_STREAM;
create task A_APP.A_LAST
	warehouse=OMNI_WH
	finalize=A_APP.Z_ROOT
	as SELECT 1;
create task A_APP.A_LEAF
	warehouse=OMNI_WH
	COMMENT='after the root'
	after A_APP.Z_ROOT
	as BEGIN
  CALL A_APP.A_CLEAN(1);
  INSERT INTO A_APP.A_TRANSIENT VALUES ('OMNI_DUMP.A_APP; ');
END;
alter table A_APP.A_CHILD add constraint A_CHILD_FK foreign key (PARENT_ID) references Z_BASE."Parent"(ID);
alter table A_APP.A_CHILD add constraint A_CHILD_SELF foreign key (SELF_ID) references A_APP.A_CHILD(ID);
alter table Z_BASE."Parent" add constraint "Parent_FK" foreign key (LAST_CHILD) references A_APP.A_CHILD(ID);
