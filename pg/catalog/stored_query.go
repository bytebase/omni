package catalog

import nodes "github.com/bytebase/omni/pg/ast"

// storedQuery is a statement of a rule or of a SQL-standard body. It is
// analyzed, so that it prints with the names of what it uses as they are
// now; text is one of a synced schema that the catalog cannot analyze, as
// the server gave it.
type storedQuery struct {
	query     *Query
	text      string
	returning bool // the statement has a RETURNING clause
	// reads are the relations text names, for its dependencies.
	reads []uint32
}

func (s *storedQuery) sourceText() string {
	if s == nil {
		return ""
	}
	return s.text
}

// setSource names the text the statements run next were parsed from, until
// the function it returns is called.
func (c *Catalog) setSource(sql string) (restore func()) {
	outer := c.source
	c.source = sql
	return func() { c.source = outer }
}

// storeQuery analyzes n, a statement or condition of c.source. One of a
// synced schema is kept whatever the analysis says: what it names may be on
// the server and not in the catalog.
func (c *Catalog) storeQuery(n nodes.Node, analyze func() (*Query, error)) (*storedQuery, error) {
	q, err := analyze()
	if err == nil {
		return &storedQuery{query: q, returning: dmlReturningClause(n) != nil}, nil
	}
	if !c.snapshot {
		return nil, err
	}
	s := &storedQuery{returning: dmlReturningClause(n) != nil}
	if loc := nodes.NodeLoc(n); loc.Start >= 0 && loc.Start < loc.End && loc.End <= len(c.source) {
		s.text = c.source[loc.Start:loc.End]
	}
	nodes.Inspect(n, func(n nodes.Node) bool {
		if rv, ok := n.(*nodes.RangeVar); ok {
			if _, rel, err := c.findRelation(rv.Schemaname, rv.Relname); err == nil {
				s.reads = append(s.reads, rel.OID)
			}
		}
		return true
	})
	return s, nil
}

// recordStoredDeps records what the statements of an object use.
func (c *Catalog) recordStoredDeps(objType byte, objOID uint32, list []*storedQuery) {
	for _, s := range list {
		if s == nil {
			continue
		}
		if s.query != nil {
			c.recordQueryDeps(objType, objOID, s.query)
		}
		for _, oid := range s.reads {
			c.recordDependency(objType, objOID, 0, 'r', oid, 0, DepNormal)
		}
	}
}
