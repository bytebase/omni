package analysis

// ValidateQuery reports whether script may run in the SQL editor's read-only
// mode, and whether it returns data: (readOnly, returnsData, error).
//
// The Cosmos DB query language has no DML or DDL; every statement the parser
// accepts is a SELECT-shaped query, so a successful parse is both verdicts and a
// syntax error, returned as the parser's own, is the only refusal.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	if _, err := parseQuery(script); err != nil {
		return false, false, err
	}
	return true, true, nil
}
