// Package scope provides a shared, dependency-free scope data structure for
// tracking visible table references and resolving column names.  It is used by
// both the semantic analyzer (mysql/catalog) and the AST resolver/deparser
// (mysql/deparse).
package scope

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Column represents a column visible from a scope entry.
type Column struct {
	Name      string
	Position  int    // 1-based position in the table
	DataType  string // optional lowercase MySQL base type (e.g. "int", "datetime", "decimal", "varchar")
	Scale     int    // optional fractional seconds precision (TIME/DATETIME/TIMESTAMP) or DECIMAL scale
	Invisible bool   // true for MySQL INVISIBLE columns (excluded from * / TABLE, allowed when explicitly named)
}

// Table represents a table or virtual table in scope with its visible columns.
type Table struct {
	Name    string
	Columns []Column
	// View is true for a view of the catalog, which a stored view body
	// qualifies otherwise than a table (see deparse.Resolver.DefaultSchema).
	View bool
}

// GetColumn returns a column by name (case-insensitive), or nil.
func (t *Table) GetColumn(name string) *Column {
	lower := strings.ToLower(name)
	for i := range t.Columns {
		if strings.ToLower(t.Columns[i].Name) == lower {
			return &t.Columns[i]
		}
	}
	return nil
}

// Entry is one named table reference visible in the current scope.
type Entry struct {
	Name  string // effective reference name (alias or table name), as registered
	Table *Table
}

// colKey identifies a column of a scope entry by its lowered name.
type colKey struct {
	entry int
	col   string
}

// Scope tracks visible table references for column resolution.
type Scope struct {
	entries   []Entry
	byName    map[string]int  // lowered name -> index into entries
	coalesced map[colKey]bool // columns hidden by USING/NATURAL

	// Indexes over entries[:indexed], extended when FirstEqualFold or
	// FirstWithColumn needs them, so that resolving each column reference
	// over a long join chain does not scan every entry.
	firstByFold   map[string]int // foldKey(name) -> first entry with that name
	firstByColumn map[string]int // lowered column name -> first entry holding it
	firstExact    map[string]int // name as written -> first entry with it (NewExact)
	indexed       int

	exact bool // entry names compare as written (NewExact)
}

// New creates an empty scope.
func New() *Scope {
	return &Scope{
		byName:    make(map[string]int),
		coalesced: make(map[colKey]bool),
	}
}

// NewExact creates an empty scope whose entry names compare as written, as
// MySQL compares table aliases under lower_case_table_names 0; New's compare
// without case. FirstEqualFold folds in either.
func NewExact() *Scope {
	s := New()
	s.exact = true
	return s
}

// nameKey is the key an entry name is registered and looked up by.
func (s *Scope) nameKey(name string) string {
	if s.exact {
		return name
	}
	return strings.ToLower(name)
}

// Add registers a table reference in the scope.
func (s *Scope) Add(name string, table *Table) {
	s.byName[s.nameKey(name)] = len(s.entries)
	s.entries = append(s.entries, Entry{Name: name, Table: table})
}

// ResolveColumn finds an unqualified column name across all scope entries.
// Returns (entry index, 1-based column position, error).
// Returns error if not found or ambiguous.
func (s *Scope) ResolveColumn(colName string) (int, int, error) {
	lower := strings.ToLower(colName)
	foundIdx := -1
	foundPos := 0
	for i, e := range s.entries {
		for j, c := range e.Table.Columns {
			// A USING or NATURAL join lists its key once: the copy it hides is
			// no second match.
			if strings.ToLower(c.Name) == lower && !s.coalesced[colKey{entry: i, col: lower}] {
				if foundIdx >= 0 {
					return 0, 0, fmt.Errorf("column '%s' is ambiguous", colName)
				}
				foundIdx = i
				foundPos = j + 1 // 1-based
			}
		}
	}
	if foundIdx < 0 {
		return 0, 0, fmt.Errorf("unknown column '%s'", colName)
	}
	return foundIdx, foundPos, nil
}

// ResolveQualifiedColumn finds a column qualified by table name.
// Returns (entry index, 1-based column position, error).
func (s *Scope) ResolveQualifiedColumn(tableName, colName string) (int, int, error) {
	idx, ok := s.byName[s.nameKey(tableName)]
	if !ok {
		return 0, 0, fmt.Errorf("unknown table '%s'", tableName)
	}
	e := s.entries[idx]
	lowerCol := strings.ToLower(colName)
	for j, c := range e.Table.Columns {
		if strings.ToLower(c.Name) == lowerCol {
			return idx, j + 1, nil
		}
	}
	return 0, 0, fmt.Errorf("unknown column '%s.%s'", tableName, colName)
}

// GetTable returns the table for a named entry, or nil.
func (s *Scope) GetTable(name string) *Table {
	idx, ok := s.byName[s.nameKey(name)]
	if !ok {
		return nil
	}
	return s.entries[idx].Table
}

// AllEntries returns all scope entries in registration order.
func (s *Scope) AllEntries() []Entry {
	return s.entries
}

// FirstEqualFold returns the first entry, in registration order, whose name
// strings.EqualFold matches name.
func (s *Scope) FirstEqualFold(name string) (Entry, bool) {
	s.index()
	if i, ok := s.firstByFold[foldKey(name)]; ok {
		return s.entries[i], true
	}
	return Entry{}, false
}

// First returns the first entry, in registration order, that name names: as
// written in a scope NewExact made, else as FirstEqualFold matches it.
func (s *Scope) First(name string) (Entry, bool) {
	if !s.exact {
		return s.FirstEqualFold(name)
	}
	s.index()
	if i, ok := s.firstExact[name]; ok {
		return s.entries[i], true
	}
	return Entry{}, false
}

// FirstWithColumn returns the first entry, in registration order, holding a
// column named col as Table.GetColumn matches it. Entries' columns must not
// change after Add.
func (s *Scope) FirstWithColumn(col string) (Entry, bool) {
	s.index()
	if i, ok := s.firstByColumn[strings.ToLower(col)]; ok {
		return s.entries[i], true
	}
	return Entry{}, false
}

// index extends the lookup indexes over the entries added since last time.
func (s *Scope) index() {
	if s.firstByFold == nil {
		s.firstByFold = make(map[string]int, len(s.entries))
		s.firstByColumn = make(map[string]int)
		s.firstExact = make(map[string]int)
	}
	for ; s.indexed < len(s.entries); s.indexed++ {
		e := s.entries[s.indexed]
		if k := foldKey(e.Name); !hasKey(s.firstByFold, k) {
			s.firstByFold[k] = s.indexed
		}
		if s.exact && !hasKey(s.firstExact, e.Name) {
			s.firstExact[e.Name] = s.indexed
		}
		for _, c := range e.Table.Columns {
			if k := strings.ToLower(c.Name); !hasKey(s.firstByColumn, k) {
				s.firstByColumn[k] = s.indexed
			}
		}
	}
}

func hasKey(m map[string]int, k string) bool {
	_, ok := m[k]
	return ok
}

// foldKey maps two names to the same key exactly when strings.EqualFold
// reports them equal: that compares rune by rune, matching runes of one
// simple case-folding orbit, so each rune becomes the least of its orbit.
func foldKey(name string) string {
	ascii := true
	for i := 0; i < len(name); i++ {
		if name[i] >= utf8.RuneSelf {
			ascii = false
			break
		}
	}
	if ascii {
		return strings.ToUpper(name)
	}
	var b strings.Builder
	for _, r := range name {
		least := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if f < least {
				least = f
			}
		}
		b.WriteRune(least)
	}
	return b.String()
}

// MarkCoalesced marks a column of an entry as hidden by USING/NATURAL.
func (s *Scope) MarkCoalesced(entry int, colName string) {
	s.coalesced[colKey{entry: entry, col: strings.ToLower(colName)}] = true
}
