package grammar

import "strings"

// A Form is one alternative of a bison grammar's rule, written as bison's
// debug output (%debug, with the parser's trace on) writes a reduction by
// it: "table_ident: ident '.' ident", "opt_place: %empty". An engine that
// logs its parser's reductions, as MySQL's debug build does with
// parser_debug, says which forms a statement reached in the same words.
type Form struct {
	Rule string
	// Symbols are the alternative's symbols as the trace names them: a
	// rule or a token by its name, a character literal quoted ('.').
	Symbols []string
	// Rules are the symbols that are rules, in order.
	Rules []string
}

// String is the form as the trace writes it.
func (f Form) String() string {
	if len(f.Symbols) == 0 {
		return f.Rule + ": %empty"
	}
	return f.Rule + ": " + strings.Join(f.Symbols, " ")
}

// Forms are a rule's alternatives in source order, and ok is false when the
// grammar has no rule of that name.
func (g *Grammar) Forms(name string) (forms []Form, ok bool) {
	r := g.byName[name]
	if r == nil {
		return nil, false
	}
	for _, alt := range r.alts {
		f := Form{Rule: name}
		for _, s := range alt {
			switch {
			case s.nonterm:
				f.Symbols = append(f.Symbols, s.text)
				f.Rules = append(f.Rules, s.text)
			case s.literal && len([]rune(s.text)) == 1:
				f.Symbols = append(f.Symbols, "'"+s.text+"'")
			case s.literal:
				f.Symbols = append(f.Symbols, `"`+s.text+`"`)
			default:
				f.Symbols = append(f.Symbols, s.text)
			}
		}
		forms = append(forms, f)
	}
	return forms, true
}

// ReadBisonRules reads a bison grammar's rules alone, for a caller that
// asks only what they are (Forms): no terminal needs a sample, and the
// grammar generates no rows. defined is as ReadBison's.
func ReadBisonRules(src string, defined ...string) (*Grammar, error) {
	src, err := Conditional(src, defined...)
	if err != nil {
		return nil, err
	}
	decls, gram, err := splitSections(src)
	if err != nil {
		return nil, err
	}
	g := newGrammar(&Tokens{})
	g.readDeclarations(decls)
	if err := g.readRules(lexGrammar(gram)); err != nil {
		return nil, err
	}
	for _, r := range g.rules {
		for _, alt := range r.alts {
			for k := range alt {
				if _, ok := g.byName[alt[k].text]; ok && !alt[k].literal {
					alt[k].nonterm = true
				}
			}
		}
	}
	return g, nil
}
