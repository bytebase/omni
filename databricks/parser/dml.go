package parser

import (
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

func (p *Parser) parseDMLWithCTEs() (Statement, error) {
	start := p.cur().Start
	if _, _, err := p.parseCTEs(); err != nil {
		return nil, err
	}
	with := p.from(start)
	stmt, err := p.parseDMLStatementNoWith()
	if err != nil {
		return nil, err
	}
	if ps, ok := stmt.(*ParsedStmt); ok {
		ps.Loc.Start = start
		ps.With = with
	}
	return stmt, nil
}

func (p *Parser) parseDMLStatementNoWith() (Statement, error) {
	switch p.cur().Kind {
	case kwINSERT:
		return p.parseSingleInsertQuery()
	case kwFROM:
		return p.parseMultiInsertQuery()
	case kwDELETE:
		return p.parseDeleteFromTable()
	case kwUPDATE:
		return p.parseUpdateTable()
	case kwMERGE:
		return p.parseMergeIntoTable()
	default:
		return nil, p.errorf("expected DML statement, got %q", p.cur().Text)
	}
}

func (p *Parser) parseSingleInsertQuery() (Statement, error) {
	start := p.cur().Start
	cp := p.save()
	ambiguous := p.hasAmbiguousInsertTableTarget()
	target, err := p.parseInsertIntoWithTable(true)
	if err == nil {
		if err = p.parseInsertSource(); err == nil && p.isStatementEnd() {
			return p.insertStmt(start, target), nil
		}
	}
	if !ambiguous {
		if err != nil {
			return nil, err
		}
		return p.insertStmt(start, target), nil
	}
	p.restore(cp)
	target, err = p.parseInsertIntoWithTable(false)
	if err != nil {
		return nil, err
	}
	if err := p.parseInsertSource(); err != nil {
		return nil, err
	}
	return p.insertStmt(start, target), nil
}

// insertRows is what an INSERT writes and replaces, as ParsedStmt has it.
type insertRows struct {
	source, replaced, where ast.Loc
	values                  int
}

// insertStmt builds the statement of the INSERT read last.
func (p *Parser) insertStmt(start int, target string) *ParsedStmt {
	stmt := p.stmtFrom(start, StmtInsert, "", target)
	stmt.SchemaEvolution = p.schemaEvolution
	stmt.Source, stmt.ValueRows = p.insert.source, p.insert.values
	stmt.Replaced, stmt.Where = p.insert.replaced, p.insert.where
	return stmt
}

func (p *Parser) parseMultiInsertQuery() (Statement, error) {
	start := p.cur().Start
	prev := p.inMultiInsertFrom
	p.inMultiInsertFrom = true
	_, err := p.parseFromClause()
	p.inMultiInsertFrom = prev
	if err != nil {
		return nil, err
	}
	var inserts []*ParsedStmt
	for p.cur().Kind == kwINSERT {
		insert := p.cur().Start
		cp := p.save()
		ambiguous := p.hasAmbiguousInsertTableTarget()
		target, err := p.parseInsertIntoWithTable(true)
		if err == nil {
			_, err = p.parseFromStatementBody()
		}
		if (err != nil || (!p.isStatementEnd() && p.cur().Kind != kwINSERT)) && ambiguous {
			p.restore(cp)
			if target, err = p.parseInsertIntoWithTable(false); err != nil {
				return nil, err
			}
			if _, err = p.parseFromStatementBody(); err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		}
		inserts = append(inserts, p.insertStmt(insert, target))
	}
	if len(inserts) == 0 {
		return nil, p.errorf("expected INSERT in multi-insert query")
	}
	return &ParsedStmt{Kind: StmtMultiInsert, Body: inserts, SchemaEvolution: p.schemaEvolution, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

// hasAmbiguousInsertTableTarget reports whether `INSERT (INTO|OVERWRITE) TABLE <kw>`
// is followed by a keyword (`SELECT`, `FROM`, `WITH`, `VALUES`, `TABLE`, `MAP`, `REDUCE`)
// where `TABLE` could be either the optional keyword before a keyword-named target
// (`INSERT INTO TABLE select SELECT 1`) or the target table itself
// (`INSERT INTO table SELECT select FROM t`, `INSERT INTO table TABLE t`).
func (p *Parser) hasAmbiguousInsertTableTarget() bool {
	if p.cur().Kind != kwINSERT {
		return false
	}
	into := 1
	if p.peek(1).Kind == kwWITH { // WITH SCHEMA EVOLUTION
		into = 4
	}
	if p.peek(into).Kind != kwINTO && p.peek(into).Kind != kwOVERWRITE {
		return false
	}
	if p.peek(into+1).Kind != kwTABLE {
		return false
	}
	switch p.peek(into + 2).Kind {
	case kwSELECT, kwFROM, kwWITH, kwVALUES, kwTABLE, kwMAP, kwREDUCE:
		return true
	}
	return false
}

// parseInsertInto implements all 5 alternatives of insertInto in SqlBaseParser.g4:
//  1. INSERT OVERWRITE TABLE? identifierReference optionsClause? (partitionSpec (IF NOT EXISTS)?)? ((BY NAME) | identifierList)?
//  2. INSERT INTO TABLE? identifierReference optionsClause? partitionSpec? (IF NOT EXISTS)? ((BY NAME) | identifierList)?
//  3. INSERT INTO TABLE? identifierReference optionsClause? REPLACE whereClause
//  4. INSERT OVERWRITE LOCAL? DIRECTORY stringLit rowFormat? createFileFormat?
//  5. INSERT OVERWRITE LOCAL? DIRECTORY stringLit? tableProvider (OPTIONS propertyList)?
//
// and what sql-ref-syntax-dml-insert-into adds: WITH SCHEMA EVOLUTION, and
// REPLACE USING and REPLACE ON beside REPLACE WHERE.
func (p *Parser) parseInsertIntoWithTable(allowOptionalTable bool) (string, error) {
	if _, err := p.expect(kwINSERT); err != nil {
		return "", err
	}
	p.replaceOn = false
	p.insert = insertRows{}
	if p.flowInsert != notFlowInsert && p.atWords("ONCE", "INTO") {
		p.advance()
	}
	evolution := p.matchWords("WITH", "SCHEMA", "EVOLUTION")
	p.schemaEvolution = p.schemaEvolution || evolution
	if p.match(kwOVERWRITE) {
		if !evolution && (p.cur().Kind == kwLOCAL || p.cur().Kind == kwDIRECTORY) {
			cpDir := p.save()
			p.match(kwLOCAL)
			if p.match(kwDIRECTORY) {
				if p.cur().Kind == kwUSING {
					if err := p.parseTableProvider(); err == nil {
						hasPathOpt := false
						if p.match(kwOPTIONS) {
							keys, err := p.parsePropertyListWithKeys()
							if err != nil {
								return "", err
							}
							for k := range keys {
								if strings.EqualFold(k, "path") {
									hasPathOpt = true
									break
								}
							}
						}
						if !hasPathOpt {
							return "", p.errorf("INSERT OVERWRITE DIRECTORY USING requires either a directory path or 'path' in OPTIONS")
						}
						return "", nil
					}
				} else if p.isStringLit() {
					p.advance()
					if p.cur().Kind == kwUSING {
						if err := p.parseTableProvider(); err != nil {
							return "", err
						}
						if p.match(kwOPTIONS) {
							keys, err := p.parsePropertyListWithKeys()
							if err != nil {
								return "", err
							}
							for k := range keys {
								if strings.EqualFold(k, "path") {
									return "", p.errorf("INSERT OVERWRITE DIRECTORY cannot specify both a directory path and 'path' in OPTIONS")
								}
							}
						}
						return "", nil
					}
					var rowFmt rowFormatKind
					var storedAsFormat string
					if p.cur().Kind == kwROW && p.peek(1).Kind == kwFORMAT {
						rf, err := p.parseRowFormatKind()
						if err != nil {
							return "", err
						}
						rowFmt = rf
					}
					if p.cur().Kind == kwSTORED {
						ff, err := p.parseCreateFileFormat(true)
						if err != nil {
							return "", err
						}
						storedAsFormat = ff
					}
					if msg := validateRowAndFileFormat(rowFmt, storedAsFormat); msg != "" {
						return "", p.errorf("%s", msg)
					}
					return "", nil
				}
			}
			// Not a directory insert (e.g. `INSERT OVERWRITE DIRECTORY SELECT a` where DIRECTORY is a table name).
			p.restore(cpDir)
		}
		if allowOptionalTable && p.isOptionalInsertTableKeyword() {
			p.advance()
		}
		start := p.cur().Start
		target, err := p.parseNamedTable()
		if err != nil {
			return "", err
		}
		p.insert.replaced = p.from(start)
		if p.cur().Kind == kwWITH && p.peek(1).Kind == tokLParen {
			if err := p.parseOptionsClause(); err != nil {
				return "", err
			}
		}
		if p.cur().Kind == kwPARTITION {
			p.insert.replaced = ast.Loc{}
			hasDynamic, err := p.parsePartitionSpecDynamic(false)
			if err != nil {
				return "", err
			}
			if p.cur().Kind == kwIF {
				if hasDynamic {
					return "", p.errorf("INSERT OVERWRITE with IF NOT EXISTS is not allowed for dynamic partitions")
				}
				p.advance()
				if _, err := p.expect(kwNOT); err != nil {
					return "", err
				}
				if _, err := p.expect(kwEXISTS); err != nil {
					return "", err
				}
			}
		}
		if p.cur().Kind == kwBY && p.peek(1).Kind == kwNAME {
			p.advance()
			p.advance()
		} else if p.cur().Kind == tokLParen {
			cp := p.save()
			if _, err := p.parseIdentifierList(); err == nil && p.looksLikeQueryStart() {
				// column list before query
			} else {
				p.restore(cp)
			}
		}
		return target, nil
	}

	if _, err := p.expect(kwINTO); err != nil {
		return "", err
	}
	if p.flowInsert == flowInsertOnce {
		p.matchWords("ONCE")
	}
	if allowOptionalTable && p.isOptionalInsertTableKeyword() {
		p.advance()
	}
	start := p.cur().Start
	target, err := p.parseNamedTable()
	if err != nil {
		return "", err
	}
	name := p.from(start)
	if p.cur().Kind == kwWITH && p.peek(1).Kind == tokLParen {
		if err := p.parseOptionsClause(); err != nil {
			return "", err
		}
	}
	if p.cur().Kind == kwPARTITION {
		if err := p.parsePartitionSpec(false); err != nil {
			return "", err
		}
		return target, p.parseInsertColumns()
	}
	if (p.peek(1).Kind == kwBY && p.peek(2).Kind == kwNAME && p.atReplaceUsingOrOn(3)) && p.cur().Kind.isIdentifier() {
		p.advanceName() // the alias before BY NAME
	}
	before := p.pos
	if err := p.parseInsertColumns(); err != nil {
		return "", err
	}
	listed := p.pos > before && p.toks[p.pos-1].Kind == tokRParen
	p.matchReplaceAlias()
	if p.cur().Kind != kwREPLACE {
		return target, nil
	}
	if listed && p.peek(1).Kind == kwUSING {
		return "", p.errorf("REPLACE USING cannot follow a list of columns")
	}
	return target, p.parseInsertReplace(name)
}

// parseInsertColumns parses [BY NAME | (columns)] before the source of an
// INSERT.
func (p *Parser) parseInsertColumns() error {
	if p.cur().Kind == kwBY && p.peek(1).Kind == kwNAME {
		p.advance()
		p.advance()
		return nil
	}
	if p.cur().Kind != tokLParen {
		return nil
	}
	cp := p.save()
	if _, err := p.parseIdentifierList(); err != nil {
		p.restore(cp)
		return nil
	}
	if !p.looksLikeQueryStart() && p.cur().Kind != kwREPLACE && !p.atReplaceUsingOrOn(1) && !p.atReplaceUsingOrOn(2) {
		p.restore(cp)
	}
	return nil
}

func (p *Parser) atReplaceUsingOrOn(offset int) bool {
	return p.peek(offset).Kind == kwREPLACE && (p.peek(offset+1).Kind == kwUSING || p.peek(offset+1).Kind == kwON)
}

// matchReplaceAlias consumes the alias of the target, which only INSERT ...
// REPLACE USING and REPLACE ON take.
func (p *Parser) matchReplaceAlias() bool {
	switch {
	case p.atReplaceUsingOrOn(1) && (p.cur().Kind.isIdentifier() || p.cur().Kind == kwAS || p.cur().Kind == kwBY):
		p.advance()
	case p.cur().Kind == kwAS && p.atReplaceUsingOrOn(2):
		p.advance()
		p.advance()
	default:
		return false
	}
	return true
}

// parseInsertReplace parses REPLACE WHERE condition, REPLACE USING (columns)
// or REPLACE ON condition (sql-ref-syntax-dml-insert-into) after the name of
// the table.
func (p *Parser) parseInsertReplace(name ast.Loc) error {
	if _, err := p.expect(kwREPLACE); err != nil {
		return err
	}
	if p.match(kwUSING) {
		_, err := p.parseIdentifierList()
		return err
	}
	where := p.cur().Start
	if p.replaceOn = p.match(kwON); !p.replaceOn && !p.match(kwWHERE) {
		return p.errorf("expected WHERE, USING or ON after REPLACE, got %q", p.cur().Text)
	}
	prev := p.sourceParen
	p.sourceParen = p.findSourceParen()
	defer func() { p.sourceParen = prev }()
	_, err := p.parseBooleanExpression()
	if !p.replaceOn {
		p.insert.replaced, p.insert.where = name, p.from(where)
	}
	return err
}

// findSourceParen returns the position of the parenthesis that opens the
// source of an INSERT after its REPLACE condition, or 0. Without it,
// REPLACE ON a.b = c (SELECT 1) would read c(SELECT 1) as a call.
func (p *Parser) findSourceParen() int {
	for off := 0; ; off++ {
		switch p.peek(off).Kind {
		case tokEOF, tokSemicolon, tokRParen:
			return 0
		case tokLParen, tokLBracket:
			end := p.matchingCloseOffset(off)
			if end < 0 {
				return 0
			}
			if p.peek(off).Kind == tokLParen && p.startsWithQueryKeywordAt(off, true) {
				after := end + 1
				if p.peek(after).Kind == kwAS {
					after++
				}
				if p.isStatementEndAt(end+1) || p.isStatementEndAt(after+1) || p.peek(after+1).Kind == tokLParen ||
					p.peek(end+1).Kind == kwUNION || p.peek(end+1).Kind == kwINTERSECT || p.peek(end+1).Kind == kwEXCEPT {
					return p.pos + off
				}
			}
			off = end
		}
	}
}

// parseInsertSource parses the source of an INSERT. A query in parentheses
// may have an alias, which REPLACE ON names it by.
func (p *Parser) parseInsertSource() error {
	end := -1
	if p.cur().Kind == tokLParen {
		if off := p.matchingCloseOffset(0); off > 0 {
			end = p.pos + off + 1
		}
	}
	replaceOn, insert, start := p.replaceOn, p.insert, p.cur().Start
	query, err := p.parseQuery()
	if err != nil {
		return err
	}
	p.insert = insert
	p.insert.source = p.from(start)
	// The tree has no node for a sample after a pipe, which keeps fewer rows.
	if values, ok := query.Body.(*ast.Values); ok && query.Tail == nil && values.End == p.prevEnd() {
		p.insert.values = len(values.Rows)
	}
	if p.pos != end || p.isStatementEnd() || p.flowInsert != notFlowInsert {
		return nil
	}
	if replaceOn {
		_, err := p.parseDMLTableAlias()
		return err
	}
	_, err = p.parseTableAlias()
	return err
}

// isOptionalInsertTableKeyword reports whether `TABLE` after `INSERT INTO` or
// `INSERT OVERWRITE` acts as the optional `TABLE` keyword rather than a target
// table or namespace named `table` (e.g. `INSERT INTO table VALUES (1)`,
// `INSERT INTO table.t VALUES (1)`, `INSERT OVERWRITE table SELECT 1`).
func (p *Parser) isOptionalInsertTableKeyword() bool {
	if p.cur().Kind != kwTABLE {
		return false
	}
	next := p.peek(1).Kind
	switch next {
	case tokEOF, tokSemicolon, tokDot, tokLParen:
		return false
	case kwSELECT, kwFROM, kwWITH, kwVALUES:
		after := p.peek(2).Kind
		return after == tokDot || after == tokLParen ||
			after == kwSELECT || after == kwFROM || after == kwWITH ||
			after == kwVALUES || after == kwTABLE || after == kwMAP || after == kwREDUCE ||
			after == kwPARTITION || after == kwBY || after == kwREPLACE || after == kwIF
	case kwPARTITION:
		return p.peek(2).Kind != tokLParen
	case kwBY:
		return p.peek(2).Kind != kwNAME
	case kwREPLACE:
		return p.peek(2).Kind != kwWHERE && p.peek(2).Kind != kwUSING && p.peek(2).Kind != kwON
	case kwIF:
		return p.peek(2).Kind != kwNOT
	}
	return next.isIdentifier() || next == kwIDENTIFIER
}

func (p *Parser) parseDeleteFromTable() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwDELETE); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	target, replaced, err := p.parseDMLTarget()
	if err != nil {
		return nil, err
	}
	where, err := p.parseDMLWhere()
	if err != nil {
		return nil, err
	}
	return &ParsedStmt{Kind: StmtDelete, Target: target, Replaced: replaced, Where: where, Loc: p.from(start)}, nil
}

// parseDMLTarget parses the table a statement changes and its alias.
func (p *Parser) parseDMLTarget() (string, ast.Loc, error) {
	start := p.cur().Start
	target, err := p.parseNamedTable()
	if err != nil {
		return "", ast.Loc{}, err
	}
	if _, err := p.parseDMLTableAlias(); err != nil {
		return "", ast.Loc{}, err
	}
	return target, p.from(start), nil
}

// parseDMLWhere parses the WHERE clause that may end a statement.
func (p *Parser) parseDMLWhere() (ast.Loc, error) {
	if p.cur().Kind != kwWHERE {
		return ast.Loc{}, nil
	}
	start := p.cur().Start
	_, err := p.parseWhereClause()
	return p.from(start), err
}

func (p *Parser) parseUpdateTable() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwUPDATE); err != nil {
		return nil, err
	}
	target, replaced, err := p.parseDMLTarget()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwSET); err != nil {
		return nil, err
	}
	if err := p.parseAssignmentList(); err != nil {
		return nil, err
	}
	where, err := p.parseDMLWhere()
	if err != nil {
		return nil, err
	}
	return &ParsedStmt{Kind: StmtUpdate, Target: target, Replaced: replaced, Where: where, Loc: p.from(start)}, nil
}

func (p *Parser) parseAssignmentList() error {
	if err := p.parseAssignment(); err != nil {
		return err
	}
	for p.match(tokComma) {
		if err := p.parseAssignment(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) parseAssignment() error {
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	if _, err := p.expect(tokEq); err != nil {
		return err
	}
	_, err := p.parseExpression()
	return err
}

func (p *Parser) parseMergeIntoTable() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwMERGE); err != nil {
		return nil, err
	}
	if p.match(kwWITH) {
		if _, err := p.expect(kwSCHEMA); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwEVOLUTION); err != nil {
			return nil, err
		}
		p.schemaEvolution = true
	}
	if _, err := p.expect(kwINTO); err != nil {
		return nil, err
	}
	target, name, err := p.parseDMLTarget()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwUSING); err != nil {
		return nil, err
	}
	source := p.cur().Start
	if p.match(tokLParen) {
		if _, err := p.parseQuery(); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	} else {
		if err := p.parseMergeSource(); err != nil {
			return nil, err
		}
	}
	sourceLoc := p.from(source)
	if _, err := p.parseDMLTableAlias(); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	if _, err := p.parseBooleanExpression(); err != nil {
		return nil, err
	}
	matchingLoc := p.from(source)
	var inserted, replaced, matching ast.Loc
	// matchedClause* notMatchedClause* notMatchedBySourceClause*
	// Every non-final clause of each kind must specify an AND condition,
	// and at least one WHEN clause is required (Spark MERGE_WITHOUT_WHEN).
	whenCount := 0
	prevUnconditional := false
	for p.cur().Kind == kwWHEN && p.peek(1).Kind == kwMATCHED {
		replaced, matching = name, matchingLoc
		if prevUnconditional {
			return nil, p.errorf("non-final WHEN MATCHED clause must have an AND condition")
		}
		p.advance()
		p.advance()
		hasCond := false
		if p.match(kwAND) {
			hasCond = true
			if _, err := p.parseBooleanExpression(); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return nil, err
		}
		if err := p.parseMatchedAction(); err != nil {
			return nil, err
		}
		prevUnconditional = !hasCond
		whenCount++
	}
	prevUnconditional = false
	for p.cur().Kind == kwWHEN && p.isNotAt(1) && p.peek(2).Kind == kwMATCHED &&
		!(p.peek(3).Kind == kwBY && p.peek(4).Kind == kwSOURCE) {
		inserted = sourceLoc
		if prevUnconditional {
			return nil, p.errorf("non-final WHEN NOT MATCHED clause must have an AND condition")
		}
		p.advance()
		p.advance()
		p.advance()
		if p.cur().Kind == kwBY && p.peek(1).Kind == kwTARGET {
			p.advance()
			p.advance()
		}
		hasCond := false
		if p.match(kwAND) {
			hasCond = true
			if _, err := p.parseBooleanExpression(); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return nil, err
		}
		if err := p.parseNotMatchedAction(); err != nil {
			return nil, err
		}
		prevUnconditional = !hasCond
		whenCount++
	}
	prevUnconditional = false
	for p.cur().Kind == kwWHEN && p.isNotAt(1) && p.peek(2).Kind == kwMATCHED &&
		p.peek(3).Kind == kwBY && p.peek(4).Kind == kwSOURCE {
		replaced, matching = name, ast.Loc{}
		if prevUnconditional {
			return nil, p.errorf("non-final WHEN NOT MATCHED BY SOURCE clause must have an AND condition")
		}
		p.advance()
		p.advance()
		p.advance()
		p.advance()
		p.advance()
		hasCond := false
		if p.match(kwAND) {
			hasCond = true
			if _, err := p.parseBooleanExpression(); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(kwTHEN); err != nil {
			return nil, err
		}
		if err := p.parseNotMatchedBySourceAction(); err != nil {
			return nil, err
		}
		prevUnconditional = !hasCond
		whenCount++
	}
	if whenCount == 0 {
		return nil, p.errorf("MERGE statement requires at least one WHEN clause")
	}
	return &ParsedStmt{Kind: StmtMerge, Target: target, Source: inserted, Replaced: replaced, Matching: matching, SchemaEvolution: p.schemaEvolution, Loc: p.from(start)}, nil
}

// isNotAt reports whether the token at offset is MERGE's errorCapturingNot
// (SqlBaseParser.g4:1127): NOT or !, which Spark v4.0.5 takes in WHEN NOT
// MATCHED (see isErrorCapturingNot).
func (p *Parser) isNotAt(offset int) bool {
	return p.peek(offset).Kind == kwNOT || p.peek(offset).Kind == tokBang
}

func (p *Parser) parseMatchedAction() error {
	if p.match(kwDELETE) {
		return nil
	}
	if _, err := p.expect(kwUPDATE); err != nil {
		return err
	}
	if _, err := p.expect(kwSET); err != nil {
		return err
	}
	if p.match(tokAsterisk) {
		return p.parseOptionalStarExcept()
	}
	return p.parseAssignmentList()
}

// parseOptionalStarExcept parses the EXCEPT (columns) that may follow the *
// of UPDATE SET * and INSERT * (delta-merge-into).
func (p *Parser) parseOptionalStarExcept() error {
	if p.cur().Kind != kwEXCEPT {
		return nil
	}
	_, err := p.parseExceptClause()
	return err
}

func (p *Parser) parseNotMatchedAction() error {
	if _, err := p.expect(kwINSERT); err != nil {
		return err
	}
	if p.match(tokAsterisk) {
		return p.parseOptionalStarExcept()
	}
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	colCount := 0
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	colCount++
	for p.match(tokComma) {
		if _, err := p.parseMultipartIdentifier(); err != nil {
			return err
		}
		colCount++
	}
	if _, err := p.expect(tokRParen); err != nil {
		return err
	}
	if _, err := p.expect(kwVALUES); err != nil {
		return err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	valCount := 0
	if _, err := p.parseExpression(); err != nil {
		return err
	}
	valCount++
	for p.match(tokComma) {
		if _, err := p.parseExpression(); err != nil {
			return err
		}
		valCount++
	}
	if _, err := p.expect(tokRParen); err != nil {
		return err
	}
	if colCount != valCount {
		return p.errorf("MERGE INSERT column count (%d) does not match value count (%d)", colCount, valCount)
	}
	return nil
}

func (p *Parser) parseNotMatchedBySourceAction() error {
	if p.match(kwDELETE) {
		return nil
	}
	if _, err := p.expect(kwUPDATE); err != nil {
		return err
	}
	if _, err := p.expect(kwSET); err != nil {
		return err
	}
	return p.parseAssignmentList()
}

func (p *Parser) parseLoadData() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwLOAD); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwDATA); err != nil {
		return nil, err
	}
	p.match(kwLOCAL)
	if _, err := p.expect(kwINPATH); err != nil {
		return nil, err
	}
	if err := p.parseStringLit(); err != nil {
		return nil, err
	}
	p.match(kwOVERWRITE)
	if _, err := p.expect(kwINTO); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	target, err := p.parseNamedTable()
	if err != nil {
		return nil, err
	}
	if p.cur().Kind == kwPARTITION {
		if err := p.parsePartitionSpec(true); err != nil {
			return nil, err
		}
	}
	return &ParsedStmt{Kind: StmtLoadData, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseTruncateTable() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwTRUNCATE); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	target, err := p.parseNamedTable()
	if err != nil {
		return nil, err
	}
	if p.cur().Kind == kwPARTITION {
		if err := p.parsePartitionSpec(true); err != nil {
			return nil, err
		}
	}
	return &ParsedStmt{Kind: StmtTruncate, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}
