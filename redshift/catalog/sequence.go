package catalog

import nodes "github.com/bytebase/omni/redshift/ast"

// DefineSequence registers a sequence's name, which is all that completion and
// name resolution read of one; its options are ignored.
//
// pg: src/backend/commands/sequence.c — DefineSequence
func (c *Catalog) DefineSequence(stmt *nodes.CreateSeqStmt) error {
	schema, err := c.resolveTargetSchema(stmt.Sequence.Schemaname)
	if err != nil {
		return err
	}
	name := stmt.Sequence.Relname
	if schema.Sequences[name] || schema.Relations[name] != nil {
		if stmt.IfNotExists {
			return nil
		}
		return errDuplicateTable(name)
	}
	schema.Sequences[name] = true
	return nil
}
