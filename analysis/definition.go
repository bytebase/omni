package analysis

import "github.com/bytebase/omni/metadata"

// DefinitionOptions are what a caller chooses about a database's definition.
type DefinitionOptions struct {
	// SDLFormat writes the declarative form a declarative release reads. An
	// engine without one writes its restore script.
	SDLFormat bool
	// PrintHeader adds the session settings a client needs to run the restore
	// script, for an engine that has any. The declarative form has none.
	PrintHeader bool
}

// Definitions are an engine's writers of the DDL of a synced database and its
// objects, nil for one the engine does not offer.
type Definitions struct {
	// Database writes the DDL that recreates the database.
	Database func(*metadata.DatabaseSchemaMetadata, DefinitionOptions) (string, error)
	// MultiFile writes the database's declarative definition as a file per
	// object.
	MultiFile func(*metadata.DatabaseSchemaMetadata) ([]SDLFile, error)
	// Schema writes the DDL that creates a schema.
	Schema func(*metadata.SchemaMetadata) (string, error)

	// The writers below render one object of a synced schema. Each takes the
	// name of the object's schema first, which an engine without schemas
	// ignores.

	// Table also takes the sequences the table owns.
	Table            func(string, *metadata.TableMetadata, []*metadata.SequenceMetadata) (string, error)
	View             func(string, *metadata.ViewMetadata) (string, error)
	MaterializedView func(string, *metadata.MaterializedViewMetadata) (string, error)
	Function         func(string, *metadata.FunctionMetadata) (string, error)
	Procedure        func(string, *metadata.ProcedureMetadata) (string, error)
	Sequence         func(string, *metadata.SequenceMetadata) (string, error)
}

// Definer writes the DDL of a synced database and its objects.
type Definer interface {
	Definitions() Definitions
}

// SDLFiles converts the files a catalog writes, and passes err through.
func SDLFiles[F ~struct {
	Name    string
	Content string
}](files []F, err error) ([]SDLFile, error) {
	var out []SDLFile
	for _, file := range files {
		f := struct{ Name, Content string }(file)
		out = append(out, SDLFile{Path: f.Name, Text: f.Content})
	}
	return out, err
}
