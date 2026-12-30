package compat

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// A DatabricksAnswer is how a Databricks SQL warehouse finished one request:
// the message of the error it failed with, or "" when it succeeded.
type DatabricksAnswer struct {
	Failed  bool
	Message string
}

// databricksSentinel is a literal the parser's AST builder refuses, so a text
// holding it never runs, whatever else the text holds.
const databricksSentinel = "omni sentinel"

// DatabricksVerdict asks a Databricks SQL warehouse whether it takes a
// statement's syntax, without running the statement. ask sends one request;
// its error means the warehouse gave no answer.
//
// The warehouse has no command that only parses, and a statement of the corpus
// may drop, grant or load something, so none is sent as it is. Each probe is a
// text that fails, or stops, before anything runs:
//
//   - The statement in a script, before SELECT DATE'omni sentinel'. The parser
//     builds the whole script's tree before the script starts, and refuses the
//     literal while it does, so the script never starts. An error that names
//     the literal says the statement before it parsed and passed the builder's
//     own checks. Any other error is the statement's, and a rejection.
//   - The statement with a stray ")" on a line of its own, sent when the script
//     took it: a script also takes LEAVE, IF, or two statements, which are no
//     statement by themselves. A syntax error at the ")" says the text before it
//     is one. ANTLR may also give up earlier on a text it could have read
//     to the ")", so an earlier error is settled by EXPLAIN of the statement,
//     which plans a command and does not run it.
//   - SET, RESET, REFRESH, ADD and LIST read the rest of the text as their
//     argument, the script's too, so EXPLAIN alone judges them.
//
// An unbound parameter marker is reported after the text parsed, and so is a
// feature the workspace has turned off: both are acceptances. BEGIN ATOMIC
// cannot sit inside a script, so the second probe alone judges it, which leaves
// out the builder's checks of what it holds.
//
// An answer none of this explains comes back as an error, so the caller fails
// rather than records agreement.
func DatabricksVerdict(statement string, ask func(sql string) (DatabricksAnswer, error)) (string, error) {
	if strings.Contains(statement, databricksSentinel) {
		return "", errors.New("the statement holds the probe's own literal")
	}
	explained, explain := databricksExplained(statement)
	if databricksTakesTheRest(explain) {
		a, err := ask(explained)
		if err != nil {
			return "", err
		}
		if a.Failed && !databricksReadsOn(databricksCondition(a.Message)) {
			return databricksRejected(a)
		}
		return Accept, nil
	}

	body := strings.TrimRight(statement, "; \t\r\n")
	a, err := ask("BEGIN\n" + body + "\n;\nSELECT DATE'" + databricksSentinel + "';\nEND")
	if err != nil {
		return "", err
	}
	if !a.Failed {
		return "", errors.New("the script probe ran, which its literal does not allow")
	}
	switch condition := databricksCondition(a.Message); {
	case condition == "INVALID_TYPED_LITERAL" && strings.Contains(a.Message, "'"+databricksSentinel+"'"),
		databricksReadsOn(condition),
		condition == "UNSUPPORTED_FEATURE.SQL_SCRIPTING_WITH_NESTED_ATOMIC_BODY" && databricksWord(statement) == "BEGIN":
	default:
		return databricksRejected(a)
	}

	a, err = ask(statement + "\n)")
	if err != nil {
		return "", err
	}
	switch condition := databricksCondition(a.Message); {
	case !a.Failed:
		return "", errors.New("the statement ran with a stray ) after it")
	case condition == "PARSE_SYNTAX_ERROR":
		if strings.Contains(a.Message, fmt.Sprintf("(line %d, pos 0)", strings.Count(statement, "\n")+2)) {
			return Accept, nil
		}
	case condition == "INVALID_STATEMENT_OR_CLAUSE":
		// The ")" sent the text to the rule that names the Hive commands Spark
		// does not support, which reads any tail. The script did not.
	default:
		return "", fmt.Errorf("the statement with a stray ) answered %q", a.Message)
	}
	if databricksWord(statement) == "BEGIN" {
		return Reject, nil // EXPLAIN takes no script
	}
	a, err = ask(explained)
	if err != nil {
		return "", err
	}
	if !a.Failed || databricksReadsOn(databricksCondition(a.Message)) {
		return Accept, nil
	}
	if databricksCondition(a.Message) != "PARSE_SYNTAX_ERROR" {
		return "", fmt.Errorf("EXPLAIN of a statement the script took answered %q", a.Message)
	}
	return Reject, nil
}

var (
	databricksSkip      = regexp.MustCompile(`(?s)^(?:\s|--[^\n]*(?:\n|$)|/\*.*?\*/)+`)
	databricksFirst     = regexp.MustCompile(`^[A-Za-z]+`)
	databricksExplain   = regexp.MustCompile(`(?i)^\s*EXPLAIN\s+(?:(?:LOGICAL|FORMATTED|EXTENDED|CODEGEN|COST)\s+)?`)
	databricksErrorName = regexp.MustCompile(`^\s*\[([A-Za-z0-9_.]+)\]`)
)

// databricksExplained returns the EXPLAIN of a statement, which is the
// statement itself where it is an EXPLAIN, and what that EXPLAIN explains.
func databricksExplained(statement string) (sql, explained string) {
	if m := databricksExplain.FindString(statement); m != "" {
		return statement, statement[len(m):]
	}
	return "EXPLAIN " + statement, statement
}

// databricksReadsOn reports whether a condition says that the parser read the
// statement and stopped for want of something outside it.
func databricksReadsOn(condition string) bool {
	switch condition {
	case "UNBOUND_SQL_PARAMETER", "FEATURE_NOT_ENABLED", "UC_SECRETS_NOT_ENABLED":
		return true
	}
	return false
}

func databricksTakesTheRest(statement string) bool {
	switch databricksWord(statement) {
	case "SET", "RESET", "REFRESH", "ADD", "LIST":
		return true
	}
	return false
}

// databricksWord is the statement's first word, in upper case.
func databricksWord(statement string) string {
	return strings.ToUpper(databricksFirst.FindString(databricksSkip.ReplaceAllString(statement, "")))
}

// databricksCondition is the error condition a message starts with, or "".
func databricksCondition(message string) string {
	if m := databricksErrorName.FindStringSubmatch(message); m != nil {
		return m[1]
	}
	return ""
}

// databricksRejected reads an error the parser raised for the statement
// itself. A few of the builder's checks have no condition ("Operation not
// allowed: ...", "requirement failed: ..."). A message that is empty or that
// blames the service is no verdict.
func databricksRejected(a DatabricksAnswer) (string, error) {
	switch condition := databricksCondition(a.Message); {
	case strings.TrimSpace(a.Message) == "",
		strings.HasPrefix(condition, "INTERNAL_ERROR"),
		condition == "REQUEST_LIMIT_EXCEEDED", condition == "RESOURCE_EXHAUSTED":
		return "", fmt.Errorf("the warehouse answered %q", a.Message)
	}
	return Reject, nil
}
