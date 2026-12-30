package analysis

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/bytebase/omni/enginetest/span"
)

// planNode is an operator of a plan with the plans under it: children are those
// it reads its rows from, and inner those of the queries in its expressions.
type planNode struct {
	text            string
	column          int
	children, inner []*planNode
}

var planOperator = regexp.MustCompile(`^([ :]*[:+]- )?~?([A-Z].*)$`)

// readPlan reads the tree that EXPLAIN EXTENDED draws of an analyzed plan.
func readPlan(plan string) *planNode {
	root := &planNode{column: -1}
	var path []*planNode
	for line := range strings.Lines(plan) {
		m := planOperator.FindStringSubmatch(strings.TrimRight(line, "\n"))
		if m == nil || root.children != nil && m[1] == "" {
			continue
		}
		n := &planNode{text: m[2], column: len(m[1])}
		if m[1] == "" {
			root.children = []*planNode{n}
			path = []*planNode{n}
			continue
		}
		// A child's branch starts under its operator, and that of a query in an
		// expression one step further in.
		branch := len(m[1]) - 3
		for len(path) > 0 && path[len(path)-1].column > branch {
			path = path[:len(path)-1]
		}
		if len(path) == 0 {
			continue
		}
		parent := path[len(path)-1]
		if parent.column == branch {
			parent.children = append(parent.children, n)
		} else {
			parent.inner = append(parent.inner, n)
		}
		path = append(path, n)
	}
	if root.children == nil {
		return nil
	}
	return root.children[0]
}

// attribute is a column in a plan: its number, and the columns of tables it is
// made of.
type attribute struct {
	id      string
	sources map[string]bool
}

// planReader follows the columns of a plan to those of its tables.
type planReader struct {
	ctes   map[string][]attribute
	tables map[string]bool
	// unread is what the reader does not understand.
	unread []string
}

type attributes map[string]map[string]bool

func (r *planReader) unknown(format string, args ...any) {
	r.unread = append(r.unread, fmt.Sprintf(format, args...))
}

func ids(attrs []attribute, into attributes) attributes {
	out := maps.Clone(into)
	if out == nil {
		out = attributes{}
	}
	for _, a := range attrs {
		out[a.id] = a.sources
	}
	return out
}

var (
	attributeID  = regexp.MustCompile(`#(\d+)L?`)
	generator    = regexp.MustCompile(`^(.*), (?:true|false)(?:, [^\[]*)?, \[(.*)\]$`)
	definedID    = regexp.MustCompile(`#(\d+)L?$`)
	innerPlan    = regexp.MustCompile(`(?:(?:scalar|lateral)-subquery|exists|list)#\d+ \[[^\]]*\]`)
	schemaCall   = regexp.MustCompile(`\bworkspace\.omni_span\w*\.\w+\(`)
	systemColumn = regexp.MustCompile(`^_(metadata|object_metadata|change_type|commit_version|commit_timestamp)$`)
)

// read returns the columns of a node. outer holds those of the plans around it.
// counted says whether its tables are the statement's: those that a function
// reads are not.
func (r *planReader) read(n *planNode, outer attributes, counted bool) []attribute {
	if n == nil {
		r.unknown("no plan")
		return nil
	}
	operator, rest, _ := strings.Cut(n.text, " ")
	if at := strings.IndexByte(operator, '('); at >= 0 {
		operator, rest = operator[:at], n.text[at:]
	}
	child := func(i int) []attribute {
		if i < len(n.children) {
			return r.read(n.children[i], outer, counted)
		}
		return nil
	}
	switch operator {
	case "Relation":
		table, columns, _ := strings.Cut(rest, "[")
		if counted {
			r.tables[table] = true
		}
		return relationColumns(table, columns)
	case "SubqueryAlias":
		if len(n.children) == 1 && strings.HasPrefix(n.children[0].text, "StreamingRelation ") {
			table := strings.TrimSpace(rest)
			if counted {
				r.tables[table] = true
			}
			_, columns, _ := strings.Cut(n.children[0].text, "[")
			return relationColumns(table, columns)
		}
		return child(0)
	case "LocalRelation":
		var out []attribute
		for _, id := range attributeID.FindAllStringSubmatch(rest, -1) {
			out = append(out, attribute{id: id[1]})
		}
		return out
	case "Range", "OneRowRelation", "UnresolvedInlineTable", "ResolvedInlineTable":
		return nil
	case "WithCTE":
		for _, c := range n.children[:len(n.children)-1] {
			id, _, _ := strings.Cut(strings.TrimPrefix(c.text, "CTERelationDef "), ",")
			r.ctes[id] = r.read(c.children[0], outer, counted)
		}
		return child(len(n.children) - 1)
	case "CTERelationRef", "UnionLoopRef":
		id, refs, _ := strings.Cut(rest, ",")
		if operator == "UnionLoopRef" {
			id = "loop " + id
		}
		return renumbered(r.ctes[id], refs)
	case "UnionLoop":
		// What the rows read of the loop's own is read until nothing is added.
		id := "loop " + rest
		out := child(0)
		for {
			r.ctes[id] = out
			next := positions(out, child(1))
			if sameSources(out, next) {
				return next
			}
			out = next
		}
	case "Union", "Except", "Intersect":
		out := child(0)
		for i := range n.children[1:] {
			out = positions(out, child(i+1))
		}
		return out
	case "Join":
		return append(child(0), child(1)...)
	case "LateralJoin":
		left := child(0)
		return append(left, r.read(n.inner[0], ids(left, outer), counted)...)
	case "SQLFunctionNode":
		return r.read(n.children[0], outer, false)
	case "Filter", "Sort", "Distinct", "Deduplicate", "GlobalLimit", "LocalLimit", "Offset", "Sample", "View", "RepartitionByExpression", "PipeOperator", "CTERelationDef", "RebalancePartitions":
		in := child(0)
		for _, inner := range n.inner {
			r.read(inner, ids(in, outer), counted) // for its tables
		}
		return in
	case "Generate":
		in := child(0)
		m := generator.FindStringSubmatch(rest)
		out := r.expression(m[1], n, ids(in, outer), counted, nil)
		for _, id := range attributeID.FindAllStringSubmatch(m[2], -1) {
			in = append(in, attribute{id: id[1], sources: out})
		}
		return in
	case "Expand":
		in := ids(child(0), outer)
		lists := bracketed(rest)
		var out []attribute
		for i, item := range splitTop(lists[1]) {
			sources := map[string]bool{}
			for _, projection := range bracketed(lists[0]) {
				maps.Copy(sources, r.expression(splitTop(projection)[i], n, in, counted, nil))
			}
			out = append(out, attribute{id: attributeID.FindStringSubmatch(item)[1], sources: sources})
		}
		return out
	case "BinBy":
		in := child(0)
		known := ids(in, outer)
		part := func(name string) string {
			_, list, _ := strings.Cut(rest, name+"=[")
			list, _, _ = strings.Cut(list, "]")
			return list
		}
		bounds := r.expression(part(" range"), n, known, counted, nil)
		if len(bounds) == 0 {
			bounds = r.expression(part("range"), n, known, counted, nil)
		}
		spread := attributeID.FindAllStringSubmatch(part("distribute"), -1)
		for i, id := range attributeID.FindAllStringSubmatch(part("scaledDistribute"), -1) {
			sources := maps.Clone(bounds)
			maps.Copy(sources, known[spread[i][1]])
			in = append(in, attribute{id: id[1], sources: sources})
		}
		for _, id := range attributeID.FindAllStringSubmatch(part("appends"), -1) {
			in = append(in, attribute{id: id[1], sources: bounds})
		}
		return in
	case "Project", "Aggregate", "Window", "MatchRecognize":
		in := child(0)
		if len(n.children) == 1 && strings.HasPrefix(n.children[0].text, "UnionLoop ") {
			// The plan does not say the numbers of its columns, which are all
			// renamed here.
			loop := in
			in = nil
			for i, item := range items(bracketed(rest)[0]) {
				if id := attributeID.FindStringSubmatch(item); id != nil && i < len(loop) {
					in = append(in, attribute{id: id[1], sources: loop[i].sources})
				}
			}
		}
		known := ids(in, outer)
		lists := bracketed(rest)
		list := 0
		switch operator {
		case "Aggregate":
			list = len(lists) - 1 // after those it groups by, if any
		case "MatchRecognize":
			list = 3
		default:
		}
		queries := n.inner
		calls := 0
		for _, item := range items(lists[list]) {
			if schemaCall.MatchString(item) {
				calls++
			}
		}
		if calls > 1 && len(innerPlan.FindAllString(rest, -1)) < len(queries) {
			for _, query := range queries {
				r.read(query, known, false)
			}
			queries = nil
		}
		var out []attribute
		for _, item := range items(lists[list]) {
			m := definedID.FindStringSubmatch(item)
			if m == nil {
				r.unknown("no number: %s", item)
				continue
			}
			read := strings.TrimSuffix(item, m[0])
			if read == strings.TrimSpace(read) && !strings.Contains(read, " AS ") {
				read = item // the column itself
			}
			out = append(out, attribute{id: m[1], sources: r.expression(read, n, known, counted, &queries)})
		}
		if operator == "MatchRecognize" {
			return append(in, out...)
		}
		return out
	default:
		r.unknown("operator %s", operator)
		return child(0)
	}
}

// expression returns the columns that an expression reads. queries are the plans
// of those in it, in order, less those that expressions before it took.
func (r *planReader) expression(text string, n *planNode, known attributes, counted bool, queries *[]*planNode) map[string]bool {
	if queries == nil {
		queries = &n.inner
	}
	out := map[string]bool{}
	take := func(output, counted bool) {
		if len(*queries) == 0 {
			r.unknown("no plan of a query in %s", text)
			return
		}
		for _, a := range r.read((*queries)[0], known, counted) {
			if output {
				maps.Copy(out, a.sources)
			}
		}
		*queries = (*queries)[1:]
	}
	marks := innerPlan.FindAllString(text, -1)
	for _, mark := range marks {
		take(!strings.HasPrefix(mark, "exists"), counted)
	}
	text = innerPlan.ReplaceAllString(text, "")
	if schemaCall.MatchString(text) && len(marks) == 0 && len(n.inner) > 0 {
		// Nothing marks the query of a function's body, so of more than one call
		// the plan does not say whose it is.
		if len(*queries) > 0 {
			take(true, false)
		} else {
			out[span.Unstated] = true
		}
	}
	if strings.Contains(text, "semi_structured_extract_json_multi(") {
		out[span.Unstated] = true // it names its column without a number
	}
	for _, m := range attributeID.FindAllStringSubmatchIndex(text, -1) {
		id := text[m[2]:m[3]]
		sources, ok := known[id]
		before := text[:m[0]]
		if at := strings.LastIndexAny(before, " (["); strings.HasSuffix(before[:at+1], "lambda ") {
			continue
		}
		if !ok && !strings.Contains(planText(n), "\x00Range ") {
			r.unknown("no column #%s in %s", id, text)
		}
		maps.Copy(out, sources)
	}
	return out
}

func planText(n *planNode) string {
	text := "\x00" + n.text
	for _, c := range n.children {
		text += planText(c)
	}
	return text
}

func relationColumns(table, columns string) []attribute {
	var out []attribute
	columns, _, _ = strings.Cut(columns, "]")
	for _, item := range strings.Split(columns, ",") {
		m := definedID.FindStringSubmatch(item)
		if m == nil {
			continue
		}
		name := strings.TrimSpace(strings.TrimSuffix(item, m[0]))
		sources := map[string]bool{}
		if !systemColumn.MatchString(name) {
			sources[table+"."+name] = true
		}
		out = append(out, attribute{id: m[1], sources: sources})
	}
	return out
}

func renumbered(attrs []attribute, refs string) []attribute {
	var out []attribute
	for i, id := range attributeID.FindAllStringSubmatch(refs, -1) {
		if i < len(attrs) {
			out = append(out, attribute{id: id[1], sources: attrs[i].sources})
		}
	}
	return out
}

func positions(left, right []attribute) []attribute {
	out := slices.Clone(left)
	for i := range out {
		out[i].sources = maps.Clone(out[i].sources)
		if out[i].sources == nil {
			out[i].sources = map[string]bool{}
		}
		if i < len(right) {
			maps.Copy(out[i].sources, right[i].sources)
		}
	}
	return out
}

func sameSources(a, b []attribute) bool {
	return slices.EqualFunc(a, b, func(x, y attribute) bool { return maps.Equal(x.sources, y.sources) })
}

// bracketed returns what the outermost square brackets of text hold.
func bracketed(text string) []string {
	var out []string
	depth, start := 0, 0
	for i := range len(text) {
		switch text[i] {
		case '[':
			if depth == 0 {
				start = i + 1
			}
			depth++
		case ']':
			if depth--; depth == 0 {
				out = append(out, text[start:i])
			}
		default:
		}
	}
	return out
}

// items splits a list whose items each end in a column's number. What is named
// after a value has any commas and brackets of it.
func items(list string) []string {
	var out []string
	part := ""
	for _, item := range splitTop(list) {
		part += item
		if definedID.MatchString(part) {
			out = append(out, strings.TrimSpace(part))
			part = ""
		} else {
			part += ","
		}
	}
	return out
}

func splitTop(text string) []string {
	var out []string
	depth, start := 0, 0
	for i := range len(text) {
		switch text[i] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, text[start:i])
				start = i + 1
			}
		default:
		}
	}
	return append(out, text[start:])
}
