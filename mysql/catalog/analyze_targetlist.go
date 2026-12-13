package catalog

import (
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/deparse"
)

// analyzeTargetList processes the SELECT list, populating q.TargetList.
func analyzeTargetList(c *Catalog, targetList []nodes.ExprNode, q *Query, scope *analyzerScope) error {
	resNo := 1
	for _, item := range targetList {
		entries, err := analyzeTargetEntry(c, item, q, scope, &resNo)
		if err != nil {
			return err
		}
		q.TargetList = append(q.TargetList, entries...)
		for _, te := range entries {
			scope.addSelectAlias(te.ResName, te.Expr)
		}
	}
	return nil
}

// analyzeTargetEntry processes one item from the SELECT list. It may return
// multiple TargetEntryQ values when expanding star expressions.
func analyzeTargetEntry(c *Catalog, item nodes.ExprNode, q *Query, scope *analyzerScope, resNo *int) ([]*TargetEntryQ, error) {
	switch n := item.(type) {
	case *nodes.ResTarget:
		// Aliased (or wrapped) expression: SELECT expr AS alias
		analyzed, err := analyzeExpr(c, n.Val, scope)
		if err != nil {
			return nil, err
		}
		name := n.Name
		if name == "" {
			name = deriveColumnName(n.Val, analyzed, *resNo, scope.source)
		}
		te := &TargetEntryQ{
			Expr:    analyzed,
			ResNo:   *resNo,
			ResName: name,
		}
		fillProvenance(te, q)
		*resNo++
		return []*TargetEntryQ{te}, nil

	case *nodes.StarExpr:
		// SELECT *
		return expandStar("", "", q, scope, resNo)

	case *nodes.ColumnRef:
		if n.Star {
			// SELECT t.* or SELECT db.t.*
			return expandStar(n.Schema, n.Table, q, scope, resNo)
		}
		// Bare column reference: SELECT col
		analyzed, err := analyzeExpr(c, item, scope)
		if err != nil {
			return nil, err
		}
		te := &TargetEntryQ{
			Expr:    analyzed,
			ResNo:   *resNo,
			ResName: deriveColumnName(item, analyzed, *resNo, scope.source),
		}
		fillProvenance(te, q)
		*resNo++
		return []*TargetEntryQ{te}, nil

	default:
		// Bare expression (literal, function call, etc.)
		analyzed, err := analyzeExpr(c, item, scope)
		if err != nil {
			return nil, err
		}
		te := &TargetEntryQ{
			Expr:    analyzed,
			ResNo:   *resNo,
			ResName: deriveColumnName(item, analyzed, *resNo, scope.source),
		}
		fillProvenance(te, q)
		*resNo++
		return []*TargetEntryQ{te}, nil
	}
}

// expandStar expands a star expression (SELECT *, SELECT t.*, or SELECT db.t.*)
// into individual TargetEntryQ values.
func expandStar(schemaName, tableName string, q *Query, scope *analyzerScope, resNo *int) ([]*TargetEntryQ, error) {
	var result []*TargetEntryQ

	if tableName == "" {
		star := starExpander{q: q, scope: scope, resNo: resNo, listed: make(map[string]bool)}
		for _, node := range q.JoinTree.FromList {
			star.expand(node, false, nil)
		}
		result = star.result
	} else {
		// SELECT t.* / SELECT db.t.* — expand the columns of the named table,
		// including columns coalesced by USING/NATURAL (MySQL keeps every
		// column of the named table for qualified stars).
		idx := -1
		if schemaName != "" {
			entries := scope.base.AllEntries()
			for i, e := range entries {
				if i < len(scope.dbNames) && toLower(scope.dbNames[i]) == toLower(schemaName) && toLower(e.Name) == toLower(tableName) {
					idx = i
					break
				}
			}
		} else {
			idx = scope.entryIndex(toLower(tableName))
		}
		if idx >= 0 {
			result = expandScopeEntry(scope.entry(idx), q, resNo)
		} else {
			name := tableName
			if schemaName != "" {
				name = schemaName + "." + tableName
			}
			return nil, &Error{
				Code:     ErrUnknownTable,
				SQLState: sqlState(ErrUnknownTable),
				Message:  fmt.Sprintf("Unknown table '%s'", name),
			}
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no columns found for star expansion")
	}
	return result, nil
}

// starExpander lists the columns of SELECT * in MySQL's order, the order
// in which mysql/deparse's fromScope names them.
type starExpander struct {
	q     *Query
	scope *analyzerScope
	resNo *int
	// listed holds the lowered names of the columns that the joins enclosing
	// the node being expanded join on, which they have listed.
	listed map[string]bool
	// invisible is set while the columns that the outermost NATURAL or USING
	// join names in USING are listed, the only ones listed when INVISIBLE.
	invisible bool
	result    []*TargetEntryQ
}

// expand appends the columns of a FROM item, or only the named ones. A NATURAL
// or USING join lists the columns it joins on first, once, in the order its
// first input lists them, then the rest of its first input and of its second.
// A RIGHT join that is a NATURAL or USING join, or lies within one's inputs,
// lists its right input first. An INVISIBLE column is listed only where the
// outermost such join names it in USING.
//
// merged is set within the inputs of a NATURAL or USING join.
func (s *starExpander) expand(node JoinNode, merged bool, only []string) {
	switch n := node.(type) {
	case *RangeTableRefQ:
		entry, ok := s.scope.entryOfRTE(n.RTIndex)
		if !ok {
			return
		}
		e := s.scope.entry(entry)
		for i, col := range e.columns {
			name := strings.ToLower(col.Name)
			if s.listed[name] || only != nil && !slices.Contains(only, name) || col.Invisible && !s.invisible {
				continue
			}
			s.result = append(s.result, newStarTarget(e, i, s.q, s.resNo))
		}
	case *JoinExprNodeQ:
		first, second := n.Left, n.Right
		outermost := !merged
		merged = merged || n.Natural || len(n.UsingClause) > 0
		if merged && n.JoinType == JoinRight {
			first, second = second, first
		}
		var keys []string
		for _, col := range n.UsingClause {
			name := strings.ToLower(col)
			if !s.listed[name] && (only == nil || slices.Contains(only, name)) {
				keys = append(keys, name)
			}
		}
		if len(keys) > 0 {
			invisible := s.invisible
			s.invisible = invisible || outermost && !n.Natural
			s.expand(first, merged, keys)
			s.invisible = invisible
			if len(keys) == len(only) {
				return
			}
			for _, name := range keys {
				s.listed[name] = true
			}
		}
		s.expand(first, merged, only)
		s.expand(second, merged, only)
		for _, name := range keys {
			delete(s.listed, name)
		}
	}
}

// expandScopeEntry expands a qualified star: every column of one scope entry,
// those a NATURAL or USING join joins on included, but no INVISIBLE one.
func expandScopeEntry(e scopeEntry, q *Query, resNo *int) []*TargetEntryQ {
	var result []*TargetEntryQ
	for i, col := range e.columns {
		if !col.Invisible {
			result = append(result, newStarTarget(e, i, q, resNo))
		}
	}
	return result
}

// newStarTarget returns the target entry of column i of a scope entry.
func newStarTarget(e scopeEntry, i int, q *Query, resNo *int) *TargetEntryQ {
	rte := q.RangeTable[e.rteIdx]
	te := &TargetEntryQ{
		Expr: &VarExprQ{
			RangeIdx: e.rteIdx,
			AttNum:   i + 1,
		},
		ResNo:        *resNo,
		ResName:      e.columns[i].Name,
		ResOrigDB:    rte.DBName,
		ResOrigTable: rte.TableName,
		ResOrigCol:   e.columns[i].Name,
	}
	*resNo++
	return te
}

// deriveColumnName generates the output column name for an unaliased
// expression using MySQL's expression-derived naming rules (source text when
// available, otherwise rebuilt from the AST). position is the 1-based
// select-item position, used for MySQL's positional Name_exp_N fallback.
func deriveColumnName(astNode nodes.ExprNode, _ AnalyzedExpr, position int, source string) string {
	return deparse.AutoName(source, astNode, position)
}

// fillProvenance sets ResOrigDB/Table/Col when the expression is a VarExprQ.
func fillProvenance(te *TargetEntryQ, q *Query) {
	v, ok := te.Expr.(*VarExprQ)
	if !ok {
		return
	}
	if v.RangeIdx < 0 || v.RangeIdx >= len(q.RangeTable) {
		return
	}
	rte := q.RangeTable[v.RangeIdx]
	te.ResOrigDB = rte.DBName
	te.ResOrigTable = rte.TableName
	if v.AttNum >= 1 && v.AttNum <= len(rte.ColNames) {
		te.ResOrigCol = rte.ColNames[v.AttNum-1]
	}
}
