// Package parser - merge.go implements T-SQL MERGE statement parsing.
package parser

import (
	"reflect"

	nodes "github.com/bytebase/omni/mssql/ast"
)

// parseMergeStmt parses a MERGE statement.
//
// BNF: mssql/parser/bnf/merge-transact-sql.bnf
//
//	[ WITH <common_table_expression> [,...n] ]
//	MERGE
//	    [ TOP ( expression ) [ PERCENT ] ]
//	    [ INTO ] <target_table> [ WITH ( <merge_hint> ) ] [ [ AS ] table_alias ]
//	    USING <table_source> [ [ AS ] table_alias ]
//	    ON <merge_search_condition>
//	    [ WHEN MATCHED [ AND <clause_search_condition> ]
//	        THEN <merge_matched> ] [ ...n ]
//	    [ WHEN NOT MATCHED [ BY TARGET ] [ AND <clause_search_condition> ]
//	        THEN <merge_not_matched> ]
//	    [ WHEN NOT MATCHED BY SOURCE [ AND <clause_search_condition> ]
//	        THEN <merge_matched> ] [ ...n ]
//	    [ <output_clause> ]
//	    [ OPTION ( <query_hint> [ ,...n ] ) ]
//	;
//
//	<merge_matched>::= { UPDATE SET <set_clause> | DELETE }
//	<merge_not_matched>::= { INSERT [ ( column_list ) ] { VALUES ( values_list ) | DEFAULT VALUES } }
func (p *Parser) parseMergeStmt() (*nodes.MergeStmt, error) {
	loc := p.pos()
	p.advance() // consume MERGE

	stmt := &nodes.MergeStmt{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	// Optional TOP
	if p.cur.Type == kwTOP {
		top, err := p.parseTopClause(true)
		if err != nil {
			return nil, err
		}
		stmt.Top = top
	}

	// Optional INTO
	p.match(kwINTO)

	// Completion: after MERGE [INTO] → table_ref
	if p.collectMode() {
		p.addRuleCandidate("table_ref")
		return nil, errCollecting
	}

	// Target table or @table_variable
	if p.cur.Type == tokVARIABLE {
		tv := p.parseVariableDmlTarget()
		// MERGE allows alias after the target even for variable targets
		// (SqlScriptDOM mergeSpecification parses alias separately from dmlTarget).
		alias, err := p.parseMergeTargetAlias()
		if err != nil {
			return nil, err
		}
		if alias != "" {
			tv.Alias = alias
			tv.Loc.End = p.prevEnd()
		}
		stmt.Target = tv
	} else {
		target, err := p.parseTableRef()
		if err != nil {
			return nil, err
		}
		if target == nil {
			return nil, p.newParseError(p.cur.Loc, "expected target table after MERGE")
		}
		stmt.Target = target

		// Optional WITH ( <merge_hint> ) on target — only allowed on named tables.
		if p.cur.Type == kwWITH && p.peekNext().Type == '(' {
			hints, err := p.parseTableHints()
			if err != nil {
				return nil, err
			}
			target.Hints = hints
			target.Loc.End = p.prevEnd()
		}

		alias, err := p.parseMergeTargetAlias()
		if err != nil {
			return nil, err
		}
		if alias != "" {
			target.Alias = alias
			target.Loc.End = p.prevEnd()
		}
	}

	// USING source. The source parses its own alias.
	// Completion: after the target → USING
	if p.collectMode() {
		p.addTokenCandidate(kwUSING)
		return nil, errCollecting
	}
	if _, err := p.expect(kwUSING); err != nil {
		return nil, err
	}
	// Completion: after USING → table_ref
	if p.collectMode() {
		p.addRuleCandidate("table_ref")
		return nil, errCollecting
	}
	source, err := p.parseTableSource()
	if err != nil {
		return nil, err
	}
	if source == nil {
		return nil, p.newParseError(p.cur.Loc, "expected source table after USING")
	}
	stmt.Source = source

	// ON condition
	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	// Completion: after ON in MERGE → columnref
	if p.collectMode() {
		p.addRuleCandidate("columnref")
		p.addRuleCandidate("func_name")
		return nil, errCollecting
	}
	// MERGE's ON predicate is a search condition, so its AND and OR are read
	// here as they are in a WHERE: MERGE a USING b ON a.x = b.x AND a.y = b.y
	// ... is accepted (measured).
	p.enterSearchCondition()
	cond, err := p.parseExpr()
	p.leaveSearchCondition()
	if err != nil {
		return nil, err
	}
	if cond == nil {
		return nil, p.newParseError(p.cur.Loc, "expected condition after ON")
	}
	stmt.OnCondition = cond

	// WHEN clauses
	var whenClauses []nodes.Node
	for p.cur.Type == kwWHEN {
		wc, err := p.parseMergeWhenClause()
		if err != nil {
			return nil, err
		}
		// Each kind of clause takes each action once (Msg 10714, measured,
		// compat.tsv).
		for _, item := range whenClauses {
			given := item.(*nodes.MergeWhenClause)
			if given.Matched == wc.Matched && given.ByTarget == wc.ByTarget && reflect.TypeOf(given.Action) == reflect.TypeOf(wc.Action) {
				return nil, p.newParseError(nodes.NodeLoc(wc.Action).Start, "a MERGE repeats an action for rows matched alike")
			}
		}
		whenClauses = append(whenClauses, wc)
	}
	// SQL Server requires at least one WHEN clause.
	if len(whenClauses) == 0 {
		return nil, p.unexpectedToken()
	}
	stmt.WhenClauses = &nodes.List{Items: whenClauses}

	// OUTPUT clause
	if p.cur.Type == kwOUTPUT {
		oc, err := p.parseOutputClause()
		if err != nil {
			return nil, err
		}
		stmt.OutputClause = oc
	}

	// OPTION clause
	if p.cur.Type == kwOPTION {
		oc, err := p.parseOptionClause()
		if err != nil {
			return nil, err
		}
		stmt.OptionClause = oc
	}

	// SQL Server requires a semicolon after MERGE wherever it stands, even
	// under SET PARSEONLY ON: "A MERGE statement must be terminated by a
	// semi-colon (;)". The semicolon is left for the caller, which skips it
	// like any other. Completion is unaffected: Collect moves on to the next
	// statement after an error.
	if p.cur.Type != ';' {
		return nil, p.newParseError(p.cur.Loc, "A MERGE statement must be terminated by a semi-colon (;)")
	}

	stmt.Loc.End = p.prevEnd()
	return stmt, nil
}

// parseMergeTargetAlias parses the optional alias of a MERGE target. USING
// ends the target: SQL Server takes neither a bare USING nor AS USING as the
// alias, only a delimited [USING].
func (p *Parser) parseMergeTargetAlias() (string, error) {
	if p.cur.Type == kwUSING {
		return "", nil
	}
	if p.cur.Type == kwAS && p.peekNext().Type == kwUSING {
		p.advance() // consume AS
		return "", p.unexpectedToken()
	}
	return p.parseOptionalAlias(), nil
}

// parseMergeWhenClause parses a single WHEN clause in MERGE.
//
//	WHEN MATCHED [ AND <clause_search_condition> ] THEN <merge_matched>
//	WHEN NOT MATCHED [ BY TARGET ] [ AND <clause_search_condition> ] THEN <merge_not_matched>
//	WHEN NOT MATCHED BY SOURCE [ AND <clause_search_condition> ] THEN <merge_matched>
func (p *Parser) parseMergeWhenClause() (*nodes.MergeWhenClause, error) {
	loc := p.pos()
	p.advance() // consume WHEN

	// Completion: after WHEN → MATCHED, NOT
	if p.collectMode() {
		p.addRuleCandidate("matched_keyword")
		p.addTokenCandidate(kwNOT)
		return nil, errCollecting
	}

	wc := &nodes.MergeWhenClause{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	_, not := p.match(kwNOT)
	if _, err := p.expect(kwMATCHED); err != nil {
		return nil, err
	}
	wc.Matched = !not
	if not {
		wc.ByTarget = true // NOT MATCHED alone is BY TARGET
		if _, ok := p.match(kwBY); ok {
			wc.ByTarget = p.cur.Type == kwTARGET
			if !wc.ByTarget && p.cur.Type != kwSOURCE {
				return nil, p.syntaxErrorAtCur()
			}
			p.advance()
		}
	}

	// Optional AND condition
	if _, ok := p.match(kwAND); ok {
		p.enterSearchCondition()
		cond, err := p.parseExpr()
		p.leaveSearchCondition()
		if err != nil {
			return nil, err
		}
		if cond == nil {
			return nil, p.unexpectedToken()
		}
		wc.Condition = cond
	}

	if _, err := p.expect(kwTHEN); err != nil {
		return nil, err
	}

	// Completion: after THEN → action keywords based on match type
	if p.collectMode() {
		if wc.Matched {
			// WHEN MATCHED THEN → UPDATE, DELETE
			p.addTokenCandidate(kwUPDATE)
			p.addTokenCandidate(kwDELETE)
		} else {
			// WHEN NOT MATCHED THEN → INSERT
			p.addTokenCandidate(kwINSERT)
		}
		return nil, errCollecting
	}

	// Action: INSERT for a source row without a target row, UPDATE SET or
	// DELETE for the others (Msg 10710 and 10711, measured, compat.tsv).
	inserts := !wc.Matched && wc.ByTarget
	switch {
	case p.cur.Type == kwUPDATE && !inserts:
		actionLoc := p.pos()
		p.advance() // consume UPDATE
		if _, err := p.expect(kwSET); err != nil {
			return nil, err
		}
		setList, err := p.parseSetClauseList()
		if err != nil {
			return nil, err
		}
		wc.Action = &nodes.MergeUpdateAction{
			SetClause: setList,
			Loc:       nodes.Loc{Start: actionLoc, End: p.prevEnd()},
		}
	case p.cur.Type == kwDELETE && !inserts:
		delLoc := p.pos()
		p.advance() // consume DELETE
		wc.Action = &nodes.MergeDeleteAction{
			Loc: nodes.Loc{Start: delLoc, End: p.prevEnd()},
		}
	case p.cur.Type == kwINSERT && inserts:
		action, err := p.parseMergeInsertAction()
		if err != nil {
			return nil, err
		}
		wc.Action = action
	default:
		return nil, p.syntaxErrorAtCur()
	}

	wc.Loc.End = p.prevEnd()
	return wc, nil
}

// parseMergeInsertAction parses INSERT [(cols)] { VALUES (...) | DEFAULT VALUES } in a MERGE WHEN clause.
//
//	INSERT [ ( column_list ) ] { VALUES ( values_list ) | DEFAULT VALUES }
func (p *Parser) parseMergeInsertAction() (*nodes.MergeInsertAction, error) {
	loc := p.pos()
	p.advance() // consume INSERT

	action := &nodes.MergeInsertAction{
		Loc: nodes.Loc{Start: loc, End: -1},
	}

	// Optional column list
	if p.cur.Type == '(' {
		p.advance()
		cols, err := p.parseCommaList(')', commaListStrict, func() (nodes.Node, error) {
			return p.parseInsertColumnName()
		})
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		action.Cols = &nodes.List{Items: cols}
	}

	// DEFAULT VALUES or VALUES (...), one of which SQL Server requires: INSERT
	// and INSERT (a) alone are Msg 102 (measured, compat.tsv).
	if _, ok := p.match(kwDEFAULT); ok {
		if _, err := p.expect(kwVALUES); err != nil {
			return nil, err
		}
		action.DefaultValues = true
	} else {
		if _, err := p.expect(kwVALUES); err != nil {
			return nil, err
		}
		if _, err := p.expect('('); err != nil {
			return nil, err
		}
		vals, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		action.Values = vals
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}

	action.Loc.End = p.prevEnd()
	return action, nil
}
