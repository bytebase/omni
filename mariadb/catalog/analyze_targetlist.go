package catalog

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/mariadb/deparse"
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
		if row, ok := unwrapParenExpr(n.Val).(*nodes.RowExpr); ok && len(row.Items) != 1 {
			for _, item := range row.Items {
				if _, err := analyzeExpr(c, item, scope); err != nil {
					return nil, err
				}
			}
			return nil, errOperandColumns(1)
		}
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
			// SELECT [db.]t.*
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
		if row, ok := unwrapParenExpr(item).(*nodes.RowExpr); ok && len(row.Items) != 1 {
			for _, elem := range row.Items {
				if _, err := analyzeExpr(c, elem, scope); err != nil {
					return nil, err
				}
			}
			return nil, errOperandColumns(1)
		}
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

func unwrapParenExpr(e nodes.ExprNode) nodes.ExprNode {
	for {
		p, ok := e.(*nodes.ParenExpr)
		if !ok {
			return e
		}
		e = p.Expr
	}
}

// expandStar expands a star expression (SELECT * or SELECT [db.]t.*) into
// individual TargetEntryQ values.
func expandStar(schema, tableName string, q *Query, scope *analyzerScope, resNo *int) ([]*TargetEntryQ, error) {
	var result []*TargetEntryQ

	if tableName == "" {
		if len(scope.cols) == 0 {
			return nil, errNoTablesUsed()
		}
		star := starExpander{q: q, scope: scope, resNo: resNo, listed: make(map[string]bool)}
		for _, node := range q.JoinTree.FromList {
			star.expand(node, nil)
		}
		result = star.result
	} else {
		// SELECT [db.]t.* — expand only the named table.
		lower := toLower(tableName)
		if i := scope.entryIndexWithDB(schema, lower); i >= 0 {
			result = expandScopeEntry(scope.entry(i), q, resNo)
		} else {
			if schema != "" {
				return nil, errUnknownTable(schema, tableName)
			}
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

// starExpander lists the columns of SELECT * in MariaDB's order, the order
// in which mariadb/deparse's fromScope names them.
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
// its written order. An INVISIBLE column is never listed, not even one that a
// USING join names.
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
// expression. When source SQL text is available (as on CREATE/ALTER VIEW and
// CTAS), it uses MariaDB's expression-derived naming rules via deparse.AutoName;
// otherwise it falls back to the AST-only analyzer naming.
func deriveColumnName(astNode nodes.ExprNode, _ AnalyzedExpr, position int, source string) string {
	if source != "" {
		return deparse.AutoName(source, astNode, position)
	}
	switch n := astNode.(type) {
	case *nodes.ColumnRef:
		return n.Column
	case *nodes.IntLit:
		return strconv.FormatInt(n.Value, 10)
	case *nodes.StringLit:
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
		return deriveColumnName(n.Expr, nil, position, "")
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
