package deparse

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/ast"
)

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
		// An object can have the name of what reads a sequence.
		{"a table named as a sequence is read", "D", `create view D.S.V as select * from D.S."NEXTVAL"`, `create view S.V as select * from S."NEXTVAL"`},
		{"a stage named as a sequence is read", "D", `create pipe D.S.P as copy into D.S."NEXTVAL" from @D.S."NEXTVAL"`, `create pipe S.P as copy into S."NEXTVAL" from @S."NEXTVAL"`},
		{"a literal that holds a name", "D", "create task D.S.T when SYSTEM$STREAM_HAS_DATA('D.S.STR') as select 'D.S.STR', * from identifier('D.S.T')", "create task S.T when SYSTEM$STREAM_HAS_DATA('S.STR') as select 'D.S.STR', * from identifier('S.T')"},
		{"a stage and a file format", "D", "create pipe D.S.P as copy into D.S.T from @D.S.STG/D.S.T file_format = (format_name = D.S.CSV)", "create pipe S.P as copy into S.T from @S.STG/D.S.T file_format = (format_name = S.CSV)"},
		{"a table's stage", "D", "create pipe D.S.P as copy into D.S.T from (select $1 from @D.S.%T/D.S.T)", "create pipe S.P as copy into S.T from (select $1 from @S.%T/D.S.T)"},
		{"a view of a stage", "D", "create view D.S.V as select $1 from @D.S.STG/dt=1//D.S.T (file_format => 'D.S.CSV') q", "create view S.V as select $1 from @S.STG/dt=1//D.S.T (file_format => 'S.CSV') q"},
		{"a stage in a literal", "D", "create streamlit D.S.A from '@D.S.STG/D.S.T' main_file = '@D.S.STG'", "create streamlit S.A from '@S.STG/D.S.T' main_file = '@D.S.STG'"},
		{"a routine's files", "D", "create function D.S.F() returns int language python imports = ('@D.S.STG/a.py', '@D.S.STG/b.py') handler = 'a.f' as '@D.S.STG'", "create function S.F() returns int language python imports = ('@S.STG/a.py', '@S.STG/b.py') handler = 'a.f' as '@D.S.STG'"},
		{"options that take a name", "D", "create pipe D.S.P as copy into D.S.T from @D.S.STG file_format = (format_name = 'D.S.CSV')", "create pipe S.P as copy into S.T from @S.STG file_format = (format_name = 'S.CSV')"},
		{"an argument that takes a name", "D", "create view D.S.V as select * from table(infer_schema(location => '@D.S.STG', file_format => 'D.S.CSV'))", "create view S.V as select * from table(infer_schema(location => '@S.STG', file_format => 'S.CSV'))"},
		{"columns named as the options", "D", "create view D.S.V as select FILE_FORMAT = 'D.S.A' from D.S.T where FORMAT_NAME = 'D.S.CSV' and (T.ROOT_LOCATION = 'D.S.B')", "create view S.V as select FILE_FORMAT = 'D.S.A' from S.T where FORMAT_NAME = 'D.S.CSV' and (T.ROOT_LOCATION = 'D.S.B')"},
		{"columns named as the options in a block", "D", "create task D.S.T as begin let N := (select 1 from D.S.U where FORMAT_NAME = 'D.S.CSV'); if (N = 1) then delete from D.S.U where FILE_FORMAT = 'D.S.A'; end if; end", "create task S.T as begin let N := (select 1 from S.U where FORMAT_NAME = 'D.S.CSV'); if (N = 1) then delete from S.U where FILE_FORMAT = 'D.S.A'; end if; end"},
		{"options without parentheses", "D", "create streamlit D.S.A root_location = '@D.S.STG/D.S.T' main_file = 'a.py'", "create streamlit S.A root_location = '@S.STG/D.S.T' main_file = 'a.py'"},
		{"a format without parentheses", "D", "create pipe D.S.P as copy into D.S.T from @D.S.STG file_format = 'D.S.CSV'", "create pipe S.P as copy into S.T from @S.STG file_format = 'S.CSV'"},
		{"columns an update sets", "D", "create task D.S.T as update D.S.U set FILE_FORMAT = 'D.S.CSV', FORMAT_NAME = 'D.S.CSV'", "create task S.T as update S.U set FILE_FORMAT = 'D.S.CSV', FORMAT_NAME = 'D.S.CSV'"},
		{"a block a task runs", "D", "create task D.S.T as execute immediate 'begin insert into D.S.U values (''D.S.U''); end'", "create task S.T as execute immediate 'begin insert into S.U values (''D.S.U''); end'"},
		{"a statement the parser does not know", "D", "create gizmo D.S.G over D.S.T with 'D.S.T'", "create gizmo S.G over S.T with 'D.S.T'"},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Equal(t, tc.want, unqualify(tc.database, tc.in, false).text) })
	}
}

func TestUnqualifyARoutineBody(t *testing.T) {
	render := func(stmt string) string {
		d := &definition{database: &metadatapb.DatabaseSchemaMetadata{Name: "D"}}
		d.add("PROCEDURE", "S", "P", stmt)
		return d.objects[0].stmt
	}
	require.Equal(t,
		`create procedure S.P() returns int language sql as 'begin -- D.S.T
let c := ''D.S.T''''s''; delete from S.T; return 1; end'`,
		render(`create or replace procedure D.S.P() returns int language sql as 'begin -- D.S.T
let c := ''D.S.T''''s''; delete from D.S.T; return 1; end'`))
	require.Equal(t, `create procedure S.P() returns int as $$ select * from S.T $$`,
		render(`create or replace procedure D.S.P() returns int as $$ select * from D.S.T $$`))
	// A name can be the word of the clause.
	require.Equal(t, `create procedure S.LANGUAGE(LANGUAGE int) returns table (LANGUAGE int) language sql as 'select * from S.T'`,
		render(`create or replace procedure D.S.LANGUAGE(LANGUAGE int) returns table (LANGUAGE int) language sql as 'select * from D.S.T'`))
	// Another language's text is not SQL, whatever it holds.
	const python = `procedure S.P() returns int language python handler='run' as 'session.sql("select * from D.S.T")'`
	require.Equal(t, "create "+python, render("create or replace "+strings.Replace(python, " S.P", " D.S.P", 1)))
}

func render(t *testing.T, db *metadatapb.DatabaseSchemaMetadata) string {
	t.Helper()
	text, err := DatabaseDefinition(db)
	require.NoError(t, err)
	return text
}

func database(schemas ...*metadatapb.SchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	return &metadatapb.DatabaseSchemaMetadata{Name: "D", Schemas: schemas}
}

// standard is what the sync states of an object with nothing of Snowflake's own.
var standard = &metadatapb.SnowflakeMetadata{}

// TestDatabaseDefinitionOrders writes what an object reads before the object,
// and the foreign keys of two tables that reference each other after both.
func TestDatabaseDefinitionOrders(t *testing.T) {
	id := &metadatapb.ColumnMetadata{Name: "ID", Type: "NUMBER(38,0)", Nullable: true}
	require.Equal(t, `create schema S;
create table S.MAPPING (
	ID NUMBER(38,0)
);
create masking policy S.MASK as (V INT) returns INT -> case when exists (select 1 from S.MAPPING) then V end;
create function S.G(X INT) returns INT as 'X';
create function S.F(X INT) returns INT as 'S.G(X)';
create table S.A (
	ID NUMBER(38,0) default S.F(1)
);
create table S.B (
	ID NUMBER(38,0)
);
create hybrid table S.H (
	ID NUMBER(38,0)
);
create hybrid table S.C (
	ID NUMBER(38,0),
	foreign key (ID) references S.H (ID)
);
create view S.Z_VIEW
as select * from S.A;
create view S.A_VIEW
as select * from Z_VIEW;
alter table S.A add constraint X foreign key (ID) references S.B (ID);
alter table S.B add foreign key (ID) references S.A (ID);
`, render(t, database(&metadatapb.SchemaMetadata{Name: "PUBLIC"}, &metadatapb.SchemaMetadata{
		Name: "S",
		Tables: []*metadatapb.TableMetadata{
			{Name: "A", Snowflake: standard, Columns: []*metadatapb.ColumnMetadata{{Name: "ID", Type: "NUMBER(38,0)", Nullable: true, Default: "D.S.F(1)"}}, ForeignKeys: []*metadatapb.ForeignKeyMetadata{{Name: "X", Columns: []string{"ID"}, ReferencedSchema: "S", ReferencedTable: "B", ReferencedColumns: []string{"ID"}}}},
			{Name: "B", Snowflake: standard, Columns: []*metadatapb.ColumnMetadata{id}, ForeignKeys: []*metadatapb.ForeignKeyMetadata{{Name: "SYS_CONSTRAINT_1", Columns: []string{"ID"}, ReferencedSchema: "S", ReferencedTable: "A", ReferencedColumns: []string{"ID"}}}},
			{Name: "C", Snowflake: &metadatapb.SnowflakeMetadata{Kind: "HYBRID"}, Columns: []*metadatapb.ColumnMetadata{id}, ForeignKeys: []*metadatapb.ForeignKeyMetadata{{Columns: []string{"ID"}, ReferencedSchema: "S", ReferencedTable: "H", ReferencedColumns: []string{"ID"}}}},
			{Name: "H", Snowflake: &metadatapb.SnowflakeMetadata{Kind: "HYBRID"}, Columns: []*metadatapb.ColumnMetadata{id}},
			{Name: "MAPPING", Snowflake: standard, Columns: []*metadatapb.ColumnMetadata{id}},
		},
		Views: []*metadatapb.ViewMetadata{
			{Name: "A_VIEW", Definition: "select * from Z_VIEW"},
			{Name: "Z_VIEW", Definition: "select * from D.S.A"},
		},
		Functions: []*metadatapb.FunctionMetadata{
			{Name: "F", Definition: "create or replace function D.S.F(X INT) returns INT as 'D.S.G(X)'"},
			{Name: "G", Definition: "create or replace function D.S.G(X INT) returns INT as 'X'"},
		},
		OtherObjects: []*metadatapb.ObjectMetadata{
			{Type: "MASKING POLICY", Name: "MASK", Definition: "create or replace masking policy D.S.MASK as (V INT) returns INT -> case when exists (select 1 from D.S.MAPPING) then V end;"},
		},
	})))
}

// TestDatabaseDefinitionOrdersByWhatIsRead does not take a name for that of
// another object: a CTE hides an object, and a function and a view can have one
// name.
func TestDatabaseDefinitionOrdersByWhatIsRead(t *testing.T) {
	view := func(name, query string) *metadatapb.ViewMetadata {
		return &metadatapb.ViewMetadata{Name: name, Definition: query}
	}
	function := func(name, body string) *metadatapb.FunctionMetadata {
		return &metadatapb.FunctionMetadata{Name: name, Definition: "create function D.S." + name + "() returns int as '" + body + "'"}
	}
	for _, tc := range []struct {
		name   string
		schema *metadatapb.SchemaMetadata
		// first is created before second.
		first, second string
	}{
		{"a CTE", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{
			view("A", "with Z as (select 1 as N) select Z.* from Z"), view("Z", "select * from D.S.A"),
		}}, "view S.A", "view S.Z"},
		{"a CTE of a union", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{
			view("A", "with Z as (select 1 as N) select 1 as N union select 2 union select N from Z"), view("Z", "select * from D.S.A"),
		}}, "view S.A", "view S.Z"},
		{"a CTE that recurses", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{
			view("A", "with Z as (select 1 as N union all select N + 1 from Z where N < 3) select * from Z"), view("Z", "select * from D.S.A"),
		}}, "view S.A", "view S.Z"},
		{"a CTE before a parenthesis", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{
			view("A", "with Z as (select 1 as N) (select * from Z) union (select N from Z) order by 1"), view("Z", "select * from D.S.A"),
		}}, "view S.A", "view S.Z"},
		{"the view before a CTE of its name", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{
			view("A", "with B as (select * from Z), Z as (select 1 as N) select * from B"), view("Z", "select 1 as N"),
		}}, "view S.Z", "view S.A"},
		{"the view after the query of a CTE", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{
			view("A", "(with Z as (select 1 as N) select * from Z) union select * from Z"), view("Z", "select 1 as N"),
		}}, "view S.Z", "view S.A"},
		{"a qualified view beside a CTE", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{
			view("A", "with Z as (select 1 as N) select * from D.S.Z"), view("Z", "select 1 as N"),
		}}, "view S.Z", "view S.A"},
		{"an alias", &metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{
			view("A", "select Z.* from T as Z"), view("Z", "select * from D.S.A"),
		}}, "view S.A", "view S.Z"},
		{"a view named as a function", &metadatapb.SchemaMetadata{
			Views:     []*metadatapb.ViewMetadata{view("X", "select 1 as N")},
			Functions: []*metadatapb.FunctionMetadata{function("A", "select count(*) from D.S.X"), function("X", "D.S.A()")},
		}, "function S.A", "function S.X"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.schema.Name = "S"
			text := render(t, database(tc.schema))
			first, second := strings.Index(text, "create "+tc.first+"("), strings.Index(text, "create "+tc.second+"(")
			if first < 0 {
				first, second = strings.Index(text, "create "+tc.first+"\n"), strings.Index(text, "create "+tc.second+"\n")
			}
			require.True(t, first >= 0 && first < second, text)
		})
	}
}

// TestDatabaseDefinitionOrdersOverloads does not take the name a function
// creates for one it reads.
func TestDatabaseDefinitionOrdersOverloads(t *testing.T) {
	require.Equal(t, `create schema S;
create function S.F(X INT) returns INT as 'X';
create function S.F(X BOOLEAN) returns INT as 'S.F(1)';
create function S.Z() returns INT as 'S.F(TRUE)';
`, render(t, database(&metadatapb.SchemaMetadata{Name: "S", Functions: []*metadatapb.FunctionMetadata{
		{Name: "F", Definition: "create or replace function D.S.F(X BOOLEAN) returns INT as 'D.S.F(1)';"},
		{Name: "F", Definition: "create or replace function D.S.F(X INT) returns INT as 'X';"},
		{Name: "Z", Definition: "create or replace function D.S.Z() returns INT as 'D.S.F(TRUE)';"},
	}})))
}

// TestDatabaseDefinitionOrdersCalledOverloads puts the overload a call is of
// first, and not another of its name.
func TestDatabaseDefinitionOrdersCalledOverloads(t *testing.T) {
	// BOOLEAN calls VARCHAR and NUMBER calls BOOLEAN, each in its own way. A sync
	// lists them in the order of their types.
	for _, tc := range []struct{ name, boolean, number string }{
		{"literals", "D.S.F('x')", "D.S.F(TRUE)"},
		{"casts", "D.S.F(1::STRING)", "select D.S.F(cast(N as BOOLEAN)) from D.S.T"},
		{"an operator", "D.S.F(('x'))", "D.S.F(not N)"},
		{"names", "D.S.F(V => 'x')", "D.S.F(B => X)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := render(t, database(&metadatapb.SchemaMetadata{Name: "S", Functions: []*metadatapb.FunctionMetadata{
				{Name: "F", Definition: "create function D.S.F(B BOOLEAN) returns INT as $$ " + tc.boolean + " $$"},
				{Name: "F", Definition: "create function D.S.F(N NUMBER(38,0)) returns INT as $$ " + tc.number + " $$"},
				{Name: "F", Definition: "create function D.S.F(V VARCHAR, M INT default 1) returns INT as '1'"},
			}}))
			requireOrder(t, text, "S.F(V VARCHAR", "S.F(B BOOLEAN", "S.F(N NUMBER")
		})
	}
	t.Run("a parameter", func(t *testing.T) {
		text := render(t, database(&metadatapb.SchemaMetadata{Name: "S", Functions: []*metadatapb.FunctionMetadata{
			{Name: "F", Definition: `create function D.S.F("A" BOOLEAN, "B" VARCHAR) returns INT as 'D.S.F(b, A)'`},
			{Name: "F", Definition: `create function D.S.F("A" NUMBER, "B" NUMBER) returns INT as 'D.S.F(TRUE, B::VARCHAR)'`},
			{Name: "F", Definition: `create function D.S.F("A" VARCHAR, "B" BOOLEAN) returns INT as '1'`},
		}}))
		requireOrder(t, text, `S.F("A" VARCHAR`, `S.F("A" BOOLEAN`, `S.F("A" NUMBER`)
	})
	t.Run("the number of arguments", func(t *testing.T) {
		text := render(t, database(&metadatapb.SchemaMetadata{Name: "S", Functions: []*metadatapb.FunctionMetadata{
			{Name: "F", Definition: "create function D.S.F(A INT) returns INT as 'select max(D.S.F(X, X)) from D.S.T'"},
			{Name: "F", Definition: "create function D.S.F(A INT, B INT, C INT) returns INT as 'select max(D.S.F(X)) from D.S.T'"},
			{Name: "F", Definition: "create function D.S.F(A INT, B INT) returns INT as '1'"},
		}}))
		requireOrder(t, text, "S.F(A INT, B INT) ", "S.F(A INT) ", "S.F(A INT, B INT, C INT) ")
	})
	t.Run("a type that is not known", func(t *testing.T) {
		text := render(t, database(&metadatapb.SchemaMetadata{Name: "S", Functions: []*metadatapb.FunctionMetadata{
			{Name: "A", Definition: "create function D.S.A() returns INT as 'select max(D.S.F(X)) from D.S.T'"},
			{Name: "F", Definition: "create function D.S.F(A INT) returns INT as '1'"},
			{Name: "F", Definition: "create function D.S.F(A VARCHAR) returns INT as '1'"},
		}}))
		requireOrder(t, text, "S.F(A INT", "S.F(A VARCHAR", "S.A()")
	})
	for _, types := range [][2]string{
		{"S.T1", "S.T2"},
		{"MAP(VARCHAR, INT)", "MAP(VARCHAR, DATE)"},
		{"PERIOD(DATE)", "PERIOD(TIME)"},
		{"INTERVAL YEAR", "INTERVAL DAY"},
	} {
		t.Run("types of one kind, "+types[1], func(t *testing.T) {
			text := render(t, database(&metadatapb.SchemaMetadata{Name: "S", Functions: []*metadatapb.FunctionMetadata{
				{Name: "A", Definition: "create function D.S.A() returns INT as 'select max(D.S.F(X::" + types[1] + ")) from D.S.T'"},
				{Name: "F", Definition: "create function D.S.F(A " + types[0] + ") returns INT as '1'"},
				{Name: "F", Definition: "create function D.S.F(A " + types[1] + ") returns INT as '1'"},
			}}))
			requireOrder(t, text, "S.F(A "+types[0], "S.F(A "+types[1], "S.A()")
		})
	}
}

func TestArgumentsOf(t *testing.T) {
	arguments := func(call string) []argument {
		return readNames(call, []parameter{{name: "P", kind: ast.TypeDate}, {name: "a b", kind: ast.TypeTime}}).calls[0]
	}
	require.Equal(t, []argument{{kind: ast.TypeNumber}, {kind: ast.TypeNumber}, {kind: ast.TypeNumber}, {kind: ast.TypeVarchar}, {kind: ast.TypeBinary}, {kind: ast.TypeBoolean}, {}},
		arguments("F(1, -1.5, (1e2), $$a$$, X'41', not C, null)"))
	require.Equal(t, []argument{{kind: ast.TypeDate}, {name: "N", kind: ast.TypeTime}, {}, {}, {}}, arguments(`F(p, n => "a b", T.P, "p", -'1')`))
	require.Equal(t, []argument{{kind: ast.TypeNumber}, {kind: ast.TypeVarchar}, {kind: ast.TypeTimestampNTZ}, {}, {}},
		arguments("F(C::INT, cast(C as CHAR(3)), try_cast(C as DATETIME), C::TIMESTAMP, C::ARRAY(INT))"))
	require.Equal(t, []argument{}, arguments("F()"))
	require.Nil(t, arguments("F(*)"))
	require.Nil(t, arguments("F(T.*)"))
	require.Nil(t, arguments("F(** X)"))
}

func requireOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	last := -1
	for _, part := range parts {
		at := strings.Index(text, part)
		require.Greater(t, at, last, "%s in\n%s", part, text)
		last = at
	}
}

// TestDatabaseDefinitionOfATable writes every part of a table.
func TestDatabaseDefinitionOfATable(t *testing.T) {
	text := &metadatapb.ColumnMetadata{Name: "a b", Type: "TEXT(5)", Collation: "en-ci", Comment: "it's"}
	require.Equal(t, `create schema S;
create sequence S."q s" start with 1 increment by 1 noorder;
create transient table S.T (
	"a b" TEXT(5) collate 'en-ci' not null comment 'it''s',
	N NUMBER(38,0) autoincrement start 5 increment 2 noorder,
	Q NUMBER(38,0) default S."q s".NEXTVAL,
	V NUMBER(38,0) as (N + 1),
	constraint K primary key ("a b") rely,
	unique (N, Q) comment 'c',
	constraint C check (N > 0)
)
CLUSTER BY (N)
CHANGE_TRACKING=TRUE
COMMENT='\\ D.S.T';
alter table S.T add foreign key (N) references OTHER.S.T (N) rely;
alter table S.T SET TAG S.G='D.S.T';
alter table S.T modify column "a b" SET MASKING POLICY S.M USING ("a b", N);
`, render(t, database(&metadatapb.SchemaMetadata{
		Name:      "S",
		Sequences: []*metadatapb.SequenceMetadata{{Name: "q s"}},
		Tables: []*metadatapb.TableMetadata{{
			Name:    "T",
			Comment: `\ D.S.T`,
			Columns: []*metadatapb.ColumnMetadata{
				{Name: text.Name, Type: text.Type, Collation: text.Collation, Comment: text.Comment, Snowflake: &metadatapb.SnowflakeMetadata{Attachments: []string{`SET MASKING POLICY D.S.M USING ("a b", N)`}}},
				{Name: "N", Type: "NUMBER(38,0)", Nullable: true, IsIdentity: true, IdentitySeed: 5, IdentityIncrement: 2},
				// INFORMATION_SCHEMA does not quote the names.
				{Name: "Q", Type: "NUMBER(38,0)", Nullable: true, Default: "D.S.q s.NEXTVAL"},
				{Name: "V", Type: "NUMBER(38,0)", Nullable: true, Generation: &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_VIRTUAL, Expression: "N + 1"}},
			},
			Indexes: []*metadatapb.IndexMetadata{
				{Name: "K", Primary: true, Unique: true, Expressions: []string{"a b"}, Rely: true},
				{Name: "SYS_CONSTRAINT_1", Unique: true, Expressions: []string{"N", "Q"}, Comment: "c"},
			},
			CheckConstraints: []*metadatapb.CheckConstraintMetadata{{Name: "C", Expression: "N > 0"}},
			ForeignKeys:      []*metadatapb.ForeignKeyMetadata{{Columns: []string{"N"}, ReferencedDatabase: "OTHER", ReferencedSchema: "S", ReferencedTable: "T", ReferencedColumns: []string{"N"}, Rely: true}},
			Snowflake:        &metadatapb.SnowflakeMetadata{Kind: "TRANSIENT", Clauses: []string{"CLUSTER BY (N)", "CHANGE_TRACKING=TRUE"}, Attachments: []string{"SET TAG D.S.G='D.S.T'"}},
		}},
	})))
}

// TestDatabaseDefinitionOfAView writes a view's query after what is set on the
// view now, whatever the CREATE its author wrote states.
func TestDatabaseDefinitionOfAView(t *testing.T) {
	for _, tc := range []struct {
		view *metadatapb.ViewMetadata
		want string
	}{
		{&metadatapb.ViewMetadata{Definition: "select 1 as A -- D.S.T"}, "create view S.V\nas select 1 as A -- D.S.T\n;\n"},
		{&metadatapb.ViewMetadata{
			Definition: "with Q as (select 1) select * from Q", Comment: "new", Columns: []*metadatapb.ColumnMetadata{{Name: "A", Comment: "x as y"}, {Name: "as"}},
			Snowflake: &metadatapb.SnowflakeMetadata{Kind: "SECURE", Clauses: []string{"CHANGE_TRACKING=TRUE"}},
		}, "create secure view S.V (\n\tA comment 'x as y',\n\t\"as\"\n)\nCHANGE_TRACKING=TRUE\nCOMMENT='new'\nas with Q as (select 1) select * from Q;\n"},
		{&metadatapb.ViewMetadata{Definition: "select 1", Snowflake: &metadatapb.SnowflakeMetadata{Kind: "SECURE RECURSIVE"}}, "create secure recursive view S.V\nas select 1;\n"},
		{&metadatapb.ViewMetadata{Snowflake: &metadatapb.SnowflakeMetadata{Kind: "SECURE", Missing: metadatapb.SnowflakeMetadata_MISSING_NOT_VISIBLE}}, "-- Snowflake does not state the definition of this object to the role that read it: view S.V\n"},
	} {
		tc.view.Name = "V"
		require.Equal(t, "create schema S;\n"+tc.want, render(t, database(&metadatapb.SchemaMetadata{Name: "S", Views: []*metadatapb.ViewMetadata{tc.view}})))
	}
}

func TestViewQuery(t *testing.T) {
	for _, tc := range []struct {
		stmt, query string
		recursive   bool
	}{
		{"\ncreate view D.S.OLD copy grants as select 1 as A -- D.S.T\n", "select 1 as A -- D.S.T", false},
		{"create or replace force view V (A comment 'x as y') as with Q as (select 1) select * from Q;", "with Q as (select 1) select * from Q", false},
		{"create or replace secure recursive view V (N) as (select 1);", "(select 1)", true},
		{"create view AS as select 1 as AS", "select 1 as AS", false},
		{"create table V as select 1", "", false},
	} {
		query, recursive := ViewQuery(tc.stmt)
		require.Equal(t, tc.query, query)
		require.Equal(t, tc.recursive, recursive)
	}
}

func TestQueryAt(t *testing.T) {
	const stmt = "create dynamic table T(A) execute as user U comment='as' as /* a */ (select 1 as A) -- b\n;"
	require.Equal(t, "/* a */ (select 1 as A) -- b", QueryAt(stmt, strings.Index(stmt, "select")))
}

// TestDatabaseDefinitionOfAStatedTable writes the tables with clauses that only
// their CREATE states.
func TestDatabaseDefinitionOfAStatedTable(t *testing.T) {
	number := func(name string) *metadatapb.ColumnMetadata {
		return &metadatapb.ColumnMetadata{Name: name, Type: "NUMBER(38,0)", Nullable: true}
	}
	key := []*metadatapb.IndexMetadata{{Name: "SYS_CONSTRAINT_1", Primary: true, Expressions: []string{"A"}}}
	far := []*metadatapb.ForeignKeyMetadata{{Name: "F", Columns: []string{"A"}, ReferencedSchema: "S", ReferencedTable: "O", ReferencedColumns: []string{"A"}}}
	tag := []string{"SET TAG D.S.G='x'"}
	table := func(name, kind, query string, options ...string) *metadatapb.TableMetadata {
		return &metadatapb.TableMetadata{Name: name, Columns: []*metadatapb.ColumnMetadata{number("A")}, Snowflake: &metadatapb.SnowflakeMetadata{Kind: kind, Query: query, Clauses: options}}
	}
	dynamic := table("Y", "TRANSIENT DYNAMIC", "select A from D.S.O -- D.S.O", "CLUSTER BY (A)", "target_lag = '7 days'")
	dynamic.Comment, dynamic.Columns[0].Comment, dynamic.Indexes, dynamic.Snowflake.Attachments = "c", "d", key, tag
	iceberg := table("I", "ICEBERG", "", "PARTITION BY (BUCKET(4, A))", "CATALOG = 'SNOWFLAKE'")
	iceberg.ForeignKeys, iceberg.Snowflake.Attachments = far, tag
	dynamic.Columns = append(dynamic.Columns, &metadatapb.ColumnMetadata{Name: "B", Type: "TEXT(5)", Comment: "e"})
	dynamic.Snowflake.TypedColumns = []string{"B"}
	remote := table("R", "ICEBERG", "", "CATALOG = 'GLUE'")
	remote.Snowflake.ColumnsOmitted = true
	interactive := table("N", "INTERACTIVE", "", "CLUSTER BY (A)")
	interactive.ForeignKeys = far
	hidden := table("H", "DYNAMIC", "")
	hidden.Snowflake.Missing, hidden.Snowflake.Attachments = metadatapb.SnowflakeMetadata_MISSING_NOT_VISIBLE, tag
	value := &metadatapb.ColumnMetadata{Name: "VALUE", Type: "VARIANT", Nullable: true, Comment: "The value of this row"}
	computed := &metadatapb.ColumnMetadata{Name: "A", Type: "TEXT(5)", Generation: &metadatapb.GenerationMetadata{Expression: "GET(VALUE, 'a')"}}
	require.Equal(t, `create schema S;
create external table S.E
LOCATION=@S.F/;
-- Snowflake does not state the definition of this object to the role that read it: dynamic table S.H
create iceberg table S.I (
	A NUMBER(38,0)
)
PARTITION BY (BUCKET(4, A))
CATALOG = 'SNOWFLAKE';
create external table S.K (
	A TEXT(5) as (GET(VALUE, 'a')) not null,
	primary key (A)
)
PARTITION BY (A)
LOCATION=@S.F/
COMMENT='c';
create table S.O (
	A NUMBER(38,0),
	primary key (A)
);
create interactive table S.N (
	A NUMBER(38,0),
	constraint F foreign key (A) references S.O (A)
)
CLUSTER BY (A);
create interactive table S.Q (
	A
)
target_lag = '1 day'
as select 1 as A;
create iceberg table S.R
CATALOG = 'GLUE';
create transient dynamic table S.Y (
	A comment 'd',
	B TEXT(5) not null comment 'e'
)
CLUSTER BY (A)
target_lag = '7 days'
COMMENT='c'
as select A from S.O -- D.S.O
;
alter table S.Y add primary key (A);
alter iceberg table S.I add constraint F foreign key (A) references S.O (A);
alter iceberg table S.I SET TAG S.G='x';
alter table S.Y SET TAG S.G='x';
alter table S.K add constraint F foreign key (A) references S.O (A);
alter table S.K modify column VALUE SET TAG S.G='x';
`, render(t, database(&metadatapb.SchemaMetadata{
		Name: "S",
		Tables: []*metadatapb.TableMetadata{
			hidden, iceberg, interactive, {Name: "O", Snowflake: standard, Columns: []*metadatapb.ColumnMetadata{number("A")}, Indexes: key},
			table("Q", "INTERACTIVE", "select 1 as A", "target_lag = '1 day'"), remote, dynamic,
		},
		ExternalTables: []*metadatapb.ExternalTableMetadata{
			{Name: "E", Columns: []*metadatapb.ColumnMetadata{value}, Snowflake: &metadatapb.SnowflakeMetadata{Clauses: []string{"LOCATION=@D.S.F/"}}},
			{
				Name: "K", Comment: "c", Indexes: key, ForeignKeys: far, Snowflake: &metadatapb.SnowflakeMetadata{Clauses: []string{"PARTITION BY (A)", "LOCATION=@D.S.F/"}},
				Columns: []*metadatapb.ColumnMetadata{{Name: "VALUE", Type: "VARIANT", Nullable: true, Snowflake: &metadatapb.SnowflakeMetadata{Attachments: tag}}, computed},
			},
		},
	})))
}

func TestNotStatedIsOneLine(t *testing.T) {
	require.Equal(t, `-- Snowflake does not state the definition of this object to the role that read it: view S."a drop table T"`, NotStated("VIEW", "S", "a\ndrop table T", ""))
	require.Equal(t, `-- Snowflake does not state the definition of this object to the role that read it: function S.F(D.S."my type")`, NotStated("FUNCTION", "S", "F", "(D.S.\"my\ntype\")"))
}

func TestDatabaseDefinitionOfAStream(t *testing.T) {
	for _, tc := range []struct {
		stream *metadatapb.StreamMetadata
		want   string
	}{
		{&metadatapb.StreamMetadata{SourceType: "Table", TableName: `D."o s"."t.1"`, Mode: metadatapb.StreamMetadata_MODE_APPEND_ONLY, Comment: `it's \`}, `create stream S.X on table "o s"."t.1" append_only = true COMMENT='it''s \\';`},
		{&metadatapb.StreamMetadata{SourceType: "External Table", TableName: "D.A.T", Mode: metadatapb.StreamMetadata_MODE_INSERT_ONLY}, "create stream S.X on external table A.T insert_only = true;"},
		{&metadatapb.StreamMetadata{SourceType: "Stage", TableName: "D.A.STG"}, "create stream S.X on stage A.STG;"},
		{&metadatapb.StreamMetadata{SourceType: "View", TableName: "OTHER.A.V"}, "create stream S.X on view OTHER.A.V;"},
		{&metadatapb.StreamMetadata{SourceType: "Table", TableName: "No privilege or table dropped"}, "-- What this object reads is dropped, or not visible to the role that read it: stream S.X"},
	} {
		tc.stream.Name = "X"
		require.Equal(t, "create schema S;\n"+tc.want+"\n", render(t, database(&metadatapb.SchemaMetadata{Name: "S", Streams: []*metadatapb.StreamMetadata{tc.stream}})))
	}
}

// TestDatabaseDefinitionAltersWhatIsThere writes what is set on the PUBLIC
// schema and on the database, which the dump does not create, and on a schema
// after the tables a default collation would change.
func TestDatabaseDefinitionAltersWhatIsThere(t *testing.T) {
	db := database(
		&metadatapb.SchemaMetadata{
			Name: "PUBLIC", Comment: "of D.PUBLIC",
			Snowflake:    &metadatapb.SnowflakeMetadata{Clauses: []string{"WITH MANAGED ACCESS"}, Attachments: []string{"SET TAG D.PUBLIC.T='v'"}},
			OtherObjects: []*metadatapb.ObjectMetadata{{Type: "TAG", Name: "T"}},
		},
		&metadatapb.SchemaMetadata{Name: "S", Snowflake: &metadatapb.SnowflakeMetadata{Kind: "TRANSIENT", Clauses: []string{"WITH MANAGED ACCESS", "DEFAULT_DDL_COLLATION='en'"}}},
	)
	db.Snowflake = &metadatapb.SnowflakeMetadata{Attachments: []string{"SET TAG D.PUBLIC.T='it''s'"}}
	require.Equal(t, `alter schema PUBLIC enable managed access;
create transient schema S with managed access;
create tag PUBLIC.T;
alter schema PUBLIC set COMMENT='of D.PUBLIC';
alter schema PUBLIC SET TAG PUBLIC.T='v';
alter schema S set DEFAULT_DDL_COLLATION='en';
execute immediate 'begin
	let name := ''"'' || replace(current_database(), ''"'', ''""'') || ''"'';
	alter database identifier(:name) SET TAG PUBLIC.T=''it''''s'';
end';
`, render(t, db))
}

// TestDatabaseDefinitionOrdersTasks writes a root before the tasks that follow
// it, the one that finalizes the graph included.
func TestDatabaseDefinitionOrdersTasks(t *testing.T) {
	require.Equal(t, `create schema S;
create task S.ROOT as select 1;
create task S.A_LAST finalize=S.ROOT as select 1;
create task S.M after S.ROOT as select 1;
create task S.B after S.M as select 1;
`, render(t, database(&metadatapb.SchemaMetadata{
		Name: "S",
		Tasks: []*metadatapb.TaskMetadata{
			{Name: "A_LAST", Definition: "create or replace task D.S.A_LAST finalize=D.S.ROOT as select 1;"},
			{Name: "B", Definition: "create or replace task D.S.B after D.S.M as select 1;"},
			{Name: "M", Definition: "create or replace task D.S.M after D.S.ROOT as select 1;"},
			{Name: "ROOT", Definition: "create or replace task D.S.ROOT as select 1;"},
		},
	})))
}

// TestDatabaseDefinitionWritesATask writes a task from its parts in the clause
// order the server takes, and the statement of a task as an older sync stored it.
func TestDatabaseDefinitionWritesATask(t *testing.T) {
	require.Equal(t, `create schema S;
create task S.ROOT
	schedule='60 MINUTE'
	as select 1;
-- The metadata does not hold the SQL this object runs: task S.UNREAD
create task S.W
	warehouse=OMNI_WH
	as select 1;
create task S."a task"
 WITH TAG (S.G='v')
	warehouse="my wh"
	USER_TASK_TIMEOUT_MS=100000
	COMMENT='it''s'
	after S.ROOT, S.W
	EXECUTE AS USER U
	when true
	as BEGIN
  select 1;
END;
`, render(t, database(&metadatapb.SchemaMetadata{
		Name: "S",
		Tasks: []*metadatapb.TaskMetadata{
			{Name: "ROOT", Schedule: "60 MINUTE", Body: "select 1"},
			{
				Name: "a task", Warehouse: "my wh", Comment: "it's", Condition: "true", Predecessors: []string{"D.S.ROOT", "D.S.W"},
				Clauses: []string{"WITH TAG (D.S.G='v')", "USER_TASK_TIMEOUT_MS=100000", "EXECUTE AS USER U"}, Body: "BEGIN\n  select 1;\nEND",
			},
			{Name: "UNREAD", Warehouse: "OMNI_WH", Schedule: "60 MINUTE"},
			{Name: "W", Warehouse: "OMNI_WH", Comment: "kept", Definition: "create or replace task D.S.W\n\twarehouse=OMNI_WH\n\tas select 1;"},
		},
	})))
}

// TestDatabaseDefinitionLosesNoCycle renders objects that read each other,
// which the server does not allow.
func TestDatabaseDefinitionLosesNoCycle(t *testing.T) {
	got := render(t, database(&metadatapb.SchemaMetadata{Name: "S", Views: []*metadatapb.ViewMetadata{
		{Name: "V", Definition: "select * from D.S.W"},
		{Name: "W", Definition: "select * from D.S.V"},
	}}))
	require.Contains(t, got, "create view S.V")
	require.Contains(t, got, "create view S.W")
}

func TestDatabaseDefinitionOfNarrowedMetadata(t *testing.T) {
	require.Equal(t, "create schema S;\ncreate view S.KEPT\nas select 1;\n", render(t, database(
		&metadatapb.SchemaMetadata{Name: "SKIPPED", SkipDump: true, Tables: []*metadatapb.TableMetadata{{Name: "T"}}},
		&metadatapb.SchemaMetadata{
			Name:              "S",
			Tables:            []*metadatapb.TableMetadata{{Name: "T", SkipDump: true}},
			ExternalTables:    []*metadatapb.ExternalTableMetadata{{Name: "E", SkipDump: true}},
			Views:             []*metadatapb.ViewMetadata{{Name: "V", SkipDump: true}, {Name: "KEPT", Definition: "select 1"}},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "M", SkipDump: true}},
			Sequences:         []*metadatapb.SequenceMetadata{{Name: "Q", SkipDump: true}},
			Functions:         []*metadatapb.FunctionMetadata{{Name: "F", SkipDump: true}},
			Procedures:        []*metadatapb.ProcedureMetadata{{Name: "P", SkipDump: true}},
			OtherObjects:      []*metadatapb.ObjectMetadata{{Type: "TAG", Name: "G", SkipDump: true}},
		},
	)))
}

// TestDatabaseDefinitionWithoutAStatement fails rather than leave out an object
// the metadata does not say enough of, as one synced before it did.
func TestDatabaseDefinitionWithoutAStatement(t *testing.T) {
	const (
		noStatement = "its statement is not in the metadata"
		notSynced   = "the metadata does not say what kind it is: sync the database again"
		whole       = "the metadata holds its whole statement, as an earlier omni synced it: sync the database again"
		notRead     = "the sync could not read its statement"
	)
	unread := &metadatapb.SnowflakeMetadata{Kind: "DYNAMIC", Missing: metadatapb.SnowflakeMetadata_MISSING_NOT_READ}
	for _, tc := range []struct {
		schema *metadatapb.SchemaMetadata
		want   string
	}{
		{&metadatapb.SchemaMetadata{Tables: []*metadatapb.TableMetadata{{Name: "t"}}}, `table S."t": ` + notSynced},
		{&metadatapb.SchemaMetadata{Streams: []*metadatapb.StreamMetadata{{Name: "SELECT"}}}, `stream S."SELECT": ` + notSynced},
		{&metadatapb.SchemaMetadata{ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "T"}}}, "external table S.T: " + notSynced},
		{&metadatapb.SchemaMetadata{ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "T", Snowflake: standard, CreateOptions: "create or replace external table D.S.T\nlocation=@D.S.F/;"}}}, "external table S.T: " + whole},
		{&metadatapb.SchemaMetadata{Tables: []*metadatapb.TableMetadata{{Name: "T", Snowflake: &metadatapb.SnowflakeMetadata{Kind: "DYNAMIC"}, CreateOptions: "create or replace dynamic table D.S.T(A) as select 1;"}}}, "table S.T: " + whole},
		{&metadatapb.SchemaMetadata{Tables: []*metadatapb.TableMetadata{{Name: "T", Snowflake: unread}}}, "dynamic table S.T: " + notRead},
		{&metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{{Name: "V", Definition: "\nCREATE VIEW V AS SELECT 1"}}}, "view S.V: " + whole},
		{&metadatapb.SchemaMetadata{Views: []*metadatapb.ViewMetadata{{Name: "V"}}}, "view S.V: " + noStatement},
		{&metadatapb.SchemaMetadata{Functions: []*metadatapb.FunctionMetadata{{Name: "F"}}}, "function S.F: " + noStatement},
		{&metadatapb.SchemaMetadata{OtherObjects: []*metadatapb.ObjectMetadata{{Type: "FILE FORMAT", Name: "F"}}}, "file format S.F: " + noStatement},
	} {
		tc.schema.Name = "S"
		_, err := DatabaseDefinition(database(tc.schema))
		require.EqualError(t, err, tc.want)
	}
}
