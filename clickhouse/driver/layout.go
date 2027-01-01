package driver

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/clickhouse/deparse"
	chparser "github.com/bytebase/omni/clickhouse/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// A statement is the text system.tables.create_table_query states for an
// object, and its tokens. No system table states a column's TTL, settings and
// statistics, a dictionary's source and layout, or when a materialized view is
// refreshed, so a sync reads them, and the clauses beside them, from there.
//
// ClickHouse writes the text from its own syntax tree, so its keywords are in
// upper case, its columns in backquotes and its clauses in one order. That is
// what this reads. It is not a parser of what a user may write.
type statement struct {
	text   string
	tokens []chparser.Token
}

func newStatement(text string) (statement, error) {
	tokens, err := chparser.Tokenize(text)
	if err != nil {
		return statement{}, err
	}
	tokens = slices.DeleteFunc(tokens, func(token chparser.Token) bool { return token.Type == chparser.TokEOF })
	return statement{text: text, tokens: tokens}, nil
}

// slice returns the text of the tokens [from, to).
func (s statement) slice(from, to int) string {
	if from >= to {
		return ""
	}
	return s.text[s.tokens[from].Pos:s.tokens[to-1].End]
}

func (s statement) is(i int, t chparser.TokenType) bool {
	return i < len(s.tokens) && s.tokens[i].Type == t
}

// words reports whether the tokens from i on are the words, as the server
// writes a keyword.
func (s statement) words(i int, words ...string) bool {
	if i+len(words) > len(s.tokens) {
		return false
	}
	for j, word := range words {
		if s.tokens[i+j].Raw != word {
			return false
		}
	}
	return true
}

// closing returns the index of the token that closes the parenthesis at i.
func (s statement) closing(i int) (int, error) {
	depth := 0
	for j := i; j < len(s.tokens); j++ {
		depth += nesting(s.tokens[j].Type)
		if depth == 0 {
			return j, nil
		}
	}
	return 0, fmt.Errorf("no parenthesis closes the one at byte %d", s.tokens[i].Pos)
}

func nesting(t chparser.TokenType) int {
	switch t {
	case chparser.TokLParen, chparser.TokLBracket, chparser.TokLBrace:
		return 1
	case chparser.TokRParen, chparser.TokRBracket, chparser.TokRBrace:
		return -1
	default:
		return 0
	}
}

// split returns the ranges of the tokens [from, to) that commas outside
// parentheses separate.
func (s statement) split(from, to int) [][2]int {
	var ranges [][2]int
	depth, start := 0, from
	for i := from; i < to; i++ {
		depth += nesting(s.tokens[i].Type)
		if depth == 0 && s.tokens[i].Type == chparser.TokComma {
			ranges = append(ranges, [2]int{start, i})
			start = i + 1
		}
	}
	if start < to {
		ranges = append(ranges, [2]int{start, to})
	}
	return ranges
}

// A clause is a keyword, which starts at the token at, and the tokens [from, to)
// after it, up to the next.
type clause struct {
	keyword      string
	at, from, to int
}

// clauses reads the clauses of the tokens [from, to) that start with one of
// keywords. It returns the index of the first, before which are tokens of no
// clause. A keyword starts a clause where an operand has ended: TTL is a name in
// ALIAS TTL + 1 and in a + TTL, which ClickHouse writes without quotes.
func (s statement) clauses(from, to int, keywords []string) (int, []clause) {
	first := to
	var found []clause
	depth := 0
	for i := from; i < to; i++ {
		if depth == 0 && (i == from || s.endsOperand(i-1)) {
			if keyword, n := s.keyword(i, keywords); n > 0 && (len(found) == 0 || i > found[len(found)-1].from || bareKeywords[found[len(found)-1].keyword]) {
				if len(found) == 0 {
					first = i
				} else {
					found[len(found)-1].to = i
				}
				start := i + n
				if s.is(start, chparser.TokEq) {
					start++
				}
				found = append(found, clause{keyword: keyword, at: i, from: start, to: to})
				i = start - 1
				continue
			}
		}
		depth += nesting(s.tokens[i].Type)
	}
	return first, found
}

// bareKeywords are the clauses that can state nothing after their keyword.
var bareKeywords = map[string]bool{
	"EPHEMERAL": true, "HIERARCHICAL": true, "BIDIRECTIONAL": true, "INJECTIVE": true, "IS_OBJECT_ID": true,
}

func (s statement) keyword(i int, keywords []string) (string, int) {
	for _, keyword := range keywords {
		if words := strings.Fields(keyword); s.words(i, words...) {
			return keyword, len(words)
		}
	}
	return "", 0
}

// endsOperand reports whether the expression before the token after i can have
// ended with i.
func (s statement) endsOperand(i int) bool {
	switch token := s.tokens[i]; token.Type {
	case chparser.TokRParen, chparser.TokRBracket, chparser.TokRBrace,
		chparser.TokInt, chparser.TokFloat, chparser.TokString, chparser.TokHexString, chparser.TokBinString, chparser.TokIdent, chparser.TokQuotedIdent:
		return true
	default:
		return token.IsKeyword() && !slices.Contains([]string{"AND", "OR", "NOT", "IN", "LIKE", "ILIKE", "BETWEEN", "IS", "DIV", "MOD", "WHERE", "SET", "BY"}, token.Raw)
	}
}

// keys returns the expressions of a key: those of a tuple, or the one the tokens
// [from, to) are.
func (s statement) keys(from, to int) []string {
	open := from
	if s.words(from, "tuple") {
		open++
	}
	if s.is(open, chparser.TokLParen) {
		if end, err := s.closing(open); err == nil && end == to-1 {
			if items := s.split(open+1, end); len(items) > 1 {
				keys := make([]string, len(items))
				for i, item := range items {
					keys[i] = s.slice(item[0], item[1])
				}
				return keys
			}
		}
	}
	return []string{s.slice(from, to)}
}

// name reads the name at i, qualified or not, and returns the index after it.
func (s statement) name(i int) (int, error) {
	if i >= len(s.tokens) {
		return 0, fmt.Errorf("no name after %q", s.text)
	}
	if s.is(i+1, chparser.TokDot) && i+2 < len(s.tokens) {
		return i + 3, nil
	}
	return i + 1, nil
}

// storageClauses are the clauses after an object's columns.
var storageClauses = []string{
	"ENGINE", "PARTITION BY", "PRIMARY KEY", "ORDER BY", "SAMPLE BY", "TTL", "SETTINGS",
	"SAMPLES INNER", "RECENT SAMPLES INNER", "TAGS INNER", "METRICS INNER", "INNER ENGINE",
	"WATERMARK", "ALLOWED_LATENESS",
	"SOURCE", "LAYOUT", "LIFETIME", "RANGE",
	"DEFINER", "SQL SECURITY", "COMMENT", "AS",
}

// columnClauses are the clauses after a column's type.
var columnClauses = []string{
	"DEFAULT", "MATERIALIZED", "ALIAS", "EPHEMERAL", "EXPRESSION",
	"HIERARCHICAL", "BIDIRECTIONAL", "INJECTIVE", "IS_OBJECT_ID",
	"COMMENT", "CODEC", "STATISTICS", "TTL", "SETTINGS",
}

// An objectLayout is what a statement states of its object.
type objectLayout struct {
	// kind is what the statement creates, such as MATERIALIZED VIEW.
	kind string
	// elements, clauses and partitionBy are the fields of TableMetadata.
	elements, clauses []string
	partitionBy       string
	// tableFunction is what a table was created AS.
	tableFunction string
	// sqlSecurity is what a view states, which has a field for it. Another
	// object's is in clauses.
	sqlSecurity string
	// primaryKey and sortingKeys are what the statement states of them, and empty
	// for what it leaves out.
	primaryKey, sortingKeys []string
	// columns and defaults hold a column's own clauses, by its name.
	columns  map[string][]string
	defaults map[string]string
	// indexTypes holds a data skipping index's type with its arguments, by the
	// index's name, and indexes the names in the statement's order.
	indexTypes map[string]string
	indexes    []string
	checks     []*metadatapb.CheckConstraintMetadata
}

// readLayout reads the statement of a table, a view, a materialized or window
// view, or a dictionary. A clause it does not know is an error, so that no dump
// leaves one out unnoticed.
func readLayout(text string) (*objectLayout, error) {
	s, err := newStatement(text)
	if err != nil {
		return nil, err
	}
	o := &objectLayout{
		columns:    map[string][]string{},
		defaults:   map[string]string{},
		indexTypes: map[string]string{},
	}
	for _, kind := range []string{"TABLE", "VIEW", "DICTIONARY", "MATERIALIZED VIEW", "WINDOW VIEW"} {
		if s.words(0, strings.Fields("CREATE "+kind)...) {
			o.kind = kind
		}
	}
	if o.kind == "" {
		return nil, fmt.Errorf("a statement that starts with %q", s.slice(0, min(3, len(s.tokens))))
	}
	i, err := s.name(1 + len(strings.Fields(o.kind)))
	if err != nil {
		return nil, err
	}
	if o.kind == "MATERIALIZED VIEW" || o.kind == "WINDOW VIEW" {
		if i, err = o.readTarget(s, i); err != nil {
			return nil, err
		}
	}
	if s.is(i, chparser.TokLParen) {
		end, err := s.closing(i)
		if err != nil {
			return nil, err
		}
		for _, item := range s.split(i+1, end) {
			if err := o.readElement(s, item[0], item[1]); err != nil {
				return nil, err
			}
		}
		i = end + 1
	}
	if err := o.readClauses(s, i); err != nil {
		return nil, err
	}
	return o, nil
}

// readTarget reads what a materialized view states between its name and its
// columns: when it is refreshed, and the table it writes to.
func (o *objectLayout) readTarget(s statement, i int) (int, error) {
	end := i
	for end < len(s.tokens) && s.tokens[end].Type != chparser.TokLParen && s.tokens[end].Raw != "AS" {
		end++
	}
	to := i
	for to < end && s.tokens[to].Raw != "TO" {
		to++
	}
	if to < end {
		after, err := s.name(to + 1)
		if err != nil {
			return 0, err
		}
		if after != end {
			return 0, fmt.Errorf("%q names no table", s.slice(to, end))
		}
	}
	if to > i {
		if !s.words(i, "REFRESH") {
			return 0, fmt.Errorf("unknown clause %q", s.slice(i, to))
		}
		o.clauses = append(o.clauses, s.slice(i, to))
	}
	if to < end {
		o.clauses = append(o.clauses, s.slice(to, end))
	}
	return end, nil
}

// readElement reads one item of the parentheses after an object's name.
func (o *objectLayout) readElement(s statement, from, to int) error {
	if s.is(from, chparser.TokQuotedIdent) {
		return o.readColumn(s, from, to)
	}
	if to-from < 3 {
		return fmt.Errorf("unknown table element %q", s.slice(from, to))
	}
	name := s.tokens[from+1].Val
	switch s.tokens[from].Raw {
	case "INDEX":
		// The expression is one token, a function or a tuple.
		start := from + 3
		if s.is(from+2, chparser.TokLParen) {
			end, err := s.closing(from + 2)
			if err != nil {
				return err
			}
			start = end + 1
		}
		_, clauses := s.clauses(start, to, []string{"TYPE", "GRANULARITY"})
		if len(clauses) == 0 || clauses[0].keyword != "TYPE" {
			return fmt.Errorf("index %q states no type", name)
		}
		o.indexTypes[name] = s.slice(clauses[0].from, clauses[0].to)
		o.indexes = append(o.indexes, name)
	case "CONSTRAINT":
		switch s.tokens[from+2].Raw {
		case "CHECK":
			o.checks = append(o.checks, &metadatapb.CheckConstraintMetadata{Name: name, Expression: s.slice(from+3, to)})
		case "ASSUME":
			o.elements = append(o.elements, "CONSTRAINT "+deparse.QuoteIdentifier(name)+" "+s.slice(from+2, to))
		default:
			return fmt.Errorf("unknown constraint %q", s.slice(from, to))
		}
	case "PROJECTION":
		o.elements = append(o.elements, "PROJECTION "+deparse.QuoteIdentifier(name)+" "+s.slice(from+2, to))
	default:
		return fmt.Errorf("unknown table element %q", s.slice(from, to))
	}
	return nil
}

func (o *objectLayout) readColumn(s statement, from, to int) error {
	name := s.tokens[from].Val
	// The type is at from+1, and no clause starts before it ends.
	_, found := s.clauses(from+2, to, columnClauses)
	var clauses []string
	for _, c := range found {
		switch c.keyword {
		case "DEFAULT":
			o.defaults[name] = s.slice(c.from, c.to)
		case "MATERIALIZED", "ALIAS", "COMMENT":
			// information_schema and system.columns state them.
		case "EPHEMERAL":
			// Its clause holds the default information_schema states too.
			o.defaults[name] = ""
			fallthrough
		default:
			clauses = append(clauses, s.slice(c.at, c.to))
		}
	}
	o.columns[name] = clauses
	return nil
}

// innerClauses start the storage of an object's inner tables, which has clauses
// of its own up to the first of lastClauses.
var (
	innerClauses = []string{"SAMPLES INNER", "RECENT SAMPLES INNER", "TAGS INNER", "METRICS INNER", "INNER ENGINE"}
	lastClauses  = []string{"WATERMARK", "ALLOWED_LATENESS", "DEFINER", "SQL SECURITY", "COMMENT", "AS"}
)

// readClauses reads the clauses after an object's columns, which end with a
// view's query or the table function a table was created AS.
func (o *objectLayout) readClauses(s statement, from int) error {
	first, clauses := s.clauses(from, len(s.tokens), storageClauses)
	if first != from && from < len(s.tokens) {
		return fmt.Errorf("unknown clause %q", s.slice(from, first))
	}
	for i := 0; i < len(clauses); i++ {
		c := clauses[i]
		if c.from >= c.to {
			return fmt.Errorf("%s states nothing", c.keyword)
		}
		isView := strings.HasSuffix(o.kind, "VIEW")
		switch c.keyword {
		case "PARTITION BY":
			o.partitionBy = s.slice(c.at, c.to)
			continue
		case "PRIMARY KEY":
			o.primaryKey = s.keys(c.from, c.to)
			continue
		case "ORDER BY":
			o.sortingKeys = s.keys(c.from, c.to)
			continue
		case "COMMENT":
			// system.tables.comment states it.
			continue
		case "AS":
			// Nothing follows a view's query, which system.tables.as_select
			// states, or a table function.
			if !isView {
				o.tableFunction = s.slice(c.from, len(s.tokens))
			}
			return nil
		case "ENGINE":
			end := c.from
			if s.is(c.from+1, chparser.TokLParen) {
				var err error
				if end, err = s.closing(c.from + 1); err != nil {
					return err
				}
			}
			if end+1 != c.to {
				return fmt.Errorf("unknown clause after the engine %q", s.slice(c.at, c.to))
			}
			// The server quotes a name that is a keyword too, such as Null.
			o.clauses = append(o.clauses, "ENGINE = "+s.tokens[c.from].Val+s.slice(c.from+1, c.to))
			continue
		case "SOURCE", "LAYOUT", "LIFETIME", "RANGE":
			if o.kind != "DICTIONARY" {
				return fmt.Errorf("%s on an object that is not a dictionary", c.keyword)
			}
		case "WATERMARK", "ALLOWED_LATENESS", "DEFINER", "SQL SECURITY":
			if !isView {
				return fmt.Errorf("%s on an object that is not a view", c.keyword)
			}
			if o.kind == "VIEW" && c.keyword == "SQL SECURITY" {
				o.sqlSecurity = s.slice(c.from, c.to)
				continue
			}
			if c.keyword == "WATERMARK" || c.keyword == "ALLOWED_LATENESS" {
				// The server leaves out the equals sign that a CREATE has.
				o.clauses = append(o.clauses, c.keyword+" = "+s.slice(c.from, c.to))
				continue
			}
		default:
			if slices.Contains(innerClauses, c.keyword) {
				for i+1 < len(clauses) && !slices.Contains(lastClauses, clauses[i+1].keyword) {
					i++
				}
			}
		}
		o.clauses = append(o.clauses, s.slice(c.at, clauses[i].to))
	}
	return nil
}

// setTable records on table what its statement states and no other column of the
// system tables does.
func (o *objectLayout) setTable(table *metadatapb.TableMetadata) {
	if o.kind != "TABLE" {
		table.Kind = o.kind
	}
	table.Elements, table.Clauses, table.Query = o.elements, o.clauses, o.tableFunction
	table.PartitionBy = o.partitionBy
	table.CheckConstraints = o.checks
	// system.tables leaves a key's direction out, so the statement's keys replace
	// its own. A table that states none has its keys in the arguments of an old
	// MergeTree(date, key, 8192).
	if len(o.sortingKeys) > 0 {
		table.SortingKeys = o.sortingKeys
	}
	if len(o.primaryKey) > 0 {
		table.Indexes = slices.DeleteFunc(table.Indexes, func(index *metadatapb.IndexMetadata) bool { return index.Primary })
		table.Indexes = append(table.Indexes, &metadatapb.IndexMetadata{Primary: true, Visible: true, IsConstraint: true, Expressions: o.primaryKey})
	}
	for _, column := range table.Columns {
		column.Clauses = o.columns[column.Name]
		if value, ok := o.defaults[column.Name]; ok {
			// Only an EPHEMERAL column states a default of nothing.
			if column.Default = value; value == "" {
				column.Default = "NULL"
			}
		}
	}
	// system.data_skipping_indices.type leaves the arguments out, and its order
	// is not the table's.
	for _, index := range table.Indexes {
		if kind, ok := o.indexTypes[index.Name]; ok {
			index.Type = kind
		}
	}
	at := func(index *metadatapb.IndexMetadata) int {
		if i := slices.Index(o.indexes, index.Name); i >= 0 {
			return i
		}
		return len(o.indexes)
	}
	slices.SortStableFunc(table.Indexes, func(a, b *metadatapb.IndexMetadata) int { return at(a) - at(b) })
}
