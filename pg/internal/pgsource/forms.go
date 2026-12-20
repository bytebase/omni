package pgsource

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The grammar half of the form check (design §7): for each operation, what
// the gram.y alternatives it comes from set on the nodes they build, written
// as pg/internal/ddlcorpus writes what a printed parse tree sets, so that the
// two compare as strings:
//
//	NODE.field=value  a field set to a constant: an enum value as its number,
//	                  a character macro as its character, true
//	NODE.field        a field set to anything else that is not a zero value
//	                  (NULL, NIL, false, 0, InvalidOid), such as a symbol's value
//	DEFELEM.defname=x an option the alternative spells
//
// NODE is the struct's name in upper case, as nodeToString prints it. A field
// set from a symbol whose rule returns only constants ($$ = DROP_CASCADE) asks
// for each of them. A field set to a zero value asks nothing.

// formNodes are the nodes under a statement whose fields the check asks for
// (design §7): column definitions, constraints, partition specs and bounds,
// index columns. DEFELEM stands for the options alternatives spell.
var formNodes = map[string]bool{
	"ColumnDef": true, "Constraint": true, "PartitionSpec": true, "PartitionBoundSpec": true,
	"PartitionElem": true, "PartitionCmd": true, "IndexElem": true, "DefElem": true,
}

// formStops are the rules the check does not follow: expressions and
// queries, which value markers ask about (design §5.2), and the statements
// CREATE SCHEMA nests, which are operations of their own.
var formStops = map[string]bool{
	"a_expr": true, "b_expr": true, "c_expr": true, "func_expr": true, "func_expr_windowless": true,
	"func_application": true, "func_expr_common_subexpr": true, "select_with_parens": true,
	"select_no_parens": true, "SelectStmt": true, "simple_select": true, "PreparableStmt": true,
	"AexprConst": true, "columnref": true, "schema_stmt": true, "RuleActionStmt": true,
	"RuleActionList": true, "RuleActionMulti": true, "routine_body_stmt": true, "routine_body_stmt_list": true,
}

// Forms returns, for each in-scope operation of ops, what the form check asks
// its success cases to set, read from the tree at root. A keyword operation
// whose subcommand admits no relation of its keyword (Targets "no", as
// ALTER INDEX ... ADD COLUMN) can have no success case, and asks for nothing
// (design §7).
func Forms(root string, ops []Operation) (map[string][]string, error) {
	g, err := ReadGrammar(root)
	if err != nil {
		return nil, err
	}
	consts, err := readConstants(root)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for i := range ops {
		op := &ops[i]
		if op.Scope != "yes" {
			continue
		}
		if op.Targets == "no" {
			out[op.Name] = nil
			continue
		}
		node := strings.TrimPrefix(op.Node, "T_")
		alts := g.operationAlts(op, node, consts)
		// A keyword operation's statement alternatives lead to every
		// subcommand; only its own subcommand's are followed.
		sub := false
		for _, a := range alts {
			sub = sub || !a.makes(node)
		}
		facts := map[string]bool{}
		for _, a := range alts {
			for _, f := range g.actionFacts(a, op, consts, nil) {
				facts[f] = true
			}
			if sub && a.makes(node) {
				continue
			}
			for rule := range g.formClosure(a) {
				for _, b := range g.alts(rule) {
					for _, f := range g.actionFacts(b, op, consts, formNodes) {
						facts[f] = true
					}
				}
			}
		}
		out[op.Name] = sortedKeys(facts)
	}
	return out, nil
}

// makes reports whether the alternative's action builds node.
func (a *Alt) makes(node string) bool {
	for _, t := range a.nodes {
		if t == node {
			return true
		}
	}
	return false
}

// operationAlts returns the alternatives an operation comes from: a keyword
// operation's, as the table names them; else each that builds its node and,
// where it has a sub-kind, sets a field of that node to it.
func (g *Grammar) operationAlts(op *Operation, node string, consts map[string]string) []*Alt {
	var out []*Alt
	if op.Grammar != "" {
		for _, ref := range strings.Split(op.Grammar, ",") {
			rule, idx, _ := strings.Cut(ref, ":")
			i, err := strconv.Atoi(idx)
			if r := g.Rules[rule]; err == nil && r != nil && i < len(r.Alts) {
				out = append(out, &r.Alts[i])
			}
		}
		return out
	}
	kinds := op.kinds()
	for _, r := range g.Rules {
		for i := range r.Alts {
			a := &r.Alts[i]
			if !a.makes(node) {
				continue
			}
			if len(kinds) == 0 {
				out = append(out, a)
				continue
			}
			for field, vs := range g.nodeValues(a, node, consts) {
				// RenameStmt's relationType names the relation of a
				// column or attribute it renames, not the statement's own
				// object: ALTER TYPE ... RENAME ATTRIBUTE is not Rename TYPE.
				if field == "relationType" {
					continue
				}
				if intersects(vs, kinds) {
					out = append(out, a)
					break
				}
			}
		}
	}
	sortAlts(out)
	return out
}

// kinds are the values an operation's sub-kind field takes: its sub-kind, or
// a default arm's types.
func (op *Operation) kinds() []string {
	switch op.Subkind {
	case "":
		return nil
	case "default":
		return op.Types
	}
	return []string{op.Subkind}
}

func intersects(a, b []string) bool {
	for _, x := range a {
		if contains(b, x) {
			return true
		}
	}
	return false
}

// nodeValues returns, for each field of node the alternative's action sets,
// the constants it sets it to.
func (g *Grammar) nodeValues(a *Alt, node string, consts map[string]string) map[string][]string {
	out := map[string][]string{}
	g.assignments(a, func(n, field, val string) {
		if n == node {
			vs, _ := g.formValues(a, val, consts, map[string]bool{})
			out[field] = append(out[field], vs...)
		}
	})
	return out
}

var (
	makeResultRE = regexp.MustCompile(`\$\$\s*=\s*makeNode\(\s*(\w+)\s*\)`)
	resultSetRE  = regexp.MustCompile(`\$\$\s*->\s*(\w+)\s*=\s*([^;=][^;]*);`)
	castRE       = regexp.MustCompile(`^\(\s*\w+\s*\**\s*\)\s*`)
)

// assignments calls fn with each var->field = value the action holds, var
// being a node the action makes, $$ included.
func (g *Grammar) assignments(a *Alt, fn func(node, field, val string)) {
	if a.from < 0 {
		return
	}
	code := string(g.f.code[a.from:a.to])
	src := func(from, to int) string {
		return castRE.ReplaceAllString(strings.TrimSpace(string(g.f.src[a.from+from:a.from+to])), "")
	}
	for _, m := range assignRE.FindAllStringSubmatchIndex(code, -1) {
		if node := a.nodes[code[m[2]:m[3]]]; node != "" {
			fn(node, code[m[4]:m[5]], src(m[6], m[7]))
		}
	}
	if r := makeResultRE.FindStringSubmatch(code); r != nil {
		for _, m := range resultSetRE.FindAllStringSubmatchIndex(code, -1) {
			fn(r[1], code[m[2]:m[3]], src(m[4], m[5]))
		}
	}
}

// formValues resolves a value an action assigns: the constants it can be,
// and whether it can be anything else that is not a zero value. A $k is
// what the k-th symbol's rule returns, an alternative without an action
// returning its first symbol's value as bison does.
func (g *Grammar) formValues(a *Alt, val string, consts map[string]string, seen map[string]bool) (vals []string, other bool) {
	val = castRE.ReplaceAllString(strings.TrimSpace(val), "")
	switch {
	case zeroValue(val):
		return nil, false
	case val == "true":
		return []string{"true"}, false
	}
	if _, ok := printed(val, consts); ok {
		return []string{val}, false
	}
	if _, err := strconv.Atoi(val); err == nil {
		return []string{val}, false
	}
	m := dollarRE.FindStringSubmatch(val)
	if m == nil {
		return nil, true
	}
	k, _ := strconv.Atoi(m[1])
	if k < 1 || k > len(a.Symbols) {
		return nil, true
	}
	rule := a.Symbols[k-1]
	if _, ok := g.Rules[rule]; !ok || formStops[rule] {
		return nil, true // a token's text, or an expression
	}
	if seen[rule] {
		return nil, false
	}
	seen[rule] = true
	set := map[string]bool{}
	for _, b := range g.alts(rule) {
		var results []string
		if b.from >= 0 {
			for _, r := range resultRE.FindAllStringSubmatchIndex(string(g.f.code[b.from:b.to]), -1) {
				results = append(results, string(g.f.src[b.from+r[2]:b.from+r[3]]))
			}
		} else if len(b.Symbols) > 0 {
			results = []string{"$1"}
		}
		if b.from >= 0 && len(results) == 0 || makeResultRE.MatchString(strings.Join(results, ";")) {
			other = true
			continue
		}
		for _, r := range results {
			if strings.Contains(r, "makeNode") {
				other = true
				continue
			}
			vs, o := g.formValues(b, r, consts, seen)
			other = other || o
			for _, v := range vs {
				set[v] = true
			}
		}
	}
	return sortedKeys(set), other
}

// zeroValue reports whether a value is a field's zero, which asks nothing.
func zeroValue(val string) bool {
	switch val {
	case "NULL", "NIL", "false", "0", `'\0'`:
		return true
	}
	return strings.HasPrefix(val, "Invalid")
}

var defElemRE = regexp.MustCompile(`makeDefElem(?:Extended)?\(\s*"(\w+)"`)

// actionFacts lists what one alternative sets, as Forms writes it. only, when
// not nil, keeps the nodes it names. A field one of whose values is the
// operation's sub-kind asks for the sub-kind alone: DROP's object type rule
// returns every type, and DROP TABLE asks for TABLE.
func (g *Grammar) actionFacts(a *Alt, op *Operation, consts map[string]string, only map[string]bool) []string {
	var facts []string
	kinds := op.kinds()
	g.assignments(a, func(node, field, val string) {
		if only != nil && !only[node] || field == "location" {
			return
		}
		name := strings.ToUpper(node) + "." + field
		vs, other := g.formValues(a, val, consts, map[string]bool{})
		if intersects(vs, kinds) {
			var keep []string
			for _, v := range vs {
				if contains(kinds, v) {
					keep = append(keep, v)
				}
			}
			vs, other = keep, false
		}
		for _, v := range vs {
			if p, ok := printed(v, consts); !ok {
				// true, or a number; a tree prints +1 (add_drop's ADD) as 1
				facts = append(facts, name+"="+strings.TrimPrefix(v, "+"))
			} else if p != "" {
				facts = append(facts, name+"="+p)
			}
		}
		if other {
			facts = append(facts, name)
		}
	})
	if only == nil || only["DefElem"] {
		for _, m := range defElemRE.FindAllStringSubmatch(a.Action, -1) {
			facts = append(facts, "DEFELEM.defname="+m[1])
		}
	}
	return facts
}

// printed is how a parse tree prints a constant: an enum value as its number,
// a character as itself. "" for a character zero.
func printed(c string, consts map[string]string) (string, bool) {
	if len(c) == 3 && c[0] == '\'' {
		return c[1:2], true
	}
	v, ok := consts[c]
	if ok && len(v) == 3 && v[0] == '\'' {
		if v == `'\0'` {
			return "", true
		}
		return v[1:2], true
	}
	return v, ok
}

// formClosure returns the rules an alternative's symbols lead to, and theirs,
// short of formStops.
func (g *Grammar) formClosure(a *Alt) map[string]bool {
	seen := map[string]bool{}
	var visit func(string)
	visit = func(rule string) {
		if seen[rule] || formStops[rule] {
			return
		}
		if _, ok := g.Rules[rule]; !ok {
			return
		}
		seen[rule] = true
		for _, b := range g.alts(rule) {
			for _, s := range b.Symbols {
				visit(s)
			}
		}
	}
	for _, s := range a.Symbols {
		visit(s)
	}
	return seen
}

var (
	constEnumRE    = regexp.MustCompile(`(?s)typedef\s+enum\s+\w*\s*\{(.*?)\}\s*\w+\s*;`)
	constDefineRE  = regexp.MustCompile(`(?m)^#define\s+([A-Z][A-Z0-9_]*)\s+(\(?-?\d+\)?|'\\?.')\s*(?:/\*.*)?$`)
	constCommentRE = regexp.MustCompile(`(?s)/\*.*?\*/|//[^\n]*`)
)

// readConstants maps each enum constant and each number or character macro
// of the headers under root's src/include to its value: an enum's number, a
// macro's number, or a character as written ('c').
func readConstants(root string) (map[string]string, error) {
	consts := map[string]string{}
	err := filepath.WalkDir(filepath.Join(root, "src", "include"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".h") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		src := string(b)
		for _, m := range constDefineRE.FindAllStringSubmatch(src, -1) {
			consts[m[1]] = strings.Trim(m[2], "()")
		}
		for _, m := range constEnumRE.FindAllStringSubmatch(constCommentRE.ReplaceAllString(src, " "), -1) {
			next := 0
			for _, item := range strings.Split(m[1], ",") {
				name, val, explicit := strings.Cut(strings.TrimSpace(item), "=")
				if name = strings.TrimSpace(name); name == "" || strings.HasPrefix(name, "#") {
					continue
				}
				if explicit {
					val = strings.TrimSpace(val)
					// A character constant (PartitionStrategy's 'l', 'r',
					// 'h'), which a tree prints as the character.
					if len(val) == 3 && val[0] == '\'' && val[2] == '\'' {
						consts[name] = val
						next = int(val[1]) + 1
						continue
					}
					if n, err := strconv.Atoi(val); err == nil {
						next = n
					} else if n, err := strconv.Atoi(consts[val]); err == nil {
						next = n
					}
				}
				consts[name] = strconv.Itoa(next)
				next++
			}
		}
		return nil
	})
	return consts, err
}
