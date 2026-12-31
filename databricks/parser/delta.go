package parser

import (
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

// The statements on Delta tables and on files: maintenance, bloom filter
// indexes, COPY INTO, and the volume file commands. Each function names its
// page of https://docs.databricks.com/aws/en/sql/language-manual/.

// parseDeltaTarget parses a table, or the path of one as a string.
func (p *Parser) parseDeltaTarget() (string, error) {
	if p.atStringLit() {
		return "", p.parseStringLit()
	}
	return p.parseTableOfCatalog()
}

// parseTableOfCatalog parses the name of a table, which has at most a catalog and
// a schema before it.
func (p *Parser) parseTableOfCatalog() (string, error) {
	first := p.pos
	name, err := p.parseMultipartIdentifier()
	if err != nil {
		return "", err
	}
	return name, p.checkTableOfCatalog(first)
}

// checkTableOfCatalog is that check of a name from the token first on.
func (p *Parser) checkTableOfCatalog(first int) error {
	if len(p.literalName(first, p.pos)) > 3 {
		return p.errorAt(p.toks[first], "the name of a table has at most 3 parts")
	}
	return nil
}

// parseOptimize parses OPTIMIZE table [FULL] [WHERE predicate] [ZORDER BY
// (columns)] (delta-optimize). The workspace also takes EXTENDED, without
// ZORDER BY.
func (p *Parser) parseOptimize() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("OPTIMIZE"); err != nil {
		return nil, err
	}
	target, err := p.parseDeltaTarget()
	if err != nil {
		return nil, err
	}
	extended := p.match(kwEXTENDED)
	if !extended {
		p.match(kwFULL)
	}
	if p.cur().Kind == kwWHERE {
		if _, err := p.parseWhereClause(); err != nil {
			return nil, err
		}
	}
	if !extended && p.matchWords("ZORDER", "BY") {
		if p.cur().Kind == tokLParen {
			_, err = p.parseMultipartIdentifierParenList()
		} else {
			_, err = p.parseMultipartIdentifierList()
		}
		if err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtRepair, "", target), nil
}

// parseVacuum parses VACUUM table and its options, which the workspace takes
// in any order (delta-vacuum).
func (p *Parser) parseVacuum() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("VACUUM"); err != nil {
		return nil, err
	}
	target, err := p.parseDeltaTarget()
	if err != nil {
		return nil, err
	}
	seen := clauseSet{}
	for !p.isStatementEnd() {
		switch {
		case p.matchAnyWord("LITE", "FULL"):
			err = p.once(seen, "LITE or FULL")
		case p.matchWords("DRY", "RUN"):
			err = p.once(seen, "DRY RUN")
		case p.matchWords("RETAIN"):
			if err = p.once(seen, "RETAIN"); err != nil {
				break
			}
			if !p.matchParameterMarker() {
				if err = p.parseNumber(); err != nil {
					break
				}
			}
			err = p.expectWords("HOURS")
		case p.matchWords("USING", "INVENTORY"):
			if err = p.once(seen, "USING INVENTORY"); err != nil {
				break
			}
			if p.cur().Kind == tokLParen {
				err = p.parseSubquery()
			} else {
				_, err = p.parseMultipartIdentifier()
			}
		default:
			err = p.errorf("unexpected token %q in VACUUM", p.cur().Text)
		}
		if err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtRepair, "", target), nil
}

func (p *Parser) parseSubquery() error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	if _, err := p.parseQuery(); err != nil {
		return err
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseRestoreTable parses RESTORE [TABLE] table [TO] (VERSION | TIMESTAMP) AS
// OF point (delta-restore).
func (p *Parser) parseRestoreTable() (Statement, error) {
	start := p.cur().Start
	var target string
	form := func(withTable bool) func() error {
		return func() error {
			if err := p.expectWords("RESTORE"); err != nil {
				return err
			}
			if withTable {
				if _, err := p.expect(kwTABLE); err != nil {
					return err
				}
			}
			var err error
			if target, err = p.parseMultipartIdentifier(); err != nil {
				return err
			}
			p.match(kwTO)
			p.match(kwFOR)
			switch {
			case p.matchAnyWord("VERSION", "SYSTEM_VERSION"):
				if err := p.expectWords("AS", "OF"); err != nil {
					return err
				}
				return p.parseIntegerLit()
			case p.matchAnyWord("TIMESTAMP", "SYSTEM_TIME"):
				if err := p.expectWords("AS", "OF"); err != nil {
					return err
				}
				_, err := p.parseValueExpression()
				return err
			}
			return p.errorf("expected VERSION or TIMESTAMP, got %q", p.cur().Text)
		}
	}
	if err := p.firstComplete(form(true), form(false)); err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtAlterTable, "", target), nil
}

// parseConvert parses CONVERT TO DELTA (delta-convert-to-delta).
func (p *Parser) parseConvert() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("CONVERT", "TO", "DELTA"); err != nil {
		return nil, err
	}
	target, err := p.parseTableOfCatalog()
	if err != nil {
		return nil, err
	}
	seen := clauseSet{}
	for !p.isStatementEnd() {
		if p.matchWords("NO", "STATISTICS") {
			if err := p.once(seen, "NO STATISTICS"); err != nil {
				return nil, err
			}
			continue
		}
		if err := p.once(seen, "PARTITIONED BY"); err != nil {
			return nil, err
		}
		if err := p.expectWords("PARTITIONED", "BY", "("); err != nil {
			return nil, err
		}
		if _, err := p.parseColTypeList(); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtRepair, "", target), nil
}

// parseFsck parses FSCK REPAIR TABLE (delta-fsck).
func (p *Parser) parseFsck() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("FSCK", "REPAIR", "TABLE"); err != nil {
		return nil, err
	}
	target, err := p.parseDeltaTarget()
	if err != nil {
		return nil, err
	}
	if !p.matchWords("METADATA", "ONLY") && p.matchWords("VERIFY") && !p.matchWords("ALL", "FILES") {
		if err := p.expectWords("FILES", "MODIFIED", "BETWEEN"); err != nil {
			return nil, err
		}
		if _, err := p.parseValueExpression(); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwAND); err != nil {
			return nil, err
		}
		if _, err := p.parseValueExpression(); err != nil {
			return nil, err
		}
	}
	p.matchWords("DRY", "RUN")
	return p.stmtFrom(start, StmtRepair, "", target), nil
}

// parseGenerate parses GENERATE symlink_format_manifest FOR TABLE table
// (delta-generate).
func (p *Parser) parseGenerate() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("GENERATE"); err != nil {
		return nil, err
	}
	if _, err := p.parseErrorCapturingIdentifier(); err != nil {
		return nil, err
	}
	if err := p.expectWords("FOR", "TABLE"); err != nil {
		return nil, err
	}
	target, err := p.parseMultipartIdentifier()
	if err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtRepair, "", target), nil
}

// parseReorg parses REORG [TABLE] table [WHERE predicate] APPLY (action)
// (delta-reorg-table).
func (p *Parser) parseReorg() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("REORG"); err != nil {
		return nil, err
	}
	isName := isWord(p.peek(1), "APPLY") || p.peek(1).Kind == tokDot ||
		(p.peek(1).Kind == kwWHERE && p.peek(2).Kind != kwWHERE && !isWord(p.peek(2), "APPLY"))
	if p.cur().Kind == kwTABLE && !isName {
		p.advance()
	}
	target, err := p.parseMultipartIdentifier()
	if err != nil {
		return nil, err
	}
	hasWhere := p.cur().Kind == kwWHERE
	if hasWhere {
		if _, err := p.parseWhereClause(); err != nil {
			return nil, err
		}
	}
	if err := p.expectWords("APPLY", "("); err != nil {
		return nil, err
	}
	switch {
	case p.matchWords("PURGE"):
	case hasWhere:
		return nil, p.errorf("REORG TABLE ... WHERE applies PURGE only, got %q", p.cur().Text)
	case p.matchWords("CHECKPOINT"):
	case p.matchWords("SET", "PARQUET"):
		if err := p.expectWords("(", "FORMAT_VERSION", "="); err != nil {
			return nil, err
		}
		if err := p.parseStringLit(); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	case p.matchWords("UPGRADE", "UNIFORM"):
		if err := p.expectWords("(", "ICEBERG_COMPAT_VERSION", "="); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokInt); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	default:
		return nil, p.errorf("unexpected token %q in REORG TABLE ... APPLY", p.cur().Text)
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtRepair, "", target), nil
}

// parseAssignedOptions parses (key = value, ...), whose = is required.
func (p *Parser) parseAssignedOptions() error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	for {
		if _, err := p.parsePropertyKey(); err != nil {
			return err
		}
		if _, err := p.expect(tokEq); err != nil {
			return err
		}
		if err := p.parsePropertyValue(); err != nil {
			return err
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseBloomFilterIndex parses CREATE BLOOMFILTER INDEX and DROP BLOOMFILTER
// INDEX from BLOOMFILTER on (delta-create-bloomfilter-index,
// delta-drop-bloomfilter-index).
func (p *Parser) parseBloomFilterIndex(start int, kind StmtKind) (Statement, error) {
	if err := p.expectWords("BLOOMFILTER", "INDEX", "ON"); err != nil {
		return nil, err
	}
	var target string
	create := kind == StmtCreateIndex
	rest := func() error {
		var err error
		if target, err = p.parseMultipartIdentifier(); err != nil {
			return err
		}
		if !p.matchWords("FOR", "COLUMNS") {
			if create {
				return p.errorf("CREATE BLOOMFILTER INDEX requires FOR COLUMNS")
			}
			return nil
		}
		if _, err := p.expect(tokLParen); err != nil {
			return err
		}
		for {
			if _, err := p.parseMultipartIdentifier(); err != nil {
				return err
			}
			if create && p.match(kwOPTIONS) {
				if err := p.parseAssignedOptions(); err != nil {
					return err
				}
			}
			if !p.match(tokComma) {
				break
			}
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
		if create && p.match(kwOPTIONS) {
			return p.parseAssignedOptions()
		}
		return nil
	}
	if err := p.firstComplete(func() error {
		if _, err := p.expect(kwTABLE); err != nil {
			return err
		}
		return rest()
	}, rest); err != nil {
		return nil, err
	}
	return p.stmtFrom(start, kind, "BLOOMFILTER INDEX", target), nil
}

// parseCacheSelect parses CACHE SELECT columns FROM table [WHERE condition]
// (delta-cache). The workspace reads a whole query there, without a LIMIT.
func (p *Parser) parseCacheSelect() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCACHE); err != nil {
		return nil, err
	}
	p.resetQueryMeta()
	if _, err := p.parseQuery(); err != nil {
		return nil, err
	}
	if p.limitLoc != (ast.Loc{}) || p.limitAll {
		return nil, p.errorf("CACHE SELECT cannot have a LIMIT")
	}
	return p.stmtFrom(start, StmtCache, "", ""), nil
}

// parseCopyInto parses COPY INTO (delta-copy-into). Its clauses come in this
// order.
func (p *Parser) parseCopyInto() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("COPY", "INTO"); err != nil {
		return nil, err
	}
	target, err := p.parseNamedTable()
	if err != nil {
		return nil, err
	}
	if p.matchWords("BY", "POSITION") {
	} else if p.cur().Kind == tokLParen {
		if _, err := p.parseIdentifierList(); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	if p.match(tokLParen) {
		if err := p.parseCopySelect(); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	} else if err := p.parseCopySource(); err != nil {
		return nil, err
	}
	if err := p.expectWords("FILEFORMAT", "="); err != nil {
		return nil, err
	}
	if _, err := p.parseErrorCapturingIdentifier(); err != nil {
		return nil, err
	}
	if p.matchWords("VALIDATE") && !p.matchWords("ALL") && (p.cur().Kind == tokInt || p.atParameterMarker(0)) {
		if err := p.parseIntegerLit(); err != nil {
			return nil, err
		}
		if err := p.expectWords("ROWS"); err != nil {
			return nil, err
		}
	}
	if p.matchWords("FILES") {
		if _, err := p.expect(tokEq); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokLParen); err != nil {
			return nil, err
		}
		for {
			if err := p.parseStringLit(); err != nil {
				return nil, err
			}
			if !p.match(tokComma) {
				break
			}
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	}
	if p.matchWords("PATTERN") {
		if _, err := p.expect(tokEq); err != nil {
			return nil, err
		}
		if err := p.parseStringLit(); err != nil {
			return nil, err
		}
	}
	evolution := false
	for _, options := range []string{"FORMAT_OPTIONS", "COPY_OPTIONS"} {
		if p.matchWords(options) {
			merges, err := p.parseCopyOptions()
			if err != nil {
				return nil, err
			}
			evolution = merges && options == "COPY_OPTIONS"
		}
	}
	return &ParsedStmt{Kind: StmtInsert, Target: target, SchemaEvolution: evolution, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

// parseCopyOptions parses ('key' = 'value', ...) and reports whether
// mergeSchema may be true among them.
func (p *Parser) parseCopyOptions() (mergesSchema bool, err error) {
	if _, err := p.expect(tokLParen); err != nil {
		return false, err
	}
	for {
		key := p.pos
		if err := p.parseStringLit(); err != nil {
			return false, err
		}
		merge := p.mayBe(key, "mergeSchema")
		if _, err := p.expect(tokEq); err != nil {
			return false, err
		}
		value := p.pos
		if err := p.parseStringLit(); err != nil {
			return false, err
		}
		mergesSchema = mergesSchema || merge && p.mayBe(value, "true")
		if !p.match(tokComma) {
			break
		}
	}
	_, err = p.expect(tokRParen)
	return mergesSchema, err
}

// mayBe reports whether the string literal read from the token at from on is
// text, in any case. One with a parameter may be anything.
func (p *Parser) mayBe(from int, text string) bool {
	var value strings.Builder
	for _, tok := range p.toks[from:p.pos] {
		if tok.Kind != tokString && tok.Kind != tokDoubleQuoted {
			return true
		}
		value.WriteString(unquoteStringLit(tok.Text))
	}
	return strings.EqualFold(value.String(), text)
}

// parseCopySource parses 'path' [WITH ([CREDENTIAL ...] [ENCRYPTION ...])].
func (p *Parser) parseCopySource() error {
	if err := p.parseStringLit(); err != nil {
		return err
	}
	if !p.match(kwWITH) {
		return nil
	}
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	if p.matchWords("CREDENTIAL") {
		if p.cur().Kind == tokLParen {
			if err := p.parseLooseProperties(); err != nil {
				return err
			}
		} else if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
	}
	if p.matchWords("ENCRYPTION") {
		if err := p.parseLooseProperties(); err != nil {
			return err
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseCopySelect parses SELECT expressions FROM source, all that a COPY INTO
// subquery may hold.
func (p *Parser) parseCopySelect() error {
	if _, err := p.expect(kwSELECT); err != nil {
		return err
	}
	p.match(kwDISTINCT, kwALL)
	if _, err := p.parseNamedExpressionSeq(); err != nil {
		return err
	}
	if _, err := p.expect(kwFROM); err != nil {
		return err
	}
	return p.parseCopySource()
}

// parseFileCommand parses LIST, GET, PUT and REMOVE
// (sql-ref-syntax-aux-connector-get-into and its siblings;
// sql-ref-syntax-aux-list for LIST).
func (p *Parser) parseFileCommand() (Statement, error) {
	start := p.cur().Start
	verb := strings.ToUpper(p.advance().Text)
	parse := p.parseStringLit
	if verb == "LIST" {
		parse = p.parsePath
	}
	if err := parse(); err != nil {
		return nil, err
	}
	switch verb {
	case "LIST":
		if p.cur().Kind == kwWITH {
			if err := p.parseCredentialClause(false); err != nil {
				return nil, err
			}
		}
		if err := p.parseLimitInteger(); err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtList, "", ""), nil
	case "GET", "PUT":
		preposition := "TO"
		if verb == "PUT" {
			preposition = "INTO"
		}
		if err := p.expectWords(preposition); err != nil {
			return nil, err
		}
		if err := p.parseStringLit(); err != nil {
			return nil, err
		}
		if verb == "PUT" {
			p.matchWords("OVERWRITE")
		}
	}
	return p.stmtFrom(start, StmtFileTransfer, verb, ""), nil
}
