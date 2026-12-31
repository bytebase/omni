package catalog

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/parser"
)

const notForReplication = "NOT FOR REPLICATION"

// TriggerParts returns the parts a CREATE TRIGGER on a table or view states.
// The statement is split at its keywords and not parsed. ok is false for any
// other statement.
func TriggerParts(statement string) (trigger *metadata.TriggerMetadata, ok bool) {
	tokens := parser.Tokenize(statement)
	word := func(i int) string { return strings.ToUpper(statement[tokens[i].Loc:tokens[i].End]) }
	find := func(i int, words ...string) int {
		for i < len(tokens) && !slices.Contains(words, word(i)) {
			i++
		}
		return i
	}
	on := find(find(0, "TRIGGER"), "ON")
	with := on + 2
	for with+1 < len(tokens) && word(with) == "." {
		with += 2
	}
	timing := find(with, "FOR", "AFTER", "INSTEAD")
	as := find(timing, "AS")
	if as+1 >= len(tokens) {
		return nil, false
	}
	// A trigger fires once for a statement, whatever rows it changes.
	trigger = &metadata.TriggerMetadata{Timing: "AFTER", Level: "STATEMENT"}
	events := timing + 1
	if word(timing) == "INSTEAD" {
		trigger.Timing = "INSTEAD OF"
		events++
	}
	if with < timing {
		trigger.Clauses = []string{statement[tokens[with].Loc:tokens[timing-1].End]}
	}
	end := find(events, "NOT", "AS")
	if end < as {
		trigger.Clauses = append(trigger.Clauses, notForReplication)
	}
	for i := events; i < end; i++ {
		if word(i) == "," {
			trigger.Event += " OR "
		} else {
			trigger.Event += word(i)
		}
	}
	trigger.Body = strings.TrimSpace(statement[tokens[as].End:])
	return trigger, true
}

// upgradedTrigger returns a trigger by its parts: trigger itself, or the parts
// of the CREATE TRIGGER that an older sync stored as the body.
func upgradedTrigger(trigger *metadata.TriggerMetadata) *metadata.TriggerMetadata {
	if trigger.GetLevel() != "" {
		return trigger
	}
	parts, ok := TriggerParts(trigger.GetBody())
	if !ok {
		return trigger
	}
	parts.Name = trigger.GetName()
	parts.Comment = trigger.GetComment()
	parts.SkipDump = trigger.GetSkipDump()
	parts.Disabled = trigger.GetDisabled()
	return parts
}

// triggerStatement returns the CREATE TRIGGER that makes trigger on relation.
// Its schema and names are those of today: the text SQL Server keeps still has
// the ones from before a rename. An encrypted trigger is a comment saying so.
func triggerStatement(schema, relation string, trigger *metadata.TriggerMetadata) string {
	trigger = upgradedTrigger(trigger)
	if trigger.GetLevel() == "" {
		return trigger.GetBody()
	}
	var b strings.Builder
	b.WriteString("CREATE TRIGGER " + quote(schema) + "." + quote(trigger.GetName()) + " ON " + quote(schema) + "." + quote(relation))
	for _, clause := range trigger.GetClauses() {
		if clause != notForReplication {
			b.WriteString("\n" + clause)
		}
	}
	b.WriteString("\n" + trigger.GetTiming() + " " + strings.NewReplacer(" OR ", ", ", ",", ", ").Replace(trigger.GetEvent()))
	if slices.Contains(trigger.GetClauses(), notForReplication) {
		b.WriteString("\n" + notForReplication)
	}
	b.WriteString("\nAS\n" + trigger.GetBody())
	return b.String()
}

// RenamedModule returns the CREATE statement of a procedure or function
// with its name of today: SQL Server keeps the text from before a rename.
func RenamedModule(statement, schema, name string) string {
	lexer := parser.NewLexer(statement)
	for token := lexer.NextToken(); token.Type != 0; token = lexer.NextToken() {
		switch strings.ToUpper(statement[token.Loc:token.End]) {
		case "PROCEDURE", "PROC", "FUNCTION":
		default:
			continue
		}
		first := lexer.NextToken()
		last := first
		for next := lexer.NextToken(); next.Type == '.'; next = lexer.NextToken() {
			last = lexer.NextToken()
		}
		if last.Type == 0 || last.Str == name {
			return statement
		}
		return statement[:first.Loc] + quote(schema) + "." + quote(name) + statement[last.End:]
	}
	return statement
}
