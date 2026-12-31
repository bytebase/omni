package parser

import (
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

// What Databricks adds to a relation of the FROM clause: streams, table
// versions, WATERMARK, MATCH_RECOGNIZE, BIN BY and NEAREST BY joins. Each
// function names its page of
// https://docs.databricks.com/aws/en/sql/language-manual/.

// atQualifyClause reports whether the word at offset starts a QUALIFY clause
// (sql-ref-syntax-qry-select-qualify). QUALIFY is no reserved word, so before
// the end of a relation or another clause it is a name.
func (p *Parser) atQualifyClause(offset int) bool {
	if tok := p.peek(offset); tok.Kind != tokIdent || !isWord(tok, "QUALIFY") {
		return false
	}
	switch p.peek(offset + 1).Kind {
	case tokDot, tokLBracket, tokRBracket, kwJOIN, kwON, kwUSING, kwAS:
		return false
	case kwINNER, kwCROSS, kwLEFT, kwRIGHT, kwFULL, kwSEMI, kwANTI, kwNATURAL:
		return p.peek(offset+2).Kind == tokLParen // the function of that name
	}
	return !p.isClauseStartAt(offset + 1)
}

// atRelationClause reports whether a clause of this file starts here, where a
// name would be the relation's alias.
func (p *Parser) atRelationClause() bool {
	return p.atMatchRecognize() || p.atWords("BIN", "BY") || p.atWords("GAP", "FILL") || p.atNearest() || p.atWatermark()
}

// parseRelationAlias parses the alias of a relation, before which a WATERMARK
// clause may come.
func (p *Parser) parseRelationAlias() (*ast.TableAlias, error) {
	if p.atWatermark() {
		if err := p.parseWatermark(); err != nil {
			return nil, err
		}
	}
	return p.parseTableAlias()
}

// atWatermark reports whether WATERMARK starts the clause, which has DELAY OF
// before the relation ends, rather than names the relation.
func (p *Parser) atWatermark() bool {
	if !p.atWords("WATERMARK") {
		return false
	}
	for off := 1; ; off++ {
		tok := p.peek(off)
		switch tok.Kind {
		case tokEOF, tokSemicolon, tokRParen, tokComma, kwJOIN, kwWHERE, kwSELECT:
			return false
		case tokLParen, tokLBracket:
			if off = p.matchingCloseOffset(off); off < 0 {
				return false
			}
		default:
			if off > 1 && isWord(tok, "DELAY") && isWord(p.peek(off+1), "OF") {
				return true
			}
		}
	}
}

// parseWatermark parses WATERMARK expr [AS name] DELAY OF interval
// (sql-ref-syntax-qry-select-watermark).
func (p *Parser) parseWatermark() error {
	if err := p.expectWords("WATERMARK"); err != nil {
		return err
	}
	if _, err := p.parseExpression(); err != nil {
		return err
	}
	if p.match(kwAS) {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
	}
	if err := p.expectWords("DELAY", "OF"); err != nil {
		return err
	}
	if p.cur().Kind != kwINTERVAL {
		return p.errorf("expected an INTERVAL after DELAY OF, got %q", p.cur().Text)
	}
	start := p.pos
	if err := p.parseInterval(); err != nil {
		return err
	}
	// A delay is not negative; INTERVAL 1 DAY -2 HOURS is not.
	values, negative := 0, false
	for i, tok := range p.toks[start:p.pos] {
		switch {
		case tok.Kind == tokMinus:
			negative = true
		case tok.Kind == tokInt, tok.Kind == tokString, tok.Kind == tokDoubleQuoted:
			values++
			negative = negative || i == 1 && strings.HasPrefix(strings.TrimSpace(unquoteStringLit(tok.Text)), "-")
		}
	}
	if values == 1 && negative {
		return p.errorf("the delay of a watermark must not be negative")
	}
	return nil
}

// parseTableSuffix parses what may follow a table's name: its version, its
// options, a sample, a watermark and an alias (sql-ref-names-table-name,
// delta-history).
func (p *Parser) parseTableSuffix(table *ast.Table) error {
	changes := p.atWords("CHANGES", "FROM")
	if changes {
		if err := p.parseChanges(); err != nil {
			return err
		}
	} else if !p.matchTableVersion() && p.isTemporalClauseStart() {
		if err := p.parseTemporalClause(); err != nil {
			return err
		}
	}
	if p.atWords("WITH", "(") {
		if err := p.parseTableOptions(); err != nil {
			return err
		}
	}
	var err error
	if changes {
		table.Alias, err = p.parseTableAlias()
	} else {
		table.Alias, err = p.parseSampleAndAlias()
	}
	table.Loc.End = p.prevEnd()
	return err
}

// parseChanges parses CHANGES FROM VERSION v [INCLUSIVE | EXCLUSIVE] [TO VERSION
// v [INCLUSIVE | EXCLUSIVE]], or the same with TIMESTAMP and expressions, as
// Spark's changesClause does.
func (p *Parser) parseChanges() error {
	p.matchWords("CHANGES", "FROM")
	byTime := p.cur().Kind == kwSYSTEM_TIME || p.cur().Kind == kwTIMESTAMP
	bound := func() error {
		var err error
		switch {
		case byTime && p.match(kwSYSTEM_TIME, kwTIMESTAMP):
			err = p.parseVersionTime()
		case !byTime && p.match(kwSYSTEM_VERSION, kwVERSION):
			err = p.parseVersion()
		default:
			err = p.errorf("expected VERSION or TIMESTAMP, got %q", p.cur().Text)
		}
		p.matchAnyWord("INCLUSIVE", "EXCLUSIVE")
		return err
	}
	if err := bound(); err != nil || !p.match(kwTO) {
		return err
	}
	return bound()
}

// matchSourceName consumes the IDENTIFIED BY name that may follow a stream,
// which starts at the token first or at the STREAM before it.
func (p *Parser) matchSourceName(first int) error {
	if !isWord(p.toks[first], "STREAM") && (first == 0 || !isWord(p.toks[first-1], "STREAM")) || !p.matchWords("IDENTIFIED", "BY") {
		return nil
	}
	_, err := p.parseErrorCapturingIdentifier()
	return err
}

// parseTableOptions parses WITH (CREDENTIAL name), as a path takes it, or
// WITH (key = value, ...).
func (p *Parser) parseTableOptions() error {
	if p.atWords("WITH", "(", "CREDENTIAL") && p.peek(3).Kind.isIdentifier() && p.peek(4).Kind == tokRParen {
		return p.parseCredentialClause(false)
	}
	return p.parseOptionsClause()
}

// atStream reports whether STREAM reads the relation after it as a stream,
// rather than names a relation.
func (p *Parser) atStream() bool {
	if tok := p.cur(); tok.Kind != tokIdent || !isWord(tok, "STREAM") {
		return false
	}
	cp := p.save()
	defer p.restore(cp)
	p.advance()
	// The workspace reads `stream AS s` as a table called AS, too.
	return p.cur().Kind == kwAS || p.canBeImplicitTableAlias()
}

// parseStream parses STREAM table [WITH (option)] or STREAM function(...), each
// with IDENTIFIED BY name after it (sql-ref-streaming). It reports whether the relation is a function.
func (p *Parser) parseStream() (ast.Relation, bool, error) {
	start, first := p.advance().Start, p.pos
	if p.canStartFunctionCall() {
		return p.parseFunctionTable()
	}
	table, err := p.parseTableRef()
	if err != nil {
		return nil, false, err
	}
	if p.cur().Kind == kwWITH && p.peek(1).Kind == tokLParen {
		p.advance()
		p.advance()
		if err := p.parseStreamOptions(); err != nil {
			return nil, false, err
		}
	}
	if err := p.matchSourceName(first); err != nil {
		return nil, false, err
	}
	if table.Alias, err = p.parseRelationAlias(); err != nil {
		return nil, false, err
	}
	table.Loc = p.from(start)
	return table, false, nil
}

// streamOptions are the keys STREAM table WITH (...) takes; the workspace
// refuses any other as a syntax error (sql-ref-streaming).
var streamOptions = []string{
	"skipChangeCommits", "readChangeFeed", "startingVersion", "startingTimestamp",
	"withEventTimeOrder", "maxFilesPerTrigger", "maxBytesPerTrigger",
}

// parseStreamOptions parses key [= value], ...) of a stream.
func (p *Parser) parseStreamOptions() error {
	seen := clauseSet{}
	for {
		key, err := p.parsePropertyKey()
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(streamOptions, func(o string) bool { return strings.EqualFold(o, key) }) {
			return p.errorf("%q is no option of a stream", key)
		}
		if err := p.once(seen, strings.ToUpper(key)); err != nil {
			return err
		}
		if p.match(tokEq) || (p.cur().Kind != tokComma && p.cur().Kind != tokRParen) {
			if err := p.parsePropertyValue(); err != nil {
				return err
			}
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

var nearestWords = []string{"APPROX", "EXACT"}

// atNearest reports whether a NEAREST BY clause starts here.
func (p *Parser) atNearest() bool {
	return slices.ContainsFunc(nearestWords, func(w string) bool { return p.atWords(w, "NEAREST") }) &&
		(p.peek(2).Kind == kwBY || p.peek(2).Kind == tokInt)
}

// parseNearest parses (APPROX | EXACT) NEAREST [k] BY (DISTANCE | SIMILARITY)
// expr (sql-ref-syntax-qry-select-join).
func (p *Parser) parseNearest(kind ast.JoinKind, lateral bool) (ast.Expr, error) {
	if kind != ast.JoinInner && kind != ast.JoinLeft {
		return nil, p.errorf("NEAREST BY is only supported for INNER and LEFT OUTER joins")
	}
	if lateral {
		return nil, p.errorf("LATERAL cannot be combined with NEAREST BY")
	}
	p.advance()
	p.advance()
	if count := p.cur(); p.match(tokInt) {
		if n, err := strconv.Atoi(count.Text); err != nil || n < 1 || n > 100000 {
			return nil, p.errorAt(count, "the count of NEAREST is 1 to 100000, got %s", count.Text)
		}
	}
	if err := p.expectWords("BY"); err != nil {
		return nil, err
	}
	if !p.matchAnyWord("DISTANCE", "SIMILARITY") {
		return nil, p.errorf("expected DISTANCE or SIMILARITY, got %q", p.cur().Text)
	}
	return p.parseExpression()
}

// parseBinBy parses BIN BY (RANGE start TO end BIN WIDTH width [ALIGN TO
// origin] DISTRIBUTE UNIFORM (columns) [BIN_START AS name] [BIN_END AS name]
// [BIN_DISTRIBUTE_RATIO AS name]) [alias] (sql-ref-syntax-qry-select-bin-by).
func (p *Parser) parseBinBy(start int, input ast.Relation) (*ast.BinBy, error) {
	bin := &ast.BinBy{Input: input}
	var err error
	if err := p.expectWords("BIN", "BY", "(", "RANGE"); err != nil {
		return nil, err
	}
	if bin.Start, err = p.columnOf(p.parseMultipartIdentifier); err != nil {
		return nil, err
	}
	if err := p.expectWords("TO"); err != nil {
		return nil, err
	}
	if bin.End, err = p.columnOf(p.parseMultipartIdentifier); err != nil {
		return nil, err
	}
	if err := p.expectWords("BIN", "WIDTH"); err != nil {
		return nil, err
	}
	if bin.Width, err = p.parseExpression(); err != nil {
		return nil, err
	}
	if p.matchWords("ALIGN", "TO") {
		if bin.Origin, err = p.parseExpression(); err != nil {
			return nil, err
		}
	}
	if err := p.expectWords("DISTRIBUTE", "UNIFORM"); err != nil {
		return nil, err
	}
	if bin.Distribute, err = p.parseMultipartIdentifierParenList(); err != nil {
		return nil, err
	}
	for _, column := range []struct {
		word string
		name *string
	}{{"BIN_START", &bin.BinStart}, {"BIN_END", &bin.BinEnd}, {"BIN_DISTRIBUTE_RATIO", &bin.BinRatio}} {
		if !p.matchWords(column.word) {
			continue
		}
		if err := p.expectWords("AS"); err != nil {
			return nil, err
		}
		if *column.name, err = p.nameOf(p.parseErrorCapturingIdentifier); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	if bin.Alias, err = p.parseDMLTableAlias(); err != nil {
		return nil, err
	}
	bin.Loc = p.from(start)
	return bin, nil
}

// parseGapFill parses GAP FILL (...), which adds the rows that a series of bins
// lacks, as Spark's gapFillClause does. A warehouse reads it and does not run it
// yet (UNSUPPORTED_FEATURE.GAP_FILL).
func (p *Parser) parseGapFill(start int, input ast.Relation) (*ast.GapFill, error) {
	gap := &ast.GapFill{Input: input}
	column := func() (*ast.ColumnRef, error) { return p.columnOf(p.parseMultipartIdentifier) }
	var err error
	if err := p.expectWords("GAP", "FILL", "("); err != nil {
		return nil, err
	}
	if p.matchWords("PARTITION", "BY") {
		if gap.PartitionBy, err = parseSeq(p, column); err != nil {
			return nil, err
		}
	}
	if err := p.expectWords("ORDER", "BY"); err != nil {
		return nil, err
	}
	if gap.OrderBy, err = column(); err != nil {
		return nil, err
	}
	if err := p.expectWords("BIN", "WIDTH"); err != nil {
		return nil, err
	}
	bin := func(parse func() (ast.Expr, error)) error {
		value, err := parse()
		gap.Bins = append(gap.Bins, value)
		return err
	}
	if err := bin(p.parseExpression); err != nil {
		return nil, err
	}
	seen := clauseSet{}
	for !p.match(tokRParen) {
		if err := p.once(seen, strings.ToUpper(p.cur().Text)); err != nil {
			return nil, err
		}
		switch {
		case p.matchWords("ALIGN", "TO"), p.matchWords("MAX", "GAP"):
			err = bin(p.parseExpression)
		case p.matchWords("RANGE", "BETWEEN"):
			if err = bin(p.parseValueExpression); err == nil {
				if err = p.expectWords("AND"); err == nil {
					err = bin(p.parseValueExpression)
				}
			}
		case p.matchWords("FILL", "("):
			if gap.Fill, err = parseSeq(p, p.parseGapFillColumn); err == nil {
				_, err = p.expect(tokRParen)
			}
		case p.matchWords("BIN_START"):
			gap.BinStart, err = p.parseGapFillName("bin_start")
		case p.matchWords("IS_GENERATED"):
			gap.IsGenerated, err = p.parseGapFillName("is_generated")
		default:
			err = p.errorf("unexpected token %q in GAP FILL", p.cur().Text)
		}
		if err != nil {
			return nil, err
		}
	}
	if gap.Alias, err = p.parseDMLTableAlias(); err != nil {
		return nil, err
	}
	gap.Loc = p.from(start)
	return gap, nil
}

// parseGapFillColumn parses a column of GAP FILL and what fills it.
func (p *Parser) parseGapFillColumn() (*ast.GapFillColumn, error) {
	start := p.cur().Start
	ref, err := p.columnOf(p.parseMultipartIdentifier)
	if err != nil {
		return nil, err
	}
	fill := &ast.GapFillColumn{Column: ref}
	switch {
	case p.matchAnyWord("LINEAR", "FFILL", "BFILL", "NULL"), p.matchWords("FORWARD", "FILL"), p.matchWords("BACKWARD", "FILL"):
	case p.matchWords("CONSTANT"):
		if fill.Constant, err = p.parseExpression(); err != nil {
			return nil, err
		}
	default:
		return nil, p.errorf("expected how to fill a column, got %q", p.cur().Text)
	}
	fill.Loc = p.from(start)
	return fill, nil
}

// parseGapFillName parses the AS name that may name a column GAP FILL adds.
func (p *Parser) parseGapFillName(usual string) (string, error) {
	if !p.matchWords("AS") {
		return usual, nil
	}
	return p.nameOf(p.parseErrorCapturingIdentifier)
}

// matchRecognizeWords are the words a MATCH_RECOGNIZE body can start with.
var matchRecognizeWords = []string{"PARTITION", "ORDER", "MEASURES", "ONE", "ALL", "AFTER", "PATTERN"}

// atMatchRecognize reports whether a MATCH_RECOGNIZE clause starts here,
// rather than an alias of that name with a list of columns.
func (p *Parser) atMatchRecognize() bool {
	if !p.atWords("MATCH_RECOGNIZE", "(") || p.peek(3).Kind == tokComma || p.peek(3).Kind == tokRParen {
		return false
	}
	return slices.ContainsFunc(matchRecognizeWords, func(w string) bool { return isWord(p.peek(2), w) })
}

// parseMatchRecognize parses MATCH_RECOGNIZE
// (sql-ref-syntax-qry-select-match-recognize).
func (p *Parser) parseMatchRecognize(start int, input ast.Relation) (*ast.MatchRecognize, error) {
	match := &ast.MatchRecognize{Input: input}
	var err error
	p.hasConditions = true
	if err := p.expectWords("MATCH_RECOGNIZE", "("); err != nil {
		return nil, err
	}
	if p.matchWords("PARTITION", "BY") {
		if match.PartitionBy, err = p.parseMultipartIdentifierList(); err != nil {
			return nil, err
		}
	}
	if p.matchWords("ORDER", "BY") {
		if match.OrderBy, err = p.parseSortItemList(); err != nil {
			return nil, err
		}
	}
	if p.matchWords("MEASURES") {
		match.Measures, err = parseSeq(p, func() (*ast.NamedExpr, error) {
			start := p.cur().Start
			value, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			if err := p.expectWords("AS"); err != nil {
				return nil, err
			}
			name, err := p.nameOf(p.parseErrorCapturingIdentifier)
			if err != nil {
				return nil, err
			}
			return &ast.NamedExpr{Loc: p.from(start), Expr: value, Alias: name}, nil
		})
		if err != nil {
			return nil, err
		}
	}
	if p.matchWords("ONE") {
		if err := p.expectWords("ROW", "PER", "MATCH"); err != nil {
			return nil, err
		}
	} else if p.matchWords("ALL") {
		match.AllRows = true
		if err := p.expectWords("ROWS", "PER", "MATCH"); err != nil {
			return nil, err
		}
		if !p.matchWords("SHOW", "EMPTY", "MATCHES") && !p.matchWords("OMIT", "EMPTY", "MATCHES") {
			p.matchWords("WITH", "UNMATCHED", "ROWS")
		}
	}
	if p.matchWords("AFTER") {
		if err := p.expectWords("MATCH", "SKIP"); err != nil {
			return nil, err
		}
		if !p.matchWords("PAST", "LAST", "ROW") && !p.matchWords("TO", "NEXT", "ROW") {
			if err := p.expectWords("TO"); err != nil {
				return nil, err
			}
			if !p.match(kwFIRST, kwLAST) {
				return nil, p.errorf("expected FIRST or LAST, got %q", p.cur().Text)
			}
			if _, err := p.parseErrorCapturingIdentifier(); err != nil {
				return nil, err
			}
		}
	}
	if err := p.expectWords("PATTERN", "("); err != nil {
		return nil, err
	}
	if err := p.parseRowPattern(); err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	if p.matchWords("SUBSET") {
		for {
			if _, err := p.parseErrorCapturingIdentifier(); err != nil {
				return nil, err
			}
			if _, err := p.expect(tokEq); err != nil {
				return nil, err
			}
			if _, err := p.parseIdentifierList(); err != nil {
				return nil, err
			}
			if !p.match(tokComma) {
				break
			}
		}
	}
	if err := p.expectWords("DEFINE"); err != nil {
		return nil, err
	}
	match.Define, err = parseSeq(p, func() (*ast.NamedExpr, error) {
		start := p.cur().Start
		name, err := p.nameOf(p.parseErrorCapturingIdentifier)
		if err != nil {
			return nil, err
		}
		if err := p.expectWords("AS"); err != nil {
			return nil, err
		}
		cond, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return &ast.NamedExpr{Loc: p.from(start), Expr: cond, Alias: name}, nil
	})
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	if match.Alias, err = p.parseDMLTableAlias(); err != nil {
		return nil, err
	}
	match.Loc = p.from(start)
	return match, nil
}

// parseRowPattern parses the alternatives of a row pattern, each a sequence
// of quantified terms.
func (p *Parser) parseRowPattern() error {
	if err := p.enterNesting(); err != nil {
		return err
	}
	defer p.leaveNesting()
	for {
		for {
			if err := p.parseRowPatternTerm(); err != nil {
				return err
			}
			if p.cur().Kind == tokRParen || p.cur().Kind == tokPipe || p.cur().Kind == tokComma || p.atExclusionEnd() {
				break
			}
		}
		if !p.match(tokPipe) {
			return nil
		}
	}
}

// atExclusionEnd reports whether -} comes next.
func (p *Parser) atExclusionEnd() bool {
	return p.cur().Kind == tokMinus && p.peek(1).Text == "}"
}

func (p *Parser) parseRowPatternTerm() error {
	switch {
	case p.cur().Kind == tokHat || p.cur().Text == "$":
		p.advance()
	case p.match(tokLParen):
		if err := p.parseRowPattern(); err != nil {
			return err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
	case p.cur().Text == "{" && p.peek(1).Kind == tokMinus:
		p.advance()
		p.advance()
		if err := p.parseRowPattern(); err != nil {
			return err
		}
		if !p.atExclusionEnd() {
			return p.errorf("expected -}, got %q", p.cur().Text)
		}
		p.advance()
		p.advance()
	case p.matchWords("PERMUTE", "("):
		if err := p.parseRowPattern(); err != nil {
			return err
		}
		if p.cur().Kind != tokComma {
			return p.errorf("PERMUTE requires at least 2 patterns")
		}
		for p.match(tokComma) {
			if err := p.parseRowPattern(); err != nil {
				return err
			}
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
	default:
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
	}
	return p.parseRowPatternQuantifier()
}

// parseRowPatternQuantifier parses [* | + | ? | {n} | {n,} | {,m} | {n,m}]
// and the ? that makes the quantifier reluctant.
func (p *Parser) parseRowPatternQuantifier() error {
	switch {
	case p.match(tokAsterisk, tokPlus, tokQuestion):
	case p.cur().Text == "{" && p.peek(1).Kind != tokMinus:
		p.advance()
		least := p.cur()
		hasLeast := p.match(tokInt)
		if p.match(tokComma) {
			most := p.cur()
			hasMost := p.match(tokInt)
			if hasLeast && hasMost {
				low, err1 := strconv.Atoi(least.Text)
				high, err2 := strconv.Atoi(most.Text)
				if err1 == nil && err2 == nil && low > high {
					return p.errorf("the largest count of a quantifier is below its smallest")
				}
			}
			hasLeast = hasLeast || hasMost
		}
		if !hasLeast {
			return p.errorf("expected a count, got %q", p.cur().Text)
		}
		if p.cur().Text != "}" {
			return p.errorf("expected }, got %q", p.cur().Text)
		}
		p.advance()
	default:
		return nil
	}
	p.match(tokQuestion)
	return nil
}
