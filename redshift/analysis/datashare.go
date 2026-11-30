package analysis

import (
	"strings"

	"github.com/bytebase/omni/redshift/parser"
)

// StripDatashareQualifier removes the database's name from a shared object's
// qualified name, because a shared object is addressed without the database it
// came from. Only a relation a FROM or JOIN names is rewritten: a literal, a
// comment, a column qualifier and a longer identifier that ends in the same
// text stay as they are.
func StripDatashareQualifier(statement, databaseName string) string {
	if databaseName == "" {
		return statement
	}
	tokens := parser.Tokenize(statement)
	// A relation's alias or name begins a column reference, which is not a
	// database qualifier: FROM app.orders AS shared, shared.products reads a
	// SUPER column of the aliased relation.
	qualifiers := relationQualifiers(tokens)
	var b strings.Builder
	last := 0
	// inRelation is true while the tokens are a relation list, which is where
	// the database qualifier belongs. parens records, for each open
	// parenthesis, whether it holds an expression — where a FROM starts an
	// argument (EXTRACT(x FROM y)) rather than a relation list — and the
	// relation list the parenthesis was opened in, which continues after it.
	inRelation := false
	type paren struct {
		expression bool
		inRelation bool
	}
	var parens []paren
	for i, token := range tokens {
		switch token.Type {
		case '(':
			expression := i > 0 && opensExpression(tokens[i-1])
			parens = append(parens, paren{expression: expression, inRelation: inRelation})
			if expression {
				// An argument is not a relation: UNNEST(shared.products) holds
				// a column qualifier, not the database's name.
				inRelation = false
			}
			continue
		case ')':
			if len(parens) > 0 {
				inRelation = parens[len(parens)-1].inRelation
				parens = parens[:len(parens)-1]
			}
			continue
		}
		if relationListStart[token.Type] {
			inRelation = len(parens) == 0 || !parens[len(parens)-1].expression
			continue
		}
		if relationListEnd[token.Type] {
			inRelation = false
			continue
		}
		if !inRelation || token.Type != parser.IDENT || i+2 >= len(tokens) {
			continue
		}
		if i > 0 && tokens[i-1].Type == '.' {
			// A schema or column qualifier: the database is a relation's first
			// component, so shared.shared.facts loses only its database.
			continue
		}
		referenced := tokens[i+2]
		if tokens[i+1].Type != '.' || !parser.IsIdentifierTokenType(referenced.Type) {
			continue
		}
		if qualifiers[strings.ToLower(token.Str)] {
			continue
		}
		if token.Loc < len(statement) && statement[token.Loc] == '"' {
			// A quoted identifier keeps its case, so only the same spelling
			// names the database.
			if token.Str != databaseName {
				continue
			}
		} else if !strings.EqualFold(token.Str, databaseName) {
			continue
		}
		b.WriteString(statement[last:token.Loc])
		last = tokens[i+1].End
		// FROM"shared".facts would otherwise read FROMfacts.
		if token.Loc > 0 && last < len(statement) && identifierByte(statement[token.Loc-1]) && identifierByte(statement[last]) {
			b.WriteByte(' ')
		}
	}
	if last == 0 {
		return statement
	}
	b.WriteString(statement[last:])
	return b.String()
}

// identifierByte reports whether c can continue an unquoted identifier or keyword.
func identifierByte(c byte) bool {
	return c == '_' || c == '$' || c >= 0x80 || ('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// relationListStart and relationListEnd are the keywords that open and close a
// relation list: a FROM, JOIN, INTO or UPDATE names the relations after it, and
// the next clause or SELECT ends them.
var (
	relationListStart = keywordTokens("FROM", "JOIN", "INTO", "UPDATE")
	relationListEnd   = keywordTokens("SELECT", "WHERE", "ON", "USING", "SET", "HAVING", "QUALIFY", "WINDOW", "RETURNING", "UNION", "EXCEPT", "INTERSECT", "GROUP", "ORDER", "LIMIT", "OFFSET", "FETCH", "FOR", "CONNECT", "START", "VALUES")
	asKeyword         = keywordToken("AS")
)

// relationQualifiers returns the names a statement gives its relations: each
// relation's own name and its alias, lowercased.
func relationQualifiers(tokens []parser.Token) map[string]bool {
	names := make(map[string]bool)
	inRelation := false
	expectName := false
	var parens []bool
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		switch {
		case token.Type == '(':
			// A parenthesis suspends the relation list, and the alias that
			// follows a subquery is the derived table's.
			parens = append(parens, inRelation)
			expectName = false
		case token.Type == ')':
			if len(parens) > 0 {
				inRelation = parens[len(parens)-1]
				parens = parens[:len(parens)-1]
			}
			expectName = inRelation
		case relationListStart[token.Type]:
			inRelation, expectName = true, true
		case relationListEnd[token.Type]:
			inRelation, expectName = false, false
		case !inRelation:
		case token.Type == ',':
			expectName = true
		case expectName:
			// The relation's own name, possibly qualified, ends at its last
			// identifier.
			for i+2 < len(tokens) && tokens[i].Type == parser.IDENT && tokens[i+1].Type == '.' && parser.IsIdentifierTokenType(tokens[i+2].Type) {
				i += 2
			}
			if tokens[i].Type == parser.IDENT {
				names[strings.ToLower(tokens[i].Str)] = true
			}
			expectName = false
			if i+1 < len(tokens) && tokens[i+1].Type == '(' {
				// A table function's arguments hold no relation name.
				continue
			}
			j := i + 1
			if j < len(tokens) && tokens[j].Type == asKeyword {
				j++
			}
			if j < len(tokens) && tokens[j].Type == parser.IDENT {
				names[strings.ToLower(tokens[j].Str)] = true
				i = j
			}
		}
	}
	return names
}

// keywordToken returns a keyword's token type, as the lexer reports it, or -1
// when the keyword is not one.
func keywordToken(name string) int {
	if keyword := parser.LookupKeyword(name); keyword != nil {
		return keyword.Token
	}
	return -1
}

// keywordTokens maps each keyword's token type, as the lexer reports it.
func keywordTokens(names ...string) map[int]bool {
	tokens := make(map[int]bool, len(names))
	for _, name := range names {
		if keyword := parser.LookupKeyword(name); keyword != nil {
			tokens[keyword.Token] = true
		}
	}
	return tokens
}

// opensExpression reports whether the token before a parenthesis makes it an
// expression's rather than a subquery's. A name, a literal or a closing
// parenthesis does, so EXTRACT(x FROM y) and TRIM(BOTH ... FROM y) are
// expressions; only the keywords and commas that open a query or a relation
// list do not.
func opensExpression(previous parser.Token) bool {
	if previous.Type == ',' {
		return false
	}
	return !subqueryParenBefore[previous.Type]
}

// subqueryParenBefore are the tokens a subquery or a grouping follows.
var subqueryParenBefore = keywordTokens("SELECT", "WITH", "VALUES", "FROM", "JOIN", "IN", "EXISTS", "ANY", "ALL", "SOME", "UNION", "INTERSECT", "EXCEPT", "WHERE", "AND", "OR", "NOT", "ON", "USING", "TABLE")
