package mysqlsource

import (
	"strings"
)

// A function is one function definition found in a file.
type function struct {
	// Name is the function's qualified name, with its namespaces but no
	// anonymous one: "Sql_cmd_create_trigger::execute", "dd::create_table".
	Name string
	Line int
	// Frame is the name a debug build's trace gives the function, the
	// string of its DBUG_ENTER or, for DBUG_TRACE, its name; "" when the
	// function opens no trace frame.
	Frame string
	// Local says the function is the file's own: static, or in an
	// anonymous namespace.
	Local bool
	// Rule is the grammar rule whose actions the function holds, for the
	// parser's functions a grammar file makes.
	Rule string
	// head is what comes before the body: the return type, the name and
	// the parameters.
	head []token
	body []token
}

// notNames are the words before a parenthesis that open no function.
var notNames = map[string]bool{
	"if": true, "for": true, "while": true, "switch": true, "catch": true,
	"return": true, "sizeof": true, "decltype": true, "alignof": true,
	"static_assert": true, "alignas": true, "noexcept": true, "throw": true,
	"__attribute__": true, "MY_ATTRIBUTE": true, "defined": true,
}

// functions finds the function definitions in a file's tokens. A body
// opens with a brace after a parameter list, and what precedes the list
// names it; braces of namespaces and classes are entered, so that a method
// defined in its class gets the class's name, and any other brace outside a
// function is skipped whole.
func functions(toks []token) []function {
	var out []function
	type scope struct {
		class string // the class or struct a brace opens
		ns    string // the namespace a brace opens
		anon  bool   // an anonymous namespace
	}
	var scopes []scope
	start := 0 // the first token of the declaration being read
	for i := 0; i < len(toks); i++ {
		switch toks[i].text {
		case ";":
			start = i + 1
		case "}":
			if len(scopes) > 0 {
				scopes = scopes[:len(scopes)-1]
			}
			start = i + 1
		case "{":
			head := toks[start:i]
			end := matching(toks, i)
			switch {
			case opensNamespace(head):
				ns := namespaceOf(head)
				scopes = append(scopes, scope{ns: ns, anon: ns == "" && head[0].text != "extern"})
				start = i + 1
			case classOf(head) != "":
				scopes = append(scopes, scope{class: classOf(head)})
				start = i + 1
			default:
				if name, ok := functionName(head); ok {
					var prefix []string
					local, inClass := false, false
					for _, s := range scopes {
						switch {
						case s.ns != "":
							prefix = append(prefix, s.ns)
						case s.anon:
							local = true
						case s.class != "":
							inClass = true
							if !strings.Contains(name, "::") {
								prefix = append(prefix, s.class)
							}
						}
					}
					if len(prefix) > 0 {
						name = strings.Join(prefix, "::") + "::" + name
					}
					if !inClass && hasStatic(head) {
						local = true
					}
					f := function{Name: name, Line: toks[i].line, Local: local, head: head, body: toks[i+1 : end]}
					f.Frame = frameOf(f)
					out = append(out, f)
				}
				i = end
				start = end + 1
			}
		}
	}
	return out
}

func hasStatic(head []token) bool {
	for _, t := range head {
		if t.text == "static" {
			return true
		}
		if t.text == "(" {
			return false
		}
	}
	return false
}

// matching is the index of the brace that closes the one at open, or the
// last token.
func matching(toks []token, open int) int {
	depth := 0
	for j := open; j < len(toks); j++ {
		switch toks[j].text {
		case "{":
			depth++
		case "}":
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return len(toks) - 1
}

// namespaceOf is the name of the namespace a head opens, "" for an
// anonymous one or extern "C".
func namespaceOf(head []token) string {
	for k, t := range head {
		if t.text == "namespace" && k+1 < len(head) && head[k+1].ident() {
			return head[k+1].text
		}
	}
	return ""
}

func opensNamespace(head []token) bool {
	for _, t := range head {
		if t.text == "namespace" {
			return true
		}
	}
	// extern "C" {
	return len(head) == 2 && head[0].text == "extern" && head[1].str()
}

// classOf is the name of the class, struct or union a head opens, or "".
func classOf(head []token) string {
	depth := 0
	for k, t := range head {
		switch t.text {
		case "(", "<":
			depth++
		case ")", ">":
			depth--
		case "=":
			return ""
		case "class", "struct", "union":
			if depth != 0 {
				continue
			}
			// The name is the last identifier before ":" or the end,
			// past attributes and "final".
			name := ""
			for _, u := range head[k+1:] {
				if u.text == ":" {
					break
				}
				if u.ident() && u.text != "final" && !strings.HasPrefix(u.text, "MY_") {
					name = u.text
				}
			}
			if name == "" {
				return "(anonymous)"
			}
			return name
		}
	}
	return ""
}

// functionName reads a function definition's head: the name before its
// parameter list, with its qualifiers. It is not one when the head holds an
// "=" outside parentheses (an initializer) or no parameter list.
func functionName(head []token) (string, bool) {
	depth := 0
	for _, t := range head {
		switch t.text {
		case "(", "[":
			depth++
		case ")", "]":
			depth--
		case "=":
			if depth == 0 {
				return "", false
			}
		}
	}
	if len(head) == 0 {
		return "", false
	}
	// The parameter list is the first parenthesis after a name that is
	// not a macro's or a keyword's.
	for k := 1; k < len(head); k++ {
		if head[k].text == "(" && (head[k-1].text == "MY_ATTRIBUTE" || head[k-1].text == "__attribute__") {
			// An attribute's arguments name no function: nonnull(1, 2).
			if close := closeParen(head, k); close > k {
				k = close
			}
			continue
		}
		if head[k].text != "(" || !head[k-1].ident() || notNames[head[k-1].text] {
			continue
		}
		if isMacro(head[k-1].text) && hasLaterParen(head, k) {
			continue
		}
		// What follows the list must close it and add only qualifiers.
		close := closeParen(head, k)
		if close < 0 {
			return "", false
		}
		if !qualifiers(head[close+1:]) {
			return "", false
		}
		// The name, back over "::", "~" and "operator".
		j := k - 1
		parts := []string{head[j].text}
		for j >= 2 && head[j-1].text == "::" && (head[j-2].ident() || head[j-2].text == ">") {
			if head[j-2].text == ">" {
				// A template's arguments: Foo<T>::bar.
				open := openAngle(head, j-2)
				if open < 1 || !head[open-1].ident() {
					break
				}
				j = open - 1
			} else {
				j -= 2
			}
			parts = append([]string{head[j].text}, parts...)
		}
		if j >= 1 && head[j-1].text == "~" {
			parts[0] = "~" + parts[0]
		}
		return strings.Join(parts, "::"), true
	}
	return "", false
}

func isMacro(s string) bool {
	return strings.ToUpper(s) == s && strings.ContainsAny(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
}

func hasLaterParen(head []token, k int) bool {
	close := closeParen(head, k)
	for _, t := range head[close+1:] {
		if t.text == "(" {
			return true
		}
	}
	return false
}

func closeParen(head []token, open int) int {
	depth := 0
	for j := open; j < len(head); j++ {
		switch head[j].text {
		case "(":
			depth++
		case ")":
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

func openAngle(head []token, close int) int {
	depth := 0
	for j := close; j >= 0; j-- {
		switch head[j].text {
		case ">":
			depth++
		case "<":
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// qualifiers says whether the tokens after a parameter list are what may
// stand between it and a body: const, noexcept, override, final, a trailing
// return type, attributes, or a constructor's initializer list.
func qualifiers(rest []token) bool {
	for k := 0; k < len(rest); k++ {
		t := rest[k]
		switch {
		case t.text == ":":
			// A constructor's initializer list: anything may follow.
			return true
		case t.text == "->":
			return true
		case t.text == "(":
			close := closeParen(rest, k)
			if close < 0 {
				return false
			}
			k = close
		case t.ident(), t.text == "&", t.text == "*":
		default:
			return false
		}
	}
	return true
}

// frameOf is the trace frame a function opens: DBUG_ENTER's string, or the
// function's name for DBUG_TRACE.
func frameOf(f function) string {
	for k, t := range f.body {
		switch t.text {
		case "DBUG_TRACE":
			return f.Name
		case "DBUG_ENTER":
			if k+2 < len(f.body) && f.body[k+1].text == "(" && f.body[k+2].str() {
				return strings.Trim(f.body[k+2].text, `"`)
			}
			return f.Name
		}
	}
	return ""
}

// bases adds to into each class a file defines and the classes it derives
// from, by their last names: class Field_geom : public Field_blob {.
func bases(toks []token, into map[string][]string) {
	for k := 0; k+2 < len(toks); k++ {
		if alias, of := aliasAt(toks, k); alias != "" {
			// An alias is its class: Parse_tree_node is
			// Parse_tree_node_tmpl<Parse_context>, whose methods call
			// the do_contextualize every node derived from it overrides.
			into[alias] = append(into[alias], of)
			continue
		}
		if toks[k].text != "class" && toks[k].text != "struct" {
			continue
		}
		// The class's name is the last identifier before the colon that
		// opens its base list, past attributes and final.
		name, j := "", k+1
		for ; j < len(toks) && j < k+12; j++ {
			t := toks[j].text
			if t == ":" || t == "{" || t == ";" || t == "(" || t == "<" || t == "," || t == ">" || t == ")" {
				break
			}
			if toks[j].ident() && t != "final" && t != "alignas" && !strings.HasPrefix(t, "MY_") {
				name = t
			}
		}
		if name == "" || j >= len(toks) || toks[j].text != ":" {
			continue
		}
		depth := 0
		last := ""
		for j++; j < len(toks); j++ {
			t := toks[j].text
			switch {
			case t == "<" || t == "(":
				depth++
			case t == ">" || t == ")":
				depth--
			case depth == 0 && (t == "," || t == "{"):
				if last != "" {
					into[name] = append(into[name], last)
				}
				last = ""
			case depth == 0 && toks[j].ident() && t != "public" && t != "protected" && t != "private" && t != "virtual":
				last = t
			}
			if depth == 0 && (t == "{" || t == ";") {
				break
			}
		}
	}
}

// aliasAt reads a type alias of a class at toks[k], `typedef X<…> Y;` or
// `using Y = X<…>;`, and returns Y and X, or "" when there is none.
func aliasAt(toks []token, k int) (alias, of string) {
	// skipArgs steps over a template argument list at toks[j], if any.
	skipArgs := func(j int) int {
		if j >= len(toks) || toks[j].text != "<" {
			return j
		}
		for depth := 0; j < len(toks); j++ {
			switch toks[j].text {
			case "<":
				depth++
			case ">":
				if depth--; depth == 0 {
					return j + 1
				}
			case ";", "{", "}":
				return len(toks)
			}
		}
		return j
	}
	switch toks[k].text {
	case "typedef":
		if k+3 >= len(toks) || !toks[k+1].ident() {
			return "", ""
		}
		j := skipArgs(k + 2)
		if j+1 < len(toks) && toks[j].ident() && toks[j+1].text == ";" {
			return toks[j].text, toks[k+1].text
		}
	case "using":
		if k+4 >= len(toks) || !toks[k+1].ident() || toks[k+2].text != "=" || !toks[k+3].ident() {
			return "", ""
		}
		if j := skipArgs(k + 4); j < len(toks) && toks[j].text == ";" {
			return toks[k+1].text, toks[k+3].text
		}
	}
	return "", ""
}
