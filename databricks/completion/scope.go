package completion

import (
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

// kind is what the word at the caret names.
type kind int

const (
	kindNone     kind = iota // a new name, an alias, or nothing a catalog holds
	kindExpr                 // an expression
	kindConstant             // an expression that calls functions and reads no column
	kindTags                 // a policy's condition, which only asks for tags
	kindRelation             // a table or a view
	kindColumn               // a column of the place's sources, and nothing else
	kindSchema
	kindCatalog
	kindFunction
	kindProcedure
	kindNew // the name of an object being created: only its catalog and schema exist
)

// place is what a token of a statement can name.
type place struct {
	kind kind
	// sources are the relations whose columns are visible.
	sources []*source
	// aliases are the columns of the select list that are visible by name alone.
	aliases []column
	// only narrows a kindRelation to these types. Any type when empty.
	only []analysis.CandidateType
	// from says that a kindRelation is an item of a FROM clause, where a CTE or a
	// table function fits too.
	from bool
	// noCall says that a table function does not fit.
	noCall bool
	// begins says that the expression starts at the caret, whatever comes before.
	begins bool
	env    *env
	// outer are the parameters of the routine around the query.
	outer []*source
}

// env holds the CTEs visible at a place, the innermost first.
type env struct {
	cte   cte
	outer *env // what the CTE's own query sees
	next  *env
	self  bool
}

func (e *env) find(name string) *env {
	for ; e != nil; e = e.next {
		if strings.EqualFold(e.cte.name, name) {
			return e
		}
	}
	return nil
}

// with returns e with the first n CTEs of q.
func (e *env) with(q query, n int) *env {
	for _, c := range q.ctes[:n] {
		e = &env{cte: c, outer: e, next: e, self: q.recursive}
	}
	return e
}

// column is a column visible at a place.
type column struct {
	name, definition, comment string
	typ                       string // when it is known
}

// source is an item of a FROM clause, or the target of a DML statement.
type source struct {
	alias   string
	parts   []string // its name, when it is a name or a function
	columns func() []column
}

// label is the name that qualifies the source's columns.
func (s *source) label() string {
	if s.alias != "" || len(s.parts) == 0 {
		return s.alias
	}
	return s.parts[len(s.parts)-1]
}

// namedBy reports whether a qualifier names the source: its alias, or its name
// with any of its qualifiers.
func (s *source) namedBy(qualifier []string) bool {
	if s.alias != "" || len(s.parts) == 0 {
		return len(qualifier) == 1 && s.alias != "" && strings.EqualFold(s.alias, qualifier[0])
	}
	return len(qualifier) <= len(s.parts) &&
		slices.EqualFunc(s.parts[len(s.parts)-len(qualifier):], qualifier, strings.EqualFold)
}

// scope reads places of an outline against a catalog.
type scope struct {
	*outline
	cat     *catalog
	outputs map[span][]column // of the queries read, nil while one is being read
}

func newScope(o *outline, cat *catalog) *scope {
	return &scope{outline: o, cat: cat, outputs: map[span][]column{}}
}

// atCaret returns the place of the caret and the relations visible in it, the
// innermost query's first.
func (s *scope) atCaret() (place, [][]*source) {
	whole := s.statement()
	p := s.inStatement(whole, nil)
	levels := [][]*source{p.sources, p.outer}
	for _, b := range s.open {
		if b < whole.lo || !s.startsQuery(b+1) || s.caret == b+1 {
			continue
		}
		p = s.inQuery(span{b + 1, s.match[b]}, p.env)
		levels = append([][]*source{p.sources}, levels...)
	}
	p.aliases = append(slices.Clone(p.aliases), s.lambdaParameters(whole)...)
	return p, levels
}

// lambdaParameters returns the parameters of the lambdas around the caret.
func (s *scope) lambdaParameters(whole span) []column {
	var out []column
	lo := whole.lo
	for _, hi := range append(slices.Clone(s.open), s.caret) {
		if hi < lo {
			continue
		}
		for i := lo; i < hi; i = s.next(i) {
			if s.text(i) == "," {
				lo = i + 1
			}
		}
		for i := lo; i < hi; i = s.next(i) {
			switch {
			case s.text(i) != "->":
			case s.text(i-1) == ")":
				for k := i - 2; k >= lo && s.text(k) != "("; k-- {
					if s.isName(k) {
						out = append(out, column{name: s.toks[k].name})
					}
				}
			case s.isName(i - 1):
				out = append(out, column{name: s.toks[i-1].name})
			}
		}
		lo = hi + 1
	}
	return out
}

// statement returns the tokens of the statement at the caret, which in a script
// is one of a block's.
func (s *scope) statement() span {
	lo := s.statementStart()
	hi := lo
	for hi < len(s.toks) && (hi <= s.caret || s.text(hi) != ";") {
		hi++
	}
	return span{lo, hi}
}

// scripted reports whether a block opens before the caret.
func (s *scope) scripted() bool {
	_, script := s.opened()
	return script
}

// statementStart returns where the statement at the caret starts: in a script,
// after the last semicolon or the word that opens its block.
func (s *scope) statementStart() int {
	start, _ := s.opened()
	return start
}

// opened returns where the statement at the caret starts, and whether that is in
// a block. The words that open a list of statements are names elsewhere, so each
// counts only where a statement can go on with it.
func (s *scope) opened() (start int, script bool) {
	var procedure, handler bool // what the statement declares
	cases := 0                  // the CASE expressions open in it
	for i := 0; i < s.caret; i++ {
		opens := false
		switch s.toks[i].word {
		case "PROCEDURE":
			procedure = procedure || s.is(start, "CREATE")
		case "HANDLER":
			handler = handler || s.is(start, "DECLARE")
		case "BEGIN":
			opens = i == start || handler || procedure && s.is(i-1, "AS")
			script = script || opens
		case "NOT":
			opens = i == start && s.is(i-1, "BEGIN", "NOT", "ATOMIC")
		case "ATOMIC", "ELSE", "LOOP", "REPEAT":
			opens = script && i == start
		case "DO":
			opens = script && (s.is(start, "WHILE") || s.is(start, "FOR")) && s.text(i-1) != "," && s.text(i-1) != "." && !s.oneOf(i-1, nameWords)
		case "CASE":
			if i > start {
				cases++
			}
		case "END":
			cases = max(cases-1, 0)
		case "THEN":
			opens = script && cases == 0 && (s.is(start, "IF") || s.is(start, "ELSEIF") || s.is(start, "CASE") || s.is(start, "WHEN"))
		case "":
			opens = s.text(i) == ";" || script && s.text(i) == ":" && i == start+1 // a label
		}
		if opens {
			start, procedure, handler, cases = i+1, false, false, 0
		}
	}
	return start, script
}

// relation returns the source a name in a FROM clause is: a CTE, or a table or
// view of the catalog.
func (s *scope) relation(parts []string, alias string, e *env) *source {
	src := &source{alias: alias, parts: s.cat.full(parts)}
	if len(parts) == 1 {
		if found := e.find(parts[0]); found != nil {
			src.parts = parts
			src.columns = func() []column { return s.cteColumns(found) }
			return src
		}
	}
	src.columns = func() []column {
		r := s.cat.relationAt(parts)
		if r == nil {
			return nil
		}
		var out []column
		for _, c := range r.columns {
			out = append(out, column{name: c.GetName(), definition: r.schema + "." + r.name + " | " + c.GetType(), comment: c.GetComment(), typ: c.GetType()})
		}
		return out
	}
	return src
}

func (s *scope) cteColumns(e *env) []column {
	inner := e.outer
	if e.self {
		inner = &env{cte: e.cte, outer: e.outer, next: e.outer, self: true}
	}
	return renamed(s.output(e.cte.body, inner), e.cte.columns)
}

// renamed gives the columns the names a column list gives them.
func renamed(columns []column, names []string) []column {
	if len(names) == 0 {
		return columns
	}
	out := make([]column, len(names))
	for i, name := range names {
		if len(columns) == len(names) {
			out[i] = columns[i]
		}
		out[i].name = name
	}
	return out
}

// output returns the columns of the query at sp, those with a name.
func (s *scope) output(sp span, e *env) []column {
	if columns, ok := s.outputs[sp]; ok {
		return columns
	}
	s.outputs[sp] = nil // a recursive CTE reads itself
	q := s.query(sp)
	e = e.with(q, len(q.ctes))
	var out []column
	if len(q.operands) > 0 {
		stages := s.stages(q.operands[0])
		out = columnsOf(s.after(stages, len(stages), e))
	}
	s.outputs[sp] = out
	return out
}

func columnsOf(sources []*source) []column {
	var out []column
	for _, src := range sources {
		out = append(out, src.columns()...)
	}
	return out
}

func fixed(columns []column) func() []column { return func() []column { return columns } }

// after returns the relations the first n stages of a pipeline leave.
func (s *scope) after(stages []span, n int, e *env) []*source {
	first := stages[0]
	if s.text(first.lo) == "(" && s.startsQuery(first.lo+1) {
		inner := span{first.lo + 1, s.match[first.lo]}
		return s.piped([]*source{{columns: func() []column { return s.output(inner, e) }}}, stages[1:n], e)
	}
	var from, out []*source
	for _, c := range s.clauses(first) {
		switch c.word {
		case "FROM":
			from, _ = s.from(c.span, nil, e)
			if out == nil {
				out = from
			}
		case "TABLE":
			parts, _ := s.chain(c.lo)
			out = []*source{s.relation(parts, "", e)}
		case "VALUES":
			out, _, _ = s.item(c.lo-1, c.hi, -1, false, nil, e)
		}
	}
	for _, c := range s.clauses(first) {
		if c.word == "SELECT" {
			out = []*source{{columns: fixed(s.selected(c.span, from, false))}}
		}
	}
	return s.piped(out, stages[1:n], e)
}

// piped applies pipe stages to the relations before them.
func (s *scope) piped(in []*source, stages []span, e *env) []*source {
	for _, st := range stages {
		body := span{st.lo + 1, st.hi}
		switch {
		case s.is(st.lo, "SELECT"):
			in = []*source{{columns: fixed(s.selected(s.selectList(st), in, false))}}
		case s.is(st.lo, "EXTEND"):
			in = append(slices.Clone(in), &source{columns: fixed(s.selected(body, in, false))})
		case s.is(st.lo, "AGGREGATE"):
			list := body
			var groups []column
			for _, c := range s.clauses(body) {
				if c.word == "GROUP" {
					list.hi = c.lo - 2
					groups = s.selected(c.span, in, false)
				}
			}
			in = []*source{{columns: fixed(append(groups, s.selected(list, in, false)...))}}
		case s.is(st.lo, "DROP"):
			dropped := map[string]bool{}
			for _, item := range s.split(body) {
				if s.isName(item.lo) {
					dropped[strings.ToLower(s.toks[item.lo].name)] = true
				}
			}
			left := make([]*source, len(in))
			for i, src := range in {
				left[i] = &source{alias: src.alias, parts: src.parts, columns: func() []column { return without(src.columns(), dropped) }}
			}
			in = left
		case s.is(st.lo, "AS") && s.isName(st.lo+1):
			before := in
			in = []*source{{alias: s.toks[st.lo+1].name, columns: func() []column { return columnsOf(before) }}}
		case s.is(st.lo, "PIVOT"), s.is(st.lo, "UNPIVOT"):
			before := in
			in = []*source{s.pivoted(st.lo, &source{columns: func() []column { return columnsOf(before) }})}
		case s.isBinBy(st.lo):
			in, _ = s.aliased(s.next(st.lo+2), s.binned(st.lo, in))
		case s.oneOf(st.lo, joinWords), s.is(st.lo, "LATERAL"):
			in, _ = s.from(st, in, e)
		}
	}
	return in
}

// selectList returns the list of a pipe's SELECT, which a GROUP BY can follow.
func (s *scope) selectList(st span) span {
	if clauses := s.clauses(st); len(clauses) > 0 {
		return clauses[0].span
	}
	return span{st.lo + 1, st.hi}
}

func without(columns []column, names map[string]bool) []column {
	return slices.DeleteFunc(slices.Clone(columns), func(c column) bool { return names[strings.ToLower(c.name)] })
}

// selected returns the named columns of a select list over from. With
// aliasesOnly it returns only the names AS or a trailing word gives.
func (s *scope) selected(list span, from []*source, aliasesOnly bool) []column {
	if s.text(list.lo) == "/*+" {
		list.lo = s.find(list, func(i int) bool { return s.text(i) == "*/" }) + 1
	}
	if (s.is(list.lo, "DISTINCT") || s.is(list.lo, "ALL")) && s.text(list.lo+1) != "," {
		list.lo++
	}
	var out []column
	for _, item := range s.split(list) {
		parts, end := s.chain(item.lo)
		switch {
		case item.lo >= item.hi:
		case s.text(item.lo) == "*" || s.text(end) == "." && s.text(end+1) == "*":
			if aliasesOnly {
				continue
			}
			var excluded [][]string
			for i := item.lo; i < item.hi; i = s.next(i) {
				if s.is(i, "EXCEPT") && s.text(i+1) == "(" {
					for _, x := range s.split(span{i + 2, s.match[i+1]}) {
						if name, _ := s.chain(x.lo); len(name) > 0 {
							excluded = append(excluded, name)
						}
					}
				}
			}
			for _, src := range from {
				if len(parts) == 0 || src.namedBy(parts) {
					out = append(out, src.except(excluded)...)
				}
			}
		case end == item.hi:
			if aliasesOnly || item.lo <= s.caret && s.caret < item.hi {
				continue
			}
			out = append(out, resolve(parts, from))
		case s.text(end) == "(" && s.next(end) == item.hi && len(parts) == 1:
			if !aliasesOnly { // a generator names its own
				out = append(out, s.builtinColumns(parts[0], end, from)...)
			}
		case s.text(item.hi-1) == ")" && s.in(item.hi-1):
			// AS (a, b) names what a generator returns.
			for i := item.lo; i < item.hi; i = s.next(i) {
				if s.is(i, "AS") && s.text(i+1) == "(" && s.match[i+1] == item.hi-1 {
					for _, x := range s.split(span{i + 2, item.hi - 1}) {
						out = append(out, column{name: s.toks[x.lo].name})
					}
				}
			}
		case s.isName(item.hi-1) && item.hi-1 != s.caret && s.text(item.hi-2) != ".":
			if s.is(item.hi-2, "AS") || s.endsOperand(item.hi-2) && !s.is(item.hi-1, "END") {
				c := column{name: s.toks[item.hi-1].name}
				if s.isMap(s.unaliased(item), from) {
					c.typ = "MAP"
				}
				out = append(out, c)
			}
		}
	}
	return out
}

// except returns the source's columns without the ones * EXCEPT names. A field
// of a struct leaves the struct.
func (s *source) except(names [][]string) []column {
	excluded := map[string]bool{}
	for _, name := range names {
		last := len(name) - 1
		if last == 0 || s.namedBy(name[:last]) {
			excluded[strings.ToLower(name[last])] = true
		}
	}
	return without(s.columns(), excluded)
}

// resolve returns the column a name reads, with the name it was written with.
func resolve(parts []string, from []*source) column {
	name := parts[len(parts)-1]
	for _, src := range from {
		if len(parts) > 1 && !src.namedBy(parts[:len(parts)-1]) {
			continue
		}
		for _, c := range src.columns() {
			if strings.EqualFold(c.name, name) {
				c.name = name
				return c
			}
		}
	}
	return column{name: name}
}

// operandWords come before an operand; any other word is one or ends one.
var operandWords = map[string]bool{
	"SELECT": true, "DISTINCT": true, "ALL": true, "WHERE": true, "ON": true, "HAVING": true, "BY": true, "AND": true, "OR": true,
	"NOT": true, "IN": true, "LIKE": true, "ILIKE": true, "RLIKE": true, "REGEXP": true, "BETWEEN": true, "CASE": true, "WHEN": true,
	"THEN": true, "ELSE": true, "SET": true, "QUALIFY": true, "DIV": true, "FROM": true, "EXTEND": true, "AGGREGATE": true,
	"DROP": true, "USING": true, "RETURN": true, "IF": true, "WHILE": true, "UNTIL": true, "ELSEIF": true, "ANY": true,
	"SOME": true, "VALUES": true, "FOR": true, "LIMIT": true, "OFFSET": true, "OF": true, "DEFAULT": true, "IMMEDIATE": true,
}

// endsOperand reports whether the token at i ends an operand, so that a name
// after it is no part of the expression.
func (s *scope) endsOperand(i int) bool {
	if !s.in(i) {
		return false
	}
	switch t := s.toks[i]; {
	case t.word != "":
		return !operandWords[t.word] || s.text(i-1) == "."
	case t.name != "", t.Text == ")", t.Text == "]":
		return true
	case t.Text == "*":
		return s.text(i-1) == "." || !s.endsOperand(i-1)
	default:
		switch t.Kind {
		case parser.TokString, parser.TokDoubleQuoted, parser.TokInt, parser.TokDecimal, parser.TokExponent, parser.TokBigInt,
			parser.TokSmallInt, parser.TokTinyInt, parser.TokFloat, parser.TokDouble, parser.TokBigDecimal:
			return true
		}
	}
	return false
}

// inQuery returns the place, in the query at sp, of the caret or of the
// brackets that hold it.
func (s *scope) inQuery(sp span, e *env) place {
	x := s.at(sp)
	q := s.query(sp)
	for k, c := range q.ctes {
		if x == c.body.lo-1 {
			n := k
			if q.recursive {
				n++
			}
			return place{env: e.with(q, n)}
		}
	}
	e = e.with(q, len(q.ctes))
	for i, operand := range q.operands {
		if x < operand.lo || x >= operand.hi {
			continue
		}
		stages := s.stages(operand)
		for n, st := range stages {
			if x < st.lo || x >= st.hi {
				continue
			}
			var p place
			if n == 0 {
				p = s.inBlock(st, x, e)
				// What sorts a set operation sorts its result.
				if i > 0 && i == len(q.operands)-1 && p.kind == kindExpr && s.sorts(st, x) {
					p = place{kind: kindExpr, sources: []*source{{columns: func() []column { return s.output(sp, e) }}}}
				}
			} else {
				p = s.inStage(st, x, s.after(stages, n, e), e)
			}
			p.env = e
			return p
		}
	}
	return place{env: e}
}

// sorts reports whether x is in the ORDER BY or SORT BY of a block.
func (s *scope) sorts(block span, x int) bool {
	for _, c := range s.clauses(block) {
		if x >= c.lo && x < c.hi {
			return c.word == "ORDER" || c.word == "SORT" || c.word == "CLUSTER" || c.word == "DISTRIBUTE"
		}
	}
	return false
}

// inBlock returns the place of x in a query without set operations or pipes.
func (s *scope) inBlock(block span, x int, e *env) place {
	clauses := s.clauses(block)
	if s.text(block.lo) == "(" && s.startsQuery(block.lo+1) {
		return s.afterBracketed(block, x, e)
	}
	var from []*source
	for _, c := range clauses {
		if c.word != "FROM" {
			continue
		}
		var p *place
		if from, p = s.from(c.span, nil, e); x >= c.lo && x < c.hi {
			if p == nil {
				return place{}
			}
			return *p
		}
	}
	for _, c := range clauses {
		if x < c.lo || x >= c.hi {
			continue
		}
		switch c.word {
		case "LIMIT", "OFFSET":
			return place{kind: kindConstant}
		case "TABLE":
			return place{kind: kindRelation, from: true, noCall: true}
		case "INSERT":
			return s.inStatement(span{c.lo - 1, c.hi}, e)
		case "VALUES":
			return place{kind: kindExpr}
		}
		p := place{kind: kindExpr, sources: from}
		if s.isStarExcept(x) {
			p.kind = kindColumn
			return p
		}
		for _, sel := range clauses {
			if sel.word != "SELECT" {
				continue
			}
			list := sel.span
			if c.word == "SELECT" { // an item sees the aliases before it
				for _, item := range s.split(list) {
					if x >= item.lo {
						list.hi = item.lo
					}
				}
			}
			if c.word != "WHERE" {
				p.aliases = s.selected(list, from, true)
			}
		}
		return p
	}
	return place{}
}

// afterBracketed returns the place of x in a clause after a query in brackets:
// ORDER BY reads what the query does, as it would without them.
func (s *scope) afterBracketed(block span, x int, e *env) place {
	inner := span{block.lo + 1, s.match[block.lo]}
	for _, c := range s.clauses(span{inner.hi + 1, block.hi}) {
		switch {
		case x < c.lo || x >= c.hi:
		case c.word == "LIMIT" || c.word == "OFFSET":
			return place{kind: kindConstant}
		default:
			p := place{kind: kindExpr, sources: []*source{{columns: func() []column { return s.output(inner, e) }}}}
			q := s.query(inner)
			if len(q.operands) != 1 || len(s.stages(q.operands[0])) != 1 {
				return p
			}
			for _, in := range s.clauses(q.operands[0]) {
				if in.word == "FROM" {
					from, _ := s.from(in.span, nil, e.with(q, len(q.ctes)))
					p.sources = append(p.sources, from...)
				}
			}
			return p
		}
	}
	return place{}
}

// isStarExcept reports whether x is the bracket of * EXCEPT (columns).
func (s *scope) isStarExcept(x int) bool {
	return s.text(x) == "(" && s.is(x-1, "EXCEPT") && s.text(x-2) == "*"
}

// inStage returns the place of x in a pipe stage after the relations in.
func (s *scope) inStage(st span, x int, in []*source, e *env) place {
	if x == st.lo {
		return place{}
	}
	switch {
	case s.is(st.lo, "SELECT"), s.is(st.lo, "EXTEND"), s.is(st.lo, "AGGREGATE"):
		p := place{kind: kindExpr, sources: in}
		if s.isStarExcept(x) {
			p.kind = kindColumn
			return p
		}
		list := span{st.lo + 1, st.hi}
		if s.is(st.lo, "SELECT") {
			if list = s.selectList(st); x >= list.hi { // in its GROUP BY
				p.aliases = s.selected(list, in, true)
				return p
			}
		}
		for _, item := range s.split(list) {
			if x >= item.lo && x < item.hi && !s.is(st.lo, "AGGREGATE") {
				p.aliases = s.selected(span{list.lo, item.lo}, in, true)
			}
		}
		return p
	case s.is(st.lo, "SET"):
		return s.inAssignments(span{st.lo + 1, st.hi}, x, in, in)
	case s.is(st.lo, "DROP"):
		return place{kind: kindColumn, sources: in}
	case s.oneOf(st.lo, joinWords), s.is(st.lo, "LATERAL"):
		if _, p := s.from(st, in, e); p != nil {
			return *p
		}
		return place{}
	case s.isBinBy(st.lo):
		return s.inBinBy(st.lo, x, in)
	case s.is(st.lo, "LIMIT"), s.is(st.lo, "OFFSET"):
		return place{kind: kindConstant}
	case s.is(st.lo, "TABLESAMPLE") && s.text(x) == "(":
		return s.inSample(x)
	case s.is(st.lo, "AS"), s.is(st.lo, "TABLESAMPLE"):
		return place{}
	case s.is(st.lo, "UNION"), s.is(st.lo, "INTERSECT"), s.is(st.lo, "EXCEPT"), s.is(st.lo, "MINUS"):
		st.lo++
		if s.is(st.lo, "ALL") || s.is(st.lo, "DISTINCT") {
			st.lo++
		}
		if x < st.lo || s.text(x) == "(" && x == st.lo {
			return place{}
		}
		return s.inQuery(st, e)
	}
	return place{kind: kindExpr, sources: in}
}

// inSample returns the place in the brackets of TABLESAMPLE at open: a number of
// rows can be computed, a percentage cannot.
func (s *scope) inSample(open int) place {
	if s.is(s.match[open]-1, "PERCENT") {
		return place{}
	}
	return place{kind: kindConstant}
}

// inAssignments returns the place of x in column = value, ...: a column of
// targets, or an expression over sources.
func (s *scope) inAssignments(sp span, x int, targets, sources []*source) place {
	for _, item := range s.split(sp) {
		if x < item.lo || x >= item.hi {
			continue
		}
		if start, _ := s.caretChain(); x == s.caret && start == item.lo {
			return place{kind: kindColumn, sources: targets}
		}
	}
	return place{kind: kindExpr, sources: sources}
}

// joinWords lead to the next relation of a FROM clause.
var joinWords = map[string]bool{
	"JOIN": true, "INNER": true, "CROSS": true, "LEFT": true, "RIGHT": true, "FULL": true, "OUTER": true, "SEMI": true, "ANTI": true, "NATURAL": true,
}

// joins reports whether the word at i is part of a join, not a name or a call of
// left or right.
func (s *scope) joins(i int) bool {
	return s.oneOf(i, joinWords) && s.text(i-1) != "." && s.text(i+1) != "." && (s.text(i+1) != "(" || s.is(i, "JOIN"))
}

// notAliases are the words that go on after a relation rather than name it.
var notAliases = map[string]bool{
	"ON": true, "USING": true, "LATERAL": true, "WHERE": true, "SELECT": true, "INSERT": true, "PIVOT": true, "UNPIVOT": true,
	"TABLESAMPLE": true, "WITH": true, "FOR": true, "VERSION": true, "TIMESTAMP": true, "SYSTEM_VERSION": true, "SYSTEM_TIME": true,
	"MATCH_RECOGNIZE": true, "SET": true, "WHEN": true, "REPLACE": true, "BY": true, "PARTITION": true, "VALUES": true, "AS": true,
	"FROM": true, "QUALIFY": true, "WINDOW": true, "GROUP": true, "ORDER": true, "HAVING": true, "LIMIT": true,
}

// from reads the items of a FROM clause, or of a pipe's join after the
// relations before it. It returns them and, when the caret is in the clause,
// the caret's place.
func (s *scope) from(sp span, before []*source, e *env) ([]*source, *place) {
	x := s.at(sp)
	sources := slices.Clone(before)
	var at *place
	lateral := false
	last := len(sources)      // where the last item's relations start
	semi, hidden := false, -1 // a SEMI or ANTI join's right side is read by its condition alone
	for i := sp.lo; i < sp.hi; {
		if hidden >= 0 && !s.is(i, "ON") && !s.is(i, "USING") {
			sources, hidden = sources[:hidden:hidden], -1
		}
		semi = semi || s.is(i, "SEMI", "JOIN") || s.is(i, "ANTI", "JOIN")
		switch {
		case s.text(i) == ",":
			i, lateral = i+1, false
		case s.joins(i):
			i, lateral = i+1, false
		case s.is(i, "LATERAL", "VIEW"):
			i += 2
			if s.is(i, "OUTER") {
				i++
			}
			parts, end := s.chain(i)
			if x == end {
				at = &place{kind: kindExpr, sources: slices.Clone(sources)}
			} else if x >= i && x < end {
				at = &place{kind: kindRelation, from: true}
			}
			i = s.next(end)
			src, seen := &source{}, slices.Clone(sources)
			if s.isName(i) && !s.is(i, "AS") && !s.oneOf(i, joinWords) && !s.is(i, "LATERAL") {
				src.alias = s.toks[i].name
				i++
			}
			var names []string
			if s.is(i, "AS") {
				for i++; s.isName(i) && i < sp.hi; {
					names = append(names, s.toks[i].name)
					if i++; s.text(i) != "," {
						break
					}
					i++
				}
			}
			src.columns = func() []column { return renamed(s.functionColumns(parts, end, seen), names) }
			sources = append(sources, src)
		case s.is(i, "LATERAL"):
			i, lateral = i+1, true
		case s.is(i, "ON"):
			end := s.find(span{i + 1, sp.hi}, func(i int) bool {
				return s.text(i) == "," || s.joins(i) || s.is(i, "LATERAL")
			})
			if x > i && x < end {
				at = &place{kind: kindExpr, sources: slices.Clone(sources)}
			}
			i = end
		case s.is(i, "USING") && s.text(i+1) == "(":
			if x == i+1 {
				at = &place{kind: kindColumn, sources: []*source{common(slices.Clone(sources[:last]), slices.Clone(sources[last:]))}}
			}
			i = s.next(i + 1)
		default:
			items, p, end := s.item(i, sp.hi, x, lateral, sources, e)
			if p != nil {
				at = p
			}
			last = len(sources)
			if semi {
				semi, hidden = false, last
			}
			sources = append(sources, items...)
			i = max(end, i+1)
		}
	}
	if hidden >= 0 {
		sources = sources[:hidden]
	}
	return sources, at
}

// common returns the columns USING can name: those of both sides, or of one when
// the other's are not known.
func common(left, right []*source) *source {
	return &source{columns: func() []column {
		l, r := columnsOf(left), columnsOf(right)
		if len(l) == 0 {
			return r
		}
		if len(r) == 0 {
			return l
		}
		names := map[string]bool{}
		for _, c := range r {
			names[strings.ToLower(c.name)] = true
		}
		return slices.DeleteFunc(slices.Clone(l), func(c column) bool { return !names[strings.ToLower(c.name)] })
	}}
}

// item reads one relation of a FROM clause at i, and the clauses and the alias
// after it. before are the relations a LATERAL one sees.
func (s *scope) item(i, hi, x int, lateral bool, before []*source, e *env) ([]*source, *place, int) {
	var at *place
	var items []*source
	pivot := func(i int, in []*source) ([]*source, int) {
		if s.isBinBy(i) {
			if x == i+2 {
				p := s.inBinBy(i, x, in)
				at = &p
			}
			return s.binned(i, in), s.next(i + 2)
		}
		open := s.find(span{i, hi}, func(i int) bool { return s.text(i) == "(" })
		if x == open && open < hi {
			at = &place{kind: kindExpr, sources: in}
		}
		return []*source{s.pivoted(i, &source{columns: func() []column { return columnsOf(in) }})}, s.next(open)
	}
	inside := &place{}
	if lateral {
		inside = &place{kind: kindExpr, sources: slices.Clone(before)}
	}
	if s.is(i, "STREAM") && (s.isName(i+1) || s.text(i+1) == "(") {
		i++
	}
	end := i
	switch {
	case s.text(i) == "(" && s.startsQuery(i+1) && s.caret != i+1:
		body := span{i + 1, s.match[i]}
		items = []*source{{columns: func() []column { return s.output(body, e) }}}
		if x == i {
			at = inside
		}
		end = s.next(i)
	case s.text(i) == "(":
		items, at = s.from(span{i + 1, min(s.match[i], hi)}, nil, e)
		end = s.next(i)
	case s.is(i, "VALUES"):
		var columns []column
		columns, end = s.values(span{i + 1, hi})
		items = []*source{{columns: fixed(columns)}}
		if x > i && x < end {
			at = &place{kind: kindExpr}
		}
	case s.isName(i):
		var parts []string
		parts, end = s.chain(i)
		if x >= i && x < end {
			return nil, &place{kind: kindRelation, from: true}, end
		}
		if s.text(end) == "(" {
			if x == end {
				at = &place{kind: kindExpr, sources: inside.sources}
				if s.is(s.open[len(s.open)-1]-1, "TABLE") {
					at = &place{kind: kindRelation, from: true}
				}
			}
			open := end
			end = s.next(end)
			items = []*source{{parts: parts, columns: func() []column { return s.functionColumns(parts, open, inside.sources) }}}
		} else {
			items = []*source{s.relation(parts, "", e)}
		}
	default:
		return nil, nil, i + 1
	}

	// What comes between the relation and its alias.
	for end < hi {
		start := end
		switch {
		case s.is(end, "FOR") && !s.is(end+1, "AS"):
			end++
		case (s.is(end, "VERSION") || s.is(end, "TIMESTAMP") || s.is(end, "SYSTEM_VERSION") || s.is(end, "SYSTEM_TIME")) && s.is(end+1, "AS", "OF"):
			end = s.pastValue(end + 3)
			if x >= start+3 && x < end {
				at = &place{}
				if s.is(start, "TIMESTAMP") || s.is(start, "SYSTEM_TIME") {
					at.kind = kindConstant
				}
			}
		case (s.is(end, "TABLESAMPLE") || s.is(end, "WITH") || s.is(end, "REPEATABLE")) && s.text(end+1) == "(":
			if x == end+1 && s.is(end, "TABLESAMPLE") {
				p := s.inSample(x)
				at = &p
			}
			end = s.next(end + 1)
		case s.is(end, "PIVOT"), s.is(end, "UNPIVOT"), s.is(end, "MATCH_RECOGNIZE"), s.isBinBy(end):
			items, end = pivot(end, items)
		}
		if end == start {
			break
		}
	}

	explicit := s.is(end, "AS")
	if explicit {
		end++
	}
	if end >= hi || !s.isName(end) || !explicit && (s.oneOf(end, notAliases) || s.oneOf(end, joinWords)) {
		return items, at, end
	}
	if end == x {
		return items, &place{}, end + 1
	}
	alias := s.toks[end].name
	end++
	var names []string
	if s.text(end) == "(" {
		if x == end {
			at = &place{}
		}
		for _, c := range s.split(span{end + 1, s.match[end]}) {
			names = append(names, s.toks[c.lo].name)
		}
		end = s.next(end)
	}
	out := []*source{{alias: alias, columns: func() []column { return renamed(columnsOf(items), names) }}}
	for end < hi && (s.is(end, "PIVOT") || s.is(end, "UNPIVOT") || s.isBinBy(end)) {
		out, end = pivot(end, out)
		if end != x {
			out, end = s.aliased(end, out)
		}
	}
	return out, at, end
}

// aliased returns in under the alias that may be at i, and what follows it.
func (s *scope) aliased(i int, in []*source) ([]*source, int) {
	explicit := s.is(i, "AS")
	if explicit {
		i++
	}
	if i == s.caret || !s.isName(i) || !explicit && (s.oneOf(i, notAliases) || s.oneOf(i, joinWords) || s.isBinBy(i)) {
		return in, i
	}
	return []*source{{alias: s.toks[i].name, columns: func() []column { return columnsOf(in) }}}, i + 1
}

func (s *scope) isBinBy(i int) bool { return s.is(i, "BIN", "BY") && s.text(i+2) == "(" }

// inBinBy returns the place at x in the BIN BY at i, which reads in.
func (s *scope) inBinBy(i, x int, in []*source) place {
	start, _ := s.caretChain()
	switch {
	case x != i+2 || s.is(start-1, "AS"):
		return place{}
	case s.is(start-1, "RANGE"), s.is(start-1, "TO") && !s.is(start-2, "ALIGN"), s.is(s.open[len(s.open)-1]-1, "UNIFORM"):
		return place{kind: kindColumn, sources: in}
	}
	return place{kind: kindExpr, sources: in}
}

// binned returns the sources of the BIN BY at i over in. It adds the columns of
// the bin, and those it distributes lose the name of their table.
func (s *scope) binned(i int, in []*source) []*source {
	group := span{i + 3, min(s.match[i+2], len(s.toks))}
	distributed := map[string]bool{}
	if d := s.find(group, func(i int) bool { return s.is(i, "DISTRIBUTE", "UNIFORM") }); s.text(d+2) == "(" {
		for _, parts := range s.names(span{d + 3, min(s.match[d+2], group.hi)}) {
			distributed[strings.ToLower(parts[len(parts)-1])] = true
		}
	}
	var added []column
	for _, word := range []string{"BIN_START", "BIN_END", "BIN_DISTRIBUTE_RATIO"} {
		name := strings.ToLower(word)
		if k := s.find(group, func(i int) bool { return s.is(i, word, "AS") }); k < group.hi && s.isName(k+2) {
			name = s.toks[k+2].name
		}
		added = append(added, column{name: name, definition: "BIN BY"})
	}
	var out []*source
	for _, src := range in {
		out = append(out, &source{alias: src.alias, parts: src.parts, columns: func() []column { return without(src.columns(), distributed) }})
	}
	return append(out, &source{columns: func() []column {
		var columns []column
		for _, c := range columnsOf(in) {
			if distributed[strings.ToLower(c.name)] {
				columns = append(columns, c)
			}
		}
		return append(columns, added...)
	}})
}

// pastValue returns the token after the value at i, operands with arithmetic
// between them: current_timestamp() - INTERVAL 1 DAY.
func (s *scope) pastValue(i int) int {
	for {
		for s.text(i) == "-" || s.text(i) == "+" {
			i++
		}
		switch {
		case s.is(i, "INTERVAL"):
			for i++; s.in(i) && !s.isName(i) && s.text(i) != ")" && s.text(i) != ","; i++ {
				if s.isName(i + 1) { // its unit
					i++
				}
			}
		case s.isName(i):
			if _, i = s.chain(i); s.text(i) == "(" {
				i = s.next(i)
			} else if s.in(i) && s.toks[i].Kind == parser.TokString { // TIMESTAMP '...'
				i++
			}
		default:
			i = s.next(i)
		}
		switch s.text(i) {
		case "-", "+", "*", "/", "%", "||":
			i++
		default:
			return min(i, len(s.toks))
		}
	}
}

// values reads the rows of VALUES and returns its columns and the token after.
func (s *scope) values(sp span) ([]column, int) {
	n, i := 1, sp.lo
	if s.text(i) == "(" {
		n = len(s.split(span{i + 1, s.match[i]}))
	}
	for i < sp.hi {
		i = s.next(i)
		if s.text(i) == "(" { // the arguments of a call
			i = s.next(i)
		}
		if s.text(i) != "," {
			break
		}
		i++
	}
	var out []column
	for k := range n {
		out = append(out, column{name: "col" + strconv.Itoa(k+1)})
	}
	return out, min(i, sp.hi)
}

// pivoted returns what PIVOT or UNPIVOT at i makes of a relation: the columns
// it does not name, and the ones its lists add. PIVOT makes one of each value, or
// with several aggregates one of each value and aggregate: one_s.
func (s *scope) pivoted(i int, in *source) *source {
	unpivot := s.is(i, "UNPIVOT")
	if s.is(i, "MATCH_RECOGNIZE") {
		return &source{columns: fixed(nil)}
	}
	open := s.find(span{i, len(s.toks)}, func(i int) bool { return s.text(i) == "(" })
	if open >= len(s.toks) {
		return in
	}
	group := span{open + 1, s.match[open]}
	forAt := s.find(group, func(i int) bool { return s.is(i, "FOR") })
	list := s.find(group, func(i int) bool { return s.is(i, "IN") })
	var values []span
	if s.text(list+1) == "(" {
		values = s.split(span{list + 2, s.match[list+1]})
	}
	var read [][]string // the columns it names
	var added []column
	if unpivot {
		for _, item := range values {
			read = append(read, s.names(s.unaliased(item))...)
		}
		for _, name := range append(s.names(span{group.lo, forAt}), s.names(span{forAt + 1, list})...) {
			added = append(added, column{name: name[0]})
		}
	} else {
		read = s.names(span{forAt + 1, list})
		aggregates := s.split(span{group.lo, forAt})
		var suffixes []string
		for _, item := range aggregates {
			bare := s.unaliased(item)
			read = append(read, s.names(bare)...)
			if len(aggregates) == 1 {
				suffixes = append(suffixes, "")
			} else if bare.hi < item.hi {
				suffixes = append(suffixes, "_"+s.toks[item.hi-1].name)
			}
		}
		for _, item := range values {
			last := s.toks[item.hi-1]
			name := last.name
			if name == "" {
				name = strings.Trim(last.Text, `'"`)
			}
			for _, suffix := range suffixes {
				if name != ")" { // the text of an expression names it
					added = append(added, column{name: name + suffix})
				}
			}
		}
	}
	return &source{columns: func() []column {
		columns := in.columns()
		used := map[string]bool{}
		for _, parts := range read {
			name := parts[len(parts)-1]
			if !slices.ContainsFunc(columns, func(c column) bool { return strings.EqualFold(c.name, name) }) {
				name = parts[0] // a field of a struct
			}
			used[strings.ToLower(name)] = true
		}
		return append(without(columns, used), added...)
	}}
}

// names returns the dotted names in sp, but for those of the functions it calls.
func (s *scope) names(sp span) [][]string {
	var out [][]string
	for i := sp.lo; i < sp.hi; {
		parts, end := s.chain(i)
		if len(parts) > 0 && s.text(end) != "(" {
			out = append(out, parts)
		}
		i = max(end, i+1)
	}
	return out
}

// unaliased returns item without the alias it ends with.
func (s *scope) unaliased(item span) span {
	switch last := item.hi - 1; {
	case last <= item.lo || !s.isName(last) || s.text(last-1) == ".":
	case s.is(last-1, "AS"):
		item.hi -= 2
	case s.endsOperand(last - 1):
		item.hi--
	}
	return item
}

// builtinColumns returns the columns of a built-in generator or table function,
// whose arguments are in the brackets at open and read sources.
func (s *scope) builtinColumns(name string, open int, sources []*source) []column {
	var names []string
	args := s.split(span{open + 1, min(s.match[open], len(s.toks))})
	name = strings.ToLower(name)
	switch name {
	case "range":
		names = []string{"id"}
	case "sql_keywords":
		names = []string{"keyword", "isReserved"}
	case "variant_explode", "variant_explode_outer":
		names = []string{"pos", "key", "value"}
	case "explode", "explode_outer", "posexplode", "posexplode_outer":
		names = []string{"col"}
		if len(args) > 0 && s.isMap(args[0], sources) {
			names = []string{"key", "value"}
		}
		if strings.HasPrefix(name, "pos") {
			names = append([]string{"pos"}, names...)
		}
	case "json_tuple":
		for i := 1; i < len(args); i++ {
			names = append(names, "c"+strconv.Itoa(i-1))
		}
	case "stack": // of so many rows, and their values
		if len(args) > 1 {
			if rows, err := strconv.Atoi(s.text(args[0].lo)); err == nil && rows > 0 {
				for i := 0; i*rows < len(args)-1; i++ {
					names = append(names, "col"+strconv.Itoa(i))
				}
			}
		}
	}
	var out []column
	for _, n := range names {
		out = append(out, column{name: n, definition: name})
	}
	return out
}

var mapFunctions = map[string]bool{
	"map": true, "map_from_arrays": true, "map_from_entries": true, "map_concat": true, "map_filter": true, "map_zip_with": true,
	"transform_keys": true, "transform_values": true, "str_to_map": true,
}

// isMap reports whether the expression at sp is known to be a MAP.
func (s *scope) isMap(sp span, sources []*source) bool {
	if s.isName(sp.lo) && s.text(sp.lo+1) == "=>" {
		sp.lo += 2
	}
	parts, end := s.chain(sp.lo)
	switch {
	case len(parts) == 0:
		return false
	case s.text(end) != "(":
		return end >= sp.hi && strings.HasPrefix(strings.ToUpper(resolve(parts, sources).typ), "MAP")
	case s.is(sp.lo, "CAST") || s.is(sp.lo, "TRY_CAST"):
		return s.find(span{end + 1, s.match[end]}, func(i int) bool { return s.is(i, "AS", "MAP") }) < s.match[end]
	}
	return len(parts) == 1 && mapFunctions[strings.ToLower(parts[0])]
}

// functionColumns returns the columns of the table function named by parts,
// called with the arguments in the brackets at open.
func (s *scope) functionColumns(parts []string, open int, sources []*source) []column {
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 && s.text(open) == "(" {
		if out := s.builtinColumns(parts[0], open, sources); out != nil {
			return out
		}
	}
	var out []column
	for _, f := range s.cat.schemaAt(parts[:len(parts)-1]).GetFunctions() {
		if !strings.EqualFold(f.GetName(), parts[len(parts)-1]) {
			continue
		}
		toks, _ := parser.Tokenize(f.GetDefinition())
		def := newOutline(toks, nil)
		for i := range def.toks {
			if def.is(i, "RETURNS", "TABLE") && def.text(i+2) == "(" {
				for _, c := range def.declarations(span{i + 3, def.match[i+2]}) {
					out = append(out, column{name: def.toks[c.lo].name, definition: f.GetName(), typ: def.text(c.lo + 1)})
				}
				return out
			}
		}
	}
	return out
}
