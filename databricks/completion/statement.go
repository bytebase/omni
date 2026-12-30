package completion

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

// inStatement returns the place, in the statement at sp, of the caret or of the
// outermost brackets that hold it.
func (s *scope) inStatement(sp span, e *env) place {
	x := s.at(sp)
	if x < 0 {
		return place{env: e}
	}
	lo := sp.lo
	if s.is(lo, "EXPLAIN") {
		lo++
		for s.is(lo, "EXTENDED") || s.is(lo, "FORMATTED") || s.is(lo, "CODEGEN") || s.is(lo, "COST") {
			lo++
		}
		return s.inStatement(span{lo, sp.hi}, e)
	}
	if s.is(lo, "WITH") {
		q := s.query(sp)
		if x >= q.body && (s.is(q.body, "INSERT") || s.is(q.body, "MERGE") || s.is(q.body, "UPDATE") || s.is(q.body, "DELETE")) {
			return s.inStatement(span{q.body, sp.hi}, e.with(q, len(q.ctes)))
		}
	}
	if x == lo {
		return place{env: e}
	}
	if s.startsQuery(lo) {
		return s.inQuery(sp, e)
	}
	var p place
	switch s.toks[lo].word {
	case "INSERT", "COPY":
		p = s.inInsert(span{lo, sp.hi}, x, e)
	case "UPDATE":
		p = s.inUpdate(span{lo + 1, sp.hi}, x, e)
	case "DELETE":
		p = s.inUpdate(span{lo + 1, sp.hi}, x, e)
	case "MERGE":
		p = s.inMerge(span{lo + 1, sp.hi}, x, e)
	case "EXECUTE":
		p = place{kind: kindConstant}
		if into := s.find(span{lo, x}, func(i int) bool { return s.is(i, "INTO") }); into < x &&
			s.find(span{into, x}, func(i int) bool { return s.is(i, "USING") }) == x {
			p.kind = kindNone // a variable
		}
	case "CALL":
		p = place{kind: kindExpr}
		if _, end := s.chain(lo + 1); x < end {
			p = place{kind: kindProcedure}
		}
	case "SET", "DECLARE", "RETURN", "IF", "WHILE", "ELSEIF", "UNTIL", "CASE", "FOR":
		p = place{kind: kindExpr}
		if query := s.queryAfter(span{lo + 1, sp.hi}); x >= query {
			return s.inQuery(span{query, sp.hi}, e)
		} else if s.is(lo, "SET", "CATALOG") {
			p.kind = kindCatalog
		} else if (s.is(lo, "SET") || s.is(lo, "DECLARE")) && s.find(span{lo, x}, func(i int) bool { return s.text(i) == "=" || s.is(i, "DEFAULT") }) == x {
			p.kind = kindNone
		}
	default:
		grants := s.is(lo, "GRANT") || s.is(lo, "REVOKE") || s.is(lo, "DENY") // of SELECT
		if query := s.queryAfter(span{lo + 1, sp.hi}); x >= query && !grants {
			p = s.inQuery(span{query, sp.hi}, e)
			if s.is(query-1, "RETURN") {
				p.outer = s.listed(span{lo, query})
			}
			return p
		}
		p = s.inObject(span{lo, sp.hi}, x, e)
	}
	if p.env == nil {
		p.env = e
	}
	return p
}

// queryAfter returns where a query a statement stores or writes starts, or
// sp.hi.
func (s *scope) queryAfter(sp span) int {
	return s.find(sp, func(i int) bool {
		return (s.is(i, "SELECT") || s.is(i, "WITH") && s.isName(i+1) && (s.is(i+2, "AS") || s.text(i+2) == "(") ||
			s.is(i-1, "AS") && s.startsQuery(i) && s.text(i) != "(") && s.text(i-1) != "." && s.text(i+1) != "."
	})
}

// inInsert returns the place of x in INSERT or COPY INTO.
func (s *scope) inInsert(sp span, x int, e *env) place {
	i := s.find(sp, func(i int) bool { return s.is(i, "INTO") || s.is(i, "OVERWRITE") }) + 1
	if s.is(i, "TABLE") && s.isName(i+1) {
		i++
	}
	parts, end := s.chain(i)
	if x >= i && x < end {
		return place{kind: kindRelation}
	}
	if x < i {
		return place{}
	}
	target := []*source{s.relation(parts, "", nil)}
	if s.is(end, "AS") && s.isName(end+1) {
		end++
	}
	if s.isName(end) && end != s.caret && (s.is(end-1, "AS") || !s.oneOf(end, notAliases) && !s.startsQuery(end)) {
		target[0].alias = s.toks[end].name
		end++
	}
	if s.is(sp.lo, "COPY") {
		if s.text(x) == "(" && x == end {
			return place{kind: kindColumn, sources: target}
		}
		return place{}
	}
	// The source is a query, or a VALUES, TABLE or FROM that starts one.
	query := s.find(span{end, sp.hi}, func(i int) bool {
		return s.text(i-1) != "." && (s.startsQuery(i) && (i > end || s.text(i) != "(" || s.startsQuery(i+1)))
	})
	if x >= query {
		if s.text(query) == "(" && x == query {
			return place{}
		}
		return s.inQuery(span{query, sp.hi}, e)
	}
	if s.text(x) == "(" && (x == end || s.is(x-1, "PARTITION") || s.is(x-1, "USING") || s.text(x-1) == ")") {
		return place{kind: kindColumn, sources: target}
	}
	if s.find(span{end, x}, func(i int) bool { return s.is(i, "REPLACE", "ON") }) < x && s.text(query) == "(" {
		source, _, _ := s.item(query, sp.hi, x, false, nil, e)
		target = append(target, source...)
	}
	if s.find(span{end, x}, func(i int) bool { return s.is(i, "WHERE") || s.is(i, "ON") }) < x {
		return place{kind: kindExpr, sources: target}
	}
	return place{}
}

// inUpdate returns the place of x in UPDATE or DELETE, after its first word.
func (s *scope) inUpdate(sp span, x int, e *env) place {
	if s.is(sp.lo, "FROM") {
		if x == sp.lo {
			return place{}
		}
		sp.lo++
	}
	body := s.find(sp, func(i int) bool { return i > sp.lo && (s.is(i, "SET") || s.is(i, "WHERE")) })
	target, _, _ := s.item(sp.lo, body, x, false, nil, nil)
	switch parts, end := s.chain(sp.lo); {
	case x < end && len(parts) > 0:
		return place{kind: kindRelation}
	case x <= body:
		return place{}
	}
	where := s.find(span{body, sp.hi}, func(i int) bool { return s.is(i, "WHERE") })
	if s.is(body, "SET") && x < where {
		return s.inAssignments(span{body + 1, where}, x, target, target)
	}
	return place{kind: kindExpr, sources: target}
}

// inMerge returns the place of x in MERGE, after its first word.
func (s *scope) inMerge(sp span, x int, e *env) place {
	word := func(lo int, w string) int {
		return s.find(span{lo, sp.hi}, func(i int) bool { return s.is(i, w) && s.text(i-1) != "." })
	}
	into := word(sp.lo, "INTO") + 1
	using := word(into, "USING")
	on := word(using, "ON")
	when := word(on, "WHEN")
	target, p, _ := s.item(into, using, x, false, nil, nil)
	if x < using {
		if p != nil && p.kind == kindRelation {
			return place{kind: kindRelation}
		}
		return place{}
	}
	from, p, _ := s.item(using+1, on, x, false, nil, e)
	if x < on {
		if p != nil {
			p.env, p.noCall = e, true
			return *p
		}
		return place{}
	}
	both := append(append([]*source{}, target...), from...)
	if x < when {
		return place{kind: kindExpr, sources: both}
	}
	for next := when; next < sp.hi && next <= x; next = word(when+1, "WHEN") {
		when = next
	}
	switch {
	case s.is(when, "WHEN", "NOT", "MATCHED", "BY", "SOURCE"):
		both = target
	case s.is(when, "WHEN", "NOT"):
		both = from
	}
	then := word(when, "THEN")
	switch {
	case x < then:
		if x > when && s.is(when+1, "NOT") && x <= when+2 || x == when+1 {
			return place{}
		}
		return place{kind: kindExpr, sources: both}
	case s.text(x) == "(" && s.is(x-1, "INSERT"):
		return place{kind: kindColumn, sources: target}
	case s.is(then+1, "UPDATE", "SET") && x > then+2:
		return s.inAssignments(span{then + 3, sp.hi}, x, target, both)
	case x == then+1:
		return place{}
	}
	return place{kind: kindExpr, sources: both}
}

var tables = []analysis.CandidateType{analysis.CandidateTable}

// inObject returns the place of x in a statement on an object of the catalog.
// The words before a name say what it names.
func (s *scope) inObject(sp span, x int, e *env) place {
	create := s.is(sp.lo, "CREATE")
	alter := s.is(sp.lo, "ALTER") || s.is(sp.lo, "OPTIMIZE") || s.is(sp.lo, "REORG") || s.is(sp.lo, "ANALYZE")
	if create {
		if i := s.find(sp, func(i int) bool { return s.is(i, "AS", "INSERT") || s.is(i, "AS", "MERGE") }) + 1; x >= i { // CREATE FLOW
			return s.inStatement(span{i, sp.hi}, e)
		}
		if i := s.find(sp, func(i int) bool { return s.is(i, "RETURN") }); x > i {
			return place{kind: kindExpr, sources: s.listed(sp)}
		}
	}
	if n := len(s.open); n > 0 && s.open[n-1] > sp.lo && (s.is(s.open[n-1]-1, "CHECK") || s.is(s.open[n-1]-1, "EXPECT")) {
		if create {
			return place{kind: kindExpr, sources: s.listed(sp)}
		}
		return place{kind: kindExpr, sources: s.objectTable(sp)}
	}
	if s.find(span{sp.lo, x}, func(i int) bool { return s.is(i, "TIMESTAMP", "AS", "OF") }) < x || // RESTORE, CLONE
		s.is(sp.lo, "ALTER") && s.find(span{sp.lo, x}, func(i int) bool { return s.is(i, "DEFAULT") }) < x {
		return place{kind: kindConstant}
	}
	if x != s.caret { // in brackets
		item := s.itemBefore(x)
		switch {
		case (create || s.is(sp.lo, "ALTER")) && s.find(item, func(i int) bool { return s.is(i, "DEFAULT") }) < item.hi:
			return place{kind: kindConstant}
		case create && s.text(item.hi) == "(" && s.is(item.hi-3, "GENERATED", "ALWAYS", "AS"):
			return place{kind: kindExpr, sources: s.listed(sp)}
		case s.is(x-1, "OPTIONS") && item.hi > item.lo && s.text(item.hi-1) != ".":
			return place{kind: kindConstant, begins: item.hi == s.caret && s.endsOperand(item.hi-1) && s.find(item, func(i int) bool { return s.text(i) == "=" }) == item.hi}
		case s.is(item.hi-1, "MASK"):
			return place{kind: kindFunction}
		}
		if create && s.text(x) == "(" && s.is(x-1, "BY") {
			return place{kind: kindColumn, sources: s.listed(sp)}
		}
		if alter && s.text(x) == "(" && (s.is(x-1, "BY") || s.is(x-1, "KEY") || s.is(x-1, "COLUMN") || s.is(x-1, "COLUMNS")) && !s.is(x-2, "ADD") {
			return place{kind: kindColumn, sources: s.objectTable(sp)}
		}
		if s.text(x) == "(" && s.is(x-1, "TABLE") && s.oneOf(sp.lo, map[string]bool{"CACHE": true}) {
			return place{kind: kindRelation, from: true}
		}
		if s.text(x) == "(" && s.is(x-2, "FROM", "STREAM") { // AUTO CDC FROM STREAM(table)
			return place{kind: kindRelation, from: true}
		}
		return place{}
	}
	if create && s.find(span{sp.lo, x}, func(i int) bool { return s.is(i, "POLICY") }) < x {
		in := 0 // the clause of the caret
		for i := sp.lo; i < x; i = s.next(i) {
			if s.is(i, "WHEN") || s.is(i, "MATCH", "COLUMNS") || s.is(i, "ON") || s.is(i, "USING") {
				in = i
			}
		}
		if s.is(in, "WHEN") || s.is(in, "MATCH") {
			return place{kind: kindTags, begins: x == in+2 && s.is(in, "MATCH")}
		}
	}
	start, qualifier := s.caretChain()
	i := start - 1
	for s.is(i, "EXISTS") || s.is(i, "NOT") || s.is(i, "IF") {
		i--
	}
	if alter {
		switch {
		case s.is(i, "COLUMN") && !s.is(i-1, "ADD"), s.is(i, "COLUMNS"), s.is(i, "AFTER"), s.is(i, "ALTER") && i > sp.lo:
			return place{kind: kindColumn, sources: s.objectTable(sp)}
		case (s.is(sp.lo, "OPTIMIZE") || s.is(sp.lo, "REORG")) && s.find(span{sp.lo, x}, func(i int) bool { return s.is(i, "WHERE") }) < x:
			return place{kind: kindExpr, sources: s.objectTable(sp)}
		case s.text(i) == "," && s.find(span{sp.lo, x}, func(i int) bool { return s.is(i, "COLUMNS") }) < x:
			return place{kind: kindColumn, sources: s.objectTable(sp)}
		}
	}
	if create && s.find(span{sp.lo + 1, x}, func(i int) bool { return s.toks[i].Kind == parser.TokBackquoted || s.toks[i].Kind == parser.TokIdent }) == x &&
		!s.is(i, "LIKE") && !s.is(i, "CLONE") {
		if s.oneOf(i, map[string]bool{"TABLE": true, "VIEW": true, "FUNCTION": true, "PROCEDURE": true, "VOLUME": true, "SCHEMA": true, "DATABASE": true}) {
			return place{kind: kindNew}
		}
		return place{}
	}
	if s.is(i, "STREAM") {
		i--
	}
	if (s.is(i, "FROM") || s.is(i, "INTO")) && s.find(sp, func(i int) bool { return s.is(i, "CDC") || s.is(i, "CHANGES") }) < x {
		return place{kind: kindRelation, from: s.is(i, "FROM")}
	}
	switch {
	case s.is(i, "TABLE"):
		if s.oneOf(sp.lo, map[string]bool{"DROP": true, "ALTER": true, "TRUNCATE": true, "REPAIR": true, "MSCK": true, "RESTORE": true, "UNDROP": true}) {
			return place{kind: kindRelation, only: tables}
		}
		return place{kind: kindRelation}
	case s.is(i, "VIEW"):
		if s.is(i-1, "MATERIALIZED") {
			return place{kind: kindRelation, only: []analysis.CandidateType{analysis.CandidateMaterializedView}}
		}
		return place{kind: kindRelation, only: []analysis.CandidateType{analysis.CandidateView}}
	case s.is(i, "SCHEMA"), s.is(i, "DATABASE"), s.is(i, "NAMESPACE"):
		if s.is(sp.lo, "SHOW", "CREATE") || !s.is(sp.lo, "SHOW") {
			return place{kind: kindSchema}
		}
	case s.is(i, "CATALOG"):
		return place{kind: kindCatalog}
	case s.is(i, "FUNCTION"), s.is(i, "MASK"), s.is(i-1, "ROW", "FILTER"):
		return place{kind: kindFunction}
	case s.is(i, "PROCEDURE"):
		return place{kind: kindProcedure}
	case s.is(i, "COLUMN") && s.is(sp.lo, "COMMENT"):
		if len(qualifier) > 0 {
			if r := s.cat.relationAt(qualifier); r != nil {
				return place{kind: kindColumn, sources: []*source{s.relation(qualifier, "", nil)}}
			}
		}
		return place{kind: kindRelation}
	case s.is(sp.lo, "USE") && i == sp.lo:
		return place{kind: kindSchema}
	case s.is(sp.lo, "SHOW") && (s.is(i, "IN") || s.is(i, "FROM")):
		switch {
		case s.is(sp.lo+1, "COLUMNS"):
			if s.isName(sp.lo+3) && i > sp.lo+3 {
				return place{kind: kindSchema}
			}
			return place{kind: kindRelation}
		case s.is(sp.lo+1, "STATISTICS"):
			return place{kind: kindRelation}
		case s.is(sp.lo+1, "SCHEMAS"), s.is(sp.lo+1, "DATABASES"):
			return place{kind: kindCatalog}
		}
		return place{kind: kindSchema}
	case s.is(sp.lo, "SHOW") && (s.is(i, "PARTITIONS") || s.is(i, "TBLPROPERTIES") || s.is(i, "STATISTICS")),
		(s.is(sp.lo, "DESCRIBE") || s.is(sp.lo, "DESC")) && (i == sp.lo || i == sp.lo+1 && (s.is(i, "EXTENDED") || s.is(i, "FORMATTED") || s.is(i, "HISTORY") || s.is(i, "DETAIL"))),
		(s.is(sp.lo, "DESCRIBE", "TABLE") || s.is(sp.lo, "DESC", "TABLE")) && i == sp.lo+2 && (s.is(i, "EXTENDED") || s.is(i, "FORMATTED")),
		(s.is(sp.lo, "OPTIMIZE") || s.is(sp.lo, "VACUUM")) && i == sp.lo,
		s.is(i, "CLONE"), create && s.is(i, "LIKE"):
		return place{kind: kindRelation}
	case (s.is(sp.lo, "DESCRIBE") || s.is(sp.lo, "DESC")) && s.endsOperand(i):
		// DESCRIBE table column
		return place{kind: kindColumn, sources: s.objectTable(sp)}
	}
	return place{}
}

// itemBefore returns what comes before the caret, or before the bracket that
// holds it, in its item of the list in the brackets at open.
func (s *scope) itemBefore(open int) span {
	item := span{open + 1, s.caret}
	for _, b := range s.open {
		if b > open {
			item.hi = b
			break
		}
	}
	for i := item.lo; i < item.hi; i = s.next(i) {
		if s.text(i) == "," {
			item.lo = i + 1
		}
	}
	return item
}

// objectTable returns the table the statement is on.
func (s *scope) objectTable(sp span) []*source {
	i := sp.lo + 1
	for s.is(i, "TABLE") || s.is(i, "IF") || s.is(i, "EXISTS") || s.is(i, "STREAMING") || s.is(i, "EXTENDED") || s.is(i, "FORMATTED") {
		i++
	}
	parts, _ := s.chain(i)
	return []*source{s.relation(parts, "", nil)}
}

// listed returns the names the first brackets of a CREATE declare: a table's
// columns or a routine's parameters.
func (s *scope) listed(sp span) []*source {
	open := s.find(sp, func(i int) bool { return s.text(i) == "(" })
	if open >= sp.hi {
		return nil
	}
	var out []column
	for _, item := range s.declarations(span{open + 1, min(s.match[open], sp.hi)}) {
		if s.isName(item.lo) && !s.is(item.lo, "CONSTRAINT") && !s.is(item.lo, "PRIMARY", "KEY") && !s.is(item.lo, "FOREIGN", "KEY") && !s.is(item.lo, "CHECK") {
			out = append(out, column{name: s.toks[item.lo].name})
		}
	}
	return []*source{{columns: fixed(out)}}
}
