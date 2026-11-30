package analysis

// LiteralWriter writes names and values as the engine's SQL text, such as the
// INSERT statements that export a query result.
type LiteralWriter interface {
	// QuoteIdentifier returns name as a quoted identifier.
	QuoteIdentifier(name string) string
	// StringLiteral returns s as an expression that evaluates to s, or an error
	// when the engine's strings cannot hold s.
	StringLiteral(s string) (string, error)
	// BytesLiteral returns b as an expression that evaluates to the binary
	// value b.
	BytesLiteral(b []byte) string
}
