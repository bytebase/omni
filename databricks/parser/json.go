package parser

import (
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

// jsonFunctions are the functions with the clauses of the SQL standard between
// their arguments (Spark's jsonValue, jsonExists, jsonQuery and jsonArray).
var jsonFunctions = map[string]bool{"JSON_VALUE": true, "JSON_EXISTS": true, "JSON_QUERY": true, "JSON_ARRAY": true}

// parseJSONCall parses a call of one of jsonFunctions. A clause is a Keyword
// among the arguments, left out where it says what the function does without it.
func (p *Parser) parseJSONCall() (ast.Expr, error) {
	start, name := p.cur().Start, strings.ToUpper(p.cur().Text)
	call := &ast.Call{Name: []string{p.advance().Text}}
	p.advance() // '('
	keyword := func(at int, words string) {
		call.Args = append(call.Args, &ast.Keyword{Loc: p.from(at), Word: words})
	}
	isArray := name == "JSON_ARRAY"
	// The clauses start at the token clauses, where the arguments can have them.
	clauses, hasClauses := p.pos, true
	if p.cur().Kind != tokRParen && !(isArray && (p.atWords("NULL", "ON", "NULL") || p.atWords("ABSENT", "ON", "NULL") || p.atReturning())) {
		if hasClauses = !p.isFunctionSetQuantifier(); !hasClauses {
			call.Distinct = p.advance().Kind == kwDISTINCT
		}
		for {
			arg, isValue, err := p.parseFunctionArgumentWithKind()
			if err != nil {
				return nil, err
			}
			hasClauses = hasClauses && (isArray || isValue)
			call.Args = append(call.Args, arg)
			clauses = p.pos
			if at := p.cur().Start; isArray && p.matchWords("FORMAT", "JSON") {
				keyword(at, "FORMAT JSON")
			}
			if !p.match(tokComma) {
				break
			}
		}
	}
	if at := p.cur().Start; isArray {
		if p.matchWords("NULL", "ON", "NULL") {
			keyword(at, "NULL ON NULL")
		} else {
			p.matchWords("ABSENT", "ON", "NULL")
		}
	}
	if at := p.cur().Start; name != "JSON_EXISTS" && p.atReturning() {
		p.advance()
		typ, err := p.parseTypeText()
		if err != nil {
			return nil, err
		}
		// CHAR and VARCHAR are STRING here.
		if typ = strings.ToUpper(typ); typ != "STRING" && (typeName(typ) == "STRING" || kindOf(typeName(typ)) != "STRING") {
			keyword(at, "RETURNING "+typ)
		}
	}
	if name == "JSON_QUERY" {
		at := p.cur().Start
		if p.matchWords("WITH") {
			kind := "UNCONDITIONAL"
			if p.matchWords("CONDITIONAL") {
				kind = "CONDITIONAL"
			} else {
				p.matchWords("UNCONDITIONAL")
			}
			p.matchWords("ARRAY")
			if err := p.expectWords("WRAPPER"); err != nil {
				return nil, err
			}
			keyword(at, "WITH "+kind+" ARRAY WRAPPER")
		} else if p.matchWords("WITHOUT") {
			p.matchWords("ARRAY")
			if err := p.expectWords("WRAPPER"); err != nil {
				return nil, err
			}
		}
		if at := p.cur().Start; p.matchWords("OMIT", "QUOTES") {
			keyword(at, "OMIT QUOTES")
		} else {
			p.matchWords("KEEP", "QUOTES")
		}
	}
	if !isArray {
		on, err := p.parseJSONBehavior(name, call)
		if err == nil && on == "EMPTY" {
			if on, err = p.parseJSONBehavior(name, call); err == nil && on == "EMPTY" {
				err = p.errorf("duplicate ON EMPTY clause")
			}
		}
		if err != nil {
			return nil, err
		}
	}
	if p.pos == clauses {
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
		return p.finishCall(start, call)
	}
	if !hasClauses || !isArray && (len(call.Args) < 2 || !p.isStringLiteral(call.Args[1]) || call.Args[1].GetLoc().End != p.toks[clauses-1].End) {
		return nil, p.errorAt(p.toks[clauses], "expected ')', got %q", p.toks[clauses].Text)
	}
	return p.closeCall(start, call)
}

// atReturning reports whether RETURNING starts its clause, rather than names a
// column.
func (p *Parser) atReturning() bool {
	next := p.peek(1).Kind
	return p.atWords("RETURNING") && next != tokRParen && next != tokComma && next != tokDot
}

// isStringLiteral reports whether e is a string or a parameter in place of one.
func (p *Parser) isStringLiteral(e ast.Expr) bool {
	literal, ok := e.(*ast.Literal)
	return ok && strings.ContainsAny(p.src[literal.Start:literal.Start+1], `'"rR?:`)
}

// jsonBehaviors are what a function can do ON EMPTY or ON ERROR, first what it
// does without the clause.
var jsonBehaviors = map[string][]string{
	"JSON_VALUE":  {"NULL", "ERROR"},
	"JSON_EXISTS": {"FALSE", "TRUE", "UNKNOWN", "ERROR"},
	"JSON_QUERY":  {"NULL", "ERROR", "EMPTY ARRAY", "EMPTY OBJECT"},
}

// parseJSONBehavior parses one ON EMPTY or ON ERROR clause, and returns which.
func (p *Parser) parseJSONBehavior(name string, call *ast.Call) (string, error) {
	at, behavior := p.cur().Start, ""
	if name == "JSON_VALUE" && p.matchWords("DEFAULT") {
		call.Args = append(call.Args, &ast.Keyword{Loc: p.from(at), Word: "DEFAULT"})
		value, err := p.parseExpression()
		if err != nil {
			return "", err
		}
		call.Args = append(call.Args, value)
		at = p.cur().Start
	} else {
		for _, b := range jsonBehaviors[name] {
			if p.matchWords(strings.Fields(b)...) {
				behavior = b + " "
				break
			}
		}
		if behavior == "" {
			return "", nil
		}
	}
	if err := p.expectWords("ON"); err != nil {
		return "", err
	}
	on := "ERROR"
	if name != "JSON_EXISTS" && p.matchWords("EMPTY") {
		on = "EMPTY"
	} else if err := p.expectWords("ERROR"); err != nil {
		return "", err
	}
	if behavior != jsonBehaviors[name][0]+" " {
		call.Args = append(call.Args, &ast.Keyword{Loc: p.from(at), Word: behavior + "ON " + on})
	}
	return on, nil
}
