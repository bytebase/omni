create schema APP;

create TABLE APP.FACTS (
	ID NUMBER(38,0) NOT NULL,
	LOOKUP_ID NUMBER(38,0),
	AMOUNT NUMBER(12,2),
	FLAG BOOLEAN,
	SEEN TIMESTAMP_NTZ(3),
	NOTES VARCHAR(80),
	constraint FACTS_PK primary key (ID),
	constraint FACTS_FK foreign key (LOOKUP_ID) references OMNI_RECORD.PUBLIC.LOOKUP(ID)
);
create view APP.RECENT(
	ID,
	AMOUNT
) as SELECT ID, AMOUNT FROM APP.FACTS WHERE SEEN > '2026-01-01';
create stream APP.FACTS_STREAM on table FACTS;
create task APP.FACTS_TASK
	warehouse=OMNI_WH
	schedule='60 MINUTE'
	as INSERT INTO APP.FACTS (ID) SELECT 1;
create TABLE PUBLIC.LOOKUP (
	ID NUMBER(38,0) NOT NULL,
	LABEL VARCHAR(20) NOT NULL DEFAULT 'x' COMMENT 'a column comment',
	constraint LOOKUP_PK primary key (ID)
)COMMENT='a synced comment'
;
