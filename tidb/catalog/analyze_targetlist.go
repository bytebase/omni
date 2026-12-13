package catalog

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/tidb/ast"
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
	}
	return nil
}

// analyzeTargetEntry processes one item from the SELECT list. It may return
// multiple TargetEntryQ values when expanding star expressions.
func analyzeTargetEntry(c *Catalog, item nodes.ExprNode, q *Query, scope *analyzerScope, resNo *int) ([]*TargetEntryQ, error) {
	switch n := item.(type) {
	case *nodes.ResTarget:
		// Aliased expression: SELECT expr AS alias
		analyzed, err := analyzeExpr(c, n.Val, scope)
		if err != nil {
			return nil, err
		}
		te := &TargetEntryQ{
			Expr:    analyzed,
			ResNo:   *resNo,
			ResName: n.Name,
		}
		fillProvenance(te, q)
		*resNo++
		return []*TargetEntryQ{te}, nil

	case *nodes.StarExpr:
		// SELECT *
		return expandStar("", q, scope, resNo)

	case *nodes.ColumnRef:
		if n.Star {
			// SELECT t.*
			return expandStar(n.Table, q, scope, resNo)
		}
		// Bare column reference: SELECT col
		analyzed, err := analyzeExpr(c, item, scope)
		if err != nil {
			return nil, err
		}
		te := &TargetEntryQ{
			Expr:    analyzed,
			ResNo:   *resNo,
			ResName: deriveColumnName(item, analyzed),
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
			ResName: deriveColumnName(item, analyzed),
		}
		fillProvenance(te, q)
		*resNo++
		return []*TargetEntryQ{te}, nil
	}
}

// expandStar expands a star expression (SELECT * or SELECT t.*) into
// individual TargetEntryQ values.
func expandStar(tableName string, q *Query, scope *analyzerScope, resNo *int) ([]*TargetEntryQ, error) {
	var result []*TargetEntryQ

	if tableName == "" {
		star := starExpander{q: q, scope: scope, resNo: resNo, listed: make(map[string]bool)}
		for _, node := range q.JoinTree.FromList {
			star.expand(node, nil)
		}
		result = star.result
	} else {
		// SELECT t.* — expand only the named table.
		lower := toLower(tableName)
		if i := scope.entryIndex(lower); i >= 0 {
			result = expandScopeEntry(scope.entry(i), q, resNo)
		} else {
			return nil, &Error{
				Code:     ErrUnknownTable,
				SQLState: sqlState(ErrUnknownTable),
				Message:  fmt.Sprintf("Unknown table '%s'", tableName),
			}
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no columns found for star expansion")
	}
	return result, nil
}

// starExpander lists the columns of SELECT * in TiDB's order, the order
// in which tidb/deparse's fromScope names them.
type starExpander struct {
	q     *Query
	scope *analyzerScope
	resNo *int
	// listed holds the lowered names of the columns that the joins enclosing
	// the node being expanded join on, which they have listed.
	listed map[string]bool
	result []*TargetEntryQ
}

// expand appends the columns of a FROM item, or only the named ones. A NATURAL
// or USING join lists the columns it joins on first, once, in the order its
// first input lists them, then the rest of its first input and of its second.
// A NATURAL or USING RIGHT join lists its right input first; one with ON keeps
// its written order.
func (s *starExpander) expand(node JoinNode, only []string) {
	switch n := node.(type) {
	case *RangeTableRefQ:
		entry, ok := s.scope.entryOfRTE(n.RTIndex)
		if !ok {
			return
		}
		e := s.scope.entry(entry)
		for i, col := range e.columns {
			name := strings.ToLower(col.Name)
			if s.listed[name] || only != nil && !slices.Contains(only, name) {
				continue
			}
			s.result = append(s.result, newStarTarget(e, i, s.q, s.resNo))
		}
	case *JoinExprNodeQ:
		first, second := n.Left, n.Right
		if n.JoinType == JoinRight && (n.Natural || len(n.UsingClause) > 0) {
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
			s.expand(first, keys)
			if len(keys) == len(only) {
				return
			}
			for _, name := range keys {
				s.listed[name] = true
			}
		}
		s.expand(first, only)
		s.expand(second, only)
		for _, name := range keys {
			delete(s.listed, name)
		}
	}
}

// expandScopeEntry expands a qualified star: every column of one scope entry,
// those a NATURAL or USING join joins on included.
func expandScopeEntry(e scopeEntry, q *Query, resNo *int) []*TargetEntryQ {
	var result []*TargetEntryQ
	for i := range e.columns {
		result = append(result, newStarTarget(e, i, q, resNo))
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

// deriveColumnName generates the output column name for an unaliased expression.
func deriveColumnName(astNode nodes.ExprNode, _ AnalyzedExpr) string {
	switch n := astNode.(type) {
	case *nodes.ColumnRef:
		return n.Column
	case *nodes.IntLit:
		return strconv.FormatInt(n.Value, 10)
	case *nodes.StringLit:
		// Adjacent strings are named after the first: SELECT 'a' 'b' is
		// column a, value ab (StringLiteral, parser.y:7660, v8.5.5).
		if n.Concatenated {
			return n.FirstSegment
		}
		return n.Value
	case *nodes.FloatLit:
		return n.Value
	case *nodes.BoolLit:
		if n.Value {
			return "TRUE"
		}
		return "FALSE"
	case *nodes.NullLit:
		return "NULL"
	case *nodes.FuncCallExpr:
		return n.Name
	case *nodes.ParenExpr:
		return deriveColumnName(n.Expr, nil)
	case *nodes.UnaryExpr:
		// A unary plus passes a literal's name through, as TiDB names
		// SELECT +1 "1"; over anything else it is part of the name, as in
		// "+a" (verified on v8.5.5).
		if n.Op == nodes.UnaryPlus {
			switch n.Operand.(type) {
			case *nodes.IntLit, *nodes.FloatLit, *nodes.StringLit, *nodes.BoolLit, *nodes.NullLit:
				return deriveColumnName(n.Operand, nil)
			}
			return "+" + deriveColumnName(n.Operand, nil)
		}
		return "?"
	default:
		return "?"
	}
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
