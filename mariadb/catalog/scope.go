package catalog

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/mariadb/scope"
)

// analyzerScope wraps scope.Scope and adds analyzer-specific features:
// parent chain for correlated subqueries, and rteIdx mapping.
type analyzerScope struct {
	base    *scope.Scope
	rteMap  []int       // parallel to base entries: entry index -> RTE index in Query.RangeTable
	cols    [][]*Column // parallel to base entries: entry index -> catalog Column pointers
	dbNames []string    // parallel to base entries: database name for base tables/views (empty for derived/CTE)
	ctes    map[string]*CommonTableExprQ
	source  string // original SQL text for expression-derived column names
	parent  *analyzerScope

	// clause is the clause being analyzed, as MariaDB's errors name it.
	clause string
	// outputs is the select list GROUP BY, HAVING and ORDER BY can name by
	// alias, nil in the clauses before them.
	outputs []*TargetEntryQ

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

func newScope() *analyzerScope {
	return newScopeWithParent(nil)
}

// newScopeWithParent creates a new scope with a parent scope for correlated subquery resolution.
func newScopeWithParent(parent *analyzerScope) *analyzerScope {
	return &analyzerScope{
		base:   scope.New(),
		parent: parent,
		clause: "SELECT",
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
	s.addWithDB("", name, rteIdx, columns)
}

// addWithDB registers a table reference in the scope with its owning database name.
func (s *analyzerScope) addWithDB(dbName, name string, rteIdx int, columns []*Column) {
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
				Message:  fmt.Sprintf("Column '%s' in %s is ambiguous", colName, s.clause),
			}
		}
		return 0, 0, errNoSuchColumn(colName, s.clause)
	}
	return s.rteMap[entryIdx], pos, nil
}

// resolveQualifiedColumn finds a column qualified by table name or alias.
// Returns the RTE index and 1-based attribute number.
func (s *analyzerScope) resolveQualifiedColumn(tableName, colName string) (int, int, error) {
	entryIdx, pos, err := s.base.ResolveQualifiedColumn(tableName, colName)
	if err != nil {
		return 0, 0, errNoSuchColumn(tableName+"."+colName, s.clause)
	}
	return s.rteMap[entryIdx], pos, nil
}

// namesOutput reports whether an unqualified name is an alias of a select list
// the clause can name one of.
func (s *analyzerScope) namesOutput(name string) bool {
	for ; s != nil; s = s.parent {
		if slices.ContainsFunc(s.outputs, func(te *TargetEntryQ) bool { return strings.EqualFold(te.ResName, name) }) {
			return true
		}
	}
	return false
}

// resolveColumnFull resolves an unqualified column, trying parent scopes
// if not found locally. Returns (rteIdx, attNum, levelsUp, error).
func (s *analyzerScope) resolveColumnFull(colName string) (int, int, int, error) {
	rteIdx, attNum, err := s.resolveColumn(colName)
	if err == nil {
		return rteIdx, attNum, 0, nil
	}
	if s.parent != nil {
		rteIdx, attNum, parentLevels, parentErr := s.parent.resolveColumnFull(colName)
		if parentErr == nil {
			return rteIdx, attNum, parentLevels + 1, nil
		}
	}
	return 0, 0, 0, err
}

// resolveQualifiedColumnFull resolves a qualified column, trying parent scopes
// if not found locally. Returns (rteIdx, attNum, levelsUp, error).
func (s *analyzerScope) resolveQualifiedColumnFull(tableName, colName string) (int, int, int, error) {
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

// resolveSchemaQualifiedColumnFull resolves a 3-part db.table.col reference,
// verifying the database qualifier matches the scope entry's database name.
func (s *analyzerScope) resolveSchemaQualifiedColumnFull(schema, tableName, colName string) (int, int, int, error) {
	entries := s.base.AllEntries()
	lowerTbl := strings.ToLower(tableName)
	for i, e := range entries {
		if strings.ToLower(e.Name) != lowerTbl {
			continue
		}
		if s.dbNames[i] != "" && !strings.EqualFold(s.dbNames[i], schema) {
			continue
		}
		for pos, col := range s.cols[i] {
			if strings.EqualFold(col.Name, colName) {
				return s.rteMap[i], pos + 1, 0, nil
			}
		}
		return 0, 0, 0, errNoSuchColumn(schema+"."+tableName+"."+colName, s.clause)
	}
	if s.parent != nil {
		rteIdx, attNum, parentLevels, parentErr := s.parent.resolveSchemaQualifiedColumnFull(schema, tableName, colName)
		if parentErr == nil {
			return rteIdx, attNum, parentLevels + 1, nil
		}
	}
	return 0, 0, 0, errNoSuchColumn(schema+"."+tableName+"."+colName, s.clause)
}

// visibleCTEs returns the CTE map visible from this scope, walking parent
// scopes when the current scope did not record its own.
func (s *analyzerScope) visibleCTEs() map[string]*CommonTableExprQ {
	for cur := s; cur != nil; cur = cur.parent {
		if len(cur.ctes) > 0 {
			return cur.ctes
		}
	}
	return nil
}

// entryIndexWithDB finds the first entry matching both schema (when non-empty)
// and lowered table/alias name. When schema is empty, it delegates to the
// indexed entryIndex fast path.
func (s *analyzerScope) entryIndexWithDB(schema, lowerName string) int {
	if schema == "" {
		return s.entryIndex(lowerName)
	}
	entries := s.base.AllEntries()
	for i, e := range entries {
		if toLower(e.Name) != lowerName {
			continue
		}
		if s.dbNames[i] == "" || strings.EqualFold(s.dbNames[i], schema) {
			return i
		}
	}
	return -1
}

// entryIndex returns the index of the first entry registered under exactly
// name, or -1. `SELECT t1.*, t2.*, ...` looks up one entry per item, and
// scanning (or copying, as allEntries does) every entry for each made a
// select list over a long join chain quadratic: 4.6 GB allocated at 10,000.
func (s *analyzerScope) entryIndex(name string) int {
	entries := s.base.AllEntries()
	if s.firstByName == nil {
		s.firstByName = make(map[string]int, len(entries))
	}
	for ; s.indexed < len(entries); s.indexed++ {
		if _, ok := s.firstByName[entries[s.indexed].Name]; !ok {
			s.firstByName[entries[s.indexed].Name] = s.indexed
		}
	}
	if i, ok := s.firstByName[name]; ok {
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
