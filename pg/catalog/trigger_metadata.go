package catalog

import (
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// FiringState returns the state that a code of pg_trigger.tgenabled,
// pg_rewrite.ev_enabled or pg_event_trigger.evtenabled states, as the metadata
// holds it.
func FiringState(code byte) (enabled bool, mode string) {
	switch code {
	case 'D':
		return false, ""
	case 'A':
		return true, "ALWAYS"
	case 'R':
		return true, "REPLICA"
	default:
		return true, ""
	}
}

// firingCode is the inverse of FiringState.
func firingCode(enabled bool, mode string) byte {
	switch {
	case !enabled:
		return 'D'
	case mode == "ALWAYS":
		return 'A'
	case mode == "REPLICA":
		return 'R'
	default:
		return 'O'
	}
}

// triggerCode returns the code of trigger's state, or 0 for one that a sync
// stored as its statement, which did not read the state. Only a migration
// between two snapshots takes the 0: LoadMetadata reads such a trigger as
// enabled, so that a statement that changes the state is a difference.
func triggerCode(trigger *metadatapb.TriggerMetadata) byte {
	if trigger.GetLevel() == "" && !trigger.GetDisabled() {
		return 0
	}
	return firingCode(!trigger.GetDisabled(), trigger.GetEnableMode())
}

// firingClause returns what ALTER writes to give a trigger or rule the state,
// or "" for the one that a CREATE gives it.
func firingClause(enabled bool, mode string) string {
	switch {
	case !enabled:
		return "DISABLE"
	case mode != "":
		return "ENABLE " + mode
	default:
		return ""
	}
}

// TriggerParts returns the parts a CREATE TRIGGER states. The statement is
// split at its keywords and not parsed, so that one of a release newer than the
// parser reads too. ok is false for any other statement.
func TriggerParts(statement string) (trigger *metadatapb.TriggerMetadata, ok bool) {
	tokens := pgparser.Tokenize(statement)
	depth := 0
	// find returns the first of the token types from i on that is outside
	// parentheses, or the end of the statement. EXECUTE alone may be a name.
	find := func(i int, types ...int) int {
		for ; i < len(tokens); i++ {
			switch tokens[i].Type {
			case '(':
				depth++
			case ')':
				depth--
			default:
			}
			if depth == 0 {
				for _, t := range types {
					if tokens[i].Type == t && (t != pgparser.EXECUTE || i+1 < len(tokens) &&
						(tokens[i+1].Type == pgparser.FUNCTION || tokens[i+1].Type == pgparser.PROCEDURE)) {
						return i
					}
				}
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

	name := find(0, pgparser.TRIGGER) + 1
	on := find(name, pgparser.ON)
	if on+1 >= len(tokens) || name+2 >= on {
		return nil, false
	}
	event := name + 2
	if tokens[name+1].Type == pgparser.INSTEAD {
		event++
	}
	clauses := on + 2
	for clauses+1 < len(tokens) && tokens[clauses].Type == '.' {
		clauses += 2
	}
	referencing := find(clauses, pgparser.REFERENCING, pgparser.FOR, pgparser.WHEN, pgparser.EXECUTE)
	level := find(referencing, pgparser.FOR, pgparser.WHEN, pgparser.EXECUTE)
	when := find(level, pgparser.WHEN, pgparser.EXECUTE)
	execute := find(when, pgparser.EXECUTE)
	if execute == len(tokens) {
		return nil, false
	}
	trigger = &metadatapb.TriggerMetadata{
		Name:        tokens[name].Str,
		Timing:      strings.ToUpper(text(name+1, event)),
		Event:       text(event, on),
		Referencing: text(referencing+1, level),
		Level:       "STATEMENT",
		Condition:   text(when+2, execute-1),
		Body:        strings.TrimSuffix(text(execute, len(tokens)), ";"),
	}
	if level < when && tokens[when-1].Type == pgparser.ROW {
		trigger.Level = "ROW"
	}
	switch {
	case clauses < referencing:
		trigger.Clauses = []string{text(clauses, referencing)}
	case name > 1 && tokens[name-2].Type == pgparser.CONSTRAINT:
		// The default, as the server states it.
		trigger.Clauses = []string{"NOT DEFERRABLE INITIALLY IMMEDIATE"}
	}
	return trigger, true
}

// TriggerStatement returns the CREATE TRIGGER that makes trigger, as
// pg_get_triggerdef writes it. An older sync stored it as the body.
func TriggerStatement(schema, relation string, trigger *metadatapb.TriggerMetadata) string {
	body := trigger.GetBody()
	if trigger.GetLevel() == "" {
		return body
	}
	var b strings.Builder
	b.WriteString("CREATE ")
	// A constraint trigger always has a clause, and no other trigger does.
	if len(trigger.GetClauses()) > 0 {
		b.WriteString("CONSTRAINT ")
	}
	b.WriteString("TRIGGER " + quoteIdentifier(trigger.GetName()) + " " + trigger.GetTiming() + " " + trigger.GetEvent())
	b.WriteString(" ON " + quoteIdentifier(schema) + "." + quoteIdentifier(relation) + " ")
	for _, clause := range trigger.GetClauses() {
		b.WriteString(clause + " ")
	}
	if trigger.GetReferencing() != "" {
		b.WriteString("REFERENCING " + trigger.GetReferencing() + " ")
	}
	b.WriteString("FOR EACH " + trigger.GetLevel() + " ")
	if trigger.GetCondition() != "" {
		b.WriteString("WHEN (" + trigger.GetCondition() + ") ")
	}
	return b.String() + body
}
