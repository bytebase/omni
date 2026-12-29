package parser

import (
	nodes "github.com/bytebase/omni/oracle/ast"
)

// This file reads a derived analytic view: the inline analytic view in a
// FROM clause and the subav_factoring_clause of a WITH clause. Both take a
// sub_av_clause, which names a persistent analytic view and the hierarchies,
// filters and measures the query reads of it.
//
// BNF: oracle/parser/bnf/SELECT.bnf (sub_av_clause, hierarchies_clause,
// filter_clauses, add_meas_clause, inline_analytic_view,
// subav_factoring_clause),
// https://docs.oracle.com/en/database/oracle/oracle-database/26/sqlrf/SELECT.html
//
// The pinned Oracle 23.26.3 reads the clause as the page's diagrams draw it
// and the page's examples write it: sub_av_clause starts at USING, and
// ANALYTIC VIEW opens the inline view and the WITH element, not the clause.
// SELECT * FROM ANALYTIC VIEW(ANALYTIC VIEW USING a) is ORA-02000, "missing
// USING keyword", at the token inside the parens (byte 28), while
// ANALYTIC VIEW(USING a) is read and its name resolved (ORA-18307), and
// WITH a ANALYTIC VIEW AS(USING a) is read too (ORA-18385 there, a check of
// the parsed statement).

// isInlineAnalyticViewAhead reports whether the tokens at the cursor open a
// derived analytic view: ANALYTIC VIEW, which no table reference starts
// with.
func (p *Parser) isInlineAnalyticViewAhead() bool {
	return p.isKeywordStr("ANALYTIC") && p.peekNext().Type == kwVIEW
}

// parseInlineAnalyticViewRef reads ANALYTIC VIEW ( sub_av_clause ) with its
// optional alias.
//
//	inline_analytic_view:
//	    ANALYTIC VIEW ( sub_av_clause ) [ inline_av_alias ]
func (p *Parser) parseInlineAnalyticViewRef(start int) (nodes.TableExpr, error) {
	p.advance() // consume ANALYTIC
	p.advance() // consume VIEW
	if p.cur.Type != '(' {
		return nil, p.syntaxErrorAtCur()
	}
	p.advance() // consume (

	clause, err := p.parseSubAVClause()
	if err != nil {
		return nil, err
	}
	if err := p.anExpect(')'); err != nil {
		return nil, err
	}

	ref := &nodes.InlineAnalyticView{
		Clause: clause,
		Loc:    nodes.Loc{Start: start},
	}
	parseAlias := func() error {
		switch {
		case p.cur.Type == kwAS && p.peekNext().Type != kwOF:
			p.advance()
			var err error
			ref.Alias, err = p.parseAlias()
			return err
		case p.cur.Type == kwSAMPLE && ref.Sample == nil && !p.dmlFromClause && !p.isSelectSampleClauseAhead():
			var err error
			ref.Alias, err = p.parseAlias()
			return err
		case p.isTableAliasCandidate():
			var err error
			ref.Alias, err = p.parseAlias()
			return err
		}
		return nil
	}
	// inline_analytic_view carries [ inline_av_alias ] of its own, and
	// table_reference carries [ t_alias ] after query_table_expression's
	// suffixes; at most one alias stands on the reference.
	if err := parseAlias(); err != nil {
		return nil, err
	}
	if p.cur.Type == kwVERSIONS || (p.cur.Type == kwAS && p.peekNext().Type == kwOF) {
		if ref.Flashback, err = p.parseFlashbackClause(); err != nil {
			return nil, err
		}
	}
	if p.cur.Type == kwSAMPLE && p.dmlFromClause {
		return nil, p.syntaxErrorAtCur()
	}
	if p.cur.Type == kwSAMPLE && p.isSelectSampleClauseAhead() {
		if ref.Sample, err = p.parseSampleClause(); err != nil {
			return nil, err
		}
	}
	if p.pivotClauseAhead() || p.unpivotClauseAhead() {
		ref.Loc.End = p.prev.End
		return p.parsePivotSuffix(ref)
	}
	if p.isIdentLikeStr("MATCH_RECOGNIZE") {
		mrTok := p.cur
		hasParen := p.peekNext().Type == '('
		ref.Loc.End = p.prev.End
		mrRef, err := p.parseMatchRecognize(ref.Loc.Start)
		if err != nil {
			return nil, err
		}
		if p.dmlFromClause && hasParen {
			p.engineCrash = mrTok.Loc
			return nil, p.syntaxErrorAtTok(mrTok)
		}
		if mrClause, ok := mrRef.(*nodes.MatchRecognizeClause); ok {
			mrClause.Source = ref
			return p.parsePivotSuffix(mrRef)
		}
	}
	if ref.Alias == nil {
		if err := parseAlias(); err != nil {
			return nil, err
		}
	}
	ref.Loc.End = p.prev.End
	return p.parsePivotSuffix(ref)
}

// parseSubAVClause reads a sub_av_clause, the clause in an inline analytic
// view's parentheses and in a WITH subav_factoring_clause.
//
//	sub_av_clause:
//	    USING [ schema. ] base_av_name
//	    [ hierarchies_clause ]
//	    [ filter_clauses ]
//	    [ add_meas_clause ]
func (p *Parser) parseSubAVClause() (*nodes.SubAVClause, error) {
	start := p.pos()
	clause := &nodes.SubAVClause{Loc: nodes.Loc{Start: start}}

	if err := p.anExpect(kwUSING); err != nil {
		return nil, err
	}
	var err error
	if clause.Using, err = p.anParseObjectName(); err != nil {
		return nil, err
	}

	if p.isKeywordStr("HIERARCHIES") {
		if err := p.parseSubAVHierarchies(clause); err != nil {
			return nil, err
		}
	}
	if p.isKeywordStr("FILTER") {
		if err := p.parseSubAVFilters(clause); err != nil {
			return nil, err
		}
	}
	if p.isKeywordStr("ADD") {
		if err := p.parseSubAVAddMeasures(clause); err != nil {
			return nil, err
		}
	}

	clause.Loc.End = p.prev.End
	return clause, nil
}

// parseSubAVHierarchies reads hierarchies_clause, whose list the page draws
// as entirely optional:
//
//	HIERARCHIES ( [ [ attr_dim_alias. ] hier_alias [, hier_alias ]... ] )
func (p *Parser) parseSubAVHierarchies(clause *nodes.SubAVClause) error {
	optStart := p.pos()
	p.advance() // consume HIERARCHIES
	if err := p.anExpect('('); err != nil {
		return err
	}
	if p.cur.Type != ')' {
		for {
			if _, err := p.anParseDottedName(2); err != nil {
				return err
			}
			if p.cur.Type != ',' {
				break
			}
			p.advance()
		}
	}
	if err := p.anExpect(')'); err != nil {
		return err
	}
	clause.Options = anAppendItems(clause.Options, &nodes.List{Items: []nodes.Node{p.anOption("HIERARCHIES", optStart)}})
	return nil
}

// parseSubAVFilters reads filter_clauses: one FILTER FACT clause around a
// comma-separated list of filter_clause. On the pinned Oracle 23.26.3 each
// filter_clause names one hierarchy (FILTER FACT(a, a TO 1 = 1) is refused
// at the comma, byte 49).
//
//	FILTER FACT ( filter_clause [, filter_clause ]... )
//	filter_clause: [ attr_dim_alias. ] hier_alias TO condition
func (p *Parser) parseSubAVFilters(clause *nodes.SubAVClause) error {
	optStart := p.pos()
	p.advance() // consume FILTER
	if err := p.anExpectWord("FACT"); err != nil {
		return err
	}
	if err := p.anExpect('('); err != nil {
		return err
	}
	var conditions []nodes.Node
	for {
		if _, err := p.anParseDottedName(2); err != nil {
			return err
		}
		if err := p.anExpect(kwTO); err != nil {
			return err
		}
		exprStart := p.pos()
		condition, parseErr := p.parseExpr()
		if parseErr != nil {
			return parseErr
		}
		if p.pos() == exprStart {
			return p.syntaxErrorAtCur()
		}
		conditions = append(conditions, condition)
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}
	if err := p.anExpect(')'); err != nil {
		return err
	}
	option := p.anOption("FILTER FACT", optStart)
	option.Items = &nodes.List{Items: conditions}
	clause.Options = anAppendItems(clause.Options, &nodes.List{Items: []nodes.Node{option}})
	return nil
}

// parseCalculatedMeasureExpr reads a calculated measure's ( expression ).
// An expression this grammar reads is kept, so a consumer that judges calls
// sees them; an analytic_view_expression no page here derives (LAG(sales)
// OVER (HIERARCHY time_hier OFFSET 1)) is read whole as an AnalyticViewExpr.
func (p *Parser) parseCalculatedMeasureExpr() (nodes.ExprNode, error) {
	start := p.pos()
	// A subquery in the second kind of expression is read twice, so the
	// measures inside it keep what the first reading found and where it ended:
	// without that, each level of nesting would double the work.
	if p.measures == nil {
		p.measures = map[int]calculatedMeasure{}
		defer func() { p.measures = nil }()
	} else if m, ok := p.measures[start]; ok {
		// The position alone: how deep the parser is, and what encloses it,
		// are this reading's.
		state := *p
		p.restore(m.after)
		state.cur, state.prev, state.nextBuf, state.hasNext = p.cur, p.prev, p.nextBuf, p.hasNext
		*p = state
		return m.expr, m.err
	}
	snap := p.snapshot()
	expr, err := p.parsePlainMeasureExpr()
	if err != nil {
		p.restore(snap)
		expr, err = p.parseAnalyticViewExpression()
	}
	p.measures[start] = calculatedMeasure{expr: expr, err: err, after: p.snapshot()}
	return expr, err
}

// calculatedMeasure is what parseCalculatedMeasureExpr returned, and where it
// left the parser.
type calculatedMeasure struct {
	expr  nodes.ExprNode
	err   error
	after parseSnapshot
}

// parsePlainMeasureExpr reads ( expression ) of this grammar.
func (p *Parser) parsePlainMeasureExpr() (nodes.ExprNode, error) {
	if err := p.anExpect('('); err != nil {
		return nil, err
	}
	expr, err := p.parseRequiredExpr()
	if err != nil {
		return nil, err
	}
	return expr, p.anExpect(')')
}

// parseSubAVAddMeasures reads add_meas_clause, whose items are cube_meas.
// On the pinned Oracle 23.26.3 an added base measure requires AGGREGATE BY
// after its optional FACT column (ADD MEASURES(a), ADD MEASURES(a FACT a),
// and ADD MEASURES(a SUM) are refused at bytes 50, 57, and 51).
//
//	ADD MEASURES ( cube_meas [, cube_meas ]... )
//	cube_meas: meas_name { [ FACT column_name ] AGGREGATE BY aggr_function | AS ( expression ) }
func (p *Parser) parseSubAVAddMeasures(clause *nodes.SubAVClause) error {
	optStart := p.pos()
	p.advance() // consume ADD
	if err := p.anExpectWord("MEASURES"); err != nil {
		return err
	}
	if err := p.anExpect('('); err != nil {
		return err
	}
	var measures []nodes.Node
	for {
		measureStart := p.pos()
		measure, err := p.anParseName()
		if err != nil {
			return err
		}
		measures = append(measures, &nodes.ResTarget{Name: measure, Loc: nodes.Loc{Start: measureStart, End: p.prev.End}})
		measureTarget := measures[len(measures)-1].(*nodes.ResTarget)
		switch {
		case p.cur.Type == kwAS:
			p.advance()
			if measureTarget.Expr, err = p.parseCalculatedMeasureExpr(); err != nil {
				return err
			}
		default:
			// A base measure aggregates a fact column: the one FACT names,
			// or the one of the measure's own name.
			fact, factLoc := measure, measureTarget.Loc
			if p.isKeywordStr("FACT") {
				p.advance()
				factLoc = nodes.Loc{Start: p.pos()}
				parsed, err := p.anParseName()
				if err != nil {
					return err
				}
				factLoc.End = p.prev.End
				fact = parsed
			}
			measureTarget.Expr = &nodes.ColumnRef{Column: fact, Loc: factLoc}
			if err := p.anExpectWord("AGGREGATE"); err != nil {
				return err
			}
			if err := p.anExpect(kwBY); err != nil {
				return err
			}
			if err := p.skipAnalyticAggrFunction(); err != nil {
				return err
			}
		}
		// The target's range is the whole cube_meas, whichever definition it
		// took.
		measureTarget.Loc.End = p.prev.End
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}
	if err := p.anExpect(')'); err != nil {
		return err
	}
	// Each measure names a column the derived view adds; a calculated one's
	// expression is kept where the grammar reads it, and a base one's fact
	// column as a reference.
	option := p.anOption("ADD MEASURES", optStart)
	option.Items = &nodes.List{Items: measures}
	clause.Options = anAppendItems(clause.Options, &nodes.List{Items: []nodes.Node{option}})
	return nil
}
