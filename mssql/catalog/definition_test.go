package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

func TestDatabaseDefinitionStoredModuleText(t *testing.T) {
	view := &metadata.ViewMetadata{Name: "v", Definition: "ALTER VIEW [dbo].[v] AS SELECT [dbo].[f]() AS x;"}
	createdView, err := GetViewDefinition(view)
	require.NoError(t, err)
	function := &metadata.FunctionMetadata{
		Name:       "f",
		Definition: "\nCREATE FUNCTION [dbo].[f]() RETURNS nvarchar(max) AS BEGIN RETURN '" + createdView + "' END",
	}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{
		{
			Name: "dbo",
			Tables: []*metadata.TableMetadata{{
				Name: "t",
				Columns: []*metadata.ColumnMetadata{
					{Name: "script", Type: "nvarchar(max)", Nullable: true, Default: "('" + createdView + "')"},
				},
			}},
			Views:      []*metadata.ViewMetadata{view},
			Functions:  []*metadata.FunctionMetadata{function},
			Procedures: []*metadata.ProcedureMetadata{{Name: "p", Definition: "ALTER PROCEDURE [dbo].[p] AS SELECT 1;"}},
		},
		{
			Name: "app",
			// Moved here by ALTER SCHEMA TRANSFER: the stored text still names dbo.
			Procedures: []*metadata.ProcedureMetadata{{Name: "q", Definition: "ALTER PROCEDURE [dbo].[q] AS SELECT 2"}},
		},
	}}

	got, err := DatabaseDefinition(meta, DefinitionOptions{StoredModuleText: true})
	require.NoError(t, err)
	require.Contains(t, got, "\nCREATE VIEW [dbo].[v]\nAS\nSELECT [dbo].[f]() AS x\n\nGO\n\n")
	require.Contains(t, got, function.Definition+"\n\nGO\n\n")
	require.Contains(t, got, "ALTER PROCEDURE [dbo].[p] AS SELECT 1;\n\nGO\n\n")
	require.Contains(t, got, "CREATE PROCEDURE [app].[q] AS SELECT 2\n\nGO\n\n")
	// Module text inside a literal is data, not a module.
	require.Contains(t, got, "DEFAULT ('"+createdView+"')")

	normalized, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, normalized, "CREATE VIEW [dbo].[v]\nAS\nSELECT [dbo].[f]() AS x\n\nGO\n\n")
	require.Contains(t, normalized, "CREATE PROCEDURE [dbo].[p] AS SELECT 1;\n\nGO\n\n")
}

func TestEngineDefinitionKeepsStoredModuleText(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:       "dbo",
		Views:      []*metadata.ViewMetadata{{Name: "v", Definition: "ALTER VIEW [dbo].[v] AS SELECT 1;"}},
		Procedures: []*metadata.ProcedureMetadata{{Name: "p", Definition: "ALTER PROCEDURE [dbo].[p] AS SELECT 1;"}},
	}}}
	renderers := Engine.Definitions()
	got, err := renderers.Database(meta, omnianalysis.DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)
	require.Contains(t, got, "CREATE VIEW [dbo].[v]\nAS\nSELECT 1\n\nGO\n\n")
	require.Contains(t, got, "ALTER PROCEDURE [dbo].[p] AS SELECT 1;")

	view, err := renderers.View("dbo", &metadata.ViewMetadata{Name: "v", Definition: "CREATE VIEW [dbo].[v] AS SELECT 1;"})
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW [dbo].[v]\nAS\nSELECT 1\n\nGO\n\n", view)
	function, err := renderers.Function("dbo", &metadata.FunctionMetadata{Name: "f", Definition: "ALTER FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END"})
	require.NoError(t, err)
	require.Equal(t, "ALTER FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END\n\nGO\n\n", function)
	procedure, err := renderers.Procedure("dbo", &metadata.ProcedureMetadata{Name: "p", Definition: "CREATE PROCEDURE [dbo].[p] AS SELECT 1"})
	require.NoError(t, err)
	require.Equal(t, "CREATE PROCEDURE [dbo].[p] AS SELECT 1\n\nGO\n\n", procedure)
}

// TestDefinitionOfAnOlderSync holds the dump of metadata synced before indexes
// stated their options: real had a precision, and a graph table was a plain one.
func TestDefinitionOfAnOlderSync(t *testing.T) {
	got, err := DatabaseDefinition(&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:             "dbo",
		UserDefinedTypes: []*metadata.UserDefinedTypeMetadata{{Name: "ratio", BaseType: "real(24)", Nullable: true}},
		Tables: []*metadata.TableMetadata{{
			Name: "t",
			Columns: []*metadata.ColumnMetadata{
				{Name: "$node_id_0123456789ABCDEF0123456789ABCDEF", Type: "nvarchar(1000)"},
				{Name: "r", Type: "real(24)", Nullable: true},
			},
			Indexes: []*metadata.IndexMetadata{{Name: "i", Type: "CLUSTERED", Expressions: []string{"r"}, DataCompression: "PAGE"}},
		}},
	}}}, DefinitionOptions{})
	require.NoError(t, err)
	require.Equal(t, `CREATE TYPE [dbo].[ratio] FROM real NULL;
GO

CREATE TABLE [dbo].[t] (
    [$node_id_0123456789ABCDEF0123456789ABCDEF] nvarchar(1000) NOT NULL,
    [r] real
);

CREATE CLUSTERED INDEX [i] ON
[dbo].[t] (
    [r] ASC
) WITH (DATA_COMPRESSION = PAGE);

`, got)
}

// TestMigrationStatesWhatADumpDoes holds a migration to the parts of a table,
// an index and a module a dump states.
func TestMigrationStatesWhatADumpDoes(t *testing.T) {
	schema := func(columnType string, tables ...*metadata.TableMetadata) *metadata.DatabaseSchemaMetadata {
		tables = append(tables, &metadata.TableMetadata{Name: "kept", Columns: []*metadata.ColumnMetadata{
			{Name: "email", Type: columnType, Nullable: true, Clauses: []string{"MASKED WITH (FUNCTION = 'default()')"}},
		}})
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "dbo", Tables: tables}}}
	}
	from, to := schema("varchar(10)"), schema("varchar(20)",
		&metadata.TableMetadata{
			Name: "likes", Clauses: []string{"AS EDGE"},
			Columns: []*metadata.ColumnMetadata{{Name: "$edge_id_0123456789ABCDEF0123456789ABCDEF", Type: "nvarchar(1000)"}},
			Indexes: []*metadata.IndexMetadata{{Name: "i", Type: "NONCLUSTERED", Expressions: []string{"$from_id"}, Options: []string{"FILLFACTOR=50"}, Disabled: true}},
			Alters:  []string{"ADD CONSTRAINT [c] CONNECTION ([dbo].[people] TO [dbo].[people])"},
		},
		&metadata.TableMetadata{
			Name: "people", Clauses: []string{"AS NODE"},
			Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "int", IsIdentity: true, IdentitySeed: 1, IdentityIncrement: 1, Clauses: []string{"NOT FOR REPLICATION"}}},
			Triggers: []*metadata.TriggerMetadata{{Name: "tr", Level: "STATEMENT", Timing: "AFTER", Event: "INSERT", Body: `PRINT "x"`, SqlMode: "QUOTED_IDENTIFIER OFF", FiringOrder: []string{"FIRST INSERT"}}},
		})
	got, err := Engine.MetadataMigration(t.Context(), omnianalysis.MetadataMigrationRequest{
		From: &omnianalysis.Database{Metadata: from},
		To:   &omnianalysis.Database{Metadata: to},
	})
	require.NoError(t, err)
	for _, want := range []string{
		"CREATE TABLE [dbo].[likes] AS EDGE;",
		"CREATE NONCLUSTERED INDEX [i] ON [dbo].[likes] ($from_id) WITH (FILLFACTOR = 50);",
		"[id] int IDENTITY(1,1) NOT FOR REPLICATION NOT NULL\n) AS NODE;",
		"ALTER COLUMN [email] varchar(20) MASKED WITH (FUNCTION = 'default()') NULL;",
		"ALTER TABLE [dbo].[likes] ADD CONSTRAINT [c] CONNECTION ([dbo].[people] TO [dbo].[people]);\nALTER INDEX [i] ON [dbo].[likes] DISABLE;\nGO\n",
		"SET QUOTED_IDENTIFIER OFF;\nGO\nCREATE TRIGGER [dbo].[tr] ON [dbo].[people]\nAFTER INSERT\nAS\nPRINT \"x\"\nGO\nSET QUOTED_IDENTIFIER ON;\nGO\n",
		"EXEC sp_settriggerorder @triggername = N'[dbo].[tr]', @order = 'FIRST', @stmttype = 'INSERT';\nGO\n",
	} {
		require.Contains(t, got, want)
	}
}

// TestMaskUnderASchemaBoundView: SQL Server refuses to mask a column such a view
// reads.
func TestMaskUnderASchemaBoundView(t *testing.T) {
	database := func(clauses ...string) *omnianalysis.Database {
		return &omnianalysis.Database{Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:   "dbo",
			Tables: []*metadata.TableMetadata{{Name: "people", Columns: []*metadata.ColumnMetadata{{Name: "c", Type: "int", Clauses: clauses}}}},
			Views:  []*metadata.ViewMetadata{{Name: "v", Definition: "CREATE VIEW dbo.v WITH SCHEMABINDING AS SELECT c FROM dbo.people"}},
		}}}}
	}
	got, err := Engine.MetadataMigration(t.Context(), omnianalysis.MetadataMigrationRequest{From: database(), To: database("MASKED WITH (FUNCTION = 'default()')")})
	require.NoError(t, err)
	require.Equal(t, "-- UNSUPPORTED: column change under schema-bound view or function [v]; drop and recreate it manually.\n", got)
}
