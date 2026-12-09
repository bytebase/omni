package analysis

// SessionSchemaResolver names the schema an engine's session resolves
// unqualified names in, the DefaultSchema for a statement run on it.
type SessionSchemaResolver interface {
	// SessionSchema returns the schema of a session connected to database on
	// which the caller selected schema selected (driver.QueryOptions.Schema;
	// empty selects none). ok is false when it is the login's own default,
	// which the caller cannot see. An engine without schemas returns "".
	SessionSchema(database, selected string) (schema string, ok bool)
}

// Execution is how an engine runs what a caller sends, where that differs
// from running a script statement by statement, planning a statement without
// running it, and creating a database while connected to another.
type Execution struct {
	// ScriptScoped is set when a script's statements share one scope, as a
	// SQL Server variable lives as long as its batch, so a script runs whole.
	ScriptScoped bool
	// ExplainRuns is set when the engine plans a statement only by running
	// it, as Elasticsearch profiles a search, so an explain reads what the
	// statement reads.
	ExplainRuns bool
	// CreateDatabaseInDatabase is set when the script DatabaseCreator writes
	// runs connected to the database it creates, as MongoDB creates a database
	// by creating its first collection there.
	CreateDatabaseInDatabase bool
}

// ExecutionDescriber is an engine whose Execution is not the zero one.
type ExecutionDescriber interface {
	Execution() Execution
}
