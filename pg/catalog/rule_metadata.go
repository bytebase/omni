package catalog

import (
	"fmt"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// upgradedRule returns a rule by its parts: rule itself, or the parts of the
// CREATE RULE that an older sync stored. That sync stored it as the action too,
// and cut the condition at the first WHERE and DO of the text, also in a string.
func upgradedRule(rule *metadatapb.RuleMetadata) *metadatapb.RuleMetadata {
	if rule.GetDefinition() == "" {
		return rule
	}
	parts, ok := RuleParts(rule.GetDefinition())
	if !ok {
		return rule
	}
	parts.Name = rule.GetName()
	parts.IsEnabled, parts.EnableMode = rule.GetIsEnabled(), rule.GetEnableMode()
	return parts
}

// RuleParts returns the parts a CREATE RULE states, but for its name. The
// statement is split at its keywords and not parsed, so that an action of a
// release newer than the parser reads too. ok is false for a statement with no
// action, which is no CREATE RULE.
func RuleParts(statement string) (rule *metadatapb.RuleMetadata, ok bool) {
	rule = &metadatapb.RuleMetadata{}
	tokens := pgparser.Tokenize(statement)
	depth, where := 0, -1
	for i, tok := range tokens {
		switch tok.Type {
		case '(':
			depth++
		case ')':
			depth--
		case pgparser.ON:
			if depth == 0 && rule.Event == "" && i+1 < len(tokens) {
				rule.Event = strings.ToUpper(statement[tokens[i+1].Loc:tokens[i+1].End])
			}
		case pgparser.WHERE:
			if depth == 0 && where < 0 {
				where = tok.End
			}
		case pgparser.DO:
			if depth != 0 {
				continue
			}
			if where >= 0 {
				rule.Condition = strings.TrimSpace(statement[where:tok.Loc])
			}
			end := tok.End
			if i+1 < len(tokens) && (tokens[i+1].Type == pgparser.INSTEAD || tokens[i+1].Type == pgparser.ALSO) {
				rule.IsInstead = tokens[i+1].Type == pgparser.INSTEAD
				end = tokens[i+1].End
			}
			rule.Action = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(statement[end:]), ";"))
			return rule, rule.Action != ""
		default:
		}
	}
	return nil, false
}

// ruleStatement returns the CREATE RULE that makes rule, as pg_get_ruledef
// writes it. A rule with no action has no statement.
func ruleStatement(schema, relation string, rule *metadatapb.RuleMetadata) string {
	rule = upgradedRule(rule)
	if rule.GetDefinition() != "" {
		return rule.GetDefinition()
	}
	action := rule.GetAction()
	if action == "" {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE RULE %s AS\n    ON %s TO %s.%s", quoteIdentifier(rule.GetName()), rule.GetEvent(), quoteIdentifier(schema), quoteIdentifier(relation))
	if condition := rule.GetCondition(); condition != "" {
		b.WriteString("\n   WHERE")
		if strings.HasPrefix(condition, "CASE\n") {
			b.WriteString("\n        ")
		} else {
			b.WriteString(" ")
		}
		b.WriteString(condition)
	}
	b.WriteString(" DO")
	if rule.GetIsInstead() {
		b.WriteString(" INSTEAD")
	}
	switch {
	case strings.HasPrefix(action, "NOTIFY"):
		b.WriteString("\n ")
	case action == "NOTHING" || strings.HasPrefix(action, "("):
		b.WriteString(" ")
	default:
		b.WriteString("  ")
	}
	b.WriteString(action + ";")
	return b.String()
}

// eventTriggerStatement returns the CREATE EVENT TRIGGER that makes trigger.
// PostgreSQL has no function that states one, and every sync stored the parts.
func eventTriggerStatement(trigger *metadatapb.EventTriggerMetadata) string {
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE EVENT TRIGGER %s ON %s", quoteIdent(trigger.GetName()), trigger.GetEvent())
	if len(trigger.GetTags()) > 0 {
		tags := make([]string, len(trigger.GetTags()))
		for i, tag := range trigger.GetTags() {
			tags[i] = quoteLiteral(tag)
		}
		b.WriteString("\n  WHEN TAG IN (" + strings.Join(tags, ", ") + ")")
	}
	b.WriteString("\n  EXECUTE FUNCTION ")
	if trigger.GetFunctionSchema() != "" {
		b.WriteString(quoteIdent(trigger.GetFunctionSchema()) + ".")
	}
	b.WriteString(quoteIdent(trigger.GetFunctionName()) + "()")
	return b.String()
}
