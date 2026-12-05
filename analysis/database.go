package analysis

import "fmt"

// CreateDatabaseRequest is a database to create and the options it is created
// with. A field the engine's script quotes is escaped; the others, such as an
// unquoted name or a MySQL character set, are written as given.
type CreateDatabaseRequest struct {
	Name         string
	CharacterSet string
	Collation    string
	Owner        string
	// Cluster is the ClickHouse cluster the database is created on, or empty.
	Cluster string
	// Collection is the first collection of a MongoDB database, whose creation
	// creates the database.
	Collection string
	// ConnectedUser is the user the script runs as, or empty when unknown.
	ConnectedUser string
	// LowerCaseTableNames is the server's lower_case_table_names setting on
	// MySQL, MariaDB and OceanBase, which decides the case Name is stored in.
	LowerCaseTableNames int
}

// DatabaseCreator writes the script that creates a database.
type DatabaseCreator interface {
	// CheckCreateDatabase returns an error for a request the engine refuses:
	// a character set, collation or owner the engine does not take, or one it
	// requires and request lacks.
	CheckCreateDatabase(request CreateDatabaseRequest) error
	// CreateDatabase returns the script that creates the database named by
	// CreatedDatabaseName.
	CreateDatabase(request CreateDatabaseRequest) string
}

// DatabaseNameFolder is a DatabaseCreator whose engine stores a database name
// in another case than the request gives it.
type DatabaseNameFolder interface {
	// DatabaseName returns the name the engine stores request.Name under.
	DatabaseName(request CreateDatabaseRequest) string
}

// InCreatedDatabase is a DatabaseCreator whose script runs connected to the
// database it creates, as MongoDB creates a database by creating its first
// collection there.
type InCreatedDatabase interface {
	RunsInCreatedDatabase()
}

// CreatedDatabaseName returns the name of the database creator creates for
// request.
func CreatedDatabaseName(creator DatabaseCreator, request CreateDatabaseRequest) string {
	if folder, ok := creator.(DatabaseNameFolder); ok {
		return folder.DatabaseName(request)
	}
	return request.Name
}

// RequireCharacterSetAndCollation is the check of an engine whose database
// takes both a character set and a collation; engine names it in the error.
func RequireCharacterSetAndCollation(engine string, request CreateDatabaseRequest) error {
	if request.CharacterSet == "" {
		return fmt.Errorf("character set missing for %s", engine)
	}
	if request.Collation == "" {
		return fmt.Errorf("collation missing for %s", engine)
	}
	return nil
}

// RejectCharacterSetAndCollation is the check of an engine whose database
// takes neither a character set nor a collation.
func RejectCharacterSetAndCollation(engine string, request CreateDatabaseRequest) error {
	if request.CharacterSet != "" {
		return fmt.Errorf("%s does not support character set, but got %s", engine, request.CharacterSet)
	}
	if request.Collation != "" {
		return fmt.Errorf("%s does not support collation, but got %s", engine, request.Collation)
	}
	return nil
}

// RequireOwner is the check of an engine whose database is created with an
// owner.
func RequireOwner(engine string, request CreateDatabaseRequest) error {
	if request.Owner == "" {
		return fmt.Errorf("database owner is required for %s", engine)
	}
	return nil
}
