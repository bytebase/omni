package catalog

import (
	nodes "github.com/bytebase/omni/redshift/ast"
	pgparser "github.com/bytebase/omni/redshift/parser"
)

// Exec runs sql's statements against the catalog, skipping queries and DML,
// and stops at the first one that fails.
func (c *Catalog) Exec(sql string) error {
	list, err := pgparser.Parse(sql)
	if err != nil {
		return err
	}
	if list == nil {
		return nil
	}
	for _, item := range list.Items {
		stmt := unwrapRawStmt(item)
		switch stmt.(type) {
		case *nodes.SelectStmt, *nodes.InsertStmt, *nodes.UpdateStmt, *nodes.DeleteStmt, *nodes.MergeStmt:
			continue
		}
		if err := c.ProcessUtility(stmt); err != nil {
			return err
		}
	}
	return nil
}

func unwrapRawStmt(item nodes.Node) nodes.Node {
	if raw, ok := item.(*nodes.RawStmt); ok {
		return raw.Stmt
	}
	return item
}
