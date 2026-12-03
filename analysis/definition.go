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

// The object definers below write the DDL of one object of the schema named
// schema, which an engine without schemas ignores.

// TableDefiner writes a table's DDL with the sequences it owns.
type TableDefiner interface {
	TableDefinition(schema string, table *metadata.TableMetadata, sequences []*metadata.SequenceMetadata) (string, error)
}

// ViewDefiner writes a view's DDL.
type ViewDefiner interface {
	ViewDefinition(schema string, view *metadata.ViewMetadata) (string, error)
}

// MaterializedViewDefiner writes a materialized view's DDL.
type MaterializedViewDefiner interface {
	MaterializedViewDefinition(schema string, view *metadata.MaterializedViewMetadata) (string, error)
}

// FunctionDefiner writes a function's DDL.
type FunctionDefiner interface {
	FunctionDefinition(schema string, function *metadata.FunctionMetadata) (string, error)
}

// ProcedureDefiner writes a procedure's DDL.
type ProcedureDefiner interface {
	ProcedureDefinition(schema string, procedure *metadata.ProcedureMetadata) (string, error)
}

// SequenceDefiner writes a sequence's DDL.
type SequenceDefiner interface {
	SequenceDefinition(schema string, sequence *metadata.SequenceMetadata) (string, error)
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
