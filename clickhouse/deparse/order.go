package deparse

import (
	"container/heap"
	"strings"

	chparser "github.com/bytebase/omni/clickhouse/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// An object is one object a database definition writes: a table, or a view.
type object struct {
	database string
	table    *metadatapb.TableMetadata
	view     *metadatapb.ViewMetadata
}

func (o object) name() string {
	if o.view != nil {
		return o.view.Name
	}
	return o.table.Name
}

func (o object) definition() (string, error) {
	if o.view != nil {
		return viewDefinition(o.database, o.view)
	}
	return tableDefinition(o.database, o.table)
}

// statement is the object's CREATE, or nothing for one the metadata does not
// define, which has nothing to order.
func (o object) statement() string {
	text, err := o.definition()
	if err != nil {
		return ""
	}
	return text
}

// rank orders the objects that wait for nothing: tables, dictionaries, views,
// and then the objects ClickHouse creates by resolving what they read, a
// materialized view and a table on the Dictionary engine.
func (o object) rank() int {
	switch {
	case o.view != nil:
		return 2
	case isDictionary(o.table):
		return 1
	case isMaterializedView(o.table) || o.table.Engine == "Dictionary":
		return 3
	default:
		return 0
	}
}

// orderObjects returns the objects of a database in an order that replays: each
// follows every object its statement reads (reads), and those free to go are
// written by rank and then in the snapshot's order. ClickHouse resolves what a
// materialized view, a table on the Dictionary engine and a column's default
// read when it creates them; a view or a dictionary it creates without looking,
// but either is read through by one it does resolve. Objects that read each
// other in a cycle, as views can, are written by rank where nothing else is
// left.
func orderObjects(database *metadatapb.DatabaseSchemaMetadata) []object {
	var byRank [4][]object
	add := func(o object) { byRank[o.rank()] = append(byRank[o.rank()], o) }
	for _, schema := range database.Schemas {
		for _, view := range schema.GetViews() {
			if view != nil {
				add(object{database: database.Name, view: view})
			}
		}
		for _, table := range schema.GetTables() {
			if table != nil && !table.SkipDump {
				add(object{database: database.Name, table: table})
			}
		}
	}
	var objects []object
	for _, ranked := range byRank {
		objects = append(objects, ranked...)
	}

	index := make(map[string]int, len(objects))
	for i, o := range objects {
		if _, ok := index[o.name()]; !ok {
			index[o.name()] = i
		}
	}
	waitsFor := make([]int, len(objects))
	readBy := make([][]int, len(objects))
	for i, o := range objects {
		seen := map[int]bool{i: true}
		for _, name := range reads(o.statement(), database.Name) {
			if read, ok := index[name]; ok && !seen[read] {
				seen[read] = true
				waitsFor[i]++
				readBy[read] = append(readBy[read], i)
			}
		}
	}

	free := &intHeap{}
	for i := range objects {
		if waitsFor[i] == 0 {
			heap.Push(free, i)
		}
	}
	written := make([]bool, len(objects))
	ordered := make([]object, 0, len(objects))
	for next := 0; len(ordered) < len(objects); {
		var i int
		if free.Len() > 0 {
			i = heap.Pop(free).(int)
		} else {
			for written[next] {
				next++
			}
			i = next
		}
		if written[i] {
			continue
		}
		written[i] = true
		ordered = append(ordered, objects[i])
		for _, reader := range readBy[i] {
			if waitsFor[reader]--; waitsFor[reader] == 0 {
				heap.Push(free, reader)
			}
		}
	}
	return ordered
}

type intHeap []int

func (h intHeap) Len() int           { return len(h) }
func (h intHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h intHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *intHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *intHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// reads returns the names of the objects of database a statement reads, in the
// places ClickHouse writes one:
//
//   - a relation after FROM, JOIN or a comma between them, a materialized
//     view's target after TO, and a relation after IN;
//   - the dictionary a dict* function, the dictionary table function or the
//     Dictionary engine takes, and the table joinGet takes, which are string
//     literals or identifiers;
//   - the table or the query a dictionary's ClickHouse source reads.
//
// It reads tokens, so a statement omni's parser does not know is ordered too. A
// name can be one the statement does not read, such as a common table
// expression's; that orders an object after another it could precede.
func reads(statement, database string) []string {
	r := &readScanner{database: database}
	lexer := chparser.NewLexer(statement)
	for {
		token := lexer.NextToken()
		if token.Type == chparser.TokEOF {
			break
		}
		r.tokens = append(r.tokens, token)
	}
	r.scan()
	return r.names
}

type readScanner struct {
	database string
	tokens   []chparser.Token
	names    []string
}

func (r *readScanner) scan() {
	for i, token := range r.tokens {
		switch token.Type {
		case chparser.KwFrom, chparser.KwJoin:
			r.relations(i + 1)
		case chparser.KwTo:
			r.relation(i + 1)
		case chparser.KwIn:
			// ClickHouse states IN t as IN (t).
			at := i + 1
			if r.is(at, chparser.TokLParen) {
				at++
			}
			r.relation(at)
		case chparser.KwSource:
			r.dictionarySource(i + 1)
		default:
			if !r.is(i+1, chparser.TokLParen) || token.Type == chparser.TokString {
				continue
			}
			if name := strings.ToLower(token.Val); strings.HasPrefix(name, "dict") || strings.HasPrefix(name, "joinget") {
				if r.is(i+2, chparser.TokString) {
					r.literal(r.tokens[i+2].Val)
				} else {
					r.relation(i + 2)
				}
			}
		}
	}
}

func (r *readScanner) is(i int, t chparser.TokenType) bool {
	return i < len(r.tokens) && r.tokens[i].Type == t
}

// isName reports whether the token at i can name an object: an identifier,
// quoted or not, or a keyword, which ClickHouse reserves few of.
func (r *readScanner) isName(i int) bool {
	return i < len(r.tokens) && (r.tokens[i].Type == chparser.TokIdent || r.tokens[i].Type == chparser.TokQuotedIdent || r.tokens[i].IsKeyword())
}

// relation reads the name at i, qualified or not, and returns the index after
// it. A name in another database is not a read.
func (r *readScanner) relation(i int) int {
	if !r.isName(i) {
		return i
	}
	if !r.is(i+1, chparser.TokDot) || !r.isName(i+2) {
		r.names = append(r.names, r.tokens[i].Val)
		return i + 1
	}
	if r.database == "" || r.tokens[i].Val == r.database {
		r.names = append(r.names, r.tokens[i+2].Val)
	}
	return i + 3
}

// relations reads the relation at i and those after commas in the same clause.
// What is in parentheses, a subquery's own FROM included, scan reaches by
// itself.
func (r *readScanner) relations(i int) {
	i = r.relation(i)
	for depth := 0; i < len(r.tokens); i++ {
		switch r.tokens[i].Type {
		case chparser.TokLParen:
			depth++
		case chparser.TokRParen:
			if depth--; depth < 0 {
				return
			}
		case chparser.TokSemicolon,
			chparser.KwFrom, chparser.KwJoin, chparser.KwPrewhere, chparser.KwWhere, chparser.KwGroup, chparser.KwHaving,
			chparser.KwWindow, chparser.KwQualify, chparser.KwOrder, chparser.KwLimit, chparser.KwOffset, chparser.KwSettings,
			chparser.KwUnion, chparser.KwExcept, chparser.KwIntersect:
			if depth == 0 {
				return
			}
		case chparser.TokComma:
			if depth == 0 {
				i = r.relation(i+1) - 1
			}
		}
	}
}

// literal reads a name a string literal holds, which may be qualified with the
// database and may hold a dot of its own.
func (r *readScanner) literal(value string) {
	r.names = append(r.names, value)
	if name, ok := strings.CutPrefix(value, r.database+"."); ok && r.database != "" {
		r.names = append(r.names, name)
	}
}

// dictionarySource reads the SOURCE clause whose parenthesis is at i. Only
// ClickHouse's own source on this server and in this database names objects
// here: another source's table or query is written for the database it reads.
func (r *readScanner) dictionarySource(i int) {
	if !r.is(i, chparser.TokLParen) || !r.isName(i+1) || !strings.EqualFold(r.tokens[i+1].Val, "clickhouse") {
		return
	}
	settings := map[string]string{}
	depth := 0
	for ; i < len(r.tokens); i++ {
		switch r.tokens[i].Type {
		case chparser.TokLParen:
			depth++
		case chparser.TokRParen:
			depth--
		case chparser.TokString:
			settings[strings.ToUpper(r.tokens[i-1].Val)] = r.tokens[i].Val
		}
		if depth == 0 {
			break
		}
	}
	switch settings["HOST"] {
	case "", "localhost", "127.0.0.1", "::1":
	default:
		return
	}
	if db := settings["DB"]; db != "" && r.database != "" && db != r.database {
		return
	}
	if table := settings["TABLE"]; table != "" {
		r.literal(table)
	}
	if query := settings["QUERY"]; query != "" {
		r.names = append(r.names, reads(query, r.database)...)
	}
}
