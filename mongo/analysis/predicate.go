package analysis

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/mongo/ast"
)

// predicates collects what a read's conditions test: the field paths they
// name and, when they may test any field, the operator, stage or variable
// that lets them.
type predicates struct {
	fields map[Predicate]struct{}
	joins  int
	opaque string
}

func newPredicates() *predicates {
	return &predicates{fields: map[Predicate]struct{}{}}
}

// store sets a's Predicates and OpaquePredicate.
func (p *predicates) store(a *StatementAnalysis) {
	if len(p.fields) > 0 {
		a.Predicates = slices.SortedFunc(maps.Keys(p.fields), func(x, y Predicate) int {
			return cmp.Or(strings.Compare(x.Path, y.Path), cmp.Compare(x.Joins, y.Joins))
		})
	}
	a.OpaquePredicate = p.opaque
}

func (p *predicates) addField(path string) {
	p.fields[Predicate{Path: path, Joins: p.joins}] = struct{}{}
}

func (p *predicates) addOpaque(name string) {
	if p.opaque == "" {
		p.opaque = name
	}
}

// addFind adds the conditions of a find or findOne: its filter, and the index
// bounds min and max set as cursor methods or options.
func (p *predicates) addFind(s *ast.CollectionStatement) {
	if len(s.Args) > 0 {
		p.addFilter(s.Args[0], "")
	}
	if len(s.Args) > 2 {
		if options, ok := s.Args[2].(*ast.Document); ok {
			p.addKeys(field(options, "min"))
			p.addKeys(field(options, "max"))
		}
	}
	for _, cm := range s.CursorMethods {
		if cm.Method == "min" || cm.Method == "max" {
			for _, arg := range cm.Args {
				p.addKeys(arg)
			}
		}
	}
}

// addFilter adds the fields a query filter tests in the documents at prefix.
// $expr adds those its expression reads; any other top-level operator but
// $and, $or, $nor and $comment, such as $where, $text or $jsonSchema, may
// test fields it does not name.
func (p *predicates) addFilter(node ast.Node, prefix string) {
	doc, ok := node.(*ast.Document)
	if !ok {
		switch node.(type) {
		case nil, *ast.NullLiteral, *ast.Identifier:
		default:
			p.addOpaque("filter")
		}
		return
	}
	for _, kv := range doc.Pairs {
		switch {
		case kv.Key == "$and" || kv.Key == "$or" || kv.Key == "$nor":
			clauses, ok := kv.Value.(*ast.Array)
			if !ok {
				p.addOpaque(kv.Key)
				continue
			}
			for _, clause := range clauses.Elements {
				p.addFilter(clause, prefix)
			}
		case kv.Key == "$expr":
			p.addExpression(kv.Value, prefix)
		case kv.Key == "$comment":
		case strings.HasPrefix(kv.Key, "$"):
			p.addOpaque(kv.Key)
		default:
			path := joinPath(prefix, kv.Key)
			p.addField(path)
			p.addValue(kv.Value, path)
		}
	}
}

// addValue adds the fields of the documents a condition on path compares
// with, such as phone in {contact: {phone: "1"}}; operators apply to path
// itself, which the caller added.
func (p *predicates) addValue(node ast.Node, path string) {
	switch v := node.(type) {
	case *ast.Document:
		for _, kv := range v.Pairs {
			if !strings.HasPrefix(kv.Key, "$") {
				sub := joinPath(path, kv.Key)
				p.addField(sub)
				p.addValue(kv.Value, sub)
			}
		}
	case *ast.Array:
		for _, element := range v.Elements {
			p.addValue(element, path)
		}
	}
}

// addKeys adds the field names of a key document, such as a sort or an
// index bound.
func (p *predicates) addKeys(node ast.Node) {
	switch v := node.(type) {
	case nil:
	case *ast.Document:
		for _, kv := range v.Pairs {
			p.addField(kv.Key)
		}
	default:
		p.addOpaque("keys")
	}
}

// addExpression adds the fields an aggregation expression evaluated on the
// documents at prefix reads through field paths and $$ROOT or $$CURRENT.
// Another variable is bound to an expression the walk also visits. The whole
// document, $getField, $meta other than a score, JavaScript ($function,
// $accumulator) and a value it cannot read may read any field.
func (p *predicates) addExpression(node ast.Node, prefix string) {
	switch n := node.(type) {
	case nil, *ast.NumberLiteral, *ast.BoolLiteral, *ast.NullLiteral, *ast.RegexLiteral, *ast.Identifier:
	case *ast.StringLiteral:
		switch {
		case strings.HasPrefix(n.Value, "$$"):
			name, path, _ := strings.Cut(n.Value[2:], ".")
			if name != "ROOT" && name != "CURRENT" {
				return
			}
			if path == "" {
				p.addOpaque(n.Value)
				return
			}
			p.addField(joinPath(prefix, path))
		case strings.HasPrefix(n.Value, "$"):
			p.addField(joinPath(prefix, n.Value[1:]))
		}
	case *ast.Document:
		for _, kv := range n.Pairs {
			switch kv.Key {
			case "$literal", "$const":
			case "$getField", "$function", "$accumulator":
				p.addOpaque(kv.Key)
			case "$meta":
				if keyword, ok := kv.Value.(*ast.StringLiteral); !ok || !scoreMetadata[keyword.Value] {
					p.addOpaque(kv.Key)
				}
			default:
				p.addExpression(kv.Value, prefix)
			}
		}
	case *ast.Array:
		for _, element := range n.Elements {
			p.addExpression(element, prefix)
		}
	case *ast.HelperCall:
		if strings.HasPrefix(n.Name, "EJSON.") && n.Name != "EJSON.stringify" {
			p.addOpaque(n.Name)
			return
		}
		for _, arg := range n.Args {
			p.addExpression(arg, prefix)
		}
	default:
		p.addOpaque("expression")
	}
}

// addStage adds the conditions of a shape-preserving stage: a $match filter
// and the partition and order a window or fill computes over. $redact's
// condition runs at every level of the document, so it may test any field.
func (p *predicates) addStage(name string, spec ast.Node) {
	doc, _ := spec.(*ast.Document)
	switch name {
	case "$match":
		p.addFilter(spec, "")
	case "$redact":
		p.addOpaque(name)
	case "$setWindowFields", "$fill":
		if doc == nil {
			return
		}
		p.addExpression(field(doc, "partitionBy"), "")
		if fields, ok := field(doc, "partitionByFields").(*ast.Array); ok {
			for _, element := range fields.Elements {
				if s, ok := element.(*ast.StringLiteral); ok {
					p.addField(s.Value)
				}
			}
		}
		p.addKeys(field(doc, "sortBy"))
	}
}

// addJoin records a $lookup or $graphLookup join, when it has one, and adds
// the keys it matches: those of the document it joins from, then those of the
// documents it joins, under its "as".
func (p *predicates) addJoin(a *StatementAnalysis, join *JoinInfo, stage string, spec ast.Node) {
	doc, _ := spec.(*ast.Document)
	if doc == nil {
		return
	}
	if stage == "$lookup" {
		if local := stringField(doc, "localField"); local != "" {
			p.addField(local)
		}
	} else {
		p.addExpression(field(doc, "startWith"), "")
	}
	if join != nil {
		a.Joins = append(a.Joins, *join)
		p.joins = len(a.Joins)
	}
	as := stringField(doc, "as")
	for _, key := range []string{"foreignField", "connectFromField", "connectToField"} {
		if f := stringField(doc, key); f != "" {
			p.addField(joinPath(as, f))
		}
	}
	if match := field(doc, "restrictSearchWithMatch"); match != nil {
		p.addFilter(match, as)
	}
}

func stringField(doc *ast.Document, key string) string {
	if s, ok := field(doc, key).(*ast.StringLiteral); ok {
		return s.Value
	}
	return ""
}

// joinPath joins prefix and key with a dot, omitting the dot when prefix is empty.
func joinPath(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}
