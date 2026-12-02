// Package v1review is the contract between Bytebase SQL Review V1 and the
// engine v1review packages (mysql/v1review, pg/v1review, ...). Bytebase keeps
// V1's product surface: the rule registry, proto payloads, severity levels,
// and the rules that read a live connection. The engine packages hold the
// judgment ported from Bytebase's advisor (which parts of the SQL violate a
// rule, decided from the engine's AST) and the advice V1 printed for it:
// each engine's Engine holds a Rule per rule type that renders findings with
// V1's codes, messages and positions. Bytebase converts a rule's payload
// into a Payload, calls the Rule with the statements it already parsed, and
// sets each advice's status from the rule's level.
//
// Each rule is one function per engine, such as NamingTable, taking the
// engine's statement nodes and the rule's config and returning findings. A
// config the engine cannot use, such as a Pattern that does not compile, is
// an error: the rule was misconfigured, not evaluated.
//
// A ported rule keeps exactly the judgment the V1 advisor made: the same
// statement forms, the same name text, the same unit of length, and the
// same anchor, defects included. A port is a move; a change to what V1
// reports is a separate commit, named as one.
//
// This package is entirely separate from package review, the SQL Review V2
// contract: neither imports the other, the two share no types, and nothing
// here joins the V2 standard rule set.
package v1review

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Code names the condition a finding reports; each rule function documents
// the codes it uses.
type Code string

const (
	// NameMismatch: a name does not match the configured pattern.
	NameMismatch Code = "name-mismatch"
	// NameTooLong: a name exceeds the configured length.
	NameTooLong Code = "name-too-long"
	// PatternInvalid: a template rule's pattern, expanded for one object,
	// does not compile, so that object's name could not be judged. Detail
	// holds the compile error.
	PatternInvalid Code = "pattern-invalid"
	// NameIsKeyword: a name is a keyword in the table the engine's V1
	// advisor checked names against.
	NameIsKeyword Code = "name-is-keyword"
	// NameCaseMismatch: a name is not in the configured letter case.
	NameCaseMismatch Code = "name-case-mismatch"
	// NameUnqualified: an object is named without its schema.
	NameUnqualified Code = "name-unqualified"
)

// Finding is one violation a rule function reports, in statement order.
type Finding struct {
	// Code is the condition the finding reports.
	Code Code
	// Name is the judged identifier, the text the V1 advisor matched and
	// printed.
	Name string
	// Table is the table the judged object belongs to, as the V1 advisor
	// printed it. Rules whose advice does not name a table leave it empty.
	Table string
	// Pattern is the pattern the name was held to. Template rules set it,
	// since theirs differs per object; other rules leave it empty.
	Pattern string
	// Detail is the compile error's text, set with PatternInvalid.
	Detail string
	// Search is the text the V1 advisor searched the statement for to find
	// the finding's line, which can differ from Name: the source spelling
	// where Name is lower-cased, say. It is set only on a finding the V1
	// advisor placed that way; the caller repeats the search, and uses
	// Start and End for every other finding.
	Search string
	// Start and End are the byte range that anchors the finding in the
	// text the statements were parsed from: the node the V1 advisor took
	// its line from, which each engine's rule function names. Where the V1
	// advisor took its line from the statement text instead, by searching
	// it for the name or reading where the statement starts, the range is
	// the statement's and the caller keeps that computation. Both 0 means
	// the AST kept no range.
	Start, End int
	// Statement is the index, in the statements the rule function was
	// given, of the statement Start and End are offsets into. Rules that
	// judge statements together, where a finding can belong to any of them,
	// set it; for every other rule it is 0 and the caller passes one
	// statement at a time.
	Statement int
	// Value is a fact the V1 advisor printed besides the name, as text: a
	// column's type, a length, a count. Rules that set it document what it
	// holds.
	Value string
	// Other is a second name the advice prints beside Name: the column an
	// index lists twice, say. Rules that set it document what it holds.
	Other string
	// Schema is the schema Table is in, as the V1 advisor printed it. Rules
	// whose advice does not name a schema leave it empty.
	Schema string
}

// NamingConfig configures a naming rule; Bytebase builds it from the V1
// NamingRulePayload. The zero value requires nothing.
type NamingConfig struct {
	// Pattern is an RE2 regular expression (Go regexp syntax) a name must
	// match, matched anywhere in the name unless anchored with ^ and $.
	// Empty requires nothing.
	Pattern string
	// MaxLength is the longest allowed name, counted in bytes of its UTF-8
	// text, as every V1 advisor counts it. 0 means no limit.
	MaxLength int
}

// Compile returns the pattern compiled, nil when the config has none.
func (c NamingConfig) Compile() (*regexp.Regexp, error) {
	if c.Pattern == "" {
		return nil, nil
	}
	return regexp.Compile(c.Pattern)
}

// CaseConfig configures an identifier case rule; Bytebase builds it from the
// V1 NamingCaseRulePayload.
type CaseConfig struct {
	// Upper requires upper case; false requires lower case.
	Upper bool
}

// The tokens a template rule's Format may hold.
const (
	TableToken             = "{{table}}"
	ColumnListToken        = "{{column_list}}"
	ReferencingTableToken  = "{{referencing_table}}"
	ReferencingColumnToken = "{{referencing_column}}"
	ReferencedTableToken   = "{{referenced_table}}"
	ReferencedColumnToken  = "{{referenced_column}}"
)

// templateTokens holds the tokens each template rule gives values to.
var templateTokens = map[string][]string{
	"NAMING_INDEX_IDX": {TableToken, ColumnListToken},
	"NAMING_INDEX_PK":  {TableToken, ColumnListToken},
	"NAMING_INDEX_UK":  {TableToken, ColumnListToken},
	"NAMING_INDEX_FK":  {ReferencingTableToken, ReferencingColumnToken, ReferencedTableToken, ReferencedColumnToken},
}

// UnknownTemplateToken returns the first token of format that the rule of
// ruleType gives no value to, or "".
func UnknownTemplateToken(ruleType, format string) string {
	for _, token := range templateToken.FindAllString(format, -1) {
		if !slices.Contains(templateTokens[ruleType], token) {
			return token
		}
	}
	return ""
}

// CheckPayload returns why p cannot configure the rule of ruleType, or nil. A
// rule type that reads no payload refuses every one.
func CheckPayload(ruleType string, p Payload) error {
	switch ruleType {
	case "NAMING_TABLE", "NAMING_COLUMN", "NAMING_COLUMN_AUTO_INCREMENT",
		"NAMING_INDEX_FK", "NAMING_INDEX_IDX", "NAMING_INDEX_UK", "NAMING_INDEX_PK", "TABLE_DROP_NAMING_CONVENTION":
		if p.Naming == nil {
			return fmt.Errorf("rule %s requires naming payload", ruleType)
		}
		if p.Naming.Format == "" && p.Naming.MaxLength <= 0 {
			return fmt.Errorf("naming rule must specify either format or max_length for rule %s", ruleType)
		}
		switch ruleType {
		case "NAMING_TABLE", "NAMING_COLUMN", "NAMING_COLUMN_AUTO_INCREMENT":
			if _, err := regexp.Compile(p.Naming.Format); err != nil {
				return fmt.Errorf("invalid naming rule format pattern %q for rule %s: %w", p.Naming.Format, ruleType, err)
			}
		default:
			if token := UnknownTemplateToken(ruleType, p.Naming.Format); token != "" {
				return fmt.Errorf("invalid template token %s for rule %s", token, ruleType)
			}
		}
		if p.Naming.MaxLength < 0 {
			return fmt.Errorf("naming rule max_length cannot be negative for rule %s, got %d", ruleType, p.Naming.MaxLength)
		}

	case "STATEMENT_INSERT_ROW_LIMIT", "STATEMENT_AFFECTED_ROW_LIMIT", "STATEMENT_WHERE_MAXIMUM_LOGICAL_OPERATOR_COUNT",
		"STATEMENT_MAXIMUM_STATEMENTS_IN_TRANSACTION", "BUILTIN_STATEMENT_MAXIMUM_SQL_SIZE", "COLUMN_MAXIMUM_CHARACTER_LENGTH",
		"COLUMN_MAXIMUM_VARCHAR_LENGTH", "COLUMN_AUTO_INCREMENT_INITIAL_VALUE", "INDEX_KEY_NUMBER_LIMIT", "INDEX_TOTAL_NUMBER_LIMIT",
		"TABLE_TEXT_FIELDS_TOTAL_LENGTH", "TABLE_LIMIT_SIZE", "SYSTEM_COMMENT_LENGTH", "ADVICE_ONLINE_MIGRATION":
		if p.Number == nil {
			return fmt.Errorf("rule %s requires number payload", ruleType)
		}
		if p.Number.Number <= 0 {
			return fmt.Errorf("number payload must be positive for rule %s, got %d", ruleType, p.Number.Number)
		}

	case "COLUMN_REQUIRED", "COLUMN_TYPE_DISALLOW_LIST", "INDEX_PRIMARY_KEY_TYPE_ALLOWLIST", "INDEX_TYPE_ALLOW_LIST",
		"SYSTEM_CHARSET_ALLOWLIST", "SYSTEM_COLLATION_ALLOWLIST", "SYSTEM_FUNCTION_DISALLOWED_LIST", "TABLE_DISALLOW_DDL", "TABLE_DISALLOW_DML":
		if p.StringArray == nil {
			return fmt.Errorf("rule %s requires string array payload", ruleType)
		}
		if len(p.StringArray.List) == 0 {
			return fmt.Errorf("string array payload cannot be empty for rule %s", ruleType)
		}

	case "COLUMN_COMMENT", "TABLE_COMMENT":
		if p.Comment == nil {
			return fmt.Errorf("rule %s requires comment convention payload", ruleType)
		}
		if p.Comment.MaxLength <= 0 {
			return fmt.Errorf("comment convention max_length must be positive for rule %s, got %d", ruleType, p.Comment.MaxLength)
		}

	case "NAMING_IDENTIFIER_CASE":
		if p.NamingCase == nil {
			return fmt.Errorf("rule %s requires naming case payload", ruleType)
		}

	default:
		if p != (Payload{}) {
			return fmt.Errorf("rule %s should not have a payload", ruleType)
		}
	}
	return nil
}

// TemplateConfig configures a naming rule whose pattern depends on the object
// it names, built from the V1 NamingRulePayload. Format holds only tokens its
// rule gives values to.
type TemplateConfig struct {
	// Format is an RE2 regular expression holding tokens such as {{table}},
	// each replaced by the object's own value before the pattern is compiled.
	Format string
	// MaxLength is the longest allowed name, counted in bytes. 0 means no
	// limit.
	MaxLength int
}

var templateToken = regexp.MustCompile(`{{[^{}]+}}`)

// Expand returns Format compiled for one object: each token Format holds, in
// the order it writes them, is replaced everywhere by its value, and a token
// with no value is left as written. A value goes in as it is, not quoted, so
// one holding a regular expression metacharacter changes the pattern and may
// keep it from compiling; the V1 advisors do the same.
func (c TemplateConfig) Expand(values map[string]string) (*regexp.Regexp, error) {
	pattern := c.Format
	for _, token := range templateToken.FindAllString(c.Format, -1) {
		if value, ok := values[token]; ok {
			pattern = strings.ReplaceAll(pattern, token, value)
		}
	}
	return regexp.Compile(pattern)
}
