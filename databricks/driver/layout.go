package driver

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"

	"github.com/bytebase/omni/databricks/deparse"
	"github.com/bytebase/omni/databricks/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// objectLayout is what SHOW CREATE TABLE states of a table, a materialized view
// or a streaming table.
type objectLayout struct {
	table   *metadatapb.DatabricksTableMetadata
	columns []*metadatapb.ColumnMetadata
	// refresh is when a materialized view is refreshed, and query what it reads.
	refresh, query string
}

// layoutReader reads the text of one SHOW CREATE TABLE. The server writes it from
// its catalog, in one spelling, so this is not a parser of what a user may write:
// what it does not expect is an error, so that no dump leaves a clause out
// unnoticed.
type layoutReader struct {
	text   string
	tokens []parser.Token
	pos    int
}

// readLayout reads the statement of a table, a materialized view or a streaming
// table.
func readLayout(text string) (*objectLayout, error) {
	tokens, err := parser.Tokenize(text)
	if err != nil {
		return nil, err
	}
	r := &layoutReader{text: text, tokens: tokens}
	o := &objectLayout{table: &metadatapb.DatabricksTableMetadata{}}
	switch {
	case r.match("CREATE", "TABLE"), r.match("CREATE", "MATERIALIZED", "VIEW"):
	case r.match("CREATE", "STREAMING", "TABLE"):
		o.table.StreamingTable = true
	default:
		return nil, r.unexpected("a statement")
	}
	if _, err := r.path(); err != nil {
		return nil, err
	}
	if r.at("(") {
		if err := r.list(func() error { return r.element(o) }); err != nil {
			return nil, err
		}
	}
	seen := map[string]bool{}
	for !r.atEnd() {
		clause := strings.ToUpper(r.word(0))
		if seen[clause] {
			return nil, r.unexpected("a second clause")
		}
		seen[clause] = true
		if err := r.clause(o); err != nil {
			return nil, err
		}
	}
	return o, nil
}

// clause reads one clause after the columns.
func (r *layoutReader) clause(o *objectLayout) error {
	var err error
	start := r.pos
	switch {
	case r.match("USING"):
		var format string
		format, err = r.name()
		o.table.Format = strings.ToUpper(format)
	case r.match("OPTIONS"):
		o.table.ReaderOptions, err = r.pairs()
	case r.match("PARTITIONED", "BY"):
		err = r.list(func() error {
			name, err := r.name()
			o.table.PartitionColumns = append(o.table.PartitionColumns, name)
			return err
		})
	case r.match("CLUSTER", "BY", "AUTO"):
		o.table.ClusterByAuto = true
	case r.match("CLUSTER", "BY"):
		err = r.list(func() error {
			path, err := r.path()
			o.table.ClusterColumns = append(o.table.ClusterColumns, deparse.QualifiedName(path...))
			return err
		})
	case r.match("COMMENT"):
		// The listing states it too.
		_, err = r.stringValue()
	case r.match("LOCATION"):
		o.table.Location, err = r.stringValue()
	case r.match("DEFAULT", "COLLATION"):
		o.table.Collation, err = r.name()
	case r.match("WITH", "ROW", "FILTER"):
		o.table.RowFilter, err = r.policy("ON")
	case r.match("TBLPROPERTIES"):
		o.table.Properties, err = r.pairs()
	case r.at("SCHEDULE"), r.at("TRIGGER"):
		if err = r.schedule(); err == nil {
			o.refresh = r.slice(start, r.pos)
		}
	case r.match("AS"):
		// The rest, comments and all.
		o.query = strings.TrimSpace(r.text[r.tokens[start].End:])
		r.pos = len(r.tokens) - 1
	default:
		return r.unexpected("a clause")
	}
	return err
}

// schedule reads SCHEDULE EVERY n unit, SCHEDULE CRON 'cron' AT TIME ZONE 'zone',
// or TRIGGER ON UPDATE [AT MOST EVERY INTERVAL n unit].
func (r *layoutReader) schedule() error {
	number := func() error {
		if _, err := strconv.Atoi(strings.Trim(r.word(0), "'")); err != nil {
			return r.unexpected("a number")
		}
		r.pos++
		return nil
	}
	switch {
	case r.match("SCHEDULE", "EVERY"):
	case r.match("SCHEDULE", "CRON"):
		if _, err := r.stringValue(); err != nil || !r.match("AT", "TIME", "ZONE") {
			return err
		}
		_, err := r.stringValue()
		return err
	case r.match("TRIGGER", "ON", "UPDATE"):
		if !r.match("AT", "MOST", "EVERY", "INTERVAL") {
			return nil
		}
	default:
		return r.unexpected("a schedule")
	}
	if err := number(); err != nil {
		return err
	}
	_, err := r.name()
	return err
}

// element reads a column or a constraint.
func (r *layoutReader) element(o *objectLayout) error {
	constraint := &metadatapb.DatabricksConstraintMetadata{}
	// A column can be named constraint too.
	if r.at("CONSTRAINT") && r.atConstraint(2) {
		r.pos++
		var err error
		if constraint.Name, err = r.name(); err != nil {
			return err
		}
	}
	if !r.atConstraint(0) {
		return r.column(o)
	}
	start := r.pos
	r.skip("()")
	constraint.Definition = r.slice(start, r.pos)
	o.table.Constraints = append(o.table.Constraints, constraint)
	return nil
}

func (r *layoutReader) atConstraint(ahead int) bool {
	first, second := strings.ToUpper(r.word(ahead)), strings.ToUpper(r.word(ahead+1))
	switch first {
	case "PRIMARY", "FOREIGN":
		return second == "KEY" && r.word(ahead+2) == "("
	case "EXPECT", "UNIQUE":
		return second == "("
	default:
		return false
	}
}

// column reads a column, for the types a listing states in a form this package
// does not know.
func (r *layoutReader) column(o *objectLayout) error {
	name, err := r.name()
	if err != nil {
		return err
	}
	start := r.pos
	r.skip("<>()", "NOT", "DEFAULT", "GENERATED", "COMMENT", "MASK")
	if r.pos == start {
		return r.unexpected("a type")
	}
	column := &metadatapb.ColumnMetadata{
		Name: name, Nullable: true,
		Databricks: &metadatapb.DatabricksColumnMetadata{Type: r.slice(start, r.pos)},
	}
	for !r.at(",") && !r.at(")") {
		switch {
		case r.match("NOT", "NULL"):
			column.Nullable = false
		case r.match("DEFAULT"):
			start := r.pos
			r.skip("()", "COMMENT", "MASK")
			column.Default = r.slice(start, r.pos)
		case r.at("GENERATED"):
			err = r.generation(column)
		case r.match("COMMENT"):
			column.Comment, err = r.stringValue()
		case r.match("MASK"):
			column.Databricks.Mask, err = r.policy("USING", "COLUMNS")
		default:
			return r.unexpected("a column's clause")
		}
		if err != nil {
			return err
		}
	}
	o.columns = append(o.columns, column)
	return nil
}

// generation reads GENERATED ALWAYS AS ( expression ) or GENERATED ALWAYS | BY
// DEFAULT AS IDENTITY (START WITH n INCREMENT BY n).
func (r *layoutReader) generation(column *metadatapb.ColumnMetadata) error {
	byDefault := r.match("GENERATED", "BY", "DEFAULT", "AS")
	if !byDefault && !r.match("GENERATED", "ALWAYS", "AS") {
		return r.unexpected("a generated column")
	}
	if r.match("IDENTITY", "(") {
		number := func(words ...string) (int64, error) {
			if !r.match(words...) {
				return 0, r.unexpected("an identity")
			}
			start := r.pos
			r.match("-")
			r.pos++
			return strconv.ParseInt(strings.ReplaceAll(r.slice(start, r.pos), " ", ""), 10, 64)
		}
		start, err := number("START", "WITH")
		if err != nil {
			return err
		}
		step, err := number("INCREMENT", "BY")
		if err != nil {
			return err
		}
		stateIdentity(column, byDefault, start, step)
		if !r.match(")") {
			return r.unexpected("an identity")
		}
		return nil
	}
	if byDefault || !r.match("(") {
		return r.unexpected("a generated column")
	}
	start := r.pos
	for !r.at(")") && !r.atEnd() {
		r.skip("()")
		r.match(",")
	}
	column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_STORED, Expression: r.slice(start, r.pos)}
	if !r.match(")") {
		return r.unexpected("a generated column")
	}
	return nil
}

// policy reads a function and, after words, the list of what it reads.
func (r *layoutReader) policy(words ...string) (*metadatapb.DatabricksPolicyMetadata, error) {
	function, err := r.path()
	if err != nil {
		return nil, err
	}
	policy := &metadatapb.DatabricksPolicyMetadata{Function: strings.Join(function, ".")}
	if !r.match(words...) {
		return policy, nil
	}
	return policy, r.list(func() error {
		start := r.pos
		r.skip("()")
		argument := r.slice(start, r.pos)
		if r.tokens[start].Kind == parser.TokBackquoted {
			argument = r.nameAt(start)
		}
		// arguments quotes it if it is a column.
		policy.Arguments = append(policy.Arguments, argument)
		return nil
	})
}

// list reads a parenthesized list, each item with read, which leaves the comma.
func (r *layoutReader) list(read func() error) error {
	if !r.match("(") {
		return r.unexpected("a list")
	}
	for {
		if err := read(); err != nil {
			return err
		}
		if r.match(")") {
			return nil
		}
		if !r.match(",") {
			return r.unexpected("a list's item")
		}
	}
}

// pairs reads a list of 'name' = 'value'.
func (r *layoutReader) pairs() (map[string]string, error) {
	pairs := map[string]string{}
	return pairs, r.list(func() error {
		var name string
		var err error
		if r.atString() {
			name, err = r.stringValue()
		} else {
			var path []string
			path, err = r.path()
			name = strings.Join(path, ".")
		}
		if err != nil {
			return err
		}
		r.match("=")
		pairs[name], err = r.stringValue()
		return err
	})
}

// path reads a name and its qualifiers.
func (r *layoutReader) path() ([]string, error) {
	var path []string
	for {
		name, err := r.name()
		if err != nil {
			return nil, err
		}
		path = append(path, name)
		if !r.match(".") {
			return path, nil
		}
	}
}

func (r *layoutReader) name() (string, error) {
	// The server quotes no name that is a keyword.
	if first, _ := utf8.DecodeRuneInString(r.word(0)); first != '`' && first != '_' && !unicode.IsLetter(first) || r.atString() {
		return "", r.unexpected("a name")
	}
	r.pos++
	return r.nameAt(r.pos - 1), nil
}

func (r *layoutReader) nameAt(i int) string {
	name := r.text[r.tokens[i].Start:r.tokens[i].End]
	if r.tokens[i].Kind == parser.TokBackquoted {
		return strings.ReplaceAll(name[1:len(name)-1], "``", "`")
	}
	return name
}

func (r *layoutReader) atString() bool {
	kind := r.tokens[r.pos].Kind
	return kind == parser.TokString || kind == parser.TokDoubleQuoted
}

func (r *layoutReader) stringValue() (string, error) {
	if !r.atString() {
		return "", r.unexpected("a string")
	}
	r.pos++
	return parser.StringValue(r.slice(r.pos-1, r.pos)), nil
}

// skip moves to the first of words, or of the comma and parenthesis that end a
// list's item, that none of brackets is open before.
func (r *layoutReader) skip(brackets string, words ...string) {
	for depth := 0; !r.atEnd(); r.pos++ {
		text := r.word(0)
		if depth == 0 && (text == "," || text == ")" || slices.ContainsFunc(words, r.at)) {
			return
		}
		if strings.Trim(text, brackets) != "" {
			continue
		}
		// One token can close two types.
		for _, bracket := range text {
			if bracket == '<' || bracket == '(' {
				depth++
			} else {
				depth--
			}
		}
	}
}

func (r *layoutReader) atEnd() bool { return r.tokens[r.pos].Kind == parser.TokEOF }

// word returns the text of the token ahead of the next, or none past the end.
func (r *layoutReader) word(ahead int) string {
	if r.pos+ahead >= len(r.tokens) {
		return ""
	}
	return r.text[r.tokens[r.pos+ahead].Start:r.tokens[r.pos+ahead].End]
}

func (r *layoutReader) at(word string) bool { return strings.EqualFold(r.word(0), word) }

// match moves past words if they come next.
func (r *layoutReader) match(words ...string) bool {
	for i, word := range words {
		if !strings.EqualFold(r.word(i), word) {
			return false
		}
	}
	r.pos += len(words)
	return true
}

// slice returns the text of the tokens [from, to).
func (r *layoutReader) slice(from, to int) string {
	if to = min(to, len(r.tokens)-1); from >= to {
		return ""
	}
	return r.text[r.tokens[from].Start:r.tokens[to-1].End]
}

func (r *layoutReader) unexpected(wanted string) error {
	return fmt.Errorf("%q at byte %d is not %s this package reads", r.word(0), r.tokens[r.pos].Start, wanted)
}

// refreshPolicies are the clauses of the policies a listing names. SHOW CREATE
// TABLE leaves the clause out.
var refreshPolicies = map[string]string{"": "", "Auto": "AUTO", "Full": "FULL", "Incremental": "INCREMENTAL", "IncrementalStrict": "INCREMENTAL STRICT"}

// complete holds what a statement states of an object against its listing, which
// states some of it better: a column by its own name and type, and what SHOW
// CREATE TABLE leaves out. It adds to columns, the listing's, what a statement
// needs of them.
func (o *objectLayout) complete(info *catalogapi.TableInfo, columns []*metadatapb.ColumnMetadata) error {
	if len(o.columns) != len(columns) {
		return fmt.Errorf("it states %d columns of %d", len(o.columns), len(columns))
	}
	for i, column := range columns {
		stated := o.columns[i]
		if !strings.EqualFold(stated.Name, column.Name) {
			return fmt.Errorf("it states column %q as %q", column.Name, stated.Name)
		}
		if column.Databricks.GetType() != "" {
			continue
		}
		stated.Position, stated.Type = column.Position, column.Type
		if mask := stated.Databricks.Mask; mask != nil {
			mask.Arguments = arguments(mask.Arguments, info.Columns)
		}
		columns[i] = stated
	}
	if filter := rowFilter(info); filter != nil {
		o.table.RowFilter = filter
	} else if o.table.RowFilter != nil {
		o.table.RowFilter.Arguments = arguments(o.table.RowFilter.Arguments, info.Columns)
	}
	o.table.Collation = cmp.Or(o.table.Collation, info.Properties["collation"])
	o.table.Properties = keepPairs(o.table.Properties, func(name string) (string, bool) { return name, !isServiceProperty(name) })
	policy := info.Properties["spark.internal.materialized_view.refresh_policy"]
	var known bool
	if o.table.RefreshPolicy, known = refreshPolicies[policy]; !known {
		return fmt.Errorf("unknown refresh policy %q", policy)
	}
	switch {
	case isMaterialized(info):
		if cmp.Or(info.ViewDefinition, o.query) == "" {
			// As of a streaming table filled by FLOW.
			return errors.New("it states no query")
		}
	case o.query != "" || o.refresh != "" || o.table.StreamingTable:
		return errors.New("it is not the statement of a table")
	case o.table.Format == "":
		return errors.New("it states no format")
	case isExternal(info) && o.table.Location == "":
		return errors.New("it states no location")
	default:
	}
	return nil
}
