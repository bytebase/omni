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
	require.Contains(t, got, "\nALTER VIEW [dbo].[v] AS SELECT [dbo].[f]() AS x;;\n\nGO\n\n")
	require.Contains(t, got, function.Definition+"\n\nGO\n\n")
	require.Contains(t, got, "ALTER PROCEDURE [dbo].[p] AS SELECT 1;\n\nGO\n\n")
	require.Contains(t, got, "CREATE PROCEDURE [app].[q] AS SELECT 2\n\nGO\n\n")
	// Module text inside a literal is data, not a module.
	require.Contains(t, got, "DEFAULT ('"+createdView+"')")

	normalized, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, normalized, "CREATE VIEW [dbo].[v] AS SELECT [dbo].[f]() AS x;\n\nGO\n\n")
	require.Contains(t, normalized, "CREATE PROCEDURE [dbo].[p] AS SELECT 1;\n\nGO\n\n")
}

func TestEngineDefinitionKeepsStoredModuleText(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:       "dbo",
		Views:      []*metadata.ViewMetadata{{Name: "v", Definition: "ALTER VIEW [dbo].[v] AS SELECT 1;"}},
		Procedures: []*metadata.ProcedureMetadata{{Name: "p", Definition: "ALTER PROCEDURE [dbo].[p] AS SELECT 1;"}},
	}}}
	got, err := Engine.DatabaseDefinition(meta, omnianalysis.DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)
	require.Contains(t, got, "ALTER VIEW [dbo].[v] AS SELECT 1;;")
	require.Contains(t, got, "ALTER PROCEDURE [dbo].[p] AS SELECT 1;")

	renderers := Engine.ObjectDefinitions()
	view, err := renderers.View("dbo", &metadata.ViewMetadata{Name: "v", Definition: "CREATE VIEW [dbo].[v] AS SELECT 1;"})
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW [dbo].[v] AS SELECT 1;;\n\nGO\n\n", view)
	function, err := renderers.Function("dbo", &metadata.FunctionMetadata{Name: "f", Definition: "ALTER FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END"})
	require.NoError(t, err)
	require.Equal(t, "ALTER FUNCTION [dbo].[f]() RETURNS int AS BEGIN RETURN 1 END\n\nGO\n\n", function)
	procedure, err := renderers.Procedure("dbo", &metadata.ProcedureMetadata{Name: "p", Definition: "CREATE PROCEDURE [dbo].[p] AS SELECT 1"})
	require.NoError(t, err)
	require.Equal(t, "CREATE PROCEDURE [dbo].[p] AS SELECT 1\n\nGO\n\n", procedure)
}
