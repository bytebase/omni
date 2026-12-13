package catalog

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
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
			// SELECT t.* / d.t.* / cat.d.t.*
			return expandQualifiedStarRef(n, q, scope, resNo)
		}
		// Bare column reference: SELECT col
		analyzed, err := analyzeExpr(c, item, scope)
		if err != nil {
			return nil, err
		}
		te := &TargetEntryQ{
			Expr:    analyzed,
			ResNo:   *resNo,
			ResName: deriveColumnName(item, analyzed, *resNo),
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
			ResName: deriveColumnName(item, analyzed, *resNo),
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
		// SELECT * cannot expand when any relation in FROM has unknown columns
		// (remote catalog, database link, or external file), or it would silently
		// omit that relation's columns.
		if scope.hasUnknown {
			scope.namesUncertain = true
			return nil, fmt.Errorf("no columns found for remote star expansion")
		}
		if len(scope.cols) == 0 {
			return nil, errNoTablesUsed()
		}
		star := starExpander{q: q, scope: scope, resNo: resNo, listed: make(map[string]bool)}
		for _, node := range q.JoinTree.FromList {
			star.expand(node, nil)
		}
		if star.err != nil {
			return nil, star.err
		}
		result = star.result
	} else {
		// SELECT t.* — expand only the named table.
		lower := toLower(tableName)
		if i := scope.entryIndex(lower); i >= 0 {
			result = expandScopeEntry(scope.entry(i), q, scope, resNo)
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

// expandQualifiedStarRef expands `t.*`, `d.t.*`, or `cat.d.t.*`, honoring
// catalog/schema qualifiers and remote relations.
func expandQualifiedStarRef(ref *nodes.ColumnRef, q *Query, scope *analyzerScope, resNo *int) ([]*TargetEntryQ, error) {
	if ref.Catalog == "" && ref.Schema == "" && !scope.hasUnknown {
		return expandStar(ref.Table, q, scope, resNo)
	}
	var matches []rteQualifier
	for _, qual := range scope.quals {
		if !strings.EqualFold(qual.name, ref.Table) {
			continue
		}
		if ref.Catalog != "" {
			if qual.hasAlias || !strings.EqualFold(qual.catalog, ref.Catalog) || !strings.EqualFold(qual.schema, ref.Schema) {
				continue
			}
		} else if ref.Schema != "" {
			if qual.hasAlias || !strings.EqualFold(qual.schema, ref.Schema) {
				continue
			}
		}
		matches = append(matches, qual)
	}
	if len(matches) == 0 {
		if ref.Catalog != "" && scope.hasUnknown {
			scope.namesUncertain = true
			return nil, fmt.Errorf("no columns found for remote star expansion")
		}
		qualName := ref.Table
		if ref.Schema != "" {
			qualName = ref.Schema + "." + ref.Table
		}
		return nil, scope.unsure(&Error{
			Code:     ErrUnknownTable,
			SQLState: sqlState(ErrUnknownTable),
			Message:  fmt.Sprintf("Unknown table '%s'", qualName),
		})
	}
	if len(matches) > 1 {
		return nil, scope.unsure(&Error{
			Code:     1052,
			SQLState: "23000",
			Message:  fmt.Sprintf("Table '%s' is ambiguous", ref.Table),
		})
	}
	m := matches[0]
	if m.unknown {
		scope.namesUncertain = true
		return nil, fmt.Errorf("no columns found for remote star expansion")
	}
	entries := expandScopeEntry(scope.entry(m.entryIdx), q, scope, resNo)
	if len(entries) == 0 {
		return nil, fmt.Errorf("no columns found for star expansion")
	}
	return entries, nil
}

// starExpander lists the columns of SELECT * in OceanBase's order, the order
// in which oceanbase/deparse's fromScope names them.
type starExpander struct {
	q     *Query
	scope *analyzerScope
	resNo *int
	// listed holds the lowered names of the columns that the joins enclosing
	// the node being expanded join on, which they have listed.
	listed map[string]bool
	result []*TargetEntryQ
	err    error
}

// expand appends the columns of a FROM item, or only the named ones. A NATURAL
// or USING join lists the columns it joins on first, once, in the order its
// first input lists them, then the rest of its first input and of its second.
// A RIGHT join that joins on at least one column lists its right input first;
// one with ON, or a NATURAL one whose inputs share no column, keeps its written
// order. An INVISIBLE column is never listed, though both kinds of join join on
// it, and OceanBase refuses (1054) to list a join whose first input has every
// column it joins on INVISIBLE.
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
			if col.Invisible || s.listed[name] || only != nil && !slices.Contains(only, name) {
				continue
			}
			s.result = append(s.result, newStarTarget(e, i, s.q, s.scope, s.resNo, true))
		}
	case *JoinExprNodeQ:
		first, second := n.Left, n.Right
		if n.JoinType == JoinRight && len(n.UsingClause) > 0 {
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
			listed := len(s.result)
			s.expand(first, keys)
			if len(s.result) == listed && len(keys) == len(n.UsingClause) {
				s.err = errNoSuchColumn(n.UsingClause[0], "field list")
			}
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
// those a NATURAL or USING join joins on included, but no INVISIBLE one.
func expandScopeEntry(e scopeEntry, q *Query, scope *analyzerScope, resNo *int) []*TargetEntryQ {
	var result []*TargetEntryQ
	for i, col := range e.columns {
		if !col.Invisible {
			result = append(result, newStarTarget(e, i, q, scope, resNo, false))
		}
	}
	return result
}

// newStarTarget returns the target entry of column i of a scope entry. On an
// unqualified star, a FULL join's merged key is COALESCE(left, right): either
// side may be the null one. A qualified star keeps the side's own column.
func newStarTarget(e scopeEntry, i int, q *Query, scope *analyzerScope, resNo *int, unqualifiedStar bool) *TargetEntryQ {
	name := e.columns[i].Name
	te := &TargetEntryQ{ResNo: *resNo, ResName: name}
	*resNo++
	if unqualifiedStar {
		if merged, ok := scope.fullJoinExpr(e.rteIdx, name); ok {
			te.Expr = merged
			return te
		}
	}
	rte := q.RangeTable[e.rteIdx]
	te.Expr = &VarExprQ{RangeIdx: e.rteIdx, AttNum: i + 1}
	te.ResOrigDB = rte.DBName
	te.ResOrigTable = rte.TableName
	te.ResOrigCol = name
	return te
}

// deriveColumnName generates the output column name for an unaliased
// expression. position is the 1-based select-item position, used for MySQL's
// positional Name_exp_N fallback when a string literal derives an empty name.
func deriveColumnName(astNode nodes.ExprNode, _ AnalyzedExpr, position int) string {
	switch n := astNode.(type) {
	case *nodes.ColumnRef:
		return n.Column
	case *nodes.IntLit:
		return strconv.FormatInt(n.Value, 10)
	case *nodes.StringLit:
		// An adjacent-literal run ('a' 'b') is named after its FIRST segment,
		// not the folded value; an empty name falls back to the positional
		// Name_exp_N form (MySQL: SELECT 'a' 'b' → column "a", SELECT '' 'b' →
		// Name_exp_1, SELECT '' → Name_exp_1).
		name := n.Value
		if n.Concatenated {
			name = n.FirstSegment
		}
		if name == "" {
			return fmt.Sprintf("Name_exp_%d", position)
		}
		return name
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
		return deriveColumnName(n.Expr, nil, position)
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
