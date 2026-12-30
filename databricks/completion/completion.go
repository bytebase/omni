// Package completion completes Databricks SQL.
//
//   - Keywords come from omni's Databricks parser, which is asked what it takes
//     at the caret (parser.ExpectedAt).
//   - Names come from the synced metadata and the statement itself: the tokens
//     around the caret say what the word there names and which tables, aliases
//     and CTEs are in scope (outline.go, scope.go, statement.go).
//   - Built-in functions come from databricks/internal/builtins, recorded from a
//     SQL warehouse.
package completion

import (
	"errors"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/internal/builtins"
	"github.com/bytebase/omni/databricks/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// caretWord is the word being typed at the caret: the bytes it takes in the
// statement, and what is typed of it before the caret, unquoted.
type caretWord struct {
	start, end int
	typed      string
	quoted     bool
}

// complete returns the candidates for stmt at a byte offset.
func complete(stmt string, caret int, cat *catalog, readOnly bool) []analysis.Candidate {
	word, before, ok := caretWordAt(stmt, caret)
	if !ok {
		return nil
	}
	after := tokensAfter(stmt[word.end:])
	o := newOutline(before, after)
	s := newScope(o, cat)
	c := &collector{scope: s, word: word, call: o.text(o.caret+1) != "("}

	start, qualifier := o.caretChain()
	var expected parser.Expectation
	if prefix := s.keywordPrefix(stmt[:word.start]); len(prefix) <= maxKeywordPrefix {
		expected = parser.ExpectedAt(prefix)
	}
	if !expected.NoName {
		p, levels := s.atCaret()
		if p.kind != kindExpr && p.kind != kindConstant && p.kind != kindTags || p.begins || !s.endsOperand(start-1) {
			c.names(p, levels, qualifier)
		}
	}
	if word.quoted || len(qualifier) > 0 {
		return c.out
	}
	functions := map[string]bool{} // CAST and the like, offered as a function
	for _, f := range c.out {
		if f.Type == analysis.CandidateFunction {
			functions[strings.ToUpper(strings.TrimSuffix(f.Text, "()"))] = true
		}
	}
	for _, kw := range expected.Keywords {
		if !functions[kw] && !(readOnly && s.writes(kw)) {
			c.add(kw, kw, analysis.CandidateKeyword, "", "")
		}
	}
	return c.out
}

// tokensAfter returns the tokens of rest, up to a comment that does not close.
func tokensAfter(rest string) []parser.Token {
	toks, err := parser.Tokenize(rest)
	if open := (*parser.ParseError)(nil); errors.As(err, &open) {
		toks, err = parser.Tokenize(rest[:open.Position])
	}
	if err != nil {
		return nil
	}
	return toks[:len(toks)-1]
}

// caretWordAt finds the word at caret and the tokens before it. It fails where
// nothing completes: in a string, a comment, a number or a parameter's name.
func caretWordAt(stmt string, caret int) (caretWord, []parser.Token, bool) {
	prefix := stmt[:caret]
	toks, err := parser.Tokenize(prefix)
	if err != nil {
		return caretWord{}, nil, false
	}
	toks = toks[:len(toks)-1] // EOF
	for i, t := range toks {
		if t.Kind != parser.TokInvalid {
			continue
		}
		if t.Text != "`" {
			return caretWord{}, nil, false
		}
		end := caret
		if n := strings.IndexAny(stmt[caret:], "`\n"); n >= 0 {
			end += n
			if stmt[end] == '`' {
				end++
			}
		}
		return caretWord{start: t.Start, end: end, typed: strings.ReplaceAll(prefix[t.Start+1:], "``", "`"), quoted: true}, toks[:i], true
	}
	end := caret
	for end < len(stmt) && isWordByte(stmt[end]) {
		end++
	}
	word := caretWord{start: caret, end: end}
	if n := len(toks); n > 0 && toks[n-1].End == caret {
		switch last := toks[n-1]; {
		case last.Kind != parser.TokBackquoted && last.Kind.IsIdentifier():
			word.start, word.typed = last.Start, last.Text
			toks = toks[:n-1]
		case caret > 0 && (isWordByte(stmt[caret-1]) || strings.ContainsRune("'\"`", rune(stmt[caret-1]))):
			return caretWord{}, nil, false
		}
	} else if more, err := parser.Tokenize(prefix + "x"); err != nil || len(more) != n+2 {
		return caretWord{}, nil, false // in a comment
	}
	if n := len(toks); n > 0 && toks[n-1].Kind == parser.TokColon {
		return caretWord{}, nil, false // :parameter, or a path into a JSON string
	}
	return word, toks, true
}

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c >= 0x80
}

// maxKeywordPrefix bounds the text keywords are asked for, which is parsed about
// a thousand times: this much takes a second or two. A longer one gets none.
const maxKeywordPrefix = 8 << 10

// keywordPrefix cuts from the text before the caret what cannot change the
// words the grammar takes there, since each of them costs a parse of the rest:
// the statements before the caret's, and what is outside the innermost query.
func (s *scope) keywordPrefix(prefix string) string {
	lo := s.statementStart()
	for _, b := range s.open {
		if b >= lo && b+1 < s.caret && s.startsQuery(b+1) {
			lo = b + 1
		}
	}
	if lo >= s.caret {
		if s.scripted() {
			if len(prefix) > maxKeywordPrefix {
				return "BEGIN SELECT 1;"
			}
			return prefix // END, ELSE and the like depend on the blocks before
		}
		return ""
	}
	whole := span{lo, s.caret}
	if s.startsQuery(lo) && s.text(lo) != "(" {
		q := s.query(whole)
		if q.body < s.caret && s.startsQuery(q.body) {
			whole.lo = q.body
		}
		for _, operand := range q.operands {
			if operand.lo < s.caret && operand.lo > whole.lo && s.startsQuery(operand.lo) && s.text(operand.lo) != "(" {
				whole.lo = operand.lo
			}
		}
	}
	return s.elided(prefix, whole)
}

// shortened returns the start of the query at sp, which the caret ends, with
// one name for all that each clause or pipe stage before the caret's holds, and
// where the caret's clause starts.
func (s *scope) shortened(prefix string, sp span) (string, int) {
	if stages := s.stages(sp); len(stages) > 1 {
		return "FROM x |> ", stages[len(stages)-1].lo
	}
	clauses := s.clauses(sp)
	if len(clauses) < 2 || !s.is(sp.lo, "SELECT") && !s.is(sp.lo, "FROM") {
		return "", sp.lo
	}
	var b strings.Builder
	start := sp.lo
	for _, c := range clauses[:len(clauses)-1] {
		if c.lo >= c.hi {
			return "", sp.lo // SELECT FROM: which of them is a name is the parser's to say
		}
		b.WriteString(prefix[s.toks[start].Start:s.toks[c.lo].Start] + "x ")
		start = c.hi
	}
	return b.String(), start
}

// structureWords start another part of a statement: a list goes on over none.
var structureWords = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "BY": true, "HAVING": true, "QUALIFY": true, "WINDOW": true, "LIMIT": true, "SET": true,
	"JOIN": true, "LATERAL": true, "ON": true, "WHEN": true, "THEN": true, "INTO": true, "USING": true, "VALUES": true, "UNION": true,
	"BEGIN": true, "END": true, "ELSE": true, "DO": true, "LOOP": true, "REPEAT": true, "IF": true, "TO": true, "FOR": true,
}

// elided returns the text of sp, which the caret ends, without what is between
// the first and the last item of each list open at the caret: a VALUES of a
// thousand rows takes the words that one of two takes.
func (s *scope) elided(prefix string, sp span) string {
	var b strings.Builder
	before, lo := s.shortened(prefix, sp)
	b.WriteString(before)
	if lo >= s.caret {
		return b.String()
	}
	from := s.toks[lo].Start
	for _, hi := range append(slices.Clone(s.open), s.caret) {
		if hi < lo {
			continue
		}
		var commas []int
		for i := lo; i < hi; i = s.next(i) {
			if s.text(i) == "," {
				commas = append(commas, i)
			}
		}
		for k := 0; k+1 < len(commas); k++ {
			item := span{commas[k] + 1, commas[k+1]}
			if s.find(item, func(i int) bool { return s.oneOf(i, structureWords) || s.toks[i].Kind == parser.TokOperatorPipe }) == item.hi {
				b.WriteString(prefix[from:s.toks[commas[k]].Start])
				from = s.toks[commas[k+1]].Start
			}
		}
		lo = hi + 1
	}
	b.WriteString(prefix[from:])
	return b.String()
}

// writeWords start a statement that changes something, or a part of one.
var writeWords = map[string]bool{
	"INSERT": true, "UPDATE": true, "DELETE": true, "MERGE": true,
}

// readWords start the statements a read-only session runs (analysis.Engine's
// ValidateQuery).
var readWords = map[string]bool{
	"SELECT": true, "WITH": true, "FROM": true, "VALUES": true, "TABLE": true, "SHOW": true, "DESCRIBE": true, "DESC": true,
	"EXPLAIN": true, "LIST": true, "EXTENDED": true, "FORMATTED": true, "CODEGEN": true, "COST": true,
}

// writes reports whether kw at the caret can only lead to a change.
func (s *scope) writes(kw string) bool {
	i := s.statementStart()
	if s.is(i, "EXPLAIN") {
		for i++; s.is(i, "EXTENDED") || s.is(i, "FORMATTED") || s.is(i, "CODEGEN") || s.is(i, "COST"); i++ {
		}
	}
	return i == s.caret && !readWords[kw] || writeWords[kw]
}

// collector gathers the candidates that start with the word typed.
type collector struct {
	*scope
	word caretWord
	call bool // no parenthesis follows the word
	out  []analysis.Candidate
}

func (c *collector) add(name, text string, typ analysis.CandidateType, definition, comment string) {
	if len(name) < len(c.word.typed) || !strings.EqualFold(name[:len(c.word.typed)], c.word.typed) {
		return
	}
	c.out = append(c.out, analysis.Candidate{Text: text, Type: typ, Definition: definition, Comment: comment})
}

// name adds a name of the catalog or the statement, quoted where it has to be.
func (c *collector) name(name string, typ analysis.CandidateType, definition, comment string) {
	if name == "" || strings.EqualFold(name, placeholder) {
		return
	}
	c.add(name, c.quote(name), typ, definition, comment)
}

// function adds a function spelled text, with the brackets of its call when they
// do not follow.
func (c *collector) function(name, text string, typ analysis.CandidateType, definition, comment string) {
	if c.call && !c.word.quoted {
		text += "()"
	}
	c.add(name, text, typ, definition, comment)
}

// names adds what p offers after qualifier.
func (c *collector) names(p place, levels [][]*source, qualifier []string) {
	switch p.kind {
	case kindExpr:
		c.expression(p, levels, qualifier)
	case kindConstant:
		c.functions(c.cat.schemaAt(qualifier), len(qualifier) == 0, false)
		if len(qualifier) == 1 {
			c.qualifiers(qualifier)
		}
	case kindTags:
		if len(qualifier) == 0 {
			for _, name := range []string{"has_tag", "has_tag_value"} {
				c.function(name, name, analysis.CandidateFunction, "", "")
			}
		}
	case kindColumn:
		for _, src := range p.sources {
			if len(qualifier) == 0 || src.namedBy(qualifier) {
				c.columns(src.columns())
			}
		}
	case kindRelation:
		if p.from && len(qualifier) == 0 {
			for e := p.env; e != nil; e = e.next {
				c.name(e.cte.name, analysis.CandidateTable, "", "")
			}
		}
		schema := c.cat.schemaAt(qualifier)
		for _, r := range relationsOf(schema) {
			if len(p.only) == 0 || slices.Contains(p.only, r.kind) {
				c.name(r.name, r.kind, r.schema+"."+r.name, r.comment)
			}
		}
		if p.from && !p.noCall {
			c.functions(schema, len(qualifier) == 0, true)
		}
		c.qualifiers(qualifier)
	case kindNew:
		c.qualifiers(qualifier)
	case kindSchema:
		c.qualifiers(qualifier)
	case kindCatalog:
		if len(qualifier) == 0 {
			c.catalogs()
		}
	case kindFunction, kindProcedure:
		schema := c.cat.schemaAt(qualifier)
		if p.kind == kindFunction {
			for _, f := range schema.GetFunctions() {
				c.name(f.GetName(), analysis.CandidateFunction, f.GetSignature(), f.GetComment())
			}
		} else {
			for _, f := range schema.GetProcedures() {
				c.name(f.GetName(), analysis.CandidateProcedure, f.GetSignature(), f.GetComment())
			}
		}
		c.qualifiers(qualifier)
	}
}

func (c *collector) catalogs() {
	for _, name := range c.cat.catalogNames() {
		c.name(name, analysis.CandidateCatalog, "", "")
	}
}

// qualifiers adds the schemas and catalogs that can come after qualifier in a
// name.
func (c *collector) qualifiers(qualifier []string) {
	var schemas []*metadatapb.SchemaMetadata
	switch len(qualifier) {
	case 0:
		schemas = c.cat.schemas(c.cat.request.DefaultDatabase)
		c.catalogs()
	case 1:
		schemas = c.cat.schemas(qualifier[0])
	}
	for _, s := range schemas {
		c.name(s.GetName(), analysis.CandidateSchema, "", s.GetComment())
	}
}

func (c *collector) columns(columns []column) {
	for _, col := range columns {
		c.name(col.name, analysis.CandidateColumn, col.definition, col.comment)
	}
}

// functions adds the functions of a schema, and the built-in ones: those a FROM
// clause calls when table is set, those an expression calls otherwise.
func (c *collector) functions(schema *metadatapb.SchemaMetadata, builtin, table bool) {
	if builtin {
		for _, f := range builtins.Functions() {
			if table && f.Table || !table && f.Scalar {
				c.function(f.Name, f.Name, analysis.CandidateFunction, "", "")
			}
		}
	}
	for _, f := range schema.GetFunctions() {
		if returnsTable(f) == table {
			c.function(f.GetName(), c.quote(f.GetName()), analysis.CandidateFunction, f.GetSignature(), f.GetComment())
		}
	}
}

func (c *collector) expression(p place, levels [][]*source, qualifier []string) {
	if len(qualifier) == 0 {
		for _, sources := range levels {
			for _, src := range sources {
				c.columns(src.columns())
				c.name(src.label(), analysis.CandidateTable, "", "")
			}
		}
		c.columns(p.aliases)
		c.functions(c.cat.schemaAt(nil), true, false)
		return
	}
	// The innermost query whose relation the qualifier names hides the others.
	for _, sources := range levels {
		found := false
		for _, src := range sources {
			if src.namedBy(qualifier) {
				c.columns(src.columns())
				found = true
			}
		}
		if found {
			return
		}
	}
	c.functions(c.cat.schemaAt(qualifier), false, false)
	if len(qualifier) == 1 {
		c.qualifiers(qualifier)
	}
}

// quote returns name as SQL reads it back: in backquotes when it is not a plain
// identifier or is a word the grammar gives a meaning. In a backquote already
// open, only the backquotes within it are doubled: the editor replaces the word,
// not the quote before it.
func (c *collector) quote(name string) string {
	escaped := strings.ReplaceAll(name, "`", "``")
	switch {
	case c.word.quoted:
		return escaped
	case !isPlain(name) || reservedWords[strings.ToUpper(name)]:
		return "`" + escaped + "`"
	}
	return name
}

func isPlain(name string) bool {
	for i := range len(name) {
		if !isWordByte(name[i]) || name[i] >= 0x80 {
			return false
		}
	}
	return name != "" && !(name[0] >= '0' && name[0] <= '9')
}
