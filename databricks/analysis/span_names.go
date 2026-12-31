package analysis

import (
	"errors"
	"strconv"
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

var (
	errComputedName      = errors.New("the text of the query does not hold its name")
	errUnknownDefinition = errors.New("its definition is not known")
)

// maxName is where the name of a column that has none in its query stops being
// written: no query uses one that long.
const maxName = 1 << 16

// name returns the name that a column without an alias gets: that of the column
// or the field it is, even cast to another type, or the expression as Databricks
// writes it, which another query can use between backquotes. Where the tree does
// not hold all that is written, it is the text of the expression.
func (s *scope) name(e ast.Expr) string {
	inner := e
	if cast, ok := inner.(*ast.Cast); ok {
		inner = cast.Expr
	}
	switch n := inner.(type) {
	case *ast.ColumnRef:
		hit, ok := s.lookup(n.Parts)
		if len(n.Parts) == 1 && ok && hit.sources == nil && !hit.plain && !hit.alias {
			if name := keywordFunctions[strings.ToLower(n.Parts[0])]; name != "" {
				return name
			}
		}
		if len(n.Parts) > 0 {
			return n.Parts[len(n.Parts)-1]
		}
	case *ast.Path:
		if n.Name != "" {
			return n.Name
		}
		// A key in brackets is in the text alone.
		if text := s.u.textAt(n); strings.HasSuffix(text, "']") {
			return text[strings.LastIndex(text, "['")+2 : len(text)-2]
		}
	case *ast.Field:
		if ref, ok := n.Expr.(*ast.ColumnRef); ok && n.Index == nil && ref != nil {
			return n.Name
		}
	default:
	}
	return s.nameInside(e)
}

// nameInside returns how an expression is written in the name of one around it.
func (s *scope) nameInside(e ast.Expr) string {
	w := &nameWriter{s: s}
	w.write(e)
	if w.unknown || w.b.Len() > maxName {
		return s.u.textAt(e)
	}
	return w.b.String()
}

// fieldName returns the name of a field of a struct made of e.
func (s *scope) fieldName(e ast.Expr, i int) string {
	switch n := e.(type) {
	case *ast.NamedExpr:
		if n.Alias != "" {
			return n.Alias
		}
		return s.fieldName(n.Expr, i)
	case *ast.ColumnRef:
		if len(n.Parts) > 0 {
			return n.Parts[len(n.Parts)-1]
		}
	case *ast.Field:
		if n.Name != "" {
			return n.Name
		}
	default:
	}
	return "col" + strconv.Itoa(i+1)
}

type nameWriter struct {
	s *scope
	b strings.Builder
	// unknown says that the tree leaves out a part of the name.
	unknown bool
}

func (w *nameWriter) write(e ast.Expr) {
	if w.unknown || w.b.Len() > maxName {
		return
	}
	s := w.s
	switch n := e.(type) {
	case *ast.Literal:
		w.literal(n)
	case *ast.Keyword:
		w.b.WriteString(strings.ToUpper(n.Word))
	case *ast.ColumnRef:
		w.column(n)
	case *ast.Star:
		for i, c := range s.star(n) {
			if i > 0 {
				w.b.WriteString(", ")
			}
			w.b.WriteString(c.name)
		}
	case *ast.Operation:
		w.operation(n)
	case *ast.Cast:
		function := "CAST("
		if n.Try {
			function = "TRY_CAST("
		}
		w.all(function, []ast.Expr{n.Expr}, "", " AS "+strings.ToUpper(n.Type)+")")
	case *ast.Case:
		w.b.WriteString("CASE")
		for _, when := range n.Whens {
			w.b.WriteString(" WHEN ")
			if n.Operand != nil {
				w.all("(", []ast.Expr{n.Operand, when.Cond}, " = ", ")")
			} else {
				w.write(when.Cond)
			}
			w.b.WriteString(" THEN ")
			w.write(when.Result)
		}
		if n.Else != nil {
			w.b.WriteString(" ELSE ")
			w.write(n.Else)
		}
		w.b.WriteString(" END")
	case *ast.Call:
		w.call(n)
	case *ast.NamedExpr:
		w.write(n.Expr)
		if n.Alias != "" {
			w.b.WriteString(" AS " + n.Alias)
		}
	case *ast.NamedArg:
		w.write(n.Value)
	case *ast.Row:
		w.b.WriteString("named_struct(")
		for i, item := range n.Items {
			if i > 0 {
				w.b.WriteString(", ")
			}
			w.b.WriteString(s.fieldName(item, i) + ", ")
			w.write(item)
		}
		w.b.WriteString(")")
	case *ast.Field:
		w.write(n.Expr)
		if n.Index == nil {
			w.b.WriteString("." + n.Name)
		} else if name, ok := s.u.literal(n.Index); ok && s.isStruct(n.Expr) {
			w.b.WriteString("." + name)
		} else {
			w.all("[", []ast.Expr{n.Index}, "", "]")
		}
	case *ast.Subquery:
		w.subquery("scalarsubquery(", n)
	default:
		w.unknown = true
	}
}

func (s *scope) isStruct(e ast.Expr) bool {
	t := s.typeOf(e)
	return t != nil && t.kind == "STRUCT"
}

func (w *nameWriter) all(before string, exprs []ast.Expr, between, after string) {
	w.b.WriteString(before)
	for i, e := range exprs {
		if i > 0 {
			w.b.WriteString(between)
		}
		w.write(e)
	}
	w.b.WriteString(after)
}

// column writes a name without the table's.
func (w *nameWriter) column(n *ast.ColumnRef) {
	hit, ok := w.s.lookup(n.Parts)
	if !ok || hit.outer {
		// What is outside is written with its table, in outer().
		w.b.WriteString("outer(" + strings.Join(n.Parts, ".") + ")")
		return
	}
	name := strings.Join(n.Parts[len(n.Parts)-1-hit.fields:], ".")
	switch {
	case hit.alias:
		name = "lateralAliasReference(" + name + ")"
	case hit.sources == nil && !hit.plain && len(n.Parts) == 1:
		if function := keywordFunctions[strings.ToLower(name)]; function != "" {
			name = function
		} else if w.s.names != nil {
			name = "namedlambdavariable()"
		}
	default:
	}
	w.b.WriteString(name)
}

// literal writes a string as its value, and a number without the letters of its
// type.
func (w *nameWriter) literal(n *ast.Literal) {
	text := w.s.u.textAt(n)
	if value, ok := w.s.u.literal(n); ok {
		w.b.WriteString(value)
		return
	}
	switch strings.ToUpper(text) {
	case "TRUE", "FALSE":
		text = strings.ToLower(text)
	case "NULL":
		text = "NULL"
	default:
		if text != "" && (text[0] >= '0' && text[0] <= '9' || text[0] == '.') {
			number := strings.TrimRight(text, "LlSsYyBbDdFf")
			if strings.ContainsAny(number, "eE") || strings.HasPrefix(number, ".") {
				w.unknown = true
			}
			text = number
		}
	}
	w.b.WriteString(text)
}

func (w *nameWriter) operation(n *ast.Operation) {
	if n.Op == "EXISTS" {
		w.subquery("exists(", n.Args[0])
		return
	}
	op, negated := n.Op, false
	if rest, ok := strings.CutPrefix(op, "NOT "); ok {
		op, negated = rest, true
	}
	switch op {
	case "<>", "!=":
		op, negated = "=", true
	case "IS NOT NULL":
	case "IS DISTINCT FROM":
		op, negated = "<=>", true
	case "IS NOT DISTINCT FROM":
		op = "<=>"
	default:
		if rest, ok := strings.CutPrefix(op, "IS NOT "); ok {
			op, negated = "IS "+rest, true
		}
	}
	if len(n.Args) == 0 {
		w.unknown = true
		return
	}
	if negated && !strings.HasPrefix(op, "LIKE ") {
		w.b.WriteString("(NOT ")
		defer w.b.WriteString(")")
	}
	left, rest := n.Args[:1], n.Args[1:]
	switch op {
	case "NOT", "-", "+", "~":
		if len(rest) > 0 {
			w.all("(", n.Args, " "+op+" ", ")")
			return
		}
		switch _, number := n.Args[0].(*ast.Literal); {
		case op == "~":
			w.all("~", left, "", "")
		case op == "-" && number:
			w.all("-", left, "", "")
		default:
			w.all("("+op+" ", left, "", ")")
		}
	case "||":
		w.all("concat(", n.Args, ", ", ")")
	case "==":
		w.all("(", n.Args, " = ", ")")
	case "DIV":
		w.all("(", n.Args, " div ", ")")
	case "IS NULL", "IS NOT NULL":
		w.all("(", left, "", " "+op+")")
	case "IS UNKNOWN":
		w.all("(", left, "", " IS NULL)")
	case "IS TRUE", "IS FALSE":
		w.all("(", left, "", " <=> "+strings.ToLower(op[3:])+")")
	case "BETWEEN":
		// Each bound writes the value, so one inside another would double it.
		if _, nested := n.Args[0].(*ast.Operation); nested || len(rest) != 2 {
			w.unknown = true
			return
		}
		w.all("((", []ast.Expr{n.Args[0], rest[0]}, " >= ", ") AND ")
		w.all("(", []ast.Expr{n.Args[0], rest[1]}, " <= ", "))")
	case "IN":
		w.all("(", left, "", " IN (")
		if len(rest) == 1 {
			if _, ok := rest[0].(*ast.Subquery); ok {
				w.subquery("listquery(", rest[0])
				w.b.WriteString("))")
				return
			}
		}
		w.all("", rest, ", ", "))")
	case "LIKE":
		w.all("", n.Args[:min(2, len(n.Args))], " LIKE ", "")
		if len(rest) > 1 {
			w.b.WriteString(" ESCAPE " + w.s.u.textAt(rest[1]))
		}
	case "ILIKE":
		w.all("(", n.Args[:min(2, len(n.Args))], " ILIKE ", ")")
	case "LIKE ANY", "LIKE SOME", "LIKE ALL":
		w.all(map[bool]string{true: "notlike", false: "like"}[negated]+strings.ToLower(strings.Replace(op[5:], "SOME", "ANY", 1))+"(", left, "", ")")
	case "COLLATE":
		words := strings.Fields(w.s.u.textAt(n))
		w.all("collate(", left, "", ", "+strings.Trim(words[len(words)-1], "`)")+")")
	case "RLIKE", "REGEXP":
		w.all("RLIKE(", n.Args, ", ", ")")
	default:
		if strings.ContainsAny(op, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") && op != "AND" && op != "OR" || len(rest) != 1 {
			w.unknown = true
			return
		}
		w.all("(", n.Args, " "+op+" ", ")")
	}
}

// subquery writes the value of a query, by the columns from outside that it
// names.
func (w *nameWriter) subquery(before string, e ast.Expr) {
	n, ok := e.(*ast.Subquery)
	if !ok {
		w.unknown = true
		return
	}
	w.b.WriteString(before)
	first := true
	for _, ref := range w.s.u.outerNames[n] {
		if !first {
			w.b.WriteString(", ")
		}
		first = false
		w.b.WriteString(ref)
	}
	w.b.WriteString(")")
}

// call writes a call by the name of the function that it is another name of,
// and one of a schema's by its full name with every argument in its place.
func (w *nameWriter) call(n *ast.Call) {
	name, builtin := isBuiltin(n.Name)
	if n.Name == nil || n.Over != nil || n.WithinGroup != nil {
		w.unknown = true
		return
	}
	s, args := w.s, n.Args
	if builtin && jsonFunctions[name] {
		w.jsonCall(strings.ToUpper(name), args)
		return
	} else if builtin {
		// below
	} else if f := s.u.functionOf(n.Name, s.u.in); f != nil {
		ordered := make([]ast.Expr, 0, len(args))
		for _, p := range f.parameters {
			for _, arg := range args {
				if named, ok := arg.(*ast.NamedArg); ok && strings.EqualFold(named.Name, p.name) {
					ordered = append(ordered, named.Value)
				}
			}
		}
		if len(ordered) != len(args) {
			ordered = args
		}
		w.all(strings.Join(f.name, ".")+"(", ordered, ", ", ")")
		return
	} else {
		w.unknown = true
		return
	}
	unit := false
	if len(args) > 0 {
		_, unit = args[0].(*ast.Keyword)
	}
	if n.Distinct {
		name += "(DISTINCT "
	} else {
		name += "("
	}
	end := ")"
	switch {
	case name == "count(" && len(args) == 1 && isStar(args[0]):
		w.b.WriteString("count(1)")
		args, name, end = nil, "", ""
	case name == "if(":
		name, end = "(IF(", "))"
	case unit && len(args) == 3 && (name == "dateadd(" || name == "date_add(" || name == "timestampadd("):
		name = "timestampadd("
	case unit && len(args) == 3 && (name == "datediff(" || name == "date_diff(" || name == "timestampdiff(" || name == "timediff("):
		name = "timestampdiff("
	case name == "extract(" && unit && len(args) == 2:
		w.all("extract(", args, " FROM ", ")")
		args, name, end = nil, "", ""
	case name == "trim(" && unit && len(args) == 3:
		w.all("TRIM(", args[:2], " ", " FROM ")
		args, name = args[2:], ""
	case unit:
		w.unknown = true
		return
	case timeWindows[strings.TrimSuffix(name, "(")]:
		w.b.WriteString(strings.TrimSuffix(name, "("))
		args, name, end = nil, "", ""
	case name == "div(" && len(args) == 2:
		w.all("(", args, " div ", ")")
		args, name, end = nil, "", ""
	case name == "overlay(" && len(args) == 3:
		end = ", -1)"
	case name == "position(":
		name, end = "locate(", ", 1)"
	case (name == "first(" || name == "last(" || name == "any_value(") && len(args) == 2:
		args = args[:1]
	default:
	}
	w.all(name, args, ", ", end)
	if n.Filter != nil {
		w.all(" FILTER (WHERE ", []ast.Expr{n.Filter}, "", ")")
	}
}

// jsonFunctions have clauses among their arguments, each a Keyword.
var jsonFunctions = wordSet("json_value json_exists json_query json_array")

// jsonCall writes a call of one of jsonFunctions, with its path in quotes.
func (w *nameWriter) jsonCall(name string, args []ast.Expr) {
	w.b.WriteString(name + "(")
	clause := false
	for i, arg := range args {
		_, isClause := arg.(*ast.Keyword)
		switch {
		case i == 0:
		case clause || isClause:
			w.b.WriteString(" ")
		default:
			w.b.WriteString(", ")
		}
		if path, ok := w.s.u.literal(arg); ok && i == 1 && name != "JSON_ARRAY" {
			w.b.WriteString("'" + path + "'")
		} else {
			w.write(arg)
		}
		// A value of JSON_ARRAY follows FORMAT JSON as it does another value.
		clause = isClause && name != "JSON_ARRAY"
	}
	w.b.WriteString(")")
}

func isStar(e ast.Expr) bool {
	star, ok := e.(*ast.Star)
	return ok && star.Qualifier == nil
}
