-- pin: driver snowflake:10.44.101 sha256:cf1763077b9417053bf6b822532d55eaff4ff21199cb3d89c5801ed0883ece12 2026-12-17

== TestDump driver#1
> query
| SELECT GET_DDL('DATABASE', '"OMNI_RECORD"', TRUE)
< result
< column "GET_DDL('DATABASE', '\"OMNI_RECORD\"', TRUE)" "TEXT" "string"
< row
: string
| create or replace database OMNI_RECORD;
|
| create or replace schema OMNI_RECORD.APP;
|
| create or replace TABLE OMNI_RECORD.APP.FACTS (
| 	ID NUMBER(38,0) NOT NULL,
| 	LOOKUP_ID NUMBER(38,0),
| 	AMOUNT NUMBER(12,2),
| 	FLAG BOOLEAN,
| 	SEEN TIMESTAMP_NTZ(3),
| 	NOTES VARCHAR(80),
| 	constraint FACTS_PK primary key (ID),
| 	constraint FACTS_FK foreign key (LOOKUP_ID) references OMNI_RECORD.PUBLIC.LOOKUP(ID)
| );
| create or replace view OMNI_RECORD.APP.RECENT(
| 	ID,
| 	AMOUNT
| ) as SELECT ID, AMOUNT FROM APP.FACTS WHERE SEEN > '2026-01-01';
| create or replace stream OMNI_RECORD.APP.FACTS_STREAM on table FACTS;
| create or replace task OMNI_RECORD.APP.FACTS_TASK
| 	warehouse=OMNI_WH
| 	schedule='60 MINUTE'
| 	as INSERT INTO APP.FACTS (ID) SELECT 1;
| create or replace schema OMNI_RECORD.PUBLIC;
|
| create or replace TABLE OMNI_RECORD.PUBLIC.LOOKUP (
| 	ID NUMBER(38,0) NOT NULL,
| 	LABEL VARCHAR(20) NOT NULL DEFAULT 'x' COMMENT 'a column comment',
| 	constraint LOOKUP_PK primary key (ID)
| )COMMENT='a synced comment'
| ;
