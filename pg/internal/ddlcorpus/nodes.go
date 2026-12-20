package ddlcorpus

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// The form check (design §7) reads the raw parse tree of each success case:
// PostgreSQL prints it with debug_print_parse, from 16 on with every field of
// every node (outfuncs.c is generated from the node headers there). A tree is
// written by nodeToString and read here as read.c's pg_strtok reads it.

// A Node is one node of a printed tree.
type Node struct {
	Type   string // as printed: the struct's name in upper case, ALTERTABLECMD
	Fields []Field
}

// A Field is one field of a node. Its value is a *Node, a []any (a list), a
// string (one or more scalar tokens, joined by a space), or nil (<>).
type Field struct {
	Name  string
	Value any
}

// parseTreeMessage is the message debug_print_parse logs a tree under; the
// tree is the detail.
const parseTreeMessage = "parse tree:"

// ParseNodeTree reads a tree nodeToString wrote.
func ParseNodeTree(s string) (any, error) {
	r := &nodeReader{toks: nodeTokens(s)}
	v, err := r.value()
	if err != nil {
		return nil, err
	}
	if r.i != len(r.toks) {
		return nil, fmt.Errorf("parse tree: %d tokens left after the tree", len(r.toks)-r.i)
	}
	return v, nil
}

// nodeTokens splits a printed tree as pg_strtok does: a parenthesis or brace
// alone, else a run up to white space or one of those, a backslash escaping
// the byte after it.
func nodeTokens(s string) []string {
	var toks []string
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c == ' ' || c == '\n' || c == '\t':
			i++
		case c == '(' || c == ')' || c == '{' || c == '}':
			toks = append(toks, s[i:i+1])
			i++
		default:
			j := i
			for j < len(s) && !strings.ContainsRune(" \n\t(){}", rune(s[j])) {
				if s[j] == '\\' && j+1 < len(s) {
					j++
				}
				j++
			}
			toks = append(toks, s[i:j])
			i = j
		}
	}
	return toks
}

type nodeReader struct {
	toks []string
	i    int
}

// A field of a node's supertype is written with the supertype's field name
// before it (gen_node_support.pl): CreateForeignTableStmt's CreateStmt base
// writes ":base.relation".
var fieldName = regexp.MustCompile(`^:[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$`)

func (r *nodeReader) value() (any, error) {
	if r.i >= len(r.toks) {
		return nil, fmt.Errorf("parse tree: ends where a value belongs")
	}
	switch t := r.toks[r.i]; t {
	case "{":
		r.i++
		return r.node()
	case "(":
		r.i++
		var list []any
		for r.i < len(r.toks) && r.toks[r.i] != ")" {
			v, err := r.value()
			if err != nil {
				return nil, err
			}
			list = append(list, v)
		}
		if r.i >= len(r.toks) {
			return nil, fmt.Errorf("parse tree: a list is not closed")
		}
		r.i++
		return list, nil
	case "<>":
		r.i++
		return nil, nil
	default:
		r.i++
		return t, nil
	}
}

func (r *nodeReader) node() (*Node, error) {
	if r.i >= len(r.toks) {
		return nil, fmt.Errorf("parse tree: a node has no type")
	}
	n := &Node{Type: r.toks[r.i]}
	r.i++
	// A few nodes write a bare word before their fields: A_Expr its kind
	// (" NULLIF", " ANY"), A_Const " NULL" (outfuncs.c _outA_Expr,
	// _outA_Const). It is read as a field named kind.
	var bare []string
	for r.i < len(r.toks) && !strings.Contains("{}()", r.toks[r.i]) && !fieldName.MatchString(r.toks[r.i]) {
		bare = append(bare, r.toks[r.i])
		r.i++
	}
	if len(bare) > 0 {
		n.Fields = append(n.Fields, Field{Name: "kind", Value: strings.Join(bare, " ")})
	}
	for r.i < len(r.toks) && r.toks[r.i] != "}" {
		name := r.toks[r.i]
		if !fieldName.MatchString(name) {
			return nil, fmt.Errorf("parse tree: %s: %q where a field name belongs", n.Type, name)
		}
		r.i++
		// A value is a node, a list, or scalar tokens up to the next field:
		// a Const's datum is a length and a bracketed run of bytes.
		var v any
		if r.i < len(r.toks) && (r.toks[r.i] == "{" || r.toks[r.i] == "(") {
			var err error
			if v, err = r.value(); err != nil {
				return nil, err
			}
		} else {
			var scalar []string
			for r.i < len(r.toks) && r.toks[r.i] != "}" && !fieldName.MatchString(r.toks[r.i]) {
				scalar = append(scalar, r.toks[r.i])
				r.i++
			}
			if s := strings.Join(scalar, " "); s != "<>" {
				v = s
			}
		}
		n.Fields = append(n.Fields, Field{Name: name[1:], Value: v})
	}
	if r.i >= len(r.toks) {
		return nil, fmt.Errorf("parse tree: %s is not closed", n.Type)
	}
	r.i++
	return n, nil
}

// expressionNodes are the raw expression nodes the form check does not enter:
// value markers ask about expressions (design §5.2).
var expressionNodes = map[string]bool{
	"A_EXPR": true, "A_CONST": true, "A_ARRAYEXPR": true, "A_INDICES": true, "A_INDIRECTION": true, "A_STAR": true,
	"BOOLEXPR": true, "CASEEXPR": true, "CASEWHEN": true, "COALESCEEXPR": true, "COLLATECLAUSE": true,
	"COLUMNREF": true, "FUNCCALL": true, "MINMAXEXPR": true, "NULLTEST": true, "BOOLEANTEST": true,
	"PARAMREF": true, "ROWEXPR": true, "SQLVALUEFUNCTION": true, "SUBLINK": true, "TYPECAST": true,
	"XMLEXPR": true, "XMLSERIALIZE": true, "GROUPINGFUNC": true, "SELECTSTMT": true, "SETTODEFAULT": true,
	"JSONOBJECTCONSTRUCTOR": true, "JSONARRAYCONSTRUCTOR": true, "JSONISPREDICATE": true, "JSONFUNCEXPR": true,
}

// statementOf is the statement of a printed tree: the utilityStmt of the
// Query debug_print_parse prints.
func statementOf(tree any) any {
	if q, ok := tree.(*Node); ok && q.Type == "QUERY" {
		for _, f := range q.Fields {
			if f.Name == "utilityStmt" {
				return f.Value
			}
		}
	}
	return tree
}

// Subcommands counts the subcommands of an ALTER TABLE statement's tree (the
// cmds of an ALTERTABLESTMT), and is 1 for any other statement: one
// operation (design §5.1).
func Subcommands(tree any) int {
	if n, ok := statementOf(tree).(*Node); ok && n.Type == "ALTERTABLESTMT" {
		for _, f := range n.Fields {
			if cmds, ok := f.Value.([]any); ok && f.Name == "cmds" {
				return len(cmds)
			}
		}
	}
	return 1
}

// constrTypes16 maps the names PostgreSQL 16's _outConstraint writes for a
// Constraint's contype to the ConstrType ordinals the grammar's forms use,
// which 17 and later write themselves (gen_node_support.pl).
var constrTypes16 = map[string]string{
	"NULL": "0", "NOT_NULL": "1", "DEFAULT": "2", "IDENTITY": "3", "GENERATED": "4",
	"CHECK": "5", "PRIMARY_KEY": "6", "UNIQUE": "7", "EXCLUSION": "8", "FOREIGN_KEY": "9",
	"ATTR_DEFERRABLE": "10", "ATTR_NOT_DEFERRABLE": "11", "ATTR_DEFERRED": "12", "ATTR_IMMEDIATE": "13",
}

// FormFacts lists what a statement's tree sets, for the form check: for each
// node outside expressions, NODE.field=value for each scalar field, and
// NODE.field for a field set to anything but a zero value (<>, false, 0, an
// empty list), which is what a grammar action setting it from a symbol asks
// (design §7). A zero scalar keeps its NODE.field=value: an enum's first
// value is 0 and asks to be seen like any other. Positions name nothing.
func FormFacts(tree any) []string {
	set := map[string]bool{}
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case *Node:
			if expressionNodes[v.Type] {
				return
			}
			for _, f := range v.Fields {
				if f.Name == "location" || f.Name == "stmt_location" || f.Name == "stmt_len" {
					continue
				}
				switch val := f.Value.(type) {
				case nil:
				case string:
					if v.Type == "CONSTRAINT" && f.Name == "contype" && constrTypes16[val] != "" {
						val = constrTypes16[val]
					}
					set[v.Type+"."+f.Name+"="+val] = true
					if val != "false" && val != "0" && val != `""` {
						set[v.Type+"."+f.Name] = true
					}
				case []any:
					if len(val) > 0 {
						set[v.Type+"."+f.Name] = true
					}
				default:
					set[v.Type+"."+f.Name] = true
				}
				walk(f.Value)
			}
		case []any:
			for _, x := range v {
				walk(x)
			}
		}
	}
	walk(statementOf(tree))
	facts := make([]string, 0, len(set))
	for f := range set {
		facts = append(facts, f)
	}
	sort.Strings(facts)
	return facts
}
