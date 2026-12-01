package catalog

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/metadata"
)

func TestUserDefinedTypesExec(t *testing.T) {
	c, err := LoadSQL(`CREATE TYPE dbo.Phone FROM varchar(20) NOT NULL;
CREATE TYPE dbo.Note FROM nvarchar(max);
CREATE TYPE dbo.Lines AS TABLE (
    id int PRIMARY KEY,
    ph Phone,
    qty decimal(10, 2) DEFAULT 0 CHECK (qty >= 0),
    UNIQUE (qty),
    INDEX ix_ph (ph)
);
CREATE TABLE dbo.t (id int NOT NULL, ph phone, fax dbo.Phone NULL, n Note);`)
	require.NoError(t, err)
	schema := c.GetSchema("dbo")
	require.Len(t, schema.UserDefinedTypes, 3)

	phone := userDefinedTypeByName(schema, "phone")
	require.Equal(t, "varchar(20)", phone.BaseType)
	require.False(t, phone.Nullable)
	require.True(t, userDefinedTypeByName(schema, "Note").Nullable)

	lines := userDefinedTypeByName(schema, "Lines")
	require.Equal(t, "[dbo].[Phone]", lines.Columns[1].Type)
	require.False(t, lines.Columns[1].Nullable)
	require.Empty(t, lines.Columns[2].DefaultConstraintName)
	require.Len(t, lines.Indexes, 3)
	for _, index := range lines.Indexes {
		require.Equal(t, !index.IsConstraint, index.Name != "", "only the INDEX keeps a name")
	}
	require.Empty(t, lines.CheckConstraints[0].Name)

	// A column states its alias type as a sync reports it, and takes the
	// type's nullability unless it states its own.
	table := c.GetTable("dbo", "t")
	require.Equal(t, "[dbo].[Phone]", table.Columns[1].Type)
	require.False(t, table.Columns[1].Nullable)
	require.True(t, table.Columns[2].Nullable)
	require.True(t, table.Columns[3].Nullable)

	execExpectCode(t, c, `CREATE TYPE dbo.phone FROM int`, ErrTypeExists)
	execExpectCode(t, c, `CREATE TYPE nosuch.T FROM int`, ErrSchemaNotFound)
	execExpectCode(t, c, `CREATE TYPE dbo.Bad FROM missing_type`, ErrInvalidAliasBaseType)
	execExpectCode(t, c, `CREATE TYPE dbo.Bad FROM sysname`, ErrInvalidAliasBaseType)
	execExpectCode(t, c, `DROP TYPE dbo.Missing`, ErrTypeNotFound)
	execExpectOK(t, c, `DROP TYPE IF EXISTS dbo.Missing`)
	execExpectCode(t, c, `DROP TYPE dbo.Phone`, ErrDropTypeInUse)
	execExpectCode(t, c, `CREATE TABLE dbo.u (a dbo.Missing)`, ErrUnknownColumnType)
	execExpectCode(t, c, `CREATE TABLE dbo.u (a dbo.Lines)`, ErrTableTypeColumn)
	execExpectCode(t, c, `ALTER TABLE dbo.t ADD a dbo.Lines`, ErrTableTypeColumn)
	execExpectCode(t, c, `ALTER TABLE dbo.t ALTER COLUMN id dbo.Lines`, ErrOperandTypeClash)
	execExpectOK(t, c, `CREATE PROCEDURE dbo.p @lines dbo.Lines READONLY AS SELECT 1`)
	execExpectOK(t, c, `CREATE TABLE dbo.u (a dbo.Phone)`)
	execExpectOK(t, c, `ALTER TABLE dbo.u ALTER COLUMN a dbo.Note`)
	require.True(t, c.GetTable("dbo", "u").Columns[0].Nullable)
	execExpectOK(t, c, `CREATE TYPE dbo.Code FROM char(3)`)
	execExpectOK(t, c, `CREATE PROCEDURE dbo.p_body AS BEGIN DECLARE @c dbo.Code = 'a'; SELECT @c; END`)
	execExpectOK(t, c, `CREATE FUNCTION dbo.f() RETURNS @r TABLE (c dbo.Code) AS BEGIN RETURN END`)
	execExpectCode(t, c, `DROP TYPE dbo.Code`, ErrDropTypeInUse)
	execExpectOK(t, c, `DROP FUNCTION dbo.f; DROP TYPE dbo.Code; CREATE TYPE dbo.Count FROM int; CREATE SEQUENCE dbo.counter AS dbo.Count`)
	execExpectCode(t, c, `DROP TYPE dbo.Count`, ErrDropTypeInUse)
	execExpectOK(t, c, `DROP SEQUENCE dbo.counter; DROP TYPE dbo.Count`)
	execExpectCode(t, c, `DROP TYPE dbo.Lines`, ErrDropTypeInUse)
	execExpectOK(t, c, `DROP TABLE dbo.u; DROP TABLE dbo.t; DROP PROCEDURE dbo.p; DROP TYPE dbo.Lines; DROP TYPE dbo.Phone`)
	require.Len(t, schema.UserDefinedTypes, 1)

	execExpectCode(t, c, `CREATE SEQUENCE dbo.s AS dbo.Note`, ErrSequenceDataType)
	execExpectOK(t, c, `CREATE TYPE dbo.Ticket FROM decimal(10, 0); CREATE SEQUENCE dbo.s AS dbo.Ticket`)
	// An unqualified system type name is never the schema's alias of that name.
	execExpectOK(t, c, `CREATE TYPE dbo.[int] FROM varchar(20); CREATE TABLE dbo.w (v int, a dbo.[int])`)
	require.Equal(t, "int", c.GetTable("dbo", "w").Columns[0].Type)
	require.Equal(t, "[dbo].[int]", c.GetTable("dbo", "w").Columns[1].Type)
	execExpectCode(t, c, `CREATE TYPE dbo.Bad AS TABLE (a int, id missing_type)`, ErrUnknownColumnType)
	execExpectOK(t, c, `CREATE TYPE dbo.Keys AS TABLE (PRIMARY KEY (id), id int)`)
	execExpectCode(t, c, `CREATE TYPE dbo.Bad AS TABLE (a int, b dbo.Keys)`, ErrTableTypeColumn)
	require.False(t, userDefinedTypeByName(schema, "Keys").Columns[0].Nullable)

	execExpectOK(t, c, `CREATE SCHEMA s`)
	// An unqualified type is the default schema's, then dbo's.
	c.SetDefaultSchema("s")
	execExpectOK(t, c, `CREATE TABLE s.t (v Note)`)
	require.Equal(t, "[dbo].[Note]", c.GetTable("s", "t").Columns[0].Type)
	c.SetDefaultSchema("dbo")
	execExpectOK(t, c, `DROP TABLE s.t`)
	execExpectOK(t, c, `CREATE TYPE s.Code FROM char(3)`)
	execExpectCode(t, c, `DROP SCHEMA s`, ErrDropSchemaNotEmpty)
}

func TestUserDefinedTypeDefinition(t *testing.T) {
	// A desired state may name a type before creating it.
	meta, err := GetDatabaseMetadata(`CREATE TABLE dbo.t (id int NOT NULL, ph dbo.Phone, fax dbo.Phone NULL);
CREATE TYPE dbo.Lines AS TABLE (id int PRIMARY KEY, ph dbo.Phone, CHECK (id > 0), INDEX ix UNIQUE (ph));
CREATE TYPE dbo.Phone FROM varchar(20) NOT NULL;`)
	require.NoError(t, err)
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	phone := strings.Index(def, "CREATE TYPE [dbo].[Phone] FROM varchar(20) NOT NULL;")
	lines := strings.Index(def, "CREATE TYPE [dbo].[Lines] AS TABLE (\n    [id] int NOT NULL,\n    [ph] [dbo].[Phone] NOT NULL,\n    PRIMARY KEY ([id] ASC),\n    CHECK (id > 0),\n    INDEX [ix] UNIQUE ([ph] ASC)\n);")
	table := strings.Index(def, "CREATE TABLE [dbo].[t]")
	require.True(t, phone >= 0 && lines > phone && table > lines, def)
	// A nullable column of an alias type says so, or it would take the type's
	// nullability.
	require.Contains(t, def, "    [ph] [dbo].[Phone] NOT NULL,\n    [fax] [dbo].[Phone] NULL\n")
}

func TestUserDefinedTypesEqualIgnoreSystemNames(t *testing.T) {
	synced := New()
	_, err := synced.Exec(`CREATE TYPE dbo.Lines AS TABLE (id int PRIMARY KEY, qty int DEFAULT 0 CHECK ([qty] >= 0), UNIQUE (qty), CHECK ([id] > 0))`, nil)
	require.NoError(t, err)
	written, err := LoadSQL(`CREATE TYPE dbo.Lines AS TABLE (id INT, qty INT DEFAULT ((0)), CHECK ([id]>(0)), UNIQUE ([qty]), PRIMARY KEY CLUSTERED ([id]), CHECK ([qty]>=(0)))`)
	require.NoError(t, err)
	require.True(t, Diff(synced, written).IsEmpty())
	changed, err := LoadSQL(`CREATE TYPE dbo.Lines AS TABLE (id INT PRIMARY KEY, qty INT DEFAULT 0 CHECK ([qty] > 0), UNIQUE (qty), CHECK ([id] > 0))`)
	require.NoError(t, err)
	diff := Diff(synced, changed)
	require.Len(t, diff.UserDefinedTypes, 1)
	require.Equal(t, DiffAlter, diff.UserDefinedTypes[0].Action)
}

func TestUserDefinedTypeMigrationRebuildsDependents(t *testing.T) {
	const tail = `
CREATE TYPE dbo.Lines AS TABLE (id int PRIMARY KEY, ph dbo.Phone);
GO
CREATE TABLE dbo.t (id int NOT NULL PRIMARY KEY, ph dbo.Phone, INDEX ix_ph (ph));
GO
CREATE PROCEDURE dbo.p @ph dbo.Phone, @lines dbo.Lines READONLY AS SELECT @ph;
GO
CREATE PROCEDURE dbo.unrelated AS SELECT 1;
GO`
	from, err := LoadSQL(`CREATE TYPE dbo.Phone FROM varchar(20) NOT NULL;
GO` + tail)
	require.NoError(t, err)
	to, err := LoadSQL(`CREATE TYPE dbo.Phone FROM varchar(40) NOT NULL;
GO` + tail)
	require.NoError(t, err)
	sql := GenerateMigration(from, to, Diff(from, to)).SQL()
	steps := []string{
		"ALTER TABLE [dbo].[t] ALTER COLUMN [ph] varchar(20) NOT NULL;",
		"DROP PROCEDURE [dbo].[p];",
		"DROP TYPE [dbo].[Lines];",
		"DROP TYPE [dbo].[Phone];",
		"CREATE TYPE [dbo].[Phone] FROM varchar(40) NOT NULL;",
		"CREATE TYPE [dbo].[Lines] AS TABLE (",
		"DROP INDEX [ix_ph] ON [dbo].[t];",
		"ALTER TABLE [dbo].[t] ALTER COLUMN [ph] [dbo].[Phone] NOT NULL;",
		"CREATE PROCEDURE dbo.p ",
	}
	last := -1
	for _, step := range steps {
		at := strings.Index(sql, step)
		require.Greater(t, at, last, "%q out of order in:\n%s", step, sql)
		last = at
	}
	require.NotContains(t, sql, "unrelated")

	// A routine's unqualified int is the system type, not dbo.[int].
	from, err = LoadSQL(`CREATE TYPE dbo.[int] FROM varchar(20);
GO
CREATE PROCEDURE dbo.p @n int AS SELECT @n;`)
	require.NoError(t, err)
	to, err = LoadSQL(`CREATE TYPE dbo.[int] FROM varchar(40);
GO
CREATE PROCEDURE dbo.p @n int AS SELECT @n;`)
	require.NoError(t, err)
	require.NotContains(t, GenerateMigration(from, to, Diff(from, to)).SQL(), "PROCEDURE")
	execExpectOK(t, from, `DROP TYPE dbo.[int]`)

	// A column whose dropped alias type gives way to its base type under
	// another collation changes collation after moving to the base type.
	collated := func(columnType, collation string, types ...*metadata.UserDefinedTypeMetadata) *Catalog {
		return loadMetadata(t, &metadata.DatabaseSchemaMetadata{Collation: "SQL_Latin1_General_CP1_CI_AS", Schemas: []*metadata.SchemaMetadata{{
			Name:             "dbo",
			UserDefinedTypes: types,
			Tables:           []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "ph", Type: columnType, Collation: collation}}}},
		}}})
	}
	from = collated("[dbo].[Phone]", "SQL_Latin1_General_CP1_CI_AS", &metadata.UserDefinedTypeMetadata{Name: "Phone", BaseType: "varchar(20)", Nullable: true})
	to = collated("varchar(20)", "Latin1_General_100_BIN2")
	require.Contains(t, GenerateMigration(from, to, Diff(from, to)).SQL(), "ALTER COLUMN [ph] varchar(20) COLLATE Latin1_General_100_BIN2 NOT NULL;")
	// One written without COLLATE keeps the database's, so it needs no
	// second ALTER COLUMN.
	to, err = LoadSQL(`CREATE TABLE dbo.t (ph varchar(20) NOT NULL)`)
	require.NoError(t, err)
	require.Equal(t, 1, strings.Count(GenerateMigration(from, to, Diff(from, to)).SQL(), "ALTER COLUMN"))

	// ALTER SEQUENCE cannot change a sequence's type.
	from, err = LoadSQL(`CREATE TYPE dbo.Ticket FROM int NOT NULL;
GO
CREATE SEQUENCE dbo.s AS dbo.Ticket;`)
	require.NoError(t, err)
	to, err = LoadSQL(`CREATE TYPE dbo.Ticket FROM bigint NOT NULL;
GO
CREATE SEQUENCE dbo.s AS dbo.Ticket;`)
	require.NoError(t, err)
	require.Contains(t, GenerateMigration(from, to, Diff(from, to)).SQL(), "-- UNSUPPORTED: sequence [dbo].[s]")

	// Nor can it move a skipped table off the type.
	skipped := func(baseType string) *Catalog {
		return loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:             "dbo",
			UserDefinedTypes: []*metadata.UserDefinedTypeMetadata{{Name: "Phone", BaseType: baseType}},
			Tables:           []*metadata.TableMetadata{{Name: "t", SkipDump: true, Columns: []*metadata.ColumnMetadata{{Name: "ph", Type: "[dbo].[Phone]"}}}},
		}}})
	}
	from, to = skipped("varchar(20)"), skipped("varchar(40)")
	require.Contains(t, GenerateMigration(from, to, Diff(from, to)).SQL(), "-- UNSUPPORTED: table [dbo].[t]")

	// Nor alter a column a schema-bound view reads.
	from, err = LoadSQL(`CREATE TYPE dbo.Code FROM varchar(20) NOT NULL;
GO
CREATE TABLE dbo.t (id int NOT NULL, c dbo.Code);
GO
CREATE VIEW dbo.v WITH SCHEMABINDING AS SELECT c FROM dbo.t;`)
	require.NoError(t, err)
	to, err = LoadSQL(`CREATE TABLE dbo.t (id int NOT NULL, c varchar(20) NOT NULL);
GO
CREATE VIEW dbo.v WITH SCHEMABINDING AS SELECT c FROM dbo.t;`)
	require.NoError(t, err)
	require.Contains(t, GenerateMigration(from, to, Diff(from, to)).SQL(), "-- UNSUPPORTED: column [dbo].[t].[c] is of a type the migration drops or replaces, and schema-bound [v] reads it")

	// A sequence of an alias type takes its range from the base type, which a
	// sync states.
	synced := loadMetadata(t, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:             "dbo",
		UserDefinedTypes: []*metadata.UserDefinedTypeMetadata{{Name: "Ticket", BaseType: "int"}},
		Sequences: []*metadata.SequenceMetadata{{
			Name: "s", DataType: "[dbo].[Ticket]", Start: "-2147483648", Increment: "1",
			MinValue: "-2147483648", MaxValue: "2147483647", CacheSize: "50",
		}},
	}}})
	written, err := LoadSQL(`CREATE TYPE dbo.Ticket FROM int NOT NULL;
GO
CREATE SEQUENCE dbo.s AS dbo.Ticket CACHE 50;`)
	require.NoError(t, err)
	require.True(t, Diff(synced, written).IsEmpty())
}
