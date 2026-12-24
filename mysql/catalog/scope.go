package catalog

import (
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/scope"
)

// analyzerScope wraps scope.Scope and adds analyzer-specific features:
// parent chain for correlated subqueries, and rteIdx mapping.
type analyzerScope struct {
	base          *scope.Scope
	names         queryNames  // how the query compares its relations' names
	rteMap        []int       // parallel to base entries: entry index -> RTE index in Query.RangeTable
	cols          [][]*Column // parallel to base entries: entry index -> catalog Column pointers
	dbNames       []string    // parallel to base entries: database name for base tables/views (empty for CTEs/derived)
	parent        *analyzerScope
	barrier       bool                         // non-LATERAL derived table barrier: skips this level while preserving LevelsUp
	selectAliases map[string]AnalyzedExpr      // preceding select-list aliases visible to nested subqueries
	ctes          map[string]*CommonTableExprQ // CTEs visible in this scope (propagated to nested subqueries)
	reachableCTEs map[*nodes.CommonTableExpr]bool
	source        string // original SQL text for expression-derived column names
	clause        string // the clause being analyzed, as MySQL's 1054 names it; "" is the field list

	// firstByName maps each name an entry was registered under to the first
	// such entry, for entries [0, indexed); see entryIndex.
	firstByName map[string]int
	indexed     int

	// markedJoins maps a join to the lowered USING column names every base
	// table under it is already marked coalesced for (markCoalescedInNode).
	markedJoins map[*JoinExprNodeQ]map[string]bool

	// hasInvisible records that some table in scope has an INVISIBLE column.
	hasInvisible bool
}

func newScope(names queryNames) *analyzerScope {
	return newScopeWithParent(nil, names)
}

// newScopeWithParent creates a new scope with a parent scope for correlated subquery resolution.
func newScopeWithParent(parent *analyzerScope, names queryNames) *analyzerScope {
	base := scope.New()
	if names.exact {
		base = scope.NewExact()
	}
	return &analyzerScope{
		base:   base,
		names:  names,
		parent: parent,
	}
}

// entryOfRTE returns the index of the scope entry of an RTE, if it has one.
// Entries are registered in RTE order.
func (s *analyzerScope) entryOfRTE(rteIdx int) (int, bool) {
	return slices.BinarySearch(s.rteMap, rteIdx)
}

// markCoalesced marks a column of an RTE as the copy a USING or NATURAL join
// hides, so an unqualified name does not mean it.
func (s *analyzerScope) markCoalesced(rteIdx int, colName string) {
	if entry, ok := s.entryOfRTE(rteIdx); ok {
		s.base.MarkCoalesced(entry, colName)
	}
}

// hasVisibleColumn reports whether a FROM item has a column of the name that is
// not INVISIBLE, which a NATURAL join needs to join on it. A column that a join
// within the item joins on is the one from that join's first input.
func (s *analyzerScope) hasVisibleColumn(node JoinNode, name string) bool {
	switch n := node.(type) {
	case *RangeTableRefQ:
		entry, ok := s.entryOfRTE(n.RTIndex)
		return ok && slices.ContainsFunc(s.cols[entry], func(c *Column) bool {
			return !c.Invisible && strings.EqualFold(c.Name, name)
		})
	case *JoinExprNodeQ:
		if slices.ContainsFunc(n.UsingClause, func(col string) bool { return strings.EqualFold(col, name) }) {
			if n.JoinType == JoinRight {
				return s.hasVisibleColumn(n.Right, name)
			}
			return s.hasVisibleColumn(n.Left, name)
		}
		return s.hasVisibleColumn(n.Left, name) || s.hasVisibleColumn(n.Right, name)
	}
	return false
}

// add registers a table reference in the scope.
func (s *analyzerScope) add(name string, rteIdx int, columns []*Column) {
	s.addWithDB(name, "", rteIdx, columns)
}

// addWithDB registers a table reference in the scope along with its owning database name.
func (s *analyzerScope) addWithDB(name, dbName string, rteIdx int, columns []*Column) {
	visible := make([]*Column, 0, len(columns))
	for _, c := range columns {
		if c.Hidden == ColumnHiddenNone {
			visible = append(visible, c)
			s.hasInvisible = s.hasInvisible || c.Invisible
		}
	}
	scopeCols := make([]scope.Column, len(visible))
	for i, c := range visible {
		scopeCols[i] = scope.Column{Name: c.Name, Position: i + 1}
	}
	s.base.Add(name, &scope.Table{Name: name, Columns: scopeCols})
	s.rteMap = append(s.rteMap, rteIdx)
	s.cols = append(s.cols, visible)
	s.dbNames = append(s.dbNames, dbName)
}

func (s *analyzerScope) noSuchColumn(name string) error {
	if s.clause == "" {
		return errNoSuchColumn(name, "field list")
	}
	return errNoSuchColumn(name, s.clause)
}

// resolveColumn finds an unqualified column name across all scope entries.
// Returns the RTE index and 1-based attribute number.
// Error 1052 for ambiguous, 1054 for unknown.
func (s *analyzerScope) resolveColumn(colName string) (int, int, error) {
	entryIdx, pos, err := s.base.ResolveColumn(colName)
	if err != nil {
		if strings.Contains(err.Error(), "ambiguous") {
			return 0, 0, &Error{
				Code:     1052,
				SQLState: "23000",
				Message:  fmt.Sprintf("Column '%s' in field list is ambiguous", colName),
			}
		}
		return 0, 0, s.noSuchColumn(colName)
	}
	return s.rteMap[entryIdx], pos, nil
}

// resolveQualifiedColumn finds a column qualified by table name or alias.
// Returns the RTE index and 1-based attribute number.
func (s *analyzerScope) resolveQualifiedColumn(tableName, colName string) (int, int, error) {
	entryIdx, pos, err := s.base.ResolveQualifiedColumn(tableName, colName)
	if err != nil {
		return 0, 0, s.noSuchColumn(tableName + "." + colName)
	}
	return s.rteMap[entryIdx], pos, nil
}

// lookupColumn returns the catalog Column referenced by (rteIdx, attNum, levelsUp),
// or nil if the entry is not backed by a catalog column.
func (s *analyzerScope) lookupColumn(rteIdx, attNum, levelsUp int) *Column {
	cur := s
	for i := 0; i < levelsUp && cur != nil; i++ {
		cur = cur.parent
	}
	if cur == nil || attNum < 1 {
		return nil
	}
	for i, r := range cur.rteMap {
		if r == rteIdx && attNum <= len(cur.cols[i]) {
			return cur.cols[i][attNum-1]
		}
	}
	return nil
}

// addSelectAlias records a preceding select-list alias so nested subqueries
// in the same SELECT / GROUP BY / HAVING / ORDER BY can reference it.
func (s *analyzerScope) addSelectAlias(name string, expr AnalyzedExpr) {
	if name == "" || expr == nil {
		return
	}
	if s.selectAliases == nil {
		s.selectAliases = make(map[string]AnalyzedExpr)
	}
	lower := strings.ToLower(name)
	if _, exists := s.selectAliases[lower]; !exists {
		s.selectAliases[lower] = expr
	}
}

// resolveColumnOrOuterAlias resolves an unqualified column name against local
// tables, then enclosing query blocks' tables and preceding select-list aliases
// (MySQL allows subqueries in a SELECT list / HAVING / ORDER BY to reference
// outer select-list aliases, while rejecting them in the same block's field list).
func (s *analyzerScope) resolveColumnOrOuterAlias(colName string) (int, int, int, AnalyzedExpr, error) {
	var firstErr error
	if !s.barrier {
		rteIdx, attNum, err := s.resolveColumn(colName)
		if err == nil {
			return rteIdx, attNum, 0, nil, nil
		}
		firstErr = err
	} else {
		firstErr = s.noSuchColumn(colName)
	}
	lower := strings.ToLower(colName)
	for p, levelsUp := s.parent, 1; p != nil; p, levelsUp = p.parent, levelsUp+1 {
		if p.barrier {
			continue
		}
		if rteIdx, attNum, err := p.resolveColumn(colName); err == nil {
			return rteIdx, attNum, levelsUp, nil, nil
		}
		if expr, ok := p.selectAliases[lower]; ok {
			return 0, 0, levelsUp, expr, nil
		}
	}
	return 0, 0, 0, nil, firstErr
}

// resolveQualifiedColumnFull resolves a qualified column, trying parent scopes
// if not found locally. Returns (rteIdx, attNum, levelsUp, error).
func (s *analyzerScope) resolveQualifiedColumnFull(tableName, colName string) (int, int, int, error) {
	return s.resolveSchemaQualifiedColumnFull("", tableName, colName)
}

// resolveSchemaQualifiedColumnFull resolves a schema.table.column (or table.column
// when schemaName is empty), trying parent scopes if not found locally.
func (s *analyzerScope) resolveSchemaQualifiedColumnFull(schemaName, tableName, colName string) (int, int, int, error) {
	if s.barrier {
		if s.parent != nil {
			rteIdx, attNum, parentLevels, parentErr := s.parent.resolveSchemaQualifiedColumnFull(schemaName, tableName, colName)
			if parentErr == nil {
				return rteIdx, attNum, parentLevels + 1, nil
			}
		}
		if schemaName != "" {
			return 0, 0, 0, s.noSuchColumn(schemaName + "." + tableName + "." + colName)
		}
		return 0, 0, 0, s.noSuchColumn(tableName + "." + colName)
	}
	if schemaName != "" {
		entries := s.base.AllEntries()
		for i, e := range entries {
			if i >= len(s.dbNames) || !s.names.same(s.dbNames[i], schemaName) {
				continue
			}
			if !s.names.same(e.Name, tableName) {
				continue
			}
			for j, col := range s.cols[i] {
				if strings.EqualFold(col.Name, colName) {
					return s.rteMap[i], j + 1, 0, nil
				}
			}
			return 0, 0, 0, s.noSuchColumn(schemaName + "." + tableName + "." + colName)
		}
		if s.parent != nil {
			rteIdx, attNum, parentLevels, parentErr := s.parent.resolveSchemaQualifiedColumnFull(schemaName, tableName, colName)
			if parentErr == nil {
				return rteIdx, attNum, parentLevels + 1, nil
			}
		}
		return 0, 0, 0, s.noSuchColumn(schemaName + "." + tableName + "." + colName)
	}
	rteIdx, attNum, err := s.resolveQualifiedColumn(tableName, colName)
	if err == nil {
		return rteIdx, attNum, 0, nil
	}
	if s.parent != nil {
		rteIdx, attNum, parentLevels, parentErr := s.parent.resolveQualifiedColumnFull(tableName, colName)
		if parentErr == nil {
			return rteIdx, attNum, parentLevels + 1, nil
		}
	}
	return 0, 0, 0, err
}

// entryIndex returns the index of the first entry registered under name, as
// the query compares its relations' names, or -1. `SELECT t1.*, t2.*, ...` looks up one entry per item, and
// scanning (or copying, as allEntries does) every entry for each made a
// select list over a long join chain quadratic: 4.6 GB allocated at 10,000.
func (s *analyzerScope) entryIndex(name string) int {
	entries := s.base.AllEntries()
	if s.firstByName == nil {
		s.firstByName = make(map[string]int, len(entries))
	}
	for ; s.indexed < len(entries); s.indexed++ {
		if _, ok := s.firstByName[s.names.key(entries[s.indexed].Name)]; !ok {
			s.firstByName[s.names.key(entries[s.indexed].Name)] = s.indexed
		}
	}
	if i, ok := s.firstByName[s.names.key(name)]; ok {
		return i
	}
	return -1
}

// entry returns entry i.
func (s *analyzerScope) entry(i int) scopeEntry {
	return scopeEntry{
		rteIdx:  s.rteMap[i],
		columns: s.cols[i],
	}
}

// scopeEntry is one named table reference visible in the current scope.
// Kept for backward compatibility with analyzer code that accesses rteIdx and columns.
type scopeEntry struct {
	rteIdx  int       // index into Query.RangeTable
	columns []*Column // columns available from this entry
}
