package parser

import (
	"errors"
	"testing"
)

// TestRoutineBodyRefusals holds a body's refusals to the code and message
// mariadb:11.8.8 answers.
func TestRoutineBodyRefusals(t *testing.T) {
	for sql, want := range map[string]ParseError{
		"CREATE TRIGGER tr AFTER INSERT ON t FOR EACH ROW SET NEW.v = 1":              {Code: 1362, Message: "Updating of NEW row is not allowed in after trigger"},
		"CREATE TRIGGER tr AFTER UPDATE ON t FOR EACH ROW SET OLD.v = 1":              {Code: 1362, Message: "Updating of OLD row is not allowed in trigger"},
		"CREATE TRIGGER tr BEFORE UPDATE ON t FOR EACH ROW SET OLD.v = 1":             {Code: 1362, Message: "Updating of OLD row is not allowed in trigger"},
		"CREATE TRIGGER tr BEFORE DELETE ON t FOR EACH ROW SET @x = NEW.v":            {Code: 1363, Message: "There is no NEW row in on DELETE trigger"},
		"CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET @x = OLD.v":            {Code: 1363, Message: "There is no OLD row in on INSERT trigger"},
		"CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SELECT 1":                  {Code: 1415, Message: "Not allowed to return a result set from a trigger"},
		"CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN SELECT 1; RETURN 1; END": {Code: 1415, Message: "Not allowed to return a result set from a function"},
	} {
		_, err := Parse(sql)
		var pe *ParseError
		if !errors.As(err, &pe) || pe.Code != want.Code || pe.Message != want.Message {
			t.Errorf("Parse(%q) = %v, want %d %s", sql, err, want.Code, want.Message)
		}
	}
}
