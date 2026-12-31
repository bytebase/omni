package catalog

import (
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	oracleparser "github.com/bytebase/omni/oracle/parser"
)

// nonEditionable is the one option the statement writes before TRIGGER.
const nonEditionable = "NONEDITIONABLE"

// TriggerParts returns the parts a CREATE TRIGGER on a table or view states.
// The statement is split at its keywords and not parsed. ok is false for any
// other statement, and for a trigger on a nested table.
func TriggerParts(statement string) (trigger *metadatapb.TriggerMetadata, ok bool) {
	tokens := oracleparser.Tokenize(statement)
	depth := 0
	word := func(i int) string { return strings.ToUpper(statement[tokens[i].Loc:tokens[i].End]) }
	// find returns the first of the words from i on that is outside
	// parentheses, or the end of the statement.
	find := func(i int, words ...string) int {
		for ; i < len(tokens); i++ {
			switch w := word(i); {
			case depth == 0 && slices.Contains(words, w):
				return i
			case w == "(":
				depth++
			case w == ")":
				depth--
			default:
			}
		}
		return i
	}
	text := func(from, to int) string {
		if from >= to {
			return ""
		}
		return statement[tokens[from].Loc:tokens[to-1].End]
	}
	body := []string{"BEGIN", "DECLARE", "CALL", "COMPOUND", "<<"}

	keyword := find(0, "TRIGGER")
	// The name may be a word such as BEFORE.
	name := keyword + 1
	if name+1 < len(tokens) && word(name) == "IF" && word(name+1) == "NOT" {
		name += 3
	}
	for name+2 < len(tokens) && word(name+1) == "." {
		name += 2
	}
	timing := find(name+1, "BEFORE", "AFTER", "INSTEAD", "FOR")
	on := find(timing, "ON")
	if on+1 >= len(tokens) || word(on+1) == "NESTED" {
		return nil, false
	}
	trigger = &metadatapb.TriggerMetadata{Timing: word(timing), Level: "STATEMENT"}
	events := timing + 1
	if trigger.Timing == "INSTEAD" {
		trigger.Timing, trigger.Level = "INSTEAD OF", "ROW"
		events++
	}
	for i := events; i < on; i++ {
		if i > events && word(i) != "," {
			trigger.Event += " "
		}
		if event := text(i, i+1); strings.HasPrefix(event, `"`) {
			trigger.Event += event
		} else {
			trigger.Event += strings.ToUpper(event)
		}
	}
	clause := on + 2
	for clause+1 < len(tokens) && word(clause) == "." {
		clause += 2
	}
	if clause < len(tokens) && word(clause) == "REFERENCING" {
		// OLD, NEW or PARENT, AS or not, and a name that may be any word.
		first := clause + 1
		for clause = first; clause+1 < len(tokens) && slices.Contains([]string{"OLD", "NEW", "PARENT"}, word(clause)); clause += 2 {
			if word(clause+1) == "AS" {
				clause++
			}
		}
		clause = min(clause, len(tokens))
		trigger.Referencing = text(first, clause)
	}
	// Each clause is read by its own form: a trigger it names may be called ENABLE.
header:
	for clause < len(tokens) {
		first := clause
		clause++
		switch word(first) {
		case "FOR":
			clause = min(len(tokens), clause+2)
			trigger.Level = "ROW"
		case "ENABLE":
		case "DISABLE":
			trigger.Disabled = true
		case "FOLLOWS", "PRECEDES":
			clause++
			for clause+1 < len(tokens) && (word(clause) == "." || word(clause) == ",") {
				clause += 2
			}
			clause = min(len(tokens), clause)
			trigger.Options = strings.TrimSpace(trigger.Options + " " + text(first, clause))
		case "FORWARD", "REVERSE", "CROSSEDITION":
			trigger.Options = strings.TrimSpace(trigger.Options + " " + text(first, clause))
		default:
			clause = first
			break header
		}
	}
	if keyword > 0 && word(keyword-1) == nonEditionable {
		trigger.Options = strings.TrimSpace(nonEditionable + " " + trigger.Options)
	}
	start := clause
	if start < len(tokens) && word(start) == "WHEN" {
		start = find(start, body...)
		trigger.Condition = text(clause+2, start-1)
	}
	if start == len(tokens) || !slices.Contains(body, word(start)) {
		return nil, false
	}
	trigger.Body = strings.TrimSpace(statement[tokens[start].Loc:])
	return trigger, true
}

// upgradedTrigger returns a trigger by its parts: trigger itself, or the parts
// of the CREATE TRIGGER that an older sync stored as the body.
func upgradedTrigger(trigger *metadatapb.TriggerMetadata) *metadatapb.TriggerMetadata {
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
	parts.Disabled = parts.Disabled || trigger.GetDisabled()
	return parts
}

// triggerStatement returns the CREATE TRIGGER that makes trigger on relation,
// with a semicolon. An empty schema leaves both names unqualified.
func triggerStatement(schema, relation string, trigger *metadatapb.TriggerMetadata) string {
	trigger = upgradedTrigger(trigger)
	statement := trigger.GetBody()
	if trigger.GetLevel() != "" {
		qualifier := ""
		if schema != "" {
			qualifier = quoteName(schema) + "."
		}
		statement = "CREATE OR REPLACE "
		options, found := strings.CutPrefix(trigger.GetOptions(), nonEditionable)
		if found {
			statement += nonEditionable + " "
		}
		options = strings.TrimSpace(options)
		statement += "TRIGGER " + qualifier + quoteName(trigger.GetName()) + "\n" + trigger.GetTiming() + " " + trigger.GetEvent() + " ON " + qualifier + quoteName(relation)
		if trigger.GetReferencing() != "" {
			statement += "\nREFERENCING " + trigger.GetReferencing()
		}
		if trigger.GetLevel() == "ROW" && trigger.GetTiming() != "INSTEAD OF" {
			statement += "\nFOR EACH ROW"
		}
		if options != "" {
			statement += "\n" + options
		}
		if trigger.GetDisabled() {
			statement += "\nDISABLE"
		}
		if trigger.GetCondition() != "" {
			statement += "\nWHEN (" + trigger.GetCondition() + ")"
		}
		statement += "\n" + trigger.GetBody()
	}
	if !strings.HasSuffix(statement, ";") {
		statement += ";"
	}
	return statement
}

func quoteName(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
