package driver

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/snowflakedb/gosnowflake/v2"
	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/deparse"
)

// script is a GET_DDL answer written by hand. TestDumpRestores holds the split
// to answers recorded from an account.
const script = `create or replace database SRC;

create or replace schema SRC.APP;

create or replace TABLE SRC.APP.ORDERS (
	BEGIN DATE,
	PARENT NUMBER(38,0) DEFAULT SRC.APP.IDS.NEXTVAL,
	constraint ORDERS_FK foreign key (PARENT) references SRC.PUBLIC."Parent"(ID)
);
create or replace view SRC.APP.ACTIVE(
	BEGIN
) as select BEGIN, 'SRC.APP.ORDERS;' from SRC.APP.ORDERS -- SRC.APP.ORDERS;
create or replace view SRC.APP.A_FIRST as select SRC.APP.ACTIVE.* from SRC..OUTER_VIEW, SRC.APP.ACTIVE;
create or replace sequence SRC.APP.IDS start with 1 increment by 1 noorder;
CREATE OR REPLACE FUNCTION SRC.APP.TOTAL("X" NUMBER(38,0))
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'select max(PARENT) + X from SRC.APP.ORDERS where NOTE <> ''SRC.APP.ORDERS'' ';
CREATE OR REPLACE FUNCTION SRC.APP.JS()
RETURNS VARCHAR
LANGUAGE JAVASCRIPT
AS 'return "SRC.APP.ORDERS";';
CREATE OR REPLACE FILE FORMAT SRC.APP.CSV
	TYPE = csv
;
create or replace widget SRC.APP.GADGET with whatever (1;2) follows;
create or replace task SRC.APP.A_CHILD
	after SRC.APP.ROOT
	when SYSTEM$STREAM_HAS_DATA('SRC.APP.CHANGES')
	as begin
insert into SRC.APP.ORDERS select 1, 2;
create or replace table SRC.APP.SCRATCH (A int);
end;
create or replace task SRC.APP.ROOT
	schedule='60 MINUTE'
	as select 1;
create or replace stream SRC.APP.CHANGES on table ORDERS;
create or replace schema SRC.PUBLIC;

create or replace view SRC.PUBLIC.OUTER_VIEW as select 1 as A;
create or replace TABLE SRC.PUBLIC."Parent" (
	ID NUMBER(38,0) NOT NULL,
	constraint PARENT_PK primary key (ID)
)COMMENT='of SRC.PUBLIC.X'
;
`

func syncedScript() *metadatapb.DatabaseSchemaMetadata {
	db := &metadatapb.DatabaseSchemaMetadata{Name: "SRC", Schemas: []*metadatapb.SchemaMetadata{
		{
			Name:    "APP",
			Tables:  []*metadatapb.TableMetadata{{Name: "ORDERS"}},
			Views:   []*metadatapb.ViewMetadata{{Name: "ACTIVE"}, {Name: "A_FIRST"}},
			Streams: []*metadatapb.StreamMetadata{{Name: "CHANGES"}},
			Tasks:   []*metadatapb.TaskMetadata{{Name: "A_CHILD"}, {Name: "ROOT"}},
		},
		{
			Name:   "PUBLIC",
			Tables: []*metadatapb.TableMetadata{{Name: "Parent"}},
			Views:  []*metadatapb.ViewMetadata{{Name: "OUTER_VIEW"}},
		},
	}}
	assignStatements(db, deparse.Split("SRC", script), nil)
	return db
}

// TestDumpOfAScript dumps what a sync stores of the script: every statement, in
// an order that restores, without the database's name.
func TestDumpOfAScript(t *testing.T) {
	db := syncedScript()
	app := db.Schemas[0]
	require.Equal(t, "APP", app.Name)
	require.Equal(t, `TOTAL("X" NUMBER(38,0))`, app.Functions[1].Signature)
	require.Equal(t, []string{"FILE FORMAT", "WIDGET"}, []string{app.OtherObjects[0].Type, app.OtherObjects[1].Type})

	var out strings.Builder
	require.NoError(t, (*Driver)(nil).Dump(t.Context(), &out, db))
	require.Equal(t, `create schema APP;
CREATE FILE FORMAT APP.CSV
	TYPE = csv;
create sequence APP.IDS start with 1 increment by 1 noorder;
CREATE FUNCTION APP.JS()
RETURNS VARCHAR
LANGUAGE JAVASCRIPT
AS 'return "SRC.APP.ORDERS";';
create TABLE APP.ORDERS (
	BEGIN DATE,
	PARENT NUMBER(38,0) DEFAULT APP.IDS.NEXTVAL
);
CREATE FUNCTION APP.TOTAL("X" NUMBER(38,0))
RETURNS NUMBER(38,0)
LANGUAGE SQL
AS 'select max(PARENT) + X from APP.ORDERS where NOTE <> ''SRC.APP.ORDERS'' ';
create TABLE PUBLIC."Parent" (
	ID NUMBER(38,0) NOT NULL,
	constraint PARENT_PK primary key (ID)
)COMMENT='of SRC.PUBLIC.X';
create view APP.ACTIVE(
	BEGIN
) as select BEGIN, 'SRC.APP.ORDERS;' from APP.ORDERS -- SRC.APP.ORDERS
;
create view PUBLIC.OUTER_VIEW as select 1 as A;
create view APP.A_FIRST as select APP.ACTIVE.* from PUBLIC.OUTER_VIEW, APP.ACTIVE;
create stream APP.CHANGES on table ORDERS;
create widget APP.GADGET with whatever (1;2) follows;
create task APP.ROOT
	schedule='60 MINUTE'
	as select 1;
create task APP.A_CHILD
	after APP.ROOT
	when SYSTEM$STREAM_HAS_DATA('APP.CHANGES')
	as begin
insert into APP.ORDERS select 1, 2;
create or replace table APP.SCRATCH (A int);
end;
alter table APP.ORDERS add constraint ORDERS_FK foreign key (PARENT) references PUBLIC."Parent"(ID);
`, out.String())
}

// TestRefused tells an object the role may not read from a read that failed.
func TestRefused(t *testing.T) {
	answer := fmt.Errorf("wrapped: %w", &gosnowflake.SnowflakeError{Number: 2043, SQLState: "02000"})
	require.True(t, refused(answer, notVisible...))
	require.False(t, refused(answer, featureNotSupported))
	require.False(t, refused(errors.New("connection reset"), notVisible...))
	require.False(t, refused(nil, notVisible...))
}
