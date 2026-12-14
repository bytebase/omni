package parser

import (
	"errors"
	"testing"
)

// TestConstraintAttributes pins the constraint attributes of PostgreSQL 8.0,
// which Redshift forked, and that the later NOT VALID and NO INHERIT are
// refused. Redshift documents no attribute for its constraints.
func TestConstraintAttributes(t *testing.T) {
	tests := []struct {
		sql     string
		message string // "" when Parse accepts the statement
	}{
		{"CREATE TABLE n (id int, PRIMARY KEY (id) NOT VALID)", `syntax error at or near "NOT"`},
		{"CREATE TABLE n (id int, UNIQUE (id) NO INHERIT)", `syntax error at or near "NO"`},
		{"CREATE TABLE n (id int, FOREIGN KEY (id) REFERENCES t NO INHERIT)", `syntax error at or near "NO"`},
		{"ALTER TABLE t ADD CONSTRAINT x PRIMARY KEY (x) NOT VALID", `syntax error at or near "NOT"`},
		{"CREATE TABLE n (id int, PRIMARY KEY (id) NOT DEFERRABLE INITIALLY DEFERRED)", "constraint declared INITIALLY DEFERRED must be DEFERRABLE"},
		{"CREATE TABLE n (id int, PRIMARY KEY (id) DEFERRABLE NOT DEFERRABLE)", "conflicting constraint properties"},
		{"CREATE TABLE n (id int REFERENCES t NOT VALID)", `syntax error at or near "VALID"`},
		{"CREATE TABLE n (id int REFERENCES t NO INHERIT)", `syntax error at or near "NO"`},
		{"ALTER TABLE t ADD COLUMN id int REFERENCES t NOT VALID", `syntax error at or near "VALID"`},
		{"CREATE TABLE n (id int, PRIMARY KEY (id))", ""},
		{"CREATE TABLE n (id int REFERENCES t (id))", ""},
		{"CREATE TABLE n (id int REFERENCES t DEFERRABLE INITIALLY DEFERRED)", ""},
	}
	for _, tt := range tests {
		t.Run(tt.sql, func(t *testing.T) {
			_, err := Parse(tt.sql)
			if tt.message == "" {
				if err != nil {
					t.Fatalf("Parse: %v", err)
				}
				return
			}
			var pe *ParseError
			if !errors.As(err, &pe) {
				t.Fatalf("Parse error = %v, want %q", err, tt.message)
			}
			if pe.Message != tt.message {
				t.Errorf("message = %q, want %q", pe.Message, tt.message)
			}
		})
	}
}
