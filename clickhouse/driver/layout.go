package driver

import (
	"fmt"
	"slices"
	"strings"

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

// A clause is a keyword and the tokens [from, to) after it, up to the next.
type clause struct {
	keyword  string
	from, to int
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
				found = append(found, clause{keyword: keyword, from: start, to: to})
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

// settings reads name = value pairs, with or without parentheses around them,
// each as "name=value".
func (s statement) settings(from, to int) ([]string, error) {
	if s.is(from, chparser.TokLParen) {
		from, to = from+1, to-1
	}
	var settings []string
	for _, item := range s.split(from, to) {
		equals := item[0]
		for equals < item[1] && s.tokens[equals].Type != chparser.TokEq {
			equals++
		}
		if equals == item[0] || equals+1 >= item[1] {
			return nil, fmt.Errorf("%q is not a setting", s.slice(item[0], item[1]))
		}
		settings = append(settings, s.slice(item[0], equals)+"="+s.slice(equals+1, item[1]))
	}
	return settings, nil
}

// unwrap returns the text inside the parentheses that hold the tokens
// [from, to), or their text when none do.
func (s statement) unwrap(from, to int) string {
	if s.is(from, chparser.TokLParen) && from < to {
		if end, err := s.closing(from); err == nil && end == to-1 {
			return s.slice(from+1, end)
		}
	}
	return s.slice(from, to)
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
	table *metadatapb.ClickHouseTableMetadata
	// partitionBy, primaryKey, sortingKeys and options are what the statement
	// states of them, and empty for what it leaves out.
	partitionBy             string
	primaryKey, sortingKeys []string
	options                 []string
	// columns and defaults hold a column's own clauses, by its name.
	columns  map[string]columnLayout
	defaults map[string]string
	// indexTypes holds a data skipping index's type with its arguments, by the
	// index's name, and indexes the names in the statement's order.
	indexTypes map[string]string
	indexes    []string
	checks     []*metadatapb.CheckConstraintMetadata
	// view holds what a view states, which is table.MaterializedView for a
	// materialized or window view.
	view *metadatapb.ClickHouseMaterializedViewMetadata
}

// A columnLayout is what a statement states of a column that no system table
// does.
type columnLayout struct {
	clauses, options []string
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
		table:      &metadatapb.ClickHouseTableMetadata{},
		columns:    map[string]columnLayout{},
		defaults:   map[string]string{},
		indexTypes: map[string]string{},
	}
	var i int
	switch {
	case s.words(0, "CREATE", "TABLE"):
		i = 2
	case s.words(0, "CREATE", "VIEW"):
		i = 2
		o.view = &metadatapb.ClickHouseMaterializedViewMetadata{}
	case s.words(0, "CREATE", "DICTIONARY"):
		i = 2
		o.table.Dictionary = &metadatapb.ClickHouseDictionaryMetadata{}
	case s.words(0, "CREATE", "MATERIALIZED", "VIEW"), s.words(0, "CREATE", "WINDOW", "VIEW"):
		i = 3
		o.view = &metadatapb.ClickHouseMaterializedViewMetadata{}
		o.table.MaterializedView = o.view
	default:
		return nil, fmt.Errorf("a statement that starts with %q", s.slice(0, min(3, len(s.tokens))))
	}
	if i, err = s.name(i); err != nil {
		return nil, err
	}
	if view := o.table.MaterializedView; view != nil {
		if i, err = s.readTarget(i, view); err != nil {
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
func (s statement) readTarget(i int, view *metadatapb.ClickHouseMaterializedViewMetadata) (int, error) {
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
		view.Target = s.slice(to+1, end)
	}
	if to > i {
		if !s.words(i, "REFRESH") {
			return 0, fmt.Errorf("unknown clause %q", s.slice(i, to))
		}
		view.Refresh = s.slice(i+1, to)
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
		constraint := &metadatapb.CheckConstraintMetadata{Name: name, Expression: s.slice(from+3, to)}
		switch s.tokens[from+2].Raw {
		case "CHECK":
			o.checks = append(o.checks, constraint)
		case "ASSUME":
			o.table.Assumptions = append(o.table.Assumptions, constraint)
		default:
			return fmt.Errorf("unknown constraint %q", s.slice(from, to))
		}
	case "PROJECTION":
		o.table.Projections = append(o.table.Projections, &metadatapb.ClickHouseProjectionMetadata{Name: name, Definition: s.slice(from+2, to)})
	default:
		return fmt.Errorf("unknown table element %q", s.slice(from, to))
	}
	return nil
}

func (o *objectLayout) readColumn(s statement, from, to int) error {
	name := s.tokens[from].Val
	// The type is at from+1, and no clause starts before it ends.
	_, clauses := s.clauses(from+2, to, columnClauses)
	column := columnLayout{}
	for _, c := range clauses {
		switch c.keyword {
		case "DEFAULT":
			o.defaults[name] = s.slice(c.from, c.to)
		case "MATERIALIZED", "ALIAS", "COMMENT":
			// information_schema and system.columns state them.
		case "EPHEMERAL":
			// Its clause holds the default information_schema states too.
			o.defaults[name] = ""
			column.clauses = append(column.clauses, strings.TrimSpace(c.keyword+" "+s.slice(c.from, c.to)))
		case "CODEC", "STATISTICS":
			column.clauses = append(column.clauses, c.keyword+s.slice(c.from, c.to))
		case "SETTINGS":
			settings, err := s.settings(c.from, c.to)
			if err != nil {
				return err
			}
			column.options = settings
		default:
			column.clauses = append(column.clauses, strings.TrimSpace(c.keyword+" "+s.slice(c.from, c.to)))
		}
	}
	o.columns[name] = column
	return nil
}

// readClauses reads the clauses after an object's columns, which end with a
// view's query or the table function a table was created AS.
func (o *objectLayout) readClauses(s statement, from int) error {
	first, clauses := s.clauses(from, len(s.tokens), storageClauses)
	if first != from && from < len(s.tokens) {
		return fmt.Errorf("unknown clause %q", s.slice(from, first))
	}
	t := o.table
	for i, c := range clauses {
		text := s.slice(c.from, c.to)
		if text == "" {
			return fmt.Errorf("%s states nothing", c.keyword)
		}
		switch c.keyword {
		case "ENGINE":
			arguments := ""
			if s.is(c.from+1, chparser.TokLParen) {
				arguments = s.unwrap(c.from+1, c.to)
			} else if c.to != c.from+1 {
				return fmt.Errorf("unknown clause after the engine %q", text)
			}
			t.EngineArguments = arguments
			if t.MaterializedView != nil {
				t.MaterializedView.Engine = s.tokens[c.from].Val
			}
		case "PARTITION BY":
			o.partitionBy = text
		case "PRIMARY KEY":
			o.primaryKey = s.keys(c.from, c.to)
		case "ORDER BY":
			o.sortingKeys = s.keys(c.from, c.to)
		case "SAMPLE BY":
			t.SampleBy = text
		case "TTL":
			t.Ttl = text
		case "SETTINGS":
			settings, err := s.settings(c.from, c.to)
			if err != nil {
				return err
			}
			o.options = settings
		case "SAMPLES INNER", "RECENT SAMPLES INNER", "TAGS INNER", "METRICS INNER", "INNER ENGINE":
			// The inner tables have clauses of their own, up to what the
			// object states of itself after them.
			end := len(clauses)
			for j := i; j < len(clauses); j++ {
				if slices.Contains([]string{"WATERMARK", "ALLOWED_LATENESS", "DEFINER", "SQL SECURITY", "COMMENT", "AS"}, clauses[j].keyword) {
					end = j
					break
				}
			}
			t.InnerStorage = s.slice(c.from-innerKeyword(s, c), clauses[end-1].to)
			return o.readClausesAfter(s, clauses[end:])
		case "SOURCE", "LAYOUT", "LIFETIME", "RANGE":
			if t.Dictionary == nil {
				return fmt.Errorf("%s on an object that is not a dictionary", c.keyword)
			}
			switch inner := s.unwrap(c.from, c.to); c.keyword {
			case "SOURCE":
				t.Dictionary.Source = inner
			case "LAYOUT":
				t.Dictionary.Layout = inner
			case "LIFETIME":
				t.Dictionary.Lifetime = inner
			default:
				t.Dictionary.Range = inner
			}
		default:
			return o.readClausesAfter(s, clauses[i:])
		}
	}
	return nil
}

// innerKeyword counts the tokens of an inner table clause's keyword, and of the
// equals sign after it.
func innerKeyword(s statement, c clause) int {
	n := len(strings.Fields(c.keyword))
	if s.tokens[c.from-1].Type == chparser.TokEq {
		n++
	}
	return n
}

// readClausesAfter reads the clauses after an object's storage.
func (o *objectLayout) readClausesAfter(s statement, clauses []clause) error {
	for _, c := range clauses {
		text := s.slice(c.from, c.to)
		switch c.keyword {
		case "COMMENT":
			// system.tables.comment states it.
			continue
		case "AS":
			// Nothing follows a view's query, which system.tables.as_select
			// states, or a table function.
			if o.view == nil {
				o.table.TableFunction = s.slice(c.from, len(s.tokens))
			}
			return nil
		default:
		}
		if o.view == nil {
			return fmt.Errorf("unknown clause %s %s", c.keyword, text)
		}
		switch c.keyword {
		case "WATERMARK":
			o.view.Watermark = text
		case "ALLOWED_LATENESS":
			o.view.AllowedLateness = text
		case "DEFINER":
			o.view.Definer = text
		case "SQL SECURITY":
			o.view.SqlSecurity = text
		default:
			return fmt.Errorf("unknown clause %s %s", c.keyword, text)
		}
	}
	return nil
}

// setTable records on table what its statement states and no other column of the
// system tables does.
func (o *objectLayout) setTable(table *metadatapb.TableMetadata) {
	table.Clickhouse = o.table
	table.CheckConstraints = o.checks
	table.Options = o.options
	if o.partitionBy != "" {
		table.Layout = &metadatapb.TableLayoutMetadata{PartitionBy: o.partitionBy}
	}
	// system.tables leaves a key's direction out, so the statement's keys replace
	// its own. A table that states none has its keys in the arguments of an old
	// MergeTree(date, key, 8192).
	if len(o.sortingKeys) > 0 {
		table.SortingKeys = o.sortingKeys
	}
	if len(o.primaryKey) > 0 {
		table.Indexes = slices.DeleteFunc(table.Indexes, func(index *metadatapb.IndexMetadata) bool { return index.Primary })
		table.Indexes = append(table.Indexes, &metadatapb.IndexMetadata{Primary: true, IsConstraint: true, Expressions: o.primaryKey})
	}
	for _, column := range table.Columns {
		stated := o.columns[column.Name]
		column.Clauses, column.Options = stated.clauses, stated.options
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
