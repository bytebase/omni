package catalog

import (
	"errors"
	"testing"
)

// TestUndefinedFunctionMessage holds the types func_signature_string names
// in the refusal (42883) of a function that does not exist. Every message
// here is what postgres:12.22 and postgres:18.7 answered.
func TestUndefinedFunctionMessage(t *testing.T) {
	tests := []struct {
		name, setup, sql, want string
	}{
		{"column type", "CREATE TABLE tm (a text);", "CREATE VIEW vm AS SELECT abs(a) FROM tm", "function abs(text) does not exist"},
		{"literals", "", "CREATE VIEW vm AS SELECT nosuch(1, 'a'::varchar(3), NULL)", "function nosuch(integer, character varying, unknown) does not exist"},
		{"trigger function", "CREATE TABLE t (a int);", "CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION nosuchfn()", "function nosuchfn() does not exist"},
		{"wrapper handler", "", "CREATE FOREIGN DATA WRAPPER w2 HANDLER nosuchh", "function nosuchh() does not exist"},
		{"access method handler", "", "CREATE ACCESS METHOD am2 TYPE TABLE HANDLER nosuchh", "function nosuchh(internal) does not exist"},
		{"wrapper validator", "", "CREATE FOREIGN DATA WRAPPER w3 VALIDATOR nosuchv", "function nosuchv(text[], oid) does not exist"},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execStatements(t, c, tt.setup)
			var catErr *Error
			if err := firstExecError(c, tt.sql); !errors.As(err, &catErr) || catErr.Code != CodeUndefinedFunction || catErr.Message != tt.want {
				t.Errorf("%s/%d: got %v, want 42883 %q", tt.name, v, err, tt.want)
			}
		}
	}
}
