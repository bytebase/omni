package compat

import (
	"errors"
	"fmt"
	"strings"
)

// snowflakeTail is what SnowflakeVerdict adds to a statement: the end of it,
// and a parenthesis no statement starts with.
const snowflakeTail = "\n;)"

// SnowflakeVerdict asks a Snowflake account whether it takes a statement's
// syntax, without running the statement. ask sends one request and returns the
// number and the message of the error it failed with, or 0 when it succeeded;
// its own error means the account gave no answer.
//
// The account has no command that only parses, and a statement of the corpus may
// drop or grant something, so the request is the statement with ";)" on a line
// of its own. The account parses a whole request before it runs any of it, so
// the request always fails. It names every syntax error it finds: the ")" alone
// when the statement parsed, and the statement's own otherwise.
//
// Only syntax is judged. The account checks the name and the value of most
// properties after it has parsed a statement, so ALTER TABLE a SET zzz = 1 is
// accepted. Two statements with a semicolon between them read as one.
func SnowflakeVerdict(statement string, ask func(sql string) (number int, message string, err error)) (string, error) {
	statement = strings.TrimRight(strings.TrimSpace(statement), "; \t\r\n")
	for _, comment := range []string{"--", "//", "/*"} {
		if strings.HasPrefix(statement, comment) {
			// The account drops it before it counts the lines.
			return "", errors.New("the statement starts with a comment, which moves the line of the probe's error")
		}
	}
	if strings.LastIndex(statement, "/*") > strings.LastIndex(statement, "*/") {
		return "", errors.New("the statement leaves a comment open, which would hide the probe's ;)")
	}
	number, message, err := ask(statement + snowflakeTail)
	if err != nil {
		return "", err
	}
	switch number {
	case 0:
		return "", errors.New("the probe ran, which its ) does not allow")
	case 1003:
		line := strings.Count(statement+snowflakeTail, "\n") + 1
		if message == fmt.Sprintf("SQL compilation error:\nsyntax error line %d at position 1 unexpected ')'.", line) {
			return Accept, nil
		}
		return Reject, nil
	case 921: // parse error line 2 at position 2 unexpected end of SQL statement
		return Reject, nil
	}
	return "", fmt.Errorf("the account answered %06d %q", number, message)
}
