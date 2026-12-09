package analysis

import "github.com/bytebase/omni/metadata"

// DefinitionOptions are what a caller chooses about a database's definition.
type DefinitionOptions struct {
	// SDLFormat writes the declarative form a declarative release reads. An
	// engine without one writes its restore script.
	SDLFormat bool
}

// DefinitionFile is one file of a database's declarative definition.
type DefinitionFile struct {
	// Name is the file's path, such as "schemas/public/tables/users.sql".
	Name    string
	Content string
}

// DatabaseDefiner writes the DDL that recreates a synced database.
type DatabaseDefiner interface {
	DatabaseDefinition(database *metadata.DatabaseSchemaMetadata, options DefinitionOptions) (string, error)
}

// MultiFileDefiner writes a synced database's declarative definition as a
// file per object.
type MultiFileDefiner interface {
	MultiFileDefinition(database *metadata.DatabaseSchemaMetadata) ([]DefinitionFile, error)
}

// SchemaDefiner writes the DDL that creates a schema.
type SchemaDefiner interface {
	SchemaDefinition(schema *metadata.SchemaMetadata) (string, error)
}

// ObjectDefinitions are an engine's renderers of one object of a synced
// schema, nil for a kind the engine does not render. Each takes the name of
// the object's schema first, which an engine without schemas ignores.
type ObjectDefinitions struct {
	// Table also takes the sequences the table owns.
	Table            func(string, *metadata.TableMetadata, []*metadata.SequenceMetadata) (string, error)
	View             func(string, *metadata.ViewMetadata) (string, error)
	MaterializedView func(string, *metadata.MaterializedViewMetadata) (string, error)
	Function         func(string, *metadata.FunctionMetadata) (string, error)
	Procedure        func(string, *metadata.ProcedureMetadata) (string, error)
	Sequence         func(string, *metadata.SequenceMetadata) (string, error)
}

// ObjectDefiner writes the DDL of one object of a synced schema.
type ObjectDefiner interface {
	ObjectDefinitions() ObjectDefinitions
}

// DefinitionFiles converts the files a catalog writes, and passes err through.
func DefinitionFiles[F ~struct {
	Name    string
	Content string
}](files []F, err error) ([]DefinitionFile, error) {
	var out []DefinitionFile
	for _, file := range files {
		out = append(out, DefinitionFile(file))
	}
	return out, err
}
