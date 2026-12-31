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
	options := on + 2
	for options+1 < len(tokens) && word(options) == "." {
		options += 2
	}
	timing := find(options, "FOR", "AFTER", "INSTEAD")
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
	if options < timing {
		trigger.Options = statement[tokens[options].Loc:tokens[timing-1].End]
	}
	end := find(events, "NOT", "AS")
	if end < as {
		trigger.Options = strings.TrimSpace(trigger.Options + " " + notForReplication)
	}
	for i := events; i < end; i++ {
		trigger.Event += word(i)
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
	options, replication := strings.CutSuffix(trigger.GetOptions(), notForReplication)
	var b strings.Builder
	b.WriteString("CREATE TRIGGER " + quote(schema) + "." + quote(trigger.GetName()) + " ON " + quote(schema) + "." + quote(relation))
	if options = strings.TrimSpace(options); options != "" {
		b.WriteString("\n" + options)
	}
	b.WriteString("\n" + trigger.GetTiming() + " " + strings.ReplaceAll(trigger.GetEvent(), ",", ", "))
	if replication {
		b.WriteString("\n" + notForReplication)
	}
	b.WriteString("\nAS\n" + trigger.GetBody())
	return b.String()
}

// RenamedModule returns the CREATE statement of a view, procedure or function
// with its name of today: SQL Server keeps the text from before a rename.
func RenamedModule(statement, schema, name string) string {
	lexer := parser.NewLexer(statement)
	for token := lexer.NextToken(); token.Type != 0; token = lexer.NextToken() {
		switch strings.ToUpper(statement[token.Loc:token.End]) {
		case "VIEW", "PROCEDURE", "PROC", "FUNCTION":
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
