package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// The data metric functions of a table or a view
//
//	https://docs.snowflake.com/en/sql-reference/sql/alter-table
// ---------------------------------------------------------------------------

// parseDataMetricAction reads what follows ADD, DROP or MODIFY, which is kind:
//
//	DATA METRIC FUNCTION <metric> ON ( <args> ) [ <options> ] [ , <metric> ON ( <args> ) ... ]
//
// The properties of an added metric end the list.
func (p *Parser) parseDataMetricAction(kind ast.DataMetricActionKind) (*ast.DataMetricAction, error) {
	act := &ast.DataMetricAction{Kind: kind, Loc: ast.Loc{Start: p.cur.Loc.Start}}
	if err := p.expectWords("DATA", "METRIC", "FUNCTION"); err != nil {
		return nil, err
	}
	for {
		f := &ast.DataMetricFunctionClause{Loc: ast.Loc{Start: p.cur.Loc.Start}}
		var err error
		if f.Name, err = p.parseObjectName(); err != nil {
			return nil, err
		}
		if err := p.parseDataMetricArgs(f); err != nil {
			return nil, err
		}
		switch kind {
		case ast.DataMetricAdd:
			err = p.parseDataMetricOptions(f)
		case ast.DataMetricModify:
			err = p.parseDataMetricChange(f)
		}
		if err != nil {
			return nil, err
		}
		f.Loc.End = p.prev.Loc.End
		act.Functions = append(act.Functions, f)
		if len(f.Options) > 0 || !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	act.Loc.End = p.prev.Loc.End
	return act, nil
}

// parseDataMetricArgs reads
//
//	ON ( [ <col> [ , ... ] ] [ , TABLE ( <table> ( <col> [ , ... ] ) ) | , <col> -> <expr> ] )
//
// where the arrow gives the metric its condition, as in ACCEPTED_VALUES ON (a, a -> a > 0).
//
// https://docs.snowflake.com/en/sql-reference/functions/dmf_accepted_values
func (p *Parser) parseDataMetricArgs(f *ast.DataMetricFunctionClause) error {
	if _, err := p.expect(kwON); err != nil {
		return err
	}
	if _, err := p.expect('('); err != nil {
		return err
	}
	if _, ok := p.match(')'); ok {
		return nil
	}
	for {
		col, err := p.parseIdent()
		if err != nil {
			return err
		}
		if p.curIs(tokArrow) && len(f.Columns) > 0 {
			p.advance() // consume '->'
			if f.Condition, err = p.parseExpr(); err != nil {
				return err
			}
			break // the condition ends the list
		}
		f.Columns = append(f.Columns, col)
		if _, ok := p.match(','); !ok {
			break
		}
		if !p.curIs(kwTABLE) {
			continue
		}
		p.advance() // consume TABLE
		if _, err := p.expect('('); err != nil {
			return err
		}
		if f.RefTable, err = p.parseObjectName(); err != nil {
			return err
		}
		if f.RefColumns, err = p.parseIdentListInParens(); err != nil {
			return err
		}
		if _, err := p.expect(')'); err != nil {
			return err
		}
		break // the other table ends the list
	}
	_, err := p.expect(')')
	return err
}

// parseDataMetricOptions reads the options of an added metric, in the order the
// server takes them:
//
//	[ WITHIN GROUP ( <col> [ , ... ] ) [ GROUP LIMIT <n> ] ]
//	[ FILTER ( <expr> ) ]
//	[ EXECUTE AS ROLE <role> ]
//	[ EXPECTATION <name> ( <expr> ) [ , ... ] ]
//	[ <properties> ]
//
// where a property is ANOMALY_DETECTION, SENSITIVITY, DATA_QUALITY_NOTIFICATION or a
// schema's EXCLUDE_TABLE_TYPES.
func (p *Parser) parseDataMetricOptions(f *ast.DataMetricFunctionClause) error {
	var err error
	if p.acceptWords("WITHIN", "GROUP") {
		if f.WithinGroup, err = p.parseIdentListInParens(); err != nil {
			return err
		}
		if p.acceptWords("GROUP", "LIMIT") {
			n, err := p.expect(tokInt)
			if err != nil {
				return err
			}
			f.GroupLimit = &n.Ival
		}
	}
	if p.curWord("FILTER") {
		if err := p.parseDataMetricFilter(f, false); err != nil {
			return err
		}
	}
	if p.acceptWords("EXECUTE", "AS", "ROLE") {
		if f.ExecuteAs, err = p.parseIdent(); err != nil {
			return err
		}
	}
	if p.acceptWords("EXPECTATION") {
		if err := p.parseDataMetricExpectations(f, true); err != nil {
			return err
		}
	}
	return p.parseDataMetricProperties(f)
}

// parseDataMetricProperties reads the few properties a metric has.
func (p *Parser) parseDataMetricProperties(f *ast.DataMetricFunctionClause) error {
	for p.curWord("ANOMALY_DETECTION") || p.curWord("SENSITIVITY") || p.curWord("DATA_QUALITY_NOTIFICATION") ||
		p.curWord("EXCLUDE_TABLE_TYPES") {
		if !p.startsProperty() {
			return p.syntaxErrorAtCur()
		}
		opt, err := p.parseProperty()
		if err != nil {
			return err
		}
		f.Options = append(f.Options, opt)
		p.acceptPropertyComma()
	}
	return nil
}

// parseDataMetricChange reads what MODIFY changes in a metric:
//
//	SUSPEND | RESUME
//	{ ADD | MODIFY } EXPECTATION <name> ( <expr> ) [ , ... ]
//	DROP EXPECTATION <name> [ , ... ]
//	FILTER ( [ <expr> ] )
//	SET <properties>
func (p *Parser) parseDataMetricChange(f *ast.DataMetricFunctionClause) error {
	var err error
	switch {
	case p.acceptWords("SUSPEND"):
		f.Modify = ast.DataMetricModifySuspend
	case p.acceptWords("RESUME"):
		f.Modify = ast.DataMetricModifyResume
	case p.acceptWords("ADD", "EXPECTATION"):
		f.Modify = ast.DataMetricModifyAddExpectation
		err = p.parseDataMetricExpectations(f, true)
	case p.acceptWords("MODIFY", "EXPECTATION"):
		f.Modify = ast.DataMetricModifyModifyExpectation
		err = p.parseDataMetricExpectations(f, true)
	case p.acceptWords("DROP", "EXPECTATION"):
		f.Modify = ast.DataMetricModifyDropExpectation
		err = p.parseDataMetricExpectations(f, false)
	case p.curWord("FILTER"):
		f.Modify = ast.DataMetricModifyFilter
		err = p.parseDataMetricFilter(f, true)
	case p.acceptWords("SET"):
		f.Modify = ast.DataMetricModifySet
		if err = p.parseDataMetricProperties(f); err == nil && len(f.Options) == 0 {
			return p.syntaxErrorAtCur()
		}
	default:
		return p.syntaxErrorAtCur()
	}
	return err
}

// parseDataMetricFilter reads FILTER ( <expr> ), or with mayBeEmpty FILTER ( ),
// which removes the filter.
func (p *Parser) parseDataMetricFilter(f *ast.DataMetricFunctionClause, mayBeEmpty bool) error {
	p.advance() // consume FILTER
	f.HasFilter = true
	var err error
	if mayBeEmpty && p.curIs('(') && p.nextIs(')') {
		p.advance() // consume '('
		p.advance() // consume ')'
		return nil
	}
	f.Filter, err = p.parseParenCondition()
	return err
}

// parseDataMetricExpectations reads <name> ( <expr> ) [ , ... ], or the names
// alone. A comma before `<metric> ON` stays unread.
func (p *Parser) parseDataMetricExpectations(f *ast.DataMetricFunctionClause, withExpr bool) error {
	for {
		exp := &ast.DataMetricExpectation{Loc: ast.Loc{Start: p.cur.Loc.Start}}
		var err error
		if exp.Name, err = p.parseIdent(); err != nil {
			return err
		}
		if withExpr {
			if exp.Expr, err = p.parseParenCondition(); err != nil {
				return err
			}
		}
		exp.Loc.End = p.prev.Loc.End
		f.Expectations = append(f.Expectations, exp)
		if !p.curIs(',') || p.commaStartsDataMetric() {
			return nil
		}
		p.advance() // consume ','
	}
}

// commaStartsDataMetric reports whether `, <metric> ON` begins at cur.
func (p *Parser) commaStartsDataMetric() bool {
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume ','
	_, err := p.parseObjectName()
	return err == nil && p.curIs(kwON)
}
