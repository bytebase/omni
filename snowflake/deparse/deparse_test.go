package deparse

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
)

func TestSplit(t *testing.T) {
	kinds := func(script string) (kinds []string) {
		for _, s := range Split("my db", script) {
			kinds = append(kinds, s.Kind+"|"+s.Schema+"|"+s.Name+s.Arguments)
		}
		return kinds
	}
	for _, tc := range []struct {
		name, script string
		want         []string
	}{
		{"kinds", `create or replace transient database "my db";
create or replace schema "my db"."a.b";
create or replace SECURE VIEW "my db"."a.b"."say ""hi""" as select 1;
CREATE OR REPLACE PROCEDURE "my db"."a.b".P("X" NUMBER(38,0), "Y" VARCHAR)
RETURNS VARCHAR AS 'begin return 1; end';
alter schema "my db"."a.b" set tag "my db".PUBLIC.T='v';
alter database "my db" set tag "my db".PUBLIC.T='v';`, []string{
			"TRANSIENT DATABASE||", "SCHEMA|a.b|", `SECURE VIEW|a.b|say "hi"`,
			`PROCEDURE|a.b|P("X" NUMBER(38,0), "Y" VARCHAR)`, "ALTER SCHEMA|a.b|", "ALTER DATABASE||",
		}},
		// parser.Split reads the column as the start of a block.
		{"columns named as blocks are", `create or replace TABLE "my db".S.T (
	BEGIN DATE,
	DECLARE DATE
);
create or replace TABLE "my db".S.U (A DATE);`, []string{"TABLE|S|T", "TABLE|S|U"}},
		{"a semicolon in a comment", `create or replace view "my db".S.V as select 1 -- one;
create or replace view "my db".S.W as select 2 // two;
`, []string{"VIEW|S|V", "VIEW|S|W"}},
		{"a scripting body", `create or replace task "my db".S.T
	as declare x int; begin
if (1 = 1) then select 1; end if;
create or replace table "my db".S.X (A int);
end;
create or replace task "my db".S.U
	as begin select 1; end -- done;
create or replace view "my db".S.V as select 1 as begin;
create or replace view "my db".S.W as select 1;`, []string{"TASK|S|T", "TASK|S|U", "VIEW|S|V", "VIEW|S|W"}},
		{"a statement of no known object", `create or replace view "my db".S.V as select 1;
create or replace gizmo;
vacuum everything;`, []string{"VIEW|S|V", "|S|", "|S|"}},
		{"nothing", " \n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Equal(t, tc.want, kinds(tc.script)) })
	}
}

// TestSplitKeepsTheText holds each statement to its own text, without the
// semicolon that ended it.
func TestSplitKeepsTheText(t *testing.T) {
	statements := Split("D", "create or replace view D.S.V as select ';' -- a;\ncreate or replace gizmo /* ; */ x;\n;")
	require.Len(t, statements, 2)
	require.Equal(t, "create or replace view D.S.V as select ';' -- a", statements[0].Text)
	require.Equal(t, "create or replace gizmo /* ; */ x", statements[1].Text)
}

func TestUnqualify(t *testing.T) {
	for _, tc := range []struct{ name, database, in, want string }{
		{"names", "D", "create view D.S.V as select D.S.T.A, D.S.F(1) from D.S.T join d.s.u", "create view S.V as select S.T.A, S.F(1) from S.T join s.u"},
		{"PUBLIC left out", "D", "create view D.S.V as select * from D..T", "create view S.V as select * from PUBLIC.T"},
		{"a star", "D", "create view D.S.V as select D.S.T.* from D.S.T", "create view S.V as select S.T.* from S.T"},
		{"strings and comments", "D", "create view D.S.V as select 'D.S.T', $$D.S.T$$, X'41' /* D.S.T */ from D.S.T -- D.S.T", "create view S.V as select 'D.S.T', $$D.S.T$$, X'41' /* D.S.T */ from S.T -- D.S.T"},
		{"a quoted database", `my "db"`, `create view "my ""db""".S.V as select * from "my ""db""".S."t" , "MY ""DB""".S.T`, `create view S.V as select * from S."t" , "MY ""DB""".S.T`},
		{"another database", "D", "create view D.S.V as select * from OTHER.D.T, D2.S.T", "create view S.V as select * from OTHER.D.T, D2.S.T"},
		// A schema, an alias or a variant can have the database's name.
		{"what only looks like the database", "D", "create view D.S.V as select D.T.A, D.A, T.V:D.S.T, D.SEQ.NEXTVAL from D.T, S.D", "create view S.V as select D.T.A, D.A, T.V:D.S.T, D.SEQ.NEXTVAL from D.T, S.D"},
		{"a sequence", "D", "create table D.S.T (A int default D.S.SEQ.NEXTVAL)", "create table S.T (A int default S.SEQ.NEXTVAL)"},
		{"a literal that holds a name", "D", "create task D.S.T when SYSTEM$STREAM_HAS_DATA('D.S.STR') as select 'D.S.STR', * from identifier('D.S.T')", "create task S.T when SYSTEM$STREAM_HAS_DATA('S.STR') as select 'D.S.STR', * from identifier('S.T')"},
		{"a stage and a file format", "D", "create pipe D.S.P as copy into D.S.T from @D.S.STG/D.S.T file_format = (format_name = D.S.CSV)", "create pipe S.P as copy into S.T from @S.STG/D.S.T file_format = (format_name = S.CSV)"},
		{"a table's stage", "D", "create pipe D.S.P as copy into D.S.T from (select $1 from @D.S.%T/D.S.T)", "create pipe S.P as copy into S.T from (select $1 from @S.%T/D.S.T)"},
		{"a stage in a literal", "D", "create streamlit D.S.A from '@D.S.STG/D.S.T' main_file = '@D.S.STG'", "create streamlit S.A from '@S.STG/D.S.T' main_file = '@D.S.STG'"},
		{"a routine's files", "D", "create function D.S.F() returns int language python imports = ('@D.S.STG/a.py', '@D.S.STG/b.py') handler = 'a.f' as '@D.S.STG'", "create function S.F() returns int language python imports = ('@S.STG/a.py', '@S.STG/b.py') handler = 'a.f' as '@D.S.STG'"},
		{"a block a task runs", "D", "create task D.S.T as execute immediate 'begin insert into D.S.U values (''D.S.U''); end'", "create task S.T as execute immediate 'begin insert into S.U values (''D.S.U''); end'"},
		{"a statement the parser does not know", "D", "create gizmo D.S.G over D.S.T with 'D.S.T'", "create gizmo S.G over S.T with 'D.S.T'"},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Equal(t, tc.want, unqualify(tc.database, tc.in, false).text) })
	}
}

func TestUnqualifyARoutineBody(t *testing.T) {
	render := func(definition string) string { return newObject("D", "PROCEDURE", "S", "P", definition).stmt }
	require.Equal(t,
		`create procedure S.P() returns int language sql as 'begin -- D.S.T
let c := ''D.S.T''''s''; delete from S.T; return 1; end'`,
		render(`create or replace procedure D.S.P() returns int language sql as 'begin -- D.S.T
let c := ''D.S.T''''s''; delete from D.S.T; return 1; end'`))
	require.Equal(t, `create procedure S.P() returns int as $$ select * from S.T $$`,
		render(`create or replace procedure D.S.P() returns int as $$ select * from D.S.T $$`))
	// Another language's text is not SQL, whatever it holds.
	const python = `procedure S.P() returns int language python handler='run' as 'session.sql("select * from D.S.T")'`
	require.Equal(t, "create "+python, render("create or replace "+strings.Replace(python, " S.P", " D.S.P", 1)))
}

func definition(t *testing.T, db *metadatapb.DatabaseSchemaMetadata) string {
	t.Helper()
	text, err := DatabaseDefinition(db)
	require.NoError(t, err)
	return text
}

func TestDatabaseDefinitionOrders(t *testing.T) {
	const s, public = "create or replace schema D.S", "create or replace schema D.PUBLIC"
	got := definition(t, &metadatapb.DatabaseSchemaMetadata{Name: "D", Schemas: []*metadatapb.SchemaMetadata{
		{Name: "PUBLIC", Definition: public},
		{
			Name: "S", Definition: s,
			Tables: []*metadatapb.TableMetadata{
				{Name: "A", CreateOptions: "create or replace TABLE D.S.A (\n\tID INT WITH MASKING POLICY D.S.MASK DEFAULT D.S.F(1),\n\tconstraint X foreign key (ID) references D.S.B(ID),\n\tprimary key (ID)\n)"},
				{Name: "B", CreateOptions: "create or replace TABLE D.S.B (\n\tID INT,\n\tforeign key (ID) references D.S.A(ID)\n)"},
				{Name: "C", CreateOptions: "create or replace HYBRID TABLE D.S.C (\n\tID INT,\n\tforeign key (ID) references D.S.H(ID)\n)"},
				{Name: "H", CreateOptions: "create or replace HYBRID TABLE D.S.H (\n\tID INT primary key\n)"},
				{Name: "MAPPING", CreateOptions: "create or replace TABLE D.S.MAPPING (\n\tID INT\n)"},
			},
			Views: []*metadatapb.ViewMetadata{
				{Name: "A_VIEW", Definition: "create or replace view D.S.A_VIEW as select * from Z_VIEW"},
				{Name: "Z_VIEW", Definition: "create or replace view D.S.Z_VIEW as select * from D.S.A"},
			},
			Functions: []*metadatapb.FunctionMetadata{
				{Name: "F", Definition: "create or replace function D.S.F(X INT) returns INT as 'D.S.G(X)'"},
				{Name: "G", Definition: "create or replace function D.S.G(X INT) returns INT as 'X'"},
			},
			OtherObjects: []*metadatapb.ObjectMetadata{
				{Type: "MASKING POLICY", Name: "MASK", Definition: "create or replace masking policy D.S.MASK as (V INT) returns INT -> case when exists (select 1 from D.S.MAPPING) then V end"},
			},
		},
	}})
	require.Equal(t, `create schema S;
create TABLE S.MAPPING (
	ID INT
);
create masking policy S.MASK as (V INT) returns INT -> case when exists (select 1 from S.MAPPING) then V end;
create function S.G(X INT) returns INT as 'X';
create function S.F(X INT) returns INT as 'S.G(X)';
create TABLE S.A (
	ID INT WITH MASKING POLICY S.MASK DEFAULT S.F(1),
	primary key (ID)
);
create TABLE S.B (
	ID INT
);
create HYBRID TABLE S.H (
	ID INT primary key
);
create HYBRID TABLE S.C (
	ID INT,
	foreign key (ID) references S.H(ID)
);
create view S.Z_VIEW as select * from S.A;
create view S.A_VIEW as select * from Z_VIEW;
alter table S.A add constraint X foreign key (ID) references S.B(ID);
alter table S.B add foreign key (ID) references S.A(ID);
`, got)
}

// TestDatabaseDefinitionCompletesAStream holds a stream to what GET_DDL leaves
// out: it states the source's name alone, and no comment.
func TestDatabaseDefinitionCompletesAStream(t *testing.T) {
	for _, tc := range []struct {
		stream *metadatapb.StreamMetadata
		want   string
	}{
		{&metadatapb.StreamMetadata{Definition: "create or replace stream D.S.X on table T append_only = true", TableName: `D."o s"."t.1"`, Comment: `it's \\`}, `create stream S.X on table "o s"."t.1" append_only = true comment = 'it''s \\\\'`},
		{&metadatapb.StreamMetadata{Definition: "create or replace stream D.S.X on external table T insert_only = true", TableName: "D.A.T"}, "create stream S.X on external table A.T insert_only = true"},
		{&metadatapb.StreamMetadata{Definition: "create or replace stream D.S.X on directory(@STG)", TableName: "D.A.STG"}, "create stream S.X on directory(@A.STG)"},
		{&metadatapb.StreamMetadata{Definition: "create or replace stream D.S.X on view V", TableName: "OTHER.A.V"}, "create stream S.X on view OTHER.A.V"},
		{&metadatapb.StreamMetadata{Definition: "create or replace stream D.S.X on table T", TableName: "No privilege or table dropped"}, "create stream S.X on table T"},
		{&metadatapb.StreamMetadata{Definition: "-- not here", TableName: "D.A.T", Comment: "c"}, "-- not here"},
	} {
		tc.stream.Name = "X"
		want := tc.want + ";\n"
		if strings.HasPrefix(want, "--") {
			want = tc.want + "\n"
		}
		require.Equal(t, "create schema S;\n"+want, definition(t, &metadatapb.DatabaseSchemaMetadata{Name: "D", Schemas: []*metadatapb.SchemaMetadata{
			{Name: "S", Definition: "create schema D.S", Streams: []*metadatapb.StreamMetadata{tc.stream}},
		}}))
	}
}

// TestDatabaseDefinitionAltersWhatIsThere writes what is set on the PUBLIC
// schema, on a schema and on the database, which the dump does not create or
// has created.
func TestDatabaseDefinitionAltersWhatIsThere(t *testing.T) {
	require.Equal(t, `alter schema PUBLIC enable managed access;
alter schema PUBLIC set COMMENT='of D.PUBLIC';
create tag PUBLIC.T;
execute immediate 'begin
	let name := ''"'' || replace(current_database(), ''"'', ''""'') || ''"'';
	alter database identifier(:name) set tag PUBLIC.T=''it''''s'';
end';
alter schema PUBLIC set tag PUBLIC.T='v';
`, definition(t, &metadatapb.DatabaseSchemaMetadata{
		Name:         "D",
		OtherObjects: []*metadatapb.ObjectMetadata{{Type: "ALTER DATABASE", Definition: "alter database D set tag D.PUBLIC.T='it''s'"}},
		Schemas: []*metadatapb.SchemaMetadata{{
			Name: "PUBLIC", Definition: "create or replace schema D.PUBLIC with managed access COMMENT='of D.PUBLIC'",
			OtherObjects: []*metadatapb.ObjectMetadata{
				{Type: "TAG", Name: "T", Definition: "create or replace tag D.PUBLIC.T"},
				{Type: "ALTER SCHEMA", Definition: "alter schema D.PUBLIC set tag D.PUBLIC.T='v'"},
			},
		}},
	}))
}

// TestDatabaseDefinitionOrdersTasks writes a root before the tasks that follow
// it, the one that finalizes the graph included.
func TestDatabaseDefinitionOrdersTasks(t *testing.T) {
	require.Equal(t, `create schema S;
create task S.ROOT as select 1;
create task S.A_LAST finalize=S.ROOT as select 1;
create task S.M after S.ROOT as select 1;
create task S.B after S.M as select 1;
`, definition(t, &metadatapb.DatabaseSchemaMetadata{Name: "D", Schemas: []*metadatapb.SchemaMetadata{{
		Name: "S", Definition: "create schema D.S",
		Tasks: []*metadatapb.TaskMetadata{
			{Name: "A_LAST", Definition: "create or replace task D.S.A_LAST finalize=D.S.ROOT as select 1"},
			{Name: "B", Definition: "create or replace task D.S.B after D.S.M as select 1"},
			{Name: "M", Definition: "create or replace task D.S.M after D.S.ROOT as select 1"},
			{Name: "ROOT", Definition: "create or replace task D.S.ROOT as select 1"},
		},
	}}}))
}

// TestSplitForeignKeysAfterAClusteringKey reads the table's own list, not the
// first one.
func TestSplitForeignKeysAfterAClusteringKey(t *testing.T) {
	create, foreignKeys := splitForeignKeys("create TABLE S.T cluster by (A, B)(\n\tA INT,\n\tforeign key (A) references S.U(A)\n) WITH TAG (S.G='x')")
	require.Equal(t, "create TABLE S.T cluster by (A, B)(\n\tA INT\n) WITH TAG (S.G='x')", create)
	require.Equal(t, []string{"foreign key (A) references S.U(A)"}, foreignKeys)
}

// TestDatabaseDefinitionLosesNoCycle renders objects that read each other,
// which the server does not allow.
func TestDatabaseDefinitionLosesNoCycle(t *testing.T) {
	got := definition(t, &metadatapb.DatabaseSchemaMetadata{Name: "D", Schemas: []*metadatapb.SchemaMetadata{{
		Name: "S", Definition: "create or replace schema D.S",
		Views: []*metadatapb.ViewMetadata{
			{Name: "V", Definition: "create view D.S.V as select * from D.S.W"},
			{Name: "W", Definition: "create view D.S.W as select * from D.S.V"},
		},
	}}})
	require.Contains(t, got, "create view S.V ")
	require.Contains(t, got, "create view S.W ")
}

func TestDatabaseDefinitionOfNarrowedMetadata(t *testing.T) {
	require.Equal(t, "create schema S;\ncreate view S.KEPT as select 1;\n", definition(t, &metadatapb.DatabaseSchemaMetadata{
		Name:         "D",
		OtherObjects: []*metadatapb.ObjectMetadata{{SkipDump: true}},
		Schemas: []*metadatapb.SchemaMetadata{
			{Name: "SKIPPED", SkipDump: true, Tables: []*metadatapb.TableMetadata{{Name: "T"}}},
			{
				Name: "S", Definition: "create or replace schema D.S",
				Tables:            []*metadatapb.TableMetadata{{Name: "T", SkipDump: true}},
				ExternalTables:    []*metadatapb.ExternalTableMetadata{{Name: "E", SkipDump: true}},
				Views:             []*metadatapb.ViewMetadata{{Name: "V", SkipDump: true}, {Name: "KEPT", Definition: "create view D.S.KEPT as select 1"}},
				MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "M", SkipDump: true}},
				Sequences:         []*metadatapb.SequenceMetadata{{Name: "Q", SkipDump: true}},
				Functions:         []*metadatapb.FunctionMetadata{{Name: "F", SkipDump: true}},
				Procedures:        []*metadatapb.ProcedureMetadata{{Name: "P", SkipDump: true}},
				OtherObjects:      []*metadatapb.ObjectMetadata{{Type: "TAG", Name: "G", SkipDump: true}},
			},
		},
	}))
}

func TestDatabaseDefinitionWithoutAStatement(t *testing.T) {
	for _, tc := range []struct {
		schema *metadatapb.SchemaMetadata
		want   string
	}{
		{&metadatapb.SchemaMetadata{Name: "s"}, `schema "s"`},
		{&metadatapb.SchemaMetadata{Name: "S", Definition: "x", Tables: []*metadatapb.TableMetadata{{Name: "t"}}}, `table S."t"`},
		{&metadatapb.SchemaMetadata{Name: "S", Definition: "x", ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "T"}}}, "external table S.T"},
		{&metadatapb.SchemaMetadata{Name: "S", Definition: "x", Views: []*metadatapb.ViewMetadata{{Name: "V"}}}, "view S.V"},
		{&metadatapb.SchemaMetadata{Name: "S", Definition: "x", Streams: []*metadatapb.StreamMetadata{{Name: "SELECT"}}}, `stream S."SELECT"`},
		{&metadatapb.SchemaMetadata{Name: "S", Definition: "x", Tasks: []*metadatapb.TaskMetadata{{Name: "T"}}}, "task S.T"},
		{&metadatapb.SchemaMetadata{Name: "S", Definition: "x", OtherObjects: []*metadatapb.ObjectMetadata{{Type: "FILE FORMAT", Name: "F"}}}, "file format S.F"},
	} {
		_, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "D", Schemas: []*metadatapb.SchemaMetadata{tc.schema}})
		require.EqualError(t, err, tc.want+": its statement is not in the metadata")
	}
}
