package catalog

import (
	"errors"
	"testing"
)

func TestColumnConstraintAttributes(t *testing.T) {
	tests := []struct {
		column               string
		deferrable, deferred bool
		err                  string
	}{
		{column: "a int PRIMARY KEY DEFERRABLE", deferrable: true},
		{column: "a int UNIQUE DEFERRABLE INITIALLY DEFERRED", deferrable: true, deferred: true},
		{column: "a int UNIQUE INITIALLY DEFERRED", deferrable: true, deferred: true},
		{column: "a int PRIMARY KEY NOT DEFERRABLE INITIALLY IMMEDIATE"},
		{column: "a int UNIQUE DEFERRABLE NOT NULL", deferrable: true},
		{column: "a int NOT NULL DEFERRABLE", err: "misplaced DEFERRABLE clause"},
		{column: "a int UNIQUE NOT NULL INITIALLY DEFERRED", err: "misplaced INITIALLY DEFERRED clause"},
		{column: "a int UNIQUE DEFERRABLE NOT DEFERRABLE", err: "multiple DEFERRABLE/NOT DEFERRABLE clauses not allowed"},
		{column: "a int UNIQUE INITIALLY DEFERRED INITIALLY IMMEDIATE", err: "multiple INITIALLY IMMEDIATE/DEFERRED clauses not allowed"},
		{column: "a int UNIQUE NOT DEFERRABLE INITIALLY DEFERRED", err: "constraint declared INITIALLY DEFERRED must be DEFERRABLE"},
		{column: "a int UNIQUE INITIALLY DEFERRED NOT DEFERRABLE", err: "constraint declared INITIALLY DEFERRED must be DEFERRABLE"},
	}
	for _, tt := range tests {
		t.Run(tt.column, func(t *testing.T) {
			c, err := LoadSQL("CREATE TABLE t (" + tt.column + ")")
			if tt.err != "" {
				var catErr *Error
				if !errors.As(err, &catErr) || catErr.Code != CodeSyntaxError || catErr.Message != tt.err {
					t.Errorf("error %v, want %s %q", err, CodeSyntaxError, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, con := range c.ConstraintsOf(c.GetRelation("public", "t").OID) {
				if con.Type == ConstraintNotNull {
					continue
				}
				if con.Deferrable != tt.deferrable || con.Deferred != tt.deferred {
					t.Errorf("%s: DEFERRABLE %v, INITIALLY DEFERRED %v; want %v, %v", con.Name, con.Deferrable, con.Deferred, tt.deferrable, tt.deferred)
				}
			}
		})
	}
}
